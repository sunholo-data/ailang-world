package coordinator

// Row 134 M5a: the packages/se-tools transitions, run through the REAL capsule
// runner under the pinned interpreter, must emit plans the Go plan law admits
// against the checked-in manifest's declaredEffects — and refuse a bad
// argument with a typed zero-effect L-ARGS refusal. The manifest is the one
// `world-publish transitions` publishes (cmd/world-publish's se-tools test
// publishes it; this test reads its effect declarations), so a module that
// drifts from its descriptor is red here before it can be published.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/archive"
	"github.com/sunholo-data/ailang-world/host/canon"
	"github.com/sunholo-data/ailang-world/host/capsule"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/transitionreg"
)

const seToolsManifest = "packages/se-tools/transitions.json"

type seToolsRequirement struct {
	Effect string `json:"effect"`
	Scope  string `json:"scope"`
	Cost   int64  `json:"cost"`
}

// seToolsEntry is the world-publish manifest entry shape (cmd/world-publish
// manifestEntry), decoded STRICTLY: the verb's own decoder ignores unknown
// keys, so a misspelled field would otherwise publish silently without it.
type seToolsEntry struct {
	ID               string               `json:"id"`
	Title            string               `json:"title"`
	Description      string               `json:"description"`
	TransitionFnFile string               `json:"transitionFnFile"`
	InputSchema      json.RawMessage      `json:"inputSchema"`
	OutputSchema     json.RawMessage      `json:"outputSchema"`
	Access           seToolsRequirement   `json:"access"`
	DeclaredEffects  []seToolsRequirement `json:"declaredEffects"`
}

func seToolsRepoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func loadSeToolsManifest(t *testing.T) map[string]seToolsEntry {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(seToolsRepoRoot(t), seToolsManifest))
	if err != nil {
		t.Fatalf("read manifest: %v", err)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var entries []seToolsEntry
	if err := dec.Decode(&entries); err != nil {
		t.Fatalf("strict manifest decode: %v", err)
	}
	byID := map[string]seToolsEntry{}
	for _, e := range entries {
		if _, dup := byID[e.ID]; dup {
			t.Fatalf("manifest repeats id %q", e.ID)
		}
		byID[e.ID] = e
	}
	return byID
}

func (e seToolsEntry) declared() []transitionreg.EffectRequirement {
	out := make([]transitionreg.EffectRequirement, len(e.DeclaredEffects))
	for i, d := range e.DeclaredEffects {
		out[i] = transitionreg.EffectRequirement{Effect: d.Effect, Scope: d.Scope, Cost: d.Cost}
	}
	return out
}

// seToolsRig runs a module the way Dispatch does: canonical source (the bytes
// publication stores), the archived pinned interpreter, input passed as ONE
// JSON string through --args-file.
type seToolsRig struct {
	t      *testing.T
	runner *capsule.Runner
	arch   *archive.Archive
	interp hashref.HashRef
	bin    string
}

func newSeToolsRig(t *testing.T) *seToolsRig {
	t.Helper()
	bin := os.Getenv("AILANG_BIN")
	if bin == "" {
		t.Fatal("AILANG_BIN unset: the se-tools plans must run under the pinned released interpreter; never skip")
	}
	out, err := exec.Command(bin, "--version").Output()
	if err != nil || !strings.HasPrefix(string(out), "AILANG v1.0.0-rc.5") {
		t.Fatalf("AILANG_BIN %q is not the pinned v1.0.0-rc.5 interpreter: err=%v output=%q", bin, err, out)
	}
	a := archive.New(filepath.Join(t.TempDir(), "world.db"))
	ref, err := a.Archive(bin)
	if err != nil {
		t.Fatalf("archive interpreter: %v", err)
	}
	return &seToolsRig{t: t, runner: capsule.New(a, capsule.Config{}), arch: a, interp: ref, bin: bin}
}

func (r *seToolsRig) source(e seToolsEntry) []byte {
	r.t.Helper()
	raw, err := os.ReadFile(filepath.Join(seToolsRepoRoot(r.t), filepath.FromSlash(e.TransitionFnFile)))
	if err != nil {
		r.t.Fatalf("%s: read source: %v", e.ID, err)
	}
	src, err := canon.Source(raw)
	if err != nil {
		r.t.Fatalf("%s: canonicalise source: %v", e.ID, err)
	}
	return src
}

