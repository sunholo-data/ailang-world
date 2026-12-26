// Package worldappail is the generic live-execution bridge for AILANG World Apps
// (`apps/<slug>/app.ail`).
//
// Any World App — built-in (embedded via `apps/embed.go`) or operator-installed
// (`~/.ailang-world/apps/<slug>/app.ail`) — can implement its pure planning,
// validation, app-chaining, and A2UI card building directly in AILANG and run
// through one thin Go boundary under `--caps IO` only (zero FS/Net/Env caps).
package worldappail

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/sunholo-data/ailang-world/apps"
	"github.com/sunholo-data/ailang-world/host/toolprobe"
)

const runTimeout = 10 * time.Second

var safeAppSlugRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,31}$`)

// Request is the standard World App AILANG ABI input envelope (`world/app-ail/v1`).
type Request struct {
	Action string         `json:"action"`
	App    string         `json:"app"`
	Params map[string]any `json:"params,omitempty"`
}

// ChainDirective is an optional chaining instruction returned by an app.ail module
// (e.g. `files/app.ail` chaining `docparse`).
type ChainDirective struct {
	NextApp   string `json:"next_app,omitempty"`
	Mode      string `json:"mode,omitempty"`
	Filename  string `json:"filename,omitempty"`
	TargetExt string `json:"target_ext,omitempty"`
}

// Response is the standard World App AILANG ABI output envelope (`world/app-ail/v1`).
type Response struct {
	OK              bool              `json:"ok"`
	Error           string            `json:"error,omitempty"`
	App             string            `json:"app,omitempty"`
	Action          string            `json:"action,omitempty"`
	Plan            map[string]any    `json:"plan,omitempty"`
	Chain           *ChainDirective   `json:"chain,omitempty"`
	A2UICards       []json.RawMessage `json:"a2ui_cards,omitempty"`
	SummaryMarkdown string            `json:"summary_markdown,omitempty"`
}

// ResolveAppSource resolves `app.ail` for `slug`: first checking the operator's
// local apps directory (`<appsDir>/<slug>/app.ail`), then falling back to the
// built-in embedded `apps/<slug>/app.ail`.
func ResolveAppSource(appsDir, slug string) ([]byte, string, error) {
	clean := strings.ToLower(strings.TrimSpace(slug))
	if !safeAppSlugRe.MatchString(clean) {
		return nil, "", fmt.Errorf("worldappail: invalid app slug %q", slug)
	}
	if dir := strings.TrimSpace(appsDir); dir != "" {
		cand := filepath.Join(filepath.Clean(dir), clean, "app.ail")
		if raw, err := os.ReadFile(cand); err == nil && len(raw) > 0 {
			return raw, cand, nil
		}
	}
	if raw, ok := apps.BuiltinAppAIL(clean); ok {
		return raw, "embedded:apps/" + clean + "/app.ail", nil
	}
	return nil, "", fmt.Errorf("worldappail: no app.ail found for %q", clean)
}

// Run executes `<slug>/app.ail` via the pinned `ailang` binary with `--caps IO`
// only (isolated temp dir, zero FS/Net/Env capabilities) and decodes its JSON output.
func Run(ctx context.Context, ailangBin, appsDir string, req Request) (Response, error) {
	bin := strings.TrimSpace(ailangBin)
	if bin == "" {
		return Response{}, errors.New("worldappail: ailang binary path is empty")
	}
	slug := strings.ToLower(strings.TrimSpace(req.App))
	src, _, err := ResolveAppSource(appsDir, slug)
	if err != nil {
		return Response{}, err
	}
	req.App = slug
	if strings.TrimSpace(req.Action) == "" {
		req.Action = "describe"
	}

	rawReq, err := json.Marshal(req)
	if err != nil {
		return Response{}, fmt.Errorf("worldappail: marshal request: %w", err)
	}
	argJSON, err := json.Marshal(string(rawReq))
	if err != nil {
		return Response{}, fmt.Errorf("worldappail: encode arg string: %w", err)
	}

	tmpDir, err := os.MkdirTemp("", "world-app-ail-*")
	if err != nil {
		return Response{}, fmt.Errorf("worldappail: create temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	modDir := filepath.Join(tmpDir, slug)
	if err := os.MkdirAll(modDir, 0o700); err != nil {
		return Response{}, fmt.Errorf("worldappail: create module dir: %w", err)
	}
	relMod := slug + "/app.ail"
	if err := os.WriteFile(filepath.Join(tmpDir, filepath.FromSlash(relMod)), src, 0o600); err != nil {
		return Response{}, fmt.Errorf("worldappail: write app.ail: %w", err)
	}
	argsPath := filepath.Join(tmpDir, "args.json")
	if err := os.WriteFile(argsPath, argJSON, 0o600); err != nil {
		return Response{}, fmt.Errorf("worldappail: write args.json: %w", err)
	}

	runEnv := []string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + tmpDir,
		"TMPDIR=" + tmpDir,
	}
	stdout, stderr, err := toolprobe.OutputEnvBoundedTimeout(
		ctx,
		runTimeout,
		bin,
		"",
		runEnv,
		128<<10,
		32<<10,
		"run",
		"--chdir", tmpDir,
		"--quiet",
		"--caps", "IO",
		"--entry", "main",
		"--args-file", argsPath,
		relMod,
	)
	if err != nil {
		detail := strings.TrimSpace(string(stderr))
		if detail != "" {
			return Response{}, fmt.Errorf("worldappail: ailang run %s failed: %w (%s)", relMod, err, detail)
		}
		return Response{}, fmt.Errorf("worldappail: ailang run %s failed: %w", relMod, err)
	}

	out := strings.TrimSpace(string(stdout))
	idx := strings.IndexByte(out, '{')
	if idx < 0 {
		return Response{}, fmt.Errorf("worldappail: no JSON output from %s: %q", relMod, out)
	}
	var resp Response
	if err := json.Unmarshal([]byte(out[idx:]), &resp); err != nil {
		return Response{}, fmt.Errorf("worldappail: parse %s output: %w", relMod, err)
	}
	return resp, nil
}
