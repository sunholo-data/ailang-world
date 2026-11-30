# w-world-address-bar-verbs-v4 — S11d sprint plan

## 0. Scope and outcome

**Outcome A for the planned landing.** M1 is test-only and first. It pins every viable judge-460 survivor at a named behavioural row. M2 detaches the finished worktree and revokes the frozen credentials after the runner reads the observed World record. A separate CAS ends the action in `succeeded` after both cleanup observations. Both milestones fit the line cap. Listener and browser gates remain controller prerequisites before execution.

Row 243, iteration 461. The reviewed r1 design (quorum r2 PROCEED 3/3, 2026-11-18) governs the work. Scope follows S11c §8 and R2.8, judge-460 **What S11d must carry**, then record 460 **Next**. Planner lane `codex:gpt-6.2-sol`, recipe pin `declared:planner-lane-default-pin`. Executor `codex:gpt-6.2-sol`. The controller owns Git writes and outside verdicts.

## 1. Measurements

### 1.1 Base and provenance

| Input | Evidence at pick |
|---|---|
| Base | `452705eab278898d493e02e70afedd7bb88fb92a`, origin/dev. Clean product tree on `sprint/world-iter461-row243-v4s11d`. |
| S11c product | `git diff --shortstat 75cadb8b 452705ea -- cmd host docs app` → 6 files, +807/−0, row-275 drift and ratchet. Control `git diff --shortstat 63c88ded 75cadb8b -- cmd host docs app` → 40 files, +3,222/−324. |
| Judge and earlier instrument | Judge-460 PASS 85, report read in full. The report heading says ten survivors, while its entries and ledger enumerate twelve viable guard edits including the re-anchored runner read-back. All twelve are in §5. The first read-back edit leaves `current` unused. The plan uses the compiled `spec_own2.json` revision. |
| Immutable inputs | r1 §§2.2, 3.1–3.3, 4.3 steps 5–7, 5.4, 6–8, 10–11, W17/W21/W28. S11c §8, R2.8 and its instrument and executor sections. Mission log §460 starts at `design_docs/world-mission-log.md:2135`. Judge-459 B1, judge-454 N3 and judge-456's browser and comment carries. |
| Controller baseline | `$HOME/.ailang/state/world-iter461/base/`, compare only instrumented package-qualified fail sets. Iteration 459 at `63c88ded` supplies a second historical reference. |

### 1.2 Size and cut

Cap **1,400 changed lines**. Expected cumulative command after each milestone is `git diff -M --numstat 452705eab278898d493e02e70afedd7bb88fb92a HEAD -- cmd host docs app design_docs/sketches`. The export census also runs an unfiltered rename-aware no-index comparison. §8 carries lower-priority changes in order.

| Milestone | Files (unfiltered) | Added | Deleted | Cumulative cap | Unfiltered | Sketch +/− |
| --- | --- | --- | --- | --- | --- | --- |
| M1 | 4 | 212 | 3 | 215 | 215 | 0/0 |
| M2 | 23 | 1004 | 58 | 1062 | 1064 | 15/13 |

````text numstat-M1
115	0	cmd/ailang-worldd/operator_finish_record_fields_test.go
66	1	cmd/ailang-worldd/operator_finish_record_guards_test.go
4	2	cmd/ailang-worldd/operator_finish_remote_test.go
27	0	host/daemon/episode_finish_round2_test.go
NUMSTAT_TOTAL 212 3 215
````


````text numstat-M2
2	2	cmd/ailang-worldd/episode_finish.go
19	4	cmd/ailang-worldd/episode_finish_resume.go
174	0	cmd/ailang-worldd/operator_finish_cleanup.go
265	0	cmd/ailang-worldd/operator_finish_cleanup_test.go
5	1	cmd/ailang-worldd/operator_finish_push.go
1	0	cmd/ailang-worldd/operator_finish_push_test.go
22	20	cmd/ailang-worldd/operator_finish_record.go
115	0	cmd/ailang-worldd/operator_finish_record_fields_test.go
66	1	cmd/ailang-worldd/operator_finish_record_guards_test.go
14	1	cmd/ailang-worldd/operator_finish_record_test.go
10	2	cmd/ailang-worldd/operator_finish_remote_test.go
2	2	cmd/ailang-worldd/operator_finish_runner.go
31	2	cmd/ailang-worldd/session.go
15	13	design_docs/sketches/operatoraction.ail
12	0	docs/QUICKSTART.md
27	0	host/daemon/episode_finish_round2_test.go
3	3	host/daemon/surface_operator_read.go
16	2	host/store/credentials.go
105	0	host/store/operator_finish_cleanup.go
92	0	host/store/operator_finish_cleanup_test.go
4	1	host/store/operator_finish_remote.go
4	4	host/store/operatorderive_drift_test.go
1	1	scripts/verify_ail.sh
NUMSTAT_TOTAL 1005 59 1064
````


### 1.3 Baseline, race budgets and timings

`scripts/verify_go.sh:162` sets 900 s per package. Controller merge CI 46404798577 records cmd 329.952 s, daemon 370.851 s and store 82.775 s in `../ci-race-times.txt`. Added budgets are ≤15 s for cmd and ≤12 s for daemon, by the minimum of up to three paired readings, with every uptime and test-reported time recorded.

| Package and test | Planner evidence |
|---|---|
| `cmd/ailang-worldd TestOperatorFinishRouteWorker`, all new `pr/record-observed/*` and `pr/cleanup/*` | **PENDING-OUTSIDE**. Both phases use the real httptest listener. `/bin/bash "$S/accept.sh" "$S/st-M1" M1 outside-race`, then `/bin/bash "$S/accept.sh" "$S/st-M2" M2 outside-race`. Each cmd race leg has the eleven-name `-skip`. |
| `host/daemon TestEpisodeFinishTerminalApprovalReuse/done-without-pr-number` | Sandbox-safe recorder row. The base and stage measurements below include the owning test and print the new subtest. |
| `host/store TestOperatorFinishCleanupCAS` | Sandbox-safe. New test, so the measured head time is the added test time. |

````text race-readings
RACE_SAFE_LOG /Users/voightkampff/.ailang/state/world-iter461/plan-scratch/rt-race-safe.rwJJRw
RACE_SAFE rt-base host/daemon TestEpisodeFinishTerminalApprovalReuse uptime=[14:17  4 users, load averages: 31.08 23.94 24.62]
--- PASS: TestEpisodeFinishTerminalApprovalReuse (0.23s)
RACE_SAFE st-M1 host/daemon TestEpisodeFinishTerminalApprovalReuse uptime=[14:18  4 users, load averages: 33.66 25.38 25.12]
--- PASS: TestEpisodeFinishTerminalApprovalReuse (0.22s)
    --- PASS: TestEpisodeFinishTerminalApprovalReuse/done-without-pr-number (0.01s)
RACE_SAFE st-M2 host/daemon TestEpisodeFinishTerminalApprovalReuse uptime=[14:18  4 users, load averages: 33.07 26.43 25.52]
--- PASS: TestEpisodeFinishTerminalApprovalReuse (0.44s)
    --- PASS: TestEpisodeFinishTerminalApprovalReuse/done-without-pr-number (0.00s)
RACE_SAFE_DELTA st-M1 1 -0.01s
RACE_SAFE_DELTA st-M2 1 0.21s
RACE_SAFE st-M2 host/store TestOperatorFinishCleanupCAS uptime=[14:19  4 users, load averages: 34.52 27.70 26.03]
--- PASS: TestOperatorFinishCleanupCAS (0.34s)
RACE_SAFE rt-base host/daemon TestEpisodeFinishTerminalApprovalReuse uptime=[14:20  4 users, load averages: 43.22 30.87 27.27]
--- PASS: TestEpisodeFinishTerminalApprovalReuse (4.32s)
RACE_SAFE st-M1 host/daemon TestEpisodeFinishTerminalApprovalReuse uptime=[14:20  4 users, load averages: 46.74 32.20 27.80]
--- PASS: TestEpisodeFinishTerminalApprovalReuse (0.37s)
    --- PASS: TestEpisodeFinishTerminalApprovalReuse/done-without-pr-number (0.00s)
RACE_SAFE st-M2 host/daemon TestEpisodeFinishTerminalApprovalReuse uptime=[14:20  4 users, load averages: 46.59 32.67 28.01]
--- PASS: TestEpisodeFinishTerminalApprovalReuse (0.60s)
    --- PASS: TestEpisodeFinishTerminalApprovalReuse/done-without-pr-number (0.01s)
RACE_SAFE_DELTA st-M1 2 -3.95s
RACE_SAFE_DELTA st-M2 2 -3.72s
RACE_SAFE st-M2 host/store TestOperatorFinishCleanupCAS uptime=[14:20  4 users, load averages: 49.50 33.50 28.34]
--- PASS: TestOperatorFinishCleanupCAS (0.58s)
RACE_SAFE rt-base host/daemon TestEpisodeFinishTerminalApprovalReuse uptime=[14:20  4 users, load averages: 49.70 34.05 28.59]
--- PASS: TestEpisodeFinishTerminalApprovalReuse (0.41s)
RACE_SAFE st-M1 host/daemon TestEpisodeFinishTerminalApprovalReuse uptime=[14:21  4 users, load averages: 46.20 33.58 28.46]
--- PASS: TestEpisodeFinishTerminalApprovalReuse (0.44s)
    --- PASS: TestEpisodeFinishTerminalApprovalReuse/done-without-pr-number (0.00s)
RACE_SAFE st-M2 host/daemon TestEpisodeFinishTerminalApprovalReuse uptime=[14:21  4 users, load averages: 41.20 32.94 28.29]
--- PASS: TestEpisodeFinishTerminalApprovalReuse (1.56s)
    --- PASS: TestEpisodeFinishTerminalApprovalReuse/done-without-pr-number (0.00s)
RACE_SAFE_DELTA st-M1 3 0.03s
RACE_SAFE_DELTA st-M2 3 1.15s
RACE_SAFE st-M2 host/store TestOperatorFinishCleanupCAS uptime=[14:21  4 users, load averages: 42.92 33.53 28.55]
--- PASS: TestOperatorFinishCleanupCAS (0.65s)
ALL_DONE
````


Whole cmd and daemon comparisons are **PENDING — controller to measure** using §4. Chrome is load-dependent. Base `rg -n WORLD_CHROME .github/` reports zero matches. The positive control `grep -c 'go test' .github/workflows/ci.yml` reports 10. Browser runs use at least three paired base and stage readings.

### 1.4 Production callers

The census uses the complete S11c §1.4 pattern inventory plus the shared revoke loop and M2 entry and write seams. The positive controls print one injected `PutVerbRequest` and one injected `record-observed` call, one production-file change and one production test-hook line. Scope also compares cumulative snapshot paths to `changed-M*`. M1 has zero changed production Go, golden or asset bytes.

| Census row | Pattern in callers.sh | Base | M1 | M2 |
| --- | --- | --- | --- | --- |
| `request` | `\.RequestOperatorAction\(` | 1 | 1 | 1 |
| `judge` | `\.JudgeOperatorAction\(` | 1 | 1 | 1 |
| `store-confirm` | `db\.ConfirmOperatorAction\(\|\.ConfirmOperatorAction\(ctx` | 1 | 1 | 1 |
| `claim` | `\.ClaimOperatorAction\(` | 2 | 2 | 2 |
| `private-entry` | `runEpisodeFinishWithPrep\(` | 1 | 1 | 1 |
| `local-commit` | `(\.git\|in\.git)\.commit\(` | 1 | 1 | 1 |
| `attended-commit` | `worktree\.CommitWithCommitter\(` | 1 | 1 | 1 |
| `worktree-push` | `worktree\.Push\(` | 1 | 1 | 1 |
| `worktree-push-isolated` | `worktree\.PushIsolated\(` | 1 | 1 | 1 |
| `dispatch-push` | `seam\.Push\(` | 1 | 1 | 1 |
| `dispatch-label` | `seam\.CreateLabel\(` | 2 | 2 | 2 |
| `dispatch-view-pr` | `seam\.ViewPR\(` | 2 | 2 | 2 |
| `dispatch-create-pr` | `seam\.CreatePR\(` | 2 | 2 | 2 |
| `create-label-all` | `\.CreateLabel\(` | 2 | 2 | 2 |
| `view-pr-all` | `\.ViewPR\(` | 2 | 2 | 2 |
| `create-pr-all` | `\.CreatePR\(` | 2 | 2 | 2 |
| `finish-record` | `Phase: "record"` | 1 | 1 | 1 |
| `finish-detach` | `finishDetach\(` | 2 | 2 | 3 |
| `finish-revoke` | `revoke\(\)` | 2 | 2 | 2 |
| `finish-revoke-seam` | `finishRevoke\(` | 1 | 1 | 2 |
| `finish-handler` | `\.handleEpisodeFinish\b` | 1 | 1 | 1 |
| `record-observed` | `Phase: "record-observed"` | 1 | 1 | 1 |
| `record-runner` | `\.recordFinish\(` | 1 | 1 | 1 |
| `record-select` | `\.NextOperatorFinishRecord\(` | 1 | 1 | 1 |
| `record-dispatch-read` | `\.ReadOperatorFinishDispatch\(` | 2 | 2 | 2 |
| `record-receipt-write` | `\.AdvanceOperatorFinishRecord\(` | 1 | 1 | 1 |
| `record-atomic-write` | `\.CommitFinishRecord\(` | 1 | 1 | 1 |
| `v3-put` | `\.PutVerbRequest\(` | 2 | 2 | 2 |
| `v3-consume` | `\.ConsumeVerbRequest\b` | 1 | 1 | 1 |
| `card-live-read` | `\.OperatorCardLive\(` | 1 | 1 | 1 |
| `card-live-guard` | `operatorCardLive\(` | 3 | 3 | 3 |
| `card-link` | `\.LinkOperatorFinishCard\(` | 1 | 1 | 1 |
| `card-read` | `\.OperatorFinishCard\(` | 7 | 7 | 7 |
| `card-select` | `\.NextOperatorFinishCard\(` | 1 | 1 | 1 |
| `finish-select` | `\.NextOperatorFinish\(` | 1 | 1 | 1 |
| `label-probe-site` | `"label", "list"` | 2 | 2 | 2 |
| `auth-prepare` | `\.prepare\(ctx\)` | 2 | 2 | 2 |
| `reusable-approval` | `finishReusableApproval\(` | 1 | 1 | 1 |
| `poll-verb` | `pollVerbRequest\(` | 2 | 2 | 2 |
| `recheck-verb` | `authority\.RecheckVerb\(` | 2 | 2 | 2 |
| `decision-read-back` | `readBackFinishDecision\(` | 2 | 2 | 2 |
| `live-runner` | `liveRunner\(` | 9 | 9 | 12 |
| `push-reservation` | `\.ReserveOperatorFinishPush\(` | 1 | 1 | 1 |
| `read-back-turn` | `readBackFinishCard\(` | 1 | 1 | 1 |
| `pre-dispatch-fence` | `finishPreDispatchFence\(` | 3 | 3 | 3 |
| `cancel-unstarted` | `\.CancelUnstartedOperatorAction\(` | 1 | 1 | 1 |
| `verb-request-read` | `\.VerbRequest\(ctx` | 6 | 6 | 6 |
| `card-expiry` | `\.ExpireOperatorFinishCard\(` | 1 | 1 | 1 |
| `expiry-turn` | `expireFinishCard\(` | 1 | 1 | 1 |
| `confirm-href-writer` | `\.ConfirmHref = ` | 1 | 1 | 1 |
| `confirm-href-template` | `\.Status\.ConfirmHref` | 1 | 1 | 1 |
| `consume-finish` | `\.consumeFinish\(` | 1 | 1 | 1 |
| `finish-turn` | `finishTurn\(` | 1 | 1 | 1 |
| `push-turn` | `\.pushFinish\(` | 1 | 1 | 1 |
| `push-select` | `\.NextOperatorFinishPush\(` | 1 | 1 | 1 |
| `push-begin` | `\.BeginOperatorFinishPush\(` | 1 | 1 | 1 |
| `push-observe` | `observeFinishPush\(` | 2 | 2 | 2 |
| `step-observe` | `\.ObserveOperatorStep\(` | 4 | 4 | 4 |
| `remote-boundary` | `remoteBoundary\(` | 3 | 3 | 3 |
| `remote-ref-parse` | `finishRemoteRef\(` | 2 | 2 | 2 |
| `runner-remote-turn` | `\.finishRemote\(` | 1 | 1 | 1 |
| `remote-select` | `\.NextOperatorFinishRemote\(` | 1 | 1 | 1 |
| `remote-advance` | `\.AdvanceOperatorFinishRemote\(` | 1 | 1 | 1 |
| `exact-ref-read` | `readFinishRemoteRef\(` | 2 | 2 | 2 |
| `verified-card` | `verifiedFinishCard\(` | 3 | 3 | 3 |
| `episode-revoke-loop` | `revokeEpisodeCredentials\(` | 1 | 1 | 1 |
| `shared-revoke-loop` | `revokeSessionIDs\(` | 0 | 0 | 2 |
| `authority-revoke` | `authority\.Revoke\(` | 3 | 3 | 3 |
| `cleanup-readback` | `readOperatorFinishRecord\(` | 0 | 0 | 3 |
| `cleanup-runner` | `\.cleanupFinish\(` | 0 | 0 | 1 |
| `cleanup-select` | `\.NextOperatorFinishCleanup\(` | 0 | 0 | 1 |
| `cleanup-freeze` | `\.ReserveOperatorFinishCleanup\(` | 0 | 0 | 1 |
| `cleanup-advance` | `\.AdvanceOperatorFinishCleanup\(` | 0 | 0 | 1 |
| `cleanup-terminal` | `\.CompleteOperatorFinishCleanup\(` | 0 | 0 | 1 |
| `cleanup-sessions` | `\.ListEpisodeSessions\(` | 0 | 0 | 1 |
| `cleanup-head` | `finishCleanupHead\(` | 0 | 0 | 2 |
| `cleanup-state-site` | `UPDATE operator_actions SET state='succeeded',owner=NULL` | 0 | 0 | 1 |

The terminal detach seam has two existing callers and gains one runner caller. The terminal revoke seam has one existing caller and gains one runner caller. The shared episode-wide revoke loop feeds the same `authority.Revoke` site as the pinned path. The singleton runner cleanup entry is after `recordFinish` reports no pending record. Each of reserve, advance, and complete has one runner write caller. There is one reused World record POST and one handler write site. The production subprocess and context-root text inventory is identical. The isolated subprocess inventory stays at four. New production test-hook fields are zero.

### 1.5 Decisions and premises, settled first

**Operator-action schema 10, credentials user_version 11.** The current credentials version is 11 at `host/store/credentials.go:44–52`. Version 11 adds allowances and keeps the version-10 action DDL. At base `host/store/operator_schema.sql:48–61`, `cleanup` is admitted and `(kind, identity)` is unique. A reserved row must have a NULL receipt and schema phases are `reserved` or `observed`. The sprint uses separate `actionID:detach` and `actionID:revoke` identities with `reserved` v1, `reserved` v2 for dispatched, and `observed` v3. Their final receipt BLOB is the exact frozen target bytes. An observed v1 `actionID:targets` row stores both target sets. One INSERT creates the target row and both initial reservations atomically. Schema bump and upgrade/restart changes are zero.

**Authority and identity.** Base `host/daemon/episode_finish.go:167` selects the private observed route and `:264` enables the used-head repair. The runner creates W28's record and stores v3 after the immutable object and both registry heads read back. M2 extracts that same read-back helper and requires that it return the v3 record ref before each cleanup turn. It holds the episode lock and checks the live runner. The signed manifest carries the worktree path, branch and config evidence. Base `cmd/ailang-worldd/operator_finish_runner.go:143–146` carries no separate git-admin field. The existing pointer and backlink check at `cmd/ailang-worldd/operator_finish_tree.go:99–120` resolves the actual linked admin and repo on the exact manifest path. Cleanup freezes its worktree, admin, ref, finished SHA, record ref, and the exact episode credential IDs before the first dispatch. The full episode enumeration shares the existing session query while preserving its CLI page cap.

**Detach and revoke.** The base terminal seams are `cmd/ailang-worldd/episode_finish_resume.go:133` and `:148`, the loop `cmd/ailang-worldd/session.go:586`, credentials enumeration and point reads at `host/store/credentials.go:626` and `:561`. The shared detach uses the existing bounded Git callback with `update-ref --no-deref HEAD <finished-sha> <finished-sha>`. Git compares the current OID and writes only HEAD. The runner checks the raw HEAD ref or detached OID and the resolved commit before dispatch. A refusal preserves the admin files and worktree. After a command succeeds the runner reads the detached HEAD back at that SHA. An already-detached exact HEAD on replay avoids a second detach write. Revocation reuses the same deletion loop with an explicit frozen ID list, checks ownership before deletion and verifies absence via point lookups. A resumed credential with a new ID remains outside the set. A refusal after a previously proved effect preserves all other recorded evidence. Git and SQLite stay at the host boundary, where the episode lock, actual worktree and credential store live.

**Terminal.** An action remains owned and awaiting if any step is unproven. The final CAS checks the action digest, generation, owner, exact observed record receipt and exact observed v3 detach and revoke receipts. It sets `succeeded`, clears the owner, and writes `terminal_at` from the runner clock. Reopening a terminal action has no cleanup work. The card keeps the verified PR URL on both sides of the state change.

**AILANG law.** M1 has no sketch, status or transition change. M2 changes base `design_docs/sketches/operatoraction.ail:199` (allowed example), `:212` (finish awaiting may succeed), `:252` (count 9→10), and `:348–374` (the `cleaned` input, one added exact status row and the suffix). `isState`, `isOwned` and `isTerminal` already cover `succeeded`. `refusal` delegates to `allowed` and the existing proof covers the new row. The Go mirror reads the sketch directly. Base `scripts/verify_ail.sh:631` pins eight named status examples, so M2 changes that pin to nine. This one gate-script hunk is counted in the unfiltered size. The pinned `ailang prompt` was run and read before editing. §6 gives the actual drift, ratchet, semantic-share and verify results. No new exported pure function was added.

**False status premise.** The current base has no product string “finish record and cleanup pending”. Base `docs/QUICKSTART.md:2302` and `host/store/operator_finish_remote.go:116` say “finish recorded”. M2 keeps that accurate recorded-state text until completion, then shows that both local effects were observed. Base card projection `host/daemon/surface_operator_read.go:132` only enters on an owned or expired finish. Completion clears the owner, so M2 admits succeeded there and in the shared PR projection.

## 2. Milestones and gates

| Gate | Measurement and stop condition |
|---|---|
| M1 test-only boundary | All twelve viable judge edits anchored at this base. Each must fail its own behavioural row. No production diff. The complete daemon finish selector is permanent. |
| M2 exact cleanup | One observed World record, one combined target seal, separate dispatched/observed receipts and one terminal CAS. Worktree confusion, moved HEAD, substituted targets, unproved read-backs and stale runner all fail closed. Crash replay preserves the World object and the existing PR. |
| M2 operator status | CLI and actual mux print the QUICKSTART output byte for byte. The action and the verified PR link survive owner clearing. |
| Evidence | Baseline and stage operands are exact. A missing anchor, unchanged file hash, wrong named row, compile failure or timeout stops a mutant verdict. A route or Chrome denial is uninformative. |
| Blast radius | Native and Linux vet, gofmt, build and test compile, deadline roots, caller census, verifygate, broker subprocess driver, lawratchet, both drift tests, semantic share and its arms. M2 runs pinned verify_ail. |
| Handoff | Cumulative cap, race budgets, outside ledger and byte-identical round trip before execution. Commit fences run outside. |

## 3. Operator output

Once the private record is observed, the action card shows “finish recorded” and its verified pull request. After detach and revoke read back, the action is `succeeded`. The line appends `worktree detached and pinned credentials revoked`. A conflicting HEAD keeps the finish awaiting cleanup with its recorded PR URL and the runner's worktree-fence refusal. The next turn uses the same durable targets.

`TestOperatorFinishRouteWorker/cli/printed-command` reads and executes the literal QUICKSTART `ailang-worldd service runner finish-status ACTION-ID` command with the fixture action ID. `TestOperatorFinishRouteWorker/pr/cleanup` substitutes the fixture operands in the added QUICKSTART output block and compares that exact line to CLI output, daemon status and the card's real PR href. M1 has no operator-visible change.

## 4. Acceptance, timing and fail sets

Listener, browser, broker subprocess and whole cmd/daemon work is **UNINFORMATIVE UNDER SANDBOX**. The controller runs these commands on the unmodified stage snapshots. Require a passing unmutated named row before interpreting a mutation. Package comparisons require the exact current controller baseline marker and use its fail sets. For cmd race with the eleven known-red tests excluded, collect a same-selector pristine pair. Any non-zero rc without a parsed fail set, or any test timeout, is **INSTRUMENT FAILURE**.

````bash outside-commands
set -euo pipefail
S="$HOME/.ailang/state/world-iter461/plan-scratch"
for M in M1 M2; do
  /bin/bash "$S/outside.sh" "$S/st-$M" "$M" focused
  /bin/bash "$S/outside.sh" "$S/st-$M" "$M" chrome
done
if [ "${PLAN_REHEARSE:-0}" != 1 ]; then
  grep -Fx "ALL_DONE for 452705eab278898d493e02e70afedd7bb88fb92a" "$S/../baseline.done"
fi
/bin/bash "$S/outside.sh" "$S/st-M2" M2 whole
# Separate exact mutation reruns when the controller needs a fresh ledger.
# /bin/bash "$S/named-mutants.sh" "$S/st-M1" "$(mktemp -d "$S/ctl-mut-M1.XXXXXX")" M1
# /bin/bash "$S/named-mutants.sh" "$S/st-M2" "$(mktemp -d "$S/ctl-mut-M2.XXXXXX")" M2
````


| Arm | Exact inner command under the pinned env and isolated Go directories |
|---|---|
| Chronological real mux | `go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/` for named mutants. The full route establishes signed V3, push and recorded PR before the named child. |
| Focused stage, sticky parent and race | `/bin/bash "$S/accept.sh" "$S/st-M2" M2 outside`, `outside-1777` and `outside-race` in the same argument position. The M1 commands use `st-M1 M1`. Exact selectors in §5 and §6. |
| cmd plain | **PENDING — controller to measure**. `go test -count=1 -timeout 45m ./cmd/ailang-worldd/` |
| cmd race paired | **PENDING — controller to measure**. `OUTSIDE_CMD_RACE=1 /bin/bash "$S/outside.sh" "$S/st-M2" M2 whole`. Inner `go test -count=1 -race -skip "$CMD_SKIP" -timeout 45m ./cmd/ailang-worldd/` on base and stage. |
| daemon plain | **PENDING — controller to measure**. `go test -count=1 -timeout 45m ./host/daemon/` |
| daemon race | **PENDING — controller to measure**. `go test -count=1 -race -timeout 45m ./host/daemon/` |
| store plain and race | `go test -count=1 -timeout 20m ./host/store/` and the same with `-race`. Compare current base. |
| Whole verifygate and broker | **PENDING-OUTSIDE**. `go test -count=1 -timeout 20m ./host/verifygate/ ./host/broker/`, current base `verifygate-plain.fails` and `broker-plain.fails`. |
| Broker subprocess test | **PENDING-OUTSIDE**. `go test -count=1 -timeout 20m -run '^TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential$' ./host/broker/` |
| Inherited Chrome | **PENDING-OUTSIDE**. `/bin/bash "$S/outside.sh" "$S/st-M1" M1 chrome` and M2 as in the fence. Exact named Chrome inventory, ≥3 pairs with uptime and isolated sticky TMPDIR. No new browser row. |

The current controller baseline recorded `host/verifygate TestMissionConfigDefaultFlowIntegration` and `host/broker TestExecProtectedCheckTimeout`. The first completed cmd-plain and daemon-plain legs took 655 s and 1,053 s with 11 and 5 failures respectively. Use the controller's final marker and files for all stage verdicts. The cmd row-271 and the three daemon SeTools failures stay with their baseline comparison. All known load-sensitive names remain attributable to the controller's recorded baseline and a repeated same-selector base pair if needed. The M2 revoke fixture calls store and authority directly with the activation test deadline. It creates sessions with the real mint and resume functions, avoids the two `session new` subprocess/PTY turns in `TestSessionRevokeByEpisode`, and does not call `runnerTick`. The inherited session test runs outside by its name with fail-set comparison.

## 5. Branch traces and mutation gates

### 5.1 M1 — judge-460's behavioural gaps

| Judge edit | Anchor at the base | Exact named row | Disposition |
| --- | --- | --- | --- |
| `o460-handler-observed-repair-flag-false` | `host/daemon/episode_finish.go:264` | `TestOperatorFinishRouteWorker/pr/record-observed/used-only-repair` | **PENDING-OUTSIDE**. Exact chronological command in §4. |
| `o460-verify-base-sha-dropped` | `host/daemon/episode_finish_record.go:55` | `TestOperatorFinishRouteWorker/pr/record-observed/forged-base` | **PENDING-OUTSIDE**. Exact chronological command in §4. |
| `o460-verify-reportsha-dropped` | `host/daemon/episode_finish_record.go:60` | `TestOperatorFinishRouteWorker/pr/record-observed/forged-report-digest` | **PENDING-OUTSIDE**. Exact chronological command in §4. |
| `o460-verify-draft-dropped` | `host/daemon/episode_finish_record.go:58` | `TestOperatorFinishRouteWorker/pr/record-observed/forged-draft` | **PENDING-OUTSIDE**. Exact chronological command in §4. |
| `o460-verify-receipt-ref-allowed` | `host/daemon/episode_finish_record.go:47` | `TestOperatorFinishRouteWorker/pr/record-observed/premature-receipt-ref` | **PENDING-OUTSIDE**. Exact chronological command in §4. |
| `o460-verify-step-version-dropped` | `host/daemon/episode_finish_record.go:42` | `TestOperatorFinishRouteWorker/pr/record-observed/daemon-record-version` | **PENDING-OUTSIDE**. Exact chronological command in §4. |
| `o460-verify-step-owner-dropped` | `host/daemon/episode_finish_record.go:42` | `TestOperatorFinishRouteWorker/pr/record-observed/daemon-record-owner` | **PENDING-OUTSIDE**. Exact chronological command in §4. |
| `o460-store-dispatch-episode-dropped` | `host/store/operator_finish_record.go:71` | `TestOperatorFinishRouteWorker/pr/record-observed/dispatch-verb-episode` | **PENDING-OUTSIDE**. Exact chronological command in §4. |
| `o460-runner-dispatch-eq-dropped` | `cmd/ailang-worldd/operator_finish_record.go:130` | `TestOperatorFinishRouteWorker/pr/record-observed/runner-dispatch-evidence` | **PENDING-OUTSIDE**. Exact chronological command in §4. |
| `o460-runner-version-v2-dropped` | `cmd/ailang-worldd/operator_finish_record.go:125` | `TestOperatorFinishRouteWorker/pr/record-observed/runner-record-version` | **PENDING-OUTSIDE**. Exact chronological command in §4. |
| `o460-runner-readback-episode-head-dropped2` | `cmd/ailang-worldd/operator_finish_record.go:84` | `TestOperatorFinishRouteWorker/pr/record-observed/used-only-runner-readback` | **PENDING-OUTSIDE**. Exact chronological command in §4. |
| `o460-handler-done-number-dropped` | `host/daemon/episode_finish.go:232` | `TestEpisodeFinishTerminalApprovalReuse/done-without-pr-number` | **KILLED**. Sandbox recorder. |

The daemon field rows forge only the target facts after the runner issued a real v2 receipt and genuine proof. The draft row changes the observed PR receipt and copies the same draft into the record and dispatch evidence, leaving scope pinned to the originally signed draft. The step owner, version and ref rows call the verified private route directly with coherent evidence except the named dimension. The runner guard rows exercise local conflict before the POST, or the HTTP 502 gate needed to distinguish incomplete read-back. No production guard is removed.

