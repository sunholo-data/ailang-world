# w-schedule-honest-finish — a finished scheduled episode is recorded as what it was, and failed work never merges itself

**Status:** r1 (2026-12-22, iteration 599): quorum round 1 rejected r0; both reviewers gave concrete fixes and neither disputed the direction, so their fixes are applied as written (narrow-refinement rule) and the document goes to the planner. Split from `w-schedule-episode-ends-at-agent-exit.md` (designer `pi:ollama/glm-5.3:cloud`, controller edits) after its quorum rounds localised on ending an episode EARLY. This document changes no timing: an episode still ends when its session has expired.
**Item:** charter row 320a (part of row 320, clause-2 MET; hygiene). Row 320's own exit criterion (end within one tick of the agent's exit) stays open as 320b, which needs this first.
**Estimated:** one milestone, at most 300 changed lines including tests.
**Measurement base:** `4a1a865b`; live history read-only on 2026-12-22.

## Problem as measured

- P1. When a minted episode's session has expired, `runSchedulerTick` records ok, "episode completed", whatever the agent did (host/daemon/surface_schedules.go:604–605). The launch record already holds the exit code and reason (cmd/ailang-worldd/episode_launch.go:650–657) and nobody reads it. A killed or timed-out agent counts as a success, resets the breaker, and its half-done work is delivered. All five live schedules deliver with `auto_merge_on_green_ci`, so it could merge itself. (All 55 recorded agent exits so far were 0, so this has not happened yet.)
- P2. An episode the operator finished is recorded as a failure. A CLI finish deletes the session rows; the next tick reads "never minted" and records failed "episode launch failed before session mint" (:645). Measured: a run whose finish record says done at 2026-12-09T14:30:05Z was recorded failed at 14:30:26Z.
- P3. **The 15 s launch grace is shorter than observed mint latency.** One run was launched by the tick at 14:02:12; the tick at 14:02:42 found no session and recorded "failed before session mint"; its agent started at 14:02:45 and ran to 14:06:24 under a schedule already marked failed. The start record's own time (14:02:22) is stamped before the worktree is created and the session is minted (cmd/ailang-worldd/session_new.go:520–560), so the mint came after the tick. No open or list error is involved.
- P3b. By code reading alone: `episodeSessionState` returns `(false, false)` on open and list errors (:220–229), so an unreadable store is also reported as "no session". No incident is known.
- P4. In continue mode an earlier good episode can leave auto-merge armed on the mission branch's PR (`auto_merge_armed`, scheduler_delivery.go:415–432, no review asked). Delivery pushes (:314) before any `pr ready --undo` (:337–389). So a later push of bad work can merge before it is made a draft.
- P5. `run-now` finishes an ended episode itself, with an unconditional ok and no delivery (:905–911). The work is never delivered.

## Design

1. **Outcome from the launch record (P1).** `episodeSessionState` also returns the last `launches[]` entry, read from the start record on the same read-only handle (`EpisodeStart`, host/store/episode_starts.go:82–100). When a minted episode's session has expired: last entry ended, exit 0 and reason "exit" → ok, "episode completed". Otherwise failed: "agent exit N (reason)", or "a launch has no recorded end" when there is no ended entry. Presentation and delivery still run in every minted case, as today, so work is committed and not stranded. A clean run is recorded as today: reason is "exit" unless canceled, timeout or signal (host/agentrun/agentrun.go:170, :246–252), and 55 of 55 live launches are exit 0 with "exit".
2. **The operator finished it (P2).** Before recording any finish the tick reads the episode's finish record. Present → no presentation and no delivery. The outcome still comes from part 1 when there is a launch entry, with "finished by operator" added to the reason; with no entry it is ok, "finished by operator". Every writer of that record is an operator path (V7), so presence is enough. An unreadable finish record is a hold (part 3b), not "not finished".
3. **The grace covers a slow mint (P3).** `schedulerLaunchGraceSeconds` goes from 15 to 120. The launcher bounds its own way to the mint: 15 s to resolve the preset (episode_preset.go:350) plus `sessionNewBudget`, 75 s (session_new.go:161, :522), so a mint cannot come later than 90 s after the process starts; 30 s are margin. A launch that really failed is recorded up to two minutes later than today.
   **3b. Unread is a hold (P3b).** On a credentials, start-record or finish-record read error for an active, running episode the tick records nothing and launches nothing for that schedule, logs once (`logScheduleRefusal`, :503–518) and retries at the next tick. The hold ends at `LastRunAtUnix` + 12 h + 30 min: scheduled runs draw on an allowance whose session TTL cannot exceed 12 h (`AllowanceMaxTTLSeconds`, host/approval/allowance.go:41, :420). Then: failed, "the episode's state could not be read", no delivery, worktree kept, and for a continue-mode schedule awaiting review is set, so nothing builds on the undelivered work before a person has looked.
