package connector

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	neturl "net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/sunholo-data/ailang-world/host/toolprobe"
)

const (
	chromeAppRunSchema        = "world/app-run/v1"
	defaultChromeDOMMaxBytes  = 256 << 10 // 256 KiB
	maxChromeDOMMaxBytes      = 512 << 10 // 512 KiB
	maxChromeStdoutBytes      = 4 << 20   // 4 MiB raw Chromium stdout cap
	maxChromeStderrBytes      = 32 << 10  // 32 KiB stderr cap
	maxChromeDownloadBytes    = 25 << 20  // 25 MiB cap per downloaded artifact
	maxChromeActResponseBytes = 64 << 10  // 64 KiB cap on write-action response snippet
	maxChromeRedirects        = 5
	defaultChromeWaitMS       = 3000
	maxChromeWaitMS           = 15000
)

// ChromeRunner abstracts running headless Chromium so tests run deterministically offline.
type ChromeRunner func(ctx context.Context, bin string, args []string) (string, error)

// ChromeHTTP abstracts HTTP fetches for confined browser downloads and actions.
type ChromeHTTP func(ctx context.Context, req *http.Request) (*http.Response, error)

func buildChromeIsolatedEnv(ephemeralHome string) []string {
	pathVal := os.Getenv("PATH")
	if pathVal == "" {
		pathVal = "/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin"
	}
	tmpDir := filepath.Join(ephemeralHome, "tmp")
	cfgDir := filepath.Join(ephemeralHome, ".config")
	cacheDir := filepath.Join(ephemeralHome, ".cache")
	for _, d := range []string{tmpDir, cfgDir, cacheDir} {
		_ = os.MkdirAll(d, 0o700)
	}
	return []string{
		"PATH=" + pathVal,
		"HOME=" + ephemeralHome,
		"TMPDIR=" + tmpDir,
		"XDG_CONFIG_HOME=" + cfgDir,
		"XDG_CACHE_HOME=" + cacheDir,
		"LANG=C.UTF-8",
	}
}

func makeDefaultChromeRunner(ephemeralHome string) ChromeRunner {
	return func(ctx context.Context, bin string, args []string) (string, error) {
		stdout, stderr, err := toolprobe.OutputEnvBounded(
			ctx, bin, ephemeralHome, buildChromeIsolatedEnv(ephemeralHome),
			maxChromeStdoutBytes, maxChromeStderrBytes, args...,
		)
		if err != nil {
			if detail := strings.TrimSpace(string(stderr)); detail != "" {
				return "", fmt.Errorf("chrome: %w (%s)", err, detail)
			}
			return "", fmt.Errorf("chrome: %w", err)
		}
		return string(stdout), nil
	}
}

func isDisallowedRemoteIP(ip net.IP) bool {
	return ip == nil || ip.IsLoopback() || ip.IsPrivate() ||
		ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsMulticast() || ip.IsUnspecified()
}

func makeDefaultChromeHTTP(allowLoopback bool) ChromeHTTP {
	dialer := &net.Dialer{
		Timeout: 10 * time.Second,
		Control: func(_, address string, _ syscall.RawConn) error {
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				return fmt.Errorf("invalid dial address %q: %w", address, err)
			}
			ip := net.ParseIP(host)
			if ip == nil {
				return fmt.Errorf("non-IP dial target %q refused", host)
			}
			if allowLoopback && ip.IsLoopback() {
				return nil
			}
			if isDisallowedRemoteIP(ip) {
				return fmt.Errorf("dial to private or loopback IP %s refused", ip.String())
			}
			return nil
		},
	}
	client := &http.Client{
		Transport: &http.Transport{
			DialContext:           dialer.DialContext,
			ForceAttemptHTTP2:     true,
			TLSHandshakeTimeout:   10 * time.Second,
			ResponseHeaderTimeout: 15 * time.Second,
		},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	return func(ctx context.Context, req *http.Request) (*http.Response, error) {
		return client.Do(req.WithContext(ctx))
	}
}

