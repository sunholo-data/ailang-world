package coordinator

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"
)

// Baseline is the byte-verbatim manifest at reviewed parent 5ca111547fdd80480a8d42578fb59942ee8a0b63.
const descriptorBaselineSHA = "240840ca9a0f8f4c60ac159dd78fce26a6c681200e8a10c64fe0e08c0a228868"

var descriptorFloorIDs = []string{"ailang-check", "ailang-cli", "ailang-edit", "ailang-read", "ailang-run", "ailang-write", "builtins-search", "examples-search"}

// descriptorAddedIDs are the tools added after the baseline: row 191a's
// ailang-delete, row 228's workspace tools, row 272's skills, and row 273's episode context. Each is
// checked field by field in TestSeToolsDescriptorCompaction.
var descriptorAddedIDs = []string{"ailang-delete", "ailang-verify", "episode-status", "skill-list", "skill-read", "workspace-diff", "workspace-exec-collect", "workspace-exec-start", "workspace-list", "workspace-search", "world-history", "world-status"}

// applyPostBaselineRows patches the immutable baseline with the reviewed
// non-description changes made after it, each written out here independently
// of the manifest, so any other drift still reds the equivalence check.
func applyPostBaselineRows(t *testing.T, base []map[string]any) {
	t.Helper()
	patch := func(e map[string]any, schema, prop, raw string) {
		var v any
		if err := json.Unmarshal([]byte(raw), &v); err != nil {
			t.Fatal(err)
		}
		e[schema].(map[string]any)["properties"].(map[string]any)[prop] = v
	}
	for _, e := range base {
		switch e["id"] {
		case "ailang-run":
			patch(e, "inputSchema", "bytecode", `{"type":"boolean","description":"Default false; VM for loop-heavy pure work, not short programs. std fs/env/net fallbacks print stderr notices; error wording/deep recursion differ."}`)
		case "ailang-read": // rows 190, 228, and PLE ranged read / truncate
			patch(e, "inputSchema", "max_chars", `{"type":"integer","minimum":1000,"maximum":200000,"description":"Character cap, default 40000; oversized reads refuse with suggested ranges"}`)
			patch(e, "inputSchema", "offset", `{"type":"integer","minimum":1,"description":"First line, 1-based"}`)
			patch(e, "inputSchema", "limit", `{"type":"integer","minimum":1,"description":"Line count, at most 2000"}`)
			patch(e, "inputSchema", "offset_line", `{"type":"integer","minimum":1,"description":"First line to return, 1-based (default 1)"}`)
			patch(e, "inputSchema", "limit_lines", `{"type":"integer","minimum":0,"description":"Max lines to return (0 = all)"}`)
			patch(e, "inputSchema", "allow_truncate", `{"type":"boolean","description":"Truncate at max_chars instead of refusing (default false)"}`)
			for _, p := range []string{"total_lines", "total_chars", "start_line", "end_line", "offset", "limit"} {
				patch(e, "outputSchema", p, `{"type":"integer"}`)
			}
			patch(e, "outputSchema", "truncated", `{"type":"boolean"}`)
		}
	}
}

