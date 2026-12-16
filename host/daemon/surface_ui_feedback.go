package daemon

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// SurfaceUIFeedbackSchema is the response schema for GET /surface/ui-feedback.json.
	SurfaceUIFeedbackSchema = "world/surface-ui-feedback/v1"

	maxUIFeedbackPostBytes   = 16 * 1024 // 16 KiB
	maxUIFeedbackItems       = 200
	maxUIFeedbackPromptItems = 25

	maxUIFeedbackCommentLen  = 500
	maxUIFeedbackSelectorLen = 200
	maxUIFeedbackLabelLen    = 120
	maxUIFeedbackRouteLen    = 200
	maxUIFeedbackViewModeLen = 40
	maxUIFeedbackViewportLen = 40
)

// surfaceUIFeedbackItem is one persisted operator UI note in ui-feedback.jsonl.
type surfaceUIFeedbackItem struct {
	ID         string `json:"id"`
	CreatedAt  string `json:"created_at"`
	ResolvedAt string `json:"resolved_at,omitempty"`
	Status     string `json:"status"`    // "open" or "resolved"
	Sentiment  string `json:"sentiment"` // "good" or "bad"
	Comment    string `json:"comment"`
	Selector   string `json:"selector,omitempty"`
	Label      string `json:"label,omitempty"`
	Route      string `json:"route,omitempty"`
	ViewMode   string `json:"view_mode,omitempty"`
	Viewport   string `json:"viewport,omitempty"`
}

type surfaceUIFeedbackResponse struct {
	Schema string                  `json:"schema"`
	Items  []surfaceUIFeedbackItem `json:"items"`
}

type surfaceUIFeedbackPostBody struct {
	Action    string `json:"action,omitempty"`
	ID        string `json:"id,omitempty"`
	Sentiment string `json:"sentiment,omitempty"`
	Comment   string `json:"comment,omitempty"`
	Selector  string `json:"selector,omitempty"`
	Label     string `json:"label,omitempty"`
	Route     string `json:"route,omitempty"`
	ViewMode  string `json:"view_mode,omitempty"`
	Viewport  string `json:"viewport,omitempty"`
}

func (d *Daemon) uiFeedbackPath() string {
	if strings.TrimSpace(d.cfg.DBPath) == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(filepath.Clean(d.cfg.DBPath)), "ui-feedback.jsonl")
}

func sanitizeFeedbackField(raw string, maxRunes int, allowNewlines bool) (string, error) {
	if !utf8.ValidString(raw) {
		return "", errors.New("field must be valid UTF-8")
	}
	if strings.ContainsRune(raw, 0) {
		return "", errors.New("field must not contain NUL bytes")
	}
	cleaned := strings.Map(func(r rune) rune {
		if r == '\r' {
			return -1
		}
		if r == '\n' {
			if allowNewlines {
				return '\n'
			}
			return ' '
		}
		if r == '\t' {
			return ' '
		}
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, strings.TrimSpace(raw))
	if utf8.RuneCountInString(cleaned) > maxRunes {
		return "", fmt.Errorf("field exceeds %d characters", maxRunes)
	}
	return cleaned, nil
}

func readUIFeedbackLocked(path string) ([]surfaceUIFeedbackItem, error) {
	f, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	defer func() { _ = f.Close() }()

	var items []surfaceUIFeedbackItem
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 16*1024), 256*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var item surfaceUIFeedbackItem
		if err := json.Unmarshal([]byte(line), &item); err != nil {
			continue
		}
		if item.ID == "" {
			continue
		}
		items = append(items, item)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func appendUIFeedbackLocked(path string, item surfaceUIFeedbackItem) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	line, err := json.Marshal(item)
	if err != nil {
		return err
	}
	line = append(line, '\n')

	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if err := f.Chmod(0o600); err != nil {
		_ = f.Close()
		return err
	}
	if _, err := f.Write(line); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

func writeUIFeedbackAtomicLocked(path string, items []surfaceUIFeedbackItem) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	var buf bytes.Buffer
	for _, item := range items {
		line, err := json.Marshal(item)
		if err != nil {
			return err
		}
		buf.Write(line)
		buf.WriteByte('\n')
	}
	tmp, err := os.CreateTemp(dir, ".ui-feedback-*.tmp")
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
	if _, err := tmp.Write(buf.Bytes()); err != nil {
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
	if err := os.Rename(tmpPath, path); err != nil {
		cleanup()
		return err
	}
	return nil
}

// handleSurfaceUIFeedback serves GET /surface/ui-feedback.json behind approvalRoute.
func (d *Daemon) handleSurfaceUIFeedback(w http.ResponseWriter, r *http.Request, _ []string) {
	setSurfaceInputHeaders(w)
	if len(r.Header.Values("Authorization")) != 0 || len(r.Header.Values("Cookie")) != 0 {
		writeApprovalRefusal(w, http.StatusForbidden, "Forbidden", "ui-feedback endpoint does not accept cookies or authorization headers")
		return
	}

	statusFilter := "all"
	if r.URL.RawQuery != "" {
		q := r.URL.Query()
		for k := range q {
			if k != "status" {
				writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", unknownSurfaceKeyMessage)
				return
			}
		}
		vals := q["status"]
		if len(vals) > 1 {
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "status query parameter must not be repeated")
			return
		}
		if len(vals) == 1 && vals[0] != "" {
			switch vals[0] {
			case "open", "resolved", "all":
				statusFilter = vals[0]
			default:
				writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "status must be open, resolved, or all")
				return
			}
		}
	}

	path := d.uiFeedbackPath()
	if path == "" {
		d.approvalInternal(w, r, errors.New("ui-feedback store path is not configured"))
		return
	}

	d.uiFeedbackMu.Lock()
	rawItems, err := readUIFeedbackLocked(path)
	d.uiFeedbackMu.Unlock()
	if err != nil {
		d.approvalInternal(w, r, err)
		return
	}

	// Return newest first, filtered by status, capped at maxUIFeedbackItems.
	items := make([]surfaceUIFeedbackItem, 0, min(len(rawItems), maxUIFeedbackItems))
	for i := len(rawItems) - 1; i >= 0 && len(items) < maxUIFeedbackItems; i-- {
		it := rawItems[i]
		if statusFilter != "all" && it.Status != statusFilter {
			continue
		}
		items = append(items, it)
	}

	writeApprovalJSON(w, http.StatusOK, surfaceUIFeedbackResponse{
		Schema: SurfaceUIFeedbackSchema,
		Items:  items,
	})
}

