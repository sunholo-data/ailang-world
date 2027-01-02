package assistantail

import (
	"testing"

	"github.com/sunholo-data/ailang-world/host/sketchtest"
)

func TestPolicyEpisodeAndDuplicateLawsDrift(t *testing.T) {
	allLaws := sketchtest.Load(t, "policy.ail", "assistantail/policy")
	subset := map[string][]sketchtest.Row{}
	for _, name := range []string{
		"cliCommandAllowed",
		"finishOutcomeFailed",
		"classifyEpisodeStatus",
		"episodeIsRunning",
		"episodeMatchesDuplicate",
		"duplicateLaunchAllowed",
	} {
		rows, ok := allLaws[name]
		if !ok {
			t.Fatalf("missing law %q in policy.ail", name)
		}
		subset[name] = rows
	}

	const wantRows = 12 + 8 + 13 + 6 + 8 + 4 // 51 inline test rows
	count := sketchtest.Replay(t, subset, map[string]sketchtest.Mirror{
		"cliCommandAllowed": func(t testing.TB, a []any) any {
			return CLICommandAllowed(sketchtest.Str(t, a, 0))
		},
		"finishOutcomeFailed": func(t testing.TB, a []any) any {
			return FinishOutcomeFailed(sketchtest.Str(t, a, 0))
		},
		"classifyEpisodeStatus": func(t testing.TB, a []any) any {
			return ClassifyEpisodeStatus(
				sketchtest.Bool(t, a, 0),
				sketchtest.Bool(t, a, 1),
				sketchtest.Bool(t, a, 2),
				sketchtest.Bool(t, a, 3),
				sketchtest.Bool(t, a, 4),
				sketchtest.Bool(t, a, 5),
				sketchtest.Bool(t, a, 6),
				sketchtest.Bool(t, a, 7),
				sketchtest.Bool(t, a, 8),
				sketchtest.Bool(t, a, 9),
			)
		},
		"episodeIsRunning": func(t testing.TB, a []any) any {
			return EpisodeIsRunning(sketchtest.Str(t, a, 0))
		},
		"episodeMatchesDuplicate": func(t testing.TB, a []any) any {
			return EpisodeMatchesDuplicate(
				sketchtest.Str(t, a, 0),
				sketchtest.Str(t, a, 1),
				sketchtest.Str(t, a, 2),
				sketchtest.Str(t, a, 3),
				sketchtest.Str(t, a, 4),
			)
		},
		"duplicateLaunchAllowed": func(t testing.TB, a []any) any {
			return DuplicateLaunchAllowed(
				sketchtest.Bool(t, a, 0),
				sketchtest.Bool(t, a, 1),
			)
		},
	}, wantRows)
	if count != wantRows {
		t.Fatalf("replayed %d rows, want %d", count, wantRows)
	}
}

func TestPolicyQuotaTierDrift(t *testing.T) {
	allLaws := sketchtest.Load(t, "policy.ail", "assistantail/policy")
	rows, ok := allLaws["quotaTier"]
	if !ok {
		t.Fatalf("missing law %q in policy.ail", "quotaTier")
	}
	const wantRows = 11
	count := sketchtest.Replay(t, map[string][]sketchtest.Row{"quotaTier": rows}, map[string]sketchtest.Mirror{
		"quotaTier": func(t testing.TB, a []any) any {
			return QuotaTier(int(sketchtest.Int(t, a, 0)), int(sketchtest.Int(t, a, 1)))
		},
	}, wantRows)
	if count != wantRows {
		t.Fatalf("replayed %d rows, want %d", count, wantRows)
	}
}

func TestPolicyProviderQuotaDrift(t *testing.T) {
	allLaws := sketchtest.Load(t, "policy.ail", "assistantail/policy")
	subset := map[string][]sketchtest.Row{}
	for _, name := range []string{"agentProviderBucket", "agentModelProviderBucket", "providerQuotaAllows", "providerQuotaAllowsForBucket"} {
		rows, ok := allLaws[name]
		if !ok {
			t.Fatalf("missing law %q in policy.ail", name)
		}
		subset[name] = rows
	}
	const wantRows = 9 + 21 + 8 + 10 // 48 inline test rows
	count := sketchtest.Replay(t, subset, map[string]sketchtest.Mirror{
		"agentProviderBucket": func(t testing.TB, a []any) any {
			return AgentProviderBucket(sketchtest.Str(t, a, 0))
		},
		"agentModelProviderBucket": func(t testing.TB, a []any) any {
			return AgentModelProviderBucket(sketchtest.Str(t, a, 0), sketchtest.Str(t, a, 1))
		},
		"providerQuotaAllows": func(t testing.TB, a []any) any {
			return ProviderQuotaAllows(sketchtest.Str(t, a, 0), sketchtest.Bool(t, a, 1))
		},
		"providerQuotaAllowsForBucket": func(t testing.TB, a []any) any {
			return ProviderQuotaAllowsForBucket(sketchtest.Str(t, a, 0), sketchtest.Str(t, a, 1), sketchtest.Bool(t, a, 2), sketchtest.Bool(t, a, 3))
		},
	}, wantRows)
	if count != wantRows {
		t.Fatalf("replayed %d rows, want %d", count, wantRows)
	}
}

