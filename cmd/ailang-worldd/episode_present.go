package main

// Bridge 2 (design_docs/planned/w-world-os-assistant.md §3):
// `ailang-worldd episode present <episode>` synthesizes a deterministic,
// zero-LLM-cost A2UI review-brief view (world/a2ui-view/v1) from the episode's
// report (GET /v1/episodes/<ep>/report) and optional git diff --stat, and
// publishes it to POST /surface/episode-views.json?episode=<ep>.
//
// It works identically for launched episodes and external harnesses (PLE,
// pkg-swarm, Ollama Cloud), and is also invoked fail-soft by `episode finish`
// before staging a `--confirm-on-surface` confirmation card.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/sunholo-data/ailang-world/host/daemon"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/surface"
	"github.com/sunholo-data/ailang-world/host/verbs"
	"github.com/sunholo-data/ailang-world/host/worktree"
)

const (
	reviewBriefPurpose  = "review-brief"
	reviewBriefTitle    = "Review Brief"
	maxReviewBriefFiles = 12
	maxReviewBriefMedia = 6
)

const episodePresentHelp = `usage: ailang-worldd [--addr <url>] episode present <episode> [--json] [--addr <url>] [--session <token|file>] [--sessions-dir <dir>] [--workspace-root <dir>]

Synthesizes a deterministic A2UI Review Brief from GET /v1/episodes/<episode>/report
(and optional git diff --stat when the episode worktree exists) and publishes it
to POST /surface/episode-views.json?episode=<episode>.

Works for both launched episodes and external harnesses (PLE, pkg-swarm, Ollama Cloud).

  --json                 print JSON summary including the published A2UI view
  --addr <url>           the daemon (default: global --addr, ` + daemon.DefaultAddr + `; host:port accepted)
  --daemon <url>         alias for --addr
  --session <val>        session token or file (default: $WORLD_SESSION or <sessions-dir>/<episode>.session)
  --sessions-dir <dir>   where <episode>.session is looked up (default ~/.ailang/world/sessions)
  --workspace-root <dir> workspace root for optional git diff --stat (fail-soft if absent)

Exit 1 when the episode has no committed calls or publishing fails.
`

type presentResult struct {
	Episode  string           `json:"episode"`
	Purpose  string           `json:"purpose"`
	Revision int              `json:"revision,omitempty"`
	Ref      string           `json:"ref,omitempty"`
	View     surface.A2UIView `json:"view"`
}

