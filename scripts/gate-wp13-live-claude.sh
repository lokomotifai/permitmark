#!/bin/sh
set -eu
umask 077

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repository_root"

if test "${PERMITMARK_WP13_LIVE_CLAUDE_APPROVAL:-}" != 'approved-2026-08-14-permitmark-ab5ff78d-synthetic'; then
	printf '%s\n' 'WP-13 live Claude gate requires the recorded bounded approval token' >&2
	exit 9
fi
if test -n "$(git status --porcelain --untracked-files=all)"; then
	printf '%s\n' 'WP-13 live Claude gate requires a clean tracked and untracked tree' >&2
	exit 2
fi
test "$(uname -s)" = Darwin
test "$(uname -m)" = arm64
test -z "$(git remote)"

: "${WP13_LIVE_CANDIDATE:?WP13_LIVE_CANDIDATE must name the exact private signed candidate}"
: "${WP13_LIVE_CLAUDE_BIN:?WP13_LIVE_CLAUDE_BIN must name the approved Claude Code executable}"
case "$WP13_LIVE_CANDIDATE:$WP13_LIVE_CLAUDE_BIN" in
	/*:/*) ;;
	*) printf '%s\n' 'WP-13 live paths must be absolute' >&2; exit 2 ;;
esac

candidate_commit=6210186e73794e306d990b7b66fffdf728e40410
candidate_digest=ab5ff78d4e0cb323732773ec2ce1c5ad739ef422dc12e606476a6f0bbe7d8dfc
claude_digest=ba790279cab6ef77b713864d4bf5f764fcea87d3a3eb7591a41f741e45212b5c
test "$(stat -f '%Lp' "$WP13_LIVE_CANDIDATE")" = 500
test "$(shasum -a 256 "$WP13_LIVE_CANDIDATE" | awk '{print $1}')" = "$candidate_digest"
test "$("$WP13_LIVE_CLAUDE_BIN" --version)" = '2.1.231 (Claude Code)'
test "$(shasum -a 256 "$WP13_LIVE_CLAUDE_BIN" | awk '{print $1}')" = "$claude_digest"
git diff --quiet "$candidate_commit"..HEAD -- cmd internal go.mod go.sum

state_root="$HOME/Library/Application Support/PermitMark"
test ! -e "$state_root"
if pgrep -f 'permitmark __broker serve' >/dev/null 2>&1; then
	printf '%s\n' 'WP-13 live Claude gate requires no running PermitMark process' >&2
	exit 2
fi

artifact_parent=artifacts/gates/WP-13/live-claude
mkdir -p "$artifact_parent"
chmod 0700 artifacts/gates/WP-13 "$artifact_parent"
run_root_relative=$(mktemp -d "$artifact_parent/run.XXXXXXXX")
run_root="$repository_root/$run_root_relative"
chmod 0700 "$run_root"
log="$run_root/gate.log"
helper="$run_root/wp13install"
observation="$run_root/install-observation.json"
: >"$log"
chmod 0600 "$log"

cleanup() {
	if test -e "$helper"; then
		rm -f "$helper"
	fi
	find "$run_root" -type d -exec chmod 0700 {} \; 2>/dev/null || true
	find "$run_root" -type f -exec chmod 0600 {} \; 2>/dev/null || true
}
trap cleanup EXIT HUP INT TERM

export CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off
export GOFLAGS=-mod=readonly GOENV=off GOTELEMETRY=off
unset GOEXPERIMENT

go build -trimpath -o "$helper" ./test/integration/wp13install >>"$log" 2>&1
chmod 0500 "$helper"
helper_digest=$(shasum -a 256 "$helper" | awk '{print $1}')

codesign --verify --strict --verbose=4 "$WP13_LIVE_CANDIDATE" >>"$log" 2>&1
"$helper" \
	-candidate "$WP13_LIVE_CANDIDATE" \
	-expected-sha256 "$candidate_digest" \
	-artifact-root "$run_root" \
	-observer maker \
	-live-claude "$WP13_LIVE_CLAUDE_BIN" \
	-live-ask-driver "$repository_root/scripts/wp13-live-ask.exp" \
	-cycles 1 >>"$log" 2>&1

test -f "$observation"
test "$(stat -f '%Lp' "$observation")" = 600
jq -e \
	--arg candidate "$candidate_digest" '
	.schema_version == 1 and
	.kind == "permitmark-wp13-clean-user-live-claude-maker-v1" and
	.candidate_sha256 == $candidate and
	.candidate_unchanged == true and
	.allow == "PASS;production-hook-and-ticket" and
	.ask == "PASS;production-hook_ticket_approved_once_in_live_claude_ui" and
	.deny == "PASS;production-hook_no_child_execution" and
	.final_sequence == 3 and
	.anchor_match == true and
	(.dashboard | startswith("PASS;ipv4-loopback:")) and
	.artifact_scan == "PASS;raw_and_four_base64_forms" and
	.keychain_cleanup == "PASS;managed_value_signing_seed_anchor_absent" and
	.state_cleanup == "PASS;ownership_marked_state_absent" and
	.live_claude == "PASS;exact_candidate_allow_ask_deny_with_authenticated_claude_code" and
	.qualifying_dogfood_hours == 0
' "$observation" >/dev/null

while IFS= read -r session; do
	test -n "$session"
	test -z "$(find "$HOME/.claude/projects" -type f -name "$session.jsonl" -print)"
done <"$run_root/live-claude/session-ids.txt"

test "$(shasum -a 256 "$WP13_LIVE_CANDIDATE" | awk '{print $1}')" = "$candidate_digest"
test ! -e "$state_root"
if pgrep -f 'permitmark __broker serve' >/dev/null 2>&1; then
	printf '%s\n' 'PermitMark process remained after WP-13 live Claude cleanup' >&2
	exit 1
fi

rm -f "$helper"
manifest="$run_root/manifest.txt"
{
	printf 'kind=permitmark-wp13-live-claude-maker-v1\n'
	printf 'completed_utc=%s\n' "$(date -u '+%Y-%m-%dT%H:%M:%SZ')"
	printf 'gate_source_commit=%s\n' "$(git rev-parse HEAD)"
	printf 'candidate_source_commit=%s\n' "$candidate_commit"
	printf 'candidate_binary_sha256=%s\n' "$candidate_digest"
	printf 'claude_version=2.1.231 (Claude Code)\n'
	printf 'claude_sha256=%s\n' "$claude_digest"
	printf 'helper_sha256=%s\n' "$helper_digest"
	printf 'install_observation_sha256=%s\n' "$(shasum -a 256 "$observation" | awk '{print $1}')"
	printf 'allow=PASS;exact_candidate_production_hooks_live_claude\n'
	printf 'ask=PASS;interactive_approval_once_exact_candidate_production_hooks_live_claude\n'
	printf 'deny=PASS;no_child_exact_candidate_production_hooks_live_claude\n'
	printf 'evidence=PASS;sequence=3;anchor_match=true\n'
	printf 'dashboard=PASS;ipv4_loopback_only\n'
	printf 'secret_scan=PASS;raw_and_four_base64_forms;live_artifacts_and_claude_projects\n'
	printf 'cleanup=PASS;keychain_state_broker_owned_transcripts_absent\n'
	printf 'real_project=UNPERFORMED;synthetic_disposable_project_only\n'
	printf 'real_managed_value=UNPERFORMED;synthetic_random_fixture_only\n'
	printf 'network=AUTHORIZED;authenticated_claude_code_synthetic_prompt_only\n'
	printf 'verdict=WP-13 EXACT-CANDIDATE LIVE CLAUDE MAKER PASS\n'
} >"$manifest"
chmod 0600 "$manifest"

find "$run_root" -type d -exec chmod 0700 {} \;
find "$run_root" -type f -exec chmod 0600 {} \;
trap - EXIT HUP INT TERM
printf 'WP-13 EXACT-CANDIDATE LIVE CLAUDE MAKER PASS\nartifacts: %s\n' "$run_root_relative"
