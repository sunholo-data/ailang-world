package connector

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	neturl "net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/sunholo-data/ailang-world/host/toolprobe"
)

const (
	defaultSurfacePort       = 7644
	maxSurfaceResourcesBytes = 256 << 10 // 256 KiB
	defaultScreenshotPath    = "out/review/screenshot.png"
	defaultScreenshotWidth   = 1280
	defaultScreenshotHeight  = 900
	minScreenshotWidth       = 320
	minScreenshotHeight      = 240
	maxScreenshotDim         = 2560
)

// InspectRunner abstracts running host inspection binaries (`ailang-worldd` and
// headless Chrome) so unit tests never invoke live subprocesses.
type InspectRunner func(ctx context.Context, bin string, args []string) (string, error)

// InspectHTTP abstracts loopback HTTP requests for `surface_resources` so unit
// tests never touch the network.
type InspectHTTP func(ctx context.Context, req *http.Request) (*http.Response, error)

func defaultInspectRunner(ctx context.Context, bin string, args []string) (string, error) {
	out, err := toolprobe.OutputEnv(ctx, bin, "", buildConnectorEnv(nil), args...)
	if err != nil {
		label := filepath.Base(bin)
		if len(args) > 0 {
			label = fmt.Sprintf("%s %s", label, strings.Join(args[:min(2, len(args))], " "))
		}
		return "", fmt.Errorf("%s: %w", label, err)
	}
	return strings.TrimSpace(string(out)), nil
}

func defaultInspectHTTP(ctx context.Context, req *http.Request) (*http.Response, error) {
	client := &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	return client.Do(req.WithContext(ctx))
}

func resolveWorldDaemonBinary() (string, error) {
	if exe, err := os.Executable(); err == nil && exe != "" {
		return exe, nil
	}
	p, err := exec.LookPath("ailang-worldd")
	if err != nil {
		return "", fmt.Errorf("ailang-worldd binary not found: %w", err)
	}
	return p, nil
}

func findHeadlessChromeBinary() (string, error) {
	for _, candidate := range []string{"google-chrome", "chromium", "chromium-browser"} {
		if p, err := exec.LookPath(candidate); err == nil && p != "" {
			return p, nil
		}
	}
	const macChrome = "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
	if info, err := os.Stat(macChrome); err == nil && !info.IsDir() {
		return macChrome, nil
	}
	return "", errors.New("headless Chrome/Chromium binary not found")
}

// callWorldInspect implements the built-in read-only `world-inspect` MCP
// connector (W3-5) exposing safe `ailang-worldd` inspection commands, loopback
// `/surface/resources.json`, and isolated headless loopback screenshots.
func callWorldInspect(
	ctx context.Context,
	cfg *Config,
	epCtx EpisodeContext,
	runner InspectRunner,
	httpDo InspectHTTP,
	toolName string,
	args map[string]any,
	secrets []ResolvedSecret,
) (string, error) {
	customRunner := runner != nil
	if runner == nil {
		runner = defaultInspectRunner
	}
	if httpDo == nil {
		httpDo = defaultInspectHTTP
	}

	timeout := defaultCallTimeout
	if cfg.TimeoutMS > 0 {
		timeout = time.Duration(cfg.TimeoutMS) * time.Millisecond
	}
	callCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	switch toolName {
	case "service_status":
		return runWorldInspectCLI(callCtx, cfg, runner, toolName, []string{"service", "status"}, secrets)
	case "session_list":
		return runWorldInspectCLI(callCtx, cfg, runner, toolName, []string{"session", "list"}, secrets)
	case "allowance_list":
		return runWorldInspectCLI(callCtx, cfg, runner, toolName, []string{"allowance", "list"}, secrets)
	case "app_list":
		return runWorldInspectCLI(callCtx, cfg, runner, toolName, []string{"app", "list", "--json"}, secrets)
	case "episode_report":
		ep := stringArg(args, "episode")
		if ep == "" {
			return "", fmt.Errorf("connector %s/%s: missing required argument %q", cfg.Name, toolName, "episode")
		}
		if err := validateSafeEpisodeToken(ep); err != nil {
			return "", fmt.Errorf("connector %s/%s: %w", cfg.Name, toolName, err)
		}
		return runWorldInspectCLI(callCtx, cfg, runner, toolName, []string{"episode", "report", ep, "--json"}, secrets)
	case "why":
		entry, err := requiredPositiveInt(args, "entry")
		if err != nil {
			return "", fmt.Errorf("connector %s/%s: %w", cfg.Name, toolName, err)
		}
		return runWorldInspectCLI(callCtx, cfg, runner, toolName, []string{"why", strconv.Itoa(entry)}, secrets)
	case "surface_resources":
		return callSurfaceResources(callCtx, cfg, httpDo, toolName, args, secrets)
	case "loopback_screenshot":
		return callLoopbackScreenshot(callCtx, cfg, epCtx, runner, customRunner, toolName, args, secrets)
	default:
		return "", fmt.Errorf("connector %s: unsupported world-inspect tool %q", cfg.Name, toolName)
	}
}

