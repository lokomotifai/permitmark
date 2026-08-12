package secret

import (
	"errors"
	"io"
	"os"
)

// ReadInput reads a hidden single line from a terminal, restoring terminal
// state on every return. Pipes retain EOF semantics through ReadValue.
func ReadInput(input *os.File) ([]byte, error) {
	restore, terminal, err := disableTerminalEcho(input.Fd())
	if err != nil {
		return nil, newError(CodeUnavailable, "terminal", "")
	}
	if !terminal {
		return ReadValue(input)
	}
	defer restore()
	value, err := readTerminalLine(input)
	if err != nil {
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

func readTerminalLine(reader io.Reader) ([]byte, error) {
	value := make([]byte, 0, 128)
	var one [1]byte
	for len(value) <= MaxInputBytes {
		count, err := reader.Read(one[:])
		if count == 1 {
			value = append(value, one[0])
			if one[0] == '\n' {
				return value, nil
			}
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				return value, nil
			}
			return value, err
		}
		if count == 0 {
			return value, io.ErrNoProgress
		}
	}
	return value, newError(CodeInvalidInput, "read", "")
}