func (r *seToolsRig) run(e seToolsEntry, input string) []byte {
	r.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	res, err := r.runner.RunContext(ctx, capsule.Entry{Interpreter: r.interp, Source: r.source(e), Args: mustJSON(input)})
	if err != nil {
		r.t.Fatalf("%s: capsule run of %s: %v", e.ID, input, err)
	}
	return bytes.TrimSuffix(res.Stdout, []byte("\n"))
}

func planInput(args string) string { return `{"phase":"plan","args":` + args + `}` }

func canonical(t *testing.T, raw string) string {
	t.Helper()
	b, err := transitionreg.CanonicalJSON([]byte(raw), 1<<20)
	if err != nil {
		t.Fatalf("canonical %s: %v", raw, err)
	}
	return string(b)
}

type seToolsCase struct {
	id      string
	args    string // an admitted call
	payload string // the effect payload it must plan
	finish  bool
	badArgs string // the same call plus one key outside the tool's schema
	badKey  string
}

var seToolsCases = []seToolsCase{
	{"workspace-exec-start", `{"command":"test","args":[]}`, `{"op":"start","command":"test","args":[]}`, false,
		`{"command":"test","cwd":"/"}`, "cwd"},
	{"workspace-exec-collect", `{"run_id":"0123456789abcdef0123456789abcdef","wait_ms":8000,"cancel":false}`,
		`{"op":"collect","run_id":"0123456789abcdef0123456789abcdef","wait_ms":8000,"cancel":false}`, false,
		`{"run_id":"0123456789abcdef0123456789abcdef","op":"start"}`, "op"},
	{"world-history", `{"row":"row-273"}`, `{"op":"world_history","row":"row-273"}`, false,
		`{"row":"row-273","repo":"other"}`, "repo"},
	// Row 190: limit and offset are read's own arguments now; a misspelled
	// range key is still refused.
	{"ailang-read", `{"path":"src/main.ail"}`, `{"op":"read","path":"src/main.ail"}`, false,
		`{"path":"src/main.ail","lines":5}`, "lines"},
	{"ailang-write", `{"path":"src/new.ail","content":"module src/new\n"}`,
		`{"op":"write","path":"src/new.ail","content":"module src/new\n"}`, false,
		`{"path":"src/new.ail","content":"x","old_text":"y"}`, "old_text"},
	{"ailang-edit", `{"path":"data.txt","old_text":"hello","new_text":"howdy"}`,
		`{"op":"edit","path":"data.txt","old_text":"hello","new_text":"howdy"}`, false,
		`{"path":"data.txt","old":"hello","new":"howdy"}`, "old"},
	{"ailang-check", `{"path":"bad.ail"}`, `{"op":"ai_check","path":"bad.ail"}`, true,
		`{"path":"bad.ail","flags":{"json":""}}`, "flags"},
	{"ailang-verify", `{"path":"src/main.ail","timeout_s":15,"strict":true}`, `{"op":"verify","path":"src/main.ail","timeout_s":15,"strict":true}`, false,
		`{"path":"src/main.ail","flags":{"json":""}}`, "flags"},
	{"ailang-run", `{"path":"args.ail","args_json":"\"data.txt\""}`, `{"path":"args.ail","args_json":"\"data.txt\""}`, false,
		`{"path":"args.ail","env":{"K":"V"}}`, "env"},
	{"builtins-search", `{"query":"readFile","module":"std/fs"}`, `{"op":"builtins_list"}`, true,
		`{"query":"readFile","limit":3}`, "limit"},
	{"examples-search", `{"query":"foldl"}`, `{"op":"examples_search","query":"foldl"}`, false,
		`{"query":"foldl","limit":2}`, "limit"},
	{"ailang-cli", `{"op":"iface","module":"std/json","flags":{"json":""}}`, `{"op":"iface","module":"std/json","flags":{"json":""}}`, false,
		`{"op":"check","path":"a.ail","content":"x"}`, "content"},
	// Row 140: the 9th tool, the first outside the ailang_only lane.
	{"workspace-exec", `{"command":"test","args":["-run=X"]}`, `{"command":"test","args":["-run=X"]}`, false,
		`{"command":"test","cwd":"/"}`, "cwd"},
	// Row 191a: the 10th, its own Workspace.Delete grant.
	{"ailang-delete", `{"path":"tmp/helper_test.go"}`, `{"op":"delete","path":"tmp/helper_test.go"}`, false,
		`{"path":"tmp","recursive":true}`, "recursive"},
	// Row 228 M2: search and list under Workspace.Read.
	{"workspace-search", `{"pattern":"func main","path":"host"}`, `{"op":"search","pattern":"func main","path":"host"}`, false,
		`{"pattern":"func main","exclude":"*.txt"}`, "exclude"},
	{"workspace-list", `{"path":"host","depth":2}`, `{"op":"list","path":"host","depth":2}`, false,
		`{"path":"host","recursive":true}`, "recursive"},
	{"skill-list", `{}`, `{"op":"skill_list"}`, false, `{"path":"."}`, "path"},
	{"skill-read", `{"name":"proof","max_chars":1000}`, `{"op":"skill_read","name":"proof","max_chars":1000}`, false, `{"path":"."}`, "path"},
	{"episode-status", `{}`, `{"op":"episode_status"}`, false, `{"episode":"other"}`, "episode"},
	{"workspace-diff", `{"path":"src/main.ail","max_chars":1000}`, `{"op":"workspace_diff","path":"src/main.ail","max_chars":1000}`, false, `{"base":"dev"}`, "base"},
	{"world-status", `{"declared_outputs":["output/report.csv"],"recent_limit":15}`, `{"op":"world_status","declared_outputs":["output/report.csv"],"recent_limit":15}`, false, `{"episode":"other"}`, "episode"},
}

