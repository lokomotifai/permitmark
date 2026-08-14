#!/bin/sh
set -eu

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repository_root"

ledger=packaging/public-launch-status.json
test -f "$ledger"
command -v jq >/dev/null 2>&1

jq -e '
  .schema_version == 1 and
  (.public_launch_status == "blocked" or .public_launch_status == "ready") and
  .technical_candidate.status == "independent-notarized-wp13-pass-private-technical-candidate" and
  .technical_candidate.product_name_at_observation == "PermitMark" and
  .technical_candidate.former_product_name == "Proofmark" and
  .technical_candidate.gate_source_commit == "593c39a0e00332d042342b6fb6aea628c9bc38c5" and
  .technical_candidate.candidate_source_commit == "6210186e73794e306d990b7b66fffdf728e40410" and
  .technical_candidate.candidate_sha256 == "0a248b7238bf5cabf77652bce5ea21fcf669534075c672e9b312afbcc83a80ad" and
  .technical_candidate.wp10_manifest_sha256 == "313522556d6436dcbbfe1e88a0b22c0247e939a637717edc7f33ab9cbdc85560" and
  .technical_candidate.signature_observation_sha256 == "0eec50d90c8250a0185c4dae1c36bffe79e4db72d2eb0ae657dacca01b8e3d38" and
  .technical_candidate.native_exact_candidate_install_sha256 == "dcd878c236b4046ea6cdc57e24671746ec5c5c1492899525c38f1c93105bb580" and
  .technical_candidate.independent_verdict_sha256 == "397449ac75099986e7420f1142db851e9cfe4a4068d1f73686e1a5e7626cd0de" and
  .technical_candidate.wp12_manifest_sha256 == "4ba6a1f1cbd27902a7706f6fc3002dfa5f5079a3aecd02d7df3f863056686f70" and
  .technical_candidate.wp13_signed_release_manifest_sha256 == "f7985816fcb035a55e8579bc6bcfc05e22809a2123e4fd9ddfad8bdddb73fe92" and
  .technical_candidate.wp13_independent_verdict_sha256 == "27fceed502937dc8c39ebb467bf6d7cebf0ee80d792663df8c492fc0f306a8ad" and
  .technical_candidate.notarization_submission_id == "8d8eed1e-6c13-4bd6-af0b-2fa30c0a0e92" and
  .technical_candidate.notarization_status == "Accepted" and
  (.technical_candidate.observed_at | test("^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z$")) and
  .private_repository_bootstrap.status == "pushed-private" and
  .private_repository_bootstrap.repository == "lokomotifai/permitmark" and
  .private_repository_bootstrap.url == "https://github.com/lokomotifai/permitmark" and
  .private_repository_bootstrap.renamed_from == "lokomotifai/proofmark" and
  .private_repository_bootstrap.rename_target == "lokomotifai/permitmark" and
  .private_repository_bootstrap.rename_status == "observed" and
  .private_repository_bootstrap.visibility == "private" and
  .private_repository_bootstrap.empty == false and
  .private_repository_bootstrap.branch_count == 1 and
  .private_repository_bootstrap.local_remote_configured == true and
  .private_repository_bootstrap.push_performed == true and
  .private_repository_bootstrap.ruleset_status == "unavailable-http-403-upgrade-pro-or-public-required" and
  .private_repository_bootstrap.local_head_at_observation == "44fc2ba6468698f3525a7259dddf73ac1d9923cb" and
  .private_repository_bootstrap.evidence.digest == "36f59cfbb1c7f260dfafc9f5e42838a0e3d8daafd9b4edb3d98898d69b16bd98" and
  .private_repository_bootstrap.evidence.observed_at == "2026-08-14T06:56:55Z" and
  .private_draft_release.status == "created-private-unpublished" and
  .private_draft_release.repository == "lokomotifai/permitmark" and
  .private_draft_release.release_id == 370570260 and
  .private_draft_release.tag == "v0.1.0-preview.0" and
  .private_draft_release.tag_target == "6210186e73794e306d990b7b66fffdf728e40410" and
  .private_draft_release.draft == true and
  .private_draft_release.prerelease == true and
  .private_draft_release.published == false and
  .private_draft_release.asset_count == 5 and
  .private_draft_release.scope == "macos-arm64-private-technical-preview" and
  .private_draft_release.evidence.digest == "79aafdbaf1730f31e2630badc84f20a663803b13ec93f473cbc6fdd6835154d5" and
  .private_draft_release.evidence.observed_at == "2026-08-14T12:49:26Z" and
  .private_repository_security.status == "dependabot-enabled-no-open-alerts" and
  .private_repository_security.vulnerability_alerts == true and
  .private_repository_security.automated_security_fixes == true and
  .private_repository_security.open_dependabot_alerts == 0 and
  .private_repository_security.private_vulnerability_reporting == "unavailable-for-private-repository" and
  .private_repository_security.disclosure_route_checkpoint_satisfied == false and
  .private_repository_security.evidence.digest == "56dca827ff91509ab218e824918c345ee4f766fdfe1749a1405ed56b7690d512" and
  .private_repository_security.evidence.observed_at == "2026-08-14T12:52:25Z" and
  .public_repository_observation.status == "public-hardened-source-repository" and
  .public_repository_observation.repository == "lokomotifai/permitmark" and
  .public_repository_observation.url == "https://github.com/lokomotifai/permitmark" and
  .public_repository_observation.visibility == "public" and
  .public_repository_observation.repository_http == 200 and
  .public_repository_observation.default_branch == "main" and
  .public_repository_observation.branch_protection.required_status == "verify" and
  .public_repository_observation.branch_protection.strict == true and
  .public_repository_observation.branch_protection.required_approving_reviews == 1 and
  .public_repository_observation.branch_protection.dismiss_stale_reviews == true and
  .public_repository_observation.branch_protection.require_last_push_approval == true and
  .public_repository_observation.branch_protection.required_linear_history == true and
  .public_repository_observation.branch_protection.allow_force_pushes == false and
  .public_repository_observation.branch_protection.allow_deletions == false and
  .public_repository_observation.branch_protection.required_conversation_resolution == true and
  .public_repository_observation.branch_protection.admins_enforced == false and
  .public_repository_observation.actions.default_workflow_permissions == "read" and
  .public_repository_observation.actions.can_approve_pull_requests == false and
  .public_repository_observation.security.private_vulnerability_reporting == true and
  .public_repository_observation.security.external_disclosure_e2e == "unperformed" and
  .public_repository_observation.security.secret_scanning == true and
  .public_repository_observation.security.push_protection == true and
  .public_repository_observation.security.dependabot_security_updates == true and
  .public_repository_observation.security.open_secret_scanning_alerts == 0 and
  .public_repository_observation.security.open_dependabot_alerts == 0 and
  .public_repository_observation.security.codeql_default_setup == "configured" and
  .public_repository_observation.security.codeql_languages == ["actions", "go"] and
  .public_repository_observation.security.codeql_query_suite == "extended" and
  .public_repository_observation.security.codeql_threat_model == "remote_and_local" and
  .public_repository_observation.security.codeql_run_id == 31804284725 and
  .public_repository_observation.security.codeql_run_conclusion == "success" and
  .public_repository_observation.security.codeql_initial_open_alerts == 75 and
  .public_repository_observation.security.codeql_dismissed_false_positive == 51 and
  .public_repository_observation.security.codeql_dismissed_used_in_tests == 24 and
  .public_repository_observation.security.codeql_open_alerts == 0 and
  .public_repository_observation.draft_release.id == 370570260 and
  .public_repository_observation.draft_release.draft == true and
  .public_repository_observation.draft_release.prerelease == true and
  .public_repository_observation.draft_release.published == false and
  .public_repository_observation.draft_release.asset_count == 5 and
  .public_repository_observation.evidence.digest == "2b309badb9081cb34776d32f40a1c53e84b14b7293f8fcc58985211d010cf5e3" and
  .public_repository_observation.evidence.observed_at == "2026-08-14T13:35:43Z" and
  .private_vulnerability_reporting_e2e.status == "synthetic-external-report-acknowledged-and-closed" and
  .private_vulnerability_reporting_e2e.repository == "lokomotifai/permitmark" and
  .private_vulnerability_reporting_e2e.reporter == "komunite-dev" and
  .private_vulnerability_reporting_e2e.reporter_direct_collaborator == false and
  .private_vulnerability_reporting_e2e.test_token == "PVR-20260814-PERMITMARK-SYNTHETIC-01" and
  .private_vulnerability_reporting_e2e.ghsa_id == "GHSA-xj8q-rcm4-hh69" and
  .private_vulnerability_reporting_e2e.maintainer == "fatihguner" and
  .private_vulnerability_reporting_e2e.maintainer_comment_id == 273590 and
  .private_vulnerability_reporting_e2e.state == "closed" and
  .private_vulnerability_reporting_e2e.published == false and
  .private_vulnerability_reporting_e2e.cve == false and
  .private_vulnerability_reporting_e2e.secret_exploit_or_live_data == false and
  .private_vulnerability_reporting_e2e.evidence.digest == "b37586b1d9069a82106d40e298c5e84f2c21455ca47691e8a24df4ddd9190142" and
  .private_vulnerability_reporting_e2e.evidence.observed_at == "2026-08-14T13:58:46Z" and
  .penetration_test_decision.status == "temporarily-deferred-by-product-owner" and
  .penetration_test_decision.test_performed == false and
  .penetration_test_decision.retest_performed == false and
  .penetration_test_decision.release_scope == "v0.1.0-preview.0-macos-arm64" and
  .penetration_test_decision.public_preview_release_may_proceed == true and
  .penetration_test_decision.stable_release_requires_reopen == true and
  .penetration_test_decision.residual_security_risk == "accepted-for-preview" and
  .penetration_test_decision.evidence.digest == "fe8f582c7d4f923c04ac89c77edb47bb608456e87b328a7328e55fb4dea38e12" and
  .penetration_test_decision.evidence.observed_at == "2026-08-14T13:58:46Z" and
  .public_github_release.status == "published-prerelease-macos-arm64" and
  .public_github_release.repository == "lokomotifai/permitmark" and
  .public_github_release.release_id == 370570260 and
  .public_github_release.url == "https://github.com/lokomotifai/permitmark/releases/tag/v0.1.0-preview.0" and
  .public_github_release.tag == "v0.1.0-preview.0" and
  .public_github_release.tag_target == "6210186e73794e306d990b7b66fffdf728e40410" and
  .public_github_release.draft == false and
  .public_github_release.prerelease == true and
  .public_github_release.published_at == "2026-08-14T14:06:31Z" and
  .public_github_release.asset_count == 5 and
  .public_github_release.archive_sha256 == "2a011b2dae773cc38e86f48e177556eac575b5aca1ada4baa1b30b3a5a34bdf6" and
  .public_github_release.candidate_sha256 == "0a248b7238bf5cabf77652bce5ea21fcf669534075c672e9b312afbcc83a80ad" and
  .public_github_release.anonymous_download_http == 200 and
  .public_github_release.strict_codesign == true and
  .public_github_release.clean_user_install == "PASS;allow_ask_deny;sequence=3;anchor_match=true;cleanup=PASS" and
  .public_github_release.evidence.digest == "a027705f021afad1512c5e9fd8533279c35aebea7071cd6b3c3a7dabec4c429b" and
  .public_github_release.evidence.observed_at == "2026-08-14T14:11:58Z" and
  .homebrew_submission_observation.status == "public-custom-tap-install-cycle-pass" and
  .homebrew_submission_observation.repository == "lokomotifai/homebrew-tap" and
  .homebrew_submission_observation.url == "https://github.com/lokomotifai/homebrew-tap" and
  .homebrew_submission_observation.visibility == "public" and
  .homebrew_submission_observation.default_branch == "main" and
  .homebrew_submission_observation.tap_commit == "8a2690ebd66ef036a1c4225922190e5022bd51b8" and
  .homebrew_submission_observation.cask == "lokomotifai/tap/permitmark" and
  .homebrew_submission_observation.version == "0.1.0-preview.0" and
  .homebrew_submission_observation.architecture == "arm64-only" and
  .homebrew_submission_observation.archive_sha256 == "2a011b2dae773cc38e86f48e177556eac575b5aca1ada4baa1b30b3a5a34bdf6" and
  .homebrew_submission_observation.installed_binary_sha256 == "0a248b7238bf5cabf77652bce5ea21fcf669534075c672e9b312afbcc83a80ad" and
  .homebrew_submission_observation.strict_audit == true and
  .homebrew_submission_observation.install == "PASS" and
  .homebrew_submission_observation.strict_codesign == true and
  .homebrew_submission_observation.uninstall_cleanup == true and
  .homebrew_submission_observation.security.secret_scanning == true and
  .homebrew_submission_observation.security.push_protection == true and
  .homebrew_submission_observation.security.dependabot_security_updates == true and
  .homebrew_submission_observation.security.open_secret_scanning_alerts == 0 and
  .homebrew_submission_observation.security.open_dependabot_alerts == 0 and
  .homebrew_submission_observation.security.actions_default_workflow_permissions == "read" and
  .homebrew_submission_observation.security.actions_can_approve_pull_requests == false and
  .homebrew_submission_observation.security.main_linear_history == true and
  .homebrew_submission_observation.security.main_allow_force_pushes == false and
  .homebrew_submission_observation.security.main_allow_deletions == false and
  .homebrew_submission_observation.security.main_required_conversation_resolution == true and
  .homebrew_submission_observation.evidence.digest == "1b6debb3b74bb873dbf9c863d3ad7f2b429f4611ef566fbbed6131cd5f7becfc" and
  .homebrew_submission_observation.evidence.observed_at == "2026-08-14T14:16:05Z" and
  .preliminary_trademark_screening.status == "permitmark-owner-attested-cleared-for-current-public-use" and
  .preliminary_trademark_screening.selected_name == "PermitMark" and
  .preliminary_trademark_screening.former_name == "Proofmark" and
  .preliminary_trademark_screening.legal_clearance == true and
  .preliminary_trademark_screening.public_name_frozen == true and
  .preliminary_trademark_screening.permitmark_tmview_exact == "no-results-observed" and
  .preliminary_trademark_screening.permitmark_uspto_exact == "no-results-observed" and
  .preliminary_trademark_screening.permitmark_wipo_madrid_exact == "no-results-observed" and
  .preliminary_trademark_screening.former_proofmark_uspto_live_exact_serial == "99477001" and
  .preliminary_trademark_screening.former_proofmark_ukipo_registered_exact == "UK00003603405" and
  .preliminary_trademark_screening.former_proofmark_ukipo_registered_similar == "UK00003974740" and
  .preliminary_trademark_screening.report == "docs/trademark-screening.md" and
  .preliminary_trademark_screening.evidence.digest == "17e725219a1aa3b3f6160d34873ea8d21bafd456f1f275a1fd3f17a9016ef4a4" and
  .preliminary_trademark_screening.evidence.observed_at == "2026-08-14T13:05:07Z" and
  (.checkpoints[] | select(.id == "exact_candidate_live_claude_walkthrough") |
    .status == "observed" and
    .evidence.digest == "bb189ee7f108f72fede80f94d01626af389afd5f638b5ba53e14443eb6bb4765" and
    .evidence.observed_at == "2026-08-14T08:01:16Z") and
  (.checkpoints[] | select(.id == "permitmark_requalification") |
    .status == "observed" and
    .evidence.digest == "27fceed502937dc8c39ebb467bf6d7cebf0ee80d792663df8c492fc0f306a8ad" and
    .evidence.observed_at == "2026-08-14T12:20:02Z") and
  (.checkpoints[] | select(.id == "apple_notarization") |
    .status == "observed" and
    .evidence.digest == "313522556d6436dcbbfe1e88a0b22c0247e939a637717edc7f33ab9cbdc85560" and
    .evidence.observed_at == "2026-08-14T10:39:26Z") and
  (.checkpoints[] | select(.id == "windows_signing_decision") |
    .status == "observed" and
    .evidence.digest == "f39977caf656357d981bef175c45c2deb8186e20016bfb224019330b4eb36cfc" and
    .evidence.observed_at == "2026-08-14T12:49:26Z") and
  (.checkpoints[] | select(.id == "winget_submission") |
    .status == "observed" and
    .evidence.digest == "1525457844dd1f22c5411fd744fd2973c722b8d2d58d77624fe23a232192ccb2" and
    .evidence.observed_at == "2026-08-14T12:49:26Z") and
  (.checkpoints[] | select(.id == "trademark_clearance") |
    .status == "observed" and
    .evidence.digest == "17e725219a1aa3b3f6160d34873ea8d21bafd456f1f275a1fd3f17a9016ef4a4" and
    .evidence.observed_at == "2026-08-14T13:05:07Z") and
  (.checkpoints[] | select(.id == "cla_legal_approval") |
    .status == "observed" and
    .evidence.digest == "e3a0252be025d53c090651b30f835d8372f1ff24cf8737aeb677ee0bd6251499" and
    .evidence.observed_at == "2026-08-14T13:05:07Z") and
  (.checkpoints[] | select(.id == "public_repository") |
    .status == "observed" and
    .evidence.digest == "2b309badb9081cb34776d32f40a1c53e84b14b7293f8fcc58985211d010cf5e3" and
    .evidence.observed_at == "2026-08-14T13:35:43Z") and
  (.checkpoints[] | select(.id == "disclosure_route") |
    .status == "observed" and
    .evidence.digest == "b37586b1d9069a82106d40e298c5e84f2c21455ca47691e8a24df4ddd9190142" and
    .evidence.observed_at == "2026-08-14T13:58:46Z") and
  (.checkpoints[] | select(.id == "penetration_test") |
    .status == "observed" and
    .evidence.digest == "fe8f582c7d4f923c04ac89c77edb47bb608456e87b328a7328e55fb4dea38e12" and
    .evidence.observed_at == "2026-08-14T13:58:46Z") and
  (.checkpoints[] | select(.id == "github_release") |
    .status == "observed" and
    .evidence.digest == "a027705f021afad1512c5e9fd8533279c35aebea7071cd6b3c3a7dabec4c429b" and
    .evidence.observed_at == "2026-08-14T14:11:58Z") and
  (.checkpoints[] | select(.id == "homebrew_submission") |
    .status == "observed" and
    .evidence.digest == "1b6debb3b74bb873dbf9c863d3ad7f2b429f4611ef566fbbed6131cd5f7becfc" and
    .evidence.observed_at == "2026-08-14T14:16:05Z") and
  (.checkpoints | type == "array" and length == 14) and
  ([.checkpoints[].id] | unique | length == 14) and
  ([.checkpoints[].id] | sort) == ([
    "apple_notarization",
    "cla_legal_approval",
    "disclosure_route",
    "exact_candidate_live_claude_walkthrough",
    "github_release",
    "homebrew_submission",
    "penetration_test",
    "permitmark_requalification",
    "public_repository",
    "public_support_scope",
    "repository_namespace",
    "trademark_clearance",
    "windows_signing_decision",
    "winget_submission"
  ] | sort) and
  all(.checkpoints[];
    (.status == "observed" or .status == "unperformed") and
    (.requires_user == true) and
    (.next_action | type == "string" and length > 0) and
    (if .status == "observed"
     then (.evidence | type == "object" and (.digest | test("^[0-9a-f]{64}$")) and (.observed_at | test("^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z$")))
     else .evidence == null
     end)
  )
' "$ledger" >/dev/null

blocker_count=$(jq '[.checkpoints[] | select(.status != "observed")] | length' "$ledger")
declared_status=$(jq -r '.public_launch_status' "$ledger")

if test "$blocker_count" -eq 0; then
  test "$declared_status" = ready
  printf '%s\n' 'public_launch_readiness=READY blockers=0'
  exit 0
fi

test "$declared_status" = blocked
printf 'public_launch_readiness=BLOCKED blockers=%s\n' "$blocker_count"
jq -r '.checkpoints[] | select(.status != "observed") | "blocker=" + .id + ";status=" + .status + ";next=" + .next_action' "$ledger"
exit 2
