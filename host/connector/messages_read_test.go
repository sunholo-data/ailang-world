package connector

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const messagesFixtureInbox = "mission-world"

func messagesFixture(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "messages", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func checkMessagesOutput(t *testing.T, tool string, args map[string]any, raw, want string, wantErr error, secrets ...ResolvedSecret) {
	t.Helper()
	calls := 0
	runner := func(context.Context, string, []string) (string, error) {
		calls++
		return raw, nil
	}
	bin := filepath.Join(t.TempDir(), "archived-ailang")
	out, err := callAilangMessages(context.Background(), messagesTestConfig(t), runner, bin, tool, args, secrets)
	if calls != 1 || err != wantErr || out != want {
		t.Fatalf("calls=%d out=%q err=%v, want one call, %q, %v", calls, out, err, want, wantErr)
	}
	if wantErr == MessageNotInGrantedInbox && err.Error() != "message not in granted inbox" {
		t.Fatalf("read refusal text = %q", err.Error())
	}
}

func TestReadMessageRefusesForeignInbox(t *testing.T) {
	const inbox = messagesFixtureInbox
	const nbsp = inbox + "\u00a0"
	const exact = `{"id":"msg-a","to_inbox":"mission-world","payload":"private"}`
	for _, tc := range []struct {
		name      string
		inbox     any
		raw, want string
		err       error
	}{
		{"foreign", inbox, messagesFixture(t, "foreign_inbox_read.json"), "", MessageNotInGrantedInbox},
		{"missing key", inbox, `{"payload":"private"}`, "", MessageNotInGrantedInbox},
		{"alias key", inbox, `{"To_Inbox":"mission-world"}`, "", MessageNotInGrantedInbox},
		{"non-string", inbox, `{"to_inbox":42}`, "", MessageNotInGrantedInbox},
		{"null", inbox, `{"to_inbox":null}`, "", MessageNotInGrantedInbox},
		{"case", inbox, `{"to_inbox":"Mission-world"}`, "", MessageNotInGrantedInbox},
		{"ASCII padding", inbox, `{"to_inbox":"mission-world "}`, "", MessageNotInGrantedInbox},
		{"NBSP row", inbox, `{"to_inbox":"mission-world\u00a0"}`, "", MessageNotInGrantedInbox},
		{"NBSP grant", nbsp, exact, "", MessageNotInGrantedInbox},
		{"foreign before projection", inbox, `{"to_inbox":"user","id":42,"payload":{"private":true}}`, "", MessageNotInGrantedInbox},
		{"missing grant", nil, `{"to_inbox":""}`, "", MessageNotInGrantedInbox},
		{"non-string grant", 42, `{"to_inbox":"42"}`, "", MessageNotInGrantedInbox},
		{"exact", inbox, exact, `{"id":"msg-a","to_inbox":"mission-world"}`, nil},
		{"exact NBSP", nbsp, `{"to_inbox":"mission-world\u00a0","id":"msg-a"}`, `{"id":"msg-a","to_inbox":"` + nbsp + `"}`, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := map[string]any{"id": "msg-a"}
			if tc.inbox != nil {
				args["inbox"] = tc.inbox
			}
			checkMessagesOutput(t, "read_message", args, tc.raw, tc.want, tc.err)
		})
	}
}

func TestListMessagesDropsForeignRows(t *testing.T) {
	const inbox = messagesFixtureInbox
	const nbsp = inbox + "\u00a0"
	const comparisons = `[{"to_inbox":"Mission-world"},{"to_inbox":"mission-world "},{"to_inbox":"mission-world\u00a0","id":"exact"},{"to_inbox":"mission-world","id":"z"},{"To_Inbox":"mission-world"},{"to_inbox":4},null,1,{"to_inbox":"mission-world"}]`
	const row = `{"id":"ok","to_inbox":"mission-world"}`
	const secret = "synthetic-secret"
	for _, tc := range []struct {
		name, inbox, raw, messages string
		limit, dropped             int
	}{
		{"mixed", inbox, messagesFixture(t, "mixed_list.json"), `{"id":"msg-a","to_inbox":"mission-world"},{"id":"msg-b","to_inbox":"mission-world"}`, 20, 1},
		{"literal comparisons", inbox, comparisons, `{"id":"z","to_inbox":"mission-world"},{"id":"","to_inbox":"mission-world"}`, 20, 7},
		{"exact NBSP", nbsp, comparisons, `{"id":"exact","to_inbox":"` + nbsp + `"}`, 20, 8},
		{"empty", inbox, "[]", "", 20, 0},
		{"null", inbox, "null", "", 20, 0},
		{"limit and late drop", inbox, "[" + strings.Repeat(row+",", 51) + `{"id":"foreign","to_inbox":"user","payload":"private"}]`, row + strings.Repeat(","+row, 49), 51, 1},
		{"default limit", inbox, "[" + row + strings.Repeat(","+row, 24) + "]", row + strings.Repeat(","+row, 19), 0, 0},
		{"bad IDs", inbox, `[{"to_inbox":"mission-world","id":42},{"to_inbox":"mission-world","id":null},` + row + `]`, row, 1, 2},
		{"redaction", "inbox-" + secret, `[{"id":"msg-` + secret + `","to_inbox":"inbox-` + secret + `"}]`, `{"id":"msg-[REDACTED:TEST_SECRET]","to_inbox":"inbox-[REDACTED:TEST_SECRET]"}`, 20, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := map[string]any{"inbox": tc.inbox}
			if tc.limit != 0 {
				args["limit"] = tc.limit
			}
			want := fmt.Sprintf(`{"messages":[%s],"dropped":%d}`, tc.messages, tc.dropped)
			checkMessagesOutput(t, "list_messages", args, tc.raw, want, nil, ResolvedSecret{EnvName: "TEST_SECRET", Value: []byte(secret)})
		})
	}
}

func TestMessagesRejectsOutputShape(t *testing.T) {
	args := map[string]any{"inbox": messagesFixtureInbox, "id": "msg-a"}
	for _, tc := range []struct {
		tool string
		bad  []string
	}{
		{"read_message", []string{"", "{", "{} {}", "null", "[]", `"x"`, "1", `{"to_inbox":"mission-world","id":42}`, `{"to_inbox":"mission-world","id":null}`}},
		{"list_messages", []string{"", "[", "[] []", "{}", `"x"`, "1"}},
	} {
		for _, raw := range tc.bad {
			t.Run(fmt.Sprintf("%s/%q", tc.tool, raw), func(t *testing.T) {
				checkMessagesOutput(t, tc.tool, args, raw, "", MessagesStoreUnavailable)
			})
		}
	}
}
