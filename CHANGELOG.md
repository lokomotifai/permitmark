# Changelog

All notable user-visible changes will be documented here following Keep a
Changelog categories and Semantic Versioning compatibility rules.

## Unreleased

### Changed

- Renamed the active product identity from the rejected working name
  `Proofmark` to `PermitMark`: command, Go module, project configuration,
  Keychain service, local state, IPC protocol, environment variables,
  redaction markers, packages, and draft distribution metadata now use the new
  name. The pre-rename signed binary and WP-10–WP-13 verdicts remain historical
  evidence and do not qualify a PermitMark binary.
- Renamed the existing empty private GitHub bootstrap from
  `lokomotifai/proofmark` to `lokomotifai/permitmark`; it remains branchless,
  remote-free locally, and unpushed.

### Added

- Local policy evaluation, native keychain-backed values, immutable signed
  evidence, a per-user execution broker, Claude Code hooks, and a read-only
  loopback dashboard.
- Deterministic cgo-free preview archives for five target combinations, adjacent
  SHA-256 checksums, SPDX 2.3 SBOMs, and unsigned local provenance statements.
- Publish-disabled CI definitions plus non-installable Homebrew and winget
  metadata drafts that use reserved example coordinates.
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
- An explicitly selected initial distribution scope: macOS arm64 private
  technical preview only. Other build targets remain unsupported cross-built
  previews; no stable/public support or notarization claim is introduced.
- An empty private GitHub bootstrap at `lokomotifai/proofmark`, with no local
  remote or push. GitHub's private-repository ruleset entitlement remains an
  explicit blocker before the first protected push.
- A preliminary, non-legal trademark screening report that records the former
  name conflicts and the exact-name PermitMark screen. The new public name
  remains unfrozen pending qualified counsel review.

### Security

- Managed values and signing material remain in the native OS keychain; output
  is redacted as a bounded stream before display or evidence recording.
- The dashboard binds IPv4 loopback only, is read-only, rejects hostile
  Host/Origin/path inputs, and embeds all assets without remote endpoints.
- The authorized local official Go vulnerability database was reviewed by the
  pinned govulncheck gate with no known reachable vulnerability. A future
  database refresh, public package installation, Windows/Linux/Darwin-amd64
  native behavior, notarization, penetration testing, and update continuity
  remain explicitly unobserved or pending; one independently verified local
  signed candidate does not imply platform support.

No release has been published.
