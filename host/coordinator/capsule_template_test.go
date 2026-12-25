package coordinator

// Row 153 M3a: the se-tools plans and finishes run warm from a publication-built
// compile-cache template and produce the bytes a cold run does.

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/capsule"
)

// runFull is run with stderr, which carries the warmth witness (P-M4); output
// equality alone cannot see a stale template (P-M3: the interpreter silently
// recompiles). Until row 275 S2 the witness was MOD010, which the interpreter
// printed only when it COMPILED a module whose header differs from the staging
// path. AILANG v0.64.1 prints MOD010 on every run, so the witness is now the
// cache's own: a poisoned entry-module core in the template makes a run that
// reads the template say CACHE_INVALID (and recompile it, still succeeding),
// on both releases.
func (r *seToolsRig) runFull(e seToolsEntry, input string) capsule.Result {
	r.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	res, err := r.runner.RunContext(ctx, capsule.Entry{Interpreter: r.interp, Source: r.source(e), Args: mustJSON(input)})
	if err != nil {
		r.t.Fatalf("%s: capsule run of %s: %v (stderr %q)", e.ID, input, err, res.Stderr)
	}
	return res
}

func (r *seToolsRig) dropTemplate(e seToolsEntry) {
	r.t.Helper()
	if err := os.RemoveAll(r.arch.CapsuleTemplateDir(r.interp, r.source(e))); err != nil {
		r.t.Fatal(err)
	}
}

func (r *seToolsRig) buildTemplate(e seToolsEntry) {
	r.t.Helper()
	res, err := r.arch.CheckSource(context.Background(), r.interp, r.source(e))
	if err != nil || !res.Passed {
		r.t.Fatalf("%s: CheckSource = (%+v, %v), want a pass that built the template", e.ID, res, err)
	}
}

func readTemplate(res capsule.Result) bool {
	return bytes.Contains(res.Stderr, []byte("CACHE_INVALID"))
}

// poisonTemplate corrupts e's template entry-module core; it fails when the
// template holds none, so a hollow template is caught here too. Supports both
// the legacy compile/modules/host__capsule__main*/core.gob layout (<= v1.5.0)
// and the versioned content-addressed compile/v*/*/core.gob layout (v1.6+).
func (r *seToolsRig) poisonTemplate(e seToolsEntry) {
	r.t.Helper()
	tplDir := r.arch.CapsuleTemplateDir(r.interp, r.source(e))
	cores, err := filepath.Glob(filepath.Join(tplDir, "compile", "modules", "host__capsule__main*", "core.gob"))
	if err == nil && len(cores) == 0 {
		cores, err = filepath.Glob(filepath.Join(tplDir, "compile", "v*", "*", "core.gob"))
	}
	if err != nil || len(cores) == 0 {
		r.t.Fatalf("%s: template holds no compiled entry module core (glob %v, err %v)", e.ID, cores, err)
	}
	for _, c := range cores {
		if err := os.WriteFile(c, []byte("poisoned by the warmth witness"), 0o600); err != nil {
			r.t.Fatal(err)
		}
	}
}

// AC3.3 (MUT-STALE-KEY): per se-tools phase, a run from the publication-built
// template emits the same bytes as a cold run AND does not recompile; a cold
// run does. The cross-source arm is the tooth for a template key that ignores
// the source: a template built for another tool must not warm this one.
func TestCapsuleWarmEqualsColdForSeTools(t *testing.T) {
	manifest := loadSeToolsManifest(t)
	rig := newSeToolsRig(t)

	type phase struct{ name, id, input string }
	var phases []phase
	for _, c := range seToolsCases {
		phases = append(phases, phase{c.id + "/plan", c.id, planInput(c.args)})
	}
	// A finish phase: the canned handler output is the check tool's report shape.
	phases = append(phases, phase{"ailang-check/finish", "ailang-check",
		effectResultsInput(`{"path":"bad.ail"}`, "Ailang.Check", `{"ok":true,"argv":["ai-check","bad.ail"],"exit_code":0,"stdout":"{}","tool":"sha256:x","policy_digest":"d"}`)})

	for _, p := range phases {
		t.Run(p.name, func(t *testing.T) {
			e := manifest[p.id]
			rig.dropTemplate(e)
			coldBefore := rig.runner.ColdRuns()
			cold := rig.runFull(e, p.input)
			if readTemplate(cold) || rig.runner.ColdRuns() != coldBefore+1 {
				t.Fatalf("cold arm: read a cache=%v ColdRuns %d -> %d; want an uncached run counted cold", readTemplate(cold), coldBefore, rig.runner.ColdRuns())
			}
			// The cold run lazily promoted its own cache. Drop it so the warm
			// arm runs from the PUBLICATION-built template, not the run-promoted
			// one (judge N2: otherwise a hollow check-built template is invisible).
			rig.dropTemplate(e)
			rig.buildTemplate(e)
			rig.poisonTemplate(e)
			coldBefore = rig.runner.ColdRuns()
			warm := rig.runFull(e, p.input)
			if !readTemplate(warm) || rig.runner.ColdRuns() != coldBefore {
				t.Fatalf("warm arm: read the template=%v ColdRuns %d -> %d (stderr %q); want a template-served run", readTemplate(warm), coldBefore, rig.runner.ColdRuns(), warm.Stderr)
			}
			if !bytes.Equal(warm.Stdout, cold.Stdout) {
				t.Fatalf("warm stdout differs from cold:\nwarm %s\ncold %s", warm.Stdout, cold.Stdout)
			}
		})
	}

	t.Run("cross-source", func(t *testing.T) {
		read, exec := manifest["ailang-read"], manifest["workspace-exec"]
		rig.dropTemplate(read)
		rig.dropTemplate(exec)
		rig.buildTemplate(read)
		rig.buildTemplate(exec)
		// Poison only read's template: a key that ignored the source would serve
		// it to workspace-exec, which would then say CACHE_INVALID.
		rig.poisonTemplate(read)
		res := rig.runFull(exec, planInput(`{"command":"test","args":["-run=X"]}`))
		if readTemplate(res) {
			t.Fatalf("workspace-exec read ailang-read's poisoned template (stderr %q): the template key ignores the source", res.Stderr)
		}
		// Positive control: workspace-exec does read its own template.
		rig.poisonTemplate(exec)
		if res := rig.runFull(exec, planInput(`{"command":"test","args":["-run=X"]}`)); !readTemplate(res) {
			t.Fatalf("workspace-exec did not read its own template (stderr %q): the arm above cannot discriminate", res.Stderr)
		}
	})
}
