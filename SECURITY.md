# Security policy

PermitMark is a security-sensitive project. Its source repository is public and
`v0.1.0-preview.0` is published as a macOS arm64 **technical preview**, but there
is no supported-version line and no support claim. The independent penetration
test is temporarily deferred and its residual risk is accepted for the preview
only. Do not treat this preview as a security control for production credentials.

## Supported versions

| Version              | Status                                             | Security fixes                                   |
| -------------------- | -------------------------------------------------- | ------------------------------------------------ |
| `main`               | Development                                        | Fixed here first                                 |
| `v0.1.0-preview.0`   | macOS arm64 technical preview, no support claim     | Addressed by a new preview, not by a backport     |
| Cross-built previews | macOS amd64, Linux, Windows — never distributed     | Not applicable                                    |

A future stable support statement will cover only artifacts and platforms that
have passed native release gates and the reopened penetration-test checkpoint.

## Reporting a vulnerability

Do not place a suspected vulnerability, secret, exploit transcript, private
project content, or proof-of-concept containing live data in a public issue. The
approved private route is GitHub Private Vulnerability Reporting:

<https://github.com/lokomotifai/permitmark/security/advisories/new>

Use synthetic data wherever possible. Private Vulnerability Reporting is
enabled. Its outside-reporter, private maintainer acknowledgment, and unpublicized
closure path was tested end to end with a synthetic no-vulnerability report;
the immutable observation is recorded in the launch-readiness ledger.

The [launch-readiness ledger](packaging/public-launch-status.json) records the
remaining release checkpoints and the exact scope of any product-owner risk
decision.

## Coordinated handling process

An authorized maintainer will:

1. Acknowledge receipt through the same private channel without copying secret
   material into an issue or log.
2. Reproduce with synthetic fixtures and identify affected source and binary
   digests.
3. Classify whether managed values could reach model output, disk, logs,
   evidence, process arguments, or an unauthorized child.
4. Add a failing regression test before fixing a secret-handling defect.
5. Re-run the owning milestone and all invalidated security gates, including an
   independent verifier where required.
6. Agree on disclosure timing and safe credit with the reporter before any
   public write.

No report, artifact, or finding is uploaded or shared with a third party without
separate authorization for its data classification and destination.

## Response targets and safe harbor

The project has one maintainer and no paid on-call, so these are best-effort
targets rather than guarantees: acknowledgment within 5 business days, an initial
assessment within 10 business days, and a disclosure plan agreed with the reporter
before any public write. If a target slips, the maintainer says so in the advisory
thread instead of going silent.

Research performed in good faith under this policy — against your own machine,
using synthetic data, without exfiltrating anyone's data, degrading a third party's
service, or breaking the law — will not be met with legal action from this project.
Testing must stay inside your own environment; PermitMark runs entirely on the
local machine, so there is nothing of ours to test against remotely.

## What is in scope

An unexpected failure **inside** the governed-access boundary is a vulnerability:
a managed value reaching model output, disk, logs, evidence, process arguments, or
an unauthorized child; a policy decision that authorizes more than its rule
allows; a redaction miss on a form PermitMark claims to cover; an evidence chain
that verifies after tampering; or a dashboard response that returns something it
promises never to return.

The exclusions in [docs/threat-model.md](docs/threat-model.md) are design
boundaries, not vulnerabilities — a malicious developer, root, a hostile same-user
process, a compromised OS, or a secret introduced outside PermitMark. Reports that
only demonstrate an exclusion will be closed with a pointer to that document.

Non-security questions belong in [SUPPORT.md](SUPPORT.md); conduct incidents in
[CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md); trademark questions in
[TRADEMARKS.md](TRADEMARKS.md). None of these use the private security route.
