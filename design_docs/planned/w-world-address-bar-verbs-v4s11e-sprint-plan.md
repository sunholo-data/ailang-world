# Sprint S11e — row 243, address-bar verbs V4

## 0. Scope and outcome

**Outcome A, with the controller's outside gates pending.** M1 adds judge-461's behavioural witnesses with an empty production diff. M2 first tests the complete freeze at 501 credentials, then delivers carry 4 through the CLI, daemon card and AILANG derivation. S11f starts at carry 5. The ratified V4 r1 design remains the source of authority.

## 1. Measurements

### 1.1 Base and provenance

| Input | Value |
|---|---|
| Worktree and branch | `/Users/voightkampff/.ailang-slots/ailang-world/world/exec-1`, `sprint/world-iter462-row243-v4s11e` |
| Verified base | `9ce168900d177209a583cbb14cf249f76f50fc21`, the docs-only iteration-461 record and refreshed mission views above the S11d merge `21e9bb6a` |
| Lane | Planner and executor `codex:gpt-6.2-sol`. Resolver `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin` |
| Scope sources | S11d §8 in order, judge-461 PASS 84/100 and its named survivors, and `design_docs/world-mission-log.md:2341–2343` |
| Design | `design_docs/planned/w-world-address-bar-verbs-v4.md` r1, reviewed PROCEED 3/3. §§2.2, 3.1–3.3, 4.3 steps 5–7, 5.4, 6–8, 10–11 and W17/W21/W28 supply the boundaries |
| Historical evidence | Judge-460 S11c record/terminal reuse pins, judge-456 exit carries, and judge-461 exact specs in `$HOME/.ailang/state/world-iter461/judge` are read-only inputs |

The measurement roots were exported with read-only `git archive 9ce16890…`. `S=$HOME/.ailang/state/world-iter462/plan-scratch` holds `rt-base`, `st-M1`, `st-M2`, the gate scripts, and all planner rehearsal logs. The controller owns the worktree commits, `base/`, `baseline.*.done`, `snap/` and `ctl-*`.

### 1.2 Size and cut

| Cumulative stage | Scope files | Added | Deleted | Scope total | Increment | Product unfiltered | Sketch +/− | Full unfiltered including both plan files |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| M1 | 3 | 529 | 0 | 529 | 529 | 529 | +0/−0 | 5015 |
| M2 | 13 | 756 | 24 | 780 | 251 | 784 | +17/−0 | 5270 |

The controller's commit-time measure is `git diff -M --numstat 9ce168900d177209a583cbb14cf249f76f50fc21 HEAD -- cmd host docs app design_docs/sketches`, followed by the same command without the path filter. The archive-equivalent measurement used rename detection and found zero renamed or removed files. Scoped cap is 1,400 changed lines. The inventory and pin changes are included in the unfiltered product total.

````text numstat-M1
427	0	cmd/ailang-worldd/operator_finish_cleanup_fences_test.go
66	0	cmd/ailang-worldd/session_finish_revoke_test.go
36	0	host/store/operator_finish_cleanup_test.go
NUMSTAT_TOTAL 529 0 529
````

````text numstat-M2
94	0	cmd/ailang-worldd/operator_finish_cleanup_credentials_test.go
427	0	cmd/ailang-worldd/operator_finish_cleanup_fences_test.go
59	20	cmd/ailang-worldd/operator_finish_push_test.go
2	1	cmd/ailang-worldd/operator_finish_route_test.go
1	1	cmd/ailang-worldd/operator_finish_runner.go
66	0	cmd/ailang-worldd/session_finish_revoke_test.go
1	1	design_docs/semantic-laws.json
17	0	design_docs/sketches/operatoraction.ail
10	0	docs/QUICKSTART.md
2	1	host/daemon/surface_operator_read.go
36	0	host/store/operator_finish_cleanup_test.go
9	0	host/store/operator_finish_push.go
24	0	host/store/operator_finish_push_status_test.go
9	1	host/store/operatorderive_drift_test.go
1	1	scripts/verify_ail.sh
NUMSTAT_TOTAL 758 26 784
````

M1 stays first under either outcome. If the outside gate forces a cut, the controller returns the ledger for re-planning. Cut carry 4 before the freeze witness, then cut the freeze only if required. M1 stays intact. The first unoptimized combined runner sample took a minimum of 13.11 s at load 15–17, above 12 s, and was replaced by the scoped fixture and file witnesses measured below. The listener-inclusive release budget is still pending. M3 carries expiry and definitive rejection to S11f without requiring the controller to drop an acceptance gate. Their measured source and fixture surfaces are in §8.

### 1.3 Baseline, race budgets and timings

| Baseline leg | Time on this rig | Pristine fail set |
|---|---:|---|
| `cmd-plain` | 356 s | 11 real-binary CLI e2e reds, exact names in `base/cmd-plain.fails` |
| `daemon-plain`, `daemon-race` | 370 s, 658 s | 3 and 3, exact names in `base/daemon-plain.fails` and `base/daemon-race.fails` |
| `store-plain`, `store-race` | 16 s, 57 s | 0 and 0 |
| `verifygate-plain`, `broker-plain`, `lawratchet-plain` | 241 s, 293 s, 2 s | 0, 0, 0 |
| `cmd-race` | controller outside | This controller baseline did not run it. `outside.sh whole` measures it on `rt-base` with the same `-skip` as the stage |

Both `baseline.A.done` and `baseline.B.done` say `ALL_DONE` for `9ce168900d177209a583cbb14cf249f76f50fc21`. Iteration 461's base sets at `452705ea` are a secondary reference. These and current baseline sets are observations. Current `base/legs.txt` reports zero timeouts for the recorded legs. Known real-binary and load-sensitive failures belong to their baseline, with no code changes to those rows.

Merge run 46457998662 measured 618.803 s for cmd and 622.945 s for daemon. `scripts/verify_go.sh:162` sets 900 s per package. Increment limits are 12 s cmd and 10 s daemon. The outside controller uses the minimum of three paired readings, printing all readings and `uptime`. The sandbox-safe totals are upper bounds for the new test-only work because the store reading includes the existing cleanup CAS test. Per-subtest readings are in the race logs.

| Stage | Reading | Package | Uptime | Test seconds | Total |
| --- | --- | --- | --- | --- | --- |
| M1 | 1 | cmd/ailang-worldd | 18:41  4 users, load averages: 24.91 22.86 16.44 | `TestOperatorFinishCleanupFences` 4.46 s, `TestFinishRevokeSessionIDs` 0.32 s | 4.78 s |
| M1 | 1 | host/store | 18:41  4 users, load averages: 25.89 23.22 16.71 | `TestOperatorFinishCleanupCAS` 0.51 s | 0.51 s |
| M1 | 2 | cmd/ailang-worldd | 18:41  4 users, load averages: 25.55 23.23 16.79 | `TestOperatorFinishCleanupFences` 5.01 s, `TestFinishRevokeSessionIDs` 0.22 s | 5.23 s |
| M1 | 2 | host/store | 18:41  4 users, load averages: 25.23 23.24 16.87 | `TestOperatorFinishCleanupCAS` 0.68 s | 0.68 s |
| M1 | 3 | cmd/ailang-worldd | 18:41  4 users, load averages: 25.23 23.24 16.87 | `TestOperatorFinishCleanupFences` 4.68 s, `TestFinishRevokeSessionIDs` 0.53 s | 5.21 s |
| M1 | 3 | host/store | 18:42  4 users, load averages: 25.47 23.35 16.98 | `TestOperatorFinishCleanupCAS` 0.46 s | 0.46 s |
| M2 | 1 | cmd/ailang-worldd | 18:42  4 users, load averages: 25.83 23.46 17.06 | `TestOperatorFinishCleanupCredentialFreeze` 3.32 s, `TestOperatorFinishCleanupFences` 1.64 s, `TestFinishRevokeSessionIDs` 0.12 s | 5.08 s |
| M2 | 1 | host/store | 18:42  4 users, load averages: 22.77 22.99 17.08 | `TestOperatorFinishCleanupCAS` 0.22 s, `TestOperatorFinishPushStatus` 0.00 s | 0.22 s |
| M2 | 2 | cmd/ailang-worldd | 18:42  4 users, load averages: 21.34 22.69 17.01 | `TestOperatorFinishCleanupCredentialFreeze` 2.79 s, `TestOperatorFinishCleanupFences` 1.64 s, `TestFinishRevokeSessionIDs` 0.11 s | 4.54 s |
| M2 | 2 | host/store | 18:42  4 users, load averages: 20.03 22.40 16.94 | `TestOperatorFinishCleanupCAS` 0.18 s, `TestOperatorFinishPushStatus` 0.00 s | 0.18 s |
| M2 | 3 | cmd/ailang-worldd | 18:42  4 users, load averages: 19.31 22.21 16.90 | `TestOperatorFinishCleanupCredentialFreeze` 3.45 s, `TestOperatorFinishCleanupFences` 1.91 s, `TestFinishRevokeSessionIDs` 0.11 s | 5.47 s |
| M2 | 3 | host/store | 18:42  4 users, load averages: 18.32 21.95 16.84 | `TestOperatorFinishCleanupCAS` 0.22 s, `TestOperatorFinishPushStatus` 0.00 s | 0.22 s |

| New exact subtest | M1 race seconds, 1/2/3 | M2 race seconds, 1/2/3 |
| --- | --- | --- |
| `TestFinishRevokeSessionIDs/absent-id-never-written` | 0.03 / 0.01 / 0.07 | 0.02 / 0.02 / 0.01 |
| `TestFinishRevokeSessionIDs/readback-error` | 0.09 / 0.07 / 0.32 | 0.04 / 0.04 / 0.05 |
| `TestOperatorFinishCleanupCAS/advance-wrong-step-owner` | 0.06 / 0.02 / 0.01 | 0.01 / 0.01 / 0.01 |
| `TestOperatorFinishCleanupCAS/next-oldest` | 0.05 / 0.09 / 0.03 | 0.03 / 0.03 / 0.04 |
| `TestOperatorFinishCleanupCAS/partial-reserve-count` | 0.04 / 0.17 / 0.09 | 0.02 / 0.01 / 0.02 |
| `TestOperatorFinishCleanupFences/commit-push-mismatch` | 0.05 / 0.07 / 0.08 | 0.11 / 0.06 / 0.08 |
| `TestOperatorFinishCleanupFences/config-digest-mismatch` | 0.73 / 1.48 / 0.20 | 0.23 / 0.17 / 0.20 |
| `TestOperatorFinishCleanupFences/detach-compares-old-sha` | 0.07 / 0.10 / 0.03 | 0.02 / 0.02 / 0.03 |
| `TestOperatorFinishCleanupFences/detach-observed-reattached` | 0.34 / 0.20 / 0.37 | 0.10 / 0.09 / 0.08 |
| `TestOperatorFinishCleanupFences/detach-owner` | 0.27 / 0.32 / 0.50 | 0.08 / 0.10 / 0.13 |
| `TestOperatorFinishCleanupFences/manifest-ref-mismatch` | 0.12 / 0.09 / 0.14 | 0.05 / 0.05 / 0.05 |
| `TestOperatorFinishCleanupFences/record-ref-changed-between-reads` | 0.09 / 0.13 / 0.06 | 0.04 / 0.04 / 0.05 |
| `TestOperatorFinishCleanupFences/reserved-version` | 0.28 / 0.26 / 0.18 | 0.09 / 0.12 / 0.12 |
| `TestOperatorFinishCleanupFences/start-base-mismatch` | 0.13 / 0.16 / 0.21 | 0.06 / 0.07 / 0.05 |
| `TestOperatorFinishCleanupFences/targets-version` | 0.17 / 0.35 / 0.35 | 0.11 / 0.09 / 0.09 |
| `TestOperatorFinishCleanupFences/writer-owner-recheck` | 0.14 / 0.18 / 0.58 | 0.09 / 0.12 / 0.14 |
| `TestOperatorFinishPushStatus/admitted` | — | 0.00 / 0.00 / 0.00 |
| `TestOperatorFinishPushStatus/dispatched` | — | 0.00 / 0.00 / 0.00 |
| `TestOperatorFinishPushStatus/observed-phase` | — | 0.00 / 0.00 / 0.00 |

````text store-race-pairs
STORE_LOAD 1 rt-base TMPDIR_LENGTH=58 18:44  4 users, load averages: 22.47 23.18 17.87
STORE_LOAD 1 st-M2 TMPDIR_LENGTH=58 18:44  4 users, load averages: 20.18 22.67 17.74
STORE_DELTA 1 0.01s base 0.15s stage 0.16s
STORE_LOAD 2 rt-base TMPDIR_LENGTH=58 18:44  4 users, load averages: 20.18 22.67 17.74
STORE_LOAD 2 st-M2 TMPDIR_LENGTH=58 18:44  4 users, load averages: 20.72 22.74 17.80
STORE_DELTA 2 0.55s base 0.15s stage 0.70s
STORE_LOAD 3 rt-base TMPDIR_LENGTH=58 18:44  4 users, load averages: 20.18 22.59 17.78
STORE_LOAD 3 st-M2 TMPDIR_LENGTH=58 18:44  4 users, load averages: 24.73 23.50 18.12
STORE_DELTA 3 0.02s base 0.18s stage 0.20s
````

The M2 cmd minimum is **4.54 s** before the outside route comparison. The two new M1 cmd test functions and the M2 freeze function use the real runner/store seam with a synthetic event clock and `activationTestBudget` (three minutes for asynchronous safety). Their sticky-parent `-race` test budget is independent of the session CLI and `runnerTick`. `TestSessionRevokeByEpisode` is an inherited regression, never required as a setup or expected mutant failure. The write tests use an explicit store handle and no one-second budget. Only `TestOperatorFinishRouteWorker/push/dispatched-unproven` changes route assertions or adds route work. Its listener-inclusive `-race` delta is **PENDING-OUTSIDE** through §4. There are zero new daemon tests. Its focused measure replays `TestOperatorFinishLinkedCard` for existing projection cost.

### 1.4 Production callers

Counts are caller lines in non-test Go with declarations and comments excluded. The same regex inventory as S11d §1.4 is retained, and `PushStatus` is added.

| Site | Pattern | Base | M1 | M2 |
|---|---|---:|---:|---:|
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
| `finish-detach` | `finishDetach\(` | 3 | 3 | 3 |
| `finish-revoke` | `revoke\(\)` | 2 | 2 | 2 |
| `finish-revoke-seam` | `finishRevoke\(` | 2 | 2 | 2 |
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
| `live-runner` | `liveRunner\(` | 12 | 12 | 12 |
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
| `shared-revoke-loop` | `revokeSessionIDs\(` | 2 | 2 | 2 |
| `authority-revoke` | `authority\.Revoke\(` | 3 | 3 | 3 |
| `cleanup-readback` | `readOperatorFinishRecord\(` | 3 | 3 | 3 |
| `cleanup-runner` | `\.cleanupFinish\(` | 1 | 1 | 1 |
| `cleanup-select` | `\.NextOperatorFinishCleanup\(` | 1 | 1 | 1 |
| `cleanup-freeze` | `\.ReserveOperatorFinishCleanup\(` | 1 | 1 | 1 |
| `cleanup-advance` | `\.AdvanceOperatorFinishCleanup\(` | 1 | 1 | 1 |
| `cleanup-terminal` | `\.CompleteOperatorFinishCleanup\(` | 1 | 1 | 1 |
| `cleanup-sessions` | `\.ListEpisodeSessions\(` | 1 | 1 | 1 |
| `cleanup-head` | `finishCleanupHead\(` | 2 | 2 | 2 |
| `cleanup-state-site` | `UPDATE operator_actions SET state='succeeded',owner=NULL` | 1 | 1 | 1 |
| `push-status` | `\.PushStatus\(` | 0 | 0 | 2 |

The positive control enumerates each synthetic `PutVerbRequest`, `record-observed`, and `PushStatus` call once. Production bytes changed in zero files in M1 and three Go files in M2. The production-hook control counts one synthetic hook and zero new production hooks. The direct subprocess/context-root inventory is byte-identical at 86 sites. The isolated run wrapper count is 4 throughout. Reserve, advance and completion each keep the one runner writer. There are zero new local writes and zero new registry writes.

### 1.5 Decisions and premises, settled first

**Credential enumeration.** The directive's cited capped call exists at `cmd/ailang-worldd/episode_finish_operator.go:123` in the pre-finish session selection. The cleanup freeze uses `ro.ListEpisodeSessions(ctx, row.Episode)` at `cmd/ailang-worldd/operator_finish_cleanup.go:103`. The cap constant is actually on `host/store/credentials.go:619`, and `:635–664` implement one exact-episode query with SQLite `LIMIT -1`. `ListSessions` accepts a limit with no offset or cursor. The current complete API is smaller than adding paging or a refusal. The 1.67 s plain-run witness on the base archive with the test files added reached `succeeded` and revoked the complete 501-ID freeze. The ordinary limited query returned 500. Both the judge's exact `LIMIT -1` mutation and a replay of the directive's capped call at the actual freeze are killed at that 501-ID check. The 501 inserts use real migrated credentials, one through `MintSessionWithStart`, the remainder through `MintSession` over a single store writer. They use each API's transaction because the store exposes no batch mint.

**Resume semantics.** V4 §3.3 `design_docs/planned/w-world-address-bar-verbs-v4.md:117` says “Retry cleanup only for that pinned worktree and credential set. Resumed credentials added later require a separate operation.” §4.3 steps 5 and 6 at `:148–149` require the PR URL, record and cleanup status and the exact record and credential read-back. The action may reach `succeeded` with a later resumed credential outside its frozen set. The test mints it through `authority.MintResumed` after the other rows expire on the injected clock and resolves it after terminal success. A foreign episode credential is also still present.

**State, schema and authority.** Credentials `user_version` remains 11 (`host/store/credentials.go:52`). Schema 10 at `host/store/operator_schema.sql:3–29,48–61` already admits the states, step versions, NULL reserved receipts and observed BLOBs this plan witnesses. The existing cleanup target/v1, detached and revoke reserved/v1, dispatched/v2 and observed/v3 receipts stay intact. Carry 4 is a projection of the existing push v2 row. There are zero new steps, receipts, state-update sites, allowed transitions, migrations or upgrade/restart requirements. M1 adds real refusal witnesses and changes no operator output or golden or asset bytes.

**AILANG law.** M1 changes no sketch line. M2 inserts exactly 17 lines at base `design_docs/sketches/operatoraction.ail:347`, final stage `:347–363`, for `finishPushLine` and its three named examples. The existing `finishRemoteLine` after verified push and its cleaned suffix are byte-identical. `isState`, `isTerminal`, `isOwned`, `refusal`, `allowed` and `countAllowed` are byte-identical, with 10 finish transitions. `host/store/operatorderive_drift_test.go` binds `OperatorFinishJournal.PushStatus`, `design_docs/semantic-laws.json:27` inventories it, and `scripts/verify_ail.sh:631` adds its three identities without changing the other pins. The pinned `$HOME/.pinned-ailang/v0.64.1/ailang prompt` was read before the edit and preserved at `$S/rt-prompt/prompt.txt`. See §6 for the verified bodies, drift and ratchet.

**Read-back fault.** A closed credentials handle fails the initial `ResolveSession`. A read-only handle with a present ID fails at the DELETE (`host/store/credentials.go:600–615`), before read-back. Unlinking a SQLite file under an open connection gives OS/SQLite-dependent behavior. `TestFinishRevokeSessionIDs/readback-error` uses a real disposable DELETE trigger that makes the DELETE return success without deleting a row, then drives the existing deadline requirement of the second `ResolveSession` (`host/store/credentials.go:561–566`, `host/store/store.go:250–257`). The test-only context injects the missing-bound error at that synchronous read. The production read-back branch wraps it as `store.ErrOperatorConflict` at `cmd/ailang-worldd/session.go:623–624`. The fault introduces zero production fields, seams or clock sleeps. The absent-ID row separately proves the filter avoids a write on a read-only store.

**Status and test scope.** The admitted/dispatched refusal fixture and the old status exist at base `cmd/ailang-worldd/operator_finish_push_test.go:116–180`, with separate projections at `cmd/ailang-worldd/operator_finish_runner.go:407` and `host/daemon/surface_operator_read.go:166`. The existing AILANG status law at base `design_docs/sketches/operatoraction.ail:347–380` starts after a verified push and did not specify either version of the pre-observation line. The new law binds both pre-observation versions. The base guide at `docs/QUICKSTART.md:2244–2256` has the admitted and pushed examples. Carry 4 adds the missing intervening example. No world or credential writes are needed for a status read.

## 2. Milestones and gates

| Milestone | Product slice | Evidence |
|---|---|---|
| M1 | Test-only judge-461 carries | Exact single mutants at native cmd/store rows. The strong premature terminal mutant dies at the one-receipt row and lives with only that assertion removed. Every new refusal compares available durable evidence. |
| M2 | First the 501-ID freeze and resume regression, then carry 4 | Exact pure push status rows, both route projections with real mux, printed QUICKSTART output, both drift tests, law inventory, ratchet and compiler pin. |
| S11f | Carry 5, definitive rejection, then remaining carries | §8 records sizes, state semantics and prerequisites in scope order. |

## 3. Operator output

An admitted v1 push keeps the existing CLI line. Before S11e the same line was shown for a dispatched v2 push. After M2 the v2 line acknowledges durable dispatch and the read-only check. The action card capitalizes the initial Local and otherwise uses the same text.

````text status-before
local commit COMMIT-SHA retained; PR confirmation REQUEST-ID verified; the push is admitted until the card expires
````

````text status-after
local commit COMMIT-SHA retained; PR confirmation REQUEST-ID verified; push dispatched; outcome unproven, checking the remote without another push
````

The operator runs `ailang-worldd service runner finish-status ACTION-ID`. `TestOperatorFinishRouteWorker/push/dispatched-unproven` reads the literal QUICKSTART command and example, substitutes only the documented fixture IDs, and drives the service runner dispatcher. It sees the exact daemon JSON reason at the expiry boundary and verifies the existing uncertain refusal at the prior fresh clock. The fresh push still never retries the dispatch. No cap-refusal message or other operator line is added.

## 4. Acceptance, timing and fail sets

The following controller commands depend on listeners or Chrome, or are designated controller-only whole-package comparisons. Their actual results are **PENDING-OUTSIDE / UNINFORMATIVE UNDER SANDBOX**. The pinned tools and fresh per-command AILANG state/cache are set in `env.sh`.

````bash outside-commands
S="$HOME/.ailang/state/world-iter462/plan-scratch"
/bin/bash "$S/outside.sh" "$S/st-M1" M1 focused
/bin/bash "$S/outside.sh" "$S/st-M2" M2 focused
/bin/bash "$S/outside.sh" "$S/st-M2" M2 whole
/bin/bash "$S/outside.sh" "$S/st-M1" M1 chrome
/bin/bash "$S/outside.sh" "$S/st-M2" M2 chrome
````

Focused covers exact §5.5 selectors, both route workers, the 1777 parent, the three paired race readings and the named mutants. For just the two pending verdicts, run the dedicated command. Each edits a private copy, checks exactly one changed anchor and SHA, compiles it, and requires a green unmutated named row before testing the mutant.

````bash pending-named
S="$HOME/.ailang/state/world-iter462/plan-scratch"
L=$(mktemp -d "$S/outside-pending-named.XXXXXX")
printf '%s\n' push-cli-projection-bypassed push-card-projection-bypassed > "$L/ids"
MUTANT_SANDBOX=0 /bin/bash "$S/named-mutants.sh" "$S/st-M2" "$L" M2 "$L/ids"
````

