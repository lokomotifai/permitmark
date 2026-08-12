//go:build windows

package secret

import (
	"os"
	"runtime"
	"syscall"
	"unsafe"
)

const (
	catalogOwnerInformation   = 0x00000001
	catalogDACLInformation    = 0x00000004
	catalogProtectedDACL      = 0x80000000
	catalogFileObject         = 1
	catalogTokenQuery         = 0x0008
	catalogTokenUser          = 1
	catalogDescriptorRevision = 1
	catalogAllowedACEType     = 0
	catalogFileAllAccess      = 0x001f01ff
)

var (
	catalogAdvapi               = syscall.NewLazyDLL("advapi32.dll")
	catalogKernel               = syscall.NewLazyDLL("kernel32.dll")
	catalogConvertSDDL          = catalogAdvapi.NewProc("ConvertStringSecurityDescriptorToSecurityDescriptorW")
	catalogConvertStringSID     = catalogAdvapi.NewProc("ConvertStringSidToSidW")
	catalogConvertSIDToString   = catalogAdvapi.NewProc("ConvertSidToStringSidW")
	catalogEqualSID             = catalogAdvapi.NewProc("EqualSid")
	catalogGetAce               = catalogAdvapi.NewProc("GetAce")
	catalogGetNamedSecurityInfo = catalogAdvapi.NewProc("GetNamedSecurityInfoW")
	catalogGetTokenInformation  = catalogAdvapi.NewProc("GetTokenInformation")
	catalogOpenProcessToken     = catalogAdvapi.NewProc("OpenProcessToken")
	catalogSetFileSecurity      = catalogAdvapi.NewProc("SetFileSecurityW")
	catalogGetCurrentProcess    = catalogKernel.NewProc("GetCurrentProcess")
	catalogLocalFree            = catalogKernel.NewProc("LocalFree")
)

type catalogACL struct {
	Revision byte
	Padding  byte
	Size     uint16
	Count    uint16
	Padding2 uint16
}

type catalogAllowedACE struct {
	Type     byte
	Flags    byte
	Size     uint16
	Mask     uint32
	SIDStart uint32
}

type catalogTokenUserValue struct {
	SID        uintptr
	Attributes uint32
}

func secureCatalogDirectory(path string) error { return secureCatalogWindowsPath(path) }
func secureCatalogFile(path string) error      { return secureCatalogWindowsPath(path) }

func secureCatalogWindowsPath(path string) error {
	userSID, cleanupUser, err := catalogCurrentUserSID()
	if err != nil {
		return err
	}
	defer cleanupUser()
	userText, err := catalogSIDString(userSID)
	if err != nil {
		return err
	}
	sddl, _ := syscall.UTF16PtrFromString("O:" + userText + "D:P(A;;FA;;;" + userText + ")(A;;FA;;;SY)")
	var descriptor uintptr
	result, _, _ := catalogConvertSDDL.Call(
		uintptr(unsafe.Pointer(sddl)), catalogDescriptorRevision,
		uintptr(unsafe.Pointer(&descriptor)), 0,
	)
	if result == 0 {
		return newError(CodePermission, "catalog-acl", "")
	}
	defer catalogLocalFree.Call(descriptor)
	pathPointer, _ := syscall.UTF16PtrFromString(path)
	result, _, _ = catalogSetFileSecurity.Call(
		uintptr(unsafe.Pointer(pathPointer)),
		catalogOwnerInformation|catalogDACLInformation|catalogProtectedDACL,
		descriptor,
	)
	if result == 0 {
		return newError(CodePermission, "catalog-acl", "")
	}
	return nil
}

