# Honest scheduled finishes · iteration 599 · 320a
Plan for [r1 and quorum](w-schedule-honest-finish.md#quorum-log) on `4a1a865b`. Keep session expiry as the trigger. No early exit, effect draining, cost, schema, launcher or deployment work. Leave 320b untouched.
Use these base-tree references throughout. C/ means cmd/ailang-worldd/, D/ host/daemon/, P/ host/surfacepage/, A/ host/approval/. T, U, B, R, S etc. before line numbers are files. Single letters in command lists are command IDs.
T = host/daemon/surface_schedules.go · U = host/daemon/surface_schedules_test.go

B = host/daemon/scheduler_delivery.go · R = host/daemon/scheduler_delivery_test.go · S = host/schedule/store.go

O = host/schedule/outcome.go · Y = host/schedule/outcome_test.go · K = design_docs/sketches/scheduleoutcome.ail

I = design_docs/semantic-laws.json · W = scripts/verify_ail.sh · G = host/verifygate/module_manifest_gate_test.go · Q = docs/QUICKSTART.md

## Planner corrections
- **Delivery first.** A tick-only release would send failed work through auto-merge. The current tick labels that work ok and delivery may push and merge it (T:602–619, B:310–345,375–432). M1 installs both laws, guards delivery and fixes its input. M2 turns on failure classification. Both milestones must pass independently in order.
- T:116,574–606 snapshots List, then uses the running copy for presentation and delivery. The Gets at T:620,650 come too late. S:543–595 clears matching active and block, writes outcome/reason, updates breaker and can pause (A/quota.go:215–234). Neither B:217–236 nor S:339–386 refuses paused schedules. Deliver even on the tripping failure. EvaluateDue checks pause before review/overlap at S:447–458. T:547 clears durable block for paused schedules, independently of review.
- RecordStart clears review but retains old delivery metadata (S:521–537). RecordDelivery preserves old SHA/number/URL on empty inputs (S:373–384). With no delivery, an old `awaiting_ci` plus PR number can therefore re-enter B:161–214 and merge or clear the wrong review. Guard this in M2. A recorded finish or a missing known directory clears review at T:441–456,658–668. An unknown root alone cannot clear it (T:451–456). Explicit resume clears review and breaker (T:842–859, S:315–326).
- Only T:596,203 call episodeSessionState. Only T:901 calls isEpisodeLive. T:423–439 swallows finish errors for cleanup and pending-review callers T:448,466, reached at T:659,636. Leave those semantics. Use D/episode_finish.go:74–92 directly for classification with a nil-store guard. The operator runner reads and POSTs (C/operator_finish_record.go:71–77,115–151), the handler commits (D/episode_finish.go:278–290). Revocation retains the start (host/store/episode_starts_test.go:71–81).
- RecordFinish inventory beyond T:605,645,908 includes T:697 spawn failure and synchronous CLI C/schedule.go:427–483. Keep both. The CLI starts and accounts for its own wrapper and can overwrite review via C/schedule.go:462,477–483 and S:521–525. Part 5 covers HTTP only. Keep direct ledger fixtures U:63,65,259,291,911,971, R:1129 (literal `episode completed` as input), host/schedule/block_test.go:49 and host/schedule/store_test.go:93,102,110,116,158,160,470–471.
- Tick coverage is indirect (U:212–516,583–820,845–1498, R:67–419,694–914,1059–1260). Keep the live overlap row U:261–308 and the review cleanup/resume controls U:784–819,921–957 and R:1141–1259. Keep trigger times separate from expiry times.
- D/auto_gc.go:89–106,188,253 checks the activity snapshot. P/app/app.js:7619 is a poll timer. T:706–722, D/surface_app_assistant.go:403–411,706–710 and P/repos/repos.js:711 use status fields. Leave those readers alone. D/scheduler_present.go:56–80,110–120 tolerates report errors and colors by outcome. The hold covers session/start/finish reads, not optional report rendering.
- Unknown schedule errors reach P/repos/repos.js:617–633,730–737 as `Launching <id> failed: <reason>` and P/app/assistant-workbench.js:688–706 as `Failed: <reason>` (fallback HTTP status). P/app/app.js:3478–3485,3497–3507 handles operator/verb responses separately. No frontend changes. Refusal JSON uses `error` and `reason` (D/surface_approve.go:39–47).
- No current usage page matched `rg -ni 'episode completed|failed before session mint|launch grace|mint grace|startup grace' docs website/docs apps -g '*.md*'` (zero). Preserve historical evidence in design_docs/planned/w-schedule-blocked-reason-and-profile-reload.md:161,229 and design_docs/planned/w-schedule-blocked-reason-and-profile-reload-sprint-plan.md:82. C/schedule_test.go:157–198 compares list output and help, host/schedule/store_test.go:244–295 validates templates. C/quickstart_apps_test.go:15–26 executes the marked apps block. Keep those and Q:2849–2861 intact, run the schedule block via Q.
- Treat 120 s as margin. C/episode_preset.go:350,369,383,414 and C/session_new.go:161,392,413–430,522–559 have separate stages, no single 90 s wall bound from tick time (T:115,694–701). An absent start is readable (host/store/episode_starts.go:82–100), an append can fail (C/episode_launch.go:650–668). r1:69 cannot guarantee legacy success. Apply AC1 to missing evidence and AC2's exception only to an operator finish.

## M1 · Guard failed delivery and bind both laws
K +20/−0, O +15/−0, Y +21/−0, I +2/−0, W +30/−0, G +8/−7, B +45/−11, T +9/−3, R +84/−2, U +14/−6. **277/300** (+248/−29). Commands E V A G S D B C L H N P Q F X J M. Controller R.

**L1** Run E first and read the reference. In new K use module `sketches/scheduleoutcome`. For each pure export below write `ensures { result == (EXPR) }`, then column-one `tests [` with literal tuple pairs as design_docs/sketches/scheduleblock.ail:1–18, then body `{ EXPR }`. r1:78 reports two proofs and 11 passing tests. Run X on the actual rows.
- `export func episodeOutcome(recorded: bool, exitCode: int, finishReason: string) -> string ! {}`. EXPR = `if !recorded then "failed" else if exitCode == 0 && finishReason == "exit" then "ok" else "failed"`. Six rows in order. Only (true,0,"exit") gives "ok". Expect "failed" for (false,0,"exit"), (true,1,"exit"), (true,-1,"signal"), (true,0,"timeout"), (true,0,"").
- `export func deliveryAutoMergeAllowed(outcome: string, deliveryMode: string) -> bool ! {}`. EXPR = `outcome == "ok" && deliveryMode == "auto_merge_on_green_ci"`. Five rows. In auto_merge_on_green_ci use ok/failed/running → true/false/false, then ok in auto_draft_pr and worktree_only → false each.
- New O package schedule. Mirror exactly as `func EpisodeOutcome(recorded bool, exitCode int, finishReason string) string` and `func DeliveryAutoMergeAllowed(outcome, deliveryMode string) bool`, using S:31–34 and A/quota.go:36–38. New Y TestScheduleOutcomeSketchDrift copies host/schedule/block_test.go:12–24 with Load on ../../design_docs/sketches/scheduleoutcome.ail, exact module and quoted mirror keys. Replay Bool/int(Int)/Str and Str/Str in parameter order, minimum and exact 11, require lengths 6/5 (host/sketchtest/sketchtest.go:52–85,107–145,165–190).
- I:5,43 copy both scheduleblock rows, substituting K, both lower-case names, Y, test name, O and role mirrored. Keep scope/exempt unchanged. I:69 excludes host/schedule (host/lawratchet/lawratchet.go:190–214,253–269). L checks bindings, H should show 211/0/0 bound/unbound/Go-only. Tracked census changes after commit (scripts/semantic_share.sh:42–47,87–113,158–180).
- Follow `git show --stat 1b04bf71` (8 files, W +30, G 15 changed). Insert K immediately after scheduleblock at W:196 and G:605 literal, pin both names at W:417, clone W:852–878 as 2l changing all labels, path and rows to 6/5. Require all eleven indexed names, exact length, zero failed, no unexpected. Keep world 16, world tests 42, se-tools 1201 (W:493–512,899,1034). G:96–97 checks/messages 48 files / 46 .ail, :221 `✓ 16/16 required world/ identities verified across 46 module(s)`, :231–232 48 files, :335–336 46 ai-check lines. Require G's pristine digest, stray rejection and empty-list arm. No package or golden edits.

**AC5** At T:605 check RecordFinish error, log `ailang-worldd: scheduler record finish %s failed: %v\n` (ID,error) and continue on failure. Immediately Get by ID into rec, forget refusals and continue if gone. Reject a mismatching LastOutcome or another active episode before side effects. Expect schedule.OutcomeOK here in M1, computed outcome in M2. Save finishedEpisode before the write.

Capture `failedAuto := rec.LastOutcome == schedule.OutcomeFailed && deliveryMode == approval.DeliveryModeAutoMergeOnGreen` after computing the modes, before T:613. Use refreshed rec.LastOutcome for presentation and pass that rec to runSchedulerDelivery even when paused. Retain Get after RecordDelivery, returned review update, final Get before gates (T:620–622,639–654).

In R:214 assert injected runner sees ok and empty active.

In B:224–308 preserve missing-worktree returns, dirty status → add → commit → HEAD → continue symbolic-ref/detach if held → update-ref, then worktree_only returns chained (fresh tick skips runner at T:612). Resolve fresh pushBranch as at B:302–308. Before B:310 set `forceDraft := deliveryMode == approval.DeliveryModeAutoMergeOnGreen && !schedule.DeliveryAutoMergeAllowed(rec.LastOutcome, deliveryMode)`. No new runner parameters.

Split B:435–464 into `func lookupScheduledPR(ctx context.Context, wtDir, pushBranch string, strict bool) (int, string, error)` and `func createScheduledPR(ctx context.Context, wtDir string, spec approval.ScheduleSpec, episodeID, pushBranch, baseBranch string, draft bool) (int, string, error)` (unchanged create tail). Replace ensureScheduledPR's sole call at B:320. Use one prNum/prURL pair across the push. In createScheduledPR declare createOut, err locally.

Only forceDraft does strict lookup before push. Run `gh pr list --head <pushBranch> --state open --json number,url`. Exactly one valid open result → `gh pr ready --undo <number>` via runGH and require success before unchanged push. Reuse that number/URL without another lookup or create. For zero see AC7. Return CommitSHA, PRNumber, PRURL, Status `downgraded_to_draft`, Note `episode failed, review required`, NeedsReview true before B:335. Never check CI, arm or merge.

In R add `func traceScheduleTools(t *testing.T, list string, failUndo bool) string` returning a shared log path. R:446–562 fakes only gh with empty list and successful undo. Instead install two executable /bin/sh scripts with t.Setenv PATH prepended, embedded strconvQuoteSH paths, first create empty log. No parallel tests. Git resolves by exec.CommandContext (host/worktree/worktree.go:93–95,166–182), gh via B:581–607 and host/toolprobe/toolprobe.go:42–54.

Append normalized verbs and relevant arguments synchronously, including unexpected calls, never task, identity or commit body. Read via readFakeGHLog. Stub dirty status, fixed HEAD, matching symbolic ref, successful local writes/push, valid numstat, configured list JSON or sentinel "error" exiting 1, undo exit 0/1, create URL ending /42, state OPEN and checks SUCCESS, merge success. Reject unexpected args.

Use `func tracedDelivery(t *testing.T, outcome, mode, list string, failUndo bool) (schedulerDeliveryResult, error, string)` in R with blockedTickRig (U:829–843), mkdir episodeWorktreeDir(reviewEpisode), continue, autonomous, explicit mission branch, injected LastOutcome. Call defaultSchedulerDeliveryRunner, return joined trace.

TestFailedDeliveryDraftsThePRBeforePush checks failed open #42 exact commit → update-ref → list for push target → undo 42 → push once, no create/view/merge, full result above. ok control requires push → list → green view → squash merge, merged and no undo.

**AC6** B:436–445 currently falls through to create on lookup error or invalid data. Preserve that post-push fallback and positive-number first-row behavior for ordinary ok and auto_draft_pr. Strict mode must reject command failure (`gh pr list: %w`), malformed JSON, null, multiple matches or nonpositive number (`gh pr list: invalid open PR result`). Only a decoded non-nil empty array means absent. On undo error return `gh pr ready --undo: %w`. Carry HEAD on errors. No push or create after either failure. Keep push/create errors B:316,459.

T:614–616 retain `ailang-worldd: scheduler delivery %s (%s) failed: %v\n` and RecordDelivery status `delivery_failed`, note error text. At T:629 require review on deliveryErr when `rec.Spec.PauseUntilFinished || failedAuto` (parenthesize both after &&). T:625–637 currently requires PauseUntilFinished for an error without NeedsReview. Keep NeedsReview first and remaining T:631–638 order.

R TestFailedDeliveryDoesNotPushWhenDraftFails checks each bad list and undo failure, exact prefix, SHA, last attempted operation and zero push/create/merge. Check persisted review in M2 when failed tick input exists.

**AC7** Strict [] → push → create once with --draft, same downgrade result. Outside forceDraft push first, look up once, create only if needed with draft iff auto_draft_pr. Preserve B:325–432. R TestFailedDeliveryCreatesDraftPR checks that order, --head, --draft, #42, URL, SHA, review and no undo/view/merge.

TestFailedDeliveryOtherModes checks failed continue worktree_only chained with no remote, failed auto_draft_pr reuses open untouched or creates draft after lookup error, status draft_pr, no forced review/undo/merge, and ok auto-merge still creates ready after lookup error.

**F1** Prepare expired controls now. Add U `func successfulScheduleStart(ep string) *store.EpisodeStart` with Schema world/episode-start/v1, Episode ep, one Launches element with fixed RFC3339 EndedAt, Exit 0, FinishReason exit. Replace MintSession by MintSessionWithStart plus this argument (host/store/credentials.go:553–559,608–632) at U:326–332 TestSchedulerTickBehavior, :386–392 TestSchedulerTickAutoPresentsReviewBrief, :489–495 TestSchedulerTickAutoPresentFailSoftWhenStoreNil, :680–686 TestSchedulerTickPauseUntilFinished (both :715,756). Keep all ok assertions in M1.

In TestSurfaceSchedulesPostGuardsAndCRUD before U:199 explicitly RecordFinish the first stored active as successful at time.Unix(now,0) to keep the second POST testing 403 QuotaExceeded after M2 (U:184–200).

Apply the same mint change in R:22–38 seedFinishedEpisodeSession. Covers TestChainedMissionBranchContinuesOvernightAndPassesBranchFlag (:137), TestDeliveryAutoDraftPRRecordsPRAndContinues (:246), both TestDeliveryAutoMergeOnGreenCISucceedsAndDowngrades arms (:329,399) and all five TestDefaultSchedulerDeliveryAutoMergeOnGreenCI cases (:765–914). Preserve every delivery assertion. No session change for TestSchedulerTickAutoClearsAwaitingCIPROnMerge (manual finish R:1126–1138).

|Mutant|Exact edit|One killing test|Required failure|
|---|---|---|---|
|recorded|O · Drop recorded from the ok conjunction|TestScheduleOutcomeSketchDrift|false,0,exit must fail|
|merge-law|O · Return deliveryMode == approval.DeliveryModeAutoMergeOnGreen alone|TestScheduleOutcomeSketchDrift|failed auto must be false|
|proof|K · Remove the episodeOutcome ensures clause alone|TestModuleManifestRejectsStrayModule|pristine control fails on missing episodeOutcome identity|
|fresh|T · Pass schedule.ScheduleRecord{Spec: rec.Spec, LastOutcome: schedule.OutcomeRunning, ActiveEpisode: finishedEpisode} in place of rec only at T:613|TestDeliveryAutoDraftPRRecordsPRAndContinues|runner sees ok, active empty|
|late|B · Move the existing-PR undo block immediately after push|TestFailedDeliveryDraftsThePRBeforePush|undo precedes push|
|armed|B · Set forceDraft := false|TestFailedDeliveryDraftsThePRBeforePush|no merge on failed open PR|
|ok|B · Replace !schedule.DeliveryAutoMergeAllowed(rec.LastOutcome, deliveryMode) by true|TestFailedDeliveryDraftsThePRBeforePush|ok must push first and merge|
|lookup|B · Return 0, "", nil for strict list command failure|TestFailedDeliveryDoesNotPushWhenDraftFails|list error ends trace before push|
|bad-json|B · Return 0, "", nil for strict invalid list data|TestFailedDeliveryDoesNotPushWhenDraftFails|null cannot lead to push|
|undo|B · Change undo error condition to err != nil && false|TestFailedDeliveryDoesNotPushWhenDraftFails|failed undo ends trace|
|draft|B · Pass only deliveryMode == approval.DeliveryModeAutoDraftPR as create draft flag|TestFailedDeliveryCreatesDraftPR|create contains --draft|
|other|B · Remove the deliveryMode equality conjunct from forceDraft|TestFailedDeliveryOtherModes|draft mode pushes before list|
|seed|U · Change successfulScheduleStart Schema to ""|TestSchedulerTickAutoPresentsReviewBrief|MintSessionWithStart must succeed|

## M2 · Reconcile the tick and guard HTTP run-now
T +80/−30, B +1/−1, U +135/−17, R +26/−0, Q +3/−0. **293/300** (+245/−48). Commands E V A G S D B C L H N P Q F X J M Z. Controller R U.

**AC1** In T remove isEpisodeLive. Replace T:207 with `func (d *Daemon) episodeSessionState(ctx context.Context, episodeID string, nowUnix int64) (live, everMinted bool, last *store.EpisodeLaunch, operator bool, err error)`. Preserve T:211–220 deadline. Empty ID/path → error `episode state unavailable`. OpenCredentialsReadOnlyContext(readCtx, d.credentialsPath), defer Close, list exact episode sessions via ListEpisodeSessions (host/store/credentials.go:321–347,732–741 avoids truncation). Propagate open/list errors. Set everMinted from rows. Any ExpiresAt > nowUnix → live, no finish decision. Otherwise read EpisodeStart on that handle even at zero rows, propagate error, retain pointer to final Launches element if present.

Then read the finish record as in AC2. No fallback to earlier good entries.

T:595–606 keep live overlap first for readable live, process read errors as AC3 before using any partial results, then operator before grace, then grace, then minted expiry or pre-mint failure. Reconcile only nonempty active with LastOutcome running. Use locals outcome, reason, initialized to failed and `episode launch failed before session mint (check launch log)`. For minted or operator take zero store.EpisodeLaunch if last nil, else *last. Pass EndedAt != "" as recorded, Exit, FinishReason to schedule.EpisodeOutcome (fields host/store/episode_starts.go:102–118, C/episode_launch.go:650–657, host/agentrun/agentrun.go:170,242–251).

Success → `episode completed`, missing/unended → `a launch has no recorded end`, ended failure → `agent exit %d (%s)` with signed exit and reason. Apply AC2 override. AC3 overrides all evidence on error.

Use one RecordFinish(id, finishedEpisode, outcome == schedule.OutcomeOK, 0, reason, nowUTC) and M1 refresh. Delete T:644–647 duplicate. Present with rec.LastOutcome iff readable and !operator (including pre-mint failure), enter existing T:608–643 only if also minted.

Use refreshed branch/delivery modes. Keep the delivery block at its original indentation to avoid wholesale diff churn. For continue failed auto work set review before RecordFinish as in AC9 so requests arriving during delivery see the gate. This does not serialize already-running requests. Avoid double-setting identical review at T:639. Keep final Get, review, EvaluateDue, allowance, profile and launch sequence T:648–702.

U tests share blockedTickRig, boundedTestContext, reviewEpisode, scheduleTestOK and a.write (D/surface_approve_rig_test.go:51–66). Add `func finishTickCase(t *testing.T, operator bool, start *store.EpisodeStart) (schedule.ScheduleRecord, schedule.RunRecord, int, int)` for AC1/2. Use continue worktree_only with a real directory, RecordStart at rig due, mint expired with optional start, count stub deliveries returning chained, verify runner rec equals fresh Get on outcome/active/breaker. Tick at +60 s before next due. Require one finished run, matching outcome, empty active, zero launches, read views and return record, run, deliveries, view count. Require badge-outcome and good/warn tone on the one expected view.

TestTickRecordsAgentOutcome table compares literals for 0 exit, 1 exit, -1 signal, 0 timeout, no start, empty launches, good then unended and good then failed. Require exact reasons, failures 0/1, one brief and one delivery each.

R TestTickFailedDeliveryReview uses M1 trace and real tick with directory, auto mode, autonomous, PauseUntilFinished false and expired exit 1. In the continue open case use schedulerDeliveryRunner to assert active empty, paused, LastOutcome failed and review already set before delegating to defaultSchedulerDeliveryRunner. Continue open #42 with limit 1 must downgrade, keep both pauses, await this episode and undo before push. Fresh lookup error and continue undo error must record delivery_failed with exact prefix, await this episode, no push. Also cover [] draft. Require zero launches/merges and check persisted status by reopening S. Set next fire in future.

**AC2** Within episodeSessionState guard d.store == nil as error `episode finish store unavailable`. Call readEpisodeFinish(readCtx, episodeID), propagate errors and set operator iff non-nil, regardless of record outcome. On operator with last entry append ` (finished by operator)` to AC1 reason, even unended. Without entry use ok and exactly `finished by operator`. Skip presentation and delivery.

U TestTickReconcilesOperatorFinished via finishTickCase revokes minted credential with RevokeSession and seeds putFinish(t,d,EpisodeFinish{Episode: reviewEpisode, Outcome: "done"},"operator:episode-finish") (D/surface_follow_episodes_test.go:33–47). Cover exit 0/1, unended, no launch. Assert exact reason, ok/failed/failed/ok, 0/1/1/0 failures, zero views and deliveries during grace.

**AC3** T:595–604 on read error check parent ctx.Err() and return on cancellation. Hold while nowUnix < rec.LastRunAtUnix + schedulerUnreadLimitSeconds. Define `const schedulerUnreadLimitSeconds int64 = approval.AllowanceMaxTTLSeconds + 30*60` (A/allowance.go:41,420, C/run_cmd.go:256–270). Call `d.logScheduleRefusal(id, "episode unread", fmt.Sprintf("ailang-worldd: scheduler %s episode %s unread; retrying", id, rec.ActiveEpisode), rec.ActiveEpisode)` then continue before block or launch. Exactly one LF via T:503–516. Add key to T:538–541 and TrimPrefix chain T:582–588 or pruning defeats dedup. Clear with empty message/reason on recovery or terminal decision.

At >=45000 s record failed `the episode's state could not be read`, skip presentation/delivery/cleanup, apply AC9, continue to next schedule. No immediate relaunch. Fresh can fire next tick if eligible.

U TestTickHoldsOnUnreadStateUntilBound seeds valid allowance, fresh auto_draft_pr, due, expired mint and counting delivery stub. Separate missing credentials path (U:1043–1045), list error (`ALTER TABLE session_credentials RENAME COLUMN expires_at TO missing_expiry`, require open succeeds and list fails at host/store/credentials.go:752–763), corrupt start (`setVersion` D/surface_approve_rig_test.go:171–186, `UPDATE episode_starts SET start_json='{'` in isolated DB), and readable credentials with a closed substitute world store (store.Open on a temp file then Close, D/daemon.go:440, host/store/store.go:296,550–560,840–855). Restore pointers before cleanup.

Measure offsets from RecordStart. At +600 and +44999 compare unchanged store bytes and one exact log, no launches. At +45000 check one failed ledger row, exact reason, breaker 1, no review, no delivery or view. Restore the original handles and rename the column back or reset the damaged start JSON to `{}` before checking views. Tick +45001 for one launch. For recovery use no session and ticks +1 unread, +2 readable grace, +3 unread, require two logs.

In TestSchedulerTickAutoPresentFailSoftWhenStoreNil U:501–515 intentionally replace nil-store ok/empty with same active/running through both ticks, no breaker increase. Restore store and tick +5 min, retain original successful reconciliation assertion then.

**AC4** T:196–200 schedulerLaunchGraceSeconds int64 = 120. Keep positive LastRunAtUnix and strict < at T:599 for readable unminted non-operator. U TestTickWaitsForSlowMint uses separate timelines. Zero rows +30/+119 running, +121 failed with pre-mint text and breaker 1. Other rig mint at +100 expiring +300, live at +121, still running with zero failures.

Preserve existing assertions. In TestSchedulerTickZeroSessionLaunchMarkedFailedAndTripsBreaker U:610,619,644,648 update comment, both +30 to +121 and second start to +180 for chronology. In TestSchedulerTickRunTransitions U:1109–1114 change 14/15 to 119/120 including SinceUnix. U:1276–1281 assertProfileCounted same change for TestSchedulerTickDoesNotBlockOnNonRetryableExclusion :1328 and TestSchedulerTickDoesNotBlockOnByteDeterminedLoadError :1495. U:1331–1335 keep +600, change +615 to +720. In TestSchedulerTickLaunchesPastDeadlineWithStalledRetry U:1431–1439 use deadline+119/+120 for all stalled retries. Keep exact overlap, allowance, counted failures, pause and retry promotion checks.

**AC8** T:886–947 retain route guards, 400 BadRequest missing ID, 404 NotFound and readCtx/defer cancel. First AC9 review. Then if active call episodeSessionState. Error → approvalInternal, sanitized 500 Internal `internal store failure` (D/handlers.go:151,295–297, D/surface_approve.go:44–47).

Readable live and policy != "allow" → 409 OverlapActive `previous scheduled episode is still live`. Live allow falls through. Nonlive still running, including zero rows within grace and operator finish, any policy → 409 PreviousFinishing `the previous episode has ended and is being finished; try again in a minute`. Delete T:907–910. Keep quota 403 QuotaExceeded, standing allowance refusals (T:242–287), spawn, RecordStart and 202. No delivery, reconciliation or new pause check in POST.

U TestRunNowWaitsForTheTickToFinish with allowance and postSurfaceSchedules (U:25–32), requireRefusal plus exact Reason (D/surface_approve_rig_test.go:141–151). Zero rows, live, unread, expired, expired allow. For allow edit isolated JSON skip → allow then reopen (S:139–154,254–262, A/quota.go:729–730 rejects allow on Upsert). Check status/class/text and unchanged ledger/active, no launch/view/delivery. In expired skip case tick once before due with successful start and counting continue worktree_only delivery, require one ok finish and delivery then POST 202 and one launch.

Append three prose lines to Q after :2861. Explain 120 s startup grace, success only when the last launch ended with zero exit and reason exit (include the operator exception), draft/review on failed auto delivery, 12 h 30 min unread failure and retained worktree, and same-origin surface POST /surface/schedules with application/json `{"v":1,"action":"run-now","id":"<id>"}` with the three 409 classes, tick retry and operator resume after review. Distinguish CLI.

**AC9** For continue only, before writing the bounded failure or a readable non-operator minted auto-merge failure call SetAwaitingReview(id,finishedEpisode,nowUTC). On error log `ailang-worldd: scheduler review %s failed: %v\n` and skip schedule. Retain active until RecordFinish. In B:162 reject rec.LastOutcome == schedule.OutcomeFailed before gh so stale CI cannot act. On later ticks leave T:658–668 finish/cleanup and normal CI handling intact.

In HTTP continue with nonempty AwaitingReviewEpisode return 409 AwaitingReview with `awaiting review of episode ` + that ID before active reads, even paused. Leave release to tick or explicit resume on this surface (T:658–668,842–859).

U TestUnreadEpisodeBlocksContinueBranchUntilReview (controller fixture) places initTestGitRepoForDelivery(t) via os.Rename at absent worktree path before installing trace fakes. Capture .git/refs/heads/main bytes before installing fakes and compare after the hold. Point preset repo at an existing temp directory, recompute SHA and seed allowance. Use continue auto, old awaiting_ci and positive PR, expired session and nil world store, limit disabled.

At bound verify failure, review, no delivery, directory retained. Restore store, tick due again and POST. Require exact review 409, zero launches, empty tools log including no state query/push/merge. Also POST during the pre-existing review with both a running episode and unread credentials in a separate row to prove priority. Resolve via putFinish then tick for one launch and cleared review. Check trace before resolution since B:134–151 may probe during launch.

|Mutant|Exact edit|One killing test|Required failure|
|---|---|---|---|
|green|T · Replace the schedule.EpisodeOutcome call with schedule.OutcomeOK|TestTickRecordsAgentOutcome|exit 1 must fail|
|first|T · Index Launches[0] instead of its last element|TestTickRecordsAgentOutcome|good then unended fails|
|stale-badge|T · Pass schedule.OutcomeOK to minted presentation|TestTickRecordsAgentOutcome|failed badge warn|
|pause|T · Add !rec.Paused to minted delivery condition|TestTickFailedDeliveryReview|paused failure still downgraded|
|optional|T · Replace failedAuto in the deliveryErr review arm by (failedAuto && false)|TestTickFailedDeliveryReview|fresh lookup failure still awaits review|
|ignore-finish|T · Set operator = false immediately after tick read|TestTickReconcilesOperatorFinished|deleted session finishes within grace|
|operator-ok|T · Set outcome = schedule.OutcomeOK after appending operator suffix|TestTickReconcilesOperatorFinished|operator exit 1 breaker one|
|suffix|T · Append "" instead of the operator suffix|TestTickReconcilesOperatorFinished|exact reason on exit 0|
|read|T · Clear err immediately after tick episodeSessionState call|TestTickHoldsOnUnreadStateUntilBound|store bytes unchanged before limit|
|limit|T · Change unread hold comparison < to <=|TestTickHoldsOnUnreadStateUntilBound|failed at 45000|
|log|T · Remove episode unread prefix trimming from T:583|TestTickHoldsOnUnreadStateUntilBound|one line across two ticks|
|grace|T · Set schedulerLaunchGraceSeconds to 15|TestTickWaitsForSlowMint|still running at 30|
|edge|T · Change < schedulerLaunchGraceSeconds to <= schedulerLaunchGraceSeconds|TestSchedulerTickRunTransitions|one failure at 120|
|manual|T · Replace PreviousFinishing refusal and return with the old T:907–910 finish block|TestRunNowWaitsForTheTickToFinish|409 and unchanged running row|
|allow|T · Require overlap policy != "allow" also for PreviousFinishing|TestRunNowWaitsForTheTickToFinish|expired allow still 409|
|internal|T · Replace active read error response by 409 OverlapActive|TestRunNowWaitsForTheTickToFinish|500 Internal|
|review|T · Exclude unread failures from the pre-finish SetAwaitingReview condition|TestUnreadEpisodeBlocksContinueBranchUntilReview|review ID at bound|
|bypass|T · Delete HTTP AwaitingReview branch|TestUnreadEpisodeBlocksContinueBranchUntilReview|review 409 before launch|
|old-ci|B · Delete failed outcome rejection in reconcileAwaitingCIPR|TestUnreadEpisodeBlocksContinueBranchUntilReview|no old PR view|
|stuck|T · Change T:659 to false|TestUnreadEpisodeBlocksContinueBranchUntilReview|one launch after finish|
|list|T · Set err = nil immediately after ListEpisodeSessions|TestTickHoldsOnUnreadStateUntilBound|list error must leave ledger unchanged|
|finish-read|T · Ignore readEpisodeFinish error in episodeSessionState by setting err = nil|TestTickHoldsOnUnreadStateUntilBound|closed world store holds before bound|
|during|T · Exclude readable auto failures from the pre-finish review condition|TestTickFailedDeliveryReview|review visible at runner entry|

## Commands and untouched baseline
Use a fresh subshell per leg from the worktree root. Run independent legs side by side. Read E before writing AILANG. Require named passes without skips, no output from formatting checks, green vet including test compilation, and the gate counts above. Keep logs free of sensitive values. Controller owns Git writes and full CI. No daemon or operator actions.
All new tests have signature func Name(t *testing.T). For each mutant start green, apply exactly that edit alone, run the single named test with the command below, require its stated assertion red, undo just the edit, rerun green. Compilation errors, skips, timeouts and static counts never count. Count additions plus deletions including new files, tests, fixtures, docs and formatting. Rebalance within each 300-line ceiling.
For a mutant substitute its test in `go test -count=1 -timeout 60s -v -run '^NAME$' ./host/daemon`. Use ./host/schedule for Y and ./host/verifygate with 65s for G. Run controller tests only on an authorized fixture runner.
~~~~sh
export AILANG_BIN="$HOME/.pinned-ailang/v1.0.0/ailang" GOCACHE="$HOME/.cache/ailang-mission-go"
export WORLD_PKG_AILANG_BIN="$AILANG_BIN" GOPATH="$HOME/go" WORLD_EXEC_NODE="$(command -v node)"
iso=$(mktemp -d "$TMPDIR/plan599.XXXXXXXX") || exit 1
export AILANG_STATE_DIR="$iso/state" AILANG_CACHE_DIR="$iso/cache" HOME="$iso"
go vet ./... # V
./scripts/verify_ail.sh # A
go test -count=1 -timeout 65s -v -run '^Test(PristineControlRefusesANonIdenticalRoot|ModuleManifest.*)$' ./host/verifygate # G
go test -count=1 -timeout 60s -v ./host/schedule ./host/lawratchet # S
go test -count=1 -timeout 60s -v -run '^Test(SchedulerTick[^A].*|SchedulerTickAutoPresent.*|SurfaceSchedules.*|BuildScheduledReviewBriefViewFilesCapAndCost|Delivery.*|ResolveGHBinaryAndEnrichedEnv|ClassifyPRChecks)$' ./host/daemon # D
go test -count=1 -timeout 60s -v -run '^TestScheduleCLI.*$' ./cmd/ailang-worldd # C
bash scripts/semantic_share.sh --check # L
go test -count=1 -timeout 60s -v -run '^Test(ReposPageDOMBuilderAndRenderNode|AssistantWorkbenchHelpersAndFetchSecurityNode|ProjectFilterBehaviorAndDOM)$' ./host/surfacepage # N
go test -count=1 -timeout 60s -v -run '^Test(CircuitBreakerLifecycle|ScheduleSpecValidate|EvaluateDeliveryGuardrails|EpisodeStartsUpgradeV2AndAtomicMint|AppendEpisodeLaunchPreservesMintJSON)$' ./host/approval ./host/store # P
set -eo pipefail; go build -o "$iso/ailang-worldd" ./cmd/ailang-worldd; export PATH="$iso:$PATH"; sed -n '/^## Standing schedules$/,$p' docs/QUICKSTART.md | sed -n '/^```sh$/,/^```$/p' | sed '1d;$d' | bash -e | wc -l # Q
gofmt -l host/daemon/{surface_schedules,surface_schedules_test,scheduler_delivery,scheduler_delivery_test}.go host/verifygate/module_manifest_gate_test.go # F
bash scripts/semantic_share.sh # H
"$AILANG_BIN" prompt | wc -l; "$AILANG_BIN" builtins list | wc -l # E
cd design_docs && "$AILANG_BIN" check sketches/scheduleoutcome.ail && "$AILANG_BIN" test sketches/scheduleoutcome.ail && "$AILANG_BIN" ai-check sketches/scheduleoutcome.ail # X
gofmt -l host/schedule/outcome{,_test}.go # J
go test -count=1 -timeout 60s -v -run '^TestFailedDelivery(DraftsThePRBeforePush|DoesNotPushWhenDraftFails|CreatesDraftPR|OtherModes)$' ./host/daemon # M
go test -count=1 -timeout 60s -v -run '^Test(TickRecordsAgentOutcome|TickReconcilesOperatorFinished|TickHoldsOnUnreadStateUntilBound|TickWaitsForSlowMint|RunNowWaitsForTheTickToFinish|TickFailedDeliveryReview)$' ./host/daemon # Z
go test -count=1 -timeout 60s -v -run '^Test(ChainedMissionBranchContinuesOvernightAndPassesBranchFlag|DefaultSchedulerDeliveryAutoMergeOnGreenCI|MissionBranchExistsResetsMergedAndClosedPR|SchedulerTickAutoClearsAwaitingCIPROnMerge)$' ./host/daemon # R
go test -count=1 -timeout 60s -v -run '^TestUnreadEpisodeBlocksContinueBranchUntilReview$' ./host/daemon # U
go test -count=1 -timeout 60s -v -run '^TestDaemonCredentialWriterSites$' ./host/daemon # B
~~~~
Untouched before plan writes at 4a1a865b. `git --no-optional-locks status --short` showed only the two pre-existing untracked designs (320a and 320b). E 3022/412 lines. A reported 16/16 across 45 modules and “verify gate PASSED: 16 required identities verified, 42 named tests pass, 1201 se-tools named tests pass”. G ok 42.157s. S ok 0.575s/1.238s, 76 policy files, 101 exemptions, 0 problems. D 26 top-level PASS, ok 6.611s. B ok 0.458s, C ok 0.450s, N ok 0.781s, P ok 0.249s/0.444s. H 209/0/0. V, L and F silent exit 0. Q 51 output lines exit 0. No skips observed.

R and U are controller-only because of temporary Git writes (R:40–62,70,564–598,699,956,1064). All socket-binding checks are UNINFORMATIVE UNDER SANDBOX. POST rigs use recorders (D/surface_approve_rig_test.go:111–124). No local baseline for new X/J/M/Z/U, mutants, full CI, live history, browser, remote PR behavior or rollout. No changes to the sibling.

## Result (iteration 599)

Landed in PR #1189, merge `0568dff1`, in eight code commits of 107, 230, 73, 266, 137, 225, 96 and 55 changed lines (the last two include plan text).

- **Code judge:** FAIL 80 on `b77808b8`, PASS 91 on `29656df9`, PASS 93 on the merged head `bd8547ce`. The blocking finding: the ACP launcher stored exit 0 with reason `exit` after a failed run, so such a run would still have counted as ok and could have merged itself. The design had checked only the other launcher. No live preset uses ACP. A failed or unfinished ACP turn is now stored as `error` or `incomplete`, returns 1 and shows as a failed run.
- **Wrong expectation in this plan.** The mutant `seed` survives: a start with an empty `Schema` still mints.
- **Known limits.** The unread hold shows only as one log line, so the surface says "running" until it ends. A canceled or timed-out ACP turn whose harness exits 0 still makes the CLI `schedule run-now` record ok; the scheduler records it failed. The GitHub draft step was tested against a fake `gh` only.

## Controller amendments (win over the text above)
Plan judge (`sonnet`): PASS 83, no blocking finding. Its findings 1, 2 and 4 are applied here.

- **CA1. Three milestones, each at most 300 changed lines, snapshots M1, M2a, M2b.** M2 as written does not fit. Never drop or merge a subcase to fit; if a milestone passes 300, stop and report.
  - **M2a** = AC1, AC2, AC4, the review for readable auto-merge failures (the readable half of AC9's pre-finish `SetAwaitingReview`, `TestTickFailedDeliveryReview`, mutant `during`), their fixture moves, and the grace and outcome sentences in Q.
  - **M2b** = AC3, AC8, AC9's unread half and the HTTP review gate, `reconcileAwaitingCIPR`'s failed-outcome rejection, `TestUnreadEpisodeBlocksContinueBranchUntilReview`, the nil-store fixture change, and the unread and run-now sentences in Q.
- **CA2. Unread state in M2a stays exactly as today.** `episodeSessionState` gets its final signature in M2a, but the tick treats a session or start read error as today's "no session", and a finish read error (nil store included) as "no finish record", behind one clearly marked line that M2b replaces with the hold. `isEpisodeLive` and the run-now copy stay until M2b. The nil-store test is untouched in M2a.
- **CA3. AC3's corrupt-start arm** mints with `MintSessionWithStart(..., successfulScheduleStart(ep))` and requires the damaging UPDATE to change exactly one row.
- **CA4.** "a launch has no recorded end" means no launch entry in practice, since entries are appended only after the agent ends (episode_launch.go:650–656). Keep the synthetic unended row as a guard.
- **CA5. R and U** use temporary Git repositories. If they fail in the sandbox, say so and leave them to the controller; do not skip or weaken them.
- **CA6. M1 is accepted and lands as two commits.** The executor stopped at 337 lines, as told, with every planned subcase kept. The laws with their gate wiring (107) and the delivery guard with its fixtures (230) are separate milestones M1a and M1b. M2a and M2b start from that tree.

**CA7 (code judge round 1, blocking).** The design said a failed run never carries exit 0 with reason `exit`. That holds for `agentrun` only. The ACP launcher (`launch.protocol: "acp"`) stored `0, exit` when `initialize`, `session/new` or `session/prompt` failed, and when the turn ended for any reason other than `end_turn`. It now stores reason `error` or `incomplete`, so the outcome law records a failure. An `incomplete` turn also makes the launch return 1, and the follow view (`host/store/surface_follow_reads.go`) counts both reasons as failed (round 2, findings 1 and 2). Two files are added to the scope: `cmd/ailang-worldd/episode_launch_acp.go` and its test. An operator finish that leaves an expired session row, and a failed launch that never minted, get tests too.
