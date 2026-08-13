// Command policygate emits the fixed WP-02 decision table.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/lokomotifai/permitmark/internal/core"
	"github.com/lokomotifai/permitmark/internal/policy"
)

type output struct {
	SchemaVersion int          `json:"schema_version"`
	PolicyDigest  string       `json:"policy_digest"`
	Cases         []caseOutput `json:"cases"`
}

type caseOutput struct {
	Name       string            `json:"name"`
	Decision   core.Decision     `json:"decision"`
	RuleID     string            `json:"rule_id"`
	SafeReason policy.SafeReason `json:"safe_reason"`
}

func main() {
	if len(os.Args) != 2 {
		fatal("one policy fixture path is required")
	}
	content, err := os.ReadFile(os.Args[1])
	if err != nil {
		fatal("could not read policy fixture")
	}
	parsed, err := policy.ParseYAML(content)
	if err != nil {
		fatal("could not parse policy fixture")
	}
	cases := []struct {
		name    string
		command string
	}{
		{name: "first-match-ask", command: "curl https://example.invalid/status {{pm:EXAMPLE_API_KEY}}"},
		{name: "allowlist-miss", command: "curl https://example.invalid/status {{pm:EXAMPLE_API_KEY}} {{pm:SECOND_SYNTHETIC}}"},
		{name: "matched-deny", command: "printf {{pm:SECOND_SYNTHETIC}}"},
		{name: "default-deny", command: "echo {{pm:EXAMPLE_API_KEY}}"},
	}
	result := output{SchemaVersion: 1, PolicyDigest: core.DigestPolicy(content).String()}
	for _, test := range cases {
		command, parseErr := core.ParsePlaceholders(test.command)
		if parseErr != nil {
			fatal("fixed command is invalid")
		}
		decision, evaluateErr := policy.Evaluate(parsed, command.Original(), command.Names())
		if evaluateErr != nil {
			fatal("fixed evaluation failed")
		}
		result.Cases = append(result.Cases, caseOutput{
			Name: test.name, Decision: decision.Decision, RuleID: decision.RuleID, SafeReason: decision.SafeReason,
		})
	}
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(result); err != nil {
		fatal("could not encode decision table")
	}
}

func fatal(message string) {
	fmt.Fprintf(os.Stderr, "policygate: %s\n", message)
	os.Exit(1)
}
