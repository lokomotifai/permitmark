# Local operations and recovery

This document describes the v1 state contract. The native keychain, local
identity, platform state, evidence database, public CLI, and broker recovery are
implemented and gated locally. The read-only loopback dashboard is integrated.
Local snapshot release artifacts are reproducible and publish-disabled. An
exact pre-rename Proofmark Developer ID macOS arm64 candidate passed historical
independent WP-13 technical conformance and clean-user installation. The current
PermitMark timestamped Developer ID candidate was accepted by Apple's
notarization service and independently passed notarized-WP11, revised synthetic
WP-12, and package-specific WP-13 release conformance and clean-user
installation at exact packaging commit
`593c39a0e00332d042342b6fb6aea628c9bc38c5`. Those bytes are published as the
`v0.1.0-preview.0` macOS arm64 technical preview; that is a distribution
decision, not a public support claim. The other four targets remain unsupported
unsigned cross-built previews outside that scope, are not distributed, and stay
so until their platform and signing observations listed below are complete.

## Persistent locations

PermitMark state is per user and never belongs in a project repository:

| Platform | State root |
| --- | --- |
| macOS | `~/Library/Application Support/PermitMark` |
| Linux | `$XDG_STATE_HOME/permitmark`, otherwise `~/.local/state/permitmark` |
| Windows | `%LOCALAPPDATA%\PermitMark` |

Project files are limited to `.permitmark/policy.yaml`, merged Claude Code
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

The broker protocol is schema version 1 canonical JSON inside a four-byte
big-endian length prefix, with a 1 MiB frame limit. On Unix it uses
`run/broker.sock`; the runtime directory is mode `0700`, the socket is mode
`0600`, and both clients and the server verify peer UID. A stale socket is
removed only after its type, ownership, mode, and failed-connect state are
verified; symlinks and non-sockets are refused. Windows uses a per-user hashed
named-pipe name, rejects remote clients, restricts its ACL to the current user
and SYSTEM, and verifies the process token on both ends.
The Windows path is cross-compiled but remains preview-only because no native
Windows host has observed its ACL and peer identity.

Unclaimed allow/ask tickets expire after five minutes. Claim is one atomic
runtime transaction binding the ticket to an owner PID and process-start nonce.
A claim re-reads the exact stored policy path, requires its digest to match,
and verifies the evidence chain and keychain anchor before it consumes the
ticket. Runtime schema version 3 binds the exact evaluated working directory and
stores the placeholder-bearing original argument vector for direct `run --`;
v1 and v2 local development databases are migrated forward before another
ticket can be issued. A newer or unknown schema is refused, never downgraded.
A broker restart retains issued tickets, converts a claimed ticket to a
non-claimable orphan, and never changes evidence. Cleanup may remove terminal
ticket detail after 24 hours, but retains secret-free task results and
per-secret request keys so duplicate delivery can never create another ticket.

The executor resolves all requested values before child start and drains stdout
and stderr through independent matched redactors. Claude Bash tickets use
per-execution environment slots inside the validated Bash form. Public
`run --` substitutes inside the original argument vector and starts that vector
directly; it never executes the deterministic policy-rendering string. The
executor polls broker health while the process is alive and kills the child
process group on loss or cancellation. Linux additionally sets a parent-death
signal. Windows uses a kill-on-close Job Object, which remains
cross-compile-only until a native Windows gate is available and authorized.

## Backup

Stop governed activity cleanly before backing up. Treat the evidence database,
WAL, SHM, chain identity, public key, and keychain anchor as one integrity unit.
A database copy without its corresponding keychain entries is not a usable
recovery. Never edit evidence rows, rewrite a predecessor, delete a bad tail, or
generate a replacement signing seed for an existing chain.

Native keychain backup and migration behavior is platform-owned. PermitMark does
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

Start with `permitmark verify`. If verification succeeds but the broker is gone,
the next `permitmark run` or Claude hook starts one broker under the per-user
startup lock. Re-running `permitmark init` revalidates state, refreshes only the
bounded PermitMark project sections, and reconnects to the broker. It does not
replace an existing identity or reset evidence.

If `verify` reports an anchor mismatch, schema error, corruption, or a missing
identity, stop governed work and preserve the binary digest plus the complete
integrity unit described under Backup. Do not delete a tail, regenerate a seed,
copy only `evidence.db`, or manually edit SQLite. A valid lagging anchor is
advanced only by writable startup recovery after the signed extension and
prefix anchor both verify.

Recovery never deletes evidence, silently downgrades schema, falls back to a
file-backed value, or runs the original placeholder command.

## Local dashboard

Run `permitmark dashboard` after initialization. It prints the exact local URL
and `ready: true` or `ready: false`; it does not keep the invoking terminal
attached. The broker owns the listener and stops it during graceful broker
shutdown. The default is `127.0.0.1:3219`; `--port` accepts one decimal port
from 1 through 65535, and `--open` is the only action that launches a browser.

