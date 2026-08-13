// Command dogfoodevidence reads the production evidence chain through its
// verified read-only API and emits only sequence, UTC timestamp, and decision.
// It never emits task, session, agent, policy, rule, or managed-value names.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/lokomotifai/permitmark/internal/evidence"
	"github.com/lokomotifai/permitmark/internal/platform"
	"github.com/lokomotifai/permitmark/internal/secret"
)

const (
	maximumEnvelopeBytes    = 1 << 20
	evidenceTimestampLayout = "2006-01-02T15:04:05.000000000Z"
)

type nativeAnchorStore struct {
	manager *secret.Manager
}

func (store nativeAnchorStore) Get(ctx context.Context, chainID string) (evidence.Anchor, error) {
	anchor, err := store.manager.ReadAnchor(ctx, chainID)
	if errors.Is(err, secret.ErrNotFound) {
		return evidence.Anchor{}, evidence.ErrAnchorNotFound
	}
	if err != nil {
		return evidence.Anchor{}, err
	}
	return evidence.Anchor{ChainID: anchor.ChainID, Sequence: anchor.Sequence, Hash: anchor.Hash}, nil
}

func (nativeAnchorStore) Put(context.Context, evidence.Anchor) error {
	return errors.New("dogfoodevidence: read-only anchor adapter")
}

type recordObservation struct {
	Sequence  uint64 `json:"sequence"`
	Timestamp string `json:"timestamp"`
	Decision  string `json:"decision"`
}

type observation struct {
	SchemaVersion  int                 `json:"schema_version"`
	ChainID        string              `json:"chain_id"`
	RecordsChecked uint64              `json:"records_checked"`
	FinalSequence  uint64              `json:"final_sequence"`
	ChainHead      string              `json:"chain_head"`
	AnchorMatch    bool                `json:"anchor_match"`
	Records        []recordObservation `json:"records"`
}

type sanitizingWriter struct {
	pending []byte
	records []recordObservation
}

func (writer *sanitizingWriter) Write(data []byte) (int, error) {
	originalLength := len(data)
	if len(data) > cap(writer.pending)-len(writer.pending) {
		clear(writer.pending)
		return 0, errors.New("dogfoodevidence: oversized envelope")
	}
	writer.pending = append(writer.pending, data...)
	for {
		newline := bytes.IndexByte(writer.pending, '\n')
		if newline < 0 {
			if len(writer.pending) > maximumEnvelopeBytes {
				clear(writer.pending)
				return 0, errors.New("dogfoodevidence: oversized envelope")
			}
			return originalLength, nil
		}
		line := writer.pending[:newline]
		if len(line) == 0 || len(line) > maximumEnvelopeBytes {
			clear(writer.pending)
			return 0, errors.New("dogfoodevidence: invalid envelope length")
		}
		var record recordObservation
		if err := json.Unmarshal(line, &record); err != nil || record.Sequence == 0 || !validDecision(record.Decision) || !canonicalUTC(record.Timestamp) {
			clear(writer.pending)
			return 0, errors.New("dogfoodevidence: invalid sanitized record")
		}
		writer.records = append(writer.records, record)
		remaining := writer.pending[newline+1:]
		copy(writer.pending, remaining)
		clear(writer.pending[len(remaining):])
		writer.pending = writer.pending[:len(remaining)]
	}
}

func main() {
	if len(os.Args) != 1 {
		fatal(errors.New("dogfoodevidence: no arguments accepted"))
	}
	paths, err := platform.ProductionPaths()
	if err != nil {
		fatal(errors.New("dogfoodevidence: production paths unavailable"))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	manager := secret.NewNative(paths.Catalog)
	store, err := evidence.OpenReadOnly(ctx, paths.EvidenceDB, nativeAnchorStore{manager: manager}, 5*time.Second)
	if err != nil {
		fatal(errors.New("dogfoodevidence: evidence unavailable"))
	}
	defer func() { _ = store.Close() }()
	verified, err := store.Verify(ctx)
	if err != nil {
		fatal(errors.New("dogfoodevidence: verification failed"))
	}
	writer := &sanitizingWriter{pending: make([]byte, 0, maximumEnvelopeBytes+1)}
	defer clear(writer.pending)
	if err := store.Export(ctx, writer); err != nil || len(writer.pending) != 0 || uint64(len(writer.records)) != verified.FinalSequence {
		fatal(errors.New("dogfoodevidence: sanitized export failed"))
	}
	result := observation{
		SchemaVersion:  1,
		ChainID:        verified.ChainID,
		RecordsChecked: verified.RecordsChecked,
		FinalSequence:  verified.FinalSequence,
		ChainHead:      verified.ChainHead,
		AnchorMatch:    verified.AnchorMatch,
		Records:        writer.records,
	}
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(result); err != nil {
		fatal(errors.New("dogfoodevidence: output unavailable"))
	}
}

func validDecision(value string) bool {
	return value == "allow" || value == "ask" || value == "deny"
}

func canonicalUTC(value string) bool {
	_, err := time.Parse(evidenceTimestampLayout, value)
	return err == nil
}

func fatal(err error) {
	_, _ = fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
