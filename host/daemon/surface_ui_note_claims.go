package daemon

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/assistantail"
	"github.com/sunholo-data/ailang-world/host/episodeguard"
)

// UI notes are handed to one episode at a time and resolved only when that episode's
// PR is confirmed merged and its final message says it addressed them. This file
// gathers the facts; assistantail/policy.ail decides.

// uiNoteSweepSeconds spaces the GitHub lookups for claimed notes.
const uiNoteSweepSeconds = 300

func (it *surfaceUIFeedbackItem) releaseClaim() {
	it.ClaimedEpisode, it.ClaimedPreset, it.ClaimedAt = "", "", ""
	it.ClaimedPRNumber, it.ClaimedPRURL = 0, ""
}

func (d *Daemon) readUINotes() ([]surfaceUIFeedbackItem, error) {
	path := d.uiFeedbackPath()
	if path == "" {
		return nil, nil
	}
	d.uiFeedbackMu.Lock()
	defer d.uiFeedbackMu.Unlock()
	return readUIFeedbackLocked(path)
}

// updateUINotes rewrites the notes file when change reports that it changed any note.
func (d *Daemon) updateUINotes(change func(*surfaceUIFeedbackItem) bool) error {
	path := d.uiFeedbackPath()
	if path == "" {
		return nil
	}
	d.uiFeedbackMu.Lock()
	defer d.uiFeedbackMu.Unlock()
	items, err := readUIFeedbackLocked(path)
	if err != nil {
		return err
	}
	changed := false
	for i := range items {
		if change(&items[i]) {
			changed = true
		}
	}
	if !changed {
		return nil
	}
	return writeUIFeedbackAtomicLocked(path, items)
}

func (d *Daemon) claimUINotes(episode, preset string, ids []string, now time.Time) error {
	if len(ids) == 0 {
		return nil
	}
	given := make(map[string]bool, len(ids))
	for _, id := range ids {
		given[id] = true
	}
	at := now.UTC().Format(time.RFC3339)
	return d.updateUINotes(func(it *surfaceUIFeedbackItem) bool {
		if !given[it.ID] || it.Status != "open" {
			return false
		}
		it.releaseClaim()
		it.ClaimedEpisode, it.ClaimedPreset, it.ClaimedAt = episode, preset, at
		return true
	})
}

func (d *Daemon) releaseUINoteClaims(episode string) error {
	return d.updateUINotes(func(it *surfaceUIFeedbackItem) bool {
		if episode == "" || it.ClaimedEpisode != episode {
			return false
		}
		it.releaseClaim()
		return true
	})
}

func (d *Daemon) recordUINotePR(episode string, number int, url string) error {
	if number <= 0 {
		return nil
	}
	return d.updateUINotes(func(it *surfaceUIFeedbackItem) bool {
		if it.ClaimedEpisode != episode || (it.ClaimedPRNumber == number && it.ClaimedPRURL == url) {
			return false
		}
		it.ClaimedPRNumber, it.ClaimedPRURL = number, url
		return true
	})
}

