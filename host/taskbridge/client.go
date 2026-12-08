// Package taskbridge implements a pure-stdlib PLE taskbridge client over
// loopback WebSocket (ws://127.0.0.1:PORT/...) or /tmp Unix domain sockets
// (unix:///tmp/...) for split-container PLE competition runs
// (w-ple-competition-container-and-workers §4 M2, §5 AC2).
package taskbridge

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	// MaxFrameBytes is the PLE taskbridge 10 MiB payload cap for read_file and write_file.
	MaxFrameBytes = 10 << 20
	// MaxWireFrameBytes bounds the raw WebSocket JSON frame (10 MiB base64-encoded is ~13.33 MiB + envelope).
	MaxWireFrameBytes = 14 << 20
	// DefaultMaxOutputBytes bounds captured stdout/stderr per exec call.
	DefaultMaxOutputBytes = 1 << 20
	// DefaultMaxHTTPBodyBytes bounds request/response bodies for taskbridge http calls.
	DefaultMaxHTTPBodyBytes = 1 << 20
	// DefaultDialTimeout bounds dialing the taskbridge endpoint.
	DefaultDialTimeout = 5 * time.Second
)

// Endpoint describes a validated taskbridge transport target.
type Endpoint struct {
	Raw      string
	Scheme   string // "ws" or "unix"
	Host     string // for ws: "127.0.0.1:PORT" or "[::1]:PORT"; for unix: "localhost"
	Path     string // for ws: URL path (default "/"); for unix: "/tmp/..."
	UnixPath string // for unix: cleaned "/tmp/..." socket path
}

// ValidateEndpoint parses and validates a taskbridge endpoint.
// Only canonical loopback ws:// (127.0.0.1 or [::1] with explicit port) and
// unix:///tmp/... sockets are admitted.
func ValidateEndpoint(raw string) (Endpoint, error) {
	if raw == "" {
		return Endpoint{}, errors.New("taskbridge: endpoint is empty")
	}
	if strings.ContainsAny(raw, "\r\n\x00") {
		return Endpoint{}, errors.New("taskbridge: endpoint contains control characters")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return Endpoint{}, fmt.Errorf("taskbridge: invalid endpoint %q: %w", raw, err)
	}
	switch u.Scheme {
	case "ws":
		if u.User != nil {
			return Endpoint{}, errors.New("taskbridge: ws endpoint must not include userinfo")
		}
		host, portStr, err := net.SplitHostPort(u.Host)
		if err != nil {
			return Endpoint{}, fmt.Errorf("taskbridge: ws endpoint %q must specify host:port: %w", raw, err)
		}
		addr, err := netip.ParseAddr(host)
		if err != nil || !addr.IsLoopback() {
			return Endpoint{}, fmt.Errorf("taskbridge: ws endpoint host %q is not a canonical loopback IP (only 127.0.0.1 or ::1 allowed)", host)
		}
		port, err := strconv.Atoi(portStr)
		if err != nil || port < 1 || port > 65535 {
			return Endpoint{}, fmt.Errorf("taskbridge: ws endpoint port %q is invalid", portStr)
		}
		wsPath := u.EscapedPath()
		if wsPath == "" {
			wsPath = "/"
		}
		if u.RawQuery != "" {
			wsPath += "?" + u.RawQuery
		}
		return Endpoint{
			Raw:    raw,
			Scheme: "ws",
			Host:   net.JoinHostPort(addr.String(), portStr),
			Path:   wsPath,
		}, nil

	case "unix":
		if u.Host != "" {
			return Endpoint{}, fmt.Errorf("taskbridge: unix endpoint %q must not have a host (use unix:///tmp/...)", raw)
		}
		if strings.Contains(u.Path, "..") {
			return Endpoint{}, fmt.Errorf("taskbridge: unix socket path %q must not contain '..'", u.Path)
		}
		cleaned := path.Clean(u.Path)
		if !strings.HasPrefix(cleaned, "/tmp/") || cleaned == "/tmp/" {
			return Endpoint{}, fmt.Errorf("taskbridge: unix socket path %q must lie under /tmp/", u.Path)
		}
		return Endpoint{
			Raw:      raw,
			Scheme:   "unix",
			Host:     "localhost",
			Path:     "/",
			UnixPath: cleaned,
		}, nil

	default:
		return Endpoint{}, fmt.Errorf("taskbridge: unsupported scheme %q (only ws:// loopback or unix:///tmp/... allowed)", u.Scheme)
	}
}

