package broker

import "testing"

func TestPackageScopedReplayBrokerGuards(t *testing.T) {
	for _, arm := range []struct {
		name, selector, want string
		mode                 Mode
	}{
		{"live-session", worktreeFileScope, "broker: file selector replay requires an archive reader and replay session", Live},
		{"legacy-record", "", (&ReplayGapError{Why: "invalid selector effect record"}).Error(), Replay},
	} {
		t.Run(arm.name, func(t *testing.T) {
			st, ctx := openTestStore(t), boundedTestContext(t)
			req := EffectRequest{EffectWorkspaceWrite, WorkspaceScope, 1, 10}
			in := requestObject(req, nil)
			rec := EffectRecord{Effect: req.Effect, Scope: req.Scope, Cost: 1, BudgetBefore: 2, BudgetAfter: 1,
				Allowed: true, Failed: true, RequestRef: in.Hash, Selector: arm.selector}
			if err := st.PutObject(ctx, in); err != nil {
				t.Fatal(err)
			}
			s := newSession(st, arm.name, []Capability{ReplayGrant(rec, req.Now)}, nil, arm.mode, nil)
			ref, err := s.putRecord(ctx, rec)
			if err != nil {
				t.Fatal(err)
			}
			s.replay = append(s.replay, ref)
			out, got, err := (&BoundInvoker{s: s, declared: []Requirement{{req.Effect, req.Scope, req.Cost}}}).ReplayFileSelector(ctx, req, nil, st.GetObject)
			if err == nil || err.Error() != arm.want || out != nil || !got.IsZero() || s.next != 0 || s.epoch != 0 || s.grants[0].Budget != 2 {
				t.Fatalf("selector replay must refuse without consuming or debiting: out=%q ref=%s err=%v next=%d epoch=%d budget=%d", out, got, err, s.next, s.epoch, s.grants[0].Budget)
			}
		})
	}
}