func TestPolicyCloudRunnerDrift(t *testing.T) {
	allLaws := sketchtest.Load(t, "policy.ail", "assistantail/policy")
	subset := map[string][]sketchtest.Row{}
	for _, name := range []string{
		"normalizeRunnerKind",
		"cloudConcurrencyAllows",
		"cloudResultBoundsVerdict",
		"cloudEpisodeOverlayState",
		"cloudEpisodeRetained",
		"clearOrphanAllowed",
	} {
		rows, ok := allLaws[name]
		if !ok {
			t.Fatalf("missing law %q in policy.ail", name)
		}
		subset[name] = rows
	}
	const wantRows = 5 + 9 + 9 + 8 + 7 + 10 // 48 inline test rows
	count := sketchtest.Replay(t, subset, map[string]sketchtest.Mirror{
		"normalizeRunnerKind": func(t testing.TB, a []any) any {
			return NormalizeRunnerKind(sketchtest.Str(t, a, 0))
		},
		"cloudConcurrencyAllows": func(t testing.TB, a []any) any {
			return CloudConcurrencyAllows(int(sketchtest.Int(t, a, 0)), int(sketchtest.Int(t, a, 1)))
		},
		"cloudResultBoundsVerdict": func(t testing.TB, a []any) any {
			return CloudResultBoundsVerdict(
				int(sketchtest.Int(t, a, 0)),
				int(sketchtest.Int(t, a, 1)),
				int(sketchtest.Int(t, a, 2)),
				int(sketchtest.Int(t, a, 3)),
				sketchtest.Bool(t, a, 4),
			)
		},
		"cloudEpisodeOverlayState": func(t testing.TB, a []any) any {
			return CloudEpisodeOverlayState(sketchtest.Str(t, a, 0), sketchtest.Bool(t, a, 1))
		},
		"cloudEpisodeRetained": func(t testing.TB, a []any) any {
			return CloudEpisodeRetained(
				sketchtest.Bool(t, a, 0),
				int(sketchtest.Int(t, a, 1)),
				int(sketchtest.Int(t, a, 2)),
			)
		},
		"clearOrphanAllowed": func(t testing.TB, a []any) any {
			return ClearOrphanAllowed(
				sketchtest.Bool(t, a, 0),
				sketchtest.Bool(t, a, 1),
				sketchtest.Str(t, a, 2),
				sketchtest.Str(t, a, 3),
				sketchtest.Bool(t, a, 4),
			)
		},
	}, wantRows)
	if count != wantRows {
		t.Fatalf("replayed %d rows, want %d", count, wantRows)
	}
}

func TestPolicySettlementOutboxDrift(t *testing.T) {
	allLaws := sketchtest.Load(t, "policy.ail", "assistantail/policy")
	subset := map[string][]sketchtest.Row{}
	for _, name := range []string{
		"outboxInboxLenOk",
		"outboxInboxByteOk",
		"outboxAllowlistCountOk",
		"outboxTargetAdmitted",
		"outboxBatchAdmitted",
		"outboxInboxAllowed",
		"classifySummarySignal",
	} {
		rows, ok := allLaws[name]
		if !ok {
			t.Fatalf("missing law %q in policy.ail", name)
		}
		subset[name] = rows
	}
	const wantRows = 5 + 10 + 5 + 9 + 8 + 7 + 15 // 59 inline test rows
	count := sketchtest.Replay(t, subset, map[string]sketchtest.Mirror{
		"outboxInboxLenOk": func(t testing.TB, a []any) any {
			return OutboxInboxLenOk(int(sketchtest.Int(t, a, 0)))
		},
		"outboxInboxByteOk": func(t testing.TB, a []any) any {
			return OutboxInboxByteOk(int(sketchtest.Int(t, a, 0)), sketchtest.Bool(t, a, 1))
		},
		"outboxAllowlistCountOk": func(t testing.TB, a []any) any {
			return OutboxAllowlistCountOk(int(sketchtest.Int(t, a, 0)))
		},
		"outboxTargetAdmitted": func(t testing.TB, a []any) any {
			return OutboxTargetAdmitted(
				sketchtest.Bool(t, a, 0),
				sketchtest.Bool(t, a, 1),
				sketchtest.Bool(t, a, 2),
				sketchtest.Bool(t, a, 3),
				int(sketchtest.Int(t, a, 4)),
			)
		},
		"outboxBatchAdmitted": func(t testing.TB, a []any) any {
			return OutboxBatchAdmitted(
				int(sketchtest.Int(t, a, 0)),
				int(sketchtest.Int(t, a, 1)),
				int(sketchtest.Int(t, a, 2)),
				int(sketchtest.Int(t, a, 3)),
			)
		},
		"outboxInboxAllowed": func(t testing.TB, a []any) any {
			rawList, ok := a[1].([]any)
			if !ok {
				t.Fatalf("arg 1 is %T, want []any", a[1])
			}
			allowlist := make([]string, len(rawList))
			for i, item := range rawList {
				s, ok := item.(string)
				if !ok {
					t.Fatalf("allowlist[%d] is %T, want string", i, item)
				}
				allowlist[i] = s
			}
			return OutboxInboxAllowed(sketchtest.Str(t, a, 0), allowlist)
		},
		"classifySummarySignal": func(t testing.TB, a []any) any {
			return ClassifySummarySignal(sketchtest.Str(t, a, 0))
		},
	}, wantRows)
	if count != wantRows {
		t.Fatalf("replayed %d rows, want %d", count, wantRows)
	}
}

