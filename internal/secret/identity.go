package secret

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"io"
	"strings"
	"time"
)

const anchorSchemaVersion = 1

type Identity struct {
	ChainID   string
	PublicKey []byte
}

type Anchor struct {
	ChainID  string
	Sequence uint64
	Hash     string
}

type anchorDocument struct {
	SchemaVersion int    `json:"schema_version"`
	ChainID       string `json:"chain_id"`
	Sequence      uint64 `json:"sequence"`
	Hash          string `json:"hash"`
}

func signingAccount(chainID string) string { return "signing/" + chainID }
func anchorAccount(chainID string) string  { return "anchor/" + chainID }

// CreateIdentity generates and stores a 32-byte Ed25519 seed and a secret-free
// genesis anchor. The seed is zeroed and never returned.
func (manager *Manager) CreateIdentity(ctx context.Context, random io.Reader, timestamp time.Time) (Identity, error) {
	chainID, err := NewChainID(timestamp, random)
	if err != nil {
		return Identity{}, err
	}
	seed := make([]byte, ed25519.SeedSize)
	if _, err := io.ReadFull(random, seed); err != nil {
		Zero(seed)
		return Identity{}, newError(CodeUnavailable, "random", "")
	}
	privateKey := ed25519.NewKeyFromSeed(seed)
	publicKey := make([]byte, ed25519.PublicKeySize)
	copy(publicKey, privateKey[ed25519.SeedSize:])
	Zero(privateKey)
	if err := manager.store.Set(ctx, Service, signingAccount(chainID), seed); err != nil {
		Zero(seed)
		Zero(publicKey)
		return Identity{}, err
	}
	Zero(seed)
	genesis := Anchor{ChainID: chainID, Hash: strings.Repeat("0", 64)}
	if err := manager.WriteAnchor(ctx, genesis); err != nil {
		_ = manager.store.Delete(context.WithoutCancel(ctx), Service, signingAccount(chainID))
		Zero(publicKey)
		return Identity{}, err
	}
	return Identity{ChainID: chainID, PublicKey: publicKey}, nil
}

func (manager *Manager) NewIdentity(ctx context.Context) (Identity, error) {
	return manager.CreateIdentity(ctx, rand.Reader, manager.now().UTC())
}

// DeleteIdentity removes the two explicitly named identity accounts. It is
// used for abandoned initialization recovery and native-test cleanup.
func (manager *Manager) DeleteIdentity(ctx context.Context, chainID string) error {
	if !validChainID(chainID) {
		return newError(CodeInvalidInput, "identity", "")
	}
	anchorErr := manager.store.Delete(ctx, Service, anchorAccount(chainID))
	seedErr := manager.store.Delete(ctx, Service, signingAccount(chainID))
	if anchorErr != nil {
		return anchorErr
	}
	return seedErr
}

// SignHash signs one raw SHA-256 hash. No method returns a seed or private key.
func (manager *Manager) SignHash(ctx context.Context, chainID string, hash []byte) ([]byte, error) {
	if !validChainID(chainID) || len(hash) != 32 {
		return nil, newError(CodeInvalidInput, "sign", "")
	}
	seed, err := manager.store.Get(ctx, Service, signingAccount(chainID))
	if err != nil {
		return nil, err
	}
	defer Zero(seed)
	if len(seed) != ed25519.SeedSize {
		return nil, newError(CodeCorrupt, "signing-seed", "")
	}
	privateKey := ed25519.NewKeyFromSeed(seed)
	defer Zero(privateKey)
	return ed25519.Sign(privateKey, hash), nil
}

func (manager *Manager) PublicKey(ctx context.Context, chainID string) ([]byte, error) {
	if !validChainID(chainID) {
		return nil, newError(CodeInvalidInput, "public-key", "")
	}
	seed, err := manager.store.Get(ctx, Service, signingAccount(chainID))
	if err != nil {
		return nil, err
	}
	defer Zero(seed)
	if len(seed) != ed25519.SeedSize {
		return nil, newError(CodeCorrupt, "signing-seed", "")
	}
	privateKey := ed25519.NewKeyFromSeed(seed)
	defer Zero(privateKey)
	publicKey := make([]byte, ed25519.PublicKeySize)
	copy(publicKey, privateKey[ed25519.SeedSize:])
	return publicKey, nil
}

