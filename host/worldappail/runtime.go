// Package worldappail is the generic live-execution bridge for AILANG World Apps
// (`apps/<slug>/app.ail`).
//
// Any World App — built-in (embedded via `apps/embed.go`) or operator-installed
// (`~/.ailang-world/apps/<slug>/app.ail`) — implements its pure planning,
// validation, app-chaining, and A2UI card building directly in AILANG and runs
// on a warm zero-capability `ailang serve-api --mcp --verify-contracts` worker
// (~1ms per call, auto-reloading when source SHA-256 changes).
package worldappail

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/sunholo-data/ailang-world/apps"
	"github.com/sunholo-data/ailang-world/host/ailworker"
)

const (
	runTimeout        = 10 * time.Second
	maxWarmAppWorkers = 16
)

type warmAppWorkerEntry struct {
	sourceSHA [32]byte
	worker    *ailworker.Worker
	lastUsed  time.Time
}

var (
	appWorkersMu sync.Mutex
	appWorkers   = map[string]*warmAppWorkerEntry{}
)

func getAppWorker(bin, slug string, src []byte) *ailworker.Worker {
	sum := sha256.Sum256(src)
	key := bin + "|" + slug

	appWorkersMu.Lock()
	defer appWorkersMu.Unlock()

	if ent, ok := appWorkers[key]; ok {
		if ent.sourceSHA == sum {
			ent.lastUsed = time.Now()
			return ent.worker
		}
		// Operator modified app.ail on disk: recycle old worker cleanly.
		_ = ent.worker.Close()
		delete(appWorkers, key)
	}
	if len(appWorkers) >= maxWarmAppWorkers {
		var oldestKey string
		var oldestTime time.Time
		for k, ent := range appWorkers {
			if oldestKey == "" || ent.lastUsed.Before(oldestTime) {
				oldestKey = k
				oldestTime = ent.lastUsed
			}
		}
		if oldestKey != "" {
			_ = appWorkers[oldestKey].worker.Close()
			delete(appWorkers, oldestKey)
		}
	}
	w := ailworker.NewWithBin(bin, slug+"/app.ail", src)
	appWorkers[key] = &warmAppWorkerEntry{
		sourceSHA: sum,
		worker:    w,
		lastUsed:  time.Now(),
	}
	return w
}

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
	Source          string            `json:"source,omitempty"`
	SourceSHA256    string            `json:"source_sha256,omitempty"`
}

// ResolveAppSource resolves `app.ail` for `slug`: first checking the operator's
// local apps directory (`<appsDir>/<slug>/app.ail`), then falling back to the
// built-in embedded `apps/<slug>/app.ail`.
func ResolveAppSource(appsDir, slug string) ([]byte, string, error) {
	return ResolveAppSourceInDirs([]string{appsDir}, slug)
}

// ResolveAppSourceInDirs resolves `app.ail` for `slug` across an ordered list of
// directories (first match wins), falling back to the built-in embedded source.
// Because warm workers key off the SHA-256 of the resolved bytes, edits to a
// disk `app.ail` take effect immediately on the next call without restarting.
func ResolveAppSourceInDirs(dirs []string, slug string) ([]byte, string, error) {
	clean := strings.ToLower(strings.TrimSpace(slug))
	if !safeAppSlugRe.MatchString(clean) {
		return nil, "", fmt.Errorf("worldappail: invalid app slug %q", slug)
	}
	seen := make(map[string]bool, len(dirs))
	for _, rawDir := range dirs {
		dir := strings.TrimSpace(rawDir)
		if dir == "" {
			continue
		}
		dir = filepath.Clean(dir)
		if seen[dir] {
			continue
		}
		seen[dir] = true
		cand := filepath.Join(dir, clean, "app.ail")
		if raw, err := os.ReadFile(cand); err == nil && len(raw) > 0 {
			return raw, cand, nil
		}
	}
	if raw, ok := apps.BuiltinAppAIL(clean); ok {
		return raw, "embedded:apps/" + clean + "/app.ail", nil
	}
	return nil, "", fmt.Errorf("worldappail: no app.ail found for %q", clean)
}

// Run executes `<slug>/app.ail`'s pure `runApp(raw)` entrypoint via a warm
// zero-capability `ailang serve-api --mcp --verify-contracts` worker (~1ms per
// warm call) and decodes its JSON output.
func Run(ctx context.Context, ailangBin, appsDir string, req Request) (Response, error) {
	return RunInDirs(ctx, ailangBin, []string{appsDir}, req)
}

// RunInDirs executes `<slug>/app.ail` resolved across ordered search directories
// (hot-reloading from disk on SHA-256 change with zero daemon restart).
func RunInDirs(ctx context.Context, ailangBin string, dirs []string, req Request) (Response, error) {
	bin := strings.TrimSpace(ailangBin)
	if bin == "" {
		return Response{}, errors.New("worldappail: ailang binary path is empty")
	}
	slug := strings.ToLower(strings.TrimSpace(req.App))
	src, origin, err := ResolveAppSourceInDirs(dirs, slug)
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

	callCtx, cancel := context.WithTimeout(ctx, runTimeout)
	defer cancel()

	var resp Response
	if err := getAppWorker(bin, slug, src).CallJSONString(callCtx, "runApp", map[string]any{
		"raw": string(rawReq),
	}, &resp); err != nil {
		return Response{}, fmt.Errorf("worldappail: runApp %s/app.ail failed: %w", slug, err)
	}
	sum := sha256.Sum256(src)
	resp.SourceSHA256 = fmt.Sprintf("%x", sum[:6])
	if strings.HasPrefix(origin, "embedded:") {
		resp.Source = "embedded"
	} else {
		resp.Source = "disk"
	}
	return resp, nil
}
