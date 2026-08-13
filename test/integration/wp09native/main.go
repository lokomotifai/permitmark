package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/lokomotifai/permitmark/internal/app"
	"github.com/lokomotifai/permitmark/internal/execbroker"
	"github.com/lokomotifai/permitmark/internal/platform"
	"github.com/lokomotifai/permitmark/internal/secret"
)

type verification struct {
	ChainID       string `json:"chain_id"`
	FinalSequence uint64 `json:"final_sequence"`
	AnchorMatch   bool   `json:"anchor_match"`
}

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "__fixture-output":
			if len(os.Args) != 3 {
				os.Exit(91)
			}
			_, _ = os.Stdout.WriteString(os.Args[2])
			return
		case "--native-harness":
			if err := runHarness(); err != nil {
				_, _ = fmt.Fprintf(os.Stderr, "wp09-native: %v\n", err)
				os.Exit(1)
			}
			return
		}
	}
	os.Exit(app.Run(os.Args[1:], os.Stdout, os.Stderr))
}

func runHarness() error {
	root, createErr := os.MkdirTemp("", "permitmark-wp09-native.")
	if createErr != nil {
		return createErr
	}
	defer func() { _ = os.RemoveAll(root) }()
	if chmodErr := os.Chmod(root, 0o700); chmodErr != nil {
		return chmodErr
	}
	project := filepath.Join(root, "project")
	if mkdirErr := os.MkdirAll(filepath.Join(project, ".permitmark"), 0o700); mkdirErr != nil {
		return mkdirErr
	}
	paths, pathsErr := platform.ProductionPaths()
	if pathsErr != nil {
		return pathsErr
	}
	if _, stateErr := os.Lstat(paths.StateRoot); !errors.Is(stateErr, os.ErrNotExist) {
		return errors.New("production PermitMark state already exists; native harness refused to modify it")
	}
	if mkdirStateErr := os.MkdirAll(paths.StateRoot, 0o700); mkdirStateErr != nil {
		return mkdirStateErr
	}
	defer func() { _ = os.RemoveAll(paths.StateRoot) }()
	if markerErr := os.WriteFile(filepath.Join(paths.StateRoot, ".wp09-native-owner"), []byte("isolated synthetic gate\n"), 0o600); markerErr != nil {
		return markerErr
	}
	executable, executableErr := os.Executable()
	if executableErr != nil {
		return executableErr
	}
	executable, executableErr = filepath.EvalSymlinks(executable)
	if executableErr != nil {
		return executableErr
	}
	name, value, fixtureErr := fixture()
	if fixtureErr != nil {
		return fixtureErr
	}
	defer secret.Zero(value)
	commandGlob := "*{{pm:" + name + "}}*"
	policy := fmt.Sprintf("version: 1\ndefault: deny\nrules:\n  - id: dashboard-native\n    command: '%s'\n    secrets:\n      - %s\n    decision: allow\n    reason: Allow the isolated dashboard fixture.\n", commandGlob, name)
	if policyErr := os.WriteFile(filepath.Join(project, ".permitmark", "policy.yaml"), []byte(policy), 0o600); policyErr != nil {
		return policyErr
	}
	run := func(input []byte, arguments ...string) ([]byte, []byte, int, error) {
		command := exec.Command(executable, arguments...)
		command.Dir, command.Env, command.Stdin = project, os.Environ(), bytes.NewReader(input)
		var stdout, stderr bytes.Buffer
		command.Stdout, command.Stderr = &stdout, &stderr
		runErr := command.Run()
		code := 0
		if runErr != nil {
			var exit *exec.ExitError
			if !errors.As(runErr, &exit) {
				return stdout.Bytes(), stderr.Bytes(), -1, runErr
			}
			code = exit.ExitCode()
		}
		return stdout.Bytes(), stderr.Bytes(), code, nil
	}
	var chainID string
	manager := secret.NewNative(paths.Catalog)
	defer func() {
		client := execbroker.NewClient(paths.Socket)
		if health, healthErr := client.HealthStatus(context.Background()); healthErr == nil {
			_ = stopBroker(client, health.PID)
		}
		_ = manager.Delete(context.Background(), name)
		if chainID != "" {
			_ = manager.DeleteIdentity(context.Background(), chainID)
		}
	}()
	stdout, stderr, code, commandErr := run(nil, "init")
	if commandErr != nil || code != 0 || len(stderr) != 0 || !bytes.Contains(stdout, []byte("permitmark: initialized")) {
		return fmt.Errorf("init code=%d stderr=%q err=%v", code, stderr, commandErr)
	}
	initial, verifyErr := verify(run)
	if verifyErr != nil || initial.FinalSequence != 0 || !initial.AnchorMatch {
		return fmt.Errorf("initial verify=%+v err=%v", initial, verifyErr)
	}
	chainID = initial.ChainID
	_, stderr, code, commandErr = run(append(append([]byte(nil), value...), '\n'), "set", name)
	if commandErr != nil || code != 0 || len(stderr) != 0 {
		return fmt.Errorf("set code=%d stderr=%q err=%v", code, stderr, commandErr)
	}
	stdout, stderr, code, commandErr = run(nil, "run", "--", executable, "__fixture-output", "{{pm:"+name+"}}")
	if commandErr != nil || code != 0 || len(stderr) != 0 || string(stdout) != "[PERMITMARK_REDACTED:"+name+"]" {
		return fmt.Errorf("run code=%d stdout=%q stderr=%q err=%v", code, stdout, stderr, commandErr)
	}
	port, portErr := freePort()
	if portErr != nil {
		return portErr
	}
	stdout, stderr, code, commandErr = run(nil, "dashboard", "--port", strconv.Itoa(port))
	if commandErr != nil || code != 0 || len(stderr) != 0 || !bytes.Contains(stdout, []byte("ready: true")) {
		return fmt.Errorf("dashboard code=%d stdout=%q stderr=%q err=%v", code, stdout, stderr, commandErr)
	}
	url := strings.SplitN(string(stdout), "\n", 2)[0]
	if url != "http://127.0.0.1:"+strconv.Itoa(port)+"/" {
		return fmt.Errorf("unexpected URL %q", url)
	}
	client := execbroker.NewClient(paths.Socket)
	health, healthErr := client.HealthStatus(context.Background())
	if healthErr != nil {
		return healthErr
	}
	if socketErr := observeSockets(health.PID, port); socketErr != nil {
		return socketErr
	}
	responses, routesErr := observeRoutes(url, port)
	if routesErr != nil {
		return routesErr
	}
	if scanErr := scanRepresentations(responses, value, []byte(commandGlob)); scanErr != nil {
		return scanErr
	}
	var integrity struct {
		Valid         bool   `json:"valid"`
		FinalSequence uint64 `json:"final_sequence"`
		AnchorMatch   bool   `json:"anchor_match"`
	}
	if decodeErr := json.Unmarshal(responses["/api/v1/integrity"], &integrity); decodeErr != nil || !integrity.Valid || !integrity.AnchorMatch || integrity.FinalSequence != 1 {
		return fmt.Errorf("integrity=%+v err=%v", integrity, decodeErr)
	}
	var decisions struct {
		Decisions []struct {
			SecretName string `json:"secret_name"`
			Decision   string `json:"decision"`
		} `json:"decisions"`
	}
	if decodeErr := json.Unmarshal(responses["/api/v1/decisions?limit=1"], &decisions); decodeErr != nil || len(decisions.Decisions) != 1 || decisions.Decisions[0].SecretName != name || decisions.Decisions[0].Decision != "allow" {
		return fmt.Errorf("decisions=%+v err=%v", decisions, decodeErr)
	}
	secondPort, portErr := freePort()
	if portErr != nil {
		return portErr
	}
	_, stderr, code, commandErr = run(nil, "dashboard", "--port", strconv.Itoa(secondPort))
	if commandErr != nil || code != 2 || !bytes.Contains(stderr, []byte("different settings")) {
		return fmt.Errorf("port conflict code=%d stderr=%q err=%v", code, stderr, commandErr)
	}
	finalVerification, verifyErr := verify(run)
	if verifyErr != nil || finalVerification.FinalSequence != 1 || finalVerification.ChainID != chainID || !finalVerification.AnchorMatch {
		return fmt.Errorf("final verify=%+v err=%v", finalVerification, verifyErr)
	}
	if err := stopBroker(client, health.PID); err != nil {
		return err
	}
	if err := manager.Delete(context.Background(), name); err != nil {
		return err
	}
	if err := manager.DeleteIdentity(context.Background(), chainID); err != nil {
		return err
	}
	if _, err := manager.Get(context.Background(), name); !errors.Is(err, secret.ErrNotFound) {
		return errors.New("managed fixture remained in keychain")
	}
	if _, err := manager.ReadAnchor(context.Background(), chainID); !errors.Is(err, secret.ErrNotFound) {
		return errors.New("anchor remained in keychain")
	}
	if _, err := manager.PublicKey(context.Background(), chainID); !errors.Is(err, secret.ErrNotFound) {
		return errors.New("signing seed remained in keychain")
	}
	_, _ = fmt.Fprintf(os.Stdout, "WP-09 native dashboard PASS url=%s sequence=1 loopback=tcp4 routes=9 writes=405 host_origin=blocked artifact_scan=0 keychain_cleanup=PASS\n", url)
	return nil
}

