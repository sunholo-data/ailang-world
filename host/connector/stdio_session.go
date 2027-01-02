package connector

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/netip"
	neturl "net/url"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	defaultSessionIdleTimeout = 5 * time.Minute
	sessionGracefulExitWait   = 300 * time.Millisecond
)

var browserURLArgKeys = []string{"url", "target_url", "href"}

// DomainBlockedError reports that a browser URL host is not matched by the
// connector's allowed_domains allowlist.
type DomainBlockedError struct {
	Host           string
	AllowedDomains []string
}

func (e *DomainBlockedError) Error() string {
	return fmt.Sprintf("browser url host %q is not in allowed_domains", e.Host)
}

// validateAllowedDomainPattern validates one entry in Config.AllowedDomains.
// Accepts exact hostnames (e.g. "example.com", "localhost", "127.0.0.1") or
// subdomain wildcards of the form "*.example.com". Rejects schemes, paths,
// ports, userinfo, control chars, whitespace, bare "*", TLD wildcards like
// "*.com", and cloud metadata hosts.
func validateAllowedDomainPattern(raw string) error {
	if raw == "" {
		return errors.New("must not be empty")
	}
	if containsControlChar(raw) {
		return errors.New("must not contain control characters")
	}
	for _, r := range raw {
		if r <= 0x20 || r >= 0x7f {
			return errors.New("must contain only printable ASCII characters")
		}
	}
	if strings.Contains(raw, "://") || strings.ContainsAny(raw, `/\?#@:`) {
		return errors.New("must be a bare hostname or *.domain pattern without scheme, port, userinfo, or path")
	}

	lower := strings.ToLower(raw)
	if strings.HasPrefix(lower, ".") || strings.HasSuffix(lower, ".") || strings.Contains(lower, "..") {
		return errors.New("invalid dot placement")
	}

	isWildcard := false
	host := lower
	if strings.HasPrefix(lower, "*.") {
		isWildcard = true
		host = lower[2:]
		if host == "" || !strings.Contains(host, ".") {
			return errors.New("wildcard pattern must specify a domain with at least two labels (e.g. *.example.com)")
		}
	}
	if strings.Contains(host, "*") {
		return errors.New("wildcard '*' is only permitted as a single leading '*.' prefix")
	}
	if isBlockedMetadataHost(host) {
		return errors.New("cloud metadata host is forbidden")
	}

	if addr, err := netip.ParseAddr(host); err == nil {
		if isWildcard {
			return errors.New("wildcard pattern cannot target an IP address")
		}
		if addr.Unmap().String() != "127.0.0.1" {
			return fmt.Errorf("IP literal %q is not permitted (only 127.0.0.1 is allowed as an IP literal)", host)
		}
		return nil
	}

	if err := validateDNSName(host); err != nil {
		return err
	}
	return nil
}

func validateDNSName(host string) error {
	if len(host) == 0 || len(host) > 253 {
		return errors.New("hostname length out of bounds")
	}
	labels := strings.Split(host, ".")
	for _, lbl := range labels {
		if len(lbl) == 0 || len(lbl) > 63 {
			return errors.New("invalid hostname label length")
		}
		if lbl[0] == '-' || lbl[len(lbl)-1] == '-' {
			return errors.New("hostname label must not start or end with '-'")
		}
		for i := 0; i < len(lbl); i++ {
			c := lbl[i]
			if !((c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-') {
				return fmt.Errorf("invalid character %q in hostname", c)
			}
		}
	}
	return nil
}

func isBlockedMetadataHost(host string) bool {
	h := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(host), "."))
	if h == "" {
		return true
	}
	if h == "metadata.google.internal" || strings.HasSuffix(h, ".metadata.google.internal") ||
		h == "metadata.goog" || strings.HasSuffix(h, ".metadata.goog") ||
		h == "metadata.aws.internal" || h == "instance-data" {
		return true
	}
	if addr, err := netip.ParseAddr(h); err == nil {
		unmapped := addr.Unmap()
		if unmapped.IsLinkLocalUnicast() || unmapped.IsUnspecified() {
			return true
		}
		s := unmapped.String()
		if s == "169.254.169.254" || s == "169.254.170.2" || s == "fd00:ec2::254" {
			return true
		}
	}
	return false
}

