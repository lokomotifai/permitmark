package ipc

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
)

type Listener interface {
	Accept() (deadlineConn, error)
	Close() error
	Endpoint() string
}

type Handler interface {
	Handle(context.Context, Request) Response
}

type HandlerFunc func(context.Context, Request) Response

func (function HandlerFunc) Handle(ctx context.Context, request Request) Response {
	return function(ctx, request)
}

type Server struct {
	listener Listener
	handler  Handler
	closed   chan struct{}
	once     sync.Once
	wait     sync.WaitGroup
}

func NewServer(listener Listener, handler Handler) (*Server, error) {
	if listener == nil || handler == nil {
		return nil, ErrUnavailable
	}
	return &Server{listener: listener, handler: handler, closed: make(chan struct{})}, nil
}

func (server *Server) Serve() error {
	for {
		connection, err := server.listener.Accept()
		if err != nil {
			select {
			case <-server.closed:
				return nil
			default:
				return err
			}
		}
		server.wait.Add(1)
		go func() {
			defer server.wait.Done()
			defer func() { _ = connection.Close() }()
			ctx := context.Background()
			setDeadline(ctx, connection)
			request, err := ReadRequest(connection)
			if err != nil {
				return
			}
			response := server.handler.Handle(ctx, request)
			if response.ProtocolVersion != ProtocolVersion || response.RequestID != request.RequestID {
				response = ErrorResponse(request, "internal")
			}
			_ = WriteResponse(connection, response)
		}()
	}
}

func (server *Server) Close() error {
	var result error
	server.once.Do(func() { close(server.closed); result = server.listener.Close(); server.wait.Wait() })
	return result
}

type Client struct{ endpoint string }

func NewClient(endpoint string) Client { return Client{endpoint: endpoint} }

func (client Client) Call(ctx context.Context, request Request, target any) error {
	connection, err := dialEndpoint(ctx, client.endpoint)
	if err != nil {
		return err
	}
	defer func() { _ = connection.Close() }()
	setDeadline(ctx, connection)
	if writeErr := WriteRequest(connection, request); writeErr != nil {
		return writeErr
	}
	response, err := ReadResponse(connection)
	if err != nil {
		return err
	}
	if response.RequestID != request.RequestID {
		return ErrProtocol
	}
	if !response.OK {
		return &RemoteError{Code: response.ErrorCode}
	}
	if target == nil {
		var empty map[string]json.RawMessage
		return DecodeBody(response.Body, &empty)
	}
	return DecodeBody(response.Body, target)
}

type RemoteError struct{ Code string }

func (err *RemoteError) Error() string { return "permitmark ipc: remote " + err.Code }

func RemoteErrorCode(err error) (string, bool) {
	var remote *RemoteError
	if !errors.As(err, &remote) {
		return "", false
	}
	return remote.Code, true
}