4. **Failed work never auto-merges (P1, P4).** Delivery reads the outcome from the record the tick has just written (`rec.LastOutcome`, re-read after `RecordFinish`), so no signature changes. For a failed outcome in auto-merge mode: look up the open PR for the push branch; if there is one, `gh pr ready --undo` BEFORE the push (a draft cannot merge). If the lookup or the undo fails, do not push; return a delivery error, recorded as `delivery_failed` as today (:614–616), and set awaiting review so that the next episode does not build on it unseen. A PR that has to be created is created as a draft. Status `downgraded_to_draft` with `NeedsReview`, as the existing downgrades do. An ok outcome takes today's path unchanged. A draft-PR schedule is unchanged.
5. **run-now does not finish (P5), and respects a review.** If the active episode is still marked running and is not live, `run-now` answers 409 `PreviousFinishing`: "the previous episode has ended and is being finished; try again in a minute", whatever the overlap policy. The next tick (30 s) finishes and delivers it. If its state cannot be read, 500 with the error. Its HTTP context is the few-second read deadline (:897), so delivery cannot run there. For a continue-mode schedule that awaits review, `run-now` answers 409 `AwaitingReview` with the episode's name; today it does not look at that state at all, so the tick's gate (:658–668) could be stepped around.

## Scope limits (pre-existing, not changed here)

An episode ends only at session expiry, about 4 h after most agents have exited; an agent whose launcher was killed can outlive that expiry; effects still in flight at expiry are not awaited. These hold today and are 320b's subject.

## Files

| File | Change | Prod | Test |
|---|---|---|---|
| host/daemon/surface_schedules.go | state read with entry and error; outcome; guard; bounded hold; run-now | 70 | — |
| host/daemon/scheduler_delivery.go | draft before push for a failed outcome | 28 | — |
| host/schedule/outcome.go (new) | mirrors of the two laws | 16 | — |
| design_docs/sketches/scheduleoutcome.ail (new), design_docs/semantic-laws.json, scripts/verify_ail.sh, host/verifygate/module_manifest_gate_test.go | laws, binding, sweep totals (row 308 precedent) | 26 | — |
| host/schedule/outcome_test.go (new) | sketch drift replay | — | 26 |
| host/daemon/surface_schedules_test.go, scheduler_delivery_test.go | AC1 to AC9 | — | 150 |

Conflict surface: PRs #1150, #1027 and #1028 touch none of these. The main checkout's uncommitted edits (cmd/ailang-worldd/app.go, host/daemon/daemon.go, host/surfacepage/app.go) are avoided.

## Why not a package? Where is its `.ail` law?

Tick and delivery are host orchestration (S2). The decisions are laws in `design_docs/sketches/scheduleoutcome.ail`, beside row 308's `scheduleblock.ail`, mirrored in `host/schedule/outcome.go` and replayed by a drift test. Both pass on the pinned v1.0.0 binary (V2):

```ail
export func episodeOutcome(recorded: bool, exitCode: int, finishReason: string) -> string ! {}
ensures { result == (if !recorded then "failed" else if exitCode == 0 && finishReason == "exit" then "ok" else "failed") }

export func deliveryAutoMergeAllowed(outcome: string, deliveryMode: string) -> bool ! {}
ensures { result == (outcome == "ok" && deliveryMode == "auto_merge_on_green_ci") }
```

## Acceptance criteria (one mutant, one killing test each)

