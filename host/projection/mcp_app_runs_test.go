package projection

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/broker"
)

type fakeAppRunProvider struct {
	allow    bool
	listFn   func(ctx context.Context, binding *authority.SessionBinding, args map[string]any) ([]byte, map[string]int64, error)
	readFn   func(ctx context.Context, binding *authority.SessionBinding, args map[string]any) ([]byte, map[string]int64, error)
	listHits int
	readHits int
}

func (f *fakeAppRunProvider) CanReadAppRuns(*authority.SessionBinding) bool { return f.allow }

func (f *fakeAppRunProvider) ListAppRuns(ctx context.Context, binding *authority.SessionBinding, args map[string]any) ([]byte, map[string]int64, error) {
	f.listHits++
	if f.listFn != nil {
		return f.listFn(ctx, binding, args)
	}
	b, err := json.Marshal(map[string]any{"ok": true, "runs": []any{}, "count": 0})
	return b, map[string]int64{"Workspace.Read@app-runs": 19}, err
}

func (f *fakeAppRunProvider) ReadAppRun(ctx context.Context, binding *authority.SessionBinding, args map[string]any) ([]byte, map[string]int64, error) {
	f.readHits++
	if f.readFn != nil {
		return f.readFn(ctx, binding, args)
	}
	b, err := json.Marshal(map[string]any{"ok": true, "ref": args["ref"], "verified": true, "content": "hello"})
	return b, map[string]int64{"Workspace.Read@app-runs": 18}, err
}

