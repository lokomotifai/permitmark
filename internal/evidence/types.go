// Package evidence implements PermitMark's immutable, signed evidence chain.
package evidence

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"errors"
	"time"

	"github.com/lokomotifai/permitmark/internal/core"
)

const (
	SchemaVersion = uint64(1)
	GenesisHash   = "0000000000000000000000000000000000000000000000000000000000000000"
)

// EvidenceInput is validated in full before an append starts a write
// transaction. RequestKey must be the v1 key derived from the other identity
// fields and SecretName.
type EvidenceInput struct {
	RequestKey   string
	Agent        string
	Session      string
	Task         string
	PolicyDigest string
	PolicyRule   string
	SecretName   string
	Decision     core.Decision
	Timestamp    time.Time
}

// EvidenceRecord is the frozen public schema_version 1 envelope. The final
// three fields are outside the canonical hashed payload.
type EvidenceRecord struct {
	SchemaVersion uint64        `json:"schema_version"`
	Sequence      uint64        `json:"sequence"`
	RecordID      string        `json:"record_id"`
	RequestKey    string        `json:"request_key"`
	Agent         string        `json:"agent"`
	Session       string        `json:"session"`
	Task          string        `json:"task"`
	PolicyDigest  string        `json:"policy_digest"`
	PolicyRule    string        `json:"policy_rule"`
	SecretName    string        `json:"secret_name"`
	Decision      core.Decision `json:"decision"`
	Timestamp     string        `json:"timestamp"`
	PreviousHash  string        `json:"previous_hash"`
	RecordHash    string        `json:"record_hash"`
	Signature     string        `json:"signature"`
	PublicKey     string        `json:"public_key"`
}

// VerificationResult contains only bounded, trusted summary data.
type VerificationResult struct {
	SchemaVersion  uint64 `json:"schema_version"`
	ChainID        string `json:"chain_id"`
	RecordsChecked uint64 `json:"records_checked"`
	FinalSequence  uint64 `json:"final_sequence"`
	ChainHead      string `json:"chain_head"`
	AnchorMatch    bool   `json:"anchor_match"`
}

// Anchor is the secret-free chain head mirrored in the OS keychain.
type Anchor struct {
	ChainID  string `json:"chain_id"`
	Sequence uint64 `json:"sequence"`
	Hash     string `json:"hash"`
}

var ErrAnchorNotFound = errors.New("permitmark: evidence anchor not found")

// AnchorStore is implemented by the native keychain adapter. Put must replace
// one anchor atomically; Get must return ErrAnchorNotFound when absent.
type AnchorStore interface {
	Get(context.Context, string) (Anchor, error)
	Put(context.Context, Anchor) error
}

// SeedProvider retrieves the 32-byte Ed25519 seed from the native keychain.
// Production implementations must never return a fixture seed.
type SeedProvider interface {
	SigningSeed(context.Context, string) ([]byte, error)
}

// Signer is the narrow signing boundary used by Store. SeedSigner is the
// production-shaped implementation backed by a SeedProvider.
type Signer interface {
	PublicKey(context.Context, string) (ed25519.PublicKey, error)
	SignHash(context.Context, string, [32]byte) ([]byte, error)
}

type SeedSigner struct {
	Provider SeedProvider
}

func (signer SeedSigner) PublicKey(ctx context.Context, chainID string) (ed25519.PublicKey, error) {
	seed, err := signer.seed(ctx, chainID)
	if err != nil {
		return nil, err
	}
	defer clear(seed)
	key := ed25519.NewKeyFromSeed(seed)
	publicKey := make([]byte, ed25519.PublicKeySize)
	copy(publicKey, key[ed25519.SeedSize:])
	clear(key)
	return ed25519.PublicKey(publicKey), nil
}

func (signer SeedSigner) SignHash(ctx context.Context, chainID string, hash [32]byte) ([]byte, error) {
	seed, err := signer.seed(ctx, chainID)
	if err != nil {
		return nil, err
	}
	defer clear(seed)
	key := ed25519.NewKeyFromSeed(seed)
	defer clear(key)
	signature := ed25519.Sign(key, hash[:])
	return signature, nil
}

func (signer SeedSigner) seed(ctx context.Context, chainID string) ([]byte, error) {
	if signer.Provider == nil {
		return nil, newFailure(FailureSigner, 0)
	}
	seed, err := signer.Provider.SigningSeed(ctx, chainID)
	if err != nil || len(seed) != ed25519.SeedSize {
		clear(seed)
		return nil, newFailure(FailureSigner, 0)
	}
	// The public compatibility-fixture seed is intentionally refused by the
	// production-shaped seed adapter even if a provider is misconfigured.
	if sha256.Sum256(seed) == fixtureSeedDigest {
		clear(seed)
		return nil, newFailure(FailureSigner, 0)
	}
	copyOfSeed := append([]byte(nil), seed...)
	clear(seed)
	return copyOfSeed, nil
}

var fixtureSeedDigest = [32]byte{
	0x63, 0x0d, 0xcd, 0x29, 0x66, 0xc4, 0x33, 0x66,
	0x91, 0x12, 0x54, 0x48, 0xbb, 0xb2, 0x5b, 0x4f,
	0xf4, 0x12, 0xa4, 0x9c, 0x73, 0x2d, 0xb2, 0xc8,
	0xab, 0xc1, 0xb8, 0x58, 0x1b, 0xd7, 0x10, 0xdd,
}
