package broker

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestAilangVerify(t *testing.T) {
	h, tool, l := newFakeToolHandler(t, "verify-ok")
	mustMkdir(t, filepath.Join(l.root, "src"), filepath.Join(l.root, "pkg"))
	mustWrite(t, filepath.Join(l.root, "src", "main.ail"), "module src/main\n")
	mustWrite(t, filepath.Join(l.root, "pkg", "ailang.toml"), "[package]\nname = \"pkg\"\n")

	execVerify := func(payload string) map[string]any {
		t.Helper()
		raw, err := h.Execute(boundedTestContext(t), EffectRequest{Effect: EffectAilangCheck, Scope: WorkspaceScope}, []byte(payload))
		if err != nil {
			t.Fatalf("Execute(%s): %v", payload, err)
		}
		var got map[string]any
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatal(err)
		}
		return got
	}

	// Default file verify.
	got := execVerify(`{"op":"verify","path":"src/main.ail"}`)
	if got["ok"] != true || got["exit_code"] != float64(0) || got["path"] != "src/main.ail" ||
		!strings.Contains(got["stdout"].(string), `"outcome":"verified"`) {
		t.Fatalf("verify file response = %v", got)
	}
	wantArgv := []string{"verify", "--json", "--timeout", "10s", "src/main.ail"}
	if argv := tool.argv(t); !reflect.DeepEqual(argv, wantArgv) {
		t.Fatalf("verify file argv = %v, want %v", argv, wantArgv)
	}

	// Options: timeout_s, strict, relax_modules.
	got = execVerify(`{"op":"verify","path":"src/main.ail","timeout_s":25,"strict":true,"relax_modules":true}`)
	if got["ok"] != true {
		t.Fatalf("verify options response = %v", got)
	}
	wantArgv = []string{"verify", "--json", "--timeout", "25s", "--strict", "--relax-modules", "src/main.ail"}
	if argv := tool.argv(t); !reflect.DeepEqual(argv, wantArgv) {
		t.Fatalf("verify options argv = %v, want %v", argv, wantArgv)
	}

	// Directory target uses --package.
	got = execVerify(`{"op":"verify","path":"pkg"}`)
	if got["ok"] != true || got["path"] != "pkg" {
		t.Fatalf("verify package dir response = %v", got)
	}
	wantArgv = []string{"verify", "--json", "--timeout", "10s", "--package", "pkg"}
	if argv := tool.argv(t); !reflect.DeepEqual(argv, wantArgv) {
		t.Fatalf("verify package dir argv = %v, want %v", argv, wantArgv)
	}

	// Non-zero exit code still returns structured JSON (not a Go error).
	tool.setMode(t, "verify-fail")
	got = execVerify(`{"op":"verify","path":"src/main.ail"}`)
	if got["ok"] != false || got["exit_code"] != float64(1) ||
		!strings.Contains(got["stdout"].(string), `"counterexample":1`) ||
		!strings.Contains(got["stderr"].(string), "z3 counterexample") {
		t.Fatalf("verify fail response = %v", got)
	}

	// Refusals: missing path, invalid options, unknown key, path escape, symlink escape.
	tool.setMode(t, "verify-ok")
	if err := os.Symlink(l.sibling, filepath.Join(l.root, "escape")); err != nil {
		t.Fatal(err)
	}
	before := tool.dispatches(t)
	for _, payload := range []string{
		`{"op":"verify"}`,
		`{"op":"verify","path":"src/main.ail","timeout_s":0}`,
		`{"op":"verify","path":"src/main.ail","timeout_s":61}`,
		`{"op":"verify","path":"src/main.ail","strict":"yes"}`,
		`{"op":"verify","path":"src/main.ail","relax_modules":1}`,
		`{"op":"verify","path":"src/main.ail","flags":{}}`,
		`{"op":"verify","path":"../escape.ail"}`,
		`{"op":"verify","path":"/etc/hosts"}`,
		`{"op":"verify","path":"-flag.ail"}`,
		`{"op":"verify","path":"escape"}`,
		`{"op":"verify","path":"missing.ail"}`,
	} {
		got = execVerify(payload)
		if got["ok"] != false || got["refused"] == nil {
			t.Fatalf("expected refusal for %s, got %v", payload, got)
		}
	}
	if tool.dispatches(t) != before {
		t.Fatalf("refused verify calls dispatched subprocess: before=%d after=%d", before, tool.dispatches(t))
	}

	// Wrong effect refuses op "verify".
	if _, err := h.Execute(boundedTestContext(t), EffectRequest{Effect: EffectWorkspaceRead, Scope: WorkspaceScope}, []byte(`{"op":"verify","path":"src/main.ail"}`)); err == nil {
		t.Fatal("expected Workspace.Read to refuse op verify")
	}
}
