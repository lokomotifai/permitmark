// Command consumer is an intentionally independent PermitMark evidence v1
// verifier. It does not import internal/evidence (or any PermitMark package).
package main

import (
	"bufio"
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"unicode/utf8"
)

const genesisHash = "0000000000000000000000000000000000000000000000000000000000000000"

type record struct {
	SchemaVersion uint64 `json:"schema_version"`
	Sequence      uint64 `json:"sequence"`
	RecordID      string `json:"record_id"`
	RequestKey    string `json:"request_key"`
	Agent         string `json:"agent"`
	Session       string `json:"session"`
	Task          string `json:"task"`
	PolicyDigest  string `json:"policy_digest"`
	PolicyRule    string `json:"policy_rule"`
	SecretName    string `json:"secret_name"`
	Decision      string `json:"decision"`
	Timestamp     string `json:"timestamp"`
	PreviousHash  string `json:"previous_hash"`
	RecordHash    string `json:"record_hash"`
	Signature     string `json:"signature"`
	PublicKey     string `json:"public_key"`
}

type summary struct {
	Records   uint64
	ChainHead string
}

func verify(input io.Reader) (summary, error) {
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 1024), 1<<20)
	result := summary{ChainHead: genesisHash}
	var expectedPublicKey string
	for scanner.Scan() {
		decoder := json.NewDecoder(bytes.NewReader(scanner.Bytes()))
		decoder.DisallowUnknownFields()
		var envelope record
		if err := decoder.Decode(&envelope); err != nil {
			return summary{}, errors.New("consumer: invalid envelope")
		}
		if token := new(any); decoder.Decode(token) != io.EOF {
			return summary{}, errors.New("consumer: trailing data")
		}
		if envelope.SchemaVersion != 1 || envelope.Sequence != result.Records+1 || envelope.PreviousHash != result.ChainHead {
			return summary{}, errors.New("consumer: invalid chain")
		}
		canonical, err := canonicalV1(envelope)
		if err != nil {
			return summary{}, err
		}
		hash := sha256.Sum256(canonical)
		if hex.EncodeToString(hash[:]) != envelope.RecordHash {
			return summary{}, errors.New("consumer: hash mismatch")
		}
		publicKey, err := base64.RawURLEncoding.DecodeString(envelope.PublicKey)
		if err != nil || len(publicKey) != ed25519.PublicKeySize || base64.RawURLEncoding.EncodeToString(publicKey) != envelope.PublicKey {
			return summary{}, errors.New("consumer: invalid public key")
		}
		if expectedPublicKey == "" {
			expectedPublicKey = envelope.PublicKey
		} else if expectedPublicKey != envelope.PublicKey {
			return summary{}, errors.New("consumer: public key changed")
		}
		signature, err := base64.RawURLEncoding.DecodeString(envelope.Signature)
		if err != nil || len(signature) != ed25519.SignatureSize || base64.RawURLEncoding.EncodeToString(signature) != envelope.Signature || !ed25519.Verify(publicKey, hash[:], signature) {
			return summary{}, errors.New("consumer: invalid signature")
		}
		result.Records++
		result.ChainHead = envelope.RecordHash
	}
	if err := scanner.Err(); err != nil || result.Records == 0 {
		return summary{}, errors.New("consumer: unreadable chain")
	}
	return result, nil
}

func canonicalV1(envelope record) ([]byte, error) {
	if envelope.SchemaVersion != 1 || envelope.Sequence == 0 {
		return nil, errors.New("consumer: unsupported record")
	}
	fields := []struct{ name, value string }{
		{"record_id", envelope.RecordID}, {"request_key", envelope.RequestKey},
		{"agent", envelope.Agent}, {"session", envelope.Session}, {"task", envelope.Task},
		{"policy_digest", envelope.PolicyDigest}, {"policy_rule", envelope.PolicyRule},
		{"secret_name", envelope.SecretName}, {"decision", envelope.Decision},
		{"timestamp", envelope.Timestamp}, {"previous_hash", envelope.PreviousHash},
	}
	var output bytes.Buffer
	fmt.Fprintf(&output, `{"schema_version":%d,"sequence":%d`, envelope.SchemaVersion, envelope.Sequence)
	for _, field := range fields {
		if !utf8.ValidString(field.value) {
			return nil, errors.New("consumer: invalid utf-8")
		}
		output.WriteString(`,"`)
		output.WriteString(field.name)
		output.WriteString(`":`)
		appendJSONString(&output, field.value)
	}
	output.WriteByte('}')
	return output.Bytes(), nil
}

func appendJSONString(output *bytes.Buffer, value string) {
	const digits = "0123456789abcdef"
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
				output.WriteString(`\u00`)
				output.WriteByte(digits[byte(character)>>4])
				output.WriteByte(digits[byte(character)&15])
			} else {
				output.WriteRune(character)
			}
		}
	}
	output.WriteByte('"')
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: evidence-consumer CHAIN.jsonl")
		os.Exit(2)
	}
	file, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "consumer: unavailable")
		os.Exit(1)
	}
	defer func() { _ = file.Close() }()
	result, err := verify(file)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(result.ChainHead)
}
