# Sprint S11f — row 243, address-bar verbs V4

## 0. Scope and outcome

**Outcome A, pending the controller's outside gates.** M1 preserves the S11e production bytes and adds behavioural witnesses for judge-462's survivors. M2 expires an admitted push before dispatch using the existing expiry transition. M3 definitive push rejection moves to S11g until its bounded Git classification and additional route/race cost are measured. If a stage cannot meet its gates, cut from the bottom. M1 is undisplaceable.

## 1. Measurements

### 1.1 Base and provenance

| Input | Value |
|---|---|
| Worktree and branch | `/Users/voightkampff/.ailang-slots/ailang-world/world/exec-1`, `sprint/world-iter463-row243-v4s11f` |
| Verified base | `ffbcb1a8c3ad1b10b77402cfbdd3f2ee8744dc91` (S11e merge, CI run 46513488774) |
| Lane | Planner and executor `codex:gpt-6.2-sol`, resolver `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin` |
| Scope sources | S11e §8, judge-462 PASS 82 report and exact specs, quoted iteration-462 **Next** from the unmerged documentation PR #770 |
| Design | V4 r1, quorum r2 PROCEED 3/3, 2026-11-18. §§2.2, 3.1–3.3, 4.3 steps 5–7, 5.4, 6–8, 10–11 and W17/W21/W28 supply the boundaries. |
| Historical evidence | S11c and S11d §8, judge-461 PASS 84, judge-456 PASS 88, and the S11e controller commit commands |

`S=$HOME/.ailang/state/world-iter463/plan-scratch` holds the read-only-base export `rt-base`, cumulative `st-M1` and `st-M2`, instruments and logs. The planner wrote the two plan files only. The controller owns `base/`, its markers, `snap/` and `ctl-*`. Neither a repository ref nor the index is part of planner or executor output.

### 1.2 Size and cut

| Cumulative stage | Scope files | Added | Deleted | Scope total | Increment | Product unfiltered | Sketch +/− | Full unfiltered including plans |
|---|---|---|---|---|---|---|---|---|
| M1 | 3 | 161 | 0 | 161 | 161 | 161 | +0/−0 | 4638 |
| M2 | 17 | 512 | 48 | 560 | 399 | 562 | +19/−9 | 5039 |

The commit-time measure is `git diff -M --numstat ffbcb1a8c3ad1b10b77402cfbdd3f2ee8744dc91 HEAD -- cmd host docs app design_docs/sketches`, followed by the same command with the path filter removed. Archive-equivalent measurement used the recorded base and the changed file list. No rename or deletion is present. The cap is 1,400 changed lines. The unfiltered product total includes the `scripts/verify_ail.sh` pin.

````text numstat-M1
44	0	cmd/ailang-worldd/operator_finish_card_state_test.go
51	0	cmd/ailang-worldd/operator_finish_cleanup_fences_test.go
66	0	host/store/operator_finish_cleanup_test.go
NUMSTAT_TOTAL 161 0 161
````

````text numstat-M2
2	2	cmd/ailang-worldd/operator_finish_card.go
44	0	cmd/ailang-worldd/operator_finish_card_state_test.go
51	0	cmd/ailang-worldd/operator_finish_cleanup_fences_test.go
11	6	cmd/ailang-worldd/operator_finish_push_test.go
85	7	cmd/ailang-worldd/operator_finish_readback_test.go
2	2	cmd/ailang-worldd/operator_finish_runner.go
19	9	design_docs/sketches/operatoraction.ail
13	0	docs/QUICKSTART.md
3	2	host/daemon/surface_operator_read.go
180	0	host/store/operator_finish_admitted_expiry_test.go
18	8	host/store/operator_finish_card.go
66	0	host/store/operator_finish_cleanup_test.go
4	4	host/store/operator_finish_expiry_test.go
11	5	host/store/operator_finish_push.go
1	1	host/store/operator_finish_push_status_test.go
1	1	host/store/operator_finish_push_test.go
1	1	host/store/operatorderive_drift_test.go
1	1	scripts/verify_ail.sh
NUMSTAT_TOTAL 513 49 562
````

### 1.3 Baseline, race budgets and timings

Merge CI run 46513488774 measured 533.8 s for cmd and 508.4 s for daemon. S11d's comparable readings were 618.803 s and 622.945 s. The per-package bound is 900 s at `scripts/verify_go.sh:162`. Added-test limits are 12 s cmd and 10 s daemon. The controller decides on the minimum of up to three complete paired readings and prints every reading with `uptime`. The cmd release budget excludes the unchanged credential witness from both totals. It still prints its paired timing.

| Recorded leg | Time | Go rc | Fail set size | Parser rc | Timeouts |
|---|---|---|---|---|---|
| `cmd-plain` | 586 s | 1 | 11 | 0 | 0 |
| `cmd-race` | PENDING | PENDING | PENDING | PENDING | PENDING |
| `daemon-plain` | 633 s | 1 | 3 | 0 | 0 |
| `daemon-race` | 868 s | 1 | 4 | 0 | 0 |
| `store-plain` | 165 s | 0 | 0 | 0 | 0 |
| `store-race` | 110 s | 0 | 0 | 0 | 0 |
| `verifygate-plain` | 457 s | 1 | 1 | 0 | 0 |
| `broker-plain` | 367 s | 0 | 0 | 0 | 0 |
| `lawratchet-plain` | 2 s | 0 | 0 | 0 | 0 |

`baseline.A.done` `ALL_DONE group A for ffbcb1a8c3ad1b10b77402cfbdd3f2ee8744dc91`. `baseline.B.done` `ALL_DONE group B for ffbcb1a8c3ad1b10b77402cfbdd3f2ee8744dc91`.

`base/*.fails` and the matching raw/parser records are observations, including the 11 real-binary cmd failures and 3 daemon e2e failures. No known-red test or timeout is patched. The controller's baseline driver has no cmd-race leg at `$HOME/.ailang/state/world-iter463/baseline.sh:19–37`. `baseline-cmd-race.sh` is the one-time controller baseline supplement, at the same SHA and with the exact `-skip` used for stage cmd race. Neither gate nor commit re-runs any whole baseline leg.

| Stage | Pair | Side | Package | Uptime | Test-reported seconds |
|---|---|---|---|---|---|
| M1 | 1 | base | cmd/ailang-worldd | 23:44  4 users, load averages: 28.96 34.01 31.14 | `TestOperatorFinishCleanupCredentialFreeze` 5.56, `TestOperatorFinishCleanupFences` 4.49 |
| M1 | 1 | base | host/store | 23:45  4 users, load averages: 29.18 33.01 30.95 | `TestOperatorFinishCleanupCAS` 0.37, `TestOperatorFinishPushStatus` 0.00, `TestOperatorDerivationLaws` 0.06 |
| M1 | 1 | stage | cmd/ailang-worldd | 23:45  4 users, load averages: 27.67 32.55 30.81 | `TestOperatorFinishCleanupCredentialFreeze` 3.48, `TestOperatorFinishCleanupFences` 3.03 |
| M1 | 1 | stage | host/store | 23:45  4 users, load averages: 35.27 33.97 31.42 | `TestOperatorFinishCleanupCAS` 0.22, `TestOperatorFinishPushStatus` 0.00, `TestOperatorDerivationLaws` 0.02 |
| M1 | 2 | base | cmd/ailang-worldd | 23:45  4 users, load averages: 37.89 34.53 31.63 | `TestOperatorFinishCleanupCredentialFreeze` 10.69, `TestOperatorFinishCleanupFences` 3.96 |
| M1 | 2 | base | host/store | 23:46  4 users, load averages: 41.27 35.54 32.06 | `TestOperatorFinishCleanupCAS` 0.84, `TestOperatorFinishPushStatus` 0.00, `TestOperatorDerivationLaws` 0.06 |
| M1 | 2 | stage | cmd/ailang-worldd | 23:46  4 users, load averages: 41.09 35.60 32.10 | `TestOperatorFinishCleanupCredentialFreeze` 9.93, `TestOperatorFinishCleanupFences` 3.02 |
| M1 | 2 | stage | host/store | 23:46  4 users, load averages: 36.71 34.96 31.95 | `TestOperatorFinishCleanupCAS` 0.34, `TestOperatorFinishPushStatus` 0.00, `TestOperatorDerivationLaws` 0.03 |
| M1 | 3 | base | cmd/ailang-worldd | 23:46  4 users, load averages: 36.71 34.96 31.95 | `TestOperatorFinishCleanupCredentialFreeze` 3.44, `TestOperatorFinishCleanupFences` 2.11 |
| M1 | 3 | base | host/store | 23:46  4 users, load averages: 33.95 34.43 31.80 | `TestOperatorFinishCleanupCAS` 0.30, `TestOperatorFinishPushStatus` 0.00, `TestOperatorDerivationLaws` 0.03 |
| M1 | 3 | stage | cmd/ailang-worldd | 23:46  4 users, load averages: 32.59 34.14 31.71 | `TestOperatorFinishCleanupCredentialFreeze` 4.60, `TestOperatorFinishCleanupFences` 3.33 |
| M1 | 3 | stage | host/store | 23:47  4 users, load averages: 30.34 33.61 31.55 | `TestOperatorFinishCleanupCAS` 0.33, `TestOperatorFinishPushStatus` 0.00, `TestOperatorDerivationLaws` 0.01 |
| M2 | 1 | base | cmd/ailang-worldd | 23:47  4 users, load averages: 29.91 33.47 31.52 | `TestOperatorFinishCleanupCredentialFreeze` 3.86, `TestOperatorFinishCleanupFences` 2.38 |
| M2 | 1 | base | host/store | 23:47  4 users, load averages: 29.04 33.23 31.44 | `TestOperatorFinishCleanupCAS` 0.23, `TestOperatorFinishPushStatus` 0.00, `TestOperatorDerivationLaws` 0.02 |
| M2 | 1 | stage | cmd/ailang-worldd | 23:47  4 users, load averages: 27.83 32.91 31.34 | `TestOperatorFinishCleanupCredentialFreeze` 4.91, `TestOperatorFinishCleanupFences` 3.22 |
| M2 | 1 | stage | host/store | 23:47  4 users, load averages: 22.39 30.96 30.69 | `TestOperatorFinishAdmittedExpiry` 0.71, `TestOperatorFinishExpiryDispatchRace` 0.45, `TestOperatorFinishCleanupCAS` 0.36, `TestOperatorFinishPushStatus` 0.00, `TestOperatorDerivationLaws` 0.03 |
| M2 | 2 | base | cmd/ailang-worldd | 23:48  4 users, load averages: 22.30 30.67 30.59 | `TestOperatorFinishCleanupCredentialFreeze` 4.87, `TestOperatorFinishCleanupFences` 3.06 |
| M2 | 2 | base | host/store | 23:48  4 users, load averages: 22.74 30.47 30.52 | `TestOperatorFinishCleanupCAS` 0.19, `TestOperatorFinishPushStatus` 0.00, `TestOperatorDerivationLaws` 0.02 |
| M2 | 2 | stage | cmd/ailang-worldd | 23:48  4 users, load averages: 21.56 30.09 30.38 | `TestOperatorFinishCleanupCredentialFreeze` 2.90, `TestOperatorFinishCleanupFences` 2.07 |
| M2 | 2 | stage | host/store | 23:48  4 users, load averages: 19.71 29.42 30.14 | `TestOperatorFinishAdmittedExpiry` 0.42, `TestOperatorFinishExpiryDispatchRace` 0.28, `TestOperatorFinishCleanupCAS` 0.24, `TestOperatorFinishPushStatus` 0.00, `TestOperatorDerivationLaws` 0.01 |
| M2 | 3 | base | cmd/ailang-worldd | 23:48  4 users, load averages: 19.71 29.42 30.14 | `TestOperatorFinishCleanupCredentialFreeze` 2.63, `TestOperatorFinishCleanupFences` 2.67 |
| M2 | 3 | base | host/store | 23:48  4 users, load averages: 19.69 29.08 30.01 | `TestOperatorFinishCleanupCAS` 0.21, `TestOperatorFinishPushStatus` 0.00, `TestOperatorDerivationLaws` 0.01 |
| M2 | 3 | stage | cmd/ailang-worldd | 23:48  4 users, load averages: 19.69 29.08 30.01 | `TestOperatorFinishCleanupCredentialFreeze` 2.76, `TestOperatorFinishCleanupFences` 2.67 |
| M2 | 3 | stage | host/store | 23:48  4 users, load averages: 18.42 28.50 29.79 | `TestOperatorFinishAdmittedExpiry` 0.54, `TestOperatorFinishExpiryDispatchRace` 0.25, `TestOperatorFinishCleanupCAS` 0.20, `TestOperatorFinishPushStatus` 0.00, `TestOperatorDerivationLaws` 0.02 |

| Stage | Pair | Package | Base total | Stage total | Delta |
|---|---|---|---|---|---|
| M1 | 1 | cmd/ailang-worldd | 10.05s | 6.51s | -3.54s |
| M1 | 1 | host/store | 0.43s | 0.24s | -0.19s |
| M1 | 2 | cmd/ailang-worldd | 14.65s | 12.95s | -1.70s |
| M1 | 2 | host/store | 0.90s | 0.37s | -0.53s |
| M1 | 3 | cmd/ailang-worldd | 5.55s | 7.93s | 2.38s |
| M1 | 3 | host/store | 0.33s | 0.34s | 0.01s |
| M2 | 1 | cmd/ailang-worldd | 6.24s | 8.13s | 1.89s |
| M2 | 1 | host/store | 0.25s | 1.55s | 1.30s |
| M2 | 2 | cmd/ailang-worldd | 7.93s | 4.97s | -2.96s |
| M2 | 2 | host/store | 0.21s | 0.95s | 0.74s |
| M2 | 3 | cmd/ailang-worldd | 5.30s | 5.43s | 0.13s |
| M2 | 3 | host/store | 0.22s | 1.01s | 0.79s |

| Stage | New runner subtest | Race seconds 1 / 2 / 3 |
|---|---|---|
| M1 | `TestOperatorFinishCleanupFences/record-dispatch-push` | 0.06 / 0.07 / 0.07 |
| M1 | `TestOperatorFinishCleanupFences/record-dispatch-pr` | 0.08 / 0.06 / 0.10 |
| M1 | `TestOperatorFinishCleanupFences/start-remote-mismatch` | 0.09 / 0.10 / 0.06 |
| M1 | `TestOperatorFinishCleanupFences/frozen-owner` | 0.13 / 0.14 / 0.17 |
| M1 | `TestOperatorFinishCleanupFences/frozen-sha` | 0.13 / 0.13 / 0.17 |
| M2 | `TestOperatorFinishCleanupFences/record-dispatch-push` | 0.08 / 0.05 / 0.14 |
| M2 | `TestOperatorFinishCleanupFences/record-dispatch-pr` | 0.09 / 0.06 / 0.06 |
| M2 | `TestOperatorFinishCleanupFences/start-remote-mismatch` | 0.10 / 0.06 / 0.11 |
| M2 | `TestOperatorFinishCleanupFences/frozen-owner` | 0.20 / 0.09 / 0.17 |
| M2 | `TestOperatorFinishCleanupFences/frozen-sha` | 0.13 / 0.09 / 0.16 |

| Test with listener-backed timing | Stage | Status and exact selector |
|---|---|---|
| `TestOperatorFinishCardState` | M1, M2 | **PENDING-OUTSIDE**, part of `outside.sh TREE M focused`. Exact go test is `go test -race -v -count=1 -timeout 20m -skip "$CMD_SKIP" -run '^TestOperatorFinishCardState$' ./cmd/ailang-worldd/`. |
| `TestOperatorFinishRouteWorker/readback/reserved-expired` | M2 | **PENDING-OUTSIDE**, same script with `-run '^TestOperatorFinishRouteWorker$'` because stateful fixture siblings must run. The script prints the subtest and whole-worker timings and retains full failing rows. |
| Existing daemon card status tests | M1, M2 | **PENDING-OUTSIDE** paired timing via `go test -race -v -count=1 -timeout 20m -run '^(TestOperatorFinishLinkedCard|TestOperatorFinishCardRejectsForeignPRLink)$' ./host/daemon/`. No new daemon test code. |

`TestOperatorFinishCleanupCredentialFreeze` is retained. The test reuses one writer, and `MintSession` at `host/store/credentials.go:473–479` calls `mintSession`, which opens and commits its own transaction at lines 495–521. No callable batch mint API or transaction parameter exists at this base. The witnessed 501 rows still use the real API under `t.TempDir()`, include the exact ordered IDs, capped-list firing control, each per-ID `ResolveSession` absence and the resumed and foreign survivors, plus exact detached HEAD. The tests exercise the explicit pinned-ID cleanup seam with an injected clock and scoped IDs. They avoid the process progress/time choreography of `TestSessionRevokeByEpisode`. Re-run both previous cap mutants and judge-462's direct 500-row cap. No race-budget credit is claimed from identical witness assertions and the same mint path. Judge-462 measured 13.43 / 15.72 / 4.03 s at load. The current readings below keep the unchanged cost visible.

### 1.4 Production callers

The census mechanically covered all 75 S11d §1.4 rows, the S11e status projection and this stage's expiry site and shared SQL occurrences. Stage M2 broadens the existing SQLite CAS. The sole production caller of `ExpireOperatorFinishCard` remains `expireFinishCard`. Existing local and registry write sites retain their caller counts.

| Census row | Base | M1 | M2 |
|---|---|---|---|
| `request` | 1 | 1 | 1 |
| `judge` | 1 | 1 | 1 |
| `store-confirm` | 1 | 1 | 1 |
| `claim` | 2 | 2 | 2 |
| `private-entry` | 1 | 1 | 1 |
| `local-commit` | 1 | 1 | 1 |
| `attended-commit` | 1 | 1 | 1 |
| `worktree-push` | 1 | 1 | 1 |
| `worktree-push-isolated` | 1 | 1 | 1 |
| `dispatch-push` | 1 | 1 | 1 |
| `dispatch-label` | 2 | 2 | 2 |
| `dispatch-view-pr` | 2 | 2 | 2 |
| `dispatch-create-pr` | 2 | 2 | 2 |
| `create-label-all` | 2 | 2 | 2 |
| `view-pr-all` | 2 | 2 | 2 |
| `create-pr-all` | 2 | 2 | 2 |
| `finish-record` | 1 | 1 | 1 |
| `finish-detach` | 3 | 3 | 3 |
| `finish-revoke` | 2 | 2 | 2 |
| `finish-revoke-seam` | 2 | 2 | 2 |
| `finish-handler` | 1 | 1 | 1 |
| `record-observed` | 1 | 1 | 1 |
| `record-runner` | 1 | 1 | 1 |
| `record-select` | 1 | 1 | 1 |
| `record-dispatch-read` | 2 | 2 | 2 |
| `record-receipt-write` | 1 | 1 | 1 |
| `record-atomic-write` | 1 | 1 | 1 |
| `v3-put` | 2 | 2 | 2 |
| `v3-consume` | 1 | 1 | 1 |
| `card-live-read` | 1 | 1 | 1 |
| `card-live-guard` | 3 | 3 | 3 |
| `card-link` | 1 | 1 | 1 |
| `card-read` | 7 | 7 | 7 |
| `card-select` | 1 | 1 | 1 |
| `finish-select` | 1 | 1 | 1 |
| `label-probe-site` | 2 | 2 | 2 |
| `auth-prepare` | 2 | 2 | 2 |
| `reusable-approval` | 1 | 1 | 1 |
| `poll-verb` | 2 | 2 | 2 |
| `recheck-verb` | 2 | 2 | 2 |
| `decision-read-back` | 2 | 2 | 2 |
| `live-runner` | 12 | 12 | 12 |
| `push-reservation` | 1 | 1 | 1 |
| `read-back-turn` | 1 | 1 | 1 |
| `pre-dispatch-fence` | 3 | 3 | 3 |
| `cancel-unstarted` | 1 | 1 | 1 |
| `verb-request-read` | 6 | 6 | 6 |
| `card-expiry` | 1 | 1 | 1 |
| `expiry-turn` | 1 | 1 | 1 |
| `confirm-href-writer` | 1 | 1 | 1 |
| `confirm-href-template` | 1 | 1 | 1 |
| `consume-finish` | 1 | 1 | 1 |
| `finish-turn` | 1 | 1 | 1 |
| `push-turn` | 1 | 1 | 1 |
| `push-select` | 1 | 1 | 1 |
| `push-begin` | 1 | 1 | 1 |
| `push-observe` | 2 | 2 | 2 |
| `step-observe` | 4 | 4 | 4 |
| `remote-boundary` | 3 | 3 | 3 |
| `remote-ref-parse` | 2 | 2 | 2 |
| `runner-remote-turn` | 1 | 1 | 1 |
| `remote-select` | 1 | 1 | 1 |
| `remote-advance` | 1 | 1 | 1 |
| `exact-ref-read` | 2 | 2 | 2 |
| `verified-card` | 3 | 3 | 3 |
| `episode-revoke-loop` | 1 | 1 | 1 |
| `shared-revoke-loop` | 2 | 2 | 2 |
| `authority-revoke` | 3 | 3 | 3 |
| `cleanup-readback` | 3 | 3 | 3 |
| `cleanup-runner` | 1 | 1 | 1 |
| `cleanup-select` | 1 | 1 | 1 |
| `cleanup-freeze` | 1 | 1 | 1 |
| `cleanup-advance` | 1 | 1 | 1 |
| `cleanup-terminal` | 1 | 1 | 1 |
| `cleanup-sessions` | 1 | 1 | 1 |
| `cleanup-head` | 2 | 2 | 2 |
| `cleanup-state-site` | 1 | 1 | 1 |
| `push-status` | 2 | 2 | 4 |
| `card-expiry-state-site` | 1 | 1 | 1 |
| `admitted-expiry-predicate` | 0 | 0 | 2 |

````text caller-census-controls
M1 CALLER_CENSUS_CONTROL put=1 record-observed=1 push-status=1
M1 CALLERS production-files-changed stage=0 want=0 control=1
M1 CALLERS production-test-hooks added=0 want=0 control=1
M1 SUBPROCESS_AND_CONTEXT_ROOTS_IDENTICAL 86
M1 ISOLATED_RUN_SITES base=4 stage=4
M1 VIEW_PR_DEFINITIONS 1
M1 CALLER_CENSUS_OK
M2 CALLER_CENSUS_CONTROL put=1 record-observed=1 push-status=1
M2 CALLERS production-files-changed stage=5 want=5 control=1
M2 CALLERS production-test-hooks added=0 want=0 control=1
M2 SUBPROCESS_AND_CONTEXT_ROOTS_IDENTICAL 86
M2 ISOLATED_RUN_SITES base=4 stage=4
M2 VIEW_PR_DEFINITIONS 1
M2 CALLER_CENSUS_OK
````

### 1.5 Decisions and premises, settled first

| Premise | Verified fact and stage decision |
|---|---|
| Completing a non-awaiting action may return a stale error | The actual zero-row class is `ErrOperatorConflict` at `host/store/operator_cas.go:159–172`. Schema 10 requires terminal rows to be ownerless at `host/store/operator_schema.sql:23–28`. M1 forges `uncertain`, which retains the owner and can satisfy every record/step predicate except the state guard. |
| Read-back's expiry pin is in the push test | Its actual base location is `cmd/ailang-worldd/operator_finish_readback_test.go:288–301`. The adjacent push-only selector assertion is `cmd/ailang-worldd/operator_finish_push_test.go:140–147`. The former uses the v1 reservation created by the earlier `readback/reserved` sibling. |
| The v1 push is stuck at its card deadline | Measured with a real admitted reservation. Both `NextOperatorFinishPush` and `NextOperatorFinishCard` returned `ErrOperatorMissing`, the expiry CAS returned `ErrOperatorConflict`, state remained awaiting, step reserved v1. Witness and bare-Git probe in `rt-base-probes.out`. Base source at `host/store/operator_finish_push.go:42–53` and `host/store/operator_finish_card.go:167–198`. |
| The 501 witness needs a newly uncapped read or a batch writer | The cleanup runner already uses `ListEpisodeSessions` at `cmd/ailang-worldd/operator_finish_cleanup.go:103`. The test already reuses one writer. Each mint has the independent transaction above. The existing assertions and default journal path are retained. |
| The cited real rejection case is near line 182 | At this base lines 185–220 are the unproven dispatch and QUICKSTART row. The real race-induced rejection is `cmd/ailang-worldd/operator_finish_push_test.go:221–243`, driven by a real private bare object and Git shim at lines 59–70. |
| The baseline has every whole comparison | `baseline.sh:19–37` has no cmd-race. Add the one-time baseline above before the whole comparison, outside the sandbox. |
| New lifecycle vocabulary or migration required | Schema 10 already admits `finish` and `expired` at `host/store/operator_schema.sql:2–29`, and the existing `push`, `commit` and `v3-card` steps and reserved v1/2 at lines 48–61. Schema user_version stays 11 at `host/store/credentials.go:52`. No new step, receipt, state, transition, migration or restart note. |
| Status law and lifecycle law | M1 changes zero sketch lines. M2 replaces the projection definition at base `design_docs/sketches/operatoraction.ail:347–362`, adding the `expired` argument, three inline cases and branches for expired before admission and after admission. The existing confirmed v1 and dispatched v2 lines remain. `allowed` at lines 157–213 and `countAllowed` remain unchanged with 10 finish transitions. The existing binding in `design_docs/semantic-laws.json:27` names the same law and drift test. The pin at `scripts/verify_ail.sh:631` becomes six named examples. No new exported pure Go function. |

M2 stage lines 347–372 hold the revised function. The zero-context diff replaces base lines 347–348, 350, 352, 354–355, 358 and 360–361 with stage lines 347–348, 350, 352, 354–361, 364 and 366–371. The unchanged finish count is pinned at base lines 247–257.

The pinned `$HOME/.pinned-ailang/v0.64.1/ailang prompt` was run and read before editing the sketch. `rt-prompt` records the reference. The deliberate function uses the existing block-body syntax and named inline string fixtures as the executable verification for byte-exact renderer text. Both Go drift tests and the pinned types/Z3/inline gate run on M2.

## 2. Milestones and gates

| Order | Milestone | Required evidence |
|---|---|---|
| M1 | Judge-462 behavioural gaps. Test-only. | Seven cleanup store rows, five runner rows, one daemon card through a real listener, three credential cap kills and one must-live control. Release returns the exact outside ledger on any failure. |
| M2 | Admitted-undispatched push expires. | Pristine stuck witness, linked v1 expiry, four malformed-reservation negatives, v2 reconciliation, two ordered CAS wins and a concurrent CAS, CLI and card projection, literal QUICKSTART command, both kinds of law evidence. |
| S11g | Definitive push rejection, successor finish, remaining end-to-end carries. | §8 records sizes and prerequisites in order. |
| Blast radius | Compile tests, native and Linux vet, gofmt, caller census, guards, exact stems. | §4 and §6. |

## 3. Operator output

M1 changes zero production, goldens or surface assets. In M2 the runner turns the following card/status pair from `awaiting-pr-confirmation` to `expired` when the reservation never dispatched. Before the turn it is still the admitted durable status.

| Timing | CLI reason, after the `finish action ACTION-ID STATE` header |
|---|---|
| Before expiry is recorded | `local commit COMMIT-SHA retained; PR confirmation REQUEST-ID verified; the push is admitted until the card expires` |
| After admitted v1 expires | `local commit COMMIT-SHA retained; PR confirmation REQUEST-ID expired after the push was admitted; no push was dispatched and the commit stays local` |
| After a dispatched v2 card's deadline | `local commit COMMIT-SHA retained; PR confirmation REQUEST-ID verified; push dispatched; outcome unproven, checking the remote without another push` |

The action card capitalizes the same projected string. It shows the durable state and removes the confirmation link. The local commit and its linked V3 ID, approval, card receipt and reserved push step remain. The World app still needs successor finish before it can offer a new review for a worktree whose current changes are already committed. No direct dispatch or new refusal remedy is added in M2.

The atomic change reuses `awaiting-pr-confirmation → expired`. Design r1 §2.2 at lines 68–72 preserves ownership through heartbeat and lock boundaries. §3.1 at lines 78–85 calls for durable CAS and exact effect identity. §3.2 at lines 87–101 preserves durable preparation at expiry. §3.3 at lines 113–117 separates expired review from dispatched effects and pins exact ref/record/detach/revoke evidence. §4.3 steps 5–7 at lines 148–150 retain the local commit and reconcile already-issued effects. §5.4 at lines 263–277 and §6 at lines 330–338 require positive admission and replay resistance. W17, W21 and W28 at lines 712–716, 736–740 and 778–782 locate the approval/record boundaries.

