package daemon

import (
	"encoding/json"
	"net/http"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/broker"
)

// Exercise publication, session admission and the real HTTP projection, not a reconstructed payload.
// The historical test name is retained for existing verification selectors.
func TestSeToolsDescriptorLiveExactEight(t *testing.T) {
	r := newSeRig(t)
	grants := []broker.Capability{
		contextGrant(broker.EffectWorkspaceExecLong, broker.WorkspaceScope, 20, contextFarFuture),
		contextGrant(broker.EffectAilangDiscover, broker.SkillScope, 20, contextFarFuture),
		contextGrant(broker.EffectWorkspaceRead, episodeScope, 20, contextFarFuture),
		contextGrant(broker.EffectWorkspaceRead, historyScope, 20, contextFarFuture),
	}
	for _, effect := range seGrantEffects {
		grants = append(grants, contextGrant(effect, broker.WorkspaceScope, 20, contextFarFuture))
	}
	token, _ := contextSession(t, r.d, "ep1", contextNow, contextFarFuture, nil, grants...)
	code, raw := r.post("/mcp/", token, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	payload := strings.TrimSpace(strings.TrimPrefix(string(raw), "event: message\ndata: "))
	var wire struct {
		Result struct {
			Tools []map[string]any `json:"tools"`
		} `json:"result"`
		Error any `json:"error"`
	}
	if code != http.StatusOK || json.Unmarshal([]byte(payload), &wire) != nil || wire.Error != nil {
		t.Fatalf("live tools/list: HTTP %d %s", code, raw)
	}
	manifest, err := os.ReadFile(seToolsManifest)
	if err != nil {
		t.Fatal(err)
	}
	var entries []map[string]any
	if err := json.Unmarshal(manifest, &entries); err != nil {
		t.Fatal(err)
	}
	expected := map[string]map[string]any{}
	for _, e := range entries {
		expected[e["id"].(string)] = map[string]any{"name": e["id"], "description": e["description"], "inputSchema": e["inputSchema"], "outputSchema": e["outputSchema"]}
	}
	names := seToolNames
	nativeTools := map[string]bool{
		"workspace-read-image":      true,
		"workspace-checkpoint":      true,
		"workspace-restore":         true,
		"workspace-checkpoint-diff": true,
		"workspace-git":             true,
		"episode-summary":           true,
	}
	if len(wire.Result.Tools) != len(names)+len(nativeTools) {
		t.Fatalf("live exact census: %d tools, want %d (+%d native workspace tools)", len(wire.Result.Tools), len(names)+len(nativeTools), len(nativeTools))
	}
	seen := map[string]bool{}
	for _, tool := range wire.Result.Tools {
		name, _ := tool["name"].(string)
		if nativeTools[name] {
			if seen[name] || tool["description"] == "" || tool["inputSchema"] == nil {
				t.Fatalf("native %s descriptor invalid: %+v", name, tool)
			}
			seen[name] = true
			continue
		}
		if seen[name] || !reflect.DeepEqual(tool, expected[name]) {
			t.Fatalf("live descriptor equality (description/name/input/output): %s", name)
		}
		seen[name] = true
	}
	for name := range nativeTools {
		if !seen[name] {
			t.Fatalf("live exact census: missing native %s", name)
		}
	}
	for _, name := range names {
		if !seen[name] {
			t.Fatalf("live exact census: missing %s", name)
		}
	}
	// Opt-in bank retains the exact SSE wire, separately from canonical descriptor size.
	if path := os.Getenv("WORLD_DESCRIPTOR_WIRE_CAPTURE"); path != "" {
		if err := os.WriteFile(path, raw, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Logf("live tools/list: exactly %d descriptors; wire bytes=%d", len(names), len(raw))
	t.Log("each description and complete input/output schema equals published manifest")
}
