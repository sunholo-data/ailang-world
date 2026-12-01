# Sprint S11g — row 243, address-bar verbs V4

## 0. Scope and outcome

**Outcome A, subject to the outside release gates.** M1 closes judge-463's behavioural gaps, then M2 records a definitive push rejection and reports it through the existing finish status. M3, the successor finish, moves first to S11h. The controller's order comes from the iteration-463 record at `design_docs/world-mission-log.md:2504–2506` and S11f §8 at `design_docs/planned/w-world-address-bar-verbs-v4s11f-sprint-plan.md:2747–2757`. The r1 design remains the ratified design.

## 1. Measurements

### 1.1 Base and provenance

| Item | Evidence |
|---|---|
| Sprint slot | `/Users/voightkampff/.ailang-slots/ailang-world/world/exec-1` on `sprint/world-iter464-row243-v4s11g`. HEAD verified `a103a9842835d80a4de80127f77a8b82d872fa66`. The two S11g plan files are untracked at handoff. |
| Previous landing | S11f merge `38467434`, CI run 46546302549, 3/3 per controller. The base is the docs-only record merge. Judge-463 PASS 84. |
| Authority | r1 §2.2 at `w-world-address-bar-verbs-v4.md:62–72` governs lock, runner and credential boundaries. §8 at :367–397 governs slicing. §10 at :430–439 carries the authorization ledger and §11 at :441–448 the experiment boundary. W17 :712–716, W21 :736–740 and W28 :778–782 trace the existing terminal, cleanup and record seams. |
| Roles | Planner and executor `codex:gpt-6.2-sol`. Planner resolver `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin`. Controller runs the real listener, whole-package and Chrome legs. |
| Sources | Read-only prior scratch and reports are under `$HOME/.ailang/state/world-iter463`, `world-iter462` and `world-iter456`. Use the exact judge-463 edits checked in §5 and the recorded base sets of this iteration. |

Paths abbreviated as `w-world-address-bar-verbs-v4.md` in design citations refer to the revision r1 file in `design_docs/planned/`.

### 1.2 Size and cut

| Stage | Scoped added / deleted | Scoped cumulative | Unfiltered stage-only | Sketch added / deleted | Stage files |
|---|---|---|---|---|---|
| M1 | +114 / −11 | 125 | 127 | +5 / −1 | 5 |
| M2 | +525 / −34 | 559 | 563 | +21 / −11 | 17 |

The controller measures `git diff -M --numstat a103a9842835d80a4de80127f77a8b82d872fa66 HEAD -- cmd host docs app design_docs/sketches` at each commit and repeats without the path filter. The planner used Git's numstat on each pair of archive files and checked the file inventory against a complete archive comparison. Each stage contains the cumulative patch set. The separate sketch column is included in the scoped count.

````text numstat-M1
30	1	cmd/ailang-worldd/operator_finish_push_test.go
5	1	design_docs/sketches/operatoraction.ail
33	9	host/store/operator_finish_admitted_expiry_test.go
46	0	host/store/operator_finish_cleanup_test.go
1	1	scripts/verify_ail.sh
NUMSTAT_TOTAL 115 12 127
````

````text numstat-M2
23	1	cmd/ailang-worldd/operator_finish_push.go
134	1	cmd/ailang-worldd/operator_finish_push_test.go
3	3	cmd/ailang-worldd/operator_finish_runner.go
1	1	cmd/ailang-worldd/operator_runner.go
21	11	design_docs/sketches/operatoraction.ail
13	0	docs/QUICKSTART.md
4	4	host/daemon/surface_operator_read.go
33	9	host/store/operator_finish_admitted_expiry_test.go
46	0	host/store/operator_finish_cleanup_test.go
20	1	host/store/operator_finish_push.go
1	1	host/store/operator_finish_push_status_test.go
93	0	host/store/operator_finish_push_test.go
1	1	host/store/operatorderive_drift_test.go
26	0	host/worktree/push.go
94	0	host/worktree/push_test.go
12	1	host/worktree/worktree.go
2	2	scripts/verify_ail.sh
NUMSTAT_TOTAL 527 36 563
````

````text numstat-increment-M2
23	1	cmd/ailang-worldd/operator_finish_push.go
104	0	cmd/ailang-worldd/operator_finish_push_test.go
3	3	cmd/ailang-worldd/operator_finish_runner.go
1	1	cmd/ailang-worldd/operator_runner.go
19	13	design_docs/sketches/operatoraction.ail
13	0	docs/QUICKSTART.md
4	4	host/daemon/surface_operator_read.go
20	1	host/store/operator_finish_push.go
1	1	host/store/operator_finish_push_status_test.go
93	0	host/store/operator_finish_push_test.go
1	1	host/store/operatorderive_drift_test.go
26	0	host/worktree/push.go
94	0	host/worktree/push_test.go
12	1	host/worktree/worktree.go
2	2	scripts/verify_ail.sh
NUMSTAT_TOTAL 416 28 444
````

Apply Outcome B by cutting from M3 to M2 if an outside gate makes that necessary. M1 remains required in either outcome. If M2 is cut, the final M1 commit must run the full M1 commit guards, including its sketch verification. M3 shipment needs its own tested retained-commit authority path and a demonstrated runner race delta. §8 records its measured base seams.

### 1.3 Baseline, race budgets and timings

The per-package CI bound is 900 s (`scripts/verify_go.sh:159–164`). The controller supplied these merge readings.

| Merge | Cmd -race | Daemon -race |
|---|---:|---:|
| S11f, `38467434` | 334.5 s | 370.8 s |
| S11e, `ffbcb1a8` | 533.8 s | 508.4 s |
| S11d, `21e9bb6a` | 618.8 s | 622.9 s |

The whole-package stage legs compare with `$HOME/.ailang/state/world-iter464/base/`. Use the controller's recorded fail sets after both `baseline.A.done` and `baseline.B.done` report `ALL_DONE`. The base cmd-plain set contains the 11 row-271 reds and daemon-plain contains its three real-binary reds. Daemon-race recorded those three plus the existing load-sensitive `TestSeToolsRunBenchmarkTasksEndToEnd`. The controller's groups have no cmd-race row in `baseline.sh:19–41`. There is a dedicated **controller-only** `baseline-cmd-race.sh` in §6 for that recorded set if it is still missing at validation. Commit guards never generate a base set. Prior sets in `world-iter463/base/` supply context for load attribution.

````text recorded-base-legs
LEG store-plain rc=0 parser=0 timeouts=0 fails=0 secs=17
LEG store-race rc=0 parser=0 timeouts=0 fails=0 secs=55
LEG authority-plain rc=0 parser=0 timeouts=0 fails=0 secs=4
LEG agentrun-plain rc=0 parser=0 timeouts=0 fails=0 secs=17
LEG verbs-plain rc=0 parser=0 timeouts=0 fails=0 secs=1
LEG surfacepage-plain rc=0 parser=0 timeouts=0 fails=0 secs=4
LEG surfacepage-race rc=0 parser=0 timeouts=0 fails=0 secs=9
LEG checkrun-race rc=0 parser=0 timeouts=0 fails=0 secs=3
LEG worktree-race rc=0 parser=0 timeouts=0 fails=0 secs=4
LEG worktree-plain rc=0 parser=0 timeouts=0 fails=0 secs=3
LEG lawratchet-plain rc=0 parser=0 timeouts=0 fails=0 secs=2
LEG daemon-plain rc=1 parser=0 timeouts=0 fails=3 secs=375
LEG cmd-plain rc=1 parser=0 timeouts=0 fails=11 secs=357
LEG verifygate-plain rc=0 parser=0 timeouts=0 fails=0 secs=332
LEG broker-plain rc=1 parser=0 timeouts=0 fails=1 secs=426
LEG daemon-race rc=1 parser=0 timeouts=0 fails=4 secs=832
````

| New cmd/daemon test or witness | Planner result | Release check |
|---|---|---|
| `TestOperatorFinishRouteWorker/push/dispatched-unproven/at-expiry` | PENDING-OUTSIDE. It invokes the real daemon fixture. | Whole worker `-race`, exact command in §4. Print the row duration and the top-level paired delta. |
| `TestOperatorFinishRouteWorker/push/definitively-rejected` including `terminal-write-refused` and `runner-replaced` | PENDING-OUTSIDE. These use the same listener. | Whole worker `-race`. Report the parent and both child durations. Count the parent once in the package delta. |
| `TestOperatorFinishCleanupCredentialFreeze` | Existing 501-row real-store witness measured in unchanged form. | Zero timing credit. No batch credential mint and no new revoke path. |
| `host/daemon` | M2 projection only. Direct new test time 0 s. | Pair the inherited card tests and record whole package timing outside. |

Compare the minimum of three successful base/stage focused readings. The controller prints all readings with `uptime`. The added cmd cap is 12 s and the added daemon cap is 10 s. Race timings at this base vary under load. Whole cmd/daemon legs are **PENDING — controller to measure** per §4.

| Stage | Focused package | Pairs | Minimum paired delta |
|---|---|---|---|
| M1 | cmd/ailang-worldd | 3 | -4.75 s |
| M1 | host/store | 3 | -2.90 s |
| M2 | cmd/ailang-worldd | 3 | -4.33 s |
| M2 | host/store | 3 | -0.93 s |
| M2 | host/worktree | 3 | +1.74 s |

````text race-M1
1-base-ailang-worldd load= 3:40  4 users, load averages: 21.06 19.60 13.50
--- PASS: TestOperatorFinishCleanupCredentialFreeze (10.31s)
1-base-store load= 3:41  4 users, load averages: 23.22 20.65 14.38
--- PASS: TestOperatorFinishAdmittedExpiry (0.62s)
--- PASS: TestOperatorFinishExpiryDispatchRace (0.30s)
--- PASS: TestOperatorFinishCleanupCAS (0.25s)
--- PASS: TestOperatorFinishPushStatus (0.00s)
1-stage-ailang-worldd load= 3:41  4 users, load averages: 24.76 21.20 14.72
--- PASS: TestOperatorFinishCleanupCredentialFreeze (5.56s)
1-stage-store load= 3:42  4 users, load averages: 22.03 21.06 15.01
--- PASS: TestOperatorFinishAdmittedExpiry (0.94s)
--- PASS: TestOperatorFinishExpiryDispatchRace (0.38s)
--- PASS: TestOperatorFinishCleanupCAS (0.47s)
--- PASS: TestOperatorFinishPushStatus (0.00s)
RACE_DELTA cmd/ailang-worldd 1 base=10.31 stage=5.56 delta=-4.75
RACE_DELTA host/store 1 base=1.18 stage=1.88 delta=0.70
2-base-ailang-worldd load= 3:42  4 users, load averages: 20.76 20.82 14.99
--- PASS: TestOperatorFinishCleanupCredentialFreeze (11.05s)
2-base-store load= 3:43  4 users, load averages: 23.26 21.38 15.29
--- PASS: TestOperatorFinishAdmittedExpiry (2.28s)
--- PASS: TestOperatorFinishExpiryDispatchRace (1.35s)
--- PASS: TestOperatorFinishCleanupCAS (0.86s)
--- PASS: TestOperatorFinishPushStatus (0.00s)
2-stage-ailang-worldd load= 3:43  4 users, load averages: 24.03 21.60 15.44
--- PASS: TestOperatorFinishCleanupCredentialFreeze (8.49s)
2-stage-store load= 3:43  4 users, load averages: 23.02 21.50 15.51
--- PASS: TestOperatorFinishAdmittedExpiry (0.79s)
--- PASS: TestOperatorFinishExpiryDispatchRace (0.41s)
--- PASS: TestOperatorFinishCleanupCAS (0.39s)
--- PASS: TestOperatorFinishPushStatus (0.00s)
RACE_DELTA cmd/ailang-worldd 2 base=11.05 stage=8.49 delta=-2.56
RACE_DELTA host/store 2 base=4.51 stage=1.61 delta=-2.90
3-base-ailang-worldd load= 3:43  4 users, load averages: 21.89 21.29 15.48
--- PASS: TestOperatorFinishCleanupCredentialFreeze (4.70s)
3-base-store load= 3:43  4 users, load averages: 19.67 20.84 15.38
--- PASS: TestOperatorFinishAdmittedExpiry (0.64s)
--- PASS: TestOperatorFinishExpiryDispatchRace (0.42s)
--- PASS: TestOperatorFinishCleanupCAS (0.25s)
--- PASS: TestOperatorFinishPushStatus (0.00s)
3-stage-ailang-worldd load= 3:43  4 users, load averages: 19.67 20.84 15.38
--- PASS: TestOperatorFinishCleanupCredentialFreeze (3.22s)
3-stage-store load= 3:43  4 users, load averages: 18.59 20.58 15.35
--- PASS: TestOperatorFinishAdmittedExpiry (0.74s)
--- PASS: TestOperatorFinishExpiryDispatchRace (0.36s)
--- PASS: TestOperatorFinishCleanupCAS (0.34s)
--- PASS: TestOperatorFinishPushStatus (0.00s)
RACE_DELTA cmd/ailang-worldd 3 base=4.70 stage=3.22 delta=-1.48
RACE_DELTA host/store 3 base=1.33 stage=1.45 delta=0.12
````

````text race-M2
1-base-ailang-worldd load= 3:44  4 users, load averages: 18.59 20.58 15.35
--- PASS: TestOperatorFinishCleanupCredentialFreeze (4.26s)
1-base-store load= 3:44  4 users, load averages: 18.08 20.41 15.35
--- PASS: TestOperatorFinishAdmittedExpiry (0.67s)
--- PASS: TestOperatorFinishExpiryDispatchRace (0.37s)
--- PASS: TestOperatorFinishCleanupCAS (0.29s)
--- PASS: TestOperatorFinishPushStatus (0.00s)
1-base-worktree load= 3:44  4 users, load averages: 17.19 20.18 15.30
1-stage-ailang-worldd load= 3:44  4 users, load averages: 17.19 20.18 15.30
--- PASS: TestOperatorFinishCleanupCredentialFreeze (3.28s)
1-stage-store load= 3:44  4 users, load averages: 14.57 19.34 15.14
--- PASS: TestOperatorFinishAdmittedExpiry (0.59s)
--- PASS: TestOperatorFinishExpiryDispatchRace (0.31s)
--- PASS: TestOperatorFinishCleanupCAS (0.28s)
--- PASS: TestOperatorFinishPushStatus (0.00s)
--- PASS: TestFailOperatorFinishPush (0.13s)
1-stage-worktree load= 3:44  4 users, load averages: 14.03 19.08 15.10
--- PASS: TestPushIsolatedDefinitiveRejection (3.28s)
RACE_DELTA cmd/ailang-worldd 1 base=4.26 stage=3.28 delta=-0.98
RACE_DELTA host/store 1 base=1.34 stage=1.32 delta=-0.02
RACE_DELTA host/worktree 1 base=0.68 stage=3.86 delta=3.18
2-base-ailang-worldd load= 3:44  4 users, load averages: 15.23 19.25 15.18
--- PASS: TestOperatorFinishCleanupCredentialFreeze (8.14s)
2-base-store load= 3:45  4 users, load averages: 17.62 19.54 15.35
--- PASS: TestOperatorFinishAdmittedExpiry (1.63s)
--- PASS: TestOperatorFinishExpiryDispatchRace (1.00s)
--- PASS: TestOperatorFinishCleanupCAS (0.42s)
--- PASS: TestOperatorFinishPushStatus (0.00s)
2-base-worktree load= 3:45  4 users, load averages: 18.45 19.68 15.43
2-stage-ailang-worldd load= 3:45  4 users, load averages: 18.73 19.72 15.47
--- PASS: TestOperatorFinishCleanupCredentialFreeze (3.81s)
2-stage-store load= 3:45  4 users, load averages: 17.13 19.30 15.44
--- PASS: TestOperatorFinishAdmittedExpiry (0.96s)
--- PASS: TestOperatorFinishExpiryDispatchRace (0.54s)
--- PASS: TestOperatorFinishCleanupCAS (0.43s)
--- PASS: TestOperatorFinishPushStatus (0.00s)
--- PASS: TestFailOperatorFinishPush (0.21s)
2-stage-worktree load= 3:45  4 users, load averages: 18.24 19.49 15.53
--- PASS: TestPushIsolatedDefinitiveRejection (2.10s)
RACE_DELTA cmd/ailang-worldd 2 base=8.14 stage=3.81 delta=-4.33
RACE_DELTA host/store 2 base=3.09 stage=2.16 delta=-0.93
RACE_DELTA host/worktree 2 base=1.06 stage=2.80 delta=1.74
3-base-ailang-worldd load= 3:45  4 users, load averages: 17.26 19.27 15.47
--- PASS: TestOperatorFinishCleanupCredentialFreeze (5.25s)
3-base-store load= 3:46  4 users, load averages: 16.36 19.01 15.43
--- PASS: TestOperatorFinishAdmittedExpiry (0.59s)
--- PASS: TestOperatorFinishExpiryDispatchRace (0.39s)
--- PASS: TestOperatorFinishCleanupCAS (0.31s)
--- PASS: TestOperatorFinishPushStatus (0.00s)
3-base-worktree load= 3:46  4 users, load averages: 16.36 19.01 15.43
3-stage-ailang-worldd load= 3:46  4 users, load averages: 17.69 19.24 15.53
--- PASS: TestOperatorFinishCleanupCredentialFreeze (3.40s)
3-stage-store load= 3:46  4 users, load averages: 17.40 19.15 15.52
--- PASS: TestOperatorFinishAdmittedExpiry (0.77s)
--- PASS: TestOperatorFinishExpiryDispatchRace (0.37s)
--- PASS: TestOperatorFinishCleanupCAS (0.35s)
--- PASS: TestOperatorFinishPushStatus (0.00s)
--- PASS: TestFailOperatorFinishPush (0.17s)
3-stage-worktree load= 3:46  4 users, load averages: 18.65 19.38 15.62
--- PASS: TestPushIsolatedDefinitiveRejection (1.92s)
RACE_DELTA cmd/ailang-worldd 3 base=5.25 stage=3.40 delta=-1.85
RACE_DELTA host/store 3 base=1.30 stage=1.68 delta=0.38
RACE_DELTA host/worktree 3 base=0.83 stage=2.60 delta=1.77
````

### 1.4 Production callers

The census covers every S11d §1.4 row and the later expiry/projection sites. Matching is against non-test Go and excludes declaration and comment lines. The two M2 caller rows are the one entry from `pushFinish` into `failFinishPush` and the one credentials CAS call from that helper. The SQL site is counted separately. Registry and subprocess inventories give independent controls.

| Site | Base | M1 | M2 |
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
| `live-runner` | 12 | 12 | 13 |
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
| `push-status` | 4 | 4 | 4 |
| `card-expiry-state-site` | 1 | 1 | 1 |
| `admitted-expiry-predicate` | 2 | 2 | 2 |
| `fail-push-turn` | 0 | 0 | 1 |
| `fail-push-write` | 0 | 0 | 1 |
| `fail-push-state-site` | 0 | 0 | 1 |

````text caller-census-controls
CALLER_CENSUS_CONTROL put=1 record-observed=1 push-status=1 push-failure=1
CALLERS production-files-changed stage=0 want=0 control=1
CALLERS production-test-hooks added=0 want=0 control=1
SUBPROCESS_AND_CONTEXT_ROOTS_IDENTICAL 86
ISOLATED_RUN_SITES base=4 stage=4
VIEW_PR_DEFINITIONS 1
CALLER_CENSUS_OK
CALLER_CENSUS_CONTROL put=1 record-observed=1 push-status=1 push-failure=1
CALLERS production-files-changed stage=7 want=7 control=1
CALLERS production-test-hooks added=0 want=0 control=1
SUBPROCESS_AND_CONTEXT_ROOTS_IDENTICAL 86
ISOLATED_RUN_SITES base=4 stage=4
VIEW_PR_DEFINITIONS 1
CALLER_CENSUS_OK
````

### 1.5 Decisions and premises, settled first

| Decision or base premise | Measurement and implementation |
|---|---|
| M1 is test-only for Go | No changed production Go or asset files. Test corruption occurs on scratch fixture rows, after real store construction. Refusals compare bytes after fixture setup and before restoration. The runner row drives the existing finish turn with an injected clock and the activation fixture's 3 min budget at `cmd/ailang-worldd/operator_activation_test.go:25–29,52`. The 1 s production heartbeat budget is outside the new rows. |
| Cleanup phase and version are not coupled by schema | `host/store/operator_schema.sql:48–62` admits a reserved v3 if its receipt is NULL. Record predicates at `host/store/operator_finish_cleanup.go:10–11,96–98` compare the passed receipt. Advance at :80–82 compares the non-NULL observed targets receipt. Each phase+version double survives. Each phase+receipt double dies. Keep all guards in production and record the candidates for later simplification. |
| Approval identity does not bind the action's V3 link by itself | `host/store/operator_finish_card.go:177–182` checks both relationships. A second canonical, signed and approved request can satisfy the exact push identity while the action is linked to the first. The named row kills the exact link removal at the selector assertion. The unmutated row also proves the expiry CAS conflict with unchanged bytes. |
| The AILANG version variants are distinguishable in Go | The earlier v2 branch only handles reserved v2. Both widening mutants change the projection for reserved v3 at expiry, and removing the inner phase gate changes observed v1 at expiry. `host/store/operator_finish_push.go:31–42` is a total function over these inputs. Normal lifecycle observation increments v2 to v3 at `host/store/operator_steps.go:56–62`. The pure law binds the malformed inputs without making them lifecycle cases. |
| Existing race rejection fixture | The actual base case is `cmd/ailang-worldd/operator_finish_push_test.go:226–248` and its setup is :59–70. It creates the competing commit directly in the bare repo, so the client lacks that object. The scratch probe reproduced real `[rejected] (fetch first)` at exit 1. Preserve this case as outside the two positively classified statuses and check that its different read-back stays unproven. |
| Definitive transition | Reuse the existing terminal state `failed`. Add one allowed transition from `awaiting-pr-confirmation` to `failed` for `finish`. The design's known, no-effect failure and retained evidence are at §3.2 :89–101. The exact action/step proof, owner and effective write admission follow §3.1 :83–85. The durable marker is the terminal action plus its existing reserved v2 dispatch. No new step or receipt type. |
| Schema | Schema 10 already admits `failed`, terminal_at, NULL action owner and an independent owned reserved v2 push with NULL receipt (`host/store/operator_schema.sql:12–31,48–62`). The live credentials schema stays at 11. No migration or upgrade note is needed. The action kind literal also feeds drift extraction. A legal awaiting row is structurally a finish because awaiting requires a non-NULL V3 ID and only finish can carry one (:27–28). |
| M1 sketch | In `design_docs/sketches/operatoraction.ail:360–362` at base, append two inline `finishPushLine` examples after reserved/v2/expired. Pin 6 → 8 at `scripts/verify_ail.sh:631`. `allowed` and the existing state-site count remain 10 and 12 respectively for finish and for literal state UPDATEs. |
| M2 sketch | At base `operatoraction.ail:199–212`, add the `allowed` example and production arm. At :219–228 add the empty refusal example. At :249–256 pin `countAllowed("finish")` from 10 → 11. At :347–372 plus the two M1 rows, add the trailing `failed` input, pass false for the eight old examples, add reserved/v2 with failed=true, and branch within the v2 projection. Pins at `scripts/verify_ail.sh:627–631` change `allowed` 34 → 35, `refusal` 10 → 11, and `finishPushLine` 8 → 9. The Go drift replay reads every inline case at `host/store/operatorderive_drift_test.go:103–110`; the lifecycle extractor is :93–114 of `host/store/operatoraction_drift_test.go`. |
| Law fluency | Ran the pinned v0.64.1 `ailang prompt` before the first sketch edit and read its syntax, inline test, module and verification sections. Logs and isolated-state verification are in §6. The policy inventory keeps the existing binding for `finishPushLine`. The new exported store method performs I/O and the Git parser is private. |
| Existing browser hardening | `cmd/ailang-worldd/operator_finish_chrome_test.go:98–123` already contains an HTTP preflight, 30 s first-entry wait and diagnostic attempt. The judge-456 carry is to verify the remaining flake or report gap before editing that wait again. |

## 2. Milestones and gates

| Milestone | Compiled patch | Release fence |
|---|---|---|
| M1 — judge-463 test rows | Five owner predicates, three phase equivalence proofs, three inline laws, two approved V3 identities and the v2 runner turn at expiry. | Behavioural kills or measured equivalence. Listener mutant compiles and stays PENDING-OUTSIDE. Byte-identical production and asset census. |
| M2 — definitive push rejection | Parse two exact Git statuses, persist one terminal CAS and share the card/CLI projection. Real Git fixtures cover client rejection and server denial. | Read-back alone can never justify the CAS. Trigger rows prove the uncertain fallback for write refusal and runner replacement. Verify QUICKSTART verbatim, all branch mutants and both laws. |
| M3 and later | First the successor finish. Then second runner process, N3, start-to-PR Chrome, and judge-456 carries. | §8 records order and measured base surface. |

## 3. Operator output

Before, the two positively classified refusal cases could leave the action `awaiting-pr-confirmation` with this line.

````text before-push-refusal
local commit COMMIT-SHA retained; PR confirmation REQUEST-ID verified; push dispatched; outcome unproven, checking the remote without another push
````

M2 shows state `failed`. The status command and the card share `OperatorFinishJournal.PushStatus` and the card capitalizes the initial L. The runner reports the stable refusal `git rejected the push; the local commit is retained and the runner stopped before opening a pull request`. The action retains its preparation proof, V3 link, durable checks, commit and v2 reservation. The later turn finds no eligible work for this action. The card offers no approval or PR link.

````text after-push-refusal
local commit COMMIT-SHA retained; PR confirmation REQUEST-ID verified; push rejected; the runner stopped before opening a pull request
````

`TestOperatorFinishRouteWorker/push/definitively-rejected` extracts the marked command and output from QUICKSTART, substitutes only ACTION-ID, COMMIT-SHA and REQUEST-ID, runs the printed command through `runServiceRunner`, and compares the card's JSON and HTML with the same line. It proves the exact `failed` state and no PR or confirmation link.

The design's read-only reconciliation and no automatic write from ambiguous evidence are §3.3 :114–117 and §4.3 steps 5–7 :148–150. Its finish branch matrix is §5.4 :268–275 and threats are §6 :334–338. M2 leaves the loopback daemon, SSH/HTTPS helper, subprocess cap, caller identity, episode lock and non-force refspec in place. `host/worktree/worktree.go:168–204` at base launches one Git child and combines output when no stdout buffer is provided. M2 uses that same child with a separate bounded stderr stream for the isolated push, under the C locale (stage `host/worktree/worktree.go:189–211`). The stage parser at `host/worktree/push.go:23–36` recognizes only Git exit 1 and an exact client status for the attempted SHA and destination branch, either `[rejected] (non-fast-forward)` or `[remote rejected] (pre-receive hook declined)`. The hook's remote diagnostics are distinct from the local status. Error wrapping retains the previous exit cause. Tests use actual Git output. Timeout, local transport failure, stdout or mismatched status, truncated capture, any unsupported class, and missing or different read-back alone leave a dispatched action unproven. An exact matching remote ref can still be adopted by the existing read-only reconciliation for unproven attempts.

## 4. Acceptance, timing and fail sets

Run the sandbox-safe `fast` rules on each cumulative stage. The controller runs focused guards and all pending mutations on the stage trees before the executor. A red result or an unexpected survivor returns the plan and the ledger to the planner. Run whole and Chrome comparisons outside against the recorded base data. The stage-first workflow never creates a git commit or index write.

````bash controller-outside
set -euo pipefail
S="$HOME/.ailang/state/world-iter464/plan-scratch"
for m in M1 M2; do
  /bin/bash "$S/outside.sh" "$S/st-$m" "$m" focused
done
# Only if no cmd-race fail set has been recorded by the controller.
# /bin/bash "$S/baseline-cmd-race.sh" /Users/voightkampff/.ailang-slots/ailang-world/world/base-1
/bin/bash "$S/outside.sh" "$S/st-M2" M2 whole
/bin/bash "$S/outside.sh" "$S/st-M2" M2 chrome
````

**UNINFORMATIVE UNDER SANDBOX** for listener-backed focused acceptance and the named outside rows below. The unmutated witness runs on each relevant stage. The named driver uses this same worker against the edited overlay. Whole worker is required because a focused `-run` for its slash-delimited rows skips inherited setup subtests.

````bash listener-witness
set -euo pipefail
S="$HOME/.ailang/state/world-iter464/plan-scratch"
source "$S/env.sh"
cd "$S/st-M2" # use st-M1 for the v2-only stage
PLAN_STICKY=1 short_run 720 go test -v -count=1 -timeout 11m -run '^TestOperatorFinishRouteWorker$' ./cmd/ailang-worldd/
PLAN_STICKY=1 short_run 1250 go test -count=1 -timeout 20m -race -v -run '^TestOperatorFinishRouteWorker$' -skip "$CMD_SKIP" ./cmd/ailang-worldd/
````

