//go:build windows

package platform

import (
	"errors"
	"os"
	"runtime"
	"syscall"
	"unsafe"
)

const (
	ownerSecurityInformation   = 0x00000001
	daclSecurityInformation    = 0x00000004
	protectedDACLInformation   = 0x80000000
	seFileObject               = 1
	tokenQuery                 = 0x0008
	tokenUserClass             = 1
	securityDescriptorRevision = 1
	moveFileReplaceExisting    = 0x1
	moveFileWriteThrough       = 0x8
	accessAllowedACEType       = 0
	fileAllAccessMask          = 0x001f01ff
)

var (
	advapi32 = syscall.NewLazyDLL("advapi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")

	procConvertSDDL          = advapi32.NewProc("ConvertStringSecurityDescriptorToSecurityDescriptorW")
	procConvertStringSID     = advapi32.NewProc("ConvertStringSidToSidW")
	procEqualSID             = advapi32.NewProc("EqualSid")
	procGetAce               = advapi32.NewProc("GetAce")
	procGetNamedSecurityInfo = advapi32.NewProc("GetNamedSecurityInfoW")
	procGetTokenInformation  = advapi32.NewProc("GetTokenInformation")
	procOpenProcessToken     = advapi32.NewProc("OpenProcessToken")
	procSetFileSecurity      = advapi32.NewProc("SetFileSecurityW")
	procGetCurrentProcess    = kernel32.NewProc("GetCurrentProcess")
	procLocalFree            = kernel32.NewProc("LocalFree")
	procMoveFileEx           = kernel32.NewProc("MoveFileExW")
)

type windowsACL struct {
	Revision byte
	Padding  byte
	Size     uint16
	Count    uint16
	Padding2 uint16
}

type windowsACEHeader struct {
	Type  byte
	Flags byte
	Size  uint16
}

type windowsAllowedACE struct {
	Header   windowsACEHeader
	Mask     uint32
	SIDStart uint32
}

type windowsTokenUser struct {
	SID        uintptr
	Attributes uint32
}

func hardenPath(path string, _ bool) error {
	userSID, cleanup, err := currentUserSID()
	if err != nil {
		return err
	}
	defer cleanup()
	userText, err := sidString(userSID)
	if err != nil {
		return err
	}
	sddl, err := syscall.UTF16PtrFromString("O:" + userText + "D:P(A;;FA;;;" + userText + ")(A;;FA;;;SY)")
	if err != nil {
		return errors.New("permitmark platform: invalid ACL")
	}
	var descriptor uintptr
	result, _, _ := procConvertSDDL.Call(
		uintptr(unsafe.Pointer(sddl)), securityDescriptorRevision,
		uintptr(unsafe.Pointer(&descriptor)), 0,
	)
	if result == 0 {
		return errors.New("permitmark platform: ACL conversion failed")
	}
	defer procLocalFree.Call(descriptor)
	pathPointer, _ := syscall.UTF16PtrFromString(path)
	result, _, _ = procSetFileSecurity.Call(
		uintptr(unsafe.Pointer(pathPointer)),
		ownerSecurityInformation|daclSecurityInformation|protectedDACLInformation,
		descriptor,
	)
	if result == 0 {
		return errors.New("permitmark platform: ACL update failed")
	}
	return nil
}

func VerifyPrivateDirectory(path string) error { return verifyWindowsPath(path, true) }
func VerifyPrivateFile(path string) error      { return verifyWindowsPath(path, false) }

func VerifyPrivateSocket(string) error {
	return errors.New("permitmark platform: Unix sockets are unsupported on this platform")
}