1. **Outcome from the record.** Mutant: always ok. `TestTickRecordsAgentOutcome`, table with an expired session: exit 0 "exit" → ok; exit 1 "exit", −1 "signal", 0 "timeout", no entry → failed, breaker 1, reason text; delivery ran once in every row.
2. **Operator finish is reconciled.** Mutant: the guard is dropped. `TestTickReconcilesOperatorFinished`: finish record present, session rows deleted → entry exit 0: ok, reason names the operator, breaker 0, no delivery; entry exit 1: failed, breaker 1, no delivery; no entry: ok, no delivery.
3. **Unread holds, and the hold ends.** Mutants: the error is dropped; the bound is dropped. `TestTickHoldsOnUnreadStateUntilBound`: unreadable credentials; readable credentials but unreadable finish record → nothing recorded, nothing launched, one log line over two ticks; at the bound → failed, no delivery; continue mode → awaiting review; fresh mode → the next fire is allowed.
4. **A slow mint is not a failure.** Mutant: the grace is 15 again. `TestTickWaitsForSlowMint`: no session at +30 s and +119 s → still running; minted at +100 s → live, never recorded failed; still none at +121 s → failed, breaker 1. `TestSchedulerTickZeroSessionLaunchMarkedFailedAndTripsBreaker` keeps every assertion; only its two after-grace clock offsets move past 120 s.
5. **Draft before push.** Mutant: undo after push. `TestFailedDeliveryDraftsThePRBeforePush`, fake gh and git logging their calls: failed outcome with an open PR → undo, then push, `downgraded_to_draft`, awaiting review, no `pr merge`; ok outcome → push first, today's path (control).
6. **No push when the draft step fails.** Mutant: its error is ignored. `TestFailedDeliveryDoesNotPushWhenDraftFails`: lookup error; undo error → no push, `delivery_failed`, awaiting review.
7. **A new PR for failed work is a draft.** Mutant: created ready. `TestFailedDeliveryCreatesDraftPR`: no open PR → `pr create` carries `--draft`; no `pr merge`.
8. **run-now does not finish.** Mutant: today's copy. `TestRunNowWaitsForTheTickToFinish`: ended, still running → 409, no RecordFinish, no launch; after a tick → launches; unread → 500.
9. **Undelivered work waits for a person.** Mutant: awaiting review is not set at the bound (tick arm); the run-now check is dropped (run-now arm). `TestUnreadEpisodeBlocksContinueBranchUntilReview`: continue mode, an undelivered commit in the unreadable episode's worktree; after the bound neither the tick nor `run-now` launches, and the fake git and gh log no push and no merge; after the review is resolved the next fire launches.

## Rollout

Attended service upgrade; no format change. Runs started by the old launcher are judged by their own exit record, which every build writes, so the upgrade itself records no false failure.

## Deferred

Row 320b: end within one tick of the agent's exit. It carries objections O1, O3 to O6, O8 to O11 of the parent document, and also the wait for in-flight effects. Per-run cost stays row 317's.

## Verification Log (all by the controller, 2026-12-22, read-only)

- **V1.** Code lines above read at `4a1a865b` in this session.
- **V2.** The two laws with bodies and inline rows, in a throwaway `design_docs/sketches/` module on `~/.pinned-ailang/v1.0.0/ailang`: `check` → `No errors found!`; `test` → `11 tests: 11 passed, 0 failed`; `ai-check` → obligations 2, verified 2, counterexample 0. File removed after.
- **V3.** Live start records: 55 scheduled episodes, each exactly 1 launch entry, exit 0, reason "exit", 0 resumes. 2 were finished by an operator, both through the CLI.
- **V4.** The P2 case read from the schedule history, the start records and the finish record.
- **V6.** P3 run: launched 14:02:12Z, failing tick 14:02:42Z, agent start 14:02:45Z, session row present with a 4 h expiry; the daemon log has no open or list error for it. Over all 55 runs the start stamp comes 0 to 21 s after the launch and the agent starts 1 to 23 s after that.
- **V7.** Writers of `world/episode-finish/<ep>` at `4a1a865b`: `handleEpisodeFinish` (host/daemon/episode_finish.go:285, provenance `operator:episode-finish`, after an operator proof) and the operator runner (cmd/ailang-worldd/operator_finish_record.go:76, :138). The tick, `run-now`, presentation and delivery do not write it.
- **V5.** Delivery mode of the five live schedules read from their specs: all `auto_merge_on_green_ci`, four in continue mode.

## Quorum log

Inherited from the parent, accepted here: O2 (a report or state read error must never lead to a merge) in part 3 and 4; O8 (holds must end) in part 3; O10 (old records must not become failures) in part 1.

Round 1 (r0): reject, reject; two seats absent (one timed out, one lane out of quota). Surfaces: the launch grace and P3's cause; the end of the hold. (a) "restate P3 as the 15 s grace is shorter than observed mint latency; widen the grace to a measured bound; replace AC4's unedited; keep the hold justified by the code reading alone; list the finish writers; derive the outcome from part 1 with the detail finished by operator": applied. (b) "at the unreadable-state deadline, record failure and retain the worktree, but set awaiting review for continue-mode schedules before allowing another launch; verify that both tick and run-now enforce this gate": applied.