| Pending or outside leg | Exact Go invocation under the wrapper | Fail set |
|---|---|---|
| Named push projections | `go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/` | Exact named failure `TestOperatorFinishRouteWorker/push/dispatched-unproven`. The parent selector runs chronological dependent siblings. |
| cmd plain | PENDING — controller to measure: `go test -count=1 -timeout 45m ./cmd/ailang-worldd/` | `$STATE/base/cmd-plain.fails` |
| cmd race | PENDING — controller to measure: `go test -count=1 -race -skip "$CMD_SKIP" -timeout 45m ./cmd/ailang-worldd/` | `rt-base` paired with identical flags, then `$L/base-cmd-race.fails` |
| daemon plain | PENDING — controller to measure: `go test -count=1 -timeout 45m ./host/daemon/` | `$STATE/base/daemon-plain.fails` |
| daemon race | PENDING — controller to measure: `go test -count=1 -race -timeout 45m ./host/daemon/` | `$STATE/base/daemon-race.fails` |
| store plain and race | `go test -count=1 -timeout 20m ./host/store/`, `go test -count=1 -race -timeout 20m ./host/store/` | `$STATE/base/{store-plain,store-race}.fails` |
| whole verifygate, broker and lawratchet | Per package `go test -count=1 -timeout 20m ./host/<package>/` | Current `$STATE/base/{verifygate-plain,broker-plain,lawratchet-plain}.fails` |
| broker subprocess | `go test -count=1 -timeout 20m -run '^TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential$' ./host/broker/` | Requires the named test to pass. It drives real listener fixtures. |
| Sticky and race additions | `/bin/bash "$S/accept.sh" "$S/st-M2" M2 outside-1777`, then `/bin/bash "$S/accept.sh" "$S/st-M2" M2 outside-race` | Same paired pristine selectors, logs print leaf commands and `uptime`. |
| Inherited Chrome matrix | `/bin/bash "$S/outside.sh" "$S/st-M2" M2 chrome` | Per-package exact §5.5 browser selectors, three paired readings, new temp profiles. |

The outside and commit wrappers print every leaf command. Timeout and compile failures are instrument failures. A nonzero rc with an empty fail set is also an instrument failure. The parser emits `FAILSET_CONTROL host/store TestParserPositive` before each measure. All cmd race legs use the named e2e exclusions in `selectors.sh`. Known load-sensitive rows retain their individual evidence and are compared on pristine base when they fire. The planner did not run whole cmd or daemon. Controller command for those comparisons is the `whole` line above.

The CI browser control was `grep -rn WORLD_CHROME .github/` with zero hits and `grep -c 'go test' .github/workflows/ci.yml` with a positive count. S11e adds no Chrome test. Re-run inherited browser checks on the cumulative stage, and record all three base and stage readings.

## 5. Branch traces and mutation gates

### 5.1 M1 — judge-461's behavioural gaps

`TestOperatorFinishCleanupFences` starts at the runner cleanup seam. The scratch credential DB is migrated, the finish request is canonical and passes the repo's SSHSIG signer and authority judge, and the frozen V3 bytes come from `finishVerbRequest`. The historical push and PR steps encode typed store receipts. The World DB contains the immutable exact finish record at both proper heads via `CommitFinishRecord`. A linked worktree, exact finished branch, admin backlinks and a local bare clone exist under `t.TempDir()`. There is no HTTP path in this fixture. The registry and credentials bytes, SQLite sidecars, worktree HEAD/admin, all refs, fake gh trace and shared status derivation are observed before and after each refusal. The deliberate fixture interleaves are applied before taking the comparison snapshot. The fresh M1 fixture still reaches real freeze and detach; at the reattachment row the exact detach receipt is observed v3 and the revoke step is reserved v2 with the credential still present.

| Expected refusal or observation | Evidence before the production call | Named witness |
|---|---|---|
| Reattached at exact finished SHA | Both objects and exact branch exist, raw HEAD made symbolic again after observed detach, revoke about to execute | `TestOperatorFinishCleanupFences/detach-observed-reattached` |
| Representative stored mismatch | Issued manifest/record/journal stays readable, individual commit, start, config or ref is forged | `commit-push-mismatch`, `start-base-mismatch`, `config-digest-mismatch`, `manifest-ref-mismatch` under the same function |
| Independent record read | Journal sees an alternate Ref, the next exact step read sees the correct Ref and both authoritative heads; state witness begins at this interleave | `record-ref-changed-between-reads` |
| Stale heartbeat at write boundary | Old action owner remains plausible; actual live heartbeat changes on the write handle after the earlier check | `writer-owner-recheck` |
| Frozen/rendered step guards | Targets observed v2, wrong detach owner and unknown reserved v3 each replayed independently while HEAD can still detach | `targets-version`, `detach-owner`, `reserved-version` |
| Git old OID CAS | Actual HEAD points at the finish commit and old OID is the original valid base object | `detach-compares-old-sha` |
| Selector order | Two canonical finish actions in different episodes with two genuine observed record steps and distinct creation times | `TestOperatorFinishCleanupCAS/next-oldest` |
| Store preconditions | Forged step owner, or trigger-suppressed reservation reports one direct insert with no durable row | `advance-wrong-step-owner`, `partial-reserve-count` under the CAS function |
| Strong terminal guard | Exactly detach observed, revoke still not observed, preserves all action/step bytes | `TestOperatorFinishCleanupCAS/premature-success` |
| Revoke checks | An absent ID on a real read-only store; separate trigger and second read fault with bytes unchanged | `TestFinishRevokeSessionIDs/absent-id-never-written`, `readback-error` |

### 5.2 M2 — complete credential freeze, then unproven push status

The freeze witness uses 501 real credential rows and one foreign control. On the current base it freezes all IDs in their exact read order, actually detaches at the finished commit, reads every frozen ID back absent, and verifies that the action terminal CAS succeeds while the later resumed credential and the foreign credential remain. The ordinary limited list returns exactly 500 as its firing control. The legacy-call and judge-cap mutants compile and die on the exact freeze before effects.

| Pending mutant or gate | Fixture prerequisites and checks |
|---|---|
| `push-cli-projection-bypassed` | `newFinishRoute` makes a migrated credentials/World pair, approved linked worktree, and a local bare clone. The actual report/commit path records the Git object and the canonical V3 link. `readback/reserved` executes with the real mux, signed V3 bytes and both real World objects, producing admitted v1 before `push/dispatched-unproven` changes it to v2 with a NULL receipt. The local SHA and exact ref exist. The corresponding branch was removed from the temp bare repository before all push rows. Read-back sees absence, with zero dispatches. The updated tool pins and temporary runner record/plist used by the CLI exist before the v2 row. |
| `push-card-projection-bypassed` | Same fixture. The real daemon `status.json` receives the action ID and reads the migrated DB and the card receipt. The exact reason is checked at the card's signed expiry, and after the refused fresh runner turn. The test reads the real linked admin path, `.git`, HEAD, index, gitdir and commondir. The fake Git redirects the approved remote only to the temporary bare repo; fake `gh` dispatch uses the runner's pinned `HOME` and env, no configured gh account. The fixture verifies the push log, all bare refs, check/outcome counters, both stores/sidecars, the fake gh call log and POST count. |
| Inherited route/Chrome guards | Whole named worker preserves its setup siblings. The existing race-rejected bare ref uses the real `commit-tree` object in the bare DB, and the two successful push fixtures use the actual local card SHA. The observed PR JSON is formed in `operator_finish_remote_test.go` from the exact head/title/body/draft shape decoded by `episode_finish_dispatch.go:140–195`. Both suites use temp repos, stores and profiles. No added mutant is tied to Chrome. |

The socket-free rehearsal of the same production mux in a disposable copy is only a fixture audit. Both actual listener mutants remain **PENDING-OUTSIDE** with their literal command. The runtime phase and version tests execute the actual Go projection and each mutant is anchored to the new method's diff.

### 5.3 Equivalence and must-live

Every required M1 guard has a direct positive or refusal witness. No claim of equivalence or redundancy is needed and no production guard is deleted. The `0<` intact row is the exact judge mutation in `spec_nv2.json`. Its double (exact test-weakening control, scratch only) survives the same selected row. The earlier `1=` mutant is retired because it can break the successful terminal path even with the premature row absent. Widening the HEAD read limit and parenthesizing the untouched push-v1 line survive as instrument controls. The terminal-state must-die and the limited-list positive controls fail when deliberately broken. Obsolete judge compile-error anchors are excluded in favor of their exact `2` variants.

### 5.4 Existing tests and helpers edited

| Stage | Existing file | Adjustment and original assertion |
|---|---|---|
| M1 | `host/store/operator_finish_cleanup_test.go` | Adds two-action ordering and two forged store cases. Existing receipt and terminal assertions are retained byte-for-byte. |
| M2 | `cmd/ailang-worldd/operator_finish_push_test.go` | Shares the existing refusal assertion between armed states and checks the correct new line on both dispatched-v2 rows. The dispatched row keeps its fresh-clock refusal, adds the signed expiry clock plus the verbatim CLI example, and checks additional files and POST count. The existing foreign-start refusal keeps its ref seeding and no-write evidence. |
| M2 | `cmd/ailang-worldd/operator_finish_route_test.go` | Logs all fake gh calls before the existing case dispatch so the new refusal can compare the exact file. The allowed fake reply shape and unexpected dispatch fence stay intact. |
| M2 | `host/store/operatorderive_drift_test.go` | Adds three `finishPushLine` mirror cases and keeps every existing mirror. |

New fixture commit calls, with identity on the call itself:

| Fixture | Exact commit-creating argv |
|---|---|
| `newCleanupFenceFixture`, initial repo | `git -C repo -c user.name=Fixture -c user.email=fixture@invalid commit -q --allow-empty -m base` |
| `newCleanupFenceFixture`, linked worktree | `git -C worktree -c user.name=Fixture -c user.email=fixture@invalid commit -q --allow-empty -m finish` |

The pending route reuses two existing `commit-tree` witnesses, the bare-repo `not an ancestor` at M2 `cmd/ailang-worldd/operator_finish_push_test.go:60` and `new fixture HEAD` at M2 `cmd/ailang-worldd/operator_finish_route_test.go:417`. Both pass `-c user.name=Fixture -c user.email=fixture@invalid`. The signed runner also creates its normal commit inside the temporary worktree. Ref updates, clone, local pushes, symbolic detach and worktree add create no commits.

### 5.5 Stem selectors and asset inventories

The following is generated from the changed-file lists, each Go file's stem and test family, QUICKSTART/asset/CSP/golden readers and the fixed guard names. The controller input is `$S/stem-list.txt`; it is a single `pkg TestName` per line. Both stages generate their own test selections at runtime. The appendix exports include any unchanged named test source. The fabricated negative control reads `NEGATIVE TestEpisodeFinishFabricatedS11e MISSING`.

````text stem-M1-files
FILE cmd/ailang-worldd/operator_finish_cleanup_fences_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishChecks TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/session_finish_revoke_test.go TestFinishRevokeSessionIDs
FILE host/store/operator_finish_cleanup_test.go TestCommitFinishRecord TestNextOperatorFinishCard TestOperatorFinishCardExpiry TestOperatorFinishCardLink TestOperatorFinishCleanupCAS TestOperatorFinishCompletedLaunch TestOperatorFinishLinkedCard TestOperatorFinishLinkedCardSchema9 TestOperatorFinishPushDispatch TestOperatorFinishPushReservation TestOperatorFinishReadiness TestOperatorFinishRemoteSteps TestPutLinkedVerbRequest
NEGATIVE TestEpisodeFinishFabricatedS11e MISSING
````

````text stem-M2-files
FILE cmd/ailang-worldd/operator_finish_cleanup_credentials_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_cleanup_fences_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_push_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_route_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_runner.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/session_finish_revoke_test.go TestFinishRevokeSessionIDs
FILE host/daemon/surface_operator_read.go TestOperatorAdmissionHTTP TestOperatorCardAssets TestOperatorConfirmHTTP TestOperatorConfirmProjection TestOperatorConfirmationAdmissionNeighbours TestOperatorFinishAdmission TestOperatorFinishCardRejectsForeignPRLink TestOperatorFinishLinkedCard TestOperatorLinksProjection TestOperatorReplayConflicts TestOperatorReviewRefusesForgedCatalogue
FILE host/store/operator_finish_cleanup_test.go TestCommitFinishRecord TestNextOperatorFinishCard TestOperatorFinishCardExpiry TestOperatorFinishCardLink TestOperatorFinishCleanupCAS TestOperatorFinishCompletedLaunch TestOperatorFinishLinkedCard TestOperatorFinishLinkedCardSchema9 TestOperatorFinishPushDispatch TestOperatorFinishPushReservation TestOperatorFinishPushStatus TestOperatorFinishReadiness TestOperatorFinishRemoteSteps TestPutLinkedVerbRequest
FILE host/store/operator_finish_push.go TestCommitFinishRecord TestNextOperatorFinishCard TestOperatorFinishCardExpiry TestOperatorFinishCardLink TestOperatorFinishCleanupCAS TestOperatorFinishCompletedLaunch TestOperatorFinishLinkedCard TestOperatorFinishLinkedCardSchema9 TestOperatorFinishPushDispatch TestOperatorFinishPushReservation TestOperatorFinishPushStatus TestOperatorFinishReadiness TestOperatorFinishRemoteSteps TestPutLinkedVerbRequest
FILE host/store/operator_finish_push_status_test.go TestCommitFinishRecord TestNextOperatorFinishCard TestOperatorFinishCardExpiry TestOperatorFinishCardLink TestOperatorFinishCleanupCAS TestOperatorFinishCompletedLaunch TestOperatorFinishLinkedCard TestOperatorFinishLinkedCardSchema9 TestOperatorFinishPushDispatch TestOperatorFinishPushReservation TestOperatorFinishPushStatus TestOperatorFinishReadiness TestOperatorFinishRemoteSteps TestPutLinkedVerbRequest
FILE host/store/operatorderive_drift_test.go TestOperatorDerivationLaws
NEGATIVE TestEpisodeFinishFabricatedS11e MISSING
````

