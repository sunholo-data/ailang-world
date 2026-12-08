package daemon

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
)

func TestPackageScopedDispatch(t *testing.T) {
	bin := realToolBin(t)
	const ep, write, lead = "ep1", broker.EffectWorkspaceWrite, broker.WorkspaceScope
	for _, name := range []string{"module-root", "reservation-recheck", "worker-and-lead", "no-process-handler"} {
		t.Run(name, func(t *testing.T) {
			ok := func(err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
			}
			f, ctx := newWSFixture(t), boundedTestContext(t)
			wt, hook, launches := filepath.Join(f.root, ep), filepath.Join(f.base, "tool"), filepath.Join(f.logDir, "launches")
			// The fixture's ws/EP1 is the same directory as ep1 on a case-insensitive
			// filesystem but a folded sibling on Linux, where the reservation's ancestor
			// walk rightly refuses it (entry-spelling). Drop it only when it is distinct.
			if lo, err := os.Lstat(wt); err != nil {
				t.Fatal(err)
			} else if up, err := os.Lstat(filepath.Join(f.root, "EP1")); err == nil && !os.SameFile(lo, up) {
				ok(os.Remove(filepath.Join(f.root, "EP1")))
			}
			quote := func(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'" }
			script := "#!/bin/sh\nset -e\nprintf x >> " + quote(launches) + "\nexec " + quote(bin) + " \"$@\"\n"
			ok(os.WriteFile(hook, []byte(script), 0o700))
			w := &workspaceTools{root: f.root, stateDir: f.stateDir, bin: hook, binRef: hashref.SumSHA256([]byte(script)), errLog: os.Stderr}
			d := &Daemon{workspace: w, credentialsPath: filepath.Join(f.stateDir, store.CredentialsFileName)}
			c, err := store.OpenCredentials(d.credentialsPath)
			ok(err)
			writeFile(t, filepath.Join(wt, ".git"), "gitdir: fixture\n")
			mkdirs(t, filepath.Join(wt, "packages"))
			grant := func(scope string) broker.Capability {
				return broker.Capability{Effect: write, Scope: scope, Budget: 1, ExpiresAt: 2}
			}
			for _, dir := range []string{"packages/a", "packages/b"} {
				r, err := broker.ReviewPackageReservation(wt, "package:"+dir, wt)
				ok(err)
				row, _, err := r.Create()
				ok(err)
				ok(c.MintSessionWithPackageReservation(ctx, store.SessionRow{CredentialID: dir, EpisodeID: ep, ExpiresAt: 2}, row))
				writeFile(t, filepath.Join(wt, dir, "x.ail"), "before")
			}
			ok(c.Close())
			if name == "module-root" {
				w.moduleRoot = "packages/a"
			}
			a, b := grant("package:packages/a"), grant("package:packages/b")
			reg := d.packageRegistry(ep, []broker.Capability{a})
			call := func(reg broker.Registry, g broker.Capability, path, content string) error {
				body := []byte(fmt.Sprintf(`{"op":"write","path":%q,"content":%q}`, path, content))
				_, err := reg[write].Execute(ctx, broker.EffectRequest{Effect: write, Scope: g.Scope, Cost: 1}, body)
				return err
			}
			want := map[string]string{"packages/a/x.ail": "before", "packages/b/x.ail": "before", "data.txt": "hello from ep1\n"}
			denied := func(err error, reason string, count int) {
				t.Helper()
				var f *broker.HandlerFailure
				if got := countLines(t, launches); !errors.As(err, &f) || f.Class != broker.FailPackageScopeDenied || f.Detail != reason || got != count {
					t.Fatalf("mutation refusal = %v, launches = %d, want scoped refusal %q and %d launches", err, got, reason, count)
				}
			}
			switch name {
			case "module-root":
				denied(call(reg, a, "packages/a/x.ail", "changed"), "module-root", 0)
			case "reservation-recheck":
				ok(call(reg, a, "packages/a/x.ail", "first"))
				setVersion(t, d.credentialsPath, "UPDATE package_reservations SET root_ino = '0' WHERE scope = 'package:packages/a'")
				denied(call(reg, a, "packages/a/x.ail", "changed"), "root-identity", 2)
				setVersion(t, d.credentialsPath, "DELETE FROM package_reservations WHERE scope = 'package:packages/a'")
				denied(call(reg, a, "packages/a/x.ail", "changed"), "reservation-missing", 2)
				want["packages/a/x.ail"] = "first"
			case "worker-and-lead":
				denied(call(reg, a, "packages/b/x.ail", "escaped"), "path-prefix", 0)
				out := protectedCall(t, ctx, reg[broker.EffectWorkspaceRead], broker.EffectWorkspaceRead, map[string]string{"op": "read", "path": "packages/b/x.ail"})
				if !strings.Contains(string(out), `"content":"before"`) {
					t.Fatalf("worker sibling read = %s", out)
				}
				ok(call(reg, a, "packages/a/x.ail", "worker A"))
				ok(call(d.packageRegistry(ep, []broker.Capability{b}), b, "packages/b/x.ail", "worker B"))
				ok(call(w.registry(ep), grant(lead), "data.txt", "lead"))
				for _, dir := range []string{"policies", "cache"} {
					entries, err := os.ReadDir(filepath.Join(f.stateDir, dir))
					if err != nil || len(entries) != 3 {
						t.Fatalf("want distinct lead and worker %s, got %v, %v", dir, entries, err)
					}
				}
				want["packages/a/x.ail"], want["packages/b/x.ail"], want["data.txt"] = "worker A", "worker B", "lead"
			case "no-process-handler":
				if strings.Join(registryNames(reg), ",") != "Ailang.Discover,Workspace.Delete,Workspace.Read,Workspace.Write" || countLines(t, launches) != 0 {
					t.Fatalf("worker registry exposed process or collect handlers, or launched: %v", registryNames(reg))
				}
			}
			for path, content := range want {
				if got := string(protectedRead(t, filepath.Join(wt, path))); got != content {
					t.Fatalf("%s bytes = %q, want %q", path, got, content)
				}
			}
		})
	}
}
