package projection

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/broker"
)

type fakeWorkspaceGitProvider struct {
	allow bool
	runFn func(ctx context.Context, binding *authority.SessionBinding, args map[string]any) ([]byte, map[string]int64, error)
	hits  int
}

func (f *fakeWorkspaceGitProvider) CanReadGit(*authority.SessionBinding) bool { return f.allow }

func (f *fakeWorkspaceGitProvider) RunWorkspaceGit(ctx context.Context, binding *authority.SessionBinding, args map[string]any) ([]byte, map[string]int64, error) {
	f.hits++
	if f.runFn != nil {
		return f.runFn(ctx, binding, args)
	}
	b, err := json.Marshal(map[string]any{"ok": true, "op": args["op"], "clean": true})
	return b, map[string]int64{"Workspace.Read@worktree": 9}, err
}

func TestMCPWorkspaceGitProjection(t *testing.T) {
	st := openStore(t)
	cfg := testConfig(st)
	cfg.InvokeWait, cfg.CallbackTimeout = 20*time.Second, 20*time.Second
	prov := &fakeWorkspaceGitProvider{allow: true}
	cfg.WorkspaceGit = prov
	h := mustHandler(t, cfg)
	tok := mintToken(t, st, "ep-git", []broker.Capability{
		{Effect: broker.EffectWorkspaceRead, Scope: broker.WorkspaceScope, Budget: 10, ExpiresAt: time.Now().Add(time.Hour).Unix()},
	})

	// 1. tools/list projects workspace-git when allowed.
	listPayload := mcpPayload(t, postMCP(t, h, "Bearer "+tok, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	toolsRaw, _ := json.Marshal(listPayload["result"])
	var listRes struct {
		Tools []struct {
			Name string `json:"name"`
		} `json:"tools"`
	}
	if err := json.Unmarshal(toolsRaw, &listRes); err != nil {
		t.Fatalf("decode tools/list: %v", err)
	}
	found := false
	for _, tool := range listRes.Tools {
		if tool.Name == workspaceGitTool {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected %q in tools/list, got %+v", workspaceGitTool, listRes.Tools)
	}

	// 2. tools/call dispatches to WorkspaceGitProvider and surfaces structured content.
	wCall := postMCP(t, h, "Bearer "+tok, `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"workspace-git","arguments":{"op":"status"}}}`)
	envCall := decodeMCPCallResult(t, wCall)
	if envCall.Error != nil || envCall.Result.IsError || envCall.Result.StructuredContent["ok"] != true {
		t.Fatalf("workspace-git envelope = %+v", envCall)
	}
	if prov.hits != 1 {
		t.Fatalf("expected 1 provider hit, got %d", prov.hits)
	}

	// 3. Unauthorized provider hides tool and refuses direct invocation.
	prov.allow = false
	deniedPayload := mcpPayload(t, postMCP(t, h, "Bearer "+tok, `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"workspace-git","arguments":{"op":"log"}}}`))
	if deniedPayload["error"] == nil {
		t.Fatalf("expected JSON-RPC error when unauthorized, got %+v", deniedPayload)
	}
	if prov.hits != 1 {
		t.Fatalf("unauthorized call reached provider: hits=%d", prov.hits)
	}
}
