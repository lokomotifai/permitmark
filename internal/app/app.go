// Package app owns the Proofmark command-line boundary.
package app

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"

	"github.com/lokomotifai/proofmark/internal/execbroker"
	"github.com/lokomotifai/proofmark/internal/platform"
)

const helpText = `Proofmark governs local secret access and produces verifiable evidence.

Usage:
  proofmark --help
  proofmark --version
  proofmark init [--policy PATH] [--claude-scope project|local|user]
  proofmark set NAME
  proofmark run [--policy PATH] [--scan-high-entropy] [--agent AGENT] [--task TASK] -- COMMAND [ARG...]
  proofmark verify [--json]
  proofmark dashboard [--port PORT] [--open]

No public release exists yet. In this development build, only --help and
--version are available.
`

var (
	// Version and Commit are replaced by release linker flags after the release
	// milestone. Local builds deliberately identify themselves as dirty.
	Version = "0.0.0-dev"
	Commit  = "dirty"
)

// Run evaluates one CLI invocation without reading process-global streams.
// The WP-00 surface is intentionally state-free: it neither starts a broker nor
// opens files or network connections.
func Run(args []string, stdout, stderr io.Writer) int {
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
		if err := execbroker.ServeProduction(context.Background(), execbroker.ProductionConfig{Endpoint: paths.Socket, RuntimeDB: paths.RuntimeDB, EvidenceDB: paths.EvidenceDB, Catalog: paths.Catalog}); err != nil {
			return brokerError(stderr)
		}
		return 0
	}
	if len(args) != 1 {
		return usageError(stderr, "expected exactly one of --help or --version")
	}

	switch args[0] {
	case "--help":
		_, _ = io.WriteString(stdout, helpText)
		return 0
	case "--version":
		_, _ = fmt.Fprintf(
			stdout,
			"proofmark %s (%s, %s, %s/%s)\n",
			Version,
			Commit,
			runtime.Version(),
			runtime.GOOS,
			runtime.GOARCH,
		)
		return 0
	default:
		return usageError(stderr, "command is not available in this development milestone")
	}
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
	_, _ = io.WriteString(stderr, "proofmark: broker unavailable; command not executed: unavailable\n")
	return 8
}

func usageError(stderr io.Writer, message string) int {
	_, _ = fmt.Fprintf(stderr, "proofmark: usage error: %s\n", message)
	return 2
}
