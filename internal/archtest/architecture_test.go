// Package archtest mechanically enforces the module dependency direction.
package archtest

import (
	"encoding/json"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
)

const modulePath = "github.com/lokomotifai/permitmark"

var allowedInternalImports = map[string][]string{
	modulePath + "/cmd/permitmark":               {modulePath + "/internal/app"},
	modulePath + "/internal/app":                 {modulePath + "/internal/execbroker", modulePath + "/internal/adapter/claudecode", modulePath + "/internal/dashboard", modulePath + "/internal/platform"},
	modulePath + "/internal/adapter/claudecode":  {modulePath + "/internal/core"},
	modulePath + "/internal/execbroker":          {modulePath + "/internal/core", modulePath + "/internal/policy", modulePath + "/internal/secret", modulePath + "/internal/redact", modulePath + "/internal/evidence", modulePath + "/internal/ipc"},
	modulePath + "/internal/dashboard":           {modulePath + "/internal/core", modulePath + "/internal/policy", modulePath + "/internal/evidence"},
	modulePath + "/internal/policy":              {modulePath + "/internal/core"},
	modulePath + "/internal/secret":              {modulePath + "/internal/core"},
	modulePath + "/internal/redact":              {modulePath + "/internal/core"},
	modulePath + "/internal/evidence":            {modulePath + "/internal/core"},
	modulePath + "/internal/ipc":                 {modulePath + "/internal/core"},
	modulePath + "/internal/platform":            {modulePath + "/internal/core"},
	modulePath + "/internal/core":                {},
	modulePath + "/internal/archtest":            {},
	modulePath + "/test/integration/policygate":  {modulePath + "/internal/core", modulePath + "/internal/policy"},
	modulePath + "/test/integration/wp07live":    {modulePath + "/internal/app", modulePath + "/internal/evidence", modulePath + "/internal/execbroker", modulePath + "/internal/platform", modulePath + "/internal/secret", modulePath + "/test/fixtures"},
	modulePath + "/test/integration/wp08native":  {modulePath + "/internal/app", modulePath + "/internal/execbroker", modulePath + "/internal/platform", modulePath + "/internal/secret"},
	modulePath + "/test/integration/wp09native":  {modulePath + "/internal/app", modulePath + "/internal/execbroker", modulePath + "/internal/platform", modulePath + "/internal/secret"},
	modulePath + "/test/integration/wp13install": {modulePath + "/internal/adapter/claudecode", modulePath + "/internal/execbroker", modulePath + "/internal/platform", modulePath + "/internal/secret"},
	modulePath + "/test/adversarial":             {modulePath + "/internal/core", modulePath + "/internal/execbroker", modulePath + "/internal/policy"},
	modulePath + "/test/platform":                {modulePath + "/internal/platform", modulePath + "/internal/secret"},
	modulePath + "/test/dogfoodscan":             {modulePath + "/internal/secret"},
	modulePath + "/test/dogfoodevidence":         {modulePath + "/internal/evidence", modulePath + "/internal/platform", modulePath + "/internal/secret"},
}

type listedPackage struct {
	ImportPath string
	Imports    []string
	Standard   bool
}

var (
	packageListOnce   sync.Once
	packageList       []listedPackage
	packageListErr    error
	packageListStderr string
)

func TestInternalImportBoundaries(t *testing.T) {
	t.Parallel()

	packages := listPackages(t)
	for _, pkg := range packages {
		if pkg.Standard || !strings.HasPrefix(pkg.ImportPath, modulePath+"/") {
			continue
		}

		allowed, known := allowedInternalImports[pkg.ImportPath]
		if !known && strings.Contains(pkg.ImportPath, "/internal/") {
			t.Errorf("package %s has no architecture allowlist entry", pkg.ImportPath)
			continue
		}

		for _, imported := range pkg.Imports {
			if !strings.HasPrefix(imported, modulePath+"/internal/") {
				continue
			}
			if !slices.Contains(allowed, imported) {
				t.Errorf("forbidden internal import edge: %s -> %s", pkg.ImportPath, imported)
			}
		}
	}
}

