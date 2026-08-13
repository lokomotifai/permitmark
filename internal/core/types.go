package core

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"strings"
)

const maxMetadataBytes = 256

type SecretName struct{ value string }

func ParseSecretName(value string) (SecretName, error) {
	if len(value) < 1 || len(value) > 64 || value[0] < 'A' || value[0] > 'Z' {
		return SecretName{}, newError(ErrInvalidName)
	}
	for index := 1; index < len(value); index++ {
		character := value[index]
		if (character < 'A' || character > 'Z') && (character < '0' || character > '9') && character != '_' {
			return SecretName{}, newError(ErrInvalidName)
		}
	}
	return SecretName{value: value}, nil
}

func (name SecretName) String() string { return name.value }

type Decision string

const (
	DecisionAllow Decision = "allow"
	DecisionAsk   Decision = "ask"
	DecisionDeny  Decision = "deny"
)

func ParseDecision(value string) (Decision, error) {
	switch Decision(value) {
	case DecisionAllow, DecisionAsk, DecisionDeny:
		return Decision(value), nil
	default:
		return "", newError(ErrInvalidDecision)
	}
}

type RuleID struct{ value string }

func ParseRuleID(value string) (RuleID, error) {
	if len(value) < 1 || len(value) > 64 || value[0] < 'a' || value[0] > 'z' {
		return RuleID{}, newError(ErrInvalidIdentifier)
	}
	for index := 1; index < len(value); index++ {
		character := value[index]
		if (character < 'a' || character > 'z') && (character < '0' || character > '9') && character != '-' {
			return RuleID{}, newError(ErrInvalidIdentifier)
		}
	}
	return RuleID{value: value}, nil
}

func (identifier RuleID) String() string { return identifier.value }

type Metadata struct{ value string }

func ParseMetadata(value string) (Metadata, error) {
	if len(value) < 1 || len(value) > maxMetadataBytes {
		return Metadata{}, newError(ErrInvalidMetadata)
	}
	for index := 0; index < len(value); index++ {
		if value[index] < 0x20 || value[index] > 0x7e {
			return Metadata{}, newError(ErrInvalidMetadata)
		}
	}
	return Metadata{value: value}, nil
}

func (metadata Metadata) String() string { return metadata.value }

type AgentID struct{ Metadata }
type SessionID struct{ Metadata }
type TaskID struct{ Metadata }

func ParseAgentID(value string) (AgentID, error) {
	metadata, err := ParseMetadata(value)
	return AgentID{Metadata: metadata}, err
}

func ParseSessionID(value string) (SessionID, error) {
	metadata, err := ParseMetadata(value)
	return SessionID{Metadata: metadata}, err
}

func ParseTaskID(value string) (TaskID, error) {
	metadata, err := ParseMetadata(value)
	return TaskID{Metadata: metadata}, err
}

type PolicyDigest struct{ value string }

func ParsePolicyDigest(value string) (PolicyDigest, error) {
	if !isLowerHex(value, sha256.Size*2) {
		return PolicyDigest{}, newError(ErrInvalidDigest)
	}
	return PolicyDigest{value: value}, nil
}

func DigestPolicy(content []byte) PolicyDigest {
	digest := sha256.Sum256(content)
	return PolicyDigest{value: hex.EncodeToString(digest[:])}
}

func (digest PolicyDigest) String() string { return digest.value }

type RequestKey struct{ value string }

func ParseRequestKey(value string) (RequestKey, error) {
	if !isLowerHex(value, sha256.Size*2) {
		return RequestKey{}, newError(ErrInvalidDigest)
	}
	return RequestKey{value: value}, nil
}

func NewRequestKey(agent AgentID, session SessionID, task TaskID, name SecretName) RequestKey {
	hasher := sha256.New()
	_, _ = hasher.Write([]byte("permitmark-request-key-v1\x00"))
	for _, field := range []string{agent.String(), session.String(), task.String(), name.String()} {
		var length [4]byte
		binary.BigEndian.PutUint32(length[:], uint32(len(field)))
		_, _ = hasher.Write(length[:])
		_, _ = hasher.Write([]byte(field))
	}
	return RequestKey{value: hex.EncodeToString(hasher.Sum(nil))}
}

func (key RequestKey) String() string { return key.value }

type ExecutionID struct{ value string }

func ParseExecutionID(value string) (ExecutionID, error) {
	if !isCanonicalUUIDv7(value) {
		return ExecutionID{}, newError(ErrInvalidIdentifier)
	}
	return ExecutionID{value: value}, nil
}

func (identifier ExecutionID) String() string { return identifier.value }

func isLowerHex(value string, length int) bool {
	if len(value) != length {
		return false
	}
	for _, character := range value {
		if (character < '0' || character > '9') && (character < 'a' || character > 'f') {
			return false
		}
	}
	return true
}

func isCanonicalUUIDv7(value string) bool {
	if len(value) != 36 || value[8] != '-' || value[13] != '-' || value[18] != '-' || value[23] != '-' || value[14] != '7' {
		return false
	}
	compact := strings.ReplaceAll(value, "-", "")
	if !isLowerHex(compact, 32) {
		return false
	}
	return value[19] == '8' || value[19] == '9' || value[19] == 'a' || value[19] == 'b'
}
