# Claude Code 2.1.228 observations

Binary SHA-256: `43484b1352cef03a08346f36ef0437755b1aad646ab9313ce187857b794b7247`.
All live calls used a disposable project, isolated settings, Bash only, Haiku,
and a USD 0.10 per-call cap under Checkpoint A.

| Scenario | Observed contract |
|---|---|
| direct exec | Populated `args` arrived literally, including shell metacharacters; no shell marker file appeared. |
| allow | `updatedInput` replaced the command; PostToolUse received the replacement. |
| ask | Print mode rejected without a later hook; interactive approval was visible only through execution and PostToolUse. |
| deny | PreToolUse only; no PostToolUse. |
| successful stderr | Bash combined stderr into `tool_response.stdout`; `stderr` was empty. |
| successful both | Bash combined stdout then stderr into `tool_response.stdout`; `stderr` was empty. |
| child exit 17 | PostToolUseFailure carried `error` with the exit code and combined output; no `tool_response`. |
| tool timeout | PostToolUseFailure carried exit 143 and timeout text in `error`; no `tool_response`. |
| 50 MiB stdout | PostToolUse received a 29,999-character preview plus `persistedOutputPath` and `persistedOutputSize:52428800`; the persisted file was exactly 52,428,800 bytes. |
| parallel Bash | Two one-second PreToolUse intervals overlapped by about 395 ms and each retained its own `tool_use_id`; both produced PostToolUse. |
| malformed/exit 23/hook timeout | All failed open: the original Bash command executed and PostToolUse ran. |
| exact hook exit 2 | Blocked the original command, produced an error tool result, and did not run PostToolUse. |
| sentinel | Post replacement hid it from the model result, but a value in Pre `updatedInput` remained in the local transcript. |

The 50 MiB persisted output had mode `0644` inside Claude's local project data.
That path exists before PostToolUse can replace model-visible output, reinforcing
the requirement that PermitMark's governed executor emit only already-redacted
bytes.

Settings observations used a single synthetic environment value. The results
were command-line, local project, and shared project in descending precedence.
`/status` identified command-line arguments; `/hooks` did not enumerate active
hooks loaded with `--settings`. Real user and organization-managed settings were
not changed, and the isolated init record listed no plugins.