````text stem-list.txt
cmd/ailang-worldd TestAwaitVerbConfirmationEnds
cmd/ailang-worldd TestCLICredentialWriterSites
cmd/ailang-worldd TestCanonicalFinishArgv
cmd/ailang-worldd TestConfirmPageConfirmsWithAPasskeyInChrome
cmd/ailang-worldd TestConfirmPageShowsTheFinishPromptInChrome
cmd/ailang-worldd TestDemoPublishManifestAbsent
cmd/ailang-worldd TestDemoSeedApprovalBudgetControl
cmd/ailang-worldd TestDemoSeedApprovalControls
cmd/ailang-worldd TestDemoSeedApprovalPacket
cmd/ailang-worldd TestDemoSeedAuthenticatedCommits
cmd/ailang-worldd TestDemoSeedCommitFailures
cmd/ailang-worldd TestDemoSeedEndToEnd
cmd/ailang-worldd TestDemoSeedHelpPreparation
cmd/ailang-worldd TestDemoSeedM4bBoundaryControls
cmd/ailang-worldd TestDemoSeedManifestReferences
cmd/ailang-worldd TestDemoSeedPacketControls
cmd/ailang-worldd TestDemoSeedPacketObjectControls
cmd/ailang-worldd TestDemoSeedPreflightRefusals
cmd/ailang-worldd TestDemoSeedProofStage
cmd/ailang-worldd TestDemoSeedReadTestCheck
cmd/ailang-worldd TestDemoSeedRejectsToolReportRefusals
cmd/ailang-worldd TestDemoSeedRequiredIdentities
cmd/ailang-worldd TestDemoSeedRosterKindMismatchRefuses
cmd/ailang-worldd TestDemoSeedRosterPageControls
cmd/ailang-worldd TestDemoSeedToolGuardControls
cmd/ailang-worldd TestDemoSeedWhyNamedLinks
cmd/ailang-worldd TestEpisodeFinishApprovalReuse
cmd/ailang-worldd TestEpisodeFinishAttributionCommitDryRunAC5AC6
cmd/ailang-worldd TestEpisodeFinishBytesAC8
cmd/ailang-worldd TestEpisodeFinishChangeBaseNewestFirstParent
cmd/ailang-worldd TestEpisodeFinishChecksAC3
cmd/ailang-worldd TestEpisodeFinishCredentialsMismatch
cmd/ailang-worldd TestEpisodeFinishDeclineAC7
cmd/ailang-worldd TestEpisodeFinishDetachAfterRecord
cmd/ailang-worldd TestEpisodeFinishDetachedPushFailedRefuses
cmd/ailang-worldd TestEpisodeFinishDispatchAC9AC11AC12
cmd/ailang-worldd TestEpisodeFinishFenceAC1
cmd/ailang-worldd TestEpisodeFinishFinishedRerun
cmd/ailang-worldd TestEpisodeFinishFixupBranchMovedRefuses
cmd/ailang-worldd TestEpisodeFinishFixupKilledAfterCommitNotFinished
cmd/ailang-worldd TestEpisodeFinishFixupReattach
cmd/ailang-worldd TestEpisodeFinishFixupRound
cmd/ailang-worldd TestEpisodeFinishHelp
cmd/ailang-worldd TestEpisodeFinishInfersPresetFromStartRecord
cmd/ailang-worldd TestEpisodeFinishOutcomesAC10
cmd/ailang-worldd TestEpisodeFinishProtected
cmd/ailang-worldd TestEpisodeFinishRecordFailureKeepsSession
cmd/ailang-worldd TestEpisodeFinishRerunAC10
cmd/ailang-worldd TestEpisodeFinishResumeAC13
cmd/ailang-worldd TestEpisodeFinishResumeGuards
cmd/ailang-worldd TestEpisodeFinishReuseTermsEach
cmd/ailang-worldd TestEpisodeFinishRevokeFailureF10
cmd/ailang-worldd TestEpisodeFinishRevokeRealErrorIsF10
cmd/ailang-worldd TestEpisodeFinishStaleRoundBodyRefused
cmd/ailang-worldd TestEpisodeFinishUnsandboxedAC4
cmd/ailang-worldd TestEpisodeFinishValidationAC2
cmd/ailang-worldd TestFinishConfirmOnSurfaceDispatchesTheNamedDecision
cmd/ailang-worldd TestFinishConfirmOnSurfaceInChrome
cmd/ailang-worldd TestFinishConfirmOnSurfaceKeepsTheCommit
cmd/ailang-worldd TestFinishConfirmOnSurfaceOpensThePR
cmd/ailang-worldd TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision
cmd/ailang-worldd TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck
cmd/ailang-worldd TestFinishConfirmOnSurfaceRefusesBeforeTheStore
cmd/ailang-worldd TestFinishConfirmOnSurfaceRerunsAndTypedPrompt
cmd/ailang-worldd TestFinishConfirmOnSurfaceResumeReusesTheApproval
cmd/ailang-worldd TestFinishMarkdownCLIRefusalsLoopback
cmd/ailang-worldd TestFinishMarkdownOrderCapAndAC5
cmd/ailang-worldd TestFinishProductionGHArgv
cmd/ailang-worldd TestFinishProductionGHIdentity
cmd/ailang-worldd TestFinishPromptIsTheGolden
cmd/ailang-worldd TestFinishRepository
cmd/ailang-worldd TestFinishRevokeSessionIDs
cmd/ailang-worldd TestFinishSharedScrubVectors
cmd/ailang-worldd TestFinishVerbRequestFields
cmd/ailang-worldd TestMarketingDocumentedServeSelectsStill
cmd/ailang-worldd TestOperatorCommitFailed
cmd/ailang-worldd TestOperatorCommitFailureInputRecheck
cmd/ailang-worldd TestOperatorCommitIdentity
cmd/ailang-worldd TestOperatorCommitReconcile
cmd/ailang-worldd TestOperatorCommitReservationFence
cmd/ailang-worldd TestOperatorCommitResumeReserved
cmd/ailang-worldd TestOperatorFakePresetEligibility
cmd/ailang-worldd TestOperatorFileAllowanceOrigin
cmd/ailang-worldd TestOperatorFilePublicationAdmission
cmd/ailang-worldd TestOperatorFileReadbackMetadata
cmd/ailang-worldd TestOperatorFilesReconcile
cmd/ailang-worldd TestOperatorFinishAuth
cmd/ailang-worldd TestOperatorFinishAuthInstall
cmd/ailang-worldd TestOperatorFinishBodyChecks
cmd/ailang-worldd TestOperatorFinishCaptureBounds
cmd/ailang-worldd TestOperatorFinishChecks
cmd/ailang-worldd TestOperatorFinishCleanupCredentialFreeze
cmd/ailang-worldd TestOperatorFinishCleanupFences
cmd/ailang-worldd TestOperatorFinishConfigReplacement
cmd/ailang-worldd TestOperatorFinishF1
cmd/ailang-worldd TestOperatorFinishJournalOnce
cmd/ailang-worldd TestOperatorFinishManifestCapture
cmd/ailang-worldd TestOperatorFinishNoProof
cmd/ailang-worldd TestOperatorFinishPrep
cmd/ailang-worldd TestOperatorFinishPrepExpiry
cmd/ailang-worldd TestOperatorFinishProofScope
cmd/ailang-worldd TestOperatorFinishPushChildLock
cmd/ailang-worldd TestOperatorFinishReadReplacement
cmd/ailang-worldd TestOperatorFinishReadiness
cmd/ailang-worldd TestOperatorFinishReadyRoute
cmd/ailang-worldd TestOperatorFinishResumeEvidence
cmd/ailang-worldd TestOperatorFinishRouteWorker
cmd/ailang-worldd TestOperatorFinishStale
cmd/ailang-worldd TestOperatorFinishTTYParity
cmd/ailang-worldd TestOperatorFinishToolPins
cmd/ailang-worldd TestOperatorFinishUnsandboxed
cmd/ailang-worldd TestOperatorFinishVerbArgv
cmd/ailang-worldd TestOperatorFinishWalkthroughInChrome
cmd/ailang-worldd TestOperatorFinishWorktreeFence
cmd/ailang-worldd TestOperatorFinishWorldEvidence
cmd/ailang-worldd TestOperatorMintRecovery
cmd/ailang-worldd TestOperatorMintRecoveryArgs
cmd/ailang-worldd TestOperatorMintRecoveryLockedRead
cmd/ailang-worldd TestOperatorMintTokenReadback
cmd/ailang-worldd TestOperatorProductionDeadlines
cmd/ailang-worldd TestOperatorStartCollisions
cmd/ailang-worldd TestOperatorStartOnce
cmd/ailang-worldd TestOperatorStartWalkthroughInChrome
cmd/ailang-worldd TestOperatorWorktreeDispositionCAS
cmd/ailang-worldd TestOperatorWorktreeWindow
cmd/ailang-worldd TestPasskeyFixtureGeneratorRefuses
cmd/ailang-worldd TestPasskeyPageRecordsTheFixtures
cmd/ailang-worldd TestPollVerbRequestRechecks
cmd/ailang-worldd TestPresetCheckMatcherUsesProfileGrammarAndTimeout
cmd/ailang-worldd TestPresetDeclineAndNoTerminal
cmd/ailang-worldd TestPresetDerivedCollisionsAndExistingBranch
cmd/ailang-worldd TestPresetInitSeToolsModeAndModel
cmd/ailang-worldd TestPresetRefusalsBeforeDaemon
cmd/ailang-worldd TestPresetSharedGraderVectors
cmd/ailang-worldd TestPresetStartLocalBaseAndPinnedHistory
cmd/ailang-worldd TestPresetVerbsAndService
cmd/ailang-worldd TestProfileInitAilangAndLifecycle
cmd/ailang-worldd TestProfileInitGoRepo
cmd/ailang-worldd TestProfileInitHelp
cmd/ailang-worldd TestProfileInitPackageJSON
cmd/ailang-worldd TestProfileInitPythonUvRepo
cmd/ailang-worldd TestProfileInitQuickstartLineMatchesTheCLI
cmd/ailang-worldd TestProfileInitRefusals
cmd/ailang-worldd TestProfileInitShapesMatchTheMeasuredProfiles
cmd/ailang-worldd TestProfileInitWritesNothingWhenACommandIsNotInItsToolchain
cmd/ailang-worldd TestProfileInitWritesOnceExclusively
cmd/ailang-worldd TestPutFinishVerbRequestRefusals
cmd/ailang-worldd TestQuickstartAttendedStepsBoxMatchesSection9
cmd/ailang-worldd TestQuickstartRunnerMintRecovery
cmd/ailang-worldd TestQuickstartSection10FlagsMatchTheCLI
cmd/ailang-worldd TestQuickstartSection11FlagsMatchTheCLI
cmd/ailang-worldd TestQuickstartSection18CardMatchesThePage
cmd/ailang-worldd TestQuickstartSection18FlagsMatchTheCLI
cmd/ailang-worldd TestQuickstartSection19MatchesTheBar
cmd/ailang-worldd TestQuickstartSection20MatchesTheFinishFlag
cmd/ailang-worldd TestQuickstartSection22RunsVerbatim
cmd/ailang-worldd TestQuickstartSection9FlagsMatchTheCLI
cmd/ailang-worldd TestQuickstartServiceSectionMatchesTheCLIHelp
cmd/ailang-worldd TestReadBackFinishDecision
cmd/ailang-worldd TestRunnerPathRefusalClasses
cmd/ailang-worldd TestServeExamplesDirDefault
cmd/ailang-worldd TestServeExecFlagsReachTheDaemonConfig
cmd/ailang-worldd TestServeRunCapsFlags
cmd/ailang-worldd TestSessionMintGrantsExpireWithTheSession
cmd/ailang-worldd TestSessionRevokeByEpisode
cmd/ailang-worldd TestSessionRootBudgets
cmd/ailang-worldd TestSurfaceCardLinks
cmd/ailang-worldd TestSurfaceIndexFetchReports
cmd/ailang-worldd TestSurfaceIndexFlagRefusals
cmd/ailang-worldd TestSurfaceIndexHelp
cmd/ailang-worldd TestSurfaceIndexLoadRig
cmd/ailang-worldd TestSurfaceIndexRigBounds
cmd/ailang-worldd TestSurfaceIndexRigFlagRefusals
cmd/ailang-worldd TestSurfaceIndexValidate
cmd/ailang-worldd TestVerbBarEpisodeReportInChrome
cmd/ailang-worldd TestVerbBarWhyInChrome
cmd/ailang-worldd TestVerbRouteWhyIsTheCLIs
cmd/ailang-worldd TestWhyBarAdmissionIsTheCLIs
cmd/ailang-worldd TestWhyCharacterisedPaths
cmd/ailang-worldd TestWriteFileAtomic
host/appmanifest TestNarrowGrants
host/appmanifest TestParseIsClosed
host/appmanifest TestReadCatalog
host/appmanifest TestShippedExampleIsValid
host/appmanifest TestValidateRefusals
host/broker TestQuickstartProtectedContract
host/broker TestQuickstartSection10ProfilesLoad
host/daemon TestAGUIBudgetDerivation
host/daemon TestAGUIClientDisconnectReturns
host/daemon TestAGUIEntryValueEqualsLogRoute
host/daemon TestAGUIGlobalCap
host/daemon TestAGUIGoldenRun
host/daemon TestAGUIInputErrors
host/daemon TestAGUIQuickstartControl
host/daemon TestAGUIRESTGapCrossed
host/daemon TestAGUIReadPostureMatchesLog
host/daemon TestAGUIReadStoreSeam
host/daemon TestAGUIRejectsGET
host/daemon TestAGUIResumeExact
host/daemon TestAGUISeesDirectStoreCommit
host/daemon TestAGUISeveranceResumable
host/daemon TestAGUIShutdownEndsRuns
host/daemon TestAGUISlowBodyNeverTruncates
host/daemon TestAGUISlowReaderCutIsResumable
host/daemon TestAGUIStockClientStateResume
host/daemon TestAGUIStoreErrorIsRunError
host/daemon TestApprovalRoutesRefuseForeignHost
host/daemon TestApprovalRoutesRegistered
host/daemon TestApprovePageRoutes
host/daemon TestConfirmPageAssetsServed
host/daemon TestConfirmRoutesRegistered
host/daemon TestConfirmationCardServed
host/daemon TestConfirmationLinksRequireVerifiedEpisodeAndRecordedFinish
host/daemon TestDaemonCallerInventoryAliasControl
host/daemon TestDaemonCredentialWriterSites
host/daemon TestDaemonDependencyAllowlist
host/daemon TestDecidePageAssets
host/daemon TestDecidePageFieldTable
host/daemon TestEpisodeFinishApproveRefusesRecord
host/daemon TestEpisodeFinishAuthorizationPrecedesBody
host/daemon TestEpisodeFinishOperatorProofAC11
host/daemon TestEpisodeFinishOperatorProofExpiryBoundary
host/daemon TestEpisodeFinishRecordRechecksScopeExpiry
host/daemon TestEpisodeFinishRecordReuseAndSingleUse
host/daemon TestEpisodeFinishScopeExpiry
host/daemon TestEpisodeFinishTerminalApprovalReuse
host/daemon TestExecStartupRefusalTable
host/daemon TestLiveScriptContract
host/daemon TestMCPAmbientExportsAbsent
host/daemon TestMCPCrossSurfaceExactSet
host/daemon TestMCPQuickstartPayloadsVerbatim
host/daemon TestMCPToolsListMatchesAgentCard
host/daemon TestOperatorAdmissionHTTP
host/daemon TestOperatorCardAssets
host/daemon TestOperatorConfirmHTTP
host/daemon TestOperatorConfirmProjection
host/daemon TestOperatorConfirmationAdmissionNeighbours
host/daemon TestOperatorFinishAdmission
host/daemon TestOperatorFinishCardRejectsForeignPRLink
host/daemon TestOperatorFinishLinkedCard
host/daemon TestOperatorLinksProjection
host/daemon TestOperatorReplayConflicts
host/daemon TestOperatorReviewRefusesForgedCatalogue
host/daemon TestPasskeyPageRoutes
host/daemon TestQuickstartDecisionPacketSection
host/daemon TestRequestsJSONConfirmations
host/daemon TestRequestsJSONConfirmationsGolden
host/daemon TestSeToolsA2AEndToEnd
host/daemon TestSeToolsA2APostEffectFailureIsMapped
host/daemon TestSeToolsE2EBinaryVersions
host/daemon TestSeToolsExamplesSearchWithoutCorpusRefuses
host/daemon TestSeToolsMCPEndToEnd
host/daemon TestSeToolsMCPPostEffectFailureIsLogged
host/daemon TestSeToolsMCPVisibilityFollowsGrants
host/daemon TestSeToolsModuleRootResolvesBareImports
host/daemon TestSeToolsPackageCacheResolvesRegistryImports
host/daemon TestSeToolsQuickstartPayloadsVerbatim
host/daemon TestSeToolsRunBenchmarkTasksEndToEnd
host/daemon TestSeToolsRunEnvGrantAndBudget
host/daemon TestSeToolsRunReplayIsByteEqual
host/daemon TestSeToolsSurfaceTaggedInLog
host/daemon TestSeToolsWorkspaceExecWithoutProfileRefuses
host/daemon TestSupportedWorkbenchQueryTruthTable
host/daemon TestSurfaceAppRoutes
host/daemon TestSurfaceFollowChrome
host/daemon TestSurfaceFontRoute
host/daemon TestSurfaceLiveChrome
host/daemon TestSurfaceModelLiveCursor
host/daemon TestSurfacePage
host/daemon TestSurfaceScriptRoute
host/daemon TestSurfaceSecurityHeaders
host/daemon TestSurfaceVerbOutcomes
host/daemon TestWorkbenchErrorPageInert
host/daemon TestWorkbenchLiveChromeDrill
host/daemon TestWorkbenchLiveCursorCrossesGap
host/daemon TestWorkbenchLiveCursorIsResumable
host/daemon TestWorkbenchLiveQuickstartControl
host/daemon TestWorkbenchLiveScriptRoute
host/daemon TestWorkbenchLiveScriptTag
host/daemon TestWorkbenchLiveStoreError
host/daemon TestWorkbenchNextLinkOverflowGuard
host/daemon TestWorkbenchObjectGrade
host/daemon TestWorkbenchObjectProvenanceWalk
host/daemon TestWorkbenchPacketEvidenceOnlyThroughRowOneOhFive
host/daemon TestWorkbenchPacketRefusals
host/daemon TestWorkbenchPacketRosterAnchoredBounds
host/daemon TestWorkbenchPacketRosterTestedAndProven
host/daemon TestWorkbenchPacketValidated
host/daemon TestWorkbenchPagingProbeStoreError
host/daemon TestWorkbenchPayloadPreviewBound
host/daemon TestWorkbenchRefusalBranches
host/daemon TestWorkbenchRendersSeededWorldAndTimeline
host/daemon TestWorkbenchRouteIsReadOnly
host/daemon TestWorkbenchSecurityHeaders
host/daemon TestWorkbenchSelectedEntry
host/daemon TestWorkbenchStillAllRegions
host/daemon TestWorkbenchTimelineBound
host/daemon TestWorkbenchTimelinePaging
host/daemon TestWorkbenchWorldPane
host/daemon TestWorkspaceExecEpisodeSelectsItsProfile
host/store TestCommitFinishRecord
host/store TestNextOperatorFinishCard
host/store TestNoNewDeadlineFreeStoreReads
host/store TestOperatorActionLifecycleLaw
host/store TestOperatorDerivationLaws
host/store TestOperatorFinishCardExpiry
host/store TestOperatorFinishCardLink
host/store TestOperatorFinishCleanupCAS
host/store TestOperatorFinishCompletedLaunch
host/store TestOperatorFinishLinkedCard
host/store TestOperatorFinishLinkedCardSchema9
host/store TestOperatorFinishPushDispatch
host/store TestOperatorFinishPushReservation
host/store TestOperatorFinishPushStatus
host/store TestOperatorFinishReadiness
host/store TestOperatorFinishRemoteSteps
host/store TestOperatorSchema10
host/store TestOperatorSchema10Constraints
host/store TestProductionContextRoots
host/store TestProductionGoSurface
host/store TestPutLinkedVerbRequest
host/store TestStoreDeadlineGuardDynamic
host/store TestStoreSurfaceTakesContext
host/surfacepage TestAddressHintsArePinned
host/surfacepage TestConfirmCardGolden
host/surfacepage TestConfirmPageAssets
host/surfacepage TestConfirmPageFailsClosed
host/surfacepage TestConfirmPageFieldTable
host/surfacepage TestConfirmPageMessage
host/surfacepage TestConfirmPageRendersText
host/surfacepage TestConfirmPageShowsRefusals
host/surfacepage TestConfirmPageStates
host/surfacepage TestConfirmPageSubmitsAPasskey
host/surfacepage TestConfirmPageSubmitsAnSSHSIG
host/surfacepage TestGlyphsSevenBranes
host/surfacepage TestHeadCameraUsesTimelineGeometry
host/surfacepage TestHistoricalHeadSliceRetainsTheScene
host/surfacepage TestLayoutDeterministic
host/surfacepage TestLayoutGolden
host/surfacepage TestLayoutRigFacts
host/surfacepage TestLinksAndBadges
host/surfacepage TestNeedsYouConfirmationEmbeddedNewline
host/surfacepage TestNeedsYouConfirmationsNonArray
host/surfacepage TestNeedsYouListsConfirmations
host/surfacepage TestNeedsYouListsDecisions
host/surfacepage TestRelativeTimeBoundaries
host/surfacepage TestSurfaceAppFollow
host/surfacepage TestSurfaceAppMatchesWorkingCopy
host/surfacepage TestSurfaceAppNoRootAttributeSelector
host/surfacepage TestSurfaceAppPure
host/surfacepage TestSurfaceAppShellAssembly
host/surfacepage TestSurfaceAppTextIsSelectable
host/surfacepage TestSurfaceAppVerbs
host/surfacepage TestSurfaceDisplayTitle
host/surfacepage TestSurfaceModelDeterministic
host/surfacepage TestSurfaceModelGolden
host/surfacepage TestSurfaceModelRules
host/surfacepage TestSurfaceModelTitles
host/surfacepage TestSurfaceModelToday
host/surfacepage TestSurfaceStackModelGolden
host/surfacepage TestSurfaceStackModelRules
host/surfacepage TestVerbDecidePrefixBoundary
````

### 5.6 Named mutation ledger

The exact anchored replays are in `$S/anchors.log`. Each judge production anchor matches once in the pristine base with a firing grep control. Stage-only push anchors are absent in the base and match once on M2. Each edit is hash-checked before any compiled test runs. Read `$S/rt-named-ledger/ledger` for the final verdicts and individual logs. The two real listener rows are compiled in the sandbox and stay pending. If a mutated row fails at an earlier assertion within that exact named row, the harness records both the projected assertion and the observed named-row failure. Wrong-row, noncompile, un-applied, incomplete and missing-test runs are instrument failures.

| Stage | ID | Exact printed row | Verdict | Exact verified anchor | Command |
| --- | --- | --- | --- | --- | --- |
| M1 | `j461-detach-observed-reattached-allowed` | `TestOperatorFinishCleanupFences/detach-observed-reattached` | KILLED | `cmd/ailang-worldd/operator_finish_cleanup.go:126` at base | `go test -count=1 -timeout 10m -run '^TestOperatorFinishCleanupFences$/^detach-observed-reattached$' -v ./cmd/ailang-worldd/` |
| M1 | `j461-write-liverunner-dropped` | `TestOperatorFinishCleanupFences/writer-owner-recheck` | KILLED | `cmd/ailang-worldd/operator_finish_cleanup.go:92` at base | `go test -count=1 -timeout 10m -run '^TestOperatorFinishCleanupFences$/^writer-owner-recheck$' -v ./cmd/ailang-worldd/` |
| M1 | `j461-cleanup-record-ref-dropped` | `TestOperatorFinishCleanupFences/record-ref-changed-between-reads` | KILLED | `cmd/ailang-worldd/operator_finish_cleanup.go:48` at base | `go test -count=1 -timeout 10m -run '^TestOperatorFinishCleanupFences$/^record-ref-changed-between-reads$' -v ./cmd/ailang-worldd/` |
| M1 | `j461-cleanup-commit-pushed-dropped` | `TestOperatorFinishCleanupFences/commit-push-mismatch` | KILLED | `cmd/ailang-worldd/operator_finish_cleanup.go:41` at base | `go test -count=1 -timeout 10m -run '^TestOperatorFinishCleanupFences$/^commit-push-mismatch$' -v ./cmd/ailang-worldd/` |
| M1 | `j461-cleanup-start-base-dropped` | `TestOperatorFinishCleanupFences/start-base-mismatch` | KILLED | `cmd/ailang-worldd/operator_finish_cleanup.go:69` at base | `go test -count=1 -timeout 10m -run '^TestOperatorFinishCleanupFences$/^start-base-mismatch$' -v ./cmd/ailang-worldd/` |
| M1 | `j461-cleanup-config-dropped2` | `TestOperatorFinishCleanupFences/config-digest-mismatch` | KILLED | `cmd/ailang-worldd/operator_finish_cleanup.go:81` at base | `go test -count=1 -timeout 10m -run '^TestOperatorFinishCleanupFences$/^config-digest-mismatch$' -v ./cmd/ailang-worldd/` |
| M1 | `j461-cleanup-manifest-ref-dropped` | `TestOperatorFinishCleanupFences/manifest-ref-mismatch` | KILLED | `cmd/ailang-worldd/operator_finish_cleanup.go:77` at base | `go test -count=1 -timeout 10m -run '^TestOperatorFinishCleanupFences$/^manifest-ref-mismatch$' -v ./cmd/ailang-worldd/` |
| M1 | `j461-frozen-phase-dropped` | `TestOperatorFinishCleanupFences/targets-version` | KILLED | `cmd/ailang-worldd/operator_finish_cleanup.go:115` at base | `go test -count=1 -timeout 10m -run '^TestOperatorFinishCleanupFences$/^targets-version$' -v ./cmd/ailang-worldd/` |
| M1 | `j461-step-owner-dropped` | `TestOperatorFinishCleanupFences/detach-owner` | KILLED | `cmd/ailang-worldd/operator_finish_cleanup.go:122` at base | `go test -count=1 -timeout 10m -run '^TestOperatorFinishCleanupFences$/^detach-owner$' -v ./cmd/ailang-worldd/` |
| M1 | `j461-reserved-version-any` | `TestOperatorFinishCleanupFences/reserved-version` | KILLED | `cmd/ailang-worldd/operator_finish_cleanup.go:131` at base | `go test -count=1 -timeout 10m -run '^TestOperatorFinishCleanupFences$/^reserved-version$' -v ./cmd/ailang-worldd/` |
| M1 | `j461-next-order-reversed` | `TestOperatorFinishCleanupCAS/next-oldest` | KILLED | `host/store/operator_finish_cleanup.go:28` at base | `go test -count=1 -timeout 10m -run '^TestOperatorFinishCleanupCAS$/^next-oldest$' -v ./host/store/` |
| M1 | `j461-advance-owner-dropped` | `TestOperatorFinishCleanupCAS/advance-wrong-step-owner` | KILLED | `host/store/operator_finish_cleanup.go:75` at base | `go test -count=1 -timeout 10m -run '^TestOperatorFinishCleanupCAS$/^advance-wrong-step-owner$' -v ./host/store/` |
| M1 | `j461-reserve-count-lax` | `TestOperatorFinishCleanupCAS/partial-reserve-count` | KILLED | `host/store/operator_finish_cleanup.go:56` at base | `go test -count=1 -timeout 10m -run '^TestOperatorFinishCleanupCAS$/^partial-reserve-count$' -v ./host/store/` |
| M1 | `j461-detach-oldsha-dropped` | `TestOperatorFinishCleanupFences/detach-compares-old-sha` | KILLED | `cmd/ailang-worldd/episode_finish_resume.go:136` at base | `go test -count=1 -timeout 10m -run '^TestOperatorFinishCleanupFences$/^detach-compares-old-sha$' -v ./cmd/ailang-worldd/` |
| M1 | `j461-revoke-present-filter-dropped` | `TestFinishRevokeSessionIDs/absent-id-never-written` | KILLED | `cmd/ailang-worldd/session.go:616` at base | `go test -count=1 -timeout 10m -run '^TestFinishRevokeSessionIDs$/^absent-id-never-written$' -v ./cmd/ailang-worldd/` |
| M1 | `j461-revoke-err-swallowed2` | `TestFinishRevokeSessionIDs/readback-error` | KILLED | `cmd/ailang-worldd/session.go:623` at base | `go test -count=1 -timeout 10m -run '^TestFinishRevokeSessionIDs$/^readback-error$' -v ./cmd/ailang-worldd/` |
| M1 | `nv2-count-gt0-intact` | `TestOperatorFinishCleanupCAS/premature-success` | KILLED | `host/store/operator_finish_cleanup.go:99` at base | `go test -count=1 -timeout 10m -run '^TestOperatorFinishCleanupCAS$/^premature-success$' -v ./host/store/` |
| M1 | `nv2-count-gt0-assert-weakened` | `TestOperatorFinishCleanupCAS/premature-success` | SURVIVED, must-live | `host/store/operator_finish_cleanup.go:99` at base; `host/store/operator_finish_cleanup_test.go:74` at base | `go test -count=1 -timeout 10m -run '^TestOperatorFinishCleanupCAS$/^premature-success$' -v ./host/store/` |
| M1 | `j461-ctl-must-live-head-bytes` | `TestOperatorFinishCleanupFences/detach-observed-reattached` | SURVIVED, must-live | `cmd/ailang-worldd/operator_finish_cleanup.go:161` at base | `go test -count=1 -timeout 10m -run '^TestOperatorFinishCleanupFences$/^detach-observed-reattached$' -v ./cmd/ailang-worldd/` |
| M1 | `j461-ctl-must-die-complete-state` | `TestOperatorFinishCleanupCAS` | KILLED | `host/store/operator_finish_cleanup.go:94` at base | `go test -count=1 -timeout 10m -run '^TestOperatorFinishCleanupCAS$' -v ./host/store/` |
| M2 | `j461-listsessions-capped` | `TestOperatorFinishCleanupCredentialFreeze` | KILLED | `host/store/credentials.go:649` at base | `go test -count=1 -timeout 10m -run '^TestOperatorFinishCleanupCredentialFreeze$' -v ./cmd/ailang-worldd/` |
| M2 | `freeze-capped-legacy-caller` | `TestOperatorFinishCleanupCredentialFreeze` | KILLED | `cmd/ailang-worldd/operator_finish_cleanup.go:103` at base | `go test -count=1 -timeout 10m -run '^TestOperatorFinishCleanupCredentialFreeze$' -v ./cmd/ailang-worldd/` |
| M2 | `push-status-dispatch-arm-dropped` | `TestOperatorFinishPushStatus/dispatched` | KILLED | `host/store/operator_finish_push.go:33` at M2 | `go test -count=1 -timeout 10m -run '^TestOperatorFinishPushStatus$/^dispatched$' -v ./host/store/` |
| M2 | `push-status-version-dropped` | `TestOperatorFinishPushStatus/admitted` | KILLED | `host/store/operator_finish_push.go:33` at M2 | `go test -count=1 -timeout 10m -run '^TestOperatorFinishPushStatus$/^admitted$' -v ./host/store/` |
| M2 | `push-status-phase-dropped` | `TestOperatorFinishPushStatus/observed-phase` | KILLED | `host/store/operator_finish_push.go:33` at M2 | `go test -count=1 -timeout 10m -run '^TestOperatorFinishPushStatus$/^observed-phase$' -v ./host/store/` |
| M2 | `push-status-live-spacing` | `TestOperatorFinishPushStatus/dispatched` | SURVIVED, must-live | `host/store/operator_finish_push.go:36` at M2 | `go test -count=1 -timeout 10m -run '^TestOperatorFinishPushStatus$/^dispatched$' -v ./host/store/` |
| M2 | `push-cli-projection-bypassed` | `TestOperatorFinishRouteWorker/push/dispatched-unproven` | PENDING-OUTSIDE | `cmd/ailang-worldd/operator_finish_runner.go:407` at M2 | `go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/` |
| M2 | `push-card-projection-bypassed` | `TestOperatorFinishRouteWorker/push/dispatched-unproven` | PENDING-OUTSIDE | `host/daemon/surface_operator_read.go:166` at M2 | `go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/` |
| M2 | `push-law-dispatch-arm-dropped` | `finishPushLine_test_2` | KILLED | `design_docs/sketches/operatoraction.ail:359` at M2 | pinned `ailang test --format json sketches/operatoraction.ail` from `design_docs/` |
| M2 | `push-law-version-dropped` | `finishPushLine_test_1` | KILLED | `design_docs/sketches/operatoraction.ail:359` at M2 | pinned `ailang test --format json sketches/operatoraction.ail` from `design_docs/` |
| M2 | `push-law-phase-dropped` | `finishPushLine_test_3` | KILLED | `design_docs/sketches/operatoraction.ail:359` at M2 | pinned `ailang test --format json sketches/operatoraction.ail` from `design_docs/` |

26 KILLED, 2 PENDING-OUTSIDE, 3 SURVIVED.

## 6. Files, guards and gate scripts

The shell scripts use `/bin/bash` 3.2, `set -u` and positional arguments. No PATH shim is installed. Pinned AILANG and Node are supplied by explicit env. State/cache are fresh and 58 characters, basic TMPDIR is 58, and the sticky-parent variant is 60. The compact planner-owned `$STATE/g.XXXXXX` directories avoid iteration 461's long-path broker truncation. TMPDIR is passed per command. The first verifygate probe used umask 077 and failed `TestForkLockedWrappersHoldLockThroughClose` on expected executable bits. A pristine 077 control reproduced it. With the normal 0022 mask the exact base and stage rows passed. The wrapper now sets permissions only on its private directories. A corrected whole run at load 29 yielded the listed `TestMissionConfigDefaultFlowIntegration/valid_ledger` deadline. The exact row passed on both base and M2 with the same settings and lower load. The whole rerun and its compared fail set are recorded below. The marker and hash controls run on each stage.

