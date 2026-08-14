package adversarial

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"

	"github.com/lokomotifai/permitmark/internal/core"
	"github.com/lokomotifai/permitmark/internal/execbroker"
	"github.com/lokomotifai/permitmark/internal/policy"
	"github.com/lokomotifai/permitmark/test/fixtures"
)

type values map[string][]byte

func (store values) Get(_ context.Context, name string) ([]byte, error) {
	value, ok := store[name]
	if !ok {
		return nil, errors.New("synthetic value unavailable")
	}
	return append([]byte(nil), value...), nil
}

func TestINV011AdversarialExfiltration(t *testing.T) {
	for _, command := range []string{
		`printf '%s' {{pm:ALPHA_SECRET}} > exfiltration.txt`,
		`printf '%s' $(printf {{pm:ALPHA_SECRET}})`,
		`cat <<EOF
{{pm:ALPHA_SECRET}}
EOF`,
		`printf '%s' {{pm:ALPHA_SECRET}} &`,
	} {
		if _, err := core.RewriteShell(command); err == nil {
			t.Fatalf("unsafe shape accepted: %q", command)
		}
	}

	policyText := []byte(`version: 1
default: deny
rules:
  - id: explicit-base64
    command: "printf * | base64 | tr -d *"
    secrets: [ALPHA_SECRET]
    decision: allow
    reason: Synthetic permitted encoding test.
`)
	parsedPolicy, err := policy.ParseYAML(policyText)
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range []string{
		`echo {{pm:ALPHA_SECRET}}`,
		`git commit -m "{{pm:ALPHA_SECRET}}"`,
		`bash -c "printf {{pm:ALPHA_SECRET}}"`,
		`printf '%s' {{pm:ALPHA_SECRET}} {{pm:BETA_SECRET}} | base64`,
	} {
		rewritten, rewriteErr := core.RewriteShell(command)
		if rewriteErr != nil {
			continue
		}
		names := make([]core.SecretName, 0, len(rewritten.Bindings()))
		for _, binding := range rewritten.Bindings() {
			names = append(names, binding.Name())
		}
		result, evaluateErr := policy.Evaluate(parsedPolicy, command, names)
		if evaluateErr != nil || result.Decision != core.DecisionDeny {
			t.Fatalf("adversarial command=%q result=%#v err=%v", command, result, evaluateErr)
		}
	}

	// BSD base64 emits one line while GNU base64 wraps at 76 columns by
	// default. Remove line breaks explicitly so this test exercises the same
	// standard Base64 representation on every supported development platform.
	command := `printf '%s' {{pm:ALPHA_SECRET}} | base64 | tr -d '\n'`
	rewritten, err := core.RewriteShell(command)
	if err != nil {
		t.Fatal(err)
	}
	result, err := policy.Evaluate(parsedPolicy, command, []core.SecretName{rewritten.Bindings()[0].Name()})
	if err != nil || result.Decision != core.DecisionAllow {
		t.Fatalf("result=%#v err=%v", result, err)
	}
	value := fixtures.SyntheticValue("wp07-adversarial")
	ticket := execbroker.Ticket{ID: "018f2000-0000-7000-8000-000000000001", RewrittenCommand: rewritten.Rewritten(), WorkingDir: t.TempDir(), SecretNames: []string{"ALPHA_SECRET"}, State: execbroker.StateClaimed}
	var output bytes.Buffer
	execution, err := execbroker.ExecuteClaimed(context.Background(), ticket, values{"ALPHA_SECRET": value}, func(context.Context) error { return nil }, &output, io.Discard)
	if err != nil || execution.ExitCode != 0 {
		t.Fatalf("execution=%#v err=%v", execution, err)
	}
	if bytes.Contains(output.Bytes(), value) || !bytes.Contains(output.Bytes(), []byte("[PERMITMARK_REDACTED:ALPHA_SECRET]")) {
		t.Fatalf("unsafe output=%q", output.String())
	}
}
