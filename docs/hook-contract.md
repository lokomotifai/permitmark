# Claude Code hook contract

## Observation status

Checkpoint A was approved on 2026-08-12 for a disposable project and synthetic
prompts/tool calls only. Preflight upgraded the installed Homebrew cask build
`2.1.221` to the official native Claude Code `2.1.228` build, SHA-256
`43484b1352cef03a08346f36ef0437755b1aad646ab9313ce187857b794b7247`.
The maker completed all bounded live synthetic observations and committed
normalized fixtures. An independent verifier repeated the offline and 15-case
live gates in a detached clean worktree and separately approved native `ask`
once in a fresh TTY session. The verdict is PASS at commit `b302226`, SHA-256
`bc8bb58bd53dfd45f0e197e001d2a99f5cd105b9c7d23494332e8cb308424753`.

The former Proofmark adapter's initial compatibility observation is exact Claude Code `2.1.228` with
binary SHA-256 `43484b1352cef03a08346f36ef0437755b1aad646ab9313ce187857b794b7247`.
No earlier or later build is implied. The governed WP-07 adapter uses the
version-pinned codec and freezes its observed wire input.

A later bounded exact-candidate walkthrough observed the same production hook
path on authenticated Claude Code `2.1.231`, binary SHA-256
`ba790279cab6ef77b713864d4bf5f764fcea87d3a3eb7591a41f741e45212b5c`,
on 2026-08-13T19:59:25Z. The installed binary changed from `2.1.228` while the
gate was being prepared; the old pin failed closed, the network-disabled hook
contract gate was repeated, and only the newly pinned build was used. The exact
Developer ID Proofmark candidate then completed live allow, one UI-approved
ask, deny-without-child, sequence-3 verification, dashboard, five-form scan,
and cleanup. Manifest SHA-256 is
`d69cba9be9d0bd8d72ec23757b39bb0a4acae8cb551eb5a78c772ef8d851161e`.
This supplementary maker observation does not rewrite D-059 or claim general
forward compatibility. The PermitMark rename changes the command and hook
outputs, so the observation was not transferable. The explicitly approved
PermitMark rerun passed on 2026-08-14 against exact signed candidate SHA-256
`ab5ff78d4e0cb323732773ec2ce1c5ad739ef422dc12e606476a6f0bbe7d8dfc`
with the same pinned Claude Code binary. Its private manifest SHA-256 is
`bb189ee7f108f72fede80f94d01626af389afd5f638b5ba53e14443eb6bb4765`.
It observed allow, one UI-approved ask, deny-without-child, sequence 3 with
anchor match, IPv4 loopback, five-form zero leakage, and owned cleanup. This is
exact-candidate maker compatibility evidence only; later Claude drift must be
reviewed and repinned.

The repository contains a non-production synthetic observer at
`test/integration/hookprobe` and a preparation-only launcher at
`scripts/live-hook-probe.sh`. `make test-hook-probe-offline` proves that the
observer captures stdin and literal argv in mode-0600 files, emits selectable
allow/ask/deny and post-replacement probe responses, preserves optional Bash
input fields, uses exec-form settings, and makes no Claude or network call. The
launcher refuses live execution without the exact recorded Checkpoint A token.

The WP-07 production codec and hidden CLI now accept only these frozen shapes.
PreToolUse preserves observed optional Bash fields while replacing only the
command with a canonical UUIDv7 ticket invocation. The executor resolves values
inside the PermitMark process and emits already-redacted stdout/stderr; the
PostToolUse handler correlates session, tool-use ID, and ticket, then performs a
names-only defense-in-depth rescan. PostToolUseFailure emits no invented rewrite
field and accepts the observed failure only when a rescan proves its text was
already safe.

The WP-07 maker and independent live gates pass on native macOS with the exact
pinned Claude binary. One allow, one default deny, and one interactively
approved ask traverse the production hook, broker, Keychain, evidence,
executor, and post-hook path. The governed executions expose only the named
redaction token; the deny never starts a child; signed verification reaches
sequence 3; and the independent in-memory scan found zero raw or four
contracted Base64 representations across 111 retained PermitMark/Claude files
and 158,748,225 bytes. Both gates delete the explicitly named synthetic
Keychain items and the state root that was confirmed absent before setup.
Independent PASS at commit `445b9cb` has verdict SHA-256
`f61e10b6393aa1af73ece2624573cb30bdfb04d66ec85302babb55c3fc907207`.

## Maker observations on 2.1.228

- Exec-form `command` plus `args` passed shell metacharacters literally; no shell
  marker file was created.
- PreToolUse `allow` replaced Bash input. PostToolUse received the replaced input
  and structured Bash response, and `updatedToolOutput` replaced what the model
  saw.
- PreToolUse `deny` produced no PostToolUse. Print-mode `ask` was rejected with
  no later hook event; interactive approval displayed Claude's native permission
  dialog and was inferable only from execution plus PostToolUse.
