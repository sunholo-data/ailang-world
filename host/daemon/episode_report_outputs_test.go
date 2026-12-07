package daemon

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/appmanifest"
	"github.com/sunholo-data/ailang-world/host/appregistry"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
)

func TestEpisodeReportSchemaV1AndNonAppOmitsAppAndOutputs(t *testing.T) {
	s := seedTwoEpisodes(t)
	rec := requestRecorder(t, s.d, http.MethodGet, "/v1/episodes/ep-a/report", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", rec.Code, rec.Body)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["schema"] != EpisodeReportV1 {
		t.Fatalf("schema = %v, want %q", body["schema"], EpisodeReportV1)
	}
	if _, has := body["app"]; has {
		t.Fatalf("non-app episode unexpectedly included app: %v", body["app"])
	}
	if _, has := body["outputs"]; has {
		t.Fatalf("non-app episode unexpectedly included outputs: %v", body["outputs"])
	}
}

func TestEpisodeReportAppAndOutputsWithChecks(t *testing.T) {
	s := newReportSeed(t)
	ctx := boundedTestContext(t)
	const ep = "ep-app-1"

	// Publish a valid app manifest with declared outputs.
	appJSON := []byte(`{
		"schema": "world/app/v1",
		"name": "docparse-convert",
		"title": "Convert documents",
		"summary": "Convert documents to Markdown and verify them",
		"preset": {
			"agent": "claude",
			"launch": { "mode": "headless", "deadline_s": 3600 },
			"ttl_s": 14400,
			"grants": [
				{ "effect": "Workspace.Read", "scope": "worktree", "budget": 100 }
			],
			"checks": [
				{ "name": "ailang-test", "argv": ["ailang", "test"], "timeout_s": 900 },
				{ "name": "lint-check", "argv": ["ailang", "check"], "timeout_s": 60 }
			]
		},
		"outputs": [
			{ "kind": "file", "glob": "out/**/*.md", "check": "ailang-test" },
			{ "kind": "file", "glob": "reports/*.json", "check": "lint-check" },
			{ "kind": "file", "glob": "notes/*.txt" }
		]
	}`)
	manifestObj, _, err := appregistry.ManifestObject(appJSON)
	if err != nil {
		t.Fatalf("ManifestObject: %v", err)
	}
	rev := appregistry.Revision{
		Schema:   appregistry.RegistryName,
		Revision: 1,
		Apps: []appregistry.Entry{{
			Name:        "docparse-convert",
			Version:     1,
			Manifest:    manifestObj.Hash.String(),
			Transitions: []string{},
			PublishedAt: "2026-12-01T10:00:00Z",
		}},
	}
	if _, err := appregistry.Publish(ctx, s.d.store, hashref.HashRef{}, rev, &manifestObj); err != nil {
		t.Fatalf("Publish: %v", err)
	}

	// Mint episode start carrying the pinned app in preset bytes.
	presetBytes := mustMarshal(t, map[string]any{
		"schema": "world/launch-preset/v1",
		"app": map[string]any{
			"name":     "docparse-convert",
			"version":  1,
			"manifest": manifestObj.Hash.String(),
		},
	})
	cred, err := store.OpenCredentials(s.d.credentialsPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := cred.MintSessionWithStart(ctx, store.SessionRow{
		CredentialID: "cred-app-1", EpisodeID: ep, GrantsJSON: "[]", ExpiresAt: 2_000_000_000, CreatedAt: 1,
	}, &store.EpisodeStart{
		Schema:    "world/episode-start/v1",
		Episode:   ep,
		StartedAt: "2026-12-01T10:05:00Z",
		Preset:    store.StartPreset{Name: "docparse-convert", Bytes: string(presetBytes)},
		Repo:      "/repo/docparse",
		Base:      store.StartBase{Branch: "main", SHA: strings.Repeat("a", 40)},
		Branch:    "trial/" + ep,
		Agent:     "claude",
		Model:     "opus",
		TTLS:      3600,
	}); err != nil {
		t.Fatal(err)
	}
	_ = cred.Close()

	// Set up a real worktree under workspace.root and an outside secret directory.
	tmp := t.TempDir()
	wsRoot := filepath.Join(tmp, "ws")
	outside := filepath.Join(tmp, "outside")
	epDir := filepath.Join(wsRoot, ep)
	for _, dir := range []string{
		filepath.Join(epDir, "out", "sub"),
		filepath.Join(epDir, "reports"),
		filepath.Join(epDir, "notes"),
		filepath.Join(epDir, ".git"),
		outside,
	} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	canonWS, err := filepath.EvalSymlinks(wsRoot)
	if err != nil {
		t.Fatal(err)
	}
	s.d.workspace = &workspaceTools{root: canonWS}

	writeFile := func(p, content string) string {
		t.Helper()
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256([]byte(content))
		return hex.EncodeToString(sum[:])
	}
	shaA := writeFile(filepath.Join(epDir, "out", "sub", "a.md"), "# Nested A\n")
	shaB := writeFile(filepath.Join(epDir, "out", "b.md"), "# Top B\n")
	shaRep := writeFile(filepath.Join(epDir, "reports", "summary.json"), `{"ok":true}`)
	shaNote := writeFile(filepath.Join(epDir, "notes", "info.txt"), "plain note")
	_ = writeFile(filepath.Join(epDir, "other.md"), "unmatched")
	_ = writeFile(filepath.Join(epDir, ".git", "leak.md"), "git internal")
	secretFile := filepath.Join(outside, "secret.md")
	_ = writeFile(secretFile, "outside secret")

	// Symlink file and symlink directory pointing outside worktree: must be skipped.
	if err := os.Symlink(secretFile, filepath.Join(epDir, "out", "escape.md")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(epDir, "out", "linkdir")); err != nil {
		t.Fatal(err)
	}

	// Before finish: checks must report "not_run" (never "passed").
	rec := requestRecorder(t, s.d, http.MethodGet, "/v1/episodes/"+ep+"/report", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("pre-finish status = %d, body=%s", rec.Code, rec.Body)
	}
	var preRep EpisodeReport
	if err := json.Unmarshal(rec.Body.Bytes(), &preRep); err != nil {
		t.Fatal(err)
	}
	if preRep.Schema != EpisodeReportV1 {
		t.Fatalf("schema = %q, want %q", preRep.Schema, EpisodeReportV1)
	}
	wantApp := &ReportApp{Name: "docparse-convert", Version: 1, Manifest: manifestObj.Hash.String()}
	if !reflect.DeepEqual(preRep.App, wantApp) {
		t.Fatalf("app = %+v, want %+v", preRep.App, wantApp)
	}
	wantPreOutputs := []ReportOutput{
		{Path: "notes/info.txt", SHA256: shaNote, Bytes: int64(len("plain note"))},
		{Path: "out/b.md", SHA256: shaB, Bytes: int64(len("# Top B\n")), Check: "ailang-test", CheckResult: "not_run"},
		{Path: "out/sub/a.md", SHA256: shaA, Bytes: int64(len("# Nested A\n")), Check: "ailang-test", CheckResult: "not_run"},
		{Path: "reports/summary.json", SHA256: shaRep, Bytes: int64(len(`{"ok":true}`)), Check: "lint-check", CheckResult: "not_run"},
	}
	if !reflect.DeepEqual(preRep.Outputs, wantPreOutputs) {
		t.Fatalf("pre-finish outputs:\n got %+v\nwant %+v", preRep.Outputs, wantPreOutputs)
	}

	// Record finish check outcomes (ailang-test PASS, lint-check FAIL) + finish record.
	passObj := reportObject(taskOutcomeV1, mustMarshal(t, map[string]any{
		"episodeId": ep, "task": "ailang-test", "label": "episode-finish",
		"outcome": map[string]any{"class": "PASS"},
	}))
	failObj := reportObject(taskOutcomeV1, mustMarshal(t, map[string]any{
		"episodeId": ep, "task": "lint-check", "label": "episode-finish",
		"outcome": map[string]any{"class": "FAIL"},
	}))
	for _, obj := range []store.Object{passObj, failObj} {
		if err := s.d.store.PutObject(ctx, obj); err != nil {
			t.Fatal(err)
		}
	}
	finishObj := reportObject(EpisodeFinishV1, mustMarshal(t, EpisodeFinish{
		Episode: ep, Branch: "trial/" + ep, Base: strings.Repeat("a", 40),
		Commit: strings.Repeat("b", 40), Outcome: "done",
		Checks: []string{passObj.Hash.String(), failObj.Hash.String()},
	}))
	if err := s.d.store.PutObject(ctx, finishObj); err != nil {
		t.Fatal(err)
	}
	if err := s.d.store.CompareAndSetRegistryHead(ctx, finishHead(ep), hashref.HashRef{}, finishObj.Hash); err != nil {
		t.Fatal(err)
	}

	rec = requestRecorder(t, s.d, http.MethodGet, "/v1/episodes/"+ep+"/report", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("post-finish status = %d, body=%s", rec.Code, rec.Body)
	}
	var postRep EpisodeReport
	if err := json.Unmarshal(rec.Body.Bytes(), &postRep); err != nil {
		t.Fatal(err)
	}
	wantPostOutputs := []ReportOutput{
		{Path: "notes/info.txt", SHA256: shaNote, Bytes: int64(len("plain note"))},
		{Path: "out/b.md", SHA256: shaB, Bytes: int64(len("# Top B\n")), Check: "ailang-test", CheckResult: "passed"},
		{Path: "out/sub/a.md", SHA256: shaA, Bytes: int64(len("# Nested A\n")), Check: "ailang-test", CheckResult: "passed"},
		{Path: "reports/summary.json", SHA256: shaRep, Bytes: int64(len(`{"ok":true}`)), Check: "lint-check", CheckResult: "failed"},
	}
	if !reflect.DeepEqual(postRep.Outputs, wantPostOutputs) {
		t.Fatalf("post-finish outputs:\n got %+v\nwant %+v", postRep.Outputs, wantPostOutputs)
	}
}

func TestEpisodeReportOutputsCaps(t *testing.T) {
	savedFiles, savedBytes := reportOutputMaxFiles, reportOutputMaxBytes
	reportOutputMaxFiles, reportOutputMaxBytes = 2, 10
	t.Cleanup(func() {
		reportOutputMaxFiles, reportOutputMaxBytes = savedFiles, savedBytes
	})

	dir := t.TempDir()
	canon, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(canon, "a.md"), []byte("12345"), 0o600)
	_ = os.WriteFile(filepath.Join(canon, "b.md"), []byte("12345678901"), 0o600) // > 10 bytes: skipped
	_ = os.WriteFile(filepath.Join(canon, "c.md"), []byte("ok"), 0o600)
	_ = os.WriteFile(filepath.Join(canon, "d.md"), []byte("extra"), 0o600) // past 2-file cap

	got := resolveAppOutputs(boundedTestContext(t), canon, []appmanifest.Output{{Kind: "file", Glob: "*.md"}}, nil)
	if len(got) != 2 {
		t.Fatalf("got %d outputs (%+v), want 2", len(got), got)
	}
	if got[0].Path != "a.md" || got[1].Path != "c.md" {
		t.Fatalf("got paths [%s, %s], want [a.md, c.md]", got[0].Path, got[1].Path)
	}
}

