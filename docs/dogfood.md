# Private dogfood protocol

## Pre-approval rehearsal

Before stable signing approval, `make gate-wp12-rehearsal` exercised the
offline hook contract, synthetic allow/ask/deny decisions, broker restart
recovery, simulated Keychain lock/retry behavior, and the native macOS
Keychain/IPC/verify/cleanup path. It builds one unpublished ad-hoc candidate,
checks that its digest remains unchanged during the run, and scans generated
artifacts for synthetic managed-value representations.

The rehearsal refuses a dirty tree, a remote, non-Darwin/arm64 execution, or a
candidate with an Apple Team ID. It never uses a real project, real managed
value, or live Claude session. Its manifest always records
`qualifying_hours=0` and is not WP-12 dogfood evidence. Once the stable signing
identity is approved, repeat signed WP-10 and independent WP-11 and follow the
private protocol below from a new UTC start time. The exact local signed WP-10
gate and signed independent WP-11 have now passed. No qualifying clock has
started because the human has not yet selected the real project, policy and
existing Keychain entry names, or explicit UTC start time.

## Qualifying private protocol

WP-12 starts only after a stable Apple signing identity is explicitly approved,
the signed candidate repeats WP-10 and independent WP-11, and the human selects
the real Lokomotif project, policy names, existing native-keychain entries, and
UTC start time. An ad-hoc or newly re-signed prior candidate cannot start the
clock because signing changes the binary digest and Keychain code identity.

Keep the private ledger outside the repository in a mode-0700 directory with
mode-0600 files. It contains aggregates only: exact signed commit/binary/Team ID
and embedded leaf-certificate digests, interval timestamps, one entry per
workday, allow/ask/deny counts, restart/recovery/contract-check counts, reset
flags, and final chain summary. Never include a project, task, command, output,
prompt, policy path, secret name, or value.

The strict v1 shape below is illustrative and deliberately non-qualifying;
replace it only with observed aggregate facts in the private file:

```json
{
  "schema_version": 1,
  "kind": "proofmark-sanitized-dogfood-ledger-v1",
  "candidate": {
    "commit": "40-lowercase-hex-characters",
    "binary_sha256": "64-lowercase-hex-characters",
    "team_id": "ABCDE12345",
    "identity_sha256": "64-lowercase-hex-characters"
  },
  "interval": {
    "started_utc": "YYYY-MM-DDThh:mm:ssZ",
    "ended_utc": "YYYY-MM-DDThh:mm:ssZ",
    "status": "completed"
  },
  "days": [{
    "date": "YYYY-MM-DD",
    "binary_sha256": "64-lowercase-hex-characters",
    "start_verify": true,
    "end_verify": true,
    "decisions": {"allow": 0, "ask": 0, "deny": 0},
    "broker_restarts": 0,
    "keychain_lock_recoveries": 0,
    "hook_contract_checks": 0,
    "reset_trigger": false,
    "incident_count": 0
  }],
  "final": {
    "verify_pass": true,
    "anchor_match": true,
    "final_sequence": 0,
    "chain_head": "64-lowercase-hex-characters",
    "proofmark_artifact_scan_zero": true,
    "secret_scan_log_sha256": "64-lowercase-hex-characters",
    "wp11_candidate_verdict_pass": true
  }
}
```

At each workday start and end, record successful `proofmark --version` and
`proofmark verify --json` observations. Record reset-trigger incidents as a
boolean plus an aggregate incident count in the private operational notes; the
sanitized ledger has no narrative. A qualifying interval must remain unchanged
for at least 336 hours, span ten distinct active workdays and fifty evidence
decisions, include allow/ask/deny, one broker restart, one Keychain-lock
recovery, and one current hook-contract check.

The UTC interval starts no earlier than the exact signed candidate's independent
WP-11 verdict and ends no earlier than the final governed decision. The gate
rejects future end times, duplicate workdays, unrecorded in-window decisions,
and any evidence record after the declared end.

For the final scan, build the test-only scanner from the same reviewed source.
It reads catalog names and managed values through the native backend, derives
raw plus standard/Base64URL padded/unpadded forms only in memory, scans only the
explicit Proofmark state/private-ledger roots, and zeroes owned buffers:

    scripts/scan-dogfood-artifacts.sh \
      '/absolute/private-dogfood-ledger-root/final-secret-scan.log' \
      '/absolute/Proofmark/catalog.json' \
      '/absolute/Proofmark/state-root' \
      '/absolute/private-dogfood-ledger-root'

Then run `make gate-wp12-dogfood` with `DOGFOOD_LEDGER`,
`DOGFOOD_CANDIDATE_BINARY`, `DOGFOOD_SECRET_SCAN_LOG`, and
`DOGFOOD_WP11_VERDICT`. The ledger, scan log, and verdict must be mode-0600 in
mode-0700 directories; the candidate must be owner-executable and not
group/world-writable. An independent verifier must repeat the
chain/count/digest and secret non-persistence checks before WP-12 may be marked
complete. The gate re-verifies the candidate's Apple signature,
extracts and hashes its embedded leaf certificate, runs a fresh `verify
--json`, and compares daily decision totals with a read-only sanitized export
of the verified production evidence chain; ledger booleans alone cannot
satisfy it.
