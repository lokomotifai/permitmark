package evidence

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/lokomotifai/permitmark/internal/core"
	_ "modernc.org/sqlite"
)

const testChainID = "01890f3a-7b00-7abc-8def-0123456789ab"

var nonFixtureSeed = bytes.Repeat([]byte{0x42}, ed25519.SeedSize)

type memoryAnchors struct {
	mu       sync.Mutex
	values   map[string]Anchor
	failPuts int
	puts     int
}

func newMemoryAnchors() *memoryAnchors {
	return &memoryAnchors{values: make(map[string]Anchor)}
}

func (anchors *memoryAnchors) Get(_ context.Context, chainID string) (Anchor, error) {
	anchors.mu.Lock()
	defer anchors.mu.Unlock()
	anchor, exists := anchors.values[chainID]
	if !exists {
		return Anchor{}, ErrAnchorNotFound
	}
	return anchor, nil
}

func (anchors *memoryAnchors) Put(_ context.Context, anchor Anchor) error {
	anchors.mu.Lock()
	defer anchors.mu.Unlock()
	if anchors.failPuts > 0 {
		anchors.failPuts--
		return errors.New("injected anchor outage")
	}
	anchors.values[anchor.ChainID] = anchor
	anchors.puts++
	return nil
}

func (anchors *memoryAnchors) set(anchor Anchor) {
	anchors.mu.Lock()
	defer anchors.mu.Unlock()
	anchors.values[anchor.ChainID] = anchor
}

func (anchors *memoryAnchors) remove(chainID string) {
	anchors.mu.Lock()
	defer anchors.mu.Unlock()
	delete(anchors.values, chainID)
}

type staticSeedProvider struct{ seed []byte }

func (provider staticSeedProvider) SigningSeed(context.Context, string) ([]byte, error) {
	return append([]byte(nil), provider.seed...), nil
}

type fixtureSigner struct{ private ed25519.PrivateKey }

func newFixtureSigner(seed []byte) fixtureSigner {
	return fixtureSigner{private: ed25519.NewKeyFromSeed(seed)}
}

func (signer fixtureSigner) PublicKey(context.Context, string) (ed25519.PublicKey, error) {
	public := signer.private.Public().(ed25519.PublicKey)
	return append(ed25519.PublicKey(nil), public...), nil
}

func (signer fixtureSigner) SignHash(_ context.Context, _ string, hash [32]byte) ([]byte, error) {
	return ed25519.Sign(signer.private, hash[:]), nil
}

func testConfig(anchors AnchorStore) Config {
	return Config{
		ChainID:     testChainID,
		Signer:      SeedSigner{Provider: staticSeedProvider{seed: nonFixtureSeed}},
		Anchors:     anchors,
		Random:      rand.Reader,
		BusyTimeout: 100 * time.Millisecond,
		MaxRetries:  4,
	}
}

func openTestStore(t *testing.T, anchors *memoryAnchors) (*Store, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "evidence.db")
	store, err := Open(context.Background(), path, testConfig(anchors))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	return store, path
}

func testInput(index int) EvidenceInput {
	agent, _ := core.ParseAgentID("claude-code")
	session, _ := core.ParseSessionID("session-fixture")
	task, _ := core.ParseTaskID(fmt.Sprintf("task-%03d", index))
	name, _ := core.ParseSecretName("EXAMPLE_API_KEY")
	return EvidenceInput{
		RequestKey: core.NewRequestKey(agent, session, task, name).String(),
		Agent:      agent.String(), Session: session.String(), Task: task.String(),
		PolicyDigest: strings.Repeat("a", 64), PolicyRule: "allow-example",
		SecretName: name.String(), Decision: core.DecisionAllow,
		Timestamp: time.Date(2023, 7, 22, 4, 26, 40, index, time.UTC),
	}
}

func requireClass(t *testing.T, err error, expected FailureClass) {
	t.Helper()
	class, _, ok := FailureOf(err)
	if !ok || class != expected {
		t.Fatalf("failure class = %q, want %q (err=%v)", class, expected, err)
	}
}

