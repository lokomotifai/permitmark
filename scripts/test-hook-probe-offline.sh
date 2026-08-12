#!/bin/sh
set -eu

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
temporary_root=$(mktemp -d /tmp/proofmark-hook-probe-offline.XXXXXX)
cleanup() {
	case "$temporary_root" in
		/tmp/proofmark-hook-probe-offline.*) rm -rf "$temporary_root" ;;
	esac
}
trap cleanup EXIT HUP INT TERM

prepared_root="$temporary_root/prepared"
"$repository_root/scripts/live-hook-probe.sh" prepare "$prepared_root" pre-allow

test -x "$prepared_root/bin/hookprobe"
test -s "$prepared_root/project/.claude/settings.probe.json"
test -s "$prepared_root/manifest.txt"
grep -q '^network_activity=none$' "$prepared_root/manifest.txt"
grep -q '^live_execution=not_performed_checkpoint_A_pending$' "$prepared_root/manifest.txt"

response=$(
	printf '%s\n' '{"hook_event_name":"PreToolUse","tool_name":"Bash","tool_input":{"command":"printf {{pm:EXAMPLE_API_KEY}}","timeout":120000,"run_in_background":false}}' |
		"$prepared_root/bin/hookprobe" \
		--capture-dir "$prepared_root/captures" \
		--mode pre-allow
)
printf '%s' "$response" | grep -q '"permissionDecision":"allow"'
printf '%s' "$response" | grep -q '"updatedInput"'
printf '%s' "$response" | grep -q 'PROOFMARK_PROBE_SAFE_OUTPUT'

test "$(find "$prepared_root/captures" -type f | wc -l | tr -d ' ')" -eq 2
find "$prepared_root/captures" -type f -exec stat -f '%Lp' {} \; | grep -vqv '^600$' && exit 1

printf '%s\n' "offline synthetic hook probe passed"
