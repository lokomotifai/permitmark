package policy

import (
	"bytes"
	"io"
	"unicode"
	"unicode/utf8"

	"github.com/lokomotifai/permitmark/internal/core"
	"go.yaml.in/yaml/v3"
)

type rawPolicy struct {
	Version int       `yaml:"version"`
	Default string    `yaml:"default"`
	Rules   []rawRule `yaml:"rules"`
}

type rawRule struct {
	ID       string   `yaml:"id"`
	Command  string   `yaml:"command"`
	Secrets  []string `yaml:"secrets"`
	Decision string   `yaml:"decision"`
	Reason   string   `yaml:"reason"`
}

type Document struct {
	Policy      Policy
	Path        string
	Source      Source
	Digest      core.PolicyDigest
	Permissions uint32
}

func ParseYAML(content []byte) (Policy, error) {
	if len(content) < 1 || len(content) > MaxPolicyBytes || !utf8.Valid(content) || hasForbiddenControl(content) {
		return Policy{}, core.NewError(core.ErrInvalidPolicy)
	}
	var document yaml.Node
	nodeDecoder := yaml.NewDecoder(bytes.NewReader(content))
	if err := nodeDecoder.Decode(&document); err != nil {
		return Policy{}, core.NewError(core.ErrInvalidPolicy)
	}
	if len(document.Content) != 1 || document.Content[0].Kind != yaml.MappingNode {
		return Policy{}, core.NewError(core.ErrInvalidPolicy)
	}
	if err := validateYAMLNode(&document); err != nil {
		return Policy{}, err
	}
	var extra yaml.Node
	if err := nodeDecoder.Decode(&extra); err != io.EOF {
		return Policy{}, core.NewError(core.ErrInvalidPolicy)
	}

	var decoded rawPolicy
	decoder := yaml.NewDecoder(bytes.NewReader(content))
	decoder.KnownFields(true)
	if err := decoder.Decode(&decoded); err != nil {
		return Policy{}, core.NewError(core.ErrInvalidPolicy)
	}
	if err := decoder.Decode(&extra); err != io.EOF {
		return Policy{}, core.NewError(core.ErrInvalidPolicy)
	}
	return buildPolicy(decoded)
}

func LoadDocument(loaded Loaded) (Document, error) {
	parsed, err := ParseYAML(loaded.Bytes)
	if err != nil {
		return Document{}, err
	}
	return Document{
		Policy:      parsed,
		Path:        loaded.Path,
		Source:      loaded.Source,
		Digest:      loaded.Digest,
		Permissions: uint32(loaded.Permissions),
	}, nil
}

func validateYAMLNode(node *yaml.Node) error {
	if node.Alias != nil || node.Kind == yaml.AliasNode || node.Anchor != "" {
		return core.NewError(core.ErrInvalidPolicy)
	}
	if !allowedYAMLTag(node) {
		return core.NewError(core.ErrInvalidPolicy)
	}
	if node.Kind == yaml.MappingNode {
		if len(node.Content)%2 != 0 {
			return core.NewError(core.ErrInvalidPolicy)
		}
		seen := make(map[string]struct{}, len(node.Content)/2)
		for index := 0; index < len(node.Content); index += 2 {
			key := node.Content[index]
			if key.Kind != yaml.ScalarNode || key.Tag != "!!str" || key.Value == "<<" || key.Tag == "!!merge" {
				return core.NewError(core.ErrInvalidPolicy)
			}
			if _, exists := seen[key.Value]; exists {
				return core.NewError(core.ErrInvalidPolicy)
			}
			seen[key.Value] = struct{}{}
		}
	}
	for _, child := range node.Content {
		if err := validateYAMLNode(child); err != nil {
			return err
		}
	}
	return nil
}

func allowedYAMLTag(node *yaml.Node) bool {
	switch node.Kind {
	case yaml.DocumentNode:
		return node.Tag == ""
	case yaml.MappingNode:
		return node.Tag == "!!map"
	case yaml.SequenceNode:
		return node.Tag == "!!seq"
	case yaml.ScalarNode:
		return node.Tag == "!!str" || node.Tag == "!!int"
	default:
		return false
	}
}

func buildPolicy(decoded rawPolicy) (Policy, error) {
	defaultDecision, err := core.ParseDecision(decoded.Default)
	if err != nil || defaultDecision != core.DecisionDeny {
		return Policy{}, core.NewError(core.ErrInvalidPolicy)
	}
	rules := make([]Rule, 0, len(decoded.Rules))
	for _, raw := range decoded.Rules {
		id, parseErr := core.ParseRuleID(raw.ID)
		if parseErr != nil {
			return Policy{}, core.NewError(core.ErrInvalidPolicy)
		}
		command, compileErr := CompileGlob(raw.Command)
		if compileErr != nil {
			return Policy{}, compileErr
		}
		decision, decisionErr := core.ParseDecision(raw.Decision)
		if decisionErr != nil {
			return Policy{}, core.NewError(core.ErrInvalidPolicy)
		}
		secrets := make([]core.SecretName, 0, len(raw.Secrets))
		for _, value := range raw.Secrets {
			name, nameErr := core.ParseSecretName(value)
			if nameErr != nil {
				return Policy{}, core.NewError(core.ErrInvalidPolicy)
			}
			secrets = append(secrets, name)
		}
		rule, ruleErr := NewRule(id, command, secrets, decision, raw.Reason)
		if ruleErr != nil {
			return Policy{}, ruleErr
		}
		rules = append(rules, rule)
	}
	return NewPolicy(decoded.Version, defaultDecision, rules)
}

func hasForbiddenControl(content []byte) bool {
	for _, character := range string(content) {
		if unicode.IsControl(character) && character != '\n' && character != '\r' && character != '\t' {
			return true
		}
	}
	return false
}
