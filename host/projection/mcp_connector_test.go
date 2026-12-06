package projection

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/connector"
)

type testConnectorProvider struct {
	gw    *connector.Gateway
	epCtx connector.EpisodeContext
}

func (p *testConnectorProvider) Tools(_ context.Context, _ *authority.SessionBinding) []connector.ProjectedTool {
	return p.gw.ProjectedTools()
}

func (p *testConnectorProvider) Call(ctx context.Context, binding *authority.SessionBinding, connName, toolName string, args map[string]any) (*connector.CallRecord, error) {
	ep := p.epCtx
	if ep.EpisodeID == "" && binding != nil {
		ep.EpisodeID = binding.EpisodeID
	}
	return p.gw.Call(ctx, ep, connName, toolName, args)
}

func TestMCPConnectorToolsListAndCall(t *testing.T) {
	cfg, token, _, _ := mcpFixture(t)
	connCfg, err := connector.ParseConfig([]byte(`{
		"schema": "world/connector/v1",
		"name": "github-read",
		"transport": "gh-read",
		"tools": {
			"list_issues": {
				"mode": "read",
				"pin_args": {"owner": "${episode.repo_owner}", "repo": "${episode.repo_name}"}
			}
		}
	}`))
	if err != nil {
		t.Fatal(err)
	}
	gw, err := connector.NewGateway([]*connector.Config{connCfg}, []connector.Grant{
		{Scope: "connector:github-read:read", Budget: 3},
	})
	if err != nil {
		t.Fatal(err)
	}
	var gotGHArgs []string
	gw.SetGHRunner(func(_ context.Context, args []string) (string, error) {
		gotGHArgs = append([]string(nil), args...)
		return `[{"number":151,"title":"Google Drive knowledge source importer"}]`, nil
	})
	cfg.Connectors = &testConnectorProvider{
		gw:    gw,
		epCtx: connector.EpisodeContext{RepoOwner: "sunholo-data", RepoName: "sunholo-platform"},
	}

	h, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}

	postMCP := func(body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", "/mcp/", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		w := httptest.NewRecorder()
		h.MCP(w, req)
		return w
	}

	// 1. tools/list projects the allowlisted connector tool alongside World transitions.
	listResp := postMCP(`{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`)
	if listResp.Code != 200 {
		t.Fatalf("tools/list HTTP %d: %s", listResp.Code, listResp.Body.String())
	}
	if !strings.Contains(listResp.Body.String(), `"connector__github-read__list_issues"`) {
		t.Fatalf("tools/list missing projected connector tool: %s", listResp.Body.String())
	}

	// 2. tools/call dispatches through host/connector.Gateway with pinned repo and returns CLAIMED truth.
	callResp := postMCP(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"connector__github-read__list_issues","arguments":{"limit":5}}}`)
	if callResp.Code != 200 {
		t.Fatalf("tools/call HTTP %d: %s", callResp.Code, callResp.Body.String())
	}
	body := callResp.Body.String()
	if !strings.Contains(body, "Google Drive knowledge source importer") || !strings.Contains(body, connector.TruthClaimed) {
		t.Fatalf("unexpected tools/call response: %s", body)
	}
	if !strings.Contains(strings.Join(gotGHArgs, " "), "-R sunholo-data/sunholo-platform") {
		t.Fatalf("expected repo-pinned gh args, got %v", gotGHArgs)
	}

	// 3. Conflicting repo argument is refused (D-CONN-1 = A).
	badResp := postMCP(`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"connector__github-read__list_issues","arguments":{"repo":"other-private-repo"}}}`)
	var rpcErr struct {
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
		Result *struct {
			IsError bool `json:"isError"`
		} `json:"result"`
	}
	_ = json.Unmarshal(badResp.Body.Bytes(), &rpcErr)
	if rpcErr.Error == nil && (rpcErr.Result == nil || !rpcErr.Result.IsError) {
		t.Fatalf("expected refusal on conflicting repo, got: %s", badResp.Body.String())
	}
}