**PENDING — controller to measure.** The whole cmd and daemon command expansions are `go test -count=1 -timeout 45m ./cmd/ailang-worldd/`, `go test -count=1 -timeout 45m -race -skip "$CMD_SKIP" ./cmd/ailang-worldd/`, `go test -count=1 -timeout 45m ./host/daemon/`, and `go test -count=1 -timeout 45m -race ./host/daemon/`. Execute them through the `outside.sh` M2 whole call above, which sets the pinned environment, bounded process, and records load and fail sets. The same driver compares store and worktree plain/race legs with 20 min bounds. `panic: test timed out`, an unattributed nonzero rc, and compile or setup failure are instrument failures. Explicit pass receipts are per-leg rc files. A clean leg need not emit a fail-set line.

**UNINFORMATIVE UNDER SANDBOX** for the three release guards below. They are collected even after a prior red. The first two compare against `verifygate-plain.fails` and `broker-plain.fails` in the recorded base. The last must pass outright.

````bash outside-guard-commands
go test -count=1 -timeout 20m ./host/verifygate/
go test -count=1 -timeout 20m ./host/broker/
go test -count=1 -timeout 20m -v -run '^TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential$' ./host/broker/
````

No new Chrome test. The inherited Chrome asset and walkthrough readers in §5.5 are PENDING-OUTSIDE. `outside.sh M2 chrome` runs each selector with three base/stage pairs and an isolated fixture profile. CI search `rg -n WORLD_CHROME .github` found 0. The independent `rg -c 'go test' .github/workflows/ci.yml` control found 10. The set of when-to-stage race/Chrome commands contains no real service, credential, SSH agent, registry remote or model process.

````text static-guards
go build ./... (M1 and M2) rc=0,0
Final touched-package test compile, native vet and linux vet: M1 rc=0, M2 rc=0
gofmt -l empty on changed Go files; both stage file inventories exact.
M1 and M2 assets: 51 identical JS/CSS/HTML/golden files (sha256 and line count).
Fast acceptance M1 rc=0; M2 rc=0.
Pinned verify_ail: 16 required identities verified, 42 named tests, 594 se-tools named tests.
Guard rc 77 indicates UNINFORMATIVE UNDER SANDBOX. The local guard driver exits 1 with any 77; gates.sh local treats exactly the named pending guards separately.
LEAF_RESULT M1-store-plain rc=0 ok  	github.com/sunholo-data/ailang-world/host/store	18.392s
LEAF_RESULT M1-store-race rc=0 ok  	github.com/sunholo-data/ailang-world/host/store	72.527s
LEAF_RESULT M2-store-plain rc=0 ok  	github.com/sunholo-data/ailang-world/host/store	13.592s
LEAF_RESULT M2-store-race rc=0 ok  	github.com/sunholo-data/ailang-world/host/store	57.898s
LEAF_RESULT M2-worktree-plain rc=0 ok  	github.com/sunholo-data/ailang-world/host/worktree	3.172s
LEAF_RESULT M2-worktree-race rc=0 ok  	github.com/sunholo-data/ailang-world/host/worktree	4.355s
````

| Guard | M1 rc | M2 rc |
|---|---|---|
| verifygate-plain | 77 | 77 |
| broker-plain | 77 | 77 |
| lawratchet-plain | 0 | 0 |
| broker-named | 77 | 77 |
| lifecycle | 0 | 0 |
| derivation | 0 | 0 |
| semantic-share | 0 | 0 |
| semantic-arms | 0 | 0 |
| verify-ail | 0 | 0 |

## 5. Branch traces and mutation gates

### 5.1 M1 — judge-463 behavioural gaps

| Exact survivor or new target | Named behavioural row and oracle |
|---|---|
| `j463-m1-next-owner-dropped` | `TestOperatorFinishCleanupCAS/next-record-owner`. One foreign record owner. Selector returns `ErrOperatorMissing`, an empty row and unchanged DB hash. |
| `j463-m1-shared-record-owner-dropped` | `TestOperatorFinishCleanupCAS/reserve-record-owner`. The same foreign record reaches Reserve with the correct action owner and exact observed receipt. `ErrOperatorConflict`, unchanged DB bytes. |
| `j463-m1-complete-step-owner-dropped` | `TestOperatorFinishCleanupCAS/complete-step-owner`. Foreign owner only on observed revoke. Complete refuses with conflict and retains all bytes. |
| `j463-m1-complete-record-owner-dropped` | `TestOperatorFinishCleanupCAS/complete-record-owner`. Foreign owner only on the observed record, with two valid cleanup steps. Same refusal. |
| `j463-m1-adv-targets-owner-dropped` | `TestOperatorFinishCleanupCAS/advance-targets-owner`. Foreign owner only on observed targets. Advance the otherwise valid detach. Same refusal. |
| `j463-e-v3link-dropped` | `TestOperatorFinishAdmittedExpiry/approved-unlinked-request`. Real alternate approval and exactly its push identity. Selector missing and direct CAS conflict, unchanged DB. The mutant fails at the earlier selector assertion in this row. |
| `j463-e-status-phase-dropped` | `TestOperatorDerivationLaws`. Observed v1 at expiry distinguishes the total Go projection. |
| `j463-ail-expired-phase-dropped` | `finishPushLine_test_7`, observed v1 at expiry. |
| `j463-ail-expired-v-ge1`, `j463-ail-dispatched-v-ge2` | `finishPushLine_test_8`, reserved v3 at expiry. The exact same input and output are replayed by the Go law. |
| `v2-expiry-selector-admits-dispatched` | `TestOperatorFinishRouteWorker/push/dispatched-unproven/at-expiry`. The real write-ahead API records reserved v2. The injected expiry turn takes exactly one exact remote-ref read, returns `errOperatorFinishPushUncertain`, preserves all durable evidence and repeats the same CLI and card line. Widening the shared expiry predicate selects and expires this row instead. **PENDING-OUTSIDE**, command in §4. |

### 5.2 M2 — definitive push rejection

| Branch or causal difference | Behavioural row |
|---|---|
| Exact exit/status/stream/bound/destination conjuncts | `TestPushIsolatedDefinitiveRejection` includes real non-fast-forward and hook results. Wrapper negatives reuse Git's real bytes on stdout, at exit 128, for the wrong ref, and with an over-cap suffix. A missing bare repo and deterministic already-expired budget prove transport and timeout stay outside the class. Local HEAD and all bare refs are compared at each refusal. |
| Terminal CAS only for the exact dispatched push | `TestFailOperatorFinishPush` checks the action id, digest, generation, owner and state and the step's owning action, kind, identity, phase, owner and v2 version. It measures the no-deadline guard. The positive checks the exact terminal row/generation and unchanged steps/V3, then proves a dead terminal row stays unselectable and a repeated terminal write conflicts. |
| Real positive refusal enters terminal branch | `TestOperatorFinishRouteWorker/push/definitively-rejected` runs true pre-receive refusal against the temp bare repo, followed by a no-op turn at expiry. It checks refusal class/printed remedy, exact failed row, retained V3 evidence, bare refs unchanged, exactly one attempted push, no PR/World record request, unchanged Git admin and gh-call files. **PENDING-OUTSIDE**. |
| CAS refusal stays unproven | `TestOperatorFinishRouteWorker/push/definitively-rejected/terminal-write-refused`. A fixture SQLite trigger refuses only the failed-state update. Begin remains durable as v2. A second turn checks the remote and makes no write. **PENDING-OUTSIDE**. |
| Replacement runner blocks terminal write | `TestOperatorFinishRouteWorker/push/definitively-rejected/runner-replaced`. A fixture trigger changes only the heartbeat owner after Begin sets v2. The live owner guard refuses with `ErrOperatorRunner` under the unproven remedy, then a later turn reads only. **PENDING-OUTSIDE**. |
| Ambiguous error can never claim a PR | The existing worker `push/race-rejected` still leaves v2 unproven when the other remote commit is unknown locally. The first Git status is `fetch first`. The missing-proof mutant incorrectly turns this into a failure transition. `push/lost-response-reconciled` still adopts an exact matching ref. **PENDING-OUTSIDE**. |
| Reporting both ways | Go and inline mutants prove the failed flag has both polarities. Lifecycle verification proves the single new transition. CLI and daemon-arm bypass mutants use the real worker and printed QUICKSTART check. **PENDING-OUTSIDE** for the latter mutants. |

### 5.3 Equivalence, controls and outside fixture audit

| Exact phase survivor | Measured double and proof |
|---|---|
| `j463-m1-shared-record-phase-dropped` | `shared-record-phase-dropped-plus-version` survives. `shared-record-phase-dropped-plus-receipt` fails at `reserve-record-phase`. Under the schema, a reserved record's NULL receipt cannot satisfy the remaining equality. |
| `j463-m1-complete-record-phase-dropped` | `complete-record-phase-dropped-plus-version` survives. `complete-record-phase-dropped-plus-receipt` fails at `complete-record-phase`, with the same invariant. |
| `j463-m1-adv-detach-phase-dropped` | `adv-detach-phase-dropped-plus-version` survives. `adv-detach-phase-dropped-plus-receipt` fails at `advance-detach-phase`. Targets must match supplied bytes, so their receipt cannot be NULL. |
| `j463-e-phase-ne-observed` | Judge-463's argument is “equivalent: only reserved/observed phases exist”. Schema `phase NOT NULL CHECK` (:53) proves the truth table. Replayed as a live control. |
| Must-live controls | `j463-e-comment-live`, `ail-live-comment`, `isolated-git-live-comment` and the three version doubles. The five owner rows, the expired phase and version examples, and the M2 boundary/CAS rows must die at their named assertions. |

All outside mutation ids below use the same full worker command in §4. The typed sentinel bypass can fail within the named parent row before its positive hook assertion because the earlier CAS-fault child also requires the sentinel. Both checks are part of the same rejection row. The outside instrument records the actual first assertion.

| Pending row(s) | Objects, refs and files supplied by fixture |
|---|---|
| M1 `v2-expiry-selector-admits-dispatched` | `newFinishRoute` at `cmd/ailang-worldd/operator_finish_route_test.go:37–85` creates a real temp episode/worktree, seeds one approved file, clones a temp bare remote and binds the real daemon mux. The full route at :325–332,463–473,533–550 signs the action and commits the worktree before issuing and reading the V3 card. `confirmFinishCard` at `operator_finish_readback_test.go:397–425` signs the card with the repo signer and fetches the real decision and its request object, with only those exact GETs proxied. The `readback/reserved` subtest at :256–289 builds v1 through real code. The push fixture deletes the episode ref in the bare clone at base `operator_finish_push_test.go:79–85`. `operator_launch_test.go:49–60` supplies the injected clock and a read-only `f.db`, so the new Begin uses `runnerWrite` for the migrated writable store. The Git wrapper records a positive exact-read witness in the temp home. |
| M2 `rejection-runner-missing-proof-counts` | Same action and card as M1. Base push setup at `operator_finish_push_test.go:59–70` creates a real unrelated commit with explicit identity in the bare repo. Its tree comes from that repo's cloned HEAD. The wrapper moves only the bare episode ref at dispatch. The client cannot resolve the unknown commit locally, which reproduces the measured fetch-first class. This row removes the temporary ref and restores v1 before the next row. |
| M2 `rejection-runner-typed-refusal-dropped`, `rejection-remedy-dropped`, both `rejection-cli-*` and all three `rejection-card-*` | Reuse the same admitted v1 and absent destination ref. The hook directory is explicitly created in the temp bare remote and the real pre-receive hook exits 1. The source commit and its objects are in the real local fixture repo from the approved run. The installed record/plist pin the rewritten Git executable (base :72–77). The QUICKSTART marker is in the stage archive. Stage tests read the new status through the real mux via HTTP and run the installed CLI handler in-process. |
| M2 `rejection-runner-ignores-cas-conflict`, `rejection-runner-stale-heartbeat` | Same real hook and fixtures. Each trigger exists only in the migrated temp credentials DB. The first intercepts the failed-state write after actual Git refusal. The second runs after the exact Begin update and changes the pre-existing heartbeat owner. After observing the uncertain result, the fixture restores v1, the owner and the log; the trigger drops before the next row. |
| Common read-only witnesses | World DB and credentials are initialized by the activation fixture. Git creates the worktree .git file and admin HEAD/index/gitdir/commondir. `gh-call-log` is populated by the readiness/label probe at `operator_finish_route_test.go:59–60`; it is observed by hash+line count. The test increments no external registry heads. The fake `gh label list` returns the empty array already parsed in `operator_finish_auth.go:93–100` and the inherited terminal `gh` path at `episode_finish_dispatch.go:67` uses that same list shape before its jq selection. No new fake `gh` reply. Both env and absolute fixture tools isolate GH auth and config. |
| Inherited Chrome runs | `operator_finish_chrome_test.go:29–77` opens the same seeded real mux route, local fixture home and temporary passkey profile. The exact stage and base Chrome selectors and three readings come from `outside.sh chrome`; use that same read-only asset inventory and the pinned browser env. |

The scratch-only mux-recorder rehearsal supplies fixture evidence. **UNINFORMATIVE UNDER SANDBOX** for listener release or race credit. The staged tests use the real listener; all outside mutation ids keep their PENDING-OUTSIDE disposition.

````text fixture-audit-only
M1 control rc=0
        --- PASS: TestOperatorFinishRouteWorker/push/dispatched-unproven/at-expiry (0.07s)
AUDIT_ONLY v2-expiry-selector-admits-dispatched PENDING-OUTSIDE TestOperatorFinishRouteWorker/push/dispatched-unproven/at-expiry shadow_named_failure=True path=/Users/voightkampff/.ailang/state/world-iter464/plan-scratch/rt-shadow-v2-expiry-selector-admits-dispatched.log
UNINFORMATIVE UNDER SANDBOX for release; real listener validations remain PENDING-OUTSIDE
ALL_DONE
M2 control rc=0
        --- PASS: TestOperatorFinishRouteWorker/push/dispatched-unproven/at-expiry (0.07s)
    --- PASS: TestOperatorFinishRouteWorker/push/definitively-rejected (1.06s)
        --- PASS: TestOperatorFinishRouteWorker/push/definitively-rejected/terminal-write-refused (0.48s)
        --- PASS: TestOperatorFinishRouteWorker/push/definitively-rejected/runner-replaced (0.31s)
AUDIT_ONLY rejection-runner-typed-refusal-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/push/definitively-rejected shadow_named_failure=True path=/Users/voightkampff/.ailang/state/world-iter464/plan-scratch/rt-shadow-rejection-runner-typed-refusal-dropped.log
AUDIT_ONLY rejection-runner-missing-proof-counts PENDING-OUTSIDE TestOperatorFinishRouteWorker/push/race-rejected shadow_named_failure=True path=/Users/voightkampff/.ailang/state/world-iter464/plan-scratch/rt-shadow-rejection-runner-missing-proof-counts.log
AUDIT_ONLY rejection-runner-ignores-cas-conflict PENDING-OUTSIDE TestOperatorFinishRouteWorker/push/definitively-rejected/terminal-write-refused shadow_named_failure=True path=/Users/voightkampff/.ailang/state/world-iter464/plan-scratch/rt-shadow-rejection-runner-ignores-cas-conflict.log
AUDIT_ONLY rejection-runner-stale-heartbeat PENDING-OUTSIDE TestOperatorFinishRouteWorker/push/definitively-rejected/runner-replaced shadow_named_failure=True path=/Users/voightkampff/.ailang/state/world-iter464/plan-scratch/rt-shadow-rejection-runner-stale-heartbeat.log
AUDIT_ONLY rejection-remedy-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/push/definitively-rejected shadow_named_failure=True path=/Users/voightkampff/.ailang/state/world-iter464/plan-scratch/rt-shadow-rejection-remedy-dropped.log
AUDIT_ONLY rejection-cli-failed-state-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/push/definitively-rejected shadow_named_failure=True path=/Users/voightkampff/.ailang/state/world-iter464/plan-scratch/rt-shadow-rejection-cli-failed-state-dropped.log
AUDIT_ONLY rejection-cli-projection-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/push/definitively-rejected shadow_named_failure=True path=/Users/voightkampff/.ailang/state/world-iter464/plan-scratch/rt-shadow-rejection-cli-projection-dropped.log
AUDIT_ONLY rejection-card-failed-state-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/push/definitively-rejected shadow_named_failure=True path=/Users/voightkampff/.ailang/state/world-iter464/plan-scratch/rt-shadow-rejection-card-failed-state-dropped.log
AUDIT_ONLY rejection-card-push-branch-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/push/definitively-rejected shadow_named_failure=True path=/Users/voightkampff/.ailang/state/world-iter464/plan-scratch/rt-shadow-rejection-card-push-branch-dropped.log
AUDIT_ONLY rejection-card-projection-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/push/definitively-rejected shadow_named_failure=True path=/Users/voightkampff/.ailang/state/world-iter464/plan-scratch/rt-shadow-rejection-card-projection-dropped.log
UNINFORMATIVE UNDER SANDBOX for release; real listener validations remain PENDING-OUTSIDE
ALL_DONE
````

### 5.4 Existing tests and helpers edited

| File / existing test | Change and retained assertions |
|---|---|
| `host/store/operator_finish_cleanup_test.go`, `TestOperatorFinishCleanupCAS` | Add eight predicate rows. Existing branches, success and repeat-terminal assertions remain. Test forges exactly the target owner or phase/receipt and snapshots the migrated DB. |
| `host/store/operator_finish_admitted_expiry_test.go`, `TestOperatorFinishAdmittedExpiry` fixture | Extract the real signer operation so two canonical requests can be consumed by the same enrolled fixture key. Preserve Link, Put, Consume, Reserve and all original tests. |
| `cmd/ailang-worldd/operator_finish_push_test.go`, inherited `TestOperatorFinishRouteWorker` via `finishRechecks.push` | The dispatched-unproven row uses a real Begin with the existing durable card and key in place of its fixture-only version SQL. Keep its original pre-expiry refusal and add the at-expiry subrow, exact read and unchanged CLI. M2 adds the real hook row and two failure variants. Existing race and lost response rows keep their assertions. |
| `host/store/operator_finish_push_test.go` | Add `TestFailOperatorFinishPush` below the existing reservation test. The existing reservation test body is byte-for-byte identical. |
| `host/store/operator_finish_push_status_test.go`, `TestOperatorFinishPushStatus` | Pass false for the new failed flag on each old row. Expected outputs stay byte-for-byte identical. |
| `host/store/operatorderive_drift_test.go`, `TestOperatorDerivationLaws` | Bind the sixth inline argument for M2. Existing replay assertions and other laws remain. |
| `host/worktree/push_test.go` | Append a real-Git test cluster. Existing tests and expected outputs stay intact. |

Every commit-creating git call added or carried by the modified fixtures uses explicit identity.

| Call | Identity |
|---|---|
| Base `operator_finish_push_test.go:60`, foreign bare `commit-tree` | `-c user.name=Fixture -c user.email=fixture@invalid` |
| Base `operator_finish_route_test.go:417–418`, shared fixture foreign local `commit-tree` | Same explicit identity |
| Base `host/worktree/push_test.go:35,37,47`, base, remote tip and diverged commits | Same explicit identity |
| Base `host/worktree/push_test.go:85,87`, base and tip commits of the existing isolated test | Same explicit identity |
| M2 `TestPushIsolatedDefinitiveRejection` in `host/worktree/push_test.go`, `commit --allow-empty -qm base` and `commit --allow-empty -qm tip` | Same explicit identity on both calls |
| Scratch `base-probes.sh`, base, tip, denied and foreign bare `commit-tree` | Same explicit identity on each call |

Existing production-controlled commit creation in the route uses the pinned test committer. The new cmd and store rows create zero commits. The new branch tests do not use the wall clock for action or card state, do not call the session revoke path, and use the same injected activation budget for local fixture reads. `TestSessionRevokeByEpisode` stays in the inventory as an inherited comparison.

### 5.5 Stem selectors and asset inventories

The inventory is generated by file stem and affected test family plus filenames/source references to QUICKSTART, finish status, CSP, hashes, golden data, and the surface bundles. Stems with behavioural callers in another test file, such as the cmd push helper, use the route parent. Each stage's outside acceptance re-derives and uses the exact selectors. The controller cross-checks the cumulative `plan-scratch/stem-list.txt` line list. The negative control is `TestEpisodeFinishFabricatedS11g MISSING`. Base and stage JS, HTML, CSS and golden files are hashed with their line counts.

````text stem-inventory-M1
FILE cmd/ailang-worldd/operator_finish_push_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE host/store/operator_finish_admitted_expiry_test.go TestCommitFinishRecord TestNextOperatorFinishCard TestOperatorFinishAdmittedExpiry TestOperatorFinishCardExpiry TestOperatorFinishCardLink TestOperatorFinishCleanupCAS TestOperatorFinishCompletedLaunch TestOperatorFinishExpiryDispatchRace TestOperatorFinishLinkedCard TestOperatorFinishLinkedCardSchema9 TestOperatorFinishPushDispatch TestOperatorFinishPushReservation TestOperatorFinishPushStatus TestOperatorFinishReadiness TestOperatorFinishRemoteSteps TestPutLinkedVerbRequest
FILE host/store/operator_finish_cleanup_test.go TestCommitFinishRecord TestNextOperatorFinishCard TestOperatorFinishAdmittedExpiry TestOperatorFinishCardExpiry TestOperatorFinishCardLink TestOperatorFinishCleanupCAS TestOperatorFinishCompletedLaunch TestOperatorFinishExpiryDispatchRace TestOperatorFinishLinkedCard TestOperatorFinishLinkedCardSchema9 TestOperatorFinishPushDispatch TestOperatorFinishPushReservation TestOperatorFinishPushStatus TestOperatorFinishReadiness TestOperatorFinishRemoteSteps TestPutLinkedVerbRequest
NEGATIVE TestEpisodeFinishFabricatedS11g MISSING
SELECT cmd/ailang-worldd TestAwaitVerbConfirmationEnds|TestCLICredentialWriterSites|TestCanonicalFinishArgv|TestConfirmPageConfirmsWithAPasskeyInChrome|TestConfirmPageShowsTheFinishPromptInChrome|TestDemoPublishManifestAbsent|TestDemoSeedApprovalBudgetControl|TestDemoSeedApprovalControls|TestDemoSeedApprovalPacket|TestDemoSeedAuthenticatedCommits|TestDemoSeedCommitFailures|TestDemoSeedEndToEnd|TestDemoSeedHelpPreparation|TestDemoSeedM4bBoundaryControls|TestDemoSeedManifestReferences|TestDemoSeedPacketControls|TestDemoSeedPacketObjectControls|TestDemoSeedPreflightRefusals|TestDemoSeedProofStage|TestDemoSeedReadTestCheck|TestDemoSeedRejectsToolReportRefusals|TestDemoSeedRequiredIdentities|TestDemoSeedRosterKindMismatchRefuses|TestDemoSeedRosterPageControls|TestDemoSeedToolGuardControls|TestDemoSeedWhyNamedLinks|TestEpisodeFinishApprovalReuse|TestEpisodeFinishAttributionCommitDryRunAC5AC6|TestEpisodeFinishBytesAC8|TestEpisodeFinishChangeBaseNewestFirstParent|TestEpisodeFinishChecksAC3|TestEpisodeFinishCredentialsMismatch|TestEpisodeFinishDeclineAC7|TestEpisodeFinishDetachAfterRecord|TestEpisodeFinishDetachedPushFailedRefuses|TestEpisodeFinishDispatchAC9AC11AC12|TestEpisodeFinishFenceAC1|TestEpisodeFinishFinishedRerun|TestEpisodeFinishFixupBranchMovedRefuses|TestEpisodeFinishFixupKilledAfterCommitNotFinished|TestEpisodeFinishFixupReattach|TestEpisodeFinishFixupRound|TestEpisodeFinishHelp|TestEpisodeFinishInfersPresetFromStartRecord|TestEpisodeFinishOutcomesAC10|TestEpisodeFinishProtected|TestEpisodeFinishRecordFailureKeepsSession|TestEpisodeFinishRerunAC10|TestEpisodeFinishResumeAC13|TestEpisodeFinishResumeGuards|TestEpisodeFinishReuseTermsEach|TestEpisodeFinishRevokeFailureF10|TestEpisodeFinishRevokeRealErrorIsF10|TestEpisodeFinishStaleRoundBodyRefused|TestEpisodeFinishUnsandboxedAC4|TestEpisodeFinishValidationAC2|TestFinishConfirmOnSurfaceDispatchesTheNamedDecision|TestFinishConfirmOnSurfaceInChrome|TestFinishConfirmOnSurfaceKeepsTheCommit|TestFinishConfirmOnSurfaceOpensThePR|TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision|TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck|TestFinishConfirmOnSurfaceRefusesBeforeTheStore|TestFinishConfirmOnSurfaceRerunsAndTypedPrompt|TestFinishConfirmOnSurfaceResumeReusesTheApproval|TestFinishMarkdownCLIRefusalsLoopback|TestFinishMarkdownOrderCapAndAC5|TestFinishProductionGHArgv|TestFinishProductionGHIdentity|TestFinishPromptIsTheGolden|TestFinishRepository|TestFinishSharedScrubVectors|TestFinishVerbRequestFields|TestMarketingDocumentedServeSelectsStill|TestOperatorCommitFailed|TestOperatorCommitFailureInputRecheck|TestOperatorCommitIdentity|TestOperatorCommitReconcile|TestOperatorCommitReservationFence|TestOperatorCommitResumeReserved|TestOperatorFakePresetEligibility|TestOperatorFileAllowanceOrigin|TestOperatorFilePublicationAdmission|TestOperatorFileReadbackMetadata|TestOperatorFilesReconcile|TestOperatorFinishAuth|TestOperatorFinishAuthInstall|TestOperatorFinishBodyChecks|TestOperatorFinishCaptureBounds|TestOperatorFinishCardState|TestOperatorFinishChecks|TestOperatorFinishCleanupCredentialFreeze|TestOperatorFinishCleanupFences|TestOperatorFinishConfigReplacement|TestOperatorFinishF1|TestOperatorFinishJournalOnce|TestOperatorFinishManifestCapture|TestOperatorFinishNoProof|TestOperatorFinishPrep|TestOperatorFinishPrepExpiry|TestOperatorFinishProofScope|TestOperatorFinishPushChildLock|TestOperatorFinishReadReplacement|TestOperatorFinishReadiness|TestOperatorFinishReadyRoute|TestOperatorFinishResumeEvidence|TestOperatorFinishRouteWorker|TestOperatorFinishStale|TestOperatorFinishTTYParity|TestOperatorFinishToolPins|TestOperatorFinishUnsandboxed|TestOperatorFinishVerbArgv|TestOperatorFinishWalkthroughInChrome|TestOperatorFinishWorktreeFence|TestOperatorFinishWorldEvidence|TestOperatorMintRecovery|TestOperatorMintRecoveryArgs|TestOperatorMintRecoveryLockedRead|TestOperatorMintTokenReadback|TestOperatorProductionDeadlines|TestOperatorStartCollisions|TestOperatorStartOnce|TestOperatorStartWalkthroughInChrome|TestOperatorWorktreeDispositionCAS|TestOperatorWorktreeWindow|TestPasskeyFixtureGeneratorRefuses|TestPasskeyPageRecordsTheFixtures|TestPollVerbRequestRechecks|TestPresetCheckMatcherUsesProfileGrammarAndTimeout|TestPresetDeclineAndNoTerminal|TestPresetDerivedCollisionsAndExistingBranch|TestPresetInitSeToolsModeAndModel|TestPresetRefusalsBeforeDaemon|TestPresetSharedGraderVectors|TestPresetStartLocalBaseAndPinnedHistory|TestPresetVerbsAndService|TestProfileInitAilangAndLifecycle|TestProfileInitGoRepo|TestProfileInitHelp|TestProfileInitPackageJSON|TestProfileInitPythonUvRepo|TestProfileInitQuickstartLineMatchesTheCLI|TestProfileInitRefusals|TestProfileInitShapesMatchTheMeasuredProfiles|TestProfileInitWritesNothingWhenACommandIsNotInItsToolchain|TestProfileInitWritesOnceExclusively|TestPutFinishVerbRequestRefusals|TestQuickstartAttendedStepsBoxMatchesSection9|TestQuickstartRunnerMintRecovery|TestQuickstartSection10FlagsMatchTheCLI|TestQuickstartSection11FlagsMatchTheCLI|TestQuickstartSection18CardMatchesThePage|TestQuickstartSection18FlagsMatchTheCLI|TestQuickstartSection19MatchesTheBar|TestQuickstartSection20MatchesTheFinishFlag|TestQuickstartSection22RunsVerbatim|TestQuickstartSection9FlagsMatchTheCLI|TestQuickstartServiceSectionMatchesTheCLIHelp|TestReadBackFinishDecision|TestRunnerPathRefusalClasses|TestServeExamplesDirDefault|TestServeExecFlagsReachTheDaemonConfig|TestServeRunCapsFlags|TestSessionMintGrantsExpireWithTheSession|TestSessionRevokeByEpisode|TestSessionRootBudgets|TestSurfaceCardLinks|TestSurfaceIndexFetchReports|TestSurfaceIndexFlagRefusals|TestSurfaceIndexHelp|TestSurfaceIndexLoadRig|TestSurfaceIndexRigBounds|TestSurfaceIndexRigFlagRefusals|TestSurfaceIndexValidate|TestVerbBarEpisodeReportInChrome|TestVerbBarWhyInChrome|TestVerbRouteWhyIsTheCLIs|TestWhyBarAdmissionIsTheCLIs|TestWhyCharacterisedPaths|TestWriteFileAtomic
SELECT host/appmanifest TestNarrowGrants|TestParseIsClosed|TestReadCatalog|TestShippedExampleIsValid|TestValidateRefusals
SELECT host/broker TestQuickstartProtectedContract|TestQuickstartSection10ProfilesLoad
SELECT host/daemon TestAGUIBudgetDerivation|TestAGUIClientDisconnectReturns|TestAGUIEntryValueEqualsLogRoute|TestAGUIGlobalCap|TestAGUIGoldenRun|TestAGUIInputErrors|TestAGUIQuickstartControl|TestAGUIRESTGapCrossed|TestAGUIReadPostureMatchesLog|TestAGUIReadStoreSeam|TestAGUIRejectsGET|TestAGUIResumeExact|TestAGUISeesDirectStoreCommit|TestAGUISeveranceResumable|TestAGUIShutdownEndsRuns|TestAGUISlowBodyNeverTruncates|TestAGUISlowReaderCutIsResumable|TestAGUIStockClientStateResume|TestAGUIStoreErrorIsRunError|TestDaemonCallerInventoryAliasControl|TestDaemonCredentialWriterSites|TestDaemonDependencyAllowlist|TestEpisodeFinishApproveRefusesRecord|TestEpisodeFinishAuthorizationPrecedesBody|TestEpisodeFinishOperatorProofAC11|TestEpisodeFinishOperatorProofExpiryBoundary|TestEpisodeFinishRecordRechecksScopeExpiry|TestEpisodeFinishRecordReuseAndSingleUse|TestEpisodeFinishScopeExpiry|TestEpisodeFinishTerminalApprovalReuse|TestExecStartupRefusalTable|TestMCPAmbientExportsAbsent|TestMCPCrossSurfaceExactSet|TestMCPQuickstartPayloadsVerbatim|TestMCPToolsListMatchesAgentCard|TestOperatorFinishAdmission|TestQuickstartDecisionPacketSection|TestSeToolsA2AEndToEnd|TestSeToolsA2APostEffectFailureIsMapped|TestSeToolsE2EBinaryVersions|TestSeToolsExamplesSearchWithoutCorpusRefuses|TestSeToolsMCPEndToEnd|TestSeToolsMCPPostEffectFailureIsLogged|TestSeToolsMCPVisibilityFollowsGrants|TestSeToolsModuleRootResolvesBareImports|TestSeToolsPackageCacheResolvesRegistryImports|TestSeToolsQuickstartPayloadsVerbatim|TestSeToolsSurfaceTaggedInLog|TestSeToolsWorkspaceExecWithoutProfileRefuses|TestWorkbenchLiveChromeDrill|TestWorkbenchLiveQuickstartControl|TestWorkbenchPacketEvidenceOnlyThroughRowOneOhFive|TestWorkbenchPacketRefusals|TestWorkbenchPacketValidated|TestWorkspaceExecEpisodeSelectsItsProfile
SELECT host/store TestCommitFinishRecord|TestNextOperatorFinishCard|TestNoNewDeadlineFreeStoreReads|TestOperatorActionLifecycleLaw|TestOperatorDerivationLaws|TestOperatorFinishAdmittedExpiry|TestOperatorFinishCardExpiry|TestOperatorFinishCardLink|TestOperatorFinishCleanupCAS|TestOperatorFinishCompletedLaunch|TestOperatorFinishExpiryDispatchRace|TestOperatorFinishLinkedCard|TestOperatorFinishLinkedCardSchema9|TestOperatorFinishPushDispatch|TestOperatorFinishPushReservation|TestOperatorFinishPushStatus|TestOperatorFinishReadiness|TestOperatorFinishRemoteSteps|TestOperatorSchema10|TestOperatorSchema10Constraints|TestProductionContextRoots|TestProductionGoSurface|TestPutLinkedVerbRequest|TestStoreDeadlineGuardDynamic|TestStoreSurfaceTakesContext
SELECT host/surfacepage TestAddressHintsArePinned|TestConfirmCardGolden|TestConfirmPageAssets|TestConfirmPageFailsClosed|TestConfirmPageFieldTable|TestConfirmPageMessage|TestConfirmPageRendersText|TestConfirmPageShowsRefusals|TestConfirmPageStates|TestConfirmPageSubmitsAPasskey|TestConfirmPageSubmitsAnSSHSIG|TestGlyphsSevenBranes|TestHeadCameraUsesTimelineGeometry|TestHistoricalHeadSliceRetainsTheScene|TestLayoutDeterministic|TestLayoutGolden|TestLayoutRigFacts|TestLinksAndBadges|TestNeedsYouConfirmationEmbeddedNewline|TestNeedsYouConfirmationsNonArray|TestNeedsYouListsConfirmations|TestNeedsYouListsDecisions|TestOperatorBarStartReview|TestOperatorCardLinkAllowlist|TestOperatorCardStatusDisconnected|TestOperatorDuplicateTap|TestOperatorFinishBarReview|TestOperatorLinkAllowlist|TestOperatorLiteralTask|TestOperatorOtherVerbParity|TestOperatorPanelLatest|TestOperatorPanelNetwork|TestOperatorReconnect|TestPreviewScriptMatchesEmbeddedBundle|TestRelativeTimeBoundaries|TestSurfaceAppFollow|TestSurfaceAppMatchesWorkingCopy|TestSurfaceAppNoRootAttributeSelector|TestSurfaceAppPure|TestSurfaceAppShellAssembly|TestSurfaceAppTextIsSelectable|TestSurfaceAppVerbs|TestSurfaceDisplayTitle|TestSurfaceModelDeterministic|TestSurfaceModelGolden|TestSurfaceModelRules|TestSurfaceModelTitles|TestSurfaceModelToday|TestSurfaceStackModelGolden|TestSurfaceStackModelRules|TestVerbDecidePrefixBoundary
````

