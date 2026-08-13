# Security policy

PermitMark is a security-sensitive project under local development. It has no
public release, supported-version line, public repository, or approved public
security mailbox. Do not treat this source snapshot as a security control for
production credentials.

## Reporting before public launch

Do not place a suspected vulnerability, secret, exploit transcript, private
project content, or proof-of-concept containing live data in a public issue. The
repository owner should preserve the report locally and coordinate through an
already established private channel with an authorized maintainer. This file
does not invent or imply a public contact route.

Publication remains blocked until a disclosure address or private reporting
mechanism is explicitly approved, tested end to end, and recorded in the
[launch-readiness ledger](packaging/public-launch-status.json).
After that checkpoint, this section must name the observed route and supported
versions before public contributions or releases are enabled.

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
