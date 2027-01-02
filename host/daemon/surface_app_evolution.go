package daemon

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/sunholo-data/ailang-world/host/assistantail"
	"github.com/sunholo-data/ailang-world/host/connector"
	"github.com/sunholo-data/ailang-world/host/surfacefollow"
)

const (
	// SurfaceAppEvolutionSchema is the response schema for GET /surface/app-evolution.json.
	SurfaceAppEvolutionSchema = "world/app-evolution/v1"
	// AppEvolutionNoteSchema is the persisted record schema for one app evolution note.
	AppEvolutionNoteSchema = "world/app-evolution-note/v1"

	maxEvolutionPostBytes = maxEvolutionNoteBytes + maxEvolutionContextBytes + (8 * 1024)
	maxEvolutionRunRefs   = 10
	maxEvolutionNotesList = 50
)

var appEvolutionIDRe = regexp.MustCompile(`^ev-[0-9]+-[a-f0-9]{6}$`)

// AppEvolutionNote is one persisted personalisation or improvement request for an app.
type AppEvolutionNote struct {
	Schema      string   `json:"schema"`
	ID          string   `json:"id"`
	App         string   `json:"app"`
	Status      string   `json:"status"`
	Note        string   `json:"note"`
	CreatedAt   string   `json:"created_at"`
	RunRefs     []string `json:"run_refs,omitempty"`
	ContextJSON string   `json:"context_json,omitempty"`
}

// AppEvolutionCommit is one git commit that evolved this app's source files.
type AppEvolutionCommit struct {
	SHA      string `json:"sha"`
	ShortSHA string `json:"short_sha"`
	Date     string `json:"date"`
	Subject  string `json:"subject"`
}

type surfaceAppEvolutionResponse struct {
	Schema      string               `json:"schema"`
	App         string               `json:"app"`
	SourceFiles []string             `json:"source_files"`
	Notes       []AppEvolutionNote   `json:"notes"`
	Commits     []AppEvolutionCommit `json:"commits"`
}

type surfaceAppEvolutionPostRequest struct {
	App         string   `json:"app"`
	Note        string   `json:"note"`
	Status      string   `json:"status,omitempty"`
	RunRefs     []string `json:"run_refs,omitempty"`
	ContextJSON string   `json:"context_json,omitempty"`
}

type surfaceAppEvolutionPostResponse struct {
	Schema        string           `json:"schema"`
	Record        AppEvolutionNote `json:"record"`
	SourceFiles   []string         `json:"source_files"`
	EpisodePrompt string           `json:"episode_prompt"`
}