````text stem-inventory-M2
FILE cmd/ailang-worldd/operator_finish_push.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_push_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_runner.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_runner.go TestOperatorRunnerKernelLock TestOperatorRunnerLockFileRefusals TestOperatorRunnerPathUID TestOperatorRunnerSetupRefusals
FILE host/daemon/surface_operator_read.go TestOperatorAdmissionHTTP TestOperatorCardAssets TestOperatorConfirmHTTP TestOperatorConfirmProjection TestOperatorConfirmationAdmissionNeighbours TestOperatorFinishAdmission TestOperatorFinishCardRejectsForeignPRLink TestOperatorFinishLinkedCard TestOperatorLinksProjection TestOperatorReplayConflicts TestOperatorReviewRefusesForgedCatalogue
FILE host/store/operator_finish_admitted_expiry_test.go TestCommitFinishRecord TestFailOperatorFinishPush TestNextOperatorFinishCard TestOperatorFinishAdmittedExpiry TestOperatorFinishCardExpiry TestOperatorFinishCardLink TestOperatorFinishCleanupCAS TestOperatorFinishCompletedLaunch TestOperatorFinishExpiryDispatchRace TestOperatorFinishLinkedCard TestOperatorFinishLinkedCardSchema9 TestOperatorFinishPushDispatch TestOperatorFinishPushReservation TestOperatorFinishPushStatus TestOperatorFinishReadiness TestOperatorFinishRemoteSteps TestPutLinkedVerbRequest
FILE host/store/operator_finish_cleanup_test.go TestCommitFinishRecord TestFailOperatorFinishPush TestNextOperatorFinishCard TestOperatorFinishAdmittedExpiry TestOperatorFinishCardExpiry TestOperatorFinishCardLink TestOperatorFinishCleanupCAS TestOperatorFinishCompletedLaunch TestOperatorFinishExpiryDispatchRace TestOperatorFinishLinkedCard TestOperatorFinishLinkedCardSchema9 TestOperatorFinishPushDispatch TestOperatorFinishPushReservation TestOperatorFinishPushStatus TestOperatorFinishReadiness TestOperatorFinishRemoteSteps TestPutLinkedVerbRequest
FILE host/store/operator_finish_push.go TestCommitFinishRecord TestFailOperatorFinishPush TestNextOperatorFinishCard TestOperatorFinishAdmittedExpiry TestOperatorFinishCardExpiry TestOperatorFinishCardLink TestOperatorFinishCleanupCAS TestOperatorFinishCompletedLaunch TestOperatorFinishExpiryDispatchRace TestOperatorFinishLinkedCard TestOperatorFinishLinkedCardSchema9 TestOperatorFinishPushDispatch TestOperatorFinishPushReservation TestOperatorFinishPushStatus TestOperatorFinishReadiness TestOperatorFinishRemoteSteps TestPutLinkedVerbRequest
FILE host/store/operator_finish_push_status_test.go TestCommitFinishRecord TestFailOperatorFinishPush TestNextOperatorFinishCard TestOperatorFinishAdmittedExpiry TestOperatorFinishCardExpiry TestOperatorFinishCardLink TestOperatorFinishCleanupCAS TestOperatorFinishCompletedLaunch TestOperatorFinishExpiryDispatchRace TestOperatorFinishLinkedCard TestOperatorFinishLinkedCardSchema9 TestOperatorFinishPushDispatch TestOperatorFinishPushReservation TestOperatorFinishPushStatus TestOperatorFinishReadiness TestOperatorFinishRemoteSteps TestPutLinkedVerbRequest
FILE host/store/operator_finish_push_test.go TestCommitFinishRecord TestFailOperatorFinishPush TestNextOperatorFinishCard TestOperatorFinishAdmittedExpiry TestOperatorFinishCardExpiry TestOperatorFinishCardLink TestOperatorFinishCleanupCAS TestOperatorFinishCompletedLaunch TestOperatorFinishExpiryDispatchRace TestOperatorFinishLinkedCard TestOperatorFinishLinkedCardSchema9 TestOperatorFinishPushDispatch TestOperatorFinishPushReservation TestOperatorFinishPushStatus TestOperatorFinishReadiness TestOperatorFinishRemoteSteps TestPutLinkedVerbRequest
FILE host/store/operatorderive_drift_test.go TestOperatorDerivationLaws
FILE host/worktree/push.go TestPushIsolatedAppliesConfigAndNeverForces TestPushIsolatedDefinitiveRejection TestPushIsolatedPassesAllowlistedEnv TestPushLocalNeverForces
FILE host/worktree/push_test.go TestPushIsolatedAppliesConfigAndNeverForces TestPushIsolatedDefinitiveRejection TestPushIsolatedPassesAllowlistedEnv TestPushLocalNeverForces
FILE host/worktree/worktree.go TestAddAndRemoveAWorktree TestAddFailureIsReported TestAddIgnoresAmbientGitAndRegistryEnvironment TestAddWithBranch TestIsLinked TestOutputRefusesStdoutPastItsCap TestOutputReturnsStdoutWithoutStderr TestRemoveRegisteredLendsDescriptor TestRemoveRegisteredRefusesLockedOrDirty
NEGATIVE TestEpisodeFinishFabricatedS11g MISSING
SELECT cmd/ailang-worldd TestAwaitVerbConfirmationEnds|TestCLICredentialWriterSites|TestCanonicalFinishArgv|TestConfirmPageConfirmsWithAPasskeyInChrome|TestConfirmPageShowsTheFinishPromptInChrome|TestDemoPublishManifestAbsent|TestDemoSeedApprovalBudgetControl|TestDemoSeedApprovalControls|TestDemoSeedApprovalPacket|TestDemoSeedAuthenticatedCommits|TestDemoSeedCommitFailures|TestDemoSeedEndToEnd|TestDemoSeedHelpPreparation|TestDemoSeedM4bBoundaryControls|TestDemoSeedManifestReferences|TestDemoSeedPacketControls|TestDemoSeedPacketObjectControls|TestDemoSeedPreflightRefusals|TestDemoSeedProofStage|TestDemoSeedReadTestCheck|TestDemoSeedRejectsToolReportRefusals|TestDemoSeedRequiredIdentities|TestDemoSeedRosterKindMismatchRefuses|TestDemoSeedRosterPageControls|TestDemoSeedToolGuardControls|TestDemoSeedWhyNamedLinks|TestEpisodeFinishApprovalReuse|TestEpisodeFinishAttributionCommitDryRunAC5AC6|TestEpisodeFinishBytesAC8|TestEpisodeFinishChangeBaseNewestFirstParent|TestEpisodeFinishChecksAC3|TestEpisodeFinishCredentialsMismatch|TestEpisodeFinishDeclineAC7|TestEpisodeFinishDetachAfterRecord|TestEpisodeFinishDetachedPushFailedRefuses|TestEpisodeFinishDispatchAC9AC11AC12|TestEpisodeFinishFenceAC1|TestEpisodeFinishFinishedRerun|TestEpisodeFinishFixupBranchMovedRefuses|TestEpisodeFinishFixupKilledAfterCommitNotFinished|TestEpisodeFinishFixupReattach|TestEpisodeFinishFixupRound|TestEpisodeFinishHelp|TestEpisodeFinishInfersPresetFromStartRecord|TestEpisodeFinishOutcomesAC10|TestEpisodeFinishProtected|TestEpisodeFinishRecordFailureKeepsSession|TestEpisodeFinishRerunAC10|TestEpisodeFinishResumeAC13|TestEpisodeFinishResumeGuards|TestEpisodeFinishReuseTermsEach|TestEpisodeFinishRevokeFailureF10|TestEpisodeFinishRevokeRealErrorIsF10|TestEpisodeFinishStaleRoundBodyRefused|TestEpisodeFinishUnsandboxedAC4|TestEpisodeFinishValidationAC2|TestFinishConfirmOnSurfaceDispatchesTheNamedDecision|TestFinishConfirmOnSurfaceInChrome|TestFinishConfirmOnSurfaceKeepsTheCommit|TestFinishConfirmOnSurfaceOpensThePR|TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision|TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck|TestFinishConfirmOnSurfaceRefusesBeforeTheStore|TestFinishConfirmOnSurfaceRerunsAndTypedPrompt|TestFinishConfirmOnSurfaceResumeReusesTheApproval|TestFinishMarkdownCLIRefusalsLoopback|TestFinishMarkdownOrderCapAndAC5|TestFinishProductionGHArgv|TestFinishProductionGHIdentity|TestFinishPromptIsTheGolden|TestFinishRepository|TestFinishSharedScrubVectors|TestFinishVerbRequestFields|TestMarketingDocumentedServeSelectsStill|TestOperatorCommitFailed|TestOperatorCommitFailureInputRecheck|TestOperatorCommitIdentity|TestOperatorCommitReconcile|TestOperatorCommitReservationFence|TestOperatorCommitResumeReserved|TestOperatorFakePresetEligibility|TestOperatorFileAllowanceOrigin|TestOperatorFilePublicationAdmission|TestOperatorFileReadbackMetadata|TestOperatorFilesReconcile|TestOperatorFinishAuth|TestOperatorFinishAuthInstall|TestOperatorFinishBodyChecks|TestOperatorFinishCaptureBounds|TestOperatorFinishCardState|TestOperatorFinishChecks|TestOperatorFinishCleanupCredentialFreeze|TestOperatorFinishCleanupFences|TestOperatorFinishConfigReplacement|TestOperatorFinishF1|TestOperatorFinishJournalOnce|TestOperatorFinishManifestCapture|TestOperatorFinishNoProof|TestOperatorFinishPrep|TestOperatorFinishPrepExpiry|TestOperatorFinishProofScope|TestOperatorFinishPushChildLock|TestOperatorFinishReadReplacement|TestOperatorFinishReadiness|TestOperatorFinishReadyRoute|TestOperatorFinishResumeEvidence|TestOperatorFinishRouteWorker|TestOperatorFinishStale|TestOperatorFinishTTYParity|TestOperatorFinishToolPins|TestOperatorFinishUnsandboxed|TestOperatorFinishVerbArgv|TestOperatorFinishWalkthroughInChrome|TestOperatorFinishWorktreeFence|TestOperatorFinishWorldEvidence|TestOperatorMintRecovery|TestOperatorMintRecoveryArgs|TestOperatorMintRecoveryLockedRead|TestOperatorMintTokenReadback|TestOperatorProductionDeadlines|TestOperatorRunnerKernelLock|TestOperatorRunnerLockFileRefusals|TestOperatorRunnerPathUID|TestOperatorRunnerSetupRefusals|TestOperatorStartCollisions|TestOperatorStartOnce|TestOperatorStartWalkthroughInChrome|TestOperatorWorktreeDispositionCAS|TestOperatorWorktreeWindow|TestPasskeyFixtureGeneratorRefuses|TestPasskeyPageRecordsTheFixtures|TestPollVerbRequestRechecks|TestPresetCheckMatcherUsesProfileGrammarAndTimeout|TestPresetDeclineAndNoTerminal|TestPresetDerivedCollisionsAndExistingBranch|TestPresetInitSeToolsModeAndModel|TestPresetRefusalsBeforeDaemon|TestPresetSharedGraderVectors|TestPresetStartLocalBaseAndPinnedHistory|TestPresetVerbsAndService|TestProfileInitAilangAndLifecycle|TestProfileInitGoRepo|TestProfileInitHelp|TestProfileInitPackageJSON|TestProfileInitPythonUvRepo|TestProfileInitQuickstartLineMatchesTheCLI|TestProfileInitRefusals|TestProfileInitShapesMatchTheMeasuredProfiles|TestProfileInitWritesNothingWhenACommandIsNotInItsToolchain|TestProfileInitWritesOnceExclusively|TestPutFinishVerbRequestRefusals|TestQuickstartAttendedStepsBoxMatchesSection9|TestQuickstartRunnerMintRecovery|TestQuickstartSection10FlagsMatchTheCLI|TestQuickstartSection11FlagsMatchTheCLI|TestQuickstartSection18CardMatchesThePage|TestQuickstartSection18FlagsMatchTheCLI|TestQuickstartSection19MatchesTheBar|TestQuickstartSection20MatchesTheFinishFlag|TestQuickstartSection22RunsVerbatim|TestQuickstartSection9FlagsMatchTheCLI|TestQuickstartServiceSectionMatchesTheCLIHelp|TestReadBackFinishDecision|TestRunnerPathRefusalClasses|TestServeExamplesDirDefault|TestServeExecFlagsReachTheDaemonConfig|TestServeRunCapsFlags|TestSessionMintGrantsExpireWithTheSession|TestSessionRevokeByEpisode|TestSessionRootBudgets|TestSurfaceCardLinks|TestSurfaceIndexFetchReports|TestSurfaceIndexFlagRefusals|TestSurfaceIndexHelp|TestSurfaceIndexLoadRig|TestSurfaceIndexRigBounds|TestSurfaceIndexRigFlagRefusals|TestSurfaceIndexValidate|TestVerbBarEpisodeReportInChrome|TestVerbBarWhyInChrome|TestVerbRouteWhyIsTheCLIs|TestWhyBarAdmissionIsTheCLIs|TestWhyCharacterisedPaths|TestWriteFileAtomic
SELECT host/appmanifest TestNarrowGrants|TestParseIsClosed|TestReadCatalog|TestShippedExampleIsValid|TestValidateRefusals
SELECT host/broker TestQuickstartProtectedContract|TestQuickstartSection10ProfilesLoad
SELECT host/daemon TestAGUIBudgetDerivation|TestAGUIClientDisconnectReturns|TestAGUIEntryValueEqualsLogRoute|TestAGUIGlobalCap|TestAGUIGoldenRun|TestAGUIInputErrors|TestAGUIQuickstartControl|TestAGUIRESTGapCrossed|TestAGUIReadPostureMatchesLog|TestAGUIReadStoreSeam|TestAGUIRejectsGET|TestAGUIResumeExact|TestAGUISeesDirectStoreCommit|TestAGUISeveranceResumable|TestAGUIShutdownEndsRuns|TestAGUISlowBodyNeverTruncates|TestAGUISlowReaderCutIsResumable|TestAGUIStockClientStateResume|TestAGUIStoreErrorIsRunError|TestApprovalRoutesRefuseForeignHost|TestApprovalRoutesRegistered|TestApprovePageRoutes|TestConfirmPageAssetsServed|TestConfirmRoutesRegistered|TestConfirmationCardServed|TestConfirmationLinksRequireVerifiedEpisodeAndRecordedFinish|TestDaemonCallerInventoryAliasControl|TestDaemonCredentialWriterSites|TestDaemonDependencyAllowlist|TestDecidePageAssets|TestDecidePageFieldTable|TestEpisodeFinishApproveRefusesRecord|TestEpisodeFinishAuthorizationPrecedesBody|TestEpisodeFinishOperatorProofAC11|TestEpisodeFinishOperatorProofExpiryBoundary|TestEpisodeFinishRecordRechecksScopeExpiry|TestEpisodeFinishRecordReuseAndSingleUse|TestEpisodeFinishScopeExpiry|TestEpisodeFinishTerminalApprovalReuse|TestExecStartupRefusalTable|TestLiveScriptContract|TestMCPAmbientExportsAbsent|TestMCPCrossSurfaceExactSet|TestMCPQuickstartPayloadsVerbatim|TestMCPToolsListMatchesAgentCard|TestOperatorAdmissionHTTP|TestOperatorCardAssets|TestOperatorConfirmHTTP|TestOperatorConfirmProjection|TestOperatorConfirmationAdmissionNeighbours|TestOperatorFinishAdmission|TestOperatorFinishCardRejectsForeignPRLink|TestOperatorFinishLinkedCard|TestOperatorLinksProjection|TestOperatorReplayConflicts|TestOperatorReviewRefusesForgedCatalogue|TestPasskeyPageRoutes|TestQuickstartDecisionPacketSection|TestRequestsJSONConfirmations|TestRequestsJSONConfirmationsGolden|TestSeToolsA2AEndToEnd|TestSeToolsA2APostEffectFailureIsMapped|TestSeToolsE2EBinaryVersions|TestSeToolsExamplesSearchWithoutCorpusRefuses|TestSeToolsMCPEndToEnd|TestSeToolsMCPPostEffectFailureIsLogged|TestSeToolsMCPVisibilityFollowsGrants|TestSeToolsModuleRootResolvesBareImports|TestSeToolsPackageCacheResolvesRegistryImports|TestSeToolsQuickstartPayloadsVerbatim|TestSeToolsRunBenchmarkTasksEndToEnd|TestSeToolsRunEnvGrantAndBudget|TestSeToolsRunReplayIsByteEqual|TestSeToolsSurfaceTaggedInLog|TestSeToolsWorkspaceExecWithoutProfileRefuses|TestSupportedWorkbenchQueryTruthTable|TestSurfaceAppRoutes|TestSurfaceFollowChrome|TestSurfaceFontRoute|TestSurfaceLiveChrome|TestSurfaceModelLiveCursor|TestSurfacePage|TestSurfaceScriptRoute|TestSurfaceSecurityHeaders|TestSurfaceVerbOutcomes|TestWorkbenchErrorPageInert|TestWorkbenchLiveChromeDrill|TestWorkbenchLiveCursorCrossesGap|TestWorkbenchLiveCursorIsResumable|TestWorkbenchLiveQuickstartControl|TestWorkbenchLiveScriptRoute|TestWorkbenchLiveScriptTag|TestWorkbenchLiveStoreError|TestWorkbenchNextLinkOverflowGuard|TestWorkbenchObjectGrade|TestWorkbenchObjectProvenanceWalk|TestWorkbenchPacketEvidenceOnlyThroughRowOneOhFive|TestWorkbenchPacketRefusals|TestWorkbenchPacketRosterAnchoredBounds|TestWorkbenchPacketRosterTestedAndProven|TestWorkbenchPacketValidated|TestWorkbenchPagingProbeStoreError|TestWorkbenchPayloadPreviewBound|TestWorkbenchRefusalBranches|TestWorkbenchRendersSeededWorldAndTimeline|TestWorkbenchRouteIsReadOnly|TestWorkbenchSecurityHeaders|TestWorkbenchSelectedEntry|TestWorkbenchStillAllRegions|TestWorkbenchTimelineBound|TestWorkbenchTimelinePaging|TestWorkbenchWorldPane|TestWorkspaceExecEpisodeSelectsItsProfile
SELECT host/store TestCommitFinishRecord|TestFailOperatorFinishPush|TestNextOperatorFinishCard|TestNoNewDeadlineFreeStoreReads|TestOperatorActionLifecycleLaw|TestOperatorDerivationLaws|TestOperatorFinishAdmittedExpiry|TestOperatorFinishCardExpiry|TestOperatorFinishCardLink|TestOperatorFinishCleanupCAS|TestOperatorFinishCompletedLaunch|TestOperatorFinishExpiryDispatchRace|TestOperatorFinishLinkedCard|TestOperatorFinishLinkedCardSchema9|TestOperatorFinishPushDispatch|TestOperatorFinishPushReservation|TestOperatorFinishPushStatus|TestOperatorFinishReadiness|TestOperatorFinishRemoteSteps|TestOperatorSchema10|TestOperatorSchema10Constraints|TestProductionContextRoots|TestProductionGoSurface|TestPutLinkedVerbRequest|TestStoreDeadlineGuardDynamic|TestStoreSurfaceTakesContext
SELECT host/surfacepage TestAddressHintsArePinned|TestConfirmCardGolden|TestConfirmPageAssets|TestConfirmPageFailsClosed|TestConfirmPageFieldTable|TestConfirmPageMessage|TestConfirmPageRendersText|TestConfirmPageShowsRefusals|TestConfirmPageStates|TestConfirmPageSubmitsAPasskey|TestConfirmPageSubmitsAnSSHSIG|TestGlyphsSevenBranes|TestHeadCameraUsesTimelineGeometry|TestHistoricalHeadSliceRetainsTheScene|TestLayoutDeterministic|TestLayoutGolden|TestLayoutRigFacts|TestLinksAndBadges|TestNeedsYouConfirmationEmbeddedNewline|TestNeedsYouConfirmationsNonArray|TestNeedsYouListsConfirmations|TestNeedsYouListsDecisions|TestOperatorBarStartReview|TestOperatorCardLinkAllowlist|TestOperatorCardStatusDisconnected|TestOperatorDuplicateTap|TestOperatorFinishBarReview|TestOperatorLinkAllowlist|TestOperatorLiteralTask|TestOperatorOtherVerbParity|TestOperatorPanelLatest|TestOperatorPanelNetwork|TestOperatorReconnect|TestPreviewScriptMatchesEmbeddedBundle|TestRelativeTimeBoundaries|TestSurfaceAppFollow|TestSurfaceAppMatchesWorkingCopy|TestSurfaceAppNoRootAttributeSelector|TestSurfaceAppPure|TestSurfaceAppShellAssembly|TestSurfaceAppTextIsSelectable|TestSurfaceAppVerbs|TestSurfaceDisplayTitle|TestSurfaceModelDeterministic|TestSurfaceModelGolden|TestSurfaceModelRules|TestSurfaceModelTitles|TestSurfaceModelToday|TestSurfaceStackModelGolden|TestSurfaceStackModelRules|TestVerbDecidePrefixBoundary
SELECT host/worktree TestAddAndRemoveAWorktree|TestAddFailureIsReported|TestAddIgnoresAmbientGitAndRegistryEnvironment|TestAddWithBranch|TestIsLinked|TestOutputRefusesStdoutPastItsCap|TestOutputReturnsStdoutWithoutStderr|TestPushIsolatedAppliesConfigAndNeverForces|TestPushIsolatedDefinitiveRejection|TestPushIsolatedPassesAllowlistedEnv|TestPushLocalNeverForces|TestRemoveRegisteredLendsDescriptor|TestRemoveRegisteredRefusesLockedOrDirty
````

### 5.6 Named mutation ledger

