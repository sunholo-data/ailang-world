package surface

import (
	"testing"
	"time"
)

func TestDeriveAgentStatePrecedenceAndBoundaries(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

	cases := []struct {
		name       string
		in         AgentStateInput
		wantState  AgentState
		wantReason BlockedReason
	}{
		{
			name: "blocked by open decision overrides working and live",
			in: AgentStateInput{
				BlockedReason: BlockedReasonDecision,
				SessionLive:   true,
				InFlight:      true,
				LastActivity:  now.Add(-time.Second),
				Now:           now,
			},
			wantState:  AgentBlocked,
			wantReason: BlockedReasonDecision,
		},
		{
			name: "blocked by pending approval even when session not yet live",
			in: AgentStateInput{
				BlockedReason: BlockedReasonApproval,
				SessionLive:   false,
				Now:           now,
			},
			wantState:  AgentBlocked,
			wantReason: BlockedReasonApproval,
		},
		{
			name: "blocked by pending finish confirmation",
			in: AgentStateInput{
				BlockedReason: BlockedReasonConfirmation,
				SessionLive:   true,
				Now:           now,
			},
			wantState:  AgentBlocked,
			wantReason: BlockedReasonConfirmation,
		},
		{
			name: "invalid blocked reason does not falsely block",
			in: AgentStateInput{
				BlockedReason: BlockedReason("terminal-prompt"),
				SessionLive:   true,
				Now:           now,
			},
			wantState:  AgentIdle,
			wantReason: "",
		},
		{
			name: "finished record produces done even while session still live",
			in: AgentStateInput{
				Finished:     true,
				SessionLive:  true,
				InFlight:     true,
				LastActivity: now,
				Now:          now,
			},
			wantState:  AgentDone,
			wantReason: "",
		},
		{
			name: "ended session without finish record is done",
			in: AgentStateInput{
				Finished:    false,
				SessionLive: false,
				Now:         now,
			},
			wantState:  AgentDone,
			wantReason: "",
		},
		{
			name: "in-flight call marks live episode working",
			in: AgentStateInput{
				SessionLive: true,
				InFlight:    true,
				Now:         now,
			},
			wantState:  AgentWorking,
			wantReason: "",
		},
		{
			name: "active ActivityUntil marks live episode working",
			in: AgentStateInput{
				SessionLive:   true,
				ActivityUntil: now.Add(time.Second),
				Now:           now,
			},
			wantState:  AgentWorking,
			wantReason: "",
		},
		{
			name: "expired ActivityUntil falls back to idle when no recent LastActivity",
			in: AgentStateInput{
				SessionLive:   true,
				ActivityUntil: now,
				Now:           now,
			},
			wantState:  AgentIdle,
			wantReason: "",
		},
		{
			name: "LastActivity exactly at WorkingWindow edge is working",
			in: AgentStateInput{
				SessionLive:  true,
				LastActivity: now.Add(-DefaultWorkingWindow),
				Now:          now,
			},
			wantState:  AgentWorking,
			wantReason: "",
		},
		{
			name: "LastActivity past WorkingWindow transitions to idle",
			in: AgentStateInput{
				SessionLive:  true,
				LastActivity: now.Add(-DefaultWorkingWindow - time.Second),
				Now:          now,
			},
			wantState:  AgentIdle,
			wantReason: "",
		},
		{
			name: "custom WorkingWindow honored",
			in: AgentStateInput{
				SessionLive:   true,
				LastActivity:  now.Add(-90 * time.Second),
				Now:           now,
				WorkingWindow: time.Minute,
			},
			wantState:  AgentIdle,
			wantReason: "",
		},
		{
			name: "open live session with no recorded activity is idle",
			in: AgentStateInput{
				SessionLive: true,
				Now:         now,
			},
			wantState:  AgentIdle,
			wantReason: "",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotState, gotReason := DeriveAgentState(tc.in)
			if gotState != tc.wantState || gotReason != tc.wantReason {
				t.Fatalf("DeriveAgentState = (%q, %q), want (%q, %q)", gotState, gotReason, tc.wantState, tc.wantReason)
			}
		})
	}
}

func TestMergeBlockedReasonPriority(t *testing.T) {
	if got := MergeBlockedReason(BlockedReasonApproval, BlockedReasonDecision); got != BlockedReasonDecision {
		t.Fatalf("approval+decision = %q, want decision", got)
	}
	if got := MergeBlockedReason(BlockedReasonDecision, BlockedReasonConfirmation); got != BlockedReasonDecision {
		t.Fatalf("decision+confirmation = %q, want decision", got)
	}
	if got := MergeBlockedReason(BlockedReasonApproval, BlockedReasonConfirmation); got != BlockedReasonConfirmation {
		t.Fatalf("approval+confirmation = %q, want confirmation", got)
	}
	if got := MergeBlockedReason("", BlockedReasonApproval); got != BlockedReasonApproval {
		t.Fatalf("empty+approval = %q, want approval", got)
	}
	if got := MergeBlockedReason(BlockedReason("bogus"), ""); got != "" {
		t.Fatalf("bogus+empty = %q, want empty", got)
	}
}

func TestValidateFollowOpenRejectsInvalidAgentState(t *testing.T) {
	fx := openFixture(t)
	badState := fx.Open.Episodes[0]
	badState.AgentState = AgentState("guessing")
	o1 := *fx.Open
	o1.Episodes = []OpenEpisode{badState}
	if err := ValidateFollowOpen(o1, fx.Repos); err == nil {
		t.Fatal("expected invalid agent_state to fail validation")
	}

	badReason := fx.Open.Episodes[0]
	badReason.AgentState = AgentWorking
	badReason.BlockedReason = BlockedReasonApproval
	o2 := *fx.Open
	o2.Episodes = []OpenEpisode{badReason}
	if err := ValidateFollowOpen(o2, fx.Repos); err == nil {
		t.Fatal("expected blocked_reason on working episode to fail validation")
	}

	good := fx.Open.Episodes[0]
	good.AgentState = AgentBlocked
	good.BlockedReason = BlockedReasonDecision
	o3 := *fx.Open
	o3.Episodes = []OpenEpisode{good}
	if err := ValidateFollowOpen(o3, fx.Repos); err != nil {
		t.Fatalf("valid blocked episode refused: %v", err)
	}
}
