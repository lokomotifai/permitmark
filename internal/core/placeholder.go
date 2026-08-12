package core

import (
	"sort"
	"strings"
	"unicode/utf8"
)

const (
	MaxCommandBytes           = 4096
	MaxUniquePlaceholders     = 64
	MaxPlaceholderOccurrences = 256
)

type Placeholder struct {
	name  SecretName
	start int
	end   int
}

func (placeholder Placeholder) Name() SecretName { return placeholder.name }
func (placeholder Placeholder) Start() int       { return placeholder.start }
func (placeholder Placeholder) End() int         { return placeholder.end }

type ParsedCommand struct {
	original    string
	occurrences []Placeholder
	names       []SecretName
}

func ParsePlaceholders(command string) (ParsedCommand, error) {
	if len(command) < 1 || len(command) > MaxCommandBytes || !utf8.ValidString(command) {
		return ParsedCommand{}, newError(ErrLimitExceeded)
	}
	var occurrences []Placeholder
	unique := make(map[string]SecretName)
	for index := 0; index < len(command); {
		if strings.HasPrefix(command[index:], "{{") {
			if !strings.HasPrefix(command[index:], "{{pm:") {
				return ParsedCommand{}, newError(ErrInvalidPlaceholder)
			}
			nameStart := index + len("{{pm:")
			closingOffset := strings.Index(command[nameStart:], "}}")
			if closingOffset < 0 {
				return ParsedCommand{}, newError(ErrInvalidPlaceholder)
			}
			nameEnd := nameStart + closingOffset
			if strings.ContainsAny(command[nameStart:nameEnd], "{}") {
				return ParsedCommand{}, newError(ErrInvalidPlaceholder)
			}
			name, err := ParseSecretName(command[nameStart:nameEnd])
			if err != nil {
				return ParsedCommand{}, newError(ErrInvalidPlaceholder)
			}
			end := nameEnd + 2
			occurrences = append(occurrences, Placeholder{name: name, start: index, end: end})
			if len(occurrences) > MaxPlaceholderOccurrences {
				return ParsedCommand{}, newError(ErrLimitExceeded)
			}
			unique[name.String()] = name
			if len(unique) > MaxUniquePlaceholders {
				return ParsedCommand{}, newError(ErrLimitExceeded)
			}
			index = end
			continue
		}
		if strings.HasPrefix(command[index:], "}}") || strings.HasPrefix(command[index:], "{{pm:") {
			return ParsedCommand{}, newError(ErrInvalidPlaceholder)
		}
		index++
	}
	names := make([]SecretName, 0, len(unique))
	for _, name := range unique {
		names = append(names, name)
	}
	sort.Slice(names, func(left, right int) bool { return names[left].String() < names[right].String() })
	return ParsedCommand{original: command, occurrences: occurrences, names: names}, nil
}

func (command ParsedCommand) Original() string { return command.original }

func (command ParsedCommand) Occurrences() []Placeholder {
	return append([]Placeholder(nil), command.occurrences...)
}

func (command ParsedCommand) Names() []SecretName {
	return append([]SecretName(nil), command.names...)
}
