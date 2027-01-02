package daemon

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/coordinator"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/worktree"
)

type checkpointTestEnv struct {
	t        *testing.T
	d        *Daemon
	hostRepo string
	wsRoot   string
}

func newCheckpointTestEnv(t *testing.T, protected, denyRead []string) *checkpointTestEnv {
	t.Helper()
	ctx := boundedTestContext(t)
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	hostRepo := filepath.Join(base, "repo")
	wsRoot := filepath.Join(base, "workspaces")
	if err := os.MkdirAll(hostRepo, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(wsRoot, 0o700); err != nil {
		t.Fatal(err)
	}

	gitEnv := append(
		worktree.Env(os.Environ()),
		"GIT_AUTHOR_NAME=tester",
		"GIT_AUTHOR_EMAIL=tester@example.com",
		"GIT_COMMITTER_NAME=tester",
		"GIT_COMMITTER_EMAIL=tester@example.com",
	)
	runGit := func(args ...string) string {
		t.Helper()
		out, err := worktree.RunIsolated(ctx, "git", args, gitEnv, nil)
		if err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
		return strings.TrimSpace(out)
	}

	runGit("-C", hostRepo, "init", "-b", "main")
	writeFile := func(rel, body string) {
		full := filepath.Join(hostRepo, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	writeFile(".gitignore", "node_modules/\n.venv/\n")
	writeFile("tracked.txt", "line1\nline2\n")
	writeFile("keep.txt", "original keep\n")
	writeFile("protected.txt", "protected v1\n")
	writeFile("secret.env", "SECRET=1\n")
	runGit("-C", hostRepo, "add", "-A")
	runGit("-C", hostRepo, "commit", "-m", "initial commit")

	dbPath := filepath.Join(base, "world.db")
	d, err := New(ctx, Config{
		DBPath:        dbPath,
		BindHost:      "127.0.0.1",
		WorkspaceRoot: wsRoot,
		ErrorLog:      io.Discard,
	})
	if err != nil {
		t.Fatalf("daemon.New: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })

	if len(protected) > 0 || len(denyRead) > 0 {
		d.workspace.exec = &workspaceExec{
			profile: &broker.ExecProfile{
				Protected: protected,
				DenyRead:  denyRead,
			},
		}
	}

	return &checkpointTestEnv{
		t:        t,
		d:        d,
		hostRepo: hostRepo,
		wsRoot:   wsRoot,
	}
}

func (e *checkpointTestEnv) addWorktree(episodeID string) string {
	e.t.Helper()
	epRoot := filepath.Join(e.wsRoot, episodeID)
	if err := worktree.Add(boundedTestContext(e.t), "git", e.hostRepo, epRoot, "", "HEAD"); err != nil {
		e.t.Fatalf("worktree.Add(%s): %v", episodeID, err)
	}
	return epRoot
}

func (e *checkpointTestEnv) mint(episodeID string, caps ...broker.Capability) string {
	e.t.Helper()
	now := time.Now().Unix()
	tok, _ := contextSession(e.t, e.d, episodeID, now, now+3600, nil, caps...)
	return tok
}

func (e *checkpointTestEnv) postMCP(token, body string) map[string]any {
	e.t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/mcp/", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	w := httptest.NewRecorder()
	e.d.Handler().ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		e.t.Fatalf("POST /mcp/ HTTP %d: %s", w.Code, w.Body.String())
	}
	raw := strings.TrimSpace(w.Body.String())
	raw = strings.TrimPrefix(raw, "event: message\ndata: ")
	var out map[string]any
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		e.t.Fatalf("decode MCP response %q: %v", raw, err)
	}
	return out
}

func (e *checkpointTestEnv) callTool(token, name string, args map[string]any) (sc map[string]any, meta map[string]any, isError bool) {
	e.t.Helper()
	reqBody, _ := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      name,
			"arguments": args,
		},
	})
	resp := e.postMCP(token, string(reqBody))
	if resp["error"] != nil {
		e.t.Fatalf("unexpected JSON-RPC error for %s: %+v", name, resp["error"])
	}
	res := resp["result"].(map[string]any)
	isError, _ = res["isError"].(bool)
	sc, _ = res["structuredContent"].(map[string]any)
	meta, _ = res["_meta"].(map[string]any)
	return sc, meta, isError
}

