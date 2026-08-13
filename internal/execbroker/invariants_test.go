package execbroker

import (
	"bytes"
	"context"
	"errors"
	"io"
	"path/filepath"
	"testing"
	"time"

	"github.com/lokomotifai/permitmark/internal/core"
	"github.com/lokomotifai/permitmark/internal/evidence"
	"github.com/lokomotifai/permitmark/internal/policy"
	"github.com/lokomotifai/permitmark/test/fixtures"
)

func TestINV004DefaultDeny(t *testing.T) {
	tests := []struct {
		name       string
		policyText string
		command    string
		wantRecord int
	}{
		{name: "no_match", policyText: invariantPolicy("echo never-*", "ALPHA_SECRET", "allow"), command: `printf '%s' {{pm:ALPHA_SECRET}}`, wantRecord: 1},
		{name: "allowlist_miss", policyText: invariantPolicy("printf *", "BETA_SECRET", "allow"), command: `printf '%s' {{pm:ALPHA_SECRET}}`, wantRecord: 1},
		{name: "malformed_placeholder", policyText: invariantPolicy("printf *", "ALPHA_SECRET", "allow"), command: `printf '%s' {{pm:bad}}`},
		{name: "unsafe_redirect", policyText: invariantPolicy("printf *", "ALPHA_SECRET", "allow"), command: `printf '%s' {{pm:ALPHA_SECRET}} > output`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			broker, evidenceStore, request := invariantBroker(t, test.policyText, test.command)
			response, err := broker.EvaluateAndIssue(context.Background(), request)
			if test.wantRecord == 0 {
				if err == nil || evidenceStore.count() != 0 {
					t.Fatalf("response=%#v err=%v evidence=%d", response, err, evidenceStore.count())
				}
				return
			}
			if err != nil || response.Decision != "deny" || response.TicketID != "" || evidenceStore.count() != test.wantRecord {
				t.Fatalf("response=%#v err=%v evidence=%d", response, err, evidenceStore.count())
			}
		})
	}
}

func TestINV005FailClosedDependencies(t *testing.T) {
	t.Run("evidence", func(t *testing.T) {
		broker, evidenceStore, request := invariantBroker(t, invariantPolicy("printf *", "ALPHA_SECRET", "allow"), `printf '%s' {{pm:ALPHA_SECRET}}`)
		evidenceStore.failName = "ALPHA_SECRET"
		if _, err := broker.EvaluateAndIssue(context.Background(), request); !errors.Is(err, ErrEvidenceUnavailable) {
			t.Fatalf("error=%v", err)
		}
		if evidenceStore.count() != 0 {
			t.Fatal("failed evidence was reported as a decision")
		}
	})
	t.Run("policy_recheck", func(t *testing.T) {
		broker, _, request := invariantBroker(t, invariantPolicy("printf *", "ALPHA_SECRET", "allow"), `printf '%s' {{pm:ALPHA_SECRET}}`)
		loader := broker.config.Policies.(memoryPolicyLoader)
		loader.confirmErr = errors.New("fixture changed policy")
		broker.config.Policies = loader
		if response, err := broker.EvaluateAndIssue(context.Background(), request); err == nil || response.TicketID != "" {
			t.Fatalf("response=%#v err=%v", response, err)
		}
	})
	t.Run("keychain_and_supervisor_before_start", func(t *testing.T) {
		ticket := executionTicket(`printf child-started; printf '%s' "${PERMITMARK_SECRET_0}"`)
		for _, test := range []struct {
			name      string
			values    executionValues
			heartbeat Heartbeat
		}{
			{name: "missing_value", values: executionValues{}, heartbeat: func(context.Context) error { return nil }},
			{name: "broker_unavailable", values: executionValues{"ALPHA_SECRET": fixtures.SyntheticValue("wp07-inv005")}, heartbeat: func(context.Context) error { return errors.New("fixture broker down") }},
		} {
			t.Run(test.name, func(t *testing.T) {
				var output bytes.Buffer
				if _, err := ExecuteClaimed(context.Background(), ticket, test.values, test.heartbeat, &output, io.Discard); err == nil {
					t.Fatal("dependency failure accepted")
				}
				if bytes.Contains(output.Bytes(), []byte("child-started")) {
					t.Fatal("child-start sentinel reached")
				}
			})
		}
	})
}

