# Local operations and recovery

This document describes the intended v1 state contract. The WP-00 executable is
state-free and implements no initialization, keychain, broker, database, or
dashboard operation.

## Persistent locations

Proofmark state is per user and never belongs in a project repository:

| Platform | State root |
| --- | --- |
| macOS | `~/Library/Application Support/Proofmark` |
| Linux | `$XDG_STATE_HOME/proofmark`, otherwise `~/.local/state/proofmark` |
| Windows | `%LOCALAPPDATA%\Proofmark` |

Project files are limited to `.proofmark/policy.yaml`, merged Claude Code
settings at the user-selected scope, and a bounded name-only section in
`CLAUDE.md`. Secret values and private signing material live only in the native
OS keychain.

Unix state and configuration directories use mode `0700`; files use `0600`.
Windows state files and the named pipe are restricted to the current user SID
and SYSTEM. Broader or ambiguous permissions make readiness false.

## State components

- `evidence.db` contains immutable signed metadata and chain metadata.
- Its WAL and SHM files are part of the same integrity unit while present.
- `runtime.db` contains expiring secret-free tickets and broker metadata.
- The native keychain contains managed values, the signing seed, and a
  secret-free chain-head anchor.
- The local catalog contains secret names and last-set timestamps only.

No state file contains an expanded command, child environment, tool output,
managed value, or signing seed.

## Backup

Stop governed activity cleanly before backing up. Treat the evidence database,
WAL, SHM, chain identity, public key, and keychain anchor as one integrity unit.
A database copy without its corresponding keychain entries is not a usable
recovery. Never edit evidence rows, rewrite a predecessor, delete a bad tail, or
generate a replacement signing seed for an existing chain.

Native keychain backup and migration behavior is platform-owned. Proofmark does
not export values or private keys. A machine migration that cannot preserve the
signing identity and keychain entries starts a distinct chain after explicit
operator action; v1 has no signing-key rotation.

## Deterministic recovery

- A database tail equal to the keychain anchor is clean.
- A valid signed database extension after a crash may advance a lagging anchor
  exactly once after the entire extension verifies.
- An anchor ahead of the database, a different branch, signature failure,
  sequence gap, schema mismatch, or broader file permission blocks governed
  execution.
- An issued unclaimed ticket may survive a broker restart. A claimed orphan is
  never made claimable again.
- A malformed current policy blocks that request. A last-valid snapshot may be
  displayed by the dashboard but is never used to enforce the malformed file.

Recovery never deletes evidence, silently downgrades schema, falls back to a
file-backed value, or runs the original placeholder command.

## Platform prerequisites

macOS requires native Keychain access and an update-stable signed binary
identity. Linux requires a functioning Secret Service implementation and
unlocked user collection. Windows requires Credential Manager; Claude governance
in v1 additionally requires Git Bash. Missing, locked, headless, or incompatible
prerequisites fail closed and are not replaced with another backend.

## Diagnostics

Default operation emits only bounded user-facing errors. Opt-in diagnostics may
record version, opaque request ID, rule ID, secret name, decision, evidence
sequence, typed error code, and duration. They never record commands, hook JSON,
policy reason text, environment maps, child output, values, signing seeds,
transcript paths, dashboard bodies, or raw keychain errors.

Run `proofmark verify` before and after an observed incident once that command is
implemented. Preserve the relevant binary digest and secret-free state files
locally. Do not upload artifacts, contact a third party, or publish a finding
without the applicable authorization checkpoint.
