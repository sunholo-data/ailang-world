package coordinator

// Row 255 (design_docs/planned/w-exec-failure-carries-a-reason.md §5, TC): a
// handler's failure line reaches the caller's world block and the effect
// record, never the cause's text, and the committed output replays byte for
// byte from the record alone. Every live failed effect carries a bounded
// reason, while legacy records with an empty failure line still replay byte
// for byte.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/transitionreg"
)

func TestEffectFailureReasonReachesTheWorldBlockAndReplays(t *testing.T) {
	const line = "seed-cache: GOCACHE: timed out after 9s"
	runPlan := `{"plan":"world/effect-plan/v1","effects":[{"id":"e1","effect":"Ailang.Run","scope":"worktree","cost":1,"payload":{"path":"main.ail"}}],"finish":false,"result":null}`
	for _, tc := range []struct {
		name   string
		effect string
		plan   string
		err    error
		want   string
	}{
		{
			name:   "classified",
			effect: fxRead,
			plan:   readPlan(false),
			err: &broker.HandlerFailure{
				Class: broker.FailSeedCache, Detail: "GOCACHE: timed out after 9s",
				Err: errors.New("cp /Users/op/secret: boom"),
			},
			want: line,
		},
		{
			name:   "unclassified_readonly",
			effect: fxRead,
			plan:   readPlan(false),
			err:    errors.New("handler failed /Users/op/secret"),
			want:   "handler-error: Workspace.Read handler failed (read-only, safe to repeat)",
		},
		{
			name:   "readonly_deadline",
			effect: fxRead,
			plan:   readPlan(false),
			err:    context.DeadlineExceeded,
			want:   "time-budget-spent: Workspace.Read exceeded deadline (read-only, safe to repeat)",
		},
		{
			name:   "ailang_run_timeout",
			effect: broker.EffectAilangRun,
			plan:   runPlan,
			err:    fmt.Errorf("%w (stderr %q)", &broker.HandlerTimeoutError{Timeout: 10 * time.Second}, "/Users/op/secret"),
			want:   "time-budget-spent: Ailang.Run timed out after 10s (may have had side effects; verify state before repeating)",
		},
		{
			name:   "ailang_run_overflow",
			effect: broker.EffectAilangRun,
			plan:   runPlan,
			err:    fmt.Errorf("%w (stderr %q)", &broker.HandlerOutputOverflowError{Limit: 8 << 20}, "/Users/op/secret"),
			want:   "output-overflow: Ailang.Run output exceeded 8388608 bytes (may have had side effects; verify state before repeating)",
		},
		{
			name:   "ailang_run_tool_refusal",
			effect: broker.EffectAilangRun,
			plan:   runPlan,
			err:    &broker.AilangToolRefusalError{Effect: broker.EffectAilangRun, Why: "refused: path is hidden by exec profile deny_read"},
			want:   "tool-refusal: Ailang.Run refused (no side effects, safe to repeat after fixing input): refused: path is hidden by exec profile deny_read",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := transitionreg.EffectRequirement{Effect: tc.effect, Scope: fxScope, Cost: 1}
			r, _ := fxRig(t, false, req)
			h := &probe{delay: func(context.Context) error { return tc.err }}
			c := r.fxCoordinator(r.st, &phaseRunner{plan: tc.plan}, broker.Registry{tc.effect: h})
			grants := []broker.Capability{
				{Effect: fxRead, Scope: fxScope, ExpiresAt: 1000, Budget: 5},
				{Effect: tc.effect, Scope: fxScope, ExpiresAt: 1000, Budget: 5},
			}
			res, err := c.Dispatch(boundedTestContext(t), r.call("fx", "t1", grants))
			if err != nil {
				t.Fatalf("Dispatch: %v", err)
			}
			out := string(res.OutputBytes)
			if strings.Contains(out, "/Users/op/secret") {
				t.Fatalf("the cause's text reached the output: %s", out)
			}
			wantBytes := `"reason":"` + tc.want + `"`
			if !strings.Contains(out, wantBytes) {
				t.Fatalf("output %s lacks %s", out, wantBytes)
			}
			var parsed struct {
				World worldBlock `json:"world"`
			}
			if err := json.Unmarshal(res.OutputBytes, &parsed); err != nil {
				t.Fatalf("unmarshal output: %v", err)
			}
			if len(parsed.World.Effects) != 1 || parsed.World.Effects[0].Status != StatusFailed || parsed.World.Effects[0].Reason != tc.want {
				t.Fatalf("world block = %+v, want one failed effect with reason %q", parsed.World, tc.want)
			}
			rec := r.recordV2(res.RecordRef)
			if er := r.effectRecord(hashref.MustParse(rec.Effects[0])); !er.Failed || er.Failure != tc.want {
				t.Fatalf("effect record failure = %q, want %q", er.Failure, tc.want)
			}
			replayed, err := c.Replay(boundedTestContext(t), res.InvocationID, r.replayBinder())
			if err != nil || string(replayed) != out {
				t.Fatalf("replay = %s, %v\nwant     %s", replayed, err, out)
			}
		})
	}
}

func TestReplayLegacyEmptyFailureRecordInCoordinator(t *testing.T) {
	planJSON := []byte(readPlan(false))
	r, _ := fxRig(t, false)
	c := r.fxCoordinator(r.st, &phaseRunner{plan: string(planJSON)}, broker.Registry{})

	ctx := boundedTestContext(t)
	d := r.descs[0]
	input := []byte(`{}`)
	legacyRec := broker.EffectRecord{
		Effect: fxRead, Scope: fxScope, Cost: 1,
		BudgetBefore: 5, BudgetAfter: 4, Allowed: true, Failed: true,
		RequestRef: hashref.SumSHA256([]byte("legacy-request")),
		Failure:    "",
	}
	erPayload := broker.EncodeRecord(legacyRec)
	erObj := store.Object{
		Hash:          hashref.SumSHA256(erPayload),
		InterfaceHash: hashref.SumSHA256([]byte(broker.EffectRecordV1)),
		SemanticID:    broker.EffectRecordV1,
		Provenance:    "host/broker",
		Payload:       erPayload,
	}
	if err := r.st.PutObject(ctx, erObj); err != nil {
		t.Fatal(err)
	}
	planCanonical, err := transitionreg.CanonicalJSON(planJSON, maxPhaseOutputRaw)
	if err != nil {
		t.Fatal(err)
	}
	planRef := hashref.SumSHA256(planCanonical)
	outBytes := []byte(fmt.Sprintf(`{"world":{"effects":[{"id":"e1","record":%q,"status":"failed"}],"plan":%q}}`, erObj.Hash.String(), planRef.String()))
	res, err := c.commitEffectInvocation(ctx, SurfaceMCP, "legacy-inv-1", fxEp, d, input, outBytes, nil, planCanonical, hashref.HashRef{}, []hashref.HashRef{erObj.Hash}, now, nil)
	if err != nil {
		t.Fatalf("commitEffectInvocation: %v", err)
	}
	replayed, err := c.Replay(ctx, res.InvocationID, r.replayBinder())
	if err != nil || string(replayed) != string(outBytes) {
		t.Fatalf("legacy Replay = %s, %v\nwant            %s", replayed, err, outBytes)
	}
}
