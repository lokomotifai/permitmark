package execbroker

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/lokomotifai/permitmark/internal/core"
	"github.com/lokomotifai/permitmark/internal/evidence"
	"github.com/lokomotifai/permitmark/internal/policy"
	"github.com/lokomotifai/permitmark/test/fixtures"
)

type memoryPolicyLoader struct {
	document   policy.Document
	confirmErr error
}

func (loader memoryPolicyLoader) Load(context.Context, string, string) (policy.Document, error) {
	return loader.document, nil
}
func (loader memoryPolicyLoader) Confirm(context.Context, policy.Document) error {
	return loader.confirmErr
}

type memoryEvidence struct {
	mu        sync.Mutex
	records   map[string]evidence.EvidenceInput
	failName  string
	verifyErr error
}

func (store *memoryEvidence) Append(_ context.Context, input evidence.EvidenceInput) (evidence.EvidenceRecord, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if input.SecretName == store.failName {
		return evidence.EvidenceRecord{}, errors.New("synthetic evidence failure")
	}
	if existing, ok := store.records[input.RequestKey]; ok {
		if existing != input {
			return evidence.EvidenceRecord{}, errors.New("duplicate mismatch")
		}
	} else {
		store.records[input.RequestKey] = input
	}
	return evidence.EvidenceRecord{RequestKey: input.RequestKey, Agent: input.Agent, Session: input.Session, Task: input.Task, PolicyDigest: input.PolicyDigest, PolicyRule: input.PolicyRule, SecretName: input.SecretName, Decision: input.Decision}, nil
}
func (store *memoryEvidence) Verify(context.Context) (evidence.VerificationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if store.verifyErr != nil {
		return evidence.VerificationResult{}, store.verifyErr
	}
	return evidence.VerificationResult{SchemaVersion: 1, FinalSequence: uint64(len(store.records)), ChainHead: evidence.GenesisHash, AnchorMatch: true}, nil
}

func TestTypedHealthAndReadinessDependencies(t *testing.T) {
	broker, _, evidenceStore, request := newTestBroker(t)
	ready := broker.Ready(context.Background(), ReadyRequest{WorkingDir: request.WorkingDir})
	if !ready.Ready || !ready.Integrity || len(ready.Components) < 3 {
		t.Fatalf("readiness=%#v", ready)
	}
	for _, component := range ready.Components {
		if component.Name == "" || component.Status != "ready" || component.Code != "ok" {
			t.Fatalf("component=%#v", component)
		}
	}
	evidenceStore.verifyErr = ErrEvidenceUnavailable
	blocked := broker.Ready(context.Background(), ReadyRequest{WorkingDir: request.WorkingDir})
	if blocked.Ready || blocked.Integrity {
		t.Fatalf("blocked readiness=%#v", blocked)
	}
	foundBlocked := false
	for _, component := range blocked.Components {
		if component.Name == "evidence_anchor_signing" && component.Status == "blocked" && component.Code == "evidence" {
			foundBlocked = true
		}
	}
	if !foundBlocked {
		t.Fatalf("typed evidence dependency missing: %#v", blocked.Components)
	}
}
func (store *memoryEvidence) count() int {
	store.mu.Lock()
	defer store.mu.Unlock()
	return len(store.records)
}

func TestEvidenceFailureIssuesNoTicket(t *testing.T) {
	broker, runtimeStore, evidenceStore, request := newTestBroker(t)
	evidenceStore.failName = "BETA_SECRET"
	if _, err := broker.EvaluateAndIssue(context.Background(), request); !errors.Is(err, ErrEvidenceUnavailable) {
		t.Fatalf("EvaluateAndIssue=%v", err)
	}
	validated, _ := validateEvaluateRequest(request)
	delivery := newDeliveryKey(validated.agent, validated.session, validated.task)
	if _, found, err := runtimeStore.LookupResult(context.Background(), delivery); err != nil || found {
		t.Fatalf("ticket/result existed before all evidence committed: found=%v err=%v", found, err)
	}
	if evidenceStore.count() != 1 {
		t.Fatalf("committed evidence=%d want=1", evidenceStore.count())
	}
}

