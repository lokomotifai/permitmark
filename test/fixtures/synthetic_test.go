package fixtures

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func TestSyntheticValueMatchesRepositoryGenerator(t *testing.T) {
	t.Parallel()
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate fixture source")
	}
	script := filepath.Join(filepath.Dir(filename), "..", "..", "scripts", "generate-synthetic-fixture.sh")
	output, err := exec.Command(script, "go-generator-parity").Output()
	if err != nil {
		t.Fatal("repository fixture generator failed")
	}
	want := append(SyntheticValue("go-generator-parity"), '\n')
	if !bytes.Equal(output, want) {
		t.Fatal("fixture generators disagree")
	}
}
