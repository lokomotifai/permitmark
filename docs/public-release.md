# Public release runbook

PermitMark has a post-rename independently verified macOS arm64 private
technical candidate. Signed WP-10, independent signed-WP11, revised synthetic
WP-12, and independent WP-13 passed against the same exact candidate. Nothing
has been publicly launched or notarized. This runbook orders the remaining
external work without granting authority to perform any of it. The
machine-readable state is
`packaging/public-launch-status.json`; run `make check-public-launch-readiness`
to list every unresolved checkpoint. A blocked exit is expected until every
entry has inspected evidence.

## Phase 1 — Decide the public claim

1. Completed 2026-08-13T19:59:25Z: one bounded synthetic clean-user walkthrough
   used the exact frozen candidate with authenticated Claude Code `2.1.231`.
   Allow, one UI-approved ask, deny-without-child, sequence 3, verification,
   IPv4-loopback dashboard, five-form leak scan, and scoped cleanup passed. No
   real project or managed value was used; this is a maker observation, not an
   independent verdict. Manifest SHA-256:
   `d69cba9be9d0bd8d72ec23757b39bb0a4acae8cb551eb5a78c772ef8d851161e`.
   A separately approved PermitMark rerun passed on 2026-08-14 against exact
   candidate SHA-256
   `ab5ff78d4e0cb323732773ec2ce1c5ad739ef422dc12e606476a6f0bbe7d8dfc`;
   its private manifest SHA-256 is
   `bb189ee7f108f72fede80f94d01626af389afd5f638b5ba53e14443eb6bb4765`.
2. Completed 2026-08-13T20:38:51Z: the product owner selected only macOS arm64
   as the initial **private technical preview** scope. This is not stable/public
   support and does not imply notarization or update continuity. Darwin amd64,
   Linux amd64/arm64, and Windows amd64 remain unsupported cross-built previews
   and are outside the selected distribution scope.

   The support-scope evidence digest is SHA-256 over these exact
   newline-terminated fact lines, in order:

       observed_at=2026-08-13T20:38:51Z
       scope=macos-arm64-private-technical-preview
       darwin_arm64=private-technical-preview
       darwin_amd64=unsupported-cross-built-preview
       linux_amd64=unsupported-cross-built-preview
       linux_arm64=unsupported-cross-built-preview
       windows_amd64=unsupported-cross-built-preview
       notarized=false
       stable_support=false
       user_approved=true

   Digest: `d9ad296d0a078dc3235899c03c8dbdf4a6c00f13cd9623a0ca33f5fe1c90ac30`.
3. Namespace inspection observed 2026-08-13T20:06:47Z for the former name: the active GitHub account was `fatihguner`,
   its `lokomotifai` membership was active with organization role `admin`, and a
   read-only repository lookup returned HTTP 404 for `lokomotifai/proofmark`.
   The product owner selected this namespace and authorized creating it as a
   private repository after the support-scope decision.

   The namespace evidence digest is SHA-256 over these exact newline-terminated
   fact lines, in order:

       observed_at=2026-08-13T20:06:47Z
       active_account=fatihguner
       organization=lokomotifai
       membership_state=active
       membership_role=admin
       repository=lokomotifai/proofmark
       repository_lookup=http-404-not-found
       write_performed=false

   Digest: `29c2f5ee30cd6005207c596fa44c0773c2e7006aa6b3a5f78eb3551e9230da80`.

   Private bootstrap completed 2026-08-13T20:41:55Z. On
   2026-08-13T21:58:45Z, after the local PermitMark rename passed its source,
   policy, evidence, broker, redaction, Keychain, and CLI gates, GitHub reported
   the same empty private repository successfully renamed to
   `lokomotifai/permitmark`. At that observation it remained size zero with no
   branches. The rename observation fact-line digest is
   `961cfe6ddb79939eff7f36209d632e060a3a0766b42fe67121f7aa35f1a27532`.

   The original bootstrap observation reported
   `lokomotifai/proofmark` as private, empty, size zero, zero branches, and
   viewer permission `ADMIN`. A read-only ruleset lookup returned HTTP 403 with GitHub's
   requirement to upgrade to Pro or make the repository public.

   The private-bootstrap evidence digest is SHA-256 over these exact
   newline-terminated fact lines, in order:

       observed_at=2026-08-13T20:41:55Z
       repository=lokomotifai/proofmark
       url=https://github.com/lokomotifai/proofmark
       visibility=private
       is_empty=true
       size=0
       branch_count=0
       viewer_permission=ADMIN
       local_remote_count=0
       push_performed=false
       rulesets=unavailable-http-403-upgrade-pro-or-public-required
       local_head=97b149e2e68179e7e275ce87c78fca63f8da2494

   Digest: `215fcef9ddb4fce9d979740fbf07c061ced0586696839a407641d8cfdd615782`.

   On 2026-08-14 the owner authorized a private first push. The four owner-only
   planning paths were removed from every reachable commit and Git object ref,
   restored only as ignored mode-0600 local files, and independently checked as
   absent from `git archive`. Remote `main` was then observed at
   `44fc2ba6468698f3525a7259dddf73ac1d9923cb`; repository observation digest:
   `36f59cfbb1c7f260dfafc9f5e42838a0e3d8daafd9b4edb3d98898d69b16bd98`.
