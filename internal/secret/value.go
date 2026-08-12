package secret

import (
	"io"
	"unicode/utf8"
)

const (
	MinValueBytes = 8
	MaxValueBytes = 65_536
	MaxInputBytes = MaxValueBytes + 2
)

// NormalizeValue removes exactly one terminal LF or CRLF in place. Removed
// bytes are zeroed. The caller retains ownership of the returned buffer.
func NormalizeValue(value []byte) []byte {
	length := len(value)
	if length == 0 || value[length-1] != '\n' {
		return value
	}
	value[length-1] = 0
	length--
	if length > 0 && value[length-1] == '\r' {
		value[length-1] = 0
		length--
	}
	return value[:length]
}

func ValidateValue(value []byte) error {
	if len(value) < MinValueBytes || len(value) > MaxValueBytes || !utf8.Valid(value) {
		return newError(CodeInvalidInput, "value", "")
	}
	for _, character := range value {
		if character == 0 {
			return newError(CodeInvalidInput, "value", "")
		}
	}
	return nil
}

// ReadValue applies the stdin hard cap, normalization, and validation. The
// returned slice is owned by the caller and must be zeroed after use.
func ReadValue(reader io.Reader) ([]byte, error) {
	value, err := io.ReadAll(io.LimitReader(reader, MaxInputBytes+1))
	if err != nil || len(value) > MaxInputBytes {
		Zero(value)
		return nil, newError(CodeInvalidInput, "read", "")
	}
	value = NormalizeValue(value)
	if err := ValidateValue(value); err != nil {
		Zero(value)
		return nil, err
	}
	return value, nil
}

// Zero overwrites an owned byte slice. It limits accidental lifetime but is
// not a defense against a compromised OS or process-memory reader.
func Zero(value []byte) {
	for index := range value {
		value[index] = 0
	}
}
