package main

// Row 243 V4 S10d (design §3.3 "Awaiting PR confirmation ... expires/cancels", "Expired / cancelled:
// preserve effects and status", §4.3 step 5 "Finish retains the commit for expired or declined
// remote approval", judge-454 N1): an awaiting card that expires before the runner admits its push
// is never re-put, read back or reserved. Before the runner's turn the action card and finish-status
// already say so; the runner's turn expires the action at the card's own expiry and releases the
// episode, keeping the commit, the link and the V3 row. S11 M3: the committed worktree gets no fresh
// finish review yet, and the expired line says so.

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/store"
)

// expiry runs one expiry row at the awaiting card's own expiry and then restores the awaiting
// action (state, owner, generation), so the rows that follow run on the same rig.
func (p finishRechecks) expiry(t *testing.T, name string, row store.OperatorActionRow, j store.OperatorFinishJournal,
	reason func() string, setup func() func()) {
	t.Helper()
	f := p.f
	t.Run(name, func(t *testing.T) {
		ctx := activationTestContext(t)
		undo := setup()
		defer undo()
		awaiting, err := f.db.OperatorAction(ctx, row.ID, f.now)
		if err != nil {
			t.Fatal(err)
		}
		card, err := f.db.OperatorFinishCard(ctx, operatorPreparationCAS(awaiting))
		if err != nil || awaiting.State != "awaiting-pr-confirmation" {
			t.Fatalf("no awaiting card: %v %s", err, awaiting.State)
		}
		saved := f.now
		f.now = card.ExpiresAt
		defer func() {
			f.now = saved
			p.exec(t, "UPDATE operator_actions SET state='awaiting-pr-confirmation', owner=?, terminal_at=NULL, generation=? WHERE id=?",
				awaiting.Owner, awaiting.Generation, row.ID)
		}()
		line := "local commit " + j.Commit.SHA + " retained; PR confirmation " + card.Request +
			" expired before the push was admitted; the commit stays local and unpushed, and the World app does not offer a fresh finish review for a committed worktree yet"
		status := func(when string) {
			t.Helper()
			if got := reason(); got != "L"+line[1:] {
				t.Fatalf("%s: action status %q", when, got)
			}
			var out, errOut syncBuffer
			if rc := runServiceRunner([]string{"finish-status", row.ID}, &out, &errOut, f.env); rc != exitOK ||
				!strings.Contains(out.String(), "\n"+line+"\n") || errOut.String() != "" {
				t.Fatalf("%s: finish-status rc=%d %q %q", when, rc, &out, &errOut)
			}
		}
		// The card's last second is still the read-back's (readback/reserved); at its expiry the
		// status no longer promises one, even before the runner's turn.
		status("before the runner's turn")
		before, rows := p.state(t), p.cardRows(t)
		if err := p.run(); err != nil {
			t.Fatalf("expiry transition: %v", err)
		}
		expired, err := f.db.OperatorAction(ctx, row.ID, f.now)
		_, rowsKept, _ := strings.Cut(rows, "|")
		_, afterKept, _ := strings.Cut(p.cardRows(t), "|")
		if err != nil || expired.State != "expired" || expired.Owner != "" || expired.TerminalAt != card.ExpiresAt ||
			expired.V3ID != card.Request || expired.Generation != awaiting.Generation+1 || afterKept != rowsKept ||
			strings.Contains(afterKept, "@sha256:") {
			t.Fatalf("expiry transition: %+v %v (rows %q, want %q)", expired, err, afterKept, rowsKept)
		}
		if now := p.state(t); !slices.Equal(now[1:], before[1:]) {
			t.Fatal("the expiry changed the commit, refs, remote or effect trace")
		}
		status("after the runner's turn")
		// QUICKSTART's printed expired-card line, run exactly as printed (rule 3k).
		docs := readStartFixtureFile(t, "../../docs/QUICKSTART.md")
		_, example, found := strings.Cut(string(docs), "<!-- operator-finish-expired-fixture -->\n```text\n")
		example, _, closed := strings.Cut(example, "\n```")
		if printed := strings.NewReplacer("COMMIT-SHA", j.Commit.SHA, "REQUEST-ID", card.Request).Replace(example); !found || !closed || printed != line {
			t.Fatalf("QUICKSTART expired line %q", example)
		}
		// The re-review path: the episode is free for a fresh finish review, and the action is never
		// offered again.
		if owner, err := store.ReadOperatorEpisodeOwner(ctx, f.creds, row.Episode); err != nil || owner != "" {
			t.Fatalf("the expired action still holds the episode: %q %v", owner, err)
		}
		// S11 M3: as the expired line says, the finish inputs still pass but the committed worktree
		// has no uncommitted path, so its review is refused and the catalogue offers none.
		ro, err := store.OpenCredentialsReadOnly(runnerDB(f.c.Credentials))
		if err != nil {
			t.Fatal(err)
		}
		defer ro.Close()
		in, err := f.env.finishInputs(ctx, f.c, f.src, ro, row.Episode, nil)
		if err != nil {
			t.Fatalf("the expired episode's finish inputs: %v", err)
		}
		if _, err := in.frozen(ctx); !errors.Is(err, errOperatorFinishReview) {
			t.Fatalf("a committed worktree's review: %v, want %v", err, errOperatorFinishReview)
		}
		if _, offered := f.env.finishCatalogue(ctx, f.c, f.src)[row.Episode]; offered {
			t.Fatal("the expired line says no fresh review is offered, but the catalogue offers one")
		}
		held, heldRows := p.state(t), p.cardRows(t)
		if err := p.run(); !errors.Is(err, store.ErrOperatorMissing) || p.state(t) != held || p.cardRows(t) != heldRows {
			t.Fatalf("an expired action was offered again: %v", err)
		}
	})
}
