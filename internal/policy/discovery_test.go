package policy

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPolicyDiscoveryOrder(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	projectRoot := filepath.Join(root, "project")
	nested := filepath.Join(projectRoot, "nested", "child")
	configRoot := filepath.Join(root, "config")
	for _, path := range []string{
		filepath.Join(projectRoot, ".permitmark"),
		filepath.Join(projectRoot, "nested", ".permitmark"),
		filepath.Join(configRoot, "permitmark"),
		nested,
	} {
		if err := os.MkdirAll(path, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	writePolicy := func(path, marker string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(marker), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	outer := filepath.Join(projectRoot, ".permitmark", "policy.yaml")
	inner := filepath.Join(projectRoot, "nested", ".permitmark", "policy.yaml")
	user := filepath.Join(configRoot, "permitmark", "policy.yaml")
	explicit := filepath.Join(root, "explicit.yaml")
	writePolicy(outer, "outer")
	writePolicy(inner, "inner")
	writePolicy(user, "user")
	writePolicy(explicit, "explicit")

	filesystem := OSDiscoveryFS()
	filesystem.UserConfigDir = func() (string, error) { return configRoot, nil }
	loaded, err := Discover(filesystem, explicit, nested)
	if err != nil || loaded.Source != SourceExplicit || string(loaded.Bytes) != "explicit" {
		t.Fatalf("explicit loaded = %#v, err = %v", loaded, err)
	}
	relativeExplicit, relativeErr := filepath.Rel(nested, explicit)
	if relativeErr != nil {
		t.Fatal(relativeErr)
	}
	loaded, err = Discover(filesystem, relativeExplicit, nested)
	if err != nil || loaded.Source != SourceExplicit || string(loaded.Bytes) != "explicit" {
		t.Fatalf("relative explicit loaded = %#v, err = %v", loaded, err)
	}
	loaded, err = Discover(filesystem, "", nested)
	resolvedInner, resolveErr := filepath.EvalSymlinks(inner)
	if resolveErr != nil {
		t.Fatal(resolveErr)
	}
	if err != nil || loaded.Source != SourceProject || loaded.Path != resolvedInner || string(loaded.Bytes) != "inner" {
		t.Fatalf("project loaded = %#v, err = %v", loaded, err)
	}
	if removeErr := os.Remove(inner); removeErr != nil {
		t.Fatal(removeErr)
	}
	if removeErr := os.Remove(outer); removeErr != nil {
		t.Fatal(removeErr)
	}
	loaded, err = Discover(filesystem, "", nested)
	if err != nil || loaded.Source != SourceUser || string(loaded.Bytes) != "user" {
		t.Fatalf("user loaded = %#v, err = %v", loaded, err)
	}
}

func TestDiscoveryReadsResolvedDescriptorAndDigest(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	target := filepath.Join(root, "target.yaml")
	link := filepath.Join(root, "policy.yaml")
	if err := os.WriteFile(target, []byte("synthetic policy bytes"), 0o640); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(target, 0o640); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	filesystem := OSDiscoveryFS()
	loaded, err := Discover(filesystem, link, root)
	if err != nil {
		t.Fatal(err)
	}
	resolvedTarget, resolveErr := filepath.EvalSymlinks(target)
	if resolveErr != nil {
		t.Fatal(resolveErr)
	}
	if loaded.Path != resolvedTarget || loaded.Permissions != 0o640 || loaded.Digest.String() != "10084826efdd5b23acc618d66c29ecd3ff431542ae86a4b6c9a2211f44257cf9" {
		t.Fatalf("loaded = %#v", loaded)
	}
}