// Config configures a taskbridge Client.
type Config struct {
	Endpoint         string
	AllowedPorts     []int
	DenyRead         []string
	MaxOutputBytes   int
	MaxHTTPBodyBytes int
	// Dial overrides the network dialer (test seam for in-process net.Pipe()).
	// When Dial is set and Endpoint is empty, defaults to ws://127.0.0.1:1/bridge.
	Dial func(ctx context.Context) (net.Conn, error)
}

// Client speaks the PLE taskbridge JSON-over-WebSocket protocol.
type Client struct {
	ep               Endpoint
	allowedPorts     map[int]bool
	denyRead         []string
	maxOutputBytes   int
	maxHTTPBodyBytes int
	dialFn           func(ctx context.Context) (net.Conn, error)

	mu    sync.Mutex
	ws    *wsConn
	seq   atomic.Uint64
	close bool
}

// NewClient validates cfg and creates a lazy-connecting taskbridge Client.
func NewClient(cfg Config) (*Client, error) {
	epRaw := cfg.Endpoint
	if epRaw == "" && cfg.Dial != nil {
		epRaw = "ws://127.0.0.1:1/bridge"
	}
	ep, err := ValidateEndpoint(epRaw)
	if err != nil {
		return nil, err
	}
	ports := make(map[int]bool, len(cfg.AllowedPorts))
	for _, p := range cfg.AllowedPorts {
		if p < 1 || p > 65535 {
			return nil, fmt.Errorf("taskbridge: invalid allowed port %d", p)
		}
		ports[p] = true
	}
	maxOut := cfg.MaxOutputBytes
	if maxOut <= 0 {
		maxOut = DefaultMaxOutputBytes
	}
	maxHTTP := cfg.MaxHTTPBodyBytes
	if maxHTTP <= 0 {
		maxHTTP = DefaultMaxHTTPBodyBytes
	}
	return &Client{
		ep:               ep,
		allowedPorts:     ports,
		denyRead:         append([]string(nil), cfg.DenyRead...),
		maxOutputBytes:   maxOut,
		maxHTTPBodyBytes: maxHTTP,
		dialFn:           cfg.Dial,
	}, nil
}

// Endpoint returns the validated endpoint metadata.
func (c *Client) Endpoint() Endpoint { return c.ep }

// Close closes the underlying WebSocket connection if open.
func (c *Client) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.close = true
	if c.ws != nil {
		err := c.ws.Close()
		c.ws = nil
		return err
	}
	return nil
}

func (c *Client) ensureConnLocked(ctx context.Context) (*wsConn, error) {
	if c.close {
		return nil, errors.New("taskbridge: client is closed")
	}
	if c.ws != nil {
		return c.ws, nil
	}
	dialCtx := ctx
	var cancel context.CancelFunc
	if _, ok := ctx.Deadline(); !ok {
		dialCtx, cancel = context.WithTimeout(ctx, DefaultDialTimeout)
		defer cancel()
	}
	var conn net.Conn
	var err error
	if c.dialFn != nil {
		conn, err = c.dialFn(dialCtx)
	} else {
		var d net.Dialer
		switch c.ep.Scheme {
		case "ws":
			conn, err = d.DialContext(dialCtx, "tcp", c.ep.Host)
		case "unix":
			conn, err = d.DialContext(dialCtx, "unix", c.ep.UnixPath)
		default:
			err = fmt.Errorf("taskbridge: unsupported scheme %q", c.ep.Scheme)
		}
	}
	if err != nil {
		return nil, fmt.Errorf("taskbridge: dial %s: %w", c.ep.Raw, err)
	}
	ws, err := clientHandshake(dialCtx, conn, c.ep.Host, c.ep.Path, MaxWireFrameBytes)
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	c.ws = ws
	return ws, nil
}

