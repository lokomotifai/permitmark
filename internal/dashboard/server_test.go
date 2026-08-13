package dashboard

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

type staticProvider struct {
	snapshot Snapshot
	err      error
	limits   chan int
}

func (provider staticProvider) Snapshot(_ context.Context, limit int) (Snapshot, error) {
	if provider.limits != nil {
		provider.limits <- limit
	}
	return provider.snapshot, provider.err
}

func validSnapshot() Snapshot {
	return Snapshot{
		Ready:      true,
		Components: []Component{{Name: "policy", Status: "ready", Code: "ok"}},
		Policy:     Policy{Label: "open-source local policy", Path: "/tmp/project/.permitmark/policy.yaml", Digest: strings.Repeat("a", 64), SchemaVersion: 1, Default: "deny", Rules: []PolicyRule{{ID: "local-read", Decision: "allow", Secrets: []string{"API_TOKEN"}}}},
		Decisions:  []Decision{{Sequence: 1, Timestamp: "2026-08-12T10:00:00.000000000Z", PolicyRule: "local-read", SecretName: "API_TOKEN", Decision: "allow"}},
		Integrity:  Integrity{SchemaVersion: SchemaVersion, Valid: true, ChainID: "019a0000-0000-7000-8000-000000000001", RecordsChecked: 1, FinalSequence: 1, ChainHead: strings.Repeat("b", 64), AnchorMatch: true},
	}
}

func testHandler(t *testing.T, provider Provider) http.Handler {
	t.Helper()
	handler, err := newHandler(3219, Config{Port: 3219, Version: "test", Target: "test/test", Provider: provider})
	if err != nil {
		t.Fatal(err)
	}
	return handler
}

func request(handler http.Handler, method, target string) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(method, "http://127.0.0.1:3219"+target, nil)
	req.Host = "127.0.0.1:3219"
	handler.ServeHTTP(recorder, req)
	return recorder
}

func TestContractedRoutesAndSecurityHeaders(t *testing.T) {
	handler := testHandler(t, staticProvider{snapshot: validSnapshot()})
	for _, route := range []string{"/", "/app.css", "/app.js", "/healthz", "/readyz", "/api/v1/status", "/api/v1/policy", "/api/v1/decisions?limit=1", "/api/v1/integrity"} {
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			recorder := request(handler, method, route)
			if recorder.Code != http.StatusOK {
				t.Fatalf("%s %s: status %d body %s", method, route, recorder.Code, recorder.Body.String())
			}
			for _, name := range []string{"Content-Security-Policy", "Cache-Control", "Referrer-Policy", "X-Content-Type-Options", "X-Frame-Options", "Permissions-Policy", "Cross-Origin-Resource-Policy", "Cross-Origin-Opener-Policy", "Cross-Origin-Embedder-Policy"} {
				if recorder.Header().Get(name) == "" {
					t.Fatalf("%s %s: missing %s", method, route, name)
				}
			}
			if recorder.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("%s %s: unsafe cache policy", method, route)
			}
			wantContentType := "application/json"
			switch route {
			case "/":
				wantContentType = "text/html"
			case "/app.css":
				wantContentType = "text/css"
			case "/app.js":
				wantContentType = "text/javascript"
			}
			if !strings.HasPrefix(recorder.Header().Get("Content-Type"), wantContentType) {
				t.Fatalf("%s %s: content type %q", method, route, recorder.Header().Get("Content-Type"))
			}
			if method == http.MethodHead && recorder.Body.Len() != 0 {
				t.Fatalf("HEAD %s returned a body", route)
			}
		}
	}
}

