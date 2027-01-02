package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/broker"
)

func TestLaunchSharedVectors(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "scripts", "trial", "testdata", "launch_vectors.json"))
	if err != nil {
		t.Fatal(err)
	}
	var vectors struct {
		Contexts []struct {
			Name        string          `json:"name"`
			SessionSelf json.RawMessage `json:"session_self"`
			Addr        string          `json:"addr"`
			Expected    string          `json:"expected"`
		} `json:"contexts"`
		Prompts []struct {
			Task     string   `json:"task"`
			Commands []string `json:"commands"`
			Expected string   `json:"expected"`
		} `json:"prompts"`
		Developer struct {
			Context string `json:"context"`
			Value   string `json:"value"`
		} `json:"developer_instructions"`
	}
	if err := json.Unmarshal(data, &vectors); err != nil {
		t.Fatal(err)
	}
	if len(vectors.Contexts) != 6 || len(vectors.Prompts) < 3 {
		t.Fatal("empty vectors")
	}
	for _, c := range vectors.Contexts {
		got, err := launchContext(c.SessionSelf, c.Addr, strings.Repeat("a", 64))
		if err != nil || got != c.Expected {
			t.Errorf("%s: %v\ngot %q\nwant %q", c.Name, err, got, c.Expected)
		}
	}
	for _, p := range vectors.Prompts {
		if got := launchPrompt(p.Task, p.Commands); got != p.Expected {
			t.Errorf("prompt: %q != %q", got, p.Expected)
		}
	}
	if vectors.Developer.Context != vectors.Contexts[0].Expected {
		t.Fatal("developer context differs from first vector")
	}
	if got := pythonJSONString(vectors.Developer.Context); got != vectors.Developer.Value {
		t.Errorf("developer instructions: %s != %s", got, vectors.Developer.Value)
	}
	if _, err := launchContext([]byte(`{"episode":"secret"}`), "127.0.0.1:7644", "secret"); err == nil {
		t.Fatal("context token accepted")
	}
	if got := pythonJSONString("<>& · 🚀\x7f"); got != `"<>& \u00b7 \ud83d\ude80\u007f"` {
		t.Fatal(got)
	}
}

func TestLaunchArgvFloorGoldens(t *testing.T) {
	grants, err := sessionNewGrants("se-tools", nil, 50)
	if err != nil {
		t.Fatal(err)
	}
	var floor []broker.Capability
	for _, g := range grants {
		if g.Effect != broker.EffectWorkspaceDelete && g.Effect != broker.EffectWorkspaceExec {
			floor = append(floor, g)
		}
	}
	for _, agent := range []string{"claude", "codex"} {
		got := launchArgv(agent, "$M", "$P", "<void/ep>", "<private>/<ep>.mcp.json", "127.0.0.1:7644", "", "5.00", floor)
		// Row 228 adds workspace-search and workspace-list under Workspace.Read;
		// assert they are emitted for claude, then strip them when comparing
		// against the frozen row-93 eight-tool floor golden.
		if agent == "claude" {
			got = append([]string(nil), got...)
			for i := 0; i+1 < len(got); i++ {
				if got[i] == "--allowedTools" {
					if !strings.Contains(got[i+1], ",mcp__world__ailang-verify") {
						t.Fatalf("claude --allowedTools missing ailang-verify: %s", got[i+1])
					}
					got[i+1] = strings.ReplaceAll(got[i+1], ",mcp__world__ailang-verify", "")
					if !strings.Contains(got[i+1], ",mcp__world__workspace-search,mcp__world__workspace-list") {
						t.Fatalf("claude --allowedTools missing row 228 tools: %s", got[i+1])
					}
					got[i+1] = strings.ReplaceAll(got[i+1], ",mcp__world__workspace-search,mcp__world__workspace-list", "")
					for _, nativeTool := range []string{
						",mcp__world__workspace-read-image",
						",mcp__world__workspace-checkpoint-diff",
						",mcp__world__workspace-git",
						",mcp__world__episode-summary",
						",mcp__world__workspace-checkpoint",
						",mcp__world__workspace-restore",
					} {
						if !strings.Contains(got[i+1], nativeTool) {
							t.Fatalf("claude --allowedTools missing %s: %s", nativeTool, got[i+1])
						}
						got[i+1] = strings.ReplaceAll(got[i+1], nativeTool, "")
					}
				}
			}
		}
		data, err := os.ReadFile(filepath.Join("..", "..", "scripts", "floor", "testdata", "argv_"+agent+"_world.json"))
		if err != nil {
			t.Fatal(err)
		}
		// The goldens use one-space JSON indentation.
		var encoded bytes.Buffer
		encoder := json.NewEncoder(&encoded)
		encoder.SetEscapeHTML(false)
		encoder.SetIndent("", " ")
		_ = encoder.Encode(got)
		if encoded.String() != string(data) {
			t.Errorf("%s golden differs:\n%s", agent, encoded.String())
		}
		emptyModel := launchArgv(agent, "", "$P", "/void", "/private/mcp", "127.0.0.1:7644", "context", "", floor)
		for _, a := range emptyModel {
			if a == "-m" || a == "--model" || a == "--max-budget-usd" {
				t.Fatal("unexpected model/budget", emptyModel)
			}
		}
		if agent == "codex" && !reflect.DeepEqual(emptyModel[len(emptyModel)-3:], []string{"-c", "developer_instructions=\"context\"", "$P"}) {
			t.Fatal(emptyModel)
		}
	}
}

func TestLaunchArgvOmaAndMotoko(t *testing.T) {
	omaWithModel := launchArgv("oma", "claude-haiku-5-5", "fix bug", "/void", "/tmp/world.mcp.json", "127.0.0.1:7644", "", "", nil)
	wantOma := []string{"oma", "--mcp-only", "--json", "--mcp", "/tmp/world.mcp.json", "-m", "claude-haiku-5-5", "--", "fix bug"}
	if !reflect.DeepEqual(omaWithModel, wantOma) {
		t.Fatalf("oma argv = %q, want %q", omaWithModel, wantOma)
	}

	omaNoModel := launchArgv("oma", "", "fix bug", "/void", "", "127.0.0.1:7644", "", "", nil)
	wantOmaNoModel := []string{"oma", "--mcp-only", "--json", "--", "fix bug"}
	if !reflect.DeepEqual(omaNoModel, wantOmaNoModel) {
		t.Fatalf("oma no-model argv = %q, want %q", omaNoModel, wantOmaNoModel)
	}

	motokoArgv := launchArgv("motoko", "openrouter/anthropic/claude-haiku-4.5", "fix bug", "/void", "", "127.0.0.1:7644", "", "", nil)
	wantMotoko := []string{"motoko", "--headless", "fix bug"}
	if !reflect.DeepEqual(motokoArgv, wantMotoko) {
		t.Fatalf("motoko argv = %q, want %q", motokoArgv, wantMotoko)
	}
}
