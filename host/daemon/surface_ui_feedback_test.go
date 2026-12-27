package daemon

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/schedule"
)

var uiFeedbackIDPattern = regexp.MustCompile(`^fb-[0-9]+-[0-9a-f]{6}$`)

func postSurfaceUIFeedback(a approvalRig, body []byte, extraHeaders ...string) *httptest.ResponseRecorder {
	headers := append([]string{
		"Origin", apOrigin,
		"Sec-Fetch-Site", "same-origin",
		"Content-Type", "application/json",
	}, extraHeaders...)
	return a.serve(http.MethodPost, "/surface/ui-feedback", apLoopback, body, headers...)
}

func getSurfaceUIFeedback(a approvalRig, query string, extraHeaders ...string) *httptest.ResponseRecorder {
	path := "/surface/ui-feedback.json"
	if query != "" {
		path += "?" + query
	}
	return a.serve(http.MethodGet, path, apLoopback, nil, extraHeaders...)
}

func TestSurfaceUIFeedbackEmptyAndCRUD(t *testing.T) {
	a, _, _ := setupEpisodeLaunchRig(t)

	// Empty queue when file does not exist yet.
	rec := getSurfaceUIFeedback(a, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET empty status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q, want no-store", got)
	}
	var emptyResp surfaceUIFeedbackResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &emptyResp); err != nil {
		t.Fatalf("unmarshal empty: %v", err)
	}
	if emptyResp.Schema != SurfaceUIFeedbackSchema {
		t.Fatalf("schema = %q, want %q", emptyResp.Schema, SurfaceUIFeedbackSchema)
	}
	if len(emptyResp.Items) != 0 {
		t.Fatalf("items len = %d, want 0", len(emptyResp.Items))
	}

	// Add first item (action omitted -> defaults to "add").
	body1, _ := json.Marshal(map[string]any{
		"sentiment": "bad",
		"comment":   "Header chips crowd the top bar",
		"selector":  "#project-filter-bar",
		"label":     "Project filter",
		"route":     "/surface#heads",
		"view_mode": "heads",
		"viewport":  "1440x900",
	})
	rec1 := postSurfaceUIFeedback(a, body1)
	if rec1.Code != http.StatusCreated {
		t.Fatalf("POST add 1 status = %d, want 201; body=%s", rec1.Code, rec1.Body.String())
	}
	var item1 surfaceUIFeedbackItem
	if err := json.Unmarshal(rec1.Body.Bytes(), &item1); err != nil {
		t.Fatalf("unmarshal item1: %v", err)
	}
	if !uiFeedbackIDPattern.MatchString(item1.ID) {
		t.Fatalf("item1.ID = %q, want fb-<unix>-<hex6>", item1.ID)
	}
	if item1.Status != "open" || item1.Sentiment != "bad" || item1.Comment != "Header chips crowd the top bar" {
		t.Fatalf("unexpected item1: %+v", item1)
	}
	if item1.CreatedAt == "" {
		t.Fatalf("item1.CreatedAt empty")
	}

	// Verify file mode is 0600.
	info, err := os.Stat(a.d.uiFeedbackPath())
	if err != nil {
		t.Fatalf("stat ui-feedback.jsonl: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("ui-feedback.jsonl perm = %o, want 600", perm)
	}

	// Add second item (explicit action: "add", sentiment: "good").
	body2, _ := json.Marshal(map[string]any{
		"action":    "add",
		"sentiment": "good",
		"comment":   "Rama cylinder curve feels crisp",
		"selector":  "#head-space",
		"label":     "Branch heads",
		"route":     "/surface#heads",
		"view_mode": "heads",
		"viewport":  "1440x900",
	})
	rec2 := postSurfaceUIFeedback(a, body2)
	if rec2.Code != http.StatusCreated {
		t.Fatalf("POST add 2 status = %d, want 201; body=%s", rec2.Code, rec2.Body.String())
	}
	var item2 surfaceUIFeedbackItem
	if err := json.Unmarshal(rec2.Body.Bytes(), &item2); err != nil {
		t.Fatalf("unmarshal item2: %v", err)
	}

	// GET returns newest first.
	recList := getSurfaceUIFeedback(a, "")
	if recList.Code != http.StatusOK {
		t.Fatalf("GET list status = %d, want 200", recList.Code)
	}
	var listResp surfaceUIFeedbackResponse
	if err := json.Unmarshal(recList.Body.Bytes(), &listResp); err != nil {
		t.Fatalf("unmarshal list: %v", err)
	}
	if len(listResp.Items) != 2 {
		t.Fatalf("items len = %d, want 2", len(listResp.Items))
	}
	if listResp.Items[0].ID != item2.ID || listResp.Items[1].ID != item1.ID {
		t.Fatalf("order = [%s, %s], want newest first [%s, %s]", listResp.Items[0].ID, listResp.Items[1].ID, item2.ID, item1.ID)
	}

	// Resolve item1.
	resolveBody, _ := json.Marshal(map[string]any{"action": "resolve", "id": item1.ID})
	recRes := postSurfaceUIFeedback(a, resolveBody)
	if recRes.Code != http.StatusOK {
		t.Fatalf("POST resolve status = %d, want 200; body=%s", recRes.Code, recRes.Body.String())
	}
	var resolvedItem surfaceUIFeedbackItem
	if err := json.Unmarshal(recRes.Body.Bytes(), &resolvedItem); err != nil {
		t.Fatalf("unmarshal resolved: %v", err)
	}
	if resolvedItem.Status != "resolved" || resolvedItem.ResolvedAt == "" {
		t.Fatalf("unexpected resolved item: %+v", resolvedItem)
	}

	// Filter ?status=open returns only item2; ?status=resolved returns only item1; ?status=all returns both.
	for _, tc := range []struct {
		query string
		want  []string
	}{
		{"status=open", []string{item2.ID}},
		{"status=resolved", []string{item1.ID}},
		{"status=all", []string{item2.ID, item1.ID}},
	} {
		r := getSurfaceUIFeedback(a, tc.query)
		if r.Code != http.StatusOK {
			t.Fatalf("GET ?%s status = %d, want 200", tc.query, r.Code)
		}
		var resp surfaceUIFeedbackResponse
		if err := json.Unmarshal(r.Body.Bytes(), &resp); err != nil {
			t.Fatalf("unmarshal ?%s: %v", tc.query, err)
		}
		if len(resp.Items) != len(tc.want) {
			t.Fatalf("GET ?%s len = %d, want %d", tc.query, len(resp.Items), len(tc.want))
		}
		for i, id := range tc.want {
			if resp.Items[i].ID != id {
				t.Fatalf("GET ?%s item[%d] = %s, want %s", tc.query, i, resp.Items[i].ID, id)
			}
		}
	}

	// Reopen item1.
	reopenBody, _ := json.Marshal(map[string]any{"action": "reopen", "id": item1.ID})
	recReopen := postSurfaceUIFeedback(a, reopenBody)
	if recReopen.Code != http.StatusOK {
		t.Fatalf("POST reopen status = %d, want 200; body=%s", recReopen.Code, recReopen.Body.String())
	}
	var reopenedItem surfaceUIFeedbackItem
	if err := json.Unmarshal(recReopen.Body.Bytes(), &reopenedItem); err != nil {
		t.Fatalf("unmarshal reopened: %v", err)
	}
	if reopenedItem.Status != "open" || reopenedItem.ResolvedAt != "" {
		t.Fatalf("unexpected reopened item: %+v", reopenedItem)
	}

	// Unknown ID returns 404.
	missingBody, _ := json.Marshal(map[string]any{"action": "resolve", "id": "fb-0-000000"})
	requireRefusal(t, "resolve missing", postSurfaceUIFeedback(a, missingBody), http.StatusNotFound, "NotFound")
}

