package execcheck

import (
	"reflect"
	"strings"
	"testing"
)

func TestWords(t *testing.T) {
	t.Run("unclosed", func(t *testing.T) {
		for _, script := range []string{"exec x/y 'unclosed", `exec x/y "unclosed`, "exec x/y # comment", "cat <<EOF\nx/y\nEOF"} {
			if paths, complete := words(".", []string{"sh", "-c", script}); complete || len(paths) != 0 {
				t.Errorf("paths %v complete=%v", paths, complete)
			}
			if got, complete := splitScript(script); complete || len(got) != 0 {
				t.Errorf("script %q: %v complete=%v", script, got, complete)
			}
		}
	})
	t.Run("lexer", func(t *testing.T) {
		script := "a '' \";\" 'a'\\''b' \"a\\q\" \"a\\\"b\" a\\ b\n|"
		want := []string{"a", "", ";", "a'b", "a\\q", "a\"b", "a b", "\x00\n", "\x00|"}
		if got, complete := splitScript(script); !complete || !reflect.DeepEqual(got, want) {
			t.Errorf("tokens %q complete=%v, want %q", got, complete, want)
		}
	})
	check := func(t *testing.T, root string, argv []string, want []word, complete bool) {
		t.Helper()
		got, ok := words(root, argv)
		if ok != complete || !reflect.DeepEqual(got, want) {
			t.Errorf("%q: words %+v complete=%v, want %+v complete=%v", argv, got, ok, want, complete)
		}
	}
	t.Run("compound", func(t *testing.T) {
		for _, script := range []string{
			"if [ -x .venv/bin/python ]; then .venv/bin/python; fi",
			"[[ -x a/b ]]", "then cd sub", "{ cd sub; a/b; }",
			"FOO=1 cd sub; a/b", "a/b; (( 1 + 1 ))", "env X=1 a/b",
			"command a/b", "source a/b", "! a/b",
			"pushd sub; a/b", "cd sub; popd; a/b",
		} {
			check(t, ".", []string{"sh", "-c", script}, nil, false)
		}
	})
	t.Run("dot", func(t *testing.T) {
		for _, argv := range [][]string{{"go", "vet", "./"}, {"ruff", "check", "./"}, {"gofmt", "-l", ".//"}} {
			check(t, ".", argv, nil, true)
			check(t, ".", []string{"sh", "-c", strings.Join(argv, " ")}, nil, true)
		}
		check(t, "backend", []string{"ls", "../"}, nil, true)
		check(t, ".", []string{"sh", "-c", "cd backend && ls ../"}, nil, true)
		check(t, ".", []string{"sh", "-c", "cd . && ls a/b"}, []word{{"a/b", false}}, true)
	})
	t.Run("dynamic-link", func(t *testing.T) {
		for _, script := range []string{`a/b; ln -s /abs/deps "$NAME"; node node_modules/x`, `ln -s /abs/deps "$NAME/../"; a/b`, `ln -s "$TARGET"; a/b`, "ln -s /abs/a /abs/b sub; sub/a/f", "ln -s -t sub /abs/a; sub/a/x", "ln -s --target-directory=sub /abs/a; sub/a/x"} {
			check(t, ".", []string{"sh", "-c", script}, nil, false)
		}
	})
	t.Run("absolute-command", func(t *testing.T) {
		check(t, ".", []string{"sh", "-c", "/bin/test -e ignored/path; /bin/ln -s /abs/deps node_modules; node node_modules/x"},
			[]word{{"/bin/test", false}, {"/bin/ln", false}, {"/abs/deps", false}, {"node_modules/x", true}}, true)
	})
	t.Run("shell-options", func(t *testing.T) {
		for _, argv := range [][]string{{"sh", "-lc", "exec a/b"}, {"/bin/bash", "-ec", "exec a/b"}, {"/bin/sh", "-e", "-c", "exec a/b"}, {"bash", "-o", "pipefail", "-c", "exec a/b"}} {
			var want []word
			if strings.HasPrefix(argv[0], "/") {
				want = []word{{argv[0], false}}
			}
			check(t, ".", argv, want, false)
		}
		check(t, ".", []string{"sh", "scripts/run"}, []word{{"scripts/run", false}}, true)
	})
	t.Run("redirects", func(t *testing.T) {
		linked := []word{{"/abs/deps", false}, {"node_modules/x", true}}
		for _, script := range []string{
			"ln -sfn /abs/deps node_modules 2>/dev/null || true; node node_modules/x",
			"[ -e node_modules ] || ln -s /abs/deps node_modules >/dev/null 2>&1; exec node node_modules/x",
			"ln -s /abs/deps node_modules>/dev/null; node node_modules/x > 'out/log' 2>> out/err < in/data",
			"ln -s /abs/deps node_modules &>/dev/null; node node_modules/x >| out/log",
		} {
			check(t, ".", []string{"sh", "-c", script}, linked, true)
		}
		check(t, ".", []string{"sh", "-c", "cd sub >/dev/null && a/b '>c/d' e2>out/log f/g"}, []word{{"sub/a/b", false}, {"sub/>c/d", false}, {"sub/f/g", false}}, true)
		check(t, ".", []string{"sh", "-c", "diff <(a/b) c/d"}, nil, false)
	})
	t.Run("paths-that-need-not-exist", func(t *testing.T) {
		for _, script := range []string{"find . -path ./node_modules -prune", "rm -rf node_modules/.cache", "mkdir -p out/x", "touch out/x", "echo 'see docs/x'", "printf '%s/n' a", "trap 'rm -rf a/b' EXIT"} {
			check(t, ".", []string{"sh", "-c", script + "; c/d"}, []word{{"c/d", false}}, true)
		}
	})
	t.Run("project-script-names", func(t *testing.T) {
		check(t, ".", []string{"sh", "-c", "script/test .venv/bin/python; tools/cd x; tools/ln -s a/b c; d/e"},
			[]word{{"script/test", false}, {".venv/bin/python", false}, {"tools/cd", false}, {"tools/ln", false}, {"a/b", false}, {"d/e", false}}, true)
	})
	t.Run("linked-names", func(t *testing.T) {
		check(t, ".", []string{"sh", "-c", `ln -s "$MAIN/node_modules" node_modules; node node_modules/x`}, []word{{"node_modules/x", true}}, true)
		check(t, ".", []string{"sh", "-c", "ln -s ../deps node_modules; node node_modules/x"}, []word{{"node_modules/x", true}}, true)
		check(t, ".", []string{"sh", "-c", "ln -s /abs/.venv .; .venv/bin/python"}, []word{{"/abs/.venv", false}, {".venv/bin/python", true}}, true)
		check(t, ".", []string{"sh", "-c", "ln -s /abs/.venv; .venv/bin/python"}, []word{{"/abs/.venv", false}, {".venv/bin/python", true}}, true)
		check(t, ".", []string{"sh", "-c", "ln -s /abs/.venv sub/; sub/.venv/bin/python"}, []word{{"/abs/.venv", false}, {"sub/.venv/bin/python", true}}, true)
	})
	t.Run("subshell", func(t *testing.T) {
		check(t, "backend", []string{"sh", "-c", "(cd sub && exec a/b); c/d"}, []word{{"backend/sub/a/b", false}, {"backend/c/d", false}}, true)
	})
	t.Run("dynamic-cd", func(t *testing.T) {
		for _, script := range []string{`cd "$DIR"; exec a/b; /bin/x`, "cd ../../outside; a/b; /bin/x"} {
			check(t, "backend", []string{"sh", "-c", script}, []word{{"/bin/x", false}}, false)
		}
	})
	t.Run("quoted", func(t *testing.T) {
		check(t, ".", []string{"sh", "-c", `exec '/abs/O'\''Brien lab/.venv/bin/python' -m pytest -q -p no:cacheprovider "$@"`, "pytest"}, []word{{"/abs/O'Brien lab/.venv/bin/python", false}}, true)
		check(t, ".", []string{"sh", "-c", `exec '/abs/O'\''Brien lab/.venv/bin/ruff' check "$@"`, "ruff"}, []word{{"/abs/O'Brien lab/.venv/bin/ruff", false}}, true)
		for _, tool := range []struct{ name, tail string }{{"vitest", "node_modules/vitest/vitest.mjs run"}, {"jest", "node_modules/jest/bin/jest.js"}} {
			script := `[ -e node_modules ] || ln -s '/abs/O'\''Brien lab/node_modules' node_modules; exec node ` + tool.tail + ` "$@"`
			entry := strings.Fields(tool.tail)[0]
			check(t, ".", []string{"sh", "-c", script, tool.name}, []word{{"/abs/O'Brien lab/node_modules", false}, {entry, true}}, true)
		}
		for _, option := range []string{"-sfn", "--symbolic", "-nfs"} {
			check(t, "backend", []string{"bash", "-c", `test -e ignored/path; [ -e also/ignored ] || ln ` + option + ` "/abs/node modules" node_modules; node node_modules node_modules/a node_modules2/a | exec 'x y/z' 'a;b/c' "$DIR/q" -x/y ../ok/file ../../escape ~/x a/b? a/* a:b/c a=b/c`, "dummy", "ignore/after"},
				[]word{{"/abs/node modules", false}, {"backend/node_modules/a", true}, {"backend/node_modules2/a", false}, {"backend/x y/z", false}, {"backend/a;b/c", false}, {"ok/file", false}}, true)
		}
		check(t, "backend", []string{"/abs/command:literal", "a/b", "space here/file", "-x/y", "$x/y", "../../escape"}, []word{{"/abs/command:literal", false}, {"backend/a/b", false}, {"backend/space here/file", false}}, true)
		check(t, ".", []string{"node", "node_modules/a"}, []word{{"node_modules/a", false}}, true)
	})
}
