package broker

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
)

func TestPackageScopedLedger(t *testing.T) {
	const dir, path, effect = "packages/san", "packages/san/x.ail", EffectWorkspaceWrite
	const write = `{"content":"new","op":"write","path":"packages/san/x.ail"}`
	for _, arm := range []struct {
		name, scope, payload, remainder, reason string
		budget, launches                        int
		failed                                  bool
	}{
		{"intent-and-original-request", "package:" + dir, write, "x.ail", "", 2, 2, false},
		{"refused-with-debit", "package:" + dir, write, "", "PackageScopeDenied: protected-path", 2, 0, true},
		{"child-refused", "package:" + dir, `{"new_text":"Y","old_text":"X","op":"edit","path":"packages/san/x.ail"}`, "x.ail", "PackageScopeDenied: child-refused", 2, 2, true},
		{"metadata-rejected", "package:" + dir, strings.Replace(write, "{", `{"resolvedRemainder":"spoof","failure":"spoof",`, 1), "", "handler-error: Workspace.Write handler failed (may have had side effects; verify state before repeating)", 2, 0, true},
		{"lead", WorkspaceScope, write, path, "", 2, 0, false},
		{"legacy", WorkspaceScope, write, "", "", 2, 0, false},
		{"budget-denied", WorkspaceScope, write, "", "", 0, 0, false},
	} {
		t.Run(arm.name, func(t *testing.T) {
			ctx, st := boundedTestContext(t), openTestStore(t)
			base, wt := pinnedSandbox(t, "wt", path)
			target := filepath.Join(wt, path)
			mustWrite(t, target, "XX")
			before, err := os.Lstat(target)
			if err != nil {
				t.Fatal(err)
			}
			var tool Handler
			var launches string
			wantResult := []byte(`{"ok":true}`)
			req := EffectRequest{effect, arm.scope, 1, 10}
			if arm.scope == WorkspaceScope {
				tool = HandlerFunc(func(_ context.Context, got EffectRequest, body []byte) ([]byte, error) {
					if got != req || string(body) != write {
						t.Fatalf("lead handler frame = %+v, %q", got, body)
					}
					return wantResult, nil
				})
			} else {
				bin := toolBinary(t)
				hook, log := trackPackageToolLaunches(t, base, bin)
				launches = log
				root := filepath.Dir(target)
				rootID, _ := packageDirectoryIdentity(root)
				parentID, _ := packageDirectoryIdentity(filepath.Dir(root))
				row := store.PackageReservation{Scope: arm.scope, ParentDev: parentID.dev, ParentIno: parentID.ino, RootDev: rootID.dev, RootIno: rootID.ino}
				var protected []string
				if arm.name == "refused-with-debit" {
					protected = []string{filepath.Base(path)}
				}
				staged := &StagedPackageFileTool{Config: AilangToolConfig{Bin: hook, BinRef: realBinRef(t, bin),
					PolicyPath: filepath.Join(base, "policy.toml"), CacheDir: filepath.Join(base, "cache")}}
				tool = HandlerFunc(func(ctx context.Context, req EffectRequest, body []byte) ([]byte, error) {
					return staged.Execute(ctx, req, body, wt, wt, row, nil, protected)
				})
				wantResult = mustRead(t, "testdata/package_scope_policy_write.json")
			}
			handler := HandlerFunc(func(ctx context.Context, req EffectRequest, body []byte) ([]byte, error) {
				rows, err := st.EpisodeEffectReceipts(ctx, arm.name, 10)
				if err != nil || len(rows) != 1 || rows[0].EffectOutcome != nil || rows[0].EffectIntent == nil || rows[0].EffectIntent.Cost != 1 {
					t.Fatalf("handler entry needs one durable pending intent of cost one: %+v, %v", rows, err)
				}
				return tool.Execute(ctx, req, body)
			})
			s := NewSession(st, arm.name, []Capability{{effect, arm.scope, 20, int64(arm.budget)}}, Registry{effect: handler})
			bound, err := s.Bind(Manifest{"ailang-write", Requirement{effect, worktreeFileScope, 0}, []Requirement{{effect, worktreeFileScope, 1}}})
			if err != nil {
				t.Fatal(err)
			}
			invoke, requestTuple := bound.requestFileSelector, EffectRequest{effect, worktreeFileScope, 1, 10}
			wantSelector := worktreeFileScope
			if arm.name == "legacy" {
				invoke, requestTuple = s.Invoke, req
				wantSelector = ""
			}
			out, ref, invokeErr := invoke(ctx, requestTuple, []byte(arm.payload))
			obj, found, readErr := st.GetObject(ctx, ref)
			rec, decodeErr := DecodeRecord(obj.Payload)
			if !found || readErr != nil || decodeErr != nil || rec.Scope != arm.scope || rec.Effect != effect || rec.Cost != 1 ||
				rec.Selector != wantSelector || rec.ResolvedRemainder != arm.remainder || !RecordConsistent(rec) {
				t.Fatalf("durable selector or resolved remainder mismatch: record=%+v, read=%v, decode=%v", rec, readErr, decodeErr)
			}
			wantRequest := fmt.Sprintf("15:Workspace.Write%d:%s1:10:%s", len(arm.scope), arm.scope, arm.payload)
			request, found, err := st.GetObject(ctx, rec.RequestRef)
			if err != nil || !found || request.SemanticID != EffectRequestV1 || string(request.Payload) != wantRequest ||
				rec.RequestRef != hashref.SumSHA256([]byte(wantRequest)) {
				t.Fatalf("stored request must hash original worktree payload: got %q (%s), want %q, err=%v", request.Payload, rec.RequestRef, wantRequest, err)
			}
			rows, err := st.EpisodeEffectReceipts(ctx, arm.name, 10)
			spend, spendErr := st.EffectSpend(ctx, arm.name)
			if arm.budget == 0 {
				var denied *DenialError
				if !errors.As(invokeErr, &denied) || rec.Denial != LabelDeniedBudget || len(rows) != 0 || err != nil || len(spend) != 0 || spendErr != nil {
					t.Fatalf("budget denial must preserve the ledger: record=%+v, receipts=%v, spend=%v, err=%v/%v/%v", rec, rows, spend, invokeErr, err, spendErr)
				}
				return
			}
			if spendErr != nil || len(spend) != 1 || spend[store.EffectKey{Effect: effect, Scope: arm.scope}] != 1 ||
				rec.BudgetBefore != 2 || rec.BudgetAfter != 1 || s.epoch != 1 || s.grants[0].Budget != 1 {
				t.Fatalf("expected one debit keyed to the concrete scope: spend=%v, record=%+v, err=%v", spend, rec, spendErr)
			}
			status := "succeeded"
			if arm.failed {
				status = "failed"
				var failed *EffectFailedError
				after, err := os.Lstat(target)
				if !errors.As(invokeErr, &failed) || failed.Reason != arm.reason || rec.Failure != arm.reason || !rec.Failed || out != nil ||
					err != nil || !os.SameFile(before, after) || string(mustRead(t, target)) != "XX" {
					t.Fatalf("failed mutation must record reason %q and preserve the source: record=%+v, out=%q, err=%v/%v", arm.reason, rec, out, invokeErr, err)
				}
				if arm.name == "metadata-rejected" && failed.Unwrap().Error() != "broker: unexpected fields for package write" {
					t.Fatalf("provenance keys must be rejected by the payload decoder: %v", failed.Unwrap())
				}
			} else if invokeErr != nil || string(out) != string(wantResult) || rec.ResultRef != hashref.SumSHA256(out) ||
				(arm.launches != 0 && string(mustRead(t, target)) != "new") {
				t.Fatalf("successful mutation result=%q, record=%+v, err=%v", out, rec, invokeErr)
			}
			if err != nil || len(rows) != 1 || rows[0].EffectOutcome == nil || rows[0].EffectIntent == nil ||
				rows[0].EffectOutcome.Status != status || rows[0].EffectOutcome.RecordRef != ref || rows[0].EffectIntent.RequestRef != rec.RequestRef ||
				rows[0].EffectIntent.LogicalTime != req.Now || rows[0].EffectIntent.Scope != arm.scope {
				t.Fatalf("expected one %s outcome for this request and record: %+v, %v", status, rows, err)
			}
			if launches != "" && len(mustRead(t, launches)) != arm.launches {
				t.Fatalf("expected %d child launches, got %q", arm.launches, mustRead(t, launches))
			}
		})
	}
}