func TestSchemaPragmasPermissionsAndImmutability(t *testing.T) {
	anchors := newMemoryAnchors()
	store, path := openTestStore(t, anchors)
	var sqliteVersion string
	if err := store.db.QueryRow("SELECT sqlite_version()").Scan(&sqliteVersion); err != nil || sqliteVersion != EmbeddedSQLiteVersion {
		t.Fatalf("embedded SQLite = %q (%v), want %q", sqliteVersion, err, EmbeddedSQLiteVersion)
	}
	for pragma, expected := range map[string]string{"journal_mode": "wal", "synchronous": "2", "busy_timeout": "100"} {
		var got string
		if err := store.db.QueryRow("PRAGMA " + pragma).Scan(&got); err != nil || !strings.EqualFold(got, expected) {
			t.Fatalf("PRAGMA %s = %q (%v), want %q", pragma, got, err, expected)
		}
	}
	record, err := store.Append(context.Background(), testInput(1))
	if err != nil {
		t.Fatal(err)
	}
	if _, updateErr := store.db.Exec("UPDATE evidence_records SET agent = 'changed' WHERE sequence = 1"); updateErr == nil {
		t.Fatal("immutable update succeeded")
	}
	if _, deleteErr := store.db.Exec("DELETE FROM evidence_records WHERE sequence = 1"); deleteErr == nil {
		t.Fatal("immutable delete succeeded")
	}
	var tableCount int
	if queryErr := store.db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name LIKE '%ticket%'").Scan(&tableCount); queryErr != nil || tableCount != 0 {
		t.Fatalf("operational ticket table count = %d (%v)", tableCount, queryErr)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("database mode = %v (%v)", info.Mode().Perm(), err)
	}
	if record.Sequence != 1 {
		t.Fatalf("sequence = %d", record.Sequence)
	}
}

func TestIdempotentAppend(t *testing.T) {
	anchors := newMemoryAnchors()
	store, _ := openTestStore(t, anchors)
	first, err := store.Append(context.Background(), testInput(1))
	if err != nil {
		t.Fatal(err)
	}
	second, err := store.Append(context.Background(), testInput(1))
	if err != nil {
		t.Fatal(err)
	}
	if first != second {
		t.Fatal("idempotent append returned a different record")
	}
	result, err := store.Verify(context.Background())
	if err != nil || result.RecordsChecked != 1 || !result.AnchorMatch {
		t.Fatalf("verify = %+v, %v", result, err)
	}
}

func TestConcurrentAppend(t *testing.T) {
	anchors := newMemoryAnchors()
	directory := t.TempDir()
	path := filepath.Join(directory, "evidence.db")
	concurrentConfig := testConfig(anchors)
	concurrentConfig.BusyTimeout = time.Second
	concurrentConfig.MaxRetries = 10
	first, err := Open(context.Background(), path, concurrentConfig)
	if err != nil {
		t.Fatal(err)
	}
	stores := []*Store{first}
	for range 3 {
		store, openErr := Open(context.Background(), path, concurrentConfig)
		if openErr != nil {
			t.Fatal(openErr)
		}
		stores = append(stores, store)
	}
	defer func() {
		for _, store := range stores {
			_ = store.Close()
		}
	}()
	var wait sync.WaitGroup
	errorsSeen := make(chan error, 100)
	for index := 1; index <= 100; index++ {
		wait.Add(1)
		go func(index int) {
			defer wait.Done()
			_, appendErr := stores[index%len(stores)].Append(context.Background(), testInput(index))
			errorsSeen <- appendErr
		}(index)
	}
	wait.Wait()
	close(errorsSeen)
	for err := range errorsSeen {
		if err != nil {
			t.Fatalf("concurrent append: %v", err)
		}
	}
	result, err := first.Verify(context.Background())
	if err != nil || result.RecordsChecked != 100 || result.FinalSequence != 100 {
		t.Fatalf("verify = %+v, %v", result, err)
	}
}