// ValidateBrowserURL enforces fail-closed browser URL confinement against an
// explicit domain allowlist:
//   - Only permits https://, or http:// strictly for loopback (127.0.0.1 / localhost).
//   - Always blocks file://, javascript:, data:, chrome://, userinfo, backslashes,
//     whitespace/control characters, cloud metadata IPs/hosts (including IPv4-mapped
//     IPv6 like [::ffff:169.254.169.254]), and any hostname not matched by allowedDomains.
func ValidateBrowserURL(rawURL string, allowedDomains []string) error {
	if rawURL == "" {
		return errors.New("browser url must not be empty")
	}
	if containsControlChar(rawURL) {
		return errors.New("browser url contains control characters")
	}
	if strings.ContainsAny(rawURL, " \t\r\n") {
		return errors.New("browser url must not contain whitespace")
	}
	if strings.Contains(rawURL, `\`) {
		return errors.New("browser url must not contain backslashes")
	}
	if len(allowedDomains) == 0 {
		return errors.New("browser url refused: allowed_domains is empty")
	}

	u, err := neturl.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("invalid browser url: %w", err)
	}
	if u.Opaque != "" {
		return fmt.Errorf("browser url scheme %q must not be opaque", u.Scheme)
	}
	if u.User != nil {
		return errors.New("browser url must not contain userinfo")
	}

	rawHost := u.Hostname()
	if rawHost == "" {
		return errors.New("browser url must include a hostname")
	}
	if strings.HasSuffix(rawHost, ".") {
		return errors.New("browser url hostname must not have a trailing dot")
	}
	host := strings.ToLower(rawHost)

	if isBlockedMetadataHost(host) {
		return fmt.Errorf("browser url host %q is blocked (cloud metadata / link-local)", rawHost)
	}

	scheme := strings.ToLower(u.Scheme)
	switch scheme {
	case "https":
		// Allowed for any explicitly allowlisted host below.
	case "http":
		if host != "127.0.0.1" && host != "localhost" {
			return fmt.Errorf("plain http:// browser url host %q refused (only loopback 127.0.0.1 or localhost allowed over http)", rawHost)
		}
	default:
		return fmt.Errorf("unsupported browser url scheme %q (only https or loopback http allowed)", u.Scheme)
	}

	if p := u.Port(); p != "" {
		n, err := strconv.Atoi(p)
		if err != nil || n < 1 || n > 65535 {
			return fmt.Errorf("invalid browser url port %q", p)
		}
	}

	for _, pat := range allowedDomains {
		if err := validateAllowedDomainPattern(pat); err != nil {
			continue
		}
		if domainMatchesPattern(host, pat) {
			return nil
		}
	}
	return &DomainBlockedError{
		Host:           rawHost,
		AllowedDomains: append([]string(nil), allowedDomains...),
	}
}

func domainMatchesPattern(host, pattern string) bool {
	h := strings.ToLower(host)
	p := strings.ToLower(pattern)
	if strings.HasPrefix(p, "*.") {
		if _, err := netip.ParseAddr(h); err == nil {
			return false
		}
		suffix := p[1:] // ".example.com"
		return len(h) > len(suffix) && strings.HasSuffix(h, suffix)
	}
	return h == p
}

func validateBrowserArgs(cfg *Config, toolName string, args map[string]any) error {
	if len(args) == 0 {
		return nil
	}
	// Non-browser connectors that do not declare allowed_domains are unaffected.
	// Browser connectors and browser_* tools always fail closed if any URL arg
	// is supplied, even when allowed_domains is empty.
	if len(cfg.AllowedDomains) == 0 && cfg.Name != "browser" && !strings.HasPrefix(toolName, "browser_") {
		return nil
	}
	for _, key := range browserURLArgKeys {
		raw, exists := args[key]
		if !exists || raw == nil {
			continue
		}
		s, ok := raw.(string)
		if !ok {
			return fmt.Errorf("connector %s/%s: argument %q must be a string URL", cfg.Name, toolName, key)
		}
		if err := ValidateBrowserURL(s, cfg.AllowedDomains); err != nil {
			return fmt.Errorf("connector %s/%s: argument %q: %w", cfg.Name, toolName, key, err)
		}
	}
	if err := validateBrowserPathArgs(cfg, toolName, args); err != nil {
		return err
	}
	return nil
}

// stdioSessionPool maintains at most one warm persistent stdio MCP child
// process per connector name for the lifetime of a Gateway session.
type stdioSessionPool struct {
	mu          sync.Mutex
	closed      bool
	idleTimeout time.Duration
	sessions    map[string]*stdioSession
}

func newStdioSessionPool() *stdioSessionPool {
	return &stdioSessionPool{
		idleTimeout: defaultSessionIdleTimeout,
		sessions:    make(map[string]*stdioSession),
	}
}

func (p *stdioSessionPool) Call(
	ctx context.Context,
	cfg *Config,
	toolName string,
	args map[string]any,
	secrets []ResolvedSecret,
) (string, []CapturedArtifact, error) {
	timeout := defaultCallTimeout
	if cfg.TimeoutMS > 0 {
		timeout = time.Duration(cfg.TimeoutMS) * time.Millisecond
	}
	callCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	secretFP := secretsFingerprint(secrets)

	sess, err := p.getOrStart(callCtx, cfg, secrets, secretFP)
	if err != nil {
		return "", nil, err
	}

	resp, artifacts, err := sess.callTool(callCtx, cfg.Name, toolName, args, secrets)
	if err != nil {
		if sess.isDead() {
			p.evictIfSame(cfg.Name, sess)
		}
		return "", nil, err
	}
	return resp, artifacts, nil
}

func (p *stdioSessionPool) getOrStart(
	ctx context.Context,
	cfg *Config,
	secrets []ResolvedSecret,
	secretFP string,
) (*stdioSession, error) {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return nil, fmt.Errorf("connector %s: gateway session pool is closed", cfg.Name)
	}
	existing := p.sessions[cfg.Name]
	var stale *stdioSession
	if existing != nil {
		if existing.isDead() || existing.secretFP != secretFP || existing.isIdle(p.idleTimeout) {
			stale = existing
			delete(p.sessions, cfg.Name)
			existing = nil
		}
	}
	if existing != nil {
		p.mu.Unlock()
		return existing, nil
	}
	p.mu.Unlock()

	if stale != nil {
		_ = stale.Close()
	}

	fresh, err := startStdioSession(ctx, cfg, secrets, secretFP)
	if err != nil {
		return nil, err
	}

	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		_ = fresh.Close()
		return nil, fmt.Errorf("connector %s: gateway session pool is closed", cfg.Name)
	}
	if raced := p.sessions[cfg.Name]; raced != nil && !raced.isDead() && raced.secretFP == secretFP && !raced.isIdle(p.idleTimeout) {
		p.mu.Unlock()
		_ = fresh.Close()
		return raced, nil
	}
	p.sessions[cfg.Name] = fresh
	p.mu.Unlock()
	return fresh, nil
}

func (p *stdioSessionPool) evict(name string) {
	p.mu.Lock()
	target := p.sessions[name]
	delete(p.sessions, name)
	p.mu.Unlock()
	if target != nil {
		_ = target.Close()
	}
}

func (p *stdioSessionPool) evictIfSame(name string, target *stdioSession) {
	p.mu.Lock()
	if p.sessions[name] == target {
		delete(p.sessions, name)
	}
	p.mu.Unlock()
	_ = target.Close()
}

// Close terminates and reaps every warm stdio MCP child process in the pool.
func (p *stdioSessionPool) Close() error {
	p.mu.Lock()
	p.closed = true
	toClose := make([]*stdioSession, 0, len(p.sessions))
	for k, s := range p.sessions {
		toClose = append(toClose, s)
		delete(p.sessions, k)
	}
	p.mu.Unlock()

	var firstErr error
	for _, s := range toClose {
		if err := s.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

type readLineResult struct {
	line []byte
	err  error
}

type syncLimitedBuffer struct {
	mu    sync.Mutex
	buf   bytes.Buffer
	limit int
}

func (b *syncLimitedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.buf.Len() >= b.limit {
		return len(p), nil
	}
	rem := b.limit - b.buf.Len()
	if len(p) > rem {
		p = p[:rem]
	}
	_, _ = b.buf.Write(p)
	return len(p), nil
}

func (b *syncLimitedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

type stdioSession struct {
	callMu    sync.Mutex
	cmd       *exec.Cmd
	stdin     io.WriteCloser
	stderr    *syncLimitedBuffer
	lines     chan readLineResult
	closeCh   chan struct{}
	readDone  chan struct{}
	waitDone  chan struct{}
	browserWS *browserSessionWorkspace

	secretFP string
	nextID   int64

	stateMu   sync.Mutex
	lastUsed  time.Time
	dead      atomic.Bool
	closeOnce sync.Once
}

func startStdioSession(
	ctx context.Context,
	cfg *Config,
	secrets []ResolvedSecret,
	secretFP string,
) (*stdioSession, error) {
	browserWS, err := newBrowserSessionWorkspace(cfg)
	if err != nil {
		return nil, err
	}
	argv := cfg.Command
	env := buildStdioConnectorEnv(cfg, secrets)
	if browserWS != nil {
		argv = browserWS.commandWithIsolation(cfg.Command)
		env = browserWS.applyEnvOverrides(env)
	}
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Env = env
	if browserWS != nil {
		cmd.Dir = browserWS.outputDir
	}

	stdin, err := cmd.StdinPipe()
	if err != nil {
		browserWS.Cleanup()
		return nil, fmt.Errorf("connector %s: stdin pipe: %w", cfg.Name, err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		_ = stdin.Close()
		browserWS.Cleanup()
		return nil, fmt.Errorf("connector %s: stdout pipe: %w", cfg.Name, err)
	}
	stderrBuf := &syncLimitedBuffer{limit: 64 << 10}
	cmd.Stderr = stderrBuf

	if err := cmd.Start(); err != nil {
		_ = stdin.Close()
		browserWS.Cleanup()
		return nil, fmt.Errorf("connector %s: start %q: %s", cfg.Name, cfg.Command[0], Redact(err.Error(), secrets))
	}

	sess := &stdioSession{
		cmd:       cmd,
		stdin:     stdin,
		stderr:    stderrBuf,
		lines:     make(chan readLineResult, 16),
		closeCh:   make(chan struct{}),
		readDone:  make(chan struct{}),
		waitDone:  make(chan struct{}),
		browserWS: browserWS,
		secretFP:  secretFP,
		nextID:    1,
		lastUsed:  time.Now(),
	}

	go func() {
		defer close(sess.readDone)
		defer close(sess.lines)
		reader := bufio.NewReader(stdout)
		for {
			line, rerr := readLineBounded(reader, maxResponseBytes)
			if len(line) > 0 || rerr != nil {
				select {
				case sess.lines <- readLineResult{line: line, err: rerr}:
				case <-sess.closeCh:
					return
				}
			}
			if rerr != nil {
				return
			}
		}
	}()

	go func() {
		defer close(sess.waitDone)
		_ = cmd.Wait()
		sess.dead.Store(true)
	}()

	if err := sess.initialize(ctx, cfg.Name, secrets); err != nil {
		_ = sess.Close()
		return nil, err
	}
	return sess, nil
}

func readLineBounded(r *bufio.Reader, maxBytes int) ([]byte, error) {
	var buf []byte
	for {
		frag, err := r.ReadSlice('\n')
		if len(frag) > 0 {
			if len(buf)+len(frag) > maxBytes {
				return nil, fmt.Errorf("response line exceeded %d bytes", maxBytes)
			}
			buf = append(buf, frag...)
		}
		if err == bufio.ErrBufferFull {
			continue
		}
		return buf, err
	}
}

func (s *stdioSession) isDead() bool {
	return s.dead.Load()
}

func (s *stdioSession) isIdle(timeout time.Duration) bool {
	if timeout <= 0 {
		return false
	}
	s.stateMu.Lock()
	defer s.stateMu.Unlock()
	return time.Since(s.lastUsed) > timeout
}

func (s *stdioSession) touch() {
	s.stateMu.Lock()
	s.lastUsed = time.Now()
	s.stateMu.Unlock()
}

func (s *stdioSession) sendLocked(req rpcRequest) error {
	b, err := json.Marshal(req)
	if err != nil {
		return err
	}
	_, err = s.stdin.Write(append(b, '\n'))
	return err
}

func (s *stdioSession) readRespLocked(ctx context.Context, wantID string, secrets []ResolvedSecret) (*rpcResponse, error) {
	for {
		select {
		case <-ctx.Done():
			_ = s.Close()
			return nil, fmt.Errorf("read response: %w", ctx.Err())
		case <-s.closeCh:
			return nil, s.formatReadErr(io.EOF, secrets)
		case res, ok := <-s.lines:
			if !ok {
				s.dead.Store(true)
				return nil, s.formatReadErr(io.EOF, secrets)
			}
			if res.err != nil {
				s.dead.Store(true)
				return nil, s.formatReadErr(res.err, secrets)
			}
			trimmed := bytes.TrimSpace(res.line)
			if len(trimmed) == 0 {
				continue
			}
			var resp rpcResponse
			if err := json.Unmarshal(trimmed, &resp); err != nil {
				continue // ignore non-JSON log lines on stdout
			}
			if len(resp.ID) == 0 {
				continue // notification
			}
			if strings.TrimSpace(string(resp.ID)) == wantID {
				return &resp, nil
			}
		}
	}
}

func (s *stdioSession) formatReadErr(err error, secrets []ResolvedSecret) error {
	detail := strings.TrimSpace(Redact(s.stderr.String(), secrets))
	if detail != "" {
		return fmt.Errorf("read response: %w (stderr: %s)", err, detail)
	}
	return fmt.Errorf("read response: %w", err)
}

func (s *stdioSession) initialize(ctx context.Context, connName string, secrets []ResolvedSecret) error {
	s.callMu.Lock()
	defer s.callMu.Unlock()

	id := s.nextID
	s.nextID++
	if err := s.sendLocked(rpcRequest{
		JSONRPC: "2.0",
		ID:      id,
		Method:  "initialize",
		Params: map[string]any{
			"protocolVersion": "2024-11-05",
			"capabilities":    map[string]any{},
			"clientInfo":      map[string]any{"name": "ailang-world-connector", "version": "1.0.0"},
		},
	}); err != nil {
		return fmt.Errorf("connector %s: send initialize: %s", connName, Redact(err.Error(), secrets))
	}
	initResp, err := s.readRespLocked(ctx, strconv.FormatInt(id, 10), secrets)
	if err != nil {
		return fmt.Errorf("connector %s: initialize: %s", connName, Redact(err.Error(), secrets))
	}
	if initResp.Error != nil {
		return fmt.Errorf("connector %s: initialize error %d: %s", connName, initResp.Error.Code, Redact(initResp.Error.Message, secrets))
	}
	_ = s.sendLocked(rpcRequest{JSONRPC: "2.0", Method: "notifications/initialized"})
	s.touch()
	return nil
}

func (s *stdioSession) callTool(
	ctx context.Context,
	connName, toolName string,
	args map[string]any,
	secrets []ResolvedSecret,
) (string, []CapturedArtifact, error) {
	s.callMu.Lock()
	defer s.callMu.Unlock()

	if s.isDead() {
		return "", nil, fmt.Errorf("connector %s/%s: session is closed", connName, toolName)
	}

	var before map[string]outputDirEntry
	if s.browserWS != nil {
		before = s.browserWS.snapshotOutputDir()
	}

	id := s.nextID
	s.nextID++
	if err := s.sendLocked(rpcRequest{
		JSONRPC: "2.0",
		ID:      id,
		Method:  "tools/call",
		Params: map[string]any{
			"name":      toolName,
			"arguments": args,
		},
	}); err != nil {
		_ = s.Close()
		return "", nil, fmt.Errorf("connector %s: send tools/call: %s", connName, Redact(err.Error(), secrets))
	}

	callResp, err := s.readRespLocked(ctx, strconv.FormatInt(id, 10), secrets)
	if err != nil {
		return "", nil, fmt.Errorf("connector %s/%s: %s", connName, toolName, Redact(err.Error(), secrets))
	}
	s.touch()
	if callResp.Error != nil {
		return "", nil, fmt.Errorf("connector %s/%s error %d: %s", connName, toolName, callResp.Error.Code, Redact(callResp.Error.Message, secrets))
	}
	if len(callResp.Result) == 0 {
		return "", nil, errors.New("connector returned empty result")
	}
	if err := checkMCPToolResultError(connName, toolName, callResp.Result, secrets); err != nil {
		return "", nil, err
	}
	redacted := Redact(string(callResp.Result), secrets)
	var artifacts []CapturedArtifact
	if s.browserWS != nil {
		artifacts = s.browserWS.collectNewArtifacts(before, redacted)
	}
	return redacted, artifacts, nil
}

// Close cleanly closes stdin, kills the child if it does not exit promptly,
// waits for both process reaping and the stdout reader goroutine, and removes
// any ephemeral browser profile/output directory.
func (s *stdioSession) Close() error {
	s.closeOnce.Do(func() {
		s.dead.Store(true)
		close(s.closeCh)
		if s.stdin != nil {
			_ = s.stdin.Close()
		}
		select {
		case <-s.waitDone:
		case <-time.After(sessionGracefulExitWait):
			if s.cmd != nil && s.cmd.Process != nil {
				_ = s.cmd.Process.Kill()
			}
			<-s.waitDone
		}
		<-s.readDone
		s.browserWS.Cleanup()
	})
	return nil
}

func secretsFingerprint(secrets []ResolvedSecret) string {
	if len(secrets) == 0 {
		return ""
	}
	h := sha256.New()
	for _, s := range secrets {
		_, _ = h.Write([]byte(s.EnvName))
		_, _ = h.Write([]byte{0})
		_, _ = h.Write(s.Value)
		_, _ = h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}