### 5.2 M2 — exact target, effects and terminal state

| Branch | Behavioural assertion |
|---|---|
| Record v2 or only one World head | Cleanup returns missing before v3, or Conflict once a v3 receipt's World evidence no longer proves the exact record. Snapshots show no local or registry writes. |
| Wrong worktree, pin, branch or moved commit | An actual other worktree has the same detached commit. An altered frozen admin targets another path. A different branch at the same commit and the pinned branch moved to the local base both fail before writing. |
| Dispatch then observe detach | Simulated successful command with no effect fails the read-back. A real command produces a detached SHA and retains the branch ref. The replayed v2 after effect observes without a second Git write. |
| Revoke after observation and only for frozen IDs | The store refuses revoke dispatch before detach v3. A real resume appends a new credential after freeze. A trigger gives a delete success with the row still present, which fails read-back. Foreign credential fails before any delete. Partial replay sees one absent, deletes the others and leaves resumed and foreign IDs live. |
| Milestone and replay CAS | Stale record or target bytes fail without a write. Terminal refuses with only detach observed. Fully observed cleanup sets one terminal time and clears owner. Repeat turn returns missing and leaves stores, World and both remote counters and PR untouched. |
| Status projections | The exact documented terminal line appears in the CLI and real mux with the same href. The AILANG derivation arm visits the cleaned suffix. |

### 5.3 Equivalence and must-live

No M1 guard relies on an equivalence claim. Each redundant-looking pair has an isolated route or runner row. Named controls include the judge's LIMIT 2 variation, the v3 record store operation-message variation and a newly added cleanup selector LIMIT 2 variation. The control parser intentionally tests KILLED, SURVIVED, wrong-name, wrong-reason and compile refusal. Wrong-name and wrong-reason failures become instrument failures in the ledger.

### 5.4 Existing tests and helpers edited

| Stage | Existing test file | Edit |
|---|---|---|
| M1 | `cmd/ailang-worldd/operator_finish_record_guards_test.go` | Add field rows, real used-only repair/replay and runner read-back refusal. Add DB and SQLite sidecar observations to the shared refusal witness. |
| M1 | `cmd/ailang-worldd/operator_finish_remote_test.go` | Extend the shared route snapshot from HEAD to HEAD, worktree link, admin backlink and index. |
| M1 | `host/daemon/episode_finish_round2_test.go` | Add terminal done-without-number before the valid done POST, with 403 and unchanged heads and both stores. Existing terminal reuse assertions remain. |
| M2 | `cmd/ailang-worldd/operator_finish_push_test.go` | An explicit fixture marker makes the already-isolated fake Git report success on detach without moving HEAD. Existing push and argv rows remain. |
| M2 | `cmd/ailang-worldd/operator_finish_record_test.go` | Add the missing cleanup-before-record row. The existing lost-reply no-second-record assertion selects `recordFinish` directly after the record becomes observed, since the combined runner turn now has cleanup work. Same missing/error, no POST and unchanged-state assertions. |
| M2 | `cmd/ailang-worldd/operator_finish_remote_test.go` | Keep the existing recorded line assertion. Add the terminal cleanup fixture and exact QUICKSTART mirror. |
| M2 | `host/store/operatorderive_drift_test.go` | Read the sketch's new cleaned input in the existing `finishRemoteLine` binding. Every old row still executes. |

| Commit-creating fixture Git call | Explicit identity |
|---|---|
| New M1 and M2 test lines | Zero. Cleanup's new `worktree add --detach`, symbolic-ref and update-ref act on already-present commits. |
| Scratch Git CAS probe, outside the stage and product diff | `git -c user.name=Fixture -c user.email=fixture@invalid commit --allow-empty` seeds the linked worktree. |
| Inherited `operator_finish_push_test.go` bare `commit-tree -m "not an ancestor"` | `-c user.name=Fixture -c user.email=fixture@invalid`. |
| Inherited `operator_finish_route_test.go` local `commit-tree` for the foreign HEAD | `-c user.name=Fixture -c user.email=fixture@invalid`. |
| Inherited `operator_finish_readback_test.go` changed F6 subject fixture `commit --allow-empty --no-verify` | `-c user.name=Fixture -c user.email=fixture@invalid`. |
| Shared preset fixture's inherited empty feature commit | Explicit `-c user.name=test -c user.email=test@example.invalid` already in base `cmd/ailang-worldd/preset_test.go:57`. The existing runner commit uses the reviewed `Fixture Operator <fixture@example.invalid>` committer in the real local-finish seam. |

**Outside fixture audit.** The real route creates an actual linked worktree and fake finish preset in `t.TempDir()`. The bare repo is cloned locally after start and already holds the original base. The actual push phase transfers the finished object before `remoteFinish` sets refs. Base `cmd/ailang-worldd/operator_finish_remote_test.go:238–242` checks both objects with `cat-file -e` before either update-ref. The test creates the bare race object with commit-tree in that bare repository. Other positive remote rows use real Git pushes to the local bare repo, so their refs likewise name present objects. New cleanup worktree and ref changes are local to the approved repository, using the same known SHA or its locally present base.

The signed cards come from the real canonical V3 helper and fixture signer. Every forged route POST uses the captured real request and a proof over the actual receipt bytes. The old used-only object uses the real `EpisodeFinish` codec and its content hash. The test installs that immutable object before pointing the used head at it. Cleanup's head restoration names the existing real World object; receipt mutations only exercise already migrated rows. Fake gh writes use the view/create shape parsed by `cmd/ailang-worldd/episode_finish_dispatch.go:116` and the existing route files created before dispatch. Its subprocess asserts absence of ambient `GH_TOKEN` and `GH_CONFIG_DIR`. New credential rows use `authority.Mint` and `authority.MintResumed` with a nonempty grant and injected timestamp beyond prior expiries. The fake Git no-effect marker exists only within its refused action. No real remote, Chrome profile, LaunchAgent, model command, gh config or credential store is used.

The listener-free fixture rehearsal used a private scratch copy with the same real mux, Git, migrated stores and signing, using an in-process transport. It exposed a World-hash witness that treated the intended CAS as a refusal, a missing mint grant and a terminal projection gated on owner. The final result is recorded below. This fixture audit supplies no listener mutant verdict.

````text socket-free-fixture-audit
base --- PASS: TestOperatorFinishRouteWorker (87.41s)
base uptime=14:34  4 users, load averages: 52.72 47.46 40.72
base /Users/voightkampff/.ailang/state/world-iter461/plan-scratch/rt-shadow-route.NjLDsP/route.log
M1 --- PASS: TestOperatorFinishRouteWorker (99.29s)
M1 uptime=14:37  4 users, load averages: 84.58 62.40 47.97
M1 /Users/voightkampff/.ailang/state/world-iter461/plan-scratch/rt-shadow-route.Z8174G/route.log
M2 --- PASS: TestOperatorFinishRouteWorker (56.97s)
M2 uptime=14:40  4 users, load averages: 57.42 62.41 50.96
M2 /Users/voightkampff/.ailang/state/world-iter461/plan-scratch/rt-shadow-route.cQOz96/route.log
A prior sticky M2 shadow saw inherited card/body-scrub fail at GitHub readiness step 5 under load; the fresh base/M1/M2 controls above passed.
Both live listener and Chrome verdicts remain UNINFORMATIVE UNDER SANDBOX.
````


### 5.5 Stem selectors and asset inventories

`stem-inventory.py` records each touched file's same-package stem matches and generated exact `-run` groups. It includes test files that hold fixture helpers without a top-level test, all daemon `TestEpisodeFinish*` names, every QUICKSTART reader found, and pinned status, golden, CSP and client asset readers. The fabricated `TestEpisodeFinishFabricatedS11d` must print `MISSING`. The fast entry runs the audited listener-free subset. The full generated inventory runs on every stage outside, with browser names in the paired Chrome leg. `TestFinishProductionGHArgv` is an invariant member.

````text stem-matched-M1
FILE cmd/ailang-worldd/operator_finish_record_fields_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishChecks TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_record_guards_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishChecks TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_remote_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishChecks TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE host/daemon/episode_finish_round2_test.go TestEpisodeFinishApproveRefusesRecord TestEpisodeFinishAuthorizationPrecedesBody TestEpisodeFinishOperatorProofAC11 TestEpisodeFinishOperatorProofExpiryBoundary TestEpisodeFinishRecordRechecksScopeExpiry TestEpisodeFinishRecordReuseAndSingleUse TestEpisodeFinishScopeExpiry TestEpisodeFinishTerminalApprovalReuse
NEGATIVE TestEpisodeFinishFabricatedS11d MISSING
SELECT cmd/ailang-worldd TestAwaitVerbConfirmationEnds|TestCLICredentialWriterSites|TestCanonicalFinishArgv|TestConfirmPageConfirmsWithAPasskeyInChrome|TestConfirmPageShowsTheFinishPromptInChrome|TestDemoPublishManifestAbsent|TestDemoSeedApprovalBudgetControl|TestDemoSeedApprovalControls|TestDemoSeedApprovalPacket|TestDemoSeedAuthenticatedCommits|TestDemoSeedCommitFailures|TestDemoSeedEndToEnd|TestDemoSeedHelpPreparation|TestDemoSeedM4bBoundaryControls|TestDemoSeedManifestReferences|TestDemoSeedPacketControls|TestDemoSeedPacketObjectControls|TestDemoSeedPreflightRefusals|TestDemoSeedProofStage|TestDemoSeedReadTestCheck|TestDemoSeedRejectsToolReportRefusals|TestDemoSeedRequiredIdentities|TestDemoSeedRosterKindMismatchRefuses|TestDemoSeedRosterPageControls|TestDemoSeedToolGuardControls|TestDemoSeedWhyNamedLinks|TestEpisodeFinishApprovalReuse|TestEpisodeFinishAttributionCommitDryRunAC5AC6|TestEpisodeFinishBytesAC8|TestEpisodeFinishChangeBaseNewestFirstParent|TestEpisodeFinishChecksAC3|TestEpisodeFinishCredentialsMismatch|TestEpisodeFinishDeclineAC7|TestEpisodeFinishDetachAfterRecord|TestEpisodeFinishDetachedPushFailedRefuses|TestEpisodeFinishDispatchAC9AC11AC12|TestEpisodeFinishFenceAC1|TestEpisodeFinishFinishedRerun|TestEpisodeFinishFixupBranchMovedRefuses|TestEpisodeFinishFixupKilledAfterCommitNotFinished|TestEpisodeFinishFixupReattach|TestEpisodeFinishFixupRound|TestEpisodeFinishHelp|TestEpisodeFinishInfersPresetFromStartRecord|TestEpisodeFinishOutcomesAC10|TestEpisodeFinishProtected|TestEpisodeFinishRecordFailureKeepsSession|TestEpisodeFinishRerunAC10|TestEpisodeFinishResumeAC13|TestEpisodeFinishResumeGuards|TestEpisodeFinishReuseTermsEach|TestEpisodeFinishRevokeFailureF10|TestEpisodeFinishRevokeRealErrorIsF10|TestEpisodeFinishStaleRoundBodyRefused|TestEpisodeFinishUnsandboxedAC4|TestEpisodeFinishValidationAC2|TestFinishConfirmOnSurfaceDispatchesTheNamedDecision|TestFinishConfirmOnSurfaceInChrome|TestFinishConfirmOnSurfaceKeepsTheCommit|TestFinishConfirmOnSurfaceOpensThePR|TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision|TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck|TestFinishConfirmOnSurfaceRefusesBeforeTheStore|TestFinishConfirmOnSurfaceRerunsAndTypedPrompt|TestFinishConfirmOnSurfaceResumeReusesTheApproval|TestFinishMarkdownCLIRefusalsLoopback|TestFinishMarkdownOrderCapAndAC5|TestFinishProductionGHArgv|TestFinishProductionGHIdentity|TestFinishPromptIsTheGolden|TestFinishRepository|TestFinishSharedScrubVectors|TestFinishVerbRequestFields|TestMarketingDocumentedServeSelectsStill|TestOperatorCommitFailed|TestOperatorCommitFailureInputRecheck|TestOperatorCommitIdentity|TestOperatorCommitReconcile|TestOperatorCommitReservationFence|TestOperatorCommitResumeReserved|TestOperatorFakePresetEligibility|TestOperatorFileAllowanceOrigin|TestOperatorFilePublicationAdmission|TestOperatorFileReadbackMetadata|TestOperatorFilesReconcile|TestOperatorFinishAuth|TestOperatorFinishAuthInstall|TestOperatorFinishBodyChecks|TestOperatorFinishCaptureBounds|TestOperatorFinishChecks|TestOperatorFinishConfigReplacement|TestOperatorFinishF1|TestOperatorFinishJournalOnce|TestOperatorFinishManifestCapture|TestOperatorFinishNoProof|TestOperatorFinishPrep|TestOperatorFinishPrepExpiry|TestOperatorFinishProofScope|TestOperatorFinishPushChildLock|TestOperatorFinishReadReplacement|TestOperatorFinishReadiness|TestOperatorFinishReadyRoute|TestOperatorFinishResumeEvidence|TestOperatorFinishRouteWorker|TestOperatorFinishStale|TestOperatorFinishTTYParity|TestOperatorFinishToolPins|TestOperatorFinishUnsandboxed|TestOperatorFinishVerbArgv|TestOperatorFinishWalkthroughInChrome|TestOperatorFinishWorktreeFence|TestOperatorFinishWorldEvidence|TestOperatorMintRecovery|TestOperatorMintRecoveryArgs|TestOperatorMintRecoveryLockedRead|TestOperatorMintTokenReadback|TestOperatorProductionDeadlines|TestOperatorStartCollisions|TestOperatorStartOnce|TestOperatorStartWalkthroughInChrome|TestOperatorWorktreeDispositionCAS|TestOperatorWorktreeWindow|TestPasskeyFixtureGeneratorRefuses|TestPasskeyPageRecordsTheFixtures|TestPollVerbRequestRechecks|TestPresetCheckMatcherUsesProfileGrammarAndTimeout|TestPresetDeclineAndNoTerminal|TestPresetDerivedCollisionsAndExistingBranch|TestPresetInitSeToolsModeAndModel|TestPresetRefusalsBeforeDaemon|TestPresetSharedGraderVectors|TestPresetStartLocalBaseAndPinnedHistory|TestPresetVerbsAndService|TestProfileInitAilangAndLifecycle|TestProfileInitGoRepo|TestProfileInitHelp|TestProfileInitPackageJSON|TestProfileInitPythonUvRepo|TestProfileInitQuickstartLineMatchesTheCLI|TestProfileInitRefusals|TestProfileInitShapesMatchTheMeasuredProfiles|TestProfileInitWritesNothingWhenACommandIsNotInItsToolchain|TestProfileInitWritesOnceExclusively|TestPutFinishVerbRequestRefusals|TestQuickstartAttendedStepsBoxMatchesSection9|TestQuickstartRunnerMintRecovery|TestQuickstartSection10FlagsMatchTheCLI|TestQuickstartSection11FlagsMatchTheCLI|TestQuickstartSection18CardMatchesThePage|TestQuickstartSection18FlagsMatchTheCLI|TestQuickstartSection19MatchesTheBar|TestQuickstartSection20MatchesTheFinishFlag|TestQuickstartSection22RunsVerbatim|TestQuickstartSection9FlagsMatchTheCLI|TestQuickstartServiceSectionMatchesTheCLIHelp|TestReadBackFinishDecision|TestRunnerPathRefusalClasses|TestServeExamplesDirDefault|TestServeExecFlagsReachTheDaemonConfig|TestServeRunCapsFlags|TestSessionMintGrantsExpireWithTheSession|TestSessionRevokeByEpisode|TestSessionRootBudgets|TestSurfaceCardLinks|TestSurfaceIndexFetchReports|TestSurfaceIndexFlagRefusals|TestSurfaceIndexHelp|TestSurfaceIndexLoadRig|TestSurfaceIndexRigBounds|TestSurfaceIndexRigFlagRefusals|TestSurfaceIndexValidate|TestVerbBarEpisodeReportInChrome|TestVerbBarWhyInChrome|TestVerbRouteWhyIsTheCLIs|TestWhyBarAdmissionIsTheCLIs|TestWhyCharacterisedPaths|TestWriteFileAtomic
SELECT host/appmanifest TestNarrowGrants|TestParseIsClosed|TestReadCatalog|TestShippedExampleIsValid|TestValidateRefusals
SELECT host/broker TestQuickstartProtectedContract|TestQuickstartSection10ProfilesLoad
SELECT host/daemon TestAGUIBudgetDerivation|TestAGUIClientDisconnectReturns|TestAGUIEntryValueEqualsLogRoute|TestAGUIGlobalCap|TestAGUIGoldenRun|TestAGUIInputErrors|TestAGUIQuickstartControl|TestAGUIRESTGapCrossed|TestAGUIReadPostureMatchesLog|TestAGUIReadStoreSeam|TestAGUIRejectsGET|TestAGUIResumeExact|TestAGUISeesDirectStoreCommit|TestAGUISeveranceResumable|TestAGUIShutdownEndsRuns|TestAGUISlowBodyNeverTruncates|TestAGUISlowReaderCutIsResumable|TestAGUIStockClientStateResume|TestAGUIStoreErrorIsRunError|TestApprovalRoutesRefuseForeignHost|TestApprovalRoutesRegistered|TestApprovePageRoutes|TestConfirmPageAssetsServed|TestConfirmRoutesRegistered|TestConfirmationCardServed|TestConfirmationLinksRequireVerifiedEpisodeAndRecordedFinish|TestDaemonCallerInventoryAliasControl|TestDaemonCredentialWriterSites|TestDaemonDependencyAllowlist|TestDecidePageAssets|TestDecidePageFieldTable|TestEpisodeFinishApproveRefusesRecord|TestEpisodeFinishAuthorizationPrecedesBody|TestEpisodeFinishOperatorProofAC11|TestEpisodeFinishOperatorProofExpiryBoundary|TestEpisodeFinishRecordRechecksScopeExpiry|TestEpisodeFinishRecordReuseAndSingleUse|TestEpisodeFinishScopeExpiry|TestEpisodeFinishTerminalApprovalReuse|TestExecStartupRefusalTable|TestLiveScriptContract|TestMCPAmbientExportsAbsent|TestMCPCrossSurfaceExactSet|TestMCPQuickstartPayloadsVerbatim|TestMCPToolsListMatchesAgentCard|TestOperatorAdmissionHTTP|TestOperatorCardAssets|TestOperatorConfirmHTTP|TestOperatorConfirmProjection|TestOperatorConfirmationAdmissionNeighbours|TestOperatorFinishAdmission|TestOperatorLinksProjection|TestOperatorReplayConflicts|TestOperatorReviewRefusesForgedCatalogue|TestPasskeyPageRoutes|TestQuickstartDecisionPacketSection|TestRequestsJSONConfirmations|TestRequestsJSONConfirmationsGolden|TestSeToolsA2AEndToEnd|TestSeToolsA2APostEffectFailureIsMapped|TestSeToolsE2EBinaryVersions|TestSeToolsExamplesSearchWithoutCorpusRefuses|TestSeToolsMCPEndToEnd|TestSeToolsMCPPostEffectFailureIsLogged|TestSeToolsMCPVisibilityFollowsGrants|TestSeToolsModuleRootResolvesBareImports|TestSeToolsPackageCacheResolvesRegistryImports|TestSeToolsQuickstartPayloadsVerbatim|TestSeToolsRunBenchmarkTasksEndToEnd|TestSeToolsRunEnvGrantAndBudget|TestSeToolsRunReplayIsByteEqual|TestSeToolsSurfaceTaggedInLog|TestSeToolsWorkspaceExecWithoutProfileRefuses|TestSupportedWorkbenchQueryTruthTable|TestSurfaceAppRoutes|TestSurfaceFollowChrome|TestSurfaceFontRoute|TestSurfaceLiveChrome|TestSurfaceModelLiveCursor|TestSurfacePage|TestSurfaceScriptRoute|TestSurfaceSecurityHeaders|TestSurfaceVerbOutcomes|TestWorkbenchErrorPageInert|TestWorkbenchLiveChromeDrill|TestWorkbenchLiveCursorCrossesGap|TestWorkbenchLiveCursorIsResumable|TestWorkbenchLiveQuickstartControl|TestWorkbenchLiveScriptRoute|TestWorkbenchLiveScriptTag|TestWorkbenchLiveStoreError|TestWorkbenchNextLinkOverflowGuard|TestWorkbenchObjectGrade|TestWorkbenchObjectProvenanceWalk|TestWorkbenchPacketEvidenceOnlyThroughRowOneOhFive|TestWorkbenchPacketRefusals|TestWorkbenchPacketRosterAnchoredBounds|TestWorkbenchPacketRosterTestedAndProven|TestWorkbenchPacketValidated|TestWorkbenchPagingProbeStoreError|TestWorkbenchPayloadPreviewBound|TestWorkbenchRefusalBranches|TestWorkbenchRendersSeededWorldAndTimeline|TestWorkbenchRouteIsReadOnly|TestWorkbenchSecurityHeaders|TestWorkbenchSelectedEntry|TestWorkbenchStillAllRegions|TestWorkbenchTimelineBound|TestWorkbenchTimelinePaging|TestWorkbenchWorldPane|TestWorkspaceExecEpisodeSelectsItsProfile
SELECT host/store TestCommitFinishRecord|TestNoNewDeadlineFreeStoreReads|TestOperatorActionLifecycleLaw|TestOperatorDerivationLaws|TestOperatorSchema10|TestOperatorSchema10Constraints|TestProductionContextRoots|TestProductionGoSurface|TestStoreDeadlineGuardDynamic|TestStoreSurfaceTakesContext
SELECT host/surfacepage TestAddressHintsArePinned|TestConfirmCardGolden|TestConfirmPageAssets|TestConfirmPageFailsClosed|TestConfirmPageFieldTable|TestConfirmPageMessage|TestConfirmPageRendersText|TestConfirmPageShowsRefusals|TestConfirmPageStates|TestConfirmPageSubmitsAPasskey|TestConfirmPageSubmitsAnSSHSIG|TestGlyphsSevenBranes|TestHeadCameraUsesTimelineGeometry|TestHistoricalHeadSliceRetainsTheScene|TestLayoutDeterministic|TestLayoutGolden|TestLayoutRigFacts|TestLinksAndBadges|TestNeedsYouConfirmationEmbeddedNewline|TestNeedsYouConfirmationsNonArray|TestNeedsYouListsConfirmations|TestNeedsYouListsDecisions|TestRelativeTimeBoundaries|TestSurfaceAppFollow|TestSurfaceAppMatchesWorkingCopy|TestSurfaceAppPure|TestSurfaceAppShellAssembly|TestSurfaceAppTextIsSelectable|TestSurfaceAppVerbs|TestSurfaceDisplayTitle|TestSurfaceModelDeterministic|TestSurfaceModelGolden|TestSurfaceModelRules|TestSurfaceModelTitles|TestSurfaceModelToday|TestSurfaceStackModelGolden|TestSurfaceStackModelRules|TestVerbDecidePrefixBoundary
````

