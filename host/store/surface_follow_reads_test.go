package store

import (
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Row 220 M3: keyset pages read every row, and the start projection never
// carries preset bytes, paths, the remote or checks.
func TestOverlayReadsPageEveryRow(t *testing.T) {
	path := filepath.Join(t.TempDir(), CredentialsFileName)
	w, err := OpenCredentials(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = w.Close() }()
	ctx := boundedTestContext(t)
	const n = MaxOverlayPage + 7
	for i := 0; i < n; i++ {
		ep := fmt.Sprintf("e%04d", i)
		row := SessionRow{CredentialID: fmt.Sprintf("c%04d", i), EpisodeID: ep, GrantsJSON: "[]", ExpiresAt: 100, CreatedAt: int64(i / 3)}
		start := &EpisodeStart{Schema: "world/episode-start/v1", Episode: ep, StartedAt: "2026-10-29T12:00:00Z",
			Preset: StartPreset{Name: "p", Path: "/home/operator/presets/p.json", SHA256: "sha256:x", Bytes: `{"secret":"preset-bytes"}`},
			Repo:   "/home/operator/dev/world", Remote: StartRemote{Name: "origin", URL: "https://operator:tok@example.invalid/r.git"},
			Base: StartBase{Branch: "dev", SHA: strings.Repeat("a", 40)}, Branch: "trial/" + ep, Agent: "claude", Model: "opus",
			Task:   &StartTask{Path: "/home/operator/task.md", SHA256: "sha256:t", Title: "Task " + ep},
			Checks: []StartCheck{{Name: "go", Argv: []string{"go", "test"}, Cwd: "/home/operator/dev/world"}}, TTLS: 3600}
		if i == 0 {
			start.Resumes = []EpisodeResume{{CredentialID: "r", ResumedFrom: "c0000", ResumedAt: "2026-10-29T13:00:00Z", TTLS: 60}}
		}
		if err := w.MintSessionWithStart(ctx, row, start); err != nil {
			t.Fatal(err)
		}
	}
	ro, err := OpenCredentialsReadOnly(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ro.Close() }()

	var sessions []SessionRow
	var cursor SessionCursor
	pages := 0
	for {
		page, next, err := ro.ListSessionsAfter(ctx, cursor, 0)
		if err != nil {
			t.Fatal(err)
		}
		pages++
		sessions = append(sessions, page...)
		cursor = next
		if len(page) < MaxOverlayPage {
			break
		}
	}
	all, err := ro.ListSessions(ctx, "", MaxListSessions)
	if err != nil {
		t.Fatal(err)
	}
	if len(sessions) != n || pages != 2 || !reflect.DeepEqual(sessions[:len(all)], all) {
		t.Fatalf("paged %d rows in %d pages", len(sessions), pages)
	}
	seen := map[string]bool{}
	for _, s := range sessions {
		if seen[s.CredentialID] {
			t.Fatalf("row %s read twice across equal created_at", s.CredentialID)
		}
		seen[s.CredentialID] = true
	}

	var starts []EpisodeStartSummary
	after := ""
	for {
		page, err := ro.ListEpisodeStartSummaries(ctx, after, 0)
		if err != nil {
			t.Fatal(err)
		}
		starts = append(starts, page...)
		if len(page) < MaxOverlayPage {
			break
		}
		after = page[len(page)-1].Episode
	}
	if len(starts) != n {
		t.Fatalf("starts %d, want %d", len(starts), n)
	}
	want := EpisodeStartSummary{Episode: "e0000", StartedAt: "2026-10-29T12:00:00Z", Repo: "/home/operator/dev/world",
		BaseSHA: strings.Repeat("a", 40), Branch: "trial/e0000", Agent: "claude", Model: "opus", TaskTitle: "Task e0000", TTLS: 3600,
		Resumes: []EpisodeResume{{CredentialID: "r", ResumedFrom: "c0000", ResumedAt: "2026-10-29T13:00:00Z", TTLS: 60}}}
	if !reflect.DeepEqual(starts[0], want) {
		t.Fatalf("summary\n got %+v\nwant %+v", starts[0], want)
	}
	text := fmt.Sprintf("%+v", starts)
	for _, secret := range []string{"preset-bytes", "presets/p.json", "operator:tok", "example.invalid", "task.md", "go test"} {
		if strings.Contains(text, secret) {
			t.Fatalf("summary carries %q", secret)
		}
	}
}

func TestOverlayStartReadOnOlderStore(t *testing.T) {
	path := filepath.Join(t.TempDir(), CredentialsFileName)
	db := rawDB(t, path)
	if _, err := db.Exec(canonicalCredentialsDDL); err != nil {
		t.Fatal(err)
	}
	setPositiveFixtureVersion(t, db, 2)
	_ = db.Close()
	ro, err := OpenCredentialsReadOnly(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ro.Close() }()
	if got, err := ro.ListEpisodeStartSummaries(boundedTestContext(t), "", 0); err != nil || got != nil {
		t.Fatalf("%v %v", got, err)
	}
	if _, err := ro.ListEpisodeStartSummaries(nil, "", 0); err == nil {
		t.Fatal("no deadline accepted")
	}
}

func TestSurfaceFollowReadsAppPin(t *testing.T) {
	path := filepath.Join(t.TempDir(), CredentialsFileName)
	w, err := OpenCredentials(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = w.Close() }()
	ctx := boundedTestContext(t)

	cases := []struct {
		ep       string
		bytes    string
		wantName string
		wantVer  int64
	}{
		{ep: "ep-app", bytes: `{"schema":"world/launch-preset/v1","app":{"name":"docparse-convert","version":3,"manifest":"sha256:abc"},"secret":"never-leak"}`, wantName: "docparse-convert", wantVer: 3},
		{ep: "ep-bad-ver", bytes: `{"app":{"name":"docparse-convert","version":0}}`, wantName: "", wantVer: 0},
		{ep: "ep-no-app", bytes: `{"schema":"world/launch-preset/v1"}`, wantName: "", wantVer: 0},
		{ep: "ep-not-json", bytes: `not-json`, wantName: "", wantVer: 0},
	}
	for i, tc := range cases {
		row := SessionRow{CredentialID: fmt.Sprintf("cred-%d", i), EpisodeID: tc.ep, GrantsJSON: "[]", ExpiresAt: 200, CreatedAt: int64(i + 1)}
		start := &EpisodeStart{
			Schema: "world/episode-start/v1", Episode: tc.ep, StartedAt: "2026-12-01T10:00:00Z",
			Preset: StartPreset{Name: "p", Bytes: tc.bytes},
			Repo:   "/repo/docparse", Base: StartBase{Branch: "main", SHA: strings.Repeat("b", 40)},
			Branch: "trial/" + tc.ep, Agent: "claude", Model: "opus", TTLS: 3600,
		}
		if err := w.MintSessionWithStart(ctx, row, start); err != nil {
			t.Fatalf("%s: %v", tc.ep, err)
		}
	}

	ro, err := OpenCredentialsReadOnly(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ro.Close() }()
	got, err := ro.ListEpisodeStartSummaries(ctx, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	byEp := map[string]EpisodeStartSummary{}
	for _, s := range got {
		byEp[s.Episode] = s
	}
	for _, tc := range cases {
		s, ok := byEp[tc.ep]
		if !ok {
			t.Fatalf("missing episode %s", tc.ep)
		}
		if s.AppName != tc.wantName || s.AppVersion != tc.wantVer {
			t.Errorf("%s: got app (%q, %d), want (%q, %d)", tc.ep, s.AppName, s.AppVersion, tc.wantName, tc.wantVer)
		}
	}
	if strings.Contains(fmt.Sprintf("%+v", got), "never-leak") {
		t.Fatal("summary leaked preset bytes")
	}
}

func TestEpisodeStartSummaryLastRunReasons(t *testing.T) {
	path := filepath.Join(t.TempDir(), CredentialsFileName)
	w, err := OpenCredentials(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = w.Close() }()
	ctx := boundedTestContext(t)
	wantFailed := map[string]bool{"exit": false, "canceled": true, "timeout": true, "signal": true, "error": true, "incomplete": true}
	for reason := range wantFailed {
		row := SessionRow{CredentialID: reason, EpisodeID: reason, GrantsJSON: "[]", ExpiresAt: 200, CreatedAt: 1}
		start := &EpisodeStart{Schema: "world/episode-start/v1", Episode: reason, Launches: []EpisodeLaunch{
			{EndedAt: "2026-12-22T10:00:00Z", Exit: 0, FinishReason: reason},
		}}
		if err := w.MintSessionWithStart(ctx, row, start); err != nil {
			t.Fatal(err)
		}
	}
	got, err := w.ListEpisodeStartSummaries(ctx, "", 0)
	if err != nil || len(got) != len(wantFailed) {
		t.Fatalf("%d summaries, err %v", len(got), err)
	}
	for _, s := range got {
		if s.RunEndedAt.IsZero() || s.RunFailed != wantFailed[s.Episode] {
			t.Errorf("reason %q: ended=%v failed=%v, want an end and failed=%v", s.Episode, s.RunEndedAt, s.RunFailed, wantFailed[s.Episode])
		}
	}
}

func TestListRecentEpisodeStartsOrderingAndLimit(t *testing.T) {
	path := filepath.Join(t.TempDir(), CredentialsFileName)
	w, err := OpenCredentials(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = w.Close() }()
	ctx := boundedTestContext(t)

	for i, ts := range []string{"2026-12-26T20:00:00Z", "2026-12-26T22:00:00Z", "2026-12-26T21:00:00Z"} {
		ep := fmt.Sprintf("ep-%d", i)
		row := SessionRow{CredentialID: fmt.Sprintf("cred-%d", i), EpisodeID: ep, GrantsJSON: "[]", ExpiresAt: 200, CreatedAt: int64(i + 1)}
		start := &EpisodeStart{
			Schema:    "world/episode-start/v1",
			Episode:   ep,
			StartedAt: ts,
			Preset:    StartPreset{Name: "ailang-world"},
			Agent:     "claude",
			Task:      &StartTask{Title: "Task " + ep, SHA256: "sha256:1111"},
		}
		if err := w.MintSessionWithStart(ctx, row, start); err != nil {
			t.Fatal(err)
		}
	}

	got, err := w.ListRecentEpisodeStarts(ctx, 2)
	if err != nil {
		t.Fatalf("ListRecentEpisodeStarts: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d rows, want 2", len(got))
	}
	if got[0].Episode != "ep-1" || got[1].Episode != "ep-2" {
		t.Fatalf("unexpected order: %q, %q (want ep-1, ep-2)", got[0].Episode, got[1].Episode)
	}
}
