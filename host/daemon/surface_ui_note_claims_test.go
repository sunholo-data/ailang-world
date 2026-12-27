package daemon

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/schedule"
	"github.com/sunholo-data/ailang-world/host/store"
)

const (
	noteFixed   = "fb-1800000000-aaaaaa"
	noteSkipped = "fb-1800000000-bbbbbb"
	noteGood    = "fb-1800000000-cccccc"
	noteEpisode = "sched-20270115t080000z-aaaa1111"
	notePRURL   = "https://github.com/sunholo-data/ailang-world/pull/42"
)

func seedUINotes(t *testing.T, d *Daemon) {
	t.Helper()
	var items []surfaceUIFeedbackItem
	for _, n := range [][2]string{{noteFixed, "bad"}, {noteSkipped, "bad"}, {noteGood, "good"}} {
		items = append(items, surfaceUIFeedbackItem{ID: n[0], Sentiment: n[1], Status: "open", Comment: "note " + n[0], CreatedAt: "2027-01-15T08:00:00Z"})
	}
	d.uiFeedbackMu.Lock()
	defer d.uiFeedbackMu.Unlock()
	if err := writeUIFeedbackAtomicLocked(d.uiFeedbackPath(), items); err != nil {
		t.Fatal(err)
	}
}

func uiNote(t *testing.T, d *Daemon, id string) surfaceUIFeedbackItem {
	t.Helper()
	items, err := d.readUINotes()
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range items {
		if it.ID == id {
			return it
		}
	}
	t.Fatalf("note %s is gone", id)
	return surfaceUIFeedbackItem{}
}

func uiSchedule(id string) schedule.ScheduleRecord {
	return schedule.ScheduleRecord{Spec: approval.ScheduleSpec{ID: id, Preset: "demo-preset", Task: "Polish " + id,
		DeliveryGuardrails: approval.DeliveryGuardrails{AllowedPaths: []string{"host/surfacepage/app/"}}}}
}

// Two schedules firing together must not both receive a note, and a launch that
// fails must hand its notes back.
func TestUINotesGoToOneEpisodeAtATime(t *testing.T) {
	a, _, _ := setupEpisodeLaunchRig(t)
	seedUINotes(t, a.d)
	now := time.Unix(a.d.approveNow(), 0).UTC()
	task := ""
	launchErr := errors.New("no launcher")
	a.d.episodeLauncher = func(e episodeLaunchExec) error {
		raw, err := os.ReadFile(e.TaskFile)
		if err != nil {
			return err
		}
		task = string(raw)
		return launchErr
	}
	ctx := boundedTestContext(t)
	if _, _, err := a.d.spawnScheduledEpisode(ctx, uiSchedule("ui-a"), now); err == nil {
		t.Fatal("the failing launcher reported success")
	}
	if it := uiNote(t, a.d, noteFixed); it.ClaimedEpisode != "" {
		t.Fatalf("a failed launch kept its claim: %+v", it)
	}

	launchErr = nil
	first, _, err := a.d.spawnScheduledEpisode(ctx, uiSchedule("ui-b"), now)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(task, noteFixed) || !strings.Contains(task, "UI-Notes-Addressed:") {
		t.Fatalf("the first episode was not given the notes and the reporting line:\n%s", task)
	}
	if it := uiNote(t, a.d, noteFixed); it.ClaimedEpisode != first || it.ClaimedPreset != "demo-preset" {
		t.Fatalf("claim = %+v, want episode %s", it, first)
	}
	if it := uiNote(t, a.d, noteGood); it.ClaimedEpisode != "" {
		t.Fatalf("a good note was claimed: %+v", it)
	}

	if _, _, err := a.d.spawnScheduledEpisode(ctx, uiSchedule("ui-c"), now); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(task, noteFixed) || strings.Contains(task, noteSkipped) {
		t.Fatalf("a second episode was given notes the first still holds:\n%s", task)
	}
	if !strings.Contains(task, noteGood) {
		t.Fatalf("the do-not-regress note was withheld:\n%s", task)
	}
	if it := uiNote(t, a.d, noteFixed); it.ClaimedEpisode != first {
		t.Fatalf("the second launch took the claim: %+v", it)
	}
}

