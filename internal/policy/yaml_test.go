package policy

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/lokomotifai/permitmark/internal/core"
)

const fixtureRoot = "../../contracts/policy/v1"

func TestPolicyYAMLValidFixture(t *testing.T) {
	t.Parallel()
	content := readPolicyFixture(t, "valid.yaml")
	parsed, err := ParseYAML(content)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Version() != 1 || parsed.Default() != core.DecisionDeny || len(parsed.Rules()) != 2 {
		t.Fatalf("policy = %#v", parsed)
	}
}

func TestExamplePolicyMatchesContract(t *testing.T) {
	t.Parallel()
	content, err := os.ReadFile(filepath.Join("../..", ".permitmark", "policy.example.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ParseYAML(content); err != nil {
		t.Fatal(err)
	}
}

func TestRejectPolicyYAMLFixtures(t *testing.T) {
	t.Parallel()
	for _, name := range []string{
		"alias.yaml", "anchor.yaml", "duplicate-key.yaml", "extra-document.yaml",
		"merge.yaml", "tag.yaml", "unknown-field.yaml", "invalid-default.yaml",
		"duplicate-rule.yaml", "duplicate-secret.yaml",
	} {
		name := name
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, err := ParseYAML(readPolicyFixture(t, name))
			if err == nil {
				t.Fatal("invalid policy fixture was accepted")
			}
			var typed *core.Error
			if !errors.As(err, &typed) || typed.Code != core.ErrInvalidPolicy {
				t.Fatalf("error = %#v, want typed invalid policy", err)
			}
		})
	}
}

func FuzzPolicyYAML(fuzz *testing.F) {
	fuzz.Add(readPolicyFixture(fuzz, "valid.yaml"))
	for _, seed := range [][]byte{
		[]byte("---\n{}\n---\n{}"),
		[]byte("version: &v 1\ndefault: deny\nrules: []"),
		[]byte("version: !custom 1"),
		[]byte("version: 1\ndefault: deny\nrules: []\n# \u0085"),
		{0xff, 0xfe},
	} {
		fuzz.Add(seed)
	}
	fuzz.Fuzz(func(t *testing.T, content []byte) {
		_, _ = ParseYAML(content)
	})
}

type fatalReader interface {
	Helper()
	Fatal(...any)
}

func readPolicyFixture(test fatalReader, name string) []byte {
	test.Helper()
	content, err := os.ReadFile(filepath.Join(fixtureRoot, name))
	if err != nil {
		test.Fatal(err)
	}
	return content
}
