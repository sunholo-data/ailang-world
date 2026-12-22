package execcheck

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/sunholo-data/ailang-world/host/broker"
)

func scanInputs(t *testing.T) Inputs {
	t.Helper()
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	return Inputs{Home: home, PresetsDir: t.TempDir(), StateDir: filepath.Join(home, "state"), WorkspaceRoot: filepath.Join(home, "workspace")}
}

func writePreset(t *testing.T, in Inputs, repo, base, grants string) {
	t.Helper()
	data, err := json.Marshal(map[string]any{"name": "p", "repo": repo, "base": base, "profile": "proj", "grants": json.RawMessage(grants)})
	if err != nil {
		t.Fatal(err)
	}
	putFile(t, filepath.Join(in.PresetsDir, "p.json"), string(data), 0600)
}

const execGrant = `[{"effect":"Workspace.Exec","scope":"worktree","budget":50}]`

func TestScanUnknownBase(t *testing.T) {
	p := &broker.ExecProfile{Project: "proj", Root: ".", Commands: map[string]broker.ExecProfileCommand{"test": {ExecCommand: broker.ExecCommand{Argv: []string{"sh", "-c", "exec .venv/bin/python"}}}}}
	profiles := map[string]*broker.ExecProfile{"proj": p}
	for _, tc := range []struct{ name, reason string }{{"unknown-ref", "base or checkout not judged"}, {"no-preset", "no preset"}, {"invalid-grant", "invalid preset"}, {"cancelled", "budget spent"}} {
		t.Run(tc.name, func(t *testing.T) {
			in := scanInputs(t)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			switch tc.name {
			case "unknown-ref":
				writePreset(t, in, gitRepo(t), "absent", execGrant)
			case "invalid-grant":
				writePreset(t, in, t.TempDir(), "main", `[{"effect":"Workspace.Exec","scope":"worktree"}]`)
			case "cancelled":
				writePreset(t, in, t.TempDir(), "main", execGrant)
				cancel()
			}
			got := Scan(ctx, profiles, in)
			if len(got.Findings) != 0 || len(got.Unchecked) != 1 || got.Unchecked["proj"] != tc.reason {
				t.Errorf("got %+v, want unchecked %q", got, tc.reason)
			}
		})
	}
}
