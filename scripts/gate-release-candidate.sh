#!/bin/sh
set -eu
umask 077

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repository_root"
if test -n "$(git status --porcelain --untracked-files=all)"; then
	printf '%s\n' 'release-candidate gate requires a clean tracked and untracked tree' >&2
	exit 2
fi

: "${WP12_SYNTHETIC_MANIFEST:?WP12_SYNTHETIC_MANIFEST must name the revised synthetic WP-12 PASS manifest}"
: "${WP12_CANDIDATE_BINARY:?WP12_CANDIDATE_BINARY must name the exact notarized candidate}"
: "${WP12_WP10_MANIFEST:?WP12_WP10_MANIFEST must name the notarized WP-10 candidate manifest}"
: "${WP12_WP11_VERDICT:?WP12_WP11_VERDICT must bind the exact notarized candidate}"
: "${WP13_SIGNED_RELEASE_MANIFEST:?WP13_SIGNED_RELEASE_MANIFEST must bind the exact notarized release artifacts}"

extract_one() {
	permitmark_key=$1
	permitmark_file=$2
	permitmark_count=$(awk -F= -v key="$permitmark_key" '$1 == key { count++ } END { print count + 0 }' "$permitmark_file")
	test "$permitmark_count" -eq 1
	permitmark_value=$(sed -n "s/^${permitmark_key}=//p" "$permitmark_file")
	test -n "$permitmark_value"
	printf '%s\n' "$permitmark_value"
}

test "$(stat -f '%Lp' "$WP12_SYNTHETIC_MANIFEST")" = 600
grep -Fx 'kind=permitmark-wp12-synthetic-qualification-v1' "$WP12_SYNTHETIC_MANIFEST" >/dev/null
grep -Fx 'verdict=WP-12 SYNTHETIC QUALIFICATION PASS; REAL-WORK DOGFOOD WAIVED AND UNPERFORMED' "$WP12_SYNTHETIC_MANIFEST" >/dev/null
grep -Fx 'real_work_dogfood=UNPERFORMED;PERMANENTLY_WAIVED_BY_PRODUCT_OWNER_2026-08-13' "$WP12_SYNTHETIC_MANIFEST" >/dev/null
grep -Fx 'qualifying_real_work_hours=0;not_required_by_revised_acceptance' "$WP12_SYNTHETIC_MANIFEST" >/dev/null
grep -Fx 'residual_risk=ACCEPTED;no_long_duration_real_work_usability_update_or_sleep_reboot_observation' "$WP12_SYNTHETIC_MANIFEST" >/dev/null
grep -Fx 'synthetic_cycles=20' "$WP12_SYNTHETIC_MANIFEST" >/dev/null
grep -Fx 'synthetic_decisions=60;allow=20;ask=20;deny=20' "$WP12_SYNTHETIC_MANIFEST" >/dev/null
grep -Fx 'tracked_and_untracked_tree=clean' "$WP12_SYNTHETIC_MANIFEST" >/dev/null
grep -Fx 'network=disabled' "$WP12_SYNTHETIC_MANIFEST" >/dev/null
grep -Fx 'production_source_diff_from_candidate=clean;cmd_internal_go_mod_go_sum' "$WP12_SYNTHETIC_MANIFEST" >/dev/null
grep -Fx 'broker_recovery=PASS;bound_to_independent_notarized_wp11_kill_matrix' "$WP12_SYNTHETIC_MANIFEST" >/dev/null
grep -Fx 'keychain_locked_behavior=PASS;simulated_fail_closed;no_fallback' "$WP12_SYNTHETIC_MANIFEST" >/dev/null
grep -Fx 'redaction_50mib=PASS;bound_to_independent_notarized_wp11' "$WP12_SYNTHETIC_MANIFEST" >/dev/null
grep -Fx 'hook_contract=PASS;offline' "$WP12_SYNTHETIC_MANIFEST" >/dev/null
grep -Fx 'native_exact_notarized_candidate=PASS;keychain_ipc_hooks_evidence_dashboard_cleanup' "$WP12_SYNTHETIC_MANIFEST" >/dev/null
grep -F 'notarization=PASS;Accepted;submission_id=' "$WP12_SYNTHETIC_MANIFEST" >/dev/null
grep -Fx 'secret_artifact_scan=PASS;raw_and_four_base64_forms' "$WP12_SYNTHETIC_MANIFEST" >/dev/null

