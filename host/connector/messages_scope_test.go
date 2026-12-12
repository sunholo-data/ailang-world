package connector

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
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
	for _, inbox := range []string{"*", "-bad", "two words", "a,b", "", strings.Repeat("é", 129), "a\x7fb", "a b:c", "a:b c", colon} {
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
			if inbox != colon {
				read, _ := newMessagesTestGateway(t, cfg, Grant{Scope: messagesScopePrefix + "inbox-read:" + inbox, Budget: 1})
				if got := read.ProjectedTools(); len(got) != 0 {
					t.Errorf("invalid read grant projected %v, want zero tools", got)
				}
				read.mu.Lock()
				for _, tool := range []string{"list_messages", "read_message"} {
					if _, granted := read.scopeForCall(cfg, tool, ModeRead, map[string]any{"inbox": inbox}); granted {
						t.Errorf("%s granted invalid read inbox %q", tool, inbox)
					}
				}
				read.mu.Unlock()
			}
		})
	}
}

func TestMessagesDraftDebitIsAtomic(t *testing.T) {
	// A split lock leaves a narrow window, so the race is repeated with a fresh gateway each round.
	const n, rounds, scope = 32, 200, messagesScopePrefix + "inbox-draft:mission-world"
	cfg := messagesTestConfig(t)
	for round := 0; round < rounds && !t.Failed(); round++ {
		gw, _ := newMessagesTestGateway(t, cfg, Grant{Scope: scope, Budget: 1}, Grant{Scope: messagesScopePrefix + "read", Budget: 5})
		want := maps.Clone(gw.budgets)
		want[scope] = 0
		var calls atomic.Int32
		gw.SetMessagesRunner(func(context.Context, string, []string) (string, error) {
			calls.Add(1)
			return `{"ok":true}`, nil
		})
		var results [n]struct {
			rec *CallRecord
			err error
		}
		start := make(chan struct{})
		var ready, workers sync.WaitGroup
		ready.Add(n)
		for i := range n {
			workers.Go(func() {
				ready.Done()
				<-start
				args := map[string]any{"inbox": "mission-world", "message": "hi"}
				results[i].rec, results[i].err = gw.Call(context.Background(), EpisodeContext{EpisodeID: "ep-atomic"}, cfg.Name, "send_message", args)
			})
		}
		ready.Wait()
		close(start)
		workers.Wait()
		admitted, exhausted := 0, 0
		for _, result := range results {
			switch {
			case result.rec != nil && result.err == nil:
				admitted++
			case result.rec == nil && errors.Is(result.err, ErrBudgetExhausted):
				exhausted++
			default:
				t.Errorf("call = %v, %v, want a draft or budget exhaustion", result.rec, result.err)
			}
		}
		if admitted != 1 || exhausted != n-1 || calls.Load() != 0 || !maps.Equal(gw.budgets, want) {
			t.Errorf("round %d: admitted %d, exhausted %d, runner calls %d, budgets %v; want 1, %d, 0, %v", round, admitted, exhausted, calls.Load(), gw.budgets, n-1, want)
		}
	}
}

func TestMessagesReadScopeIsStaged(t *testing.T) {
	const inbox, nbsp, colon = "mission-world", "mission-world\u00a0", "pkg:sunholo/ailang_parse"
	cfg := messagesTestConfig(t)
	cfg.Name = "world-mail"
	const prefix = "connector:world-mail:"
	const read = prefix + "inbox-read:"
	for _, tool := range []string{"list_messages", "read_message"} {
		for _, tc := range []struct {
			name, scope, inbox string
			granted            bool
		}{
			{"exact", read + inbox, inbox, true},
			{"draft kind", prefix + "inbox-draft:" + inbox, inbox, false},
			{"different case", read + "Mission-world", inbox, false},
			{"different inbox", read + "elsewhere", inbox, false},
			{"NBSP mismatch", read + nbsp, inbox, false},
			{"exact NBSP", read + nbsp, nbsp, true},
			{"colon inbox", read + colon, colon, true},
			{"other connector", "connector:other:inbox-read:" + inbox, inbox, false},
			{"default connector", messagesScopePrefix + "inbox-read:" + inbox, inbox, false},
			{"broad read", prefix + "read", inbox, false},
			{"exact legacy list_messages", prefix + "list_messages", inbox, false},
		} {
			t.Run(tool+"/"+tc.name, func(t *testing.T) {
				gw, _ := newMessagesTestGateway(t, cfg, Grant{Scope: tc.scope, Budget: 1})
				gw.mu.Lock()
				scope, granted := gw.scopeForCall(cfg, tool, ModeRead, map[string]any{"inbox": tc.inbox})
				gw.mu.Unlock()
				if granted != tc.granted || (granted && scope != tc.scope) {
					t.Errorf("scope = %q, granted = %t, want grant %q present = %t", scope, granted, tc.scope, tc.granted)
				}
			})
		}
		if got := namedMessagesPrefix(cfg, tool, ModeDraft); got != "" {
			t.Errorf("%s in draft mode has named prefix %q", tool, got)
		}
	}
	if got := namedMessagesPrefix(cfg, "list_inboxes", ModeRead); got != "" {
		t.Errorf("list_inboxes has named prefix %q", got)
	}

	cfg = messagesTestConfig(t)
	for grant, wantCount := range map[string]int{"inbox-read:" + inbox: 0, "read": 3} {
		t.Run(grant, func(t *testing.T) {
			gw, calls := newMessagesTestGateway(t, cfg, Grant{Scope: messagesScopePrefix + grant, Budget: 1})
			if got := gw.ProjectedTools(); len(got) != wantCount {
				t.Errorf("projected = %v, want %d tools", got, wantCount)
			}
			assertMessagesRefusedWithBudgets(t, gw, calls, "list_messages", grant, map[string]any{"inbox": inbox}, MessagesContentReadRefused)
			assertMessagesRefusedWithBudgets(t, gw, calls, "read_message", grant, map[string]any{"inbox": inbox, "id": "msg-42"}, MessagesContentReadRefused)
		})
	}
}

