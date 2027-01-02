package daemon

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/surface"
	"github.com/sunholo-data/ailang-world/host/worktree"
)

func TestSurfaceApprovalEvidenceEndpointAndAntiTOCTOU(t *testing.T) {
	cfg, _ := followFixture(t, 1)
	cfg.SurfaceOrigins = []string{"http://localhost:7644"}
	d := newFollowDaemon(t, cfg)
	nowUnix := time.Date(2027, 1, 2, 5, 0, 0, 0, time.UTC).Unix()
	d.approveNow = func() int64 { return nowUnix }
	injectFollow(d, followSnapshotFor(t, "approval-evidence", []string{"repo0"}, nil))

	ctx := context.Background()
	repo := d.follow.config.Repos[0].Repo
	runGit := func(args ...string) string {
		t.Helper()
		out, err := worktree.Output(ctx, "git", append([]string{"-C", repo}, args...))
		if err != nil {
			t.Fatalf("git %v: %v (%s)", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	runGit("init", "-b", "dev")
	runGit("config", "user.email", "test@example.com")
	runGit("config", "user.name", "Test User")
	if err := os.WriteFile(filepath.Join(repo, "README.md"), []byte("base\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit("add", "README.md")
	runGit("commit", "-m", "init")
	baseSHA := runGit("rev-parse", "HEAD")

	ep := "ep-ev-295"
	branch := "world/" + ep
	runGit("checkout", "-b", branch)
	if err := os.WriteFile(filepath.Join(repo, "evidence_note.txt"), []byte("change 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit("add", "evidence_note.txt")
	runGit("commit", "-m", "step 1")
	sha1 := runGit("rev-parse", "HEAD")

	start := overlayStart(ep, repo, time.Unix(nowUnix-60, 0).UTC())
	start.Branch = branch
	start.Base.SHA = baseSHA
	mintSurfaceTaskStart(t, d, start)

	// Commit a verified A2UI view for the episode.
	view := surface.A2UIView{
		Schema:  surface.A2UIViewSchema,
		Version: "1.0",
		Purpose: "review-brief",
		Title:   "Verified Review Brief",
		Root:    "root",
		Components: []surface.A2UIComponent{
			{ID: "root", Type: "card", Props: map[string]any{"title": "Summary", "body": "All checks green"}},
		},
	}
	if _, _, err := d.persistEpisodeView(ctx, ep, view, "agent:test"); err != nil {
		t.Fatalf("persistEpisodeView: %v", err)
	}

	h := d.Handler()
	fetch := func(target, host string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "http://"+host+target, nil)
		req.Host = host
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	// 1. Bad host refused with 421 (approvalRoute guard).
	if rec := fetch("/surface/approval-evidence.json?episode="+ep, "evil.example:7644"); rec.Code != http.StatusMisdirectedRequest {
		t.Fatalf("foreign host status = %d, want 421", rec.Code)
	}

	// 2. Bad episode id refused with 400.
	if rec := fetch("/surface/approval-evidence.json?episode=../bad", "localhost:7644"); rec.Code != http.StatusBadRequest {
		t.Fatalf("bad episode status = %d, want 400", rec.Code)
	}

	// 3. Unknown episode returns 404.
	if rec := fetch("/surface/approval-evidence.json?episode=no-such-ep", "localhost:7644"); rec.Code != http.StatusNotFound {
		t.Fatalf("unknown episode status = %d, want 404", rec.Code)
	}

	// 4. Valid episode returns a sealed world/approval-evidence/v1 manifest with HEAD=sha1 and A2UI item.
	rec1 := fetch("/surface/approval-evidence.json?episode="+ep, "localhost:7644")
	if rec1.Code != http.StatusOK {
		t.Fatalf("GET approval-evidence status = %d, body=%s", rec1.Code, rec1.Body.String())
	}
	if got := rec1.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q, want no-store", got)
	}
	if got := rec1.Header().Get("Content-Security-Policy"); got != surfaceApprovalEvidenceCSP {
		t.Fatalf("CSP = %q, want %q", got, surfaceApprovalEvidenceCSP)
	}
	var m1 approval.ApprovalEvidenceManifest
	if err := json.Unmarshal(rec1.Body.Bytes(), &m1); err != nil {
		t.Fatalf("decode m1: %v", err)
	}
	if err := approval.ValidateEvidenceManifest(m1); err != nil {
		t.Fatalf("ValidateEvidenceManifest(m1): %v", err)
	}
	if m1.Episode != ep || m1.HeadSHA != sha1 || len(m1.Evidence) != 1 || m1.Evidence[0].Kind != "a2ui" {
		t.Fatalf("unexpected m1: %+v", m1)
	}

	// 5. Repeat fetch is digest-identical.
	rec1b := fetch("/surface/approval-evidence.json?episode="+ep, "localhost:7644")
	var m1b approval.ApprovalEvidenceManifest
	if err := json.Unmarshal(rec1b.Body.Bytes(), &m1b); err != nil {
		t.Fatalf("decode m1b: %v", err)
	}
	if m1b.EvidenceDigest != m1.EvidenceDigest {
		t.Fatalf("digest not deterministic: %s vs %s", m1.EvidenceDigest, m1b.EvidenceDigest)
	}

	// 6. Advancing the branch HEAD changes head_sha & evidence_digest -> freshness reports "head_changed".
	if err := os.WriteFile(filepath.Join(repo, "evidence_note.txt"), []byte("change 2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit("add", "evidence_note.txt")
	runGit("commit", "-m", "step 2")
	sha2 := runGit("rev-parse", "HEAD")

	rec2 := fetch("/surface/approval-evidence.json?episode="+ep, "localhost:7644")
	var m2 approval.ApprovalEvidenceManifest
	if err := json.Unmarshal(rec2.Body.Bytes(), &m2); err != nil {
		t.Fatalf("decode m2: %v", err)
	}
	if m2.HeadSHA != sha2 || m2.EvidenceDigest == m1.EvidenceDigest {
		t.Fatalf("HEAD drift not reflected: m2=%+v (want sha2=%s)", m2, sha2)
	}
	if got := approval.CheckEvidenceFreshness(m1.HeadSHA, m1.EvidenceDigest, m2.HeadSHA, m2.EvidenceDigest); got != "head_changed" {
		t.Fatalf("freshness after HEAD advance = %q, want head_changed", got)
	}

	// 7. Committing a new A2UI view revision without changing HEAD -> freshness reports "evidence_changed".
	view2 := view
	view2.Title = "Updated Review Brief"
	if _, _, err := d.persistEpisodeView(ctx, ep, view2, "agent:test"); err != nil {
		t.Fatalf("persistEpisodeView v2: %v", err)
	}
	rec3 := fetch("/surface/approval-evidence.json?episode="+ep, "localhost:7644")
	var m3 approval.ApprovalEvidenceManifest
	if err := json.Unmarshal(rec3.Body.Bytes(), &m3); err != nil {
		t.Fatalf("decode m3: %v", err)
	}
	if m3.HeadSHA != sha2 || m3.EvidenceDigest == m2.EvidenceDigest {
		t.Fatalf("view revision drift not reflected: m3=%+v", m3)
	}
	if got := approval.CheckEvidenceFreshness(m2.HeadSHA, m2.EvidenceDigest, m3.HeadSHA, m3.EvidenceDigest); got != "evidence_changed" {
		t.Fatalf("freshness after view update = %q, want evidence_changed", got)
	}
}

func TestWriteEpisodeReportTextShowsEvidenceDigest(t *testing.T) {
	sum := sha256.Sum256([]byte("evidence-manifest"))
	dig := "sha256:" + hex.EncodeToString(sum[:])

	var withBuf bytes.Buffer
	WriteEpisodeReportText(&withBuf, EpisodeReport{
		Episode: "ep-1",
		Finish: &EpisodeFinish{
			Episode:        "ep-1",
			Outcome:        "done",
			EvidenceDigest: dig,
		},
	})
	if !strings.Contains(withBuf.String(), "evidence digest: "+dig+"\n") {
		t.Fatalf("expected evidence digest line, got:\n%s", withBuf.String())
	}

	var withoutBuf bytes.Buffer
	WriteEpisodeReportText(&withoutBuf, EpisodeReport{
		Episode: "ep-1",
		Finish: &EpisodeFinish{
			Episode: "ep-1",
			Outcome: "done",
		},
	})
	if strings.Contains(withoutBuf.String(), "evidence digest:") {
		t.Fatalf("unexpected evidence digest line when unset:\n%s", withoutBuf.String())
	}
}
