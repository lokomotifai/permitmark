//go:build !windows

package platform

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestUserOnlyStatePermissionsAndAtomicReplacement(t *testing.T) {
	root := t.TempDir()
	paths, pathsErr := PathsFor(runtime.GOOS, Roots{Home: root, State: filepath.Join(root, "state"), Config: filepath.Join(root, "config")})
	if pathsErr != nil {
		t.Fatal(pathsErr)
	}
	if err := EnsureLayout(paths); err != nil {
		t.Fatal(err)
	}
	for _, directory := range []string{paths.StateRoot, paths.ConfigRoot, paths.RuntimeRoot} {
		if err := VerifyPrivateDirectory(directory); err != nil {
			t.Fatalf("VerifyPrivateDirectory(%s): %v", directory, err)
		}
	}
	for _, file := range []string{paths.Catalog, paths.RuntimeDB, paths.EvidenceDB} {
		if err := EnsurePrivateFile(file); err != nil {
			t.Fatal(err)
		}
		if err := VerifyPrivateFile(file); err != nil {
			t.Fatal(err)
		}
	}
	first := []byte("{\"version\":1,\"entries\":[]}\n")
	second := []byte("{\"version\":1,\"entries\":[{\"name\":\"EXAMPLE_API_KEY\"}]}\n")
	if err := AtomicWriteMetadata(paths.Catalog, first); err != nil {
		t.Fatal(err)
	}
	before, statErr := os.Stat(paths.Catalog)
	if statErr != nil {
		t.Fatal(statErr)
	}
	if err := AtomicWriteMetadata(paths.Catalog, second); err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(paths.Catalog)
	if err != nil || !bytes.Equal(after, second) {
		t.Fatalf("atomic content = %q, %v", after, err)
	}
	info, _ := os.Stat(paths.Catalog)
	if info.Mode().Perm() != 0o600 || before.Mode().Perm() != 0o600 {
		t.Fatalf("file modes before=%o after=%o", before.Mode().Perm(), info.Mode().Perm())
	}
}

func TestBroaderPermissionsAndSymlinksRejected(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "state")
	if err := os.WriteFile(file, []byte("metadata"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(file, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := VerifyPrivateFile(file); err == nil {
		t.Fatal("broader file permissions accepted")
	}
	target := filepath.Join(root, "target")
	if err := os.Mkdir(target, 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "link")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if err := VerifyPrivateDirectory(link); err == nil {
		t.Fatal("directory symlink accepted")
	}
}

func TestSocketVerifierRejectsNonSocket(t *testing.T) {
	path := filepath.Join(t.TempDir(), "not-a-socket")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := VerifyPrivateSocket(path); err == nil {
		t.Fatal("regular file accepted as user-owned socket")
	}
}