func buildChromeHostResolverRules(allowedGlobs []string) string {
	clauses := make([]string, 0, len(allowedGlobs)+1)
	clauses = append(clauses, "MAP * ~NOTFOUND")
	for _, pat := range allowedGlobs {
		if validateChromeDomainGlob(pat) == nil {
			clauses = append(clauses, "EXCLUDE "+pat)
		}
	}
	return strings.Join(clauses, ", ")
}

func buildEphemeralChromeBaseArgs(profileDir string, allowedGlobs []string, waitMS int) []string {
	return []string{
		"--headless=new",
		"--incognito",
		"--no-first-run",
		"--no-default-browser-check",
		"--disable-extensions",
		"--disable-sync",
		"--disable-background-networking",
		"--disable-default-apps",
		"--disable-gpu",
		"--hide-scrollbars",
		"--password-store=basic",
		"--use-mock-keychain",
		fmt.Sprintf("--virtual-time-budget=%d", waitMS),
		"--user-data-dir=" + profileDir,
		"--host-resolver-rules=" + buildChromeHostResolverRules(allowedGlobs),
	}
}

// callChrome implements Row 323 M3 (`w-mcp-app-marketplace-and-browser-confinement`):
// an ephemeral-profile, domain-allowlisted headless Chromium MCP connector capturing
// screenshots, DOM traces, and downloads into `world/app-run/v1` and confined worktree paths.
func callChrome(ctx context.Context, cfg *Config, epCtx EpisodeContext, runner ChromeRunner, httpDo ChromeHTTP, allowedGlobs []string, toolName string, args map[string]any, secrets []ResolvedSecret) (string, error) {
	timeout := defaultCallTimeout
	if cfg.TimeoutMS > 0 {
		timeout = time.Duration(cfg.TimeoutMS) * time.Millisecond
	}
	callCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	switch toolName {
	case "screenshot":
		return callChromeScreenshot(callCtx, cfg, epCtx, runner, allowedGlobs, args, secrets)
	case "dump_dom":
		return callChromeDumpDOM(callCtx, cfg, epCtx, runner, allowedGlobs, args, secrets)
	case "download":
		return callChromeDownload(callCtx, cfg, epCtx, httpDo, allowedGlobs, args, secrets)
	case "act":
		return callChromeActWrite(callCtx, cfg, epCtx, httpDo, args, secrets)
	default:
		return "", fmt.Errorf("connector %s: unsupported chrome tool %q", cfg.Name, toolName)
	}
}

func runInEphemeralChrome(ctx context.Context, runner ChromeRunner, allowedGlobs []string, waitMS int, buildTail func(ephemeralRoot string) []string, afterRun func(ephemeralRoot, stdout string) error) error {
	customRunner := runner != nil
	chromeBin, err := findHeadlessChromeBinary()
	if err != nil {
		if !customRunner {
			return err
		}
		chromeBin = "google-chrome"
	}
	ephemeralRoot, err := os.MkdirTemp("", "world-chrome-*")
	if err != nil {
		return fmt.Errorf("create ephemeral root: %w", err)
	}
	defer os.RemoveAll(ephemeralRoot)

	profileDir := filepath.Join(ephemeralRoot, "profile")
	if err := os.MkdirAll(profileDir, 0o700); err != nil {
		return fmt.Errorf("create ephemeral profile: %w", err)
	}
	if !customRunner {
		runner = makeDefaultChromeRunner(ephemeralRoot)
	}
	chromeArgs := append(buildEphemeralChromeBaseArgs(profileDir, allowedGlobs, waitMS), buildTail(ephemeralRoot)...)
	out, err := runner(ctx, chromeBin, chromeArgs)
	if err != nil {
		return err
	}
	return afterRun(ephemeralRoot, out)
}