````text M1-guard-rehearsal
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
SUBPROCESS_AND_CONTEXT_ROOTS_IDENTICAL 86
ISOLATED_RUN_SITES base=4 stage=4
CALLER_CENSUS_OK
LEG cmd-fast OK 18:23  4 users, load averages: 11.85 12.88 8.77
LEG daemon-episode OK 18:23  4 users, load averages: 11.22 12.73 8.75
LEG daemon-fast OK 18:23  4 users, load averages: 11.22 12.73 8.75
LEG store-fast OK 18:23  4 users, load averages: 11.22 12.73 8.75
ACCEPT_OK M1 fast
GATE_RESULT issue=0
````

````text M2-guard-rehearsal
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
CALLER_CENSUS_CONTROL put=1 record-observed=1 push-status=1
SUBPROCESS_AND_CONTEXT_ROOTS_IDENTICAL 86
ISOLATED_RUN_SITES base=4 stage=4
CALLER_CENSUS_OK
LEG cmd-fast OK 18:37  4 users, load averages: 32.59 21.17 14.03
LEG daemon-episode OK 18:37  4 users, load averages: 32.46 21.33 14.13
LEG daemon-fast OK 18:37  4 users, load averages: 32.59 21.54 14.25
LEG store-fast OK 18:37  4 users, load averages: 32.54 21.72 14.35
ACCEPT_OK M2 fast
GATE_RESULT issue=0
````

````text verify-ail-result
   ✓ all 171 operator action sketch named tests pass
✓ verify gate PASSED: 16 required identities verified, 42 named tests pass, 594 se-tools named tests pass
````

````text rt-guard-probe.out
GUARD_PROBE_LOG /Users/voightkampff/.ailang/state/world-iter462/plan-scratch/rt-guard-probe.Y7VzRl
SHORT_GUARD_PATH /Users/voightkampff/.ailang/state/world-iter462/g.9m5m5m length=56 (children ≤60)
GO_STATE_PATHS state=58 cache=58
TMPDIR_LENGTH 58 broker-site 18:30  4 users, load averages: 12.80 9.41 8.23
go test -count=1 -timeout 20m -run '^TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential$' ./host/broker/
FAILSET_CONTROL host/store TestParserPositive
UNINFORMATIVE UNDER SANDBOX: sandbox denial
PROBE_RESULT broker-site rc=1 parser=77 fail_count=       0
SHORT_GUARD_PATH /Users/voightkampff/.ailang/state/world-iter462/g.1AEBXY length=56 (children ≤60)
GO_STATE_PATHS state=58 cache=58
TMPDIR_LENGTH 58 verifygate 18:30  4 users, load averages: 18.58 10.66 8.68
go test -count=1 -timeout 20m ./host/verifygate/
FAILSET_CONTROL host/store TestParserPositive
PROBE_RESULT verifygate rc=1 parser=0 fail_count=       1
host/verifygate TestForkLockedWrappersHoldLockThroughClose
ALL_DONE
````

````text rt-verifygate-recheck.out
VERIFYGATE_RECHECK_LOG /Users/voightkampff/.ailang/state/world-iter462/plan-scratch/rt-verifygate-recheck.VyNnEg
SHORT_GUARD_PATH /Users/voightkampff/.ailang/state/world-iter462/g.1TKXl2 length=56 (children ≤60)
GO_STATE_PATHS state=58 cache=58
RUN rt-base base-mask-077 umask=077 TMPDIR_LENGTH 58 18:37  4 users, load averages: 31.11 21.75 14.45
FAILSET_CONTROL host/store TestParserPositive
VERIFYGATE_RESULT base-mask-077 rc=1 failures=       1
host/verifygate TestForkLockedWrappersHoldLockThroughClose
SHORT_GUARD_PATH /Users/voightkampff/.ailang/state/world-iter462/g.0BOrX2 length=56 (children ≤60)
GO_STATE_PATHS state=58 cache=58
RUN rt-base base-ambient umask=0022 TMPDIR_LENGTH 58 18:37  4 users, load averages: 31.11 21.75 14.45
FAILSET_CONTROL host/store TestParserPositive
VERIFYGATE_RESULT base-ambient rc=0 failures=       0
SHORT_GUARD_PATH /Users/voightkampff/.ailang/state/world-iter462/g.eWVwwq length=56 (children ≤60)
GO_STATE_PATHS state=58 cache=58
RUN st-M2 stage-ambient umask=0022 TMPDIR_LENGTH 58 18:37  4 users, load averages: 31.11 21.75 14.45
FAILSET_CONTROL host/store TestParserPositive
VERIFYGATE_RESULT stage-ambient rc=0 failures=       0
SHORT_GUARD_PATH /Users/voightkampff/.ailang/state/world-iter462/g.l37Gar length=56 (children ≤60)
GO_STATE_PATHS state=58 cache=58
RUN st-M2 stage-whole umask=0022 TMPDIR_LENGTH 58 18:37  4 users, load averages: 29.18 21.50 14.40
FAILSET_CONTROL host/store TestParserPositive
VERIFYGATE_RESULT stage-whole rc=1 failures=       1
host/verifygate TestMissionConfigDefaultFlowIntegration
host/verifygate TestMissionConfigDefaultFlowIntegration
OBSERVED_WRAPPER_EXIT rc=1 (new fail set in this reading)
ALL_DONE
````

````text rt-verifygate-load-rerun.out
VERIFYGATE_LOAD_RERUN_LOG /Users/voightkampff/.ailang/state/world-iter462/plan-scratch/rt-verifygate-load-rerun.wA5E0z
SHORT_GUARD_PATH /Users/voightkampff/.ailang/state/world-iter462/g.O5mvU7 length=56 (children ≤60)
GO_STATE_PATHS state=58 cache=58
RUN rt-base base-focused TMPDIR_LENGTH 58 18:45  4 users, load averages: 20.43 22.62 17.99
FAILSET_CONTROL host/store TestParserPositive
VERIFYGATE_RESULT base-focused rc=0 failures=       0
SHORT_GUARD_PATH /Users/voightkampff/.ailang/state/world-iter462/g.hYa4JP length=56 (children ≤60)
GO_STATE_PATHS state=58 cache=58
RUN st-M2 stage-focused TMPDIR_LENGTH 58 18:45  4 users, load averages: 18.29 22.09 17.86
FAILSET_CONTROL host/store TestParserPositive
VERIFYGATE_RESULT stage-focused rc=0 failures=       0
SHORT_GUARD_PATH /Users/voightkampff/.ailang/state/world-iter462/g.8PNT1w length=56 (children ≤60)
GO_STATE_PATHS state=58 cache=58
RUN st-M2 stage-whole TMPDIR_LENGTH 58 18:45  4 users, load averages: 16.71 21.63 17.74
FAILSET_CONTROL host/store TestParserPositive
VERIFYGATE_RESULT stage-whole rc=0 failures=       0
VERIFYGATE_FAILSET_OK /Users/voightkampff/.ailang/state/world-iter462/base/verifygate-plain.fails
ALL_DONE
````

````text rt-shell-final.out
SHELL_REHEARSAL_LOG /Users/voightkampff/.ailang/state/world-iter462/plan-scratch/rt-shell.tjArPo
GNU bash, version 3.2.57(1)-release (arm64-apple-darwin25)
SCRIPT env.sh rc=0
SCRIPT selectors.sh rc=0
SCRIPT callers-M1 rc=0
SCRIPT callers-M2 rc=0
SCRIPT snapshot.sh rc=0
SCRIPT numstat.sh rc=0
SCRIPT outside.sh-focused rc=0
SCRIPT outside.sh-whole rc=0
SCRIPT outside.sh-chrome rc=0
SCRIPT commit-M1 rc=0
SCRIPT commit-M2 rc=0
SCRIPT commit-guards.sh rc=0
SCRIPT failset.py rc=0
SCRIPT mutate.py rc=0
SCRIPT bounded.py rc=0
SCRIPT stem-inventory.py rc=0
SCRIPT mkpatch.py rc=0
ALL_DONE
````

The protected Git, process, context and store checks are bound to the stage. Refuse new failures by exact fail set. In sandbox the real broker subprocess driver and full broker listener leg are **UNINFORMATIVE UNDER SANDBOX**, with commands in §4. Commit verification runs whole verifygate, broker, lawratchet, the broker named test, both operator drift tests, the semantic inventory and its test arms, and the pinned AILANG verification on M2. Each patch used native and Linux vet, gofmt, build and `go test -run '^$'`. The Bash runtime rehearsal covered every listed script. Outside-only scripts were rehearsed in their no-listener mode. `accept.sh`, `gates.sh`, `race-safe.sh`, `named-mutants.sh` and the verbatim `apply` block have execution logs and exit evidence in this plan.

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
L=$(mktemp -d "${EXEC_LOG_ROOT:-$S}/accept.$M.$mode.XXXXXX")
echo "ACCEPT_LOGS $L"
python3 "$TOOLS/failset.py" --control
python3 "$TOOLS/stem-inventory.py" "$T" "$TOOLS/changed-$M" > "$L/inventory"
grep -Fx 'NEGATIVE TestEpisodeFinishFabricatedS11e MISSING' "$L/inventory"
if [ "${PLAN_REHEARSE:-0}" = 1 ] && [ "$mode" != fast ]; then
  echo "UNINFORMATIVE UNDER SANDBOX: /bin/bash $TOOLS/accept.sh $T $M $mode"
  exit 0
fi

one() { # tree tag package selector [Go flags]
  local tree=$1 tag=$2 package=$3 sel=$4 r=0 tmp
  shift 4
  short_env
  isolate_go "$SHORT_ENV"
  tmp="$SHORT_ENV/t"
  if [ "$mode" = outside-1777 ]; then
    mkdir -m 1777 "$SHORT_ENV/p"
    tmp="$SHORT_ENV/p/t"
  fi
  mkdir -m 0700 "$tmp"
  printf 'TMPDIR_LENGTH %s\n' "${#tmp}"
  test "${#tmp}" -le 60
  uptime > "$L/$tag.load"
  printf 'RUN %s (%s) go test -v -count=1 -timeout 20m -run %s %s ./%s/\n' "$tag" "$tree" "$sel" "$*" "$package"
  (cd "$tree" && TMPDIR="$tmp" python3 "$TOOLS/bounded.py" 1250 go test -v -count=1 -timeout 20m -run "$sel" "$@" "./$package/") </dev/null > "$L/$tag.raw" 2>&1 || r=$?
  echo "$r" > "$L/$tag.rc"
  if ! FAILSET_SUBTESTS=1 python3 "$TOOLS/failset.py" "$L/$tag.raw" "$r" "$package" > "$L/$tag.fails"; then
    tail -35 "$L/$tag.raw"
    return 2
  fi
}
plain() {
  local tag=$1 package=$2 sel=$3
  one "$T" "$tag" "$package" "$sel"
  if [ -s "$L/$tag.fails" ]; then cat "$L/$tag.fails"; tail -30 "$L/$tag.raw"; return 1; fi
  grep -q '^--- PASS:' "$L/$tag.raw"
  echo "LEG $tag OK $(cat "$L/$tag.load")"
}
focused_compare() {
  local tag=$1 package=$2 sel=$3 extra=
  one "$T" "$tag" "$package" "$sel"
  if [ -s "$L/$tag.fails" ]; then
    one "$S/rt-base" "base-$tag" "$package" "$sel"
    extra=$(comm -13 "$L/base-$tag.fails" "$L/$tag.fails")
  fi
  if [ -n "$extra" ]; then echo "NEW FOCUSED FAIL SET $extra"; tail -30 "$L/$tag.raw"; return 1; fi
  grep -q '^--- PASS:' "$L/$tag.raw"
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
        one "$tree" "$tag" "$package" "$root" -race -skip "$CMD_SKIP"
      else
        one "$tree" "$tag" "$package" "$root" -race
      fi
      test ! -s "$L/$tag.fails" || { cat "$L/$tag.fails"; tail -30 "$L/$tag.raw"; return 1; }
      echo "RACE_LOAD $package $i $side $(cat "$L/$tag.load")"
      grep -E '^ *--- PASS:' "$L/$tag.raw" || true
      awk '/^--- PASS:/ {sub(/s\)/,"",$4); sub(/\(/,"",$4); found++; sum+=$4}
        END {if (!found) exit 1; print sum}' "$L/$tag.raw" > "$L/$tag.seconds"
    done
    awk -v p="$package" -v i="$i" 'NR==1{base=$1}NR==2{print $1-base; printf "RACE_DELTA %s reading=%d base=%.2f stage=%.2f\n", p,i,base,$1 > "/dev/stderr"}' \
      "$L/race-${package##*/}-$i-base.seconds" "$L/race-${package##*/}-$i-stage.seconds" > "$L/delta-${package##*/}-$i"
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
      # Chrome runs paired. Cmd's real-binary exclusions are known-red.
      sel=$(printf '%s\n' "$names" | tr '|' '\n' | awk '!/Chrome|Browser/' | paste -sd'|' -)
      [ -n "$sel" ] || continue
      focused_compare "focused-${package##*/}" "$package" "^($sel)\$"
    done < "$L/inventory"
    plain daemon-episode host/daemon "$DAEMON_RECORD"
    plain store-laws host/store "$LAWS"
    ;;
  outside-1777)
    one "$T" sticky cmd/ailang-worldd "$CMD_ROUTE_AND_RUNNER"
    test ! -s "$L/sticky.fails" || { cat "$L/sticky.fails"; exit 1; }
    ;;
  outside-race)
    race cmd/ailang-worldd 12 "^(TestOperatorFinishRouteWorker|$CMD_RUNNER_ROWS)\$"
    # Only existing daemon status tests run here. No new daemon test code.
    race host/daemon 10 '^TestOperatorFinishLinkedCard$'
    plain store-laws host/store "$LAWS"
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
echo "GATE_LOGS $L"
python3 "$TOOLS/failset.py" --control
run() {
  local tag=$1 bound=$2
  shift 2
  short_env
  isolate_go "$SHORT_ENV"
  mkdir "$SHORT_ENV/t"
  echo "TMPDIR_LENGTH $((${#SHORT_ENV}+2)) $tag"
  (cd "$T" && TMPDIR="$SHORT_ENV/t" python3 "$TOOLS/bounded.py" "$bound" "$@") > "$L/$tag.raw" 2>&1 ||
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
    printf 'PENDING — controller to measure: /bin/bash %s/outside.sh %s %s focused\n' "$TOOLS" "$T" "$M"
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
set -euo pipefail
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
T=$(cd "$1" && pwd -P) || exit 2
M=$2
case "$M" in M1|M2) ;; *) exit 2;; esac
BASE=${SNAP_BASE:-"$S/rt-base"}
[ -d "$BASE/cmd" ] || { echo "no base export $BASE"; exit 2; }
D="${SNAP_PARENT:-$STATE/snap}/$M"
[ ! -e "$D" ] && mkdir -p "$D" || { echo "snapshot already exists: $D"; exit 2; }
PLAN1=design_docs/planned/w-world-address-bar-verbs-v4s11e-sprint-plan.md
PLAN2=design_docs/planned/sprint_w-world-address-bar-verbs-v4s11e.json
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
echo "SNAPSHOT_FILES $M status=$(wc -l < "$D/STATUS" | tr -d " ") deleted=$(wc -l < "$D/DELETED" | tr -d " ") manifest=$(wc -l < "$D/MANIFEST.sha256" | tr -d " ")"
echo "SNAPSHOT_OK $M"
````

````bash env.sh
STATE="$HOME/.ailang/state/world-iter462"
S="$STATE/plan-scratch"
B=9ce168900d177209a583cbb14cf249f76f50fc21
WORKTREE=/Users/voightkampff/.ailang-slots/ailang-world/world/exec-1
BASE_FAILSETS="$STATE/base"
FAILSET_BASE_COMMIT=$B
export STATE BASE_FAILSETS FAILSET_BASE_COMMIT
short_env() {
  SHORT_ENV=$(mktemp -d "$STATE/g.XXXXXX") || return 2
  test "${#SHORT_ENV}" -le 57 || { echo "INSTRUMENT FAILURE: guard path too long: $SHORT_ENV"; return 2; }
  printf 'SHORT_GUARD_PATH %s length=%s (children ≤60)\n' "$SHORT_ENV" "${#SHORT_ENV}"
}
export AILANG_BIN="$HOME/.pinned-ailang/v0.64.1/ailang" WORLD_PKG_AILANG_BIN="$HOME/.pinned-ailang/v0.64.1/ailang" WORLD_REQUIRE_SSH_KEYGEN=1
export WORLD_EXEC_NODE=/opt/homebrew/bin/node WORLD_TOOL_AILANG_BIN="$HOME/.pinned-ailang-tools/v0.64.1/ailang"
export GOCACHE="$HOME/.cache/ailang-mission-go" GOPROXY=off GIT_OPTIONAL_LOCKS=0
unset GOFLAGS GH_TOKEN GITHUB_TOKEN GH_ENTERPRISE_TOKEN GITHUB_ENTERPRISE_TOKEN GH_CONFIG_DIR GH_HOST WORLD_PASSKEY_RECORD_DIR WORLD_CHROME WORLD_REQUIRE_PASSKEY_BROWSER

isolate_go() {
  AILANG_STATE_DIR="$1/s"; AILANG_CACHE_DIR="$1/c"
  mkdir -m 0700 "$AILANG_STATE_DIR" "$AILANG_CACHE_DIR" || return 2
  test "${#AILANG_STATE_DIR}" -le 60 && test "${#AILANG_CACHE_DIR}" -le 60 || return 2
  printf 'GO_STATE_PATHS state=%s cache=%s\n' "${#AILANG_STATE_DIR}" "${#AILANG_CACHE_DIR}"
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
CMD_RUNNER_ROWS='TestOperatorFinishCleanupFences|TestOperatorFinishCleanupCredentialFreeze|TestFinishRevokeSessionIDs'
CMD_ROUTE_AND_RUNNER="^(TestOperatorFinishRouteWorker|TestOperatorFinishReadyRoute|$CMD_RUNNER_ROWS)$"
CMD_FAST="${CMD_FAST%\)\$}|$CMD_RUNNER_ROWS)\$"
STORE_FAST="${STORE_FAST%\)\$}|TestOperatorFinishPushStatus)\$"
````

````bash callers.sh
#!/bin/bash
# BASE_TREE STAGE_TREE M1|M2. S11e (iteration 462). Production (non-test Go) caller census, base vs stage, with a firing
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
printf 'package x\n\nfunc f() {\n\t_ = db.PutVerbRequest(ctx, row, now)\n\tpost(FinishRequest{Phase: "record-observed"})\n\tj.PushStatus(request)\n}\n' > "$ctl/host/control.go"
[ "$(n "$ctl" '\.PutVerbRequest\(')" = 1 ] && [ "$(n "$ctl" 'Phase: "record-observed"')" = 1 ] && [ "$(n "$ctl" '\.PushStatus\(')" = 1 ] && echo "CALLER_CENSUS_CONTROL put=1 record-observed=1 push-status=1" || { echo "INSTRUMENT FAILURE: census control"; rm -rf "$ctl"; exit 2; }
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
row finish-detach 'finishDetach\(' 3
row finish-revoke 'revoke\(\)' 2
row finish-revoke-seam 'finishRevoke\(' 2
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
row live-runner 'liveRunner\(' 12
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
row shared-revoke-loop 'revokeSessionIDs\(' 2
row authority-revoke 'authority\.Revoke\(' 3
row cleanup-readback 'readOperatorFinishRecord\(' 3
row cleanup-runner '\.cleanupFinish\(' 1
row cleanup-select '\.NextOperatorFinishCleanup\(' 1
row cleanup-freeze '\.ReserveOperatorFinishCleanup\(' 1
row cleanup-advance '\.AdvanceOperatorFinishCleanup\(' 1
row cleanup-terminal '\.CompleteOperatorFinishCleanup\(' 1
row cleanup-sessions '\.ListEpisodeSessions\(' 1
row cleanup-head 'finishCleanupHead\(' 2
row cleanup-state-site "UPDATE operator_actions SET state='succeeded',owner=NULL" 1
row push-status '\.PushStatus\(' 0 2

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
    if [ "$tag" != named ]; then tail -30 "$L/$tag.log"; fi
    issue=1
  fi
}
measure() {
  local tree=$1 tag=$2 package=$3 bound=$4 r=0 tmp
  shift 4
  short_env || return 2
  isolate_go "$SHORT_ENV" || return 2
  tmp="$SHORT_ENV/t"
  if [ "$mode" = chrome ]; then
    mkdir -m 1777 "$SHORT_ENV/p" || return 2
    tmp="$SHORT_ENV/p/t"
  fi
  mkdir -m 0700 "$tmp" || return 2
  test "${#tmp}" -le 60 || return 2
  printf 'TMPDIR_LENGTH %s RUN %s (%s) go test -count=1 %s ./%s/\n' "${#tmp}" "$tag" "$tree" "$*" "$package"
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
    grep -hE '^(RACE_| *--- PASS: TestOperatorFinish)' "$L"/accept-*.log || true
    MUTANT_SANDBOX=0 leg named /bin/bash "$TOOLS/named-mutants.sh" "$T" "$L/named" "$M"
    sed '$d' "$L/named.log"
    grep -Fxq 'UNEXPECTED 0' "$L/named.log" && [ "$(tail -1 "$L/named.log")" = ALL_DONE ] || issue=1
    leg guards /bin/bash "$TOOLS/commit-guards.sh" "$T" "$L/guards"
    ;;
  whole)
    if ! grep -Fxq "ALL_DONE group A for $FAILSET_BASE_COMMIT" "$STATE/baseline.A.done" ||
      ! grep -Fxq "ALL_DONE group B for $FAILSET_BASE_COMMIT" "$STATE/baseline.B.done"; then
      echo "PENDING — controller to measure: /bin/bash $TOOLS/outside.sh $T $M whole"
      named_skipped || exit 2
      echo ALL_DONE
      exit 75
    fi
    for spec in 'cmd-plain cmd/ailang-worldd' 'daemon-plain host/daemon' 'daemon-race host/daemon' 'store-plain host/store' 'store-race host/store'; do
      read -r tag package <<< "$spec"
      timeout=45m budget=2900
      if [ "$package" = host/store ]; then timeout=20m budget=1500; fi
      if [[ "$tag" == *-race ]]; then set -- -race; else set --; fi
      measure "$T" "$tag" "$package" "$budget" -timeout "$timeout" "$@" || issue=1
      compare "$tag" "$BASE_FAILSETS/$tag.fails"
    done
    if [ "${OUTSIDE_CMD_RACE:-1}" = 1 ]; then
      measure "$S/rt-base" base-cmd-race cmd/ailang-worldd 2900 -race -skip "$CMD_SKIP" -timeout 45m || issue=1
      measure "$T" cmd-race cmd/ailang-worldd 2900 -race -skip "$CMD_SKIP" -timeout 45m || issue=1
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
    while read -r label package names; do
      [ "$label" = SELECT ] || continue
      chrome=$(printf '%s\n' "$names" | tr '|' '\n' | awk '/Chrome|Browser/' | paste -sd'|' -)
      [ -n "$chrome" ] || continue
      i=1 bp=0 sp=0
      while [ "$i" -le 3 ]; do
        for side in base stage; do
          tree=$T; [ "$side" = stage ] || tree="$S/rt-base"
          tag="chrome-${package##*/}-$side-$i"
          measure "$tree" "$tag" "$package" 1250 -timeout 20m -v -run "^($chrome)\$" || { issue=1; continue; }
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
# TREE LOGDIR. Whole verifygate, broker, lawratchet and named guards.
set -euo pipefail
TOOLS=$(cd "$(dirname "$0")" && pwd -P)
. "$TOOLS/env.sh"
. "$TOOLS/selectors.sh"
TREE=$(cd "$1" && pwd -P)
L=$2
mkdir -p "$L"
python3 "$TOOLS/failset.py" --control
if [ "${PLAN_REHEARSE:-0}" = 1 ]; then
  echo "UNINFORMATIVE UNDER SANDBOX: /bin/bash $TOOLS/commit-guards.sh $TREE $L"
  echo ALL_DONE
  exit 0