- A synthetic sentinel returned in PreToolUse `updatedInput` was retained in the
  local Claude transcript even though PostToolUse replaced the model-visible
  output. Post replacement is therefore too late to protect transcript storage.
- Malformed hook JSON, hook exit `23`, and a 10-second hook timeout all failed
  open: Claude executed the original Bash command and then ran PostToolUse.
  Exact exit `2` instead blocked the command and produced no PostToolUse, matching
  the native `/hooks` help. D-058 permits only structured `deny` or exact exit 2;
  the handler must complete before Claude's timeout.
- Successful Bash stderr was merged into `tool_response.stdout`; the observed
  `stderr` field stayed empty. A nonzero child and a Bash timeout instead emitted
  PostToolUseFailure with `error`, `duration_ms`, and `is_interrupt`, but no
  `tool_response`. The empty `{}` observer response did not rewrite that failure.
- A 50 MiB stdout was persisted before PostToolUse. The hook received a 29,999
  character preview plus `persistedOutputPath` and `persistedOutputSize`; the
  persisted file was exactly 52,428,800 bytes and mode 0644 inside Claude's local
  project-data tree. Two delayed PreToolUse intervals overlapped and retained
  distinct `tool_use_id` values.
- One synthetic scalar proved command-line settings over local project and local
  project over shared project. `/status` showed version 2.1.228 and `Command line
  arguments`. `/hooks` displayed zero configured hooks even though command-line
  exec-form hooks were active in live print sessions, so that UI does not expose
  this settings source. Real user and managed settings were not modified; the
  isolated session had no plugin source.

These observations use only unmistakably synthetic strings. Raw maker evidence
is permission-restricted and ignored under `artifacts/gates/WP-01/maker/`; only
sanitized normalized fixtures will enter `contracts/claude-code/2.1.228/`.

Raw stream/debug/transcript captures also show Claude's upstream analytics flag
as enabled. PermitMark did not enable a local OpenTelemetry exporter, so no OTel
artifact is claimed. The raw UI transcript contains local account metadata and
is deliberately ignored; normalized committed fixtures contain none.
PermitMark cannot disable, inspect, or make claims about Claude Code telemetry;
its guarantee is that the governed executor redacts before Claude receives raw
Bash output.

## Supported input and output

The initial compatibility claim is exact Claude Code `2.1.228` (D-059). Hook
stdin has common nonempty `session_id`, `transcript_path`, `cwd`, `prompt_id`,
`permission_mode`, `hook_event_name`, `tool_name`, `tool_input`, and
`tool_use_id`; `effort.level` is optional. Bash input requires `command` and may
include `description`, `timeout`, and `run_in_background`.

PostToolUse adds `duration_ms` and a structured `tool_response` with `stdout`,
`stderr`, `interrupted`, `isImage`, and `noOutputExpected`. Large output may add
the paired persisted path and size. PostToolUseFailure instead adds
`duration_ms`, `error`, and `is_interrupt` and has no `tool_response`.

PreToolUse emits `hookSpecificOutput` with event name, `allow`/`ask`/`deny`, a
bounded reason, and secret-free `updatedInput` for allow/ask. PostToolUse emits a
structured Bash `updatedToolOutput`. PostToolUseFailure has no observed rewrite
field and PermitMark does not invent one.

The offline codec accepts at most one 1 MiB JSON object and rejects unknown or
unsupported events/tools, missing required fields, duplicate keys, extra JSON
documents, unexpected fields, and type mismatches. The observed 50 MiB command
still produced hook JSON below that cap because Claude supplied a bounded preview.

## Security constraint that does not depend on field spelling

A PreToolUse response must never carry a managed value. An approved request is
replaced with a secret-free command of the form
`permitmark __exec --ticket <opaque-id>`. The PermitMark executor, not Claude Code,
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

- PreToolUse: `permitmark hook pre-tool-use`
- PostToolUse: `permitmark hook post-tool-use`
- PostToolUseFailure: `permitmark hook post-tool-use-failure`

Each registration uses command plus argument-array exec form, never a shell
script. Init must merge handlers without overwriting unrelated settings and must
record actual precedence through Claude Code `/status` and `/hooks` observations.

## WP-01 evidence

The live record includes the exact Claude Code version and binary digest,
settings sources, sanitized stdin/stdout fixtures, literal argument observations,
allow/ask/deny transport, successful and failed Bash response shapes, parallel
delivery behavior, timeout/nonzero behavior, transcript scan, normalization
rules, commands, UTC timestamps, and an independent verdict. Only volatile IDs,
paths, durations, and timestamps were normalized.

Rechecking current upstream documentation is a separately authorized WP-01
network operation, not part of hermetic WP-00. The checked-in contract and
sanitized observations are the distributable source of truth.
