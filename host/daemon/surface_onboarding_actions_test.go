package daemon

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/surfacepage"
	"github.com/sunholo-data/ailang-world/host/verbs"
)

const obOp = `"operationId":"0123456789abcdef0123456789abcdef"`

// obBody is a draft body for kind with input, each member already JSON text.
func obBody(kind, input string) []byte {
	return []byte(`{"kind":"` + kind + `",` + obOp + `,"input":{` + input + `}}`)
}

const (
	obProfile = `"checkout":"/rig/src/app","project":"app"`
	obPreset  = `"checkout":"/rig/src/app","name":"app-dev","base":"main","remote":"origin","agent":"codex","model":"","mode":"headless","se_tools":true,"profile":"app"`
)

// obPresetWith replaces one preset member (`"key":value`) in obPreset.
func obPresetWith(key, value string) string {
	var out []string
	for _, m := range strings.Split(obPreset, `,"`) {
		if strings.HasPrefix(strings.TrimPrefix(m, `"`), key+`":`) {
			m = key + `":` + value
		}
		out = append(out, strings.TrimPrefix(m, `"`))
	}
	return `"` + strings.Join(out, `,"`)
}

func obRefused(t *testing.T, raw []byte, want error, field string) {
	t.Helper()
	d, err := decodeOnboardingDraft(raw)
	if !errors.Is(err, want) || field != "" && !strings.HasSuffix(err.Error(), ": "+field) {
		t.Fatalf("decode %s = %+v, %v; want %v naming %q", raw, d, err, want, field)
	}
	if !reflect.DeepEqual(d, onboardingDraft{}) {
		t.Fatalf("refused body %s returned nonzero draft %+v", raw, d)
	}
}