````text stem-matched-M2
FILE cmd/ailang-worldd/episode_finish.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishChecks TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/episode_finish_resume.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishChecks TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_cleanup.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishChecks TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_cleanup_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishChecks TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_push.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishChecks TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_push_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishChecks TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_record.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishChecks TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_record_fields_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishChecks TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_record_guards_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishChecks TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_record_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishChecks TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_remote_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishChecks TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_runner.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishChecks TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/session.go TestDoctorSessionValidExpiredRevoked TestEpisodeFinishRecordFailureKeepsSession TestEpisodeStartRefusesAnExistingSessionFileBeforeTheTerminal TestHostsLaunchersRefuseWithoutSession TestLaunchInteractiveWallCapIsSessionLeft TestMCPStdioBridgeSSEJSONSessionAndRedaction TestOperatorSessionMintEpisodeExclusion TestRealSessionEnvSignsWithSSHKeygen TestSessionListBesideALiveWriter TestSessionMintGrantsExpireWithTheSession TestSessionMint_ConfirmationRejected TestSessionMint_DistinctCredentials TestSessionMint_OutFileModeAndOnce TestSessionMint_PrintsOnceExactly TestSessionMint_RequiresControllingTerminal TestSessionNewAllowNonGitLeavesGitEpisodesUnchanged TestSessionNewAllowNonGitMintsADegradedEpisode TestSessionNewDeclinedProvisionsNothing TestSessionNewMintFailureRollsBackTheWorktree TestSessionNewPresetEqualsDeclaredEffects TestSessionNewProfileBindsAndNamesTheDigest TestSessionNewProfileRefusals TestSessionNewProvisionsTheWorktreeAndTheSession TestSessionNewReadsTheAnswerFromThePtyWhenStdinIsDevNull TestSessionNewRefusesANonGitEpisodeNamingTheFlag TestSessionNewRefusesAWorkspaceRootHoldingTheStore TestSessionNewValidatesBeforeTheFence TestSessionNewWithACredentialsWriterRunningProvisionsNothing TestSessionNewWithTheDaemonRunningProvisions TestSessionNewWithoutAControllingTerminalRefusesEndToEnd TestSessionNewWithoutATerminalProvisionsNothing TestSessionPtyChildProcess TestSessionResolver TestSessionRevokeAcceptsEitherOrderAndRefusesAnUnknownID TestSessionRevokeByEpisode TestSessionRevokeCLI TestSessionRootBudgets TestSessionVerbsNeverCreateAStore TestSessionVerbsOnAPreSplitStore
FILE host/daemon/episode_finish_round2_test.go TestEpisodeFinishApproveRefusesRecord TestEpisodeFinishAuthorizationPrecedesBody TestEpisodeFinishOperatorProofAC11 TestEpisodeFinishOperatorProofExpiryBoundary TestEpisodeFinishRecordRechecksScopeExpiry TestEpisodeFinishRecordReuseAndSingleUse TestEpisodeFinishScopeExpiry TestEpisodeFinishTerminalApprovalReuse
FILE host/daemon/surface_operator_read.go TestOperatorAdmissionHTTP TestOperatorCardAssets TestOperatorConfirmHTTP TestOperatorConfirmProjection TestOperatorConfirmationAdmissionNeighbours TestOperatorFinishAdmission TestOperatorFinishCardRejectsForeignPRLink TestOperatorFinishLinkedCard TestOperatorLinksProjection TestOperatorReplayConflicts TestOperatorReviewRefusesForgedCatalogue
FILE host/store/credentials.go TestCredentialsBindingNeedsProjectAndDigest TestCredentialsMethodsRequireADeadline TestCredentialsMintAndRevokeBesideALiveWorldWriter TestCredentialsNewerThanTenIsRefused TestCredentialsSchema7SurfaceApprovals TestCredentialsSchema8KeyDecisions TestCredentialsSchema9VerbRequests TestCredentialsSchemaMatchesCanonicalDDL TestCredentialsSessionVerbsLeaveAVersion1StoreAlone TestCredentialsUpgradeToV4 TestCredentialsUpgradeToV6 TestCredentialsUpgradeV1KeepsEveryRowUnboundAndIsIdempotent TestCredentialsV4WithoutMintRequestsIsRefused TestCredentialsV5WithoutApproversIsRefused TestDefaultCredentialsPathIsBesideTheWorldStore TestDroppedCredentialsTableIsRefused TestMigrateCredentialsConflictRefusesEverything TestMigrateCredentialsCrashHelper TestMigrateCredentialsFreshStore TestMigrateCredentialsInterruptedRollsBack TestMigrateCredentialsIsIdempotent TestMigrateCredentialsMovesEveryRowAndLeavesNone TestMigrateCredentialsRefusesAHeldWorldLock TestMigrateCredentialsRefusesTheWorldStoreAsTarget TestMigrateCredentialsSurvivesProcessDeath TestMigrateCredentialsZeroCredentials TestOlderCredentialsStoreErrorText TestOpenCredentialsReadOnlyNeverCreates TestOpenCredentialsRefusesAWorldStore
FILE host/store/operator_finish_cleanup.go TestCommitFinishRecord TestNextOperatorFinishCard TestOperatorFinishCardExpiry TestOperatorFinishCardLink TestOperatorFinishCleanupCAS TestOperatorFinishCompletedLaunch TestOperatorFinishLinkedCard TestOperatorFinishLinkedCardSchema9 TestOperatorFinishPushDispatch TestOperatorFinishPushReservation TestOperatorFinishReadiness TestOperatorFinishRemoteSteps TestPutLinkedVerbRequest
FILE host/store/operator_finish_cleanup_test.go TestCommitFinishRecord TestNextOperatorFinishCard TestOperatorFinishCardExpiry TestOperatorFinishCardLink TestOperatorFinishCleanupCAS TestOperatorFinishCompletedLaunch TestOperatorFinishLinkedCard TestOperatorFinishLinkedCardSchema9 TestOperatorFinishPushDispatch TestOperatorFinishPushReservation TestOperatorFinishReadiness TestOperatorFinishRemoteSteps TestPutLinkedVerbRequest
FILE host/store/operator_finish_remote.go TestCommitFinishRecord TestNextOperatorFinishCard TestOperatorFinishCardExpiry TestOperatorFinishCardLink TestOperatorFinishCleanupCAS TestOperatorFinishCompletedLaunch TestOperatorFinishLinkedCard TestOperatorFinishLinkedCardSchema9 TestOperatorFinishPushDispatch TestOperatorFinishPushReservation TestOperatorFinishReadiness TestOperatorFinishRemoteSteps TestPutLinkedVerbRequest
FILE host/store/operatorderive_drift_test.go TestOperatorDerivationLaws
NEGATIVE TestEpisodeFinishFabricatedS11d MISSING
SELECT cmd/ailang-worldd TestAwaitVerbConfirmationEnds|TestCLICredentialWriterSites|TestCanonicalFinishArgv|TestConfirmPageConfirmsWithAPasskeyInChrome|TestConfirmPageShowsTheFinishPromptInChrome|TestDemoPublishManifestAbsent|TestDemoSeedApprovalBudgetControl|TestDemoSeedApprovalControls|TestDemoSeedApprovalPacket|TestDemoSeedAuthenticatedCommits|TestDemoSeedCommitFailures|TestDemoSeedEndToEnd|TestDemoSeedHelpPreparation|TestDemoSeedM4bBoundaryControls|TestDemoSeedManifestReferences|TestDemoSeedPacketControls|TestDemoSeedPacketObjectControls|TestDemoSeedPreflightRefusals|TestDemoSeedProofStage|TestDemoSeedReadTestCheck|TestDemoSeedRejectsToolReportRefusals|TestDemoSeedRequiredIdentities|TestDemoSeedRosterKindMismatchRefuses|TestDemoSeedRosterPageControls|TestDemoSeedToolGuardControls|TestDemoSeedWhyNamedLinks|TestDoctorSessionValidExpiredRevoked|TestEpisodeFinishApprovalReuse|TestEpisodeFinishAttributionCommitDryRunAC5AC6|TestEpisodeFinishBytesAC8|TestEpisodeFinishChangeBaseNewestFirstParent|TestEpisodeFinishChecksAC3|TestEpisodeFinishCredentialsMismatch|TestEpisodeFinishDeclineAC7|TestEpisodeFinishDetachAfterRecord|TestEpisodeFinishDetachedPushFailedRefuses|TestEpisodeFinishDispatchAC9AC11AC12|TestEpisodeFinishFenceAC1|TestEpisodeFinishFinishedRerun|TestEpisodeFinishFixupBranchMovedRefuses|TestEpisodeFinishFixupKilledAfterCommitNotFinished|TestEpisodeFinishFixupReattach|TestEpisodeFinishFixupRound|TestEpisodeFinishHelp|TestEpisodeFinishInfersPresetFromStartRecord|TestEpisodeFinishOutcomesAC10|TestEpisodeFinishProtected|TestEpisodeFinishRecordFailureKeepsSession|TestEpisodeFinishRerunAC10|TestEpisodeFinishResumeAC13|TestEpisodeFinishResumeGuards|TestEpisodeFinishReuseTermsEach|TestEpisodeFinishRevokeFailureF10|TestEpisodeFinishRevokeRealErrorIsF10|TestEpisodeFinishStaleRoundBodyRefused|TestEpisodeFinishUnsandboxedAC4|TestEpisodeFinishValidationAC2|TestEpisodeStartRefusesAnExistingSessionFileBeforeTheTerminal|TestFinishConfirmOnSurfaceDispatchesTheNamedDecision|TestFinishConfirmOnSurfaceInChrome|TestFinishConfirmOnSurfaceKeepsTheCommit|TestFinishConfirmOnSurfaceOpensThePR|TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision|TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck|TestFinishConfirmOnSurfaceRefusesBeforeTheStore|TestFinishConfirmOnSurfaceRerunsAndTypedPrompt|TestFinishConfirmOnSurfaceResumeReusesTheApproval|TestFinishMarkdownCLIRefusalsLoopback|TestFinishMarkdownOrderCapAndAC5|TestFinishProductionGHArgv|TestFinishProductionGHIdentity|TestFinishPromptIsTheGolden|TestFinishRepository|TestFinishSharedScrubVectors|TestFinishVerbRequestFields|TestHostsLaunchersRefuseWithoutSession|TestLaunchInteractiveWallCapIsSessionLeft|TestMCPStdioBridgeSSEJSONSessionAndRedaction|TestMarketingDocumentedServeSelectsStill|TestOperatorCommitFailed|TestOperatorCommitFailureInputRecheck|TestOperatorCommitIdentity|TestOperatorCommitReconcile|TestOperatorCommitReservationFence|TestOperatorCommitResumeReserved|TestOperatorFakePresetEligibility|TestOperatorFileAllowanceOrigin|TestOperatorFilePublicationAdmission|TestOperatorFileReadbackMetadata|TestOperatorFilesReconcile|TestOperatorFinishAuth|TestOperatorFinishAuthInstall|TestOperatorFinishBodyChecks|TestOperatorFinishCaptureBounds|TestOperatorFinishChecks|TestOperatorFinishConfigReplacement|TestOperatorFinishF1|TestOperatorFinishJournalOnce|TestOperatorFinishManifestCapture|TestOperatorFinishNoProof|TestOperatorFinishPrep|TestOperatorFinishPrepExpiry|TestOperatorFinishProofScope|TestOperatorFinishPushChildLock|TestOperatorFinishReadReplacement|TestOperatorFinishReadiness|TestOperatorFinishReadyRoute|TestOperatorFinishResumeEvidence|TestOperatorFinishRouteWorker|TestOperatorFinishStale|TestOperatorFinishTTYParity|TestOperatorFinishToolPins|TestOperatorFinishUnsandboxed|TestOperatorFinishVerbArgv|TestOperatorFinishWalkthroughInChrome|TestOperatorFinishWorktreeFence|TestOperatorFinishWorldEvidence|TestOperatorMintRecovery|TestOperatorMintRecoveryArgs|TestOperatorMintRecoveryLockedRead|TestOperatorMintTokenReadback|TestOperatorProductionDeadlines|TestOperatorSessionMintEpisodeExclusion|TestOperatorStartCollisions|TestOperatorStartOnce|TestOperatorStartWalkthroughInChrome|TestOperatorWorktreeDispositionCAS|TestOperatorWorktreeWindow|TestPasskeyFixtureGeneratorRefuses|TestPasskeyPageRecordsTheFixtures|TestPollVerbRequestRechecks|TestPresetCheckMatcherUsesProfileGrammarAndTimeout|TestPresetDeclineAndNoTerminal|TestPresetDerivedCollisionsAndExistingBranch|TestPresetInitSeToolsModeAndModel|TestPresetRefusalsBeforeDaemon|TestPresetSharedGraderVectors|TestPresetStartLocalBaseAndPinnedHistory|TestPresetVerbsAndService|TestProfileInitAilangAndLifecycle|TestProfileInitGoRepo|TestProfileInitHelp|TestProfileInitPackageJSON|TestProfileInitPythonUvRepo|TestProfileInitQuickstartLineMatchesTheCLI|TestProfileInitRefusals|TestProfileInitShapesMatchTheMeasuredProfiles|TestProfileInitWritesNothingWhenACommandIsNotInItsToolchain|TestProfileInitWritesOnceExclusively|TestPutFinishVerbRequestRefusals|TestQuickstartAttendedStepsBoxMatchesSection9|TestQuickstartRunnerMintRecovery|TestQuickstartSection10FlagsMatchTheCLI|TestQuickstartSection11FlagsMatchTheCLI|TestQuickstartSection18CardMatchesThePage|TestQuickstartSection18FlagsMatchTheCLI|TestQuickstartSection19MatchesTheBar|TestQuickstartSection20MatchesTheFinishFlag|TestQuickstartSection22RunsVerbatim|TestQuickstartSection9FlagsMatchTheCLI|TestQuickstartServiceSectionMatchesTheCLIHelp|TestReadBackFinishDecision|TestRealSessionEnvSignsWithSSHKeygen|TestRunnerPathRefusalClasses|TestServeExamplesDirDefault|TestServeExecFlagsReachTheDaemonConfig|TestServeRunCapsFlags|TestSessionListBesideALiveWriter|TestSessionMintGrantsExpireWithTheSession|TestSessionMint_ConfirmationRejected|TestSessionMint_DistinctCredentials|TestSessionMint_OutFileModeAndOnce|TestSessionMint_PrintsOnceExactly|TestSessionMint_RequiresControllingTerminal|TestSessionNewAllowNonGitLeavesGitEpisodesUnchanged|TestSessionNewAllowNonGitMintsADegradedEpisode|TestSessionNewDeclinedProvisionsNothing|TestSessionNewMintFailureRollsBackTheWorktree|TestSessionNewPresetEqualsDeclaredEffects|TestSessionNewProfileBindsAndNamesTheDigest|TestSessionNewProfileRefusals|TestSessionNewProvisionsTheWorktreeAndTheSession|TestSessionNewReadsTheAnswerFromThePtyWhenStdinIsDevNull|TestSessionNewRefusesANonGitEpisodeNamingTheFlag|TestSessionNewRefusesAWorkspaceRootHoldingTheStore|TestSessionNewValidatesBeforeTheFence|TestSessionNewWithACredentialsWriterRunningProvisionsNothing|TestSessionNewWithTheDaemonRunningProvisions|TestSessionNewWithoutAControllingTerminalRefusesEndToEnd|TestSessionNewWithoutATerminalProvisionsNothing|TestSessionPtyChildProcess|TestSessionResolver|TestSessionRevokeAcceptsEitherOrderAndRefusesAnUnknownID|TestSessionRevokeByEpisode|TestSessionRevokeCLI|TestSessionRootBudgets|TestSessionVerbsNeverCreateAStore|TestSessionVerbsOnAPreSplitStore|TestSurfaceCardLinks|TestSurfaceIndexFetchReports|TestSurfaceIndexFlagRefusals|TestSurfaceIndexHelp|TestSurfaceIndexLoadRig|TestSurfaceIndexRigBounds|TestSurfaceIndexRigFlagRefusals|TestSurfaceIndexValidate|TestVerbBarEpisodeReportInChrome|TestVerbBarWhyInChrome|TestVerbRouteWhyIsTheCLIs|TestWhyBarAdmissionIsTheCLIs|TestWhyCharacterisedPaths|TestWriteFileAtomic
SELECT host/appmanifest TestNarrowGrants|TestParseIsClosed|TestReadCatalog|TestShippedExampleIsValid|TestValidateRefusals
SELECT host/broker TestQuickstartProtectedContract|TestQuickstartSection10ProfilesLoad
SELECT host/daemon TestAGUIBudgetDerivation|TestAGUIClientDisconnectReturns|TestAGUIEntryValueEqualsLogRoute|TestAGUIGlobalCap|TestAGUIGoldenRun|TestAGUIInputErrors|TestAGUIQuickstartControl|TestAGUIRESTGapCrossed|TestAGUIReadPostureMatchesLog|TestAGUIReadStoreSeam|TestAGUIRejectsGET|TestAGUIResumeExact|TestAGUISeesDirectStoreCommit|TestAGUISeveranceResumable|TestAGUIShutdownEndsRuns|TestAGUISlowBodyNeverTruncates|TestAGUISlowReaderCutIsResumable|TestAGUIStockClientStateResume|TestAGUIStoreErrorIsRunError|TestApprovalRoutesRefuseForeignHost|TestApprovalRoutesRegistered|TestApprovePageRoutes|TestConfirmPageAssetsServed|TestConfirmRoutesRegistered|TestConfirmationCardServed|TestConfirmationLinksRequireVerifiedEpisodeAndRecordedFinish|TestDaemonCallerInventoryAliasControl|TestDaemonCredentialWriterSites|TestDaemonDependencyAllowlist|TestDecidePageAssets|TestDecidePageFieldTable|TestEpisodeFinishApproveRefusesRecord|TestEpisodeFinishAuthorizationPrecedesBody|TestEpisodeFinishOperatorProofAC11|TestEpisodeFinishOperatorProofExpiryBoundary|TestEpisodeFinishRecordRechecksScopeExpiry|TestEpisodeFinishRecordReuseAndSingleUse|TestEpisodeFinishScopeExpiry|TestEpisodeFinishTerminalApprovalReuse|TestExecStartupRefusalTable|TestLiveScriptContract|TestMCPAmbientExportsAbsent|TestMCPCrossSurfaceExactSet|TestMCPQuickstartPayloadsVerbatim|TestMCPToolsListMatchesAgentCard|TestOperatorAdmissionHTTP|TestOperatorCardAssets|TestOperatorConfirmHTTP|TestOperatorConfirmProjection|TestOperatorConfirmationAdmissionNeighbours|TestOperatorFinishAdmission|TestOperatorFinishCardRejectsForeignPRLink|TestOperatorFinishLinkedCard|TestOperatorLinksProjection|TestOperatorReplayConflicts|TestOperatorReviewRefusesForgedCatalogue|TestPasskeyPageRoutes|TestQuickstartDecisionPacketSection|TestRequestsJSONConfirmations|TestRequestsJSONConfirmationsGolden|TestSeToolsA2AEndToEnd|TestSeToolsA2APostEffectFailureIsMapped|TestSeToolsE2EBinaryVersions|TestSeToolsExamplesSearchWithoutCorpusRefuses|TestSeToolsMCPEndToEnd|TestSeToolsMCPPostEffectFailureIsLogged|TestSeToolsMCPVisibilityFollowsGrants|TestSeToolsModuleRootResolvesBareImports|TestSeToolsPackageCacheResolvesRegistryImports|TestSeToolsQuickstartPayloadsVerbatim|TestSeToolsRunBenchmarkTasksEndToEnd|TestSeToolsRunEnvGrantAndBudget|TestSeToolsRunReplayIsByteEqual|TestSeToolsSurfaceTaggedInLog|TestSeToolsWorkspaceExecWithoutProfileRefuses|TestSupportedWorkbenchQueryTruthTable|TestSurfaceAppRoutes|TestSurfaceFollowChrome|TestSurfaceFontRoute|TestSurfaceLiveChrome|TestSurfaceModelLiveCursor|TestSurfacePage|TestSurfaceScriptRoute|TestSurfaceSecurityHeaders|TestSurfaceVerbOutcomes|TestWorkbenchErrorPageInert|TestWorkbenchLiveChromeDrill|TestWorkbenchLiveCursorCrossesGap|TestWorkbenchLiveCursorIsResumable|TestWorkbenchLiveQuickstartControl|TestWorkbenchLiveScriptRoute|TestWorkbenchLiveScriptTag|TestWorkbenchLiveStoreError|TestWorkbenchNextLinkOverflowGuard|TestWorkbenchObjectGrade|TestWorkbenchObjectProvenanceWalk|TestWorkbenchPacketEvidenceOnlyThroughRowOneOhFive|TestWorkbenchPacketRefusals|TestWorkbenchPacketRosterAnchoredBounds|TestWorkbenchPacketRosterTestedAndProven|TestWorkbenchPacketValidated|TestWorkbenchPagingProbeStoreError|TestWorkbenchPayloadPreviewBound|TestWorkbenchRefusalBranches|TestWorkbenchRendersSeededWorldAndTimeline|TestWorkbenchRouteIsReadOnly|TestWorkbenchSecurityHeaders|TestWorkbenchSelectedEntry|TestWorkbenchStillAllRegions|TestWorkbenchTimelineBound|TestWorkbenchTimelinePaging|TestWorkbenchWorldPane|TestWorkspaceExecEpisodeSelectsItsProfile
SELECT host/store TestCommitFinishRecord|TestCredentialsBindingNeedsProjectAndDigest|TestCredentialsMethodsRequireADeadline|TestCredentialsMintAndRevokeBesideALiveWorldWriter|TestCredentialsNewerThanTenIsRefused|TestCredentialsSchema7SurfaceApprovals|TestCredentialsSchema8KeyDecisions|TestCredentialsSchema9VerbRequests|TestCredentialsSchemaMatchesCanonicalDDL|TestCredentialsSessionVerbsLeaveAVersion1StoreAlone|TestCredentialsUpgradeToV4|TestCredentialsUpgradeToV6|TestCredentialsUpgradeV1KeepsEveryRowUnboundAndIsIdempotent|TestCredentialsV4WithoutMintRequestsIsRefused|TestCredentialsV5WithoutApproversIsRefused|TestDefaultCredentialsPathIsBesideTheWorldStore|TestDroppedCredentialsTableIsRefused|TestMigrateCredentialsConflictRefusesEverything|TestMigrateCredentialsCrashHelper|TestMigrateCredentialsFreshStore|TestMigrateCredentialsInterruptedRollsBack|TestMigrateCredentialsIsIdempotent|TestMigrateCredentialsMovesEveryRowAndLeavesNone|TestMigrateCredentialsRefusesAHeldWorldLock|TestMigrateCredentialsRefusesTheWorldStoreAsTarget|TestMigrateCredentialsSurvivesProcessDeath|TestMigrateCredentialsZeroCredentials|TestNextOperatorFinishCard|TestNoNewDeadlineFreeStoreReads|TestOlderCredentialsStoreErrorText|TestOpenCredentialsReadOnlyNeverCreates|TestOpenCredentialsRefusesAWorldStore|TestOperatorActionLifecycleLaw|TestOperatorDerivationLaws|TestOperatorFinishCardExpiry|TestOperatorFinishCardLink|TestOperatorFinishCleanupCAS|TestOperatorFinishCompletedLaunch|TestOperatorFinishLinkedCard|TestOperatorFinishLinkedCardSchema9|TestOperatorFinishPushDispatch|TestOperatorFinishPushReservation|TestOperatorFinishReadiness|TestOperatorFinishRemoteSteps|TestOperatorSchema10|TestOperatorSchema10Constraints|TestProductionContextRoots|TestProductionGoSurface|TestPutLinkedVerbRequest|TestStoreDeadlineGuardDynamic|TestStoreSurfaceTakesContext
SELECT host/surfacepage TestAddressHintsArePinned|TestConfirmCardGolden|TestConfirmPageAssets|TestConfirmPageFailsClosed|TestConfirmPageFieldTable|TestConfirmPageMessage|TestConfirmPageRendersText|TestConfirmPageShowsRefusals|TestConfirmPageStates|TestConfirmPageSubmitsAPasskey|TestConfirmPageSubmitsAnSSHSIG|TestGlyphsSevenBranes|TestHeadCameraUsesTimelineGeometry|TestHistoricalHeadSliceRetainsTheScene|TestLayoutDeterministic|TestLayoutGolden|TestLayoutRigFacts|TestLinksAndBadges|TestNeedsYouConfirmationEmbeddedNewline|TestNeedsYouConfirmationsNonArray|TestNeedsYouListsConfirmations|TestNeedsYouListsDecisions|TestRelativeTimeBoundaries|TestSurfaceAppFollow|TestSurfaceAppMatchesWorkingCopy|TestSurfaceAppPure|TestSurfaceAppShellAssembly|TestSurfaceAppTextIsSelectable|TestSurfaceAppVerbs|TestSurfaceDisplayTitle|TestSurfaceModelDeterministic|TestSurfaceModelGolden|TestSurfaceModelRules|TestSurfaceModelTitles|TestSurfaceModelToday|TestSurfaceStackModelGolden|TestSurfaceStackModelRules|TestVerbDecidePrefixBoundary
````


### 5.6 Named mutation ledger

Primary ledger `$S/rt-mutants-M2/ledger`. Each outside line has the exact Go command. A target always uses the path printed by Go. Route tests depend on the enclosing chronological fixture, so the command runs that parent and requires the exact child's failure and assertion.

Final sandbox run: 9 KILLED, 1 must-live SURVIVED, 27 PENDING-OUTSIDE, zero instrument failures. `UNEXPECTED 0`, `MUTANT_TREE_RESTORED`, `ALL_DONE`.

````text named-ledger
o460-handler-observed-repair-flag-false PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/record-observed/used-only-repair go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
o460-verify-base-sha-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/record-observed/forged-base go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
o460-verify-reportsha-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/record-observed/forged-report-digest go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
o460-verify-draft-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/record-observed/forged-draft go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
o460-verify-receipt-ref-allowed PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/record-observed/premature-receipt-ref go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
o460-verify-step-version-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/record-observed/daemon-record-version go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
o460-verify-step-owner-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/record-observed/daemon-record-owner go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
o460-store-dispatch-episode-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/record-observed/dispatch-verb-episode go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
o460-runner-dispatch-eq-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/record-observed/runner-dispatch-evidence go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
o460-runner-version-v2-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/record-observed/runner-record-version go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
o460-runner-readback-episode-head-dropped2 PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/record-observed/used-only-runner-readback go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
o460-handler-done-number-dropped KILLED TestEpisodeFinishTerminalApprovalReuse/done-without-pr-number
j459-ctl-must-live-opmsg SURVIVED TestCommitFinishRecord/repair-foreign-used (must-live)
o460-ctl-must-live-limit2 PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/record-observed/lost-reply-once (must-live) go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
m4-terminal-used-lookup-done-only KILLED TestEpisodeFinishTerminalApprovalReuse/pr-failed
cleanup-select-v2 PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/record-observed/cleanup-before-record go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
cleanup-world-readback-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/cleanup/record-head-unproven go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
cleanup-runner-owner-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/cleanup/stale-cleanup-owner go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
cleanup-manifest-worktree-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/cleanup/different-worktree go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
cleanup-pinned-admin-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/cleanup/retry-other-target go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
cleanup-moved-oid-allowed PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/cleanup/moved-head go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
cleanup-other-branch-allowed PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/cleanup/different-ref-same-sha go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
cleanup-detach-readback-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/cleanup/detach-unproven go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
cleanup-detach-always-replayed PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/cleanup/detach-observation-replay go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
cleanup-revoke-readback-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/cleanup/revoke-unproven go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
cleanup-revoke-foreign-id PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/cleanup/revoke-foreign-id go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
cleanup-revoke-refreshes-ids PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/cleanup/revoke-partial-replay go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
cleanup-terminal-never-completes PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/cleanup/terminal-after-receipts go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
cleanup-terminal-card-href-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/cleanup go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
cleanup-terminal-line-dropped KILLED TestOperatorDerivationLaws
cleanup-reserve-unobserved-record KILLED TestOperatorFinishCleanupCAS/unobserved-record
cleanup-dispatch-revoke-early KILLED TestOperatorFinishCleanupCAS/revoke-before-detach
cleanup-dispatch-wrong-frozen-bytes KILLED TestOperatorFinishCleanupCAS/stale-target
cleanup-dispatch-wrong-record-bytes KILLED TestOperatorFinishCleanupCAS/stale-record
cleanup-terminal-before-both-receipts KILLED TestOperatorFinishCleanupCAS/premature-success
cleanup-terminal-wrong-record-bytes KILLED TestOperatorFinishCleanupCAS/terminal-stale-record
cleanup-ctl-must-live-limit2 PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/cleanup/terminal-after-receipts (must-live) go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
````

````text named-mutant-ids.txt
o460-handler-observed-repair-flag-false
o460-verify-base-sha-dropped
o460-verify-reportsha-dropped
o460-verify-draft-dropped
o460-verify-receipt-ref-allowed
o460-verify-step-version-dropped
o460-verify-step-owner-dropped
o460-store-dispatch-episode-dropped
o460-runner-dispatch-eq-dropped
o460-runner-version-v2-dropped
o460-runner-readback-episode-head-dropped2
o460-handler-done-number-dropped
j459-ctl-must-live-opmsg
o460-ctl-must-live-limit2
m4-terminal-used-lookup-done-only
cleanup-select-v2
cleanup-world-readback-dropped
cleanup-runner-owner-dropped
cleanup-manifest-worktree-dropped
cleanup-pinned-admin-dropped
cleanup-moved-oid-allowed
cleanup-other-branch-allowed
cleanup-detach-readback-dropped
cleanup-detach-always-replayed
cleanup-revoke-readback-dropped
cleanup-revoke-foreign-id
cleanup-revoke-refreshes-ids
cleanup-terminal-never-completes
cleanup-terminal-card-href-dropped
cleanup-terminal-line-dropped
cleanup-reserve-unobserved-record
cleanup-dispatch-revoke-early
cleanup-dispatch-wrong-frozen-bytes
cleanup-dispatch-wrong-record-bytes
cleanup-terminal-before-both-receipts
cleanup-terminal-wrong-record-bytes
cleanup-ctl-must-live-limit2
````

````text base-anchor-controls
ANCHOR o460-handler-observed-repair-flag-false host/daemon/episode_finish.go base=1
ANCHOR o460-verify-base-sha-dropped host/daemon/episode_finish_record.go base=1
ANCHOR o460-verify-reportsha-dropped host/daemon/episode_finish_record.go base=1
ANCHOR o460-verify-draft-dropped host/daemon/episode_finish_record.go base=1
ANCHOR o460-verify-receipt-ref-allowed host/daemon/episode_finish_record.go base=1
ANCHOR o460-verify-step-version-dropped host/daemon/episode_finish_record.go base=1
ANCHOR o460-verify-step-owner-dropped host/daemon/episode_finish_record.go base=1
ANCHOR o460-store-dispatch-episode-dropped host/store/operator_finish_record.go base=1
ANCHOR o460-runner-dispatch-eq-dropped cmd/ailang-worldd/operator_finish_record.go base=1
ANCHOR o460-runner-version-v2-dropped cmd/ailang-worldd/operator_finish_record.go base=1
ANCHOR o460-runner-readback-episode-head-dropped2 cmd/ailang-worldd/operator_finish_record.go base=1
ANCHOR o460-handler-done-number-dropped host/daemon/episode_finish.go base=1
ANCHOR j459-ctl-must-live-opmsg host/store/episode_finish_record.go base=1
ANCHOR o460-ctl-must-live-limit2 host/store/operator_finish_record.go base=1
ANCHOR m4-terminal-used-lookup-done-only host/daemon/episode_finish.go base=1
ANCHOR cleanup-select-v2 host/store/operator_finish_cleanup.go M1=0 M2=1
ANCHOR cleanup-world-readback-dropped cmd/ailang-worldd/operator_finish_cleanup.go M1=0 M2=1
ANCHOR cleanup-runner-owner-dropped cmd/ailang-worldd/operator_finish_cleanup.go M1=0 M2=1
ANCHOR cleanup-manifest-worktree-dropped cmd/ailang-worldd/operator_finish_cleanup.go M1=0 M2=1
ANCHOR cleanup-pinned-admin-dropped cmd/ailang-worldd/operator_finish_cleanup.go M1=0 M2=1
ANCHOR cleanup-moved-oid-allowed cmd/ailang-worldd/operator_finish_cleanup.go M1=0 M2=1
ANCHOR cleanup-other-branch-allowed cmd/ailang-worldd/operator_finish_cleanup.go M1=0 M2=1
ANCHOR cleanup-detach-readback-dropped cmd/ailang-worldd/operator_finish_cleanup.go M1=0 M2=1
ANCHOR cleanup-detach-always-replayed cmd/ailang-worldd/operator_finish_cleanup.go M1=0 M2=1
ANCHOR cleanup-revoke-readback-dropped cmd/ailang-worldd/session.go M1=0 M2=1
ANCHOR cleanup-revoke-foreign-id cmd/ailang-worldd/session.go M1=0 M2=1
ANCHOR cleanup-revoke-refreshes-ids cmd/ailang-worldd/operator_finish_cleanup.go M1=0 M2=1
ANCHOR cleanup-terminal-never-completes host/store/operator_finish_cleanup.go M1=0 M2=1
ANCHOR cleanup-terminal-card-href-dropped host/daemon/surface_operator_read.go M1=0 M2=1
ANCHOR cleanup-terminal-line-dropped host/store/operator_finish_remote.go M1=0 M2=1
ANCHOR cleanup-reserve-unobserved-record host/store/operator_finish_cleanup.go M1=0 M2=1
ANCHOR cleanup-dispatch-revoke-early host/store/operator_finish_cleanup.go M1=0 M2=1
ANCHOR cleanup-dispatch-wrong-frozen-bytes host/store/operator_finish_cleanup.go M1=0 M2=1
ANCHOR cleanup-dispatch-wrong-record-bytes host/store/operator_finish_cleanup.go M1=0 M2=1
ANCHOR cleanup-terminal-before-both-receipts host/store/operator_finish_cleanup.go M1=0 M2=1
ANCHOR cleanup-terminal-wrong-record-bytes host/store/operator_finish_cleanup.go M1=0 M2=1
ANCHOR cleanup-ctl-must-live-limit2 host/store/operator_finish_cleanup.go M1=0 M2=1
ANCHOR_CONTROL observed-repair=1 fabricated=0
````


## 6. Files, guards and gate scripts

Scratch is `$HOME/.ailang/state/world-iter461/plan-scratch`. Prior work remains read-only. The base SHA, scratch paths, stage allowlist and controller baseline are explicitly rebased. These copies and the executor's exact extracted copies run on Bash 3.2 with per-command budgets. Scripts use the pinned AILANG/compiler and tool pins and fresh state/cache for Go. The on-disk evidence and shell rehearsal are below.

````text guard-rehearsal
M1 local gate
GATE_LOGS /Users/voightkampff/.ailang/state/world-iter461/plan-scratch/gates.M1.ahNp1h
ASSET_BYTES_IDENTICAL M1 51
LEG build OK
LEG vet-native OK
LEG vet-linux OK
LEG test-compile OK
LEG lawratchet OK
LEG store-laws OK
LEG semantic-share OK
LEG semantic-arms OK
CALLER_CENSUS_CONTROL put=1 record-observed=1
CALLERS production-files-changed stage=0 want=0 control=1
CALLERS production-test-hooks added=0 want=0 control=1
SUBPROCESS_AND_CONTEXT_ROOTS_IDENTICAL 86
ISOLATED_RUN_SITES base=4 stage=4
CALLER_CENSUS_OK
ACCEPT_OK M1 fast
GATE_RESULT issue=0
M2 local gate
GATE_LOGS /Users/voightkampff/.ailang/state/world-iter461/plan-scratch/gates.M2.cz2Cdf
ASSET_BYTES_IDENTICAL M2 51
LEG build OK
LEG vet-native OK
LEG vet-linux OK
LEG test-compile OK
LEG lawratchet OK
LEG store-laws OK
LEG semantic-share OK
LEG semantic-arms OK
LEG verify-ail OK
CALLER_CENSUS_CONTROL put=1 record-observed=1
CALLERS production-files-changed stage=11 want=11 control=1
CALLERS production-test-hooks added=0 want=0 control=1
SUBPROCESS_AND_CONTEXT_ROOTS_IDENTICAL 86
ISOLATED_RUN_SITES base=4 stage=4
CALLER_CENSUS_OK
ACCEPT_OK M2 fast
GATE_RESULT issue=0
   ✓ all 168 operator action sketch named tests pass
✓ verify gate PASSED: 16 required identities verified, 42 named tests pass, 594 se-tools named tests pass
# semantic_share arms: 14 passed, 0 failed
gofmt -l changed Go files: empty for M1 and M2
Terminal seam compatibility: TestEpisodeFinishFinishedRerun TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishDetachAfterRecord TestSessionRevokeByEpisode 
Chrome CI control: WORLD_CHROME=0, go test textual hits=10
Whole verifygate, whole broker and named broker subprocess: UNINFORMATIVE UNDER SANDBOX. See §4.
````

````text bash-3.2-rehearsal
BASH_VERSION 3.2.57(1)-release
REHEARSAL_ROOT /Users/voightkampff/.ailang/state/world-iter461/plan-scratch/rt-shell.v8S1TR
env rc=0
selectors rc=0
bounded rc=0
failset rc=0
mutate-control rc=0
inventory rc=0
numstat rc=0
mkpatch rc=0
mkpatch-bytes rc=0
outside-focused rc=0
outside-whole rc=0
outside-chrome rc=0
accept-outside rc=0
accept-outside-1777 rc=0
accept-outside-race rc=0
commit-guards rc=0
commit-M1 rc=0
commit-M2 rc=0
accept.sh-syntax rc=0
callers.sh-syntax rc=0
gates.sh-syntax rc=0
snapshot.sh-syntax rc=0
named-mutants.sh-syntax rc=0
race-safe.sh-syntax rc=0
apply.sh-syntax rc=0
outside-commands.sh-syntax rc=0
numstat.sh-syntax rc=0
REHEARSAL_ERRORS 0
outside-commands-execution-rehearsal rc=0
gates.sh M1 execution rc=0
gates.sh M2 execution rc=0
callers.sh M1/M2 execution rc=0
accept.sh fast M1/M2 execution rc=0
snapshot.sh M1/M2 execution rc=0
named-mutants.sh M2 execution rc=0
race-safe.sh execution rc=0
bash apply exact fence execution rc=0
````


````bash env.sh
STATE="$HOME/.ailang/state/world-iter461"
S="$STATE/plan-scratch"
B=452705eab278898d493e02e70afedd7bb88fb92a
WORKTREE=/Users/voightkampff/.ailang-slots/ailang-world/world/exec-1
BASE_FAILSETS="$STATE/base"
FAILSET_BASE_COMMIT=$B
export STATE BASE_FAILSETS FAILSET_BASE_COMMIT
export AILANG_BIN="$HOME/.pinned-ailang/v0.64.1/ailang" WORLD_PKG_AILANG_BIN="$HOME/.pinned-ailang/v0.64.1/ailang" WORLD_REQUIRE_SSH_KEYGEN=1
export WORLD_EXEC_NODE=/opt/homebrew/bin/node WORLD_TOOL_AILANG_BIN="$HOME/.pinned-ailang-tools/v0.64.1/ailang"
export GOCACHE="$HOME/.cache/ailang-mission-go" GOPROXY=off GIT_OPTIONAL_LOCKS=0
unset GOFLAGS GH_TOKEN GITHUB_TOKEN GH_ENTERPRISE_TOKEN GITHUB_ENTERPRISE_TOKEN GH_CONFIG_DIR GH_HOST WORLD_PASSKEY_RECORD_DIR WORLD_CHROME WORLD_REQUIRE_PASSKEY_BROWSER

isolate_go() {
  AILANG_STATE_DIR=$(mktemp -d "$1/state.XXXXXX") || return 2
  AILANG_CACHE_DIR=$(mktemp -d "$1/cache.XXXXXX") || return 2
  export AILANG_STATE_DIR AILANG_CACHE_DIR
}
````