func TestProductionPackagesHaveNoNetworkClientImports(t *testing.T) {
	t.Parallel()

	for _, pkg := range listPackages(t) {
		if pkg.Standard || !strings.HasPrefix(pkg.ImportPath, modulePath+"/") || pkg.ImportPath == modulePath+"/internal/archtest" {
			continue
		}
		for _, imported := range pkg.Imports {
			switch imported {
			case "net", "net/http", "net/rpc", "net/smtp":
				if pkg.ImportPath == modulePath+"/internal/ipc" && imported == "net" {
					continue
				}
				if pkg.ImportPath == modulePath+"/internal/dashboard" && (imported == "net" || imported == "net/http") {
					continue
				}
				if pkg.ImportPath == modulePath+"/test/integration/wp09native" && (imported == "net" || imported == "net/http") {
					continue
				}
				t.Errorf("WP-00 production package %s imports network package %s", pkg.ImportPath, imported)
			}
		}
	}
}

// TestINV008ZeroOutboundNetwork gives the release invariant a stable named
// test. Runtime observation is performed by the independent gate; this source
// half proves production has no client/DNS surface outside local IPC and the
// loopback-only dashboard server packages.
func TestINV008ZeroOutboundNetwork(t *testing.T) {
	t.Parallel()

	for _, pkg := range listPackages(t) {
		if pkg.Standard || !strings.HasPrefix(pkg.ImportPath, modulePath+"/") || pkg.ImportPath == modulePath+"/internal/archtest" {
			continue
		}
		for _, imported := range pkg.Imports {
			switch imported {
			case "net", "net/http", "net/rpc", "net/smtp":
				localIPC := pkg.ImportPath == modulePath+"/internal/ipc" && imported == "net"
				loopbackServer := pkg.ImportPath == modulePath+"/internal/dashboard" && (imported == "net" || imported == "net/http")
				nativeHarness := pkg.ImportPath == modulePath+"/test/integration/wp09native" && (imported == "net" || imported == "net/http")
				if !localIPC && !loopbackServer && !nativeHarness {
					t.Errorf("outbound-capable import surface: %s -> %s", pkg.ImportPath, imported)
				}
			}
		}
	}

	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate architecture test source")
	}
	repositoryRoot := filepath.Clean(filepath.Join(filepath.Dir(filename), "..", ".."))
	prohibited := []string{"http.Client", "http.Get(", "http.Post(", "http.NewRequest(", "http.Transport", "net.Dial(", "net.Dialer", "net.Lookup", "net.Resolve", "net.Resolver"}
	err := filepath.WalkDir(repositoryRoot, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if entry.Name() == ".git" || entry.Name() == "artifacts" || entry.Name() == "dist" || path == filepath.Join(repositoryRoot, "test") {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) != ".go" || strings.HasSuffix(path, "_test.go") || strings.Contains(path, filepath.Join("internal", "ipc")) {
			return nil
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		for _, tokenText := range prohibited {
			if strings.Contains(string(data), tokenText) {
				t.Errorf("outbound client/DNS token %q in %s", tokenText, path)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestDashboardProductionHasNoNetworkClientPath(t *testing.T) {
	t.Parallel()
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate architecture test source")
	}
	dashboardRoot := filepath.Join(filepath.Dir(filename), "..", "dashboard")
	prohibited := []string{"http.Client", "http.Get(", "http.Post(", "http.NewRequest(", "http.Transport", "net.Dial(", "net.Dialer", "net.Lookup", "net.Resolve"}
	err := filepath.WalkDir(dashboardRoot, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || filepath.Ext(path) != ".go" || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		for _, token := range prohibited {
			if strings.Contains(string(data), token) {
				t.Errorf("dashboard production network client token %q in %s", token, path)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCorePolicyRedactHaveNoInfrastructureImports(t *testing.T) {
	t.Parallel()
	for _, pkg := range listPackages(t) {
		if pkg.ImportPath != modulePath+"/internal/core" &&
			pkg.ImportPath != modulePath+"/internal/policy" &&
			pkg.ImportPath != modulePath+"/internal/redact" {
			continue
		}
		for _, imported := range pkg.Imports {
			for _, prohibited := range []string{
				modulePath + "/internal/adapter",
				modulePath + "/internal/evidence",
				modulePath + "/internal/secret",
				modulePath + "/internal/ipc",
				modulePath + "/internal/dashboard",
				"database/sql", "net", "net/http", "net/rpc", "net/smtp",
			} {
				if imported == prohibited || strings.HasPrefix(imported, prohibited+"/") {
					t.Errorf("infrastructure import edge: %s -> %s", pkg.ImportPath, imported)
				}
			}
		}
	}
}

func TestNativeKeychainHasNoProductionCLIFallback(t *testing.T) {
	t.Parallel()

	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate architecture test source")
	}
	repositoryRoot := filepath.Clean(filepath.Join(filepath.Dir(filename), "..", ".."))
	var productionFiles []string
	err := filepath.WalkDir(repositoryRoot, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if entry.Name() == ".git" || entry.Name() == "artifacts" {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) == ".go" && !strings.HasSuffix(path, "_test.go") && !strings.Contains(path, string(filepath.Separator)+"internal"+string(filepath.Separator)+"archtest"+string(filepath.Separator)) {
			productionFiles = append(productionFiles, path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	prohibited := []string{"With" + "SecurityCLI", "/usr/bin/" + "security"}
	for _, path := range productionFiles {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, token := range prohibited {
			if strings.Contains(string(data), token) {
				t.Errorf("prohibited native-keychain fallback token in production file %s", path)
			}
		}
	}
}

func TestNativeKeychainConstructorIsOptionFree(t *testing.T) {
	t.Parallel()

	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate architecture test source")
	}
	repositoryRoot := filepath.Clean(filepath.Join(filepath.Dir(filename), "..", ".."))
	fileSet := token.NewFileSet()
	parsed, err := parser.ParseFile(fileSet, filepath.Join(repositoryRoot, "internal", "secret", "store.go"), nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	constructorCalls := 0
	prohibitedOption := "With" + "SecurityCLI"
	ast.Inspect(parsed, func(node ast.Node) bool {
		selector, ok := node.(*ast.SelectorExpr)
		if ok && selector.Sel.Name == prohibitedOption {
			t.Error("native keychain CLI option selected")
		}
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		called, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		packageName, packageOK := called.X.(*ast.Ident)
		if ok && packageOK && packageName.Name == "keychain" && called.Sel.Name == "New" {
			constructorCalls++
			if len(call.Args) != 0 {
				t.Error("native keychain constructor has options")
			}
		}
		return true
	})
	if constructorCalls != 1 {
		t.Fatalf("native keychain constructor calls = %d, want 1", constructorCalls)
	}
}

func listPackages(t *testing.T) []listedPackage {
	t.Helper()

	packageListOnce.Do(func() {
		_, filename, _, ok := runtime.Caller(0)
		if !ok {
			packageListErr = errors.New("locate architecture test source")
			return
		}
		repositoryRoot := filepath.Clean(filepath.Join(filepath.Dir(filename), "..", ".."))
		command := exec.Command("go", "list", "-json", "-deps", "./cmd/...", "./internal/...", "./test/...")
		command.Dir = repositoryRoot
		output, err := command.Output()
		if err != nil {
			packageListErr = err
			var exitErr *exec.ExitError
			if errors.As(err, &exitErr) {
				packageListStderr = strings.TrimSpace(string(exitErr.Stderr))
			}
			return
		}

		decoder := json.NewDecoder(strings.NewReader(string(output)))
		for {
			var pkg listedPackage
			err = decoder.Decode(&pkg)
			if err == io.EOF {
				break
			}
			if err != nil {
				packageListErr = err
				return
			}
			packageList = append(packageList, pkg)
		}
	})
	if packageListErr != nil {
		if packageListStderr != "" {
			t.Fatalf("go list -json -deps source packages: %v: %s", packageListErr, packageListStderr)
		}
		t.Fatalf("go list -json -deps source packages: %v", packageListErr)
	}
	return slices.Clone(packageList)
}