func appEvolutionSourceFiles(app string) []string {
	switch app {
	case "files":
		return []string{
			"apps/files/app.json",
			"apps/files/app.ail",
			"design_docs/sketches/filesstudio.ail",
			"host/daemon/surface_app_files.go",
			"host/daemon/surface_app_files_law.go",
			"host/surfacepage/app/files-workbench.js",
			"host/surfacepage/app/files-workbench.css",
		}
	case "docparse":
		return []string{
			"apps/docparse/docparse.connector.json",
			"host/connector/docparse.go",
			"host/daemon/surface_app_runs.go",
			"host/surfacepage/app/docparse-workbench.js",
			"host/surfacepage/app/docparse-workbench.css",
		}
	case "agentq":
		return []string{
			"apps/agentq/app.json",
			"apps/agentq/agentq.connector.json",
			"host/daemon/surface_app_agentq.go",
			"host/surfacepage/app/agentq-workbench.js",
			"host/surfacepage/app/agentq-workbench.css",
		}
	case "assistant":
		return []string{
			"apps/world-assistant/app.json",
			"host/assistantail/policy.ail",
			"host/daemon/surface_app_assistant.go",
			"host/surfacepage/app/assistant-workbench.js",
			"host/surfacepage/app/assistant-workbench.css",
		}
	case "analytics":
		return []string{
			"apps/analytics/app.json",
			"apps/analytics/analytics.connector.json",
			"apps/analytics/app.ail",
			"host/daemon/surface_app_connectors.go",
			"host/surfacepage/app/mcp-workbench.js",
			"host/surfacepage/app/mcp-workbench.css",
		}
	case "bigquery":
		return []string{
			"apps/bigquery/app.json",
			"apps/bigquery/bigquery.connector.json",
			"apps/bigquery/app.ail",
			"host/daemon/surface_app_connectors.go",
			"host/surfacepage/app/mcp-workbench.js",
			"host/surfacepage/app/mcp-workbench.css",
		}
	case "blender":
		return []string{
			"apps/blender/app.json",
			"apps/blender/blender.connector.json",
			"apps/blender/app.ail",
			"host/connector/blender_artifacts.go",
			"host/daemon/surface_app_connectors.go",
			"host/surfacepage/app/mcp-workbench.js",
			"host/surfacepage/app/mcp-workbench.css",
		}
	case "sentry":
		return []string{
			"apps/sentry/app.json",
			"apps/sentry/sentry.connector.json",
			"apps/sentry/app.ail",
			"host/daemon/surface_app_connectors.go",
			"host/surfacepage/app/mcp-workbench.js",
			"host/surfacepage/app/mcp-workbench.css",
		}
	case "browser":
		return []string{
			"apps/browser/app.json",
			"apps/browser/browser.connector.json",
			"apps/browser/app.ail",
			"host/connector/stdio_session.go",
			"host/surfacepage/app/mcp-workbench.js",
			"host/surfacepage/app/mcp-workbench.css",
		}
	case "email":
		return []string{
			"apps/email/app.json",
			"apps/email/email.connector.json",
			"apps/email/app.ail",
			"host/daemon/surface_app_connectors.go",
			"host/surfacepage/app/mcp-workbench.js",
			"host/surfacepage/app/mcp-workbench.css",
		}
	case "gcs":
		return []string{
			"apps/gcs/app.json",
			"apps/gcs/gcs.connector.json",
			"apps/gcs/app.ail",
			"host/daemon/surface_app_connectors.go",
			"host/surfacepage/app/mcp-workbench.js",
			"host/surfacepage/app/mcp-workbench.css",
		}
	case "docs":
		return []string{
			"apps/docs/app.json",
			"apps/docs/docs.connector.json",
			"apps/docs/app.ail",
			"host/daemon/surface_app_connectors.go",
			"host/surfacepage/app/mcp-workbench.js",
			"host/surfacepage/app/mcp-workbench.css",
		}
	case "github":
		return []string{
			"apps/github/app.json",
			"apps/github/github.connector.json",
			"apps/github/app.ail",
			"host/daemon/surface_app_connectors.go",
			"host/surfacepage/app/mcp-workbench.js",
			"host/surfacepage/app/mcp-workbench.css",
		}
	default:
		return []string{"apps/" + app + "/app.json"}
	}
}

func (d *Daemon) appEvolutionRoot() string {
	if strings.TrimSpace(d.cfg.DBPath) == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(filepath.Clean(d.cfg.DBPath)), "app-evolution")
}

func newAppEvolutionID(nowUnix int64) (string, error) {
	var randBuf [3]byte
	if _, err := rand.Read(randBuf[:]); err != nil {
		return "", err
	}
	return fmt.Sprintf("ev-%d-%s", nowUnix, hex.EncodeToString(randBuf[:])), nil
}

