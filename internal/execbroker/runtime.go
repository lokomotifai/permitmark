// Package execbroker orchestrates policy, evidence, and secret-free execution tickets.
package execbroker

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

const (
	RuntimeSchemaVersion     = 3
	DefaultTicketTTL         = 5 * time.Minute
	DefaultTerminalRetention = 24 * time.Hour
)

type TicketState string

const (
	StateIssuedAllow      TicketState = "issued_allow"
	StateIssuedAsk        TicketState = "issued_ask"
	StateDenied           TicketState = "denied"
	StateClaimed          TicketState = "claimed"
	StateOrphanedClaimed  TicketState = "orphaned_claimed"
	StateExpiredUnclaimed TicketState = "expired_unclaimed"
	StateCompleted        TicketState = "completed"
	StateFailed           TicketState = "failed"
)

var (
	ErrRuntimeUnavailable = errors.New("permitmark broker: runtime unavailable")
	ErrRuntimeUnsafe      = errors.New("permitmark broker: unsafe runtime state")
	ErrDashboardConflict  = errors.New("permitmark broker: dashboard conflict")
	ErrDuplicateMismatch  = errors.New("permitmark broker: duplicate request mismatch")
	ErrTicketNotFound     = errors.New("permitmark broker: ticket not found")
	ErrTicketExpired      = errors.New("permitmark broker: ticket expired")
	ErrTicketClaimed      = errors.New("permitmark broker: ticket already claimed")
)

type RuntimeStore struct {
	db    *sql.DB
	path  string
	clock func() time.Time
}
type RuntimeConfig struct{ Clock func() time.Time }

type StoredResult struct {
	DeliveryKey  string
	Fingerprint  string
	TicketID     string
	Decision     string
	PolicyRule   string
	PolicyDigest string
	State        TicketState
	SafeError    string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type Ticket struct {
	ID               string      `json:"id"`
	DeliveryKey      string      `json:"delivery_key"`
	OriginalCommand  string      `json:"original_command"`
	RewrittenCommand string      `json:"rewritten_command"`
	DirectArguments  []string    `json:"direct_arguments,omitempty"`
	WorkingDir       string      `json:"working_dir"`
	SecretNames      []string    `json:"secret_names"`
	PolicyPath       string      `json:"policy_path"`
	PolicyDigest     string      `json:"policy_digest"`
	PolicyRule       string      `json:"policy_rule"`
	Agent            string      `json:"agent"`
	Session          string      `json:"session"`
	Task             string      `json:"task"`
	Decision         string      `json:"decision"`
	EntropyOptIn     bool        `json:"entropy_opt_in"`
	State            TicketState `json:"state"`
	CreatedAt        time.Time   `json:"created_at"`
	UpdatedAt        time.Time   `json:"updated_at"`
	ExpiresAt        time.Time   `json:"expires_at"`
	OwnerPID         int64       `json:"owner_pid"`
	OwnerStartNonce  string      `json:"owner_start_nonce"`
	SafeError        string      `json:"safe_error"`
}

type IssueRecord struct {
	Result      StoredResult
	Ticket      *Ticket
	RequestKeys map[string]string
}

func OpenRuntime(ctx context.Context, path string) (*RuntimeStore, error) {
	return OpenRuntimeWithConfig(ctx, path, RuntimeConfig{})
}

func OpenRuntimeWithConfig(ctx context.Context, path string, config RuntimeConfig) (*RuntimeStore, error) {
	if config.Clock == nil {
		config.Clock = time.Now
	}
	if path == "" || !filepath.IsAbs(path) {
		return nil, ErrRuntimeUnsafe
	}
	if err := prepareRuntimePath(path); err != nil {
		return nil, err
	}
	values := url.Values{}
	values.Set("_busy_timeout", "5000")
	values.Set("_foreign_keys", "on")
	values.Set("_journal_mode", "wal")
	values.Set("_synchronous", "FULL")
	values.Set("_txlock", "immediate")
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path)+"?"+values.Encode())
	if err != nil {
		return nil, ErrRuntimeUnavailable
	}
	db.SetMaxOpenConns(8)
	db.SetMaxIdleConns(8)
	store := &RuntimeStore{db: db, path: path, clock: config.Clock}
	if err := store.initialize(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := secureRuntimeFiles(path); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := store.recoverClaims(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return store, nil
}

func (store *RuntimeStore) Close() error {
	if store == nil || store.db == nil {
		return nil
	}
	if err := store.db.Close(); err != nil {
		return ErrRuntimeUnavailable
	}
	return nil
}

func (store *RuntimeStore) initialize(ctx context.Context) error {
	if err := store.db.PingContext(ctx); err != nil {
		return ErrRuntimeUnavailable
	}
	var mode string
	var synchronous, foreignKeys int
	if err := store.db.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&mode); err != nil || !strings.EqualFold(mode, "wal") {
		return ErrRuntimeUnavailable
	}
	if err := store.db.QueryRowContext(ctx, "PRAGMA synchronous").Scan(&synchronous); err != nil || synchronous != 2 {
		return ErrRuntimeUnavailable
	}
	if err := store.db.QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&foreignKeys); err != nil || foreignKeys != 1 {
		return ErrRuntimeUnavailable
	}
	if _, err := store.db.ExecContext(ctx, runtimeSchema); err != nil {
		return ErrRuntimeUnavailable
	}
	var version int
	if err := store.db.QueryRowContext(ctx, "SELECT version FROM runtime_schema WHERE singleton=1").Scan(&version); err != nil {
		return ErrRuntimeUnavailable
	}
	if version == 1 {
		if _, err := store.db.ExecContext(ctx, "ALTER TABLE tickets ADD COLUMN working_dir TEXT NOT NULL DEFAULT '/'; UPDATE runtime_schema SET version=2 WHERE singleton=1"); err != nil {
			return ErrRuntimeUnavailable
		}
		version = 2
	}
	if version == 2 {
		if _, err := store.db.ExecContext(ctx, "ALTER TABLE tickets ADD COLUMN direct_arguments TEXT NOT NULL DEFAULT ''; UPDATE runtime_schema SET version=3 WHERE singleton=1"); err != nil {
			return ErrRuntimeUnavailable
		}
		version = 3
	}
	if version != RuntimeSchemaVersion {
		return ErrRuntimeUnavailable
	}
	return nil
}

