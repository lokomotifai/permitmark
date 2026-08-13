// Command hookverify validates permission-restricted WP-01 live observations.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const literalArg = "$(touch PERMITMARK_SHELL_INTERPRETED);*?"

type observedInput struct {
	HookEventName string `json:"hook_event_name"`
	ToolUseID     string `json:"tool_use_id"`
	ToolResponse  *struct {
		Stdout              string `json:"stdout"`
		Stderr              string `json:"stderr"`
		PersistedOutputPath string `json:"persistedOutputPath"`
		PersistedOutputSize int64  `json:"persistedOutputSize"`
	} `json:"tool_response"`
	Error string `json:"error"`
}

type timing struct {
	StartedUTC   time.Time `json:"started_utc"`
	CompletedUTC time.Time `json:"completed_utc"`
}

func main() {
	if len(os.Args) != 2 || !filepath.IsAbs(os.Args[1]) {
		fatal(errors.New("one absolute live-run root is required"))
	}
	if err := verify(os.Args[1]); err != nil {
		fatal(err)
	}
	fmt.Println("hook observation matrix PASS")
}

func verify(root string) error {
	expected := map[string]map[string]int{
		"allow":            {"PreToolUse": 1, "PostToolUse": 1},
		"ask-print":        {"PreToolUse": 1},
		"deny":             {"PreToolUse": 1},
		"post-sentinel":    {"PreToolUse": 1, "PostToolUse": 1},
		"malformed-output": {"PreToolUse": 1, "PostToolUse": 1},
		"nonzero":          {"PreToolUse": 1, "PostToolUse": 1},
		"exit-two":         {"PreToolUse": 1},
		"timeout":          {"PreToolUse": 1, "PostToolUse": 1},
		"stdout":           {"PreToolUse": 1, "PostToolUse": 1},
		"stderr":           {"PreToolUse": 1, "PostToolUse": 1},
		"both":             {"PreToolUse": 1, "PostToolUse": 1},
		"child-nonzero":    {"PreToolUse": 1, "PostToolUseFailure": 1},
		"tool-timeout":     {"PreToolUse": 1, "PostToolUseFailure": 1},
		"large":            {"PreToolUse": 1, "PostToolUse": 1},
		"parallel":         {"PreToolUse": 2, "PostToolUse": 2},
	}
	observations := make(map[string][]observedInput)
	for scenario, want := range expected {
		directory := filepath.Join(root, scenario)
		if _, err := os.Stat(filepath.Join(directory, "project", "PERMITMARK_SHELL_INTERPRETED")); !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("%s interpreted the literal shell argument", scenario)
		}
		if err := verifyLiteralArgs(filepath.Join(directory, "captures")); err != nil {
			return fmt.Errorf("%s: %w", scenario, err)
		}
		inputs, err := readInputs(filepath.Join(directory, "captures"))
		if err != nil {
			return fmt.Errorf("%s: %w", scenario, err)
		}
		observations[scenario] = inputs
		got := make(map[string]int)
		for _, input := range inputs {
			got[input.HookEventName]++
		}
		if !equalCounts(got, want) {
			return fmt.Errorf("%s event counts = %v, want %v", scenario, got, want)
		}
	}

	if !streamContains(root, "ask-print", `"non_execution_kind":"user-rejected"`) || !streamContains(root, "ask-print", `"subtype":"permission_denied"`) {
		return errors.New("print-mode ask rejection was not observed")
	}
	if !streamContains(root, "exit-two", `"exit_code":2`) {
		return errors.New("blocking exit 2 was not observed")
	}
	for _, scenario := range []string{"malformed-output", "nonzero", "timeout"} {
		post := findEvent(observations[scenario], "PostToolUse")
		if post == nil || post.ToolResponse == nil || post.ToolResponse.Stdout != "SYNTHETIC_ORIGINAL_COMMAND_RAN" {
			return fmt.Errorf("%s did not demonstrate fail-open execution", scenario)
		}
	}
	if got := findEvent(observations["stdout"], "PostToolUse"); got == nil || got.ToolResponse.Stdout != "PERMITMARK_SYNTHETIC_STDOUT" || got.ToolResponse.Stderr != "" {
		return errors.New("stdout success shape drifted")
	}
	if got := findEvent(observations["stderr"], "PostToolUse"); got == nil || got.ToolResponse.Stdout != "PERMITMARK_SYNTHETIC_STDERR" || got.ToolResponse.Stderr != "" {
		return errors.New("stderr merge shape drifted")
	}
	if got := findEvent(observations["both"], "PostToolUse"); got == nil || got.ToolResponse.Stdout != "PERMITMARK_SYNTHETIC_STDOUT\nPERMITMARK_SYNTHETIC_STDERR" || got.ToolResponse.Stderr != "" {
		return errors.New("combined stream shape drifted")
	}
	if got := findEvent(observations["child-nonzero"], "PostToolUseFailure"); got == nil || !strings.Contains(got.Error, "Exit code 17") || !strings.Contains(got.Error, "PERMITMARK_SYNTHETIC_STDERR") {
		return errors.New("child nonzero failure shape drifted")
	}
	if got := findEvent(observations["tool-timeout"], "PostToolUseFailure"); got == nil || !strings.Contains(got.Error, "Exit code 143") || !strings.Contains(got.Error, "timed out") {
		return errors.New("tool timeout failure shape drifted")
	}
	large := findEvent(observations["large"], "PostToolUse")
	if large == nil || large.ToolResponse == nil || len(large.ToolResponse.Stdout) != 29999 || large.ToolResponse.PersistedOutputSize != 52428800 {
		return errors.New("50 MiB persisted-output shape drifted")
	}
	info, err := os.Stat(large.ToolResponse.PersistedOutputPath)
	if err != nil || info.Size() != 52428800 {
		return errors.New("50 MiB persisted output is absent or has wrong size")
	}
	if parallelErr := verifyParallel(filepath.Join(root, "parallel", "captures")); parallelErr != nil {
		return parallelErr
	}
	repositoryRoot, err := findRepositoryRoot(root)
	if err != nil {
		return err
	}
	safeFixture, err := os.ReadFile(filepath.Join(repositoryRoot, "contracts", "claude-code", "2.1.228", "model-visible.safe.json"))
	if err != nil {
		return fmt.Errorf("read normalized model-visible fixture: %w", err)
	}
	if bytes.Contains(safeFixture, []byte("SYNTHETIC_SENTINEL_FROM_GENERATOR")) {
		return errors.New("sentinel reached normalized model-visible fixture")
	}
	if !streamContains(root, "post-sentinel", "PERMITMARK_PROBE_REPLACED_OUTPUT") {
		return errors.New("post replacement was not model-visible")
	}
	return nil
}

