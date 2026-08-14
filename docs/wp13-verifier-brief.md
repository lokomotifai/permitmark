# WP-13 independent verifier brief

> Current PermitMark release-candidate brief. A verdict for another source,
> binary, package, or product name is not transferable.

The current frozen candidate inputs are:

- candidate-source commit `6210186e73794e306d990b7b66fffdf728e40410`;
- exact timestamped Developer ID macOS arm64 candidate SHA-256
  `0a248b7238bf5cabf77652bce5ea21fcf669534075c672e9b312afbcc83a80ad`;
- notarized WP-10 manifest SHA-256
  `313522556d6436dcbbfe1e88a0b22c0247e939a637717edc7f33ab9cbdc85560`;
- independent notarized-WP11 verdict SHA-256
  `397449ac75099986e7420f1142db851e9cfe4a4068d1f73686e1a5e7626cd0de`;
- revised notarized WP-12 manifest SHA-256
  `4ba6a1f1cbd27902a7706f6fc3002dfa5f5079a3aecd02d7df3f863056686f70`;
- Apple submission ID `8d8eed1e-6c13-4bd6-af0b-2fa30c0a0e92`, accepted
  with status code zero and no reported issues;
- Team ID `FF83T227P2` and embedded leaf certificate SHA-256
  `97d086e276466e3c10881467b2f987df85e9e689fd6ba1160979542f1209184a`.

The exact gate-source commit, notarized-release manifest, release checksums,
archive, and provenance digests are supplied with each verifier assignment.
They cannot be hard-coded here because the release provenance intentionally
binds the packaging commit that contains this brief. Reject an assignment that
does not provide those exact values and private absolute input paths.

The verifier receives only the exact candidate archive/checksum, this brief,
the independent notarized-WP11 verdict, revised WP-12 synthetic manifest, and the
commands named in this brief and the public release runbook. It must not receive
maker reasoning, real managed values, project identifiers, or private task
content.

Before execution, create a fresh no-hardlinks, remote-free detached checkout at
the exact gate-source commit and use private Go caches. Verify the candidate
commit and every supplied digest, and keep module/checksum networking disabled.
Require the revised WP-12 manifest to bind the same commit,
binary digest, synthetic chain head, twenty cycles/sixty decisions, native
cleanup, zero managed-value persistence, permanent real-dogfood waiver, zero
real-work hours, and accepted residual risk. Require the
notarized-release manifest to bind that commit/digest plus the observed Team ID,
leaf-certificate digest, secure timestamp, Apple submission, five archives,
five SPDX documents, and the notarized WP-10/WP-11 verdicts. A source-only
ad-hoc rebuild is preparation evidence, not a substitute for that exact
notarized artifact manifest.

Run `make gate-release-candidate` natively on Darwin arm64 outside filesystem
sandboxing, then independently rebuild and compare the candidate. Install the
archive binary into a fresh private executable directory without changing a
system path. Starting from no PermitMark state, follow the
README with an unmistakably synthetic value and observe allow, native ask,
deny, `verify --json`, and the loopback dashboard. Confirm the installed binary
digest before and after the run. Scan the clean-user project, state, runtime
database/WAL/SHM, captures, caches, and retained artifacts for raw plus standard
and URL-safe Base64 padded/unpadded forms.

The harness must stop the broker, remove only its ownership-marked synthetic
state, delete and confirm absence of every explicitly named synthetic managed
entry/signing seed/anchor, and confirm no fixture process remains. Do not remove
pre-existing state or enumerate unrelated Keychain items.

The independent verdict is `PASS` only when all commands pass, the install and
cleanup are native-observed, every digest binds the same candidate, all scans
report zero, findings are empty, and the handoff never implies real-work
dogfooding. Require `unresolved_findings=0`; create a mode-0700 verdict
directory with a mode-0600 verdict and adjacent SHA-256 sidecar. Record
platform-native versus cross-built observations separately.
Notarization is observed only for the exact macOS arm64 standalone Mach-O.
Gatekeeper app assessment and ticket stapling are not applicable to that raw
binary and must never be reported as PASS. Publication, registry submission,
trademark clearance, disclosure operation, CLA approval, Windows signing, and
a third-party penetration test remain `unperformed` unless directly evidenced;
never infer them from a technical gate.
