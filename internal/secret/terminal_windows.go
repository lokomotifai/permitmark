//go:build windows

package secret

import (
	"syscall"
	"unsafe"
)

const windowsEnableEchoInput = 0x0004

func disableTerminalEcho(descriptor uintptr) (func(), bool, error) {
	kernel := syscall.NewLazyDLL("kernel32.dll")
	getMode := kernel.NewProc("GetConsoleMode")
	setMode := kernel.NewProc("SetConsoleMode")
	handle := syscall.Handle(descriptor)
	var mode uint32
	result, _, callErr := getMode.Call(uintptr(handle), uintptr(unsafe.Pointer(&mode)))
	if result == 0 {
		return func() {}, false, nil
	}
	original := mode
	result, _, callErr = setMode.Call(uintptr(handle), uintptr(mode&^windowsEnableEchoInput))
	if result == 0 {
		return nil, false, callErr
	}
	return func() {
		_, _, _ = setMode.Call(uintptr(handle), uintptr(original))
	}, true, nil
}
