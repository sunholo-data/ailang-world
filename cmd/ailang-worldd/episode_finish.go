package main

// Finish is an attended local operation. It reads authority (checks, branch,
// base) from the immutable start record, never from mutable preset checks.
import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/checkrun"
	"github.com/sunholo-data/ailang-world/host/daemon"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/verbs"
	"github.com/sunholo-data/ailang-world/host/worktree"
)

const episodeFinishHelp = `usage: ailang-worldd episode finish <episode> --preset <name> [--presets-dir D]
    [--ready] [--exec-profiles-dir D] [--title <text>] [--allow-failing <check>]... [--include-unattributed] [--dry-run]
    [--confirm-on-surface]

ATTENDED: requires a controlling terminal before reading files or contacting
the daemon. Runs the checks pinned at episode start, records each outcome,
attributes changed paths and makes a local git commit with World provenance.
Each unsandboxed check needs its own typed y at that terminal.
  --preset NAME           required; daemon and paths; must match start
  --presets-dir D         private preset directory
  --title TEXT            commit title (default: start task title)
  --allow-failing CHECK   allow this named failing check; repeatable
  --include-unattributed  include hand edits, listed as Not made through World
  --ready                 open a ready PR (default: draft)
  --exec-profiles-dir D    pinned profile lookup (default: private exec-profiles)
  --dry-run               print git show --stat and body, then reset HEAD
  --confirm-on-surface    confirm the pull request with an enrolled key on the World
                          app's card instead of a typed y; waits up to 10 minutes;
                          the terminal is still required

Without --dry-run, writes <sessions>/<episode>.pr-body.md (0600) and prints
an exact-byte approval at the terminal. Typed y records approval, pushes and
opens the PR, records its outcome, then revokes the episode credentials.
Re-runs resume the pending commit using its saved body and any reusable approval.
After completion, new changes form a fix-up round on the same branch.
Example: ailang-worldd episode finish my-episode --preset my-repo --dry-run
`

var finishClient = newClient
var finishAfterStep func(step string)

func runEpisodeFinish(args []string, stdout, stderr io.Writer, env sessionEnv) int {
	return runEpisodeFinishWith(args, stdout, stderr, env, commitOneObject)
}

