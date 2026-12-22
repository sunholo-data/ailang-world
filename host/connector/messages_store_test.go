package connector

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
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
		"AILANG_MESSAGES_PROJECT", "AILANG_CLOUD_PROJECT", "GOOGLE_CLOUD_PROJECT", "AILANG_CONFIG", "AILANG_STATE_DIR", "FIRESTORE_EMULATOR_HOST"} {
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
