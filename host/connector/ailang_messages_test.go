package connector

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestAilangMessagesParseConfig(t *testing.T) {
	cfg, err := ParseConfig([]byte(`{
		"schema": "world/connector/v1",
		"name": "ailang-messages",
		"transport": "ailang-messages",
		"timeout_ms": 10000,
		"tools": {
			"list_messages": {"mode": "read"},
			"read_message": {"mode": "read"},
			"list_inboxes": {"mode": "read"},
			"ack_message": {"mode": "write"},
			"send_message": {"mode": "write"}
		}
	}`))
	if err != nil {
		t.Fatalf("ParseConfig: %v", err)
	}
	if cfg.Transport != TransportAilangMessages {
		t.Fatalf("transport = %q, want %q", cfg.Transport, TransportAilangMessages)
	}
	if len(cfg.Tools) != 5 {
		t.Fatalf("tools len = %d, want 5", len(cfg.Tools))
	}
}

func TestWorldAssistantMessagesConnectorConfigIsValid(t *testing.T) {
	path := filepath.Join("..", "..", "apps", "world-assistant", "ailang-messages.connector.json")
	cfg, err := LoadConfig(path, "")
	if err != nil {
		t.Fatalf("LoadConfig(%s): %v", path, err)
	}
	if cfg.Name != "ailang-messages" {
		t.Errorf("name = %q, want ailang-messages", cfg.Name)
	}
	if cfg.Transport != TransportAilangMessages {
		t.Errorf("transport = %q, want %q", cfg.Transport, TransportAilangMessages)
	}
	for _, wantTool := range []string{"list_messages", "read_message", "list_inboxes"} {
		spec, ok := cfg.Tools[wantTool]
		if !ok {
			t.Errorf("missing expected tool %q", wantTool)
			continue
		}
		if spec.Mode != ModeRead {
			t.Errorf("tool %q mode = %q, want %q", wantTool, spec.Mode, ModeRead)
		}
	}
	if len(cfg.Tools) != 3 {
		t.Errorf("expected read-only starter config with 3 tools, got %d", len(cfg.Tools))
	}
}

func TestReadMessageArgvPeeksFlagsFirst(t *testing.T) {
	const id = "msg-42"
	want := []string{"messages", "read", "--peek", "--json", id}
	if got := readMessageArgv(id); !reflect.DeepEqual(got, want) {
		t.Errorf("readMessageArgv(%q) = %q, want %q", id, got, want)
	}
	got, err := messagesArgv("read_message", map[string]any{"id": id})
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("messagesArgv(read_message) = %q, %v, want %q, nil", got, err, want)
	}
}

