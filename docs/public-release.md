# Public release runbook

PermitMark has a public source repository and an exact timestamped Developer ID
macOS arm64 candidate accepted by Apple's notarization service. Independent
notarized-WP11, revised synthetic WP-12, and package-specific independent WP-13
passed against the same bytes and exact packaging commit. Those exact bytes are
now published as the `v0.1.0-preview.0` prerelease and distributed through the
organization-owned Homebrew tap as a macOS arm64 technical preview; no supported
installation, stable release, or additional platform package exists, and the
independent penetration test remains deferred. This runbook records the ordered
release work and the remaining external checkpoints without granting authority to
perform any of them. The machine-readable state is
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
   support and did not itself imply notarization or update continuity. Darwin amd64,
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
   result. The former exact USPTO application
   `99477001` is live in Classes 9/35/42 and covers digital-certificate software
   plus product/document authentication and brand protection. Registered UK
   `PROOFMARKED` `UK00003974740` covers authentication/security software and
   services in Classes 9/42; exact UK `PROOFMARK` `UK00003603405` is registered
   in Class 41. Multiple active adjacent market uses also exist. On 2026-08-14,
   the product owner attested that legal topics were resolved, approved
   PermitMark for the current public use, and froze the public name. The
   underlying advice is not stored here and the repository makes no broader
   territory, class, registrability, or non-infringement claim.

The selected macOS-arm64-only private preview
keeps every other target visibly unsupported and outside distribution; it does
not authorize a public release.

## Phase 2 — Make public participation safe

1. Completed 2026-08-14: the product owner selected a legally resolved
   closed-contribution model. No CLA or acceptance mechanism applies while
   external contributions remain closed; reopen this checkpoint before any
   outside contribution can be accepted.
2. Completed 2026-08-14: GitHub Private Vulnerability Reporting is enabled at
   `https://github.com/lokomotifai/permitmark/security/advisories/new`.
   The non-collaborator account `komunite-dev` submitted an explicitly synthetic
   no-vulnerability report. Maintainer `fatihguner` acknowledged it privately
   and closed it without publication, CVE, severity, package, affected version,
   secret, exploit, or live data.
3. Update `CLA.md`, `SECURITY.md`, `TRADEMARKS.md`, and the structured ledger
   only from inspected approvals and observations.

The trademark attestation digest is SHA-256 over these exact
newline-terminated lines:

    observed_at=2026-08-14T13:05:07Z
    attestation_source=product-owner
    legal_topics=resolved
    selected_name=PermitMark
    legal_clearance=approved-for-current-public-use
    public_name_frozen=true
    underlying_legal_advice=not-stored-in-repository
    territory_or_class_details=not-asserted-by-repository
    user_approved=true

Digest: `17e725219a1aa3b3f6160d34873ea8d21bafd456f1f275a1fd3f17a9016ef4a4`.

The closed-contribution legal decision digest is SHA-256 over these exact
newline-terminated lines:

    observed_at=2026-08-14T13:05:07Z
    attestation_source=product-owner
    legal_topics=resolved
    external_contributions=closed
    cla_required=false-while-contributions-closed
    acceptance_mechanism=not-applicable-while-contributions-closed
    pull_requests=may-be-reviewed-but-not-accepted
    future_contribution_opening=requires-separate-approved-mechanism
    user_approved=true

Digest: `e3a0252be025d53c090651b30f835d8372f1ff24cf8737aeb677ee0bd6251499`.

Private-repository hardening observed 2026-08-14T12:52:25Z: GitHub vulnerability
alerts and automated Dependabot security fixes are enabled, and the repository
reported zero open Dependabot alerts. GitHub private vulnerability reporting is
unavailable while this repository is private, so this hardening does not satisfy
the disclosure-route checkpoint. Evidence is SHA-256 over these exact
newline-terminated lines:

    observed_at=2026-08-14T12:52:25Z
    repository=lokomotifai/permitmark
    visibility=private
    vulnerability_alerts=enabled
    automated_security_fixes=enabled
    open_dependabot_alerts=0
    private_vulnerability_reporting=unavailable-for-private-repository
    disclosure_route_checkpoint_satisfied=false

