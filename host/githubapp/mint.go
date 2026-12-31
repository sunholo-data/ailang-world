package githubapp

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	installationCacheTTL         = 15 * time.Minute
	installationNotFoundCacheTTL = 2 * time.Minute
	tokenRefreshMargin           = 5 * time.Minute
	maxAPIErrorBodyBytes         = 512
)

type cachedInstallation struct {
	id           int64
	notInstalled bool
	hasChecks    bool
	expiresAt    time.Time
}

type cachedToken struct {
	token     string
	expiresAt time.Time
}

// Client mints and caches single-repository GitHub App installation tokens.
// It lazily reloads its config and private key when the files on disk change.
type Client struct {
	configPath string
	httpClient *http.Client
	now        func() time.Time

	mu            sync.Mutex
	loaded        bool
	cfgModTime    time.Time
	keyModTime    time.Time
	cfg           Config
	key           *rsa.PrivateKey
	installations map[string]cachedInstallation
	tokens        map[string]cachedToken
}

// NewClient constructs a lazy GitHub App token minter backed by configPath.
// Missing config files are tolerated until configured on disk.
func NewClient(configPath string) *Client {
	return &Client{
		configPath:    strings.TrimSpace(configPath),
		httpClient:    &http.Client{Timeout: 15 * time.Second},
		now:           time.Now,
		installations: make(map[string]cachedInstallation),
		tokens:        make(map[string]cachedToken),
	}
}

// SetHTTPClient replaces the underlying HTTP client (primarily for tests).
func (c *Client) SetHTTPClient(hc *http.Client) {
	if c == nil || hc == nil {
		return
	}
	c.mu.Lock()
	c.httpClient = hc
	c.mu.Unlock()
}

// Configured reports whether a GitHub App config file currently exists at the
// client's configured path.
func (c *Client) Configured() bool {
	if c == nil || c.configPath == "" {
		return false
	}
	info, err := os.Stat(c.configPath)
	return err == nil && !info.IsDir()
}

// TokenForRepo returns a single-repository-scoped installation access token
// for owner/repo. When write is true, the token requests contents:write and
// pull_requests:write (plus checks:read and metadata:read); otherwise it
// requests read-only permissions.
//
// Return semantics:
//   - (token, true, nil): minted/cached App installation token ready to use.
//   - ("", false, nil): App is not configured, or is not installed on
//     owner/repo and fallback_to_ambient_gh is enabled; caller should use
//     ambient gh/git auth.
//   - ("", false, err): configuration, network, or authorization error.
func (c *Client) TokenForRepo(ctx context.Context, owner, repo string, write bool) (string, bool, error) {
	if c == nil || c.configPath == "" {
		return "", false, nil
	}
	if !isSafeGitHubSegment(owner) || !isSafeGitHubSegment(repo) {
		return "", false, fmt.Errorf("githubapp: invalid repository %q/%q", owner, repo)
	}

	cfg, key, err := c.ensureLoaded()
	if err != nil {
		if errors.Is(err, ErrNotConfigured) {
			return "", false, nil
		}
		return "", false, err
	}

	now := c.now().UTC()
	repoKey := strings.ToLower(owner + "/" + repo)
	mode := "read"
	if write {
		mode = "write"
	}
	tokKey := repoKey + "|" + mode

	c.mu.Lock()
	if cached, ok := c.tokens[tokKey]; ok && cached.expiresAt.After(now.Add(tokenRefreshMargin)) {
		c.mu.Unlock()
		return cached.token, true, nil
	}
	inst, hasInst := c.installations[repoKey]
	if hasInst && !inst.expiresAt.After(now) {
		hasInst = false
	}
	c.mu.Unlock()

	if !hasInst {
		instID, hasChecks, found, err := c.lookupInstallation(ctx, cfg, key, owner, repo, now)
		if err != nil {
			return "", false, err
		}
		ttl := installationCacheTTL
		if !found {
			ttl = installationNotFoundCacheTTL
		}
		inst = cachedInstallation{
			id:           instID,
			notInstalled: !found,
			hasChecks:    hasChecks,
			expiresAt:    now.Add(ttl),
		}
		c.mu.Lock()
		c.installations[repoKey] = inst
		c.mu.Unlock()
	}

	if inst.notInstalled {
		if cfg.FallbackEnabled() {
			return "", false, nil
		}
		return "", false, fmt.Errorf("githubapp: app %s is not installed on %s/%s", cfg.AppID, owner, repo)
	}

	tok, expiresAt, err := c.mintInstallationToken(ctx, cfg, key, inst.id, inst.hasChecks, repo, write, now)
	if err != nil {
		return "", false, err
	}

	c.mu.Lock()
	c.tokens[tokKey] = cachedToken{token: tok, expiresAt: expiresAt}
	c.mu.Unlock()
	return tok, true, nil
}

