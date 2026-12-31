// Package githubapp mints short-lived, single-repository-scoped GitHub App
// installation tokens for host-side scheduler delivery (git push/fetch and gh
// PR operations).
//
// Security invariants:
//   - The GitHub App private key lives only in an operator-owned 0600 file
//     outside any episode worktree and is never forwarded to agent processes.
//   - Every minted token is scoped to a single repository and minimal
//     permissions (contents/pull_requests write for delivery, read-only for
//     fetches).
//   - Tokens are injected exclusively via child process environment variables
//     (GIT_CONFIG_* for git, GH_TOKEN for gh), never via argv or on-disk git
//     config, and are never included in error messages.
package githubapp

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Schema identifies the versioned GitHub App delivery config format.
const Schema = "world/github-app/v1"

// DefaultAPIBaseURL is the production GitHub REST API base URL.
const DefaultAPIBaseURL = "https://api.github.com"

// DefaultConfigFilename is the sibling file beside world.db.
const DefaultConfigFilename = "github-app.json"

// ErrNotConfigured indicates that no GitHub App config file exists at the
// configured path.
var ErrNotConfigured = errors.New("githubapp: not configured")

// Config holds the operator's GitHub App identity and private key path.
type Config struct {
	Schema              string `json:"schema"`
	AppID               string `json:"app_id"`
	PrivateKeyPath      string `json:"private_key_path"`
	APIBaseURL          string `json:"api_base_url,omitempty"`
	FallbackToAmbientGH *bool  `json:"fallback_to_ambient_gh,omitempty"`
}

// DefaultConfigPath returns <dir(dbPath)>/github-app.json, or "" when dbPath is empty.
func DefaultConfigPath(dbPath string) string {
	if strings.TrimSpace(dbPath) == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(dbPath), DefaultConfigFilename)
}

// FallbackEnabled reports whether repositories where the GitHub App is not
// installed (HTTP 404) should fall back to ambient gh/git authentication.
// Defaults to true so partial rollout across repositories does not disrupt
// existing schedules.
func (c Config) FallbackEnabled() bool {
	if c.FallbackToAmbientGH == nil {
		return true
	}
	return *c.FallbackToAmbientGH
}

// EffectiveAPIBaseURL returns the trimmed API base URL or DefaultAPIBaseURL.
func (c Config) EffectiveAPIBaseURL() string {
	u := strings.TrimRight(strings.TrimSpace(c.APIBaseURL), "/")
	if u == "" {
		return DefaultAPIBaseURL
	}
	return u
}

// LoadConfig reads and validates a GitHub App config file and its RSA private
// key. If the config file does not exist, it returns ErrNotConfigured.
func LoadConfig(path string) (Config, *rsa.PrivateKey, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return Config{}, nil, ErrNotConfigured
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Config{}, nil, ErrNotConfigured
		}
		return Config{}, nil, fmt.Errorf("githubapp: read config: %w", err)
	}
	var cfg Config
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return Config{}, nil, fmt.Errorf("githubapp: parse config: %w", err)
	}
	if cfg.Schema != "" && cfg.Schema != Schema {
		return Config{}, nil, fmt.Errorf("githubapp: unsupported schema %q (want %q)", cfg.Schema, Schema)
	}
	cfg.AppID = strings.TrimSpace(cfg.AppID)
	if cfg.AppID == "" {
		return Config{}, nil, fmt.Errorf("githubapp: app_id is required")
	}
	cfg.PrivateKeyPath = strings.TrimSpace(cfg.PrivateKeyPath)
	if cfg.PrivateKeyPath == "" {
		return Config{}, nil, fmt.Errorf("githubapp: private_key_path is required")
	}
	if !filepath.IsAbs(cfg.PrivateKeyPath) {
		cfg.PrivateKeyPath = filepath.Join(filepath.Dir(path), cfg.PrivateKeyPath)
	}
	key, err := loadPrivateKeyFile(cfg.PrivateKeyPath)
	if err != nil {
		return Config{}, nil, err
	}
	return cfg, key, nil
}

func loadPrivateKeyFile(path string) (*rsa.PrivateKey, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("githubapp: stat private key: %w", err)
	}
	if info.IsDir() {
		return nil, fmt.Errorf("githubapp: private key path is a directory")
	}
	if info.Mode().Perm()&0o077 != 0 {
		return nil, fmt.Errorf("githubapp: private key permissions %#o are too open (require 0600)", info.Mode().Perm())
	}
	pemBytes, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("githubapp: read private key: %w", err)
	}
	return ParseRSAPrivateKeyPEM(pemBytes)
}

// ParseRSAPrivateKeyPEM parses either a PKCS#1 ("RSA PRIVATE KEY") or PKCS#8
// ("PRIVATE KEY") PEM-encoded RSA private key.
func ParseRSAPrivateKeyPEM(pemBytes []byte) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode(pemBytes)
	if block == nil {
		return nil, fmt.Errorf("githubapp: private key is not valid PEM")
	}
	if k, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return k, nil
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("githubapp: parse RSA private key: %w", err)
	}
	rsaKey, ok := parsed.(*rsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("githubapp: private key is not RSA")
	}
	return rsaKey, nil
}