Digest: `56dca827ff91509ab218e824918c345ee4f766fdfe1749a1405ed56b7690d512`.

Public-repository conversion and hardening were observed after explicit
product-owner approval on 2026-08-14. `main` has strict required `verify`, one
approving review, stale-review dismissal, last-push approval, linear history,
conversation resolution, and force-push/deletion denial. Actions defaults to
read-only and cannot approve pull requests. Private Vulnerability Reporting,
secret scanning, push protection, Dependabot security updates, and CodeQL for
Go and Actions are enabled. The CodeQL flows and dismissals are documented in
[`docs/codeql-triage.md`](codeql-triage.md). Administrator enforcement is
intentionally false for the controlled launch sequence and is recorded rather
than overstated.

The public-repository evidence digest is SHA-256 over these exact
newline-terminated lines:

    observed_at=2026-08-14T13:35:43Z
    repository=lokomotifai/permitmark
    url=https://github.com/lokomotifai/permitmark
    visibility=public
    repository_http=200
    default_branch=main
    branch_protection_required_status=verify
    branch_protection_strict=true
    required_approving_reviews=1
    dismiss_stale_reviews=true
    require_last_push_approval=true
    required_linear_history=true
    allow_force_pushes=false
    allow_deletions=false
    required_conversation_resolution=true
    admins_enforced=false-controlled-launch-bypass
    workflow_default_permissions=read
    workflow_can_approve_pull_requests=false
    private_vulnerability_reporting=enabled
    private_vulnerability_reporting_route_http=200-authenticated-or-login
    private_vulnerability_reporting_admin_self_report=http-403-no-advisory-created
    private_vulnerability_reporting_external_e2e=unperformed
    secret_scanning=enabled
    secret_scanning_push_protection=enabled
    dependabot_security_updates=enabled
    open_secret_scanning_alerts=0
    open_dependabot_alerts=0
    codeql_default_setup=configured
    codeql_languages=actions,go
    codeql_query_suite=extended
    codeql_threat_model=remote_and_local
    codeql_run_id=31804284725
    codeql_run_conclusion=success
    codeql_initial_open_alerts=75
    codeql_dismissed_false_positive=51
    codeql_dismissed_used_in_tests=24
    codeql_open_alerts=0
    draft_release_id=370570260
    draft_release=true
    draft_release_prerelease=true
    draft_release_published=false
    draft_release_asset_count=5
    user_approved_public_visibility=true

Digest: `2b309badb9081cb34776d32f40a1c53e84b14b7293f8fcc58985211d010cf5e3`.

The repository administrator's earlier synthetic attempt to self-report through
Private Vulnerability Reporting returned HTTP 403 and created no advisory.
GitHub did not allow that administrator to stand in for an outside reporter.
The completed separate-account observation is SHA-256 over these exact
newline-terminated lines:

    observed_at=2026-08-14T13:58:46Z
    repository=lokomotifai/permitmark
    route=https://github.com/lokomotifai/permitmark/security/advisories/new
    reporter=komunite-dev
    reporter_direct_collaborator=false
    reporter_permission=public-read-only
    test_token=PVR-20260814-PERMITMARK-SYNTHETIC-01
    ghsa_id=GHSA-xj8q-rcm4-hh69
    submitted_at=2026-08-14T13:57:03Z
    maintainer=fatihguner
    maintainer_acknowledgment=observed
    maintainer_comment_id=273590
    state=closed
    closed_at=2026-08-14T13:58:05Z
    published=false
    cve_id=none
    severity=none
    package=none
    affected_versions=none
    secret_exploit_or_live_data=false

Digest: `b37586b1d9069a82106d40e298c5e84f2c21455ca47691e8a24df4ddd9190142`.

The source repository is public. Do not invent a legal identity, mailbox, SLA,
supported-version line, or acceptance mechanism.

## Phase 3 — Independent security review