func runEpisodePresent(globalAddr string, args []string, stdout, stderr io.Writer) int {
	def := defaultWorldPaths()
	fs := flag.NewFlagSet("ailang-worldd episode present", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {}
	asJSON := fs.Bool("json", false, "print JSON summary")
	addr := fs.String("addr", "", "daemon address (host:port or URL)")
	daemonAddr := fs.String("daemon", "", "alias for --addr")
	session := fs.String("session", "", "session token or file")
	sessionsDir := fs.String("sessions-dir", defaultSessionsDir(), "sessions directory")
	wsRoot := fs.String("workspace-root", def.workspaceRoot, "workspace root for optional git diff --stat")

	positional, err := verbs.ParseInterleaved(fs, args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, episodePresentHelp)
			return exitOK
		}
		fmt.Fprint(stderr, episodePresentHelp)
		return exitUsage
	}
	if len(positional) != 1 || positional[0] == "" {
		fmt.Fprint(stderr, episodePresentHelp)
		return exitUsage
	}
	ep := positional[0]
	if !surface.EpisodeGrammar.MatchString(ep) {
		fmt.Fprintf(stderr, "ailang-worldd episode present: invalid episode id %q\n", ep)
		return exitUsage
	}

	base := globalAddr
	if *daemonAddr != "" {
		base = *daemonAddr
	}
	if *addr != "" {
		base = *addr
	}
	if base == "" {
		base = daemon.DefaultAddr
	}

	ctx, cancel := budgetContext(whyBudget)
	defer cancel()

	c := newClient(base)
	_, rep, err := fetchReport(ctx, c, ep)
	if errors.Is(err, errNoCalls) {
		fmt.Fprintf(stderr, "ailang-worldd episode present: episode %s has no committed calls\n", ep)
		return exitUsage
	}
	if err != nil {
		fmt.Fprintf(stderr, "ailang-worldd episode present: %v\n", err)
		return exitUsage
	}

	wt := ""
	if *wsRoot != "" {
		wt = filepath.Join(*wsRoot, ep)
	}
	diffStat := readWorktreeDiffStat(ctx, wt, rep.Start)
	view := buildReviewBriefView(rep, diffStat)

	token := resolvePresentSessionToken(*session, *sessionsDir, ep)
	res, err := publishReviewBrief(ctx, c, ep, view, token)
	if err != nil {
		fmt.Fprintf(stderr, "ailang-worldd episode present: %v\n", err)
		return exitUsage
	}

	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(res); err != nil {
			fmt.Fprintf(stderr, "ailang-worldd episode present: encode json: %v\n", err)
			return exitUsage
		}
		return exitOK
	}

	files := collectReviewFiles(rep)
	refusals := rep.PlanRefusals.Count + rep.HandlerRefusals.Count
	if res.Revision > 0 {
		fmt.Fprintf(stdout, "presented %s for %s (rev %d, %d %s, %d %s, %d %s)\n",
			res.Purpose, ep, res.Revision,
			rep.TotalCalls, pluralWord(rep.TotalCalls, "call", "calls"),
			len(files), pluralWord(len(files), "file", "files"),
			refusals, pluralWord(refusals, "refusal", "refusals"))
	} else {
		fmt.Fprintf(stdout, "presented %s for %s (%d %s, %d %s, %d %s)\n",
			res.Purpose, ep,
			rep.TotalCalls, pluralWord(rep.TotalCalls, "call", "calls"),
			len(files), pluralWord(len(files), "file", "files"),
			refusals, pluralWord(refusals, "refusal", "refusals"))
	}
	return exitOK
}

// presentEpisodeReportBestEffort synthesizes and publishes the review-brief A2UI
// view for an episode, logging a warning to stderr on any error without ever
// failing the caller (used by `episode finish` before `--confirm-on-surface`).
func presentEpisodeReportBestEffort(ctx context.Context, c *client, rep daemon.EpisodeReport, sessionsDir, worktreeDir string, stderr io.Writer) {
	if c == nil || rep.Episode == "" {
		return
	}
	pctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	diffStat := readWorktreeDiffStat(pctx, worktreeDir, rep.Start)
	view := buildReviewBriefView(rep, diffStat)
	token := resolvePresentSessionToken("", sessionsDir, rep.Episode)
	if _, err := publishReviewBrief(pctx, c, rep.Episode, view, token); err != nil && stderr != nil {
		fmt.Fprintf(stderr, "warning: could not publish review-brief view for %s: %v\n", rep.Episode, err)
	}
}

// resolvePresentSessionToken resolves an optional session token without failing
// when none is present (external harnesses or tests without a session file).
func resolvePresentSessionToken(explicit, sessionsDir, episode string) string {
	if explicit != "" || os.Getenv(sessionEnvVar) != "" {
		if tok, err := resolveSession(explicit, io.Discard); err == nil {
			return tok
		}
		return ""
	}
	if sessionsDir == "" || episode == "" {
		return ""
	}
	path := filepath.Join(sessionsDir, episode+".session")
	if _, err := os.Stat(path); err != nil {
		return ""
	}
	if tok, err := resolveSession(path, io.Discard); err == nil {
		return tok
	}
	return ""
}

