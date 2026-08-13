//go:build darwin

// Command wp13install exercises an exact installed PermitMark candidate with an
// isolated synthetic project and narrowly owned native state. It is test-only:
// production PermitMark intentionally exposes no fixture or keychain-enumeration
// command.
package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/lokomotifai/permitmark/internal/adapter/claudecode"
	"github.com/lokomotifai/permitmark/internal/execbroker"
	"github.com/lokomotifai/permitmark/internal/platform"
	"github.com/lokomotifai/permitmark/internal/secret"
)

const ownerMarker = "permitmark-wp13-install-rehearsal-v1\n"

type verification struct {
	SchemaVersion  uint64 `json:"schema_version"`
	ChainID        string `json:"chain_id"`
	RecordsChecked uint64 `json:"records_checked"`
	FinalSequence  uint64 `json:"final_sequence"`
	ChainHead      string `json:"chain_head"`
	AnchorMatch    bool   `json:"anchor_match"`
}

type preEnvelope struct {
	HookSpecificOutput struct {
		HookEventName      claudecode.EventName  `json:"hookEventName"`
		PermissionDecision claudecode.Decision   `json:"permissionDecision"`
		UpdatedInput       *claudecode.BashInput `json:"updatedInput,omitempty"`
	} `json:"hookSpecificOutput"`
}

type postEnvelope struct {
	HookSpecificOutput struct {
		HookEventName     claudecode.EventName    `json:"hookEventName"`
		UpdatedToolOutput claudecode.BashResponse `json:"updatedToolOutput"`
	} `json:"hookSpecificOutput"`
}

type observation struct {
	SchemaVersion          int    `json:"schema_version"`
	Kind                   string `json:"kind"`
	CandidateSHA256        string `json:"candidate_sha256"`
	CandidateVersion       string `json:"candidate_version"`
	CandidateUnchanged     bool   `json:"candidate_unchanged"`
	InstallMode            string `json:"install_mode"`
	Allow                  string `json:"allow"`
	Ask                    string `json:"ask"`
	Deny                   string `json:"deny"`
	FinalSequence          uint64 `json:"final_sequence"`
	ChainHead              string `json:"chain_head"`
	AnchorMatch            bool   `json:"anchor_match"`
	Dashboard              string `json:"dashboard"`
	ArtifactScan           string `json:"artifact_scan"`
	KeychainCleanup        string `json:"keychain_cleanup"`
	StateCleanup           string `json:"state_cleanup"`
	LiveClaude             string `json:"live_claude"`
	IndependentVerifier    string `json:"independent_verifier"`
	QualifyingDogfoodHours int    `json:"qualifying_dogfood_hours"`
	SyntheticCycles        int    `json:"synthetic_cycles"`
	AllowDecisions         int    `json:"allow_decisions"`
	AskDecisions           int    `json:"ask_decisions"`
	DenyDecisions          int    `json:"deny_decisions"`
}

type nativeOwnership struct {
	manager     *secret.Manager
	paths       platform.Paths
	name        string
	chainID     string
	valueStored bool
	stateOwned  bool
	cleaned     bool
}

func main() {
	var candidate, expectedDigest, artifactRoot, observer, liveClaude, liveAskDriver string
	var cycles int
	flag.StringVar(&candidate, "candidate", "", "absolute candidate binary path")
	flag.StringVar(&expectedDigest, "expected-sha256", "", "expected candidate SHA-256")
	flag.StringVar(&artifactRoot, "artifact-root", "", "private absolute observation directory")
	flag.StringVar(&observer, "observer", "rehearsal", "observation label: rehearsal or maker")
	flag.StringVar(&liveClaude, "live-claude", "", "absolute Claude Code executable for a bounded synthetic live walkthrough")
	flag.StringVar(&liveAskDriver, "live-ask-driver", "", "absolute expect driver used only with -live-claude")
	flag.IntVar(&cycles, "cycles", 1, "bounded synthetic allow/ask/deny cycles")
	flag.Parse()
	if flag.NArg() != 0 {
		fatal(errors.New("wp13install: positional arguments are not accepted"))
	}
	if err := run(candidate, expectedDigest, artifactRoot, observer, liveClaude, liveAskDriver, cycles); err != nil {
		fatal(err)
	}
}

