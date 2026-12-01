package surfacefollow

import (
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/surface"
)

// Row 207 (w-world-agent-states): concurrent episodes across all four typed
// agent states (blocked, working, idle, done) and transitions between them,
// derived purely from World's typed records with zero terminal scraping.
func TestOverlayConcurrentEpisodesAllFourAgentStatesAndTransitions(t *testing.T) {
	parts := worldParts(t)
	t0 := overlayNow

	// Sample 1: four concurrent episodes, one in each typed state.
	// - ep-blocked: live session with an open decision waiting on operator.
	// - ep-working: live session with an active in-flight call.
	// - ep-idle:    live session with last activity older than DefaultWorkingWindow.
	// - ep-done:    episode with a terminal finish record (PR open).
	f := &EpisodeFacts{
		ReadAt: t0,
		Sessions: []SessionFact{
			{Episode: "ep-blocked", CreatedAt: t0.Unix() - 600, ExpiresAt: t0.Unix() + 3600},
			{Episode: "ep-working", CreatedAt: t0.Unix() - 600, ExpiresAt: t0.Unix() + 3600},
			{Episode: "ep-idle", CreatedAt: t0.Unix() - 600, ExpiresAt: t0.Unix() + 3600},
			{Episode: "ep-done", CreatedAt: t0.Unix() - 1200, ExpiresAt: t0.Unix() - 60},
		},
		Starts: []StartFact{
			startFact("ep-blocked", "world"),
			startFact("ep-working", "world"),
			startFact("ep-idle", "world"),
			startFact("ep-done", "world"),
		},
		Finishes: map[string]FinishFact{
			"ep-done": {Outcome: "done", Branch: "trial/ep-done", Commit: sha(90), PR: 412},
		},
		Blocked: map[string]surface.BlockedReason{
			"ep-blocked": surface.BlockedReasonDecision,
		},
		InFlight: map[string]bool{
			"ep-working": true,
		},
		LastActivity: map[string]time.Time{
			"ep-working": t0.Add(-10 * time.Second),
			"ep-idle":    t0.Add(-surface.DefaultWorkingWindow - time.Minute),
		},
	}

	byEp := func(o *surface.FollowOpen) map[string]surface.OpenEpisode {
		out := map[string]surface.OpenEpisode{}
		for _, e := range o.Episodes {
			out[e.Episode] = e
		}
		return out
	}

	got := byEp(build(t, parts, f, false))
	if got["ep-blocked"].AgentState != surface.AgentBlocked || got["ep-blocked"].BlockedReason != surface.BlockedReasonDecision {
		t.Fatalf("ep-blocked = %+v, want blocked(decision)", got["ep-blocked"])
	}
	if got["ep-working"].AgentState != surface.AgentWorking || got["ep-working"].BlockedReason != "" {
		t.Fatalf("ep-working = %+v, want working", got["ep-working"])
	}
	if got["ep-idle"].AgentState != surface.AgentIdle || got["ep-idle"].BlockedReason != "" {
		t.Fatalf("ep-idle = %+v, want idle", got["ep-idle"])
	}
	if got["ep-done"].AgentState != surface.AgentDone || got["ep-done"].BlockedReason != "" {
		t.Fatalf("ep-done = %+v, want done", got["ep-done"])
	}

	// Sample 2 (transitions):
	// - ep-blocked is approved and starts a call -> transitions blocked -> working.
	// - ep-working finishes its call and sits quiet past the window -> working -> idle.
	// - ep-idle requests operator finish confirmation -> idle -> blocked(confirmation).
	t1 := t0.Add(6 * time.Minute)
	f2 := &EpisodeFacts{
		ReadAt: t1,
		Sessions: []SessionFact{
			{Episode: "ep-blocked", CreatedAt: t0.Unix() - 600, ExpiresAt: t1.Unix() + 3600},
			{Episode: "ep-working", CreatedAt: t0.Unix() - 600, ExpiresAt: t1.Unix() + 3600},
			{Episode: "ep-idle", CreatedAt: t0.Unix() - 600, ExpiresAt: t1.Unix() + 3600},
			{Episode: "ep-done", CreatedAt: t0.Unix() - 1200, ExpiresAt: t0.Unix() - 60},
		},
		Starts:   f.Starts,
		Finishes: f.Finishes,
		Blocked: map[string]surface.BlockedReason{
			"ep-idle": surface.BlockedReasonConfirmation,
		},
		LastActivity: map[string]time.Time{
			"ep-blocked": t1.Add(-15 * time.Second),
			"ep-working": t0.Add(-10 * time.Second), // > 6 min ago
		},
	}

	got2 := byEp(build(t, parts, f2, false))
	if got2["ep-blocked"].AgentState != surface.AgentWorking || got2["ep-blocked"].BlockedReason != "" {
		t.Fatalf("transition blocked->working failed: %+v", got2["ep-blocked"])
	}
	if got2["ep-working"].AgentState != surface.AgentIdle {
		t.Fatalf("transition working->idle failed: %+v", got2["ep-working"])
	}
	if got2["ep-idle"].AgentState != surface.AgentBlocked || got2["ep-idle"].BlockedReason != surface.BlockedReasonConfirmation {
		t.Fatalf("transition idle->blocked(confirmation) failed: %+v", got2["ep-idle"])
	}
	if got2["ep-done"].AgentState != surface.AgentDone {
		t.Fatalf("ep-done changed unexpectedly: %+v", got2["ep-done"])
	}

	// Sample 3: ep-idle completes finish -> transitions blocked -> done.
	t2 := t1.Add(time.Minute)
	f3 := &EpisodeFacts{
		ReadAt:   t2,
		Sessions: f2.Sessions,
		Starts:   f.Starts,
		Finishes: map[string]FinishFact{
			"ep-done": {Outcome: "done", Branch: "trial/ep-done", Commit: sha(90), PR: 412},
			"ep-idle": {Outcome: "done", Branch: "trial/ep-idle", Commit: sha(91), PR: 413},
		},
	}
	got3 := byEp(build(t, parts, f3, false))
	if got3["ep-idle"].AgentState != surface.AgentDone || got3["ep-idle"].BlockedReason != "" {
		t.Fatalf("transition blocked->done failed: %+v", got3["ep-idle"])
	}
}
