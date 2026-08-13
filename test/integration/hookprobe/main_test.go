package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPreAllowPreservesOptionalInputAndCapturesSafely(t *testing.T) {
	t.Parallel()

	captureDir := filepath.Join(t.TempDir(), "captures")
	input := `{"hook_event_name":"PreToolUse","tool_name":"Bash","tool_input":{"command":"printf {{pm:EXAMPLE_API_KEY}}","description":"synthetic","timeout":120000,"run_in_background":false}}`
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	code := run([]string{"--capture-dir", captureDir, "--mode", "pre-allow"}, strings.NewReader(input), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run code = %d, stderr = %q", code, stderr.String())
	}

	var response preToolOutput
	if err := json.Unmarshal(stdout.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	specific := response.HookSpecificOutput
	if specific.PermissionDecision != "allow" {
		t.Fatalf("decision = %q, want allow", specific.PermissionDecision)
	}
	for _, field := range []string{"description", "timeout", "run_in_background"} {
		if _, ok := specific.UpdatedInput[field]; !ok {
			t.Errorf("updated input did not preserve %s", field)
		}
	}
	assertCaptureModes(t, captureDir)
}

func TestPreAskAndDenyTransport(t *testing.T) {
	t.Parallel()

	input := `{"hook_event_name":"PreToolUse","tool_name":"Bash","tool_input":{"command":"printf {{pm:EXAMPLE_API_KEY}}"}}`
	for _, mode := range []string{"pre-ask", "pre-deny"} {
		mode := mode
		t.Run(mode, func(t *testing.T) {
			t.Parallel()
			var stdout bytes.Buffer
			var stderr bytes.Buffer
			code := run([]string{"--capture-dir", t.TempDir(), "--mode", mode}, strings.NewReader(input), &stdout, &stderr)
			if code != 0 {
				t.Fatalf("run code = %d, stderr = %q", code, stderr.String())
			}
			var response preToolOutput
			if err := json.Unmarshal(stdout.Bytes(), &response); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			wantDecision := strings.TrimPrefix(mode, "pre-")
			if response.HookSpecificOutput.PermissionDecision != wantDecision {
				t.Errorf("decision = %q, want %q", response.HookSpecificOutput.PermissionDecision, wantDecision)
			}
			if wantDecision == "deny" && response.HookSpecificOutput.UpdatedInput != nil {
				t.Error("deny response contains updatedInput")
			}
		})
	}
}

func TestPreSentinelModeEmitsOnlySyntheticSentinelCommand(t *testing.T) {
	t.Parallel()

	input := `{"hook_event_name":"PreToolUse","tool_name":"Bash","tool_input":{"command":"printf original"}}`
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	code := run([]string{"--capture-dir", t.TempDir(), "--mode", "pre-sentinel"}, strings.NewReader(input), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run code = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "SYNTHETIC_SENTINEL_FROM_GENERATOR") {
		t.Fatalf("sentinel mode response lacks synthetic sentinel: %q", stdout.String())
	}
	if !strings.Contains(stdout.String(), `"permissionDecision":"allow"`) {
		t.Fatalf("sentinel mode is not an allow decision: %q", stdout.String())
	}
}

func TestPreScenarioCommands(t *testing.T) {
	t.Parallel()

	input := `{"hook_event_name":"PreToolUse","tool_name":"Bash","tool_input":{"command":"printf original","description":"synthetic"}}`
	for _, test := range []struct {
		mode        string
		want        string
		wantTimeout bool
	}{
		{mode: "pre-stdout", want: "PERMITMARK_SYNTHETIC_STDOUT"},
		{mode: "pre-stderr", want: "PERMITMARK_SYNTHETIC_STDERR"},
		{mode: "pre-both", want: "PERMITMARK_SYNTHETIC_STDERR"},
		{mode: "pre-child-nonzero", want: "exit 17"},
		{mode: "pre-tool-timeout", want: "sleep 2", wantTimeout: true},
		{mode: "pre-large", want: "52428800"},
	} {
		test := test
		t.Run(test.mode, func(t *testing.T) {
			t.Parallel()
			var stdout bytes.Buffer
			var stderr bytes.Buffer
			code := run([]string{"--capture-dir", t.TempDir(), "--mode", test.mode}, strings.NewReader(input), &stdout, &stderr)
			if code != 0 {
				t.Fatalf("code = %d, stderr = %q", code, stderr.String())
			}
			if !strings.Contains(stdout.String(), test.want) {
				t.Fatalf("response %q does not contain %q", stdout.String(), test.want)
			}
			if test.wantTimeout && !strings.Contains(stdout.String(), `"timeout":100`) {
				t.Fatalf("response does not replace timeout: %q", stdout.String())
			}
		})
	}
}

func TestParallelModeRecordsBoundedTiming(t *testing.T) {
	t.Parallel()

	captureDir := t.TempDir()
	input := `{"hook_event_name":"PreToolUse","tool_name":"Bash","tool_input":{"command":"printf original"}}`
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	code := run([]string{"--capture-dir", captureDir, "--mode", "pre-parallel", "--delay", "2ms"}, strings.NewReader(input), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("code = %d, stderr = %q", code, stderr.String())
	}
	matches, err := filepath.Glob(filepath.Join(captureDir, "timing-*.json"))
	if err != nil || len(matches) != 1 {
		t.Fatalf("timing captures = %v, err = %v", matches, err)
	}
}

func TestPostReplacementDoesNotReturnSyntheticSentinel(t *testing.T) {
	t.Parallel()

	const sentinel = "SYNTHETIC_SENTINEL_FROM_GENERATOR"
	input := `{"hook_event_name":"PostToolUse","tool_name":"Bash","tool_input":{"command":"synthetic"},"tool_response":{"stdout":"` + sentinel + `","stderr":"","interrupted":false,"isImage":false}}`
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	code := run([]string{"--capture-dir", t.TempDir(), "--mode", "post-replace"}, strings.NewReader(input), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run code = %d, stderr = %q", code, stderr.String())
	}
	if strings.Contains(stdout.String(), sentinel) {
		t.Fatalf("updated output contains synthetic sentinel: %q", stdout.String())
	}
	if !strings.Contains(stdout.String(), "PERMITMARK_PROBE_REPLACED_OUTPUT") {
		t.Fatalf("updated output lacks replacement marker: %q", stdout.String())
	}
}

func TestMalformedAndNonzeroModesAreObservable(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		mode       string
		wantCode   int
		wantStdout string
	}{
		{mode: "malformed-output", wantCode: 0, wantStdout: "{"},
		{mode: "nonzero", wantCode: 23},
		{mode: "exit-two", wantCode: 2},
	} {
		test := test
		t.Run(test.mode, func(t *testing.T) {
			t.Parallel()
			var stdout bytes.Buffer
			var stderr bytes.Buffer
			code := run([]string{"--capture-dir", t.TempDir(), "--mode", test.mode}, strings.NewReader(`{}`), &stdout, &stderr)
			if code != test.wantCode {
				t.Errorf("code = %d, want %d", code, test.wantCode)
			}
			if stdout.String() != test.wantStdout {
				t.Errorf("stdout = %q, want %q", stdout.String(), test.wantStdout)
			}
		})
	}
}

