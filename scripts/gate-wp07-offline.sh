#!/bin/sh
set -eu

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"
mkdir -p artifacts/gates/WP-07
chmod 0700 artifacts/gates/WP-07
run_root=$(mktemp -d artifacts/gates/WP-07/offline.XXXXXXXX)
chmod 0700 "$run_root"
log="$run_root/gate.log"
manifest="$run_root/manifest.txt"
: >"$log"
chmod 0600 "$log"

export CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off
export GOFLAGS=-mod=readonly GOENV=off GOTELEMETRY=off
unset GOEXPERIMENT

run() {
	printf 'command=' >>"$log"
	printf ' %s' "$@" >>"$log"
	printf '\n' >>"$log"
	if "$@" >>"$log" 2>&1; then
		printf 'status=0\n' >>"$log"
	else
		status=$?
		printf 'status=%s\nverdict=WP-07 OFFLINE FAIL\n' "$status" >>"$log"
		printf 'WP-07 offline failed; see %s\n' "$log" >&2
		exit "$status"
	fi
}

run test "$GOPROXY" = off
run test "$GOSUMDB" = off
run make test-hook-contract-offline NETWORK=disabled
run go test ./internal/adapter/claudecode ./internal/execbroker ./test/integration ./test/adversarial -count=1
run go test -race ./internal/adapter/claudecode ./internal/execbroker ./internal/evidence -count=1
run make test-invariants INVARIANTS='INV-001 INV-004 INV-005 INV-006 INV-009 INV-010 INV-011'
run make test-fake-claude-e2e
run make test-broker-cross
run make fmt-check
run make vet
run make lint
run make test-arch
run make scan-fixtures
run go test ./cmd/... ./internal/... ./test/... -count=1
run go test -c -trimpath -o "$run_root/permitmark-wp07.test" ./internal/execbroker
chmod 0600 "$run_root/permitmark-wp07.test"
test_digest=$(shasum -a 256 "$run_root/permitmark-wp07.test" | awk '{print $1}')
rm -f "$run_root/permitmark-wp07.test"

invariants=$(grep -c '^INVARIANT PASS ' "$log" || true)
test "$invariants" -eq 7

{
	printf 'kind=permitmark-wp07-offline-gate-v1\n'
	printf 'completed_utc=%s\n' "$(date -u '+%Y-%m-%dT%H:%M:%SZ')"
	printf 'commit=%s\n' "$(git rev-parse HEAD)"
	printf 'network=disabled\n'
	printf 'claude_contract=2.1.228\n'
	printf 'go_version=%s\n' "$(go version)"
	printf 'invariants_passed=%s\n' "$invariants"
	printf 'test_binary_sha256=%s\n' "$test_digest"
	printf 'gate_log_sha256=%s\n' "$(shasum -a 256 "$log" | awk '{print $1}')"
	printf 'windows_job_object=native_unobserved_cross_compile_only\n'
	printf 'verdict=WP-07 OFFLINE MAKER PASS\n'
} >"$manifest"
chmod 0600 "$manifest"
printf 'WP-07 OFFLINE MAKER PASS\nartifacts: %s\n' "$run_root"
