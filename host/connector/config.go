// Package connector implements Row 277 (w-world-connectors): a host-side MCP
// connector gateway that mounts external MCP servers (or the built-in gh-read
// fallback, D-CONN-2 = A) behind default-deny tool allowlists, broker-enforced
// argument pinning (D-CONN-1 = A), blind host credentials, response redaction,
// and CLAIMED provenance recording.
package connector

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// SchemaV1 is the required schema tag for connector configuration files.
const SchemaV1 = "world/connector/v1"

// Transport types supported by world/connector/v1.
const (
	TransportStdio          = "stdio"
	TransportGHRead         = "gh-read"
	TransportAilangMessages = "ailang-messages"
	TransportWorldInspect   = "world-inspect"
	TransportDocparse       = "docparse"
	TransportHTTP           = "http"
	TransportChrome         = "chrome"
)

// Tool modes supported by world/connector/v1.
const (
	ModeRead  = "read"
	ModeDraft = "draft"
	ModeWrite = "write"
)

// SecretProviderFile0600 reads a secret on demand from a mode-0600 regular
// file outside the working repository tree.
const SecretProviderFile0600 = "file0600"

// Config is a validated world/connector/v1 host configuration.
type Config struct {
	Schema    string                `json:"schema"`
	Name      string                `json:"name"`
	Transport string                `json:"transport"`
	Command   []string              `json:"command,omitempty"`
	URL       string                `json:"url,omitempty"`
	Headers   map[string]string     `json:"headers,omitempty"`
	TimeoutMS int                   `json:"timeout_ms,omitempty"`
	Secrets   map[string]SecretSpec `json:"secrets,omitempty"`
	Tools     map[string]ToolSpec   `json:"tools"`

	// MessagesStore names the store the built-in ailang-messages connector opens
	// (D-WORLD-148 = A). Unset loads, and every tool that opens the store refuses.
	MessagesStore *MessagesStore `json:"messages_store,omitempty"`

	// Digest is the canonical "sha256:<hex>" of the raw config bytes as loaded.
	Digest string `json:"-"`
}

// MessagesStore selects the ailang messages backend: "local", or "gcp" with a project.
type MessagesStore struct {
	Backend string `json:"backend"`
	Project string `json:"project,omitempty"`
}

// SecretSpec declares one host-side secret injected into the connector process
// and redacted from every response and error returned to the agent.
type SecretSpec struct {
	Provider string `json:"provider"`
	Path     string `json:"path,omitempty"`
}

// ToolSpec declares one allowlisted tool exposed by a connector.
type ToolSpec struct {
	Mode        string            `json:"mode"`
	Description string            `json:"description,omitempty"`
	PinArgs     map[string]string `json:"pin_args,omitempty"`
}

// EpisodeContext supplies template variables resolved into pin_args and
// worktree confinement roots for local connectors.
type EpisodeContext struct {
	EpisodeID string
	Worktree  string
	RepoRoot  string
	RepoOwner string
	RepoName  string
	// PackageDir optionally narrows write-capable local connectors (such as
	// docparse convert) to outputs strictly inside this worktree-relative
	// package directory (Row 291 / M3 package:<dir> workers).
	PackageDir string
	// AppRunsDir optionally points to <worldDir>/app-runs so connectors (such as
	// TransportChrome in Row 323 M3) persist content-addressed world/app-run/v1
	// artifacts inspectable on /surface and /surface/app-runs/blob.
	AppRunsDir string
}

// LoadConfig reads, validates, and hashes a world/connector/v1 file.
// If expectedDigest is non-empty, it must match the file's sha256 digest.
func LoadConfig(path, expectedDigest string) (*Config, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("connector: read config %q: %w", path, err)
	}
	cfg, err := ParseConfig(raw)
	if err != nil {
		return nil, fmt.Errorf("connector: %s: %w", path, err)
	}
	if expectedDigest != "" && cfg.Digest != expectedDigest {
		return nil, fmt.Errorf("connector: %q digest %s does not match pinned %s", cfg.Name, cfg.Digest, expectedDigest)
	}
	return cfg, nil
}

