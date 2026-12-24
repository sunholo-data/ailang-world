package daemon

import (
	"bytes"
	"context"
	"errors"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/connector"
)

func TestParseGitRemoteOwnerRepo(t *testing.T) {
	cases := []struct {
		raw       string
		wantOwner string
		wantRepo  string
	}{
		{"https://github.com/sunholo-data/sunholo-platform.git", "sunholo-data", "sunholo-platform"},
		{"https://github.com/sunholo-data/ailang-world", "sunholo-data", "ailang-world"},
		{"git@github.com:sunholo-data/sunholo-platform.git", "sunholo-data", "sunholo-platform"},
		{"git@gitlab.com:acme/sub/my-repo.git", "acme/sub", "my-repo"},
		{"https://codeberg.org/org/proj.git/", "org", "proj"},
		{"", "", ""},
		{"/local/path/only", "", ""},
	}
	for _, tc := range cases {
		o, r := parseGitRemoteOwnerRepo(tc.raw)
		if o != tc.wantOwner || r != tc.wantRepo {
			t.Errorf("parseGitRemoteOwnerRepo(%q) = (%q, %q), want (%q, %q)", tc.raw, o, r, tc.wantOwner, tc.wantRepo)
		}
	}
}

func TestDaemonConnectorsMCPProjectionAndRepoPinning(t *testing.T) {
	tmp := t.TempDir()
	connDir := filepath.Join(tmp, "connectors")
	wsRoot := filepath.Join(tmp, "ws")
	epDir := filepath.Join(wsRoot, "ep-conn-1")
	if err := os.MkdirAll(connDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(epDir, 0o700); err != nil {
		t.Fatal(err)
	}
	// Seed a real git repo in epDir with an origin remote so repo pinning derives owner/repo.
	for _, args := range [][]string{
		{"init", "-q", epDir},
		{"-C", epDir, "remote", "add", "origin", "https://github.com/sunholo-data/sunholo-platform.git"},
	} {
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v (%s)", args, err, out)
		}
	}
	connFile := filepath.Join(connDir, "github-read.json")
	if err := os.WriteFile(connFile, []byte(`{
		"schema": "world/connector/v1",
		"name": "github-read",
		"transport": "gh-read",
		"tools": {
			"list_issues": {
				"mode": "read",
				"pin_args": {"owner": "${episode.repo_owner}", "repo": "${episode.repo_name}"}
			}
		}
	}`), 0o600); err != nil {
		t.Fatal(err)
	}

	var logBuf bytes.Buffer
	dbPath := filepath.Join(tmp, "world.db")
	credPath := filepath.Join(tmp, "credentials.db")
	d, err := New(boundedTestContext(t), Config{
		BindHost:        "127.0.0.1",
		DBPath:          dbPath,
		CredentialsPath: credPath,
		WorkspaceRoot:   wsRoot,
		ConnectorsDir:   connDir,
		ErrorLog:        &logBuf,
	})
	if err != nil {
		t.Fatalf("daemon.New: %v", err)
	}
	defer d.Close()

	var gotGHArgs []string
	d.connectors.setGHRunner(func(_ context.Context, args []string) (string, error) {
		gotGHArgs = append([]string(nil), args...)
		return `[{"number":151,"title":"Drive importer"}]`, nil
	})

	// Mint two sessions: one WITH Mcp.Call grant, one WITHOUT.
	now := time.Now().Unix()
	tokWith, _, _, err := authority.Mint(boundedTestContext(t), testCreds(t, d), "ep-conn-1",
		[]broker.Capability{{Effect: EffectMcpCall, Scope: "connector:github-read:read", Budget: 2}},
		3600, now, nil)
	if err != nil {
		t.Fatal(err)
	}
	tokWithout, _, _, err := authority.Mint(boundedTestContext(t), testCreds(t, d), "ep-conn-1",
		[]broker.Capability{{Effect: "Workspace.Read", Scope: "worktree", Budget: 10}},
		3600, now, nil)
	if err != nil {
		t.Fatal(err)
	}

	handler := d.Handler()
	postMCP := func(tok, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", "/mcp/", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		return w
	}

	// 1. Session WITHOUT Mcp.Call grant does NOT see the connector tool.
	noGrant := postMCP(tokWithout, `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`)
	if noGrant.Code != 200 || strings.Contains(noGrant.Body.String(), "connector__github-read") {
		t.Fatalf("ungranted session saw connector tool (HTTP %d): %s", noGrant.Code, noGrant.Body.String())
	}

	// 2. Session WITH Mcp.Call grant sees connector__github-read__list_issues.
	withGrant := postMCP(tokWith, `{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}`)
	if withGrant.Code != 200 || !strings.Contains(withGrant.Body.String(), `"connector__github-read__list_issues"`) {
		t.Fatalf("granted session missing connector tool (HTTP %d): %s", withGrant.Code, withGrant.Body.String())
	}

	// 3. tools/call derives sunholo-data/sunholo-platform from the worktree's git origin!
	callResp := postMCP(tokWith, `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"connector__github-read__list_issues","arguments":{"limit":5}}}`)
	if callResp.Code != 200 || !strings.Contains(callResp.Body.String(), "Drive importer") || !strings.Contains(callResp.Body.String(), connector.TruthClaimed) {
		t.Fatalf("tools/call failed (HTTP %d): %s", callResp.Code, callResp.Body.String())
	}
	if !strings.Contains(strings.Join(gotGHArgs, " "), "-R sunholo-data/sunholo-platform") {
		t.Fatalf("expected repo-pinned gh args from worktree origin, got %v", gotGHArgs)
	}
}

