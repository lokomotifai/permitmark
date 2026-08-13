# Synthetic fixture contract

PermitMark tests generate values at runtime with
`scripts/generate-synthetic-fixture.sh`. A generated value begins with the
literal marker `PERMITMARK_SYNTHETIC_ONLY_V1_` followed by a SHA-256 digest of a
public test seed. No generated value is a credential, and no generated value is
committed to the repository.

Gate artifacts record only the generated value's SHA-256 digest. Security tests
in later milestones will retain raw bytes in memory only for the duration of the
test and will scan every produced artifact before it can leave the machine.