The generated specs use the precise judge-463 old and new anchor text where applicable. The eight `-cmd` ids in `spec_m1cmd.json` have byte-identical edits to their store ids. They share the matching store disposition as edit aliases, with no claimed kill from the old cmd selectors. The M1 version-2 AILANG edit uses the unique equality subanchor, the same functional edit as the judge's anchor. §6 includes the executable instruments with the exact `go test -run` and AILANG paths. Each edit must occur once and change the SHA-256. A pristine named witness must appear before the mutant is judged. Failed compilation, timeout, absent named assertion or an edit mismatch is an instrument failure. Outside mutants compile under the sandbox and retain their pending dispositions.

| Disposition | Rows |
|---|---|
| EQUIVALENT-PROVEN | 3 |
| KILLED | 40 |
| PENDING-OUTSIDE | 11 |
| SURVIVED | 7 |

````text named-ledger-sources
MUTANT_PARSER_CONTROL TestMutantPositive/row
j463-m1-next-owner-dropped KILLED TestOperatorFinishCleanupCAS/next-record-owner
j463-m1-shared-record-owner-dropped KILLED TestOperatorFinishCleanupCAS/reserve-record-owner
j463-m1-complete-step-owner-dropped KILLED TestOperatorFinishCleanupCAS/complete-step-owner
j463-m1-complete-record-owner-dropped KILLED TestOperatorFinishCleanupCAS/complete-record-owner
j463-m1-adv-targets-owner-dropped KILLED TestOperatorFinishCleanupCAS/advance-targets-owner
shared-record-phase-dropped-plus-version SURVIVED TestOperatorFinishCleanupCAS/reserve-record-phase
shared-record-phase-dropped-plus-receipt KILLED TestOperatorFinishCleanupCAS/reserve-record-phase
j463-m1-shared-record-phase-dropped EQUIVALENT-PROVEN TestOperatorFinishCleanupCAS/reserve-record-phase
complete-record-phase-dropped-plus-version SURVIVED TestOperatorFinishCleanupCAS/complete-record-phase
complete-record-phase-dropped-plus-receipt KILLED TestOperatorFinishCleanupCAS/complete-record-phase
j463-m1-complete-record-phase-dropped EQUIVALENT-PROVEN TestOperatorFinishCleanupCAS/complete-record-phase
adv-detach-phase-dropped-plus-version SURVIVED TestOperatorFinishCleanupCAS/advance-detach-phase
adv-detach-phase-dropped-plus-receipt KILLED TestOperatorFinishCleanupCAS/advance-detach-phase
j463-m1-adv-detach-phase-dropped EQUIVALENT-PROVEN TestOperatorFinishCleanupCAS/advance-detach-phase
j463-e-v3link-dropped KILLED TestOperatorFinishAdmittedExpiry/approved-unlinked-request
j463-e-status-phase-dropped KILLED TestOperatorDerivationLaws
j463-e-phase-ne-observed SURVIVED TestOperatorFinishAdmittedExpiry
j463-e-comment-live SURVIVED TestOperatorFinishAdmittedExpiry
v2-expiry-selector-admits-dispatched PENDING-OUTSIDE TestOperatorFinishRouteWorker/push/dispatched-unproven/at-expiry
j463-ail-expired-v-ge1 KILLED finishPushLine_test_8
j463-ail-dispatched-v-ge2 KILLED finishPushLine_test_8
j463-ail-expired-phase-dropped KILLED finishPushLine_test_7
ail-live-comment SURVIVED finishPushLine_test_8
isolated-git-stdout-merged KILLED TestPushIsolatedDefinitiveRejection/wrong-stream
isolated-git-exit-widened KILLED TestPushIsolatedDefinitiveRejection/wrong-exit
isolated-git-accepts-truncated KILLED TestPushIsolatedDefinitiveRejection/truncated
isolated-git-refusal-unconditional KILLED TestPushIsolatedDefinitiveRejection/wrong-stream
isolated-git-refusal-marker-lost KILLED TestPushIsolatedDefinitiveRejection/non-fast-forward
isolated-git-nff-missed KILLED TestPushIsolatedDefinitiveRejection/non-fast-forward
isolated-git-hook-missed KILLED TestPushIsolatedDefinitiveRejection/pre-receive
isolated-git-nff-ref-dropped KILLED TestPushIsolatedDefinitiveRejection/wrong-ref
isolated-git-hook-ref-dropped KILLED TestPushIsolatedDefinitiveRejection/pre-receive/wrong-ref
isolated-git-live-comment SURVIVED TestPushIsolatedDefinitiveRejection/non-fast-forward
rejection-cas-deadline KILLED TestFailOperatorFinishPush/no-deadline
rejection-cas-action-id KILLED TestFailOperatorFinishPush/action-id
rejection-cas-action-digest KILLED TestFailOperatorFinishPush/digest
rejection-cas-action-generation KILLED TestFailOperatorFinishPush/generation
rejection-cas-action-owner KILLED TestFailOperatorFinishPush/action-owner
rejection-cas-action-state KILLED TestFailOperatorFinishPush/action-state
rejection-cas-step-action KILLED TestFailOperatorFinishPush/step-action
rejection-cas-step-kind KILLED TestFailOperatorFinishPush/step-kind
rejection-cas-step-identity KILLED TestFailOperatorFinishPush/step-identity
rejection-cas-step-owner KILLED TestFailOperatorFinishPush/step-owner
rejection-cas-step-phase KILLED TestFailOperatorFinishPush/step-phase
rejection-cas-step-version KILLED TestFailOperatorFinishPush/admitted
rejection-cas-generation-write KILLED TestFailOperatorFinishPush
rejection-runner-typed-refusal-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/push/definitively-rejected
rejection-runner-missing-proof-counts PENDING-OUTSIDE TestOperatorFinishRouteWorker/push/race-rejected
rejection-runner-ignores-cas-conflict PENDING-OUTSIDE TestOperatorFinishRouteWorker/push/definitively-rejected/terminal-write-refused
rejection-runner-stale-heartbeat PENDING-OUTSIDE TestOperatorFinishRouteWorker/push/definitively-rejected/runner-replaced
rejection-remedy-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/push/definitively-rejected
rejection-cli-failed-state-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/push/definitively-rejected
rejection-cli-projection-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/push/definitively-rejected
rejection-card-failed-state-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/push/definitively-rejected
rejection-card-push-branch-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/push/definitively-rejected
rejection-card-projection-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/push/definitively-rejected
rejection-go-status-lost KILLED TestOperatorDerivationLaws
rejection-go-status-invented KILLED TestOperatorDerivationLaws
rejection-ail-status-lost KILLED finishPushLine_test_9
rejection-ail-status-invented KILLED finishPushLine_test_2
rejection-ail-transition-missing KILLED allowed_test_33
UNEXPECTED 0
ALL_DONE
````

Detailed logs and the consolidated ledger are under `/Users/voightkampff/.ailang/state/world-iter464/plan-scratch`. `rt-named-M1-final/` and `rt-named-M2-final/` contain the controls. `rt-named-M2-verify/` refreshes the final fixture edits. Original instrument failures are preserved in the first run logs. The retry corrected a Bash 3.2 EXIT-trap scope, seeded the second store action before its fixture deadline, restored the pre-existing push reservation test file, and made the over-cap sentinel deterministic across temp path lengths.

## 6. Files, guards and gate scripts

The controller's scratch is read-only to the planner except the separate plan scratch and the short-lived per-invocation `g.*` run roots. The latter are under the iteration directory to keep the printed paths within 60 characters, including the 1777 ancestor path. The share-check arms run in a copied scratch tree. Each script or sourced shell fragment is exercised under `/bin/bash` 3.2. The outside simulation uses `PLAN_REHEARSE=1` and never launches a listener or Chrome.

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
leaf-compare.sh-syntax rc=0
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
gates-M1-executed rc=0
gates-M2-executed rc=0
named-M1-final-executed rc=0
named-M2-final-executed rc=0
race-safe-M1-executed rc=0
race-safe-M2-executed rc=0
shadow-M1-executed rc=0
shadow-M2-executed rc=0
accept-M1-executed rc=0
accept-M2-final-executed rc=0
static-final-M1-executed rc=0
static-final-M2-executed rc=0
git-probe-executed rc=0
leaf-compare-executed rc=0
shadow-mutants-M1-executed rc=0
shadow-mutants-M2-executed rc=0
apply-verbatim-executed rc=0
callers-M1-executed rc=0
callers-M2-executed rc=0
ALL_DONE
````

````bash env.sh
STATE="$HOME/.ailang/state/world-iter464"
S="$STATE/plan-scratch"
B=a103a9842835d80a4de80127f77a8b82d872fa66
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
STORE_SAFE='^(Test(Next)?OperatorFinish.*|TestFailOperatorFinishPush|TestOperatorActionLifecycleLaw|TestOperatorDerivationLaws|TestCommitFinishRecord|TestStoreSurfaceTakesContext|TestStoreDeadlineGuardDynamic|TestNoNewDeadlineFreeStoreReads|TestOperatorSchema10|TestOperatorSchema10Constraints)$'
CMD_OUTSIDE_RACE='^(TestOperatorFinishCleanupFences|TestOperatorFinishCleanupCredentialFreeze|TestOperatorFinishRouteWorker|TestOperatorFinishCardState)$'
WORKTREE_SAFE='^Test(Push|Output|Add|IsLinked|Remove).*'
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
  local base_only
  base_only=$(LC_ALL=C comm -23 <(LC_ALL=C sort -u "$basepath.fails") <(LC_ALL=C sort -u "$logs/$name.fails"))
  if [ -n "$base_only" ]; then printf 'BASE ONLY %s\n%s\n' "$name" "$base_only"; fi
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
grep -Fx 'NEGATIVE TestEpisodeFinishFabricatedS11g MISSING' "$L/inventory" || exit 2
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
      case "$p" in cmd/ailang-worldd) base=cmd-plain;; host/daemon) base=daemon-plain;; host/store) base=store-plain;; host/broker) base=broker-plain;; host/worktree) base=worktree-plain;; host/surfacepage) base=surfacepage-plain;; *) base=;; esac
      # New or edited behavioural roots must pass outright.
      if grep -Eq ' (TestOperatorFinish(RouteWorker|ReadyRoute|CardState|CleanupFences|CleanupCAS|AdmittedExpiry|ExpiryDispatchRace|CardExpiry|PushReservation|PushDispatch|PushStatus)|TestOperatorDerivationLaws|TestFailOperatorFinishPush|TestPushIsolatedDefinitiveRejection)$' "$L/$name.fails" ||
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
    while read -r label package names; do
      [ "$label" = SELECT ] || continue
      case "$package" in
        host/store|host/worktree|host/surfacepage|host/appmanifest) leg "$package" "^($names)\$" ;;
      esac
    done < "$L/inventory"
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
set -- ./cmd/ailang-worldd/ ./host/store/
if [ "$M" = M2 ]; then set -- "$@" ./host/daemon/ ./host/worktree/; fi
printf 'BASH_VERSION %s\n' "$BASH_VERSION"
run build 1000 go build ./...
run test-compile 1250 go test -count=1 -timeout 20m -run '^$' "$@"
run vet-native 1000 go vet "$@"
run vet-linux 1000 env GOOS=linux go vet "$@"
/bin/bash "$TOOL_HOME/callers.sh" "$S/rt-base" "$T" "$M" || bad=1
/bin/bash "$TOOL_HOME/commit-guards.sh" "$T" "$L/guards" "$M" "$mode" > "$L/guards.out" 2>&1
rc=$?
cat "$L/guards.out"
if [ "$rc" -ne 0 ]; then
  if [ "$mode" = local ]; then
    for tag in lawratchet-plain lifecycle derivation semantic-share semantic-arms; do
      grep -qx 0 "$L/guards/$tag.rc" || bad=1
    done
    grep -qx 0 "$L/guards/verify-ail.rc" || bad=1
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
PLAN1=design_docs/planned/w-world-address-bar-verbs-v4s11g-sprint-plan.md
PLAN2=design_docs/planned/sprint_w-world-address-bar-verbs-v4s11g.json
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
# BASE_TREE STAGE_TREE M1|M2. S11g (iteration 464). Production (non-test Go) caller census, base vs stage, with a firing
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
printf 'package x\n\nfunc f() {\n\t_ = db.PutVerbRequest(ctx, row, now)\n\tpost(FinishRequest{Phase: "record-observed"})\n\tj.PushStatus(request)\n\tdb.FailOperatorFinishPush(ctx, key, now)\n}\n' > "$ctl/host/control.go"
[ "$(n "$ctl" '\.PutVerbRequest\(')" = 1 ] && [ "$(n "$ctl" 'Phase: "record-observed"')" = 1 ] && [ "$(n "$ctl" '\.PushStatus\(')" = 1 ] && [ "$(n "$ctl" '\.FailOperatorFinishPush\(')" = 1 ] && echo "CALLER_CENSUS_CONTROL put=1 record-observed=1 push-status=1 push-failure=1" || { echo "INSTRUMENT FAILURE: census control"; rm -rf "$ctl"; exit 2; }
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
row live-runner 'liveRunner\(' 12 13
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
row push-status '\.PushStatus\(' 4
row card-expiry-state-site "UPDATE operator_actions SET state='expired', owner=NULL, terminal_at=" 1
row admitted-expiry-predicate 'AND `\+finishCardCanExpire' 2
row fail-push-turn '\.failFinishPush\(' 0 1
row fail-push-write '\.FailOperatorFinishPush\(' 0 1
row fail-push-state-site "UPDATE operator_actions SET state='failed', owner=NULL" 0 1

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
        if selection in {"all", "rehearse"} or not row["outside"]:
            disposition = "PENDING-OUTSIDE" if row["outside"] and selection == "rehearse" else "SKIPPED"
            print(row["id"], disposition, row["test"] + ("/" + row["subtest"] if row["subtest"] else ""))
PY
}
if [ "${PLAN_REHEARSE:-0}" = 1 ]; then
  echo "UNINFORMATIVE UNDER SANDBOX: /bin/bash $TOOL_HOME/outside.sh $T $M $mode"
  skips rehearse || exit 2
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
  # The 501 witness is unchanged. No timing credit is assumed.
  [ "$max" -ge 1 ] && [ "$max" -le 3 ] || return 2
  : > "$L/$suffix.deltas"
  for ((n=1; n<=max; n++)); do
    for side in base stage; do
      tree="$S/rt-base"
      if [ "$side" = stage ]; then tree="$T"; fi
      name="race-$suffix-$n-$side"
      set --
      if [ "$p" = cmd/ailang-worldd ]; then set -- -skip "$CMD_SKIP"; fi
      local prc=0
      measure_go "$tree" "$L" "$name" "$p" 1250 -timeout 20m -race -v -run "$selector" "$@" || prc=$?
      if [ "$prc" -ne 0 ] || ! all_pass "$L" "$name"; then
        rc=1
        tail -45 "$L/$name.raw"
        continue
      fi
      grep -E '^ *--- PASS: TestOperatorFinish(RouteWorker|RouteWorker/push/(dispatched-unproven/at-expiry|definitively-rejected)(/[^ ]+)?|LinkedCard|CardRejectsForeignPRLink) ' "$L/$name.raw" || true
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
  case "$p" in host/store|host/worktree) bound=1250; wall=20m;; esac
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
    leg race-cmd race_pair cmd/ailang-worldd '^TestOperatorFinishRouteWorker$' 12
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
      for spec in 'cmd-plain cmd/ailang-worldd' 'cmd-race cmd/ailang-worldd' 'daemon-plain host/daemon' 'daemon-race host/daemon' 'store-plain host/store' 'store-race host/store' 'worktree-plain host/worktree' 'worktree-race host/worktree'; do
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
    [ -x "$WORLD_CHROME" ] || { echo "INSTRUMENT FAILURE: Chrome pathname unavailable"; bad=1; }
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
guards="$guards verify-ail"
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
run_script "$T" verify-ail 1550 /bin/bash ./scripts/verify_ail.sh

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
  line=$(git diff -M --no-index --numstat -- "$old" "$T/$f" | awk '{print $1"\t"$2}')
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
test ! -e "$BASE_FAILSETS/cmd-race.fails" || { echo "CMD_RACE_BASE_ALREADY_RECORDED"; exit 0; }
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
# Paired focused sandbox-safe readings. Includes each new sandbox-safe test.
set -uo pipefail
TOOL_HOME=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOL_HOME/env.sh"
. "$TOOL_HOME/measure.sh"
M=$1
case "$M" in M1|M2) ;; *) exit 2;; esac
L=$(mktemp -d "$S/rt-race-safe-$M.XXXXXX") || exit 2
printf 'RACE_SAFE_LOGS %s\n' "$L"
export PLAN_STICKY=1
pairs=${RACE_READINGS:-3}
[ "$pairs" -ge 1 ] && [ "$pairs" -le 3 ] || exit 2
bad=0
for ((n=1; n<=pairs; n++)); do
  for side in base stage; do
    T="$S/rt-base"
    [ "$side" = base ] || T="$S/st-$M"
    for package in cmd/ailang-worldd host/store host/worktree; do
      case "$package" in
        cmd/ailang-worldd)
          selector='^TestOperatorFinishCleanupCredentialFreeze$'
          set -- -skip "$CMD_SKIP" ;;
        host/store)
          selector='^Test(OperatorFinish(CleanupCAS|AdmittedExpiry|ExpiryDispatchRace|PushStatus)|FailOperatorFinishPush|OperatorDerivationLaws)$'
          set -- ;;
        host/worktree)
          [ "$M" = M2 ] || continue
          selector='^TestPush(IsolatedAppliesConfigAndNeverForces|IsolatedDefinitiveRejection|LocalNeverForces)$'
          set -- ;;
      esac
      tag="$n-$side-${package##*/}"
      if measure_go "$T" "$L" "$tag" "$package" 950 -timeout 15m -race -v -run "$selector" "$@" &&
         all_pass "$L" "$tag" && elapsed "$L/$tag.raw" > "$L/$tag.seconds"; then
        grep -E '^ *--- PASS: ' "$L/$tag.raw"
      else
        tail -40 "$L/$tag.raw"
        bad=1
      fi
    done
  done
  for package in cmd/ailang-worldd host/store host/worktree; do
    tag=${package##*/}
    [ -s "$L/$n-base-$tag.seconds" ] && [ -s "$L/$n-stage-$tag.seconds" ] || continue
    awk -v p="$package" -v n="$n" 'NR==1{b=$1} NR==2 {printf "RACE_DELTA %s %d base=%.2f stage=%.2f delta=%.2f\n",p,n,b,$1,$1-b}' \
      "$L/$n-base-$tag.seconds" "$L/$n-stage-$tag.seconds"
  done
done
echo ALL_DONE
exit "$bad"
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
root=$(mktemp -d "$S/rt-git.XXXXXX")
export GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null LC_ALL=C
git version
uptime
git init -q "$root/local"
git init --bare -q "$root/remote"
cd "$root/local"
git -c user.name=Fixture -c user.email=fixture@invalid commit --allow-empty -qm base
base=$(git rev-parse HEAD)
git -c user.name=Fixture -c user.email=fixture@invalid commit --allow-empty -qm tip
tip=$(git rev-parse HEAD)
git push -q "$root/remote" "$tip:refs/heads/world/ep"
probe() {
  local r=0
  git push "$root/remote" "$1:refs/heads/world/ep" >"$root/stdout" 2>"$root/stderr" || r=$?
  printf 'GIT_PUSH_RC %s expected=%s\n' "$r" "$2"
  [ "$r" = "$2" ] && [ ! -s "$root/stdout" ] && grep -F "$3" "$root/stderr"
}
probe "$base" 1 ' -> world/ep (non-fast-forward)'
mkdir -p "$root/remote/hooks"
printf '#!/bin/sh\nexit 1\n' >"$root/remote/hooks/pre-receive"
chmod 700 "$root/remote/hooks/pre-receive"
git -c user.name=Fixture -c user.email=fixture@invalid commit --allow-empty -qm denied
probe "$(git rev-parse HEAD)" 1 ' -> world/ep (pre-receive hook declined)'
rm "$root/remote/hooks/pre-receive"
foreign=$(git --git-dir="$root/remote" -c user.name=Fixture -c user.email=fixture@invalid commit-tree \
  -m 'not an ancestor' "$(git rev-parse HEAD^{tree})")
git --git-dir="$root/remote" update-ref refs/heads/world/ep "$foreign" "$tip"
if git cat-file -e "$foreign" 2>/dev/null; then exit 2; fi
probe "$(git rev-parse HEAD)" 1 ' -> world/ep (fetch first)'
echo ALL_DONE
````

````bash leaf-compare.sh
#!/bin/bash
# Compare sandbox-safe changed packages to the controller's recorded base.
set -uo pipefail
TOOL_HOME=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOL_HOME/env.sh"
. "$TOOL_HOME/measure.sh"
L=$(mktemp -d "$S/rt-leaf-compare.XXXXXX") || exit 2
echo "LEAF_LOGS $L"
export PLAN_STICKY=1
bad=0
for m in M1 M2; do
  for p in host/store host/worktree; do
    if [ "$m:$p" = M1:host/worktree ]; then continue; fi
    for leg in plain race; do
      set --
      if [ "$leg" = race ]; then set -- -race; fi
      base="${p##*/}-$leg"
      tag="$m-$base"
      r=0
      measure_go "$S/st-$m" "$L" "$tag" "$p" 1250 -timeout 20m "$@" || r=$?
      if [ "$r" -eq 0 ]; then against_base "$L" "$tag" "$base" || r=$?; fi
      printf '%s\n' "$r" > "$L/$tag.rc"
      printf 'LEAF_RESULT %s rc=%s ' "$tag" "$r"
      awk '/^(ok|FAIL)[[:space:]]+github.com/{print; found=1} END{if(!found)print "NO-PACKAGE-RECEIPT"}' "$L/$tag.raw"
      if [ "$r" -ne 0 ]; then tail -30 "$L/$tag.raw"; bad=1; fi
    done
  done
done
echo ALL_DONE
exit "$bad"
````

````bash rt-shell-rehearse.sh
#!/bin/bash
set -uo pipefail
TOOL_HOME=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOL_HOME/env.sh"
/bin/bash --version | head -1
bad=0
run() {
  local name=$1 rc=0
  shift
  "$@" > "$S/rt-shell-$name.log" 2>&1 || rc=$?
  printf '%s rc=%s\n' "$name" "$rc"
  if [ "$rc" -ne 0 ]; then tail -20 "$S/rt-shell-$name.log"; bad=1; fi
}
for script in env.sh selectors.sh measure.sh accept.sh gates.sh snapshot.sh callers.sh outside.sh commit-guards.sh named-mutants.sh numstat.sh baseline-cmd-race.sh race-safe.sh shadow-route.sh base-probes.sh leaf-compare.sh apply.sh commit-M1.sh commit-M2.sh rt-shell-rehearse.sh; do
  run "$script-syntax" /bin/bash -n "$S/$script"
done
run source-and-optional-arguments /bin/bash -uc '
  TOOL_HOME=$1
  . "$TOOL_HOME/env.sh"
  . "$TOOL_HOME/selectors.sh"
  . "$TOOL_HOME/measure.sh"
  set --
  PLAN_STICKY=1 short_run 10 /bin/bash -uc true control "$@"
' rehearsal "$S"
export PLAN_REHEARSE=1
for m in M1 M2; do
  run "commit-$m-rehearsal" /bin/bash "$S/commit-$m.sh"
  for mode in focused whole chrome; do
    run "outside-$m-$mode-rehearsal" /bin/bash "$S/outside.sh" "$S/st-$m" "$m" "$mode"
  done
  run "numstat-$m-rehearsal" /bin/bash "$S/numstat.sh" "$S/rt-base" "$S/st-$m" "$S/changed-$m"
done
run baseline-cmd-race-rehearsal /bin/bash "$S/baseline-cmd-race.sh" /Users/voightkampff/.ailang-slots/ailang-world/world/base-1
for spec in gates-M1 gates-M2 named-M1-final named-M2-final race-safe-M1 race-safe-M2 shadow-M1 shadow-M2 accept-M1 accept-M2-final static-final-M1 static-final-M2 git-probe leaf-compare shadow-mutants-M1 shadow-mutants-M2 apply-verbatim; do
  if [ -f "$S/rt-$spec.rc" ]; then
    rc=$(cat "$S/rt-$spec.rc")
    printf '%s-executed rc=%s\n' "$spec" "$rc"
    if [ "$rc" -ne 0 ]; then bad=1; fi
  else
    printf '%s-executed PENDING\n' "$spec"
  fi
done
for m in M1 M2; do
  if grep -q '^CALLER_CENSUS_OK$' "$S/callers-$m.log"; then printf 'callers-%s-executed rc=0\n' "$m"; fi
done
echo ALL_DONE
exit "$bad"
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
            f.read_text(), set(re.findall(r"(?m)^func (Test\w+)\(\w+ \*testing\.T\)", f.read_text())))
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
        finish_reader = re.search(r'PushStatus\(|RemoteStatus\(|retained; PR confirmation|TestFinishProductionGHArgv|finish-status', src)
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
fake = "TestEpisodeFinishFabricatedS11g"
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
runner = 'set -u; source "$1/env.sh"; shift; PLAN_STICKY=1 short_run "$@"'
bad = 0
dispositions = {}
controls = {}