func TestDaemonMessagesUsesPinnedToolBinary(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "archive", "ailang")
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	relative, err := filepath.Rel(cwd, bin)
	if err != nil {
		t.Fatal(err)
	}
	const name = "ailang-messages"
	for _, tc := range []struct{ name, bin string }{{"absolute", bin}, {"relative", relative}} {
		t.Run(tc.name, func(t *testing.T) {
			dc := newDaemonConnectors("", &workspaceTools{bin: tc.bin}, nil)
			dc.store = newMessagesTestStore(t)
			dc.configs = []*connector.Config{{Name: name, Transport: connector.TransportAilangMessages, MessagesStore: &connector.MessagesStore{Backend: "local"},
				Tools: map[string]connector.ToolSpec{"list_inboxes": {Mode: connector.ModeRead}}}}
			binding := &authority.SessionBinding{EpisodeID: "ep-pin", Caps: []broker.Capability{
				{Effect: EffectMcpCall, Scope: "connector:" + name + ":read", Budget: 1},
			}}
			calls := 0
			dc.gatewayFor(binding).SetMessagesRunner(func(_ context.Context, got string, args []string) (string, error) {
				calls++
				if got != bin || !filepath.IsAbs(got) || !slices.Equal(args, []string{"messages", "inboxes", "--json"}) {
					t.Fatalf("runner binary = %q, want %q, args = %v", got, bin, args)
				}
				return "[]", nil
			})
			if rec, err := dc.Call(context.Background(), binding, name, "list_inboxes", nil); err != nil || rec == nil || rec.Response != "[]" || calls != 1 {
				t.Fatalf("archive path %q: record = %v, error = %v, calls = %d", tc.bin, rec, err, calls)
			}
		})
	}
	t.Run("empty", func(t *testing.T) { // filepath.Abs("") is the CWD, so the daemon must not hand it over
		dc := newDaemonConnectors("", &workspaceTools{}, nil)
		dc.store = newMessagesTestStore(t)
		dc.configs = []*connector.Config{{Name: name, Transport: connector.TransportAilangMessages, MessagesStore: &connector.MessagesStore{Backend: "local"},
			Tools: map[string]connector.ToolSpec{"list_inboxes": {Mode: connector.ModeRead}}}}
		binding := &authority.SessionBinding{EpisodeID: "ep-pin-empty", Caps: []broker.Capability{
			{Effect: EffectMcpCall, Scope: "connector:" + name + ":read", Budget: 1},
		}}
		calls := 0
		dc.gatewayFor(binding).SetMessagesRunner(func(context.Context, string, []string) (string, error) { calls++; return "[]", nil })
		if rec, err := dc.Call(context.Background(), binding, name, "list_inboxes", nil); !errors.Is(err, connector.MessagesBinaryUnavailable) || rec != nil || calls != 0 {
			t.Fatalf("empty archive path: record = %v, error = %v, calls = %d, want MessagesBinaryUnavailable and no run", rec, err, calls)
		}
	})
	t.Run("config messages_bin overrides tool binary", func(t *testing.T) {
		opsBin := filepath.Join(t.TempDir(), "ailang-ops")
		for _, wsBin := range []string{bin, ""} {
			dc := newDaemonConnectors("", &workspaceTools{bin: wsBin}, nil)
			dc.store = newMessagesTestStore(t)
			dc.configs = []*connector.Config{{
				Name:           name,
				Transport:      connector.TransportAilangMessages,
				MessagesStore:  &connector.MessagesStore{Backend: "local"},
				MessagesBinary: opsBin,
				Tools:          map[string]connector.ToolSpec{"list_inboxes": {Mode: connector.ModeRead}},
			}}
			binding := &authority.SessionBinding{EpisodeID: "ep-ops-override", Caps: []broker.Capability{
				{Effect: EffectMcpCall, Scope: "connector:" + name + ":read", Budget: 1},
			}}
			calls := 0
			dc.gatewayFor(binding).SetMessagesRunner(func(_ context.Context, got string, args []string) (string, error) {
				calls++
				if got != opsBin || !slices.Equal(args, []string{"messages", "inboxes", "--json"}) {
					t.Fatalf("runner binary = %q, want %q, args = %v", got, opsBin, args)
				}
				return "[]", nil
			})
			if rec, err := dc.Call(context.Background(), binding, name, "list_inboxes", nil); err != nil || rec == nil || rec.Response != "[]" || calls != 1 {
				t.Fatalf("wsBin=%q: record = %v, error = %v, calls = %d", wsBin, rec, err, calls)
			}
		}
	})
}