fi
run() {
  local tag=$1 bound=$2 r=0
  shift 2
  short_env
  isolate_go "$SHORT_ENV"
  mkdir "$SHORT_ENV/t"
  local tmp="$SHORT_ENV/t"
  echo "TMPDIR_LENGTH ${#tmp} $tag"
  test "${#tmp}" -le 60
  printf 'GUARD_RUN %s' "$tag"
  printf ' %q' "$@"
  printf '\n'
  uptime > "$L/$tag.load"
  (cd "$TREE" && TMPDIR="$SHORT_ENV/t" python3 "$TOOLS/bounded.py" "$bound" "$@") > "$L/$tag.raw" 2>&1 || r=$?
  echo "$r" > "$L/$tag.rc"
}
guard() {
  local tag=$1 package=$2
  if [ -r "$BASE_FAILSETS/$tag.fails" ] && grep -q FAILSET_CONTROL "$BASE_FAILSETS/$tag.parser" &&
      ! grep -Eq 'INSTRUMENT FAILURE|UNINFORMATIVE' "$BASE_FAILSETS/$tag.parser"; then
    LC_ALL=C sort -u "$BASE_FAILSETS/$tag.fails" > "$L/$tag.base"
  else
    printf 'INSTRUMENT FAILURE: missing pristine baseline for %s\n' "$tag"
    return 2
  fi
  run "$tag" 1250 go test -count=1 -timeout 20m "./$package/"
  python3 "$TOOLS/failset.py" "$L/$tag.raw" "$(cat "$L/$tag.rc")" "$package" > "$L/$tag.fails"
  comm -13 "$L/$tag.base" "$L/$tag.fails" > "$L/$tag.new"
  if [ -s "$L/$tag.new" ]; then cat "$L/$tag.new"; return 1; fi
  echo "GUARD_FAILSET_OK $tag baseline=$BASE_FAILSETS/$tag.fails"
}
guard verifygate-plain host/verifygate
guard broker-plain host/broker
guard lawratchet-plain host/lawratchet
run broker-named 1250 go test -count=1 -timeout 20m -run "$BROKER_SUBPROCESS" ./host/broker/
run drift-laws 1250 go test -count=1 -timeout 20m -run "$LAWS" ./host/store/
for tag in broker-named drift-laws; do
  if [ "$(cat "$L/$tag.rc")" != 0 ]; then tail -40 "$L/$tag.raw"; exit 1; fi
done
index=$(git -C "$WORKTREE" rev-parse --absolute-git-dir)
run semantic-share 900 env GIT_DIR="$index" GIT_WORK_TREE="$TREE" /bin/bash ./scripts/semantic_share.sh --check
run semantic-arms 900 env GIT_DIR="$index" GIT_WORK_TREE="$TREE" /bin/bash ./scripts/test_semantic_share.sh
if ! cmp -s "$S/rt-base/design_docs/sketches/operatoraction.ail" "$TREE/design_docs/sketches/operatoraction.ail"; then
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
inventory() (cd "$1" && find . -type f ! -path './.git' ! -path './.git/*' | LC_ALL=C sort | xargs shasum -a 256)
inventory "$T" > "$LOG/input.sha" || exit 2
(cd "$T" && tar --exclude .git -cf - .) | (cd "$W" && tar -xf -) || exit 2
inventory "$W" > "$LOG/original.sha" || exit 2
cmp -s "$LOG/input.sha" "$LOG/original.sha" ||
  { echo "INSTRUMENT FAILURE: source tree changed during snapshot"; exit 2; }
# Use a private 1777 parent for route fixtures that walk ancestor permissions.
short_env || exit 2
mkdir -m 1777 "$SHORT_ENV/p" || exit 2
mkdir -m 0700 "$SHORT_ENV/p/t" || exit 2
# State/cache dirs are each directly below distinct short parents (see mutate.py).
export MUTANT_TMP_PARENT="$SHORT_ENV/p/t" MUTANT_STATE_PARENT="$STATE"
echo "MUTANT_TMPDIR_LENGTH ${#MUTANT_TMP_PARENT}"
NO_ALL_DONE=1 python3 "$TOOLS/mutate.py" "$W" "$TOOLS/mutants.json" "$IDS" "$LOG"
rc=$?
inventory "$W" > "$LOG/copy.sha" || exit 2
cmp -s "$LOG/original.sha" "$LOG/copy.sha" \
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
# Sandbox-safe race readings on new tests, with sticky parent and bounded wall clock.
set -euo pipefail
TOOLS=$(cd "$(dirname "$0")" && pwd -P)
. "$TOOLS/env.sh"
. "$TOOLS/selectors.sh"
M=${1:-M2}
case "$M" in M1|M2) ;; *) exit 2;; esac
L=$(mktemp -d "$S/rt-race-safe.$M.XXXXXX")
echo "RACE_SAFE_LOG $L"
cmd="^($CMD_RUNNER_ROWS)\$"
limit="${RACE_READINGS:-3}"
test "$limit" -ge 1 && test "$limit" -le 3
for i in $(seq 1 "$limit"); do
  for pkg in cmd/ailang-worldd host/store; do
    tag="${pkg##*/}-$i"
    short_env
    isolate_go "$SHORT_ENV"
    mkdir -m 1777 "$SHORT_ENV/p"
    tmp="$SHORT_ENV/p/t"
    mkdir -m 0700 "$tmp"
    test "${#tmp}" -le 60
    sel='^(TestOperatorFinishCleanupCAS|TestOperatorFinishPushStatus)$'
    set --
    if [ "$pkg" = cmd/ailang-worldd ]; then sel=$cmd; set -- -skip "$CMD_SKIP"; fi
    printf 'RACE_SAFE %s %s %s tmpdir=%s uptime=[%s]\n' "$M" "$pkg" "$i" "${#tmp}" "$(uptime)"
    r=0
    (cd "$S/st-$M" && TMPDIR="$tmp" python3 "$TOOLS/bounded.py" 1250 go test -race -v -count=1 -timeout 20m -run "$sel" "$@" "./$pkg/") > "$L/$tag.log" 2>&1 || r=$?
    if ! python3 "$TOOLS/failset.py" "$L/$tag.log" "$r" "$pkg" > "$L/$tag.fails" || [ -s "$L/$tag.fails" ]; then
      tail -35 "$L/$tag.log"
      exit 1
    fi
    grep -E '^ *--- PASS:' "$L/$tag.log"
    awk '/^--- PASS:/ {sub(/s\)/,"",$4); sub(/\(/,"",$4); sum+=$4; found++}
         END {if (!found) exit 1; printf "%.2f\n",sum}' "$L/$tag.log" > "$L/$tag.seconds"
  done
done
awk 'NR==1||$1<min{min=$1} END{printf "RACE_SAFE_MIN cmd/ailang-worldd %.2fs budget=12s (excludes pending route)\n",min; exit !(min<=12)}' \
    "$L"/ailang-worldd-*.seconds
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

def law_status(text, target):
    try:
        data, _ = json.JSONDecoder().raw_decode(text[text.index("{"):])
        return next(row["status"] for row in data["tests"] if row["name"] == target)
    except (ValueError, KeyError, StopIteration, TypeError):
        return None

def classify_law(text, rc, target):
    status = law_status(text, target)
    if rc == 124 or "BOUND EXCEEDED" in text:
        return "INSTRUMENT-FAILURE"
    if status == "pass" and rc == 0:
        return "SURVIVED"
    if status == "fail":
        return "KILLED"
    return "INSTRUMENT-FAILURE"

def control():
    if classify_law('{"tests":[{"name":"law_test_1","status":"fail"}]}', 1, "law_test_1") != "KILLED":
        sys.exit("INSTRUMENT FAILURE: AILANG named test parser control")
    print("AILANG_MUTANT_PARSER_CONTROL law_test_1 KILLED", flush=True)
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
    if m.get("ailang"):
        sketch = str(Path(m["edits"][0]["path"]).relative_to("design_docs"))
        if compile_only:
            return [os.environ["AILANG_BIN"], "check", sketch]
        return [os.environ["AILANG_BIN"], "test", "--format", "json", sketch]
    selector = "^$" if compile_only else "^" + m["test"] + "$"
    sub = m.get("subtest")
    # Route rows share a real chronological setup and need the enclosing test.
    if sub and not compile_only and m["test"] not in ("TestOperatorFinishRouteWorker", "TestOperatorFinishReadyRoute"):
        selector += "".join("/^" + re.escape(part) + "$" for part in sub.split("/"))
    return ["go", "test", "-count=1", "-timeout", "10m", "-run", selector, "-v", "./" + m["package"] + "/"]

def run(tree, m, state, compile_only=False):
    env = dict(os.environ)
    private = Path(tempfile.mkdtemp(dir=state, prefix="r."))
    env["AILANG_STATE_DIR"] = str(private / "s")
    env["AILANG_CACHE_DIR"] = str(private / "c")
    assert max(len(env[k]) for k in ("AILANG_STATE_DIR", "AILANG_CACHE_DIR")) <= 60
    env["TMPDIR"] = os.environ["MUTANT_TMP_PARENT"]
    env.update(m.get("env", {}))
    cmd = test_cmd(m, compile_only)
    before = load()
    p = subprocess.run([sys.executable, str(Path(__file__).with_name("bounded.py")), "660"] + cmd,
                       cwd=tree / "design_docs" if m.get("ailang") else tree,
                       env=env, capture_output=True, text=True)
    return p.stdout + p.stderr, p.returncode, "[%s]->[%s]" % (before, load())

def main():
    tree, spec, idfile, logdir = sys.argv[1:5]
    control()
    tree, logdir = Path(tree), Path(logdir)
    logdir.mkdir(parents=True, exist_ok=True)
    mutants = {m["id"]: m for m in json.loads(Path(spec).read_text())}
    ids = [l.split()[0] for l in Path(idfile).read_text().splitlines() if l.strip() and not l.startswith("#")]
    state = Path(os.environ["MUTANT_STATE_PARENT"])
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
            passed = law_status(output, target) == "pass" if m.get("ailang") else "--- PASS: " + target + " (" in output
            if rc != 0 or not passed:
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
                    if crc != 0 or (not m.get("ailang") and "[no tests to run]" not in ctext):
                        verdict, text = "INSTRUMENT-FAILURE", "compile " + cload + "\n" + ctext
                    elif sandbox and m.get("outside"):
                        verdict = "PENDING-OUTSIDE"
                        text = "UNINFORMATIVE UNDER SANDBOX: " + shlex.join(test_cmd(m)) + "\n" + ctext
                    else:
                        text, rc, mload = run(tree, m, state)
                        if m.get("ailang"):
                            verdict = classify_law(text, rc, target)
                        else:
                            verdict = classify(text, rc, m["test"], m.get("subtest", ""))
                        want_message = m.get("expect")
                        if verdict == "KILLED" and want_message and want_message not in text:
                            applied.append("Named row failed before its projected assertion: " + want_message)
                        want = m["test"] + ("/" + m["subtest"] if m.get("subtest") else "")
                        if verdict == "SURVIVED" and not m.get("ailang") and ("--- PASS: " + want + " (") not in text:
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
fake = "TestEpisodeFinishFabricatedS11e"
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

````python build-mutants.py
from pathlib import Path
import json
import re
import subprocess

s = Path(__file__).parent
prior = s.parent.parent / "world-iter461" / "judge"
specs = {}
for name in ("spec_own", "spec_own3", "spec_own_tail", "spec_nv", "spec_nv2", "spec_pl", "spec_m1"):
    for row in json.loads((prior / (name + ".json")).read_text()):
        specs[row["id"]] = row

cmd = "cmd/ailang-worldd"
store = "host/store"
fences = "TestOperatorFinishCleanupFences"
cas = "TestOperatorFinishCleanupCAS"
rows = []

def add(mid, package, test, subtest, edits, milestone="M1", kind="kill", **extras):
    rows.append(dict(id=mid, milestone=milestone, package=package, test=test, subtest=subtest,
                     edits=edits, kind=kind, **extras))

def from_judge(mid, package, test, subtest="", milestone="M1", kind="kill"):
    source = specs[mid]
    if "edits" in source:
        edits = source["edits"]
    else:
        edits = [{k: source[k] for k in ("path", "old", "new")}]
    add(mid, package, test, subtest, edits, milestone, kind)

for mid, test in [
    ("detach-observed-reattached-allowed", "detach-observed-reattached"),
    ("write-liverunner-dropped", "writer-owner-recheck"),
    ("cleanup-record-ref-dropped", "record-ref-changed-between-reads"),
    ("cleanup-commit-pushed-dropped", "commit-push-mismatch"),
    ("cleanup-start-base-dropped", "start-base-mismatch"),
    ("cleanup-config-dropped2", "config-digest-mismatch"),
    ("cleanup-manifest-ref-dropped", "manifest-ref-mismatch"),
    ("frozen-phase-dropped", "targets-version"),
    ("step-owner-dropped", "detach-owner"),
    ("reserved-version-any", "reserved-version"),
]:
    from_judge("j461-"+mid, cmd, fences, test)
for mid, test in [
    ("next-order-reversed", "next-oldest"),
    ("advance-owner-dropped", "advance-wrong-step-owner"),
    ("reserve-count-lax", "partial-reserve-count"),
]:
    from_judge("j461-"+mid, store, cas, test)
from_judge("j461-detach-oldsha-dropped", cmd, fences, "detach-compares-old-sha")
from_judge("j461-revoke-present-filter-dropped", cmd, "TestFinishRevokeSessionIDs", "absent-id-never-written")
from_judge("j461-revoke-err-swallowed2", cmd, "TestFinishRevokeSessionIDs", "readback-error")
from_judge("nv2-count-gt0-intact", store, cas, "premature-success")
from_judge("nv2-count-gt0-assert-weakened", store, cas, "premature-success", kind="live")
from_judge("j461-ctl-must-live-head-bytes", cmd, fences, "detach-observed-reattached", kind="live")
from_judge("j461-ctl-must-die-complete-state", store, cas)
from_judge("j461-listsessions-capped", cmd, "TestOperatorFinishCleanupCredentialFreeze", milestone="M2")
add("freeze-capped-legacy-caller", cmd, "TestOperatorFinishCleanupCredentialFreeze", "", [{
    "path": f"{cmd}/operator_finish_cleanup.go",
    "old": "ro.ListEpisodeSessions(ctx, row.Episode)",
    "new": "ro.ListSessions(ctx, row.Episode, store.MaxListSessions)",
}], "M2")

push = f"{store}/operator_finish_push.go"
push_status = "TestOperatorFinishPushStatus"
condition = 'if j.PushPhase == "reserved" && j.PushKey.Version == OperatorFinishPushDispatched {'
for mid, replacement, case in [
    ("push-status-dispatch-arm-dropped", 'if false && j.PushPhase == "reserved" && j.PushKey.Version == OperatorFinishPushDispatched {', "dispatched"),
    ("push-status-version-dropped", 'if j.PushPhase == "reserved" {', "admitted"),
    ("push-status-phase-dropped", 'if j.PushKey.Version == OperatorFinishPushDispatched {', "observed-phase"),
]:
    add(mid, store, push_status, case, [{"path":push, "old":condition, "new":replacement}], "M2")
add("push-status-live-spacing", store, push_status, "dispatched", [{
    "path": push,
    "old": 'return line + "the push is admitted until the card expires"',
    "new": 'return line + ("the push is admitted until the card expires")',
}], "M2", "live")
add("push-cli-projection-bypassed", cmd, "TestOperatorFinishRouteWorker", "push/dispatched-unproven", [{
    "path": f"{cmd}/operator_finish_runner.go",
    "old": "fmt.Fprintln(out, j.PushStatus(row.V3ID))",
    "new": 'fmt.Fprintln(out, "local commit", j.Commit.SHA, "retained; PR confirmation", row.V3ID, "verified; the push is admitted until the card expires")',
}], "M2", outside=True, expect="finish-status lost the unproven push")
add("push-card-projection-bypassed", cmd, "TestOperatorFinishRouteWorker", "push/dispatched-unproven", [{
    "path": "host/daemon/surface_operator_read.go",
    "old": 'line := j.PushStatus(row.V3ID)\n\t\t\t\tstatus.Reason = "L" + line[1:]',
    "new": 'status.Reason = "Local commit " + j.Commit.SHA + " retained; PR confirmation " + row.V3ID + " verified; the push is admitted until the card expires"',
}], "M2", outside=True, expect="action status after the dispatched push expired")
sketch = "design_docs/sketches/operatoraction.ail"
for mid, replacement, test in [
    ("push-law-dispatch-arm-dropped", 'if false && phase == "reserved" && version == 2', "finishPushLine_test_2"),
    ("push-law-version-dropped", 'if phase == "reserved"', "finishPushLine_test_1"),
    ("push-law-phase-dropped", 'if version == 2', "finishPushLine_test_3"),
]:
    add(mid, store, test, "", [{
        "path": sketch, "old": 'if phase == "reserved" && version == 2', "new": replacement
    }], "M2", ailang=True)
path = s / "mutants.json"
path.write_text(json.dumps(rows, indent=2) + "\n")
(s / "named-mutant-ids.txt").write_text("".join(row["id"]+"\n" for row in rows))

# Verify by exact multiline text and a grep control that cannot vanish silently.
for row in rows:
    for edit in row["edits"]:
        base = s / "rt-base" / edit["path"]
        stage = s / ("st-" + row["milestone"]) / edit["path"]
        for tree, file in (("base", base), ("stage", stage)):
            raw = file.read_text()
            count = raw.count(edit["old"])
            control = subprocess.run(["grep", "-c", "-F", "module " if file.suffix == ".ail" else "package ", file], capture_output=True, text=True, check=True)
            assert int(control.stdout) > 0
            first_line = edit["old"].splitlines()[0]
            anchor = subprocess.run(["grep", "-c", "-F", "--", first_line, file], capture_output=True, text=True)
            assert anchor.returncode in (0, 1)
            if count:
                assert anchor.returncode == 0 and int(anchor.stdout) > 0
            if tree == "stage" or row["id"].startswith(("j461-", "nv2-", "freeze-")):
                assert count == 1, (row["id"], tree, count)
            else:
                assert count == 0, (row["id"], tree, count)
            line = raw[:raw.find(edit["old"])].count("\n") + 1 if count else "missing-in-base"
            print(row["id"], tree, str(file.relative_to(file.parents[2]))+":"+str(line),
                  "exact", count, "grep-first-line", anchor.stdout.strip(), "grep-control", control.stdout.strip())
````

````text changed-M1
cmd/ailang-worldd/operator_finish_cleanup_fences_test.go
cmd/ailang-worldd/session_finish_revoke_test.go
host/store/operator_finish_cleanup_test.go
````

````text changed-M2
cmd/ailang-worldd/operator_finish_cleanup_credentials_test.go
cmd/ailang-worldd/operator_finish_cleanup_fences_test.go
cmd/ailang-worldd/operator_finish_push_test.go
cmd/ailang-worldd/operator_finish_route_test.go
cmd/ailang-worldd/operator_finish_runner.go
cmd/ailang-worldd/session_finish_revoke_test.go
design_docs/semantic-laws.json
design_docs/sketches/operatoraction.ail
docs/QUICKSTART.md
host/daemon/surface_operator_read.go
host/store/operator_finish_cleanup_test.go
host/store/operator_finish_push.go
host/store/operator_finish_push_status_test.go
host/store/operatorderive_drift_test.go
scripts/verify_ail.sh
````

````text named-mutant-ids.txt
j461-detach-observed-reattached-allowed
j461-write-liverunner-dropped
j461-cleanup-record-ref-dropped
j461-cleanup-commit-pushed-dropped
j461-cleanup-start-base-dropped
j461-cleanup-config-dropped2
j461-cleanup-manifest-ref-dropped
j461-frozen-phase-dropped
j461-step-owner-dropped
j461-reserved-version-any
j461-next-order-reversed
j461-advance-owner-dropped
j461-reserve-count-lax
j461-detach-oldsha-dropped
j461-revoke-present-filter-dropped
j461-revoke-err-swallowed2
nv2-count-gt0-intact
nv2-count-gt0-assert-weakened
j461-ctl-must-live-head-bytes
j461-ctl-must-die-complete-state
j461-listsessions-capped
freeze-capped-legacy-caller
push-status-dispatch-arm-dropped
push-status-version-dropped
push-status-phase-dropped
push-status-live-spacing
push-cli-projection-bypassed
push-card-projection-bypassed
push-law-dispatch-arm-dropped
push-law-version-dropped
push-law-phase-dropped
````