func TestRecentIsBoundedNewestFirst(t *testing.T) {
	anchors := newMemoryAnchors()
	store, _ := openTestStore(t, anchors)
	for index := 1; index <= 5; index++ {
		if _, err := store.Append(context.Background(), testInput(index)); err != nil {
			t.Fatal(err)
		}
	}
	records, err := store.Recent(context.Background(), 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 3 || records[0].Sequence != 5 || records[1].Sequence != 4 || records[2].Sequence != 3 {
		t.Fatalf("recent order = %+v", records)
	}
	for _, limit := range []int{-1, 0, 101} {
		if _, err := store.Recent(context.Background(), limit); err == nil {
			t.Fatalf("limit %d accepted", limit)
		}
	}
}

func TestReadOnlyRecentDuringConcurrentWrites(t *testing.T) {
	anchors := newMemoryAnchors()
	writer, path := openTestStore(t, anchors)
	reader, err := OpenReadOnly(context.Background(), path, anchors, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = reader.Close() }()
	writeDone := make(chan error, 1)
	go func() {
		for index := 1; index <= 50; index++ {
			if _, appendErr := writer.Append(context.Background(), testInput(index)); appendErr != nil {
				writeDone <- appendErr
				return
			}
		}
		writeDone <- nil
	}()
	for index := 0; index < 100; index++ {
		records, recentErr := reader.Recent(context.Background(), 20)
		if recentErr != nil {
			t.Fatal(recentErr)
		}
		if len(records) > 20 {
			t.Fatalf("unbounded recent result: %d", len(records))
		}
		for recordIndex := 1; recordIndex < len(records); recordIndex++ {
			if records[recordIndex-1].Sequence <= records[recordIndex].Sequence {
				t.Fatalf("recent order changed: %+v", records)
			}
		}
	}
	if writeErr := <-writeDone; writeErr != nil {
		t.Fatal(writeErr)
	}
	verification, err := reader.Verify(context.Background())
	if err != nil || verification.FinalSequence != 50 || !verification.AnchorMatch {
		t.Fatalf("verification=%+v err=%v", verification, err)
	}
}

func TestAnchorRecovery(t *testing.T) {
	anchors := newMemoryAnchors()
	store, _ := openTestStore(t, anchors)
	anchors.mu.Lock()
	anchors.failPuts = 1
	anchors.mu.Unlock()
	_, err := store.Append(context.Background(), testInput(1))
	requireClass(t, err, FailureUnavailable)
	anchor, err := anchors.Get(context.Background(), testChainID)
	if err != nil || anchor.Sequence != 0 {
		t.Fatalf("anchor changed before recovery: %+v, %v", anchor, err)
	}
	if recoveryErr := store.Recover(context.Background()); recoveryErr != nil {
		t.Fatalf("recover signed extension: %v", recoveryErr)
	}
	result, err := store.Verify(context.Background())
	if err != nil || result.FinalSequence != 1 {
		t.Fatalf("verify recovered chain: %+v, %v", result, err)
	}
	puts := anchors.puts
	if err := store.Recover(context.Background()); err != nil || anchors.puts != puts {
		t.Fatalf("recovery was not idempotent: puts=%d -> %d, err=%v", puts, anchors.puts, err)
	}

	anchors.set(Anchor{ChainID: testChainID, Sequence: 2, Hash: strings.Repeat("b", 64)})
	requireClass(t, store.Recover(context.Background()), FailureAnchorAhead)
	anchors.set(Anchor{ChainID: testChainID, Sequence: 1, Hash: strings.Repeat("c", 64)})
	requireClass(t, store.Recover(context.Background()), FailureAnchorBranch)
	anchors.remove(testChainID)
	requireClass(t, store.Recover(context.Background()), FailureAnchorMissing)
}

func TestBusyTimeout(t *testing.T) {
	anchors := newMemoryAnchors()
	path := filepath.Join(t.TempDir(), "evidence.db")
	config := testConfig(anchors)
	config.BusyTimeout = 5 * time.Millisecond
	config.MaxRetries = 1
	store, err := Open(context.Background(), path, config)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	locker, err := sql.Open("sqlite", path+"?_busy_timeout=5")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = locker.Close() }()
	connection, err := locker.Conn(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = connection.Close() }()
	if _, beginErr := connection.ExecContext(context.Background(), "BEGIN IMMEDIATE"); beginErr != nil {
		t.Fatal(beginErr)
	}
	defer func() { _, _ = connection.ExecContext(context.Background(), "ROLLBACK") }()
	_, err = store.Append(context.Background(), testInput(1))
	requireClass(t, err, FailureBusy)
}