func prepareWorktreeArtifactTarget(epCtx EpisodeContext, rawOutPath string, requirePNG bool) (string, string, error) {
	if rawOutPath == "" {
		return "", "", nil
	}
	resolvedRoot, err := resolveEpisodeWorktree(epCtx)
	if err != nil {
		return "", "", err
	}
	cleanRel, err := resolveWorktreeOutput(resolvedRoot, "out_path", rawOutPath)
	if err != nil {
		return "", "", err
	}
	if requirePNG && !strings.HasSuffix(strings.ToLower(cleanRel), ".png") {
		return "", "", errors.New(`argument "out_path" must end with ".png"`)
	}
	if prefix, bad := isProtectedDocparseOutput(cleanRel); bad {
		return "", "", fmt.Errorf(`argument "out_path" must not write inside protected path %q`, prefix)
	}
	if err := validateOutputWithinPackageDir(resolvedRoot, cleanRel, epCtx.PackageDir); err != nil {
		return "", "", err
	}
	return cleanRel, filepath.Join(resolvedRoot, filepath.FromSlash(cleanRel)), nil
}

func callChromeScreenshot(ctx context.Context, cfg *Config, epCtx EpisodeContext, runner ChromeRunner, allowedGlobs []string, args map[string]any, secrets []ResolvedSecret) (string, error) {
	started := time.Now()
	u, _, err := validateChromeTargetURL(stringArg(args, "url"))
	if err != nil {
		return "", fmt.Errorf("connector %s/screenshot: %w", cfg.Name, err)
	}
	cleanRel, absWorktreeTarget, err := prepareWorktreeArtifactTarget(epCtx, stringArg(args, "out_path"), true)
	if err != nil {
		return "", fmt.Errorf("connector %s/screenshot: %w", cfg.Name, err)
	}
	width := intArg(args, "width", defaultScreenshotWidth, minScreenshotWidth, maxScreenshotDim)
	height := intArg(args, "height", defaultScreenshotHeight, minScreenshotHeight, maxScreenshotDim)
	waitMS := intArg(args, "wait_ms", defaultChromeWaitMS, 0, maxChromeWaitMS)

	var shotBytes []byte
	err = runInEphemeralChrome(ctx, runner, allowedGlobs, waitMS,
		func(root string) []string {
			return []string{fmt.Sprintf("--window-size=%d,%d", width, height), "--screenshot=" + filepath.Join(root, "screenshot.png"), u.String()}
		},
		func(root, _ string) error {
			var rErr error
			shotBytes, rErr = readBoundedRegularFile(filepath.Join(root, "screenshot.png"), maxChromeDownloadBytes)
			return rErr
		},
	)
	if err != nil {
		return "", fmt.Errorf("connector %s/screenshot: %s", cfg.Name, Redact(err.Error(), secrets))
	}

	sum := sha256.Sum256(shotBytes)
	hexSHA := hex.EncodeToString(sum[:])
	if absWorktreeTarget != "" {
		if err := writeFileAtomic0600(absWorktreeTarget, shotBytes); err != nil {
			return "", fmt.Errorf("connector %s/screenshot: write worktree out_path: %s", cfg.Name, Redact(err.Error(), secrets))
		}
	}

	resp := map[string]any{
		"ok": true, "url": u.String(), "bytes": len(shotBytes),
		"sha256": hexSHA, "mime_type": "image/png", "width": width, "height": height,
	}
	if cleanRel != "" {
		resp["worktree_path"] = cleanRel
		resp["read_image_tool"] = "workspace-read-image"
	}
	if epCtx.AppRunsDir != "" {
		preview := fmt.Sprintf("Captured %dx%d screenshot of `%s`.", width, height, u.Host+u.Path)
		runID, dlURL, err := persistChromeAppRun(epCtx.AppRunsDir, cfg.Name, "screenshot", u, "screenshot.png", "image/png", shotBytes, hexSHA, preview, time.Since(started).Milliseconds())
		if err != nil {
			return "", fmt.Errorf("connector %s/screenshot: record app-run: %s", cfg.Name, Redact(err.Error(), secrets))
		}
		resp["run_id"], resp["download_url"] = runID, dlURL
	}
	payload, _ := json.Marshal(resp)
	return Redact(string(payload), secrets), nil
}

