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

## Support and disclosure limits

There are currently no supported versions. A future v1 support statement will
cover only artifacts and platforms that have passed native release gates. The
threat-model exclusions in [docs/threat-model.md](docs/threat-model.md) are not
vulnerabilities in themselves, but an unexpected failure inside the claimed
governed-access boundary is.
