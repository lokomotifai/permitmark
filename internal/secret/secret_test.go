package secret

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

type fakeStore struct {
	values    map[string][]byte
	setErr    error
	getErr    error
	deleteErr error
	gets      []string
	sets      []string
	deletes   []string
}

func newFakeStore() *fakeStore { return &fakeStore{values: make(map[string][]byte)} }

func (store *fakeStore) Set(_ context.Context, service, account string, value []byte) error {
	store.sets = append(store.sets, service+"\x00"+account)
	if store.setErr != nil {
		return store.setErr
	}
	store.values[account] = slices.Clone(value)
	return nil
}

func (store *fakeStore) Get(_ context.Context, service, account string) ([]byte, error) {
	store.gets = append(store.gets, service+"\x00"+account)
	if store.getErr != nil {
		return nil, store.getErr
	}
	value, ok := store.values[account]
	if !ok {
		return nil, newError(CodeNotFound, "get", "")
	}
	return slices.Clone(value), nil
}

func (store *fakeStore) Delete(_ context.Context, service, account string) error {
	store.deletes = append(store.deletes, service+"\x00"+account)
	if store.deleteErr != nil {
		return store.deleteErr
	}
	delete(store.values, account)
	return nil
}

func syntheticValue(seed string) []byte {
	digest := sha256.Sum256([]byte("permitmark-fixture-v1:" + seed))
	return []byte("PERMITMARK_SYNTHETIC_ONLY_V1_" + strings.ToLower(base64.RawURLEncoding.EncodeToString(digest[:])))
}

func TestValueValidation(t *testing.T) {
	t.Parallel()
	valid := syntheticValue("value-validation")
	if err := ValidateValue(valid); err != nil {
		t.Fatal(err)
	}
	for _, value := range [][]byte{
		nil,
		[]byte("short"),
		bytes.Repeat([]byte{'x'}, MaxValueBytes+1),
		append([]byte("long-enough"), 0),
		{0xff, 0xfe, 0xfd, 0xfc, 0xfb, 0xfa, 0xf9, 0xf8},
	} {
		if err := ValidateValue(value); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("ValidateValue(length=%d) = %v", len(value), err)
		}
	}
}

func TestNormalizeOneLineEnding(t *testing.T) {
	t.Parallel()
	tests := []struct {
		input string
		want  string
	}{
		{"abcdefgh\n", "abcdefgh"},
		{"abcdefgh\r\n", "abcdefgh"},
		{"abcdefgh\n\n", "abcdefgh\n"},
		{"abcdefgh\r\n\r\n", "abcdefgh\r\n"},
		{"abcdefgh\r", "abcdefgh\r"},
		{"abcdefgh", "abcdefgh"},
	}
	for _, test := range tests {
		buffer := []byte(test.input)
		got := NormalizeValue(buffer)
		if string(got) != test.want {
			t.Errorf("NormalizeValue(%q) = %q", test.input, got)
		}
		for _, removed := range buffer[len(got):] {
			if removed != 0 {
				t.Errorf("removed byte was not zeroed for %q", test.input)
			}
		}
	}
}

func TestReadValueHardCapAndZero(t *testing.T) {
	t.Parallel()
	input := append(bytes.Repeat([]byte{'x'}, MaxValueBytes), '\r', '\n')
	value, err := ReadValue(bytes.NewReader(input))
	if err != nil || len(value) != MaxValueBytes {
		t.Fatalf("maximum input: length=%d error=%v", len(value), err)
	}
	Zero(value)
	if !bytes.Equal(value, make([]byte, len(value))) {
		t.Fatal("Zero left nonzero bytes")
	}
	if _, err := ReadValue(bytes.NewReader(bytes.Repeat([]byte{'x'}, MaxInputBytes+1))); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("oversized read = %v", err)
	}
}

func TestReadInputPipeNormalizesAndOwnsBuffer(t *testing.T) {
	t.Parallel()
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	value := syntheticValue("pipe-input")
	go func() {
		_, _ = writer.Write(append(slices.Clone(value), '\r', '\n'))
		_ = writer.Close()
	}()
	got, err := ReadInput(reader)
	_ = reader.Close()
	if err != nil || !bytes.Equal(got, value) {
		Zero(got)
		t.Fatalf("ReadInput = length %d, %v", len(got), err)
	}
	Zero(got)
}

