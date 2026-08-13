package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/lokomotifai/permitmark/internal/app"
	"github.com/lokomotifai/permitmark/internal/execbroker"
	"github.com/lokomotifai/permitmark/internal/platform"
	"github.com/lokomotifai/permitmark/internal/secret"
)

type verification struct {
	SchemaVersion  uint64 `json:"schema_version"`
	ChainID        string `json:"chain_id"`
	RecordsChecked uint64 `json:"records_checked"`
	FinalSequence  uint64 `json:"final_sequence"`
	ChainHead      string `json:"chain_head"`
	AnchorMatch    bool   `json:"anchor_match"`
}

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "__fixture-output":
			if len(os.Args) != 3 {
				os.Exit(91)
			}
			_, _ = os.Stdout.WriteString(os.Args[2])
			return
		case "__fixture-exit":
			if len(os.Args) != 3 {
				os.Exit(92)
			}
			os.Exit(17)
		case "--native-harness":
			if err := runHarness(); err != nil {
				_, _ = fmt.Fprintf(os.Stderr, "wp08-native: %v\n", err)
				os.Exit(1)
			}
			return
		}
	}
	os.Exit(app.Run(os.Args[1:], os.Stdout, os.Stderr))
}

func runHarness() error {
	root, createRootErr := os.MkdirTemp("", "permitmark-wp08-native.")
	if createRootErr != nil {
		return createRootErr
	}
	defer func() { _ = os.RemoveAll(root) }()
	if chmodErr := os.Chmod(root, 0o700); chmodErr != nil {
		return chmodErr
	}
	project := filepath.Join(root, "project")
	for _, directory := range []string{project, filepath.Join(project, ".permitmark")} {
		if mkdirErr := os.MkdirAll(directory, 0o700); mkdirErr != nil {
			return mkdirErr
		}
	}
	paths, pathsErr := platform.ProductionPaths()
	if pathsErr != nil {
		return pathsErr
	}
	if _, stateErr := os.Lstat(paths.StateRoot); !errors.Is(stateErr, os.ErrNotExist) {
		return errors.New("production PermitMark state already exists; native harness refused to modify it")
	}
	if mkdirStateErr := os.MkdirAll(paths.StateRoot, 0o700); mkdirStateErr != nil {
		return mkdirStateErr
	}
	defer func() { _ = os.RemoveAll(paths.StateRoot) }()
	if markerWriteErr := os.WriteFile(filepath.Join(paths.StateRoot, ".wp08-native-owner"), []byte("isolated synthetic gate\n"), 0o600); markerWriteErr != nil {
		return markerWriteErr
	}
	executable, executableErr := os.Executable()
	if executableErr != nil {
		return executableErr
	}
	executable, executableErr = filepath.EvalSymlinks(executable)
	if executableErr != nil {
		return executableErr
	}
	name, value, fixtureErr := fixture()
	if fixtureErr != nil {
		return fixtureErr
	}
	defer secret.Zero(value)
	policy := fmt.Sprintf("version: 1\ndefault: deny\nrules:\n  - id: native-quickstart\n    command: '*{{pm:%s}}*'\n    secrets:\n      - %s\n    decision: allow\n    reason: Allow the isolated native quick-start fixture.\n", name, name)
	if policyWriteErr := os.WriteFile(filepath.Join(project, ".permitmark", "policy.yaml"), []byte(policy), 0o600); policyWriteErr != nil {
		return policyWriteErr
	}
	claudePrefix := []byte("# Existing project guidance\n\nPreserve this line.\n")
	if claudeWriteErr := os.WriteFile(filepath.Join(project, "CLAUDE.md"), claudePrefix, 0o600); claudeWriteErr != nil {
		return claudeWriteErr
	}
	environment := os.Environ()
	run := func(input []byte, arguments ...string) ([]byte, []byte, int, error) {
		command := exec.Command(executable, arguments...)
		command.Dir = project
		command.Env = environment
		command.Stdin = bytes.NewReader(input)
		var stdout, stderr bytes.Buffer
		command.Stdout, command.Stderr = &stdout, &stderr
		commandErr := command.Run()
		code := 0
		if commandErr != nil {
			var exit *exec.ExitError
			if !errors.As(commandErr, &exit) {
				return stdout.Bytes(), stderr.Bytes(), -1, commandErr
			}
			code = exit.ExitCode()
		}
		return stdout.Bytes(), stderr.Bytes(), code, nil
	}
	stdout, stderr, code, commandErr := run(nil, "init")
	if commandErr != nil || code != 0 || len(stderr) != 0 || !bytes.Contains(stdout, []byte("permitmark: initialized")) {
		return fmt.Errorf("init code=%d stderr=%q err=%v", code, stderr, commandErr)
	}
	stdout, stderr, code, commandErr = run(append(append([]byte(nil), value...), '\n'), "set", name)
	if commandErr != nil || code != 0 || len(stderr) != 0 || !bytes.Equal(stdout, []byte("permitmark: stored "+name+"\n")) {
		return fmt.Errorf("set code=%d stderr=%q err=%v", code, stderr, commandErr)
	}
	marker := filepath.Join(project, "shell-must-not-create")
	literal := "literal;$(touch " + marker + ")|{{pm:" + name + "}}"
	stdout, stderr, code, commandErr = run(nil, "run", "--", executable, "__fixture-output", literal)
	wantOutput := "literal;$(touch " + marker + ")|[PERMITMARK_REDACTED:" + name + "]"
	if commandErr != nil || code != 0 || len(stderr) != 0 || string(stdout) != wantOutput {
		return fmt.Errorf("direct output code=%d stdout=%q stderr=%q err=%v", code, stdout, stderr, commandErr)
	}
	if _, markerErr := os.Stat(marker); !errors.Is(markerErr, os.ErrNotExist) {
		return errors.New("direct argument was interpreted by a shell")
	}
	firstVerify, verifyErr := verify(run)
	if verifyErr != nil || firstVerify.FinalSequence != 1 || !firstVerify.AnchorMatch {
		return fmt.Errorf("first verify sequence=%d err=%v", firstVerify.FinalSequence, verifyErr)
	}
	client := execbroker.NewClient(paths.Socket)
	health, healthErr := client.HealthStatus(context.Background())
	if healthErr != nil {
		return healthErr
	}
	if stopErr := stopBroker(client, health.PID); stopErr != nil {
		return fmt.Errorf("broker restart setup: %w", stopErr)
	}
	stdout, stderr, code, commandErr = run(nil, "run", "--", executable, "__fixture-exit", "{{pm:"+name+"}}")
	if commandErr != nil || code != 17 || len(stdout) != 0 || len(stderr) != 0 {
		return fmt.Errorf("exit propagation code=%d stdout=%q stderr=%q err=%v", code, stdout, stderr, commandErr)
	}
	secondVerify, verifyErr := verify(run)
	if verifyErr != nil || secondVerify.FinalSequence != 2 || secondVerify.ChainID != firstVerify.ChainID || !secondVerify.AnchorMatch {
		return fmt.Errorf("second verify sequence=%d err=%v", secondVerify.FinalSequence, verifyErr)
	}
	settingsBefore, _ := os.ReadFile(filepath.Join(project, ".claude", "settings.json"))
	claudeBefore, _ := os.ReadFile(filepath.Join(project, "CLAUDE.md"))
	_, stderr, code, commandErr = run(nil, "init")
	settingsAfter, _ := os.ReadFile(filepath.Join(project, ".claude", "settings.json"))
	claudeAfter, _ := os.ReadFile(filepath.Join(project, "CLAUDE.md"))
	if commandErr != nil || code != 0 || len(stderr) != 0 || !bytes.Equal(settingsBefore, settingsAfter) || !bytes.Equal(claudeBefore, claudeAfter) || !bytes.HasPrefix(claudeAfter, claudePrefix) {
		return fmt.Errorf("idempotent re-init failed code=%d stderr=%q err=%v", code, stderr, commandErr)
	}
	health, healthErr = client.HealthStatus(context.Background())
	if healthErr == nil {
		_ = stopBroker(client, health.PID)
	}
	manager := secret.NewNative(paths.Catalog)
	if deleteErr := manager.Delete(context.Background(), name); deleteErr != nil {
		return fmt.Errorf("managed fixture cleanup: %w", deleteErr)
	}
	if identityDeleteErr := manager.DeleteIdentity(context.Background(), secondVerify.ChainID); identityDeleteErr != nil {
		return fmt.Errorf("identity cleanup: %w", identityDeleteErr)
	}
	if _, getErr := manager.Get(context.Background(), name); !errors.Is(getErr, secret.ErrNotFound) {
		return errors.New("managed fixture remained in keychain")
	}
	if _, anchorErr := manager.ReadAnchor(context.Background(), secondVerify.ChainID); !errors.Is(anchorErr, secret.ErrNotFound) {
		return errors.New("anchor remained in keychain")
	}
	if _, signingErr := manager.PublicKey(context.Background(), secondVerify.ChainID); !errors.Is(signingErr, secret.ErrNotFound) {
		return errors.New("signing seed remained in keychain")
	}
	if scanErr := scanTree(root, value); scanErr != nil {
		return scanErr
	}
	if stateScanErr := scanTree(paths.StateRoot, value); stateScanErr != nil {
		return stateScanErr
	}
	_, _ = fmt.Fprintf(os.Stdout, "WP-08 native quick start PASS chain=%s sequence=%d broker_restart=PASS keychain_cleanup=PASS artifact_scan=0\n", secondVerify.ChainID, secondVerify.FinalSequence)
	return nil
}