// handleSurfaceUIFeedbackPost serves POST /surface/ui-feedback behind approvalRoute.
// Supported actions: "add" (default when omitted), "resolve", "reopen".
func (d *Daemon) handleSurfaceUIFeedbackPost(w http.ResponseWriter, r *http.Request, origins []string) {
	setSurfaceInputHeaders(w)
	if r.URL.RawQuery != "" {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", unknownSurfaceKeyMessage)
		return
	}
	if len(r.Header.Values("Authorization")) != 0 || len(r.Header.Values("Cookie")) != 0 {
		writeApprovalRefusal(w, http.StatusForbidden, "Forbidden", "ui-feedback mutation does not accept cookies or authorization headers")
		return
	}
	origin := r.Header.Values("Origin")
	if len(origin) != 1 || !allowedApprovalOrigin(r.Header.Get("Origin"), origins) {
		writeApprovalRefusal(w, http.StatusForbidden, "CrossOrigin", crossOriginReason(r.Header.Get("Origin")))
		return
	}
	fetch := r.Header.Values("Sec-Fetch-Site")
	if len(fetch) > 1 || !sameOriginFetch(r.Header.Get("Sec-Fetch-Site")) {
		writeApprovalRefusal(w, http.StatusForbidden, "CrossOrigin", "Sec-Fetch-Site must be same-origin when sent")
		return
	}
	if !jsonMediaType(r.Header.Get("Content-Type")) {
		writeApprovalRefusal(w, http.StatusUnsupportedMediaType, "UnsupportedMediaType", "the body must be application/json")
		return
	}

	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxUIFeedbackPostBytes))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeApprovalRefusal(w, http.StatusRequestEntityTooLarge, "TooLarge", fmt.Sprintf("the body is over %d bytes", maxUIFeedbackPostBytes))
			return
		}
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "could not read request body")
		return
	}

	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	var body surfaceUIFeedbackPostBody
	if err := dec.Decode(&body); err != nil {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "invalid JSON body: "+err.Error())
		return
	}
	var trailing any
	if err := dec.Decode(&trailing); !errors.Is(err, io.EOF) {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "invalid JSON body: unexpected trailing data")
		return
	}

	path := d.uiFeedbackPath()
	if path == "" {
		d.approvalInternal(w, r, errors.New("ui-feedback store path is not configured"))
		return
	}

	action := strings.TrimSpace(body.Action)
	if action == "" {
		action = "add"
	}

	nowUnix := d.approveNow()
	nowRFC3339 := time.Unix(nowUnix, 0).UTC().Format(time.RFC3339)

	switch action {
	case "add":
		sentiment := strings.TrimSpace(body.Sentiment)
		if sentiment != "good" && sentiment != "bad" {
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "sentiment must be \"good\" or \"bad\"")
			return
		}
		comment, err := sanitizeFeedbackField(body.Comment, maxUIFeedbackCommentLen, true)
		if err != nil || comment == "" {
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "comment must be valid UTF-8 between 1 and 500 characters")
			return
		}
		selector, err := sanitizeFeedbackField(body.Selector, maxUIFeedbackSelectorLen, false)
		if err != nil {
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "selector: "+err.Error())
			return
		}
		label, err := sanitizeFeedbackField(body.Label, maxUIFeedbackLabelLen, false)
		if err != nil {
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "label: "+err.Error())
			return
		}
		route, err := sanitizeFeedbackField(body.Route, maxUIFeedbackRouteLen, false)
		if err != nil {
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "route: "+err.Error())
			return
		}
		viewMode, err := sanitizeFeedbackField(body.ViewMode, maxUIFeedbackViewModeLen, false)
		if err != nil {
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "view_mode: "+err.Error())
			return
		}
		viewport, err := sanitizeFeedbackField(body.Viewport, maxUIFeedbackViewportLen, false)
		if err != nil {
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "viewport: "+err.Error())
			return
		}

		var randBuf [3]byte
		if _, err := rand.Read(randBuf[:]); err != nil {
			d.approvalInternal(w, r, err)
			return
		}
		item := surfaceUIFeedbackItem{
			ID:        fmt.Sprintf("fb-%d-%s", nowUnix, hex.EncodeToString(randBuf[:])),
			CreatedAt: nowRFC3339,
			Status:    "open",
			Sentiment: sentiment,
			Comment:   comment,
			Selector:  selector,
			Label:     label,
			Route:     route,
			ViewMode:  viewMode,
			Viewport:  viewport,
		}

		d.uiFeedbackMu.Lock()
		err = appendUIFeedbackLocked(path, item)
		d.uiFeedbackMu.Unlock()
		if err != nil {
			d.approvalInternal(w, r, err)
			return
		}
		writeApprovalJSON(w, http.StatusCreated, item)

	case "resolve", "reopen":
		id, err := sanitizeFeedbackField(body.ID, 80, false)
		if err != nil || id == "" {
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", action+" requires a valid id")
			return
		}

		d.uiFeedbackMu.Lock()
		items, readErr := readUIFeedbackLocked(path)
		if readErr != nil {
			d.uiFeedbackMu.Unlock()
			d.approvalInternal(w, r, readErr)
			return
		}
		idx := -1
		for i := range items {
			if items[i].ID == id {
				idx = i
				break
			}
		}
		if idx < 0 {
			d.uiFeedbackMu.Unlock()
			writeApprovalRefusal(w, http.StatusNotFound, "NotFound", "ui-feedback item not found: "+id)
			return
		}
		if action == "resolve" {
			items[idx].Status = "resolved"
			items[idx].ResolvedAt = nowRFC3339
		} else {
			items[idx].Status = "open"
			items[idx].ResolvedAt = ""
		}
		updated := items[idx]
		writeErr := writeUIFeedbackAtomicLocked(path, items)
		d.uiFeedbackMu.Unlock()
		if writeErr != nil {
			d.approvalInternal(w, r, writeErr)
			return
		}
		writeApprovalJSON(w, http.StatusOK, updated)

	default:
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "action must be add, resolve, or reopen")
	}
}

