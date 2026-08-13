#!/bin/sh
set -eu

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"

mkdir -p artifacts/gates/WP-04
chmod 700 artifacts/gates/WP-04
run_dir=$(mktemp -d artifacts/gates/WP-04/run-XXXXXXXX)
chmod 700 "$run_dir"
log="$run_dir/gate.log"
manifest="$run_dir/manifest.txt"
: > "$log"
chmod 600 "$log"

export CGO_ENABLED=0
export GOPROXY=off
export GOSUMDB=off
export GOTOOLCHAIN=local
export GOENV=off
export GOTELEMETRY=off
export GOFLAGS=-mod=readonly

run() {
    printf 'command=' >> "$log"
    printf ' %s' "$@" >> "$log"
    printf '\n' >> "$log"
    output="$run_dir/command-output.tmp"
    if "$@" > "$output" 2>&1; then
        status=0
    else
        status=$?
    fi
    cat "$output"
    cat "$output" >> "$log"
    printf 'status=%s\n' "$status" >> "$log"
    rm -f "$output"
    if test "$status" -ne 0; then
        exit "$status"
    fi
}

run test "$GOPROXY" = off
run test "$GOSUMDB" = off
run test "$GOTOOLCHAIN" = local
run test "$CGO_ENABLED" = 0
run make verify-change GOMODCACHE="$GOMODCACHE"
run go test ./internal/evidence ./test/consumer -count=1
run go test -race ./internal/evidence -run 'Test(ConcurrentAppend|IdempotentAppend|AnchorRecovery)' -count=1
run go test ./internal/evidence -run TestCanonicalV1Golden -count=1
run go test ./internal/evidence -run TestINV007TamperDetection -count=1
run go test ./internal/evidence -fuzz=FuzzVerifyEnvelope -fuzztime=30s
run scripts/verify-evidence-cgo-free.sh
run go test -c ./internal/evidence -o "$run_dir/evidence.test"
chmod 600 "$run_dir/evidence.test"

fixture_seed_length=$(tr -d '\n' < contracts/evidence/v1/fixture-seed.hex | wc -c | tr -d ' ')
run test "$fixture_seed_length" = 64
contract_head=$(sed -n 's/.*"chain_head":"\([0-9a-f]*\)".*/\1/p' contracts/evidence/v1/manifest.json)
run test "$contract_head" = 15276897294b9d080f4e46b426c29251f210dbb2d22bf918abff160dcd27ab0b
run sh -c "! rg -n 'github.com/lokomotifai/permitmark/internal/evidence' test/consumer"
run sh -c "! rg -n -i 'ticket|expanded_command|command_output|signing_seed' internal/evidence/schema.go"

printf 'verdict=pass\n' >> "$log"
gate_log_sha256=$(shasum -a 256 "$log" | awk '{print $1}')
test_binary_sha256=$(shasum -a 256 "$run_dir/evidence.test" | awk '{print $1}')

{
    printf 'milestone=WP-04\n'
    printf 'commit=%s\n' "$(git rev-parse HEAD)"
    printf 'go_version=%s\n' "$(go version)"
    printf 'network=disabled\n'
    printf 'goproxy=off\n'
    printf 'gosumdb=off\n'
    printf 'gotoolchain=local\n'
    printf 'fuzz_time=30s\n'
    printf 'modernc_sqlite=v1.56.0\n'
    printf 'modernc_libc=v1.74.4\n'
    printf 'embedded_sqlite=3.53.3\n'
    printf 'canonical_chain_head=15276897294b9d080f4e46b426c29251f210dbb2d22bf918abff160dcd27ab0b\n'
    printf 'consumer_chain_head=15276897294b9d080f4e46b426c29251f210dbb2d22bf918abff160dcd27ab0b\n'
    printf 'concurrent_appenders=100\n'
    printf 'cgo_enabled=0\n'
    printf 'fixture_manifest_sha256=%s\n' "$(shasum -a 256 contracts/evidence/v1/manifest.json | awk '{print $1}')"
    printf 'chain_fixture_sha256=%s\n' "$(shasum -a 256 contracts/evidence/v1/chain.jsonl | awk '{print $1}')"
    printf 'gate_log_sha256=%s\n' "$gate_log_sha256"
    printf 'evidence_test_binary_sha256=%s\n' "$test_binary_sha256"
    printf 'verdict=pass\n'
} > "$manifest"
chmod 600 "$manifest"

printf 'WP-04 gate passed; manifest=%s\n' "$manifest"