The product owner temporarily deferred the independent penetration test on
2026-08-14 and authorized the macOS-arm64 preview publication sequence to
continue with the unperformed test stated as residual risk. This is not a
pentest pass and does not apply to a stable release or broader support claim.
The deferral evidence is SHA-256 over these exact newline-terminated lines:

    observed_at=2026-08-14T13:58:46Z
    attestation_source=product-owner
    penetration_test=temporarily-deferred
    test_performed=false
    retest_performed=false
    release_scope=v0.1.0-preview.0-macos-arm64
    public_preview_release_may_proceed=true
    stable_release_requires_reopen=true
    residual_security_risk=accepted-for-preview
    user_approved=true

Digest: `fe8f582c7d4f923c04ac89c77edb47bb608456e87b328a7328e55fb4dea38e12`.

Future stable-release work must:

1. Review `docs/pentest-scope.md` and select a vendor.
2. Approve the exact artifact, scope, data-sharing terms, cost, schedule, report
   handling, disclosure classification, and retest expectation.
3. Transfer only the approved sanitized package.
4. Resolve every critical/high finding and obtain a retest verdict.

Internal tests and Codex sub-agent reviews never count as the third-party
penetration test.

## Phase 4 — Distribution identity

Completed 2026-08-14: exact PermitMark source commit
`6210186e73794e306d990b7b66fffdf728e40410` was rebuilt twice to the same
pre-sign digest, signed with hardened runtime and a secure Apple timestamp, and
submitted as ZIP SHA-256
`f2cff45c8600e499b77ef5099fda5fb92c8f33d0281d878b987dfe2fc2677313`.
Apple accepted submission `8d8eed1e-6c13-4bd6-af0b-2fa30c0a0e92` with
status code zero and no issues. The exact timestamped binary SHA-256 is
`0a248b7238bf5cabf77652bce5ea21fcf669534075c672e9b312afbcc83a80ad`;
its ticket binds CDHash `35b526c01a62f0af1bc8f19be60533cc74635b34`, architecture
arm64, Team ID `FF83T227P2`, and the expected Developer ID chain.

The distributed object is a standalone Mach-O, not an app bundle. Apple's
service issues its ticket, but `stapler` cannot attach that ticket to the raw
binary and `spctl` app assessment is not applicable. The gates therefore record
both as `NOT_APPLICABLE`; neither is represented as a successful app/stapling
observation. Independent notarized-WP11 and revised synthetic WP-12 passed
against the exact same binary. Package-specific independent WP-13 then passed
at exact packaging commit `593c39a0e00332d042342b6fb6aea628c9bc38c5`;
verdict SHA-256 is
`27fceed502937dc8c39ebb467bf6d7cebf0ee80d792663df8c492fc0f306a8ad`.

1. Preserve the exact notarized candidate, Apple response, notary log, and
   independent verdict digests in every package-specific handoff.
2. Re-run candidate-specific WP-10 through WP-13 if source, signed bytes,
   packaging, or any bound input changes.
3. Decide Windows scope and signing only after a native Windows Git Bash,
   Credential Manager, named-pipe/ACL, dashboard, install, and cleanup run.

The already approved macOS-arm64-only private-preview scope resolves that
decision for this preview: Windows is withheld, remains an unsupported unsigned
cross-built preview, and neither Windows signing nor winget submission applies.
Both checkpoints must be reopened if the product owner later widens scope. The
Windows decision evidence is SHA-256 over these exact newline-terminated lines:

    observed_at=2026-08-14T12:49:26Z
    checkpoint=windows-signing-decision
    selected_scope=macos-arm64-private-technical-preview
    decision=withheld
    windows_amd64=unsupported-unsigned-cross-built-preview
    native_windows_qualification=unperformed
    windows_signing=not-applicable-for-selected-scope
    future_scope_change_requires_explicit_product-owner-decision=true
    user_approved=true

Digest: `f39977caf656357d981bef175c45c2deb8186e20016bfb224019330b4eb36cfc`.
The corresponding winget evidence is SHA-256 over these exact
newline-terminated lines:

    observed_at=2026-08-14T12:49:26Z
    checkpoint=winget-submission
    selected_scope=macos-arm64-private-technical-preview
    decision=not-applicable-for-selected-scope
    public_submission=false
    manifest_coordinates=deliberate-invalid-placeholder
    future_windows_scope_requires_native-qualification-signing-and-new-approval=true
    user_approved=true

