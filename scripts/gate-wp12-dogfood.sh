#!/bin/sh
set -eu
umask 077

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repository_root"
: "${DOGFOOD_LEDGER:?DOGFOOD_LEDGER must name the private sanitized ledger}"
: "${DOGFOOD_CANDIDATE_BINARY:?DOGFOOD_CANDIDATE_BINARY must name the exact signed WP-11 binary}"
: "${DOGFOOD_SECRET_SCAN_LOG:?DOGFOOD_SECRET_SCAN_LOG must name the final native managed-value scan log}"
: "${DOGFOOD_WP11_VERDICT:?DOGFOOD_WP11_VERDICT must bind the exact signed candidate}"

export CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off
export GOFLAGS=-mod=readonly GOENV=off GOTELEMETRY=off
unset GOEXPERIMENT

temporary=$(mktemp -d "${TMPDIR:-/tmp}/permitmark-wp12-gate.XXXXXXXX")
chmod 0700 "$temporary"
trap 'rm -rf "$temporary"' EXIT HUP INT TERM
signature="$temporary/codesign.txt"
: >"$signature"
chmod 0600 "$signature"
codesign --verify --strict --verbose=2 "$DOGFOOD_CANDIDATE_BINARY" 2>"$signature"
codesign --display --verbose=4 --extract-certificates="$temporary/signing-certificate-" "$DOGFOOD_CANDIDATE_BINARY" 2>>"$signature"
grep -Eq '^Authority=(Apple Development:|Developer ID Application:|Apple Distribution:|Mac Developer Application:)' "$signature"
team_id=$(sed -n 's/^TeamIdentifier=//p' "$signature")
test "$(printf '%s\n' "$team_id" | wc -l | tr -d ' ')" -eq 1
test -n "$team_id"
leaf_certificate="$temporary/signing-certificate-0"
test -f "$leaf_certificate"
identity_sha256=$(shasum -a 256 "$leaf_certificate" | awk '{print $1}')
final_verify="$temporary/final-verify.json"
: >"$final_verify"
chmod 0600 "$final_verify"
"$DOGFOOD_CANDIDATE_BINARY" verify --json >"$final_verify"
evidence_observation="$temporary/evidence-observation.json"
: >"$evidence_observation"
chmod 0600 "$evidence_observation"
go run ./test/dogfoodevidence >"$evidence_observation"

go run ./test/dogfoodledger \
	-ledger "$DOGFOOD_LEDGER" \
	-candidate-binary "$DOGFOOD_CANDIDATE_BINARY" \
	-secret-scan-log "$DOGFOOD_SECRET_SCAN_LOG" \
	-wp11-verdict "$DOGFOOD_WP11_VERDICT" \
	-final-verify-json "$final_verify" \
	-evidence-observation-json "$evidence_observation" \
	-observed-team-id "$team_id" \
	-observed-identity-sha256 "$identity_sha256"
printf '%s\n' 'WP-12 LEGACY REAL-DOGFOOD VALIDATOR PASS; NOT RELEASE ACCEPTANCE'