def run(root, command, suffix):
    result = subprocess.run(["/bin/bash", "-uc", runner, "mutant", str(scratch), *command],
                            cwd=root, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
    (logs / suffix).write_text(result.stdout)
    return result

def ail_results(raw):
    report = json.loads(raw[raw.index("{"):])
    return {entry["name"]: entry["status"] for entry in report["tests"]}

def ran(raw, name):
    return re.search(r"(?m)^=== RUN\s+" + re.escape(name) + r"$", raw)

def invalid(raw):
    return re.search(r"\[(?:build|setup) failed\]|BOUND EXCEEDED|panic: test timed out|no tests to run", raw)

with tempfile.TemporaryDirectory(prefix="rt-mutants-", dir=scratch) as root:
    overlay = Path(root) / "tree"
    shutil.copytree(tree, overlay, symlinks=True, ignore=shutil.ignore_patterns(".git"))
    for row in rows:
        ident = row["id"]
        if ident not in ids:
            continue
        name = row["test"] + ("/" + row["subtest"] if row["subtest"] else "")
        originals = {}
        try:
            tag = row.get("driver", "go")
            if tag == "ail":
                command = ["240", os.environ["AILANG_BIN"], "test", "--format", "json", "sketches/operatoraction.ail"]
            else:
                command = ["720", "go", "test", "-v", "-count=1", "-timeout", "11m",
                           "-run", row["selector"], "./" + row["package"] + "/"]
            root = overlay / "design_docs" if tag == "ail" else overlay
            is_pending = mode == "sandbox" and row.get("outside")
            if not is_pending:
                command_key = tuple(command)
                if command_key not in controls:
                    controls[command_key] = run(root, command, ident + ".control")
                control = controls[command_key]
                control_good = (ail_results(control.stdout).get(name) == "pass" if tag == "ail"
                                else ran(control.stdout, name) and not invalid(control.stdout))
                if control.returncode != 0 or not control_good:
                    raise ValueError(f"unmutated named witness failed or was absent, rc={control.returncode}")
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
            if is_pending:
                compile_cmd = ["600", "go", "test", "-count=1", "-timeout", "9m",
                               "-run", "^$", "./" + row["package"] + "/"]
                compiled = run(root, compile_cmd, ident + ".compile.log")
                if compiled.returncode != 0 or "[no tests to run]" not in compiled.stdout:
                    raise ValueError(f"mutated test compile rc={compiled.returncode}")
                import shlex
                print("UNINFORMATIVE UNDER SANDBOX", shlex.join(command[1:]), flush=True)
                emit(f"{ident} PENDING-OUTSIDE {name}")
                continue
            result = run(root, command, ident + ".log")
            raw = result.stdout
            if tag == "ail":
                results = ail_results(raw)
                if name not in results:
                    raise ValueError(f"AILANG named row did not run: {name}")
                if result.returncode == 0 and results[name] == "pass":
                    disposition = "SURVIVED"
                elif result.returncode != 0 and results[name] == "fail":
                    disposition = "KILLED"
                else:
                    raise ValueError(f"unattributed AILANG rc {result.returncode}: {results[name]}")
            else:
                if not ran(raw, name) or invalid(raw):
                    raise ValueError(f"compile, timeout or named row failure to run, rc {result.returncode}")
                if result.returncode == 0:
                    disposition = "SURVIVED"
                elif name in failures(raw):
                    disposition = "KILLED"
                    first = re.search(r"(?m)^\s+\S+\.go:\d+: (.*)$", raw)
                    if first:
                        print("ATTRIBUTION", ident, first.group(1), flush=True)
                else:
                    raise ValueError(f"unattributed failure outside named row: {sorted(failures(raw))}")
            k = row["kind"]
            if k == "equiv" and disposition == "SURVIVED" and dispositions.get(row["proof"]) == "KILLED":
                disposition = "EQUIVALENT-PROVEN"
            dispositions[ident] = disposition
            emit(f"{ident} {disposition} {name}")
            expected = {"live":"SURVIVED", "equiv":"EQUIVALENT-PROVEN", "kill":"KILLED"}[k]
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

````python build-mutants.py
"""Generate named exact edits from judge-463 and the compiled S11g stages."""
import json
from pathlib import Path

s = Path(__file__).resolve().parent
judge = s.parent.parent / "world-iter463" / "judge"
base = s / "rt-base"
stages = {m: s / f"st-{m}" for m in ("M1", "M2")}
rows = {m: [] for m in stages}
own = {r["id"]:r["edits"] for r in json.loads((judge / "spec_own463.json").read_text())}
cmd_aliases = json.loads((judge / "spec_m1cmd.json").read_text())
for alias in cmd_aliases:
    original = alias["id"].removesuffix("-cmd")
    assert alias["edits"] == own[original], alias["id"]
print("JUDGE_CMD_ALIAS_CONTROL", len(cmd_aliases), "byte-identical edits")
cleanup = "host/store/operator_finish_cleanup.go"
card = "host/store/operator_finish_card.go"
law = "design_docs/sketches/operatoraction.ail"
route = "TestOperatorFinishRouteWorker"
store = "host/store/operator_finish_push.go"
worktree = "host/worktree/worktree.go"
push = "host/worktree/push.go"
runner = "cmd/ailang-worldd/operator_finish_push.go"

def e(path, old, new):
    return dict(path=path, old=old, new=new)

def row(m, ident, pkg, name, edits, *, kind="kill", outside=False, driver="go", proof=None):
    if ident.startswith("j463-"):
        for edit in own.get(ident, edits):
            n = (base / edit["path"]).read_text().count(edit["old"])
            assert n == 1, (ident, edit, n)
            print("JUDGE_ANCHOR", ident, edit["path"], "count", n)
    for edit in edits:
        n = (stages[m] / edit["path"]).read_text().count(edit["old"])
        assert n == 1, (m, ident, edit, n)
    parts = name.split("/")
    selector = "/".join(f"^{p}$" for p in parts) if not outside else f"^{parts[0]}$"
    rows[m].append(dict(id=ident, package=pkg, test=parts[0], subtest="/".join(parts[1:]), selector=selector,
                        kind=kind, driver=driver, outside=outside, edits=edits, proof=proof))

def clean(ident, name, **kwargs):
    row("M1", ident, "host/store", "TestOperatorFinishCleanupCAS/" + name, own[ident], **kwargs)

for edit, name in {
    "next-owner-dropped": "next-record-owner",
    "shared-record-owner-dropped": "reserve-record-owner",
    "complete-step-owner-dropped": "complete-step-owner",
    "complete-record-owner-dropped": "complete-record-owner",
    "adv-targets-owner-dropped": "advance-targets-owner",
}.items():
    clean("j463-m1-" + edit, name)

for edit, name, receipt, version in (
    ("shared-record-phase-dropped", "reserve-record-phase", "r.receipt=?", "r.version=3"),
    ("complete-record-phase-dropped", "complete-record-phase", "r.receipt=?", "r.version=3"),
    ("adv-detach-phase-dropped", "advance-detach-phase", "d.receipt=t.receipt", "d.version=3"),
):
    ident = "j463-m1-" + edit
    single = own[ident][0]
    # Preserve the argument count and join while removing only this equality.
    no_receipt = "typeof(?) IS NOT NULL" if "=?" in receipt else "1=1"
    for suffix, old, replacement, kind in (
        ("plus-version", version, version.replace("=3", ">=0"), "live"),
        ("plus-receipt", receipt, no_receipt, "kill"),
    ):
        double = e(cleanup, single["old"], single["new"].replace(old, replacement))
        row("M1", edit + "-" + suffix, "host/store", "TestOperatorFinishCleanupCAS/" + name, [double], kind=kind)
    clean(ident, name, kind="equiv", proof=edit+"-plus-receipt")

row("M1", "j463-e-v3link-dropped", "host/store", "TestOperatorFinishAdmittedExpiry/approved-unlinked-request",
    own["j463-e-v3link-dropped"])
row("M1", "j463-e-status-phase-dropped", "host/store", "TestOperatorDerivationLaws", own["j463-e-status-phase-dropped"])
row("M1", "j463-e-phase-ne-observed", "host/store", "TestOperatorFinishAdmittedExpiry", own["j463-e-phase-ne-observed"], kind="live")
row("M1", "j463-e-comment-live", "host/store", "TestOperatorFinishAdmittedExpiry", own["j463-e-comment-live"], kind="live")
row("M1", "v2-expiry-selector-admits-dispatched", "cmd/ailang-worldd", route+"/push/dispatched-unproven/at-expiry", [
    e(card, "p.version<>1", "p.version NOT IN (1,2)"),
], outside=True)
for ident, old, change, case in (
    ("j463-ail-expired-v-ge1", 'phase == "reserved" && version == 1\n', 'phase == "reserved" && version >= 1\n', 8),
    ("j463-ail-dispatched-v-ge2", 'phase == "reserved" && version == 2\n', 'phase == "reserved" && version >= 2\n', 8),
    ("j463-ail-expired-phase-dropped", 'then if phase == "reserved" && version == 1\n', 'then if version == 1\n', 7),
    ("ail-live-comment", "-- OperatorFinishJournal.PushStatus: retained commit", "-- OperatorFinishJournal.PushStatus retained commit", 8),
):
    row("M1", ident, "ailang", f"finishPushLine_test_{case}", [e(law, old, change)], driver="ail",
        kind="live" if "live" in ident else "kill")

for ident, path, old, new, case in (
    ("isolated-git-stdout-merged", worktree, "cmd.Stdout = io.Discard", "cmd.Stdout = msg", "wrong-stream"),
    ("isolated-git-exit-widened", worktree, "exit.ExitCode() == 1", "exit.ExitCode() > 0", "wrong-exit"),
    ("isolated-git-accepts-truncated", worktree, "isolatedPush && !msg.over &&", "isolatedPush &&", "truncated"),
    ("isolated-git-refusal-unconditional", worktree, "&& ref.rejected(msg.buf.String())", '&& (ref.branch != "")', "wrong-stream"),
    ("isolated-git-refusal-marker-lost", push, "ctx = context.WithValue(ctx, pushRefKey{}, pushRef{sha: sha, branch: branch})", "// lost isolated push ref", "non-fast-forward"),
    ("isolated-git-nff-missed", push, 'ref+" (non-fast-forward)"', 'ref+" (not the class)"', "non-fast-forward"),
    ("isolated-git-hook-missed", push, 'ref+" (pre-receive hook declined)"', 'ref+" (not the class)"', "pre-receive"),
    ("isolated-git-nff-ref-dropped", push, 'strings.TrimLeft(status, " ") == ref+" (non-fast-forward)"', 'strings.HasSuffix(status, " (non-fast-forward)")', "wrong-ref"),
    ("isolated-git-hook-ref-dropped", push, 'strings.TrimLeft(status, " ") == ref+" (pre-receive hook declined)"', 'strings.HasSuffix(status, " (pre-receive hook declined)")', "pre-receive/wrong-ref"),
    ("isolated-git-live-comment", push, "local status record for this exact refspec.", "client status record for this exact refspec.", "non-fast-forward"),
):
    row("M2", ident, "host/worktree", "TestPushIsolatedDefinitiveRejection/"+case, [e(path,old,new)],
        kind="live" if "live" in ident else "kill")

for ident, old, new, case in (
    ("deadline", '''func (c *Credentials) FailOperatorFinishPush(ctx context.Context, key OperatorStepKey, now int64) error {
	if err := c.operatorAccess(ctx); err != nil {
		return err
	}''', "func (c *Credentials) FailOperatorFinishPush(ctx context.Context, key OperatorStepKey, now int64) error {", "no-deadline"),
    ("action-id", "WHERE id=? AND digest=? AND generation=? AND owner=?", "WHERE typeof(?) IS NOT NULL AND digest=? AND generation=? AND owner=?", "action-id"),
    ("action-digest", "WHERE id=? AND digest=? AND generation=? AND owner=?", "WHERE id=? AND typeof(?) IS NOT NULL AND generation=? AND owner=?", "digest"),
    ("action-generation", "WHERE id=? AND digest=? AND generation=? AND owner=?", "WHERE id=? AND digest=? AND typeof(?) IS NOT NULL AND owner=?", "generation"),
    ("action-owner", "WHERE id=? AND digest=? AND generation=? AND owner=?", "WHERE id=? AND digest=? AND generation=? AND typeof(?) IS NOT NULL", "action-owner"),
    ("action-state", "WHERE id=? AND digest=? AND generation=? AND owner=? AND kind='finish' AND state='awaiting-pr-confirmation'", "WHERE id=? AND digest=? AND generation=? AND owner=? AND kind='finish'", "action-state"),
    ("step-action", "WHERE p.action_id=operator_actions.id\n\t\t\tAND p.kind='push' AND p.identity=?", "WHERE p.action_id IS NOT NULL\n\t\t\tAND p.kind='push' AND p.identity=?", "step-action"),
    ("step-kind", "AND p.kind='push' AND p.identity=?", "AND p.identity=?", "step-kind"),
    ("step-identity", "AND p.kind='push' AND p.identity=?", "AND p.kind='push' AND typeof(?) IS NOT NULL", "step-identity"),
    ("step-owner", "AND p.owner=operator_actions.owner AND p.phase='reserved' AND p.version=2", "AND p.phase='reserved' AND p.version=2", "step-owner"),
    ("step-phase", "AND p.owner=operator_actions.owner AND p.phase='reserved' AND p.version=2", "AND p.owner=operator_actions.owner AND p.version=2", "step-phase"),
    ("step-version", "AND p.owner=operator_actions.owner AND p.phase='reserved' AND p.version=2", "AND p.owner=operator_actions.owner AND p.phase='reserved'", "admitted"),
    ("generation-write", "state='failed', owner=NULL, terminal_at=?, generation=generation+1", "state='failed', owner=NULL, terminal_at=?, generation=generation", ""),
):
    name = "TestFailOperatorFinishPush" + ("/"+case if case else "")
    row("M2", "rejection-cas-"+ident, "host/store", name, [e(store,old,new)])

for ident, path, old, new, case in (
    ("rejection-runner-typed-refusal-dropped", runner, "errors.Is(err, worktree.ErrPushRejected)", "errors.Is(err, errOperatorFinishPushRejected)", "push/definitively-rejected"),
    ("rejection-runner-missing-proof-counts", runner, "errors.Is(err, worktree.ErrPushRejected)", "err != nil", "push/race-rejected"),
    ("rejection-runner-ignores-cas-conflict", runner,
     'if err != nil {\n\t\treturn errors.Join(errOperatorFinishPushUncertain, err)\n\t}\n\treturn errOperatorFinishPushRejected',
     'if err != nil {\n\t\treturn errors.Join(errOperatorFinishPushRejected, err)\n\t}\n\treturn errOperatorFinishPushRejected',
     "push/definitively-rejected/terminal-write-refused"),
    ("rejection-runner-stale-heartbeat", runner,
     'if err := liveRunner(write, db, h); err != nil {\n\t\t\treturn err\n\t\t}\n\t\treturn db.FailOperatorFinishPush',
     'if err := liveRunner(write, db, h); err != nil && errors.Is(err, store.ErrOperatorMissing) {\n\t\t\treturn err\n\t\t}\n\t\treturn db.FailOperatorFinishPush',
     "push/definitively-rejected/runner-replaced"),
    ("rejection-remedy-dropped", "cmd/ailang-worldd/operator_runner.go",
     "errOperatorFinishRemoteMoved, errOperatorFinishPushRejected, errOperatorFinishPushUncertain",
     "errOperatorFinishRemoteMoved, errOperatorFinishPushUncertain", "push/definitively-rejected"),
    ("rejection-cli-failed-state-dropped", "cmd/ailang-worldd/operator_finish_runner.go",
     '(row.State == "awaiting-pr-confirmation" || row.State == "failed") && j.Push != ""',
     'row.State == "awaiting-pr-confirmation" && j.Push != ""', "push/definitively-rejected"),
    ("rejection-cli-projection-dropped", "cmd/ailang-worldd/operator_finish_runner.go",
     'j.PushStatus(row.V3ID, false, row.State == "failed")',
     'j.PushStatus(row.V3ID, false, false)', "push/definitively-rejected"),
    ("rejection-card-failed-state-dropped", "host/daemon/surface_operator_read.go",
     'row.State == "expired" || row.State == "succeeded" || row.State == "failed"',
     'row.State == "expired" || row.State == "succeeded"', "push/definitively-rejected"),
    ("rejection-card-push-branch-dropped", "host/daemon/surface_operator_read.go",
     '(row.State == "awaiting-pr-confirmation" || row.State == "failed") && j.Push != ""',
     'row.State == "awaiting-pr-confirmation" && j.Push != ""', "push/definitively-rejected"),
    ("rejection-card-projection-dropped", "host/daemon/surface_operator_read.go",
     'j.PushStatus(row.V3ID, false, row.State == "failed")',
     'j.PushStatus(row.V3ID, false, false)', "push/definitively-rejected"),
):
    row("M2", ident, "cmd/ailang-worldd", route+"/"+case, [e(path,old,new)], outside=True)
for ident, old, new in (("lost", "if failed {", "if failed && expired {"), ("invented", "if failed {", "if failed || !expired {")):
    row("M2", "rejection-go-status-"+ident, "host/store", "TestOperatorDerivationLaws", [e(store,old,new)])
for ident, old, new, test in (
    ("status-lost", "then if failed\n", "then if failed && expired\n", "finishPushLine_test_9"),
    ("status-invented", "then if failed\n", "then if failed || !expired\n", "finishPushLine_test_2"),
    ("transition-missing", 'to == "expired" || to == "succeeded" || to == "failed"', 'to == "expired" || to == "succeeded"', "allowed_test_33"),
):
    row("M2", "rejection-ail-"+ident, "ailang", test, [e(law,old,new)], driver="ail")

control = "AND r.owner=operator_actions.owner"
n = (base / cleanup).read_text().count(control)
assert n == 1 and (base / cleanup).read_text().count("AND r.owner=fabricated.owner") == 0
print("ANCHOR_CONTROL", control, n, "fabricated=0")
for m, group in rows.items():
    (s/f"mutants-{m}.json").write_text(json.dumps(group, indent=2)+"\n")
    for filename, selected in ((f"named-mutant-ids-{m}.txt", group), (f"outside-mutant-ids-{m}.txt", [r for r in group if r["outside"]])):
        (s/filename).write_text("".join(r["id"]+"\n" for r in selected))
(s/"named-mutant-ids.txt").write_text("".join(r["id"]+"\n" for m in rows for r in rows[m]))
````

````python shadow-mutants.py
import json
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile

scratch = Path(sys.argv[1])
milestone = sys.argv[2]
assert milestone in {"M1", "M2"}
shadow = Path(re.search(r"^SHADOW_FIXTURE_ONLY (.+)$", (scratch/f"rt-shadow-{milestone}.out").read_text(), re.M)[1]) / "tree"
rows = []
for m in [milestone]:
    rows.extend(row for row in json.loads((scratch/f"mutants-{m}.json").read_text()) if row["outside"])
runner = 'source "$1/env.sh"; shift; PLAN_STICKY=1 short_run "$@"'
bad=0
with tempfile.TemporaryDirectory(prefix="rt-shadow-mutants-", dir=scratch) as root:
    T=Path(root)/"tree"
    shutil.copytree(shadow,T,symlinks=True)
    for row in rows:
        path=T/row["edits"][0]["path"]
        old=path.read_text()
        edit=row["edits"][0]
        assert old.count(edit["old"])==1
        path.write_text(old.replace(edit["old"],edit["new"],1))
        try:
            result=subprocess.run(["/bin/bash","-uc",runner,"audit",str(scratch),"1000","go","test","-v",
                "-count=1","-timeout","15m","-run",row["selector"],"./cmd/ailang-worldd/"],
                cwd=T,text=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT)
        finally:
            path.write_text(old)
        log=scratch/f"rt-shadow-{row['id']}.log"
        log.write_text(result.stdout)
        name=row["test"]+("/"+row["subtest"] if row["subtest"] else "")
        trace=bool(re.search(r"(?m)^\s*--- FAIL: "+re.escape(name)+r" \(", result.stdout))
        print(f"AUDIT_ONLY {row['id']} PENDING-OUTSIDE {name} shadow_named_failure={trace} path={log}",flush=True)
        if not trace or result.returncode==0:
            bad+=1
print("UNINFORMATIVE UNDER SANDBOX for release; real listener validations remain PENDING-OUTSIDE")
print("ALL_DONE")
sys.exit(bool(bad))
````

````text changed-M1
cmd/ailang-worldd/operator_finish_push_test.go
design_docs/sketches/operatoraction.ail
host/store/operator_finish_admitted_expiry_test.go
host/store/operator_finish_cleanup_test.go
scripts/verify_ail.sh
````

````text changed-M2
cmd/ailang-worldd/operator_finish_push.go
cmd/ailang-worldd/operator_finish_push_test.go
cmd/ailang-worldd/operator_finish_runner.go
cmd/ailang-worldd/operator_runner.go
design_docs/sketches/operatoraction.ail
docs/QUICKSTART.md
host/daemon/surface_operator_read.go
host/store/operator_finish_admitted_expiry_test.go
host/store/operator_finish_cleanup_test.go
host/store/operator_finish_push.go
host/store/operator_finish_push_status_test.go
host/store/operator_finish_push_test.go
host/store/operatorderive_drift_test.go
host/worktree/push.go
host/worktree/push_test.go
host/worktree/worktree.go
scripts/verify_ail.sh
````

````text changed-increment-M2
cmd/ailang-worldd/operator_finish_push.go
cmd/ailang-worldd/operator_finish_push_test.go
cmd/ailang-worldd/operator_finish_runner.go
cmd/ailang-worldd/operator_runner.go
design_docs/sketches/operatoraction.ail
docs/QUICKSTART.md
host/daemon/surface_operator_read.go
host/store/operator_finish_push.go
host/store/operator_finish_push_status_test.go
host/store/operator_finish_push_test.go
host/store/operatorderive_drift_test.go
host/worktree/push.go
host/worktree/push_test.go
host/worktree/worktree.go
scripts/verify_ail.sh
````

````text named-mutant-ids.txt
j463-m1-next-owner-dropped
j463-m1-shared-record-owner-dropped
j463-m1-complete-step-owner-dropped
j463-m1-complete-record-owner-dropped
j463-m1-adv-targets-owner-dropped
shared-record-phase-dropped-plus-version
shared-record-phase-dropped-plus-receipt
j463-m1-shared-record-phase-dropped
complete-record-phase-dropped-plus-version
complete-record-phase-dropped-plus-receipt
j463-m1-complete-record-phase-dropped
adv-detach-phase-dropped-plus-version
adv-detach-phase-dropped-plus-receipt
j463-m1-adv-detach-phase-dropped
j463-e-v3link-dropped
j463-e-status-phase-dropped
j463-e-phase-ne-observed
j463-e-comment-live
v2-expiry-selector-admits-dispatched
j463-ail-expired-v-ge1
j463-ail-dispatched-v-ge2
j463-ail-expired-phase-dropped
ail-live-comment
isolated-git-stdout-merged
isolated-git-exit-widened
isolated-git-accepts-truncated
isolated-git-refusal-unconditional
isolated-git-refusal-marker-lost
isolated-git-nff-missed
isolated-git-hook-missed
isolated-git-nff-ref-dropped
isolated-git-hook-ref-dropped
isolated-git-live-comment
rejection-cas-deadline
rejection-cas-action-id
rejection-cas-action-digest
rejection-cas-action-generation
rejection-cas-action-owner
rejection-cas-action-state
rejection-cas-step-action
rejection-cas-step-kind
rejection-cas-step-identity
rejection-cas-step-owner
rejection-cas-step-phase
rejection-cas-step-version
rejection-cas-generation-write
rejection-runner-typed-refusal-dropped
rejection-runner-missing-proof-counts
rejection-runner-ignores-cas-conflict
rejection-runner-stale-heartbeat
rejection-remedy-dropped
rejection-cli-failed-state-dropped
rejection-cli-projection-dropped
rejection-card-failed-state-dropped
rejection-card-push-branch-dropped
rejection-card-projection-dropped
rejection-go-status-lost
rejection-go-status-invented
rejection-ail-status-lost
rejection-ail-status-invented
rejection-ail-transition-missing
````

````text named-mutant-ids-M1.txt
j463-m1-next-owner-dropped
j463-m1-shared-record-owner-dropped
j463-m1-complete-step-owner-dropped
j463-m1-complete-record-owner-dropped
j463-m1-adv-targets-owner-dropped
shared-record-phase-dropped-plus-version
shared-record-phase-dropped-plus-receipt
j463-m1-shared-record-phase-dropped
complete-record-phase-dropped-plus-version
complete-record-phase-dropped-plus-receipt
j463-m1-complete-record-phase-dropped
adv-detach-phase-dropped-plus-version
adv-detach-phase-dropped-plus-receipt
j463-m1-adv-detach-phase-dropped
j463-e-v3link-dropped
j463-e-status-phase-dropped
j463-e-phase-ne-observed
j463-e-comment-live
v2-expiry-selector-admits-dispatched
j463-ail-expired-v-ge1
j463-ail-dispatched-v-ge2
j463-ail-expired-phase-dropped
ail-live-comment
````

````text named-mutant-ids-M2.txt
isolated-git-stdout-merged
isolated-git-exit-widened
isolated-git-accepts-truncated
isolated-git-refusal-unconditional
isolated-git-refusal-marker-lost
isolated-git-nff-missed
isolated-git-hook-missed
isolated-git-nff-ref-dropped
isolated-git-hook-ref-dropped
isolated-git-live-comment
rejection-cas-deadline
rejection-cas-action-id
rejection-cas-action-digest
rejection-cas-action-generation
rejection-cas-action-owner
rejection-cas-action-state
rejection-cas-step-action
rejection-cas-step-kind
rejection-cas-step-identity
rejection-cas-step-owner
rejection-cas-step-phase
rejection-cas-step-version
rejection-cas-generation-write
rejection-runner-typed-refusal-dropped
rejection-runner-missing-proof-counts
rejection-runner-ignores-cas-conflict
rejection-runner-stale-heartbeat
rejection-remedy-dropped
rejection-cli-failed-state-dropped
rejection-cli-projection-dropped
rejection-card-failed-state-dropped
rejection-card-push-branch-dropped
rejection-card-projection-dropped
rejection-go-status-lost
rejection-go-status-invented
rejection-ail-status-lost
rejection-ail-status-invented
rejection-ail-transition-missing
````

````text outside-mutant-ids-M1.txt
v2-expiry-selector-admits-dispatched
````

````text outside-mutant-ids-M2.txt
rejection-runner-typed-refusal-dropped
rejection-runner-missing-proof-counts
rejection-runner-ignores-cas-conflict
rejection-runner-stale-heartbeat
rejection-remedy-dropped
rejection-cli-failed-state-dropped
rejection-cli-projection-dropped
rejection-card-failed-state-dropped
rejection-card-push-branch-dropped
rejection-card-projection-dropped
````

````json mutants-M1.json
[
  {
    "id": "j463-m1-next-owner-dropped",
    "package": "host/store",
    "test": "TestOperatorFinishCleanupCAS",
    "subtest": "next-record-owner",
    "selector": "^TestOperatorFinishCleanupCAS$/^next-record-owner$",
    "kind": "kill",
    "driver": "go",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_cleanup.go",
        "old": "WHERE r.action_id=a.id AND r.owner=a.owner\n\t\t\tAND r.kind='record'",
        "new": "WHERE r.action_id=a.id\n\t\t\tAND r.kind='record'"
      }
    ],
    "proof": null
  },
  {
    "id": "j463-m1-shared-record-owner-dropped",
    "package": "host/store",
    "test": "TestOperatorFinishCleanupCAS",
    "subtest": "reserve-record-owner",
    "selector": "^TestOperatorFinishCleanupCAS$/^reserve-record-owner$",
    "kind": "kill",
    "driver": "go",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_cleanup.go",
        "old": "AND EXISTS (SELECT 1 FROM operator_action_steps r WHERE r.action_id=a.id AND r.owner=a.owner\n\t\tAND r.kind='record' AND r.identity=? AND",
        "new": "AND EXISTS (SELECT 1 FROM operator_action_steps r WHERE r.action_id=a.id\n\t\tAND r.kind='record' AND r.identity=? AND"
      }
    ],
    "proof": null
  },
  {
    "id": "j463-m1-complete-step-owner-dropped",
    "package": "host/store",
    "test": "TestOperatorFinishCleanupCAS",
    "subtest": "complete-step-owner",
    "selector": "^TestOperatorFinishCleanupCAS$/^complete-step-owner$",
    "kind": "kill",
    "driver": "go",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_cleanup.go",
        "old": "AND s.owner=operator_actions.owner AND s.kind='cleanup' AND s.identity IN",
        "new": "AND s.kind='cleanup' AND s.identity IN"
      }
    ],
    "proof": null
  },
  {
    "id": "j463-m1-complete-record-owner-dropped",
    "package": "host/store",
    "test": "TestOperatorFinishCleanupCAS",
    "subtest": "complete-record-owner",
    "selector": "^TestOperatorFinishCleanupCAS$/^complete-record-owner$",
    "kind": "kill",
    "driver": "go",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_cleanup.go",
        "old": "AND r.owner=operator_actions.owner AND r.kind='record' AND r.identity=?",
        "new": "AND r.kind='record' AND r.identity=?"
      }
    ],
    "proof": null
  },
  {
    "id": "j463-m1-adv-targets-owner-dropped",
    "package": "host/store",
    "test": "TestOperatorFinishCleanupCAS",
    "subtest": "advance-targets-owner",
    "selector": "^TestOperatorFinishCleanupCAS$/^advance-targets-owner$",
    "kind": "kill",
    "driver": "go",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_cleanup.go",
        "old": "AND t.kind='cleanup' AND t.identity=a.id||':targets' AND t.owner=a.owner\n",
        "new": "AND t.kind='cleanup' AND t.identity=a.id||':targets'\n"
      }
    ],
    "proof": null
  },
  {
    "id": "shared-record-phase-dropped-plus-version",
    "package": "host/store",
    "test": "TestOperatorFinishCleanupCAS",
    "subtest": "reserve-record-phase",
    "selector": "^TestOperatorFinishCleanupCAS$/^reserve-record-phase$",
    "kind": "live",
    "driver": "go",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_cleanup.go",
        "old": "AND r.kind='record' AND r.identity=? AND r.phase='observed' AND r.version=3 AND r.receipt=?)`",
        "new": "AND r.kind='record' AND r.identity=? AND r.version>=0 AND r.receipt=?)`"
      }
    ],
    "proof": null
  },
  {
    "id": "shared-record-phase-dropped-plus-receipt",
    "package": "host/store",
    "test": "TestOperatorFinishCleanupCAS",
    "subtest": "reserve-record-phase",
    "selector": "^TestOperatorFinishCleanupCAS$/^reserve-record-phase$",
    "kind": "kill",
    "driver": "go",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_cleanup.go",
        "old": "AND r.kind='record' AND r.identity=? AND r.phase='observed' AND r.version=3 AND r.receipt=?)`",
        "new": "AND r.kind='record' AND r.identity=? AND r.version=3 AND typeof(?) IS NOT NULL)`"
      }
    ],
    "proof": null
  },
  {
    "id": "j463-m1-shared-record-phase-dropped",
    "package": "host/store",
    "test": "TestOperatorFinishCleanupCAS",
    "subtest": "reserve-record-phase",
    "selector": "^TestOperatorFinishCleanupCAS$/^reserve-record-phase$",
    "kind": "equiv",
    "driver": "go",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_cleanup.go",
        "old": "AND r.kind='record' AND r.identity=? AND r.phase='observed' AND r.version=3 AND r.receipt=?)`",
        "new": "AND r.kind='record' AND r.identity=? AND r.version=3 AND r.receipt=?)`"
      }
    ],
    "proof": "shared-record-phase-dropped-plus-receipt"
  },
  {
    "id": "complete-record-phase-dropped-plus-version",
    "package": "host/store",
    "test": "TestOperatorFinishCleanupCAS",
    "subtest": "complete-record-phase",
    "selector": "^TestOperatorFinishCleanupCAS$/^complete-record-phase$",
    "kind": "live",
    "driver": "go",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_cleanup.go",
        "old": "AND r.identity=?\n\t\t\tAND r.phase='observed' AND r.version=3 AND r.receipt=?)",
        "new": "AND r.identity=?\n\t\t\tAND r.version>=0 AND r.receipt=?)"
      }
    ],
    "proof": null
  },
  {
    "id": "complete-record-phase-dropped-plus-receipt",
    "package": "host/store",
    "test": "TestOperatorFinishCleanupCAS",
    "subtest": "complete-record-phase",
    "selector": "^TestOperatorFinishCleanupCAS$/^complete-record-phase$",
    "kind": "kill",
    "driver": "go",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_cleanup.go",
        "old": "AND r.identity=?\n\t\t\tAND r.phase='observed' AND r.version=3 AND r.receipt=?)",
        "new": "AND r.identity=?\n\t\t\tAND r.version=3 AND typeof(?) IS NOT NULL)"
      }
    ],
    "proof": null
  },
  {
    "id": "j463-m1-complete-record-phase-dropped",
    "package": "host/store",
    "test": "TestOperatorFinishCleanupCAS",
    "subtest": "complete-record-phase",
    "selector": "^TestOperatorFinishCleanupCAS$/^complete-record-phase$",
    "kind": "equiv",
    "driver": "go",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_cleanup.go",
        "old": "AND r.identity=?\n\t\t\tAND r.phase='observed' AND r.version=3 AND r.receipt=?)",
        "new": "AND r.identity=?\n\t\t\tAND r.version=3 AND r.receipt=?)"
      }
    ],
    "proof": "complete-record-phase-dropped-plus-receipt"
  },
  {
    "id": "adv-detach-phase-dropped-plus-version",
    "package": "host/store",
    "test": "TestOperatorFinishCleanupCAS",
    "subtest": "advance-detach-phase",
    "selector": "^TestOperatorFinishCleanupCAS$/^advance-detach-phase$",
    "kind": "live",
    "driver": "go",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_cleanup.go",
        "old": "AND d.phase='observed' AND d.version=3 AND d.receipt=t.receipt",
        "new": "AND d.version>=0 AND d.receipt=t.receipt"
      }
    ],
    "proof": null
  },
  {
    "id": "adv-detach-phase-dropped-plus-receipt",
    "package": "host/store",
    "test": "TestOperatorFinishCleanupCAS",
    "subtest": "advance-detach-phase",
    "selector": "^TestOperatorFinishCleanupCAS$/^advance-detach-phase$",
    "kind": "kill",
    "driver": "go",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_cleanup.go",
        "old": "AND d.phase='observed' AND d.version=3 AND d.receipt=t.receipt",
        "new": "AND d.version=3 AND 1=1"
      }
    ],
    "proof": null
  },
  {
    "id": "j463-m1-adv-detach-phase-dropped",
    "package": "host/store",
    "test": "TestOperatorFinishCleanupCAS",
    "subtest": "advance-detach-phase",
    "selector": "^TestOperatorFinishCleanupCAS$/^advance-detach-phase$",
    "kind": "equiv",
    "driver": "go",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_cleanup.go",
        "old": "AND d.phase='observed' AND d.version=3 AND d.receipt=t.receipt",
        "new": "AND d.version=3 AND d.receipt=t.receipt"
      }
    ],
    "proof": "adv-detach-phase-dropped-plus-receipt"
  },
  {
    "id": "j463-e-v3link-dropped",
    "package": "host/store",
    "test": "TestOperatorFinishAdmittedExpiry",
    "subtest": "approved-unlinked-request",
    "selector": "^TestOperatorFinishAdmittedExpiry$/^approved-unlinked-request$",
    "kind": "kill",
    "driver": "go",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_card.go",
        "old": "WHERE v.request_id=operator_actions.v3_id\n\t\t\tAND v.outcome",
        "new": "WHERE v.outcome"
      }
    ],
    "proof": null
  },
  {
    "id": "j463-e-status-phase-dropped",
    "package": "host/store",
    "test": "TestOperatorDerivationLaws",
    "subtest": "",
    "selector": "^TestOperatorDerivationLaws$",
    "kind": "kill",
    "driver": "go",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_push.go",
        "old": "if j.PushPhase == \"reserved\" && j.PushKey.Version == OperatorFinishPushAdmitted {",
        "new": "if j.PushKey.Version == OperatorFinishPushAdmitted {"
      }
    ],
    "proof": null
  },
  {
    "id": "j463-e-phase-ne-observed",
    "package": "host/store",
    "test": "TestOperatorFinishAdmittedExpiry",
    "subtest": "",
    "selector": "^TestOperatorFinishAdmittedExpiry$",
    "kind": "live",
    "driver": "go",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_card.go",
        "old": "(p.phase<>'reserved' OR",
        "new": "(p.phase='observed' OR"
      }
    ],
    "proof": null
  },
  {
    "id": "j463-e-comment-live",
    "package": "host/store",
    "test": "TestOperatorFinishAdmittedExpiry",
    "subtest": "",
    "selector": "^TestOperatorFinishAdmittedExpiry$",
    "kind": "live",
    "driver": "go",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_card.go",
        "old": "// An existing push permits expiry only while",
        "new": "// An existing push permits expiry solely while"
      }
    ],
    "proof": null
  },
  {
    "id": "v2-expiry-selector-admits-dispatched",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "push/dispatched-unproven/at-expiry",
    "selector": "^TestOperatorFinishRouteWorker$",
    "kind": "kill",
    "driver": "go",
    "outside": true,
    "edits": [
      {
        "path": "host/store/operator_finish_card.go",
        "old": "p.version<>1",
        "new": "p.version NOT IN (1,2)"
      }
    ],
    "proof": null
  },
  {
    "id": "j463-ail-expired-v-ge1",
    "package": "ailang",
    "test": "finishPushLine_test_8",
    "subtest": "",
    "selector": "^finishPushLine_test_8$",
    "kind": "kill",
    "driver": "ail",
    "outside": false,
    "edits": [
      {
        "path": "design_docs/sketches/operatoraction.ail",
        "old": "phase == \"reserved\" && version == 1\n",
        "new": "phase == \"reserved\" && version >= 1\n"
      }
    ],
    "proof": null
  },
  {
    "id": "j463-ail-dispatched-v-ge2",
    "package": "ailang",
    "test": "finishPushLine_test_8",
    "subtest": "",
    "selector": "^finishPushLine_test_8$",
    "kind": "kill",
    "driver": "ail",
    "outside": false,
    "edits": [
      {
        "path": "design_docs/sketches/operatoraction.ail",
        "old": "phase == \"reserved\" && version == 2\n",
        "new": "phase == \"reserved\" && version >= 2\n"
      }
    ],
    "proof": null
  },
  {
    "id": "j463-ail-expired-phase-dropped",
    "package": "ailang",
    "test": "finishPushLine_test_7",
    "subtest": "",
    "selector": "^finishPushLine_test_7$",
    "kind": "kill",
    "driver": "ail",
    "outside": false,
    "edits": [
      {
        "path": "design_docs/sketches/operatoraction.ail",
        "old": "then if phase == \"reserved\" && version == 1\n",
        "new": "then if version == 1\n"
      }
    ],
    "proof": null
  },
  {
    "id": "ail-live-comment",
    "package": "ailang",
    "test": "finishPushLine_test_8",
    "subtest": "",
    "selector": "^finishPushLine_test_8$",
    "kind": "live",
    "driver": "ail",
    "outside": false,
    "edits": [
      {
        "path": "design_docs/sketches/operatoraction.ail",
        "old": "-- OperatorFinishJournal.PushStatus: retained commit",
        "new": "-- OperatorFinishJournal.PushStatus retained commit"
      }
    ],
    "proof": null
  }
]
````

