<p align="center">
  <a href="https://github.com/lokomotifai/permitmark">
    <img src="assets/brand/permitmark-logo.svg" width="132" height="132" alt="PermitMark">
  </a>
</p>

<h1 align="center">PermitMark</h1>

<p align="center"><strong>Claude Code uses the secret. It never sees the value.</strong></p>

<p align="center">
  A local governance runtime for approved secret use by Claude Code:<br>
  default-deny policy, native keychain injection, matched streaming redaction,<br>
  and a signed evidence record for every decision.
</p>

<p align="center">
  <a href="https://github.com/lokomotifai/permitmark/actions/workflows/ci.yml"><img alt="CI" src="https://img.shields.io/github/actions/workflow/status/lokomotifai/permitmark/ci.yml?branch=main&amp;style=flat-square&amp;label=CI"></a>
  <a href="https://github.com/lokomotifai/permitmark/releases/tag/v0.1.0-preview.0"><img alt="v0.1.0-preview.0" src="https://img.shields.io/badge/release-v0.1.0--preview.0-D11F26?style=flat-square"></a>
  <a href="https://github.com/lokomotifai/homebrew-tap"><img alt="Homebrew cask" src="https://img.shields.io/badge/brew-lokomotifai%2Ftap%2Fpermitmark-3B3F46?style=flat-square"></a>
  <a href="LICENSE"><img alt="Apache-2.0 license" src="https://img.shields.io/badge/license-Apache--2.0-3B3F46?style=flat-square"></a>
</p>

<p align="center">
  <img alt="macOS arm64 technical preview" src="https://img.shields.io/badge/macOS-arm64%20technical%20preview-17191F?style=flat-square">
  <img alt="Apple notarized" src="https://img.shields.io/badge/Apple-notarized-17191F?style=flat-square">
  <img alt="Go 1.26" src="https://img.shields.io/badge/Go-1.26-00ADD8?style=flat-square">
  <img alt="No network egress" src="https://img.shields.io/badge/network-no%20egress-3B3F46?style=flat-square">
</p>

<p align="center">
  <a href="#install-the-macos-arm64-technical-preview"><strong>Install</strong></a>
  ·
  <a href="#prove-it-locally-in-two-minutes"><strong>Prove it locally</strong></a>
  ·
  <a href="#policy-is-the-decision"><strong>Policy</strong></a>
  ·
  <a href="docs/threat-model.md"><strong>Threat model</strong></a>
  ·
  <a href="README.tr.md"><strong>Türkçe</strong></a>
</p>

---

> **The agent is never the authority.** Claude Code may propose a named request.
> It cannot read a value, widen a policy, approve its own command, or declare
> its own run verified.

PermitMark keeps a named value in the operating-system keychain, substitutes it
only inside a governed child process, redacts matched return data before anyone
sees it, and writes a signed, locally verifiable evidence record for each policy
decision. It is for people who want an agent to *use* a credential without the
credential ever entering a prompt, a transcript, or a log.

