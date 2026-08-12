//go:build !windows

package ipc

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

type unixStartupLock struct{ file *os.File }

func acquireStartupLock(ctx context.Context, path string) (startupLock, error) {
	if err := prepareLockPath(path); err != nil {
		return nil, err
	}
	fd, err := unix.Open(path, unix.O_CREAT|unix.O_RDWR|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0o600)
	if err != nil {
		return nil, ErrUnsafeEndpoint
	}
	file := os.NewFile(uintptr(fd), path)
	if chmodErr := file.Chmod(0o600); chmodErr != nil {
		_ = file.Close()
		return nil, ErrUnsafeEndpoint
	}
	for {
		err = unix.Flock(fd, unix.LOCK_EX|unix.LOCK_NB)
		if err == nil {
			return &unixStartupLock{file: file}, nil
		}
		if !errors.Is(err, unix.EWOULDBLOCK) && !errors.Is(err, unix.EAGAIN) {
			_ = file.Close()
			return nil, ErrUnavailable
		}
		select {
		case <-ctx.Done():
			_ = file.Close()
			return nil, ErrUnavailable
		case <-time.After(10 * time.Millisecond):
		}
	}
}

func (lock *unixStartupLock) Close() error {
	_ = unix.Flock(int(lock.file.Fd()), unix.LOCK_UN)
	return lock.file.Close()
}

func StartDetached(executable string, args ...string) error {
	if executable == "" {
		return ErrUnavailable
	}
	null, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		return ErrUnavailable
	}
	defer func() { _ = null.Close() }()
	command := exec.Command(executable, args...)
	command.Stdin, command.Stdout, command.Stderr = null, null, null
	command.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := command.Start(); err != nil {
		return ErrUnavailable
	}
	if err := command.Process.Release(); err != nil {
		return ErrUnavailable
	}
	return nil
}
