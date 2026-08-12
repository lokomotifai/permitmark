//go:build darwin

package secret

import (
	"syscall"
	"unsafe"
)

func disableTerminalEcho(descriptor uintptr) (func(), bool, error) {
	var state syscall.Termios
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, descriptor, syscall.TIOCGETA, uintptr(unsafe.Pointer(&state)))
	if errno != 0 {
		if errno == syscall.ENOTTY {
			return func() {}, false, nil
		}
		return nil, false, errno
	}
	original := state
	state.Lflag &^= syscall.ECHO
	_, _, errno = syscall.Syscall(syscall.SYS_IOCTL, descriptor, syscall.TIOCSETA, uintptr(unsafe.Pointer(&state)))
	if errno != 0 {
		return nil, false, errno
	}
	return func() {
		_, _, _ = syscall.Syscall(syscall.SYS_IOCTL, descriptor, syscall.TIOCSETA, uintptr(unsafe.Pointer(&original)))
	}, true, nil
}
