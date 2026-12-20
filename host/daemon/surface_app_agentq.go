package daemon

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/sunholo-data/ailang-world/host/toolprobe"
)

const (
	maxAgentQRequestBytes = 64 * 1024 // 64 KiB
	agentQRunTimeout      = 30 * time.Second
	agentQDefaultLimit    = 50
	agentQMaxLimit        = 500
	agentQMaxTextLen      = 200
	agentQMaxRepoLen      = 128
)

var (
	agentQDateRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

	agentQAllowedQueries = map[string]struct{}{
		"weekly":   {},
		"projects": {},
		"models":   {},
		"sessions": {},
		"grep":     {},
	}

	agentQAllowedClasses = map[string]struct{}{
		"":            {},
		"interactive": {},
		"automated":   {},
		"eval":        {},
	}

	agentQColumnPriority = []string{
		"week",
		"repo",
		"started",
		"ts",
		"month",
		"host",
		"tool",
		"model",
		"class",
		"launch",
		"type",
		"interactive",
		"automated",
		"eval",
		"total",
		"calls",
		"output",
		"input",
		"cache_read",
		"sessions",
		"first",
		"last",
		"session_id",
		"session",
		"context",
	}
)

type surfaceAgentQRunRequest struct {
	Query string `json:"query"`
	Since string `json:"since,omitempty"`
	Repo  string `json:"repo,omitempty"`
	Class string `json:"class,omitempty"`
	Text  string `json:"text,omitempty"`
	Limit *int   `json:"limit,omitempty"`
}

type validatedAgentQQuery struct {
	Query string
	Since string
	Repo  string
	Class string
	Text  string
	Limit int
}

func agentqFallbackDirs() []string {
	dirs := []string{"/opt/homebrew/bin", "/usr/local/bin"}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		dirs = append([]string{
			filepath.Join(home, ".local", "bin"),
		}, dirs...)
		dirs = append(dirs, filepath.Join(home, "go", "bin"))
	}
	return dirs
}

func resolveAgentQBinary(explicitBin, pathEnv string, fallbackDirs []string) (string, error) {
	if trimmed := strings.TrimSpace(explicitBin); trimmed != "" {
		if info, err := os.Stat(trimmed); err == nil && !info.IsDir() && info.Mode()&0o111 != 0 {
			return trimmed, nil
		}
		return "", fmt.Errorf("configured agentq binary %q is not executable", trimmed)
	}
	candidates := make([]string, 0, len(fallbackDirs)+6)
	for _, dir := range filepath.SplitList(pathEnv) {
		if dir != "" {
			candidates = append(candidates, dir)
		}
	}
	candidates = append(candidates, fallbackDirs...)
	for _, dir := range candidates {
		full := filepath.Join(dir, "agentq")
		if info, err := os.Stat(full); err == nil && !info.IsDir() && info.Mode()&0o111 != 0 {
			return full, nil
		}
	}
	return "", errors.New("agentq binary not found on PATH or standard install directories")
}

func (d *Daemon) runAgentQ(ctx context.Context, workdir string, args []string) ([]byte, error) {
	if d.agentqRunner != nil {
		return d.agentqRunner(ctx, workdir, args)
	}
	fallback := agentqFallbackDirs()
	bin, err := resolveAgentQBinary(d.agentqBin, os.Getenv("PATH"), fallback)
	if err != nil {
		return nil, err
	}
	env := enrichedGHEnv(os.Environ(), fallback)
	stdout, stderr, err := toolprobe.OutputEnvBounded(ctx, bin, workdir, env, 8<<20, 64<<10, args...)
	if err != nil {
		detail := strings.TrimSpace(string(stderr))
		if detail == "" {
			detail = strings.TrimSpace(string(stdout))
		}
		if detail != "" {
			return stdout, fmt.Errorf("%s: %s", err.Error(), detail)
		}
	}
	return stdout, err
}

func hasControlRune(s string) bool {
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			return true
		}
	}
	return false
}

