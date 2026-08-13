#!/bin/sh
set -eu

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
artifact_root="$repository_root/artifacts/gates/WP-06"
mkdir -p "$artifact_root"
chmod 0700 "$artifact_root"
run_root=$(mktemp -d "$artifact_root/run.XXXXXX")
chmod 0700 "$run_root"
log="$run_root/gate.log"
manifest="$run_root/manifest.txt"
fuzz_time=${WP06_FUZZTIME:-60s}
fuzz_root=$(mktemp -d "${TMPDIR:-/tmp}/permitmark-wp06-fuzz.XXXXXX")
fuzz_cache="$fuzz_root/cache"
fuzz_tmp="$fuzz_root/tmp"
mkdir -p "$fuzz_cache" "$fuzz_tmp"
chmod 0700 "$fuzz_root" "$fuzz_cache" "$fuzz_tmp"

cleanup() {
	chmod -R u+rwX,go-rwx "$fuzz_root" 2>/dev/null || true
	rm -rf "$fuzz_root"
}
trap cleanup EXIT HUP INT TERM

export CGO_ENABLED=0
export GOTOOLCHAIN=local
export GOPROXY=off
export GOFLAGS=-mod=readonly
export GOENV=off
export GOTELEMETRY=off
unset GOEXPERIMENT

run() {
	printf 'command=' >>"$log"
	printf ' %s' "$@" >>"$log"
	printf '\n' >>"$log"
	if "$@" >>"$log" 2>&1; then
		printf 'status=0\n' >>"$log"
	else
		status=$?
		printf 'status=%s\nverdict=WP-06 FAIL\n' "$status" >>"$log"
		printf '%s\n' "WP-06 failed; see $log" >&2
		exit "$status"
	fi
}

cd "$repository_root"
: >"$log"
chmod 0600 "$log"

run go test ./internal/redact -count=1
run go test -race ./internal/redact -count=1
run go test ./internal/redact -run '^TestINV003StreamingRawBase64Redaction$' -count=1 -v
run env GOCACHE="$fuzz_cache" GOTMPDIR="$fuzz_tmp" \
	go test ./internal/redact -run '^$' -fuzz=FuzzStreamingRedactor -fuzztime="$fuzz_time"

first=$($repository_root/scripts/generate-synthetic-fixture.sh wp06-fuzz-first)
second=$(printf '%s' "$first" | cut -c 1-24)
second="${second}-overlap-tail"
first_standard=$(printf '%s' "$first" | base64 | tr -d '\n')
second_standard=$(printf '%s' "$second" | base64 | tr -d '\n')
if printf '%s\n%s\n%s\n%s\n%s\n%s\n%s\n%s\n%s\n%s\n' \
	"$first" "$first_standard" "${first_standard%%=*}" \
	"$(printf '%s' "$first_standard" | tr '+/' '-_')" \
	"$(printf '%s' "${first_standard%%=*}" | tr '+/' '-_')" \
	"$second" "$second_standard" "${second_standard%%=*}" \
	"$(printf '%s' "$second_standard" | tr '+/' '-_')" \
	"$(printf '%s' "${second_standard%%=*}" | tr '+/' '-_')" |
	rg -a -l -F -f - "$fuzz_root" >/dev/null 2>&1; then
	printf '%s\n' 'fuzz cache retained a contracted representation' >>"$log"
	exit 1
fi
printf '%s\n' 'fuzz_ephemeral_cache_scan=clean' >>"$log"
first=
second=
first_standard=
second_standard=
cleanup
trap - EXIT HUP INT TERM
run make test-redaction-50mib
run make fmt-check
run make vet
run make lint
run make test-arch
run make scan-fixtures

test_binary="$run_root/redact.test"
run go test -c -trimpath -o "$test_binary" ./internal/redact
test_binary_digest=$(shasum -a 256 "$test_binary" | awk '{print $1}')
rm -f "$test_binary"

inv_summary=$(sed -n 's/^.*INV-003 PASS /INV-003 PASS /p' "$log" | tail -n 1)
large_summary=$(sed -n 's/^.*50MiB PASS /50MiB PASS /p' "$log" | tail -n 1)
test -n "$inv_summary"
test -n "$large_summary"

{
	printf 'kind=permitmark-wp06-gate-v1\n'
	printf 'completed_utc=%s\n' "$(date -u '+%Y-%m-%dT%H:%M:%SZ')"
	printf 'commit=%s\n' "$(git rev-parse HEAD)"
	printf 'network=disabled\n'
	printf 'go_version=%s\n' "$(go version)"
	printf 'fuzz_time=%s\n' "$fuzz_time"
	printf 'fuzz_ephemeral_cache=verified-clean-and-removed\n'
	printf '%s\n' "$inv_summary"
	printf '%s\n' "$large_summary"
	printf 'test_binary_sha256=%s\n' "$test_binary_digest"
	printf 'gate_log_sha256=%s\n' "$(shasum -a 256 "$log" | awk '{print $1}')"
	printf 'verdict=WP-06 MAKER PASS\n'
} >"$manifest"
chmod 0600 "$manifest"

printf '%s\n' "WP-06 MAKER PASS"
printf '%s\n' "artifacts: $run_root"
printf '%s\n' "$inv_summary"
printf '%s\n' "$large_summary"
