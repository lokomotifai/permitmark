# PermitMark governance

PermitMark is founder-led. This document describes how decisions are actually made
today, not an aspirational structure. There are no committees, no working groups,
and no automatic promotion by contribution count. It will become less centralized
only when real contributors are ready to hold explicit scopes.

## Roles

| Role              | Who                                          | May do                                                                                                  |
| ----------------- | -------------------------------------------- | --------------------------------------------------------------------------------------------------------- |
| Product owner     | [`@fatihguner`](https://github.com/fatihguner) | Authorize distribution scope, product name, contribution model, legal attestations, and risk acceptance. |
| Maintainer        | [`@fatihguner`](https://github.com/fatihguner) | Merge changes, cut releases, run signing and release gates, respond to security and conduct reports.     |
| Independent verifier | Assigned per gate                          | Re-run a milestone's conformance against exact bytes in a fresh clone and record a verdict digest.       |
| Reporter          | Anyone                                       | File a synthetic bug, a documentation defect, a usage question, or a private vulnerability report.       |

[MAINTAINERS.md](MAINTAINERS.md) is the authoritative list of people in these
roles. Both project roles are currently held by one person, and the ledger records
which decisions were made in the product-owner capacity.

## Decision classes

1. **Technical change.** Code, tests, gates, and documentation. Decided by the
   maintainer through a pull request that passes the required checks.
2. **Contract change.** CLI surface, hook contract, policy schema, evidence format,
   or the IPC protocol. Requires an updated contract file under `contracts/`, a
   regression test, and a CHANGELOG entry before merge.
3. **Security-relevant change.** Anything touching secret handling, redaction,
   evidence integrity, the broker, or the dashboard. Requires a failing regression
   test first, then the fix, then a re-run of every gate the change invalidates —
   including an independent verifier where the milestone requires one.
4. **Release.** Publishing bytes, a package, or a support claim. Requires the exact
   candidate to hold signing, notarization, and independent verdicts bound in
   [`packaging/public-launch-status.json`](packaging/public-launch-status.json).
   `make check-public-launch-readiness` is fail-closed by design.
5. **Product-owner authorization.** Distribution scope, product name, legal status,
   contribution model, and acceptance of a residual risk such as the deferred
   penetration test. These are recorded as ledger checkpoints with an evidence
   digest and an explicit reopen condition. No pull request can grant them.

## Single-maintainer rule and compensating controls

With one maintainer, "independent review before merge" is not achievable. The
project states this plainly rather than simulating it. Instead:

- `main` requires a passing `verify` status check, is strictly up to date, requires
  a pull request with an approving review, dismisses stale reviews, requires last
  push approval, requires conversation resolution, enforces linear history, and
  forbids force pushes and deletions.
- Administrator enforcement is currently **off**, which is the only way the sole
  maintainer can land a change. This is a known gap, not an oversight.
- Secret scanning with push protection, Dependabot security updates, and CodeQL on
  an extended query suite run on the repository, with alert triage recorded in
  [docs/codeql-triage.md](docs/codeql-triage.md).
- Release-critical milestones require an independent verifier who re-runs the
  conformance in a fresh clone against exact bytes, and whose verdict digest is
  bound in the ledger.

When a second maintainer joins, administrator enforcement is turned on, self-merge
stops, and this section is rewritten in the same pull request that appoints them.

## Contributions

External contributions are closed for this technical preview
([CONTRIBUTING.md](CONTRIBUTING.md), [CLA.md](CLA.md)). Pull requests are not
merged or copied. Public issues are limited to synthetic bug reports,
documentation defects, and usage questions.

Opening contributions is a product-owner decision and requires publishing an
approved contribution mechanism first — legal identity, copyright and patent
grants, corporate authority, originality representations, acceptance mechanics,
and record retention. The `cla_legal_approval` ledger checkpoint must be reopened
before any outside contribution is accepted.

## Proposals and disagreement

While contributions are closed, a proposal is an issue, not a patch. A useful one
states the user problem, the non-goals, and the effect on authority boundaries,
portability, privacy, and evidence. The maintainer answers publicly, and a
rejection should say which boundary or scope decision it conflicts with.

Disagreements are resolved in the open issue. If a disagreement concerns a
product-owner authorization, the answer is the ledger checkpoint and its reopen
condition, not a re-argument in the thread.

## Maintainer transitions

A new maintainer is appointed by pull request that updates
[MAINTAINERS.md](MAINTAINERS.md) with a scope and an effective date, and is
followed by the platform access change. A maintainer who is unreachable for 90
days, or who cannot hold their scope, is moved out of the active table by the same
mechanism.

If the project is archived, transferred, or discontinued, that change is announced
in [CHANGELOG.md](CHANGELOG.md) and reflected in the repository description and the
ledger before any redirect of the name, tap, or release artifacts.

## Conflicts of interest

The maintainer also develops a separate commercial layer. Nothing in this
repository is gated on it, and no roadmap item, issue triage decision, or release
may be used to steer users toward it. A decision that would benefit the commercial
layer at the expense of this project's stated boundaries must be declined or
disclosed in the issue where it is made.

## Amending this document

Changes to governance are pull requests to this file. A change that alters a
decision class, the contribution model, or the single-maintainer rule is a
product-owner decision and must reference the ledger checkpoint it depends on.
