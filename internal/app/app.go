// Package app owns the PermitMark command-line boundary.
package app

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/lokomotifai/permitmark/internal/adapter/claudecode"
	"github.com/lokomotifai/permitmark/internal/execbroker"
	"github.com/lokomotifai/permitmark/internal/platform"
)

const helpText = `PermitMark governs local secret access and produces verifiable evidence.

Usage:
  permitmark --help
  permitmark --version
  permitmark init [--policy PATH] [--claude-scope project|local|user]
  permitmark set NAME
  permitmark run [--policy PATH] [--scan-high-entropy] [--agent AGENT] [--task TASK] -- COMMAND [ARG...]
  permitmark verify [--json]
  permitmark dashboard [--port PORT] [--open]

No public release exists yet. In this development build, only --help and
--version identify the local build; public commands are implemented but not a
published or supported release.
`

var (
	// Version and Commit are replaced by release linker flags after the release
	// milestone. Local builds deliberately identify themselves as dirty.
	Version = "0.0.0-dev"
	Commit  = "dirty"
)

// Run evaluates one CLI invocation using process stdin.
func Run(args []string, stdout, stderr io.Writer) int {
	return RunIO(args, os.Stdin, stdout, stderr)
}

func RunIO(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 2 && args[0] == "__broker" && args[1] == "serve" {
		paths, err := platform.ProductionPaths()
		if err != nil {
			return brokerError(stderr)
		}
		if err := platform.EnsureLayout(paths); err != nil {
			return brokerError(stderr)
		}
		if err := platform.EnsurePrivateFile(paths.RuntimeDB); err != nil {
			return brokerError(stderr)
		}
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
		defer stop()
		config := productionConfig(paths)
		starter := &dashboardStarter{}
		config.StartDashboard = func(ctx context.Context, broker *execbroker.Broker, request execbroker.DashboardStartRequest) (execbroker.DashboardStartResponse, error) {
			return starter.Start(ctx, broker, config, request)
		}
		if err := execbroker.ServeProduction(ctx, config); err != nil {
			return brokerError(stderr)
		}
		return 0
	}
	if len(args) >= 2 && args[0] == "hook" {
		return runHook(args[1:], stdin, stdout, stderr)
	}
	if len(args) == 3 && args[0] == "__exec" && args[1] == "--ticket" {
		return runTicket(args[2], stdout, stderr)
	}
	if len(args) == 1 && args[0] == "--help" {
		_, _ = io.WriteString(stdout, helpText)
		return 0
	}
	if len(args) == 1 && args[0] == "--version" {
		_, _ = fmt.Fprintf(
			stdout,
			"permitmark %s (%s, %s, %s/%s)\n",
			Version,
			Commit,
			runtime.Version(),
			runtime.GOOS,
			runtime.GOARCH,
		)
		return 0
	}
	return runPublic(args, stdin, stdout, stderr)
}

func runHook(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	raw, err := io.ReadAll(io.LimitReader(stdin, claudecode.MaxInputBytes+1))
	if err != nil || len(raw) > claudecode.MaxInputBytes {
		return hookContractError(stderr)
	}
	input, err := claudecode.DecodeInput(raw)
	if err != nil {
		return hookContractError(stderr)
	}
	mode := args[0]
	entropy := false
	if mode == "pre-tool-use" && len(args) == 2 && args[1] == "--scan-high-entropy" {
		entropy = true
	} else if len(args) != 1 {
		return hookContractError(stderr)
	}
	switch mode {
	case "pre-tool-use":
		if input.HookEventName != claudecode.PreToolUse {
			return hookContractError(stderr)
		}
		return runPreHook(input, entropy, stdout, stderr)
	case "post-tool-use":
		if input.HookEventName != claudecode.PostToolUse {
			return hookContractError(stderr)
		}
		return runPostHook(input, stdout, stderr)
	case "post-tool-use-failure":
		if input.HookEventName != claudecode.PostToolUseFailure {
			return hookContractError(stderr)
		}
		return runFailureHook(input, stdout, stderr)
	default:
		return hookContractError(stderr)
	}
}

