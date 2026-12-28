// Package ailworker runs a persistent, warm, zero-capability AILANG worker
// (`ailang serve-api --mcp --no-feedback-tool --verify-contracts`) over stdio
// JSON-RPC so Go host packages can execute pure Z3-verified `.ail` policy
// modules live in ~0.4–1ms per call with zero Go mirror duplication and zero
// cloud SDK imports.
package ailworker

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/sunholo-data/ailang-world/host/pins"
)

const (
	workerInitTimeout = 15 * time.Second
	workerCallTimeout = 10 * time.Second
	maxWorkerRespSize = 1 << 20 // 1 MiB
)

var (
	defaultBinMu sync.RWMutex
	defaultBin   string
)

// SetDefaultBin configures the pinned `ailang` binary path used by warm policy
// workers (called by daemon.New from cfg.AilangBin).
func SetDefaultBin(bin string) {
	defaultBinMu.Lock()
	defaultBin = strings.TrimSpace(bin)
	defaultBinMu.Unlock()
}

// ResolveAilangBin resolves the pinned `ailang` executable: configured default
// first, then AILANG_BIN, then ~/.pinned-ailang/(<interpreter release>/)?ailang, then PATH.
func ResolveAilangBin() (string, error) {
	defaultBinMu.RLock()
	cfg := defaultBin
	defaultBinMu.RUnlock()
	if cfg != "" {
		if isExecutable(cfg) {
			return cfg, nil
		}
		return "", fmt.Errorf("ailworker: configured ailang binary %q is not executable", cfg)
	}
	if env := strings.TrimSpace(os.Getenv("AILANG_BIN")); env != "" && isExecutable(env) {
		return env, nil
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		for _, rel := range []string{
			filepath.Join(".pinned-ailang", pins.ReleaseFor(pins.RoleInterpreter).Release, "ailang"),
			filepath.Join(".pinned-ailang-tools", pins.ReleaseFor(pins.RoleTool).Release, "ailang"),
			filepath.Join(".pinned-ailang", "ailang"),
			filepath.Join(".local", "bin", "ailang"),
		} {
			cand := filepath.Join(home, rel)
			if isExecutable(cand) {
				return cand, nil
			}
		}
	}
	for _, cand := range []string{"/opt/homebrew/bin/ailang", "/usr/local/bin/ailang"} {
		if isExecutable(cand) {
			return cand, nil
		}
	}
	if p, err := exec.LookPath("ailang"); err == nil && p != "" {
		return p, nil
	}
	return "", errors.New("ailworker: pinned ailang binary not found (set AILANG_BIN or install ~/.pinned-ailang/ailang)")
}

func isExecutable(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir() && info.Mode()&0o111 != 0
}

// Worker manages one warm, zero-capability `ailang serve-api --mcp` process
// serving a single embedded `.ail` module.
type Worker struct {
	ailangBin     string
	moduleRelPath string
	source        []byte

	mu      sync.Mutex
	cmd     *exec.Cmd
	stdin   io.WriteCloser
	reader  *bufio.Reader
	stderr  *syncBuffer
	tmpDir  string
	nextID  atomic.Int64
	started bool
}

// New creates a lazy warm worker for an embedded AILANG module (for example,
// moduleRelPath = "connector/secretpolicy.ail") using ResolveAilangBin.
// The process starts on the first Call and stays warm across calls.
func New(moduleRelPath string, source []byte) *Worker {
	return NewWithBin("", moduleRelPath, source)
}

// NewWithBin creates a lazy warm worker pinned to an explicit `ailang` binary
// path (falling back to ResolveAilangBin when ailangBin is empty).
func NewWithBin(ailangBin, moduleRelPath string, source []byte) *Worker {
	cp := make([]byte, len(source))
	copy(cp, source)
	return &Worker{
		ailangBin:     strings.TrimSpace(ailangBin),
		moduleRelPath: filepath.ToSlash(strings.TrimLeft(strings.TrimSpace(moduleRelPath), "/")),
		source:        cp,
	}
}

type rpcRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      int64  `json:"id"`
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      int64           `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

type mcpToolResult struct {
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	IsError bool `json:"isError"`
}

// Call invokes an exported pure AILANG function on the warm worker and returns
// its text-encoded result. Restarts the worker once automatically if the child
// process exited unexpectedly.
func (w *Worker) Call(ctx context.Context, fnName string, args map[string]any) (string, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if args == nil {
		args = map[string]any{}
	}

	out, err := w.callLocked(ctx, fnName, args)
	if err == nil {
		return out, nil
	}
	// If the warm process crashed or hit EOF, tear it down and retry once.
	if w.started && (errors.Is(err, io.EOF) || strings.Contains(err.Error(), "broken pipe")) {
		w.stopLocked()
		return w.callLocked(ctx, fnName, args)
	}
	return "", err
}

// CallBool invokes an exported AILANG function returning `bool`.
func (w *Worker) CallBool(ctx context.Context, fnName string, args map[string]any) (bool, error) {
	raw, err := w.Call(ctx, fnName, args)
	if err != nil {
		return false, err
	}
	switch strings.TrimSpace(raw) {
	case "true":
		return true, nil
	case "false":
		return false, nil
	default:
		return false, fmt.Errorf("ailworker: %s returned non-bool %q", fnName, raw)
	}
}

// CallJSONString invokes an exported AILANG function returning a JSON-encoded string
// and unmarshals the inner JSON payload into dst.
func (w *Worker) CallJSONString(ctx context.Context, fnName string, args map[string]any, dst any) error {
	raw, err := w.Call(ctx, fnName, args)
	if err != nil {
		return err
	}
	trimmed := strings.TrimSpace(raw)
	// AILANG string results come back JSON-quoted (e.g. "{\"ok\":true}").
	if strings.HasPrefix(trimmed, "\"") {
		var unquoted string
		if err := json.Unmarshal([]byte(trimmed), &unquoted); err != nil {
			return fmt.Errorf("ailworker: unquote %s result: %w", fnName, err)
		}
		trimmed = strings.TrimSpace(unquoted)
	}
	if err := json.Unmarshal([]byte(trimmed), dst); err != nil {
		return fmt.Errorf("ailworker: decode %s JSON %q: %w", fnName, trimmed, err)
	}
	return nil
}

// Close shuts down the warm AILANG worker and cleans up its temp directory.
func (w *Worker) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.stopLocked()
	return nil
}

func (w *Worker) callLocked(ctx context.Context, fnName string, args map[string]any) (string, error) {
	if !w.started {
		if err := w.startLocked(); err != nil {
			return "", err
		}
	}
	callCtx, cancel := context.WithTimeout(ctx, workerCallTimeout)
	defer cancel()

	id := w.nextID.Add(1)
	resp, err := w.roundTripLocked(callCtx, rpcRequest{
		JSONRPC: "2.0",
		ID:      id,
		Method:  "tools/call",
		Params: map[string]any{
			"name":      fnName,
			"arguments": args,
		},
	})
	if err != nil {
		return "", err
	}
	if resp.Error != nil {
		return "", fmt.Errorf("ailworker: %s rpc error %d: %s", fnName, resp.Error.Code, resp.Error.Message)
	}
	var res mcpToolResult
	if err := json.Unmarshal(resp.Result, &res); err != nil {
		return "", fmt.Errorf("ailworker: decode %s tool result: %w", fnName, err)
	}
	var text string
	for _, c := range res.Content {
		if c.Type == "text" {
			text = c.Text
			break
		}
	}
	if res.IsError {
		return "", fmt.Errorf("ailworker: %s error: %s", fnName, strings.TrimSpace(text))
	}
	return text, nil
}

// syncBuffer is the worker's stderr sink. os/exec's copier goroutine writes it
// until Wait returns, while a failed initialize reads it for the diagnostic.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buf.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buf.String()
}

func (w *Worker) startLocked() error {
	bin := w.ailangBin
	if bin != "" {
		if !isExecutable(bin) {
			return fmt.Errorf("ailworker: ailang binary %q is not executable", bin)
		}
	} else {
		var err error
		bin, err = ResolveAilangBin()
		if err != nil {
			return err
		}
	}
	tmpDir, err := os.MkdirTemp("", "ailang-policy-worker-*")
	if err != nil {
		return fmt.Errorf("ailworker: create temp dir: %w", err)
	}
	modPath := filepath.Join(tmpDir, filepath.FromSlash(w.moduleRelPath))
	if err := os.MkdirAll(filepath.Dir(modPath), 0o700); err != nil {
		_ = os.RemoveAll(tmpDir)
		return fmt.Errorf("ailworker: create module dir: %w", err)
	}
	if err := os.WriteFile(modPath, w.source, 0o600); err != nil {
		_ = os.RemoveAll(tmpDir)
		return fmt.Errorf("ailworker: write module source: %w", err)
	}

	cmd := exec.Command(bin,
		"serve-api",
		"--mcp",
		"--no-feedback-tool",
		"--verify-contracts",
		modPath,
	)
	cmd.Dir = tmpDir
	cmd.Env = []string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + tmpDir,
		"TMPDIR=" + tmpDir,
	}

	stdin, err := cmd.StdinPipe()
	if err != nil {
		_ = os.RemoveAll(tmpDir)
		return fmt.Errorf("ailworker: stdin pipe: %w", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		_ = stdin.Close()
		_ = os.RemoveAll(tmpDir)
		return fmt.Errorf("ailworker: stdout pipe: %w", err)
	}
	stderr := &syncBuffer{}
	cmd.Stderr = stderr

	if err := cmd.Start(); err != nil {
		_ = stdin.Close()
		_ = os.RemoveAll(tmpDir)
		return fmt.Errorf("ailworker: start %s: %w", bin, err)
	}

	w.cmd = cmd
	w.stdin = stdin
	w.reader = bufio.NewReaderSize(stdout, 64<<10)
	w.stderr = stderr
	w.tmpDir = tmpDir
	w.started = true

	initCtx, cancel := context.WithTimeout(context.Background(), workerInitTimeout)
	defer cancel()
	id := w.nextID.Add(1)
	resp, err := w.roundTripLocked(initCtx, rpcRequest{
		JSONRPC: "2.0",
		ID:      id,
		Method:  "initialize",
		Params: map[string]any{
			"protocolVersion": "2024-11-05",
			"capabilities":    map[string]any{},
			"clientInfo":      map[string]string{"name": "ailang-world-policy", "version": "1"},
		},
	})
	if err != nil {
		detail := strings.TrimSpace(w.stderr.String())
		w.stopLocked()
		if detail != "" {
			return fmt.Errorf("ailworker: initialize %s: %w (%s)", w.moduleRelPath, err, detail)
		}
		return fmt.Errorf("ailworker: initialize %s: %w", w.moduleRelPath, err)
	}
	if resp.Error != nil {
		msg := resp.Error.Message
		w.stopLocked()
		return fmt.Errorf("ailworker: initialize %s rpc error: %s", w.moduleRelPath, msg)
	}
	return nil
}

func (w *Worker) roundTripLocked(ctx context.Context, req rpcRequest) (*rpcResponse, error) {
	payload, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	payload = append(payload, '\n')
	if _, err := w.stdin.Write(payload); err != nil {
		return nil, err
	}

	type readResult struct {
		resp *rpcResponse
		err  error
	}
	ch := make(chan readResult, 1)
	go func() {
		for {
			line, err := w.reader.ReadBytes('\n')
			if err != nil {
				ch <- readResult{err: err}
				return
			}
			if len(line) > maxWorkerRespSize {
				ch <- readResult{err: fmt.Errorf("ailworker: response exceeded %d bytes", maxWorkerRespSize)}
				return
			}
			trimmed := bytes.TrimSpace(line)
			if len(trimmed) == 0 || trimmed[0] != '{' {
				continue
			}
			var resp rpcResponse
			if err := json.Unmarshal(trimmed, &resp); err != nil {
				continue
			}
			if resp.ID == req.ID {
				ch <- readResult{resp: &resp}
				return
			}
		}
	}()

	select {
	case <-ctx.Done():
		w.stopLocked()
		return nil, ctx.Err()
	case r := <-ch:
		return r.resp, r.err
	}
}

func (w *Worker) stopLocked() {
	w.started = false
	if w.stdin != nil {
		_ = w.stdin.Close()
		w.stdin = nil
	}
	if w.cmd != nil {
		if w.cmd.Process != nil {
			_ = w.cmd.Process.Kill()
		}
		_ = w.cmd.Wait()
		w.cmd = nil
	}
	w.reader = nil
	w.stderr = nil
	if w.tmpDir != "" {
		_ = os.RemoveAll(w.tmpDir)
		w.tmpDir = ""
	}
}
