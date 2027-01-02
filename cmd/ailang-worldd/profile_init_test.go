package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/execcheck"
	"github.com/sunholo-data/ailang-world/host/worktree"
)

// Row 189 M4: `profile init` (w-world-onboarding.md §3.2, AC5).

func writeExe(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body), 0o755); err != nil {
		t.Fatal(err)
	}
}

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// goFixture is a Go repo whose PATH holds only a fake toolchain: its go
// answers `go env GOROOT GOMODCACHE GOVERSION` with a GOROOT whose bin/ holds
// that go and, with gofmt, a gofmt. GOROOT lies inside the module cache, as a
// toolchain go.mod switched to does. It returns the repo and the module cache.
func goFixture(t *testing.T, gofmt bool) (string, string) {
	t.Helper()
	base := t.TempDir()
	t.Setenv("HOME", base)
	repo, mod := filepath.Join(base, "repo"), filepath.Join(base, "gomod")
	goroot := filepath.Join(mod, "golang.org", "toolchain@v0.0.1-go1.26.6.fixture")
	writeFile(t, filepath.Join(repo, "go.mod"), "module example.com/fixture\n\ngo 1.26\n")
	writeFile(t, filepath.Join(repo, "Makefile"), "VAR := x\n.PHONY: test\nbuild:\n\tgo build ./...\ntest: build\n\tgo test ./...\n")
	if err := os.MkdirAll(mod, 0o755); err != nil {
		t.Fatal(err)
	}
	writeExe(t, filepath.Join(goroot, "bin", "go"), "if [ \"$1\" = env ]; then printf '%s\\n%s\\n%s\\n' '"+goroot+"' '"+mod+
		"' go1.26.6; exit 0; fi\necho go version go1.26.6\n")
	if gofmt {
		writeExe(t, filepath.Join(goroot, "bin", "gofmt"), "exit 0\n")
	}
	t.Setenv("PATH", filepath.Join(goroot, "bin"))
	return repo, mod
}

// pyFixture is platform-source's layout: no marker at the root, the uv project
// in backend/, and backend/.venv/bin/python linking to uv's version-alias
// directory, which links to the real install (row 140 M4 finding F1). PATH
// holds nothing, so no uv, go or node is found.
type pyFix struct {
	repo, venvPython, realPython string
	roots                        []string
}

func pyFixture(t *testing.T) pyFix {
	t.Helper()
	base := t.TempDir()
	t.Setenv("HOME", base)
	uv := filepath.Join(base, "uv-python")
	realDir := filepath.Join(uv, "cpython-3.12.13-test")
	writeExe(t, filepath.Join(realDir, "bin", "python3.12"), "echo Python 3.12.13\n")
	alias := filepath.Join(uv, "cpython-3.12-test")
	if err := os.Symlink("cpython-3.12.13-test", alias); err != nil {
		t.Fatal(err)
	}
	repo := filepath.Join(base, "repo")
	writeFile(t, filepath.Join(repo, "README.md"), "fixture\n")
	writeFile(t, filepath.Join(repo, "backend", "pyproject.toml"), "[project]\nname = \"fixture\"\n")
	writeFile(t, filepath.Join(repo, "backend", "uv.lock"), "version = 1\n")
	venvPython := filepath.Join(repo, "backend", ".venv", "bin", "python")
	if err := os.MkdirAll(filepath.Dir(venvPython), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(alias, "bin", "python3.12"), venvPython); err != nil {
		t.Fatal(err)
	}
	writeExe(t, filepath.Join(filepath.Dir(venvPython), "ruff"), "exit 0\n")
	realPython, err := filepath.EvalSymlinks(venvPython)
	if err != nil {
		t.Fatal(err)
	}
	empty := filepath.Join(base, "empty-path")
	if err := os.MkdirAll(empty, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", empty)
	roots := []string{alias, filepath.Dir(filepath.Dir(realPython)), filepath.Join(repo, "backend", ".venv")}
	sort.Strings(roots)
	return pyFix{repo: repo, venvPython: venvPython, realPython: realPython, roots: roots}
}

func runProfileInitCLI(args ...string) (int, string, string) {
	var out, errw bytes.Buffer
	code := run(append([]string{"profile", "init"}, args...), &out, &errw)
	return code, out.String(), errw.String()
}

func readParsed(t *testing.T, path string) ([]byte, *broker.ExecProfile) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("the proposal was not written: %v", err)
	}
	p, err := broker.ParseExecProfile(data)
	if err != nil {
		t.Fatalf("the written proposal does not parse: %v\n%s", err, data)
	}
	return data, p
}

