# Proofmark to PermitMark name migration

The product owner selected **PermitMark** on 2026-08-14 after rejecting the
former Proofmark working name and several alternatives during preliminary
screening.

This is an intentionally breaking pre-release identity change:

- Go module: `github.com/lokomotifai/permitmark`
- command and binary: `permitmark`
- project policy directory: `.permitmark`
- native Keychain service: `ai.lokomotif.permitmark`
- macOS/Windows application-state directory: `PermitMark`
- Linux state/config directory: `permitmark`
- environment namespace: `PERMITMARK_*`
- IPC protocol and endpoint names: `permitmark`
- redaction marker: `[PERMITMARK_REDACTED:NAME]`

The `{{pm:NAME}}` placeholder remains unchanged because it is already a natural
abbreviation of PermitMark and avoids needless policy churn.

There is no automatic migration from former Proofmark project files, state,
Keychain entries, evidence chains, broker endpoints, or hooks. `permitmark init`
fails closed when it finds a legacy `proofmark` hook or `PROOFMARK` block rather
than silently installing a second handler. The project is unpublished and
scoped cleanup checks found no retained production state during the last
independent run. Any private development installation must remove its old
hooks/state explicitly and run `permitmark init` again with synthetic data.

All pre-rename signed binaries, hashes, manifests, and independent verdicts are
immutable historical Proofmark observations. A binary change caused by this
rename requires a fresh signed candidate and repetition of every invalidated
security and release gate before PermitMark can inherit a release claim.