// ParseConfig validates raw JSON bytes as a world/connector/v1 config.
func ParseConfig(raw []byte) (*Config, error) {
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	var cfg Config
	if err := dec.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	if cfg.Schema != SchemaV1 {
		return nil, fmt.Errorf("schema %q != %q", cfg.Schema, SchemaV1)
	}
	if !isValidName(cfg.Name) {
		return nil, fmt.Errorf("invalid connector name %q", cfg.Name)
	}
	switch cfg.Transport {
	case TransportStdio:
		if len(cfg.Command) == 0 || cfg.Command[0] == "" {
			return nil, errors.New("stdio connector requires non-empty command")
		}
		if !filepath.IsAbs(cfg.Command[0]) {
			return nil, fmt.Errorf("stdio command %q must be an absolute path", cfg.Command[0])
		}
	case TransportGHRead:
		// Built-in gh-backed read-only GitHub fallback (D-CONN-2 = A).
	case TransportAilangMessages:
		// Built-in ailang-messages connector (W3-4).
	case TransportWorldInspect:
		// Built-in read-only world-inspect + loopback screenshot connector (W3-5).
	case TransportDocparse:
		// Built-in offline worktree-confined docparse connector.
	case TransportChrome:
		// Built-in ephemeral-profile domain-allowlisted headless Chromium connector (Row 323 M3).
	case TransportHTTP:
		if _, err := validateHTTPConnectorURL(cfg.URL); err != nil {
			return nil, fmt.Errorf("http connector: %w", err)
		}
	default:
		return nil, fmt.Errorf("unsupported transport %q (want %q, %q, %q, %q, %q, %q, or %q)", cfg.Transport, TransportStdio, TransportGHRead, TransportAilangMessages, TransportWorldInspect, TransportDocparse, TransportHTTP, TransportChrome)
	}
	if cfg.MessagesStore != nil && cfg.Transport != TransportAilangMessages {
		return nil, fmt.Errorf("messages_store is only valid with transport %q", TransportAilangMessages)
	}
	if cfg.MessagesStore != nil && !cfg.MessagesStore.named() {
		return nil, fmt.Errorf(`messages_store backend %q project %q: want backend "local" with no project, or backend "gcp" with a Google Cloud project id`, cfg.MessagesStore.Backend, cfg.MessagesStore.Project)
	}
	if cfg.TimeoutMS < 0 || cfg.TimeoutMS > 60000 {
		return nil, fmt.Errorf("timeout_ms %d outside 0..60000", cfg.TimeoutMS)
	}
	if len(cfg.Tools) == 0 {
		return nil, errors.New("connector must allowlist at least one tool")
	}
	for envName, spec := range cfg.Secrets {
		if envName == "" || strings.Contains(envName, "=") {
			return nil, fmt.Errorf("invalid secret env name %q", envName)
		}
		if spec.Provider != SecretProviderFile0600 {
			return nil, fmt.Errorf("secret %q: unsupported provider %q (want %q)", envName, spec.Provider, SecretProviderFile0600)
		}
		if !filepath.IsAbs(spec.Path) {
			return nil, fmt.Errorf("secret %q: path %q must be absolute", envName, spec.Path)
		}
	}
	if cfg.Transport == TransportHTTP {
		if err := validateHTTPHeaders(cfg.Headers, cfg.Secrets); err != nil {
			return nil, fmt.Errorf("http connector: %w", err)
		}
	}
	for toolName, tool := range cfg.Tools {
		if !isValidName(toolName) {
			return nil, fmt.Errorf("invalid tool name %q", toolName)
		}
		switch tool.Mode {
		case ModeRead, ModeDraft, ModeWrite:
		default:
			return nil, fmt.Errorf("tool %q: invalid mode %q (want read, draft, or write)", toolName, tool.Mode)
		}
		if cfg.Transport == TransportGHRead && tool.Mode != ModeRead {
			return nil, fmt.Errorf("gh-read tool %q must have mode %q", toolName, ModeRead)
		}
		if cfg.Transport == TransportAilangMessages && !ModeAdmitted(toolName, tool.Mode) {
			return nil, fmt.Errorf("tool %q in mode %q: %w", toolName, tool.Mode, MessagesWriteRefused)
		}
		if cfg.Transport == TransportWorldInspect && tool.Mode != ModeRead {
			return nil, fmt.Errorf("world-inspect tool %q must have mode %q", toolName, ModeRead)
		}
		if cfg.Transport == TransportDocparse {
			switch toolName {
			case "parse", "formats":
				if tool.Mode != ModeRead {
					return nil, fmt.Errorf("docparse tool %q must have mode %q", toolName, ModeRead)
				}
			case "convert":
				if tool.Mode != ModeWrite && tool.Mode != ModeDraft {
					return nil, fmt.Errorf("docparse tool %q must have mode %q or %q", toolName, ModeWrite, ModeDraft)
				}
			}
		}
		if cfg.Transport == TransportChrome {
			switch toolName {
			case "screenshot", "dump_dom":
				if tool.Mode != ModeRead {
					return nil, fmt.Errorf("chrome tool %q must have mode %q", toolName, ModeRead)
				}
			case "download", "act":
				if tool.Mode != ModeWrite && tool.Mode != ModeDraft {
					return nil, fmt.Errorf("chrome tool %q must have mode %q or %q", toolName, ModeWrite, ModeDraft)
				}
			default:
				return nil, fmt.Errorf("unsupported chrome tool %q (want \"screenshot\", \"dump_dom\", \"download\", or \"act\")", toolName)
			}
		}
	}
	sum := sha256.Sum256(raw)
	cfg.Digest = "sha256:" + hex.EncodeToString(sum[:])
	return &cfg, nil
}

