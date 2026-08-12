//go:build !darwin && !linux && !windows

package secret

func disableTerminalEcho(uintptr) (func(), bool, error) {
	return func() {}, false, nil
}