candidate_commit=$(extract_one candidate_source_commit "$WP12_SYNTHETIC_MANIFEST")
candidate_digest=$(extract_one candidate_binary_sha256 "$WP12_SYNTHETIC_MANIFEST")
candidate_team_id=$(extract_one team_id "$WP12_SYNTHETIC_MANIFEST")
candidate_identity_digest=$(extract_one identity_sha256 "$WP12_SYNTHETIC_MANIFEST")
chain_head=$(extract_one synthetic_chain_head "$WP12_SYNTHETIC_MANIFEST")
gate_source_commit=$(extract_one gate_source_commit "$WP12_SYNTHETIC_MANIFEST")
wp10_manifest_digest=$(extract_one notarized_wp10_manifest_sha256 "$WP12_SYNTHETIC_MANIFEST")
wp11_manifest_digest=$(extract_one notarized_wp11_independent_verdict_sha256 "$WP12_SYNTHETIC_MANIFEST")
signature_observation_digest=$(extract_one notarized_candidate_observation_sha256 "$WP12_SYNTHETIC_MANIFEST")
install_observation_digest=$(extract_one install_observation_sha256 "$WP12_SYNTHETIC_MANIFEST")
gate_log_digest=$(extract_one gate_log_sha256 "$WP12_SYNTHETIC_MANIFEST")
grep -Fx "synthetic_evidence_chain=PASS;sequence=60;anchor_match=true;chain_head=$chain_head" "$WP12_SYNTHETIC_MANIFEST" >/dev/null
test "$candidate_digest" = "$(shasum -a 256 "$WP12_CANDIDATE_BINARY" | awk '{print $1}')"
test "$wp10_manifest_digest" = "$(shasum -a 256 "$WP12_WP10_MANIFEST" | awk '{print $1}')"
test "$wp11_manifest_digest" = "$(shasum -a 256 "$WP12_WP11_VERDICT" | awk '{print $1}')"
git cat-file -e "$gate_source_commit^{commit}"
git diff --quiet "$candidate_commit"..HEAD -- cmd internal go.mod go.sum

wp12_artifact_root=$(dirname -- "$WP12_SYNTHETIC_MANIFEST")
wp12_signature_observation="$wp12_artifact_root/verification/notarized-candidate-observation.txt"
wp12_install_observation="$wp12_artifact_root/install/install-observation.json"
wp12_gate_log="$wp12_artifact_root/gate.log"
test "$(stat -f '%Lp' "$wp12_artifact_root")" = 700
test "$(stat -f '%Lp' "$wp12_signature_observation")" = 600
test "$(stat -f '%Lp' "$wp12_install_observation")" = 600
test "$(stat -f '%Lp' "$wp12_gate_log")" = 600
test "$signature_observation_digest" = "$(shasum -a 256 "$wp12_signature_observation" | awk '{print $1}')"
test "$install_observation_digest" = "$(shasum -a 256 "$wp12_install_observation" | awk '{print $1}')"
test "$gate_log_digest" = "$(shasum -a 256 "$wp12_gate_log" | awk '{print $1}')"
test "$(jq -er '.candidate_sha256' "$wp12_install_observation")" = "$candidate_digest"
test "$(jq -er '.synthetic_cycles' "$wp12_install_observation")" -eq 20
test "$(jq -er '.allow_decisions' "$wp12_install_observation")" -eq 20
test "$(jq -er '.ask_decisions' "$wp12_install_observation")" -eq 20
test "$(jq -er '.deny_decisions' "$wp12_install_observation")" -eq 20
test "$(jq -er '.final_sequence' "$wp12_install_observation")" -eq 60
test "$(jq -er '.chain_head' "$wp12_install_observation")" = "$chain_head"
test "$(jq -er '.anchor_match' "$wp12_install_observation")" = true
test "$(jq -er '.keychain_cleanup' "$wp12_install_observation")" = 'PASS;managed_value_signing_seed_anchor_absent'
test "$(jq -er '.state_cleanup' "$wp12_install_observation")" = 'PASS;ownership_marked_state_absent'

