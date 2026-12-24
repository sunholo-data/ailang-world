package capsule

// Row 153 M3a: every run starts from a copy of the publication-built compile
// cache template, and a run without one is loud. These use the REAL pinned
// interpreter (AILANG_BIN) and a real se-tools source: the template is that
// interpreter's own cache, which a fake cannot model. They never skip.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/archive"
	"github.com/sunholo-data/ailang-world/host/canon"
	"github.com/sunholo-data/ailang-world/host/hashref"
)

// syncBuf is a log sink safe for the run's goroutines.
type syncBuf struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuf) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuf) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// templateRig is the real interpreter archived, plus the workspace-exec
// se-tools source (module se_tools/exec, whose header differs from the staging
// path; see the warmth witnesses below).
type templateRig struct {
	t      *testing.T
	a      *archive.Archive
	ref    hashref.HashRef
	source []byte
}

func newTemplateRig(t *testing.T) *templateRig {
	t.Helper()
	bin := os.Getenv("AILANG_BIN")
	if bin == "" {
		t.Fatal("AILANG_BIN unset: the capsule template is the pinned interpreter's own cache; never skip")
	}
	a := archive.New(filepath.Join(t.TempDir(), "world.db"))
	ref, err := a.Archive(bin)
	if err != nil {
		t.Fatalf("archive pinned interpreter: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join("..", "..", "packages", "se-tools", "se_tools", "exec.ail"))
	if err != nil {
		t.Fatal(err)
	}
	src, err := canon.Source(raw)
	if err != nil {
		t.Fatal(err)
	}
	return &templateRig{t: t, a: a, ref: ref, source: src}
}

// buildTemplate is publication's step: CheckSource builds and promotes it.
func (r *templateRig) buildTemplate() {
	r.t.Helper()
	res, err := r.a.CheckSource(context.Background(), r.ref, r.source)
	if err != nil || !res.Passed {
		r.t.Fatalf("CheckSource = (%+v, %v), want a pass that built the template", res, err)
	}
	if !r.a.CapsuleTemplateReady(r.ref, r.source) {
		r.t.Fatalf("no ready template at %s after CheckSource", r.a.CapsuleTemplateDir(r.ref, r.source))
	}
}

func (r *templateRig) dropTemplate() {
	r.t.Helper()
	if err := os.RemoveAll(r.a.CapsuleTemplateDir(r.ref, r.source)); err != nil {
		r.t.Fatal(err)
	}
}

var execPlanArgs = func() []byte {
	in, _ := json.Marshal(map[string]any{"phase": "plan", "args": map[string]any{"command": "test", "args": []string{"-run=X"}}})
	s, _ := json.Marshal(string(in))
	return s
}()

func (r *templateRig) run(runner *Runner) Result {
	r.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	res, err := runner.RunContext(ctx, Entry{Interpreter: r.ref, Source: r.source, Args: execPlanArgs})
	if err != nil {
		r.t.Fatalf("RunContext: %v (stderr %q)", err, res.Stderr)
	}
	if !bytes.Contains(res.Stdout, []byte(`"world/effect-plan/v1"`)) {
		r.t.Fatalf("stdout %q is not a plan", res.Stdout)
	}
	return res
}

// The warmth witnesses (P-M4). Until row 275 S2 the interpreter warned MOD010
// on stderr only when it COMPILED the entry module, so MOD010 was the witness.
// AILANG v0.64.1 warns MOD010 on every run, cached or not (measured
// 2026-11-29), so the witnesses now come from the cache itself, which both
// releases read the same way: a corrupt artifact makes the interpreter print
// CACHE_INVALID for that module, recompile it and still succeed.
//
// poisonTemplate corrupts the entry module's compiled core in the template, so
// a run that copies the template in, and reads it, says CACHE_INVALID. A run
// that compiles from scratch never sees the poisoned bytes.
func (r *templateRig) poisonTemplate() {
	r.t.Helper()
	entries := r.entryModuleDirs()
	if len(entries) == 0 {
		r.t.Fatal("instrument: template has no compiled entry module to poison")
	}
	for _, dir := range entries {
		if err := os.WriteFile(filepath.Join(dir, "core.gob"), []byte("poisoned by the warmth witness"), 0o600); err != nil {
			r.t.Fatal(err)
		}
	}
}

// entryModuleDirs returns the template's cache directories of the entry module.
// AILANG names them in its own way, which changes between releases; each has an
// artifacts.json that says which module it holds.
func (r *templateRig) entryModuleDirs() []string {
	r.t.Helper()
	var dirs []string
	err := filepath.WalkDir(r.a.CapsuleTemplateDir(r.ref, r.source), func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.Name() != "artifacts.json" {
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var stamp struct {
			ModuleID string `json:"module_id"`
		}
		if err := json.Unmarshal(raw, &stamp); err != nil {
			return err
		}
		if stamp.ModuleID+".ail" == archive.CapsuleEntryPath {
			dirs = append(dirs, filepath.Dir(path))
		}
		return nil
	})
	if err != nil && !os.IsNotExist(err) {
		r.t.Fatal(err)
	}
	return dirs
}

// readTemplate is the warm witness: the run read the template's poisoned core.
func readTemplate(res Result) bool { return bytes.Contains(res.Stderr, []byte("CACHE_INVALID")) }

// templateHasEntryCore is the cold witness: a run that promoted a template
// compiled the entry module, because only a compile stores it.
func (r *templateRig) templateHasEntryCore() bool { return len(r.entryModuleDirs()) > 0 }

// digestTree fingerprints a directory by (path, size, sha256, mtime).
func digestTree(t *testing.T, dir string) string {
	t.Helper()
	var lines []string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, path)
		lines = append(lines, fmt.Sprintf("%s %d %x %d", rel, info.Size(), sha256.Sum256(raw), info.ModTime().UnixNano()))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(lines)
	return strings.Join(lines, "\n")
}

// AC3.2 (MUT-SHARE): a run never writes the template. The template's entry
// module is made deliberately CORRUPT (a measured run on a sound one changes no
// file content, P-M2), so a run that shared it would write that module again.
func TestCapsuleTemplateIsCopiedNotShared(t *testing.T) {
	r := newTemplateRig(t)
	r.buildTemplate()
	dir := r.a.CapsuleTemplateDir(r.ref, r.source)
	r.poisonTemplate()
	before := digestTree(t, dir)
	res := r.run(New(r.a, Config{Log: &syncBuf{}}))
	if !readTemplate(res) {
		t.Fatalf("premise: the corrupt template did not force a recompile (stderr %q)", res.Stderr)
	}
	if after := digestTree(t, dir); after != before {
		t.Fatalf("a run changed the template.\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

var coldLine = regexp.MustCompile(`^capsule: cold compile [0-9a-f]+/[0-9a-f]{64} \(template missing\)$`)

// AC3.6 (MUT-SILENT-COLD, MUT-NO-PROMOTE): a template-less run is counted and
// logged exactly once, and its lazy promotion makes the next run warm.
func TestCapsuleColdRunIsLabelled(t *testing.T) {
	r := newTemplateRig(t)
	var log syncBuf
	runner := New(r.a, Config{Log: &log})

	if res := r.run(runner); readTemplate(res) {
		t.Fatalf("premise: a run with no template read a cache (stderr %q)", res.Stderr)
	}
	lines := strings.Split(strings.TrimSuffix(log.String(), "\n"), "\n")
	if len(lines) != 1 || !coldLine.MatchString(lines[0]) || runner.ColdRuns() != 1 {
		t.Fatalf("after one cold run: log %q, ColdRuns %d; want exactly one matching line and 1", log.String(), runner.ColdRuns())
	}
	if !r.a.CapsuleTemplateReady(r.ref, r.source) || !r.templateHasEntryCore() {
		t.Fatal("the successful cold run did not promote a template holding the compiled entry module")
	}

	r.poisonTemplate()
	if res := r.run(runner); !readTemplate(res) {
		t.Fatalf("the run after promotion did not read the template (stderr %q)", res.Stderr)
	}
	if got := log.String(); strings.Count(got, "\n") != 1 || runner.ColdRuns() != 1 {
		t.Fatalf("the warm run was logged or counted: log %q, ColdRuns %d", got, runner.ColdRuns())
	}
}

func median(ds []time.Duration) time.Duration {
	s := append([]time.Duration(nil), ds...)
	sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
	return s[len(s)/2]
}

// AC3.4 (MUT-NOTEMPLATE), r2: warm runs do not compile. The deterministic
// template-read witness is the gate; the timings are logged as evidence only. The
// original median-warm < median-cold/2 assertion was removed (judge B1): the
// ratio is machine-dependent (CI linux -race 0.53-0.63, idle mac 0.35) because
// fixed per-run costs (100 MB verify, copy-in) do not scale with compile cost.
func TestCapsuleWarmRunsDoNotCompile(t *testing.T) {
	r := newTemplateRig(t)
	runner := New(r.a, Config{Log: &syncBuf{}})
	var cold, warm []time.Duration
	for i := 0; i < 5; i++ {
		r.dropTemplate()
		start := time.Now()
		c := r.run(runner)
		cold = append(cold, time.Since(start))
		if readTemplate(c) || !r.templateHasEntryCore() {
			t.Fatalf("cold run %d read a cache or promoted no compiled entry module (stderr %q)", i, c.Stderr)
		}
		r.poisonTemplate()
		start = time.Now() // the cold run's lazy promotion made this one warm
		w := r.run(runner)
		warm = append(warm, time.Since(start))
		if !readTemplate(w) {
			t.Fatalf("warm run %d did not read the template (stderr %q): it was not copied in", i, w.Stderr)
		}
	}
	mc, mw := median(cold), median(warm)
	t.Logf("cold %v median %v; warm %v median %v (evidence only, not asserted)", cold, mc, warm, mw)
	if got := runner.ColdRuns(); got != 5 {
		t.Fatalf("ColdRuns = %d, want 5 (one per cold arm, none for warm arms)", got)
	}
}

// S8 canary: the pinned interpreter honours AILANG_CACHE_DIR — `check`
// populates it, and a run from the result does not recompile. A floor raise
// that changes either breaks the cache silently, so this is listed in the S8
// floor-raise inventory.
func TestPinnedInterpreterHonoursCacheDir(t *testing.T) {
	r := newTemplateRig(t)
	r.buildTemplate() // fails unless check wrote compiled output under CacheDirEnv
	if !r.templateHasEntryCore() {
		t.Fatalf("`check` stored no compiled entry module under %s", archive.CacheDirEnv)
	}
	runner := New(r.a, Config{Log: &syncBuf{}})
	r.poisonTemplate()
	if res := r.run(runner); !readTemplate(res) {
		t.Fatalf("a run from the check-built template did not read it (stderr %q)", res.Stderr)
	}
	r.dropTemplate()
	if res := r.run(runner); readTemplate(res) {
		t.Fatalf("a cold run read a cache (stderr %q): the warmth witness cannot discriminate", res.Stderr)
	}
}
