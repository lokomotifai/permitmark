package core

import "testing"

func TestShellRewrite(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		command string
		want    string
	}{
		{
			command: `printf '%s\n' {{pm:EXAMPLE_API_KEY}}`,
			want:    `printf '%s\n' "${PERMITMARK_SECRET_0}"`,
		},
		{
			command: `printf "%s {{pm:EXAMPLE_API_KEY}}"`,
			want:    `printf "%s ${PERMITMARK_SECRET_0}"`,
		},
		{
			command: `printf '%s' {{pm:ZETA}} {{pm:ALPHA}} {{pm:ZETA}} | base64`,
			want:    `printf '%s' "${PERMITMARK_SECRET_1}" "${PERMITMARK_SECRET_0}" "${PERMITMARK_SECRET_1}" | base64`,
		},
	} {
		got, err := RewriteShell(test.command)
		if err != nil {
			t.Fatalf("RewriteShell(%q): %v", test.command, err)
		}
		if got.Original() != test.command || got.Rewritten() != test.want {
			t.Fatalf("rewrite = %q, want %q", got.Rewritten(), test.want)
		}
		for _, binding := range got.Bindings() {
			if binding.Slot() == "" || binding.Name().String() == "" {
				t.Fatalf("invalid binding: %#v", binding)
			}
		}
	}
}

func TestUnsafePlaceholderPosition(t *testing.T) {
	t.Parallel()
	for _, command := range []string{
		`{{pm:EXAMPLE_API_KEY}} arg`,
		`printf '{{pm:EXAMPLE_API_KEY}}'`,
		`printf prefix{{pm:EXAMPLE_API_KEY}}`,
		`VALUE={{pm:EXAMPLE_API_KEY}} printf x`,
		`printf x > {{pm:EXAMPLE_API_KEY}}`,
		`printf {{pm:EXAMPLE_API_KEY}} > synthetic.out`,
		"cat <<EOF\n{{pm:EXAMPLE_API_KEY}}\nEOF",
		`printf "$(printf {{pm:EXAMPLE_API_KEY}})"`,
		`printf "$(({{pm:EXAMPLE_API_KEY}}))"`,
		`printf {{pm:EXAMPLE_API_KEY}} &`,
		`printf {{pm:EXAMPLE_API_KEY}}; printf second`,
		`printf {{pm:EXAMPLE_API_KEY}} && printf second`,
		`if printf {{pm:EXAMPLE_API_KEY}}; then printf yes; fi`,
		`printf $PERMITMARK_SECRET_0 {{pm:EXAMPLE_API_KEY}}`,
		`printf no-placeholder`,
	} {
		if _, err := RewriteShell(command); err == nil {
			t.Errorf("RewriteShell(%q) succeeded", command)
		}
	}
}

func FuzzShellRewrite(fuzz *testing.F) {
	for _, seed := range []string{
		`printf {{pm:EXAMPLE_API_KEY}}`,
		`printf "{{pm:EXAMPLE_API_KEY}}"`,
		`printf '{{pm:EXAMPLE_API_KEY}}'`,
		`printf "$(echo {{pm:EXAMPLE_API_KEY}})"`,
		`printf {{pm:EXAMPLE_API_KEY}} > out`,
		"cat <<EOF\n{{pm:EXAMPLE_API_KEY}}\nEOF",
		`C:\synthetic\{{pm:EXAMPLE_API_KEY}}`,
		`printf {{pm:EXAMPLE_API_KEY}} &`,
	} {
		fuzz.Add(seed)
	}
	fuzz.Fuzz(func(t *testing.T, command string) {
		rewritten, err := RewriteShell(command)
		if err != nil {
			return
		}
		if rewritten.Original() != command || rewritten.Rewritten() == command || len(rewritten.Bindings()) == 0 {
			t.Fatal("shell rewrite invariant failed")
		}
	})
}