type bridgeRequest struct {
	ID        string            `json:"id"`
	Type      string            `json:"type"`
	Path      string            `json:"path,omitempty"`
	DataB64   string            `json:"data_b64,omitempty"`
	Argv      []string          `json:"argv,omitempty"`
	TimeoutMS int               `json:"timeout_ms,omitempty"`
	Port      int               `json:"port,omitempty"`
	Method    string            `json:"method,omitempty"`
	Headers   map[string]string `json:"headers,omitempty"`
	Body      string            `json:"body,omitempty"`
}

type bridgeResponse struct {
	ID            string            `json:"id"`
	OK            bool              `json:"ok"`
	Error         string            `json:"error,omitempty"`
	DataB64       string            `json:"data_b64,omitempty"`
	Bytes         int               `json:"bytes,omitempty"`
	SHA256        string            `json:"sha256,omitempty"`
	ExitCode      *int              `json:"exit_code,omitempty"`
	TimedOut      bool              `json:"timed_out,omitempty"`
	Stdout        string            `json:"stdout,omitempty"`
	Stderr        string            `json:"stderr,omitempty"`
	WorktreeDelta *RemoteDelta      `json:"worktree_delta,omitempty"`
	Status        int               `json:"status,omitempty"`
	Headers       map[string]string `json:"headers,omitempty"`
	Body          string            `json:"body,omitempty"`
}

func (c *Client) roundTrip(ctx context.Context, req bridgeRequest) (bridgeResponse, error) {
	req.ID = fmt.Sprintf("req-%d", c.seq.Add(1))
	raw, err := json.Marshal(req)
	if err != nil {
		return bridgeResponse{}, fmt.Errorf("taskbridge: marshal %s: %w", req.Type, err)
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	ws, err := c.ensureConnLocked(ctx)
	if err != nil {
		return bridgeResponse{}, err
	}
	if err := ws.writeFrame(ctx, wsOpText, raw); err != nil {
		_ = ws.Close()
		c.ws = nil
		return bridgeResponse{}, fmt.Errorf("taskbridge: send %s: %w", req.Type, err)
	}
	replyBytes, err := ws.readMessage(ctx)
	if err != nil {
		_ = ws.Close()
		c.ws = nil
		return bridgeResponse{}, fmt.Errorf("taskbridge: recv %s: %w", req.Type, err)
	}
	var resp bridgeResponse
	if err := json.Unmarshal(replyBytes, &resp); err != nil {
		return bridgeResponse{}, fmt.Errorf("taskbridge: decode %s response: %w", req.Type, err)
	}
	if resp.ID != "" && resp.ID != req.ID {
		return bridgeResponse{}, fmt.Errorf("taskbridge: mismatched response id %q (want %q)", resp.ID, req.ID)
	}
	if !resp.OK {
		msg := resp.Error
		if msg == "" {
			msg = "remote operation failed"
		}
		return resp, fmt.Errorf("taskbridge: %s: %s", req.Type, msg)
	}
	return resp, nil
}

// ValidateRelPath validates a workspace-relative path, rejecting absolute paths,
// '..' traversal, NUL bytes, and any deny_read pattern matches.
func ValidateRelPath(relPath string, denyRead []string) (string, error) {
	if relPath == "" {
		return "", errors.New("taskbridge: path is empty")
	}
	if strings.ContainsRune(relPath, 0) {
		return "", errors.New("taskbridge: path contains NUL")
	}
	if strings.HasPrefix(relPath, "/") || strings.HasPrefix(relPath, "\\") {
		return "", fmt.Errorf("taskbridge: absolute path %q is forbidden", relPath)
	}
	slashed := strings.ReplaceAll(relPath, "\\", "/")
	for _, seg := range strings.Split(slashed, "/") {
		if seg == ".." {
			return "", fmt.Errorf("taskbridge: path %q must not contain '..'", relPath)
		}
	}
	cleaned := path.Clean(slashed)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") || strings.HasPrefix(cleaned, "/") {
		return "", fmt.Errorf("taskbridge: invalid relative path %q", relPath)
	}
	for _, pat := range denyRead {
		if matchDenyPattern(pat, cleaned) {
			return "", fmt.Errorf("taskbridge: path %q is hidden by deny_read pattern %q", relPath, pat)
		}
	}
	return cleaned, nil
}