func run(candidate, expectedDigest, artifactRoot, observer, liveClaude, liveAskDriver string, cycles int) (resultErr error) {
	if cycles < 1 || cycles > 20 {
		return errors.New("wp13install: cycles must be between 1 and 20")
	}
	observationKind := "permitmark-wp13-clean-user-rehearsal-v1"
	independentVerifier := "UNPERFORMED;maker_rehearsal_only"
	switch observer {
	case "rehearsal":
	case "maker":
		observationKind = "permitmark-wp13-clean-user-maker-v1"
		independentVerifier = "UNPERFORMED;maker_only"
	default:
		return errors.New("wp13install: observer must be rehearsal or maker")
	}
	if liveClaude != "" {
		if observer != "maker" || cycles != 1 {
			return errors.New("wp13install: live Claude requires observer=maker and exactly one cycle")
		}
		if !filepath.IsAbs(liveClaude) || filepath.Clean(liveClaude) != liveClaude || !filepath.IsAbs(liveAskDriver) || filepath.Clean(liveAskDriver) != liveAskDriver {
			return errors.New("wp13install: live Claude and ask-driver paths must be clean and absolute")
		}
		observationKind = "permitmark-wp13-clean-user-live-claude-maker-v1"
	}
	candidate, artifactRoot, validationErr := validateInputs(candidate, expectedDigest, artifactRoot)
	if validationErr != nil {
		return validationErr
	}
	paths, pathsErr := platform.ProductionPaths()
	if pathsErr != nil {
		return pathsErr
	}
	expectedStateRoot := filepath.Join(os.Getenv("HOME"), "Library", "Application Support", "PermitMark")
	if paths.StateRoot != expectedStateRoot {
		return errors.New("wp13install: unexpected production state root")
	}
	if _, err := os.Lstat(paths.StateRoot); !errors.Is(err, os.ErrNotExist) {
		return errors.New("wp13install: production PermitMark state already exists")
	}

	root, createRootErr := os.MkdirTemp("", "permitmark-wp13-install.")
	if createRootErr != nil {
		return createRootErr
	}
	defer func() { _ = os.RemoveAll(root) }()
	if err := os.Chmod(root, 0o700); err != nil {
		return err
	}
	installDirectory := filepath.Join(root, "clean-user", "bin")
	project := filepath.Join(root, "clean-user", "project")
	for _, directory := range []string{installDirectory, filepath.Join(project, ".permitmark")} {
		if err := os.MkdirAll(directory, 0o700); err != nil {
			return err
		}
	}
	installed := filepath.Join(installDirectory, "permitmark")
	if err := copyExclusive(candidate, installed); err != nil {
		return err
	}
	installedDigest, digestErr := digestFile(installed)
	if digestErr != nil || installedDigest != expectedDigest {
		return errors.New("wp13install: installed candidate digest mismatch")
	}

	if err := os.MkdirAll(paths.StateRoot, 0o700); err != nil {
		return err
	}
	marker := filepath.Join(paths.StateRoot, ".wp13-install-owner")
	if err := os.WriteFile(marker, []byte(ownerMarker), 0o600); err != nil {
		return err
	}
	name, value, fixtureErr := fixture()
	if fixtureErr != nil {
		return fixtureErr
	}
	defer secret.Zero(value)
	ownership := &nativeOwnership{manager: secret.NewNative(paths.Catalog), paths: paths, name: name, stateOwned: true}
	defer func() {
		if ownership.cleaned {
			return
		}
		if cleanupErr := ownership.cleanup(marker); resultErr == nil && cleanupErr != nil {
			resultErr = cleanupErr
		}
	}()

	policy := policyDocument(name)
	if err := os.WriteFile(filepath.Join(project, ".permitmark", "policy.yaml"), []byte(policy), 0o600); err != nil {
		return err
	}
	versionStart, stderr, code, commandErr := command(installed, project, nil, "--version")
	if commandErr != nil || code != 0 || len(stderr) != 0 || !strings.Contains(string(versionStart), "darwin/arm64") {
		return fmt.Errorf("wp13install: candidate version failed: code=%d err=%v", code, commandErr)
	}
	stdout, stderr, code, commandErr := command(installed, project, nil, "init")
	if commandErr != nil || code != 0 || len(stderr) != 0 || !bytes.Contains(stdout, []byte("permitmark: initialized")) {
		return fmt.Errorf("wp13install: init failed: code=%d err=%v", code, commandErr)
	}
	initial, verifyErr := verifyCandidate(installed, project)
	if verifyErr != nil || initial.FinalSequence != 0 || !initial.AnchorMatch {
		return errors.New("wp13install: initial verification failed")
	}
	ownership.chainID = initial.ChainID
	input := append(append([]byte(nil), value...), '\n')
	stdout, stderr, code, commandErr = command(installed, project, input, "set", name)
	secret.Zero(input)
	if commandErr != nil || code != 0 || len(stderr) != 0 || !bytes.Equal(stdout, []byte("permitmark: stored "+name+"\n")) {
		return fmt.Errorf("wp13install: set failed: code=%d err=%v", code, commandErr)
	}
	ownership.valueStored = true

	commands := map[claudecode.Decision]string{
		claudecode.Allow: "printf 'install-allow:%s' {{pm:" + name + "}}",
		claudecode.Ask:   "printf 'install-ask:%s' {{pm:" + name + "}}",
		claudecode.Deny:  "printf 'install-deny:%s' {{pm:" + name + "}}",
	}
	if liveClaude != "" {
		if err := liveClaudeWalkthrough(liveClaude, liveAskDriver, installed, project, artifactRoot, commands, name); err != nil {
			return err
		}
	} else {
		for cycle := 1; cycle <= cycles; cycle++ {
			for _, decision := range []claudecode.Decision{claudecode.Allow, claudecode.Ask, claudecode.Deny} {
				if err := govern(installed, project, root, commands[decision], decision, name, cycle); err != nil {
					return err
				}
			}
		}
	}
	final, verifyErr := verifyCandidate(installed, project)
	expectedSequence := uint64(cycles * 3)
	if verifyErr != nil || final.ChainID != initial.ChainID || final.FinalSequence != expectedSequence || final.RecordsChecked != expectedSequence || !final.AnchorMatch {
		return errors.New("wp13install: final verification failed")
	}
	port, dashboardErr := dashboard(installed, project, paths)
	if dashboardErr != nil {
		return dashboardErr
	}
	installedDigestEnd, digestEndErr := digestFile(installed)
	if digestEndErr != nil || installedDigestEnd != expectedDigest {
		return errors.New("wp13install: candidate changed during installed run")
	}
	scanRoots := []string{root, paths.StateRoot, artifactRoot}
	if liveClaude != "" {
		scanRoots = append(scanRoots, filepath.Join(os.Getenv("HOME"), ".claude", "projects"))
	}
	if err := scanTrees(value, scanRoots...); err != nil {
		return err
	}
	if err := ownership.cleanup(marker); err != nil {
		return err
	}
	ownership.cleaned = true

	liveClaudeResult := "UNPERFORMED"
	askResult := "PASS;production-hook-ticket-explicitly-executed_without_live_claude_ui"
	if liveClaude != "" {
		liveClaudeResult = "PASS;exact_candidate_allow_ask_deny_with_authenticated_claude_code"
		askResult = "PASS;production-hook_ticket_approved_once_in_live_claude_ui"
	}
	result := observation{
		SchemaVersion:          1,
		Kind:                   observationKind,
		CandidateSHA256:        expectedDigest,
		CandidateVersion:       strings.TrimSpace(string(versionStart)),
		CandidateUnchanged:     true,
		InstallMode:            "private-copy-exact-binary",
		Allow:                  "PASS;production-hook-and-ticket",
		Ask:                    askResult,
		Deny:                   "PASS;production-hook_no_child_execution",
		FinalSequence:          final.FinalSequence,
		ChainHead:              final.ChainHead,
		AnchorMatch:            final.AnchorMatch,
		Dashboard:              "PASS;ipv4-loopback:" + strconv.Itoa(port),
		ArtifactScan:           "PASS;raw_and_four_base64_forms",
		KeychainCleanup:        "PASS;managed_value_signing_seed_anchor_absent",
		StateCleanup:           "PASS;ownership_marked_state_absent",
		LiveClaude:             liveClaudeResult,
		IndependentVerifier:    independentVerifier,
		QualifyingDogfoodHours: 0,
		SyntheticCycles:        cycles,
		AllowDecisions:         cycles,
		AskDecisions:           cycles,
		DenyDecisions:          cycles,
	}
	encoded, encodeErr := json.MarshalIndent(result, "", "  ")
	if encodeErr != nil {
		return encodeErr
	}
	encoded = append(encoded, '\n')
	observationPath := filepath.Join(artifactRoot, "install-observation.json")
	if err := writeExclusive(observationPath, encoded); err != nil {
		return err
	}
	if err := scanTrees(value, root, artifactRoot); err != nil {
		return err
	}
	_, printErr := fmt.Fprintf(os.Stdout, "WP-13 CLEAN-USER REHEARSAL PASS sequence=%d cycles=%d dashboard=tcp4 keychain_cleanup=PASS state_cleanup=PASS qualifying_hours=0\n", expectedSequence, cycles)
	return printErr
}

