# Claude Code hook contract

## Observation status

No authenticated live Claude Code probe has been authorized or run in this
repository. The compatibility floor `2.1.223`, documented event fields, exec-form
handler behavior, settings precedence, native `ask` transport, failure shape,
and concurrency semantics are planning hypotheses until WP-01 records a
synthetic live observation and an independent verifier repeats it.

Proofmark therefore makes no current Claude Code compatibility claim. Production
hook adapter packages must not be implemented against assumed JSON while the
live-probe checkpoint is pending.

The repository does contain a non-production synthetic observer at
`test/integration/hookprobe` and a preparation-only launcher at
`scripts/live-hook-probe.sh`. `make test-hook-probe-offline` proves that the
observer captures stdin and literal argv in mode-0600 files, emits selectable
allow/ask/deny and post-replacement probe responses, preserves optional Bash
input fields, uses exec-form settings, and makes no Claude or network call. The
launcher deliberately refuses any action other than offline `prepare` until
Checkpoint A is recorded.

## Security constraint that does not depend on field spelling

A PreToolUse response must never carry a managed value. An approved request is
replaced with a secret-free command of the form
`proofmark __exec --ticket <opaque-id>`. The Proofmark executor, not Claude Code,
captures and redacts the governed child's stdout and stderr. PostToolUse is a
defense-in-depth rescan of already-safe output, because upstream systems may
observe raw Bash output before a post hook can replace model-visible data.

Unknown event names, missing required fields, duplicate JSON keys, multiple JSON
documents, unexpected types, an unsupported tool, or an unobserved output shape
must block. The adapter never guesses a replacement field or returns an original
response after a schema mismatch.

## Planned registration

The observed contract must support direct executable invocation for three Bash
events:

- PreToolUse: `proofmark hook pre-tool-use`
- PostToolUse: `proofmark hook post-tool-use`
- PostToolUseFailure: `proofmark hook post-tool-use-failure`

Each registration uses command plus argument-array exec form, never a shell
script. Init must merge handlers without overwriting unrelated settings and must
record actual precedence through Claude Code `/status` and `/hooks` observations.

## WP-01 evidence requirements

The live record will include the exact Claude Code version and binary digest,
settings sources, sanitized stdin/stdout fixtures, literal argument observations,
allow/ask/deny transport, successful and failed Bash response shapes, parallel
delivery behavior, timeout/nonzero behavior, transcript scan, normalization
rules, commands, UTC timestamps, and an independent verdict. Only volatile IDs,
paths, durations, and timestamps may be normalized.

Current upstream documentation links and the original planning findings remain
in [PLAN.md](../PLAN.md). Rechecking those sources is a network-authorized WP-01
operation, not part of hermetic WP-00.
