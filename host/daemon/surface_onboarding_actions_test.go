package daemon

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"testing/iotest"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/approval/approvaltest"
	"github.com/sunholo-data/ailang-world/host/authority"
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

// newOnboardingHTTP is the operator rig with each kind enabled on a fresh directory of its own.
func newOnboardingHTTP(t *testing.T, kinds ...string) (*operatorHTTP, onboardingDestinations) {
	t.Helper()
	f, dirs, _ := newOnboardingHTTPDirs(t, kinds...)
	return f, dirs
}

func newOnboardingHTTPDirs(t *testing.T, kinds ...string) (*operatorHTTP, onboardingDestinations, map[string]string) {
	t.Helper()
	f, dirs := newOperatorHTTP(t), onboardingDestinations{}
	paths := make(map[string]string)
	for _, kind := range kinds {
		paths[kind] = t.TempDir()
		fi, err := os.Stat(paths[kind])
		if err != nil {
			t.Fatal(err)
		}
		st := fi.Sys().(*syscall.Stat_t)
		dirs[kind] = approval.OnboardingFileID{Dev: uint64(st.Dev), Ino: uint64(st.Ino)}
	}
	f.d.onboardingDirs = dirs
	return f, dirs, paths
}

func countOnboardingRows(t *testing.T, credentialsPath string) (n int) {
	t.Helper()
	db, err := sql.Open("sqlite", (&url.URL{Scheme: "file", Path: credentialsPath, RawQuery: "mode=ro"}).String())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.QueryRowContext(boundedTestContext(t), `SELECT count(*) FROM onboarding_actions`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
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
			err    error
			code   int
			class  string
			reason string
		}{
			{&store.OlderCredentialsStoreError{Version: 13, Need: 14, Feature: "onboarding actions"}, 503, "Unavailable", "the credentials store predates onboarding actions"},
			{&store.WriterAlreadyActive{DBPath: "/rig/credentials.db"}, 503, "Busy", "credentials writer busy; retry"},
			{store.ErrOperatorMissing, 404, "NotFound", "no onboarding action"},
			{store.ErrOperatorCapacity, 409, "QueueFull", "sixteen actions are already pending"},
			{store.ErrOperatorConflict, 409, "Conflict", "onboarding action changed or conflicts with existing work"},
			{store.ErrOperatorInput, 400, "BadRequest", "invalid onboarding draft"},
			{errors.New("unclassified"), 503, "Disconnected", "onboarding actions could not be read or written; retry"},
		} {
			w := httptest.NewRecorder()
			(*Daemon)(nil).onboardingError(w, fmt.Errorf("x: %w", c.err))
			res := w.Result()
			if res.StatusCode != c.code {
				t.Errorf("%s status = %d, want %d", c.class, res.StatusCode, c.code)
			}
			var body surfacepage.ApproveRefusal
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || body.V != 1 || body.Error != c.class || body.Reason != c.reason {
				t.Errorf("%s refusal = %s, %v; want v=1, class %s and reason %q", c.class, w.Body, err, c.class, c.reason)
			}
			if res.Header.Get("Cache-Control") != "no-store" || res.Header.Get("X-Content-Type-Options") != "nosniff" {
				t.Errorf("%s refusal headers = %v, want no-store and nosniff", c.class, res.Header)
			}
			if retry, present := res.Header["Retry-After"]; c.class == "Busy" && !reflect.DeepEqual(retry, []string{"1"}) || c.class != "Busy" && present {
				t.Errorf("%s Retry-After = %v (present %t), want 1 only for Busy", c.class, retry, present)
			}
		}
	})
	t.Run("draft", func(t *testing.T) {
		f, dirs := newOnboardingHTTP(t, pp, pc)
		served, err := store.CanonicalPath(f.d.credentialsPath)
		if err != nil {
			t.Fatal(err)
		}
		evBefore := f.evidence()
		for _, c := range []struct{ kind, op, body, target, input string }{
			{pp, "0123456789abcdef0123456789abcdef", string(obBody(pp, obProfile)), "app.proposed.json", `{"checkout":"/rig/src/app","project":"app"}`},
			{pc, "fedcba9876543210fedcba9876543210", strings.Replace(string(obBody(pc, obPreset)), "0123456789abcdef0123456789abcdef", "fedcba9876543210fedcba9876543210", 1), "app-dev.json", `{"checkout":"/rig/src/app","name":"app-dev","base":"main","remote":"origin","agent":"codex","model":"","mode":"headless","se_tools":true,"profile":"app"}`},
		} {
			res := f.do("POST", onboardingPath, []byte(c.body), nil)
			if res.Code != 200 || res.Header().Get("Content-Type") != "application/json" || res.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("%s enabled draft = %d %v %s, want 200 JSON no-store (never 501)", c.kind, res.Code, res.Header(), res.Body)
			}
			var got onboardingStatus
			if err := json.Unmarshal(res.Body.Bytes(), &got); err != nil {
				t.Fatalf("%s status body %s: %v", c.kind, res.Body, err)
			}
			href := onboardingPath + "/" + got.ID
			want := onboardingStatus{V: 1, ID: got.ID, Kind: c.kind, Target: c.target, State: "draft", Href: href, StatusHref: href + "/status.json",
				Now: apT0, CreatedAt: apT0, ExpiresAt: apT0 + 600}
			if got != want || !regexp.MustCompile(`^oa-[0-9a-f]{32}$`).MatchString(got.ID) {
				t.Fatalf("%s status = %+v, want %+v with a random oa- id", c.kind, got, want)
			}
			ro, err := store.OpenCredentialsReadOnly(f.d.credentialsPath)
			if err != nil {
				t.Fatal(err)
			}
			row, err := ro.ReadOnboardingAction(boundedTestContext(t), got.ID, apT0)
			ro.Close()
			if err != nil {
				t.Fatalf("%s stored row: %v", c.kind, err)
			}
			if row.Store != served || row.DestDev != strconv.FormatUint(dirs[c.kind].Dev, 10) || row.DestIno != strconv.FormatUint(dirs[c.kind].Ino, 10) ||
				row.Basename != c.target || row.State != "draft" || row.Kind != c.kind || row.OperationID != c.op || string(row.Input) != c.input {
				t.Fatalf("%s stored row = %+v %q, want store %s dir %+v target %s input %s", c.kind, row, row.Input, served, dirs[c.kind], c.target, c.input)
			}
		}
		if rows := countOnboardingRows(t, f.d.credentialsPath); rows != 2 {
			t.Fatalf("onboarding rows = %d, want 2", rows)
		}
		if ev := f.evidence(); ev.actions != evBefore.actions || ev.operations != evBefore.operations {
			t.Fatalf("operator tables changed by onboarding drafts: %+v -> %+v", evBefore, ev)
		}
	})
	t.Run("off", func(t *testing.T) {
		f := newOperatorHTTP(t)
		if f.d.onboardingDirs != nil {
			t.Fatalf("New set onboardingDirs = %v, want nil (every kind refused)", f.d.onboardingDirs)
		}
		const disabled = "onboarding actions are not enabled on this service"
		refused := func(what string, body []byte, status int, class, reason string) {
			t.Helper()
			if r := requireRefusal(t, what, f.do("POST", onboardingPath, body, nil), status, class); r.Reason != reason {
				t.Fatalf("%s reason = %q, want %q", what, r.Reason, reason)
			}
		}
		type creds struct {
			sum  [32]byte
			size int64
			rows int
		}
		measure := func() (c creds) {
			t.Helper()
			b, err := os.ReadFile(f.d.credentialsPath)
			if err != nil {
				t.Fatal(err)
			}
			st, err := os.Stat(f.d.credentialsPath)
			if err != nil {
				t.Fatal(err)
			}
			u := url.URL{Scheme: "file", Path: f.d.credentialsPath, RawQuery: "mode=ro"}
			db, err := sql.Open("sqlite", u.String())
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			if err := db.QueryRowContext(boundedTestContext(t), `SELECT count(*) FROM onboarding_actions`).Scan(&c.rows); err != nil {
				t.Fatal(err)
			}
			return creds{sha256.Sum256(b), st.Size(), c.rows}
		}
		before, evBefore := measure(), f.evidence()
		refused("off profile-propose", obBody(pp, obProfile), 503, "OnboardingDisabled", disabled)
		refused("off preset-create", obBody(pc, obPreset), 503, "OnboardingDisabled", disabled)
		f.d.onboardingDirs = onboardingDestinations{pp: {}}
		refused("only preset-create still off", obBody(pc, obPreset), 503, "OnboardingDisabled", disabled)
		f.d.onboardingDirs = nil
		const decode = "send kind, operationId and the kind's closed input"
		refused("unknown top-level key while off", []byte(`{"kind":"`+pp+`",`+obOp+`,"task":"x","input":{`+obProfile+`}}`), 400, "BadRequest", decode)
		refused("no kind while off", []byte(`{`+obOp+`,"input":{`+obProfile+`}}`), 400, "BadRequest", decode)
		if after := measure(); after != before || before.rows != 0 {
			t.Fatalf("credentials changed while off: %+v -> %+v, want identical and 0 onboarding rows", before, after)
		}
		if f.evidence() != evBefore {
			t.Fatal("operator evidence changed while onboarding was off")
		}
	})
	t.Run("family", func(t *testing.T) {
		f, _ := newOnboardingHTTP(t, pp, pc)
		before := f.evidence()
		idPath := onboardingPath + "/oa-" + strings.Repeat("0", 32)
		valid := obBody(pp, obProfile)
		const methodReason = "use GET for a card or status, or POST to request a draft"
		obHTTPRefusal(t, "GET collection", f.do("GET", onboardingPath, nil, nil), 405, "MethodNotAllowed", methodReason)
		obHTTPRefusal(t, "POST id", f.do("POST", idPath, valid, nil), 405, "MethodNotAllowed", methodReason)
		obHTTPRefusal(t, "GET "+idPath, f.do("GET", idPath, nil, nil), 404, "NotFound", "no onboarding action")
		obHTTPRefusal(t, "GET "+idPath+"/status.json", f.do("GET", idPath+"/status.json", nil, nil), 404, "NotFound", "no onboarding action")
		obHTTPRefusal(t, "bad id and suffix", f.do("GET", onboardingPath+"/oa-XYZ/confirm", nil, nil), 400, "BadRequest", "an onboarding action id is oa- and 32 lowercase hex digits")
		obHTTPRefusal(t, "bad id and unknown suffix", f.do("GET", onboardingPath+"/oa-XYZ/x", nil, nil), 400, "BadRequest", "an onboarding action id is oa- and 32 lowercase hex digits")
		obHTTPRefusal(t, "GET confirm", f.do("GET", idPath+"/confirm", nil, nil), 405, "MethodNotAllowed", "use POST to confirm an onboarding action")
		obHTTPRefusal(t, "POST draft to confirm", f.do("POST", idPath+"/confirm", valid, nil), 400, "BadRequest", "send a v1 digest and passkey assertion")
		for _, method := range []string{"GET", "POST"} {
			for _, bad := range []string{"/oa-XYZ", "/bad"} {
				path := onboardingPath + bad
				obHTTPRefusal(t, method+" "+path, f.do(method, path, valid, nil), 400, "BadRequest", "an onboarding action id is oa- and 32 lowercase hex digits")
			}
			for _, suffix := range []string{"/x"} {
				path := idPath + suffix
				obHTTPRefusal(t, method+" "+path, f.do(method, path, valid, nil), 404, "NotFound", "no onboarding action route")
			}
			res := f.do(method, onboardingPath+"x", valid, nil)
			if res.Code != 404 || res.Header().Get("Content-Type") != "text/plain; charset=utf-8" ||
				json.Valid(res.Body.Bytes()) || res.Body.String() != "404 page not found\n" {
				t.Fatalf("%s near-family route: %d %v %q, want mux text 404", method, res.Code, res.Header(), res.Body)
			}
		}
		obHTTPRefusal(t, "GET V4 collection", f.do("GET", operatorPath, nil, nil), 405, "MethodNotAllowed", "use GET for a card/status or POST to request an action")
		const foreign = "localhost:7644.evil"
		for _, method := range []string{"GET", "POST", "PUT", "DELETE"} {
			for _, path := range []string{onboardingPath, idPath, idPath + "/status.json", idPath + "/confirm", onboardingPath + "/bad"} {
				res := f.do(method, path, valid, func(r *http.Request) { r.Host = foreign })
				obHTTPRefusal(t, method+" foreign Host "+path, res, 421, "MisdirectedRequest", `this daemon does not serve the approval surface at host "localhost:7644.evil"`)
			}
		}
		if n := countOnboardingRows(t, f.d.credentialsPath); n != 0 || f.evidence() != before {
			t.Fatalf("family refusals: %d rows or changed evidence", n)
		}
	})
	t.Run("path", func(t *testing.T) {
		f, _ := newOnboardingHTTP(t, pp, pc)
		valid := obBody(pp, obProfile)
		escaped := onboardingPath + "%2Foa-" + strings.Repeat("0", 32)
		for _, path := range []string{"/surface/./onboarding-actions", onboardingPath + "/", onboardingPath + "?x=1", escaped} {
			res := f.do("POST", path, valid, func(r *http.Request) {
				if path == escaped && r.URL.Path == r.URL.EscapedPath() {
					t.Fatalf("escaped path did not reach request: %s", r.URL)
				}
			})
			obHTTPRefusal(t, path, res, 400, "BadRequest", "use the exact onboarding action path")
			if res.Header().Get("Location") != "" {
				t.Fatalf("%s redirected: %v", path, res.Header())
			}
		}
		if n := countOnboardingRows(t, f.d.credentialsPath); n != 0 {
			t.Fatalf("path refusals wrote %d rows", n)
		}
	})
	t.Run("body", func(t *testing.T) {
		f, _ := newOnboardingHTTP(t, pp, pc)
		before := f.evidence()
		for _, body := range [][]byte{[]byte(`{"kind":`), obBody("profile-activate", obProfile),
			[]byte(`{"extra":true,` + string(obBody(pp, obProfile))[1:])} {
			obHTTPRefusal(t, string(body), f.do("POST", onboardingPath, body, nil), 400, "BadRequest", "send kind, operationId and the kind's closed input")
		}
		if n := countOnboardingRows(t, f.d.credentialsPath); n != 0 || f.evidence() != before {
			t.Fatalf("body refusals: %d rows or changed evidence", n)
		}
	})
	t.Run("retry", func(t *testing.T) {
		f, _ := newOnboardingHTTP(t, pp, pc)
		body := obBody(pp, obProfile)
		first := obHTTPStatus(t, f.do("POST", onboardingPath, body, nil))
		second := obHTTPStatus(t, f.do("POST", onboardingPath, body, nil))
		if n := countOnboardingRows(t, f.d.credentialsPath); second != first || n != 1 {
			t.Fatalf("double POST: %+v then %+v, %d rows; want same status and one row", first, second, n)
		}
		before := obReadRow(t, f, first.ID)
		changed := obBody(pp, strings.Replace(obProfile, `"project":"app"`, `"project":"app2"`, 1))
		obHTTPRefusal(t, "changed input", f.do("POST", onboardingPath, changed, nil), 409, "Conflict", "onboarding action changed or conflicts with existing work")
		if after := obReadRow(t, f, first.ID); !reflect.DeepEqual(after, before) || countOnboardingRows(t, f.d.credentialsPath) != 1 {
			t.Fatalf("conflict changed stored row: %+v -> %+v", before, after)
		}

		f, _ = newOnboardingHTTP(t, pp, pc)
		f.do("POST", onboardingPath, body, nil) // The client loses the entire reply.
		db, err := sql.Open("sqlite", (&url.URL{Scheme: "file", Path: f.d.credentialsPath, RawQuery: "mode=ro"}).String())
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		var id string
		if err := db.QueryRowContext(boundedTestContext(t), "SELECT id FROM onboarding_actions").Scan(&id); err != nil {
			t.Fatalf("lost reply row: %v", err)
		}
		lost := obReadRow(t, f, id)
		if got := obHTTPStatus(t, f.do("POST", onboardingPath, body, nil)); got != onboardingStatusFor(lost, apT0) || countOnboardingRows(t, f.d.credentialsPath) != 1 {
			t.Fatalf("lost reply retry: %+v, want the sole stored row %s", got, id)
		}

		f, _ = newOnboardingHTTP(t, pp, pc)
		var replies [2]*httptest.ResponseRecorder
		var wg sync.WaitGroup
		start := make(chan struct{})
		for i := range replies {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				<-start
				replies[i] = f.do("POST", onboardingPath, body, nil)
			}(i)
		}
		close(start)
		wg.Wait()
		a, b := obHTTPStatus(t, replies[0]), obHTTPStatus(t, replies[1])
		if n := countOnboardingRows(t, f.d.credentialsPath); a != b || n != 1 {
			t.Fatalf("concurrent POST: %+v and %+v, %d rows; want same status and one row", a, b, n)
		}
	})
	t.Run("queue", func(t *testing.T) {
		f, _ := newOnboardingHTTP(t, pp, pc)
		body := func(n int) []byte {
			return []byte(fmt.Sprintf(`{"kind":"%s","operationId":"%032x","input":{"checkout":"/rig/src/app","project":"app-%d"}}`, pp, n, n))
		}
		ids := map[string]bool{}
		for n := 1; n <= 16; n++ {
			got := obHTTPStatus(t, f.do("POST", onboardingPath, body(n), nil))
			if ids[got.ID] || got.State != "draft" || got.Target != fmt.Sprintf("app-%d.proposed.json", n) {
				t.Fatalf("queue admission %d: %+v, want distinct draft", n, got)
			}
			ids[got.ID] = true
		}
		if n := countOnboardingRows(t, f.d.credentialsPath); n != 16 {
			t.Fatalf("queue before refusal: %d rows, want 16", n)
		}
		obHTTPRefusal(t, "17th draft", f.do("POST", onboardingPath, body(17), nil), 409, "QueueFull", "sixteen actions are already pending")
		if n := countOnboardingRows(t, f.d.credentialsPath); n != 16 {
			t.Fatalf("queue after refusal: %d rows, want 16", n)
		}
	})
	hdr := func(k, v string) func(*http.Request) {
		return func(r *http.Request) {
			if v == "" {
				r.Header.Del(k)
			} else {
				r.Header.Set(k, v)
			}
		}
	}
	t.Run("host", func(t *testing.T) {
		f, _ := newOnboardingHTTP(t, pp, pc)
		before := f.evidence()
		const foreign = "localhost:7644.evil"
		const reason = `this daemon does not serve the approval surface at host "localhost:7644.evil"`
		obGuardRefusal(t, f, before, "foreign Host", f.do("POST", onboardingPath, obBody(pp, obProfile), func(r *http.Request) {
			r.Host = foreign
		}), 421, "MisdirectedRequest", reason)
		spy := &operatorBodySpy{}
		r := httptest.NewRequest("POST", onboardingPath, spy)
		r = r.WithContext(context.WithValue(r.Context(), http.LocalAddrContextKey, &net.TCPAddr{Port: 7644}))
		r.Host = foreign
		r.Header.Set("Origin", opOrigin)
		r.Header.Set("Sec-Fetch-Site", "same-origin")
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		f.handler.ServeHTTP(w, r)
		obGuardRefusal(t, f, before, "foreign Host with body spy", w, 421, "MisdirectedRequest", reason)
		if spy.reads != 0 {
			t.Fatalf("foreign Host reached body read %d times", spy.reads)
		}
	})
	t.Run("origin", func(t *testing.T) {
		f, _ := newOnboardingHTTP(t, pp, pc)
		before := f.evidence()
		const reason = "use an exact approval origin"
		body := obBody(pp, obProfile)
		for _, origin := range []string{"", opOrigin + ".evil", "null"} {
			obGuardRefusal(t, f, before, fmt.Sprintf("Origin %q", origin), f.do("POST", onboardingPath, body, hdr("Origin", origin)), 403, "CrossOrigin", reason)
		}
		obGuardRefusal(t, f, before, "empty Origin", f.do("POST", onboardingPath, body, func(r *http.Request) {
			r.Header["Origin"] = []string{""}
		}), 403, "CrossOrigin", reason)
		obGuardRefusal(t, f, before, "two Origins", f.do("POST", onboardingPath, body, func(r *http.Request) {
			r.Header.Add("Origin", opOrigin+".evil")
		}), 403, "CrossOrigin", reason)
	})
	t.Run("fetch", func(t *testing.T) {
		f, _ := newOnboardingHTTP(t, pp, pc)
		before := f.evidence()
		const reason = "Sec-Fetch-Site must be same-origin when sent"
		body := obBody(pp, obProfile)
		obGuardRefusal(t, f, before, "cross-site fetch", f.do("POST", onboardingPath, body, hdr("Sec-Fetch-Site", "cross-site")), 403, "CrossOrigin", reason)
		obGuardRefusal(t, f, before, "two fetch values", f.do("POST", onboardingPath, body, func(r *http.Request) {
			r.Header.Add("Sec-Fetch-Site", "cross-site")
		}), 403, "CrossOrigin", reason)
	})
	t.Run("media", func(t *testing.T) {
		f, _ := newOnboardingHTTP(t, pp, pc)
		before := f.evidence()
		const reason = "use application/json"
		body := obBody(pp, obProfile)
		for _, media := range []string{"text/plain", ""} {
			obGuardRefusal(t, f, before, fmt.Sprintf("Content-Type %q", media), f.do("POST", onboardingPath, body, hdr("Content-Type", media)), 415, "UnsupportedMediaType", reason)
		}
		obGuardRefusal(t, f, before, "two media values", f.do("POST", onboardingPath, body, func(r *http.Request) {
			r.Header.Add("Content-Type", "text/plain")
		}), 415, "UnsupportedMediaType", reason)
	})
	t.Run("session", func(t *testing.T) {
		f, _ := newOnboardingHTTP(t, pp, pc)
		before := f.evidence()
		const reason = "use the operator card without a session or cookie"
		body := obBody(pp, obProfile)
		obGuardRefusal(t, f, before, "Authorization alone", f.do("POST", onboardingPath, body, hdr("Authorization", "Bearer x")), 403, "Forbidden", reason)
		obGuardRefusal(t, f, before, "Cookie alone", f.do("POST", onboardingPath, body, hdr("Cookie", "s=x")), 403, "Forbidden", reason)
	})
	t.Run("size", func(t *testing.T) {
		f, _ := newOnboardingHTTP(t, pp, pc)
		body := obBody(pp, obProfile)
		body = append(body, strings.Repeat(" ", (64<<10)-len(body))...)
		if len(body) != 64<<10 {
			t.Fatalf("boundary body length = %d, want 65536", len(body))
		}
		obHTTPStatus(t, f.do("POST", onboardingPath, body, nil))
		if n := countOnboardingRows(t, f.d.credentialsPath); n != 1 {
			t.Fatalf("64 KiB draft: %d rows, want 1", n)
		}
		// Use a fresh store so the oversized request cannot be an idempotent retry.
		f, _ = newOnboardingHTTP(t, pp, pc)
		before := f.evidence()
		body = append(body, ' ')
		if len(body) != (64<<10)+1 {
			t.Fatalf("oversized body length = %d, want 65537", len(body))
		}
		obGuardRefusal(t, f, before, "64 KiB + 1", f.do("POST", onboardingPath, body, nil), 413, "TooLarge", "the operator action body exceeds its byte limit")
	})
	t.Run("order", func(t *testing.T) {
		f := newOperatorHTTP(t)
		before := f.evidence()
		body := obBody(pp, obProfile)
		obGuardRefusal(t, f, before, "bad Origin with switch off", f.do("POST", onboardingPath, body, hdr("Origin", opOrigin+".evil")), 403, "CrossOrigin", "use an exact approval origin")
		obGuardRefusal(t, f, before, "valid POST with switch off", f.do("POST", onboardingPath, body, nil), 503, "OnboardingDisabled", "onboarding actions are not enabled on this service")
	})
	t.Run("status", func(t *testing.T) {
		f, _ := newOnboardingHTTP(t, pp)
		draft := obHTTPStatus(t, f.do("POST", onboardingPath, obBody(pp, obProfile), nil))
		row := obReadRow(t, f, draft.ID)
		href := onboardingPath + "/" + draft.ID
		if row.State != "draft" || draft.Href != href || draft.StatusHref != href+"/status.json" {
			t.Fatalf("draft row or links: %+v, %+v", row, draft)
		}
		measure := func() [32]byte {
			t.Helper()
			b, err := os.ReadFile(f.d.credentialsPath)
			if err != nil {
				t.Fatal(err)
			}
			return sha256.Sum256(b)
		}
		before := measure()
		rows := countOnboardingRows(t, f.d.credentialsPath)
		if rows != 1 {
			t.Fatalf("before GETs: %d onboarding rows, want 1", rows)
		}

		res := f.do("GET", draft.StatusHref, nil, nil)
		got := obHTTPStatus(t, res)
		want := onboardingStatusFor(row, apT0)
		if got != want || got.State != "draft" || got.Href != href || got.StatusHref != draft.StatusHref || got.Now != apT0 {
			t.Fatalf("draft status GET: %+v, want %+v", got, want)
		}
		if res.Header().Get("Cache-Control") != "no-store" || res.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Fatalf("status GET headers: %v, want no-store and nosniff", res.Header())
		}

		now := row.ExpiresAt + 600
		f.d.approveNow = func() int64 { return now }
		expired := obHTTPStatus(t, f.do("GET", draft.StatusHref, nil, nil))
		want.State, want.TerminalAt, want.Now = "expired", row.ExpiresAt, now
		if expired != want {
			t.Fatalf("expired status GET: %+v, want %+v", expired, want)
		}
		if after := measure(); after != before || countOnboardingRows(t, f.d.credentialsPath) != rows {
			t.Fatalf("status GETs changed credentials sha256 or row count: %x -> %x", before, after)
		}
		if after := obReadRow(t, f, draft.ID); !reflect.DeepEqual(after, row) {
			t.Fatalf("status GETs changed stored draft: %+v -> %+v", row, after)
		}
	})
	t.Run("missing", func(t *testing.T) {
		f, _ := newOnboardingHTTP(t, pp)
		path := onboardingPath + "/oa-" + strings.Repeat("0", 32) + "/status.json"
		obHTTPRefusal(t, "unknown status", f.do("GET", path, nil, nil), 404, "NotFound", "no onboarding action")

		f, _ = newOnboardingHTTP(t, pp)
		// Version 14 adds both onboarding tables; version 13 has neither.
		setVersion(t, f.d.credentialsPath, "DROP TABLE onboarding_effects", "DROP TABLE onboarding_actions", "PRAGMA user_version = 13")
		obHTTPRefusal(t, "older store status", f.do("GET", path, nil, nil), 503, "Unavailable", "the credentials store predates onboarding actions")
		f.d.credentialsPath = filepath.Join(t.TempDir(), "absent.db")
		for _, href := range []string{path, strings.TrimSuffix(path, "/status.json")} {
			res := f.do("GET", href, nil, nil)
			if _, err := os.Stat(f.d.credentialsPath); !errors.Is(err, fs.ErrNotExist) {
				t.Fatalf("absent credentials path after GET %s: %v, want not exist", href, err)
			}
			obHTTPRefusal(t, "absent credentials "+href, res, 503, "Disconnected", "onboarding actions could not be read or written; retry")
		}
	})
	t.Run("methods", func(t *testing.T) {
		f, _ := newOnboardingHTTP(t, pp)
		body := obBody(pp, obProfile)
		draft := obHTTPStatus(t, f.do("POST", onboardingPath, body, nil))
		before := obReadRow(t, f, draft.ID)
		const reason = "use GET for a card or status, or POST to request a draft"
		for _, method := range []string{"POST", "PUT", "DELETE"} {
			for _, path := range []string{draft.StatusHref, draft.Href} {
				obHTTPRefusal(t, method+" "+path, f.do(method, path, body, nil), 405, "MethodNotAllowed", reason)
			}
		}
		for _, path := range []string{draft.Href, draft.StatusHref} {
			res := f.do("HEAD", path, nil, nil)
			if err := approvalHeaders(res); res.Code != 405 || err != nil || res.Header().Get("Allow") != "" {
				t.Fatalf("HEAD %s: %d %v (%v), want 405 refusal headers without Allow", path, res.Code, res.Header(), err)
			}
			// The HTTP transport suppresses HEAD bodies; the recorder can expose the refusal.
			if res.Body.Len() != 0 {
				obHTTPRefusal(t, "HEAD "+path, res, 405, "MethodNotAllowed", reason)
			}
		}
		if after := obReadRow(t, f, draft.ID); !reflect.DeepEqual(after, before) || countOnboardingRows(t, f.d.credentialsPath) != 1 {
			t.Fatalf("method refusals changed stored draft or row count: %+v -> %+v", before, after)
		}
	})
	t.Run("card", func(t *testing.T) {
		f, dirs := newOnboardingHTTP(t, pp)
		const checkout = "/rig/<b>x</b>"
		draft := obHTTPStatus(t, f.do("POST", onboardingPath, obBody(pp, `"checkout":"`+checkout+`","project":"app"`), nil))
		card := func(state string, escaped, raw []string) {
			t.Helper()
			res := f.do("GET", draft.Href, nil, nil)
			if res.Code != 200 || res.Header().Get("Content-Type") != "text/html; charset=utf-8" ||
				res.Header().Get("Content-Security-Policy") != surfaceCSP || res.Header().Get("X-Content-Type-Options") != "nosniff" {
				t.Fatalf("%s card: %d %v, want 200 HTML with CSP and nosniff", state, res.Code, res.Header())
			}
			for _, want := range escaped {
				if !strings.Contains(res.Body.String(), want) {
					t.Fatalf("%s card omitted escaped text %q", state, want)
				}
			}
			for _, bad := range append(raw, "<script") {
				if strings.Contains(res.Body.String(), bad) {
					t.Fatalf("%s card rendered raw text %q", state, bad)
				}
			}
		}
		card("draft", []string{"/rig/&lt;b&gt;x&lt;/b&gt;", `data-state="draft"`}, []string{"<b>x</b>"})
		row := obReadRow(t, f, draft.ID)
		file := []byte("{\"x\":\"</pre><i>y</i>\"}\n")
		tag := func(s string) string { return fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(s))) }
		a := approval.OnboardingAction{Schema: approval.OnboardingActionSchema, ID: row.ID, Kind: row.Kind, Store: row.Store,
			Service: approval.OnboardingService{Domain: "gui/501", Label: "dev.ailang.world", Address: "127.0.0.1:7644",
				Record: tag("record"), Plist: tag("plist"), Build: tag("build")},
			Policy: tag("policy"), Checkout: checkout, CheckoutChain: []approval.OnboardingFileID{{Dev: 1, Ino: 2}, {Dev: 1, Ino: 3}},
			Destination: "/config/profiles", DestinationID: dirs[row.Kind], Target: row.Basename, Artifact: tag(string(file)),
			Profile: &approval.OnboardingProfileIntent{Project: "app", Root: ".", Toolchains: []string{tag("toolchain")}}, Review: "<script>x</script>&"}
		envelope, err := approval.CanonicalOnboardingAction(a)
		if err != nil {
			t.Fatal(err)
		}
		w, err := f.d.openConfirmationWriter()
		if err != nil {
			t.Fatal(err)
		}
		_, err = w.FreezeOnboardingDraft(boundedTestContext(t), row.ID, row.Generation, [32]byte(row.InputDigest), envelope, file, sha256.Sum256([]byte("challenge")), apT0)
		closeErr := w.Close()
		if err != nil || closeErr != nil {
			t.Fatalf("freeze card: %v, close: %v", err, closeErr)
		}
		card("frozen", []string{"/rig/&lt;b&gt;x&lt;/b&gt;", "&lt;script&gt;x&lt;/script&gt;&amp;", "{&#34;x&#34;:&#34;&lt;/pre&gt;&lt;i&gt;y&lt;/i&gt;&#34;}\n", `data-state="requested"`},
			[]string{"<b>x</b>", a.Review, "</pre><i>y</i>", string(file)})
		a.ID = "oa-" + strings.Repeat("0", 32)
		if a.ID == row.ID {
			a.ID = "oa-" + strings.Repeat("1", 32)
		}
		envelope, err = approval.CanonicalOnboardingAction(a)
		if err != nil {
			t.Fatal(err)
		}
		// Simulate damaged storage beyond the frozen-review trigger.
		setVersion(t, f.d.credentialsPath, "DROP TRIGGER onboarding_immutable_review", fmt.Sprintf("UPDATE onboarding_actions SET envelope = X'%x' WHERE id = '%s'", envelope, row.ID))
		obHTTPRefusal(t, "wrong envelope id", f.do("GET", draft.Href, nil, nil), 409, "Conflict", "onboarding action changed or conflicts with existing work")
		a.ID, a.Review = row.ID, ""
		envelope, err = approval.CanonicalOnboardingAction(a)
		if err != nil {
			t.Fatal(err)
		}
		setVersion(t, f.d.credentialsPath, fmt.Sprintf("UPDATE onboarding_actions SET envelope = X'%x' WHERE id = '%s'", envelope, row.ID))
		obHTTPRefusal(t, "invalid envelope review", f.do("GET", draft.Href, nil, nil), 409, "Conflict", "onboarding action changed or conflicts with existing work")
	})
	t.Run("verbs", func(t *testing.T) {
		f, _ := newOnboardingHTTP(t, pp)
		draft := obHTTPStatus(t, f.do("POST", onboardingPath, obBody(pp, obProfile), nil))
		for _, path := range []string{"/surface/repos", "/surface/profiles.json", "/surface/presets.json", "/surface/verb.json?q=profile+list"} {
			if res := f.do("GET", path, nil, nil); res.Code != 200 {
				t.Fatalf("GET %s: %d %s, want 200", path, res.Code, res.Body)
			}
		}
		before, rows := f.evidence().db, countOnboardingRows(t, f.d.credentialsPath)
		for _, path := range []string{draft.Href, draft.StatusHref} {
			if res := f.do("GET", path, nil, nil); res.Code != 200 {
				t.Fatalf("GET %s: %d %s, want 200", path, res.Code, res.Body)
			}
		}
		if after := f.evidence().db; after != before || countOnboardingRows(t, f.d.credentialsPath) != rows {
			t.Fatalf("onboarding GETs changed credentials sha256 or row count: %x -> %x", before, after)
		}
		w, err := f.d.openConfirmationWriter()
		if err != nil {
			t.Fatal(err)
		}
		defer w.Close()
		for _, path := range []string{draft.Href, draft.StatusHref} {
			if res := f.do("GET", path, nil, nil); res.Code != 200 {
				t.Fatalf("held-writer GET %s: %d %s, want 200", path, res.Code, res.Body)
			}
		}
	})
	t.Run("confirmBody", func(t *testing.T) {
		digest := strings.Repeat("ab", 32)
		prefix := `{"v":1,"digest":"` + digest + `"`
		wrap := func(inner string) string { return prefix + `,"webauthn":` + inner + `}` }
		padded := func(n int) string {
			inner := `{"x":"` + strings.Repeat("a", n-len(`{"x":""}`)) + `"}`
			if len(inner) != n {
				t.Fatalf("inner length = %d, want %d", len(inner), n)
			}
			return inner
		}
		for _, c := range []struct{ name, raw, inner string }{
			{"exact bytes", wrap("{ \n  \"x\" : \"abc\" \t}"), "{ \n  \"x\" : \"abc\" \t}"},
			{"exact limit", wrap(padded(16384)), padded(16384)},
			{"empty object", wrap(`{}`), `{}`},
			{"one over limit", wrap(padded(16385)), ""},
			{"invalid UTF-8", wrap("{\"x\":\"\xff\"}"), ""},
			{"NUL", wrap("{\"x\":\"\x00\"}"), ""},
			{"trailing JSON", wrap(`{}`) + `{}`, ""},
			{"duplicate top-level", prefix + `,"v":1,"webauthn":{}}`, ""},
			{"duplicate nested", wrap(`{"nested":{"x":1,"x":2}}`), ""},
			{"alias", strings.Replace(wrap(`{}`), `"digest"`, `"Digest"`, 1), ""},
			{"unknown key", prefix + `,"extra":null,"webauthn":{}}`, ""},
			{"missing assertion", prefix + `}`, ""},
			{"wrong type", strings.Replace(wrap(`{}`), `"v":1`, `"v":"1"`, 1), ""},
			{"wrong version", strings.Replace(wrap(`{}`), `"v":1`, `"v":2`, 1), ""},
			{"short digest", strings.Replace(wrap(`{}`), digest, digest[:63], 1), ""},
			{"uppercase digest", strings.Replace(wrap(`{}`), digest, strings.ToUpper(digest), 1), ""},
			{"null", wrap(`null`), ""},
			{"array", wrap(`[]`), ""},
			{"string", wrap(`"{}"`), ""},
			{"number", wrap(`1`), ""},
			{"SSH alone", prefix + `,"sshsig":"proof"}`, ""},
			{"SSH null with assertion", prefix + `,"sshsig":null,"webauthn":{}}`, ""},
			{"dismiss", prefix + `,"dismiss":true}`, ""},
			{"dismiss false with assertion", prefix + `,"dismiss":false,"webauthn":{}}`, ""},
		} {
			body, err := decodeOnboardingConfirm([]byte(c.raw))
			if c.inner == "" {
				if err == nil || !reflect.DeepEqual(body, surfacepage.ApproveBody{}) {
					t.Errorf("%s: refusal = v=%d digest=%q assertion length=%d, %v; want zero body and error", c.name, body.V, body.Digest, len(body.WebAuthn), err)
				}
			} else if err != nil || body.V != 1 || body.Digest != digest || string(body.WebAuthn) != c.inner {
				t.Errorf("%s: accepted body v=%d digest=%q assertion length=%d, %v; want v=1, digest and exact %d assertion bytes", c.name, body.V, body.Digest, len(body.WebAuthn), err, len(c.inner))
			}
		}
	})
	t.Run("cardFields", func(t *testing.T) {
		for _, c := range []struct{ kind, input, target string }{{pp, obProfile, "app.proposed.json"}, {pc, obPreset, "app-dev.json"}} {
			f, _ := newOnboardingHTTP(t, c.kind)
			draft := obHTTPStatus(t, f.do("POST", onboardingPath, obBody(c.kind, c.input), nil))
			want := onboardingStatusFor(obReadRow(t, f, draft.ID), apT0)
			before, rows := f.evidence(), countOnboardingRows(t, f.d.credentialsPath)
			res := f.do("GET", draft.Href, nil, nil)
			if res.Code != 200 {
				t.Fatalf("%s card: status %d, want 200", c.kind, res.Code)
			}
			html := res.Body.String()
			for _, field := range []struct{ id, close, text string }{
				{`id="onboarding-title"`, "</h1>", c.kind + " " + c.target},
				{`id="onboarding-state"`, "</p>", want.State},
			} {
				_, rest, found := strings.Cut(html, field.id)
				_, rest, opened := strings.Cut(rest, ">")
				got, _, closed := strings.Cut(rest, field.close)
				if !found || !opened || !closed || got != field.text {
					t.Errorf("%s card %s = %q, want %q", c.kind, field.id, got, field.text)
				}
			}
			if !strings.Contains(html, `<a href="`+draft.StatusHref+`">Action status (JSON)</a>`) {
				t.Errorf("%s card: missing status anchor with href %q", c.kind, draft.StatusHref)
			}
			if strings.Contains(html, `rel="stylesheet"`) || strings.Count(html, "<style>") != 1 ||
				!strings.Contains(html, "<style>"+string(surfacepage.OperatorStyle)+"</style>") {
				t.Errorf("%s card must inline the embedded stylesheet exactly once", c.kind)
			}
			if after := f.evidence(); after != before || rows != 1 || countOnboardingRows(t, f.d.credentialsPath) != rows {
				t.Fatalf("%s card GET changed durable evidence or row count: %+v -> %+v", c.kind, before, after)
			}
		}
	})
	t.Run("cardReason", func(t *testing.T) {
		row := store.OnboardingActionRow{ID: "oa-" + strings.Repeat("0", 32), Kind: "invalid", State: "draft", ExpiresAt: apT0 + 600}
		card, err := onboardingCardFor(row, onboardingStatusFor(row, apT0))
		if err != nil {
			t.Fatal(err)
		}
		var html bytes.Buffer
		if err := onboardingCard.Execute(&html, card); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(html.String(), `<p id="onboarding-state" data-state="unavailable">unavailable · invalid stored action identity</p>`) {
			t.Fatal("card state omitted unavailable · invalid stored action identity")
		}
		row.Kind = pp
		for _, state := range strings.Fields("draft requested confirmed claimed running succeeded failed expired cancelled uncertain") {
			row.State = state
			now := apT0
			if state == "expired" {
				// ReadOnboardingAction projects expiry before the status helper receives the row.
				now, row.TerminalAt = row.ExpiresAt, sql.NullInt64{Int64: row.ExpiresAt, Valid: true}
			}
			if got := onboardingStatusFor(row, now); got.State != state || got.Reason != "" {
				t.Errorf("valid %s projection: %+v, want state %s and no reason", state, got, state)
			}
		}
	})
	t.Run("confirmFixture", func(t *testing.T) {
		for _, kind := range []string{pp, pc} {
			r := newFrozenOnboarding(t, kind)
			before := r.evidence(t)
			ro, err := store.OpenCredentialsReadOnly(r.f.d.credentialsPath)
			if err != nil {
				t.Fatal(err)
			}
			proof, err := authority.JudgeOnboardingAction(boundedTestContext(t), ro, r.row, r.assertion, apT0)
			ro.Close()
			if err != nil || proof == nil {
				t.Fatalf("%s own assertion: %v, %v", kind, proof, err)
			}
			id, count, ok := proof.PasskeyUse()
			if !ok || proof.ApprovedBy() != "webauthn:"+obApprover || !bytes.Equal(id, apPasskey.CredentialID()) || count != 2 {
				t.Fatalf("%s proof signer/id/count: %q %x %d (%v)", kind, proof.ApprovedBy(), id, count, ok)
			}
			if after := r.evidence(t); !reflect.DeepEqual(before, after) || after.count != 1 || after.used.Valid {
				t.Fatalf("%s judge changed evidence or consumed passkey: %+v -> %+v", kind, before, after)
			}
		}
	})
	t.Run("confirmReview", func(t *testing.T) {
		for _, kind := range []string{pp, pc} {
			r := newFrozenOnboarding(t, kind)
			href := onboardingPath + "/" + r.row.ID
			want := onboardingStatus{V: 1, ID: r.row.ID, Kind: kind, Target: r.action.Target, State: "requested",
				Href: href, StatusHref: href + "/status.json", Now: apT0, CreatedAt: apT0, ExpiresAt: apT0 + 600}
			before := r.evidence(t)
			res := r.f.do("GET", want.StatusHref, nil, nil)
			if got := obHTTPStatus(t, res); got != want || !bytes.Equal(bytes.TrimSpace(res.Body.Bytes()), opJSON(want)) {
				t.Fatalf("%s requested status: %s, want %+v without extra fields", kind, res.Body, want)
			}
			if after := r.evidence(t); !reflect.DeepEqual(before, after) {
				t.Fatalf("%s status GET changed evidence: %+v -> %+v", kind, before, after)
			}
			res = r.f.do("GET", href, nil, nil)
			html := res.Body.String()
			for _, fragment := range []string{
				`<h1 id="onboarding-title">` + kind + " " + r.action.Target + "</h1>",
				`<p id="onboarding-state" data-state="requested">requested</p>`,
				`<code id="onboarding-checkout">` + template.HTMLEscapeString(r.action.Checkout) + "</code>",
				`<pre id="onboarding-review">` + template.HTMLEscapeString(r.action.Review) + "</pre>",
				`<pre id="onboarding-file">` + template.HTMLEscapeString(string(r.file)) + "</pre>",
				`<a href="` + want.StatusHref + `">Action status (JSON)</a>`, `<a href="/surface/repos">Back to Repos</a>`,
			} {
				if res.Code != 200 || !strings.Contains(html, fragment) {
					t.Fatalf("%s requested card (%d) missing %q", kind, res.Code, fragment)
				}
			}
			for _, secret := range []string{fmt.Sprintf("%x", r.digest), fmt.Sprintf("%x", r.row.Challenge.V),
				base64.RawURLEncoding.EncodeToString(r.digest[:]), base64.RawURLEncoding.EncodeToString(r.row.Challenge.V),
				"clientDataJSON", "authenticatorData", "rawId", "webauthn", base64.RawURLEncoding.EncodeToString(apPasskey.CredentialID()), r.action.Review, string(r.file)} {
				if strings.Contains(html, secret) {
					t.Fatalf("%s card exposed raw review/file or proof material %q", kind, secret)
				}
			}
			if after := r.evidence(t); !reflect.DeepEqual(before, after) {
				t.Fatalf("%s card GET changed evidence: %+v -> %+v", kind, before, after)
			}
		}
	})
	t.Run("confirmOff", func(t *testing.T) {
		f := newOperatorHTTP(t)
		if f.d.onboardingDirs != nil {
			t.Fatal("onboarding enabled by default")
		}
		held, err := store.OpenCredentials(f.d.credentialsPath)
		if err != nil {
			t.Fatal(err)
		}
		defer held.Close()
		empty := frozenOnboarding{f: f}
		before := empty.evidence(t)
		body := opJSON(map[string]any{"v": 1, "digest": strings.Repeat("0", 64), "webauthn": map[string]any{}})
		const disabled = "onboarding actions are not enabled on this service"
		obHTTPRefusal(t, "unknown while off", f.do("POST", onboardingPath+"/oa-"+strings.Repeat("0", 32)+"/confirm", body, nil), 503, "OnboardingDisabled", disabled)
		if before.rows["onboarding_actions"] != 0 || !reflect.DeepEqual(before, empty.evidence(t)) {
			t.Fatal("off unknown ID changed evidence")
		}
		r := newFrozenOnboarding(t, pc)
		dir := r.f.d.onboardingDirs[pc]
		for _, c := range []struct {
			dirs          onboardingDestinations
			status        int
			class, reason string
		}{
			{nil, 503, "OnboardingDisabled", disabled},
			{onboardingDestinations{pp: {}}, 503, "OnboardingDisabled", disabled},
			{onboardingDestinations{pc: {Dev: dir.Dev, Ino: dir.Ino + 1}}, 409, "Conflict", "onboarding action changed or conflicts with existing work"},
			{onboardingDestinations{pc: {Dev: dir.Dev + 1, Ino: dir.Ino}}, 409, "Conflict", "onboarding action changed or conflicts with existing work"},
		} {
			r.f.d.onboardingDirs = c.dirs
			before := r.evidence(t)
			obHTTPRefusal(t, fmt.Sprintf("destinations %v", c.dirs), r.f.do("POST", onboardingPath+"/"+r.row.ID+"/confirm", r.body, nil), c.status, c.class, c.reason)
			if !reflect.DeepEqual(before, r.evidence(t)) {
				t.Fatalf("refusal with destinations %v changed evidence", c.dirs)
			}
		}
	})
	t.Run("confirmOK", func(t *testing.T) {
		r := newFrozenOnboarding(t, pp)
		before := r.evidence(t)
		var clock atomic.Int64
		clock.Store(apT0)
		r.f.d.approveNow = func() int64 { return clock.Add(1) }
		href := onboardingPath + "/" + r.row.ID
		res := r.f.do("POST", href+"/confirm", append(append([]byte(" \n"), r.body...), ' '), nil)
		after := r.evidence(t)
		want := onboardingStatus{V: 1, ID: r.row.ID, Kind: pp, Target: r.row.Basename, State: "confirmed",
			Href: href, StatusHref: href + "/status.json", Now: apT0 + 2, CreatedAt: r.row.CreatedAt, ExpiresAt: r.row.ExpiresAt}
		if got := obHTTPStatus(t, res); got != want || got != onboardingStatusFor(after.row, apT0+2) || clock.Load() != apT0+2 ||
			!bytes.Equal(bytes.TrimSpace(res.Body.Bytes()), opJSON(want)) {
			t.Fatalf("confirm projection = %+v, want %+v from committed row", got, want)
		}
		if before.count != 1 || after.count != 2 || after.row.State != "confirmed" || after.row.Owner.Valid ||
			after.op.db == before.op.db || !reflect.DeepEqual(before.rows, after.rows) || !reflect.DeepEqual(before.files, after.files) {
			t.Fatalf("confirm evidence: %+v -> %+v", before, after)
		}
		before.op.db = after.op.db
		if before.op != after.op {
			t.Fatal("confirm changed World or operator evidence")
		}
	})
	t.Run("confirmFlow", func(t *testing.T) {
		for _, kind := range []string{pp, pc} {
			r := newFrozenOnboarding(t, kind)
			before := r.evidence(t)
			tables := obConfirmationTables(t, r.f.d.credentialsPath)
			href := onboardingPath + "/" + r.row.ID
			want := onboardingStatus{V: 1, ID: r.row.ID, Kind: kind, Target: r.action.Target, State: "requested",
				Href: href, StatusHref: href + "/status.json", Now: apT0, CreatedAt: apT0, ExpiresAt: apT0 + 600}
			checkStatus := func(res *httptest.ResponseRecorder) {
				t.Helper()
				if got := obHTTPStatus(t, res); got != want || approvalHeaders(res) != nil ||
					!bytes.Equal(bytes.TrimSpace(res.Body.Bytes()), opJSON(want)) {
					t.Fatalf("%s status = %s %v, want exact %+v and approval headers", kind, res.Body, res.Header(), want)
				}
			}
			unchanged := func(e onboardingEvidence) {
				t.Helper()
				if !reflect.DeepEqual(e, r.evidence(t)) {
					t.Fatalf("%s read changed durable evidence", kind)
				}
			}
			checkStatus(r.f.do("GET", want.StatusHref, nil, nil))
			unchanged(before)
			card := r.f.do("GET", href, nil, nil)
			for _, fragment := range []string{
				`<h1 id="onboarding-title">` + kind + " " + r.action.Target + "</h1>",
				`<p id="onboarding-state" data-state="requested">requested</p>`,
				`<pre id="onboarding-review">` + template.HTMLEscapeString(r.action.Review) + "</pre>",
				`<pre id="onboarding-file">` + template.HTMLEscapeString(string(r.file)) + "</pre>",
				`<a href="` + want.StatusHref + `">Action status (JSON)</a>`,
			} {
				if card.Code != 200 || !strings.Contains(card.Body.String(), fragment) {
					t.Fatalf("%s requested card (%d) missing %q", kind, card.Code, fragment)
				}
			}
			unchanged(before)
			if before.row.State != "requested" || before.row.Generation != 2 || before.row.Assertion.Valid ||
				before.row.ApprovedBy.Valid || before.row.ConfirmedAt.Valid || before.row.Owner.Valid || before.row.OwnerGeneration.Valid ||
				before.row.TerminalAt.Valid || before.count != 1 || before.used.Valid || before.rows["onboarding_actions"] != 1 || before.rows["onboarding_effects"] != 0 {
				t.Fatalf("%s unexpected requested evidence: %+v", kind, before)
			}
			var clock atomic.Int64
			clock.Store(apT0)
			r.f.d.approveNow = func() int64 { return clock.Add(1) }
			want.State, want.Now = "confirmed", apT0+2
			checkStatus(r.f.do("POST", href+"/confirm", r.body, nil))
			if clock.Load() != apT0+2 {
				t.Fatalf("%s confirm sampled clock %d, want %d", kind, clock.Load(), apT0+2)
			}
			after := r.evidence(t)
			if after.count != 2 || after.used != (sql.NullInt64{Int64: apT0 + 2, Valid: true}) {
				t.Fatalf("%s passkey count/approver last use = %d/%+v, want 2/%d", kind, after.count, after.used, apT0+2)
			}
			wantRow := before.row
			wantRow.State = "confirmed"
			wantRow.Assertion = sql.Null[[]byte]{V: r.assertion, Valid: true}
			wantRow.ApprovedBy = sql.NullString{String: "webauthn:" + obApprover, Valid: true}
			wantRow.ConfirmedAt = sql.NullInt64{Int64: apT0 + 2, Valid: true}
			if !reflect.DeepEqual(after.row, wantRow) {
				t.Fatalf("%s persisted confirmation row differs (confirmed_at = %+v, want %+v)", kind, after.row.ConfirmedAt, wantRow.ConfirmedAt)
			}
			if before.op.db == after.op.db {
				t.Fatal("confirmation did not change credentials")
			}
			before.op.db = after.op.db
			if before.op != after.op || !reflect.DeepEqual(before.files, after.files) || !reflect.DeepEqual(before.rows, after.rows) {
				t.Fatalf("%s confirmation changed World, directories or row counts", kind)
			}
			if got := obConfirmationTables(t, r.f.d.credentialsPath); !reflect.DeepEqual(tables, got) {
				t.Fatalf("%s confirmation changed unrelated rows or untouched key fields: %x -> %x", kind, tables, got)
			}
			r.f.d.approveNow = clock.Load
			checkStatus(r.f.do("GET", want.StatusHref, nil, nil))
			unchanged(after)
		}
	})
	confirmRefusal := func(t *testing.T, r frozenOnboarding, before onboardingEvidence, what string, res *httptest.ResponseRecorder, status int, class, reason string) {
		t.Helper()
		obHTTPRefusal(t, what, res, status, class, reason)
		if res.Header().Get("Location") != "" || !reflect.DeepEqual(before, r.evidence(t)) {
			t.Fatalf("%s: Location %q or changed evidence", what, res.Header().Get("Location"))
		}
	}
	confirmPathOf := func(r frozenOnboarding) string { return onboardingPath + "/" + r.row.ID + "/confirm" }
	t.Run("confirmPath", func(t *testing.T) {
		r := newFrozenOnboarding(t, pp)
		before, cp := r.evidence(t), confirmPathOf(r)
		const foreign, exact = "localhost:7644.evil", "use the exact onboarding action path"
		const misdirected = `this daemon does not serve the approval surface at host "localhost:7644.evil"`
		badID := "an onboarding action id is oa- and 32 lowercase hex digits"
		host := func(q *http.Request) { q.Host = foreign }
		for _, p := range []string{cp + "/", onboardingPath + "/oa-XYZ/confirm", cp} {
			confirmRefusal(t, r, before, "foreign Host "+p, r.f.do("POST", p, r.body, host), 421, "MisdirectedRequest", misdirected)
		}
		spy := &operatorBodySpy{}
		q := httptest.NewRequest("POST", cp, spy)
		q = q.WithContext(context.WithValue(q.Context(), http.LocalAddrContextKey, &net.TCPAddr{Port: 7644}))
		q.Host = foreign
		q.Header.Set("Origin", opOrigin)
		q.Header.Set("Sec-Fetch-Site", "same-origin")
		q.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.f.handler.ServeHTTP(w, q)
		confirmRefusal(t, r, before, "foreign Host with clean path and body spy", w, 421, "MisdirectedRequest", misdirected)
		if spy.reads != 0 {
			t.Fatalf("foreign Host reached body read %d times", spy.reads)
		}
		for _, p := range []string{cp + "/", strings.Replace(cp, "/confirm", "%2Fconfirm", 1), cp + "?x=1"} {
			confirmRefusal(t, r, before, "dirty path "+p, r.f.do("POST", p, r.body, nil), 400, "BadRequest", exact)
		}
		for _, p := range []string{onboardingPath + "/oa-XYZ/confirm", cp[:len(cp)-len("confirm")] + "x", onboardingPath + "/oa-XYZ/x"} {
			if strings.HasPrefix(p, onboardingPath+"/oa-XYZ") {
				confirmRefusal(t, r, before, "bad id "+p, r.f.do("POST", p, r.body, nil), 400, "BadRequest", badID)
			} else {
				confirmRefusal(t, r, before, "bad suffix "+p, r.f.do("POST", p, r.body, nil), 404, "NotFound", "no onboarding action route")
			}
		}
		for _, m := range []string{"GET", "HEAD", "PUT", "PATCH", "DELETE", "OPTIONS"} {
			res := r.f.do(m, cp, r.body, nil)
			if res.Header().Get("Allow") != "" {
				t.Fatalf("%s confirm sent Allow %v", m, res.Header())
			}
			if m == "HEAD" {
				if err := approvalHeaders(res); res.Code != 405 || err != nil || !reflect.DeepEqual(before, r.evidence(t)) {
					t.Fatalf("HEAD confirm: %d %v (%v), want 405 refusal headers and unchanged evidence", res.Code, res.Header(), err)
				}
				continue
			}
			confirmRefusal(t, r, before, m+" confirm", res, 405, "MethodNotAllowed", "use POST to confirm an onboarding action")
		}
	})
	t.Run("confirmHeaders", func(t *testing.T) {
		r := newFrozenOnboarding(t, pp)
		before, cp := r.evidence(t), confirmPathOf(r)
		add := func(k, v string) func(*http.Request) { return func(q *http.Request) { q.Header.Add(k, v) } }
		const forbidden, cross, fetch = "use the operator card without a session or cookie", "use an exact approval origin", "Sec-Fetch-Site must be same-origin when sent"
		for _, c := range []struct {
			what          string
			edit          func(*http.Request)
			status        int
			class, reason string
		}{
			{"Authorization alone", hdr("Authorization", "Bearer x"), 403, "Forbidden", forbidden},
			{"Cookie alone", hdr("Cookie", "s=x"), 403, "Forbidden", forbidden},
			{"Origin absent", hdr("Origin", ""), 403, "CrossOrigin", cross},
			{"Origin present empty", func(q *http.Request) { q.Header["Origin"] = []string{""} }, 403, "CrossOrigin", cross},
			{"Origin null", hdr("Origin", "null"), 403, "CrossOrigin", cross},
			{"Origin foreign", hdr("Origin", "http://evil.example"), 403, "CrossOrigin", cross},
			{"Origin evil suffix", hdr("Origin", opOrigin+".evil"), 403, "CrossOrigin", cross},
			{"two Origins, good first", add("Origin", "http://evil.example"), 403, "CrossOrigin", cross},
			{"Sec-Fetch-Site cross-site", hdr("Sec-Fetch-Site", "cross-site"), 403, "CrossOrigin", fetch},
			{"two Sec-Fetch-Site", add("Sec-Fetch-Site", "cross-site"), 403, "CrossOrigin", fetch},
			{"Content-Type text/plain", hdr("Content-Type", "text/plain"), 415, "UnsupportedMediaType", "use application/json"},
			{"Content-Type missing", hdr("Content-Type", ""), 415, "UnsupportedMediaType", "use application/json"},
			{"two Content-Types", add("Content-Type", "text/plain"), 415, "UnsupportedMediaType", "use application/json"},
		} {
			confirmRefusal(t, r, before, c.what, r.f.do("POST", cp, r.body, c.edit), c.status, c.class, c.reason)
		}
		if after := obReadRow(t, r.f, r.row.ID); after.State != "requested" {
			t.Fatalf("header refusals left state %q, want requested", after.State)
		}
	})
	t.Run("confirmSize", func(t *testing.T) {
		r := newFrozenOnboarding(t, pp)
		pad := func(n int) []byte {
			if len(r.body) > n {
				t.Fatalf("proof body is %d bytes, over %d", len(r.body), n)
			}
			return append(append([]byte(nil), r.body...), strings.Repeat(" ", n-len(r.body))...)
		}
		if got := obHTTPStatus(t, r.f.do("POST", confirmPathOf(r), pad(20480), nil)); got.State != "confirmed" {
			t.Fatalf("exact 20 KiB proof: state %q, want confirmed", got.State)
		}
		r = newFrozenOnboarding(t, pp)
		before, cp := r.evidence(t), confirmPathOf(r)
		confirmRefusal(t, r, before, "20 KiB + 1", r.f.do("POST", cp, pad(20481), nil), 413, "TooLarge", "the operator action body exceeds its byte limit")
		q := httptest.NewRequest("POST", cp, iotest.ErrReader(errors.New("reader failed")))
		q = q.WithContext(context.WithValue(q.Context(), http.LocalAddrContextKey, &net.TCPAddr{Port: 7644}))
		q.Host = "localhost:7644"
		q.Header.Set("Origin", opOrigin)
		q.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.f.handler.ServeHTTP(w, q)
		confirmRefusal(t, r, before, "failing reader", w, 400, "BadRequest", "the operator action body could not be read")
	})
	t.Run("confirmOrder", func(t *testing.T) {
		f := newOperatorHTTP(t)
		empty, cp := frozenOnboarding{f: f}, onboardingPath+"/oa-"+strings.Repeat("0", 32)+"/confirm"
		before := empty.evidence(t)
		framed := opJSON(map[string]any{"v": 1, "digest": strings.Repeat("0", 64), "webauthn": map[string]any{}})
		const disabled, bad = "onboarding actions are not enabled on this service", "send a v1 digest and passkey assertion"
		sshsig := []byte("-----BEGIN SSH SIGNATURE-----\nU1NIU0lH\n-----END SSH SIGNATURE-----\n")
		for _, c := range []struct {
			what          string
			body          []byte
			edit          func(*http.Request)
			status        int
			class, reason string
		}{
			{"cross-origin and malformed JSON", []byte(`{"v":`), hdr("Origin", opOrigin+".evil"), 403, "CrossOrigin", "use an exact approval origin"},
			{"malformed proof", []byte(`{"v":1,"digest":`), nil, 400, "BadRequest", bad},
			{"SSH-shaped JSON", opJSON(map[string]any{"v": 1, "digest": strings.Repeat("0", 64), "sshsig": string(sshsig)}), nil, 400, "BadRequest", bad},
			{"raw sshsig", sshsig, nil, 400, "BadRequest", bad},
			{"framed proof", framed, nil, 503, "OnboardingDisabled", disabled},
		} {
			confirmRefusal(t, empty, before, c.what, f.do("POST", cp, c.body, c.edit), c.status, c.class, c.reason)
		}
		// The disabled answer comes before humanMu: hold it and the off confirm must still answer.
		done := make(chan *httptest.ResponseRecorder, 1)
		f.d.humanMu.Lock()
		go func() { done <- f.do("POST", cp, framed, nil) }()
		var res *httptest.ResponseRecorder
		select {
		case res = <-done:
		case <-time.After(2 * time.Second):
		}
		f.d.humanMu.Unlock()
		if res == nil {
			<-done
			t.Fatal("off confirm blocked on humanMu")
		}
		confirmRefusal(t, empty, before, "off confirm with humanMu held", res, 503, "OnboardingDisabled", disabled)
	})
	t.Run("confirmReject", func(t *testing.T) {
		const notApproved = "the enrolled key did not confirm this exact action"
		r := newFrozenOnboarding(t, pp)
		h, err := approval.OnboardingActionMessageHash([32]byte(r.row.Digest.V), [32]byte(r.row.Challenge.V), r.row.ExpiresAt)
		if err != nil {
			t.Fatal(err)
		}
		withProof := func(r frozenOnboarding, assertion []byte) []byte {
			return opJSON(map[string]any{"v": 1, "digest": fmt.Sprintf("%x", r.digest), "webauthn": json.RawMessage(assertion)})
		}
		refuse := func(r frozenOnboarding, what string, assertion []byte) {
			t.Run(what, func(t *testing.T) {
				before := r.evidence(t)
				confirmRefusal(t, r, before, what, r.f.do("POST", confirmPathOf(r), withProof(r, assertion), nil), 422, "NotApproved", notApproved)
				if before.row.State != "requested" || before.row.Assertion.Valid || before.row.ApprovedBy.Valid {
					t.Fatalf("%s: row is %+v, want requested and unused", what, before.row)
				}
			})
		}
		refuse(r, "empty webauthn", []byte("{}"))
		refuse(r, "forged signature", apPasskey.Assert(opOrigin, "localhost", h, 2, approvaltest.Edit{BadSignature: true}))
		refuse(r, "missing UV", apPasskey.Assert(opOrigin, "localhost", h, 2, approvaltest.Edit{Clear: 0x04}))
		refuse(r, "wrong RP ID", apPasskey.Assert(opOrigin, "elsewhere.invalid", h, 2))
		refuse(r, "wrong client origin", apPasskey.Assert("http://localhost:7645", "localhost", h, 2))
		refuse(r, "unknown key", approvaltest.NewPasskey(approval.AlgEdDSA, 44).Assert(opOrigin, "localhost", h, 2))
		refuse(r, "counter 0", apPasskey.Assert(opOrigin, "localhost", h, 0))
		refuse(r, "stale counter 1", apPasskey.Assert(opOrigin, "localhost", h, 1))
		revoked := newFrozenOnboarding(t, pp)
		revoked.f.write(func(ctx context.Context, c *store.Credentials) error { return c.RevokeApprover(ctx, obApprover, apT0) })
		refuse(revoked, "revoked enrollment", revoked.assertion)
		// Clean control: refusals consumed neither key nor counter, so the same valid proof confirms.
		if res := r.f.do("POST", confirmPathOf(r), r.body, nil); obHTTPStatus(t, res).State != "confirmed" || r.evidence(t).count != 2 {
			t.Fatalf("valid control: %d %s", res.Code, res.Body)
		}
	})
	t.Run("confirmBinding", func(t *testing.T) {
		const conflict = "onboarding action changed or conflicts with existing work"
		r := newFrozenOnboarding(t, pp)
		refuse := func(what, id string, body []byte, status int, class, reason, state string) {
			t.Run(what, func(t *testing.T) {
				before := r.evidence(t)
				confirmRefusal(t, r, before, what, r.f.do("POST", onboardingPath+"/"+id+"/confirm", body, nil), status, class, reason)
				if id == r.row.ID && before.row.State != state || id != r.row.ID && state != "" && obReadRow(t, r.f, id).State != state {
					t.Fatalf("%s: row state %q, want %q", what, before.row.State, state)
				}
			})
		}
		refuse("missing", "oa-"+strings.Repeat("0", 32), r.body, 404, "NotFound", "no onboarding action", "")
		refuse("wrong digest", r.row.ID, bytes.Replace(r.body, []byte(fmt.Sprintf("%x", r.digest)), []byte(strings.Repeat("0", 64)), 1), 409, "Conflict", conflict, "requested")
		a := r.action
		a.Artifact = fmt.Sprintf("sha256:%x", sha256.Sum256(append(bytes.Clone(r.file), ' ')))
		raw, err := approval.CanonicalOnboardingAction(a)
		if err != nil {
			t.Fatal(err)
		}
		h, err := approval.OnboardingActionMessageHash(sha256.Sum256(raw), [32]byte(r.row.Challenge.V), r.row.ExpiresAt)
		if err != nil || sha256.Sum256(raw) == r.digest {
			t.Fatalf("changed review is not a distinct canonical action: %v", err)
		}
		other := opJSON(map[string]any{"v": 1, "digest": fmt.Sprintf("%x", r.digest), "webauthn": json.RawMessage(apPasskey.Assert(opOrigin, "localhost", h, 2))})
		refuse("changed reviewed file", r.row.ID, other, 422, "NotApproved", "the enrolled key did not confirm this exact action", "requested")
		draft := obHTTPStatus(t, r.f.do("POST", onboardingPath, []byte(strings.Replace(string(obBody(pc, obPreset)), "0123456789abcdef0123456789abcdef", "fedcba9876543210fedcba9876543210", 1)), nil))
		refuse("draft", draft.ID, r.body, 409, "Conflict", conflict, "draft")
		r.f.write(func(ctx context.Context, c *store.Credentials) error {
			return c.CancelOnboarding(ctx, r.row.ID, r.row.Generation, apT0)
		})
		refuse("cancelled", r.row.ID, r.body, 409, "Conflict", conflict, "cancelled")
	})
	// clocked replaces the handler clock with successive samples (the last repeats) and records any sample taken outside humanMu.
	clocked := func(r frozenOnboarding, free *atomic.Bool, samples ...int64) {
		var n atomic.Int64
		r.f.d.approveNow = func() int64 {
			if r.f.d.humanMu.TryLock() {
				r.f.d.humanMu.Unlock()
				free.Store(true)
			}
			return samples[min(int(n.Add(1))-1, len(samples)-1)]
		}
	}
	released := func(t *testing.T, r frozenOnboarding, what string) {
		t.Helper()
		if !r.f.d.humanMu.TryLock() {
			t.Fatalf("%s: humanMu still held after the response", what)
		}
		r.f.d.humanMu.Unlock()
	}
	const expired, busy, disconnected = "the action is outside its signed lifetime; review again", "credentials writer busy; retry", "onboarding actions could not be read or written; retry"
	t.Run("confirmClock", func(t *testing.T) {
		var free atomic.Bool
		ok := newFrozenOnboarding(t, pp)
		clocked(ok, &free, apT0+1, apT0+2)
		if res := ok.f.do("POST", confirmPathOf(ok), ok.body, nil); obHTTPStatus(t, res).State != "confirmed" || free.Load() || ok.evidence(t).count != 2 {
			t.Fatalf("locked confirm: %d %s, sample outside lock %v", res.Code, res.Body, free.Load())
		}
		released(t, ok, "success")
		refuse := func(what string, samples func(store.OnboardingActionRow) []int64) {
			t.Run(what, func(t *testing.T) {
				var free atomic.Bool
				r := newFrozenOnboarding(t, pp)
				clocked(r, &free, samples(r.row)...)
				before := r.evidence(t)
				confirmRefusal(t, r, before, what, r.f.do("POST", confirmPathOf(r), r.body, nil), 409, "Expired", expired)
				if before.row.State != "requested" || before.row.Assertion.Valid || before.row.ApprovedBy.Valid || free.Load() {
					t.Fatalf("%s: row %+v or sample outside lock %v", what, before.row, free.Load())
				}
				released(t, r, what)
			})
		}
		refuse("expires between samples", func(row store.OnboardingActionRow) []int64 { return []int64{apT0 + 1, row.ExpiresAt} })
		refuse("equality at first use", func(row store.OnboardingActionRow) []int64 { return []int64{row.ExpiresAt} })
		refuse("clock behind", func(row store.OnboardingActionRow) []int64 { return []int64{row.CreatedAt - 1} })
		refuse("projected expired", func(row store.OnboardingActionRow) []int64 { return []int64{row.ExpiresAt + 1} })
		var fresh atomic.Bool
		control := newFrozenOnboarding(t, pp)
		clocked(control, &fresh, apT0+1)
		if res := control.f.do("POST", confirmPathOf(control), control.body, nil); obHTTPStatus(t, res).State != "confirmed" || fresh.Load() {
			t.Fatalf("clean control: %d %s", res.Code, res.Body)
		}
	})
	t.Run("confirmBusy", func(t *testing.T) {
		held := func(r frozenOnboarding) func() {
			w, err := store.OpenCredentials(r.f.d.credentialsPath)
			if err != nil {
				t.Fatal(err)
			}
			return func() {
				if err := w.Close(); err != nil {
					t.Fatal(err)
				}
			}
		}
		unused := func(what string, e onboardingEvidence) {
			t.Helper()
			if e.row.State != "requested" || e.row.Assertion.Valid || e.row.ApprovedBy.Valid || e.used.Valid || e.count != 1 {
				t.Fatalf("%s: row %+v used %v count %d, want requested and unused", what, e.row, e.used, e.count)
			}
		}
		r := newFrozenOnboarding(t, pp)
		release := held(r)
		before := r.evidence(t)
		res := r.f.do("POST", confirmPathOf(r), r.body, nil)
		confirmRefusal(t, r, before, "held writer", res, 503, "Busy", busy)
		if res.Header().Get("Retry-After") != "1" {
			t.Fatalf("held writer Retry-After = %q, want 1", res.Header().Get("Retry-After"))
		}
		unused("held writer", before)
		release()
		released(t, r, "held writer")
		if res := r.f.do("POST", confirmPathOf(r), r.body, nil); obHTTPStatus(t, res).State != "confirmed" || r.evidence(t).count != 2 {
			t.Fatalf("same proof after release: %d %s", res.Code, res.Body)
		}
		forged := newFrozenOnboarding(t, pp)
		h, err := approval.OnboardingActionMessageHash(forged.digest, [32]byte(forged.row.Challenge.V), forged.row.ExpiresAt)
		if err != nil {
			t.Fatal(err)
		}
		body := opJSON(map[string]any{"v": 1, "digest": fmt.Sprintf("%x", forged.digest), "webauthn": json.RawMessage(apPasskey.Assert(opOrigin, "localhost", h, 2, approvaltest.Edit{BadSignature: true}))})
		release, before = held(forged), forged.evidence(t)
		res = forged.f.do("POST", confirmPathOf(forged), body, nil)
		confirmRefusal(t, forged, before, "held writer, forged proof", res, 422, "NotApproved", "the enrolled key did not confirm this exact action")
		if res.Header().Get("Retry-After") != "" {
			t.Fatalf("judge refusal carried Retry-After %q", res.Header().Get("Retry-After"))
		}
		unused("forged proof", before)
		release()
		unreadable := newFrozenOnboarding(t, pp)
		unreadable.f.confirmSQL("UPDATE approvers SET enrolled_at='unreadable' WHERE name=?", obApprover)
		before = unreadable.evidence(t)
		confirmRefusal(t, unreadable, before, "unreadable enrolment", unreadable.f.do("POST", confirmPathOf(unreadable), unreadable.body, nil), 503, "Disconnected", disconnected)
		unused("unreadable enrolment", before)
		cut := newFrozenOnboarding(t, pp)
		cut.f.confirmSQL(`CREATE TRIGGER interrupt_confirm BEFORE UPDATE OF approved_by ON onboarding_actions
			BEGIN SELECT RAISE(ABORT, 'fixture: interrupted after passkey use'); END`)
		before = cut.evidence(t)
		confirmRefusal(t, cut, before, "interrupted CAS", cut.f.do("POST", confirmPathOf(cut), cut.body, nil), 503, "Disconnected", disconnected)
		unused("interrupted CAS", before)
		cut.f.confirmSQL("DROP TRIGGER interrupt_confirm")
		if res := cut.f.do("POST", confirmPathOf(cut), cut.body, nil); obHTTPStatus(t, res).State != "confirmed" {
			t.Fatalf("same proof after interruption: %d %s", res.Code, res.Body)
		}
	})
	// tallied freezes a fresh action and installs the S2c9 disposable AFTER UPDATE triggers in its store only: key uses of
	// obApprover, transitions to confirmed and to claimed each append one s2e6 row to package_reservations. events reads
	// (key uses, confirmations, claims, actions, effects) from a fresh read-only handle.
	tallied := func(t *testing.T, kind string) (frozenOnboarding, func() [5]int) {
		t.Helper()
		r := newFrozenOnboarding(t, kind)
		log := func(what string) string {
			return `BEGIN INSERT INTO package_reservations VALUES ('s2e6', '` + what + `:' || (SELECT count(*) FROM package_reservations), '', '', '', ''); END`
		}
		r.f.confirmSQL(`CREATE TRIGGER s2e6_key AFTER UPDATE OF sign_count ON webauthn_credentials WHEN NEW.name = '` + obApprover + `' ` + log("key"))
		r.f.confirmSQL(`CREATE TRIGGER s2e6_confirmed AFTER UPDATE OF state ON onboarding_actions WHEN NEW.state = 'confirmed' AND OLD.state <> 'confirmed' ` + log("confirmed"))
		r.f.confirmSQL(`CREATE TRIGGER s2e6_claimed AFTER UPDATE OF state ON onboarding_actions WHEN NEW.state = 'claimed' AND OLD.state <> 'claimed' ` + log("claimed"))
		return r, func() (n [5]int) {
			t.Helper()
			db, err := sql.Open("sqlite", (&url.URL{Scheme: "file", Path: r.f.d.credentialsPath, RawQuery: "mode=ro"}).String())
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			q := `SELECT count(*) FROM package_reservations WHERE episode_id = 's2e6' AND scope LIKE '`
			for i, s := range []string{q + `key:%'`, q + `confirmed:%'`, q + `claimed:%'`, `SELECT count(*) FROM onboarding_actions`, `SELECT count(*) FROM onboarding_effects`} {
				if err := db.QueryRowContext(boundedTestContext(t), s).Scan(&n[i]); err != nil {
					t.Fatal(err)
				}
			}
			return n
		}
	}
	var noEvents, onceOnly = [5]int{0, 0, 0, 1, 0}, [5]int{1, 1, 0, 1, 0}
	signed := func(t *testing.T, r frozenOnboarding, digest string, count uint32) []byte {
		t.Helper()
		h, err := approval.OnboardingActionMessageHash([32]byte(r.row.Digest.V), [32]byte(r.row.Challenge.V), r.row.ExpiresAt)
		if err != nil {
			t.Fatal(err)
		}
		return opJSON(map[string]any{"v": 1, "digest": digest, "webauthn": json.RawMessage(apPasskey.Assert(opOrigin, "localhost", h, count))})
	}
	// settled sets a clock, confirms once at apT0+1 (count 1 to 2, one key use and one confirmation) and snapshots the evidence.
	settled := func(t *testing.T, kind string) (r frozenOnboarding, events func() [5]int, clk *atomic.Int64, snap onboardingEvidence) {
		t.Helper()
		r, events = tallied(t, kind)
		clk = new(atomic.Int64)
		clk.Store(apT0 + 1)
		r.f.d.approveNow = clk.Load
		if got := events(); got != noEvents {
			t.Fatalf("%s baseline events %v, want %v", kind, got, noEvents)
		}
		if res := r.f.do("POST", confirmPathOf(r), r.body, nil); obHTTPStatus(t, res).State != "confirmed" {
			t.Fatalf("%s first confirm: %d %s", kind, res.Code, res.Body)
		}
		snap = r.evidence(t)
		if snap.count != 2 || !snap.used.Valid || events() != onceOnly || snap.row.State != "confirmed" {
			t.Fatalf("%s after first confirm: count %d used %v events %v row %+v", kind, snap.count, snap.used, events(), snap.row)
		}
		return r, events, clk, snap
	}
	// replayed asserts an exact retry's 200 projection at now and that nothing was written since snap.
	replayed := func(t *testing.T, what string, r frozenOnboarding, events func() [5]int, snap onboardingEvidence, res *httptest.ResponseRecorder, want onboardingStatus) {
		t.Helper()
		if got := obHTTPStatus(t, res); got != want || !reflect.DeepEqual(snap, r.evidence(t)) || events() != onceOnly {
			t.Fatalf("%s: %+v, want %+v with evidence and events %v unchanged (now %v)", what, got, want, onceOnly, events())
		}
		released(t, r, what)
	}
	t.Run("confirmReplay", func(t *testing.T) {
		const conflict = "onboarding action changed or conflicts with existing work"
		for _, kind := range []string{pp, pc} {
			r, events, clk, snap := settled(t, kind)
			clk.Store(apT0 + 30)
			replayed(t, kind+" exact retry", r, events, snap, r.f.do("POST", confirmPathOf(r), r.body, nil), onboardingStatusFor(snap.row, apT0+30))
			refuse := func(what string, body []byte) {
				t.Helper()
				confirmRefusal(t, r, snap, kind+" "+what, r.f.do("POST", confirmPathOf(r), body, nil), 409, "Conflict", conflict)
				if events() != onceOnly {
					t.Fatalf("%s %s: events %v, want %v", kind, what, events(), onceOnly)
				}
				released(t, r, what)
			}
			other := newFrozenOnboarding(t, kind)
			if res := other.f.do("POST", confirmPathOf(other), signed(t, other, fmt.Sprintf("%x", other.digest), 3), nil); obHTTPStatus(t, res).State != "confirmed" {
				t.Fatalf("%s count 3 is not a valid first proof: %d %s", kind, res.Code, res.Body)
			}
			refuse("different valid assertion", signed(t, r, fmt.Sprintf("%x", r.digest), 3))
			refuse("different digest", bytes.Replace(r.body, []byte(fmt.Sprintf("%x", r.digest)), []byte(strings.Repeat("0", 64)), 1))
			spaced := bytes.Replace(r.body, []byte(`"webauthn":{`), []byte(`"webauthn":{ `), 1)
			var wrapped struct{ WebAuthn json.RawMessage }
			var compact bytes.Buffer
			if err := json.Unmarshal(spaced, &wrapped); err != nil || json.Compact(&compact, wrapped.WebAuthn) != nil || !bytes.Equal(compact.Bytes(), r.assertion) || bytes.Equal(spaced, r.body) {
				t.Fatalf("%s whitespace body is not an equal value with different bytes: %v", kind, err)
			}
			refuse("whitespace-only change", spaced)
			late, lateEvents, lateClk, lateSnap := settled(t, kind)
			lateClk.Store(lateSnap.row.ExpiresAt + 1)
			projected := lateSnap.row
			projected.State, projected.TerminalAt = "expired", sql.NullInt64{Int64: projected.ExpiresAt, Valid: true}
			want := onboardingStatusFor(projected, projected.ExpiresAt+1)
			if want.State != "expired" || want.TerminalAt != projected.ExpiresAt {
				t.Fatalf("%s late projection: %+v", kind, want)
			}
			replayed(t, kind+" late exact retry", late, lateEvents, lateSnap, late.f.do("POST", confirmPathOf(late), late.body, nil), want)
		}
	})
	t.Run("confirmLost", func(t *testing.T) {
		for _, kind := range []string{pp, pc} {
			r, events := tallied(t, kind)
			_ = r.f.do("POST", confirmPathOf(r), r.body, nil) // the reply is dropped: neither decoded nor inspected
			snap := r.evidence(t)
			if snap.row.State != "confirmed" || snap.count != 2 || !snap.used.Valid || events() != onceOnly || snap.op.effects != 0 {
				t.Fatalf("%s commit seen from a fresh reader: %+v count %d used %v events %v", kind, snap.row, snap.count, snap.used, events())
			}
			var clk atomic.Int64
			clk.Store(apT0 + 30)
			r.f.d.approveNow = clk.Load
			replayed(t, kind+" retry of the lost reply", r, events, snap, r.f.do("POST", confirmPathOf(r), r.body, nil), onboardingStatusFor(snap.row, apT0+30))
		}
	})
	t.Run("confirmDouble", func(t *testing.T) {
		type reply struct {
			code int
			body []byte
			err  error
		}
		for _, kind := range []string{pp, pc} {
			for round := range 10 {
				r, events := tallied(t, kind)
				r.f.d.approveNow = func() int64 { return apT0 + 1 }
				if got := events(); got != noEvents {
					t.Fatalf("%s round %d baseline events %v", kind, round, got)
				}
				var out [2]reply
				start, ready, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
				for i := range out {
					go func() {
						defer func() { done <- struct{}{} }()
						ready <- struct{}{}
						<-start
						ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
						defer cancel()
						req, err := http.NewRequestWithContext(ctx, "POST", r.f.server.URL+confirmPathOf(r), bytes.NewReader(r.body))
						if err != nil {
							out[i].err = err
							return
						}
						req.Header.Set("Origin", opOrigin)
						req.Header.Set("Content-Type", "application/json")
						res, err := r.f.server.Client().Do(req)
						if err != nil {
							out[i].err = err
							return
						}
						defer res.Body.Close()
						out[i].code = res.StatusCode
						out[i].body, out[i].err = io.ReadAll(res.Body)
					}()
				}
				<-ready
				<-ready
				close(start)
				<-done
				<-done
				snap := r.evidence(t)
				want := opJSON(onboardingStatusFor(snap.row, apT0+1))
				for i, o := range out {
					if o.err != nil || o.code != 200 || !bytes.Equal(bytes.TrimSpace(o.body), want) {
						t.Fatalf("%s round %d reply %d: %d %s (%v), want 200 %s", kind, round, i, o.code, o.body, o.err, want)
					}
				}
				if snap.row.State != "confirmed" || snap.count != 2 || events() != onceOnly {
					t.Fatalf("%s round %d after the pair: state %s count %d events %v, want %v", kind, round, snap.row.State, snap.count, events(), onceOnly)
				}
				released(t, r, kind+" pair")
			}
		}
	})
	// crossed (S2e7 decision 7) puts one V4 row beside the onboarding row on one fixture and key (count 2, unused). into: the V4
	// assertion rides the onboarding body to the onboarding route; else the onboarding assertion rides the V4 body to V4's route.
	// The crossing goes first, so only the challenge (W6) can refuse it; then the source proof on its own route (count 2) and the
	// recipient's own proof (count 3) both succeed. v4 requests the V4 row, whose kind and options must be those of want.
	crossed := func(t *testing.T, kind string, v4 func(*operatorHTTP) operatorStatus, want string, into bool) {
		t.Helper()
		const notApproved = "the enrolled key did not confirm this exact action"
		r, events := tallied(t, kind)
		s := v4(r.f)
		row := r.f.row(s.ID)
		a, err := approval.DecodeOperatorAction(row.Action)
		if err != nil || row.Kind != want || a.Kind != want || a.Options.ConfirmOnSurface != (want == "finish") || want == "start" && (!a.Options.Headless || a.Options.Ready) {
			t.Fatalf("%s: V4 row kind %q, action kind %q options %+v (%v), want a confirmable %s", kind, row.Kind, a.Kind, a.Options, err, want)
		}
		hv, err := approval.OperatorActionMessageHash([32]byte(row.Digest), [32]byte(row.Challenge), row.ExpiresAt)
		ho, err2 := approval.OnboardingActionMessageHash([32]byte(r.row.Digest.V), [32]byte(r.row.Challenge.V), r.row.ExpiresAt)
		if err != nil || err2 != nil {
			t.Fatal(err, err2)
		}
		hx, ox := fmt.Sprintf("%x", row.Digest), fmt.Sprintf("%x", r.digest)
		proof := func(h [32]byte, n uint32) []byte { return apPasskey.Assert(opOrigin, "localhost", h, n) }
		v4Path, obPath := s.Href+"/confirm", confirmPathOf(r)
		cross, crossBody, src, srcBody, recv, recvBody := v4Path, approveBody(hx, proof(ho, 2)), obPath, r.body, v4Path, approveBody(hx, proof(hv, 3))
		if into {
			cross, crossBody, src, srcBody, recv, recvBody = obPath, approveBody(ox, proof(hv, 2)), v4Path, approveBody(hx, proof(hv, 2)), obPath, signed(t, r, ox, 3)
		}
		assertion := func(body []byte) string {
			var b struct{ WebAuthn json.RawMessage }
			if err := json.Unmarshal(body, &b); err != nil || len(b.WebAuthn) == 0 {
				t.Fatal("no assertion in body", err)
			}
			return string(b.WebAuthn)
		}
		if assertion(crossBody) != assertion(srcBody) {
			t.Fatalf("%s: the crossed assertion is not the source route's assertion", kind)
		}
		if row.State != "requested" || events() != noEvents {
			t.Fatalf("%s: V4 row %+v or events %v are not a fresh pair", kind, row, events())
		}
		before := r.evidence(t)
		res := r.f.do("POST", cross, crossBody, nil)
		obHTTPRefusal(t, kind+" crossing", res, 422, "NotApproved", notApproved)
		if res.Header().Get("Location") != "" || !reflect.DeepEqual(before, r.evidence(t)) || !reflect.DeepEqual(row, r.f.row(s.ID)) || events() != noEvents {
			t.Fatalf("%s crossing changed evidence (count %d, last used %v), a row or events %v", kind, r.evidence(t).count, r.evidence(t).used, events())
		}
		released(t, r, kind+" crossing")
		own := func(what string, to string, body []byte, id string) {
			res := r.f.do("POST", to, body, nil)
			var got struct{ ID, State string }
			if err := json.Unmarshal(res.Body.Bytes(), &got); err != nil || res.Code != 200 || got.ID != id || got.State != "confirmed" {
				t.Fatalf("%s %s: %d %s (%v), want 200 confirmed", kind, what, res.Code, res.Body, err)
			}
			released(t, r, kind+" "+what)
		}
		ids := map[string]string{obPath: r.row.ID, v4Path: s.ID}
		own("source on its own route", src, srcBody, ids[src])
		own("recipient's own proof", recv, recvBody, ids[recv])
		if after := r.evidence(t); after.count != 3 || !after.used.Valid || after.row.State != "confirmed" || events() != [5]int{2, 1, 0, 1, 0} || r.f.row(s.ID).State != "confirmed" {
			t.Fatalf("%s after both proofs: count %d row %s events %v", kind, after.count, after.row.State, events())
		}
	}
	start := func(f *operatorHTTP) operatorStatus { return f.request(opRequest(1)) }
	// finish publishes a valid review of episode "ep" under readiness both, then posts the actual verb review's argv, no task.
	finish := func(f *operatorHTTP) operatorStatus {
		path, err := store.CanonicalPath(f.d.credentialsPath)
		catalogue := map[string]json.RawMessage{}
		if err2 := json.Unmarshal(f.h.Catalogue, &catalogue); err != nil || err2 != nil {
			f.t.Fatal(err, err2)
		}
		catalogue[store.OperatorFinishCatalogueKey] = opJSON(map[string]store.OperatorFinishReview{"ep": {Store: path, Episode: "ep",
			Preset: "p", Report: "finish crossing", Commit: store.OperatorLocalCommit{Message: "signed local finish"}}})
		f.h.Catalogue, f.h.Readiness = opJSON(catalogue), "both"
		f.publish()
		doc, err := os.ReadFile("../../docs/QUICKSTART.md")
		_, usage, _ := strings.Cut(string(doc), "### Prepare a local finish in the World app")
		_, usage, _ = strings.Cut(usage, "```text\n")
		command, _, ok := strings.Cut(usage, "\n```")
		if err != nil || !ok {
			f.t.Fatal("QUICKSTART finish fixture is absent", err)
		}
		res := f.do("GET", "/surface/verb.json?q="+url.QueryEscape(command), nil, nil)
		var review verbAnswer
		if err := json.Unmarshal(res.Body.Bytes(), &review); err != nil || res.Code != 200 || review.Outcome != "review" {
			f.t.Fatalf("finish review: %d %s (%v)", res.Code, res.Body, err)
		}
		return f.request(operatorRequestBody{Argv: review.Argv, OperationID: opRequest(35).OperationID, CatalogueGeneration: review.CatalogueGeneration})
	}
	for _, c := range []struct {
		name, want string
		v4         func(*operatorHTTP) operatorStatus
		into       bool
	}{{"startIn", "start", start, true}, {"startOut", "start", start, false}, {"finishIn", "finish", finish, true}, {"finishOut", "finish", finish, false}} {
		t.Run(c.name, func(t *testing.T) {
			for _, kind := range []string{pp, pc} {
				crossed(t, kind, c.v4, c.want, c.into)
			}
		})
	}
	// S2e8 (decision 7): one live mint request or really prepared allowance beside the onboarding row, on one fixture and key.
	// Each crossing goes first, while the key is unused (E11(b)), so only the challenge (W6) can refuse it.
	tableRows := func(t *testing.T, r frozenOnboarding, table string) (n int) {
		t.Helper()
		db, err := sql.Open("sqlite", (&url.URL{Scheme: "file", Path: r.f.d.credentialsPath, RawQuery: "mode=ro"}).String())
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		if err := db.QueryRowContext(boundedTestContext(t), "SELECT count(*) FROM "+table).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	uncrossed := func(t *testing.T, what string, r frozenOnboarding, events func() [5]int, path string, body []byte) string {
		t.Helper()
		before := r.evidence(t)
		if before.count != 1 || before.used.Valid || events() != noEvents {
			t.Fatalf("%s: the key is not unused before the crossing: sign_count %d last_used_at %+v events %v", what, before.count, before.used, events())
		}
		res := r.f.do("POST", path, body, nil)
		got := requireRefusal(t, what, res, 422, "NotApproved")
		if after := r.evidence(t); res.Header().Get("Location") != "" || !reflect.DeepEqual(before, after) || events() != noEvents ||
			after.rows["standing_allowances"] != 0 || tableRows(t, r, "surface_approvals") != 0 {
			t.Fatalf("%s changed evidence (count %d, last used %v, rows %v) or events %v", what, after.count, after.used, after.rows, events())
		}
		released(t, r, what)
		return got.Reason
	}
	confirmed := func(t *testing.T, what string, r frozenOnboarding, body []byte) {
		t.Helper()
		if got := obHTTPStatus(t, r.f.do("POST", confirmPathOf(r), body, nil)); got.ID != r.row.ID || got.State != "confirmed" {
			t.Fatalf("%s: %+v, want %s confirmed", what, got, r.row.ID)
		}
		released(t, r, what)
	}
	// ended requires one confirmation and no claim or effect, whatever counter the mint or grant route stored.
	ended := func(t *testing.T, what string, r frozenOnboarding, events func() [5]int, table string) {
		t.Helper()
		if n := events(); n[1] != 1 || n[2] != 0 || n[3] != 1 || n[4] != 0 || r.evidence(t).row.State != "confirmed" || tableRows(t, r, table) != 1 {
			t.Fatalf("%s after both proofs: events %v row %+v %s %d", what, n, r.evidence(t).row, table, tableRows(t, r, table))
		}
	}
	pendingMint := func(t *testing.T, r frozenOnboarding) store.MintRequestRow {
		t.Helper()
		ro, err := store.OpenCredentialsReadOnly(r.f.d.credentialsPath)
		if err != nil {
			t.Fatal(err)
		}
		defer ro.Close()
		row, ok, err := ro.MintRequest(boundedTestContext(t), "mr-00000000000000e8")
		if err != nil || !ok || row.Consumed || row.ExpiresAt <= apT0 {
			t.Fatalf("mint request is not live and pending: %+v %v %v", row, ok, err)
		}
		return row
	}
	approved := func(t *testing.T, what string, r frozenOnboarding, row store.MintRequestRow, assertion []byte) {
		t.Helper()
		res := r.f.do("POST", "/surface/approve/"+row.RequestID, approveBody(row.Digest, assertion), nil)
		var got surfacepage.ApproveRecorded
		if err := json.Unmarshal(res.Body.Bytes(), &got); err != nil || res.Code != 200 || !got.Recorded || got.Request != row.RequestID || got.ApprovedBy != "webauthn:"+obApprover {
			t.Fatalf("%s: %d %s (%v), want 200 recorded", what, res.Code, res.Body, err)
		}
		released(t, r, what)
	}
	// prepared runs the real prepare POST over a disposable preset and returns the challenge as the row the signer reads.
	prepared := func(t *testing.T, r frozenOnboarding) store.MintRequestRow {
		t.Helper()
		if r.f.d.presetsDir == "" {
			r.f.d.presetsDir = t.TempDir()
			preset := `{"schema":"world/preset/v1","name":"demo-preset","repo":"/tmp/demo-repo","remote":"origin","base":"main","agent":"claude","ttl_s":7200,"grants":[{"effect":"Workspace.Read","scope":"worktree","budget":100}],"daemon":"service"}`
			if err := os.WriteFile(filepath.Join(r.f.d.presetsDir, "demo-preset.json"), []byte(preset), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		res := r.f.do("POST", "/surface/allowances", []byte(`{"v":1,"action":"prepare","preset":"demo-preset","max_per_day":5,"valid_days":7}`), nil)
		var p struct {
			Preset    string `json:"preset"`
			Digest    string `json:"digest"`
			Challenge string `json:"challenge"`
			ExpiresAt int64  `json:"expires_at"`
			MaxPerDay int    `json:"max_per_day"`
			ValidDays int    `json:"valid_days"`
		}
		if err := json.Unmarshal(res.Body.Bytes(), &p); err != nil || res.Code != 200 || p.Preset != "demo-preset" || len(p.Digest) != 64 ||
			len(p.Challenge) != 64 || p.ExpiresAt <= apT0 || p.MaxPerDay != 5 || p.ValidDays != 7 {
			t.Fatalf("prepare: %d %s (%v)", res.Code, res.Body, err)
		}
		return store.MintRequestRow{Digest: p.Digest, Challenge: p.Challenge, ExpiresAt: p.ExpiresAt}
	}
	grantBody := func(p store.MintRequestRow, assertion []byte) []byte {
		return opJSON(map[string]any{"v": 1, "action": "grant", "challenge": p.Challenge, "webauthn": json.RawMessage(assertion)})
	}
	granted := func(t *testing.T, what string, r frozenOnboarding, body []byte) {
		t.Helper()
		res := r.f.do("POST", "/surface/allowances", body, nil)
		var got struct {
			ID         string `json:"allowance_id"`
			Preset     string `json:"preset_name"`
			ApprovedBy string `json:"approved_by"`
		}
		if err := json.Unmarshal(res.Body.Bytes(), &got); err != nil || res.Code != 200 || !strings.HasPrefix(got.ID, "sa-") || got.Preset != "demo-preset" || got.ApprovedBy != "webauthn:"+obApprover {
			t.Fatalf("%s: %d %s (%v), want 200 granted", what, res.Code, res.Body, err)
		}
		released(t, r, what)
	}
	const unconfirmed = "the enrolled key did not confirm this exact action"
	t.Run("mintIn", func(t *testing.T) {
		for _, kind := range []string{pp, pc} {
			r, events := tallied(t, kind)
			r.f.putRequest("mr-00000000000000e8", "w269", apT0-30)
			row := pendingMint(t, r)
			assertion := assertionFor(t, apPasskey, row, 2)
			if reason := uncrossed(t, kind+" mint into onboarding", r, events, confirmPathOf(r), approveBody(fmt.Sprintf("%x", r.digest), assertion)); reason != unconfirmed {
				t.Fatalf("%s mintIn reason = %q, want %q", kind, reason, unconfirmed)
			}
			pendingMint(t, r) // still pending after the refusal
			approved(t, kind+" source on the mint route", r, row, assertion)
			confirmed(t, kind+" recipient's own proof", r, signed(t, r, fmt.Sprintf("%x", r.digest), 3))
			ended(t, kind+" mintIn", r, events, "surface_approvals")
		}
	})
	t.Run("mintOut", func(t *testing.T) {
		for _, kind := range []string{pp, pc} {
			r, events := tallied(t, kind)
			r.f.putRequest("mr-00000000000000e8", "w269", apT0-30)
			row := pendingMint(t, r)
			reason := uncrossed(t, kind+" onboarding into mint", r, events, "/surface/approve/"+row.RequestID, approveBody(row.Digest, r.assertion))
			if !strings.Contains(reason, approval.ErrChallenge.Error()) {
				t.Fatalf("%s mintOut reason = %q, want the challenge error", kind, reason)
			}
			pendingMint(t, r) // still pending after the refusal
			confirmed(t, kind+" source on the onboarding route", r, r.body)
			approved(t, kind+" recipient's own proof", r, row, assertionFor(t, apPasskey, row, 3))
			ended(t, kind+" mintOut", r, events, "surface_approvals")
		}
	})
	t.Run("allowanceIn", func(t *testing.T) {
		for _, kind := range []string{pp, pc} {
			r, events := tallied(t, kind)
			p := prepared(t, r)
			assertion := assertionFor(t, apPasskey, p, 2)
			if reason := uncrossed(t, kind+" allowance into onboarding", r, events, confirmPathOf(r), approveBody(fmt.Sprintf("%x", r.digest), assertion)); reason != unconfirmed {
				t.Fatalf("%s allowanceIn reason = %q, want %q", kind, reason, unconfirmed)
			}
			granted(t, kind+" source on the grant route", r, grantBody(p, assertion))
			confirmed(t, kind+" recipient's own proof", r, signed(t, r, fmt.Sprintf("%x", r.digest), 3))
			ended(t, kind+" allowanceIn", r, events, "standing_allowances")
		}
	})
	t.Run("allowanceOut", func(t *testing.T) {
		for _, kind := range []string{pp, pc} {
			r, events := tallied(t, kind)
			p := prepared(t, r)
			reason := uncrossed(t, kind+" onboarding into grant", r, events, "/surface/allowances", grantBody(p, r.assertion))
			if !strings.Contains(reason, approval.ErrChallenge.Error()) {
				t.Fatalf("%s allowanceOut reason = %q, want the challenge error", kind, reason)
			}
			confirmed(t, kind+" source on the onboarding route", r, r.body)
			p = prepared(t, r) // the refused grant consumed the challenge
			granted(t, kind+" recipient's own proof", r, grantBody(p, assertionFor(t, apPasskey, p, 3)))
			ended(t, kind+" allowanceOut", r, events, "standing_allowances")
		}
	})
}

func obGuardRefusal(t *testing.T, f *operatorHTTP, before opEvidence, what string, res *httptest.ResponseRecorder, status int, class, reason string) {
	t.Helper()
	obHTTPRefusal(t, what, res, status, class, reason)
	if n := countOnboardingRows(t, f.d.credentialsPath); n != 0 {
		t.Fatalf("%s: %d onboarding rows after refusal, want 0", what, n)
	}
	if after := f.evidence(); after != before {
		t.Fatalf("%s changed durable evidence: %+v -> %+v", what, before, after)
	}
}

func obHTTPRefusal(t *testing.T, what string, res *httptest.ResponseRecorder, status int, class, reason string) {
	t.Helper()
	if got := requireRefusal(t, what, res, status, class); got.Reason != reason {
		t.Fatalf("%s reason = %q, want %q", what, got.Reason, reason)
	}
}

func obHTTPStatus(t *testing.T, res *httptest.ResponseRecorder) onboardingStatus {
	t.Helper()
	if res == nil {
		t.Fatal("POST did not return a response")
	}
	var got onboardingStatus
	if err := json.Unmarshal(res.Body.Bytes(), &got); err != nil || res.Code != 200 ||
		res.Header().Get("Content-Type") != "application/json" || !verbs.ValidOperatorActionID(got.ID) {
		t.Fatalf("draft POST: %d %v %s (%v), want 200 JSON with valid id", res.Code, res.Header(), res.Body, err)
	}
	return got
}

func obReadRow(t *testing.T, f *operatorHTTP, id string) store.OnboardingActionRow {
	t.Helper()
	ro, err := store.OpenCredentialsReadOnly(f.d.credentialsPath)
	if err != nil {
		t.Fatal(err)
	}
	defer ro.Close()
	row, err := ro.ReadOnboardingAction(boundedTestContext(t), id, apT0)
	if err != nil {
		t.Fatal(err)
	}
	return row
}

const obApprover = "fixture-passkey"

type frozenOnboarding struct {
	f                     *operatorHTTP
	paths                 map[string]string
	row                   store.OnboardingActionRow
	action                approval.OnboardingAction
	digest                [32]byte
	file, assertion, body []byte
}

// newFrozenOnboarding requests a real draft, then freezes a disposable review in the test writer.
func newFrozenOnboarding(t *testing.T, kind string) frozenOnboarding {
	t.Helper()
	pp, pc := approval.OnboardingProfilePropose, approval.OnboardingPresetCreate
	f, dirs, paths := newOnboardingHTTPDirs(t, pp, pc)
	f.enrolPasskey(obApprover, apPasskey, opOrigin)
	input, target := obProfile, "app.proposed.json"
	if kind == pc {
		input, target = obPreset, "app-dev.json"
	}
	draft := obHTTPStatus(t, f.do("POST", onboardingPath, obBody(kind, input), nil))
	href := onboardingPath + "/" + draft.ID
	r := frozenOnboarding{f: f, paths: paths, row: obReadRow(t, f, draft.ID)}
	before := r.evidence(t)
	status := obHTTPStatus(t, f.do("GET", href+"/status.json", nil, nil))
	row, dir := r.row, dirs[kind]
	served, err := store.CanonicalPath(f.d.credentialsPath)
	if err != nil || !reflect.DeepEqual(before, r.evidence(t)) || status != draft || status.State != "draft" || status.Kind != kind || status.Target != target ||
		status.Href != href || status.StatusHref != href+"/status.json" || row.State != "draft" || row.Kind != kind || row.Store != served ||
		row.Basename != target || string(row.Input) != "{"+input+"}" ||
		row.DestDev != strconv.FormatUint(dir.Dev, 10) || row.DestIno != strconv.FormatUint(dir.Ino, 10) {
		t.Fatalf("%s draft status or directory/input binding: %+v, %+v, %v", kind, status, row, err)
	}
	tag := func(s string) string { return fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(s))) }
	file := []byte("{\"target\":\"" + target + "\",\"x\":\"</pre><i>y</i>\"}\n")
	a := approval.OnboardingAction{Schema: approval.OnboardingActionSchema, ID: row.ID, Kind: kind, Store: served,
		Service: approval.OnboardingService{Domain: "gui/501", Label: "dev.ailang.world.fixture", Address: apLoopback,
			Record: tag("record"), Plist: tag("plist"), Build: tag("build")},
		Policy: tag("policy"), Checkout: "/rig/src/app", CheckoutChain: []approval.OnboardingFileID{{Dev: 1, Ino: 2}, {Dev: 1, Ino: 3}},
		Destination: paths[kind], DestinationID: dir, Target: target, Artifact: tag(string(file)),
		Review: "Save " + target + "\n<script>x</script>&"}
	if kind == pp {
		a.Profile = &approval.OnboardingProfileIntent{Project: "app", Root: ".", Toolchains: []string{tag("toolchain")}}
	} else {
		a.Preset = &approval.OnboardingPresetIntent{Checkout: a.Checkout, Name: "app-dev", Base: "main", BaseOID: strings.Repeat("f", 40),
			Remote: "origin", RemoteURL: tag("remote"), Agent: "codex", Model: "", Mode: "headless", SeTools: true, Profile: "app",
			ProfileSHA: tag("profile"), HealthStartedAt: apT0 - 20, HealthBuild: a.Service.Build}
	}
	raw, err := approval.CanonicalOnboardingAction(a)
	if err != nil {
		t.Fatal(err)
	}
	challenge := sha256.Sum256([]byte(row.ID))
	f.write(func(ctx context.Context, w *store.Credentials) error {
		_, err := w.FreezeOnboardingDraft(ctx, row.ID, row.Generation, [32]byte(row.InputDigest), raw, file, challenge, apT0)
		return err
	})
	row = obReadRow(t, f, row.ID)
	digest := sha256.Sum256(raw)
	if row.State != "requested" || !row.Digest.Valid || !bytes.Equal(row.Digest.V, digest[:]) || !row.Challenge.Valid ||
		!bytes.Equal(row.Challenge.V, challenge[:]) || !bytes.Equal(row.Envelope.V, raw) || !bytes.Equal(row.Artifact.V, file) || row.Owner.Valid || row.Assertion.Valid {
		t.Fatalf("%s frozen row differs from fixture: %+v", kind, row)
	}
	h, err := approval.OnboardingActionMessageHash([32]byte(row.Digest.V), [32]byte(row.Challenge.V), row.ExpiresAt)
	if err != nil {
		t.Fatal(err)
	}
	body := opJSON(map[string]any{"v": 1, "digest": fmt.Sprintf("%x", digest), "webauthn": json.RawMessage(apPasskey.Assert(opOrigin, "localhost", h, 2))})
	var wrapped struct{ WebAuthn json.RawMessage }
	if err := json.Unmarshal(body, &wrapped); err != nil {
		t.Fatal(err)
	}
	if decoded, err := decodeOnboardingConfirm(body); err != nil || decoded.Digest != fmt.Sprintf("%x", digest) || !bytes.Equal(decoded.WebAuthn, wrapped.WebAuthn) {
		t.Fatalf("%s confirm body lost digest or assertion bytes: %v", kind, err)
	}
	r.row, r.action, r.digest, r.file, r.assertion, r.body = row, a, digest, file, wrapped.WebAuthn, body
	e := r.evidence(t)
	for table, n := range e.rows {
		want := 0
		if table == "onboarding_actions" || table == "approvers" || table == "webauthn_credentials" {
			want = 1
		}
		if n != want {
			t.Fatalf("%s fixture %s count = %d, want %d", kind, table, n, want)
		}
	}
	if e.count != 1 || e.used.Valid || e.op.actions != 0 || e.op.operations != 0 || len(e.files) != 0 {
		t.Fatalf("%s fixture is not inert with an unused key: %+v", kind, e)
	}
	return r
}