func callChromeDumpDOM(ctx context.Context, cfg *Config, epCtx EpisodeContext, runner ChromeRunner, allowedGlobs []string, args map[string]any, secrets []ResolvedSecret) (string, error) {
	started := time.Now()
	u, _, err := validateChromeTargetURL(stringArg(args, "url"))
	if err != nil {
		return "", fmt.Errorf("connector %s/dump_dom: %w", cfg.Name, err)
	}
	maxBytes := intArg(args, "max_bytes", defaultChromeDOMMaxBytes, 512, maxChromeDOMMaxBytes)
	waitMS := intArg(args, "wait_ms", defaultChromeWaitMS, 0, maxChromeWaitMS)

	var rawDOM string
	err = runInEphemeralChrome(ctx, runner, allowedGlobs, waitMS,
		func(_ string) []string { return []string{"--dump-dom", u.String()} },
		func(_, stdout string) error { rawDOM = stdout; return nil },
	)
	if err != nil {
		return "", fmt.Errorf("connector %s/dump_dom: %s", cfg.Name, Redact(err.Error(), secrets))
	}

	boundedDOM, truncated := truncateValidUTF8([]byte(Redact(rawDOM, secrets)), maxBytes)
	domBytes := []byte(boundedDOM)
	sum := sha256.Sum256(domBytes)
	hexSHA := hex.EncodeToString(sum[:])

	resp := map[string]any{
		"ok": true, "url": u.String(), "html": boundedDOM,
		"bytes": len(domBytes), "sha256": hexSHA, "truncated": truncated,
	}
	if epCtx.AppRunsDir != "" {
		runID, dlURL, err := persistChromeAppRun(epCtx.AppRunsDir, cfg.Name, "dump_dom", u, "dom.html", "text/html; charset=utf-8", domBytes, hexSHA, truncatePreviewMarkdown(boundedDOM, 4096), time.Since(started).Milliseconds())
		if err != nil {
			return "", fmt.Errorf("connector %s/dump_dom: record app-run: %s", cfg.Name, Redact(err.Error(), secrets))
		}
		resp["run_id"], resp["download_url"] = runID, dlURL
	}
	payload, _ := json.Marshal(resp)
	return Redact(string(payload), secrets), nil
}