// publishReviewBrief validates view locally against surface.ValidateA2UIView and
// POSTs it to /surface/episode-views.json?episode=<ep> (loopback HTTP, no cookies).
func publishReviewBrief(ctx context.Context, c *client, episode string, view surface.A2UIView, sessionToken string) (presentResult, error) {
	payload, err := json.Marshal(view)
	if err != nil {
		return presentResult{}, fmt.Errorf("marshal view: %w", err)
	}
	if _, err := surface.ValidateA2UIView(payload); err != nil {
		return presentResult{}, fmt.Errorf("synthesized view failed validation: %w", err)
	}

	path := "/surface/episode-views.json?episode=" + url.QueryEscape(episode)
	var headers map[string]string
	if sessionToken != "" {
		headers = map[string]string{"Authorization": "Bearer " + sessionToken}
	}
	status, _, body, err := c.doRequest(ctx, http.MethodPost, path, bytes.NewReader(payload), headers)
	if err != nil {
		return presentResult{}, err
	}
	if status != http.StatusOK && status != http.StatusCreated {
		return presentResult{}, fmt.Errorf("POST %s returned HTTP %d: %s", path, status, strings.TrimSpace(string(body)))
	}

	res := presentResult{
		Episode: episode,
		Purpose: view.Purpose,
		View:    view,
	}
	var srvResp struct {
		Revision int    `json:"revision"`
		Ref      string `json:"ref"`
	}
	if json.Unmarshal(body, &srvResp) == nil {
		res.Revision = srvResp.Revision
		res.Ref = srvResp.Ref
	}
	return res, nil
}

type reviewFileEntry struct {
	Path string
	Op   string
}

// buildReviewBriefView synthesizes a deterministic, zero-LLM-cost A2UI v1.0 view
// conforming strictly to surface.ValidateA2UIView.
func buildReviewBriefView(rep daemon.EpisodeReport, diffStat string) surface.A2UIView {
	files := collectReviewFiles(rep)
	extraTruncated := rep.Writes.WrittenTruncated + rep.Writes.ProducedTruncated
	totalFiles := len(files) + extraTruncated
	refusals := rep.PlanRefusals.Count + rep.HandlerRefusals.Count

	badgeChildren := []string{"badge-calls", "badge-files", "badge-refusals"}
	refusalTone := "good"
	if refusals > 0 {
		refusalTone = "warn"
	}

	components := []surface.A2UIComponent{}
	rootChildren := []string{"badges", "summary", "checklist"}

	badgeComponents := []surface.A2UIComponent{
		{
			ID:   "badge-calls",
			Type: "grade-badge",
			Props: map[string]any{
				"label":  fmt.Sprintf("%d %s", rep.TotalCalls, pluralWord(rep.TotalCalls, "call", "calls")),
				"tone":   "neutral",
				"metric": "calls",
			},
		},
		{
			ID:   "badge-files",
			Type: "grade-badge",
			Props: map[string]any{
				"label":  fmt.Sprintf("%d %s changed", totalFiles, pluralWord(totalFiles, "file", "files")),
				"tone":   "neutral",
				"metric": "files",
			},
		},
		{
			ID:   "badge-refusals",
			Type: "grade-badge",
			Props: map[string]any{
				"label":  fmt.Sprintf("%d %s", refusals, pluralWord(refusals, "refusal", "refusals")),
				"tone":   refusalTone,
				"metric": "refusals",
			},
		},
	}

	if rep.Cost != nil {
		badgeChildren = append(badgeChildren, "badge-cost")
		badgeComponents = append(badgeComponents, surface.A2UIComponent{
			ID:   "badge-cost",
			Type: "grade-badge",
			Props: map[string]any{
				"label":  formatCostBadge(*rep.Cost),
				"tone":   "neutral",
				"metric": "cost",
			},
		})
	}

	summaryText := buildReviewSummaryLine(rep, totalFiles, refusals, diffStat)
	checklistItems := buildReviewChecklist(rep, totalFiles, refusals)

	var fileComponents []surface.A2UIComponent
	if len(files) > 0 {
		rootChildren = append(rootChildren, "files")
		listItems := make([]any, 0, min(len(files), maxReviewBriefFiles)+1)
		limit := min(len(files), maxReviewBriefFiles)
		for i := 0; i < limit; i++ {
			f := files[i]
			listItems = append(listItems, sanitizeA2UIText(fmt.Sprintf("%s: %s", f.Op, f.Path)))
		}
		if overflow := totalFiles - limit; overflow > 0 {
			listItems = append(listItems, fmt.Sprintf("+%d more", overflow))
		}
		fileComponents = append(fileComponents, surface.A2UIComponent{
			ID:   "files",
			Type: "list",
			Props: map[string]any{
				"items": listItems,
			},
		})
	}

	mediaItems := collectReviewMedia(rep, files)
	var mediaComponents []surface.A2UIComponent
	for i, m := range mediaItems {
		id := fmt.Sprintf("media-%d", i+1)
		rootChildren = append(rootChildren, id)
		mediaComponents = append(mediaComponents, surface.A2UIComponent{
			ID:   id,
			Type: "media",
			Props: map[string]any{
				"outputRef": m.Path,
				"blobUrl":   buildEpisodeBlobURL(rep.Episode, m.Path),
				"mediaKind": m.Kind,
				"alt":       sanitizeA2UIText(m.Path),
				"caption":   sanitizeA2UIText(m.Path),
			},
		})
	}

	components = append(components,
		surface.A2UIComponent{
			ID:       "root",
			Type:     "column",
			Children: rootChildren,
		},
		surface.A2UIComponent{
			ID:       "badges",
			Type:     "row",
			Children: badgeChildren,
		},
	)
	components = append(components, badgeComponents...)
	components = append(components,
		surface.A2UIComponent{
			ID:       "summary",
			Type:     "card",
			Children: []string{"summary-text"},
			Props: map[string]any{
				"title": "Summary",
			},
		},
		surface.A2UIComponent{
			ID:   "summary-text",
			Type: "text",
			Props: map[string]any{
				"text": sanitizeA2UIText(summaryText),
			},
		},
		surface.A2UIComponent{
			ID:   "checklist",
			Type: "checklist",
			Props: map[string]any{
				"items": checklistItems,
			},
		},
	)
	components = append(components, fileComponents...)
	components = append(components, mediaComponents...)

	return surface.A2UIView{
		Schema:     surface.A2UIViewSchema,
		Version:    surface.A2UIProtocolVersion,
		CatalogID:  surface.A2UICatalogID,
		Purpose:    reviewBriefPurpose,
		Title:      reviewBriefTitle,
		Root:       "root",
		Components: components,
	}
}