func TestSurfaceUIFeedbackGuardsAndValidation(t *testing.T) {
	a, _, _ := setupEpisodeLaunchRig(t)

	validBody, _ := json.Marshal(map[string]any{
		"sentiment": "bad",
		"comment":   "Spacing is tight",
	})

	// Cookie and Authorization refused on GET and POST.
	requireRefusal(t, "get cookie", getSurfaceUIFeedback(a, "", "Cookie", "sid=1"), http.StatusForbidden, "Forbidden")
	requireRefusal(t, "get auth", getSurfaceUIFeedback(a, "", "Authorization", "Bearer tok"), http.StatusForbidden, "Forbidden")
	requireRefusal(t, "post cookie", postSurfaceUIFeedback(a, validBody, "Cookie", "sid=1"), http.StatusForbidden, "Forbidden")
	requireRefusal(t, "post auth", postSurfaceUIFeedback(a, validBody, "Authorization", "Bearer tok"), http.StatusForbidden, "Forbidden")

	// Query validation on GET.
	requireRefusal(t, "get unknown key", getSurfaceUIFeedback(a, "foo=bar"), http.StatusBadRequest, "BadRequest")
	requireRefusal(t, "get bad status", getSurfaceUIFeedback(a, "status=closed"), http.StatusBadRequest, "BadRequest")

	// Cross-origin and media type checks on POST.
	recBadOrigin := a.serve(http.MethodPost, "/surface/ui-feedback", apLoopback, validBody,
		"Origin", "https://evil.example", "Sec-Fetch-Site", "cross-site", "Content-Type", "application/json")
	requireRefusal(t, "bad origin", recBadOrigin, http.StatusForbidden, "CrossOrigin")

	recBadFetch := a.serve(http.MethodPost, "/surface/ui-feedback", apLoopback, validBody,
		"Origin", apOrigin, "Sec-Fetch-Site", "cross-site", "Content-Type", "application/json")
	requireRefusal(t, "bad fetch", recBadFetch, http.StatusForbidden, "CrossOrigin")

	recBadCT := a.serve(http.MethodPost, "/surface/ui-feedback", apLoopback, validBody,
		"Origin", apOrigin, "Sec-Fetch-Site", "same-origin", "Content-Type", "text/plain")
	requireRefusal(t, "bad content-type", recBadCT, http.StatusUnsupportedMediaType, "UnsupportedMediaType")

	// Field validation.
	badSentiment, _ := json.Marshal(map[string]any{"sentiment": "meh", "comment": "ok"})
	requireRefusal(t, "bad sentiment", postSurfaceUIFeedback(a, badSentiment), http.StatusBadRequest, "BadRequest")

	emptyComment, _ := json.Marshal(map[string]any{"sentiment": "good", "comment": "   "})
	requireRefusal(t, "empty comment", postSurfaceUIFeedback(a, emptyComment), http.StatusBadRequest, "BadRequest")

	longComment, _ := json.Marshal(map[string]any{"sentiment": "bad", "comment": strings.Repeat("a", 501)})
	requireRefusal(t, "long comment", postSurfaceUIFeedback(a, longComment), http.StatusBadRequest, "BadRequest")

	unknownField := []byte(`{"sentiment":"good","comment":"nice","extra":1}`)
	requireRefusal(t, "unknown field", postSurfaceUIFeedback(a, unknownField), http.StatusBadRequest, "BadRequest")

	badAction, _ := json.Marshal(map[string]any{"action": "delete", "id": "fb-1-abcdef"})
	requireRefusal(t, "bad action", postSurfaceUIFeedback(a, badAction), http.StatusBadRequest, "BadRequest")
}

