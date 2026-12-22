package broker

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestDenyReadExecProfileParsing(t *testing.T) {
	bin := fakeToolDir(t, "go")

	// Valid deny_read patterns are accepted, canonicalized, and covered by Digest.
	baseData := profileJSON(t, bin, nil)
	baseProfile, err := ParseExecProfile(baseData)
	if err != nil {
		t.Fatalf("ParseExecProfile(base): %v", err)
	}
	if len(baseProfile.DenyRead) != 0 {
		t.Fatalf("base DenyRead = %v, want empty", baseProfile.DenyRead)
	}

	raw := []string{"selfcheck/**", ".harness/**", "*.secret", "SELFCHECK/**"}
	withData := profileJSON(t, bin, func(m map[string]any) {
		m["deny_read"] = raw
	})
	p, err := ParseExecProfile(withData)
	if err != nil {
		t.Fatalf("ParseExecProfile(deny_read): %v", err)
	}
	want, err := ParseProtectedPatterns(raw)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(p.DenyRead, want) {
		t.Fatalf("DenyRead = %v, want %v", p.DenyRead, want)
	}
	if p.Digest == baseProfile.Digest {
		t.Fatalf("Digest did not change when deny_read was added: %s", p.Digest)
	}

	// Empty array is accepted and yields nil/empty DenyRead.
	emptyData := profileJSON(t, bin, func(m map[string]any) {
		m["deny_read"] = []string{}
	})
	emptyProfile, err := ParseExecProfile(emptyData)
	if err != nil {
		t.Fatalf("ParseExecProfile(empty deny_read): %v", err)
	}
	if len(emptyProfile.DenyRead) != 0 {
		t.Fatalf("empty DenyRead = %v, want empty", emptyProfile.DenyRead)
	}

	// Invalid traversal, absolute, wildcard-all, and wrong-type values are refused.
	for _, tc := range []struct {
		name  string
		value any
	}{
		{"traversal parent", []string{"../outside/**"}},
		{"traversal mid", []string{"selfcheck/../secret/**"}},
		{"absolute path", []string{"/etc/**"}},
		{"whole tree star", []string{"*"}},
		{"whole tree doublestar", []string{"**"}},
		{"non-dir slash", []string{"selfcheck/foo.py"}},
		{"null", nil},
		{"string", "selfcheck/**"},
		{"object", map[string]any{}},
		{"non-string element", []any{"selfcheck/**", 42}},
		{"null element", []any{"selfcheck/**", nil}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := profileJSON(t, bin, func(m map[string]any) {
				m["deny_read"] = tc.value
			})
			_, err := ParseExecProfile(data)
			if err == nil {
				t.Fatalf("ParseExecProfile accepted invalid deny_read (%s)", tc.name)
			}
			var perr *ExecProfileError
			if !errors.As(err, &perr) || !strings.HasPrefix(perr.Field, "deny_read") {
				t.Fatalf("error = %v, want *ExecProfileError on deny_read", err)
			}
		})
	}
}

func TestDenyReadExecSettingsRendering(t *testing.T) {
	canonical, err := ParseProtectedPatterns([]string{"selfcheck/**", ".harness/**", "*.secret"})
	if err != nil {
		t.Fatal(err)
	}

	for _, goos := range []string{"darwin", "linux"} {
		t.Run("with_deny_read/"+goos, func(t *testing.T) {
			spec := goldenSettingsSpec(goos)
			spec.DenyRead = canonical
			data, err := renderExecSettings(spec)
			if err != nil {
				t.Fatalf("renderExecSettings: %v", err)
			}
			var got execSettings
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			want := []string{
				spec.OperatorHome,
				spec.StateDir,
				spec.WorkspaceRoot,
			}
			if goos == "darwin" {
				want = append(want,
					"/W/workspace/ep1/**/*.secret",
					"/W/workspace/ep1/.harness",
					"/W/workspace/ep1/selfcheck",
				)
			} else {
				want = append(want,
					"/W/workspace/ep1/.harness",
					"/W/workspace/ep1/selfcheck",
				)
			}
			if !reflect.DeepEqual(got.Filesystem.DenyRead, want) {
				t.Fatalf("denyRead (%s) = %v, want %v", goos, got.Filesystem.DenyRead, want)
			}
		})

		for _, empty := range []bool{false, true} {
			name := "empty_golden/" + goos
			if empty {
				name += "/slice"
			} else {
				name += "/nil"
			}
			t.Run(name, func(t *testing.T) {
				spec := goldenSettingsSpec(goos)
				if empty {
					spec.DenyRead = []string{}
				}
				want, err := os.ReadFile(filepath.Join("testdata", "exec_settings_"+goos+".golden.json"))
				if err != nil {
					t.Fatal(err)
				}
				got, err := renderExecSettings(spec)
				if err != nil {
					t.Fatalf("renderExecSettings: %v", err)
				}
				if !bytes.Equal(got, want) {
					t.Fatalf("empty DenyRead changed %s golden bytes", goos)
				}
			})
		}
	}
}

