//go:build windows

package ipc

import (
	"context"
	"errors"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const pipeMode = windows.PIPE_TYPE_BYTE | windows.PIPE_READMODE_BYTE | windows.PIPE_WAIT | windows.PIPE_REJECT_REMOTE_CLIENTS

type windowsListener struct {
	endpoint string
	security *windows.SECURITY_DESCRIPTOR
	userSID  *windows.SID
	mu       sync.Mutex
	next     windows.Handle
	closed   bool
}

type windowsPipeConnection struct {
	file     *os.File
	endpoint string
}

func (connection *windowsPipeConnection) Read(data []byte) (int, error) {
	return connection.file.Read(data)
}
func (connection *windowsPipeConnection) Write(data []byte) (int, error) {
	return connection.file.Write(data)
}
func (connection *windowsPipeConnection) Close() error { return connection.file.Close() }
func (connection *windowsPipeConnection) SetDeadline(deadline time.Time) error {
	return connection.file.SetDeadline(deadline)
}

func Listen(endpoint string) (Listener, error) {
	if !validPipeName(endpoint) {
		return nil, ErrUnsafeEndpoint
	}
	user, err := currentUserSID()
	if err != nil {
		return nil, ErrPeerIdentity
	}
	security, err := windows.SecurityDescriptorFromString("O:" + user.String() + "D:P(A;;GA;;;" + user.String() + ")(A;;GA;;;SY)")
	if err != nil {
		return nil, ErrUnsafeEndpoint
	}
	listener := &windowsListener{endpoint: endpoint, security: security, userSID: user}
	handle, err := listener.create(true)
	if err != nil {
		return nil, err
	}
	listener.next = handle
	return listener, nil
}

func (listener *windowsListener) create(first bool) (windows.Handle, error) {
	name, err := windows.UTF16PtrFromString(listener.endpoint)
	if err != nil {
		return 0, ErrUnsafeEndpoint
	}
	attributes := &windows.SecurityAttributes{Length: uint32(unsafe.Sizeof(windows.SecurityAttributes{})), SecurityDescriptor: listener.security}
	flags := uint32(windows.PIPE_ACCESS_DUPLEX)
	if first {
		flags |= windows.FILE_FLAG_FIRST_PIPE_INSTANCE
	}
	handle, err := windows.CreateNamedPipe(name, flags, pipeMode, 255, MaxFrameBytes+4, MaxFrameBytes+4, 1000, attributes)
	runtime.KeepAlive(listener.security)
	if err != nil {
		if errors.Is(err, windows.ERROR_ACCESS_DENIED) || errors.Is(err, windows.ERROR_PIPE_BUSY) {
			return 0, ErrAlreadyRunning
		}
		return 0, ErrUnavailable
	}
	return handle, nil
}

func (listener *windowsListener) Accept() (deadlineConn, error) {
	listener.mu.Lock()
	if listener.closed {
		listener.mu.Unlock()
		return nil, ErrUnavailable
	}
	handle := listener.next
	listener.next = 0
	listener.mu.Unlock()
	if err := windows.ConnectNamedPipe(handle, nil); err != nil && !errors.Is(err, windows.ERROR_PIPE_CONNECTED) {
		windows.CloseHandle(handle)
		return nil, ErrUnavailable
	}
	if err := verifyNamedPipePeer(handle, true, listener.userSID); err != nil {
		windows.DisconnectNamedPipe(handle)
		windows.CloseHandle(handle)
		return nil, err
	}
	listener.mu.Lock()
	if !listener.closed {
		next, err := listener.create(false)
		if err != nil {
			listener.mu.Unlock()
			windows.DisconnectNamedPipe(handle)
			windows.CloseHandle(handle)
			return nil, err
		}
		listener.next = next
	}
	listener.mu.Unlock()
	file := os.NewFile(uintptr(handle), listener.endpoint)
	return &windowsPipeConnection{file: file, endpoint: listener.endpoint}, nil
}

func (listener *windowsListener) Close() error {
	listener.mu.Lock()
	if listener.closed {
		listener.mu.Unlock()
		return nil
	}
	listener.closed = true
	handle := listener.next
	listener.next = 0
	listener.mu.Unlock()
	if handle != 0 {
		_ = windows.CloseHandle(handle)
	}
	return nil
}
func (listener *windowsListener) Endpoint() string { return listener.endpoint }

func dialEndpoint(ctx context.Context, endpoint string) (deadlineConn, error) {
	if !validPipeName(endpoint) {
		return nil, ErrUnsafeEndpoint
	}
	name, _ := windows.UTF16PtrFromString(endpoint)
	for {
		handle, err := windows.CreateFile(name, windows.GENERIC_READ|windows.GENERIC_WRITE, 0, nil, windows.OPEN_EXISTING, 0, 0)
		if err == nil {
			user, userErr := currentUserSID()
			if userErr != nil || verifyNamedPipePeer(handle, false, user) != nil {
				windows.CloseHandle(handle)
				return nil, ErrPeerIdentity
			}
			return &windowsPipeConnection{file: os.NewFile(uintptr(handle), endpoint), endpoint: endpoint}, nil
		}
		if !errors.Is(err, windows.ERROR_PIPE_BUSY) && !errors.Is(err, windows.ERROR_FILE_NOT_FOUND) {
			return nil, ErrUnavailable
		}
		select {
		case <-ctx.Done():
			return nil, ErrUnavailable
		case <-time.After(10 * time.Millisecond):
		}
	}
}

func verifyNamedPipePeer(pipe windows.Handle, client bool, expected *windows.SID) error {
	var processID uint32
	var err error
	if client {
		err = windows.GetNamedPipeClientProcessId(pipe, &processID)
	} else {
		err = windows.GetNamedPipeServerProcessId(pipe, &processID)
	}
	if err != nil || processID == 0 {
		return ErrPeerIdentity
	}
	process, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, processID)
	if err != nil {
		return ErrPeerIdentity
	}
	defer windows.CloseHandle(process)
	var token windows.Token
	if err := windows.OpenProcessToken(process, windows.TOKEN_QUERY, &token); err != nil {
		return ErrPeerIdentity
	}
	defer token.Close()
	user, err := token.GetTokenUser()
	if err != nil || !user.User.Sid.Equals(expected) {
		return ErrPeerIdentity
	}
	return nil
}

func currentUserSID() (*windows.SID, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, err
	}
	return user.User.Sid.Copy()
}

func validPipeName(endpoint string) bool {
	if !strings.HasPrefix(endpoint, `\\.\pipe\permitmark-`) || len(endpoint) > 240 {
		return false
	}
	for _, character := range endpoint[len(`\\.\pipe\`):] {
		if (character < 'a' || character > 'z') && (character < '0' || character > '9') && character != '-' {
			return false
		}
	}
	return true
}