func observeSockets(pid, port int) error {
	output, err := exec.Command("/usr/sbin/lsof", "-nP", "-a", "-p", strconv.Itoa(pid), "-iTCP").CombinedOutput()
	if err != nil {
		return fmt.Errorf("lsof TCP observation: %w: %s", err, output)
	}
	want := "TCP 127.0.0.1:" + strconv.Itoa(port) + " (LISTEN)"
	found := false
	for _, line := range strings.Split(string(output), "\n") {
		if strings.Contains(line, " TCP ") {
			if !strings.Contains(line, want) {
				return fmt.Errorf("unexpected broker TCP socket: %s", line)
			}
			found = true
		}
	}
	if !found {
		return fmt.Errorf("loopback listener absent from lsof: %s", output)
	}
	return nil
}

func observeRoutes(url string, port int) (map[string][]byte, error) {
	client := &http.Client{Timeout: 3 * time.Second}
	routes := []string{"/", "/app.css", "/app.js", "/healthz", "/readyz", "/api/v1/status", "/api/v1/policy", "/api/v1/decisions?limit=1", "/api/v1/integrity"}
	responses := make(map[string][]byte, len(routes))
	for _, route := range routes {
		response, err := client.Get(strings.TrimSuffix(url, "/") + route)
		if err != nil {
			return nil, err
		}
		body, readErr := io.ReadAll(io.LimitReader(response.Body, 1<<20+1))
		_ = response.Body.Close()
		if readErr != nil || response.StatusCode != http.StatusOK || len(body) > 1<<20 {
			return nil, fmt.Errorf("GET %s status=%d read=%v", route, response.StatusCode, readErr)
		}
		responses[route] = body
	}
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		request, _ := http.NewRequest(method, url+"api/v1/status", nil)
		response, err := client.Do(request)
		if err != nil {
			return nil, err
		}
		_ = response.Body.Close()
		if response.StatusCode != http.StatusMethodNotAllowed {
			return nil, fmt.Errorf("%s status=%d", method, response.StatusCode)
		}
	}
	for _, foreign := range []struct{ host, origin string }{{host: "foreign.example:" + strconv.Itoa(port)}, {host: "127.0.0.1:" + strconv.Itoa(port), origin: "https://foreign.example"}} {
		request, _ := http.NewRequest(http.MethodGet, url+"healthz", nil)
		request.Host = foreign.host
		request.Header.Set("Origin", foreign.origin)
		response, err := client.Do(request)
		if err != nil {
			return nil, err
		}
		_ = response.Body.Close()
		if response.StatusCode != http.StatusForbidden {
			return nil, fmt.Errorf("foreign authority accepted: %+v", foreign)
		}
	}
	return responses, nil
}

