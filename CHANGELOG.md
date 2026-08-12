# Changelog

All notable user-visible changes will be documented here following Keep a
Changelog categories and Semantic Versioning compatibility rules.

## Unreleased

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

### Security

- Managed values and signing material remain in the native OS keychain; output
  is redacted as a bounded stream before display or evidence recording.
- The dashboard binds IPv4 loopback only, is read-only, rejects hostile
  Host/Origin/path inputs, and embeds all assets without remote endpoints.
- Windows, Linux, Darwin amd64, stable macOS signing, vulnerability-database
  review, and package installation remain explicitly unobserved or pending;
  preview artifacts do not imply platform support.

No release has been published.
