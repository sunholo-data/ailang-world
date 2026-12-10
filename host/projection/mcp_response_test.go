package projection

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/canon"
	"github.com/sunholo-data/ailang-world/host/capsule"
	"github.com/sunholo-data/ailang-world/host/coordinator"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/transitionreg"
)

type scriptedPlanRunner struct {
	plan func(args string) string
}

func (r scriptedPlanRunner) RunContext(_ context.Context, e capsule.Entry) (capsule.Result, error) {
	return capsule.Result{Stdout: []byte(r.plan(string(e.Args)) + "\n")}, nil
}

type scriptedHandler struct {
	exec func(payload []byte) ([]byte, error)
}

func (h scriptedHandler) Execute(_ context.Context, _ broker.EffectRequest, payload []byte) ([]byte, error) {
	return h.exec(payload)
}

type mcpCallEnvelope struct {
	Result struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		StructuredContent map[string]any `json:"structuredContent"`
		Meta              map[string]any `json:"_meta"`
		IsError           bool           `json:"isError"`
	} `json:"result"`
	Error *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func decodeMCPCallResult(t *testing.T, w *httptest.ResponseRecorder) mcpCallEnvelope {
	t.Helper()
	payload := mcpPayload(t, w)
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	var env mcpCallEnvelope
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatalf("unmarshal MCP result %s: %v", w.Body, err)
	}
	return env
}

func effectfulMCPFixture(t *testing.T, plan func(args string) string, handler func(payload []byte) ([]byte, error)) (*Handler, *store.Store) {
	t.Helper()
	st := openStore(t)
	genesis := store.Object{
		Hash: hashref.SumSHA256([]byte("genesis-state")), InterfaceHash: hashref.SumSHA256([]byte("test/genesis")),
		SemanticID: "test/genesis", Provenance: "projection-test", Payload: []byte("genesis-state"),
	}
	entryHash := hashref.SumSHA256([]byte("genesis-entry"))
	world := store.World{Ref: hashref.SumSHA256([]byte("genesis-world")), Revision: 0, StateRoot: genesis.Hash, LogHead: entryHash}
	interp := hashref.SumSHA256([]byte("interpreter"))
	if err := st.Commit(boundedTestContext(t), store.Commit{
		Objects: []store.Object{genesis}, NextWorld: world,
		Entry: store.LogEntry{
			Header: store.LogHeader{
				EntryIndex: 0, SemanticsEpoch: 1, TransitionFn: hashref.SumSHA256([]byte("genesis-fn")),
				Interpreter: interp, PrevEntryHash: hashref.SumSHA256([]byte("genesis-prev")), WrittenBy: "projection-test",
			},
			EntryHash: entryHash, TransitionRef: genesis.Hash,
		},
	}); err != nil {
		t.Fatal(err)
	}
	source, err := canon.Source([]byte("module transitions/fx\nexport func main(input: string) -> string { input }\n"))
	if err != nil {
		t.Fatal(err)
	}
	src := store.Object{
		Hash: hashref.SumSHA256(source), InterfaceHash: hashref.SumSHA256([]byte("world/transition-source/v1")),
		SemanticID: "world/transition-source/v1", Provenance: "projection-test", Payload: source,
	}
	if err := st.PutObject(boundedTestContext(t), src); err != nil {
		t.Fatal(err)
	}
	d := descriptor("tools.fx", "alpha")
	d.TransitionFn, d.Interpreter = src.Hash, interp
	seedRegistry(t, st, d)
	coord, err := coordinator.New(coordinator.Config{
		Store:  st,
		Runner: scriptedPlanRunner{plan: plan},
		Binder: func(ep string, grants []broker.Capability) transitionreg.Binder {
			return broker.OpenBinder(st, ep, grants, broker.Registry{"alpha": scriptedHandler{exec: handler}})
		},
		Now: func() int64 { return time.Now().Unix() }, MaxInput: 1 << 20, MaxOutput: 1 << 20,
	})
	if err != nil {
		t.Fatal(err)
	}
	cfg := testConfig(st)
	cfg.Coordinator = coord
	cfg.InvokeWait, cfg.CallbackTimeout = 20*time.Second, 20*time.Second
	return mustHandler(t, cfg), st
}