func TestMCPAppRunToolsProjection(t *testing.T) {
	st := openStore(t)
	cfg := testConfig(st)
	cfg.InvokeWait, cfg.CallbackTimeout = 20*time.Second, 20*time.Second
	prov := &fakeAppRunProvider{
		allow: true,
		readFn: func(_ context.Context, _ *authority.SessionBinding, args map[string]any) ([]byte, map[string]int64, error) {
			if args["ref"] == "bad" {
				b, err := json.Marshal(map[string]any{"ok": false, "refused": "invalid app-run reference"})
				return b, nil, err
			}
			if args["mode"] == "image" {
				b, err := json.Marshal(map[string]any{
					"ok":        true,
					"mode":      "image",
					"ref":       args["ref"],
					"verified":  true,
					"width":     4,
					"height":    4,
					"mime_type": "image/png",
					"world_image_content": map[string]string{
						"data":     "iVBORw0KGgo=",
						"mimeType": "image/png",
					},
				})
				return b, map[string]int64{"Workspace.Read@app-runs": 17}, err
			}
			b, err := json.Marshal(map[string]any{
				"ok":       true,
				"mode":     "text",
				"ref":      args["ref"],
				"verified": true,
				"content":  "# Report\n",
			})
			return b, map[string]int64{"Workspace.Read@app-runs": 18}, err
		},
	}
	cfg.AppRuns = prov
	h := mustHandler(t, cfg)
	tok := mintToken(t, st, "ep-apprun", []broker.Capability{
		{Effect: broker.EffectWorkspaceRead, Scope: "app-runs", ExpiresAt: time.Now().Unix() + 3600, Budget: 20},
	})

	// 1. tools/list exposes both app-run-list and app-run-read when allowed.
	listPayload := mcpPayload(t, postMCP(t, h, "Bearer "+tok, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	toolsRaw, _ := json.Marshal(listPayload["result"])
	var listRes struct {
		Tools []struct {
			Name string `json:"name"`
		} `json:"tools"`
	}
	if err := json.Unmarshal(toolsRaw, &listRes); err != nil {
		t.Fatal(err)
	}
	haveList, haveRead := false, false
	for _, tl := range listRes.Tools {
		if tl.Name == appRunListTool {
			haveList = true
		}
		if tl.Name == appRunReadTool {
			haveRead = true
		}
	}
	if !haveList || !haveRead {
		t.Fatalf("tools/list missing app-run tools (list=%v read=%v): %+v", haveList, haveRead, listRes.Tools)
	}

	// 2. tools/call app-run-list records remaining budget.
	wList := postMCP(t, h, "Bearer "+tok, `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"app-run-list","arguments":{"limit":5}}}`)
	envList := decodeMCPCallResult(t, wList)
	if envList.Error != nil || envList.Result.IsError || envList.Result.StructuredContent["ok"] != true {
		t.Fatalf("app-run-list envelope = %+v", envList)
	}
	if prov.listHits != 1 {
		t.Fatalf("listHits = %d, want 1", prov.listHits)
	}

	// 3. tools/call app-run-read (text) succeeds and carries _meta.budget_remaining.
	wRead := postMCP(t, h, "Bearer "+tok, `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"app-run-read","arguments":{"ref":"app-run:docparse/run-1-abcdef/out.md"}}}`)
	envRead := decodeMCPCallResult(t, wRead)
	if envRead.Error != nil || envRead.Result.IsError || envRead.Result.StructuredContent["content"] != "# Report\n" {
		t.Fatalf("app-run-read envelope = %+v", envRead)
	}

	// 4. tools/call app-run-read (image) lifts world_image_content into MCP image + text content blocks.
	wImg := postMCP(t, h, "Bearer "+tok, `{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"app-run-read","arguments":{"ref":"app-run:browser/run-1-abcdef/shot.png","mode":"image"}}}`)
	imgPayload := mcpPayload(t, wImg)
	resRaw, _ := json.Marshal(imgPayload["result"])
	var imgRes struct {
		Content []struct {
			Type     string `json:"type"`
			Data     string `json:"data"`
			MimeType string `json:"mimeType"`
		} `json:"content"`
		StructuredContent map[string]any `json:"structuredContent"`
		Meta              map[string]any `json:"_meta"`
		IsError           bool           `json:"isError"`
	}
	if err := json.Unmarshal(resRaw, &imgRes); err != nil {
		t.Fatal(err)
	}
	if imgRes.IsError || len(imgRes.Content) != 2 || imgRes.Content[0].Type != "image" || imgRes.Content[0].MimeType != "image/png" {
		t.Fatalf("app-run-read image result = %+v", imgRes)
	}
	if _, leaked := imgRes.StructuredContent[mcpImageContentField]; leaked {
		t.Fatalf("world_image_content leaked into structuredContent: %+v", imgRes.StructuredContent)
	}
	br, _ := imgRes.Meta["budget_remaining"].(map[string]any)
	if br["Workspace.Read@app-runs"] != float64(17) {
		t.Fatalf("_meta.budget_remaining = %+v, want Workspace.Read@app-runs=17", imgRes.Meta)
	}

	// 5. Refusal sets isError:true.
	wRef := postMCP(t, h, "Bearer "+tok, `{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"app-run-read","arguments":{"ref":"bad"}}}`)
	envRef := decodeMCPCallResult(t, wRef)
	if envRef.Error != nil || !envRef.Result.IsError || envRef.Result.StructuredContent["refused"] != "invalid app-run reference" {
		t.Fatalf("refusal envelope = %+v", envRef)
	}

	// 6. Disallowed provider omits tools from tools/list and refuses direct tools/call.
	prov.allow = false
	listPayload2 := mcpPayload(t, postMCP(t, h, "Bearer "+tok, `{"jsonrpc":"2.0","id":6,"method":"tools/list"}`))
	toolsRaw2, _ := json.Marshal(listPayload2["result"])
	var listRes2 struct {
		Tools []struct {
			Name string `json:"name"`
		} `json:"tools"`
	}
	_ = json.Unmarshal(toolsRaw2, &listRes2)
	for _, tl := range listRes2.Tools {
		if tl.Name == appRunListTool || tl.Name == appRunReadTool {
			t.Fatalf("tools/list leaked %q when disallowed", tl.Name)
		}
	}
	wDenied := postMCP(t, h, "Bearer "+tok, `{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"app-run-list","arguments":{}}}`)
	deniedPayload := mcpPayload(t, wDenied)
	if deniedPayload["error"] == nil {
		t.Fatalf("expected JSON-RPC error when calling unauthorized app-run-list, got %+v", deniedPayload)
	}
}