````json mutants-M2.json
[
  {
    "id": "isolated-git-stdout-merged",
    "package": "host/worktree",
    "test": "TestPushIsolatedDefinitiveRejection",
    "subtest": "wrong-stream",
    "selector": "^TestPushIsolatedDefinitiveRejection$/^wrong-stream$",
    "kind": "kill",
    "driver": "go",
    "outside": false,
    "edits": [
      {
        "path": "host/worktree/worktree.go",
        "old": "cmd.Stdout = io.Discard",
        "new": "cmd.Stdout = msg"
      }
    ],
    "proof": null
  },
  {
    "id": "isolated-git-exit-widened",
    "package": "host/worktree",
    "test": "TestPushIsolatedDefinitiveRejection",
    "subtest": "wrong-exit",
    "selector": "^TestPushIsolatedDefinitiveRejection$/^wrong-exit$",
    "kind": "kill",
    "driver": "go",
    "outside": false,
    "edits": [
      {
        "path": "host/worktree/worktree.go",
        "old": "exit.ExitCode() == 1",
        "new": "exit.ExitCode() > 0"
      }
    ],
    "proof": null
  },
  {
    "id": "isolated-git-accepts-truncated",
    "package": "host/worktree",
    "test": "TestPushIsolatedDefinitiveRejection",
    "subtest": "truncated",
    "selector": "^TestPushIsolatedDefinitiveRejection$/^truncated$",
    "kind": "kill",
    "driver": "go",
    "outside": false,
    "edits": [
      {
        "path": "host/worktree/worktree.go",
        "old": "isolatedPush && !msg.over &&",
        "new": "isolatedPush &&"
      }
    ],
    "proof": null
  },
  {
    "id": "isolated-git-refusal-unconditional",
    "package": "host/worktree",
    "test": "TestPushIsolatedDefinitiveRejection",
    "subtest": "wrong-stream",
    "selector": "^TestPushIsolatedDefinitiveRejection$/^wrong-stream$",
    "kind": "kill",
    "driver": "go",
    "outside": false,
    "edits": [
      {
        "path": "host/worktree/worktree.go",
        "old": "&& ref.rejected(msg.buf.String())",
        "new": "&& (ref.branch != \"\")"
      }
    ],
    "proof": null
  },
  {
    "id": "isolated-git-refusal-marker-lost",
    "package": "host/worktree",
    "test": "TestPushIsolatedDefinitiveRejection",
    "subtest": "non-fast-forward",
    "selector": "^TestPushIsolatedDefinitiveRejection$/^non-fast-forward$",
    "kind": "kill",
    "driver": "go",
    "outside": false,
    "edits": [
      {
        "path": "host/worktree/push.go",
        "old": "ctx = context.WithValue(ctx, pushRefKey{}, pushRef{sha: sha, branch: branch})",
        "new": "// lost isolated push ref"
      }
    ],
    "proof": null
  },
  {
    "id": "isolated-git-nff-missed",
    "package": "host/worktree",
    "test": "TestPushIsolatedDefinitiveRejection",
    "subtest": "non-fast-forward",
    "selector": "^TestPushIsolatedDefinitiveRejection$/^non-fast-forward$",
    "kind": "kill",
    "driver": "go",
    "outside": false,
    "edits": [
      {
        "path": "host/worktree/push.go",
        "old": "ref+\" (non-fast-forward)\"",
        "new": "ref+\" (not the class)\""
      }
    ],
    "proof": null
  },
  {
    "id": "isolated-git-hook-missed",
    "package": "host/worktree",
    "test": "TestPushIsolatedDefinitiveRejection",
    "subtest": "pre-receive",
    "selector": "^TestPushIsolatedDefinitiveRejection$/^pre-receive$",
    "kind": "kill",
    "driver": "go",
    "outside": false,
    "edits": [
      {
        "path": "host/worktree/push.go",
        "old": "ref+\" (pre-receive hook declined)\"",
        "new": "ref+\" (not the class)\""
      }
    ],
    "proof": null
  },
  {
    "id": "isolated-git-nff-ref-dropped",
    "package": "host/worktree",
    "test": "TestPushIsolatedDefinitiveRejection",
    "subtest": "wrong-ref",
    "selector": "^TestPushIsolatedDefinitiveRejection$/^wrong-ref$",
    "kind": "kill",
    "driver": "go",
    "outside": false,
    "edits": [
      {
        "path": "host/worktree/push.go",
        "old": "strings.TrimLeft(status, \" \") == ref+\" (non-fast-forward)\"",
        "new": "strings.HasSuffix(status, \" (non-fast-forward)\")"
      }
    ],
    "proof": null
  },
  {
    "id": "isolated-git-hook-ref-dropped",
    "package": "host/worktree",
    "test": "TestPushIsolatedDefinitiveRejection",
    "subtest": "pre-receive/wrong-ref",
    "selector": "^TestPushIsolatedDefinitiveRejection$/^pre-receive$/^wrong-ref$",
    "kind": "kill",
    "driver": "go",
    "outside": false,
    "edits": [
      {
        "path": "host/worktree/push.go",
        "old": "strings.TrimLeft(status, \" \") == ref+\" (pre-receive hook declined)\"",
        "new": "strings.HasSuffix(status, \" (pre-receive hook declined)\")"
      }
    ],
    "proof": null
  },
  {
    "id": "isolated-git-live-comment",
    "package": "host/worktree",
    "test": "TestPushIsolatedDefinitiveRejection",
    "subtest": "non-fast-forward",
    "selector": "^TestPushIsolatedDefinitiveRejection$/^non-fast-forward$",
    "kind": "live",
    "driver": "go",
    "outside": false,
    "edits": [
      {
        "path": "host/worktree/push.go",
        "old": "local status record for this exact refspec.",
        "new": "client status record for this exact refspec."
      }
    ],
    "proof": null
  },
  {
    "id": "rejection-cas-deadline",
    "package": "host/store",
    "test": "TestFailOperatorFinishPush",
    "subtest": "no-deadline",
    "selector": "^TestFailOperatorFinishPush$/^no-deadline$",
    "kind": "kill",
    "driver": "go",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_push.go",
        "old": "func (c *Credentials) FailOperatorFinishPush(ctx context.Context, key OperatorStepKey, now int64) error {\n\tif err := c.operatorAccess(ctx); err != nil {\n\t\treturn err\n\t}",
        "new": "func (c *Credentials) FailOperatorFinishPush(ctx context.Context, key OperatorStepKey, now int64) error {"
      }
    ],
    "proof": null
  },
  {
    "id": "rejection-cas-action-id",
    "package": "host/store",
    "test": "TestFailOperatorFinishPush",
    "subtest": "action-id",
    "selector": "^TestFailOperatorFinishPush$/^action-id$",
    "kind": "kill",
    "driver": "go",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_push.go",
        "old": "WHERE id=? AND digest=? AND generation=? AND owner=?",
        "new": "WHERE typeof(?) IS NOT NULL AND digest=? AND generation=? AND owner=?"
      }
    ],
    "proof": null
  },
  {
    "id": "rejection-cas-action-digest",
    "package": "host/store",
    "test": "TestFailOperatorFinishPush",
    "subtest": "digest",
    "selector": "^TestFailOperatorFinishPush$/^digest$",
    "kind": "kill",
    "driver": "go",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_push.go",
        "old": "WHERE id=? AND digest=? AND generation=? AND owner=?",
        "new": "WHERE id=? AND typeof(?) IS NOT NULL AND generation=? AND owner=?"
      }
    ],
    "proof": null
  },
  {
    "id": "rejection-cas-action-generation",
    "package": "host/store",
    "test": "TestFailOperatorFinishPush",
    "subtest": "generation",
    "selector": "^TestFailOperatorFinishPush$/^generation$",
    "kind": "kill",
    "driver": "go",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_push.go",
        "old": "WHERE id=? AND digest=? AND generation=? AND owner=?",
        "new": "WHERE id=? AND digest=? AND typeof(?) IS NOT NULL AND owner=?"
      }
    ],
    "proof": null
  },
  {
    "id": "rejection-cas-action-owner",
    "package": "host/store",
    "test": "TestFailOperatorFinishPush",
    "subtest": "action-owner",
    "selector": "^TestFailOperatorFinishPush$/^action-owner$",
    "kind": "kill",
    "driver": "go",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_push.go",
        "old": "WHERE id=? AND digest=? AND generation=? AND owner=?",
        "new": "WHERE id=? AND digest=? AND generation=? AND typeof(?) IS NOT NULL"
      }
    ],
    "proof": null
  },
  {
    "id": "rejection-cas-action-state",
    "package": "host/store",
    "test": "TestFailOperatorFinishPush",
    "subtest": "action-state",
    "selector": "^TestFailOperatorFinishPush$/^action-state$",
    "kind": "kill",
    "driver": "go",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_push.go",
        "old": "WHERE id=? AND digest=? AND generation=? AND owner=? AND kind='finish' AND state='awaiting-pr-confirmation'",
        "new": "WHERE id=? AND digest=? AND generation=? AND owner=? AND kind='finish'"
      }
    ],
    "proof": null
  },
  {
    "id": "rejection-cas-step-action",
    "package": "host/store",
    "test": "TestFailOperatorFinishPush",
    "subtest": "step-action",
    "selector": "^TestFailOperatorFinishPush$/^step-action$",
    "kind": "kill",
    "driver": "go",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_push.go",
        "old": "WHERE p.action_id=operator_actions.id\n\t\t\tAND p.kind='push' AND p.identity=?",
        "new": "WHERE p.action_id IS NOT NULL\n\t\t\tAND p.kind='push' AND p.identity=?"
      }
    ],
    "proof": null
  },
  {
    "id": "rejection-cas-step-kind",
    "package": "host/store",
    "test": "TestFailOperatorFinishPush",
    "subtest": "step-kind",
    "selector": "^TestFailOperatorFinishPush$/^step-kind$",
    "kind": "kill",
    "driver": "go",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_push.go",
        "old": "AND p.kind='push' AND p.identity=?",
        "new": "AND p.identity=?"
      }
    ],
    "proof": null
  },
  {
    "id": "rejection-cas-step-identity",
    "package": "host/store",
    "test": "TestFailOperatorFinishPush",
    "subtest": "step-identity",
    "selector": "^TestFailOperatorFinishPush$/^step-identity$",
    "kind": "kill",
    "driver": "go",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_push.go",
        "old": "AND p.kind='push' AND p.identity=?",
        "new": "AND p.kind='push' AND typeof(?) IS NOT NULL"
      }
    ],
    "proof": null
  },
  {
    "id": "rejection-cas-step-owner",
    "package": "host/store",
    "test": "TestFailOperatorFinishPush",
    "subtest": "step-owner",
    "selector": "^TestFailOperatorFinishPush$/^step-owner$",
    "kind": "kill",
    "driver": "go",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_push.go",
        "old": "AND p.owner=operator_actions.owner AND p.phase='reserved' AND p.version=2",
        "new": "AND p.phase='reserved' AND p.version=2"
      }
    ],
    "proof": null
  },
  {
    "id": "rejection-cas-step-phase",
    "package": "host/store",
    "test": "TestFailOperatorFinishPush",
    "subtest": "step-phase",
    "selector": "^TestFailOperatorFinishPush$/^step-phase$",
    "kind": "kill",
    "driver": "go",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_push.go",
        "old": "AND p.owner=operator_actions.owner AND p.phase='reserved' AND p.version=2",
        "new": "AND p.owner=operator_actions.owner AND p.version=2"
      }
    ],
    "proof": null
  },
  {
    "id": "rejection-cas-step-version",
    "package": "host/store",
    "test": "TestFailOperatorFinishPush",
    "subtest": "admitted",
    "selector": "^TestFailOperatorFinishPush$/^admitted$",
    "kind": "kill",
    "driver": "go",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_push.go",
        "old": "AND p.owner=operator_actions.owner AND p.phase='reserved' AND p.version=2",
        "new": "AND p.owner=operator_actions.owner AND p.phase='reserved'"
      }
    ],
    "proof": null
  },
  {
    "id": "rejection-cas-generation-write",
    "package": "host/store",
    "test": "TestFailOperatorFinishPush",
    "subtest": "",
    "selector": "^TestFailOperatorFinishPush$",
    "kind": "kill",
    "driver": "go",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_push.go",
        "old": "state='failed', owner=NULL, terminal_at=?, generation=generation+1",
        "new": "state='failed', owner=NULL, terminal_at=?, generation=generation"
      }
    ],
    "proof": null
  },
  {
    "id": "rejection-runner-typed-refusal-dropped",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "push/definitively-rejected",
    "selector": "^TestOperatorFinishRouteWorker$",
    "kind": "kill",
    "driver": "go",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_push.go",
        "old": "errors.Is(err, worktree.ErrPushRejected)",
        "new": "errors.Is(err, errOperatorFinishPushRejected)"
      }
    ],
    "proof": null
  },
  {
    "id": "rejection-runner-missing-proof-counts",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "push/race-rejected",
    "selector": "^TestOperatorFinishRouteWorker$",
    "kind": "kill",
    "driver": "go",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_push.go",
        "old": "errors.Is(err, worktree.ErrPushRejected)",
        "new": "err != nil"
      }
    ],
    "proof": null
  },
  {
    "id": "rejection-runner-ignores-cas-conflict",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "push/definitively-rejected/terminal-write-refused",
    "selector": "^TestOperatorFinishRouteWorker$",
    "kind": "kill",
    "driver": "go",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_push.go",
        "old": "if err != nil {\n\t\treturn errors.Join(errOperatorFinishPushUncertain, err)\n\t}\n\treturn errOperatorFinishPushRejected",
        "new": "if err != nil {\n\t\treturn errors.Join(errOperatorFinishPushRejected, err)\n\t}\n\treturn errOperatorFinishPushRejected"
      }
    ],
    "proof": null
  },
  {
    "id": "rejection-runner-stale-heartbeat",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "push/definitively-rejected/runner-replaced",
    "selector": "^TestOperatorFinishRouteWorker$",
    "kind": "kill",
    "driver": "go",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_push.go",
        "old": "if err := liveRunner(write, db, h); err != nil {\n\t\t\treturn err\n\t\t}\n\t\treturn db.FailOperatorFinishPush",
        "new": "if err := liveRunner(write, db, h); err != nil && errors.Is(err, store.ErrOperatorMissing) {\n\t\t\treturn err\n\t\t}\n\t\treturn db.FailOperatorFinishPush"
      }
    ],
    "proof": null
  },
  {
    "id": "rejection-remedy-dropped",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "push/definitively-rejected",
    "selector": "^TestOperatorFinishRouteWorker$",
    "kind": "kill",
    "driver": "go",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_runner.go",
        "old": "errOperatorFinishRemoteMoved, errOperatorFinishPushRejected, errOperatorFinishPushUncertain",
        "new": "errOperatorFinishRemoteMoved, errOperatorFinishPushUncertain"
      }
    ],
    "proof": null
  },
  {
    "id": "rejection-cli-failed-state-dropped",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "push/definitively-rejected",
    "selector": "^TestOperatorFinishRouteWorker$",
    "kind": "kill",
    "driver": "go",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_runner.go",
        "old": "(row.State == \"awaiting-pr-confirmation\" || row.State == \"failed\") && j.Push != \"\"",
        "new": "row.State == \"awaiting-pr-confirmation\" && j.Push != \"\""
      }
    ],
    "proof": null
  },
  {
    "id": "rejection-cli-projection-dropped",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "push/definitively-rejected",
    "selector": "^TestOperatorFinishRouteWorker$",
    "kind": "kill",
    "driver": "go",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_runner.go",
        "old": "j.PushStatus(row.V3ID, false, row.State == \"failed\")",
        "new": "j.PushStatus(row.V3ID, false, false)"
      }
    ],
    "proof": null
  },
  {
    "id": "rejection-card-failed-state-dropped",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "push/definitively-rejected",
    "selector": "^TestOperatorFinishRouteWorker$",
    "kind": "kill",
    "driver": "go",
    "outside": true,
    "edits": [
      {
        "path": "host/daemon/surface_operator_read.go",
        "old": "row.State == \"expired\" || row.State == \"succeeded\" || row.State == \"failed\"",
        "new": "row.State == \"expired\" || row.State == \"succeeded\""
      }
    ],
    "proof": null
  },
  {
    "id": "rejection-card-push-branch-dropped",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "push/definitively-rejected",
    "selector": "^TestOperatorFinishRouteWorker$",
    "kind": "kill",
    "driver": "go",
    "outside": true,
    "edits": [
      {
        "path": "host/daemon/surface_operator_read.go",
        "old": "(row.State == \"awaiting-pr-confirmation\" || row.State == \"failed\") && j.Push != \"\"",
        "new": "row.State == \"awaiting-pr-confirmation\" && j.Push != \"\""
      }
    ],
    "proof": null
  },
  {
    "id": "rejection-card-projection-dropped",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "push/definitively-rejected",
    "selector": "^TestOperatorFinishRouteWorker$",
    "kind": "kill",
    "driver": "go",
    "outside": true,
    "edits": [
      {
        "path": "host/daemon/surface_operator_read.go",
        "old": "j.PushStatus(row.V3ID, false, row.State == \"failed\")",
        "new": "j.PushStatus(row.V3ID, false, false)"
      }
    ],
    "proof": null
  },
  {
    "id": "rejection-go-status-lost",
    "package": "host/store",
    "test": "TestOperatorDerivationLaws",
    "subtest": "",
    "selector": "^TestOperatorDerivationLaws$",
    "kind": "kill",
    "driver": "go",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_push.go",
        "old": "if failed {",
        "new": "if failed && expired {"
      }
    ],
    "proof": null
  },
  {
    "id": "rejection-go-status-invented",
    "package": "host/store",
    "test": "TestOperatorDerivationLaws",
    "subtest": "",
    "selector": "^TestOperatorDerivationLaws$",
    "kind": "kill",
    "driver": "go",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_push.go",
        "old": "if failed {",
        "new": "if failed || !expired {"
      }
    ],
    "proof": null
  },
  {
    "id": "rejection-ail-status-lost",
    "package": "ailang",
    "test": "finishPushLine_test_9",
    "subtest": "",
    "selector": "^finishPushLine_test_9$",
    "kind": "kill",
    "driver": "ail",
    "outside": false,
    "edits": [
      {
        "path": "design_docs/sketches/operatoraction.ail",
        "old": "then if failed\n",
        "new": "then if failed && expired\n"
      }
    ],
    "proof": null
  },
  {
    "id": "rejection-ail-status-invented",
    "package": "ailang",
    "test": "finishPushLine_test_2",
    "subtest": "",
    "selector": "^finishPushLine_test_2$",
    "kind": "kill",
    "driver": "ail",
    "outside": false,
    "edits": [
      {
        "path": "design_docs/sketches/operatoraction.ail",
        "old": "then if failed\n",
        "new": "then if failed || !expired\n"
      }
    ],
    "proof": null
  },
  {
    "id": "rejection-ail-transition-missing",
    "package": "ailang",
    "test": "allowed_test_33",
    "subtest": "",
    "selector": "^allowed_test_33$",
    "kind": "kill",
    "driver": "ail",
    "outside": false,
    "edits": [
      {
        "path": "design_docs/sketches/operatoraction.ail",
        "old": "to == \"expired\" || to == \"succeeded\" || to == \"failed\"",
        "new": "to == \"expired\" || to == \"succeeded\""
      }
    ],
    "proof": null
  }
]
````

## 7. Executor and snapshot contract

The executor receives the two untracked plan files and the base SHA. Extract this one `bash apply` block verbatim and use `/bin/bash`. Each patch applies via `/usr/bin/patch -p1 -E`. The only checkout changes are those patches. Sanity tests run `fast`. The snapshots are cumulative with the repo-relative files, DELETED, STATUS and MANIFEST.sha256. Exec output goes under `$HOME/.ailang/state/world-iter464/exec-logs/`.

````bash apply
(
set -euo pipefail
export GIT_OPTIONAL_LOCKS=0
B=a103a9842835d80a4de80127f77a8b82d872fa66
WT=/Users/voightkampff/.ailang-slots/ailang-world/world/exec-1
STATE="$HOME/.ailang/state/world-iter464"
S="$STATE/plan-scratch"
PLAN="$WT/design_docs/planned/w-world-address-bar-verbs-v4s11g-sprint-plan.md"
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
TOOL_HOME="$HOME/.ailang/state/world-iter464/plan-scratch"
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
TOOL_HOME="$HOME/.ailang/state/world-iter464/plan-scratch"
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
# The whole TestOperatorFinishRouteWorker runs the inherited preparation, V3
# and push fixtures, including push/definitively-rejected and at-expiry.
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
SNAPSHOT_FILES M1 status=5 deleted=0 manifest=5
SNAPSHOT_OK M1
ROUND_TRIP_OK M1 diff-r=0
APPLY_OK M2
ACCEPT_OK M2 fast
SNAPSHOT_FILES M2 status=17 deleted=0 manifest=17
SNAPSHOT_OK M2
ROUND_TRIP_OK M2 diff-r=0
FINAL_APPLY_RC 0
````

## 8. S11h — the remainder

| Priority | Measured surface and prerequisite |
|---|---|
| 6. Successor finish (S11g M3 carried) | 9-line empty-path gate in `cmd/ailang-worldd/operator_finish_manifest.go:27–35`, 41 lines for all of `frozen` at :27–67, 91 lines of local prep in `operator_finish_local.go:79–169`, 75 lines of resumed/fresh claim handling in `operator_finish_runner.go:241–315`, 31 lines of fresh V3 freeze at `operator_finish_card.go:171–201`. These are measured seams. A clean worktree has an empty diff against HEAD (:202–209 of `operator_finish_tree.go`). A successor needs exact retained HEAD and durable checks bound to a new action and fresh card, with no second check or commit and no reuse of prior authority. A complete stage, branch proof and added cmd race budget were not established in S11g. No S11g M3 diff is credited. |
| 7. Second runner process | 24-line current in-process lock witness at `cmd/ailang-worldd/operator_service_test.go:401–424`. Measure kernel exclusion across separate actual processes with fixture state. |
| N3 | Three-line exact-title fence at `cmd/ailang-worldd/operator_finish_readback.go:125–127`. Isolate from the exact HEAD guard at :121–124 with a measured double. |
| Start-to-PR Chrome | Lost reply, reconnect and exact PR URL. Three paired base/stage readings under controlled outside execution. |
| Judge-456 | Attribute first-bar-entry timing and diagnostics against the existing :98–123 wait, correct the “moved unchanged” comment at `operator_finish_route_test.go:34–36`, add decided-but-unread Chrome, and measure the `j-app-live-noconnected` double before claiming equivalence. |

## Appendix P. Compiled patches

Generate the unified diffs after formatting, compile and vet. M2 is incremental over M1. The verbatim archive rehearsal compares each cumulative tree with its vetted scratch stage.

### M1 — Judge-463 behavioural guards

````diff M1
--- a/cmd/ailang-worldd/operator_finish_push_test.go
+++ b/cmd/ailang-worldd/operator_finish_push_test.go
@@ -49,6 +49,7 @@
 	}
 	branch := p.start.Branch
 	pushLog := filepath.Join(f.home, "git-push-log")
