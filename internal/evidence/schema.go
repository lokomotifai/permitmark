package evidence

import (
	"context"
	"database/sql"

	"github.com/lokomotifai/permitmark/internal/core"
)

const migrationV1 = `
CREATE TABLE IF NOT EXISTS schema_migrations (
    version INTEGER PRIMARY KEY CHECK(version = 1),
    applied_at TEXT NOT NULL
) STRICT;
CREATE TABLE IF NOT EXISTS chain_metadata (
    singleton INTEGER PRIMARY KEY CHECK(singleton = 1),
    schema_version INTEGER NOT NULL CHECK(schema_version = 1),
    chain_id TEXT NOT NULL UNIQUE CHECK(length(chain_id) = 36),
    public_key TEXT NOT NULL CHECK(length(public_key) = 43)
) STRICT;
CREATE TABLE IF NOT EXISTS evidence_records (
    schema_version INTEGER NOT NULL CHECK(schema_version = 1),
    sequence INTEGER PRIMARY KEY CHECK(sequence > 0),
    record_id TEXT NOT NULL UNIQUE CHECK(length(record_id) = 36),
    request_key TEXT NOT NULL UNIQUE CHECK(length(request_key) = 64),
    agent TEXT NOT NULL CHECK(length(agent) BETWEEN 1 AND 256),
    session TEXT NOT NULL CHECK(length(session) BETWEEN 1 AND 256),
    task TEXT NOT NULL CHECK(length(task) BETWEEN 1 AND 256),
    policy_digest TEXT NOT NULL CHECK(length(policy_digest) = 64),
    policy_rule TEXT NOT NULL CHECK(length(policy_rule) BETWEEN 1 AND 64),
    secret_name TEXT NOT NULL CHECK(length(secret_name) BETWEEN 1 AND 64),
    decision TEXT NOT NULL CHECK(decision IN ('allow', 'ask', 'deny')),
    timestamp TEXT NOT NULL CHECK(length(timestamp) = 30),
    previous_hash TEXT NOT NULL CHECK(length(previous_hash) = 64),
    record_hash TEXT NOT NULL UNIQUE CHECK(length(record_hash) = 64),
    signature TEXT NOT NULL CHECK(length(signature) = 86),
    public_key TEXT NOT NULL CHECK(length(public_key) = 43)
) STRICT;
CREATE TRIGGER IF NOT EXISTS evidence_records_no_update
BEFORE UPDATE ON evidence_records BEGIN
    SELECT RAISE(ABORT, 'immutable evidence record');
END;
CREATE TRIGGER IF NOT EXISTS evidence_records_no_delete
BEFORE DELETE ON evidence_records BEGIN
    SELECT RAISE(ABORT, 'immutable evidence record');
END;
CREATE TRIGGER IF NOT EXISTS chain_metadata_no_update
BEFORE UPDATE ON chain_metadata BEGIN
    SELECT RAISE(ABORT, 'immutable chain metadata');
END;
CREATE TRIGGER IF NOT EXISTS chain_metadata_no_delete
BEFORE DELETE ON chain_metadata BEGIN
    SELECT RAISE(ABORT, 'immutable chain metadata');
END;
`

func applyMigrations(ctx context.Context, db *sql.DB) error {
	connection, err := db.Conn(ctx)
	if err != nil {
		return classifyDatabaseError(err, 0)
	}
	defer func() { _ = connection.Close() }()
	if _, beginErr := connection.ExecContext(ctx, "BEGIN IMMEDIATE"); beginErr != nil {
		return classifyDatabaseError(beginErr, 0)
	}
	committed := false
	defer func() {
		if !committed {
			_, _ = connection.ExecContext(context.Background(), "ROLLBACK")
		}
	}()
	var version int
	err = connection.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version)
	if err != nil {
		return classifyDatabaseError(err, 0)
	}
	if version < 0 || version > 1 {
		return newFailure(FailureMigration, 0)
	}
	if version == 0 {
		if _, err := connection.ExecContext(ctx, migrationV1); err != nil {
			return newFailure(FailureMigration, 0)
		}
		if _, err := connection.ExecContext(ctx, "INSERT INTO schema_migrations(version, applied_at) VALUES(1, 'schema-v1')"); err != nil {
			return newFailure(FailureMigration, 0)
		}
		if _, err := connection.ExecContext(ctx, "PRAGMA user_version = 1"); err != nil {
			return newFailure(FailureMigration, 0)
		}
	}
	if _, err := connection.ExecContext(ctx, "COMMIT"); err != nil {
		return classifyDatabaseError(err, 0)
	}
	committed = true
	return nil
}

const insertRecordSQL = `INSERT INTO evidence_records (
schema_version, sequence, record_id, request_key, agent, session, task,
policy_digest, policy_rule, secret_name, decision, timestamp, previous_hash,
record_hash, signature, public_key
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

func recordValues(record EvidenceRecord) []any {
	return []any{
		record.SchemaVersion, record.Sequence, record.RecordID, record.RequestKey,
		record.Agent, record.Session, record.Task, record.PolicyDigest,
		record.PolicyRule, record.SecretName, string(record.Decision), record.Timestamp,
		record.PreviousHash, record.RecordHash, record.Signature, record.PublicKey,
	}
}

const selectRecordColumns = `schema_version, sequence, record_id, request_key,
agent, session, task, policy_digest, policy_rule, secret_name, decision,
timestamp, previous_hash, record_hash, signature, public_key`

type rowScanner interface {
	Scan(...any) error
}

func scanRecord(scanner rowScanner) (EvidenceRecord, error) {
	var record EvidenceRecord
	var decision string
	err := scanner.Scan(
		&record.SchemaVersion, &record.Sequence, &record.RecordID, &record.RequestKey,
		&record.Agent, &record.Session, &record.Task, &record.PolicyDigest,
		&record.PolicyRule, &record.SecretName, &decision, &record.Timestamp,
		&record.PreviousHash, &record.RecordHash, &record.Signature, &record.PublicKey,
	)
	record.Decision = decisionType(decision)
	return record, err
}

func decisionType(value string) core.Decision { return core.Decision(value) }

func queryByRequestKey(ctx context.Context, connection *sql.Conn, requestKey string) (EvidenceRecord, bool, error) {
	row := connection.QueryRowContext(ctx, "SELECT "+selectRecordColumns+" FROM evidence_records WHERE request_key = ?", requestKey)
	record, err := scanRecord(row)
	if err == sql.ErrNoRows {
		return EvidenceRecord{}, false, nil
	}
	if err != nil {
		return EvidenceRecord{}, false, classifyDatabaseError(err, 0)
	}
	return record, true, nil
}
