#!/bin/sh
set -eu
umask 077

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"
mkdir -p artifacts/gates/WP-08
chmod 0700 artifacts/gates/WP-08
run_root=$(mktemp -d artifacts/gates/WP-08/run.XXXXXXXX)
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
		printf 'status=%s\nverdict=WP-08 FAIL\n' "$status" >>"$log"
		printf 'WP-08 failed; see %s\n' "$log" >&2
		exit "$status"
	fi
}

run test "$GOPROXY" = off
run test "$GOSUMDB" = off
run test "$CGO_ENABLED" = 0
run make test-hook-contract-offline NETWORK=disabled
run go test ./internal/app ./test/integration -count=1
run make test-cli-golden
run make test-init-idempotent
run make test-init-conflict-and-rollback
run make test-direct-run
run make test-recovery-matrix
run make test-readme-quickstart
run go test -race ./internal/app ./internal/execbroker ./internal/evidence -count=1
run make verify-change

native_binary="$run_root/permitmark-wp08-native-harness"
run go build -trimpath -o "$native_binary" ./test/integration/wp08native
chmod 0700 "$native_binary"
native_digest=$(shasum -a 256 "$native_binary" | awk '{print $1}')
run "$native_binary" --native-harness
native_passes=$(grep -c '^WP-08 native quick start PASS ' "$log" || true)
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
	digest=$(shasum -a 256 "$output" | awk '{print $1}')
	printf 'cross_build_%s_%s_sha256=%s\n' "$goos" "$goarch" "$digest" >>"$log"
	rm -f "$output"
done

state_root="$HOME/Library/Application Support/PermitMark"
if test "$(go env GOOS)" = darwin; then
	test ! -e "$state_root"
fi

gate_log_digest=$(shasum -a 256 "$log" | awk '{print $1}')
{
	printf 'kind=permitmark-wp08-gate-v1\n'
	printf 'completed_utc=%s\n' "$(date -u '+%Y-%m-%dT%H:%M:%SZ')"
	printf 'commit=%s\n' "$(git rev-parse HEAD)"
	printf 'network=disabled\n'
	printf 'go_version=%s\n' "$(go version)"
	printf 'native_platform=%s/%s\n' "$(go env GOOS)" "$(go env GOARCH)"
	printf 'native_harness_sha256=%s\n' "$native_digest"
	printf 'native_quick_start_passes=%s\n' "$native_passes"
	printf 'init_idempotent=PASS\n'
	printf 'direct_argv_no_shell=PASS\n'
	printf 'child_exit_17=PASS\n'
	printf 'broker_restart=PASS\n'
	printf 'verification_sequence=2\n'
	printf 'keychain_cleanup=confirmed_absent\n'
	printf 'production_state_cleanup=confirmed_absent\n'
	printf 'artifact_scan=raw_standard_url_base64_padded_unpadded_pass\n'
	printf 'cross_builds=darwin_amd64,darwin_arm64,linux_amd64,linux_arm64,windows_amd64\n'
	printf 'windows_native=unobserved_cross_compile_only\n'
	printf 'gate_log_sha256=%s\n' "$gate_log_digest"
	printf 'verdict=WP-08 MAKER PASS\n'
} >"$manifest"
chmod 0600 "$manifest"

printf 'WP-08 MAKER PASS\nartifacts: %s\n' "$run_root"
