//go:build !windows

package ipc

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

type unixListener struct {
	listener *net.UnixListener
	endpoint string
	uid      uint32
}

func Listen(endpoint string) (Listener, error) {
	if endpoint == "" || !filepath.IsAbs(endpoint) {
		return nil, ErrUnsafeEndpoint
	}
	directory := filepath.Dir(endpoint)
	if err := secureRuntimeDirectory(directory); err != nil {
		return nil, err
	}
	if info, err := os.Lstat(endpoint); err == nil {
		if info.Mode()&os.ModeSymlink != 0 || info.Mode()&os.ModeSocket == 0 {
			return nil, ErrUnsafeEndpoint
		}
		stat, ok := info.Sys().(*syscall.Stat_t)
		if !ok || stat.Uid != uint32(os.Geteuid()) || info.Mode().Perm() != 0o600 {
			return nil, ErrUnsafeEndpoint
		}
		connection, dialErr := net.DialTimeout("unix", endpoint, 100*time.Millisecond)
		if dialErr == nil {
			_ = connection.Close()
			return nil, ErrAlreadyRunning
		}
		if removeErr := os.Remove(endpoint); removeErr != nil {
			return nil, ErrUnsafeEndpoint
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, ErrUnsafeEndpoint
	}
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: endpoint, Net: "unix"})
	if err != nil {
		return nil, ErrUnavailable
	}
	if err := os.Chmod(endpoint, 0o600); err != nil {
		_ = listener.Close()
		_ = os.Remove(endpoint)
		return nil, ErrUnsafeEndpoint
	}
	if err := verifyUnixEndpoint(endpoint); err != nil {
		_ = listener.Close()
		_ = os.Remove(endpoint)
		return nil, err
	}
	return &unixListener{listener: listener, endpoint: endpoint, uid: uint32(os.Geteuid())}, nil
}

func (listener *unixListener) Accept() (deadlineConn, error) {
	for {
		connection, err := listener.listener.AcceptUnix()
		if err != nil {
			return nil, err
		}
		uid, err := unixPeerUID(connection)
		if err != nil || authorizeUnixPeer(uid, listener.uid) != nil {
			_ = connection.Close()
			continue
		}
		return connection, nil
	}
}
func (listener *unixListener) Close() error {
	err := listener.listener.Close()
	removeErr := os.Remove(listener.endpoint)
	if err != nil {
		return err
	}
	if removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
		return removeErr
	}
	return nil
}
func (listener *unixListener) Endpoint() string { return listener.endpoint }

func dialEndpoint(ctx context.Context, endpoint string) (deadlineConn, error) {
	if err := verifyUnixEndpoint(endpoint); err != nil {
		return nil, err
	}
	dialer := net.Dialer{}
	connection, err := dialer.DialContext(ctx, "unix", endpoint)
	if err != nil {
		return nil, ErrUnavailable
	}
	unixConnection, ok := connection.(*net.UnixConn)
	if !ok {
		_ = connection.Close()
		return nil, ErrUnavailable
	}
	uid, err := unixPeerUID(unixConnection)
	if err != nil || authorizeUnixPeer(uid, uint32(os.Geteuid())) != nil {
		_ = connection.Close()
		return nil, ErrPeerIdentity
	}
	return unixConnection, nil
}

func authorizeUnixPeer(actual, expected uint32) error {
	if actual != expected {
		return ErrPeerIdentity
	}
	return nil
}

func secureRuntimeDirectory(directory string) error {
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return ErrUnsafeEndpoint
	}
	info, err := os.Lstat(directory)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return ErrUnsafeEndpoint
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || stat.Uid != uint32(os.Geteuid()) {
		return ErrUnsafeEndpoint
	}
	if err := os.Chmod(directory, 0o700); err != nil {
		return ErrUnsafeEndpoint
	}
	return nil
}

func verifyUnixEndpoint(endpoint string) error {
	info, err := os.Lstat(endpoint)
	if err != nil || info.Mode()&os.ModeSymlink != 0 || info.Mode()&os.ModeSocket == 0 || info.Mode().Perm() != 0o600 {
		return ErrUnsafeEndpoint
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || stat.Uid != uint32(os.Geteuid()) {
		return ErrUnsafeEndpoint
	}
	return nil
}
