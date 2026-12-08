package taskbridge

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// mockBridgeServer is an in-process mock PLE taskbridge WebSocket server
// implementing read_file, write_file, exec, and http over any net.Conn (e.g. net.Pipe() or Unix socket).
type mockBridgeServer struct {
	mu    sync.Mutex
	files map[string][]byte

	execHandler func(argv []string, timeoutMS int) bridgeResponse
	httpHandler func(port int, method, path string, headers map[string]string, body string) bridgeResponse
}

func newMockBridgeServer() *mockBridgeServer {
	return &mockBridgeServer{
		files: map[string][]byte{},
	}
}

func (m *mockBridgeServer) serveConn(conn net.Conn) {
	defer func() { _ = conn.Close() }()
	ws, err := serverHandshake(conn, MaxWireFrameBytes)
	if err != nil {
		return
	}
	for {
		raw, err := ws.readMessage(context.Background())
		if err != nil {
			return
		}
		var req bridgeRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			resp, _ := json.Marshal(bridgeResponse{OK: false, Error: "invalid json"})
			_ = ws.writeFrame(context.Background(), wsOpText, resp)
			continue
		}
		resp := m.handle(req)
		resp.ID = req.ID
		out, _ := json.Marshal(resp)
		if err := ws.writeFrame(context.Background(), wsOpText, out); err != nil {
			return
		}
	}
}

func (m *mockBridgeServer) handle(req bridgeRequest) bridgeResponse {
	switch req.Type {
	case "read_file":
		m.mu.Lock()
		data, ok := m.files[req.Path]
		m.mu.Unlock()
		if !ok {
			return bridgeResponse{OK: false, Error: fmt.Sprintf("file not found: %s", req.Path)}
		}
		return bridgeResponse{
			OK:      true,
			DataB64: base64.StdEncoding.EncodeToString(data),
		}
	case "write_file":
		data, err := base64.StdEncoding.DecodeString(req.DataB64)
		if err != nil {
			return bridgeResponse{OK: false, Error: "bad base64"}
		}
		m.mu.Lock()
		m.files[req.Path] = data
		m.mu.Unlock()
		sum := sha256.Sum256(data)
		return bridgeResponse{
			OK:     true,
			Bytes:  len(data),
			SHA256: "sha256:" + hex.EncodeToString(sum[:]),
		}
	case "exec":
		if m.execHandler != nil {
			return m.execHandler(req.Argv, req.TimeoutMS)
		}
		zero := 0
		sz := int64(5)
		return bridgeResponse{
			OK:       true,
			ExitCode: &zero,
			Stdout:   "exec:" + strings.Join(req.Argv, " "),
			Stderr:   "",
			WorktreeDelta: &RemoteDelta{
				Changes: []RemoteChange{{Path: "output/result.txt", Op: "create", Size: &sz, SHA256: "sha256:abc"}},
				Total:   1,
				Basis:   "taskbridge",
			},
		}
	case "http":
		if m.httpHandler != nil {
			return m.httpHandler(req.Port, req.Method, req.Path, req.Headers, req.Body)
		}
		return bridgeResponse{
			OK:      true,
			Status:  200,
			Headers: map[string]string{"Content-Type": "application/json"},
			Body:    fmt.Sprintf(`{"port":%d,"method":%q,"path":%q,"echo":%q}`, req.Port, req.Method, req.Path, req.Body),
		}
	default:
		return bridgeResponse{OK: false, Error: "unsupported type " + req.Type}
	}
}

func dialPipeMock(m *mockBridgeServer) func(context.Context) (net.Conn, error) {
	return func(context.Context) (net.Conn, error) {
		c1, c2 := net.Pipe()
		go m.serveConn(c2)
		return c1, nil
	}
}

