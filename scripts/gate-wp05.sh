#!/bin/sh
set -eu

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"
mkdir -p artifacts/gates/WP-05
chmod 0700 artifacts/gates/WP-05
run_root=$(mktemp -d artifacts/gates/WP-05/run.XXXXXXXX)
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
		printf 'status=%s\nverdict=WP-05 FAIL\n' "$status" >>"$log"
		printf 'WP-05 failed; see %s\n' "$log" >&2
		exit "$status"
	fi
}

run test "$GOPROXY" = off
run test "$GOSUMDB" = off
run test "$CGO_ENABLED" = 0
run go test ./internal/ipc ./internal/execbroker ./internal/platform -count=1
run go test -race ./internal/ipc ./internal/execbroker -count=1
run go test ./test/integration -run 'Test(BrokerAutoStartSingleInstance|BrokerDetachedReadiness|PeerIdentity|TicketSingleUse|DuplicateDelivery|RestartBetweenIssueAndClaim|EvidenceFailureIssuesNoTicket)' -count=1 -v
run make test-broker-kill-matrix
run go test ./internal/execbroker -run 'Test(RuntimeExpiryCleanupAndNoPersistedSyntheticValue|DuplicateDeliveryEvidenceCardinalityAndTicketSingleUse|EvidenceFailureIssuesNoTicket)' -count=1 -v
run make test-broker-cross
run make fmt-check
run make vet
run make lint
run make test-arch
run make scan-fixtures
run go test ./cmd/... ./internal/... ./test/... -count=1
run go test -c -trimpath -o "$run_root/ipc.test" ./internal/ipc
run go test -c -trimpath -o "$run_root/execbroker.test" ./internal/execbroker
chmod 0600 "$run_root/ipc.test" "$run_root/execbroker.test"

kill_rows=$(grep -c 'KILL-MATRIX state=' "$log" || true)
test "$kill_rows" -ge 5
integration_process_rows=$(grep -c -- 'PASS: TestBrokerAutoStartSingleInstance' "$log" || true)
test "$integration_process_rows" -ge 1
ipc_test_digest=$(shasum -a 256 "$run_root/ipc.test" | awk '{print $1}')
execbroker_test_digest=$(shasum -a 256 "$run_root/execbroker.test" | awk '{print $1}')
rm -f "$run_root/ipc.test" "$run_root/execbroker.test"

{
	printf 'kind=permitmark-wp05-gate-v1\n'
	printf 'completed_utc=%s\n' "$(date -u '+%Y-%m-%dT%H:%M:%SZ')"
	printf 'commit=%s\n' "$(git rev-parse HEAD)"
	printf 'network=disabled\n'
	printf 'go_version=%s\n' "$(go version)"
	printf 'native_platform=%s\n' "$(go env GOOS)/$(go env GOARCH)"
	printf 'simultaneous_starters=100\n'
	printf 'ticket_ttl=5m\n'
	printf 'kill_matrix_rows=%s\n' "$kill_rows"
	printf 'runtime_db_wal_shm_scan=raw_standard_url_base64_padded_unpadded_pass\n'
	printf 'gate_cache_temp_scan=raw_standard_url_base64_padded_unpadded_pass\n'
	printf 'ipc_test_sha256=%s\n' "$ipc_test_digest"
	printf 'execbroker_test_sha256=%s\n' "$execbroker_test_digest"
	printf 'gate_log_sha256=%s\n' "$(shasum -a 256 "$log" | awk '{print $1}')"
	printf 'windows_named_pipe=native_unobserved_cross_compile_only\n'
	printf 'verdict=WP-05 MAKER PASS\n'
} >"$manifest"
chmod 0600 "$manifest"
printf 'WP-05 MAKER PASS\nartifacts: %s\n' "$run_root"