func TestReadOnlyPermissionAndCorruptionClassification(t *testing.T) {
	anchors := newMemoryAnchors()
	store, path := openTestStore(t, anchors)
	if _, err := store.Append(context.Background(), testInput(1)); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	readOnly, err := OpenReadOnly(context.Background(), path, anchors, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, err = readOnly.Append(context.Background(), testInput(2))
	requireClass(t, err, FailureReadOnly)
	_ = readOnly.Close()
	if chmodErr := os.Chmod(path, 0o644); chmodErr != nil {
		t.Fatal(chmodErr)
	}
	_, err = OpenReadOnly(context.Background(), path, anchors, 0)
	requireClass(t, err, FailurePermission)
	if chmodErr := os.Chmod(path, 0o600); chmodErr != nil {
		t.Fatal(chmodErr)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	copy(content[0:16], []byte("not-a-sqlite-db!"))
	if writeErr := os.WriteFile(path, content, 0o600); writeErr != nil {
		t.Fatal(writeErr)
	}
	corrupt, err := OpenReadOnly(context.Background(), path, anchors, 0)
	if err == nil {
		_, err = corrupt.Verify(context.Background())
		_ = corrupt.Close()
	}
	requireClass(t, err, FailureCorrupt)
}

func TestReadOnlyDatabaseClassification(t *testing.T) {
	if runtime.GOOS == "windows" {
		return
	}
	anchors := newMemoryAnchors()
	store, path := openTestStore(t, anchors)
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o400); err != nil {
		t.Fatal(err)
	}
	_, err := Open(context.Background(), path, testConfig(anchors))
	requireClass(t, err, FailureReadOnly)
}

func TestFullDatabaseClassification(t *testing.T) {
	anchors := newMemoryAnchors()
	store, _ := openTestStore(t, anchors)
	var pages int
	if err := store.db.QueryRow("PRAGMA page_count").Scan(&pages); err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.Exec(fmt.Sprintf("PRAGMA max_page_count=%d", pages)); err != nil {
		t.Fatal(err)
	}
	for index := 1; index < 5000; index++ {
		_, err := store.Append(context.Background(), testInput(index))
		if err == nil {
			continue
		}
		requireClass(t, err, FailureFull)
		return
	}
	t.Fatal("database did not reach SQLITE_FULL")
}

func TestINV007TamperDetection(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*testing.T, string)
	}{
		{"field-change", func(t *testing.T, path string) {
			mutate(t, path, "UPDATE evidence_records SET agent='attacker' WHERE sequence=2")
		}},
		{"signature-change", func(t *testing.T, path string) {
			mutate(t, path, "UPDATE evidence_records SET signature=(CASE substr(signature,1,1) WHEN 'A' THEN 'B' ELSE 'A' END)||substr(signature,2) WHERE sequence=2")
		}},
		{"public-key-change", func(t *testing.T, path string) {
			mutate(t, path, "UPDATE evidence_records SET public_key=(CASE substr(public_key,1,1) WHEN 'A' THEN 'B' ELSE 'A' END)||substr(public_key,2) WHERE sequence=2")
		}},
		{"middle-deletion", func(t *testing.T, path string) { mutate(t, path, "DELETE FROM evidence_records WHERE sequence=2") }},
		{"tail-deletion", func(t *testing.T, path string) { mutate(t, path, "DELETE FROM evidence_records WHERE sequence=3") }},
		{"reorder", func(t *testing.T, path string) {
			mutate(t, path, "UPDATE evidence_records SET sequence=99 WHERE sequence=1; UPDATE evidence_records SET sequence=1 WHERE sequence=2; UPDATE evidence_records SET sequence=2 WHERE sequence=99")
		}},
		{"duplicate", duplicateRecord},
		{"insertion", insertRecord},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			anchors := newMemoryAnchors()
			store, path := openTestStore(t, anchors)
			for index := 1; index <= 3; index++ {
				if _, err := store.Append(context.Background(), testInput(index)); err != nil {
					t.Fatal(err)
				}
			}
			if err := store.Close(); err != nil {
				t.Fatal(err)
			}
			test.mutate(t, path)
			readOnly, err := OpenReadOnly(context.Background(), path, anchors, 0)
			if err == nil {
				_, err = readOnly.Verify(context.Background())
				_ = readOnly.Close()
			}
			if err == nil {
				t.Fatal("tampered database verified")
			}
		})
	}
}

