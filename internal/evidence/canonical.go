package evidence

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"unicode/utf8"

	"github.com/lokomotifai/permitmark/internal/core"
)

const timestampLayout = "2006-01-02T15:04:05.000000000Z"

// CanonicalV1 emits the frozen byte representation without using generic map
// JSON encoding.
func CanonicalV1(record EvidenceRecord) ([]byte, error) {
	if err := validatePayload(record); err != nil {
		return nil, err
	}
	var output bytes.Buffer
	output.Grow(768)
	output.WriteString(`{"schema_version":`)
	output.WriteString(uintString(record.SchemaVersion))
	output.WriteString(`,"sequence":`)
	output.WriteString(uintString(record.Sequence))
	for _, field := range []struct {
		name  string
		value string
	}{
		{"record_id", record.RecordID},
		{"request_key", record.RequestKey},
		{"agent", record.Agent},
		{"session", record.Session},
		{"task", record.Task},
		{"policy_digest", record.PolicyDigest},
		{"policy_rule", record.PolicyRule},
		{"secret_name", record.SecretName},
		{"decision", string(record.Decision)},
		{"timestamp", record.Timestamp},
		{"previous_hash", record.PreviousHash},
	} {
		output.WriteString(`,"`)
		output.WriteString(field.name)
		output.WriteString(`":`)
		appendJSONString(&output, field.value)
	}
	output.WriteByte('}')
	return output.Bytes(), nil
}

func appendJSONString(output *bytes.Buffer, value string) {
	output.WriteByte('"')
	for _, character := range value {
		switch character {
		case '"':
			output.WriteString(`\"`)
		case '\\':
			output.WriteString(`\\`)
		case '\b':
			output.WriteString(`\b`)
		case '\f':
			output.WriteString(`\f`)
		case '\n':
			output.WriteString(`\n`)
		case '\r':
			output.WriteString(`\r`)
		case '\t':
			output.WriteString(`\t`)
		default:
			if character < 0x20 {
				const hexadecimal = "0123456789abcdef"
				output.WriteString(`\u00`)
				output.WriteByte(hexadecimal[byte(character)>>4])
				output.WriteByte(hexadecimal[byte(character)&0x0f])
			} else {
				output.WriteRune(character)
			}
		}
	}
	output.WriteByte('"')
}

func validatePayload(record EvidenceRecord) error {
	if record.SchemaVersion != SchemaVersion || record.Sequence == 0 || !allUTF8(record) {
		return newFailure(FailureInvalidRecord, record.Sequence)
	}
	if _, err := core.ParseExecutionID(record.RecordID); err != nil {
		return newFailure(FailureInvalidRecord, record.Sequence)
	}
	requestKey, err := core.ParseRequestKey(record.RequestKey)
	if err != nil {
		return newFailure(FailureInvalidRecord, record.Sequence)
	}
	agent, err := core.ParseAgentID(record.Agent)
	if err != nil {
		return newFailure(FailureInvalidRecord, record.Sequence)
	}
	session, err := core.ParseSessionID(record.Session)
	if err != nil {
		return newFailure(FailureInvalidRecord, record.Sequence)
	}
	task, err := core.ParseTaskID(record.Task)
	if err != nil {
		return newFailure(FailureInvalidRecord, record.Sequence)
	}
	if _, parseErr := core.ParsePolicyDigest(record.PolicyDigest); parseErr != nil {
		return newFailure(FailureInvalidRecord, record.Sequence)
	}
	if _, parseErr := core.ParseRuleID(record.PolicyRule); parseErr != nil {
		return newFailure(FailureInvalidRecord, record.Sequence)
	}
	name, err := core.ParseSecretName(record.SecretName)
	if err != nil {
		return newFailure(FailureInvalidRecord, record.Sequence)
	}
	if _, parseErr := core.ParseDecision(string(record.Decision)); parseErr != nil {
		return newFailure(FailureInvalidRecord, record.Sequence)
	}
	parsedTimestamp, err := timeParseUTC(record.Timestamp)
	if err != nil || parsedTimestamp.Format(timestampLayout) != record.Timestamp {
		return newFailure(FailureInvalidRecord, record.Sequence)
	}
	if !lowerHex(record.PreviousHash, sha256.Size*2) {
		return newFailure(FailureInvalidRecord, record.Sequence)
	}
	calculated := core.NewRequestKey(agent, session, task, name)
	if requestKey.String() != calculated.String() {
		return newFailure(FailureInvalidRecord, record.Sequence)
	}
	return nil
}

func validateEnvelope(record EvidenceRecord) error {
	canonical, err := CanonicalV1(record)
	if err != nil {
		return err
	}
	hash := sha256.Sum256(canonical)
	if record.RecordHash != hex.EncodeToString(hash[:]) {
		return newFailure(FailureHash, record.Sequence)
	}
	publicKey, err := decodeRawURL(record.PublicKey, ed25519.PublicKeySize)
	if err != nil {
		return newFailure(FailurePublicKey, record.Sequence)
	}
	signature, err := decodeRawURL(record.Signature, ed25519.SignatureSize)
	if err != nil || !ed25519.Verify(ed25519.PublicKey(publicKey), hash[:], signature) {
		return newFailure(FailureSignature, record.Sequence)
	}
	return nil
}

func allUTF8(record EvidenceRecord) bool {
	return utf8.ValidString(record.RecordID) && utf8.ValidString(record.RequestKey) &&
		utf8.ValidString(record.Agent) && utf8.ValidString(record.Session) &&
		utf8.ValidString(record.Task) && utf8.ValidString(record.PolicyDigest) &&
		utf8.ValidString(record.PolicyRule) && utf8.ValidString(record.SecretName) &&
		utf8.ValidString(string(record.Decision)) && utf8.ValidString(record.Timestamp) &&
		utf8.ValidString(record.PreviousHash)
}

func lowerHex(value string, length int) bool {
	if len(value) != length {
		return false
	}
	for index := range value {
		if (value[index] < '0' || value[index] > '9') && (value[index] < 'a' || value[index] > 'f') {
			return false
		}
	}
	return true
}

func decodeRawURL(value string, length int) ([]byte, error) {
	decoded, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil || len(decoded) != length || base64.RawURLEncoding.EncodeToString(decoded) != value {
		return nil, newFailure(FailureInvalidRecord, 0)
	}
	return decoded, nil
}
