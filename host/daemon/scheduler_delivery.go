package daemon

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/schedule"
	"github.com/sunholo-data/ailang-world/host/toolprobe"
	"github.com/sunholo-data/ailang-world/host/worktree"
)

type schedulerDeliveryResult struct {
	CommitSHA   string
	Status      string
	PRNumber    int
	PRURL       string
	Note        string
	NeedsReview bool
}

func effectiveBranchMode(spec approval.ScheduleSpec) string {
	if strings.TrimSpace(spec.BranchMode) == "" {
		return approval.BranchModeFresh
	}
	return spec.BranchMode
}

func effectiveDeliveryMode(spec approval.ScheduleSpec) string {
	if strings.TrimSpace(spec.DeliveryMode) == "" {
		return approval.DeliveryModeWorktreeOnly
	}
	return spec.DeliveryMode
}

func missionBranchForSpec(spec approval.ScheduleSpec) string {
	if b := strings.TrimSpace(spec.MissionBranch); b != "" {
		return b
	}
	return "world/mission/" + spec.ID
}

func shortCommitSHA(sha string) string {
	if len(sha) > 12 {
		return sha[:12]
	}
	return sha
}

func (d *Daemon) presetRepoAndBase(preset string) (repoDir, baseBranch string) {
	if d == nil || d.presetsDir == "" || !isValidLaunchPresetName(preset) {
		return "", ""
	}
	absPresetsDir, err := filepath.Abs(d.presetsDir)
	if err != nil {
		return "", ""
	}
	presetPath := filepath.Join(absPresetsDir, preset+".json")
	rel, err := filepath.Rel(absPresetsDir, presetPath)
	if err != nil || !filepath.IsLocal(rel) || strings.HasPrefix(rel, "..") {
		return "", ""
	}
	raw, err := os.ReadFile(presetPath)
	if err != nil {
		return "", ""
	}
	var parsed struct {
		Repo string `json:"repo"`
		Base string `json:"base"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", ""
	}
	repoDir = strings.TrimSpace(parsed.Repo)
	if strings.HasPrefix(repoDir, "~/") {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			repoDir = filepath.Join(home, repoDir[2:])
		}
	}
	return repoDir, strings.TrimSpace(parsed.Base)
}

// missionPRState queries GitHub via `gh pr view <num> --json state` and returns
// "OPEN", "MERGED", "CLOSED", or "" (fail-soft on error or offline).
func missionPRState(ctx context.Context, repoDir string, prNum int) string {
	if prNum <= 0 || strings.TrimSpace(repoDir) == "" {
		return ""
	}
	out, err := runGH(ctx, repoDir, "pr", "view", strconv.Itoa(prNum), "--json", "state")
	if err != nil {
		return ""
	}
	var parsed struct {
		State string `json:"state"`
	}
	if err := json.Unmarshal(out, &parsed); err != nil {
		return ""
	}
	switch strings.ToUpper(strings.TrimSpace(parsed.State)) {
	case "OPEN":
		return "OPEN"
	case "MERGED":
		return "MERGED"
	case "CLOSED":
		return "CLOSED"
	default:
		return ""
	}
}

// resetLocalMissionBranch deletes a stale local mission branch (best-effort,
// ignoring errors if already absent) so the next fire launches a fresh branch
// from origin/<base>.
func resetLocalMissionBranch(ctx context.Context, repoDir, missionBranch string) {
	if strings.TrimSpace(repoDir) == "" || strings.TrimSpace(missionBranch) == "" {
		return
	}
	_, _ = worktree.Output(ctx, "git", []string{"-C", repoDir, "branch", "-D", missionBranch})
}

// missionBranchExists reports whether missionBranch already exists in the
// preset's repository (so `branch_mode: "continue"` should pass `--branch` on
// the next launch). If a prior PR for the mission has already been merged or
// closed on GitHub, the stale local branch is deleted best-effort and false is
// returned so the next fire branches off fresh origin/<base>. When no local git
// repo is configured (e.g. in pure unit tests), it falls back to whether a
// prior mission commit was recorded.
func (d *Daemon) missionBranchExists(ctx context.Context, rec schedule.ScheduleRecord, missionBranch string) bool {
	repoDir, _ := d.presetRepoAndBase(rec.Spec.Preset)
	if repoDir != "" {
		if _, err := os.Stat(repoDir); err == nil {
			if _, err := worktree.Output(ctx, "git", []string{"-C", repoDir, "show-ref", "--verify", "refs/heads/" + missionBranch}); err != nil {
				return false
			}
			if rec.LastPRNumber > 0 {
				state := missionPRState(ctx, repoDir, rec.LastPRNumber)
				if state == "MERGED" || state == "CLOSED" {
					resetLocalMissionBranch(ctx, repoDir, missionBranch)
					return false
				}
			}
			return true
		}
	}
	return strings.TrimSpace(rec.LastMissionCommit) != ""
}

// isAllowedPathsDowngradeNote reports whether a recorded delivery downgrade note
// indicates a delivery_guardrails.allowed_paths refusal.
func isAllowedPathsDowngradeNote(note string) bool {
	return strings.Contains(strings.ToLower(note), "outside allowed_paths")
}

type prDiffSummary struct {
	IsDraft      *bool
	Files        []string
	ChangedFiles int
	Additions    int
	Deletions    int
	Complete     bool
}

func (s prDiffSummary) totalLines() int {
	return s.Additions + s.Deletions
}

// fetchPRDiffSummary queries GitHub for the live PR's draft state, changed file
// paths, and total changed lines. If GitHub's returned files list is empty or
// truncated relative to changedFiles, Complete is false so callers fail closed.
func fetchPRDiffSummary(ctx context.Context, repoDir string, prNum int) (prDiffSummary, error) {
	if prNum <= 0 || strings.TrimSpace(repoDir) == "" {
		return prDiffSummary{}, fmt.Errorf("invalid PR diff lookup args")
	}
	out, err := runGH(ctx, repoDir, "pr", "view", strconv.Itoa(prNum), "--json", "isDraft,files,changedFiles,additions,deletions")
	if err != nil {
		return prDiffSummary{}, err
	}
	// Distinguish explicit zeros (e.g. binary files) from missing or null
	// counts. A malformed gh response is a lookup error so the scheduler
	// can retry without consuming the allowed_paths change.
	type counts struct {
		Additions *int `json:"additions"`
		Deletions *int `json:"deletions"`
	}
	var parsed struct {
		counts
		IsDraft *bool `json:"isDraft"`
		Files   []struct {
			counts
			Path string `json:"path"`
		} `json:"files"`
		ChangedFiles int `json:"changedFiles"`
	}
	if err := json.Unmarshal(out, &parsed); err != nil {
		return prDiffSummary{}, err
	}
	if parsed.Additions == nil || parsed.Deletions == nil {
		return prDiffSummary{}, fmt.Errorf("missing PR line counts")
	}
	additions, deletions := *parsed.Additions, *parsed.Deletions
	if additions < 0 || deletions < 0 || additions > math.MaxInt-deletions {
		return prDiffSummary{}, fmt.Errorf("invalid PR line counts")
	}
	files := make([]string, 0, len(parsed.Files))
	// Subtract from the reported totals to avoid overflow while checking
	// that the two views of the diff agree.
	addLeft, delLeft := additions, deletions
	for _, f := range parsed.Files {
		if strings.TrimSpace(f.Path) == "" {
			break
		}
		if f.Additions == nil || f.Deletions == nil ||
			*f.Additions < 0 || *f.Additions > addLeft ||
			*f.Deletions < 0 || *f.Deletions > delLeft {
			return prDiffSummary{}, fmt.Errorf("invalid PR file line counts")
		}
		addLeft -= *f.Additions
		delLeft -= *f.Deletions
		files = append(files, f.Path)
	}
	complete := len(files) > 0 && len(files) == len(parsed.Files) && len(files) == parsed.ChangedFiles
	if complete && (addLeft != 0 || delLeft != 0) {
		return prDiffSummary{}, fmt.Errorf("PR line counts disagree with file list")
	}
	return prDiffSummary{
		IsDraft:      parsed.IsDraft,
		Files:        files,
		ChangedFiles: parsed.ChangedFiles,
		Additions:    additions,
		Deletions:    deletions,
		Complete:     complete,
	}, nil
}

// reconcileDowngradedPR re-evaluates an open PR that was downgraded to draft
// because of an allowed_paths refusal after delivery_guardrails.allowed_paths
// changed. It follows the Z3-verified DowngradedPRPromotionAction law.
func (d *Daemon) reconcileDowngradedPR(ctx context.Context, rec schedule.ScheduleRecord, repoDir, baseBranch string, nowUTC time.Time) (schedule.ScheduleRecord, bool) {
	if authCtx, err := d.withRepoGitHubAuth(ctx, repoDir, "origin", true); err != nil {
		fmt.Fprintf(d.errLog, "ailang-worldd: scheduler reconcile %s github app auth failed: %v\n", rec.Spec.ID, err)
		return rec, false
	} else {
		ctx = authCtx
	}
	diff, err := fetchPRDiffSummary(ctx, repoDir, rec.LastPRNumber)
	if err != nil {
		return rec, false
	}

	staticGuardrails := rec.Spec.DeliveryGuardrails
	staticGuardrails.RequireGreenCI = false
	guardrailsAllowed := false
	guardrailReason := "PR file list incomplete or truncated; manual review required"
	if diff.Complete {
		guardrailsAllowed, guardrailReason = approval.EvaluateDeliveryGuardrails(staticGuardrails, diff.Files, diff.totalLines(), true)
	}

	ciStatus := ""
	noChecksClean := false
	if diff.Complete && guardrailsAllowed {
		ciStatus = classifyPRChecks(ctx, repoDir, rec.LastPRNumber)
		if ciStatus == "pending" && rec.Spec.AllowAutonomous {
			noChecksClean = prMergeStateCleanWithNoChecks(ctx, repoDir, rec.LastPRNumber, nowUTC)
		}
	}

	action := schedule.DowngradedPRPromotionAction(diff.Complete, guardrailsAllowed, ciStatus, noChecksClean)
	switch action {
	case schedule.DowngradedActionKeepDraftGuardrails:
		_ = d.schedules.RecordDelivery(
			rec.Spec.ID,
			"",
			"downgraded_to_draft",
			rec.LastPRNumber,
			rec.LastPRURL,
			guardrailReason,
			nowUTC,
		)
		if updated, ok := d.schedules.Get(rec.Spec.ID); ok {
			return updated, false
		}
		return rec, false

	case schedule.DowngradedActionKeepDraftCIFailed:
		_ = d.schedules.RecordDelivery(
			rec.Spec.ID,
			"",
			"downgraded_to_draft",
			rec.LastPRNumber,
			rec.LastPRURL,
			"CI checks failed (require_green_ci)",
			nowUTC,
		)
		if updated, ok := d.schedules.Get(rec.Spec.ID); ok {
			return updated, false
		}
		return rec, false

	case schedule.DowngradedActionReadyAndMerge:
		if diff.IsDraft == nil || *diff.IsDraft {
			if _, err := runGH(ctx, repoDir, "pr", "ready", strconv.Itoa(rec.LastPRNumber)); err != nil {
				return rec, false
			}
		}
		if _, err := runGH(ctx, repoDir, "pr", "merge", strconv.Itoa(rec.LastPRNumber), "--squash", "--delete-branch"); err != nil {
			_ = d.schedules.RecordDelivery(
				rec.Spec.ID,
				"",
				"awaiting_ci",
				rec.LastPRNumber,
				rec.LastPRURL,
				fmt.Sprintf("PR #%d promoted after allowed_paths re-check; awaiting merge (%v)", rec.LastPRNumber, err),
				nowUTC,
			)
			if updated, ok := d.schedules.Get(rec.Spec.ID); ok {
				return updated, false
			}
			return rec, false
		}
		if baseBranch != "" {
			_, _ = gitOutputWithAuth(ctx, []string{"-C", repoDir, "fetch", "origin", baseBranch})
			_, _ = worktree.Output(ctx, "git", []string{"-C", repoDir, "merge", "--ff-only", "origin/" + baseBranch})
		}
		_ = d.schedules.RecordDelivery(
			rec.Spec.ID,
			"",
			"merged",
			rec.LastPRNumber,
			rec.LastPRURL,
			fmt.Sprintf("squash-merged PR #%d on green CI after allowed_paths re-check", rec.LastPRNumber),
			nowUTC,
		)
		if effectiveBranchMode(rec.Spec) == approval.BranchModeContinue && rec.ActiveEpisode == "" {
			resetLocalMissionBranch(ctx, repoDir, missionBranchForSpec(rec.Spec))
		}
		if rec.AwaitingReviewEpisode != "" {
			if updated, err := d.schedules.SetAwaitingReview(rec.Spec.ID, "", nowUTC); err == nil {
				return updated, true
			}
		}
		if updated, ok := d.schedules.Get(rec.Spec.ID); ok {
			return updated, true
		}
		rec.AwaitingReviewEpisode = ""
		return rec, true

	default: // schedule.DowngradedActionReadyAndArmAuto
		if diff.IsDraft == nil || *diff.IsDraft {
			if _, err := runGH(ctx, repoDir, "pr", "ready", strconv.Itoa(rec.LastPRNumber)); err != nil {
				return rec, false
			}
		}
		if _, err := runGH(ctx, repoDir, "pr", "merge", strconv.Itoa(rec.LastPRNumber), "--auto", "--squash", "--delete-branch"); err != nil {
			_ = d.schedules.RecordDelivery(
				rec.Spec.ID,
				"",
				"awaiting_ci",
				rec.LastPRNumber,
				rec.LastPRURL,
				fmt.Sprintf("PR #%d promoted after allowed_paths re-check; awaiting green CI", rec.LastPRNumber),
				nowUTC,
			)
			if updated, ok := d.schedules.Get(rec.Spec.ID); ok {
				return updated, false
			}
			return rec, false
		}
		_ = d.schedules.RecordDelivery(
			rec.Spec.ID,
			"",
			"auto_merge_armed",
			rec.LastPRNumber,
			rec.LastPRURL,
			fmt.Sprintf("auto-merge armed on PR #%d after allowed_paths re-check", rec.LastPRNumber),
			nowUTC,
		)
		if rec.AwaitingReviewEpisode != "" {
			if updated, err := d.schedules.SetAwaitingReview(rec.Spec.ID, "", nowUTC); err == nil {
				return updated, true
			}
		}
		if updated, ok := d.schedules.Get(rec.Spec.ID); ok {
			return updated, true
		}
		rec.AwaitingReviewEpisode = ""
		return rec, true
	}
}

// reconcileAwaitingCIPR checks whether a schedule's open PR has since been
// merged or closed on GitHub — or, for `awaiting_ci` `auto_merge_on_green_ci`
// schedules on repos where `gh pr merge --auto` is unavailable (no branch
// protection rule), directly squash-merges the open PR once all CI checks are
// green. For an open `downgraded_to_draft` PR that was refused solely by
// `allowed_paths`, it also re-checks delivery_guardrails whenever
// `allowed_paths` changes and promotes the PR out of draft when it now passes.
// When `AwaitingReviewEpisode` is set, it reconciles `awaiting_ci`,
// `downgraded_to_draft`, and `draft_pr` PRs and clears `awaiting_review_episode`
// on resolution. When `AwaitingReviewEpisode` is empty (hands-free schedules),
// it reconciles `awaiting_ci` PRs and changed-allowed_paths `downgraded_to_draft`
// PRs non-blockingly. When resolved, it updates delivery state (marking
// "merged", "closed", or "auto_merge_armed"), deletes any stale local mission
// branch for `branch_mode: "continue"` when idle, and returns the updated
// record with resolved=true.
func (d *Daemon) reconcileAwaitingCIPR(ctx context.Context, rec schedule.ScheduleRecord, nowUTC time.Time) (schedule.ScheduleRecord, bool) {
	if rec.LastOutcome == schedule.OutcomeFailed || rec.LastPRNumber <= 0 {
		return rec, false
	}
	currentAllowedPathsSHA := schedule.AllowedPathsDigest(rec.Spec.DeliveryGuardrails.AllowedPaths)
	allowedPathsChanged := schedule.AllowedPathsDigestChanged(rec.LastDeliveryAllowedPathsSHA, currentAllowedPathsSHA)
	recheckDowngraded := schedule.DowngradedPRRecheckAllowed(
		rec.LastOutcome,
		effectiveDeliveryMode(rec.Spec),
		rec.Spec.AllowAutonomous,
		rec.LastDeliveryStatus,
		rec.LastPRNumber,
		isAllowedPathsDowngradeNote(rec.LastDeliveryNote),
		allowedPathsChanged,
	)
	if rec.AwaitingReviewEpisode == "" {
		if rec.LastDeliveryStatus != "awaiting_ci" && !recheckDowngraded {
			return rec, false
		}
	} else {
		switch rec.LastDeliveryStatus {
		case "awaiting_ci", "downgraded_to_draft", "draft_pr":
		default:
			return rec, false
		}
	}
	repoDir, baseBranch := d.presetRepoAndBase(rec.Spec.Preset)
	if repoDir == "" {
		return rec, false
	}
	if _, err := os.Stat(repoDir); err != nil {
		return rec, false
	}
	if authCtx, err := d.withRepoGitHubAuth(ctx, repoDir, "origin", true); err != nil {
		fmt.Fprintf(d.errLog, "ailang-worldd: scheduler reconcile %s github app auth failed: %v\n", rec.Spec.ID, err)
		return rec, false
	} else {
		ctx = authCtx
	}
	state := missionPRState(ctx, repoDir, rec.LastPRNumber)
	if state == "OPEN" && recheckDowngraded {
		return d.reconcileDowngradedPR(ctx, rec, repoDir, baseBranch, nowUTC)
	}
	directMerged := false
	if state == "OPEN" && rec.LastDeliveryStatus == "awaiting_ci" && effectiveDeliveryMode(rec.Spec) == approval.DeliveryModeAutoMergeOnGreen {
		checks := classifyPRChecks(ctx, repoDir, rec.LastPRNumber)
		noChecksClean := false
		if checks == "pending" && rec.Spec.AllowAutonomous {
			noChecksClean = prMergeStateCleanWithNoChecks(ctx, repoDir, rec.LastPRNumber, nowUTC)
		}
		if checks == "green" || noChecksClean {
			if _, err := runGH(ctx, repoDir, "pr", "merge", strconv.Itoa(rec.LastPRNumber), "--squash", "--delete-branch"); err == nil {
				state = "MERGED"
				directMerged = true
				if baseBranch != "" {
					_, _ = gitOutputWithAuth(ctx, []string{"-C", repoDir, "fetch", "origin", baseBranch})
					_, _ = worktree.Output(ctx, "git", []string{"-C", repoDir, "merge", "--ff-only", "origin/" + baseBranch})
				}
			}
		}
	}
	if state != "MERGED" && state != "CLOSED" {
		return rec, false
	}
	switch state {
	case "MERGED":
		note := fmt.Sprintf("PR #%d merged on GitHub", rec.LastPRNumber)
		if directMerged {
			note = fmt.Sprintf("squash-merged PR #%d on green CI", rec.LastPRNumber)
		}
		_ = d.schedules.RecordDelivery(
			rec.Spec.ID,
			"",
			"merged",
			rec.LastPRNumber,
			rec.LastPRURL,
			note,
			nowUTC,
		)
	case "CLOSED":
		_ = d.schedules.RecordDelivery(
			rec.Spec.ID,
			"",
			"closed",
			rec.LastPRNumber,
			rec.LastPRURL,
			fmt.Sprintf("PR #%d closed on GitHub", rec.LastPRNumber),
			nowUTC,
		)
	}
	if effectiveBranchMode(rec.Spec) == approval.BranchModeContinue && rec.ActiveEpisode == "" {
		resetLocalMissionBranch(ctx, repoDir, missionBranchForSpec(rec.Spec))
	}
	if rec.AwaitingReviewEpisode != "" {
		if updated, err := d.schedules.SetAwaitingReview(rec.Spec.ID, "", nowUTC); err == nil {
			return updated, true
		}
	}
	if updated, ok := d.schedules.Get(rec.Spec.ID); ok {
		return updated, true
	}
	rec.AwaitingReviewEpisode = ""
	return rec, true
}

func (d *Daemon) runSchedulerDelivery(ctx context.Context, rec schedule.ScheduleRecord, episodeID string, now time.Time) (schedulerDeliveryResult, error) {
	if d.schedulerDeliveryRunner != nil {
		return d.schedulerDeliveryRunner(ctx, rec, episodeID, now)
	}
	return d.defaultSchedulerDeliveryRunner(ctx, rec, episodeID, now)
}

func (d *Daemon) defaultSchedulerDeliveryRunner(ctx context.Context, rec schedule.ScheduleRecord, episodeID string, _ time.Time) (schedulerDeliveryResult, error) {
	wtDir := d.episodeWorktreeDir(episodeID)
	if wtDir == "" {
		return schedulerDeliveryResult{Status: approval.DeliveryModeWorktreeOnly, Note: "workspace root not configured"}, nil
	}
	info, err := os.Stat(wtDir)
	if err != nil || !info.IsDir() {
		return schedulerDeliveryResult{Status: approval.DeliveryModeWorktreeOnly, Note: "episode worktree not found on disk"}, nil
	}

	branchMode := effectiveBranchMode(rec.Spec)
	deliveryMode := effectiveDeliveryMode(rec.Spec)
	repoDir, baseBranch := d.presetRepoAndBase(rec.Spec.Preset)

	// Use the same pathspec for all three operations. Verifier output alone
	// must not trigger a commit, and an episode may already have staged it.
	// A partial commit leaves those index entries and working files intact.
	const excludeResults = ":(top,exclude)tests/results/"
	statusOut, err := worktree.Output(ctx, "git", []string{"-C", wtDir, "status", "--porcelain", "--", ".", excludeResults})
	if err != nil {
		return schedulerDeliveryResult{}, fmt.Errorf("git status: %w", err)
	}
	committedDirty := false
	if strings.TrimSpace(statusOut) != "" {
		if _, err := worktree.Output(ctx, "git", []string{"-C", wtDir, "-c", "core.fsmonitor=false", "add", "-A", "--", ".", excludeResults}); err != nil {
			return schedulerDeliveryResult{}, fmt.Errorf("git add: %w", err)
		}
		commitMsg := fmt.Sprintf(
			"mission(%s): episode %s\n\nWorld-Provenance: schedule=%s episode=%s preset=%s\n",
			rec.Spec.ID, episodeID, rec.Spec.ID, episodeID, rec.Spec.Preset,
		)
		if _, err := worktree.Output(ctx, "git", []string{
			"-C", wtDir,
			"-c", "core.fsmonitor=false",
			"-c", "core.hooksPath=/dev/null",
			"-c", "user.name=AILANG World Scheduler",
			"-c", "user.email=ailang-world@invalid",
			"commit", "-m", commitMsg, "--only", "--", ".", excludeResults,
		}); err != nil {
			return schedulerDeliveryResult{}, fmt.Errorf("git commit: %w", err)
		}
		committedDirty = true
	}

	headOut, err := worktree.Output(ctx, "git", []string{"-C", wtDir, "rev-parse", "HEAD"})
	if err != nil {
		return schedulerDeliveryResult{}, fmt.Errorf("git rev-parse HEAD: %w", err)
	}
	headSHA := strings.TrimSpace(headOut)

	pushBranch := ""
	if branchMode == approval.BranchModeContinue {
		missionBranch := missionBranchForSpec(rec.Spec)
		// Detach HEAD if this worktree currently holds missionBranch so the next
		// scheduled episode can check out --branch <missionBranch> cleanly.
		if curRef, err := worktree.Output(ctx, "git", []string{"-C", wtDir, "symbolic-ref", "--short", "HEAD"}); err == nil {
			if strings.TrimSpace(curRef) == missionBranch {
				if _, err := worktree.Output(ctx, "git", []string{"-C", wtDir, "checkout", "--detach", "HEAD"}); err != nil {
					return schedulerDeliveryResult{CommitSHA: headSHA}, fmt.Errorf("git checkout --detach: %w", err)
				}
			}
		}
		if _, err := worktree.Output(ctx, "git", []string{"-C", wtDir, "update-ref", "refs/heads/" + missionBranch, headSHA}); err != nil {
			return schedulerDeliveryResult{CommitSHA: headSHA}, fmt.Errorf("git update-ref %s: %w", missionBranch, err)
		}
		pushBranch = missionBranch
		if deliveryMode == approval.DeliveryModeWorktreeOnly {
			return schedulerDeliveryResult{
				CommitSHA: headSHA,
				Status:    "chained",
				Note:      fmt.Sprintf("advanced %s to %s", missionBranch, shortCommitSHA(headSHA)),
			}, nil
		}
	}

	if deliveryMode == approval.DeliveryModeWorktreeOnly {
		return schedulerDeliveryResult{
			CommitSHA: headSHA,
			Status:    approval.DeliveryModeWorktreeOnly,
			Note:      "changes retained in episode worktree",
		}, nil
	}

	if !committedDirty {
		if ahead, ok := cloudCommitsAheadOfBase(ctx, wtDir, baseBranch, headSHA); ok && ahead == 0 {
			return schedulerDeliveryResult{
				CommitSHA: headSHA,
				Status:    "no_changes",
				Note:      fmt.Sprintf("no commits ahead of %s", baseBranch),
			}, nil
		}
	}

	if pushBranch == "" {
		if curRef, err := worktree.Output(ctx, "git", []string{"-C", wtDir, "symbolic-ref", "--short", "HEAD"}); err == nil && strings.TrimSpace(curRef) != "" {
			pushBranch = strings.TrimSpace(curRef)
		} else {
			pushBranch = "world/" + episodeID
		}
	}

	authCtx, err := d.withRepoGitHubAuth(ctx, wtDir, "origin", true)
	if err != nil {
		return schedulerDeliveryResult{CommitSHA: headSHA}, err
	}
	ctx = authCtx

	forceDraft := deliveryMode == approval.DeliveryModeAutoMergeOnGreen && !schedule.DeliveryAutoMergeAllowed(rec.LastOutcome, deliveryMode)
	var prNum int
	var prURL string
	if forceDraft {
		prNum, prURL, err = lookupScheduledPR(ctx, wtDir, pushBranch, true)
		if err != nil {
			return schedulerDeliveryResult{CommitSHA: headSHA}, err
		}
		if prNum > 0 {
			if _, err := runGH(ctx, wtDir, "pr", "ready", "--undo", strconv.Itoa(prNum)); err != nil {
				return schedulerDeliveryResult{CommitSHA: headSHA}, fmt.Errorf("gh pr ready --undo: %w", err)
			}
		}
	}

	// Push commit to origin via the scrubbed worktree seam.
	if _, err := gitOutputWithAuth(ctx, []string{
		"-C", wtDir,
		"-c", "core.hooksPath=/dev/null",
		"push", "-u", "origin", headSHA + ":refs/heads/" + pushBranch,
	}); err != nil {
		return schedulerDeliveryResult{CommitSHA: headSHA}, fmt.Errorf("git push %s: %w", pushBranch, err)
	}

	// Open or reuse an open PR for pushBranch via the scrubbed toolprobe site.
	if !forceDraft {
		prNum, prURL, _ = lookupScheduledPR(ctx, wtDir, pushBranch, false)
	}
	if prNum == 0 {
		prNum, prURL, err = createScheduledPR(ctx, wtDir, rec.Spec, episodeID, pushBranch, baseBranch, forceDraft || deliveryMode == approval.DeliveryModeAutoDraftPR)
		if err != nil {
			return schedulerDeliveryResult{CommitSHA: headSHA}, err
		}
	}
	if forceDraft {
		return schedulerDeliveryResult{CommitSHA: headSHA, PRNumber: prNum, PRURL: prURL,
			Status: "downgraded_to_draft", Note: "episode failed, review required", NeedsReview: true}, nil
	}

	if deliveryMode == approval.DeliveryModeAutoDraftPR {
		return schedulerDeliveryResult{
			CommitSHA: headSHA,
			Status:    "draft_pr",
			PRNumber:  prNum,
			PRURL:     prURL,
			Note:      fmt.Sprintf("draft PR #%d updated on %s", prNum, pushBranch),
		}, nil
	}

	// deliveryMode == approval.DeliveryModeAutoMergeOnGreen
	if !rec.Spec.AllowAutonomous {
		_, _ = runGH(ctx, wtDir, "pr", "ready", "--undo", strconv.Itoa(prNum))
		return schedulerDeliveryResult{
			CommitSHA:   headSHA,
			Status:      "downgraded_to_draft",
			PRNumber:    prNum,
			PRURL:       prURL,
			Note:        "auto_merge_on_green_ci requires allow_autonomous=true",
			NeedsReview: true,
		}, nil
	}

	changedFiles, changedLines, err := diffStatsAgainstBase(ctx, wtDir, baseBranch, headSHA)
	if err != nil {
		_, _ = runGH(ctx, wtDir, "pr", "ready", "--undo", strconv.Itoa(prNum))
		return schedulerDeliveryResult{
			CommitSHA:   headSHA,
			Status:      "downgraded_to_draft",
			PRNumber:    prNum,
			PRURL:       prURL,
			Note:        fmt.Sprintf("could not compute diff stats: %v", err),
			NeedsReview: true,
		}, nil
	}

	staticGuardrails := rec.Spec.DeliveryGuardrails
	staticGuardrails.RequireGreenCI = false
	if allowed, reason := approval.EvaluateDeliveryGuardrails(staticGuardrails, changedFiles, changedLines, true); !allowed {
		_, _ = runGH(ctx, wtDir, "pr", "ready", "--undo", strconv.Itoa(prNum))
		return schedulerDeliveryResult{
			CommitSHA:   headSHA,
			Status:      "downgraded_to_draft",
			PRNumber:    prNum,
			PRURL:       prURL,
			Note:        reason,
			NeedsReview: true,
		}, nil
	}

	switch classifyPRChecks(ctx, wtDir, prNum) {
	case "failed":
		_, _ = runGH(ctx, wtDir, "pr", "ready", "--undo", strconv.Itoa(prNum))
		return schedulerDeliveryResult{
			CommitSHA:   headSHA,
			Status:      "downgraded_to_draft",
			PRNumber:    prNum,
			PRURL:       prURL,
			Note:        "CI checks failed (require_green_ci)",
			NeedsReview: true,
		}, nil

	case "green":
		if _, err := runGH(ctx, wtDir, "pr", "merge", strconv.Itoa(prNum), "--squash", "--delete-branch"); err != nil {
			_, _ = runGH(ctx, wtDir, "pr", "ready", "--undo", strconv.Itoa(prNum))
			return schedulerDeliveryResult{
				CommitSHA:   headSHA,
				Status:      "downgraded_to_draft",
				PRNumber:    prNum,
				PRURL:       prURL,
				Note:        fmt.Sprintf("gh pr merge failed: %v", err),
				NeedsReview: true,
			}, nil
		}

		// Best-effort fast-forward local base branch after squash-merge.
		if repoDir != "" && baseBranch != "" {
			_, _ = gitOutputWithAuth(ctx, []string{"-C", repoDir, "fetch", "origin", baseBranch})
			_, _ = worktree.Output(ctx, "git", []string{"-C", repoDir, "merge", "--ff-only", "origin/" + baseBranch})
		}

		return schedulerDeliveryResult{
			CommitSHA: headSHA,
			Status:    "merged",
			PRNumber:  prNum,
			PRURL:     prURL,
			Note:      fmt.Sprintf("squash-merged PR #%d on green CI", prNum),
		}, nil

	default: // "pending"
		if _, err := runGH(ctx, wtDir, "pr", "merge", strconv.Itoa(prNum), "--auto", "--squash", "--delete-branch"); err != nil {
			return schedulerDeliveryResult{
				CommitSHA:   headSHA,
				Status:      "awaiting_ci",
				PRNumber:    prNum,
				PRURL:       prURL,
				Note:        fmt.Sprintf("PR #%d open awaiting green CI (gh pr merge --auto unavailable: %v)", prNum, err),
				NeedsReview: true,
			}, nil
		}
		return schedulerDeliveryResult{
			CommitSHA: headSHA,
			Status:    "auto_merge_armed",
			PRNumber:  prNum,
			PRURL:     prURL,
			Note:      fmt.Sprintf("auto-merge armed on PR #%d (will squash-merge on green CI)", prNum),
		}, nil
	}
}

func lookupScheduledPR(ctx context.Context, wtDir, pushBranch string, strict bool) (int, string, error) {
	listOut, err := runGH(ctx, wtDir, "pr", "list", "--head", pushBranch, "--state", "open", "--json", "number,url")
	if err != nil {
		if strict {
			return 0, "", fmt.Errorf("gh pr list: %w", err)
		}
		return 0, "", nil
	}
	var existing []struct {
		Number int    `json:"number"`
		URL    string `json:"url"`
	}
	if err := json.Unmarshal(listOut, &existing); err != nil || existing == nil ||
		(strict && len(existing) > 1) || (len(existing) > 0 && existing[0].Number <= 0) {
		if strict {
			return 0, "", fmt.Errorf("gh pr list: invalid open PR result")
		}
	} else if len(existing) > 0 {
		return existing[0].Number, existing[0].URL, nil
	}
	return 0, "", nil
}

func scheduledPRTitleAndBody(ctx context.Context, wtDir string, spec approval.ScheduleSpec, episodeID, pushBranch string) (title, body string) {
	title = fmt.Sprintf("mission(%s): %s", spec.ID, spec.Name)
	var commitBody string
	if wtDir != "" {
		ref := strings.TrimSpace(pushBranch)
		if ref == "" {
			ref = "HEAD"
		}
		out, err := worktree.Output(ctx, "git", []string{"-C", wtDir, "-c", "core.fsmonitor=false", "log", "-1", "--format=%s%x1e%b", ref})
		if err != nil && ref != "HEAD" {
			out, err = worktree.Output(ctx, "git", []string{"-C", wtDir, "-c", "core.fsmonitor=false", "log", "-1", "--format=%s%x1e%b", "HEAD"})
		}
		if err == nil {
			subject, rest, _ := strings.Cut(out, "\x1e")
			subject = strings.TrimSpace(subject)
			genericPrefix := fmt.Sprintf("mission(%s): episode ", spec.ID)
			if subject != "" && !strings.HasPrefix(subject, genericPrefix) {
				if len(subject) > 160 {
					subject = strings.TrimSpace(subject[:157]) + "..."
				}
				title = subject
			}
			commitBody = strings.TrimSpace(rest)
			if len(commitBody) > 4000 {
				commitBody = strings.TrimSpace(commitBody[:4000]) + "\n..."
			}
		}
	}
	var b strings.Builder
	if commitBody != "" {
		b.WriteString(commitBody)
		b.WriteString("\n\n---\n")
	}
	fmt.Fprintf(&b, "Automated scheduled delivery for `%s` (episode `%s`, preset `%s`).\n\nWorld-Provenance: schedule=%s episode=%s\n",
		spec.ID, episodeID, spec.Preset, spec.ID, episodeID)
	return title, b.String()
}

func prMergeStateCleanWithNoChecks(ctx context.Context, wtDir string, prNum int, nowUTC time.Time) bool {
	if prNum <= 0 {
		return false
	}
	out, err := runGH(ctx, wtDir, "pr", "view", strconv.Itoa(prNum), "--json", "isDraft,mergeStateStatus,statusCheckRollup,updatedAt")
	if err != nil {
		return false
	}
	var parsed struct {
		IsDraft           bool              `json:"isDraft"`
		MergeStateStatus  string            `json:"mergeStateStatus"`
		StatusCheckRollup []json.RawMessage `json:"statusCheckRollup"`
		UpdatedAt         string            `json:"updatedAt"`
	}
	if err := json.Unmarshal(out, &parsed); err != nil {
		return false
	}
	if parsed.IsDraft || len(parsed.StatusCheckRollup) != 0 || !strings.EqualFold(strings.TrimSpace(parsed.MergeStateStatus), "CLEAN") {
		return false
	}
	updated, err := time.Parse(time.RFC3339, strings.TrimSpace(parsed.UpdatedAt))
	if err != nil {
		return false
	}
	return nowUTC.Sub(updated) >= 3*time.Minute
}

func createScheduledPR(ctx context.Context, wtDir string, spec approval.ScheduleSpec, episodeID, pushBranch, baseBranch string, draft bool) (int, string, error) {
	title, body := scheduledPRTitleAndBody(ctx, wtDir, spec, episodeID, pushBranch)
	args := []string{"pr", "create", "--head", pushBranch, "--title", title, "--body", body}
	if baseBranch != "" {
		args = append(args, "--base", baseBranch)
	}
	if draft {
		args = append(args, "--draft")
	}
	createOut, err := runGH(ctx, wtDir, args...)
	if err != nil {
		return 0, "", fmt.Errorf("gh pr create: %w", err)
	}
	prURL := strings.TrimSpace(string(createOut))
	prNum := parsePRNumberFromURL(prURL)
	return prNum, prURL, nil
}

func parsePRNumberFromURL(prURL string) int {
	trimmed := strings.TrimRight(strings.TrimSpace(prURL), "/")
	idx := strings.LastIndex(trimmed, "/")
	if idx < 0 || idx+1 >= len(trimmed) {
		return 0
	}
	n, err := strconv.Atoi(trimmed[idx+1:])
	if err != nil || n <= 0 {
		return 0
	}
	return n
}

func diffStatsAgainstBase(ctx context.Context, wtDir, baseBranch, headSHA string) ([]string, int, error) {
	baseRef := baseBranch
	if baseRef == "" {
		baseRef = "HEAD~1"
	} else {
		if _, err := worktree.Output(ctx, "git", []string{"-C", wtDir, "rev-parse", "--verify", "origin/" + baseBranch}); err == nil {
			baseRef = "origin/" + baseBranch
		}
	}
	out, err := worktree.Output(ctx, "git", []string{"-C", wtDir, "diff", "--numstat", baseRef + "..." + headSHA})
	if err != nil {
		out, err = worktree.Output(ctx, "git", []string{"-C", wtDir, "diff", "--numstat", "HEAD~1", headSHA})
		if err != nil {
			return nil, 0, err
		}
	}
	return parseNumstat(out)
}

func parseNumstat(out string) ([]string, int, error) {
	var files []string
	totalLines := 0
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 3)
		if len(parts) != 3 {
			continue
		}
		if parts[0] != "-" {
			if n, err := strconv.Atoi(parts[0]); err == nil && n > 0 {
				totalLines += n
			}
		}
		if parts[1] != "-" {
			if n, err := strconv.Atoi(parts[1]); err == nil && n > 0 {
				totalLines += n
			}
		}
		files = append(files, parts[2])
	}
	return files, totalLines, nil
}

// classifyPRChecks inspects PR status checks via `gh pr view --json statusCheckRollup`
// and classifies the aggregate state as "green", "pending", or "failed".
// Brand-new PRs with no reported checks yet return "pending" (not "failed").
func classifyPRChecks(ctx context.Context, wtDir string, prNum int) string {
	if prNum <= 0 {
		return "pending"
	}
	out, err := runGH(ctx, wtDir, "pr", "view", strconv.Itoa(prNum), "--json", "statusCheckRollup")
	if err != nil {
		return "pending"
	}
	var parsed struct {
		StatusCheckRollup []struct {
			Status     string `json:"status"`
			Conclusion string `json:"conclusion"`
			State      string `json:"state"`
		} `json:"statusCheckRollup"`
	}
	if err := json.Unmarshal(out, &parsed); err != nil || len(parsed.StatusCheckRollup) == 0 {
		return "pending"
	}
	hasPending := false
	for _, c := range parsed.StatusCheckRollup {
		// GitHub CheckRun uses status/conclusion; StatusContext uses state.
		if c.Status != "" {
			if !strings.EqualFold(c.Status, "COMPLETED") {
				hasPending = true
				continue
			}
			switch strings.ToUpper(c.Conclusion) {
			case "SUCCESS", "NEUTRAL", "SKIPPED":
			case "":
				hasPending = true
			default:
				return "failed"
			}
		} else if c.State != "" {
			switch strings.ToUpper(c.State) {
			case "SUCCESS":
			case "PENDING", "EXPECTED", "QUEUED", "IN_PROGRESS":
				hasPending = true
			default:
				return "failed"
			}
		} else {
			hasPending = true
		}
	}
	if hasPending {
		return "pending"
	}
	return "green"
}

// runGH invokes the GitHub CLI via toolprobe.OutputEnvBounded using a resolved
// `gh` path and an enriched PATH so launchd daemons (whose default PATH is
// /usr/bin:/bin:/usr/sbin:/sbin) find Homebrew/local `gh` installations.
// Non-zero exits include trimmed stderr so callers surface the underlying
// GitHub error instead of an opaque "exit status 1".
func runGH(ctx context.Context, dir string, args ...string) ([]byte, error) {
	stdout, stderr, err := toolprobe.OutputEnvBounded(
		ctx,
		resolveGHBinary(os.Getenv("PATH"), ghFallbackDirs()),
		dir,
		ghEnvWithAuth(ctx, enrichedGHEnv(os.Environ(), ghFallbackDirs())),
		4<<20,
		64<<10,
		args...,
	)
	if err != nil {
		if msg := strings.TrimSpace(string(stderr)); msg != "" {
			if len(msg) > 240 {
				msg = strings.TrimSpace(msg[:240]) + "..."
			}
			return stdout, fmt.Errorf("%w: %s", err, msg)
		}
		return stdout, err
	}
	return stdout, nil
}

func ghFallbackDirs() []string {
	dirs := []string{"/opt/homebrew/bin", "/usr/local/bin"}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		dirs = append(dirs, filepath.Join(home, ".local", "bin"))
	}
	return dirs
}

func resolveGHBinary(pathEnv string, fallbackDirs []string) string {
	candidates := make([]string, 0, len(fallbackDirs)+4)
	for _, dir := range filepath.SplitList(pathEnv) {
		if dir != "" {
			candidates = append(candidates, dir)
		}
	}
	candidates = append(candidates, fallbackDirs...)
	for _, dir := range candidates {
		full := filepath.Join(dir, "gh")
		if info, err := os.Stat(full); err == nil && !info.IsDir() && info.Mode()&0o111 != 0 {
			return full
		}
	}
	return "gh"
}

func enrichedGHEnv(base []string, extraDirs []string) []string {
	out := make([]string, 0, len(base)+1)
	foundPath := false
	for _, kv := range base {
		if strings.HasPrefix(kv, "PATH=") {
			foundPath = true
			cur := strings.TrimPrefix(kv, "PATH=")
			existing := filepath.SplitList(cur)
			seen := make(map[string]struct{}, len(existing))
			for _, d := range existing {
				seen[d] = struct{}{}
			}
			for _, d := range extraDirs {
				if d == "" {
					continue
				}
				if _, ok := seen[d]; !ok {
					existing = append(existing, d)
					seen[d] = struct{}{}
				}
			}
			out = append(out, "PATH="+strings.Join(existing, string(os.PathListSeparator)))
			continue
		}
		out = append(out, kv)
	}
	if !foundPath && len(extraDirs) > 0 {
		out = append(out, "PATH="+strings.Join(extraDirs, string(os.PathListSeparator)))
	}
	return out
}
