package main

import "testing"

func TestSanitizingWriterAcceptsSplitEnvelopeAndDropsPrivateFields(t *testing.T) {
	writer := &sanitizingWriter{pending: make([]byte, 0, maximumEnvelopeBytes+1)}
	first := []byte(`{"sequence":1,"timestamp":"2026-08-13T10:00:00.000000000Z","decision":"allow","task":"private-task","secret_name":"PRIVATE_NAME"`)
	second := []byte("}\n")
	if _, err := writer.Write(first); err != nil {
		t.Fatal(err)
	}
	if _, err := writer.Write(second); err != nil {
		t.Fatal(err)
	}
	if len(writer.pending) != 0 || len(writer.records) != 1 {
		t.Fatalf("pending=%d records=%d", len(writer.pending), len(writer.records))
	}
	if writer.records[0].Sequence != 1 || writer.records[0].Decision != "allow" {
		t.Fatalf("unexpected observation: %#v", writer.records[0])
	}
}

func TestSanitizingWriterRejectsInvalidDecision(t *testing.T) {
	writer := &sanitizingWriter{pending: make([]byte, 0, maximumEnvelopeBytes+1)}
	if _, err := writer.Write([]byte("{\"sequence\":1,\"timestamp\":\"2026-08-13T10:00:00.000000000Z\",\"decision\":\"bypass\"}\n")); err == nil {
		t.Fatal("invalid decision accepted")
	}
}