type onboardingEvidence struct {
	op    opEvidence
	rows  map[string]int
	row   store.OnboardingActionRow
	count int64
	used  sql.NullInt64
	files []string
}

// evidence observes the persisted row at the pinned clock, even when the HTTP clock advances.
func (r frozenOnboarding) evidence(t *testing.T) onboardingEvidence {
	t.Helper()
	e := onboardingEvidence{op: r.f.evidence(), rows: make(map[string]int)}
	db, err := sql.Open("sqlite", (&url.URL{Scheme: "file", Path: r.f.d.credentialsPath, RawQuery: "mode=ro"}).String())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := boundedTestContext(t)
	for _, table := range strings.Fields("onboarding_actions onboarding_effects approvers webauthn_credentials standing_allowances allowance_draws mint_requests verb_requests") {
		var n int
		if err := db.QueryRowContext(ctx, "SELECT count(*) FROM "+table).Scan(&n); err != nil {
			t.Fatal(err)
		}
		e.rows[table] = n
	}
	if r.row.ID != "" {
		e.row = obReadRow(t, r.f, r.row.ID)
	}
	if err := db.QueryRowContext(ctx, "SELECT sign_count, last_used_at FROM webauthn_credentials JOIN approvers USING(name) WHERE name = ?", obApprover).Scan(&e.count, &e.used); err != nil && !errors.Is(err, sql.ErrNoRows) {
		t.Fatal(err)
	}
	for _, dir := range r.paths {
		if err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || path == dir {
				return err
			}
			entry := path
			if !d.IsDir() {
				b, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				entry += fmt.Sprintf(" sha256:%x", sha256.Sum256(b))
			}
			e.files = append(e.files, entry)
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	sort.Strings(e.files)
	return e
}

// obConfirmationTables observes every other credentials table, excluding only the
// two key-use columns. The onboarding action's complete row is checked separately.
func obConfirmationTables(t *testing.T, path string) map[string][32]byte {
	t.Helper()
	db, err := sql.Open("sqlite", (&url.URL{Scheme: "file", Path: path, RawQuery: "mode=ro"}).String())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := boundedTestContext(t)
	digests := make(map[string][32]byte)
	for _, spec := range []struct {
		table, columns, order string
		count                 int
	}{
		{"allowance_draws", "*", "draw_id", 0},
		{"approvers", "name, format, public_key, enrolled_at, revoked_at", "name", 1},
		{"episode_starts", "*", "episode", 0},
		{"key_decisions", "*", "request_ref", 0},
		{"mint_requests", "*", "request_id", 0},
		{"narrow_children", "*", "child_credential_id", 0},
		{"onboarding_effects", "*", "identity", 0},
		{"operator_action_steps", "*", "kind, identity", 0},
		{"operator_actions", "*", "id", 0},
		{"operator_runner_state", "*", "singleton", 1},
		{"package_reservations", "*", "episode_id, scope", 0},
		{"session_credentials", "*", "credential_id", 0},
		{"standing_allowances", "*", "allowance_id", 0},
		{"surface_approvals", "*", "request_id", 0},
		{"verb_requests", "*", "request_id", 0},
		{"webauthn_credentials", "name, credential_id, rp_id, origin, alg, aaguid, backup_eligible", "name", 1},
	} {
		rows, err := db.QueryContext(ctx, "SELECT "+spec.columns+" FROM "+spec.table+" ORDER BY "+spec.order)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		columns, err := rows.Columns()
		if err != nil {
			t.Fatal(err)
		}
		values, dest := make([]any, len(columns)), make([]any, len(columns))
		for i := range values {
			dest[i] = &values[i]
		}
		h, count := sha256.New(), 0
		for rows.Next() {
			if err := rows.Scan(dest...); err != nil {
				t.Fatal(err)
			}
			fmt.Fprintf(h, "%#v\n", values)
			count++
		}
		if err := rows.Err(); err != nil || count != spec.count {
			t.Fatalf("%s: %d rows, want %d (%v)", spec.table, count, spec.count, err)
		}
		digests[spec.table] = [32]byte(h.Sum(nil))
	}
	return digests
}