````bash selectors.sh
# Permanent complete daemon finish family and CI's known real-binary exclusions.
DAEMON_RECORD='^TestEpisodeFinish'
CMD_SKIP='^(TestCLIAgainstSeToolsDaemon|TestCLINoGenesisIsNoWorldHead|TestDemoSeedApprovalPacket|TestDemoSeedEndToEnd|TestDemoSeedManifestReferences|TestDemoSeedProofStage|TestDemoSeedReadTestCheck|TestDemoSeedRejectsToolReportRefusals|TestDemoSeedRosterKindMismatchRefuses|TestDemoSeedWhyNamedLinks|TestMarketingStillRoutes)$'
BROKER_SUBPROCESS='^TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential$'
LAWS='^(TestOperatorActionLifecycleLaw|TestOperatorDerivationLaws)$'
CMD_ROUTE='^(TestOperatorFinishRouteWorker|TestOperatorFinishReadyRoute)$'
CMD_FAST='^(TestFinishProductionGHArgv|TestFinishProductionGHIdentity|TestCLICredentialWriterSites|TestSessionRootBudgets|TestOperatorProductionDeadlines|TestRunnerPathRefusalClasses|TestQuickstartSection20MatchesTheFinishFlag)$'
DAEMON_SAFE='^(TestDaemonCredentialWriterSites|TestDaemonDependencyAllowlist|TestDaemonCallerInventoryAliasControl|TestOperatorFinishLinkedCard)$'
STORE_FAST='^(TestOperatorActionLifecycleLaw|TestOperatorDerivationLaws|TestCommitFinishRecord|TestOperatorFinishCleanupCAS|TestStoreSurfaceTakesContext|TestStoreDeadlineGuardDynamic|TestNoNewDeadlineFreeStoreReads|TestOperatorSchema10|TestOperatorSchema10Constraints)$'
````

````bash accept.sh
#!/bin/bash
# TREE M1|M2 [fast|outside|outside-1777|outside-race].
set -euo pipefail
TOOLS=$(cd "$(dirname "$0")" && pwd -P)
. "$TOOLS/env.sh"
. "$TOOLS/selectors.sh"
T=$(cd "$1" && pwd -P)
M=$2 mode=${3:-fast}
case "$M" in M1|M2) ;; *) exit 2;; esac
L=$(mktemp -d "${REHEARSAL_ROOT:-$S}/accept.$M.$mode.XXXXXX")
mkdir -m 0700 "$L/tmp"
echo "ACCEPT_LOGS $L"
python3 "$TOOLS/failset.py" --control
python3 "$TOOLS/stem-inventory.py" "$T" "$TOOLS/changed-$M" > "$L/inventory"
grep -Fx 'NEGATIVE TestEpisodeFinishFabricatedS11d MISSING' "$L/inventory"
if [ "${PLAN_REHEARSE:-0}" = 1 ] && [ "$mode" != fast ]; then
  echo "UNINFORMATIVE UNDER SANDBOX: /bin/bash $TOOLS/accept.sh $T $M $mode"
  echo "ACCEPT_REHEARSAL_OK $M $mode"
  exit 0
fi
one() { # tree tag tmp seconds package selector [Go flags]
  local tree=$1 tag=$2 tmp=$3 limit=$4 package=$5 sel=$6 r=0
  shift 6
  isolate_go "$L"
  uptime > "$L/$tag.load"
  printf 'RUN %s (%s) go test -v -count=1 -timeout 20m -run %s %s ./%s/\n' "$tag" "$tree" "$sel" "$*" "$package"
  (cd "$tree" && TMPDIR="$tmp" python3 "$TOOLS/bounded.py" "$limit" go test -v -count=1 -timeout 20m -run "$sel" "$@" "./$package/") </dev/null > "$L/$tag.raw" 2>&1 || r=$?
  echo "$r" > "$L/$tag.rc"
  if ! FAILSET_SUBTESTS=1 python3 "$TOOLS/failset.py" "$L/$tag.raw" "$r" "$package" > "$L/$tag.fails"; then
    tail -35 "$L/$tag.raw"
    return 2
  fi
}
plain() {
  local tag=$1 package=$2 sel=$3
  one "$T" "$tag" "$L/tmp" 1250 "$package" "$sel"
  if [ -s "$L/$tag.fails" ]; then cat "$L/$tag.fails"; tail -30 "$L/$tag.raw"; return 1; fi
  echo "LEG $tag OK $(cat "$L/$tag.load")"
}
focused_compare() {
  local tag=$1 package=$2 sel=$3
  one "$T" "$tag" "$L/tmp" 1250 "$package" "$sel"
  local extra=
  if [ -s "$L/$tag.fails" ]; then
    one "$S/rt-base" "base-$tag" "$L/tmp" 1250 "$package" "$sel"
    extra=$(comm -13 "$L/base-$tag.fails" "$L/$tag.fails")
  fi
  if [ -n "$extra" ]; then echo "NEW FOCUSED FAIL SET $extra"; tail -30 "$L/$tag.raw"; return 1; fi
  echo "LEG $tag OK by fail set $(cat "$L/$tag.load")"
}
race() {
  local i=1 max=${RACE_READINGS:-3} package=$1 limit=$2 root=$3
  [ "$max" -ge 1 ] && [ "$max" -le 3 ]
  while [ "$i" -le "$max" ]; do
    for side in base stage; do
      local tree=$T tag="race-${package##*/}-$i-$side"
      [ "$side" = stage ] || tree="$S/rt-base"
      if [ "$package" = cmd/ailang-worldd ]; then
        one "$tree" "$tag" "$L/tmp" 1250 "$package" "$root" -race -skip "$CMD_SKIP"
      else
        one "$tree" "$tag" "$L/tmp" 1250 "$package" "$root" -race
      fi
      test ! -s "$L/$tag.fails" || { cat "$L/$tag.fails"; return 1; }
      echo "RACE_LOAD $package $i $side $(cat "$L/$tag.load")"
      awk '/--- PASS: TestOperatorFinishRouteWorker|--- PASS: TestEpisodeFinishTerminalApprovalReuse/ {print "RACE_TEST", $3, $4}' "$L/$tag.raw"
      awk '/^--- PASS:/ {sub(/s\)/,"",$4); sub(/\(/,"",$4); found++; sum+=$4}
        END {if (!found) exit 1; print sum}' "$L/$tag.raw" > "$L/$tag.seconds"
    done
    awk -v p="$package" -v i="$i" 'NR==1{base=$1}NR==2{print $1-base; printf "RACE_DELTA %s reading=%d base=%.2f stage=%.2f\n", p,i,base,$1 > "/dev/stderr"}'       "$L/race-${package##*/}-$i-base.seconds" "$L/race-${package##*/}-$i-stage.seconds" > "$L/delta-${package##*/}-$i"
    i=$((i+1))
  done
  awk -v p="$package" -v limit="$limit" 'NR==1 || $1<min{min=$1} END{printf "RACE_MIN %s %.2fs budget=%ds\n",p,min,limit;exit !(min<=limit)}' "$L"/delta-"${package##*/}"-*
}
case "$mode" in
  fast)
    plain cmd-fast cmd/ailang-worldd "$CMD_FAST"
    plain daemon-episode host/daemon "$DAEMON_RECORD"
    plain daemon-fast host/daemon "$DAEMON_SAFE"
    plain store-fast host/store "$STORE_FAST"
    ;;
  outside)
    while read -r label package names; do
      [ "$label" = SELECT ] || continue
      # Chrome stays in its paired leg, and named real-binary known reds
      # are baseline-compared if present in this explicit inventory.
      sel=$(printf '%s\n' "$names" | tr '|' '\n' | awk '!/Chrome/' | paste -sd'|' -)
      [ -n "$sel" ] || continue
      focused_compare "focused-${package##*/}" "$package" "^($sel)\$"
    done < "$L/inventory"
    plain daemon-episode host/daemon "$DAEMON_RECORD"
    plain store-laws host/store "$LAWS"
    ;;
  outside-1777)
    mkdir -m 1777 "$L/sticky"
    mkdir -m 0700 "$L/sticky/inside"
    one "$T" sticky "$L/sticky/inside" 1250 cmd/ailang-worldd '^(TestOperatorFinishRouteWorker|TestOperatorFinishReadyRoute|TestRunnerPathRefusalClasses)$'
    test ! -s "$L/sticky.fails"
    ;;
  outside-race)
    race cmd/ailang-worldd 15 '^TestOperatorFinishRouteWorker$'
    race host/daemon 12 '^TestEpisodeFinishTerminalApprovalReuse$'
    if [ "$M" = M2 ]; then
      one "$T" race-store "$L/tmp" 1250 host/store '^TestOperatorFinishCleanupCAS$' -race
      test ! -s "$L/race-store.fails"
      cat "$L/race-store.load"
      grep '^--- PASS: TestOperatorFinishCleanupCAS ' "$L/race-store.raw"
    fi
    ;;
  *) exit 2;;
esac
echo "ACCEPT_OK $M $mode"
````

````bash gates.sh
#!/bin/bash
# TREE M1|M2 [local|outside]. Static and guard blast radius on every stage.
set -euo pipefail
TOOLS=$(cd "$(dirname "$0")" && pwd -P)
. "$TOOLS/env.sh"
. "$TOOLS/selectors.sh"
T=$(cd "$1" && pwd -P)
M=$2 mode=${3:-local}
L=$(mktemp -d "${REHEARSAL_ROOT:-$S}/gates.$M.XXXXXX")
mkdir "$L/tmp"
echo "GATE_LOGS $L"
python3 "$TOOLS/failset.py" --control
run() {
  local tag=$1 bound=$2
  shift 2
  isolate_go "$L"
  (cd "$T" && TMPDIR="$L/tmp" python3 "$TOOLS/bounded.py" "$bound" "$@") > "$L/$tag.raw" 2>&1 ||
    { tail -60 "$L/$tag.raw"; return 1; }
  echo "LEG $tag OK"
}
SNAP_BASE="$S/rt-base" SNAP_PARENT="$L/snap" /bin/bash "$TOOLS/snapshot.sh" "$T" "$M"
{ awk '{print $2}' "$L/snap/$M/STATUS"; cat "$L/snap/$M/DELETED"; } | sort > "$L/observed"
diff -u "$TOOLS/changed-$M" "$L/observed"
python3 - "$S/rt-base" "$T" "$M" <<'PYASSETS'
import hashlib
import sys
from pathlib import Path

base, stage = map(Path, sys.argv[1:3])
def inventory(root):
    paths = (p for folder in ("app", "host", "cmd") for p in (root / folder).rglob("*")
             if p.is_file() and (p.suffix in {".js", ".css", ".html", ".golden"} or ".golden." in p.name))
    return {p.relative_to(root): (hashlib.sha256(raw).hexdigest(), raw.count(b"\n"))
            for p in paths for raw in [p.read_bytes()]}

old, new = inventory(base), inventory(stage)
if not old or old != new:
    sys.exit("unexpected golden or asset inventory change")
print("ASSET_BYTES_IDENTICAL", sys.argv[3], len(old))
PYASSETS
while IFS= read -r f; do
  case "$f" in *.go) test -z "$(cd "$T" && gofmt -l "$f")" || { echo "gofmt: $f"; exit 1; };; esac
done < "$TOOLS/changed-$M"
run build 900 go build ./...
run vet-native 900 go vet ./cmd/ailang-worldd/ ./host/store/ ./host/daemon/
run vet-linux 900 env GOOS=linux go vet ./cmd/ailang-worldd/ ./host/store/ ./host/daemon/
run test-compile 1250 go test -count=1 -timeout 20m -run '^$' ./cmd/ailang-worldd/ ./host/store/ ./host/daemon/
run lawratchet 1250 go test -count=1 -timeout 20m ./host/lawratchet/
run store-laws 1250 go test -count=1 -timeout 20m -run "$LAWS" ./host/store/
index=$(git -C "$WORKTREE" rev-parse --absolute-git-dir)
run semantic-share 900 env GIT_DIR="$index" GIT_WORK_TREE="$T" /bin/bash ./scripts/semantic_share.sh --check
run semantic-arms 900 env GIT_DIR="$index" GIT_WORK_TREE="$T" /bin/bash ./scripts/test_semantic_share.sh
if grep -Eq '^design_docs/sketches/.*\.ail$' "$TOOLS/changed-$M"; then
  run verify-ail 1500 /bin/bash ./scripts/verify_ail.sh
fi
/bin/bash "$TOOLS/callers.sh" "$S/rt-base" "$T" "$M"
case "$mode" in
  local)
    echo "UNINFORMATIVE UNDER SANDBOX: /bin/bash $TOOLS/commit-guards.sh $T $L/outside (whole verifygate and broker, broker subprocess leg)"
    /bin/bash "$TOOLS/accept.sh" "$T" "$M" fast
    ;;
  outside)
    /bin/bash "$TOOLS/commit-guards.sh" "$T" "$L/outside"
    /bin/bash "$TOOLS/accept.sh" "$T" "$M" outside
    ;;
  *) exit 2;;
esac
echo 'GATE_RESULT issue=0'
echo ALL_DONE
````

````bash snapshot.sh
#!/bin/bash
# snapshot.sh TREE M1|M2. Cumulative snapshot of every file added or changed since the base export
# (repo-relative), plus DELETED, STATUS and MANIFEST.sha256. The two plan files and .git are
# excluded; a milestone with no docs/, app/ or cmd/ change is fine. SNAP_BASE overrides the base
# export and SNAP_PARENT overrides $STATE/snap (rehearsal). SNAPSHOT_OK <M> last.
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
T=$(cd "$1" && pwd -P) || exit 2
M=$2
case "$M" in M1|M2) ;; *) exit 2;; esac
BASE=${SNAP_BASE:-"$S/rt-base"}
[ -d "$BASE/cmd" ] || { echo "no base export $BASE"; exit 2; }
D="${SNAP_PARENT:-$STATE/snap}/$M"
[ ! -e "$D" ] && mkdir -p "$D" || { echo "snapshot already exists: $D"; exit 2; }
PLAN1=design_docs/planned/w-world-address-bar-verbs-v4s11d-sprint-plan.md
PLAN2=design_docs/planned/sprint_w-world-address-bar-verbs-v4s11d.json
list() (cd "$1" && find . -path ./.git -prune -o -type f -print | sed 's|^\./||' | grep -vxF -e "$PLAN1" -e "$PLAN2" | LC_ALL=C sort)
list "$BASE" > "$D/.base"
list "$T" > "$D/.tree"
: > "$D/STATUS"
comm -13 "$D/.base" "$D/.tree" | while IFS= read -r f; do echo "A $f" >> "$D/STATUS"; done
# Preserve the exact comparison while avoiding one cmp process per tracked path.
python3 - "$BASE" "$T" "$D" >> "$D/STATUS" <<'PYTHON' || exit 2
from pathlib import Path
from filecmp import cmp
import sys

base, tree, snapshot = map(Path, sys.argv[1:])
old = set((snapshot / ".base").read_text().splitlines())
new = set((snapshot / ".tree").read_text().splitlines())
for name in sorted(old & new):
    if not cmp(base / name, tree / name, shallow=False):
        print("M", name)
PYTHON
comm -23 "$D/.base" "$D/.tree" > "$D/DELETED"
rm -f "$D/.base" "$D/.tree"
LC_ALL=C sort -k2 -o "$D/STATUS" "$D/STATUS"
while read -r st f; do
  mkdir -p "$D/$(dirname "$f")" && cp -p "$T/$f" "$D/$f" || exit 2
done < "$D/STATUS"
: > "$D/MANIFEST.sha256"
if [ -s "$D/STATUS" ]; then
  (cd "$D" && awk '{print $2}' STATUS | xargs shasum -a 256 > MANIFEST.sha256) || exit 2
  (cd "$D" && shasum -a 256 -c MANIFEST.sha256 > /dev/null) || { echo "manifest does not verify"; exit 2; }
fi
echo "SNAPSHOT_FILES $M status=$(grep -c . "$D/STATUS") deleted=$(grep -c . "$D/DELETED") manifest=$(grep -c . "$D/MANIFEST.sha256")"
echo "SNAPSHOT_OK $M"
````

````bash callers.sh
#!/bin/bash
# BASE_TREE STAGE_TREE M1|M2. S11d (iteration 461). Production (non-test Go) caller census, base vs stage, with a firing
# positive control, plus production test-hook lines and the subprocess and context-root site
# inventory. CALLER_CENSUS_OK last.
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
B=$(cd "$1" && pwd -P) || exit 2
H=$(cd "$2" && pwd -P) || exit 2
M=$3
case "$M" in M1|M2) ;; *) exit 2;; esac
all() { (cd "$1" && find cmd host -name '*.go' ! -name '*_test.go' -print0 | xargs -0 grep -E -nH "$2") | grep -vE ':[0-9]+:func |:[0-9]+:[[:space:]]*//' || true; }
n() { all "$1" "$2" | grep -c . || true; }
fail=0
row() {
  local b h expected=$3
  if [ "$M" = M2 ]; then expected=${4:-$3}; fi
  b=$(n "$B" "$2"); h=$(n "$H" "$2")
  echo "CALLERS $1 base=$b stage=$h want=$3/$expected"
  [ "$b" = "$3" ] && [ "$h" = "$expected" ] || { all "$H" "$2"; echo "UNEXPECTED $1"; fail=1; }
}
# Positive control: one injected caller line must move the count by one.
ctl=$(mktemp -d "$S/rt-census.XXXXXX") || exit 2
mkdir -p "$ctl/cmd" "$ctl/host"
printf 'package x\n\nfunc f() {\n\t_ = db.PutVerbRequest(ctx, row, now)\n\tpost(FinishRequest{Phase: "record-observed"})\n}\n' > "$ctl/host/control.go"
[ "$(n "$ctl" '\.PutVerbRequest\(')" = 1 ] && [ "$(n "$ctl" 'Phase: "record-observed"')" = 1 ] && echo "CALLER_CENSUS_CONTROL put=1 record-observed=1" || { echo "INSTRUMENT FAILURE: census control"; rm -rf "$ctl"; exit 2; }
rm -rf "$ctl"
row request '\.RequestOperatorAction\(' 1
row judge '\.JudgeOperatorAction\(' 1
row store-confirm 'db\.ConfirmOperatorAction\(|\.ConfirmOperatorAction\(ctx' 1
row claim '\.ClaimOperatorAction\(' 2
row private-entry 'runEpisodeFinishWithPrep\(' 1
row local-commit '(\.git|in\.git)\.commit\(' 1
row attended-commit 'worktree\.CommitWithCommitter\(' 1
row worktree-push 'worktree\.Push\(' 1
row worktree-push-isolated 'worktree\.PushIsolated\(' 1
row dispatch-push 'seam\.Push\(' 1
row dispatch-label 'seam\.CreateLabel\(' 2
row dispatch-view-pr 'seam\.ViewPR\(' 2
row dispatch-create-pr 'seam\.CreatePR\(' 2
row create-label-all '\.CreateLabel\(' 2
row view-pr-all '\.ViewPR\(' 2
row create-pr-all '\.CreatePR\(' 2
row finish-record 'Phase: "record"' 1
row finish-detach 'finishDetach\(' 2 3
row finish-revoke 'revoke\(\)' 2
row finish-revoke-seam 'finishRevoke\(' 1 2
row finish-handler '\.handleEpisodeFinish\b' 1
row record-observed 'Phase: "record-observed"' 1
row record-runner '\.recordFinish\(' 1
row record-select '\.NextOperatorFinishRecord\(' 1
row record-dispatch-read '\.ReadOperatorFinishDispatch\(' 2
row record-receipt-write '\.AdvanceOperatorFinishRecord\(' 1
row record-atomic-write '\.CommitFinishRecord\(' 1
row v3-put '\.PutVerbRequest\(' 2
row v3-consume '\.ConsumeVerbRequest\b' 1
row card-live-read '\.OperatorCardLive\(' 1
row card-live-guard 'operatorCardLive\(' 3
row card-link '\.LinkOperatorFinishCard\(' 1
row card-read '\.OperatorFinishCard\(' 7
row card-select '\.NextOperatorFinishCard\(' 1
row finish-select '\.NextOperatorFinish\(' 1
row label-probe-site '"label", "list"' 2
row auth-prepare '\.prepare\(ctx\)' 2
row reusable-approval 'finishReusableApproval\(' 1
row poll-verb 'pollVerbRequest\(' 2
row recheck-verb 'authority\.RecheckVerb\(' 2
row decision-read-back 'readBackFinishDecision\(' 2
row live-runner 'liveRunner\(' 9 12
row push-reservation '\.ReserveOperatorFinishPush\(' 1
row read-back-turn 'readBackFinishCard\(' 1
row pre-dispatch-fence 'finishPreDispatchFence\(' 3
row cancel-unstarted '\.CancelUnstartedOperatorAction\(' 1
row verb-request-read '\.VerbRequest\(ctx' 6
row card-expiry '\.ExpireOperatorFinishCard\(' 1
row expiry-turn 'expireFinishCard\(' 1
row confirm-href-writer '\.ConfirmHref = ' 1
row confirm-href-template '\.Status\.ConfirmHref' 1
row consume-finish '\.consumeFinish\(' 1
row finish-turn 'finishTurn\(' 1
row push-turn '\.pushFinish\(' 1
row push-select '\.NextOperatorFinishPush\(' 1
row push-begin '\.BeginOperatorFinishPush\(' 1
row push-observe 'observeFinishPush\(' 2
row step-observe '\.ObserveOperatorStep\(' 4
row remote-boundary 'remoteBoundary\(' 3
row remote-ref-parse 'finishRemoteRef\(' 2
row runner-remote-turn '\.finishRemote\(' 1
row remote-select '\.NextOperatorFinishRemote\(' 1
row remote-advance '\.AdvanceOperatorFinishRemote\(' 1
row exact-ref-read 'readFinishRemoteRef\(' 2
row verified-card 'verifiedFinishCard\(' 3
row episode-revoke-loop 'revokeEpisodeCredentials\(' 1
row shared-revoke-loop 'revokeSessionIDs\(' 0 2
row authority-revoke 'authority\.Revoke\(' 3
row cleanup-readback 'readOperatorFinishRecord\(' 0 3
row cleanup-runner '\.cleanupFinish\(' 0 1
row cleanup-select '\.NextOperatorFinishCleanup\(' 0 1
row cleanup-freeze '\.ReserveOperatorFinishCleanup\(' 0 1
row cleanup-advance '\.AdvanceOperatorFinishCleanup\(' 0 1
row cleanup-terminal '\.CompleteOperatorFinishCleanup\(' 0 1
row cleanup-sessions '\.ListEpisodeSessions\(' 0 1
row cleanup-head 'finishCleanupHead\(' 0 2
row cleanup-state-site "UPDATE operator_actions SET state='succeeded',owner=NULL" 0 1

prod() (cd "$1" && find cmd host \( -name '*.go' ! -name '*_test.go' -o -name '*.js' -o -name '*.html' -o -name '*.css' \) ! -path '*/testdata/*' -print0 | xargs -0 shasum -a 256 | LC_ALL=C sort -k2)
prod_n=$(diff <(prod "$B") <(prod "$H") | grep -c '^>' || true)
pc=$(mktemp -d "$S/rt-census.XXXXXX") && mkdir -p "$pc/a/host" "$pc/b/host" "$pc/a/cmd" "$pc/b/cmd" && printf 'package x\n' > "$pc/a/host/x.go" && printf 'package y\n' > "$pc/b/host/x.go" || exit 2
pc_n=$(diff <(prod "$pc/a") <(prod "$pc/b") | grep -c '^>' || true); rm -rf "$pc"
[ "$pc_n" = 1 ] || { echo "INSTRUMENT FAILURE: production-file control"; exit 2; }
# The cumulative production Go and asset inventory is stage-specific.
want_prod=$(grep -v '_test\.go$' "$TOOLS/changed-$M" | grep -E '^(cmd|host)/.*\.(go|js|html|css)$' | paste -sd' ' -)
want_n=$(printf '%s\n' "$want_prod" | awk '{ print NF }')
got_prod=$(diff <(prod "$B") <(prod "$H") | sed -n 's/^> [0-9a-f]*  //p' | LC_ALL=C sort | paste -sd' ' -)
echo "CALLERS production-files-changed stage=$prod_n want=$want_n control=$pc_n"
[ "$prod_n" = "$want_n" ] && [ "$got_prod" = "$want_prod" ] || { echo "UNEXPECTED production files: $got_prod"; fail=1; }
hooks=$(diff -ruN -x '*_test.go' "$B/cmd" "$H/cmd"; diff -ruN -x '*_test.go' "$B/host" "$H/host")
# A call that passes a closure (err = runnerWrite(..., func(db ...) is not a hook field.
hook_re='^\+(var [A-Za-z_]+ *=.*func|[[:blank:]]+[A-Za-z_]+[[:blank:]]+func\()'
hook_n=$(printf '%s\n' "$hooks" | grep -E "$hook_re" | grep -cvE '^\+[[:blank:]]+defer func\(' || true)
ctl_n=$(printf '+var testSeam = func() {}\n' | grep -E "$hook_re" | grep -cvE '^\+[[:blank:]]+defer func\(' || true)
echo "CALLERS production-test-hooks added=$hook_n want=0 control=$ctl_n"
[ "$hook_n" = 0 ] && [ "$ctl_n" = 1 ] || fail=1
sites() (cd "$1" && find cmd host -name '*.go' ! -name '*_test.go' -print0 | xargs -0 grep -EH "$2" | LC_ALL=C sort)
direct='(exec\.Command(Context)?|context\.(Background|TODO|WithoutCancel))\('
if diff -u <(sites "$B" "$direct") <(sites "$H" "$direct"); then
  echo "SUBPROCESS_AND_CONTEXT_ROOTS_IDENTICAL $(sites "$H" "$direct" | grep -c .)"
else
  fail=1
fi
isolated='\.(RunIsolated|RunOutput)\('
base_iso=$(sites "$B" "$isolated" | grep -c .)
stage_iso=$(sites "$H" "$isolated" | grep -c .)
printf 'ISOLATED_RUN_SITES base=%s stage=%s\n' "$base_iso" "$stage_iso"
[ "$base_iso" -eq "$stage_iso" ] || fail=1
definitions=$(rg -c '^func \(p \*productionFinishDispatch\) ViewPR\(' "$H/cmd/ailang-worldd/episode_finish_dispatch.go")
[ "$definitions" = 1 ] || fail=1
echo "VIEW_PR_DEFINITIONS $definitions"
[ "$fail" -eq 0 ] || { echo CALLER_CENSUS_FAILED; exit 1; }
echo CALLER_CENSUS_OK
````

````bash outside.sh
#!/bin/bash
# TREE M1|M2 [focused|whole|chrome]. Run only outside the planner sandbox.
set -uo pipefail
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
. "$TOOLS/selectors.sh"
T=$(cd "$1" && pwd -P) || exit 2
M=$2 mode=${3:-focused}
case "$M" in M1|M2) ;; *) exit 2;; esac
case "$mode" in focused|whole|chrome) ;; *) exit 2;; esac
L=$(mktemp -d "$S/outside.$M.$mode.XXXXXX") || exit 2
mkdir "$L/tmp" || exit 2
echo "OUTSIDE_LOGS $L"
python3 "$TOOLS/failset.py" --control || exit 2
named_skipped() {
  python3 "$TOOLS/mutate.py" --control || return 2
  python3 - "$TOOLS/mutants.json" <<'PYNAMES'
import json
import sys
for row in json.load(open(sys.argv[1])):
    test = row["test"] + ("/" + row["subtest"] if row.get("subtest") else "")
    print(row["id"], "SKIPPED", test)
PYNAMES
}
if [ "${PLAN_REHEARSE:-0}" = 1 ]; then
  echo "UNINFORMATIVE UNDER SANDBOX: /bin/bash $TOOLS/outside.sh $T $M $mode"
  named_skipped || exit 2
  echo ALL_DONE
  exit 0
fi
issue=0
leg() {
  local tag=$1 r=0
  shift
  "$@" > "$L/$tag.log" 2>&1 || r=$?
  if [ "$r" = 0 ]; then
    echo "LEG $tag OK $(tail -1 "$L/$tag.log")"
  else
    echo "LEG $tag rc=$r ($L/$tag.log)"
    tail -30 "$L/$tag.log"
    issue=1
  fi
}
measure() {
  local tree=$1 tmp=$2 tag=$3 package=$4 bound=$5 r=0
  shift 5
  isolate_go "$L" || return 2
  uptime > "$L/$tag.load"
  (cd "$tree" && TMPDIR="$tmp" python3 "$TOOLS/bounded.py" "$bound" go test -count=1 "$@" "./$package/") </dev/null > "$L/$tag.raw" 2>&1 || r=$?
  python3 "$TOOLS/failset.py" "$L/$tag.raw" "$r" "$package" > "$L/$tag.fails" 2> "$L/$tag.parser" || {
    cat "$L/$tag.parser"
    echo "LEG $tag INSTRUMENT FAILURE ($L/$tag.raw)"
    return 2
  }
  cat "$L/$tag.parser"
  printf 'LEG %s rc=%s failures=%s load=%s\n' "$tag" "$r" "$(wc -l < "$L/$tag.fails")" "$(cat "$L/$tag.load")"
}
compare() {
  local tag=$1 base=$2 raw="$L/$1.raw"
  if [ ! -f "$base" ] || [ ! -f "$L/$tag.fails" ]; then echo "missing fail set $tag"; issue=1; return; fi
  local new
  new=$(comm -13 <(sort -u "$base") "$L/$tag.fails")
  if [ -n "$new" ]; then echo "LEG $tag NEW FAIL SET $new"; issue=1; else echo "LEG $tag FAIL SET OK against $base"; fi
  if [[ "$tag" == *-race ]]; then
    awk '/^(ok|FAIL)[[:space:]]+github.com/{s=$NF+0} END{print "WHOLE_RACE_SECONDS",s; exit !(s>0 && s<=900)}' "$raw" || issue=1
  fi
}
case "$mode" in
  focused)
    for arm in outside outside-1777 outside-race; do
      leg "accept-$arm" /bin/bash "$TOOLS/accept.sh" "$T" "$M" "$arm"
      grep -Fxq "ACCEPT_OK $M $arm" "$L/accept-$arm.log" || issue=1
    done
    grep -hE '^(RACE_|TestOperatorFinishCleanupCAS)' "$L"/accept-*.log
    MUTANT_SANDBOX=0 leg named /bin/bash "$TOOLS/named-mutants.sh" "$T" "$L/named" "$M"
    sed '$d' "$L/named.log"
    grep -Fxq 'UNEXPECTED 0' "$L/named.log" && [ "$(tail -1 "$L/named.log")" = ALL_DONE ] || issue=1
    leg guards /bin/bash "$TOOLS/commit-guards.sh" "$T" "$L/guards"
    ;;
  whole)
    if ! grep -Fxq "ALL_DONE for $FAILSET_BASE_COMMIT" "$STATE/baseline.done"; then
      echo "PENDING — controller to measure: /bin/bash $TOOLS/outside.sh $T $M whole"
      echo ALL_DONE
      exit 75
    fi
    for spec in 'cmd-plain cmd/ailang-worldd' 'daemon-plain host/daemon' 'daemon-race host/daemon' 'store-plain host/store' 'store-race host/store'; do
      read -r tag package <<< "$spec"
      timeout=45m budget=2900
      if [ "$package" = host/store ]; then timeout=20m budget=1500; fi
      if [[ "$tag" == *-race ]]; then set -- -race; else set --; fi
      measure "$T" "$L/tmp" "$tag" "$package" "$budget" -timeout "$timeout" "$@" || issue=1
      compare "$tag" "$BASE_FAILSETS/$tag.fails"
    done
    if [ "${OUTSIDE_CMD_RACE:-0}" = 1 ]; then
      measure "$S/rt-base" "$L/tmp" base-cmd-race cmd/ailang-worldd 2900 -race -skip "$CMD_SKIP" -timeout 45m || issue=1
      measure "$T" "$L/tmp" cmd-race cmd/ailang-worldd 2900 -race -skip "$CMD_SKIP" -timeout 45m || issue=1
      compare cmd-race "$L/base-cmd-race.fails"
    else
      echo "PENDING — controller to measure: OUTSIDE_CMD_RACE=1 /bin/bash $TOOLS/outside.sh $T $M whole"
    fi
    leg guards /bin/bash "$TOOLS/commit-guards.sh" "$T" "$L/guards"
    ;;
  chrome)
    export WORLD_CHROME="${OUTSIDE_CHROME_BIN:-/Applications/Google Chrome.app/Contents/MacOS/Google Chrome}"
    export WORLD_REQUIRE_PASSKEY_BROWSER=1
    python3 "$TOOLS/stem-inventory.py" "$T" "$TOOLS/changed-$M" > "$L/inventory" || exit 2
    mkdir -m 1777 "$L/sticky" && mkdir -m 0700 "$L/sticky/inside" || exit 2
    while read -r label package names; do
      [ "$label" = SELECT ] || continue
      chrome=$(printf '%s\n' "$names" | tr '|' '\n' | awk '/Chrome/' | paste -sd'|' -)
      [ -n "$chrome" ] || continue
      i=1 bp=0 sp=0
      while [ "$i" -le 3 ]; do
        for side in base stage; do
          tree=$T; [ "$side" = stage ] || tree="$S/rt-base"
          tag="chrome-${package##*/}-$side-$i"
          measure "$tree" "$L/sticky/inside" "$tag" "$package" 1250 -timeout 20m -v -run "^($chrome)\$" || { issue=1; continue; }
          if [ ! -s "$L/$tag.fails" ] && ! grep -q '^--- SKIP:' "$L/$tag.raw" && grep -q '^--- PASS:' "$L/$tag.raw"; then
            if [ "$side" = base ]; then bp=$((bp+1)); else sp=$((sp+1)); fi
          fi
          grep -E '^--- (PASS|FAIL|SKIP):' "$L/$tag.raw" || true
        done
        i=$((i+1))
      done
      echo "CHROME_PAIRED $package base=$bp/3 stage=$sp/3"
      [ "$sp" -ge 1 ] && [ "$sp" -ge "$((bp-1))" ] || issue=1
    done < "$L/inventory"
    unset WORLD_CHROME WORLD_REQUIRE_PASSKEY_BROWSER
    leg guards /bin/bash "$TOOLS/commit-guards.sh" "$T" "$L/guards"
    ;;