func runPreHook(input claudecode.Input, entropy bool, stdout, stderr io.Writer) int {
	if !strings.Contains(input.ToolInput.Command, "{{pm:") {
		return writePre(stdout, stderr, claudecode.Allow, "No PermitMark placeholder present.", claudecode.WithCommand(input.ToolInput, input.ToolInput.Command))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	client, err := productionClient(ctx)
	if err != nil {
		return writePre(stdout, stderr, claudecode.Deny, "Denied by PermitMark: broker unavailable.", claudecode.BashInput{})
	}
	response, err := client.EvaluateAndIssue(ctx, execbroker.EvaluateRequest{Agent: "claude-code", Session: input.SessionID, Task: input.ToolUseID, WorkingDir: input.CWD, OriginalCommand: input.ToolInput.Command, EntropyOptIn: entropy})
	if err != nil {
		return writePre(stdout, stderr, claudecode.Deny, "Denied by PermitMark: governed request unavailable.", claudecode.BashInput{})
	}
	switch response.Decision {
	case "allow", "ask":
		expectedState := string(execbroker.StateIssuedAllow)
		if response.Decision == "ask" {
			expectedState = string(execbroker.StateIssuedAsk)
		}
		if response.TicketState != expectedState {
			return writePre(stdout, stderr, claudecode.Deny, "Denied by PermitMark: execution ticket is no longer claimable.", claudecode.BashInput{})
		}
		command, err := claudecode.TicketCommand(response.TicketID)
		if err != nil {
			return writePre(stdout, stderr, claudecode.Deny, "Denied by PermitMark: invalid execution ticket.", claudecode.BashInput{})
		}
		decision := claudecode.Allow
		reason := "Allowed by PermitMark rule " + response.PolicyRule + "."
		if response.Decision == "ask" {
			decision = claudecode.Ask
			reason = response.UserReason
			if reason == "" {
				reason = "Approval required by PermitMark rule " + response.PolicyRule + "."
			}
		}
		return writePre(stdout, stderr, decision, reason, claudecode.WithCommand(input.ToolInput, command))
	case "deny":
		return writePre(stdout, stderr, claudecode.Deny, "Denied by PermitMark rule "+response.PolicyRule+".", claudecode.BashInput{})
	default:
		return writePre(stdout, stderr, claudecode.Deny, "Denied by PermitMark: invalid broker response.", claudecode.BashInput{})
	}
}

func runPostHook(input claudecode.Input, stdout, stderr io.Writer) int {
	ticketID, err := claudecode.ParseTicketCommand(input.ToolInput.Command)
	if err != nil {
		return writeHookJSON(stdout, stderr, []byte("{}\n"))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	client, paths, err := productionClientAndPaths(ctx)
	if err != nil {
		return hookContractError(stderr)
	}
	correlation, err := client.Correlate(ctx, execbroker.CorrelateRequest{TicketID: ticketID, Session: input.SessionID, Task: input.ToolUseID})
	if err != nil || input.ToolResponse == nil {
		return hookContractError(stderr)
	}
	manager := execbroker.NewNativeValueResolver(paths.Catalog)
	safeStdout, safeStderr, err := execbroker.RescanStrings(ctx, input.ToolResponse.Stdout, input.ToolResponse.Stderr, correlation.SecretNames, correlation.EntropyOptIn, manager)
	if err != nil {
		return hookContractError(stderr)
	}
	replacement := *input.ToolResponse
	replacement.Stdout = safeStdout
	replacement.Stderr = safeStderr
	encoded, err := claudecode.EncodePostReplacement(replacement)
	if err != nil {
		return hookContractError(stderr)
	}
	return writeHookJSON(stdout, stderr, encoded)
}

func runFailureHook(input claudecode.Input, stdout, stderr io.Writer) int {
	ticketID, err := claudecode.ParseTicketCommand(input.ToolInput.Command)
	if err != nil {
		return writeHookJSON(stdout, stderr, []byte("{}\n"))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	client, paths, err := productionClientAndPaths(ctx)
	if err != nil {
		return hookContractError(stderr)
	}
	correlation, err := client.Correlate(ctx, execbroker.CorrelateRequest{TicketID: ticketID, Session: input.SessionID, Task: input.ToolUseID})
	if err != nil {
		return hookContractError(stderr)
	}
	manager := execbroker.NewNativeValueResolver(paths.Catalog)
	safeError, _, err := execbroker.RescanStrings(ctx, input.Error, "", correlation.SecretNames, correlation.EntropyOptIn, manager)
	if err != nil || safeError != input.Error {
		return hookContractError(stderr)
	}
	return writeHookJSON(stdout, stderr, []byte("{}\n"))
}

func runTicket(ticketID string, stdout, stderr io.Writer) int {
	if _, err := claudecode.TicketCommand(ticketID); err != nil {
		return usageError(stderr, "invalid execution ticket")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	client, paths, err := productionClientAndPaths(ctx)
	if err != nil {
		return brokerError(stderr)
	}
	nonce, err := executionNonce()
	if err != nil {
		return brokerError(stderr)
	}
	ticket, err := client.Claim(ctx, execbroker.ClaimRequest{TicketID: ticketID, OwnerPID: int64(os.Getpid()), OwnerStartNonce: nonce})
	if err != nil {
		return brokerError(stderr)
	}
	result, executionErr := execbroker.ExecuteClaimed(ctx, ticket, execbroker.NewNativeValueResolver(paths.Catalog), client.Health, stdout, stderr)
	if executionErr != nil {
		_ = client.Complete(ctx, ticketID, false)
		if errors.Is(executionErr, execbroker.ErrValueUnavailable) {
			return keychainError(stderr)
		}
		return brokerError(stderr)
	}
	if err := client.Complete(ctx, ticketID, true); err != nil {
		return brokerError(stderr)
	}
	return result.ExitCode
}

func productionClient(ctx context.Context) (execbroker.Client, error) {
	client, _, err := productionClientAndPaths(ctx)
	return client, err
}

func productionClientAndPaths(ctx context.Context) (execbroker.Client, platform.Paths, error) {
	paths, err := platform.ProductionPaths()
	if err != nil {
		return execbroker.Client{}, platform.Paths{}, err
	}
	if err := EnsureBroker(ctx); err != nil {
		return execbroker.Client{}, platform.Paths{}, err
	}
	client := execbroker.NewClient(paths.Socket)
	if err := client.Health(ctx); err != nil {
		return execbroker.Client{}, platform.Paths{}, err
	}
	return client, paths, nil
}

func executionNonce() (string, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(value[:]), nil
}

func writePre(stdout, stderr io.Writer, decision claudecode.Decision, reason string, updated claudecode.BashInput) int {
	var pointer *claudecode.BashInput
	if decision != claudecode.Deny {
		pointer = &updated
	}
	encoded, err := claudecode.EncodePreDecision(decision, reason, pointer)
	if err != nil {
		return hookContractError(stderr)
	}
	return writeHookJSON(stdout, stderr, encoded)
}

func writeHookJSON(stdout, stderr io.Writer, encoded []byte) int {
	if _, err := stdout.Write(encoded); err != nil {
		return hookContractError(stderr)
	}
	return 0
}

func hookContractError(stderr io.Writer) int {
	_, _ = io.WriteString(stderr, "permitmark: unsupported Claude Code hook contract: governed command blocked\n")
	return 2
}

// EnsureBroker starts the same installed binary once under the production
// per-user startup lock. It intentionally accepts no state-root override.
func EnsureBroker(ctx context.Context) error {
	paths, err := platform.ProductionPaths()
	if err != nil {
		return err
	}
	if layoutErr := platform.EnsureLayout(paths); layoutErr != nil {
		return layoutErr
	}
	if fileErr := platform.EnsurePrivateFile(paths.RuntimeDB); fileErr != nil {
		return fileErr
	}
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	executable, err = filepath.EvalSymlinks(executable)
	if err != nil {
		return err
	}
	return execbroker.EnsureProductionRunning(ctx, paths.Socket, filepath.Join(paths.RuntimeRoot, "startup.lock"), executable)
}

func brokerError(stderr io.Writer) int {
	_, _ = io.WriteString(stderr, "permitmark: broker unavailable; command not executed: unavailable\n")
	return 8
}

func usageError(stderr io.Writer, message string) int {
	_, _ = fmt.Fprintf(stderr, "permitmark: usage error: %s\n", message)
	return 2
}
