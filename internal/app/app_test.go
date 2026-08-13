package app

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestHookNoPlaceholderPreservesObservedBashInput(t *testing.T) {
	directory := t.TempDir()
	input := map[string]any{
		"session_id": "session-safe", "transcript_path": filepath.Join(directory, "transcript.jsonl"), "cwd": directory,
		"prompt_id": "prompt-safe", "permission_mode": "default", "hook_event_name": "PreToolUse", "tool_name": "Bash",
		"tool_input": map[string]any{"command": "printf ordinary", "description": "ordinary", "timeout": 1000, "run_in_background": false}, "tool_use_id": "tool-safe",
	}
	raw, err := json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	if code := RunIO([]string{"hook", "pre-tool-use"}, bytes.NewReader(raw), &stdout, &stderr); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, stderr.String())
	}
	if !bytes.Contains(stdout.Bytes(), []byte(`"permissionDecision":"allow"`)) || !bytes.Contains(stdout.Bytes(), []byte(`"command":"printf ordinary"`)) {
		t.Fatalf("output=%s", stdout.Bytes())
	}
}

func TestHookContractFailureUsesExactFailClosedExit(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	if code := RunIO([]string{"hook", "pre-tool-use"}, strings.NewReader(`{"hook_event_name":"drift"}`), &stdout, &stderr); code != 2 {
		t.Fatalf("code=%d", code)
	}
	if stdout.Len() != 0 || stderr.String() != "permitmark: unsupported Claude Code hook contract: governed command blocked\n" {
		t.Fatalf("stdout=%q stderr=%q", stdout.String(), stderr.String())
	}
}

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
		if !strings.Contains(stdout.String(), "permitmark "+command) {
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
		"permitmark 0.0.0-dev",
		"dirty",
		runtime.Version(),
		runtime.GOOS + "/" + runtime.GOARCH,
	} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("version output %q does not contain %q", stdout.String(), want)
		}
	}
}

func TestInvalidInitGrammarIsUsageError(t *testing.T) {
	t.Parallel()

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	if code := Run([]string{"init", "--unknown", "value"}, &stdout, &stderr); code != 2 {
		t.Fatalf("Run(invalid init) code = %d, want 2", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("Run(invalid init) stdout = %q, want empty", stdout.String())
	}
	if !strings.HasPrefix(stderr.String(), "permitmark: usage error:") {
		t.Fatalf("Run(init) stderr = %q, want stable usage prefix", stderr.String())
	}
}

func TestInvalidDashboardGrammarIsUsageError(t *testing.T) {
	t.Parallel()
	for _, arguments := range [][]string{
		{"dashboard", "--port"},
		{"dashboard", "--port", "0"},
		{"dashboard", "--port", "01"},
		{"dashboard", "--port", "+3219"},
		{"dashboard", "--port", "65536"},
		{"dashboard", "--port", "3219", "--port", "3220"},
		{"dashboard", "--open", "--open"},
		{"dashboard", "--unknown"},
	} {
		var stdout, stderr bytes.Buffer
		if code := Run(arguments, &stdout, &stderr); code != 2 || stdout.Len() != 0 || !strings.HasPrefix(stderr.String(), "permitmark: usage error:") {
			t.Fatalf("arguments=%q code=%d stdout=%q stderr=%q", arguments, code, stdout.String(), stderr.String())
		}
	}
}
