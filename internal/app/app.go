// Package app owns the Proofmark command-line boundary.
package app

import (
	"fmt"
	"io"
	"runtime"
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

func usageError(stderr io.Writer, message string) int {
	_, _ = fmt.Fprintf(stderr, "proofmark: usage error: %s\n", message)
	return 2
}
