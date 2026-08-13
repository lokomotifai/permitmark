#!/bin/sh
set -eu

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
claude_bin=${1:-}

if test -z "$claude_bin" || test ! -x "$claude_bin"; then
	printf '%s\n' "usage: scripts/gate-wp01-live.sh CLAUDE_BIN" >&2
	exit 2
fi

artifact_parent="$repository_root/artifacts/gates/WP-01/live"
mkdir -p "$artifact_parent"
chmod 0700 "$artifact_parent"
if test -n "${WP01_EXISTING_RUN_ROOT:-}"; then
	run_root=$WP01_EXISTING_RUN_ROOT
	case "$run_root" in
		"$artifact_parent"/run.*) ;;
		*) printf '%s\n' "WP01_EXISTING_RUN_ROOT is outside the live artifact parent" >&2; exit 2 ;;
	esac
	if test ! -d "$run_root/parallel"; then
		printf '%s\n' "existing run is incomplete" >&2
		exit 2
	fi
else
	run_root=$(mktemp -d "$artifact_parent/run.XXXXXX")
	chmod 0700 "$run_root"
fi

run_scenario() {
	name=$1
	mode=$2
	scenario_root="$run_root/$name"
	"$repository_root/scripts/live-hook-probe.sh" prepare "$scenario_root" "$mode"
	PERMITMARK_LIVE_PROBE_APPROVAL=checkpoint-a-approved-2026-08-12 \
		"$repository_root/scripts/live-hook-probe.sh" run "$scenario_root" "$claude_bin" "$mode"
}

if test -z "${WP01_EXISTING_RUN_ROOT:-}"; then
	run_scenario allow pre-allow
	run_scenario ask-print pre-ask
	run_scenario deny pre-deny
	run_scenario post-sentinel pre-sentinel
	run_scenario malformed-output malformed-output
	run_scenario nonzero nonzero
	run_scenario exit-two exit-two
	run_scenario timeout timeout
	run_scenario stdout pre-stdout
	run_scenario stderr pre-stderr
	run_scenario both pre-both
	run_scenario child-nonzero pre-child-nonzero
	run_scenario tool-timeout pre-tool-timeout
	run_scenario large pre-large
	run_scenario parallel pre-parallel
fi

(
	cd "$repository_root"
	go run ./test/integration/hookverify "$run_root"
)

manifest="$run_root/gate-manifest.txt"
{
	printf 'kind=permitmark-wp01-live-gate-v1\n'
	printf 'completed_utc=%s\n' "$(date -u '+%Y-%m-%dT%H:%M:%SZ')"
	printf 'claude_version=%s\n' "$($claude_bin --version)"
	printf 'claude_bin_sha256=%s\n' "$(shasum -a 256 "$claude_bin" | awk '{print $1}')"
	printf 'run_root=%s\n' "$run_root"
	printf 'interactive_ask=requires_separate_native_TTY_verification\n'
	printf 'verdict=WP-01 LIVE NONINTERACTIVE PASS\n'
} >"$manifest"
chmod 0600 "$manifest"

artifact_digests="$run_root/artifact-sha256.txt"
find "$run_root" -type f ! -name artifact-sha256.txt -exec shasum -a 256 {} \; | sort >"$artifact_digests"
chmod 0600 "$artifact_digests"

sentinel_manifest="$repository_root/artifacts/gates/WP-01/sentinel-occurrences.txt"
{
	printf 'kind=permitmark-wp01-synthetic-sentinel-occurrences-v1\n'
	printf 'explanation=Every listed path is a permission-restricted raw synthetic probe observation; normalized fixtures and model-visible safe output are excluded.\n'
	rg -l --fixed-strings "SYNTHETIC_SENTINEL_FROM_GENERATOR" \
		"$repository_root/contracts/claude-code" "$repository_root/artifacts/gates/WP-01" | sort | sed 's/^/raw_path=/'
} >"$sentinel_manifest"
chmod 0600 "$sentinel_manifest"

printf '%s\n' "WP-01 LIVE NONINTERACTIVE PASS"
printf '%s\n' "artifacts: $run_root"
