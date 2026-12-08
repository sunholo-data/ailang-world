package daemon

import (
	"context"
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
	for _, name := range []string{"module-root", "reservation-recheck", "worker-and-lead", "no-process-handler",
		"scope-mismatch", "episode-root-changed", "unlinked-worktree", "nested-reservation"} {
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
			dirs := []string{"packages/a", "packages/b"}
			if name == "nested-reservation" {
				dirs = append(dirs, "packages/a/nested")
			}
			for _, dir := range dirs {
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
			checkLedger := func(g broker.Capability, handlers broker.Registry, want int) error {
				t.Helper()
				st, err := store.Open(f.db)
				ok(err)
				defer st.Close()
				s := broker.NewSession(st, ep, []broker.Capability{g}, handlers)
				_, ref, invokeErr := s.Invoke(ctx, broker.EffectRequest{Effect: g.Effect, Scope: g.Scope, Cost: 1}, nil)
				spend, err := st.EffectSpend(ctx, ep)
				ok(err)
				receipts, err := st.EpisodeEffectReceipts(ctx, ep, 2)
				ok(err)
				if len(spend) != want || len(receipts) != want || spend[store.EffectKey{Effect: g.Effect, Scope: g.Scope}] != int64(want) ||
					s.CapabilitySnapshot(0).Grants()[0].Budget != g.Budget-int64(want) {
					t.Fatalf("want %d durable intents and debits: spend=%v receipts=%+v", want, spend, receipts)
				}
				if want == 1 && (receipts[0].EffectOutcome == nil || receipts[0].EffectOutcome.Status != "failed" || ref.IsZero() || receipts[0].EffectOutcome.RecordRef != ref) {
					t.Fatalf("admitted refusal must retain its failed outcome: %+v", receipts[0])
				}
				return invokeErr
			}
			switch name {
			case "module-root":
				denied(call(reg, a, "packages/a/x.ail", "changed"), "module-root", 0)
				// Bridge the enabled broker ledger to the staged package handler while the selector is closed.
				handlers := broker.Registry{write: broker.HandlerFunc(func(_ context.Context, _ broker.EffectRequest, _ []byte) ([]byte, error) {
					return nil, call(reg, a, "packages/a/x.ail", "changed")
				})}
				denied(checkLedger(grant(lead), handlers, 1), "module-root", 0)
			case "scope-mismatch":
				denied(call(reg, b, "packages/a/x.ail", "escaped"), "scope-mismatch", 0)
			case "episode-root-changed":
				w.root = f.outside
				replacement := filepath.Join(w.root, ep)
				mkdirs(t, replacement)
				writeFile(t, filepath.Join(replacement, ".git"), "gitdir: fixture\n")
				denied(call(reg, a, "packages/a/x.ail", "escaped"), "worktree", 0)
			case "unlinked-worktree":
				ok(os.Remove(filepath.Join(wt, ".git")))
				denied(call(reg, a, "packages/a/x.ail", "escaped"), "worktree", 0)
			case "nested-reservation":
				path := "packages/a/nested/x.ail"
				denied(call(reg, a, path, "escaped"), "nested-package", 0)
				want[path] = "before"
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
				process := broker.Capability{Effect: broker.EffectWorkspaceExecLong, Scope: lead, Budget: 1, ExpiresAt: 2}
				if err := checkLedger(process, reg, 0); err == nil || err.Error() != fmt.Sprintf("broker: no handler registered for %q", process.Effect) {
					t.Fatalf("pre-dispatch refusal must report the missing handler: %v", err)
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