func TestAilangMessagesAllToolsAndArgValidation(t *testing.T) {
	cfg, err := ParseConfig([]byte(`{
		"schema": "world/connector/v1",
		"name": "ailang-messages",
		"transport": "ailang-messages",
		"tools": {
			"list_messages": {"mode": "read"},
			"read_message": {"mode": "read"},
			"list_inboxes": {"mode": "read"},
			"ack_message": {"mode": "write"},
			"send_message": {"mode": "write"}
		}
	}`))
	if err != nil {
		t.Fatal(err)
	}

	gw, err := NewGateway([]*Config{cfg}, []Grant{
		{Scope: "connector:ailang-messages:read", Budget: 20},
		{Scope: "connector:ailang-messages:ack_message", Budget: 5},
		{Scope: "connector:ailang-messages:send_message", Budget: 5},
	})
	if err != nil {
		t.Fatal(err)
	}

	var gotArgs []string
	gw.SetMessagesRunner(func(ctx context.Context, args []string) (string, error) {
		gotArgs = append([]string(nil), args...)
		return `{"ok":true}`, nil
	})
	epCtx := EpisodeContext{EpisodeID: "ep-msg"}

	// 1. list_messages default args.
	rec, err := gw.Call(context.Background(), epCtx, "ailang-messages", "list_messages", nil)
	if err != nil {
		t.Fatalf("list_messages default: %v", err)
	}
	if rec.Truth != TruthClaimed {
		t.Fatalf("Truth = %q, want %q", rec.Truth, TruthClaimed)
	}
	want := []string{"messages", "list", "--limit", "20", "--json"}
	if !reflect.DeepEqual(gotArgs, want) {
		t.Fatalf("list_messages default args = %v, want %v", gotArgs, want)
	}

	// 2. list_messages with inbox, unread, and clamped limit (> 100 -> 100).
	if _, err := gw.Call(context.Background(), epCtx, "ailang-messages", "list_messages", map[string]any{
		"inbox":  "mission-world",
		"unread": true,
		"limit":  500,
	}); err != nil {
		t.Fatalf("list_messages full: %v", err)
	}
	want = []string{"messages", "list", "--inbox", "mission-world", "--unread", "--limit", "100", "--json"}
	if !reflect.DeepEqual(gotArgs, want) {
		t.Fatalf("list_messages full args = %v, want %v", gotArgs, want)
	}

	// 3. list_messages limit lower clamp (< 1 -> 1).
	if _, err := gw.Call(context.Background(), epCtx, "ailang-messages", "list_messages", map[string]any{"limit": -5}); err != nil {
		t.Fatalf("list_messages min clamp: %v", err)
	}
	want = []string{"messages", "list", "--limit", "1", "--json"}
	if !reflect.DeepEqual(gotArgs, want) {
		t.Fatalf("list_messages min clamp args = %v, want %v", gotArgs, want)
	}

	// 4. read_message.
	if _, err := gw.Call(context.Background(), epCtx, "ailang-messages", "read_message", map[string]any{"id": "msg-42"}); err != nil {
		t.Fatalf("read_message: %v", err)
	}
	want = []string{"messages", "read", "--peek", "--json", "msg-42"}
	if !reflect.DeepEqual(gotArgs, want) {
		t.Fatalf("read_message args = %v, want %v", gotArgs, want)
	}

	// 5. list_inboxes.
	if _, err := gw.Call(context.Background(), epCtx, "ailang-messages", "list_inboxes", nil); err != nil {
		t.Fatalf("list_inboxes: %v", err)
	}
	want = []string{"messages", "inboxes", "--json"}
	if !reflect.DeepEqual(gotArgs, want) {
		t.Fatalf("list_inboxes args = %v, want %v", gotArgs, want)
	}

	// 6. ack_message.
	if _, err := gw.Call(context.Background(), epCtx, "ailang-messages", "ack_message", map[string]any{"id": "msg-42"}); err != nil {
		t.Fatalf("ack_message: %v", err)
	}
	want = []string{"messages", "ack", "msg-42"}
	if !reflect.DeepEqual(gotArgs, want) {
		t.Fatalf("ack_message args = %v, want %v", gotArgs, want)
	}

	// 7. send_message with title and from.
	if _, err := gw.Call(context.Background(), epCtx, "ailang-messages", "send_message", map[string]any{
		"inbox":   "mission-world",
		"message": "Wave 3 ready",
		"title":   "Status update",
		"from":    "world-assistant",
	}); err != nil {
		t.Fatalf("send_message: %v", err)
	}
	want = []string{"messages", "send", "mission-world", "Wave 3 ready", "--title", "Status update", "--from", "world-assistant"}
	if !reflect.DeepEqual(gotArgs, want) {
		t.Fatalf("send_message args = %v, want %v", gotArgs, want)
	}

	// 8. Argument validation refusals.
	badCalls := []struct {
		name string
		tool string
		args map[string]any
		sub  string
	}{
		{"list_messages leading dash inbox", "list_messages", map[string]any{"inbox": "--all"}, "must not start with '-'"},
		{"list_messages control char inbox", "list_messages", map[string]any{"inbox": "foo\nbar"}, "control characters"},
		{"read_message missing id", "read_message", map[string]any{}, "missing required argument"},
		{"read_message leading dash id", "read_message", map[string]any{"id": "-x"}, "must not start with '-'"},
		{"ack_message missing id", "ack_message", map[string]any{}, "missing required argument"},
		{"ack_message leading dash id", "ack_message", map[string]any{"id": "--all"}, "must not start with '-'"},
		{"send_message missing inbox", "send_message", map[string]any{"message": "hi"}, "missing required argument"},
		{"send_message missing message", "send_message", map[string]any{"inbox": "mission-world"}, "missing required argument"},
		{"send_message leading dash inbox", "send_message", map[string]any{"inbox": "-evil", "message": "hi"}, "must not start with '-'"},
	}
	for _, tc := range badCalls {
		t.Run(tc.name, func(t *testing.T) {
			_, err := gw.Call(context.Background(), epCtx, "ailang-messages", tc.tool, tc.args)
			if err == nil || !strings.Contains(err.Error(), tc.sub) {
				t.Fatalf("got err=%v, want substring %q", err, tc.sub)
			}
		})
	}
}

