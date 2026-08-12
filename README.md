# Proofmark

Proofmark is a local governance runtime for approved secret use by Claude Code.
Its v1 design keeps a named value in the operating-system keychain, substitutes
it only inside a governed child process, redacts matched return data, and writes
a signed locally verifiable evidence link for each policy decision.

Proofmark is under active local development. There is no public release,
published repository, package, signed binary, compatibility claim, or supported
installation yet. The WP-00 binary implements only `--help` and `--version`; the
remaining commands in help describe the contracted v1 public surface, not
features that have shipped.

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
  lookup, or other outbound network operation. The future dashboard is a
  read-only listener on `127.0.0.1`.

These are release criteria, not claims about the current WP-00 executable. Each
criterion becomes a product claim only after its named gate in [PLAN.md](PLAN.md)
has produced observable evidence.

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

## Planned v1 interface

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

The parser and enforcement engine arrive in WP-02. The example is documentation
data in WP-00 and is not yet evaluated by the binary.

## Platform contract

The target matrix is macOS amd64/arm64, Linux amd64/arm64, and Windows amd64.
Runtime support requires native observation before release:

- macOS uses native Keychain access and a stable code-signing identity. A CLI
  fallback through `/usr/bin/security` is prohibited.
- Linux requires an available, unlocked freedesktop Secret Service provider in
  the user D-Bus session. There is no headless file fallback.
- Windows uses Credential Manager and governs Git Bash syntax only. Native
  PowerShell governance and Windows arm64 are outside v1.

The developer, root, same-user hostile process, compromised OS, and secrets
introduced outside Proofmark remain outside the threat model on every platform.

## Build from the local source tree

WP-00 uses only the Go standard library. Go 1.25 is the language floor; local and
CI verification use the newest supported patch of Go 1.25 or Go 1.26. Commands
set `GOTOOLCHAIN=local` and `GOPROXY=off`, so verification never downloads a
toolchain or module. Tool installation is a separately authorized bootstrap
operation documented in [docs/development.md](docs/development.md).

With the required tools already installed:

    make verify-change
    make gate-wp00
    artifacts/wp00/proofmark --help
    artifacts/wp00/proofmark --version

`make gate-wp00` records tool versions, command exit statuses, license inputs,
the cgo-free binary digest, and a final result under
`artifacts/gates/WP-00/`. Build and gate artifacts are local and ignored by Git.

## Repository and release status

The canonical namespace is intended to be `github.com/lokomotifai/proofmark`,
but ownership has not been confirmed. This local repository has no remote. No
push, CI dispatch, package upload, signing action, disclosure-address
publication, or third-party data transfer is authorized by this source tree.

Implementation state and authorization checkpoints live in [PLAN.md](PLAN.md).
Operational state and recovery rules live in
[docs/operations.md](docs/operations.md), and the upstream integration record is
[docs/hook-contract.md](docs/hook-contract.md).

## Language, license, and contributions

Code, CLI text, dashboard text, and canonical documentation are English in v1.
The code is licensed under the Apache License 2.0; see [LICENSE](LICENSE) and
[NOTICE](NOTICE). The license does not grant rights to use the Proofmark name as
a product identity; see [TRADEMARKS.md](TRADEMARKS.md).

[CLA.md](CLA.md) is an unapproved local legal draft. Public contributions are
not accepted until the repository, disclosure process, and CLA have been
approved and published through their explicit authorization checkpoint.