func writeAppEvolutionNoteAtomic(appDir string, rec AppEvolutionNote) error {
	if err := os.MkdirAll(appDir, 0o700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	tmp, err := os.CreateTemp(appDir, ".ev-*.json.tmp")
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
	if _, err := tmp.Write(raw); err != nil {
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
	return os.Rename(tmpPath, filepath.Join(appDir, rec.ID+".json"))
}

func listAppEvolutionNotesLocked(root, app string, limit int) ([]AppEvolutionNote, error) {
	appDir := filepath.Join(root, app)
	entries, err := os.ReadDir(appDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []AppEvolutionNote{}, nil
		}
		return nil, err
	}
	var notes []AppEvolutionNote
	for _, ent := range entries {
		if ent.IsDir() || !strings.HasSuffix(ent.Name(), ".json") {
			continue
		}
		id := strings.TrimSuffix(ent.Name(), ".json")
		if !appEvolutionIDRe.MatchString(id) || !EvolutionIdLenOk(id) {
			continue
		}
		full := filepath.Join(appDir, ent.Name())
		info, err := os.Lstat(full)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		raw, err := os.ReadFile(full)
		if err != nil {
			continue
		}
		var rec AppEvolutionNote
		if err := json.Unmarshal(raw, &rec); err != nil || rec.ID == "" {
			continue
		}
		notes = append(notes, rec)
	}
	sort.Slice(notes, func(i, j int) bool {
		if notes[i].CreatedAt != notes[j].CreatedAt {
			return notes[i].CreatedAt > notes[j].CreatedAt
		}
		return notes[i].ID > notes[j].ID
	})
	if len(notes) > limit {
		notes = notes[:limit]
	}
	if notes == nil {
		notes = []AppEvolutionNote{}
	}
	return notes, nil
}

func (d *Daemon) appEvolutionGitCommits(ctx context.Context, files []string, limit int) []AppEvolutionCommit {
	if d.follow == nil || len(d.follow.config.Repos) == 0 || len(files) == 0 {
		return []AppEvolutionCommit{}
	}
	var targetRepo *surfacefollow.Repo
	for i := range d.follow.config.Repos {
		if d.follow.config.Repos[i].ID == "ailang-world" {
			targetRepo = &d.follow.config.Repos[i]
			break
		}
	}
	if targetRepo == nil {
		targetRepo = &d.follow.config.Repos[0]
	}
	if d.follow.fileReads.Add(1) > 4 {
		d.follow.fileReads.Add(-1)
		return []AppEvolutionCommit{}
	}
	defer d.follow.fileReads.Add(-1)

	args := []string{
		"-C", targetRepo.Repo,
		"--no-optional-locks", "--no-pager", "--no-replace-objects",
		"log", "-n", strconv.Itoa(limit),
		"--format=%H\x1f%cI\x1f%s",
		"--",
	}
	args = append(args, files...)

	gitCtx, cancel := context.WithTimeout(ctx, surfacefollow.CallTimeout)
	defer cancel()
	out, err := (surfacefollow.ReadGit{}).Git(gitCtx, args)
	if err != nil || strings.TrimSpace(out) == "" {
		return []AppEvolutionCommit{}
	}

	var commits []AppEvolutionCommit
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		parts := strings.SplitN(line, "\x1f", 3)
		if len(parts) != 3 {
			continue
		}
		sha := strings.TrimSpace(parts[0])
		short := sha
		if len(short) > 8 {
			short = short[:8]
		}
		commits = append(commits, AppEvolutionCommit{
			SHA:      sha,
			ShortSHA: short,
			Date:     strings.TrimSpace(parts[1]),
			Subject:  strings.TrimSpace(parts[2]),
		})
	}
	if commits == nil {
		return []AppEvolutionCommit{}
	}
	return commits
}

func buildAppEvolutionEpisodePrompt(app, note string, files, runRefs []string, contextJSON string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Evolve World App `%s`:\n%s\n", app, strings.TrimSpace(note))
	if len(files) > 0 {
		b.WriteString("\nApp source files:\n")
		for _, f := range files {
			fmt.Fprintf(&b, "- %s\n", f)
		}
	}
	if len(runRefs) > 0 {
		b.WriteString("\nRecent app-run artifacts for evidence:\n")
		for _, r := range runRefs {
			fmt.Fprintf(&b, "- %s\n", r)
		}
	}
	if trimmed := strings.TrimSpace(contextJSON); trimmed != "" {
		if len(trimmed) > 2000 {
			trimmed = trimmed[:2000] + "…"
		}
		fmt.Fprintf(&b, "\nLive app context:\n%s\n", trimmed)
	}
	b.WriteString("\nKeep UI minimal and calm, follow AILANG-First for new pure laws, and run `./scripts/verify_ail.sh` + `go test ./host/surfacepage/... ./host/daemon/...` before finishing.")
	return b.String()
}

// handleSurfaceAppEvolutionGet serves GET /surface/app-evolution.json?app=<slug>&limit=<n>
// behind approvalRoute.
func (d *Daemon) handleSurfaceAppEvolutionGet(w http.ResponseWriter, r *http.Request, _ []string) {
	setSurfaceInputHeaders(w)
	if len(r.Header.Values("Authorization")) != 0 || len(r.Header.Values("Cookie")) != 0 {
		writeApprovalRefusal(w, http.StatusForbidden, "Forbidden", "app-evolution endpoint does not accept cookies or authorization headers")
		return
	}

	q, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", unknownSurfaceKeyMessage)
		return
	}
	for k, vals := range q {
		if (k != "app" && k != "limit") || len(vals) > 1 {
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", unknownSurfaceKeyMessage)
			return
		}
	}

	app := strings.ToLower(strings.TrimSpace(q.Get("app")))
	if app == "" || !appRunNameRe.MatchString(app) {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "valid app parameter is required")
		return
	}
	limit := EvolutionCommitLimit(0)
	if rawLimit := strings.TrimSpace(q.Get("limit")); rawLimit != "" {
		parsed, err := strconv.Atoi(rawLimit)
		if err != nil {
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "limit must be an integer")
			return
		}
		limit = EvolutionCommitLimit(parsed)
	}

	root := d.appEvolutionRoot()
	if root == "" {
		d.approvalInternal(w, r, errors.New("app-evolution store path is not configured"))
		return
	}

	d.appRunsMu.Lock()
	notes, err := listAppEvolutionNotesLocked(root, app, maxEvolutionNotesList)
	d.appRunsMu.Unlock()
	if err != nil {
		d.approvalInternal(w, r, err)
		return
	}

	files := appEvolutionSourceFiles(app)
	commits := d.appEvolutionGitCommits(r.Context(), files, limit)

	writeApprovalJSON(w, http.StatusOK, surfaceAppEvolutionResponse{
		Schema:      SurfaceAppEvolutionSchema,
		App:         app,
		SourceFiles: files,
		Notes:       notes,
		Commits:     commits,
	})
}

