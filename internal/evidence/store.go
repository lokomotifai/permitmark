package evidence

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/lokomotifai/permitmark/internal/core"
	_ "modernc.org/sqlite"
)

const (
	defaultBusyTimeout = 250 * time.Millisecond
	defaultMaxRetries  = 8
)

type Config struct {
	ChainID     string
	Signer      Signer
	Anchors     AnchorStore
	Random      io.Reader
	BusyTimeout time.Duration
	MaxRetries  int
}

type Store struct {
	db          *sql.DB
	path        string
	chainID     string
	publicKey   ed25519.PublicKey
	signer      Signer
	anchors     AnchorStore
	random      io.Reader
	busyTimeout time.Duration
	maxRetries  int
	readOnly    bool
	appendMu    sync.Mutex
}

// Open creates or opens a writable evidence database, applies migrations, and
// deterministically recovers a valid signed extension before returning.
func Open(ctx context.Context, path string, config Config) (*Store, error) {
	if config.Signer == nil || config.Anchors == nil {
		return nil, newFailure(FailureUnavailable, 0)
	}
	if err := prepareWritablePath(path); err != nil {
		return nil, err
	}
	config = withDefaults(config)
	db, err := sql.Open("sqlite", writableDSN(path, config.BusyTimeout))
	if err != nil {
		return nil, classifyDatabaseError(err, 0)
	}
	db.SetMaxOpenConns(8)
	db.SetMaxIdleConns(8)
	store := &Store{db: db, path: path, signer: config.Signer, anchors: config.Anchors, random: config.Random, busyTimeout: config.BusyTimeout, maxRetries: config.MaxRetries}
	if err := store.initialize(ctx, config.ChainID); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := secureStateFilePermissions(path); err != nil {
		_ = db.Close()
		return nil, newFailure(FailurePermission, 0)
	}
	if err := verifyStateFilePermissions(path); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := store.recoverLocked(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return store, nil
}

func secureStateFilePermissions(path string) error {
	for _, candidate := range []string{path, path + "-wal", path + "-shm"} {
		if err := os.Chmod(candidate, 0o600); err != nil && !errors.Is(err, os.ErrNotExist) {
			return newFailure(FailurePermission, 0)
		}
	}
	return nil
}

// OpenReadOnly opens an existing chain without running migrations, writing an
// anchor, or changing any database state.
func OpenReadOnly(ctx context.Context, path string, anchors AnchorStore, busyTimeout time.Duration) (*Store, error) {
	if anchors == nil {
		return nil, newFailure(FailureUnavailable, 0)
	}
	if err := verifyStateFilePermissions(path); err != nil {
		return nil, err
	}
	if busyTimeout <= 0 {
		busyTimeout = defaultBusyTimeout
	}
	db, err := sql.Open("sqlite", readOnlyDSN(path, busyTimeout))
	if err != nil {
		return nil, classifyDatabaseError(err, 0)
	}
	db.SetMaxOpenConns(1)
	store := &Store{db: db, path: path, anchors: anchors, busyTimeout: busyTimeout, readOnly: true}
	if err := store.loadMetadata(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return store, nil
}

func (store *Store) Close() error {
	if store == nil || store.db == nil {
		return nil
	}
	if err := store.db.Close(); err != nil {
		return classifyDatabaseError(err, 0)
	}
	return nil
}

func withDefaults(config Config) Config {
	if config.Random == nil {
		config.Random = rand.Reader
	}
	if config.BusyTimeout <= 0 {
		config.BusyTimeout = defaultBusyTimeout
	}
	if config.MaxRetries <= 0 {
		config.MaxRetries = defaultMaxRetries
	}
	return config
}

func writableDSN(path string, timeout time.Duration) string {
	values := url.Values{}
	values.Set("_busy_timeout", uintString(uint64(timeout.Milliseconds())))
	values.Set("_foreign_keys", "on")
	values.Set("_journal_mode", "wal")
	values.Set("_synchronous", "FULL")
	return "file:" + filepath.ToSlash(path) + "?" + values.Encode()
}

func readOnlyDSN(path string, timeout time.Duration) string {
	values := url.Values{}
	values.Set("mode", "ro")
	values.Set("immutable", "0")
	values.Set("_busy_timeout", uintString(uint64(timeout.Milliseconds())))
	values.Set("_foreign_keys", "on")
	values.Set("_query_only", "1")
	return "file:" + filepath.ToSlash(path) + "?" + values.Encode()
}

func prepareWritablePath(path string) error {
	if path == "" || !filepath.IsAbs(path) {
		return newFailure(FailurePermission, 0)
	}
	directory := filepath.Dir(path)
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return newFailure(FailureUnavailable, 0)
	}
	directoryInfo, err := os.Lstat(directory)
	if err != nil || !directoryInfo.Mode().IsDir() || directoryInfo.Mode()&os.ModeSymlink != 0 {
		return newFailure(FailurePermission, 0)
	}
	if err := os.Chmod(directory, 0o700); err != nil {
		return newFailure(FailurePermission, 0)
	}
	if info, err := os.Lstat(path); err == nil {
		if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
			return newFailure(FailurePermission, 0)
		}
		if runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
			return newFailure(FailurePermission, 0)
		}
		if runtime.GOOS != "windows" && info.Mode().Perm()&0o200 == 0 {
			return newFailure(FailureReadOnly, 0)
		}
	} else if errors.Is(err, os.ErrNotExist) {
		file, createErr := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0o600)
		if createErr != nil {
			return newFailure(FailureUnavailable, 0)
		}
		if closeErr := file.Close(); closeErr != nil {
			return newFailure(FailureUnavailable, 0)
		}
	} else {
		return newFailure(FailureUnavailable, 0)
	}
	return nil
}

