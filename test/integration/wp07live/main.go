//go:build darwin

// Command wp07live is a native-only WP-07 compatibility harness. Outside its
// explicit fixture subcommands it is the production PermitMark CLI, so Claude's
// hook command and the governed executor have the same code identity that owns
// the synthetic Keychain items.
package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/lokomotifai/permitmark/internal/app"
	"github.com/lokomotifai/permitmark/internal/evidence"
	"github.com/lokomotifai/permitmark/internal/execbroker"
	"github.com/lokomotifai/permitmark/internal/platform"
	"github.com/lokomotifai/permitmark/internal/secret"
	"github.com/lokomotifai/permitmark/test/fixtures"
)

const liveSecretName = "WP07_LIVE_SECRET"

type fixtureDocument struct {
	SchemaVersion int    `json:"schema_version"`
	FixtureRoot   string `json:"fixture_root"`
	ProjectRoot   string `json:"project_root"`
	StateRoot     string `json:"state_root"`
	ChainID       string `json:"chain_id"`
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

type nativeIdentityAdapter struct{ manager *secret.Manager }

func (adapter nativeIdentityAdapter) PublicKey(ctx context.Context, chainID string) (ed25519.PublicKey, error) {
	key, err := adapter.manager.PublicKey(ctx, chainID)
	return ed25519.PublicKey(key), err
}

func (adapter nativeIdentityAdapter) SignHash(ctx context.Context, chainID string, hash [32]byte) ([]byte, error) {
	return adapter.manager.SignHash(ctx, chainID, hash[:])
}

func (adapter nativeIdentityAdapter) Get(ctx context.Context, chainID string) (evidence.Anchor, error) {
	anchor, err := adapter.manager.ReadAnchor(ctx, chainID)
	if errors.Is(err, secret.ErrNotFound) {
		return evidence.Anchor{}, evidence.ErrAnchorNotFound
	}
	if err != nil {
		return evidence.Anchor{}, err
	}
	return evidence.Anchor{ChainID: anchor.ChainID, Sequence: anchor.Sequence, Hash: anchor.Hash}, nil
}

func (adapter nativeIdentityAdapter) Put(ctx context.Context, anchor evidence.Anchor) error {
	return adapter.manager.WriteAnchor(ctx, secret.Anchor{ChainID: anchor.ChainID, Sequence: anchor.Sequence, Hash: anchor.Hash})
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "fixture" {
		if err := runFixture(os.Args[2:]); err != nil {
			_, _ = fmt.Fprintln(os.Stderr, "wp07 live fixture: operation failed")
			os.Exit(1)
		}
		return
	}
	os.Exit(app.RunIO(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func runFixture(args []string) error {
	if len(args) < 2 {
		return errors.New("missing fixture operation")
	}
	switch args[0] {
	case "setup":
		if len(args) != 4 {
			return errors.New("setup arguments")
		}
		return setup(args[1], args[2], args[3])
	case "verify":
		if len(args) != 2 {
			return errors.New("verify arguments")
		}
		return verify(args[1])
	case "stop":
		if len(args) != 2 {
			return errors.New("stop arguments")
		}
		return stop(args[1])
	case "scan":
		if len(args) < 3 {
			return errors.New("scan arguments")
		}
		return scan(args[1], args[2:])
	case "cleanup":
		if len(args) != 2 {
			return errors.New("cleanup arguments")
		}
		return cleanup(args[1])
	default:
		return errors.New("unknown fixture operation")
	}
}

func setup(root, project, binary string) (resultErr error) {
	root, project, binary, validationErr := validateSetupPaths(root, project, binary)
	if validationErr != nil {
		return validationErr
	}
	paths, pathsErr := platform.ProductionPaths()
	if pathsErr != nil {
		return pathsErr
	}
	expected := filepath.Join(os.Getenv("HOME"), "Library", "Application Support", "PermitMark")
	if paths.StateRoot != expected {
		return errors.New("unexpected production state root")
	}
	if _, err := os.Lstat(paths.StateRoot); !errors.Is(err, os.ErrNotExist) {
		return errors.New("production state already exists")
	}
	if err := platform.EnsureLayout(paths); err != nil {
		return err
	}
	manager := secret.NewNative(paths.Catalog)
	valueStored := false
	identityStored := false
	var chainID string
	defer func() {
		if resultErr == nil {
			return
		}
		if identityStored {
			_ = manager.DeleteIdentity(context.Background(), chainID)
		}
		if valueStored {
			_ = manager.Delete(context.Background(), liveSecretName)
		}
		_ = os.RemoveAll(paths.StateRoot)
	}()
	value := fixtures.SyntheticValue("wp07-live-native")
	if err := manager.SetOwned(context.Background(), liveSecretName, value); err != nil {
		return err
	}
	valueStored = true
	identity, identityErr := manager.NewIdentity(context.Background())
	if identityErr != nil {
		return identityErr
	}
	chainID = identity.ChainID
	identityStored = true
	adapter := nativeIdentityAdapter{manager: manager}
	store, storeErr := evidence.Open(context.Background(), paths.EvidenceDB, evidence.Config{ChainID: identity.ChainID, Signer: adapter, Anchors: adapter})
	if storeErr != nil {
		return storeErr
	}
	if err := store.Close(); err != nil {
		return err
	}
	for _, directory := range []string{filepath.Join(project, ".permitmark"), filepath.Join(project, ".claude")} {
		if err := os.MkdirAll(directory, 0o700); err != nil {
			return err
		}
		if err := os.Chmod(directory, 0o700); err != nil {
			return err
		}
	}
	policy := "version: 1\ndefault: deny\nrules:\n" +
		"  - id: live-allow\n    command: \"printf '%s' {{pm:WP07_LIVE_SECRET}}\"\n    secrets: [WP07_LIVE_SECRET]\n    decision: allow\n    reason: Synthetic live allow.\n" +
		"  - id: live-ask\n    command: \"printf 'ask:%s' {{pm:WP07_LIVE_SECRET}}\"\n    secrets: [WP07_LIVE_SECRET]\n    decision: ask\n    reason: Approve the synthetic WP-07 ask probe.\n"
	if err := writeExclusive(filepath.Join(project, ".permitmark", "policy.yaml"), []byte(policy)); err != nil {
		return err
	}
	handler := func(arguments ...string) []hookRegistration {
		return []hookRegistration{{Matcher: "Bash", Hooks: []commandHandler{{Type: "command", Command: binary, Args: arguments, Timeout: 10}}}}
	}
	settings := map[string]any{"hooks": map[string][]hookRegistration{
		"PreToolUse":         handler("hook", "pre-tool-use"),
		"PostToolUse":        handler("hook", "post-tool-use"),
		"PostToolUseFailure": handler("hook", "post-tool-use-failure"),
	}}
	encoded, encodeSettingsErr := json.MarshalIndent(settings, "", "  ")
	if encodeSettingsErr != nil {
		return encodeSettingsErr
	}
	encoded = append(encoded, '\n')
	if err := writeExclusive(filepath.Join(project, ".claude", "settings.wp07.json"), encoded); err != nil {
		return err
	}
	document := fixtureDocument{SchemaVersion: 1, FixtureRoot: root, ProjectRoot: project, StateRoot: paths.StateRoot, ChainID: identity.ChainID}
	encoded, encodeFixtureErr := json.MarshalIndent(document, "", "  ")
	if encodeFixtureErr != nil {
		return encodeFixtureErr
	}
	encoded = append(encoded, '\n')
	return writeExclusive(filepath.Join(root, "fixture.json"), encoded)
}

func verify(root string) error {
	document, paths, manager, err := load(root)
	if err != nil {
		return err
	}
	adapter := nativeIdentityAdapter{manager: manager}
	store, err := evidence.OpenReadOnly(context.Background(), paths.EvidenceDB, adapter, time.Second)
	if err != nil {
		return err
	}
	defer func() { _ = store.Close() }()
	result, err := store.Verify(context.Background())
	if err != nil || result.ChainID != document.ChainID || !result.AnchorMatch {
		return errors.New("evidence verification failed")
	}
	_, err = fmt.Fprintf(os.Stdout, "VERIFIED sequence=%d chain_head=%s\n", result.FinalSequence, result.ChainHead)
	return err
}

func stop(root string) error {
	_, paths, _, err := load(root)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	status, err := execbroker.NewClient(paths.Socket).HealthStatus(ctx)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	if status.PID <= 1 {
		return errors.New("unsafe broker pid")
	}
	process, err := os.FindProcess(status.PID)
	if err != nil {
		return err
	}
	if err := process.Signal(os.Interrupt); err != nil {
		return err
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Lstat(paths.Socket); errors.Is(err, os.ErrNotExist) {
			return nil
		}
		time.Sleep(25 * time.Millisecond)
	}
	return errors.New("broker did not stop")
}

func cleanup(root string) error {
	document, paths, manager, err := load(root)
	if err != nil {
		return err
	}
	if err := manager.Delete(context.Background(), liveSecretName); err != nil {
		return err
	}
	if err := manager.DeleteIdentity(context.Background(), document.ChainID); err != nil {
		return err
	}
	if paths.StateRoot != document.StateRoot || paths.StateRoot != filepath.Join(os.Getenv("HOME"), "Library", "Application Support", "PermitMark") {
		return errors.New("cleanup state root mismatch")
	}
	return os.RemoveAll(paths.StateRoot)
}

func scan(root string, scanRoots []string) error {
	_, _, manager, err := load(root)
	if err != nil {
		return err
	}
	value, valueErr := manager.Get(context.Background(), liveSecretName)
	if valueErr != nil {
		return valueErr
	}
	defer secret.Zero(value)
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
	files := 0
	leaks := 0
	for _, scanRoot := range scanRoots {
		if !filepath.IsAbs(scanRoot) {
			return errors.New("scan root must be absolute")
		}
		if _, statErr := os.Lstat(scanRoot); statErr != nil {
			return statErr
		}
		resultErr := filepath.WalkDir(scanRoot, func(path string, entry os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if !entry.Type().IsRegular() {
				return nil
			}
			data, readErr := os.ReadFile(path)
			if readErr != nil {
				return readErr
			}
			files++
			for _, pattern := range patterns {
				if bytes.Contains(data, pattern) {
					leaks++
					break
				}
			}
			return nil
		})
		if resultErr != nil {
			return resultErr
		}
	}
	if leaks != 0 {
		return errors.New("managed value representation found in filesystem")
	}
	_, err = fmt.Fprintf(os.Stdout, "SCAN files=%d patterns=5 leaks=0\n", files)
	return err
}

func load(root string) (fixtureDocument, platform.Paths, *secret.Manager, error) {
	absolute, absoluteErr := filepath.Abs(root)
	if absoluteErr != nil || absolute != filepath.Clean(root) {
		return fixtureDocument{}, platform.Paths{}, nil, errors.New("invalid fixture root")
	}
	file, openErr := os.Open(filepath.Join(root, "fixture.json"))
	if openErr != nil {
		return fixtureDocument{}, platform.Paths{}, nil, openErr
	}
	defer func() { _ = file.Close() }()
	decoder := json.NewDecoder(io.LimitReader(file, 1<<20))
	decoder.DisallowUnknownFields()
	var document fixtureDocument
	if decodeErr := decoder.Decode(&document); decodeErr != nil || document.SchemaVersion != 1 || document.FixtureRoot != root || document.ChainID == "" {
		return fixtureDocument{}, platform.Paths{}, nil, errors.New("invalid fixture document")
	}
	var trailing any
	if decoder.Decode(&trailing) != io.EOF {
		return fixtureDocument{}, platform.Paths{}, nil, errors.New("trailing fixture data")
	}
	paths, pathsErr := platform.ProductionPaths()
	if pathsErr != nil || paths.StateRoot != document.StateRoot {
		return fixtureDocument{}, platform.Paths{}, nil, errors.New("production paths changed")
	}
	return document, paths, secret.NewNative(paths.Catalog), nil
}

func validateSetupPaths(root, project, binary string) (string, string, string, error) {
	values := []*string{&root, &project, &binary}
	for _, value := range values {
		absolute, err := filepath.Abs(*value)
		if err != nil || absolute != filepath.Clean(*value) {
			return "", "", "", errors.New("setup paths must be clean and absolute")
		}
		*value = absolute
	}
	if filepath.Dir(project) != root || !filepath.IsAbs(binary) {
		return "", "", "", errors.New("fixture path relationship invalid")
	}
	return root, project, binary, nil
}

func writeExclusive(path string, data []byte) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if _, err := file.Write(data); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return err
	}
	return file.Close()
}