// handleSurfaceAppEvolutionPost serves POST /surface/app-evolution behind approvalRoute.
func (d *Daemon) handleSurfaceAppEvolutionPost(w http.ResponseWriter, r *http.Request, origins []string) {
	if !validateSurfaceFilesPostHeaders(w, r, origins) {
		return
	}
	media := r.Header.Values("Content-Type")
	if len(media) != 1 {
		writeApprovalRefusal(w, http.StatusUnsupportedMediaType, "UnsupportedMediaType", "use application/json")
		return
	}
	mediaType, _, err := mime.ParseMediaType(media[0])
	if err != nil || mediaType != "application/json" {
		writeApprovalRefusal(w, http.StatusUnsupportedMediaType, "UnsupportedMediaType", "use application/json")
		return
	}

	root := d.appEvolutionRoot()
	if root == "" {
		d.approvalInternal(w, r, errors.New("app-evolution store path is not configured"))
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxEvolutionPostBytes)
	var req surfaceAppEvolutionPostRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "invalid JSON request body")
		return
	}

	app := strings.ToLower(strings.TrimSpace(req.App))
	if app == "" || !appRunNameRe.MatchString(app) {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "valid app name is required")
		return
	}
	note := strings.TrimSpace(req.Note)
	if !EvolutionNoteSizeOk(len(note)) || !utf8.ValidString(note) {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "note must be 1..4000 UTF-8 bytes")
		return
	}
	if !EvolutionContextSizeOk(len(req.ContextJSON)) || !utf8.ValidString(req.ContextJSON) {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "context_json must be valid UTF-8 up to 16 KiB")
		return
	}
	status := strings.ToLower(strings.TrimSpace(req.Status))
	if status == "" {
		status = "noted"
	}
	if !EvolutionStatusOk(status) {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", `status must be "noted", "launched", "landed", or "dismissed"`)
		return
	}

	var safeRefs []string
	if len(req.RunRefs) > maxEvolutionRunRefs {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "too many run_refs")
		return
	}
	for _, rawRef := range req.RunRefs {
		ref := strings.TrimSpace(rawRef)
		if ref == "" {
			continue
		}
		if _, _, _, ok := parseAppRunRef(ref); !ok {
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "invalid app-run reference in run_refs")
			return
		}
		safeRefs = append(safeRefs, ref)
	}

	nowUnix := d.approveNow()
	id, err := newAppEvolutionID(nowUnix)
	if err != nil {
		d.approvalInternal(w, r, err)
		return
	}
	rec := AppEvolutionNote{
		Schema:      AppEvolutionNoteSchema,
		ID:          id,
		App:         app,
		Status:      status,
		Note:        note,
		CreatedAt:   time.Unix(nowUnix, 0).UTC().Format(time.RFC3339),
		RunRefs:     safeRefs,
		ContextJSON: strings.TrimSpace(req.ContextJSON),
	}

	d.appRunsMu.Lock()
	writeErr := writeAppEvolutionNoteAtomic(filepath.Join(root, app), rec)
	d.appRunsMu.Unlock()
	if writeErr != nil {
		d.approvalInternal(w, r, writeErr)
		return
	}

	files := appEvolutionSourceFiles(app)
	prompt := buildAppEvolutionEpisodePrompt(app, note, files, safeRefs, rec.ContextJSON)

	writeApprovalJSON(w, http.StatusOK, surfaceAppEvolutionPostResponse{
		Schema:        AppEvolutionNoteSchema,
		Record:        rec,
		SourceFiles:   files,
		EpisodePrompt: prompt,
	})
}