func isValidName(s string) bool {
	if s == "" || len(s) > 64 {
		return false
	}
	for _, r := range s {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.') {
			return false
		}
	}
	return true
}

// PinMismatchError reports that an agent supplied an argument value that
// conflicts with a connector's pinned argument (D-CONN-1 = A).
type PinMismatchError struct {
	Connector string
	Tool      string
	Arg       string
	Want      string
	Got       string
}

func (e *PinMismatchError) Error() string {
	return fmt.Sprintf("connector %s/%s: argument %q is pinned to %q (got %q)", e.Connector, e.Tool, e.Arg, e.Want, e.Got)
}

// ResolveArgs enforces pin_args for toolName under epCtx (D-CONN-1 = A):
//   - If a pinned argument is omitted (or empty), it is populated with the pinned value.
//   - If a pinned argument is supplied with a different value, ResolveArgs refuses
//     with *PinMismatchError naming the pinned value.
func (c *Config) ResolveArgs(toolName string, epCtx EpisodeContext, rawArgs map[string]any) (map[string]any, error) {
	tool, ok := c.Tools[toolName]
	if !ok {
		return nil, fmt.Errorf("connector %s: tool %q is not allowlisted", c.Name, toolName)
	}
	effective := make(map[string]any, len(rawArgs)+len(tool.PinArgs))
	for k, v := range rawArgs {
		effective[k] = v
	}
	keys := make([]string, 0, len(tool.PinArgs))
	for k := range tool.PinArgs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, argName := range keys {
		want, err := expandPinTemplate(tool.PinArgs[argName], epCtx)
		if err != nil {
			return nil, fmt.Errorf("connector %s/%s: pin %q: %w", c.Name, toolName, argName, err)
		}
		if supplied, exists := effective[argName]; exists && supplied != nil {
			got := fmt.Sprint(supplied)
			if got != "" && got != want {
				return nil, &PinMismatchError{
					Connector: c.Name,
					Tool:      toolName,
					Arg:       argName,
					Want:      want,
					Got:       got,
				}
			}
		}
		effective[argName] = want
	}
	return effective, nil
}