// TestSeToolsReadRangePlansAdmittedByPlanLaw is row 190 through the real
// capsule: a ranged read plans its integer offset/limit into the payload, and
// parsePlan's canonical re-encode (L4) keeps them integers; a range value the
// plan refuses is a zero-effect refusal naming the argument.
func TestSeToolsReadRangePlansAdmittedByPlanLaw(t *testing.T) {
	manifest := loadSeToolsManifest(t)
	rig := newSeToolsRig(t)
	e := manifest["ailang-read"]
	for args, payload := range map[string]string{
		`{"path":"a","max_chars":5000}`:                   `{"op":"read","path":"a","max_chars":5000}`,
		`{"path":"docs/big.md","offset":201,"limit":100}`: `{"op":"read","path":"docs/big.md","offset":201,"limit":100}`,
		`{"path":"docs/big.md","limit":2000}`:             `{"op":"read","path":"docs/big.md","limit":2000}`,
		`{"path":"docs/big.md","offset":3.0}`:             `{"op":"read","path":"docs/big.md","offset":3}`,
	} {
		plan, err := parsePlan(rig.run(e, planInput(args)), e.declared())
		if err != nil || len(plan.Effects) != 1 {
			t.Fatalf("%s: err=%v plan=%+v; want one Workspace.Read effect", args, err, plan)
		}
		if got := string(plan.Effects[0].Payload); got != canonical(t, payload) {
			t.Fatalf("%s: payload %s, want %s", args, got, canonical(t, payload))
		}
	}
	for args, why := range map[string]string{
		`{"path":"a","max_chars":999}`:    `argument \"max_chars\" must be an integer from 1000 to 200000`,
		`{"path":"a","max_chars":200001}`: `argument \"max_chars\" must be an integer from 1000 to 200000`,
		`{"path":"a","max_chars":5000.5}`: `argument \"max_chars\" must be an integer`,
		`{"path":"a.txt","offset":0}`:     `argument \"offset\" must be an integer >= 1 (got 0)`,
		`{"path":"a.txt","limit":-3}`:     `argument \"limit\" must be an integer >= 1 (got -3)`,
		`{"path":"a.txt","limit":2.5}`:    `argument \"limit\" must be an integer`,
		`{"path":"a.txt","offset":"10"}`:  `argument \"offset\" must be an integer`,
		`{"path":"a.txt","offset":null}`:  `argument \"offset\" must be an integer`,
		`{"path":"-a.txt","offset":-1}`:   `refused: it must be relative`,
	} {
		plan, err := parsePlan(rig.run(e, planInput(args)), e.declared())
		if err != nil {
			t.Fatalf("%s: parsePlan: %v", args, err)
		}
		if len(plan.Effects) != 0 || !strings.Contains(string(plan.Result), why) {
			t.Fatalf("%s: effects=%d result=%s; want the refusal %q", args, len(plan.Effects), plan.Result, why)
		}
	}
}

