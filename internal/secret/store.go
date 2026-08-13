package secret

import (
	"context"
	"errors"

	"github.com/lexfrei/keychain"
)

const Service = "ai.lokomotif.permitmark"

type store interface {
	Set(context.Context, string, string, []byte) error
	Get(context.Context, string, string) ([]byte, error)
	Delete(context.Context, string, string) error
}

// nativeStore has no options, logger, alternate provider, or fallback. New()
// selects the library's silent native default backend for the current OS.
type nativeStore struct {
	keychain *keychain.Keychain
}

func newNativeStore() store {
	return &nativeStore{keychain: keychain.New()}
}

func (backend *nativeStore) Set(ctx context.Context, service, account string, value []byte) error {
	if err := ctx.Err(); err != nil {
		return newError(CodeUnavailable, "set", "")
	}
	return classifyNative("set", backend.keychain.Set(service, account, value))
}

func (backend *nativeStore) Get(ctx context.Context, service, account string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, newError(CodeUnavailable, "get", "")
	}
	value, err := backend.keychain.Get(service, account)
	if err != nil {
		return nil, classifyNative("get", err)
	}
	return value, nil
}

func (backend *nativeStore) Delete(ctx context.Context, service, account string) error {
	if err := ctx.Err(); err != nil {
		return newError(CodeUnavailable, "delete", "")
	}
	return classifyNative("delete", backend.keychain.Delete(service, account))
}

func classifyNative(operation string, err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, keychain.ErrNotFound):
		return newError(CodeNotFound, operation, "")
	case errors.Is(err, keychain.ErrLocked):
		return newError(CodeLocked, operation, "")
	case errors.Is(err, keychain.ErrAccessDenied):
		return newError(CodePermission, operation, "")
	case errors.Is(err, keychain.ErrUnavailable), errors.Is(err, keychain.ErrUnsupported):
		return newError(CodeUnavailable, operation, "")
	default:
		return newError(CodeUnavailable, operation, "")
	}
}
