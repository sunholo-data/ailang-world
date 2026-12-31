package broker

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// DefaultOpReadTimeout is the short bounded wall-clock timeout for a single
	// host-side `op read` invocation (Row 294 M2).
	DefaultOpReadTimeout = 10 * time.Second
	// MaxOpReadTimeout is the hard upper bound on an `op read` invocation.
	MaxOpReadTimeout = 30 * time.Second
	// MaxOpSecretBytes caps stdout returned by `op read`.
	MaxOpSecretBytes = 64 * 1024
	// OpServiceAccountEnvVar is injected ONLY into the short-lived host `op`
	// subprocess environment, never into any sandboxed child process.
	OpServiceAccountEnvVar = "OP_SERVICE_ACCOUNT_TOKEN"
)

// OpCredentialError reports a failed 1Password CLI credential load without
// ever echoing stdout, stderr, the service account token, or fetched secret bytes.
type OpCredentialError struct {
	Ref    string
	Reason string
}

func (e *OpCredentialError) Error() string {
	if e.Ref != "" {
		return fmt.Sprintf("broker: op credential %q: %s", e.Ref, e.Reason)
	}
	return "broker: op credential: " + e.Reason
}

// OpCredentialConfig configures an OpCredentialProvider backed by the 1Password
// CLI (`op read op://<vault>/<item>/<field>`) using a host-side service account
// token stored in a mode-0600 file outside any working tree.
type OpCredentialConfig struct {
	// Ref is the required 1Password secret reference (`op://<vault>/<item>/<field>`
	// or `op://<vault>/<item>/<section>/<field>`).
	Ref string
	// Account is an optional 1Password account identifier.
	Account string
	// ServiceAccountTokenFile is the required absolute path to a mode-0600 regular
	// file outside RepoRoot containing the OP_SERVICE_ACCOUNT_TOKEN value.
	ServiceAccountTokenFile string
	// RepoRoot is the required absolute repository root that ServiceAccountTokenFile
	// must NOT live inside.
	RepoRoot string
	// OpBinary optionally pins the `op` executable path. When empty, ResolveOpBinary
	// searches PATH and standard macOS/Linux install paths.
	OpBinary string
	// Timeout optionally overrides DefaultOpReadTimeout (must be <= MaxOpReadTimeout).
	Timeout time.Duration
}

// OpCredentialProvider resolves a 1Password `op://` reference on demand via the
// host `op` CLI using a mode-0600 service account token file.
//
// Only references and paths are stored; neither the service account token nor
// fetched secret bytes are ever retained in memory or printed by String().
type OpCredentialProvider struct {
	ref           string
	account       string
	tokenProvider *FileCredentialProvider
	opBin         string
	timeout       time.Duration
}