The selector adds expired admitted v1 to the same expiry turn after exact card selection. The action CAS repeats the single shared SQL predicate within the update. A push row can pass only if reserved v1 under the action owner and keyed to the exact approved V3 decision. Exact identity is unique under schema 10. Any extra or malformed push or already-dispatched v2 blocks expiry. Consumed approvals remain in V3 history because the prune at `host/store/verb_requests.go:144` only targets expired unconsumed requests. Dispatch from v1 uses the existing action state/owner/generation before its own version increment at `host/store/operator_finish_push.go:61–79`. If expiry wins, the action generation changes and the owner is removed, so a previously read dispatch CAS refuses. If dispatch wins, its v2 write blocks the expiry SQL. No new write caller or remote effect is added.

`TestOperatorFinishRouteWorker/readback/reserved-expired` reads the command and example from `docs/QUICKSTART.md`, substitutes its exact IDs, executes the printed `ailang-worldd service runner finish-status ACTION-ID` through the real CLI entry and verifies both real daemon card representations. The walkthrough uses an already-admitted v1 signed via a real V3 ceremony. The worker fixture injects the clock and the activation test budget at base `cmd/ailang-worldd/operator_activation_test.go:25–52`. The row compares the record state, actual refs, admin files, V3 receipt, World bytes, counters and gh log before and after the expiry. It restores only the test fixture's action checkpoint so the existing downstream push rows can run.

## 4. Acceptance, timing and fail sets

| Gate | Command and verdict rule |
|---|---|
| Sandbox-safe acceptance | `/bin/bash "$S/accept.sh" "$S/st-M1" M1 fast`, same for M2. Uses explicit safe selectors and the sticky temporary parent. |
| Focused outside | `/bin/bash "$S/outside.sh" "$S/st-M1" M1 focused`, then M2. Exact §5.5 names, recorded fail sets for unchanged existing failures only, paired cmd/daemon race with captured subtest failures, real-listener mutants and whole guards. |
| Whole outside | `/bin/bash "$S/outside.sh" "$S/st-M2" M2 whole`. Run cmd and daemon plain and race with `-timeout 45m`, store plain and race with `-timeout 20m`. Every cmd race leg carries the exact skip below. Compare to the corresponding existing `base/<leg>.fails` by set difference. Cmd-race baseline supplement first if absent. |
| Inherited Chrome | `/bin/bash "$S/outside.sh" "$S/st-M1" M1 chrome` and M2. Only inventoried browser/Chrome tests, three paired base/stage readings, exact logs and uptimes. No S11f Chrome test. The base `.github/` search has zero `WORLD_CHROME` hits, with 10 `go test` lines in `.github/workflows/ci.yml` as control. |
| Commit guard summary | `/bin/bash "$S/commit-guards.sh" TREE LOGDIR M outside`. Stage command retains a separate raw rc and interpreted guard rc. One `.rc` per guard. All runs are attempted and summary always shows missing entries as `NOT-RUN`. Any red or missing entry exits nonzero. |

The direct whole-package commands below run in the pinned, isolated environment from `env.sh`. `outside.sh whole` supplies the exact flags and corresponding fail-set checks.

- **PENDING — controller to measure:** `go test -count=1 -timeout 45m ./cmd/ailang-worldd/` against `base/cmd-plain.fails`.
- **PENDING — controller to measure:** `go test -count=1 -timeout 45m -race -skip "$CMD_SKIP" ./cmd/ailang-worldd/` against `base/cmd-race.fails`.
- **PENDING — controller to measure:** `go test -count=1 -timeout 45m ./host/daemon/` against `base/daemon-plain.fails`.
- **PENDING — controller to measure:** `go test -count=1 -timeout 45m -race ./host/daemon/` against `base/daemon-race.fails`.
- **PENDING — controller to measure:** `go test -count=1 -timeout 20m ./host/store/` and `go test -count=1 -timeout 20m -race ./host/store/` against `base/store-plain.fails` and `base/store-race.fails`.

Whole results come from Go fail sets against the recorded pristine tests. A timeout, broken compile, missing summary or nonzero Go rc with an empty set is an instrument failure. The interpreter and broker subprocess gate use the pins in `env.sh`. Go legs isolate AILANG caches with fresh short paths and never use `GOFLAGS=-json`. The named subprocess guard uses `go test -count=1 -timeout 20m -v -run '^TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential$' ./host/broker/`. No new subprocess site, PATH shim, real gh account, live remote, real service, or additional production context root is needed. The short guard paths are dedicated disposable `g.*` siblings under the iteration scratch root. Their state/cache paths are 58 bytes and sticky `TMPDIR` is 60. The long-lived stages and logs are under `plan-scratch`.

| Stage | Guard | Local rc | Raw output |
|---|---|---|---|
| M1 | broker-named | 77 | Outside |
| M1 | broker-plain | 77 | Outside |
| M1 | derivation | 0 | /Users/voightkampff/.ailang/state/world-iter463/plan-scratch/rt-gates.M1.rB5iMJ/guards/derivation.raw |
| M1 | lawratchet-plain | 0 | /Users/voightkampff/.ailang/state/world-iter463/plan-scratch/rt-gates.M1.rB5iMJ/guards/lawratchet-plain.raw |
| M1 | lifecycle | 0 | /Users/voightkampff/.ailang/state/world-iter463/plan-scratch/rt-gates.M1.rB5iMJ/guards/lifecycle.raw |
| M1 | semantic-arms | 0 | /Users/voightkampff/.ailang/state/world-iter463/plan-scratch/rt-gates.M1.rB5iMJ/guards/semantic-arms.raw |
| M1 | semantic-share | 0 | /Users/voightkampff/.ailang/state/world-iter463/plan-scratch/rt-gates.M1.rB5iMJ/guards/semantic-share.raw |
| M1 | verifygate-plain | 77 | Outside |
| M2 | broker-named | 77 | Outside |
| M2 | broker-plain | 77 | Outside |
| M2 | derivation | 0 | /Users/voightkampff/.ailang/state/world-iter463/plan-scratch/rt-gates.M2.8i9e6Y/guards/derivation.raw |
| M2 | lawratchet-plain | 0 | /Users/voightkampff/.ailang/state/world-iter463/plan-scratch/rt-gates.M2.8i9e6Y/guards/lawratchet-plain.raw |
| M2 | lifecycle | 0 | /Users/voightkampff/.ailang/state/world-iter463/plan-scratch/rt-gates.M2.8i9e6Y/guards/lifecycle.raw |
| M2 | semantic-arms | 0 | /Users/voightkampff/.ailang/state/world-iter463/plan-scratch/rt-gates.M2.8i9e6Y/guards/semantic-arms.raw |
| M2 | semantic-share | 0 | /Users/voightkampff/.ailang/state/world-iter463/plan-scratch/rt-gates.M2.8i9e6Y/guards/semantic-share.raw |
| M2 | verify-ail | 0 | /Users/voightkampff/.ailang/state/world-iter463/plan-scratch/rt-gates.M2.8i9e6Y/guards/verify-ail.raw |
| M2 | verifygate-plain | 77 | Outside |

````text static-guards
M1 build rc=0
M1 test-compile rc=0
M1 vet-native rc=0
M1 vet-linux rc=0
M2 build rc=0
M2 test-compile rc=0
M2 vet-native rc=0
M2 vet-linux rc=0
````

Whole cmd/daemon comparisons, listener rows and Chrome remain **UNINFORMATIVE UNDER SANDBOX**. The first selector drafts exposed the existing `TestOperatorCardAssets` and `TestOperatorFinishCardRejectsForeignPRLink` listeners. The outside retest is `go test -count=1 -timeout 20m -v -run '^(TestOperatorCardAssets|TestOperatorFinishCardRejectsForeignPRLink)$' ./host/daemon/`, included in the exact per-stage inventory. The initial malformed judge selector also reached the route worker listener. The outside worker retest is `go test -count=1 -timeout 20m -v -run '^TestOperatorFinishRouteWorker$' ./cmd/ailang-worldd/`. Fast acceptance excludes all three listener roots. Pre-executor failures and non-control mutant survivors go back to the planner with the full ledger. Release requires all applicable outside gates.

## 5. Branch traces and mutation gates

### 5.1 M1 — judge-462's behavioural gaps

| Exact judge ID | Behavioural witness | What changes in the fixture before the refusal snapshot |
|---|---|---|
| `j462-ctl-must-die-stateguard` | `TestOperatorFinishCleanupCAS/complete-not-awaiting` | Owner and observed record/detach/revoke match while action is `uncertain`. |
| `j462-action-digest-lax` | `TestOperatorFinishCleanupCAS/reserve-wrong-action-digest` | Only key digest differs. The record and evidence remain valid. |
| `j462-complete-step-receipt-lax` | `TestOperatorFinishCleanupCAS/complete-step-receipt` | Revoke receipt differs in bytes, same observed v3 state. |
| `j462-complete-step-version-lax` | `TestOperatorFinishCleanupCAS/complete-step-version` | Revoke is observed v2 with the same bytes. |
| `j462-next-record-version-dropped` | `TestOperatorFinishCleanupCAS/next-record-version` | Only record is observed v2, so the selector must report missing. |
| `j462-adv-targets-version-dropped` | `TestOperatorFinishCleanupCAS/advance-targets-version` | Targets stay observed and exact at v2 instead of v1, detach still reserved v1. |
| `j462-adv-detach-receipt-eq-dropped` | `TestOperatorFinishCleanupCAS/advance-detach-receipt` | Observed detach v3 has different bytes before the revoke advance. |
| `j462-receipt-dispatch-push-dropped` | `TestOperatorFinishCleanupFences/record-dispatch-push` | Alter only the historical dispatch's prior SHA to the actual fixture base. Journal and exact World record still match. |
| `j462-receipt-dispatch-pr-dropped` | `TestOperatorFinishCleanupFences/record-dispatch-pr` | Alter only the historical dispatch's PR ID, distinct from the World report fields. |
| `j462-start-remote-dropped` | `TestOperatorFinishCleanupFences/start-remote-mismatch` | Change only the start remote URL. Mutant crosses into the later Git config fence and refuses with a different class. The exact early runner conflict is the behavioural pin. |
| `j462-pinned-sha-dropped` | `TestOperatorFinishCleanupFences/frozen-sha` | Both effects are observed. Alter all cleanup receipts to the valid fixture base OID and retain exact detached HEAD at the finished OID. |
| `j462-frozen-owner-dropped` | `TestOperatorFinishCleanupFences/frozen-owner` | Both effects are observed and matching. Alter the owner of the targets step only. Completion CAS ignores that step, so this witness distinguishes the runner guard. |
| `j462-card-state-widened` | `TestOperatorFinishCardState` | A real daemon reads an owned `uncertain` action with typed historical push/PR/record evidence, no PR/confirmation link. It must keep its non-awaiting reason without advertising admission. |

Store refusals use `ErrOperatorConflict` or `ErrOperatorMissing` as appropriate and compare the entire migrated store file for new rows. Runner rows use the S11e five-part snapshot including both DBs/sidecars, effective local status, exact admin files/refs, registry heads, credential and counter records and fake gh log. The state/owner for the forged fixture is chosen before the comparison. The close of the fixture World writer makes it available to the daemon without changing the registered heads. All judge edits are anchored to the exact base bytes with a positive control in `anchors-M1.log`.

### 5.2 M2 — expiry before dispatch

| Branch or edge | Named witness and observation |
|---|---|
| Just expired approved v1 | `TestOperatorFinishAdmittedExpiry/admitted`. Selection is read-only, dispatch selector is empty, the real expiry CAS changes exactly the action state/owner/time/generation and preserves step and V3 evidence. |
| Wrong phase, owner, identity or decision | `TestOperatorFinishAdmittedExpiry/observed-v1`, `wrong-owner`, `wrong-identity`, `non-approved-decision`. Both selector and CAS refuse with their own classes and identical store bytes. |
| Dispatch wins | `TestOperatorFinishExpiryDispatchRace/dispatch-wins`. Dispatch samples the last valid second, expiry samples the exact deadline. CAS rejects a dispatched step with unchanged store. Selector for push still offers read-only reconciliation. |
| Expiry wins | `TestOperatorFinishExpiryDispatchRace/expiry-wins`. Begin with the earlier timestamp and original action generation refuses with unchanged store after expiry CAS. |
| Simultaneous callers | `TestOperatorFinishExpiryDispatchRace/concurrent`. Channel barrier for two goroutines, one real SQLite store and its single connection. Exactly one statement succeeds and the other returns `ErrOperatorConflict`. Verify durable winner evidence and replay the refusal against the exact post-race file. |
| New status, old no-push status, old dispatched line | `TestOperatorDerivationLaws` invokes actual Go. AILANG `finishPushLine_test_4`, `_5`, `_6` pin the same lines in the executable sketch. |
| Full expired state CLI and card | `TestOperatorFinishRouteWorker/readback/reserved-expired`. Whole worker supplies the prerequisites, then the table and HTML card show the state and the exact QUICKSTART output. Resumed status polling refuses another turn with state and reason unchanged. |

| Pending listener mutant | Fixture audit |
|---|---|
| `j462-card-state-widened` | Real migrated World and credentials DBs, approved canonical action, valid fixture ID, two local Git commits, linked admin paths, local bare clone, typed push/PR/record receipts with matching identities and owners. Both World heads already exist and the initial writer is closed before `daemon.New`. The explicit `http://localhost:7644` fixture origin and request Host match the real mux approval guard at `host/daemon/surface_approve.go:59–85`. No required network object or missing worktree ref. |
| `expiry-cli-projection-bypassed` | Whole route test. `newFinishRoute` makes the linked worktree, private bare clone, migrated stores and signed local action. The local runner commits using the fixture review before `probe.card`; the real daemon inserts the V3 request and decision objects, which `readback/reserved` reads by exact ref. The frozen v1 step exists, and the test checks it before expiry. The test has the pinned runner record, plist, log and binary under fixture HOME before executing the printed CLI command. |
| `expiry-card-projection-bypassed` | Same route, same files and refs. Status JSON and HTML are read from the real mux. Git reads the valid admin dir, the local reviewed commit and the actual refs in the bare clone. No push has occurred. The later route's `push/race-rejected` produces its distinct non-ancestor OID via `commit-tree` in the same bare DB. It does not assume the OID was cloned from the worktree. |

The outside controller runs the whole worker for both projection mutants. Selecting only `/readback/reserved-expired` skips the dependent `card/*` and `readback/reserved` work and would be instrument failure. The fake Git redirects approved fixture effects to the local bare repo. Fake gh outputs use the production structure parsed at `cmd/ailang-worldd/episode_finish_dispatch.go:140–186` and existing `operator_finish_remote_test.go`, with the fixture HOME and scrubbed environment. The socket-free rehearsal logs are a fixture audit only. Both unedited witnesses passed. In a separate shadow copy each pending edit reached and failed its specific named assertion, as recorded in `rt-shadow-mutants.out`. No listener evidence was credited from either audit. All named listener mutants remain **PENDING-OUTSIDE** even if the same test body succeeds in that audit.

### 5.3 Equivalence and must-live

No production guard is removed and no survivor needs an equivalence or redundancy claim. The early start remote guard is killed by the asserted refusal class even though the downstream config fence also prevents effects. Comment punctuation and SQL spacing are must-live controls. The 501 test's ordinary 500-result assertion and three distinct cap edits are firing positive controls.

### 5.4 Existing tests and helpers edited

| Stage | File | Adjustment |
|---|---|---|
| M1 | `host/store/operator_finish_cleanup_test.go` | Seven exact store rows and SHA-256 evidence for new refusals. Original logical snapshot assertions stay in place, including the fixture trigger row whose no-op statement increments file bookkeeping. |
| M1 | `cmd/ailang-worldd/operator_finish_cleanup_fences_test.go` | Five independent runner fences, restore detached HEAD after the existing negative, drive the real revoke observation for terminal assertions, and close the fixture's World writer after its record is committed. |
| M2 | `host/store/operator_finish_expiry_test.go` | Former `reserved-not-offered` now pins the intended split. A fresh admitted push is not offered for expiry and an expired admitted push is offered. Existing forged foreign reservation refusal remains. |
| M2 | `host/store/operator_finish_push_test.go` | `admitted-once` still prohibits a second fresh reservation/readback, and now expects expiry selection at the deadline. |
| M2 | `host/store/operator_finish_push_status_test.go` | Pass false for the old three row inputs. Their exact expected strings remain. |
| M2 | `host/store/operatorderive_drift_test.go` | Replay the extra law argument and all six examples. Existing drift rows remain. |
| M2 | `cmd/ailang-worldd/operator_finish_readback_test.go` | Replace the stuck-case terminal expectation. Keep admitted pre-turn checks, assert exact terminal evidence and both status outputs, then restore the action checkpoint for existing route siblings. |
| M2 | `cmd/ailang-worldd/operator_finish_push_test.go` | `push/expired` drives the push-only seam, preserving the existing missing/no-effects assertions even though the full turn now owns expiry. Other rows still call the original full turn. |

| Fixture commit call reachable from new rows | Explicit identity |
|---|---|
| `newCleanupFenceFixture` base and finish commits, base lines 92 and 96 | Each `git -C DIR -c user.name=Fixture -c user.email=fixture@invalid commit -q --allow-empty -m base\|finish`. Inherited calls. |
| `TestOperatorFinishRouteWorker` foreign HEAD, base `operator_finish_route_test.go:417–418` | `git -c user.name=Fixture -c user.email=fixture@invalid commit-tree TREE -p BASE -m 'new fixture HEAD'`. Inherited. |
| Read-back F6 commit cases, base `operator_finish_readback_test.go:217–224` | `git -c user.name=Fixture -c user.email=fixture@invalid commit -q --allow-empty --no-verify -m SUBJECT` for both title cases. Inherited. |
| Route fixture repository init, base `session_new_test.go:41–44` | `git -C DIR -c user.name=se -c user.email=se@example.invalid commit -q --allow-empty -m init`. Inherited identity. |
| Route fixture setup, base `preset_test.go:48–57` | `git -c user.name=test -c user.email=test@example.invalid commit -q --allow-empty -m feature`. Inherited identity. |
| Bare rejection oid at base `operator_finish_push_test.go:60` | `git -c user.name=Fixture -c user.email=fixture@invalid --git-dir=BARE commit-tree -m 'not an ancestor' TREE`. Inherited. |
| Pristine rejection probe `host/worktree/push_test.go:85,87` | Base and tip commits already supply both exact fixture flags. |
| New direct commit-creating calls | Zero. Existing preparation creates its normal local commit with the signed fixture committer. The added runner fixture `update-ref --no-deref HEAD` creates no commit. |

### 5.5 Stem selectors and asset inventories

`stem-inventory.py` expands each Go file stem and associates route helper-only files with the finishing test families. It scans every package for QUICKSTART readers and finish-status pins and scans touched families and surfacepage for CSP, asset, golden and testdata readers. It emits full exact selectors and the firing negative control `TestEpisodeFinishFabricatedS11f MISSING`. Run those selectors on each milestone stage. Browser names enter the separate tripled paired gate. `stem-list.txt` is the controller's plain `pkg TestName` input.

````text stem-inventory-M1
FILE cmd/ailang-worldd/operator_finish_card_state_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_cleanup_fences_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE host/store/operator_finish_cleanup_test.go TestCommitFinishRecord TestNextOperatorFinishCard TestOperatorFinishCardExpiry TestOperatorFinishCardLink TestOperatorFinishCleanupCAS TestOperatorFinishCompletedLaunch TestOperatorFinishLinkedCard TestOperatorFinishLinkedCardSchema9 TestOperatorFinishPushDispatch TestOperatorFinishPushReservation TestOperatorFinishPushStatus TestOperatorFinishReadiness TestOperatorFinishRemoteSteps TestPutLinkedVerbRequest
NEGATIVE TestEpisodeFinishFabricatedS11f MISSING
SELECT cmd/ailang-worldd TestAwaitVerbConfirmationEnds|TestCLICredentialWriterSites|TestCanonicalFinishArgv|TestConfirmPageConfirmsWithAPasskeyInChrome|TestConfirmPageShowsTheFinishPromptInChrome|TestDemoPublishManifestAbsent|TestDemoSeedApprovalBudgetControl|TestDemoSeedApprovalControls|TestDemoSeedApprovalPacket|TestDemoSeedAuthenticatedCommits|TestDemoSeedCommitFailures|TestDemoSeedEndToEnd|TestDemoSeedHelpPreparation|TestDemoSeedM4bBoundaryControls|TestDemoSeedManifestReferences|TestDemoSeedPacketControls|TestDemoSeedPacketObjectControls|TestDemoSeedPreflightRefusals|TestDemoSeedProofStage|TestDemoSeedReadTestCheck|TestDemoSeedRejectsToolReportRefusals|TestDemoSeedRequiredIdentities|TestDemoSeedRosterKindMismatchRefuses|TestDemoSeedRosterPageControls|TestDemoSeedToolGuardControls|TestDemoSeedWhyNamedLinks|TestEpisodeFinishApprovalReuse|TestEpisodeFinishAttributionCommitDryRunAC5AC6|TestEpisodeFinishBytesAC8|TestEpisodeFinishChangeBaseNewestFirstParent|TestEpisodeFinishChecksAC3|TestEpisodeFinishCredentialsMismatch|TestEpisodeFinishDeclineAC7|TestEpisodeFinishDetachAfterRecord|TestEpisodeFinishDetachedPushFailedRefuses|TestEpisodeFinishDispatchAC9AC11AC12|TestEpisodeFinishFenceAC1|TestEpisodeFinishFinishedRerun|TestEpisodeFinishFixupBranchMovedRefuses|TestEpisodeFinishFixupKilledAfterCommitNotFinished|TestEpisodeFinishFixupReattach|TestEpisodeFinishFixupRound|TestEpisodeFinishHelp|TestEpisodeFinishInfersPresetFromStartRecord|TestEpisodeFinishOutcomesAC10|TestEpisodeFinishProtected|TestEpisodeFinishRecordFailureKeepsSession|TestEpisodeFinishRerunAC10|TestEpisodeFinishResumeAC13|TestEpisodeFinishResumeGuards|TestEpisodeFinishReuseTermsEach|TestEpisodeFinishRevokeFailureF10|TestEpisodeFinishRevokeRealErrorIsF10|TestEpisodeFinishStaleRoundBodyRefused|TestEpisodeFinishUnsandboxedAC4|TestEpisodeFinishValidationAC2|TestFinishConfirmOnSurfaceDispatchesTheNamedDecision|TestFinishConfirmOnSurfaceInChrome|TestFinishConfirmOnSurfaceKeepsTheCommit|TestFinishConfirmOnSurfaceOpensThePR|TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision|TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck|TestFinishConfirmOnSurfaceRefusesBeforeTheStore|TestFinishConfirmOnSurfaceRerunsAndTypedPrompt|TestFinishConfirmOnSurfaceResumeReusesTheApproval|TestFinishMarkdownCLIRefusalsLoopback|TestFinishMarkdownOrderCapAndAC5|TestFinishProductionGHArgv|TestFinishProductionGHIdentity|TestFinishPromptIsTheGolden|TestFinishRepository|TestFinishSharedScrubVectors|TestFinishVerbRequestFields|TestMarketingDocumentedServeSelectsStill|TestOperatorCommitFailed|TestOperatorCommitFailureInputRecheck|TestOperatorCommitIdentity|TestOperatorCommitReconcile|TestOperatorCommitReservationFence|TestOperatorCommitResumeReserved|TestOperatorFakePresetEligibility|TestOperatorFileAllowanceOrigin|TestOperatorFilePublicationAdmission|TestOperatorFileReadbackMetadata|TestOperatorFilesReconcile|TestOperatorFinishAuth|TestOperatorFinishAuthInstall|TestOperatorFinishBodyChecks|TestOperatorFinishCaptureBounds|TestOperatorFinishCardState|TestOperatorFinishChecks|TestOperatorFinishCleanupCredentialFreeze|TestOperatorFinishCleanupFences|TestOperatorFinishConfigReplacement|TestOperatorFinishF1|TestOperatorFinishJournalOnce|TestOperatorFinishManifestCapture|TestOperatorFinishNoProof|TestOperatorFinishPrep|TestOperatorFinishPrepExpiry|TestOperatorFinishProofScope|TestOperatorFinishPushChildLock|TestOperatorFinishReadReplacement|TestOperatorFinishReadiness|TestOperatorFinishReadyRoute|TestOperatorFinishResumeEvidence|TestOperatorFinishRouteWorker|TestOperatorFinishStale|TestOperatorFinishTTYParity|TestOperatorFinishToolPins|TestOperatorFinishUnsandboxed|TestOperatorFinishVerbArgv|TestOperatorFinishWalkthroughInChrome|TestOperatorFinishWorktreeFence|TestOperatorFinishWorldEvidence|TestOperatorMintRecovery|TestOperatorMintRecoveryArgs|TestOperatorMintRecoveryLockedRead|TestOperatorMintTokenReadback|TestOperatorProductionDeadlines|TestOperatorStartCollisions|TestOperatorStartOnce|TestOperatorStartWalkthroughInChrome|TestOperatorWorktreeDispositionCAS|TestOperatorWorktreeWindow|TestPasskeyFixtureGeneratorRefuses|TestPasskeyPageRecordsTheFixtures|TestPollVerbRequestRechecks|TestPresetCheckMatcherUsesProfileGrammarAndTimeout|TestPresetDeclineAndNoTerminal|TestPresetDerivedCollisionsAndExistingBranch|TestPresetInitSeToolsModeAndModel|TestPresetRefusalsBeforeDaemon|TestPresetSharedGraderVectors|TestPresetStartLocalBaseAndPinnedHistory|TestPresetVerbsAndService|TestProfileInitAilangAndLifecycle|TestProfileInitGoRepo|TestProfileInitHelp|TestProfileInitPackageJSON|TestProfileInitPythonUvRepo|TestProfileInitQuickstartLineMatchesTheCLI|TestProfileInitRefusals|TestProfileInitShapesMatchTheMeasuredProfiles|TestProfileInitWritesNothingWhenACommandIsNotInItsToolchain|TestProfileInitWritesOnceExclusively|TestPutFinishVerbRequestRefusals|TestQuickstartAttendedStepsBoxMatchesSection9|TestQuickstartRunnerMintRecovery|TestQuickstartSection10FlagsMatchTheCLI|TestQuickstartSection11FlagsMatchTheCLI|TestQuickstartSection18CardMatchesThePage|TestQuickstartSection18FlagsMatchTheCLI|TestQuickstartSection19MatchesTheBar|TestQuickstartSection20MatchesTheFinishFlag|TestQuickstartSection22RunsVerbatim|TestQuickstartSection9FlagsMatchTheCLI|TestQuickstartServiceSectionMatchesTheCLIHelp|TestReadBackFinishDecision|TestRunnerPathRefusalClasses|TestServeExamplesDirDefault|TestServeExecFlagsReachTheDaemonConfig|TestServeRunCapsFlags|TestSessionMintGrantsExpireWithTheSession|TestSessionRevokeByEpisode|TestSessionRootBudgets|TestSurfaceCardLinks|TestSurfaceIndexFetchReports|TestSurfaceIndexFlagRefusals|TestSurfaceIndexHelp|TestSurfaceIndexLoadRig|TestSurfaceIndexRigBounds|TestSurfaceIndexRigFlagRefusals|TestSurfaceIndexValidate|TestVerbBarEpisodeReportInChrome|TestVerbBarWhyInChrome|TestVerbRouteWhyIsTheCLIs|TestWhyBarAdmissionIsTheCLIs|TestWhyCharacterisedPaths|TestWriteFileAtomic
SELECT host/appmanifest TestNarrowGrants|TestParseIsClosed|TestReadCatalog|TestShippedExampleIsValid|TestValidateRefusals
SELECT host/broker TestQuickstartProtectedContract|TestQuickstartSection10ProfilesLoad
SELECT host/daemon TestAGUIBudgetDerivation|TestAGUIClientDisconnectReturns|TestAGUIEntryValueEqualsLogRoute|TestAGUIGlobalCap|TestAGUIGoldenRun|TestAGUIInputErrors|TestAGUIQuickstartControl|TestAGUIRESTGapCrossed|TestAGUIReadPostureMatchesLog|TestAGUIReadStoreSeam|TestAGUIRejectsGET|TestAGUIResumeExact|TestAGUISeesDirectStoreCommit|TestAGUISeveranceResumable|TestAGUIShutdownEndsRuns|TestAGUISlowBodyNeverTruncates|TestAGUISlowReaderCutIsResumable|TestAGUIStockClientStateResume|TestAGUIStoreErrorIsRunError|TestDaemonCallerInventoryAliasControl|TestDaemonCredentialWriterSites|TestDaemonDependencyAllowlist|TestEpisodeFinishApproveRefusesRecord|TestEpisodeFinishAuthorizationPrecedesBody|TestEpisodeFinishOperatorProofAC11|TestEpisodeFinishOperatorProofExpiryBoundary|TestEpisodeFinishRecordRechecksScopeExpiry|TestEpisodeFinishRecordReuseAndSingleUse|TestEpisodeFinishScopeExpiry|TestEpisodeFinishTerminalApprovalReuse|TestExecStartupRefusalTable|TestMCPAmbientExportsAbsent|TestMCPCrossSurfaceExactSet|TestMCPQuickstartPayloadsVerbatim|TestMCPToolsListMatchesAgentCard|TestOperatorFinishAdmission|TestQuickstartDecisionPacketSection|TestSeToolsA2AEndToEnd|TestSeToolsA2APostEffectFailureIsMapped|TestSeToolsE2EBinaryVersions|TestSeToolsExamplesSearchWithoutCorpusRefuses|TestSeToolsMCPEndToEnd|TestSeToolsMCPPostEffectFailureIsLogged|TestSeToolsMCPVisibilityFollowsGrants|TestSeToolsModuleRootResolvesBareImports|TestSeToolsPackageCacheResolvesRegistryImports|TestSeToolsQuickstartPayloadsVerbatim|TestSeToolsSurfaceTaggedInLog|TestSeToolsWorkspaceExecWithoutProfileRefuses|TestWorkbenchLiveChromeDrill|TestWorkbenchLiveQuickstartControl|TestWorkbenchPacketEvidenceOnlyThroughRowOneOhFive|TestWorkbenchPacketRefusals|TestWorkbenchPacketValidated|TestWorkspaceExecEpisodeSelectsItsProfile
SELECT host/store TestCommitFinishRecord|TestNextOperatorFinishCard|TestNoNewDeadlineFreeStoreReads|TestOperatorActionLifecycleLaw|TestOperatorDerivationLaws|TestOperatorFinishCardExpiry|TestOperatorFinishCardLink|TestOperatorFinishCleanupCAS|TestOperatorFinishCompletedLaunch|TestOperatorFinishLinkedCard|TestOperatorFinishLinkedCardSchema9|TestOperatorFinishPushDispatch|TestOperatorFinishPushReservation|TestOperatorFinishPushStatus|TestOperatorFinishReadiness|TestOperatorFinishRemoteSteps|TestOperatorSchema10|TestOperatorSchema10Constraints|TestProductionContextRoots|TestProductionGoSurface|TestPutLinkedVerbRequest|TestStoreDeadlineGuardDynamic|TestStoreSurfaceTakesContext
SELECT host/surfacepage TestAddressHintsArePinned|TestConfirmCardGolden|TestConfirmPageAssets|TestConfirmPageFailsClosed|TestConfirmPageFieldTable|TestConfirmPageMessage|TestConfirmPageRendersText|TestConfirmPageShowsRefusals|TestConfirmPageStates|TestConfirmPageSubmitsAPasskey|TestConfirmPageSubmitsAnSSHSIG|TestGlyphsSevenBranes|TestHeadCameraUsesTimelineGeometry|TestHistoricalHeadSliceRetainsTheScene|TestLayoutDeterministic|TestLayoutGolden|TestLayoutRigFacts|TestLinksAndBadges|TestNeedsYouConfirmationEmbeddedNewline|TestNeedsYouConfirmationsNonArray|TestNeedsYouListsConfirmations|TestNeedsYouListsDecisions|TestOperatorBarStartReview|TestOperatorCardLinkAllowlist|TestOperatorCardStatusDisconnected|TestOperatorDuplicateTap|TestOperatorFinishBarReview|TestOperatorLinkAllowlist|TestOperatorLiteralTask|TestOperatorOtherVerbParity|TestOperatorPanelLatest|TestOperatorPanelNetwork|TestOperatorReconnect|TestPreviewScriptMatchesEmbeddedBundle|TestRelativeTimeBoundaries|TestSurfaceAppFollow|TestSurfaceAppMatchesWorkingCopy|TestSurfaceAppNoRootAttributeSelector|TestSurfaceAppPure|TestSurfaceAppShellAssembly|TestSurfaceAppTextIsSelectable|TestSurfaceAppVerbs|TestSurfaceDisplayTitle|TestSurfaceModelDeterministic|TestSurfaceModelGolden|TestSurfaceModelRules|TestSurfaceModelTitles|TestSurfaceModelToday|TestSurfaceStackModelGolden|TestSurfaceStackModelRules|TestVerbDecidePrefixBoundary
````

