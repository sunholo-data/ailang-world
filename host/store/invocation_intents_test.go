package store

import (
	"errors"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/hashref"
)

// Row 198: InvocationIntents reads exactly one invocation-id key range, in
// seq order, with the outcome the commit appended.
func TestInvocationIntentsReadsOneKeyRangeWithOutcomes(t *testing.T) {
	s := openMem(t)
	ctx := boundedTestContext(t)
	c := journalCommitFixture(t, s, "mcp:ep:1")
	if _, _, err := s.AppendIntent(ctx, c.InvocationID, testCommitIntent(c.InvocationID, c)); err != nil {
		t.Fatal(err)
	}
	if err := s.Commit(ctx, c); err != nil {
		t.Fatal(err)
	}
	// Neighbours of the range: a longer episode, a sibling, the other
	// surface, and an uncommitted intent inside the range.
	for _, id := range []string{"mcp:ep2:1", "mcp:eq:1", "a2a:ep:1", "mcp:ep:2"} {
		if _, _, err := s.AppendIntent(ctx, id, testCommitIntent(id, c)); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.InvocationIntents(ctx, "mcp:ep:", 0, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Intent.InvocationID != "mcp:ep:1" || got[1].Intent.InvocationID != "mcp:ep:2" {
		t.Fatalf("intents = %+v, want mcp:ep:1 then mcp:ep:2", got)
	}
	if got[0].Outcome == nil || got[0].Outcome.ResultRef != c.NextWorld.Ref || got[1].Outcome != nil {
		t.Errorf("outcomes = %+v / %+v, want the committed world, then none", got[0].Outcome, got[1].Outcome)
	}
	if got[0].Seq >= got[1].Seq || got[0].Intent.LogicalTime != 42 {
		t.Errorf("seq/time = %d,%d/%d", got[0].Seq, got[1].Seq, got[0].Intent.LogicalTime)
	}
	page, err := s.InvocationIntents(ctx, "mcp:ep:", got[0].Seq, 1)
	if err != nil || len(page) != 1 || page[0].Intent.InvocationID != "mcp:ep:2" {
		t.Errorf("cursor page = %+v, %v", page, err)
	}
	for _, bad := range []string{"mcp:ep", "effect:ep:", ""} {
		var prefixErr *InvalidIntentPrefixError
		if _, err := s.InvocationIntents(ctx, bad, 0, 10); !errors.As(err, &prefixErr) {
			t.Errorf("prefix %q: err = %v, want InvalidIntentPrefixError", bad, err)
		}
	}
	for _, limit := range []int{0, MaxInvocationIntentsPage + 1} {
		var limitErr *InvalidLimitError
		if _, err := s.InvocationIntents(ctx, "mcp:ep:", 0, limit); !errors.As(err, &limitErr) {
			t.Errorf("limit %d: err = %v, want InvalidLimitError", limit, err)
		}
	}
}

// The page must be driven by the episode's journal key range, never by the
// store-wide objects_by_semantic_id index: that plan probes the episode range
// once per intent object in the whole store, so /v1/session/self grew with the
// store and timed out an episode relaunch (2026-12-14, law-audit-01).
func TestInvocationIntentsPlanDrivesFromTheJournalRange(t *testing.T) {
	s := openMem(t)
	rows, err := s.db.Query("EXPLAIN QUERY PLAN "+invocationIntentsSQL, "mcp:ep:", "mcp:ep;", 0, JournalIntentV1, 10)
	if err != nil {
		t.Fatal(err)
	}
	var plan []string
	for rows.Next() {
		var a, b, c int
		var detail string
		if err := rows.Scan(&a, &b, &c, &detail); err != nil {
			t.Fatal(err)
		}
		plan = append(plan, detail)
	}
	if err := rows.Close(); err != nil {
		t.Fatal(err)
	}
	if len(plan) < 2 || !strings.HasPrefix(plan[0], "SEARCH j USING INDEX sqlite_autoindex_journal_1 (invocation_id>? AND invocation_id<?)") ||
		!strings.HasPrefix(plan[1], "SEARCH o USING INDEX sqlite_autoindex_objects_1 (hash_ref=?)") {
		t.Fatalf("query plan = %q, want the journal invocation_id range first, then objects by hash_ref", strings.Join(plan, " | "))
	}
	if strings.Contains(strings.Join(plan, " | "), "objects_by_semantic_id") {
		t.Fatalf("query plan uses objects_by_semantic_id: %q", strings.Join(plan, " | "))
	}
}

// The effect-journal reads must also start from the journal key, never from
// objects_by_semantic_id: EffectSpend runs on every tool call, and the
// store-wide plan cost 2.4 s per call on a 185-call episode (2026-12-14).
func TestEffectJournalPlansDriveFromTheJournal(t *testing.T) {
	s := openMem(t)
	for name, q := range map[string]struct {
		sql  string
		args []any
	}{
		"exists":        {effectIntentExistsSQL, []any{"effect:ep:0", EffectIntentV1}},
		"spend":         {effectSpendSQL, []any{"effect:ep:", "effect:ep;", EffectIntentV1}},
		"receipts":      {episodeEffectReceiptsSQL, []any{EffectOutcomeV1, "effect:ep:", "effect:ep;", EffectIntentV1, "effect:ep:", 10}},
		"receiptsAfter": {episodeEffectReceiptsAfterSQL, []any{EffectOutcomeV1, "effect:ep:", "effect:ep;", int64(0), EffectIntentV1, "effect:ep:", 10}},
	} {
		rows, err := s.db.Query("EXPLAIN QUERY PLAN "+q.sql, q.args...)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		var plan []string
		for rows.Next() {
			var a, b, c int
			var detail string
			if err := rows.Scan(&a, &b, &c, &detail); err != nil {
				t.Fatal(err)
			}
			if strings.HasPrefix(detail, "SEARCH ") {
				plan = append(plan, detail)
			}
		}
		if err := rows.Close(); err != nil {
			t.Fatal(err)
		}
		joined := strings.Join(plan, " | ")
		if len(plan) < 2 || !strings.HasPrefix(plan[0], "SEARCH j USING INDEX sqlite_autoindex_journal_1 (invocation_id") ||
			strings.Contains(joined, "objects_by_semantic_id (semantic_id=?)") {
			// A (semantic_id=? AND hash_ref=?) probe is a point lookup and fine; a
			// semantic_id-only search walks every object of that kind in the store.
			t.Errorf("%s: query plan = %q, want the journal invocation_id key first and no semantic_id-only scan", name, joined)
		}
	}
}

func TestEpisodeEffectReceiptsAfterPaginatesAndIsolatesEpisodes(t *testing.T) {
	s := openMem(t)
	ctx := boundedTestContext(t)
	id0, _, err := s.AppendNextEffectIntent(ctx, "ep", effectIntentFixture("ep", 10))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.AppendEffectOutcome(ctx, id0, EffectOutcome{
		InvocationID: id0, Status: "succeeded", RecordRef: hashref.SumSHA256([]byte("rec0")), LogicalTime: 10,
	}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.AppendNextEffectIntent(ctx, "ep:sub", effectIntentFixture("ep:sub", 11)); err != nil {
		t.Fatal(err)
	}
	id1, _, err := s.AppendNextEffectIntent(ctx, "ep", effectIntentFixture("ep", 12))
	if err != nil {
		t.Fatal(err)
	}

	page1, err := s.EpisodeEffectReceiptsAfter(ctx, "ep", 0, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(page1) != 1 || page1[0].Intent.InvocationID != id0 || page1[0].Outcome == nil {
		t.Fatalf("page1 = %+v, want %s with outcome", page1, id0)
	}
	page2, err := s.EpisodeEffectReceiptsAfter(ctx, "ep", page1[0].Seq, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(page2) != 1 || page2[0].Intent.InvocationID != id1 || page2[0].Outcome != nil {
		t.Fatalf("page2 = %+v, want %s without outcome", page2, id1)
	}
}
