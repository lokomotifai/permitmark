package core

import (
	"errors"
	"strings"
	"testing"
)

func TestValueTypesRejectNonCanonicalInput(t *testing.T) {
	t.Parallel()
	for _, value := range []string{"", "lower", "A-B", "1START", strings.Repeat("A", 65)} {
		if _, err := ParseSecretName(value); err == nil {
			t.Errorf("ParseSecretName(%q) succeeded", value)
		}
	}
	if _, err := ParseRuleID("not_valid"); err == nil {
		t.Fatal("invalid rule ID succeeded")
	}
	if _, err := ParseDecision("defer"); err == nil {
		t.Fatal("invalid decision succeeded")
	}
	if _, err := ParsePolicyDigest(strings.Repeat("A", 64)); err == nil {
		t.Fatal("uppercase digest succeeded")
	}
	if _, err := ParseExecutionID("019ff647-8f61-7552-0523-9ca0c4d245f0"); err == nil {
		t.Fatal("UUID without RFC 4122 variant succeeded")
	}
}

func TestRequestKeyDomainEncoding(t *testing.T) {
	t.Parallel()
	agent, _ := ParseAgentID("claude-code")
	session, _ := ParseSessionID("session-1")
	task, _ := ParseTaskID("task-1")
	name, _ := ParseSecretName("EXAMPLE_API_KEY")
	key := NewRequestKey(agent, session, task, name)
	if key.String() != "b5088be28395e127a01f2f9dc9716e91d8c59060eec616b7bd01274336e48be4" {
		t.Fatalf("request key = %s", key.String())
	}
	if _, err := ParseRequestKey(key.String()); err != nil {
		t.Fatal(err)
	}
}

func TestTypedErrorContainsNoInput(t *testing.T) {
	t.Parallel()
	_, err := ParseSecretName("private-input")
	var typed *Error
	if !errors.As(err, &typed) || typed.Code != ErrInvalidName {
		t.Fatalf("error = %#v", err)
	}
	if strings.Contains(err.Error(), "private-input") {
		t.Fatalf("error leaked input: %q", err)
	}
}
