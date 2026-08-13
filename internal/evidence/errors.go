package evidence

import (
	"errors"

	sqlite "modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// FailureClass is a stable, secret-free verifier/storage classification.
type FailureClass string

const (
	FailureInvalidRecord  FailureClass = "invalid_record"
	FailureSchema         FailureClass = "schema"
	FailureChain          FailureClass = "chain"
	FailureHash           FailureClass = "hash"
	FailureSignature      FailureClass = "signature"
	FailurePublicKey      FailureClass = "public_key"
	FailureAnchorMissing  FailureClass = "anchor_missing"
	FailureAnchorMismatch FailureClass = "anchor_mismatch"
	FailureAnchorAhead    FailureClass = "anchor_ahead"
	FailureAnchorBranch   FailureClass = "anchor_branch"
	FailureCorrupt        FailureClass = "corrupt"
	FailureReadOnly       FailureClass = "read_only"
	FailureFull           FailureClass = "full"
	FailureBusy           FailureClass = "busy_timeout"
	FailurePermission     FailureClass = "unsafe_permissions"
	FailureUnavailable    FailureClass = "unavailable"
	FailureMigration      FailureClass = "migration"
	FailureSigner         FailureClass = "signer_unavailable"
)

// Failure identifies the first failing sequence without retaining an
// underlying error string that could contain untrusted database content.
type Failure struct {
	Class    FailureClass `json:"class"`
	Sequence uint64       `json:"sequence,omitempty"`
}

func (failure *Failure) Error() string {
	if failure.Sequence == 0 {
		return "permitmark: evidence " + string(failure.Class)
	}
	return "permitmark: evidence verification failed at sequence " + uintString(failure.Sequence) + ": " + string(failure.Class)
}

func newFailure(class FailureClass, sequence uint64) error {
	return &Failure{Class: class, Sequence: sequence}
}

func FailureOf(err error) (FailureClass, uint64, bool) {
	var failure *Failure
	if !errors.As(err, &failure) {
		return "", 0, false
	}
	return failure.Class, failure.Sequence, true
}

func classifyDatabaseError(err error, sequence uint64) error {
	if err == nil {
		return nil
	}
	var sqliteError *sqlite.Error
	if !errors.As(err, &sqliteError) {
		return newFailure(FailureUnavailable, sequence)
	}
	switch sqliteError.Code() & 0xff {
	case sqlite3.SQLITE_BUSY, sqlite3.SQLITE_LOCKED:
		return newFailure(FailureBusy, sequence)
	case sqlite3.SQLITE_READONLY:
		return newFailure(FailureReadOnly, sequence)
	case sqlite3.SQLITE_FULL:
		return newFailure(FailureFull, sequence)
	case sqlite3.SQLITE_CORRUPT, sqlite3.SQLITE_NOTADB, sqlite3.SQLITE_FORMAT:
		return newFailure(FailureCorrupt, sequence)
	case sqlite3.SQLITE_PERM, sqlite3.SQLITE_CANTOPEN:
		return newFailure(FailureUnavailable, sequence)
	default:
		return newFailure(FailureUnavailable, sequence)
	}
}

func uintString(value uint64) string {
	if value == 0 {
		return "0"
	}
	var buffer [20]byte
	position := len(buffer)
	for value > 0 {
		position--
		buffer[position] = byte('0' + value%10)
		value /= 10
	}
	return string(buffer[position:])
}
