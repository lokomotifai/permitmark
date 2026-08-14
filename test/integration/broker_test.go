//go:build !windows

package integration_test

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/lokomotifai/permitmark/internal/core"
	"github.com/lokomotifai/permitmark/internal/evidence"
	"github.com/lokomotifai/permitmark/internal/execbroker"
	"github.com/lokomotifai/permitmark/internal/ipc"
	"github.com/lokomotifai/permitmark/internal/policy"
	_ "modernc.org/sqlite"
)

func TestBrokerAutoStartSingleInstance(t *testing.T) {
	root := shortTemp(t, "pm-process-")
	endpoint := filepath.Join(root, "broker.sock")
	lockPath := filepath.Join(root, "startup.lock")
	marker := filepath.Join(root, "starts")
	var starts atomic.Int64
	var commandMu sync.Mutex
	var command *exec.Cmd
	start := func() error {
		starts.Add(1)
		created := exec.Command(os.Args[0], "-test.run=^TestBrokerProcessHelper$", "--", endpoint, marker)
		if err := created.Start(); err != nil {
			return err
		}
		commandMu.Lock()
		command = created
		commandMu.Unlock()
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	var wait sync.WaitGroup
	failures := make(chan error, 100)
	for range 100 {
		wait.Add(1)
		go func() {
			defer wait.Done()
			failures <- ipc.EnsureRunning(ctx, endpoint, lockPath, start, execbroker.HealthProbe)
		}()
	}
	wait.Wait()
	close(failures)
	for err := range failures {
		if err != nil {
			t.Fatal(err)
		}
	}
	if starts.Load() != 1 {
		t.Fatalf("process starts=%d want=1", starts.Load())
	}
	data, err := os.ReadFile(marker)
	if err != nil || bytes.Count(data, []byte("started\n")) != 1 {
		t.Fatalf("start marker=%q err=%v", data, err)
	}
	commandMu.Lock()
	first := command
	commandMu.Unlock()
	if err := first.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = first.Wait()
	if err := ipc.EnsureRunning(ctx, endpoint, lockPath, start, execbroker.HealthProbe); err != nil {
		t.Fatalf("stale recovery after kill: %v", err)
	}
	if starts.Load() != 2 {
		t.Fatalf("restart count=%d want=2", starts.Load())
	}
	shutdownProcessBroker(t, endpoint)
	commandMu.Lock()
	second := command
	commandMu.Unlock()
	if err := second.Wait(); err != nil {
		t.Fatalf("clean helper shutdown: %v", err)
	}
}

func TestBrokerDetachedReadiness(t *testing.T) {
	root := shortTemp(t, "pm-detached-")
	endpoint := filepath.Join(root, "broker.sock")
	marker := filepath.Join(root, "starts")
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	start := func() error {
		return ipc.StartDetached(os.Args[0], "-test.run=^TestBrokerProcessHelper$", "--", endpoint, marker)
	}
	if err := ipc.EnsureRunning(ctx, endpoint, filepath.Join(root, "startup.lock"), start, execbroker.HealthProbe); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(marker)
	if err != nil || bytes.Count(data, []byte("started\n")) != 1 {
		t.Fatalf("detached marker=%q err=%v", data, err)
	}
	shutdownProcessBroker(t, endpoint)
	for {
		_, statErr := os.Lstat(endpoint)
		if errors.Is(statErr, os.ErrNotExist) {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatal("detached broker did not shut down cleanly")
		case <-time.After(10 * time.Millisecond):
		}
	}
}

func TestBrokerProcessHelper(t *testing.T) {
	separator := -1
	for index, arg := range os.Args {
		if arg == "--" {
			separator = index
			break
		}
	}
	if separator < 0 || len(os.Args) != separator+3 {
		return
	}
	endpoint, marker := os.Args[separator+1], os.Args[separator+2]
	file, err := os.OpenFile(marker, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if _, writeErr := file.WriteString("started\n"); writeErr != nil {
		t.Fatal(writeErr)
	}
	_ = file.Close()
	listener, err := ipc.Listen(endpoint)
	if err != nil {
		t.Fatal(err)
	}
	var server *ipc.Server
	handler := ipc.HandlerFunc(func(_ context.Context, request ipc.Request) ipc.Response {
		switch request.Method {
		case execbroker.MethodHealth:
			response, _ := ipc.NewResponse(request, execbroker.HealthResponse{Status: "live", ProtocolVersion: ipc.ProtocolVersion, PID: os.Getpid(), StartNonce: "helper-nonce", Target: runtime.GOOS + "/" + runtime.GOARCH})
			return response
		case execbroker.MethodShutdownTest:
			response, _ := ipc.NewResponse(request, struct{}{})
			go func() { _ = server.Close() }()
			return response
		default:
			return ipc.ErrorResponse(request, "unsupported")
		}
	})
	server, err = ipc.NewServer(listener, handler)
	if err != nil {
		t.Fatal(err)
	}
	if err := server.Serve(); err != nil {
		t.Fatal(err)
	}
}

func TestPeerIdentity(t *testing.T) {
	endpoint := filepath.Join(shortTemp(t, "pm-peer-"), "broker.sock")
	listener, err := ipc.Listen(endpoint)
	if err != nil {
		t.Fatal(err)
	}
	server, _ := ipc.NewServer(listener, ipc.HandlerFunc(func(_ context.Context, request ipc.Request) ipc.Response {
		response, _ := ipc.NewResponse(request, struct {
			Authenticated bool `json:"authenticated"`
		}{true})
		return response
	}))
	done := make(chan error, 1)
	go func() { done <- server.Serve() }()
	request, _ := ipc.NewRequest("peer-observation", "peer", struct{}{})
	var response struct {
		Authenticated bool `json:"authenticated"`
	}
	if err := ipc.NewClient(endpoint).Call(context.Background(), request, &response); err != nil || !response.Authenticated {
		t.Fatalf("authenticated peer=%#v err=%v", response, err)
	}
	_ = server.Close()
	<-done
}

func TestTicketSingleUse(t *testing.T) {
	environment := newBrokerEnvironment(t, "")
	defer environment.close()
	issued := evaluateIPC(t, environment.endpoint, environment.request)
	const contenders = 50
	var successes atomic.Int64
	var wait sync.WaitGroup
	for index := range contenders {
		wait.Add(1)
		go func(index int) {
			defer wait.Done()
			request, _ := ipc.NewRequest("claim-"+decimal(index), execbroker.MethodClaim, execbroker.ClaimRequest{TicketID: issued.TicketID, OwnerPID: int64(5000 + index), OwnerStartNonce: "integration-nonce"})
			var response execbroker.ClaimResponse
			err := ipc.NewClient(environment.endpoint).Call(context.Background(), request, &response)
			if err == nil {
				successes.Add(1)
				return
			}
			if code, ok := ipc.RemoteErrorCode(err); !ok || code != "ticket_claimed" {
				t.Errorf("claim=%v", err)
			}
		}(index)
	}
	wait.Wait()
	if successes.Load() != 1 {
		t.Fatalf("claims=%d want=1", successes.Load())
	}
}

func TestDuplicateDelivery(t *testing.T) {
	environment := newBrokerEnvironment(t, "")
	defer environment.close()
	first := evaluateIPC(t, environment.endpoint, environment.request)
	second := evaluateIPC(t, environment.endpoint, environment.request)
	if first.TicketID != second.TicketID || !second.Duplicate {
		t.Fatalf("first=%#v second=%#v", first, second)
	}
	if environment.evidence.count() != 2 {
		t.Fatalf("evidence cardinality=%d want=2", environment.evidence.count())
	}
}

func TestRestartBetweenIssueAndClaim(t *testing.T) {
	environment := newBrokerEnvironment(t, "")
	issued := evaluateIPC(t, environment.endpoint, environment.request)
	runtimePath := environment.runtimePath
	environment.close()
	restarted := newBrokerEnvironmentAt(t, "", runtimePath, environment.evidence)
	defer restarted.close()
	request, _ := ipc.NewRequest("restart-claim", execbroker.MethodClaim, execbroker.ClaimRequest{TicketID: issued.TicketID, OwnerPID: 6001, OwnerStartNonce: "restart-nonce"})
	var response execbroker.ClaimResponse
	if err := ipc.NewClient(restarted.endpoint).Call(context.Background(), request, &response); err != nil {
		t.Fatal(err)
	}
}

func TestEvidenceFailureIssuesNoTicket(t *testing.T) {
	environment := newBrokerEnvironment(t, "BETA_SECRET")
	defer environment.close()
	request, _ := ipc.NewRequest("evidence-failure", execbroker.MethodEvaluateAndIssue, environment.request)
	var response execbroker.EvaluateResponse
	err := ipc.NewClient(environment.endpoint).Call(context.Background(), request, &response)
	if code, ok := ipc.RemoteErrorCode(err); !ok || code != "evidence_unavailable" {
		t.Fatalf("EvaluateAndIssue=%v", err)
	}
	database, err := sql.Open("sqlite", "file:"+filepath.ToSlash(environment.runtimePath)+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = database.Close() }()
	var count int
	if err := database.QueryRow("SELECT COUNT(*) FROM tickets").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("tickets before complete evidence=%d", count)
	}
}

type integrationPolicy struct{ document policy.Document }

func (loader integrationPolicy) Load(context.Context, string, string) (policy.Document, error) {
	return loader.document, nil
}
func (loader integrationPolicy) Confirm(context.Context, policy.Document) error { return nil }

type integrationEvidence struct {
	mu       sync.Mutex
	records  map[string]evidence.EvidenceInput
	failName string
}

func (store *integrationEvidence) Append(_ context.Context, input evidence.EvidenceInput) (evidence.EvidenceRecord, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if input.SecretName == store.failName {
		return evidence.EvidenceRecord{}, errors.New("fixture failure")
	}
	store.records[input.RequestKey] = input
	return evidence.EvidenceRecord{RequestKey: input.RequestKey, Agent: input.Agent, Session: input.Session, Task: input.Task, PolicyDigest: input.PolicyDigest, PolicyRule: input.PolicyRule, SecretName: input.SecretName, Decision: input.Decision}, nil
}
func (store *integrationEvidence) Verify(context.Context) (evidence.VerificationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	return evidence.VerificationResult{SchemaVersion: 1, FinalSequence: uint64(len(store.records)), AnchorMatch: true}, nil
}
func (store *integrationEvidence) count() int {
	store.mu.Lock()
	defer store.mu.Unlock()
	return len(store.records)
}

type brokerEnvironment struct {
	endpoint    string
	runtimePath string
	runtime     *execbroker.RuntimeStore
	evidence    *integrationEvidence
	server      *ipc.Server
	done        chan error
	request     execbroker.EvaluateRequest
}

func newBrokerEnvironment(t *testing.T, failName string) *brokerEnvironment {
	root := shortTemp(t, "pm-broker-")
	return newBrokerEnvironmentAt(t, failName, filepath.Join(root, "runtime.db"), nil)
}
func newBrokerEnvironmentAt(t *testing.T, failName, runtimePath string, evidenceStore *integrationEvidence) *brokerEnvironment {
	t.Helper()
	clock := func() time.Time { return time.Date(2026, 8, 12, 20, 0, 0, 0, time.UTC) }
	store, err := execbroker.OpenRuntimeWithConfig(context.Background(), runtimePath, execbroker.RuntimeConfig{Clock: clock})
	if err != nil {
		t.Fatal(err)
	}
	if evidenceStore == nil {
		evidenceStore = &integrationEvidence{records: make(map[string]evidence.EvidenceInput), failName: failName}
	}
	content := []byte("version: 1\ndefault: deny\nrules:\n  - id: integration-allow\n    command: 'printf *'\n    secrets: [ALPHA_SECRET, BETA_SECRET]\n    decision: allow\n    reason: Synthetic integration decision.\n")
	parsed, err := policy.ParseYAML(content)
	if err != nil {
		t.Fatal(err)
	}
	document := policy.Document{Policy: parsed, Path: "/synthetic/.permitmark/policy.yaml", Digest: core.DigestPolicy(content), Permissions: 0o600}
	broker, err := execbroker.New(execbroker.BrokerConfig{Runtime: store, Evidence: evidenceStore, Policies: integrationPolicy{document}, Clock: clock, Random: bytes.NewReader(bytes.Repeat([]byte{0x33}, 4096))})
	if err != nil {
		t.Fatal(err)
	}
	service, err := execbroker.NewService(execbroker.ServiceConfig{Broker: broker, StartNonce: "integration-start"})
	if err != nil {
		t.Fatal(err)
	}
	endpoint := filepath.Join(filepath.Dir(runtimePath), "broker.sock")
	listener, err := ipc.Listen(endpoint)
	if err != nil {
		t.Fatal(err)
	}
	server, _ := ipc.NewServer(listener, service)
	done := make(chan error, 1)
	go func() { done <- server.Serve() }()
	return &brokerEnvironment{endpoint: endpoint, runtimePath: runtimePath, runtime: store, evidence: evidenceStore, server: server, done: done, request: execbroker.EvaluateRequest{Agent: "claude-code", Session: "integration-session", Task: "integration-task", WorkingDir: filepath.Dir(runtimePath), OriginalCommand: "printf %s {{pm:ALPHA_SECRET}} {{pm:BETA_SECRET}}"}}
}
func (environment *brokerEnvironment) close() {
	_ = environment.server.Close()
	<-environment.done
	_ = environment.runtime.Close()
}
func evaluateIPC(t *testing.T, endpoint string, body execbroker.EvaluateRequest) execbroker.EvaluateResponse {
	t.Helper()
	request, _ := ipc.NewRequest("evaluate", execbroker.MethodEvaluateAndIssue, body)
	var response execbroker.EvaluateResponse
	if err := ipc.NewClient(endpoint).Call(context.Background(), request, &response); err != nil {
		t.Fatal(err)
	}
	return response
}
func shutdownProcessBroker(t *testing.T, endpoint string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for {
		request, _ := ipc.NewRequest("shutdown", execbroker.MethodShutdownTest, struct{}{})
		callContext, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
		var response struct{}
		err := ipc.NewClient(endpoint).Call(callContext, request, &response)
		cancel()
		if err == nil {
			return
		}
		if _, statErr := os.Lstat(endpoint); errors.Is(statErr, os.ErrNotExist) {
			return
		}
		if !errors.Is(err, ipc.ErrUnavailable) || time.Now().After(deadline) {
			t.Fatal(err)
		}
		time.Sleep(10 * time.Millisecond)
	}
}
func shortTemp(t *testing.T, prefix string) string {
	t.Helper()
	root, err := os.MkdirTemp("/tmp", prefix)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(root) })
	return root
}
func decimal(value int) string {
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
