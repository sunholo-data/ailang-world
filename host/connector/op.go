package connector

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	onePasswordReadTimeout      = 20 * time.Second
	onePasswordDiscoverTimeout  = 20 * time.Second
	maxOnePasswordSecretBytes   = 64 * 1024
	maxOnePasswordListBytes     = 2 << 20
	onePasswordServiceTokenFile = ".ailang-world/secrets/op-service-account.token"
)

// Typed 1Password CLI error kinds returned by OnePasswordError.Kind.
const (
	OpErrNotInstalled    = "op_not_installed"
	OpErrLockedOrTimeout = "op_locked_or_timeout"
	OpErrItemNotFound    = "op_item_not_found"
	OpErrOther           = "op_error"
)

// OnePasswordError classifies 1Password CLI failures so setup, status, and
// doctor clearly distinguish "op not installed", "locked or approval timed
// out", and "item not found" without ever leaking secret bytes.
type OnePasswordError struct {
	Kind   string
	Ref    string
	Detail string
}

func (e *OnePasswordError) Error() string {
	switch e.Kind {
	case OpErrNotInstalled:
		return "1Password CLI (op) is not installed: " + e.Detail
	case OpErrLockedOrTimeout:
		if e.Ref != "" {
			return fmt.Sprintf("1Password locked or approval timed out reading %q: %s", e.Ref, e.Detail)
		}
		return "1Password locked or approval timed out: " + e.Detail
	case OpErrItemNotFound:
		if e.Ref != "" {
			return fmt.Sprintf("1Password item not found for %q: %s", e.Ref, e.Detail)
		}
		return "1Password item not found: " + e.Detail
	default:
		if e.Ref != "" {
			return fmt.Sprintf("op read %q failed: %s", e.Ref, e.Detail)
		}
		return "1Password CLI error: " + e.Detail
	}
}

// opBinaryOverride is an internal test seam to point 1Password resolution at a
// deterministic stub binary without touching the host's real 1Password vault.
var opBinaryOverride string

// SetOnePasswordBinaryOverride sets an explicit `op` binary path for tests and
// returns a restore function.
func SetOnePasswordBinaryOverride(path string) func() {
	prev := opBinaryOverride
	opBinaryOverride = path
	return func() { opBinaryOverride = prev }
}

// ResolveOnePasswordBinary locates the 1Password CLI (`op`) on PATH or standard
// macOS/Linux install paths without invoking it.
func ResolveOnePasswordBinary() (string, error) {
	if opBinaryOverride != "" {
		if info, err := os.Stat(opBinaryOverride); err == nil && !info.IsDir() && info.Mode()&0o111 != 0 {
			return opBinaryOverride, nil
		}
		return "", &OnePasswordError{
			Kind:   OpErrNotInstalled,
			Detail: fmt.Sprintf("1Password CLI override %q is not executable", opBinaryOverride),
		}
	}
	if p, err := exec.LookPath("op"); err == nil && p != "" {
		return p, nil
	}
	for _, cand := range []string{"/opt/homebrew/bin/op", "/usr/local/bin/op"} {
		if info, err := os.Stat(cand); err == nil && !info.IsDir() && info.Mode()&0o111 != 0 {
			return cand, nil
		}
	}
	return "", &OnePasswordError{
		Kind:   OpErrNotInstalled,
		Detail: "1Password CLI (op) not found on PATH, /opt/homebrew/bin, or /usr/local/bin",
	}
}

// ReadOnePasswordSecret resolves one `op://vault/item/field` reference on demand
// via `op read --no-newline` under a bounded timeout. Supports both interactive
// 1Password Desktop biometric unlock (GUI LaunchAgent) and unattended
// OP_SERVICE_ACCOUNT_TOKEN (from daemon env or ~/.ailang-world/secrets/op-service-account.token
// with exact mode 0600).
func ReadOnePasswordSecret(ref, account string) ([]byte, error) {
	if err := ValidateOnePasswordRef(ref); err != nil {
		return nil, err
	}
	if err := ValidateOnePasswordAccount(account); err != nil {
		return nil, err
	}
	opBin, err := ResolveOnePasswordBinary()
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), onePasswordReadTimeout)
	defer cancel()

	args := []string{"read", "--no-newline"}
	if account != "" {
		args = append(args, "--account", account)
	}
	args = append(args, "--", ref)

	cmd := exec.CommandContext(ctx, opBin, args...)
	cmd.Env = buildOnePasswordEnv(opBin)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &limitedWriter{w: &stdout, limit: maxOnePasswordSecretBytes + 1}
	cmd.Stderr = &limitedWriter{w: &stderr, limit: 4096}

	if err := cmd.Run(); err != nil {
		return nil, classifyOpRunError(ctx, ref, stderr.String(), err)
	}
	if stdout.Len() > maxOnePasswordSecretBytes {
		return nil, fmt.Errorf("1Password secret %q exceeded %d byte limit", ref, maxOnePasswordSecretBytes)
	}
	val := bytes.TrimRight(stdout.Bytes(), "\r\n")
	if len(val) == 0 {
		return nil, fmt.Errorf("1Password secret %q resolved to empty value", ref)
	}
	out := make([]byte, len(val))
	copy(out, val)
	for i := range val {
		val[i] = 0
	}
	return out, nil
}