test "$(stat -f '%Lp' "$WP12_WP10_MANIFEST")" = 600
test "$(stat -f '%Lp' "$WP12_WP11_VERDICT")" = 600
grep -Fx 'kind=permitmark-wp11-notarized-independent-verdict-v1' "$WP12_WP11_VERDICT" >/dev/null
grep -Fx 'verdict=PASS' "$WP12_WP11_VERDICT" >/dev/null
grep -Fx 'unresolved_findings=0' "$WP12_WP11_VERDICT" >/dev/null
grep -Fx "candidate_source_commit=$candidate_commit" "$WP12_WP11_VERDICT" >/dev/null
grep -Fx "candidate_binary_sha256=$candidate_digest" "$WP12_WP11_VERDICT" >/dev/null
grep -Fx "identity_sha256=$candidate_identity_digest" "$WP12_WP11_VERDICT" >/dev/null
grep -Fx "team_id=$candidate_team_id" "$WP12_WP11_VERDICT" >/dev/null

test "$(stat -f '%Lp' "$WP13_SIGNED_RELEASE_MANIFEST")" = 600
grep -Fx 'kind=permitmark-notarized-release-candidate-v1' "$WP13_SIGNED_RELEASE_MANIFEST" >/dev/null
grep -Fx "commit=$candidate_commit" "$WP13_SIGNED_RELEASE_MANIFEST" >/dev/null
grep -Fx "candidate_binary_sha256=$candidate_digest" "$WP13_SIGNED_RELEASE_MANIFEST" >/dev/null
grep -Fx "team_id=$candidate_team_id" "$WP13_SIGNED_RELEASE_MANIFEST" >/dev/null
grep -Fx "identity_sha256=$candidate_identity_digest" "$WP13_SIGNED_RELEASE_MANIFEST" >/dev/null
grep -Fx 'apple_signature=PASS;secure_timestamp' "$WP13_SIGNED_RELEASE_MANIFEST" >/dev/null
grep -Fx 'notarized_wp10=PASS' "$WP13_SIGNED_RELEASE_MANIFEST" >/dev/null
grep -Fx 'notarized_wp11_independent=PASS' "$WP13_SIGNED_RELEASE_MANIFEST" >/dev/null
grep -Fx 'archives=5' "$WP13_SIGNED_RELEASE_MANIFEST" >/dev/null
grep -Fx 'sboms_spdx23=5' "$WP13_SIGNED_RELEASE_MANIFEST" >/dev/null
grep -Fx 'apple_signature_scope=darwin_arm64_exact_notarized_candidate_only;other_targets_unsigned_preview' "$WP13_SIGNED_RELEASE_MANIFEST" >/dev/null
grep -Fx 'wp12_synthetic_qualification=PASS' "$WP13_SIGNED_RELEASE_MANIFEST" >/dev/null
grep -Fx 'reproducible_cross_builds=PASS;targets=5;pre_sign_darwin_arm64_match=true' "$WP13_SIGNED_RELEASE_MANIFEST" >/dev/null
grep -Fx 'real_work_dogfood=UNPERFORMED;PERMANENTLY_WAIVED_BY_PRODUCT_OWNER_2026-08-13' "$WP13_SIGNED_RELEASE_MANIFEST" >/dev/null
grep -Fx 'residual_risk=ACCEPTED;no_long_duration_real_work_usability_update_or_sleep_reboot_observation' "$WP13_SIGNED_RELEASE_MANIFEST" >/dev/null
grep -F 'notarization=PASS;Accepted;submission_id=' "$WP13_SIGNED_RELEASE_MANIFEST" >/dev/null
grep -Fx 'publication=UNPERFORMED' "$WP13_SIGNED_RELEASE_MANIFEST" >/dev/null
grep -Fx 'verdict=WP-13 NOTARIZED RELEASE BUNDLE PASS; UNPUBLISHED' "$WP13_SIGNED_RELEASE_MANIFEST" >/dev/null

