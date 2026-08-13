package secret

import "errors"

// ErrorCode is a stable, secret-free classification for the native-store boundary.
type ErrorCode string

const (
	CodeInvalidInput ErrorCode = "invalid_input"
	CodeNotFound     ErrorCode = "not_found"
	CodeLocked       ErrorCode = "locked"
	CodeUnavailable  ErrorCode = "unavailable"
	CodePermission   ErrorCode = "permission"
	CodeCorrupt      ErrorCode = "corrupt"
	CodeCatalog      ErrorCode = "catalog"
)

var (
	ErrInvalidInput = errors.New("permitmark secret: invalid input")
	ErrNotFound     = errors.New("permitmark secret: not found")
	ErrLocked       = errors.New("permitmark secret: locked")
	ErrUnavailable  = errors.New("permitmark secret: unavailable")
	ErrPermission   = errors.New("permitmark secret: permission")
	ErrCorrupt      = errors.New("permitmark secret: corrupt")
	ErrCatalog      = errors.New("permitmark secret: catalog")
)

// Error intentionally excludes native error text and managed values. Name is
// included only after canonical validation and is safe metadata.
type Error struct {
	Code ErrorCode
	Op   string
	Name string
}

func (err *Error) Error() string {
	message := "permitmark secret: " + string(err.Code)
	if err.Op != "" {
		message += ": " + err.Op
	}
	if err.Name != "" {
		message += ": " + err.Name
	}
	return message
}

func (err *Error) Unwrap() error {
	switch err.Code {
	case CodeInvalidInput:
		return ErrInvalidInput
	case CodeNotFound:
		return ErrNotFound
	case CodeLocked:
		return ErrLocked
	case CodeUnavailable:
		return ErrUnavailable
	case CodePermission:
		return ErrPermission
	case CodeCorrupt:
		return ErrCorrupt
	case CodeCatalog:
		return ErrCatalog
	default:
		return nil
	}
}

func newError(code ErrorCode, op, name string) error {
	return &Error{Code: code, Op: op, Name: name}
}

// ReconcileError means the native write succeeded but the name-only catalog
// update did not. ReconcileName can safely repair this state by querying only
// the named account.
type ReconcileError struct {
	Name string
}

func (err *ReconcileError) Error() string {
	return "permitmark secret: catalog: reconcile required: " + err.Name
}

func (err *ReconcileError) Unwrap() error { return ErrCatalog }