func runEpisodeFinishWith(args []string, stdout, stderr io.Writer, env sessionEnv, record outcomeCommitter) (code int) {
	fs := flag.NewFlagSet("ailang-worldd episode finish", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {}
	preset := fs.String("preset", "", "required launch preset")
	dir := fs.String("presets-dir", defaultPresetsDir(), "private presets")
	title := fs.String("title", "", "commit title")
	include := fs.Bool("include-unattributed", false, "include hand edits")
	ready := fs.Bool("ready", false, "open a ready PR")
	profilesDir := fs.String("exec-profiles-dir", defaultExecProfilesDir(), "private exec profiles")
	dry := fs.Bool("dry-run", false, "print then reset local commit")
	onSurface := fs.Bool("confirm-on-surface", false, "confirm the pull request with an enrolled key on the surface")
	var allowed multiFlag
	fs.Var(&allowed, "allow-failing", "allow this failing check")
	if episodeFlagSetSeen != nil {
		episodeFlagSetSeen(fs)
	}
	fail := func(what, why, next string) int {
		fmt.Fprintln(stderr, presetRefusal(what, why, next))
		return exitUsage
	}
	// Standalone help only describes the flags. Every attempt to finish
	// meets F1 before consulting flags, ambient inputs, or the worktree.
	var tty io.ReadWriteCloser
	if len(args) != 1 || (args[0] != "--help" && args[0] != "-help" && args[0] != "-h" && args[0] != "--h") {
		var err error
		tty, err = env.openTerminal()
		if err != nil {
			return fail("refusing: no controlling terminal", "finish is an attended act", "run it in a terminal (an agent or CI can't finish an episode)")
		}
		defer tty.Close()
	}
	pos, err := verbs.ParseInterleaved(fs, args)
	if errors.Is(err, flag.ErrHelp) {
		fmt.Fprint(stdout, episodeFinishHelp)
		return exitOK
	}
	if err != nil {
		return exitUsage
	}
	if *onSurface && *dry { // row 243 V3 §2.7 step 1
		return fail("--confirm-on-surface cannot be combined with --dry-run", "a dry run opens no pull request", "drop one of them")
	}
	if len(pos) != 1 || !workspaceEpisodePattern.MatchString(pos[0]) {
		return fail("episode is required", "finish needs an episode id", "ailang-worldd episode finish --help")
	}
	ep := pos[0]
	// One bound for the whole command: each check also has its own cap, and the
	// prompt waits on a person, so this is generous rather than tight.
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Hour)
	defer cancel()
	if *preset == "" {
		inferred, inferErr := inferFinishPreset(ctx, ep, *dir)
		if inferErr != nil {
			return fail("could not infer --preset for episode "+ep+": "+inferErr.Error(),
				"finish needs the launch preset pinned at start",
				"pass --preset <name> (see ailang-worldd preset list)")
		}
		*preset = inferred
	}
	p, err := finishPreset(*preset, *dir)
	if err != nil {
		return fail(err.Error(), "finish needs the preset's daemon and paths", "ailang-worldd preset check "+*preset)
	}
	c := finishClient(p.Addr)
	h, err := fetchDaemonHealth(p.Addr)
	if err != nil {
		return fail(err.Error(), "finish needs a serving daemon", "ailang-worldd service status")
	}
	if same, _ := store.SameDatabase(h.DBPath, p.DB); !same {
		return fail(fmt.Sprintf("the daemon serves store %s; preset %s names %s (F6)", h.DBPath, *preset, p.DB), "a preset must bind the served store", "fix the preset daemon, or run service status")
	}
	credentials, err := credentialsFor(p.DB, p.CredentialsDB)
	if err != nil {
		return fail(err.Error(), "finish needs the preset credentials store", "fix the preset")
	}
	if same, _ := store.SameDatabase(h.CredentialsDB, credentials); !same {
		return fail(fmt.Sprintf("the daemon serves credentials store %s; preset %s names %s (F6)", h.CredentialsDB, *preset, credentials), "the operator proof must be beside the served credentials store", "fix the preset daemon")
	}
	effectLock, err := terminalEpisodeLock(credentials, ep, nil)
	if err != nil {
		return fail(err.Error(), "the terminal could not acquire exclusive access to the episode", "ailang-worldd service runner status")
	}
	defer effectLock.Close()
	_, rep, err := fetchReport(ctx, c, ep)
	if err != nil && !errors.Is(err, errNoCalls) {
		return fail(err.Error(), "finish needs the episode report", "ailang-worldd episode report "+ep)
	}
	if rep.Start == nil {
		return fail("episode "+ep+" has no start record", "finish runs the checks pinned at start", "start the next episode with ailang-worldd episode start --preset <name>")
	}
	start := rep.Start
	var pinned launchPreset
	if err := json.Unmarshal([]byte(start.Preset.Bytes), &pinned); err != nil {
		return fail(err.Error(), "finish needs the pinned preset bytes", "inspect the start record")
	}
	if _, _, err := worktree.ParseCommitter(pinned.Committer); err != nil {
		return fail(err.Error(), "finish needs a valid pinned committer", "inspect the start record")
	}
	if start.Preset.Name != *preset {
		return fail(fmt.Sprintf("preset %s does not match start preset %s", *preset, start.Preset.Name), "finish must use the start preset", "use --preset "+start.Preset.Name)
	}
	newRound := "ailang-worldd episode start --preset " + *preset + " --branch " + start.Branch
	wt := filepath.Join(p.WorkspaceRoot, ep)
	degraded := !worktree.IsLinked(wt)
	for _, e := range h.DegradedEpisodes {
		degraded = degraded || e == ep
	}
	if degraded {
		return fail("episode "+ep+" is degraded", "finish requires a linked git worktree", newRound)
	}
	git, err := sessionGit()
	if err != nil {
		return fail(err.Error(), "finish requires git", "install git")
	}
	query := func(args ...string) (string, error) {
		return worktree.Output(ctx, git, append([]string{"-C", wt, "-c", "core.fsmonitor=false"}, args...))
	}
	previous, err := query("rev-parse", "HEAD")
	if err != nil {
		return fail(err.Error(), "cannot read HEAD", "repair the worktree")
	}
	previous = strings.TrimSpace(previous)
	bodyFile := filepath.Join(p.SessionsDir, ep+".pr-body.md")
	steps := func(sha string) string {
		return "ailang-worldd episode finish " + ep + " --preset " + *preset + "\n" + strings.ReplaceAll(finishHandSteps(wt, start, sha, bodyFile), "\nnext: ", "\n")
	}
	message, err := query("log", "-1", "--format=%B")
	if err != nil {
		return fail(err.Error(), "cannot read HEAD message", "repair the worktree")
	}
	statusText, err := query("status", "--porcelain=v1", "-z", "--untracked-files=all")
	if err != nil {
		return fail(err.Error(), "cannot inspect worktree status", "repair the worktree")
	}
	mode, headTrailer := finishMode(message, ep, previous, statusText != "", rep.Finish)
	branch, branchErr := query("symbolic-ref", "--short", "HEAD")
	detachedDone := branchErr != nil && rep.Finish != nil && rep.Finish.Outcome == "done" && rep.Finish.Commit == previous
	if (branchErr != nil || strings.TrimSpace(branch) != start.Branch) && !detachedDone {
		return fail("HEAD is not on "+start.Branch, "finish uses the start record's branch", "restore the recorded branch")
	}
	revoke := func() int {
		if err := finishRevoke(ctx, credentials, ep, stdout); err != nil {
			fmt.Fprintln(stderr, presetRefusal("PR recorded, session NOT closed (F10)", err.Error(), steps(previous)+"\nailang-worldd session revoke --episode "+ep+" --db "+p.DB))
			return exitFatal
		}
		return exitOK
	}
	if mode == "finished" {
		if branchErr == nil {
			finishDetach(query, wt, previous, stderr)
		}
		fmt.Fprintf(stdout, "episode %s is already finished: %s\n%s\n", ep, rep.Finish.PR.URL, rep.Finish.PR.URL)
		return revoke()
	}
	reader := bufio.NewReader(tty)
	var results []finishCheckResult
	var unattributed, protected []string
	var actualTitle, trailer, sha, rendered string
	if mode == "resume" || mode == "resume-dispatch" {
		if *dry {
			return fail("--dry-run: episode "+ep+" is already committed at "+previous, "dry-run previews the commit, and it exists", steps(previous))
		}
		if statusText != "" {
			fmt.Fprintf(stdout, "%d uncommitted paths are not part of this finish\n", finishStatusCount(statusText))
		}
		actualTitle, err = query("log", "-1", "--format=%s")
		if err != nil {
			return fail(err.Error(), "cannot read commit title", "repair the worktree")
		}
		actualTitle = strings.TrimSuffix(actualTitle, "\n")
		if *title != "" && *title != actualTitle {
			return fail(fmt.Sprintf("--title differs from the commit's title %q", actualTitle), "the title is part of the committed finish", "drop --title")
		}
		sha, trailer = previous, headTrailer
		var bodyErr error
		rendered, results, unattributed, protected, bodyErr = finishResumeBody(bodyFile, sha, trailer, rep.Finish)
		if bodyErr != nil {
			return fail(bodyErr.Error(), "the body records the checks of the run that made the commit and can't be re-derived", "git -C "+shellQuote(wt)+" reset --soft HEAD~1; then run finish again")
		}
	} else {
		if statusText == "" {
			return fail("nothing to finish", "the worktree has no changes against HEAD", newRound)
		}
		if !*dry { // before any check runs: a check can take many minutes, and its outcome needs a live session
			if err := finishSessionLive(ctx, credentials, ep, time.Now().Unix()); err != nil {
				return fail(err.Error(), "finish records each check outcome under a live episode session; no check has run",
					"ailang-worldd episode start --resume "+ep+" --preset "+*preset+"\nif the session was revoked, start a new round instead: "+newRound)
			}
		}
		token, err := resolveSession(filepath.Join(p.SessionsDir, ep+".session"), stderr)
		if err != nil {
			return fail("episode "+ep+"'s session has expired: finish records under it", "a live episode session is required", newRound)
		}
		status, _, body, err := c.doRequest(ctx, http.MethodGet, "/v1/session/self", nil, map[string]string{"Authorization": "Bearer " + token})
		var self daemon.SessionSelf
		if err != nil || status != http.StatusOK || json.Unmarshal(body, &self) != nil || self.Episode != ep || self.SecondsLeft <= 0 {
			return fail("episode "+ep+"'s session has expired: finish records under it", "a live episode session is required", newRound)
		}
		if rep.Uncommitted != 0 {
			return fail("an effect of "+ep+" is still in flight", "uncommitted_intents must be zero", "wait, or ailang-worldd episode report "+ep+" --follow")
		}
		if detachedDone {
			branchHead, err := query("rev-parse", "refs/heads/"+start.Branch)
			if err != nil || strings.TrimSpace(branchHead) != previous {
				return fail("the recorded branch moved since finish", "a fix-up must build on the recorded commit", newRound)
			}
			if *dry {
				fmt.Fprintf(stdout, "would re-attach the fix-up branch %s\n", start.Branch)
			} else if _, err := query("-c", "core.hooksPath=/dev/null", "checkout", start.Branch); err != nil {
				return fail(err.Error(), "cannot restore the fix-up branch", newRound)
			}
		}
		changeBase, err := finishChangeBase(query, start)
		if err != nil {
			return fail(err.Error(), "cannot inspect finish change base", "repair the worktree")
		}
		changed, err := finishChanged(query, changeBase)
		if err != nil {
			return fail(err.Error(), "cannot inspect changed paths", "repair the worktree")
		}
		if len(changed) == 0 {
			return fail("nothing to finish", "the worktree has no changes against "+start.Base.SHA, newRound)
		}
		if err := validateFinishChecks(start.Checks, allowed, wt); err != nil {
			return fail(err.Error(), "all checks must be valid before any runs", "fix checks in the next episode's preset")
		}
		for _, check := range start.Checks { // row 243 V3 §2.7 step 2: before any check runs
			if *onSurface && check.Unsandboxed {
				return fail("check "+check.Name+" is unsandboxed: it needs its own typed y", "--confirm-on-surface replaces only the pull request's y", "run finish without --confirm-on-surface")
			}
		}
		profile, err := finishProfile(ctx, start, credentials, *profilesDir)
		if err != nil {
			return fail(err.Error(), "finish must use the start profile binding", "restore the pinned exec profile")
		}
		var checkEnv map[string]string
		var checkPath []string
		if profile != nil {
			checkEnv, checkPath = profile.Env, profile.Path
		}
		for _, check := range start.Checks {
			var r checkrun.Result
			var runErr error
			if check.Unsandboxed {
				cwd := filepath.Join(wt, check.Cwd)
				fmt.Fprintf(tty, "check %s runs the agent's code outside the sandbox: %s in %s\n", check.Name, strings.Join(check.Argv, " "), cwd)
				fmt.Fprint(tty, finishProfileEnvLine(pinned.Profile, checkEnv, checkPath))
				fmt.Fprint(tty, "Run this check? [y/N] ")
				answer, _ := reader.ReadString('\n')
				if strings.TrimSpace(answer) != "y" {
					return fail("check "+check.Name+" declined", "unsandboxed code requires its own typed y", "run finish again when ready")
				}
				r, runErr = checkrun.RunEnv(ctx, check.Argv, cwd, time.Duration(check.TimeoutS*float64(time.Second)), checkEnv, checkPath)
			} else {
				r, runErr = finishSandboxCheck(ctx, c, token, check)
			}
			if runErr != nil {
				r.ExitCode = -1
				r.Stderr = runErr.Error() + "\n" + r.Stderr
			}
			passed := r.ExitCode == 0 && runErr == nil
			payload := finishOutcome(rep, check, r, passed)
			raw, _ := json.Marshal(payload)
			canonical, _, err := parseTaskOutcome(raw)
			if err != nil {
				return fail(err.Error(), "check outcome cannot be recorded", "repair the check definition")
			}
			entry, err := record(ctx, c, token, taskOutcomeObject(canonical), taskOutcomeWrittenBy, "", "outcome record")
			if err != nil {
				return fail(err.Error(), "the check verdict was not confirmed recorded; do not retry blindly", "inspect the episode report")
			}
			results = append(results, finishCheckResult{check.Name, check.Unsandboxed, passed, entry, taskOutcomeObject(canonical).Hash})
			if !passed && !containsString(allowed, check.Name) {
				return fail(fmt.Sprintf("check %s failed (rc %d), outcome %d\n%s", check.Name, r.ExitCode, entry, clipOutcomeHead(r.Stderr)), "a required check failed", "fix it in a new round, or --allow-failing "+check.Name)
			}
		}
		// Refresh both evidence and paths after checks, which may produce files.
		_, rep, err = fetchReport(ctx, c, ep)
		if err != nil {
			return fail(err.Error(), "cannot refresh check evidence", "inspect the episode report")
		}
		if rep.Uncommitted != 0 {
			return fail("an effect of "+ep+" is still in flight", "uncommitted_intents must be zero", "wait for it")
		}
		changed, err = finishChanged(query, changeBase)
		if err != nil {
			return fail(err.Error(), "cannot refresh changed paths", "repair the worktree")
		}
		unattributed = finishUnattributed(changed, rep)
		if len(unattributed) > 0 && !*include {
			gaps, _ := json.Marshal(struct {
				Truncated []int64                   `json:"deltas_truncated"`
				Errors    []daemon.ReportDeltaError `json:"delta_errors"`
			}{rep.Writes.DeltasTruncated, rep.Writes.DeltaErrors})
			return fail("unattributed paths (F5): "+strings.Join(unattributed, ", "), "no World write or delta proves these paths; "+string(gaps), "remove them, or --include-unattributed")
		}
		actualTitle = *title
		if actualTitle == "" && start.Task != nil {
			actualTitle = start.Task.Title
		}
		if actualTitle == "" {
			actualTitle = "World episode " + ep
		}
		passed := 0
		for _, r := range results {
			if r.Passed {
				passed++
			}
		}
		protected = finishProtectedPaths(profile, changed)
		paragraph := fmt.Sprintf("%s %s; %d calls; %d/%d checks passed; %d files changed.", start.Agent, start.Model, rep.TotalCalls, passed, len(results), len(changed))
		if len(protected) > 0 {
			paragraph += " Protected paths changed: " + strings.Join(protected, ", ") + "."
		}
		trailer = reportTrailer(rep, h.DBPath)
		add := reportAdditions{Checks: results, Unattributed: unattributed, Protected: protected, Finish: true}
		// Refuse unsafe body bytes before creating the local commit.
		if _, err := renderReportMarkdown(rep, h.DBPath, add); err != nil {
			return fail(err.Error(), "the body must pass the trial scrub", "inspect the episode report")
		}
		for _, part := range []string{actualTitle, paragraph, trailer} {
			if err := scrubMarkdown(part); err != nil {
				return fail(err.Error(), "the commit must pass the trial scrub", "choose safe commit text")
			}
		}
		sha, err = worktree.CommitWithCommitter(ctx, git, wt, start.Agent, pinned.Committer, changed, actualTitle, paragraph, trailer)
		if err != nil {
			return fail(err.Error(), "local git commit failed", "inspect git status before retrying")
		}
		add.Commit = sha
		var renderErr error
		rendered, renderErr = renderReportMarkdown(rep, h.DBPath, add)
		if *dry || renderErr != nil {
			// Always restore HEAD on a dry-run error too.
			defer func() {
				if _, err := query("reset", "-q", "--mixed", previous); err != nil {
					fmt.Fprintln(stderr, "dry-run reset failed: "+err.Error())
					code = exitUsage
				}
			}()
		}
		if renderErr != nil {
			return fail(renderErr.Error(), "body render failed", "inspect the episode report")
		}
		if *dry {
			stat, err := query("show", "--stat", "--format=medium", "HEAD")
			if err != nil {
				return fail(err.Error(), "cannot show dry-run commit", "inspect the worktree")
			}
			fmt.Fprintln(stdout, stat)
			fmt.Fprint(stdout, rendered)
			return exitOK
		}
		if err := writeFinishBody(bodyFile, rendered); err != nil {
			return fail(err.Error(), "commit kept at "+sha, steps(sha))
		}
		finishStep("commit")
		fmt.Fprintf(stdout, "committed at %s\nbody: %s\n", sha, bodyFile)
	}
	repo, err := finishRepository(start.Remote.URL)
	if err != nil {
		return fail(err.Error(), "finish needs the start record's GitHub repository", steps(sha))
	}
	seam := finishDispatchFactory()
	hasLabel, err := seam.Prepare(ctx, wt, repo)
	if err != nil {
		return fail("gh can't reach GitHub as you (F8): "+err.Error(), "finish needs gh and a label lookup before approval", steps(sha)+"\ngh auth login")
	}
	scope := broker.FinishApprovalScope{
		Repository: repo, Remote: start.Remote.URL, Head: start.Branch, SHA: sha, Base: start.Base.Branch,
		TitleSHA256: finishSHA([]byte(actualTitle)), BodySHA256: finishSHA([]byte(rendered)),
		Draft: !*ready, CreateLabel: !hasLabel, ExpiresAt: time.Now().Unix() + 900,
	}
	scopeText := broker.FormatFinishApprovalScope(scope)
	if _, err := broker.ParseFinishApprovalScope(scopeText); err != nil {
		return fail(err.Error(), "approval must bind every byte", steps(sha))
	}
	var approval daemon.FinishApproval
	remoteNow, remoteErr := query("remote", "get-url", start.Remote.Name)
	if remoteErr != nil || strings.TrimSpace(remoteNow) != start.Remote.URL {
		return fail("the remote changed since start (F6)", "finish uses the pinned remote", steps(sha))
	}
	if reused, ok := finishReusableApproval(rep.Finish, mode, scope, hasLabel, time.Now().Unix()); ok {
		scope, scopeText = reused, rep.Finish.Scope
		approval.Approval = rep.Finish.Approval
		fmt.Fprintf(tty, "resuming under approval %s, expires in %d s\n", approval.Approval, scope.ExpiresAt-time.Now().Unix())
	} else if *onSurface { // row 243 V3 §2.7 step 3: a key on the surface instead of the typed y
		// Bridge 2: publish a deterministic A2UI Review Brief before staging the
		// surface confirmation card (strictly fail-soft: never fail finish).
		presentEpisodeReportBestEffort(ctx, c, rep, p.SessionsDir, wt, stderr)
		ref, refusal := finishConfirmOnSurface(ctx, c, env, surfaceFinish{credentials: credentials, addr: p.Addr, ep: ep, sha: sha,
			argv: canonicalFinishArgv(fs, allowed, ep), scope: scope, scopeText: scopeText, title: actualTitle, body: rendered,
			committer: pinned.Committer, protected: protected}, tty, stdout)
		if refusal != "" {
			return fail(refusal, "the pull request was not confirmed on the surface; commit kept at "+sha, steps(sha))
		}
		approval.Approval = ref
		finishStep("approve")
	} else {
		finishPrompt(tty, scope, actualTitle, rendered, protected, pinned.Committer)
		answer, _ := reader.ReadString('\n')
		if strings.TrimSpace(answer) != "y" {
			return fail("pull request declined", "opening a PR requires typed y at the terminal; commit kept at "+sha, steps(sha))
		}
		if err := finishOperatorPost(ctx, c, credentials, ep, daemon.FinishRequest{Phase: "approve", Scope: scopeText}, &approval); err != nil {
			return fail(err.Error(), "approval was not confirmed recorded", steps(sha))
		}
		finishStep("approve")
	}
	if finishBeforeDispatch != nil {
		finishBeforeDispatch()
	}
	head, headErr := query("rev-parse", "HEAD")
	remote, remoteErr := query("remote", "get-url", start.Remote.Name)
	currentBody, bodyErr := os.ReadFile(bodyFile)
	if headErr != nil || remoteErr != nil || bodyErr != nil || strings.TrimSpace(head) != scope.SHA ||
		strings.TrimSpace(remote) != scope.Remote || finishSHA(currentBody) != scope.BodySHA256 ||
		finishSHA([]byte(actualTitle)) != scope.TitleSHA256 {
		return fail("the commit or body changed since approval (F6)", "approval binds HEAD, remote, title and exact body bytes", steps(sha))
	}
	outcome, pr, dispatchErr := finishDispatchOutcome(ctx, seam, git, wt, start.Remote.Name, repo, scope.Head,
		scope.SHA, scope.Base, actualTitle, bodyFile, scope.Draft, scope.CreateLabel && !hasLabel)
	finishStep("dispatch")
	checkRefs := make([]string, 0, len(results))
	for _, result := range results {
		checkRefs = append(checkRefs, result.Ref)
	}
	finish := daemon.EpisodeFinish{
		Episode: ep, Branch: scope.Head, Base: start.Base.SHA, Commit: scope.SHA, Remote: scope.Remote,
		PR: pr, Approval: approval.Approval, Scope: scopeText, Checks: checkRefs, Unattributed: unattributed,
		ReportSHA256: scope.BodySHA256, Trailer: trailer, Outcome: outcome, FinishedAt: time.Now().UTC().Format(time.RFC3339),
	}
	if err := finishOperatorPost(ctx, c, credentials, ep, daemon.FinishRequest{Phase: "record", Record: &finish}, nil); err != nil {
		fmt.Fprintln(stderr, presetRefusal(err.Error(), "finish outcome was not confirmed recorded; session kept", steps(sha)+"\ninspect the episode report"))
		return exitFatal
	}
	finishStep("record")
	if outcome == "done" {
		finishDetach(query, wt, sha, stderr)
	}
	if rc := revoke(); rc != exitOK {
		return rc
	}
	if dispatchErr != nil {
		what := "gh can't reach GitHub as you (F8)"
		if outcome == "push-failed" {
			what = "push failed (F7)"
		}
		if outcome == "ambiguous" {
			what = "the push or PR may have happened (F9)"
		}
		remaining := steps(sha)
		if strings.Contains(dispatchErr.Error(), "not an ancestor") {
			remaining += "\nresolve the diverged branch by hand; never force"
		}
		if outcome == "ambiguous" {
			remaining += "\ninspect git ls-remote and gh pr view before any write"
		}
		fmt.Fprintln(stderr, presetRefusal(what+": "+dispatchErr.Error(), "recorded outcome "+outcome, remaining))
		return exitFatal
	}
	fmt.Fprintln(stdout, pr.URL)
	return exitOK
}