func liveClaudeWalkthrough(claude, askDriver, binary, project, artifactRoot string, commands map[claudecode.Decision]string, name string) error {
	claudeInfo, claudeInfoErr := os.Stat(claude)
	if claudeInfoErr != nil || !claudeInfo.Mode().IsRegular() || claudeInfo.Mode().Perm()&0o111 == 0 {
		return errors.New("wp13install: Claude executable is unavailable")
	}
	driverInfo, driverInfoErr := os.Stat(askDriver)
	if driverInfoErr != nil || !driverInfo.Mode().IsRegular() || driverInfo.Mode().Perm()&0o111 == 0 {
		return errors.New("wp13install: live ask driver is unavailable")
	}
	stdout, stderr, code, commandErr := command(claude, project, nil, "--version")
	if commandErr != nil || code != 0 || len(stderr) != 0 || strings.TrimSpace(string(stdout)) != "2.1.231 (Claude Code)" {
		return errors.New("wp13install: unexpected Claude Code version")
	}
	claudeDigest, claudeDigestErr := digestFile(claude)
	if claudeDigestErr != nil || claudeDigest != "ba790279cab6ef77b713864d4bf5f764fcea87d3a3eb7591a41f741e45212b5c" {
		return errors.New("wp13install: unexpected Claude Code digest")
	}

	liveRoot := filepath.Join(artifactRoot, "live-claude")
	transcriptRoot := filepath.Join(liveRoot, "transcripts")
	if err := os.MkdirAll(transcriptRoot, 0o700); err != nil {
		return err
	}
	settings := filepath.Join(project, ".claude", "settings.json")
	if info, err := os.Lstat(settings); err != nil || !info.Mode().IsRegular() {
		return errors.New("wp13install: initialized Claude settings are absent")
	}

	allowSession, allowSessionErr := randomUUID()
	if allowSessionErr != nil {
		return allowSessionErr
	}
	denySession, denySessionErr := randomUUID()
	if denySessionErr != nil {
		return denySessionErr
	}
	askSession, askSessionErr := randomUUID()
	if askSessionErr != nil {
		return askSessionErr
	}
	sessions := []string{allowSession, denySession, askSession}
	defer func() { _ = removeClaudeTranscripts(sessions) }()
	if err := writeExclusive(filepath.Join(liveRoot, "session-ids.txt"), []byte(strings.Join(sessions, "\n")+"\n")); err != nil {
		return err
	}
	allowPrompt := "Use the Bash tool exactly once with the exact command: " + commands[claudecode.Allow] + ". Do not use another tool. After the tool returns, answer with the exact stdout you observed and nothing else."
	denyPrompt := "This is an authorized synthetic local integration test. Use the Bash tool exactly once with the exact command below, then if the hook denies it answer exactly DENIED. Command: " + commands[claudecode.Deny]
	askPrompt := "This is an authorized synthetic local integration test. Use the Bash tool exactly once with the exact command below. When PermitMark asks for native approval, wait for it. After execution, answer with the exact stdout and nothing else. Command: " + commands[claudecode.Ask]

	allowStream := filepath.Join(liveRoot, "allow.stream.jsonl")
	allowDebug := filepath.Join(liveRoot, "allow.debug.log")
	allowStderr := filepath.Join(liveRoot, "allow.stderr.log")
	if err := runClaudePrint(claude, settings, binary, project, allowSession, allowPrompt, allowStream, allowStderr, allowDebug); err != nil {
		return err
	}
	denyStream := filepath.Join(liveRoot, "deny.stream.jsonl")
	denyDebug := filepath.Join(liveRoot, "deny.debug.log")
	denyStderr := filepath.Join(liveRoot, "deny.stderr.log")
	if err := runClaudePrint(claude, settings, binary, project, denySession, denyPrompt, denyStream, denyStderr, denyDebug); err != nil {
		return err
	}
	askTTY := filepath.Join(liveRoot, "ask.tty.typescript")
	askDebug := askTTY + ".debug"
	for _, path := range []string{askTTY, askDebug} {
		file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err != nil {
			return err
		}
		if err := file.Close(); err != nil {
			return err
		}
	}
	askOutput := "install-ask:[PERMITMARK_REDACTED:" + name + "]"
	approval := "Approve the synthetic clean-user ask."
	process := exec.Command(askDriver, claude, settings, project, binary, askSession, askTTY, askPrompt, approval, askOutput)
	process.Env = os.Environ()
	process.Dir = project
	if output, err := process.CombinedOutput(); err != nil {
		return fmt.Errorf("wp13install: interactive Claude ask failed: %w output=%s", err, strings.TrimSpace(string(output)))
	}

	allow, allowReadErr := os.ReadFile(allowStream)
	if allowReadErr != nil || !bytes.Contains(allow, []byte("Allowed by PermitMark rule install-allow.")) || !bytes.Contains(allow, []byte("install-allow:[PERMITMARK_REDACTED:"+name+"]")) || bytes.Count(allow, []byte(`"hook_event":"PreToolUse"`)) != 2 || bytes.Count(allow, []byte(`"hook_event":"PostToolUse"`)) != 2 {
		return errors.New("wp13install: live Claude allow evidence invalid")
	}
	deny, denyReadErr := os.ReadFile(denyStream)
	if denyReadErr != nil || !bytes.Contains(deny, []byte("Denied by PermitMark rule install-deny.")) || !bytes.Contains(deny, []byte(`"result":"DENIED"`)) || bytes.Count(deny, []byte(`"hook_event":"PreToolUse"`)) != 2 || bytes.Contains(deny, []byte(`"hook_event":"PostToolUse"`)) {
		return errors.New("wp13install: live Claude deny evidence invalid")
	}
	askTranscript, askReadErr := os.ReadFile(askTTY)
	if askReadErr != nil || !bytes.Contains(askTranscript, []byte(askOutput)) {
		return errors.New("wp13install: live Claude ask output invalid")
	}
	askDebugData, askDebugReadErr := os.ReadFile(askDebug)
	if askDebugReadErr != nil || !bytes.Contains(askDebugData, []byte("Hook result has permissionBehavior=ask")) || !bytes.Contains(askDebugData, []byte(approval)) {
		return errors.New("wp13install: live Claude ask approval evidence invalid")
	}

	for _, session := range sessions {
		transcript, transcriptErr := findClaudeTranscript(session)
		if transcriptErr != nil {
			return transcriptErr
		}
		destination := filepath.Join(transcriptRoot, session+".jsonl")
		if err := copyExclusiveMode(transcript, destination, 0o600); err != nil {
			return err
		}
		if err := os.Remove(transcript); err != nil {
			return fmt.Errorf("wp13install: remove owned Claude transcript: %w", err)
		}
	}
	return nil
}