func TestOnboardingRequest(t *testing.T) {
	pp, pc := approval.OnboardingProfilePropose, approval.OnboardingPresetCreate
	t.Run(pp, func(t *testing.T) {
		d, err := decodeOnboardingDraft(obBody(pp, obProfile))
		if err != nil || d.Kind != pp || d.OperationID != "0123456789abcdef0123456789abcdef" || d.Target != "app.proposed.json" ||
			string(d.Input) != `{"checkout":"/rig/src/app","project":"app"}` {
			t.Fatalf("profile draft %+v %q, %v", d, d.Input, err)
		}
		spaced, err := decodeOnboardingDraft([]byte(` { "input" : { "project":"app" , "checkout":"/rig/src/app" } , ` + obOp + ` , "kind":"` + pp + `" } `))
		if err != nil || string(spaced.Input) != string(d.Input) || spaced.Target != d.Target {
			t.Fatalf("reordered, spaced body %+v %q, %v; want the same input bytes", spaced, spaced.Input, err)
		}
		other, err := decodeOnboardingDraft(obBody(pp, `"checkout":"/rig/other","project":"2nd-app"`))
		if err != nil || other.Target != "2nd-app.proposed.json" || string(other.Input) != `{"checkout":"/rig/other","project":"2nd-app"}` {
			t.Fatalf("second project draft %+v %q, %v", other, other.Input, err)
		}
	})
	t.Run(pc, func(t *testing.T) {
		d, err := decodeOnboardingDraft(obBody(pc, obPreset))
		if err != nil || d.Kind != pc || d.OperationID != "0123456789abcdef0123456789abcdef" || d.Target != "app-dev.json" || string(d.Input) != `{`+obPreset+`}` {
			t.Fatalf("preset draft %+v %q, %v", d, d.Input, err)
		}
		for _, ok := range []string{obPresetWith("agent", `"agy"`), obPresetWith("agent", `"claude"`), obPresetWith("mode", `"interactive"`),
			obPresetWith("name", `"`+strings.Repeat("a", verbs.MaxPresetName)+`"`), obPresetWith("profile", `""`), obPresetWith("model", `"gpt-6.2"`)} {
			if d, err := decodeOnboardingDraft(obBody(pc, ok)); err != nil || string(d.Input) != `{`+ok+`}` {
				t.Fatalf("accepted control %s: input %q, %v", ok, d.Input, err)
			}
		}
		if d, err := decodeOnboardingDraft(obBody(pc, `"checkout":"/rig/src/app","name":"app-dev","base":"main","remote":"origin","agent":"codex","mode":"headless"`)); err != nil ||
			string(d.Input) != `{"checkout":"/rig/src/app","name":"app-dev","base":"main","remote":"origin","agent":"codex","model":"","mode":"headless","se_tools":false,"profile":""}` {
			t.Fatalf("omitted optional members %q, %v; want them encoded empty", d.Input, err)
		}
	})
	t.Run("json", func(t *testing.T) {
		for _, c := range []struct {
			raw  string
			want error
		}{
			{"{\"kind\":\"" + pp + "\xff\"," + obOp + `,"input":{` + obProfile + `}}`, approval.ErrOperatorUTF8},
			{"{\"kind\":\"" + pp + "\"," + obOp + `,"input":{` + obProfile + "}}\x00", approval.ErrOperatorNUL},
			{`[` + string(obBody(pp, obProfile)) + `]`, approval.ErrOperatorShape},
			{string(obBody(pp, obProfile)) + `{}`, approval.ErrOperatorTrailing},
			{`{"kind":"` + pp + `","kind":"` + pp + `",` + obOp + `,"input":{` + obProfile + `}}`, approval.ErrOperatorDuplicateKey},
			{string(obBody(pp, obProfile+`,"project":"app"`)), approval.ErrOperatorDuplicateKey},
			{`{"Kind":"` + pp + `",` + obOp + `,"input":{` + obProfile + `}}`, approval.ErrOperatorUnknownKey},
			{`{"kind":"` + pp + `",` + obOp + `,"task":"x","input":{` + obProfile + `}}`, approval.ErrOperatorUnknownKey},
			{string(obBody(pp, obProfile+`,"root":"."`)), approval.ErrOperatorUnknownKey},
			{string(obBody(pp, `"Checkout":"/rig/src/app","project":"app"`)), approval.ErrOperatorUnknownKey},
			{string(obBody(pc, obPreset+`,"protocol":"acp"`)), approval.ErrOperatorUnknownKey},
			{`{"kind":"` + pp + `",` + obOp + `}`, approval.ErrOperatorShape},
			{`{"kind":"` + pp + `",` + obOp + `,"input":null}`, approval.ErrOperatorShape},
		} {
			obRefused(t, []byte(c.raw), c.want, "")
		}
		var typeErr *json.UnmarshalTypeError
		for _, raw := range []string{`{"kind":"` + pp + `","operationId":7,"input":{` + obProfile + `}}`, string(obBody(pp, `"checkout":"/rig/src/app","project":7`)), string(obBody(pc, obPresetWith("se_tools", `"yes"`)))} {
			if d, err := decodeOnboardingDraft([]byte(raw)); !errors.As(err, &typeErr) || !reflect.DeepEqual(d, onboardingDraft{}) {
				t.Fatalf("wrong type %s: %+v, %v; want zero draft and a JSON type error", raw, d, err)
			}
		}
	})
	t.Run("kind", func(t *testing.T) {
		for _, kind := range []string{"", "profile-activate", "Profile-Propose", "profile", "start"} {
			obRefused(t, obBody(kind, obProfile), errOnboardingKind, "")
		}
	})
	t.Run("input", func(t *testing.T) {
		profile := obPresetWith("profile", `"`+strings.Repeat("a", 64)+`"`)
		if d, err := decodeOnboardingDraft(obBody(pc, profile)); err != nil || string(d.Input) != `{`+profile+`}` {
			t.Fatalf("64-character preset profile draft %+v, %v", d, err)
		}
		obRefused(t, obBody(pc, obPresetWith("profile", `"`+strings.Repeat("a", 65)+`"`)), errOnboardingInput, "profile")
		obRefused(t, obBody(pc, obPresetWith("model", `"a\u0000b"`)), errOnboardingInput, "NUL")
		project := strings.Repeat("a", 64)
		if d, err := decodeOnboardingDraft(obBody(pp, `"checkout":"/rig/src/app","project":"`+project+`"`)); err != nil || d.Target != project+".proposed.json" {
			t.Fatalf("64-character project draft %+v, %v", d, err)
		}
		obRefused(t, obBody(pp, `"checkout":"/rig/src/app","project":"`+strings.Repeat("a", 65)+`"`), errOnboardingInput, "project")
		obRefused(t, []byte(`{"kind":"`+pp+`","operationId":"0123","input":{`+obProfile+`}}`), errOnboardingInput, "operationId")
		for _, c := range []struct{ input, field string }{
			{`"checkout":"/rig/src/app","project":"App"`, "project"},
			{`"checkout":"/rig/src/app","project":""`, "project"},
			{`"checkout":"/rig/src/app","project":"2nd_app"`, "project"},
			{`"checkout":"rig/src/app","project":"app"`, "checkout"},
			{`"checkout":"/rig/src/../app","project":"app"`, "checkout"},
			{`"checkout":"/rig/src/app/","project":"app"`, "checkout"},
			{`"checkout":"","project":"app"`, "checkout"},
			{`"checkout":"/rig/src\u0000/app","project":"app"`, "NUL"},
		} {
			obRefused(t, obBody(pp, c.input), errOnboardingInput, c.field)
		}
		for _, c := range []struct{ key, value, field string }{
			{"name", `"se-tools"`, "name"}, {"name", `"` + strings.Repeat("a", verbs.MaxPresetName+1) + `"`, "name"}, {"name", `"App"`, "name"},
			{"base", `""`, "base"}, {"remote", `""`, "remote"}, {"agent", `"gpt"`, "agent"}, {"mode", `"auto"`, "mode"},
			{"se_tools", `false`, "profile"}, {"profile", `"App"`, "profile"}, {"checkout", `"./app"`, "checkout"},
		} {
			obRefused(t, obBody(pc, obPresetWith(c.key, c.value)), errOnboardingInput, c.field)
		}
	})
	t.Run("projection", func(t *testing.T) {
		const id = "oa-0123456789abcdef0123456789abcdef"
		const href = "/surface/onboarding-actions/" + id
		row := store.OnboardingActionRow{ID: id, Basename: "app.proposed.json", CreatedAt: 11, ExpiresAt: 53}
		for _, kind := range []string{pp, pc} {
			for _, state := range []string{"draft", "requested", "confirmed", "claimed", "running", "succeeded", "failed", "expired", "cancelled", "uncertain"} {
				row.Kind, row.State = kind, state
				want := onboardingStatus{V: 1, ID: id, Kind: kind, Target: row.Basename, State: state,
					Href: href, StatusHref: href + "/status.json", Now: 31, CreatedAt: 11, ExpiresAt: 53}
				if got := onboardingStatusFor(row, 31); got != want {
					t.Fatalf("projection %s/%s = %+v, want %+v", kind, state, got, want)
				}
			}
		}
		row.Kind, row.State = pp, "succeeded"
		row.TerminalAt = sql.NullInt64{Int64: 23, Valid: true}
		full, err := json.Marshal(onboardingStatusFor(row, 31))
		if err != nil || string(full) != `{"v":1,"id":"oa-0123456789abcdef0123456789abcdef","kind":"profile-propose","target":"app.proposed.json","state":"succeeded","href":"/surface/onboarding-actions/oa-0123456789abcdef0123456789abcdef","statusHref":"/surface/onboarding-actions/oa-0123456789abcdef0123456789abcdef/status.json","now":31,"createdAt":11,"expiresAt":53,"terminalAt":23}` {
			t.Fatalf("full projection JSON %s, %v", full, err)
		}
		row.State, row.TerminalAt = "draft", sql.NullInt64{}
		partial, err := json.Marshal(onboardingStatusFor(row, 31))
		if err != nil || string(partial) != `{"v":1,"id":"oa-0123456789abcdef0123456789abcdef","kind":"profile-propose","target":"app.proposed.json","state":"draft","href":"/surface/onboarding-actions/oa-0123456789abcdef0123456789abcdef","statusHref":"/surface/onboarding-actions/oa-0123456789abcdef0123456789abcdef/status.json","now":31,"createdAt":11,"expiresAt":53}` {
			t.Fatalf("draft projection JSON %s, %v", partial, err)
		}
		for _, c := range []struct{ id, kind, state, reason string }{
			{id, pp, "waiting", "unknown stored action state"},
			{id, pc, "draft requested", "unknown stored action state"},
			{"", "start", "", "unknown stored action state"},
			{"oa-XYZ", pp, "draft", "invalid stored action identity"},
			{"", pc, "draft", "invalid stored action identity"},
			{id, "profile-activate", "draft", "invalid stored action identity"},
			{id, "start", "draft", "invalid stored action identity"},
		} {
			row.ID, row.Kind, row.State = c.id, c.kind, c.state
			got := onboardingStatusFor(row, 31)
			if got.State != "unavailable" || got.Reason != c.reason || got.Href != "" || got.StatusHref != "" {
				t.Fatalf("invalid projection %s/%s/%s = %+v, want unavailable, %q and no links", c.id, c.kind, c.state, got, c.reason)
			}
		}
		invalid, err := json.Marshal(onboardingStatusFor(row, 31))
		if err != nil || string(invalid) != `{"v":1,"id":"oa-0123456789abcdef0123456789abcdef","kind":"start","target":"app.proposed.json","state":"unavailable","reason":"invalid stored action identity","now":31,"createdAt":11,"expiresAt":53}` {
			t.Fatalf("unavailable projection JSON %s, %v", invalid, err)
		}
	})
	t.Run("errors", func(t *testing.T) {
		for _, c := range []struct {
			err   error
			code  int
			class string
		}{
			{&store.OlderCredentialsStoreError{Version: 13, Need: 14, Feature: "onboarding actions"}, 503, "Unavailable"},
			{&store.WriterAlreadyActive{DBPath: "/rig/credentials.db"}, 503, "Busy"},
			{store.ErrOperatorMissing, 404, "NotFound"},
			{store.ErrOperatorCapacity, 409, "QueueFull"},
			{store.ErrOperatorConflict, 409, "Conflict"},
			{store.ErrOperatorInput, 400, "BadRequest"},
			{errors.New("unclassified"), 503, "Disconnected"},
		} {
			w := httptest.NewRecorder()
			(*Daemon)(nil).onboardingError(w, fmt.Errorf("x: %w", c.err))
			res := w.Result()
			if res.StatusCode != c.code {
				t.Errorf("%s status = %d, want %d", c.class, res.StatusCode, c.code)
			}
			var body surfacepage.ApproveRefusal
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || body.V != 1 || body.Error != c.class || body.Reason == "" {
				t.Errorf("%s refusal = %s, %v; want v=1, class %s and a reason", c.class, w.Body, err, c.class)
			}
			if res.Header.Get("Cache-Control") != "no-store" || res.Header.Get("X-Content-Type-Options") != "nosniff" {
				t.Errorf("%s refusal headers = %v, want no-store and nosniff", c.class, res.Header)
			}
			if retry, present := res.Header["Retry-After"]; c.class == "Busy" && !reflect.DeepEqual(retry, []string{"1"}) || c.class != "Busy" && present {
				t.Errorf("%s Retry-After = %v (present %t), want 1 only for Busy", c.class, retry, present)
			}
		}
	})
}
