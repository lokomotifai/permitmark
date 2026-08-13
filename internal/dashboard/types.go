// Package dashboard implements PermitMark's bounded, read-only loopback UI.
package dashboard

import (
	"context"
	"errors"
)

const (
	SchemaVersion        = 1
	DefaultDecisionLimit = 20
	MaxDecisionLimit     = 100
)

var (
	ErrInvalidConfig = errors.New("dashboard: invalid configuration")
	ErrPortConflict  = errors.New("dashboard: port conflict")
)

type Component struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	Code   string `json:"code"`
}

type PolicyRule struct {
	ID       string   `json:"id"`
	Decision string   `json:"decision"`
	Secrets  []string `json:"secret_names"`
}

type Policy struct {
	Label         string       `json:"label"`
	Path          string       `json:"path"`
	Digest        string       `json:"digest"`
	SchemaVersion int          `json:"schema_version"`
	Default       string       `json:"default"`
	Rules         []PolicyRule `json:"rules"`
}

type Decision struct {
	Sequence   uint64 `json:"sequence"`
	Timestamp  string `json:"timestamp"`
	PolicyRule string `json:"policy_rule"`
	SecretName string `json:"secret_name"`
	Decision   string `json:"decision"`
}

type Integrity struct {
	SchemaVersion  int    `json:"schema_version"`
	Valid          bool   `json:"valid"`
	ChainID        string `json:"chain_id"`
	RecordsChecked uint64 `json:"records_checked"`
	FinalSequence  uint64 `json:"final_sequence"`
	ChainHead      string `json:"chain_head"`
	AnchorMatch    bool   `json:"anchor_match"`
}

// Snapshot deliberately contains no command, value, output, environment,
// transcript, policy reason, signing material, or backend error string.
type Snapshot struct {
	Ready      bool        `json:"ready"`
	Components []Component `json:"components"`
	Policy     Policy      `json:"policy"`
	Decisions  []Decision  `json:"decisions"`
	Integrity  Integrity   `json:"integrity"`
}

type Provider interface {
	Snapshot(context.Context, int) (Snapshot, error)
}
