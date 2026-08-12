//go:build !windows

package execbroker

const unixWatchdogScript = `( IFS= read -r _ <&3; kill -KILL 0 ) & pm_watchdog=$!; "$0" -c "$1" --; pm_status=$?; kill "$pm_watchdog" 2>/dev/null; wait "$pm_watchdog" 2>/dev/null; exit "$pm_status"`

func unixWatchdogArgs(bash, command string) []string {
	return []string{bash, "-c", unixWatchdogScript, bash, command}
}
