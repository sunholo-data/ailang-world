package broker

// Generate testdata/package_scope_policy_write.json from the repo root with .plan-scratch present.
//	pin="$HOME/.pinned-ailang/v1.0.0-rc.5/ailang"; fx="$(mktemp -d "$PWD/.plan-scratch/child.XXXXXX")"
//	mkdir -p "$fx/home" "$fx/wt/packages/san"
//	printf 'security_mode = "restricted"\nallowed_caps = ["FS", "IO"]\nfs_sandbox = "%s"\ntimeout_ms = 8000\nfs_deny_write = []\nentry = "main"\n\n[budgets]\nFS = 0\n' "$fx/wt/packages/san" > "$fx/policy.toml"
//	(cd "$fx/wt/packages/san" && printf '%s\n' '{"op":"write","path":"ok.ail","content":"X\n"}' | env -i HOME="$fx/home" TMPDIR="$fx" PATH=/usr/bin:/bin LANG=C LC_ALL=C "$pin" policy-tool --policy "$fx/policy.toml" > "$fx/write.json")
//	cp "$fx/write.json" host/broker/testdata/package_scope_policy_write.json

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/store"
)

func trackPackageToolLaunches(t *testing.T, base, bin string) (hook, launches string) {
	t.Helper()
	hook, launches = filepath.Join(base, "tool"), filepath.Join(base, "launches")
	mustWrite(t, launches, "")
	// Count every invocation, including the constructor summary, before exec.
	if err := os.WriteFile(hook, []byte("#!/bin/sh\nset -e\nprintf x >> "+shellQuote(launches)+"\nexec "+shellQuote(bin)+" \"$@\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	return hook, launches
}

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
		hook, launches := trackPackageToolLaunches(t, base, bin)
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
	t.Run("first-write-with-missing-suffix", func(t *testing.T) {
		base, wt := pinnedSandbox(t, "wt", "packages/placeholder")
		root := filepath.Join(wt, dir)
		requireAbsent(t, root)
		review, err := ReviewPackageReservation(wt, "package:"+dir, wt)
		must(t, err)
		row, cleanup, err := review.Create()
		must(t, err)
		if cleanup == nil {
			t.Fatal("reservation did not create a fresh leaf")
		}
		requireAbsent(t, filepath.Join(root, "src"))
		hook, launches := trackPackageToolLaunches(t, base, bin)
		s := &packageScopeTool{
			binding: packageScopePreflightInput{worktree: wt, moduleRoot: wt, scope: row.Scope,
				parentIdentity: packageFileIdentity{row.ParentDev, row.ParentIno}, rootIdentity: packageFileIdentity{row.RootDev, row.RootIno}},
			config: AilangToolConfig{Bin: hook, BinRef: ref, PolicyPath: filepath.Join(base, "policy.toml"), CacheDir: filepath.Join(base, "cache")},
		}
		raw, err := s.execute(boundedTestContext(t), EffectWorkspaceWrite, []byte(strings.Replace(write, "ok.ail", "src/x.ail", 1)))
		if err != nil {
			t.Fatalf("first Write to src/x.ail in a fresh reservation failed: %v", err)
		}
		reply(t, raw, "")
		requireAbsent(t, filepath.Join(root, "packages"))
		requireAbsent(t, filepath.Join(wt, "src"))
		for _, path := range []string{filepath.Join(root, "src"), filepath.Join(root, "src/x.ail")} {
			entries, err := os.ReadDir(filepath.Dir(path))
			must(t, err)
			if len(entries) != 1 || entries[0].Name() != filepath.Base(path) {
				t.Fatalf("first Write should add only %s to its parent, got %v", filepath.Base(path), entries)
			}
		}
		if got, n := string(mustRead(t, filepath.Join(root, "src/x.ail"))), len(mustRead(t, launches)); got != "X\n" || n != 2 {
			t.Fatalf("first Write left content %q and %d launches, want X and exactly one summary and Write", got, n)
		}
	})
	t.Run("typed-refusal", func(t *testing.T) {
		s, root, launches := fixture(t)
		s.binding.protected = []string{dir + "/sub/**", dir + "/missing/**"}
		ctx, st := boundedTestContext(t), openTestStore(t)
		effect, scope := EffectWorkspaceWrite, s.binding.scope
		const episode = "scope-denied"
		session := NewSession(st, episode, []Capability{{effect, scope, 20, 2}}, Registry{effect: s})
		target := filepath.Join(root, "sub/x.ail")
		before, err := os.Lstat(target)
		must(t, err)
		out, recordRef, err := session.invokeResolved(ctx, EffectRequest{effect, scope, 1, 10}, []byte(strings.Replace(write, "ok.ail", "sub/x.ail", 1)))
		obj, found, readErr := st.GetObject(ctx, recordRef)
		rec, decodeErr := DecodeRecord(obj.Payload)
		const want = "PackageScopeDenied: protected-path"
		var failed *EffectFailedError
		if !errors.As(err, &failed) || failed.Reason != want || !errors.Is(err, packageProtectedPath) ||
			readErr != nil || !found || decodeErr != nil || !rec.Allowed || !rec.Failed || rec.Failure != want || out != nil {
			t.Fatalf("scoped refusal must record %q: record=%+v, decode=%v, read=%v, invoke=%v", want, rec, decodeErr, readErr, err)
		}
		spend, err := st.EffectSpend(ctx, episode)
		if err != nil || len(spend) != 1 || spend[store.EffectKey{Effect: effect, Scope: scope}] != 1 || rec.BudgetBefore != 2 || rec.BudgetAfter != 1 {
			t.Fatalf("scoped refusal must keep one debit: spend=%v, record=%+v, err=%v", spend, rec, err)
		}
		denied(t, s, launches, effect, strings.Replace(write, "ok.ail", "missing/deep/x.ail", 1), packageProtectedPath, 0)
		requireAbsent(t, filepath.Join(root, "missing"))
		after, err := os.Lstat(target)
		if err != nil || !os.SameFile(before, after) || string(mustRead(t, target)) != "XX\n" {
			t.Fatalf("typed refusal changed the protected file: %v", err)
		}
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
	t.Run("delete-final-symlink", func(t *testing.T) {
		s, root, launches := fixture(t)
		target, link := filepath.Join(root, "ok.ail"), filepath.Join(root, "link.ail")
		mustWrite(t, target, "keep\n")
		must(t, os.Symlink("ok.ail", link))
		denied(t, s, launches, EffectWorkspaceDelete, strings.Replace(remove, "ok.ail", "link.ail", 1), packageSymlink, 0)
		got, err := os.Readlink(link)
		if err != nil || got != "ok.ail" || string(mustRead(t, target)) != "keep\n" {
			t.Fatalf("refusal must preserve both link and target: link=%q, err=%v", got, err)
		}
		control := filepath.Join(root, "regular.ail")
		mustWrite(t, control, "delete\n")
		reply(t, run(t, s, EffectWorkspaceDelete, strings.Replace(remove, "ok.ail", "regular.ail", 1)), "")
		requireAbsent(t, control)
		if n := len(mustRead(t, launches)); n != 2 {
			t.Fatalf("regular Delete launched %d children, want summary and Delete", n)
		}
	})
	t.Run("delete-final-directory", func(t *testing.T) {
		s, root, launches := fixture(t)
		target := filepath.Join(root, "sub")
		before, err := os.Stat(target)
		must(t, err)
		denied(t, s, launches, EffectWorkspaceDelete, strings.Replace(remove, "ok.ail", "sub", 1), packageUnverifiedPath, 0)
		after, err := os.Lstat(target)
		if err != nil || !after.IsDir() || !os.SameFile(before, after) || string(mustRead(t, filepath.Join(target, "x.ail"))) != "XX\n" {
			t.Fatalf("refusal changed the final directory or its sentinel: %v", err)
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
		s, root, launches := fixture(t)
		alias := filepath.Join(root, "hard.ail")
		must(t, os.Link(filepath.Join(s.binding.worktree, "packages/san-extra/x.ail"), alias))
		observe(t, alias)
		reply(t, run(t, s, EffectWorkspaceWrite, strings.Replace(write, "ok.ail", "hard.ail", 1)), "more than one hard link")
		reply(t, run(t, s, EffectWorkspaceWrite, `{"op":"write","path":"packages/san/sub/x.ail","content":"`+strings.Repeat("x", (8<<20)+1)+`"}`), "transfer cap")
		reply(t, run(t, s, EffectWorkspaceWrite, `{"op":"edit","path":"packages/san/sub/x.ail","old_text":"X","new_text":"Y"}`), "occurs 2 times")
		out, err := s.Execute(boundedTestContext(t), EffectRequest{Effect: EffectWorkspaceWrite}, []byte(strings.Replace(write, "ok.ail", "hard.ail", 1)))
		var classified *HandlerFailure
		if out != nil || !errors.As(err, &classified) || classified.Line() != "PackageScopeDenied: child-refused" || len(mustRead(t, launches)) != 5 {
			t.Fatalf("child filesystem refusal = %q, %v, launches %q, want fixed reason after child execution", out, err, mustRead(t, launches))
		}
		req := EffectRequest{Effect: EffectWorkspaceWrite, Scope: s.binding.scope}
		mustWrite(t, s.config.Bin, "#!/bin/sh\nprintf '%s' '{\"ok\":false}'\n")
		out, err = s.Execute(boundedTestContext(t), req, []byte(write))
		if out != nil || err == nil || err.Error() != "broker: malformed scoped policy-tool reply" || errors.As(err, &classified) {
			t.Fatalf("malformed child reply = %q, %v, want a distinct reply error", out, err)
		}
		must(t, os.Chmod(s.config.Bin, 0o600))
		out, err = s.Execute(boundedTestContext(t), req, []byte(write))
		if out != nil || !errors.Is(err, os.ErrPermission) || errors.As(err, &classified) {
			t.Fatalf("child launch failure = %q, %v, want a distinct launch error", out, err)
		}
		requireAbsent(t, filepath.Join(root, "ok.ail"))
	})
	stage := func(t *testing.T, s *StagedPackageFileTool, in packageScopePreflightInput, body string) ([]byte, error) {
		t.Helper()
		row := store.PackageReservation{Scope: in.scope, ParentDev: in.parentIdentity.dev, ParentIno: in.parentIdentity.ino,
			RootDev: in.rootIdentity.dev, RootIno: in.rootIdentity.ino}
		return s.Execute(boundedTestContext(t), EffectRequest{Effect: EffectWorkspaceWrite, Scope: row.Scope}, []byte(body),
			in.worktree, in.moduleRoot, row, in.reservedSubroots, in.protected)
	}
	for _, row := range []struct{ name, reply string }{
		{"reply-ok-with-refused", `{"ok":true,"refused":"denied"}`},
		{"reply-refusal-with-extra-key", `{"ok":false,"refused":"denied","extra":true}`},
	} {
		t.Run(row.name, func(t *testing.T) {
			s, root, _ := fixture(t)
			ctx := boundedTestContext(t)
			_, err := s.scopedHandler(ctx)
			must(t, err)
			mustWrite(t, s.config.Bin, "#!/bin/sh\nprintf '%s' "+shellQuote(row.reply)+"\n")
			staged := &StagedPackageFileTool{Config: s.config, handler: s.handler}
			out, err := stage(t, staged, s.binding, write)
			if out != nil || err == nil || err.Error() != "broker: malformed scoped policy-tool reply" {
				t.Fatalf("contradictory or extended child reply must be malformed: out=%q err=%v", out, err)
			}
			requireAbsent(t, filepath.Join(root, "ok.ail"))
		})
	}
	t.Run("cache-binding-changed", func(t *testing.T) {
		s, _, launches := fixture(t)
		staged, in := &StagedPackageFileTool{Config: s.config}, s.binding
		raw, err := stage(t, staged, in, write)
		must(t, err)
		reply(t, raw, "")
		first := staged.handler
		in.protected = []string{dir + "/sub/**"}
		raw, err = stage(t, staged, in, write)
		must(t, err)
		reply(t, raw, "")
		second := staged.handler
		if second == first || len(second.protected) != 1 || second.protected[0] != "sub/**" {
			t.Errorf("changed protected set must rebuild the handler: protected=%q", second.protected)
		}
		other := filepath.Join(in.worktree, "packages/san-extra")
		in.scope, in.protected = "package:packages/san-extra", []string{"packages/san-extra/sub/**"}
		in.rootIdentity, _ = packageDirectoryIdentity(other)
		raw, err = stage(t, staged, in, strings.Replace(write, dir, "packages/san-extra", 1))
		must(t, err)
		reply(t, raw, "")
		if staged.handler == second || staged.handler.root != other || !bytes.Equal(mustRead(t, filepath.Join(other, "ok.ail")), []byte("X\n")) {
			t.Errorf("changed root must rebuild the handler and write under the new root: root=%q", staged.handler.root)
		}
		if n := len(mustRead(t, launches)); n != 6 {
			t.Errorf("expected three summaries and three writes, got %d launches", n)
		}
	})
}

func TestPackageScopedPolicyStateFence(t *testing.T) {
	// Same gate as the real-binary confinement matrix: CI does not install the
	// tool-role child, so the arm runs wherever WORLD_TOOL_AILANG_BIN is set.
	bin := toolBinary(t)
	ref := realBinRef(t, bin)
	const body = `{"op":"write","path":"packages/san/ok.ail","content":"X\n"}`
	fixture := func(t *testing.T) (*packageScopeTool, string, string) {
		t.Helper()
		base, root := pinnedSandbox(t, "wt/packages/san", "ok.ail")
		wt := filepath.Join(base, "wt")
		parentID, _ := packageDirectoryIdentity(filepath.Dir(root))
		rootID, _ := packageDirectoryIdentity(root)
		hook, launches := trackPackageToolLaunches(t, base, bin)
		return &packageScopeTool{
			binding: packageScopePreflightInput{worktree: wt, moduleRoot: wt, scope: "package:packages/san", parentIdentity: parentID, rootIdentity: rootID},
			config:  AilangToolConfig{Bin: hook, BinRef: ref, PolicyPath: filepath.Join(base, "policy.toml"), CacheDir: filepath.Join(base, "cache")},
		}, filepath.Join(root, "ok.ail"), launches
	}
	for _, field := range []string{"policy", "cache"} {
		t.Run(field, func(t *testing.T) {
			for _, position := range []string{"lexical", "symlink-resolved"} {
				t.Run(position, func(t *testing.T) {
					s, target, launches := fixture(t)
					state := filepath.Join(s.binding.worktree, "state")
					mustMkdir(t, state)
					parent := state
					if position == "symlink-resolved" {
						parent = filepath.Join(filepath.Dir(s.config.PolicyPath), "alias")
						if err := os.Symlink(state, parent); err != nil {
							t.Fatal(err)
						}
					}
					unsafePath := filepath.Join(parent, field)
					if field == "policy" {
						s.config.PolicyPath = unsafePath
					} else {
						s.config.CacheDir = unsafePath
					}
					raw, err := s.execute(boundedTestContext(t), EffectWorkspaceWrite, []byte(body))
					var refusal *PolicyInsideWorkspaceError
					if !errors.As(err, &refusal) || refusal.Path != unsafePath || refusal.Root != s.binding.worktree ||
						raw != nil || len(mustRead(t, launches)) != 0 {
						t.Errorf("%s fence must refuse before any child launch: reply=%q err=%v launches=%q", field, raw, err, mustRead(t, launches))
					}
					if resolved, err := filepath.EvalSymlinks(parent); err != nil || resolved != state {
						t.Errorf("denied %s changed the state directory: resolved=%q err=%v", field, resolved, err)
					}
					for _, path := range []string{s.config.PolicyPath, s.config.CacheDir, target} {
						if !absent(path) {
							t.Errorf("denied %s created state at %s", field, path)
						}
					}
				})
			}
		})
	}
	for _, name := range []string{"fresh", "replaces-permissive"} {
		t.Run(name, func(t *testing.T) {
			s, target, launches := fixture(t)
			if name == "replaces-permissive" {
				mustWrite(t, s.config.PolicyPath, "old permissive policy\n")
				if err := os.Chmod(s.config.PolicyPath, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			raw, err := s.execute(boundedTestContext(t), EffectWorkspaceWrite, []byte(body))
			var reply policyToolReply
			if err != nil || json.Unmarshal(raw, &reply) != nil || !reply.Ok ||
				len(mustRead(t, launches)) != 2 || string(mustRead(t, target)) != "X\n" {
				t.Fatalf("scoped write must launch summary and Write successfully: reply=%s, err=%v", raw, err)
			}
			info, err := os.Lstat(s.config.PolicyPath)
			if err != nil {
				t.Fatal(err)
			}
			if info.Mode() != 0o600 {
				t.Fatalf("policy mode = %04o, want 0600", info.Mode())
			}
		})
	}
}
