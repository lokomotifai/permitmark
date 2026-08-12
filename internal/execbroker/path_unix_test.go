//go:build !windows

package execbroker

import "testing"

func TestUnixAbsoluteRequestPaths(t *testing.T) {
	if !validAbsolutePath("/synthetic/project") {
		t.Fatal("Unix absolute path rejected")
	}
	for _, invalid := range []string{"relative/project", "/bad\npath", ""} {
		if validAbsolutePath(invalid) {
			t.Fatalf("invalid Unix path accepted: %q", invalid)
		}
	}
}
