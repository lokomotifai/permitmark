# PermitMark support

PermitMark is Apache-2.0 licensed software published as a **macOS arm64 technical
preview**. It comes without warranty, without a service-level agreement, and
without an entitlement to individual support. There is no supported version line;
`v0.1.0-preview.0` is a preview, and the independent penetration test behind it is
temporarily deferred.

## Choose the right route

| Need                             | Route                                                                                                                       |
| -------------------------------- | ----------------------------------------------------------------------------------------------------------------------------- |
| Reproducible non-security bug    | [Synthetic bug report](https://github.com/lokomotifai/permitmark/issues/new?template=bug.yml)                                |
| Documentation defect             | [Documentation report](https://github.com/lokomotifai/permitmark/issues/new?template=documentation.yml)                      |
| Focused usage question           | [Support question](https://github.com/lokomotifai/permitmark/issues/new?template=question.yml)                               |
| Suspected vulnerability          | [Private Vulnerability Reporting](https://github.com/lokomotifai/permitmark/security/advisories/new) — never a public issue  |
| Conduct incident                 | Follow [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md)                                                                              |
| Trademark or name permission     | Read [TRADEMARKS.md](TRADEMARKS.md); do not use the security route                                                           |
| Feature or design proposal       | Not accepted during the closed preview; see [CONTRIBUTING.md](CONTRIBUTING.md) and [ROADMAP.md](ROADMAP.md)                  |

Before opening anything, search existing issues and read
[README.md](README.md), [docs/threat-model.md](docs/threat-model.md), and
[docs/operations.md](docs/operations.md). Many reports turn out to be documented
threat-model exclusions or recovery procedures.

## What makes a useful report

Include the exact version or commit (`permitmark --version`), the platform and OS
version, the Claude Code version where relevant, the smallest reproduction, and
the expected and observed behavior.

Use synthetic values only. Generate one with
`scripts/generate-synthetic-fixture.sh` rather than redacting a real credential by
hand. Never post a managed value, a real policy for a real project, an evidence
database, a keychain item, a transcript, or a stack trace containing any of them.
Say whether the problem involves policy matching, the keychain, the broker, hooks,
redaction, evidence, verification, or the dashboard.

If you cannot describe the problem without private data, it is not a public issue.
Use the private vulnerability route or wait for a supported release.

## Support boundary

The maintainer can help distinguish a PermitMark defect from local wiring, but
cannot operate, audit, or debug your machine, your policy, or your credentials.
Support does not cover:

- unsupported platforms — macOS amd64, Linux, and Windows are unsupported
  cross-built previews;
- production credential handling, incident response, or compliance evidence;
- Claude Code itself, its versions, its permission UI, or its telemetry settings;
- recovery of a corrupted evidence chain beyond
  [docs/operations.md](docs/operations.md);
- anything a stable release would cover but a preview explicitly does not.

Issues may be closed when they lack enough information to reproduce, duplicate an
existing report, describe a documented threat-model exclusion, request an accepted
contribution, or become open-ended consulting. A closure should say why and, when
known, point to the next useful route. Response times are best-effort.
