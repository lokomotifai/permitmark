// Package ipc implements PermitMark's authenticated, local-only broker protocol.
package ipc

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"time"
)

const (
	ProtocolVersion  = uint64(1)
	MaxFrameBytes    = 1 << 20
	defaultIOTimeout = 5 * time.Second
)

var (
	ErrProtocol       = errors.New("permitmark ipc: protocol error")
	ErrFrameTooLarge  = errors.New("permitmark ipc: frame too large")
	ErrPeerIdentity   = errors.New("permitmark ipc: peer identity mismatch")
	ErrAlreadyRunning = errors.New("permitmark ipc: broker already running")
	ErrUnsafeEndpoint = errors.New("permitmark ipc: unsafe endpoint")
	ErrUnavailable    = errors.New("permitmark ipc: unavailable")
)

type Request struct {
	ProtocolVersion uint64          `json:"protocol_version"`
	RequestID       string          `json:"request_id"`
	Method          string          `json:"method"`
	Body            json.RawMessage `json:"body"`
}

type Response struct {
	ProtocolVersion uint64          `json:"protocol_version"`
	RequestID       string          `json:"request_id"`
	OK              bool            `json:"ok"`
	ErrorCode       string          `json:"error_code,omitempty"`
	Body            json.RawMessage `json:"body"`
}

type deadlineConn interface {
	io.ReadWriteCloser
	SetDeadline(time.Time) error
}

func NewRequest(requestID, method string, body any) (Request, error) {
	if !validToken(requestID, 128) || !validToken(method, 64) {
		return Request{}, ErrProtocol
	}
	encoded, err := json.Marshal(body)
	if err != nil || len(encoded) == 0 {
		return Request{}, ErrProtocol
	}
	return Request{ProtocolVersion: ProtocolVersion, RequestID: requestID, Method: method, Body: encoded}, nil
}

func NewResponse(request Request, body any) (Response, error) {
	encoded, err := json.Marshal(body)
	if err != nil || len(encoded) == 0 {
		return Response{}, ErrProtocol
	}
	return Response{ProtocolVersion: ProtocolVersion, RequestID: request.RequestID, OK: true, Body: encoded}, nil
}

func ErrorResponse(request Request, code string) Response {
	if !validToken(code, 64) {
		code = "internal"
	}
	return Response{ProtocolVersion: ProtocolVersion, RequestID: request.RequestID, OK: false, ErrorCode: code, Body: json.RawMessage(`{}`)}
}

func WriteRequest(writer io.Writer, request Request) error    { return writeFrame(writer, request) }
func WriteResponse(writer io.Writer, response Response) error { return writeFrame(writer, response) }

func ReadRequest(reader io.Reader) (Request, error) {
	data, err := readFrame(reader)
	if err != nil {
		return Request{}, err
	}
	var request Request
	if err := decodeCanonical(data, &request); err != nil || request.ProtocolVersion != ProtocolVersion || !validToken(request.RequestID, 128) || !validToken(request.Method, 64) || len(request.Body) == 0 {
		return Request{}, ErrProtocol
	}
	return request, nil
}

func ReadResponse(reader io.Reader) (Response, error) {
	data, err := readFrame(reader)
	if err != nil {
		return Response{}, err
	}
	var response Response
	if err := decodeCanonical(data, &response); err != nil || response.ProtocolVersion != ProtocolVersion || !validToken(response.RequestID, 128) || len(response.Body) == 0 || (!response.OK && !validToken(response.ErrorCode, 64)) || (response.OK && response.ErrorCode != "") {
		return Response{}, ErrProtocol
	}
	return response, nil
}

// DecodeBody rejects unknown fields, duplicate names, non-canonical field
// ordering, trailing data, and insignificant whitespace.
func DecodeBody(raw json.RawMessage, target any) error {
	return decodeCanonical(raw, target)
}

func writeFrame(writer io.Writer, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return ErrProtocol
	}
	if len(data) == 0 || len(data) > MaxFrameBytes {
		return ErrFrameTooLarge
	}
	var prefix [4]byte
	binary.BigEndian.PutUint32(prefix[:], uint32(len(data)))
	if err := writeAll(writer, prefix[:]); err != nil {
		return ErrUnavailable
	}
	if err := writeAll(writer, data); err != nil {
		return ErrUnavailable
	}
	return nil
}

func readFrame(reader io.Reader) ([]byte, error) {
	var prefix [4]byte
	if _, err := io.ReadFull(reader, prefix[:]); err != nil {
		return nil, ErrUnavailable
	}
	size := binary.BigEndian.Uint32(prefix[:])
	if size == 0 || size > MaxFrameBytes {
		return nil, ErrFrameTooLarge
	}
	data := make([]byte, int(size))
	if _, err := io.ReadFull(reader, data); err != nil {
		return nil, ErrUnavailable
	}
	return data, nil
}

func decodeCanonical(data []byte, target any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return ErrProtocol
	}
	if decoder.Decode(&struct{}{}) != io.EOF {
		return ErrProtocol
	}
	encoded, err := json.Marshal(target)
	if err != nil || !bytes.Equal(encoded, data) {
		return ErrProtocol
	}
	return nil
}

func writeAll(writer io.Writer, data []byte) error {
	for len(data) > 0 {
		written, err := writer.Write(data)
		if err != nil {
			return err
		}
		if written <= 0 {
			return io.ErrShortWrite
		}
		data = data[written:]
	}
	return nil
}

func validToken(value string, maximum int) bool {
	if len(value) < 1 || len(value) > maximum {
		return false
	}
	for index := range len(value) {
		character := value[index]
		if character < 0x21 || character > 0x7e || character == '\\' || character == '"' {
			return false
		}
	}
	return true
}

func setDeadline(ctx context.Context, connection deadlineConn) {
	deadline := time.Now().Add(defaultIOTimeout)
	if requested, ok := ctx.Deadline(); ok && requested.Before(deadline) {
		deadline = requested
	}
	_ = connection.SetDeadline(deadline)
}