func mutate(t *testing.T, path, statement string) {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	commands := []string{
		"DROP TRIGGER evidence_records_no_update", "DROP TRIGGER evidence_records_no_delete",
		statement,
		"CREATE TRIGGER evidence_records_no_update BEFORE UPDATE ON evidence_records BEGIN SELECT RAISE(ABORT, 'immutable evidence record'); END",
		"CREATE TRIGGER evidence_records_no_delete BEFORE DELETE ON evidence_records BEGIN SELECT RAISE(ABORT, 'immutable evidence record'); END",
	}
	for _, command := range commands {
		if _, err := db.Exec(command); err != nil {
			t.Fatalf("tamper command: %v", err)
		}
	}
}

func duplicateRecord(t *testing.T, path string) {
	weakTableInsert(t, path, "INSERT INTO evidence_records SELECT * FROM evidence_records_original WHERE sequence=1")
}

func insertRecord(t *testing.T, path string) {
	weakTableInsert(t, path, `INSERT INTO evidence_records
SELECT schema_version, 4, record_id, request_key, agent, session, task,
policy_digest, policy_rule, secret_name, decision, timestamp, previous_hash,
record_hash, signature, public_key FROM evidence_records_original WHERE sequence=1`)
}

func weakTableInsert(t *testing.T, path, insert string) {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	commands := []string{
		"DROP TRIGGER evidence_records_no_update", "DROP TRIGGER evidence_records_no_delete",
		"ALTER TABLE evidence_records RENAME TO evidence_records_original",
		"CREATE TABLE evidence_records AS SELECT * FROM evidence_records_original",
		insert,
		"DROP TABLE evidence_records_original",
		"CREATE TRIGGER evidence_records_no_update BEFORE UPDATE ON evidence_records BEGIN SELECT RAISE(ABORT, 'immutable evidence record'); END",
		"CREATE TRIGGER evidence_records_no_delete BEFORE DELETE ON evidence_records BEGIN SELECT RAISE(ABORT, 'immutable evidence record'); END",
	}
	for _, command := range commands {
		if _, err := db.Exec(command); err != nil {
			t.Fatalf("duplicate command: %v", err)
		}
	}
}

func TestCanonicalEncodingAndEnvelopeStrictness(t *testing.T) {
	var encoded bytes.Buffer
	appendJSONString(&encoded, "\"\\\b\f\n\r\t\x00\x1f/é")
	if got, want := encoded.String(), `"\"\\\b\f\n\r\t\u0000\u001f/é"`; got != want {
		t.Fatalf("encoded string = %q, want %q", got, want)
	}
	records, _ := fixtureChain(t)
	document, err := json.Marshal(records[0])
	if err != nil {
		t.Fatal(err)
	}
	extra := bytes.Replace(document, []byte(`{"schema_version":1`), []byte(`{"unexpected":true,"schema_version":1`), 1)
	if _, err := VerifyEnvelopeJSON(extra); err == nil {
		t.Fatal("extra field accepted")
	}
	missing := bytes.Replace(document, []byte(`,"agent":"claude-code"`), nil, 1)
	if _, err := VerifyEnvelopeJSON(missing); err == nil {
		t.Fatal("missing field accepted")
	}
	duplicate := bytes.Replace(document, []byte(`{"schema_version":1`), []byte(`{"schema_version":1,"schema_version":1`), 1)
	if _, err := VerifyEnvelopeJSON(duplicate); err == nil {
		t.Fatal("duplicate field accepted")
	}
	record := records[0]
	record.Timestamp = "2023-07-22T04:26:40Z"
	if _, err := CanonicalV1(record); err == nil {
		t.Fatal("non-nanosecond timestamp accepted")
	}
	record = records[1]
	record.PreviousHash = strings.ToUpper(record.PreviousHash)
	if _, err := CanonicalV1(record); err == nil {
		t.Fatal("uppercase hash accepted")
	}
}

