#!/bin/sh
set -eu

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repository_root"

gate_dir="$repository_root/artifacts/gates/WP-00"
binary_dir="$repository_root/artifacts/wp00"
cache_dir="$repository_root/artifacts/cache"
mkdir -p "$gate_dir" "$binary_dir" "$cache_dir/go-build" "$cache_dir/go-mod"

export CGO_ENABLED=0
export GOTOOLCHAIN=local
export GOPROXY=off
export GOFLAGS=-mod=readonly
export GOENV=off
export GOTELEMETRY=off
export GOCACHE="$cache_dir/go-build"
export GOMODCACHE="$cache_dir/go-mod"
export GOLANGCI_LINT_CACHE="$cache_dir/golangci-lint"
unset GOEXPERIMENT

manifest="$gate_dir/manifest.txt"
: >"$manifest"

record() {
	printf '$' >>"$manifest"
	printf ' %s' "$@" >>"$manifest"
	printf '\n' >>"$manifest"
	if "$@" >>"$manifest" 2>&1; then
		printf 'exit=0\n' >>"$manifest"
	else
		status=$?
		printf 'exit=%s\nWP-00 FAIL\n' "$status" >>"$manifest"
		printf '%s\n' "WP-00 failed; see $manifest" >&2
		exit "$status"
	fi
}

printf 'gate=WP-00\n' >>"$manifest"
printf 'started_utc=%s\n' "$(date -u '+%Y-%m-%dT%H:%M:%SZ')" >>"$manifest"

record go version
record go env GOVERSION GOOS GOARCH GOMOD GOTOOLCHAIN GOPROXY GOFLAGS GOENV GOTELEMETRY GOCACHE GOMODCACHE GOEXPERIMENT CGO_ENABLED
printf 'GOLANGCI_LINT_CACHE=%s\n' "$GOLANGCI_LINT_CACHE" >>"$manifest"
record git --version
record make --version
record golangci-lint version
record sh -c 'test "$(go list -m)" = "github.com/lokomotifai/permitmark"'
record sh -c 'test "$(go env GOMOD)" = "$PWD/go.mod"'
record make fmt-check
record make vet
record make lint
record make test
record make test-arch
record make scan-fixtures
record test -s LICENSE
record test -s NOTICE
record test -s TRADEMARKS.md
record test -s CLA.md
record test -s SECURITY.md
record go build -trimpath -o "$binary_dir/permitmark" ./cmd/permitmark
record "$binary_dir/permitmark" --help
record "$binary_dir/permitmark" --version
record go version -m "$binary_dir/permitmark"

remote_output=$(git remote -v)
if test -n "$remote_output"; then
	printf '%s\nWP-00 FAIL\n' "unexpected Git remote:" "$remote_output" >>"$manifest"
	printf '%s\n' "WP-00 failed: Git remote is configured" >&2
	exit 1
fi
printf '$ git remote -v\nexit=0\n' >>"$manifest"

fixture_value=$(scripts/generate-synthetic-fixture.sh wp00-gate)
fixture_digest=$(printf '%s' "$fixture_value" | shasum -a 256 | awk '{print $1}')
unset fixture_value
printf 'synthetic_fixture_sha256=%s\n' "$fixture_digest" >>"$manifest"

binary_digest=$(shasum -a 256 "$binary_dir/permitmark" | awk '{print $1}')
test -n "$binary_digest"
printf 'binary_sha256=%s\n' "$binary_digest" >>"$manifest"
printf 'license_inputs=LICENSE,NOTICE,TRADEMARKS.md\n' >>"$manifest"
printf 'completed_utc=%s\n' "$(date -u '+%Y-%m-%dT%H:%M:%SZ')" >>"$manifest"
printf 'WP-00 PASS\n' >>"$manifest"

printf '%s\n' "WP-00 PASS"
printf '%s\n' "evidence: $manifest"
printf '%s\n' "binary sha256: $binary_digest"