````text stem-inventory-M2
FILE cmd/ailang-worldd/operator_finish_card.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_card_state_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_cleanup_fences_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_push_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_readback_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_runner.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE host/daemon/surface_operator_read.go TestOperatorAdmissionHTTP TestOperatorCardAssets TestOperatorConfirmHTTP TestOperatorConfirmProjection TestOperatorConfirmationAdmissionNeighbours TestOperatorFinishAdmission TestOperatorFinishCardRejectsForeignPRLink TestOperatorFinishLinkedCard TestOperatorLinksProjection TestOperatorReplayConflicts TestOperatorReviewRefusesForgedCatalogue
FILE host/store/operator_finish_admitted_expiry_test.go TestCommitFinishRecord TestNextOperatorFinishCard TestOperatorFinishAdmittedExpiry TestOperatorFinishCardExpiry TestOperatorFinishCardLink TestOperatorFinishCleanupCAS TestOperatorFinishCompletedLaunch TestOperatorFinishExpiryDispatchRace TestOperatorFinishLinkedCard TestOperatorFinishLinkedCardSchema9 TestOperatorFinishPushDispatch TestOperatorFinishPushReservation TestOperatorFinishPushStatus TestOperatorFinishReadiness TestOperatorFinishRemoteSteps TestPutLinkedVerbRequest
FILE host/store/operator_finish_card.go TestCommitFinishRecord TestNextOperatorFinishCard TestOperatorFinishAdmittedExpiry TestOperatorFinishCardExpiry TestOperatorFinishCardLink TestOperatorFinishCleanupCAS TestOperatorFinishCompletedLaunch TestOperatorFinishExpiryDispatchRace TestOperatorFinishLinkedCard TestOperatorFinishLinkedCardSchema9 TestOperatorFinishPushDispatch TestOperatorFinishPushReservation TestOperatorFinishPushStatus TestOperatorFinishReadiness TestOperatorFinishRemoteSteps TestPutLinkedVerbRequest
FILE host/store/operator_finish_cleanup_test.go TestCommitFinishRecord TestNextOperatorFinishCard TestOperatorFinishAdmittedExpiry TestOperatorFinishCardExpiry TestOperatorFinishCardLink TestOperatorFinishCleanupCAS TestOperatorFinishCompletedLaunch TestOperatorFinishExpiryDispatchRace TestOperatorFinishLinkedCard TestOperatorFinishLinkedCardSchema9 TestOperatorFinishPushDispatch TestOperatorFinishPushReservation TestOperatorFinishPushStatus TestOperatorFinishReadiness TestOperatorFinishRemoteSteps TestPutLinkedVerbRequest
FILE host/store/operator_finish_expiry_test.go TestCommitFinishRecord TestNextOperatorFinishCard TestOperatorFinishAdmittedExpiry TestOperatorFinishCardExpiry TestOperatorFinishCardLink TestOperatorFinishCleanupCAS TestOperatorFinishCompletedLaunch TestOperatorFinishExpiryDispatchRace TestOperatorFinishLinkedCard TestOperatorFinishLinkedCardSchema9 TestOperatorFinishPushDispatch TestOperatorFinishPushReservation TestOperatorFinishPushStatus TestOperatorFinishReadiness TestOperatorFinishRemoteSteps TestPutLinkedVerbRequest
FILE host/store/operator_finish_push.go TestCommitFinishRecord TestNextOperatorFinishCard TestOperatorFinishAdmittedExpiry TestOperatorFinishCardExpiry TestOperatorFinishCardLink TestOperatorFinishCleanupCAS TestOperatorFinishCompletedLaunch TestOperatorFinishExpiryDispatchRace TestOperatorFinishLinkedCard TestOperatorFinishLinkedCardSchema9 TestOperatorFinishPushDispatch TestOperatorFinishPushReservation TestOperatorFinishPushStatus TestOperatorFinishReadiness TestOperatorFinishRemoteSteps TestPutLinkedVerbRequest
FILE host/store/operator_finish_push_status_test.go TestCommitFinishRecord TestNextOperatorFinishCard TestOperatorFinishAdmittedExpiry TestOperatorFinishCardExpiry TestOperatorFinishCardLink TestOperatorFinishCleanupCAS TestOperatorFinishCompletedLaunch TestOperatorFinishExpiryDispatchRace TestOperatorFinishLinkedCard TestOperatorFinishLinkedCardSchema9 TestOperatorFinishPushDispatch TestOperatorFinishPushReservation TestOperatorFinishPushStatus TestOperatorFinishReadiness TestOperatorFinishRemoteSteps TestPutLinkedVerbRequest
FILE host/store/operator_finish_push_test.go TestCommitFinishRecord TestNextOperatorFinishCard TestOperatorFinishAdmittedExpiry TestOperatorFinishCardExpiry TestOperatorFinishCardLink TestOperatorFinishCleanupCAS TestOperatorFinishCompletedLaunch TestOperatorFinishExpiryDispatchRace TestOperatorFinishLinkedCard TestOperatorFinishLinkedCardSchema9 TestOperatorFinishPushDispatch TestOperatorFinishPushReservation TestOperatorFinishPushStatus TestOperatorFinishReadiness TestOperatorFinishRemoteSteps TestPutLinkedVerbRequest
FILE host/store/operatorderive_drift_test.go TestOperatorDerivationLaws
NEGATIVE TestEpisodeFinishFabricatedS11f MISSING
SELECT cmd/ailang-worldd TestAwaitVerbConfirmationEnds|TestCLICredentialWriterSites|TestCanonicalFinishArgv|TestConfirmPageConfirmsWithAPasskeyInChrome|TestConfirmPageShowsTheFinishPromptInChrome|TestDemoPublishManifestAbsent|TestDemoSeedApprovalBudgetControl|TestDemoSeedApprovalControls|TestDemoSeedApprovalPacket|TestDemoSeedAuthenticatedCommits|TestDemoSeedCommitFailures|TestDemoSeedEndToEnd|TestDemoSeedHelpPreparation|TestDemoSeedM4bBoundaryControls|TestDemoSeedManifestReferences|TestDemoSeedPacketControls|TestDemoSeedPacketObjectControls|TestDemoSeedPreflightRefusals|TestDemoSeedProofStage|TestDemoSeedReadTestCheck|TestDemoSeedRejectsToolReportRefusals|TestDemoSeedRequiredIdentities|TestDemoSeedRosterKindMismatchRefuses|TestDemoSeedRosterPageControls|TestDemoSeedToolGuardControls|TestDemoSeedWhyNamedLinks|TestEpisodeFinishApprovalReuse|TestEpisodeFinishAttributionCommitDryRunAC5AC6|TestEpisodeFinishBytesAC8|TestEpisodeFinishChangeBaseNewestFirstParent|TestEpisodeFinishChecksAC3|TestEpisodeFinishCredentialsMismatch|TestEpisodeFinishDeclineAC7|TestEpisodeFinishDetachAfterRecord|TestEpisodeFinishDetachedPushFailedRefuses|TestEpisodeFinishDispatchAC9AC11AC12|TestEpisodeFinishFenceAC1|TestEpisodeFinishFinishedRerun|TestEpisodeFinishFixupBranchMovedRefuses|TestEpisodeFinishFixupKilledAfterCommitNotFinished|TestEpisodeFinishFixupReattach|TestEpisodeFinishFixupRound|TestEpisodeFinishHelp|TestEpisodeFinishInfersPresetFromStartRecord|TestEpisodeFinishOutcomesAC10|TestEpisodeFinishProtected|TestEpisodeFinishRecordFailureKeepsSession|TestEpisodeFinishRerunAC10|TestEpisodeFinishResumeAC13|TestEpisodeFinishResumeGuards|TestEpisodeFinishReuseTermsEach|TestEpisodeFinishRevokeFailureF10|TestEpisodeFinishRevokeRealErrorIsF10|TestEpisodeFinishStaleRoundBodyRefused|TestEpisodeFinishUnsandboxedAC4|TestEpisodeFinishValidationAC2|TestFinishConfirmOnSurfaceDispatchesTheNamedDecision|TestFinishConfirmOnSurfaceInChrome|TestFinishConfirmOnSurfaceKeepsTheCommit|TestFinishConfirmOnSurfaceOpensThePR|TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision|TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck|TestFinishConfirmOnSurfaceRefusesBeforeTheStore|TestFinishConfirmOnSurfaceRerunsAndTypedPrompt|TestFinishConfirmOnSurfaceResumeReusesTheApproval|TestFinishMarkdownCLIRefusalsLoopback|TestFinishMarkdownOrderCapAndAC5|TestFinishProductionGHArgv|TestFinishProductionGHIdentity|TestFinishPromptIsTheGolden|TestFinishRepository|TestFinishSharedScrubVectors|TestFinishVerbRequestFields|TestMarketingDocumentedServeSelectsStill|TestOperatorCommitFailed|TestOperatorCommitFailureInputRecheck|TestOperatorCommitIdentity|TestOperatorCommitReconcile|TestOperatorCommitReservationFence|TestOperatorCommitResumeReserved|TestOperatorFakePresetEligibility|TestOperatorFileAllowanceOrigin|TestOperatorFilePublicationAdmission|TestOperatorFileReadbackMetadata|TestOperatorFilesReconcile|TestOperatorFinishAuth|TestOperatorFinishAuthInstall|TestOperatorFinishBodyChecks|TestOperatorFinishCaptureBounds|TestOperatorFinishCardState|TestOperatorFinishChecks|TestOperatorFinishCleanupCredentialFreeze|TestOperatorFinishCleanupFences|TestOperatorFinishConfigReplacement|TestOperatorFinishF1|TestOperatorFinishJournalOnce|TestOperatorFinishManifestCapture|TestOperatorFinishNoProof|TestOperatorFinishPrep|TestOperatorFinishPrepExpiry|TestOperatorFinishProofScope|TestOperatorFinishPushChildLock|TestOperatorFinishReadReplacement|TestOperatorFinishReadiness|TestOperatorFinishReadyRoute|TestOperatorFinishResumeEvidence|TestOperatorFinishRouteWorker|TestOperatorFinishStale|TestOperatorFinishTTYParity|TestOperatorFinishToolPins|TestOperatorFinishUnsandboxed|TestOperatorFinishVerbArgv|TestOperatorFinishWalkthroughInChrome|TestOperatorFinishWorktreeFence|TestOperatorFinishWorldEvidence|TestOperatorMintRecovery|TestOperatorMintRecoveryArgs|TestOperatorMintRecoveryLockedRead|TestOperatorMintTokenReadback|TestOperatorProductionDeadlines|TestOperatorStartCollisions|TestOperatorStartOnce|TestOperatorStartWalkthroughInChrome|TestOperatorWorktreeDispositionCAS|TestOperatorWorktreeWindow|TestPasskeyFixtureGeneratorRefuses|TestPasskeyPageRecordsTheFixtures|TestPollVerbRequestRechecks|TestPresetCheckMatcherUsesProfileGrammarAndTimeout|TestPresetDeclineAndNoTerminal|TestPresetDerivedCollisionsAndExistingBranch|TestPresetInitSeToolsModeAndModel|TestPresetRefusalsBeforeDaemon|TestPresetSharedGraderVectors|TestPresetStartLocalBaseAndPinnedHistory|TestPresetVerbsAndService|TestProfileInitAilangAndLifecycle|TestProfileInitGoRepo|TestProfileInitHelp|TestProfileInitPackageJSON|TestProfileInitPythonUvRepo|TestProfileInitQuickstartLineMatchesTheCLI|TestProfileInitRefusals|TestProfileInitShapesMatchTheMeasuredProfiles|TestProfileInitWritesNothingWhenACommandIsNotInItsToolchain|TestProfileInitWritesOnceExclusively|TestPutFinishVerbRequestRefusals|TestQuickstartAttendedStepsBoxMatchesSection9|TestQuickstartRunnerMintRecovery|TestQuickstartSection10FlagsMatchTheCLI|TestQuickstartSection11FlagsMatchTheCLI|TestQuickstartSection18CardMatchesThePage|TestQuickstartSection18FlagsMatchTheCLI|TestQuickstartSection19MatchesTheBar|TestQuickstartSection20MatchesTheFinishFlag|TestQuickstartSection22RunsVerbatim|TestQuickstartSection9FlagsMatchTheCLI|TestQuickstartServiceSectionMatchesTheCLIHelp|TestReadBackFinishDecision|TestRunnerPathRefusalClasses|TestServeExamplesDirDefault|TestServeExecFlagsReachTheDaemonConfig|TestServeRunCapsFlags|TestSessionMintGrantsExpireWithTheSession|TestSessionRevokeByEpisode|TestSessionRootBudgets|TestSurfaceCardLinks|TestSurfaceIndexFetchReports|TestSurfaceIndexFlagRefusals|TestSurfaceIndexHelp|TestSurfaceIndexLoadRig|TestSurfaceIndexRigBounds|TestSurfaceIndexRigFlagRefusals|TestSurfaceIndexValidate|TestVerbBarEpisodeReportInChrome|TestVerbBarWhyInChrome|TestVerbRouteWhyIsTheCLIs|TestWhyBarAdmissionIsTheCLIs|TestWhyCharacterisedPaths|TestWriteFileAtomic
SELECT host/appmanifest TestNarrowGrants|TestParseIsClosed|TestReadCatalog|TestShippedExampleIsValid|TestValidateRefusals
SELECT host/broker TestQuickstartProtectedContract|TestQuickstartSection10ProfilesLoad
SELECT host/daemon TestAGUIBudgetDerivation|TestAGUIClientDisconnectReturns|TestAGUIEntryValueEqualsLogRoute|TestAGUIGlobalCap|TestAGUIGoldenRun|TestAGUIInputErrors|TestAGUIQuickstartControl|TestAGUIRESTGapCrossed|TestAGUIReadPostureMatchesLog|TestAGUIReadStoreSeam|TestAGUIRejectsGET|TestAGUIResumeExact|TestAGUISeesDirectStoreCommit|TestAGUISeveranceResumable|TestAGUIShutdownEndsRuns|TestAGUISlowBodyNeverTruncates|TestAGUISlowReaderCutIsResumable|TestAGUIStockClientStateResume|TestAGUIStoreErrorIsRunError|TestApprovalRoutesRefuseForeignHost|TestApprovalRoutesRegistered|TestApprovePageRoutes|TestConfirmPageAssetsServed|TestConfirmRoutesRegistered|TestConfirmationCardServed|TestConfirmationLinksRequireVerifiedEpisodeAndRecordedFinish|TestDaemonCallerInventoryAliasControl|TestDaemonCredentialWriterSites|TestDaemonDependencyAllowlist|TestDecidePageAssets|TestDecidePageFieldTable|TestEpisodeFinishApproveRefusesRecord|TestEpisodeFinishAuthorizationPrecedesBody|TestEpisodeFinishOperatorProofAC11|TestEpisodeFinishOperatorProofExpiryBoundary|TestEpisodeFinishRecordRechecksScopeExpiry|TestEpisodeFinishRecordReuseAndSingleUse|TestEpisodeFinishScopeExpiry|TestEpisodeFinishTerminalApprovalReuse|TestExecStartupRefusalTable|TestLiveScriptContract|TestMCPAmbientExportsAbsent|TestMCPCrossSurfaceExactSet|TestMCPQuickstartPayloadsVerbatim|TestMCPToolsListMatchesAgentCard|TestOperatorAdmissionHTTP|TestOperatorCardAssets|TestOperatorConfirmHTTP|TestOperatorConfirmProjection|TestOperatorConfirmationAdmissionNeighbours|TestOperatorFinishAdmission|TestOperatorFinishCardRejectsForeignPRLink|TestOperatorFinishLinkedCard|TestOperatorLinksProjection|TestOperatorReplayConflicts|TestOperatorReviewRefusesForgedCatalogue|TestPasskeyPageRoutes|TestQuickstartDecisionPacketSection|TestRequestsJSONConfirmations|TestRequestsJSONConfirmationsGolden|TestSeToolsA2AEndToEnd|TestSeToolsA2APostEffectFailureIsMapped|TestSeToolsE2EBinaryVersions|TestSeToolsExamplesSearchWithoutCorpusRefuses|TestSeToolsMCPEndToEnd|TestSeToolsMCPPostEffectFailureIsLogged|TestSeToolsMCPVisibilityFollowsGrants|TestSeToolsModuleRootResolvesBareImports|TestSeToolsPackageCacheResolvesRegistryImports|TestSeToolsQuickstartPayloadsVerbatim|TestSeToolsRunBenchmarkTasksEndToEnd|TestSeToolsRunEnvGrantAndBudget|TestSeToolsRunReplayIsByteEqual|TestSeToolsSurfaceTaggedInLog|TestSeToolsWorkspaceExecWithoutProfileRefuses|TestSupportedWorkbenchQueryTruthTable|TestSurfaceAppRoutes|TestSurfaceFollowChrome|TestSurfaceFontRoute|TestSurfaceLiveChrome|TestSurfaceModelLiveCursor|TestSurfacePage|TestSurfaceScriptRoute|TestSurfaceSecurityHeaders|TestSurfaceVerbOutcomes|TestWorkbenchErrorPageInert|TestWorkbenchLiveChromeDrill|TestWorkbenchLiveCursorCrossesGap|TestWorkbenchLiveCursorIsResumable|TestWorkbenchLiveQuickstartControl|TestWorkbenchLiveScriptRoute|TestWorkbenchLiveScriptTag|TestWorkbenchLiveStoreError|TestWorkbenchNextLinkOverflowGuard|TestWorkbenchObjectGrade|TestWorkbenchObjectProvenanceWalk|TestWorkbenchPacketEvidenceOnlyThroughRowOneOhFive|TestWorkbenchPacketRefusals|TestWorkbenchPacketRosterAnchoredBounds|TestWorkbenchPacketRosterTestedAndProven|TestWorkbenchPacketValidated|TestWorkbenchPagingProbeStoreError|TestWorkbenchPayloadPreviewBound|TestWorkbenchRefusalBranches|TestWorkbenchRendersSeededWorldAndTimeline|TestWorkbenchRouteIsReadOnly|TestWorkbenchSecurityHeaders|TestWorkbenchSelectedEntry|TestWorkbenchStillAllRegions|TestWorkbenchTimelineBound|TestWorkbenchTimelinePaging|TestWorkbenchWorldPane|TestWorkspaceExecEpisodeSelectsItsProfile
SELECT host/store TestCommitFinishRecord|TestNextOperatorFinishCard|TestNoNewDeadlineFreeStoreReads|TestOperatorActionLifecycleLaw|TestOperatorDerivationLaws|TestOperatorFinishAdmittedExpiry|TestOperatorFinishCardExpiry|TestOperatorFinishCardLink|TestOperatorFinishCleanupCAS|TestOperatorFinishCompletedLaunch|TestOperatorFinishExpiryDispatchRace|TestOperatorFinishLinkedCard|TestOperatorFinishLinkedCardSchema9|TestOperatorFinishPushDispatch|TestOperatorFinishPushReservation|TestOperatorFinishPushStatus|TestOperatorFinishReadiness|TestOperatorFinishRemoteSteps|TestOperatorSchema10|TestOperatorSchema10Constraints|TestProductionContextRoots|TestProductionGoSurface|TestPutLinkedVerbRequest|TestStoreDeadlineGuardDynamic|TestStoreSurfaceTakesContext
SELECT host/surfacepage TestAddressHintsArePinned|TestConfirmCardGolden|TestConfirmPageAssets|TestConfirmPageFailsClosed|TestConfirmPageFieldTable|TestConfirmPageMessage|TestConfirmPageRendersText|TestConfirmPageShowsRefusals|TestConfirmPageStates|TestConfirmPageSubmitsAPasskey|TestConfirmPageSubmitsAnSSHSIG|TestGlyphsSevenBranes|TestHeadCameraUsesTimelineGeometry|TestHistoricalHeadSliceRetainsTheScene|TestLayoutDeterministic|TestLayoutGolden|TestLayoutRigFacts|TestLinksAndBadges|TestNeedsYouConfirmationEmbeddedNewline|TestNeedsYouConfirmationsNonArray|TestNeedsYouListsConfirmations|TestNeedsYouListsDecisions|TestOperatorBarStartReview|TestOperatorCardLinkAllowlist|TestOperatorCardStatusDisconnected|TestOperatorDuplicateTap|TestOperatorFinishBarReview|TestOperatorLinkAllowlist|TestOperatorLiteralTask|TestOperatorOtherVerbParity|TestOperatorPanelLatest|TestOperatorPanelNetwork|TestOperatorReconnect|TestPreviewScriptMatchesEmbeddedBundle|TestRelativeTimeBoundaries|TestSurfaceAppFollow|TestSurfaceAppMatchesWorkingCopy|TestSurfaceAppNoRootAttributeSelector|TestSurfaceAppPure|TestSurfaceAppShellAssembly|TestSurfaceAppTextIsSelectable|TestSurfaceAppVerbs|TestSurfaceDisplayTitle|TestSurfaceModelDeterministic|TestSurfaceModelGolden|TestSurfaceModelRules|TestSurfaceModelTitles|TestSurfaceModelToday|TestSurfaceStackModelGolden|TestSurfaceStackModelRules|TestVerbDecidePrefixBoundary
````

### 5.6 Named mutation ledger

| ID | Verdict | Exact named witness |
|---|---|---|
| `j462-freeze-rows-cap500` | KILLED | `TestOperatorFinishCleanupCredentialFreeze` |
| `j462-receipt-dispatch-push-dropped` | KILLED | `TestOperatorFinishCleanupFences/record-dispatch-push` |
| `j462-receipt-dispatch-pr-dropped` | KILLED | `TestOperatorFinishCleanupFences/record-dispatch-pr` |
| `j462-start-remote-dropped` | KILLED | `TestOperatorFinishCleanupFences/start-remote-mismatch` |
| `j462-pinned-sha-dropped` | KILLED | `TestOperatorFinishCleanupFences/frozen-sha` |
| `j462-frozen-owner-dropped` | KILLED | `TestOperatorFinishCleanupFences/frozen-owner` |
| `j462-adv-targets-version-dropped` | KILLED | `TestOperatorFinishCleanupCAS/advance-targets-version` |
| `j462-adv-detach-receipt-eq-dropped` | KILLED | `TestOperatorFinishCleanupCAS/advance-detach-receipt` |
| `j462-complete-step-version-lax` | KILLED | `TestOperatorFinishCleanupCAS/complete-step-version` |
| `j462-next-record-version-dropped` | KILLED | `TestOperatorFinishCleanupCAS/next-record-version` |
| `j462-complete-step-receipt-lax` | KILLED | `TestOperatorFinishCleanupCAS/complete-step-receipt` |
| `j462-action-digest-lax` | KILLED | `TestOperatorFinishCleanupCAS/reserve-wrong-action-digest` |
| `j462-card-state-widened` | PENDING-OUTSIDE | `TestOperatorFinishCardState` |
| `j462-ctl-must-live-comment` | SURVIVED | `TestOperatorFinishCleanupFences/frozen-owner` |
| `j462-ctl-must-die-stateguard` | KILLED | `TestOperatorFinishCleanupCAS/complete-not-awaiting` |
| `j461-listsessions-capped` | KILLED | `TestOperatorFinishCleanupCredentialFreeze` |
| `freeze-capped-legacy-caller` | KILLED | `TestOperatorFinishCleanupCredentialFreeze` |
| `expiry-version-fence-dropped` | KILLED | `TestOperatorFinishExpiryDispatchRace/dispatch-wins` |
| `expiry-phase-fence-dropped` | KILLED | `TestOperatorFinishAdmittedExpiry/observed-v1` |
| `expiry-owner-fence-dropped` | KILLED | `TestOperatorFinishAdmittedExpiry/wrong-owner` |
| `expiry-identity-fence-dropped` | KILLED | `TestOperatorFinishAdmittedExpiry/wrong-identity` |
| `expiry-approved-fence-dropped` | KILLED | `TestOperatorFinishAdmittedExpiry/non-approved-decision` |
| `expiry-selector-still-blocks-admitted` | KILLED | `TestOperatorFinishAdmittedExpiry/admitted` |
| `expiry-cas-still-blocks-admitted` | KILLED | `TestOperatorFinishAdmittedExpiry/admitted` |
| `expiry-cas-no-dispatch-fence` | KILLED | `TestOperatorFinishExpiryDispatchRace/dispatch-wins` |
| `expiry-boundary-too-late` | KILLED | `TestOperatorFinishAdmittedExpiry/admitted` |
| `expiry-sql-live-spacing` | SURVIVED | `TestOperatorFinishExpiryDispatchRace/concurrent` |
| `expiry-go-branch-bypassed` | KILLED | `TestOperatorDerivationLaws` |
| `expiry-go-admission-version-swapped` | KILLED | `TestOperatorDerivationLaws` |
| `expiry-go-admission-phase-swapped` | KILLED | `TestOperatorDerivationLaws` |
| `expiry-go-status-drift` | KILLED | `TestOperatorDerivationLaws` |
| `expiry-ail-branch-bypassed` | KILLED | `finishPushLine_test_4` |
| `expiry-ail-admission-version-swapped` | KILLED | `finishPushLine_test_4` |
| `expiry-ail-status-drift` | KILLED | `finishPushLine_test_4` |
| `expiry-cli-projection-bypassed` | PENDING-OUTSIDE | `TestOperatorFinishRouteWorker/readback/reserved-expired` |
| `expiry-card-projection-bypassed` | PENDING-OUTSIDE | `TestOperatorFinishRouteWorker/readback/reserved-expired` |

