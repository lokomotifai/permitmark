package claudecode

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const fixtureRoot = "../../../contracts/claude-code/2.1.228"

func boolPointer(value bool) *bool { return &value }

func TestDecodeObservedInputs(t *testing.T) {
	t.Parallel()
	for _, name := range []string{
		"pre-allow.input.json",
		"post-success.input.json",
		"post-failure-nonzero.input.json",
		"post-failure-timeout.input.json",
	} {
		name := name
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if _, err := DecodeInput(readFixture(t, name)); err != nil {
				t.Fatalf("DecodeInput(%s): %v", name, err)
			}
		})
	}
}

func TestEncodeObservedOutputs(t *testing.T) {
	t.Parallel()
	updated := &BashInput{Command: "printf '%s\\n' 'PERMITMARK_PROBE_SAFE_OUTPUT'", Description: "synthetic"}
	encoded, err := EncodePreDecision(Allow, "Synthetic PermitMark hook contract probe.", updated)
	if err != nil {
		t.Fatal(err)
	}
	assertJSONEqual(t, encoded, readFixture(t, "pre-allow.output.json"))

	encoded, err = EncodePreDecision(Deny, "Synthetic PermitMark hook contract probe.", nil)
	if err != nil {
		t.Fatal(err)
	}
	assertJSONEqual(t, encoded, readFixture(t, "pre-deny.output.json"))

	replacement := BashResponse{
		Stdout: "PERMITMARK_PROBE_REPLACED_OUTPUT", Stderr: "",
		Interrupted: boolPointer(false), IsImage: boolPointer(false), NoOutputExpected: boolPointer(false),
	}
	encoded, err = EncodePostReplacement(replacement)
	if err != nil {
		t.Fatal(err)
	}
	assertJSONEqual(t, encoded, readFixture(t, "post-success.output.json"))
}

func TestDecodeBlocksContractDrift(t *testing.T) {
	t.Parallel()
	valid := strings.TrimSpace(string(readFixture(t, "pre-allow.input.json")))
	for _, test := range []struct {
		name string
		raw  string
	}{
		{name: "unsupported event", raw: strings.Replace(valid, `"PreToolUse"`, `"BeforeTool"`, 1)},
		{name: "unsupported tool", raw: strings.Replace(valid, `"Bash"`, `"PowerShell"`, 1)},
		{name: "required missing", raw: strings.Replace(valid, `"session_id":"<SESSION_ID>",`, "", 1)},
		{name: "duplicate nested key", raw: strings.Replace(valid, `"command":`, `"command":"duplicate","command":`, 1)},
		{name: "extra document", raw: valid + ` {}`},
		{name: "type mismatch", raw: strings.Replace(valid, `"tool_name":"Bash"`, `"tool_name":17`, 1)},
		{name: "unknown field", raw: strings.TrimSuffix(valid, "}") + `,"new_upstream_field":true}`},
	} {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if _, err := DecodeInput([]byte(test.raw)); err == nil {
				t.Fatal("contract drift was accepted")
			}
		})
	}
	oversized := bytes.Repeat([]byte{' '}, MaxInputBytes+1)
	if _, err := DecodeInput(oversized); err == nil {
		t.Fatal("oversized input was accepted")
	}
}

func TestCanonicalTicketCommand(t *testing.T) {
	t.Parallel()
	identifier := "018f0000-0000-7000-8000-000000000001"
	command, err := TicketCommand(identifier)
	if err != nil || command != "permitmark __exec --ticket "+identifier {
		t.Fatalf("command=%q err=%v", command, err)
	}
	parsed, err := ParseTicketCommand(command)
	if err != nil || parsed != identifier {
		t.Fatalf("parsed=%q err=%v", parsed, err)
	}
	for _, invalid := range []string{
		" permitmark __exec --ticket " + identifier,
		"permitmark  __exec --ticket " + identifier,
		"permitmark __exec --ticket " + identifier + " extra",
		"/tmp/permitmark __exec --ticket " + identifier,
	} {
		if _, err := ParseTicketCommand(invalid); err == nil {
			t.Fatalf("invalid ticket command accepted: %q", invalid)
		}
	}
}

func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(fixtureRoot, name))
	if err != nil {
		t.Fatal(err)
	}
	return content
}

func assertJSONEqual(t *testing.T, got, want []byte) {
	t.Helper()
	if !bytes.Equal(bytes.TrimSpace(got), bytes.TrimSpace(want)) {
		t.Fatalf("JSON mismatch\ngot:  %s\nwant: %s", got, want)
	}
}