func TestRejectsExtraJSONDocument(t *testing.T) {
	t.Parallel()

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	code := run(
		[]string{"--capture-dir", t.TempDir(), "--mode", "pre-allow"},
		strings.NewReader(`{} {}`),
		&stdout,
		&stderr,
	)
	if code != 2 {
		t.Fatalf("code = %d, want 2", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
}

func TestTimeoutModeUsesInjectedShortDelay(t *testing.T) {
	t.Parallel()

	started := time.Now()
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	code := run(
		[]string{"--capture-dir", t.TempDir(), "--mode", "timeout", "--delay", "2ms"},
		strings.NewReader(`{}`),
		&stdout,
		&stderr,
	)
	if code != 0 {
		t.Fatalf("code = %d, stderr = %q", code, stderr.String())
	}
	if time.Since(started) < 2*time.Millisecond {
		t.Fatal("timeout mode returned before its delay")
	}
}

func TestWriteSettingsUsesExecFormAndRestrictedMode(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	settingsPath := filepath.Join(root, "settings.json")
	binaryPath := filepath.Join(root, "hookprobe")
	captureDir := filepath.Join(root, "captures")
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	code := run([]string{
		"--mode", "write-settings",
		"--settings-output", settingsPath,
		"--probe-binary", binaryPath,
		"--capture-dir", captureDir,
		"--pre-mode", "pre-ask",
	}, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("code = %d, stderr = %q", code, stderr.String())
	}
	info, err := os.Stat(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("settings mode = %o, want 600", info.Mode().Perm())
	}
	content, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(content, []byte(`"args"`)) || !bytes.Contains(content, []byte(`"pre-ask"`)) {
		t.Fatalf("settings do not contain exec-form args: %s", content)
	}
	if !bytes.Contains(content, []byte(`$(touch PERMITMARK_SHELL_INTERPRETED);*?`)) {
		t.Fatalf("settings do not contain literal shell-metacharacter argv: %s", content)
	}
	if bytes.Contains(content, []byte(`"command":"sh"`)) || bytes.Contains(content, []byte(`"command":"bash"`)) {
		t.Fatalf("settings introduce a shell intermediary: %s", content)
	}

	parallelPath := filepath.Join(root, "parallel.json")
	code = run([]string{
		"--mode", "write-settings",
		"--settings-output", parallelPath,
		"--probe-binary", binaryPath,
		"--capture-dir", captureDir,
		"--pre-mode", "pre-parallel",
	}, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("parallel settings code = %d, stderr = %q", code, stderr.String())
	}
	parallelContent, err := os.ReadFile(parallelPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(parallelContent, []byte(`"--delay"`)) || !bytes.Contains(parallelContent, []byte(`"1s"`)) {
		t.Fatalf("parallel settings lack bounded overlap delay: %s", parallelContent)
	}
}

func assertCaptureModes(t *testing.T, directory string) {
	t.Helper()
	info, err := os.Stat(directory)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o700 {
		t.Errorf("capture directory mode = %o, want 700", info.Mode().Perm())
	}
	entries, err := os.ReadDir(directory)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		t.Fatalf("capture file count = %d, want 2", len(entries))
	}
	for _, entry := range entries {
		fileInfo, err := entry.Info()
		if err != nil {
			t.Fatal(err)
		}
		if fileInfo.Mode().Perm() != 0o600 {
			t.Errorf("capture %s mode = %o, want 600", entry.Name(), fileInfo.Mode().Perm())
		}
	}
}