func TestSurfaceUIFeedbackCapAndConcurrency(t *testing.T) {
	a, _, _ := setupEpisodeLaunchRig(t)

	// Concurrently add 12 items to exercise mutex safety under -race.
	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			b, _ := json.Marshal(map[string]any{
				"sentiment": "good",
				"comment":   fmt.Sprintf("concurrent note %d", idx),
			})
			rec := postSurfaceUIFeedback(a, b)
			if rec.Code != http.StatusCreated {
				t.Errorf("concurrent add %d: status=%d body=%s", idx, rec.Code, rec.Body.String())
			}
		}(i)
	}
	wg.Wait()

	rec := getSurfaceUIFeedback(a, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET after concurrent adds: %d", rec.Code)
	}
	var resp surfaceUIFeedbackResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(resp.Items) != 12 {
		t.Fatalf("len = %d, want 12", len(resp.Items))
	}

	// Verify 200-item response cap.
	var bulk []surfaceUIFeedbackItem
	for i := 0; i < 215; i++ {
		bulk = append(bulk, surfaceUIFeedbackItem{
			ID:        fmt.Sprintf("fb-1700000000-%06x", i),
			CreatedAt: "2026-12-16T00:00:00Z",
			Status:    "open",
			Sentiment: "bad",
			Comment:   fmt.Sprintf("item %d", i),
		})
	}
	a.d.uiFeedbackMu.Lock()
	err := writeUIFeedbackAtomicLocked(a.d.uiFeedbackPath(), bulk)
	a.d.uiFeedbackMu.Unlock()
	if err != nil {
		t.Fatalf("write bulk: %v", err)
	}
	recCap := getSurfaceUIFeedback(a, "")
	if recCap.Code != http.StatusOK {
		t.Fatalf("GET capped status = %d", recCap.Code)
	}
	var capResp surfaceUIFeedbackResponse
	if err := json.Unmarshal(recCap.Body.Bytes(), &capResp); err != nil {
		t.Fatalf("unmarshal cap: %v", err)
	}
	if len(capResp.Items) != maxUIFeedbackItems {
		t.Fatalf("capped len = %d, want %d", len(capResp.Items), maxUIFeedbackItems)
	}
	if capResp.Items[0].ID != fmt.Sprintf("fb-1700000000-%06x", 214) {
		t.Fatalf("newest capped item = %s, want item 214", capResp.Items[0].ID)
	}
}

