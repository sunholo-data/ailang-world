package connector

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func messagesStoreConfig(t *testing.T, store string) *Config {
	t.Helper()
	cfg, err := parseMessagesStore(TransportAilangMessages, store)
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func parseMessagesStore(transport, store string) (*Config, error) {
	if store != "" {
		store = `"messages_store": ` + store + `,`
	}
	return ParseConfig([]byte(`{"schema": "world/connector/v1", "name": "ailang-messages", "transport": "` + transport + `",
		"command": ["/bin/false"], "url": "https://mcp.example.com/", ` + store + ` "tools": {"list_messages": {"mode": "read"},
		"read_message": {"mode": "read"}, "list_inboxes": {"mode": "read"}` + map[bool]string{true: `, "send_message": {"mode": "draft"}`}[transport == TransportAilangMessages] + `}}`))
}

func TestMessagesStoreConfig(t *testing.T) {
	const local, gcp = `{"backend": "local"}`, `{"backend": "gcp", "project": "world-messages"}`
	for store, want := range map[string]*MessagesStore{"": nil, "null": nil, local: {Backend: "local"}, gcp: {Backend: "gcp", Project: "world-messages"}} {
		cfg := messagesStoreConfig(t, store)
		if (cfg.MessagesStore == nil) != (want == nil) || (want != nil && *cfg.MessagesStore != *want) {
			t.Errorf("messages_store %s = %+v, want %+v", store, cfg.MessagesStore, want)
		}
	}
	for _, store := range []string{`{}`, `{"backend": "hybrid"}`, `{"backend": "LOCAL"}`, `{"backend": "gcp"}`, `{"backend": "local", "project": "world-messages"}`,
		`{"backend": "gcp", "project": "world-messages\n"}`, `{"backend": "gcp", "project": "YOUR-PROJECT-ID"}`} {
		if cfg, err := parseMessagesStore(TransportAilangMessages, store); cfg != nil || err == nil || !strings.Contains(err.Error(), "messages_store backend") {
			t.Errorf("messages_store %s = %v, %v, want a refusal naming the setting", store, cfg, err)
		}
	}
	for _, store := range []string{`"local"`, `{"backend": "local", "path": "/tmp/x.db"}`} {
		if cfg, err := parseMessagesStore(TransportAilangMessages, store); cfg != nil || err == nil {
			t.Errorf("messages_store %s = %v, %v, want a decode refusal", store, cfg, err)
		}
	}
	for _, transport := range []string{TransportStdio, TransportGHRead, TransportWorldInspect, TransportDocparse, TransportHTTP} {
		if _, err := parseMessagesStore(transport, ""); err != nil {
			t.Errorf("%s control without the setting: %v", transport, err)
		}
		if cfg, err := parseMessagesStore(transport, local); cfg != nil || err == nil || !strings.Contains(err.Error(), "messages_store is only valid") {
			t.Errorf("%s with messages_store = %v, %v, want a transport refusal", transport, cfg, err)
		}
	}
}

func TestMessagesStoreUnsetRefuses(t *testing.T) {
	const inbox, other = "mission-world", messagesScopePrefix + "other"
	invalid := messagesStoreConfig(t, "")
	invalid.MessagesStore = &MessagesStore{Backend: "gcp"}
	for name, cfg := range map[string]*Config{"unset": messagesStoreConfig(t, ""), "built without ParseConfig": invalid} {
		for _, tc := range []struct{ tool, scope string }{
			{"list_messages", messagesReadScopePrefix + inbox},
			{"read_message", messagesReadScopePrefix + inbox},
			{"list_inboxes", messagesScopePrefix + "read"},
			{"list_inboxes", messagesScopePrefix + "list_inboxes"},
		} {
			for _, row := range []struct {
				scope  string
				budget int
				want   string
			}{{tc.scope, 2, "messages_store"}, {tc.scope, 0, "messages_store"}, {other, 2, "not granted"}} {
				t.Run(fmt.Sprint(name, "/", tc.tool, "/", row.scope, "/", row.budget), func(t *testing.T) {
					gw, calls := newMessagesTestGateway(t, cfg, Grant{Scope: row.scope, Budget: row.budget}, Grant{Scope: other, Budget: 3})
					budgets := maps.Clone(gw.budgets)
					var args map[string]any
					if tc.tool != "list_inboxes" {
						args = messagesContentArgs(tc.tool, inbox)
					}
					rec, err := gw.Call(t.Context(), EpisodeContext{}, cfg.Name, tc.tool, args)
					if rec != nil || err == nil || errors.Is(err, MessagesStoreUnset) != (row.want == "messages_store") || !strings.Contains(err.Error(), row.want) {
						t.Errorf("record=%v err=%v, want a refusal with %q", rec, err, row.want)
					}
					unlocked := make(chan struct{})
					go func() { gw.ProjectedTools(); close(unlocked) }()
					select {
					case <-unlocked:
					case <-time.After(5 * time.Second):
						t.Fatal("the refusal left the gateway locked")
					}
					if len(*calls) != 0 || !maps.Equal(gw.budgets, budgets) {
						t.Errorf("calls=%v budgets=%v, want zero calls and %v", *calls, gw.budgets, budgets)
					}
				})
			}
		}
		t.Run(name+"/arguments before store", func(t *testing.T) {
			gw, _ := newMessagesTestGateway(t, cfg, Grant{Scope: messagesReadScopePrefix + inbox, Budget: 1})
			args := messagesContentArgs("list_messages", inbox)
			args["from"] = "someone"
			if _, err := gw.Call(t.Context(), EpisodeContext{}, cfg.Name, "list_messages", args); !errors.Is(err, MessagesArgumentsRefused) {
				t.Errorf("err = %v, want the argument refusal ahead of the store refusal", err)
			}
		})
		t.Run(name+"/draft and projection", func(t *testing.T) {
			draft := messagesScopePrefix + "inbox-draft:" + inbox
			gw, calls := newMessagesTestGateway(t, cfg, Grant{Scope: draft, Budget: 1}, Grant{Scope: messagesReadScopePrefix + inbox, Budget: 1}, Grant{Scope: messagesScopePrefix + "read", Budget: 1})
			checkMessagesProjection(t, gw, "list_inboxes", "list_messages", "read_message", "send_message")
			for _, tool := range gw.ProjectedTools() {
				if strings.Contains(tool.Description, "messages_store") != (tool.Tool != "send_message") {
					t.Errorf("%s description = %q, want the missing setting named on each read tool only", tool.Tool, tool.Description)
				}
			}
			rec, err := gw.Call(t.Context(), EpisodeContext{EpisodeID: "ep-draft"}, cfg.Name, "send_message", map[string]any{"inbox": inbox, "message": "hi"})
			if err != nil || rec == nil || rec.Draft == nil || len(*calls) != 0 || gw.budgets[draft] != 0 {
				t.Errorf("draft record=%v err=%v calls=%v budgets=%v, want a proposal that never opens the store", rec, err, *calls, gw.budgets)
			}
		})
		t.Run(name+"/default runner", func(t *testing.T) {
			if out, err := callAilangMessages(t.Context(), cfg, nil, messagesEnvStandIn(t), "list_inboxes", nil, nil); out != "" || err != MessagesStoreUnset {
				t.Errorf("out=%q err=%v, want no child without a named store", out, err)
			}
		})
	}
	t.Run("same tool names on another transport", func(t *testing.T) {
		cfg, err := parseMessagesStore(TransportGHRead, "")
		if err != nil {
			t.Fatal(err)
		}
		gw, _ := newMessagesTestGateway(t, cfg, Grant{Scope: messagesScopePrefix + "read", Budget: 1})
		_, err = gw.Call(t.Context(), EpisodeContext{}, cfg.Name, "list_inboxes", nil)
		if tools := gw.ProjectedTools(); len(tools) != 3 || tools[0].Description != "" || errors.Is(err, MessagesStoreUnset) {
			t.Errorf("projected=%v err=%v, want no messages_store rule outside ailang-messages", tools, err)
		}
	})
}

func messagesEnvStandIn(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "archived-ailang")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n/usr/bin/env > \"$0.env\"\nprintf '[]'\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	return bin
}

