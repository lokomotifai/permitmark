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
  .technical_candidate.status == "independent-wp13-pass-private-technical-candidate" and
  .technical_candidate.product_name_at_observation == "PermitMark" and
  .technical_candidate.former_product_name == "Proofmark" and
  .technical_candidate.gate_source_commit == "6210186e73794e306d990b7b66fffdf728e40410" and
  .technical_candidate.candidate_source_commit == "6210186e73794e306d990b7b66fffdf728e40410" and
  .technical_candidate.candidate_sha256 == "ab5ff78d4e0cb323732773ec2ce1c5ad739ef422dc12e606476a6f0bbe7d8dfc" and
  .technical_candidate.wp10_manifest_sha256 == "318f59c2d882fc8648a90f096c3a971010f79d1f14b7303146f22494f4b7d810" and
  .technical_candidate.signature_observation_sha256 == "4a9f5f982df1569ac0e08b90126e39de525c6fad56ccbbb1baa9ef27daa1ce14" and
  .technical_candidate.native_exact_candidate_install_sha256 == "795dcc02e3be41ae889c9ece898d927797ba8abf895fac5c90dc0fc19c576530" and
  .technical_candidate.independent_verdict_sha256 == "f9fd788e6945e714a3050db223b5694ae68372de6ca114b14a4234469bf464b2" and
  .technical_candidate.wp12_manifest_sha256 == "cbc1d1bdbeeee409114bc1c51810ab641b4ca9a459b0bfebe773e79bb2f19638" and
  .technical_candidate.wp13_signed_release_manifest_sha256 == "5f6058dedcd968a33a667f10ccf664178630225af1b6899da8695708184b2b63" and
  .technical_candidate.wp13_independent_verdict_sha256 == "de51d798a0455c0cdc4cc8f831f28dfd01d5752ec58b845c6ccb11fc0fdd36e7" and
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
  (.checkpoints[] | select(.id == "exact_candidate_live_claude_walkthrough") |
    .status == "observed" and
    .evidence.digest == "bb189ee7f108f72fede80f94d01626af389afd5f638b5ba53e14443eb6bb4765" and
    .evidence.observed_at == "2026-08-14T08:01:16Z") and
  (.checkpoints[] | select(.id == "permitmark_requalification") |
    .status == "observed" and
    .evidence.digest == "de51d798a0455c0cdc4cc8f831f28dfd01d5752ec58b845c6ccb11fc0fdd36e7" and
    .evidence.observed_at == "2026-08-14T09:34:22Z") and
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