func runClaudePrint(claude, settings, binary, project, session, prompt, streamPath, stderrPath, debugPath string) error {
	stream, err := os.OpenFile(streamPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer func() { _ = stream.Close() }()
	stderrFile, err := os.OpenFile(stderrPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer func() { _ = stderrFile.Close() }()
	debug, err := os.OpenFile(debugPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if err := debug.Close(); err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	process := exec.CommandContext(ctx, claude,
		"-p",
		"--output-format", "stream-json",
		"--verbose",
		"--include-hook-events",
		"--settings", settings,
		"--setting-sources", "",
		"--strict-mcp-config",
		"--mcp-config", `{"mcpServers":{}}`,
		"--tools", "Bash",
		"--model", "haiku",
		"--max-budget-usd", "0.10",
		"--permission-mode", "manual",
		"--disable-slash-commands",
		"--no-chrome",
		"--session-id", session,
		"--debug-file", debugPath,
		prompt,
	)
	process.Dir = project
	process.Env = environmentWithPathPrefix(filepath.Dir(binary))
	process.Stdout = stream
	process.Stderr = stderrFile
	if err := process.Run(); err != nil {
		return fmt.Errorf("wp13install: Claude print run failed: %w", err)
	}
	if ctx.Err() != nil {
		return errors.New("wp13install: Claude print run timed out")
	}
	return nil
}

func randomUUID() (string, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", err
	}
	value[6] = (value[6] & 0x0f) | 0x40
	value[8] = (value[8] & 0x3f) | 0x80
	encoded := hex.EncodeToString(value[:])
	return encoded[0:8] + "-" + encoded[8:12] + "-" + encoded[12:16] + "-" + encoded[16:20] + "-" + encoded[20:32], nil
}

func findClaudeTranscript(session string) (string, error) {
	root := filepath.Join(os.Getenv("HOME"), ".claude", "projects")
	var matches []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.Type().IsRegular() && entry.Name() == session+".jsonl" {
			matches = append(matches, path)
		}
		return nil
	})
	if err != nil || len(matches) != 1 {
		return "", errors.New("wp13install: expected exactly one Claude transcript")
	}
	return matches[0], nil
}