func matchDenyPattern(pattern, rel string) bool {
	p := strings.TrimPrefix(path.Clean(strings.ReplaceAll(pattern, "\\", "/")), "./")
	if strings.HasSuffix(p, "/**") {
		prefix := strings.TrimSuffix(p, "/**")
		return rel == prefix || strings.HasPrefix(rel, prefix+"/")
	}
	if strings.Contains(p, "/") {
		ok, _ := path.Match(p, rel)
		return ok
	}
	if ok, _ := path.Match(p, path.Base(rel)); ok {
		return true
	}
	ok, _ := filepath.Match(p, rel)
	return ok
}

// ReadFile reads a workspace-relative file over taskbridge, enforcing the 10 MiB
// frame cap, relative path rules, and deny_read patterns.
func (c *Client) ReadFile(ctx context.Context, relPath string) ([]byte, error) {
	cleaned, err := ValidateRelPath(relPath, c.denyRead)
	if err != nil {
		return nil, err
	}
	resp, err := c.roundTrip(ctx, bridgeRequest{
		Type: "read_file",
		Path: cleaned,
	})
	if err != nil {
		return nil, err
	}
	data, err := base64.StdEncoding.DecodeString(resp.DataB64)
	if err != nil {
		return nil, fmt.Errorf("taskbridge: read_file %q: invalid base64: %w", cleaned, err)
	}
	if len(data) > MaxFrameBytes {
		return nil, fmt.Errorf("taskbridge: read_file %q: decoded size %d exceeds 10 MiB cap (%d)", cleaned, len(data), MaxFrameBytes)
	}
	return data, nil
}

// WriteFile writes a workspace-relative file over taskbridge, enforcing the 10 MiB
// frame cap and relative path rules.
func (c *Client) WriteFile(ctx context.Context, relPath string, data []byte) error {
	cleaned, err := ValidateRelPath(relPath, nil)
	if err != nil {
		return err
	}
	if len(data) > MaxFrameBytes {
		return fmt.Errorf("taskbridge: write_file %q: size %d exceeds 10 MiB cap (%d)", cleaned, len(data), MaxFrameBytes)
	}
	_, err = c.roundTrip(ctx, bridgeRequest{
		Type:    "write_file",
		Path:    cleaned,
		DataB64: base64.StdEncoding.EncodeToString(data),
	})
	return err
}

// RemoteChange describes one file mutated in the remote task container.
type RemoteChange struct {
	Path   string `json:"path"`
	Op     string `json:"op"`
	Size   *int64 `json:"size,omitempty"`
	SHA256 string `json:"sha256,omitempty"`
}

// RemoteDelta describes the remote worktree delta reported by taskbridge exec.
type RemoteDelta struct {
	Changes   []RemoteChange `json:"changes,omitempty"`
	Truncated bool           `json:"truncated"`
	Total     int            `json:"total"`
	Basis     string         `json:"basis,omitempty"`
}

// ExecResult is the bounded, digest-accounted result of a remote taskbridge exec.
type ExecResult struct {
	ExitCode        *int
	TimedOut        bool
	DurationMS      int64
	Stdout          string
	StdoutBytes     int64
	StdoutTruncated bool
	StdoutSHA256    string
	Stderr          string
	StderrBytes     int64
	StderrTruncated bool
	StderrSHA256    string
	WorktreeDelta   *RemoteDelta
}

// Exec dispatches normalized argv to the remote task container via taskbridge exec.
func (c *Client) Exec(ctx context.Context, argv []string, timeoutMS int) (ExecResult, error) {
	if len(argv) == 0 {
		return ExecResult{}, errors.New("taskbridge: exec argv is empty")
	}
	if timeoutMS <= 0 {
		timeoutMS = 9000
	}
	start := time.Now()
	resp, err := c.roundTrip(ctx, bridgeRequest{
		Type:      "exec",
		Argv:      argv,
		TimeoutMS: timeoutMS,
	})
	if err != nil {
		return ExecResult{}, err
	}
	outText, outBytes, outTrunc, outSHA := boundAndHash(resp.Stdout, c.maxOutputBytes)
	errText, errBytes, errTrunc, errSHA := boundAndHash(resp.Stderr, c.maxOutputBytes)
	return ExecResult{
		ExitCode:        resp.ExitCode,
		TimedOut:        resp.TimedOut,
		DurationMS:      time.Since(start).Milliseconds(),
		Stdout:          outText,
		StdoutBytes:     outBytes,
		StdoutTruncated: outTrunc,
		StdoutSHA256:    outSHA,
		Stderr:          errText,
		StderrBytes:     errBytes,
		StderrTruncated: errTrunc,
		StderrSHA256:    errSHA,
		WorktreeDelta:   resp.WorktreeDelta,
	}, nil
}