func (store *RuntimeStore) Check(ctx context.Context) error {
	var result string
	if err := store.db.QueryRowContext(ctx, "PRAGMA quick_check").Scan(&result); err != nil || result != "ok" {
		return ErrRuntimeUnavailable
	}
	return verifyRuntimeFiles(store.path)
}

func (store *RuntimeStore) recoverClaims(ctx context.Context) error {
	now := store.clock().UTC().UnixNano()
	transaction, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return ErrRuntimeUnavailable
	}
	defer func() { _ = transaction.Rollback() }()
	if _, err := transaction.ExecContext(ctx, "UPDATE tickets SET state=?, updated_at=?, safe_error='orphaned_claim' WHERE state=?", StateOrphanedClaimed, now, StateClaimed); err != nil {
		return ErrRuntimeUnavailable
	}
	if _, err := transaction.ExecContext(ctx, "UPDATE request_results SET state=?, updated_at=?, safe_error='orphaned_claim' WHERE state=?", StateOrphanedClaimed, now, StateClaimed); err != nil {
		return ErrRuntimeUnavailable
	}
	if _, err := transaction.ExecContext(ctx, "UPDATE tickets SET state=?, updated_at=?, safe_error='expired' WHERE state IN (?,?) AND expires_at<=?", StateExpiredUnclaimed, now, StateIssuedAllow, StateIssuedAsk, now); err != nil {
		return ErrRuntimeUnavailable
	}
	if _, err := transaction.ExecContext(ctx, "UPDATE request_results SET state=?, updated_at=?, safe_error='expired' WHERE delivery_key IN (SELECT delivery_key FROM tickets WHERE state=?)", StateExpiredUnclaimed, now, StateExpiredUnclaimed); err != nil {
		return ErrRuntimeUnavailable
	}
	if err := transaction.Commit(); err != nil {
		return ErrRuntimeUnavailable
	}
	return nil
}

func (store *RuntimeStore) LookupResult(ctx context.Context, deliveryKey string) (StoredResult, bool, error) {
	var result StoredResult
	var created, updated int64
	err := store.db.QueryRowContext(ctx, selectResultSQL+" WHERE delivery_key=?", deliveryKey).Scan(&result.DeliveryKey, &result.Fingerprint, &result.TicketID, &result.Decision, &result.PolicyRule, &result.PolicyDigest, &result.State, &result.SafeError, &created, &updated)
	if errors.Is(err, sql.ErrNoRows) {
		return StoredResult{}, false, nil
	}
	if err != nil {
		return StoredResult{}, false, ErrRuntimeUnavailable
	}
	result.CreatedAt, result.UpdatedAt = fromUnixNano(created), fromUnixNano(updated)
	return result, true, nil
}