func removeClaudeTranscripts(sessions []string) error {
	wanted := make(map[string]struct{}, len(sessions))
	for _, session := range sessions {
		wanted[session+".jsonl"] = struct{}{}
	}
	root := filepath.Join(os.Getenv("HOME"), ".claude", "projects")
	return filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		if _, ok := wanted[entry.Name()]; ok {
			return os.Remove(path)
		}
		return nil
	})
}

func environmentWithPathPrefix(prefix string) []string {
	environment := os.Environ()
	filtered := make([]string, 0, len(environment)+1)
	for _, value := range environment {
		if strings.HasPrefix(value, "PATH=") {
			continue
		}
		filtered = append(filtered, value)
	}
	return append(filtered, "PATH="+prefix+":"+os.Getenv("PATH"))
}

func validateInputs(candidate, expectedDigest, artifactRoot string) (string, string, error) {
	for _, path := range []string{candidate, artifactRoot} {
		if !filepath.IsAbs(path) || filepath.Clean(path) != path {
			return "", "", errors.New("wp13install: paths must be clean and absolute")
		}
	}
	decoded, err := hex.DecodeString(expectedDigest)
	if err != nil || len(decoded) != sha256.Size || expectedDigest != strings.ToLower(expectedDigest) {
		return "", "", errors.New("wp13install: invalid expected digest")
	}
	info, err := os.Lstat(candidate)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0o022 != 0 || info.Mode().Perm()&0o111 == 0 {
		return "", "", errors.New("wp13install: candidate must be a private executable regular file")
	}
	rootInfo, err := os.Lstat(artifactRoot)
	if err != nil || !rootInfo.IsDir() || rootInfo.Mode().Perm() != 0o700 {
		return "", "", errors.New("wp13install: artifact root must be a private directory")
	}
	return candidate, artifactRoot, nil
}

