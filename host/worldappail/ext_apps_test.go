package worldappail

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRunBigQueryAppLiveAILANG(t *testing.T) {
	bin := resolvePinnedAilang(t)
	appsDir := filepath.Join("..", "..", "apps")
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	// 1. Describe action
	desc, err := Run(ctx, bin, appsDir, Request{App: "bigquery", Action: "describe"})
	if err != nil {
		t.Fatalf("bigquery describe failed: %v", err)
	}
	if !desc.OK || desc.App != "bigquery" || len(desc.A2UICards) != 1 {
		t.Fatalf("unexpected bigquery describe response: %+v", desc)
	}
	if desc.Plan["connector"] != "bigquery" {
		t.Fatalf("expected connector=bigquery in plan, got %+v", desc.Plan)
	}

	// 2. Valid multiline SELECT query with over-cap row limit (clamped to 1000)
	qp, err := Run(ctx, bin, appsDir, Request{
		App:    "bigquery",
		Action: "query_plan",
		Params: map[string]any{
			"sql":              "SELECT\n  id, created_at\nFROM analytics.events",
			"limit":            5000,
			"max_bytes_billed": 1073741824,
			"project":          "my-gcp-project-123",
			"dataset":          "analytics_prod",
		},
	})
	if err != nil {
		t.Fatalf("bigquery query_plan failed: %v", err)
	}
	if !qp.OK {
		t.Fatalf("expected valid query_plan OK, got error: %s", qp.Error)
	}
	if qp.Chain == nil || qp.Chain.NextApp != "bigquery/execute_sql" || qp.Chain.Mode != "read" {
		t.Fatalf("expected chain to bigquery/execute_sql (read), got %+v", qp.Chain)
	}
	if got := qp.Plan["row_limit"]; got != float64(1000) {
		t.Fatalf("row_limit = %v, want 1000 (clamped)", got)
	}
	if len(qp.A2UICards) != 1 || !strings.Contains(string(qp.A2UICards[0]), "BigQuery Query Plan") {
		t.Fatalf("expected BigQuery Query Plan A2UI card, got %+v", qp.A2UICards)
	}

	// 3. Valid WITH CTE with default row limit (0 -> 100)
	cte, err := Run(ctx, bin, appsDir, Request{
		App:    "bigquery",
		Action: "query_plan",
		Params: map[string]any{
			"sql":   "WITH recent AS (SELECT id FROM analytics.events) SELECT count(*) FROM recent",
			"limit": 0,
		},
	})
	if err != nil {
		t.Fatalf("bigquery CTE query_plan failed: %v", err)
	}
	if !cte.OK || cte.Plan["row_limit"] != float64(100) {
		t.Fatalf("expected CTE OK with default row_limit=100, got %+v", cte)
	}

	// 4. DML/DDL and multi-statement SQL refused by AILANG
	refusedSQL := []string{
		"DROP TABLE analytics.events",
		"SELECT 1; DELETE FROM analytics.events",
		"INSERT INTO analytics.events VALUES (1)",
		"UPDATE analytics.events SET x = 1",
		"TRUNCATE TABLE analytics.events",
	}
	for _, sql := range refusedSQL {
		resp, err := Run(ctx, bin, appsDir, Request{
			App:    "bigquery",
			Action: "query_plan",
			Params: map[string]any{"sql": sql},
		})
		if err != nil {
			t.Fatalf("bigquery refused sql %q run error: %v", sql, err)
		}
		if resp.OK {
			t.Fatalf("expected AILANG refusal for SQL %q, got OK: %+v", sql, resp)
		}
	}

	// 5. Out-of-bounds max_bytes_billed and unsafe identifier refused
	badBytes, err := Run(ctx, bin, appsDir, Request{
		App:    "bigquery",
		Action: "query_plan",
		Params: map[string]any{
			"sql":              "SELECT id FROM analytics.events",
			"max_bytes_billed": 512,
		},
	})
	if err != nil {
		t.Fatalf("bigquery bad bytes run error: %v", err)
	}
	if badBytes.OK || !strings.Contains(badBytes.Error, "max_bytes_billed") {
		t.Fatalf("expected max_bytes_billed refusal, got %+v", badBytes)
	}

	badIdent, err := Run(ctx, bin, appsDir, Request{
		App:    "bigquery",
		Action: "query_plan",
		Params: map[string]any{
			"sql":     "SELECT id FROM analytics.events",
			"project": "bad;drop",
		},
	})
	if err != nil {
		t.Fatalf("bigquery bad project run error: %v", err)
	}
	if badIdent.OK || !strings.Contains(badIdent.Error, "invalid BigQuery project identifier") {
		t.Fatalf("expected invalid project refusal, got %+v", badIdent)
	}

	// 6. format_results renders A2UI table card
	fmtResp, err := Run(ctx, bin, appsDir, Request{
		App:    "bigquery",
		Action: "format_results",
		Params: map[string]any{
			"title":           "Top Events",
			"columns":         []string{"event", "count"},
			"rows":            [][]any{{"page_view", 42}, {"click", 17}},
			"total_rows":      2,
			"bytes_processed": 2097152,
		},
	})
	if err != nil {
		t.Fatalf("bigquery format_results failed: %v", err)
	}
	if !fmtResp.OK || len(fmtResp.A2UICards) != 1 {
		t.Fatalf("expected OK format_results with 1 A2UI card, got %+v", fmtResp)
	}
	cardStr := string(fmtResp.A2UICards[0])
	if !strings.Contains(cardStr, `"table"`) || !strings.Contains(cardStr, `"page_view"`) || !strings.Contains(cardStr, `"42"`) {
		t.Fatalf("expected A2UI table card with formatted rows, got %s", cardStr)
	}
}