func commandNames(p *broker.ExecProfile) []string {
	var names []string
	for n := range p.Commands {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

func dirNames(t *testing.T, dir string) []string {
	t.Helper()
	ents, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range ents {
		names = append(names, e.Name())
	}
	return names
}

func TestProfileInitGoRepo(t *testing.T) {
	repo, mod := goFixture(t, true)
	dir := filepath.Join(t.TempDir(), "profiles") // does not exist yet
	code, out, errs := runProfileInitCLI("--repo", repo, "--project", "go-fixture", "--profiles-dir", dir)
	if code != exitOK {
		t.Fatalf("exit %d, stderr %q", code, errs)
	}
	file := filepath.Join(dir, "go-fixture.proposed.json")
	data, p := readParsed(t, file)
	if got, want := commandNames(p), []string{"go-test", "go-vet", "gofmt-l"}; !reflect.DeepEqual(got, want) {
		t.Errorf("commands %v, want %v", got, want)
	}
	if p.Root != "." || p.Env["GOTOOLCHAIN"] != "go1.26.6" || p.Env["GOMODCACHE"] != mod || !reflect.DeepEqual(p.ReadRoots, []string{mod}) {
		t.Errorf("root %q, env %v, read_roots %v: want the values go env printed", p.Root, p.Env, p.ReadRoots)
	}
	if _, ok := p.Caches["GOCACHE"]; !ok || p.Probe.Argv[0] != "go" {
		t.Errorf("caches %v, probe %v: want GOCACHE and go version", p.Caches, p.Probe.Argv)
	}
	for _, name := range []string{"go-test", "go-vet", "gofmt-l"} {
		if !strings.Contains(out, "  "+name+" ") || !strings.Contains(out, "go.mod; the shape of ailang-world.json's "+name) {
			t.Errorf("stdout has no line explaining %s:\n%s", name, out)
		}
	}
	for _, want := range []string{"mv " + file + " " + filepath.Join(dir, "go-fixture.json"), "It is NOT active",
		"Makefile targets (listed only; no command is proposed from them): build, test", "serve validates and probes it at startup",
		"go: go env in the root gave GOROOT "} {
		if !strings.Contains(out, want) {
			t.Errorf("stdout lacks %q:\n%s", want, out)
		}
	}
	if got := dirNames(t, dir); !reflect.DeepEqual(got, []string{"go-fixture.proposed.json"}) {
		t.Errorf("profiles dir holds %v; init must write only the proposal, never the active profile", got)
	}
	// Control: the parse that passed is not vacuous. Without read_roots the
	// same bytes fail on GOMODCACHE.
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	delete(m, "read_roots")
	mutant, _ := json.Marshal(m)
	if _, err := broker.ParseExecProfile(mutant); err == nil || !strings.Contains(err.Error(), "GOMODCACHE") {
		t.Errorf("control: the proposal without read_roots parsed (err %v)", err)
	}
}

func TestProfileInitPythonUvRepo(t *testing.T) {
	fx := pyFixture(t)
	dir := t.TempDir()
	code, out, errs := runProfileInitCLI("--repo", fx.repo, "--project", "py-fixture", "--profiles-dir", dir)
	if code != exitOK {
		t.Fatalf("exit %d, stderr %q", code, errs)
	}
	_, p := readParsed(t, filepath.Join(dir, "py-fixture.proposed.json"))
	if got, want := commandNames(p), []string{"pytest-file", "ruff-file"}; !reflect.DeepEqual(got, want) {
		t.Errorf("commands %v, want %v", got, want)
	}
	if p.Root != "backend" {
		t.Errorf("root %q, want backend (the only directory with a marker)", p.Root)
	}
	if !reflect.DeepEqual(p.ReadRoots, fx.roots) {
		t.Errorf("read_roots %v, want the alias and the real install %v", p.ReadRoots, fx.roots)
	}
	if !reflect.DeepEqual(p.Probe.Argv, []string{fx.realPython, "--version"}) {
		t.Errorf("probe %v, want the interpreter's realpath --version", p.Probe.Argv)
	}
	for _, name := range []string{"pytest-file", "ruff-file"} {
		if !strings.Contains(out, "backend/pyproject.toml + backend/uv.lock; the shape of platform-source.json's "+name) {
			t.Errorf("stdout has no line explaining %s:\n%s", name, out)
		}
	}
	if err := os.Remove(filepath.Join(filepath.Dir(fx.venvPython), "ruff")); err != nil {
		t.Fatal(err)
	}
	missingDir := t.TempDir()
	code, out, errs = runProfileInitCLI("--repo", fx.repo, "--project", "py-fixture", "--profiles-dir", missingDir)
	if code != exitOK {
		t.Fatalf("missing ruff: %d %s", code, errs)
	}
	_, missing := readParsed(t, filepath.Join(missingDir, "py-fixture.proposed.json"))
	if !reflect.DeepEqual(commandNames(missing), []string{"pytest-file"}) || !strings.Contains(out, "skipped ruff-file: .venv/bin/ruff is missing or not executable.") {
		t.Errorf("missing ruff: %v %s", commandNames(missing), out)
	}
	// Control: the interpreter is resolved, never guessed. With no venv and
	// no uv on PATH, init refuses and writes nothing.
	if err := os.RemoveAll(filepath.Join(fx.repo, "backend", ".venv")); err != nil {
		t.Fatal(err)
	}
	dir2 := t.TempDir()
	code, _, errs = runProfileInitCLI("--repo", fx.repo, "--project", "py-fixture", "--profiles-dir", dir2)
	if code != exitUsage || !strings.Contains(errs, "no uv on PATH (run uv sync in") {
		t.Errorf("control: no interpreter: exit %d, stderr %q", code, errs)
	}
	if got := dirNames(t, dir2); len(got) != 0 {
		t.Errorf("control: wrote %v", got)
	}
}

func TestProfileInitPackageJSON(t *testing.T) {
	for _, tc := range []struct {
		name, devDeps string
		want          []string
	}{
		{"vitest", `{"vitest": "^3.0.0"}`, []string{"vitest", "vitest-file"}},
		{"vitest-ts-eslint", `{"vitest": "^3.0.0", "typescript": "~5.8.0", "eslint": "^9.0.0"}`, []string{"lint", "typecheck", "vitest", "vitest-file"}},
		{"jest", `{"jest": "^29.0.0"}`, []string{"jest-file"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base := t.TempDir()
			t.Setenv("HOME", base)
			writeExe(t, filepath.Join(base, "bin", "node"), "echo v22.0.0\n")
			t.Setenv("PATH", filepath.Join(base, "bin"))
			repo := filepath.Join(base, "repo")
			writeFile(t, filepath.Join(repo, "package.json"), `{"name": "x", "devDependencies": `+tc.devDeps+`}`)
			dir := t.TempDir()
			code, out, errs := runProfileInitCLI("--repo", repo, "--project", "node-fixture", "--profiles-dir", dir)
			if code != exitOK {
				t.Fatalf("exit %d, stderr %q", code, errs)
			}
			_, p := readParsed(t, filepath.Join(dir, "node-fixture.proposed.json"))
			if got := commandNames(p); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("commands %v, want %v", got, tc.want)
			}
			for _, w := range tc.want {
				if !reflect.DeepEqual(p.Commands[w].Argv, initShapes[w].cmd.Argv) || !strings.Contains(out, "node: run npm ci in each worktree before the episode.") {
					t.Errorf("absent node_modules (%s): %v, %s", w, p.Commands[w].Argv, out)
				}
				if !strings.Contains(out, w+" ") || !strings.Contains(out, "package.json; the shape of") {
					t.Errorf("stdout does not explain %s:\n%s", w, out)
				}
			}
		})
	}
}

type measuredCommands struct {
	Source   string                 `json:"source"`
	Commands map[string]initCommand `json:"commands"`
}

func loadMeasured(t *testing.T, name string) measuredCommands {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "profile-init", name))
	if err != nil {
		t.Fatal(err)
	}
	var m measuredCommands
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// shapeDiff is "" when a and b are the same command shape.
func shapeDiff(a, b initCommand) string {
	ja, _ := json.Marshal(a)
	jb, _ := json.Marshal(b)
	if bytes.Equal(ja, jb) {
		return ""
	}
	return string(ja) + " != " + string(jb)
}