esac
if [ "$mode" != focused ]; then named_skipped || issue=1; fi
echo "GATE_RESULT issue=$issue"
echo ALL_DONE
exit "$issue"
````

````bash commit-guards.sh
#!/bin/bash
# TREE LOGDIR. Whole verifygate, broker, lawratchet and mandatory named guards.
set -euo pipefail
TOOLS=$(cd "$(dirname "$0")" && pwd -P)
. "$TOOLS/env.sh"
. "$TOOLS/selectors.sh"
T=$(cd "$1" && pwd -P)
L=$2
mkdir -p "$L/tmp"
python3 "$TOOLS/failset.py" --control
if [ "${PLAN_REHEARSE:-0}" = 1 ]; then
  echo "UNINFORMATIVE UNDER SANDBOX: /bin/bash $TOOLS/commit-guards.sh $T $L"
  echo ALL_DONE
  exit 0
fi
run() {
  local tag=$1 bound=$2 r=0
  shift 2
  isolate_go "$L"
  uptime > "$L/$tag.load"
  (cd "$T" && TMPDIR="$L/tmp" python3 "$TOOLS/bounded.py" "$bound" "$@") > "$L/$tag.raw" 2>&1 || r=$?
  echo "$r" > "$L/$tag.rc"
}
for tag in verifygate-plain broker-plain; do
  test -f "$BASE_FAILSETS/$tag.fails"
  grep -q FAILSET_CONTROL "$BASE_FAILSETS/$tag.parser"
  ! grep -Eq 'INSTRUMENT FAILURE|UNINFORMATIVE' "$BASE_FAILSETS/$tag.parser"
done
run guard-packages 1500 go test -count=1 -timeout 20m ./host/verifygate/ ./host/broker/
python3 "$TOOLS/failset.py" "$L/guard-packages.raw" "$(cat "$L/guard-packages.rc")" host/verifygate host/broker > "$L/stage.fails"
cat "$BASE_FAILSETS/verifygate-plain.fails" "$BASE_FAILSETS/broker-plain.fails" | sort -u > "$L/base.fails"
comm -13 "$L/base.fails" "$L/stage.fails" > "$L/new.fails"
if [ -s "$L/new.fails" ]; then cat "$L/new.fails"; exit 1; fi
run broker-named 1250 go test -count=1 -timeout 20m -run "$BROKER_SUBPROCESS" ./host/broker/
run lawratchet 1250 go test -count=1 -timeout 20m ./host/lawratchet/
stage_tree=$T
T="$S/rt-base"
run lawratchet-base 1250 go test -count=1 -timeout 20m ./host/lawratchet/
T=$stage_tree
for tag in lawratchet lawratchet-base; do
  python3 "$TOOLS/failset.py" "$L/$tag.raw" "$(cat "$L/$tag.rc")" host/lawratchet > "$L/$tag.fails"
done
comm -13 "$L/lawratchet-base.fails" "$L/lawratchet.fails" > "$L/lawratchet-new.fails"
test ! -s "$L/lawratchet-new.fails"
run drift-laws 1250 go test -count=1 -timeout 20m -run "$LAWS" ./host/store/
for tag in broker-named lawratchet drift-laws; do
  if [ "$(cat "$L/$tag.rc")" != 0 ]; then tail -40 "$L/$tag.raw"; exit 1; fi
done
# The semantic arms put a temporary directory in the checkout. Use a
# private copy and the real index read-only for that gate.
TREE=$T
T="$L/semantic-tree"
mkdir "$T"
(cd "$TREE" && tar --exclude .git -cf - .) | (cd "$T" && tar -xf -)
index=$(git -C "$WORKTREE" rev-parse --absolute-git-dir)
run semantic-share 900 env GIT_DIR="$index" GIT_WORK_TREE="$T" /bin/bash ./scripts/semantic_share.sh --check
run semantic-arms 900 env GIT_DIR="$index" GIT_WORK_TREE="$T" /bin/bash ./scripts/test_semantic_share.sh
if ! cmp -s "$S/rt-base/design_docs/sketches/operatoraction.ail" "$T/design_docs/sketches/operatoraction.ail"; then
  run verify-ail 1500 /bin/bash ./scripts/verify_ail.sh
  if [ "$(cat "$L/verify-ail.rc")" != 0 ]; then tail -40 "$L/verify-ail.raw"; exit 1; fi
fi
for tag in semantic-share semantic-arms; do
  if [ "$(cat "$L/$tag.rc")" != 0 ]; then tail -40 "$L/$tag.raw"; exit 1; fi
done
echo COMMIT_GUARDS_OK
echo ALL_DONE
````

````bash named-mutants.sh
#!/bin/bash
# TREE LOGDIR M1|M2 [IDFILE]. Runs every named mutant of milestone <= M on a private copy of TREE.
# One "<id> KILLED|SURVIVED|EQUIVALENT-PROVEN|SKIPPED|INSTRUMENT-FAILURE|... <test>" line per id,
# each also appended to LOGDIR/ledger, then UNEXPECTED <n>, MUTANT_TREE_RESTORED and ALL_DONE last.
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
T=$(cd "$1" && pwd -P) || exit 2
LOG=$2 M=$3 IDS=${4:-"$TOOLS/named-mutant-ids.txt"}
case "$M" in
  M1) export MUTANT_STAGE_SELECTION="M1";;
  M2) export MUTANT_STAGE_SELECTION="M1 M2";;
  *) exit 2;;
esac
export MUTANT_TARGET_MILESTONE="$M"
mkdir -p "$LOG" || exit 2
[ ! -e "$LOG/ledger" ] || { echo "INSTRUMENT FAILURE: choose a fresh log directory"; exit 2; }
W=$(mktemp -d "$LOG/tree.XXXXXX") || exit 2
(cd "$T" && tar --exclude .git -cf - .) | (cd "$W" && tar -xf -) || exit 2
# Use a private 1777 parent for route fixtures that walk ancestor permissions.
mkdir -m 1777 "$LOG/sticky" || exit 2
export MUTANT_TMP_PARENT="$LOG/sticky"
NO_ALL_DONE=1 python3 "$TOOLS/mutate.py" "$W" "$TOOLS/mutants.json" "$IDS" "$LOG"
rc=$?
(cd "$T" && find . -type f ! -path './.git' ! -path './.git/*' | sort | xargs shasum -a 256) > "$LOG/tree.sha" || exit 2
(cd "$W" && find . -type f ! -path './.git' ! -path './.git/*' | sort | xargs shasum -a 256) > "$LOG/copy.sha" || exit 2
cmp -s "$LOG/tree.sha" "$LOG/copy.sha" \
  && echo "MUTANT_TREE_RESTORED" || { echo "INSTRUMENT FAILURE: mutant tree not restored"; rc=2; }
rm -rf "$W"
echo ALL_DONE
exit $rc
````

````bash numstat.sh
#!/bin/bash
# BASE_TREE STAGE_TREE CHANGED_LIST. Base-relative numstat per changed file (git diff --no-index,
# read-only), in `git diff --numstat` order, then NUMSTAT_TOTAL added deleted changed.
set -u
B=$1 T=$2 a=0 d=0
while IFS= read -r f; do
  if [ -f "$B/$f" ]; then old="$B/$f"; else old=/dev/null; fi
  line=$(git diff --no-index --numstat -- "$old" "$T/$f" | awk '{print $1"\t"$2}')
  printf '%s\t%s\n' "$line" "$f"
  a=$((a + $(echo "$line" | cut -f1))); d=$((d + $(echo "$line" | cut -f2)))
done < "$3"
echo "NUMSTAT_TOTAL $a $d $((a + d))"
````

````bash race-safe.sh
#!/bin/bash
# Sandbox-safe race readings. New route tests are measured only outside.
set -euo pipefail
TOOLS=$(cd "$(dirname "$0")" && pwd -P)
. "$TOOLS/env.sh"
L=$(mktemp -d "$S/rt-race-safe.XXXXXX")
mkdir "$L/tmp"
echo "RACE_SAFE_LOG $L"
one() {
  local stage=$1 pkg=$2 test=$3 tag=$4
  isolate_go "$L"
  printf 'RACE_SAFE %s %s %s uptime=[%s]\n' "$stage" "$pkg" "$test" "$(uptime)"
  (cd "$S/$stage" && TMPDIR="$L/tmp" python3 "$TOOLS/bounded.py" 1250 go test -race -v -count=1 -timeout 20m -run "^$test\$" "./$pkg/") > "$L/$tag.log" 2>&1
  grep -F -- "--- PASS: $test " "$L/$tag.log"
  awk -v w="$test" '$1=="---"&&$2=="PASS:"&&$3==w {sub(/\(/,"",$4); sub(/s\)/,"",$4); print $4}' "$L/$tag.log" > "$L/$tag.seconds"
  grep -F -- '--- PASS: TestEpisodeFinishTerminalApprovalReuse/done-without-pr-number ' "$L/$tag.log" || true
}
i=1
while [ "$i" -le 3 ]; do
 for stage in rt-base st-M1 st-M2; do
  one "$stage" host/daemon TestEpisodeFinishTerminalApprovalReuse "$stage-$i"
 done
 for stage in st-M1 st-M2; do
  awk -v stage="$stage" -v i="$i" 'NR==1{b=$1} NR==2{printf "RACE_SAFE_DELTA %s %d %.2fs\n",stage,i,$1-b}'    "$L/rt-base-$i.seconds" "$L/$stage-$i.seconds"
 done
 one st-M2 host/store TestOperatorFinishCleanupCAS "store-$i"
 i=$((i+1))
done
echo ALL_DONE
````

````python bounded.py
import os, signal, subprocess, sys
p = subprocess.Popen(sys.argv[2:], start_new_session=True)
try:
    sys.exit(p.wait(timeout=int(sys.argv[1])))
except subprocess.TimeoutExpired:
    os.killpg(p.pid, signal.SIGKILL)
    p.wait()
    print("BOUND EXCEEDED", file=sys.stderr)
    sys.exit(124)
````

````python failset.py
"""Parse package-qualified Go TEXT fail sets. Reject incomplete evidence."""
from pathlib import Path
import re
import os
import sys

prefix = "github.com/sunholo-data/ailang-world/"
invalid = re.compile(r"panic: test timed out|BOUND EXCEEDED|\[(?:build|setup) failed\]", re.I)
deny = re.compile(r"(?:bind|listen tcp|launch.{0,30}chrome).*(?:operation not permitted|permission denied)|sandbox: deny", re.I)

def parse(text, rc):
    if invalid.search(text):
        raise ValueError("truncated or uncompiled test package")
    if deny.search(text):
        raise PermissionError("sandbox denial")
    pending, fails, results = [], set(), set()
    for line in text.splitlines():
        pattern = r"^\s*--- FAIL: (\S+) \(" if os.getenv("FAILSET_SUBTESTS") == "1" else r"^--- FAIL: ([^/\s]+) \("
        failed = re.match(pattern, line)
        if failed:
            pending.append(failed[1])
        pkg = re.match(r"^(ok|FAIL)\s+" + re.escape(prefix) + r"(\S+)", line)
        if pkg:
            results.add(pkg[2])
            if (pkg[1] == "FAIL") != bool(pending):
                raise ValueError("package summary and test failures disagree: " + pkg[2])
            fails.update((pkg[2], test) for test in pending)
            pending.clear()
    if pending or not results or rc != 0 and not fails or rc == 0 and fails:
        raise ValueError("missing package summary or unattributed text failure")
    return fails, results

def main():
    must = {("host/store", "TestParserPositive")}
    got, _ = parse("--- FAIL: TestParserPositive (0.00s)\nFAIL\t" + prefix + "host/store\t0.001s\n", 1)
    if got != must:
        raise ValueError("firing control did not fire")
    print("FAILSET_CONTROL host/store TestParserPositive", file=sys.stderr)
    if sys.argv[1:] == ["--control"]:
        return
    text, rc, *expected = sys.argv[1:]
    fails, results = parse(Path(text).read_text(errors="replace"), int(rc))
    if not set(expected) <= results:
        raise ValueError("missing whole package or named gate: " + ", ".join(sorted(set(expected)-results)))
    for pkg, name in sorted(fails):
        print(pkg, name)

if __name__ == "__main__":
    try:
        main()
    except PermissionError as error:
        print("UNINFORMATIVE UNDER SANDBOX:", error, file=sys.stderr)
        sys.exit(77)
    except ValueError as error:
        sys.exit("INSTRUMENT FAILURE: " + str(error))
````

````python mutate.py
"""Named-mutant runner: TREE MUTANTS.json IDFILE LOGDIR. One line per id, then ALL_DONE.
Each mutant edits exact old->new text (occurrence-checked) in TREE, proves the edit applied
(the file's sha256 changed), runs the named Go test function under an isolated state dir,
restores the file byte-identically, and classifies: KILLED (required subtest failed and, if
the mutant names one, its own assertion text appears), WRONG-ROW (failed elsewhere: not a
kill), SURVIVED or INSTRUMENT-FAILURE (the edit did not apply, the hash did not change, the
mutant does not compile, or the run timed out). Every line is also written to LOGDIR/ledger.
S10e (rule 5): a mutant marked "pair" (a Chrome leg) runs the unmutated control first, then the
mutant, each with its uptime; it is KILLED only if the control passed in that pair. A failed
control or a WRONG-ROW mutant run retries the pair once (PAIR_TRIES, default 2); a pair whose
control never passed is INSTRUMENT-FAILURE (control-failed), never a verdict."""
import hashlib, json, os, re, shlex, subprocess, sys, tempfile
from pathlib import Path

def classify(text, rc, test, sub, expect=""):
    if re.search(r"\[build failed\]|\[setup failed\]|cannot use|undefined:|declared and not used", text):
        return "INSTRUMENT-FAILURE"  # a mutant that does not compile is not a mutant (iteration-454 rule)
    if re.search(r"panic: test timed out|BOUND EXCEEDED", text):
        return "INSTRUMENT-FAILURE"
    if re.search(r"(?:bind|listen tcp|launch.{0,30}chrome).*(?:operation not permitted|permission denied)", text, re.I):
        return "PENDING-OUTSIDE"
    if rc == 0:
        return "SURVIVED"
    if "--- FAIL: " not in text:
        return "INSTRUMENT-FAILURE"
    want = "--- FAIL: " + test + ("/" + sub if sub else "") + " ("
    if want not in text:
        return "WRONG-ROW"
    if not expect:
        return "KILLED"
    target, active = test + ("/" + sub if sub else ""), ""
    for line in text.splitlines():
        marker = re.match(r"^=== (?:RUN|NAME)\s+(\S+)$", line)
        if marker:
            active = marker[1]
        if (active == target or active.startswith(target + "/")) and expect in line:
            return "KILLED"
    return "WRONG-ROW"

def control():
    k = classify("--- FAIL: TestX/a (0.00s)\nFAIL\n", 1, "TestX", "a")
    s = classify("ok\n", 0, "TestX", "a")
    w = classify("--- FAIL: TestX/b (0.00s)\nFAIL\n", 1, "TestX", "a")
    e = classify("x.go:1: C-02: other\n--- FAIL: TestX (0.00s)\nFAIL\n", 1, "TestX", "", "C-01:")
    c = classify("# compile failed\nFAIL pkg [build failed]\n", 1, "TestX", "a")
    scoped = classify("=== RUN   TestX/a\n    x.go:1: C-01: expected\n--- FAIL: TestX/a (0.00s)\nFAIL\n",
                      1, "TestX", "a", "C-01:")
    if (k, s, w, e, c, scoped) != ("KILLED", "SURVIVED", "WRONG-ROW", "WRONG-ROW", "INSTRUMENT-FAILURE", "KILLED"):
        sys.exit("INSTRUMENT FAILURE: classifier control did not fire")
    print("MUTANT_PARSER_CONTROL KILLED SURVIVED WRONG-ROW WRONG-REASON COMPILE-REFUSED", flush=True)

def load():
    return subprocess.run(["uptime"], capture_output=True, text=True).stdout.strip().split("averages: ")[-1]

def test_cmd(m, compile_only=False):
    selector = "^$" if compile_only else "^" + m["test"] + "$"
    sub = m.get("subtest")
    # Route rows share a real chronological setup and need the enclosing test.
    if sub and not compile_only and m["test"] not in ("TestOperatorFinishRouteWorker", "TestOperatorFinishReadyRoute"):
        selector += "".join("/^" + re.escape(part) + "$" for part in sub.split("/"))
    return ["go", "test", "-count=1", "-timeout", "10m", "-run", selector, "-v", "./" + m["package"] + "/"]

def run(tree, m, state, compile_only=False):
    env = dict(os.environ)
    env["AILANG_STATE_DIR"] = tempfile.mkdtemp(dir=state, prefix="mst.")
    env["AILANG_CACHE_DIR"] = tempfile.mkdtemp(dir=state, prefix="mca.")
    env["TMPDIR"] = tempfile.mkdtemp(dir=os.environ.get("MUTANT_TMP_PARENT", state), prefix="mtmp.")
    env.update(m.get("env", {}))
    cmd = test_cmd(m, compile_only)
    before = load()
    p = subprocess.run([sys.executable, str(Path(__file__).with_name("bounded.py")), "660"] + cmd,
                       cwd=tree, env=env, capture_output=True, text=True)
    return p.stdout + p.stderr, p.returncode, "[%s]->[%s]" % (before, load())

def main():
    tree, spec, idfile, logdir = sys.argv[1:5]
    control()
    tree, logdir = Path(tree), Path(logdir)
    logdir.mkdir(parents=True, exist_ok=True)
    mutants = {m["id"]: m for m in json.loads(Path(spec).read_text())}
    ids = [l.split()[0] for l in Path(idfile).read_text().splitlines() if l.strip() and not l.startswith("#")]
    state = logdir / "iso"
    state.mkdir(exist_ok=True)
    tries = int(os.environ.get("PAIR_TRIES", "2"))
    sandbox = os.environ.get("MUTANT_SANDBOX") == "1"
    selected = set(os.environ["MUTANT_STAGE_SELECTION"].split())
    bad = 0
    checked = {}
    stage = os.environ["MUTANT_TARGET_MILESTONE"]
    for mid in ids:
        m = mutants[mid]
        target = m["test"] + ("/" + m["subtest"] if m.get("subtest") else "")
        if m["milestone"] not in selected or stage > m.get("through", "M2"):
            line = f"{mid} SKIPPED {target}"
            print(line, flush=True)
            with open(logdir / "ledger", "a") as f:
                f.write(line + "\n")
            continue
        # Before a mutation, prove the exact printed row succeeds on the control tree.
        if not (sandbox and m.get("outside")):
            signature = tuple(test_cmd(m))
            if signature not in checked:
                checked[signature] = run(tree, m, state)
            output, rc, _ = checked[signature]
            if rc != 0 or "--- PASS: " + target + " (" not in output:
                (logdir / (mid + ".log")).write_text("unmutated control failed\n" + output)
                line = f"{mid} INSTRUMENT-FAILURE {target}"
                print(line, flush=True)
                with open(logdir / "ledger", "a") as f:
                    f.write(line + "\n")
                bad += 1
                continue
        edits = m.get("edits") or [m]
        if "double" in m:
            edits = [mutants[x] for x in m["double"]]
        verdict, text, pairs = "", "", []
        applied = []
        for attempt in range(tries if m.get("pair") else 1):
            ctext = ""
            if m.get("pair"):
                ctext, crc, cload = run(tree, m, state)
                cpass = crc == 0 and ("--- PASS: " + m["test"] + " (") in ctext
                pairs.append("control=%s load=%s" % ("PASS" if cpass else "FAIL", cload))
                if not cpass:
                    verdict, text = "INSTRUMENT-FAILURE", "control-failed\n" + ctext
                    continue
            saved = {}
            ok, why = True, ""
            for e in edits:
                p = tree / e["path"]
                if p not in saved:
                    saved[p] = p.read_bytes()
                s = p.read_text()
                if s.count(e["old"]) != 1:
                    ok, why = False, "anchor count %d != 1 in %s" % (s.count(e["old"]), e["path"])
                    break
                h0 = hashlib.sha256(p.read_bytes()).hexdigest()
                p.write_text(s.replace(e["old"], e["new"]))
                h1 = hashlib.sha256(p.read_bytes()).hexdigest()
                if h1 == h0:
                    ok, why = False, "edit left %s unchanged" % e["path"]
                    break
                applied.append(f"{e['path']} {h0}->{h1} count=1")
            try:
                if not ok:
                    verdict, text = "INSTRUMENT-FAILURE", why
                else:
                    ctext, crc, cload = run(tree, m, state, compile_only=True)
                    if crc != 0 or "[no tests to run]" not in ctext:
                        verdict, text = "INSTRUMENT-FAILURE", "compile " + cload + "\n" + ctext
                    elif sandbox and m.get("outside"):
                        verdict = "PENDING-OUTSIDE"
                        text = "UNINFORMATIVE UNDER SANDBOX: " + shlex.join(test_cmd(m)) + "\n" + ctext
                    else:
                        text, rc, mload = run(tree, m, state)
                        verdict = classify(text, rc, m["test"], m.get("subtest", ""), m.get("expect", ""))
                        want = m["test"] + ("/" + m["subtest"] if m.get("subtest") else "")
                        if verdict == "SURVIVED" and ("--- PASS: " + want + " (") not in text:
                            verdict = "INSTRUMENT-FAILURE"
                        text = "LOAD paired " + cload + " " + mload + "\n" + text
                        if m.get("pair"):
                            pairs.append("mutant=%s load=%s" % (verdict, mload))
            finally:
                for p, b in saved.items():
                    p.write_bytes(b)
            if not ok or verdict in ("KILLED", "SURVIVED", "INSTRUMENT-FAILURE", "PENDING-OUTSIDE"):
                break
        (logdir / (mid + ".log")).write_text("\n".join(applied) + "\n" +
            ("PAIRS " + "; ".join(pairs) + "\n" if pairs else "") + text)
        kind = m.get("kind", "kill")
        good = verdict in (("SURVIVED",) if kind == "live" else ("KILLED",))
        if kind == "equivalent-single":
            good = verdict == "SURVIVED"
        if kind == "sibling":
            good = verdict != "INSTRUMENT-FAILURE"
        label = verdict
        if sandbox and verdict == "PENDING-OUTSIDE" and m.get("outside"):
            good = True
        if verdict == "WRONG-ROW":
            label = "INSTRUMENT-FAILURE"
        if ("double" in m or "proves" in m) and verdict == "KILLED":
            label = "EQUIVALENT-PROVEN"
        bad += 0 if good else 1
        target = m["test"] + ("/" + m["subtest"] if m.get("subtest") else "")
        line = "%s %s %s" % (mid, label, target)
        if m.get("kind") == "live":
            line += " (must-live)"
        if label == "PENDING-OUTSIDE":
            line += " " + shlex.join(test_cmd(m))
        print(line, flush=True)
        with open(logdir / "ledger", "a") as f:
            f.write(line + "\n")
    print("UNEXPECTED %d" % bad, flush=True)
    if not os.environ.get("NO_ALL_DONE"):
        print("ALL_DONE", flush=True)
    sys.exit(1 if bad else 0)

if __name__ == "__main__":
    if sys.argv[1:] == ["--control"]:
        control()
    else:
        main()
````

````python mkpatch.py
"""mkpatch.py OLD_TREE NEW_TREE CHANGED_LIST OUT.patch: unified diffs (a/ b/ labels, -N for new
files) over the listed repo-relative files, and a numstat on stdout (added deleted path)."""
import subprocess, sys
from pathlib import Path
old, new, lst, out = Path(sys.argv[1]), Path(sys.argv[2]), Path(sys.argv[3]), Path(sys.argv[4])
parts, total = [], [0, 0]
for f in [l for l in lst.read_text().splitlines() if l]:
    a, b = old / f, new / f
    if a.exists() and b.exists() and a.read_bytes() == b.read_bytes():
        continue
    r = subprocess.run(["diff", "-u", "-N", "--label", "a/" + f, "--label", "b/" + f,
                        str(a) if a.exists() else "/dev/null", str(b)], capture_output=True, text=True)
    if r.returncode not in (0, 1):
        sys.exit("diff failed: " + f)
    if not r.stdout:
        continue
    add = sum(1 for l in r.stdout.splitlines() if l.startswith("+") and not l.startswith("+++ "))
    dele = sum(1 for l in r.stdout.splitlines() if l.startswith("-") and not l.startswith("--- "))
    total[0] += add; total[1] += dele
    print("%d\t%d\t%s" % (add, dele, f))
    parts.append(r.stdout)
out.write_text("".join(parts))
print("TOTAL\t%d\t%d\t%d" % (total[0], total[1], total[0] + total[1]))
````

````python stem-inventory.py
"""TREE CHANGED_FILE. List test candidates and exact selectors with a negative control."""
import re
import sys
from pathlib import Path

tree, changed = map(Path, sys.argv[1:3])
by_pkg = {}
for root in ["cmd", "host"]:
    for f in sorted((tree / root).rglob("*_test.go")):
        relative = f.relative_to(tree)
        by_pkg.setdefault(str(relative.parent), {})[relative] = (
            f.read_text(), set(re.findall(r"(?m)^func (Test\w+)\(t \*testing\.T\)", f.read_text())))
paths = [Path(x) for x in changed.read_text().splitlines()]
inventory = {p: set() for p in by_pkg}
for path in paths:
    pkg = str(path.parent)
    if pkg not in by_pkg or path.suffix != ".go":
        continue
    stem = path.stem.removesuffix("_test")
    pascal = "".join(word.title() for word in stem.split("_"))
    family = re.match(r"EpisodeFinish|OperatorFinish", pascal)
    tokens = [pascal] + ([family[0]] if family else [])
    names = {n for p, (_, ts) in by_pkg[pkg].items() for n in ts
             if p.stem == stem + "_test" or any(t in n for t in tokens)
             or family and p.stem.startswith(("operator_finish_", "episode_finish_"))
             or stem.startswith("surface_operator") and p.stem.startswith("surface_operator")}
    inventory[pkg].update(names)
    print("FILE", path, " ".join(sorted(names)) or "(covered by parent fixture or adjacent pin)")
for pkg, files in by_pkg.items():
    for f, (src, tests) in files.items():
        # Quickstart is shared. Pin any reader of embedded client assets, CSP
        # and golden/testdata in touched packages, plus all surfacepage readers.
        quickstart = re.search(r"QUICKSTART\.md", src, re.I)
        asset_reader = re.search(r"(?i)\.golden\b|testdata/|app\.js|card\.js|Content-Security-Policy|finish recorded", src)
        if quickstart or asset_reader and (pkg in {str(p.parent) for p in paths} or pkg == "host/surfacepage"):
            inventory[pkg].update(tests)
for pkg, tests in {
    "cmd/ailang-worldd": ["TestFinishProductionGHArgv", "TestCLICredentialWriterSites", "TestSessionRootBudgets",
                         "TestOperatorProductionDeadlines", "TestRunnerPathRefusalClasses", "TestSessionRevokeByEpisode"],
    "host/store": ["TestOperatorActionLifecycleLaw", "TestOperatorDerivationLaws", "TestStoreSurfaceTakesContext",
                   "TestStoreDeadlineGuardDynamic", "TestProductionGoSurface", "TestProductionContextRoots",
                   "TestNoNewDeadlineFreeStoreReads", "TestOperatorSchema10", "TestOperatorSchema10Constraints",
                   "TestCommitFinishRecord"],
    "host/daemon": ["TestDaemonCredentialWriterSites", "TestDaemonDependencyAllowlist", "TestDaemonCallerInventoryAliasControl"],
}.items():
    inventory[pkg].update(tests)
# Keep every daemon TestEpisodeFinish member independently of the diff.
daemon = by_pkg["host/daemon"]
inventory["host/daemon"].update(n for _, ts in daemon.values() for n in ts if n.startswith("TestEpisodeFinish"))
available = {n for _, ts in daemon.values() for n in ts}
assert "TestEpisodeFinishTerminalApprovalReuse" in available
fake = "TestEpisodeFinishFabricatedS11d"
assert fake not in available
print("NEGATIVE", fake, "MISSING")
for pkg, tests in sorted(inventory.items()):
    if not tests:
        continue
    available = {n for _, ts in by_pkg[pkg].values() for n in ts}
    missing = tests - available
    if missing:
        sys.exit(f"{pkg} names MISSING: {sorted(missing)}")
    print("SELECT", pkg, "|".join(sorted(tests)))
````