func (store *RuntimeStore) PutIssue(ctx context.Context, issue IssueRecord) (StoredResult, bool, error) {
	transaction, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return StoredResult{}, false, ErrRuntimeUnavailable
	}
	defer func() { _ = transaction.Rollback() }()
	var existing StoredResult
	var created, updated int64
	err = transaction.QueryRowContext(ctx, selectResultSQL+" WHERE delivery_key=?", issue.Result.DeliveryKey).Scan(&existing.DeliveryKey, &existing.Fingerprint, &existing.TicketID, &existing.Decision, &existing.PolicyRule, &existing.PolicyDigest, &existing.State, &existing.SafeError, &created, &updated)
	if err == nil {
		if existing.Fingerprint != issue.Result.Fingerprint {
			return StoredResult{}, false, ErrDuplicateMismatch
		}
		existing.CreatedAt, existing.UpdatedAt = fromUnixNano(created), fromUnixNano(updated)
		if commitErr := transaction.Commit(); commitErr != nil {
			return StoredResult{}, false, ErrRuntimeUnavailable
		}
		return existing, false, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return StoredResult{}, false, ErrRuntimeUnavailable
	}
	createdNano, updatedNano := issue.Result.CreatedAt.UnixNano(), issue.Result.UpdatedAt.UnixNano()
	if _, err := transaction.ExecContext(ctx, "INSERT INTO request_results(delivery_key,fingerprint,ticket_id,decision,policy_rule,policy_digest,state,safe_error,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?)", issue.Result.DeliveryKey, issue.Result.Fingerprint, issue.Result.TicketID, issue.Result.Decision, issue.Result.PolicyRule, issue.Result.PolicyDigest, issue.Result.State, issue.Result.SafeError, createdNano, updatedNano); err != nil {
		_ = transaction.Rollback()
		return store.resolveConcurrentIssue(ctx, issue.Result)
	}
	for requestKey, name := range issue.RequestKeys {
		if _, err := transaction.ExecContext(ctx, "INSERT INTO request_keys(request_key,delivery_key,secret_name) VALUES(?,?,?)", requestKey, issue.Result.DeliveryKey, name); err != nil {
			return StoredResult{}, false, ErrRuntimeUnavailable
		}
	}
	if issue.Ticket != nil {
		ticket := issue.Ticket
		directArguments, encodeErr := encodeArguments(ticket.DirectArguments)
		if encodeErr != nil {
			return StoredResult{}, false, ErrRuntimeUnsafe
		}
		if _, err := transaction.ExecContext(ctx, insertTicketSQL, ticket.ID, ticket.DeliveryKey, ticket.OriginalCommand, ticket.RewrittenCommand, ticket.WorkingDir, directArguments, encodeNames(ticket.SecretNames), ticket.PolicyPath, ticket.PolicyDigest, ticket.PolicyRule, ticket.Agent, ticket.Session, ticket.Task, ticket.Decision, boolInt(ticket.EntropyOptIn), ticket.State, ticket.CreatedAt.UnixNano(), ticket.UpdatedAt.UnixNano(), ticket.ExpiresAt.UnixNano(), ticket.SafeError); err != nil {
			return StoredResult{}, false, ErrRuntimeUnavailable
		}
	}
	if err := transaction.Commit(); err != nil {
		return StoredResult{}, false, ErrRuntimeUnavailable
	}
	return issue.Result, true, nil
}

func (store *RuntimeStore) resolveConcurrentIssue(ctx context.Context, proposed StoredResult) (StoredResult, bool, error) {
	existing, found, err := store.LookupResult(ctx, proposed.DeliveryKey)
	if err != nil || !found {
		return StoredResult{}, false, ErrRuntimeUnavailable
	}
	if existing.Fingerprint != proposed.Fingerprint {
		return StoredResult{}, false, ErrDuplicateMismatch
	}
	return existing, false, nil
}