func TestCatalogContainsNamesOnly(t *testing.T) {
	t.Parallel()
	directory := t.TempDir()
	if err := os.Chmod(directory, 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(directory, "catalog.json")
	backend := newFakeStore()
	clock := func() time.Time { return time.Date(2026, 8, 12, 12, 34, 56, 0, time.UTC) }
	manager := newManager(backend, NewCatalog(path), clock)
	value := syntheticValue("catalog")
	if err := manager.Set(context.Background(), "EXAMPLE_API_KEY", value); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range [][]byte{
		value,
		[]byte(base64.StdEncoding.EncodeToString(value)),
		[]byte(base64.RawStdEncoding.EncodeToString(value)),
		[]byte(base64.URLEncoding.EncodeToString(value)),
		[]byte(base64.RawURLEncoding.EncodeToString(value)),
	} {
		if bytes.Contains(data, forbidden) {
			t.Fatal("catalog contains managed-value bytes")
		}
	}
	entries, err := manager.Names()
	if err != nil || len(entries) != 1 || entries[0].Name != "EXAMPLE_API_KEY" {
		t.Fatalf("entries = %#v, %v", entries, err)
	}
	info, _ := os.Stat(path)
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("catalog mode = %o", info.Mode().Perm())
	}
}

func TestLockedFailsClosed(t *testing.T) {
	t.Parallel()
	backend := newFakeStore()
	backend.setErr = newError(CodeLocked, "set", "")
	catalog := newCatalog("catalog", &memoryCatalogFiles{})
	manager := newManager(backend, catalog, time.Now)
	value := syntheticValue("locked")
	defer Zero(value)
	err := manager.Set(context.Background(), "EXAMPLE_API_KEY", value)
	if !errors.Is(err, ErrLocked) {
		t.Fatalf("Set = %v", err)
	}
	entries, listErr := catalog.List()
	if listErr != nil || len(entries) != 0 {
		t.Fatalf("catalog changed after failed native write: %#v, %v", entries, listErr)
	}
	backend.setErr = nil
	if err := manager.Set(context.Background(), "EXAMPLE_API_KEY", value); err != nil {
		t.Fatalf("Set after unlock = %v", err)
	}
	entries, listErr = catalog.List()
	if listErr != nil || len(entries) != 1 || entries[0].Name != "EXAMPLE_API_KEY" {
		t.Fatalf("catalog after recovery = %#v, %v", entries, listErr)
	}
	stored, getErr := manager.Get(context.Background(), "EXAMPLE_API_KEY")
	defer Zero(stored)
	if getErr != nil || !bytes.Equal(stored, value) {
		t.Fatalf("Get after unlock = length %d, %v", len(stored), getErr)
	}
}

func TestNoFallback(t *testing.T) {
	t.Parallel()
	backend := newFakeStore()
	backend.getErr = newError(CodeUnavailable, "get", "")
	manager := newManager(backend, newCatalog("catalog", &memoryCatalogFiles{}), time.Now)
	value, err := manager.Get(context.Background(), "EXAMPLE_API_KEY")
	if value != nil || !errors.Is(err, ErrUnavailable) || len(backend.gets) != 1 {
		t.Fatalf("Get = %v, %v, calls=%d", value, err, len(backend.gets))
	}
}

func TestCatalogFailureRequiresNameOnlyReconcile(t *testing.T) {
	t.Parallel()
	backend := newFakeStore()
	files := &memoryCatalogFiles{replaceErr: io.ErrClosedPipe}
	manager := newManager(backend, newCatalog("catalog", files), func() time.Time {
		return time.Date(2026, 8, 12, 1, 2, 3, 0, time.UTC)
	})
	value := syntheticValue("reconcile")
	err := manager.Set(context.Background(), "EXAMPLE_API_KEY", value)
	var recovery *ReconcileError
	if !errors.As(err, &recovery) || recovery.Name != "EXAMPLE_API_KEY" {
		t.Fatalf("Set = %#v", err)
	}
	files.replaceErr = nil
	if err := manager.ReconcileName(context.Background(), "EXAMPLE_API_KEY"); err != nil {
		t.Fatal(err)
	}
	want := Service + "\x00secret/EXAMPLE_API_KEY"
	if !slices.Equal(backend.gets, []string{want}) {
		t.Fatalf("queried accounts = %#v", backend.gets)
	}
	if bytes.Contains(files.data, value) {
		t.Fatal("reconciled catalog contains value")
	}
}

