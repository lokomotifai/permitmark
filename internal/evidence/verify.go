package evidence

import (
	"bufio"
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
)

type chainScan struct {
	result VerificationResult
	hashes map[uint64]string
}

// Verify walks the database without mutating it and compares its signed tail
// to the independently stored keychain anchor.
func (store *Store) Verify(ctx context.Context) (VerificationResult, error) {
	scan, err := store.scanChain(ctx)
	if err != nil {
		return VerificationResult{}, err
	}
	anchor, err := store.anchors.Get(ctx, store.chainID)
	if err != nil {
		if errors.Is(err, ErrAnchorNotFound) {
			return VerificationResult{}, newFailure(FailureAnchorMissing, scan.result.FinalSequence)
		}
		return VerificationResult{}, newFailure(FailureUnavailable, scan.result.FinalSequence)
	}
	if anchor.ChainID != store.chainID {
		return VerificationResult{}, newFailure(FailureAnchorBranch, scan.result.FinalSequence)
	}
	if anchor.Sequence > scan.result.FinalSequence {
		return VerificationResult{}, newFailure(FailureAnchorAhead, scan.result.FinalSequence)
	}
	if anchor.Sequence != scan.result.FinalSequence || anchor.Hash != scan.result.ChainHead {
		return VerificationResult{}, newFailure(FailureAnchorMismatch, scan.result.FinalSequence)
	}
	scan.result.AnchorMatch = true
	return scan.result, nil
}

// Recover advances only a lagging anchor whose sequence/hash identifies an
// exact prefix of a completely valid signed database chain.
func (store *Store) Recover(ctx context.Context) error {
	if store == nil || store.readOnly {
		return newFailure(FailureReadOnly, 0)
	}
	store.appendMu.Lock()
	defer store.appendMu.Unlock()
	return store.recoverLocked(ctx)
}

func (store *Store) recoverLocked(ctx context.Context) error {
	recoveryAttempts := store.maxRetries
	if recoveryAttempts < 100 {
		recoveryAttempts = 100
	}
	for attempt := 0; attempt <= recoveryAttempts; attempt++ {
		scan, err := store.scanChain(ctx)
		if err != nil {
			return err
		}
		anchor, err := store.anchors.Get(ctx, store.chainID)
		if err != nil {
			if errors.Is(err, ErrAnchorNotFound) {
				if scan.result.FinalSequence == 0 {
					return putAndConfirmAnchor(ctx, store.anchors, Anchor{ChainID: store.chainID, Sequence: 0, Hash: GenesisHash})
				}
				return newFailure(FailureAnchorMissing, scan.result.FinalSequence)
			}
			return newFailure(FailureUnavailable, scan.result.FinalSequence)
		}
		if anchor.ChainID != store.chainID {
			return newFailure(FailureAnchorBranch, scan.result.FinalSequence)
		}
		if anchor.Sequence > scan.result.FinalSequence {
			var anchoredRecordHash string
			queryErr := store.db.QueryRowContext(ctx, "SELECT record_hash FROM evidence_records WHERE sequence = ?", anchor.Sequence).Scan(&anchoredRecordHash)
			if errors.Is(queryErr, sql.ErrNoRows) {
				return newFailure(FailureAnchorAhead, scan.result.FinalSequence)
			}
			if queryErr != nil {
				return classifyDatabaseError(queryErr, anchor.Sequence)
			}
			if anchoredRecordHash != anchor.Hash {
				return newFailure(FailureAnchorBranch, anchor.Sequence)
			}
			if attempt == recoveryAttempts {
				return newFailure(FailureBusy, scan.result.FinalSequence)
			}
			continue
		}
		anchoredHash, exists := scan.hashes[anchor.Sequence]
		if !exists || anchoredHash != anchor.Hash {
			return newFailure(FailureAnchorBranch, anchor.Sequence)
		}
		if anchor.Sequence == scan.result.FinalSequence {
			return nil
		}
		tail := Anchor{ChainID: store.chainID, Sequence: scan.result.FinalSequence, Hash: scan.result.ChainHead}
		if err := store.anchors.Put(ctx, tail); err != nil {
			return newFailure(FailureUnavailable, tail.Sequence)
		}
		// Re-scan because another appender can commit or write its older anchor
		// between the database scan and this keychain update.
	}
	return newFailure(FailureBusy, 0)
}