func TestValidateEndpoint(t *testing.T) {
	valid := []string{
		"ws://127.0.0.1:8765/bridge",
		"ws://127.0.0.1:8765",
		"ws://[::1]:9000/ws",
		"unix:///tmp/ple-taskbridge.sock",
		"unix:///tmp/sub/bridge.sock",
	}
	for _, ep := range valid {
		if _, err := ValidateEndpoint(ep); err != nil {
			t.Errorf("ValidateEndpoint(%q) unexpectedly failed: %v", ep, err)
		}
	}

	invalid := []string{
		"",
		"http://127.0.0.1:8765/bridge",
		"wss://127.0.0.1:8765/bridge",
		"ws://localhost:8765/bridge",       // hostname refused (loopback IP only)
		"ws://192.168.1.10:8765/bridge",    // non-loopback
		"ws://0.0.0.0:8765/bridge",         // wildcard
		"ws://127.0.0.1/bridge",            // missing port
		"ws://127.0.0.1:0/bridge",          // port 0
		"ws://user@127.0.0.1:8765/bridge",  // userinfo
		"unix:///var/run/docker.sock",      // outside /tmp/
		"unix:///tmp/../etc/passwd",        // traversal
		"unix:///tmp/",                     // empty socket name
		"unix://localhost/tmp/bridge.sock", // host in unix URL
	}
	for _, ep := range invalid {
		if got, err := ValidateEndpoint(ep); err == nil {
			t.Errorf("ValidateEndpoint(%q) unexpectedly succeeded: %+v", ep, got)
		}
	}
}