func TestINV006ExactlyOneEvidencePerDecision(t *testing.T) {
	for _, decision := range []string{"allow", "ask", "deny"} {
		t.Run(decision, func(t *testing.T) {
			broker, evidenceStore, request := invariantBroker(t, invariantPolicy("printf *", "ALPHA_SECRET", decision), `printf '%s' {{pm:ALPHA_SECRET}}`)
			first, err := broker.EvaluateAndIssue(context.Background(), request)
			if err != nil {
				t.Fatal(err)
			}
			second, err := broker.EvaluateAndIssue(context.Background(), request)
			if err != nil || !second.Duplicate || first.Decision != decision || second.Decision != decision {
				t.Fatalf("first=%#v second=%#v err=%v", first, second, err)
			}
			if evidenceStore.count() != 1 {
				t.Fatalf("evidence=%d", evidenceStore.count())
			}
		})
	}
}

func TestAskTicketRemainsPendingUntilReplacedCommandRuns(t *testing.T) {
	broker, _, request := invariantBroker(t, invariantPolicy("printf *", "ALPHA_SECRET", "ask"), `printf '%s' {{pm:ALPHA_SECRET}}`)
	issued, err := broker.EvaluateAndIssue(context.Background(), request)
	if err != nil || issued.Decision != "ask" || issued.TicketState != string(StateIssuedAsk) {
		t.Fatalf("issued=%#v err=%v", issued, err)
	}
	pending, err := broker.config.Runtime.Ticket(context.Background(), issued.TicketID)
	if err != nil || pending.State != StateIssuedAsk || pending.OwnerPID != 0 {
		t.Fatalf("pending=%#v err=%v", pending, err)
	}
	claimed, err := broker.Claim(context.Background(), issued.TicketID, 9901, "native-approved-execution")
	if err != nil || claimed.State != StateClaimed {
		t.Fatalf("claimed=%#v err=%v", claimed, err)
	}
}

func invariantBroker(t *testing.T, policyText, command string) (*Broker, *memoryEvidence, EvaluateRequest) {
	t.Helper()
	store, err := OpenRuntimeWithConfig(context.Background(), filepath.Join(t.TempDir(), "runtime.db"), RuntimeConfig{Clock: func() time.Time { return testNow }})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	parsed, err := policy.ParseYAML([]byte(policyText))
	if err != nil {
		t.Fatal(err)
	}
	document := policy.Document{Policy: parsed, Path: "/synthetic/.permitmark/policy.yaml", Digest: core.DigestPolicy([]byte(policyText)), Permissions: 0o600}
	evidenceStore := &memoryEvidence{records: make(map[string]evidence.EvidenceInput)}
	broker, err := New(BrokerConfig{Runtime: store, Evidence: evidenceStore, Policies: memoryPolicyLoader{document: document}, Clock: func() time.Time { return testNow }, Random: bytes.NewReader(bytes.Repeat([]byte{0x61}, 4096))})
	if err != nil {
		t.Fatal(err)
	}
	request := EvaluateRequest{Agent: "claude-code", Session: "invariant-session", Task: "invariant-task", WorkingDir: t.TempDir(), OriginalCommand: command}
	return broker, evidenceStore, request
}

func invariantPolicy(command, name, decision string) string {
	return "version: 1\ndefault: deny\nrules:\n  - id: invariant-rule\n    command: '" + command + "'\n    secrets: [" + name + "]\n    decision: " + decision + "\n    reason: Synthetic invariant decision.\n"
}
