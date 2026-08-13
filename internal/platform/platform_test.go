package platform

import (
	"path/filepath"
	"testing"
)

func TestPlatformPaths(t *testing.T) {
	t.Parallel()
	tests := []struct {
		goos  string
		roots Roots
		state string
	}{
		{"darwin", Roots{Home: "/Users/example"}, "/Users/example/Library/Application Support/PermitMark"},
		{"linux", Roots{Home: "/home/example"}, "/home/example/.local/state/permitmark"},
		{"linux", Roots{Home: "/home/example", State: "/state", Config: "/config"}, "/state/permitmark"},
		{"windows", Roots{LocalAppData: `C:\Users\example\AppData\Local`}, filepath.Join(`C:\Users\example\AppData\Local`, "PermitMark")},
	}
	for _, test := range tests {
		paths, err := PathsFor(test.goos, test.roots)
		if err != nil {
			t.Fatalf("PathsFor(%s): %v", test.goos, err)
		}
		if paths.StateRoot != test.state || (test.goos != "windows" && filepath.Dir(paths.Catalog) != paths.StateRoot) {
			t.Errorf("PathsFor(%s) = %#v", test.goos, paths)
		}
		if test.goos == "windows" && len(paths.Socket) < len(`\\.\pipe\permitmark-`) {
			t.Errorf("Windows pipe path = %q", paths.Socket)
		}
	}
	if _, err := PathsFor("linux", Roots{Home: "relative"}); err == nil {
		t.Fatal("relative home accepted")
	}
}