// checkAddedDescriptor validates tools added after the immutable baseline:
// delete, Go-native workspace reads, knowledge skills and episode context.
func checkAddedDescriptor(t *testing.T, e map[string]any, byID map[string]map[string]any) {
	t.Helper()
	id, _ := e["id"].(string)
	switch id {
	case "world-status":
		wantAccess := map[string]any{"effect": "Workspace.Read", "scope": "episode", "cost": float64(0)}
		wantDeclared := []any{map[string]any{"effect": "Workspace.Read", "scope": "episode", "cost": float64(1)}}
		if !reflect.DeepEqual(e["access"], wantAccess) || !reflect.DeepEqual(e["declaredEffects"], wantDeclared) {
			t.Errorf("%s descriptor triple: %v / %v", id, e["access"], e["declaredEffects"])
		}
		if e["transitionFnFile"] != "packages/se-tools/se_tools/status.ail" ||
			!strings.Contains(fmt.Sprint(e["description"]), "Workspace.Read/episode") {
			t.Errorf("%s descriptor source or description: %v", id, e)
		}
		schema, _ := e["inputSchema"].(map[string]any)
		propsMap, _ := schema["properties"].(map[string]any)
		var gotProps []string
		for k := range propsMap {
			gotProps = append(gotProps, k)
		}
		sort.Strings(gotProps)
		wantProps := []string{"declared_outputs", "recent_limit"}
		if schema["additionalProperties"] != false || !reflect.DeepEqual(gotProps, wantProps) {
			t.Errorf("%s inputSchema props=%v additionalProperties=%v", id, gotProps, schema["additionalProperties"])
		}
		out := e["outputSchema"].(map[string]any)
		outProps := out["properties"].(map[string]any)
		for _, k := range []string{"ok", "refused", "world", "episode", "budgets", "dirty_files", "declared_outputs", "recent_anomalies"} {
			if outProps[k] == nil {
				t.Errorf("%s outputSchema missing %q", id, k)
			}
		}
		if !reflect.DeepEqual(out["required"], []any{"world"}) {
			t.Errorf("%s outputSchema required=%v", id, out["required"])
		}
	case "ailang-verify":
		wantAccess := map[string]any{"effect": "Ailang.Check", "scope": "worktree", "cost": float64(0)}
		wantDeclared := []any{map[string]any{"effect": "Ailang.Check", "scope": "worktree", "cost": float64(1)}}
		if !reflect.DeepEqual(e["access"], wantAccess) || !reflect.DeepEqual(e["declaredEffects"], wantDeclared) {
			t.Errorf("%s descriptor triple: %v / %v", id, e["access"], e["declaredEffects"])
		}
		if e["transitionFnFile"] != "packages/se-tools/se_tools/verify.ail" ||
			!strings.Contains(fmt.Sprint(e["description"]), "Ailang.Check") {
			t.Errorf("%s descriptor source or description: %v", id, e)
		}
		schema, _ := e["inputSchema"].(map[string]any)
		propsMap, _ := schema["properties"].(map[string]any)
		var gotProps []string
		for k := range propsMap {
			gotProps = append(gotProps, k)
		}
		sort.Strings(gotProps)
		wantProps := []string{"path", "relax_modules", "strict", "timeout_s"}
		if schema["additionalProperties"] != false || !reflect.DeepEqual(gotProps, wantProps) ||
			!reflect.DeepEqual(schema["required"], []any{"path"}) {
			t.Errorf("%s inputSchema props=%v required=%v additionalProperties=%v", id, gotProps, schema["required"], schema["additionalProperties"])
		}
		out := e["outputSchema"].(map[string]any)
		outProps := out["properties"].(map[string]any)
		for _, k := range []string{"ok", "exit_code", "stdout", "stderr", "path", "refused", "world"} {
			if outProps[k] == nil {
				t.Errorf("%s outputSchema missing %q", id, k)
			}
		}
		if !reflect.DeepEqual(out["required"], []any{"world"}) {
			t.Errorf("%s outputSchema required=%v", id, out["required"])
		}
	case "ailang-delete":
		want := map[string]any{
			"id": "ailang-delete", "title": "Delete (sandboxed)", "transitionFnFile": "packages/se-tools/se_tools/delete.ail",
			"inputSchema": byID["ailang-read"]["inputSchema"], "outputSchema": byID["ailang-write"]["outputSchema"],
			"access":          map[string]any{"effect": "Workspace.Delete", "scope": "worktree", "cost": float64(0)},
			"declaredEffects": []any{map[string]any{"effect": "Workspace.Delete", "scope": "worktree", "cost": float64(1)}},
		}
		if desc, ok := e["description"].(string); !ok || !strings.Contains(desc, "Workspace.Delete") {
			t.Errorf("ailang-delete description %q does not name its effect", e["description"])
		}
		got := map[string]any{}
		for k, v := range e {
			if k != "description" {
				got[k] = v
			}
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("ailang-delete descriptor %v, want %v", got, want)
		}
	case "workspace-search", "workspace-list":
		wantFile := "packages/se-tools/se_tools/search.ail"
		wantProps := []string{"ignore_case", "include", "max_results", "path", "pattern", "regex"}
		if id == "workspace-list" {
			wantFile = "packages/se-tools/se_tools/list.ail"
			wantProps = []string{"allow_missing", "depth", "include", "max_entries", "path"}
		}
		if e["transitionFnFile"] != wantFile {
			t.Errorf("%s transitionFnFile=%v, want %s", id, e["transitionFnFile"], wantFile)
		}
		if desc, ok := e["description"].(string); !ok || !strings.Contains(desc, "Workspace.Read") {
			t.Errorf("%s description %q does not name Workspace.Read", id, e["description"])
		}
		wantAccess := map[string]any{"effect": "Workspace.Read", "scope": "worktree", "cost": float64(0)}
		wantDeclared := []any{map[string]any{"effect": "Workspace.Read", "scope": "worktree", "cost": float64(1)}}
		if !reflect.DeepEqual(e["access"], wantAccess) || !reflect.DeepEqual(e["declaredEffects"], wantDeclared) {
			t.Errorf("%s access/declaredEffects mismatch: %v / %v", id, e["access"], e["declaredEffects"])
		}
		schema, _ := e["inputSchema"].(map[string]any)
		propsMap, _ := schema["properties"].(map[string]any)
		var gotProps []string
		for k := range propsMap {
			gotProps = append(gotProps, k)
		}
		sort.Strings(gotProps)
		if schema["additionalProperties"] != false || !reflect.DeepEqual(gotProps, wantProps) {
			t.Errorf("%s inputSchema props=%v additionalProperties=%v, want %v / false", id, gotProps, schema["additionalProperties"], wantProps)
		}
	case "skill-list", "skill-read":
		wantAccess := map[string]any{"effect": "Ailang.Discover", "scope": "skills", "cost": float64(0)}
		wantDeclared := []any{map[string]any{"effect": "Ailang.Discover", "scope": "skills", "cost": float64(1)}}
		if !reflect.DeepEqual(e["access"], wantAccess) || !reflect.DeepEqual(e["declaredEffects"], wantDeclared) {
			t.Errorf("%s skill descriptor triple: %v / %v", id, e["access"], e["declaredEffects"])
		}
		wantFile := "packages/se-tools/se_tools/" + strings.ReplaceAll(id, "-", "_") + ".ail"
		if e["transitionFnFile"] != wantFile || !strings.Contains(fmt.Sprint(e["description"]), "Ailang.Discover/skills") {
			t.Errorf("%s skill descriptor source or description: %v", id, e)
		}
		gotInput := e["inputSchema"].(map[string]any)
		props := gotInput["properties"].(map[string]any)
		if gotInput["type"] != "object" || gotInput["additionalProperties"] != false ||
			(id == "skill-list" && len(props) != 0) ||
			(id == "skill-read" && (len(props) != 2 || props["name"] == nil || props["max_chars"] == nil ||
				!reflect.DeepEqual(gotInput["required"], []any{"name"}))) {
			t.Errorf("%s skill descriptor arguments: %v", id, gotInput)
		}
	case "workspace-exec-start", "workspace-exec-collect":
		start := id == "workspace-exec-start"
		cost, file := float64(0), "exec_collect.ail"
		schema := `{"type":"object","properties":{"run_id":{"type":"string","pattern":"^[0-9a-f]{32}$"},"wait_ms":{"type":"integer","minimum":0,"maximum":8000,"default":0},"cancel":{"type":"boolean","default":false}},"required":["run_id"],"additionalProperties":false}`
		if start {
			cost, file = 1, "exec_start.ail"
			schema = `{"type":"object","properties":{"command":{"type":"string","pattern":"^[a-z][a-z0-9-]{0,31}$","description":"The id of one command in the operator's exec profile, e.g. \"test\""},"args":{"type":"array","items":{"type":"string","minLength":1},"maxItems":16,"description":"Arguments matched against the command's grammar; at most 16, each 1 to 512 bytes, no NUL"}},"required":["command"],"additionalProperties":false}`
		}
		var want map[string]any
		if err := json.Unmarshal([]byte(schema), &want); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(e["inputSchema"], want) {
			t.Errorf("%s descriptor input: %v", id, e["inputSchema"])
		}
		access := map[string]any{"effect": "Workspace.ExecLong", "scope": "worktree", "cost": float64(0)}
		declared := []any{map[string]any{"effect": "Workspace.ExecLong", "scope": "worktree", "cost": cost}}
		if !reflect.DeepEqual(e["access"], access) || !reflect.DeepEqual(e["declaredEffects"], declared) {
			t.Errorf("%s descriptor triples: %v / %v", id, e["access"], e["declaredEffects"])
		}
		out := e["outputSchema"].(map[string]any)
		props := out["properties"].(map[string]any)
		if e["transitionFnFile"] != "packages/se-tools/se_tools/"+file ||
			!strings.Contains(strings.ToLower(fmt.Sprint(e["description"])), "start, keep working, then collect with wait_ms ≤ 8000") ||
			!reflect.DeepEqual(out["required"], []any{"world"}) || props["run_id"] == nil || props["status"] == nil ||
			(start && (props["snapshot_digest"] == nil || props["started_at_ms"] == nil || props["cap_ms"] == nil)) ||
			(!start && (props["elapsed_ms"] == nil || props["result"] == nil)) {
			t.Errorf("%s descriptor source, output or polling guidance: %v", id, e)
		}
	case "world-history":
		var want map[string]any
		const schema = `{"type":"object","properties":{"path":{"type":"string","minLength":1,"maxLength":512},"row":{"type":"string","pattern":"^row-[1-9][0-9]{0,9}$"},"pr":{"type":"integer","minimum":1,"maximum":2147483647},"episode":{"type":"string","pattern":"^[a-z0-9][a-z0-9-]{0,63}$"}},"minProperties":1,"maxProperties":1,"additionalProperties":false}`
		if err := json.Unmarshal([]byte(schema), &want); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(e["inputSchema"], want) {
			t.Errorf("history descriptor input: %v", e["inputSchema"])
		}
		wantAccess := map[string]any{"effect": "Workspace.Read", "scope": "history", "cost": float64(0)}
		wantDeclared := []any{map[string]any{"effect": "Workspace.Read", "scope": "history", "cost": float64(1)}}
		if !reflect.DeepEqual(e["access"], wantAccess) || !reflect.DeepEqual(e["declaredEffects"], wantDeclared) {
			t.Errorf("history descriptor triple: %v / %v", e["access"], e["declaredEffects"])
		}
		if e["transitionFnFile"] != "packages/se-tools/se_tools/world_history.ail" ||
			!strings.Contains(fmt.Sprint(e["description"]), "untrusted repository data") ||
			!reflect.DeepEqual(e["outputSchema"].(map[string]any)["required"], []any{"world"}) {
			t.Errorf("history descriptor source, output or description: %v", e)
		}
	case "episode-status", "workspace-diff":
		wantAccess := map[string]any{"effect": "Workspace.Read", "scope": "episode", "cost": float64(0)}
		wantDeclared := []any{map[string]any{"effect": "Workspace.Read", "scope": "episode", "cost": float64(1)}}
		if !reflect.DeepEqual(e["access"], wantAccess) || !reflect.DeepEqual(e["declaredEffects"], wantDeclared) {
			t.Errorf("%s context descriptor triple: %v / %v", id, e["access"], e["declaredEffects"])
		}
		wantFile := "packages/se-tools/se_tools/" + strings.ReplaceAll(id, "-", "_") + ".ail"
		if e["transitionFnFile"] != wantFile || !strings.Contains(fmt.Sprint(e["description"]), "Workspace.Read/episode") {
			t.Errorf("%s context descriptor source or description: %v", id, e)
		}
		input := e["inputSchema"].(map[string]any)
		props := input["properties"].(map[string]any)
		if input["type"] != "object" || input["additionalProperties"] != false || input["required"] != nil {
			t.Errorf("%s context descriptor input: %v", id, input)
		}
		switch id {
		case "episode-status":
			if len(props) != 0 {
				t.Errorf("%s admits arguments: %v", id, props)
			}
		case "workspace-diff":
			cap, valid := props["max_chars"].(map[string]any)
			if len(props) != 2 || props["path"] == nil || !valid ||
				cap["minimum"] != float64(1000) || cap["maximum"] != float64(200000) || cap["default"] != float64(40000) {
				t.Errorf("%s context descriptor cap or path: %v", id, props)
			}
		}
	default:
		t.Errorf("unexpected added descriptor %q", id)
	}
}