````json mutants.json
[
  {
    "id": "o460-handler-observed-repair-flag-false",
    "milestone": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/record-observed/used-only-repair",
    "expect": "used-only repair POST:",
    "kind": "kill",
    "outside": true,
    "carry": true,
    "edits": [
      {
        "path": "host/daemon/episode_finish.go",
        "old": "evidence.Previous, repair = old.Previous, true",
        "new": "evidence.Previous, repair = old.Previous, false"
      }
    ]
  },
  {
    "id": "o460-verify-base-sha-dropped",
    "milestone": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/record-observed/forged-base",
    "expect": "record refusal",
    "kind": "kill",
    "outside": true,
    "carry": true,
    "edits": [
      {
        "path": "host/daemon/episode_finish_record.go",
        "old": "start.Base.SHA != record.Base ||",
        "new": ""
      }
    ]
  },
  {
    "id": "o460-verify-reportsha-dropped",
    "milestone": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/record-observed/forged-report-digest",
    "expect": "record refusal",
    "kind": "kill",
    "outside": true,
    "carry": true,
    "edits": [
      {
        "path": "host/daemon/episode_finish_record.go",
        "old": "record.ReportSHA256 != scope.BodySHA256 ||",
        "new": ""
      }
    ]
  },
  {
    "id": "o460-verify-draft-dropped",
    "milestone": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/record-observed/forged-draft",
    "expect": "record refusal",
    "kind": "kill",
    "outside": true,
    "carry": true,
    "edits": [
      {
        "path": "host/daemon/episode_finish_record.go",
        "old": "pr.Draft != scope.Draft ||",
        "new": ""
      }
    ]
  },
  {
    "id": "o460-verify-receipt-ref-allowed",
    "milestone": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/record-observed/premature-receipt-ref",
    "expect": "record refusal",
    "kind": "kill",
    "outside": true,
    "carry": true,
    "edits": [
      {
        "path": "host/daemon/episode_finish_record.go",
        "old": "receipt.Dispatch != actual || receipt.Ref != \"\"",
        "new": "receipt.Dispatch != actual"
      }
    ]
  },
  {
    "id": "o460-verify-step-version-dropped",
    "milestone": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/record-observed/daemon-record-version",
    "expect": "record refusal",
    "kind": "kill",
    "outside": true,
    "carry": true,
    "edits": [
      {
        "path": "host/daemon/episode_finish_record.go",
        "old": "step.Version != 2 ||",
        "new": ""
      }
    ]
  },
  {
    "id": "o460-verify-step-owner-dropped",
    "milestone": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/record-observed/daemon-record-owner",
    "expect": "record refusal",
    "kind": "kill",
    "outside": true,
    "carry": true,
    "edits": [
      {
        "path": "host/daemon/episode_finish_record.go",
        "old": "step.Owner != row.Owner || step.Phase",
        "new": "step.Phase"
      }
    ]
  },
  {
    "id": "o460-store-dispatch-episode-dropped",
    "milestone": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/record-observed/dispatch-verb-episode",
    "expect": "record refusal",
    "kind": "kill",
    "outside": true,
    "carry": true,
    "edits": [
      {
        "path": "host/store/operator_finish_record.go",
        "old": "v.EpisodeID != row.Episode ||",
        "new": ""
      }
    ]
  },
  {
    "id": "o460-runner-dispatch-eq-dropped",
    "milestone": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/record-observed/runner-dispatch-evidence",
    "expect": "record refusal",
    "kind": "kill",
    "outside": true,
    "carry": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_record.go",
        "old": "if receipt.Dispatch != evidence {",
        "new": "if false {"
      }
    ]
  },
  {
    "id": "o460-runner-version-v2-dropped",
    "milestone": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/record-observed/runner-record-version",
    "expect": "record refusal",
    "kind": "kill",
    "outside": true,
    "carry": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_record.go",
        "old": "step.Owner != row.Owner || step.Version != 2 ||",
        "new": "step.Owner != row.Owner ||"
      }
    ]
  },
  {
    "id": "o460-runner-readback-episode-head-dropped2",
    "milestone": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/record-observed/used-only-runner-readback",
    "expect": "record refusal",
    "kind": "kill",
    "outside": true,
    "carry": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_record.go",
        "old": "if err != nil || current != ref {",
        "new": "if err != nil || (false && current != ref) {"
      }
    ]
  },
  {
    "id": "o460-handler-done-number-dropped",
    "milestone": "M1",
    "package": "host/daemon",
    "test": "TestEpisodeFinishTerminalApprovalReuse",
    "subtest": "done-without-pr-number",
    "expect": "terminal done without a PR number",
    "kind": "kill",
    "outside": false,
    "carry": true,
    "edits": [
      {
        "path": "host/daemon/episode_finish.go",
        "old": "record.PR.URL == \"\" || record.PR.Number <= 0",
        "new": "record.PR.URL == \"\""
      }
    ]
  },
  {
    "id": "j459-ctl-must-live-opmsg",
    "milestone": "M1",
    "package": "host/store",
    "test": "TestCommitFinishRecord",
    "subtest": "repair-foreign-used",
    "expect": "",
    "kind": "live",
    "outside": false,
    "carry": true,
    "edits": [
      {
        "path": "host/store/episode_finish_record.go",
        "old": "const op = \"commit finish record\"",
        "new": "const op = \"commit finish record.\""
      }
    ]
  },
  {
    "id": "o460-ctl-must-live-limit2",
    "milestone": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/record-observed/lost-reply-once",
    "expect": "",
    "kind": "live",
    "outside": true,
    "carry": true,
    "edits": [
      {
        "path": "host/store/operator_finish_record.go",
        "old": "ORDER BY a.created_at,a.id LIMIT 1",
        "new": "ORDER BY a.created_at,a.id LIMIT 2"
      }
    ]
  },
  {
    "id": "m4-terminal-used-lookup-done-only",
    "milestone": "M1",
    "package": "host/daemon",
    "test": "TestEpisodeFinishTerminalApprovalReuse",
    "subtest": "pr-failed",
    "expect": "consumed approval changed a terminal record",
    "kind": "kill",
    "outside": false,
    "carry": true,
    "edits": [
      {
        "path": "host/daemon/episode_finish.go",
        "old": "if found {\n\t\tif !observed {",
        "new": "if found && (observed || record.Outcome == \"done\") {\n\t\tif !observed {"
      }
    ]
  },
  {
    "id": "cleanup-select-v2",
    "milestone": "M2",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/record-observed/cleanup-before-record",
    "expect": "cleanup preceded the observed record:",
    "kind": "kill",
    "outside": true,
    "edits": [
      {
        "path": "host/store/operator_finish_cleanup.go",
        "old": "AND r.kind='record' AND r.phase='observed' AND r.version=3)",
        "new": "AND r.kind='record' AND r.phase='observed')"
      }
    ]
  },
  {
    "id": "cleanup-world-readback-dropped",
    "milestone": "M2",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/cleanup/record-head-unproven",
    "expect": "cleanup refusal changed state:",
    "kind": "kill",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_cleanup.go",
        "old": "if err != nil || ref != receipt.Ref {",
        "new": "if err != nil {"
      }
    ]
  },
  {
    "id": "cleanup-runner-owner-dropped",
    "milestone": "M2",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/cleanup/stale-cleanup-owner",
    "expect": "cleanup refusal changed state:",
    "kind": "kill",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_cleanup.go",
        "old": "if err := liveRunner(ctx, ro, h); err != nil {",
        "new": "if err := liveRunner(ctx, ro, h); false && err != nil {"
      }
    ]
  },
  {
    "id": "cleanup-manifest-worktree-dropped",
    "milestone": "M2",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/cleanup/different-worktree",
    "expect": "cleanup refusal changed state:",
    "kind": "kill",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_cleanup.go",
        "old": "err != nil || g.dir != m.Worktree || j.Pushed.Ref",
        "new": "err != nil || j.Pushed.Ref"
      }
    ]
  },
  {
    "id": "cleanup-pinned-admin-dropped",
    "milestone": "M2",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/cleanup/retry-other-target",
    "expect": "cleanup refusal changed state:",
    "kind": "kill",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_cleanup.go",
        "old": "pinned.Worktree != targets.Worktree || pinned.Admin != targets.Admin ||",
        "new": "pinned.Worktree != targets.Worktree ||"
      }
    ]
  },
  {
    "id": "cleanup-moved-oid-allowed",
    "milestone": "M2",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/cleanup/moved-head",
    "expect": "cleanup refusal changed state:",
    "kind": "kill",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_cleanup.go",
        "old": "err != nil || strings.TrimSpace(oid) != target.SHA",
        "new": "err != nil || (false && strings.TrimSpace(oid) != target.SHA)"
      }
    ]
  },
  {
    "id": "cleanup-other-branch-allowed",
    "milestone": "M2",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/cleanup/different-ref-same-sha",
    "expect": "cleanup refusal changed state:",
    "kind": "kill",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_cleanup.go",
        "old": "if head != target.SHA && head != \"ref: \"+target.Ref {",
        "new": "if false && head != target.SHA && head != \"ref: \"+target.Ref {"
      }
    ]
  },
  {
    "id": "cleanup-detach-readback-dropped",
    "milestone": "M2",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/cleanup/detach-unproven",
    "expect": "cleanup refusal changed state:",
    "kind": "kill",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_cleanup.go",
        "old": "err != nil || !observed {",
        "new": "err != nil || (false && !observed) {"
      }
    ]
  },
  {
    "id": "cleanup-detach-always-replayed",
    "milestone": "M2",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/cleanup/detach-observation-replay",
    "expect": "attested detached HEAD was written twice",
    "kind": "kill",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_cleanup.go",
        "old": "if !detached {\n\t\t\t\t\tif err := finishDetach",
        "new": "if true {\n\t\t\t\t\tif err := finishDetach"
      }
    ]
  },
  {
    "id": "cleanup-revoke-readback-dropped",
    "milestone": "M2",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/cleanup/revoke-unproven",
    "expect": "cleanup refusal changed state:",
    "kind": "kill",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/session.go",
        "old": "st.ResolveSession(ctx, id); err != nil || found {",
        "new": "st.ResolveSession(ctx, id); false && (err != nil || found) {"
      }
    ]
  },
  {
    "id": "cleanup-revoke-foreign-id",
    "milestone": "M2",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/cleanup/revoke-foreign-id",
    "expect": "cleanup refusal changed state:",
    "kind": "kill",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/session.go",
        "old": "if row.EpisodeID != episode {",
        "new": "if false && row.EpisodeID != episode {"
      }
    ]
  },
  {
    "id": "cleanup-revoke-refreshes-ids",
    "milestone": "M2",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/cleanup/revoke-partial-replay",
    "expect": "frozen credential found=false, want true",
    "kind": "kill",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_cleanup.go",
        "old": "\t\t\t} else if err := finishRevoke(ctx, runnerDB(c.Credentials), row.Episode, io.Discard,\n\t\t\t\tfinishRevokeTarget{ids: pinned.Credentials, runner: h}); err != nil {\n\t\t\t\treturn err\n\t\t\t}",
        "new": "\t\t\t} else {\n\t\t\t\trows, err := ro.ListEpisodeSessions(ctx, row.Episode)\n\t\t\t\tif err != nil { return err }\n\t\t\t\tfor _, session := range rows { pinned.Credentials = append(pinned.Credentials, session.CredentialID) }\n\t\t\t\tif err := finishRevoke(ctx, runnerDB(c.Credentials), row.Episode, io.Discard,\n\t\t\t\t\tfinishRevokeTarget{ids: pinned.Credentials, runner: h}); err != nil { return err }\n\t\t\t}"
      }
    ]
  },
  {
    "id": "cleanup-terminal-never-completes",
    "milestone": "M2",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/cleanup/terminal-after-receipts",
    "expect": "fully observed cleanup was not terminal:",
    "kind": "kill",
    "outside": true,
    "edits": [
      {
        "path": "host/store/operator_finish_cleanup.go",
        "old": "AND 2=(SELECT count(*)",
        "new": "AND 3=(SELECT count(*)"
      }
    ]
  },
  {
    "id": "cleanup-terminal-card-href-dropped",
    "milestone": "M2",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/cleanup",
    "expect": "PR status:",
    "kind": "kill",
    "outside": true,
    "edits": [
      {
        "path": "host/daemon/surface_operator_read.go",
        "old": "row.Owner != \"\" || row.State == \"expired\" || row.State == \"succeeded\"",
        "new": "row.Owner != \"\" || row.State == \"expired\""
      }
    ]
  },
  {
    "id": "cleanup-terminal-line-dropped",
    "milestone": "M2",
    "package": "host/store",
    "test": "TestOperatorDerivationLaws",
    "subtest": "",
    "expect": "finishRemoteLine",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_remote.go",
        "old": "if cleaned {",
        "new": "if false && cleaned {"
      }
    ]
  },
  {
    "id": "cleanup-reserve-unobserved-record",
    "milestone": "M2",
    "package": "host/store",
    "test": "TestOperatorFinishCleanupCAS",
    "subtest": "unobserved-record",
    "expect": "cleanup CAS crossed its fence:",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_cleanup.go",
        "old": "AND r.kind='record' AND r.identity=? AND r.phase='observed' AND r.version=3 AND r.receipt=?)",
        "new": "AND r.kind='record' AND r.identity=? AND r.phase='observed' AND r.receipt=?)"
      }
    ]
  },
  {
    "id": "cleanup-dispatch-revoke-early",
    "milestone": "M2",
    "package": "host/store",
    "test": "TestOperatorFinishCleanupCAS",
    "subtest": "revoke-before-detach",
    "expect": "cleanup CAS crossed its fence:",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_cleanup.go",
        "old": "AND (?='detach' OR EXISTS",
        "new": "AND (? IN ('detach','revoke') OR EXISTS"
      }
    ]
  },
  {
    "id": "cleanup-dispatch-wrong-frozen-bytes",
    "milestone": "M2",
    "package": "host/store",
    "test": "TestOperatorFinishCleanupCAS",
    "subtest": "stale-target",
    "expect": "cleanup CAS crossed its fence:",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_cleanup.go",
        "old": "AND t.phase='observed' AND t.version=1 AND t.receipt=?",
        "new": "AND t.phase='observed' AND t.version=1 AND ? IS NOT NULL"
      }
    ]
  },
  {
    "id": "cleanup-dispatch-wrong-record-bytes",
    "milestone": "M2",
    "package": "host/store",
    "test": "TestOperatorFinishCleanupCAS",
    "subtest": "stale-record",
    "expect": "cleanup CAS crossed its fence:",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_cleanup.go",
        "old": "AND r.kind='record' AND r.identity=? AND r.phase='observed' AND r.version=3 AND r.receipt=?)",
        "new": "AND r.kind='record' AND r.identity=? AND r.phase='observed' AND r.version=3 AND ? IS NOT NULL)"
      }
    ]
  },
  {
    "id": "cleanup-terminal-before-both-receipts",
    "milestone": "M2",
    "package": "host/store",
    "test": "TestOperatorFinishCleanupCAS",
    "subtest": "premature-success",
    "expect": "cleanup CAS crossed its fence:",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_cleanup.go",
        "old": "AND 2=(SELECT count(*)",
        "new": "AND 1=(SELECT count(*)"
      }
    ]
  },
  {
    "id": "cleanup-terminal-wrong-record-bytes",
    "milestone": "M2",
    "package": "host/store",
    "test": "TestOperatorFinishCleanupCAS",
    "subtest": "terminal-stale-record",
    "expect": "cleanup CAS crossed its fence:",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_cleanup.go",
        "old": "AND r.phase='observed' AND r.version=3 AND r.receipt=?)\n\t\tAND 2=",
        "new": "AND r.phase='observed' AND r.version=3 AND ? IS NOT NULL)\n\t\tAND 2="
      }
    ]
  },
  {
    "id": "cleanup-ctl-must-live-limit2",
    "milestone": "M2",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/cleanup/terminal-after-receipts",
    "expect": "",
    "kind": "live",
    "outside": true,
    "edits": [
      {
        "path": "host/store/operator_finish_cleanup.go",
        "old": "ORDER BY a.created_at,a.id LIMIT 1",
        "new": "ORDER BY a.created_at,a.id LIMIT 2"
      }
    ]
  }
]
````

````text changed-M1
cmd/ailang-worldd/operator_finish_record_fields_test.go
cmd/ailang-worldd/operator_finish_record_guards_test.go
cmd/ailang-worldd/operator_finish_remote_test.go
host/daemon/episode_finish_round2_test.go
````

````text changed-M2
cmd/ailang-worldd/episode_finish.go
cmd/ailang-worldd/episode_finish_resume.go
cmd/ailang-worldd/operator_finish_cleanup.go
cmd/ailang-worldd/operator_finish_cleanup_test.go
cmd/ailang-worldd/operator_finish_push.go
cmd/ailang-worldd/operator_finish_push_test.go
cmd/ailang-worldd/operator_finish_record.go
cmd/ailang-worldd/operator_finish_record_fields_test.go
cmd/ailang-worldd/operator_finish_record_guards_test.go
cmd/ailang-worldd/operator_finish_record_test.go
cmd/ailang-worldd/operator_finish_remote_test.go
cmd/ailang-worldd/operator_finish_runner.go
cmd/ailang-worldd/session.go
design_docs/sketches/operatoraction.ail
docs/QUICKSTART.md
host/daemon/episode_finish_round2_test.go
host/daemon/surface_operator_read.go
host/store/credentials.go
host/store/operator_finish_cleanup.go
host/store/operator_finish_cleanup_test.go
host/store/operator_finish_remote.go
host/store/operatorderive_drift_test.go
scripts/verify_ail.sh
````


## 7. Executor and snapshot contract

Run the single `bash apply` block from the sprint worktree. The extraction command is `awk '$0=="````bash apply"{f=1;next} f&&$0=="````"{exit} f' "$PLAN" | /bin/bash`. Assign `PLAN=design_docs/planned/w-world-address-bar-verbs-v4s11d-sprint-plan.md` in the Bash shell first. HEAD must match the full base SHA and the product scope must be clean. The two plan files can be untracked. Each incremental patch is applied with `/usr/bin/patch -p1 -E`. Snapshots are cumulative in `$HOME/.ailang/state/world-iter461/snap/<M>/`, with `STATUS`, `DELETED`, and `MANIFEST.sha256`. They exclude the two plan files.

| Snapshot | STATUS | DELETED | MANIFEST.sha256 |
|---|---:|---:|---:|
| M1 | 4 | 0 | 4 |
| M2 | 23 | 0 | 23 |

````text apply-rehearsal
APPLY_OK M1
ACCEPT_OK M1 fast
SNAPSHOT_FILES M1 status=4 deleted=0 manifest=4
SNAPSHOT_OK M1
ROUNDTRIP_DIFF_OK M1 unfiltered
APPLY_OK M2
ACCEPT_OK M2 fast
SNAPSHOT_FILES M2 status=23 deleted=0 manifest=23
SNAPSHOT_OK M2
ROUNDTRIP_DIFF_OK M2 unfiltered
FINAL_APPLY_RC 0
````


````bash commit-M1
set -euo pipefail
S="$HOME/.ailang/state/world-iter461/plan-scratch"
. "$S/env.sh"
L=$(mktemp -d "$S/commit-M1.XXXXXX")
isolate_go "$L"
/bin/bash "$S/accept.sh" "$PWD" M1 outside
/bin/bash "$S/accept.sh" "$PWD" M1 outside-1777
/bin/bash "$S/commit-guards.sh" "$PWD" "$L/guards"
````

````bash commit-M2
set -euo pipefail
S="$HOME/.ailang/state/world-iter461/plan-scratch"
. "$S/env.sh"
L=$(mktemp -d "$S/commit-M2.XXXXXX")
isolate_go "$L"
/bin/bash "$S/accept.sh" "$PWD" M2 outside
/bin/bash "$S/accept.sh" "$PWD" M2 outside-1777
/bin/bash "$S/commit-guards.sh" "$PWD" "$L/guards"
````

````bash apply
(
set -euo pipefail
export GIT_OPTIONAL_LOCKS=0
B=452705eab278898d493e02e70afedd7bb88fb92a
WT=/Users/voightkampff/.ailang-slots/ailang-world/world/exec-1
STATE="$HOME/.ailang/state/world-iter461"
S="$STATE/plan-scratch"
PLAN="$WT/design_docs/planned/w-world-address-bar-verbs-v4s11d-sprint-plan.md"
MODE=${PLAN_APPLY_MODE:-executor}
test "$(git -C "$WT" rev-parse HEAD)" = "$B"
test -z "$(git -C "$WT" status --porcelain -- cmd host docs app design_docs/sketches scripts/verify_ail.sh)"
case "$MODE" in
  rehearsal)
    mkdir -p "$S/rt-apply"
    R=$(mktemp -d "$S/rt-apply/run.XXXXXX")
    T="$R/export"
    TOOLS="$R/tools"
    mkdir "$T" "$TOOLS"
    git -C "$WT" archive "$B" | tar -x -C "$T"
    export REHEARSAL_ROOT="$R"
    SNAPROOT="$R/snap"
    ;;
  executor)
    T="$WT"
    TOOLS=$(mktemp -d "$S/exec-tools.XXXXXX")
    SNAPROOT="$STATE/snap"
    ;;
  *) exit 2;;
esac
fence() {
  awk -v label="$1" '$0 == "````" label {p=1; next} p && $0 == "````" {exit} p' "$PLAN" > "$2"
  test -s "$2"
}
for name in accept.sh gates.sh snapshot.sh env.sh selectors.sh callers.sh outside.sh commit-guards.sh named-mutants.sh numstat.sh race-safe.sh; do
  fence "bash $name" "$TOOLS/$name"
done
for name in bounded.py failset.py mutate.py mkpatch.py stem-inventory.py; do
  fence "python $name" "$TOOLS/$name"
done
fence 'json mutants.json' "$TOOLS/mutants.json"
for name in changed-M1 changed-M2 named-mutant-ids.txt; do
  fence "text $name" "$TOOLS/$name"
done
mkdir "$TOOLS/base-tree"
git -C "$WT" archive "$B" | tar -x -C "$TOOLS/base-tree"
for M in M1 M2; do
  fence "diff $M" "$TOOLS/$M.patch"
  (cd "$T" && /usr/bin/patch -p1 -E --dry-run < "$TOOLS/$M.patch") > "$TOOLS/$M.dry-run" 2>&1
  if grep -Eiq 'offset|fuzz|FAILED|reject' "$TOOLS/$M.dry-run"; then
    cat "$TOOLS/$M.dry-run"
    exit 1
  fi
  (cd "$T" && /usr/bin/patch -p1 -E < "$TOOLS/$M.patch")
  echo "APPLY_OK $M"
  /bin/bash "$TOOLS/accept.sh" "$T" "$M" fast
  SNAP_BASE="$TOOLS/base-tree" SNAP_PARENT="$SNAPROOT" /bin/bash "$TOOLS/snapshot.sh" "$T" "$M"
  if [ "$MODE" = rehearsal ]; then
    diff -r "$T" "$S/st-$M" > "$R/diff-$M-unfiltered"
    echo "ROUNDTRIP_DIFF_OK $M unfiltered"
  fi
done
echo "FINAL_APPLY_RC 0"
)
````


## 8. S11e — the remainder

The remaining changes are kept in S11c §8 order. The current line cap has room after M2. The S11d patches leave the lower-priority work for independent behavioural and race evidence, while the listener-inclusive M1 and M2 budgets are pending. The counts below measure existing seams or the identified previous probe, and do not claim a tested implementation size.

| Priority | Measured carry |
|---|---|
| 4. Already-dispatched, unproven push line | S11c's wording-only probe was 36 changed lines. The current producers are the CLI and daemon finish-status projections, plus one QUICKSTART example and the `push/dispatched-unproven` row. The current law-backed status boundary and fixture need their own measured outside gate. |
| 5. Expired admitted push that never dispatched | 11 lines in `host/store/operator_finish_push.go` selector and 19 lines in `host/store/operator_finish_card.go` expiry CAS, plus `push/expired`. Requires lifecycle and status evidence for admitted v1 versus dispatched v2. |
| Definitive push rejection | 11 existing worktree wrapper lines in `host/worktree/push.go`, with `push/race-rejected` as the real bare-ref rejection fixture. Positive evidence distinguishes rejection from an unproven dispatch. |
| 6. Successor finish | 9-line empty-path guard in `cmd/ailang-worldd/operator_finish_manifest.go`. The retained HEAD, checks and commit receipts need a fresh signed V3 card. |
| 7. Exit evidence | Second runner process, using the existing 24-line runner-lock witness as a starting point. N3's three-line title check needs a measured pair with exact HEAD pinning. Start-to-PR Chrome includes lost reply, reconnect and exact URL. Then judge-456 first-bar-entry diagnostics/wait, `newFinishRoute` comment, decided-but-unread Chrome, and the `j-app-live-noconnected` equivalence claim. Browser work needs three paired readings. |

## Appendix P. Compiled patches

### M1 — Judge-460 behavioural guards (test-only)

````diff M1
--- a/cmd/ailang-worldd/operator_finish_record_fields_test.go
+++ b/cmd/ailang-worldd/operator_finish_record_fields_test.go
@@ -0,0 +1,115 @@
+package main
+
+import (
+	"bytes"
+	"crypto/sha256"
+	"errors"
+	"fmt"
+	"os"
+	"testing"
+
+	"github.com/sunholo-data/ailang-world/host/daemon"
+	"github.com/sunholo-data/ailang-world/host/store"
+)
+
+// Observe durable stores and SQLite sidecars. Refusal witnesses must account
+// for journal/card/action changes as well as the immutable World objects.
+func finishRecordFixtureFiles(t *testing.T, paths ...string) [32]byte {
+	t.Helper()
+	h := sha256.New()
+	for _, path := range paths {
+		for _, suffix := range []string{"", "-wal", "-journal"} {
+			raw, err := os.ReadFile(path + suffix)
+			switch {
+			case err == nil:
+				fmt.Fprintf(h, "%s%s %d bytes %d lines %x\n", path, suffix, len(raw), bytes.Count(raw, []byte{'\n'}), sha256.Sum256(raw))
+			case suffix != "" && errors.Is(err, os.ErrNotExist):
+				fmt.Fprintf(h, "%s%s absent\n", path, suffix)
+			default:
+				t.Fatal(err)
+			}
+		}
+	}
+	return [32]byte(h.Sum(nil))
+}
+
+func (p finishRechecks) recordFieldGuards(t *testing.T, row store.OperatorActionRow, card store.OperatorFinishCard,
+	j store.OperatorFinishJournal, verb store.VerbRequestRow, input daemon.FinishRequest, receipt store.OperatorFinishRecordReceipt,
+	step store.OperatorStepReceipt, deny func(*testing.T, daemon.FinishRequest), denyRunner func(*testing.T)) {
+	t.Helper()
+	for _, tc := range []struct {
+		name string
+		edit func(*daemon.EpisodeFinish)
+	}{
+		{"forged-base", func(r *daemon.EpisodeFinish) { r.Base = r.Commit }},
+		{"forged-report-digest", func(r *daemon.EpisodeFinish) { r.ReportSHA256 = finishSHA([]byte("different report")) }},
+	} {
+		t.Run(tc.name, func(t *testing.T) {
+			in, record := input, *input.Record
+			tc.edit(&record)
+			if record.Base == input.Record.Base && record.ReportSHA256 == input.Record.ReportSHA256 {
+				t.Fatal("fixture did not change the record")
+			}
+			in.Record = &record
+			deny(t, in)
+		})
+	}
+	setRecord := func(t *testing.T, field string, value, original any) {
+		t.Helper()
+		sql := "UPDATE operator_action_steps SET " + field + "=? WHERE kind='record' AND action_id=?"
+		p.exec(t, sql, value, row.ID)
+		t.Cleanup(func() { p.exec(t, sql, original, row.ID) })
+	}
+	withReceipt := func(t *testing.T, r store.OperatorFinishRecordReceipt) daemon.FinishRequest {
+		t.Helper()
+		raw := recordFixtureJSON(t, r)
+		setRecord(t, "receipt", raw, step.Receipt)
+		in := input
+		in.Evidence = finishSHA(raw)
+		return in
+	}
+	t.Run("forged-draft", func(t *testing.T) {
+		altered := j.PR
+		altered.Draft = !altered.Draft
+		const q = "UPDATE operator_action_steps SET receipt=? WHERE kind='pull-request' AND action_id=?"
+		p.exec(t, q, recordFixtureJSON(t, altered), row.ID)
+		defer p.exec(t, q, recordFixtureJSON(t, j.PR), row.ID)
+		changed := receipt
+		changed.Dispatch.PR = altered
+		in, record := withReceipt(t, changed), *input.Record
+		record.PR.Draft = altered.Draft
+		in.Record = &record
+		deny(t, in)
+	})
+	t.Run("premature-receipt-ref", func(t *testing.T) {
+		changed := receipt
+		changed.Ref = input.Record.Approval
+		deny(t, withReceipt(t, changed))
+	})
+	t.Run("daemon-record-version", func(t *testing.T) {
+		// Empty Ref intentionally leaves only the route's version guard.
+		setRecord(t, "version", 3, step.Version)
+		deny(t, input)
+	})
+	t.Run("daemon-record-owner", func(t *testing.T) {
+		setRecord(t, "owner", row.Owner+"-other", step.Owner)
+		deny(t, input)
+	})
+	t.Run("dispatch-verb-episode", func(t *testing.T) {
+		const q = "UPDATE verb_requests SET episode_id=? WHERE request_id=?"
+		p.exec(t, q, row.Episode+"-other", card.Request)
+		defer p.exec(t, q, verb.EpisodeID, card.Request)
+		deny(t, input)
+	})
+	t.Run("runner-dispatch-evidence", func(t *testing.T) {
+		changed := receipt
+		changed.Dispatch.Generation++
+		withReceipt(t, changed)
+		denyRunner(t)
+	})
+	t.Run("runner-record-version", func(t *testing.T) {
+		// v3 suppresses selection before recordFinish gets to validate it.
+		setRecord(t, "version", 1, step.Version)
+		denyRunner(t)
+	})
+}
--- a/cmd/ailang-worldd/operator_finish_record_guards_test.go
+++ b/cmd/ailang-worldd/operator_finish_record_guards_test.go
@@ -65,9 +65,11 @@
 	refusal := func(t *testing.T, want error, text string, postDelta int, attempt func() error) {
 		t.Helper()
 		before, posts, reads := snapshot(), *p.recordPosts, log("reads")
+		dbBefore := finishRecordFixtureFiles(t, f.c.World, f.creds)
 		err := attempt()
 		if (want != nil && !errors.Is(err, want)) || err == nil || !strings.Contains(err.Error(), text) ||
-			snapshot() != before || *p.recordPosts != posts+postDelta || log("reads") != reads {
+			snapshot() != before || *p.recordPosts != posts+postDelta || log("reads") != reads ||
+			finishRecordFixtureFiles(t, f.c.World, f.creds) != dbBefore {
 			t.Fatalf("record refusal %q changed evidence or admitted the request: %v (POST delta %d)", text, err, *p.recordPosts-posts)
 		}
 	}
@@ -86,6 +88,9 @@
 			return err
 		})
 	}