func TestSurfaceUIFeedbackInjectedIntoSurfaceUISchedulePrompt(t *testing.T) {
	a, _, _ := setupEpisodeLaunchRig(t)

	// Capture written task files via a mock launcher.
	var lastTaskBody string
	a.d.episodeLauncher = func(exec episodeLaunchExec) error {
		raw, err := os.ReadFile(exec.TaskFile)
		if err != nil {
			return err
		}
		lastTaskBody = string(raw)
		return nil
	}

	// Empty queue injects nothing.
	if got := uiPrompt(t, a.d); got != "" {
		t.Fatalf("empty queue formatted = %q, want empty", got)
	}

	// Seed open bad, open good, and resolved bad items.
	seed := []surfaceUIFeedbackItem{
		{
			ID:        "fb-1797416400-111111",
			CreatedAt: "2026-12-16T10:00:00Z",
			Status:    "resolved",
			Sentiment: "bad",
			Comment:   "Already fixed spacing issue",
			Selector:  "#old-bug",
			ViewMode:  "timeline",
		},
		{
			ID:        "fb-1797416401-222222",
			CreatedAt: "2026-12-16T10:01:00Z",
			Status:    "open",
			Sentiment: "good",
			Comment:   "Rama cylinder curve feels crisp",
			Selector:  "#head-space",
			ViewMode:  "heads",
		},
		{
			ID:        "fb-1797416402-333333",
			CreatedAt: "2026-12-16T10:02:00Z",
			Status:    "open",
			Sentiment: "bad",
			Comment:   "App launcher hides UI Note button",
			Selector:  "#episode-draft",
			ViewMode:  "apps",
		},
	}
	a.d.uiFeedbackMu.Lock()
	err := writeUIFeedbackAtomicLocked(a.d.uiFeedbackPath(), seed)
	a.d.uiFeedbackMu.Unlock()
	if err != nil {
		t.Fatalf("write seed: %v", err)
	}

	now := time.Date(2026, 12, 16, 10, 30, 0, 0, time.UTC)

	// 1. world-ui-polish schedule gets open bad + good items, excludes resolved.
	uiRec := schedule.ScheduleRecord{
		Spec: approval.ScheduleSpec{
			ID:     "world-ui-polish",
			Preset: "world-dev",
			Task:   "Polish the World surface UI.",
		},
	}
	if _, _, err := a.d.spawnScheduledEpisode(context.Background(), uiRec, now); err != nil {
		t.Fatalf("spawn world-ui-polish: %v", err)
	}
	for _, want := range []string{
		"Polish the World surface UI.",
		"## Operator UI Feedback Queue (from /surface UI Note picker)",
		"### 👎 Needs work",
		`- [fb-1797416402-333333] (apps · #episode-draft): "App launcher hides UI Note button"`,
		"### 👍 Looks good (do not regress)",
		`- [fb-1797416401-222222] (heads · #head-space): "Rama cylinder curve feels crisp"`,
		"Address the top open `👎 Needs work` item(s) first, protect `👍 Looks good` items from regressions",
	} {
		if !strings.Contains(lastTaskBody, want) {
			t.Fatalf("world-ui-polish task missing %q;\ngot:\n%s", want, lastTaskBody)
		}
	}
	if strings.Contains(lastTaskBody, "fb-1797416400-111111") || strings.Contains(lastTaskBody, "Already fixed spacing issue") {
		t.Fatalf("resolved feedback leaked into prompt:\n%s", lastTaskBody)
	}
	badIdx := strings.Index(lastTaskBody, "fb-1797416402-333333")
	goodIdx := strings.Index(lastTaskBody, "fb-1797416401-222222")
	if badIdx < 0 || goodIdx < 0 || badIdx > goodIdx {
		t.Fatalf("expected bad item before good item: badIdx=%d goodIdx=%d", badIdx, goodIdx)
	}

	// 2. Any schedule with AllowedPaths starting with "host/surfacepage" also gets feedback injected.
	lastTaskBody = ""
	allowedPathsRec := schedule.ScheduleRecord{
		Spec: approval.ScheduleSpec{
			ID:     "custom-surface-pass",
			Preset: "world-dev",
			Task:   "Tighten surface styling.",
			DeliveryGuardrails: approval.DeliveryGuardrails{
				AllowedPaths: []string{"host/surfacepage/app/"},
			},
		},
	}
	if _, _, err := a.d.spawnScheduledEpisode(context.Background(), allowedPathsRec, now); err != nil {
		t.Fatalf("spawn custom-surface-pass: %v", err)
	}
	if !strings.Contains(lastTaskBody, "## Operator UI Feedback Queue") {
		t.Fatalf("schedule with host/surfacepage allowed path did not receive UI feedback:\n%s", lastTaskBody)
	}

	// 3. Non-UI schedules (docs-mission, aipla-ux) do NOT receive ui-feedback.jsonl.
	for _, nonUI := range []schedule.ScheduleRecord{
		{
			Spec: approval.ScheduleSpec{
				ID:     "docs-mission",
				Preset: "world-dev",
				Task:   "Update docs.",
				DeliveryGuardrails: approval.DeliveryGuardrails{
					AllowedPaths: []string{"docs/"},
				},
			},
		},
		{
			Spec: approval.ScheduleSpec{
				ID:     "aipla-ux",
				Preset: "world-dev",
				Task:   "Improve aipla UX.",
				DeliveryGuardrails: approval.DeliveryGuardrails{
					AllowedPaths: []string{"web/"},
				},
			},
		},
	} {
		lastTaskBody = ""
		if _, _, err := a.d.spawnScheduledEpisode(context.Background(), nonUI, now); err != nil {
			t.Fatalf("spawn %s: %v", nonUI.Spec.ID, err)
		}
		if strings.Contains(lastTaskBody, "Operator UI Feedback Queue") || strings.Contains(lastTaskBody, "fb-1797416402-333333") {
			t.Fatalf("non-UI schedule %s unexpectedly got UI feedback injected:\n%s", nonUI.Spec.ID, lastTaskBody)
		}
	}

	// 4. Verify 25-item cap (newest first).
	var many []surfaceUIFeedbackItem
	for i := 0; i < 30; i++ {
		many = append(many, surfaceUIFeedbackItem{
			ID:        fmt.Sprintf("fb-1797417000-%06x", i),
			CreatedAt: "2026-12-16T10:10:00Z",
			Status:    "open",
			Sentiment: "bad",
			Comment:   fmt.Sprintf("open note %d", i),
			Selector:  "#el",
			ViewMode:  "timeline",
		})
	}
	a.d.uiFeedbackMu.Lock()
	err = writeUIFeedbackAtomicLocked(a.d.uiFeedbackPath(), many)
	a.d.uiFeedbackMu.Unlock()
	if err != nil {
		t.Fatalf("write many: %v", err)
	}
	capped := uiPrompt(t, a.d)
	if !strings.Contains(capped, "fb-1797417000-00001d") { // item 29 (newest)
		t.Fatalf("capped prompt missing newest item 29:\n%s", capped)
	}
	if strings.Contains(capped, "fb-1797417000-000000") || strings.Contains(capped, "fb-1797417000-000004") { // items 0..4 dropped
		t.Fatalf("capped prompt should drop oldest 5 items beyond cap of 25:\n%s", capped)
	}
}

