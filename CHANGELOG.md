# Changelog

All notable user-visible changes will be documented here following Keep a
Changelog categories and Semantic Versioning compatibility rules.

## Unreleased

### Changed

- Rewrote `README.md` around the published preview: the installation route now
  leads, and candidate digests, submission identifiers, milestone codes, and
  rename history moved to the documents and ledger that own them.
- Reconciled `SECURITY.md`, `CHECKSUMS.md`, `docs/public-release.md`,
  `docs/operations.md`, and `docs/threat-model.md` with the published macOS arm64
  technical preview, and added a supported-version table, an in-scope definition,
  best-effort response targets, and a safe-harbor statement to the security policy.
- Replaced the CLI help closing paragraph, which claimed no public release
  existed, with a preview and no-supported-version statement; the pinned
  `contracts/cli/v1/help.txt` was updated in the same change.

### Added

- `README.tr.md`, a Turkish translation of the README; the English text stays
  canonical.
- Brand and diagram assets under `assets/`, plus `assets/brand/README.md`
  recording the mark, its design tokens, and its usage rules.
- Community documents for the closed preview: `SUPPORT.md`, `MAINTAINERS.md`,
  `GOVERNANCE.md`, `CODE_OF_CONDUCT.md`, `ROADMAP.md`, and `SECURITY-INSIGHTS.yml`.
- Documentation and support-question issue forms alongside the existing synthetic
  bug form.

## [0.1.0-preview.0] - 2026-08-14

Published as a macOS arm64 technical preview: Developer ID signed, Apple-notarized,
distributed through the `lokomotifai/homebrew-tap` cask, and independently
qualified against the exact released bytes. Not a stable release and not a support
claim; the independent penetration test is deferred with accepted preview residual
risk.

### Changed

- Renamed the active product identity from the rejected working name
  `Proofmark` to `PermitMark`: command, Go module, project configuration,
  Keychain service, local state, IPC protocol, environment variables,
  redaction markers, packages, and draft distribution metadata now use the new
  name. The pre-rename signed binary and WP-10–WP-13 verdicts remain historical
  evidence and do not qualify a PermitMark binary.
- Renamed the GitHub repository from `lokomotifai/proofmark` to
  `lokomotifai/permitmark`, then pushed, made it public, and hardened it:
  required review, strict `verify` status, linear history, no force pushes or
  deletions, read-only default workflow permissions, secret scanning with push
  protection, Dependabot security updates, and CodeQL on an extended query suite
  with every initial alert triaged to zero open.

### Added

- Local policy evaluation, native keychain-backed values, immutable signed
  evidence, a per-user execution broker, Claude Code hooks, and a read-only
  loopback dashboard.
- Deterministic cgo-free preview archives for five target combinations, adjacent
  SHA-256 checksums, SPDX 2.3 SBOMs, and unsigned local provenance statements.
- Read-only pull-request and `main` source verification in CI, with scheduled,
  release, and publishing workflows left disabled.
- A published `v0.1.0-preview.0` prerelease carrying the exact notarized macOS
  arm64 archive, and an installable cask in the public `lokomotifai/homebrew-tap`
  that pins the published archive's SHA-256 and reproduces the same binary digest
  on a clean-user install. Winget metadata remains a non-installable placeholder
  while Windows stays outside the selected scope.
- Hermetic, adversarial, race, fuzz, native macOS arm64, artifact, license, and
  source-to-SBOM verification gates.
- Independent conformance coverage for all eleven release invariants plus
  fail-closed private-ledger, exact signed-candidate, and release-candidate
  preparation gates. External authorization requirements remain separate.
- A synthetic, network-disabled pre-approval WP-12 rehearsal gate that records
  zero qualifying dogfood hours and cannot be mistaken for a signed dogfood
  verdict.
- A composed WP-13 handoff rehearsal that binds the synthetic WP-12 and full
  local preparation manifests to one preview binary while keeping every
  official release and external-action gate fail-closed.
- An exact-binary clean-user installation rehearsal covering production-hook
  allow/ask/deny, verification, loopback dashboard startup, artifact scans, and
  narrowly owned native Keychain/state/process cleanup.
- An exact-identity local Developer ID candidate gate that verifies the embedded
  leaf digest, Team ID, Apple chain, hardened runtime, clean VCS metadata, and the
  exact signed binary's native Keychain/IPC/hook/evidence/dashboard lifecycle.
- Independent signed-candidate conformance binding that exact Developer ID
  binary to all eleven invariants, release/native/zero-egress gates, a clean-user
  native install, complete artifact scans, and post-run Keychain/state cleanup.
- Revised WP-12 exact-signed synthetic qualification: twenty native cycles and
  sixty anchored allow/ask/deny decisions. The product owner permanently waived
  and did not perform the original 336-hour real-work criterion; release
  handoffs must retain the accepted long-duration usability/update residual risk.
- Independent WP-13 technical release-candidate conformance in a fresh,
  remote-free clone, including reproducible five-target bundles, exact signed
  macOS arm64 installation, steady-state gates, complete cleanup, and a
  2.54-GB raw/four-Base64 zero-leak scan. Public release operations remain
  separately blocked and unperformed.
- A fail-closed public-launch ledger and readiness checker, ordered release
  runbook, and frozen vendor-neutral penetration-test scope. They prepare but do
  not authorize any repository, legal, signing, vendor, publication, or package
  operation.
- A pinned exact-candidate live-Claude clean-user gate covering synthetic
  allow, one UI-approved ask, deny-without-child, signed sequence verification,
  loopback dashboard observation, raw/four-Base64 scanning, and scoped cleanup.
  The observed Claude Code build is exact `2.1.231`; this is not a general
  forward-compatibility claim.
- An explicitly selected initial distribution scope, first as a private and then
  as a published macOS arm64 technical preview. Other build targets remain
  unsupported cross-built previews and are not distributed; no stable or public
  support claim is introduced.
- An end-to-end test of GitHub Private Vulnerability Reporting using an outside
  reporter and a synthetic no-vulnerability report: acknowledged privately and
  closed without publication, with the immutable observation recorded in the
  ledger.
- A preliminary, non-legal trademark screening report that records the former
  name conflicts and the exact-name PermitMark screen. The product owner attested
  that the legal topics were resolved and froze `PermitMark` as the public name;
  the underlying advice is intentionally not stored in this repository.

### Security

- Managed values and signing material remain in the native OS keychain; output
  is redacted as a bounded stream before display or evidence recording.
- The dashboard binds IPv4 loopback only, is read-only, rejects hostile
  Host/Origin/path inputs, and embeds all assets without remote endpoints.
- The authorized local official Go vulnerability database was reviewed by the
  pinned govulncheck gate with no known reachable vulnerability. A future
  database refresh, Windows/Linux/Darwin-amd64 native behavior, independent
  penetration testing, and update continuity remain explicitly unobserved or
  deferred; a notarized, independently verified macOS arm64 preview does not
  imply support for any platform.

[0.1.0-preview.0]: https://github.com/lokomotifai/permitmark/releases/tag/v0.1.0-preview.0
