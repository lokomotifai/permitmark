#!/bin/sh
set -eu
umask 077

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repository_root"
if test -n "$(git status --porcelain --untracked-files=all)"; then
	printf '%s\n' 'release-candidate gate requires a clean tracked and untracked tree' >&2
	exit 2
fi

: "${WP12_LEDGER:?WP12_LEDGER must name the qualifying private sanitized ledger}"
: "${WP12_CANDIDATE_BINARY:?WP12_CANDIDATE_BINARY must name the exact stable-signed candidate}"
: "${WP12_SECRET_SCAN_LOG:?WP12_SECRET_SCAN_LOG must name the final native managed-value scan log}"
: "${WP12_WP11_VERDICT:?WP12_WP11_VERDICT must bind the exact stable-signed candidate}"
: "${WP12_INDEPENDENT_VERDICT:?WP12_INDEPENDENT_VERDICT must name the independent WP-12 PASS verdict}"
: "${WP13_SIGNED_RELEASE_MANIFEST:?WP13_SIGNED_RELEASE_MANIFEST must bind the exact signed release artifacts}"

candidate_commit=$(jq -er '.candidate.commit' "$WP12_LEDGER")
candidate_digest=$(jq -er '.candidate.binary_sha256' "$WP12_LEDGER")
candidate_team_id=$(jq -er '.candidate.team_id' "$WP12_LEDGER")
candidate_identity_digest=$(jq -er '.candidate.identity_sha256' "$WP12_LEDGER")
chain_head=$(jq -er '.final.chain_head' "$WP12_LEDGER")
test "$candidate_commit" = "$(git rev-parse HEAD)"
test "$candidate_digest" = "$(shasum -a 256 "$WP12_CANDIDATE_BINARY" | awk '{print $1}')"

test "$(stat -f '%Lp' "$WP12_INDEPENDENT_VERDICT")" = 600
grep -Fx 'kind=proofmark-wp12-independent-verdict-v1' "$WP12_INDEPENDENT_VERDICT" >/dev/null
grep -Fx 'verdict=PASS' "$WP12_INDEPENDENT_VERDICT" >/dev/null
grep -Fx 'unresolved_findings=0' "$WP12_INDEPENDENT_VERDICT" >/dev/null
grep -Fx "commit=$candidate_commit" "$WP12_INDEPENDENT_VERDICT" >/dev/null
grep -Fx "candidate_binary_sha256=$candidate_digest" "$WP12_INDEPENDENT_VERDICT" >/dev/null
grep -Fx "chain_head=$chain_head" "$WP12_INDEPENDENT_VERDICT" >/dev/null
grep -Fx 'secret_non_persistence=PASS' "$WP12_INDEPENDENT_VERDICT" >/dev/null

test "$(stat -f '%Lp' "$WP13_SIGNED_RELEASE_MANIFEST")" = 600
grep -Fx 'kind=proofmark-signed-release-candidate-v1' "$WP13_SIGNED_RELEASE_MANIFEST" >/dev/null
grep -Fx "commit=$candidate_commit" "$WP13_SIGNED_RELEASE_MANIFEST" >/dev/null
grep -Fx "candidate_binary_sha256=$candidate_digest" "$WP13_SIGNED_RELEASE_MANIFEST" >/dev/null
grep -Fx "team_id=$candidate_team_id" "$WP13_SIGNED_RELEASE_MANIFEST" >/dev/null
grep -Fx "identity_sha256=$candidate_identity_digest" "$WP13_SIGNED_RELEASE_MANIFEST" >/dev/null
grep -Fx 'apple_signature=PASS' "$WP13_SIGNED_RELEASE_MANIFEST" >/dev/null
grep -Fx 'signed_wp10=PASS' "$WP13_SIGNED_RELEASE_MANIFEST" >/dev/null
grep -Fx 'signed_wp11_independent=PASS' "$WP13_SIGNED_RELEASE_MANIFEST" >/dev/null
grep -Fx 'archives=5' "$WP13_SIGNED_RELEASE_MANIFEST" >/dev/null
grep -Fx 'sboms_spdx23=5' "$WP13_SIGNED_RELEASE_MANIFEST" >/dev/null

DOGFOOD_LEDGER=$WP12_LEDGER \
DOGFOOD_CANDIDATE_BINARY=$WP12_CANDIDATE_BINARY \
DOGFOOD_SECRET_SCAN_LOG=$WP12_SECRET_SCAN_LOG \
DOGFOOD_WP11_VERDICT=$WP12_WP11_VERDICT \
	make gate-wp12-dogfood

make gate-release-candidate-local-prep
preparation_root=$(ls -td artifacts/gates/WP-13/preparation/run.* | head -1)
preparation_manifest_digest=$(shasum -a 256 "$preparation_root/manifest.txt" | awk '{print $1}')
wp12_verdict_digest=$(shasum -a 256 "$WP12_INDEPENDENT_VERDICT" | awk '{print $1}')
wp11_verdict_digest=$(shasum -a 256 "$WP12_WP11_VERDICT" | awk '{print $1}')
signed_release_manifest_digest=$(shasum -a 256 "$WP13_SIGNED_RELEASE_MANIFEST" | awk '{print $1}')

handoff=artifacts/gates/WP-13/handoff.md
temporary=$(mktemp artifacts/gates/WP-13/.handoff.XXXXXXXX)
chmod 0600 "$temporary"
trap 'rm -f "$temporary"' EXIT HUP INT TERM
{
	printf '# Proofmark WP-13 technical handoff\n\n'
	printf -- '- Candidate commit: `%s`\n' "$candidate_commit"
	printf -- '- Candidate binary SHA-256: `%s`\n' "$candidate_digest"
	printf -- '- Dogfood chain head: `%s`\n' "$chain_head"
	printf -- '- WP-11 independent verdict SHA-256: `%s`\n' "$wp11_verdict_digest"
	printf -- '- WP-12 independent verdict SHA-256: `%s`\n' "$wp12_verdict_digest"
	printf -- '- Signed release manifest SHA-256: `%s`\n' "$signed_release_manifest_digest"
	printf -- '- WP-13 maker preparation manifest SHA-256: `%s`\n\n' "$preparation_manifest_digest"
	printf '## Platform observations\n\n'
	printf -- '- macOS arm64: native observed on the exact candidate.\n'
	printf -- '- macOS amd64, Linux amd64/arm64, Windows amd64: retain the labels recorded by the current verified platform manifests; no unrecorded native claim is implied.\n\n'
	printf '## External-operation ledger\n\n'
	printf -- '- Repository publication and public release: unperformed unless a later evidence-backed entry says otherwise.\n'
	printf -- '- Homebrew and winget submission: unperformed unless a later evidence-backed entry says otherwise.\n'
	printf -- '- Penetration test: unperformed unless an authorized independent report and retest digest are attached. Public launch remains blocked while it is unperformed.\n'
	printf -- '- Trademark, disclosure address, CLA legal approval, notarization, and Windows signing: retain their explicit PLAN.md checkpoint states; no success is inferred.\n\n'
	printf '## First maintenance commands\n\n```sh\nmake verify-change\nmake verify-nightly\nmake test-hook-contract-offline\n```\n\n'
	printf 'Cold resume: read `PLAN.md` from the beginning, re-run the last recorded passing gate with network disabled, and do not cross an external authorization checkpoint without fresh explicit approval.\n'
} >"$temporary"
mv "$temporary" "$handoff"
trap - EXIT HUP INT TERM
printf 'WP-13 RELEASE-CANDIDATE MAKER PASS; INDEPENDENT INSTALL STILL REQUIRED\nhandoff: %s\n' "$handoff"
