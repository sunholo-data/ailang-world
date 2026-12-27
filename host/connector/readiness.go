package connector

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"

	"github.com/sunholo-data/ailang-world/host/ailworker"
)

//go:embed readiness.ail
var readinessAILSource []byte

var (
	readinessWorkerOnce sync.Once
	readinessWorker     *ailworker.Worker
)

func getReadinessWorker() *ailworker.Worker {
	readinessWorkerOnce.Do(func() {
		readinessWorker = ailworker.New("connector/readiness.ail", readinessAILSource)
	})
	return readinessWorker
}

// ReadinessStatus constants returned by the shared AILANG readiness check.
const (
	ReadinessReady        = "ready"
	ReadinessNotSetUp     = "not_set_up"
	ReadinessNotInstalled = "not_installed"
	ReadinessConfigError  = "config_error"
)

// ReadinessIssue names one exact field that prevents a connector from being Ready.
// Message NEVER contains any secret value or substring of one.
type ReadinessIssue struct {
	Field   string `json:"field"`
	Kind    string `json:"kind"`
	Message string `json:"message"`
}

// SecretSourceSummary describes where a connector's secret comes from without
// exposing any secret bytes or raw local file paths.
type SecretSourceSummary struct {
	EnvName    string `json:"env_name"`
	Provider   string `json:"provider"`
	SourceKind string `json:"source_kind"`   // "1password" | "file0600" | "file0600_path" | "none"
	Ref        string `json:"ref,omitempty"` // populated only for op:// references
}

// ReadinessReport is the shared readiness verdict used by app status, the call
// path, the assistant's connector context, and `ailang-worldd doctor`.
type ReadinessReport struct {
	Connector     string                `json:"connector"`
	Installed     bool                  `json:"installed"`
	Ready         bool                  `json:"ready"`
	Status        string                `json:"status"`
	SecretStatus  string                `json:"secret_status"`
	SecretSource  string                `json:"secret_source"`
	SecretSources []SecretSourceSummary `json:"secret_sources,omitempty"`
	Issues        []ReadinessIssue      `json:"issues"`
	VerifiedLive  bool                  `json:"verified_live"`
	VerifiedAt    string                `json:"verified_at,omitempty"`
	LastStatus    string                `json:"last_status,omitempty"`
	LastError     string                `json:"last_error,omitempty"`
	LastErrorAt   string                `json:"last_error_at,omitempty"`
	ConfigError   string                `json:"config_error,omitempty"`
}

// NotReadyError formats a concise, actionable refusal naming the exact field(s)
// to fix without ever revealing any secret value.
func (r ReadinessReport) NotReadyError() error {
	if r.Ready {
		return nil
	}
	if !r.Installed {
		return fmt.Errorf("connector %q is not set up (not installed)", r.Connector)
	}
	if r.ConfigError != "" {
		return fmt.Errorf("connector %q config error: %s", r.Connector, r.ConfigError)
	}
	if len(r.Issues) == 0 {
		return fmt.Errorf("connector %q is not set up (%s)", r.Connector, r.Status)
	}
	parts := make([]string, 0, len(r.Issues))
	for _, iss := range r.Issues {
		if iss.Message != "" {
			parts = append(parts, iss.Message)
		} else {
			parts = append(parts, fmt.Sprintf("%s (%s)", iss.Field, iss.Kind))
		}
	}
	return fmt.Errorf("connector %q is not set up: %s", r.Connector, strings.Join(parts, "; "))
}

// ReadinessOptions configures filesystem/state context for EvaluateReadiness.
type ReadinessOptions struct {
	RepoRoot      string
	ConnectorsDir string
}

// IsPlaceholder delegates placeholder/empty detection live to the Z3-verified
// AILANG module `host/connector/readiness.ail`. Never echoes value.
func IsPlaceholder(value string) (bool, error) {
	var res struct {
		IsPlaceholder bool `json:"is_placeholder"`
	}
	if err := callPolicyJSON(getReadinessWorker(), "checkPlaceholder", map[string]any{"value": value}, &res); err != nil {
		return false, err
	}
	return res.IsPlaceholder, nil
}