func callChromeDownload(ctx context.Context, cfg *Config, epCtx EpisodeContext, httpDo ChromeHTTP, allowedGlobs []string, args map[string]any, secrets []ResolvedSecret) (string, error) {
	started := time.Now()
	initialURL, initialHost, err := validateChromeTargetURL(stringArg(args, "url"))
	if err != nil {
		return "", fmt.Errorf("connector %s/download: %w", cfg.Name, err)
	}
	cleanRel, absWorktreeTarget, err := prepareWorktreeArtifactTarget(epCtx, stringArg(args, "out_path"), false)
	if err != nil {
		return "", fmt.Errorf("connector %s/download: %w", cfg.Name, err)
	}
	if httpDo == nil {
		httpDo = makeDefaultChromeHTTP(isLoopbackBrowserHost(initialHost))
	}

	currentURL := initialURL
	var finalResp *http.Response
	for hop := 0; ; hop++ {
		req, reqErr := http.NewRequestWithContext(ctx, http.MethodGet, currentURL.String(), nil)
		if reqErr != nil {
			return "", fmt.Errorf("connector %s/download: build request: %s", cfg.Name, Redact(reqErr.Error(), secrets))
		}
		resp, doErr := httpDo(ctx, req)
		if doErr != nil {
			return "", fmt.Errorf("connector %s/download: %s", cfg.Name, Redact(doErr.Error(), secrets))
		}
		if resp.StatusCode >= 300 && resp.StatusCode < 400 {
			loc := strings.TrimSpace(resp.Header.Get("Location"))
			_ = resp.Body.Close()
			if loc == "" {
				return "", fmt.Errorf("connector %s/download: HTTP %d redirect without Location", cfg.Name, resp.StatusCode)
			}
			if hop >= maxChromeRedirects {
				return "", fmt.Errorf("connector %s/download: exceeded %d redirects", cfg.Name, maxChromeRedirects)
			}
			resolvedNext, parseErr := currentURL.Parse(loc)
			if parseErr != nil {
				return "", fmt.Errorf("connector %s/download: invalid redirect location: %s", cfg.Name, Redact(parseErr.Error(), secrets))
			}
			nextU, nextHost, valErr := validateChromeTargetURL(resolvedNext.String())
			if valErr != nil {
				return "", fmt.Errorf("connector %s/download: redirect target refused: %w", cfg.Name, valErr)
			}
			if !chromeHostAllowed(allowedGlobs, nextHost) {
				return "", fmt.Errorf("connector %s/download: redirect host %q is outside session domain allowlist", cfg.Name, nextHost)
			}
			currentURL = nextU
			continue
		}
		finalResp = resp
		break
	}
	defer finalResp.Body.Close()

	if finalResp.StatusCode < 200 || finalResp.StatusCode >= 300 {
		snippet, _ := io.ReadAll(io.LimitReader(finalResp.Body, 256))
		if trimmed := strings.TrimSpace(string(snippet)); trimmed != "" {
			return "", fmt.Errorf("connector %s/download: HTTP %d: %s", cfg.Name, finalResp.StatusCode, Redact(trimmed, secrets))
		}
		return "", fmt.Errorf("connector %s/download: HTTP %d", cfg.Name, finalResp.StatusCode)
	}

	data, err := io.ReadAll(io.LimitReader(finalResp.Body, maxChromeDownloadBytes+1))
	if err != nil {
		return "", fmt.Errorf("connector %s/download: read body: %s", cfg.Name, Redact(err.Error(), secrets))
	}
	if int64(len(data)) > maxChromeDownloadBytes {
		return "", fmt.Errorf("connector %s/download: response exceeds %d MiB cap", cfg.Name, maxChromeDownloadBytes>>20)
	}

	fileName := deriveBrowserDownloadFilename(stringArg(args, "filename"), cleanRel, currentURL, finalResp.Header.Get("Content-Disposition"))
	mimeType := detectBrowserMimeType(fileName, finalResp.Header.Get("Content-Type"))
	sum := sha256.Sum256(data)
	hexSHA := hex.EncodeToString(sum[:])

	if absWorktreeTarget != "" {
		if err := writeFileAtomic0600(absWorktreeTarget, data); err != nil {
			return "", fmt.Errorf("connector %s/download: write worktree out_path: %s", cfg.Name, Redact(err.Error(), secrets))
		}
	}

	respObj := map[string]any{
		"ok": true, "url": initialURL.String(), "final_url": currentURL.String(),
		"filename": fileName, "bytes": len(data), "sha256": hexSHA, "mime_type": mimeType,
	}
	if cleanRel != "" {
		respObj["worktree_path"] = cleanRel
	}
	if epCtx.AppRunsDir != "" {
		preview := fmt.Sprintf("Downloaded `%s` (%d bytes) from `%s`.", fileName, len(data), currentURL.Host+currentURL.Path)
		runID, dlURL, err := persistChromeAppRun(epCtx.AppRunsDir, cfg.Name, "download", initialURL, fileName, mimeType, data, hexSHA, preview, time.Since(started).Milliseconds())
		if err != nil {
			return "", fmt.Errorf("connector %s/download: record app-run: %s", cfg.Name, Redact(err.Error(), secrets))
		}
		respObj["run_id"], respObj["download_url"] = runID, dlURL
	}
	payload, _ := json.Marshal(respObj)
	return Redact(string(payload), secrets), nil
}