func TestDuplicateDeliveryEvidenceCardinalityAndTicketSingleUse(t *testing.T) {
	broker, _, evidenceStore, request := newTestBroker(t)
	const requests = 100
	responses := make(chan EvaluateResponse, requests)
	failures := make(chan error, requests)
	var wait sync.WaitGroup
	for range requests {
		wait.Add(1)
		go func() {
			defer wait.Done()
			response, err := broker.EvaluateAndIssue(context.Background(), request)
			responses <- response
			failures <- err
		}()
	}
	wait.Wait()
	close(responses)
	close(failures)
	for err := range failures {
		if err != nil {
			t.Fatal(err)
		}
	}
	var ticketID string
	duplicates := 0
	for response := range responses {
		if ticketID == "" {
			ticketID = response.TicketID
		}
		if response.TicketID != ticketID || response.Decision != "allow" {
			t.Fatalf("response=%#v", response)
		}
		if response.Duplicate {
			duplicates++
		}
	}
	if duplicates != requests-1 {
		t.Fatalf("duplicates=%d want=%d", duplicates, requests-1)
	}
	if evidenceStore.count() != 2 {
		t.Fatalf("evidence records=%d want=2", evidenceStore.count())
	}

	claims := make(chan error, requests)
	successes := make(chan Ticket, requests)
	for index := range requests {
		wait.Add(1)
		go func(index int) {
			defer wait.Done()
			ticket, err := broker.Claim(context.Background(), ticketID, int64(1000+index), "start-nonce")
			claims <- err
			if err == nil {
				successes <- ticket
			}
		}(index)
	}
	wait.Wait()
	close(claims)
	close(successes)
	successCount := 0
	for err := range claims {
		if err == nil {
			successCount++
			continue
		}
		if !errors.Is(err, ErrTicketClaimed) {
			t.Errorf("claim error=%v", err)
		}
	}
	if successCount != 1 {
		t.Fatalf("successful claims=%d", successCount)
	}
}

func TestRestartBetweenIssueAndClaimAndOrphanNeverReclaims(t *testing.T) {
	broker, runtimeStore, evidenceStore, request := newTestBroker(t)
	path := runtimeStore.path
	issued, err := broker.EvaluateAndIssue(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if closeErr := runtimeStore.Close(); closeErr != nil {
		t.Fatal(closeErr)
	}
	reopened, err := OpenRuntimeWithConfig(context.Background(), path, RuntimeConfig{Clock: func() time.Time { return testNow }})
	if err != nil {
		t.Fatal(err)
	}
	restarted := newBrokerWithStore(t, reopened, evidenceStore)
	if _, claimErr := restarted.Claim(context.Background(), issued.TicketID, 2001, "restart-nonce"); claimErr != nil {
		t.Fatalf("claim issued after restart: %v", claimErr)
	}
	if closeErr := reopened.Close(); closeErr != nil {
		t.Fatal(closeErr)
	}
	reopenedAgain, err := OpenRuntimeWithConfig(context.Background(), path, RuntimeConfig{Clock: func() time.Time { return testNow }})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = reopenedAgain.Close() })
	restartedAgain := newBrokerWithStore(t, reopenedAgain, evidenceStore)
	if _, err := restartedAgain.Claim(context.Background(), issued.TicketID, 2002, "second-restart"); !errors.Is(err, ErrTicketClaimed) {
		t.Fatalf("orphan re-claim=%v", err)
	}
}