// HTTPResult is the bounded, digest-accounted result of a taskbridge http call.
type HTTPResult struct {
	Status        int
	Headers       map[string]string
	Body          string
	BodyBytes     int64
	BodyTruncated bool
	BodySHA256    string
	DurationMS    int64
}

var allowedHTTPMethods = map[string]bool{
	"GET":    true,
	"POST":   true,
	"PUT":    true,
	"PATCH":  true,
	"DELETE": true,
}

// AllowedHTTPMethod reports whether method is in the closed task-http method allowlist.
func AllowedHTTPMethod(method string) bool {
	return allowedHTTPMethods[method]
}

// ValidateHTTPPath validates a request path for taskbridge http.
func ValidateHTTPPath(reqPath string) error {
	if reqPath == "" || !strings.HasPrefix(reqPath, "/") {
		return fmt.Errorf("taskbridge: http path %q must start with '/'", reqPath)
	}
	if strings.ContainsAny(reqPath, "\r\n\x00") {
		return errors.New("taskbridge: http path contains control characters")
	}
	if strings.HasPrefix(reqPath, "//") {
		return fmt.Errorf("taskbridge: http path %q must not start with '//'", reqPath)
	}
	pathOnly := reqPath
	if idx := strings.IndexByte(pathOnly, '?'); idx >= 0 {
		pathOnly = pathOnly[:idx]
	}
	for _, seg := range strings.Split(pathOnly, "/") {
		if seg == ".." {
			return fmt.Errorf("taskbridge: http path %q must not contain '..'", reqPath)
		}
	}
	return nil
}

// HTTP dispatches an HTTP request to an explicitly allowed localhost port in
// the remote task container via taskbridge http.
func (c *Client) HTTP(ctx context.Context, port int, method, reqPath string, headers map[string]string, body string) (HTTPResult, error) {
	if !c.allowedPorts[port] {
		return HTTPResult{}, fmt.Errorf("taskbridge: http port %d is not in allowed ports", port)
	}
	if !allowedHTTPMethods[method] {
		return HTTPResult{}, fmt.Errorf("taskbridge: http method %q is not allowed", method)
	}
	if err := ValidateHTTPPath(reqPath); err != nil {
		return HTTPResult{}, err
	}
	if len(body) > c.maxHTTPBodyBytes {
		return HTTPResult{}, fmt.Errorf("taskbridge: http request body %d bytes exceeds cap %d", len(body), c.maxHTTPBodyBytes)
	}
	for k, v := range headers {
		if k == "" || strings.ContainsAny(k, "\r\n\x00:") || strings.ContainsAny(v, "\r\n\x00") {
			return HTTPResult{}, fmt.Errorf("taskbridge: invalid http header %q", k)
		}
	}
	start := time.Now()
	resp, err := c.roundTrip(ctx, bridgeRequest{
		Type:    "http",
		Port:    port,
		Method:  method,
		Path:    reqPath,
		Headers: headers,
		Body:    body,
	})
	if err != nil {
		return HTTPResult{}, err
	}
	bodyText, bodyBytes, bodyTrunc, bodySHA := boundAndHash(resp.Body, c.maxHTTPBodyBytes)
	return HTTPResult{
		Status:        resp.Status,
		Headers:       resp.Headers,
		Body:          bodyText,
		BodyBytes:     bodyBytes,
		BodyTruncated: bodyTrunc,
		BodySHA256:    bodySHA,
		DurationMS:    time.Since(start).Milliseconds(),
	}, nil
}

func boundAndHash(s string, maxBytes int) (text string, total int64, truncated bool, digest string) {
	sum := sha256.Sum256([]byte(s))
	digest = "sha256:" + hex.EncodeToString(sum[:])
	total = int64(len(s))
	if maxBytes > 0 && len(s) > maxBytes {
		return s[:maxBytes], total, true, digest
	}
	return s, total, false, digest
}