func TestIdentitySeedPublicKeyChainIDAndAnchor(t *testing.T) {
	t.Parallel()
	backend := newFakeStore()
	manager := newManager(backend, newCatalog("catalog", &memoryCatalogFiles{}), func() time.Time {
		return time.Date(2026, 8, 12, 1, 2, 3, 0, time.UTC)
	})
	random := bytes.NewReader(bytes.Repeat([]byte{0x5a}, 42))
	timestamp := time.Date(2026, 8, 12, 1, 2, 3, 456_000_000, time.UTC)
	identity, err := manager.CreateIdentity(context.Background(), random, timestamp)
	if err != nil {
		t.Fatal(err)
	}
	milliseconds, err := UUIDv7UnixMilli(identity.ChainID)
	if err != nil || milliseconds != timestamp.UnixMilli() {
		t.Fatalf("chain timestamp = %d, %v", milliseconds, err)
	}
	storedSeed := backend.values[signingAccount(identity.ChainID)]
	if len(storedSeed) != ed25519.SeedSize {
		t.Fatalf("stored seed length = %d", len(storedSeed))
	}
	wantPublic := ed25519.NewKeyFromSeed(storedSeed).Public().(ed25519.PublicKey)
	if !bytes.Equal(identity.PublicKey, wantPublic) {
		t.Fatal("public key mismatch")
	}
	hash := sha256.Sum256([]byte("public synthetic evidence input"))
	signature, err := manager.SignHash(context.Background(), identity.ChainID, hash[:])
	if err != nil || !ed25519.Verify(identity.PublicKey, hash[:], signature) {
		t.Fatalf("signature invalid: %v", err)
	}
	anchor, err := manager.ReadAnchor(context.Background(), identity.ChainID)
	if err != nil || anchor.Sequence != 0 || anchor.Hash != strings.Repeat("0", 64) {
		t.Fatalf("anchor = %#v, %v", anchor, err)
	}
	next := Anchor{ChainID: identity.ChainID, Sequence: 1, Hash: strings.Repeat("a", 64)}
	if writeErr := manager.WriteAnchor(context.Background(), next); writeErr != nil {
		t.Fatal(writeErr)
	}
	got, err := manager.ReadAnchor(context.Background(), identity.ChainID)
	if err != nil || got != next {
		t.Fatalf("anchor = %#v, %v", got, err)
	}
	if err := manager.DeleteIdentity(context.Background(), identity.ChainID); err != nil {
		t.Fatal(err)
	}
	if _, seedExists := backend.values[signingAccount(identity.ChainID)]; seedExists {
		t.Fatal("signing seed survived identity deletion")
	}
	if _, anchorExists := backend.values[anchorAccount(identity.ChainID)]; anchorExists {
		t.Fatal("anchor survived identity deletion")
	}
}

func TestCorruptSeedAndAnchorFailTyped(t *testing.T) {
	t.Parallel()
	backend := newFakeStore()
	manager := newManager(backend, newCatalog("catalog", &memoryCatalogFiles{}), time.Now)
	chainID, err := NewChainID(time.Date(2026, 8, 12, 0, 0, 0, 0, time.UTC), bytes.NewReader(bytes.Repeat([]byte{1}, 10)))
	if err != nil {
		t.Fatal(err)
	}
	backend.values[signingAccount(chainID)] = []byte("wrong length")
	if _, err := manager.PublicKey(context.Background(), chainID); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("PublicKey = %v", err)
	}
	backend.values[anchorAccount(chainID)] = []byte(`{"schema_version":1,"chain_id":"wrong","sequence":0,"hash":"00"}`)
	if _, err := manager.ReadAnchor(context.Background(), chainID); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("ReadAnchor = %v", err)
	}
}

func TestNativeErrorsDiscardBackendPayload(t *testing.T) {
	t.Parallel()
	payload := string(syntheticValue("backend-error"))
	err := classifyNative("get", errors.New(payload))
	if strings.Contains(err.Error(), payload) || !errors.Is(err, ErrUnavailable) {
		t.Fatalf("classified error = %q", err)
	}
}

type memoryCatalogFiles struct {
	data       []byte
	replaceErr error
}

func (files *memoryCatalogFiles) Read(string) ([]byte, error) {
	if files.data == nil {
		return nil, os.ErrNotExist
	}
	return slices.Clone(files.data), nil
}

func (files *memoryCatalogFiles) Replace(_ string, data []byte) error {
	if files.replaceErr != nil {
		return files.replaceErr
	}
	files.data = slices.Clone(data)
	return nil
}
