package main

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/execcheck"
)

func TestExecCheckReadsGrantsLikeTheLoader(t *testing.T) {
	exec := `{"effect":"Workspace.Exec","scope":"worktree","budget":50}`
	long := `{"effect":"Workspace.ExecLong","scope":"worktree","budget":50}`
	set := `{"set":"se-tools","budget":50}`
	cases := []struct {
		name, grants string
		exec, long   bool
	}{
		{"exec", exec, true, false}, {"both", exec + "," + long, true, true}, {"set", set, true, false}, {"set-long", set + "," + long, true, true},
		{"read", `{"effect":"Workspace.Read","scope":"worktree","budget":50}`, false, false},
		{"zero", `{"effect":"Workspace.Exec","scope":"worktree","budget":0}`, true, false},
	}
	t.Run("decoded", func(t *testing.T) {
		t.Setenv("HOME", t.TempDir())
		for _, c := range cases {
			p, err := execcheck.ParsePreset([]byte(`{"name":"p","repo":"/fixture","base":"dev","profile":"proj","grants":[` + c.grants + `]}`))
			if err != nil || p.Exec != c.exec || p.Long != c.long {
				t.Errorf("%s: grants %+v, %v; want %v,%v", c.name, p, err, c.exec, c.long)
			}
		}
		for _, bad := range []string{`{"effect":"Workspace.Exec","scope":"worktree"}`, `{"set":"se-tools","budget":null}`, `{"set":"se-tools","budget":-1}`, `{"set":"se-tools","effect":"Workspace.Exec","budget":1}`, `{"set":"unknown","budget":1}`, `{"effect":"Workspace.Exec","budget":1}`, `{"effect":"Workspace.ExecLong","scope":"worktree","budget":1,"extra":""}`} {
			p, err := execcheck.ParsePreset([]byte(`{"name":"p","repo":"/fixture","base":"dev","profile":"proj","grants":[` + exec + `,` + bad + `]}`))
			if err == nil || p.Profile != "proj" || p.Exec || p.Long {
				t.Errorf("invalid grant %s: %+v %v", bad, p, err)
			}
		}
		p, err := execcheck.ParsePreset([]byte(`{"name":"p","repo":"/fixture","base":"dev","profile":"proj","grants":[{"effect":"Workspace.Exec","scope":"other","budget":1}]}`))
		if err != nil || p.Exec != hasGrant([]broker.Capability{{Effect: broker.EffectWorkspaceExec, Scope: "other"}}, broker.EffectWorkspaceExec) || !p.Exec {
			t.Fatal(p, err)
		}
		grants := broker.SEToolsGrants()
		grants[0].Effect = "changed"
		if broker.SEToolsGrants()[0].Effect == "changed" {
			t.Fatal("grant list shared")
		}
	})
	t.Run("loader", func(t *testing.T) {
		f := newPresetFixture(t)
		for _, c := range cases {
			var raw map[string]json.RawMessage
			if err := json.Unmarshal(f.data, &raw); err != nil {
				t.Fatal(err)
			}
			raw["grants"] = json.RawMessage("[" + c.grants + "]")
			data, err := json.Marshal(raw)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(f.file, data, 0600); err != nil {
				t.Fatal(err)
			}
			resolved, err := loadLaunchPreset(presetTestContext(t), "p", f.dir, f.r.profiles, f.r.f.ws)
			if err != nil {
				t.Fatalf("%s: %v", c.name, err)
			}
			p, err := execcheck.ParsePreset(data)
			if err != nil || p.Name != "p" || p.Repo != f.r.f.repo || p.Base != "dev" || p.Profile != "proj" || p.Exec != c.exec || p.Long != c.long || p.Exec != hasGrant(resolved.Grants, broker.EffectWorkspaceExec) || p.Long != hasGrant(resolved.Grants, broker.EffectWorkspaceExecLong) {
				t.Errorf("%s: reader %+v %v, loader grants %+v", c.name, p, err, resolved.Grants)
			}
		}
	})
}