// finishSessionLive refuses unless the credentials store holds an unexpired
// session for ep. A revoked session has no row. This is the liveness rule
// episode start --resume applies, so its refusal and that remedy agree.
func finishSessionLive(ctx context.Context, credentials, ep string, now int64) error {
	ro, err := store.OpenCredentialsReadOnly(credentials)
	if err != nil {
		return err
	}
	defer ro.Close()
	rows, err := ro.ListEpisodeSessions(ctx, ep)
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		return fmt.Errorf("episode %s has no session credential (revoked or already finished)", ep)
	}
	latest := int64(0)
	for _, row := range rows {
		latest = max(latest, row.ExpiresAt)
	}
	if latest <= now {
		return fmt.Errorf("episode %s's session has expired (at %s)", ep, time.Unix(latest, 0).Format(time.RFC3339))
	}
	return nil
}

// inferFinishPreset resolves the launch preset name from the episode's pinned
// start record when --preset is omitted on the command line (e.g. when copied
// from the Surface UI or invoked from the Herdr panel).
func inferFinishPreset(ctx context.Context, ep, presetsDir string) (string, error) {
	addr := defaultEpisodeAddr
	if d, err := resolvePresetDaemon(nil); err == nil && d.Addr != "" {
		addr = d.Addr
	} else if entries, err := os.ReadDir(presetsDir); err == nil {
		for _, ent := range entries {
			if ent.IsDir() || !strings.HasSuffix(ent.Name(), ".json") {
				continue
			}
			name := strings.TrimSuffix(ent.Name(), ".json")
			if pd, err := finishPreset(name, presetsDir); err == nil && pd.Addr != "" {
				addr = pd.Addr
				break
			}
		}
	}
	_, rep, err := fetchReport(ctx, finishClient(addr), ep)
	if err != nil && !errors.Is(err, errNoCalls) {
		return "", err
	}
	if rep.Start == nil || rep.Start.Preset.Name == "" {
		return "", fmt.Errorf("episode %s has no start preset record", ep)
	}
	return rep.Start.Preset.Name, nil
}

