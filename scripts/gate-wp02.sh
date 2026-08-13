#!/bin/sh
set -eu

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
artifact_root="$repository_root/artifacts/gates/WP-02"
mkdir -p "$artifact_root"
chmod 0700 "$artifact_root"
run_root=$(mktemp -d "$artifact_root/run.XXXXXX")
chmod 0700 "$run_root"
log="$run_root/gate.log"
manifest="$run_root/manifest.txt"
decision_output="$run_root/decision-table.json"
module_output="$run_root/production-modules.txt"
fuzz_time=${WP02_FUZZTIME:-30s}

run() {
	printf 'command=%s\n' "$*" >>"$log"
	"$@" >>"$log" 2>&1
	status=$?
	printf 'status=%s\n' "$status" >>"$log"
	return "$status"
}

cd "$repository_root"
: >"$log"
chmod 0600 "$log"

run make test-hook-contract-offline NETWORK=disabled
run go test ./internal/core ./internal/policy -count=1
run go test ./internal/core ./internal/policy -run 'Test(DefaultDeny|FirstMatch|AllowlistMiss|UnsafePlaceholderPosition|PolicyDiscoveryOrder|Reject)' -count=1
run go test ./internal/core -run '^$' -fuzz=FuzzPlaceholderParser -fuzztime="$fuzz_time"
run go test ./internal/policy -run '^$' -fuzz=FuzzPolicyYAML -fuzztime="$fuzz_time"
run go test ./internal/policy -run '^$' -fuzz=FuzzGlobMatch -fuzztime="$fuzz_time"
run go test ./internal/core -run '^$' -fuzz=FuzzShellRewrite -fuzztime="$fuzz_time"
run go test ./internal/archtest -count=1

go run ./test/integration/policygate "$repository_root/contracts/policy/v1/valid.yaml" >"$decision_output"
chmod 0600 "$decision_output"
cmp "$repository_root/contracts/policy/v1/decision-table.golden.json" "$decision_output"

go list -deps -f '{{if and .Module (ne .Module.Path "github.com/lokomotifai/permitmark")}}{{.Module.Path}} {{.Module.Version}}{{end}}' \
	./internal/core ./internal/policy | sed '/^$/d' | sort -u >"$module_output"
chmod 0600 "$module_output"
cmp "$repository_root/contracts/policy/v1/production-modules.golden.txt" "$module_output"
test -s "$repository_root/LICENSES/mvdan-sh.txt"
test -s "$repository_root/LICENSES/yaml-v3.txt"

{
	printf 'kind=permitmark-wp02-gate-v1\n'
	printf 'completed_utc=%s\n' "$(date -u '+%Y-%m-%dT%H:%M:%SZ')"
	printf 'commit=%s\n' "$(git rev-parse HEAD)"
	printf 'network=disabled\n'
	printf 'go_version=%s\n' "$(go version)"
	printf 'fuzz_time_per_target=%s\n' "$fuzz_time"
	printf 'policy_fixture_sha256=%s\n' "$(shasum -a 256 contracts/policy/v1/valid.yaml | awk '{print $1}')"
	printf 'policy_digest=%s\n' "$(sed -n 's/.*"policy_digest": "\([^"]*\)".*/\1/p' "$decision_output")"
	printf 'decision_table_sha256=%s\n' "$(shasum -a 256 "$decision_output" | awk '{print $1}')"
	printf 'production_modules_sha256=%s\n' "$(shasum -a 256 "$module_output" | awk '{print $1}')"
	printf 'verdict=WP-02 PASS\n'
} >"$manifest"
chmod 0600 "$manifest"

printf '%s\n' "WP-02 PASS"
printf '%s\n' "artifacts: $run_root"
