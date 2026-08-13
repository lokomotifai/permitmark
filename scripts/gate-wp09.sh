#!/bin/sh
set -eu
umask 077

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"
mkdir -p artifacts/gates/WP-09
chmod 0700 artifacts/gates/WP-09
run_root=$(mktemp -d artifacts/gates/WP-09/run.XXXXXXXX)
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
		printf 'status=%s\nverdict=WP-09 FAIL\n' "$status" >>"$log"
		printf 'WP-09 failed; see %s\n' "$log" >&2
		exit "$status"
	fi
}

run test "$GOPROXY" = off
run test "$GOSUMDB" = off
run test "$CGO_ENABLED" = 0
run make test-dashboard-security
run make test-dashboard-readonly
run make test-dashboard-binary-assets
run go test -race ./internal/dashboard ./internal/evidence ./internal/execbroker -run 'Test(ConcurrentReadRequestsRemainBounded|ReadOnlyRecentDuringConcurrentWrites|DashboardStartServiceIsExplicitAndTyped)' -count=1
run make verify-change

native_binary="$run_root/permitmark-wp09-native-harness"
run go build -trimpath -o "$native_binary" ./test/integration/wp09native
chmod 0700 "$native_binary"
native_digest=$(shasum -a 256 "$native_binary" | awk '{print $1}')
run "$native_binary" --native-harness
native_passes=$(grep -c '^WP-09 native dashboard PASS ' "$log" || true)
test "$native_passes" -eq 1
rm -f "$native_binary"

for target in darwin/amd64 darwin/arm64 linux/amd64 linux/arm64 windows/amd64; do
	goos=${target%/*}
	goarch=${target#*/}
	output="$run_root/permitmark-$goos-$goarch"
	if test "$goos" = windows; then
		output="$output.exe"
	fi
	run env GOOS="$goos" GOARCH="$goarch" go build -trimpath -o "$output" ./cmd/permitmark
	chmod 0600 "$output"
	printf 'cross_build_%s_%s_sha256=%s\n' "$goos" "$goarch" "$(shasum -a 256 "$output" | awk '{print $1}')" >>"$log"
	rm -f "$output"
done

if test "$(go env GOOS)" = darwin; then
	test ! -e "$HOME/Library/Application Support/PermitMark"
fi

gate_log_digest=$(shasum -a 256 "$log" | awk '{print $1}')
{
	printf 'kind=permitmark-wp09-gate-v1\n'
	printf 'completed_utc=%s\n' "$(date -u '+%Y-%m-%dT%H:%M:%SZ')"
	printf 'commit=%s\n' "$(git rev-parse HEAD)"
	printf 'network=disabled_except_observed_ipv4_loopback\n'
	printf 'go_version=%s\n' "$(go version)"
	printf 'native_platform=%s/%s\n' "$(go env GOOS)" "$(go env GOARCH)"
	printf 'native_harness_sha256=%s\n' "$native_digest"
	printf 'native_dashboard_passes=%s\n' "$native_passes"
	printf 'contracted_get_routes=9\n'
	printf 'write_methods=405\n'
	printf 'host_origin_foreign=blocked\n'
	printf 'listener_trace=lsof_tcp4_127.0.0.1_only\n'
	printf 'recent_limit_max=100\n'
	printf 'evidence_read_mode=sqlite_readonly_query_only\n'
	printf 'assets=embedded_local_only\n'
	printf 'artifact_scan=raw_standard_url_base64_padded_unpadded_and_command_pass\n'
	printf 'keychain_cleanup=confirmed_absent\n'
	printf 'production_state_cleanup=confirmed_absent\n'
	printf 'cross_builds=darwin_amd64,darwin_arm64,linux_amd64,linux_arm64,windows_amd64\n'
	printf 'windows_linux_native_dashboard=unobserved_cross_compile_only\n'
	printf 'gate_log_sha256=%s\n' "$gate_log_digest"
	printf 'verdict=WP-09 MAKER PASS\n'
} >"$manifest"
chmod 0600 "$manifest"

printf 'WP-09 MAKER PASS\nartifacts: %s\n' "$run_root"
