//go:build !windows

package integration_test

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/lokomotifai/permitmark/internal/evidence"
	"github.com/lokomotifai/permitmark/internal/execbroker"
)

const concurrentChainID = "018f1000-0000-7000-8000-000000000001"

type concurrentSigner struct{ private ed25519.PrivateKey }

func (signer concurrentSigner) PublicKey(context.Context, string) (ed25519.PublicKey, error) {
	public := signer.private.Public().(ed25519.PublicKey)
	return append(ed25519.PublicKey(nil), public...), nil
}
func (signer concurrentSigner) SignHash(_ context.Context, _ string, hash [32]byte) ([]byte, error) {
	return ed25519.Sign(signer.private, hash[:]), nil
}

type concurrentAnchor struct {
	mu    sync.Mutex
	value evidence.Anchor
}

func (anchor *concurrentAnchor) Get(_ context.Context, chainID string) (evidence.Anchor, error) {
	anchor.mu.Lock()
	defer anchor.mu.Unlock()
	if anchor.value.ChainID != chainID {
		return evidence.Anchor{}, evidence.ErrAnchorNotFound
	}
	return anchor.value, nil
}
func (anchor *concurrentAnchor) Put(_ context.Context, value evidence.Anchor) error {
	anchor.mu.Lock()
	defer anchor.mu.Unlock()
	anchor.value = value
	return nil
}

func TestINV009ConcurrentHookChain(t *testing.T) {
	root := shortTemp(t, "pm-inv009-")
	project := filepath.Join(root, "project")
	policyDirectory := filepath.Join(project, ".permitmark")
	if err := os.MkdirAll(policyDirectory, 0o700); err != nil {
		t.Fatal(err)
	}
	policyPath := filepath.Join(policyDirectory, "policy.yaml")
	policyText := []byte("version: 1\ndefault: deny\nrules:\n  - id: concurrent-allow\n    command: 'printf *'\n    secrets: [ALPHA_SECRET]\n    decision: allow\n    reason: Synthetic concurrent chain.\n")
	if err := os.WriteFile(policyPath, policyText, 0o600); err != nil {
		t.Fatal(err)
	}
	seed := bytes.Repeat([]byte{0x72}, ed25519.SeedSize)
	anchors := &concurrentAnchor{}
	evidenceStore, err := evidence.Open(context.Background(), filepath.Join(root, "evidence.db"), evidence.Config{ChainID: concurrentChainID, Signer: concurrentSigner{private: ed25519.NewKeyFromSeed(seed)}, Anchors: anchors, Random: rand.Reader, BusyTimeout: time.Second, MaxRetries: 16})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = evidenceStore.Close() }()
	runtimeStore, err := execbroker.OpenRuntime(context.Background(), filepath.Join(root, "runtime.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = runtimeStore.Close() }()
	broker, err := execbroker.New(execbroker.BrokerConfig{Runtime: runtimeStore, Evidence: evidenceStore, Policies: execbroker.OSFilePolicyLoader{}, Random: rand.Reader})
	if err != nil {
		t.Fatal(err)
	}

	const unique = 100
	const duplicates = 2
	var wait sync.WaitGroup
	errorsChannel := make(chan error, unique*duplicates)
	tickets := make(chan string, unique*duplicates)
	start := make(chan struct{})
	for index := range unique {
		for range duplicates {
			index := index
			wait.Add(1)
			go func() {
				defer wait.Done()
				<-start
				response, requestErr := broker.EvaluateAndIssue(context.Background(), execbroker.EvaluateRequest{Agent: "claude-code", Session: "inv009-session", Task: fmt.Sprintf("inv009-task-%03d", index), WorkingDir: project, OriginalCommand: `printf '%s' {{pm:ALPHA_SECRET}}`})
				if requestErr != nil {
					requestErr = fmt.Errorf("task-%03d: %w", index, requestErr)
				}
				errorsChannel <- requestErr
				tickets <- response.TicketID
			}()
		}
	}
	close(start)
	wait.Wait()
	close(errorsChannel)
	close(tickets)
	for requestErr := range errorsChannel {
		if requestErr != nil {
			t.Fatal(requestErr)
		}
	}
	uniqueTickets := make(map[string]struct{})
	for ticket := range tickets {
		if ticket == "" {
			t.Fatal("missing ticket")
		}
		uniqueTickets[ticket] = struct{}{}
	}
	if len(uniqueTickets) != unique {
		t.Fatalf("unique tickets=%d", len(uniqueTickets))
	}
	verification, err := evidenceStore.Verify(context.Background())
	if err != nil || !verification.AnchorMatch || verification.FinalSequence != unique || verification.RecordsChecked != unique {
		t.Fatalf("verification=%#v err=%v", verification, err)
	}
}