// TestSeToolsPlansAdmittedByPlanLaw is AC5 (M5a): per tool, the module run
// through the real capsule emits a plan parsePlan ADMITS against the
// manifest's declaredEffects — exactly one effect, the declared triple, the
// §4.2 payload, the finish flag — and a bad argument key yields a typed
// zero-effect L-ARGS refusal naming the key (which parsePlan also admits:
// a refusal is a lawful pure plan, L7).
func TestSeToolsPlansAdmittedByPlanLaw(t *testing.T) {
	manifest := loadSeToolsManifest(t)
	seen := map[string]bool{}
	for _, c := range seToolsCases {
		if seen[c.id] {
			t.Fatalf("duplicate se-tools case for %s", c.id)
		}
		seen[c.id] = true
	}
	if len(manifest) != 21 || len(seen) != 21 {
		t.Fatalf("manifest has %d tools, cases cover %d, want twenty-one exact named cases", len(manifest), len(seen))
	}
	rig := newSeToolsRig(t)
	for _, c := range seToolsCases {
		t.Run(c.id, func(t *testing.T) {
			e, ok := manifest[c.id]
			if !ok {
				t.Fatalf("manifest has no %q", c.id)
			}
			declared := e.declared()
			// Row 135 (§4.2 L3): ailang-run declares its three run effects;
			// every other tool its one. The access triple stays the first.
			wantDeclared := 1
			if c.id == "ailang-run" {
				wantDeclared = 3
				if fmt.Sprint(declared) != fmt.Sprint(seToolsRunDeclared) {
					t.Fatalf("ailang-run declares %+v, want %+v", declared, seToolsRunDeclared)
				}
			}
			scope := "worktree"
			if c.id == "skill-list" || c.id == "skill-read" {
				scope = "skills"
				if e.Access.Effect != "Ailang.Discover" {
					t.Fatalf("skills access: %+v", e.Access)
				}
			}
			if c.id == "episode-status" || c.id == "workspace-diff" || c.id == "world-status" {
				scope = "episode"
				if e.Access.Effect != "Workspace.Read" {
					t.Fatalf("episode context access: %+v", e.Access)
				}
			}
			if c.id == "world-history" {
				scope = "history"
				if e.Access.Effect != "Workspace.Read" {
					t.Fatalf("history access: %+v", e.Access)
				}
			}
			cost := int64(1)
			if c.id == "workspace-exec-collect" {
				cost = 0
			}
			if len(declared) != wantDeclared || declared[0].Scope != scope || declared[0].Cost != cost ||
				e.Access.Effect != declared[0].Effect || e.Access.Scope != scope || e.Access.Cost != 0 {
				t.Fatalf("descriptor triples: access %+v declared %+v; want cost 0 and cost %d in scope %s", e.Access, declared, cost, scope)
			}

			plan, err := parsePlan(rig.run(e, planInput(c.args)), declared)
			if err != nil {
				t.Fatalf("parsePlan refused the admitted call's plan: %v", err)
			}
			if len(plan.Effects) != 1 || plan.Result != nil {
				t.Fatalf("plan effects=%d result=%s; want one effect and a null result", len(plan.Effects), plan.Result)
			}
			got := plan.Effects[0]
			if got.Requirement != declared[0] || got.ID != "e1" {
				t.Fatalf("planned (%s, %+v), want (e1, %+v)", got.ID, got.Requirement, declared[0])
			}
			if string(got.Payload) != canonical(t, c.payload) {
				t.Fatalf("payload %s, want %s", got.Payload, canonical(t, c.payload))
			}
			if plan.Finish != c.finish {
				t.Fatalf("finish=%v, want %v", plan.Finish, c.finish)
			}

			refusal, err := parsePlan(rig.run(e, planInput(c.badArgs)), declared)
			if err != nil {
				t.Fatalf("parsePlan refused the L-ARGS refusal plan: %v", err)
			}
			if len(refusal.Effects) != 0 || refusal.Finish {
				t.Fatalf("bad argument %q planned %d effects (finish=%v); L-ARGS must refuse with zero effects",
					c.badKey, len(refusal.Effects), refusal.Finish)
			}
			var result struct {
				OK      *bool  `json:"ok"`
				Refused string `json:"refused"`
			}
			if err := json.Unmarshal(refusal.Result, &result); err != nil {
				t.Fatalf("refusal result %s: %v", refusal.Result, err)
			}
			want := `unknown argument "` + c.badKey + `"; ` + c.id + " admits only: "
			validReason := strings.HasPrefix(result.Refused, want)
			if c.id == "world-history" {
				want = "HistoryArgumentsRefusal"
				validReason = result.Refused == want
			}
			if result.OK == nil || *result.OK || !validReason {
				t.Fatalf("refusal result %s, want ok:false and refused starting %q", refusal.Result, want)
			}
		})
	}
}