func (e *checkpointTestEnv) listTools(token string) []string {
	e.t.Helper()
	resp := e.postMCP(token, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	if resp["error"] != nil {
		e.t.Fatalf("tools/list error: %+v", resp["error"])
	}
	tools := resp["result"].(map[string]any)["tools"].([]any)
	names := make([]string, 0, len(tools))
	for _, item := range tools {
		names = append(names, item.(map[string]any)["name"].(string))
	}
	slices.Sort(names)
	return names
}

func TestWorkspaceCheckpointDiffAndRestore(t *testing.T) {
	env := newCheckpointTestEnv(t, []string{"protected.txt"}, []string{"secret.env"})
	epRoot := env.addWorktree("ep1")
	ctx := boundedTestContext(t)

	hostHeadBefore, err := worktree.Output(ctx, "git", []string{"-C", env.hostRepo, "rev-parse", "HEAD"})
	if err != nil {
		t.Fatal(err)
	}
	hostBranchesBefore, err := worktree.Output(ctx, "git", []string{"-C", env.hostRepo, "for-each-ref", "refs/heads/"})
	if err != nil {
		t.Fatal(err)
	}

	// Seed untracked non-ignored file + ignored files before checkpoint 1.
	if err := os.WriteFile(filepath.Join(epRoot, "untracked_before.txt"), []byte("before cp1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(epRoot, "node_modules"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(epRoot, "node_modules", "pkg.js"), []byte("ignored v1\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	far := time.Now().Unix() + 3600
	tok := env.mint("ep1",
		broker.Capability{Effect: broker.EffectWorkspaceRead, Scope: broker.WorkspaceScope, Budget: 20, ExpiresAt: far},
		broker.Capability{Effect: broker.EffectWorkspaceWrite, Scope: broker.WorkspaceScope, Budget: 20, ExpiresAt: far},
	)

	// 1. Create checkpoint 1.
	sc1, meta1, isErr := env.callTool(tok, "workspace-checkpoint", map[string]any{"label": "baseline\tworking"})
	if isErr || sc1["ok"] != true {
		t.Fatalf("workspace-checkpoint failed: isErr=%v sc=%+v", isErr, sc1)
	}
	cp1, _ := sc1["checkpoint_id"].(string)
	if !regexp.MustCompile(`^cp-001-[a-f0-9]{8}$`).MatchString(cp1) {
		t.Fatalf("unexpected checkpoint_id %q", cp1)
	}
	if sc1["label"] != "baseline working" {
		t.Fatalf("unexpected sanitized label %q", sc1["label"])
	}
	if sc1["files_changed"] != float64(1) { // untracked_before.txt vs HEAD
		t.Fatalf("files_changed = %v, want 1", sc1["files_changed"])
	}
	if meta1 == nil || meta1["budget_remaining"].(map[string]any)["Workspace.Write@worktree"] != float64(19) {
		t.Fatalf("expected Workspace.Write@worktree=19 in _meta, got %+v", meta1)
	}

	// Verify real git status still shows untracked_before.txt as untracked (real index untouched).
	statusOut, err := worktree.Output(ctx, "git", []string{"-C", epRoot, "status", "--porcelain"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(statusOut, "?? untracked_before.txt") {
		t.Fatalf("checkpoint disturbed real git index: status=%q", statusOut)
	}

	// 2. Mutate worktree: edit tracked, delete tracked, add post-cp untracked, edit ignored & protected & denied.
	if err := os.WriteFile(filepath.Join(epRoot, "tracked.txt"), []byte("line1\nbroken edit\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(epRoot, "keep.txt")); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(epRoot, "subdir"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(epRoot, "subdir", "post_cp.txt"), []byte("added after cp1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(epRoot, "node_modules", "pkg.js"), []byte("ignored v2\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(epRoot, "protected.txt"), []byte("protected v2\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(epRoot, "secret.env"), []byte("SECRET=2\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	// 3. Diff against cp1: must include tracked/deleted/untracked changes and exclude deny_read secret.env.
	diffSC, _, isErr := env.callTool(tok, "workspace-checkpoint-diff", map[string]any{"since_checkpoint_id": cp1})
	if isErr || diffSC["ok"] != true {
		t.Fatalf("workspace-checkpoint-diff failed: isErr=%v sc=%+v", isErr, diffSC)
	}
	if diffSC["base"] != cp1 {
		t.Fatalf("diff base = %v, want %s", diffSC["base"], cp1)
	}
	diffText, _ := diffSC["diff"].(string)
	if !strings.Contains(diffText, "broken edit") || !strings.Contains(diffText, "post_cp.txt") {
		t.Fatalf("diff missing expected changes: %q", diffText)
	}
	if strings.Contains(diffText, "SECRET=2") {
		t.Fatalf("diff leaked deny_read file secret.env: %q", diffText)
	}
	if cps, ok := diffSC["checkpoints"].([]any); !ok || len(cps) != 1 {
		t.Fatalf("expected 1 checkpoint in diff response, got %+v", diffSC["checkpoints"])
	}

	// Verify max_chars truncation works.
	truncSC, _, isErr := env.callTool(tok, "workspace-checkpoint-diff", map[string]any{"since_checkpoint_id": cp1, "max_chars": 256})
	if isErr || truncSC["ok"] != true || truncSC["truncated"] != true {
		t.Fatalf("expected truncated diff, got isErr=%v sc=%+v", isErr, truncSC)
	}

	// 4. Restore cp1.
	restSC, _, isErr := env.callTool(tok, "workspace-restore", map[string]any{"checkpoint_id": cp1})
	if isErr || restSC["ok"] != true {
		t.Fatalf("workspace-restore failed: isErr=%v sc=%+v", isErr, restSC)
	}

	// Verify restored files, removed post-cp untracked file, preserved ignored & protected files.
	gotTracked, err := os.ReadFile(filepath.Join(epRoot, "tracked.txt"))
	if err != nil || string(gotTracked) != "line1\nline2\n" {
		t.Fatalf("tracked.txt = %q (%v), want original", string(gotTracked), err)
	}
	gotKeep, err := os.ReadFile(filepath.Join(epRoot, "keep.txt"))
	if err != nil || string(gotKeep) != "original keep\n" {
		t.Fatalf("keep.txt = %q (%v), want original", string(gotKeep), err)
	}
	gotUntracked, err := os.ReadFile(filepath.Join(epRoot, "untracked_before.txt"))
	if err != nil || string(gotUntracked) != "before cp1\n" {
		t.Fatalf("untracked_before.txt = %q (%v), want preserved", string(gotUntracked), err)
	}
	if _, err := os.Stat(filepath.Join(epRoot, "subdir", "post_cp.txt")); !os.IsNotExist(err) {
		t.Fatalf("post_cp.txt was not removed: err=%v", err)
	}
	if _, err := os.Stat(filepath.Join(epRoot, "subdir")); !os.IsNotExist(err) {
		t.Fatalf("empty subdir was not pruned: err=%v", err)
	}
	gotIgnored, err := os.ReadFile(filepath.Join(epRoot, "node_modules", "pkg.js"))
	if err != nil || string(gotIgnored) != "ignored v2\n" {
		t.Fatalf("ignored node_modules/pkg.js was modified by restore: %q (%v)", string(gotIgnored), err)
	}
	gotProtected, err := os.ReadFile(filepath.Join(epRoot, "protected.txt"))
	if err != nil || string(gotProtected) != "protected v2\n" {
		t.Fatalf("protected.txt was overwritten by restore: %q (%v)", string(gotProtected), err)
	}

	// 5. Create checkpoint 2 -> verify monotonic numbering cp-002-...
	sc2, _, isErr := env.callTool(tok, "workspace-checkpoint", map[string]any{"label": "second"})
	if isErr || sc2["ok"] != true {
		t.Fatalf("second checkpoint failed: %+v", sc2)
	}
	cp2, _ := sc2["checkpoint_id"].(string)
	if !strings.HasPrefix(cp2, "cp-002-") {
		t.Fatalf("expected cp-002- prefix, got %q", cp2)
	}

	// 6. Verify host repo HEAD and branches were completely untouched.
	hostHeadAfter, err := worktree.Output(ctx, "git", []string{"-C", env.hostRepo, "rev-parse", "HEAD"})
	if err != nil {
		t.Fatal(err)
	}
	hostBranchesAfter, err := worktree.Output(ctx, "git", []string{"-C", env.hostRepo, "for-each-ref", "refs/heads/"})
	if err != nil {
		t.Fatal(err)
	}
	if hostHeadBefore != hostHeadAfter || hostBranchesBefore != hostBranchesAfter {
		t.Fatalf("host repo modified! HEAD %s->%s, branches %q->%q", hostHeadBefore, hostHeadAfter, hostBranchesBefore, hostBranchesAfter)
	}
}

func TestWorkspaceCheckpointCrossEpisodeIsolation(t *testing.T) {
	env := newCheckpointTestEnv(t, nil, nil)
	env.addWorktree("ep1")
	env.addWorktree("ep2")

	far := time.Now().Unix() + 3600
	tok1 := env.mint("ep1",
		broker.Capability{Effect: broker.EffectWorkspaceRead, Scope: broker.WorkspaceScope, Budget: 10, ExpiresAt: far},
		broker.Capability{Effect: broker.EffectWorkspaceWrite, Scope: broker.WorkspaceScope, Budget: 10, ExpiresAt: far},
	)
	tok2 := env.mint("ep2",
		broker.Capability{Effect: broker.EffectWorkspaceRead, Scope: broker.WorkspaceScope, Budget: 10, ExpiresAt: far},
		broker.Capability{Effect: broker.EffectWorkspaceWrite, Scope: broker.WorkspaceScope, Budget: 10, ExpiresAt: far},
	)

	sc1, _, isErr := env.callTool(tok1, "workspace-checkpoint", map[string]any{"label": "ep1-only"})
	if isErr || sc1["ok"] != true {
		t.Fatalf("ep1 checkpoint failed: %+v", sc1)
	}
	cp1 := sc1["checkpoint_id"].(string)

	// Episode 2 cannot restore or diff Episode 1's checkpoint.
	restSC, _, isErr := env.callTool(tok2, "workspace-restore", map[string]any{"checkpoint_id": cp1})
	if !isErr || restSC["ok"] != false {
		t.Fatalf("ep2 restored ep1 checkpoint! isErr=%v sc=%+v", isErr, restSC)
	}
	diffSC, _, isErr := env.callTool(tok2, "workspace-checkpoint-diff", map[string]any{"since_checkpoint_id": cp1})
	if !isErr || diffSC["ok"] != false {
		t.Fatalf("ep2 diffed ep1 checkpoint! isErr=%v sc=%+v", isErr, diffSC)
	}

	// Arbitrary git refs must be rejected by strict checkpoint_id grammar.
	for _, bad := range []string{"HEAD", "main", "refs/heads/main", "../ep1/" + cp1} {
		badSC, _, isErr := env.callTool(tok2, "workspace-restore", map[string]any{"checkpoint_id": bad})
		if !isErr || badSC["ok"] != false {
			t.Fatalf("accepted arbitrary ref %q: isErr=%v sc=%+v", bad, isErr, badSC)
		}
	}
}

func TestEpisodeSummaryReturnsBudgetsCheckpointsModifiedAndRecentFailures(t *testing.T) {
	env := newCheckpointTestEnv(t, nil, nil)
	epRoot := env.addWorktree("ep1")
	ctx := boundedTestContext(t)

	// Seed a committed refused tool call into the store so readTrajectoryWorld surfaces it.
	longReason := "policy refusal: " + strings.Repeat("x", 220)
	planPayload, _ := json.Marshal(map[string]any{
		"result": map[string]any{"ok": false, "refused": longReason},
	})
	planRef := hashref.SumSHA256(planPayload)
	if err := env.d.store.PutObject(ctx, store.Object{
		Hash: planRef, InterfaceHash: hashref.SumSHA256([]byte("test/plan")),
		SemanticID: "test/plan", Provenance: "test", Payload: planPayload,
	}); err != nil {
		t.Fatal(err)
	}
	invID := "mcp:ep1:failtask1"
	recPayload, _ := json.Marshal(map[string]any{
		"episodeId":    "ep1",
		"invocationId": invID,
		"skillId":      "workspace-exec",
		"plan":         planRef.String(),
		"effects":      []string{},
	})
	recRef := hashref.SumSHA256(recPayload)
	if err := env.d.store.PutObject(ctx, store.Object{
		Hash: recRef, InterfaceHash: hashref.SumSHA256([]byte(coordinator.RecordV2)),
		SemanticID: coordinator.RecordV2, Provenance: "test", Payload: recPayload,
	}); err != nil {
		t.Fatal(err)
	}
	c := genesisCommit("summary-fail-1")
	if err := env.d.store.Commit(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, _, err := env.d.store.AppendIntent(ctx, invID, store.JournalIntent{
		InvocationID:  invID,
		WorldRef:      c.NextWorld.Ref,
		EntryHash:     c.Entry.EntryHash,
		ObservedHead:  c.NextWorld.Ref,
		PrevEntryHash: c.Entry.EntryHash,
		TransitionFn:  recRef,
		TransitionRef: recRef,
		Interpreter:   recRef,
		LogicalTime:   time.Now().Unix(),
	}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := env.d.store.AppendOutcome(ctx, invID, store.JournalOutcome{
		InvocationID: invID,
		Status:       "committed",
		ResultRef:    c.NextWorld.Ref,
	}); err != nil {
		t.Fatal(err)
	}

	far := time.Now().Unix() + 3600
	tok := env.mint("ep1",
		broker.Capability{Effect: broker.EffectWorkspaceRead, Scope: broker.WorkspaceScope, Budget: 10, ExpiresAt: far},
		broker.Capability{Effect: broker.EffectWorkspaceWrite, Scope: broker.WorkspaceScope, Budget: 5, ExpiresAt: far},
	)

	// Create a checkpoint, then modify a file.
	if sc, _, isErr := env.callTool(tok, "workspace-checkpoint", map[string]any{"label": "ready"}); isErr || sc["ok"] != true {
		t.Fatalf("checkpoint failed: %+v", sc)
	}
	if err := os.WriteFile(filepath.Join(epRoot, "tracked.txt"), []byte("changed after cp\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	sumSC, meta, isErr := env.callTool(tok, "episode-summary", map[string]any{"recent_failures_limit": 5})
	if isErr || sumSC["ok"] != true {
		t.Fatalf("episode-summary failed: isErr=%v sc=%+v", isErr, sumSC)
	}
	if sumSC["episode"] != "ep1" {
		t.Fatalf("episode = %v, want ep1", sumSC["episode"])
	}
	budgets := sumSC["budgets_remaining"].(map[string]any)
	if budgets["Workspace.Read@worktree"] != float64(9) || budgets["Workspace.Write@worktree"] != float64(4) {
		t.Fatalf("unexpected budgets_remaining: %+v", budgets)
	}
	if meta == nil || meta["budget_remaining"].(map[string]any)["Workspace.Read@worktree"] != float64(9) {
		t.Fatalf("unexpected _meta budget_remaining: %+v", meta)
	}
	if cps := sumSC["checkpoints"].([]any); len(cps) != 1 {
		t.Fatalf("expected 1 checkpoint, got %+v", cps)
	}
	if mods := sumSC["modified_files"].([]any); len(mods) != 1 || mods[0] != "tracked.txt" || sumSC["total_modified"] != float64(1) {
		t.Fatalf("unexpected modified_files: %+v total=%v", mods, sumSC["total_modified"])
	}
	fails := sumSC["recent_failures"].([]any)
	if len(fails) != 1 {
		t.Fatalf("expected 1 recent failure, got %+v", fails)
	}
	f0 := fails[0].(map[string]any)
	if f0["tool"] != "workspace-exec" || f0["status"] != "refused" {
		t.Fatalf("unexpected failure entry: %+v", f0)
	}
	if reason, _ := f0["reason"].(string); len(reason) == 0 || len(reason) > maxFailureReasonRunes {
		t.Fatalf("failure reason not bounded to %d runes: len=%d", maxFailureReasonRunes, len(reason))
	}
}

func TestWorkspaceCheckpointVisibilityBudgetAndConcurrency(t *testing.T) {
	env := newCheckpointTestEnv(t, nil, nil)
	env.addWorktree("ep1")
	far := time.Now().Unix() + 3600

	tokReadOnly := env.mint("ep1",
		broker.Capability{Effect: broker.EffectWorkspaceRead, Scope: broker.WorkspaceScope, Budget: 5, ExpiresAt: far},
	)
	tokWriteOnly := env.mint("ep1",
		broker.Capability{Effect: broker.EffectWorkspaceWrite, Scope: broker.WorkspaceScope, Budget: 1, ExpiresAt: far},
	)
	tokEpisodeOnly := env.mint("ep1",
		broker.Capability{Effect: broker.EffectWorkspaceRead, Scope: "episode", Budget: 5, ExpiresAt: far},
	)

	if got := env.listTools(tokReadOnly); !slices.Equal(got, []string{"episode-summary", "workspace-checkpoint-diff", "workspace-git", "workspace-read-image"}) {
		t.Fatalf("read-only tools = %v", got)
	}
	if got := env.listTools(tokWriteOnly); !slices.Equal(got, []string{"workspace-checkpoint", "workspace-restore"}) {
		t.Fatalf("write-only tools = %v", got)
	}
	if got := env.listTools(tokEpisodeOnly); len(got) != 0 {
		t.Fatalf("episode-scope leaked worktree tools: %v", got)
	}

	// Budget exhaustion: tokWriteOnly has budget 1 -> 1st succeeds, 2nd refused.
	if sc, _, isErr := env.callTool(tokWriteOnly, "workspace-checkpoint", map[string]any{"label": "one"}); isErr || sc["ok"] != true {
		t.Fatalf("first checkpoint should succeed: isErr=%v sc=%+v", isErr, sc)
	}
	if sc, _, isErr := env.callTool(tokWriteOnly, "workspace-checkpoint", map[string]any{"label": "two"}); !isErr || sc["ok"] != false {
		t.Fatalf("second checkpoint should be refused on exhausted budget: isErr=%v sc=%+v", isErr, sc)
	}

	// Concurrent episode-summary + workspace-checkpoint-diff calls under -race.
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			tool := "episode-summary"
			if idx%2 == 1 {
				tool = "workspace-checkpoint-diff"
			}
			sc, _, isErr := env.callTool(tokReadOnly, tool, map[string]any{})
			if isErr || sc["ok"] != true {
				t.Errorf("concurrent %s failed: isErr=%v sc=%+v", tool, isErr, sc)
			}
		}(i)
	}
	wg.Wait()
}