func TestRequestKeyIsPerSecret(t *testing.T) {
	agent, _ := core.ParseAgentID("agent")
	session, _ := core.ParseSessionID("session")
	task, _ := core.ParseTaskID("task")
	first, _ := core.ParseSecretName("FIRST_NAME")
	second, _ := core.ParseSecretName("SECOND_NAME")
	if core.NewRequestKey(agent, session, task, first) == core.NewRequestKey(agent, session, task, second) {
		t.Fatal("distinct secret names produced the same request key")
	}
}

func TestVerifyDoesNotRecoverLaggingAnchor(t *testing.T) {
	anchors := newMemoryAnchors()
	store, _ := openTestStore(t, anchors)
	anchors.mu.Lock()
	anchors.failPuts = 1
	anchors.mu.Unlock()
	if _, err := store.Append(context.Background(), testInput(1)); err == nil {
		t.Fatal("injected crash window did not fail")
	}
	puts := anchors.puts
	_, err := store.Verify(context.Background())
	requireClass(t, err, FailureAnchorMismatch)
	if anchors.puts != puts {
		t.Fatal("read-only verification mutated the anchor")
	}
}

func TestWALCopyErrorDetected(t *testing.T) {
	anchors := newMemoryAnchors()
	store, path := openTestStore(t, anchors)
	if _, err := store.Append(context.Background(), testInput(1)); err != nil {
		t.Fatal(err)
	}
	mainBytes, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	copyPath := filepath.Join(t.TempDir(), "copied-without-wal.db")
	if writeErr := os.WriteFile(copyPath, mainBytes, 0o600); writeErr != nil {
		t.Fatal(writeErr)
	}
	copied, err := OpenReadOnly(context.Background(), copyPath, anchors, 0)
	if err == nil {
		_, err = copied.Verify(context.Background())
		_ = copied.Close()
	}
	if err == nil {
		t.Fatal("main-file-only WAL copy verified")
	}
}

func TestSeedSignerRejectsPublicFixtureSeed(t *testing.T) {
	fixtureSeed := make([]byte, ed25519.SeedSize)
	for index := range fixtureSeed {
		fixtureSeed[index] = byte(index)
	}
	signer := SeedSigner{Provider: staticSeedProvider{seed: fixtureSeed}}
	if _, err := signer.PublicKey(context.Background(), testChainID); err == nil {
		t.Fatal("production-shaped signer accepted public fixture seed")
	}
}