// The proposed commands have the measured profiles' shapes: initShapes and
// what init actually wrote for the Go and Python fixtures both equal the
// checked-in copies of the measured command entries.
func TestProfileInitShapesMatchTheMeasuredProfiles(t *testing.T) {
	goRepo, _ := goFixture(t, true)
	goDir := t.TempDir()
	if code, _, errs := runProfileInitCLI("--repo", goRepo, "--project", "go-shapes", "--profiles-dir", goDir); code != exitOK {
		t.Fatalf("go: exit %d, stderr %q", code, errs)
	}
	fx := pyFixture(t)
	pyDir := t.TempDir()
	if code, _, errs := runProfileInitCLI("--repo", fx.repo, "--project", "py-shapes", "--profiles-dir", pyDir); code != exitOK {
		t.Fatalf("python: exit %d, stderr %q", code, errs)
	}
	for _, tc := range []struct {
		file, written string
		want          int
	}{
		{"ailang-world.commands.json", filepath.Join(goDir, "go-shapes.proposed.json"), 3},
		{"platform-source.commands.json", filepath.Join(pyDir, "py-shapes.proposed.json"), 2},
	} {
		measured := loadMeasured(t, tc.file)
		if len(measured.Commands) != tc.want {
			t.Fatalf("%s holds %d commands, want %d", tc.file, len(measured.Commands), tc.want)
		}
		raw, err := os.ReadFile(tc.written)
		if err != nil {
			t.Fatal(err)
		}
		var written struct {
			Commands map[string]initCommand `json:"commands"`
		}
		if err := json.Unmarshal(raw, &written); err != nil {
			t.Fatal(err)
		}
		for name, want := range measured.Commands {
			if d := shapeDiff(initShapes[name].cmd, want); d != "" {
				t.Errorf("%s: initShapes[%s]: %s", tc.file, name, d)
			}
			got := written.Commands[name]
			if tc.file == "platform-source.commands.json" {
				prefix := filepath.Join(fx.repo, "backend") + "/"
				if !strings.Contains(got.Argv[2], prefix) {
					t.Errorf("missing absolute prefix: %v", got.Argv)
				}
				got.Argv[2] = strings.Replace(got.Argv[2], prefix, "", 1)
			}
			if d := shapeDiff(got, want); d != "" {
				t.Errorf("%s: the written %s: %s", tc.file, name, d)
			}
		}
	}
	// Control: shapeDiff sees a one-field difference in each kind of field.
	base := initShapes["pytest-file"].cmd
	for _, mutate := range []func(c *initCommand){
		func(c *initCommand) { c.MaxArgs++ },
		func(c *initCommand) { c.Argv = append([]string{}, c.Argv[:3]...) },
		func(c *initCommand) { c.Flags = map[string]initFlag{"-k": {Class: "regex"}, "-x": {Class: "bool"}} },
		func(c *initCommand) { c.Positional = "relpath" },
	} {
		m := base
		mutate(&m)
		if shapeDiff(m, base) == "" {
			t.Errorf("control: shapeDiff missed a mutation: %+v", m)
		}
	}
}

func TestProfileInitRefusals(t *testing.T) {
	goRepo, _ := goFixture(t, true)
	bare := filepath.Join(t.TempDir(), "bare")
	writeFile(t, filepath.Join(bare, "README.md"), "nothing to build\n")
	writeFile(t, filepath.Join(bare, "Makefile"), "all:\n\techo hi\n")
	writeFile(t, filepath.Join(bare, "web", "package.json"), `{"devDependencies": {"eslint": "^9"}}`)
	for _, tc := range []struct {
		name    string
		repo    string
		project string
		prepare func(t *testing.T, dir string) []string // extra args
		want    string
		code    int
	}{
		{name: "control", repo: goRepo, project: "fine", code: exitOK},
		{name: "project-grammar", repo: goRepo, project: "Bad_Name", want: "is outside the profile grammar", code: exitUsage},
		{name: "project-too-long", repo: goRepo, project: strings.Repeat("a", 65), want: "is outside the profile grammar", code: exitUsage},
		{name: "no-toolchain", repo: bare, project: "bare", code: exitUsage,
			want: "no detectable toolchain in " + bare},
		{name: "output-exists", repo: goRepo, project: "fine", code: exitUsage, want: "exists: profile init writes a proposal once",
			prepare: func(t *testing.T, dir string) []string {
				writeFile(t, filepath.Join(dir, "fine.proposed.json"), "keep\n")
				return nil
			}},
		{name: "out-is-active", repo: goRepo, project: "fine", code: exitUsage, want: "is the active profile",
			prepare: func(t *testing.T, dir string) []string { return []string{"--out", filepath.Join(dir, "fine.json")} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			args := []string{"--repo", tc.repo, "--project", tc.project, "--profiles-dir", dir}
			if tc.prepare != nil {
				args = append(args, tc.prepare(t, dir)...)
			}
			before := dirNames(t, dir)
			code, _, errs := runProfileInitCLI(args...)
			if code != tc.code || !strings.Contains(errs, tc.want) {
				t.Fatalf("exit %d (want %d), stderr %q (want %q)", code, tc.code, errs, tc.want)
			}
			after := dirNames(t, dir)
			if tc.code == exitOK {
				if !reflect.DeepEqual(after, []string{"fine.proposed.json"}) {
					t.Errorf("control wrote %v", after)
				}
				return
			}
			if !reflect.DeepEqual(after, before) {
				t.Errorf("a refusal changed the profiles dir: %v -> %v", before, after)
			}
			if tc.name == "output-exists" {
				if b, _ := os.ReadFile(filepath.Join(dir, "fine.proposed.json")); string(b) != "keep\n" {
					t.Errorf("the existing file was overwritten: %q", b)
				}
			}
			if tc.name == "no-toolchain" && !strings.Contains(errs, "web/package.json: its devDependencies name neither vitest nor jest") {
				t.Errorf("no-toolchain does not say why web/package.json was skipped: %q", errs)
			}
		})
	}
}