// TestSeToolsPathPredicateRefusesBeforeAnyEffect: every path-taking tool
// refuses a hyphen-leading path (V58's flag-injection vector) and a `..`
// escape in its pure plan — zero effects, so nothing reaches a handler.
func TestSeToolsPathPredicateRefusesBeforeAnyEffect(t *testing.T) {
	manifest := loadSeToolsManifest(t)
	rig := newSeToolsRig(t)
	calls := map[string]string{
		"ailang-read":      `{"path":%q}`,
		"ailang-delete":    `{"path":%q}`,
		"ailang-write":     `{"path":%q,"content":"x"}`,
		"ailang-edit":      `{"path":%q,"old_text":"a","new_text":"b"}`,
		"ailang-check":     `{"path":%q}`,
		"ailang-verify":    `{"path":%q}`,
		"ailang-run":       `{"path":%q}`,
		"ailang-cli":       `{"op":"check","path":%q}`,
		"workspace-search": `{"pattern":"x","path":%q}`,
		"workspace-list":   `{"path":%q}`,
	}
	for id, shape := range calls {
		for _, p := range []string{"-policy.ail", "../ailang/go.mod", "/etc/hosts"} {
			e := manifest[id]
			args := strings.Replace(shape, "%q", `"`+p+`"`, 1)
			plan, err := parsePlan(rig.run(e, planInput(args)), e.declared())
			if err != nil {
				t.Fatalf("%s %s: parsePlan: %v", id, p, err)
			}
			if len(plan.Effects) != 0 || !strings.Contains(string(plan.Result), `refused: it must be relative`) {
				t.Fatalf("%s path %q: effects=%d result=%s; want the path-predicate refusal", id, p, len(plan.Effects), plan.Result)
			}
		}
	}
}

// TestSeToolsCLIRefusesFmtWriteBeforeAnyEffect is V67's plan half: ailang-cli
// never plans `fmt --write` (it rewrote deny-listed files through policy-tool
// on v0.51.0), whatever the flag's value or a duplicated flags key; the
// read-only fmt forms still plan their one Ailang.CLI effect.
func TestSeToolsCLIRefusesFmtWriteBeforeAnyEffect(t *testing.T) {
	manifest := loadSeToolsManifest(t)
	rig := newSeToolsRig(t)
	e := manifest["ailang-cli"]
	for _, args := range []string{
		`{"op":"fmt","path":".claude/settings.ail","flags":{"write":""}}`,
		`{"op":"fmt","path":"src/main.ail","flags":{"write":"false"}}`,
		`{"op":"fmt","path":"src/main.ail","flags":{},"flags":{"write":""}}`,
	} {
		plan, err := parsePlan(rig.run(e, planInput(args)), e.declared())
		if err != nil {
			t.Fatalf("%s: parsePlan: %v", args, err)
		}
		if len(plan.Effects) != 0 || !strings.Contains(string(plan.Result), `flag \"write\" writes the worktree`) {
			t.Fatalf("%s: effects=%d result=%s; want the zero-effect write-flag refusal", args, len(plan.Effects), plan.Result)
		}
	}
	for _, args := range []string{`{"op":"fmt","path":"src/main.ail"}`, `{"op":"fmt","path":"src/main.ail","flags":{"check":""}}`} {
		plan, err := parsePlan(rig.run(e, planInput(args)), e.declared())
		if err != nil || len(plan.Effects) != 1 || string(plan.Effects[0].Payload) != canonical(t, args) {
			t.Fatalf("%s: err=%v plan=%+v; want one Ailang.CLI effect with the args as payload", args, err, plan)
		}
	}
}

func effectResultsInput(args, effect, output string) string {
	return `{"phase":"finish","args":` + args + `,"results":[{"id":"e1","effect":"` + effect +
		`","status":"ok","record":"sha256:` + strings.Repeat("0", 64) + `","output":` + output + `}]}`
}

