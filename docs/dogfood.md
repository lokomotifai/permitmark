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

The official gate is `make gate-wp12-synthetic`. The current PermitMark inputs
are:

- candidate source commit:
  `6210186e73794e306d990b7b66fffdf728e40410`;
- candidate binary SHA-256:
  `ab5ff78d4e0cb323732773ec2ce1c5ad739ef422dc12e606476a6f0bbe7d8dfc`;
- embedded leaf SHA-256:
  `97d086e276466e3c10881467b2f987df85e9e689fd6ba1160979542f1209184a`;
- Team ID: `FF83T227P2`;
- signed-WP10 manifest SHA-256:
  `318f59c2d882fc8648a90f096c3a971010f79d1f14b7303146f22494f4b7d810`;
- independent signed-WP11 verdict SHA-256:
  `f9fd788e6945e714a3050db223b5694ae68372de6ca114b14a4234469bf464b2`.

Run it outside filesystem sandboxing on native Darwin arm64 with network-disabled
Go caches:

```sh
WP12_SYNTHETIC_CANDIDATE=/absolute/private/permitmark \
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
cleanup. Those historical bytes do not qualify PermitMark; the current run is
recorded separately below.

The PermitMark run passed on 2026-08-14 at gate-source commit
`ae5763cbdd891f694f1bddb94a6e02d4ef2dbb7c`. Its mode-0600 manifest SHA-256 is
`cbc1d1bdbeeee409114bc1c51810ab641b4ca9a459b0bfebe773e79bb2f19638`;
the observed chain head is
`1ab4bc38454f7707e870efb14acce9ce1be4b272626419fd5dfc9b3bd9ff8cb8`.
It recorded 20 allow, 20 ask, 20 deny, sequence 60, anchor match, unchanged exact
signed candidate bytes, zero artifact matches, and complete
Keychain/state/broker cleanup. Real-work hours remain zero under the permanent
waiver; this result does not imply real-project use.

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