func validateAgentQRequest(req surfaceAgentQRunRequest) (validatedAgentQQuery, error) {
	query := strings.ToLower(strings.TrimSpace(req.Query))
	if _, ok := agentQAllowedQueries[query]; !ok {
		return validatedAgentQQuery{}, errors.New(`query must be one of "weekly", "projects", "models", "sessions", or "grep"`)
	}

	since := strings.TrimSpace(req.Since)
	if since != "" {
		if !agentQDateRe.MatchString(since) {
			return validatedAgentQQuery{}, errors.New("since must match YYYY-MM-DD")
		}
		if _, err := time.Parse("2006-01-02", since); err != nil {
			return validatedAgentQQuery{}, errors.New("since must be a valid calendar date (YYYY-MM-DD)")
		}
	}

	classVal := strings.ToLower(strings.TrimSpace(req.Class))
	if _, ok := agentQAllowedClasses[classVal]; !ok {
		return validatedAgentQQuery{}, errors.New(`class must be one of "", "interactive", "automated", or "eval"`)
	}

	repo := strings.TrimSpace(req.Repo)
	if repo != "" {
		if len(repo) > agentQMaxRepoLen {
			return validatedAgentQQuery{}, fmt.Errorf("repo exceeds %d characters", agentQMaxRepoLen)
		}
		if strings.HasPrefix(repo, "-") || hasControlRune(repo) {
			return validatedAgentQQuery{}, errors.New("repo must not start with '-' or contain control characters")
		}
	}

	text := strings.TrimSpace(req.Text)
	if text != "" {
		if len(text) > agentQMaxTextLen {
			return validatedAgentQQuery{}, fmt.Errorf("text exceeds %d characters", agentQMaxTextLen)
		}
		if strings.HasPrefix(text, "-") || hasControlRune(text) {
			return validatedAgentQQuery{}, errors.New("text must not start with '-' or contain control characters")
		}
	}

	if query == "sessions" && repo == "" {
		return validatedAgentQQuery{}, errors.New("repo is required for sessions query")
	}
	if query == "grep" && text == "" {
		return validatedAgentQQuery{}, errors.New("text is required for grep query")
	}

	limit := agentQDefaultLimit
	if req.Limit != nil {
		if *req.Limit < 1 || *req.Limit > agentQMaxLimit {
			return validatedAgentQQuery{}, fmt.Errorf("limit must be between 1 and %d", agentQMaxLimit)
		}
		limit = *req.Limit
	}

	return validatedAgentQQuery{
		Query: query,
		Since: since,
		Repo:  repo,
		Class: classVal,
		Text:  text,
		Limit: limit,
	}, nil
}

func buildAgentQArgs(q validatedAgentQQuery) []string {
	args := []string{q.Query, "--local", "--json"}
	if q.Since != "" {
		args = append(args, "--since", q.Since)
	}
	switch q.Query {
	case "weekly":
		// weekly only accepts optional --since
	case "projects":
		if q.Class != "" {
			args = append(args, "--class", q.Class)
		}
		args = append(args, "--limit", strconv.Itoa(q.Limit))
	case "models":
		args = append(args, "--limit", strconv.Itoa(q.Limit))
	case "sessions":
		args = append(args, "--repo", q.Repo, "--limit", strconv.Itoa(q.Limit))
	case "grep":
		args = append(args, "--text", q.Text)
		if q.Repo != "" {
			args = append(args, "--repo", q.Repo)
		}
		args = append(args, "--limit", strconv.Itoa(q.Limit))
	}
	return args
}

func describeAgentQInput(q validatedAgentQQuery) string {
	parts := []string{q.Query}
	if q.Query == "grep" && q.Text != "" {
		snippet := q.Text
		if len(snippet) > 40 {
			snippet = snippet[:40] + "…"
		}
		parts = append(parts, fmt.Sprintf("%q", snippet))
	}
	if q.Repo != "" && (q.Query == "sessions" || q.Query == "grep") {
		parts = append(parts, "repo="+q.Repo)
	}
	if q.Class != "" && q.Query == "projects" {
		parts = append(parts, "class="+q.Class)
	}
	if q.Since != "" {
		parts = append(parts, "since="+q.Since)
	}
	if q.Query != "weekly" {
		parts = append(parts, fmt.Sprintf("limit=%d", q.Limit))
	}
	return strings.Join(parts, " · ")
}