func runWorldInspectCLI(ctx context.Context, cfg *Config, runner InspectRunner, toolName string, cliArgs []string, secrets []ResolvedSecret) (string, error) {
	bin, err := resolveWorldDaemonBinary()
	if err != nil {
		return "", fmt.Errorf("connector %s/%s: %s", cfg.Name, toolName, Redact(err.Error(), secrets))
	}
	out, err := runner(ctx, bin, cliArgs)
	if err != nil {
		return "", fmt.Errorf("connector %s/%s: %s", cfg.Name, toolName, Redact(err.Error(), secrets))
	}
	return Redact(out, secrets), nil
}

func callSurfaceResources(ctx context.Context, cfg *Config, httpDo InspectHTTP, toolName string, args map[string]any, secrets []ResolvedSecret) (string, error) {
	port, err := optionalPortArg(args, "port", defaultSurfacePort)
	if err != nil {
		return "", fmt.Errorf("connector %s/%s: %w", cfg.Name, toolName, err)
	}
	targetURL := fmt.Sprintf("http://127.0.0.1:%d/surface/resources.json", port)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return "", fmt.Errorf("connector %s/%s: build request: %s", cfg.Name, toolName, Redact(err.Error(), secrets))
	}
	req.Header.Set("Accept", "application/json")

	resp, err := httpDo(ctx, req)
	if err != nil {
		return "", fmt.Errorf("connector %s/%s: %s", cfg.Name, toolName, Redact(err.Error(), secrets))
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxSurfaceResourcesBytes))
	if err != nil {
		return "", fmt.Errorf("connector %s/%s: read response: %s", cfg.Name, toolName, Redact(err.Error(), secrets))
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		snippet := strings.TrimSpace(string(body))
		if len(snippet) > 256 {
			snippet = snippet[:256]
		}
		if snippet != "" {
			return "", fmt.Errorf("connector %s/%s: HTTP %d: %s", cfg.Name, toolName, resp.StatusCode, Redact(snippet, secrets))
		}
		return "", fmt.Errorf("connector %s/%s: HTTP %d", cfg.Name, toolName, resp.StatusCode)
	}
	return Redact(strings.TrimSpace(string(body)), secrets), nil
}

func callLoopbackScreenshot(
	ctx context.Context,
	cfg *Config,
	epCtx EpisodeContext,
	runner InspectRunner,
	customRunner bool,
	toolName string,
	args map[string]any,
	secrets []ResolvedSecret,
) (string, error) {
	rawURL := stringArg(args, "url")
	parsedURL, err := validateLoopbackScreenshotURL(rawURL)
	if err != nil {
		return "", fmt.Errorf("connector %s/%s: %w", cfg.Name, toolName, err)
	}

	rawOutPath := stringArg(args, "out_path")
	if rawOutPath == "" {
		rawOutPath = defaultScreenshotPath
	}
	cleanRelPath, err := validateScreenshotOutPath(rawOutPath)
	if err != nil {
		return "", fmt.Errorf("connector %s/%s: %w", cfg.Name, toolName, err)
	}

	repoRoot := strings.TrimSpace(epCtx.RepoRoot)
	if repoRoot == "" {
		repoRoot = stringArg(args, "repo_root")
	}
	if repoRoot == "" {
		return "", fmt.Errorf("connector %s/%s: episode repo root is required", cfg.Name, toolName)
	}
	cleanRoot := filepath.Clean(repoRoot)
	absOutPath := filepath.Join(cleanRoot, filepath.FromSlash(cleanRelPath))
	relCheck, err := filepath.Rel(cleanRoot, absOutPath)
	if err != nil || relCheck == ".." || strings.HasPrefix(relCheck, ".."+string(filepath.Separator)) || filepath.IsAbs(relCheck) {
		return "", fmt.Errorf("connector %s/%s: out_path %q escapes repo root", cfg.Name, toolName, rawOutPath)
	}

	width := intArg(args, "width", defaultScreenshotWidth, minScreenshotWidth, maxScreenshotDim)
	height := intArg(args, "height", defaultScreenshotHeight, minScreenshotHeight, maxScreenshotDim)

	chromeBin, err := findHeadlessChromeBinary()
	if err != nil {
		if customRunner {
			chromeBin = "google-chrome"
		} else {
			return "", fmt.Errorf("connector %s/%s: %s", cfg.Name, toolName, Redact(err.Error(), secrets))
		}
	}

	if err := os.MkdirAll(filepath.Dir(absOutPath), 0o700); err != nil {
		return "", fmt.Errorf("connector %s/%s: prepare output directory: %s", cfg.Name, toolName, Redact(err.Error(), secrets))
	}

	userDataDir, err := os.MkdirTemp("", "world-shot-*")
	if err != nil {
		return "", fmt.Errorf("connector %s/%s: create temp chrome profile: %s", cfg.Name, toolName, Redact(err.Error(), secrets))
	}
	defer os.RemoveAll(userDataDir)

	chromeArgs := []string{
		"--headless=new",
		"--disable-gpu",
		"--hide-scrollbars",
		"--virtual-time-budget=3000",
		"--user-data-dir=" + userDataDir,
		fmt.Sprintf("--window-size=%d,%d", width, height),
		"--screenshot=" + absOutPath,
		parsedURL,
	}
	if _, err := runner(ctx, chromeBin, chromeArgs); err != nil {
		return "", fmt.Errorf("connector %s/%s: %s", cfg.Name, toolName, Redact(err.Error(), secrets))
	}

	info, err := os.Stat(absOutPath)
	if err != nil {
		return "", fmt.Errorf("connector %s/%s: screenshot output missing: %s", cfg.Name, toolName, Redact(err.Error(), secrets))
	}

	payload, err := json.Marshal(map[string]any{
		"ok":     true,
		"url":    parsedURL,
		"path":   cleanRelPath,
		"bytes":  info.Size(),
		"width":  width,
		"height": height,
	})
	if err != nil {
		return "", fmt.Errorf("connector %s/%s: marshal result: %w", cfg.Name, toolName, err)
	}
	return Redact(string(payload), secrets), nil
}