func TestClaimDependencyFailureDoesNotConsumeTicket(t *testing.T) {
	broker, _, evidenceStore, request := newTestBroker(t)
	issued, err := broker.EvaluateAndIssue(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	evidenceStore.verifyErr = ErrEvidenceUnavailable
	if _, err := broker.Claim(context.Background(), issued.TicketID, 2101, "blocked-claim"); !errors.Is(err, ErrEvidenceUnavailable) {
		t.Fatalf("blocked claim=%v", err)
	}
	evidenceStore.verifyErr = nil
	if _, err := broker.Claim(context.Background(), issued.TicketID, 2102, "recovered-claim"); err != nil {
		t.Fatalf("ticket consumed before dependencies recovered: %v", err)
	}
}

func TestRuntimeExpiryCleanupAndNoPersistedSyntheticValue(t *testing.T) {
	broker, runtimeStore, _, request := newTestBroker(t)
	issued, err := broker.EvaluateAndIssue(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if _, expireErr := runtimeStore.Expire(context.Background(), testNow.Add(DefaultTicketTTL+time.Second)); expireErr != nil {
		t.Fatal(expireErr)
	}
	if _, claimErr := broker.Claim(context.Background(), issued.TicketID, 3001, "expired-nonce"); !errors.Is(claimErr, ErrTicketClaimed) && !errors.Is(claimErr, ErrTicketExpired) {
		t.Fatalf("expired claim=%v", claimErr)
	}
	if _, cleanupErr := runtimeStore.Cleanup(context.Background(), testNow.Add(DefaultTerminalRetention)); cleanupErr != nil {
		t.Fatal(cleanupErr)
	}

	value := fixtures.SyntheticValue("wp05-runtime-byte-scan")
	patterns := [][]byte{value, []byte(base64.StdEncoding.EncodeToString(value)), []byte(base64.RawStdEncoding.EncodeToString(value)), []byte(base64.URLEncoding.EncodeToString(value)), []byte(base64.RawURLEncoding.EncodeToString(value))}
	assertNoFixturePatterns(t, []string{runtimeStore.path, runtimeStore.path + "-wal", runtimeStore.path + "-shm"}, patterns)
	workingDirectory, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	repositoryRoot := filepath.Clean(filepath.Join(workingDirectory, "..", ".."))
	scanRoots := []string{filepath.Join(repositoryRoot, "artifacts")}
	if buildCache := os.Getenv("GOCACHE"); filepath.IsAbs(buildCache) {
		scanRoots = append(scanRoots, buildCache)
	}
	if entries, readErr := os.ReadDir(os.TempDir()); readErr == nil {
		for _, entry := range entries {
			if entry.IsDir() && (strings.HasPrefix(entry.Name(), "permitmark-wp05") || strings.HasPrefix(entry.Name(), "pm-")) {
				scanRoots = append(scanRoots, filepath.Join(os.TempDir(), entry.Name()))
			}
		}
	}
	for _, root := range scanRoots {
		var paths []string
		walkErr := filepath.WalkDir(root, func(path string, entry os.DirEntry, entryErr error) error {
			if errors.Is(entryErr, os.ErrNotExist) {
				return nil
			}
			if entryErr != nil {
				return entryErr
			}
			if entry.Type().IsRegular() {
				paths = append(paths, path)
			}
			return nil
		})
		if walkErr != nil && !errors.Is(walkErr, os.ErrNotExist) {
			t.Fatal(walkErr)
		}
		assertNoFixturePatterns(t, paths, patterns)
	}
}

func assertNoFixturePatterns(t *testing.T, paths []string, patterns [][]byte) {
	t.Helper()
	for _, path := range paths {
		data, readErr := os.ReadFile(path)
		if errors.Is(readErr, os.ErrNotExist) {
			continue
		}
		if readErr != nil {
			t.Fatal(readErr)
		}
		for _, pattern := range patterns {
			if bytes.Contains(data, pattern) {
				t.Fatalf("managed fixture representation in %s", filepath.Base(path))
			}
		}
	}
}

func TestBrokerKillMatrix(t *testing.T) {
	t.Run("issued_unclaimed", func(t *testing.T) {
		broker, store, evidenceStore, request := newTestBroker(t)
		issued, err := broker.EvaluateAndIssue(context.Background(), request)
		if err != nil {
			t.Fatal(err)
		}
		path := store.path
		_ = store.Close()
		reopened, err := OpenRuntimeWithConfig(context.Background(), path, RuntimeConfig{Clock: func() time.Time { return testNow }})
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = reopened.Close() }()
		restarted := newBrokerWithStore(t, reopened, evidenceStore)
		if _, err := restarted.Claim(context.Background(), issued.TicketID, 7001, "matrix-issued"); err != nil {
			t.Fatal(err)
		}
		t.Log("KILL-MATRIX state=issued_unclaimed recovery=claim_once")
	})
	t.Run("claimed", func(t *testing.T) {
		broker, store, evidenceStore, request := newTestBroker(t)
		issued, err := broker.EvaluateAndIssue(context.Background(), request)
		if err != nil {
			t.Fatal(err)
		}
		if _, claimErr := broker.Claim(context.Background(), issued.TicketID, 7002, "matrix-claimed"); claimErr != nil {
			t.Fatal(claimErr)
		}
		path := store.path
		_ = store.Close()
		reopened, err := OpenRuntimeWithConfig(context.Background(), path, RuntimeConfig{Clock: func() time.Time { return testNow }})
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = reopened.Close() }()
		restarted := newBrokerWithStore(t, reopened, evidenceStore)
		if _, err := restarted.Claim(context.Background(), issued.TicketID, 7003, "matrix-reclaim"); !errors.Is(err, ErrTicketClaimed) {
			t.Fatalf("reclaim=%v", err)
		}
		t.Log("KILL-MATRIX state=claimed recovery=orphaned_nonclaimable")
	})
	t.Run("expired_unclaimed", func(t *testing.T) {
		broker, store, _, request := newTestBroker(t)
		issued, err := broker.EvaluateAndIssue(context.Background(), request)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := store.Expire(context.Background(), testNow.Add(DefaultTicketTTL+time.Second)); err != nil {
			t.Fatal(err)
		}
		if _, err := broker.Claim(context.Background(), issued.TicketID, 7004, "matrix-expired"); !errors.Is(err, ErrTicketClaimed) && !errors.Is(err, ErrTicketExpired) {
			t.Fatalf("expired=%v", err)
		}
		t.Log("KILL-MATRIX state=expired_unclaimed recovery=terminal_nonclaimable")
	})
	t.Run("completed", func(t *testing.T) {
		broker, store, _, request := newTestBroker(t)
		issued, err := broker.EvaluateAndIssue(context.Background(), request)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := broker.Claim(context.Background(), issued.TicketID, 7005, "matrix-complete"); err != nil {
			t.Fatal(err)
		}
		if err := store.Complete(context.Background(), issued.TicketID, StateCompleted, "", testNow); err != nil {
			t.Fatal(err)
		}
		if _, err := broker.Claim(context.Background(), issued.TicketID, 7006, "matrix-completed-reclaim"); !errors.Is(err, ErrTicketClaimed) {
			t.Fatalf("completed reclaim=%v", err)
		}
		t.Log("KILL-MATRIX state=completed recovery=terminal_nonclaimable")
	})
	t.Run("evidence_blocked", func(t *testing.T) {
		broker, store, evidenceStore, request := newTestBroker(t)
		evidenceStore.failName = "BETA_SECRET"
		if _, err := broker.EvaluateAndIssue(context.Background(), request); !errors.Is(err, ErrEvidenceUnavailable) {
			t.Fatalf("evidence failure=%v", err)
		}
		validated, _ := validateEvaluateRequest(request)
		if _, found, err := store.LookupResult(context.Background(), newDeliveryKey(validated.agent, validated.session, validated.task)); err != nil || found {
			t.Fatalf("result found=%v err=%v", found, err)
		}
		t.Log("KILL-MATRIX state=evidence_blocked recovery=no_ticket_retry_idempotent")
	})
}