func formatUIFeedbackPromptItem(it surfaceUIFeedbackItem) string {
	var meta []string
	if v := strings.TrimSpace(it.ViewMode); v != "" {
		meta = append(meta, v)
	}
	if s := strings.TrimSpace(it.Selector); s != "" {
		meta = append(meta, s)
	}
	comment := strings.Join(strings.Fields(it.Comment), " ")
	if len(meta) > 0 {
		return fmt.Sprintf("- [%s] (%s): %q", it.ID, strings.Join(meta, " · "), comment)
	}
	return fmt.Sprintf("- [%s]: %q", it.ID, comment)
}

// formatOpenUIFeedbackForPrompt formats open operator UI feedback items from
// ui-feedback.jsonl as a compact markdown section for Surface UI schedules.
// Returns "" when no open items exist.
func (d *Daemon) formatOpenUIFeedbackForPrompt() string {
	if d == nil {
		return ""
	}
	path := d.uiFeedbackPath()
	if path == "" {
		return ""
	}

	d.uiFeedbackMu.Lock()
	rawItems, err := readUIFeedbackLocked(path)
	d.uiFeedbackMu.Unlock()
	if err != nil || len(rawItems) == 0 {
		return ""
	}

	var badItems, goodItems []surfaceUIFeedbackItem
	openCount := 0
	for i := len(rawItems) - 1; i >= 0 && openCount < maxUIFeedbackPromptItems; i-- {
		it := rawItems[i]
		if it.Status != "open" {
			continue
		}
		openCount++
		if it.Sentiment == "good" {
			goodItems = append(goodItems, it)
		} else {
			badItems = append(badItems, it)
		}
	}
	if openCount == 0 {
		return ""
	}

	var b strings.Builder
	b.WriteString("## Operator UI Feedback Queue (from /surface UI Note picker)\n")
	if len(badItems) > 0 {
		b.WriteString("\n### 👎 Needs work\n")
		for _, it := range badItems {
			b.WriteString(formatUIFeedbackPromptItem(it))
			b.WriteByte('\n')
		}
	}
	if len(goodItems) > 0 {
		b.WriteString("\n### 👍 Looks good (do not regress)\n")
		for _, it := range goodItems {
			b.WriteString(formatUIFeedbackPromptItem(it))
			b.WriteByte('\n')
		}
	}
	b.WriteString("\nAddress the top open `👎 Needs work` item(s) first, protect `👍 Looks good` items from regressions, and cite any addressed feedback IDs (e.g. `fb-1797416401-f12f26`) in your commit message.")
	return b.String()
}
