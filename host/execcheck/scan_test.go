package execcheck

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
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

func TestScanLiveShapes(t *testing.T) {
	var fixtures []struct {
		Case, Project, Root string
		Commands            map[string]json.RawMessage
		ReadRoots           []string `json:"read_roots"`
		Checkout, Presets   []string
	}
	data, err := os.ReadFile("testdata/live-shapes.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &fixtures); err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	for _, f := range fixtures {
		counts[f.Case]++
		if len(f.Commands) == 0 || len(f.Presets) == 0 {
			t.Fatal(f)
		}
	}
	if !reflect.DeepEqual(counts, map[string]int{"long-grant": 1, "tracked-script": 2, "before-after": 4, "ple": 1}) {
		t.Fatal(counts)
	}
	for _, name := range []string{"long-grant", "tracked-script", "before-after", "ple"} {
		t.Run(name, func(t *testing.T) {
			in := scanInputs(t)
			profiles := map[string]*broker.ExecProfile{}
			bin := filepath.Join(in.Home, "bin")
			for _, tool := range []string{"go", "gofmt", "node"} {
				putFile(t, filepath.Join(bin, tool), "#!/bin/sh\nexit 0\n", 0700)
			}
			repo := gitRepo(t)
			t.Setenv("HOME", in.Home)
			if err := os.Remove(filepath.Join(repo, ".venv/bin/python")); err != nil {
				t.Fatal(err)
			}
			for _, f := range fixtures {
				if f.Case != name {
					continue
				}
				for _, path := range f.Checkout {
					putFile(t, filepath.Join(repo, path), "fixture", 0600)
				}
				abs := filepath.Join(in.Home, f.Project)
				raw, err := json.Marshal(map[string]any{"profile": broker.ExecProfileVersion, "project": f.Project, "root": f.Root, "commands": f.Commands, "read_roots": f.ReadRoots, "path": []string{bin, "/bin", "/usr/bin"}, "timeout_ms": 9000})
				if err != nil {
					t.Fatal(err)
				}
				for _, root := range f.ReadRoots {
					if err := os.MkdirAll(strings.ReplaceAll(root, "/abs", abs), 0700); err != nil {
						t.Fatal(err)
					}
				}
				p, err := broker.ParseExecProfile([]byte(strings.ReplaceAll(string(raw), "/abs", abs)))
				if err != nil {
					t.Fatal(err)
				}
				profiles[f.Project] = p
				for _, preset := range f.Presets {
					grants := execGrant
					if preset == "world-long" {
						grants = strings.TrimSuffix(grants, "]") + `,{"effect":"Workspace.ExecLong","scope":"worktree","budget":50}]`
					}
					b, err := json.Marshal(map[string]any{"name": preset, "repo": repo, "base": "main", "profile": f.Project, "grants": json.RawMessage(grants)})
					if err != nil {
						t.Fatal(err)
					}
					putFile(t, filepath.Join(in.PresetsDir, preset+".json"), string(b), 0600)
				}
			}
			missing := func(project, path, command string, presets ...string) Finding {
				return Finding{Code: "toolchain-not-in-worktree", Project: project, Path: path, Commands: []string{command}, Presets: presets, Detail: "missing from the local base tree", Fix: "Install dependencies in each worktree or review profile init."}
			}
			switch name {
			case "long-grant":
				requireReport(t, Scan(t.Context(), profiles, in), Finding{Code: "long-grant-missing", Project: "ailang-world", Commands: []string{"go-test", "go-vet"}, Presets: []string{"world", "world-agy", "world-agy-interactive", "world-ui-polish-codex", "worldd"}, Detail: "long commands need Workspace.ExecLong", Fix: "Review Workspace.ExecLong in the named presets."})
			case "tracked-script":
				git, err := exec.LookPath("git")
				if err != nil {
					t.Fatal(err)
				}
				log := filepath.Join(in.Home, "git-argv")
				putFile(t, filepath.Join(bin, "git"), "#!/bin/sh\nprintf '%s\\n' \"$@\" >> '"+log+"'\nexec '"+git+"' \"$@\"\n", 0700)
				t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
				want := strings.Join([]string{"--no-lazy-fetch", "--literal-pathspecs", "-C", repo, "ls-tree", "-t", "-z", "--name-only", "refs/heads/main", "--", ".venv/bin/python", ".venv/bin/ruff", "scripts/run", ""}, "\n")
				for i := 0; i < 2; i++ {
					requireReport(t, Scan(t.Context(), profiles, in), missing("platform-source", ".venv/bin/python", "pytest-file", "platform", "platform-second"), missing("platform-source", ".venv/bin/ruff", "ruff-file", "platform", "platform-second"))
					got, err := os.ReadFile(log)
					if err != nil || string(got) != want {
						t.Fatalf("git argv %q, want %q (%v)", got, want, err)
					}
					if err := os.Remove(log); err != nil {
						t.Fatal(err)
					}
				}
			case "before-after":
				requireReport(t, Scan(t.Context(), profiles, in), missing("cphu-old", "backend/.venv/bin/python", "pytest", "cphu-old"), missing("cphu-old", "frontend/node_modules/vitest/vitest.mjs", "vitest", "cphu-old"), missing("twilight-old", "node_modules/vitest/vitest.mjs", "vitest", "twilight-old"))
			case "ple":
				requireReport(t, Scan(t.Context(), profiles, in))
			}
		})
	}
}