func parseAgentQRows(raw []byte) ([]map[string]any, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return []map[string]any{}, nil
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.UseNumber()
	var rows []map[string]any
	if err := dec.Decode(&rows); err != nil {
		return nil, fmt.Errorf("parse agentq JSON output: %w", err)
	}
	if rows == nil {
		rows = []map[string]any{}
	}
	return rows, nil
}

func orderAgentQColumns(rows []map[string]any) []string {
	seen := make(map[string]struct{})
	for _, row := range rows {
		for k := range row {
			seen[k] = struct{}{}
		}
	}
	if len(seen) == 0 {
		return nil
	}
	cols := make([]string, 0, len(seen))
	for _, key := range agentQColumnPriority {
		if _, ok := seen[key]; ok {
			cols = append(cols, key)
			delete(seen, key)
		}
	}
	if len(seen) > 0 {
		rest := make([]string, 0, len(seen))
		for k := range seen {
			rest = append(rest, k)
		}
		sort.Strings(rest)
		cols = append(cols, rest...)
	}
	return cols
}

func formatAgentQCell(v any) string {
	if v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return t
	case json.Number:
		return t.String()
	case bool:
		return strconv.FormatBool(t)
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	default:
		b, err := json.Marshal(t)
		if err != nil {
			return fmt.Sprint(t)
		}
		return string(b)
	}
}

