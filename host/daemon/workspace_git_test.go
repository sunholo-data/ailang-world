package daemon

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/broker"
)

func TestWorkspaceGitMCPStatusDiffLogAndRefusals(t *testing.T) {
	env := newCheckpointTestEnv(t, nil, nil)
	epID := "ep-git-read"
	epWT := env.addWorktree(epID)
	far := time.Now().Unix() + 3600
	tok := env.mint(epID, broker.Capability{
		Effect:    broker.EffectWorkspaceRead,
		Scope:     broker.WorkspaceScope,
		Budget:    10,
		ExpiresAt: far,
	})

	// 1. workspace-git is projected in tools/list for Workspace.Read (worktree).
	tools := env.listTools(tok)
	if !slices.Contains(tools, "workspace-git") {
		t.Fatalf("expected workspace-git in tools/list, got %v", tools)
	}

	// 2. Clean status.
	stSC, _, isErr := env.callTool(tok, "workspace-git", map[string]any{"op": "status"})
	if isErr || stSC["ok"] != true || stSC["op"] != "status" || stSC["clean"] != true {
		t.Fatalf("workspace-git status clean: isErr=%v sc=%+v", isErr, stSC)
	}

	// 3. Log returns initial commit.
	logSC, _, isErr := env.callTool(tok, "workspace-git", map[string]any{"op": "log", "limit": 5, "stat": true})
	if isErr || logSC["ok"] != true || logSC["op"] != "log" {
		t.Fatalf("workspace-git log: isErr=%v sc=%+v", isErr, logSC)
	}
	commits, ok := logSC["commits"].([]any)
	if !ok || len(commits) != 1 {
		t.Fatalf("expected 1 commit in log, got %+v", logSC["commits"])
	}
	first := commits[0].(map[string]any)
	if first["subject"] != "initial commit" {
		t.Fatalf("unexpected commit subject: %+v", first)
	}

	// 4. Modify tracked file and create untracked file -> status + diff reflect both.
	if err := os.WriteFile(filepath.Join(epWT, "tracked.txt"), []byte("line1\nline2\nline3\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(epWT, "newfile.txt"), []byte("fresh\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	stDirty, _, isErr := env.callTool(tok, "workspace-git", map[string]any{"op": "status"})
	if isErr || stDirty["ok"] != true || stDirty["clean"] != false || stDirty["total"] != float64(2) {
		t.Fatalf("workspace-git status dirty: isErr=%v sc=%+v", isErr, stDirty)
	}
	diffSC, _, isErr := env.callTool(tok, "workspace-git", map[string]any{"op": "diff", "path": "tracked.txt"})
	if isErr || diffSC["ok"] != true || !strings.Contains(diffSC["diff"].(string), "+line3") {
		t.Fatalf("workspace-git diff: isErr=%v sc=%+v", isErr, diffSC)
	}

	// 5. Refusals: mutating op, unknown arg, traversal path, option-injection rev.
	for _, tc := range []struct {
		name string
		args map[string]any
		want string
	}{
		{"mutating op", map[string]any{"op": "commit"}, "invalid_op"},
		{"unknown arg", map[string]any{"op": "status", "limit": 5}, "unknown argument"},
		{"traversal path", map[string]any{"op": "diff", "path": "../outside"}, "invalid_path"},
		{"flag rev", map[string]any{"op": "log", "rev": "--exec=id"}, "invalid_rev"},
		{"over limit", map[string]any{"op": "log", "limit": 101}, "invalid_limit"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sc, _, isErr := env.callTool(tok, "workspace-git", tc.args)
			if !isErr || sc["ok"] != false || !strings.Contains(sc["refused"].(string), tc.want) {
				t.Fatalf("%s: expected refusal containing %q, got isErr=%v sc=%+v", tc.name, tc.want, isErr, sc)
			}
		})
	}

	// 6. Provenance receipts recorded in episode report (4 successful calls).
	rec := requestRecorder(t, env.d, http.MethodGet, "/v1/episodes/"+epID+"/report", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /v1/episodes/%s/report HTTP %d: %s", epID, rec.Code, rec.Body.String())
	}
	var rep EpisodeReport
	if err := json.Unmarshal(rec.Body.Bytes(), &rep); err != nil {
		t.Fatalf("unmarshal report: %v", err)
	}
	if rep.CallsByTool["workspace-git"] != 4 {
		t.Fatalf("episode report workspace-git count = %d, want 4 (all=%+v)", rep.CallsByTool["workspace-git"], rep.CallsByTool)
	}

	// 7. Budget exhaustion refuses fail-closed.
	tokZero := env.mint(epID, broker.Capability{
		Effect:    broker.EffectWorkspaceRead,
		Scope:     broker.WorkspaceScope,
		Budget:    4, // already spent 4
		ExpiresAt: far,
	})
	exhSC, _, isErr := env.callTool(tokZero, "workspace-git", map[string]any{"op": "status"})
	if !isErr || exhSC["ok"] != false || !strings.Contains(exhSC["refused"].(string), "not authorized") {
		t.Fatalf("expected budget refusal, got isErr=%v sc=%+v", isErr, exhSC)
	}
}