func verifyStateFilePermissions(path string) error {
	if err := verifyStateDirectoryPermissions(filepath.Dir(path)); err != nil {
		return err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return newFailure(FailureUnavailable, 0)
	}
	if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
		return newFailure(FailurePermission, 0)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
		return newFailure(FailurePermission, 0)
	}
	for _, suffix := range []string{"-wal", "-shm"} {
		companion, companionErr := os.Lstat(path + suffix)
		if errors.Is(companionErr, os.ErrNotExist) {
			continue
		}
		if companionErr != nil || !companion.Mode().IsRegular() || companion.Mode()&os.ModeSymlink != 0 {
			return newFailure(FailurePermission, 0)
		}
		if runtime.GOOS != "windows" && companion.Mode().Perm()&0o077 != 0 {
			return newFailure(FailurePermission, 0)
		}
	}
	return nil
}

func verifyStateDirectoryPermissions(path string) error {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return newFailure(FailurePermission, 0)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
		return newFailure(FailurePermission, 0)
	}
	return nil
}

func (store *Store) initialize(ctx context.Context, configuredChainID string) error {
	if err := store.db.PingContext(ctx); err != nil {
		return classifyDatabaseError(err, 0)
	}
	if err := secureStateFilePermissions(store.path); err != nil {
		return err
	}
	var journalMode string
	var synchronous int
	var busyTimeout int
	if err := store.db.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&journalMode); err != nil {
		return classifyDatabaseError(err, 0)
	}
	if err := store.db.QueryRowContext(ctx, "PRAGMA synchronous").Scan(&synchronous); err != nil {
		return classifyDatabaseError(err, 0)
	}
	if err := store.db.QueryRowContext(ctx, "PRAGMA busy_timeout").Scan(&busyTimeout); err != nil {
		return classifyDatabaseError(err, 0)
	}
	if !strings.EqualFold(journalMode, "wal") || synchronous != 2 || busyTimeout <= 0 {
		return newFailure(FailureMigration, 0)
	}
	if err := applyMigrations(ctx, store.db); err != nil {
		return err
	}
	var count int
	if err := store.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM chain_metadata").Scan(&count); err != nil {
		return classifyDatabaseError(err, 0)
	}
	if count == 0 {
		if !validUUIDv7(configuredChainID) {
			return newFailure(FailureInvalidRecord, 0)
		}
		publicKey, err := store.signer.PublicKey(ctx, configuredChainID)
		if err != nil || len(publicKey) != ed25519.PublicKeySize {
			return newFailure(FailureSigner, 0)
		}
		encodedPublicKey := base64.RawURLEncoding.EncodeToString(publicKey)
		_, err = store.db.ExecContext(ctx, "INSERT INTO chain_metadata(singleton, schema_version, chain_id, public_key) VALUES(1, ?, ?, ?)", SchemaVersion, configuredChainID, encodedPublicKey)
		if err != nil {
			return classifyDatabaseError(err, 0)
		}
		store.chainID = configuredChainID
		store.publicKey = append(ed25519.PublicKey(nil), publicKey...)
		anchor := Anchor{ChainID: configuredChainID, Sequence: 0, Hash: GenesisHash}
		if err := putAndConfirmAnchor(ctx, store.anchors, anchor); err != nil {
			return err
		}
		return nil
	}
	if count != 1 {
		return newFailure(FailureCorrupt, 0)
	}
	if err := store.loadMetadata(ctx); err != nil {
		return err
	}
	if configuredChainID != "" && configuredChainID != store.chainID {
		return newFailure(FailureAnchorBranch, 0)
	}
	publicKey, err := store.signer.PublicKey(ctx, store.chainID)
	if err != nil || !ed25519.PublicKey(publicKey).Equal(store.publicKey) {
		return newFailure(FailurePublicKey, 0)
	}
	return nil
}

