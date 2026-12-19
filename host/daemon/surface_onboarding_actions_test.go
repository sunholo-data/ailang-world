package daemon

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
)

const obOp = `"operationId":"0123456789abcdef0123456789abcdef"`

// obBody is a draft body for kind with input, each member already JSON text.
func obBody(kind, input string) []byte {
	return []byte(`{"kind":"` + kind + `",` + obOp + `,"input":{` + input + `}}`)
}

const (
	obProfile = `"checkout":"/rig/src/app","project":"app"`
)

func obRefused(t *testing.T, raw []byte, want error, field string) {
	t.Helper()
	d, err := decodeOnboardingDraft(raw)
	if !errors.Is(err, want) || field != "" && !strings.HasSuffix(err.Error(), ": "+field) {
		t.Fatalf("decode %s = %+v, %v; want %v naming %q", raw, d, err, want, field)
	}
}

func TestOnboardingRequest(t *testing.T) {
	pp := approval.OnboardingProfilePropose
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
			{`{"kind":"` + pp + `",` + obOp + `}`, approval.ErrOperatorShape},
			{`{"kind":"` + pp + `",` + obOp + `,"input":null}`, approval.ErrOperatorShape},
		} {
			obRefused(t, []byte(c.raw), c.want, "")
		}
		var typeErr *json.UnmarshalTypeError
		for _, raw := range []string{`{"kind":"` + pp + `","operationId":7,"input":{` + obProfile + `}}`, string(obBody(pp, `"checkout":"/rig/src/app","project":7`))} {
			if _, err := decodeOnboardingDraft([]byte(raw)); !errors.As(err, &typeErr) {
				t.Fatalf("wrong type %s: %v, want a JSON type error", raw, err)
			}
		}
	})
	t.Run("kind", func(t *testing.T) {
		for _, kind := range []string{"", "profile-activate", "Profile-Propose", "profile", "start", approval.OnboardingPresetCreate} {
			obRefused(t, obBody(kind, obProfile), errOnboardingKind, "")
		}
	})
	t.Run("input", func(t *testing.T) {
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
	})
}
