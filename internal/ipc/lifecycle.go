package ipc

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"time"
)

const DefaultStartupTimeout = 3 * time.Second

type StartFunc func() error
type ProbeFunc func(context.Context, Client) error

// EnsureRunning performs at most one start attempt while holding the per-user
// startup lock. Contending callers re-probe after acquiring the same lock.
func EnsureRunning(ctx context.Context, endpoint, lockPath string, start StartFunc, probe ProbeFunc) error {
	if start == nil || probe == nil || endpoint == "" || lockPath == "" || !filepath.IsAbs(lockPath) {
		return ErrUnsafeEndpoint
	}
	if probe(ctx, NewClient(endpoint)) == nil {
		return nil
	}
	lock, err := acquireStartupLock(ctx, lockPath)
	if err != nil {
		return err
	}
	defer func() { _ = lock.Close() }()
	if probe(ctx, NewClient(endpoint)) == nil {
		return nil
	}
	if err := start(); err != nil {
		return ErrUnavailable
	}
	interval := 10 * time.Millisecond
	for {
		if probe(ctx, NewClient(endpoint)) == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return ErrUnavailable
		case <-time.After(interval):
			if interval < 100*time.Millisecond {
				interval *= 2
			}
		}
	}
}

func DefaultStartupLock(endpoint string) string {
	return filepath.Join(filepath.Dir(endpoint), "startup.lock")
}

func prepareLockPath(path string) error {
	directory := filepath.Dir(path)
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return ErrUnsafeEndpoint
	}
	info, err := os.Lstat(directory)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return ErrUnsafeEndpoint
	}
	if info, err := os.Lstat(path); err == nil {
		if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
			return ErrUnsafeEndpoint
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return ErrUnsafeEndpoint
	}
	return nil
}

type startupLock interface{ Close() error }