func TestMessagesNamedReadAuthorization(t *testing.T) {
	const inbox, nbsp, colon = "mission-world", "mission-world\u00a0", "pkg:sunholo/ailang_parse"
	const read, draft = messagesScopePrefix + "inbox-read:", messagesScopePrefix + "inbox-draft:" + inbox
	const elsewhere, broad = read + "elsewhere", messagesScopePrefix + "read"
	cfg := messagesTestConfig(t)
	named := func(name string, budget int) []Grant {
		return []Grant{{Scope: read + name, Budget: budget}, {Scope: broad, Budget: 5}, {Scope: draft, Budget: 3}, {Scope: elsewhere, Budget: 4}}
	}
	only := func(scope string, budget int) []Grant { return []Grant{{Scope: scope, Budget: budget}} }
	for _, tool := range []string{"list_messages", "read_message"} {
		argsFor := func(name any) map[string]any {
			args := map[string]any{}
			if name != nil {
				args["inbox"] = name
			}
			if tool == "read_message" {
				args["id"] = "msg-42"
			}
			return args
		}
		key := "since"
		if tool == "read_message" {
			key = "all"
		}
		forbidden := func(name string) map[string]any {
			args := argsFor(name)
			args[key] = true
			return args
		}
		badKeys := forbidden(inbox)
		badKeys["zzz"] = true
		type testCase struct {
			name       string
			grants     []Grant
			args       map[string]any
			want       error
			diagnostic string
		}
		cases := []testCase{
			{"exact", named(inbox, 2), argsFor(inbox), nil, ""},
			{"exact NBSP", named(nbsp, 2), argsFor(nbsp), nil, ""},
			{"colon inbox", named(colon, 2), argsFor(colon), nil, ""},
			{"draft only", only(draft, 1), argsFor(inbox), MessagesScopeRefused, ""},
			{"broad read only", only(broad, 1), argsFor(inbox), MessagesScopeRefused, ""},
			{"legacy tool only", only(messagesScopePrefix+tool, 1), argsFor(inbox), MessagesScopeRefused, ""},
			{"different case", only(read+"Mission-world", 1), argsFor(inbox), MessagesScopeRefused, ""},
			{"different inbox", only(elsewhere, 1), argsFor(inbox), MessagesScopeRefused, ""},
			{"NBSP mismatch", only(read+nbsp, 1), argsFor(inbox), MessagesScopeRefused, ""},
			{"other connector", only("connector:other:inbox-read:"+inbox, 1), argsFor(inbox), MessagesScopeRefused, ""},
			{"exhausted", named(inbox, 0), argsFor(inbox), ErrBudgetExhausted, read + inbox},
			{"forbidden key", named(inbox, 2), forbidden(inbox), MessagesArgumentsRefused, "forbidden"},
			{"first forbidden key", named(inbox, 2), badKeys, MessagesArgumentsRefused, `argument "` + key + `" is forbidden`},
			{"missing inbox", named(inbox, 2), argsFor(nil), MessagesArgumentsRefused, `missing required argument "inbox"`},
			{"empty inbox", named(inbox, 2), argsFor(""), MessagesArgumentsRefused, `missing required argument "inbox"`},
			{"non-string inbox", named(inbox, 2), argsFor(42), MessagesArgumentsRefused, `argument "inbox" must be a string`},
			{"padded inbox", named(inbox, 2), argsFor(" mission-world"), MessagesArgumentsRefused, `invalid argument "inbox"`},
			{"leading dash inbox", named(inbox, 2), argsFor("-x"), MessagesArgumentsRefused, "must not start with '-'"},
			{"control char inbox", named(inbox, 2), argsFor("a\x7fb"), MessagesArgumentsRefused, "control characters"},
			{"wildcard inbox", named(inbox, 2), argsFor("*"), MessagesArgumentsRefused, `invalid argument "inbox"`},
			{"keys before inbox", named(inbox, 2), forbidden(""), MessagesArgumentsRefused, "forbidden"},
			{"inbox before scope", nil, argsFor(""), MessagesArgumentsRefused, `missing required argument "inbox"`},
			{"keys before budget", named(inbox, 0), forbidden(inbox), MessagesArgumentsRefused, "forbidden"},
			{"scope before budget", only(elsewhere, 0), argsFor(inbox), MessagesScopeRefused, "not granted"},
		}
		if tool == "read_message" {
			for _, row := range []struct {
				name, inbox string
				id          any
				diagnostic  string
			}{
				{"missing id", inbox, nil, `missing required argument "id"`},
				{"empty id", inbox, "", `missing required argument "id"`},
				{"non-string id", inbox, 42, `argument "id" must be a string`},
				{"padded id", inbox, " msg-42 ", "must not contain whitespace"},
				{"NBSP in id", inbox, "msg\u00a042", "must not contain whitespace"},
				{"tab in id", inbox, "msg\t42", "must not contain whitespace"},
				{"leading dash id", inbox, "-x", "must not start with '-'"},
				{"control char id", inbox, "a\x7fb", "control characters"},
				{"id before inbox", "", "", `missing required argument "id"`},
			} {
				args := argsFor(row.inbox)
				if row.id == nil {
					delete(args, "id")
				} else {
					args["id"] = row.id
				}
				cases = append(cases, testCase{row.name, named(inbox, 2), args, MessagesArgumentsRefused, row.diagnostic})
			}
		}
		for _, tc := range cases {
			t.Run(tool+"/"+tc.name, func(t *testing.T) {
				gw, calls := newMessagesTestGateway(t, cfg, tc.grants...)
				call := func(args map[string]any) error { return gw.authorizeMessagesCall(cfg, tool, ModeRead, args) }
				if tc.want == nil {
					name := tc.args["inbox"].(string)
					checkMessagesNamedCall(t, gw, calls, call, tc.args, read+name, nil, "", 0)
				} else {
					checkMessagesNamedCall(t, gw, calls, call, tc.args, "", tc.want, tc.diagnostic, 0)
				}
			})
		}
		t.Run(tool+"/independent inbox budgets", func(t *testing.T) {
			gw, calls := newMessagesTestGateway(t, cfg, named(inbox, 1)...)
			t.Run("public boundary", func(t *testing.T) {
				assertMessagesRefusedWithBudgets(t, gw, calls, tool, "inbox-read:"+inbox, argsFor(inbox), MessagesContentReadRefused)
			})
			call := func(args map[string]any) error { return gw.authorizeMessagesCall(cfg, tool, ModeRead, args) }
			checkMessagesNamedCall(t, gw, calls, call, argsFor(inbox), read+inbox, nil, "", 0)
			checkMessagesNamedCall(t, gw, calls, call, argsFor("elsewhere"), elsewhere, nil, "", 0)
		})
	}
	t.Run("draft", func(t *testing.T) {
		gw, calls := newMessagesTestGateway(t, cfg, named(inbox, 2)...)
		call := func(args map[string]any) error { return gw.authorizeMessagesCall(cfg, "send_message", ModeDraft, args) }
		checkMessagesNamedCall(t, gw, calls, call, map[string]any{"inbox": inbox, "message": "hi"}, draft, nil, "", 0)
	})
}

func checkMessagesNamedCall(t *testing.T, gw *Gateway, calls *[][]string, call func(map[string]any) error, args map[string]any, scope string, want error, diagnostic string, wantCalls int) {
	t.Helper()
	budgets := maps.Clone(gw.budgets)
	if want == nil {
		budgets[scope]--
	}
	beforeCalls := len(*calls)
	err := call(args)
	if !errors.Is(err, want) || (diagnostic != "" && (err == nil || !strings.Contains(err.Error(), diagnostic))) {
		t.Errorf("error = %v, want %v with diagnostic %q", err, want, diagnostic)
	}
	if gotCalls := len(*calls) - beforeCalls; gotCalls != wantCalls || !maps.Equal(gw.budgets, budgets) {
		t.Errorf("runner calls = %d, budgets = %v, want %d calls and budgets %v", gotCalls, gw.budgets, wantCalls, budgets)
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
