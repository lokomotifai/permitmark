# Proofmark

Proofmark is a local governance runtime for approved secret use by Claude Code.
Its v1 design keeps a named value in the operating-system keychain, substitutes
it only inside a governed child process, redacts matched return data, and writes
a signed locally verifiable evidence link for each policy decision.

Proofmark has an independently verified local technical candidate, but there is
no public release, published repository, package, notarized binary,
compatibility claim, or supported installation yet. The exact Developer ID
macOS arm64 candidate passed the local WP-13 release-conformance and clean-user
installation gates; the other four targets remain unsigned cross-built
previews. These results are not a supported release. The product owner
permanently waived real-work dogfooding and accepted the residual risk; revised
WP-12 is exact-signed synthetic qualification and must never be described as
real-use evidence. A bounded synthetic clean-user walkthrough also passed the
exact candidate through authenticated Claude Code `2.1.231`; it used no real
project or managed value and is a maker observation rather than an independent
compatibility verdict.

The product owner selected the initial distribution scope as **macOS arm64
private technical preview only**. This is not stable or public support, and the
candidate is not notarized. macOS amd64, Linux amd64/arm64, and Windows amd64
remain unsupported cross-built previews and are outside that selected scope.
`Proofmark` also remains a working name: preliminary screening found live and
registered software/security-adjacent marks, so qualified trademark review and
a retain-or-rename decision are required before public visibility.

## Security promise and boundary

The intended unit of protection is one governed secret access:

    named request -> policy decision -> brokered injection or refusal
        -> matched streaming redaction -> signed evidence -> verification

The intended v1 implementation has these properties:

- Secret values are accepted through hidden standard input and stored only in
  the native OS keychain. They are never accepted in command arguments.
- Claude Code sees a `{{pm:NAME}}` placeholder and, after approval, a secret-free
  execution-ticket command. A hook response never contains the value.
- Policy is local strict YAML with default deny, ordered command globs, explicit
  secret-name allowlists, and `allow`, `ask`, or `deny` decisions.
- Child output is scanned before Proofmark emits it. Exact raw and specified
  base64 forms derived from values used in that execution are replaced.
- Evidence contains metadata such as secret name, rule, decision, timestamp,
  and predecessor hash. It never contains a managed value.
- Proofmark performs no telemetry, update check, crash upload, remote secret
  lookup, or other outbound network operation. The dashboard is a read-only
  listener on `127.0.0.1`.

These remain release criteria. Local milestone evidence does not create a
published support claim; [PLAN.md](PLAN.md) records the remaining gates.

## Threat model

Proofmark is designed to reduce accidental or agent-mediated disclosure during
an explicitly governed command. It protects the boundary between placeholder,
policy decision, native keychain lookup, child execution, matched return-path
redaction, and signed evidence.

Proofmark does not defend against:

- a malicious developer, root or administrator, or a hostile process running as
  the same user;
- a compromised operating system, keylogger, debugger, memory reader, or native
  keychain implementation;
- a child program deliberately misusing a value after policy explicitly permits
  that program to receive it;
- secrets introduced through source files, prompts, environment variables,
  clipboard content, shell history, or any path outside Proofmark;
- every possible transformation, encoding, or generic DLP problem;
- Claude Code telemetry or analytics configuration outside the Proofmark
  process.

The full normative boundary is in
[docs/threat-model.md](docs/threat-model.md).

## v1 interface

    proofmark --help
    proofmark --version
    proofmark init [--policy PATH] [--claude-scope project|local|user]
    proofmark set NAME
    proofmark run [--policy PATH] [--scan-high-entropy] [--agent AGENT] [--task TASK] -- COMMAND [ARG...]
    proofmark verify [--json]
    proofmark dashboard [--port PORT] [--open]

There is deliberately no command that prints or exports a managed value. Hook,
executor, and broker subcommands are integration surfaces and remain hidden from
short public help.

## Install-independent quick start

This walkthrough builds the current source tree and uses only a generated
synthetic value. On macOS, run the same built binary throughout the walkthrough:
source rebuilds are ad-hoc and may have a different Keychain identity. The exact
local Developer ID candidate flow is documented in
[docs/signing.md](docs/signing.md). Linux needs an available, unlocked Secret
Service collection. Windows remains preview-only and Claude governance is
limited to Git Bash.

From the repository root:

    go build -trimpath -o ./proofmark ./cmd/proofmark
    mkdir -p .proofmark
    cp .proofmark/policy.example.yaml .proofmark/policy.yaml
    ./proofmark init
    fixture=$(scripts/generate-synthetic-fixture.sh readme-quickstart)
    printf '%s\n' "$fixture" | ./proofmark set EXAMPLE_API_KEY
    ./proofmark run -- printf '%s\n' '{{pm:EXAMPLE_API_KEY}}'
    ./proofmark verify
    ./proofmark verify --json
    ./proofmark dashboard
    ./proofmark init