+	readWitness := filepath.Join(f.home, "git-expiry-read")
 	witness := filepath.Join(f.home, "push-lock-witness")
 	binary, err := os.Executable()
 	if err != nil {
@@ -63,6 +64,7 @@
 	writeFinishTestTool(t, &f.c, f.c.ToolDirs[0], "git", "for arg; do case \"$arg\" in fetch|clone|pull|send-pack|fetch-pack|receive-pack|upload-pack|remote|submodule) touch "+shellQuote(p.trace)+"; exit 96;; esac; done\n"+
 		"case \" $* \" in *' ls-remote --symref '*) exec "+shellQuote(repo.git)+" --git-dir=/dev/null ls-remote --symref -- "+shellQuote(p.bare)+" HEAD;;\n"+
 		"*' ls-remote --heads '*|*' push '*)\n"+
+		"  case \" $* \" in *' ls-remote --heads '*) if [ -e "+shellQuote(readWitness+".enabled")+" ]; then printf '%s\\n' \"$*\" >> "+shellQuote(readWitness)+"; fi;; esac\n"+
 		"  case \" $* \" in *' push '*) printf '%s\\n' \"$*\" >> "+shellQuote(pushLog)+"; if [ -e "+shellQuote(witness+".enabled")+" ]; then "+checkLock+" fi; if [ -e "+shellQuote(race)+" ]; then "+shellQuote(repo.git)+" --git-dir="+shellQuote(p.bare)+" update-ref refs/heads/"+branch+" "+other+"; fi;; esac\n"+
 		"  n=$#; for a; do [ \"$a\" = "+shellQuote(fixtureFinishRemote)+" ] && a="+shellQuote(p.bare)+"; set -- \"$@\" \"$a\"; done; shift \"$n\"; exec "+shellQuote(repo.git)+" \"$@\";;\n"+
 		"esac\n"+
@@ -190,7 +192,17 @@
 	// A crash after the write-ahead record and before the push left: no proof, never dispatched again.
 	t.Run("push/dispatched-unproven", func(t *testing.T) {
 		defer fresh()()
-		defer dispatched()()
+		cas := operatorPreparationCAS(awaiting)
+		admitted, err := f.db.ReadOperatorFinishJournal(ctx, cas)
+		if err != nil {
+			t.Fatal(err)
+		}
+		if err := runnerWrite(f.c.Credentials, func(db *store.Credentials) error {
+			return db.BeginOperatorFinishPush(ctx, cas, awaiting.Owner, card, admitted.Push, f.now)
+		}); err != nil {
+			t.Fatal(err)
+		}
+		defer p.exec(t, "UPDATE operator_action_steps SET version=1 WHERE kind='push' AND action_id=?", row.ID)
 		wt := f.path()
 		admin := presetGit(t, repo, "-C", wt, "rev-parse", "--absolute-git-dir")
 		files := []string{f.c.World, f.creds, filepath.Join(wt, ".git"), filepath.Join(admin, "HEAD"),
@@ -217,6 +229,23 @@
 		if got := reason(); got != cardUnproven {
 			t.Fatalf("action status after the dispatched push expired: got %q", got)
 		}
+		t.Run("at-expiry", func(t *testing.T) {
+			seedStartFixtureFile(t, readWitness+".enabled", nil)
+			defer os.Remove(readWitness + ".enabled")
+			assertRefusal(t, "dispatched-at-expiry", errOperatorFinishPushUncertain, cardUnproven, turn)
+			var afterOut, afterErr syncBuffer
+			if rc := runServiceRunner(cmd[3:], &afterOut, &afterErr, f.env); rc != exitOK ||
+				afterOut.String() != out.String() || afterErr.String() != "" {
+				t.Fatalf("expiry changed the dispatched status: rc=%d %q %q", rc, &afterOut, &afterErr)
+			}
+			if finishRecordFixtureFiles(t, files...) != before || *p.recordPosts != posts {
+				t.Fatal("expiry reconciliation changed the worktree, stores or POST count")
+			}
+			read := string(readStartFixtureFile(t, readWitness))
+			if strings.Count(read, "\n") != 1 || !strings.HasSuffix(read, " ls-remote --heads -- "+fixtureFinishRemote+" refs/heads/"+branch+"\n") {
+				t.Fatalf("want one exact read-only remote reconciliation, got %q", read)
+			}
+		})
 		afterExpiry()
 		assertRefusal(t, "dispatched-unproven", errOperatorFinishPushUncertain, cardUnproven, turn)
 		if finishRecordFixtureFiles(t, files...) != before || *p.recordPosts != posts {
--- a/design_docs/sketches/operatoraction.ail
+++ b/design_docs/sketches/operatoraction.ail
@@ -358,7 +358,11 @@
   (("abc", "vr-1", "", 0, true),
    "local commit abc retained; PR confirmation vr-1 expired before the push was admitted; the commit stays local and unpushed, and the World app does not offer a fresh finish review for a committed worktree yet"),
   (("abc", "vr-1", "reserved", 2, true),
-   "local commit abc retained; PR confirmation vr-1 verified; push dispatched; outcome unproven, checking the remote without another push")
+   "local commit abc retained; PR confirmation vr-1 verified; push dispatched; outcome unproven, checking the remote without another push"),
+  (("abc", "vr-1", "observed", 1, true),
+   "local commit abc retained; PR confirmation vr-1 expired before the push was admitted; the commit stays local and unpushed, and the World app does not offer a fresh finish review for a committed worktree yet"),
+  (("abc", "vr-1", "reserved", 3, true),
+   "local commit abc retained; PR confirmation vr-1 expired before the push was admitted; the commit stays local and unpushed, and the World app does not offer a fresh finish review for a committed worktree yet")
 ]
 {
   let line = "local commit ${sha} retained; PR confirmation ${request} "
--- a/host/store/operator_finish_admitted_expiry_test.go
+++ b/host/store/operator_finish_admitted_expiry_test.go
@@ -30,23 +30,33 @@
 	}
 	cas.Generation++
 	vrPut(t, c, card.Row("w1"), card.CreatedAt)
-	digest, _ := hex.DecodeString(card.Digest)
-	challenge, _ := hex.DecodeString(card.Challenge)
-	msg, err := approval.VerbMessage([32]byte(digest), [32]byte(challenge), card.ExpiresAt)
+	by := use.Format + ":" + use.Name
+	decision := approveExpiryVerb(t, c, card.Row("w1"))
+	if err := c.ReserveOperatorFinishPush(ctx, cas, owner, card, by, decision, card.CreatedAt+20); err != nil {
+		t.Fatal(err)
+	}
+	cas.Generation++
+	return c, cas, card, card.Request + "@" + decision
+}
+
+func approveExpiryVerb(t *testing.T, c *Credentials, row VerbRequestRow) string {
+	t.Helper()
+	ctx := testCtx(t)
+	signer := approvaltest.NewSigner(93)
+	use := ApproverUse{Name: "expiry-fixture", Format: "ssh", PublicKey: signer.PublicKey().Blob}
+	digest, _ := hex.DecodeString(row.Digest)
+	challenge, _ := hex.DecodeString(row.Challenge)
+	msg, err := approval.VerbMessage([32]byte(digest), [32]byte(challenge), row.ExpiresAt)
 	if err != nil {
 		t.Fatal(err)
 	}
 	artifact := signer.Sign(approval.VerbNamespace, msg)
 	decision := hashref.SumSHA256(artifact).String()
 	by := use.Format + ":" + use.Name
-	if err := c.ConsumeVerbRequest(ctx, card.Request, card.Digest, use, by, artifact, decision, card.CreatedAt+10); err != nil {
+	if err := c.ConsumeVerbRequest(ctx, row.RequestID, row.Digest, use, by, artifact, decision, row.CreatedAt+10); err != nil {
 		t.Fatal(err)
 	}
-	if err := c.ReserveOperatorFinishPush(ctx, cas, owner, card, by, decision, card.CreatedAt+20); err != nil {
-		t.Fatal(err)
-	}
-	cas.Generation++
-	return c, cas, card, card.Request + "@" + decision
+	return decision
 }
 
 func TestOperatorFinishAdmittedExpiry(t *testing.T) {
@@ -93,6 +103,20 @@
 			t.Fatalf("expiry lost durable evidence: %+v %v %v", after, err, journalErr)
 		}
 	})
+	t.Run("approved-unlinked-request", func(t *testing.T) {
+		c, cas, card, push := admittedExpiryFixture(t)
+		other := vrRow(t, 2, "w1", card.CreatedAt)
+		vrPut(t, c, other, other.CreatedAt)
+		decision := approveExpiryVerb(t, c, other)
+		operatorExec(t, c, "UPDATE operator_action_steps SET identity=? WHERE kind='push' AND identity=?", other.RequestID+"@"+decision, push)
+		before := cleanupStoreEvidence(t, c)
+		if row, err := c.NextOperatorFinishCard(ctx, card.ExpiresAt); !errors.Is(err, ErrOperatorMissing) || row.ID != "" || cleanupStoreEvidence(t, c) != before {
+			t.Fatalf("expiry selected the push of an unlinked approval: %q, %v", row.ID, err)
+		}
+		if err := c.ExpireOperatorFinishCard(ctx, cas, "runner", card, card.ExpiresAt); !errors.Is(err, ErrOperatorConflict) || cleanupStoreEvidence(t, c) != before {
+			t.Fatalf("expiry crossed the unlinked approval: %v", err)
+		}
+	})
 	for _, tc := range []struct{ name, edit string }{
 		{"wrong-owner", "UPDATE operator_action_steps SET owner='other' WHERE kind='push'"},
 		{"wrong-identity", "UPDATE operator_action_steps SET identity=identity||'-other' WHERE kind='push'"},
--- a/host/store/operator_finish_cleanup_test.go
+++ b/host/store/operator_finish_cleanup_test.go
@@ -93,6 +93,27 @@
 			t.Fatalf("cleanup selected a non-v3 record: %q, %v", row.ID, err)
 		}
 	})
+	const editOwner = "UPDATE operator_action_steps SET owner=? WHERE kind=? AND identity=?"
+	const editPhase = "UPDATE operator_action_steps SET phase=?,receipt=? WHERE kind=? AND identity=?"
+	t.Run("next-record-owner", func(t *testing.T) {
+		operatorExec(t, c, editOwner, "other-runner", "record", key.Identity)
+		defer operatorExec(t, c, editOwner, key.Owner, "record", key.Identity)
+		before := cleanupStoreEvidence(t, c)
+		row, err := c.NextOperatorFinishCleanup(ctx)
+		if !errors.Is(err, ErrOperatorMissing) || row.ID != "" || cleanupStoreEvidence(t, c) != before {
+			t.Fatalf("cleanup selected a foreign record: %q, %v", row.ID, err)
+		}
+	})
+	t.Run("reserve-record-owner", func(t *testing.T) {
+		operatorExec(t, c, editOwner, "other-runner", "record", key.Identity)
+		defer operatorExec(t, c, editOwner, key.Owner, "record", key.Identity)
+		refuseExact(t, func() error { return c.ReserveOperatorFinishCleanup(ctx, key, step.Receipt, target, now) })
+	})
+	t.Run("reserve-record-phase", func(t *testing.T) {
+		operatorExec(t, c, editPhase, "reserved", nil, "record", key.Identity)
+		defer operatorExec(t, c, editPhase, "observed", step.Receipt, "record", key.Identity)
+		refuseExact(t, func() error { return c.ReserveOperatorFinishCleanup(ctx, key, step.Receipt, target, now) })
+	})
 	t.Run("reserve-wrong-action-digest", func(t *testing.T) {
 		wrong := key
 		wrong.Action.Digest[0] ^= 1
@@ -126,6 +147,11 @@
 		padded := append(append([]byte(nil), pinned.Receipt...), '\n')
 		refuse(t, func() error { return c.AdvanceOperatorFinishCleanup(ctx, key, step.Receipt, padded, "detach", 1) })
 	})
