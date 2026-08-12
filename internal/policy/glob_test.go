package policy

import "testing"

func TestGlobMatch(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		pattern string
		value   string
		want    bool
	}{
		{pattern: "curl *example.invalid/*", value: "curl https://example.invalid/status", want: true},
		{pattern: "a?c", value: "aåc", want: false},
		{pattern: "a??c", value: "aåc", want: true},
		{pattern: `literal\*`, value: "literal*", want: true},
		{pattern: `literal\?`, value: "literal?", want: true},
		{pattern: "*suffix", value: "suffix", want: true},
		{pattern: "prefix*", value: "prefix", want: true},
		{pattern: "abc", value: "xabc", want: false},
	} {
		glob, err := CompileGlob(test.pattern)
		if err != nil {
			t.Fatalf("CompileGlob(%q): %v", test.pattern, err)
		}
		if got := glob.Match(test.value); got != test.want {
			t.Errorf("%q.Match(%q) = %t, want %t", test.pattern, test.value, got, test.want)
		}
	}
}

func TestRejectInvalidGlob(t *testing.T) {
	t.Parallel()
	for _, pattern := range []string{"", `abc\x`, "abc\\", "line\nbreak"} {
		if _, err := CompileGlob(pattern); err == nil {
			t.Errorf("CompileGlob(%q) succeeded", pattern)
		}
	}
}

func FuzzGlobMatch(fuzz *testing.F) {
	for _, pair := range [][2]string{{"*", "anything"}, {"a?c", "abc"}, {`a\*`, "a*"}, {"*suffix", "prefixsuffix"}} {
		fuzz.Add(pair[0], pair[1])
	}
	fuzz.Fuzz(func(t *testing.T, pattern, value string) {
		glob, err := CompileGlob(pattern)
		if err != nil {
			return
		}
		_ = glob.Match(value)
	})
}