func (store *Store) scanChain(ctx context.Context) (chainScan, error) {
	if store == nil || store.db == nil {
		return chainScan{}, newFailure(FailureUnavailable, 0)
	}
	if err := store.checkSchema(ctx); err != nil {
		return chainScan{}, err
	}
	var integrity string
	if err := store.db.QueryRowContext(ctx, "PRAGMA quick_check").Scan(&integrity); err != nil {
		return chainScan{}, classifyDatabaseError(err, 0)
	}
	if integrity != "ok" {
		return chainScan{}, newFailure(FailureCorrupt, 0)
	}
	rows, err := store.db.QueryContext(ctx, "SELECT "+selectRecordColumns+" FROM evidence_records ORDER BY sequence")
	if err != nil {
		return chainScan{}, classifyDatabaseError(err, 0)
	}
	defer func() { _ = rows.Close() }()
	result := VerificationResult{SchemaVersion: SchemaVersion, ChainID: store.chainID, ChainHead: GenesisHash}
	hashes := map[uint64]string{0: GenesisHash}
	recordIDs := make(map[string]struct{})
	requestKeys := make(map[string]struct{})
	recordHashes := make(map[string]struct{})
	for rows.Next() {
		record, scanErr := scanRecord(rows)
		if scanErr != nil {
			return chainScan{}, classifyDatabaseError(scanErr, result.FinalSequence+1)
		}
		expectedSequence := result.FinalSequence + 1
		if record.Sequence != expectedSequence || record.PreviousHash != result.ChainHead {
			return chainScan{}, newFailure(FailureChain, expectedSequence)
		}
		if _, exists := recordIDs[record.RecordID]; exists {
			return chainScan{}, newFailure(FailureChain, record.Sequence)
		}
		if _, exists := requestKeys[record.RequestKey]; exists {
			return chainScan{}, newFailure(FailureChain, record.Sequence)
		}
		if _, exists := recordHashes[record.RecordHash]; exists {
			return chainScan{}, newFailure(FailureChain, record.Sequence)
		}
		if err := verifyPublicConsistency(record, store.publicKey); err != nil {
			return chainScan{}, err
		}
		recordIDs[record.RecordID] = struct{}{}
		requestKeys[record.RequestKey] = struct{}{}
		recordHashes[record.RecordHash] = struct{}{}
		result.RecordsChecked++
		result.FinalSequence = record.Sequence
		result.ChainHead = record.RecordHash
		hashes[record.Sequence] = record.RecordHash
	}
	if err := rows.Err(); err != nil {
		return chainScan{}, classifyDatabaseError(err, result.FinalSequence+1)
	}
	return chainScan{result: result, hashes: hashes}, nil
}

func (store *Store) checkSchema(ctx context.Context) error {
	var userVersion int
	if err := store.db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&userVersion); err != nil {
		return classifyDatabaseError(err, 0)
	}
	if userVersion != 1 {
		return newFailure(FailureSchema, 0)
	}
	var migrationRows int
	if err := store.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_migrations WHERE version = 1 AND applied_at = 'schema-v1'").Scan(&migrationRows); err != nil {
		return classifyDatabaseError(err, 0)
	}
	if migrationRows != 1 {
		return newFailure(FailureSchema, 0)
	}
	rows, err := store.db.QueryContext(ctx, "SELECT type || ':' || name FROM sqlite_master WHERE name NOT LIKE 'sqlite_%' ORDER BY 1")
	if err != nil {
		return classifyDatabaseError(err, 0)
	}
	defer func() { _ = rows.Close() }()
	var objects []string
	for rows.Next() {
		var object string
		if err := rows.Scan(&object); err != nil {
			return classifyDatabaseError(err, 0)
		}
		objects = append(objects, object)
	}
	if err := rows.Err(); err != nil {
		return classifyDatabaseError(err, 0)
	}
	expected := []string{
		"table:chain_metadata", "table:evidence_records", "table:schema_migrations",
		"trigger:chain_metadata_no_delete", "trigger:chain_metadata_no_update",
		"trigger:evidence_records_no_delete", "trigger:evidence_records_no_update",
	}
	slices.Sort(expected)
	if !slices.Equal(objects, expected) {
		return newFailure(FailureSchema, 0)
	}
	return nil
}

// Export writes newline-delimited strict v1 envelopes and never joins another
// database or operational table.
func (store *Store) Export(ctx context.Context, output io.Writer) error {
	if _, err := store.scanChain(ctx); err != nil {
		return err
	}
	rows, err := store.db.QueryContext(ctx, "SELECT "+selectRecordColumns+" FROM evidence_records ORDER BY sequence")
	if err != nil {
		return classifyDatabaseError(err, 0)
	}
	defer func() { _ = rows.Close() }()
	buffered := bufio.NewWriter(output)
	encoder := json.NewEncoder(buffered)
	encoder.SetEscapeHTML(false)
	for rows.Next() {
		record, err := scanRecord(rows)
		if err != nil {
			return classifyDatabaseError(err, 0)
		}
		if err := encoder.Encode(record); err != nil {
			return newFailure(FailureUnavailable, record.Sequence)
		}
	}
	if err := rows.Err(); err != nil {
		return classifyDatabaseError(err, 0)
	}
	if err := buffered.Flush(); err != nil {
		return newFailure(FailureUnavailable, 0)
	}
	return nil
}