func scanRepresentations(responses map[string][]byte, value, command []byte) error {
	representations := [][]byte{value, []byte(base64.StdEncoding.EncodeToString(value)), []byte(base64.RawStdEncoding.EncodeToString(value)), []byte(base64.URLEncoding.EncodeToString(value)), []byte(base64.RawURLEncoding.EncodeToString(value)), command}
	for route, body := range responses {
		for _, representation := range representations {
			if bytes.Contains(body, representation) {
				return fmt.Errorf("private fixture found in dashboard route %s", route)
			}
		}
	}
	return nil
}

func verify(run func([]byte, ...string) ([]byte, []byte, int, error)) (verification, error) {
	stdout, stderr, code, err := run(nil, "verify", "--json")
	if err != nil || code != 0 || len(stderr) != 0 {
		return verification{}, fmt.Errorf("verify code=%d stderr=%q err=%v", code, stderr, err)
	}
	var result verification
	if err := json.Unmarshal(stdout, &result); err != nil || result.ChainID == "" {
		return verification{}, errors.New("invalid verification result")
	}
	return result, nil
}

func freePort() (int, error) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	port := listener.Addr().(*net.TCPAddr).Port
	return port, listener.Close()
}

func stopBroker(client execbroker.Client, pid int) error {
	process, err := os.FindProcess(pid)
	if err != nil || process.Signal(os.Interrupt) != nil {
		return errors.New("broker signal failed")
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if client.Health(context.Background()) != nil {
			return nil
		}
		time.Sleep(25 * time.Millisecond)
	}
	return errors.New("broker did not stop")
}

func fixture() (string, []byte, error) {
	var random [12]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", nil, err
	}
	name := "WP09_NATIVE_" + strings.ToUpper(hex.EncodeToString(random[:4]))
	return name, []byte("WP09-NATIVE-" + hex.EncodeToString(random[:])), nil
}