````json mutants.json
[
  {
    "id": "j461-detach-observed-reattached-allowed",
    "milestone": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishCleanupFences",
    "subtest": "detach-observed-reattached",
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_cleanup.go",
        "old": "\t\t\tif !detached {\n\t\t\t\treturn errOperatorFinishFence\n\t\t\t}\n\t\t\tcontinue",
        "new": "\t\t\tcontinue"
      }
    ],
    "kind": "kill"
  },
  {
    "id": "j461-write-liverunner-dropped",
    "milestone": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishCleanupFences",
    "subtest": "writer-owner-recheck",
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_cleanup.go",
        "old": "\t\t\tif err := liveRunner(ctx, db, h); err != nil {\n\t\t\t\treturn err\n\t\t\t}\n\t\t\treturn fn(db)",
        "new": "\t\t\treturn fn(db)"
      }
    ],
    "kind": "kill"
  },
  {
    "id": "j461-cleanup-record-ref-dropped",
    "milestone": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishCleanupFences",
    "subtest": "record-ref-changed-between-reads",
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_cleanup.go",
        "old": "json.Unmarshal(step.Receipt, &receipt) != nil || receipt.Ref != j.RecordRef ||",
        "new": "json.Unmarshal(step.Receipt, &receipt) != nil ||"
      }
    ],
    "kind": "kill"
  },
  {
    "id": "j461-cleanup-commit-pushed-dropped",
    "milestone": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishCleanupFences",
    "subtest": "commit-push-mismatch",
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_cleanup.go",
        "old": "j.RecordRef == \"\" || j.Commit.SHA != j.Pushed.SHA",
        "new": "j.RecordRef == \"\""
      }
    ],
    "kind": "kill"
  },
  {
    "id": "j461-cleanup-start-base-dropped",
    "milestone": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishCleanupFences",
    "subtest": "start-base-mismatch",
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_cleanup.go",
        "old": "start.Remote != m.Remote || start.Base != m.Base",
        "new": "start.Remote != m.Remote"
      }
    ],
    "kind": "kill"
  },
  {
    "id": "j461-cleanup-config-dropped2",
    "milestone": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishCleanupFences",
    "subtest": "config-digest-mismatch",
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_cleanup.go",
        "old": "if err != nil || config != m.Commit.Snapshot.Config {",
        "new": "if err != nil || (false && config != m.Commit.Snapshot.Config) {"
      }
    ],
    "kind": "kill"
  },
  {
    "id": "j461-cleanup-manifest-ref-dropped",
    "milestone": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishCleanupFences",
    "subtest": "manifest-ref-mismatch",
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_cleanup.go",
        "old": "j.Pushed.Ref != m.Commit.Snapshot.Branch",
        "new": "false"
      }
    ],
    "kind": "kill"
  },
  {
    "id": "j461-frozen-phase-dropped",
    "milestone": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishCleanupFences",
    "subtest": "targets-version",
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_cleanup.go",
        "old": "frozen.Owner != row.Owner || frozen.Phase != \"observed\" || frozen.Version != 1 ||",
        "new": "frozen.Owner != row.Owner ||"
      }
    ],
    "kind": "kill"
  },
  {
    "id": "j461-step-owner-dropped",
    "milestone": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishCleanupFences",
    "subtest": "detach-owner",
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_cleanup.go",
        "old": "if err != nil || s.Owner != row.Owner {",
        "new": "if err != nil {"
      }
    ],
    "kind": "kill"
  },
  {
    "id": "j461-reserved-version-any",
    "milestone": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishCleanupFences",
    "subtest": "reserved-version",
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_cleanup.go",
        "old": "if s.Phase != \"reserved\" || (s.Version != 1 && s.Version != 2) {",
        "new": "if s.Phase != \"reserved\" {"
      }
    ],
    "kind": "kill"
  },
  {
    "id": "j461-next-order-reversed",
    "milestone": "M1",
    "package": "host/store",
    "test": "TestOperatorFinishCleanupCAS",
    "subtest": "next-oldest",
    "edits": [
      {
        "path": "host/store/operator_finish_cleanup.go",
        "old": "ORDER BY a.created_at,a.id LIMIT 1",
        "new": "ORDER BY a.created_at DESC,a.id LIMIT 1"
      }
    ],
    "kind": "kill"
  },
  {
    "id": "j461-advance-owner-dropped",
    "milestone": "M1",
    "package": "host/store",
    "test": "TestOperatorFinishCleanupCAS",
    "subtest": "advance-wrong-step-owner",
    "edits": [
      {
        "path": "host/store/operator_finish_cleanup.go",
        "old": "WHERE action_id=? AND kind='cleanup' AND identity=? AND owner=? AND phase='reserved' AND version=?",
        "new": "WHERE action_id=? AND kind='cleanup' AND identity=? AND (owner=? OR 1) AND phase='reserved' AND version=?"
      }
    ],
    "kind": "kill"
  },
  {
    "id": "j461-reserve-count-lax",
    "milestone": "M1",
    "package": "host/store",
    "test": "TestOperatorFinishCleanupCAS",
    "subtest": "partial-reserve-count",
    "edits": [
      {
        "path": "host/store/operator_finish_cleanup.go",
        "old": "if n != 3 {",
        "new": "if n < 1 {"
      }
    ],
    "kind": "kill"
  },
  {
    "id": "j461-detach-oldsha-dropped",
    "milestone": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishCleanupFences",
    "subtest": "detach-compares-old-sha",
    "edits": [
      {
        "path": "cmd/ailang-worldd/episode_finish_resume.go",
        "old": "\"update-ref\", \"--no-deref\", \"HEAD\", sha, sha)",
        "new": "\"update-ref\", \"--no-deref\", \"HEAD\", sha)"
      }
    ],
    "kind": "kill"
  },
  {
    "id": "j461-revoke-present-filter-dropped",
    "milestone": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestFinishRevokeSessionIDs",
    "subtest": "absent-id-never-written",
    "edits": [
      {
        "path": "cmd/ailang-worldd/session.go",
        "old": "\t\tids = present\n",
        "new": "\t\t_ = present\n"
      }
    ],
    "kind": "kill"
  },
  {
    "id": "j461-revoke-err-swallowed2",
    "milestone": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestFinishRevokeSessionIDs",
    "subtest": "readback-error",
    "edits": [
      {
        "path": "cmd/ailang-worldd/session.go",
        "old": "if _, found, err := st.ResolveSession(ctx, id); err != nil || found {",
        "new": "if _, found, err := st.ResolveSession(ctx, id); err == nil && found {"
      }
    ],
    "kind": "kill"
  },
  {
    "id": "nv2-count-gt0-intact",
    "milestone": "M1",
    "package": "host/store",
    "test": "TestOperatorFinishCleanupCAS",
    "subtest": "premature-success",
    "edits": [
      {
        "path": "host/store/operator_finish_cleanup.go",
        "old": "AND 2=(SELECT count(*)",
        "new": "AND 0<(SELECT count(*)"
      }
    ],
    "kind": "kill"
  },
  {
    "id": "nv2-count-gt0-assert-weakened",
    "milestone": "M1",
    "package": "host/store",
    "test": "TestOperatorFinishCleanupCAS",
    "subtest": "premature-success",
    "edits": [
      {
        "path": "host/store/operator_finish_cleanup.go",
        "old": "AND 2=(SELECT count(*)",
        "new": "AND 0<(SELECT count(*)"
      },
      {
        "path": "host/store/operator_finish_cleanup_test.go",
        "old": "t.Run(\"premature-success\", func(t *testing.T) { refuse(t, complete) })",
        "new": "t.Run(\"premature-success\", func(t *testing.T) {})"
      }
    ],
    "kind": "live"
  },
  {
    "id": "j461-ctl-must-live-head-bytes",
    "milestone": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishCleanupFences",
    "subtest": "detach-observed-reattached",
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_cleanup.go",
        "old": "operatorFinishRead(g.admin, \"HEAD\", 4096)",
        "new": "operatorFinishRead(g.admin, \"HEAD\", 8192)"
      }
    ],
    "kind": "live"
  },
  {
    "id": "j461-ctl-must-die-complete-state",
    "milestone": "M1",
    "package": "host/store",
    "test": "TestOperatorFinishCleanupCAS",
    "subtest": "",
    "edits": [
      {
        "path": "host/store/operator_finish_cleanup.go",
        "old": "SET state='succeeded',owner=NULL",
        "new": "SET state='failed',owner=NULL"
      }
    ],
    "kind": "kill"
  },
  {
    "id": "j461-listsessions-capped",
    "milestone": "M2",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishCleanupCredentialFreeze",
    "subtest": "",
    "edits": [
      {
        "path": "host/store/credentials.go",
        "old": "limit = -1 // SQLite LIMIT -1 returns the complete set.",
        "new": "limit = MaxListSessions"
      }
    ],
    "kind": "kill"
  },
  {
    "id": "freeze-capped-legacy-caller",
    "milestone": "M2",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishCleanupCredentialFreeze",
    "subtest": "",
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_cleanup.go",
        "old": "ro.ListEpisodeSessions(ctx, row.Episode)",
        "new": "ro.ListSessions(ctx, row.Episode, store.MaxListSessions)"
      }
    ],
    "kind": "kill"
  },
  {
    "id": "push-status-dispatch-arm-dropped",
    "milestone": "M2",
    "package": "host/store",
    "test": "TestOperatorFinishPushStatus",
    "subtest": "dispatched",
    "edits": [
      {
        "path": "host/store/operator_finish_push.go",
        "old": "if j.PushPhase == \"reserved\" && j.PushKey.Version == OperatorFinishPushDispatched {",
        "new": "if false && j.PushPhase == \"reserved\" && j.PushKey.Version == OperatorFinishPushDispatched {"
      }
    ],
    "kind": "kill"
  },
  {
    "id": "push-status-version-dropped",
    "milestone": "M2",
    "package": "host/store",
    "test": "TestOperatorFinishPushStatus",
    "subtest": "admitted",
    "edits": [
      {
        "path": "host/store/operator_finish_push.go",
        "old": "if j.PushPhase == \"reserved\" && j.PushKey.Version == OperatorFinishPushDispatched {",
        "new": "if j.PushPhase == \"reserved\" {"
      }
    ],
    "kind": "kill"
  },
  {
    "id": "push-status-phase-dropped",
    "milestone": "M2",
    "package": "host/store",
    "test": "TestOperatorFinishPushStatus",
    "subtest": "observed-phase",
    "edits": [
      {
        "path": "host/store/operator_finish_push.go",
        "old": "if j.PushPhase == \"reserved\" && j.PushKey.Version == OperatorFinishPushDispatched {",
        "new": "if j.PushKey.Version == OperatorFinishPushDispatched {"
      }
    ],
    "kind": "kill"
  },
  {
    "id": "push-status-live-spacing",
    "milestone": "M2",
    "package": "host/store",
    "test": "TestOperatorFinishPushStatus",
    "subtest": "dispatched",
    "edits": [
      {
        "path": "host/store/operator_finish_push.go",
        "old": "return line + \"the push is admitted until the card expires\"",
        "new": "return line + (\"the push is admitted until the card expires\")"
      }
    ],
    "kind": "live"
  },
  {
    "id": "push-cli-projection-bypassed",
    "milestone": "M2",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "push/dispatched-unproven",
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_runner.go",
        "old": "fmt.Fprintln(out, j.PushStatus(row.V3ID))",
        "new": "fmt.Fprintln(out, \"local commit\", j.Commit.SHA, \"retained; PR confirmation\", row.V3ID, \"verified; the push is admitted until the card expires\")"
      }
    ],
    "kind": "kill",
    "outside": true,
    "expect": "finish-status lost the unproven push"
  },
  {
    "id": "push-card-projection-bypassed",
    "milestone": "M2",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "push/dispatched-unproven",
    "edits": [
      {
        "path": "host/daemon/surface_operator_read.go",
        "old": "line := j.PushStatus(row.V3ID)\n\t\t\t\tstatus.Reason = \"L\" + line[1:]",
        "new": "status.Reason = \"Local commit \" + j.Commit.SHA + \" retained; PR confirmation \" + row.V3ID + \" verified; the push is admitted until the card expires\""
      }
    ],
    "kind": "kill",
    "outside": true,
    "expect": "action status after the dispatched push expired"
  },
  {
    "id": "push-law-dispatch-arm-dropped",
    "milestone": "M2",
    "package": "host/store",
    "test": "finishPushLine_test_2",
    "subtest": "",
    "edits": [
      {
        "path": "design_docs/sketches/operatoraction.ail",
        "old": "if phase == \"reserved\" && version == 2",
        "new": "if false && phase == \"reserved\" && version == 2"
      }
    ],
    "kind": "kill",
    "ailang": true
  },
  {
    "id": "push-law-version-dropped",
    "milestone": "M2",
    "package": "host/store",
    "test": "finishPushLine_test_1",
    "subtest": "",
    "edits": [
      {
        "path": "design_docs/sketches/operatoraction.ail",
        "old": "if phase == \"reserved\" && version == 2",
        "new": "if phase == \"reserved\""
      }
    ],
    "kind": "kill",
    "ailang": true
  },
  {
    "id": "push-law-phase-dropped",
    "milestone": "M2",
    "package": "host/store",
    "test": "finishPushLine_test_3",
    "subtest": "",
    "edits": [
      {
        "path": "design_docs/sketches/operatoraction.ail",
        "old": "if phase == \"reserved\" && version == 2",
        "new": "if version == 2"
      }
    ],
    "kind": "kill",
    "ailang": true
  }
]
````

## 7. Executor and snapshot contract

Execute only the following fence after extracting it to a script with awk. The default mode is the real executor. `PLAN_APPLY_MODE=rehearsal` makes the same fence exercise a fresh base export under `$S/rt-apply/`. The check on HEAD and clean product scopes runs in both modes. The plans may be untracked on the executor. This block applies exactly two incremental patches with `/usr/bin/patch -p1 -E`, runs fast acceptance and writes cumulative SHA-verified snapshots with `DELETED`, `STATUS` and `MANIFEST.sha256`. Real executor logs go to `$HOME/.ailang/state/world-iter462/exec-logs/`, snapshots to `$HOME/.ailang/state/world-iter462/snap/`.

````bash apply
(
set -euo pipefail
export GIT_OPTIONAL_LOCKS=0
B=9ce168900d177209a583cbb14cf249f76f50fc21
WT=/Users/voightkampff/.ailang-slots/ailang-world/world/exec-1
STATE="$HOME/.ailang/state/world-iter462"
S="$STATE/plan-scratch"
PLAN="$WT/design_docs/planned/w-world-address-bar-verbs-v4s11e-sprint-plan.md"
MODE=${PLAN_APPLY_MODE:-executor}
test "$(git -C "$WT" rev-parse HEAD)" = "$B"
test -z "$(git -C "$WT" status --porcelain --untracked-files=all -- cmd host docs app design_docs/sketches design_docs/semantic-laws.json scripts)"
case "$MODE" in
  rehearsal)
    mkdir -p "$S/rt-apply"
    R=$(mktemp -d "$S/rt-apply/run.XXXXXX")
    T="$R/export"
    TOOLS="$R/tools"
    export EXEC_LOG_ROOT="$R/logs"
    SNAPROOT="$R/snap"
    mkdir "$T" "$TOOLS" "$EXEC_LOG_ROOT"
    git -C "$WT" archive "$B" | tar -x -C "$T"
    ;;
  executor)
    T="$WT"
    export EXEC_LOG_ROOT="$STATE/exec-logs"
    mkdir -p "$EXEC_LOG_ROOT"
    TOOLS=$(mktemp -d "$EXEC_LOG_ROOT/tools.XXXXXX")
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
run_apply() {
  for M in M1 M2; do
    fence "diff $M" "$TOOLS/$M.patch"
    (cd "$T" && /usr/bin/patch -p1 -E --dry-run < "$TOOLS/$M.patch") > "$TOOLS/$M.dry-run" 2>&1
    if grep -Eiq 'offset|fuzz|FAILED|reject' "$TOOLS/$M.dry-run"; then
      cat "$TOOLS/$M.dry-run"
      return 1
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
}
run_apply 2>&1 | tee "$EXEC_LOG_ROOT/apply.log"
printf 'FINAL_APPLY_RC 0\n' | tee -a "$EXEC_LOG_ROOT/apply.log"
)
````

The outside controller uses the following commit-time fences. The projected stem selectors are exactly those materialized by `stem-inventory.py` above. They name the complete existing families without a whole cmd or daemon invocation. The final fence also runs the whole guard packages by base fail set.

````bash commit-M1
#!/bin/bash
set -euo pipefail
S="$HOME/.ailang/state/world-iter462/plan-scratch"
. "$S/env.sh"
M=M1
T="$WORKTREE"
if [ "${PLAN_REHEARSE:-0}" = 1 ]; then T="$S/st-$M"; fi
L=$(mktemp -d "$S/commit.$M.XXXXXX")
echo "COMMIT_LOGS $L"
# The stage stem selectors and permanent guard families are in §5.5.
# accept.sh materializes precisely those selectors with the pinned isolated env.
/bin/bash "$S/accept.sh" "$T" "$M" outside
if [ "$M" = M2 ]; then
  /bin/bash "$S/commit-guards.sh" "$T" "$L/guards"
fi
echo "COMMIT_TEST_OK $M"
````

````bash commit-M2
#!/bin/bash
set -euo pipefail
S="$HOME/.ailang/state/world-iter462/plan-scratch"
. "$S/env.sh"
M=M2
T="$WORKTREE"
if [ "${PLAN_REHEARSE:-0}" = 1 ]; then T="$S/st-$M"; fi
L=$(mktemp -d "$S/commit.$M.XXXXXX")
echo "COMMIT_LOGS $L"
# The stage stem selectors and permanent guard families are in §5.5.
# accept.sh materializes precisely those selectors with the pinned isolated env.
/bin/bash "$S/accept.sh" "$T" "$M" outside
if [ "$M" = M2 ]; then
  /bin/bash "$S/commit-guards.sh" "$T" "$L/guards"
fi
echo "COMMIT_TEST_OK $M"
````

````text apply-rehearsal
APPLY_OK M1
ACCEPT_OK M1 fast
SNAPSHOT_FILES M1 status=3 deleted=0 manifest=3
SNAPSHOT_OK M1
ROUNDTRIP_DIFF_OK M1 unfiltered
APPLY_OK M2
ACCEPT_OK M2 fast
SNAPSHOT_FILES M2 status=15 deleted=0 manifest=15
SNAPSHOT_OK M2
ROUNDTRIP_DIFF_OK M2 unfiltered
FINAL_APPLY_RC 0
````

## 8. S11f — the remainder

| Priority | Measured base surface and carry |
|---|---|
| 5. Expired admitted push that never dispatched | 11 lines in the existing selector at `host/store/operator_finish_push.go:34–44`, 19 in the expiry CAS at `host/store/operator_finish_card.go:181–199`, and the admitted-expiry case and its adjacent dispatch race at base `cmd/ailang-worldd/operator_finish_push_test.go:135–143` (9 lines). Reversing the existing `readback/reserved-not-expired` behavior requires lifecycle and status law evidence, a preserved commit and receipt, and a CAS fence for dispatched v2. |
| Definitive push rejection | 11 existing isolated wrapper/shared push lines at `host/worktree/push.go:21–31`. The real rejection fixture is 23 lines at base `cmd/ailang-worldd/operator_finish_push_test.go:182–204`. Capture a typed positive refusal from the existing bounded command boundary, and preserve uncertainty whenever the remote read-back alone is inconclusive. |
| 6. Successor finish | 9-line empty-path fence at `cmd/ailang-worldd/operator_finish_manifest.go:27–35`. Existing HEAD and commit/check evidence require a fresh signed V3 card. |
| 7. Exit evidence | Start with the 24-line in-process runner-lock witness in `cmd/ailang-worldd/operator_service_test.go:401–424`, then N3's 3-line exact-title fence at `cmd/ailang-worldd/operator_finish_readback.go:125–127`, then start-to-PR Chrome with lost reply, reconnect and exact URL. Carry judge-456's first-bar-entry wait and diagnostics, the `newFinishRoute` comment, decided-but-unread Chrome, and the measured double required for `j-app-live-noconnected`. Use three paired base-vs-stage browser timings. |

The figures above are measured base footprint. No S11f implementation or new transition is part of the S11e advance.

## Appendix P. Compiled patches

M1 is incremental against base. M2 is incremental against M1. The controller applies each fence with `/usr/bin/patch -p1 -E`. Product-only scratch trees are byte-compared in §7.

### M1 — Judge-461 behavioural guards (test-only)

