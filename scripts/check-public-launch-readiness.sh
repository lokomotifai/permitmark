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
  .technical_candidate.status == "historical-invalidated-by-name-migration" and
  .technical_candidate.product_name_at_observation == "Proofmark" and
  .technical_candidate.replacement_product_name == "PermitMark" and
  .technical_candidate.gate_source_commit == "eceb4ec7c7361e3efadd130b2f2e6b3a1e0ea1c6" and
  .technical_candidate.candidate_source_commit == "988e07d2a2ab25831becaaa86721942a65d706de" and
  .technical_candidate.candidate_sha256 == "febe13ae45374b451bb5fde15f43d41b2faac4e1b0a197c0fbdcd46654e42f60" and
  .technical_candidate.independent_verdict_sha256 == "68029557cee3516d03e7a82edc1051cac4c990dc8d8ac7cea7e0eb893c5bac93" and
  (.technical_candidate.observed_at | test("^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z$")) and
  .private_repository_bootstrap.status == "observed" and
  .private_repository_bootstrap.repository == "lokomotifai/permitmark" and
  .private_repository_bootstrap.url == "https://github.com/lokomotifai/permitmark" and
  .private_repository_bootstrap.renamed_from == "lokomotifai/proofmark" and
  .private_repository_bootstrap.rename_target == "lokomotifai/permitmark" and
  .private_repository_bootstrap.rename_status == "observed" and
  .private_repository_bootstrap.visibility == "private" and
  .private_repository_bootstrap.empty == true and
  .private_repository_bootstrap.branch_count == 0 and
  .private_repository_bootstrap.local_remote_configured == false and
  .private_repository_bootstrap.push_performed == false and
  .private_repository_bootstrap.ruleset_status == "unavailable-http-403-upgrade-pro-or-public-required" and
  .private_repository_bootstrap.local_head_at_observation == "df36db1d01fee289265a202c60ad70c50f18972f" and
  .private_repository_bootstrap.evidence.digest == "961cfe6ddb79939eff7f36209d632e060a3a0766b42fe67121f7aa35f1a27532" and
  .private_repository_bootstrap.evidence.observed_at == "2026-08-13T21:58:45Z" and
  .preliminary_trademark_screening.status == "permitmark-exact-name-no-results-not-clearance" and
  .preliminary_trademark_screening.selected_name == "PermitMark" and
  .preliminary_trademark_screening.former_name == "Proofmark" and
  .preliminary_trademark_screening.legal_clearance == false and
  .preliminary_trademark_screening.public_name_frozen == false and
  .preliminary_trademark_screening.permitmark_tmview_exact == "no-results-observed" and
  .preliminary_trademark_screening.permitmark_uspto_exact == "no-results-observed" and
  .preliminary_trademark_screening.permitmark_wipo_madrid_exact == "no-results-observed" and
  .preliminary_trademark_screening.former_proofmark_uspto_live_exact_serial == "99477001" and
  .preliminary_trademark_screening.former_proofmark_ukipo_registered_exact == "UK00003603405" and
  .preliminary_trademark_screening.former_proofmark_ukipo_registered_similar == "UK00003974740" and
  .preliminary_trademark_screening.report == "docs/trademark-screening.md" and
  .preliminary_trademark_screening.evidence.digest == null and
  .preliminary_trademark_screening.evidence.observed_at == "2026-08-14" and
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