func expandPinTemplate(tmpl string, epCtx EpisodeContext) (string, error) {
	out := tmpl
	if strings.Contains(out, "${episode.repo_owner}") {
		if epCtx.RepoOwner == "" {
			return "", errors.New("episode repo_owner is not set")
		}
		out = strings.ReplaceAll(out, "${episode.repo_owner}", epCtx.RepoOwner)
	}
	if strings.Contains(out, "${episode.repo_name}") {
		if epCtx.RepoName == "" {
			return "", errors.New("episode repo_name is not set")
		}
		out = strings.ReplaceAll(out, "${episode.repo_name}", epCtx.RepoName)
	}
	if strings.Contains(out, "${") {
		return "", fmt.Errorf("unknown pin template variable in %q", tmpl)
	}
	return out, nil
}

// ResolvedSecret holds a single secret's env variable name and bytes for one call.
type ResolvedSecret struct {
	EnvName string
	Value   []byte
}

// ResolveSecrets reads all declared secrets on demand, enforcing outside-repo
// location and exact 0600 permissions on every read (matching host/broker/credential.go).
func (c *Config) ResolveSecrets(repoRoot string) ([]ResolvedSecret, error) {
	if len(c.Secrets) == 0 {
		return nil, nil
	}
	names := make([]string, 0, len(c.Secrets))
	for name := range c.Secrets {
		names = append(names, name)
	}
	sort.Strings(names)
	out := make([]ResolvedSecret, 0, len(names))
	for _, name := range names {
		spec := c.Secrets[name]
		val, err := readFile0600Secret(spec.Path, repoRoot)
		if err != nil {
			return nil, fmt.Errorf("connector %s: secret %s: %w", c.Name, name, err)
		}
		out = append(out, ResolvedSecret{EnvName: name, Value: val})
	}
	return out, nil
}

func readFile0600Secret(path, repoRoot string) ([]byte, error) {
	if !filepath.IsAbs(path) {
		return nil, fmt.Errorf("secret file %q is not absolute", path)
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return nil, fmt.Errorf("resolve secret file %q: %w", path, err)
	}
	if repoRoot != "" {
		resolvedRoot, err := filepath.EvalSymlinks(repoRoot)
		if err != nil {
			return nil, fmt.Errorf("resolve repo root %q: %w", repoRoot, err)
		}
		rel, err := filepath.Rel(resolvedRoot, resolved)
		if err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return nil, fmt.Errorf("secret file %q must not live inside working tree %q", path, repoRoot)
		}
	}
	info, err := os.Lstat(resolved)
	if err != nil {
		return nil, fmt.Errorf("stat secret file %q: %w", path, err)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("secret file %q is not a regular file", path)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		return nil, fmt.Errorf("secret file %q has mode %#o, want 0600", path, perm)
	}
	data, err := os.ReadFile(resolved)
	if err != nil {
		return nil, fmt.Errorf("read secret file %q: %w", path, err)
	}
	trimmed := []byte(strings.TrimRight(string(data), "\r\n"))
	if len(trimmed) == 0 {
		return nil, fmt.Errorf("secret file %q is empty", path)
	}
	return trimmed, nil
}

// Redact replaces every occurrence of any resolved secret in text with
// [REDACTED:<ENV_NAME>].
func Redact(text string, secrets []ResolvedSecret) string {
	out := text
	for _, s := range secrets {
		if len(s.Value) == 0 {
			continue
		}
		out = strings.ReplaceAll(out, string(s.Value), "[REDACTED:"+s.EnvName+"]")
	}
	return out
}