// uiNoteCandidates projects notes for policy, with the live status of each claim.
func (d *Daemon) uiNoteCandidates(ctx context.Context, items []surfaceUIFeedbackItem, now time.Time) ([]assistantail.UINoteCandidate, error) {
	statuses := map[string]string{}
	prOpen := map[string]bool{}
	for _, it := range items {
		if it.Status == "open" && it.ClaimedEpisode != "" {
			statuses[it.ClaimedEpisode] = ""
		}
	}
	if len(statuses) > 0 {
		episodes, _, _, err := d.collectAssistantEpisodesStrict(ctx)
		if err != nil {
			return nil, err
		}
		for _, ep := range episodes {
			if _, claimed := statuses[ep.ID]; claimed {
				statuses[ep.ID] = ep.Status
			}
		}
		// An episode is not listed until its session is minted, and drops off the list
		// once it is old. The launch and schedule records cover both ends.
		launches, err := episodeguard.ListLaunches(d.credentialsPath)
		if err != nil {
			return nil, err
		}
		for _, l := range launches {
			if status, claimed := statuses[l.EpisodeID]; claimed && status == "" && l.State == "launching" && now.Unix()-l.StartedAt <= episodeguard.PendingWindowSeconds {
				statuses[l.EpisodeID] = "running"
			}
		}
		if d.schedules != nil {
			for _, rec := range d.schedules.List() {
				if _, claimed := statuses[rec.ActiveEpisode]; claimed {
					statuses[rec.ActiveEpisode] = "running"
				}
				if _, claimed := statuses[rec.AwaitingReviewEpisode]; claimed {
					statuses[rec.AwaitingReviewEpisode] = "awaiting_review"
				}
			}
		}
		for ep, status := range statuses {
			if status == "" && d.episodeHasPendingReview(ctx, ep) {
				statuses[ep] = "awaiting_review"
			}
		}
		for _, it := range items {
			ep := it.ClaimedEpisode
			if _, claimed := statuses[ep]; !claimed || it.Status != "open" {
				continue
			}
			// reconcileUINoteClaims drops the claim once the PR is merged or closed, so a
			// claim that still names a PR is unsettled.
			number, _ := d.uiNotePR(ctx, it)
			prOpen[ep] = prOpen[ep] || number > 0
		}
	}
	out := make([]assistantail.UINoteCandidate, 0, len(items))
	for _, it := range items {
		out = append(out, assistantail.UINoteCandidate{
			ID: it.ID, Status: it.Status, Sentiment: it.Sentiment,
			ClaimedEpisode:       it.ClaimedEpisode,
			ClaimedEpisodeStatus: statuses[it.ClaimedEpisode],
			ClaimedPROpen:        prOpen[it.ClaimedEpisode],
		})
	}
	return out, nil
}

// uiNotePR finds the PR for a claimed note: the one scheduler delivery recorded, or
// the one in the episode's finish record when an operator finished it.
func (d *Daemon) uiNotePR(ctx context.Context, it surfaceUIFeedbackItem) (int, string) {
	if it.ClaimedPRNumber > 0 {
		return it.ClaimedPRNumber, it.ClaimedPRURL
	}
	if d.store == nil {
		return 0, ""
	}
	fin, err := d.readEpisodeFinish(ctx, it.ClaimedEpisode)
	if err != nil || fin == nil {
		return 0, ""
	}
	return fin.PR.Number, fin.PR.URL
}

func (d *Daemon) uiNotePRState(ctx context.Context, it surfaceUIFeedbackItem, number int) string {
	repoDir, _ := d.presetRepoAndBase(it.ClaimedPreset)
	return missionPRState(ctx, repoDir, number)
}

func (d *Daemon) selectUINotes(ctx context.Context, spec approval.ScheduleSpec, items []surfaceUIFeedbackItem, now time.Time) (assistantail.UINotesSelectResult, error) {
	notes, err := d.uiNoteCandidates(ctx, items, now)
	if err != nil {
		return assistantail.UINotesSelectResult{}, err
	}
	return assistantail.EvaluateUINotesSelect(ctx, d.resolveAssistantAilangBin(), assistantail.UINotesSelectInput{
		TargetsSurfaceUI:   scheduleTargetsSurfaceUI(spec),
		SkipWithoutOpenBad: spec.SkipWithoutOpenBadUINotes,
		Notes:              notes,
	})
}

func (d *Daemon) uiNotesScheduleShouldRun(ctx context.Context, spec approval.ScheduleSpec, now time.Time) (bool, string, error) {
	items, err := d.readUINotes()
	if err != nil {
		return false, "", err
	}
	res, err := d.selectUINotes(ctx, spec, items, now)
	return res.ShouldRun, res.SkipReason, err
}