4. Preliminary screening completed 2026-08-13T20:50:44Z and found material
   conflicts in the former Proofmark name. The product owner selected PermitMark
   on 2026-08-14 after exact-name EUIPO/USPTO/WIPO observations returned no
   result. This did **not** legally clear or freeze PermitMark. The former exact USPTO application
   `99477001` is live in Classes 9/35/42 and covers digital-certificate software
   plus product/document authentication and brand protection. Registered UK
   `PROOFMARKED` `UK00003974740` covers authentication/security software and
   services in Classes 9/42; exact UK `PROOFMARK` `UK00003603405` is registered
   in Class 41. Multiple active adjacent market uses also exist. Follow
   `docs/trademark-screening.md` and obtain qualified counsel's written
   similarity/common-law/territory/class/registrability recommendation for
   PermitMark before any public-name decision.

Do not create a release, registry entry, or public name claim before these
decisions are recorded. The selected macOS-arm64-only private preview
keeps every other target visibly unsupported and outside distribution; it does
not authorize a public release.

## Phase 2 — Make public participation safe

1. Obtain legal approval for the exact CLA and its acceptance mechanism.
2. Provide a private vulnerability-reporting route and test it end to end.
3. Update `CLA.md`, `SECURITY.md`, `TRADEMARKS.md`, and the structured ledger
   only from inspected approvals and observations.

The repository may remain private or absent while this phase is prepared. Do
not invent a legal identity, mailbox, SLA, supported-version line, or acceptance
mechanism.

## Phase 3 — Independent security review

1. Review `docs/pentest-scope.md` and select a vendor.
2. Approve the exact artifact, scope, data-sharing terms, cost, schedule, report
   handling, disclosure classification, and retest expectation.
3. Transfer only the approved sanitized package.
4. Resolve every critical/high finding and obtain a retest verdict.

Internal tests and Codex sub-agent reviews never count as the third-party
penetration test.

## Phase 4 — Distribution identity

Historical Proofmark preflight on 2026-08-13 found Xcode `notarytool` 1.1.2, `stapler`,
`pkgbuild`, and `productbuild` installed. The frozen binary still has SHA-256
`febe13ae45374b451bb5fde15f43d41b2faac4e1b0a197c0fbdcd46654e42f60`;
strict `codesign` verification reports a valid Designated Requirement,
Developer ID Application chain, hardened runtime, and Team ID `FF83T227P2`.
That binary is not a PermitMark candidate. This is tool/signature readiness only. It does not select a submission
container, create credentials, contact Apple, notarize, or staple anything.

The current PermitMark Developer ID maker candidate is commit
`6210186e73794e306d990b7b66fffdf728e40410`, binary SHA-256
`ab5ff78d4e0cb323732773ec2ce1c5ad739ef422dc12e606476a6f0bbe7d8dfc`.
Its strict signature and exact native harness passed, but independent
requalification and notarization remain unperformed.

1. Authorize Apple notarization for the exact approved macOS artifact.
2. Submit, wait for success, staple where applicable, and independently verify
   the stapled artifact without changing its release identity unexpectedly.
3. Decide Windows scope and signing only after a native Windows Git Bash,
   Credential Manager, named-pipe/ACL, dashboard, install, and cleanup run.

The current timestamp-free local Developer ID signature is not notarization and
does not authorize an upload to Apple.

## Phase 5 — Publish in dependency order

1. Resolve the current private-repository protection entitlement before any
   push: GitHub currently requires an organization-plan upgrade or later public
   visibility for repository rulesets. Any public conversion still requires
   explicit public-write approval. Separately authorize remote configuration,
   default branch, protections, and the first push.
2. Inspect the pushed commit and enable only the approved CI workflows.
3. Create the GitHub release from the exact approved archive set with checksums,
   SPDX SBOMs, provenance, limitations, and residual-risk wording.
4. Install the published artifact through the documented path and re-observe
   digest, signature/notarization, allow/ask/deny, verify, dashboard, and cleanup.
5. Replace the deliberately invalid Homebrew/winget draft coordinates only
   after the release URL and digests exist; authorize and observe each registry
   submission separately.

## Evidence rule

For each checkpoint, record an immutable digest and UTC observation in
`packaging/public-launch-status.json` before changing its status to `observed`.
The readiness checker refuses duplicate/missing checkpoint IDs, malformed
evidence, inconsistent ready/blocked state, or drift from the independently
verified technical candidate. `ready` means the ledger is internally complete;
it does not replace inspection of the external systems.