func stopBroker(client execbroker.Client, pid int) error {
	process, err := os.FindProcess(pid)
	if err != nil || process.Signal(os.Interrupt) != nil {
		return errors.New("signal failed")
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if client.Health(context.Background()) != nil {
			return nil
		}
		time.Sleep(25 * time.Millisecond)
	}
	return errors.New("broker did not stop")
}

func verify(run func([]byte, ...string) ([]byte, []byte, int, error)) (verification, error) {
	stdout, stderr, code, err := run(nil, "verify", "--json")
	if err != nil || code != 0 || len(stderr) != 0 {
		return verification{}, fmt.Errorf("verify code=%d stderr=%q err=%v", code, stderr, err)
	}
	var result verification
	if decodeErr := json.Unmarshal(stdout, &result); decodeErr != nil || result.SchemaVersion != 1 || result.RecordsChecked != result.FinalSequence || result.ChainHead == "" {
		return verification{}, errors.New("invalid verification result")
	}
	return result, nil
}

func fixture() (string, []byte, error) {
	var random [12]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", nil, err
	}
	name := "WP08_NATIVE_" + strings.ToUpper(hex.EncodeToString(random[:4]))
	value := []byte("WP08-NATIVE-" + hex.EncodeToString(random[:]))
	return name, value, nil
}

func scanTree(root string, value []byte) error {
	representations := [][]byte{
		append([]byte(nil), value...),
		[]byte(base64.StdEncoding.EncodeToString(value)),
		[]byte(base64.RawStdEncoding.EncodeToString(value)),
		[]byte(base64.URLEncoding.EncodeToString(value)),
		[]byte(base64.RawURLEncoding.EncodeToString(value)),
	}
	return filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, representation := range representations {
			if len(representation) > 0 && bytes.Contains(data, representation) {
				return fmt.Errorf("managed fixture found in %s", path)
			}
		}
		return nil
	})
}