func TestMessagesChildStoreEnvironment(t *testing.T) {
	for _, name := range []string{"AILANG_STORAGE", "AILANG_STORAGE_MESSAGING", "AILANG_STORAGE_COORDINATOR", "AILANG_STORAGE_OBSERVATORY", "AILANG_MESSAGES_STORE",
		"AILANG_MESSAGES_PROJECT", "AILANG_CLOUD_PROJECT", "GOOGLE_CLOUD_PROJECT", "AILANG_CONFIG", "AILANG_STATE_DIR", "FIRESTORE_EMULATOR_HOST", "GOOGLE_APPLICATION_CREDENTIALS"} {
		t.Setenv(name, "ambient-daemon-value")
	}
	const inbox = "mission-world"
	for store, want := range map[string][]string{
		`{"backend": "local"}`:                            {"AILANG_STORAGE_MESSAGING=local"},
		`{"backend": "gcp", "project": "world-messages"}`: {"AILANG_MESSAGES_PROJECT=world-messages", "AILANG_STORAGE_MESSAGING=gcp"},
	} {
		for tool, scope := range map[string]string{"list_inboxes": messagesScopePrefix + "read", "list_messages": messagesReadScopePrefix + inbox} {
			t.Run(want[len(want)-1]+"/"+tool, func(t *testing.T) {
				cfg := messagesStoreConfig(t, store)
				cfg.Secrets = map[string]SecretSpec{"AILANG_MESSAGES_PROJECT": {Provider: SecretProviderFile0600, Path: writeSecretFile(t, t.TempDir(), "project.token", "secret-project", 0o600)}}
				gw, _ := newMessagesTestGateway(t, cfg, Grant{Scope: scope, Budget: 1})
				bin := messagesEnvStandIn(t)
				gw.SetMessagesBinary(bin)
				gw.SetMessagesRunner(nil)
				var args map[string]any
				if tool == "list_messages" {
					args = messagesContentArgs(tool, inbox)
				}
				if _, err := gw.Call(t.Context(), EpisodeContext{}, cfg.Name, tool, args); err != nil {
					t.Fatal(err)
				}
				raw, err := os.ReadFile(bin + ".env")
				if err != nil {
					t.Fatal(err)
				}
				var got []string
				for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
					name, _, _ := strings.Cut(line, "=")
					// The first six are buildConnectorEnv's; the rest are set by /bin/sh itself.
					if !slices.Contains([]string{"PATH", "HOME", "USER", "TMPDIR", "LANG", "LC_ALL", "PWD", "OLDPWD", "SHLVL", "_"}, name) {
						got = append(got, line)
					}
				}
				slices.Sort(got)
				if !slices.Equal(got, want) {
					t.Errorf("child store environment = %q, want exactly %q", got, want)
				}
			})
		}
	}
}