func fixtureChain(t *testing.T) ([]EvidenceRecord, [][]byte) {
	t.Helper()
	seed := make([]byte, ed25519.SeedSize)
	for index := range seed {
		seed[index] = byte(index)
	}
	signer := newFixtureSigner(seed)
	publicKey, _ := signer.PublicKey(context.Background(), testChainID)
	ids := []string{"01890f3a-7b00-7abc-8def-0123456789ab", "01890f3a-7b01-7bcd-9abc-1234567890ab"}
	previousHash := GenesisHash
	var records []EvidenceRecord
	var canonicalDocuments [][]byte
	for index := 1; index <= 2; index++ {
		input := testInput(index)
		record := EvidenceRecord{
			SchemaVersion: 1, Sequence: uint64(index), RecordID: ids[index-1], RequestKey: input.RequestKey,
			Agent: input.Agent, Session: input.Session, Task: input.Task,
			PolicyDigest: input.PolicyDigest, PolicyRule: input.PolicyRule, SecretName: input.SecretName,
			Decision: input.Decision, Timestamp: input.Timestamp.UTC().Format(timestampLayout), PreviousHash: previousHash,
			PublicKey: base64.RawURLEncoding.EncodeToString(publicKey),
		}
		canonical, err := CanonicalV1(record)
		if err != nil {
			t.Fatal(err)
		}
		hash := sha256.Sum256(canonical)
		record.RecordHash = hex.EncodeToString(hash[:])
		signature, _ := signer.SignHash(context.Background(), testChainID, hash)
		record.Signature = base64.RawURLEncoding.EncodeToString(signature)
		previousHash = record.RecordHash
		records = append(records, record)
		canonicalDocuments = append(canonicalDocuments, canonical)
	}
	return records, canonicalDocuments
}

func TestCanonicalV1Golden(t *testing.T) {
	records, canonicalDocuments := fixtureChain(t)
	root := filepath.Join("..", "..", "contracts", "evidence", "v1")
	for index := range records {
		canonical, err := os.ReadFile(filepath.Join(root, fmt.Sprintf("canonical-%d.json", index+1)))
		if err != nil {
			t.Fatal(err)
		}
		canonical = bytes.TrimSuffix(canonical, []byte{'\n'})
		if !bytes.Equal(canonical, canonicalDocuments[index]) {
			t.Fatalf("canonical-%d mismatch", index+1)
		}
		envelope, err := os.ReadFile(filepath.Join(root, fmt.Sprintf("envelope-%d.json", index+1)))
		if err != nil {
			t.Fatal(err)
		}
		parsed, err := VerifyEnvelopeJSON(envelope)
		if err != nil || parsed != records[index] {
			t.Fatalf("envelope-%d mismatch: %v", index+1, err)
		}
	}
	chain, err := os.ReadFile(filepath.Join(root, "chain.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	lines := bytes.Split(bytes.TrimSpace(chain), []byte{'\n'})
	if len(lines) != len(records) {
		t.Fatalf("chain lines = %d", len(lines))
	}
	for index, line := range lines {
		parsed, err := VerifyEnvelopeJSON(line)
		if err != nil || parsed != records[index] {
			t.Fatalf("chain record %d: %v", index+1, err)
		}
	}
}

func FuzzVerifyEnvelope(f *testing.F) {
	document, err := os.ReadFile(filepath.Join("..", "..", "contracts", "evidence", "v1", "envelope-1.json"))
	if err != nil {
		f.Fatalf("read fuzz seed: %v", err)
	}
	f.Add(bytes.TrimSpace(document))
	f.Add([]byte(`{"schema_version":1}`))
	f.Fuzz(func(t *testing.T, input []byte) {
		_, _ = VerifyEnvelopeJSON(input)
	})
}

func TestAppendCommitPrecedesAnchor(t *testing.T) {
	anchors := newMemoryAnchors()
	store, _ := openTestStore(t, anchors)
	var observed atomic.Bool
	checking := &checkingAnchors{memoryAnchors: anchors, store: store, observed: &observed}
	store.anchors = checking
	if _, err := store.Append(context.Background(), testInput(1)); err != nil {
		t.Fatal(err)
	}
	if !observed.Load() {
		t.Fatal("anchor update did not observe committed database row")
	}
}

type checkingAnchors struct {
	*memoryAnchors
	store    *Store
	observed *atomic.Bool
}

func (anchors *checkingAnchors) Put(ctx context.Context, anchor Anchor) error {
	if anchor.Sequence > 0 {
		var count int
		if err := anchors.store.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM evidence_records WHERE sequence=? AND record_hash=?", anchor.Sequence, anchor.Hash).Scan(&count); err == nil && count == 1 {
			anchors.observed.Store(true)
		}
	}
	return anchors.memoryAnchors.Put(ctx, anchor)
}