+	p.recordFieldGuards(t, row, card, j, verb, input, receipt, step, denyDispatch, func(t *testing.T) {
+		refusal(t, store.ErrOperatorConflict, "", 0, turn)
+	})
 	t.Run("revoked-approver", func(t *testing.T) {
 		name := strings.TrimPrefix(verb.ApprovedBy, "ssh:")
 		revokeSeeded(t, f.creds, name, f.now)
@@ -224,6 +229,66 @@
 		t.Helper()
 		worldSQL(t, "DELETE FROM epoch_registry_heads WHERE registry_name IN (?,?)", used, episode)
 	}
+	t.Run("used-only-repair", func(t *testing.T) {
+		record := *input.Record
+		record.Previous = receipt.Dispatch.Previous
+		// Simulate a historical terminal write. MatchesObserved permits different
+		// report metadata; using it makes an accidental second object detectable.
+		record.FinishedAt = "2026-01-01T00:00:00Z"
+		ref := storeRecord(t, record)
+		defer func() {
+			clearHeads(t)
+			worldSQL(t, "DELETE FROM objects WHERE hash_ref=?", ref)
+		}()
+		setHead(t, used, ref)
+		var unexpected string
+		if err := world.QueryRowContext(ctx, "SELECT object_ref FROM epoch_registry_heads WHERE registry_name=?", episode).Scan(&unexpected); !errors.Is(err, sql.ErrNoRows) {
+			t.Fatalf("used-only fixture must have no episode head: %q, %v", unexpected, err)
+		}
+		objects := func() int {
+			var count int
+			if err := world.QueryRowContext(ctx, "SELECT count(*) FROM objects").Scan(&count); err != nil {
+				t.Fatal(err)
+			}
+			return count
+		}
+		unrelated := func() [3]any {
+			state, remote := p.state(t), snapshot()
+			state[1], remote[0] = "", "" // The repair advances only the World episode head.
+			return [3]any{state, remote, log("reads")}
+		}
+		before, count, creds, posts := unrelated(), objects(), finishRecordFixtureFiles(t, f.creds), *p.recordPosts
+		var out struct{ Record string }
+		for i := 0; i < 2; i++ {
+			err := finishOperatorPostAt(ctx, finishClient(f.c.Address), f.c.Credentials, row.Episode, input, &out, f.now)
+			if err != nil || out.Record != ref {
+				t.Fatalf("used-only repair POST: %v, record %q want %s", err, out.Record, ref)
+			}
+			for _, name := range []string{used, episode} {
+				var got string
+				if err := world.QueryRowContext(ctx, "SELECT object_ref FROM epoch_registry_heads WHERE registry_name=?", name).Scan(&got); err != nil || got != ref {
+					t.Fatalf("repaired head %s = %q: %v", name, got, err)
+				}
+			}
+			var payload []byte
+			err = world.QueryRowContext(ctx, "SELECT payload FROM objects WHERE hash_ref=?", ref).Scan(&payload)
+			if err != nil || string(payload) != string(recordFixtureJSON(t, record)) || objects() != count ||
+				finishRecordFixtureFiles(t, f.creds) != creds || unrelated() != before || *p.recordPosts != posts+i+1 {
+				t.Fatalf("used-only repair changed the immutable record or unrelated state: %v", err)
+			}
+		}
+	})
+	t.Run("used-only-runner-readback", func(t *testing.T) {
+		ref := storeRecord(t, *input.Record)
+		defer func() {
+			clearHeads(t)
+			worldSQL(t, "DELETE FROM objects WHERE hash_ref=?", ref)
+		}()
+		setHead(t, used, ref)
+		*p.recordGate = func(*http.Request) (bool, bool) { return false, false }
+		defer func() { *p.recordGate = func(*http.Request) (bool, bool) { return true, false } }()
+		refusal(t, nil, "HTTP 502", 1, turn)
+	})
 	t.Run("mismatching-used-record", func(t *testing.T) {
 		record := *input.Record
 		record.PR.Number++
--- a/cmd/ailang-worldd/operator_finish_remote_test.go
+++ b/cmd/ailang-worldd/operator_finish_remote_test.go
@@ -138,10 +138,12 @@
 		t.Fatal(err)
 	}
 	repo := f.f.r.f
-	headPath := filepath.Join(presetGit(t, repo, "-C", wt, "rev-parse", "--absolute-git-dir"), "HEAD")
+	admin := presetGit(t, repo, "-C", wt, "rev-parse", "--absolute-git-dir")
 	snapshot := func() [7]string {
 		state := p.state(t)
-		return [7]string{strings.Join(state[:], "|"), p.cardRows(t), pushes(), refs(), log("writes"), reason(), serviceFileHash(headPath)}
+		worktree := finishRecordFixtureFiles(t, filepath.Join(wt, ".git"), filepath.Join(admin, "HEAD"),
+			filepath.Join(admin, "gitdir"), filepath.Join(admin, "index"))
+		return [7]string{strings.Join(state[:], "|"), p.cardRows(t), pushes(), refs(), log("writes"), reason(), string(worktree[:])}
 	}
 	refuse := func(name string, want error, reads string, run func() error) {
 		t.Helper()
--- a/host/daemon/episode_finish_round2_test.go
+++ b/host/daemon/episode_finish_round2_test.go
@@ -77,6 +77,18 @@
 			}
 		})
 	}
+	t.Run("done-without-pr-number", func(t *testing.T) {
+		bad := record
+		bad.PR.Number = 0
+		attempt := in
+		attempt.Record = &bad
+		before, credentials := worldBytes(t), finishTerminalCredentials(t, d)
+		code, body := post(attempt)
+		if code != http.StatusForbidden || !strings.Contains(body, "done requires an open PR") ||
+			heads(t) != [2]hashref.HashRef{} || worldBytes(t) != before || finishTerminalCredentials(t, d) != credentials {
+			t.Fatalf("terminal done without a PR number changed state or was accepted: %d %s", code, body)
+		}
+	})
 	if code, body := post(in); code != http.StatusOK {
 		t.Fatalf("record done: %d %s", code, body)
 	}
@@ -95,3 +107,18 @@
 		})
 	}
 }
+
+func finishTerminalCredentials(t *testing.T, d *Daemon) [3]hashref.HashRef {
+	t.Helper()
+	var result [3]hashref.HashRef
+	for i, suffix := range []string{"", "-wal", "-journal"} {
+		raw, err := os.ReadFile(d.credentialsPath + suffix)
+		if err != nil && !os.IsNotExist(err) {
+			t.Fatal(err)
+		}
+		if err == nil {
+			result[i] = hashref.SumSHA256(raw)
+		}
+	}
+	return result
+}
````

### M2 — Exact detach and credential revoke, then terminal action

