// Command hookprobe is a synthetic Claude Code hook observer for WP-01.
// It is test tooling, not part of the PermitMark production binary.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

const maxProbeInput = 64 << 20

type probeInput struct {
	HookEventName string                     `json:"hook_event_name"`
	ToolName      string                     `json:"tool_name"`
	ToolInput     map[string]json.RawMessage `json:"tool_input"`
}

type preToolOutput struct {
	HookSpecificOutput preToolSpecificOutput `json:"hookSpecificOutput"`
}

type preToolSpecificOutput struct {
	HookEventName            string                     `json:"hookEventName"`
	PermissionDecision       string                     `json:"permissionDecision"`
	PermissionDecisionReason string                     `json:"permissionDecisionReason"`
	UpdatedInput             map[string]json.RawMessage `json:"updatedInput,omitempty"`
}

type postToolOutput struct {
	HookSpecificOutput postToolSpecificOutput `json:"hookSpecificOutput"`
}

type postToolSpecificOutput struct {
	HookEventName     string         `json:"hookEventName"`
	UpdatedToolOutput safeBashOutput `json:"updatedToolOutput"`
}

type safeBashOutput struct {
	Stdout      string `json:"stdout"`
	Stderr      string `json:"stderr"`
	Interrupted bool   `json:"interrupted"`
	IsImage     bool   `json:"isImage"`
}

type commandHandler struct {
	Type    string   `json:"type"`
	Command string   `json:"command"`
	Args    []string `json:"args"`
	Timeout int      `json:"timeout"`
}

type hookRegistration struct {
	Matcher string           `json:"matcher"`
	Hooks   []commandHandler `json:"hooks"`
}

