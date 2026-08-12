package execbroker

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

func TestRuntimeMigratesV1WorkingDirectoryBinding(t *testing.T) {
	path := filepath.Join(t.TempDir(), "runtime.db")
	database, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path))
	if err != nil {
		t.Fatal(err)
	}
	oldSchema := `
CREATE TABLE runtime_schema(singleton INTEGER PRIMARY KEY CHECK(singleton=1),version INTEGER NOT NULL);
INSERT INTO runtime_schema(singleton,version) VALUES(1,1);
CREATE TABLE tickets(
 ticket_id TEXT PRIMARY KEY,delivery_key TEXT NOT NULL UNIQUE,
 original_command TEXT NOT NULL,rewritten_command TEXT NOT NULL,secret_names TEXT NOT NULL,
 policy_path TEXT NOT NULL,policy_digest TEXT NOT NULL,policy_rule TEXT NOT NULL,
 agent TEXT NOT NULL,session TEXT NOT NULL,task TEXT NOT NULL,decision TEXT NOT NULL,
 entropy_opt_in INTEGER NOT NULL,state TEXT NOT NULL,created_at INTEGER NOT NULL,
 updated_at INTEGER NOT NULL,expires_at INTEGER NOT NULL,owner_pid INTEGER NOT NULL DEFAULT 0,
 owner_start_nonce TEXT NOT NULL DEFAULT '',safe_error TEXT NOT NULL DEFAULT '');`
	if _, execErr := database.Exec(oldSchema); execErr != nil {
		t.Fatal(execErr)
	}
	if closeErr := database.Close(); closeErr != nil {
		t.Fatal(closeErr)
	}
	if chmodErr := os.Chmod(path, 0o600); chmodErr != nil {
		t.Fatal(chmodErr)
	}
	store, err := OpenRuntime(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	var version int
	if queryErr := store.db.QueryRow("SELECT version FROM runtime_schema WHERE singleton=1").Scan(&version); queryErr != nil || version != RuntimeSchemaVersion {
		t.Fatalf("version=%d err=%v", version, queryErr)
	}
	rows, err := store.db.Query("PRAGMA table_info(tickets)")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	foundWorkingDirectory := false
	foundDirectArguments := false
	for rows.Next() {
		var cid, notNull, primaryKey int
		var name, columnType string
		var defaultValue any
		if err := rows.Scan(&cid, &name, &columnType, &notNull, &defaultValue, &primaryKey); err != nil {
			t.Fatal(err)
		}
		if name == "working_dir" && notNull == 1 {
			foundWorkingDirectory = true
		}
		if name == "direct_arguments" && notNull == 1 {
			foundDirectArguments = true
		}
	}
	if !foundWorkingDirectory || !foundDirectArguments {
		t.Fatalf("migration missing: working_dir=%t direct_arguments=%t", foundWorkingDirectory, foundDirectArguments)
	}
}