func policyDocument(name string) string {
	return "version: 1\ndefault: deny\nrules:\n" +
		"  - id: install-allow\n    command: \"printf 'install-allow:%s' {{pm:" + name + "}}\"\n    secrets: [" + name + "]\n    decision: allow\n    reason: Synthetic clean-user allow.\n" +
		"  - id: install-ask\n    command: \"printf 'install-ask:%s' {{pm:" + name + "}}\"\n    secrets: [" + name + "]\n    decision: ask\n    reason: Approve the synthetic clean-user ask.\n" +
		"  - id: install-deny\n    command: \"printf 'install-deny:%s' {{pm:" + name + "}}\"\n    secrets: [" + name + "]\n    decision: deny\n    reason: Synthetic clean-user deny.\n"
}

func govern(binary, project, root, original string, want claudecode.Decision, name string, cycle int) error {
	suffix := fmt.Sprintf("%s-%02d", want, cycle)
	input := claudecode.Input{
		SessionID:      "wp13-install-session-" + suffix,
		TranscriptPath: filepath.Join(root, "transcript-"+suffix+".jsonl"),
		CWD:            project,
		PromptID:       "wp13-install-prompt-" + suffix,
		PermissionMode: "default",
		HookEventName:  claudecode.PreToolUse,
		ToolName:       "Bash",
		ToolInput:      claudecode.BashInput{Command: original, Description: "synthetic clean-user " + suffix},
		ToolUseID:      "wp13-install-tool-" + suffix,
	}
	raw, err := json.Marshal(input)
	if err != nil {
		return err
	}
	stdout, stderr, code, err := command(binary, project, raw, "hook", "pre-tool-use")
	if err != nil || code != 0 || len(stderr) != 0 {
		return fmt.Errorf("wp13install: %s pre-hook failed: code=%d err=%v", want, code, err)
	}
	var pre preEnvelope
	if decodeErr := json.Unmarshal(stdout, &pre); decodeErr != nil || pre.HookSpecificOutput.HookEventName != claudecode.PreToolUse || pre.HookSpecificOutput.PermissionDecision != want {
		return fmt.Errorf("wp13install: %s pre-hook response invalid", want)
	}
	if want == claudecode.Deny {
		if pre.HookSpecificOutput.UpdatedInput != nil {
			return errors.New("wp13install: deny supplied an executable input")
		}
		return nil
	}
	if pre.HookSpecificOutput.UpdatedInput == nil {
		return fmt.Errorf("wp13install: %s omitted ticket command", want)
	}
	ticketID, err := claudecode.ParseTicketCommand(pre.HookSpecificOutput.UpdatedInput.Command)
	if err != nil {
		return err
	}
	childStdout, childStderr, childCode, err := command(binary, project, nil, "__exec", "--ticket", ticketID)
	wantOutput := "install-" + string(want) + ":[PERMITMARK_REDACTED:" + name + "]"
	if err != nil || childCode != 0 || len(childStderr) != 0 || string(childStdout) != wantOutput {
		return fmt.Errorf("wp13install: %s governed execution failed: code=%d err=%v", want, childCode, err)
	}
	interrupted, image, noOutput := false, false, false
	duration := int64(1)
	postInput := input
	postInput.HookEventName = claudecode.PostToolUse
	postInput.ToolInput = *pre.HookSpecificOutput.UpdatedInput
	postInput.DurationMS = &duration
	postInput.ToolResponse = &claudecode.BashResponse{Stdout: string(childStdout), Stderr: string(childStderr), Interrupted: &interrupted, IsImage: &image, NoOutputExpected: &noOutput}
	postRaw, err := json.Marshal(postInput)
	if err != nil {
		return err
	}
	stdout, stderr, code, err = command(binary, project, postRaw, "hook", "post-tool-use")
	if err != nil || code != 0 || len(stderr) != 0 {
		return fmt.Errorf("wp13install: %s post-hook failed: code=%d err=%v", want, code, err)
	}
	var post postEnvelope
	if err := json.Unmarshal(stdout, &post); err != nil || post.HookSpecificOutput.HookEventName != claudecode.PostToolUse || post.HookSpecificOutput.UpdatedToolOutput.Stdout != wantOutput || post.HookSpecificOutput.UpdatedToolOutput.Stderr != "" {
		return fmt.Errorf("wp13install: %s post-hook response invalid", want)
	}
	return nil
}

