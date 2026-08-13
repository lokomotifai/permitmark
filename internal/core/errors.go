package core

// ErrorCode is a stable, secret-free error classification.
type ErrorCode string

const (
	ErrInvalidName        ErrorCode = "invalid_name"
	ErrInvalidMetadata    ErrorCode = "invalid_metadata"
	ErrInvalidDecision    ErrorCode = "invalid_decision"
	ErrInvalidDigest      ErrorCode = "invalid_digest"
	ErrInvalidIdentifier  ErrorCode = "invalid_identifier"
	ErrInvalidPlaceholder ErrorCode = "invalid_placeholder"
	ErrLimitExceeded      ErrorCode = "limit_exceeded"
	ErrUnsafeCommand      ErrorCode = "unsafe_command"
	ErrInvalidPolicy      ErrorCode = "invalid_policy"
	ErrPolicyUnavailable  ErrorCode = "policy_unavailable"
)

// Error intentionally carries no untrusted source text.
type Error struct {
	Code ErrorCode
}

func (err *Error) Error() string {
	return "permitmark: " + string(err.Code)
}

func newError(code ErrorCode) error {
	return NewError(code)
}

func NewError(code ErrorCode) error {
	return &Error{Code: code}
}