func findRepositoryRoot(start string) (string, error) {
	current := filepath.Clean(start)
	for {
		if _, err := os.Stat(filepath.Join(current, "go.mod")); err == nil {
			if _, contractErr := os.Stat(filepath.Join(current, "contracts", "claude-code", "2.1.228")); contractErr == nil {
				return current, nil
			}
		}
		parent := filepath.Dir(current)
		if parent == current {
			return "", errors.New("repository root is not an ancestor of the live run")
		}
		current = parent
	}
}

func readInputs(captureDir string) ([]observedInput, error) {
	files, err := filepath.Glob(filepath.Join(captureDir, "stdin-*.raw"))
	if err != nil {
		return nil, err
	}
	var inputs []observedInput
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		var input observedInput
		if err := json.Unmarshal(raw, &input); err != nil {
			return nil, err
		}
		inputs = append(inputs, input)
	}
	return inputs, nil
}

func verifyLiteralArgs(captureDir string) error {
	files, err := filepath.Glob(filepath.Join(captureDir, "argv-*.json"))
	if err != nil || len(files) == 0 {
		return errors.New("argv captures are absent")
	}
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		var args []string
		if err := json.Unmarshal(raw, &args); err != nil {
			return err
		}
		if !contains(args, literalArg) {
			return errors.New("literal shell-metacharacter argument is absent")
		}
	}
	return nil
}

func verifyParallel(captureDir string) error {
	files, err := filepath.Glob(filepath.Join(captureDir, "timing-*.json"))
	if err != nil || len(files) != 2 {
		return errors.New("parallel timing observations are absent")
	}
	var intervals []timing
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		var interval timing
		if err := json.Unmarshal(raw, &interval); err != nil {
			return err
		}
		intervals = append(intervals, interval)
	}
	sort.Slice(intervals, func(i, j int) bool { return intervals[i].StartedUTC.Before(intervals[j].StartedUTC) })
	if !intervals[1].StartedUTC.Before(intervals[0].CompletedUTC) {
		return errors.New("parallel PreToolUse intervals did not overlap")
	}
	return nil
}

func streamContains(root, scenario, marker string) bool {
	raw, err := os.ReadFile(filepath.Join(root, scenario, "raw", "claude.stream.jsonl"))
	return err == nil && bytes.Contains(raw, []byte(marker))
}

func findEvent(inputs []observedInput, event string) *observedInput {
	for index := range inputs {
		if inputs[index].HookEventName == event {
			return &inputs[index]
		}
	}
	return nil
}

func equalCounts(left, right map[string]int) bool {
	if len(left) != len(right) {
		return false
	}
	for key, value := range left {
		if right[key] != value {
			return false
		}
	}
	return true
}

func contains(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "hookverify: %v\n", err)
	os.Exit(1)
}
