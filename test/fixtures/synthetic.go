// Package fixtures contains deterministic, unmistakably synthetic test data.
package fixtures

import (
	"crypto/sha256"
	"encoding/hex"
)

// SyntheticValue is the Go equivalent of generate-synthetic-fixture.sh. The
// returned buffer is caller-owned and intentionally has no terminal newline.
func SyntheticValue(seed string) []byte {
	digest := sha256.Sum256(append([]byte("permitmark-fixture-v1:"), []byte(seed)...))
	value := make([]byte, 0, len("PERMITMARK_SYNTHETIC_ONLY_V1_")+hex.EncodedLen(len(digest)))
	value = append(value, []byte("PERMITMARK_SYNTHETIC_ONLY_V1_")...)
	encoded := make([]byte, hex.EncodedLen(len(digest)))
	hex.Encode(encoded, digest[:])
	value = append(value, encoded...)
	return value
}
