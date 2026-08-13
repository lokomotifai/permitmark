# Architecture

## Product boundary

PermitMark is one cgo-free Go binary with a state-free CLI edge, a Claude Code
adapter, a per-user local broker, native keychain access, strict local policy,
streaming matched redaction, signed SQLite evidence, local IPC, and an embedded
read-only loopback dashboard. The open-source v1 has no remote service, central
policy, alternate secret backend, other-agent adapter, or commercial package.

The repository materializes the complete technical v1 composition: CLI and
Claude adapter, core/policy engine, native keychain and local identity, platform
state, broker and authenticated IPC, direct execution, signed evidence, bounded
streaming redaction, initialization/recovery, and the read-only loopback
dashboard. Each package has executable milestone and integrated release gates.
The redaction package remains an adapter-neutral in-memory component; it does
not import process, filesystem, network, keychain, evidence, or Claude Code code.

## Dependency direction

Internal imports follow this allowlist:

    cmd/permitmark -> internal/app
    internal/app -> internal/execbroker
    internal/app -> internal/adapter/claudecode
    internal/app -> internal/dashboard
    internal/app -> internal/platform
    internal/adapter/claudecode -> internal/core
    internal/execbroker -> internal/core, policy, secret, redact, evidence, ipc
    internal/dashboard -> internal/core, policy, evidence
    internal/policy -> internal/core
    internal/secret -> internal/core
    internal/redact -> internal/core
    internal/evidence -> internal/core
    internal/ipc -> internal/core
    internal/platform -> internal/core

All omitted internal edges are forbidden. `internal/archtest` reads
`go list -json -deps ./...` and checks direct module imports against the map.
Core, policy, secret, redaction, and evidence remain adapter-neutral. Go package
cycles are also rejected by the compiler.

## Request state machine

An accepted request progresses through contract validation, exact-byte policy
load, policy evaluation, one signed evidence record per secret name, and then
either denial or a single-use ticket. Allow tickets may be claimed once; ask
tickets remain pending until Claude Code runs the approved replacement command.
Secret resolution occurs after claim and before child start. Child stdout and
stderr are scanned separately before emission. A committed decision is never
rewritten to describe a later execution result.

Infrastructure failure before evidence commit records no policy decision.
Failure after an allow/ask commit leaves the signed decision intact, marks the
runtime ticket with safe typed state, and prevents child start unless it had
already begun. Cancellation then terminates the full process group and drains
only safely scanned bytes.

## Data placement

| Data | Location | Sensitivity |
| --- | --- | --- |
| Managed value | Native OS keychain | Secret |
| Ed25519 seed | Native OS keychain | Secret |
| Chain anchor | Native OS keychain | Secret-free integrity metadata |
| Signed evidence | Per-user `evidence.db` | Validated metadata only |
| Execution ticket | Per-user `runtime.db` | Placeholder command and names only |
| Policy | Project or user YAML | Names, globs, and reasons; never values |
| Instructions | Bounded `CLAUDE.md` section | Sorted secret names only |

`internal/secret` wraps one silent native-default store. Production cannot
select a fake, another provider, a file backend, or a command-line fallback.
Tests inject the narrow set/get/delete store directly. All native errors become
secret-free typed classes, and all retrieved buffers are caller-owned and
explicitly zeroed after use.

The keychain service is fixed to `ai.lokomotif.permitmark`. Account names are
`secret/NAME`, `signing/CHAIN_ID`, and `anchor/CHAIN_ID`; no keychain list API is
used. An atomic local catalog contains only sorted names and UTC timestamps.

Evidence and runtime state are physically separate. Tickets never contain a
value, expanded command, child environment, or output. Dashboard reads never
join runtime commands into evidence responses.

## Evidence encoding

Schema v1 emits canonical JSON fields in the order implemented by
`internal/evidence/canonical.go`, hashes those bytes with SHA-256, and signs the
raw hash using Ed25519. SQLite appends under
`BEGIN IMMEDIATE` with a gapless sequence and predecessor link. After commit, a
keychain anchor records chain ID, sequence, and final hash. Verification walks
from genesis, recomputes encoding/hash/signature/linkage/uniqueness, and compares
the database tail to the external anchor.

Generic map marshaling is never hash input. Evidence export adds record hash,
signature, and public key without changing the canonical payload.

The database uses WAL journaling, FULL synchronous commits, a bounded busy
timeout, user-only files, immutable-row triggers, and a versioned migration.
Append validation completes before `BEGIN IMMEDIATE`; request-key uniqueness
makes duplicate delivery idempotent. Verification opens query-only when used
through the read-only constructor and reports bounded classes rather than an
untrusted record. The committed v1 fixtures are verified a second time by
`test/consumer`, which imports no PermitMark package.

## Output boundary

For each value used in one execution, the redactor derives raw, standard-base64
padded/unpadded, and URL-safe-base64 padded/unpadded byte patterns. Identical
patterns are deduplicated without converting them to strings. The constructor
takes ownership of value buffers and zeroes them after building its automaton;
the automaton's derived edge bytes and every per-stream pending buffer are
zeroed at successful close or coordinated failure. Pattern-bearing types have
no exported formatting or debugging surface.

Stdout and stderr use independent scanner states over one immutable pattern
automaton. Each scanner keeps a ring with at most the longest-pattern-minus-one
bytes between calls, plus a fixed 32 KiB safe-output buffer. A transient final
lookahead byte proves the oldest starting position before it is emitted. At one
starting offset the longest complete pattern wins; an equal-length tie chooses
the lexicographically smallest validated secret name. Scanning then resumes
after that leftmost replacement, so overlapping starts inside a replaced range
do not produce another token. Repetition and adjacency do. EOF alone proves and
emits an unmatched partial prefix. Invalid UTF-8 child output remains byte exact.

The replacement is exactly `[PERMITMARK_REDACTED:NAME]`. A short destination
write, destination error, non-EOF source error, or explicit abort poisons both
streams, invokes the execution cancellation callback at most once, zeroes owned
state after in-flight scanning stops, and never emits an unscanned remainder.
The original destinations remain caller-owned and are not closed. Normal EOF
flushes both streams exactly. There is no passthrough, disk spill, whole-output
buffer, stream concatenation, drop, or retry through an unreliable writer.

The opt-in high-entropy scanner runs after matched redaction and is unreachable
from the default options. It considers maximal runs of 32 through 512 ASCII
characters from alphanumeric plus `_./+=-`, requires at least three of uppercase,
lowercase, digit, and punctuation, and requires Shannon entropy of at least 4.0
bits per character. A qualifying run becomes
`[PERMITMARK_REDACTED:HIGH_ENTROPY]`; longer or nonqualifying runs remain exact.
Arbitrary transformations, hexadecimal, percent encoding, compression,
encryption, split-across-stream values, generic DLP, and other encoding discovery
are outside default raw/base64 matched coverage.

## Local communication and network boundary

The broker uses a user-owned Unix-domain socket or a current-user Windows named
pipe. It does not expose a TCP control API. The only TCP listener is the
read-only dashboard on IPv4 `127.0.0.1`, with exact Host/Origin validation,
GET/HEAD-only routing, restrictive browser headers, and embedded local assets.
PermitMark has no non-loopback dial path, DNS lookup, analytics, crash reporter,
updater, or remote secret client. Architecture tests permit `net` and `net/http`
only for this server package and mechanically reject network-client primitives
there.
