package execcheck

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/broker"
)

func profileBytes(t *testing.T, commands map[string][]string, paths, roots, deny []string) []byte {
	t.Helper()
	cmds := map[string]broker.ExecCommand{}
	for name, argv := range commands {
		cmds[name] = broker.ExecCommand{Argv: argv}
	}
	m := map[string]any{"profile": broker.ExecProfileVersion, "project": "proj", "root": ".", "path": paths, "read_roots": roots, "timeout_ms": 9000, "commands": cmds}
	if deny != nil {
		m["deny_read"] = deny
	}
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func scanProfile(t *testing.T, in Inputs, commands map[string][]string, paths, roots, deny []string) Report {
	t.Helper()
	p, err := broker.ParseExecProfile(profileBytes(t, commands, paths, roots, deny))
	if err != nil {
		t.Fatal(err)
	}
	return Scan(t.Context(), map[string]*broker.ExecProfile{"proj": p}, in)
}

func makeLink(t *testing.T, target, link string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(link), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
}

func outsideFinding(path, command string) Finding {
	return Finding{Code: "toolchain-outside-read-roots", Project: "proj", Commands: []string{command}, Presets: []string{"p"}, Path: path, Detail: "HOME path outside read_roots", Fix: "Review the tool and its symlink targets in read_roots."}
}

func requireReport(t *testing.T, got Report, want ...Finding) {
	t.Helper()
	if !reflect.DeepEqual(got.Findings, want) || len(got.Unchecked) != 0 {
		t.Fatalf("got %+v, want findings %+v and complete", got, want)
	}
}

func TestScanReadRoots(t *testing.T) {
	t.Run("alias-hop", func(t *testing.T) {
		in := scanInputs(t)
		writePreset(t, in, t.TempDir(), "main", execGrant)
		left, middle, right := filepath.Join(in.Home, "left"), filepath.Join(in.Home, "middle"), filepath.Join(in.Home, "right")
		start, hop, end := filepath.Join(left, "tool"), filepath.Join(middle, "tool"), filepath.Join(right, "tool")
		putFile(t, end, "#!/bin/sh\nexit 0\n", 0700)
		makeLink(t, end, hop)
		makeLink(t, hop, start)
		commands := map[string][]string{"test": {start}}
		paths := []string{"/bin", "/usr/bin"}
		requireReport(t, scanProfile(t, in, commands, paths, []string{left, right}, nil), outsideFinding(hop, "test"))
		requireReport(t, scanProfile(t, in, commands, paths, []string{left, right, middle}, nil))
		alias := filepath.Join(in.Home, "dir-alias")
		makeLink(t, right, alias)
		requireReport(t, scanProfile(t, in, map[string][]string{"test": {end}}, paths, []string{alias}, nil))
	})
}

func TestCheckAbsolute(t *testing.T) {
	t.Run("world-dirs", func(t *testing.T) {
		in := scanInputs(t)
		writePreset(t, in, t.TempDir(), "main", execGrant)
		for _, dir := range []string{in.StateDir, in.WorkspaceRoot} {
			target := filepath.Join(dir, "tool")
			putFile(t, target, "#!/bin/sh\nexit 0\n", 0700)
			link := filepath.Join(in.Home, filepath.Base(dir)+"-link")
			makeLink(t, target, link)
			for _, path := range []string{target, link} {
				got := scanProfile(t, in, map[string][]string{"test": {path}}, []string{"/bin"}, nil, nil)
				if len(got.Findings) != 0 || len(got.Unchecked) != 1 || got.Unchecked["proj"] != "absolute path not judged" {
					t.Errorf("world path %s: %+v", path, got)
				}
			}
		}
	})
	t.Run("deny-read", func(t *testing.T) {
		in := scanInputs(t)
		repo := filepath.Join(in.Home, "repo")
		writePreset(t, in, repo, "main", execGrant)
		outside := filepath.Join(t.TempDir(), "external")
		putFile(t, outside, "tool", 0600)
		root := filepath.Join(in.Home, "covered")
		link := filepath.Join(root, "external-link")
		makeLink(t, outside, link)
		denied := filepath.Join(repo, "tools/run")
		sibling := root + "-sibling/tool"
		commands := map[string][]string{
			"test": {"sh", "-c", "exec '" + denied + "' '" + sibling + "' '" + filepath.Join(root, "missing") + "' '" + outside + "' '" + link + "'"},
		}
		paths, roots := []string{"/bin"}, []string{root}
		first := scanProfile(t, in, commands, paths, roots, nil)
		requireReport(t, first, outsideFinding(sibling, "test"), outsideFinding(denied, "test"))
		second := scanProfile(t, in, commands, paths, roots, []string{"tools/**"})
		if !reflect.DeepEqual(first, second) {
			t.Fatalf("deny_read changed findings: %+v versus %+v", first, second)
		}
	})
}

func TestCheckArgv0(t *testing.T) {
	t.Run("absolute", func(t *testing.T) {
		in := scanInputs(t)
		writePreset(t, in, t.TempDir(), "main", execGrant)
		uncovered := filepath.Join(in.Home, "uncovered")
		absolute, target := filepath.Join(uncovered, "absolute"), filepath.Join(uncovered, "target")
		root := filepath.Join(in.Home, "covered")
		link := filepath.Join(root, "hop")
		bin := filepath.Join(in.Home, "bin")
		for _, path := range []string{absolute, target, filepath.Join(bin, "bare")} {
			putFile(t, path, "#!/bin/sh\nexit 0\n", 0700)
		}
		makeLink(t, target, link)
		commands := map[string][]string{"absolute": {absolute}, "hop": {link}, "bare": {"bare"}}
		got := scanProfile(t, in, commands, []string{bin, "/bin"}, []string{root}, nil)
		requireReport(t, got, outsideFinding(absolute, "absolute"), outsideFinding(target, "hop"))
	})
	t.Run("relative-refused", func(t *testing.T) {
		scanInputs(t)
		p, err := broker.ParseExecProfile(profileBytes(t, map[string][]string{"test": {".venv/bin/python"}}, []string{"/bin"}, nil, nil))
		if p != nil || err == nil || !strings.Contains(err.Error(), `argv[0] ".venv/bin/python" is neither a bare name nor an absolute path`) {
			t.Fatalf("profile %+v, error %v", p, err)
		}
	})
}
