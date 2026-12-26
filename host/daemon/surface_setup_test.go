package daemon

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval/approvaltest"
)

const setupLocalhost = "localhost:7644"

func getSetupStatus(t *testing.T, a approvalRig, host string) (surfaceSetupStatus, string) {
	t.Helper()
	rec := a.serve(http.MethodGet, "/surface/setup-status.json", host, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("setup status = %d: %s", rec.Code, rec.Body.String())
	}
	if err := approvalHeaders(rec); err != nil {
		t.Fatal(err)
	}
	var out surfaceSetupStatus
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out, rec.Body.String()
}

func TestSurfaceSetupStatusFresh(t *testing.T) {
	a := newApprovalRig(t)
	a.d.interpreterVersion = "AILANG v9.9.9"
	got, raw := getSetupStatus(t, a, apLoopback)
	want := surfaceSetupStatus{
		Schema:      SurfaceSetupStatusSchema,
		Daemon:      surfaceSetupDaemon{Version: Version, Build: CurrentBuild().VCSRevision},
		Origin:      surfaceSetupOrigin{Host: apLoopback, Origin: "http://" + apLoopback},
		Store:       got.Store, // checked below
		Passkey:     surfaceSetupPasskey{Approvers: []surfaceSetupApprover{}},
		Runner:      surfaceSetupRunner{Status: setupRunnerNotInstalled},
		Apps:        surfaceSetupApps{InstalledNames: []string{}},
		Unavailable: []string{},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
	if got.Store.HasTransitions || got.Store.InterpreterVersion != "AILANG v9.9.9" || got.Store.ToolVersion != "" {
		t.Errorf("store = %+v", got.Store)
	}
	seedTransitionRegistry(t, a.d.store)
	if after, _ := getSetupStatus(t, a, apLoopback); !after.Store.HasTransitions {
		t.Error("the transitions head was not reported")
	}
	if dir := filepath.Dir(a.d.cfg.DBPath); strings.Contains(raw, dir) {
		t.Errorf("a machine path is shown: %s", raw)
	}
}

func TestSurfaceSetupStatusRefusals(t *testing.T) {
	a := newApprovalRig(t)
	requireRefusal(t, "query", a.serve(http.MethodGet, "/surface/setup-status.json?x=1", apLoopback, nil), http.StatusBadRequest, "BadRequest")
	requireRefusal(t, "host", a.serve(http.MethodGet, "/surface/setup-status.json", "evil.example", nil), http.StatusMisdirectedRequest, "MisdirectedRequest")
	if rec := a.serve(http.MethodPost, "/surface/setup-status.json", apLoopback, nil); rec.Code == http.StatusOK {
		t.Error("POST was served")
	}
}

// A passkey counts as matching only on the exact origin it was enrolled at, and a revoked one is
// listed but not counted.
func TestSurfaceSetupStatusPasskeys(t *testing.T) {
	a := newApprovalRig(t)
	a.enrolPasskey("laptop", approvaltest.NewPasskey(-7, 1), "http://"+setupLocalhost)
	a.enrolPasskey("lost", approvaltest.NewPasskey(-7, 2), "http://"+setupLocalhost)
	cardExec(t, a, fmt.Sprintf(`UPDATE approvers SET revoked_at = %d WHERE name = 'lost'`, apT0))

	local, _ := getSetupStatus(t, a, setupLocalhost)
	if !local.Origin.PasskeyOriginReady || local.Origin.Origin != "http://"+setupLocalhost {
		t.Errorf("origin = %+v", local.Origin)
	}
	want := surfaceSetupPasskey{EnrolledCount: 1, MatchingOriginCount: 1, Approvers: []surfaceSetupApprover{
		{Name: "laptop", Format: "webauthn", Origin: "http://" + setupLocalhost, Active: true},
		{Name: "lost", Format: "webauthn", Origin: "http://" + setupLocalhost},
	}}
	if !reflect.DeepEqual(local.Passkey, want) {
		t.Errorf("passkey = %+v", local.Passkey)
	}
	ip, _ := getSetupStatus(t, a, apLoopback)
	if ip.Origin.PasskeyOriginReady || ip.Passkey.EnrolledCount != 1 || ip.Passkey.MatchingOriginCount != 0 {
		t.Errorf("on the IP address: %+v %+v", ip.Origin, ip.Passkey)
	}
}

func TestSurfaceSetupStatusRunner(t *testing.T) {
	build := CurrentBuild().ExecutableSHA256
	if build == "" {
		t.Skip("this build has no executable digest")
	}
	for _, tc := range []struct {
		name, record, readiness string
		seen                    int64
		want                    surfaceSetupRunner
	}{
		{"installed, never seen", `{"uninstalled":false}`, "", 0, surfaceSetupRunner{Installed: true, Status: setupRunnerUnavailable}},
		{"uninstalled", `{"uninstalled":true}`, "", 0, surfaceSetupRunner{Status: setupRunnerNotInstalled}},
		{"damaged record", `{`, "", 0, surfaceSetupRunner{Status: setupRunnerNotInstalled}},
		{"both", `{}`, "both", apT0 - 1, surfaceSetupRunner{Installed: true, StartReady: true, FinishReady: true, Status: setupRunnerReady}},
		{"start only", `{}`, "start", apT0 - 1, surfaceSetupRunner{Installed: true, StartReady: true, Status: setupRunnerStartOnly}},
		{"finish only, no record", "", "finish", apT0 - 1, surfaceSetupRunner{Installed: true, FinishReady: true, Status: setupRunnerFinishOnly}},
		{"stale heartbeat", `{}`, "both", apT0 - 60, surfaceSetupRunner{Installed: true, Status: setupRunnerUnavailable}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := newApprovalRig(t)
			if tc.record != "" {
				if err := os.WriteFile(filepath.Join(filepath.Dir(a.d.cfg.DBPath), "operator-runner.json"), []byte(tc.record), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if tc.readiness != "" {
				cardExec(t, a, fmt.Sprintf(`INSERT INTO operator_runner_state VALUES(1, 7, 'runner', 1, '%s', %d, '%s', 1, NULL)`, build, tc.seen, tc.readiness))
			}
			if got, _ := getSetupStatus(t, a, apLoopback); got.Runner != tc.want {
				t.Errorf("runner = %+v, want %+v", got.Runner, tc.want)
			}
		})
	}
	t.Run("record beside presets dir", func(t *testing.T) {
		a := newApprovalRig(t)
		root := t.TempDir()
		a.d.presetsDir = filepath.Join(root, "presets")
		if err := os.WriteFile(filepath.Join(root, "operator-runner.json"), []byte(`{"uninstalled":false}`), 0o600); err != nil {
			t.Fatal(err)
		}
		want := surfaceSetupRunner{Installed: true, Status: setupRunnerUnavailable}
		if got, _ := getSetupStatus(t, a, apLoopback); got.Runner != want {
			t.Errorf("runner = %+v, want %+v", got.Runner, want)
		}
	})
}

func TestSurfaceSetupStatusReposAndUnavailable(t *testing.T) {
	a := newApprovalRig(t)
	seedAssistantLiveState(t, a.d) // two presets, one fresh and one stale allowance
	if err := os.WriteFile(filepath.Join(a.d.presetsDir, "broken.json"), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, _ := getSetupStatus(t, a, apLoopback)
	if want := (surfaceSetupRepos{PresetCount: 2, ActiveAllowanceCount: 1, StaleAllowanceCount: 1}); got.Repos != want {
		t.Errorf("repos = %+v, want %+v", got.Repos, want)
	}

	// An unreadable credentials store is named; the rest of the checklist still answers.
	a.d.credentialsPath = filepath.Join(t.TempDir(), "absent.db")
	got, _ = getSetupStatus(t, a, apLoopback)
	if !reflect.DeepEqual(got.Unavailable, []string{"credentials"}) || got.Runner.Status != setupRunnerUnknown || got.Repos.PresetCount != 2 {
		t.Errorf("without credentials: %+v", got)
	}
}