// O_EXCL: a second run refuses and leaves the first proposal byte for byte,
// and the write itself refuses a file that appeared after the early check.
func TestProfileInitWritesOnceExclusively(t *testing.T) {
	repo, _ := goFixture(t, true)
	dir := t.TempDir()
	out := filepath.Join(dir, "elsewhere", "x.proposed.json")
	if code, _, errs := runProfileInitCLI("--repo", repo, "--project", "once", "--profiles-dir", dir, "--out", out); code != exitOK {
		t.Fatalf("first run: exit %d, stderr %q", code, errs)
	}
	first, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	code, _, errs := runProfileInitCLI("--repo", repo, "--project", "once", "--profiles-dir", dir, "--out", out)
	if code != exitUsage || !strings.Contains(errs, "never overwrites") {
		t.Errorf("second run: exit %d, stderr %q", code, errs)
	}
	if again, _ := os.ReadFile(out); !bytes.Equal(again, first) {
		t.Error("the second run changed the proposal")
	}
	late := filepath.Join(dir, "late.proposed.json")
	writeFile(t, late, "appeared late\n")
	if err := writeProposalOnce(late, []byte("{}\n")); err == nil || !strings.Contains(err.Error(), "never overwrites") {
		t.Errorf("writeProposalOnce over an existing file: %v", err)
	}
	if b, _ := os.ReadFile(late); string(b) != "appeared late\n" {
		t.Errorf("writeProposalOnce overwrote: %q", b)
	}
	// Control: a fresh path is written.
	fresh := filepath.Join(dir, "fresh.proposed.json")
	if err := writeProposalOnce(fresh, []byte("{}\n")); err != nil {
		t.Errorf("control: %v", err)
	}
}

// A command whose argv[0] is not in its toolchain's directories is refused
// and nothing is written, not even the directory. The parser alone would
// accept it wherever /usr/bin holds a gofmt: the GitHub Linux runner does,
// and this test passed on macOS but failed there (CI on #324).
func TestProfileInitWritesNothingWhenACommandIsNotInItsToolchain(t *testing.T) {
	repo, _ := goFixture(t, false) // GOROOT/bin has no gofmt
	dir := filepath.Join(t.TempDir(), "profiles")
	code, _, errs := runProfileInitCLI("--repo", repo, "--project", "nofmt", "--profiles-dir", dir)
	if code != exitUsage || !strings.Contains(errs, "commands.gofmt-l.argv: gofmt is not in the go toolchain's") ||
		!strings.Contains(errs, "so nothing was written") {
		t.Fatalf("exit %d, stderr %q", code, errs)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("the profiles dir exists after a parse refusal (%v): %v", err, dirNames(t, dir))
	}
	// Control: with a gofmt the same run writes.
	goroot := filepath.Dir(strings.Split(os.Getenv("PATH"), string(os.PathListSeparator))[0])
	writeExe(t, filepath.Join(goroot, "bin", "gofmt"), "exit 0\n")
	if code, _, errs := runProfileInitCLI("--repo", repo, "--project", "nofmt", "--profiles-dir", dir); code != exitOK {
		t.Errorf("control: exit %d, stderr %q", code, errs)
	}
}

// S7: QUICKSTART's profile init line uses only flags profile init documents,
// and it lies outside §0's attended-steps box (§0 lists only attended acts).
func TestProfileInitQuickstartLineMatchesTheCLI(t *testing.T) {
	raw, err := os.ReadFile("../../docs/QUICKSTART.md")
	if err != nil {
		t.Fatal(err)
	}
	guide := string(raw)
	_, box, _ := strings.Cut(guide, "## 0. Attended steps")
	box, _, _ = strings.Cut(box, "## 1. ")
	var lines []string
	for _, l := range quickstartCommandLines(guide) {
		if strings.HasPrefix(l, "/tmp/ailang-worldd profile init ") {
			lines = append(lines, l)
		}
	}
	if len(lines) != 1 {
		t.Fatalf("QUICKSTART holds %d profile init lines, want 1: %q", len(lines), lines)
	}
	if strings.Contains(box, "profile init") {
		t.Error("QUICKSTART §0 names profile init; it is not an attended step")
	}
	for _, tok := range strings.Fields(lines[0]) {
		if strings.HasPrefix(tok, "--") && !strings.Contains(profileHelp, "  "+tok+" ") {
			t.Errorf("QUICKSTART's profile init flag %s is not in profile init --help", tok)
		}
	}
}

func TestProfileInitHelp(t *testing.T) {
	for _, argv := range [][]string{{"profile", "init", "--help"}, {"help", "profile", "init"}, {"profile", "--help"}} {
		var out, errw bytes.Buffer
		if code := run(argv, &out, &errw); code != exitOK || !strings.Contains(out.String(), "ailang-worldd profile init --repo") || !strings.Contains(out.String(), "Test, build, and check commands declare long_timeout_ms for Workspace.ExecLong.") || !strings.Contains(out.String(), "Node links installed node_modules.") || !strings.Contains(out.String(), "Python uses a covered non-editable venv. Local ruff-file needs executable ruff.") {
			t.Errorf("%q: exit %d, stdout %q, stderr %q", argv, code, out.String(), errw.String())
		}
	}
}