// DiscoverOnePasswordItems lists 1Password item titles and vault names ONLY via
// `op item list --format=json`. It NEVER reads any secret value and MUST only
// be called on explicit operator setup actions (never in background status
// polling, because listing vaults/items can raise an unlock prompt).
func DiscoverOnePasswordItems(ctx context.Context, account string) ([]OnePasswordItemMeta, error) {
	if account != "" {
		if err := ValidateOnePasswordAccount(account); err != nil {
			return nil, err
		}
	}
	opBin, err := ResolveOnePasswordBinary()
	if err != nil {
		return nil, err
	}
	runCtx, cancel := context.WithTimeout(ctx, onePasswordDiscoverTimeout)
	defer cancel()

	args := []string{"item", "list", "--format=json"}
	if account != "" {
		args = append(args, "--account", account)
	}

	cmd := exec.CommandContext(runCtx, opBin, args...)
	cmd.Env = buildOnePasswordEnv(opBin)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &limitedWriter{w: &stdout, limit: maxOnePasswordListBytes + 1}
	cmd.Stderr = &limitedWriter{w: &stderr, limit: 4096}

	if err := cmd.Run(); err != nil {
		return nil, classifyOpRunError(runCtx, "", stderr.String(), err)
	}
	if stdout.Len() > maxOnePasswordListBytes {
		return nil, &OnePasswordError{Kind: OpErrOther, Detail: "op item list output exceeded size limit"}
	}
	var rawItems []struct {
		ID       string `json:"id"`
		Title    string `json:"title"`
		Category string `json:"category"`
		Vault    struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"vault"`
	}
	if err := json.Unmarshal(bytes.TrimSpace(stdout.Bytes()), &rawItems); err != nil {
		return nil, &OnePasswordError{Kind: OpErrOther, Detail: fmt.Sprintf("parse op item list JSON: %v", err)}
	}
	out := make([]OnePasswordItemMeta, 0, len(rawItems))
	for _, it := range rawItems {
		title := strings.TrimSpace(it.Title)
		vault := strings.TrimSpace(it.Vault.Name)
		if title == "" || vault == "" {
			continue
		}
		out = append(out, OnePasswordItemMeta{
			ID:       strings.TrimSpace(it.ID),
			Title:    title,
			Vault:    vault,
			Category: strings.TrimSpace(it.Category),
		})
	}
	return out, nil
}

// DiscoverMatchingOnePasswordItems lists 1Password item titles only (never
// reading values) and returns candidates related to connectorName ranked by
// `host/connector/readiness.ail`.
func DiscoverMatchingOnePasswordItems(ctx context.Context, connectorName, account string) ([]OnePasswordItemMatch, error) {
	items, err := DiscoverOnePasswordItems(ctx, account)
	if err != nil {
		return nil, err
	}
	return MatchOnePasswordItems(connectorName, items)
}

func classifyOpRunError(ctx context.Context, ref, rawStderr string, runErr error) error {
	detail := strings.TrimSpace(rawStderr)
	if nl := strings.IndexAny(detail, "\r\n"); nl >= 0 {
		detail = strings.TrimSpace(detail[:nl])
	}
	if detail == "" && runErr != nil {
		detail = runErr.Error()
	}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return &OnePasswordError{
			Kind:   OpErrLockedOrTimeout,
			Ref:    ref,
			Detail: "approval or unlock timed out",
		}
	}
	kind, err := ClassifyOnePasswordError(detail)
	if err != nil || kind == "" {
		// Fallback only if AILANG worker itself cannot be invoked.
		low := strings.ToLower(detail)
		switch {
		case strings.Contains(low, "not found on path") || strings.Contains(low, "executable file not found"):
			kind = OpErrNotInstalled
		case strings.Contains(low, "locked") || strings.Contains(low, "timed out") || strings.Contains(low, "deadline exceeded") || strings.Contains(low, "not signed in") || strings.Contains(low, "authorization"):
			kind = OpErrLockedOrTimeout
		case strings.Contains(low, "isn't an item") || strings.Contains(low, "not found") || strings.Contains(low, "doesn't exist") || strings.Contains(low, "no vault"):
			kind = OpErrItemNotFound
		default:
			kind = OpErrOther
		}
	}
	return &OnePasswordError{
		Kind:   kind,
		Ref:    ref,
		Detail: detail,
	}
}

func buildOnePasswordEnv(opBin string) []string {
	env := buildConnectorEnv(nil)
	env = augmentEnvPath(env, []string{filepath.Dir(opBin), "/opt/homebrew/bin", "/usr/local/bin"})
	if tok := strings.TrimSpace(os.Getenv("OP_SERVICE_ACCOUNT_TOKEN")); tok != "" {
		return append(env, "OP_SERVICE_ACCOUNT_TOKEN="+tok)
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		saPath := filepath.Join(home, onePasswordServiceTokenFile)
		if tok, err := readFile0600Secret(saPath, ""); err == nil && len(tok) > 0 {
			env = append(env, "OP_SERVICE_ACCOUNT_TOKEN="+string(tok))
			for i := range tok {
				tok[i] = 0
			}
		}
	}
	return env
}