// TestSeToolsFinishPhases runs the two finish phases on REAL tool output from
// the pinned binary (ai-check of a broken module; the builtin inventory) and
// requires parseFinish to admit what they return (L6).
func TestSeToolsFinishPhases(t *testing.T) {
	manifest := loadSeToolsManifest(t)
	rig := newSeToolsRig(t)

	t.Run("ailang-check", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "bad.ail"), []byte("module bad\n\nexport func main() -> int = \"oops\"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(rig.bin, "ai-check", "bad.ail")
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "AILANG_CACHE_DIR="+filepath.Join(dir, "cache"))
		stdout, _ := cmd.Output() // rc 1 on a type error; the JSON report is on stdout
		handlerOut, _ := json.Marshal(map[string]any{"ok": false, "argv": []string{"ai-check", "bad.ail"},
			"exit_code": 1, "stdout": string(stdout), "tool": "sha256:x", "policy_digest": "d"})
		out, err := parseFinish(rig.run(manifest["ailang-check"], effectResultsInput(`{"path":"bad.ail"}`, "Ailang.Check", string(handlerOut))))
		if err != nil {
			t.Fatalf("parseFinish: %v", err)
		}
		var rep struct {
			OK         bool `json:"ok"`
			Passed     *bool
			ErrorCount int `json:"error_count"`
			Errors     []struct{ Code, Message, File string }
		}
		if err := json.Unmarshal(out, &rep); err != nil {
			t.Fatal(err)
		}
		if !rep.OK || rep.Passed == nil || *rep.Passed || rep.ErrorCount != 1 || len(rep.Errors) != 1 ||
			rep.Errors[0].File != "bad.ail" || !strings.Contains(rep.Errors[0].Message, "bad.ail:3") {
			t.Fatalf("check report %s; want ok, passed:false, one error in bad.ail with its line in message", out)
		}
	})

	// builtins-search reads the TEXT inventory (V64): policy-tool caps a CLI
	// op's stdout at 64 KiB, which the JSON form exceeds. The handler output is
	// built the way policy-tool returns it, including its cap.
	policyToolCap := func(s string) string {
		const capBytes = 64 * 1024 // ailang internal/policytool/cli_ops.go capBytes
		if len(s) > capBytes {
			return s[:capBytes] + "\n…[truncated]"
		}
		return s
	}
	discover := func(t *testing.T, args string, argv ...string) []byte {
		t.Helper()
		inventory, err := exec.Command(rig.bin, argv...).Output()
		if err != nil {
			t.Fatalf("%v: %v", argv, err)
		}
		handlerOut, _ := json.Marshal(map[string]any{"ok": true, "argv": argv, "exit_code": 0,
			"stdout": policyToolCap(string(inventory)), "stderr": "", "tool": "sha256:x", "policy_digest": "d"})
		start := time.Now()
		out, err := parseFinish(rig.run(manifest["builtins-search"],
			effectResultsInput(args, "Ailang.Discover", string(handlerOut))))
		if err != nil {
			t.Fatalf("parseFinish: %v", err)
		}
		t.Logf("builtins finish over a %d-byte inventory: %s", len(inventory), time.Since(start))
		return out
	}

	t.Run("builtins-search", func(t *testing.T) {
		out := discover(t, `{"query":"READFILE","module":"std/fs"}`, "builtins", "list")
		var rep struct {
			Count   int
			Matches []struct{ Name, Module, Effect string }
		}
		if err := json.Unmarshal(out, &rep); err != nil {
			t.Fatal(err)
		}
		found := false
		for _, m := range rep.Matches {
			if !strings.Contains(m.Module, "std/fs") || m.Effect == "" {
				t.Fatalf("match %+v escapes the module filter or lacks its effect", m)
			}
			found = found || m.Name == "_fs_readFile"
		}
		if rep.Count != len(rep.Matches) || rep.Count == 0 || rep.Count > 10 || !found {
			t.Fatalf("builtins report %s; want 1..10 std/fs matches including _fs_readFile", out)
		}
	})

	// A capped (JSON) inventory is a clear refusal, never an empty match list.
	t.Run("builtins-search refuses a truncated inventory", func(t *testing.T) {
		out := discover(t, `{"query":"readFile"}`, "builtins", "list", "--json")
		var rep struct {
			OK      *bool `json:"ok"`
			Refused string
			Matches []any
		}
		if err := json.Unmarshal(out, &rep); err != nil {
			t.Fatal(err)
		}
		if rep.OK == nil || *rep.OK || !strings.Contains(rep.Refused, "truncated") || rep.Matches != nil {
			t.Fatalf("finish over a capped inventory = %s; want ok:false refused naming the truncation", out)
		}
	})
}