func buildReviewSummaryLine(rep daemon.EpisodeReport, totalFiles, refusals int, diffStat string) string {
	var parts []string
	if rep.App != nil && rep.App.Name != "" {
		parts = append(parts, fmt.Sprintf("App %s v%d", rep.App.Name, rep.App.Version))
	}
	if rep.Start != nil {
		if rep.Start.Task != nil && strings.TrimSpace(rep.Start.Task.Title) != "" {
			parts = append(parts, strings.TrimSpace(rep.Start.Task.Title))
		}
		if rep.Start.Agent != "" {
			agent := rep.Start.Agent
			if rep.Start.Model != "" {
				agent += " (" + rep.Start.Model + ")"
			}
			parts = append(parts, agent)
		}
	}
	if len(parts) == 0 {
		parts = append(parts, "Episode "+rep.Episode)
	}
	parts = append(parts, fmt.Sprintf("%d %s, %d %s changed, %d %s",
		rep.TotalCalls, pluralWord(rep.TotalCalls, "call", "calls"),
		totalFiles, pluralWord(totalFiles, "file", "files"),
		refusals, pluralWord(refusals, "refusal", "refusals")))
	if stat := lastNonEmptyLine(diffStat); stat != "" {
		parts = append(parts, stat)
	}
	return strings.Join(parts, " · ")
}

