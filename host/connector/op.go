package connector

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
)

const (
	onePasswordReadTimeout      = 20 * time.Second
	maxOnePasswordRefLen        = 256
	maxOnePasswordAccountLen    = 128
	maxOnePasswordSecretBytes   = 64 * 1024
	onePasswordServiceTokenFile = ".ailang-world/secrets/op-service-account.token"
)

// opBinaryOverride is an internal test seam to point 1Password resolution at a
// deterministic stub binary without touching the host's real 1Password vault.
var opBinaryOverride string

// ValidateOnePasswordRef validates a 1Password secret reference of the form
// `op://<vault>/<item>/<field>` (or `op://<vault>/<item>/<section>/<field>`).
func ValidateOnePasswordRef(ref string) error {
	if len(ref) == 0 || len(ref) > maxOnePasswordRefLen {
		return fmt.Errorf("1Password ref length must be 1..%d", maxOnePasswordRefLen)
	}
	if !strings.HasPrefix(ref, "op://") {
		return fmt.Errorf("1Password ref %q must start with op://", ref)
	}
	for _, r := range ref {
		if r < 0x20 || r == 0x7f {
			return errors.New("1Password ref contains control characters")
		}
	}
	rest := strings.TrimPrefix(ref, "op://")
	parts := strings.Split(rest, "/")
	if len(parts) < 3 {
		return fmt.Errorf("1Password ref %q must have format op://<vault>/<item>/<field>", ref)
	}
	for _, p := range parts {
		if strings.TrimSpace(p) == "" || p == "." || p == ".." {
			return fmt.Errorf("1Password ref %q contains empty or traversal segment", ref)
		}
	}
	return nil
}

// ValidateOnePasswordAccount validates an optional 1Password account shorthand/URL.
func ValidateOnePasswordAccount(account string) error {
	if account == "" {
		return nil
	}
	if len(account) > maxOnePasswordAccountLen {
		return fmt.Errorf("1Password account exceeds %d chars", maxOnePasswordAccountLen)
	}
	if strings.HasPrefix(account, "-") {
		return errors.New("1Password account must not start with '-'")
	}
	for _, r := range account {
		if r <= 0x20 || r >= 0x7f {
			return errors.New("1Password account contains invalid characters")
		}
	}
	return nil
}

// ResolveOnePasswordBinary locates the 1Password CLI (`op`) on PATH or standard
// macOS/Linux install paths without invoking it.
func ResolveOnePasswordBinary() (string, error) {
	if opBinaryOverride != "" {
		if info, err := os.Stat(opBinaryOverride); err == nil && !info.IsDir() && info.Mode()&0o111 != 0 {
			return opBinaryOverride, nil
		}
		return "", fmt.Errorf("1Password CLI override %q is not executable", opBinaryOverride)
	}
	if p, err := exec.LookPath("op"); err == nil && p != "" {
		return p, nil
	}
	for _, cand := range []string{"/opt/homebrew/bin/op", "/usr/local/bin/op"} {
		if info, err := os.Stat(cand); err == nil && !info.IsDir() && info.Mode()&0o111 != 0 {
			return cand, nil
		}
	}
	return "", errors.New("1Password CLI (op) not found on PATH, /opt/homebrew/bin, or /usr/local/bin")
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
		detail := strings.TrimSpace(stderr.String())
		if nl := strings.IndexAny(detail, "\r\n"); nl >= 0 {
			detail = strings.TrimSpace(detail[:nl])
		}
		if detail != "" {
			return nil, fmt.Errorf("op read %q failed: %s", ref, detail)
		}
		return nil, fmt.Errorf("op read %q failed: %w", ref, err)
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