// ClassifyOnePasswordError delegates 1Password CLI error classification live to
// the Z3-verified AILANG module `host/connector/readiness.ail`.
func ClassifyOnePasswordError(stderr string) (string, error) {
	var res struct {
		Kind string `json:"kind"`
	}
	if err := callPolicyJSON(getReadinessWorker(), "classifyOpError", map[string]any{"stderr": stderr}, &res); err != nil {
		return "", err
	}
	return res.Kind, nil
}

// OnePasswordItemMeta holds title/vault metadata from `op item list --format=json`.
// It NEVER holds any secret value.
type OnePasswordItemMeta struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Vault    string `json:"vault"`
	Category string `json:"category"`
}

// OnePasswordItemMatch is one candidate 1Password item matched by title only.
type OnePasswordItemMatch struct {
	ID             string `json:"id"`
	Title          string `json:"title"`
	Vault          string `json:"vault"`
	Category       string `json:"category"`
	Score          int    `json:"score"`
	SuggestedField string `json:"suggested_field"`
	Ref            string `json:"ref"`
}

// MatchOnePasswordItems ranks candidate 1Password item titles for connectorName
// via `host/connector/readiness.ail` without reading any secret values.
func MatchOnePasswordItems(connectorName string, items []OnePasswordItemMeta) ([]OnePasswordItemMatch, error) {
	payload, err := json.Marshal(map[string]any{
		"connector": connectorName,
		"items":     items,
	})
	if err != nil {
		return nil, err
	}
	var res struct {
		OK      bool                   `json:"ok"`
		Error   string                 `json:"error,omitempty"`
		Matches []OnePasswordItemMatch `json:"matches"`
	}
	if err := callPolicyJSON(getReadinessWorker(), "matchOnePasswordItems", map[string]any{"raw": string(payload)}, &res); err != nil {
		return nil, err
	}
	if !res.OK {
		return nil, errors.New(res.Error)
	}
	sort.Slice(res.Matches, func(i, j int) bool {
		if res.Matches[i].Score != res.Matches[j].Score {
			return res.Matches[i].Score > res.Matches[j].Score
		}
		if res.Matches[i].Title != res.Matches[j].Title {
			return res.Matches[i].Title < res.Matches[j].Title
		}
		return res.Matches[i].Vault < res.Matches[j].Vault
	})
	return res.Matches, nil
}

var headerSecretTemplateRe = regexp.MustCompile(`\$\{secret\.[A-Za-z0-9_]+\}`)

