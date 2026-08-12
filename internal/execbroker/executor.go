package execbroker

import (
	"context"
	"errors"
	"io"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/lokomotifai/proofmark/internal/core"
	"github.com/lokomotifai/proofmark/internal/redact"
	"github.com/lokomotifai/proofmark/internal/secret"
)

var (
	ErrExecutionUnsafe = errors.New("proofmark broker: governed execution failed safely")
	ErrSupervisorLost  = errors.New("proofmark broker: supervisor unavailable")
)

type ValueResolver interface {
	Get(context.Context, string) ([]byte, error)
}

type Heartbeat func(context.Context) error

func NewNativeValueResolver(catalogPath string) ValueResolver { return secret.NewNative(catalogPath) }

type ExecutionResult struct {
	ExitCode int
}

// ExecuteClaimed runs one already-claimed ticket. Managed values remain in
// memory owned by this Proofmark process and are never returned over IPC.
func ExecuteClaimed(ctx context.Context, ticket Ticket, resolver ValueResolver, heartbeat Heartbeat, stdout, stderr io.Writer) (ExecutionResult, error) {
	if resolver == nil || heartbeat == nil || stdout == nil || stderr == nil || validateExecutionTicket(ticket) != nil {
		return ExecutionResult{}, ErrExecutionUnsafe
	}
	if err := checkHeartbeat(ctx, heartbeat); err != nil {
		return ExecutionResult{}, err
	}

	values := make([][]byte, 0, len(ticket.SecretNames))
	defer func() {
		for _, value := range values {
			secret.Zero(value)
		}
	}()
	redactionValues := make([]redact.NamedValue, 0, len(ticket.SecretNames))
	for _, nameText := range ticket.SecretNames {
		name, err := core.ParseSecretName(nameText)
		if err != nil {
			zeroNamedValues(redactionValues)
			return ExecutionResult{}, ErrExecutionUnsafe
		}
		value, err := resolver.Get(ctx, nameText)
		if err != nil || secret.ValidateValue(value) != nil {
			secret.Zero(value)
			zeroNamedValues(redactionValues)
			return ExecutionResult{}, ErrExecutionUnsafe
		}
		values = append(values, value)
		redactionValues = append(redactionValues, redact.NamedValue{Name: name, Value: append([]byte(nil), value...)})
	}
	if err := checkHeartbeat(ctx, heartbeat); err != nil {
		zeroNamedValues(redactionValues)
		return ExecutionResult{}, err
	}

	environment := governedEnvironment(ticket.SecretNames, values)
	defer clearStrings(environment)
	child, childStdout, childStderr, err := startGovernedChild(ticket.RewrittenCommand, ticket.WorkingDir, environment)
	if err != nil {
		zeroNamedValues(redactionValues)
		return ExecutionResult{}, ErrExecutionUnsafe
	}

	coordinator, err := redact.NewCoordinator(stdout, stderr, redactionValues, redact.Options{
		ScanHighEntropy: ticket.EntropyOptIn,
		Cancel:          child.kill,
	})
	if err != nil {
		child.kill()
		_, _ = child.wait()
		return ExecutionResult{}, ErrExecutionUnsafe
	}

	heartbeatDone := make(chan error, 1)
	childDone := make(chan struct{})
	go superviseChild(ctx, heartbeat, child.kill, childDone, heartbeatDone)
	copyErr := coordinator.Copy(childStdout, childStderr)
	exitCode, waitErr := child.wait()
	close(childDone)
	heartbeatErr := <-heartbeatDone
	closeErr := coordinator.Close()
	if heartbeatErr != nil {
		return ExecutionResult{}, heartbeatErr
	}
	if copyErr != nil || closeErr != nil || waitErr != nil && exitCode < 0 {
		return ExecutionResult{}, ErrExecutionUnsafe
	}
	return ExecutionResult{ExitCode: exitCode}, nil
}

func validateExecutionTicket(ticket Ticket) error {
	if _, err := core.ParseExecutionID(ticket.ID); err != nil || ticket.State != StateClaimed || ticket.RewrittenCommand == "" || len(ticket.RewrittenCommand) > core.MaxCommandBytes || !validAbsolutePath(ticket.WorkingDir) || len(ticket.SecretNames) == 0 || len(ticket.SecretNames) > core.MaxUniquePlaceholders {
		return ErrExecutionUnsafe
	}
	if !sort.StringsAreSorted(ticket.SecretNames) {
		return ErrExecutionUnsafe
	}
	for index, name := range ticket.SecretNames {
		if _, err := core.ParseSecretName(name); err != nil || index > 0 && ticket.SecretNames[index-1] == name {
			return ErrExecutionUnsafe
		}
		slot := "PROOFMARK_SECRET_" + decimalString(index)
		if !strings.Contains(ticket.RewrittenCommand, "${"+slot+"}") {
			return ErrExecutionUnsafe
		}
	}
	return nil
}

func governedEnvironment(names []string, values [][]byte) []string {
	environment := make([]string, 0, len(os.Environ())+len(values))
	for _, entry := range os.Environ() {
		if !strings.HasPrefix(entry, "PROOFMARK_SECRET_") {
			environment = append(environment, entry)
		}
	}
	for index := range values {
		environment = append(environment, "PROOFMARK_SECRET_"+decimalString(index)+"="+string(values[index]))
	}
	return environment
}

func checkHeartbeat(ctx context.Context, heartbeat Heartbeat) error {
	probeCtx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
	defer cancel()
	if heartbeat(probeCtx) != nil {
		return ErrSupervisorLost
	}
	return nil
}

func superviseChild(ctx context.Context, heartbeat Heartbeat, kill func(), childDone <-chan struct{}, result chan<- error) {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-childDone:
			result <- nil
			return
		case <-ctx.Done():
			kill()
			result <- ErrSupervisorLost
			return
		case <-ticker.C:
			if err := checkHeartbeat(ctx, heartbeat); err != nil {
				kill()
				result <- err
				return
			}
		}
	}
}

func zeroNamedValues(values []redact.NamedValue) {
	for index := range values {
		secret.Zero(values[index].Value)
		values[index] = redact.NamedValue{}
	}
}

func clearStrings(values []string) {
	for index := range values {
		values[index] = ""
	}
}

func decimalString(value int) string {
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
