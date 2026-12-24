package store

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"sync"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
)

func TestOnboardingWork(t *testing.T) {
	reqDraft := func(t *testing.T, k confirmCase, idx int, kind, name string, now int64) OnboardingActionRow {
		t.Helper()
		row, err := k.c.RequestOnboardingDraft(k.ctx, OnboardingRequest{
			ID: fmt.Sprintf("oa-%032x", idx), OperationID: fmt.Sprintf("%032x", idx),
			Kind: kind, Store: k.row.Store, DestinationID: approval.OnboardingFileID{Dev: 1, Ino: 2},
			Target: name, Input: []byte(`{"checkout":"/rig/app","project":"app"}`),
		}, now)
		if err != nil {
			t.Fatal(err)
		}
		return row
	}
	t.Run("cursor_and_isolation", func(t *testing.T) {
		k := newConfirmCase(t, approval.OnboardingProfilePropose)
		t.Cleanup(func() { _ = k.w.Close(); _ = k.c.Close() })
		confirmed := k.confirm(t)
		draft := reqDraft(t, k, 0x20, approval.OnboardingProfilePropose, "beta.proposed.json", 1005)
		_ = reqDraft(t, k, 0x10, approval.OnboardingProfilePropose, "old.proposed.json", 400)
		_ = reqDraft(t, k, 0x15, approval.OnboardingPresetCreate, "p1.json", 1005)
		reqOnly := reqDraft(t, k, 0x25, approval.OnboardingProfilePropose, "gamma.proposed.json", 1005)
		k.exec(t, fmt.Sprintf(`UPDATE onboarding_actions SET state='requested', envelope=x'7b7d', digest=zeroblob(32), challenge=zeroblob(32), artifact=x'0a' WHERE id='%s'`, reqOnly.ID))
		uncID, pcID := fmt.Sprintf("oa-%032x", 0x05), fmt.Sprintf("oa-%032x", 0x08)
		k.exec(t,
			fmt.Sprintf(`INSERT INTO onboarding_actions (id,operation_id,kind,store,dest_dev,dest_ino,basename,input,input_digest,created_at,expires_at,generation,state,envelope,digest,challenge,artifact,assertion,approved_by,confirmed_at,owner,owner_generation) VALUES ('%s','%032x','profile-propose','%s','1','2','stuck.proposed.json',x'7b7d',zeroblob(32),1005,1605,4,'uncertain',x'7b7d',zeroblob(32),zeroblob(32),x'0a',x'7b7d','mark',1006,'r1',1)`, uncID, 0x05, k.row.Store),
			fmt.Sprintf(`INSERT INTO onboarding_actions (id,operation_id,kind,store,dest_dev,dest_ino,basename,input,input_digest,created_at,expires_at,generation,state,envelope,digest,challenge,artifact,assertion,approved_by,confirmed_at) VALUES ('%s','%032x','preset-create','%s','1','2','p2.json',x'7b7d',zeroblob(32),1005,1605,2,'confirmed',x'7b7d',zeroblob(32),zeroblob(32),x'0a',x'7b7d','mark',1006)`, pcID, 0x08, k.row.Store))
		classByID := map[string]OnboardingWorkClass{confirmed.ID: OnboardingWorkConfirmed, uncID: OnboardingWorkObserve, draft.ID: OnboardingWorkDraft}
		want3 := []string{confirmed.ID, uncID, draft.ID}
		slices.Sort(want3)
		var cursor string
		var seen []string
		for range 6 {
			item, next, err := k.c.NextOnboardingProfileWork(k.ctx, k.row.Store, cursor, 1012)
			if err != nil || item.Class != classByID[item.Row.ID] {
				t.Fatalf("cursor=%q got=%+v err=%v", cursor, item, err)
			}
			cursor, seen = next, append(seen, item.Row.ID)
		}
		if want6 := append(append([]string(nil), want3...), want3...); !reflect.DeepEqual(seen, want6) {
			t.Fatalf("round-robin got %v, want %v", seen, want6)
		}
	})
	t.Run("fail_and_expire", func(t *testing.T) {
		k, owner, proof := claimedOnboarding(t, approval.OnboardingProfilePropose)
		t.Cleanup(func() { _ = k.w.Close(); _ = k.c.Close() })
		d := reqDraft(t, k, 0xaa, approval.OnboardingProfilePropose, "failme.proposed.json", 1000)
		if err := k.c.FailOnboarding(k.ctx, d.ID, d.Generation+1, OperatorOwner{}, 1005); !errors.Is(err, ErrOperatorConflict) {
			t.Fatalf("wrong generation accepted: %v", err)
		}
		if err := k.c.FailOnboarding(k.ctx, d.ID, d.Generation, OperatorOwner{}, 1005); err != nil {
			t.Fatal(err)
		}
		if f, err := k.c.ReadOnboardingAction(k.ctx, d.ID, 1005); err != nil || f.State != "failed" || f.Owner.Valid || f.TerminalAt.Int64 != 1005 || f.OperationID != d.OperationID {
			t.Fatalf("failed row mismatch: %+v (%v)", f, err)
		}
		if _, err := k.c.RequestOnboardingDraft(k.ctx, OnboardingRequest{ID: fmt.Sprintf("oa-%032x", 0xab), OperationID: d.OperationID, Kind: approval.OnboardingProfilePropose, Store: k.row.Store, DestinationID: approval.OnboardingFileID{Dev: 1, Ino: 2}, Target: "other.proposed.json", Input: []byte(`{"checkout":"/rig/x","project":"other"}`)}, 1006); !errors.Is(err, ErrOperatorConflict) {
			t.Fatalf("tombstone lost: %v", err)
		}
		_ = reqDraft(t, k, 0xac, approval.OnboardingProfilePropose, "failme.proposed.json", 1006)
		pd := reqDraft(t, k, 0xad, approval.OnboardingPresetCreate, "p.json", 1000)
		if err := k.c.FailOnboarding(k.ctx, pd.ID, pd.Generation, OperatorOwner{}, 1005); !errors.Is(err, ErrOperatorInput) {
			t.Fatalf("preset FailOnboarding = %v, want ErrOperatorInput", err)
		}
		if err := k.c.FailOnboarding(k.ctx, k.row.ID, k.row.Generation, OperatorOwner{Nonce: "foreign", Generation: owner.Generation}, 1012); !errors.Is(err, ErrOperatorRunner) {
			t.Fatalf("foreign owner FailOnboarding = %v", err)
		}
		if err := k.c.ExpireClaimedOnboarding(k.ctx, k.row.ID, k.row.Generation, k.row.ExpiresAt-1); !errors.Is(err, ErrOperatorConflict) {
			t.Fatalf("early ExpireClaimedOnboarding = %v", err)
		}
		if err := k.c.ExpireClaimedOnboarding(k.ctx, k.row.ID, k.row.Generation, k.row.ExpiresAt); err != nil {
			t.Fatal(err)
		}
		expRow, _, _ := k.stored(t, k.row.ExpiresAt)
		if expRow.State != "expired" || expRow.Owner.Valid || expRow.OwnerGeneration.Valid || expRow.TerminalAt.Int64 != k.row.ExpiresAt {
			t.Fatalf("expired claimed mismatch: %+v", expRow)
		}
		if err := k.c.ReserveOnboarding(k.ctx, OperatorCAS{ID: expRow.ID, Generation: expRow.Generation, Digest: k.cas().Digest}, k.beat(t, 1015), proof, 1015); !errors.Is(err, ErrOperatorConflict) {
			t.Fatalf("ReserveOnboarding after durable claim expiry = %v", err)
		}
	})
	t.Run("race_cancel_vs_reserve", func(t *testing.T) {
		for round := range 12 {
			k, owner, proof := claimedOnboarding(t, approval.OnboardingProfilePropose)
			cas, start := OperatorCAS{ID: k.row.ID, Generation: k.row.Generation, Digest: k.cas().Digest}, make(chan struct{})
			var wg sync.WaitGroup
			var cancelErr, reserveErr error
			wg.Add(2)
			go func() {
				defer wg.Done()
				<-start
				cancelErr = k.c.CancelClaimedOnboarding(k.ctx, cas.ID, cas.Generation, 1012)
			}()
			go func() {
				defer wg.Done()
				<-start
				reserveErr = k.w.ReserveOnboarding(k.ctx, cas, owner, proof, 1012)
			}()
			close(start)
			wg.Wait()
			after, _, _ := k.stored(t, 1012)
			var effects int
			_ = k.w.db.QueryRowContext(k.ctx, "SELECT count(*) FROM onboarding_effects WHERE action_id = ?", cas.ID).Scan(&effects)
			okCancel := cancelErr == nil && errors.Is(reserveErr, ErrOperatorConflict) && after.State == "cancelled" && !after.Owner.Valid && effects == 0
			okReserve := reserveErr == nil && errors.Is(cancelErr, ErrOperatorConflict) && after.State == "running" && after.Owner.Valid && effects == 1
			if !okCancel && !okReserve {
				t.Fatalf("round %d race bad: cancel=%v reserve=%v state=%s effects=%d", round, cancelErr, reserveErr, after.State, effects)
			}
			_ = k.w.Close()
			_ = k.c.Close()
		}
	})
}
