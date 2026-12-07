package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/daemon"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/surface"
)

func findComponent(t *testing.T, v surface.A2UIView, id string) *surface.A2UIComponent {
	t.Helper()
	for i := range v.Components {
		if v.Components[i].ID == id {
			return &v.Components[i]
		}
	}
	return nil
}

func TestEpisodePresentBuildReviewBriefView(t *testing.T) {
	t.Run("full report with cost, files capped at 12, media, and zero refusals", func(t *testing.T) {
		written := make([]daemon.ReportWrite, 0, 14)
		for i := 1; i <= 14; i++ {
			written = append(written, daemon.ReportWrite{
				Path: fmt.Sprintf("pkg/file_%02d.go", i),
				Op:   "edit",
			})
		}
		written = append(written,
			daemon.ReportWrite{Path: "out/chart.png", Op: "write"},
			daemon.ReportWrite{Path: "out/demo.mp4", Op: "write"},
		)
		rep := daemon.EpisodeReport{
			Schema:     daemon.EpisodeReportV1,
			Episode:    "ep-42",
			TotalCalls: 18,
			Start: &store.EpisodeStart{
				Agent: "claude",
				Model: "sonnet-4",
				Task:  &store.StartTask{Title: "Implement presenter <script>alert(1)</script> https://evil.example"},
			},
			Writes: daemon.ReportWrites{
				Written:          written,
				WrittenTruncated: 2,
			},
			Outputs: []daemon.ReportOutput{
				{Path: "out/chart.png", CheckResult: "passed"},
				{Path: "out/demo.mp4", CheckResult: "passed"},
			},
			Cost: &daemon.OutcomeCost{
				ListPriceUSD: 0.1234,
				BilledUSD:    0.05,
				ModelCalls:   6,
				TokensIn:     12000,
				TokensOut:    4500,
			},
		}

		view := buildReviewBriefView(rep, "16 files changed, 120 insertions(+), 14 deletions(-)")
		raw, err := json.Marshal(view)
		if err != nil {
			t.Fatalf("marshal view: %v", err)
		}
		if _, err := surface.ValidateA2UIView(raw); err != nil {
			t.Fatalf("ValidateA2UIView failed: %v\njson: %s", err, raw)
		}

		if view.Schema != surface.A2UIViewSchema || view.Purpose != "review-brief" || view.Title != "Review Brief" {
			t.Fatalf("unexpected header: schema=%q purpose=%q title=%q", view.Schema, view.Purpose, view.Title)
		}

		// Grade badges: calls, files, refusals (good), cost.
		calls := findComponent(t, view, "badge-calls")
		if calls == nil || calls.Type != "grade-badge" || calls.Props["label"] != "18 calls" {
			t.Fatalf("unexpected badge-calls: %+v", calls)
		}
		filesBadge := findComponent(t, view, "badge-files")
		if filesBadge == nil || filesBadge.Props["label"] != "18 files changed" {
			t.Fatalf("unexpected badge-files: %+v", filesBadge)
		}
		refusals := findComponent(t, view, "badge-refusals")
		if refusals == nil || refusals.Props["label"] != "0 refusals" || refusals.Props["tone"] != "good" {
			t.Fatalf("unexpected badge-refusals: %+v", refusals)
		}
		cost := findComponent(t, view, "badge-cost")
		if cost == nil || cost.Type != "grade-badge" || cost.Props["label"] != "$0.12 · 16.5k tok · 6 calls" {
			t.Fatalf("unexpected badge-cost: %+v", cost)
		}

		// Checklist items: all done.
		chk := findComponent(t, view, "checklist")
		if chk == nil || chk.Type != "checklist" {
			t.Fatalf("missing checklist component")
		}
		items, ok := chk.Props["items"].([]any)
		if !ok || len(items) != 3 {
			t.Fatalf("checklist items = %#v, want 3 items", chk.Props["items"])
		}
		for i, it := range items {
			m := it.(map[string]any)
			if m["state"] != "done" {
				t.Fatalf("checklist[%d] state = %v, want done", i, m["state"])
			}
		}

		// File list: capped to 12 + "+6 more" (16 listed + 2 truncated - 12 = 6).
		fl := findComponent(t, view, "files")
		if fl == nil || fl.Type != "list" {
			t.Fatalf("missing files list component")
		}
		fileItems := fl.Props["items"].([]any)
		if len(fileItems) != 13 {
			t.Fatalf("files list len = %d, want 13 (12 + overflow): %v", len(fileItems), fileItems)
		}
		if fileItems[12] != "+6 more" {
			t.Fatalf("files overflow item = %v, want +6 more", fileItems[12])
		}

		// Media components: image + video with same-origin /surface/blob URLs.
		m1 := findComponent(t, view, "media-1")
		if m1 == nil || m1.Type != "media" || m1.Props["outputRef"] != "out/chart.png" || m1.Props["mediaKind"] != "image" {
			t.Fatalf("unexpected media-1: %+v", m1)
		}
		if blobURL, _ := m1.Props["blobUrl"].(string); !strings.HasPrefix(blobURL, "/surface/blob?") || !strings.Contains(blobURL, "episode=ep-42") {
			t.Fatalf("unexpected media-1 blobUrl: %q", blobURL)
		}
		m2 := findComponent(t, view, "media-2")
		if m2 == nil || m2.Type != "media" || m2.Props["outputRef"] != "out/demo.mp4" || m2.Props["mediaKind"] != "video" {
			t.Fatalf("unexpected media-2: %+v", m2)
		}
	})

	t.Run("external harness without start or cost and with refusals", func(t *testing.T) {
		rep := daemon.EpisodeReport{
			Schema:          daemon.EpisodeReportV1,
			Episode:         "ple-run-9",
			TotalCalls:      7,
			PlanRefusals:    daemon.ReportRefusals{Count: 1},
			HandlerRefusals: daemon.ReportRefusals{Count: 2},
			Writes: daemon.ReportWrites{
				Produced: []daemon.ReportRead{{Path: "results/out.webp", Count: 1}},
			},
		}

		view := buildReviewBriefView(rep, "")
		raw, err := json.Marshal(view)
		if err != nil {
			t.Fatalf("marshal view: %v", err)
		}
		if _, err := surface.ValidateA2UIView(raw); err != nil {
			t.Fatalf("ValidateA2UIView failed: %v", err)
		}

		// Cost badge must be omitted when rep.Cost == nil.
		if cost := findComponent(t, view, "badge-cost"); cost != nil {
			t.Fatalf("expected badge-cost to be omitted when Cost is nil, got %+v", cost)
		}

		// Refusals badge must warn when > 0.
		refusals := findComponent(t, view, "badge-refusals")
		if refusals == nil || refusals.Props["label"] != "3 refusals" || refusals.Props["tone"] != "warn" {
			t.Fatalf("unexpected badge-refusals: %+v", refusals)
		}

		// Checklist refusal item must be blocked.
		chk := findComponent(t, view, "checklist")
		items := chk.Props["items"].([]any)
		refItem := items[1].(map[string]any)
		if refItem["state"] != "blocked" {
			t.Fatalf("refusal checklist state = %v, want blocked", refItem["state"])
		}

		// Media webp image included.
		m1 := findComponent(t, view, "media-1")
		if m1 == nil || m1.Props["outputRef"] != "results/out.webp" || m1.Props["mediaKind"] != "image" {
			t.Fatalf("unexpected media-1: %+v", m1)
		}
	})
}

