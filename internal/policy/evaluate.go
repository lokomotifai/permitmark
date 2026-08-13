package policy

import "github.com/lokomotifai/permitmark/internal/core"

type SafeReason string

const (
	ReasonDefaultDeny   SafeReason = "default_deny"
	ReasonRuleAllow     SafeReason = "rule_allow"
	ReasonRuleAsk       SafeReason = "rule_ask"
	ReasonRuleDeny      SafeReason = "rule_deny"
	ReasonAllowlistMiss SafeReason = "allowlist_miss"
)

type Result struct {
	Decision   core.Decision
	RuleID     string
	SafeReason SafeReason
	UserReason string
}

func Evaluate(policy Policy, originalCommand string, requested []core.SecretName) (Result, error) {
	if len(requested) < 1 || len(requested) > core.MaxUniquePlaceholders {
		return Result{}, core.NewError(core.ErrInvalidPolicy)
	}
	for index := 1; index < len(requested); index++ {
		if requested[index-1].String() >= requested[index].String() {
			return Result{}, core.NewError(core.ErrInvalidPolicy)
		}
	}
	for _, rule := range policy.rules {
		if !rule.command.Match(originalCommand) {
			continue
		}
		result := Result{Decision: rule.decision, RuleID: rule.id.String(), UserReason: rule.reason}
		if !containsAll(rule.secrets, requested) {
			result.Decision = core.DecisionDeny
			result.SafeReason = ReasonAllowlistMiss
			return result, nil
		}
		switch rule.decision {
		case core.DecisionAllow:
			result.SafeReason = ReasonRuleAllow
		case core.DecisionAsk:
			result.SafeReason = ReasonRuleAsk
		case core.DecisionDeny:
			result.SafeReason = ReasonRuleDeny
		}
		return result, nil
	}
	return Result{Decision: core.DecisionDeny, RuleID: "default-deny", SafeReason: ReasonDefaultDeny}, nil
}

func containsAll(allowed, requested []core.SecretName) bool {
	allowedIndex := 0
	requestedIndex := 0
	for allowedIndex < len(allowed) && requestedIndex < len(requested) {
		left := allowed[allowedIndex].String()
		right := requested[requestedIndex].String()
		switch {
		case left < right:
			allowedIndex++
		case left == right:
			allowedIndex++
			requestedIndex++
		default:
			return false
		}
	}
	return requestedIndex == len(requested)
}