func TestDenyReadWorkspaceToolsEnforcement(t *testing.T) {
	h, tool, _ := newFakeToolHandler(t, "ok")
	denyRead, err := ParseProtectedPatterns([]string{"selfcheck/**", ".harness/**", "*.secret"})
	if err != nil {
		t.Fatal(err)
	}
	h.denyRead = denyRead

	root := h.root
	for _, dir := range []string{"selfcheck", ".harness", "work"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	files := map[string]string{
		"selfcheck/hidden.py":  "SHARED_NEEDLE secret_eval\n",
		".harness/config.json": `{"needle": "SHARED_NEEDLE"}` + "\n",
		"work/notes.secret":    "SHARED_NEEDLE top_secret\n",
		"work/main.py":         "SHARED_NEEDLE public_work\n",
	}
	for rel, content := range files {
		if err := os.WriteFile(filepath.Join(root, rel), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink("../selfcheck/hidden.py", filepath.Join(root, "work", "sneaky.py")); err != nil {
		t.Fatal(err)
	}

	execEffect := func(effect string, payload map[string]any) map[string]any {
		t.Helper()
		rawPayload, err := json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := h.Execute(boundedTestContext(t), EffectRequest{
			Effect: effect, Scope: WorkspaceScope, Cost: 1,
		}, rawPayload)
		if err != nil {
			t.Fatalf("Execute(%s, %s): %v", effect, rawPayload, err)
		}
		var out map[string]any
		if err := json.Unmarshal(raw, &out); err != nil {
			t.Fatalf("unmarshal(%s): %v", raw, err)
		}
		return out
	}

	const wantRefusal = "refused: path is hidden by exec profile deny_read"

	// 1. ailang-read / ailang-write / ailang-edit / ailang-delete / ailang-check / ailang-verify
	dispatchesBefore := tool.dispatches(t)
	deniedOps := []struct {
		effect  string
		payload map[string]any
	}{
		{EffectWorkspaceRead, map[string]any{"op": "read", "path": "selfcheck/hidden.py"}},
		{EffectWorkspaceRead, map[string]any{"op": "read", "path": "SELFCHECK/hidden.py"}},
		{EffectWorkspaceRead, map[string]any{"op": "read", "path": "work/../selfcheck/hidden.py"}},
		{EffectWorkspaceRead, map[string]any{"op": "read", "path": ".harness/config.json"}},
		{EffectWorkspaceRead, map[string]any{"op": "read", "path": "work/notes.secret"}},
		{EffectWorkspaceRead, map[string]any{"op": "read", "path": "work/sneaky.py"}},
		{EffectWorkspaceWrite, map[string]any{"op": "write", "path": "selfcheck/hidden.py", "content": "x"}},
		{EffectWorkspaceWrite, map[string]any{"op": "edit", "path": ".harness/config.json", "old_text": "a", "new_text": "b"}},
		{EffectWorkspaceDelete, map[string]any{"op": "delete", "path": "selfcheck/hidden.py"}},
		{EffectAilangCheck, map[string]any{"op": "ai_check", "path": "selfcheck/hidden.py"}},
		{EffectAilangCheck, map[string]any{"op": "verify", "path": "selfcheck/hidden.py"}},
	}
	for _, tc := range deniedOps {
		out := execEffect(tc.effect, tc.payload)
		assertThreePartRefusal(t, out, wantRefusal)
	}
	if got := tool.dispatches(t); got != dispatchesBefore {
		t.Fatalf("denied ops spawned policy-tool %d times, want 0", got-dispatchesBefore)
	}

	// ailang-run refuses hidden paths before spawning.
	runEngines(t, func(t *testing.T, bytecode bool) {
		payload := `{"path":"selfcheck/hidden.py"}`
		if bytecode {
			payload = `{"path":"selfcheck/hidden.py","bytecode":true}`
		}
		before := tool.dispatches(t)
		_, err := h.Execute(boundedTestContext(t), EffectRequest{
			Effect: EffectAilangRun, Scope: WorkspaceScope, Cost: 1,
		}, []byte(payload))
		if got := tool.dispatches(t); got != before {
			t.Errorf("ailang-run on hidden path dispatched %d times, want 0", got-before)
		}
		var refusalErr *AilangToolRefusalError
		if !errors.As(err, &refusalErr) || refusalErr.Why != wantRefusal || !strings.Contains(refusalErr.Error(), wantRefusal) {
			t.Fatalf("ailang-run on hidden path err = %v, want %q", err, wantRefusal)
		}
	})

	// Non-hidden work/** paths still reach policy-tool normally.
	if out := execEffect(EffectWorkspaceRead, map[string]any{"op": "read", "path": "work/main.py"}); out["ok"] != true {
		t.Fatalf("read work/main.py = %v, want ok:true", out)
	}
	if out := execEffect(EffectWorkspaceWrite, map[string]any{"op": "write", "path": "work/main.py", "content": "ok"}); out["ok"] != true {
		t.Fatalf("write work/main.py = %v, want ok:true", out)
	}

	// 2. workspace-list omits hidden dirs/files and refuses direct hidden targets.
	listOut := execReadOp(t, h, map[string]any{"op": "list", "path": ".", "depth": 3})
	if listOut["ok"] != true {
		t.Fatalf("workspace-list '.' failed: %v", listOut)
	}
	rawEntries, _ := listOut["entries"].([]any)
	var listed []string
	for _, item := range rawEntries {
		m := item.(map[string]any)
		listed = append(listed, m["path"].(string))
	}
	for _, forbidden := range []string{"selfcheck", "selfcheck/hidden.py", ".harness", ".harness/config.json", "work/notes.secret"} {
		for _, got := range listed {
			if got == forbidden {
				t.Fatalf("workspace-list leaked hidden path %q (all: %v)", forbidden, listed)
			}
		}
	}
	foundWorkMain := false
	for _, got := range listed {
		if got == "work/main.py" {
			foundWorkMain = true
		}
	}
	if !foundWorkMain {
		t.Fatalf("workspace-list missing work/main.py (got: %v)", listed)
	}
	for _, hiddenTarget := range []string{"selfcheck", "selfcheck/hidden.py", ".harness", "work/notes.secret"} {
		out := execReadOp(t, h, map[string]any{"op": "list", "path": hiddenTarget})
		assertThreePartRefusal(t, out, wantRefusal)
	}
	// Even with allow_missing:true, hidden paths refuse rather than leaking existence.
	outMissing := execReadOp(t, h, map[string]any{"op": "list", "path": "selfcheck/nonexistent", "allow_missing": true})
	assertThreePartRefusal(t, outMissing, wantRefusal)

	// 3. workspace-search skips hidden dirs/files and refuses direct hidden targets.
	searchOut := execReadOp(t, h, map[string]any{"op": "search", "pattern": "SHARED_NEEDLE"})
	if searchOut["ok"] != true {
		t.Fatalf("workspace-search failed: %v", searchOut)
	}
	matches, _ := searchOut["matches"].([]any)
	if len(matches) != 1 {
		t.Fatalf("workspace-search got %d matches (%v), want 1 (work/main.py only)", len(matches), matches)
	}
	if gotPath := matches[0].(map[string]any)["path"]; gotPath != "work/main.py" {
		t.Fatalf("workspace-search matched %v, want work/main.py", gotPath)
	}
	for _, hiddenTarget := range []string{"selfcheck", "selfcheck/hidden.py", ".harness", "work/notes.secret"} {
		out := execReadOp(t, h, map[string]any{"op": "search", "pattern": "SHARED_NEEDLE", "path": hiddenTarget})
		assertThreePartRefusal(t, out, wantRefusal)
	}
}