func (store *Store) loadMetadata(ctx context.Context) error {
	var schemaVersion uint64
	var chainID string
	var encodedPublicKey string
	err := store.db.QueryRowContext(ctx, "SELECT schema_version, chain_id, public_key FROM chain_metadata WHERE singleton = 1").Scan(&schemaVersion, &chainID, &encodedPublicKey)
	if err != nil {
		return classifyDatabaseError(err, 0)
	}
	publicKey, err := decodeRawURL(encodedPublicKey, ed25519.PublicKeySize)
	if schemaVersion != SchemaVersion || !validUUIDv7(chainID) || err != nil {
		return newFailure(FailureSchema, 0)
	}
	store.chainID = chainID
	store.publicKey = ed25519.PublicKey(publicKey)
	return nil
}

// Append creates exactly one record for a unique request key. A duplicate key
// returns its existing immutable record.
func (store *Store) Append(ctx context.Context, input EvidenceInput) (EvidenceRecord, error) {
	if store == nil || store.readOnly {
		return EvidenceRecord{}, newFailure(FailureReadOnly, 0)
	}
	prepared, err := prepareInput(input)
	if err != nil {
		return EvidenceRecord{}, err
	}
	store.appendMu.Lock()
	defer store.appendMu.Unlock()
	if err := store.recoverLocked(ctx); err != nil {
		return EvidenceRecord{}, err
	}
	for attempt := 0; attempt <= store.maxRetries; attempt++ {
		record, appended, appendErr := store.appendOnce(ctx, prepared)
		if appendErr == nil {
			if appended {
				anchor := Anchor{ChainID: store.chainID, Sequence: record.Sequence, Hash: record.RecordHash}
				if err := store.updateAnchorAfterCommit(ctx, anchor); err != nil {
					return EvidenceRecord{}, err
				}
			}
			return record, nil
		}
		class, _, ok := FailureOf(appendErr)
		if !ok || class != FailureBusy || attempt == store.maxRetries {
			return EvidenceRecord{}, appendErr
		}
		delay := time.Duration(attempt+1) * 5 * time.Millisecond
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return EvidenceRecord{}, newFailure(FailureBusy, 0)
		case <-timer.C:
		}
	}
	return EvidenceRecord{}, newFailure(FailureBusy, 0)
}

