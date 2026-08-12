package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestScanFileFindsRepresentationAcrossReadBoundary(t *testing.T) {
	root := t.TempDir()
	pattern := []byte("BOUNDARY-SYNTHETIC-VALUE")
	prefix := bytes.Repeat([]byte{'x'}, 64*1024-3)
	data := append(prefix, pattern...)
	path := filepath.Join(root, "artifact.log")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := scanFile(path, [][]byte{pattern}); err == nil {
		t.Fatal("split representation was not detected")
	}
	if err := os.WriteFile(path, prefix, 0o600); err != nil {
		t.Fatal(err)
	}
	if count, err := scanFile(path, [][]byte{pattern}); err != nil || count != int64(len(prefix)) {
		t.Fatalf("safe scan count=%d error=%v", count, err)
	}
}

func TestValidateRootRejectsBroadAndSymlinkRoots(t *testing.T) {
	if err := validateRoot("/"); err == nil {
		t.Fatal("broad root accepted")
	}
	root := t.TempDir()
	link := filepath.Join(filepath.Dir(root), "dogfoodscan-root-link")
	if err := os.Symlink(root, link); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Remove(link) })
	if err := validateRoot(link); err == nil {
		t.Fatal("symlink root accepted")
	}
}

func TestValidateCatalogRequiresPrivateRegularFile(t *testing.T) {
	root := t.TempDir()
	if err := os.Chmod(root, 0o700); err != nil {
		t.Fatal(err)
	}
	catalog := filepath.Join(root, "catalog.json")
	if err := os.WriteFile(catalog, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := validateCatalog(catalog); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(catalog, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := validateCatalog(catalog); err == nil {
		t.Fatal("world-readable catalog accepted")
	}
}