func postSurfaceUITelemetry(a approvalRig, body []byte, extraHeaders ...string) *httptest.ResponseRecorder {
	headers := append([]string{
		"Origin", apOrigin,
		"Sec-Fetch-Site", "same-origin",
		"Content-Type", "application/json",
	}, extraHeaders...)
	return a.serve(http.MethodPost, "/surface/ui-telemetry", apLoopback, body, headers...)
}

func getSurfaceUITelemetry(a approvalRig, query string, extraHeaders ...string) *httptest.ResponseRecorder {
	path := "/surface/ui-telemetry.json"
	if query != "" {
		path += "?" + query
	}
	return a.serve(http.MethodGet, path, apLoopback, nil, extraHeaders...)
}

func TestSurfaceUIFeedbackWithTelemetryAttachmentsAndPromptHints(t *testing.T) {
	a, _, _ := setupEpisodeLaunchRig(t)

	// Build 15 click events and 12 error events to verify caps (12 clicks, 10 errors).
	var clicks []uiTelemetryEvent
	for i := 0; i < 15; i++ {
		clicks = append(clicks, uiTelemetryEvent{
			Kind:     "click",
			At:       fmt.Sprintf("2026-12-16T10:00:%02dZ", i),
			Route:    "/surface#apps",
			Selector: fmt.Sprintf("button#step-%d", i),
			Label:    fmt.Sprintf("Step %d", i),
		})
	}
	var errs []uiTelemetryEvent
	for i := 0; i < 12; i++ {
		errs = append(errs, uiTelemetryEvent{
			Kind:     "http_error",
			At:       fmt.Sprintf("2026-12-16T10:01:%02dZ", i),
			Route:    "/surface#apps",
			Selector: "/surface/apps/launch",
			Status:   403,
			Message:  fmt.Sprintf("forbidden err %d", i),
		})
	}

	body, _ := json.Marshal(map[string]any{
		"sentiment":     "bad",
		"comment":       "Clicking launch app does nothing",
		"selector":      "button#launch-app",
		"view_mode":     "apps",
		"click_trail":   clicks,
		"recent_errors": errs,
	})
	rec := postSurfaceUIFeedback(a, body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST feedback with telemetry status = %d, want 201; body=%s", rec.Code, rec.Body.String())
	}
	var created surfaceUIFeedbackItem
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("unmarshal created: %v", err)
	}
	if len(created.ClickTrail) != maxUIFeedbackClickTrail {
		t.Fatalf("click_trail len = %d, want %d", len(created.ClickTrail), maxUIFeedbackClickTrail)
	}
	if created.ClickTrail[0].Selector != "button#step-3" || created.ClickTrail[11].Selector != "button#step-14" {
		t.Fatalf("click_trail tail slice mismatch: first=%q last=%q", created.ClickTrail[0].Selector, created.ClickTrail[11].Selector)
	}
	if len(created.RecentErrors) != maxUIFeedbackRecentErrors {
		t.Fatalf("recent_errors len = %d, want %d", len(created.RecentErrors), maxUIFeedbackRecentErrors)
	}
	if created.RecentErrors[0].Message != "forbidden err 2" || created.RecentErrors[9].Message != "forbidden err 11" {
		t.Fatalf("recent_errors tail slice mismatch: first=%q last=%q", created.RecentErrors[0].Message, created.RecentErrors[9].Message)
	}

	// Prompt formatting includes compact 1-line diagnostic hint beneath the bad note.
	prompt := uiPrompt(t, a.d)
	for _, want := range []string{
		`Clicking launch app does nothing`,
		`recent_errors: [`,
		`http_error 403 /surface/apps/launch: forbidden err 11`,
		`last_clicks: [button#step-10, button#step-11, button#step-12, button#step-13, button#step-14]`,
	} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("prompt missing %q;\ngot:\n%s", want, prompt)
		}
	}

	// Invalid telemetry attachment rejected with 400.
	badAttach, _ := json.Marshal(map[string]any{
		"sentiment": "bad",
		"comment":   "broken",
		"recent_errors": []map[string]any{
			{"kind": "unknown_kind", "message": "oops"},
		},
	})
	requireRefusal(t, "bad telemetry kind in feedback", postSurfaceUIFeedback(a, badAttach), http.StatusBadRequest, "BadRequest")

	tooLongMsg, _ := json.Marshal(map[string]any{
		"sentiment": "bad",
		"comment":   "broken",
		"recent_errors": []map[string]any{
			{"kind": "js_error", "message": strings.Repeat("x", 201)},
		},
	})
	requireRefusal(t, "overlong telemetry message in feedback", postSurfaceUIFeedback(a, tooLongMsg), http.StatusBadRequest, "BadRequest")
}