func callChromeActWrite(ctx context.Context, cfg *Config, epCtx EpisodeContext, httpDo ChromeHTTP, args map[string]any, secrets []ResolvedSecret) (string, error) {
	started := time.Now()
	u, host, err := validateChromeTargetURL(stringArg(args, "url"))
	if err != nil {
		return "", fmt.Errorf("connector %s/act: %w", cfg.Name, err)
	}
	if httpDo == nil {
		httpDo = makeDefaultChromeHTTP(isLoopbackBrowserHost(host))
	}
	method := strings.ToUpper(strings.TrimSpace(stringArg(args, "method")))
	switch method {
	case "", "POST":
		method = http.MethodPost
	case "PUT", "PATCH", "DELETE":
	default:
		return "", fmt.Errorf("connector %s/act: unsupported HTTP method %q", cfg.Name, method)
	}
	req, err := http.NewRequestWithContext(ctx, method, u.String(), strings.NewReader(stringArg(args, "value")))
	if err != nil {
		return "", fmt.Errorf("connector %s/act: build request: %s", cfg.Name, Redact(err.Error(), secrets))
	}
	resp, err := httpDo(ctx, req)
	if err != nil {
		return "", fmt.Errorf("connector %s/act: %s", cfg.Name, Redact(err.Error(), secrets))
	}
	defer resp.Body.Close()

	rawBody, err := io.ReadAll(io.LimitReader(resp.Body, maxChromeActResponseBytes))
	if err != nil {
		return "", fmt.Errorf("connector %s/act: read response: %s", cfg.Name, Redact(err.Error(), secrets))
	}
	bounded, truncated := truncateValidUTF8([]byte(Redact(string(rawBody), secrets)), maxChromeActResponseBytes)
	outBytes := []byte(bounded)
	sum := sha256.Sum256(outBytes)
	hexSHA := hex.EncodeToString(sum[:])

	respObj := map[string]any{
		"ok": resp.StatusCode >= 200 && resp.StatusCode < 300, "url": u.String(),
		"action": stringArg(args, "action"), "method": method, "status_code": resp.StatusCode,
		"response": bounded, "truncated": truncated, "sha256": hexSHA,
	}
	if epCtx.AppRunsDir != "" {
		runID, dlURL, err := persistChromeAppRun(epCtx.AppRunsDir, cfg.Name, "act", u, "response.txt", "text/plain; charset=utf-8", outBytes, hexSHA, truncatePreviewMarkdown(bounded, 4096), time.Since(started).Milliseconds())
		if err != nil {
			return "", fmt.Errorf("connector %s/act: record app-run: %s", cfg.Name, Redact(err.Error(), secrets))
		}
		respObj["run_id"], respObj["download_url"] = runID, dlURL
	}
	payload, _ := json.Marshal(respObj)
	return Redact(string(payload), secrets), nil
}

type chromeAppRunArtifact struct {
	Name        string `json:"name"`
	Bytes       int64  `json:"bytes"`
	SHA256      string `json:"sha256"`
	MimeType    string `json:"mime_type"`
	DownloadURL string `json:"download_url,omitempty"`
}

type chromeAppRunRecord struct {
	Schema          string                 `json:"schema"`
	ID              string                 `json:"id"`
	App             string                 `json:"app"`
	Action          string                 `json:"action"`
	Status          string                 `json:"status"`
	CreatedAt       string                 `json:"created_at"`
	DurationMS      int64                  `json:"duration_ms"`
	Inputs          []chromeAppRunArtifact `json:"inputs"`
	Outputs         []chromeAppRunArtifact `json:"outputs"`
	PreviewMarkdown string                 `json:"preview_markdown,omitempty"`
}

func persistChromeAppRun(appRunsRoot, appName, action string, targetURL *neturl.URL, fileName, mimeType string, data []byte, hexSHA, previewMarkdown string, durationMS int64) (string, string, error) {
	var randBuf [3]byte
	if _, err := rand.Read(randBuf[:]); err != nil {
		return "", "", err
	}
	now := time.Now().UTC()
	runID := fmt.Sprintf("run-%d-%s", now.Unix(), hex.EncodeToString(randBuf[:]))

	runDir := filepath.Join(appRunsRoot, appName, runID)
	outputsDir := filepath.Join(runDir, "outputs")
	if err := os.MkdirAll(outputsDir, 0o700); err != nil {
		return "", "", err
	}
	if err := writeFileAtomic0600(filepath.Join(outputsDir, fileName), data); err != nil {
		return "", "", err
	}

	q := neturl.Values{"app": {appName}, "run": {runID}, "file": {fileName}, "download": {"1"}}
	dlURL := "/surface/app-runs/blob?" + q.Encode()

	urlBytes := []byte(targetURL.String())
	urlSum := sha256.Sum256(urlBytes)
	inputLabel := targetURL.Host + targetURL.Path
	if inputLabel == "" {
		inputLabel = targetURL.String()
	}

	rec := chromeAppRunRecord{
		Schema: chromeAppRunSchema, ID: runID, App: appName, Action: action,
		Status: "ok", CreatedAt: now.Format(time.RFC3339), DurationMS: durationMS,
		Inputs:          []chromeAppRunArtifact{{Name: inputLabel, Bytes: int64(len(urlBytes)), SHA256: hex.EncodeToString(urlSum[:]), MimeType: "text/uri-list"}},
		Outputs:         []chromeAppRunArtifact{{Name: fileName, Bytes: int64(len(data)), SHA256: hexSHA, MimeType: mimeType, DownloadURL: dlURL}},
		PreviewMarkdown: previewMarkdown,
	}
	raw, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return "", "", err
	}
	if err := writeFileAtomic0600(filepath.Join(runDir, "run.json"), append(raw, '\n')); err != nil {
		return "", "", err
	}
	return runID, dlURL, nil
}