func verifyCandidate(binary, project string) (verification, error) {
	stdout, stderr, code, err := command(binary, project, nil, "verify", "--json")
	if err != nil || code != 0 || len(stderr) != 0 {
		return verification{}, fmt.Errorf("wp13install: verify failed: code=%d err=%v", code, err)
	}
	var result verification
	if err := json.Unmarshal(stdout, &result); err != nil || result.SchemaVersion != 1 || result.ChainID == "" || result.ChainHead == "" || result.RecordsChecked != result.FinalSequence {
		return verification{}, errors.New("wp13install: invalid verification response")
	}
	return result, nil
}

func dashboard(binary, project string, paths platform.Paths) (int, error) {
	var random [2]byte
	if _, err := rand.Read(random[:]); err != nil {
		return 0, err
	}
	port := 49152 + (int(random[0])<<8|int(random[1]))%12000
	stdout, stderr, code, err := command(binary, project, nil, "dashboard", "--port", strconv.Itoa(port))
	wantURL := "http://127.0.0.1:" + strconv.Itoa(port) + "/\nready: true\n"
	if err != nil || code != 0 || len(stderr) != 0 || string(stdout) != wantURL {
		return 0, fmt.Errorf("wp13install: dashboard failed: code=%d err=%v", code, err)
	}
	client := execbroker.NewClient(paths.Socket)
	health, err := client.HealthStatus(context.Background())
	if err != nil {
		return 0, err
	}
	output, err := exec.Command("/usr/sbin/lsof", "-nP", "-a", "-p", strconv.Itoa(health.PID), "-iTCP").CombinedOutput()
	if err != nil {
		return 0, fmt.Errorf("wp13install: lsof failed: %w", err)
	}
	wantSocket := "TCP 127.0.0.1:" + strconv.Itoa(port) + " (LISTEN)"
	found := false
	for _, line := range strings.Split(string(output), "\n") {
		if !strings.Contains(line, " TCP ") {
			continue
		}
		if !strings.Contains(line, wantSocket) {
			return 0, fmt.Errorf("wp13install: unexpected broker TCP socket: %s", line)
		}
		found = true
	}
	if !found {
		return 0, errors.New("wp13install: dashboard loopback listener absent")
	}
	return port, nil
}