func TestSurfaceUITelemetryCRUDFilteringAndRotation(t *testing.T) {
	a, _, _ := setupEpisodeLaunchRig(t)

	// Empty state.
	recEmpty := getSurfaceUITelemetry(a, "")
	if recEmpty.Code != http.StatusOK {
		t.Fatalf("GET empty status = %d, want 200; body=%s", recEmpty.Code, recEmpty.Body.String())
	}
	if got := recEmpty.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q, want no-store", got)
	}
	var emptyResp surfaceUITelemetryResponse
	if err := json.Unmarshal(recEmpty.Body.Bytes(), &emptyResp); err != nil {
		t.Fatalf("unmarshal empty: %v", err)
	}
	if emptyResp.Schema != SurfaceUITelemetrySchema {
		t.Fatalf("schema = %q, want %q", emptyResp.Schema, SurfaceUITelemetrySchema)
	}
	if len(emptyResp.Events) != 0 {
		t.Fatalf("events len = %d, want 0", len(emptyResp.Events))
	}

	// Post three events of different kinds.
	ev1, _ := json.Marshal(map[string]any{
		"kind":     "click",
		"route":    "/surface#apps",
		"selector": "button#launch-app",
		"label":    "Launch App",
	})
	rec1 := postSurfaceUITelemetry(a, ev1)
	if rec1.Code != http.StatusCreated {
		t.Fatalf("POST click status = %d, want 201; body=%s", rec1.Code, rec1.Body.String())
	}
	var saved1 uiTelemetryEvent
	if err := json.Unmarshal(rec1.Body.Bytes(), &saved1); err != nil {
		t.Fatalf("unmarshal saved1: %v", err)
	}
	if saved1.At == "" {
		t.Fatalf("expected server to default 'at' timestamp when omitted")
	}

	// Verify file mode is 0600.
	info, err := os.Stat(a.d.uiTelemetryPath())
	if err != nil {
		t.Fatalf("stat ui-telemetry.jsonl: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("ui-telemetry.jsonl perm = %o, want 600", perm)
	}

	ev2, _ := json.Marshal(map[string]any{
		"kind":    "js_error",
		"at":      "2026-12-16T10:05:00Z",
		"route":   "/surface#apps",
		"message": "TypeError: Cannot read properties of undefined",
	})
	if rec := postSurfaceUITelemetry(a, ev2); rec.Code != http.StatusCreated {
		t.Fatalf("POST js_error status = %d", rec.Code)
	}

	ev3, _ := json.Marshal(map[string]any{
		"kind":     "http_error",
		"at":       "2026-12-16T10:06:00Z",
		"route":    "/surface#apps",
		"selector": "/surface/apps/launch",
		"status":   403,
		"message":  "cross-origin refused",
	})
	if rec := postSurfaceUITelemetry(a, ev3); rec.Code != http.StatusCreated {
		t.Fatalf("POST http_error status = %d", rec.Code)
	}

	// GET returns newest first.
	recAll := getSurfaceUITelemetry(a, "")
	if recAll.Code != http.StatusOK {
		t.Fatalf("GET all status = %d", recAll.Code)
	}
	var allResp surfaceUITelemetryResponse
	if err := json.Unmarshal(recAll.Body.Bytes(), &allResp); err != nil {
		t.Fatalf("unmarshal all: %v", err)
	}
	if len(allResp.Events) != 3 {
		t.Fatalf("events len = %d, want 3", len(allResp.Events))
	}
	if allResp.Events[0].Kind != "http_error" || allResp.Events[1].Kind != "js_error" || allResp.Events[2].Kind != "click" {
		t.Fatalf("unexpected order: %+v", allResp.Events)
	}

	// Filter by kind and limit.
	recHTTP := getSurfaceUITelemetry(a, "kind=http_error&limit=10")
	if recHTTP.Code != http.StatusOK {
		t.Fatalf("GET http_error status = %d", recHTTP.Code)
	}
	var httpResp surfaceUITelemetryResponse
	if err := json.Unmarshal(recHTTP.Body.Bytes(), &httpResp); err != nil {
		t.Fatalf("unmarshal http: %v", err)
	}
	if len(httpResp.Events) != 1 || httpResp.Events[0].Status != 403 {
		t.Fatalf("unexpected filtered events: %+v", httpResp.Events)
	}

	recLim := getSurfaceUITelemetry(a, "limit=2")
	var limResp surfaceUITelemetryResponse
	if err := json.Unmarshal(recLim.Body.Bytes(), &limResp); err != nil {
		t.Fatalf("unmarshal lim: %v", err)
	}
	if len(limResp.Events) != 2 {
		t.Fatalf("limit=2 returned %d events", len(limResp.Events))
	}

	// Seed 500 events and post one more -> file rotates/truncates to exactly 500 lines.
	var bulk []uiTelemetryEvent
	for i := 0; i < maxUITelemetryStoredLines; i++ {
		bulk = append(bulk, uiTelemetryEvent{
			Kind:    "js_error",
			At:      "2026-12-16T10:00:00Z",
			Message: fmt.Sprintf("err-%d", i),
		})
	}
	a.d.uiTelemetryMu.Lock()
	err = writeUITelemetryAtomicLocked(a.d.uiTelemetryPath(), bulk)
	a.d.uiTelemetryMu.Unlock()
	if err != nil {
		t.Fatalf("seed bulk telemetry: %v", err)
	}

	ev501, _ := json.Marshal(map[string]any{
		"kind":    "js_error",
		"message": "err-500-newest",
	})
	if rec := postSurfaceUITelemetry(a, ev501); rec.Code != http.StatusCreated {
		t.Fatalf("POST 501st status = %d, want 201", rec.Code)
	}

	rawFile, err := os.ReadFile(a.d.uiTelemetryPath())
	if err != nil {
		t.Fatalf("read ui-telemetry.jsonl: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(rawFile)), "\n")
	if len(lines) != maxUITelemetryStoredLines {
		t.Fatalf("rotated line count = %d, want %d", len(lines), maxUITelemetryStoredLines)
	}
	if !strings.Contains(lines[len(lines)-1], "err-500-newest") {
		t.Fatalf("last line missing newest event: %s", lines[len(lines)-1])
	}
	if strings.Contains(lines[0], `"err-0"`) {
		t.Fatalf("oldest event err-0 was not rotated out: %s", lines[0])
	}

	// Verify GET ?limit=999 caps at 200.
	recMax := getSurfaceUITelemetry(a, "limit=999")
	if recMax.Code != http.StatusOK {
		t.Fatalf("GET limit=999 status = %d", recMax.Code)
	}
	var maxResp surfaceUITelemetryResponse
	if err := json.Unmarshal(recMax.Body.Bytes(), &maxResp); err != nil {
		t.Fatalf("unmarshal max: %v", err)
	}
	if len(maxResp.Events) != maxUITelemetryLimit {
		t.Fatalf("capped events len = %d, want %d", len(maxResp.Events), maxUITelemetryLimit)
	}
	if maxResp.Events[0].Message != "err-500-newest" {
		t.Fatalf("newest event = %q, want err-500-newest", maxResp.Events[0].Message)
	}
}

func TestSurfaceUITelemetryGuardsValidationAndConcurrency(t *testing.T) {
	a, _, _ := setupEpisodeLaunchRig(t)

	validBody, _ := json.Marshal(map[string]any{
		"kind":    "js_error",
		"message": "boom",
	})

	// Cookie and Authorization refused on GET and POST.
	requireRefusal(t, "get cookie", getSurfaceUITelemetry(a, "", "Cookie", "sid=1"), http.StatusForbidden, "Forbidden")
	requireRefusal(t, "get auth", getSurfaceUITelemetry(a, "", "Authorization", "Bearer tok"), http.StatusForbidden, "Forbidden")
	requireRefusal(t, "post cookie", postSurfaceUITelemetry(a, validBody, "Cookie", "sid=1"), http.StatusForbidden, "Forbidden")
	requireRefusal(t, "post auth", postSurfaceUITelemetry(a, validBody, "Authorization", "Bearer tok"), http.StatusForbidden, "Forbidden")

	// Query validation on GET.
	requireRefusal(t, "get unknown key", getSurfaceUITelemetry(a, "foo=bar"), http.StatusBadRequest, "BadRequest")
	requireRefusal(t, "get bad kind", getSurfaceUITelemetry(a, "kind=panic"), http.StatusBadRequest, "BadRequest")
	requireRefusal(t, "get bad limit", getSurfaceUITelemetry(a, "limit=0"), http.StatusBadRequest, "BadRequest")
	requireRefusal(t, "get non-int limit", getSurfaceUITelemetry(a, "limit=abc"), http.StatusBadRequest, "BadRequest")

	// Cross-origin and media type checks on POST.
	recBadOrigin := a.serve(http.MethodPost, "/surface/ui-telemetry", apLoopback, validBody,
		"Origin", "https://evil.example", "Sec-Fetch-Site", "cross-site", "Content-Type", "application/json")
	requireRefusal(t, "bad origin", recBadOrigin, http.StatusForbidden, "CrossOrigin")

	recBadFetch := a.serve(http.MethodPost, "/surface/ui-telemetry", apLoopback, validBody,
		"Origin", apOrigin, "Sec-Fetch-Site", "cross-site", "Content-Type", "application/json")
	requireRefusal(t, "bad fetch", recBadFetch, http.StatusForbidden, "CrossOrigin")

	recBadCT := a.serve(http.MethodPost, "/surface/ui-telemetry", apLoopback, validBody,
		"Origin", apOrigin, "Sec-Fetch-Site", "same-origin", "Content-Type", "text/plain")
	requireRefusal(t, "bad content-type", recBadCT, http.StatusUnsupportedMediaType, "UnsupportedMediaType")

	// Field validation.
	badKind, _ := json.Marshal(map[string]any{"kind": "other", "message": "x"})
	requireRefusal(t, "bad kind", postSurfaceUITelemetry(a, badKind), http.StatusBadRequest, "BadRequest")

	badStatus, _ := json.Marshal(map[string]any{"kind": "http_error", "status": 1200, "message": "x"})
	requireRefusal(t, "bad status", postSurfaceUITelemetry(a, badStatus), http.StatusBadRequest, "BadRequest")

	longMsg, _ := json.Marshal(map[string]any{"kind": "js_error", "message": strings.Repeat("a", 201)})
	requireRefusal(t, "long message", postSurfaceUITelemetry(a, longMsg), http.StatusBadRequest, "BadRequest")

	unknownField := []byte(`{"kind":"js_error","message":"x","extra":1}`)
	requireRefusal(t, "unknown field", postSurfaceUITelemetry(a, unknownField), http.StatusBadRequest, "BadRequest")

	// Concurrent POSTs under -race.
	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			b, _ := json.Marshal(map[string]any{
				"kind":    "js_error",
				"message": fmt.Sprintf("concurrent err %d", idx),
			})
			rec := postSurfaceUITelemetry(a, b)
			if rec.Code != http.StatusCreated {
				t.Errorf("concurrent telemetry %d: status=%d body=%s", idx, rec.Code, rec.Body.String())
			}
		}(i)
	}
	wg.Wait()

	rec := getSurfaceUITelemetry(a, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET after concurrent posts: %d", rec.Code)
	}
	var resp surfaceUITelemetryResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(resp.Events) != 12 {
		t.Fatalf("len = %d, want 12", len(resp.Events))
	}
}

func uiPrompt(t *testing.T, d *Daemon) string {
	t.Helper()
	section, _, err := d.actionableUIFeedbackForPrompt(boundedTestContext(t), time.Unix(d.approveNow(), 0))
	if err != nil {
		t.Fatal(err)
	}
	return section
}
