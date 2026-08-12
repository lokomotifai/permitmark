//go:build windows

package ipc

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
)

const (
	createNewProcessGroup = 0x00000200
	detachedProcess       = 0x00000008
)

type windowsStartupLock struct {
	file       *os.File
	overlapped windows.Overlapped
}

func acquireStartupLock(ctx context.Context, path string) (startupLock, error) {
	if err := prepareLockPath(path); err != nil {
		return nil, err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, ErrUnsafeEndpoint
	}
	lock := &windowsStartupLock{file: file}
	for {
		err = windows.LockFileEx(windows.Handle(file.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, &lock.overlapped)
		if err == nil {
			return lock, nil
		}
		if !errors.Is(err, windows.ERROR_LOCK_VIOLATION) {
			file.Close()
			return nil, ErrUnavailable
		}
		select {
		case <-ctx.Done():
			file.Close()
			return nil, ErrUnavailable
		case <-time.After(10 * time.Millisecond):
		}
	}
}

func (lock *windowsStartupLock) Close() error {
	_ = windows.UnlockFileEx(windows.Handle(lock.file.Fd()), 0, 1, 0, &lock.overlapped)
	return lock.file.Close()
}

func StartDetached(executable string, args ...string) error {
	if executable == "" {
		return ErrUnavailable
	}
	command := exec.Command(executable, args...)
	command.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNewProcessGroup | detachedProcess, HideWindow: true}
	if err := command.Start(); err != nil {
		return ErrUnavailable
	}
	if err := command.Process.Release(); err != nil {
		return ErrUnavailable
	}
	return nil
}
