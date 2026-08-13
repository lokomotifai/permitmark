package execbroker

import (
	"bytes"
	"context"

	"github.com/lokomotifai/permitmark/internal/core"
	"github.com/lokomotifai/permitmark/internal/redact"
	"github.com/lokomotifai/permitmark/internal/secret"
)

func RescanStrings(ctx context.Context, stdout, stderr string, names []string, entropy bool, resolver ValueResolver) (string, string, error) {
	if resolver == nil || len(names) == 0 || len(names) > core.MaxUniquePlaceholders {
		return "", "", ErrExecutionUnsafe
	}
	values := make([]redact.NamedValue, 0, len(names))
	for _, nameText := range names {
		name, err := core.ParseSecretName(nameText)
		if err != nil {
			zeroNamedValues(values)
			return "", "", ErrExecutionUnsafe
		}
		value, err := resolver.Get(ctx, nameText)
		if err != nil || secret.ValidateValue(value) != nil {
			secret.Zero(value)
			zeroNamedValues(values)
			return "", "", ErrExecutionUnsafe
		}
		values = append(values, redact.NamedValue{Name: name, Value: value})
	}
	var safeStdout bytes.Buffer
	var safeStderr bytes.Buffer
	coordinator, err := redact.NewCoordinator(&safeStdout, &safeStderr, values, redact.Options{ScanHighEntropy: entropy})
	if err != nil {
		return "", "", ErrExecutionUnsafe
	}
	if err := coordinator.Copy(bytes.NewBufferString(stdout), bytes.NewBufferString(stderr)); err != nil {
		return "", "", ErrExecutionUnsafe
	}
	if err := coordinator.Close(); err != nil {
		return "", "", ErrExecutionUnsafe
	}
	return safeStdout.String(), safeStderr.String(), nil
}
