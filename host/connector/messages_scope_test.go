package connector

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"
)

func TestMessagesDraftUsesNamedScope(t *testing.T) {
	const inbox, colon, padded = "mission-world", "pkg:sunholo/ailang_parse", "mission-world\u00a0"
	const draft = messagesScopePrefix + "inbox-draft:"
	oversize := strings.Repeat("x", 16385)
	for _, tc := range []struct {
		name, inbox, pin, scope, body string
		budget, projected             int
		want                          error
	}{
		{"exact", inbox, "", draft + inbox, "hi", 1, 1, nil},
		{"effective pin", "", inbox, draft + inbox, "hi", 1, 1, nil},
		{"pin contradiction", "other", inbox, draft + inbox, "hi", 1, 1, &PinMismatchError{Connector: "ailang-messages", Tool: "send_message", Arg: "inbox", Want: inbox, Got: "other"}},
		{"wrong kind", inbox, "", messagesScopePrefix + "inbox-read:" + inbox, "hi", 1, 0, MessagesScopeRefused},
		{"case mismatch", inbox, "", draft + "Mission-world", "hi", 1, 1, MessagesScopeRefused},
		{"wrong inbox", inbox, "", draft + "other", "hi", 1, 1, MessagesScopeRefused},
		{"legacy tool", inbox, "", messagesScopePrefix + "send_message", "hi", 1, 0, MessagesScopeRefused},
		{"broad read", inbox, "", messagesScopePrefix + "read", "hi", 1, 3, MessagesScopeRefused},
		{"wrong connector", inbox, "", "connector:other:inbox-draft:" + inbox, "hi", 1, 0, MessagesScopeRefused},
		{"renamed connector", inbox, "", draft + inbox, "hi", 1, 0, MessagesScopeRefused},
		{"colon inbox", colon, "", draft + colon, "hi", 1, 1, nil},
		{"exhausted and oversize", inbox, "", draft + inbox, oversize, 0, 1, ErrBudgetExhausted},
		{"ungranted and oversize", inbox, "", "", oversize, 0, 0, MessagesScopeRefused},
		// The draft padding check passes at base under its legacy grant. Draft validation is deliberately stricter than read validation.
		{"NBSP padding", padded, "", draft + padded, "hi", 1, 0, MessagesArgumentsRefused},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := messagesTestConfig(t)
			if tc.name == "renamed connector" {
				cfg.Name = "world-mail"
			}
			args := map[string]any{"message": tc.body}
			if tc.inbox != "" {
				args["inbox"] = tc.inbox
			}
			if tc.pin != "" {
				cfg.Tools["send_message"] = ToolSpec{Mode: ModeDraft, PinArgs: map[string]string{"inbox": tc.pin}}
			}
			var grants []Grant
			if tc.scope != "" {
				grants = []Grant{{Scope: tc.scope, Budget: tc.budget}}
			}
			gw, calls := newMessagesTestGateway(t, cfg, grants...)
			if got := gw.ProjectedTools(); len(got) != tc.projected {
				t.Errorf("projected = %v, want %d tools", got, tc.projected)
			}
			checkMessagesDraftScope(t, gw, calls, tc.scope, args, tc.want)
		})
	}
}

func TestMessagesScopeRefusesWildcardInbox(t *testing.T) {
	cfg := messagesTestConfig(t)
	const colon = "pkg:sunholo/ailang_parse"
	for _, inbox := range []string{"*", "-bad", "two words", "a,b", "", strings.Repeat("é", 129), "a\x7fb", colon} {
		t.Run(inbox, func(t *testing.T) {
			scope := messagesScopePrefix + "inbox-draft:" + inbox
			gw, calls := newMessagesTestGateway(t, cfg, Grant{Scope: scope, Budget: 1})
			wantCount, wantErr := 0, MessagesArgumentsRefused
			if inbox == colon {
				wantCount, wantErr = 1, nil
			}
			projected := gw.ProjectedTools()
			if len(projected) != wantCount || (wantCount == 1 && projected[0].Tool != "send_message") {
				t.Errorf("projected = %v, want %d send_message tools", projected, wantCount)
			}
			checkMessagesDraftScope(t, gw, calls, scope, map[string]any{"inbox": inbox, "message": "hi"}, wantErr)
		})
	}
}

func checkMessagesDraftScope(t *testing.T, gw *Gateway, calls *[][]string, scope string, args map[string]any, want error) {
	t.Helper()
	budgets := maps.Clone(gw.budgets)
	rec, err := gw.Call(context.Background(), EpisodeContext{EpisodeID: "ep-scope"}, slices.Collect(maps.Keys(gw.connectors))[0], "send_message", args)
	if want == nil {
		budgets[scope]--
		inbox := strings.TrimPrefix(scope, messagesScopePrefix+"inbox-draft:")
		if err != nil || rec == nil || rec.Draft == nil || rec.Draft.EffectiveArgs["from"] != "world:ep-scope" || rec.Draft.EffectiveArgs["inbox"] != inbox {
			t.Errorf("call = %v, %v, want stamped proposal to %q", rec, err, inbox)
		}
	} else {
		matches := errors.Is(err, want)
		if pin, ok := want.(*PinMismatchError); ok {
			var got *PinMismatchError
			matches = errors.As(err, &got) && *got == *pin
		}
		if rec != nil || !matches || errors.Is(err, MessagesDraftSizeRefused) {
			t.Errorf("call = %v, %v, want nil record and %v", rec, err, want)
		}
	}
	if len(*calls) != 0 || !maps.Equal(gw.budgets, budgets) {
		t.Errorf("calls = %v, budgets = %v, want zero calls and %v", *calls, gw.budgets, budgets)
	}
}