func TestScanPresetFiles(t *testing.T) {
	for _, kind := range []string{"symlink", "at-cap", "over-cap"} {
		t.Run(kind, func(t *testing.T) {
			in := scanInputs(t)
			p := &broker.ExecProfile{Project: "proj", Root: ".", Commands: map[string]broker.ExecProfileCommand{"test": {ExecCommand: broker.ExecCommand{Argv: []string{"go", "test"}, LongTimeoutMS: 600000}}}}
			writePreset(t, in, in.Home, "main", execGrant)
			path := filepath.Join(in.PresetsDir, "p.json")
			if kind == "symlink" {
				target := filepath.Join(in.Home, "preset")
				if err := os.Rename(path, target); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(target, path); err != nil {
					t.Fatal(err)
				}
			} else {
				raw, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				size := 1 << 20
				if kind == "over-cap" {
					size++
				}
				putFile(t, path, string(raw)+strings.Repeat(" ", size-len(raw)), 0600)
			}
			got := Scan(t.Context(), map[string]*broker.ExecProfile{"proj": p}, in)
			switch kind {
			case "at-cap":
				if len(got.Findings) != 1 || got.Findings[0].Code != "long-grant-missing" || len(got.Unchecked) != 0 {
					t.Fatalf("at cap: %+v", got)
				}
			default:
				reason := "no preset"
				if kind == "over-cap" {
					reason = "presets unavailable"
				}
				if len(got.Findings) != 0 || got.Unchecked["proj"] != reason {
					t.Fatalf("%s: %+v", kind, got)
				}
			}
		})
	}
}

func TestScanPresetIdentity(t *testing.T) {
	for _, kind := range []string{"tilde", "name", "unparseable"} {
		t.Run(kind, func(t *testing.T) {
			in := scanInputs(t)
			p := &broker.ExecProfile{Project: "proj", Root: ".", Commands: map[string]broker.ExecProfileCommand{"test": {ExecCommand: broker.ExecCommand{Argv: []string{"go", "test"}, LongTimeoutMS: 600000}}}}
			profiles := map[string]*broker.ExecProfile{"proj": p}
			if kind == "tilde" {
				repo := gitRepo(t)
				t.Setenv("HOME", in.Home)
				makeLink(t, repo, filepath.Join(in.Home, "repo"))
				writePreset(t, in, "~/repo", "main", execGrant)
				p.Commands["test"] = broker.ExecProfileCommand{ExecCommand: broker.ExecCommand{Argv: []string{"sh", "-c", "exec .venv/bin/python"}}}
				requireReport(t, Scan(t.Context(), profiles, in), Finding{Code: "toolchain-not-in-worktree", Project: "proj", Path: ".venv/bin/python", Commands: []string{"test"}, Presets: []string{"p"}, Detail: "missing from the local base tree", Fix: "Install dependencies in each worktree or review profile init."})
				return
			}
			writePreset(t, in, in.Home, "main", execGrant)
			if kind == "name" {
				if err := os.Rename(filepath.Join(in.PresetsDir, "p.json"), filepath.Join(in.PresetsDir, "wrong.json")); err != nil {
					t.Fatal(err)
				}
				got := Scan(t.Context(), profiles, in)
				if len(got.Findings) != 0 || got.Unchecked["proj"] != "invalid preset" {
					t.Fatalf("mismatched name: %+v", got)
				}
				return
			}
			putFile(t, filepath.Join(in.PresetsDir, "z.json"), "{", 0600)
			got := Scan(t.Context(), profiles, in)
			want := []Finding{{Code: "long-grant-missing", Project: "proj", Commands: []string{"test"}, Presets: []string{"p"}, Detail: "long commands need Workspace.ExecLong", Fix: "Review Workspace.ExecLong in the named presets."}}
			if !reflect.DeepEqual(got.Findings, want) || got.Unchecked["proj"] != "presets unavailable" {
				t.Fatalf("unparseable preset: %+v", got)
			}
		})
	}
}
