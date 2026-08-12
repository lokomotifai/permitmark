//go:build windows

package secret

import (
	"syscall"
	"unsafe"
)

func replaceFile(source, destination string) error {
	sourcePointer, err := syscall.UTF16PtrFromString(source)
	if err != nil {
		return err
	}
	destinationPointer, err := syscall.UTF16PtrFromString(destination)
	if err != nil {
		return err
	}
	kernel := syscall.NewLazyDLL("kernel32.dll")
	moveFile := kernel.NewProc("MoveFileExW")
	result, _, callErr := moveFile.Call(
		uintptr(unsafe.Pointer(sourcePointer)),
		uintptr(unsafe.Pointer(destinationPointer)),
		uintptr(0x1|0x8),
	)
	if result == 0 {
		return callErr
	}
	return nil
}