func (store *RuntimeStore) Claim(ctx context.Context, ticketID string, ownerPID int64, ownerNonce string, now time.Time) (Ticket, error) {
	if ownerPID <= 0 || !validSafeToken(ownerNonce, 128) {
		return Ticket{}, ErrRuntimeUnsafe
	}
	transaction, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return Ticket{}, ErrRuntimeUnavailable
	}
	defer func() { _ = transaction.Rollback() }()
	nowNano := now.UTC().UnixNano()
	result, err := transaction.ExecContext(ctx, "UPDATE tickets SET state=?,owner_pid=?,owner_start_nonce=?,updated_at=? WHERE ticket_id=? AND state IN (?,?) AND expires_at>?", StateClaimed, ownerPID, ownerNonce, nowNano, ticketID, StateIssuedAllow, StateIssuedAsk, nowNano)
	if err != nil {
		return Ticket{}, ErrRuntimeUnavailable
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return Ticket{}, ErrRuntimeUnavailable
	}
	if changed != 1 {
		var state TicketState
		var expires int64
		queryErr := transaction.QueryRowContext(ctx, "SELECT state,expires_at FROM tickets WHERE ticket_id=?", ticketID).Scan(&state, &expires)
		if errors.Is(queryErr, sql.ErrNoRows) {
			return Ticket{}, ErrTicketNotFound
		}
		if queryErr != nil {
			return Ticket{}, ErrRuntimeUnavailable
		}
		if (state == StateIssuedAllow || state == StateIssuedAsk) && expires <= nowNano {
			_, _ = transaction.ExecContext(ctx, "UPDATE tickets SET state=?,updated_at=?,safe_error='expired' WHERE ticket_id=?", StateExpiredUnclaimed, nowNano, ticketID)
			_, _ = transaction.ExecContext(ctx, "UPDATE request_results SET state=?,updated_at=?,safe_error='expired' WHERE ticket_id=?", StateExpiredUnclaimed, nowNano, ticketID)
			if commitErr := transaction.Commit(); commitErr != nil {
				return Ticket{}, ErrRuntimeUnavailable
			}
			return Ticket{}, ErrTicketExpired
		}
		return Ticket{}, ErrTicketClaimed
	}
	if _, updateErr := transaction.ExecContext(ctx, "UPDATE request_results SET state=?,updated_at=? WHERE ticket_id=?", StateClaimed, nowNano, ticketID); updateErr != nil {
		return Ticket{}, ErrRuntimeUnavailable
	}
	ticket, err := queryTicket(ctx, transaction, ticketID)
	if err != nil {
		return Ticket{}, err
	}
	if commitErr := transaction.Commit(); commitErr != nil {
		return Ticket{}, ErrRuntimeUnavailable
	}
	return ticket, nil
}

func (store *RuntimeStore) Ticket(ctx context.Context, ticketID string) (Ticket, error) {
	return queryTicket(ctx, store.db, ticketID)
}

func (store *RuntimeStore) Complete(ctx context.Context, ticketID string, state TicketState, safeError string, now time.Time) error {
	if state != StateCompleted && state != StateFailed || (safeError != "" && !validSafeToken(safeError, 64)) {
		return ErrRuntimeUnsafe
	}
	transaction, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return ErrRuntimeUnavailable
	}
	defer func() { _ = transaction.Rollback() }()
	result, err := transaction.ExecContext(ctx, "UPDATE tickets SET state=?,safe_error=?,updated_at=? WHERE ticket_id=? AND state=?", state, safeError, now.UTC().UnixNano(), ticketID, StateClaimed)
	if err != nil {
		return ErrRuntimeUnavailable
	}
	count, _ := result.RowsAffected()
	if count != 1 {
		return ErrTicketClaimed
	}
	if _, updateErr := transaction.ExecContext(ctx, "UPDATE request_results SET state=?,safe_error=?,updated_at=? WHERE ticket_id=?", state, safeError, now.UTC().UnixNano(), ticketID); updateErr != nil {
		return ErrRuntimeUnavailable
	}
	if commitErr := transaction.Commit(); commitErr != nil {
		return ErrRuntimeUnavailable
	}
	return nil
}