// finishPreset intentionally does not re-pin or validate mutable checks.
func finishPreset(name, dir string) (presetDaemon, error) {
	if !workspaceEpisodePattern.MatchString(name) || len(name) > maxPresetNameLen {
		return presetDaemon{}, fmt.Errorf("invalid preset name %q", name)
	}
	path, err := expandPresetPath(filepath.Join(dir, name+".json"))
	if err != nil {
		return presetDaemon{}, err
	}
	if err := presetLayout(path, defaultWorldPaths().workspaceRoot); err != nil {
		return presetDaemon{}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return presetDaemon{}, err
	}
	var p launchPreset
	if err := strictPresetJSON(data, &p); err != nil {
		return presetDaemon{}, err
	}
	if p.Schema != "world/preset/v1" || p.Name != name {
		return presetDaemon{}, fmt.Errorf("invalid preset schema or name")
	}
	d, err := resolvePresetDaemon(p.Daemon)
	if err == nil {
		err = presetLayout(path, d.WorkspaceRoot)
	}
	return d, err
}

func containsString(values []string, value string) bool {
	for _, s := range values {
		if s == value {
			return true
		}
	}
	return false
}

func validateFinishChecks(checks []store.StartCheck, allowed []string, wt string) error {
	names := map[string]bool{}
	for _, c := range checks {
		if c.Name == "" || names[c.Name] {
			return fmt.Errorf("empty or duplicate check name %q", c.Name)
		}
		names[c.Name] = true
		if len(c.Argv) == 0 || len(c.Argv) > maxOutcomeArgv {
			return fmt.Errorf("check %s: argv needs 1..%d items", c.Name, maxOutcomeArgv)
		}
		for _, field := range append([]string{c.Name}, c.Argv...) {
			if field == "" || len(field) > maxOutcomeFieldBytes {
				return fmt.Errorf("check %s: field must have 1..%d bytes", c.Name, maxOutcomeFieldBytes)
			}
		}
		if !filepath.IsLocal(c.Cwd) || c.TimeoutS <= 0 || c.TimeoutS > 86400 {
			return fmt.Errorf("check %s: invalid cwd or timeout_s", c.Name)
		}
		// Resolve symlinks too: a lexically local cwd may point outside.
		root, rootErr := filepath.EvalSymlinks(wt)
		dir, err := filepath.EvalSymlinks(filepath.Join(wt, c.Cwd))
		if rootErr != nil || err != nil {
			return fmt.Errorf("check %s: cannot resolve cwd", c.Name)
		}
		rel, err := filepath.Rel(root, dir)
		if err != nil || !filepath.IsLocal(rel) {
			return fmt.Errorf("check %s: cwd leaves worktree", c.Name)
		}
		if !c.Unsandboxed && c.Exec == "" {
			return fmt.Errorf("check %s: missing pinned exec", c.Name)
		}
	}
	for _, name := range allowed {
		if !names[name] {
			return fmt.Errorf("--allow-failing %s is not a check", name)
		}
	}
	return nil
}