func TestProfileInitAilangAndLifecycle(t *testing.T) {
	base := t.TempDir()
	binDir := filepath.Join(base, "bin")
	writeExe(t, filepath.Join(binDir, "ailang"), "echo AILANG v0.60.0\n")
	t.Setenv("PATH", binDir)
	t.Setenv("HOME", base)

	repo := filepath.Join(base, "docparse")
	writeFile(t, filepath.Join(repo, "ailang.toml"), "[package]\nname = \"sunholo/docparse\"\n")

	profilesDir := filepath.Join(base, "profiles")
	code, out, errs := runProfileInitCLI("--repo", repo, "--project", "docparse", "--profiles-dir", profilesDir)
	if code != exitOK {
		t.Fatalf("init exit %d, stdout %q, stderr %q", code, out, errs)
	}
	proposed := filepath.Join(profilesDir, "docparse.proposed.json")
	_, parsed := readParsed(t, proposed)
	if parsed.Root != "." {
		t.Fatalf("root = %q, want .", parsed.Root)
	}
	if _, ok := parsed.Commands["ailang-check"]; !ok {
		t.Fatalf("missing ailang-check command: %v", parsed.Commands)
	}
	if _, ok := parsed.Commands["ailang-test"]; !ok {
		t.Fatalf("missing ailang-test command: %v", parsed.Commands)
	}

	// profile list --json reports the proposed profile.
	var listOut, listErr bytes.Buffer
	if code := run([]string{"profile", "list", "--profiles-dir", profilesDir, "--json"}, &listOut, &listErr); code != exitOK {
		t.Fatalf("list exit %d, stderr %q", code, listErr.String())
	}
	var rows []profileListEntry
	if err := json.Unmarshal(listOut.Bytes(), &rows); err != nil {
		t.Fatalf("list json: %v\n%s", err, listOut.String())
	}
	if len(rows) != 1 || rows[0].Project != "docparse" || rows[0].State != "proposed" {
		t.Fatalf("list rows = %+v, want 1 proposed docparse", rows)
	}

	// profile activate --dry-run validates without moving.
	var actOut, actErr bytes.Buffer
	if code := run([]string{"profile", "activate", "docparse", "--profiles-dir", profilesDir, "--dry-run"}, &actOut, &actErr); code != exitOK {
		t.Fatalf("activate --dry-run exit %d, stderr %q", code, actErr.String())
	}
	if _, err := os.Stat(proposed); err != nil {
		t.Fatalf("dry-run removed proposal: %v", err)
	}

	// profile activate moves proposed -> active.
	actOut.Reset()
	actErr.Reset()
	if code := run([]string{"profile", "activate", "docparse", "--profiles-dir", profilesDir}, &actOut, &actErr); code != exitOK {
		t.Fatalf("activate exit %d, stderr %q", code, actErr.String())
	}
	active := filepath.Join(profilesDir, "docparse.json")
	if _, err := os.Stat(active); err != nil {
		t.Fatalf("active profile missing: %v", err)
	}
	if _, err := os.Stat(proposed); !os.IsNotExist(err) {
		t.Fatalf("proposal still present after activate: %v", err)
	}

	// Subdirectory AILANG repo (e.g. daneel/tools/ailang.toml) sets root = "tools".
	subRepo := filepath.Join(base, "daneel")
	writeFile(t, filepath.Join(subRepo, "tools", "ailang.toml"), "[package]\nname = \"sunholo/daneel_tools\"\n")
	if code, _, errs := runProfileInitCLI("--repo", subRepo, "--project", "daneel", "--profiles-dir", profilesDir); code != exitOK {
		t.Fatalf("subrepo init exit %d, stderr %q", code, errs)
	}
	_, subParsed := readParsed(t, filepath.Join(profilesDir, "daneel.proposed.json"))
	if subParsed.Root != "tools" {
		t.Fatalf("subrepo root = %q, want tools", subParsed.Root)
	}
}

func TestProfileInitNodeLink(t *testing.T) {
	home := realpathOrSelf(t.TempDir())
	t.Setenv("HOME", home)
	bin := filepath.Join(home, "install", "bin")
	t.Setenv("PATH", bin)
	writeExe(t, filepath.Join(bin, "node"), "echo v22.0.0\n")
	repo := filepath.Join(home, "O'Brien lab")
	deps := filepath.Join(repo, "node_modules")
	writeFile(t, filepath.Join(repo, "package.json"), `{"devDependencies":{"jest":"^29","vitest":"^3"}}`)
	writeFile(t, filepath.Join(deps, "vitest", "vitest.mjs"), "fixture")
	init := func(t *testing.T, root string) (initProposal, string) {
		t.Helper()
		dir := t.TempDir()
		code, out, errs := runProfileInitCLI("--repo", root, "--project", "node-fixture", "--profiles-dir", dir)
		if code != exitOK {
			t.Fatalf("init exit %d: %s", code, errs)
		}
		raw, _ := readParsed(t, filepath.Join(dir, "node-fixture.proposed.json"))
		var p initProposal
		if err := json.Unmarshal(raw, &p); err != nil {
			t.Fatal(err)
		}
		return p, out
	}
	p, notes := init(t, repo)
	prefix := "[ -e node_modules ] || ln -s '" + home + `/O'\''Brien lab/node_modules' node_modules; exec node `
	for name, tail := range map[string]string{"vitest": "node_modules/vitest/vitest.mjs run --configLoader=runner", "jest": "node_modules/jest/bin/jest.js"} {
		want := []string{"sh", "-c", prefix + tail + ` "$@"`, name}
		if got := p.Commands[name+"-file"].Argv; !reflect.DeepEqual(got, want) {
			t.Errorf("%s argv %q, want %q", name, got, want)
		}
	}
	if !reflect.DeepEqual(p.ReadRoots, []string{deps, filepath.Dir(bin)}) || !reflect.DeepEqual(p.Probe, []string{"node", "--version"}) || !strings.Contains(notes, "node: using main checkout dependencies.") {
		t.Errorf("module roots/probe/notes: %v %v %s", p.ReadRoots, p.Probe, notes)
	}
	if info, err := os.Lstat(deps); err != nil || !info.IsDir() {
		t.Fatalf("init changed dependency directory: %v", err)
	}
	plain := filepath.Join(home, "plain")
	writeFile(t, filepath.Join(plain, "package.json"), `{"devDependencies":{"vitest":"^3","jest":"^29"}}`)
	absent, _ := init(t, plain)
	for _, name := range []string{"vitest-file", "jest-file"} {
		if !reflect.DeepEqual(absent.Commands[name].Argv, initShapes[name].cmd.Argv) || absent.Commands[name].Argv[0] != "node" {
			t.Errorf("mutated direct shape: %v", absent.Commands[name])
		}
	}
	if err := os.Symlink(deps, filepath.Join(plain, "node_modules")); err != nil {
		t.Fatal(err)
	}
	linked, notes := init(t, plain)
	if linked.Commands["vitest-file"].Argv[0] != "node" || !reflect.DeepEqual(linked.ReadRoots, []string{filepath.Dir(bin)}) || !strings.Contains(notes, "node: node_modules is a link. Run npm ci in each worktree before the episode.") {
		t.Errorf("linked dependencies: %v %v %s", linked.Commands, linked.ReadRoots, notes)
	}
	if err := argv0InToolchain(initDetected{kind: initKindNode, commands: []string{"vitest-file"}}, initResolved{}); err == nil {
		t.Error("empty Node toolchain accepted")
	}
	t.Run("ignore", func(t *testing.T) {
		safe := filepath.Join(home, "safe")
		writeFile(t, filepath.Join(safe, "package.json"), `{"devDependencies":{"vitest":"^3"}}`)
		writeFile(t, filepath.Join(safe, "node_modules", "fixture"), "")
		for _, pattern := range []string{"node_modules/", "node_modules", "!node_modules/", ""} {
			writeExe(t, filepath.Join(bin, "git"), "test \"$*\" = '--no-lazy-fetch -c core.fsmonitor=false -C "+safe+" check-ignore -v -- node_modules' || exit 99\n"+
				"printf 'ignore:1:"+pattern+"\\tnode_modules\\n'\n"+map[bool]string{true: "exit 1", false: "exit 0"}[pattern == ""])
			written, notes := init(t, safe)
			if strings.Contains(notes, "ignore node_modules without the trailing slash") != (pattern == "node_modules/") {
				t.Errorf("pattern %q notes %s", pattern, notes)
			}
			cmd := written.Commands["vitest-file"]
			if len(cmd.Argv) != 4 || !strings.HasSuffix(cmd.Argv[2], `exec node node_modules/vitest/vitest.mjs run --configLoader=runner "$@"`) {
				t.Fatalf("safe argv %v", cmd.Argv)
			}
			cmd.Argv[2] = strings.Replace(cmd.Argv[2], safe, "/abs", 1)
			if diff := shapeDiff(cmd, loadMeasured(t, "twilightgame.commands.json").Commands["test-file"]); diff != "" {
				t.Error(diff)
			}
		}
	})
	t.Setenv("PATH", t.TempDir())
	if _, _, err := proposeProfile(context.Background(), repo, "node-fixture"); err == nil || !strings.Contains(err.Error(), "no node on PATH") {
		t.Errorf("missing node: %v", err)
	}
}

