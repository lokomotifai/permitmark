package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestIndependentConsumerV1(t *testing.T) {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate consumer test")
	}
	contract := filepath.Join(filepath.Dir(filename), "..", "..", "contracts", "evidence", "v1")
	chain, err := os.ReadFile(filepath.Join(contract, "chain.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	result, err := verify(bytes.NewReader(chain))
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Records   uint64 `json:"records"`
		ChainHead string `json:"chain_head"`
	}
	document, err := os.ReadFile(filepath.Join(contract, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(document, &manifest); err != nil {
		t.Fatal(err)
	}
	if result.Records != manifest.Records || result.ChainHead != manifest.ChainHead {
		t.Fatalf("consumer result = %+v, manifest = %+v", result, manifest)
	}

	tampered := bytes.Replace(chain, []byte(`"decision":"allow"`), []byte(`"decision":"ask"`), 1)
	if _, err := verify(bytes.NewReader(tampered)); err == nil {
		t.Fatal("independent consumer accepted tampered chain")
	}
}