// finishChanged uses NUL records so spaces, newlines and rename sources
// cannot be confused with porcelain syntax.
func finishChanged(query func(...string) (string, error), base string) ([]string, error) {
	status, err := query("status", "--porcelain=v1", "-z", "--untracked-files=all")
	if err != nil {
		return nil, err
	}
	diff, err := query("diff", "--name-only", "-z", "--no-renames", base, "HEAD", "--")
	if err != nil {
		return nil, err
	}
	set := map[string]bool{}
	add := func(p string) error {
		if !filepath.IsLocal(p) || filepath.Clean(p) == "." {
			return fmt.Errorf("invalid changed path %q", p)
		}
		set[p] = true
		return nil
	}
	records := strings.Split(status, "\x00")
	for i := 0; i < len(records); i++ {
		rec := records[i]
		if rec == "" {
			continue
		}
		if len(rec) < 4 || rec[2] != ' ' {
			return nil, fmt.Errorf("malformed git status")
		}
		if err := add(rec[3:]); err != nil {
			return nil, err
		}
		if strings.ContainsAny(rec[:2], "RC") {
			i++
			if i >= len(records) || records[i] == "" {
				return nil, fmt.Errorf("malformed git rename")
			}
			if err := add(records[i]); err != nil {
				return nil, err
			}
		}
	}
	for _, p := range strings.Split(diff, "\x00") {
		if p != "" {
			if err := add(p); err != nil {
				return nil, err
			}
		}
	}
	out := make([]string, 0, len(set))
	for p := range set {
		out = append(out, p)
	}
	sort.Strings(out)
	return out, nil
}

