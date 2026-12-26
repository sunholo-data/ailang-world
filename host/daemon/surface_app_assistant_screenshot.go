package daemon

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/sunholo-data/ailang-world/host/toolprobe"
)

const (
	// SurfaceAssistantScreenshotSchema is the response schema for
	// POST /surface/apps/assistant/screenshot.
	SurfaceAssistantScreenshotSchema = "world/surface-assistant-screenshot/v1"

	maxAssistantScreenshotReqBytes = 4 * 1024 // 4 KiB
	maxAssistantScreenshotRawBytes = 1536 * 1024
	assistantScreenshotTimeout     = 20 * time.Second
	assistantScreenshotDefaultW    = 1280
	assistantScreenshotDefaultH    = 800
	assistantScreenshotMinW        = 320
	assistantScreenshotMinH        = 240
	assistantScreenshotMaxW        = 1280
	assistantScreenshotMaxH        = 1000
)

type surfaceAssistantScreenshotRequest struct {
	Pathname string `json:"pathname,omitempty"`
	Search   string `json:"search,omitempty"`
	Hash     string `json:"hash,omitempty"`
	Width    int    `json:"width,omitempty"`
	Height   int    `json:"height,omitempty"`
}

type surfaceAssistantScreenshotReply struct {
	Schema string `json:"schema"`
	OK     bool   `json:"ok"`
	PNGB64 string `json:"png_b64"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Bytes  int    `json:"bytes"`
	URL    string `json:"url"`
}

func hasControlOrSpace(s string) bool {
	for _, r := range s {
		if r < 0x20 || r == 0x7f || r == ' ' || r == '\t' || r == '\r' || r == '\n' {
			return true
		}
	}
	return false
}

// buildLoopbackSurfaceScreenshotURL constructs a strictly pinned loopback
// http://127.0.0.1:<port>/surface... URL for daemon-side headless screenshot
// capture. Only /surface and /surface/repos are allowed; arbitrary paths or
// hosts are refused.
func buildLoopbackSurfaceScreenshotURL(daemonAddr, pathname, search, hash string) (string, error) {
	port := "7644"
	if addr := strings.TrimSpace(daemonAddr); addr != "" {
		if _, p, err := net.SplitHostPort(addr); err == nil && p != "" {
			if n, err := strconv.Atoi(p); err == nil && n >= 1 && n <= 65535 {
				port = strconv.Itoa(n)
			}
		}
	}

	p := strings.TrimSpace(pathname)
	if p == "" {
		p = "/surface"
	}
	if p != "/surface" && p != "/surface/repos" {
		return "", fmt.Errorf("pathname %q is not an allowed surface route", p)
	}

	s := strings.TrimSpace(search)
	if s != "" {
		if !strings.HasPrefix(s, "?") || len(s) > 256 || hasControlOrSpace(s) || strings.ContainsAny(s, `#\`) {
			return "", errors.New("invalid search query for surface screenshot")
		}
	}

	h := strings.TrimSpace(hash)
	if h != "" {
		if !strings.HasPrefix(h, "#") || len(h) > 256 || hasControlOrSpace(h) || strings.Contains(h, `\`) {
			return "", errors.New("invalid hash fragment for surface screenshot")
		}
	}

	return fmt.Sprintf("http://127.0.0.1:%s%s%s%s", port, p, s, h), nil
}

func clampAssistantScreenshotDims(w, h int) (int, int) {
	if w <= 0 {
		w = assistantScreenshotDefaultW
	}
	if h <= 0 {
		h = assistantScreenshotDefaultH
	}
	if w < assistantScreenshotMinW {
		w = assistantScreenshotMinW
	} else if w > assistantScreenshotMaxW {
		w = assistantScreenshotMaxW
	}
	if h < assistantScreenshotMinH {
		h = assistantScreenshotMinH
	} else if h > assistantScreenshotMaxH {
		h = assistantScreenshotMaxH
	}
	return w, h
}

func findAssistantChromeBinary() (string, error) {
	for _, candidate := range []string{"google-chrome", "chromium", "chromium-browser"} {
		if p, err := exec.LookPath(candidate); err == nil && p != "" {
			return p, nil
		}
	}
	for _, macPath := range []string{
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
		"/Applications/Chromium.app/Contents/MacOS/Chromium",
	} {
		if info, err := os.Stat(macPath); err == nil && !info.IsDir() {
			return macPath, nil
		}
	}
	return "", errors.New("headless Chrome/Chromium binary not found")
}

func captureLoopbackSurfacePNG(ctx context.Context, targetURL string, width, height int) ([]byte, error) {
	chromeBin, err := findAssistantChromeBinary()
	if err != nil {
		return nil, err
	}
	tmpDir, err := os.MkdirTemp("", "world-asst-shot-*")
	if err != nil {
		return nil, fmt.Errorf("create temp screenshot dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	profileDir := filepath.Join(tmpDir, "profile")
	outPath := filepath.Join(tmpDir, "shot.png")
	chromeArgs := []string{
		"--headless=new",
		"--disable-gpu",
		"--hide-scrollbars",
		"--virtual-time-budget=2500",
		"--user-data-dir=" + profileDir,
		fmt.Sprintf("--window-size=%d,%d", width, height),
		"--screenshot=" + outPath,
		targetURL,
	}

	env := []string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + tmpDir,
		"TMPDIR=" + tmpDir,
	}
	_, stderr, err := toolprobe.OutputEnvBoundedTimeout(ctx, assistantScreenshotTimeout, chromeBin, "", env, 32<<10, 32<<10, chromeArgs...)
	if err != nil {
		detail := strings.TrimSpace(string(stderr))
		if detail != "" {
			return nil, fmt.Errorf("headless chrome failed: %w (%s)", err, assistantTruncateRunes(detail, 180))
		}
		return nil, fmt.Errorf("headless chrome failed: %w", err)
	}

	f, err := os.Open(outPath)
	if err != nil {
		return nil, fmt.Errorf("read captured screenshot: %w", err)
	}
	defer f.Close()

	data, err := io.ReadAll(io.LimitReader(f, maxAssistantScreenshotRawBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read captured screenshot: %w", err)
	}
	if len(data) > maxAssistantScreenshotRawBytes {
		return nil, errors.New("captured screenshot exceeds size limit")
	}
	return data, nil
}

// handleSurfaceAssistantScreenshot serves POST /surface/apps/assistant/screenshot
// behind approvalRoute. It captures a loopback headless PNG of this daemon's own
// /surface view so embedded WebViews without getDisplayMedia (such as World.app)
// get seamless one-click screenshots.
func (d *Daemon) handleSurfaceAssistantScreenshot(w http.ResponseWriter, r *http.Request, origins []string) {
	setSurfaceInputHeaders(w)
	if r.URL.RawQuery != "" {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", unknownSurfaceKeyMessage)
		return
	}
	origin, fetch, media := r.Header.Values("Origin"), r.Header.Values("Sec-Fetch-Site"), r.Header.Values("Content-Type")
	switch {
	case len(r.Header.Values("Authorization")) != 0 || len(r.Header.Values("Cookie")) != 0:
		writeApprovalRefusal(w, http.StatusForbidden, "Forbidden", "assistant screenshot does not accept cookies or authorization headers")
		return
	case len(origin) != 1 || !allowedApprovalOrigin(r.Header.Get("Origin"), origins):
		writeApprovalRefusal(w, http.StatusForbidden, "CrossOrigin", crossOriginReason(r.Header.Get("Origin")))
		return
	case len(fetch) > 1 || !sameOriginFetch(r.Header.Get("Sec-Fetch-Site")):
		writeApprovalRefusal(w, http.StatusForbidden, "CrossOrigin", "Sec-Fetch-Site must be same-origin when sent")
		return
	}
	if len(media) != 1 {
		writeApprovalRefusal(w, http.StatusUnsupportedMediaType, "UnsupportedMediaType", "use application/json")
		return
	}
	mediaType, _, err := mime.ParseMediaType(media[0])
	if err != nil || mediaType != "application/json" {
		writeApprovalRefusal(w, http.StatusUnsupportedMediaType, "UnsupportedMediaType", "use application/json")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxAssistantScreenshotReqBytes)
	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeApprovalRefusal(w, http.StatusRequestEntityTooLarge, "TooLarge", "request body exceeds 4 KiB limit")
			return
		}
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "failed to read request body")
		return
	}

	dec := json.NewDecoder(bytes.NewReader(bodyBytes))
	dec.DisallowUnknownFields()
	var req surfaceAssistantScreenshotRequest
	if err := dec.Decode(&req); err != nil {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "invalid JSON request: "+err.Error())
		return
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "unexpected trailing JSON data")
		return
	}

	targetURL, err := buildLoopbackSurfaceScreenshotURL(d.Addr(), req.Pathname, req.Search, req.Hash)
	if err != nil {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", err.Error())
		return
	}
	width, height := clampAssistantScreenshotDims(req.Width, req.Height)

	rc := http.NewResponseController(w)
	_ = rc.SetWriteDeadline(time.Now().Add(assistantScreenshotTimeout + 10*time.Second))

	runner := d.assistantScreenshotRunner
	if runner == nil {
		runner = captureLoopbackSurfacePNG
	}
	pngBytes, err := runner(r.Context(), targetURL, width, height)
	if err != nil {
		writeApprovalRefusal(w, http.StatusServiceUnavailable, "ScreenshotUnavailable", err.Error())
		return
	}
	if len(pngBytes) < len(assistantPNGMagic) || !bytes.Equal(pngBytes[:len(assistantPNGMagic)], assistantPNGMagic) {
		writeApprovalRefusal(w, http.StatusBadGateway, "InvalidScreenshot", "captured output was not a valid PNG")
		return
	}
	if base64.StdEncoding.EncodedLen(len(pngBytes)) > maxAssistantScreenshotB64Bytes {
		writeApprovalRefusal(w, http.StatusRequestEntityTooLarge, "TooLarge", "captured screenshot exceeds 2 MiB base64 limit")
		return
	}

	writeApprovalJSON(w, http.StatusOK, surfaceAssistantScreenshotReply{
		Schema: SurfaceAssistantScreenshotSchema,
		OK:     true,
		PNGB64: base64.StdEncoding.EncodeToString(pngBytes),
		Width:  width,
		Height: height,
		Bytes:  len(pngBytes),
		URL:    targetURL,
	})
}