// seedNoteEpisode records an ended episode that holds both bad notes, whose last
// message is final, and whose PR is number 42.
func seedNoteEpisode(t *testing.T, a approvalRig, presetsDir, final string) {
	t.Helper()
	preset, err := json.Marshal(map[string]string{"name": "demo-preset", "repo": t.TempDir(), "base": "main"})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(presetsDir, "demo-preset.json"), preset, 0o600); err != nil {
		t.Fatal(err)
	}
	line, err := json.Marshal(map[string]any{"type": "assistant", "message": map[string]any{
		"role": "assistant", "content": []map[string]string{{"type": "text", "text": final}}}})
	if err != nil {
		t.Fatal(err)
	}
	line = append(line, '\n')
	path := filepath.Join(filepath.Dir(a.d.cfg.DBPath), "sessions", noteEpisode+".transcript.jsonl")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, line, 0o600); err != nil {
		t.Fatal(err)
	}
	start := successfulScheduleStart(noteEpisode)
	start.Agent = "claude"
	start.LaunchesStarted = 1
	start.Launches[0].Transcript = path
	start.Launches[0].TranscriptState = "kept"
	start.Launches[0].TranscriptSHA256 = hashref.SumSHA256(line).String()
	now := a.d.approveNow()
	a.write(func(ctx context.Context, c *store.Credentials) error {
		return c.MintSessionWithStart(ctx, store.SessionRow{CredentialID: strings.Repeat("d", 64), EpisodeID: noteEpisode,
			GrantsJSON: "[]", CreatedAt: now - 60, ExpiresAt: now + 3600}, start)
	})
	if err := a.d.claimUINotes(noteEpisode, "demo-preset", []string{noteFixed, noteSkipped}, time.Unix(now, 0)); err != nil {
		t.Fatal(err)
	}
	if err := a.d.recordUINotePR(noteEpisode, 42, notePRURL); err != nil {
		t.Fatal(err)
	}
}

func TestUINotesResolveOnlyWhenAddressedAndMerged(t *testing.T) {
	claim := "Reviewed " + noteFixed + " and " + noteSkipped + ".\n\nUI-Notes-Addressed: " + noteFixed + ", fb-1-notgiven"
	for _, tc := range []struct {
		name, state, final            string
		fixedResolved, claimsReleased bool
	}{
		{"merged resolves only the addressed note", "MERGED", claim, true, true},
		{"merged with IDs only mentioned resolves none", "MERGED", "I looked at " + noteFixed + ".", false, true},
		{"open changes nothing", "OPEN", claim, false, false},
		{"closed unmerged only releases", "CLOSED", claim, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, presetsDir, _ := setupEpisodeLaunchRig(t)
			seedUINotes(t, a.d)
			seedNoteEpisode(t, a, presetsDir, tc.final)
			installFakeGH(t, fakeGHConfig{prStateJSON: `{"state":"` + tc.state + `"}`})
			a.d.reconcileUINoteClaims(boundedTestContext(t), time.Unix(a.d.approveNow(), 0))

			fixed, skipped := uiNote(t, a.d, noteFixed), uiNote(t, a.d, noteSkipped)
			if (fixed.Status == "resolved") != tc.fixedResolved {
				t.Fatalf("addressed note = %+v, want resolved %v", fixed, tc.fixedResolved)
			}
			if tc.fixedResolved && (fixed.ResolvedEpisode != noteEpisode || fixed.ResolvedPRURL != notePRURL || fixed.ResolvedAt == "") {
				t.Fatalf("the resolved note does not name its episode and PR: %+v", fixed)
			}
			if skipped.Status != "open" {
				t.Fatalf("an unaddressed note was resolved: %+v", skipped)
			}
			if (fixed.ClaimedEpisode == "") != tc.claimsReleased || (skipped.ClaimedEpisode == "") != tc.claimsReleased {
				t.Fatalf("claims = %q, %q, want released %v", fixed.ClaimedEpisode, skipped.ClaimedEpisode, tc.claimsReleased)
			}
		})
	}
}

