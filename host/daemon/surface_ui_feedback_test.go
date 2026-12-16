package daemon

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"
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