func TestPolicyHeadroomRoutingAndCloudCostDrift(t *testing.T) {
	allLaws := sketchtest.Load(t, "policy.ail", "assistantail/policy")
	subset := map[string][]sketchtest.Row{}
	for _, name := range []string{
		"normalizeRoutingMode",
		"headroomCandidateBeats",
		"estimateCloudRunCostMicroUSD",
	} {
		rows, ok := allLaws[name]
		if !ok {
			t.Fatalf("missing law %q in policy.ail", name)
		}
		subset[name] = rows
	}
	const wantRows = 6 + 16 + 10 // 32 inline test rows
	count := sketchtest.Replay(t, subset, map[string]sketchtest.Mirror{
		"normalizeRoutingMode": func(t testing.TB, a []any) any {
			return NormalizeRoutingMode(sketchtest.Str(t, a, 0))
		},
		"headroomCandidateBeats": func(t testing.TB, a []any) any {
			return HeadroomCandidateBeats(
				sketchtest.Bool(t, a, 0),
				int(sketchtest.Int(t, a, 1)),
				sketchtest.Bool(t, a, 2),
				sketchtest.Bool(t, a, 3),
				int(sketchtest.Int(t, a, 4)),
				sketchtest.Bool(t, a, 5),
				sketchtest.Str(t, a, 6),
			)
		},
		"estimateCloudRunCostMicroUSD": func(t testing.TB, a []any) any {
			return EstimateCloudRunCostMicroUSD(
				int(sketchtest.Int(t, a, 0)),
				int(sketchtest.Int(t, a, 1)),
				int(sketchtest.Int(t, a, 2)),
			)
		},
	}, wantRows)
	if count != wantRows {
		t.Fatalf("replayed %d rows, want %d", count, wantRows)
	}
}

func TestPolicyReviewBriefSignalLawsDrift(t *testing.T) {
	allLaws := sketchtest.Load(t, "policy.ail", "assistantail/policy")
	subset := map[string][]sketchtest.Row{}
	for _, name := range []string{
		"reviewBriefSignalTag",
		"reviewBriefSignalTier",
		"scheduleDeliveryNeedsNotice",
	} {
		rows, ok := allLaws[name]
		if !ok {
			t.Fatalf("missing law %q in policy.ail", name)
		}
		subset[name] = rows
	}
	const wantRows = 12 + 12 + 8 // 32 inline test rows
	count := sketchtest.Replay(t, subset, map[string]sketchtest.Mirror{
		"reviewBriefSignalTag": func(t testing.TB, a []any) any {
			return ReviewBriefSignalTag(
				sketchtest.Bool(t, a, 0),
				sketchtest.Bool(t, a, 1),
				sketchtest.Bool(t, a, 2),
				sketchtest.Bool(t, a, 3),
				sketchtest.Bool(t, a, 4),
				sketchtest.Bool(t, a, 5),
				sketchtest.Bool(t, a, 6),
				sketchtest.Bool(t, a, 7),
			)
		},
		"reviewBriefSignalTier": func(t testing.TB, a []any) any {
			return ReviewBriefSignalTier(sketchtest.Str(t, a, 0))
		},
		"scheduleDeliveryNeedsNotice": func(t testing.TB, a []any) any {
			return ScheduleDeliveryNeedsNotice(sketchtest.Str(t, a, 0), sketchtest.Bool(t, a, 1))
		},
	}, wantRows)
	if count != wantRows {
		t.Fatalf("replayed %d rows, want %d", count, wantRows)
	}
}