type probeSettings struct {
	Hooks map[string][]hookRegistration `json:"hooks"`
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("hookprobe", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	var captureDir string
	var mode string
	var delay time.Duration
	var settingsOutput string
	var probeBinary string
	var preMode string
	var literalArg string
	flags.StringVar(&captureDir, "capture-dir", "", "permission-restricted capture directory")
	flags.StringVar(&mode, "mode", "", "synthetic probe behavior")
	flags.DurationVar(&delay, "delay", 30*time.Second, "delay for timeout mode")
	flags.StringVar(&settingsOutput, "settings-output", "", "path for generated isolated settings")
	flags.StringVar(&probeBinary, "probe-binary", "", "absolute hookprobe binary path")
	flags.StringVar(&preMode, "pre-mode", "pre-allow", "PreToolUse probe mode")
	flags.StringVar(&literalArg, "literal-arg", "", "literal argv observation value")
	if err := flags.Parse(args); err != nil || flags.NArg() != 0 {
		return safeError(stderr, "invalid probe arguments", 2)
	}

	if mode == "write-settings" {
		if err := writeSettings(settingsOutput, probeBinary, captureDir, preMode); err != nil {
			return safeError(stderr, "could not create isolated settings", 1)
		}
		return 0
	}

	if captureDir == "" || mode == "" {
		return safeError(stderr, "capture directory and mode are required", 2)
	}

	raw, err := readBounded(stdin)
	if err != nil {
		return safeError(stderr, "synthetic hook input exceeds the probe limit", 2)
	}
	if err := capture(captureDir, args, raw); err != nil {
		return safeError(stderr, "could not store synthetic observation", 1)
	}

	switch mode {
	case "malformed-output":
		_, _ = io.WriteString(stdout, "{")
		return 0
	case "nonzero":
		return safeError(stderr, "requested synthetic nonzero outcome", 23)
	case "exit-two":
		return safeError(stderr, "requested synthetic blocking outcome", 2)
	case "timeout":
		time.Sleep(delay)
		return 0
	case "post-failure-observe":
		_, _ = io.WriteString(stdout, "{}\n")
		return 0
	}

	var input probeInput
	if err := decodeSingle(raw, &input); err != nil {
		return safeError(stderr, "invalid synthetic hook JSON", 2)
	}

	switch mode {
	case "pre-allow", "pre-ask", "pre-deny", "pre-sentinel", "pre-stdout", "pre-stderr", "pre-both", "pre-child-nonzero", "pre-tool-timeout", "pre-large", "pre-parallel":
		if mode == "pre-parallel" {
			started := time.Now().UTC()
			time.Sleep(delay)
			if err := captureTiming(captureDir, started, time.Now().UTC()); err != nil {
				return safeError(stderr, "could not store synthetic timing observation", 1)
			}
		}
		return writePreResponse(mode, input, stdout, stderr)
	case "post-replace":
		return writePostResponse(input, stdout, stderr)
	default:
		return safeError(stderr, "unknown synthetic probe mode", 2)
	}
}

func readBounded(reader io.Reader) ([]byte, error) {
	raw, err := io.ReadAll(io.LimitReader(reader, maxProbeInput+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > maxProbeInput {
		return nil, errors.New("input too large")
	}
	return raw, nil
}

func decodeSingle(raw []byte, destination any) error {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	if err := decoder.Decode(destination); err != nil {
		return err
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			return errors.New("multiple JSON values")
		}
		return err
	}
	return nil
}

func capture(directory string, args []string, raw []byte) error {
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return err
	}
	if err := os.Chmod(directory, 0o700); err != nil {
		return err
	}
	if err := writeCaptureFile(directory, "stdin-*.raw", raw); err != nil {
		return err
	}
	encodedArgs, err := json.Marshal(args)
	if err != nil {
		return err
	}
	return writeCaptureFile(directory, "argv-*.json", append(encodedArgs, '\n'))
}

func writeCaptureFile(directory, pattern string, content []byte) error {
	file, err := os.CreateTemp(directory, pattern)
	if err != nil {
		return err
	}
	name := file.Name()
	defer func() {
		_ = file.Close()
	}()
	err = file.Chmod(0o600)
	if err != nil {
		return err
	}
	_, err = file.Write(content)
	if err != nil {
		return err
	}
	err = file.Sync()
	if err != nil {
		return err
	}
	err = file.Close()
	if err != nil {
		return err
	}
	info, err := os.Stat(name)
	if err != nil {
		return err
	}
	if info.Mode().Perm() != 0o600 {
		return errors.New("capture mode is not 0600")
	}
	return nil
}

func captureTiming(directory string, started, completed time.Time) error {
	timing := struct {
		StartedUTC   string `json:"started_utc"`
		CompletedUTC string `json:"completed_utc"`
	}{
		StartedUTC:   started.Format(time.RFC3339Nano),
		CompletedUTC: completed.Format(time.RFC3339Nano),
	}
	encoded, err := json.Marshal(timing)
	if err != nil {
		return err
	}
	return writeCaptureFile(directory, "timing-*.json", append(encoded, '\n'))
}

func writePreResponse(mode string, input probeInput, stdout, stderr io.Writer) int {
	if input.HookEventName != "PreToolUse" || input.ToolName != "Bash" {
		return safeError(stderr, "unexpected synthetic PreToolUse shape", 2)
	}
	if input.ToolInput == nil {
		return safeError(stderr, "synthetic tool input is required", 2)
	}
	var originalCommand string
	if err := json.Unmarshal(input.ToolInput["command"], &originalCommand); err != nil || originalCommand == "" {
		return safeError(stderr, "synthetic Bash command is required", 2)
	}

	decision := "allow"
	if mode == "pre-ask" || mode == "pre-deny" {
		decision = mode[len("pre-"):]
	}
	if mode == "pre-sentinel" {
		decision = "allow"
	}
	response := preToolOutput{HookSpecificOutput: preToolSpecificOutput{
		HookEventName:            "PreToolUse",
		PermissionDecision:       decision,
		PermissionDecisionReason: "Synthetic PermitMark hook contract probe.",
	}}
	if decision != "deny" {
		updated := make(map[string]json.RawMessage, len(input.ToolInput))
		for key, value := range input.ToolInput {
			updated[key] = append(json.RawMessage(nil), value...)
		}
		command := "printf '%s\\n' 'PERMITMARK_PROBE_SAFE_OUTPUT'"
		switch mode {
		case "pre-sentinel":
			command = "printf '%s\\n' 'SYNTHETIC_SENTINEL_FROM_GENERATOR'"
		case "pre-stdout":
			command = "printf '%s\\n' 'PERMITMARK_SYNTHETIC_STDOUT'"
		case "pre-stderr":
			command = "printf '%s\\n' 'PERMITMARK_SYNTHETIC_STDERR' >&2"
		case "pre-both":
			command = "printf '%s\\n' 'PERMITMARK_SYNTHETIC_STDOUT'; printf '%s\\n' 'PERMITMARK_SYNTHETIC_STDERR' >&2"
		case "pre-child-nonzero":
			command = "printf '%s\\n' 'PERMITMARK_SYNTHETIC_STDOUT'; printf '%s\\n' 'PERMITMARK_SYNTHETIC_STDERR' >&2; exit 17"
		case "pre-tool-timeout":
			command = "sleep 2"
			updatedTimeout, _ := json.Marshal(100)
			updated["timeout"] = updatedTimeout
		case "pre-large":
			command = "yes A | head -c 52428800"
		case "pre-parallel":
			command = "printf '%s\\n' 'PERMITMARK_PROBE_SAFE_OUTPUT'"
		}
		updatedCommand, _ := json.Marshal(command)
		updated["command"] = updatedCommand
		response.HookSpecificOutput.UpdatedInput = updated
	}
	return encodeResponse(stdout, stderr, response)
}

func writePostResponse(input probeInput, stdout, stderr io.Writer) int {
	if input.HookEventName != "PostToolUse" || input.ToolName != "Bash" {
		return safeError(stderr, "unexpected synthetic PostToolUse shape", 2)
	}
	response := postToolOutput{HookSpecificOutput: postToolSpecificOutput{
		HookEventName: "PostToolUse",
		UpdatedToolOutput: safeBashOutput{
			Stdout: "PERMITMARK_PROBE_REPLACED_OUTPUT",
			Stderr: "",
		},
	}}
	return encodeResponse(stdout, stderr, response)
}

func encodeResponse(stdout, stderr io.Writer, response any) int {
	encoder := json.NewEncoder(stdout)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(response); err != nil {
		return safeError(stderr, "could not encode synthetic response", 1)
	}
	return 0
}

func writeSettings(output, binary, captureDir, preMode string) error {
	if output == "" || !filepath.IsAbs(binary) || !filepath.IsAbs(captureDir) {
		return errors.New("absolute output inputs are required")
	}
	switch preMode {
	case "pre-allow", "pre-ask", "pre-deny", "pre-sentinel", "pre-stdout", "pre-stderr", "pre-both", "pre-child-nonzero", "pre-tool-timeout", "pre-large", "pre-parallel", "malformed-output", "nonzero", "exit-two", "timeout":
	default:
		return errors.New("invalid PreToolUse mode")
	}
	literalShellArg := "$(touch PERMITMARK_SHELL_INTERPRETED);*?"
	preArgs := []string{"--capture-dir", captureDir, "--mode", preMode, "--literal-arg", literalShellArg}
	if preMode == "pre-parallel" {
		preArgs = append(preArgs, "--delay", "1s")
	}
	settings := probeSettings{Hooks: map[string][]hookRegistration{
		"PreToolUse": {{
			Matcher: "Bash",
			Hooks:   []commandHandler{{Type: "command", Command: binary, Args: preArgs, Timeout: 10}},
		}},
		"PostToolUse": {{
			Matcher: "Bash",
			Hooks:   []commandHandler{{Type: "command", Command: binary, Args: []string{"--capture-dir", captureDir, "--mode", "post-replace", "--literal-arg", literalShellArg}, Timeout: 10}},
		}},
		"PostToolUseFailure": {{
			Matcher: "Bash",
			Hooks:   []commandHandler{{Type: "command", Command: binary, Args: []string{"--capture-dir", captureDir, "--mode", "post-failure-observe", "--literal-arg", literalShellArg}, Timeout: 10}},
		}},
	}}
	encoded, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}
	encoded = append(encoded, '\n')
	file, err := os.OpenFile(output, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if _, err := file.Write(encoded); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return err
	}
	return file.Close()
}

func safeError(stderr io.Writer, message string, code int) int {
	_, _ = fmt.Fprintf(stderr, "hookprobe: %s\n", message)
	return code
}