func (store *RuntimeStore) Expire(ctx context.Context, now time.Time) (int64, error) {
	transaction, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, ErrRuntimeUnavailable
	}
	defer func() { _ = transaction.Rollback() }()
	nano := now.UTC().UnixNano()
	result, err := transaction.ExecContext(ctx, "UPDATE tickets SET state=?,updated_at=?,safe_error='expired' WHERE state IN (?,?) AND expires_at<=?", StateExpiredUnclaimed, nano, StateIssuedAllow, StateIssuedAsk, nano)
	if err != nil {
		return 0, ErrRuntimeUnavailable
	}
	if _, err = transaction.ExecContext(ctx, "UPDATE request_results SET state=?,updated_at=?,safe_error='expired' WHERE delivery_key IN (SELECT delivery_key FROM tickets WHERE state=?)", StateExpiredUnclaimed, nano, StateExpiredUnclaimed); err != nil {
		return 0, ErrRuntimeUnavailable
	}
	count, _ := result.RowsAffected()
	if err = transaction.Commit(); err != nil {
		return 0, ErrRuntimeUnavailable
	}
	return count, nil
}

// Cleanup removes only terminal ticket detail. The durable, secret-free
// request result and per-secret idempotency keys remain, so a duplicate can
// never become a fresh ticket after cleanup.
func (store *RuntimeStore) Cleanup(ctx context.Context, before time.Time) (int64, error) {
	result, err := store.db.ExecContext(ctx, "DELETE FROM tickets WHERE state IN (?,?,?,?) AND updated_at<?", StateCompleted, StateFailed, StateExpiredUnclaimed, StateOrphanedClaimed, before.UTC().UnixNano())
	if err != nil {
		return 0, ErrRuntimeUnavailable
	}
	count, _ := result.RowsAffected()
	return count, nil
}

func queryTicket(ctx context.Context, query interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, ticketID string) (Ticket, error) {
	var ticket Ticket
	var names string
	var directArguments string
	var entropy int
	var created, updated, expires int64
	err := query.QueryRowContext(ctx, selectTicketSQL, ticketID).Scan(&ticket.ID, &ticket.DeliveryKey, &ticket.OriginalCommand, &ticket.RewrittenCommand, &ticket.WorkingDir, &directArguments, &names, &ticket.PolicyPath, &ticket.PolicyDigest, &ticket.PolicyRule, &ticket.Agent, &ticket.Session, &ticket.Task, &ticket.Decision, &entropy, &ticket.State, &created, &updated, &expires, &ticket.OwnerPID, &ticket.OwnerStartNonce, &ticket.SafeError)
	if errors.Is(err, sql.ErrNoRows) {
		return Ticket{}, ErrTicketNotFound
	}
	if err != nil {
		return Ticket{}, ErrRuntimeUnavailable
	}
	ticket.SecretNames = decodeNames(names)
	ticket.DirectArguments, err = decodeArguments(directArguments)
	if err != nil {
		return Ticket{}, ErrRuntimeUnsafe
	}
	ticket.EntropyOptIn = entropy == 1
	ticket.CreatedAt = fromUnixNano(created)
	ticket.UpdatedAt = fromUnixNano(updated)
	ticket.ExpiresAt = fromUnixNano(expires)
	return ticket, nil
}

func prepareRuntimePath(path string) error {
	directory := filepath.Dir(path)
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return ErrRuntimeUnavailable
	}
	info, err := os.Lstat(directory)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return ErrRuntimeUnsafe
	}
	if runtime.GOOS != "windows" {
		if err := os.Chmod(directory, 0o700); err != nil {
			return ErrRuntimeUnsafe
		}
	}
	if info, err := os.Lstat(path); err == nil {
		if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
			return ErrRuntimeUnsafe
		}
		if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
			return ErrRuntimeUnsafe
		}
	} else if errors.Is(err, os.ErrNotExist) {
		file, createErr := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0o600)
		if createErr != nil {
			return ErrRuntimeUnavailable
		}
		_ = file.Close()
	} else {
		return ErrRuntimeUnavailable
	}
	return nil
}
func secureRuntimeFiles(path string) error {
	if runtime.GOOS == "windows" {
		return nil
	}
	for _, candidate := range []string{path, path + "-wal", path + "-shm"} {
		if err := os.Chmod(candidate, 0o600); err != nil && !errors.Is(err, os.ErrNotExist) {
			return ErrRuntimeUnsafe
		}
	}
	return verifyRuntimeFiles(path)
}
func verifyRuntimeFiles(path string) error {
	if runtime.GOOS == "windows" {
		return nil
	}
	for _, candidate := range []string{path, path + "-wal", path + "-shm"} {
		info, err := os.Lstat(candidate)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil || !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 || info.Mode().Perm() != 0o600 {
			return ErrRuntimeUnsafe
		}
	}
	return nil
}