func appEvolutionDisplayName(slug string) string {
	switch slug {
	case "files":
		return "Document Studio"
	case "docparse":
		return "Docparse"
	case "agentq":
		return "Agent Session Search"
	case "assistant":
		return "World Assistant"
	case "analytics":
		return "Google Analytics (GA4)"
	case "bigquery":
		return "BigQuery"
	case "blender":
		return "Blender Studio"
	case "sentry":
		return "Sentry"
	case "browser":
		return "Confined Browser"
	case "email":
		return "Email Archive"
	case "gcs":
		return "Cloud Storage"
	case "docs":
		return "Gemini & Dev Docs"
	case "github":
		return "GitHub Triage"
	default:
		return slug
	}
}

// formatActiveAppPromptContext builds read-only active-app context (source files,
// recent git commits, and attached run refs) so the AI always knows what app the
// operator is viewing — with zero keyword filtering.
func (d *Daemon) formatActiveAppPromptContext(ctx context.Context, viewCtx *assistantViewContext) string {
	if viewCtx == nil {
		return ""
	}
	app := strings.ToLower(strings.TrimSpace(viewCtx.ActiveApp))
	if app == "" || !appRunNameRe.MatchString(app) {
		return ""
	}
	files := appEvolutionSourceFiles(app)
	commits := d.appEvolutionGitCommits(ctx, files, 6)
	var b strings.Builder
	fmt.Fprintf(&b, "- Active app: %s (`%s`)\n", appEvolutionDisplayName(app), app)
	fmt.Fprintf(&b, "- Curated source files: %s\n", strings.Join(files, ", "))
	if len(viewCtx.AppRunRefs) > 0 {
		fmt.Fprintf(&b, "- Attached app-run refs: %s\n", strings.Join(viewCtx.AppRunRefs, ", "))
	}
	if cfg, found, loadErr := d.loadInstalledSurfaceConnector(app); found {
		if loadErr != nil {
			fmt.Fprintf(&b, "- Connector `%s`: installed (config error: %s)\n", app, sanitizeConnectorLoadError(loadErr, ""))
		} else if cfg != nil {
			rep, rerr := connector.EvaluateReadiness(cfg, connector.ReadinessOptions{ConnectorsDir: d.cfg.ConnectorsDir})
			if rerr != nil {
				fmt.Fprintf(&b, "- Connector `%s`: installed, transport=%s, readiness check error: %s\n", app, cfg.Transport, sanitizeConnectorLoadError(rerr, ""))
			} else {
				verifyNote := "not yet verified live"
				if rep.VerifiedLive {
					verifyNote = "verified live at " + rep.VerifiedAt
				}
				fmt.Fprintf(&b, "- Connector `%s`: installed, transport=%s, ready=%v, status=%s, secret_source=%s, secret_status=%s (%s)\n",
					app, cfg.Transport, rep.Ready, rep.Status, rep.SecretSource, rep.SecretStatus, verifyNote)
				if len(rep.SecretSources) > 0 {
					parts := make([]string, 0, len(rep.SecretSources))
					for _, src := range rep.SecretSources {
						if src.Ref != "" {
							parts = append(parts, fmt.Sprintf("%s=%s (%s)", src.EnvName, src.SourceKind, src.Ref))
						} else {
							parts = append(parts, fmt.Sprintf("%s=%s", src.EnvName, src.SourceKind))
						}
					}
					fmt.Fprintf(&b, "- Connector secret sources: %s\n", strings.Join(parts, ", "))
				}
				if len(rep.Issues) > 0 {
					b.WriteString("- Connector setup issues to fix:\n")
					for _, iss := range rep.Issues {
						fmt.Fprintf(&b, "  - `%s` (%s): %s\n", iss.Field, iss.Kind, iss.Message)
					}
					fmt.Fprintf(&b, "- Suggested setup (1Password op:// first when installed, mode-0600 file fallback): `ailang-worldd connector setup %s`\n", app)
				}
				if rep.LastError != "" {
					fmt.Fprintf(&b, "- Connector last error (%s): %s\n", rep.LastErrorAt, rep.LastError)
				}
			}
			if len(cfg.Env) > 0 {
				envKeys := make([]string, 0, len(cfg.Env))
				for k := range cfg.Env {
					envKeys = append(envKeys, k)
				}
				sort.Strings(envKeys)
				pairs := make([]string, 0, len(envKeys))
				for _, k := range envKeys {
					pairs = append(pairs, fmt.Sprintf("%s=%s", k, cfg.Env[k]))
				}
				fmt.Fprintf(&b, "- Connector non-secret env: %s\n", strings.Join(pairs, ", "))
			}
		}
	} else if builtinSetupHintFor(app) != "" {
		fmt.Fprintf(&b, "- Connector `%s`: not installed yet. Run `ailang-worldd connector setup %s` (uses 1Password op:// first when installed, with mode-0600 file fallback).\n", app, app)
	}
	if runsRoot := d.appRunsRoot(); runsRoot != "" {
		d.appRunsMu.Lock()
		recentRuns, runsErr := listAppRunsLocked(runsRoot, app, 2)
		d.appRunsMu.Unlock()
		if runsErr == nil && len(recentRuns) > 0 {
			b.WriteString("- Recent runs for active app:\n")
			for _, r := range recentRuns {
				snippet := strings.TrimSpace(r.Error)
				if snippet == "" {
					snippet = strings.TrimSpace(r.PreviewJSON)
				}
				snippet = strings.Join(strings.Fields(snippet), " ")
				if len(snippet) > 360 {
					snippet = snippet[:360] + "…"
				}
				fmt.Fprintf(&b, "  - `%s` (%s, status=%s): %s\n", r.ID, r.Action, r.Status, snippet)
			}
		}
	}
	if len(commits) > 0 {
		b.WriteString("- Recent commits:\n")
		for _, c := range commits {
			fmt.Fprintf(&b, "  - `%s` %s\n", c.ShortSHA, c.Subject)
		}
	}
	return b.String()
}