// actionableUIFeedbackForPrompt returns the notes section for a new episode and the
// IDs of the "bad" notes in it, leaving out notes another episode still holds.
func (d *Daemon) actionableUIFeedbackForPrompt(ctx context.Context, now time.Time) (string, []string, error) {
	items, err := d.readUINotes()
	if err != nil || len(items) == 0 {
		return "", nil, err
	}
	res, err := d.selectUINotes(ctx, approval.ScheduleSpec{}, items, now)
	if err != nil {
		return "", nil, err
	}
	selectable := make(map[string]bool, len(res.SelectableIDs))
	for _, id := range res.SelectableIDs {
		selectable[id] = true
	}
	section, given := formatUIFeedbackForPrompt(items, selectable)
	return section, given, nil
}

// uiNoteClaimText is the last thing the episode's agent said.
func (d *Daemon) uiNoteClaimText(ctx context.Context, episode string, now time.Time) (string, error) {
	start, err := d.readEpisodeStart(ctx, episode)
	if err != nil {
		return "", err
	}
	if start == nil {
		return "", fmt.Errorf("no start record for %s", filepath.Base(episode))
	}
	turns := d.readEpisodeConversation(ctx, start, "", now).Messages
	for i := len(turns) - 1; i >= 0; i-- {
		if turns[i].Role == "assistant" && strings.TrimSpace(turns[i].Text) != "" {
			return turns[i].Text, nil
		}
	}
	return "", nil
}

// reconcileUINoteClaims settles claims whose PR has been merged or closed.
func (d *Daemon) reconcileUINoteClaims(ctx context.Context, now time.Time) {
	if now.Unix() < d.uiNoteSweepAfter {
		return
	}
	d.uiNoteSweepAfter = now.Unix() + uiNoteSweepSeconds
	items, err := d.readUINotes()
	if err != nil {
		fmt.Fprintf(d.errLog, "ailang-worldd: read UI notes failed: %v\n", err)
		return
	}
	byEpisode := map[string][]surfaceUIFeedbackItem{}
	for _, it := range items {
		if it.Status == "open" && it.ClaimedEpisode != "" {
			byEpisode[it.ClaimedEpisode] = append(byEpisode[it.ClaimedEpisode], it)
		}
	}
	for episode, claimed := range byEpisode {
		if ctx.Err() != nil {
			return
		}
		if err := d.settleUINoteClaims(ctx, episode, claimed, now); err != nil {
			fmt.Fprintf(d.errLog, "ailang-worldd: settle UI notes for %s failed: %v\n", episode, err)
		}
	}
}

func (d *Daemon) settleUINoteClaims(ctx context.Context, episode string, claimed []surfaceUIFeedbackItem, now time.Time) error {
	number, url := d.uiNotePR(ctx, claimed[0])
	state := d.uiNotePRState(ctx, claimed[0], number)
	if state != "MERGED" && state != "CLOSED" {
		return nil
	}
	in := assistantail.UINotesResolutionInput{EpisodeID: episode, PRMerged: state == "MERGED"}
	if in.PRMerged {
		text, err := d.uiNoteClaimText(ctx, episode, now)
		if err != nil {
			return err
		}
		in.ClaimText = text
	}
	for _, it := range claimed {
		in.GivenNoteIDs = append(in.GivenNoteIDs, it.ID)
		in.Notes = append(in.Notes, assistantail.UINoteCandidate{
			ID: it.ID, Status: it.Status, Sentiment: it.Sentiment, ClaimedEpisode: episode})
	}
	res, err := assistantail.EvaluateUINotesResolution(ctx, d.resolveAssistantAilangBin(), in)
	if err != nil {
		return err
	}
	resolve, release := map[string]bool{}, map[string]bool{}
	for _, id := range res.ResolveIDs {
		resolve[id] = true
	}
	for _, id := range res.ReleaseClaimIDs {
		release[id] = true
	}
	return d.updateUINotes(func(it *surfaceUIFeedbackItem) bool {
		// Re-read under the lock: an operator may have changed the note meanwhile.
		if it.ClaimedEpisode != episode || it.Status != "open" || (!resolve[it.ID] && !release[it.ID]) {
			return false
		}
		if resolve[it.ID] {
			it.Status, it.ResolvedAt = "resolved", now.UTC().Format(time.RFC3339)
			it.ResolvedEpisode, it.ResolvedPRURL = episode, url
		}
		it.releaseClaim()
		return true
	})
}
