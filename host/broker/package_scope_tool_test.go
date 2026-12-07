package broker

// Generate testdata/package_scope_policy_write.json from the repo root with .plan-scratch present.
//	pin="$HOME/.pinned-ailang/v0.64.1/ailang"; fx="$(mktemp -d "$PWD/.plan-scratch/child.XXXXXX")"
//	mkdir -p "$fx/home" "$fx/wt/packages/san"
//	printf 'security_mode = "restricted"\nallowed_caps = ["FS", "IO"]\nfs_sandbox = "%s"\ntimeout_ms = 8000\nfs_deny_write = []\nentry = "main"\n\n[budgets]\nFS = 0\n' "$fx/wt/packages/san" > "$fx/policy.toml"
//	(cd "$fx/wt/packages/san" && printf '%s\n' '{"op":"write","path":"ok.ail","content":"X\n"}' | env -i HOME="$fx/home" TMPDIR="$fx" PATH=/usr/bin:/bin LANG=C LC_ALL=C "$pin" policy-tool --policy "$fx/policy.toml" > "$fx/write.json")
//	cp "$fx/write.json" host/broker/testdata/package_scope_policy_write.json

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPackageScopedFileOps(t *testing.T) {
	bin := toolBinary(t)
	ref := realBinRef(t, bin)
	const dir = "packages/san"
	const write = `{"op":"write","path":"packages/san/ok.ail","content":"X\n"}`
	const remove = `{"op":"delete","path":"packages/san/ok.ail"}`
	must := func(t *testing.T, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	observe := func(t *testing.T, path string) {
		t.Helper()
		before := mustRead(t, path)
		sum, size := sha256.Sum256(before), len(before)
		t.Cleanup(func() {
			after := mustRead(t, path)
			if len(after) != size || sha256.Sum256(after) != sum {
				t.Errorf("%s changed", path)
			}
		})
	}
	fixture := func(t *testing.T) (*packageScopeTool, string, string) {
		t.Helper()
		base, root := pinnedSandbox(t, "wt/"+dir, "sub/x.ail")
		wt := filepath.Join(base, "wt")
		mustWrite(t, filepath.Join(root, "ailang.toml"), "[package]\nname = \"test/san\"\nversion = \"0.1.0\"\nedition = \"1\"\n")
		mustWrite(t, filepath.Join(root, "sub/x.ail"), "XX\n")
		observe(t, filepath.Join(root, "sub/x.ail"))
		sibling := filepath.Join(wt, "packages/san-extra/x.ail")
		mustMkdir(t, filepath.Dir(sibling))
		mustWrite(t, sibling, "sibling\n")
		observe(t, sibling)
		parentID, _ := packageDirectoryIdentity(filepath.Dir(root))
		rootID, _ := packageDirectoryIdentity(root)
		launches, hook := filepath.Join(base, "launches"), filepath.Join(base, "tool")
		mustWrite(t, launches, "")
		// Count every invocation, including the constructor summary, before exec.
		must(t, os.WriteFile(hook, []byte("#!/bin/sh\nset -e\nprintf x >> "+shellQuote(launches)+"\nexec "+shellQuote(bin)+" \"$@\"\n"), 0o700))
		return &packageScopeTool{
			binding: packageScopePreflightInput{worktree: wt, moduleRoot: wt, scope: "package:" + dir, parentIdentity: parentID, rootIdentity: rootID},
			config:  AilangToolConfig{Bin: hook, BinRef: ref, PolicyPath: filepath.Join(base, "policy.toml"), CacheDir: filepath.Join(base, "cache")},
		}, root, launches
	}
	run := func(t *testing.T, s *packageScopeTool, effect, body string) []byte {
		t.Helper()
		raw, err := s.execute(boundedTestContext(t), effect, []byte(body))
		must(t, err)
		return raw
	}
	reply := func(t *testing.T, raw []byte, refusal string) {
		t.Helper()
		var got policyToolReply
		if err := json.Unmarshal(raw, &got); err != nil || got.Ok != (refusal == "") || !strings.Contains(got.Refused, refusal) {
			t.Fatalf("child reply %s, want ok=%v and refusal containing %q", raw, refusal == "", refusal)
		}
	}
	denied := func(t *testing.T, s *packageScopeTool, launches, effect, body string, scopeErr packageScopeRefusal, count int) {
		t.Helper()
		out, err := s.execute(boundedTestContext(t), effect, []byte(body))
		scope, _ := err.(packageScopeRefusal)
		if n := len(mustRead(t, launches)); n != count || err == nil || scope != scopeErr {
			t.Fatalf("request %s: output %s, err %v, launches %d, want refusal with scope reason %q and %d launches", body, out, err, n, string(scopeErr), count)
		}
	}
	requireAbsent := func(t *testing.T, path string) {
		t.Helper()
		if !absent(path) {
			t.Fatalf("%s should be absent", path)
		}
	}
	t.Run("frame", func(t *testing.T) {
		s, root, _ := fixture(t)
		raw := run(t, s, EffectWorkspaceWrite, write)
		requireAbsent(t, filepath.Join(root, "packages"))
		if want := mustRead(t, "testdata/package_scope_policy_write.json"); !bytes.Equal(raw, want) || string(mustRead(t, filepath.Join(root, "ok.ail"))) != "X\n" {
			t.Fatalf("scoped write reply %q, want %q and package content X", raw, want)
		}
		reply(t, run(t, s, EffectWorkspaceWrite, `{"op":"edit","path":"packages/san/ok.ail","old_text":"X","new_text":"Y"}`), "")
		target := filepath.Join(root, "ok.ail")
		if got := string(mustRead(t, target)); got != "Y\n" {
			t.Fatalf("edited content %q", got)
		}
		reply(t, run(t, s, EffectWorkspaceDelete, remove), "")
		requireAbsent(t, target)
	})
	t.Run("root", func(t *testing.T) {
		s, root, _ := fixture(t)
		reply(t, run(t, s, EffectWorkspaceWrite, write), "")
		requireAbsent(t, filepath.Join(s.binding.worktree, "ok.ail"))
		mustRead(t, filepath.Join(root, "ok.ail"))
	})
	t.Run("outside-and-empty", func(t *testing.T) {
		s, _, launches := fixture(t)
		for _, path := range []string{"ok.ail", "packages/san-extra/x.ail", dir, dir + "/"} {
			denied(t, s, launches, EffectWorkspaceDelete, fmt.Sprintf(`{"op":"delete","path":%q}`, path), packagePathPrefix, 0)
		}
	})
	t.Run("cached-then-changed", func(t *testing.T) {
		s, root, launches := fixture(t)
		reply(t, run(t, s, EffectWorkspaceWrite, write), "")
		mustWrite(t, filepath.Join(root, "sub/ailang.toml"), "[package]\n")
		denied(t, s, launches, EffectWorkspaceWrite, strings.Replace(write, "ok.ail", "sub/x.ail", 1), packageNestedBoundary, 2)
	})
	t.Run("wire-keys", func(t *testing.T) {
		s, _, launches := fixture(t)
		for _, fields := range []string{`"PATH":"packages/san/ok.ail"`, `"path":"packages/san/ok.ail"`, `"scope":"worktree"`, `"flags":{}`, `"unknown":true`} {
			denied(t, s, launches, EffectWorkspaceWrite, strings.TrimSuffix(write, "}")+","+fields+"}", "", 0)
		}
		denied(t, s, launches, EffectWorkspaceWrite, strings.Replace(write, `"path"`, `"PATH"`, 1), "", 0)
	})
	t.Run("wrong-operation", func(t *testing.T) {
		s, _, launches := fixture(t)
		denied(t, s, launches, EffectWorkspaceWrite, remove, "", 0)
	})
	t.Run("rebase", func(t *testing.T) {
		for _, pattern := range []string{dir + "/sub/**", "packages/**"} {
			s, _, _ := fixture(t)
			s.binding.protected = []string{pattern}
			if pattern == dir+"/sub/**" {
				reply(t, run(t, s, EffectWorkspaceWrite, write), "")
			}
			// Probe the rendered policy directly because preflight would veto this path.
			ctx := boundedTestContext(t)
			h, err := s.scopedHandler(ctx)
			must(t, err)
			raw, err := h.policyTool(ctx, []byte(`{"op":"write","path":"sub/x.ail","content":"changed"}`))
			must(t, err)
			reply(t, raw, "matches fs_deny_write")
		}
	})
	t.Run("child-reply", func(t *testing.T) {
		s, root, _ := fixture(t)
		alias := filepath.Join(root, "hard.ail")
		must(t, os.Link(filepath.Join(s.binding.worktree, "packages/san-extra/x.ail"), alias))
		observe(t, alias)
		reply(t, run(t, s, EffectWorkspaceWrite, strings.Replace(write, "ok.ail", "hard.ail", 1)), "more than one hard link")
		reply(t, run(t, s, EffectWorkspaceWrite, `{"op":"write","path":"packages/san/sub/x.ail","content":"`+strings.Repeat("x", (8<<20)+1)+`"}`), "transfer cap")
		reply(t, run(t, s, EffectWorkspaceWrite, `{"op":"edit","path":"packages/san/sub/x.ail","old_text":"X","new_text":"Y"}`), "occurs 2 times")
	})
}