````text named-ledger-sources
KILLED 31
PENDING-OUTSIDE 3
SURVIVED 2
/Users/voightkampff/.ailang/state/world-iter463/plan-scratch/rt-named-M1-release/ledger
/Users/voightkampff/.ailang/state/world-iter463/plan-scratch/rt-named-M2-release/ledger
````

The exact command per mutant comes from its spec. Run `/bin/bash "$S/named-mutants.sh" "$S/st-M1" "$S/rt-controller-mutants-M1" M1 "$S/outside-mutant-ids-M1.txt"` and the analogous M2 command with `outside-mutant-ids-M2.txt` before the executor. The M1 card command is `go test -v -count=1 -timeout 11m -run '^TestOperatorFinishCardState$' ./cmd/ailang-worldd/`. The M2 projection command is `go test -v -count=1 -timeout 11m -run '^TestOperatorFinishRouteWorker$' ./cmd/ailang-worldd/` for each of the two edits. Any earlier failing assertion in the named row is a kill at that row. The dispatch-wins version and CAS mutants fail at the earlier no-change assertion. The malformed reservation mutants fail at earlier selector refusal assertions. Those are kills at the named row and their raw logs identify the first failing assertion. An unapplied edit, identical hash or build failure is an `INSTRUMENT-FAILURE`. Archive/overlay restoration is asserted before publishing the next row.

## 6. Files, guards and gate scripts

The named blocks below reproduce the scripts kept in `$S`. Bash syntax and dry-run entry points use macOS `/bin/bash` 3.2.57. Live acceptance, actual scope controls and mutation rehearsals ran in disposable scratch. Whole guards compare against the controller's recorded fail sets and do not re-measure base inside a commit command.

````text bash-3.2-rehearsal
GNU bash, version 3.2.57(1)-release (arm64-apple-darwin25)
env.sh-syntax rc=0
selectors.sh-syntax rc=0
measure.sh-syntax rc=0
accept.sh-syntax rc=0
gates.sh-syntax rc=0
snapshot.sh-syntax rc=0
callers.sh-syntax rc=0
outside.sh-syntax rc=0
commit-guards.sh-syntax rc=0
named-mutants.sh-syntax rc=0
numstat.sh-syntax rc=0
baseline-cmd-race.sh-syntax rc=0
race-safe.sh-syntax rc=0
shadow-route.sh-syntax rc=0
base-probes.sh-syntax rc=0
apply.sh-syntax rc=0
commit-M1.sh-syntax rc=0
commit-M2.sh-syntax rc=0
rt-shell-rehearse.sh-syntax rc=0
source-and-optional-arguments rc=0
commit-M1-rehearsal rc=0
outside-M1-focused-rehearsal rc=0
outside-M1-whole-rehearsal rc=0
outside-M1-chrome-rehearsal rc=0
numstat-M1-rehearsal rc=0
commit-M2-rehearsal rc=0
outside-M2-focused-rehearsal rc=0
outside-M2-whole-rehearsal rc=0
outside-M2-chrome-rehearsal rc=0
numstat-M2-rehearsal rc=0
baseline-cmd-race-rehearsal rc=0
gates-M1-release-executed rc=0
gates-M2-release-executed rc=0
named-M1-release-executed rc=0
named-M2-release-executed rc=0
race-safe-M1-executed rc=0
race-safe-M2-executed rc=0
shadow-M2-final-executed rc=0
apply-verbatim-executed rc=0
callers-M1-executed rc=0
callers-M2-executed rc=0
base-probes-executed rc=0
ALL_DONE
````

````bash env.sh
STATE="$HOME/.ailang/state/world-iter463"
S="$STATE/plan-scratch"
B=ffbcb1a8c3ad1b10b77402cfbdd3f2ee8744dc91
WORKTREE=/Users/voightkampff/.ailang-slots/ailang-world/world/exec-1
BASE_FAILSETS="$STATE/base"
export STATE BASE_FAILSETS
export AILANG_BIN="$HOME/.pinned-ailang/v0.64.1/ailang" WORLD_PKG_AILANG_BIN="$HOME/.pinned-ailang/v0.64.1/ailang" WORLD_REQUIRE_SSH_KEYGEN=1
export WORLD_EXEC_NODE=/opt/homebrew/bin/node WORLD_TOOL_AILANG_BIN="$HOME/.pinned-ailang-tools/v0.64.1/ailang"
export GOCACHE="$HOME/.cache/ailang-mission-go" GOPROXY=off GIT_OPTIONAL_LOCKS=0
unset GOFLAGS GH_TOKEN GITHUB_TOKEN GH_ENTERPRISE_TOKEN GITHUB_ENTERPRISE_TOKEN GH_CONFIG_DIR GH_HOST WORLD_PASSKEY_RECORD_DIR WORLD_CHROME WORLD_REQUIRE_PASSKEY_BROWSER
CMD_SKIP='^(TestCLIAgainstSeToolsDaemon|TestCLINoGenesisIsNoWorldHead|TestDemoSeedApprovalPacket|TestDemoSeedEndToEnd|TestDemoSeedManifestReferences|TestDemoSeedProofStage|TestDemoSeedReadTestCheck|TestDemoSeedRejectsToolReportRefusals|TestDemoSeedRosterKindMismatchRefuses|TestDemoSeedWhyNamedLinks|TestMarketingStillRoutes)$'
short_run() (
  set -eu
  local temp mode
  # The launcher-owned state directory is short enough for SQLite and Go.
  umask 022
  roots=$(mktemp -d "$STATE/g.XXXXXX")
  trap 'rm -rf -- "${roots:?}"' EXIT
  chmod 0700 "$roots"
  temp="$roots/t"
  mode=${PLAN_STICKY:-0}
  if [ "$mode" = 1 ]; then
    mkdir -m 1777 "$roots/p"
    temp="$roots/p/t"
  fi
  export AILANG_STATE_DIR="$roots/s" AILANG_CACHE_DIR="$roots/c"
  mkdir -m 0700 "$temp" "$AILANG_STATE_DIR" "$AILANG_CACHE_DIR"
  printf 'PATH_LENGTH TMPDIR=%s state=%s cache=%s\n' "${#temp}" "${#AILANG_STATE_DIR}" "${#AILANG_CACHE_DIR}"
  test "${#temp}" -le 60 && test "${#AILANG_STATE_DIR}" -le 60 && test "${#AILANG_CACHE_DIR}" -le 60
  TMPDIR="$temp" python3 "${TOOL_HOME:-$S}/bounded.py" "$@"
)
````

````bash selectors.sh
DAEMON_RECORD='^TestEpisodeFinish'
BROKER_SUBPROCESS='^TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential$'
LIFECYCLE='^TestOperatorActionLifecycleLaw$'
DERIVATION='^TestOperatorDerivationLaws$'
LAWS='^(TestOperatorActionLifecycleLaw|TestOperatorDerivationLaws)$'
CMD_SAFE='^(TestFinishProductionGHArgv|TestFinishProductionGHIdentity|TestCLICredentialWriterSites|TestSessionRootBudgets|TestOperatorProductionDeadlines|TestRunnerPathRefusalClasses|TestQuickstartSection20MatchesTheFinishFlag|TestOperatorFinishCleanupFences|TestOperatorFinishCleanupCredentialFreeze|TestFinishRevokeSessionIDs)$'
DAEMON_SAFE='^(TestEpisodeFinish.*|TestDaemonCredentialWriterSites|TestDaemonDependencyAllowlist|TestDaemonCallerInventoryAliasControl|TestOperatorFinishLinkedCard|TestQuickstartDecisionPacketSection)$'
STORE_SAFE='^(Test(Next)?OperatorFinish.*|TestOperatorActionLifecycleLaw|TestOperatorDerivationLaws|TestCommitFinishRecord|TestStoreSurfaceTakesContext|TestStoreDeadlineGuardDynamic|TestNoNewDeadlineFreeStoreReads|TestOperatorSchema10|TestOperatorSchema10Constraints)$'
CMD_OUTSIDE_RACE='^(TestOperatorFinishCleanupFences|TestOperatorFinishCleanupCredentialFreeze|TestOperatorFinishRouteWorker|TestOperatorFinishCardState)$'
DAEMON_OUTSIDE_RACE='^(TestOperatorFinishLinkedCard|TestOperatorFinishCardRejectsForeignPRLink)$'
````

````bash measure.sh
# shellcheck shell=bash
# Loaded by the gate drivers. All Go legs have fresh short paths.
measure_go() {
  local tree=$1 logs=$2 name=$3 package=$4 cap=$5 r=0
  shift 5
  uptime > "$logs/$name.load"
  printf 'GO_LEG %s' "$name"
  printf ' %q' go test -count=1 "$@" "./$package/"
  printf ' load=%s\n' "$(cat "$logs/$name.load")"
  (cd "$tree" && short_run "$cap" go test -count=1 "$@" "./$package/") > "$logs/$name.raw" 2>&1 || r=$?
  printf '%s\n' "$r" > "$logs/$name.raw.rc"
  awk '/^PATH_LENGTH /{print; exit}' "$logs/$name.raw"
  python3 "$TOOL_HOME/failset.py" "$logs/$name.raw" "$r" "$package" > "$logs/$name.fails" 2> "$logs/$name.parser"
  r=$?
  cat "$logs/$name.parser"
  return "$r"
}

against_base() {
  local logs=$1 name=$2 base=$3
  local basepath="$BASE_FAILSETS/$base" new
  if [ ! -r "$basepath.fails" ] || ! grep -q '^FAILSET_CONTROL ' "$basepath.parser" ||
     grep -Eq 'INSTRUMENT FAILURE|UNINFORMATIVE' "$basepath.parser" ||
     grep -Eq 'panic: test timed out|BOUND EXCEEDED|\[build failed\]' "$basepath.raw"; then
    echo "INSTRUMENT FAILURE: missing or invalid pristine set $basepath.fails"
    return 2
  fi
  new=$(LC_ALL=C comm -13 <(LC_ALL=C sort -u "$basepath.fails") <(LC_ALL=C sort -u "$logs/$name.fails"))
  if [ -n "$new" ]; then
    printf 'NEW FAIL SET %s\n%s\n' "$name" "$new"
    return 1
  fi
  printf 'FAIL SET OK %s vs %s.fails\n' "$name" "$basepath"
}

all_pass() {
  local logs=$1 name=$2
  if [ -s "$logs/$name.fails" ] || ! grep -q '^--- PASS:' "$logs/$name.raw"; then
    tail -45 "$logs/$name.raw"
    return 1
  fi
}

elapsed() {
  awk -v exclude="${2:-}" '/^--- PASS: / && $3 != exclude {sub(/s\)/,"",$4);sub(/\(/,"",$4);sum+=$4;n++} END{if(!n)exit 1;print sum}' "$1"
}
````

````bash accept.sh
#!/bin/bash
# TREE M1|M2 [fast|outside]. Separate the listener-backed selector.
set -uo pipefail
TOOL_HOME=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOL_HOME/env.sh"
. "$TOOL_HOME/selectors.sh"
. "$TOOL_HOME/measure.sh"
T=$(cd "$1" && pwd -P) || exit 2
M=$2
mode=${3:-fast}
case "$M:$mode" in M1:fast|M2:fast|M1:outside|M2:outside) ;; *) exit 2;; esac
L=$(mktemp -d "${EXEC_LOG_ROOT:-$S}/accept.$M.$mode.XXXXXX") || exit 2
echo "ACCEPT_LOGS $L"
python3 "$TOOL_HOME/failset.py" --control || exit 2
python3 "$TOOL_HOME/stem-inventory.py" "$T" "$TOOL_HOME/changed-$M" > "$L/inventory" || exit 2
grep -Fx 'NEGATIVE TestEpisodeFinishFabricatedS11f MISSING' "$L/inventory" || exit 2
if [ "$mode" = outside ] && [ "${PLAN_REHEARSE:-0}" = 1 ]; then
  echo "UNINFORMATIVE UNDER SANDBOX: /bin/bash $TOOL_HOME/accept.sh $T $M outside"
  echo ALL_DONE
  exit 0
fi
bad=0
export PLAN_STICKY=1
leg() {
  local p=$1 sel=$2 name=${1##*/} r=0
  measure_go "$T" "$L" "$name" "$p" 1250 -timeout 20m -v -run "$sel" || r=$?
  if [ "$r" -eq 0 ]; then
    if [ "$mode" = outside ] && [ -s "$L/$name.fails" ]; then
      case "$p" in cmd/ailang-worldd) base=cmd-plain;; host/daemon) base=daemon-plain;; host/store) base=store-plain;; host/broker) base=broker-plain;; host/surfacepage) base=surfacepage-plain;; *) base=;; esac
      # New or edited behavioural roots must pass outright.
      if grep -Eq ' (TestOperatorFinish(RouteWorker|ReadyRoute|CardState|CleanupFences|CleanupCAS|AdmittedExpiry|ExpiryDispatchRace|CardExpiry|PushReservation|PushDispatch|PushStatus)|TestOperatorDerivationLaws)$' "$L/$name.fails" ||
         [ -z "$base" ] || ! against_base "$L" "$name" "$base"; then
        r=1
      fi
    else
      all_pass "$L" "$name" || r=$?
    fi
  fi
  echo "$r" > "$L/$name.rc"
  if [ "$r" -ne 0 ]; then
    echo "FOCUSED_RED $name rc=$r"
    grep -E '^ *--- FAIL:|panic:|^FAIL' "$L/$name.raw" | tail -35
    bad=1
  fi
}

case "$mode" in
  fast)
    leg cmd/ailang-worldd "$CMD_SAFE"
    leg host/daemon "$DAEMON_SAFE"
    leg host/store "$STORE_SAFE"
    leg host/lawratchet '.*'
    ;;
  outside)
    while read -r label package names; do
      [ "$label" = SELECT ] || continue
      sel=$(printf '%s\n' "$names" | tr '|' '\n' | awk '!/Chrome|Browser/' | paste -sd'|' -)
      [ -n "$sel" ] || continue
      leg "$package" "^($sel)\$"
    done < "$L/inventory"
    ;;
esac
[ "$bad" -eq 0 ] || exit 1
echo "ACCEPT_OK $M $mode"
````

````bash gates.sh
#!/bin/bash
# TREE M1|M2 [local|outside]. Local guards explicitly record outside legs at rc 77.
set -uo pipefail
TOOL_HOME=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOL_HOME/env.sh"
T=$(cd "$1" && pwd -P) || exit 2
M=$2
mode=${3:-local}
case "$M:$mode" in M1:local|M2:local|M1:outside|M2:outside) ;; *) exit 2;; esac
L=$(mktemp -d "$S/rt-gates.$M.XXXXXX") || exit 2
echo "GATE_LOGS $L"
bad=0
run() {
  local name=$1 cap=$2 rc=0
  shift 2
  (cd "$T" && short_run "$cap" "$@") > "$L/$name.raw" 2>&1 || rc=$?
  printf '%s\n' "$rc" > "$L/$name.rc"
  awk '/^PATH_LENGTH /{print; exit}' "$L/$name.raw"
  echo "LEG $name rc=$rc"
  if [ "$rc" -ne 0 ]; then tail -35 "$L/$name.raw"; bad=1; fi
}
SNAP_BASE="$S/rt-base" SNAP_PARENT="$L/snap" /bin/bash "$TOOL_HOME/snapshot.sh" "$T" "$M" || bad=1
{ awk '{print $2}' "$L/snap/$M/STATUS"; cat "$L/snap/$M/DELETED"; } | LC_ALL=C sort > "$L/observed"
diff -u "$TOOL_HOME/changed-$M" "$L/observed" || bad=1
python3 - "$S/rt-base" "$T" "$M" <<'PYASSETS' || bad=1
import hashlib
from pathlib import Path
import sys
base, stage = map(Path, sys.argv[1:3])
def inventory(root):
    paths = (p for folder in ("app", "host", "cmd") for p in (root/folder).rglob("*")
             if p.is_file() and (p.suffix in {".js", ".css", ".html", ".golden"} or ".golden." in p.name))
    return {p.relative_to(root): (hashlib.sha256(raw).hexdigest(), len(raw.splitlines()))
            for p in paths for raw in [p.read_bytes()]}
old, new = inventory(base), inventory(stage)
assert old and old == new
print("ASSET_BYTES_IDENTICAL", sys.argv[3], len(old))
PYASSETS
while IFS= read -r f; do
  case "$f" in *.go) [ -z "$(cd "$T" && gofmt -l "$f")" ] || { echo "gofmt: $f"; bad=1; };; esac
done < "$TOOL_HOME/changed-$M"
run build 1000 go build ./...
run test-compile 1250 go test -count=1 -timeout 20m -run '^$' ./cmd/ailang-worldd/ ./host/store/ ./host/daemon/
run vet-native 1000 go vet ./cmd/ailang-worldd/ ./host/store/ ./host/daemon/
run vet-linux 1000 env GOOS=linux go vet ./cmd/ailang-worldd/ ./host/store/ ./host/daemon/
/bin/bash "$TOOL_HOME/callers.sh" "$S/rt-base" "$T" "$M" || bad=1
/bin/bash "$TOOL_HOME/commit-guards.sh" "$T" "$L/guards" "$M" "$mode" > "$L/guards.out" 2>&1
rc=$?
cat "$L/guards.out"
if [ "$rc" -ne 0 ]; then
  if [ "$mode" = local ]; then
    for tag in lawratchet-plain lifecycle derivation semantic-share semantic-arms; do
      grep -qx 0 "$L/guards/$tag.rc" || bad=1
    done
    if [ "$M" = M2 ]; then grep -qx 0 "$L/guards/verify-ail.rc" || bad=1; fi
    for tag in verifygate-plain broker-plain broker-named; do
      grep -qx 77 "$L/guards/$tag.rc" || bad=1
    done
  else
    bad=1
  fi
fi
/bin/bash "$TOOL_HOME/accept.sh" "$T" "$M" fast || bad=1
echo "GATE_RESULT issue=$bad"
echo ALL_DONE
exit "$bad"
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
PLAN1=design_docs/planned/w-world-address-bar-verbs-v4s11f-sprint-plan.md
PLAN2=design_docs/planned/sprint_w-world-address-bar-verbs-v4s11f.json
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

````bash callers.sh
#!/bin/bash
# BASE_TREE STAGE_TREE M1|M2. S11f (iteration 463). Production (non-test Go) caller census, base vs stage, with a firing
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
row push-status '\.PushStatus\(' 2 4
row card-expiry-state-site "UPDATE operator_actions SET state='expired', owner=NULL, terminal_at=" 1
row admitted-expiry-predicate 'AND `\+finishCardCanExpire' 0 2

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
# TREE M1|M2 [focused|whole|chrome]. Pre-executor validation outside the sandbox.
set -uo pipefail
TOOL_HOME=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOL_HOME/env.sh"
. "$TOOL_HOME/selectors.sh"
. "$TOOL_HOME/measure.sh"
T=$(cd "$1" && pwd -P) || exit 2
M=$2
mode=${3:-focused}
case "$M:$mode" in M1:focused|M2:focused|M1:whole|M2:whole|M1:chrome|M2:chrome) ;; *) exit 2;; esac
L=$(mktemp -d "$S/outside.$M.$mode.XXXXXX") || exit 2
echo "OUTSIDE_LOGS $L"
python3 "$TOOL_HOME/failset.py" --control || exit 2
export PLAN_STICKY=1
skips() {
  python3 - "$TOOL_HOME" "$M" "$1" <<'PY'
import json
from pathlib import Path
import sys
root, milestone, selection = Path(sys.argv[1]), sys.argv[2], sys.argv[3]
for m in ("M1", "M2")[:int(milestone[1:])]:
    for row in json.loads((root / f"mutants-{m}.json").read_text()):
        if selection == "all" or not row["outside"]:
            print(row["id"], "SKIPPED", row["test"] + ("/" + row["subtest"] if row["subtest"] else ""))
PY
}
if [ "${PLAN_REHEARSE:-0}" = 1 ]; then
  echo "UNINFORMATIVE UNDER SANDBOX: /bin/bash $TOOL_HOME/outside.sh $T $M $mode"
  skips all || exit 2
  echo ALL_DONE
  exit 0
fi
bad=0
leg() {
  local tag=$1 rc=0
  shift
  "$@" > "$L/$tag.out" 2>&1 || rc=$?
  echo "$rc" > "$L/$tag.rc"
  echo "OUTSIDE_LEG $tag rc=$rc"
  if [ "$rc" -ne 0 ]; then
    tail -45 "$L/$tag.out"
    bad=1
  fi
}
race_pair() {
  local p=$1 selector=$2 limit=$3 n side tree name total rc=0 suffix=${1##*/}
  local max=${RACE_READINGS:-3} budget_exclude=
  if [ "$p" = cmd/ailang-worldd ]; then budget_exclude=TestOperatorFinishCleanupCredentialFreeze; fi
  [ "$max" -ge 1 ] && [ "$max" -le 3 ] || return 2
  : > "$L/$suffix.deltas"
  for ((n=1; n<=max; n++)); do
    for side in base stage; do
      tree="$S/rt-base"
      if [ "$side" = stage ]; then tree="$T"; fi
      name="race-$suffix-$n-$side"
      # CardState is new. No match on pristine is expected for that test only.
      set --
      if [ "$p" = cmd/ailang-worldd ]; then set -- -skip "$CMD_SKIP"; fi
      local prc=0
      measure_go "$tree" "$L" "$name" "$p" 1250 -timeout 20m -race -v -run "$selector" "$@" || prc=$?
      if [ "$prc" -ne 0 ] || ! all_pass "$L" "$name"; then
        rc=1
        tail -45 "$L/$name.raw"
        continue
      fi
      grep -E '^ *--- PASS: Test(OperatorFinish(CleanupFences|CleanupCredentialFreeze|RouteWorker(/readback/reserved(-expired|-not-expired)?)?|CardState|LinkedCard|CardRejectsForeignPRLink)) ' "$L/$name.raw" || true
      elapsed "$L/$name.raw" "$budget_exclude" > "$L/$name.seconds" || rc=1
    done
    if [ -s "$L/race-$suffix-$n-base.seconds" ] && [ -s "$L/race-$suffix-$n-stage.seconds" ]; then
      awk -v p="$p" -v n="$n" 'NR==1{b=$1} NR==2{printf "RACE_DELTA %s %d base=%.2f stage=%.2f delta=%.2f\n",p,n,b,$1,$1-b}' \
        "$L/race-$suffix-$n-base.seconds" "$L/race-$suffix-$n-stage.seconds" | tee -a "$L/$suffix.deltas"
    fi
  done
  awk -v p="$p" -v lim="$limit" -v count="$max" '
    {split($6,a,"="); if(NR==1||a[2]<min)min=a[2]}
    END {printf "RACE_MIN %s %.2fs cap=%ds pairs=%d\n",p,min,lim,NR; exit !(NR==count&&min<=lim)}
  ' "$L/$suffix.deltas" || rc=1
  return "$rc"
}
whole() {
  local tag=$1 p=$2 bound=2900 wall=45m result=0
  if [ "$p" = host/store ]; then bound=1250; wall=20m; fi
  set --
  case "$tag" in *-race) set -- -race;; esac
  if [ "$tag" = cmd-race ]; then set -- "$@" -skip "$CMD_SKIP"; fi
  if [ ! -r "$BASE_FAILSETS/$tag.fails" ]; then
    printf 'PENDING — controller to measure baseline for %s: go test -count=1' "$tag"
    printf ' %q' -timeout "$wall" "$@" "./$p/"
    printf '\n'
    return 75
  fi
  measure_go "$T" "$L" "$tag" "$p" "$bound" -timeout "$wall" "$@" || return
  against_base "$L" "$tag" "$tag" || result=$?
  case "$tag" in *-race)
    awk '/^(ok|FAIL)[[:space:]]+github.com/{s=$NF+0} END{print "WHOLE_RACE_SECONDS",s;exit !(s>0&&s<=900)}' "$L/$tag.raw" || result=1
    ;;
  esac
  return "$result"
}
case "$mode" in
  focused)
    leg acceptance /bin/bash "$TOOL_HOME/accept.sh" "$T" "$M" outside
    leg race-cmd race_pair cmd/ailang-worldd "$CMD_OUTSIDE_RACE" 12
    leg race-daemon race_pair host/daemon "$DAEMON_OUTSIDE_RACE" 10
    grep -hE '^(RACE_|GO_LEG| *--- PASS:)' "$L"/race-*.out || true
    cp "$TOOL_HOME/outside-mutant-ids-M1.txt" "$L/ids"
    if [ "$M" = M2 ]; then cat "$TOOL_HOME/outside-mutant-ids-M2.txt" >> "$L/ids"; fi
    PLAN_MUTATION_MODE=outside leg named /bin/bash "$TOOL_HOME/named-mutants.sh" "$T" "$L/named" "$M" "$L/ids"
    sed '/^ALL_DONE$/d' "$L/named/ledger" 2>/dev/null || bad=1
    skips safe || bad=1
    ;;
  whole)
    for group in A B; do
      grep -Fxq "ALL_DONE group $group for $B" "$STATE/baseline.$group.done" || bad=1
    done
    if [ "$bad" -eq 0 ]; then
      for spec in 'cmd-plain cmd/ailang-worldd' 'cmd-race cmd/ailang-worldd' 'daemon-plain host/daemon' 'daemon-race host/daemon' 'store-plain host/store' 'store-race host/store'; do
        read -r tag package <<< "$spec"
        leg "$tag" whole "$tag" "$package"
      done
    else
      echo "PENDING — controller to measure: /bin/bash $TOOL_HOME/outside.sh $T $M whole"
    fi
    skips all || bad=1
    ;;
  chrome)
    export WORLD_CHROME="${OUTSIDE_CHROME_BIN:-/Applications/Google Chrome.app/Contents/MacOS/Google Chrome}"
    export WORLD_REQUIRE_PASSKEY_BROWSER=1
    python3 "$TOOL_HOME/stem-inventory.py" "$T" "$TOOL_HOME/changed-$M" > "$L/chrome-inventory" || exit 2
    while read -r label package names; do
      [ "$label" = SELECT ] || continue
      sel=$(printf '%s\n' "$names" | tr '|' '\n' | awk '/Chrome|Browser/' | paste -sd'|' -)
      [ -n "$sel" ] || continue
      base_pass=0
      stage_pass=0
      for n in 1 2 3; do
        for side in base stage; do
          tree="$S/rt-base"
          [ "$side" = base ] || tree="$T"
          tag="chrome-${package##*/}-$n-$side"
          if measure_go "$tree" "$L" "$tag" "$package" 1250 -timeout 20m -v -run "^($sel)\$" &&
             all_pass "$L" "$tag" && ! grep -Eq '^--- SKIP:' "$L/$tag.raw"; then
            if [ "$side" = base ]; then base_pass=$((base_pass+1)); else stage_pass=$((stage_pass+1)); fi
          fi
          grep -E '^--- (PASS|FAIL|SKIP):' "$L/$tag.raw" || true
        done
      done
      echo "CHROME_PAIRED $package base=$base_pass/3 stage=$stage_pass/3"
      [ "$stage_pass" -ge 1 ] && [ "$stage_pass" -ge "$base_pass" ] || bad=1
    done < "$L/chrome-inventory"
    skips all || bad=1
    ;;
