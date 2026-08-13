package policy

import (
	"testing"

	"github.com/lokomotifai/permitmark/internal/core"
)

func TestDefaultDeny(t *testing.T) {
	t.Parallel()
	policy := testPolicy(t, []testRule{{id: "only-rule", command: "curl *", secrets: []string{"EXAMPLE_API_KEY"}, decision: core.DecisionAllow}})
	result, err := Evaluate(policy, "printf {{pm:EXAMPLE_API_KEY}}", testNames(t, "EXAMPLE_API_KEY"))
	if err != nil {
		t.Fatal(err)
	}
	if result.Decision != core.DecisionDeny || result.RuleID != "default-deny" || result.SafeReason != ReasonDefaultDeny {
		t.Fatalf("result = %#v", result)
	}
}

func TestFirstMatch(t *testing.T) {
	t.Parallel()
	policy := testPolicy(t, []testRule{
		{id: "first", command: "curl *", secrets: []string{"EXAMPLE_API_KEY"}, decision: core.DecisionAsk},
		{id: "second", command: "curl *", secrets: []string{"EXAMPLE_API_KEY"}, decision: core.DecisionAllow},
	})
	result, err := Evaluate(policy, "curl {{pm:EXAMPLE_API_KEY}}", testNames(t, "EXAMPLE_API_KEY"))
	if err != nil || result.Decision != core.DecisionAsk || result.RuleID != "first" {
		t.Fatalf("result = %#v, err = %v", result, err)
	}
}

func TestAllowlistMiss(t *testing.T) {
	t.Parallel()
	policy := testPolicy(t, []testRule{{id: "matched", command: "curl *", secrets: []string{"EXAMPLE_API_KEY"}, decision: core.DecisionAllow}})
	result, err := Evaluate(policy, "curl {{pm:EXAMPLE_API_KEY}} {{pm:SECOND_SYNTHETIC}}", testNames(t, "EXAMPLE_API_KEY", "SECOND_SYNTHETIC"))
	if err != nil || result.Decision != core.DecisionDeny || result.RuleID != "matched" || result.SafeReason != ReasonAllowlistMiss {
		t.Fatalf("result = %#v, err = %v", result, err)
	}
}

type testRule struct {
	id       string
	command  string
	secrets  []string
	decision core.Decision
}

func testPolicy(t *testing.T, definitions []testRule) Policy {
	t.Helper()
	rules := make([]Rule, 0, len(definitions))
	for _, definition := range definitions {
		id, _ := core.ParseRuleID(definition.id)
		glob, err := CompileGlob(definition.command)
		if err != nil {
			t.Fatal(err)
		}
		rule, err := NewRule(id, glob, testNames(t, definition.secrets...), definition.decision, "Synthetic confirmation reason.")
		if err != nil {
			t.Fatal(err)
		}
		rules = append(rules, rule)
	}
	policy, err := NewPolicy(1, core.DecisionDeny, rules)
	if err != nil {
		t.Fatal(err)
	}
	return policy
}

func testNames(t *testing.T, values ...string) []core.SecretName {
	t.Helper()
	names := make([]core.SecretName, 0, len(values))
	for _, value := range values {
		name, err := core.ParseSecretName(value)
		if err != nil {
			t.Fatal(err)
		}
		names = append(names, name)
	}
	return names
}