// Recent returns at most limit stored envelopes in newest-first order. It
// exposes no operational database tables and performs no write. Callers must
// Verify first and discard records newer than that verified sequence if an
// appender races the read.
func (store *Store) Recent(ctx context.Context, limit int) ([]EvidenceRecord, error) {
	if store == nil || store.db == nil || limit < 1 || limit > 100 {
		return nil, newFailure(FailureUnavailable, 0)
	}
	if err := store.checkSchema(ctx); err != nil {
		return nil, err
	}
	rows, err := store.db.QueryContext(ctx, "SELECT "+selectRecordColumns+" FROM evidence_records ORDER BY sequence DESC LIMIT ?", limit)
	if err != nil {
		return nil, classifyDatabaseError(err, 0)
	}
	defer func() { _ = rows.Close() }()
	records := make([]EvidenceRecord, 0, limit)
	for rows.Next() {
		record, scanErr := scanRecord(rows)
		if scanErr != nil {
			return nil, classifyDatabaseError(scanErr, 0)
		}
		records = append(records, record)
	}
	if err := rows.Err(); err != nil {
		return nil, classifyDatabaseError(err, 0)
	}
	return records, nil
}

// VerifyEnvelopeJSON rejects unknown, missing, duplicate, reordered, or
// trailing fields and verifies the v1 hash and signature.
func VerifyEnvelopeJSON(document []byte) (EvidenceRecord, error) {
	decoder := json.NewDecoder(bytes.NewReader(document))
	decoder.UseNumber()
	token, err := decoder.Token()
	if err != nil || token != json.Delim('{') {
		return EvidenceRecord{}, newFailure(FailureInvalidRecord, 0)
	}
	expected := []string{
		"schema_version", "sequence", "record_id", "request_key", "agent", "session",
		"task", "policy_digest", "policy_rule", "secret_name", "decision", "timestamp",
		"previous_hash", "record_hash", "signature", "public_key",
	}
	values := make([]any, len(expected))
	for index, name := range expected {
		field, fieldErr := decoder.Token()
		if fieldErr != nil || field != name {
			return EvidenceRecord{}, newFailure(FailureInvalidRecord, 0)
		}
		value, valueErr := decoder.Token()
		if valueErr != nil {
			return EvidenceRecord{}, newFailure(FailureInvalidRecord, 0)
		}
		values[index] = value
	}
	token, err = decoder.Token()
	if err != nil || token != json.Delim('}') {
		return EvidenceRecord{}, newFailure(FailureInvalidRecord, 0)
	}
	if token, err = decoder.Token(); !errors.Is(err, io.EOF) || token != nil {
		return EvidenceRecord{}, newFailure(FailureInvalidRecord, 0)
	}
	unsigned, ok1 := jsonUint(values[0])
	sequence, ok2 := jsonUint(values[1])
	if !ok1 || !ok2 {
		return EvidenceRecord{}, newFailure(FailureInvalidRecord, 0)
	}
	stringsOnly := make([]string, len(values)-2)
	for index := 2; index < len(values); index++ {
		value, ok := values[index].(string)
		if !ok {
			return EvidenceRecord{}, newFailure(FailureInvalidRecord, sequence)
		}
		stringsOnly[index-2] = value
	}
	record := EvidenceRecord{
		SchemaVersion: unsigned, Sequence: sequence, RecordID: stringsOnly[0],
		RequestKey: stringsOnly[1], Agent: stringsOnly[2], Session: stringsOnly[3],
		Task: stringsOnly[4], PolicyDigest: stringsOnly[5], PolicyRule: stringsOnly[6],
		SecretName: stringsOnly[7], Decision: decisionType(stringsOnly[8]), Timestamp: stringsOnly[9],
		PreviousHash: stringsOnly[10], RecordHash: stringsOnly[11], Signature: stringsOnly[12],
		PublicKey: stringsOnly[13],
	}
	if err := validateEnvelope(record); err != nil {
		return EvidenceRecord{}, err
	}
	return record, nil
}

func jsonUint(value any) (uint64, bool) {
	number, ok := value.(json.Number)
	if !ok || number.String() == "" || number.String()[0] == '-' || (len(number.String()) > 1 && number.String()[0] == '0') {
		return 0, false
	}
	result, err := strconv.ParseUint(number.String(), 10, 64)
	return result, err == nil && uintString(result) == number.String()
}

func FormatHuman(result VerificationResult) string {
	return fmt.Sprintf("permitmark evidence v%d: chain=%s records=%d sequence=%d head=%s anchor=match\nVERIFIED\n", result.SchemaVersion, result.ChainID, result.RecordsChecked, result.FinalSequence, result.ChainHead)
}

func FormatJSON(result VerificationResult) ([]byte, error) {
	return json.Marshal(result)
}

var _ rowScanner = (*sql.Rows)(nil)