var testNow = time.Date(2026, 8, 12, 18, 0, 0, 123456789, time.UTC)

func newTestBroker(t *testing.T) (*Broker, *RuntimeStore, *memoryEvidence, EvaluateRequest) {
	t.Helper()
	runtimePath := filepath.Join(t.TempDir(), "state", "runtime.db")
	store, err := OpenRuntimeWithConfig(context.Background(), runtimePath, RuntimeConfig{Clock: func() time.Time { return testNow }})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	evidenceStore := &memoryEvidence{records: make(map[string]evidence.EvidenceInput)}
	return newBrokerWithStore(t, store, evidenceStore), store, evidenceStore, EvaluateRequest{Agent: "claude-code", Session: "session-wp05", Task: "task-wp05", WorkingDir: t.TempDir(), OriginalCommand: "printf %s {{pm:ALPHA_SECRET}} {{pm:BETA_SECRET}}"}
}

func newBrokerWithStore(t *testing.T, store *RuntimeStore, evidenceStore *memoryEvidence) *Broker {
	t.Helper()
	content := []byte("version: 1\ndefault: deny\nrules:\n  - id: wp05-allow\n    command: 'printf *'\n    secrets: [ALPHA_SECRET, BETA_SECRET]\n    decision: allow\n    reason: Synthetic WP-05 policy.\n")
	parsed, err := policy.ParseYAML(content)
	if err != nil {
		t.Fatal(err)
	}
	document := policy.Document{Policy: parsed, Path: "/synthetic/project/.permitmark/policy.yaml", Digest: core.DigestPolicy(content), Permissions: 0o600}
	broker, err := New(BrokerConfig{Runtime: store, Evidence: evidenceStore, Policies: memoryPolicyLoader{document: document}, Clock: func() time.Time { return testNow }, Random: bytes.NewReader(bytes.Repeat([]byte{0x42}, 16000)), TicketTTL: DefaultTicketTTL})
	if err != nil {
		t.Fatal(err)
	}
	return broker
}