+	t.Run("advance-targets-owner", func(t *testing.T) {
+		operatorExec(t, c, editOwner, "other-runner", "cleanup", cas.ID+":targets")
+		defer operatorExec(t, c, editOwner, key.Owner, "cleanup", cas.ID+":targets")
+		refuseExact(t, func() error { return advance("detach", 1) })
+	})
 	t.Run("advance-targets-version", func(t *testing.T) {
 		const q = "UPDATE operator_action_steps SET version=? WHERE kind='cleanup' AND identity=?"
 		operatorExec(t, c, q, 2, cas.ID+":targets")
@@ -140,6 +166,11 @@
 	t.Run("premature-success", func(t *testing.T) { refuse(t, complete) })
 	padded := append(append([]byte(nil), pinned.Receipt...), '\n')
 	const editCleanupReceipt = "UPDATE operator_action_steps SET receipt=? WHERE kind='cleanup' AND identity=?"
+	t.Run("advance-detach-phase", func(t *testing.T) {
+		operatorExec(t, c, editPhase, "reserved", nil, "cleanup", cas.ID+":detach")
+		defer operatorExec(t, c, editPhase, "observed", pinned.Receipt, "cleanup", cas.ID+":detach")
+		refuseExact(t, func() error { return advance("revoke", 1) })
+	})
 	t.Run("advance-detach-receipt", func(t *testing.T) {
 		operatorExec(t, c, editCleanupReceipt, padded, cas.ID+":detach")
 		defer operatorExec(t, c, editCleanupReceipt, pinned.Receipt, cas.ID+":detach")
@@ -161,6 +192,21 @@
 		defer operatorExec(t, c, "UPDATE operator_actions SET state='awaiting-pr-confirmation' WHERE id=?", cas.ID)
 		refuseExact(t, complete)
 	})
+	t.Run("complete-step-owner", func(t *testing.T) {
+		operatorExec(t, c, editOwner, "other-runner", "cleanup", cas.ID+":revoke")
+		defer operatorExec(t, c, editOwner, key.Owner, "cleanup", cas.ID+":revoke")
+		refuseExact(t, complete)
+	})
+	t.Run("complete-record-owner", func(t *testing.T) {
+		operatorExec(t, c, editOwner, "other-runner", "record", key.Identity)
+		defer operatorExec(t, c, editOwner, key.Owner, "record", key.Identity)
+		refuseExact(t, complete)
+	})
+	t.Run("complete-record-phase", func(t *testing.T) {
+		operatorExec(t, c, editPhase, "reserved", nil, "record", key.Identity)
+		defer operatorExec(t, c, editPhase, "observed", step.Receipt, "record", key.Identity)
+		refuseExact(t, complete)
+	})
 	t.Run("complete-step-receipt", func(t *testing.T) {
 		operatorExec(t, c, editCleanupReceipt, padded, cas.ID+":revoke")
 		defer operatorExec(t, c, editCleanupReceipt, pinned.Receipt, cas.ID+":revoke")
--- a/scripts/verify_ail.sh
+++ b/scripts/verify_ail.sh
@@ -628,7 +628,7 @@
     "countAllowed": 3,
     # row 275 follow-up B: the operator derivations
     "runnerAvailable": 11, "launchProcessStatus": 7, "startReviewFound": 6, "finishReviewFound": 7,
-    "finishPushLine": 6, "finishRemoteLine": 9, "finishPRNumber": 12, "mintResolution": 3, "startActionShape": 2,
+    "finishPushLine": 8, "finishRemoteLine": 9, "finishPRNumber": 12, "mintResolution": 3, "startActionShape": 2,
     "finishActionShape": 2,
 }
 required = {"%s_test_%d" % (f, i) for f, n in OPERATORACTION_TESTS.items() for i in range(1, n + 1)}
````

### M2 — Definitive push rejection

````diff M2
--- a/cmd/ailang-worldd/operator_finish_push.go
+++ b/cmd/ailang-worldd/operator_finish_push.go
@@ -23,6 +23,8 @@
 
 var errOperatorFinishRemoteMoved = errors.New("the approved branch already exists on the remote at another commit; the local commit is retained and nothing was pushed")
 
+var errOperatorFinishPushRejected = errors.New("git rejected the push; the local commit is retained and the runner stopped before opening a pull request")
+
 var errOperatorFinishPushUncertain = errors.New("the push was dispatched and its outcome is not proven; the local commit is retained and the runner never pushes it again")
 
 // finishTurn is one runner finish turn: local work, the card and its read-back (consumeFinish),
@@ -131,13 +133,33 @@
 	}
 	key.Version = store.OperatorFinishPushDispatched
 	if before != card.SHA {
-		if err := worktree.PushIsolated(ctx, auth.Git, config, env, g.dir, m.Remote.URL, card.SHA, branch); err != nil {
+		err := worktree.PushIsolated(ctx, auth.Git, config, env, g.dir, m.Remote.URL, card.SHA, branch)
+		if errors.Is(err, worktree.ErrPushRejected) {
+			return e.failFinishPush(c, h, key, src.clock())
+		}
+		if err != nil {
 			return errors.Join(errOperatorFinishPushUncertain, err)
 		}
 	}
 	return e.observeFinishPush(c, h, key, m.Remote.URL, branch, card.SHA, before)
 }
 
+// failFinishPush writes only the terminal decision after the one dispatch.
+func (e serviceEnv) failFinishPush(c runnerConfig, h store.OperatorHeartbeat, key store.OperatorStepKey, now int64) error {
+	err := runnerWrite(c.Credentials, func(db *store.Credentials) error {
+		write, cancel := e.operatorContext(time.Second)
+		defer cancel()
+		if err := liveRunner(write, db, h); err != nil {
+			return err
+		}
+		return db.FailOperatorFinishPush(write, key, now)
+	})
+	if err != nil {
+		return errors.Join(errOperatorFinishPushUncertain, err)
+	}
+	return errOperatorFinishPushRejected
+}
+
 // readFinishRemoteRef reads one exact ref under the runner's pinned Git boundary.
 func readFinishRemoteRef(ctx context.Context, g operatorFinishGit, config, env []string, remote, branch string) (string, error) {
 	read, err := g.git(ctx, nil, env, append(config, "ls-remote", "--heads", "--", remote, "refs/heads/"+branch)...)
--- a/cmd/ailang-worldd/operator_finish_push_test.go
+++ b/cmd/ailang-worldd/operator_finish_push_test.go
@@ -13,6 +13,7 @@
 	"fmt"
 	"os"
 	"path/filepath"
+	"reflect"
 	"strings"
 	"syscall"
 	"testing"
@@ -273,7 +274,110 @@
 		p.exec(t, "UPDATE operator_action_steps SET version=1 WHERE kind='push'")
 		if err := os.Remove(pushLog); err != nil || p.cardRows(t) != rows {
 			t.Fatal(err)
+		}
+	})
+	t.Run("push/definitively-rejected", func(t *testing.T) {
+		defer fresh()()
+		hook := filepath.Join(p.bare, "hooks", "pre-receive")
+		if err := os.MkdirAll(filepath.Dir(hook), 0700); err != nil {
+			t.Fatal(err)
+		}
+		if err := os.WriteFile(hook, []byte("#!/bin/sh\nexit 1\n"), 0700); err != nil {
+			t.Fatal(err)
+		}
+		defer os.Remove(hook)
+		restorePush := func() {
+			p.exec(t, "UPDATE operator_action_steps SET version=1 WHERE kind='push' AND action_id=?", row.ID)
+			if err := os.Remove(pushLog); err != nil {
+				t.Fatal(err)
+			}
+		}
+		wt := f.path()
+		admin := presetGit(t, repo, "-C", wt, "rev-parse", "--absolute-git-dir")
+		files := []string{f.c.World, filepath.Join(wt, ".git"), filepath.Join(admin, "HEAD"),
+			filepath.Join(admin, "index"), filepath.Join(admin, "gitdir"), filepath.Join(admin, "commondir"),
+			filepath.Join(f.home, "gh-call-log")}
+		t.Run("terminal-write-refused", func(t *testing.T) {
+			p.exec(t, `CREATE TRIGGER fixture_fail_push BEFORE UPDATE OF state ON operator_actions
+				WHEN new.state='failed' BEGIN SELECT RAISE(IGNORE); END;`)
+			defer p.exec(t, "DROP TRIGGER fixture_fail_push")
+			before, rows, remote, posts := finishRecordFixtureFiles(t, files...), p.cardRows(t), refs(), *p.recordPosts
+			err := turn()
+			if !errors.Is(err, errOperatorFinishPushUncertain) || !errors.Is(err, store.ErrOperatorConflict) ||
+				finishRefusal(err) != errOperatorFinishPushUncertain.Error() || reason() != cardUnproven ||
+				p.cardRows(t) != strings.Replace(rows, "reserved1", "reserved2", 1) ||
+				refs() != remote || strings.Count(pushes(), "\n") != 1 ||
+				finishRecordFixtureFiles(t, files...) != before || *p.recordPosts != posts {
+				t.Fatalf("refused terminal CAS: %v, refs %q, pushes %q", err, refs(), pushes())
+			}
+			assertRefusal(t, "terminal CAS refused", errOperatorFinishPushUncertain, cardUnproven, turn)
+			restorePush()
+		})
+		t.Run("runner-replaced", func(t *testing.T) {
+			p.exec(t, `CREATE TRIGGER fixture_replace_heartbeat AFTER UPDATE OF version ON operator_action_steps
+				WHEN new.kind='push' AND new.version=2 BEGIN UPDATE operator_runner_state SET owner='other-runner'; END;`)
+			defer p.exec(t, "DROP TRIGGER fixture_replace_heartbeat")
+			defer p.exec(t, "UPDATE operator_runner_state SET owner=?", f.h.Owner.Nonce)
+			before, rows, remote, posts := finishRecordFixtureFiles(t, files...), p.cardRows(t), refs(), *p.recordPosts
+			err := turn()
+			if !errors.Is(err, errOperatorFinishPushUncertain) || !errors.Is(err, store.ErrOperatorRunner) ||
+				finishRefusal(err) != errOperatorFinishPushUncertain.Error() || reason() != cardUnproven ||
+				p.cardRows(t) != strings.Replace(rows, "reserved1", "reserved2", 1) ||
+				refs() != remote || strings.Count(pushes(), "\n") != 1 ||
+				finishRecordFixtureFiles(t, files...) != before || *p.recordPosts != posts {
+				t.Fatalf("replaced runner wrote a terminal decision: %v", err)
+			}
+			assertRefusal(t, "runner replaced", errOperatorFinishPushUncertain, cardUnproven, turn)
+			restorePush()
+		})
+		before, remote, posts := finishRecordFixtureFiles(t, files...), refs(), *p.recordPosts
+		rows := p.cardRows(t)
+		err := turn()
+		got, actionErr := f.db.OperatorAction(ctx, row.ID, f.now)
+		want := awaiting
+		want.State, want.Owner, want.TerminalAt, want.Generation = "failed", "", f.now, awaiting.Generation+1
+		_, steps, _ := strings.Cut(rows, "|")
+		_, kept, _ := strings.Cut(p.cardRows(t), "|")
+		if !errors.Is(err, errOperatorFinishPushRejected) || finishRefusal(err) != errOperatorFinishPushRejected.Error() ||
+			actionErr != nil || !reflect.DeepEqual(got, want) || kept != strings.Replace(steps, "reserved1", "reserved2", 1) ||
+			refs() != remote || strings.Count(pushes(), "\n") != 1 ||
+			finishRecordFixtureFiles(t, files...) != before || *p.recordPosts != posts {
+			t.Fatalf("real hook refusal: %v, action %s/%d (%v), refs %q, pushes %q", err, got.State, got.Generation, actionErr, refs(), pushes())
 		}
+
+		const command = "ailang-worldd service runner finish-status ACTION-ID"
+		line := "local commit " + card.SHA + " retained; PR confirmation " + card.Request + " verified; push rejected; the runner stopped before opening a pull request"
+		docs := readStartFixtureFile(t, "../../docs/QUICKSTART.md")
+		_, example, marked := strings.Cut(string(docs), "<!-- operator-finish-push-rejected-fixture -->\n```sh\n")
+		printedCommand, example, separated := strings.Cut(example, "\n```\n\n```text\n")
+		example, _, closed := strings.Cut(example, "\n```")
+		printed := strings.NewReplacer("COMMIT-SHA", card.SHA, "REQUEST-ID", card.Request).Replace(example)
+		if !marked || !separated || !closed || printedCommand != command || printed != line {
+			t.Fatalf("QUICKSTART changed the rejected push walkthrough: %q %q", printedCommand, example)
+		}
+		cmd := strings.Fields(strings.ReplaceAll(printedCommand, "ACTION-ID", row.ID))
+		var out, errOut syncBuffer
+		if rc := runServiceRunner(cmd[3:], &out, &errOut, f.env); rc != exitOK || errOut.String() != "" ||
+			!strings.Contains(out.String(), "finish action "+row.ID+" failed\n") ||
+			!strings.Contains(out.String(), "\n"+line+"\n") {
+			t.Fatalf("finish-status lost the rejected push: rc=%d %q %q", rc, &out, &errOut)
+		}
+		path := "/surface/operator-actions/" + row.ID
+		var status struct{ State, Reason, PRHref, ConfirmHref, LocalCommit string }
+		p.request("GET", path+"/status.json", nil, &status)
+		if status.State != "failed" || status.Reason != "L"+line[1:] || status.LocalCommit != card.SHA ||
+			status.PRHref != "" || status.ConfirmHref != "" || !strings.Contains(p.request("GET", path, nil, nil), "L"+line[1:]) {
+			t.Fatalf("card lost rejection or offered an effect: %+v", status)
+		}
+		defer at(card.ExpiresAt)()
+		assertRefusal(t, "already rejected", store.ErrOperatorMissing, "L"+line[1:], turn)
+		if finishRecordFixtureFiles(t, files...) != before || *p.recordPosts != posts {
+			t.Fatal("the rejected push retried local or remote work")
+		}
+
+		p.exec(t, "UPDATE operator_actions SET state=?,owner=?,terminal_at=NULL,generation=? WHERE id=?",
+			awaiting.State, awaiting.Owner, awaiting.Generation, row.ID)
+		restorePush()
 	})
 	t.Run("push/lost-response-reconciled", func(t *testing.T) {
 		defer fresh()()
--- a/cmd/ailang-worldd/operator_finish_runner.go
+++ b/cmd/ailang-worldd/operator_finish_runner.go
@@ -396,15 +396,15 @@
 		}
 	}
 	if j.Commit.State == store.OperatorLocalCommitDone && expired {
-		fmt.Fprintln(out, j.PushStatus(row.V3ID, true))
+		fmt.Fprintln(out, j.PushStatus(row.V3ID, true, false))
 	} else if j.Commit.State == store.OperatorLocalCommitDone && (row.State == "awaiting-pr-confirmation" || row.State == "succeeded") && j.PushPhase == "observed" {
 		href := ""
 		if repo, err := finishRepository(j.Pushed.Remote); err == nil {
 			href = j.PR.Href(repo)
 		}
 		fmt.Fprintln(out, j.RemoteStatus(row.V3ID, href, now, expiresAt, row.State == "succeeded"))
-	} else if j.Commit.State == store.OperatorLocalCommitDone && row.State == "awaiting-pr-confirmation" && j.Push != "" {
-		fmt.Fprintln(out, j.PushStatus(row.V3ID, false))
+	} else if j.Commit.State == store.OperatorLocalCommitDone && (row.State == "awaiting-pr-confirmation" || row.State == "failed") && j.Push != "" {
+		fmt.Fprintln(out, j.PushStatus(row.V3ID, false, row.State == "failed"))
 	} else if j.Commit.State == store.OperatorLocalCommitDone && row.State == "awaiting-pr-confirmation" {
 		fmt.Fprintln(out, "local commit", j.Commit.SHA, "retained; PR confirmation", row.V3ID, "issued at /surface/confirm/"+row.V3ID+"; the runner reads it back after a key confirms it")
 	} else if j.Commit.State == store.OperatorLocalCommitDone {
--- a/cmd/ailang-worldd/operator_runner.go
+++ b/cmd/ailang-worldd/operator_runner.go
@@ -185,7 +185,7 @@
 }
 
 func finishRefusal(err error) string {
-	for _, class := range []error{errOperatorFinishPRUncertain, errOperatorFinishLabelUncertain, errOperatorFinishRemoteMoved, errOperatorFinishPushUncertain, errOperatorFinishPreDispatch, errOperatorFinishApproval, errOperatorFinishReview, errOperatorFinishEligibility, errOperatorFinishTerminal,
+	for _, class := range []error{errOperatorFinishPRUncertain, errOperatorFinishLabelUncertain, errOperatorFinishRemoteMoved, errOperatorFinishPushRejected, errOperatorFinishPushUncertain, errOperatorFinishPreDispatch, errOperatorFinishApproval, errOperatorFinishReview, errOperatorFinishEligibility, errOperatorFinishTerminal,
 		errOperatorFinishFence, errOperatorFinishCheck, errOperatorFinishUncertain, errOperatorCommitFailed} {
 		if errors.Is(err, class) {
 			return class.Error()
--- a/design_docs/sketches/operatoraction.ail
+++ b/design_docs/sketches/operatoraction.ail
@@ -197,6 +197,7 @@
   (("start", "expired", "requested"), false),
   (("finish", "claimed", "running"), false),
   (("finish", "awaiting-pr-confirmation", "succeeded"), true),
+  (("finish", "awaiting-pr-confirmation", "failed"), true),
   (("finish", "running", "succeeded"), false),
   (("launch", "requested", "confirmed"), false)
 ]
@@ -209,7 +210,7 @@
   (from == "running" && start && (to == "succeeded" || to == "failed" || to == "uncertain")) ||
   (from == "uncertain" && start && to == "failed") ||
   (finish && (from == "claimed" || from == "running") && to == "awaiting-pr-confirmation") ||
-  (finish && from == "awaiting-pr-confirmation" && (to == "expired" || to == "succeeded"))
+  (finish && from == "awaiting-pr-confirmation" && (to == "expired" || to == "succeeded" || to == "failed"))
 }
 
 -- One refusal per illegal transition, "" when the law allows it.
@@ -224,6 +225,7 @@
   (("start", "claimed", "requested"), "requested-is-initial"),
   (("start", "running", "awaiting-pr-confirmation"), "finish-only"),
   (("start", "requested", "claimed"), "approval-required"),
+  (("finish", "awaiting-pr-confirmation", "failed"), ""),
   (("finish", "claimed", "running"), "illegal"),
   (("start", "running", "confirmed"), "illegal")
 ]
@@ -249,7 +251,7 @@
 export func countAllowed(kind: string) -> int ! {}
 tests [
   ("start", 13),
-  ("finish", 10),
+  ("finish", 11),
   ("launch", 0)
 ]
 {
@@ -345,29 +347,33 @@
 }
 
 -- OperatorFinishJournal.PushStatus: retained commit before observation or at card expiry.
-export func finishPushLine(sha: string, request: string, phase: string, version: int, expired: bool) -> string ! {}
+export func finishPushLine(sha: string, request: string, phase: string, version: int, expired: bool, failed: bool) -> string ! {}
 tests [
-  (("abc", "vr-1", "reserved", 1, false),
+  (("abc", "vr-1", "reserved", 1, false, false),
    "local commit abc retained; PR confirmation vr-1 verified; the push is admitted until the card expires"),
-  (("abc", "vr-1", "reserved", 2, false),
+  (("abc", "vr-1", "reserved", 2, false, false),
    "local commit abc retained; PR confirmation vr-1 verified; push dispatched; outcome unproven, checking the remote without another push"),
-  (("abc", "vr-1", "observed", 2, false),
+  (("abc", "vr-1", "observed", 2, false, false),
    "local commit abc retained; PR confirmation vr-1 verified; the push is admitted until the card expires"),
-  (("abc", "vr-1", "reserved", 1, true),
+  (("abc", "vr-1", "reserved", 1, true, false),
    "local commit abc retained; PR confirmation vr-1 expired after the push was admitted; no push was dispatched and the commit stays local"),
-  (("abc", "vr-1", "", 0, true),
-   "local commit abc retained; PR confirmation vr-1 expired before the push was admitted; the commit stays local and unpushed, and the World app does not offer a fresh finish review for a committed worktree yet"),
-  (("abc", "vr-1", "reserved", 2, true),
+  (("abc", "vr-1", "", 0, true, false),
+   "local commit abc retained; PR confirmation vr-1 expired before the push was admitted; the commit stays local and unpushed, and the World app does not offer a fresh finish review for a committed worktree yet"),
+  (("abc", "vr-1", "reserved", 2, true, false),
    "local commit abc retained; PR confirmation vr-1 verified; push dispatched; outcome unproven, checking the remote without another push"),
-  (("abc", "vr-1", "observed", 1, true),
+  (("abc", "vr-1", "observed", 1, true, false),
    "local commit abc retained; PR confirmation vr-1 expired before the push was admitted; the commit stays local and unpushed, and the World app does not offer a fresh finish review for a committed worktree yet"),
-  (("abc", "vr-1", "reserved", 3, true),
-   "local commit abc retained; PR confirmation vr-1 expired before the push was admitted; the commit stays local and unpushed, and the World app does not offer a fresh finish review for a committed worktree yet")
+  (("abc", "vr-1", "reserved", 3, true, false),
+   "local commit abc retained; PR confirmation vr-1 expired before the push was admitted; the commit stays local and unpushed, and the World app does not offer a fresh finish review for a committed worktree yet"),
+  (("abc", "vr-1", "reserved", 2, false, true),
+   "local commit abc retained; PR confirmation vr-1 verified; push rejected; the runner stopped before opening a pull request")
 ]
 {
   let line = "local commit ${sha} retained; PR confirmation ${request} "
   if phase == "reserved" && version == 2
-  then "${line}verified; push dispatched; outcome unproven, checking the remote without another push"
+  then if failed
+       then "${line}verified; push rejected; the runner stopped before opening a pull request"
+       else "${line}verified; push dispatched; outcome unproven, checking the remote without another push"
   else if expired
   then if phase == "reserved" && version == 1
        then "${line}expired after the push was admitted; no push was dispatched and the commit stays local"
--- a/docs/QUICKSTART.md
+++ b/docs/QUICKSTART.md
@@ -2265,7 +2265,20 @@
 ```text
 local commit COMMIT-SHA retained; PR confirmation REQUEST-ID verified; push dispatched; outcome unproven, checking the remote without another push
 ```
+
+When Git confirms it refused the push, the runner marks the action `failed`.
+The commit and its review evidence stay local. The runner stops before opening
+a pull request. Run this command or reload the action card.
 
+<!-- operator-finish-push-rejected-fixture -->
+```sh
+ailang-worldd service runner finish-status ACTION-ID
+```
+
+```text
+local commit COMMIT-SHA retained; PR confirmation REQUEST-ID verified; push rejected; the runner stopped before opening a pull request
+```
+
 If the card expires after the runner admits the push but before dispatch, the
 runner marks the action `expired`. The admitted reservation and card remain in
 the journal. The commit stays local. Run this command or reload the action card.
--- a/host/daemon/surface_operator_read.go
+++ b/host/daemon/surface_operator_read.go
@@ -129,7 +129,7 @@
 		}
 	}
 	// S10d (judge-454 N1): an expired linked card keeps its commit and its status line.
-	if status.Href != "" && row.Kind == "finish" && (row.Owner != "" || row.State == "expired" || row.State == "succeeded") {
+	if status.Href != "" && row.Kind == "finish" && (row.Owner != "" || row.State == "expired" || row.State == "succeeded" || row.State == "failed") {
 		cas := store.OperatorCAS{ID: row.ID, Digest: [32]byte(row.Digest), Generation: row.Generation}
 		j, err := ro.ReadOperatorFinishJournal(ctx, cas)
 		if err != nil {
@@ -162,8 +162,8 @@
 			if row.State == "awaiting-pr-confirmation" {
 				status.Reason = "Local commit " + j.Commit.SHA + " retained; PR confirmation " + row.V3ID + " issued at /surface/confirm/" + row.V3ID + "; the runner reads it back after a key confirms it"
 			}
-			if row.State == "awaiting-pr-confirmation" && j.Push != "" {
-				line := j.PushStatus(row.V3ID, false)
+			if (row.State == "awaiting-pr-confirmation" || row.State == "failed") && j.Push != "" {
+				line := j.PushStatus(row.V3ID, false, row.State == "failed")
 				status.Reason = "L" + line[1:]
 			}
 			if (row.State == "awaiting-pr-confirmation" || row.State == "succeeded") && j.PushPhase == "observed" {
@@ -172,7 +172,7 @@
 				status.Reason = "L" + line[1:]
 			}
 			if expired {
-				line := j.PushStatus(row.V3ID, true)
+				line := j.PushStatus(row.V3ID, true, false)
 				status.Reason = "L" + line[1:]
 			}
 		case j.OpenCheck || j.CommitPhase == "reserved":
--- a/host/store/operator_finish_push.go
+++ b/host/store/operator_finish_push.go
@@ -28,9 +28,12 @@
 )
 
 // PushStatus projects the retained commit before a push is observed, including card expiry.
-func (j OperatorFinishJournal) PushStatus(request string, expired bool) string {
+func (j OperatorFinishJournal) PushStatus(request string, expired, failed bool) string {
 	line := "local commit " + j.Commit.SHA + " retained; PR confirmation " + request + " "
 	if j.PushPhase == "reserved" && j.PushKey.Version == OperatorFinishPushDispatched {
+		if failed {
+			return line + "verified; push rejected; the runner stopped before opening a pull request"
+		}
 		return line + "verified; push dispatched; outcome unproven, checking the remote without another push"
 	}
 	if expired {
@@ -84,3 +87,19 @@
 		identity, cas.ID, owner, receipt, cas.ID, cas.Digest[:], cas.Generation, owner)
 	return operatorChangedOne(res, err)
 }
+
+// FailOperatorFinishPush ends the action after a definitive Git refusal. The
+// terminal action and unchanged dispatched step retain the attempted write
+// without making it eligible for pull request creation or reconciliation.
+func (c *Credentials) FailOperatorFinishPush(ctx context.Context, key OperatorStepKey, now int64) error {
+	if err := c.operatorAccess(ctx); err != nil {
+		return err
+	}
+	cas := key.Action
+	res, err := c.db.ExecContext(ctx, `UPDATE operator_actions SET state='failed', owner=NULL, terminal_at=?, generation=generation+1
+		WHERE id=? AND digest=? AND generation=? AND owner=? AND kind='finish' AND state='awaiting-pr-confirmation'
+		AND EXISTS (SELECT 1 FROM operator_action_steps p WHERE p.action_id=operator_actions.id
+			AND p.kind='push' AND p.identity=? AND p.owner=operator_actions.owner AND p.phase='reserved' AND p.version=2)`,
+		now, cas.ID, cas.Digest[:], cas.Generation, key.Owner, key.Identity)
+	return operatorChangedOne(res, err)
+}
--- a/host/store/operator_finish_push_status_test.go
+++ b/host/store/operator_finish_push_status_test.go
@@ -16,7 +16,7 @@
 	} {
 		t.Run(tt.name, func(t *testing.T) {
 			j := OperatorFinishJournal{Commit: OperatorFinishLocalCommit{SHA: "oid"}, PushPhase: tt.phase, PushKey: OperatorStepKey{Version: tt.version}}
-			if got := j.PushStatus("req", false); got != tt.want {
+			if got := j.PushStatus("req", false, false); got != tt.want {
 				t.Fatalf("push status = %q, want %q", got, tt.want)
 			}
 		})
--- a/host/store/operator_finish_push_test.go
+++ b/host/store/operator_finish_push_test.go
@@ -1,7 +1,9 @@
 package store
 
 import (
+	"context"
 	"errors"
+	"reflect"
 	"strings"
 	"testing"
 )
@@ -142,3 +144,94 @@
 		}
 	})
 }
+
+func TestFailOperatorFinishPush(t *testing.T) {
+	ctx := testCtx(t)
+	c, cas, card, push := admittedExpiryFixture(t)
+	key := OperatorStepKey{Action: cas, Kind: "push", Identity: push, Owner: "runner", Version: 2}
+	now := card.ExpiresAt + 1
+	refuse := func(t *testing.T, ctx context.Context, key OperatorStepKey, want error) {
+		t.Helper()
+		before := cleanupStoreEvidence(t, c)
+		if err := c.FailOperatorFinishPush(ctx, key, now); !errors.Is(err, want) || cleanupStoreEvidence(t, c) != before {
+			t.Fatalf("rejection CAS: want %v and unchanged credentials, got %v", want, err)
+		}
+	}
+	t.Run("admitted", func(t *testing.T) { refuse(t, ctx, key, ErrOperatorConflict) })
+	if err := c.BeginOperatorFinishPush(ctx, cas, key.Owner, card, push, card.ExpiresAt-1); err != nil {
+		t.Fatal(err)
+	}
+	t.Run("no-deadline", func(t *testing.T) { refuse(t, context.Background(), key, ErrNoDeadline) })
+	t.Run("action-id", func(t *testing.T) {
+		stale := key
+		stale.Action.ID += "-other"
+		refuse(t, ctx, stale, ErrOperatorConflict)
+	})
+	t.Run("digest", func(t *testing.T) {
+		stale := key
+		stale.Action.Digest[0] ^= 1
+		refuse(t, ctx, stale, ErrOperatorConflict)
+	})
+	t.Run("generation", func(t *testing.T) {
+		stale := key
+		stale.Action.Generation--
+		refuse(t, ctx, stale, ErrOperatorConflict)
+	})
+	t.Run("action-owner", func(t *testing.T) {
+		stale := key
+		stale.Owner = "other-runner"
+		refuse(t, ctx, stale, ErrOperatorConflict)
+	})
+	t.Run("step-owner", func(t *testing.T) {
+		const edit = "UPDATE operator_action_steps SET owner=? WHERE kind='push' AND identity=?"
+		operatorExec(t, c, edit, "other-runner", push)
+		defer operatorExec(t, c, edit, key.Owner, push)
+		refuse(t, ctx, key, ErrOperatorConflict)
+	})
+	t.Run("step-kind", func(t *testing.T) {
+		const edit = "UPDATE operator_action_steps SET kind=? WHERE kind=? AND identity=?"
+		operatorExec(t, c, edit, "cleanup", "push", push)
+		defer operatorExec(t, c, edit, "push", "cleanup", push)
+		refuse(t, ctx, key, ErrOperatorConflict)
+	})
+	t.Run("step-action", func(t *testing.T) {
+		other := putOperator(t, c, operatorRequest(t, c, 2, "w2", "finish"), card.CreatedAt)
+		const edit = "UPDATE operator_action_steps SET action_id=? WHERE kind='push' AND identity=?"
+		operatorExec(t, c, edit, other.ID, push)
+		defer operatorExec(t, c, edit, cas.ID, push)
+		refuse(t, ctx, key, ErrOperatorConflict)
+	})
+	t.Run("step-identity", func(t *testing.T) {
+		stale := key
+		stale.Identity += "-other"
+		refuse(t, ctx, stale, ErrOperatorConflict)
+	})
+	t.Run("step-phase", func(t *testing.T) {
+		const edit = "UPDATE operator_action_steps SET phase=? WHERE kind='push' AND identity=?"
+		operatorExec(t, c, edit, "observed", push)
+		defer operatorExec(t, c, edit, "reserved", push)
+		refuse(t, ctx, key, ErrOperatorConflict)
+	})
+	t.Run("action-state", func(t *testing.T) {
+		const edit = "UPDATE operator_actions SET state=? WHERE id=?"
+		operatorExec(t, c, edit, "uncertain", cas.ID)
+		defer operatorExec(t, c, edit, "awaiting-pr-confirmation", cas.ID)
+		refuse(t, ctx, key, ErrOperatorConflict)
+	})
+	want := getOperator(t, c, cas.ID, now)
+	_, steps, _ := strings.Cut(cardState(t, c), "|")
+	want.State, want.Owner, want.TerminalAt, want.Generation = "failed", "", now, cas.Generation+1
+	if err := c.FailOperatorFinishPush(ctx, key, now); err != nil {
+		t.Fatal(err)
+	}
+	got := getOperator(t, c, cas.ID, now)
+	_, kept, _ := strings.Cut(cardState(t, c), "|")
+	if !reflect.DeepEqual(got, want) || kept != steps {
+		t.Fatalf("rejection changed the wrong state: state=%s owner=%q terminal=%d generation=%d", got.State, got.Owner, got.TerminalAt, got.Generation)
+	}
+	before := cleanupStoreEvidence(t, c)
+	if _, err := c.NextOperatorFinishPush(ctx, now); !errors.Is(err, ErrOperatorMissing) || cleanupStoreEvidence(t, c) != before {
+		t.Fatalf("rejection returned to the runner: %v", err)
+	}
+	t.Run("again", func(t *testing.T) { refuse(t, ctx, key, ErrOperatorConflict) })
+}
--- a/host/store/operatorderive_drift_test.go
+++ b/host/store/operatorderive_drift_test.go
@@ -106,7 +106,7 @@
 				PushPhase: sketchtest.Str(tb, a, 2),
 				PushKey:   OperatorStepKey{Version: sketchtest.Int(tb, a, 3)},
 			}
-			return j.PushStatus(sketchtest.Str(tb, a, 1), sketchtest.Bool(tb, a, 4))
+			return j.PushStatus(sketchtest.Str(tb, a, 1), sketchtest.Bool(tb, a, 4), sketchtest.Bool(tb, a, 5))
 		},
 		"finishRemoteLine": func(tb testing.TB, a []any) any {
 			j := OperatorFinishJournal{Commit: OperatorFinishLocalCommit{SHA: sketchtest.Str(tb, a, 0)},
--- a/host/worktree/push.go
+++ b/host/worktree/push.go
@@ -2,6 +2,7 @@
 
 import (
 	"context"
+	"errors"
 	"fmt"
 	"regexp"
 	"slices"
@@ -10,6 +11,30 @@
 	"github.com/sunholo-data/ailang-world/host/childenv"
 )
 
+// ErrPushRejected means Git reported a definitive refusal of the specified ref.
+var ErrPushRejected = errors.New("worktree: git rejected the push")
+
+type pushRefKey struct{}
+type pushRef struct{ sha, branch string }
+
+// Git's non-porcelain report emits the ref status on stderr. Match only the
+// local status record for this exact refspec. Remote hook messages are prefixed
+// with "remote:" and cannot supply the client status record.
+func (r pushRef) rejected(stderr string) bool {
+	ref := r.sha + " -> " + r.branch
+	for line := range strings.SplitSeq(stderr, "\n") {
+		if status, ok := strings.CutPrefix(line, " ! [rejected] "); ok &&
+			strings.TrimLeft(status, " ") == ref+" (non-fast-forward)" {
+			return true
+		}
+		if status, ok := strings.CutPrefix(line, " ! [remote rejected] "); ok &&
+			strings.TrimLeft(status, " ") == ref+" (pre-receive hook declined)" {
+			return true
+		}
+	}
+	return false
+}
+
 // Push sends exactly sha to branch without force, through the bounded git site.
 func Push(ctx context.Context, git, dir, remote, sha, branch string) error {
 	return push(ctx, git, nil, dir, remote, sha, branch)
@@ -19,6 +44,7 @@
 // options, the operator runner's credential boundary) before the push: the same validation,
 // argv and non-force refspec.
 func PushIsolated(ctx context.Context, git string, config, env []string, dir, remote, sha, branch string) error {
+	ctx = context.WithValue(ctx, pushRefKey{}, pushRef{sha: sha, branch: branch})
 	return push(context.WithValue(ctx, isolatedGitEnvKey{}, isolatedGitInput{env: childenv.Scrubbed(env)}), git, config, dir, remote, sha, branch)
 }
 
--- a/host/worktree/push_test.go
+++ b/host/worktree/push_test.go
@@ -2,11 +2,14 @@
 
 import (
 	"context"
+	"errors"
 	"os"
 	"os/exec"
 	"path/filepath"
+	"strconv"
 	"strings"
 	"testing"
+	"time"
 
 	"github.com/sunholo-data/ailang-world/host/childenv"
 )
@@ -139,3 +142,94 @@
 		t.Fatalf("refusal changed the child log: %q (%v)", after, err)
 	}
 }
+
+func TestPushIsolatedDefinitiveRejection(t *testing.T) {
+	git, err := exec.LookPath("git")
+	if err != nil {
+		t.Skip("git unavailable")
+	}
+	ctx := context.Background()
+	root := t.TempDir()
+	repo, remote := filepath.Join(root, "repo"), filepath.Join(root, "remote.git")
+	env := []string{"HOME=" + root, "PATH=" + os.Getenv("PATH"), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null"}
+	query := func(args ...string) string {
+		t.Helper()
+		out, err := RunIsolated(ctx, git, args, env, nil)
+		if err != nil {
+			t.Fatal(err)
+		}
+		return strings.TrimSpace(out)
+	}
+	query("init", "-q", repo)
+	query("init", "--bare", "-q", remote)
+	query("-C", repo, "-c", "user.name=Fixture", "-c", "user.email=fixture@invalid", "commit", "--allow-empty", "-qm", "base")
+	base := query("-C", repo, "rev-parse", "HEAD")
+	query("-C", repo, "-c", "user.name=Fixture", "-c", "user.email=fixture@invalid", "commit", "--allow-empty", "-qm", "tip")
+	tip := query("-C", repo, "rev-parse", "HEAD")
+	const branch = "world/rejection"
+	query("-C", repo, "push", "-q", remote, tip+":refs/heads/"+branch, tip+":refs/heads/another")
+	refs := func() string { return query("--git-dir="+remote, "for-each-ref", "--format=%(refname) %(objectname)") }
+	before := refs()
+	assert := func(t *testing.T, ctx context.Context, tool, dest, sha, diagnostic string, rejected bool) {
+		t.Helper()
+		err := PushIsolated(ctx, tool, nil, env, repo, dest, sha, branch)
+		if err == nil || !strings.Contains(err.Error(), diagnostic) || errors.Is(err, ErrPushRejected) != rejected {
+			t.Fatalf("want rejection=%v and diagnostic %q, got %v", rejected, diagnostic, err)
+		}
+		if refs() != before || query("-C", repo, "rev-parse", "HEAD") != tip {
+			t.Fatal("refusal moved a local or bare-remote ref")
+		}
+	}
+	wrapper := func(t *testing.T, script string) string {
+		t.Helper()
+		path := filepath.Join(t.TempDir(), "git")
+		if err := os.WriteFile(path, []byte("#!/bin/sh\n"+script+"\n"), 0700); err != nil {
+			t.Fatal(err)
+		}
+		return path
+	}
+	gitWord := strconv.Quote(git)
+	t.Run("non-fast-forward", func(t *testing.T) {
+		assert(t, ctx, git, remote, base, "(non-fast-forward)", true)
+	})
+	t.Run("wrong-exit", func(t *testing.T) {
+		tool := wrapper(t, gitWord+` "$@"; exit 128`)
+		assert(t, ctx, tool, remote, base, "(non-fast-forward)", false)
+	})
+	t.Run("wrong-stream", func(t *testing.T) {
+		tool := wrapper(t, `exec `+gitWord+` "$@" 2>&1`)
+		assert(t, ctx, tool, remote, base, "exit status 1", false)
+	})
+	t.Run("wrong-ref", func(t *testing.T) {
+		tool := wrapper(t, "exec "+gitWord+" -C "+strconv.Quote(repo)+" push "+strconv.Quote(remote)+" "+base+":refs/heads/another")
+		assert(t, ctx, tool, remote, base, "another (non-fast-forward)", false)
+	})
+	t.Run("truncated", func(t *testing.T) {
+		tool := wrapper(t, gitWord+` "$@"; rc=$?; printf '%s' `+strings.Repeat("x", maxOutput+32)+` >&2; exit "$rc"`)
+		assert(t, ctx, tool, remote, base, "…", false)
+	})
+	t.Run("transport", func(t *testing.T) {
+		assert(t, ctx, git, remote+".missing", base, "Could not read from remote repository", false)
+	})
+	t.Run("deadline", func(t *testing.T) {
+		assert(t, WithCommandTimeout(ctx, -time.Nanosecond), git, remote, base, "deadline exceeded", false)
+	})
+	t.Run("pre-receive", func(t *testing.T) {
+		hook := filepath.Join(remote, "hooks", "pre-receive")
+		if err := os.MkdirAll(filepath.Dir(hook), 0700); err != nil {
+			t.Fatal(err)
+		}
+		if err := os.WriteFile(hook, []byte("#!/bin/sh\nexit 1\n"), 0700); err != nil {
+			t.Fatal(err)
+		}
+		// The tip already exists at branch. Try a new branch at the same tip
+		// so receive-pack runs the hook before installing the new ref.
+		query("--git-dir="+remote, "update-ref", "-d", "refs/heads/"+branch, tip)
+		before = refs()
+		assert(t, ctx, git, remote, tip, "(pre-receive hook declined)", true)
+		t.Run("wrong-ref", func(t *testing.T) {
+			tool := wrapper(t, "exec "+gitWord+" -C "+strconv.Quote(repo)+" push "+strconv.Quote(remote)+" "+tip+":refs/heads/third")
+			assert(t, ctx, tool, remote, tip, "third (pre-receive hook declined)", false)
+		})
+	})
+}
--- a/host/worktree/worktree.go
+++ b/host/worktree/worktree.go
@@ -20,6 +20,7 @@
 import (
 	"bytes"
 	"context"
+	"errors"
 	"fmt"
 	"io"
 	"os"
@@ -190,6 +191,11 @@
 	if stdout != nil {
 		cmd.Stdout = stdout
 	}
+	ref, isolatedPush := ctx.Value(pushRefKey{}).(pushRef)
+	if isolatedPush {
+		cmd.Stdout = io.Discard
+		cmd.Env = append(cmd.Env, "LC_ALL=C")
+	}
 	if err := cmd.Run(); err != nil {
 		text := strings.TrimSpace(msg.buf.String())
 		if len(text) > maxOutput {
@@ -198,7 +204,12 @@
 		if runCtx.Err() != nil {
 			return fmt.Errorf("worktree: git %s: timed out after %v: %w (%s)", strings.Join(args, " "), timeout, runCtx.Err(), text)
 		}
-		return fmt.Errorf("worktree: git %s: %w: %s", strings.Join(args, " "), err, text)
+		failure := fmt.Errorf("worktree: git %s: %w: %s", strings.Join(args, " "), err, text)
+		var exit *exec.ExitError
+		if isolatedPush && !msg.over && errors.As(err, &exit) && exit.ExitCode() == 1 && ref.rejected(msg.buf.String()) {
+			return fmt.Errorf("%w: %w", ErrPushRejected, failure)
+		}
+		return failure
 	}
 	return nil
 }
--- a/scripts/verify_ail.sh
+++ b/scripts/verify_ail.sh
@@ -624,11 +624,11 @@
 import json, sys
 OPERATORACTION_TESTS = {  # function -> number of named inline tests
     "isKind": 4, "isState": 12, "isInitial": 3, "isTerminal": 10, "isOwned": 10,
-    "isApproved": 10, "isExpirable": 7, "expiresLazily": 6, "allowed": 34, "refusal": 10,
+    "isApproved": 10, "isExpirable": 7, "expiresLazily": 6, "allowed": 35, "refusal": 11,
     "countAllowed": 3,
     # row 275 follow-up B: the operator derivations
     "runnerAvailable": 11, "launchProcessStatus": 7, "startReviewFound": 6, "finishReviewFound": 7,
-    "finishPushLine": 8, "finishRemoteLine": 9, "finishPRNumber": 12, "mintResolution": 3, "startActionShape": 2,
+    "finishPushLine": 9, "finishRemoteLine": 9, "finishPRNumber": 12, "mintResolution": 3, "startActionShape": 2,
     "finishActionShape": 2,
 }
 required = {"%s_test_%d" % (f, i) for f, n in OPERATORACTION_TESTS.items() for i in range(1, n + 1)}
````