Digest: `1525457844dd1f22c5411fd744fd2973c722b8d2d58d77624fe23a232192ccb2`.

## Phase 5 — Publish in dependency order

1. Completed after explicit product-owner approval: convert
   `lokomotifai/permitmark` to public visibility, preserve `main`, and inspect
   the public source surface.
2. Completed: protect `main` with strict required `verify`, one approving
   review, stale-review dismissal, last-push approval, linear history,
   conversation resolution, and force-push/deletion denial. GitHub Actions has
   read-only default permissions and cannot approve pull requests. Secret
   scanning, push protection, Dependabot security updates, Private
   Vulnerability Reporting, and CodeQL default setup for Go and Actions are
   enabled. Administrator bypass remains available only for the controlled
   launch sequence and must not be mistaken for universal enforcement.
3. Completed: publish the exact approved macOS-arm64 archive as GitHub
   prerelease `v0.1.0-preview.0`, with checksums, SPDX SBOM, provenance,
   limitations, and explicit residual-risk wording.
4. Completed: anonymously download the published artifact and re-observe exact
   digest, strict signature, timestamp, allow/ask/deny, sequence/anchor,
   loopback dashboard, and owned cleanup.
5. Completed for macOS arm64: publish and strict-audit the pinned Cask in the
   public organization-owned `lokomotifai/homebrew-tap`, then observe a real
   install, exact digest/signature/version, and uninstall cleanup. Winget stays
   deliberately invalid and withheld because Windows is outside this preview.

Private preparation observed 2026-08-14T12:49:26Z: CI run `31801465711`
passed source/tests and all five cgo-free cross-builds. Annotated tag
`v0.1.0-preview.0` resolves to exact candidate source commit `6210186e...`.
Private draft prerelease `370570260` contains exactly five uploaded assets: the
qualified notarized macOS arm64 archive, its SPDX SBOM, and exact bundle
checksums/provenance/snapshot. GitHub's reported SHA-256 digests matched the
local qualified bytes. At that historical observation the release remained
draft, prerelease, private, and unpublished; it did not then satisfy the public
`github_release` checkpoint. The later public observation below supersedes only
that publication state, not the frozen bytes or their provenance.
The evidence digest is SHA-256 over these exact newline-terminated lines:

    observed_at=2026-08-14T12:49:26Z
    repository=lokomotifai/permitmark
    visibility=private
    release_id=370570260
    tag=v0.1.0-preview.0
    tag_target=6210186e73794e306d990b7b66fffdf728e40410
    draft=true
    prerelease=true
    published=false
    asset_count=5
    checksums.txt=f6bc6813784e2888aa4865ab6fa425a9d415043af2c9d65385efa72b76679cbf
    permitmark_0.1.0-preview.0_darwin_arm64.tar.gz=2a011b2dae773cc38e86f48e177556eac575b5aca1ada4baa1b30b3a5a34bdf6
    permitmark_0.1.0-preview.0_darwin_arm64.tar.gz.spdx.json=5b0472fcdab186e8c91462bdc0da520e19b509e27e092da450ab187b38e4553e
    provenance.intoto.jsonl=21b9235c95df9076f56be392377e872d193610789623a0664a492c011c36e430
    snapshot.json=f9bc88ded53ae29fa43a25c96628fb7740d09b75811df070776e55f9abb2062c
    ci_run_id=31801465711
    ci_conclusion=success

Digest: `79aafdbaf1730f31e2630badc84f20a663803b13ec93f473cbc6fdd6835154d5`.

