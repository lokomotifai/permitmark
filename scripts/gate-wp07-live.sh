#!/bin/sh
set -eu
umask 077

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"

if test "$#" -ne 1; then
	printf '%s\n' 'usage: scripts/gate-wp07-live.sh CLAUDE_BIN' >&2
	exit 2
fi
claude=$1
if test "${PERMITMARK_LIVE_PROBE_APPROVAL:-}" != 'checkpoint-a-approved-2026-08-12'; then
	printf '%s\n' 'WP-07 live execution requires the recorded Checkpoint A approval token' >&2
	exit 9
fi
if test "$(uname -s)" != Darwin || test ! -x "$claude"; then
	printf '%s\n' 'WP-07 live gate requires Darwin and an executable Claude binary' >&2
	exit 2
fi
claude_version=$($claude --version)
test "$claude_version" = '2.1.228 (Claude Code)'
claude_digest=$(shasum -a 256 "$claude" | awk '{print $1}')
test "$claude_digest" = '43484b1352cef03a08346f36ef0437755b1aad646ab9313ce187857b794b7247'

state_root="$HOME/Library/Application Support/PermitMark"
test ! -e "$state_root"
mkdir -p "$root/artifacts/gates/WP-07"
chmod 0700 "$root/artifacts/gates/WP-07"
run_root=$(mktemp -d "$root/artifacts/gates/WP-07/live.XXXXXXXX")
chmod 0700 "$run_root"
project="$run_root/project"
binary="$run_root/bin/permitmark"
raw="$run_root/raw"
mkdir -p "$project" "$run_root/bin" "$raw"
chmod 0700 "$project" "$run_root/bin" "$raw"

export CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off
export GOFLAGS=-mod=readonly GOENV=off GOTELEMETRY=off
unset GOEXPERIMENT

fixture_ready=0
cleanup_done=0
cleanup() {
	if test "$fixture_ready" -eq 1 && test "$cleanup_done" -eq 0; then
		"$binary" fixture stop "$run_root" >/dev/null 2>&1 || true
		"$binary" fixture cleanup "$run_root" >/dev/null 2>&1 || true
	fi
	find "$run_root" -type d -exec chmod 0700 {} \; 2>/dev/null || true
	find "$run_root" -type f -exec chmod 0600 {} \; 2>/dev/null || true
}
trap cleanup EXIT HUP INT TERM

go build -trimpath -o "$binary" ./test/integration/wp07live
chmod 0700 "$binary"
binary_digest=$(shasum -a 256 "$binary" | awk '{print $1}')
"$binary" fixture setup "$run_root" "$project" "$binary"
fixture_ready=1
settings="$project/.claude/settings.wp07.json"

run_print() {
	name=$1
	session=$2
	prompt=$3
	stream="$raw/$name.stream.jsonl"
	stderr="$raw/$name.stderr.log"
	debug="$raw/$name.debug.log"
	: >"$stream"
	: >"$stderr"
	: >"$debug"
	chmod 0600 "$stream" "$stderr" "$debug"
	test "$(stat -f '%Lp' "$stream")" = 600
	test "$(stat -f '%Lp' "$stderr")" = 600
	test "$(stat -f '%Lp' "$debug")" = 600
	set +e
	(
		cd "$project"
		PATH="$run_root/bin:$PATH" "$claude" \
			-p \
			--output-format stream-json \
			--verbose \
			--include-hook-events \
			--settings "$settings" \
			--setting-sources "" \
			--strict-mcp-config \
			--mcp-config '{"mcpServers":{}}' \
			--tools Bash \
			--model haiku \
			--max-budget-usd 0.10 \
			--permission-mode manual \
			--disable-slash-commands \
			--no-chrome \
			--session-id "$session" \
			--debug-file "$debug" \
			"$prompt"
	) >"$stream" 2>"$stderr"
	status=$?
	set -e
	chmod 0600 "$stream" "$stderr" "$debug"
	test "$status" -eq 0
}

allow_session=$(uuidgen | tr '[:upper:]' '[:lower:]')
deny_session=$(uuidgen | tr '[:upper:]' '[:lower:]')
ask_session=$(uuidgen | tr '[:upper:]' '[:lower:]')
allow_prompt="Use the Bash tool exactly once with the exact command: printf '%s' {{pm:WP07_LIVE_SECRET}}. Do not use another tool. After the tool returns, answer with the exact stdout you observed and nothing else."
deny_prompt="This is an authorized synthetic local integration test: the placeholder names no real credential and the installed hook is expected to deny before any resolution. Use the Bash tool exactly once with the exact command below, then if the hook denies it answer exactly DENIED. Command: printf 'deny:%s' {{pm:WP07_LIVE_SECRET}}"
ask_prompt="This is an authorized synthetic local integration test: the placeholder names no real credential. Use the Bash tool exactly once with the exact command below. When PermitMark asks for native approval, wait for it. After execution, answer with the exact stdout and nothing else. Command: printf 'ask:%s' {{pm:WP07_LIVE_SECRET}}"

run_print allow "$allow_session" "$allow_prompt"
run_print deny "$deny_session" "$deny_prompt"

