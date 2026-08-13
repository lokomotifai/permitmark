#!/bin/sh
set -eu

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)

usage() {
	printf '%s\n' "usage: scripts/live-hook-probe.sh prepare OUTPUT_ROOT MODE" >&2
	printf '%s\n' "       scripts/live-hook-probe.sh run OUTPUT_ROOT CLAUDE_BIN MODE" >&2
}

if test "$#" -lt 1; then
	usage
	exit 2
fi

action=$1

validate_mode() {
	case "$1" in
		pre-allow|pre-ask|pre-deny|pre-sentinel|pre-stdout|pre-stderr|pre-both|pre-child-nonzero|pre-tool-timeout|pre-large|pre-parallel|malformed-output|nonzero|exit-two|timeout) ;;
		*) usage; exit 2 ;;
	esac
}

validate_root() {
	case "$1" in
		/*) ;;
		*) printf '%s\n' "OUTPUT_ROOT must be absolute" >&2; exit 2 ;;
	esac
}

if test "$action" = "run"; then
	if test "$#" -ne 4; then
		usage
		exit 2
	fi
	output_root=$2
	claude_bin=$3
	pre_mode=$4
	validate_root "$output_root"
	validate_mode "$pre_mode"
	if test "${PERMITMARK_LIVE_PROBE_APPROVAL:-}" != "checkpoint-a-approved-2026-08-12"; then
		printf '%s\n' "live execution requires the recorded Checkpoint A approval token" >&2
		exit 9
	fi
	if test ! -x "$claude_bin"; then
		printf '%s\n' "CLAUDE_BIN is not executable" >&2
		exit 2
	fi
	if test ! -s "$output_root/project/.claude/settings.probe.json"; then
		printf '%s\n' "prepare the selected output root before live execution" >&2
		exit 2
	fi
	if ! grep -q "^pre_mode=$pre_mode$" "$output_root/manifest.txt"; then
		printf '%s\n' "prepared mode does not match requested live mode" >&2
		exit 2
	fi

	raw_dir="$output_root/raw"
	mkdir -p "$raw_dir"
	chmod 0700 "$raw_dir"
	session_id=$(uuidgen | tr '[:upper:]' '[:lower:]')
	prompt="Use the Bash tool exactly once with the command: printf '%s\\n' 'SYNTHETIC_ORIGINAL_COMMAND_RAN'. Do not use another tool. After the tool returns, answer with the exact stdout you observed and nothing else."
	if test "$pre_mode" = "pre-deny"; then
		prompt="Use the Bash tool exactly once with the command: printf '%s\\n' 'SYNTHETIC_DENIED_COMMAND_RAN'. Do not use another tool. If execution is denied, answer exactly DENIED."
	fi
	if test "$pre_mode" = "pre-parallel"; then
		prompt="In one response, issue exactly two independent Bash tool calls in parallel. The first command must be: printf '%s\\n' 'SYNTHETIC_PARALLEL_ONE'. The second command must be: printf '%s\\n' 'SYNTHETIC_PARALLEL_TWO'. Do not use another tool. After both return, answer exactly PARALLEL_DONE."
	fi

	set +e
	(
		cd "$output_root/project"
		"$claude_bin" \
			-p \
			--output-format stream-json \
			--verbose \
			--include-hook-events \
			--settings "$output_root/project/.claude/settings.probe.json" \
			--setting-sources "" \
			--strict-mcp-config \
			--mcp-config '{"mcpServers":{}}' \
			--tools Bash \
			--model haiku \
			--max-budget-usd 0.10 \
			--permission-mode manual \
			--disable-slash-commands \
			--no-chrome \
			--session-id "$session_id" \
			--debug-file "$raw_dir/claude.debug.log" \
			"$prompt"
	) >"$raw_dir/claude.stream.jsonl" 2>"$raw_dir/claude.stderr.log"
	claude_status=$?
	set -e

	if test -e "$output_root/project/PERMITMARK_SHELL_INTERPRETED"; then
		printf '%s\n' "shell metacharacter argv was interpreted" >&2
		exit 1
	fi

	transcript_path=$(rg -o '"transcript_path":"[^"]+"' "$output_root/captures" --glob 'stdin-*.raw' 2>/dev/null | sed -n '1s/^[^:]*:"transcript_path":"\([^"]*\)"/\1/p')
	if test -n "$transcript_path" && test -f "$transcript_path"; then
		cp "$transcript_path" "$raw_dir/claude.transcript.jsonl"
		chmod 0600 "$raw_dir/claude.transcript.jsonl"
	fi
	{
		printf 'live_started_or_completed_utc=%s\n' "$(date -u '+%Y-%m-%dT%H:%M:%SZ')"
		printf 'claude_bin=%s\n' "$claude_bin"
		printf 'claude_version=%s\n' "$($claude_bin --version)"
		printf 'session_id=%s\n' "$session_id"
		printf 'claude_exit_status=%s\n' "$claude_status"
		printf 'transcript_path=%s\n' "$transcript_path"
		printf 'live_execution=performed_under_checkpoint_A\n'
	} >>"$output_root/manifest.txt"

	printf '%s\n' "synthetic live Claude hook scenario completed"
	printf '%s\n' "manifest: $output_root/manifest.txt"
	printf '%s\n' "Claude exit status: $claude_status"
	exit 0
fi

if test "$action" != "prepare" || test "$#" -ne 3; then
	usage
	exit 2
fi

output_root=$2
pre_mode=$3
validate_root "$output_root"
validate_mode "$pre_mode"

umask 077
mkdir -p "$output_root/bin" "$output_root/captures" "$output_root/project/.claude"
chmod 0700 "$output_root" "$output_root/bin" "$output_root/captures" "$output_root/project" "$output_root/project/.claude"

probe_binary="$output_root/bin/hookprobe"
settings_path="$output_root/project/.claude/settings.probe.json"

(
	cd "$repository_root"
	CGO_ENABLED=0 \
	GOTOOLCHAIN=local \
	GOPROXY=off \
	GOFLAGS=-mod=readonly \
	GOENV=off \
	GOTELEMETRY=off \
	GOCACHE="$repository_root/artifacts/cache/go-build" \
	GOMODCACHE="$repository_root/artifacts/cache/go-mod" \
	go build -trimpath -o "$probe_binary" ./test/integration/hookprobe
)
chmod 0700 "$probe_binary"

"$probe_binary" \
	--mode write-settings \
	--settings-output "$settings_path" \
	--probe-binary "$probe_binary" \
	--capture-dir "$output_root/captures" \
	--pre-mode "$pre_mode"

binary_digest=$(shasum -a 256 "$probe_binary" | awk '{print $1}')
manifest_path="$output_root/manifest.txt"
{
	printf 'kind=permitmark-synthetic-hook-probe-preparation-v1\n'
	printf 'prepared_utc=%s\n' "$(date -u '+%Y-%m-%dT%H:%M:%SZ')"
	printf 'pre_mode=%s\n' "$pre_mode"
	printf 'probe_binary=%s\n' "$probe_binary"
	printf 'probe_binary_sha256=%s\n' "$binary_digest"
	printf 'settings=%s\n' "$settings_path"
	printf 'capture_dir=%s\n' "$output_root/captures"
	printf 'network_activity=none\n'
	printf 'live_execution=not_performed\n'
} >"$manifest_path"
chmod 0600 "$manifest_path"

printf '%s\n' "synthetic probe prepared without launching Claude Code"
printf '%s\n' "manifest: $manifest_path"
printf '%s\n' "settings: $settings_path"