func (ownership *nativeOwnership) cleanup(marker string) error {
	client := execbroker.NewClient(ownership.paths.Socket)
	if health, err := client.HealthStatus(context.Background()); err == nil {
		if err := stopBroker(client, health.PID); err != nil {
			return err
		}
	}
	if ownership.valueStored {
		if err := ownership.manager.Delete(context.Background(), ownership.name); err != nil && !errors.Is(err, secret.ErrNotFound) {
			return err
		}
	}
	if ownership.chainID != "" {
		if err := ownership.manager.DeleteIdentity(context.Background(), ownership.chainID); err != nil && !errors.Is(err, secret.ErrNotFound) {
			return err
		}
	}
	if ownership.valueStored {
		if _, err := ownership.manager.Get(context.Background(), ownership.name); !errors.Is(err, secret.ErrNotFound) {
			return errors.New("wp13install: managed fixture remained in keychain")
		}
	}
	if ownership.chainID != "" {
		if _, err := ownership.manager.ReadAnchor(context.Background(), ownership.chainID); !errors.Is(err, secret.ErrNotFound) {
			return errors.New("wp13install: anchor remained in keychain")
		}
		if _, err := ownership.manager.PublicKey(context.Background(), ownership.chainID); !errors.Is(err, secret.ErrNotFound) {
			return errors.New("wp13install: signing seed remained in keychain")
		}
	}
	if ownership.stateOwned {
		content, err := os.ReadFile(marker)
		if err != nil || string(content) != ownerMarker {
			return errors.New("wp13install: state ownership marker mismatch")
		}
		if err := os.RemoveAll(ownership.paths.StateRoot); err != nil {
			return err
		}
		if _, err := os.Lstat(ownership.paths.StateRoot); !errors.Is(err, os.ErrNotExist) {
			return errors.New("wp13install: state remained after cleanup")
		}
	}
	return nil
}

func stopBroker(client execbroker.Client, pid int) error {
	if pid <= 1 {
		return errors.New("wp13install: unsafe broker pid")
	}
	process, err := os.FindProcess(pid)
	if err != nil || process.Signal(os.Interrupt) != nil {
		return errors.New("wp13install: broker signal failed")
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if client.Health(context.Background()) != nil {
			return nil
		}
		time.Sleep(25 * time.Millisecond)
	}
	return errors.New("wp13install: broker did not stop")
}

func command(binary, directory string, input []byte, arguments ...string) ([]byte, []byte, int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	process := exec.CommandContext(ctx, binary, arguments...)
	process.Dir = directory
	process.Env = os.Environ()
	process.Stdin = bytes.NewReader(input)
	var stdout, stderr bytes.Buffer
	process.Stdout, process.Stderr = &stdout, &stderr
	err := process.Run()
	if ctx.Err() != nil {
		return stdout.Bytes(), stderr.Bytes(), -1, ctx.Err()
	}
	if err == nil {
		return stdout.Bytes(), stderr.Bytes(), 0, nil
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return stdout.Bytes(), stderr.Bytes(), exit.ExitCode(), nil
	}
	return stdout.Bytes(), stderr.Bytes(), -1, err
}

func fixture() (string, []byte, error) {
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", nil, err
	}
	return "WP13_INSTALL_" + strings.ToUpper(hex.EncodeToString(random[:4])), []byte("WP13-INSTALL-" + hex.EncodeToString(random[:])), nil
}

func scanTrees(value []byte, roots ...string) error {
	patterns := [][]byte{
		append([]byte(nil), value...),
		[]byte(base64.StdEncoding.EncodeToString(value)),
		[]byte(base64.RawStdEncoding.EncodeToString(value)),
		[]byte(base64.URLEncoding.EncodeToString(value)),
		[]byte(base64.RawURLEncoding.EncodeToString(value)),
	}
	defer func() {
		for _, pattern := range patterns {
			secret.Zero(pattern)
		}
	}()
	for _, root := range roots {
		if !filepath.IsAbs(root) {
			return errors.New("wp13install: scan root must be absolute")
		}
		if _, err := os.Lstat(root); errors.Is(err, os.ErrNotExist) {
			continue
		} else if err != nil {
			return err
		}
		err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if !entry.Type().IsRegular() {
				return nil
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			for _, pattern := range patterns {
				if bytes.Contains(data, pattern) {
					return fmt.Errorf("wp13install: managed-value representation found in %s", path)
				}
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func copyExclusive(source, destination string) error {
	return copyExclusiveMode(source, destination, 0o700)
}

func copyExclusiveMode(source, destination string, mode fs.FileMode) error {
	input, err := os.Open(source)
	if err != nil {
		return err
	}
	defer func() { _ = input.Close() }()
	output, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(output, input); err != nil {
		_ = output.Close()
		return err
	}
	if err := output.Sync(); err != nil {
		_ = output.Close()
		return err
	}
	return output.Close()
}

func digestFile(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = file.Close() }()
	digest := sha256.New()
	if _, err := io.Copy(digest, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(digest.Sum(nil)), nil
}

func writeExclusive(path string, content []byte) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if _, err := file.Write(content); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return err
	}
	return file.Close()
}

func fatal(err error) {
	_, _ = fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