esac
leg guards /bin/bash "$TOOL_HOME/commit-guards.sh" "$T" "$L/guards" "$M" outside
echo "GATE_RESULT issue=$bad"
echo ALL_DONE
exit "$bad"
````

````bash commit-guards.sh
#!/bin/bash
# TREE LOGDIR M1|M2 [outside|local]. Always collect every guard.
set -uo pipefail
TOOL_HOME=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOL_HOME/env.sh"
. "$TOOL_HOME/selectors.sh"
. "$TOOL_HOME/measure.sh"
T=$(cd "$1" && pwd -P) || exit 2
mkdir -p "$2" || exit 2
L=$(cd "$2" && pwd -P) || exit 2
M=$3
mode=${4:-outside}
case "$M:$mode" in M1:outside|M2:outside|M1:local|M2:local) ;; *) exit 2;; esac
export PLAN_STICKY=1
guards='verifygate-plain broker-plain lawratchet-plain broker-named lifecycle derivation semantic-share semantic-arms'
if [ "$M" = M2 ]; then guards="$guards verify-ail"; fi
# A repeated command must not borrow a previous run's .rc files.
for tag in $guards; do rm -f -- "$L/$tag.rc"; done
finish() {
  printf '%s\n' "$2" > "$L/$1.rc"
  if [ "$2" -ne 0 ] && [ "$2" -ne 77 ]; then tail -20 "$L/$1.raw" 2>/dev/null || true; fi
}
run_whole() {
  local tag=$1 package=$2 rc=0
  if [ "$mode" = local ] && [ "$package" != host/lawratchet ]; then
    echo "UNINFORMATIVE UNDER SANDBOX: go test -count=1 -timeout 20m ./$package/"
    finish "$tag" 77
    return
  fi
  measure_go "$T" "$L" "$tag" "$package" 1250 -timeout 20m || rc=$?
  if [ "$rc" -eq 0 ]; then against_base "$L" "$tag" "$tag" || rc=$?; fi
  finish "$tag" "$rc"
}
run_named() {
  local tag=$1 package=$2 name=$3 rc=0
  if [ "$mode" = local ] && [ "$package" = host/broker ]; then
    echo "UNINFORMATIVE UNDER SANDBOX: go test -count=1 -timeout 20m -run '$name' ./$package/"
    finish "$tag" 77
    return
  fi
  measure_go "$T" "$L" "$tag" "$package" 1250 -timeout 20m -v -run "$name" || rc=$?
  if [ "$rc" -eq 0 ]; then all_pass "$L" "$tag" || rc=$?; fi
  finish "$tag" "$rc"
}
run_script() {
  local cwd=$1 tag=$2 bound=$3 rc=0
  shift 3
  (cd "$cwd" && short_run "$bound" "$@") > "$L/$tag.raw" 2>&1 || rc=$?
  awk '/^PATH_LENGTH /{print; exit}' "$L/$tag.raw"
  finish "$tag" "$rc"
}

run_whole verifygate-plain host/verifygate
run_whole broker-plain host/broker
run_whole lawratchet-plain host/lawratchet
run_named broker-named host/broker "$BROKER_SUBPROCESS"
run_named lifecycle host/store "$LIFECYCLE"
run_named derivation host/store "$DERIVATION"
index=$(git -C "$WORKTREE" rev-parse --absolute-git-dir)
run_script "$T" semantic-share 900 env GIT_DIR="$index" GIT_WORK_TREE="$T" /bin/bash ./scripts/semantic_share.sh --check
arms=$(mktemp -d "$S/rt-semantic-arms.XXXXXX")
if [ -n "$arms" ] && (cd "$T" && tar -cf - scripts design_docs host cmd world packages) | tar -xf - -C "$arms"; then
  run_script "$arms" semantic-arms 900 env GIT_DIR="$index" GIT_WORK_TREE="$arms" /bin/bash ./scripts/test_semantic_share.sh
else
  finish semantic-arms 2
fi
[ -z "$arms" ] || rm -rf -- "$arms"
if [ "$M" = M2 ]; then
  run_script "$T" verify-ail 1550 /bin/bash ./scripts/verify_ail.sh
fi

bad=0
printf '%-22s %s\n' GUARD RC
for tag in $guards; do
  rc=NOT-RUN
  [ ! -r "$L/$tag.rc" ] || rc=$(cat "$L/$tag.rc")
  printf '%-22s %s\n' "$tag" "$rc"
  [ "$rc" = 0 ] || bad=1
done
if [ "$bad" -eq 0 ]; then echo COMMIT_GUARDS_OK; fi
echo ALL_DONE
exit "$bad"
````

````bash named-mutants.sh
#!/bin/bash
set -euo pipefail
S=$(cd "$(dirname "$0")" && pwd -P)
. "$S/env.sh"
exec python3 "$S/mutate.py" "$@"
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

````bash baseline-cmd-race.sh
#!/bin/bash
# Controller-only, once, before comparing whole cmd race stages.
set -uo pipefail
TOOL_HOME=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOL_HOME/env.sh"
. "$TOOL_HOME/measure.sh"
T=$(cd "$1" && pwd -P) || exit 2
[ "$(git -C "$T" rev-parse HEAD)" = "$B" ] || exit 2
[ -z "$(git -C "$T" status --porcelain)" ] || exit 2
if [ "${PLAN_REHEARSE:-0}" = 1 ]; then
  printf "PENDING — controller to measure: go test -count=1 -race -skip '%s' -timeout 45m ./cmd/ailang-worldd/\n" "$CMD_SKIP"
  exit 0
fi
L=$(mktemp -d "$S/rt-cmd-race-base.XXXXXX") || exit 2
measure_go "$T" "$L" cmd-race cmd/ailang-worldd 2900 -race -skip "$CMD_SKIP" -timeout 45m || exit
for suffix in raw rc fails parser load; do
  from=$suffix
  if [ "$suffix" = rc ]; then from=raw.rc; fi
  cp "$L/cmd-race.$from" "$BASE_FAILSETS/cmd-race.$suffix" || exit
done
echo "CMD_RACE_BASE_RECORDED $BASE_FAILSETS/cmd-race.fails"
````

````bash race-safe.sh
#!/bin/bash
set -euo pipefail
TOOL_HOME=$(cd "$(dirname "$0")" && pwd -P)
. "$TOOL_HOME/env.sh"
M=$1
case "$M" in M1|M2) ;; *) exit 2;; esac
L=$(mktemp -d "$S/rt-race-safe-$M.XXXXXX")
echo "RACE_SAFE_LOGS $L"
cmd='^TestOperatorFinishCleanup(Fences|CredentialFreeze)$'
store='^Test(OperatorFinish(CleanupCAS|AdmittedExpiry|ExpiryDispatchRace|PushStatus)|OperatorDerivationLaws)$'
for n in 1 2 3; do
  for side in base stage; do
    T="$S/rt-base"
    [ "$side" = base ] || T="$S/st-$M"
    for p in cmd/ailang-worldd host/store; do
      sel="$store"
      set -- 
      if [ "$p" = cmd/ailang-worldd ]; then sel="$cmd"; set -- -skip "$CMD_SKIP"; fi
      log="$L/$n-$side-${p##*/}.raw"
      echo "RACE_LOAD $n $side $p $(uptime)"
      if ! (cd "$T" && PLAN_STICKY=1 short_run 1000 go test -race -v -count=1 -timeout 15m -run "$sel" "$@" "./$p/") > "$log" 2>&1; then
        tail -40 "$log"; exit 1
      fi
      grep -E '^ *--- PASS:' "$log"
      awk '/^--- PASS:/{sub(/s\)/,"",$4);sub(/\(/,"",$4);sum+=$4;n++} END{print sum;exit !n}' "$log" > "$log.seconds"
    done
  done
  for p in cmd/ailang-worldd host/store; do
    awk -v p="$p" -v n="$n" 'NR==1{base=$1} NR==2 {printf "RACE_DELTA %s %s %.2fs base %.2fs stage %.2fs\n",p,n,$1-base,base,$1}' \
      "$L/$n-base-${p##*/}.raw.seconds" "$L/$n-stage-${p##*/}.raw.seconds"
  done
done
echo ALL_DONE
````

````bash shadow-route.sh
#!/bin/bash
set -euo pipefail
TOOL_HOME=$(cd "$(dirname "$0")" && pwd -P)
. "$TOOL_HOME/env.sh"
M=$1
case "$M" in base) source_tree="$S/rt-base";; M1|M2) source_tree="$S/st-$M";; *) exit 2;; esac
L=$(mktemp -d "$S/rt-shadow-route.XXXXXX")
mkdir "$L/tree"
cp -R "$source_tree/." "$L/tree/"
python3 - "$L/tree/cmd/ailang-worldd" <<'PY'
import sys
from pathlib import Path
for p in Path(sys.argv[1]).glob('operator_finish*test.go'):
    s=p.read_text()
    old='srv := httptest.NewServer(d.Handler())\n\tt.Cleanup(srv.Close)'
    if old not in s or p.name not in {'operator_finish_route_test.go','operator_finish_card_state_test.go'}:
        continue
    s=s.replace(old, '''srv := &httptest.Server{URL: "http://localhost:7644"}
	routeClient := &http.Client{Transport: finishTransport(func(r *http.Request) (*http.Response, error) {
		request := r.Clone(r.Context())
		request.RemoteAddr = "127.0.0.1:12345"
		w := httptest.NewRecorder()
		d.Handler().ServeHTTP(w, request)
		return w.Result(), nil
	})}''').replace("srv.Client().Do(", "routeClient.Do(")
    p.write_text(s)
PY
echo "SHADOW_FIXTURE_ONLY $L"
uptime
cd "$L/tree"
PLAN_STICKY=1 short_run 1000 go test -count=1 -timeout 15m -v -run '^TestOperatorFinish(RouteWorker|CardState)$' ./cmd/ailang-worldd/ > "$L/route.log" 2>&1 || { tail -75 "$L/route.log"; exit 1; }
grep -E '^(--- PASS|    --- PASS: TestOperatorFinishRouteWorker/readback/reserved)' "$L/route.log"
````

````bash base-probes.sh
#!/bin/bash
set -euo pipefail
TOOL_HOME=$(cd "$(dirname "$0")" && pwd -P)
. "$TOOL_HOME/env.sh"
L=$(mktemp -d "$S/rt-base-probes.XXXXXX")
mkdir "$L/tree"
cp -R "$S/rt-base/." "$L/tree/"
python3 - "$S" "$L/tree" <<'PY'
from pathlib import Path
import sys
s, b = map(Path, sys.argv[1:])
p=Path("host/store/operator_finish_admitted_expiry_test.go")
fixture=(s/"st-M2"/p).read_text().split("func TestOperatorFinishAdmittedExpiry",1)[0].replace('\n\t"reflect"', "").replace('\n\t"strings"', "")
(b/p).write_text(fixture+'''
func TestPristineExpiredAdmissionStuck(t *testing.T) {
    ctx := testCtx(t)
    c, cas, card, push := admittedExpiryFixture(t)
    before := cardState(t, c)
    _, dispatchErr := c.NextOperatorFinishPush(ctx, card.ExpiresAt)
    _, expirySelectErr := c.NextOperatorFinishCard(ctx, card.ExpiresAt)
    expiryErr := c.ExpireOperatorFinishCard(ctx, cas, "runner", card, card.ExpiresAt)
    row, err := c.OperatorAction(ctx, cas.ID, card.ExpiresAt)
    j, journalErr := c.ReadOperatorFinishJournal(ctx, cas)
    if !errors.Is(dispatchErr, ErrOperatorMissing) || !errors.Is(expirySelectErr, ErrOperatorMissing) ||
        !errors.Is(expiryErr, ErrOperatorConflict) || err != nil || journalErr != nil || cardState(t,c) != before ||
        row.State != "awaiting-pr-confirmation" || j.Push != push || j.PushKey.Version != 1 {
        t.Fatalf("want stuck admitted push: %v %v %v %+v %+v %v %v", dispatchErr, expirySelectErr, expiryErr, row, j, err, journalErr)
    }
    t.Logf("BASE_STUCK state=%s step=%s/v%d dispatch=%v expiry-selector=%v expiry-cas=%v", row.State,j.PushPhase,j.PushKey.Version,dispatchErr,expirySelectErr,expiryErr)
}
''')
p=b/"host/worktree/push_test.go"
t=p.read_text()
a=t.index('\tif err := PushIsolated(ctx, git, nil, env, repo, remote, base, "world/ep1");')
z=t.index('\n\tfor _, branch',a)
old=t[a:z]
t=t.replace('import (','import (\n\t"errors"',1)
a=t.index(old);z=a+len(old)
p.write_text(t[:a]+'''	rejected := PushIsolated(ctx, git, nil, append(env, "LC_ALL=C"), repo, remote, base, "world/ep1")
	var exit *exec.ExitError
	if !errors.As(rejected, &exit) || exit.ExitCode() != 1 || !strings.Contains(rejected.Error(), "[rejected]") ||
		query("--git-dir", remote, "rev-parse", "refs/heads/world/ep1") != tip {
		t.Fatalf("real push rejection: %v", rejected)
	}
	t.Logf("REAL_GIT_REJECTION exit=%d bytes=%q", exit.ExitCode(), rejected.Error())
'''+t[z:])
PY
cd "$L/tree"
short_run 500 go test -timeout 8m -v -count=1 -run '^TestPristineExpiredAdmissionStuck$' ./host/store/
short_run 500 go test -timeout 8m -v -count=1 -run '^TestPushIsolatedAppliesConfigAndNeverForces$' ./host/worktree/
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
        asset_reader = re.search(r"(?i)\.golden\b|testdata/|app\.js|card\.js|Content-Security-Policy|finish recorded|OperatorScript|EmbeddedBundle|asset.{0,30}hash", src)
        finish_reader = re.search(r'PushStatus\(|RemoteStatus\(|retained; PR confirmation|TestFinishProductionGHArgv', src)
        if quickstart or finish_reader or asset_reader and (pkg in {str(p.parent) for p in paths} or pkg == "host/surfacepage"):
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
fake = "TestEpisodeFinishFabricatedS11f"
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

````python mutate.py
"""TREE LOGDIR M1|M2 [IDFILE]. PLAN_MUTATION_MODE=sandbox|outside."""
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile

scratch = Path(__file__).resolve().parent
tree, logs = (Path(arg).resolve() for arg in sys.argv[1:3])
milestone = sys.argv[3]
assert milestone in {"M1", "M2"}, milestone
mode = os.environ.get("PLAN_MUTATION_MODE", "outside")
assert mode in {"sandbox", "outside"}, mode
rows = json.loads((scratch / "mutants-M1.json").read_text())
if milestone == "M2":
    rows.extend(json.loads((scratch / "mutants-M2.json").read_text()))
ids = set(Path(sys.argv[4]).read_text().split()) if len(sys.argv) > 4 else {r["id"] for r in rows}
assert ids <= {r["id"] for r in rows}, ids - {r["id"] for r in rows}
if mode == "sandbox":
    assert logs.is_relative_to(scratch), logs
logs.mkdir(parents=True, exist_ok=True)
ledger = logs / "ledger"
ledger.write_text("")
def emit(line):
    print(line, flush=True)
    with ledger.open("a") as out:
        print(line, file=out)

def failures(raw):
    return set(re.findall(r"(?m)^\s*--- FAIL: (\S+) \(", raw))

assert failures("--- FAIL: TestMutantPositive/row (0.01s)\n") == {"TestMutantPositive/row"}
emit("MUTANT_PARSER_CONTROL TestMutantPositive/row")
runner = 'source "$1/env.sh"; shift; PLAN_STICKY=1 short_run "$@"'
bad = 0
with tempfile.TemporaryDirectory(prefix="rt-mutants-", dir=scratch) as root:
    overlay = Path(root) / "tree"
    shutil.copytree(tree, overlay, symlinks=True, ignore=shutil.ignore_patterns(".git"))
    for row in rows:
        ident = row["id"]
        if ident not in ids:
            continue
        name = row["test"] + ("/" + row["subtest"] if row["subtest"] else "")
        if mode == "sandbox" and row.get("outside"):
            emit(f"{ident} PENDING-OUTSIDE {name}")
            continue
        originals = {}
        try:
            tag = row.get("driver", "go")
            if tag == "ail":
                command = ["240", os.environ["AILANG_BIN"], "test", "--format", "json", "sketches/operatoraction.ail"]
            else:
                command = ["720", "go", "test", "-v", "-count=1", "-timeout", "11m",
                           "-run", row["selector"], "./" + row["package"] + "/"]
            for edit in row["edits"]:
                path = overlay / edit["path"]
                data = path.read_bytes()
                originals.setdefault(path, data)
                old, new = edit["old"].encode(), edit["new"].encode()
                if data.count(old) != 1:
                    raise ValueError(f"{path.name}: match count {data.count(old)}")
                updated = data.replace(old, new, 1)
                path.write_bytes(updated)
                if hashlib.sha256(path.read_bytes()).digest() == hashlib.sha256(data).digest():
                    raise ValueError(f"{path.name}: unchanged hash")
            print("RUN", ident, subprocess.check_output(["uptime"], text=True).strip(), flush=True)
            result = subprocess.run(["/bin/bash", "-uc", runner, "mutant", str(scratch), *command],
                                    cwd=overlay / "design_docs" if tag == "ail" else overlay, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
            raw = result.stdout
            (logs / (ident + ".log")).write_text(raw)
            if tag == "ail":
                report = json.loads(raw[raw.index("{"):])
                failed = {x["name"] for x in report["tests"] if x.get("status") == "fail"}
                names = {x["name"] for x in report["tests"]}
                if name not in names:
                    raise ValueError(f"AILANG named row did not run: {name}")
                if result.returncode == 0 and not failed:
                    disposition = "SURVIVED"
                elif result.returncode != 0 and name in failed:
                    disposition = "KILLED"
                else:
                    raise ValueError(f"unattributed AILANG rc {result.returncode}, failed={sorted(failed)}")
            else:
                ran = re.search(r"(?m)^=== RUN\s+" + re.escape(name) + r"$", raw)
                if not ran or re.search(r"\[build failed\]|BOUND EXCEEDED|panic: test timed out|no tests to run", raw):
                    raise ValueError(f"compile, timeout or named row failure to run, rc {result.returncode}")
                if result.returncode == 0:
                    disposition = "SURVIVED"
                elif name in failures(raw):
                    disposition = "KILLED"
                else:
                    raise ValueError(f"unattributed failure outside named row: {sorted(failures(raw))}")
            emit(f"{ident} {disposition} {name}")
            expected = "SURVIVED" if row["kind"] == "live" else "KILLED"
            bad += disposition != expected
        except (ValueError, OSError, KeyError) as exc:
            emit(f"{ident} INSTRUMENT-FAILURE {name}")
            print(f"INSTRUMENT {ident} {exc}", flush=True)
            bad += 1
        finally:
            for path, data in originals.items():
                path.write_bytes(data)
                assert path.read_bytes() == data
emit(f"UNEXPECTED {bad}")
emit("ALL_DONE")
sys.exit(bool(bad))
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

````python build-m1-mutants.py
import json
from pathlib import Path
import subprocess
import sys

home = Path.home()
scratch = Path(sys.argv[1])
base = scratch / "rt-base"
judge = home / ".ailang/state/world-iter462/judge"
rows = {}
def add(spec, sub, selector=None, outside=False):
    row = {k: spec[k] for k in ("id", "package", "test", "kind")}
    row["subtest"] = sub
    row["selector"] = selector or f'^{row["test"]}$' + (f'/^{sub}$' if sub else '')
    row["outside"] = outside
    row["edits"] = spec.get("edits") or [{k: spec[k] for k in ("path", "old", "new")}]
    row["milestone"] = "M1"
    rows[row["id"]] = row

names = {
    "ctl-must-die-stateguard": "complete-not-awaiting",
    "action-digest-lax": "reserve-wrong-action-digest",
    "complete-step-receipt-lax": "complete-step-receipt",
    "complete-step-version-lax": "complete-step-version",
    "next-record-version-dropped": "next-record-version",
    "adv-targets-version-dropped": "advance-targets-version",
    "adv-detach-receipt-eq-dropped": "advance-detach-receipt",
    "receipt-dispatch-push-dropped": "record-dispatch-push",
    "receipt-dispatch-pr-dropped": "record-dispatch-pr",
    "start-remote-dropped": "start-remote-mismatch",
    "frozen-owner-dropped": "frozen-owner",
    "pinned-sha-dropped": "frozen-sha",
}
for spec in json.loads((judge / "spec_own.json").read_text()):
    name = spec["id"].removeprefix("j462-")
    if name in names:
        test = "TestOperatorFinishCleanupCAS" if spec["package"] == "host/store" else "TestOperatorFinishCleanupFences"
        add(dict(spec, test=test), names[name])
    elif name == "card-state-widened":
        add(dict(spec, package="cmd/ailang-worldd", test="TestOperatorFinishCardState"), "", outside=True)
    elif name == "ctl-must-live-comment":
        add(dict(spec, test="TestOperatorFinishCleanupFences"), "frozen-owner")
    elif name == "freeze-rows-cap500":
        add(dict(spec, test="TestOperatorFinishCleanupCredentialFreeze"), "")
for spec in json.loads((judge / "spec_pl.json").read_text()):
    if spec["id"] in {"j461-listsessions-capped", "freeze-capped-legacy-caller"}:
        add(spec, "")
assert len(rows) == 17, rows.keys()
print(subprocess.check_output(["rg", "-n", "^func .*CompleteOperatorFinishCleanup", str(base / "host/store/operator_finish_cleanup.go")], text=True).strip())
for row in rows.values():
    for edit in row["edits"]:
        src = (base / edit["path"]).read_text()
        assert src.count(edit["old"]) == 1, (row["id"], src.count(edit["old"]))
        print(row["id"], edit["path"], src[:src.index(edit["old"])].count("\n")+1, "COUNT=1")
(scratch / "mutants-M1.json").write_text(json.dumps(list(rows.values()), indent=2)+"\n")
````

````python build-m2-mutants.py
"""Re-anchor each M2 mutation against the compiled stage and its incremental patch."""
from pathlib import Path
import json
import sys

s=Path(sys.argv[1])
rows=[]
def add(ident, path, old, new, test, sub="", *, package="host/store", outside=False, kind="kill", driver="go"):
    text=(s/"st-M2"/path).read_text()
    assert text.count(old)==1, (ident, text.count(old))
    before=s/"st-M1"/path
    assert not before.exists() or before.read_text().count(old) != 1, (ident, "anchor also present at M1")
    if driver=="ail":
        selector=""
    elif outside:
        # Worker setup has stateful card/* and readback/* siblings.
        selector=f"^{test}$"
    else:
        selector=f"^{test}$"+(f"/^{sub}$" if sub else "")
    rows.append(dict(id=ident, milestone="M2", edits=[dict(path=path, old=old, new=new)],
                     test=test, subtest=sub, selector=selector, package=package, outside=outside,
                     kind=kind, driver=driver, expect=test))
    print(ident, path, text[:text.index(old)].count("\n")+1, "COUNT=1")

sql="host/store/operator_finish_card.go"
admitted="TestOperatorFinishAdmittedExpiry"
race="TestOperatorFinishExpiryDispatchRace"
const="p.phase<>'reserved' OR p.version<>1 OR p.owner<>operator_actions.owner"
add("expiry-version-fence-dropped", sql, const, "p.phase<>'reserved' OR p.owner<>operator_actions.owner", race, "dispatch-wins")
add("expiry-phase-fence-dropped", sql, const, "p.version<>1 OR p.owner<>operator_actions.owner", admitted, "observed-v1")
add("expiry-owner-fence-dropped", sql, const, "p.phase<>'reserved' OR p.version<>1", admitted, "wrong-owner")
decision="AND v.outcome='approved' AND p.identity=v.request_id||'@'||v.decision_ref)))"
add("expiry-identity-fence-dropped", sql, decision, "AND v.outcome='approved')))", admitted, "wrong-identity")
add("expiry-approved-fence-dropped", sql, decision, "AND p.identity=v.request_id||'@'||v.decision_ref)))", admitted, "non-approved-decision")
add("expiry-selector-still-blocks-admitted", sql, "AND `+finishCardCanExpire+`)\n\t\tORDER",
    "AND NOT EXISTS (SELECT 1 FROM operator_action_steps p WHERE p.action_id=operator_actions.id AND p.kind='push'))\n\t\tORDER",
    admitted, "admitted")
add("expiry-cas-still-blocks-admitted", sql, "AND `+finishCardCanExpire,\n\t\tcard.ExpiresAt",
    "AND NOT EXISTS (SELECT 1 FROM operator_action_steps p WHERE p.action_id=operator_actions.id AND p.kind='push')`,\n\t\tcard.ExpiresAt",
    admitted, "admitted")
add("expiry-cas-no-dispatch-fence", sql, "AND `+finishCardCanExpire,\n\t\tcard.ExpiresAt",
    "AND 1=1`,\n\t\tcard.ExpiresAt", race, "dispatch-wins")
add("expiry-boundary-too-late", sql,
    "s.owner=operator_actions.owner AND json_extract(s.receipt,'$.expiresAt')<=?)\n\t\tAND `+finishCardCanExpire",
    "s.owner=operator_actions.owner AND json_extract(s.receipt,'$.expiresAt')<?)\n\t\tAND `+finishCardCanExpire", admitted, "admitted")
add("expiry-sql-live-spacing", sql, "p.version<>1 OR p.owner<>operator_actions.owner",
    "p.version <> 1 OR p.owner<>operator_actions.owner", race, "concurrent", kind="live")

push="host/store/operator_finish_push.go"
drift="TestOperatorDerivationLaws"
add("expiry-go-branch-bypassed", push, "\tif expired {", "\tif false && expired {", drift)
add("expiry-go-admission-version-swapped", push, 'if j.PushPhase == "reserved" && j.PushKey.Version == OperatorFinishPushAdmitted {',
    'if j.PushPhase == "reserved" && j.PushKey.Version == OperatorFinishPushDispatched {', drift)
add("expiry-go-admission-phase-swapped", push, 'if j.PushPhase == "reserved" && j.PushKey.Version == OperatorFinishPushAdmitted {',
    'if j.PushPhase == "observed" && j.PushKey.Version == OperatorFinishPushAdmitted {', drift)
add("expiry-go-status-drift", push,
    'return line + "expired after the push was admitted; no push was dispatched and the commit stays local"',
    'return line + "expired after the push was admitted; the push may have been dispatched"', drift)

law="design_docs/sketches/operatoraction.ail"
add("expiry-ail-branch-bypassed", law, "else if expired\n  then if phase", "else if false && expired\n  then if phase",
    "finishPushLine_test_4", driver="ail")
add("expiry-ail-admission-version-swapped", law, 'then if phase == "reserved" && version == 1', 'then if phase == "reserved" && version == 2',
    "finishPushLine_test_4", driver="ail")
add("expiry-ail-status-drift", law,
    '${line}expired after the push was admitted; no push was dispatched and the commit stays local',
    '${line}expired after the push was admitted; the push may have been dispatched', "finishPushLine_test_4", driver="ail")

route="TestOperatorFinishRouteWorker"
where="readback/reserved-expired"
cli="cmd/ailang-worldd/operator_finish_runner.go"
card="host/daemon/surface_operator_read.go"
add("expiry-cli-projection-bypassed", cli, "fmt.Fprintln(out, j.PushStatus(row.V3ID, true))",
    "fmt.Fprintln(out, j.PushStatus(row.V3ID, false))", route, where, package="cmd/ailang-worldd", outside=True)
add("expiry-card-projection-bypassed", card, "line := j.PushStatus(row.V3ID, true)",
    "line := j.PushStatus(row.V3ID, false)", route, where, package="cmd/ailang-worldd", outside=True)
(s/"mutants-M2.json").write_text(json.dumps(rows, indent=2)+"\n")
````

````text changed-M1
cmd/ailang-worldd/operator_finish_card_state_test.go
cmd/ailang-worldd/operator_finish_cleanup_fences_test.go
host/store/operator_finish_cleanup_test.go
````

````text changed-M2
cmd/ailang-worldd/operator_finish_card.go
cmd/ailang-worldd/operator_finish_card_state_test.go
cmd/ailang-worldd/operator_finish_cleanup_fences_test.go
cmd/ailang-worldd/operator_finish_push_test.go
cmd/ailang-worldd/operator_finish_readback_test.go
cmd/ailang-worldd/operator_finish_runner.go
design_docs/sketches/operatoraction.ail
docs/QUICKSTART.md
host/daemon/surface_operator_read.go
host/store/operator_finish_admitted_expiry_test.go
host/store/operator_finish_card.go
host/store/operator_finish_cleanup_test.go
host/store/operator_finish_expiry_test.go
host/store/operator_finish_push.go
host/store/operator_finish_push_status_test.go
host/store/operator_finish_push_test.go
host/store/operatorderive_drift_test.go
scripts/verify_ail.sh
````

````text changed-increment-M2
cmd/ailang-worldd/operator_finish_card.go
cmd/ailang-worldd/operator_finish_push_test.go
cmd/ailang-worldd/operator_finish_readback_test.go
cmd/ailang-worldd/operator_finish_runner.go
design_docs/sketches/operatoraction.ail
docs/QUICKSTART.md
host/daemon/surface_operator_read.go
host/store/operator_finish_admitted_expiry_test.go
host/store/operator_finish_card.go
host/store/operator_finish_expiry_test.go
host/store/operator_finish_push.go
host/store/operator_finish_push_status_test.go
host/store/operator_finish_push_test.go
host/store/operatorderive_drift_test.go
scripts/verify_ail.sh
````

````text named-mutant-ids.txt
j462-freeze-rows-cap500
j462-receipt-dispatch-push-dropped
j462-receipt-dispatch-pr-dropped
j462-start-remote-dropped
j462-pinned-sha-dropped
j462-frozen-owner-dropped
j462-adv-targets-version-dropped
j462-adv-detach-receipt-eq-dropped
j462-complete-step-version-lax
j462-next-record-version-dropped
j462-complete-step-receipt-lax
j462-action-digest-lax
j462-card-state-widened
j462-ctl-must-live-comment
j462-ctl-must-die-stateguard
j461-listsessions-capped
freeze-capped-legacy-caller
expiry-version-fence-dropped
expiry-phase-fence-dropped
expiry-owner-fence-dropped
expiry-identity-fence-dropped
expiry-approved-fence-dropped
expiry-selector-still-blocks-admitted
expiry-cas-still-blocks-admitted
expiry-cas-no-dispatch-fence
expiry-boundary-too-late
expiry-sql-live-spacing
expiry-go-branch-bypassed
expiry-go-admission-version-swapped
expiry-go-admission-phase-swapped
expiry-go-status-drift
expiry-ail-branch-bypassed
expiry-ail-admission-version-swapped
expiry-ail-status-drift
expiry-cli-projection-bypassed
expiry-card-projection-bypassed
````

````text named-mutant-ids-M1.txt
j462-freeze-rows-cap500
j462-receipt-dispatch-push-dropped
j462-receipt-dispatch-pr-dropped
j462-start-remote-dropped
j462-pinned-sha-dropped
j462-frozen-owner-dropped
j462-adv-targets-version-dropped
j462-adv-detach-receipt-eq-dropped
j462-complete-step-version-lax
j462-next-record-version-dropped
j462-complete-step-receipt-lax
j462-action-digest-lax
j462-card-state-widened
j462-ctl-must-live-comment
j462-ctl-must-die-stateguard
j461-listsessions-capped
freeze-capped-legacy-caller
````

````text named-mutant-ids-M2.txt
expiry-version-fence-dropped
expiry-phase-fence-dropped
expiry-owner-fence-dropped
expiry-identity-fence-dropped
expiry-approved-fence-dropped
expiry-selector-still-blocks-admitted
expiry-cas-still-blocks-admitted
expiry-cas-no-dispatch-fence
expiry-boundary-too-late
expiry-sql-live-spacing
expiry-go-branch-bypassed
expiry-go-admission-version-swapped
expiry-go-admission-phase-swapped
expiry-go-status-drift
expiry-ail-branch-bypassed
expiry-ail-admission-version-swapped
expiry-ail-status-drift
expiry-cli-projection-bypassed
expiry-card-projection-bypassed
````

````text outside-mutant-ids-M1.txt
j462-card-state-widened
````

````text outside-mutant-ids-M2.txt
expiry-cli-projection-bypassed
expiry-card-projection-bypassed
````

````json mutants-M1.json
[
  {
    "id": "j462-freeze-rows-cap500",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishCleanupCredentialFreeze",
    "kind": "kill",
    "subtest": "",
    "selector": "^TestOperatorFinishCleanupCredentialFreeze$",
    "outside": false,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_cleanup.go",
        "old": "rows, err := ro.ListEpisodeSessions(ctx, row.Episode)\n\t\tif err != nil {\n\t\t\treturn err\n\t\t}",
        "new": "rows, err := ro.ListEpisodeSessions(ctx, row.Episode)\n\t\tif err != nil {\n\t\t\treturn err\n\t\t}\n\t\trows = rows[:min(len(rows), store.MaxListSessions)]"
      }
    ],
    "milestone": "M1"
  },
  {
    "id": "j462-receipt-dispatch-push-dropped",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishCleanupFences",
    "kind": "kill",
    "subtest": "record-dispatch-push",
    "selector": "^TestOperatorFinishCleanupFences$/^record-dispatch-push$",
    "outside": false,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_cleanup.go",
        "old": " ||\n\t\treceipt.Dispatch.Push != j.Pushed || receipt.Dispatch.PR != j.PR {",
        "new": "  ||\n\t\treceipt.Dispatch.PR != j.PR {"
      }
    ],
    "milestone": "M1"
  },
  {
    "id": "j462-receipt-dispatch-pr-dropped",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishCleanupFences",
    "kind": "kill",
    "subtest": "record-dispatch-pr",
    "selector": "^TestOperatorFinishCleanupFences$/^record-dispatch-pr$",
    "outside": false,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_cleanup.go",
        "old": "receipt.Dispatch.Push != j.Pushed || receipt.Dispatch.PR != j.PR {",
        "new": "receipt.Dispatch.Push != j.Pushed {"
      }
    ],
    "milestone": "M1"
  },
  {
    "id": "j462-start-remote-dropped",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishCleanupFences",
    "kind": "kill",
    "subtest": "start-remote-mismatch",
    "selector": "^TestOperatorFinishCleanupFences$/^start-remote-mismatch$",
    "outside": false,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_cleanup.go",
        "old": "start == nil || start.Remote != m.Remote || start.Base != m.Base",
        "new": "start == nil || start.Base != m.Base"
      }
    ],
    "milestone": "M1"
  },
  {
    "id": "j462-pinned-sha-dropped",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishCleanupFences",
    "kind": "kill",
    "subtest": "frozen-sha",
    "selector": "^TestOperatorFinishCleanupFences$/^frozen-sha$",
    "outside": false,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_cleanup.go",
        "old": "pinned.Ref != targets.Ref || pinned.SHA != targets.SHA || pinned.Record != targets.Record",
        "new": "pinned.Ref != targets.Ref || pinned.Record != targets.Record"
      }
    ],
    "milestone": "M1"
  },
  {
    "id": "j462-frozen-owner-dropped",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishCleanupFences",
    "kind": "kill",
    "subtest": "frozen-owner",
    "selector": "^TestOperatorFinishCleanupFences$/^frozen-owner$",
    "outside": false,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_cleanup.go",
        "old": "frozen.Owner != row.Owner || frozen.Phase",
        "new": "frozen.Phase"
      }
    ],
    "milestone": "M1"
  },
  {
    "id": "j462-adv-targets-version-dropped",
    "package": "host/store",
    "test": "TestOperatorFinishCleanupCAS",
    "kind": "kill",
    "subtest": "advance-targets-version",
    "selector": "^TestOperatorFinishCleanupCAS$/^advance-targets-version$",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_cleanup.go",
        "old": "AND t.phase='observed' AND t.version=1 AND t.receipt=?",
        "new": "AND t.phase='observed' AND t.receipt=?"
      }
    ],
    "milestone": "M1"
  },
  {
    "id": "j462-adv-detach-receipt-eq-dropped",
    "package": "host/store",
    "test": "TestOperatorFinishCleanupCAS",
    "kind": "kill",
    "subtest": "advance-detach-receipt",
    "selector": "^TestOperatorFinishCleanupCAS$/^advance-detach-receipt$",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_cleanup.go",
        "old": "AND d.phase='observed' AND d.version=3 AND d.receipt=t.receipt)))",
        "new": "AND d.phase='observed' AND d.version=3)))"
      }
    ],
    "milestone": "M1"
  },
  {
    "id": "j462-complete-step-version-lax",
    "package": "host/store",
    "test": "TestOperatorFinishCleanupCAS",
    "kind": "kill",
    "subtest": "complete-step-version",
    "selector": "^TestOperatorFinishCleanupCAS$/^complete-step-version$",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_cleanup.go",
        "old": "AND s.phase='observed' AND s.version=3 AND s.receipt=?)`",
        "new": "AND s.phase='observed' AND s.version>=1 AND s.receipt=?)`"
      }
    ],
    "milestone": "M1"
  },
  {
    "id": "j462-next-record-version-dropped",
    "package": "host/store",
    "test": "TestOperatorFinishCleanupCAS",
    "kind": "kill",
    "subtest": "next-record-version",
    "selector": "^TestOperatorFinishCleanupCAS$/^next-record-version$",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_cleanup.go",
        "old": "AND r.kind='record' AND r.phase='observed' AND r.version=3)\n\t\tORDER",
        "new": "AND r.kind='record' AND r.phase='observed')\n\t\tORDER"
      }
    ],
    "milestone": "M1"
  },
  {
    "id": "j462-complete-step-receipt-lax",
    "package": "host/store",
    "test": "TestOperatorFinishCleanupCAS",
    "kind": "kill",
    "subtest": "complete-step-receipt",
    "selector": "^TestOperatorFinishCleanupCAS$/^complete-step-receipt$",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_cleanup.go",
        "old": "AND s.phase='observed' AND s.version=3 AND s.receipt=?)`",
        "new": "AND s.phase='observed' AND s.version=3 AND (s.receipt=? OR 1=1))`"
      }
    ],
    "milestone": "M1"
  },
  {
    "id": "j462-action-digest-lax",
    "package": "host/store",
    "test": "TestOperatorFinishCleanupCAS",
    "kind": "kill",
    "subtest": "reserve-wrong-action-digest",
    "selector": "^TestOperatorFinishCleanupCAS$/^reserve-wrong-action-digest$",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_cleanup.go",
        "old": "a.id=? AND a.digest=? AND",
        "new": "a.id=? AND (a.digest=? OR 1=1) AND"
      }
    ],
    "milestone": "M1"
  },
  {
    "id": "j462-card-state-widened",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishCardState",
    "kind": "kill",
    "subtest": "",
    "selector": "^TestOperatorFinishCardState$",
    "outside": true,
    "edits": [
      {
        "path": "host/daemon/surface_operator_read.go",
        "old": "if row.State == \"awaiting-pr-confirmation\" && j.Push != \"\" {\n\t\t\t\tline",
        "new": "if row.State != \"\" && j.Push != \"\" {\n\t\t\t\tline"
      }
    ],
    "milestone": "M1"
  },
  {
    "id": "j462-ctl-must-live-comment",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishCleanupFences",
    "kind": "live",
    "subtest": "frozen-owner",
    "selector": "^TestOperatorFinishCleanupFences$/^frozen-owner$",
    "outside": false,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_cleanup.go",
        "old": "// Read the actual worktree HEAD and the branch it names.",
        "new": "// Read the actual worktree HEAD and the branch it names!"
      }
    ],
    "milestone": "M1"
  },
  {
    "id": "j462-ctl-must-die-stateguard",
    "package": "host/store",
    "test": "TestOperatorFinishCleanupCAS",
    "kind": "kill",
    "subtest": "complete-not-awaiting",
    "selector": "^TestOperatorFinishCleanupCAS$/^complete-not-awaiting$",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_cleanup.go",
        "old": "WHERE id=? AND digest=? AND generation=? AND owner=? AND kind='finish' AND state='awaiting-pr-confirmation'\n\t\tAND EXISTS",
        "new": "WHERE id=? AND digest=? AND generation=? AND owner=? AND kind='finish' AND state<>'zzz'\n\t\tAND EXISTS"
      }
    ],
    "milestone": "M1"
  },
  {
    "id": "j461-listsessions-capped",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishCleanupCredentialFreeze",
    "kind": "kill",
    "subtest": "",
    "selector": "^TestOperatorFinishCleanupCredentialFreeze$",
    "outside": false,
    "edits": [
      {
        "path": "host/store/credentials.go",
        "old": "limit = -1 // SQLite LIMIT -1 returns the complete set.",
        "new": "limit = MaxListSessions"
      }
    ],
    "milestone": "M1"
  },
  {
    "id": "freeze-capped-legacy-caller",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishCleanupCredentialFreeze",
    "kind": "kill",
    "subtest": "",
    "selector": "^TestOperatorFinishCleanupCredentialFreeze$",
    "outside": false,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_cleanup.go",
        "old": "ro.ListEpisodeSessions(ctx, row.Episode)",
        "new": "ro.ListSessions(ctx, row.Episode, store.MaxListSessions)"
      }
    ],
    "milestone": "M1"
  }
]
````