func encodeNames(names []string) string { return strings.Join(names, "\x1f") }
func decodeNames(value string) []string {
	if value == "" {
		return nil
	}
	return strings.Split(value, "\x1f")
}
func encodeArguments(arguments []string) (string, error) {
	if len(arguments) == 0 {
		return "", nil
	}
	encoded, err := json.Marshal(arguments)
	if err != nil || len(encoded) > 1<<20 {
		return "", ErrRuntimeUnsafe
	}
	return string(encoded), nil
}
func decodeArguments(value string) ([]string, error) {
	if value == "" {
		return nil, nil
	}
	var arguments []string
	if err := json.Unmarshal([]byte(value), &arguments); err != nil || len(arguments) == 0 {
		return nil, ErrRuntimeUnsafe
	}
	return arguments, nil
}
func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}
func fromUnixNano(value int64) time.Time { return time.Unix(0, value).UTC() }
func validSafeToken(value string, maximum int) bool {
	if len(value) < 1 || len(value) > maximum {
		return false
	}
	for index := range len(value) {
		if value[index] < 0x21 || value[index] > 0x7e {
			return false
		}
	}
	return true
}

const runtimeSchema = `
CREATE TABLE IF NOT EXISTS runtime_schema(singleton INTEGER PRIMARY KEY CHECK(singleton=1),version INTEGER NOT NULL);
INSERT OR IGNORE INTO runtime_schema(singleton,version) VALUES(1,3);
CREATE TABLE IF NOT EXISTS request_results(
 delivery_key TEXT PRIMARY KEY CHECK(length(delivery_key)=64), fingerprint TEXT NOT NULL CHECK(length(fingerprint)=64),
 ticket_id TEXT NOT NULL, decision TEXT NOT NULL CHECK(decision IN('allow','ask','deny')), policy_rule TEXT NOT NULL, policy_digest TEXT NOT NULL CHECK(length(policy_digest)=64),
 state TEXT NOT NULL CHECK(state IN('issued_allow','issued_ask','denied','claimed','orphaned_claimed','expired_unclaimed','completed','failed')),
 safe_error TEXT NOT NULL DEFAULT '', created_at INTEGER NOT NULL, updated_at INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS request_keys(request_key TEXT PRIMARY KEY CHECK(length(request_key)=64),delivery_key TEXT NOT NULL REFERENCES request_results(delivery_key),secret_name TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS tickets(
 ticket_id TEXT PRIMARY KEY,delivery_key TEXT NOT NULL UNIQUE REFERENCES request_results(delivery_key),
 original_command TEXT NOT NULL,rewritten_command TEXT NOT NULL,working_dir TEXT NOT NULL,direct_arguments TEXT NOT NULL DEFAULT '',secret_names TEXT NOT NULL,
 policy_path TEXT NOT NULL,policy_digest TEXT NOT NULL,policy_rule TEXT NOT NULL,
 agent TEXT NOT NULL,session TEXT NOT NULL,task TEXT NOT NULL,decision TEXT NOT NULL CHECK(decision IN('allow','ask')),
 entropy_opt_in INTEGER NOT NULL CHECK(entropy_opt_in IN(0,1)),
 state TEXT NOT NULL CHECK(state IN('issued_allow','issued_ask','claimed','orphaned_claimed','expired_unclaimed','completed','failed')),
 created_at INTEGER NOT NULL,updated_at INTEGER NOT NULL,expires_at INTEGER NOT NULL,
 owner_pid INTEGER NOT NULL DEFAULT 0,owner_start_nonce TEXT NOT NULL DEFAULT '',safe_error TEXT NOT NULL DEFAULT '');
`
const insertTicketSQL = "INSERT INTO tickets(ticket_id,delivery_key,original_command,rewritten_command,working_dir,direct_arguments,secret_names,policy_path,policy_digest,policy_rule,agent,session,task,decision,entropy_opt_in,state,created_at,updated_at,expires_at,safe_error) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)"
const selectTicketSQL = "SELECT ticket_id,delivery_key,original_command,rewritten_command,working_dir,direct_arguments,secret_names,policy_path,policy_digest,policy_rule,agent,session,task,decision,entropy_opt_in,state,created_at,updated_at,expires_at,owner_pid,owner_start_nonce,safe_error FROM tickets WHERE ticket_id=?"
const selectResultSQL = "SELECT delivery_key,fingerprint,ticket_id,decision,policy_rule,policy_digest,state,safe_error,created_at,updated_at FROM request_results"