func finishUnattributed(paths []string, r daemon.EpisodeReport) []string {
	known := map[string]bool{}
	for _, p := range r.Writes.Written {
		known[filepath.Clean(p.Path)] = true
	}
	for _, p := range r.Writes.Produced {
		known[filepath.Clean(p.Path)] = true
	}
	var out []string
	for _, p := range paths {
		if !known[filepath.Clean(p)] {
			out = append(out, p)
		}
	}
	return out
}

func finishSandboxCheck(ctx context.Context, c *client, token string, check store.StartCheck) (checkrun.Result, error) {
	if check.ExecLong {
		return finishSandboxLongCheck(ctx, c, token, check)
	}
	r := checkrun.Result{ExitCode: -1}
	out, err := (mcpClient{c: c, token: token}).post(ctx, "tools/call", 1, map[string]any{
		"name": "workspace-exec", "arguments": map[string]any{"command": check.Exec, "args": check.Args},
	})
	if err != nil {
		return r, err
	}
	if out.Kind != mcpResult {
		return r, fmt.Errorf("workspace-exec failed: %s %v", out.Body, out.Error)
	}
	var envelope struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
		IsError bool `json:"isError"`
	}
	if json.Unmarshal(out.Result, &envelope) != nil || len(envelope.Content) == 0 {
		return r, fmt.Errorf("malformed workspace-exec result")
	}
	var result struct {
		ExitCode *int   `json:"exit_code"`
		Stdout   string `json:"stdout"`
		Stderr   string `json:"stderr"`
		TimedOut bool   `json:"timed_out"`
		Refused  string `json:"refused"`
	}
	if err := json.Unmarshal([]byte(envelope.Content[0].Text), &result); err != nil {
		return r, err
	}
	r.Stdout, r.Stderr = result.Stdout, result.Stderr
	if envelope.IsError || result.ExitCode == nil || result.TimedOut {
		return r, fmt.Errorf("workspace-exec refused or timed out: %s", result.Refused)
	}
	r.ExitCode = *result.ExitCode
	return r, nil
}