func validateSafeEpisodeToken(value string) error {
	if err := validateSafeToken("episode", value); err != nil {
		return err
	}
	for _, r := range value {
		if unicode.IsSpace(r) {
			return errors.New(`argument "episode" must not contain whitespace`)
		}
	}
	return nil
}

func optionalPortArg(args map[string]any, key string, def int) (int, error) {
	raw, ok := args[key]
	if !ok || raw == nil {
		return def, nil
	}
	var v int
	switch n := raw.(type) {
	case int:
		v = n
	case int64:
		v = int(n)
	case float64:
		if n != float64(int(n)) {
			return 0, fmt.Errorf("argument %q must be an integer between 1 and 65535", key)
		}
		v = int(n)
	case string:
		s := strings.TrimSpace(n)
		if s == "" {
			return def, nil
		}
		parsed, err := strconv.Atoi(s)
		if err != nil {
			return 0, fmt.Errorf("argument %q must be an integer between 1 and 65535", key)
		}
		v = parsed
	default:
		return 0, fmt.Errorf("argument %q must be an integer between 1 and 65535", key)
	}
	if v < 1 || v > 65535 {
		return 0, fmt.Errorf("argument %q (%d) must be between 1 and 65535", key, v)
	}
	return v, nil
}

func validateLoopbackScreenshotURL(raw string) (string, error) {
	if raw == "" {
		return "", errors.New(`missing required argument "url"`)
	}
	if containsControlChar(raw) {
		return "", errors.New(`argument "url" contains control characters`)
	}
	u, err := neturl.Parse(raw)
	if err != nil {
		return "", fmt.Errorf(`invalid argument "url": %w`, err)
	}
	if u.Scheme != "http" {
		return "", fmt.Errorf(`argument "url" scheme %q refused (only "http" loopback URLs are allowed)`, u.Scheme)
	}
	if u.User != nil {
		return "", errors.New(`argument "url" must not contain userinfo`)
	}
	if u.Opaque != "" {
		return "", errors.New(`argument "url" must not be opaque`)
	}
	host := strings.ToLower(u.Hostname())
	if host != "127.0.0.1" && host != "localhost" {
		return "", fmt.Errorf(`argument "url" host %q refused (only 127.0.0.1 or localhost allowed)`, host)
	}
	if p := u.Port(); p != "" {
		n, err := strconv.Atoi(p)
		if err != nil || n < 1 || n > 65535 {
			return "", fmt.Errorf(`argument "url" has invalid port %q`, p)
		}
	}
	return u.String(), nil
}

func validateScreenshotOutPath(raw string) (string, error) {
	if raw == "" {
		return "", errors.New(`argument "out_path" must not be empty`)
	}
	if containsControlChar(raw) {
		return "", errors.New(`argument "out_path" contains control characters`)
	}
	if strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, `\`) {
		return "", errors.New(`argument "out_path" must be a relative path`)
	}
	if strings.Contains(raw, `\`) {
		return "", errors.New(`argument "out_path" must not contain backslashes`)
	}
	for _, seg := range strings.Split(raw, "/") {
		if seg == ".." {
			return "", errors.New(`argument "out_path" must not contain ".." segments`)
		}
	}
	cleaned := path.Clean(raw)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") || strings.HasPrefix(cleaned, "/") {
		return "", errors.New(`argument "out_path" must stay within the repository`)
	}
	if !strings.HasSuffix(cleaned, ".png") {
		return "", errors.New(`argument "out_path" must end with ".png"`)
	}
	return cleaned, nil
}