func TestClientReadWriteFileAndCaps(t *testing.T) {
	mock := newMockBridgeServer()
	mock.files["environment/spec.txt"] = []byte("bridge-content-42")
	mock.files["secret/token.txt"] = []byte("top-secret")

	c, err := NewClient(Config{
		DenyRead: []string{"secret/**", "*.secret"},
		Dial:     dialPipeMock(mock),
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()

	ctx := context.Background()

	// ReadFile success.
	got, err := c.ReadFile(ctx, "environment/spec.txt")
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if string(got) != "bridge-content-42" {
		t.Fatalf("ReadFile = %q, want bridge-content-42", got)
	}

	// ReadFile refuses deny_read, .., and absolute paths.
	for _, bad := range []string{"secret/token.txt", "foo.secret", "../etc/passwd", "a/../b", "/etc/passwd", ""} {
		if _, err := c.ReadFile(ctx, bad); err == nil {
			t.Errorf("ReadFile(%q) unexpectedly succeeded", bad)
		}
	}

	// WriteFile success + round-trip read.
	payload := []byte("deliverable-bytes")
	if err := c.WriteFile(ctx, "output/result.bin", payload); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	back, err := c.ReadFile(ctx, "output/result.bin")
	if err != nil || !bytes.Equal(back, payload) {
		t.Fatalf("ReadFile after WriteFile = %q, err=%v", back, err)
	}

	// WriteFile refuses .., absolute paths, and >10 MiB payload.
	for _, bad := range []string{"../escape.txt", "/tmp/abs.txt", ""} {
		if err := c.WriteFile(ctx, bad, []byte("x")); err == nil {
			t.Errorf("WriteFile(%q) unexpectedly succeeded", bad)
		}
	}
	oversized := make([]byte, MaxFrameBytes+1)
	if err := c.WriteFile(ctx, "output/huge.bin", oversized); err == nil || !strings.Contains(err.Error(), "10 MiB") {
		t.Fatalf("WriteFile(>10MiB) = %v, want 10 MiB cap error", err)
	}

	// ReadFile refuses >10 MiB decoded payload.
	mock.files["output/huge_read.bin"] = make([]byte, MaxFrameBytes+1)
	if _, err := c.ReadFile(ctx, "output/huge_read.bin"); err == nil {
		t.Fatalf("ReadFile(>10MiB) unexpectedly succeeded")
	}
}

func TestClientExecAndHTTP(t *testing.T) {
	mock := newMockBridgeServer()
	c, err := NewClient(Config{
		AllowedPorts:   []int{8001, 8002},
		MaxOutputBytes: 16,
		Dial:           dialPipeMock(mock),
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()

	ctx := context.Background()

	// Exec returns bounded output + sha256 + remote delta.
	res, err := c.Exec(ctx, []string{".venv/bin/python", "work/emit.py", "--out", "output/a.xlsx"}, 5000)
	if err != nil {
		t.Fatalf("Exec: %v", err)
	}
	if res.ExitCode == nil || *res.ExitCode != 0 {
		t.Fatalf("ExitCode = %v, want 0", res.ExitCode)
	}
	if !res.StdoutTruncated || len(res.Stdout) != 16 {
		t.Fatalf("expected truncated stdout len 16, got trunc=%v len=%d (%q)", res.StdoutTruncated, len(res.Stdout), res.Stdout)
	}
	if !strings.HasPrefix(res.StdoutSHA256, "sha256:") || !strings.HasPrefix(res.StderrSHA256, "sha256:") {
		t.Fatalf("missing sha256 digests: out=%q err=%q", res.StdoutSHA256, res.StderrSHA256)
	}
	if res.WorktreeDelta == nil || res.WorktreeDelta.Total != 1 || res.WorktreeDelta.Changes[0].Path != "output/result.txt" {
		t.Fatalf("unexpected WorktreeDelta: %+v", res.WorktreeDelta)
	}

	// HTTP allowed port succeeds.
	hres, err := c.HTTP(ctx, 8001, "POST", "/mcp/call", map[string]string{"Accept": "application/json"}, `{"tool":"list"}`)
	if err != nil {
		t.Fatalf("HTTP(8001): %v", err)
	}
	if hres.Status != 200 || !strings.Contains(hres.Body, `"port":8001`) {
		t.Fatalf("unexpected HTTP result: %+v", hres)
	}
	if !strings.HasPrefix(hres.BodySHA256, "sha256:") {
		t.Fatalf("missing body sha256: %q", hres.BodySHA256)
	}

	// HTTP disallowed port, disallowed method, and bad paths are refused locally.
	if _, err := c.HTTP(ctx, 9999, "GET", "/health", nil, ""); err == nil || !strings.Contains(err.Error(), "not in allowed ports") {
		t.Fatalf("HTTP(disallowed port) = %v, want allowed ports refusal", err)
	}
	if _, err := c.HTTP(ctx, 8001, "CONNECT", "/health", nil, ""); err == nil || !strings.Contains(err.Error(), "not allowed") {
		t.Fatalf("HTTP(CONNECT) = %v, want method refusal", err)
	}
	for _, badPath := range []string{"", "no-leading-slash", "//evil.com/x", "/a/../b", "/x\r\nInject: 1"} {
		if _, err := c.HTTP(ctx, 8001, "GET", badPath, nil, ""); err == nil {
			t.Errorf("HTTP(badPath=%q) unexpectedly succeeded", badPath)
		}
	}
}

func TestClientUnixSocketTransport(t *testing.T) {
	// Create a short Unix socket under /tmp to exercise real unix:///tmp/... dialing.
	dir, err := os.MkdirTemp("/tmp", "tb-test-*")
	if err != nil {
		t.Skipf("cannot create /tmp dir: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	sockPath := filepath.Join(dir, "bridge.sock")

	ln, err := net.Listen("unix", sockPath)
	if err != nil {
		t.Skipf("cannot listen on unix socket in this environment: %v", err)
	}
	t.Cleanup(func() { _ = ln.Close() })

	mock := newMockBridgeServer()
	mock.files["environment/hello.txt"] = []byte("from-unix-socket")
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go mock.serveConn(conn)
		}
	}()

	c, err := NewClient(Config{
		Endpoint: "unix://" + sockPath,
	})
	if err != nil {
		t.Fatalf("NewClient(unix): %v", err)
	}
	defer func() { _ = c.Close() }()

	got, err := c.ReadFile(context.Background(), "environment/hello.txt")
	if err != nil {
		if strings.Contains(err.Error(), "operation not permitted") {
			t.Skipf("unix socket connect blocked by sandbox: %v", err)
		}
		t.Fatalf("ReadFile over unix socket: %v", err)
	}
	if string(got) != "from-unix-socket" {
		t.Fatalf("ReadFile = %q, want from-unix-socket", got)
	}
}
