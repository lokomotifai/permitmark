//go:build permitmark_native_keychain && (darwin || linux || windows)

package platform_test

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/lokomotifai/permitmark/internal/platform"
	"github.com/lokomotifai/permitmark/internal/secret"
)

func TestNativeKeychainRoundTrip(t *testing.T) {
	seed := os.Getenv("PERMITMARK_NATIVE_TEST_SEED")
	if seed == "" || strings.ContainsAny(seed, "\r\n\x00") {
		t.Fatal("PERMITMARK_NATIVE_TEST_SEED must be a nonempty safe synthetic namespace")
	}
	repositoryRoot, err := locateRepository()
	if err != nil {
		t.Fatal(err)
	}
	command := exec.Command(filepath.Join(repositoryRoot, "scripts", "generate-synthetic-fixture.sh"), seed)
	value, err := command.Output()
	if err != nil {
		t.Fatal("synthetic fixture generator failed")
	}
	value = secret.NormalizeValue(value)
	defer secret.Zero(value)
	if err := secret.ValidateValue(value); err != nil {
		t.Fatal(err)
	}
	fixtureDigest := sha256.Sum256(value)
	var namespace [8]byte
	if _, err := rand.Read(namespace[:]); err != nil {
		t.Fatal("random test namespace unavailable")
	}
	name := "WP03_NATIVE_" + strings.ToUpper(hex.EncodeToString(namespace[:]))
	stateRoot := t.TempDir()
	if err := os.Chmod(stateRoot, 0o700); err != nil && runtime.GOOS != "windows" {
		t.Fatal(err)
	}
	manager := secret.NewNative(filepath.Join(stateRoot, "catalog.json"))
	ctx := context.Background()
	stored := false
	t.Cleanup(func() {
		if !stored {
			return
		}
		if err := manager.Delete(context.Background(), name); err != nil {
			t.Errorf("native cleanup failed: %v", err)
			return
		}
		got, err := manager.Get(context.Background(), name)
		secret.Zero(got)
		if !errors.Is(err, secret.ErrNotFound) {
			t.Errorf("native cleanup absence check = %v", err)
		}
	})
	if err := manager.Set(ctx, name, value); err != nil {
		t.Fatalf("native set failed: %v", err)
	}
	stored = true
	got, err := manager.Get(ctx, name)
	if err != nil {
		t.Fatalf("native get failed: %v", err)
	}
	if !bytes.Equal(got, value) {
		secret.Zero(got)
		t.Fatal("native value mismatch")
	}
	secret.Zero(got)
	if err := scanProcessAndState(value, stateRoot); err != nil {
		t.Fatal(err)
	}
	if err := manager.Delete(ctx, name); err != nil {
		t.Fatalf("native delete failed: %v", err)
	}
	stored = false
	got, err = manager.Get(ctx, name)
	secret.Zero(got)
	if !errors.Is(err, secret.ErrNotFound) {
		t.Fatalf("native get after cleanup = %v", err)
	}

	identity, err := manager.NewIdentity(ctx)
	if err != nil {
		t.Fatalf("native identity creation failed: %v", err)
	}
	identityStored := true
	t.Cleanup(func() {
		if identityStored {
			if err := manager.DeleteIdentity(context.Background(), identity.ChainID); err != nil {
				t.Errorf("native identity cleanup failed: %v", err)
			}
		}
	})
	hash := sha256.Sum256([]byte("permitmark synthetic native identity check"))
	signature, err := manager.SignHash(ctx, identity.ChainID, hash[:])
	if err != nil || !ed25519.Verify(identity.PublicKey, hash[:], signature) {
		t.Fatalf("native identity signature invalid: %v", err)
	}
	anchor, err := manager.ReadAnchor(ctx, identity.ChainID)
	if err != nil || anchor.Sequence != 0 || anchor.ChainID != identity.ChainID {
		t.Fatalf("native genesis anchor invalid: sequence=%d error=%v", anchor.Sequence, err)
	}
	if err := manager.DeleteIdentity(ctx, identity.ChainID); err != nil {
		t.Fatalf("native identity delete failed: %v", err)
	}
	identityStored = false
	publicKey, publicErr := manager.PublicKey(ctx, identity.ChainID)
	secret.Zero(publicKey)
	if !errors.Is(publicErr, secret.ErrNotFound) {
		t.Fatalf("native seed present after cleanup: %v", publicErr)
	}
	if _, anchorErr := manager.ReadAnchor(ctx, identity.ChainID); !errors.Is(anchorErr, secret.ErrNotFound) {
		t.Fatalf("native anchor present after cleanup: %v", anchorErr)
	}
	if runtime.GOOS != "windows" {
		if err := platform.VerifyPrivateDirectory(stateRoot); err != nil {
			t.Fatal(err)
		}
		if err := platform.VerifyPrivateFile(filepath.Join(stateRoot, "catalog.json")); err != nil {
			t.Fatal(err)
		}
	}
	t.Logf("backend=%s-native fixture_sha256=%x cleanup=confirmed locked_probe=not-safely-controlled", runtime.GOOS, fixtureDigest)
}

func locateRepository() (string, error) {
	workingDirectory, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for directory := workingDirectory; ; directory = filepath.Dir(directory) {
		candidate := filepath.Join(directory, "scripts", "generate-synthetic-fixture.sh")
		if info, err := os.Stat(candidate); err == nil && info.Mode().IsRegular() {
			return directory, nil
		}
		parent := filepath.Dir(directory)
		if parent == directory {
			return "", errors.New("repository root unavailable")
		}
	}
}

func scanProcessAndState(value []byte, stateRoot string) error {
	patterns := [][]byte{
		value,
		[]byte(base64.StdEncoding.EncodeToString(value)),
		[]byte(base64.RawStdEncoding.EncodeToString(value)),
		[]byte(base64.URLEncoding.EncodeToString(value)),
		[]byte(base64.RawURLEncoding.EncodeToString(value)),
	}
	for _, argument := range os.Args {
		for _, pattern := range patterns {
			if bytes.Contains([]byte(argument), pattern) {
				return errors.New("synthetic value found in process arguments")
			}
		}
	}
	return filepath.WalkDir(stateRoot, func(path string, entry os.DirEntry, walkErr error) error {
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
		for _, pattern := range patterns {
			if bytes.Contains(data, pattern) {
				return errors.New("synthetic value found in PermitMark state")
			}
		}
		return nil
	})
}
