# PermitMark evidence schema v1 fixtures

These files freeze the canonical payload bytes, hashes, Ed25519 signatures,
and two-record chain for schema version 1. The public seed is the byte sequence
`00` through `1f`, recorded in `fixture-seed.hex`. It is test material, is not a
credential, and the production-shaped `evidence.SeedSigner` explicitly refuses
it.

`chain.jsonl` contains complete envelopes. The hash input is the corresponding
`canonical-N.json` content excluding the text file's terminal newline. The
canonical byte sequence itself has no trailing newline. The stable
chain head is:

    15276897294b9d080f4e46b426c29251f210dbb2d22bf918abff160dcd27ab0b
