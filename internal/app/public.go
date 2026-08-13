package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/lokomotifai/permitmark/internal/execbroker"
	"github.com/lokomotifai/permitmark/internal/platform"
)

func runPublic(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return usageError(stderr, "a command is required")
	}
	switch args[0] {
	case "init":
		return runInit(args[1:], stdout, stderr)
	case "set":
		return runSet(args[1:], stdin, stdout, stderr)
	case "run":
		return runDirect(args[1:], stdout, stderr)
	case "verify":
		return runVerify(args[1:], stdout, stderr)
	case "dashboard":
		return runDashboard(args[1:], stdout, stderr)
	default:
		return usageError(stderr, "unknown command")
	}
}

func runDashboard(args []string, stdout, stderr io.Writer) int {
	port := 3219
	portSet := false
	open := false
	for len(args) > 0 {
		switch args[0] {
		case "--open":
			if open {
				return usageError(stderr, "--open may be specified once")
			}
			open = true
			args = args[1:]
		case "--port":
			if len(args) < 2 || args[1] == "" || strings.HasPrefix(args[1], "+") || strings.HasPrefix(args[1], "0") {
				return usageError(stderr, "invalid dashboard port")
			}
			parsed, err := strconv.Atoi(args[1])
			if err != nil || parsed < 1 || parsed > 65535 || portSet {
				return usageError(stderr, "invalid dashboard port")
			}
			port, portSet = parsed, true
			args = args[2:]
		default:
			return usageError(stderr, "unknown dashboard option")
		}
	}
	cwd, err := os.Getwd()
	if err != nil {
		return internalError(stderr)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client, err := productionClient(ctx)
	if err != nil {
		return brokerError(stderr)
	}
	response, err := client.StartDashboard(ctx, execbroker.DashboardStartRequest{Port: port, WorkingDir: cwd})
	if err != nil {
		if execbroker.IsDashboardConflict(err) {
			return usageError(stderr, "dashboard already runs with different settings")
		}
		return brokerError(stderr)
	}
	if _, err := fmt.Fprintf(stdout, "%s\nready: %t\n", response.URL, response.Ready); err != nil {
		return 1
	}
	if open && openDashboardURL(response.URL) != nil {
		return internalError(stderr)
	}
	return 0
}

func openDashboardURL(url string) error {
	var command *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		command = exec.Command("open", url)
	case "linux":
		command = exec.Command("xdg-open", url)
	case "windows":
		command = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		return errors.New("unsupported browser launcher")
	}
	return command.Start()
}

