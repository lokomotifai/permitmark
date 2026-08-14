# PermitMark

PermitMark is a local governance runtime for approved secret use by Claude Code.
Its v1 design keeps a named value in the operating-system keychain, substitutes
it only inside a governed child process, redacts matched return data, and writes
a signed locally verifiable evidence link for each policy decision.

PermitMark is the 2026-08-14 rename of the locally developed Proofmark working
tree. Historical Proofmark verdicts do not qualify PermitMark. Exact PermitMark
source commit `6210186e73794e306d990b7b66fffdf728e40410` produced a hardened-
runtime Developer ID macOS arm64 candidate with SHA-256
`0a248b7238bf5cabf77652bce5ea21fcf669534075c672e9b312afbcc83a80ad`.
Apple's notarization service accepted that exact timestamped binary under
submission `8d8eed1e-6c13-4bd6-af0b-2fa30c0a0e92`. Independent WP-11 and the
revised twenty-cycle synthetic WP-12 qualification passed against the same
bytes. Candidate-specific release evidence is recorded in the checked-in
launch-readiness ledger; this README does not itself grant publication or
support status.

PermitMark therefore has a public source repository and a notarized macOS
arm64 private technical candidate. There is still no public binary release,
supported installation, or published package.

The product owner selected the initial distribution scope as **macOS arm64
private technical preview only**. Notarization does not turn that scope into
stable or public support. macOS amd64, Linux amd64/arm64, and Windows amd64
remain unsupported unsigned cross-built previews outside the selected scope.
`PermitMark` remains a working name. Preliminary exact-name searches were clean
in the observed EUIPO, USPTO, and WIPO sessions. The product owner subsequently
attested that legal topics were resolved and approved PermitMark for the current
public use; the underlying advice is not stored here and no broader legal claim
is made.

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
- Child output is scanned before PermitMark emits it. Exact raw and specified
  base64 forms derived from values used in that execution are replaced.
- Evidence contains metadata such as secret name, rule, decision, timestamp,
  and predecessor hash. It never contains a managed value.
- PermitMark performs no telemetry, update check, crash upload, remote secret
  lookup, or other outbound network operation. The dashboard is a read-only
  listener on `127.0.0.1`.

These remain release criteria. Local milestone evidence does not create a
published support claim; the checked-in
[launch-readiness ledger](packaging/public-launch-status.json) records the
remaining public gates.

## Threat model

PermitMark is designed to reduce accidental or agent-mediated disclosure during
an explicitly governed command. It protects the boundary between placeholder,
policy decision, native keychain lookup, child execution, matched return-path
redaction, and signed evidence.

PermitMark does not defend against:

- a malicious developer, root or administrator, or a hostile process running as
  the same user;
- a compromised operating system, keylogger, debugger, memory reader, or native
  keychain implementation;
- a child program deliberately misusing a value after policy explicitly permits
  that program to receive it;
- secrets introduced through source files, prompts, environment variables,
  clipboard content, shell history, or any path outside PermitMark;
- every possible transformation, encoding, or generic DLP problem;
- Claude Code telemetry or analytics configuration outside the PermitMark
  process.

The full normative boundary is in
[docs/threat-model.md](docs/threat-model.md).

## v1 interface

    permitmark --help
    permitmark --version
    permitmark init [--policy PATH] [--claude-scope project|local|user]
    permitmark set NAME
    permitmark run [--policy PATH] [--scan-high-entropy] [--agent AGENT] [--task TASK] -- COMMAND [ARG...]
    permitmark verify [--json]
    permitmark dashboard [--port PORT] [--open]

There is deliberately no command that prints or exports a managed value. Hook,
executor, and broker subcommands are integration surfaces and remain hidden from
short public help.

## Install the macOS arm64 technical preview

PermitMark `v0.1.0-preview.0` is signed, Apple-notarized, and available through
the organization-owned public Homebrew tap:

    brew install --cask lokomotifai/tap/permitmark
    permitmark --version