// buildAssistantPolicyEnvelope prepares the JSON envelope evaluated by live
// AILANG module host/assistantail/policy.ail (including commits & notes so
// AILANG builds the Evolution A2UI card directly).
func (d *Daemon) buildAssistantPolicyEnvelope(
	ctx context.Context,
	proposals []json.RawMessage,
	a2uiCards []json.RawMessage,
	snap AssistantSnapshot,
	viewCtx *assistantViewContext,
	userPrompt string,
) assistantail.Envelope {
	presets := make([]assistantail.PresetSummary, 0, len(snap.Presets))
	for _, p := range snap.Presets {
		presets = append(presets, assistantail.PresetSummary{
			Name:            p.Name,
			AllowanceActive: p.AllowanceActive,
		})
	}
	schedules := make([]assistantail.ScheduleSummary, 0, len(snap.Schedules))
	for _, s := range snap.Schedules {
		schedules = append(schedules, assistantail.ScheduleSummary{
			ID:     s.ID,
			Paused: s.Paused,
		})
	}
	episodes := make([]assistantail.RelatedEpisodeCandidate, 0, len(snap.Daemon.Episodes))
	for _, ep := range snap.Daemon.Episodes {
		episodes = append(episodes, assistantail.RelatedEpisodeCandidate{
			ID:        ep.ID,
			Preset:    ep.Preset,
			App:       ep.App,
			Status:    ep.Status,
			TaskTitle: ep.TaskTitle,
		})
	}
	env := assistantail.Envelope{
		Proposals:  proposals,
		A2UICards:  a2uiCards,
		Presets:    presets,
		Schedules:  schedules,
		Episodes:   episodes,
		UserPrompt: strings.TrimSpace(userPrompt),
	}
	if viewCtx != nil {
		app := strings.ToLower(strings.TrimSpace(viewCtx.ActiveApp))
		if app != "" && appRunNameRe.MatchString(app) {
			files := appEvolutionSourceFiles(app)
			env.ActiveApp = app
			env.AppTitle = appEvolutionDisplayName(app)
			env.SourceFiles = files
			for _, rawRef := range viewCtx.AppRunRefs {
				ref := strings.TrimSpace(rawRef)
				if _, _, _, ok := parseAppRunRef(ref); ok {
					env.AppRunRefs = append(env.AppRunRefs, ref)
				}
			}
			for _, c := range d.appEvolutionGitCommits(ctx, files, 8) {
				env.Commits = append(env.Commits, assistantail.CommitSummary{
					ShortSHA: c.ShortSHA,
					Subject:  c.Subject,
				})
			}
			if root := d.appEvolutionRoot(); root != "" {
				d.appRunsMu.Lock()
				notes, _ := listAppEvolutionNotesLocked(root, app, 8)
				d.appRunsMu.Unlock()
				for _, n := range notes {
					env.Notes = append(env.Notes, assistantail.NoteSummary{
						Status: n.Status,
						Note:   n.Note,
					})
				}
			}
		}
	}
	return env
}

