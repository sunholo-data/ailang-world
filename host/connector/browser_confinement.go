package connector

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const (
	// MaxBrowserCaptureBytes bounds any single screenshot/download/trace captured
	// from a confined browser session into world/app-run/v1.
	MaxBrowserCaptureBytes = 25 << 20 // 25 MiB
	// MaxBrowserCaptureImageBytes bounds any single inline MCP base64 image block.
	MaxBrowserCaptureImageBytes = 8 << 20 // 8 MiB
	// MaxBrowserCaptureArtifacts caps the number of artifacts captured per browser call.
	MaxBrowserCaptureArtifacts = 8
	// MaxBrowserArgFilenameLen caps optional filename arguments to browser tools.
	MaxBrowserArgFilenameLen = 128
)

var browserPathArgKeys = []string{"filename", "path", "output_path", "download_path", "save_path"}

// CapturedArtifact holds one validated binary/text artifact emitted by a
// confined browser MCP session (either written into its ephemeral output
// directory or returned as an MCP image content block). Raw Data is intentionally
// omitted from JSON marshaling; the daemon persists it into world/app-run/v1 and
// exposes ArtifactRef summaries on CallRecord.Artifacts.
type CapturedArtifact struct {
	Name     string `json:"name"`
	Kind     string `json:"kind"` // "screenshot" | "trace" | "document"
	MimeType string `json:"mime_type"`
	Bytes    int64  `json:"bytes"`
	SHA256   string `json:"sha256"`
	Data     []byte `json:"-"`
}

// ArtifactRef is the content-addressed world/app-run/v1 reference returned to
// callers/agents once a CapturedArtifact has been persisted.
type ArtifactRef struct {
	Name        string `json:"name"`
	Kind        string `json:"kind"`
	Ref         string `json:"ref"`
	SHA256      string `json:"sha256"`
	Bytes       int64  `json:"bytes"`
	MimeType    string `json:"mime_type"`
	DownloadURL string `json:"download_url,omitempty"`
}

// isBrowserConnector reports whether cfg describes a confined browser MCP server.
func isBrowserConnector(cfg *Config) bool {
	if cfg == nil {
		return false
	}
	if cfg.Name == "browser" || len(cfg.AllowedDomains) > 0 {
		return true
	}
	for tn := range cfg.Tools {
		if strings.HasPrefix(tn, "browser_") {
			return true
		}
	}
	return false
}

// normalizeBrowserFlag strips any "=value" suffix for exact forbidden-flag checks,
// while preserving exact flag=value matches like "--remote-debugging-address=0.0.0.0".
func isBrowserArgForbidden(arg string) bool {
	trimmed := strings.TrimSpace(strings.ToLower(arg))
	if trimmed == "" {
		return false
	}
	if BrowserFlagForbidden(trimmed) {
		return true
	}
	if key, _, ok := strings.Cut(trimmed, "="); ok {
		return BrowserFlagForbidden(key)
	}
	return false
}

func configHasForbiddenBrowserFlag(cfg *Config) (string, bool) {
	if cfg == nil {
		return "", false
	}
	for _, arg := range cfg.Command {
		if isBrowserArgForbidden(arg) {
			return arg, true
		}
	}
	return "", false
}

// validateBrowserConfig enforces Row 323 M3 browser confinement invariants at
// connector config parse time:
//   - Refuses dangerous sandbox-disabling or host-profile flags in cfg.Command.
//   - Refuses mutating browser tools declared under mode "read" (requires "draft" or "write").
func validateBrowserConfig(cfg *Config) error {
	if !isBrowserConnector(cfg) {
		return nil
	}
	if badFlag, found := configHasForbiddenBrowserFlag(cfg); found {
		return fmt.Errorf("browser connector %q forbids flag %q (ephemeral isolated profile and browser sandbox are mandatory)", cfg.Name, badFlag)
	}
	for toolName, tool := range cfg.Tools {
		if !BrowserToolModeAllowed(toolName, tool.Mode) {
			return fmt.Errorf("browser tool %q cannot be configured with mode %q (mutating browser actions require draft or write mode)", toolName, tool.Mode)
		}
	}
	return nil
}