func buildReviewChecklist(rep daemon.EpisodeReport, totalFiles, refusals int) []any {
	items := make([]any, 0, 3)

	// 1. Committed calls recorded.
	switch {
	case rep.TotalCalls > 0 && rep.Uncommitted == 0:
		items = append(items, map[string]any{
			"label": fmt.Sprintf("Committed calls recorded (%d %s)", rep.TotalCalls, pluralWord(rep.TotalCalls, "call", "calls")),
			"state": "done",
		})
	case rep.Uncommitted > 0:
		items = append(items, map[string]any{
			"label": fmt.Sprintf("%d committed calls (%d in flight)", rep.TotalCalls, rep.Uncommitted),
			"state": "working",
		})
	default:
		items = append(items, map[string]any{
			"label": "No committed calls recorded yet",
			"state": "waiting",
		})
	}

	// 2. Plan & handler refusals.
	if refusals == 0 {
		items = append(items, map[string]any{
			"label": "Plan & handler refusals: none",
			"state": "done",
		})
	} else {
		items = append(items, map[string]any{
			"label": fmt.Sprintf("Plan & handler refusals: %d (%d plan, %d handler)",
				refusals, rep.PlanRefusals.Count, rep.HandlerRefusals.Count),
			"state": "blocked",
		})
	}

	// 3. Checks & outputs verified.
	if len(rep.Outputs) > 0 {
		passed, failed := 0, 0
		for _, o := range rep.Outputs {
			switch o.CheckResult {
			case "passed":
				passed++
			case "failed":
				failed++
			}
		}
		switch {
		case failed > 0:
			items = append(items, map[string]any{
				"label": fmt.Sprintf("Outputs verified: %d/%d passed (%d failed)", passed, len(rep.Outputs), failed),
				"state": "blocked",
			})
		case passed == len(rep.Outputs):
			items = append(items, map[string]any{
				"label": fmt.Sprintf("Outputs verified (%d/%d passed)", passed, len(rep.Outputs)),
				"state": "done",
			})
		default:
			items = append(items, map[string]any{
				"label": fmt.Sprintf("Outputs produced (%d %s)", len(rep.Outputs), pluralWord(len(rep.Outputs), "file", "files")),
				"state": "done",
			})
		}
	} else if rep.Finish != nil && len(rep.Finish.Checks) > 0 {
		items = append(items, map[string]any{
			"label": fmt.Sprintf("Checks recorded (%d %s)", len(rep.Finish.Checks), pluralWord(len(rep.Finish.Checks), "check", "checks")),
			"state": "done",
		})
	} else if totalFiles > 0 {
		items = append(items, map[string]any{
			"label": fmt.Sprintf("Outputs attributed (%d %s)", totalFiles, pluralWord(totalFiles, "file", "files")),
			"state": "done",
		})
	} else {
		items = append(items, map[string]any{
			"label": "Checks and outputs pending",
			"state": "waiting",
		})
	}

	return items
}

func collectReviewFiles(rep daemon.EpisodeReport) []reviewFileEntry {
	seen := map[string]bool{}
	var out []reviewFileEntry
	add := func(path, op string) {
		p := filepath.ToSlash(strings.TrimSpace(path))
		if p == "" || seen[p] {
			return
		}
		seen[p] = true
		if op == "" {
			op = "modified"
		}
		out = append(out, reviewFileEntry{Path: p, Op: op})
	}
	for _, w := range rep.Writes.Written {
		op := w.Op
		if op == "" {
			op = "write"
		}
		add(w.Path, op)
	}
	for _, p := range rep.Writes.Produced {
		add(p.Path, "produced")
	}
	for _, o := range rep.Outputs {
		add(o.Path, "output")
	}
	return out
}

type reviewMediaEntry struct {
	Path string
	Kind string // "image" or "video"
}

func collectReviewMedia(rep daemon.EpisodeReport, files []reviewFileEntry) []reviewMediaEntry {
	var out []reviewMediaEntry
	seen := map[string]bool{}
	for _, f := range files {
		if len(out) >= maxReviewBriefMedia {
			break
		}
		kind := reviewMediaKind(f.Path)
		if kind == "" || seen[f.Path] || !isSafeMediaPath(f.Path) {
			continue
		}
		seen[f.Path] = true
		out = append(out, reviewMediaEntry{Path: f.Path, Kind: kind})
	}
	_ = rep
	return out
}

func reviewMediaKind(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png", ".jpg", ".jpeg", ".webp", ".gif":
		return "image"
	case ".mp4", ".webm":
		return "video"
	default:
		return ""
	}
}

