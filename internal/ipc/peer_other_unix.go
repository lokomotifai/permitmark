//go:build !windows && !linux && !darwin

package ipc

import (
	"errors"
	"net"
)

func unixPeerUID(*net.UnixConn) (uint32, error) { return 0, errors.New("peer credentials unsupported") }