signed_release_packaging_commit=$(extract_one packaging_commit "$WP13_SIGNED_RELEASE_MANIFEST")
signed_release_wp10_digest=$(extract_one notarized_wp10_manifest_sha256 "$WP13_SIGNED_RELEASE_MANIFEST")
signed_release_wp11_digest=$(extract_one notarized_wp11_independent_verdict_sha256 "$WP13_SIGNED_RELEASE_MANIFEST")
signed_release_wp12_digest=$(extract_one wp12_synthetic_manifest_sha256 "$WP13_SIGNED_RELEASE_MANIFEST")
signed_release_bundle_relative=$(extract_one release_bundle_relative_path "$WP13_SIGNED_RELEASE_MANIFEST")
signed_release_checksums_digest=$(extract_one release_checksums_sha256 "$WP13_SIGNED_RELEASE_MANIFEST")
signed_release_provenance_digest=$(extract_one release_provenance_sha256 "$WP13_SIGNED_RELEASE_MANIFEST")
signed_release_metadata_digest=$(extract_one release_metadata_sha256 "$WP13_SIGNED_RELEASE_MANIFEST")
test "$signed_release_wp10_digest" = "$(shasum -a 256 "$WP12_WP10_MANIFEST" | awk '{print $1}')"
test "$signed_release_wp11_digest" = "$(shasum -a 256 "$WP12_WP11_VERDICT" | awk '{print $1}')"
test "$signed_release_wp12_digest" = "$(shasum -a 256 "$WP12_SYNTHETIC_MANIFEST" | awk '{print $1}')"
git cat-file -e "$signed_release_packaging_commit^{commit}"
git diff --quiet "$candidate_commit".."$signed_release_packaging_commit" -- cmd internal go.mod go.sum
case "$signed_release_bundle_relative" in
	artifacts/gates/WP-13/signed-release/*/release) ;;
	*) printf '%s\n' 'signed release bundle path is outside the private WP-13 artifact tree' >&2; exit 2 ;;
esac
signed_release_bundle="$repository_root/$signed_release_bundle_relative"
test -d "$signed_release_bundle"
test "$(stat -f '%Lp' "$signed_release_bundle")" = 700
test "$signed_release_checksums_digest" = "$(shasum -a 256 "$signed_release_bundle/checksums.txt" | awk '{print $1}')"
test "$signed_release_provenance_digest" = "$(shasum -a 256 "$signed_release_bundle/provenance.intoto.jsonl" | awk '{print $1}')"
test "$signed_release_metadata_digest" = "$(shasum -a 256 "$signed_release_bundle/snapshot.json" | awk '{print $1}')"
export PERMITMARK_EXPECT_SIGNED_ARM64=1
export PERMITMARK_EXPECT_NOTARIZED_ARM64=1
export PERMITMARK_SIGNED_CANDIDATE="$WP12_CANDIDATE_BINARY"
wp10_artifact_root=$(dirname -- "$WP12_WP10_MANIFEST")
export PERMITMARK_NOTARIZATION_ARCHIVE="$wp10_artifact_root/permitmark-notarization.zip"
export PERMITMARK_NOTARIZATION_INFO="$wp10_artifact_root/submission-info.json"
export PERMITMARK_NOTARIZATION_LOG="$wp10_artifact_root/notary-log.json"
scripts/verify-artifact.sh "$signed_release_bundle_relative"
unset PERMITMARK_EXPECT_SIGNED_ARM64 PERMITMARK_EXPECT_NOTARIZED_ARM64 PERMITMARK_SIGNED_CANDIDATE
unset PERMITMARK_NOTARIZATION_ARCHIVE PERMITMARK_NOTARIZATION_INFO PERMITMARK_NOTARIZATION_LOG

WP13_RELEASE_CANDIDATE=$WP12_CANDIDATE_BINARY \
WP13_RELEASE_WP10_MANIFEST=$WP12_WP10_MANIFEST \
WP13_RELEASE_WP11_VERDICT=$WP12_WP11_VERDICT \
WP13_RELEASE_WP12_MANIFEST=$WP12_SYNTHETIC_MANIFEST \
	make gate-wp13-signed-release
repeated_signed_release_root=$(ls -td artifacts/gates/WP-13/signed-release/run.* | head -1)
grep -Fx "release_checksums_sha256=$signed_release_checksums_digest" "$repeated_signed_release_root/manifest.txt" >/dev/null

WP12_SYNTHETIC_CANDIDATE=$WP12_CANDIDATE_BINARY \
WP12_SYNTHETIC_WP10_MANIFEST=$WP12_WP10_MANIFEST \
WP12_SYNTHETIC_WP11_VERDICT=$WP12_WP11_VERDICT \
	make gate-wp12-synthetic

make gate-release-candidate-local-prep
preparation_root=$(ls -td artifacts/gates/WP-13/preparation/run.* | head -1)
preparation_manifest_digest=$(shasum -a 256 "$preparation_root/manifest.txt" | awk '{print $1}')
wp12_manifest_digest=$(shasum -a 256 "$WP12_SYNTHETIC_MANIFEST" | awk '{print $1}')
wp11_verdict_digest=$(shasum -a 256 "$WP12_WP11_VERDICT" | awk '{print $1}')
signed_release_manifest_digest=$(shasum -a 256 "$WP13_SIGNED_RELEASE_MANIFEST" | awk '{print $1}')

make verify-change
make verify-nightly
make test-hook-contract-offline
steady_native_root=$(ls -td artifacts/gates/WP-10/native/run.* | head -1)
steady_native_manifest_digest=$(shasum -a 256 "$steady_native_root/manifest.txt" | awk '{print $1}')

handoff=artifacts/gates/WP-13/handoff.md
temporary=$(mktemp artifacts/gates/WP-13/.handoff.XXXXXXXX)
chmod 0600 "$temporary"
trap 'rm -f "$temporary"' EXIT HUP INT TERM
{
	printf '# PermitMark WP-13 technical handoff\n\n'
	printf -- '- Candidate commit: `%s`\n' "$candidate_commit"
	printf -- '- Candidate binary SHA-256: `%s`\n' "$candidate_digest"
	printf -- '- Synthetic qualification chain head: `%s`\n' "$chain_head"
	printf -- '- WP-11 independent verdict SHA-256: `%s`\n' "$wp11_verdict_digest"
	printf -- '- WP-12 synthetic qualification manifest SHA-256: `%s`\n' "$wp12_manifest_digest"
	printf -- '- Real-work dogfood: `UNPERFORMED; PERMANENTLY WAIVED BY PRODUCT OWNER`\n'
	printf -- '- Accepted residual risk: no long-duration real-work usability, update, sleep, or reboot observation.\n'
	printf -- '- Notarized release manifest SHA-256: `%s`\n' "$signed_release_manifest_digest"
	printf -- '- Notarized release bundle checksums SHA-256: `%s`\n' "$signed_release_checksums_digest"
	printf -- '- Signature scope: exact timestamped and Apple-notarized Developer ID macOS arm64 candidate only; the other four targets remain unsigned previews.\n'
	printf -- '- WP-13 maker preparation manifest SHA-256: `%s`\n\n' "$preparation_manifest_digest"
	printf -- '- Steady-state checks: `make verify-change`, `make verify-nightly`, and `make test-hook-contract-offline` all observed PASS.\n'
	printf -- '- Steady-state native manifest SHA-256: `%s`\n\n' "$steady_native_manifest_digest"
	printf '## Platform observations\n\n'
	printf -- '- macOS arm64: native observed on the exact candidate.\n'
	printf -- '- macOS amd64, Linux amd64/arm64, Windows amd64: retain the labels recorded by the current verified platform manifests; no unrecorded native claim is implied.\n\n'
	printf '## External-operation ledger\n\n'
	printf -- '- Repository publication and public release: unperformed unless a later evidence-backed entry says otherwise.\n'
	printf -- '- Homebrew and winget submission: unperformed unless a later evidence-backed entry says otherwise.\n'
	printf -- '- Penetration test: unperformed unless an authorized independent report and retest digest are attached. Public launch remains blocked while it is unperformed.\n'
	printf -- '- Trademark, disclosure address, CLA legal approval, penetration test, and Windows signing retain their explicit launch-readiness ledger states; no success is inferred.\n\n'
	printf '## First maintenance commands\n\n```sh\nmake verify-change\nmake verify-nightly\nmake test-hook-contract-offline\n```\n\n'
	printf 'Cold resume: read `docs/public-release.md` and `packaging/public-launch-status.json`, re-run the last recorded passing gate with network disabled, and do not cross an external authorization checkpoint without fresh explicit approval.\n'
} >"$temporary"
mv "$temporary" "$handoff"
trap - EXIT HUP INT TERM

maker_parent=artifacts/gates/WP-13/maker
mkdir -p "$maker_parent"
chmod 0700 "$maker_parent"
maker_root=$(mktemp -d "$maker_parent/run.XXXXXXXX")
chmod 0700 "$maker_root"
cp "$handoff" "$maker_root/handoff.md"
chmod 0600 "$maker_root/handoff.md"
maker_manifest="$maker_root/manifest.txt"
handoff_digest=$(shasum -a 256 "$handoff" | awk '{print $1}')
repeated_signed_release_manifest_digest=$(shasum -a 256 "$repeated_signed_release_root/manifest.txt" | awk '{print $1}')
repeated_wp12_root=$(ls -td artifacts/gates/WP-12/synthetic/run.* | head -1)
repeated_wp12_manifest_digest=$(shasum -a 256 "$repeated_wp12_root/manifest.txt" | awk '{print $1}')
{
	printf 'kind=permitmark-wp13-release-candidate-maker-v1\n'
	printf 'completed_utc=%s\n' "$(date -u '+%Y-%m-%dT%H:%M:%SZ')"
	printf 'gate_source_commit=%s\n' "$(git rev-parse HEAD)"
	printf 'candidate_source_commit=%s\n' "$candidate_commit"
	printf 'candidate_binary_sha256=%s\n' "$candidate_digest"
	printf 'team_id=%s\n' "$candidate_team_id"
	printf 'identity_sha256=%s\n' "$candidate_identity_digest"
	printf 'tracked_and_untracked_tree=clean\n'
	printf 'network=disabled\n'
	printf 'production_source_diff_from_candidate=clean;cmd_internal_go_mod_go_sum\n'
	printf 'input_signed_release_manifest_sha256=%s\n' "$signed_release_manifest_digest"
	printf 'repeated_signed_release_manifest_sha256=%s\n' "$repeated_signed_release_manifest_digest"
	printf 'release_checksums_sha256=%s\n' "$signed_release_checksums_digest"
	printf 'input_wp12_synthetic_manifest_sha256=%s\n' "$wp12_manifest_digest"
	printf 'repeated_wp12_synthetic_manifest_sha256=%s\n' "$repeated_wp12_manifest_digest"
	printf 'wp13_preparation_manifest_sha256=%s\n' "$preparation_manifest_digest"
	printf 'handoff_sha256=%s\n' "$handoff_digest"
	printf 'notarized_bundle=PASS;archives=5;sboms_spdx23=5;darwin_arm64_exact_candidate\n'
	printf 'wp12_synthetic=PASS;cycles=20;decisions=60\n'
	printf 'local_preparation=PASS;commands=25;race;invariants=11;fuzz_targets=6;zero_egress;secret_scan\n'
	printf 'clean_user_install=UNPERFORMED;separate_maker_and_independent_steps_required\n'
	printf 'steady_state=PASS;verify_change;verify_nightly;hook_contract_offline\n'
	printf 'steady_state_native_manifest_sha256=%s\n' "$steady_native_manifest_digest"
	printf 'independent_verification=UNPERFORMED;required_for_WP13_exit\n'
	printf 'real_work_dogfood=UNPERFORMED;PERMANENTLY_WAIVED_BY_PRODUCT_OWNER_2026-08-13\n'
	printf 'residual_risk=ACCEPTED;no_long_duration_real_work_usability_update_or_sleep_reboot_observation\n'
	printf 'penetration_test=UNPERFORMED;public_launch_blocked\n'
	printf 'notarization=PASS;Accepted;standalone_binary_stapling_not_applicable\n'
	printf 'publication=UNPERFORMED\n'
	printf 'verdict=WP-13 RELEASE-CANDIDATE MAKER PASS; INDEPENDENT INSTALL STILL REQUIRED\n'
} >"$maker_manifest"
chmod 0600 "$maker_manifest"
test -z "$(git status --porcelain --untracked-files=all)"
printf 'WP-13 RELEASE-CANDIDATE MAKER PASS; INDEPENDENT INSTALL STILL REQUIRED\nhandoff: %s\nartifacts: %s\n' "$handoff" "$maker_root"