````json mutants-M2.json
[
  {
    "id": "expiry-version-fence-dropped",
    "milestone": "M2",
    "edits": [
      {
        "path": "host/store/operator_finish_card.go",
        "old": "p.phase<>'reserved' OR p.version<>1 OR p.owner<>operator_actions.owner",
        "new": "p.phase<>'reserved' OR p.owner<>operator_actions.owner"
      }
    ],
    "test": "TestOperatorFinishExpiryDispatchRace",
    "subtest": "dispatch-wins",
    "selector": "^TestOperatorFinishExpiryDispatchRace$/^dispatch-wins$",
    "package": "host/store",
    "outside": false,
    "kind": "kill",
    "driver": "go",
    "expect": "TestOperatorFinishExpiryDispatchRace"
  },
  {
    "id": "expiry-phase-fence-dropped",
    "milestone": "M2",
    "edits": [
      {
        "path": "host/store/operator_finish_card.go",
        "old": "p.phase<>'reserved' OR p.version<>1 OR p.owner<>operator_actions.owner",
        "new": "p.version<>1 OR p.owner<>operator_actions.owner"
      }
    ],
    "test": "TestOperatorFinishAdmittedExpiry",
    "subtest": "observed-v1",
    "selector": "^TestOperatorFinishAdmittedExpiry$/^observed-v1$",
    "package": "host/store",
    "outside": false,
    "kind": "kill",
    "driver": "go",
    "expect": "TestOperatorFinishAdmittedExpiry"
  },
  {
    "id": "expiry-owner-fence-dropped",
    "milestone": "M2",
    "edits": [
      {
        "path": "host/store/operator_finish_card.go",
        "old": "p.phase<>'reserved' OR p.version<>1 OR p.owner<>operator_actions.owner",
        "new": "p.phase<>'reserved' OR p.version<>1"
      }
    ],
    "test": "TestOperatorFinishAdmittedExpiry",
    "subtest": "wrong-owner",
    "selector": "^TestOperatorFinishAdmittedExpiry$/^wrong-owner$",
    "package": "host/store",
    "outside": false,
    "kind": "kill",
    "driver": "go",
    "expect": "TestOperatorFinishAdmittedExpiry"
  },
  {
    "id": "expiry-identity-fence-dropped",
    "milestone": "M2",
    "edits": [
      {
        "path": "host/store/operator_finish_card.go",
        "old": "AND v.outcome='approved' AND p.identity=v.request_id||'@'||v.decision_ref)))",
        "new": "AND v.outcome='approved')))"
      }
    ],
    "test": "TestOperatorFinishAdmittedExpiry",
    "subtest": "wrong-identity",
    "selector": "^TestOperatorFinishAdmittedExpiry$/^wrong-identity$",
    "package": "host/store",
    "outside": false,
    "kind": "kill",
    "driver": "go",
    "expect": "TestOperatorFinishAdmittedExpiry"
  },
  {
    "id": "expiry-approved-fence-dropped",
    "milestone": "M2",
    "edits": [
      {
        "path": "host/store/operator_finish_card.go",
        "old": "AND v.outcome='approved' AND p.identity=v.request_id||'@'||v.decision_ref)))",
        "new": "AND p.identity=v.request_id||'@'||v.decision_ref)))"
      }
    ],
    "test": "TestOperatorFinishAdmittedExpiry",
    "subtest": "non-approved-decision",
    "selector": "^TestOperatorFinishAdmittedExpiry$/^non-approved-decision$",
    "package": "host/store",
    "outside": false,
    "kind": "kill",
    "driver": "go",
    "expect": "TestOperatorFinishAdmittedExpiry"
  },
  {
    "id": "expiry-selector-still-blocks-admitted",
    "milestone": "M2",
    "edits": [
      {
        "path": "host/store/operator_finish_card.go",
        "old": "AND `+finishCardCanExpire+`)\n\t\tORDER",
        "new": "AND NOT EXISTS (SELECT 1 FROM operator_action_steps p WHERE p.action_id=operator_actions.id AND p.kind='push'))\n\t\tORDER"
      }
    ],
    "test": "TestOperatorFinishAdmittedExpiry",
    "subtest": "admitted",
    "selector": "^TestOperatorFinishAdmittedExpiry$/^admitted$",
    "package": "host/store",
    "outside": false,
    "kind": "kill",
    "driver": "go",
    "expect": "TestOperatorFinishAdmittedExpiry"
  },
  {
    "id": "expiry-cas-still-blocks-admitted",
    "milestone": "M2",
    "edits": [
      {
        "path": "host/store/operator_finish_card.go",
        "old": "AND `+finishCardCanExpire,\n\t\tcard.ExpiresAt",
        "new": "AND NOT EXISTS (SELECT 1 FROM operator_action_steps p WHERE p.action_id=operator_actions.id AND p.kind='push')`,\n\t\tcard.ExpiresAt"
      }
    ],
    "test": "TestOperatorFinishAdmittedExpiry",
    "subtest": "admitted",
    "selector": "^TestOperatorFinishAdmittedExpiry$/^admitted$",
    "package": "host/store",
    "outside": false,
    "kind": "kill",
    "driver": "go",
    "expect": "TestOperatorFinishAdmittedExpiry"
  },
  {
    "id": "expiry-cas-no-dispatch-fence",
    "milestone": "M2",
    "edits": [
      {
        "path": "host/store/operator_finish_card.go",
        "old": "AND `+finishCardCanExpire,\n\t\tcard.ExpiresAt",
        "new": "AND 1=1`,\n\t\tcard.ExpiresAt"
      }
    ],
    "test": "TestOperatorFinishExpiryDispatchRace",
    "subtest": "dispatch-wins",
    "selector": "^TestOperatorFinishExpiryDispatchRace$/^dispatch-wins$",
    "package": "host/store",
    "outside": false,
    "kind": "kill",
    "driver": "go",
    "expect": "TestOperatorFinishExpiryDispatchRace"
  },
  {
    "id": "expiry-boundary-too-late",
    "milestone": "M2",
    "edits": [
      {
        "path": "host/store/operator_finish_card.go",
        "old": "s.owner=operator_actions.owner AND json_extract(s.receipt,'$.expiresAt')<=?)\n\t\tAND `+finishCardCanExpire",
        "new": "s.owner=operator_actions.owner AND json_extract(s.receipt,'$.expiresAt')<?)\n\t\tAND `+finishCardCanExpire"
      }
    ],
    "test": "TestOperatorFinishAdmittedExpiry",
    "subtest": "admitted",
    "selector": "^TestOperatorFinishAdmittedExpiry$/^admitted$",
    "package": "host/store",
    "outside": false,
    "kind": "kill",
    "driver": "go",
    "expect": "TestOperatorFinishAdmittedExpiry"
  },
  {
    "id": "expiry-sql-live-spacing",
    "milestone": "M2",
    "edits": [
      {
        "path": "host/store/operator_finish_card.go",
        "old": "p.version<>1 OR p.owner<>operator_actions.owner",
        "new": "p.version <> 1 OR p.owner<>operator_actions.owner"
      }
    ],
    "test": "TestOperatorFinishExpiryDispatchRace",
    "subtest": "concurrent",
    "selector": "^TestOperatorFinishExpiryDispatchRace$/^concurrent$",
    "package": "host/store",
    "outside": false,
    "kind": "live",
    "driver": "go",
    "expect": "TestOperatorFinishExpiryDispatchRace"
  },
  {
    "id": "expiry-go-branch-bypassed",
    "milestone": "M2",
    "edits": [
      {
        "path": "host/store/operator_finish_push.go",
        "old": "\tif expired {",
        "new": "\tif false && expired {"
      }
    ],
    "test": "TestOperatorDerivationLaws",
    "subtest": "",
    "selector": "^TestOperatorDerivationLaws$",
    "package": "host/store",
    "outside": false,
    "kind": "kill",
    "driver": "go",
    "expect": "TestOperatorDerivationLaws"
  },
  {
    "id": "expiry-go-admission-version-swapped",
    "milestone": "M2",
    "edits": [
      {
        "path": "host/store/operator_finish_push.go",
        "old": "if j.PushPhase == \"reserved\" && j.PushKey.Version == OperatorFinishPushAdmitted {",
        "new": "if j.PushPhase == \"reserved\" && j.PushKey.Version == OperatorFinishPushDispatched {"
      }
    ],
    "test": "TestOperatorDerivationLaws",
    "subtest": "",
    "selector": "^TestOperatorDerivationLaws$",
    "package": "host/store",
    "outside": false,
    "kind": "kill",
    "driver": "go",
    "expect": "TestOperatorDerivationLaws"
  },
  {
    "id": "expiry-go-admission-phase-swapped",
    "milestone": "M2",
    "edits": [
      {
        "path": "host/store/operator_finish_push.go",
        "old": "if j.PushPhase == \"reserved\" && j.PushKey.Version == OperatorFinishPushAdmitted {",
        "new": "if j.PushPhase == \"observed\" && j.PushKey.Version == OperatorFinishPushAdmitted {"
      }
    ],
    "test": "TestOperatorDerivationLaws",
    "subtest": "",
    "selector": "^TestOperatorDerivationLaws$",
    "package": "host/store",
    "outside": false,
    "kind": "kill",
    "driver": "go",
    "expect": "TestOperatorDerivationLaws"
  },
  {
    "id": "expiry-go-status-drift",
    "milestone": "M2",
    "edits": [
      {
        "path": "host/store/operator_finish_push.go",
        "old": "return line + \"expired after the push was admitted; no push was dispatched and the commit stays local\"",
        "new": "return line + \"expired after the push was admitted; the push may have been dispatched\""
      }
    ],
    "test": "TestOperatorDerivationLaws",
    "subtest": "",
    "selector": "^TestOperatorDerivationLaws$",
    "package": "host/store",
    "outside": false,
    "kind": "kill",
    "driver": "go",
    "expect": "TestOperatorDerivationLaws"
  },
  {
    "id": "expiry-ail-branch-bypassed",
    "milestone": "M2",
    "edits": [
      {
        "path": "design_docs/sketches/operatoraction.ail",
        "old": "else if expired\n  then if phase",
        "new": "else if false && expired\n  then if phase"
      }
    ],
    "test": "finishPushLine_test_4",
    "subtest": "",
    "selector": "",
    "package": "host/store",
    "outside": false,
    "kind": "kill",
    "driver": "ail",
    "expect": "finishPushLine_test_4"
  },
  {
    "id": "expiry-ail-admission-version-swapped",
    "milestone": "M2",
    "edits": [
      {
        "path": "design_docs/sketches/operatoraction.ail",
        "old": "then if phase == \"reserved\" && version == 1",
        "new": "then if phase == \"reserved\" && version == 2"
      }
    ],
    "test": "finishPushLine_test_4",
    "subtest": "",
    "selector": "",
    "package": "host/store",
    "outside": false,
    "kind": "kill",
    "driver": "ail",
    "expect": "finishPushLine_test_4"
  },
  {
    "id": "expiry-ail-status-drift",
    "milestone": "M2",
    "edits": [
      {
        "path": "design_docs/sketches/operatoraction.ail",
        "old": "${line}expired after the push was admitted; no push was dispatched and the commit stays local",
        "new": "${line}expired after the push was admitted; the push may have been dispatched"
      }
    ],
    "test": "finishPushLine_test_4",
    "subtest": "",
    "selector": "",
    "package": "host/store",
    "outside": false,
    "kind": "kill",
    "driver": "ail",
    "expect": "finishPushLine_test_4"
  },
  {
    "id": "expiry-cli-projection-bypassed",
    "milestone": "M2",
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_runner.go",
        "old": "fmt.Fprintln(out, j.PushStatus(row.V3ID, true))",
        "new": "fmt.Fprintln(out, j.PushStatus(row.V3ID, false))"
      }
    ],
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "readback/reserved-expired",
    "selector": "^TestOperatorFinishRouteWorker$",
    "package": "cmd/ailang-worldd",
    "outside": true,
    "kind": "kill",
    "driver": "go",
    "expect": "TestOperatorFinishRouteWorker"
  },
  {
    "id": "expiry-card-projection-bypassed",
    "milestone": "M2",
    "edits": [
      {
        "path": "host/daemon/surface_operator_read.go",
        "old": "line := j.PushStatus(row.V3ID, true)",
        "new": "line := j.PushStatus(row.V3ID, false)"
      }
    ],
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "readback/reserved-expired",
    "selector": "^TestOperatorFinishRouteWorker$",
    "package": "cmd/ailang-worldd",
    "outside": true,
    "kind": "kill",
    "driver": "go",
    "expect": "TestOperatorFinishRouteWorker"
  }
]
````

## 7. Executor and snapshot contract

Execute the following fence after extracting it with `awk`. The default path is the base-clean executor worktree with the two untracked plans. It extracts the versioned helper fences and incremental diffs, applies each with `/usr/bin/patch -p1 -E`, runs fast acceptance, then captures every cumulative changed file at `$HOME/.ailang/state/world-iter463/snap/M1` and `M2`. Logs go under the fixed `exec-logs/` location. `PLAN_APPLY_MODE=rehearsal` makes the identical block run against a fresh archive under `$S/rt-apply/` and do the bytewise `diff -r` at every milestone.

````bash apply
(
set -euo pipefail
export GIT_OPTIONAL_LOCKS=0
B=ffbcb1a8c3ad1b10b77402cfbdd3f2ee8744dc91
WT=/Users/voightkampff/.ailang-slots/ailang-world/world/exec-1
STATE="$HOME/.ailang/state/world-iter463"
S="$STATE/plan-scratch"
PLAN="$WT/design_docs/planned/w-world-address-bar-verbs-v4s11f-sprint-plan.md"
trap 'r=$?; printf "FINAL_APPLY_RC %s\n" "$r"' EXIT
test "$(git -C "$WT" rev-parse HEAD)" = "$B"
test -z "$(git -C "$WT" status --porcelain --untracked-files=all -- cmd host docs app design_docs/sketches design_docs/semantic-laws.json scripts)"
case "${PLAN_APPLY_MODE:-executor}" in
  rehearsal)
    mkdir -p "$S/rt-apply"
    R=$(mktemp -d "$S/rt-apply/run.XXXXXX")
    T="$R/export"
    BASE="$R/base"
    SNAPROOT="$R/snap"
    export EXEC_LOG_ROOT="$R/logs"
    mkdir "$T" "$BASE" "$EXEC_LOG_ROOT"
    git -C "$WT" archive "$B" | tar -xf - -C "$BASE"
    git -C "$WT" archive "$B" | tar -xf - -C "$T"
    ;;
  executor)
    T="$WT"
    export EXEC_LOG_ROOT="$STATE/exec-logs"
    mkdir -p "$EXEC_LOG_ROOT"
    R=$(mktemp -d "$EXEC_LOG_ROOT/apply.XXXXXX")
    BASE="$R/base"
    SNAPROOT="$STATE/snap"
    mkdir "$BASE"
    git -C "$WT" archive "$B" | tar -xf - -C "$BASE"
    ;;
  *) exit 2;;
esac
TOOLS="$R/tools"
mkdir "$TOOLS"
printf 'APPLY_LOG_ROOT %s\nAPPLY_TREE %s\n' "$R" "$T"

extract() {
  local label=$1 file=$2
  awk -v marker="$label" '
    $0 == marker { ++n; on=1; next }
    on && $0 == "````" { on=0; ++complete; next }
    on { print }
    END { if(n != 1 || complete != 1 || on) exit 2 }
  ' "$PLAN" > "$file"
  test -s "$file"
}
fence_mark='````'
for name in accept.sh env.sh selectors.sh measure.sh snapshot.sh; do
  extract "${fence_mark}bash $name" "$TOOLS/$name"
done
for name in bounded.py failset.py stem-inventory.py; do
  extract "${fence_mark}python $name" "$TOOLS/$name"