func isSafeMediaPath(p string) bool {
	if len(p) == 0 || len(p) > 256 {
		return false
	}
	if strings.HasPrefix(p, "/") || strings.HasPrefix(p, "-") || strings.HasPrefix(p, "//") {
		return false
	}
	if strings.ContainsRune(p, '\\') {
		return false
	}
	for _, r := range p {
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	if strings.Contains(p, ":") {
		return false
	}
	if p == ".." || strings.HasPrefix(p, "../") || strings.HasSuffix(p, "/..") || strings.Contains(p, "/../") {
		return false
	}
	return true
}

func buildEpisodeBlobURL(episode, relPath string) string {
	q := url.Values{}
	q.Set("episode", episode)
	q.Set("path", relPath)
	q.Set("source", "episode-write")
	return "/surface/blob?" + q.Encode()
}

func formatCostBadge(c daemon.OutcomeCost) string {
	var price string
	switch {
	case c.ListPriceUSD == 0:
		price = "$0.00"
	case c.ListPriceUSD < 0.01:
		price = fmt.Sprintf("$%.4f", c.ListPriceUSD)
	default:
		price = fmt.Sprintf("$%.2f", c.ListPriceUSD)
	}
	tokens := formatCompactTokens(c.TokensIn + c.TokensOut)
	return fmt.Sprintf("%s · %s · %d %s", price, tokens, c.ModelCalls, pluralWord(c.ModelCalls, "call", "calls"))
}

func formatCompactTokens(n int64) string {
	switch {
	case n >= 1_000_000:
		return fmt.Sprintf("%.1fM tok", float64(n)/1_000_000)
	case n >= 1_000:
		return fmt.Sprintf("%.1fk tok", float64(n)/1_000)
	default:
		return fmt.Sprintf("%d tok", n)
	}
}

func pluralWord(n int, singular, plural string) string {
	if n == 1 {
		return singular
	}
	return plural
}

func lastNonEmptyLine(s string) string {
	lines := strings.Split(s, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if line := strings.TrimSpace(lines[i]); line != "" {
			return line
		}
	}
	return ""
}

// readWorktreeDiffStat returns `git diff --stat` for worktreeDir when it exists
// and is a git repository, or "" on any error (strictly fail-soft).
func readWorktreeDiffStat(ctx context.Context, worktreeDir string, start *store.EpisodeStart) string {
	if worktreeDir == "" {
		return ""
	}
	info, err := os.Stat(worktreeDir)
	if err != nil || !info.IsDir() {
		return ""
	}
	dctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	args := []string{"-C", worktreeDir, "-c", "core.fsmonitor=false", "diff", "--stat"}
	if start != nil && start.Base.SHA != "" {
		args = append(args, start.Base.SHA)
	} else {
		args = append(args, "HEAD")
	}
	out, err := worktree.Output(dctx, "git", args)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

var (
	sanitizeSchemeRe = regexp.MustCompile(`(?i)\b(?:https?|javascript|vbscript|data)\s*:`)
	sanitizeHTMLRe   = regexp.MustCompile(`(?i)<\s*/?\s*(?:script|iframe|object|embed|style|svg|img|link|meta|form|input|base|applet)\b`)
	sanitizeEventRe  = regexp.MustCompile(`(?i)\bon[a-z]{2,20}\s*=`)
	sanitizeCSSRe    = regexp.MustCompile(`(?i)(?:@import\b|expression\s*\(|url\s*\()`)
)

// sanitizeA2UIText strips control characters and neutralizes patterns refused by
// surface.ValidateA2UIView so arbitrary task titles or filenames never fail view
// validation.
func sanitizeA2UIText(s string) string {
	s = strings.ToValidUTF8(s, "")
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == 0 || (r < 0x20 && r != '\n' && r != '\t') || r == 0x7f {
			continue
		}
		b.WriteRune(r)
	}
	clean := b.String()
	clean = sanitizeSchemeRe.ReplaceAllString(clean, "")
	clean = sanitizeHTMLRe.ReplaceAllString(clean, "")
	clean = sanitizeEventRe.ReplaceAllString(clean, "")
	clean = sanitizeCSSRe.ReplaceAllString(clean, "")
	if len(clean) > 240 {
		clean = strings.ToValidUTF8(clean[:240], "") + "..."
	}
	return strings.TrimSpace(clean)
}