func finishSandboxLongCheck(ctx context.Context, c *client, token string, check store.StartCheck) (checkrun.Result, error) {
	r := checkrun.Result{ExitCode: -1}
	mcp := mcpClient{c: c, token: token}
	startArgs := map[string]any{"command": check.Exec}
	if len(check.Args) > 0 {
		startArgs["args"] = check.Args
	}
	out, err := mcp.post(ctx, "tools/call", 1, map[string]any{
		"name": "workspace-exec-start", "arguments": startArgs,
	})
	if err != nil {
		return r, err
	}
	if out.Kind != mcpResult {
		return r, fmt.Errorf("workspace-exec-start failed: %s %v", out.Body, out.Error)
	}
	var startEnv struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
		IsError bool `json:"isError"`
	}
	if json.Unmarshal(out.Result, &startEnv) != nil || len(startEnv.Content) == 0 {
		return r, fmt.Errorf("malformed workspace-exec-start result")
	}
	var started struct {
		RunID   string `json:"run_id"`
		Status  string `json:"status"`
		Refused string `json:"refused"`
	}
	if err := json.Unmarshal([]byte(startEnv.Content[0].Text), &started); err != nil {
		return r, err
	}
	if startEnv.IsError || started.RunID == "" || started.Refused != "" {
		return r, fmt.Errorf("workspace-exec-start refused: %s", started.Refused)
	}

	var deadline time.Time
	if check.TimeoutS > 0 {
		deadline = time.Now().Add(time.Duration(check.TimeoutS * float64(time.Second)))
	}
	cancelRun := func() {
		cancelCtx, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		_, _ = mcp.post(cancelCtx, "tools/call", 999999, map[string]any{
			"name": "workspace-exec-collect", "arguments": map[string]any{
				"run_id": started.RunID, "wait_ms": 0, "cancel": true,
			},
		})
	}

	for reqID := 2; ; reqID++ {
		if ctx.Err() != nil {
			cancelRun()
			return r, fmt.Errorf("workspace-exec-collect cancelled: %w", ctx.Err())
		}
		waitMS := broker.ExecLongMaxWaitMS
		if !deadline.IsZero() {
			remaining := time.Until(deadline)
			if remaining <= 0 {
				cancelRun()
				return r, fmt.Errorf("workspace-exec-collect timed out after %.0fs", check.TimeoutS)
			}
			if remMS := int(remaining / time.Millisecond); remMS < waitMS {
				waitMS = max(0, remMS)
			}
		}
		collOut, err := mcp.post(ctx, "tools/call", reqID, map[string]any{
			"name": "workspace-exec-collect", "arguments": map[string]any{
				"run_id": started.RunID, "wait_ms": waitMS,
			},
		})
		if err != nil {
			cancelRun()
			return r, err
		}
		if collOut.Kind != mcpResult {
			return r, fmt.Errorf("workspace-exec-collect failed: %s %v", collOut.Body, collOut.Error)
		}
		var collEnv struct {
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
			IsError bool `json:"isError"`
		}
		if json.Unmarshal(collOut.Result, &collEnv) != nil || len(collEnv.Content) == 0 {
			return r, fmt.Errorf("malformed workspace-exec-collect result")
		}
		var collected struct {
			Status  string `json:"status"`
			Reason  string `json:"reason"`
			Refused string `json:"refused"`
			Result  *struct {
				ExitCode *int   `json:"exit_code"`
				Stdout   string `json:"stdout"`
				Stderr   string `json:"stderr"`
				TimedOut bool   `json:"timed_out"`
				Refused  string `json:"refused"`
			} `json:"result"`
		}
		if err := json.Unmarshal([]byte(collEnv.Content[0].Text), &collected); err != nil {
			return r, err
		}
		if collEnv.IsError || collected.Refused != "" {
			return r, fmt.Errorf("workspace-exec-collect refused: %s", collected.Refused)
		}
		switch collected.Status {
		case broker.ExecLongStatusRunning:
			continue
		case broker.ExecLongStatusFinished:
			if collected.Result == nil || collected.Result.ExitCode == nil {
				return r, fmt.Errorf("malformed workspace-exec-collect terminal result")
			}
			r.Stdout, r.Stderr = collected.Result.Stdout, collected.Result.Stderr
			if collected.Result.TimedOut {
				return r, fmt.Errorf("workspace-exec-long timed out")
			}
			r.ExitCode = *collected.Result.ExitCode
			return r, nil
		default:
			if collected.Result != nil {
				r.Stdout, r.Stderr = collected.Result.Stdout, collected.Result.Stderr
			}
			return r, fmt.Errorf("workspace-exec-long %s: %s", collected.Status, collected.Reason)
		}
	}
}