type safeInitFix struct {
	home, root, alias, real string
}

func safeInitFixture(t *testing.T) safeInitFix {
	t.Helper()
	home := realpathOrSelf(t.TempDir())
	root := filepath.Join(home, "O'Brien lab")
	t.Setenv("HOME", home)
	alias := filepath.Join(home, "uv", "cpython-3.12")
	real := alias + ".13"
	writeExe(t, filepath.Join(real, "bin", "python"), "echo Python 3.12.13\n")
	if err := os.Symlink(real, alias); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, "pyproject.toml"), "[project]\nname = 'fixture'\n")
	writeFile(t, filepath.Join(root, "package.json"), `{"devDependencies":{"vitest":"^3","jest":"^29"}}`)
	writeExe(t, filepath.Join(root, ".venv", "bin", "ruff"), "exit 0\n")
	if err := os.Symlink(filepath.Join(alias, "bin", "python"), filepath.Join(root, ".venv", "bin", "python")); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, "node_modules", "fixture"), "")
	bin := filepath.Join(home, "node-install", "bin")
	writeExe(t, filepath.Join(bin, "node"), "echo v22.0.0\n")
	t.Setenv("PATH", bin)
	return safeInitFix{home, root, alias, real}
}

func safeInitProposal(t *testing.T, fx safeInitFix) (*broker.ExecProfile, string) {
	t.Helper()
	dir := t.TempDir()
	code, out, errs := runProfileInitCLI("--repo", fx.root, "--project", "safe-fixture", "--profiles-dir", dir)
	if code != exitOK {
		t.Fatalf("init exit %d: %s", code, errs)
	}
	_, p := readParsed(t, filepath.Join(dir, "safe-fixture.proposed.json"))
	return p, out
}

