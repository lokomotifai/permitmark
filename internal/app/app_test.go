package app

import (
	"bytes"
	"runtime"
	"strings"
	"testing"
)

func TestHelpShowsOnlyPublicCommands(t *testing.T) {
	t.Parallel()

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	if code := Run([]string{"--help"}, &stdout, &stderr); code != 0 {
		t.Fatalf("Run(--help) code = %d, want 0", code)
	}
	if stderr.Len() != 0 {
		t.Fatalf("Run(--help) stderr = %q, want empty", stderr.String())
	}

	for _, command := range []string{"init", "set", "run", "verify", "dashboard"} {
		if !strings.Contains(stdout.String(), "proofmark "+command) {
			t.Errorf("help does not contain public command %q", command)
		}
	}
	for _, hidden := range []string{"hook pre-tool-use", "__exec", "__broker"} {
		if strings.Contains(stdout.String(), hidden) {
			t.Errorf("help exposes hidden integration command %q", hidden)
		}
	}
}

func TestVersionIdentifiesLocalBuild(t *testing.T) {
	t.Parallel()

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	if code := Run([]string{"--version"}, &stdout, &stderr); code != 0 {
		t.Fatalf("Run(--version) code = %d, want 0", code)
	}
	if stderr.Len() != 0 {
		t.Fatalf("Run(--version) stderr = %q, want empty", stderr.String())
	}

	for _, want := range []string{
		"proofmark 0.0.0-dev",
		"dirty",
		runtime.Version(),
		runtime.GOOS + "/" + runtime.GOARCH,
	} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("version output %q does not contain %q", stdout.String(), want)
		}
	}
}

func TestUnavailableCommandIsUsageError(t *testing.T) {
	t.Parallel()

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	if code := Run([]string{"init"}, &stdout, &stderr); code != 2 {
		t.Fatalf("Run(init) code = %d, want 2", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("Run(init) stdout = %q, want empty", stdout.String())
	}
	if !strings.HasPrefix(stderr.String(), "proofmark: usage error:") {
		t.Fatalf("Run(init) stderr = %q, want stable usage prefix", stderr.String())
	}
}