func renderAgentQCSV(cols []string, rows []map[string]any) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if len(cols) > 0 {
		if err := w.Write(cols); err != nil {
			return nil, err
		}
		record := make([]string, len(cols))
		for _, row := range rows {
			for i, col := range cols {
				record[i] = formatAgentQCell(row[col])
			}
			if err := w.Write(record); err != nil {
				return nil, err
			}
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func escapeMarkdownCell(s string) string {
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "|", `\|`)
	return s
}

func renderAgentQMarkdown(cols []string, rows []map[string]any) []byte {
	if len(cols) == 0 || len(rows) == 0 {
		return []byte("_No matching rows._\n")
	}
	var buf bytes.Buffer
	buf.WriteString("| ")
	for i, c := range cols {
		if i > 0 {
			buf.WriteString(" | ")
		}
		buf.WriteString(escapeMarkdownCell(c))
	}
	buf.WriteString(" |\n| ")
	for i := range cols {
		if i > 0 {
			buf.WriteString(" | ")
		}
		buf.WriteString("---")
	}
	buf.WriteString(" |\n")
	for _, row := range rows {
		buf.WriteString("| ")
		for i, c := range cols {
			if i > 0 {
				buf.WriteString(" | ")
			}
			buf.WriteString(escapeMarkdownCell(formatAgentQCell(row[c])))
		}
		buf.WriteString(" |\n")
	}
	return buf.Bytes()
}

func writeAgentQArtifact(outputsDir, runID, name string, data []byte) (AppRunArtifact, error) {
	dst := filepath.Join(outputsDir, name)
	if err := os.WriteFile(dst, data, 0o600); err != nil {
		return AppRunArtifact{}, err
	}
	sum := sha256.Sum256(data)
	return AppRunArtifact{
		Name:        name,
		Bytes:       int64(len(data)),
		SHA256:      hex.EncodeToString(sum[:]),
		MimeType:    detectArtifactMimeType(name),
		DownloadURL: appRunBlobURL("agentq", runID, name, true),
	}, nil
}

// handleSurfaceAgentQRun serves POST /surface/apps/agentq/run behind approvalRoute.
func (d *Daemon) handleSurfaceAgentQRun(w http.ResponseWriter, r *http.Request, origins []string) {
	setSurfaceInputHeaders(w)
	if r.URL.RawQuery != "" {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", unknownSurfaceKeyMessage)
		return
	}
	origin, fetch, media := r.Header.Values("Origin"), r.Header.Values("Sec-Fetch-Site"), r.Header.Values("Content-Type")
	switch {
	case len(r.Header.Values("Authorization")) != 0 || len(r.Header.Values("Cookie")) != 0:
		writeApprovalRefusal(w, http.StatusForbidden, "Forbidden", "agentq run does not accept cookies or authorization headers")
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
	extendSurfaceAppWriteDeadline(w)

	runsRoot := d.appRunsRoot()
	if runsRoot == "" {
		d.approvalInternal(w, r, errors.New("app-runs store path is not configured"))
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxAgentQRequestBytes)
	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeApprovalRefusal(w, http.StatusRequestEntityTooLarge, "TooLarge", "request body exceeds 64 KiB limit")
			return
		}
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "failed to read request body")
		return
	}

	dec := json.NewDecoder(bytes.NewReader(bodyBytes))
	dec.DisallowUnknownFields()
	var req surfaceAgentQRunRequest
	if err := dec.Decode(&req); err != nil {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "invalid JSON request: "+err.Error())
		return
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "unexpected trailing JSON data")
		return
	}

	validated, err := validateAgentQRequest(req)
	if err != nil {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", err.Error())
		return
	}

	var randBuf [3]byte
	if _, err := rand.Read(randBuf[:]); err != nil {
		d.approvalInternal(w, r, err)
		return
	}
	nowUnix := d.approveNow()
	started := time.Now()
	runID := fmt.Sprintf("run-%d-%s", nowUnix, hex.EncodeToString(randBuf[:]))
	createdAt := time.Unix(nowUnix, 0).UTC().Format(time.RFC3339)

	cliArgs := buildAgentQArgs(validated)
	runCtx, cancel := context.WithTimeout(r.Context(), agentQRunTimeout)
	defer cancel()
	stdoutBytes, runErr := d.runAgentQ(runCtx, "", cliArgs)
	durationMS := time.Since(started).Milliseconds()

	runDir := filepath.Join(runsRoot, "agentq", runID)
	outputsDir := filepath.Join(runDir, "outputs")
	if err := os.MkdirAll(outputsDir, 0o700); err != nil {
		d.approvalInternal(w, r, err)
		return
	}

	reqSum := sha256.Sum256(bodyBytes)
	rec := AppRunRecord{
		Schema:     AppRunSchema,
		ID:         runID,
		App:        "agentq",
		Action:     validated.Query,
		Status:     "ok",
		CreatedAt:  createdAt,
		DurationMS: durationMS,
		Inputs: []AppRunArtifact{{
			Name:     describeAgentQInput(validated),
			Bytes:    int64(len(bodyBytes)),
			SHA256:   hex.EncodeToString(reqSum[:]),
			MimeType: "application/json; charset=utf-8",
		}},
		Outputs: []AppRunArtifact{},
	}

	if runErr != nil {
		msg := strings.TrimSpace(runErr.Error())
		if len(msg) > maxAppRunErrorBytes {
			msg = msg[:maxAppRunErrorBytes] + "…"
		}
		rec.Status = "error"
		rec.Error = msg
	} else {
		rows, parseErr := parseAgentQRows(stdoutBytes)
		if parseErr != nil {
			msg := strings.TrimSpace(parseErr.Error())
			if len(msg) > maxAppRunErrorBytes {
				msg = msg[:maxAppRunErrorBytes] + "…"
			}
			rec.Status = "error"
			rec.Error = msg
		} else {
			cols := orderAgentQColumns(rows)
			jsonBytes, err := json.MarshalIndent(rows, "", "  ")
			if err != nil {
				d.approvalInternal(w, r, err)
				return
			}
			jsonBytes = append(jsonBytes, '\n')

			csvBytes, err := renderAgentQCSV(cols, rows)
			if err != nil {
				d.approvalInternal(w, r, err)
				return
			}
			mdBytes := renderAgentQMarkdown(cols, rows)

			for _, item := range []struct {
				name string
				data []byte
			}{
				{"results.json", jsonBytes},
				{"results.csv", csvBytes},
				{"results.md", mdBytes},
			} {
				art, writeErr := writeAgentQArtifact(outputsDir, runID, item.name, item.data)
				if writeErr != nil {
					d.approvalInternal(w, r, writeErr)
					return
				}
				rec.Outputs = append(rec.Outputs, art)
			}

			rec.PreviewMarkdown = boundedUTF8Preview(mdBytes, maxAppRunPreviewBytes)
			rec.PreviewJSON = boundedUTF8Preview(jsonBytes, maxAppRunPreviewBytes)
		}
	}

	d.appRunsMu.Lock()
	writeErr := writeAppRunRecordAtomic(runDir, rec)
	d.appRunsMu.Unlock()
	if writeErr != nil {
		d.approvalInternal(w, r, writeErr)
		return
	}

	writeApprovalJSON(w, http.StatusOK, rec)
}