func VerifyNamedPipeACL(path string) error {
	if len(path) < len(`\\.\pipe\`) || path[:len(`\\.\pipe\`)] != `\\.\pipe\` {
		return errors.New("permitmark platform: invalid named pipe path")
	}
	return verifyWindowsACL(path)
}

func verifyWindowsPath(path string, directory bool) error {
	info, err := os.Lstat(path)
	if err != nil || info.IsDir() != directory || info.Mode()&os.ModeSymlink != 0 {
		return errors.New("permitmark platform: unsafe path type")
	}
	return verifyWindowsACL(path)
}

func verifyWindowsACL(path string) error {
	userSID, cleanupUser, err := currentUserSID()
	if err != nil {
		return err
	}
	defer cleanupUser()
	systemSID, cleanupSystem, err := stringSID("S-1-5-18")
	if err != nil {
		return err
	}
	defer cleanupSystem()
	pathPointer, _ := syscall.UTF16PtrFromString(path)
	var owner, dacl, descriptor uintptr
	status, _, _ := procGetNamedSecurityInfo.Call(
		uintptr(unsafe.Pointer(pathPointer)), seFileObject,
		ownerSecurityInformation|daclSecurityInformation,
		uintptr(unsafe.Pointer(&owner)), 0,
		uintptr(unsafe.Pointer(&dacl)), 0,
		uintptr(unsafe.Pointer(&descriptor)),
	)
	if status != 0 || descriptor == 0 {
		return errors.New("permitmark platform: ACL inspection failed")
	}
	defer procLocalFree.Call(descriptor)
	if !equalSID(owner, userSID) || dacl == 0 {
		return errors.New("permitmark platform: unexpected owner or ACL")
	}
	acl := (*windowsACL)(unsafe.Pointer(dacl))
	if acl.Count != 2 {
		return errors.New("permitmark platform: broader ACL")
	}
	seenUser, seenSystem := false, false
	for index := uint16(0); index < acl.Count; index++ {
		var acePointer uintptr
		result, _, _ := procGetAce.Call(dacl, uintptr(index), uintptr(unsafe.Pointer(&acePointer)))
		if result == 0 || acePointer == 0 {
			return errors.New("permitmark platform: invalid ACL entry")
		}
		ace := (*windowsAllowedACE)(unsafe.Pointer(acePointer))
		if ace.Header.Type != accessAllowedACEType || ace.Mask != fileAllAccessMask {
			return errors.New("permitmark platform: unsupported ACL entry")
		}
		sid := uintptr(unsafe.Pointer(&ace.SIDStart))
		switch {
		case equalSID(sid, userSID):
			seenUser = true
		case equalSID(sid, systemSID):
			seenSystem = true
		default:
			return errors.New("permitmark platform: broader ACL")
		}
	}
	if !seenUser || !seenSystem {
		return errors.New("permitmark platform: incomplete ACL")
	}
	return nil
}

func currentUserSID() (uintptr, func(), error) {
	process, _, _ := procGetCurrentProcess.Call()
	var token uintptr
	result, _, _ := procOpenProcessToken.Call(process, tokenQuery, uintptr(unsafe.Pointer(&token)))
	if result == 0 {
		return 0, nil, errors.New("permitmark platform: token unavailable")
	}
	var size uint32
	_, _, _ = procGetTokenInformation.Call(token, tokenUserClass, 0, 0, uintptr(unsafe.Pointer(&size)))
	buffer := make([]byte, size)
	result, _, _ = procGetTokenInformation.Call(
		token, tokenUserClass, uintptr(unsafe.Pointer(&buffer[0])), uintptr(size), uintptr(unsafe.Pointer(&size)),
	)
	_ = syscall.CloseHandle(syscall.Handle(token))
	if result == 0 {
		return 0, nil, errors.New("permitmark platform: token identity unavailable")
	}
	user := (*windowsTokenUser)(unsafe.Pointer(&buffer[0]))
	return user.SID, func() { runtime.KeepAlive(buffer) }, nil
}

func stringSID(value string) (uintptr, func(), error) {
	pointer, _ := syscall.UTF16PtrFromString(value)
	var sid uintptr
	result, _, _ := procConvertStringSID.Call(uintptr(unsafe.Pointer(pointer)), uintptr(unsafe.Pointer(&sid)))
	if result == 0 {
		return 0, nil, errors.New("permitmark platform: SID conversion failed")
	}
	return sid, func() { procLocalFree.Call(sid) }, nil
}

func sidString(sid uintptr) (string, error) {
	proc := advapi32.NewProc("ConvertSidToStringSidW")
	var text uintptr
	result, _, _ := proc.Call(sid, uintptr(unsafe.Pointer(&text)))
	if result == 0 {
		return "", errors.New("permitmark platform: SID formatting failed")
	}
	defer procLocalFree.Call(text)
	return syscall.UTF16ToString((*[256]uint16)(unsafe.Pointer(text))[:]), nil
}

func equalSID(left, right uintptr) bool {
	result, _, _ := procEqualSID.Call(left, right)
	return result != 0
}

func atomicReplace(source, destination string) error {
	sourcePointer, _ := syscall.UTF16PtrFromString(source)
	destinationPointer, _ := syscall.UTF16PtrFromString(destination)
	result, _, _ := procMoveFileEx.Call(
		uintptr(unsafe.Pointer(sourcePointer)), uintptr(unsafe.Pointer(destinationPointer)),
		moveFileReplaceExisting|moveFileWriteThrough,
	)
	if result == 0 {
		return errors.New("permitmark platform: atomic replace failed")
	}
	return nil
}

func syncDirectory(string) error { return nil }
