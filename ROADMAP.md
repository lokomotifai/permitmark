# PermitMark roadmap

This is a statement of direction, not a delivery promise and not a support claim.
Nothing here is scheduled, and no item implies that a platform, package, or
guarantee will exist. The authoritative record of what has actually been observed
is [`packaging/public-launch-status.json`](packaging/public-launch-status.json).

## Now — make the published preview honest and reproducible

- Keep the macOS arm64 preview's evidence current: exact bytes, notarization,
  cask digest, and independent verdicts must stay bound to one another.
- Close the gap between what a reader can verify locally and what the ledger
  claims, so the quick start remains the shortest proof of the security promise.
- Improve first-run failure messages for the cases users actually hit: locked
  keychain, missing signing identity, broker conflicts, and policy syntax errors.
- Collect real preview feedback on the policy schema, `ask` ergonomics, and the
  dashboard's read-only surface without widening any of them.

## Next — reopen the checkpoints a stable release depends on

- Perform the deferred independent penetration test against the frozen scope in
  [docs/pentest-scope.md](docs/pentest-scope.md), then re-run every gate its
  findings invalidate.
- Establish update continuity on macOS: a stable code identity across versions,
  keychain access after upgrade, and a documented rollback.
- Qualify a second platform natively before distributing it — Linux Secret
  Service or Windows Credential Manager, not both at once, and only with its own
  clean-user install evidence.
- Define what a supported version line would mean here, including how long a
  preview's evidence chain remains verifiable after an upgrade.

## Later — the parts that need other people

- Open external contributions, which requires publishing an approved contribution
  mechanism and reopening the `cla_legal_approval` checkpoint first
  ([CLA.md](CLA.md), [GOVERNANCE.md](GOVERNANCE.md)).
- Add a second maintainer so independent review before merge becomes real, and
  turn on administrator enforcement in the same change.
- Evaluate whether evidence verification is useful outside PermitMark — a small,
  documented format that another implementation could check — only if a real
  second consumer exists.

## Intentionally not promised

PermitMark does not aim to become a secrets manager, a credential broker for
arbitrary applications, a remote or team policy service, a DLP product, a
multi-agent adapter layer, or a sandbox. There is no roadmap commitment to
telemetry, a hosted control plane, a stable release date, certification, or
support for a platform that has not been natively qualified.

The threat-model exclusions in [docs/threat-model.md](docs/threat-model.md) are
design boundaries, not backlog items. A malicious developer, a compromised OS, a
hostile same-user process, and secrets introduced outside PermitMark stay out of
scope in every future version.

Use a [support question](https://github.com/lokomotifai/permitmark/issues/new?template=question.yml)
to challenge this direction. During the closed preview a proposal is an issue, not
a patch: state the user problem, the non-goals, and the effect on authority
boundaries, privacy, and evidence.
