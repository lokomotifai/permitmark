//go:build !windows

package ipc

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"net"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestCanonicalLengthPrefixedProtocol(t *testing.T) {
	request, err := NewRequest("request-1", "health", struct{}{})
	if err != nil {
		t.Fatal(err)
	}
	var wire bytes.Buffer
	if writeErr := WriteRequest(&wire, request); writeErr != nil {
		t.Fatal(writeErr)
	}
	if got := binary.BigEndian.Uint32(wire.Bytes()[:4]); int(got) != wire.Len()-4 {
		t.Fatalf("length=%d wire=%d", got, wire.Len())
	}
	decoded, err := ReadRequest(&wire)
	if err != nil || decoded.RequestID != request.RequestID {
		t.Fatalf("decoded=%#v err=%v", decoded, err)
	}
	for _, invalid := range []string{
		` {"protocol_version":1,"request_id":"x","method":"health","body":{}}`,
		`{"request_id":"x","protocol_version":1,"method":"health","body":{}}`,
		`{"protocol_version":1,"request_id":"x","method":"health","body":{},"extra":1}`,
	} {
		var framed bytes.Buffer
		var prefix [4]byte
		binary.BigEndian.PutUint32(prefix[:], uint32(len(invalid)))
		framed.Write(prefix[:])
		framed.WriteString(invalid)
		if _, err := ReadRequest(&framed); !errors.Is(err, ErrProtocol) {
			t.Errorf("invalid accepted: %q (%v)", invalid, err)
		}
	}
	var oversized bytes.Buffer
	var prefix [4]byte
	binary.BigEndian.PutUint32(prefix[:], MaxFrameBytes+1)
	oversized.Write(prefix[:])
	if _, err := ReadRequest(&oversized); !errors.Is(err, ErrFrameTooLarge) {
		t.Fatalf("oversized=%v", err)
	}
}

func TestUnixSocketPermissionsPeerAndStaleRecovery(t *testing.T) {
	base, err := os.MkdirTemp("/tmp", "pm-ipc-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(base) })
	root := filepath.Join(base, "run")
	endpoint := filepath.Join(root, "broker.sock")
	listener, err := Listen(endpoint)
	if err != nil {
		t.Fatal(err)
	}
	rootInfo, _ := os.Stat(root)
	socketInfo, _ := os.Stat(endpoint)
	if rootInfo.Mode().Perm() != 0o700 || socketInfo.Mode().Perm() != 0o600 {
		t.Fatalf("modes root=%o socket=%o", rootInfo.Mode().Perm(), socketInfo.Mode().Perm())
	}
	server, _ := NewServer(listener, HandlerFunc(func(_ context.Context, request Request) Response {
		return mustIPCResponse(t, request, struct {
			Pong bool `json:"pong"`
		}{true})
	}))
	done := make(chan error, 1)
	go func() { done <- server.Serve() }()
	request, _ := NewRequest("native-peer", "ping", struct{}{})
	var response struct {
		Pong bool `json:"pong"`
	}
	if callErr := NewClient(endpoint).Call(context.Background(), request, &response); callErr != nil || !response.Pong {
		t.Fatalf("call=%#v %v", response, callErr)
	}
	if closeErr := server.Close(); closeErr != nil {
		t.Fatal(closeErr)
	}
	<-done

	stale, err := net.ListenUnix("unix", &net.UnixAddr{Name: endpoint, Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	stale.SetUnlinkOnClose(false)
	if chmodErr := os.Chmod(endpoint, 0o600); chmodErr != nil {
		t.Fatal(chmodErr)
	}
	if closeErr := stale.Close(); closeErr != nil {
		t.Fatal(closeErr)
	}
	recovered, err := Listen(endpoint)
	if err != nil {
		t.Fatalf("stale recovery: %v", err)
	}
	_ = recovered.Close()

	target := filepath.Join(root, "target")
	if err := os.WriteFile(target, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, endpoint); err != nil {
		t.Fatal(err)
	}
	if _, err := Listen(endpoint); !errors.Is(err, ErrUnsafeEndpoint) {
		t.Fatalf("symlink endpoint accepted: %v", err)
	}
}

func TestEnsureRunningHundredSimultaneousStarters(t *testing.T) {
	base, err := os.MkdirTemp("/tmp", "pm-start-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(base) })
	root := filepath.Join(base, "run")
	endpoint := filepath.Join(root, "broker.sock")
	lock := filepath.Join(root, "startup.lock")
	var starts atomic.Int64
	var server *Server
	var serveDone chan error
	var mu sync.Mutex
	start := func() error {
		starts.Add(1)
		listener, err := Listen(endpoint)
		if err != nil {
			return err
		}
		created, _ := NewServer(listener, HandlerFunc(func(_ context.Context, request Request) Response {
			return mustIPCResponse(t, request, struct {
				Status string `json:"status"`
			}{"live"})
		}))
		mu.Lock()
		server = created
		serveDone = make(chan error, 1)
		mu.Unlock()
		go func() { serveDone <- created.Serve() }()
		return nil
	}
	probe := func(ctx context.Context, client Client) error {
		request, _ := NewRequest("starter", "health", struct{}{})
		var response struct {
			Status string `json:"status"`
		}
		if err := client.Call(ctx, request, &response); err != nil {
			return err
		}
		if response.Status != "live" {
			return ErrProtocol
		}
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	errorsCh := make(chan error, 100)
	var wait sync.WaitGroup
	for range 100 {
		wait.Add(1)
		go func() { defer wait.Done(); errorsCh <- EnsureRunning(ctx, endpoint, lock, start, probe) }()
	}
	wait.Wait()
	close(errorsCh)
	for err := range errorsCh {
		if err != nil {
			t.Fatal(err)
		}
	}
	if starts.Load() != 1 {
		t.Fatalf("starts=%d want=1", starts.Load())
	}
	mu.Lock()
	_ = server.Close()
	done := serveDone
	mu.Unlock()
	<-done
}

func mustIPCResponse(t *testing.T, request Request, body any) Response {
	t.Helper()
	response, err := NewResponse(request, body)
	if err != nil {
		t.Fatal(err)
	}
	return response
}