func TestProfileInitWorktreeSafe(t *testing.T) {
	fx := safeInitFixture(t)
	p, out := safeInitProposal(t, fx)
	prefix := "'" + fx.home + `/O'\''Brien lab/`
	for name, want := range map[string][]string{
		"pytest-file": {"sh", "-c", "exec " + prefix + `.venv/bin/python' -m pytest -q -p no:cacheprovider "$@"`, "pytest"},
		"ruff-file":   {"sh", "-c", "exec " + prefix + `.venv/bin/ruff' check "$@"`, "ruff"},
		"vitest-file": {"sh", "-c", "[ -e node_modules ] || ln -s " + prefix + `node_modules' node_modules; exec node node_modules/vitest/vitest.mjs run --configLoader=runner "$@"`, "vitest"},
		"vitest":      {"sh", "-c", "[ -e node_modules ] || ln -s " + prefix + `node_modules' node_modules; exec node node_modules/vitest/vitest.mjs run --configLoader=runner`, "vitest"},
		"jest-file":   {"sh", "-c", "[ -e node_modules ] || ln -s " + prefix + `node_modules' node_modules; exec node node_modules/jest/bin/jest.js "$@"`, "jest"},
	} {
		if got := p.Commands[name].Argv; !reflect.DeepEqual(got, want) {
			t.Errorf("%s argv %q, want %q", name, got, want)
		}
	}
	wantRoots := []string{filepath.Join(fx.root, ".venv"), filepath.Join(fx.root, "node_modules"), filepath.Join(fx.home, "node-install"), fx.alias, fx.real}
	if !reflect.DeepEqual(p.ReadRoots, wantRoots) {
		t.Errorf("roots %v, want %v", p.ReadRoots, wantRoots)
	}
	for _, kind := range []string{"python", "node"} {
		if !strings.Contains(out, kind+": using main checkout dependencies. Install in each worktree when the lock file changes.") {
			t.Errorf("missing %s note: %s", kind, out)
		}
	}
	if err := broker.CheckExecReadRoots(p.ReadRoots, broker.ExecHostPaths{OperatorHome: fx.home, StateDir: filepath.Join(fx.home, "state"), WorkspaceRoot: filepath.Join(fx.home, "workspace")}); err != nil {
		t.Error(err)
	}
	t.Run("scan", func(t *testing.T) {
		path := os.Getenv("PATH")
		// The parent fixture restricts PATH. Use system git only for this disposable repository.
		fx := safeInitFixture(t)
		p, _ := safeInitProposal(t, fx)
		t.Setenv("PATH", path+":/usr/bin:/bin")
		for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"-c", "user.name=test", "-c", "user.email=test@example.invalid", "-c", "commit.gpgsign=false", "-c", "core.hooksPath=" + t.TempDir(), "commit", "--allow-empty", "-qm", "fixture"}} {
			if _, err := worktree.Output(t.Context(), "git", append([]string{"-C", fx.root}, args...)); err != nil {
				t.Fatal(err)
			}
		}
		presets := t.TempDir()
		data, err := json.Marshal(map[string]any{"name": "safe", "repo": fx.root, "base": "main", "profile": p.Project, "grants": []map[string]any{{"effect": "Workspace.Exec", "scope": "worktree", "budget": 50}, {"effect": "Workspace.ExecLong", "scope": "worktree", "budget": 50}}})
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, filepath.Join(presets, "safe.json"), string(data))
		for _, root := range []string{fx.alias, fx.real, filepath.Join(fx.root, ".venv"), filepath.Join(fx.root, "node_modules")} {
			if !containsInitRoot(p.ReadRoots, root) {
				t.Errorf("missing root %s", root)
			}
		}
		for name, snippet := range map[string]string{"pytest-file": shellQuote(filepath.Join(fx.root, ".venv/bin/python")), "vitest-file": "ln -s " + shellQuote(filepath.Join(fx.root, "node_modules")) + " node_modules"} {
			if cmd := p.Commands[name]; len(cmd.Argv) < 3 || !strings.Contains(cmd.Argv[2], snippet) {
				t.Errorf("%s argv %v", name, cmd.Argv)
			}
		}
		in := execcheck.Inputs{Home: fx.home, PresetsDir: presets, StateDir: filepath.Join(fx.home, "state"), WorkspaceRoot: filepath.Join(fx.home, "workspace")}
		profiles := map[string]*broker.ExecProfile{p.Project: p}
		if r := execcheck.Scan(t.Context(), profiles, in); len(r.Findings) != 0 || len(r.Unchecked) != 0 {
			t.Fatalf("safe proposal %+v", r)
		}
		p.ReadRoots = nil
		if r := execcheck.Scan(t.Context(), profiles, in); len(r.Findings) == 0 || r.Findings[0].Code != "toolchain-outside-read-roots" {
			t.Fatalf("missing roots control %+v", r)
		}
	})
	t.Run("interpreter-hop", func(t *testing.T) {
		fx := safeInitFixture(t)
		p, _ := safeInitProposal(t, fx)
		for _, root := range []string{fx.alias, fx.real, filepath.Join(fx.root, ".venv")} {
			if !containsInitRoot(p.ReadRoots, root) {
				t.Errorf("missing interpreter root %s from %v", root, p.ReadRoots)
			}
		}
		if !reflect.DeepEqual(p.Probe.Argv, []string{filepath.Join(fx.real, "bin", "python"), "--version"}) {
			t.Errorf("probe %v", p.Probe.Argv)
		}
	})
	for _, mode := range []string{"uncovered-hop", "venv-link", "uv-only"} {
		t.Run(mode, func(t *testing.T) {
			fx := safeInitFixture(t)
			venv := filepath.Join(fx.root, ".venv")
			reason := "uncovered interpreter hop"
			switch mode {
			case "uncovered-hop":
				python := filepath.Join(venv, "bin", "python")
				if err := os.Remove(python); err != nil {
					t.Fatal(err)
				}
				hop := filepath.Join(fx.root, "tools", "python")
				if err := os.MkdirAll(filepath.Dir(hop), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(filepath.Join(fx.alias, "bin", "python"), hop); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(hop, python); err != nil {
					t.Fatal(err)
				}
			case "venv-link":
				reason = ".venv is a link"
				external := filepath.Join(fx.home, "linked-venv")
				if err := os.Rename(venv, external); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(external, venv); err != nil {
					t.Fatal(err)
				}
			case "uv-only":
				reason = "no local interpreter"
				if err := os.RemoveAll(venv); err != nil {
					t.Fatal(err)
				}
				writeExe(t, filepath.Join(os.Getenv("PATH"), "uv"), "printf '%s\\n' "+shellQuote(filepath.Join(fx.alias, "bin", "python"))+"\n")
			}
			p, out := safeInitProposal(t, fx)
			for _, name := range []string{"pytest-file", "ruff-file"} {
				if !reflect.DeepEqual(p.Commands[name].Argv, initShapes[name].cmd.Argv) {
					t.Errorf("%s expected relative argv: %v", name, p.Commands[name].Argv)
				}
			}
			if !strings.Contains(out, "python: "+reason+". Run uv sync in each worktree before the episode.") {
				t.Errorf("missing install reason: %s", out)
			}
			for _, root := range []string{venv, filepath.Join(fx.root, "tools"), filepath.Join(fx.home, "linked-venv")} {
				if containsInitRoot(p.ReadRoots, root) {
					t.Errorf("unexpected root %s", root)
				}
			}
		})
	}
}

func containsInitRoot(roots []string, root string) bool {
	for _, r := range roots {
		if r == root {
			return true
		}
	}
	return false
}

