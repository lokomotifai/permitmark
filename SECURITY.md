# Security policy

PermitMark is a security-sensitive project under local development. Its source
repository is public, but it has no public binary release, supported-version
line, or supported installation. Do not treat this source snapshot as a
security control for production credentials.

## Reporting a vulnerability

Do not place a suspected vulnerability, secret, exploit transcript, private
project content, or proof-of-concept containing live data in a public issue. The
approved private route is GitHub Private Vulnerability Reporting:

<https://github.com/lokomotifai/permitmark/security/advisories/new>

Use synthetic data wherever possible. GitHub repository administrators cannot
act as an outside reporter through this route, so its external-report and
maintainer-close path remains scheduled for the independent penetration test.
Private Vulnerability Reporting is enabled; that pending end-to-end observation
is recorded separately and is not represented here as completed.

Public binary release remains blocked until the reporting path is tested end to
end by a separate reporter and recorded in the
[launch-readiness ledger](packaging/public-launch-status.json), alongside the
remaining release checkpoints.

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

## Support and disclosure limits

There are currently no supported versions. A future v1 support statement will
cover only artifacts and platforms that have passed native release gates. The
threat-model exclusions in [docs/threat-model.md](docs/threat-model.md) are not
vulnerabilities in themselves, but an unexpected failure inside the claimed
governed-access boundary is.