````diff M1
--- a/cmd/ailang-worldd/operator_finish_cleanup_fences_test.go
+++ b/cmd/ailang-worldd/operator_finish_cleanup_fences_test.go
@@ -0,0 +1,427 @@
+package main
+
+import (
+	"context"
+	"crypto/sha256"
+	"database/sql"
+	"errors"
+	"fmt"
+	"io"
+	"os"
+	"os/exec"
+	"path/filepath"
+	"runtime"
+	"strings"
+	"testing"
+	"time"
+
+	"github.com/sunholo-data/ailang-world/host/approval"
+	"github.com/sunholo-data/ailang-world/host/approval/approvaltest"
+	"github.com/sunholo-data/ailang-world/host/authority"
+	"github.com/sunholo-data/ailang-world/host/broker"
+	"github.com/sunholo-data/ailang-world/host/daemon"
+	"github.com/sunholo-data/ailang-world/host/hashref"
+	"github.com/sunholo-data/ailang-world/host/store"
+	"github.com/sunholo-data/ailang-world/host/worktree"
+)
+
+type cleanupFenceFixture struct {
+	c                                      runnerConfig
+	h                                      store.OperatorHeartbeat
+	src                                    operatorStartSource
+	db                                     *store.Credentials
+	ctx                                    context.Context
+	row                                    store.OperatorActionRow
+	start                                  store.EpisodeStart
+	key                                    store.OperatorStepKey
+	receipt                                store.OperatorFinishRecordReceipt
+	wt, admin, base, sha, ref, bare, ghLog string
+	git                                    func(...string) string
+}
+
+func newCleanupFenceFixture(t *testing.T) *cleanupFenceFixture {
+	t.Helper()
+	ctx := activationTestContext(t)
+	home, err := filepath.EvalSymlinks(t.TempDir())
+	if err != nil {
+		t.Fatal(err)
+	}
+	gitBin, err := exec.LookPath("git")
+	if err != nil {
+		t.Fatal(err)
+	}
+	repo, tools, workspace := filepath.Join(home, "repo"), filepath.Join(home, "bin"), filepath.Join(home, "ws")
+	for _, path := range []string{tools, workspace} {
+		if err := os.Mkdir(path, 0700); err != nil {
+			t.Fatal(err)
+		}
+	}
+	creds, worldPath := filepath.Join(home, "credentials.db"), filepath.Join(home, "world.db")
+	_, err = store.UpgradeCredentials(creds)
+	if err != nil {
+		t.Fatal(err)
+	}
+	db, err := store.OpenCredentials(creds)
+	if err != nil {
+		t.Fatal(err)
+	}
+	t.Cleanup(func() { db.Close() })
+	world, err := store.Open(worldPath)
+	if err != nil {
+		t.Fatal(err)
+	}
+	t.Cleanup(func() { world.Close() })
+	const episode, branch, now = "cleanup-fences", "finish/fixture", int64(1011)
+	f := &cleanupFenceFixture{
+		c:   runnerConfig{Home: home, UID: os.Getuid(), Credentials: creds, World: worldPath, ToolDirs: []string{tools}, FinishRemotes: []string{fixtureFinishRemote}, Executables: map[string]string{}},
+		src: operatorStartSource{workspace: workspace, clock: func() int64 { return now }},
+		db:  db, ctx: ctx, wt: filepath.Join(workspace, episode), bare: filepath.Join(home, "remote.git"),
+		ref: "refs/heads/" + branch, ghLog: filepath.Join(home, "gh.log"),
+	}
+	writeFinishTestTool(t, &f.c, tools, "gh", "printf '%s\\n' \"$*\" >> "+shellQuote(f.ghLog)+"; exit 96\n")
+	writeFinishTestTool(t, &f.c, tools, "git", "exec "+shellQuote(gitBin)+" \"$@\"\n")
+	f.git = func(args ...string) string {
+		t.Helper()
+		out, err := worktree.RunIsolated(ctx, gitBin, args, []string{"HOME=" + home, "PATH=" + runnerSystemPath, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_OPTIONAL_LOCKS=0", "LC_ALL=C"}, nil)
+		if err != nil {
+			t.Fatal(err)
+		}
+		return strings.TrimSpace(out)
+	}
+	f.git("-c", "init.defaultBranch=main", "init", "-q", repo)
+	f.git("-C", repo, "-c", "user.name=Fixture", "-c", "user.email=fixture@invalid", "commit", "-q", "--allow-empty", "-m", "base")
+	f.base = f.git("-C", repo, "rev-parse", "HEAD")
+	f.git("-C", repo, "remote", "add", "origin", fixtureFinishRemote)
+	f.git("-C", repo, "worktree", "add", "-q", "-b", branch, f.wt, f.base)
+	f.git("-C", f.wt, "-c", "user.name=Fixture", "-c", "user.email=fixture@invalid", "commit", "-q", "--allow-empty", "-m", "finish")
+	f.sha = f.git("-C", f.wt, "rev-parse", "HEAD")
+	f.admin = f.git("-C", f.wt, "rev-parse", "--absolute-git-dir")
+	f.git("clone", "-q", "--local", "--bare", "--", repo, f.bare)
+	f.start = store.EpisodeStart{Schema: "world/episode-start/v1", Episode: episode, Repo: repo, Branch: branch,
+		Preset: store.StartPreset{Name: "fixture", SHA256: strings.Repeat("a", 64)}, Remote: store.StartRemote{Name: "origin", URL: fixtureFinishRemote}, Base: store.StartBase{Branch: "main", SHA: f.base}}
+	initial := store.SessionRow{CredentialID: finishSHA([]byte("initial fixture credential")), EpisodeID: episode, GrantsJSON: "[]", CreatedAt: now, ExpiresAt: now + 300}
+	if err := db.MintSessionWithStart(ctx, initial, &f.start); err != nil {
+		t.Fatal(err)
+	}
+	config := readStartFixtureFile(t, filepath.Join(repo, ".git", "config"))
+	manifest := store.OperatorFinishReview{Store: creds, Episode: episode, Preset: f.start.Preset.Name, Worktree: f.wt, Base: f.start.Base, Remote: f.start.Remote,
+		Commit: store.OperatorLocalCommit{Snapshot: store.OperatorFinishTree{Head: f.base, Branch: f.ref, Config: finishSHA(config)}}}
+	a, err := manifest.Action(1, false)
+	if err != nil {
+		t.Fatal(err)
+	}
+	a.ID = fixtureActionID
+	f.row, f.h = claimCleanupFenceAction(t, ctx, db, a, now)
+	cas := operatorPreparationCAS(f.row)
+	commit := store.OperatorStepKey{Action: cas, Owner: f.row.Owner, Kind: "commit", Identity: a.ID + ":commit", Version: 1}
+	if err := db.ReserveOperatorStep(ctx, commit, now); err != nil {
+		t.Fatal(err)
+	}
+	if err := db.ObserveOperatorStep(ctx, commit, recordFixtureJSON(t, store.OperatorFinishLocalCommit{State: store.OperatorLocalCommitDone, SHA: f.sha})); err != nil {
+		t.Fatal(err)
+	}
+	body, title := "Fixture body", "Fixture finish"
+	scope := broker.FinishApprovalScope{Repository: "fixture/approved", Remote: fixtureFinishRemote, Head: branch, SHA: f.sha, Base: f.start.Base.Branch,
+		TitleSHA256: finishSHA([]byte(title)), BodySHA256: finishSHA([]byte(body)), Draft: true, ExpiresAt: now + 900}
+	scopeText := broker.FormatFinishApprovalScope(scope)
+	_, raw, err := finishVerbRequest(surfaceFinish{ep: episode, sha: f.sha, argv: operatorFinishVerbArgv(episode, a.Options), scope: scope, scopeText: scopeText,
+		title: title, body: body, committer: "Fixture <fixture@invalid>"})
+	if err != nil {
+		t.Fatal(err)
+	}
+	const cardID = "vr-0000000000000001"
+	card := store.OperatorFinishCard{Request: cardID, SHA: f.sha, Bytes: raw, Digest: finishSHA(raw), Challenge: strings.Repeat("b", 64),
+		CreatedAt: now, ExpiresAt: now + int64(approval.VerbRequestLifetime/time.Second)}
+	if err := db.LinkOperatorFinishCard(ctx, cas, f.row.Owner, card, now); err != nil {
+		t.Fatal(err)
+	}
+	f.row, err = db.OperatorAction(ctx, a.ID, now)
+	if err != nil {
+		t.Fatal(err)
+	}
+	cas = operatorPreparationCAS(f.row)
+	decision := hashref.SumSHA256([]byte("fixture decision identity")).String()
+	identity := cardID + "@" + decision
+	pushed := store.OperatorFinishPushed{State: "pushed", Remote: fixtureFinishRemote, Ref: f.ref, SHA: f.sha}
+	pr := store.OperatorFinishPR{ID: "fixture-pr", Number: 7, URL: "https://github.com/fixture/approved/pull/7", State: "OPEN", Draft: true}
+	// The cleanup seam begins after read-back. Inject its typed historical push
+	// and PR receipts, then create the exact immutable World record and heads.
+	f.exec(t, `INSERT INTO operator_action_steps(kind,identity,action_id,phase,version,owner,created_at,receipt)
+		VALUES ('push',?,?,'observed',3,?,?,?), ('pull-request',?,?,'observed',3,?,?,?)`,
+		identity, a.ID, f.row.Owner, now, recordFixtureJSON(t, pushed), identity, a.ID, f.row.Owner, now, recordFixtureJSON(t, pr))
+	record := daemon.EpisodeFinish{Episode: episode, Branch: branch, Base: f.base, Commit: f.sha, Remote: fixtureFinishRemote, Approval: decision, Scope: scopeText, Outcome: "done",
+		PR: daemon.FinishPR{URL: pr.URL, Number: pr.Number, Draft: pr.Draft}}
+	payload := recordFixtureJSON(t, record)
+	obj := store.Object{Hash: hashref.SumSHA256(payload), InterfaceHash: hashref.SumSHA256([]byte(daemon.EpisodeFinishV1)),
+		SemanticID: daemon.EpisodeFinishV1, Provenance: "operator:episode-finish", Payload: payload}
+	if err := world.CommitFinishRecord(ctx, "world/episode-finish/"+episode, "world/episode-finish-used/"+strings.TrimPrefix(decision, "sha256:"), hashref.HashRef{}, obj, false); err != nil {
+		t.Fatal(err)
+	}
+	f.key = store.OperatorStepKey{Action: cas, Owner: f.row.Owner, Kind: "record", Identity: identity}
+	f.receipt = store.OperatorFinishRecordReceipt{Dispatch: store.OperatorFinishDispatch{Action: a.ID, Decision: decision, Scope: scopeText, Push: pushed, PR: pr}}
+	if err := db.AdvanceOperatorFinishRecord(ctx, f.key, f.receipt, nil, now); err != nil {
+		t.Fatal(err)
+	}
+	before := recordFixtureJSON(t, f.receipt)
+	f.receipt.Ref = obj.Hash.String()
+	if err := db.AdvanceOperatorFinishRecord(ctx, f.key, f.receipt, before, now); err != nil {
+		t.Fatal(err)
+	}
+	if err := db.Close(); err != nil {
+		t.Fatal(err)
+	}
+	f.db, err = store.OpenCredentialsReadOnly(creds)
+	if err != nil {
+		t.Fatal(err)
+	}
+	t.Cleanup(func() { f.db.Close() })
+	return f
+}
+
+func claimCleanupFenceAction(t *testing.T, ctx context.Context, db *store.Credentials, a approval.OperatorAction, now int64) (store.OperatorActionRow, store.OperatorHeartbeat) {
+	t.Helper()
+	signer := approvaltest.NewSigner(55)
+	if err := db.EnrolApprover(ctx, store.ApproverRow{Name: "cleanup", Format: "ssh", PublicKey: signer.PublicKey().Blob, EnrolledAt: now - 20}); err != nil {
+		t.Fatal(err)
+	}
+	req := store.OperatorRequest{Action: a, OperationID: strings.Repeat("2", 32), Challenge: sha256.Sum256([]byte(t.Name())), CreatedAt: now - 11, ExpiresAt: now + 589}
+	row, err := db.RequestOperatorAction(ctx, req, req.CreatedAt)
+	if err != nil {
+		t.Fatal(err)
+	}
+	cas := operatorPreparationCAS(row)
+	message, err := approval.OperatorActionMessage(cas.Digest, req.Challenge, req.ExpiresAt)
+	if err != nil {
+		t.Fatal(err)
+	}
+	artifact := signer.Sign(approval.OperatorActionNamespace, message)
+	proof, err := authority.JudgeOperatorAction(ctx, db, authority.OperatorJudgeInput{Action: a, Digest: cas.Digest, BytesDigest: sha256.Sum256(row.Action),
+		Challenge: req.Challenge, CreatedAt: req.CreatedAt, ExpiresAt: req.ExpiresAt, Now: now - 1}, artifact)
+	if err != nil {
+		t.Fatal(err)
+	}
+	row, err = db.ConfirmOperatorAction(ctx, cas, artifact, proof, now-1)
+	if err != nil {
+		t.Fatal(err)
+	}
+	h := store.OperatorHeartbeat{Owner: store.OperatorOwner{Nonce: "cleanup-runner"}, Protocol: store.OperatorRunnerProtocol, Build: "fixture", Readiness: "both", SeenAt: now}
+	h.Owner.Generation, err = db.PutOperatorHeartbeat(ctx, h)
+	if err != nil {
+		t.Fatal(err)
+	}
+	if err := db.ClaimOperatorAction(ctx, operatorPreparationCAS(row), h.Owner, now); err != nil {
+		t.Fatal(err)
+	}
+	row, err = db.OperatorAction(ctx, row.ID, now)
+	if err != nil {
+		t.Fatal(err)
+	}
+	return row, h
+}
+
+func (f *cleanupFenceFixture) exec(t *testing.T, query string, args ...any) {
+	t.Helper()
+	db, err := sql.Open("sqlite", runnerDB(f.c.Credentials))
+	if err != nil {
+		t.Fatal(err)
+	}
+	defer db.Close()
+	if _, err := db.ExecContext(f.ctx, query, args...); err != nil {
+		t.Fatal(err)
+	}
+}
+
+func (f *cleanupFenceFixture) turn(ctx context.Context) error {
+	return (serviceEnv{}).cleanupFinish(ctx, f.c, f.h, f.src)
+}
+
+func (f *cleanupFenceFixture) snapshot(t *testing.T) [5]string {
+	t.Helper()
+	row, err := f.db.OperatorAction(f.ctx, f.row.ID, f.src.clock())
+	if err != nil {
+		t.Fatal(err)
+	}
+	j, err := f.db.ReadOperatorFinishJournal(f.ctx, operatorPreparationCAS(row))
+	if err != nil {
+		t.Fatal(err)
+	}
+	common := filepath.Join(f.start.Repo, ".git")
+	refSnapshot := func(dir string) string {
+		return string(recordFixtureJSON(t, provisionFiles(t, filepath.Join(dir, "refs")))) +
+			serviceFileHash(filepath.Join(dir, "HEAD")) + serviceFileHash(filepath.Join(dir, "packed-refs"))
+	}
+	return [5]string{
+		fmt.Sprintf("%x", finishRecordFixtureFiles(t, f.c.World, f.c.Credentials, filepath.Join(f.wt, ".git"),
+			filepath.Join(f.admin, "HEAD"), filepath.Join(f.admin, "index"), filepath.Join(f.admin, "gitdir"), filepath.Join(f.admin, "commondir"),
+			filepath.Join(f.start.Repo, ".git", "config"))),
+		serviceFileHash(f.ghLog), j.RemoteStatus(row.V3ID, j.PR.Href("fixture/approved"), f.src.clock(), 0, row.State == "succeeded"),
+		refSnapshot(common), refSnapshot(f.bare),
+	}
+}
+
+func (f *cleanupFenceFixture) step(t *testing.T, name string) store.OperatorStepReceipt {
+	t.Helper()
+	step, err := f.db.OperatorStep(f.ctx, store.OperatorStepKey{Action: f.key.Action, Kind: "cleanup", Identity: f.row.ID + ":" + name})
+	if err != nil {
+		t.Fatal(err)
+	}
+	return step
+}
+
+func (f *cleanupFenceFixture) advance(t *testing.T) {
+	t.Helper()
+	if err := f.turn(f.ctx); err != nil {
+		t.Fatal(err)
+	}
+}
+
+func (f *cleanupFenceFixture) refuse(t *testing.T, want error, ctx context.Context) {
+	t.Helper()
+	before := f.snapshot(t)
+	f.refusal(t, want, ctx, &before)
+}
+
+func (f *cleanupFenceFixture) refusal(t *testing.T, want error, ctx context.Context, before *[5]string) {
+	t.Helper()
+	err := f.turn(ctx)
+	if !errors.Is(err, want) || f.snapshot(t) != *before {
+		t.Fatalf("cleanup refusal changed evidence or class: got %v, want %v", err, want)
+	}
+}
+
+// Interleave one exact store read synchronously at its deadline check. The
+// fixture uses a live bounded context and adds no production test hook.
+type cleanupReadContext struct {
+	context.Context
+	method string
+	nth    int
+	hit    func()
+}
+
+func (c *cleanupReadContext) Deadline() (time.Time, bool) {
+	var pcs [8]uintptr
+	frames := runtime.CallersFrames(pcs[:runtime.Callers(2, pcs[:])])
+	for {
+		frame, more := frames.Next()
+		if strings.HasSuffix(frame.Function, "/host/store.(*Credentials)."+c.method) {
+			c.nth--
+			if c.nth == 0 {
+				c.hit()
+			}
+			break
+		}
+		if !more {
+			break
+		}
+	}
+	return c.Context.Deadline()
+}
+
+func TestOperatorFinishCleanupFences(t *testing.T) {
+	f := newCleanupFenceFixture(t)
+	const editReceipt = "UPDATE operator_action_steps SET receipt=? WHERE kind=? AND identity=?"
+	t.Run("record-ref-changed-between-reads", func(t *testing.T) {
+		stale := f.receipt
+		stale.Ref = hashref.SumSHA256([]byte("stale journal reference")).String()
+		f.exec(t, editReceipt, recordFixtureJSON(t, stale), "record", f.key.Identity)
+		var before [5]string
+		ctx := &cleanupReadContext{Context: f.ctx, method: "OperatorStep", nth: 1, hit: func() {
+			f.exec(t, editReceipt, recordFixtureJSON(t, f.receipt), "record", f.key.Identity)
+			before = f.snapshot(t)
+		}}
+		f.refusal(t, store.ErrOperatorConflict, ctx, &before)
+		if ctx.nth != 0 {
+			t.Fatal("record re-read interleave missed")
+		}
+	})
+	t.Run("commit-push-mismatch", func(t *testing.T) {
+		const q = "UPDATE operator_action_steps SET receipt=? WHERE kind='commit' AND action_id=?"
+		f.exec(t, q, recordFixtureJSON(t, store.OperatorFinishLocalCommit{State: store.OperatorLocalCommitDone, SHA: f.base}), f.row.ID)
+		defer f.exec(t, q, recordFixtureJSON(t, store.OperatorFinishLocalCommit{State: store.OperatorLocalCommitDone, SHA: f.sha}), f.row.ID)
+		f.refuse(t, store.ErrOperatorConflict, f.ctx)
+	})
+	t.Run("start-base-mismatch", func(t *testing.T) {
+		const q = "UPDATE episode_starts SET start_json=? WHERE episode=?"
+		changed := f.start
+		changed.Base.SHA = f.sha
+		f.exec(t, q, string(recordFixtureJSON(t, changed)), f.row.Episode)
+		defer f.exec(t, q, string(recordFixtureJSON(t, f.start)), f.row.Episode)
+		f.refuse(t, store.ErrOperatorConflict, f.ctx)
+	})
+	t.Run("config-digest-mismatch", func(t *testing.T) {
+		conf := filepath.Join(f.start.Repo, ".git", "config")
+		before := readStartFixtureFile(t, conf)
+		f.git("-C", f.start.Repo, "config", "user.name", "Other Fixture")
+		defer seedStartFixtureFile(t, conf, before)
+		f.refuse(t, errOperatorFinishFence, f.ctx)
+	})
+	t.Run("manifest-ref-mismatch", func(t *testing.T) {
+		a, manifest, _, err := finishManifestForRow(f.c, f.row)
+		if err != nil {
+			t.Fatal(err)
+		}
+		manifest.Commit.Snapshot.Branch = "refs/heads/other"
+		a.Resolution[1].Value = string(recordFixtureJSON(t, manifest))
+		raw, err := approval.CanonicalOperatorAction(a)
+		if err != nil {
+			t.Fatal(err)
+		}
+		const q = "UPDATE operator_actions SET action=? WHERE id=?"
+		f.exec(t, q, raw, f.row.ID)
+		defer f.exec(t, q, f.row.Action, f.row.ID)
+		f.refuse(t, errOperatorFinishFence, f.ctx)
+	})
+	t.Run("writer-owner-recheck", func(t *testing.T) {
+		const q = "UPDATE operator_runner_state SET owner=?"
+		defer f.exec(t, q, f.h.Owner.Nonce)
+		var before [5]string
+		ctx := &cleanupReadContext{Context: f.ctx, method: "OperatorHeartbeat", nth: 2, hit: func() {
+			f.exec(t, q, "other-live-runner")
+			before = f.snapshot(t)
+		}}
+		f.refusal(t, store.ErrOperatorRunner, ctx, &before)
+		if ctx.nth != 0 {
+			t.Fatal("writer-owner interleave missed")
+		}
+	})
+	f.advance(t) // freeze
+	f.advance(t) // detach dispatched
+	t.Run("targets-version", func(t *testing.T) {
+		const q = "UPDATE operator_action_steps SET version=? WHERE kind='cleanup' AND identity=?"
+		f.exec(t, q, 2, f.row.ID+":targets")
+		defer f.exec(t, q, 1, f.row.ID+":targets")
+		f.refuse(t, store.ErrOperatorConflict, f.ctx)
+	})
+	t.Run("detach-owner", func(t *testing.T) {
+		const q = "UPDATE operator_action_steps SET owner=? WHERE kind='cleanup' AND identity=?"
+		f.exec(t, q, "other-owner", f.row.ID+":detach")
+		defer f.exec(t, q, f.row.Owner, f.row.ID+":detach")
+		f.refuse(t, store.ErrOperatorConflict, f.ctx)
+	})
+	t.Run("reserved-version", func(t *testing.T) {
+		const q = "UPDATE operator_action_steps SET version=? WHERE kind='cleanup' AND identity=?"
+		f.exec(t, q, 3, f.row.ID+":detach")
+		defer f.exec(t, q, 2, f.row.ID+":detach")
+		f.refuse(t, store.ErrOperatorConflict, f.ctx)
+	})
+	t.Run("detach-compares-old-sha", func(t *testing.T) {
+		before := f.snapshot(t)
+		err := finishDetach(func(args ...string) (string, error) {
+			return worktree.RunIsolated(f.ctx, filepath.Join(f.c.ToolDirs[0], "git"), append([]string{"-C", f.wt}, args...),
+				[]string{"HOME=" + f.c.Home, "PATH=" + runnerSystemPath, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "LC_ALL=C"}, nil)
+		}, f.wt, f.base, io.Discard)
+		// The pinned base is a real Git object, but HEAD is now the finish commit.
+		if err == nil || !strings.Contains(err.Error(), "but expected "+f.base) || f.snapshot(t) != before {
+			t.Fatalf("detach ignored the previous OID: %v", err)
+		}
+	})
+	f.advance(t) // detach observed
+	f.advance(t) // revoke dispatched (running the next turn would revoke)
+	t.Run("detach-observed-reattached", func(t *testing.T) {
+		if d, r := f.step(t, "detach"), f.step(t, "revoke"); d.Phase != "observed" || d.Version != 3 || r.Phase != "reserved" || r.Version != 2 {
+			t.Fatalf("wrong replay window: detach=%+v revoke=%+v", d, r)
+		}
+		f.git("-C", f.wt, "symbolic-ref", "HEAD", f.ref)
+		f.refuse(t, errOperatorFinishFence, f.ctx)
+	})
+}
--- a/cmd/ailang-worldd/session_finish_revoke_test.go
+++ b/cmd/ailang-worldd/session_finish_revoke_test.go
@@ -0,0 +1,66 @@
+package main
+
+import (
+	"errors"
+	"io"
+	"path/filepath"
+	"strings"
+	"testing"
+	"time"
+
+	"github.com/sunholo-data/ailang-world/host/store"
+)
+
+// Exercise only the exact-row revoke loop with a generous test budget. The
+// terminal CLI's subprocess and real-time budget are outside this store seam.
+func TestFinishRevokeSessionIDs(t *testing.T) {
+	ctx := activationTestContext(t)
+	creds := filepath.Join(t.TempDir(), "credentials.db")
+	if _, err := store.UpgradeCredentials(creds); err != nil {
+		t.Fatal(err)
+	}
+	db, err := store.OpenCredentials(creds)
+	if err != nil {
+		t.Fatal(err)
+	}
+	defer db.Close()
+	const episode = "cleanup-revoke-fault"
+	id := finishSHA([]byte(episode))
+	if err := db.MintSession(ctx, store.SessionRow{EpisodeID: episode, CredentialID: id, GrantsJSON: "[]", CreatedAt: 1, ExpiresAt: 2}); err != nil {
+		t.Fatal(err)
+	}
+	snapshot := func(t *testing.T) [32]byte { return finishRecordFixtureFiles(t, creds) }
+	t.Run("absent-id-never-written", func(t *testing.T) {
+		ro, err := store.OpenCredentialsReadOnly(creds)
+		if err != nil {
+			t.Fatal(err)
+		}
+		defer ro.Close()
+		before := snapshot(t)
+		if err := revokeSessionIDs(ctx, ro, episode, []string{"absent"}, io.Discard, true); err != nil || snapshot(t) != before {
+			t.Fatalf("replay attempted to revoke an absent ID: %v", err)
+		}
+	})
+	t.Run("readback-error", func(t *testing.T) {
+		// Keep the row in place while the real DELETE returns success. The
+		// second ResolveSession then sees the injected missing budget, so this
+		// pins the read error independently of a still-present boolean.
+		const trigger = "CREATE TRIGGER fixture_no_delete BEFORE DELETE ON session_credentials BEGIN SELECT RAISE(IGNORE); END"
+		credSQL(t, creds, trigger)
+		defer credSQL(t, creds, "DROP TRIGGER fixture_no_delete")
+		readback := &cleanupReadContext{Context: ctx, method: "ResolveSession", nth: 2, hit: func() {}}
+		before := snapshot(t)
+		err := revokeSessionIDs(revokeFaultContext{cleanupReadContext: readback}, db, episode, []string{id}, io.Discard, true)
+		if !errors.Is(err, store.ErrOperatorConflict) || !strings.Contains(err.Error(), store.ErrNoDeadline.Error()) ||
+			readback.nth != 0 || snapshot(t) != before {
+			t.Fatalf("revocation read-back error was lost or changed evidence: %v", err)
+		}
+	})
+}
+
+type revokeFaultContext struct{ *cleanupReadContext }
+
+func (c revokeFaultContext) Deadline() (time.Time, bool) {
+	deadline, ok := c.cleanupReadContext.Deadline()
+	return deadline, ok && c.nth != 0
+}
--- a/host/store/operator_finish_cleanup_test.go
+++ b/host/store/operator_finish_cleanup_test.go
@@ -44,6 +44,36 @@
 	if err != nil {
 		t.Fatal(err)
 	}
+	t.Run("partial-reserve-count", func(t *testing.T) {
+		// A fixture-only trigger suppresses two rows and deletes the third
+		// inside the same statement, reporting one direct INSERT and no durable changes.
+		operatorExec(t, c, `CREATE TRIGGER fixture_skip_cleanup BEFORE INSERT ON operator_action_steps
+			WHEN new.kind='cleanup' AND new.identity NOT LIKE '%:targets' BEGIN SELECT RAISE(IGNORE); END;
+			CREATE TRIGGER fixture_discard_cleanup AFTER INSERT ON operator_action_steps
+			WHEN new.kind='cleanup' BEGIN DELETE FROM operator_action_steps WHERE rowid=new.rowid; END;`)
+		defer operatorExec(t, c, "DROP TRIGGER fixture_skip_cleanup; DROP TRIGGER fixture_discard_cleanup")
+		refuse(t, func() error { return c.ReserveOperatorFinishCleanup(ctx, key, step.Receipt, target, now) })
+	})
+	t.Run("next-oldest", func(t *testing.T) {
+		second := putOperator(t, c, operatorRequest(t, c, 2, "w2", "finish"), 1000)
+		operatorExec(t, c, `UPDATE operator_actions
+			SET state='awaiting-pr-confirmation', owner=?, approved_by='ssh:fixture', artifact=action,
+				v3_id='vr-0000000000000002', created_at=1001 WHERE id=?`, key.Owner, second.ID)
+		secondKey := OperatorStepKey{Action: OperatorCAS{ID: second.ID, Digest: [32]byte(second.Digest), Generation: second.Generation},
+			Owner: key.Owner, Kind: "record", Identity: key.Identity + "-second"}
+		if err := c.AdvanceOperatorFinishRecord(ctx, secondKey, receipt, nil, now); err != nil {
+			t.Fatal(err)
+		}
+		if err := c.AdvanceOperatorFinishRecord(ctx, secondKey, receipt, step.Receipt, now); err != nil {
+			t.Fatal(err)
+		}
+		defer operatorExec(t, c, "DELETE FROM operator_action_steps WHERE action_id=?; DELETE FROM operator_actions WHERE id=?", second.ID, second.ID)
+		before := cardState(t, c)
+		got, err := c.NextOperatorFinishCleanup(ctx)
+		if err != nil || got.ID != cas.ID || cardState(t, c) != before {
+			t.Fatalf("cleanup selector did not read the oldest eligible action: %s, %v", got.ID, err)
+		}
+	})
 	if err := c.ReserveOperatorFinishCleanup(ctx, key, step.Receipt, target, now); err != nil {
 		t.Fatal(err)
 	}
@@ -62,6 +92,12 @@
 		padded := append(append([]byte(nil), step.Receipt...), '\n')
 		refuse(t, func() error { return c.AdvanceOperatorFinishCleanup(ctx, key, padded, pinned.Receipt, "detach", 1) })
 	})