// validateBrowserPathArgs enforces leaf-filename confinement on optional
// filename/path arguments passed to browser MCP tools via the Z3-verified
// BrowserArgPathRefusal law.
func validateBrowserPathArgs(cfg *Config, toolName string, args map[string]any) error {
	if len(args) == 0 {
		return nil
	}
	if !isBrowserConnector(cfg) && !strings.HasPrefix(toolName, "browser_") {
		return nil
	}
	for _, key := range browserPathArgKeys {
		raw, exists := args[key]
		if !exists || raw == nil {
			continue
		}
		s, ok := raw.(string)
		if !ok {
			return fmt.Errorf("connector %s/%s: argument %q must be a string filename", cfg.Name, toolName, key)
		}
		refusal := classifyBrowserArgFilename(s)
		if refusal != "allow" {
			return fmt.Errorf("connector %s/%s: argument %q refused (%s)", cfg.Name, toolName, key, refusal)
		}
	}
	return nil
}

func classifyBrowserArgFilename(raw string) string {
	trimmed := strings.TrimSpace(raw)
	nonEmpty := trimmed != ""
	noControl := !containsControlChar(raw) && !strings.ContainsRune(raw, '\x00')
	noAbs := !filepath.IsAbs(trimmed) && !strings.HasPrefix(trimmed, "/") && !strings.HasPrefix(trimmed, `\`) && !hasWindowsDrivePrefix(trimmed)
	noTraversal := trimmed != "." && trimmed != ".." && !strings.Contains(trimmed, "..")
	noSeparator := !strings.ContainsAny(trimmed, `/\`)
	noHidden := !strings.HasPrefix(trimmed, ".")
	lengthOk := len(trimmed) <= MaxBrowserArgFilenameLen
	return BrowserArgPathRefusal(true, nonEmpty, noControl, noAbs, noTraversal, noSeparator, noHidden, lengthOk)
}

func hasWindowsDrivePrefix(s string) bool {
	if len(s) < 2 || s[1] != ':' {
		return false
	}
	c := s[0]
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

// browserSessionWorkspace manages the ephemeral per-session directories for a
// confined browser MCP process: zero personal browser profile/cookies, isolated
// TMPDIR and XDG_* homes, and a confined output directory for screenshot and
// download capture into world/app-run/v1.
type browserSessionWorkspace struct {
	rootDir    string
	profileDir string
	outputDir  string
	tmpDir     string
}

type outputDirEntry struct {
	size        int64
	modTimeNano int64
}

func newBrowserSessionWorkspace(cfg *Config) (*browserSessionWorkspace, error) {
	if !isBrowserConnector(cfg) {
		return nil, nil
	}
	_, hasForbidden := configHasForbiddenBrowserFlag(cfg)
	if hasForbidden {
		return nil, fmt.Errorf("connector %s: browser config contains a forbidden CLI flag", cfg.Name)
	}
	rootDir, err := os.MkdirTemp("", "world-browser-session-*")
	if err != nil {
		return nil, fmt.Errorf("connector %s: create ephemeral browser root: %w", cfg.Name, err)
	}
	if err := os.Chmod(rootDir, 0o700); err != nil {
		_ = os.RemoveAll(rootDir)
		return nil, fmt.Errorf("connector %s: chmod ephemeral browser root: %w", cfg.Name, err)
	}
	profileDir := filepath.Join(rootDir, "profile")
	outputDir := filepath.Join(rootDir, "output")
	tmpDir := filepath.Join(rootDir, "tmp")
	for _, d := range []string{
		profileDir,
		filepath.Join(profileDir, "xdg-config"),
		filepath.Join(profileDir, "xdg-cache"),
		filepath.Join(profileDir, "xdg-data"),
		outputDir,
		tmpDir,
	} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			_ = os.RemoveAll(rootDir)
			return nil, fmt.Errorf("connector %s: create ephemeral browser subdir: %w", cfg.Name, err)
		}
	}
	if !BrowserProfileIsolationOk(true, rootDir != "", profileDir != "", outputDir != "", hasForbidden) {
		_ = os.RemoveAll(rootDir)
		return nil, fmt.Errorf("connector %s: browser profile isolation invariant failed", cfg.Name)
	}
	return &browserSessionWorkspace{
		rootDir:    rootDir,
		profileDir: profileDir,
		outputDir:  outputDir,
		tmpDir:     tmpDir,
	}, nil
}

func (w *browserSessionWorkspace) Cleanup() {
	if w == nil || w.rootDir == "" {
		return
	}
	_ = os.RemoveAll(w.rootDir)
}

// browserCommandFamily detects known Playwright or Chrome DevTools MCP commands
// so we inject CLI isolation/output flags only for binaries that understand them
// (never breaking custom wrappers or Go test helper binaries).
func browserCommandFamily(cmd []string) string {
	for _, tok := range cmd {
		lower := strings.ToLower(strings.TrimSpace(tok))
		if strings.Contains(lower, "@playwright/mcp") || strings.Contains(lower, "playwright-mcp") {
			return "playwright"
		}
		if strings.Contains(lower, "chrome-devtools-mcp") {
			return "chrome-devtools"
		}
	}
	return ""
}

func hasFlagPrefix(args []string, flag string) bool {
	prefix := flag + "="
	for _, a := range args {
		if a == flag || strings.HasPrefix(a, prefix) {
			return true
		}
	}
	return false
}

// commandWithIsolation returns the subprocess argv with ephemeral output-dir
// and isolation flags injected for known Playwright / Chrome DevTools MCP servers.
func (w *browserSessionWorkspace) commandWithIsolation(baseCmd []string) []string {
	out := append([]string(nil), baseCmd...)
	if w == nil || len(out) == 0 {
		return out
	}
	switch browserCommandFamily(out) {
	case "playwright":
		if !hasFlagPrefix(out, "--isolated") {
			out = append(out, "--isolated")
		}
		if !hasFlagPrefix(out, "--output-dir") {
			out = append(out, "--output-dir", w.outputDir)
		}
	case "chrome-devtools":
		if !hasFlagPrefix(out, "--isolated") {
			out = append(out, "--isolated")
		}
	}
	return out
}

// applyEnvOverrides layers isolated profile, output, TMPDIR, and XDG_* variables
// onto env, replacing any inherited ambient values.
func (w *browserSessionWorkspace) applyEnvOverrides(env []string) []string {
	if w == nil {
		return env
	}
	overrides := map[string]string{
		"WORLD_BROWSER_PROFILE_DIR": w.profileDir,
		"WORLD_BROWSER_OUTPUT_DIR":  w.outputDir,
		"TMPDIR":                    w.tmpDir,
		"XDG_CONFIG_HOME":           filepath.Join(w.profileDir, "xdg-config"),
		"XDG_CACHE_HOME":            filepath.Join(w.profileDir, "xdg-cache"),
		"XDG_DATA_HOME":             filepath.Join(w.profileDir, "xdg-data"),
	}
	out := make([]string, 0, len(env)+len(overrides))
	for _, kv := range env {
		if k, _, ok := strings.Cut(kv, "="); ok {
			if _, replaced := overrides[k]; replaced {
				continue
			}
		}
		out = append(out, kv)
	}
	keys := make([]string, 0, len(overrides))
	for k := range overrides {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		out = append(out, k+"="+overrides[k])
	}
	return out
}

// snapshotOutputDir records regular file entries currently present in outputDir
// before a tool invocation so post-call capture picks up only newly emitted or
// updated artifacts.
func (w *browserSessionWorkspace) snapshotOutputDir() map[string]outputDirEntry {
	snap := map[string]outputDirEntry{}
	if w == nil || w.outputDir == "" {
		return snap
	}
	entries, err := os.ReadDir(w.outputDir)
	if err != nil {
		return snap
	}
	for _, ent := range entries {
		full := filepath.Join(w.outputDir, ent.Name())
		info, err := os.Lstat(full)
		if err != nil || info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			continue
		}
		snap[ent.Name()] = outputDirEntry{
			size:        info.Size(),
			modTimeNano: info.ModTime().UnixNano(),
		}
	}
	return snap
}

// collectNewArtifacts captures newly written/updated allowed files from outputDir
// and any inline MCP image content blocks from mcpResp, enforcing the Z3-verified
// BrowserCaptureArtifactRefusal and BrowserCaptureExtKind laws. Consumed scratch
// files are removed from outputDir after reading so later calls stay isolated.
func (w *browserSessionWorkspace) collectNewArtifacts(before map[string]outputDirEntry, mcpResp string) []CapturedArtifact {
	var artifacts []CapturedArtifact
	seenSHA := map[string]bool{}
	usedNames := map[string]bool{}

	if w != nil && w.outputDir != "" {
		entries, err := os.ReadDir(w.outputDir)
		if err == nil {
			names := make([]string, 0, len(entries))
			for _, ent := range entries {
				names = append(names, ent.Name())
			}
			sort.Strings(names)

			for _, name := range names {
				full := filepath.Join(w.outputDir, name)
				info, err := os.Lstat(full)
				if err != nil {
					continue
				}
				notSymlink := info.Mode()&os.ModeSymlink == 0
				isRegular := info.Mode().IsRegular()
				if prev, existed := before[name]; existed && notSymlink && isRegular &&
					prev.size == info.Size() && prev.modTimeNano == info.ModTime().UnixNano() {
					continue
				}
				nameOk := classifyBrowserArgFilename(name) == "allow"
				ext := strings.ToLower(filepath.Ext(name))
				kind := BrowserCaptureExtKind(ext)
				extAllowed := kind != "refused"
				sizeInt := int(info.Size())
				if info.Size() > int64(MaxBrowserCaptureBytes) {
					sizeInt = MaxBrowserCaptureBytes + 1
				}
				if BrowserCaptureArtifactRefusal(
					nameOk, notSymlink, isRegular, extAllowed,
					sizeInt, MaxBrowserCaptureBytes, len(artifacts), MaxBrowserCaptureArtifacts,
				) != "allow" {
					continue
				}
				data, err := readBoundedRegularFile(full, MaxBrowserCaptureBytes)
				if err != nil || len(data) == 0 {
					continue
				}
				sum := sha256.Sum256(data)
				shaHex := hex.EncodeToString(sum[:])
				// Remove consumed scratch file so the next call captures only fresh files.
				_ = os.Remove(full)
				if seenSHA[shaHex] {
					continue
				}
				seenSHA[shaHex] = true
				usedNames[name] = true
				artifacts = append(artifacts, CapturedArtifact{
					Name:     name,
					Kind:     kind,
					MimeType: detectBrowserArtifactMimeType(name),
					Bytes:    int64(len(data)),
					SHA256:   shaHex,
					Data:     data,
				})
			}
		}
	}

	// Capture any inline MCP image blocks (e.g. Playwright browser_take_screenshot
	// returning base64 PNG/JPEG/WebP), deduplicated by SHA-256.
	inlineImgs := ExtractAllMCPImageArtifacts(mcpResp)
	imgIdx := 0
	for _, img := range inlineImgs {
		if seenSHA[img.SHA256] {
			continue
		}
		if BrowserCaptureArtifactRefusal(
			true, true, true, img.Kind == "screenshot",
			int(img.Bytes), MaxBrowserCaptureImageBytes, len(artifacts), MaxBrowserCaptureArtifacts,
		) != "allow" {
			break
		}
		ext := filepath.Ext(img.Name)
		if ext == "" {
			ext = ".png"
		}
		candidate := img.Name
		for candidate == "" || usedNames[candidate] {
			imgIdx++
			if imgIdx == 1 {
				candidate = "screenshot" + ext
			} else {
				candidate = fmt.Sprintf("screenshot-%d%s", imgIdx, ext)
			}
		}
		img.Name = candidate
		seenSHA[img.SHA256] = true
		usedNames[candidate] = true
		artifacts = append(artifacts, img)
	}
	return artifacts
}

func readBoundedRegularFile(path string, maxBytes int) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return nil, errors.New("not a regular file")
	}
	if info.Size() <= 0 || info.Size() > int64(maxBytes) {
		return nil, errors.New("file size out of bounds")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, int64(maxBytes)+1))
	if err != nil {
		return nil, err
	}
	if len(data) == 0 || len(data) > maxBytes {
		return nil, errors.New("file size out of bounds")
	}
	return data, nil
}

// ExtractAllMCPImageArtifacts decodes every valid base64 image block in an MCP
// tools/call JSON payload (content[].type == "image") up to MaxBrowserCaptureArtifacts.
func ExtractAllMCPImageArtifacts(raw string) []CapturedArtifact {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed[0] != '{' {
		return nil
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(trimmed), &parsed); err != nil {
		return nil
	}
	blocks, ok := parsed["content"].([]any)
	if !ok {
		return nil
	}
	var out []CapturedArtifact
	seenSHA := map[string]bool{}
	for _, b := range blocks {
		if len(out) >= MaxBrowserCaptureArtifacts {
			break
		}
		bm, ok := b.(map[string]any)
		if !ok || bm["type"] != "image" {
			continue
		}
		mimeStr, _ := bm["mimeType"].(string)
		if mimeStr == "" {
			mimeStr, _ = bm["mime_type"].(string)
		}
		var ext, canonicalMime string
		switch strings.ToLower(strings.TrimSpace(mimeStr)) {
		case "image/png":
			ext = ".png"
			canonicalMime = "image/png"
		case "image/jpeg", "image/jpg":
			ext = ".jpg"
			canonicalMime = "image/jpeg"
		case "image/webp":
			ext = ".webp"
			canonicalMime = "image/webp"
		default:
			continue
		}
		if BrowserCaptureExtKind(ext) != "screenshot" {
			continue
		}
		dataStr, _ := bm["data"].(string)
		clean := strings.Map(func(r rune) rune {
			if r == ' ' || r == '\n' || r == '\r' || r == '\t' {
				return -1
			}
			return r
		}, dataStr)
		if clean == "" || len(clean) > MaxBrowserCaptureImageBytes*4/3+4 {
			continue
		}
		decoded, err := base64.StdEncoding.DecodeString(clean)
		if err != nil || len(decoded) == 0 || len(decoded) > MaxBrowserCaptureImageBytes {
			continue
		}
		sum := sha256.Sum256(decoded)
		shaHex := hex.EncodeToString(sum[:])
		if seenSHA[shaHex] {
			continue
		}
		seenSHA[shaHex] = true
		name := "screenshot" + ext
		if len(out) > 0 {
			name = fmt.Sprintf("screenshot-%d%s", len(out)+1, ext)
		}
		out = append(out, CapturedArtifact{
			Name:     name,
			Kind:     "screenshot",
			MimeType: canonicalMime,
			Bytes:    int64(len(decoded)),
			SHA256:   shaHex,
			Data:     decoded,
		})
	}
	return out
}

func detectBrowserArtifactMimeType(name string) string {
	ext := strings.ToLower(filepath.Ext(name))
	switch ext {
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".webp":
		return "image/webp"
	case ".svg":
		return "image/svg+xml"
	case ".json", ".har":
		return "application/json; charset=utf-8"
	case ".txt", ".log", ".csv":
		return "text/plain; charset=utf-8"
	case ".md":
		return "text/markdown; charset=utf-8"
	case ".html":
		return "text/html; charset=utf-8"
	case ".xml":
		return "application/xml; charset=utf-8"
	case ".pdf":
		return "application/pdf"
	case ".zip":
		return "application/zip"
	case ".docx":
		return "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	case ".xlsx":
		return "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	case ".pptx":
		return "application/vnd.openxmlformats-officedocument.presentationml.presentation"
	}
	if m := mime.TypeByExtension(ext); m != "" {
		return m
	}
	return "application/octet-stream"
}
