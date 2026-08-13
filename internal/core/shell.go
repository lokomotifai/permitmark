package core

import (
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

const environmentSlotPrefix = "PERMITMARK_SECRET_"

type EnvironmentBinding struct {
	slot string
	name SecretName
}

func (binding EnvironmentBinding) Slot() string     { return binding.slot }
func (binding EnvironmentBinding) Name() SecretName { return binding.name }

type ShellCommand struct {
	original  string
	rewritten string
	bindings  []EnvironmentBinding
}

func (command ShellCommand) Original() string  { return command.original }
func (command ShellCommand) Rewritten() string { return command.rewritten }
func (command ShellCommand) Bindings() []EnvironmentBinding {
	return append([]EnvironmentBinding(nil), command.bindings...)
}

type placeholderLocation struct {
	validArgument bool
	literal       bool
	doubleQuoted  bool
	wholeWord     bool
	prohibited    bool
}

func RewriteShell(command string) (ShellCommand, error) {
	parsed, err := ParsePlaceholders(command)
	if err != nil || len(parsed.Occurrences()) == 0 || strings.Contains(command, environmentSlotPrefix) {
		return ShellCommand{}, newError(ErrUnsafeCommand)
	}
	parser := syntax.NewParser(syntax.Variant(syntax.LangBash))
	file, err := parser.Parse(strings.NewReader(command), "permitmark")
	if err != nil || len(file.Stmts) != 1 {
		return ShellCommand{}, newError(ErrUnsafeCommand)
	}
	locations := make([]placeholderLocation, len(parsed.occurrences))
	validArgumentWords := make(map[*syntax.Word]struct{})
	commandWords := make(map[*syntax.Word]struct{})
	syntax.Walk(file, func(node syntax.Node) bool {
		if call, ok := node.(*syntax.CallExpr); ok {
			for index, word := range call.Args {
				if index == 0 {
					commandWords[word] = struct{}{}
				} else {
					validArgumentWords[word] = struct{}{}
				}
			}
		}
		return true
	})

	unsafeShape := false
	syntax.Walk(file, func(node syntax.Node) bool {
		if node == nil {
			return true
		}
		switch typed := node.(type) {
		case *syntax.Stmt:
			if typed.Background || typed.Coprocess || typed.Disown {
				unsafeShape = true
			}
			switch typed.Cmd.(type) {
			case *syntax.CallExpr, *syntax.BinaryCmd:
			default:
				unsafeShape = true
			}
		case *syntax.BinaryCmd:
			if typed.Op != syntax.Pipe && typed.Op != syntax.PipeAll {
				unsafeShape = true
			}
		case *syntax.Redirect:
			unsafeShape = true
		case *syntax.CmdSubst, *syntax.ArithmExp, *syntax.ProcSubst, *syntax.Subshell,
			*syntax.FuncDecl, *syntax.ArithmCmd, *syntax.LetClause, *syntax.CoprocClause:
			unsafeShape = true
		}
		for index, occurrence := range parsed.occurrences {
			if !containsNode(node, occurrence.start, occurrence.end) {
				continue
			}
			switch typed := node.(type) {
			case *syntax.Word:
				_, locations[index].validArgument = validArgumentWords[typed]
				if _, commandWord := commandWords[typed]; commandWord {
					locations[index].prohibited = true
				}
				locations[index].wholeWord = int(typed.Pos().Offset()) == occurrence.start && int(typed.End().Offset()) == occurrence.end
			case *syntax.Lit:
				locations[index].literal = true
			case *syntax.DblQuoted:
				locations[index].doubleQuoted = true
			case *syntax.SglQuoted, *syntax.Redirect, *syntax.Assign, *syntax.CmdSubst,
				*syntax.ArithmExp, *syntax.ProcSubst, *syntax.Subshell:
				locations[index].prohibited = true
			}
		}
		return true
	})
	if unsafeShape {
		return ShellCommand{}, newError(ErrUnsafeCommand)
	}
	for _, location := range locations {
		if !location.validArgument || !location.literal || location.prohibited || (!location.doubleQuoted && !location.wholeWord) {
			return ShellCommand{}, newError(ErrUnsafeCommand)
		}
	}

	bindings := make([]EnvironmentBinding, 0, len(parsed.names))
	slots := make(map[string]string, len(parsed.names))
	for index, name := range parsed.names {
		slot := environmentSlotPrefix + decimal(index)
		slots[name.String()] = slot
		bindings = append(bindings, EnvironmentBinding{slot: slot, name: name})
	}
	rewritten := command
	for index := len(parsed.occurrences) - 1; index >= 0; index-- {
		occurrence := parsed.occurrences[index]
		location := locations[index]
		replacement := "${" + slots[occurrence.name.String()] + "}"
		if !location.doubleQuoted {
			replacement = `"` + replacement + `"`
		}
		rewritten = rewritten[:occurrence.start] + replacement + rewritten[occurrence.end:]
	}
	if len(rewritten) > MaxCommandBytes {
		return ShellCommand{}, newError(ErrLimitExceeded)
	}
	if _, err := syntax.NewParser(syntax.Variant(syntax.LangBash)).Parse(strings.NewReader(rewritten), "permitmark"); err != nil {
		return ShellCommand{}, newError(ErrUnsafeCommand)
	}
	return ShellCommand{original: command, rewritten: rewritten, bindings: bindings}, nil
}

func containsNode(node syntax.Node, start, end int) bool {
	return int(node.Pos().Offset()) <= start && int(node.End().Offset()) >= end
}

func decimal(value int) string {
	if value == 0 {
		return "0"
	}
	var buffer [20]byte
	position := len(buffer)
	for value > 0 {
		position--
		buffer[position] = byte('0' + value%10)
		value /= 10
	}
	return string(buffer[position:])
}
