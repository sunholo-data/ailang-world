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
	TransportGHTriage       = "gh-triage"
	TransportAilangMessages = "ailang-messages"
	TransportWorldInspect   = "world-inspect"
	TransportDocparse       = "docparse"
	TransportHTTP           = "http"
)

// Tool modes supported by world/connector/v1.
const (
	ModeRead  = "read"
	ModeDraft = "draft"
	ModeWrite = "write"
)

// SecretProviderFile0600 reads a secret on demand from a mode-0600 regular
// file outside the working repository tree and injects its trimmed contents.
const SecretProviderFile0600 = "file0600"

// SecretProviderFile0600Path verifies a mode-0600 regular credential file
// outside the working repository tree (e.g. GCP ADC or service account JSON)
// and injects its resolved absolute path into the connector environment while
// redacting its file contents from all responses and errors.
const SecretProviderFile0600Path = "file0600_path"

// SecretProviderOnePassword resolves an `op://vault/item/field` secret reference
// on demand via the 1Password CLI (`op read --no-newline`), keeping zero
// plaintext secret files on disk while redacting all resolved bytes on return.
const SecretProviderOnePassword = "op"

// Config is a validated world/connector/v1 host configuration.
type Config struct {
	Schema    string                `json:"schema"`
	Name      string                `json:"name"`
	Transport string                `json:"transport"`
	Command   []string              `json:"command,omitempty"`
	URL       string                `json:"url,omitempty"`
	Headers   map[string]string     `json:"headers,omitempty"`
	Env       map[string]string     `json:"env,omitempty"`
	TimeoutMS int                   `json:"timeout_ms,omitempty"`
	Secrets   map[string]SecretSpec `json:"secrets,omitempty"`
	Tools     map[string]ToolSpec   `json:"tools"`

	// MessagesStore names the store the built-in ailang-messages connector opens
	// (D-WORLD-148 = A). Unset loads, and every tool that opens the store refuses.
	MessagesStore *MessagesStore `json:"messages_store,omitempty"`

	// MessagesBinary optionally names an explicit absolute path to the binary
	// implementing `messages` (e.g. `ailang-ops`) for the built-in
	// ailang-messages connector. When set, it overrides the daemon's pinned
	// `--tool-ailang-bin` so language-only AILANG v1.6.1+ pins stay decoupled
	// from the private `ailang-ops` binary.
	MessagesBinary string `json:"messages_bin,omitempty"`

	// Repo optionally configures a default/pinned "owner/name" repository for
	// built-in gh-triage connectors.
	Repo string `json:"repo,omitempty"`

	// AllowedRepos optionally restricts a built-in gh-triage connector to an
	// explicit allowlist of "owner/name" repositories.
	AllowedRepos []string `json:"allowed_repos,omitempty"`

	// SessionScoped keeps one stdio MCP child process warm for the lifetime of
	// a Gateway session instead of respawning per tool call (essential for
	// stateful headless browser sessions).
	SessionScoped bool `json:"session_scoped,omitempty"`

	// AllowedDomains optionally restricts browser/URL arguments (`url`,
	// `target_url`, `href`) to an explicit fail-closed allowlist of hostnames
	// (exact domain, `*.example.com`, or explicit `localhost`/`127.0.0.1`).
	AllowedDomains []string `json:"allowed_domains,omitempty"`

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
	Ref      string `json:"ref,omitempty"`
	Account  string `json:"account,omitempty"`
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
	case TransportGHTriage:
		// Built-in gh-backed narrowly-scoped issue labeling connector.
	case TransportAilangMessages:
		// Built-in ailang-messages connector (W3-4).
	case TransportWorldInspect:
		// Built-in read-only world-inspect + loopback screenshot connector (W3-5).
	case TransportDocparse:
		// Built-in offline worktree-confined docparse connector.
	case TransportHTTP:
		if _, err := validateHTTPConnectorURL(cfg.URL); err != nil {
			return nil, fmt.Errorf("http connector: %w", err)
		}
	default:
		return nil, fmt.Errorf("unsupported transport %q (want %q, %q, %q, %q, %q, %q, or %q)", cfg.Transport, TransportStdio, TransportGHRead, TransportGHTriage, TransportAilangMessages, TransportWorldInspect, TransportDocparse, TransportHTTP)
	}
	if cfg.MessagesStore != nil && cfg.Transport != TransportAilangMessages {
		return nil, fmt.Errorf("messages_store is only valid with transport %q", TransportAilangMessages)
	}
	if cfg.MessagesBinary != "" {
		if cfg.Transport != TransportAilangMessages {
			return nil, fmt.Errorf("messages_bin is only valid with transport %q", TransportAilangMessages)
		}
		if !filepath.IsAbs(cfg.MessagesBinary) {
			return nil, fmt.Errorf("messages_bin %q must be an absolute path", cfg.MessagesBinary)
		}
	}
	if (cfg.Repo != "" || len(cfg.AllowedRepos) > 0) && cfg.Transport != TransportGHTriage {
		return nil, fmt.Errorf("repo/allowed_repos is only valid with transport %q", TransportGHTriage)
	}
	if cfg.SessionScoped && cfg.Transport != TransportStdio {
		return nil, fmt.Errorf("session_scoped is only valid with transport %q", TransportStdio)
	}
	for _, domain := range cfg.AllowedDomains {
		if err := validateAllowedDomainPattern(domain); err != nil {
			return nil, fmt.Errorf("invalid allowed_domains entry %q: %w", domain, err)
		}
	}
	if cfg.Repo != "" && !isValidGHRepo(cfg.Repo) {
		return nil, fmt.Errorf("invalid repo %q (want owner/name)", cfg.Repo)
	}
	if len(cfg.AllowedRepos) > 0 {
		foundDefault := cfg.Repo == ""
		for _, r := range cfg.AllowedRepos {
			if !isValidGHRepo(r) {
				return nil, fmt.Errorf("invalid allowed_repos entry %q (want owner/name)", r)
			}
			if r == cfg.Repo {
				foundDefault = true
			}
		}
		if !foundDefault {
			return nil, fmt.Errorf("repo %q is not in allowed_repos", cfg.Repo)
		}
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
		switch spec.Provider {
		case SecretProviderFile0600, SecretProviderFile0600Path:
			if !filepath.IsAbs(spec.Path) {
				return nil, fmt.Errorf("secret %q: path %q must be absolute", envName, spec.Path)
			}
		case SecretProviderOnePassword:
			if err := ValidateOnePasswordRef(spec.Ref); err != nil {
				return nil, fmt.Errorf("secret %q: %w", envName, err)
			}
			if err := ValidateOnePasswordAccount(spec.Account); err != nil {
				return nil, fmt.Errorf("secret %q: %w", envName, err)
			}
		default:
			return nil, fmt.Errorf("secret %q: unsupported provider %q (want %q, %q, or %q)", envName, spec.Provider, SecretProviderFile0600, SecretProviderFile0600Path, SecretProviderOnePassword)
		}
	}
	if len(cfg.Env) > 0 && cfg.Transport != TransportStdio {
		return nil, fmt.Errorf("env is only valid with transport %q", TransportStdio)
	}
	for k, v := range cfg.Env {
		if !isSafeConnectorEnvKey(k) {
			return nil, fmt.Errorf("invalid connector env key %q", k)
		}
		if _, dupSecret := cfg.Secrets[k]; dupSecret {
			return nil, fmt.Errorf("connector env key %q collides with secrets", k)
		}
		if strings.ContainsAny(v, "\x00\r\n") {
			return nil, fmt.Errorf("connector env %q contains control characters", k)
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
		if cfg.Transport == TransportGHTriage {
			if toolName != ghTriageToolLabelIssue {
				return nil, fmt.Errorf("gh-triage only supports tool %q, got %q", ghTriageToolLabelIssue, toolName)
			}
			if tool.Mode != ModeWrite {
				return nil, fmt.Errorf("gh-triage tool %q must have mode %q", toolName, ModeWrite)
			}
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
// When Provider is SecretProviderFile0600Path, Value holds the verified file path
// and RedactExtra holds the file's raw contents so they are also scrubbed on output.
type ResolvedSecret struct {
	EnvName     string
	Value       []byte
	RedactExtra []byte
}

func isSafeConnectorEnvKey(k string) bool {
	if k == "" || len(k) > 64 {
		return false
	}
	for i := 0; i < len(k); i++ {
		c := k[i]
		ok := (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9' && i > 0) || c == '_'
		if !ok {
			return false
		}
	}
	switch {
	case k == "PATH", k == "HOME", k == "USER", k == "TMPDIR", k == "IFS", k == "NODE_OPTIONS":
		return false
	case strings.HasPrefix(k, "LD_"), strings.HasPrefix(k, "DYLD_"):
		return false
	}
	return true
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
		if spec.Provider == SecretProviderOnePassword {
			val, err := ReadOnePasswordSecret(spec.Ref, spec.Account)
			if err != nil {
				return nil, fmt.Errorf("connector %s: secret %s: %w", c.Name, name, err)
			}
			out = append(out, ResolvedSecret{EnvName: name, Value: val})
			continue
		}
		val, resolvedPath, err := readFile0600SecretWithPath(spec.Path, repoRoot)
		if err != nil {
			return nil, fmt.Errorf("connector %s: secret %s: %w", c.Name, name, err)
		}
		if spec.Provider == SecretProviderFile0600Path {
			out = append(out, ResolvedSecret{EnvName: name, Value: []byte(resolvedPath), RedactExtra: val})
		} else {
			out = append(out, ResolvedSecret{EnvName: name, Value: val})
		}
	}
	return out, nil
}

func readFile0600Secret(path, repoRoot string) ([]byte, error) {
	data, _, err := readFile0600SecretWithPath(path, repoRoot)
	return data, err
}

func readFile0600SecretWithPath(path, repoRoot string) ([]byte, string, error) {
	if !filepath.IsAbs(path) {
		return nil, "", fmt.Errorf("secret file %q is not absolute", path)
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return nil, "", fmt.Errorf("resolve secret file %q: %w", path, err)
	}
	if repoRoot != "" {
		resolvedRoot, err := filepath.EvalSymlinks(repoRoot)
		if err != nil {
			return nil, "", fmt.Errorf("resolve repo root %q: %w", repoRoot, err)
		}
		rel, err := filepath.Rel(resolvedRoot, resolved)
		if err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return nil, "", fmt.Errorf("secret file %q must not live inside working tree %q", path, repoRoot)
		}
	}
	info, err := os.Lstat(resolved)
	if err != nil {
		return nil, "", fmt.Errorf("stat secret file %q: %w", path, err)
	}
	if !info.Mode().IsRegular() {
		return nil, "", fmt.Errorf("secret file %q is not a regular file", path)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		return nil, "", fmt.Errorf("secret file %q has mode %#o, want 0600", path, perm)
	}
	data, err := os.ReadFile(resolved)
	if err != nil {
		return nil, "", fmt.Errorf("read secret file %q: %w", path, err)
	}
	trimmed := []byte(strings.TrimRight(string(data), "\r\n"))
	if len(trimmed) == 0 {
		return nil, "", fmt.Errorf("secret file %q is empty", path)
	}
	return trimmed, resolved, nil
}

// Redact replaces every occurrence of any resolved secret in text with
// [REDACTED:<ENV_NAME>].
func Redact(text string, secrets []ResolvedSecret) string {
	out := text
	for _, s := range secrets {
		if len(s.RedactExtra) > 0 {
			out = strings.ReplaceAll(out, string(s.RedactExtra), "[REDACTED:"+s.EnvName+"]")
		}
		if len(s.Value) == 0 {
			continue
		}
		out = strings.ReplaceAll(out, string(s.Value), "[REDACTED:"+s.EnvName+"]")
	}
	return out
}
