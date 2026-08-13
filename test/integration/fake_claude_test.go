//go:build !windows

package integration_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"testing"

	"github.com/lokomotifai/permitmark/internal/adapter/claudecode"
	"github.com/lokomotifai/permitmark/internal/execbroker"
	"github.com/lokomotifai/permitmark/test/fixtures"
)

type fakeClaudeValues map[string][]byte

func (values fakeClaudeValues) Get(_ context.Context, name string) ([]byte, error) {
	value, ok := values[name]
	if !ok {
		return nil, errors.New("synthetic value unavailable")
	}
	return append([]byte(nil), value...), nil
}

func TestFakeClaudeE2E(t *testing.T) {
	runFakeClaudeE2E(t)
}

func TestINV001NoSecretInAgentOutput(t *testing.T) {
	runFakeClaudeE2E(t)
}

func runFakeClaudeE2E(t *testing.T) {
	t.Helper()
	environment := newBrokerEnvironment(t, "")
	defer environment.close()
	client := execbroker.NewClient(environment.endpoint)
	issued, err := client.EvaluateAndIssue(context.Background(), environment.request)
	if err != nil {
		t.Fatal(err)
	}
	ticketCommand, err := claudecode.TicketCommand(issued.TicketID)
	if err != nil {
		t.Fatal(err)
	}
	preInput := claudecode.Input{
		SessionID: "integration-session", TranscriptPath: "/synthetic/transcript.jsonl", CWD: "/synthetic", PromptID: "integration-prompt", PermissionMode: "default",
		HookEventName: claudecode.PreToolUse, ToolName: "Bash", ToolInput: claudecode.BashInput{Command: environment.request.OriginalCommand, Description: "synthetic fake Claude"}, ToolUseID: "integration-task",
	}
	preRaw, _ := json.Marshal(preInput)
	decodedPre, err := claudecode.DecodeInput(preRaw)
	if err != nil {
		t.Fatal(err)
	}
	preOutput, err := claudecode.EncodePreDecision(claudecode.Allow, "Allowed by PermitMark rule integration-allow.", pointerBash(claudecode.WithCommand(decodedPre.ToolInput, ticketCommand)))
	if err != nil {
		t.Fatal(err)
	}

	ticket, err := client.Claim(context.Background(), execbroker.ClaimRequest{TicketID: issued.TicketID, OwnerPID: 8801, OwnerStartNonce: "fake-claude-owner"})
	if err != nil {
		t.Fatal(err)
	}
	alpha := fixtures.SyntheticValue("wp07-fake-alpha")
	beta := fixtures.SyntheticValue("wp07-fake-beta")
	values := fakeClaudeValues{"ALPHA_SECRET": alpha, "BETA_SECRET": beta}
	var childStdout bytes.Buffer
	var childStderr bytes.Buffer
	result, err := execbroker.ExecuteClaimed(context.Background(), ticket, values, client.Health, &childStdout, &childStderr)
	if err != nil || result.ExitCode != 0 {
		t.Fatalf("execute result=%#v err=%v", result, err)
	}
	if completeErr := client.Complete(context.Background(), ticket.ID, true); completeErr != nil {
		t.Fatal(completeErr)
	}

	interrupted, image, noOutput := false, false, false
	duration := int64(12)
	postInput := claudecode.Input{
		SessionID: "integration-session", TranscriptPath: "/synthetic/transcript.jsonl", CWD: "/synthetic", PromptID: "integration-prompt", PermissionMode: "default",
		HookEventName: claudecode.PostToolUse, ToolName: "Bash", ToolInput: claudecode.BashInput{Command: ticketCommand, Description: "synthetic fake Claude"}, ToolUseID: "integration-task", DurationMS: &duration,
		ToolResponse: &claudecode.BashResponse{Stdout: childStdout.String(), Stderr: childStderr.String(), Interrupted: &interrupted, IsImage: &image, NoOutputExpected: &noOutput},
	}
	postRaw, _ := json.Marshal(postInput)
	decodedPost, err := claudecode.DecodeInput(postRaw)
	if err != nil {
		t.Fatal(err)
	}
	correlation, err := client.Correlate(context.Background(), execbroker.CorrelateRequest{TicketID: ticket.ID, Session: decodedPost.SessionID, Task: decodedPost.ToolUseID})
	if err != nil {
		t.Fatal(err)
	}
	safeStdout, safeStderr, err := execbroker.RescanStrings(context.Background(), decodedPost.ToolResponse.Stdout, decodedPost.ToolResponse.Stderr, correlation.SecretNames, correlation.EntropyOptIn, values)
	if err != nil {
		t.Fatal(err)
	}
	replacement := *decodedPost.ToolResponse
	replacement.Stdout, replacement.Stderr = safeStdout, safeStderr
	postOutput, err := claudecode.EncodePostReplacement(replacement)
	if err != nil {
		t.Fatal(err)
	}
	transcript := bytes.Join([][]byte{preRaw, preOutput, postRaw, postOutput}, []byte("\n"))
	for name, value := range values {
		for _, pattern := range fixtureForms(value) {
			if bytes.Contains(transcript, pattern) {
				t.Fatalf("%s representation reached synthetic transcript", name)
			}
		}
	}
	if !bytes.Contains(preOutput, []byte(ticketCommand)) || !bytes.Contains(postOutput, []byte("[PERMITMARK_REDACTED:ALPHA_SECRET]")) || !bytes.Contains(postOutput, []byte("[PERMITMARK_REDACTED:BETA_SECRET]")) {
		t.Fatalf("pre=%s post=%s", preOutput, postOutput)
	}
	if environment.evidence.count() != 2 {
		t.Fatalf("evidence=%d", environment.evidence.count())
	}
}

func pointerBash(value claudecode.BashInput) *claudecode.BashInput { return &value }

func fixtureForms(value []byte) [][]byte {
	return [][]byte{
		value,
		[]byte(base64.StdEncoding.EncodeToString(value)),
		[]byte(base64.RawStdEncoding.EncodeToString(value)),
		[]byte(base64.URLEncoding.EncodeToString(value)),
		[]byte(base64.RawURLEncoding.EncodeToString(value)),
	}
}
