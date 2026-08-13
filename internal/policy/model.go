package policy

import (
	"sort"
	"unicode"
	"unicode/utf8"

	"github.com/lokomotifai/permitmark/internal/core"
)

const (
	MaxRules          = 1000
	MaxReasonRunes    = 256
	MaxSecretsPerRule = 64
)

type Rule struct {
	id       core.RuleID
	command  Glob
	secrets  []core.SecretName
	decision core.Decision
	reason   string
}

func NewRule(id core.RuleID, command Glob, secrets []core.SecretName, decision core.Decision, reason string) (Rule, error) {
	if id.String() == "" || command.String() == "" || len(secrets) < 1 || len(secrets) > MaxSecretsPerRule {
		return Rule{}, core.NewError(core.ErrInvalidPolicy)
	}
	if decision != core.DecisionAllow && decision != core.DecisionAsk && decision != core.DecisionDeny {
		return Rule{}, core.NewError(core.ErrInvalidPolicy)
	}
	if !validReason(reason) {
		return Rule{}, core.NewError(core.ErrInvalidPolicy)
	}
	ordered := append([]core.SecretName(nil), secrets...)
	sort.Slice(ordered, func(left, right int) bool { return ordered[left].String() < ordered[right].String() })
	for index := 1; index < len(ordered); index++ {
		if ordered[index-1].String() == ordered[index].String() {
			return Rule{}, core.NewError(core.ErrInvalidPolicy)
		}
	}
	return Rule{id: id, command: command, secrets: ordered, decision: decision, reason: reason}, nil
}

func (rule Rule) ID() core.RuleID            { return rule.id }
func (rule Rule) Command() Glob              { return rule.command }
func (rule Rule) Secrets() []core.SecretName { return append([]core.SecretName(nil), rule.secrets...) }
func (rule Rule) Decision() core.Decision    { return rule.decision }
func (rule Rule) UserReason() string         { return rule.reason }

type Policy struct {
	version int
	rules   []Rule
}

func NewPolicy(version int, defaultDecision core.Decision, rules []Rule) (Policy, error) {
	if version != 1 || defaultDecision != core.DecisionDeny || len(rules) < 1 || len(rules) > MaxRules {
		return Policy{}, core.NewError(core.ErrInvalidPolicy)
	}
	seen := make(map[string]struct{}, len(rules))
	for _, rule := range rules {
		if _, exists := seen[rule.ID().String()]; exists {
			return Policy{}, core.NewError(core.ErrInvalidPolicy)
		}
		seen[rule.ID().String()] = struct{}{}
	}
	return Policy{version: version, rules: append([]Rule(nil), rules...)}, nil
}

func (policy Policy) Version() int           { return policy.version }
func (policy Policy) Rules() []Rule          { return append([]Rule(nil), policy.rules...) }
func (policy Policy) Default() core.Decision { return core.DecisionDeny }

func validReason(reason string) bool {
	if !utf8.ValidString(reason) || utf8.RuneCountInString(reason) < 1 || utf8.RuneCountInString(reason) > MaxReasonRunes {
		return false
	}
	for _, character := range reason {
		if !unicode.IsPrint(character) {
			return false
		}
	}
	return true
}