func readBoundedRegularFile(filePath string, maxBytes int64) ([]byte, error) {
	info, err := os.Lstat(filePath)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("file is not a regular file")
	}
	if info.Size() > maxBytes {
		return nil, fmt.Errorf("file exceeds %d bytes cap", maxBytes)
	}
	f, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, fmt.Errorf("file exceeds %d bytes cap", maxBytes)
	}
	return data, nil
}

func writeFileAtomic0600(dstPath string, data []byte) error {
	dir := filepath.Dir(dstPath)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".chrome-tmp-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := func() { _ = os.Remove(tmpPath) }
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		cleanup()
		return err
	}
	if _, err := io.Copy(tmp, bytes.NewReader(data)); err != nil {
		_ = tmp.Close()
		cleanup()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return err
	}
	return os.Rename(tmpPath, dstPath)
}

func truncateValidUTF8(data []byte, limit int) (string, bool) {
	if len(data) <= limit {
		if utf8.Valid(data) {
			return string(data), false
		}
		return strings.ToValidUTF8(string(data), ""), false
	}
	sliced := data[:limit]
	for len(sliced) > 0 && !utf8.Valid(sliced) {
		sliced = sliced[:len(sliced)-1]
	}
	return string(sliced), true
}

func truncatePreviewMarkdown(text string, limit int) string {
	s, truncated := truncateValidUTF8([]byte(text), limit)
	if truncated {
		return s + "\n… [truncated]"
	}
	return s
}

func sanitizeBrowserFilename(raw string) (string, bool) {
	name := strings.TrimSpace(raw)
	if name == "" || len(name) > 120 || containsControlChar(name) || strings.ContainsAny(name, `/\`) || name == "." || name == ".." || strings.HasPrefix(name, ".") {
		return "", false
	}
	for _, r := range name {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '_' || r == '-') {
			return "", false
		}
	}
	return name, true
}

func deriveBrowserDownloadFilename(explicitName, cleanOutRel string, u *neturl.URL, contentDisposition string) string {
	for _, candidate := range []string{explicitName, path.Base(cleanOutRel)} {
		if candidate != "." && candidate != "" {
			if safe, ok := sanitizeBrowserFilename(candidate); ok {
				return safe
			}
		}
	}
	if contentDisposition != "" {
		if _, params, err := mime.ParseMediaType(contentDisposition); err == nil {
			if safe, ok := sanitizeBrowserFilename(params["filename"]); ok {
				return safe
			}
		}
	}
	if u != nil && u.Path != "" {
		if safe, ok := sanitizeBrowserFilename(path.Base(u.Path)); ok {
			return safe
		}
	}
	return "download.bin"
}

func detectBrowserMimeType(fileName, contentTypeHeader string) string {
	if contentTypeHeader != "" {
		if mediaType, _, err := mime.ParseMediaType(contentTypeHeader); err == nil && mediaType != "" && mediaType != "application/octet-stream" {
			return mediaType
		}
	}
	switch ext := strings.ToLower(filepath.Ext(fileName)); ext {
	case ".png":
		return "image/png"
	case ".pdf":
		return "application/pdf"
	case ".html", ".htm":
		return "text/html; charset=utf-8"
	case ".json":
		return "application/json; charset=utf-8"
	case ".csv", ".txt", ".md":
		return "text/plain; charset=utf-8"
	default:
		if m := mime.TypeByExtension(ext); m != "" {
			return m
		}
		return "application/octet-stream"
	}
}
