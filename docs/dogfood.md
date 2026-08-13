# Synthetic qualification and real-work waiver

## Product-owner decision

On 2026-08-13 the product owner permanently waived the original 336-hour
real-work dogfood criterion and selected synthetic qualification as the revised
WP-12 release acceptance rule. This is an explicit departure from the original
corpus-derived plan, not evidence that dogfooding happened.

Every technical handoff must retain these facts:

- real project use: `UNPERFORMED`;
- real managed values: `UNPERFORMED`;
- qualifying real-work hours: `0`;
- long-duration usability, update continuity, sleep, and reboot observation:
  `UNPERFORMED`;
- residual risk: accepted by the product owner;
- notarization, publication, penetration testing, and non-arm64 native support:
  governed by their separate checkpoints and never implied by WP-12.

## Revised WP-12 qualification

The official gate is `make gate-wp12-synthetic`. The exact values below are the
historical Proofmark qualification. They do not qualify the renamed PermitMark
binary and must be replaced by fresh signed-WP10 and independent signed-WP11
evidence:

- candidate source commit:
  `988e07d2a2ab25831becaaa86721942a65d706de`;
- candidate binary SHA-256:
  `febe13ae45374b451bb5fde15f43d41b2faac4e1b0a197c0fbdcd46654e42f60`;
- embedded leaf SHA-256:
  `97d086e276466e3c10881467b2f987df85e9e689fd6ba1160979542f1209184a`;
- Team ID: `FF83T227P2`;
- signed-WP10 manifest SHA-256:
  `6e311bb12ab8295039059841a94f34b263eea22f3f7d83e038091d82e4a19995`;
- independent signed-WP11 verdict SHA-256:
  `24be790a4f0e089b6b16cc7441ef4f06e8cd65483a91f99d61cda4f298fab21f`.

Run it outside filesystem sandboxing on native Darwin arm64 with network-disabled
Go caches:

```sh
WP12_SYNTHETIC_CANDIDATE=/absolute/private/proofmark \
WP12_SYNTHETIC_WP10_MANIFEST=/absolute/private/wp10-signed-manifest.txt \
WP12_SYNTHETIC_WP11_VERDICT=/absolute/private/wp11-signed-independent-verdict.txt \
GOMODCACHE=/absolute/reviewed/module-cache \
GOCACHE=/absolute/private/fresh-go-cache \
make gate-wp12-synthetic
```

The candidate is never re-signed or modified. The gate repeats strict Developer
ID verification, the offline hook contract, and locked/no-fallback behavior. A
test-only orchestrator then drives the exact signed binary through twenty
synthetic cycles with unique hook identifiers. Each cycle produces one allow,
one ask whose secret-free ticket is explicitly executed without live Claude UI,
and one deny that starts no child. Acceptance requires:

- 20 cycles and 60 signed evidence decisions;
- exactly 20 allow, 20 ask, and 20 deny decisions;
- sequence and records equal to 60 with an anchor match;
- name-specific redacted output and unchanged candidate bytes;
- native Keychain, IPC, hooks, evidence, and IPv4-loopback dashboard behavior;
- independent signed-WP11 bindings for all eleven invariants, broker recovery,
  50-MiB streaming, zero egress, release artifacts, and zero unresolved findings;
- raw plus standard/Base64URL padded/unpadded artifact scans with zero matches;
- absence of the synthetic managed entry, signing seed, anchor, production
  state, broker, helper, and temporary project after cleanup.

The manifest verdict is deliberately explicit:

```text
WP-12 SYNTHETIC QUALIFICATION PASS; REAL-WORK DOGFOOD WAIVED AND UNPERFORMED
```

The former Proofmark official run passed on 2026-08-13T15:54:43Z at gate-source commit
`e22eea42cee3ed32a71a3d84baaf03f6e5f2fe6b`. Its mode-0600 manifest SHA-256 is
`868f3aa796be370e2ee879d8e63366ccf0f147bf0cf91e3462cb88a39ea59731`;
the observed chain head is
`66f1a12f2c5cce1639f9d87f0e1e7f407eddad6053ad0c0f4c4819207b22820d`.
The run recorded 20 allow, 20 ask, 20 deny, sequence 60, anchor match, unchanged
candidate bytes, zero artifact matches, and complete Keychain/state/broker
cleanup. PermitMark WP-12 is pending requalification.

## Legacy exercises

`make gate-wp12-rehearsal` remains a historical ad-hoc test and now reports
`WP-12 LEGACY REHEARSAL PASS; NOT SYNTHETIC QUALIFICATION`. It cannot satisfy
revised WP-12 because it does not bind the exact signed candidate.

`make gate-wp12-dogfood` and the private ledger/scanner code remain available
only to validate historical artifacts or a future voluntary experiment. They
are not called by the release-candidate gate after D-062, and their output does
not strengthen, replace, or change the revised synthetic acceptance claim.

No document, manifest, release note, or user-facing statement may convert a
synthetic cycle into elapsed hours, active workdays, real secrets, real project
use, update continuity, or real-work usability evidence.