**Status.** [`v0.1.0-preview.0`](https://github.com/lokomotifai/permitmark/releases/tag/v0.1.0-preview.0)
is published as a **macOS arm64 technical preview**: Developer ID signed,
Apple-notarized, and installable from an organization-owned Homebrew tap. It is
not a stable release and carries no support claim. The independent penetration
test is temporarily deferred and its residual risk is accepted for the preview
only — use synthetic or non-critical workloads. Every checkpoint behind that
sentence is recorded in the
[launch-readiness ledger](packaging/public-launch-status.json).

## The boundary in one picture

![PermitMark's governed boundary: Claude Code proposes a placeholder command, PermitMark evaluates policy, resolves the value from the OS keychain, runs a governed child process, redacts the return stream, and appends a signed evidence record](assets/readme/authority-boundary.png)

<p align="center"><sub><a href="assets/readme/authority-boundary.svg">View the SVG source</a></sub></p>

| Question                                 | PermitMark's answer                                                                                                       |
| ---------------------------------------- | ------------------------------------------------------------------------------------------------------------------------- |
| What does Claude Code see?               | A `{{pm:NAME}}` placeholder before the decision, and a secret-free execution ticket after it. A hook response never carries a value. |
| Where does the value live?               | Only in the native OS keychain. It is accepted through hidden standard input and never through a command argument.        |
| Who decides?                             | Local strict-YAML policy: default deny, ordered command globs, per-rule secret allowlists, and one `allow`, `ask`, or `deny`. |
| What if the child process prints it?     | Child stdout and stderr are scanned before PermitMark emits them; exact raw and specified base64 forms of the values used in that execution are replaced. |
| What is left afterwards?                 | One signed, hash-linked evidence record per decision — secret name, rule, decision, timestamp, predecessor hash, never a value. |
| What leaves the machine?                 | Nothing. No telemetry, update check, crash upload, or remote lookup. The dashboard is a read-only listener on `127.0.0.1`. |

## Install the macOS arm64 technical preview

    brew install --cask lokomotifai/tap/permitmark
    permitmark --version

The cask pins the exact published archive SHA-256, and the installed binary is
the same notarized bytes that passed independent qualification. Read the
[release notes](https://github.com/lokomotifai/permitmark/releases/tag/v0.1.0-preview.0)
before first use.

Uninstall with:

    brew uninstall --cask permitmark

Windows, Linux, and macOS amd64 binaries are not distributed by this preview.

## Prove it locally in two minutes

This walkthrough builds the current source tree and uses only a generated
synthetic value — no real credential is involved. On macOS, use the same built
binary throughout: source rebuilds are ad-hoc and may have a different Keychain
identity, and the exact Developer ID flow is documented in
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

The governed `printf` prints `[PERMITMARK_REDACTED:EXAMPLE_API_KEY]`, not the
generated value. Repeating `init` is byte-idempotent and preserves unrelated
Claude settings and `CLAUDE.md` content. `set` never accepts a positional value;
when stdin is a terminal, input echo is disabled and restored on every return.

### The command surface

    permitmark --help
    permitmark --version
    permitmark init [--policy PATH] [--claude-scope project|local|user]
    permitmark set NAME
    permitmark run [--policy PATH] [--scan-high-entropy] [--agent AGENT] [--task TASK] -- COMMAND [ARG...]
    permitmark verify [--json]
    permitmark dashboard [--port PORT] [--open]

There is deliberately no command that prints or exports a managed value. Hook,
executor, and broker subcommands are integration surfaces and stay out of short
public help.

`dashboard` asks the existing per-user broker to start the embedded read-only UI
on `127.0.0.1:3219`, prints its local URL and readiness, then exits while the
broker keeps serving. Use `--port PORT` for another local port; a different port
or project conflicts with an already-running dashboard, so restart the broker
before changing those settings. The browser opens only when `--open` is present.

The dashboard has no remote asset, form, editor, or write method. It shows typed
readiness, the active policy path/digest/default plus rule IDs, decisions and
secret names, bounded recent evidence decisions, and chain integrity. It never
returns commands, managed values, output, environment, policy reasons,
transcript paths, signing material, or raw backend errors.

## Policy is the decision

![PermitMark's decision lifecycle: a named request is matched against the first matching policy rule and resolves to allow, ask, or deny; each outcome appends one signed evidence record to a hash-linked chain](assets/readme/decision-lifecycle.png)

<p align="center"><sub><a href="assets/readme/decision-lifecycle.svg">View the SVG source</a></sub></p>

The repository ships
[.permitmark/policy.example.yaml](.permitmark/policy.example.yaml), a
default-deny example containing a fake secret name only:

    version: 1
    default: deny
    rules:
      - id: local-redaction-proof
        command: 'printf *{{pm:EXAMPLE_API_KEY}}*'
        secrets:
          - EXAMPLE_API_KEY
        decision: allow
        reason: Prove local injection and return-path redaction with synthetic data.

The policy engine parses this schema strictly. The root contains only `version`,
`default`, and ordered `rules`; version is exactly 1 and default is exactly
`deny`. Each rule has a unique lowercase ID, a 1–4,096-byte anchored glob, 1–64
unique canonical secret names, one `allow`/`ask`/`deny` decision, and a
printable 1–256-character reason. A rule authorizes only when it is the first
matching command glob **and** its allowlist contains every requested name.

Glob matching is byte-oriented over valid UTF-8: `*` matches any byte sequence,
`?` one byte, and backslash escapes only `*`, `?`, or backslash. There are no
regular expressions, character classes, remote includes, merge keys, aliases, or
extra YAML documents. Unknown fields, duplicate keys, unsafe shell positions, and
malformed input fail closed. Direct `run --` uses the original argument vector
after in-argument substitution; the deterministic rendered form is used only for
policy matching and placeholder validation.

The example policy is intentionally narrow and synthetic. Review a real policy
before adding names, keep `default: deny`, and remember that `ask` requires the
trusted Claude permission UI — a non-interactive direct `run` does not treat
`ask` as approval.

## What PermitMark protects — and what it cannot

The unit of protection is one governed secret access:

    named request -> policy decision -> brokered injection or refusal
        -> matched streaming redaction -> signed evidence -> verification

PermitMark reduces accidental or agent-mediated disclosure during an explicitly
governed command. It does **not** defend against:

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

The full normative boundary is in [docs/threat-model.md](docs/threat-model.md).
An exclusion listed there is not a vulnerability — an unexpected failure *inside*
the governed-access boundary is, and belongs in
[SECURITY.md](SECURITY.md).

## Platform contract

The build matrix is macOS amd64/arm64, Linux amd64/arm64, and Windows amd64. Only
macOS arm64 is distributed, and no target is labeled stable or publicly supported.

| Target       | Distribution                                   | Native observation                                                                         | Label                                        |
| ------------ | ---------------------------------------------- | -------------------------------------------------------------------------------------------- | -------------------------------------------- |
| macOS arm64  | Published prerelease + Homebrew cask           | Developer ID signed, Apple-notarized, independent notarized WP-11/WP-13 and synthetic WP-12  | Technical preview; not stable support        |
| macOS amd64  | Not distributed                                | Unperformed on native amd64                                                                  | Unsupported cross-built preview              |
| Linux amd64  | Not distributed                                | GNOME/alternative Secret Service unperformed                                                 | Unsupported cross-built preview              |
| Linux arm64  | Not distributed                                | GNOME/alternative Secret Service unperformed                                                 | Unsupported cross-built preview              |
| Windows amd64| Not distributed                                | Git Bash/named pipe/Credential Manager unperformed                                           | Unsupported cross-built preview              |

macOS requires a stable code-signing identity; a CLI fallback through
`/usr/bin/security` is prohibited. Linux requires an available, unlocked
freedesktop Secret Service provider in the user D-Bus session and has no headless
file fallback. Windows governs Git Bash syntax only; native PowerShell governance
and Windows arm64 are outside v1.

The keychain layer uses `github.com/lexfrei/keychain`'s silent native default
only. It has no file, environment, clipboard, remote, or command-line fallback and
provides no private-key or managed-value export. The service is
`ai.lokomotif.permitmark`; managed accounts are `secret/NAME`, while signing seeds
and secret-free anchors use chain-scoped accounts. The local catalog contains
sorted names and UTC last-set timestamps only — PermitMark never enumerates the
keychain.

On macOS, development binaries without a stable Apple Team ID may lose silent
access after a rebuild, because native Keychain access is tied to code identity.
On Windows, Credential Manager is current-user scoped and PermitMark state ACLs
permit only that user and SYSTEM.

## Build and verify from source

Go 1.26.4 is the language floor; local verification currently uses Go 1.26.5. The
policy engine pins `mvdan.cc/sh/v3` 3.13.1 for Bash AST validation and
`go.yaml.in/yaml/v3` 3.0.5 for strict decoding. Commands set `GOTOOLCHAIN=local`
and `GOPROXY=off`, so verification never downloads a toolchain or module after the
separately authorized bootstrap in [docs/development.md](docs/development.md).

With the required tools installed:

    make verify-change
    make gate-wp00
    make test-hook-contract-offline NETWORK=disabled
    make verify-nightly
    make gate-release-candidate
    make check-public-launch-readiness

`make gate-wp00` records tool versions, command exit statuses, license inputs, the
cgo-free binary digest, and a final result under `artifacts/gates/WP-00/`. Build
and gate artifacts are local and ignored by Git. The signing, notarization, and
release-candidate gates need the exact approved values and prerequisites in
[docs/signing.md](docs/signing.md), and stay fail-closed until the same exact
notarized candidate carries independent verdicts and an exact package manifest.

Recovery: run `./permitmark verify` first, then repeat `./permitmark init` only if
verification succeeds or the documented lagging-anchor recovery applies. Never edit
evidence rows, delete a bad tail, or replace the signing identity for an existing
chain. Treat `evidence.db`, its WAL/SHM companions, and the native Keychain anchor
as one backup unit; see [docs/operations.md](docs/operations.md).

## Release integrity

- The published archive is Developer ID signed with a secure timestamp and was
  accepted by Apple's notarization service as the exact distributed bytes.
- The Homebrew cask pins that archive's SHA-256, and a clean-user install
  reproduces the same binary digest.
- Independent verifiers re-ran the release invariants, the clean-user install, and
  a multi-gigabyte raw/four-Base64 zero-leak scan against the same bytes.
- Snapshot archives carry adjacent SHA-256 checksums, SPDX SBOMs, and local
  provenance statements; see [CHECKSUMS.md](CHECKSUMS.md).
- The source repository runs required review, linear history, secret scanning with
  push protection, Dependabot security updates, and CodeQL on an extended query
  suite with no open alerts.

Checksums and notarization prove where an artifact came from and that it has not
changed. They do not certify its behavior, and the deferred penetration test is
still deferred.

## Project status and community

PermitMark is founder-led and, during this technical preview, **closed to external
contributions**. Pull requests are not merged or copied. You may open a public
issue for a synthetic, non-security bug, and suspected vulnerabilities belong in
GitHub's private vulnerability-reporting flow — which has been tested end to end
with a synthetic report.

| Document                                                     | What it commits the project to                                                                 |
| ------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ |
| [Security](SECURITY.md)                                      | Private reporting route, coordinated handling steps, and the disclosure limits of a preview.    |
| [Support](SUPPORT.md)                                        | The correct route for each need, and the boundary of preview support.                           |
| [Contributing](CONTRIBUTING.md)                              | Why external contributions are closed, and what must be published before they open.             |
| [Governance](GOVERNANCE.md)                                  | Who decides, which decisions need explicit product-owner authorization, and what would change.   |
| [Maintainers](MAINTAINERS.md)                                | The named maintainer, scope, sensitive capabilities, and verified contact routes.               |
| [Code of Conduct](CODE_OF_CONDUCT.md)                        | Participation standards, private reporting, and a proportionate response ladder.                |
| [Roadmap](ROADMAP.md)                                        | Direction, and the capabilities PermitMark deliberately does not promise.                       |
| [Changelog](CHANGELOG.md)                                    | What the published preview contains, and what is still unreleased on `main`.                    |
| [Name and logo policy](TRADEMARKS.md)                        | Factual nominative use without implying endorsement or official status.                         |
| [Launch ledger](packaging/public-launch-status.json)         | The machine-readable record of every release checkpoint and its evidence digest.                |

Architecture, operations, the upstream hook contract, and the vendor-neutral
security-review scope live in [docs/](docs/): [architecture.md](docs/architecture.md),
[operations.md](docs/operations.md), [hook-contract.md](docs/hook-contract.md),
[public-release.md](docs/public-release.md), and
[pentest-scope.md](docs/pentest-scope.md).

## Language, license, and name

Code, CLI text, dashboard text, and canonical documentation are English in v1. This
README is also available in [Türkçe](README.tr.md).

The code is licensed under the Apache License 2.0; see [LICENSE](LICENSE) and
[NOTICE](NOTICE). The licence does not grant rights to use the PermitMark name or
logo as a product identity — see [TRADEMARKS.md](TRADEMARKS.md) and
[assets/brand/](assets/brand/). [CLA.md](CLA.md) records the approved
closed-contribution legal status.

---

<p align="center"><strong>Name the secret. Decide locally. Redact the return path. Keep the evidence.</strong></p>