Public GitHub prerelease publication and anonymous installation were observed
2026-08-14. The release remained a prerelease, all five asset digests were
unchanged, the annotated tag still resolved to exact source commit `6210186e…`,
and the anonymous archive and release URLs returned HTTP 200. The downloaded
binary matched SHA-256 `0a248b…`, passed strict Developer ID validation with
Team `FF83T227P2`, hardened runtime and secure timestamp, then passed one
synthetic allow/ask/deny clean-user sequence with anchor match and full owned
cleanup. The evidence digest is SHA-256 over these exact newline-terminated
lines:

    observed_at=2026-08-14T14:11:58Z
    repository=lokomotifai/permitmark
    release_id=370570260
    tag=v0.1.0-preview.0
    tag_target=6210186e73794e306d990b7b66fffdf728e40410
    draft=false
    prerelease=true
    published_at=2026-08-14T14:06:31Z
    asset_count=5
    archive_sha256=2a011b2dae773cc38e86f48e177556eac575b5aca1ada4baa1b30b3a5a34bdf6
    candidate_sha256=0a248b7238bf5cabf77652bce5ea21fcf669534075c672e9b312afbcc83a80ad
    release_http=200
    archive_http=200
    anonymous_download=true
    strict_codesign=true
    team_id=FF83T227P2
    hardened_runtime=true
    secure_timestamp=true
    install_allow_ask_deny=PASS;sequence=3;anchor_match=true
    install_observation_sha256=26568a07c17c4368888a9b6c58ad22c14f96f6072fdf29744d22cc6583748f8c
    state_keychain_broker_cleanup=PASS
    source_ci_commit=53c572b56a2caa0fe273187ed1b63399333778b4
    source_ci=PASS
    codeql=PASS

Digest: `a027705f021afad1512c5e9fd8533279c35aebea7071cd6b3c3a7dabec4c429b`.

The organization-owned public Homebrew tap was then observed at exact commit
`8a2690e…`. Its arm64-only Cask passed Ruby syntax, Homebrew style, and strict
audit; a real install produced the exact signed candidate and a real uninstall
removed both the link and Caskroom version. The evidence digest is SHA-256 over
these exact newline-terminated lines:

    observed_at=2026-08-14T14:16:05Z
    repository=lokomotifai/homebrew-tap
    url=https://github.com/lokomotifai/homebrew-tap
    visibility=public
    default_branch=main
    tap_commit=8a2690ebd66ef036a1c4225922190e5022bd51b8
    cask=lokomotifai/tap/permitmark
    version=0.1.0-preview.0
    architecture=arm64-only
    archive_sha256=2a011b2dae773cc38e86f48e177556eac575b5aca1ada4baa1b30b3a5a34bdf6
    installed_binary_sha256=0a248b7238bf5cabf77652bce5ea21fcf669534075c672e9b312afbcc83a80ad
    ruby_syntax=PASS
    homebrew_style=PASS
    homebrew_strict_audit=PASS
    homebrew_install=PASS
    installed_version=permitmark 0.1.0-preview.0 (6210186e73794e306d990b7b66fffdf728e40410, go1.26.5, darwin/arm64)
    strict_codesign=PASS;TeamIdentifier=FF83T227P2;runtime=true;timestamp=true
    preview_and_pentest_caveat=present
    homebrew_uninstall=PASS
    installed_link_absent_after_uninstall=true
    caskroom_absent_after_uninstall=true
    secret_scanning=enabled
    push_protection=enabled
    dependabot_security_updates=enabled
    open_secret_scanning_alerts=0
    open_dependabot_alerts=0
    actions_default_workflow_permissions=read
    actions_can_approve_pull_requests=false
    main_linear_history=true
    main_force_pushes=false
    main_deletions=false
    main_conversation_resolution=true

Digest: `1b6debb3b74bb873dbf9c863d3ad7f2b429f4611ef566fbbed6131cd5f7becfc`.

With those two observations all fourteen ledger checkpoints are internally
complete for the expressly scoped macOS-arm64 technical preview. `ready` does
not mean stable support and does not claim an independent pentest: that test is
still unperformed, temporarily deferred, and mandatory to reopen before stable
release or broader support.

## Evidence rule

For each checkpoint, record an immutable digest and UTC observation in
`packaging/public-launch-status.json` before changing its status to `observed`.
The readiness checker refuses duplicate/missing checkpoint IDs, malformed
evidence, inconsistent ready/blocked state, or drift from the independently
verified technical candidate. `ready` means the ledger is internally complete;
it does not replace inspection of the external systems.
