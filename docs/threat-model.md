# Threat model

## Security objective

PermitMark governs a named secret request made through a supported Claude Code
Bash hook. A safe request is matched to a local policy, recorded as a signed
decision, resolved from the native OS keychain only after authorization, exposed
only to the governed child, and scanned before any child output reaches the
agent. An unsafe or unverifiable request fails closed before the governed child
starts.

The model assumes a non-malicious developer using an uncompromised operating
system. The primary risk is accidental or agent-driven disclosure across model
input, hook output, child return data, local state, and evidence.

## Assets

- Managed secret values and deterministic raw/base64 representations.
- The Ed25519 signing seed and native keychain access controls.
- Policy decisions, rule identity, and exact accepted policy digest.
- Evidence ordering, signatures, chain head, and external anchor.
- Execution-ticket single use and broker peer identity.
- The claim that PermitMark itself produces no outbound network traffic.

Secret names, rule IDs, decisions, timestamps, policy digests, record hashes,
and chain sequence numbers are safe metadata after validation. Commands, policy
reason text, transcript paths, environment maps, tool output, and raw backend
errors are not generally safe to log or expose.

## Trust zones

1. Claude Code and its own telemetry are external to PermitMark. The model-visible
   request may contain a placeholder but must never contain a managed value.
2. The hook adapter translates only a live-observed contract and returns a
   secret-free ticket command or denial.
3. The local broker authenticates the current user, loads policy, appends
   evidence, owns ticket state, and coordinates resolution and execution.
4. The OS keychain is the only persistent store for managed values and private
   signing material.
5. The governed child receives approved values. Its authorized behavior and
   side effects are controlled by policy, not by a sandbox guarantee.
6. The redaction boundary scans separate stdout and stderr streams before
   PermitMark emits them.
7. SQLite stores signed metadata only; an independent keychain anchor detects a
   valid-tail deletion.

## Protected behavior

The v1 release gates must prove:

- values never occur in hook JSON, model-visible output, dashboard content,
  evidence, ticket state, logs, or PermitMark-written files;
- direct-run values never enter PermitMark command arguments and hook-mode values
  never enter an updated tool input;
- policy parse, keychain, evidence, anchor, IPC, broker, redactor, and destination
  failures prevent unsafe child start or cancel an already started process group;
- raw, standard-base64, and URL-safe-base64 forms derived for one execution are
  replaced across arbitrary stream boundaries;
- evidence mutation, insertion, deletion, duplication, and reordering are
  detected, including committed tail deletion;
- the PermitMark process creates no DNS request or non-loopback socket.

## Explicit non-goals

PermitMark does not protect against:

- a malicious developer, root/administrator, or a hostile same-user process;
- a compromised OS, kernel, keychain provider, shell, child binary, debugger,
  keylogger, or memory reader;
- malicious behavior inherent in a command that policy explicitly permits;
- a secret placed in a prompt, file, source tree, environment, clipboard, shell
  history, command argument, or tool other than the governed PermitMark path;
- generic DLP, PII scanning, every encoding, encryption, compression, partial
  exfiltration, or arbitrary transforms;
- Claude Code's data collection, diagnostics, plugins, sibling hooks, or managed
  settings outside the observed integration contract;
- PowerShell-native enforcement, other agents, remote policy, central evidence,
  remote key stores, or hosted governance.

## Fail-closed rule

A dependency must be observed safe before PermitMark lets execution proceed.
Policy must parse and match; evidence and anchor must be consistent; the broker
and authenticated IPC must be ready; every requested value must resolve; the
ticket must be live and single use; and both destinations must accept fully
scanned output. PermitMark never falls back to a file, environment variable,
clipboard, remote service, unredacted stream, or original placeholder command.

## Residual risk and proof status

The exact pre-rename Proofmark Developer ID macOS arm64 technical candidate
passed WP-13 and its historical verification is recorded in the
[launch-readiness ledger](../packaging/public-launch-status.json).
The rename changes the binary and identity domains. PermitMark now has an exact
timestamped Developer ID macOS arm64 candidate accepted by Apple's notarization
service. It passed independent notarized-WP11, revised synthetic WP-12, and
package-specific independent WP-13 at exact packaging commit
`593c39a0e00332d042342b6fb6aea628c9bc38c5`. Those bytes are published as a
macOS arm64 technical preview; publication is not a support claim and does not
widen this boundary. The selected target remains macOS arm64 only.
Darwin amd64, Linux amd64/arm64, and Windows amd64 remain
unsupported unsigned cross-built previews outside that scope and lack native
WP-13 observations; third-party penetration testing also remains unperformed.
Uninterrupted real-work
dogfooding was permanently waived by the product owner and remains unperformed;
revised WP-12 uses the explicitly synthetic qualification described in
`docs/dogfood.md` and carries the resulting long-duration residual risk into
every release handoff.