// TestSeToolsSharedCoreIsByteIdentical: publication forbids a shared local
// module (self-contained sources, row 107 Residual 7), so the contracted path
// predicate, the convention-v2 key law and the plan builders are COPIED into
// every module. This holds the copies identical, so a fix to one cannot leave
// eight stale.
func TestSeToolsSharedCoreIsByteIdentical(t *testing.T) {
	manifest := loadSeToolsManifest(t)
	blocks := []struct{ name, start, end string }{
		{"path core", "-- ── Contracted pure core", "\n-- L-ARGS (§4.1, §4.2)"},
		{"inputKeyAllowed", "export func inputKeyAllowed", "\n}\n"},
		{"plan construction", "-- ── Plan construction", "\nfunc firstUnknownArg"},
	}
	var first map[string]string
	firstID := ""
	for _, c := range seToolsCases {
		// History uses a tighter scalar path predicate, closed plan envelope
		// and history plan dialect, pinned by its own named gate.
		if c.id == "world-history" {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(seToolsRepoRoot(t), filepath.FromSlash(manifest[c.id].TransitionFnFile)))
		if err != nil {
			t.Fatal(err)
		}
		src := string(raw)
		if c.id == "workspace-exec-start" {
			short, err := os.ReadFile(filepath.Join(seToolsRepoRoot(t), manifest["workspace-exec"].TransitionFnFile))
			if err != nil {
				t.Fatal(err)
			}
			for _, region := range [][2]string{
				{"export func argKeyAllowed", "-- Calling convention v2"},
				{"-- ── Row 140 contracted core", "-- ── Plan construction"},
				{"func utf8Ints", "func execPayload"},
			} {
				_, grammar, found := strings.Cut(src, region[0])
				_, baseline, baseFound := strings.Cut(string(short), region[0])
				grammar, _, bounded := strings.Cut(grammar, region[1])
				baseline, _, baseBounded := strings.Cut(baseline, region[1])
				if !found || !baseFound || !bounded || !baseBounded || grammar != baseline {
					t.Fatalf("start command and args core differs from workspace-exec: %s", region[0])
				}
			}
		}
		if c.id == "workspace-exec-collect" {
			short, err := os.ReadFile(filepath.Join(seToolsRepoRoot(t), manifest["workspace-exec"].TransitionFnFile))
			if err != nil {
				t.Fatal(err)
			}
			for _, region := range [][3]string{
				{"func refusal(msg:", "\n\n-- The one-effect plan:", "\n\n-- The one-effect plan:"},
				{"func firstUnknownArg", "\n-- ── The tool", "\n-- Preserve optional requests"},
			} {
				_, copied, found := strings.Cut(src, region[0])
				_, baseline, baseFound := strings.Cut(string(short), region[0])
				copied, _, bounded := strings.Cut(copied, region[2])
				baseline, _, baseBounded := strings.Cut(baseline, region[1])
				if !found || !baseFound || !bounded || !baseBounded || copied != baseline {
					t.Fatalf("collect core differs from workspace-exec: %s", region[0])
				}
			}
		}
		got := map[string]string{}
		for _, b := range blocks {
			// Skills deliberately construct a skills-scope plan. Their plan
			// bytes are pinned independently by the named Leg 2b tests.
			// Episode tools plan for the episode scope. Episode status accepts
			// no path. Their named inline tests pin both plan dialects.
			if b.name == "plan construction" && (c.id == "skill-list" || c.id == "skill-read" ||
				c.id == "episode-status" || c.id == "workspace-diff" || c.id == "world-status" || c.id == "workspace-exec-collect") {
				continue
			}
			if b.name == "path core" && c.id == "episode-status" {
				continue
			}
			i := strings.Index(src, b.start)
			if i < 0 || strings.Count(src, b.start) != 1 {
				t.Fatalf("%s: block %q start marker found %d times", c.id, b.name, strings.Count(src, b.start))
			}
			j := strings.Index(src[i:], b.end)
			if j < 0 {
				t.Fatalf("%s: block %q has no end marker", c.id, b.name)
			}
			got[b.name] = src[i : i+j]
		}
		if first == nil {
			first, firstID = got, c.id
			continue
		}
		for _, b := range blocks {
			if value, ok := got[b.name]; ok && value != first[b.name] {
				t.Fatalf("%s's %s differs from %s's", c.id, b.name, firstID)
			}
		}
	}
}
