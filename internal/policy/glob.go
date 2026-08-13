package policy

import (
	"unicode/utf8"

	"github.com/lokomotifai/permitmark/internal/core"
)

type globToken struct {
	kind  byte
	value byte
}

const (
	tokenLiteral byte = iota
	tokenAny
	tokenStar
)

type Glob struct {
	source string
	tokens []globToken
}

func CompileGlob(pattern string) (Glob, error) {
	if len(pattern) < 1 || len(pattern) > 4096 || !utf8.ValidString(pattern) {
		return Glob{}, core.NewError(core.ErrInvalidPolicy)
	}
	tokens := make([]globToken, 0, len(pattern))
	for index := 0; index < len(pattern); index++ {
		character := pattern[index]
		if character < 0x20 || character == 0x7f {
			return Glob{}, core.NewError(core.ErrInvalidPolicy)
		}
		switch character {
		case '*':
			if len(tokens) == 0 || tokens[len(tokens)-1].kind != tokenStar {
				tokens = append(tokens, globToken{kind: tokenStar})
			}
		case '?':
			tokens = append(tokens, globToken{kind: tokenAny})
		case '\\':
			index++
			if index >= len(pattern) || (pattern[index] != '*' && pattern[index] != '?' && pattern[index] != '\\') {
				return Glob{}, core.NewError(core.ErrInvalidPolicy)
			}
			tokens = append(tokens, globToken{kind: tokenLiteral, value: pattern[index]})
		default:
			tokens = append(tokens, globToken{kind: tokenLiteral, value: character})
		}
	}
	return Glob{source: pattern, tokens: tokens}, nil
}

func (glob Glob) String() string { return glob.source }

func (glob Glob) Match(value string) bool {
	if !utf8.ValidString(value) {
		return false
	}
	patternIndex := 0
	valueIndex := 0
	starIndex := -1
	starValueIndex := 0
	for valueIndex < len(value) {
		if patternIndex < len(glob.tokens) {
			token := glob.tokens[patternIndex]
			if token.kind == tokenAny || (token.kind == tokenLiteral && token.value == value[valueIndex]) {
				patternIndex++
				valueIndex++
				continue
			}
			if token.kind == tokenStar {
				starIndex = patternIndex
				starValueIndex = valueIndex
				patternIndex++
				continue
			}
		}
		if starIndex < 0 {
			return false
		}
		starValueIndex++
		valueIndex = starValueIndex
		patternIndex = starIndex + 1
	}
	for patternIndex < len(glob.tokens) && glob.tokens[patternIndex].kind == tokenStar {
		patternIndex++
	}
	return patternIndex == len(glob.tokens)
}