func (c *Client) ensureLoaded() (Config, *rsa.PrivateKey, error) {
	cfgInfo, err := os.Stat(c.configPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			c.mu.Lock()
			c.resetCachesLocked()
			c.mu.Unlock()
			return Config{}, nil, ErrNotConfigured
		}
		return Config{}, nil, fmt.Errorf("githubapp: stat config: %w", err)
	}

	c.mu.Lock()
	if c.loaded && cfgInfo.ModTime().Equal(c.cfgModTime) {
		if keyInfo, err := os.Stat(c.cfg.PrivateKeyPath); err == nil && keyInfo.ModTime().Equal(c.keyModTime) {
			cfg, key := c.cfg, c.key
			c.mu.Unlock()
			return cfg, key, nil
		}
	}
	c.mu.Unlock()

	cfg, key, err := LoadConfig(c.configPath)
	if err != nil {
		return Config{}, nil, err
	}
	keyInfo, err := os.Stat(cfg.PrivateKeyPath)
	if err != nil {
		return Config{}, nil, fmt.Errorf("githubapp: stat private key: %w", err)
	}

	c.mu.Lock()
	c.resetCachesLocked()
	c.loaded = true
	c.cfgModTime = cfgInfo.ModTime()
	c.keyModTime = keyInfo.ModTime()
	c.cfg = cfg
	c.key = key
	c.mu.Unlock()
	return cfg, key, nil
}

func (c *Client) resetCachesLocked() {
	c.loaded = false
	c.cfg = Config{}
	c.key = nil
	clear(c.installations)
	clear(c.tokens)
}

