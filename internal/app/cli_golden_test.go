package app

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/lokomotifai/permitmark/internal/evidence"
	"github.com/lokomotifai/permitmark/internal/execbroker"
)

func TestCLIGoldenHelpErrorAndVerificationJSON(t *testing.T) {
	root := repositoryRoot(t)
	read := func(name string) []byte {
		data, err := os.ReadFile(filepath.Join(root, "contracts", "cli", "v1", name))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	var stdout, stderr bytes.Buffer
	if code := RunIO([]string{"--help"}, bytes.NewReader(nil), &stdout, &stderr); code != 0 || !bytes.Equal(stdout.Bytes(), read("help.txt")) || stderr.Len() != 0 {
		t.Fatalf("help code=%d stdout=%q stderr=%q", code, stdout.Bytes(), stderr.Bytes())
	}
	stdout.Reset()
	stderr.Reset()
	if code := RunIO([]string{"unknown"}, bytes.NewReader(nil), &stdout, &stderr); code != 2 || stdout.Len() != 0 || !bytes.Equal(stderr.Bytes(), read("usage-error.txt")) {
		t.Fatalf("error code=%d stdout=%q stderr=%q", code, stdout.Bytes(), stderr.Bytes())
	}
	result := evidence.VerificationResult{SchemaVersion: 1, ChainID: "018f0000-0000-7000-8000-000000000001", RecordsChecked: 2, FinalSequence: 2, ChainHead: "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef", AnchorMatch: true}
	encoded, err := execbroker.FormatVerificationJSON(result)
	if err != nil {
		t.Fatal(err)
	}
	encoded = append(encoded, '\n')
	if !bytes.Equal(encoded, read("verify.json")) {
		t.Fatalf("verification JSON=%q", encoded)
	}
}

func repositoryRoot(t *testing.T) string {
	t.Helper()
	_, source, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("source path unavailable")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(source), "..", ".."))
}