// EvaluateReadiness runs the single shared connector readiness check:
//   - Thin Go I/O probes command executability, secret file existence/mode/empty/
//     placeholder status (in memory only, zeroed immediately, never echoed),
//     1Password CLI presence (never invoking `op` or listing vaults!), and
//     persisted live verification status.
//   - Pure AILANG (`host/connector/readiness.ail`) classifies placeholders,
//     readiness status, exact field issues, and secret source summary.
func EvaluateReadiness(cfg *Config, opts ReadinessOptions) (ReadinessReport, error) {
	if cfg == nil {
		return ReadinessReport{
			Installed: false,
			Ready:     false,
			Status:    ReadinessNotInstalled,
			Issues:    []ReadinessIssue{},
		}, nil
	}

	// 1. Collect sorted env entries (non-secret).
	envKeys := make([]string, 0, len(cfg.Env))
	for k := range cfg.Env {
		envKeys = append(envKeys, k)
	}
	sort.Strings(envKeys)
	envEntries := make([]map[string]any, 0, len(envKeys))
	for _, k := range envKeys {
		envEntries = append(envEntries, map[string]any{
			"key":   k,
			"value": cfg.Env[k],
		})
	}

	// 2. Collect sorted HTTP header entries, stripping valid ${secret.*} tokens
	// so only literal text is inspected for empty/placeholder values.
	headerKeys := make([]string, 0, len(cfg.Headers))
	for k := range cfg.Headers {
		headerKeys = append(headerKeys, k)
	}
	sort.Strings(headerKeys)
	headerEntries := make([]map[string]any, 0, len(headerKeys))
	for _, k := range headerKeys {
		rawVal := cfg.Headers[k]
		literal := strings.TrimSpace(headerSecretTemplateRe.ReplaceAllString(rawVal, ""))
		// If a header is purely `${secret.FOO}` (no scheme prefix), keep a non-empty sentinel
		// so it isn't flagged as empty; secret readiness is checked under secrets.<FOO>.
		if literal == "" && headerSecretTemplateRe.MatchString(rawVal) {
			literal = "secret-ref"
		}
		headerEntries = append(headerEntries, map[string]any{
			"name":  k,
			"value": literal,
		})
	}

	// 3. Check stdio command executable availability (read-only stat/LookPath).
	cmdMissing := false
	if cfg.Transport == TransportStdio && len(cfg.Command) > 0 {
		cmdMissing = !isStdioCommandAvailable(cfg.Command)
	}

	// 4. Probe secrets without ever leaking secret bytes or invoking `op`.
	secretNames := make([]string, 0, len(cfg.Secrets))
	for name := range cfg.Secrets {
		secretNames = append(secretNames, name)
	}
	sort.Strings(secretNames)
	secretEntries := make([]map[string]any, 0, len(secretNames))
	secretSources := make([]SecretSourceSummary, 0, len(secretNames))
	for _, name := range secretNames {
		spec := cfg.Secrets[name]
		state, err := probeSecretReadinessState(spec, opts.RepoRoot)
		if err != nil {
			return ReadinessReport{}, err
		}
		secretEntries = append(secretEntries, map[string]any{
			"env_name": name,
			"provider": spec.Provider,
			"state":    state,
		})
		src := SecretSourceSummary{
			EnvName:    name,
			Provider:   spec.Provider,
			SourceKind: providerSourceKind(spec.Provider),
		}
		if spec.Provider == SecretProviderOnePassword {
			src.Ref = spec.Ref
		}
		secretSources = append(secretSources, src)
	}

	// 5. Read persisted live verification status (never claims verified if digest changed).
	vrec := ReadVerifyRecord(opts.ConnectorsDir, cfg.Name, cfg.Digest)

	inPayload, err := json.Marshal(map[string]any{
		"installed":       true,
		"config_error":    "",
		"transport":       cfg.Transport,
		"url":             cfg.URL,
		"command":         cfg.Command,
		"command_missing": cmdMissing,
		"env":             envEntries,
		"headers":         headerEntries,
		"secrets":         secretEntries,
		"verified_live":   vrec.VerifiedLive,
		"verified_at":     vrec.VerifiedAt,
	})
	if err != nil {
		return ReadinessReport{}, err
	}

	var rep ReadinessReport
	if err := callPolicyJSON(getReadinessWorker(), "evaluateReadiness", map[string]any{"raw": string(inPayload)}, &rep); err != nil {
		return ReadinessReport{}, err
	}
	rep.Connector = cfg.Name
	rep.Installed = true
	rep.SecretSources = secretSources
	rep.LastStatus = vrec.LastStatus
	rep.LastError = vrec.LastError
	rep.LastErrorAt = vrec.LastErrorAt
	if rep.Issues == nil {
		rep.Issues = []ReadinessIssue{}
	}
	return rep, nil
}

func providerSourceKind(provider string) string {
	switch provider {
	case SecretProviderOnePassword:
		return "1password"
	case SecretProviderFile0600:
		return "file0600"
	case SecretProviderFile0600Path:
		return "file0600_path"
	case "":
		return "none"
	default:
		return "unknown"
	}
}