func (store *Store) updateAnchorAfterCommit(ctx context.Context, committed Anchor) error {
	current, err := store.anchors.Get(ctx, store.chainID)
	if err != nil && !errors.Is(err, ErrAnchorNotFound) {
		return newFailure(FailureUnavailable, committed.Sequence)
	}
	if err == nil && current.ChainID != store.chainID {
		return newFailure(FailureAnchorBranch, committed.Sequence)
	}
	if err != nil || current.Sequence <= committed.Sequence {
		if putErr := store.anchors.Put(ctx, committed); putErr != nil {
			return newFailure(FailureUnavailable, committed.Sequence)
		}
	}
	// A final recovery scan converges anchor writes that raced after SQLite's
	// total record order was committed. It also refuses an unrelated branch.
	return store.recoverLocked(ctx)
}

type preparedInput struct {
	input     EvidenceInput
	timestamp string
}

func prepareInput(input EvidenceInput) (preparedInput, error) {
	agent, err := core.ParseAgentID(input.Agent)
	if err != nil {
		return preparedInput{}, newFailure(FailureInvalidRecord, 0)
	}
	session, err := core.ParseSessionID(input.Session)
	if err != nil {
		return preparedInput{}, newFailure(FailureInvalidRecord, 0)
	}
	task, err := core.ParseTaskID(input.Task)
	if err != nil {
		return preparedInput{}, newFailure(FailureInvalidRecord, 0)
	}
	name, err := core.ParseSecretName(input.SecretName)
	if err != nil {
		return preparedInput{}, newFailure(FailureInvalidRecord, 0)
	}
	requestKey, err := core.ParseRequestKey(input.RequestKey)
	if err != nil || requestKey.String() != core.NewRequestKey(agent, session, task, name).String() {
		return preparedInput{}, newFailure(FailureInvalidRecord, 0)
	}
	if _, parseErr := core.ParsePolicyDigest(input.PolicyDigest); parseErr != nil {
		return preparedInput{}, newFailure(FailureInvalidRecord, 0)
	}
	if _, parseErr := core.ParseRuleID(input.PolicyRule); parseErr != nil {
		return preparedInput{}, newFailure(FailureInvalidRecord, 0)
	}
	if _, parseErr := core.ParseDecision(string(input.Decision)); parseErr != nil || input.Timestamp.IsZero() {
		return preparedInput{}, newFailure(FailureInvalidRecord, 0)
	}
	timestamp := input.Timestamp.UTC().Format(timestampLayout)
	parsed, err := timeParseUTC(timestamp)
	if err != nil || !parsed.Equal(input.Timestamp) {
		return preparedInput{}, newFailure(FailureInvalidRecord, 0)
	}
	return preparedInput{input: input, timestamp: timestamp}, nil
}