// persistAssistantEvolutionNote is the thin filesystem boundary called when
// live AILANG policy (assistantail/policy.ail) sets record_evolution=true.
func (d *Daemon) persistAssistantEvolutionNote(app, prompt string, viewCtx *assistantViewContext) {
	cleanApp := strings.ToLower(strings.TrimSpace(app))
	if cleanApp == "" || !appRunNameRe.MatchString(cleanApp) {
		return
	}
	root := d.appEvolutionRoot()
	if root == "" || !EvolutionNoteSizeOk(len(strings.TrimSpace(prompt))) {
		return
	}
	var safeRefs []string
	var ctxJSON string
	if viewCtx != nil {
		for _, rawRef := range viewCtx.AppRunRefs {
			ref := strings.TrimSpace(rawRef)
			if _, _, _, ok := parseAppRunRef(ref); ok {
				safeRefs = append(safeRefs, ref)
			}
		}
		if len(viewCtx.AppState) > 0 {
			if raw, err := json.MarshalIndent(viewCtx.AppState, "", "  "); err == nil && EvolutionContextSizeOk(len(raw)) {
				ctxJSON = string(raw)
			}
		}
	}
	d.appRunsMu.Lock()
	defer d.appRunsMu.Unlock()
	if id, err := newAppEvolutionID(d.approveNow()); err == nil {
		rec := AppEvolutionNote{
			Schema:      AppEvolutionNoteSchema,
			ID:          id,
			App:         cleanApp,
			Status:      "noted",
			Note:        strings.TrimSpace(prompt),
			CreatedAt:   time.Unix(d.approveNow(), 0).UTC().Format(time.RFC3339),
			RunRefs:     safeRefs,
			ContextJSON: ctxJSON,
		}
		_ = writeAppEvolutionNoteAtomic(filepath.Join(root, cleanApp), rec)
	}
}