func TestRunSentryAppLiveAILANG(t *testing.T) {
	bin := resolvePinnedAilang(t)
	appsDir := filepath.Join("..", "..", "apps")
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	// 1. Describe action
	desc, err := Run(ctx, bin, appsDir, Request{App: "sentry", Action: "describe"})
	if err != nil {
		t.Fatalf("sentry describe failed: %v", err)
	}
	if !desc.OK || desc.App != "sentry" || len(desc.A2UICards) != 1 {
		t.Fatalf("unexpected sentry describe response: %+v", desc)
	}

	// 2. Valid triage_plan with limit clamping (99 -> 50)
	tp, err := Run(ctx, bin, appsDir, Request{
		App:    "sentry",
		Action: "triage_plan",
		Params: map[string]any{
			"org":     "sunholo",
			"project": "ailang-world-api",
			"level":   "fatal",
			"query":   "is:unresolved",
			"limit":   99,
		},
	})
	if err != nil {
		t.Fatalf("sentry triage_plan failed: %v", err)
	}
	if !tp.OK {
		t.Fatalf("expected valid triage_plan OK, got error: %s", tp.Error)
	}
	if tp.Chain == nil || tp.Chain.NextApp != "sentry/search_issues" || tp.Chain.Mode != "read" {
		t.Fatalf("expected chain to sentry/search_issues (read), got %+v", tp.Chain)
	}
	if got := tp.Plan["organizationSlug"]; got != "sunholo" {
		t.Fatalf("organizationSlug = %v, want sunholo", got)
	}
	if got := tp.Plan["projectSlugOrId"]; got != "ailang-world-api" {
		t.Fatalf("projectSlugOrId = %v, want ailang-world-api", got)
	}
	if got := tp.Plan["limit"]; got != float64(50) {
		t.Fatalf("limit = %v, want 50 (clamped)", got)
	}
	if got := tp.Plan["query"]; got != "level:fatal is:unresolved" {
		t.Fatalf("query = %v, want %q", got, "level:fatal is:unresolved")
	}
	if len(tp.A2UICards) != 1 || !strings.Contains(string(tp.A2UICards[0]), "Sentry Triage Plan") {
		t.Fatalf("expected Sentry Triage Plan A2UI card, got %+v", tp.A2UICards)
	}

	// Regression: list_issues is not in mcp.sentry.dev's tool list and must be refused.
	badTool, err := Run(ctx, bin, appsDir, Request{
		App:    "sentry",
		Action: "triage_plan",
		Params: map[string]any{"tool": "list_issues", "project": "ailang-world"},
	})
	if err != nil {
		t.Fatalf("sentry list_issues run error: %v", err)
	}
	if badTool.OK || !strings.Contains(badTool.Error, "disallowed Sentry tool") {
		t.Fatalf("expected disallowed Sentry tool refusal for list_issues, got %+v", badTool)
	}

	// 3. Invalid slugs and levels refused
	badSlugs := []string{"../escape", "org/proj", "-leading", "bad?query=1"}
	for _, slug := range badSlugs {
		resp, err := Run(ctx, bin, appsDir, Request{
			App:    "sentry",
			Action: "triage_plan",
			Params: map[string]any{"project": slug},
		})
		if err != nil {
			t.Fatalf("sentry bad slug %q run error: %v", slug, err)
		}
		if resp.OK {
			t.Fatalf("expected refusal for slug %q, got OK: %+v", slug, resp)
		}
	}

	badLevel, err := Run(ctx, bin, appsDir, Request{
		App:    "sentry",
		Action: "triage_plan",
		Params: map[string]any{"project": "ailang-world", "level": "critical"},
	})
	if err != nil {
		t.Fatalf("sentry bad level run error: %v", err)
	}
	if badLevel.OK || !strings.Contains(badLevel.Error, "severity level") {
		t.Fatalf("expected severity level refusal, got %+v", badLevel)
	}

	// 4. fix_brief builds confined-episode task brief + A2UI card
	fb, err := Run(ctx, bin, appsDir, Request{
		App:    "sentry",
		Action: "fix_brief",
		Params: map[string]any{
			"issue_id":      "WORLD-421",
			"project":       "ailang-world-api",
			"title":         "nil pointer dereference in HandleConnectorCall",
			"culprit":       "host/daemon/surface_app_connectors.go",
			"level":         "error",
			"count":         14,
			"stack_summary": "panic at surface_app_connectors.go:88",
		},
	})
	if err != nil {
		t.Fatalf("sentry fix_brief failed: %v", err)
	}
	if !fb.OK || len(fb.A2UICards) != 1 {
		t.Fatalf("expected valid fix_brief OK with 1 card, got %+v", fb)
	}
	brief, _ := fb.Plan["task_brief"].(string)
	if !strings.Contains(brief, "WORLD-421") || !strings.Contains(brief, "nil pointer dereference") {
		t.Fatalf("unexpected task_brief: %q", brief)
	}
	if !strings.Contains(string(fb.A2UICards[0]), "Fix Brief") {
		t.Fatalf("expected Fix Brief A2UI card, got %s", string(fb.A2UICards[0]))
	}
}