func TestGETAndHEADOnlyAndBoundedRequest(t *testing.T) {
	handler := testHandler(t, staticProvider{snapshot: validSnapshot()})
	for _, route := range []string{"/", "/app.css", "/app.js", "/healthz", "/readyz", "/api/v1/status", "/api/v1/policy", "/api/v1/decisions?limit=1", "/api/v1/integrity"} {
		for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions, http.MethodConnect, http.MethodTrace} {
			recorder := request(handler, method, route)
			if recorder.Code != http.StatusMethodNotAllowed || recorder.Header().Get("Allow") != "GET, HEAD" {
				t.Fatalf("%s %s: got %d allow=%q", method, route, recorder.Code, recorder.Header().Get("Allow"))
			}
		}
	}
	get := request(handler, http.MethodGet, "/api/v1/status")
	head := request(handler, http.MethodHead, "/api/v1/status")
	if head.Code != get.Code || head.Body.Len() != 0 || head.Header().Get("Content-Length") != get.Header().Get("Content-Length") {
		t.Fatalf("HEAD contract mismatch")
	}
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3219/api/v1/status", strings.NewReader("x"))
	req.Host = "127.0.0.1:3219"
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("body accepted: %d", recorder.Code)
	}
}

func TestHostOriginQueryAndTraversalRejection(t *testing.T) {
	handler := testHandler(t, staticProvider{snapshot: validSnapshot()})
	for _, host := range []string{"example.test:3219", "127.0.0.1", "[::1]:3219", "0.0.0.0:3219"} {
		recorder := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3219/healthz", nil)
		req.Host = host
		handler.ServeHTTP(recorder, req)
		if recorder.Code != http.StatusForbidden {
			t.Fatalf("host %q accepted", host)
		}
	}
	for _, origin := range []string{"https://127.0.0.1:3219", "http://example.test", "null"} {
		recorder := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3219/healthz", nil)
		req.Host = "localhost:3219"
		req.Header.Set("Origin", origin)
		handler.ServeHTTP(recorder, req)
		if recorder.Code != http.StatusForbidden {
			t.Fatalf("origin %q accepted", origin)
		}
	}
	allowed := httptest.NewRecorder()
	allowedRequest := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3219/healthz", nil)
	allowedRequest.Host = "localhost:3219"
	allowedRequest.Header.Set("Origin", "http://localhost:3219")
	handler.ServeHTTP(allowed, allowedRequest)
	if allowed.Code != http.StatusOK {
		t.Fatalf("matching localhost origin rejected: %d", allowed.Code)
	}
	duplicateOrigin := httptest.NewRecorder()
	duplicateRequest := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3219/healthz", nil)
	duplicateRequest.Host = "127.0.0.1:3219"
	duplicateRequest.Header.Add("Origin", "http://127.0.0.1:3219")
	duplicateRequest.Header.Add("Origin", "https://foreign.example")
	handler.ServeHTTP(duplicateOrigin, duplicateRequest)
	if duplicateOrigin.Code != http.StatusForbidden {
		t.Fatalf("duplicate Origin accepted: %d", duplicateOrigin.Code)
	}
	for _, target := range []string{"/../policy.yaml", "/%2e%2e/policy.yaml", "/app%2ejs", "/api/v1/status?extra=1", "/api/v1/decisions?limit=0", "/api/v1/decisions?limit=101", "/api/v1/decisions?limit=01", "/api/v1/decisions?limit=1&limit=2", "/api/v1/decisions?other=1", "/api/v1/decisions?limit=1;other=2"} {
		if status := request(handler, http.MethodGet, target).Code; status != http.StatusBadRequest && status != http.StatusNotFound {
			t.Fatalf("target %q accepted with %d", target, status)
		}
	}
}

func TestProviderErrorsAreBounded(t *testing.T) {
	const backendMessage = "PRIVATE_NATIVE_BACKEND_DIAGNOSTIC"
	handler := testHandler(t, staticProvider{err: errors.New(backendMessage)})
	for _, route := range []string{"/readyz", "/api/v1/status", "/api/v1/policy", "/api/v1/decisions?limit=20", "/api/v1/integrity"} {
		recorder := request(handler, http.MethodGet, route)
		if recorder.Code != http.StatusServiceUnavailable || strings.Contains(recorder.Body.String(), backendMessage) {
			t.Fatalf("route=%s status=%d body=%s", route, recorder.Code, recorder.Body.String())
		}
	}
}