````diff M2
--- a/cmd/ailang-worldd/episode_finish.go
+++ b/cmd/ailang-worldd/episode_finish.go
@@ -210,7 +210,7 @@
 	}
 	if mode == "finished" {
 		if branchErr == nil {
-			finishDetach(query, wt, stderr)
+			finishDetach(query, wt, previous, stderr)
 		}
 		fmt.Fprintf(stdout, "episode %s is already finished: %s\n%s\n", ep, rep.Finish.PR.URL, rep.Finish.PR.URL)
 		return revoke()
@@ -490,7 +490,7 @@
 	}
 	finishStep("record")
 	if outcome == "done" {
-		finishDetach(query, wt, stderr)
+		finishDetach(query, wt, sha, stderr)
 	}
 	if rc := revoke(); rc != exitOK {
 		return rc
--- a/cmd/ailang-worldd/episode_finish_resume.go
+++ b/cmd/ailang-worldd/episode_finish_resume.go
@@ -130,10 +130,14 @@
 
 // finishDetach uses the existing bounded worktree.Output/runGit boundary.
 // The worktree package is outside this milestone's allowed edit paths.
-func finishDetach(query func(...string) (string, error), wt string, stderr io.Writer) {
-	if _, err := query("-c", "core.hooksPath=/dev/null", "checkout", "--detach"); err != nil {
-		fmt.Fprintf(stderr, "warning: git -C %s checkout --detach: %s\n", wt, strings.ReplaceAll(err.Error(), "\n", " "))
+func finishDetach(query func(...string) (string, error), wt, sha string, stderr io.Writer) error {
+	// Replace HEAD itself at the same OID. Git compares the old OID and does
+	// not check out files or touch the branch, even in a dirty worktree.
+	_, err := query("-c", "core.hooksPath=/dev/null", "update-ref", "--no-deref", "HEAD", sha, sha)
+	if err != nil {
+		fmt.Fprintf(stderr, "warning: git -C %s detach HEAD: %s\n", wt, strings.ReplaceAll(err.Error(), "\n", " "))
 	}
+	return err
 }
 
 func finishStep(step string) {
@@ -145,12 +149,23 @@
 // Test seam for a failure after the credentials store has opened successfully.
 var finishRevokeCredentials = revokeEpisodeCredentials
 
-func finishRevoke(ctx context.Context, credentials, ep string, stdout io.Writer) error {
+type finishRevokeTarget struct {
+	ids    []string
+	runner store.OperatorHeartbeat
+}
+
+func finishRevoke(ctx context.Context, credentials, ep string, stdout io.Writer, pinned ...finishRevokeTarget) error {
 	creds, err := store.OpenCredentials(credentials)
 	if err != nil {
 		return err
 	}
 	defer creds.Close()
+	if len(pinned) != 0 {
+		if err := liveRunner(ctx, creds, pinned[0].runner); err != nil {
+			return err
+		}
+		return revokeSessionIDs(ctx, creds, ep, pinned[0].ids, stdout, true)
+	}
 	err = finishRevokeCredentials(ctx, creds, ep, stdout)
 	if errors.Is(err, errNoEpisodeCredential) {
 		fmt.Fprintln(stdout, "session already closed")
--- a/cmd/ailang-worldd/operator_finish_cleanup.go
+++ b/cmd/ailang-worldd/operator_finish_cleanup.go
@@ -0,0 +1,174 @@
+package main
+
+import (
+	"bytes"
+	"context"
+	"encoding/json"
+	"errors"
+	"fmt"
+	"io"
+	"path/filepath"
+	"strings"
+	"syscall"
+
+	"github.com/sunholo-data/ailang-world/host/daemon"
+	"github.com/sunholo-data/ailang-world/host/store"
+)
+
+func (e serviceEnv) cleanupFinish(ctx context.Context, c runnerConfig, h store.OperatorHeartbeat, src operatorStartSource) error {
+	ro, err := store.OpenCredentialsReadOnly(runnerDB(c.Credentials))
+	if err != nil {
+		return err
+	}
+	defer ro.Close()
+	row, err := ro.NextOperatorFinishCleanup(ctx)
+	if err != nil {
+		return err
+	}
+	lock, err := store.OpenOperatorEpisodeLock(c.Credentials, row.Episode)
+	if errors.Is(err, syscall.EWOULDBLOCK) {
+		return operatorFinishBusy(row.ID)
+	}
+	if err != nil {
+		return err
+	}
+	defer lock.Close()
+	if err := liveRunner(ctx, ro, h); err != nil {
+		return err
+	}
+	cas := operatorPreparationCAS(row)
+	j, err := ro.ReadOperatorFinishJournal(ctx, cas)
+	if err != nil || j.RecordRef == "" || j.Commit.SHA != j.Pushed.SHA {
+		return store.ErrOperatorConflict
+	}
+	key := store.OperatorStepKey{Action: cas, Owner: row.Owner, Kind: "record", Identity: j.Push}
+	step, err := ro.OperatorStep(ctx, key)
+	var receipt store.OperatorFinishRecordReceipt
+	if err != nil || step.Owner != row.Owner || step.Version != 3 || step.Phase != "observed" ||
+		json.Unmarshal(step.Receipt, &receipt) != nil || receipt.Ref != j.RecordRef ||
+		receipt.Dispatch.Push != j.Pushed || receipt.Dispatch.PR != j.PR {
+		return store.ErrOperatorConflict
+	}
+	_, m, _, err := finishManifestForRow(c, row)
+	if err != nil {
+		return err
+	}
+	want := daemon.EpisodeFinish{Episode: row.Episode, Branch: strings.TrimPrefix(j.Pushed.Ref, "refs/heads/"),
+		Base: m.Base.SHA, Commit: j.Pushed.SHA, Remote: m.Remote.URL, Approval: receipt.Dispatch.Decision,
+		Scope: receipt.Dispatch.Scope, Outcome: "done", PR: daemon.FinishPR{URL: j.PR.URL, Number: j.PR.Number, Draft: j.PR.Draft}}
+	world, err := store.OpenReadOnly(c.World)
+	if err != nil {
+		return err
+	}
+	defer world.Close()
+	ref, err := readOperatorFinishRecord(ctx, world, want)
+	if err != nil || ref != receipt.Ref {
+		return fmt.Errorf("%w: finish record is unproven; inspect pull request %s", store.ErrOperatorConflict, want.PR.URL)
+	}
+	start, err := ro.EpisodeStart(ctx, row.Episode)
+	if err != nil || start == nil || start.Remote != m.Remote || start.Base != m.Base {
+		return store.ErrOperatorConflict
+	}
+	auth, err := planOperatorFinishAuth(c, m.Remote.URL)
+	if err != nil {
+		return err
+	}
+	g, err := openOperatorFinishGit(auth, filepath.Join(src.workspace, row.Episode), start.Repo, nil)
+	if err != nil || g.dir != m.Worktree || j.Pushed.Ref != m.Commit.Snapshot.Branch {
+		return errOperatorFinishFence
+	}
+	config, err := g.config(ctx, start)
+	if err != nil || config != m.Commit.Snapshot.Config {
+		return errOperatorFinishFence
+	}
+	targets := store.OperatorFinishCleanup{Worktree: g.dir, Admin: g.admin, Ref: j.Pushed.Ref, SHA: want.Commit, Record: ref}
+	query := func(args ...string) (string, error) { return g.git(ctx, nil, nil, args...) }
+	detached, err := finishCleanupHead(ctx, g, targets)
+	if err != nil {
+		return err
+	}
+	write := func(fn func(*store.Credentials) error) error {
+		return runnerWrite(c.Credentials, func(db *store.Credentials) error {
+			if err := liveRunner(ctx, db, h); err != nil {
+				return err
+			}
+			return fn(db)
+		})
+	}
+	readStep := func(name string) (store.OperatorStepReceipt, error) {
+		return ro.OperatorStep(ctx, store.OperatorStepKey{Action: cas, Kind: "cleanup", Identity: row.ID + ":" + name})
+	}
+	frozen, err := readStep("targets")
+	if errors.Is(err, store.ErrOperatorMissing) {
+		rows, err := ro.ListEpisodeSessions(ctx, row.Episode)
+		if err != nil {
+			return err
+		}
+		for _, session := range rows {
+			targets.Credentials = append(targets.Credentials, session.CredentialID)
+		}
+		return write(func(db *store.Credentials) error {
+			return db.ReserveOperatorFinishCleanup(ctx, key, step.Receipt, targets, src.clock())
+		})
+	}
+	var pinned store.OperatorFinishCleanup
+	if err != nil || frozen.Owner != row.Owner || frozen.Phase != "observed" || frozen.Version != 1 ||
+		json.Unmarshal(frozen.Receipt, &pinned) != nil || pinned.Worktree != targets.Worktree || pinned.Admin != targets.Admin ||
+		pinned.Ref != targets.Ref || pinned.SHA != targets.SHA || pinned.Record != targets.Record {
+		return store.ErrOperatorConflict
+	}
+	for _, name := range []string{"detach", "revoke"} {
+		s, err := readStep(name)
+		if err != nil || s.Owner != row.Owner {
+			return store.ErrOperatorConflict
+		}
+		if s.Phase == "observed" && s.Version == 3 && bytes.Equal(s.Receipt, frozen.Receipt) {
+			if !detached {
+				return errOperatorFinishFence
+			}
+			continue
+		}
+		if s.Phase != "reserved" || (s.Version != 1 && s.Version != 2) {
+			return store.ErrOperatorConflict
+		}
+		if s.Version == 2 {
+			if name == "detach" {
+				if !detached {
+					if err := finishDetach(query, pinned.Worktree, pinned.SHA, io.Discard); err != nil {
+						return err
+					}
+				}
+				if observed, err := finishCleanupHead(ctx, g, pinned); err != nil || !observed {
+					return errOperatorFinishFence
+				}
+			} else if err := finishRevoke(ctx, runnerDB(c.Credentials), row.Episode, io.Discard,
+				finishRevokeTarget{ids: pinned.Credentials, runner: h}); err != nil {
+				return err
+			}
+		}
+		return write(func(db *store.Credentials) error {
+			return db.AdvanceOperatorFinishCleanup(ctx, key, step.Receipt, frozen.Receipt, name, s.Version)
+		})
+	}
+	return write(func(db *store.Credentials) error {
+		return db.CompleteOperatorFinishCleanup(ctx, key, step.Receipt, frozen.Receipt, src.clock())
+	})
+}
+
+// Read the actual worktree HEAD and the branch it names. The raw HEAD check
+// distinguishes a detached OID from a different branch at that same OID.
+func finishCleanupHead(ctx context.Context, g operatorFinishGit, target store.OperatorFinishCleanup) (bool, error) {
+	raw, _, err := operatorFinishRead(g.admin, "HEAD", 4096)
+	if err != nil {
+		return false, errOperatorFinishFence
+	}
+	head := strings.TrimSuffix(string(raw), "\n")
+	if head != target.SHA && head != "ref: "+target.Ref {
+		return false, errOperatorFinishFence
+	}
+	oid, err := g.git(ctx, nil, nil, "rev-parse", "--verify", "HEAD^{commit}")
+	if err != nil || strings.TrimSpace(oid) != target.SHA {
+		return false, errOperatorFinishFence
+	}
+	return head == target.SHA, nil
+}
--- a/cmd/ailang-worldd/operator_finish_cleanup_test.go
+++ b/cmd/ailang-worldd/operator_finish_cleanup_test.go
@@ -0,0 +1,265 @@
+package main
+
+import (
+	"database/sql"
+	"encoding/json"
+	"errors"
+	"io"
+	"os"
+	"path/filepath"
+	"slices"
+	"testing"
+	"time"
+
+	"github.com/sunholo-data/ailang-world/host/authority"
+	"github.com/sunholo-data/ailang-world/host/broker"
+	"github.com/sunholo-data/ailang-world/host/store"
+)
+
+// Continue the real route after loss of the successful record response. Each
+// turn opens its own handles; the replay rows prepare persisted crash windows.
+func (p finishRechecks) finishCleanupRows(t *testing.T, initial store.OperatorActionRow, turn func() error,
+	snapshot func() [7]string, log func(string) string) {
+	t.Helper()
+	f := p.f
+	ctx := activationTestContext(t)
+	row, err := f.db.OperatorAction(ctx, initial.ID, f.now)
+	if err != nil {
+		t.Fatal(err)
+	}
+	cas := operatorPreparationCAS(row)
+	j, err := f.db.ReadOperatorFinishJournal(ctx, cas)
+	if err != nil || j.RecordRef == "" {
+		t.Fatalf("cleanup fixture lacks the observed record: %+v %v", j, err)
+	}
+	repo, wt := f.f.r.f, f.path()
+	git := func(args ...string) string { return presetGit(t, repo, append([]string{"-C", wt}, args...)...) }
+	admin := git("rev-parse", "--absolute-git-dir")
+	head := func() string { return git("rev-parse", "--verify", "HEAD") }
+	step := func(name string) store.OperatorStepReceipt {
+		t.Helper()
+		got, err := f.db.OperatorStep(ctx, store.OperatorStepKey{Action: cas, Kind: "cleanup", Identity: row.ID + ":" + name})
+		if err != nil {
+			t.Fatal(err)
+		}
+		return got
+	}
+	phase := func(name, want string, version int64) {
+		t.Helper()
+		got := step(name)
+		if got.Owner != row.Owner || got.Phase != want || got.Version != version {
+			t.Fatalf("%s step = %+v, want %s v%d", name, got, want, version)
+		}
+	}
+	grants := func() []broker.Capability {
+		return []broker.Capability{{Effect: "Workspace.Read", Scope: f.path(), ExpiresAt: f.now + 300, Budget: 1}}
+	}
+	mint := func(episode string) string {
+		t.Helper()
+		var id string
+		if err := runnerWrite(f.creds, func(db *store.Credentials) error {
+			var err error
+			_, id, _, err = authority.Mint(ctx, db, episode, grants(), 300, f.now, io.Discard)
+			return err
+		}); err != nil {
+			t.Fatal(err)
+		}
+		return id
+	}
+	present := func(id string, want bool) {
+		t.Helper()
+		got, found, err := f.db.ResolveSession(ctx, id)
+		if err != nil || found != want || found && got.CredentialID != id {
+			t.Fatalf("frozen credential found=%v, want %v: %v", found, want, err)
+		}
+	}
+	refuse := func(t *testing.T, want error, attempt func() error, extra ...string) {
+		t.Helper()
+		files := append([]string{f.c.World, f.creds, filepath.Join(wt, ".git"), filepath.Join(admin, "HEAD"),
+			filepath.Join(admin, "index"), filepath.Join(admin, "gitdir")}, extra...)
+		before, afterPosts, reads := snapshot(), *p.recordPosts, log("reads")
+		hash := finishRecordFixtureFiles(t, files...)
+		if err := attempt(); !errors.Is(err, want) || snapshot() != before || *p.recordPosts != afterPosts ||
+			log("reads") != reads || finishRecordFixtureFiles(t, files...) != hash {
+			t.Fatalf("cleanup refusal changed state: %v, want %v", err, want)
+		}
+	}
+	do := func(t *testing.T) {
+		t.Helper()
+		if err := turn(); err != nil {
+			t.Fatal(err)
+		}
+	}
+	active := func(t *testing.T) {
+		t.Helper()
+		got, err := f.db.OperatorAction(ctx, row.ID, f.now)
+		if err != nil || got.State != "awaiting-pr-confirmation" || got.TerminalAt != 0 || got.Owner != row.Owner {
+			t.Fatalf("cleanup made the action terminal before both effects were observed: %+v %v", got, err)
+		}
+	}
+	t.Run("record-head-unproven", func(t *testing.T) {
+		world, err := sql.Open("sqlite", runnerDB(f.c.World))
+		if err != nil {
+			t.Fatal(err)
+		}
+		defer world.Close()
+		name := "world/episode-finish/" + row.Episode
+		if _, err := world.ExecContext(ctx, "DELETE FROM epoch_registry_heads WHERE registry_name=?", name); err != nil {
+			t.Fatal(err)
+		}
+		defer func() {
+			if _, err := world.ExecContext(ctx, "INSERT INTO epoch_registry_heads(registry_name,object_ref) VALUES(?,?)", name, j.RecordRef); err != nil {
+				t.Fatal(err)
+			}
+		}()
+		refuse(t, store.ErrOperatorConflict, turn)
+	})
+	t.Run("different-worktree", func(t *testing.T) {
+		src := f.src
+		src.workspace = t.TempDir()
+		other := filepath.Join(src.workspace, row.Episode)
+		presetGit(t, repo, "worktree", "add", "-q", "--detach", other, j.Commit.SHA)
+		otherAdmin := presetGit(t, repo, "-C", other, "rev-parse", "--absolute-git-dir")
+		refuse(t, errOperatorFinishFence, func() error { return f.env.cleanupFinish(ctx, f.c, f.h, src) },
+			filepath.Join(other, ".git"), filepath.Join(otherAdmin, "HEAD"), filepath.Join(otherAdmin, "index"))
+	})
+	first := mint(row.Episode)
+	second := mint(row.Episode)
+	foreign := mint(row.Episode + "-foreign")
+	world := finishRecordFixtureFiles(t, f.c.World)
+	posts, reads, writes, remote := *p.recordPosts, log("reads"), log("writes"), snapshot()[3]
+	do(t)
+	active(t)
+	phase("detach", "reserved", 1)
+	phase("revoke", "reserved", 1)
+	frozen := step("targets")
+	var targets store.OperatorFinishCleanup
+	if err := json.Unmarshal(frozen.Receipt, &targets); err != nil || targets.SHA != j.Commit.SHA ||
+		targets.Admin != admin || targets.Ref != j.Pushed.Ref || targets.Record != j.RecordRef ||
+		!slices.Contains(targets.Credentials, first) || !slices.Contains(targets.Credentials, second) ||
+		slices.Contains(targets.Credentials, foreign) {
+		t.Fatalf("cleanup did not freeze both exact targets: %+v %v", targets, err)
+	}
+	var later string
+	savedNow := f.now
+	defer func() { f.now = savedNow }()
+	// A real resume requires all prior credentials to be expired, and it
+	// appends its own ID to the real start record in the mint transaction.
+	if err := runnerWrite(f.creds, func(db *store.Credentials) error {
+		rows, err := db.ListEpisodeSessions(ctx, row.Episode)
+		if err != nil {
+			return err
+		}
+		for _, session := range rows {
+			f.now = max(f.now, session.ExpiresAt+1)
+		}
+		previous := store.CurrentEpisodeCredential(p.start, rows)
+		_, later, _, err = authority.MintResumed(ctx, db, row.Episode, authority.ProfileBinding{},
+			grants(), 300, f.now, io.Discard, store.EpisodeResume{ResumedFrom: previous,
+				ResumedAt: time.Unix(f.now, 0).UTC().Format(time.RFC3339), TTLS: 300, PresetFileSHA256: p.start.Preset.SHA256})
+		return err
+	}); err != nil {
+		t.Fatal(err)
+	}
+	t.Run("retry-other-target", func(t *testing.T) {
+		bad := targets
+		bad.Admin += "-other"
+		const q = "UPDATE operator_action_steps SET receipt=? WHERE action_id=? AND identity=?"
+		p.exec(t, q, recordFixtureJSON(t, bad), row.ID, row.ID+":targets")
+		defer p.exec(t, q, frozen.Receipt, row.ID, row.ID+":targets")
+		refuse(t, store.ErrOperatorConflict, turn)
+	})
+	do(t)
+	phase("detach", "reserved", 2)
+	active(t)
+	t.Run("stale-cleanup-owner", func(t *testing.T) {
+		p.exec(t, "UPDATE operator_runner_state SET owner=?", f.h.Owner.Nonce+"-next")
+		defer p.exec(t, "UPDATE operator_runner_state SET owner=?", f.h.Owner.Nonce)
+		refuse(t, store.ErrOperatorRunner, turn)
+	})
+	t.Run("moved-head", func(t *testing.T) {
+		git("update-ref", targets.Ref, p.start.Base.SHA, targets.SHA)
+		defer git("update-ref", targets.Ref, targets.SHA, p.start.Base.SHA)
+		refuse(t, errOperatorFinishFence, turn)
+	})
+	t.Run("different-ref-same-sha", func(t *testing.T) {
+		const other = "refs/heads/cleanup-fixture-other"
+		git("update-ref", other, targets.SHA)
+		defer git("update-ref", "-d", other)
+		git("symbolic-ref", "HEAD", other)
+		defer git("symbolic-ref", "HEAD", targets.Ref)
+		refuse(t, errOperatorFinishFence, turn)
+	})
+	t.Run("detach-unproven", func(t *testing.T) {
+		marker := filepath.Join(f.home, "ignore-detach")
+		seedStartFixtureFile(t, marker, nil)
+		defer func() {
+			if err := os.Remove(marker); err != nil {
+				t.Fatal(err)
+			}
+		}()
+		refuse(t, errOperatorFinishFence, turn)
+	})
+	t.Run("detach-effect-on-replay", func(t *testing.T) {
+		do(t)
+		phase("detach", "observed", 3)
+		if head() != targets.SHA || string(readStartFixtureFile(t, filepath.Join(admin, "HEAD"))) != targets.SHA+"\n" ||
+			git("rev-parse", targets.Ref) != targets.SHA {
+			t.Fatal("cleanup failed to observe exact detached HEAD and preserve its branch")
+		}
+		active(t)
+	})
+	t.Run("detach-observation-replay", func(t *testing.T) {
+		// Crash after the effect but before its receipt. Pin the same reserved v2 row.
+		p.exec(t, "UPDATE operator_action_steps SET phase='reserved',version=2,receipt=NULL WHERE kind='cleanup' AND identity=?", row.ID+":detach")
+		trace := serviceFileHash(p.effectTrace)
+		do(t)
+		phase("detach", "observed", 3)
+		if serviceFileHash(p.effectTrace) != trace {
+			t.Fatal("attested detached HEAD was written twice")
+		}
+	})
+	do(t)
+	phase("revoke", "reserved", 2)
+	active(t)
+	t.Run("revoke-unproven", func(t *testing.T) {
+		p.exec(t, "CREATE TRIGGER fixture_keep_credential BEFORE DELETE ON session_credentials BEGIN SELECT RAISE(IGNORE); END")
+		defer p.exec(t, "DROP TRIGGER fixture_keep_credential")
+		refuse(t, store.ErrOperatorConflict, turn)
+	})
+	t.Run("revoke-foreign-id", func(t *testing.T) {
+		changed := targets
+		changed.Credentials = append(slices.Clone(targets.Credentials), foreign)
+		const q = "UPDATE operator_action_steps SET receipt=? WHERE action_id=? AND identity IN (?,?)"
+		p.exec(t, q, recordFixtureJSON(t, changed), row.ID, row.ID+":targets", row.ID+":detach")
+		defer p.exec(t, q, frozen.Receipt, row.ID, row.ID+":targets", row.ID+":detach")
+		refuse(t, store.ErrOperatorConflict, turn)
+	})
+	t.Run("revoke-partial-replay", func(t *testing.T) {
+		if err := runnerWrite(f.creds, func(db *store.Credentials) error { return authority.Revoke(ctx, db, first) }); err != nil {
+			t.Fatal(err)
+		}
+		present(first, false)
+		present(second, true)
+		do(t)
+		phase("revoke", "observed", 3)
+		for _, id := range targets.Credentials {
+			present(id, false)
+		}
+		present(later, true)
+		present(foreign, true)
+		active(t)
+	})
+	t.Run("terminal-after-receipts", func(t *testing.T) {
+		do(t)
+		got, err := f.db.OperatorAction(ctx, row.ID, f.now)
+		if err != nil || got.State != "succeeded" || got.Owner != "" || got.TerminalAt != f.now {
+			t.Fatalf("fully observed cleanup was not terminal: %+v %v", got, err)
+		}
+		if finishRecordFixtureFiles(t, f.c.World) != world || *p.recordPosts != posts || log("reads") != reads ||
+			log("writes") != writes || snapshot()[3] != remote {
+			t.Fatal("cleanup repeated a World record or mutated a remote ref or PR")
+		}
+		refuse(t, store.ErrOperatorMissing, turn)
+	})
+}
--- a/cmd/ailang-worldd/operator_finish_push.go
+++ b/cmd/ailang-worldd/operator_finish_push.go
@@ -40,7 +40,11 @@
 	if !errors.Is(err, store.ErrOperatorMissing) {
 		return err
 	}
-	return e.recordFinish(ctx, c, h, src)
+	err = e.recordFinish(ctx, c, h, src)
+	if !errors.Is(err, store.ErrOperatorMissing) {
+		return err
+	}
+	return e.cleanupFinish(ctx, c, h, src)
 }
 
 // pushFinish runs the reserved push of one awaiting action, or returns store.ErrOperatorMissing.
--- a/cmd/ailang-worldd/operator_finish_push_test.go
+++ b/cmd/ailang-worldd/operator_finish_push_test.go
@@ -66,6 +66,7 @@
 		"  case \" $* \" in *' push '*) printf '%s\\n' \"$*\" >> "+shellQuote(pushLog)+"; if [ -e "+shellQuote(witness+".enabled")+" ]; then "+checkLock+" fi; if [ -e "+shellQuote(race)+" ]; then "+shellQuote(repo.git)+" --git-dir="+shellQuote(p.bare)+" update-ref refs/heads/"+branch+" "+other+"; fi;; esac\n"+
 		"  n=$#; for a; do [ \"$a\" = "+shellQuote(fixtureFinishRemote)+" ] && a="+shellQuote(p.bare)+"; set -- \"$@\" \"$a\"; done; shift \"$n\"; exec "+shellQuote(repo.git)+" \"$@\";;\n"+
 		"esac\n"+
+		"case \" $* \" in *' update-ref --no-deref HEAD '*) if [ -e "+shellQuote(filepath.Join(f.home, "ignore-detach"))+" ]; then exit 0; fi;; esac\n"+
 		"for arg; do case \"$arg\" in commit-tree|update-ref|read-tree) printf '%s\\n' \"$arg\" >> "+shellQuote(p.effectTrace)+";; esac; done\n"+
 		"exec "+shellQuote(repo.git)+" \"$@\"\n")
 	// The installed runner record pins the new fake git, as newFinishRoute's does.
--- a/cmd/ailang-worldd/operator_finish_record.go
+++ b/cmd/ailang-worldd/operator_finish_record.go
@@ -74,24 +74,6 @@
 	}
 	defer world.Close()
 	episodeHead := "world/episode-finish/" + row.Episode
-	usedHead := "world/episode-finish-used/" + strings.TrimPrefix(record.Approval, "sha256:")
-	readBack := func() (string, error) {
-		ref, found, err := world.GetRegistryHead(ctx, usedHead)
-		if err != nil || !found {
-			return "", err
-		}
-		current, _, err := world.GetRegistryHead(ctx, episodeHead)
-		if err != nil || current != ref {
-			return "", err
-		}
-		obj, found, err := world.GetObject(ctx, ref)
-		var got daemon.EpisodeFinish
-		if err != nil || !found || obj.SemanticID != daemon.EpisodeFinishV1 || json.Unmarshal(obj.Payload, &got) != nil ||
-			!got.MatchesObserved(record) {
-			return "", fmt.Errorf("finish record at a mismatching head; inspect pull request %s", record.PR.URL)
-		}
-		return ref.String(), nil
-	}
 	write := func(receipt store.OperatorFinishRecordReceipt, prior []byte) error {
 		return runnerWrite(c.Credentials, func(db *store.Credentials) error {
 			writeCtx, cancel := e.operatorContext(time.Second)
@@ -130,7 +112,7 @@
 	if receipt.Dispatch != evidence {
 		return store.ErrOperatorConflict
 	}
-	ref, err := readBack()
+	ref, err := readOperatorFinishRecord(ctx, world, record)
 	if err != nil {
 		return err
 	}
@@ -143,7 +125,7 @@
 		if err := finishOperatorPostAt(ctx, finishClient(c.Address), c.Credentials, row.Episode, input, &output, src.clock()); err != nil {
 			return err
 		}
-		ref, err = readBack()
+		ref, err = readOperatorFinishRecord(ctx, world, record)
 		if err != nil || ref == "" || ref != output.Record {
 			return fmt.Errorf("finish record is unproven; inspect pull request %s: %v", record.PR.URL, err)
 		}
@@ -151,3 +133,23 @@
 	receipt.Ref = ref
 	return write(receipt, step.Receipt)
 }
+
+func readOperatorFinishRecord(ctx context.Context, world *store.Store, record daemon.EpisodeFinish) (string, error) {
+	episodeHead := "world/episode-finish/" + record.Episode
+	usedHead := "world/episode-finish-used/" + strings.TrimPrefix(record.Approval, "sha256:")
+	ref, found, err := world.GetRegistryHead(ctx, usedHead)
+	if err != nil || !found {
+		return "", err
+	}
+	current, _, err := world.GetRegistryHead(ctx, episodeHead)
+	if err != nil || current != ref {
+		return "", err
+	}
+	obj, found, err := world.GetObject(ctx, ref)
+	var got daemon.EpisodeFinish
+	if err != nil || !found || obj.SemanticID != daemon.EpisodeFinishV1 || json.Unmarshal(obj.Payload, &got) != nil ||
+		!got.MatchesObserved(record) {
+		return "", fmt.Errorf("finish record at a mismatching head; inspect pull request %s", record.PR.URL)
+	}
+	return ref.String(), nil
+}
--- a/cmd/ailang-worldd/operator_finish_record_test.go
+++ b/cmd/ailang-worldd/operator_finish_record_test.go
@@ -54,6 +54,15 @@
 		t.Fatalf("the proof must be durable before POST: %v", err)
 	}
 
+	t.Run("cleanup-before-record", func(t *testing.T) {
+		dbBefore := finishRecordFixtureFiles(t, f.c.World, f.creds)
+		before, posts, reads := snapshot(), *p.recordPosts, log("reads")
+		err := f.env.cleanupFinish(ctx, f.c, f.h, f.src)
+		if !errors.Is(err, store.ErrOperatorMissing) || finishRecordFixtureFiles(t, f.c.World, f.creds) != dbBefore ||
+			snapshot() != before || *p.recordPosts != posts || log("reads") != reads {
+			t.Fatalf("cleanup preceded the observed record: %v", err)
+		}
+	})
 	for _, tc := range []struct {
 		name, reason string
 		edit         func(*http.Request, *daemon.FinishRequest)
@@ -112,6 +121,10 @@
 		if err != nil || got.RecordRef == "" || got.PR != j.PR || got.Pushed != j.Pushed {
 			t.Fatalf("record receipt was not observed: %+v %v", got, err)
 		}
-		noPost(t, store.ErrOperatorMissing)
+		before, posts := snapshot(), *p.recordPosts
+		if err := f.env.recordFinish(ctx, f.c, f.h, f.src); !errors.Is(err, store.ErrOperatorMissing) ||
+			snapshot() != before || *p.recordPosts != posts {
+			t.Fatalf("record replay changed evidence or posted: %v", err)
+		}
 	})
 }
--- a/cmd/ailang-worldd/operator_finish_remote_test.go
+++ b/cmd/ailang-worldd/operator_finish_remote_test.go
@@ -170,6 +170,8 @@
 		docs := string(readStartFixtureFile(t, "../../docs/QUICKSTART.md"))
 		fixture := "uncertain"
 		switch {
+		case strings.HasSuffix(suffix, "; worktree detached and pinned credentials revoked"):
+			fixture = "cleaned"
 		case strings.HasSuffix(suffix, "; finish recorded"):
 			fixture = "recorded"
 		case strings.HasPrefix(suffix, "PR approval expired"):
@@ -429,6 +431,10 @@
 	t.Run("pr/record-observed", func(t *testing.T) {
 		p.recordObserved(t, row, card, scope.ExpiresAt, turn, refs, pushes, log, snapshot)
 		status(t, "pull request "+url+"; finish recorded", url)
+	})
+	t.Run("pr/cleanup", func(t *testing.T) {
+		p.finishCleanupRows(t, row, turn, snapshot, log)
+		status(t, "pull request "+url+"; finish recorded; worktree detached and pinned credentials revoked", url)
 	})
 }
 
--- a/cmd/ailang-worldd/operator_finish_runner.go
+++ b/cmd/ailang-worldd/operator_finish_runner.go
@@ -397,12 +397,12 @@
 	}
 	if j.Commit.State == store.OperatorLocalCommitDone && expired {
 		fmt.Fprintln(out, "local commit", j.Commit.SHA, "retained; PR confirmation", row.V3ID, "expired before the push was admitted; the commit stays local and unpushed, and the World app does not offer a fresh finish review for a committed worktree yet")
-	} else if j.Commit.State == store.OperatorLocalCommitDone && row.State == "awaiting-pr-confirmation" && j.PushPhase == "observed" {
+	} else if j.Commit.State == store.OperatorLocalCommitDone && (row.State == "awaiting-pr-confirmation" || row.State == "succeeded") && j.PushPhase == "observed" {
 		href := ""
 		if repo, err := finishRepository(j.Pushed.Remote); err == nil {
 			href = j.PR.Href(repo)
 		}
-		fmt.Fprintln(out, j.RemoteStatus(row.V3ID, href, now, expiresAt))
+		fmt.Fprintln(out, j.RemoteStatus(row.V3ID, href, now, expiresAt, row.State == "succeeded"))
 	} else if j.Commit.State == store.OperatorLocalCommitDone && row.State == "awaiting-pr-confirmation" && j.Push != "" {
 		fmt.Fprintln(out, "local commit", j.Commit.SHA, "retained; PR confirmation", row.V3ID, "verified; the push is admitted until the card expires")
 	} else if j.Commit.State == store.OperatorLocalCommitDone && row.State == "awaiting-pr-confirmation" {
--- a/cmd/ailang-worldd/session.go
+++ b/cmd/ailang-worldd/session.go
@@ -591,11 +591,40 @@
 	if len(rows) == 0 {
 		return fmt.Errorf("refusing: episode %s has no session credential: %w", episode, errNoEpisodeCredential)
 	}
+	ids := make([]string, 0, len(rows))
 	for _, row := range rows {
-		if err := authority.Revoke(ctx, st, row.CredentialID); err != nil {
+		ids = append(ids, row.CredentialID)
+	}
+	return revokeSessionIDs(ctx, st, episode, ids, stdout, false)
+}
+
+func revokeSessionIDs(ctx context.Context, st *store.Credentials, episode string, ids []string, stdout io.Writer, verify bool) error {
+	if verify {
+		var present []string
+		for _, id := range ids {
+			row, found, err := st.ResolveSession(ctx, id)
+			if err != nil {
+				return err
+			}
+			if found {
+				if row.EpisodeID != episode {
+					return store.ErrOperatorConflict
+				}
+				present = append(present, id)
+			}
+		}
+		ids = present
+	}
+	for _, id := range ids {
+		if err := authority.Revoke(ctx, st, id); err != nil {
 			return err
 		}
-		fmt.Fprintf(stdout, "revoked session credential %s\n", row.CredentialID)
+		if verify {
+			if _, found, err := st.ResolveSession(ctx, id); err != nil || found {
+				return fmt.Errorf("%w: credential revocation unproven: %v", store.ErrOperatorConflict, err)
+			}
+		}
+		fmt.Fprintf(stdout, "revoked session credential %s\n", id)
 	}
 	return nil
 }
--- a/design_docs/sketches/operatoraction.ail
+++ b/design_docs/sketches/operatoraction.ail
@@ -196,7 +196,7 @@
   (("start", "succeeded", "failed"), false),
   (("start", "expired", "requested"), false),
   (("finish", "claimed", "running"), false),
-  (("finish", "awaiting-pr-confirmation", "succeeded"), false),
+  (("finish", "awaiting-pr-confirmation", "succeeded"), true),
   (("finish", "running", "succeeded"), false),
   (("launch", "requested", "confirmed"), false)
 ]
@@ -209,7 +209,7 @@
   (from == "running" && start && (to == "succeeded" || to == "failed" || to == "uncertain")) ||
   (from == "uncertain" && start && to == "failed") ||
   (finish && (from == "claimed" || from == "running") && to == "awaiting-pr-confirmation") ||
-  (finish && from == "awaiting-pr-confirmation" && to == "expired")
+  (finish && from == "awaiting-pr-confirmation" && (to == "expired" || to == "succeeded"))
 }
 
 -- One refusal per illegal transition, "" when the law allows it.
@@ -249,7 +249,7 @@
 export func countAllowed(kind: string) -> int ! {}
 tests [
   ("start", 13),
-  ("finish", 9),
+  ("finish", 10),
   ("launch", 0)
 ]
 {
@@ -347,30 +347,32 @@
 -- OperatorFinishJournal.RemoteStatus: the finish line after a verified push.
 export func finishRemoteLine(sha: string, ref: string, request: string, href: string,
                              prState: string, recorded: bool, prPending: bool, prIdSet: bool,
-                             now: int, expiresAt: int) -> string ! {}
+                             now: int, expiresAt: int, cleaned: bool) -> string ! {}
 tests [
-  (("abc", "refs/heads/world/ep", "vr-1", "https://github.com/o/r/pull/7", "OPEN", false, false, true, 5, 0),
+  (("abc", "refs/heads/world/ep", "vr-1", "https://github.com/o/r/pull/7", "OPEN", false, false, true, 5, 0, false),
    "local commit abc pushed to refs/heads/world/ep; PR confirmation vr-1 verified; pull request https://github.com/o/r/pull/7"),
-  (("abc", "r", "vr-1", "https://github.com/o/r/pull/7", "MERGED", true, false, true, 5, 0),
+  (("abc", "r", "vr-1", "https://github.com/o/r/pull/7", "MERGED", true, false, true, 5, 0, false),
    "local commit abc pushed to r; PR confirmation vr-1 verified; pull request https://github.com/o/r/pull/7 (merged); finish recorded"),
-  (("abc", "r", "vr-1", "u", "CLOSED", false, true, true, 5, 0),
+  (("abc", "r", "vr-1", "https://github.com/o/r/pull/7", "MERGED", true, false, true, 5, 0, true),
+   "local commit abc pushed to r; PR confirmation vr-1 verified; pull request https://github.com/o/r/pull/7 (merged); finish recorded; worktree detached and pinned credentials revoked"),
+  (("abc", "r", "vr-1", "u", "CLOSED", false, true, true, 5, 0, false),
    "local commit abc pushed to r; PR confirmation vr-1 verified; pull request u (closed)"),
-  (("abc", "r", "vr-1", "", "", false, true, false, 50, 10),
+  (("abc", "r", "vr-1", "", "", false, true, false, 50, 10, false),
    "local commit abc pushed to r; PR confirmation vr-1 verified; pull request dispatched; outcome unproven, checking GitHub without another create"),
-  (("abc", "r", "vr-1", "", "", false, false, false, 10, 10),
+  (("abc", "r", "vr-1", "", "", false, false, false, 10, 10, false),
    "local commit abc pushed to r; PR confirmation vr-1 verified; PR approval expired before dispatch; the commit and push are retained"),
-  (("abc", "r", "vr-1", "", "", false, false, false, 9, 10),
+  (("abc", "r", "vr-1", "", "", false, false, false, 9, 10, false),
    "local commit abc pushed to r; PR confirmation vr-1 verified; pull request pending"),
-  (("abc", "r", "vr-1", "", "", false, false, false, 99, 0),
+  (("abc", "r", "vr-1", "", "", false, false, false, 99, 0, false),
    "local commit abc pushed to r; PR confirmation vr-1 verified; pull request pending"),
-  (("abc", "r", "vr-1", "", "", false, false, true, 99, 10),
+  (("abc", "r", "vr-1", "", "", false, false, true, 99, 10, false),
    "local commit abc pushed to r; PR confirmation vr-1 verified; pull request pending")
 ]
 {
   let line = "local commit ${sha} pushed to ${ref}; PR confirmation ${request} verified; ";
   if href != "" then {
     let state = if prState == "CLOSED" then " (closed)" else if prState == "MERGED" then " (merged)" else "";
-    let rec = if recorded then "; finish recorded" else "";
+    let rec = if recorded then (if cleaned then "; finish recorded; worktree detached and pinned credentials revoked" else "; finish recorded") else "";
     "${line}pull request ${href}${state}${rec}"
   }
   else if prPending then "${line}pull request dispatched; outcome unproven, checking GitHub without another create"
--- a/docs/QUICKSTART.md
+++ b/docs/QUICKSTART.md
@@ -2300,6 +2300,18 @@
 <!-- operator-finish-pr-recorded-fixture -->
 ```text
 local commit COMMIT-SHA pushed to refs/heads/BRANCH; PR confirmation REQUEST-ID verified; pull request PR-URL; finish recorded
+```
+
+Once the runner has read back the record, it freezes the finished worktree and
+the episode's credential IDs. The card keeps its pull request link during
+cleanup. The runner detaches at the finished commit and verifies that each
+frozen credential is revoked. A conflicting HEAD keeps the action awaiting
+cleanup. A credential resumed after the runner froze the set remains active.
+After cleanup, the action state is `succeeded` and the card and `finish-status` show:
+
+<!-- operator-finish-pr-cleaned-fixture -->
+```text
+local commit COMMIT-SHA pushed to refs/heads/BRANCH; PR confirmation REQUEST-ID verified; pull request PR-URL; finish recorded; worktree detached and pinned credentials revoked
 ```
 
 If the branch already exists on the remote at another commit, the runner prints
--- a/host/daemon/surface_operator_read.go
+++ b/host/daemon/surface_operator_read.go
@@ -129,7 +129,7 @@
 		}
 	}
 	// S10d (judge-454 N1): an expired linked card keeps its commit and its status line.
-	if status.Href != "" && row.Kind == "finish" && (row.Owner != "" || row.State == "expired") {
+	if status.Href != "" && row.Kind == "finish" && (row.Owner != "" || row.State == "expired" || row.State == "succeeded") {
 		cas := store.OperatorCAS{ID: row.ID, Digest: [32]byte(row.Digest), Generation: row.Generation}
 		j, err := ro.ReadOperatorFinishJournal(ctx, cas)
 		if err != nil {
@@ -165,9 +165,9 @@
 			if row.State == "awaiting-pr-confirmation" && j.Push != "" {
 				status.Reason = "Local commit " + j.Commit.SHA + " retained; PR confirmation " + row.V3ID + " verified; the push is admitted until the card expires"
 			}
-			if row.State == "awaiting-pr-confirmation" && j.PushPhase == "observed" {
+			if (row.State == "awaiting-pr-confirmation" || row.State == "succeeded") && j.PushPhase == "observed" {
 				status.PRHref = j.PR.Href(githubOriginSlug(j.Pushed.Remote))
-				line := j.RemoteStatus(row.V3ID, status.PRHref, now, expiresAt)
+				line := j.RemoteStatus(row.V3ID, status.PRHref, now, expiresAt, row.State == "succeeded")
 				status.Reason = "L" + line[1:]
 			}
 			if expired {
--- a/host/store/credentials.go
+++ b/host/store/credentials.go
@@ -628,12 +628,26 @@
 		return nil, err
 	}
 	return listSessions(ctx, c.db, c.version, episodeID, limit)
+}
+
+// ListEpisodeSessions reads one exact episode's complete credential set at
+// the point cleanup freezes its targets. ListSessions retains its CLI cap.
+func (c *Credentials) ListEpisodeSessions(ctx context.Context, episodeID string) ([]SessionRow, error) {
+	if err := requireDeadline(ctx); err != nil {
+		return nil, err
+	}
+	if episodeID == "" {
+		return nil, ErrOperatorInput
+	}
+	return listSessions(ctx, c.db, c.version, episodeID, 0, true)
 }
 
 // listSessions is ListSessions at a schema version; LegacySessions reuses it
 // on a schema-4 world store, whose table has the five version-1 columns.
-func listSessions(ctx context.Context, db *sql.DB, version int, episodeID string, limit int) ([]SessionRow, error) {
-	if limit <= 0 || limit > MaxListSessions {
+func listSessions(ctx context.Context, db *sql.DB, version int, episodeID string, limit int, all ...bool) ([]SessionRow, error) {
+	if len(all) != 0 && all[0] {
+		limit = -1 // SQLite LIMIT -1 returns the complete set.
+	} else if limit <= 0 || limit > MaxListSessions {
 		limit = MaxListSessions
 	}
 	q := sessionColumns(version) + ` FROM session_credentials`
--- a/host/store/operator_finish_cleanup.go
+++ b/host/store/operator_finish_cleanup.go
@@ -0,0 +1,105 @@
+package store
+
+import (
+	"context"
+	"encoding/json"
+)
+
+const finishCleanupAction = `a.id=? AND a.digest=? AND a.generation=? AND a.owner=?
+	AND a.kind='finish' AND a.state='awaiting-pr-confirmation'
+	AND EXISTS (SELECT 1 FROM operator_action_steps r WHERE r.action_id=a.id AND r.owner=a.owner
+		AND r.kind='record' AND r.identity=? AND r.phase='observed' AND r.version=3 AND r.receipt=?)`
+
+// OperatorFinishCleanup freezes both local targets in one store write. A
+// reserved step's receipt must be NULL by schema, so targets is its own row.
+type OperatorFinishCleanup struct {
+	Worktree, Admin, Ref, SHA, Record string
+	Credentials                       []string
+}
+
+func (c *Credentials) NextOperatorFinishCleanup(ctx context.Context) (OperatorActionRow, error) {
+	if err := c.operatorAccess(ctx); err != nil {
+		return OperatorActionRow{}, err
+	}
+	return scanOperatorAction(c.db.QueryRowContext(ctx, `SELECT `+operatorColumns+` FROM operator_actions a
+		WHERE a.kind='finish' AND a.state='awaiting-pr-confirmation'
+		AND EXISTS (SELECT 1 FROM operator_action_steps r WHERE r.action_id=a.id AND r.owner=a.owner
+			AND r.kind='record' AND r.phase='observed' AND r.version=3)
+		ORDER BY a.created_at,a.id LIMIT 1`))
+}
+
+func (c *Credentials) ReserveOperatorFinishCleanup(ctx context.Context, record OperatorStepKey,
+	evidence []byte, targets OperatorFinishCleanup, now int64) error {
+	if err := c.operatorAccess(ctx); err != nil {
+		return err
+	}
+	raw, err := json.Marshal(targets)
+	if err != nil {
+		return err
+	}
+	result, err := c.db.ExecContext(ctx, `INSERT INTO operator_action_steps
+		(kind,identity,action_id,phase,version,owner,created_at,receipt)
+		SELECT 'cleanup',a.id||':'||s.target,a.id,s.phase,1,a.owner,?,s.receipt
+		FROM operator_actions a CROSS JOIN
+			(SELECT 'targets' AS target,'observed' AS phase,? AS receipt
+			UNION ALL SELECT 'detach','reserved',NULL
+			UNION ALL SELECT 'revoke','reserved',NULL) s
+		WHERE `+finishCleanupAction, now, raw, record.Action.ID, record.Action.Digest[:],
+		record.Action.Generation, record.Owner, record.Identity, evidence)
+	if err != nil {
+		return err
+	}
+	n, err := result.RowsAffected()
+	if err != nil {
+		return err
+	}
+	if n != 3 {
+		return ErrOperatorConflict
+	}
+	return nil
+}
+
+// AdvanceOperatorFinishCleanup uses reserved v1, dispatched (reserved v2),
+// and observed v3. Only the observed step carries the exact frozen bytes.
+func (c *Credentials) AdvanceOperatorFinishCleanup(ctx context.Context, record OperatorStepKey, evidence, targets []byte,
+	name string, current int64) error {
+	if err := c.operatorAccess(ctx); err != nil {
+		return err
+	}
+	if (name != "detach" && name != "revoke") || (current != 1 && current != 2) {
+		return ErrOperatorInput
+	}
+	result, err := c.db.ExecContext(ctx, `UPDATE operator_action_steps SET version=version+1,
+		phase=CASE WHEN version=2 THEN 'observed' ELSE 'reserved' END,
+		receipt=CASE WHEN version=2 THEN ? ELSE NULL END
+		WHERE action_id=? AND kind='cleanup' AND identity=? AND owner=? AND phase='reserved' AND version=?
+		AND EXISTS (SELECT 1 FROM operator_actions a JOIN operator_action_steps t
+			ON t.action_id=a.id AND t.kind='cleanup' AND t.identity=a.id||':targets' AND t.owner=a.owner
+			AND t.phase='observed' AND t.version=1 AND t.receipt=?
+			WHERE `+finishCleanupAction+`
+			AND (?='detach' OR EXISTS (SELECT 1 FROM operator_action_steps d WHERE d.action_id=a.id
+				AND d.kind='cleanup' AND d.identity=a.id||':detach' AND d.owner=a.owner
+				AND d.phase='observed' AND d.version=3 AND d.receipt=t.receipt)))`,
+		targets, record.Action.ID, record.Action.ID+":"+name, record.Owner, current, targets,
+		record.Action.ID, record.Action.Digest[:], record.Action.Generation, record.Owner, record.Identity, evidence, name)
+	return operatorChangedOne(result, err)
+}
+
+func (c *Credentials) CompleteOperatorFinishCleanup(ctx context.Context, record OperatorStepKey,
+	evidence, targets []byte, now int64) error {
+	if err := c.operatorAccess(ctx); err != nil {
+		return err
+	}
+	// Keep the action kind and state literal here for the lifecycle drift test.
+	result, err := c.db.ExecContext(ctx, `UPDATE operator_actions SET state='succeeded',owner=NULL,terminal_at=?
+		WHERE id=? AND digest=? AND generation=? AND owner=? AND kind='finish' AND state='awaiting-pr-confirmation'
+		AND EXISTS (SELECT 1 FROM operator_action_steps r WHERE r.action_id=operator_actions.id
+			AND r.owner=operator_actions.owner AND r.kind='record' AND r.identity=?
+			AND r.phase='observed' AND r.version=3 AND r.receipt=?)
+		AND 2=(SELECT count(*) FROM operator_action_steps s WHERE s.action_id=operator_actions.id
+			AND s.owner=operator_actions.owner AND s.kind='cleanup' AND s.identity IN
+			(operator_actions.id||':detach',operator_actions.id||':revoke')
+			AND s.phase='observed' AND s.version=3 AND s.receipt=?)`,
+		now, record.Action.ID, record.Action.Digest[:], record.Action.Generation, record.Owner, record.Identity, evidence, targets)
+	return operatorChangedOne(result, err)
+}
--- a/host/store/operator_finish_cleanup_test.go
+++ b/host/store/operator_finish_cleanup_test.go
@@ -0,0 +1,92 @@
+package store
+
+import (
+	"encoding/json"
+	"errors"
+	"testing"
+
+	"github.com/sunholo-data/ailang-world/host/hashref"
+)
+
+func TestOperatorFinishCleanupCAS(t *testing.T) {
+	ctx := testCtx(t)
+	c, cas, card := cardFixture(t)
+	now := card.ExpiresAt + 1
+	if err := c.LinkOperatorFinishCard(ctx, cas, "runner", card, card.CreatedAt); err != nil {
+		t.Fatal(err)
+	}
+	cas.Generation++
+	key := OperatorStepKey{Action: cas, Owner: "runner", Kind: "record", Identity: card.Request + "@" + vrDecision}
+	receipt := OperatorFinishRecordReceipt{Dispatch: OperatorFinishDispatch{Action: cas.ID}}
+	raw, err := json.Marshal(receipt)
+	if err != nil {
+		t.Fatal(err)
+	}
+	if err := c.AdvanceOperatorFinishRecord(ctx, key, receipt, nil, now); err != nil {
+		t.Fatal(err)
+	}
+	target := OperatorFinishCleanup{Record: hashref.SumSHA256([]byte("observed finish fixture")).String()}
+	refuse := func(t *testing.T, op func() error) {
+		t.Helper()
+		before := cardState(t, c)
+		if err := op(); !errors.Is(err, ErrOperatorConflict) || cardState(t, c) != before {
+			t.Fatalf("cleanup CAS crossed its fence: %v", err)
+		}
+	}
+	t.Run("unobserved-record", func(t *testing.T) {
+		refuse(t, func() error { return c.ReserveOperatorFinishCleanup(ctx, key, raw, target, now) })
+	})
+	receipt.Ref = target.Record
+	if err := c.AdvanceOperatorFinishRecord(ctx, key, receipt, raw, now); err != nil {
+		t.Fatal(err)
+	}
+	step, err := c.OperatorStep(ctx, key)
+	if err != nil {
+		t.Fatal(err)
+	}
+	if err := c.ReserveOperatorFinishCleanup(ctx, key, step.Receipt, target, now); err != nil {
+		t.Fatal(err)
+	}
+	pinned, err := c.OperatorStep(ctx, OperatorStepKey{Action: cas, Kind: "cleanup", Identity: cas.ID + ":targets"})
+	if err != nil {
+		t.Fatal(err)
+	}
+	advance := func(name string, v int64) error {
+		return c.AdvanceOperatorFinishCleanup(ctx, key, step.Receipt, pinned.Receipt, name, v)
+	}
+	complete := func() error { return c.CompleteOperatorFinishCleanup(ctx, key, step.Receipt, pinned.Receipt, now) }
+	t.Run("revoke-before-detach", func(t *testing.T) {
+		refuse(t, func() error { return advance("revoke", 1) })
+	})
+	t.Run("stale-record", func(t *testing.T) {
+		padded := append(append([]byte(nil), step.Receipt...), '\n')
+		refuse(t, func() error { return c.AdvanceOperatorFinishCleanup(ctx, key, padded, pinned.Receipt, "detach", 1) })
+	})
+	t.Run("stale-target", func(t *testing.T) {
+		padded := append(append([]byte(nil), pinned.Receipt...), '\n')
+		refuse(t, func() error { return c.AdvanceOperatorFinishCleanup(ctx, key, step.Receipt, padded, "detach", 1) })
+	})
+	for _, version := range []int64{1, 2} {
+		if err := advance("detach", version); err != nil {
+			t.Fatal(err)
+		}
+	}
+	t.Run("premature-success", func(t *testing.T) { refuse(t, complete) })
+	for _, version := range []int64{1, 2} {
+		if err := advance("revoke", version); err != nil {
+			t.Fatal(err)
+		}
+	}
+	t.Run("terminal-stale-record", func(t *testing.T) {
+		padded := append(append([]byte(nil), step.Receipt...), '\n')
+		refuse(t, func() error { return c.CompleteOperatorFinishCleanup(ctx, key, padded, pinned.Receipt, now) })
+	})
+	if err := complete(); err != nil {
+		t.Fatal(err)
+	}
+	got, err := c.OperatorAction(ctx, cas.ID, now)
+	if err != nil || got.State != "succeeded" || got.Owner != "" || got.TerminalAt != now {
+		t.Fatalf("complete cleanup: %+v %v", got, err)
+	}
+	t.Run("repeat-terminal", func(t *testing.T) { refuse(t, complete) })
+}
--- a/host/store/operator_finish_remote.go
+++ b/host/store/operator_finish_remote.go
@@ -101,7 +101,7 @@
 
 // RemoteStatus projects the durable result shared by the CLI and action card.
 // The caller supplies the pinned repository's validated PR URL if observed.
-func (j OperatorFinishJournal) RemoteStatus(request, href string, now, expiresAt int64) string {
+func (j OperatorFinishJournal) RemoteStatus(request, href string, now, expiresAt int64, cleaned bool) string {
 	line := fmt.Sprintf("local commit %s pushed to %s; PR confirmation %s verified; ", j.Commit.SHA, j.Pushed.Ref, request)
 	switch {
 	case href != "":
@@ -114,6 +114,9 @@
 		}
 		if j.RecordRef != "" {
 			line += "; finish recorded"
+			if cleaned {
+				line += "; worktree detached and pinned credentials revoked"
+			}
 		}
 		return line
 	case j.PRPending:
--- a/host/store/operatorderive_drift_test.go
+++ b/host/store/operatorderive_drift_test.go
@@ -102,17 +102,17 @@
 		},
 		"finishRemoteLine": func(tb testing.TB, a []any) any {
 			j := OperatorFinishJournal{Commit: OperatorFinishLocalCommit{SHA: sketchtest.Str(tb, a, 0)},
-				Pushed: OperatorFinishPushed{Ref: sketchtest.Str(tb, a, 1)},
-				PR:     OperatorFinishPR{State: sketchtest.Str(tb, a, 4), ID: pick(sketchtest.Bool(tb, a, 7), "PR_id", "")},
+				Pushed:    OperatorFinishPushed{Ref: sketchtest.Str(tb, a, 1)},
+				PR:        OperatorFinishPR{State: sketchtest.Str(tb, a, 4), ID: pick(sketchtest.Bool(tb, a, 7), "PR_id", "")},
 				RecordRef: pick(sketchtest.Bool(tb, a, 5), "sha256:rec", ""), PRPending: sketchtest.Bool(tb, a, 6)}
-			return j.RemoteStatus(sketchtest.Str(tb, a, 2), sketchtest.Str(tb, a, 3), sketchtest.Int(tb, a, 8), sketchtest.Int(tb, a, 9))
+			return j.RemoteStatus(sketchtest.Str(tb, a, 2), sketchtest.Str(tb, a, 3), sketchtest.Int(tb, a, 8), sketchtest.Int(tb, a, 9), sketchtest.Bool(tb, a, 10))
 		},
 		"finishPRNumber": func(tb testing.TB, a []any) any {
 			return int64(OperatorFinishPRNumber(sketchtest.Str(tb, a, 0), sketchtest.Str(tb, a, 1)))
 		},
 		"mintResolution": func(tb testing.TB, a []any) any {
 			in := OperatorMintInput{Attempt: OperatorMintAttempt{Catalogue: sketchtest.Int(tb, a, 0)},
-				Profile: approval.ProfileRef{Digest: sketchtest.Str(tb, a, 2), Project: sketchtest.Str(tb, a, 3)},
+				Profile:   approval.ProfileRef{Digest: sketchtest.Str(tb, a, 2), Project: sketchtest.Str(tb, a, 3)},
 				TokenPath: sketchtest.Str(tb, a, 4), Start: EpisodeStart{Episode: "ep-1", StartedAt: "2026-11-30T10:00:00Z"}}
 			if err := json.Unmarshal([]byte(sketchtest.Str(tb, a, 1)), &in.Grants); err != nil {
 				tb.Fatalf("grants %q: %v", sketchtest.Str(tb, a, 1), err)
--- a/scripts/verify_ail.sh
+++ b/scripts/verify_ail.sh
@@ -628,7 +628,7 @@
     "countAllowed": 3,
     # row 275 follow-up B: the operator derivations
     "runnerAvailable": 11, "launchProcessStatus": 7, "startReviewFound": 6, "finishReviewFound": 7,
-    "finishRemoteLine": 8, "finishPRNumber": 12, "mintResolution": 3, "startActionShape": 2,
+    "finishRemoteLine": 9, "finishPRNumber": 12, "mintResolution": 3, "startActionShape": 2,
     "finishActionShape": 2,
 }
 required = {"%s_test_%d" % (f, i) for f, n in OPERATORACTION_TESTS.items() for i in range(1, n + 1)}
````