func verifyCatalogFile(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
		return newError(CodePermission, "catalog-type", "")
	}
	userSID, cleanupUser, err := catalogCurrentUserSID()
	if err != nil {
		return err
	}
	defer cleanupUser()
	systemSID, cleanupSystem, err := catalogStringSID("S-1-5-18")
	if err != nil {
		return err
	}
	defer cleanupSystem()
	pathPointer, _ := syscall.UTF16PtrFromString(path)
	var owner, dacl, descriptor uintptr
	status, _, _ := catalogGetNamedSecurityInfo.Call(
		uintptr(unsafe.Pointer(pathPointer)), catalogFileObject,
		catalogOwnerInformation|catalogDACLInformation,
		uintptr(unsafe.Pointer(&owner)), 0,
		uintptr(unsafe.Pointer(&dacl)), 0,
		uintptr(unsafe.Pointer(&descriptor)),
	)
	if status != 0 || descriptor == 0 {
		return newError(CodePermission, "catalog-acl", "")
	}
	defer catalogLocalFree.Call(descriptor)
	if !catalogSIDsEqual(owner, userSID) || dacl == 0 {
		return newError(CodePermission, "catalog-owner", "")
	}
	acl := (*catalogACL)(unsafe.Pointer(dacl))
	if acl.Count != 2 {
		return newError(CodePermission, "catalog-acl", "")
	}
	seenUser, seenSystem := false, false
	for index := uint16(0); index < acl.Count; index++ {
		var acePointer uintptr
		result, _, _ := catalogGetAce.Call(dacl, uintptr(index), uintptr(unsafe.Pointer(&acePointer)))
		if result == 0 || acePointer == 0 {
			return newError(CodePermission, "catalog-acl", "")
		}
		ace := (*catalogAllowedACE)(unsafe.Pointer(acePointer))
		if ace.Type != catalogAllowedACEType || ace.Mask != catalogFileAllAccess {
			return newError(CodePermission, "catalog-acl", "")
		}
		sid := uintptr(unsafe.Pointer(&ace.SIDStart))
		switch {
		case catalogSIDsEqual(sid, userSID):
			seenUser = true
		case catalogSIDsEqual(sid, systemSID):
			seenSystem = true
		default:
			return newError(CodePermission, "catalog-acl", "")
		}
	}
	if !seenUser || !seenSystem {
		return newError(CodePermission, "catalog-acl", "")
	}
	return nil
}

func catalogCurrentUserSID() (uintptr, func(), error) {
	process, _, _ := catalogGetCurrentProcess.Call()
	var token uintptr
	result, _, _ := catalogOpenProcessToken.Call(process, catalogTokenQuery, uintptr(unsafe.Pointer(&token)))
	if result == 0 {
		return 0, nil, newError(CodePermission, "catalog-token", "")
	}
	var size uint32
	_, _, _ = catalogGetTokenInformation.Call(token, catalogTokenUser, 0, 0, uintptr(unsafe.Pointer(&size)))
	buffer := make([]byte, size)
	result, _, _ = catalogGetTokenInformation.Call(token, catalogTokenUser, uintptr(unsafe.Pointer(&buffer[0])), uintptr(size), uintptr(unsafe.Pointer(&size)))
	_ = syscall.CloseHandle(syscall.Handle(token))
	if result == 0 {
		return 0, nil, newError(CodePermission, "catalog-token", "")
	}
	user := (*catalogTokenUserValue)(unsafe.Pointer(&buffer[0]))
	return user.SID, func() { runtime.KeepAlive(buffer) }, nil
}

func catalogStringSID(value string) (uintptr, func(), error) {
	pointer, _ := syscall.UTF16PtrFromString(value)
	var sid uintptr
	result, _, _ := catalogConvertStringSID.Call(uintptr(unsafe.Pointer(pointer)), uintptr(unsafe.Pointer(&sid)))
	if result == 0 {
		return 0, nil, newError(CodePermission, "catalog-sid", "")
	}
	return sid, func() { catalogLocalFree.Call(sid) }, nil
}

func catalogSIDString(sid uintptr) (string, error) {
	var text uintptr
	result, _, _ := catalogConvertSIDToString.Call(sid, uintptr(unsafe.Pointer(&text)))
	if result == 0 {
		return "", newError(CodePermission, "catalog-sid", "")
	}
	defer catalogLocalFree.Call(text)
	return syscall.UTF16ToString((*[256]uint16)(unsafe.Pointer(text))[:]), nil
}

func catalogSIDsEqual(left, right uintptr) bool {
	result, _, _ := catalogEqualSID.Call(left, right)
	return result != 0
}

func syncCatalogDirectory(string) error { return nil }