func TestJSONEscapesInjectionAndAssetsUseTextNodes(t *testing.T) {
	snapshot := validSnapshot()
	snapshot.Policy.Path = `</script><img src=x onerror=alert(1)>`
	snapshot.Policy.Rules[0].ID = `<svg onload=alert(1)>`
	handler := testHandler(t, staticProvider{snapshot: snapshot})
	recorder := request(handler, http.MethodGet, "/api/v1/policy")
	if strings.Contains(recorder.Body.String(), "</script>") || strings.Contains(recorder.Body.String(), "<svg") {
		t.Fatalf("unescaped JSON injection: %s", recorder.Body.String())
	}
	var decoded Policy
	if err := json.Unmarshal(recorder.Body.Bytes(), &decoded); err != nil || decoded.Path != snapshot.Policy.Path {
		t.Fatalf("escaped value did not round trip: %v", err)
	}
	javascript := request(handler, http.MethodGet, "/app.js").Body.String()
	for _, forbidden := range []string{"innerHTML", "outerHTML", "insertAdjacentHTML", "document.write", "WebSocket", "EventSource"} {
		if strings.Contains(javascript, forbidden) {
			t.Fatalf("asset contains %q", forbidden)
		}
	}
	if !strings.Contains(javascript, "textContent") {
		t.Fatal("asset does not use text nodes")
	}
}

func TestEmbeddedAssetsHaveNoRemoteOrMutatingSurface(t *testing.T) {
	entries, err := fs.ReadDir(assetFiles, "assets")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		content, err := assetFiles.ReadFile("assets/" + entry.Name())
		if err != nil {
			t.Fatal(err)
		}
		text := string(content)
		for _, forbidden := range []string{"http://", "https://", "ws://", "wss://", "WebSocket", "EventSource", "XMLHttpRequest", "sendBeacon", "analytics", "telemetry", "<form", "method=\"post\"", `method:"POST"`, `method:"PUT"`, `method:"PATCH"`, `method:"DELETE"`} {
			if strings.Contains(text, forbidden) {
				t.Fatalf("asset %s contains forbidden marker %q", entry.Name(), forbidden)
			}
		}
	}
}

func TestConcurrentReadRequestsRemainBounded(t *testing.T) {
	handler := testHandler(t, staticProvider{snapshot: validSnapshot()})
	var wait sync.WaitGroup
	for index := 0; index < 100; index++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			recorder := request(handler, http.MethodGet, "/api/v1/decisions?limit=1")
			if recorder.Code != http.StatusOK || recorder.Body.Len() > maxResponseBytes {
				t.Errorf("status=%d size=%d", recorder.Code, recorder.Body.Len())
			}
		}()
	}
	wait.Wait()
}