// ValidateOpRef validates a 1Password `op://<vault>/<item>/<field>` reference.
// Mirrors sketches/egressproxy.egressOpRefOk plus exact 3-segment structure and
// ASCII control-character refusal.
func ValidateOpRef(ref string) error {
	n := utf8.RuneCountInString(ref)
	if n < 10 || n > 256 || !strings.HasPrefix(ref, "op://") {
		return &OpCredentialError{Ref: ref, Reason: "invalid op:// reference (want op://<vault>/<item>/<field>)"}
	}
	for i := 0; i < len(ref); i++ {
		if ref[i] < 0x20 || ref[i] == 0x7f {
			return &OpCredentialError{Ref: ref, Reason: "op:// reference contains control character"}
		}
	}
	rest := ref[len("op://"):]
	if strings.HasSuffix(ref, "/") ||
		strings.Contains(rest, "//") ||
		strings.Contains(ref, "/../") ||
		strings.HasSuffix(ref, "/..") ||
		strings.Contains(ref, "/./") ||
		strings.HasSuffix(ref, "/.") ||
		strings.Contains(ref, `\`) ||
		strings.Contains(ref, "--") {
		return &OpCredentialError{Ref: ref, Reason: "unsafe op:// reference syntax"}
	}
	parts := strings.Split(rest, "/")
	if len(parts) < 3 {
		return &OpCredentialError{Ref: ref, Reason: "op:// reference must contain vault, item, and field segments"}
	}
	for _, seg := range parts {
		trimmed := strings.TrimSpace(seg)
		if trimmed == "" || trimmed == "." || trimmed == ".." {
			return &OpCredentialError{Ref: ref, Reason: "op:// reference contains empty or traversal segment"}
		}
	}
	return nil
}

// ValidateOpAccount validates an optional 1Password account identifier.
func ValidateOpAccount(account string) error {
	if account == "" {
		return nil
	}
	if utf8.RuneCountInString(account) > 128 ||
		strings.HasPrefix(account, "-") ||
		strings.ContainsAny(account, " \t\r\n") {
		return &OpCredentialError{Reason: "invalid 1Password account identifier"}
	}
	for i := 0; i < len(account); i++ {
		if account[i] < 0x20 || account[i] == 0x7f {
			return &OpCredentialError{Reason: "1Password account contains control character"}
		}
	}
	return nil
}

// ResolveOpBinary locates the 1Password CLI executable without invoking it.
func ResolveOpBinary(explicit string) (string, error) {
	if explicit != "" {
		info, err := os.Stat(explicit)
		if err != nil || info.IsDir() || info.Mode()&0o111 == 0 {
			return "", &OpCredentialError{Reason: fmt.Sprintf("1Password CLI %q is not executable", explicit)}
		}
		return explicit, nil
	}
	if p, err := exec.LookPath("op"); err == nil && p != "" {
		return p, nil
	}
	for _, cand := range []string{"/opt/homebrew/bin/op", "/usr/local/bin/op"} {
		if info, err := os.Stat(cand); err == nil && !info.IsDir() && info.Mode()&0o111 != 0 {
			return cand, nil
		}
	}
	return "", &OpCredentialError{Reason: "1Password CLI (op) not found on PATH, /opt/homebrew/bin, or /usr/local/bin"}
}

// NewOpCredentialProvider validates cfg and returns an OpCredentialProvider.
// It validates the op:// reference, optional account, mode-0600 service account
// token file outside RepoRoot, op executable, and timeout bound before any
// dispatch occurs.
func NewOpCredentialProvider(cfg OpCredentialConfig) (*OpCredentialProvider, error) {
	if err := ValidateOpRef(cfg.Ref); err != nil {
		return nil, err
	}
	if err := ValidateOpAccount(cfg.Account); err != nil {
		return nil, err
	}
	if cfg.Timeout < 0 || cfg.Timeout > MaxOpReadTimeout {
		return nil, &OpCredentialError{
			Ref:    cfg.Ref,
			Reason: fmt.Sprintf("timeout %s out of range (0..%s)", cfg.Timeout, MaxOpReadTimeout),
		}
	}
	timeout := cfg.Timeout
	if timeout == 0 {
		timeout = DefaultOpReadTimeout
	}
	tokenProvider, err := NewFileCredentialProvider(cfg.ServiceAccountTokenFile, cfg.RepoRoot)
	if err != nil {
		return nil, &OpCredentialError{Ref: cfg.Ref, Reason: "service account token file: " + err.Error()}
	}
	opBin, err := ResolveOpBinary(cfg.OpBinary)
	if err != nil {
		return nil, err
	}
	return &OpCredentialProvider{
		ref:           cfg.Ref,
		account:       cfg.Account,
		tokenProvider: tokenProvider,
		opBin:         opBin,
		timeout:       timeout,
	}, nil
}

// String formats only the op:// reference, never the service account token or
// fetched secret bytes.
func (p *OpCredentialProvider) String() string {
	if p == nil {
		return "OpCredentialProvider(<nil>)"
	}
	return fmt.Sprintf("OpCredentialProvider(%q)", p.ref)
}

// Credential refuses context-less calls so `op read` subprocesses always inherit
// a caller context and deadline (zero unpinned context.Background roots).
func (p *OpCredentialProvider) Credential() ([]byte, error) {
	if p == nil {
		return nil, &OpCredentialError{Reason: "nil provider"}
	}
	return nil, &OpCredentialError{Ref: p.ref, Reason: "caller context required; use CredentialContext(ctx)"}
}

// CredentialContext resolves the 1Password reference on demand using the
// mode-0600 service account token file and a short bounded timeout. On any `op`
// error it fails closed WITHOUT echoing stdout or stderr.
func (p *OpCredentialProvider) CredentialContext(ctx context.Context) ([]byte, error) {
	if p == nil {
		return nil, &OpCredentialError{Reason: "nil provider"}
	}
	if ctx == nil {
		return nil, &OpCredentialError{Ref: p.ref, Reason: "nil context"}
	}
	token, err := p.tokenProvider.Credential()
	if err != nil {
		return nil, &OpCredentialError{Ref: p.ref, Reason: "service account token unavailable"}
	}
	defer clear(token)

	args := []string{"read", "--no-newline"}
	if p.account != "" {
		args = append(args, "--account", p.account)
	}
	args = append(args, "--", p.ref)

	opDir := filepath.Dir(p.opBin)
	pathEnv := opDir + ":/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin"
	env := []string{
		"PATH=" + pathEnv,
		"HOME=" + os.TempDir(),
		OpServiceAccountEnvVar + "=" + string(token),
	}
	stderrSink := newBoundedSink(4096)

	out, runErr := runBounded(ctx, handlerBounds{
		execTimeout:    p.timeout,
		maxOutputBytes: MaxOpSecretBytes,
	}, handlerCommand{
		path:   p.opBin,
		args:   args,
		dir:    opDir,
		env:    env,
		stderr: stderrSink,
	})
	// Clear references in env slice and discard stderr buffer immediately.
	clear(env)
	stderrSink.mu.Lock()
	clear(stderrSink.buf)
	stderrSink.buf = nil
	stderrSink.mu.Unlock()

	if runErr != nil {
		var exitErr *HandlerExitError
		if errors.As(runErr, &exitErr) {
			clear(exitErr.Output)
			exitErr.Output = nil
			var ee *exec.ExitError
			if errors.As(exitErr.Err, &ee) {
				return nil, &OpCredentialError{
					Ref:    p.ref,
					Reason: fmt.Sprintf("op read failed (exit %d)", ee.ExitCode()),
				}
			}
			return nil, &OpCredentialError{Ref: p.ref, Reason: "op read failed"}
		}
		if errors.Is(runErr, ErrHandlerTimeout) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return nil, &OpCredentialError{Ref: p.ref, Reason: "op read timed out"}
		}
		if errors.Is(runErr, context.Canceled) || errors.Is(ctx.Err(), context.Canceled) {
			return nil, &OpCredentialError{Ref: p.ref, Reason: "op read canceled"}
		}
		if errors.Is(runErr, ErrHandlerOverflow) {
			return nil, &OpCredentialError{Ref: p.ref, Reason: "op read output exceeded size limit"}
		}
		return nil, &OpCredentialError{Ref: p.ref, Reason: "op read failed"}
	}

	defer clear(out)
	trimmed := bytes.TrimRight(out, "\r\n")
	if len(trimmed) == 0 {
		return nil, &OpCredentialError{Ref: p.ref, Reason: "resolved to empty secret"}
	}
	secret := make([]byte, len(trimmed))
	copy(secret, trimmed)
	return secret, nil
}