func TestMessagesQuickstartExamples(t *testing.T) {
	const placeholder, project = "YOUR-PROJECT-ID", "world-messages"
	guide, err := os.ReadFile(filepath.Join("..", "..", "docs", "QUICKSTART.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, section, ok := strings.Cut(string(guide), "#### Opt-in agent messages\n")
	section, _, end := strings.Cut(section, "\n### 9. ")
	if !ok || !end {
		t.Fatal("the messages section is missing from QUICKSTART")
	}
	readme, err := os.ReadFile(filepath.Join("..", "..", "apps", "world-assistant", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	setting := regexp.MustCompile(`\.messages_store = (\{[^}]*\})`)
	stores := setting.FindStringSubmatch(section)
	if inReadme := setting.FindStringSubmatch(string(readme)); stores == nil || !slices.Equal(stores, inReadme) {
		t.Fatalf("messages_store examples: QUICKSTART %q, README %q, want one shared example", stores, inReadme)
	}
	if cfg, err := parseMessagesStore(TransportAilangMessages, stores[1]); cfg != nil || err == nil {
		t.Errorf("the unedited placeholder loaded: %v, %v", cfg, err)
	}
	cfg := messagesStoreConfig(t, strings.ReplaceAll(stores[1], placeholder, project))
	for _, want := range []string{`.tools.send_message = {"mode":"draft"}`, "attended — pending first verbatim run", "over 3072 bytes, do not grant reads",
		`"$TOOL" messages read --peek --json msg_doesnotexist`, "export TOOL=$HOME/.pinned-ailang-tools/v1.5.0/ailang", "--db /tmp/world-demo.db --ailang-bin $PIN",
		"--tool-ailang-bin $TOOL --connectors-dir ~/.ailang-world/connectors", "--repo /tmp/qs-msg-proj"} {
		if !strings.Contains(section, want) {
			t.Errorf("the messages section of QUICKSTART lost %q", want)
		}
	}
	if scope := messagesReadScopePrefix + "mission-world"; !strings.Contains(string(readme), "`"+scope+"`") {
		t.Errorf("README does not name the read grant %q", scope)
	}
	if want := strings.ReplaceAll(strings.Join(cfg.MessagesStore.env(), " "), project, placeholder); !strings.Contains(section, "\n  "+want+" \\\n") {
		t.Errorf("the activation check does not run with the child's selection %q", want)
	}

	var grants []Grant
	for _, m := range regexp.MustCompile(`--grant 'Mcp\.Call=(\S+):(\d+)'`).FindAllStringSubmatch(section, -1) {
		budget, err := strconv.Atoi(m[2])
		if err != nil {
			t.Fatal(err)
		}
		grants = append(grants, Grant{Scope: m[1], Budget: budget})
	}
	gw, calls := newMessagesTestGateway(t, cfg, grants...)
	var tools []string
	for _, m := range regexp.MustCompile(`'(\{"jsonrpc":[^']+\})'`).FindAllStringSubmatch(section, -1) {
		var req struct {
			Params struct {
				Name      string         `json:"name"`
				Arguments map[string]any `json:"arguments"`
			} `json:"params"`
		}
		if err := json.Unmarshal([]byte(strings.Replace(m[1], `"id":$id`, `"id":"msg-42"`, 1)), &req); err != nil {
			t.Fatalf("payload %s: %v", m[1], err)
		}
		tool := strings.TrimPrefix(req.Params.Name, "connector__ailang-messages__")
		tools = append(tools, tool)
		rec, err := gw.Call(t.Context(), EpisodeContext{EpisodeID: "msgs1"}, cfg.Name, tool, req.Params.Arguments)
		if err != nil || rec == nil || (tool == "send_message") != (rec.Draft != nil) {
			t.Errorf("documented %s call = %v, %v", tool, rec, err)
		}
	}
	if want := []string{"list_inboxes", "list_messages", "read_message", "send_message"}; !slices.Equal(tools, want) {
		t.Errorf("documented calls = %q, want %q", tools, want)
	}
	want := [][]string{{"messages", "inboxes", "--json"}, {"messages", "list", "--inbox", "mission-world", "--unread", "--limit", "5", "--json"}, {"messages", "read", "--peek", "--json", "msg-42"}}
	if !reflect.DeepEqual(*calls, want) {
		t.Errorf("documented argv = %q, want %q", *calls, want)
	}
}