The governed `printf` prints
`[PROOFMARK_REDACTED:EXAMPLE_API_KEY]`, not the generated value. Repeating
`init` is byte-idempotent and preserves unrelated Claude settings and
`CLAUDE.md` content. `set` never accepts a positional value; when stdin is a
terminal, input echo is disabled and restored on every return.

`dashboard` asks the existing per-user broker to start the embedded read-only
UI on `127.0.0.1:3219`, prints its local URL and readiness, and then exits while
the broker continues serving it. Use `--port PORT` to select another local
port. A different port or project conflicts with an already-running dashboard;
restart the broker before changing those settings. The browser is launched only
when `--open` is explicitly present.

The dashboard has no remote asset, form, editor, or write method. It displays
only typed readiness, the active policy path/digest/default plus rule IDs,
decisions and secret names, bounded recent evidence decisions, and chain
integrity. It never returns commands, managed values, output, environment,
policy reasons, transcript paths, signing material, or raw backend errors.

The example policy is intentionally narrow and synthetic. Review a real policy
before adding names, keep `default: deny`, and remember that `ask` requires the
trusted Claude permission UI; a non-interactive direct `run` does not treat
`ask` as approval.

For recovery, run `./proofmark verify` first and then repeat `./proofmark init`
only if verification succeeds or the documented lagging-anchor recovery applies.
Never edit evidence rows, delete a bad tail, or replace the signing identity for
an existing chain. Treat `evidence.db`, its WAL/SHM companions, and the native
Keychain anchor as one backup unit; see [docs/operations.md](docs/operations.md).

## Policy example

The repository includes
[.proofmark/policy.example.yaml](.proofmark/policy.example.yaml), a default-deny
example containing a fake secret name only. Its essential form is:

    version: 1
    default: deny
    rules:
      - id: local-redaction-proof
        command: 'printf *{{pm:EXAMPLE_API_KEY}}*'
        secrets:
          - EXAMPLE_API_KEY
        decision: allow
        reason: Prove local injection and return-path redaction with synthetic data.

The WP-02 internal policy engine parses this schema strictly. The root contains
only `version`, `default`, and ordered `rules`; version is exactly 1 and default
is exactly `deny`. Each rule has a unique lowercase ID, a 1–4,096-byte anchored
glob, 1–64 unique canonical secret names, one `allow`/`ask`/`deny` decision, and
a printable 1–256-character reason. A rule authorizes only when it is the first
matching command glob and its allowlist contains every requested name.

Glob matching is byte-oriented over valid UTF-8: `*` matches any byte sequence,
`?` one byte, and backslash escapes only `*`, `?`, or backslash. There are no
regular expressions, character classes, remote includes, merge keys, aliases,
or extra YAML documents. Unknown fields, duplicate keys, unsafe shell positions,
and malformed input fail closed. Direct `run --` uses the original argument
vector after in-argument substitution; the deterministic rendered form is used
only for policy matching and placeholder validation.

## Platform contract

The build target matrix is macOS amd64/arm64, Linux amd64/arm64, and Windows
amd64. No target is currently labeled stable or publicly supported. Only macOS
arm64 is selected for a private technical preview; all local snapshot artifacts
remain unpublished previews until their native requirements are observed:

| Target | Local artifact | Native observation | Current label |
|---|---|---|---|
| macOS arm64 | cgo-free build/archive plus one local Developer ID candidate | Keychain/IPC/hook/dashboard, exact hardened-runtime candidate, and signed independent WP-11 observed; update continuity pending | Selected private technical preview |
| macOS amd64 | cgo-free cross-build and archive | Unperformed on native amd64 | Unsupported cross-built preview |
| Linux amd64 | cgo-free cross-build and archive | GNOME/alternative Secret Service unperformed | Unsupported cross-built preview |
| Linux arm64 | cgo-free cross-build and archive | GNOME/alternative Secret Service unperformed | Unsupported cross-built preview |
| Windows amd64 | cgo-free cross-build and archive | Git Bash/named pipe/Credential Manager unperformed | Unsupported cross-built preview |

macOS requires a stable code-signing identity; a CLI fallback through
`/usr/bin/security` is prohibited. Linux requires an available, unlocked
freedesktop Secret Service provider in the user D-Bus session and has no
headless file fallback. Windows governs Git Bash syntax only; native PowerShell
governance and Windows arm64 are outside v1.