func TestAilangMessagesPinArgsBudgetAndModeGating(t *testing.T) {
	cfg, err := ParseConfig([]byte(`{
		"schema": "world/connector/v1",
		"name": "ailang-messages",
		"transport": "ailang-messages",
		"tools": {
			"list_messages": {
				"mode": "read",
				"pin_args": {"inbox": "mission-world"}
			},
			"ack_message": {"mode": "write"},
			"send_message": {"mode": "write"}
		}
	}`))
	if err != nil {
		t.Fatal(err)
	}

	// Only grant :read scope with budget 1 — write tools must be refused.
	gw, err := NewGateway([]*Config{cfg}, []Grant{
		{Scope: "connector:ailang-messages:read", Budget: 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	var gotArgs []string
	gw.SetMessagesRunner(func(ctx context.Context, args []string) (string, error) {
		gotArgs = append([]string(nil), args...)
		return `[]`, nil
	})
	epCtx := EpisodeContext{EpisodeID: "ep-gate"}

	// ProjectedTools only exposes read tool.
	projected := gw.ProjectedTools()
	if len(projected) != 1 || projected[0].Tool != "list_messages" {
		t.Fatalf("projected = %+v, want only list_messages", projected)
	}

	// Write tool refused under :read grant.
	if _, err := gw.Call(context.Background(), epCtx, "ailang-messages", "ack_message", map[string]any{"id": "1"}); err == nil || !strings.Contains(err.Error(), "not granted") {
		t.Fatalf("expected write refusal under read grant, got %v", err)
	}

	// Pin mismatch refused without consuming budget.
	_, err = gw.Call(context.Background(), epCtx, "ailang-messages", "list_messages", map[string]any{"inbox": "other-inbox"})
	var pinErr *PinMismatchError
	if !errors.As(err, &pinErr) || pinErr.Want != "mission-world" || pinErr.Got != "other-inbox" {
		t.Fatalf("expected *PinMismatchError for inbox, got %v", err)
	}

	// Omitted pinned inbox is filled automatically and consumes the 1 budget.
	if _, err := gw.Call(context.Background(), epCtx, "ailang-messages", "list_messages", nil); err != nil {
		t.Fatalf("pinned list_messages: %v", err)
	}
	want := []string{"messages", "list", "--inbox", "mission-world", "--limit", "20", "--json"}
	if !reflect.DeepEqual(gotArgs, want) {
		t.Fatalf("got args = %v, want %v", gotArgs, want)
	}

	// Second call hits ErrBudgetExhausted.
	if _, err := gw.Call(context.Background(), epCtx, "ailang-messages", "list_messages", nil); !errors.Is(err, ErrBudgetExhausted) {
		t.Fatalf("expected ErrBudgetExhausted, got %v", err)
	}
}

func TestAilangMessagesSecretRedaction(t *testing.T) {
	repoRoot := t.TempDir()
	secretDir := t.TempDir()
	const secretVal = "ailang_msg_secret_token_99999"
	secretPath := writeSecretFile(t, secretDir, "msg.tok", secretVal, 0o600)

	rawCfg, err := json.Marshal(map[string]any{
		"schema":    SchemaV1,
		"name":      "ailang-messages",
		"transport": TransportAilangMessages,
		"secrets": map[string]any{
			"AILANG_MSG_TOKEN": map[string]any{
				"provider": SecretProviderFile0600,
				"path":     secretPath,
			},
		},
		"tools": map[string]any{
			"list_messages": map[string]any{"mode": ModeRead},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := ParseConfig(rawCfg)
	if err != nil {
		t.Fatal(err)
	}
	gw, err := NewGateway([]*Config{cfg}, []Grant{{Scope: "connector:ailang-messages:read", Budget: 5}})
	if err != nil {
		t.Fatal(err)
	}
	epCtx := EpisodeContext{EpisodeID: "ep-redact", RepoRoot: repoRoot}

	// 1. Response redaction.
	gw.SetMessagesRunner(func(ctx context.Context, args []string) (string, error) {
		return `{"token":"` + secretVal + `"}`, nil
	})
	rec, err := gw.Call(context.Background(), epCtx, "ailang-messages", "list_messages", nil)
	if err != nil {
		t.Fatalf("Call: %v", err)
	}
	if strings.Contains(rec.Response, secretVal) {
		t.Fatalf("secret leaked in response: %s", rec.Response)
	}
	if !strings.Contains(rec.Response, "[REDACTED:AILANG_MSG_TOKEN]") {
		t.Fatalf("expected redaction marker in response: %s", rec.Response)
	}

	// 2. Error redaction.
	gw.SetMessagesRunner(func(ctx context.Context, args []string) (string, error) {
		return "", errors.New("boom with " + secretVal)
	})
	_, err = gw.Call(context.Background(), epCtx, "ailang-messages", "list_messages", nil)
	if err == nil {
		t.Fatal("expected error")
	}
	if strings.Contains(err.Error(), secretVal) {
		t.Fatalf("secret leaked in error: %v", err)
	}
	if !strings.Contains(err.Error(), "[REDACTED:AILANG_MSG_TOKEN]") {
		t.Fatalf("expected redaction marker in error: %v", err)
	}
}