func clipOutcomeHead(s string) string {
	if len(s) > maxOutcomeHeadBytes {
		s = s[:maxOutcomeHeadBytes]
	}
	return strings.ToValidUTF8(s, "")
}

func finishOutcome(rep daemon.EpisodeReport, c store.StartCheck, r checkrun.Result, passed bool) taskOutcome {
	class, category := "PASS", ""
	if !passed {
		class, category = "FAIL", "grader_failed"
	}
	where := "sandboxed"
	if c.Unsandboxed {
		where = "unsandboxed"
	}
	argv := make([]string, 0, len(c.Argv))
	for _, a := range c.Argv {
		argv = append(argv, shellQuote(a))
	}
	rule := "the operator runs " + strings.Join(argv, " ") + " " + where + " in the episode worktree"
	if c.Cwd != "." {
		rule += " (cwd " + c.Cwd + ")"
	}
	rule += " after the agent stops"
	// Keep the writer's 1024-byte field bound even for a long command.
	if len(rule) > maxOutcomeFieldBytes {
		rule = strings.ToValidUTF8(rule[:maxOutcomeFieldBytes], "")
	}
	from := max(int64(1), rep.Entries[0])
	return taskOutcome{
		Agent: rep.Start.Agent, Arm: "world", Entries: &outcomeEntries{From: from, To: max(from-1, rep.Entries[1])},
		EpisodeID: rep.Episode, Run: 1, Task: c.Name, Label: "episode-finish",
		Grading: outcomeGrading{Argv: c.Argv, InputFiles: []string{}, Rule: rule, GraderVersion: "trial-grader/1"},
		Outcome: outcomeResult{Class: class, ErrorCategory: category, CompileOk: passed, RuntimeOk: passed, StdoutOk: passed,
			StdoutHead: clipOutcomeHead(r.Stdout), StderrHead: clipOutcomeHead(r.Stderr)},
	}
}

func finishHandSteps(wt string, start *store.EpisodeStart, sha, file string) string {
	return fmt.Sprintf("git -C %s push %s %s\nnext: gh pr create --base %s --head %s --body-file %s --draft",
		shellQuote(wt), shellQuote(start.Remote.Name), shellQuote(sha+":refs/heads/"+start.Branch),
		shellQuote(start.Base.Branch), shellQuote(start.Branch), shellQuote(file))
}

func writeFinishBody(path, body string) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".pr-body-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if _, err := io.WriteString(f, body); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
