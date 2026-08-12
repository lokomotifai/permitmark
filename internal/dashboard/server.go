package dashboard

import (
	"context"
	"embed"
	"encoding/json"
	"io/fs"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed assets/*
var assetFiles embed.FS

const contentSecurityPolicy = "default-src 'self'; script-src 'self'; style-src 'self'; connect-src 'self'; img-src 'self' data:; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'"

const maxResponseBytes = 1 << 20

type Config struct {
	Port     int
	Version  string
	Target   string
	Provider Provider
}

type Manager struct {
	mu       sync.Mutex
	server   *http.Server
	listener net.Listener
	port     int
	url      string
}

func (manager *Manager) Start(ctx context.Context, config Config) (string, error) {
	if manager == nil || config.Provider == nil || config.Port < 0 || config.Port > 65535 || config.Version == "" || config.Target == "" {
		return "", ErrInvalidConfig
	}
	if err := ctx.Err(); err != nil {
		return "", ErrInvalidConfig
	}
	manager.mu.Lock()
	defer manager.mu.Unlock()
	if manager.server != nil {
		if config.Port != 0 && config.Port != manager.port {
			return "", ErrPortConflict
		}
		return manager.url, nil
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:"+strconv.Itoa(config.Port))
	if err != nil {
		return "", ErrPortConflict
	}
	port := listener.Addr().(*net.TCPAddr).Port
	handler, err := newHandler(port, config)
	if err != nil {
		_ = listener.Close()
		return "", err
	}
	server := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 2 * time.Second,
		ReadTimeout:       3 * time.Second,
		WriteTimeout:      5 * time.Second,
		IdleTimeout:       30 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}
	manager.server, manager.listener, manager.port = server, listener, port
	manager.url = "http://127.0.0.1:" + strconv.Itoa(port) + "/"
	go func() {
		_ = server.Serve(listener)
	}()
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = manager.Shutdown(shutdown)
	}()
	return manager.url, nil
}

func (manager *Manager) Shutdown(ctx context.Context) error {
	if manager == nil {
		return nil
	}
	manager.mu.Lock()
	server := manager.server
	manager.server, manager.listener, manager.port, manager.url = nil, nil, 0, ""
	manager.mu.Unlock()
	if server == nil {
		return nil
	}
	return server.Shutdown(ctx)
}

func newHandler(port int, config Config) (http.Handler, error) {
	assets, err := fs.Sub(assetFiles, "assets")
	if err != nil {
		return nil, ErrInvalidConfig
	}
	return &handler{port: strconv.Itoa(port), version: config.Version, target: config.Target, provider: config.Provider, assets: assets}, nil
}

type handler struct {
	port     string
	version  string
	target   string
	provider Provider
	assets   fs.FS
}

func (handler *handler) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	setSecurityHeaders(writer.Header())
	if len(request.RequestURI) > 8<<10 {
		writeJSON(writer, request, http.StatusRequestURITooLong, map[string]any{"schema_version": SchemaVersion, "error": "request_too_large"})
		return
	}
	if !handler.validAuthority(request) {
		writeJSON(writer, request, http.StatusForbidden, map[string]any{"schema_version": SchemaVersion, "error": "forbidden"})
		return
	}
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		writer.Header().Set("Allow", "GET, HEAD")
		writeJSON(writer, request, http.StatusMethodNotAllowed, map[string]any{"schema_version": SchemaVersion, "error": "method_not_allowed"})
		return
	}
	if request.ContentLength > 0 || len(request.TransferEncoding) != 0 {
		writeJSON(writer, request, http.StatusRequestEntityTooLarge, map[string]any{"schema_version": SchemaVersion, "error": "request_too_large"})
		return
	}
	if request.URL.RawPath != "" {
		writeJSON(writer, request, http.StatusNotFound, map[string]any{"schema_version": SchemaVersion, "error": "not_found"})
		return
	}
	if request.URL.Path != "/api/v1/decisions" && request.URL.RawQuery != "" {
		writeJSON(writer, request, http.StatusBadRequest, map[string]any{"schema_version": SchemaVersion, "error": "invalid_query"})
		return
	}
	switch request.URL.Path {
	case "/", "/app.css", "/app.js":
		handler.serveAsset(writer, request)
	case "/healthz":
		writeJSON(writer, request, http.StatusOK, map[string]any{"schema_version": SchemaVersion, "status": "live", "version": handler.version, "target": handler.target})
	case "/readyz", "/api/v1/status", "/api/v1/policy", "/api/v1/integrity":
		handler.serveSnapshot(writer, request, 0)
	case "/api/v1/decisions":
		limit, ok := decisionLimit(request)
		if !ok {
			writeJSON(writer, request, http.StatusBadRequest, map[string]any{"schema_version": SchemaVersion, "error": "invalid_limit"})
			return
		}
		handler.serveSnapshot(writer, request, limit)
	default:
		writeJSON(writer, request, http.StatusNotFound, map[string]any{"schema_version": SchemaVersion, "error": "not_found"})
	}
}

func (handler *handler) validAuthority(request *http.Request) bool {
	allowed := request.Host == "127.0.0.1:"+handler.port || request.Host == "localhost:"+handler.port
	if !allowed {
		return false
	}
	origins := request.Header.Values("Origin")
	if len(origins) > 1 {
		return false
	}
	origin := ""
	if len(origins) == 1 {
		origin = origins[0]
	}
	return origin == "" || origin == "http://127.0.0.1:"+handler.port || origin == "http://localhost:"+handler.port
}

func decisionLimit(request *http.Request) (int, bool) {
	values := request.URL.Query()
	if len(values) == 0 {
		return DefaultDecisionLimit, request.URL.RawQuery == ""
	}
	limits, exists := values["limit"]
	if len(values) != 1 || !exists || len(limits) != 1 || limits[0] == "" || strings.HasPrefix(limits[0], "+") || strings.HasPrefix(limits[0], "0") {
		return 0, false
	}
	limit, err := strconv.Atoi(limits[0])
	return limit, err == nil && limit >= 1 && limit <= MaxDecisionLimit && request.URL.RawQuery == "limit="+strconv.Itoa(limit)
}

func (handler *handler) serveSnapshot(writer http.ResponseWriter, request *http.Request, limit int) {
	snapshotContext, cancel := context.WithTimeout(request.Context(), 3*time.Second)
	defer cancel()
	snapshot, err := handler.provider.Snapshot(snapshotContext, limit)
	if err != nil {
		status := http.StatusServiceUnavailable
		if request.URL.Path == "/readyz" {
			writeJSON(writer, request, status, map[string]any{"schema_version": SchemaVersion, "ready": false, "components": []Component{{Name: "dashboard_source", Status: "blocked", Code: "unavailable"}}, "policy_path": "", "policy_digest": "", "evidence_sequence": 0, "integrity": false})
		} else {
			writeJSON(writer, request, status, map[string]any{"schema_version": SchemaVersion, "error": "unavailable"})
		}
		return
	}
	switch request.URL.Path {
	case "/readyz":
		status := http.StatusOK
		if !snapshot.Ready {
			status = http.StatusServiceUnavailable
		}
		writeJSON(writer, request, status, map[string]any{"schema_version": SchemaVersion, "ready": snapshot.Ready, "components": snapshot.Components, "policy_path": snapshot.Policy.Path, "policy_digest": snapshot.Policy.Digest, "evidence_sequence": snapshot.Integrity.FinalSequence, "integrity": snapshot.Integrity.Valid})
	case "/api/v1/status":
		writeJSON(writer, request, http.StatusOK, map[string]any{"schema_version": SchemaVersion, "status": "live", "version": handler.version, "target": handler.target, "ready": snapshot.Ready, "components": snapshot.Components})
	case "/api/v1/policy":
		writeJSON(writer, request, http.StatusOK, snapshot.Policy)
	case "/api/v1/decisions":
		writeJSON(writer, request, http.StatusOK, map[string]any{"schema_version": SchemaVersion, "limit": limit, "decisions": snapshot.Decisions})
	case "/api/v1/integrity":
		writeJSON(writer, request, http.StatusOK, snapshot.Integrity)
	}
}

func (handler *handler) serveAsset(writer http.ResponseWriter, request *http.Request) {
	name := strings.TrimPrefix(request.URL.Path, "/")
	if name == "" {
		name = "index.html"
	}
	content, err := fs.ReadFile(handler.assets, name)
	if err != nil || len(content) > 256<<10 {
		writeJSON(writer, request, http.StatusNotFound, map[string]any{"schema_version": SchemaVersion, "error": "not_found"})
		return
	}
	switch name {
	case "index.html":
		writer.Header().Set("Content-Type", "text/html; charset=utf-8")
	case "app.css":
		writer.Header().Set("Content-Type", "text/css; charset=utf-8")
	case "app.js":
		writer.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	default:
		writeJSON(writer, request, http.StatusNotFound, map[string]any{"schema_version": SchemaVersion, "error": "not_found"})
		return
	}
	writer.Header().Set("Content-Length", strconv.Itoa(len(content)))
	writer.WriteHeader(http.StatusOK)
	if request.Method != http.MethodHead {
		_, _ = writer.Write(content)
	}
}

func setSecurityHeaders(header http.Header) {
	header.Set("Content-Security-Policy", contentSecurityPolicy)
	header.Set("Cache-Control", "no-store")
	header.Set("Referrer-Policy", "no-referrer")
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("X-Frame-Options", "DENY")
	header.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=()")
	header.Set("Cross-Origin-Resource-Policy", "same-origin")
	header.Set("Cross-Origin-Opener-Policy", "same-origin")
	header.Set("Cross-Origin-Embedder-Policy", "require-corp")
}

func writeJSON(writer http.ResponseWriter, request *http.Request, status int, value any) {
	encoded, err := json.Marshal(value)
	if err != nil || len(encoded) > maxResponseBytes {
		status, encoded = http.StatusServiceUnavailable, []byte(`{"schema_version":1,"error":"unavailable"}`)
	}
	encoded = append(encoded, '\n')
	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	writer.Header().Set("Content-Length", strconv.Itoa(len(encoded)))
	writer.WriteHeader(status)
	if request.Method != http.MethodHead {
		_, _ = writer.Write(encoded)
	}
}