// An operator finishing an episode opens its PR and records the finish. The notes stay
// held until that PR settles, then a new episode may take them.
func TestUINotesStayHeldWhileThePRIsOpen(t *testing.T) {
	a, presetsDir, _ := setupEpisodeLaunchRig(t)
	seedUINotes(t, a.d)
	seedNoteEpisode(t, a, presetsDir, "UI-Notes-Addressed: none")
	if prompt := uiPrompt(t, a.d); strings.Contains(prompt, noteFixed) {
		t.Fatalf("a note with an open PR was offered again:\n%s", prompt)
	}
	installFakeGH(t, fakeGHConfig{prStateJSON: `{"state":"CLOSED"}`})
	a.d.reconcileUINoteClaims(boundedTestContext(t), time.Unix(a.d.approveNow(), 0))
	if prompt := uiPrompt(t, a.d); !strings.Contains(prompt, noteFixed) {
		t.Fatalf("a released note was not offered again:\n%s", prompt)
	}
}

func TestScheduleSkipsWithoutOpenBadUINotes(t *testing.T) {
	for _, tc := range []struct {
		name                 string
		optIn, notes, launch bool
	}{
		{"opted in, no notes", true, false, false},
		{"opted in, notes waiting", true, true, true},
		{"not opted in, no notes", false, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, _, sha := setupEpisodeLaunchRig(t)
			base := time.Unix(a.d.approveNow(), 0).UTC()
			seedStandingAllowance(t, a, "demo-preset", sha, 10, base.Unix()+86400*7)
			launches := 0
			a.d.episodeLauncher = func(episodeLaunchExec) error { launches++; return nil }
			if tc.notes {
				seedUINotes(t, a.d)
			}
			spec := approval.ScheduleSpec{Schema: approval.ScheduleSchema, ID: "world-ui-notes", Name: "UI notes",
				Preset: "demo-preset", PresetSHA256: sha, Task: "Fix UI notes", TriggerKind: approval.TriggerInterval, EverySeconds: 600,
				SkipWithoutOpenBadUINotes: tc.optIn, Quotas: approval.QuotaPolicy{Daily: approval.QuotaWindow{MaxRuns: 10}},
				DeliveryGuardrails: approval.DeliveryGuardrails{AllowedPaths: []string{"host/surfacepage/"}}}
			if _, err := a.d.schedules.Upsert(spec, base); err != nil {
				t.Fatal(err)
			}
			due := base.Add(11 * time.Minute)
			a.d.approveNow = func() int64 { return due.Unix() }
			a.d.runSchedulerTick(boundedTestContext(t), due)
			rec, _ := a.d.schedules.Get("world-ui-notes")
			if (launches == 1) != tc.launch {
				t.Fatalf("launches = %d, want launch %v; record %+v", launches, tc.launch, rec)
			}
			if !tc.launch {
				if rec.LastOutcome != schedule.OutcomeSkipped || rec.Breaker.ConsecutiveFailures != 0 || rec.ActiveEpisode != "" ||
					rec.Blocked.Kind != "ui_notes" || !strings.Contains(rec.Blocked.Detail, "no open bad UI feedback notes") {
					t.Fatalf("skip record = %+v", rec)
				}
			}
		})
	}
}

func TestUINoteReleaseClearsTheWholeClaim(t *testing.T) {
	it := surfaceUIFeedbackItem{ClaimedEpisode: "e", ClaimedPreset: "p", ClaimedAt: "t", ClaimedPRNumber: 1, ClaimedPRURL: "u"}
	it.releaseClaim()
	if it.ClaimedEpisode+it.ClaimedPreset+it.ClaimedAt+it.ClaimedPRURL != "" || it.ClaimedPRNumber != 0 {
		t.Fatalf("releaseClaim left %+v", it)
	}
}