func TestMatchOutputGlob(t *testing.T) {
	cases := []struct {
		pattern string
		rel     string
		want    bool
	}{
		{"out/**/*.md", "out/a.md", true},
		{"out/**/*.md", "out/sub/a.md", true},
		{"out/**/*.md", "out/sub/deep/a.md", true},
		{"out/**/*.md", "out/sub/a.txt", false},
		{"out/**/*.md", "other/a.md", false},
		{"**/*.md", "a.md", true},
		{"**/*.md", "a/b/c.md", true},
		{"reports/*.json", "reports/r.json", true},
		{"reports/*.json", "reports/sub/r.json", false},
		{"out/**", "out/x", true},
		{"out/**", "out/x/y/z", true},
		{"", "a.md", false},
	}
	for _, tc := range cases {
		if got := matchOutputGlob(tc.pattern, tc.rel); got != tc.want {
			t.Errorf("matchOutputGlob(%q, %q) = %v, want %v", tc.pattern, tc.rel, got, tc.want)
		}
	}
}

func TestEpisodeReportCostAndRendering(t *testing.T) {
	s := seedTwoEpisodes(t)
	ctx := boundedTestContext(t)

	// 1. Episode with no outcome cost: JSON omits "cost" and text omits "cost:".
	rec := requestRecorder(t, s.d, http.MethodGet, "/v1/episodes/ep-a/report", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", rec.Code, rec.Body)
	}
	var rawNoCost map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &rawNoCost); err != nil {
		t.Fatal(err)
	}
	if _, has := rawNoCost["cost"]; has {
		t.Fatalf("report without cost unexpectedly included cost: %v", rawNoCost["cost"])
	}
	var repNoCost EpisodeReport
	if err := json.Unmarshal(rec.Body.Bytes(), &repNoCost); err != nil {
		t.Fatal(err)
	}
	var textNoCost bytes.Buffer
	WriteEpisodeReportText(&textNoCost, repNoCost)
	if strings.Contains(textNoCost.String(), "cost:") {
		t.Fatalf("text report without cost unexpectedly printed cost line:\n%s", textNoCost.String())
	}

	// 2. Commit a world/task-outcome/v1 with cost for ep-a, plus another episode's cost (must be ignored).
	costA1 := reportObject(taskOutcomeV1, mustMarshal(t, map[string]any{
		"episodeId": "ep-a",
		"task":      "ple-task-1",
		"label":     "ple-run",
		"outcome":   map[string]any{"class": "PASS"},
		"cost": map[string]any{
			"tokens_in":        12000,
			"tokens_out":       4500,
			"tokens_cached":    3000,
			"model_calls":      12,
			"list_price_usd":   0.1234,
			"billed_usd":       0.05,
			"billing_source":   "metered",
			"grading_cost_usd": 0.01,
		},
	}))
	otherEp := reportObject(taskOutcomeV1, mustMarshal(t, map[string]any{
		"episodeId": "ep-b",
		"task":      "other-task",
		"label":     "ple-run",
		"outcome":   map[string]any{"class": "PASS"},
		"cost": map[string]any{
			"tokens_in":      99999,
			"billed_usd":     9.99,
			"billing_source": "flat-rate",
		},
	}))
	for _, obj := range []store.Object{costA1, otherEp} {
		if err := s.d.store.PutObject(ctx, obj); err != nil {
			t.Fatal(err)
		}
	}

	// Also reference costA1 in ep-a's EpisodeFinish.Checks to prove deduplication (no double-counting).
	finishObj := reportObject(EpisodeFinishV1, mustMarshal(t, EpisodeFinish{
		Episode: "ep-a", Branch: "trial/ep-a", Base: strings.Repeat("a", 40),
		Commit: strings.Repeat("b", 40), Outcome: "done",
		Checks: []string{costA1.Hash.String()},
	}))
	if err := s.d.store.PutObject(ctx, finishObj); err != nil {
		t.Fatal(err)
	}
	if err := s.d.store.CompareAndSetRegistryHead(ctx, finishHead("ep-a"), hashref.HashRef{}, finishObj.Hash); err != nil {
		t.Fatal(err)
	}

	rec = requestRecorder(t, s.d, http.MethodGet, "/v1/episodes/ep-a/report", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", rec.Code, rec.Body)
	}
	var repWithCost EpisodeReport
	if err := json.Unmarshal(rec.Body.Bytes(), &repWithCost); err != nil {
		t.Fatal(err)
	}
	wantGrading := 0.01
	wantCost := &OutcomeCost{
		TokensIn:       12000,
		TokensOut:      4500,
		TokensCached:   3000,
		ModelCalls:     12,
		ListPriceUSD:   0.1234,
		BilledUSD:      0.05,
		BillingSource:  "metered",
		GradingCostUSD: &wantGrading,
	}
	if !reflect.DeepEqual(repWithCost.Cost, wantCost) {
		t.Fatalf("report cost = %+v, want %+v", repWithCost.Cost, wantCost)
	}

	var textWithCost bytes.Buffer
	WriteEpisodeReportText(&textWithCost, repWithCost)
	wantLine := "cost: tokens 12000 in / 3000 cached / 4500 out, 12 calls, list $0.1234, billed $0.0500 (metered), grading $0.0100"
	if !strings.Contains(textWithCost.String(), wantLine) {
		t.Fatalf("text report missing expected cost line %q:\n%s", wantLine, textWithCost.String())
	}

	// 3. Second distinct outcome for ep-a with differing billing_source aggregates and marks source "unknown".
	costA2 := reportObject(taskOutcomeV1, mustMarshal(t, map[string]any{
		"episodeId": "ep-a",
		"task":      "ple-task-2",
		"label":     "ple-run",
		"outcome":   map[string]any{"class": "PASS"},
		"cost": map[string]any{
			"tokens_in":        8000,
			"tokens_out":       1500,
			"tokens_cached":    1000,
			"model_calls":      4,
			"list_price_usd":   0.05,
			"billed_usd":       0.0,
			"billing_source":   "flat-rate",
			"grading_cost_usd": 0.005,
		},
	}))
	if err := s.d.store.PutObject(ctx, costA2); err != nil {
		t.Fatal(err)
	}
	rec = requestRecorder(t, s.d, http.MethodGet, "/v1/episodes/ep-a/report", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", rec.Code, rec.Body)
	}
	var repAgg EpisodeReport
	if err := json.Unmarshal(rec.Body.Bytes(), &repAgg); err != nil {
		t.Fatal(err)
	}
	if repAgg.Cost == nil || repAgg.Cost.TokensIn != 20000 || repAgg.Cost.TokensOut != 6000 ||
		repAgg.Cost.TokensCached != 4000 || repAgg.Cost.ModelCalls != 16 ||
		math.Abs(repAgg.Cost.ListPriceUSD-0.1734) > 1e-9 ||
		math.Abs(repAgg.Cost.BilledUSD-0.05) > 1e-9 ||
		repAgg.Cost.GradingCostUSD == nil || math.Abs(*repAgg.Cost.GradingCostUSD-0.015) > 1e-9 ||
		repAgg.Cost.BillingSource != "unknown" {
		t.Fatalf("aggregated cost = %+v", repAgg.Cost)
	}

	// 4. Empty billing_source renders without empty parentheses; omitted grading_cost_usd renders as "grading unmeasured".
	gotEmptySrc := costLine(OutcomeCost{TokensIn: 100, TokensOut: 50, ModelCalls: 1, ListPriceUSD: 0.001, BilledUSD: 0.001})
	if strings.Contains(gotEmptySrc, "()") || !strings.Contains(gotEmptySrc, "billed $0.0010,") || !strings.Contains(gotEmptySrc, "grading unmeasured") {
		t.Fatalf("costLine with empty billing_source = %q", gotEmptySrc)
	}
}
