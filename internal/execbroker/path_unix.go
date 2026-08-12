//go:build !windows

package execbroker

import "strings"

func isLocalAbsolutePath(value string) bool { return strings.HasPrefix(value, "/") }
