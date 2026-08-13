//go:build windows

package execbroker

import "testing"

func TestWindowsAbsoluteRequestPaths(t *testing.T) {
	if !validAbsolutePath(`C:\Users\example\project`) || !validAbsolutePath(`d:/work/project`) {
		t.Fatal("Windows absolute paths rejected")
	}
	for _, invalid := range []string{`project\relative`, `C:relative`, `\\server\share\project`, `\\?\C:\project`, `\\.\pipe\permitmark`, `C:\file:stream`, "C:\\bad\npath"} {
		if validAbsolutePath(invalid) {
			t.Fatalf("invalid Windows path accepted: %q", invalid)
		}
	}
}