func runInit(args []string, stdout, stderr io.Writer) int {
	policyPath := ""
	scope := "project"
	for len(args) > 0 {
		if len(args) < 2 {
			return usageError(stderr, "init option requires a value")
		}
		switch args[0] {
		case "--policy":
			if policyPath != "" {
				return usageError(stderr, "--policy may be specified once")
			}
			policyPath = args[1]
		case "--claude-scope":
			if args[1] != "project" && args[1] != "local" && args[1] != "user" {
				return usageError(stderr, "invalid --claude-scope")
			}
			scope = args[1]
		default:
			return usageError(stderr, "unknown init option")
		}
		args = args[2:]
	}
	cwd, err := os.Getwd()
	if err != nil {
		return internalError(stderr)
	}
	paths, err := platform.ProductionPaths()
	if err != nil {
		return internalError(stderr)
	}
	names, err := execbroker.ManagedNames(paths.Catalog)
	if err != nil {
		return keychainError(stderr)
	}
	projectPlan, err := prepareProjectFiles(cwd, scope, names)
	if err != nil {
		return policyInvalid(stderr, "project configuration conflict")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if _, err := (execbroker.OSFilePolicyLoader{}).Load(ctx, policyPath, cwd); err != nil {
		return policyInvalid(stderr, "selected policy is unavailable")
	}
	if err := platform.EnsureLayout(paths); err != nil {
		return internalError(stderr)
	}
	if _, err := execbroker.InitializeProductionStores(ctx, productionConfig(paths)); err != nil {
		return initializationError(stderr, err)
	}
	if err := applyProjectFiles(&projectPlan); err != nil {
		return internalError(stderr)
	}
	if err := EnsureBroker(ctx); err != nil {
		restoreProjectFiles(projectPlan)
		return brokerError(stderr)
	}
	if _, err := fmt.Fprintf(stdout, "permitmark: initialized\nsettings: %s\ninstructions: %s\n", projectPlan.settings.path, projectPlan.claudeMD.path); err != nil {
		return 1
	}
	return 0
}

func runSet(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) != 1 {
		return usageError(stderr, "set requires exactly one NAME and reads the value from stdin")
	}
	if err := execbroker.ValidateManagedName(args[0]); err != nil {
		return usageError(stderr, "invalid secret name")
	}
	paths, err := platform.ProductionPaths()
	if err != nil {
		return keychainError(stderr)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if storeErr := execbroker.StoreManagedInput(ctx, paths.Catalog, args[0], stdin); storeErr != nil {
		if execbroker.ClassifyCLIError(storeErr) == execbroker.CLIErrorInvalidInput {
			return usageError(stderr, "invalid secret input")
		}
		return keychainError(stderr)
	}
	names, err := execbroker.ManagedNames(paths.Catalog)
	if err != nil {
		return keychainError(stderr)
	}
	if err := refreshCurrentClaudeMD(names); err != nil {
		return internalError(stderr)
	}
	if _, err := fmt.Fprintf(stdout, "permitmark: stored %s\n", args[0]); err != nil {
		return 1
	}
	return 0
}

func runDirect(args []string, stdout, stderr io.Writer) int {
	policyPath := ""
	agent := "local-cli"
	task := ""
	entropy := false
	separator := -1
	for index, argument := range args {
		if argument == "--" {
			separator = index
			break
		}
	}
	if separator < 0 || separator == len(args)-1 {
		return usageError(stderr, "run requires -- COMMAND [ARG...]")
	}
	options := args[:separator]
	arguments := append([]string(nil), args[separator+1:]...)
	for len(options) > 0 {
		switch options[0] {
		case "--scan-high-entropy":
			entropy = true
			options = options[1:]
		case "--policy", "--agent", "--task":
			if len(options) < 2 {
				return usageError(stderr, "run option requires a value")
			}
			switch options[0] {
			case "--policy":
				policyPath = options[1]
			case "--agent":
				agent = options[1]
			case "--task":
				task = options[1]
			}
			options = options[2:]
		default:
			return usageError(stderr, "unknown run option")
		}
	}
	if err := execbroker.ValidateAgentID(agent); err != nil {
		return usageError(stderr, "invalid --agent")
	}
	if task == "" {
		generated, err := execbroker.NewMetadataID()
		if err != nil {
			return internalError(stderr)
		}
		task = generated
	}
	if err := execbroker.ValidateTaskID(task); err != nil {
		return usageError(stderr, "invalid --task")
	}
	if err := execbroker.ValidateDirectArguments(arguments); err != nil {
		return usageError(stderr, "run requires at least one valid PermitMark placeholder")
	}
	cwd, err := os.Getwd()
	if err != nil {
		return internalError(stderr)
	}
	if policyPath != "" && !filepath.IsAbs(policyPath) {
		policyPath, err = filepath.Abs(policyPath)
		if err != nil {
			return usageError(stderr, "invalid --policy path")
		}
	}
	session, err := execbroker.NewMetadataID()
	if err != nil {
		return internalError(stderr)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	client, paths, err := productionClientAndPaths(ctx)
	if err != nil {
		return brokerError(stderr)
	}
	response, err := client.EvaluateAndIssue(ctx, execbroker.EvaluateRequest{Agent: agent, Session: session, Task: task, WorkingDir: cwd, ExplicitPolicyPath: policyPath, DirectArguments: arguments, EntropyOptIn: entropy})
	if err != nil {
		return evaluateError(stderr, err)
	}
	if response.Decision != "allow" {
		return accessDenied(stderr, response.PolicyRule)
	}
	nonce, err := executionNonce()
	if err != nil {
		return brokerError(stderr)
	}
	ticket, err := client.Claim(ctx, execbroker.ClaimRequest{TicketID: response.TicketID, OwnerPID: int64(os.Getpid()), OwnerStartNonce: nonce})
	if err != nil {
		return evaluateError(stderr, err)
	}
	result, executionErr := execbroker.ExecuteClaimed(ctx, ticket, execbroker.NewNativeValueResolver(paths.Catalog), client.Health, stdout, stderr)
	if executionErr != nil {
		_ = client.Complete(context.WithoutCancel(ctx), ticket.ID, false)
		if errors.Is(executionErr, execbroker.ErrValueUnavailable) {
			return keychainError(stderr)
		}
		return brokerError(stderr)
	}
	_ = client.Complete(context.WithoutCancel(ctx), ticket.ID, true)
	return result.ExitCode
}

func runVerify(args []string, stdout, stderr io.Writer) int {
	jsonOutput := false
	if len(args) == 1 && args[0] == "--json" {
		jsonOutput = true
	} else if len(args) != 0 {
		return usageError(stderr, "verify accepts only --json")
	}
	paths, err := platform.ProductionPaths()
	if err != nil {
		return verificationError(stderr)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	result, err := execbroker.VerifyProductionEvidence(ctx, paths.EvidenceDB, paths.Catalog)
	if err != nil {
		return verificationError(stderr)
	}
	if jsonOutput {
		encoded, err := execbroker.FormatVerificationJSON(result)
		if err != nil {
			return verificationError(stderr)
		}
		encoded = append(encoded, '\n')
		if _, err := stdout.Write(encoded); err != nil {
			return 1
		}
		return 0
	}
	if _, err := io.WriteString(stdout, execbroker.FormatVerificationHuman(result)); err != nil {
		return 1
	}
	return 0
}

func refreshCurrentClaudeMD(names []string) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	path := filepath.Join(cwd, "CLAUDE.md")
	data, err := readOptionalFile(path)
	if err != nil {
		return err
	}
	if !strings.Contains(string(data), claudeBlockStart) {
		return nil
	}
	updated, err := mergedClaudeMD(path, names)
	if err != nil {
		return err
	}
	plan := projectFilePlan{path: path, before: data, after: updated, existed: true}
	return applyProjectFile(&plan)
}

func productionConfig(paths platform.Paths) execbroker.ProductionConfig {
	return execbroker.ProductionConfig{Endpoint: paths.Socket, RuntimeDB: paths.RuntimeDB, EvidenceDB: paths.EvidenceDB, Catalog: paths.Catalog}
}

func evaluateError(stderr io.Writer, err error) int {
	switch execbroker.ClassifyCLIError(err) {
	case execbroker.CLIErrorPolicy:
		return policyInvalid(stderr, "selected policy is unavailable")
	case execbroker.CLIErrorEvidence:
		return evidenceError(stderr)
	}
	return brokerError(stderr)
}

func initializationError(stderr io.Writer, err error) int {
	if execbroker.ClassifyCLIError(err) == execbroker.CLIErrorKeychain {
		return keychainError(stderr)
	}
	return evidenceError(stderr)
}

func accessDenied(stderr io.Writer, rule string) int {
	rule = execbroker.SafeRuleID(rule)
	_, _ = fmt.Fprintf(stderr, "permitmark: access denied: rule %s\n", rule)
	return 3
}

func policyInvalid(stderr io.Writer, suffix string) int {
	_, _ = fmt.Fprintf(stderr, "permitmark: policy invalid: %s\n", suffix)
	return 4
}

func keychainError(stderr io.Writer) int {
	_, _ = io.WriteString(stderr, "permitmark: keychain unavailable; command not executed: unavailable\n")
	return 5
}

func evidenceError(stderr io.Writer) int {
	_, _ = io.WriteString(stderr, "permitmark: evidence unavailable; command not executed: unavailable\n")
	return 6
}

func verificationError(stderr io.Writer) int {
	_, _ = io.WriteString(stderr, "permitmark: evidence verification failed: verification_failed\n")
	return 7
}

func internalError(stderr io.Writer) int {
	_, _ = io.WriteString(stderr, "permitmark: internal error; governed execution stopped safely\n")
	return 1
}
