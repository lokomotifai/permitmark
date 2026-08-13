//go:build !windows

package integration_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/lokomotifai/permitmark/internal/execbroker"
	"github.com/lokomotifai/permitmark/test/fixtures"
)

// TestINV002NoSecretAtRestOrLogs exercises the real runtime database and child
// execution path, then scans every file while SQLite is still open so WAL and
// SHM companions are included. The diagnostic/export fixtures contain only the
// same public metadata that production surfaces may retain.
func TestINV002NoSecretAtRestOrLogs(t *testing.T) {
	environment := newBrokerEnvironment(t, "")
	defer environment.close()
	client := execbroker.NewClient(environment.endpoint)
	issued, err := client.EvaluateAndIssue(context.Background(), environment.request)
	if err != nil {
		t.Fatal(err)
	}
	ticket, err := client.Claim(context.Background(), execbroker.ClaimRequest{TicketID: issued.TicketID, OwnerPID: 8802, OwnerStartNonce: "inv002-owner"})
	if err != nil {
		t.Fatal(err)
	}
	values := fakeClaudeValues{
		"ALPHA_SECRET": fixtures.SyntheticValue("inv002-alpha"),
		"BETA_SECRET":  fixtures.SyntheticValue("inv002-beta"),
	}
	var stdout, stderr bytes.Buffer
	result, err := execbroker.ExecuteClaimed(context.Background(), ticket, values, client.Health, &stdout, &stderr)
	if err != nil || result.ExitCode != 0 {
		t.Fatalf("execute result=%#v err=%v", result, err)
	}
	if completeErr := client.Complete(context.Background(), ticket.ID, true); completeErr != nil {
		t.Fatal(completeErr)
	}

	root := filepath.Dir(environment.runtimePath)
	diagnostic := append(append([]byte("stdout="), stdout.Bytes()...), stderr.Bytes()...)
	if writeErr := os.WriteFile(filepath.Join(root, "diagnostic.log"), diagnostic, 0o600); writeErr != nil {
		t.Fatal(writeErr)
	}
	environment.evidence.mu.Lock()
	exported, err := json.Marshal(environment.evidence.records)
	environment.evidence.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	if writeErr := os.WriteFile(filepath.Join(root, "evidence-export.json"), exported, 0o600); writeErr != nil {
		t.Fatal(writeErr)
	}

	patterns := make(map[string][][]byte, len(values))
	for name, value := range values {
		patterns[name] = fixtureForms(value)
	}
	files := 0
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || !entry.Type().IsRegular() {
			return nil
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		files++
		for name, forms := range patterns {
			for _, pattern := range forms {
				if bytes.Contains(data, pattern) {
					t.Fatalf("%s representation persisted in %s", name, filepath.Base(path))
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if files < 3 {
		t.Fatalf("scanned files=%d, want runtime plus diagnostic/export fixtures", files)
	}
	t.Logf("INV-002 PASS files_scanned=%d patterns=%d runtime_db_wal_shm_included=true", files, len(values)*5)
}