func TestRunEmailGcsDocsGitHubAppsLiveAILANG(t *testing.T) {
	bin := resolvePinnedAilang(t)
	appsDir := filepath.Join("..", "..", "apps")
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	// Email Archive
	emailPlan, err := Run(ctx, bin, appsDir, Request{
		App:    "email",
		Action: "search_plan",
		Params: map[string]any{"tool": "email_search", "query": "invoice renewal", "top": 99},
	})
	if err != nil {
		t.Fatalf("email search_plan failed: %v", err)
	}
	if !emailPlan.OK || emailPlan.Plan["top"] != float64(50) || emailPlan.Chain == nil || emailPlan.Chain.NextApp != "email/email_search" {
		t.Fatalf("unexpected email plan: %+v", emailPlan)
	}
	emailBad, err := Run(ctx, bin, appsDir, Request{
		App:    "email",
		Action: "search_plan",
		Params: map[string]any{"tool": "delete_message", "query": "test"},
	})
	if err != nil || emailBad.OK {
		t.Fatalf("expected email disallowed tool refusal, got err=%v resp=%+v", err, emailBad)
	}
	emailFmt, err := Run(ctx, bin, appsDir, Request{
		App:    "email",
		Action: "format_results",
		Params: map[string]any{
			"title": "Invoice Matches",
			"results": []map[string]any{
				{
					"date":       "2026-12-20",
					"from":       "Alice <alice@example.com>",
					"subject":    "Invoice renewal",
					"snippet":    "Attached renewal PDF.",
					"message_id": "msg-42",
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("email format_results failed: %v", err)
	}
	if !emailFmt.OK || emailFmt.Plan["items_shown"] != float64(1) || len(emailFmt.A2UICards) != 1 || !strings.Contains(string(emailFmt.A2UICards[0]), `"Snippet"`) || !strings.Contains(string(emailFmt.A2UICards[0]), `"msg-42"`) {
		t.Fatalf("unexpected email format_results response: %+v", emailFmt)
	}

	// Cloud Storage (GCS)
	gcsPlan, err := Run(ctx, bin, appsDir, Request{
		App:    "gcs",
		Action: "browse_plan",
		Params: map[string]any{"tool": "list_objects", "bucket": "my-reports-bucket", "object": "2026/q4/", "page_size": 500},
	})
	if err != nil {
		t.Fatalf("gcs browse_plan failed: %v", err)
	}
	if !gcsPlan.OK || gcsPlan.Plan["page_size"] != float64(200) || gcsPlan.Chain == nil || gcsPlan.Chain.NextApp != "gcs/list_objects" {
		t.Fatalf("unexpected gcs plan: %+v", gcsPlan)
	}
	gcsBad, err := Run(ctx, bin, appsDir, Request{
		App:    "gcs",
		Action: "browse_plan",
		Params: map[string]any{"tool": "read_object", "bucket": "my-reports-bucket", "object": "../secrets.json"},
	})
	if err != nil || gcsBad.OK {
		t.Fatalf("expected gcs traversal refusal, got err=%v resp=%+v", err, gcsBad)
	}

	// Gemini & Dev Docs
	docsPlan, err := Run(ctx, bin, appsDir, Request{
		App:    "docs",
		Action: "search_plan",
		Params: map[string]any{"tool": "gemini_search_docs", "query": "generateContent", "language": "python", "limit": 99},
	})
	if err != nil {
		t.Fatalf("docs search_plan failed: %v", err)
	}
	if !docsPlan.OK || docsPlan.Plan["limit"] != float64(20) || docsPlan.Chain == nil || docsPlan.Chain.NextApp != "docs/gemini_search_docs" {
		t.Fatalf("unexpected docs plan: %+v", docsPlan)
	}
	docsFmt, err := Run(ctx, bin, appsDir, Request{
		App:    "docs",
		Action: "format_results",
		Params: map[string]any{
			"tool":            "gemini_search_docs",
			"query":           "generateContent streaming",
			"language":        "python",
			"truth":           "CLAIMED",
			"request_sha256":  "sha256:req1111",
			"response_sha256": "sha256:resp2222",
			"hits": []map[string]any{
				{
					"title":    "Streaming responses",
					"chunk_id": "guides/text-generation.md#streaming",
					"url":      "https://ai.google.dev/gemini-api/docs/text-generation#streaming",
					"source":   "python-sdk",
					"language": "python",
					"snippet":  "Use `generate_content_stream` to receive chunks.\n\n```python\nfor c in stream:\n    print(c.text)\n```",
				},
				{
					"title":    "Unsafe link test",
					"chunk_id": "guides/xss.md#bad-url",
					"url":      "javascript:alert(1)",
					"source":   "gemini-api-guides",
					"snippet":  "Should not emit clickable javascript URL.",
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("docs format_results failed: %v", err)
	}
	if !docsFmt.OK || docsFmt.Plan["hits_shown"] != float64(2) || docsFmt.Plan["citations_count"] != float64(2) {
		t.Fatalf("unexpected docs format_results plan: %+v", docsFmt)
	}
	if !strings.Contains(docsFmt.SummaryMarkdown, "# Gemini Docs: generateContent streaming") ||
		!strings.Contains(docsFmt.SummaryMarkdown, "## 1. Streaming responses") ||
		!strings.Contains(docsFmt.SummaryMarkdown, "guides/text-generation.md#streaming") ||
		!strings.Contains(docsFmt.SummaryMarkdown, "https://ai.google.dev/gemini-api/docs/text-generation#streaming") ||
		!strings.Contains(docsFmt.SummaryMarkdown, "## Citations") ||
		!strings.Contains(docsFmt.SummaryMarkdown, "sha256:resp2222") {
		t.Fatalf("unexpected docs format_results markdown:\n%s", docsFmt.SummaryMarkdown)
	}
	if strings.Contains(docsFmt.SummaryMarkdown, "javascript:alert(1)") {
		t.Fatalf("docs format_results must strip unsafe javascript: URLs:\n%s", docsFmt.SummaryMarkdown)
	}

	docsGetFmt, err := Run(ctx, bin, appsDir, Request{
		App:    "docs",
		Action: "format_results",
		Params: map[string]any{
			"tool":     "gemini_get_doc",
			"chunk_id": "guides/retries.md#backoff-strategy",
			"doc": map[string]any{
				"title":    "Exponential Backoff",
				"chunk_id": "guides/retries.md#backoff-strategy",
				"url":      "https://ai.google.dev/gemini-api/docs/retries",
				"source":   "gemini-api-guides",
				"content":  "Retry transient 429 and 503 responses with jitter.",
			},
		},
	})
	if err != nil {
		t.Fatalf("docs gemini_get_doc format_results failed: %v", err)
	}
	if !docsGetFmt.OK || !strings.Contains(docsGetFmt.SummaryMarkdown, "# Exponential Backoff") ||
		!strings.Contains(docsGetFmt.SummaryMarkdown, "Retry transient 429 and 503 responses") ||
		!strings.Contains(docsGetFmt.SummaryMarkdown, "## Citations") {
		t.Fatalf("unexpected docs get_doc markdown:\n%s", docsGetFmt.SummaryMarkdown)
	}

	docsEmptyFmt, err := Run(ctx, bin, appsDir, Request{
		App:    "docs",
		Action: "format_results",
		Params: map[string]any{
			"tool":      "gemini_search_docs",
			"query":     "nonexistent_symbol",
			"hits":      []map[string]any{},
			"truncated": true,
		},
	})
	if err != nil {
		t.Fatalf("docs empty format_results failed: %v", err)
	}
	if !docsEmptyFmt.OK || docsEmptyFmt.Plan["hits_shown"] != float64(0) ||
		!strings.Contains(docsEmptyFmt.SummaryMarkdown, "No matching documentation chunks") ||
		!strings.Contains(docsEmptyFmt.SummaryMarkdown, "truncated") {
		t.Fatalf("unexpected docs empty/truncated markdown:\n%s", docsEmptyFmt.SummaryMarkdown)
	}

	// GitHub Triage
	ghPlan, err := Run(ctx, bin, appsDir, Request{
		App:    "github",
		Action: "triage_plan",
		Params: map[string]any{"tool": "list_issues", "owner": "sunholo-data", "repo": "ailang-world", "state": "open", "limit": 100},
	})
	if err != nil {
		t.Fatalf("github triage_plan failed: %v", err)
	}
	if !ghPlan.OK || ghPlan.Plan["limit"] != float64(50) || ghPlan.Chain == nil || ghPlan.Chain.NextApp != "github/list_issues" {
		t.Fatalf("unexpected github plan: %+v", ghPlan)
	}
	ghBad, err := Run(ctx, bin, appsDir, Request{
		App:    "github",
		Action: "triage_plan",
		Params: map[string]any{"tool": "merge_pull_request", "owner": "sunholo-data", "repo": "ailang-world"},
	})
	if err != nil || ghBad.OK {
		t.Fatalf("expected github mutation refusal, got err=%v resp=%+v", err, ghBad)
	}
	ghFmt, err := Run(ctx, bin, appsDir, Request{
		App:    "github",
		Action: "format_results",
		Params: map[string]any{
			"title": "Open Issues",
			"items": []map[string]any{
				{"number": 7, "state": "open", "title": "Hot reload AILANG apps", "author": "mark", "updated_at": "2026-12-26"},
			},
		},
	})
	if err != nil {
		t.Fatalf("github format_results failed: %v", err)
	}
	if !ghFmt.OK || ghFmt.Source != "disk" || ghFmt.SourceSHA256 == "" || len(ghFmt.A2UICards) != 1 || !strings.Contains(string(ghFmt.A2UICards[0]), "Hot reload AILANG apps") {
		t.Fatalf("unexpected github format_results response: %+v", ghFmt)
	}

	// Verify RunInDirs hot-reloads from first matching disk dir without daemon restart.
	overrideDir := t.TempDir()
	origBytes, err := os.ReadFile(filepath.Join(appsDir, "github", "app.ail"))
	if err != nil {
		t.Fatal(err)
	}
	edited := strings.Replace(string(origBytes), "GitHub Issues & Pull Requests", "Custom Hot-Reloaded GitHub Title", 1)
	if err := os.MkdirAll(filepath.Join(overrideDir, "github"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(overrideDir, "github", "app.ail"), []byte(edited), 0o600); err != nil {
		t.Fatal(err)
	}
	hotResp, err := RunInDirs(ctx, bin, []string{overrideDir, appsDir}, Request{
		App:    "github",
		Action: "format_results",
		Params: map[string]any{"items": []map[string]any{{"number": 1, "state": "open", "title": "Live edit"}}},
	})
	if err != nil {
		t.Fatalf("hot-reload RunInDirs failed: %v", err)
	}
	if !hotResp.OK || hotResp.Source != "disk" || hotResp.SourceSHA256 == ghFmt.SourceSHA256 || !strings.Contains(string(hotResp.A2UICards[0]), "Custom Hot-Reloaded GitHub Title") {
		t.Fatalf("hot-reload did not pick up modified app.ail: %+v", hotResp)
	}
}

func TestRunAnalyticsAppLiveAILANG(t *testing.T) {
	bin := resolvePinnedAilang(t)
	appsDir := filepath.Join("..", "..", "apps")
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	// 1. Describe action
	desc, err := Run(ctx, bin, appsDir, Request{App: "analytics", Action: "describe"})
	if err != nil {
		t.Fatalf("analytics describe failed: %v", err)
	}
	if !desc.OK || desc.App != "analytics" || len(desc.A2UICards) != 1 {
		t.Fatalf("unexpected analytics describe response: %+v", desc)
	}
	if desc.Plan["connector"] != "analytics" || desc.Plan["default_tool"] != "run_report" {
		t.Fatalf("unexpected analytics describe plan: %+v", desc.Plan)
	}

	// 2. Valid run_report plan with properties/ prefix stripping and limit clamping (5000 -> 1000)
	rp, err := Run(ctx, bin, appsDir, Request{
		App:    "analytics",
		Action: "report_plan",
		Params: map[string]any{
			"tool":        "run_report",
			"property_id": "properties/123456789",
			"start_date":  "30daysAgo",
			"end_date":    "today",
			"metrics":     []string{"activeUsers", "sessions"},
			"dimensions":  []string{"pagePath"},
			"limit":       5000,
		},
	})
	if err != nil {
		t.Fatalf("analytics report_plan failed: %v", err)
	}
	if !rp.OK {
		t.Fatalf("expected valid report_plan OK, got error: %s", rp.Error)
	}
	if rp.Plan["property_id"] != "123456789" {
		t.Fatalf("property_id = %v, want 123456789", rp.Plan["property_id"])
	}
	if rp.Plan["limit"] != float64(1000) {
		t.Fatalf("limit = %v, want 1000 (clamped)", rp.Plan["limit"])
	}
	if rp.Chain == nil || rp.Chain.NextApp != "analytics/run_report" || rp.Chain.Mode != "read" {
		t.Fatalf("expected chain to analytics/run_report (read), got %+v", rp.Chain)
	}
	if len(rp.A2UICards) != 1 || !strings.Contains(string(rp.A2UICards[0]), "Google Analytics (GA4) Plan") {
		t.Fatalf("expected GA4 Plan A2UI card, got %+v", rp.A2UICards)
	}

	// 3. Account summaries discovery requires no property_id or metrics
	acct, err := Run(ctx, bin, appsDir, Request{
		App:    "analytics",
		Action: "report_plan",
		Params: map[string]any{"tool": "get_account_summaries"},
	})
	if err != nil || !acct.OK || acct.Chain == nil || acct.Chain.NextApp != "analytics/get_account_summaries" {
		t.Fatalf("unexpected get_account_summaries plan: err=%v resp=%+v", err, acct)
	}

	// 4. Realtime report requires no date range and clamps limit 0 -> 100
	rt, err := Run(ctx, bin, appsDir, Request{
		App:    "analytics",
		Action: "report_plan",
		Params: map[string]any{
			"tool":        "run_realtime_report",
			"property_id": "401234567",
			"metrics":     "activeUsers",
			"dimensions":  "city",
			"limit":       0,
		},
	})
	if err != nil || !rt.OK || rt.Plan["limit"] != float64(100) || rt.Chain.NextApp != "analytics/run_realtime_report" {
		t.Fatalf("unexpected run_realtime_report plan: err=%v resp=%+v", err, rt)
	}

	// 5. Refusals: mutation tool, invalid property_id, invalid date, zero metrics, >10 metrics, >9 dimensions, unsafe identifier
	refusals := []struct {
		name   string
		params map[string]any
		want   string
	}{
		{"mutation tool", map[string]any{"tool": "delete_property", "property_id": "123456789"}, "disallowed Google Analytics tool"},
		{"bad property", map[string]any{"tool": "run_report", "property_id": "123;drop", "metrics": []string{"activeUsers"}}, "property_id"},
		{"bad date", map[string]any{"tool": "run_report", "property_id": "123456789", "start_date": "2026/01/01", "metrics": []string{"activeUsers"}}, "date range"},
		{"zero metrics", map[string]any{"tool": "run_report", "property_id": "123456789", "metrics": []string{}}, "between 1 and 10 metrics"},
		{"too many metrics", map[string]any{"tool": "run_report", "property_id": "123456789", "metrics": []string{"m1", "m2", "m3", "m4", "m5", "m6", "m7", "m8", "m9", "m10", "m11"}}, "between 1 and 10 metrics"},
		{"too many dims", map[string]any{"tool": "run_report", "property_id": "123456789", "metrics": []string{"activeUsers"}, "dimensions": []string{"d1", "d2", "d3", "d4", "d5", "d6", "d7", "d8", "d9", "d10"}}, "at most 9 dimensions"},
		{"bad metric ident", map[string]any{"tool": "run_report", "property_id": "123456789", "metrics": []string{"activeUsers;drop"}}, "metric identifier"},
		{"bad dim ident", map[string]any{"tool": "run_report", "property_id": "123456789", "metrics": []string{"activeUsers"}, "dimensions": []string{"../secret"}}, "dimension identifier"},
	}
	for _, tc := range refusals {
		resp, err := Run(ctx, bin, appsDir, Request{App: "analytics", Action: "report_plan", Params: tc.params})
		if err != nil {
			t.Fatalf("analytics refusal %q run error: %v", tc.name, err)
		}
		if resp.OK || !strings.Contains(resp.Error, tc.want) {
			t.Fatalf("analytics refusal %q: got OK=%v err=%q, want substring %q", tc.name, resp.OK, resp.Error, tc.want)
		}
	}

	// 6. format_results renders A2UI table card
	fmtResp, err := Run(ctx, bin, appsDir, Request{
		App:    "analytics",
		Action: "format_results",
		Params: map[string]any{
			"title":       "Top Pages (7d)",
			"property_id": "123456789",
			"columns":     []string{"pagePath", "activeUsers", "sessions"},
			"rows":        [][]any{{"/docs", 120, 145}, {"/pricing", 44, 52}},
			"total_rows":  2,
		},
	})
	if err != nil {
		t.Fatalf("analytics format_results failed: %v", err)
	}
	if !fmtResp.OK || len(fmtResp.A2UICards) != 1 {
		t.Fatalf("expected OK format_results with 1 A2UI card, got %+v", fmtResp)
	}
	cardStr := string(fmtResp.A2UICards[0])
	if !strings.Contains(cardStr, `"table"`) || !strings.Contains(cardStr, `"/docs"`) || !strings.Contains(cardStr, `"properties/123456789"`) {
		t.Fatalf("expected A2UI table card with GA4 rows, got %s", cardStr)
	}
}

func TestRunBlenderAppLiveAILANG(t *testing.T) {
	bin := resolvePinnedAilang(t)
	appsDir := filepath.Join("..", "..", "apps")
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	// 1. Describe action
	desc, err := Run(ctx, bin, appsDir, Request{App: "blender", Action: "describe"})
	if err != nil {
		t.Fatalf("blender describe failed: %v", err)
	}
	if !desc.OK || desc.App != "blender" || len(desc.A2UICards) != 1 {
		t.Fatalf("unexpected blender describe response: %+v", desc)
	}

	// 2. render_scene clamps oversized dimensions and samples and verifies output_name
	renderPlan, err := Run(ctx, bin, appsDir, Request{
		App:    "blender",
		Action: "scene_plan",
		Params: map[string]any{
			"tool":        "render_scene",
			"engine":      "CYCLES",
			"width":       8192,
			"height":      32,
			"samples":     500,
			"output_name": "Hero_Shot.PNG",
		},
	})
	if err != nil {
		t.Fatalf("blender render_scene plan failed: %v", err)
	}
	if !renderPlan.OK || renderPlan.Plan["width"] != float64(2048) || renderPlan.Plan["height"] != float64(64) ||
		renderPlan.Plan["samples"] != float64(128) || renderPlan.Plan["output_name"] != "hero_shot.png" ||
		renderPlan.Chain == nil || renderPlan.Chain.NextApp != "blender/render_scene" {
		t.Fatalf("unexpected blender render_scene plan: %+v", renderPlan)
	}

	// 3. export_glb happy path with object_name
	glbPlan, err := Run(ctx, bin, appsDir, Request{
		App:    "blender",
		Action: "scene_plan",
		Params: map[string]any{
			"tool":        "export_glb",
			"object_name": "Hero_Mesh",
			"output_name": "hero_mesh.glb",
		},
	})
	if err != nil || !glbPlan.OK || glbPlan.Plan["output_name"] != "hero_mesh.glb" || glbPlan.Chain.NextApp != "blender/export_glb" {
		t.Fatalf("unexpected export_glb plan: err=%v resp=%+v", err, glbPlan)
	}

	// 4. get_viewport_screenshot clamps max_size
	vpPlan, err := Run(ctx, bin, appsDir, Request{
		App:    "blender",
		Action: "scene_plan",
		Params: map[string]any{
			"tool":     "get_viewport_screenshot",
			"max_size": 4096,
		},
	})
	if err != nil || !vpPlan.OK || vpPlan.Plan["max_size"] != float64(1600) {
		t.Fatalf("unexpected viewport plan: err=%v resp=%+v", err, vpPlan)
	}

	// 5. Refusals: arbitrary Python execution, network download, traversal/bad extension, bad engine, bad object_name
	refusals := []struct {
		name   string
		params map[string]any
		want   string
	}{
		{"python exec", map[string]any{"tool": "execute_blender_code"}, "disallowed Blender tool"},
		{"network download", map[string]any{"tool": "download_sketchfab_model"}, "disallowed Blender tool"},
		{"missing object_name", map[string]any{"tool": "get_object_info"}, "object_name"},
		{"shell object_name", map[string]any{"tool": "get_object_info", "object_name": "Cube;import os"}, "object_name"},
		{"bad engine", map[string]any{"tool": "render_scene", "engine": "SHELL", "output_name": "render.png"}, "render engine"},
		{"render glb mismatch", map[string]any{"tool": "render_scene", "output_name": "render.glb"}, "invalid render output_name"},
		{"export png mismatch", map[string]any{"tool": "export_glb", "output_name": "scene.png"}, "invalid GLB export output_name"},
		{"traversal output", map[string]any{"tool": "export_glb", "output_name": "../escape.glb"}, "invalid GLB export output_name"},
		{"python script output", map[string]any{"tool": "render_scene", "output_name": "evil.py"}, "invalid render output_name"},
	}
	for _, tc := range refusals {
		resp, err := Run(ctx, bin, appsDir, Request{App: "blender", Action: "scene_plan", Params: tc.params})
		if err != nil {
			t.Fatalf("blender refusal %q run error: %v", tc.name, err)
		}
		if resp.OK || !strings.Contains(resp.Error, tc.want) {
			t.Fatalf("blender refusal %q: got OK=%v err=%q, want substring %q", tc.name, resp.OK, resp.Error, tc.want)
		}
	}

	// 6. format_results renders A2UI table card for scene objects
	fmtResp, err := Run(ctx, bin, appsDir, Request{
		App:    "blender",
		Action: "format_results",
		Params: map[string]any{
			"title": "Active Blender Scene",
			"tool":  "get_scene_info",
			"items": []map[string]any{
				{"name": "Camera", "type": "CAMERA", "material": "-", "location": "[7.3, -6.9, 4.9]"},
				{"name": "Hero_Mesh", "type": "MESH", "material": "Brushed_Steel", "location": "[0, 0, 1]"},
			},
		},
	})
	if err != nil {
		t.Fatalf("blender format_results failed: %v", err)
	}
	if !fmtResp.OK || len(fmtResp.A2UICards) != 1 {
		t.Fatalf("expected OK format_results with 1 A2UI card, got %+v", fmtResp)
	}
	cardStr := string(fmtResp.A2UICards[0])
	if !strings.Contains(cardStr, `"Hero_Mesh"`) || !strings.Contains(cardStr, `"Brushed_Steel"`) {
		t.Fatalf("expected A2UI table card with Blender objects, got %s", cardStr)
	}
}
