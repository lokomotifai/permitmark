#!/bin/sh
set -eu

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"

requested=${INVARIANTS:-"INV-001 INV-002 INV-003 INV-004 INV-005 INV-006 INV-007 INV-008 INV-009 INV-010 INV-011"}
count=${COUNT:-1}
case "$count" in *[!0-9]*|'') printf '%s\n' 'COUNT must be a positive integer' >&2; exit 2 ;; esac
test "$count" -gt 0
output=$(mktemp "${TMPDIR:-/tmp}/permitmark-invariants.XXXXXXXX")
chmod 0600 "$output"
trap 'rm -f "$output"' EXIT HUP INT TERM

for invariant in $requested; do
	case "$invariant" in
		INV-001) package=./test/integration; test_name=TestINV001NoSecretInAgentOutput ;;
		INV-002) package=./test/integration; test_name=TestINV002NoSecretAtRestOrLogs ;;
		INV-003) package=./internal/redact; test_name=TestINV003StreamingRawBase64Redaction ;;
		INV-004) package=./internal/execbroker; test_name=TestINV004DefaultDeny ;;
		INV-005) package=./internal/execbroker; test_name=TestINV005FailClosedDependencies ;;
		INV-006) package=./internal/execbroker; test_name=TestINV006ExactlyOneEvidencePerDecision ;;
		INV-007) package=./internal/evidence; test_name=TestINV007TamperDetection ;;
		INV-008) package=./internal/archtest; test_name=TestINV008ZeroOutboundNetwork ;;
		INV-009) package=./test/integration; test_name=TestINV009ConcurrentHookChain ;;
		INV-010) package=./internal/execbroker; test_name=TestINV010CrashMidInjection ;;
		INV-011) package=./test/adversarial; test_name=TestINV011AdversarialExfiltration ;;
		*)
			printf 'unsupported invariant: %s\n' "$invariant" >&2
			exit 2
			;;
	esac
	: >"$output"
	if ! go test "$package" -run "^${test_name}$" -count="$count" -v >"$output" 2>&1; then
		cat "$output"
		exit 1
	fi
	if ! grep -F -- "=== RUN   $test_name" "$output" >/dev/null || ! grep -F -- "--- PASS: $test_name" "$output" >/dev/null; then
		cat "$output"
		printf 'invariant did not execute exactly: %s\n' "$invariant" >&2
		exit 1
	fi
	cat "$output"
	printf 'INVARIANT PASS %s %s\n' "$invariant" "$test_name"
done
