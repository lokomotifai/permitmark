package core

import (
	"strings"
	"testing"
)

func TestPlaceholderParser(t *testing.T) {
	t.Parallel()
	parsed, err := ParsePlaceholders("printf {{pm:ZETA}} {{pm:ALPHA}} {{pm:ZETA}}")
	if err != nil {
		t.Fatal(err)
	}
	if len(parsed.Occurrences()) != 3 {
		t.Fatalf("occurrences = %d", len(parsed.Occurrences()))
	}
	if got := []string{parsed.Names()[0].String(), parsed.Names()[1].String()}; got[0] != "ALPHA" || got[1] != "ZETA" {
		t.Fatalf("names = %v", got)
	}
}

func TestRejectMalformedPlaceholder(t *testing.T) {
	t.Parallel()
	for _, command := range []string{
		"printf {{pm:lower}}", "printf {{pm:NAME}", "printf {{other:NAME}}",
		"printf {{pm:{{pm:NESTED}}}}", "printf }}", "printf {{pm:NAME}} }}",
		strings.Repeat("x", MaxCommandBytes+1),
	} {
		if _, err := ParsePlaceholders(command); err == nil {
			t.Errorf("ParsePlaceholders(%q) succeeded", command)
		}
	}
}

func TestRejectPlaceholderLimits(t *testing.T) {
	t.Parallel()
	tooManyOccurrences := strings.Repeat("{{pm:A}}", MaxPlaceholderOccurrences+1)
	if _, err := ParsePlaceholders(tooManyOccurrences); err == nil {
		t.Fatal("too many occurrences succeeded")
	}
	var unique strings.Builder
	for index := 0; index <= MaxUniquePlaceholders; index++ {
		unique.WriteString("{{pm:NAME_")
		unique.WriteByte(byte('A' + index/26))
		unique.WriteByte(byte('A' + index%26))
		unique.WriteString("}} ")
	}
	if _, err := ParsePlaceholders(unique.String()); err == nil {
		t.Fatal("too many unique placeholders succeeded")
	}
}

func TestRenderArgv(t *testing.T) {
	t.Parallel()
	got, err := RenderArgv([]string{"curl", "https://example.invalid", "a b", "don't", "{{pm:EXAMPLE_API_KEY}}"})
	if err != nil {
		t.Fatal(err)
	}
	want := "curl https://example.invalid 'a b' 'don'\\''t' {{pm:EXAMPLE_API_KEY}}"
	if got != want {
		t.Fatalf("render = %q, want %q", got, want)
	}
}

func FuzzPlaceholderParser(fuzz *testing.F) {
	for _, seed := range []string{"{{pm:EXAMPLE_API_KEY}}", "'{{pm:NAME}}'", "{{pm:{{pm:NESTED}}}}", "å{{pm:UNICODE}}", "}}"} {
		fuzz.Add(seed)
	}
	fuzz.Fuzz(func(t *testing.T, command string) {
		parsed, err := ParsePlaceholders(command)
		if err != nil {
			return
		}
		if parsed.Original() != command || len(parsed.Occurrences()) > MaxPlaceholderOccurrences || len(parsed.Names()) > MaxUniquePlaceholders {
			t.Fatal("parser invariant failed")
		}
	})
}
