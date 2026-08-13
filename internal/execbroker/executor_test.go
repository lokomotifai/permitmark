package execbroker

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/lokomotifai/permitmark/internal/core"
	"github.com/lokomotifai/permitmark/test/fixtures"
)

type executionValues map[string][]byte

func (values executionValues) Get(_ context.Context, name string) ([]byte, error) {
	value, ok := values[name]
	if !ok {
		return nil, errors.New("fixture missing")
	}
	return append([]byte(nil), value...), nil
}

func TestExecuteClaimedRedactsSeparateStreamsAndPreservesExit(t *testing.T) {
	value := fixtures.SyntheticValue("wp07-executor")
	encoded := base64.StdEncoding.EncodeToString(value)
	ticket := executionTicket(`printf '%s' "${PERMITMARK_SECRET_0}"; printf '%s' "` + encoded + `" >&2; exit 17`)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	result, err := ExecuteClaimed(context.Background(), ticket, executionValues{"ALPHA_SECRET": value}, func(context.Context) error { return nil }, &stdout, &stderr)
	if err != nil {
		t.Fatal(err)
	}
	if result.ExitCode != 17 {
		t.Fatalf("exit=%d", result.ExitCode)
	}
	if stdout.String() != "[PERMITMARK_REDACTED:ALPHA_SECRET]" || stderr.String() != "[PERMITMARK_REDACTED:ALPHA_SECRET]" {
		t.Fatalf("stdout=%q stderr=%q", stdout.String(), stderr.String())
	}
	if bytes.Contains(stdout.Bytes(), value) || bytes.Contains(stderr.Bytes(), value) {
		t.Fatal("managed value reached output")
	}
}

func TestExecuteClaimedResolvesAllBeforeChildStart(t *testing.T) {
	ticket := executionTicket(`printf '%s%s%s' child-started "${PERMITMARK_SECRET_0}" "${PERMITMARK_SECRET_1}"`)
	ticket.SecretNames = []string{"ALPHA_SECRET", "BETA_SECRET"}
	var output bytes.Buffer
	_, err := ExecuteClaimed(context.Background(), ticket, executionValues{"ALPHA_SECRET": fixtures.SyntheticValue("wp07-one")}, func(context.Context) error { return nil }, &output, io.Discard)
	if !errors.Is(err, ErrExecutionUnsafe) {
		t.Fatalf("error=%v", err)
	}
	if output.Len() != 0 {
		t.Fatalf("child started before all values resolved: %q", output.String())
	}
}

func TestExecuteClaimedSupervisorLossKillsProcessGroup(t *testing.T) {
	value := fixtures.SyntheticValue("wp07-supervisor")
	ticket := executionTicket(`printf child-started; sleep 5; printf '%s' "${PERMITMARK_SECRET_0}"`)
	var probes atomic.Int64
	started := time.Now()
	var output bytes.Buffer
	_, err := ExecuteClaimed(context.Background(), ticket, executionValues{"ALPHA_SECRET": value}, func(context.Context) error {
		if probes.Add(1) > 2 {
			return errors.New("fixture supervisor loss")
		}
		return nil
	}, &output, io.Discard)
	if !errors.Is(err, ErrSupervisorLost) {
		t.Fatalf("error=%v", err)
	}
	if time.Since(started) > 2*time.Second {
		t.Fatal("process group was not killed promptly")
	}
	if bytes.Contains(output.Bytes(), value) {
		t.Fatal("managed value emitted after supervisor loss")
	}
}

func TestExecuteClaimedDirectArgumentsAreLiteralAndRedacted(t *testing.T) {
	t.Setenv("PERMITMARK_WP08_DIRECT_HELPER", "1")
	value := fixtures.SyntheticValue("wp08-direct")
	marker := filepath.Join(t.TempDir(), "shell-must-not-create")
	arguments := []string{os.Args[0], "-test.run=TestDirectArgumentHelper", "--", "literal;$(touch " + marker + ")", "{{pm:ALPHA_SECRET}}"}
	rendered, err := core.RenderArgv(arguments)
	if err != nil {
		t.Fatal(err)
	}
	ticket := executionTicket(rendered)
	ticket.OriginalCommand = rendered
	ticket.DirectArguments = arguments
	var stdout bytes.Buffer
	result, err := ExecuteClaimed(context.Background(), ticket, executionValues{"ALPHA_SECRET": value}, func(context.Context) error { return nil }, &stdout, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if result.ExitCode != 0 || stdout.String() != "literal;$(touch "+marker+")|[PERMITMARK_REDACTED:ALPHA_SECRET]" {
		t.Fatalf("exit=%d stdout=%q", result.ExitCode, stdout.String())
	}
	if _, err := os.Stat(marker); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("direct argument was interpreted by a shell: %v", err)
	}
}

func TestDirectArgumentHelper(t *testing.T) {
	if os.Getenv("PERMITMARK_WP08_DIRECT_HELPER") != "1" {
		return
	}
	separator := -1
	for index, argument := range os.Args {
		if argument == "--" {
			separator = index
			break
		}
	}
	if separator < 0 || separator+2 >= len(os.Args) {
		os.Exit(93)
	}
	_, _ = os.Stdout.WriteString(strings.Join(os.Args[separator+1:], "|"))
	os.Exit(0)
}

func TestPostToolRescanUsesNamesWithoutIPCValues(t *testing.T) {
	value := fixtures.SyntheticValue("wp07-post-rescan")
	encoded := base64.RawURLEncoding.EncodeToString(value)
	stdout, stderr, err := RescanStrings(context.Background(), string(value), encoded, []string{"ALPHA_SECRET"}, false, executionValues{"ALPHA_SECRET": value})
	if err != nil {
		t.Fatal(err)
	}
	if stdout != "[PERMITMARK_REDACTED:ALPHA_SECRET]" || stderr != "[PERMITMARK_REDACTED:ALPHA_SECRET]" {
		t.Fatalf("stdout=%q stderr=%q", stdout, stderr)
	}
}

func executionTicket(command string) Ticket {
	return Ticket{
		ID:               "018f0000-0000-7000-8000-000000000001",
		RewrittenCommand: command,
		WorkingDir:       os.TempDir(),
		SecretNames:      []string{"ALPHA_SECRET"},
		State:            StateClaimed,
	}
}