func isStdioCommandAvailable(command []string) bool {
	if len(command) == 0 || strings.TrimSpace(command[0]) == "" {
		return false
	}
	bin := command[0]
	if !isExecutableFile(bin) {
		return false
	}
	// If command uses `/usr/bin/env [NAME=value ...] <tool> ...`, verify <tool> is available.
	if filepath.Base(bin) == "env" {
		args := command[1:]
		for len(args) > 0 && strings.Contains(args[0], "=") && !strings.HasPrefix(args[0], "-") {
			args = args[1:]
		}
		if len(args) == 0 {
			return false // env with no program only prints its environment
		}
		target := strings.TrimSpace(args[0])
		if target == "" || strings.HasPrefix(target, "-") {
			return true
		}
		if _, err := exec.LookPath(target); err == nil {
			return true
		}
		for _, dir := range []string{"/opt/homebrew/bin", "/usr/local/bin"} {
			if isExecutableFile(filepath.Join(dir, target)) {
				return true
			}
		}
		return false
	}
	return true
}

func isExecutableFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir() && info.Mode()&0o111 != 0
}

// probeSecretReadinessState inspects one SecretSpec and returns a non-secret
// state label ("ok", "missing", "invalid_perms", "empty", "placeholder",
// "path_placeholder", "invalid_ref", "op_not_installed"). Secret bytes are
// read in memory only to check empty/placeholder and zeroed before return.
func probeSecretReadinessState(spec SecretSpec, repoRoot string) (string, error) {
	switch spec.Provider {
	case SecretProviderOnePassword:
		if err := ValidateOnePasswordRef(spec.Ref); err != nil {
			return "invalid_ref", nil
		}
		if err := ValidateOnePasswordAccount(spec.Account); err != nil {
			return "invalid_ref", nil
		}
		// Never invoke `op` or list vaults during readiness polling — only
		// verify the `op` binary is installed on the host.
		if _, err := ResolveOnePasswordBinary(); err != nil {
			return "op_not_installed", nil
		}
		return "ok", nil

	case SecretProviderFile0600, SecretProviderFile0600Path:
		pathPlaceholder, err := IsPlaceholder(spec.Path)
		if err != nil {
			return "", err
		}
		if pathPlaceholder {
			return "path_placeholder", nil
		}
		if !filepath.IsAbs(spec.Path) {
			return "invalid_perms", nil
		}
		resolved, err := filepath.EvalSymlinks(spec.Path)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return "missing", nil
			}
			return "invalid_perms", nil
		}
		if repoRoot != "" {
			if resolvedRoot, err := filepath.EvalSymlinks(repoRoot); err == nil {
				if rel, err := filepath.Rel(resolvedRoot, resolved); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
					return "invalid_perms", nil
				}
			}
		}
		info, err := os.Lstat(resolved)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return "missing", nil
			}
			return "invalid_perms", nil
		}
		if !info.Mode().IsRegular() || info.Mode().Perm() != 0o600 {
			return "invalid_perms", nil
		}
		f, err := os.Open(resolved)
		if err != nil {
			return "invalid_perms", nil
		}
		maxRead := int64(64 * 1024)
		if spec.Provider == SecretProviderFile0600Path {
			maxRead = 4 * 1024
		}
		data, readErr := io.ReadAll(io.LimitReader(f, maxRead))
		_ = f.Close()
		defer func() {
			for i := range data {
				data[i] = 0
			}
		}()
		if readErr != nil {
			return "invalid_perms", nil
		}
		trimmed := bytes.TrimSpace(data)
		if len(trimmed) == 0 {
			return "empty", nil
		}
		// Check whether the file contents are a setup placeholder (e.g. <SENTRY_TOKEN>).
		isPh, err := IsPlaceholder(string(trimmed))
		if err != nil {
			return "", err
		}
		if isPh {
			return "placeholder", nil
		}
		return "ok", nil

	default:
		return "invalid_perms", nil
	}
}