func (manager *Manager) WriteAnchor(ctx context.Context, anchor Anchor) error {
	if err := validateAnchor(anchor); err != nil {
		return err
	}
	document := anchorDocument{
		SchemaVersion: anchorSchemaVersion,
		ChainID:       anchor.ChainID,
		Sequence:      anchor.Sequence,
		Hash:          anchor.Hash,
	}
	data, err := json.Marshal(document)
	if err != nil {
		return newError(CodeCorrupt, "anchor-encode", "")
	}
	defer Zero(data)
	return manager.store.Set(ctx, Service, anchorAccount(anchor.ChainID), data)
}

func (manager *Manager) ReadAnchor(ctx context.Context, chainID string) (Anchor, error) {
	if !validChainID(chainID) {
		return Anchor{}, newError(CodeInvalidInput, "anchor", "")
	}
	data, err := manager.store.Get(ctx, Service, anchorAccount(chainID))
	if err != nil {
		return Anchor{}, err
	}
	defer Zero(data)
	if err := rejectDuplicateJSONNames(data); err != nil {
		return Anchor{}, newError(CodeCorrupt, "anchor", "")
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var document anchorDocument
	if err := decoder.Decode(&document); err != nil || requireJSONEOF(decoder) != nil || document.SchemaVersion != anchorSchemaVersion {
		return Anchor{}, newError(CodeCorrupt, "anchor", "")
	}
	anchor := Anchor{ChainID: document.ChainID, Sequence: document.Sequence, Hash: document.Hash}
	if document.ChainID != chainID {
		return Anchor{}, newError(CodeCorrupt, "anchor", "")
	}
	if err := validateAnchor(anchor); err != nil {
		return Anchor{}, newError(CodeCorrupt, "anchor", "")
	}
	return anchor, nil
}

func validateAnchor(anchor Anchor) error {
	if !validChainID(anchor.ChainID) || len(anchor.Hash) != 64 {
		return newError(CodeInvalidInput, "anchor", "")
	}
	decoded, err := hex.DecodeString(anchor.Hash)
	if err != nil || hex.EncodeToString(decoded) != anchor.Hash {
		return newError(CodeInvalidInput, "anchor", "")
	}
	if anchor.Sequence == 0 && anchor.Hash != strings.Repeat("0", 64) {
		return newError(CodeInvalidInput, "anchor", "")
	}
	if anchor.Sequence > 0 && anchor.Hash == strings.Repeat("0", 64) {
		return newError(CodeInvalidInput, "anchor", "")
	}
	return nil
}

func NewChainID(timestamp time.Time, random io.Reader) (string, error) {
	if timestamp.Location() != time.UTC || timestamp.UnixMilli() < 0 || timestamp.UnixMilli() >= 1<<48 {
		return "", newError(CodeInvalidInput, "chain-time", "")
	}
	var identifier [16]byte
	milliseconds := uint64(timestamp.UnixMilli())
	identifier[0] = byte(milliseconds >> 40)
	identifier[1] = byte(milliseconds >> 32)
	identifier[2] = byte(milliseconds >> 24)
	identifier[3] = byte(milliseconds >> 16)
	identifier[4] = byte(milliseconds >> 8)
	identifier[5] = byte(milliseconds)
	if _, err := io.ReadFull(random, identifier[6:]); err != nil {
		return "", newError(CodeUnavailable, "random", "")
	}
	identifier[6] = (identifier[6] & 0x0f) | 0x70
	identifier[8] = (identifier[8] & 0x3f) | 0x80
	encoded := hex.EncodeToString(identifier[:])
	return encoded[:8] + "-" + encoded[8:12] + "-" + encoded[12:16] + "-" + encoded[16:20] + "-" + encoded[20:], nil
}

func validChainID(chainID string) bool {
	if len(chainID) != 36 || chainID[8] != '-' || chainID[13] != '-' || chainID[18] != '-' || chainID[23] != '-' || chainID[14] != '7' {
		return false
	}
	if chainID[19] != '8' && chainID[19] != '9' && chainID[19] != 'a' && chainID[19] != 'b' {
		return false
	}
	compact := strings.ReplaceAll(chainID, "-", "")
	decoded, err := hex.DecodeString(compact)
	return err == nil && len(decoded) == 16 && hex.EncodeToString(decoded) == compact
}

// UUIDv7UnixMilli extracts the timestamp for tests and diagnostics without
// exposing any key material.
func UUIDv7UnixMilli(chainID string) (int64, error) {
	if !validChainID(chainID) {
		return 0, newError(CodeInvalidInput, "chain-id", "")
	}
	compact := strings.ReplaceAll(chainID, "-", "")
	decoded, _ := hex.DecodeString(compact)
	var field [8]byte
	copy(field[2:], decoded[:6])
	return int64(binary.BigEndian.Uint64(field[:])), nil
}