The developer, root, same-user hostile process, compromised OS, and secrets
introduced outside Proofmark remain outside the threat model on every platform.

The implemented WP-03 keychain layer uses `github.com/lexfrei/keychain`'s
silent native default only. It has no file, environment, clipboard, remote, or
command-line fallback and provides no private-key or managed-value export. The
service is `ai.lokomotif.proofmark`; managed accounts are `secret/NAME`, while
signing seeds and secret-free anchors use chain-scoped accounts. The local
catalog contains sorted names and UTC last-set timestamps only. A catalog write
failure after a native write is reported for explicit name-only reconciliation;
Proofmark never enumerates the keychain.

On macOS, development binaries without a stable Apple Team ID may lose silent
access after a rebuild because native Keychain access is tied to code identity.
The same native test binary can round-trip and delete a synthetic item, but that
does not establish update-stable production identity. On Linux, a session D-Bus
and unlocked Secret Service collection are mandatory. On Windows, Credential
Manager is current-user scoped and Proofmark state ACLs permit only that user
and SYSTEM.

## Build from the local source tree

Go 1.26.4 is the language floor under D-060; local verification currently uses
Go 1.26.5. WP-02 pins `mvdan.cc/sh/v3` 3.13.1 for Bash AST
validation and `go.yaml.in/yaml/v3` 3.0.5 for strict policy decoding. Commands
set `GOTOOLCHAIN=local` and `GOPROXY=off`, so verification never downloads a
toolchain or module after the separately authorized bootstrap documented in
[docs/development.md](docs/development.md).

With the required tools already installed:

    make verify-change
    make gate-wp00
    make test-hook-contract-offline NETWORK=disabled
    make gate-wp02
    make verify-nightly
    # Exact approved values and prerequisites: docs/signing.md
    make gate-wp10-signed-candidate
    make gate-wp12-synthetic
    make gate-wp13-signed-release
    make gate-release-candidate
    make gate-wp13-clean-user-install
    make check-public-launch-readiness  # expected BLOCKED until external evidence exists
    make gate-release-candidate-local-prep
    make gate-wp13-handoff-rehearsal
    make gate-wp13-independent-install-rehearsal
    artifacts/wp00/proofmark --help
    artifacts/wp00/proofmark --version

`make gate-wp00` records tool versions, command exit statuses, license inputs,
the cgo-free binary digest, and a final result under
`artifacts/gates/WP-00/`. Build and gate artifacts are local and ignored by Git.
The WP-13 local-preparation target is deliberately not a release-candidate
verdict; the full target remains fail-closed until the same stable-signed
candidate has independent signed-WP11 evidence and the revised WP-12 synthetic
manifest. Real-work dogfood is permanently waived and unperformed.

## Repository and release status

The canonical namespace is intended to be `github.com/lokomotifai/proofmark`,
but ownership has not been confirmed. This local repository has no remote. No
push, CI dispatch, package upload, notarization, disclosure-address publication,
or third-party data transfer is authorized by this source tree. One exact local
Developer ID Application identity was separately approved and used for the
private signed-candidate gate; that approval does not extend to release signing
or any external action.

Implementation state and authorization checkpoints live in [PLAN.md](PLAN.md).
The exact local Developer ID candidate passed signed WP-10 and independent
signed-WP11 verification, revised WP-12 synthetic qualification, and independent
WP-13 technical release-candidate verification. The product owner permanently
waived the original 336-hour real-work criterion and accepted the absence of
long-duration real-project/update/sleep/reboot evidence. Revised WP-12 passed
twenty exact-signed synthetic cycles and sixty anchored decisions and must
remain labeled synthetic; real-work hours are zero.
Operational state and recovery rules live in
[docs/operations.md](docs/operations.md), and the upstream integration record is
[docs/hook-contract.md](docs/hook-contract.md). The ordered external work and
vendor-neutral security-review scope are in
[docs/public-release.md](docs/public-release.md) and
[docs/pentest-scope.md](docs/pentest-scope.md). `make
check-public-launch-readiness` is intentionally fail-closed while those external
checkpoints remain unperformed.

## Language, license, and contributions

Code, CLI text, dashboard text, and canonical documentation are English in v1.
The code is licensed under the Apache License 2.0; see [LICENSE](LICENSE) and
[NOTICE](NOTICE). The license does not grant rights to use the Proofmark name as
a product identity; see [TRADEMARKS.md](TRADEMARKS.md).

[CLA.md](CLA.md) is an unapproved local legal draft. Public contributions are
not accepted until the repository, disclosure process, and CLA have been
approved and published through their explicit authorization checkpoint.
