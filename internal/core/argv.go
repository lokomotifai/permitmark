package core

import (
	"strings"
	"unicode/utf8"
)

func RenderArgv(arguments []string) (string, error) {
	if len(arguments) == 0 {
		return "", newError(ErrUnsafeCommand)
	}
	rendered := make([]string, len(arguments))
	length := len(arguments) - 1
	for index, argument := range arguments {
		if !utf8.ValidString(argument) || hasControl(argument) {
			return "", newError(ErrUnsafeCommand)
		}
		if argument != "" && isSafeArgument(argument) {
			rendered[index] = argument
		} else {
			rendered[index] = "'" + strings.ReplaceAll(argument, "'", "'\\''") + "'"
		}
		length += len(rendered[index])
		if length > MaxCommandBytes {
			return "", newError(ErrLimitExceeded)
		}
	}
	return strings.Join(rendered, " "), nil
}

func hasControl(value string) bool {
	for _, character := range value {
		if character < 0x20 || character == 0x7f {
			return true
		}
	}
	return false
}

func isSafeArgument(argument string) bool {
	for _, character := range argument {
		if (character >= 'a' && character <= 'z') || (character >= 'A' && character <= 'Z') ||
			(character >= '0' && character <= '9') || strings.ContainsRune("_@%+=:,./{}-", character) {
			continue
		}
		return false
	}
	return true
}