func (c *Client) lookupInstallation(ctx context.Context, cfg Config, key *rsa.PrivateKey, owner, repo string, now time.Time) (int64, bool, bool, error) {
	jwtToken, err := SignAppJWT(cfg.AppID, key, now)
	if err != nil {
		return 0, false, false, err
	}
	endpoint := fmt.Sprintf("%s/repos/%s/%s/installation", cfg.EffectiveAPIBaseURL(), url.PathEscape(owner), url.PathEscape(repo))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return 0, false, false, fmt.Errorf("githubapp: build installation request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+jwtToken)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "ailang-worldd")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, false, false, fmt.Errorf("githubapp: lookup installation for %s/%s: %w", owner, repo, err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if resp.StatusCode == http.StatusNotFound {
		return 0, false, false, nil
	}
	if resp.StatusCode != http.StatusOK {
		return 0, false, false, fmt.Errorf("githubapp: lookup installation for %s/%s: HTTP %d: %s", owner, repo, resp.StatusCode, clipAPIError(body))
	}
	var parsed struct {
		ID          int64             `json:"id"`
		Permissions map[string]string `json:"permissions"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil || parsed.ID <= 0 {
		return 0, false, false, fmt.Errorf("githubapp: invalid installation response for %s/%s", owner, repo)
	}
	hasChecks := parsed.Permissions["checks"] == "read" || parsed.Permissions["checks"] == "write"
	return parsed.ID, hasChecks, true, nil
}

func (c *Client) mintInstallationToken(ctx context.Context, cfg Config, key *rsa.PrivateKey, installationID int64, hasChecks bool, repo string, write bool, now time.Time) (string, time.Time, error) {
	jwtToken, err := SignAppJWT(cfg.AppID, key, now)
	if err != nil {
		return "", time.Time{}, err
	}
	perms := map[string]string{
		"contents":      "read",
		"pull_requests": "read",
		"metadata":      "read",
	}
	if hasChecks {
		perms["checks"] = "read"
	}
	if write {
		perms["contents"] = "write"
		perms["pull_requests"] = "write"
	}
	payload, err := json.Marshal(map[string]any{
		"repositories": []string{repo},
		"permissions":  perms,
	})
	if err != nil {
		return "", time.Time{}, fmt.Errorf("githubapp: marshal access_tokens request: %w", err)
	}
	endpoint := fmt.Sprintf("%s/app/installations/%d/access_tokens", cfg.EffectiveAPIBaseURL(), installationID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return "", time.Time{}, fmt.Errorf("githubapp: build access_tokens request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+jwtToken)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "ailang-worldd")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("githubapp: mint installation token: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if resp.StatusCode != http.StatusCreated {
		return "", time.Time{}, fmt.Errorf("githubapp: mint installation token for %s: HTTP %d: %s", repo, resp.StatusCode, clipAPIError(body))
	}
	var parsed struct {
		Token     string `json:"token"`
		ExpiresAt string `json:"expires_at"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil || strings.TrimSpace(parsed.Token) == "" {
		return "", time.Time{}, fmt.Errorf("githubapp: invalid access_tokens response for %s", repo)
	}
	exp, err := time.Parse(time.RFC3339, strings.TrimSpace(parsed.ExpiresAt))
	if err != nil {
		exp = now.Add(55 * time.Minute)
	}
	return parsed.Token, exp.UTC(), nil
}

// SignAppJWT signs a short-lived RS256 GitHub App JWT valid for 9 minutes
// (with a 60-second clock-skew backdate on iat).
func SignAppJWT(appID string, key *rsa.PrivateKey, now time.Time) (string, error) {
	if strings.TrimSpace(appID) == "" || key == nil {
		return "", fmt.Errorf("githubapp: app_id and key are required for JWT signing")
	}
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"RS256","typ":"JWT"}`))
	claimsBytes, err := json.Marshal(map[string]any{
		"iat": now.Add(-60 * time.Second).Unix(),
		"exp": now.Add(9 * time.Minute).Unix(),
		"iss": strings.TrimSpace(appID),
	})
	if err != nil {
		return "", fmt.Errorf("githubapp: marshal JWT claims: %w", err)
	}
	claims := base64.RawURLEncoding.EncodeToString(claimsBytes)
	signingInput := header + "." + claims
	digest := sha256.Sum256([]byte(signingInput))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	if err != nil {
		return "", fmt.Errorf("githubapp: sign JWT: %w", err)
	}
	return signingInput + "." + base64.RawURLEncoding.EncodeToString(sig), nil
}

// GitEnvWithToken returns a copy of baseEnv configured to authenticate HTTPS
// github.com git operations exclusively with token via GIT_CONFIG_* env vars,
// disabling any global credential helper and stripping ambient GitHub tokens.
// The token never appears in argv or on disk.
func GitEnvWithToken(baseEnv []string, token string) []string {
	out := make([]string, 0, len(baseEnv)+6)
	for _, kv := range baseEnv {
		if strings.HasPrefix(kv, "GH_TOKEN=") ||
			strings.HasPrefix(kv, "GITHUB_TOKEN=") ||
			strings.HasPrefix(kv, "GIT_TERMINAL_PROMPT=") ||
			strings.HasPrefix(kv, "GIT_CONFIG_COUNT=") ||
			strings.HasPrefix(kv, "GIT_CONFIG_KEY_") ||
			strings.HasPrefix(kv, "GIT_CONFIG_VALUE_") {
			continue
		}
		out = append(out, kv)
	}
	basic := base64.StdEncoding.EncodeToString([]byte("x-access-token:" + token))
	out = append(out,
		"GIT_TERMINAL_PROMPT=0",
		"GIT_CONFIG_COUNT=2",
		"GIT_CONFIG_KEY_0=credential.helper",
		"GIT_CONFIG_VALUE_0=",
		"GIT_CONFIG_KEY_1=http.https://github.com/.extraHeader",
		"GIT_CONFIG_VALUE_1=AUTHORIZATION: basic "+basic,
	)
	return out
}

// GHEnvWithToken returns a copy of baseEnv with ambient GitHub tokens stripped
// and GH_TOKEN set to token.
func GHEnvWithToken(baseEnv []string, token string) []string {
	out := make([]string, 0, len(baseEnv)+1)
	for _, kv := range baseEnv {
		if strings.HasPrefix(kv, "GH_TOKEN=") || strings.HasPrefix(kv, "GITHUB_TOKEN=") {
			continue
		}
		out = append(out, kv)
	}
	return append(out, "GH_TOKEN="+token)
}

func clipAPIError(body []byte) string {
	var parsed struct {
		Message string `json:"message"`
	}
	if json.Unmarshal(body, &parsed) == nil && strings.TrimSpace(parsed.Message) != "" {
		msg := strings.TrimSpace(parsed.Message)
		if len(msg) > maxAPIErrorBodyBytes {
			return msg[:maxAPIErrorBodyBytes] + "..."
		}
		return msg
	}
	s := strings.TrimSpace(string(body))
	if len(s) > maxAPIErrorBodyBytes {
		return s[:maxAPIErrorBodyBytes] + "..."
	}
	return s
}