done
for m in M1 M2; do
  extract "${fence_mark}text changed-$m" "$TOOLS/changed-$m"
  extract "${fence_mark}diff $m" "$R/$m.patch"
  (cd "$T" && umask 022 && /usr/bin/patch -p1 -E < "$R/$m.patch") | tee "$R/patch-$m.log"
  if grep -Eiq 'offset|fuzz|FAILED|reject' "$R/patch-$m.log"; then exit 2; fi
  echo "APPLY_OK $m"
  /bin/bash "$TOOLS/accept.sh" "$T" "$m" fast | tee "$R/accept-$m.log"
  grep -Fxq "ACCEPT_OK $m fast" "$R/accept-$m.log"
  SNAP_BASE="$BASE" SNAP_PARENT="$SNAPROOT" /bin/bash "$TOOLS/snapshot.sh" "$T" "$m" | tee "$R/snapshot-$m.log"
  grep -Fxq "SNAPSHOT_OK $m" "$R/snapshot-$m.log"
  { awk '{print $2}' "$SNAPROOT/$m/STATUS"; cat "$SNAPROOT/$m/DELETED"; } | LC_ALL=C sort > "$R/changed-$m"
  cmp "$TOOLS/changed-$m" "$R/changed-$m"
  if [ "${PLAN_APPLY_MODE:-executor}" = rehearsal ]; then
    diff -r "$T" "$S/st-$m" > "$R/roundtrip-$m.diff"
    echo "ROUND_TRIP_OK $m diff-r=0"
  fi
done
)
````

````bash commit-M1
#!/bin/bash
set -euo pipefail
TOOL_HOME="$HOME/.ailang/state/world-iter463/plan-scratch"
. "$TOOL_HOME/env.sh"
M=M1
if [ "${PLAN_REHEARSE:-0}" = 1 ]; then
  /bin/bash "$S/accept.sh" "$S/st-$M" "$M" outside
  echo "COMMIT_SHELL_REHEARSAL_OK $M"
  exit 0
fi
# All exact selectors are generated from the cumulative §5.5 list.
# This includes TestOperatorFinishCardState and the unchanged 501 witness.
L=$(mktemp -d "$S/commit.$M.XXXXXX")
EXEC_LOG_ROOT="$L" /bin/bash "$S/accept.sh" "$WORKTREE" "$M" outside
echo "COMMIT_TEST_OK $M"
````

````bash commit-M2
#!/bin/bash
set -uo pipefail
TOOL_HOME="$HOME/.ailang/state/world-iter463/plan-scratch"
. "$TOOL_HOME/env.sh"
M=M2
L=$(mktemp -d "$S/commit.$M.XXXXXX") || exit 2
if [ "${PLAN_REHEARSE:-0}" = 1 ]; then
  /bin/bash "$S/accept.sh" "$S/st-$M" "$M" outside || exit
  echo "UNINFORMATIVE UNDER SANDBOX: /bin/bash $S/commit-guards.sh $S/st-$M $L/guards $M outside"
  echo "COMMIT_SHELL_REHEARSAL_OK $M"
  exit 0
fi
# All exact selectors are generated from the cumulative §5.5 list.
# This includes TestOperatorFinishRouteWorker/readback/reserved-expired
# (whole worker for its fixtures) and TestOperatorFinishExpiryDispatchRace.
accept=0 guards=0
EXEC_LOG_ROOT="$L" /bin/bash "$S/accept.sh" "$WORKTREE" "$M" outside || accept=$?
/bin/bash "$S/commit-guards.sh" "$WORKTREE" "$L/guards" "$M" outside || guards=$?
printf 'COMMIT_RESULTS %s accept=%s guards=%s logs=%s\n' "$M" "$accept" "$guards" "$L"
[ "$accept" -eq 0 ] && [ "$guards" -eq 0 ] || exit 1
echo "COMMIT_TEST_OK $M"
````

````text verbatim-apply-result
APPLY_OK M1
ACCEPT_OK M1 fast
SNAPSHOT_OK M1
ROUND_TRIP_OK M1 diff-r=0
APPLY_OK M2
ACCEPT_OK M2 fast
SNAPSHOT_OK M2
ROUND_TRIP_OK M2 diff-r=0
FINAL_APPLY_RC 0
````

## 8. S11g — the remainder

| Priority | Measured surface and prerequisite |
|---|---|
| Definitive push rejection (M3 carried) | 11 wrapper/validation lines `host/worktree/push.go:21–31`, 37 bounded runner lines `host/worktree/worktree.go:168–204`, 23 real rejection case lines `cmd/ailang-worldd/operator_finish_push_test.go:221–243` and 12 setup lines at 59–70. The pristine isolated bare probe ran in 0.37 s and observed a real Git exit 1 plus the exact client `[rejected] … (non-fast-forward)` class. `runGit` currently merges stdout and stderr for push, wraps the original exit and truncates its text. A future typed positive refusal needs classified, attributable Git status without relying on combined free text. Treat timeout, transport failure, missing or different read-back and an ambiguous Git result as unproven. Size above is measured seam/fixture footprint. No M3 patch or route-budget credit is counted. |
| 6. Successor finish | 9-line empty-path fence at `cmd/ailang-worldd/operator_finish_manifest.go:27–35`. Worktree at retained HEAD with durable checks and commit receipt; a fresh V3 card keyed to the successor. |
| 7. Second runner process | Start at `cmd/ailang-worldd/operator_service_test.go:401–424`, the in-process lock witness. Prove one runner across actual separate processes. |
| N3 | The three-line exact-title fence at `cmd/ailang-worldd/operator_finish_readback.go:125–127`; isolate it from the exact HEAD pin with a measured double. |
| Start-to-PR Chrome | Lost reply, reconnect and exact PR URL. Run three paired base/stage readings. |
| Judge-456 | First-bar-entry wait and diagnostics, correct `newFinishRoute`'s “moved unchanged” comment, decided-but-unread Chrome, and measure the double before claiming `j-app-live-noconnected` equivalent. |

## Appendix P. Compiled patches

M1 is incremental against the verified base. M2 is incremental against M1. §7 round-trips both fences onto the fresh export. The executor uses only the patches below.

### M1 — Judge-462 behavioural guards (test-only)

````diff M1
--- a/cmd/ailang-worldd/operator_finish_card_state_test.go
+++ b/cmd/ailang-worldd/operator_finish_card_state_test.go
@@ -0,0 +1,44 @@
+package main
+
+import (
+	"encoding/json"
+	"net/http"
+	"net/http/httptest"
+	"testing"
+
+	"github.com/sunholo-data/ailang-world/host/daemon"
+)
+
+func TestOperatorFinishCardState(t *testing.T) {
+	f := newCleanupFenceFixture(t)
+	// An owned, non-awaiting action with historical push evidence must
+	// show the local commit without advertising an admitted push.
+	f.exec(t, "UPDATE operator_actions SET state='uncertain' WHERE id=?", f.row.ID)
+	const origin = "http://localhost:7644"
+	d, err := daemon.New(f.ctx, daemon.Config{DBPath: f.c.World, CredentialsPath: f.c.Credentials,
+		BindHost: daemon.DefaultBindHost, ApprovalClock: f.src.clock, SurfaceOrigins: []string{origin}})
+	if err != nil {
+		t.Fatal(err)
+	}
+	t.Cleanup(func() { _ = d.Close() })
+	srv := httptest.NewServer(d.Handler())
+	t.Cleanup(srv.Close)
+	before := f.snapshot(t)
+	req, err := http.NewRequestWithContext(f.ctx, "GET", srv.URL+"/surface/operator-actions/"+f.row.ID+"/status.json", nil)
+	if err != nil {
+		t.Fatal(err)
+	}
+	req.Host = "localhost:7644"
+	res, err := srv.Client().Do(req)
+	if err != nil {
+		t.Fatal(err)
+	}
+	defer res.Body.Close()
+	var status struct{ State, Reason, LocalCommit, ConfirmHref, PRHref string }
+	want := "Local commit " + f.sha + " retained; PR confirmation has not been issued"
+	if err := json.NewDecoder(res.Body).Decode(&status); err != nil || res.StatusCode != 200 ||
+		status.State != "uncertain" || status.Reason != want || status.LocalCommit != f.sha ||
+		status.ConfirmHref != "" || status.PRHref != "" || f.snapshot(t) != before {
+		t.Fatalf("non-awaiting card projected push or changed evidence: status=%+v HTTP=%d err=%v", status, res.StatusCode, err)
+	}
+}
--- a/cmd/ailang-worldd/operator_finish_cleanup_fences_test.go
+++ b/cmd/ailang-worldd/operator_finish_cleanup_fences_test.go
@@ -4,6 +4,7 @@
 	"context"
 	"crypto/sha256"
 	"database/sql"
+	"encoding/json"
 	"errors"
 	"fmt"
 	"io"
@@ -155,6 +156,9 @@
 	obj := store.Object{Hash: hashref.SumSHA256(payload), InterfaceHash: hashref.SumSHA256([]byte(daemon.EpisodeFinishV1)),
 		SemanticID: daemon.EpisodeFinishV1, Provenance: "operator:episode-finish", Payload: payload}
 	if err := world.CommitFinishRecord(ctx, "world/episode-finish/"+episode, "world/episode-finish-used/"+strings.TrimPrefix(decision, "sha256:"), hashref.HashRef{}, obj, false); err != nil {
+		t.Fatal(err)
+	}
+	if err := world.Close(); err != nil {
 		t.Fatal(err)
 	}
 	f.key = store.OperatorStepKey{Action: cas, Owner: f.row.Owner, Kind: "record", Identity: identity}
@@ -334,6 +338,21 @@
 			t.Fatal("record re-read interleave missed")
 		}
 	})
+	for _, tc := range []struct {
+		name string
+		edit func(*store.OperatorFinishRecordReceipt)
+	}{
+		{"record-dispatch-push", func(r *store.OperatorFinishRecordReceipt) { r.Dispatch.Push.Before = f.base }},
+		{"record-dispatch-pr", func(r *store.OperatorFinishRecordReceipt) { r.Dispatch.PR.ID += "-other" }},
+	} {
+		t.Run(tc.name, func(t *testing.T) {
+			stale := f.receipt
+			tc.edit(&stale)
+			f.exec(t, editReceipt, recordFixtureJSON(t, stale), "record", f.key.Identity)
+			defer f.exec(t, editReceipt, recordFixtureJSON(t, f.receipt), "record", f.key.Identity)
+			f.refuse(t, store.ErrOperatorConflict, f.ctx)
+		})
+	}
 	t.Run("commit-push-mismatch", func(t *testing.T) {
 		const q = "UPDATE operator_action_steps SET receipt=? WHERE kind='commit' AND action_id=?"
 		f.exec(t, q, recordFixtureJSON(t, store.OperatorFinishLocalCommit{State: store.OperatorLocalCommitDone, SHA: f.base}), f.row.ID)
@@ -348,6 +367,14 @@
 		defer f.exec(t, q, string(recordFixtureJSON(t, f.start)), f.row.Episode)
 		f.refuse(t, store.ErrOperatorConflict, f.ctx)
 	})
+	t.Run("start-remote-mismatch", func(t *testing.T) {
+		const q = "UPDATE episode_starts SET start_json=? WHERE episode=?"
+		changed := f.start
+		changed.Remote.URL = "https://github.com/fixture/other.git"
+		f.exec(t, q, string(recordFixtureJSON(t, changed)), f.row.Episode)
+		defer f.exec(t, q, string(recordFixtureJSON(t, f.start)), f.row.Episode)
+		f.refuse(t, store.ErrOperatorConflict, f.ctx)
+	})
 	t.Run("config-digest-mismatch", func(t *testing.T) {
 		conf := filepath.Join(f.start.Repo, ".git", "config")
 		before := readStartFixtureFile(t, conf)
@@ -424,4 +451,28 @@
 		f.git("-C", f.wt, "symbolic-ref", "HEAD", f.ref)
 		f.refuse(t, errOperatorFinishFence, f.ctx)
 	})
+	// Reattach refusal intentionally left HEAD attached. Restore the exact
+	// detached witness, then observe revoke before testing the completion turn.
+	f.git("-C", f.wt, "update-ref", "--no-deref", "HEAD", f.sha)
+	f.advance(t)
+	t.Run("frozen-owner", func(t *testing.T) {
+		const q = "UPDATE operator_action_steps SET owner=? WHERE kind='cleanup' AND identity=?"
+		f.exec(t, q, "other-owner", f.row.ID+":targets")
+		defer f.exec(t, q, f.row.Owner, f.row.ID+":targets")
+		f.refuse(t, store.ErrOperatorConflict, f.ctx)
+	})
+	t.Run("frozen-sha", func(t *testing.T) {
+		raw := f.step(t, "targets").Receipt
+		var changed store.OperatorFinishCleanup
+		if err := json.Unmarshal(raw, &changed); err != nil {
+			t.Fatal(err)
+		}
+		changed.SHA = f.base
+		// Keep every receipt equal so only the pinned SHA fence can
+		// distinguish these targets from the worktree and finish record.
+		const q = "UPDATE operator_action_steps SET receipt=? WHERE kind='cleanup' AND action_id=?"
+		f.exec(t, q, recordFixtureJSON(t, changed), f.row.ID)
+		defer f.exec(t, q, raw, f.row.ID)
+		f.refuse(t, store.ErrOperatorConflict, f.ctx)
+	})
 }
--- a/host/store/operator_finish_cleanup_test.go
+++ b/host/store/operator_finish_cleanup_test.go
@@ -1,8 +1,10 @@
 package store
 
 import (
+	"crypto/sha256"
 	"encoding/json"
 	"errors"
+	"os"
 	"testing"
 
 	"github.com/sunholo-data/ailang-world/host/hashref"
@@ -33,6 +35,13 @@
 			t.Fatalf("cleanup CAS crossed its fence: %v", err)
 		}
 	}
+	refuseExact := func(t *testing.T, op func() error) {
+		t.Helper()
+		before := cleanupStoreEvidence(t, c)
+		if err := op(); !errors.Is(err, ErrOperatorConflict) || cleanupStoreEvidence(t, c) != before {
+			t.Fatalf("cleanup CAS crossed its fence: %v", err)
+		}
+	}
 	t.Run("unobserved-record", func(t *testing.T) {
 		refuse(t, func() error { return c.ReserveOperatorFinishCleanup(ctx, key, raw, target, now) })
 	})
@@ -74,6 +83,21 @@
 			t.Fatalf("cleanup selector did not read the oldest eligible action: %s, %v", got.ID, err)
 		}
 	})
+	t.Run("next-record-version", func(t *testing.T) {
+		const q = "UPDATE operator_action_steps SET version=? WHERE kind='record' AND identity=?"
+		operatorExec(t, c, q, 2, key.Identity)
+		defer operatorExec(t, c, q, 3, key.Identity)
+		before := cleanupStoreEvidence(t, c)
+		row, err := c.NextOperatorFinishCleanup(ctx)
+		if !errors.Is(err, ErrOperatorMissing) || row.ID != "" || cleanupStoreEvidence(t, c) != before {
+			t.Fatalf("cleanup selected a non-v3 record: %q, %v", row.ID, err)
+		}
+	})
+	t.Run("reserve-wrong-action-digest", func(t *testing.T) {
+		wrong := key
+		wrong.Action.Digest[0] ^= 1
+		refuseExact(t, func() error { return c.ReserveOperatorFinishCleanup(ctx, wrong, step.Receipt, target, now) })
+	})
 	if err := c.ReserveOperatorFinishCleanup(ctx, key, step.Receipt, target, now); err != nil {
 		t.Fatal(err)
 	}
@@ -102,12 +126,25 @@
 		padded := append(append([]byte(nil), pinned.Receipt...), '\n')
 		refuse(t, func() error { return c.AdvanceOperatorFinishCleanup(ctx, key, step.Receipt, padded, "detach", 1) })
 	})
+	t.Run("advance-targets-version", func(t *testing.T) {
+		const q = "UPDATE operator_action_steps SET version=? WHERE kind='cleanup' AND identity=?"
+		operatorExec(t, c, q, 2, cas.ID+":targets")
+		defer operatorExec(t, c, q, 1, cas.ID+":targets")
+		refuseExact(t, func() error { return advance("detach", 1) })
+	})
 	for _, version := range []int64{1, 2} {
 		if err := advance("detach", version); err != nil {
 			t.Fatal(err)
 		}
 	}
 	t.Run("premature-success", func(t *testing.T) { refuse(t, complete) })
+	padded := append(append([]byte(nil), pinned.Receipt...), '\n')
+	const editCleanupReceipt = "UPDATE operator_action_steps SET receipt=? WHERE kind='cleanup' AND identity=?"
+	t.Run("advance-detach-receipt", func(t *testing.T) {
+		operatorExec(t, c, editCleanupReceipt, padded, cas.ID+":detach")
+		defer operatorExec(t, c, editCleanupReceipt, pinned.Receipt, cas.ID+":detach")
+		refuseExact(t, func() error { return advance("revoke", 1) })
+	})
 	for _, version := range []int64{1, 2} {
 		if err := advance("revoke", version); err != nil {
 			t.Fatal(err)
@@ -117,6 +154,24 @@
 		padded := append(append([]byte(nil), step.Receipt...), '\n')
 		refuse(t, func() error { return c.CompleteOperatorFinishCleanup(ctx, key, padded, pinned.Receipt, now) })
 	})
+	t.Run("complete-not-awaiting", func(t *testing.T) {
+		// Uncertain keeps the owner and evidence, so only the state predicate
+		// can refuse this otherwise complete set of observed steps.
+		operatorExec(t, c, "UPDATE operator_actions SET state='uncertain' WHERE id=?", cas.ID)
+		defer operatorExec(t, c, "UPDATE operator_actions SET state='awaiting-pr-confirmation' WHERE id=?", cas.ID)
+		refuseExact(t, complete)
+	})
+	t.Run("complete-step-receipt", func(t *testing.T) {
+		operatorExec(t, c, editCleanupReceipt, padded, cas.ID+":revoke")
+		defer operatorExec(t, c, editCleanupReceipt, pinned.Receipt, cas.ID+":revoke")
+		refuseExact(t, complete)
+	})
+	t.Run("complete-step-version", func(t *testing.T) {
+		const q = "UPDATE operator_action_steps SET version=? WHERE kind='cleanup' AND identity=?"
+		operatorExec(t, c, q, 2, cas.ID+":revoke")
+		defer operatorExec(t, c, q, 3, cas.ID+":revoke")
+		refuseExact(t, complete)
+	})
 	if err := complete(); err != nil {
 		t.Fatal(err)
 	}
@@ -126,3 +181,14 @@
 	}
 	t.Run("repeat-terminal", func(t *testing.T) { refuse(t, complete) })
 }
+
+// The migrated fixture uses a real file. Read it directly to include columns
+// and tables that cardState does not project, such as credential rows.
+func cleanupStoreEvidence(t *testing.T, c *Credentials) [32]byte {
+	t.Helper()
+	raw, err := os.ReadFile(c.display)
+	if err != nil {
+		t.Fatal(err)
+	}
+	return sha256.Sum256(raw)
+}
````

### M2 — Expire admitted push before dispatch

````diff M2
--- a/cmd/ailang-worldd/operator_finish_card.go
+++ b/cmd/ailang-worldd/operator_finish_card.go
@@ -79,8 +79,8 @@
 		if err != nil {
 			return err
 		}
-		// S10d (judge-454 N1): a card that expired before its push was reserved is never re-put or
-		// read back; the action expires with it and keeps its commit.
+		// Expiry before dispatch keeps the commit and card evidence. The store
+		// compares the action and reservation again in the update.
 		if src.clock() >= card.ExpiresAt {
 			return expireFinishCard(e, c, h, cas, row.Owner, card, src.clock())
 		}
--- a/cmd/ailang-worldd/operator_finish_push_test.go
+++ b/cmd/ailang-worldd/operator_finish_push_test.go
@@ -116,7 +116,7 @@
 	verified := "Local commit " + j.Commit.SHA + " retained; PR confirmation " + card.Request + " verified; the push is admitted until the card expires"
 	unproven := "local commit " + j.Commit.SHA + " retained; PR confirmation " + card.Request + " verified; push dispatched; outcome unproven, checking the remote without another push"
 	cardUnproven := "L" + unproven[1:]
-	assertRefusal := func(t *testing.T, name string, want error, line string) {
+	assertRefusal := func(t *testing.T, name string, want error, line string, run func() error) {
 		t.Helper()
 		before, rows, remote, log := p.state(t), p.cardRows(t), refs(), pushes()
 		wantRemedy := want.Error()
@@ -124,7 +124,7 @@
 		if errors.As(want, &busy) {
 			wantRemedy = "operator finish blocked; inspect action status and durable evidence"
 		}
-		err := turn()
+		err := run()
 		if !errors.Is(err, want) || p.state(t) != before || p.cardRows(t) != rows || refs() != remote || pushes() != log ||
 			want != store.ErrOperatorMissing && finishRefusal(err) != wantRemedy || reason() != line {
 			t.Fatalf("%s: %v, want %v with no remote write and nothing recorded (%q)", name, err, want, reason())
@@ -134,12 +134,17 @@
 		t.Helper()
 		t.Run("push/"+name, func(t *testing.T) {
 			defer setup()()
-			assertRefusal(t, name, want, verified)
+			assertRefusal(t, name, want, verified, turn)
 		})
 	}
 	fresh := func() func() { return at(card.CreatedAt + 30) }
 	// A reserved push's own deadline: an expired card is never selected for dispatch.
-	refuse("expired", store.ErrOperatorMissing, func() func() { return at(card.ExpiresAt) })
+	t.Run("push/expired", func(t *testing.T) {
+		defer at(card.ExpiresAt)()
+		assertRefusal(t, "expired", store.ErrOperatorMissing, verified, func() error {
+			return f.env.pushFinish(ctx, f.c, f.h, f.src)
+		})
+	})
 	// The card expires while F6 reads the report: the write-ahead dispatch refuses (N2).
 	refuse("expires-at-dispatch", errOperatorFinishApproval, func() func() {
 		undo := fresh()
@@ -167,7 +172,7 @@
 		before := p.start
 		defer p.setStart(t, before)
 		p.setStart(t, &changed)
-		assertRefusal(t, "foreign-start-remote", errOperatorFinishUncertain, cardUnproven)
+		assertRefusal(t, "foreign-start-remote", errOperatorFinishUncertain, cardUnproven, turn)
 	})
 	refuse("busy", operatorFinishBusy(row.ID), func() func() {
 		undo := fresh()
@@ -213,7 +218,7 @@
 			t.Fatalf("action status after the dispatched push expired: got %q", got)
 		}
 		afterExpiry()
-		assertRefusal(t, "dispatched-unproven", errOperatorFinishPushUncertain, cardUnproven)
+		assertRefusal(t, "dispatched-unproven", errOperatorFinishPushUncertain, cardUnproven, turn)
 		if finishRecordFixtureFiles(t, files...) != before || *p.recordPosts != posts {
 			t.Fatal("unproven push changed the worktree, stores or POST count")
 		}
--- a/cmd/ailang-worldd/operator_finish_readback_test.go
+++ b/cmd/ailang-worldd/operator_finish_readback_test.go
@@ -14,6 +14,8 @@
 	"fmt"
 	"net/http"
 	"os"
+	"path/filepath"
+	"reflect"
 	"slices"
 	"strings"
 	"testing"
@@ -285,18 +287,94 @@
 		}
 		reservedYet = true
 	})
-	// Once its outcome is durable the read-back never runs again, and (S10d) a reserved push is
-	// never expired by the runner (S11 owns it).
+	// The fresh reservation is not read back a second time.
 	refuse("once", store.ErrOperatorMissing, "", func() func() { return at(card.CreatedAt + 30) })