func descriptorEntries(t *testing.T, path string) []map[string]any {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var entries []map[string]any
	if err := json.Unmarshal(raw, &entries); err != nil {
		t.Fatal(err)
	}
	return entries
}

// descriptorCensus holds a manifest to the eight floor tools, workspace-exec
// and exactly the added tools given.
func descriptorCensus(t *testing.T, entries []map[string]any, added []string) {
	t.Helper()
	ids, floor := []string{}, []string{}
	extra := map[string]bool{"workspace-exec": true}
	for _, id := range added {
		extra[id] = true
	}
	for _, e := range entries {
		id, ok := e["id"].(string)
		if !ok {
			t.Fatal("manifest census: id must be a string")
		}
		ids = append(ids, id)
		if !extra[id] {
			floor = append(floor, id)
		}
	}
	sort.Strings(ids)
	sort.Strings(floor)
	want := append(append(append([]string{}, descriptorFloorIDs...), "workspace-exec"), added...)
	sort.Strings(want)
	if !reflect.DeepEqual(ids, want) || !reflect.DeepEqual(floor, descriptorFloorIDs) {
		t.Fatalf("manifest/floor census: got %v / %v, want %v / %v", ids, floor, want, descriptorFloorIDs)
	}
}

func descriptorBytes(t *testing.T, entries []map[string]any) (int, int) {
	t.Helper()
	tools, prose := []map[string]any{}, 0
	for _, e := range entries {
		if e["id"] == "workspace-exec" {
			continue
		}
		desc, ok := e["description"].(string)
		if !ok || strings.TrimSpace(desc) == "" {
			t.Fatal("empty tool description")
		}
		prose += len([]byte(desc))
		tools = append(tools, map[string]any{"name": e["id"], "description": desc, "inputSchema": e["inputSchema"], "outputSchema": e["outputSchema"]})
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(tools); err != nil {
		t.Fatal(err)
	}
	return len(bytes.TrimSuffix(b.Bytes(), []byte("\n"))), prose
}

func TestSeToolsDescriptorCompaction(t *testing.T) {
	raw, err := os.ReadFile("testdata/se-tools-descriptor-baseline.json")
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != descriptorBaselineSHA {
		t.Fatal("immutable baseline SHA mismatch")
	}
	base := descriptorEntries(t, "testdata/se-tools-descriptor-baseline.json")
	candidate := descriptorEntries(t, filepath.Join(seToolsRepoRoot(t), seToolsManifest))
	descriptorCensus(t, base, nil)
	descriptorCensus(t, candidate, descriptorAddedIDs)
	if size, prose := descriptorBytes(t, base); size != 13947 || prose != 7430 {
		t.Fatalf("parent descriptor bytes = %d/%d, want 13947/7430", size, prose)
	}
	// The compaction budget binds the eight floor tools, as it did at the
	// baseline; a tool added since is measured, not budgeted against them.
	// Row 190 moved the size bound 10500 -> 10600 for ailang-read's range
	// schema (offset/limit in, total_lines/offset/limit out), which takes the
	// eight tools past 10500: new arguments need schema bytes. The prose bound is unchanged, so the
	// range is described by the schema, not the description.
	// Row 228 adds max_chars: 200 bytes for the new schema and guidance.
	// The prose budget, immutable baseline and equivalence stay pinned.
	// PLE Run 3 & 4 adds offset_line, limit_lines, allow_truncate and slice metadata to ailang-read (+400 bytes).
	floor := []map[string]any{}
	for _, e := range candidate {
		if !slices.Contains(descriptorAddedIDs, e["id"].(string)) {
			floor = append(floor, e)
		}
	}
	if size, prose := descriptorBytes(t, floor); size > 11200 || prose > 3800 {
		t.Errorf("candidate byte budget: %d/%d exceeds 11200/3800", size, prose)
	} else {
		all, allProse := descriptorBytes(t, candidate)
		t.Logf("canonical eight-tool bytes=%d; description UTF-8 bytes=%d (with added tools %d/%d)", size, prose, all, allProse)
	}
	pristine := map[string]map[string]any{}
	for _, e := range descriptorEntries(t, "testdata/se-tools-descriptor-baseline.json") {
		pristine[e["id"].(string)] = e
	}
	applyPostBaselineRows(t, base)
	byID := map[string]map[string]any{}
	for _, e := range base {
		byID[e["id"].(string)] = e
	}
	for _, e := range candidate {
		id := e["id"].(string)
		if slices.Contains(descriptorAddedIDs, id) {
			checkAddedDescriptor(t, e, pristine)
			continue
		}
		if id == "ailang-run" {
			desc := e["description"].(string)
			if desc != "Run episode-worktree AILANG under policy (8 s timeout). Exact caps default IO/FS; never Env+Net. Extra caps need operator enablement; Env/Net need Ailang.RunEnv/Ailang.RunNet grants (else Ailang.Run). Net: only operator-listed loopback host:port; other targets/redirects refuse. args_json=entry JSON; stdin=text (absent=empty); argv follows inner `--` (schema limits). Declared effects must fit policy; unrequested FS budget=0 fails at use. Denied programs never run: inspect decision.missing_from_policy; narrow effects/request authorized caps. Inner refusal may exit 0: inspect stdout/stderr. Inner effects use policy, not broker calls. path: non-empty relative, no `..`/leading `-`; policy confines symlinks/protected paths. Unknown keys refuse. Returns admission/exit/limit/stdout/stderr/policy/World plan/effect refs; one effect call/commit." {
				t.Errorf("ailang-run description drift: %q", desc)
			}
			for _, phrase := range []string{
				"under policy (8 s timeout)",
				"Exact caps default IO/FS; never Env+Net",
				"Extra caps need operator enablement; Env/Net need Ailang.RunEnv/Ailang.RunNet grants (else Ailang.Run)",
				"only operator-listed loopback host:port; other targets/redirects refuse",
				"argv follows inner `--` (schema limits)",
				"Declared effects must fit policy; unrequested FS budget=0 fails at use",
				"Denied programs never run: inspect decision.missing_from_policy",
				"Inner refusal may exit 0: inspect stdout/stderr",
				"Inner effects use policy, not broker calls",
				"policy confines symlinks/protected paths",
				"Unknown keys refuse",
				"one effect call/commit",
			} {
				if !strings.Contains(desc, phrase) {
					t.Errorf("ailang-run description missing %q", phrase)
				}
			}
		}
		old := byID[id]
		if id != "workspace-exec" {
			if e["description"] == old["description"] {
				t.Errorf("description unchanged: %s", id)
			}
			delete(e, "description")
			delete(old, "description")
		}
		if !reflect.DeepEqual(e, old) {
			t.Errorf("complete non-description equivalence: %s", id)
		}
	}
	quickstart, err := os.ReadFile(filepath.Join(seToolsRepoRoot(t), "docs/QUICKSTART.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, section, ok := strings.Cut(string(quickstart), "\n### 9.")
	section, _, _ = strings.Cut(section, "\n### 10.")
	if !ok {
		t.Fatal("Quickstart §9 missing")
	}
	for _, text := range []string{"Default false; VM for loop-heavy pure work, not short programs. std fs/env/net fallbacks print stderr notices; error wording/deep recursion differ.", `{"path":"benchmark/solution.ail","bytecode":true}`} {
		if !strings.Contains(section, text) {
			t.Errorf("Quickstart §9 missing %q", text)
		}
	}
}

func TestSeToolsDescriptorSourceEquality(t *testing.T) {
	// Raw byte hashes independently banked from the same reviewed parent; no git or external binary required in CI.
	// Moved since, each by its own row: read.ail by rows 190/228 (ranges/cap) and PR #545 (asNumber);
	// delete.ail is row 191a's new module.
	hashes := map[string]string{
		"packages/se-tools/se_tools/read.ail":            "e16de22b470c0722ad2ad1005e757224d1d6fc3d18a2cfdc11bb018149c7db7f",
		"packages/se-tools/se_tools/delete.ail":          "084d90f35b3184af04d77893309d8453b2360dc1eb070947cb5b4d1fda47c834",
		"packages/se-tools/se_tools/write.ail":           "2d90757c61274f6f172551f179b254178f3ccfcedd21ee7955ab2e47d364deda",
		"packages/se-tools/se_tools/edit.ail":            "2d12856ab07f987c1d26c82b9320503e830817f27b625e7a80320b22ae32f286",
		"packages/se-tools/se_tools/check.ail":           "440b6491de07656df8161bb69b09af82e74306fd52b2152744921720c2cbd03b",
		"packages/se-tools/se_tools/run.ail":             "71fd226e31156e91e0159cdd5f5e410c3809ff36fc44794ba8cd14097af9c283",
		"packages/se-tools/se_tools/builtins_search.ail": "7ed1f8436865c194b2ce30611c0de92a73b0d86bf4776b2a28bf1c8d192e988b",
		"packages/se-tools/se_tools/examples_search.ail": "bd6d41cfae833e636cd079352ad4dc63fde37800dd8bdda4da39abbbb2e0e6c7",
		"packages/se-tools/se_tools/cli.ail":             "ce221e5ebf0c12929a3a36535ac1297ca695ffb0531d79e256c255697c962a70",
		"packages/se-tools/se_tools/exec.ail":            "51d93ce680eea3031eaf786530b3c2a4d61b3b547440a4e542786695b05c9a05",
	}
	for path, want := range hashes {
		raw, err := os.ReadFile(filepath.Join(seToolsRepoRoot(t), filepath.FromSlash(path)))
		if err != nil {
			t.Fatal(err)
		}
		if got := fmt.Sprintf("%x", sha256.Sum256(raw)); got != want {
			t.Errorf("parent transition source-byte equivalence: %s got %s want %s", path, got, want)
		}
	}
	t.Logf("compared %d transition sources to parent raw-byte SHA-256", len(hashes))
}