// enrichAssistantAppEvolution is the deterministic No-LLM ("instant" engine)
// fallback when no AI engine runs. For all AI engines, the LLM proposes
// structured ```world-action``` blocks validated live by host/assistantail/policy.ail.
func (d *Daemon) enrichAssistantAppEvolution(
	ctx context.Context,
	prompt string,
	viewCtx *assistantViewContext,
	snap AssistantSnapshot,
	replyMD *string,
	actions *[]AssistantAction,
	cards *[]AssistantA2UICard,
) {
	if viewCtx == nil {
		return
	}
	app := strings.ToLower(strings.TrimSpace(viewCtx.ActiveApp))
	if app == "" || !appRunNameRe.MatchString(app) {
		return
	}
	lower := strings.ToLower(strings.TrimSpace(prompt))

	wantsHistory := promptMatchesAny(lower,
		"history", "evolution", "commits", "changelog", "revisions", "what changed", "how has this app",
	)
	wantsEvolve := promptMatchesAny(lower,
		"evolve", "personalise", "personalize", "improve", "fix", "change", "tweak", "add ", "remove ",
		"simplify", "lighten", "polish", "tighten", "redesign", "clean up", "cleaner", "compact",
		"icon", "icons", "ui", "toolbar", "header", "sidebar", "drawer", "padding", "spacing",
		"style", "clutter", "too busy", "instead", "rename", "hide ", "show ", "move ", "update ",
		"make this app", "make it ", "keeps ", "broken", "bug", "export", "layout", "theme", "button",
	)
	if !wantsHistory && !wantsEvolve {
		return
	}

	files := appEvolutionSourceFiles(app)
	commits := d.appEvolutionGitCommits(ctx, files, 8)
	var notes []AppEvolutionNote
	root := d.appEvolutionRoot()
	if root != "" {
		d.appRunsMu.Lock()
		notes, _ = listAppEvolutionNotesLocked(root, app, 12)
		d.appRunsMu.Unlock()
	}

	var safeRefs []string
	for _, rawRef := range viewCtx.AppRunRefs {
		ref := strings.TrimSpace(rawRef)
		if _, _, _, ok := parseAppRunRef(ref); ok {
			safeRefs = append(safeRefs, ref)
		}
	}
	var ctxJSON string
	if len(viewCtx.AppState) > 0 {
		if raw, err := json.MarshalIndent(viewCtx.AppState, "", "  "); err == nil && EvolutionContextSizeOk(len(raw)) {
			ctxJSON = string(raw)
		}
	}

	appTitle := appEvolutionDisplayName(app)
	var recordedID string
	if wantsEvolve && root != "" && EvolutionNoteSizeOk(len(strings.TrimSpace(prompt))) {
		if id, err := newAppEvolutionID(d.approveNow()); err == nil {
			rec := AppEvolutionNote{
				Schema:      AppEvolutionNoteSchema,
				ID:          id,
				App:         app,
				Status:      "noted",
				Note:        strings.TrimSpace(prompt),
				CreatedAt:   time.Unix(d.approveNow(), 0).UTC().Format(time.RFC3339),
				RunRefs:     safeRefs,
				ContextJSON: ctxJSON,
			}
			d.appRunsMu.Lock()
			if writeAppEvolutionNoteAtomic(filepath.Join(root, app), rec) == nil {
				recordedID = id
				notes = append([]AppEvolutionNote{rec}, notes...)
			}
			d.appRunsMu.Unlock()
		}
	}

	var extraMD strings.Builder
	if wantsEvolve {
		targetPreset, hasAllowance := pickWorldAppPreset(snap.Presets)
		desc := fmt.Sprintf("Runs a confined %s episode targeting %s (%d source files + live state)", targetPreset, appTitle, len(files))
		if hasAllowance {
			desc += " · Active standing allowance"
		} else {
			desc += " · Standing allowance or Passkey review required"
		}
		episodePrompt := buildAppEvolutionEpisodePrompt(app, prompt, files, safeRefs, ctxJSON)
		evolveAction := AssistantAction{
			Kind:        "episode_launch",
			Label:       fmt.Sprintf("Evolve %s (%s)", appTitle, targetPreset),
			Description: desc,
			HowTo:       fmt.Sprintf("Click Launch to run a confined episode evolving %s with full git provenance", appTitle),
			Preset:      targetPreset,
			Task:        episodePrompt,
		}
		*actions = append([]AssistantAction{evolveAction}, *actions...)

		fmt.Fprintf(&extraMD, "\n\n#### Evolving %s\n", appTitle)
		if recordedID != "" {
			fmt.Fprintf(&extraMD, "Logged your personalisation request (`%s`) in **%s**'s evolution history and prepared a confined improvement episode targeting:\n", recordedID, appTitle)
		} else {
			fmt.Fprintf(&extraMD, "Prepared a confined improvement episode for **%s** targeting:\n", appTitle)
		}
		for _, f := range files {
			fmt.Fprintf(&extraMD, "- `%s`\n", f)
		}
		if len(safeRefs) > 0 {
			fmt.Fprintf(&extraMD, "- Attached `app-run:` evidence: `%s`\n", strings.Join(safeRefs, "`, `"))
		}
	}

	if wantsHistory || len(commits) > 0 || len(notes) > 0 {
		var rows [][]string
		for i, c := range commits {
			if i >= 6 {
				break
			}
			rows = append(rows, []string{c.ShortSHA, "commit", c.Subject})
		}
		for i, n := range notes {
			if i >= 4 {
				break
			}
			rows = append(rows, []string{n.Status, "note", assistantTruncateRunes(n.Note, 84)})
		}
		card := AssistantA2UICard{
			Title:    appTitle + " Evolution",
			Subtitle: fmt.Sprintf("%d source files · %d commits · %d notes", len(files), len(commits), len(notes)),
			Badge:    app,
			KPIs: []AssistantA2UIKPI{
				{Label: "Commits", Value: strconv.Itoa(len(commits)), Tone: "ok"},
				{Label: "Notes", Value: strconv.Itoa(len(notes)), Tone: "neutral"},
				{Label: "Source files", Value: strconv.Itoa(len(files)), Tone: "neutral"},
			},
		}
		if len(rows) > 0 {
			card.Table = &AssistantA2UITable{
				Columns: []string{"Ref", "Kind", "Summary"},
				Rows:    rows,
			}
		}
		*cards = append([]AssistantA2UICard{card}, *cards...)
		if wantsHistory {
			fmt.Fprintf(&extraMD, "\n\n#### %s Evolution History\n- **%d** git commits touching `%s` source files, **%d** recorded personalisation notes.\n", appTitle, len(commits), app, len(notes))
		}
	}

	if extraMD.Len() > 0 {
		*replyMD = strings.TrimSpace(*replyMD) + extraMD.String()
	}
}