-	t.Run("readback/reserved-not-expired", func(t *testing.T) {
+	t.Run("readback/reserved-expired", func(t *testing.T) {
 		defer at(card.ExpiresAt)()
-		before, rows := p.state(t), p.cardRows(t)
+		held, err := f.db.OperatorAction(ctx, row.ID, f.now)
+		if err != nil {
+			t.Fatal(err)
+		}
+		verb, found, err := f.db.VerbRequest(ctx, card.Request)
+		if err != nil || !found || verb.Outcome != store.VerbOutcomeApproved {
+			t.Fatalf("the real V3 decision did not persist: %+v %v", verb, err)
+		}
+		cas := operatorPreparationCAS(held)
+		kept, err := f.db.ReadOperatorFinishJournal(ctx, cas)
+		if err != nil || kept.Push != card.Request+"@"+v3.DecisionRef || kept.PushKey.Version != 1 || kept.PushPhase != "reserved" {
+			t.Fatalf("the real read-back did not leave the admitted reservation: %+v %v", kept, err)
+		}
+		// The push and later reconciliation rows continue from this v1 reservation.
+		defer p.exec(t, "UPDATE operator_actions SET state=?,owner=?,terminal_at=NULL,generation=? WHERE id=?",
+			held.State, held.Owner, held.Generation, row.ID)
+		repo := f.f.r.f
+		wt := f.path()
+		admin := presetGit(t, repo, "-C", wt, "rev-parse", "--absolute-git-dir")
+		files := []string{filepath.Join(wt, ".git"), filepath.Join(admin, "HEAD"), filepath.Join(admin, "index"),
+			filepath.Join(admin, "gitdir"), filepath.Join(admin, "commondir"), filepath.Join(f.home, "gh-call-log")}
+		refList := func() string {
+			return presetGit(t, repo, "--git-dir="+p.bare, "for-each-ref", "--format=%(refname) %(objectname)")
+		}
+		before, refs, disk, posts := p.state(t), refList(), finishRecordFixtureFiles(t, files...), *p.recordPosts
+		_, evidence, _ := strings.Cut(p.cardRows(t), "|")
 		line := "local commit " + j.Commit.SHA + " retained; PR confirmation " + card.Request + " verified; the push is admitted until the card expires"
 		var out, errOut syncBuffer
-		if err := p.run(); !errors.Is(err, store.ErrOperatorMissing) || p.state(t) != before || p.cardRows(t) != rows || reason() != "L"+line[1:] ||
-			runServiceRunner([]string{"finish-status", row.ID}, &out, &errOut, f.env) != exitOK || !strings.Contains(out.String(), "\n"+line+"\n") {
-			t.Fatalf("a reserved push expired or lost its verified line: %v %q", err, &out)
+		if reason() != "L"+line[1:] || runServiceRunner([]string{"finish-status", row.ID}, &out, &errOut, f.env) != exitOK ||
+			!strings.Contains(out.String(), "\n"+line+"\n") || errOut.String() != "" {
+			t.Fatalf("admitted status before runner expiry: %q %q", &out, &errOut)
+		}
+		if err := p.run(); err != nil {
+			t.Fatalf("expiry refused the admitted reservation: %v", err)
+		}
+		expired, err := f.db.OperatorAction(ctx, row.ID, f.now)
+		want := held
+		want.State, want.Owner, want.TerminalAt, want.Generation = "expired", "", card.ExpiresAt, held.Generation+1
+		_, afterEvidence, _ := strings.Cut(p.cardRows(t), "|")
+		updated := operatorPreparationCAS(expired)
+		got, journalErr := f.db.ReadOperatorFinishJournal(ctx, updated)
+		verbAfter, found, verbErr := f.db.VerbRequest(ctx, card.Request)
+		kept.CommitKey.Action, kept.PushKey.Action = updated, updated
+		if err != nil || journalErr != nil || !reflect.DeepEqual(expired, want) || !reflect.DeepEqual(got, kept) ||
+			evidence != afterEvidence || verbErr != nil || !found || !reflect.DeepEqual(verbAfter, verb) {
+			t.Fatalf("expiry changed the wrong rows or receipts: %+v %v %v %v", expired, err, journalErr, verbErr)
 		}
+		after := p.state(t)
+		if !slices.Equal(after[1:], before[1:]) || refList() != refs ||
+			finishRecordFixtureFiles(t, files...) != disk || *p.recordPosts != posts {
+			t.Fatal("expiry changed worktree, remote refs, registry, check counters or gh log")
+		}
+
+		docs := readStartFixtureFile(t, "../../docs/QUICKSTART.md")
+		_, example, found := strings.Cut(string(docs), "<!-- operator-finish-admitted-expiry-fixture -->\n")
+		command, example, commandEnd := strings.Cut(strings.TrimPrefix(example, "```sh\n"), "\n```\n\n```text\n")
+		printed, _, closed := strings.Cut(example, "\n```")
+		line = "local commit " + j.Commit.SHA + " retained; PR confirmation " + card.Request +
+			" expired after the push was admitted; no push was dispatched and the commit stays local"
+		if !found || !commandEnd || !closed || command != "ailang-worldd service runner finish-status ACTION-ID" ||
+			strings.NewReplacer("COMMIT-SHA", j.Commit.SHA, "REQUEST-ID", card.Request).Replace(printed) != line {
+			t.Fatalf("QUICKSTART lost the expired admitted push example: %q %q", command, printed)
+		}
+		argv := strings.Fields(strings.ReplaceAll(command, "ACTION-ID", row.ID))
+		out, errOut = syncBuffer{}, syncBuffer{}
+		if rc := runServiceRunner(argv[3:], &out, &errOut, f.env); rc != exitOK ||
+			!strings.Contains(out.String(), "\n"+line+"\n") || !strings.Contains(out.String(), "finish action "+row.ID+" expired\n") ||
+			errOut.String() != "" {
+			t.Fatalf("CLI expired admitted push status: rc=%d %q %q", rc, &out, &errOut)
+		}
+		var status struct{ State, Reason, ConfirmHref, PRHref string }
+		path := "/surface/operator-actions/" + row.ID
+		p.request("GET", path+"/status.json", nil, &status)
+		html := p.request("GET", path, nil, nil)
+		if !strings.Contains(html, `data-state="expired"`) || !strings.Contains(html, "L"+line[1:]) {
+			t.Fatalf("expired card HTML lost the durable state and status line")
+		}
+		if status.State != "expired" || status.Reason != "L"+line[1:] || status.ConfirmHref != "" || status.PRHref != "" {
+			t.Fatalf("card expired admitted push status: %+v", status)
+		}
+		if err := p.run(); !errors.Is(err, store.ErrOperatorMissing) || p.state(t) != after ||
+			refList() != refs || finishRecordFixtureFiles(t, files...) != disk || *p.recordPosts != posts || reason() != status.Reason {
+			t.Fatalf("expiry was offered again or changed evidence: %v", err)
+		}
 	})
 	p.linkRow(t, "reserved", row, func() string { return "" }, func() func() { return at(card.CreatedAt + 30) })
 	for _, read := range *p.objectReads {
--- a/cmd/ailang-worldd/operator_finish_runner.go
+++ b/cmd/ailang-worldd/operator_finish_runner.go
@@ -396,7 +396,7 @@
 		}
 	}
 	if j.Commit.State == store.OperatorLocalCommitDone && expired {
-		fmt.Fprintln(out, "local commit", j.Commit.SHA, "retained; PR confirmation", row.V3ID, "expired before the push was admitted; the commit stays local and unpushed, and the World app does not offer a fresh finish review for a committed worktree yet")
+		fmt.Fprintln(out, j.PushStatus(row.V3ID, true))
 	} else if j.Commit.State == store.OperatorLocalCommitDone && (row.State == "awaiting-pr-confirmation" || row.State == "succeeded") && j.PushPhase == "observed" {
 		href := ""
 		if repo, err := finishRepository(j.Pushed.Remote); err == nil {
@@ -404,7 +404,7 @@
 		}
 		fmt.Fprintln(out, j.RemoteStatus(row.V3ID, href, now, expiresAt, row.State == "succeeded"))
 	} else if j.Commit.State == store.OperatorLocalCommitDone && row.State == "awaiting-pr-confirmation" && j.Push != "" {
-		fmt.Fprintln(out, j.PushStatus(row.V3ID))
+		fmt.Fprintln(out, j.PushStatus(row.V3ID, false))
 	} else if j.Commit.State == store.OperatorLocalCommitDone && row.State == "awaiting-pr-confirmation" {
 		fmt.Fprintln(out, "local commit", j.Commit.SHA, "retained; PR confirmation", row.V3ID, "issued at /surface/confirm/"+row.V3ID+"; the runner reads it back after a key confirms it")
 	} else if j.Commit.State == store.OperatorLocalCommitDone {
--- a/design_docs/sketches/operatoraction.ail
+++ b/design_docs/sketches/operatoraction.ail
@@ -344,21 +344,31 @@
   !oversize && decodes && entriesDecode && present && episodeMatches && presetMatches
 }
 
--- OperatorFinishJournal.PushStatus: the line for a push before observation.
-export func finishPushLine(sha: string, request: string, phase: string, version: int) -> string ! {}
-tests [
-  (("abc", "vr-1", "reserved", 1),
+-- OperatorFinishJournal.PushStatus: retained commit before observation or at card expiry.
+export func finishPushLine(sha: string, request: string, phase: string, version: int, expired: bool) -> string ! {}
+tests [
+  (("abc", "vr-1", "reserved", 1, false),
    "local commit abc retained; PR confirmation vr-1 verified; the push is admitted until the card expires"),
-  (("abc", "vr-1", "reserved", 2),
+  (("abc", "vr-1", "reserved", 2, false),
    "local commit abc retained; PR confirmation vr-1 verified; push dispatched; outcome unproven, checking the remote without another push"),
-  (("abc", "vr-1", "observed", 2),
-   "local commit abc retained; PR confirmation vr-1 verified; the push is admitted until the card expires")
+  (("abc", "vr-1", "observed", 2, false),
+   "local commit abc retained; PR confirmation vr-1 verified; the push is admitted until the card expires"),
+  (("abc", "vr-1", "reserved", 1, true),
+   "local commit abc retained; PR confirmation vr-1 expired after the push was admitted; no push was dispatched and the commit stays local"),
+  (("abc", "vr-1", "", 0, true),
+   "local commit abc retained; PR confirmation vr-1 expired before the push was admitted; the commit stays local and unpushed, and the World app does not offer a fresh finish review for a committed worktree yet"),
+  (("abc", "vr-1", "reserved", 2, true),
+   "local commit abc retained; PR confirmation vr-1 verified; push dispatched; outcome unproven, checking the remote without another push")
 ]
 {
-  let line = "local commit ${sha} retained; PR confirmation ${request} verified; ";
+  let line = "local commit ${sha} retained; PR confirmation ${request} "
   if phase == "reserved" && version == 2
-  then "${line}push dispatched; outcome unproven, checking the remote without another push"
-  else "${line}the push is admitted until the card expires"
+  then "${line}verified; push dispatched; outcome unproven, checking the remote without another push"
+  else if expired
+  then if phase == "reserved" && version == 1
+       then "${line}expired after the push was admitted; no push was dispatched and the commit stays local"
+       else "${line}expired before the push was admitted; the commit stays local and unpushed, and the World app does not offer a fresh finish review for a committed worktree yet"
+  else "${line}verified; the push is admitted until the card expires"
 }
 
 -- OperatorFinishJournal.RemoteStatus: the finish line after a verified push.
--- a/docs/QUICKSTART.md
+++ b/docs/QUICKSTART.md
@@ -2265,7 +2265,20 @@
 ```text
 local commit COMMIT-SHA retained; PR confirmation REQUEST-ID verified; push dispatched; outcome unproven, checking the remote without another push
 ```
+
+If the card expires after the runner admits the push but before dispatch, the
+runner marks the action `expired`. The admitted reservation and card remain in
+the journal. The commit stays local. Run this command or reload the action card.
 
+<!-- operator-finish-admitted-expiry-fixture -->
+```sh
+ailang-worldd service runner finish-status ACTION-ID
+```
+
+```text
+local commit COMMIT-SHA retained; PR confirmation REQUEST-ID expired after the push was admitted; no push was dispatched and the commit stays local
+```
+
 After the push receipt, the runner looks for the approved pull request. If it
 needs the `ailang-world` label, it creates the label only when the approved card
 allows it and GitHub still reports it missing. The runner opens the pull request
--- a/host/daemon/surface_operator_read.go
+++ b/host/daemon/surface_operator_read.go
@@ -163,7 +163,7 @@
 				status.Reason = "Local commit " + j.Commit.SHA + " retained; PR confirmation " + row.V3ID + " issued at /surface/confirm/" + row.V3ID + "; the runner reads it back after a key confirms it"
 			}
 			if row.State == "awaiting-pr-confirmation" && j.Push != "" {
-				line := j.PushStatus(row.V3ID)
+				line := j.PushStatus(row.V3ID, false)
 				status.Reason = "L" + line[1:]
 			}
 			if (row.State == "awaiting-pr-confirmation" || row.State == "succeeded") && j.PushPhase == "observed" {
@@ -172,7 +172,8 @@
 				status.Reason = "L" + line[1:]
 			}
 			if expired {
-				status.Reason = "Local commit " + j.Commit.SHA + " retained; PR confirmation " + row.V3ID + " expired before the push was admitted; the commit stays local and unpushed, and the World app does not offer a fresh finish review for a committed worktree yet"
+				line := j.PushStatus(row.V3ID, true)
+				status.Reason = "L" + line[1:]
 			}
 		case j.OpenCheck || j.CommitPhase == "reserved":
 			status.Reason = "Finish outcome uncertain; inspect durable receipts"
--- a/host/store/operator_finish_admitted_expiry_test.go
+++ b/host/store/operator_finish_admitted_expiry_test.go
@@ -0,0 +1,180 @@
+package store
+
+import (
+	"encoding/hex"
+	"errors"
+	"reflect"
+	"strings"
+	"testing"
+
+	"github.com/sunholo-data/ailang-world/host/approval"
+	"github.com/sunholo-data/ailang-world/host/approval/approvaltest"
+	"github.com/sunholo-data/ailang-world/host/hashref"
+)
+
+// Link the canonical card and admit a push through the real store. The route
+// worker separately proves that the decision object comes from a signed V3
+// ceremony. This fixture starts at the credential-store consume boundary.
+func admittedExpiryFixture(t *testing.T) (*Credentials, OperatorCAS, OperatorFinishCard, string) {
+	t.Helper()
+	ctx := testCtx(t)
+	c, cas, card := cardFixture(t)
+	const owner, name = "runner", "expiry-fixture"
+	signer := approvaltest.NewSigner(93)
+	use := ApproverUse{Name: name, Format: "ssh", PublicKey: signer.PublicKey().Blob}
+	if err := c.EnrolApprover(ctx, ApproverRow{Name: name, Format: use.Format, PublicKey: use.PublicKey, EnrolledAt: card.CreatedAt}); err != nil {
+		t.Fatal(err)
+	}
+	if err := c.LinkOperatorFinishCard(ctx, cas, owner, card, card.CreatedAt); err != nil {
+		t.Fatal(err)
+	}
+	cas.Generation++
+	vrPut(t, c, card.Row("w1"), card.CreatedAt)
+	digest, _ := hex.DecodeString(card.Digest)
+	challenge, _ := hex.DecodeString(card.Challenge)
+	msg, err := approval.VerbMessage([32]byte(digest), [32]byte(challenge), card.ExpiresAt)
+	if err != nil {
+		t.Fatal(err)
+	}
+	artifact := signer.Sign(approval.VerbNamespace, msg)
+	decision := hashref.SumSHA256(artifact).String()
+	by := use.Format + ":" + use.Name
+	if err := c.ConsumeVerbRequest(ctx, card.Request, card.Digest, use, by, artifact, decision, card.CreatedAt+10); err != nil {
+		t.Fatal(err)
+	}
+	if err := c.ReserveOperatorFinishPush(ctx, cas, owner, card, by, decision, card.CreatedAt+20); err != nil {
+		t.Fatal(err)
+	}
+	cas.Generation++
+	return c, cas, card, card.Request + "@" + decision
+}
+
+func TestOperatorFinishAdmittedExpiry(t *testing.T) {
+	ctx := testCtx(t)
+	t.Run("admitted", func(t *testing.T) {
+		c, cas, card, push := admittedExpiryFixture(t)
+		now := card.ExpiresAt
+		before := cleanupStoreEvidence(t, c)
+		selected, err := c.NextOperatorFinishCard(ctx, now)
+		if err != nil || selected.ID != cas.ID || selected.Generation != cas.Generation || cleanupStoreEvidence(t, c) != before {
+			t.Fatalf("expired admitted push was not selected without a write: %+v %v", selected, err)
+		}
+		if _, err := c.NextOperatorFinishPush(ctx, now); !errors.Is(err, ErrOperatorMissing) || cleanupStoreEvidence(t, c) != before {
+			t.Fatalf("expired admitted push was offered for dispatch: %v", err)
+		}
+		j, err := c.ReadOperatorFinishJournal(ctx, cas)
+		if err != nil || j.Commit.SHA != card.SHA || j.Push != push || j.PushKey.Version != 1 || j.PushPhase != "reserved" {
+			t.Fatalf("missing admitted evidence: %+v %v", j, err)
+		}
+		cardKey := OperatorStepKey{Action: cas, Kind: "v3-card", Identity: card.Request}
+		frozen, err := c.OperatorStep(ctx, cardKey)
+		if err != nil {
+			t.Fatal(err)
+		}
+		stepsBefore := cardState(t, c)
+		_, stepsBefore, _ = strings.Cut(stepsBefore, "|")
+		if err := c.ExpireOperatorFinishCard(ctx, cas, "runner", card, now); err != nil {
+			t.Fatalf("expiry refused a linked v1 reservation: %v", err)
+		}
+
+		want := selected
+		want.State, want.Owner, want.TerminalAt, want.Generation = "expired", "", now, cas.Generation+1
+		row, err := c.OperatorAction(ctx, cas.ID, now)
+		_, stepsAfter, _ := strings.Cut(cardState(t, c), "|")
+		if err != nil || !reflect.DeepEqual(row, want) || stepsAfter != stepsBefore {
+			t.Fatalf("expiry changed the wrong rows: %+v %v", row, err)
+		}
+		cas.Generation++
+		cardKey.Action = cas
+		kept, err := c.OperatorStep(ctx, cardKey)
+		after, journalErr := c.ReadOperatorFinishJournal(ctx, cas)
+		j.CommitKey.Action, j.PushKey.Action = cas, cas
+		if err != nil || journalErr != nil || !reflect.DeepEqual(frozen, kept) || !reflect.DeepEqual(after, j) {
+			t.Fatalf("expiry lost durable evidence: %+v %v %v", after, err, journalErr)
+		}
+	})
+	for _, tc := range []struct{ name, edit string }{
+		{"wrong-owner", "UPDATE operator_action_steps SET owner='other' WHERE kind='push'"},
+		{"wrong-identity", "UPDATE operator_action_steps SET identity=identity||'-other' WHERE kind='push'"},
+		{"observed-v1", "UPDATE operator_action_steps SET phase='observed' WHERE kind='push'"},
+		{"non-approved-decision", "UPDATE verb_requests SET outcome='superseded',approved_by=NULL,artifact=NULL"},
+	} {
+		t.Run(tc.name, func(t *testing.T) {
+			c, cas, card, _ := admittedExpiryFixture(t)
+			operatorExec(t, c, tc.edit)
+			before := cleanupStoreEvidence(t, c)
+			if _, err := c.NextOperatorFinishCard(ctx, card.ExpiresAt); !errors.Is(err, ErrOperatorMissing) || cleanupStoreEvidence(t, c) != before {
+				t.Fatalf("malformed reservation was selected: %v", err)
+			}
+			if err := c.ExpireOperatorFinishCard(ctx, cas, "runner", card, card.ExpiresAt); !errors.Is(err, ErrOperatorConflict) || cleanupStoreEvidence(t, c) != before {
+				t.Fatalf("expiry crossed the malformed reservation: %v", err)
+			}
+		})
+	}
+}
+
+func TestOperatorFinishExpiryDispatchRace(t *testing.T) {
+	ctx := testCtx(t)
+	for _, order := range []string{"dispatch-wins", "expiry-wins", "concurrent"} {
+		t.Run(order, func(t *testing.T) {
+			c, cas, card, push := admittedExpiryFixture(t)
+			dispatch := func() error { return c.BeginOperatorFinishPush(ctx, cas, "runner", card, push, card.ExpiresAt-1) }
+			expire := func() error { return c.ExpireOperatorFinishCard(ctx, cas, "runner", card, card.ExpiresAt) }
+			var dispatchErr, expiryErr error
+			var beforeLoser [32]byte
+			switch order {
+			case "dispatch-wins":
+				dispatchErr = dispatch()
+				beforeLoser = cleanupStoreEvidence(t, c)
+				expiryErr = expire()
+			case "expiry-wins":
+				expiryErr = expire()
+				beforeLoser = cleanupStoreEvidence(t, c)
+				dispatchErr = dispatch()
+			case "concurrent":
+				start := make(chan struct{})
+				dispatched, expired := make(chan error, 1), make(chan error, 1)
+				go func() { <-start; dispatched <- dispatch() }()
+				go func() { <-start; expired <- expire() }()
+				close(start)
+				dispatchErr, expiryErr = <-dispatched, <-expired
+			}
+			if order != "concurrent" && cleanupStoreEvidence(t, c) != beforeLoser {
+				t.Fatal("the losing CAS changed the store")
+			}
+			if dispatchErr == nil && errors.Is(expiryErr, ErrOperatorConflict) {
+				if order == "expiry-wins" {
+					t.Fatal("dispatch crossed a completed expiry")
+				}
+				before := cleanupStoreEvidence(t, c)
+				if _, err := c.NextOperatorFinishCard(ctx, card.ExpiresAt); !errors.Is(err, ErrOperatorMissing) || cleanupStoreEvidence(t, c) != before {
+					t.Fatalf("card selector revisited the dispatched push: %v", err)
+				}
+				if got, err := c.NextOperatorFinishPush(ctx, card.ExpiresAt); err != nil || got.ID != cas.ID || cleanupStoreEvidence(t, c) != before {
+					t.Fatalf("read-only reconciliation was lost: %+v %v", got, err)
+				}
+				if err := expire(); !errors.Is(err, ErrOperatorConflict) || cleanupStoreEvidence(t, c) != before {
+					t.Fatalf("expiry crossed the dispatch: %v", err)
+				}
+				return
+			}
+			if expiryErr != nil || !errors.Is(dispatchErr, ErrOperatorConflict) || order == "dispatch-wins" {
+				t.Fatalf("want exactly one winner, expiry=%v dispatch=%v", expiryErr, dispatchErr)
+			}
+			before := cleanupStoreEvidence(t, c)
+			row, err := c.OperatorAction(ctx, cas.ID, card.ExpiresAt)
+			if err != nil || row.State != "expired" || row.Owner != "" || row.Generation != cas.Generation+1 {
+				t.Fatalf("expiry winner lost its terminal row: %+v %v", row, err)
+			}
+			final := cas
+			final.Generation++
+			j, err := c.ReadOperatorFinishJournal(ctx, final)
+			if err != nil || j.PushKey.Version != 1 || j.PushPhase != "reserved" || j.Push != push {
+				t.Fatalf("expiry winner lost the undispatched receipt: %+v %v", j, err)
+			}
+			if err := dispatch(); !errors.Is(err, ErrOperatorConflict) || cleanupStoreEvidence(t, c) != before {
+				t.Fatalf("dispatch crossed expiry: %v", err)
+			}
+		})
+	}
+}
--- a/host/store/operator_finish_card.go
+++ b/host/store/operator_finish_card.go
@@ -143,8 +143,8 @@
 // awaiting action whose fresh frozen card has no V3 row and no live pending
 // competitor for the episode (design §3.3), or (S10c) an awaiting action whose
 // fresh card's V3 row was approved and whose push is not yet reserved, for the
-// read-back; once reserved it is never selected again; or (S10d, judge-454 N1) an awaiting action
-// whose card expired before its push was reserved, for the expiry transition. It selects by the action's own
+// read-back; or an awaiting action whose card expired before dispatch, for the expiry transition.
+// It selects by the action's own
 // recorded owner, as NextOperatorFinish does: the caller acts on it only while
 // its own heartbeat is the live one (one kernel runner lock), so a previous
 // runner process's action is recovered and a live runner's is never taken.
@@ -167,17 +167,27 @@
 		OR state='awaiting-pr-confirmation'
 		AND EXISTS (SELECT 1 FROM operator_action_steps s WHERE s.action_id=operator_actions.id AND s.kind='v3-card'
 			AND s.identity=operator_actions.v3_id AND s.owner=operator_actions.owner AND json_extract(s.receipt,'$.expiresAt')<=?)
-		AND NOT EXISTS (SELECT 1 FROM operator_action_steps s WHERE s.action_id=operator_actions.id AND s.kind='push'))
+		AND `+finishCardCanExpire+`)
 		ORDER BY created_at,id LIMIT 1`, now, now, now))
 }
+
+// An existing push permits expiry only while it is the linked decision's
+// undispatched reservation under the action's owner. Its exact identity is
+// unique by schema, so any second or malformed push also blocks expiry.
+const finishCardCanExpire = `NOT EXISTS (
+	SELECT 1 FROM operator_action_steps p
+	WHERE p.action_id=operator_actions.id AND p.kind='push'
+	AND (p.phase<>'reserved' OR p.version<>1 OR p.owner<>operator_actions.owner
+		OR NOT EXISTS (SELECT 1 FROM verb_requests v WHERE v.request_id=operator_actions.v3_id
+			AND v.outcome='approved' AND p.identity=v.request_id||'@'||v.decision_ref)))`
 
 // ExpireOperatorFinishCard is the awaiting card's expiry transition (design §3.3 "Awaiting PR
 // confirmation ... expires/cancels", "Expired / cancelled: preserve effects and status", judge-454
 // N1): in one CAS update the awaiting finish action at cas, under owner, whose linked card is
-// exactly card, whose card has expired at now and whose push was never reserved, becomes expired
-// at the card's own expiry. Its owner is released, so a fresh finish review may be requested; the
-// commit, the v3-card step, v3_id and the V3 row are kept, and a linked card whose action no
-// longer awaits it is never consumed (operatorCardLive). A reserved push is never expired here.
+// exactly card and has expired at now, becomes expired at the card's own expiry if no push was
+// dispatched. It releases the owner and keeps the commit, v3_id and all receipts, including any
+// admitted push. BeginOperatorFinishPush and this update fence each other in SQLite: dispatch
+// advances the step, and expiry advances the action and removes its owner.
 func (c *Credentials) ExpireOperatorFinishCard(ctx context.Context, cas OperatorCAS, owner string, card OperatorFinishCard, now int64) error {
 	if err := c.operatorAccess(ctx); err != nil {
 		return err
@@ -193,7 +203,7 @@
 		WHERE id=? AND digest=? AND generation=? AND owner=? AND kind='finish' AND state='awaiting-pr-confirmation' AND v3_id=?
 		AND EXISTS (SELECT 1 FROM operator_action_steps s WHERE s.action_id=operator_actions.id AND s.kind='v3-card'
 			AND s.identity=operator_actions.v3_id AND s.owner=operator_actions.owner AND s.receipt=?)
-		AND NOT EXISTS (SELECT 1 FROM operator_action_steps p WHERE p.action_id=operator_actions.id AND p.kind='push')`,
+		AND `+finishCardCanExpire,
 		card.ExpiresAt, cas.ID, cas.Digest[:], cas.Generation, owner, card.Request, receipt)
 	return operatorChangedOne(res, err)
 }
--- a/host/store/operator_finish_expiry_test.go
+++ b/host/store/operator_finish_expiry_test.go
@@ -10,7 +10,7 @@
 // awaiting action whose linked card expired before its push was reserved is offered once for the
 // expiry transition and becomes expired at the card's own expiry with its owner released. The
 // commit, the v3-card step, v3_id and the V3 row are kept, the linked card can no longer be
-// consumed, and a reserved push is never expired here. Every refusal writes nothing (cardState).
+// consumed. A linked admitted push can also expire before dispatch. Every refusal writes nothing (cardState).
 func TestOperatorFinishCardExpiry(t *testing.T) {
 	ctx := testCtx(t)
 	linked := func(t *testing.T, approve bool) (*Credentials, OperatorCAS, OperatorFinishCard) {
@@ -114,13 +114,13 @@
 			}
 		})
 	}
-	t.Run("reserved-not-offered", func(t *testing.T) {
+	t.Run("admitted-offered-only-at-expiry", func(t *testing.T) {
 		c, cas, card := linked(t, true)
 		if err := c.ReserveOperatorFinishPush(ctx, cas, "runner", card, "ssh:mark-ssh", vrDecision, card.ExpiresAt-1); err != nil {
 			t.Fatal(err)
 		}
-		if selected(t, c, card.ExpiresAt) || selected(t, c, card.ExpiresAt+600) {
-			t.Fatal("a reserved push was offered for the expiry transition")
+		if selected(t, c, card.ExpiresAt-1) || !selected(t, c, card.ExpiresAt) || !selected(t, c, card.ExpiresAt+600) {
+			t.Fatal("the admitted push must be offered for expiry only after its card expires")
 		}
 	})
 }
--- a/host/store/operator_finish_push.go
+++ b/host/store/operator_finish_push.go
@@ -27,13 +27,19 @@
 	OperatorFinishPushDispatched int64 = 2
 )
 
-// PushStatus projects an admitted push before the exact remote ref is observed.
-func (j OperatorFinishJournal) PushStatus(request string) string {
-	line := "local commit " + j.Commit.SHA + " retained; PR confirmation " + request + " verified; "
+// PushStatus projects the retained commit before a push is observed, including card expiry.
+func (j OperatorFinishJournal) PushStatus(request string, expired bool) string {
+	line := "local commit " + j.Commit.SHA + " retained; PR confirmation " + request + " "
 	if j.PushPhase == "reserved" && j.PushKey.Version == OperatorFinishPushDispatched {
-		return line + "push dispatched; outcome unproven, checking the remote without another push"
+		return line + "verified; push dispatched; outcome unproven, checking the remote without another push"
 	}
-	return line + "the push is admitted until the card expires"
+	if expired {
+		if j.PushPhase == "reserved" && j.PushKey.Version == OperatorFinishPushAdmitted {
+			return line + "expired after the push was admitted; no push was dispatched and the commit stays local"
+		}
+		return line + "expired before the push was admitted; the commit stays local and unpushed, and the World app does not offer a fresh finish review for a committed worktree yet"
+	}
+	return line + "verified; the push is admitted until the card expires"
 }
 
 // NextOperatorFinishPush is the runner's bounded selector for the push turn (S11, judge-454 N2): an
--- a/host/store/operator_finish_push_status_test.go
+++ b/host/store/operator_finish_push_status_test.go
@@ -16,7 +16,7 @@
 	} {
 		t.Run(tt.name, func(t *testing.T) {
 			j := OperatorFinishJournal{Commit: OperatorFinishLocalCommit{SHA: "oid"}, PushPhase: tt.phase, PushKey: OperatorStepKey{Version: tt.version}}
-			if got := j.PushStatus("req"); got != tt.want {
+			if got := j.PushStatus("req", false); got != tt.want {
 				t.Fatalf("push status = %q, want %q", got, tt.want)
 			}
 		})
--- a/host/store/operator_finish_push_test.go
+++ b/host/store/operator_finish_push_test.go
@@ -108,7 +108,7 @@
 		before := cardState(t, c)
 		cas.Generation++
 		if err := c.ReserveOperatorFinishPush(ctx, cas, "runner", card, approver, vrDecision, card.ExpiresAt-1); !errors.Is(err, ErrOperatorConflict) ||
-			cardState(t, c) != before || selected(t, c, card.CreatedAt+20) || selected(t, c, card.ExpiresAt) {
+			cardState(t, c) != before || selected(t, c, card.CreatedAt+20) || !selected(t, c, card.ExpiresAt) {
 			t.Fatalf("a second reservation or read-back: %v", err)
 		}
 	})
--- a/host/store/operatorderive_drift_test.go
+++ b/host/store/operatorderive_drift_test.go
@@ -106,7 +106,7 @@
 				PushPhase: sketchtest.Str(tb, a, 2),
 				PushKey:   OperatorStepKey{Version: sketchtest.Int(tb, a, 3)},
 			}
-			return j.PushStatus(sketchtest.Str(tb, a, 1))
+			return j.PushStatus(sketchtest.Str(tb, a, 1), sketchtest.Bool(tb, a, 4))
 		},
 		"finishRemoteLine": func(tb testing.TB, a []any) any {
 			j := OperatorFinishJournal{Commit: OperatorFinishLocalCommit{SHA: sketchtest.Str(tb, a, 0)},
--- a/scripts/verify_ail.sh
+++ b/scripts/verify_ail.sh
@@ -628,7 +628,7 @@
     "countAllowed": 3,
     # row 275 follow-up B: the operator derivations
     "runnerAvailable": 11, "launchProcessStatus": 7, "startReviewFound": 6, "finishReviewFound": 7,
-    "finishPushLine": 3, "finishRemoteLine": 9, "finishPRNumber": 12, "mintResolution": 3, "startActionShape": 2,
+    "finishPushLine": 6, "finishRemoteLine": 9, "finishPRNumber": 12, "mintResolution": 3, "startActionShape": 2,
     "finishActionShape": 2,
 }
 required = {"%s_test_%d" % (f, i) for f, n in OPERATORACTION_TESTS.items() for i in range(1, n + 1)}
````