Only these routes exist: `/healthz`, `/readyz`, `/api/v1/status`,
`/api/v1/policy`, `/api/v1/decisions?limit=N`, `/api/v1/integrity`, and the
three embedded UI asset routes. `N` defaults to 20 and is limited to 100. All
routes permit only GET and HEAD. The listener accepts exact
`127.0.0.1:<port>` or `localhost:<port>` Host values and rejects a nonempty
foreign Origin. API and asset responses use `Cache-Control: no-store` plus a
restrictive Content Security Policy and framing, MIME-sniffing, referrer, and
permissions headers.

`/healthz` is process liveness and does not imply safe execution. `/readyz`
returns HTTP 503 when a typed dependency is blocked. A locked keychain,
malformed/corrupt evidence database, invalid policy, or read-only evidence
verification failure therefore remains fail-closed and is reported with a
bounded code, never the backend error. A previously verified policy summary may
remain visible while a malformed replacement is blocked; it is display-only
and is never used for enforcement.

The dashboard opens evidence with SQLite read-only/query-only settings and
verifies the signed chain and keychain anchor before displaying recent rows.
It never reads ticket commands, child output, environments, transcripts,
managed values, policy reasons, or signing seeds. If a selected port or project
differs from the running dashboard, stop/restart the broker before starting the
new selection; PermitMark does not silently move the listener.

## Evidence verification failures

Evidence verification is read-only. It reports the first failing sequence and
a bounded class such as `hash`, `signature`, `chain`, `public_key`,
`anchor_mismatch`, `anchor_ahead`, or `corrupt`; it never prints a complete
untrusted row. A lagging anchor is not repaired by verification. Writable
startup recovery advances it only when the anchor identifies an exact prefix
and every signed extension record verifies. An absent anchor for a nonempty
database, an anchor ahead of the database, or a different branch requires
operator investigation and blocks governed execution.

The schema-version-1 compatibility fixtures and independent consumer live in
`contracts/evidence/v1` and `test/consumer`. Their stable two-record chain head
is `15276897294b9d080f4e46b426c29251f210dbb2d22bf918abff160dcd27ab0b`.

## Platform prerequisites

macOS requires native Keychain access and an update-stable signed binary
identity. Linux requires a functioning Secret Service implementation and
unlocked user collection. Windows requires Credential Manager; Claude governance
in v1 additionally requires Git Bash. Missing, locked, headless, or incompatible
prerequisites fail closed and are not replaced with another backend.

PermitMark uses only the dependency's silent native-default constructor. It does
not enable its optional command-line route, install another provider, or retry
through files, environment, clipboard, prompts, argv, or a remote service.
Native backend errors are reduced to `not_found`, `locked`, `unavailable`,
`permission`, or `corrupt`; raw platform payloads are discarded.

macOS Keychain items are associated with the creating binary's code identity.
The native gate proves an in-process set/get/delete round trip for the exact
unsigned local test binary and records its signing observation. Rebuilding an
unsigned or ad-hoc binary can change its identity, so revised WP-12 synthetic
qualification and release binaries require one stable Apple Team ID. PermitMark
deliberately does not use the native dependency's alternate command-line
behavior to work around this.

Linux needs a user session bus, a Secret Service provider, a default collection,
and noninteractive access to an unlocked collection. Missing D-Bus/provider or
default collection maps to unavailable; a required unlock prompt maps to locked.
Headless installations without these facilities are unsupported.

Windows uses Credential Manager and its platform size-handling implementation.
State directories/files are created with protected ACLs containing exactly the
current user SID and SYSTEM. Pipe ownership verification is applied when the
WP-05 named-pipe transport is created; WP-03 supplies the ACL primitives, not a
pipe transport.

## Catalog and identity recovery

Managed values use account `secret/NAME`. The name-only catalog is a strict,
versioned JSON file sorted by canonical name with a UTC last-set timestamp. A
native set happens before the atomic catalog replacement. If replacement fails,
the returned recoverable error names the canonical account, and explicit
reconciliation queries only that account and adds only its name. There is no
broad native enumeration.

Signing seeds are 32-byte Ed25519 seeds under `signing/CHAIN_ID`. The API can
derive the public key and sign a raw 32-byte hash but has no private-seed read or
export method. Anchors under `anchor/CHAIN_ID` contain strict JSON with schema,
chain ID, sequence, and hash only. Identity creation deletes a newly written
seed if the genesis anchor cannot be written.

## Diagnostics

Default operation emits only bounded user-facing errors. Opt-in diagnostics may
record version, opaque request ID, rule ID, secret name, decision, evidence
sequence, typed error code, and duration. They never record commands, hook JSON,
policy reason text, environment maps, child output, values, signing seeds,
transcript paths, dashboard bodies, or raw keychain errors.

Run `permitmark verify` before and after an observed incident. Preserve the
relevant binary digest and secret-free state files locally. Do not upload
artifacts, contact a third party, or publish a finding without the applicable
authorization checkpoint.
