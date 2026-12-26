package daemon

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/surfacefollow"
)

func TestSurfaceAppEvolutionPostAndHistory(t *testing.T) {
	// Tiny git repo containing one of files' source files so git log returns real history.
	repoDir := t.TempDir()
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", repoDir}, args...)...)
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.com",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	runGit("init")
	appFile := filepath.Join(repoDir, "apps", "files", "app.json")
	if err := os.MkdirAll(filepath.Dir(appFile), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(appFile, []byte(`{"name":"files"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	runGit("add", "apps/files/app.json")
	runGit("commit", "-m", "feat(files): initial Document Studio")

	d := newFilesStudioTestDaemon(t, nil)
	d.follow = &surfaceFollow{
		config: surfacefollow.Config{
			Repos: []surfacefollow.Repo{{ID: "ailang-world", Repo: repoDir}},
		},
		snapshot: func() *surfacefollow.Snapshot { return &surfacefollow.Snapshot{} },
	}
	origins := []string{"http://localhost:7644"}

	// 1. POST a new personalisation note with run_ref + live context.
	postBody, _ := json.Marshal(surfaceAppEvolutionPostRequest{
		App:         "files",
		Note:        "Auto-download PowerPoint exports and show a download arrow on Recent rows.",
		Status:      "launched",
		RunRefs:     []string{"app-run:files/run-1798275880-b9b033/welcome-to-world.pptx"},
		ContextJSON: `{"filename":"welcome-to-world.pptx","exportExt":".pptx"}`,
	})
	postReq := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/app-evolution", bytes.NewReader(postBody))
	postReq.Header.Set("Origin", "http://localhost:7644")
	postReq.Header.Set("Sec-Fetch-Site", "same-origin")
	postReq.Header.Set("Content-Type", "application/json")
	postRec := httptest.NewRecorder()
	d.handleSurfaceAppEvolutionPost(postRec, postReq, origins)
	if postRec.Code != http.StatusOK {
		t.Fatalf("POST app-evolution status=%d body=%s", postRec.Code, postRec.Body.String())
	}
	var postResp surfaceAppEvolutionPostResponse
	if err := json.Unmarshal(postRec.Body.Bytes(), &postResp); err != nil {
		t.Fatal(err)
	}
	if postResp.Record.App != "files" || postResp.Record.Status != "launched" {
		t.Fatalf("unexpected evolution record: %+v", postResp.Record)
	}
	if !strings.Contains(postResp.EpisodePrompt, "host/surfacepage/app/files-workbench.js") ||
		!strings.Contains(postResp.EpisodePrompt, "welcome-to-world.pptx") {
		t.Fatalf("episode prompt missing app files or run ref: %s", postResp.EpisodePrompt)
	}

	// 2. GET evolution history: verifies both persisted note AND real git commit!
	getReq := httptest.NewRequest(http.MethodGet, "http://localhost:7644/surface/app-evolution.json?app=files", nil)
	getRec := httptest.NewRecorder()
	d.handleSurfaceAppEvolutionGet(getRec, getReq, origins)
	if getRec.Code != http.StatusOK {
		t.Fatalf("GET app-evolution status=%d body=%s", getRec.Code, getRec.Body.String())
	}
	var hist surfaceAppEvolutionResponse
	if err := json.Unmarshal(getRec.Body.Bytes(), &hist); err != nil {
		t.Fatal(err)
	}
	if len(hist.Notes) != 1 || hist.Notes[0].ID != postResp.Record.ID {
		t.Fatalf("expected 1 persisted note, got %+v", hist.Notes)
	}
	if len(hist.Commits) != 1 || hist.Commits[0].Subject != "feat(files): initial Document Studio" {
		t.Fatalf("expected 1 git commit for files app, got %+v", hist.Commits)
	}

	// 3. Security refusals: empty note, bad run_ref, cookies refused.
	badBody, _ := json.Marshal(surfaceAppEvolutionPostRequest{
		App:     "files",
		Note:    "Fix export",
		RunRefs: []string{"app-run:files/../etc/passwd"},
	})
	badReq := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/app-evolution", bytes.NewReader(badBody))
	badReq.Header.Set("Origin", "http://localhost:7644")
	badReq.Header.Set("Sec-Fetch-Site", "same-origin")
	badReq.Header.Set("Content-Type", "application/json")
	badRec := httptest.NewRecorder()
	d.handleSurfaceAppEvolutionPost(badRec, badReq, origins)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("bad run_ref status=%d, want 400", badRec.Code)
	}

	// 4. Folded Assistant integration: asking Assistant to evolve while inside Document Studio
	// logs an evolution note, attaches an App Evolution A2UI card with git commits, and offers
	// a 1-click episode_launch action card.
	asstBody, _ := json.Marshal(map[string]any{
		"prompt": "Personalise this app to add a cover page option on Word export",
		"engine": "instant",
		"view_context": map[string]any{
			"hash":         "#apps/files",
			"active_angle": "apps",
			"active_app":   "files",
			"app_state":    map[string]any{"filename": "proposal.docx", "export_ext": ".docx"},
			"app_run_refs": []string{"app-run:files/run-1798275880-b9b033/welcome-to-world.docx"},
		},
	})
	asstReq := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/apps/assistant/run", bytes.NewReader(asstBody))
	asstReq.Header.Set("Origin", "http://localhost:7644")
	asstReq.Header.Set("Sec-Fetch-Site", "same-origin")
	asstReq.Header.Set("Content-Type", "application/json")
	asstRec := httptest.NewRecorder()
	d.handleSurfaceAssistantRun(asstRec, asstReq, origins)
	if asstRec.Code != http.StatusOK {
		t.Fatalf("POST assistant/run evolve status=%d body=%s", asstRec.Code, asstRec.Body.String())
	}
	var asstResp surfaceAssistantReply
	if err := json.Unmarshal(asstRec.Body.Bytes(), &asstResp); err != nil {
		t.Fatal(err)
	}
	if len(asstResp.Actions) == 0 || asstResp.Actions[0].Kind != "episode_launch" || !strings.Contains(asstResp.Actions[0].Label, "Evolve Document Studio") {
		t.Fatalf("expected Evolve Document Studio episode_launch action, got %+v", asstResp.Actions)
	}
	if len(asstResp.A2UICards) == 0 || asstResp.A2UICards[0].Title != "Document Studio Evolution" {
		t.Fatalf("expected Document Studio Evolution A2UI card, got %+v", asstResp.A2UICards)
	}
	if !strings.Contains(asstResp.ReplyMarkdown, "Evolving Document Studio") {
		t.Fatalf("expected Evolving Document Studio section in reply, got %q", asstResp.ReplyMarkdown)
	}
}
