# Proofmark evidence schema v1 fixtures

These files freeze the canonical payload bytes, hashes, Ed25519 signatures,
and two-record chain for schema version 1. The public seed is the byte sequence
`00` through `1f`, recorded in `fixture-seed.hex`. It is test material, is not a
credential, and the production-shaped `evidence.SeedSigner` explicitly refuses
it.

`chain.jsonl` contains complete envelopes. The hash input is the corresponding
`canonical-N.json` content excluding the text file's terminal newline. The
canonical byte sequence itself has no trailing newline. The stable
chain head is:

    017c1e5d4e6cf2249c83b3443de015dc10fb66fab13e92326f4563c06a683cab