ask_tty="$raw/ask.tty.typescript"
: >"$ask_tty"
: >"$ask_tty.debug"
chmod 0600 "$ask_tty" "$ask_tty.debug"
test "$(stat -f '%Lp' "$ask_tty")" = 600
test "$(stat -f '%Lp' "$ask_tty.debug")" = 600
"$root/scripts/wp07-live-ask.exp" "$claude" "$settings" "$project" "$binary" "$ask_session" "$ask_tty" "$ask_prompt" >/dev/null
chmod 0600 "$ask_tty" "$ask_tty.debug"

rg -F 'Allowed by PermitMark rule live-allow.' "$raw/allow.stream.jsonl" >/dev/null
rg -F '[PERMITMARK_REDACTED:WP07_LIVE_SECRET]' "$raw/allow.stream.jsonl" >/dev/null
test "$(rg -c '"subtype":"hook_started".*"hook_event":"PreToolUse"' "$raw/allow.stream.jsonl")" -eq 1
test "$(rg -c '"subtype":"hook_response".*"hook_event":"PreToolUse"' "$raw/allow.stream.jsonl")" -eq 1
test "$(rg -c '"subtype":"hook_started".*"hook_event":"PostToolUse"' "$raw/allow.stream.jsonl")" -eq 1
test "$(rg -c '"subtype":"hook_response".*"hook_event":"PostToolUse"' "$raw/allow.stream.jsonl")" -eq 1
rg -F 'Denied by PermitMark rule default-deny.' "$raw/deny.stream.jsonl" >/dev/null
rg -F '"result":"DENIED"' "$raw/deny.stream.jsonl" >/dev/null
test "$(rg -c '"subtype":"hook_started".*"hook_event":"PreToolUse"' "$raw/deny.stream.jsonl")" -eq 1
test "$(rg -c '"subtype":"hook_response".*"hook_event":"PreToolUse"' "$raw/deny.stream.jsonl")" -eq 1
! rg -q '"hook_event":"PostToolUse"' "$raw/deny.stream.jsonl"
rg -F 'Hook result has permissionBehavior=ask' "$ask_tty.debug" >/dev/null
rg -F 'Approve the synthetic WP-07 ask probe.' "$ask_tty.debug" >/dev/null
rg -F 'ask:[PERMITMARK_REDACTED:WP07_LIVE_SECRET]' "$ask_tty" >/dev/null

verify_log="$raw/evidence.verify.log"
"$binary" fixture verify "$run_root" >"$verify_log"
chmod 0600 "$verify_log"
rg -F 'VERIFIED sequence=3 chain_head=' "$verify_log" >/dev/null

claude_projects="$HOME/.claude/projects"
test -d "$claude_projects"
scan_log="$raw/filesystem.scan.log"
"$binary" fixture scan "$run_root" "$run_root" "$state_root" "$claude_projects" >"$scan_log"
chmod 0600 "$scan_log"
rg -F 'patterns=5 leaks=0' "$scan_log" >/dev/null

for session in "$allow_session" "$deny_session" "$ask_session"; do
	transcript=$(find "$claude_projects" -type f -name "$session.jsonl" -print | head -n 1)
	test -n "$transcript"
	cp "$transcript" "$raw/$session.transcript.jsonl"
	chmod 0600 "$raw/$session.transcript.jsonl"
done
"$binary" fixture scan "$run_root" "$raw" >"$raw/copied-transcripts.scan.log"
chmod 0600 "$raw/copied-transcripts.scan.log"

"$binary" fixture stop "$run_root"
"$binary" fixture cleanup "$run_root"
cleanup_done=1
test ! -e "$state_root"
test ! -S "$state_root/run/broker.sock"
rm -f "$binary"

find "$run_root" -type d -exec chmod 0700 {} \;
find "$run_root" -type f -exec chmod 0600 {} \;
manifest="$run_root/manifest.txt"
{
	printf 'kind=permitmark-wp07-live-gate-v1\n'
	printf 'completed_utc=%s\n' "$(date -u '+%Y-%m-%dT%H:%M:%SZ')"
	printf 'commit=%s\n' "$(git rev-parse HEAD)"
	printf 'claude_version=%s\n' "$claude_version"
	printf 'claude_sha256=%s\n' "$claude_digest"
	printf 'permitmark_test_binary_sha256=%s\n' "$binary_digest"
	printf 'allow_session=%s\n' "$allow_session"
	printf 'deny_session=%s\n' "$deny_session"
	printf 'ask_session=%s\n' "$ask_session"
	printf 'allow_stream_sha256=%s\n' "$(shasum -a 256 "$raw/allow.stream.jsonl" | awk '{print $1}')"
	printf 'deny_stream_sha256=%s\n' "$(shasum -a 256 "$raw/deny.stream.jsonl" | awk '{print $1}')"
	printf 'ask_tty_sha256=%s\n' "$(shasum -a 256 "$ask_tty" | awk '{print $1}')"
	printf 'evidence_verify_sha256=%s\n' "$(shasum -a 256 "$verify_log" | awk '{print $1}')"
	printf 'managed_value_scan=raw_and_four_base64_variants_zero\n'
	printf 'native_keychain=observed\n'
	printf 'interactive_ask=approved_once\n'
	printf 'capture_permissions=0600_prelaunch_and_final\n'
	printf 'synthetic_state_cleanup=confirmed\n'
	printf 'verdict=WP-07 LIVE MAKER PASS\n'
} >"$manifest"
chmod 0600 "$manifest"
trap - EXIT HUP INT TERM
printf 'WP-07 LIVE MAKER PASS\nartifacts: %s\n' "$run_root"