func TestEpisodePresentCLIPostAndJSON(t *testing.T) {
	const token = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

	var (
		gotMethod  string
		gotPath    string
		gotEpisode string
		gotAuth    string
		gotCookie  string
		gotBody    []byte
	)

	rep := daemon.EpisodeReport{
		Schema:     daemon.EpisodeReportV1,
		Episode:    "ep-present-1",
		TotalCalls: 5,
		Writes: daemon.ReportWrites{
			Written: []daemon.ReportWrite{
				{Path: "README.md", Op: "edit"},
				{Path: "docs/preview.jpg", Op: "write"},
			},
		},
		Cost: &daemon.OutcomeCost{
			ListPriceUSD: 0.04,
			ModelCalls:   2,
			TokensIn:     3000,
			TokensOut:    1000,
		},
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/episodes/ep-present-1/report":
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(rep)
		case r.Method == http.MethodPost && r.URL.Path == "/surface/episode-views.json":
			gotMethod = r.Method
			gotPath = r.URL.Path
			gotEpisode = r.URL.Query().Get("episode")
			gotAuth = r.Header.Get("Authorization")
			gotCookie = r.Header.Get("Cookie")
			gotBody, _ = io.ReadAll(r.Body)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"schema":   "world/episode-view-commit/v1",
				"episode":  gotEpisode,
				"purpose":  "review-brief",
				"revision": 3,
				"ref":      "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
			})
		default:
			http.Error(w, "unexpected route: "+r.Method+" "+r.URL.String(), http.StatusNotFound)
		}
	}))
	defer srv.Close()

	// 1. Run with --json and --session.
	var stdout, stderr bytes.Buffer
	code := runEpisode(srv.URL, []string{
		"present", "ep-present-1",
		"--json",
		"--session", token,
		"--workspace-root", t.TempDir(),
	}, &stdout, &stderr)
	if code != exitOK {
		t.Fatalf("runEpisode present --json exited %d: stderr=%s", code, stderr.String())
	}
	if gotMethod != http.MethodPost || gotPath != "/surface/episode-views.json" || gotEpisode != "ep-present-1" {
		t.Fatalf("unexpected POST target: method=%q path=%q episode=%q", gotMethod, gotPath, gotEpisode)
	}
	if gotCookie != "" {
		t.Fatalf("Cookie header must not be sent, got %q", gotCookie)
	}
	if gotAuth != "Bearer "+token {
		t.Fatalf("Authorization = %q, want Bearer %s", gotAuth, token)
	}
	if _, err := surface.ValidateA2UIView(gotBody); err != nil {
		t.Fatalf("posted body failed ValidateA2UIView: %v", err)
	}
	var out presentResult
	if err := json.Unmarshal(stdout.Bytes(), &out); err != nil {
		t.Fatalf("decode --json output: %v\nraw: %s", err, stdout.String())
	}
	if out.Episode != "ep-present-1" || out.Purpose != "review-brief" || out.Revision != 3 {
		t.Fatalf("unexpected presentResult: %+v", out)
	}

	// 2. Run without --json using --daemon alias.
	stdout.Reset()
	stderr.Reset()
	code = runEpisode("", []string{
		"present", "ep-present-1",
		"--daemon", srv.URL,
		"--sessions-dir", t.TempDir(),
		"--workspace-root", t.TempDir(),
	}, &stdout, &stderr)
	if code != exitOK {
		t.Fatalf("runEpisode present exited %d: stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "presented review-brief for ep-present-1 (rev 3, 5 calls, 2 files, 0 refusals)") {
		t.Fatalf("unexpected confirmation line: %q", stdout.String())
	}
}

func TestEpisodePresentBestEffortFailSoft(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "daemon busy", http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	rep := daemon.EpisodeReport{
		Schema:     daemon.EpisodeReportV1,
		Episode:    "ep-failsoft",
		TotalCalls: 2,
	}
	var stderr bytes.Buffer
	presentEpisodeReportBestEffort(context.Background(), newClient(srv.URL), rep, t.TempDir(), t.TempDir(), &stderr)
	if !strings.Contains(stderr.String(), "warning: could not publish review-brief view for ep-failsoft") {
		t.Fatalf("expected fail-soft warning on stderr, got: %q", stderr.String())
	}
}
