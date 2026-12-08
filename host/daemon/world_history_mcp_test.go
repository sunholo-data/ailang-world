package daemon

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/surfacefollow"
)

// Exercise real capsule execution and the production authorization, binding,
// effect, budget and MCP envelope. All HTTP and credentials are fixture-local.
func TestWorldHistoryMCP(t *testing.T) {
	d, root, base := contextMCPFixture(t)
	repo, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	part := historyPart(t, "world", 0, 1)
	d.follow = &surfaceFollow{config: surfacefollow.Config{Repos: []surfacefollow.Repo{{ID: "world", Repo: repo, Limit: 200}}}}
	injectFollow(d, historySnapshot(t, part))

	guide, err := os.ReadFile("../../docs/QUICKSTART.md")
	if err != nil {
		t.Fatal(err)
	}
	_, section, ok := strings.Cut(string(guide), "#### Opt-in merged history")
	if !ok {
		t.Fatal("history quickstart section missing")
	}
	section, _, _ = strings.Cut(section, "#### Opt-in episode context")
	payloads := regexp.MustCompile(`--data '([^']+)'`).FindAllStringSubmatch(section, -1)
	if len(payloads) != 1 {
		t.Fatalf("history quickstart payloads = %d, want one", len(payloads))
	}
	payload := payloads[0][1]
	grant := func(scope string, budget int64) broker.Capability {
		return contextGrant(broker.EffectWorkspaceRead, scope, budget, contextFarFuture)
	}
	var defaults []broker.Capability
	for _, effect := range seGrantEffects {
		defaults = append(defaults, contextGrant(effect, broker.WorkspaceScope, 1, contextFarFuture))
	}
	h := historyHandler{d, "ep1"}
	for _, tc := range []struct {
		name   string
		grants []broker.Capability
		tools  []string
	}{
		{"default", defaults, seDefaultToolNames},
		{"episode", []broker.Capability{grant("episode", 1)}, []string{"episode-status", "workspace-diff", "world-status"}},
		{"wildcard", []broker.Capability{grant("*", 1)}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			token, _ := contextSession(t, d, h.episode, contextNow, contextFarFuture, nil, tc.grants...)
			before := historyStateBytes(t, h)
			if list := contextMCPNames(t, d, token); !slices.Equal(list, tc.tools) {
				t.Fatalf("history scope census: got %v want %v", list, tc.tools)
			}
			wire := contextMCP(t, d, token, payload)
			if wire.Error == nil || wire.Error.Code != -32602 || wire.Error.Message != "unknown tool \"world-history\"" {
				t.Fatalf("direct call authorization refusal: %+v", wire)
			}
			assertHistoryUnchanged(t, h, before)
		})
	}
	start := contextStart(h.episode, base)
	start.Repo = repo
	token, _ := contextSession(t, d, h.episode, contextNow, contextFarFuture, start, grant("history", 1))
	if names := contextMCPNames(t, d, token); !slices.Equal(names, []string{"world-history"}) {
		t.Fatalf("history-only tools/list: %v", names)
	}
	spend := func(episode string) int64 {
		got, err := d.store.EffectSpend(boundedTestContext(t), episode)
		if err != nil || len(got) > 1 {
			t.Fatalf("history spend: %v %v", got, err)
		}
		return got[store.EffectKey{Effect: broker.EffectWorkspaceRead, Scope: historyScope}]
	}
	gitState := func() string {
		return contextGit(t, root, "rev-parse", "HEAD") + contextGit(t, root, "ls-files", "-s") + contextGit(t, root, "status", "--porcelain")
	}
	oldGit := gitState()
	assertIntact := func(want *store.EpisodeStart) {
		t.Helper()
		got, err := d.readEpisodeStart(boundedTestContext(t), h.episode)
		if err != nil || !bytes.Equal(mustMarshal(t, got), mustMarshal(t, want)) || gitState() != oldGit {
			t.Fatalf("history changed start or worktree: %v", err)
		}
	}
	for _, args := range []string{`{"pr":273.0}`, `{"pr":273e0}`, `{"row":"row-273","row":"row-274"}`, `{"path":"\uD800"}`} {
		body := fmt.Sprintf(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"world-history","arguments":%s}}`, args)
		wire := contextMCP(t, d, token, body)
		got := wire.Result.StructuredContent
		if wire.Error != nil || got["ok"] != false || got["refused"] != "HistoryArgumentsRefusal" ||
			len(worldOf(t, got).Effects) != 0 || spend(h.episode) != 0 {
			t.Fatalf("wire selector refusal %s: %+v", args, wire)
		}
		assertIntact(start)
	}
	t.Run("a2a-numeric-token", func(t *testing.T) {
		payload := `{"jsonrpc":"2.0","id":42,"method":"tasks/send","params":{"id":"history-lexical","metadata":{"skill_id":"world-history"},"message":{"role":"user","parts":[{"type":"data","data":{"pr":273.0}}]}}}`
		req := httptest.NewRequest(http.MethodPost, "/a2a/", strings.NewReader(payload))
		req.Header.Set("Authorization", "Bearer "+token)
		res := httptest.NewRecorder()
		d.Handler().ServeHTTP(res, req)
		var wire struct {
			Error  json.RawMessage
			Result struct {
				Artifacts []struct {
					Parts []struct{ Data map[string]any }
				}
			}
		}
		if res.Code != http.StatusOK || json.Unmarshal(res.Body.Bytes(), &wire) != nil ||
			wire.Error != nil || len(wire.Result.Artifacts) != 1 || len(wire.Result.Artifacts[0].Parts) != 1 {
			t.Fatalf("A2A history refusal envelope: %d %s", res.Code, res.Body)
		}
		got := wire.Result.Artifacts[0].Parts[0].Data
		if got["ok"] != false || got["refused"] != "HistoryArgumentsRefusal" ||
			len(worldOf(t, got).Effects) != 0 || spend(h.episode) != 0 {
			t.Fatalf("A2A wire selector refusal: %s", res.Body)
		}
		assertIntact(start)
	})
	wire := contextMCP(t, d, token, payload)
	out := wire.Result.StructuredContent
	if wire.Error != nil || wire.Result.IsError || out["ok"] != true || out["lookup"] != "row" ||
		out["total_indexed_matches"] != float64(1) ||
		!bytes.Contains(mustMarshal(t, out["states"]), []byte(part.Head)) {
		t.Fatalf("history QUICKSTART payload: %+v", wire)
	}
	world := worldOf(t, out)
	if len(world.Effects) != 1 || world.Effects[0].Status != "ok" || world.Effects[0].Record == nil {
		t.Fatalf("history effect receipt: %+v", world)
	}
	obj, found, err := d.store.GetObject(boundedTestContext(t), hashref.MustParse(*world.Effects[0].Record))
	rec, decErr := broker.DecodeRecord(obj.Payload)
	if err != nil || !found || decErr != nil || !rec.Allowed || rec.Failed || rec.Scope != "history" ||
		rec.Effect != broker.EffectWorkspaceRead || rec.Cost != 1 || rec.BudgetBefore != 1 || rec.BudgetAfter != 0 ||
		spend(h.episode) != 1 {
		t.Fatalf("history unit charge: %+v (%v / %v)", rec, err, decErr)
	}
	wire = contextMCP(t, d, token, payload)
	out = wire.Result.StructuredContent
	if wire.Error != nil || spend(h.episode) != 1 || len(worldOf(t, out).Effects) != 1 ||
		worldOf(t, out).Effects[0].Status != "denied" {
		t.Fatalf("history overspend refusal: %+v", wire)
	}
	assertIntact(start)

	const plain = "plain-history"
	plainRoot := filepath.Join(filepath.Dir(root), plain)
	if err := os.Mkdir(plainRoot, 0700); err != nil {
		t.Fatal(err)
	}
	contextRepo(t, plainRoot)
	plainToken, _, _, err := authority.MintBound(boundedTestContext(t), testCreds(t, d), plain,
		authority.ProfileBinding{}, []broker.Capability{grant("history", 1)}, contextFarFuture-contextNow, contextNow, nil)
	if err != nil {
		t.Fatal(err)
	}
	before := contextGit(t, plainRoot, "status", "--porcelain")
	wire = contextMCP(t, d, plainToken, payload)
	out = wire.Result.StructuredContent
	var block struct {
		Effects []struct{ Status, Reason string }
	}
	if wire.Error != nil || json.Unmarshal(mustMarshal(t, out["world"]), &block) != nil || len(block.Effects) != 1 ||
		block.Effects[0].Status != "failed" || block.Effects[0].Reason != "episode-context-refusal: HistoryIdentityUnavailable" {
		t.Fatalf("missing-start reason in MCP: %+v", wire)
	}
	if recorded, err := d.readEpisodeStart(boundedTestContext(t), plain); err != nil || recorded != nil ||
		contextGit(t, plainRoot, "status", "--porcelain") != before || spend(plain) != 1 {
		t.Fatalf("missing-start refusal changed episode state: %v %v", recorded, err)
	}
}