func TestRealListenerIsIPv4LoopbackAndShutsDown(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	manager := &Manager{}
	url, err := manager.Start(ctx, Config{Port: 0, Version: "test", Target: "test/test", Provider: staticProvider{snapshot: validSnapshot()}})
	if err != nil {
		t.Fatal(err)
	}
	manager.mu.Lock()
	address := manager.listener.Addr().(*net.TCPAddr)
	manager.mu.Unlock()
	if !address.IP.Equal(net.ParseIP("127.0.0.1")) || address.IP.To4() == nil {
		t.Fatalf("non-loopback listener: %s", address)
	}
	t.Logf("DASHBOARD-LISTENER address=%s family=tcp4", address)
	client := &http.Client{Timeout: 2 * time.Second}
	for _, route := range []string{"healthz", "readyz", "api/v1/status", "api/v1/policy", "api/v1/decisions?limit=1", "api/v1/integrity", "", "app.css", "app.js"} {
		response, getErr := client.Get(url + route)
		if getErr != nil {
			t.Fatal(getErr)
		}
		_, _ = io.Copy(io.Discard, response.Body)
		_ = response.Body.Close()
		if response.StatusCode != http.StatusOK {
			t.Fatalf("GET %s status %d", route, response.StatusCode)
		}
	}
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		req, requestErr := http.NewRequest(method, url+"api/v1/status", nil)
		if requestErr != nil {
			t.Fatal(requestErr)
		}
		response, requestErr := client.Do(req)
		if requestErr != nil {
			t.Fatal(requestErr)
		}
		_ = response.Body.Close()
		if response.StatusCode != http.StatusMethodNotAllowed {
			t.Fatalf("%s status %d", method, response.StatusCode)
		}
	}
	foreign, requestErr := http.NewRequest(http.MethodGet, url+"healthz", nil)
	if requestErr != nil {
		t.Fatal(requestErr)
	}
	foreign.Host = "foreign.example:3219"
	response, requestErr := client.Do(foreign)
	if requestErr != nil {
		t.Fatal(requestErr)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusForbidden {
		t.Fatalf("foreign host status %d", response.StatusCode)
	}
	cancel()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		manager.mu.Lock()
		stopped := manager.server == nil
		manager.mu.Unlock()
		if stopped {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("dashboard did not shut down")
}

func TestResponsesCannotContainProviderPrivateFields(t *testing.T) {
	const forbiddenValue = "WP09_PRIVATE_MANAGED_VALUE_7C1D4A"
	const forbiddenCommand = "publish --token {{secret.API_TOKEN}}"
	type privateProvider struct {
		value   string
		command string
		staticProvider
	}
	provider := privateProvider{value: forbiddenValue, command: forbiddenCommand, staticProvider: staticProvider{snapshot: validSnapshot()}}
	handler := testHandler(t, provider)
	var bodies strings.Builder
	for _, route := range []string{"/healthz", "/readyz", "/api/v1/status", "/api/v1/policy", "/api/v1/decisions?limit=100", "/api/v1/integrity", "/", "/app.css", "/app.js"} {
		bodies.WriteString(request(handler, http.MethodGet, route).Body.String())
	}
	if strings.Contains(bodies.String(), provider.value) || strings.Contains(bodies.String(), provider.command) {
		t.Fatal("private provider field reached dashboard response")
	}
}

func TestLockedKeychainAndMalformedDatabaseReadinessAreTyped(t *testing.T) {
	for _, component := range []Component{
		{Name: "evidence_anchor_signing", Status: "blocked", Code: "evidence"},
		{Name: "dashboard_evidence_readonly", Status: "blocked", Code: "unavailable"},
	} {
		snapshot := validSnapshot()
		snapshot.Ready, snapshot.Integrity.Valid = false, false
		snapshot.Components = []Component{component}
		handler := testHandler(t, staticProvider{snapshot: snapshot})
		recorder := request(handler, http.MethodGet, "/readyz")
		if recorder.Code != http.StatusServiceUnavailable || strings.Contains(recorder.Body.String(), "keychain") || strings.Contains(recorder.Body.String(), "sqlite") {
			t.Fatalf("component=%+v status=%d body=%s", component, recorder.Code, recorder.Body.String())
		}
		if !strings.Contains(recorder.Body.String(), component.Name) || !strings.Contains(recorder.Body.String(), component.Code) {
			t.Fatalf("typed state missing: %s", recorder.Body.String())
		}
	}
}

func TestManagerRejectsPortConflict(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	manager := &Manager{}
	first, err := manager.Start(ctx, Config{Port: 0, Version: "test", Target: "test/test", Provider: staticProvider{snapshot: validSnapshot()}})
	if err != nil {
		t.Fatal(err)
	}
	if first == "" {
		t.Fatal("empty first URL")
	}
	manager.mu.Lock()
	conflictPort := manager.port + 1
	if conflictPort > 65535 {
		conflictPort = manager.port - 1
	}
	manager.mu.Unlock()
	if _, err := manager.Start(ctx, Config{Port: conflictPort, Version: "test", Target: "test/test", Provider: staticProvider{snapshot: validSnapshot()}}); !errors.Is(err, ErrPortConflict) {
		t.Fatalf("conflict err=%v", err)
	}
}
