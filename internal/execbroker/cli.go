package execbroker

import (
	"context"
	"crypto/rand"
	"errors"
	"io"
	"os"
	"time"

	"github.com/lokomotifai/permitmark/internal/core"
	"github.com/lokomotifai/permitmark/internal/evidence"
	"github.com/lokomotifai/permitmark/internal/ipc"
	"github.com/lokomotifai/permitmark/internal/secret"
)

type CLIErrorClass string

const (
	CLIErrorInvalidInput CLIErrorClass = "invalid_input"
	CLIErrorKeychain     CLIErrorClass = "keychain"
	CLIErrorEvidence     CLIErrorClass = "evidence"
	CLIErrorPolicy       CLIErrorClass = "policy"
	CLIErrorBroker       CLIErrorClass = "broker"
)

func ValidateManagedName(name string) error {
	_, err := core.ParseSecretName(name)
	return err
}

func SafeRuleID(rule string) string {
	if _, err := core.ParseRuleID(rule); err != nil {
		return "default-deny"
	}
	return rule
}

func StoreManagedInput(ctx context.Context, catalogPath, name string, input io.Reader) error {
	var value []byte
	var err error
	if terminal, ok := input.(*os.File); ok {
		value, err = secret.ReadInput(terminal)
	} else {
		value, err = secret.ReadValue(input)
	}
	if err != nil {
		return err
	}
	return secret.NewNative(catalogPath).SetOwned(ctx, name, value)
}

func ManagedNames(catalogPath string) ([]string, error) {
	entries, err := secret.NewNative(catalogPath).Names()
	if err != nil {
		return nil, err
	}
	names := make([]string, len(entries))
	for index := range entries {
		names[index] = entries[index].Name
	}
	return names, nil
}

func ValidateAgentID(agent string) error {
	_, err := core.ParseAgentID(agent)
	return err
}

func ValidateTaskID(task string) error {
	_, err := core.ParseTaskID(task)
	return err
}

func ValidateDirectArguments(arguments []string) error {
	rendered, err := core.RenderArgv(arguments)
	if err != nil {
		return err
	}
	parsed, err := core.ParsePlaceholders(rendered)
	if err != nil || len(parsed.Names()) == 0 {
		return core.NewError(core.ErrUnsafeCommand)
	}
	return nil
}

func NewMetadataID() (string, error) { return newUUIDv7(time.Now().UTC(), rand.Reader) }

func FormatVerificationHuman(result evidence.VerificationResult) string {
	return evidence.FormatHuman(result)
}

func FormatVerificationJSON(result evidence.VerificationResult) ([]byte, error) {
	return evidence.FormatJSON(result)
}

func ClassifyCLIError(err error) CLIErrorClass {
	if err == nil {
		return ""
	}
	if code, ok := ipc.RemoteErrorCode(err); ok {
		switch code {
		case "policy_invalid", "invalid_request":
			return CLIErrorPolicy
		case "evidence_unavailable":
			return CLIErrorEvidence
		default:
			return CLIErrorBroker
		}
	}
	if errors.Is(err, secret.ErrInvalidInput) {
		return CLIErrorInvalidInput
	}
	if errors.Is(err, secret.ErrNotFound) || errors.Is(err, secret.ErrLocked) || errors.Is(err, secret.ErrUnavailable) || errors.Is(err, secret.ErrPermission) || errors.Is(err, secret.ErrCorrupt) || errors.Is(err, secret.ErrCatalog) {
		return CLIErrorKeychain
	}
	var failure *evidence.Failure
	if errors.As(err, &failure) {
		return CLIErrorEvidence
	}
	return CLIErrorBroker
}

func IsDashboardConflict(err error) bool {
	if errors.Is(err, ErrDashboardConflict) {
		return true
	}
	code, ok := ipc.RemoteErrorCode(err)
	return ok && code == "dashboard_conflict"
}