+	t.Run("advance-wrong-step-owner", func(t *testing.T) {
+		const q = `UPDATE operator_action_steps SET owner=? WHERE kind='cleanup' AND identity=?`
+		operatorExec(t, c, q, "other-runner", cas.ID+":detach")
+		defer operatorExec(t, c, q, key.Owner, cas.ID+":detach")
+		refuse(t, func() error { return advance("detach", 1) })
+	})
 	t.Run("stale-target", func(t *testing.T) {
 		padded := append(append([]byte(nil), pinned.Receipt...), '\n')
 		refuse(t, func() error { return c.AdvanceOperatorFinishCleanup(ctx, key, step.Receipt, padded, "detach", 1) })
````

### M2 — Complete credential freeze witness, then dispatched push status

````diff M2
--- a/cmd/ailang-worldd/operator_finish_cleanup_credentials_test.go
+++ b/cmd/ailang-worldd/operator_finish_cleanup_credentials_test.go
@@ -0,0 +1,94 @@
+package main
+
+import (
+	"encoding/json"
+	"fmt"
+	"io"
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
+func TestOperatorFinishCleanupCredentialFreeze(t *testing.T) {
+	f := newCleanupFenceFixture(t)
+	now := f.src.clock()
+	episode := f.row.Episode
+	rows, err := f.db.ListEpisodeSessions(f.ctx, episode)
+	if err != nil || len(rows) != 1 {
+		t.Fatalf("need the initial credential: %+v %v", rows, err)
+	}
+	want := []string{rows[0].CredentialID}
+	const foreignEpisode = "foreign-cleanup"
+	foreign := finishSHA([]byte(foreignEpisode))
+	// The store exposes single-session transactions, with no batch mint API.
+	// Reuse one writer and persist all 501 mappings through the migrated store.
+	if err := runnerWrite(f.c.Credentials, func(db *store.Credentials) error {
+		for i := range store.MaxListSessions {
+			id := finishSHA([]byte(fmt.Sprintf("fixture credential %d", i)))
+			row := store.SessionRow{CredentialID: id, EpisodeID: episode, GrantsJSON: "[]", CreatedAt: now + 1, ExpiresAt: now + 300}
+			if err := db.MintSession(f.ctx, row); err != nil {
+				return err
+			}
+			want = append(want, id)
+		}
+		return db.MintSession(f.ctx, store.SessionRow{
+			CredentialID: foreign, EpisodeID: foreignEpisode, GrantsJSON: "[]", CreatedAt: now, ExpiresAt: now + 300,
+		})
+	}); err != nil {
+		t.Fatal(err)
+	}
+	capped, err := f.db.ListSessions(f.ctx, episode, store.MaxListSessions)
+	if err != nil || len(capped) != store.MaxListSessions {
+		t.Fatalf("bounded list positive control: %d %v", len(capped), err)
+	}
+	f.advance(t) // reserve exact targets through the runner
+	var frozen store.OperatorFinishCleanup
+	err = json.Unmarshal(f.step(t, "targets").Receipt, &frozen)
+	slices.Sort(want[1:])
+	if err != nil || !slices.Equal(frozen.Credentials, want) {
+		t.Fatalf("froze %d credentials, want all %d in exact order: %v", len(frozen.Credentials), len(want), err)
+	}
+	var later string
+	resumedAt := now + 301
+	if err := runnerWrite(f.c.Credentials, func(db *store.Credentials) error {
+		// Use the ID the store resolves as current, and the real resume transaction.
+		_, later, _, err = authority.MintResumed(f.ctx, db, episode, authority.ProfileBinding{},
+			[]broker.Capability{{Effect: "Workspace.Read", Scope: f.wt, ExpiresAt: resumedAt + 300, Budget: 1}},
+			300, resumedAt, io.Discard, store.EpisodeResume{
+				ResumedFrom: store.CurrentEpisodeCredential(&f.start, rows), TTLS: 300,
+				PresetFileSHA256: f.start.Preset.SHA256, ResumedAt: time.Unix(resumedAt, 0).UTC().Format(time.RFC3339),
+			})
+		return err
+	}); err != nil {
+		t.Fatal(err)
+	}
+	f.src.clock = func() int64 { return resumedAt }
+	for range 5 { // dispatch/observe detach, dispatch/observe revoke, complete
+		f.advance(t)
+	}
+	action, err := f.db.OperatorAction(f.ctx, f.row.ID, resumedAt)
+	if err != nil || action.State != "succeeded" || action.TerminalAt != resumedAt || action.Owner != "" {
+		t.Fatalf("exhaustive cleanup did not complete: %+v %v", action, err)
+	}
+	// Check every frozen ID directly, independently of either list function.
+	for _, id := range want {
+		if _, found, err := f.db.ResolveSession(f.ctx, id); found || err != nil {
+			t.Fatalf("finished with frozen credential still present: %s %v %v", id, found, err)
+		}
+	}
+	for id, ep := range map[string]string{later: episode, foreign: foreignEpisode} {
+		row, found, err := f.db.ResolveSession(f.ctx, id)
+		if err != nil || !found || row.EpisodeID != ep {
+			t.Fatalf("cleanup crossed its frozen set: %+v %v %v", row, found, err)
+		}
+	}
+	if f.git("-C", f.wt, "rev-parse", "--verify", "HEAD") != f.sha ||
+		string(readStartFixtureFile(t, filepath.Join(f.admin, "HEAD"))) != f.sha+"\n" {
+		t.Fatal("cleanup did not retain the exact detached commit")
+	}
+}
--- a/cmd/ailang-worldd/operator_finish_push_test.go
+++ b/cmd/ailang-worldd/operator_finish_push_test.go
@@ -114,22 +114,27 @@
 		return func() { p.exec(t, "UPDATE operator_action_steps SET version=1 WHERE kind='push'") }
 	}
 	verified := "Local commit " + j.Commit.SHA + " retained; PR confirmation " + card.Request + " verified; the push is admitted until the card expires"
+	unproven := "local commit " + j.Commit.SHA + " retained; PR confirmation " + card.Request + " verified; push dispatched; outcome unproven, checking the remote without another push"
+	cardUnproven := "L" + unproven[1:]
+	assertRefusal := func(t *testing.T, name string, want error, line string) {
+		t.Helper()
+		before, rows, remote, log := p.state(t), p.cardRows(t), refs(), pushes()
+		wantRemedy := want.Error()
+		var busy operatorFinishBusy
+		if errors.As(want, &busy) {
+			wantRemedy = "operator finish blocked; inspect action status and durable evidence"
+		}
+		err := turn()
+		if !errors.Is(err, want) || p.state(t) != before || p.cardRows(t) != rows || refs() != remote || pushes() != log ||
+			want != store.ErrOperatorMissing && finishRefusal(err) != wantRemedy || reason() != line {
+			t.Fatalf("%s: %v, want %v with no remote write and nothing recorded (%q)", name, err, want, reason())
+		}
+	}
 	refuse := func(name string, want error, setup func() func()) {
 		t.Helper()
 		t.Run("push/"+name, func(t *testing.T) {
-			undo := setup()
-			defer undo()
-			before, rows, remote, log := p.state(t), p.cardRows(t), refs(), pushes()
-			wantRemedy := want.Error()
-			var busy operatorFinishBusy
-			if errors.As(want, &busy) {
-				wantRemedy = "operator finish blocked; inspect action status and durable evidence"
-			}
-			err := turn()
-			if !errors.Is(err, want) || p.state(t) != before || p.cardRows(t) != rows || refs() != remote || pushes() != log ||
-				want != store.ErrOperatorMissing && finishRefusal(err) != wantRemedy || reason() != verified {
-				t.Fatalf("%s: %v, want %v with no remote write and nothing recorded (%q)", name, err, want, reason())
-			}
+			defer setup()()
+			assertRefusal(t, name, want, verified)
 		})
 	}
 	fresh := func() func() { return at(card.CreatedAt + 30) }
@@ -152,14 +157,17 @@
 		presetGit(t, repo, "remote", "set-url", p.start.Remote.Name, "https://github.com/fixture/changed.git")
 		return func() { presetGit(t, repo, "remote", "set-url", p.start.Remote.Name, p.start.Remote.URL); undo() }
 	})
-	refuse("foreign-start-remote", errOperatorFinishUncertain, func() func() {
-		undo, restore := fresh(), dispatched()
+	t.Run("push/foreign-start-remote", func(t *testing.T) {
+		defer fresh()()
+		defer dispatched()()
 		presetGit(t, repo, "push", "-q", p.bare, card.SHA+":refs/heads/"+branch)
-		unset := func() { presetGit(t, repo, "--git-dir="+p.bare, "update-ref", "-d", "refs/heads/"+branch) }
+		defer presetGit(t, repo, "--git-dir="+p.bare, "update-ref", "-d", "refs/heads/"+branch)
 		changed := *p.start
 		changed.Remote.URL = "https://github.com/fixture/other.git"
+		before := p.start
+		defer p.setStart(t, before)
 		p.setStart(t, &changed)
-		return func() { p.setStart(t, p.start); unset(); restore(); undo() }
+		assertRefusal(t, "foreign-start-remote", errOperatorFinishUncertain, cardUnproven)
 	})
 	refuse("busy", operatorFinishBusy(row.ID), func() func() {
 		undo := fresh()
@@ -175,9 +183,40 @@
 		}
 	})
 	// A crash after the write-ahead record and before the push left: no proof, never dispatched again.
-	refuse("dispatched-unproven", errOperatorFinishPushUncertain, func() func() {
-		undo, restore := fresh(), dispatched()
-		return func() { restore(); undo() }
+	t.Run("push/dispatched-unproven", func(t *testing.T) {
+		defer fresh()()
+		defer dispatched()()
+		wt := f.path()
+		admin := presetGit(t, repo, "-C", wt, "rev-parse", "--absolute-git-dir")
+		files := []string{f.c.World, f.creds, filepath.Join(wt, ".git"), filepath.Join(admin, "HEAD"),
+			filepath.Join(admin, "index"), filepath.Join(admin, "gitdir"), filepath.Join(admin, "commondir"),
+			filepath.Join(f.home, "gh-call-log")}
+		before, posts := finishRecordFixtureFiles(t, files...), *p.recordPosts
+		afterExpiry := at(card.ExpiresAt)
+		defer afterExpiry()
+		docs := readStartFixtureFile(t, "../../docs/QUICKSTART.md")
+		_, walkthrough, found := strings.Cut(string(docs), "If the runner already dispatched the push but has yet to observe its receipt,\nthe action card and `")
+		command, walkthrough, separated := strings.Cut(walkthrough, "`\nreport that it is checking the approved remote ref.")
+		_, example, marked := strings.Cut(walkthrough, "<!-- operator-finish-push-unproven-fixture -->\n```text\n")
+		example, _, closed := strings.Cut(example, "\n```")
+		printed := strings.NewReplacer("COMMIT-SHA", j.Commit.SHA, "REQUEST-ID", card.Request).Replace(example)
+		if !found || !separated || command != "ailang-worldd service runner finish-status ACTION-ID" || !marked || !closed || printed != unproven {
+			t.Fatalf("QUICKSTART changed the unproven push example: %q %q", command, example)
+		}
+		cmd := strings.Fields(strings.ReplaceAll(command, "ACTION-ID", row.ID))
+		var out, errOut syncBuffer
+		if rc := runServiceRunner(cmd[3:], &out, &errOut, f.env); rc != exitOK ||
+			!strings.Contains(out.String(), "\n"+unproven+"\n") || errOut.String() != "" {
+			t.Fatalf("finish-status lost the unproven push: rc=%d %q %q (QUICKSTART %q)", rc, &out, &errOut, example)
+		}
+		if got := reason(); got != cardUnproven {
+			t.Fatalf("action status after the dispatched push expired: got %q", got)
+		}
+		afterExpiry()
+		assertRefusal(t, "dispatched-unproven", errOperatorFinishPushUncertain, cardUnproven)
+		if finishRecordFixtureFiles(t, files...) != before || *p.recordPosts != posts {
+			t.Fatal("unproven push changed the worktree, stores or POST count")
+		}
 	})
 	t.Run("push/race-rejected", func(t *testing.T) {
 		defer fresh()()
--- a/cmd/ailang-worldd/operator_finish_route_test.go
+++ b/cmd/ailang-worldd/operator_finish_route_test.go
@@ -56,7 +56,8 @@
 	effectTrace := filepath.Join(f.home, "git-effect-trace")
 	tools := f.c.ToolDirs[0]
 	f.c.FinishRemotes = []string{fixtureFinishRemote}
-	writeFinishTestTool(t, &f.c, tools, "gh", "case \"$1 $2\" in 'auth status') ;; 'label list') printf '[]\\n';; 'repo view') printf 'WRITE\\n';; *) touch "+shellQuote(trace)+"; exit 96;; esac\n")
+	ghCalls := "printf '%s\\n' \"$*\" >> " + shellQuote(filepath.Join(f.home, "gh-call-log")) + "; "
+	writeFinishTestTool(t, &f.c, tools, "gh", ghCalls+"case \"$1 $2\" in 'auth status') ;; 'label list') printf '[]\\n';; 'repo view') printf 'WRITE\\n';; *) touch "+shellQuote(trace)+"; exit 96;; esac\n")
 	writeFinishTestTool(t, &f.c, tools, "git", "for arg; do case \"$arg\" in push|fetch|clone|pull|send-pack|fetch-pack|receive-pack|upload-pack|remote|submodule) touch "+shellQuote(trace)+"; exit 96;; esac; done\n"+
 		"case \" $* \" in *' ls-remote '*) exec "+shellQuote(repo.git)+" --git-dir=/dev/null ls-remote --symref -- "+shellQuote(bare)+" HEAD;; esac\n"+
 		"for arg; do case \"$arg\" in commit-tree|update-ref|read-tree) printf '%s\\n' \"$arg\" >> "+shellQuote(effectTrace)+";; esac; done\n"+
--- a/cmd/ailang-worldd/operator_finish_runner.go
+++ b/cmd/ailang-worldd/operator_finish_runner.go
@@ -404,7 +404,7 @@
 		}
 		fmt.Fprintln(out, j.RemoteStatus(row.V3ID, href, now, expiresAt, row.State == "succeeded"))
 	} else if j.Commit.State == store.OperatorLocalCommitDone && row.State == "awaiting-pr-confirmation" && j.Push != "" {
-		fmt.Fprintln(out, "local commit", j.Commit.SHA, "retained; PR confirmation", row.V3ID, "verified; the push is admitted until the card expires")
+		fmt.Fprintln(out, j.PushStatus(row.V3ID))
 	} else if j.Commit.State == store.OperatorLocalCommitDone && row.State == "awaiting-pr-confirmation" {
 		fmt.Fprintln(out, "local commit", j.Commit.SHA, "retained; PR confirmation", row.V3ID, "issued at /surface/confirm/"+row.V3ID+"; the runner reads it back after a key confirms it")
 	} else if j.Commit.State == store.OperatorLocalCommitDone {
--- a/design_docs/semantic-laws.json
+++ b/design_docs/semantic-laws.json
@@ -24,7 +24,7 @@
     {"source": "design_docs/sketches/approvallaw.ail", "laws": ["revokeRefusal", "enrolRefusal", "approverNameOk", "ceremonyOrigin", "originHostOk"], "test": "host/approval/trustlaw_drift_test.go", "func": "TestTrustLaws"},
     {"source": "design_docs/sketches/approvallaw.ail", "laws": ["publishReconcilable", "pendingPublishes"], "test": "host/broker/trustlaw_drift_test.go", "func": "TestPublishRecoveryLaws"},
     {"source": "design_docs/sketches/approvallaw.ail", "laws": ["operationIdOk"], "test": "host/store/operatorid_drift_test.go", "func": "TestOperatorOperationIDLaw"},
-    {"source": "design_docs/sketches/operatoraction.ail", "laws": ["runnerAvailable", "launchProcessStatus", "startReviewFound", "finishReviewFound", "finishRemoteLine", "finishPRNumber", "mintResolution", "startActionShape", "finishActionShape"], "test": "host/store/operatorderive_drift_test.go", "func": "TestOperatorDerivationLaws"}
+    {"source": "design_docs/sketches/operatoraction.ail", "laws": ["runnerAvailable", "launchProcessStatus", "startReviewFound", "finishReviewFound", "finishPushLine", "finishRemoteLine", "finishPRNumber", "mintResolution", "startActionShape", "finishActionShape"], "test": "host/store/operatorderive_drift_test.go", "func": "TestOperatorDerivationLaws"}
   ],
   "unbound": [
   ],
--- a/design_docs/sketches/operatoraction.ail
+++ b/design_docs/sketches/operatoraction.ail
@@ -344,6 +344,23 @@
   !oversize && decodes && entriesDecode && present && episodeMatches && presetMatches
 }
 
+-- OperatorFinishJournal.PushStatus: the line for a push before observation.
+export func finishPushLine(sha: string, request: string, phase: string, version: int) -> string ! {}
+tests [
+  (("abc", "vr-1", "reserved", 1),
+   "local commit abc retained; PR confirmation vr-1 verified; the push is admitted until the card expires"),
+  (("abc", "vr-1", "reserved", 2),
+   "local commit abc retained; PR confirmation vr-1 verified; push dispatched; outcome unproven, checking the remote without another push"),
+  (("abc", "vr-1", "observed", 2),
+   "local commit abc retained; PR confirmation vr-1 verified; the push is admitted until the card expires")
+]
+{
+  let line = "local commit ${sha} retained; PR confirmation ${request} verified; ";
+  if phase == "reserved" && version == 2
+  then "${line}push dispatched; outcome unproven, checking the remote without another push"
+  else "${line}the push is admitted until the card expires"
+}
+
 -- OperatorFinishJournal.RemoteStatus: the finish line after a verified push.
 export func finishRemoteLine(sha: string, ref: string, request: string, href: string,
                              prState: string, recorded: bool, prPending: bool, prIdSet: bool,
--- a/docs/QUICKSTART.md
+++ b/docs/QUICKSTART.md
@@ -2254,6 +2254,16 @@
 <!-- operator-finish-pushed-fixture -->
 ```text
 local commit COMMIT-SHA pushed to refs/heads/BRANCH; PR confirmation REQUEST-ID verified; pull request pending
+```
+
+If the runner already dispatched the push but has yet to observe its receipt,
+the action card and `ailang-worldd service runner finish-status ACTION-ID`
+report that it is checking the approved remote ref. That check can continue
+after the card expires.
+
+<!-- operator-finish-push-unproven-fixture -->
+```text
+local commit COMMIT-SHA retained; PR confirmation REQUEST-ID verified; push dispatched; outcome unproven, checking the remote without another push
 ```
 
 After the push receipt, the runner looks for the approved pull request. If it
--- a/host/daemon/surface_operator_read.go
+++ b/host/daemon/surface_operator_read.go
@@ -163,7 +163,8 @@
 				status.Reason = "Local commit " + j.Commit.SHA + " retained; PR confirmation " + row.V3ID + " issued at /surface/confirm/" + row.V3ID + "; the runner reads it back after a key confirms it"
 			}
 			if row.State == "awaiting-pr-confirmation" && j.Push != "" {
-				status.Reason = "Local commit " + j.Commit.SHA + " retained; PR confirmation " + row.V3ID + " verified; the push is admitted until the card expires"
+				line := j.PushStatus(row.V3ID)
+				status.Reason = "L" + line[1:]
 			}
 			if (row.State == "awaiting-pr-confirmation" || row.State == "succeeded") && j.PushPhase == "observed" {
 				status.PRHref = j.PR.Href(githubOriginSlug(j.Pushed.Remote))
--- a/host/store/operator_finish_push.go
+++ b/host/store/operator_finish_push.go
@@ -27,6 +27,15 @@
 	OperatorFinishPushDispatched int64 = 2
 )
 
+// PushStatus projects an admitted push before the exact remote ref is observed.
+func (j OperatorFinishJournal) PushStatus(request string) string {
+	line := "local commit " + j.Commit.SHA + " retained; PR confirmation " + request + " verified; "
+	if j.PushPhase == "reserved" && j.PushKey.Version == OperatorFinishPushDispatched {
+		return line + "push dispatched; outcome unproven, checking the remote without another push"
+	}
+	return line + "the push is admitted until the card expires"
+}
+
 // NextOperatorFinishPush is the runner's bounded selector for the push turn (S11, judge-454 N2): an
 // awaiting finish action whose push is reserved and not observed, either never dispatched while its
 // linked card is fresh, or dispatched (any time), for read-only reconciliation.
--- a/host/store/operator_finish_push_status_test.go
+++ b/host/store/operator_finish_push_status_test.go
@@ -0,0 +1,24 @@
+package store
+
+import (
+	"testing"
+)
+
+func TestOperatorFinishPushStatus(t *testing.T) {
+	const prefix = "local commit oid retained; PR confirmation req verified; "
+	for _, tt := range []struct {
+		name, phase, want string
+		version           int64
+	}{
+		{"admitted", "reserved", prefix + "the push is admitted until the card expires", 1},
+		{"dispatched", "reserved", prefix + "push dispatched; outcome unproven, checking the remote without another push", 2},
+		{"observed-phase", "observed", prefix + "the push is admitted until the card expires", 2},
+	} {
+		t.Run(tt.name, func(t *testing.T) {
+			j := OperatorFinishJournal{Commit: OperatorFinishLocalCommit{SHA: "oid"}, PushPhase: tt.phase, PushKey: OperatorStepKey{Version: tt.version}}
+			if got := j.PushStatus("req"); got != tt.want {
+				t.Fatalf("push status = %q, want %q", got, tt.want)
+			}
+		})
+	}
+}
--- a/host/store/operatorderive_drift_test.go
+++ b/host/store/operatorderive_drift_test.go
@@ -43,7 +43,7 @@
 func TestOperatorDerivationLaws(t *testing.T) {
 	all := sketchtest.Load(t, filepath.Join("..", "..", "design_docs", "sketches", "operatoraction.ail"), "sketches/operatoraction")
 	laws := sketchtest.Pick(t, all, "runnerAvailable", "launchProcessStatus", "startReviewFound", "finishReviewFound",
-		"finishRemoteLine", "finishPRNumber", "mintResolution", "startActionShape", "finishActionShape")
+		"finishPushLine", "finishRemoteLine", "finishPRNumber", "mintResolution", "startActionShape", "finishActionShape")
 	n := sketchtest.Replay(t, laws, map[string]sketchtest.Mirror{
 		"runnerAvailable": func(tb testing.TB, a []any) any {
 			h := OperatorHeartbeat{Protocol: int(sketchtest.Int(tb, a, 0)), Build: "build-1",
@@ -100,6 +100,14 @@
 			_, err := h.FinishReview(episode, preset)
 			return err == nil
 		},
+		"finishPushLine": func(tb testing.TB, a []any) any {
+			j := OperatorFinishJournal{
+				Commit:    OperatorFinishLocalCommit{SHA: sketchtest.Str(tb, a, 0)},
+				PushPhase: sketchtest.Str(tb, a, 2),
+				PushKey:   OperatorStepKey{Version: sketchtest.Int(tb, a, 3)},
+			}
+			return j.PushStatus(sketchtest.Str(tb, a, 1))
+		},
 		"finishRemoteLine": func(tb testing.TB, a []any) any {
 			j := OperatorFinishJournal{Commit: OperatorFinishLocalCommit{SHA: sketchtest.Str(tb, a, 0)},
 				Pushed:    OperatorFinishPushed{Ref: sketchtest.Str(tb, a, 1)},
--- a/scripts/verify_ail.sh
+++ b/scripts/verify_ail.sh
@@ -628,7 +628,7 @@
     "countAllowed": 3,
     # row 275 follow-up B: the operator derivations
     "runnerAvailable": 11, "launchProcessStatus": 7, "startReviewFound": 6, "finishReviewFound": 7,
-    "finishRemoteLine": 9, "finishPRNumber": 12, "mintResolution": 3, "startActionShape": 2,
+    "finishPushLine": 3, "finishRemoteLine": 9, "finishPRNumber": 12, "mintResolution": 3, "startActionShape": 2,
     "finishActionShape": 2,
 }
 required = {"%s_test_%d" % (f, i) for f, n in OPERATORACTION_TESTS.items() for i in range(1, n + 1)}
````