func TestMCPBudgetRemainingAndBudgetExhaustedIsError(t *testing.T) {
	h, st := effectfulMCPFixture(t,
		func(_ string) string {
			return `{"plan":"world/effect-plan/v1","effects":[{"id":"e1","effect":"alpha","scope":"world","cost":1,"payload":{}}],"finish":false,"result":null}`
		},
		func(_ []byte) ([]byte, error) {
			return []byte(`{"ok":true,"value":"done"}`), nil
		},
	)

	grantA := broker.Capability{Effect: "alpha", Scope: "world", ExpiresAt: time.Now().Unix() + 3600, Budget: 2}
	grantExtra := broker.Capability{Effect: "beta", Scope: "notes", ExpiresAt: time.Now().Unix() + 3600, Budget: 5}
	tokA := mintToken(t, st, "ep-a", []broker.Capability{grantA, grantExtra})

	// A separate episode with its own grant must not leak into ep-a's budget_remaining.
	tokB := mintToken(t, st, "ep-b", []broker.Capability{
		{Effect: "alpha", Scope: "world", ExpiresAt: time.Now().Unix() + 3600, Budget: 99},
		{Effect: "secret", Scope: "other", ExpiresAt: time.Now().Unix() + 3600, Budget: 42},
	})
	_ = postMCP(t, h, "Bearer "+tokB, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"tools_dfx","arguments":{}}}`)

	callBody := `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"tools_dfx","arguments":{}}}`

	// 1. First allowed call consumes 1 of 2 -> budget_remaining["alpha@world"] == 1, isError == false.
	env1 := decodeMCPCallResult(t, postMCP(t, h, "Bearer "+tokA, callBody))
	if env1.Error != nil || env1.Result.IsError {
		t.Fatalf("call 1: error=%+v isError=%v", env1.Error, env1.Result.IsError)
	}
	br1, ok := env1.Result.Meta["budget_remaining"].(map[string]any)
	if !ok {
		t.Fatalf("call 1 missing _meta.budget_remaining: %+v", env1.Result.Meta)
	}
	if br1["alpha@world"] != float64(1) || br1["beta@notes"] != float64(5) {
		t.Fatalf("call 1 budget_remaining = %v, want alpha@world=1 beta@notes=5", br1)
	}
	if _, leaked := br1["secret@other"]; leaked {
		t.Fatalf("cross-episode grant leaked into budget_remaining: %v", br1)
	}
	// Verify committed output bytes in content[0].text are NOT mutated with budget_remaining.
	if len(env1.Result.Content) != 1 {
		t.Fatalf("call 1 content len = %d, want 1", len(env1.Result.Content))
	}
	var textObj1 map[string]any
	if err := json.Unmarshal([]byte(env1.Result.Content[0].Text), &textObj1); err != nil {
		t.Fatalf("call 1 content[0].text is not JSON: %v", err)
	}
	if _, injected := textObj1["budget_remaining"]; injected {
		t.Fatalf("call 1 content[0].text must stay byte-identical to committed output (got budget_remaining injected)")
	}

	// 2. Second allowed call consumes last unit -> _meta.budget_remaining["alpha@world"] == 0, isError == false.
	env2 := decodeMCPCallResult(t, postMCP(t, h, "Bearer "+tokA, callBody))
	if env2.Error != nil || env2.Result.IsError {
		t.Fatalf("call 2: error=%+v isError=%v", env2.Error, env2.Result.IsError)
	}
	if br2, _ := env2.Result.Meta["budget_remaining"].(map[string]any); br2["alpha@world"] != float64(0) {
		t.Fatalf("call 2 budget_remaining = %v, want alpha@world=0", br2)
	}

	// 3. Third call hits budget exhaustion -> isError == true, world.effects[0].status == "denied" preserved.
	env3 := decodeMCPCallResult(t, postMCP(t, h, "Bearer "+tokA, callBody))
	if env3.Error != nil {
		t.Fatalf("call 3 unexpected JSON-RPC error: %+v", env3.Error)
	}
	if !env3.Result.IsError {
		t.Fatalf("call 3 budget-exhausted refusal must set isError:true, got %+v", env3.Result)
	}
	if len(env3.Result.Content) != 1 {
		t.Fatalf("call 3 content len = %d, want 1", len(env3.Result.Content))
	}
	var textObj3 struct {
		World struct {
			Effects []struct {
				Status string `json:"status"`
			} `json:"effects"`
		} `json:"world"`
	}
	if err := json.Unmarshal([]byte(env3.Result.Content[0].Text), &textObj3); err != nil {
		t.Fatalf("call 3 content[0].text is not JSON: %v", err)
	}
	if len(textObj3.World.Effects) != 1 || textObj3.World.Effects[0].Status != coordinator.StatusDenied {
		t.Fatalf("call 3 text payload lost denied status: %s", env3.Result.Content[0].Text)
	}
	if br3, _ := env3.Result.Meta["budget_remaining"].(map[string]any); br3["alpha@world"] != float64(0) {
		t.Fatalf("call 3 _meta.budget_remaining = %v, want alpha@world=0", br3)
	}
}

func TestMCPPlanAndHandlerRefusalsSetIsError(t *testing.T) {
	t.Run("plan_refusal", func(t *testing.T) {
		h, st := effectfulMCPFixture(t,
			func(_ string) string {
				return `{"plan":"world/effect-plan/v1","effects":[],"finish":false,"result":{"ok":false,"refused":"unknown argument \"bogus\""}}`
			},
			func(_ []byte) ([]byte, error) {
				t.Fatal("handler must not run on a plan refusal")
				return nil, nil
			},
		)
		tok := mintToken(t, st, "ep-plan-refuse", []broker.Capability{
			{Effect: "alpha", Scope: "world", ExpiresAt: time.Now().Unix() + 3600, Budget: 4},
		})
		w := postMCP(t, h, "Bearer "+tok, `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"tools_dfx","arguments":{"bogus":1}}}`)
		env := decodeMCPCallResult(t, w)
		if env.Error != nil {
			t.Fatalf("unexpected JSON-RPC error: %+v", env.Error)
		}
		if !env.Result.IsError {
			t.Fatalf("plan refusal must set isError:true, got %+v", env.Result)
		}
		if env.Result.StructuredContent["ok"] != false || env.Result.StructuredContent["refused"] != `unknown argument "bogus"` {
			t.Fatalf("structured refusal lost: %+v", env.Result.StructuredContent)
		}
		if br, _ := env.Result.Meta["budget_remaining"].(map[string]any); br["alpha@world"] != float64(4) {
			t.Fatalf("plan refusal should not deduct budget: %v", br)
		}
		var textObj map[string]any
		if len(env.Result.Content) != 1 || json.Unmarshal([]byte(env.Result.Content[0].Text), &textObj) != nil {
			t.Fatalf("content[0].text missing refusal JSON: %+v", env.Result.Content)
		}
		if textObj["ok"] != false || textObj["refused"] != `unknown argument "bogus"` {
			t.Fatalf("content[0].text lost refusal reason: %v", textObj)
		}
	})

	t.Run("handler_ok_false_refusal", func(t *testing.T) {
		h, st := effectfulMCPFixture(t,
			func(_ string) string {
				return `{"plan":"world/effect-plan/v1","effects":[{"id":"e1","effect":"alpha","scope":"world","cost":1,"payload":{}}],"finish":false,"result":null}`
			},
			func(_ []byte) ([]byte, error) {
				return []byte(`{"ok":false,"refused":"flag -count=1 refused"}`), nil
			},
		)
		tok := mintToken(t, st, "ep-handler-refuse", []broker.Capability{
			{Effect: "alpha", Scope: "world", ExpiresAt: time.Now().Unix() + 3600, Budget: 4},
		})
		w := postMCP(t, h, "Bearer "+tok, `{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"tools_dfx","arguments":{}}}`)
		env := decodeMCPCallResult(t, w)
		if env.Error != nil {
			t.Fatalf("unexpected JSON-RPC error: %+v", env.Error)
		}
		if !env.Result.IsError {
			t.Fatalf("handler ok:false refusal must set isError:true, got %+v", env.Result)
		}
		if env.Result.StructuredContent["ok"] != false || env.Result.StructuredContent["refused"] != "flag -count=1 refused" {
			t.Fatalf("structured refusal lost: %+v", env.Result.StructuredContent)
		}
		if br, _ := env.Result.Meta["budget_remaining"].(map[string]any); br["alpha@world"] != float64(3) {
			t.Fatalf("handler refusal budget_remaining = %v, want alpha@world=3", br)
		}
	})

	t.Run("batch_mixed_allowed_and_refused", func(t *testing.T) {
		h, st := effectfulMCPFixture(t,
			func(_ string) string {
				return `{"plan":"world/effect-plan/v1","effects":[{"id":"e1","effect":"alpha","scope":"world","cost":1,"payload":{}}],"finish":false,"result":null}`
			},
			func(_ []byte) ([]byte, error) {
				return []byte(`{"ok":true}`), nil
			},
		)
		tok := mintToken(t, st, "ep-batch-mixed", []broker.Capability{
			{Effect: "alpha", Scope: "world", ExpiresAt: time.Now().Unix() + 3600, Budget: 1},
		})
		call1 := `{"jsonrpc":"2.0","id":10,"method":"tools/call","params":{"name":"tools_dfx","arguments":{}}}`
		call2 := `{"jsonrpc":"2.0","id":11,"method":"tools/call","params":{"name":"tools_dfx","arguments":{}}}`
		w := postMCP(t, h, "Bearer "+tok, "["+call1+","+call2+"]")
		items := batchResponses(t, w)
		if len(items) != 2 {
			t.Fatalf("batch len = %d, want 2", len(items))
		}
		var r1, r2 mcpCallEnvelope
		b1, _ := json.Marshal(items[0])
		b2, _ := json.Marshal(items[1])
		if err := json.Unmarshal(b1, &r1); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(b2, &r2); err != nil {
			t.Fatal(err)
		}
		if r1.Result.IsError {
			t.Fatalf("batch item 0 (allowed) unexpectedly set isError:true: %+v", r1.Result)
		}
		if !r2.Result.IsError {
			t.Fatalf("batch item 1 (budget exhausted) must set isError:true: %+v", r2.Result)
		}
	})
}

type stubWorkspaceImageProvider struct {
	allow bool
	fn    func(ctx context.Context, binding *authority.SessionBinding, args map[string]any) ([]byte, map[string]int64, error)
}

func (s *stubWorkspaceImageProvider) CanReadImage(_ *authority.SessionBinding) bool {
	return s.allow
}

func (s *stubWorkspaceImageProvider) ReadImage(ctx context.Context, binding *authority.SessionBinding, args map[string]any) ([]byte, map[string]int64, error) {
	return s.fn(ctx, binding, args)
}

func TestMCPReadImageContentRewriting(t *testing.T) {
	st := openStore(t)
	cfg := testConfig(st)
	cfg.InvokeWait, cfg.CallbackTimeout = 20*time.Second, 20*time.Second
	prov := &stubWorkspaceImageProvider{
		allow: true,
		fn: func(_ context.Context, _ *authority.SessionBinding, args map[string]any) ([]byte, map[string]int64, error) {
			if args["path"] == "bad.png" {
				return []byte(`{"ok":false,"refused":"file not found"}`), nil, nil
			}
			payload, err := json.Marshal(map[string]any{
				"ok":          true,
				"path":        args["path"],
				"width":       640,
				"height":      480,
				"orig_width":  1280,
				"orig_height": 960,
				"bytes":       12,
				"sha256":      "deadbeef",
				"world_image_content": map[string]string{
					"data":     "iVBORw0KGgo=",
					"mimeType": "image/png",
				},
			})
			return payload, map[string]int64{"Workspace.Read@worktree": 99}, err
		},
	}
	cfg.WorkspaceImages = prov
	h := mustHandler(t, cfg)
	tok := mintToken(t, st, "ep-img", []broker.Capability{
		{Effect: broker.EffectWorkspaceRead, Scope: broker.WorkspaceScope, ExpiresAt: time.Now().Unix() + 3600, Budget: 100},
	})

	// 1. tools/list exposes workspace-read-image when allowed.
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
	found := false
	for _, tl := range listRes.Tools {
		if tl.Name == workspaceReadImageTool {
			found = true
		}
	}
	if !found {
		t.Fatalf("tools/list missing %q: %+v", workspaceReadImageTool, listRes.Tools)
	}

	// 2. tools/call rewrites world_image_content into MCP image + text content blocks and strips it from structuredContent.
	w := postMCP(t, h, "Bearer "+tok, `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"workspace-read-image","arguments":{"path":"drawings/A-101.png"}}}`)
	payload := mcpPayload(t, w)
	resRaw, _ := json.Marshal(payload["result"])
	var res struct {
		Content []struct {
			Type     string `json:"type"`
			Data     string `json:"data"`
			MimeType string `json:"mimeType"`
			Text     string `json:"text"`
		} `json:"content"`
		StructuredContent map[string]any `json:"structuredContent"`
		Meta              map[string]any `json:"_meta"`
		IsError           bool           `json:"isError"`
	}
	if err := json.Unmarshal(resRaw, &res); err != nil {
		t.Fatalf("unmarshal result: %v (%s)", err, string(resRaw))
	}
	if res.IsError {
		t.Fatalf("expected isError=false, got true: %+v", res)
	}
	if len(res.Content) != 2 {
		t.Fatalf("content len = %d, want 2 (image + text): %+v", len(res.Content), res.Content)
	}
	if res.Content[0].Type != "image" || res.Content[0].Data != "iVBORw0KGgo=" || res.Content[0].MimeType != "image/png" {
		t.Fatalf("content[0] = %+v, want image block", res.Content[0])
	}
	if res.Content[1].Type != "text" {
		t.Fatalf("content[1].type = %q, want text", res.Content[1].Type)
	}
	if _, leaked := res.StructuredContent[mcpImageContentField]; leaked {
		t.Fatalf("world_image_content leaked into structuredContent: %+v", res.StructuredContent)
	}
	if res.StructuredContent["ok"] != true || res.StructuredContent["width"] != float64(640) || res.StructuredContent["orig_width"] != float64(1280) {
		t.Fatalf("structuredContent metadata mismatch: %+v", res.StructuredContent)
	}
	var textMeta map[string]any
	if err := json.Unmarshal([]byte(res.Content[1].Text), &textMeta); err != nil {
		t.Fatalf("content[1].text not JSON: %v", err)
	}
	if _, leaked := textMeta[mcpImageContentField]; leaked {
		t.Fatalf("world_image_content leaked into content[1].text: %+v", textMeta)
	}
	br, ok := res.Meta["budget_remaining"].(map[string]any)
	if !ok || br["Workspace.Read@worktree"] != float64(99) {
		t.Fatalf("_meta.budget_remaining = %+v, want Workspace.Read@worktree=99", res.Meta)
	}

	// 3. Refusal sets isError:true and keeps single text block.
	wRef := postMCP(t, h, "Bearer "+tok, `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"workspace-read-image","arguments":{"path":"bad.png"}}}`)
	envRef := decodeMCPCallResult(t, wRef)
	if envRef.Error != nil || !envRef.Result.IsError || envRef.Result.StructuredContent["refused"] != "file not found" {
		t.Fatalf("refusal envelope = %+v", envRef)
	}

	// 4. When CanReadImage returns false, tool is omitted from tools/list.
	prov.allow = false
	listPayload2 := mcpPayload(t, postMCP(t, h, "Bearer "+tok, `{"jsonrpc":"2.0","id":4,"method":"tools/list"}`))
	toolsRaw2, _ := json.Marshal(listPayload2["result"])
	var listRes2 struct {
		Tools []struct {
			Name string `json:"name"`
		} `json:"tools"`
	}
	_ = json.Unmarshal(toolsRaw2, &listRes2)
	for _, tl := range listRes2.Tools {
		if tl.Name == workspaceReadImageTool {
			t.Fatalf("tools/list unexpectedly exposed %q when disallowed", workspaceReadImageTool)
		}
	}
}