func (store *Store) appendOnce(ctx context.Context, prepared preparedInput) (EvidenceRecord, bool, error) {
	connection, err := store.db.Conn(ctx)
	if err != nil {
		return EvidenceRecord{}, false, classifyDatabaseError(err, 0)
	}
	defer func() { _ = connection.Close() }()
	if _, beginErr := connection.ExecContext(ctx, "BEGIN IMMEDIATE"); beginErr != nil {
		return EvidenceRecord{}, false, classifyDatabaseError(beginErr, 0)
	}
	committed := false
	defer func() {
		if !committed {
			_, _ = connection.ExecContext(context.Background(), "ROLLBACK")
		}
	}()
	if record, found, queryErr := queryByRequestKey(ctx, connection, prepared.input.RequestKey); queryErr != nil {
		return EvidenceRecord{}, false, queryErr
	} else if found {
		if _, commitErr := connection.ExecContext(ctx, "COMMIT"); commitErr != nil {
			return EvidenceRecord{}, false, classifyDatabaseError(commitErr, record.Sequence)
		}
		committed = true
		return record, false, nil
	}
	var sequence uint64
	previousHash := GenesisHash
	err = connection.QueryRowContext(ctx, "SELECT sequence, record_hash FROM evidence_records ORDER BY sequence DESC LIMIT 1").Scan(&sequence, &previousHash)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return EvidenceRecord{}, false, classifyDatabaseError(err, 0)
	}
	sequence++
	recordID, err := newUUIDv7(prepared.input.Timestamp.UTC(), store.random)
	if err != nil {
		return EvidenceRecord{}, false, newFailure(FailureUnavailable, sequence)
	}
	record := EvidenceRecord{
		SchemaVersion: SchemaVersion, Sequence: sequence, RecordID: recordID,
		RequestKey: prepared.input.RequestKey, Agent: prepared.input.Agent,
		Session: prepared.input.Session, Task: prepared.input.Task,
		PolicyDigest: prepared.input.PolicyDigest, PolicyRule: prepared.input.PolicyRule,
		SecretName: prepared.input.SecretName, Decision: prepared.input.Decision,
		Timestamp: prepared.timestamp, PreviousHash: previousHash,
		PublicKey: base64.RawURLEncoding.EncodeToString(store.publicKey),
	}
	canonical, err := CanonicalV1(record)
	if err != nil {
		return EvidenceRecord{}, false, err
	}
	hash := sha256.Sum256(canonical)
	record.RecordHash = hex.EncodeToString(hash[:])
	signature, err := store.signer.SignHash(ctx, store.chainID, hash)
	if err != nil || len(signature) != ed25519.SignatureSize {
		return EvidenceRecord{}, false, newFailure(FailureSigner, sequence)
	}
	record.Signature = base64.RawURLEncoding.EncodeToString(signature)
	if verifyErr := verifyPublicConsistency(record, store.publicKey); verifyErr != nil {
		return EvidenceRecord{}, false, verifyErr
	}
	_, err = connection.ExecContext(ctx, insertRecordSQL, recordValues(record)...)
	if err != nil {
		return EvidenceRecord{}, false, classifyDatabaseError(err, sequence)
	}
	if _, err := connection.ExecContext(ctx, "COMMIT"); err != nil {
		return EvidenceRecord{}, false, classifyDatabaseError(err, sequence)
	}
	committed = true
	return record, true, nil
}

func newUUIDv7(timestamp time.Time, source io.Reader) (string, error) {
	var identifier [16]byte
	if _, err := io.ReadFull(source, identifier[:]); err != nil {
		return "", err
	}
	milliseconds := uint64(timestamp.UnixMilli())
	identifier[0] = byte(milliseconds >> 40)
	identifier[1] = byte(milliseconds >> 32)
	identifier[2] = byte(milliseconds >> 24)
	identifier[3] = byte(milliseconds >> 16)
	identifier[4] = byte(milliseconds >> 8)
	identifier[5] = byte(milliseconds)
	identifier[6] = (identifier[6] & 0x0f) | 0x70
	identifier[8] = (identifier[8] & 0x3f) | 0x80
	hexadecimal := hex.EncodeToString(identifier[:])
	return fmt.Sprintf("%s-%s-%s-%s-%s", hexadecimal[0:8], hexadecimal[8:12], hexadecimal[12:16], hexadecimal[16:20], hexadecimal[20:32]), nil
}

func validUUIDv7(value string) bool {
	_, err := core.ParseExecutionID(value)
	return err == nil
}

func timeParseUTC(value string) (time.Time, error) {
	return time.Parse(timestampLayout, value)
}

func putAndConfirmAnchor(ctx context.Context, anchors AnchorStore, anchor Anchor) error {
	if !validUUIDv7(anchor.ChainID) || !lowerHex(anchor.Hash, sha256.Size*2) {
		return newFailure(FailureAnchorMismatch, anchor.Sequence)
	}
	if err := anchors.Put(ctx, anchor); err != nil {
		return newFailure(FailureUnavailable, anchor.Sequence)
	}
	readBack, err := anchors.Get(ctx, anchor.ChainID)
	if err != nil || readBack != anchor {
		return newFailure(FailureAnchorMismatch, anchor.Sequence)
	}
	return nil
}

func verifyPublicConsistency(record EvidenceRecord, expected ed25519.PublicKey) error {
	publicKey, err := decodeRawURL(record.PublicKey, ed25519.PublicKeySize)
	if err != nil || !ed25519.PublicKey(publicKey).Equal(expected) {
		return newFailure(FailurePublicKey, record.Sequence)
	}
	return validateEnvelope(record)
}