func TestProfileInitEditableVenv(t *testing.T) {
	for _, kind := range []string{"root-target", "other-target", "finder", "relative-target", "direct-url", "non-directory", "harmless"} {
		t.Run(kind, func(t *testing.T) {
			fx := safeInitFixture(t)
			site := filepath.Join(fx.root, ".venv", "lib", "python3.12", "site-packages")
			writeFile(t, filepath.Join(fx.root, "onlymain", "__init__.py"), "only main")
			if raw, err := os.ReadFile(filepath.Join(fx.root, "onlymain", "__init__.py")); err != nil || string(raw) != "only main" {
				t.Fatalf("main-only package: %q %v", raw, err)
			}
			worktree := filepath.Join(fx.home, "worktree")
			if err := os.Mkdir(worktree, 0755); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(filepath.Join(worktree, "onlymain")); !os.IsNotExist(err) {
				t.Fatalf("worktree holds onlymain: %v", err)
			}
			switch kind {
			case "root-target":
				writeFile(t, filepath.Join(site, "x.pth"), fx.root+"\n")
			case "other-target":
				writeFile(t, filepath.Join(site, "x.pth"), filepath.Join(fx.root, "src")+"\n")
			case "finder":
				writeFile(t, filepath.Join(site, "__editable__fixture.py"), "raise Exception()")
			case "relative-target":
				writeFile(t, filepath.Join(site, "x.pth"), "../../../../onlymain\n")
			case "direct-url":
				writeFile(t, filepath.Join(site, "fixture.dist-info", "direct_url.json"), `{"dir_info":{"editable":true}}`)
			case "non-directory":
				writeFile(t, site, "not a directory")
			case "harmless":
				writeFile(t, filepath.Join(site, "x.pth"), "# /ignored\n\nimport sys\nlocal\n")
			}
			p, out := safeInitProposal(t, fx)
			rel := kind != "harmless"
			for _, name := range []string{"pytest-file", "ruff-file"} {
				if reflect.DeepEqual(p.Commands[name].Argv, initShapes[name].cmd.Argv) != rel {
					t.Errorf("%s argv: %v, expected relative=%v", name, p.Commands[name].Argv, rel)
				}
			}
			if strings.Contains(out, "python: editable or unreadable site-packages. Run uv sync in each worktree before the episode.") != rel || containsInitRoot(p.ReadRoots, filepath.Join(fx.root, ".venv")) == rel {
				t.Errorf("editable note or root: %v %s", p.ReadRoots, out)
			}
		})
	}
}

func TestProfileInitNonExecutableRuff(t *testing.T) {
	fx := safeInitFixture(t)
	if err := os.Chmod(filepath.Join(fx.root, ".venv", "bin", "ruff"), 0600); err != nil {
		t.Fatal(err)
	}
	p, out := safeInitProposal(t, fx)
	if got, want := commandNames(p), []string{"jest-file", "pytest-file", "vitest", "vitest-file"}; !reflect.DeepEqual(got, want) || !strings.Contains(out, "skipped ruff-file: .venv/bin/ruff is missing or not executable.") {
		t.Fatalf("non-executable ruff: %v %s", got, out)
	}
}

func TestProfileInitLongTimeoutAndDocusaurusBuild(t *testing.T) {
	// 1. Every initShapes entry obeys the Z3-verified profileLongTimeoutAdmitted law.
	kinds := map[string]string{
		"go-test":          "test",
		"go-vet":           "check",
		"gofmt-l":          "fast",
		"pytest-file":      "test",
		"ruff-file":        "fast",
		"vitest-file":      "test",
		"vitest":           "test",
		"typecheck":        "check",
		"lint":             "check",
		"jest-file":        "test",
		"docusaurus-build": "build",
		"ailang-check":     "check",
		"ailang-test":      "test",
	}
	if len(kinds) != len(initShapes) {
		t.Fatalf("kinds table covers %d shapes, initShapes has %d", len(kinds), len(initShapes))
	}
	for name, shape := range initShapes {
		kind, ok := kinds[name]
		if !ok {
			t.Fatalf("missing kind classification for initShape %q", name)
		}
		if !broker.ProfileLongTimeoutAdmitted(kind, shape.cmd.LongTimeoutMS) {
			t.Errorf("initShapes[%q] (kind=%s) long_timeout_ms=%d violates profileLongTimeoutAdmitted", name, kind, shape.cmd.LongTimeoutMS)
		}
	}

	// 2. Docusaurus-only repo (e.g. docs/ with @docusaurus/core, no vitest/jest)
	// emits docusaurus-build with long_timeout_ms >= 60000 and links node_modules.
	home := realpathOrSelf(t.TempDir())
	t.Setenv("HOME", home)
	bin := filepath.Join(home, "bin")
	t.Setenv("PATH", bin)
	writeExe(t, filepath.Join(bin, "node"), "echo v22.0.0\n")

	repo := filepath.Join(home, "docs-site")
	docsDir := filepath.Join(repo, "docs")
	writeFile(t, filepath.Join(docsDir, "package.json"), `{"dependencies":{"@docusaurus/core":"^3.6.0"}}`)
	writeFile(t, filepath.Join(docsDir, "node_modules", "@docusaurus", "core", "bin", "docusaurus.mjs"), "console.log('ok')\n")

	profilesDir := t.TempDir()
	code, _, errs := runProfileInitCLI("--repo", repo, "--project", "ailang-docs", "--profiles-dir", profilesDir)
	if code != exitOK {
		t.Fatalf("docusaurus profile init failed (exit %d): %s", code, errs)
	}
	raw, parsed := readParsed(t, filepath.Join(profilesDir, "ailang-docs.proposed.json"))
	if parsed.Root != "docs" {
		t.Fatalf("docusaurus root = %q, want docs", parsed.Root)
	}
	cmd, ok := parsed.Commands["docusaurus-build"]
	if !ok {
		t.Fatalf("expected docusaurus-build command in %s", raw)
	}
	if cmd.LongTimeoutMS != 300000 {
		t.Fatalf("docusaurus-build long_timeout_ms = %d, want 300000", cmd.LongTimeoutMS)
	}
	if !strings.Contains(strings.Join(cmd.Argv, " "), "node_modules/@docusaurus/core/bin/docusaurus.mjs build") {
		t.Fatalf("unexpected docusaurus-build argv: %v", cmd.Argv)
	}
}