The Cask pins the exact published archive SHA-256. This is not a stable release
or a stable-support claim. The independent penetration test is temporarily
deferred; use synthetic or non-critical workloads and review the
[release notes](https://github.com/lokomotifai/permitmark/releases/tag/v0.1.0-preview.0)
before use. Windows, Linux, and macOS amd64 binaries are not distributed by this
preview.

Uninstall with:

    brew uninstall --cask permitmark

## Install-independent quick start

This walkthrough builds the current source tree and uses only a generated
synthetic value. On macOS, run the same built binary throughout the walkthrough:
source rebuilds are ad-hoc and may have a different Keychain identity. The exact
local Developer ID candidate flow is documented in
[docs/signing.md](docs/signing.md). Linux needs an available, unlocked Secret
Service collection. Windows remains preview-only and Claude governance is
limited to Git Bash.

From the repository root:

    go build -trimpath -o ./permitmark ./cmd/permitmark
    mkdir -p .permitmark
    cp .permitmark/policy.example.yaml .permitmark/policy.yaml
    ./permitmark init
    fixture=$(scripts/generate-synthetic-fixture.sh readme-quickstart)
    printf '%s\n' "$fixture" | ./permitmark set EXAMPLE_API_KEY
    ./permitmark run -- printf '%s\n' '{{pm:EXAMPLE_API_KEY}}'
    ./permitmark verify
    ./permitmark verify --json
    ./permitmark dashboard
    ./permitmark init

The governed `printf` prints
`[PERMITMARK_REDACTED:EXAMPLE_API_KEY]`, not the generated value. Repeating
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

For recovery, run `./permitmark verify` first and then repeat `./permitmark init`
only if verification succeeds or the documented lagging-anchor recovery applies.
Never edit evidence rows, delete a bad tail, or replace the signing identity for
an existing chain. Treat `evidence.db`, its WAL/SHM companions, and the native
Keychain anchor as one backup unit; see [docs/operations.md](docs/operations.md).

## Policy example

The repository includes
[.permitmark/policy.example.yaml](.permitmark/policy.example.yaml), a default-deny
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
| macOS arm64 | Timestamped Developer ID and Apple-notarized archive held in an unpublished draft | Exact candidate passed PermitMark Keychain/IPC/hook/dashboard behavior plus independent notarized WP-11 and package-specific WP-13 | Selected independently qualified private technical-preview target; not publicly released or supported |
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
introduced outside PermitMark remain outside the threat model on every platform.

The implemented WP-03 keychain layer uses `github.com/lexfrei/keychain`'s
silent native default only. It has no file, environment, clipboard, remote, or
command-line fallback and provides no private-key or managed-value export. The
service is `ai.lokomotif.permitmark`; managed accounts are `secret/NAME`, while
signing seeds and secret-free anchors use chain-scoped accounts. The local
catalog contains sorted names and UTC last-set timestamps only. A catalog write
failure after a native write is reported for explicit name-only reconciliation;
PermitMark never enumerates the keychain.

On macOS, development binaries without a stable Apple Team ID may lose silent
access after a rebuild because native Keychain access is tied to code identity.
The same native test binary can round-trip and delete a synthetic item, but that
does not establish update-stable production identity. On Linux, a session D-Bus
and unlocked Secret Service collection are mandatory. On Windows, Credential
Manager is current-user scoped and PermitMark state ACLs permit only that user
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
    artifacts/wp00/permitmark --help
    artifacts/wp00/permitmark --version

`make gate-wp00` records tool versions, command exit statuses, license inputs,
the cgo-free binary digest, and a final result under
`artifacts/gates/WP-00/`. Build and gate artifacts are local and ignored by Git.
The WP-13 local-preparation target is deliberately not a release-candidate
verdict; the full target remains fail-closed until the same exact notarized
candidate has independent notarized-WP11 evidence, the revised WP-12 synthetic
manifest, and an exact package manifest. Real-work dogfood is permanently
waived and unperformed.

## Repository and release status

The canonical namespace is `github.com/lokomotifai/permitmark`. Its private
`main` branch was initialized from the history-redacted commit `44fc2ba` on
2026-08-14. The four owner-only planning documents named in `.gitignore` are
absent from the entire pushed history and remain local only. Pull-request and
`main` source verification runs with read-only GitHub permissions; scheduled,
release, and publishing workflows remain disabled. One private ZIP containing
the exact macOS arm64 candidate was uploaded to Apple's notarization service and
accepted. No public package upload, GitHub release, registry submission,
disclosure-address publication, or third-party security transfer has occurred.

Public implementation and authorization state lives in the
[launch-readiness ledger](packaging/public-launch-status.json).
The exact historical Proofmark Developer ID candidate passed signed WP-10,
independent signed-WP11, revised synthetic WP-12, and independent WP-13. The
rename invalidated those candidate-specific claims. The current PermitMark
candidate is timestamped and Apple-notarized and passed independent
notarized-WP11 plus revised synthetic WP-12. Its package-specific independent
WP-13 result is authoritative only when the launch ledger binds the exact
package manifest and verdict digests. The permanent real-work waiver and its
accepted residual risk remain unchanged.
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
[NOTICE](NOTICE). The license does not grant rights to use the PermitMark name as
a product identity; see [TRADEMARKS.md](TRADEMARKS.md).

[CLA.md](CLA.md) records the approved closed-contribution model for this
technical preview. External contributions are not accepted; see
[CONTRIBUTING.md](CONTRIBUTING.md).
