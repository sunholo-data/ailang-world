# Sprint S11j — row 243, address-bar verbs V4

## 0. Scope and outcome

**Outcome A candidate.** M1 makes RouteWorker's rows individually selectable. M2 carries exact retained local preparation into one new signed finish and issues a fresh V3 card. M3 adds the signed title-only and paired HEAD/title witnesses. The controller runs the identified outside gates on each cumulative stage before the executor. Release requires the real-listener rows and the paired cmd race minimum to pass.

## 1. Measurements

### 1.1 Base and provenance

| Item | Reading |
|---|---|
| Worktree | `/Users/voightkampff/.ailang-slots/ailang-world/world/exec-1`, `sprint/world-iter468-row243-v4s11j`, clean on entry at `ffc2a7aa4af4114195a34a4c05b1ada4b8b128cd`. |
| Base relation | `git diff --stat 0495f586 ffc2a7aa` reports six files under `design_docs/`, 151 insertions and 17 deletions. The controller verified PR #777 and merge CI 46692435336, then dev CI 46698669633 on the iteration record merge. |
| Order | S11i §1.2, §1.5, §3 and §8 at `design_docs/planned/w-world-address-bar-verbs-v4s11i-sprint-plan.md:23,260,282,2714`. Judge-467 finding 3 and carry in `$HOME/.ailang/state/world-iter467/evaluator-r1.md:11,63–66`. Iteration 467 Next at `design_docs/world-mission-log.md:2733–2737`. S11h's original gaps at `design_docs/planned/w-world-address-bar-verbs-v4s11h-sprint-plan.md:48–51`. |
| Design | V4 r1 reviewed, quorum r2 PROCEED 3/3 on 2026-11-18. |
| Lanes | Planner and executor `codex:gpt-6.2-sol`. Planner resolver `declared:planner-lane-default-pin`. Each stage is an archive of the full base SHA plus cumulative patches. |
| Scratch | `$HOME/.ailang/state/world-iter468/plan-scratch`. Iterations 456, 465 and 467 are read-only sources. The controller owns `base/`, `baseline.*`, `ctl-*`, `snap/` and Git writes. |

### 1.2 Size and cut

| Milestone | Scoped insertions | Scoped deletions | Scoped cumulative | Increment | Unfiltered excluding plan files | Sketch +/− |
|---|---:|---:|---:|---:|---:|---:|
| M1 | 57 | 43 | 100 | 100 | 100 | 0/0 |
| M2 | 1217 | 69 | 1286 | 1186 | 1286 | 4/4 |
| M3 | 1301 | 69 | 1370 | 84 | 1370 | 4/4 |

````text numstat-M1
3	3	cmd/ailang-worldd/operator_finish_cleanup_test.go
34	34	cmd/ailang-worldd/operator_finish_issue_test.go
1	1	cmd/ailang-worldd/operator_finish_push_test.go
1	1	cmd/ailang-worldd/operator_finish_readback_test.go
1	1	cmd/ailang-worldd/operator_finish_record_test.go
3	3	cmd/ailang-worldd/operator_finish_remote_test.go
14	0	cmd/ailang-worldd/operator_finish_route_test.go
NUMSTAT_TOTAL 57 43 100
````

````text numstat-M2
9	4	cmd/ailang-worldd/operator_finish_card.go
1	1	cmd/ailang-worldd/operator_finish_chrome_test.go
3	3	cmd/ailang-worldd/operator_finish_cleanup_test.go
1	1	cmd/ailang-worldd/operator_finish_expiry_test.go
34	34	cmd/ailang-worldd/operator_finish_issue_test.go
6	0	cmd/ailang-worldd/operator_finish_local.go
1	1	cmd/ailang-worldd/operator_finish_push_test.go
6	0	cmd/ailang-worldd/operator_finish_readback.go
1	1	cmd/ailang-worldd/operator_finish_readback_test.go
1	1	cmd/ailang-worldd/operator_finish_record_test.go
3	3	cmd/ailang-worldd/operator_finish_remote_test.go
444	0	cmd/ailang-worldd/operator_finish_retained_test.go
32	5	cmd/ailang-worldd/operator_finish_route_test.go
9	2	cmd/ailang-worldd/operator_finish_runner.go
77	0	cmd/ailang-worldd/operator_finish_successor.go
10	2	cmd/ailang-worldd/operator_finish_tree.go
4	4	design_docs/sketches/operatoraction.ail
25	5	docs/QUICKSTART.md
3	0	host/daemon/surface_operator_read.go
9	0	host/store/operator_cas.go
1	1	host/store/operator_finish_push.go
4	0	host/store/operator_finish_review.go
218	0	host/store/operator_finish_successor.go
300	0	host/store/operator_finish_successor_test.go
15	1	host/store/operator_finish_terminal_test.go
NUMSTAT_TOTAL 1217 69 1286
````

````text numstat-M3
9	4	cmd/ailang-worldd/operator_finish_card.go
1	1	cmd/ailang-worldd/operator_finish_chrome_test.go
3	3	cmd/ailang-worldd/operator_finish_cleanup_test.go
1	1	cmd/ailang-worldd/operator_finish_expiry_test.go
34	34	cmd/ailang-worldd/operator_finish_issue_test.go
6	0	cmd/ailang-worldd/operator_finish_local.go
1	1	cmd/ailang-worldd/operator_finish_push_test.go
6	0	cmd/ailang-worldd/operator_finish_readback.go
85	1	cmd/ailang-worldd/operator_finish_readback_test.go
1	1	cmd/ailang-worldd/operator_finish_record_test.go
3	3	cmd/ailang-worldd/operator_finish_remote_test.go
444	0	cmd/ailang-worldd/operator_finish_retained_test.go
32	5	cmd/ailang-worldd/operator_finish_route_test.go
9	2	cmd/ailang-worldd/operator_finish_runner.go
77	0	cmd/ailang-worldd/operator_finish_successor.go
10	2	cmd/ailang-worldd/operator_finish_tree.go
4	4	design_docs/sketches/operatoraction.ail
25	5	docs/QUICKSTART.md
3	0	host/daemon/surface_operator_read.go
9	0	host/store/operator_cas.go
1	1	host/store/operator_finish_push.go
4	0	host/store/operator_finish_review.go
218	0	host/store/operator_finish_successor.go
300	0	host/store/operator_finish_successor_test.go
15	1	host/store/operator_finish_terminal_test.go
NUMSTAT_TOTAL 1301 69 1370
````

After each controller commit use `git diff -M --numstat ffc2a7aa4af4114195a34a4c05b1ada4b8b128cd HEAD -- cmd host docs app design_docs/sketches`. Run the same command without the pathspec for the unfiltered sum. All milestone paths are scoped. Archive numstat uses the matching Git no-index counts. There are zero renames. The JSON separately accounts for the two plan files.

| Item | Measurement and disposition |
|---|---|
| S11i successor trial | Reapplied the archived `trial-m2.patch` at this base, including the archived recorder witness in a separate scratch export. Production 262 changed lines and 450 with its witness. The three recorder race test-body times are 6.70 s, 7.65 s and 6.17 s. |
| M2 full successor | The complete unit includes atomic claim and receipt carry, isolated terminal proof rows, signed requests, exact old-card refusal and the operator walkthrough. The actual stage size is above. Its release holds on §4 and §5. |
| M3 N3 | The signed route variant reuses the established RouteWorker rig and costs the measured M3 increment above. It includes the two independent selectors and double controls. Credit remains contingent on the cumulative race budget and named outside results. |
| S11k | The second live runner process, start-to-PR Chrome and judge-456 carries are assigned explicitly to S11k by this iteration's directive. |

### 1.3 Baseline, race budgets and timings

The per-package CI bound is 900 s in `scripts/verify_go.sh:162`. S11i PR 46688969827 reports 347.0 s cmd and 375.5 s daemon. Merge 46692435336 reports 348.4 s and 375.7 s. S11h merge retry reports 594.9 s and 551.8 s. S11d reports 618.8 s and 622.9 s. The new limits are 12 s added cmd race and 10 s added daemon race.

M1 changes only assertions and fixture sequencing. M2 adds `TestOperatorFinishRetainedWalkthrough` in cmd and `TestOperatorFinishRetainedSource` plus `TestOperatorFinishSuccessorClaim` and `TestOperatorFinishRetryReady` in store. M3 adds `TestOperatorFinishRouteWorker/readback/f6-title-only` and `/readback/f6-head-title` to an existing cmd root. Daemon adds zero tests. The new checks use the fake runner clock and injected `activationTestBudget`. Inherited RouteWorker cleanup exercises pinned credential IDs and existing in-process fake readiness. The successor never calls the episode-wide revoke loop or stages the load-sensitive `TestSessionRevokeByEpisode` witness.

````text race-retained-recorder
19:09  3 users, load averages: 4.74 6.15 5.83
--- PASS: TestOperatorFinishRetainedWalkthrough (11.09s)
19:10  3 users, load averages: 5.37 6.19 5.85
--- PASS: TestOperatorFinishRetainedWalkthrough (7.79s)
19:10  3 users, load averages: 5.39 6.17 5.85
--- PASS: TestOperatorFinishRetainedWalkthrough (7.20s)
````

````text race-paired-store
GO_LEG 1-base go test -count=1 -timeout 4m -race -v -run \^TestOperatorFinishTerminalEvidence\$ ./host/store/ load=19:54  3 users, load averages: 6.50 10.54 13.23
--- PASS: TestOperatorFinishTerminalEvidence (0.37s)
GO_LEG 1-stage go test -count=1 -timeout 4m -race -v -run \^TestOperatorFinish\(TerminalEvidence\|RetainedSource\|SuccessorClaim\|RetryReady\)\$ ./host/store/ load=19:54  3 users, load averages: 7.02 10.58 13.23
--- PASS: TestOperatorFinishRetainedSource (11.61s)
--- PASS: TestOperatorFinishSuccessorClaim (0.99s)
--- PASS: TestOperatorFinishRetryReady (0.34s)
--- PASS: TestOperatorFinishTerminalEvidence (0.47s)
RACE_DELTA_RECORDER host/store 1 base=0.37 stage=13.41 delta=13.04
GO_LEG 2-base go test -count=1 -timeout 4m -race -v -run \^TestOperatorFinishTerminalEvidence\$ ./host/store/ load=19:54  3 users, load averages: 7.89 10.55 13.16
--- PASS: TestOperatorFinishTerminalEvidence (0.53s)
GO_LEG 2-stage go test -count=1 -timeout 4m -race -v -run \^TestOperatorFinish\(TerminalEvidence\|RetainedSource\|SuccessorClaim\|RetryReady\)\$ ./host/store/ load=19:55  3 users, load averages: 8.78 10.69 13.20
--- PASS: TestOperatorFinishRetainedSource (8.91s)
--- PASS: TestOperatorFinishSuccessorClaim (0.76s)
--- PASS: TestOperatorFinishRetryReady (0.29s)
--- PASS: TestOperatorFinishTerminalEvidence (0.40s)
RACE_DELTA_RECORDER host/store 2 base=0.53 stage=10.36 delta=9.83
GO_LEG 3-base go test -count=1 -timeout 4m -race -v -run \^TestOperatorFinishTerminalEvidence\$ ./host/store/ load=19:55  3 users, load averages: 7.96 10.46 13.08
--- PASS: TestOperatorFinishTerminalEvidence (0.47s)
GO_LEG 3-stage go test -count=1 -timeout 4m -race -v -run \^TestOperatorFinish\(TerminalEvidence\|RetainedSource\|SuccessorClaim\|RetryReady\)\$ ./host/store/ load=19:55  3 users, load averages: 7.96 10.42 13.05
--- PASS: TestOperatorFinishRetainedSource (11.17s)
--- PASS: TestOperatorFinishSuccessorClaim (1.39s)
--- PASS: TestOperatorFinishRetryReady (0.45s)
--- PASS: TestOperatorFinishTerminalEvidence (0.56s)
RACE_DELTA_RECORDER host/store 3 base=0.47 stage=13.57 delta=13.10
RACE_LOGS /Users/voightkampff/.ailang/state/world-iter468/plan-scratch/rt-race-pair.3gtg3C
ALL_DONE
````

````text race-paired-cmd-recorder
GO_LEG 1-base go test -count=1 -timeout 4m -race -v -run \^\(TestOperatorFinishRouteWorker\|TestOperatorFinishReadyRoute\)\$ -skip \^\(TestCLIAgainstSeToolsDaemon\|TestCLINoGenesisIsNoWorldHead\|TestDemoSeedApprovalPacket\|TestDemoSeedEndToEnd\|TestDemoSeedManifestReferences\|TestDemoSeedProofStage\|TestDemoSeedReadTestCheck\|TestDemoSeedRejectsToolReportRefusals\|TestDemoSeedRosterKindMismatchRefuses\|TestDemoSeedWhyNamedLinks\|TestMarketingStillRoutes\)\$ ./cmd/ailang-worldd/ load=19:26  3 users, load averages: 2.55 7.88 8.11
--- PASS: TestOperatorFinishRouteWorker (41.27s)
--- PASS: TestOperatorFinishReadyRoute (6.08s)
GO_LEG 1-stage go test -count=1 -timeout 4m -race -v -run \^\(TestOperatorFinishRouteWorker\|TestOperatorFinishReadyRoute\|TestOperatorFinishRetainedWalkthrough\)\$ -skip \^\(TestCLIAgainstSeToolsDaemon\|TestCLINoGenesisIsNoWorldHead\|TestDemoSeedApprovalPacket\|TestDemoSeedEndToEnd\|TestDemoSeedManifestReferences\|TestDemoSeedProofStage\|TestDemoSeedReadTestCheck\|TestDemoSeedRejectsToolReportRefusals\|TestDemoSeedRosterKindMismatchRefuses\|TestDemoSeedWhyNamedLinks\|TestMarketingStillRoutes\)\$ ./cmd/ailang-worldd/ load=19:27  3 users, load averages: 7.87 8.28 8.23
--- PASS: TestOperatorFinishRetainedWalkthrough (12.58s)
--- PASS: TestOperatorFinishRouteWorker (60.79s)
    --- PASS: TestOperatorFinishRouteWorker/readback/f6-title-only (0.44s)
    --- PASS: TestOperatorFinishRouteWorker/readback/f6-head-title (0.42s)
--- PASS: TestOperatorFinishReadyRoute (16.30s)
RACE_DELTA_RECORDER cmd/ailang-worldd 1 base=47.35 stage=89.67 delta=42.32
GO_LEG 2-base go test -count=1 -timeout 4m -race -v -run \^\(TestOperatorFinishRouteWorker\|TestOperatorFinishReadyRoute\)\$ -skip \^\(TestCLIAgainstSeToolsDaemon\|TestCLINoGenesisIsNoWorldHead\|TestDemoSeedApprovalPacket\|TestDemoSeedEndToEnd\|TestDemoSeedManifestReferences\|TestDemoSeedProofStage\|TestDemoSeedReadTestCheck\|TestDemoSeedRejectsToolReportRefusals\|TestDemoSeedRosterKindMismatchRefuses\|TestDemoSeedWhyNamedLinks\|TestMarketingStillRoutes\)\$ ./cmd/ailang-worldd/ load=19:29  3 users, load averages: 9.44 8.27 8.20
--- PASS: TestOperatorFinishRouteWorker (77.01s)
--- PASS: TestOperatorFinishReadyRoute (8.65s)
GO_LEG 2-stage go test -count=1 -timeout 4m -race -v -run \^\(TestOperatorFinishRouteWorker\|TestOperatorFinishReadyRoute\|TestOperatorFinishRetainedWalkthrough\)\$ -skip \^\(TestCLIAgainstSeToolsDaemon\|TestCLINoGenesisIsNoWorldHead\|TestDemoSeedApprovalPacket\|TestDemoSeedEndToEnd\|TestDemoSeedManifestReferences\|TestDemoSeedProofStage\|TestDemoSeedReadTestCheck\|TestDemoSeedRejectsToolReportRefusals\|TestDemoSeedRosterKindMismatchRefuses\|TestDemoSeedWhyNamedLinks\|TestMarketingStillRoutes\)\$ ./cmd/ailang-worldd/ load=19:30  3 users, load averages: 12.12 9.58 8.72
--- PASS: TestOperatorFinishRetainedWalkthrough (15.48s)
--- PASS: TestOperatorFinishRouteWorker (62.51s)
    --- PASS: TestOperatorFinishRouteWorker/readback/f6-title-only (0.54s)
    --- PASS: TestOperatorFinishRouteWorker/readback/f6-head-title (0.48s)
--- PASS: TestOperatorFinishReadyRoute (7.26s)
RACE_DELTA_RECORDER cmd/ailang-worldd 2 base=85.66 stage=85.25 delta=-0.41
GO_LEG 3-base go test -count=1 -timeout 4m -race -v -run \^\(TestOperatorFinishRouteWorker\|TestOperatorFinishReadyRoute\)\$ -skip \^\(TestCLIAgainstSeToolsDaemon\|TestCLINoGenesisIsNoWorldHead\|TestDemoSeedApprovalPacket\|TestDemoSeedEndToEnd\|TestDemoSeedManifestReferences\|TestDemoSeedProofStage\|TestDemoSeedReadTestCheck\|TestDemoSeedRejectsToolReportRefusals\|TestDemoSeedRosterKindMismatchRefuses\|TestDemoSeedWhyNamedLinks\|TestMarketingStillRoutes\)\$ ./cmd/ailang-worldd/ load=19:32  3 users, load averages: 10.15 9.76 8.88
--- PASS: TestOperatorFinishRouteWorker (49.07s)
--- PASS: TestOperatorFinishReadyRoute (6.61s)
GO_LEG 3-stage go test -count=1 -timeout 4m -race -v -run \^\(TestOperatorFinishRouteWorker\|TestOperatorFinishReadyRoute\|TestOperatorFinishRetainedWalkthrough\)\$ -skip \^\(TestCLIAgainstSeToolsDaemon\|TestCLINoGenesisIsNoWorldHead\|TestDemoSeedApprovalPacket\|TestDemoSeedEndToEnd\|TestDemoSeedManifestReferences\|TestDemoSeedProofStage\|TestDemoSeedReadTestCheck\|TestDemoSeedRejectsToolReportRefusals\|TestDemoSeedRosterKindMismatchRefuses\|TestDemoSeedWhyNamedLinks\|TestMarketingStillRoutes\)\$ ./cmd/ailang-worldd/ load=19:33  3 users, load averages: 8.15 9.24 8.75
--- PASS: TestOperatorFinishRetainedWalkthrough (13.40s)
--- PASS: TestOperatorFinishRouteWorker (65.78s)
    --- PASS: TestOperatorFinishRouteWorker/readback/f6-title-only (0.45s)
    --- PASS: TestOperatorFinishRouteWorker/readback/f6-head-title (0.54s)
--- PASS: TestOperatorFinishReadyRoute (9.99s)
RACE_DELTA_RECORDER cmd/ailang-worldd 3 base=55.68 stage=89.17 delta=33.49
````

The three paired cmd recorder deltas were +42.32 s, −0.41 s and +33.49 s under varying rig load. The minimum recorder delta is −0.41 s. The recorder wrapper was edited while running and reported rc 2 after emitting all three pairs. All six captured Go leg rc files read 0 and the timings were recovered from those complete logs. The production gate uses the separate rehearsed `race-cmd.sh`.

The recorder is a development proof. **UNINFORMATIVE UNDER SANDBOX** for release observations requiring a socket or Chrome. The exact outside race driver is `/bin/bash "$S/race-cmd.sh" "$S/st-<M>" <M>`. It prints load and individual elapsed times for the two base roots, the same stage roots and M2/M3's walkthrough. It takes the minimum of three paired sums, with a threshold-firing control. Daemon new-test delta is 0 s. The controller alone runs whole cmd/daemon in §4.

`base/` supplies recorded `.rc`, `.parser`, `.raw` and `.fails`. The guards require a valid package-qualified set and allow a stage strict subset. Historical iteration-467 fail sets are context. The known load reds remain as recorded, including row-271 CLI tests and the daemon's three SeTools tests.

````text base-recorded
ALL_DONE group A for ffc2a7aa4af4114195a34a4c05b1ada4b8b128cd
ALL_DONE group B for ffc2a7aa4af4114195a34a4c05b1ada4b8b128cd
LEG store-plain rc=0 parser=0 timeouts=0 fails=0 secs=15
LEG store-race rc=0 parser=0 timeouts=0 fails=0 secs=61
LEG authority-plain rc=0 parser=0 timeouts=0 fails=0 secs=2
LEG agentrun-plain rc=0 parser=0 timeouts=0 fails=0 secs=17
LEG verbs-plain rc=0 parser=0 timeouts=0 fails=0 secs=0
LEG surfacepage-plain rc=0 parser=0 timeouts=0 fails=0 secs=4
LEG surfacepage-race rc=0 parser=0 timeouts=0 fails=0 secs=9
LEG checkrun-race rc=0 parser=0 timeouts=0 fails=0 secs=2
LEG worktree-race rc=0 parser=0 timeouts=0 fails=0 secs=12
LEG worktree-plain rc=0 parser=0 timeouts=0 fails=0 secs=6
LEG lawratchet-plain rc=0 parser=0 timeouts=0 fails=0 secs=1
LEG daemon-plain rc=1 parser=0 timeouts=0 fails=3 secs=408
LEG cmd-plain rc=1 parser=0 timeouts=0 fails=11 secs=424
LEG broker-plain rc=1 parser=0 timeouts=0 fails=1 secs=316
LEG verifygate-plain rc=0 parser=0 timeouts=0 fails=0 secs=251
LEG daemon-race rc=1 parser=0 timeouts=0 fails=4 secs=521
LEG cmd-race rc=1 parser=0 timeouts=0 fails=1 secs=739
cmd-plain cmd/ailang-worldd TestCLIAgainstSeToolsDaemon
cmd-plain cmd/ailang-worldd TestCLINoGenesisIsNoWorldHead
cmd-plain cmd/ailang-worldd TestDemoSeedApprovalPacket
cmd-plain cmd/ailang-worldd TestDemoSeedEndToEnd
cmd-plain cmd/ailang-worldd TestDemoSeedManifestReferences
cmd-plain cmd/ailang-worldd TestDemoSeedProofStage
cmd-plain cmd/ailang-worldd TestDemoSeedReadTestCheck
cmd-plain cmd/ailang-worldd TestDemoSeedRejectsToolReportRefusals
cmd-plain cmd/ailang-worldd TestDemoSeedRosterKindMismatchRefuses
cmd-plain cmd/ailang-worldd TestDemoSeedWhyNamedLinks
cmd-plain cmd/ailang-worldd TestMarketingStillRoutes
cmd-race cmd/ailang-worldd TestFinishConfirmOnSurfaceDispatchesTheNamedDecision
daemon-plain host/daemon TestSeToolsA2AEndToEnd
daemon-plain host/daemon TestSeToolsDescriptorLiveExactEight
daemon-plain host/daemon TestSeToolsMCPVisibilityFollowsGrants
daemon-race host/daemon TestSeToolsA2AEndToEnd
daemon-race host/daemon TestSeToolsDescriptorLiveExactEight
daemon-race host/daemon TestSeToolsMCPVisibilityFollowsGrants
daemon-race host/daemon TestSeToolsRunBenchmarkTasksEndToEnd
broker-plain host/broker TestAilangRunCapsOnTheToolBinary
````

### 1.4 Production callers

The census implements all S11d §1.4 rows inherited through S11i. The carry inserts observed `checks` and `commit` rows through the single runner caller of `ClaimOperatorFinishSuccessor`. It shares `claimOperatorAction` with ordinary preparation and runs inside its existing transaction. Registry writes added 0. Local Git writes added 0. Existing V3 put, link, consume, push, record and cleanup call sites keep their counts. `cmd` subprocess sites, isolated worktree execution sites, and production context roots compare equal. Test-hook fields added 0.

| Site | Base | M1 | M2 | M3 |
|---|---:|---:|---:|---:|
| request | 1 | 1 | 1 | 1 |
| judge | 1 | 1 | 1 | 1 |
| store-confirm | 1 | 1 | 1 | 1 |
| claim | 2 | 2 | 2 | 2 |
| private-entry | 1 | 1 | 1 | 1 |
| local-commit | 1 | 1 | 1 | 1 |
| attended-commit | 1 | 1 | 1 | 1 |
| worktree-push | 1 | 1 | 1 | 1 |
| worktree-push-isolated | 1 | 1 | 1 | 1 |
| dispatch-push | 1 | 1 | 1 | 1 |
| dispatch-label | 2 | 2 | 2 | 2 |
| dispatch-view-pr | 2 | 2 | 2 | 2 |
| dispatch-create-pr | 2 | 2 | 2 | 2 |
| create-label-all | 2 | 2 | 2 | 2 |
| view-pr-all | 2 | 2 | 2 | 2 |
| create-pr-all | 2 | 2 | 2 | 2 |
| finish-record | 1 | 1 | 1 | 1 |
| finish-detach | 3 | 3 | 3 | 3 |
| finish-revoke | 2 | 2 | 2 | 2 |
| finish-revoke-seam | 2 | 2 | 2 | 2 |
| finish-handler | 1 | 1 | 1 | 1 |
| record-observed | 1 | 1 | 1 | 1 |
| record-runner | 1 | 1 | 1 | 1 |
| record-select | 1 | 1 | 1 | 1 |
| record-dispatch-read | 2 | 2 | 2 | 2 |
| record-receipt-write | 1 | 1 | 1 | 1 |
| record-atomic-write | 1 | 1 | 1 | 1 |
| v3-put | 2 | 2 | 2 | 2 |
| v3-consume | 1 | 1 | 1 | 1 |
| card-live-read | 1 | 1 | 1 | 1 |
| card-live-guard | 3 | 3 | 3 | 3 |
| card-link | 1 | 1 | 1 | 1 |
| card-read | 7 | 7 | 7 | 7 |
| card-select | 1 | 1 | 1 | 1 |
| finish-select | 1 | 1 | 1 | 1 |
| label-probe-site | 2 | 2 | 2 | 2 |
| auth-prepare | 2 | 2 | 2 | 2 |
| reusable-approval | 1 | 1 | 1 | 1 |
| poll-verb | 2 | 2 | 2 | 2 |
| recheck-verb | 2 | 2 | 2 | 2 |
| decision-read-back | 2 | 2 | 2 | 2 |
| live-runner | 13 | 13 | 13 | 13 |
| push-reservation | 1 | 1 | 1 | 1 |
| read-back-turn | 1 | 1 | 1 | 1 |
| pre-dispatch-fence | 3 | 3 | 3 | 3 |
| cancel-unstarted | 1 | 1 | 1 | 1 |
| verb-request-read | 6 | 6 | 6 | 6 |
| card-expiry | 1 | 1 | 1 | 1 |
| expiry-turn | 1 | 1 | 1 | 1 |
| confirm-href-writer | 1 | 1 | 1 | 1 |
| confirm-href-template | 1 | 1 | 1 | 1 |
| consume-finish | 1 | 1 | 1 | 1 |
| finish-turn | 1 | 1 | 1 | 1 |
| push-turn | 1 | 1 | 1 | 1 |
| push-select | 1 | 1 | 1 | 1 |
| push-begin | 1 | 1 | 1 | 1 |
| push-observe | 2 | 2 | 2 | 2 |
| step-observe | 4 | 4 | 4 | 4 |
| remote-boundary | 3 | 3 | 3 | 3 |
| remote-ref-parse | 2 | 2 | 2 | 2 |
| runner-remote-turn | 1 | 1 | 1 | 1 |
| remote-select | 1 | 1 | 1 | 1 |
| remote-advance | 1 | 1 | 1 | 1 |
| exact-ref-read | 2 | 2 | 2 | 2 |
| verified-card | 3 | 3 | 3 | 3 |
| episode-revoke-loop | 1 | 1 | 1 | 1 |
| shared-revoke-loop | 2 | 2 | 2 | 2 |
| authority-revoke | 3 | 3 | 3 | 3 |
| cleanup-readback | 3 | 3 | 3 | 3 |
| cleanup-runner | 1 | 1 | 1 | 1 |
| cleanup-select | 1 | 1 | 1 | 1 |
| cleanup-freeze | 1 | 1 | 1 | 1 |
| cleanup-advance | 1 | 1 | 1 | 1 |
| cleanup-terminal | 1 | 1 | 1 | 1 |
| cleanup-sessions | 1 | 1 | 1 | 1 |
| cleanup-head | 2 | 2 | 2 | 2 |
| cleanup-state-site | 1 | 1 | 1 | 1 |
| push-status | 4 | 4 | 4 | 4 |
| card-expiry-state-site | 1 | 1 | 1 | 1 |
| admitted-expiry-predicate | 2 | 2 | 2 | 2 |
| fail-push-turn | 1 | 1 | 1 | 1 |
| fail-push-write | 1 | 1 | 1 | 1 |
| fail-push-state-site | 1 | 1 | 1 | 1 |
| terminal-evidence-predicate | 2 | 2 | 3 | 3 |
| successor-claim | 0 | 0 | 1 | 1 |
| successor-carry | 0 | 0 | 1 | 1 |
| retained-source | 0 | 0 | 3 | 3 |
| successor-remedy | 0 | 0 | 2 | 2 |

````text callers-M1
CALLER_CENSUS_CONTROL put=1 record-observed=1 push-status=1 push-failure=1 carry=1
CALLERS production-files-changed stage=0 want=0 control=1
CALLERS production-test-hooks added=0 want=0 control=1
SUBPROCESS_AND_CONTEXT_ROOTS_IDENTICAL 86
ISOLATED_RUN_SITES base=4 stage=4
VIEW_PR_DEFINITIONS 1
CALLER_CENSUS_OK
````

````text callers-M2
CALLER_CENSUS_CONTROL put=1 record-observed=1 push-status=1 push-failure=1 carry=1
CALLERS production-files-changed stage=11 want=11 control=1
CALLERS production-test-hooks added=0 want=0 control=1
SUBPROCESS_AND_CONTEXT_ROOTS_IDENTICAL 86
ISOLATED_RUN_SITES base=4 stage=4
VIEW_PR_DEFINITIONS 1
CALLER_CENSUS_OK
````

````text callers-M3
CALLER_CENSUS_CONTROL put=1 record-observed=1 push-status=1 push-failure=1 carry=1
CALLERS production-files-changed stage=11 want=11 control=1
CALLERS production-test-hooks added=0 want=0 control=1
SUBPROCESS_AND_CONTEXT_ROOTS_IDENTICAL 86
ISOLATED_RUN_SITES base=4 stage=4
VIEW_PR_DEFINITIONS 1
CALLER_CENSUS_OK
````

### 1.5 Decisions and premises, settled first

| Decision or premise | Measurement and implementation |
|---|---|
| Filter dependence | Base draws 9 in `operator_finish_issue_test.go:218–222`, and the reported helper call is `operator_finish_route_test.go:284`. The five contributing rows are entropy-challenge (1) and busy-store, live-claim-owner, replaced-runner, heartbeat-unreadable (2 each), at `operator_finish_issue_test.go:94–118,152–168`. M1 asserts each row's exact delta, including zero across every other refusal. Two unexpected changes can no longer cancel in a parent sum. Positive issuance still requires exactly two draws and replay zero, based on the observed baseline before issuance. |
| Further false selection premise | Moving only the aggregate lets the exact filtered row pass and then fails the parent on the missing decision and request reads. Base `operator_finish_readback_test.go:257–289,380–387` depends on a selected reservation. The continuation also needs the push, PR/label read-back, record, detach, credential-revoke and terminal fixture turns. M1 runs each such turn once, in its named row when selected or in parent setup when filtered out. Named assertions and the whole-root ordering stay intact. |
| Source effect proof | Admit only the newest committed terminal boundary for the episode in `expired` or `failed`. Expired must match frozen expiry and have no push or exactly one linked reserved v1 push. Failed requires the exact linked approved v2 push with affirmative definitive rejection recorded by the sole failure writer. All later label/PR/record/cleanup evidence refuses. Read `host/store/operator_finish_card.go:174–208,245–285`, `host/store/operator_finish_push.go:91–110`, `cmd/ailang-worldd/operator_finish_push.go:135–160`. |
| False retry-state premise | V3 consumes approved or superseded. There is no durable declined outcome at this base. Cancel admits unstarted work with no retained commit. Succeeded retains authorized effects, uncertain may have dispatched, and a mismatch or unreadable proof stays fenced. `host/store/verb_requests.go:24–54,71–84`, `host/store/operator_schema.sql:12–28`, `host/store/operator_runner.go:75–83`. |
| False World fixture premise | Base `cmd/ailang-worldd/operator_finish_route_test.go:79–85,215–229` builds a listener and its runner's commit stub only echoes selectedHead. `operator_finish_manifest.go:91–114` checks object bytes, type, content-address, label, check name/result and exact membership index. The test constructs the canonical check object and commit using `finishOutcome`, `parseTaskOutcome`, `taskOutcomeObject` and `makeOneObjectCommit`. It opens the real migrated World store, selects the prior world and calls `Store.Commit` before `daemon.New` owns the writer. It compares the full runner-emitted request bytes with that exact serialized commit, then reads the object and membership through `finishWorldEvidence`. See §5.3 for each dependent fixture. |
| False stable-report premise | The preceding workspace-exec adds a committed MCP call to the episode report. Matching the predecessor's pre-check report hash would refuse that real history. The successor signs the current report and continues to match the predecessor's pinned checks, worktree and commit. The real-history route changes the report as the MCP call does, after comparing the original World commit bytes. `cmd/ailang-worldd/episode_finish.go:701–705`, `host/projection/mcp.go:130`, `host/daemon/episode_report.go:175–176,250–267,296–307,487–501`. |
| False read-only Git premise | On the dirty fixture `operator_finish_tree.go:199–204` rewrote index bytes even with the isolated environment's `GIT_OPTIONAL_LOCKS=0` at :120. Disabling auto-refresh with name-only diff falsely reported stat-only changes after `read-tree`. A controlled index probe produced a filename with name-only and no bytes in numstat for equal contents, with unchanged index hashes. M2 uses `diff.autoRefreshIndex=false` and NUL numstat records. The dirty row asserts both refusal and unchanged admin bytes. |
| False title-witness premise | The existing two title-named head rows move HEAD before `operator_finish_readback.go:125–127`. N3 signs the matching scope with a different title while retaining the exact SHA. A second signed request and controlled move to the real base isolates the two guard omissions. `cmd/ailang-worldd/operator_finish_readback_test.go:219–226`, `operator_finish_readback.go:121–127`. |
| Schema | Schema 10 already admits `checks` and `commit` in `observed` v2 with owned receipt BLOBs, and `v3-card` through the existing freeze path. The current credentials `user_version` stays 11. No migration. `host/store/operator_schema.sql:12–32,48–62`, `host/store/credentials.go:44–52`. |
| Sketch scope | M1 and M3 change zero sketch lines. M2 changes `design_docs/sketches/operatoraction.ail:361,365,367,382` to shorten the pre-admission expiry text now that retry availability is conditional. Three existing cases and their branch retain the same names. `countAllowed` at :251–258 remains start=13, finish=11, launch=0. `finishPushLine` remains 10 and the pin stays at `scripts/verify_ail.sh:628–631`. Both drift tests bind the existing state transition and projection. `OperatorFinishRetryReady` performs deadline-bound store reads. No new pure exported policy exemption. Pinned `ailang prompt` ran before the sketch edit and the pinned `verify_ail.sh` results are in §6. |

## 2. Milestones and gates

| Milestone | Compiled patch | Release fence |
|---|---|---|
| M1 — judge-467 | Test-only per-row entropy and separately selectable continuation setup. | Exact before/after filtered and top-level controls. Same extra-draw witness under both selectors. Rerun the original inherited selector. |
| M2 — full successor | Validated source proof, read-only catalogue, atomic claim/carry, revalidation before freeze and new dispatch, CLI/card remedy and executable QUICKSTART. | Source and claim mutation matrix. Real-history mux walkthrough, named selector proofs, cumulative cmd race budget, whole drift and script guards. |
| M3 — N3 | Real-mux F6 tests for title-only and HEAD/title double. | Both single omissions and double, exact happy path, no new production change, cumulative cmd race budget. |

## 3. Operator output

The fresh action binds the exact retained local HEAD on its registered clean worktree, original Git parent/tree/message/committer, current pinned inputs, ordered passed checks and their immutable World membership. The signature contains a source action CAS, retained SHA and evidence digest. The digest covers the old card, exact linked push identity where present and ordered receipt bytes. While holding episode exclusion, the runner locks its claim, compares the live proof and inserts new action-prefixed check and commit rows in the claim transaction. The new action, signature, approval, card id and V3 challenge are issued separately. The existing episode session supplies only the live-input eligibility check. The prior action's proof, V3 id, decisions and credentials remain source evidence. `runEpisodeFinishWithPrep` checks the carried result and skips check and commit execution. The existing card freeze and replay build the canonical PR intent from the carried journal, link one fresh id, and restore precisely the same pending row if a delivery was lost. After a new key gesture the established V3 guard and F6 govern the new action's effects. [Design r1 `design_docs/planned/w-world-address-bar-verbs-v4.md:64–72,78–101,111–117,144–150,244–281,327–337`.]

The fresh review is allowed for expired or definitively failed remote preparation with affirmative no-send evidence. A succeeded action, uncertain or unproven dispatch, cancelled without retained commit, divergent refs or unauthenticated evidence gives no successor. Retained finish records, detach and per-credential revoke keep their dispatch receipt and worktree/credential limits. Reused operation ids return their own action. A competing or late replay of the old card cannot become approval for either action. [Design r1 :80–85,95–101,113–117,146–150,277–281. W17 :712–716, W21 :736–740, W28 :778–782.]

````text before
local commit COMMIT-SHA retained; PR confirmation REQUEST-ID expired before the push was admitted; the commit stays local and unpushed, and the World app does not offer a fresh finish review for a committed worktree yet
local commit COMMIT-SHA retained; PR confirmation REQUEST-ID verified; push rejected; the runner stopped before opening a pull request
local commit COMMIT-SHA retained; PR confirmation REQUEST-ID expired after the push was admitted; no push was dispatched and the commit stays local
````

````text after
local commit COMMIT-SHA retained; PR confirmation REQUEST-ID expired before the push was admitted; the commit stays local and unpushed
local commit COMMIT-SHA retained; PR confirmation REQUEST-ID verified; push rejected; the runner stopped before opening a pull request
local commit COMMIT-SHA retained; PR confirmation REQUEST-ID expired after the push was admitted; no push was dispatched and the commit stays local
Retained evidence verified; request a fresh finish review in the World bar.
````

The card capitalizes the status and appends the fresh-review remedy only from a live verified catalogue and a matching current source checkpoint. CLI prints the same conditional remedy on its own line. The unchanged status lines describe the earlier failure; the new review and card have separate identities. The walkthrough below is executed by `TestOperatorFinishRetainedWalkthrough` through the real mux, after substituting only its actual named fixture values.

````text successor-quickstart
Retained evidence verified; request a fresh finish review in the World bar.
episode finish EPISODE --preset PRESET --confirm-on-surface
Review retained commit COMMIT-SHA for EPISODE (draft pull request review follows)
Confirm with SSH signature
ailang-worldd service runner finish-status NEW-ACTION-ID
check "CHECK-NAME": passed
/surface/confirm/NEW-REQUEST-ID
/surface/confirm/OLD-REQUEST-ID
Conflict: request OLD-REQUEST-ID was superseded by a newer finish of EPISODE
````

````text successor-recorder-control
PATH_LENGTH TMPDIR=60 state=58 cache=58
--- PASS: TestOperatorFinishRetainedWalkthrough (6.00s)
    --- PASS: TestOperatorFinishRetainedWalkthrough/post-check-report (0.28s)
PASS
ok  	github.com/sunholo-data/ailang-world/cmd/ailang-worldd	6.436s
````

## 4. Acceptance, timing and fail sets

`fast` uses compiled selectors without listeners or Chrome. `outside` exercises the full mechanical stem and pin inventory in §5.5 except browser rows, which the Chrome driver runs separately. The acceptance names rest on the exact `=== RUN` path. Each existing test assertion modified by this sprint is accounted for in §5.4. The path clock and budget are injected. The short per-leg scratch temporary roots are disposable `g.*` names in the iteration state directory, with separate state and cache. The test `TMPDIR` is underneath a 1777 ancestor, and every root length is printed.

All whole-package legs have explicit timeouts of at least 1.5 times the pristine elapsed time. The cmd and daemon timeouts are 45m, store and the supporting packages at least 20m. The outer `bounded.py` times exceed those Go timeouts. A timeout panic, build failure, missing recorded base data or nonzero Go rc with an empty fail set is an instrument failure. The captured rc and package-qualified set carry the result, including a clean leg that emits no `FAIL SET OK` line. The final commit guard runs every guard and prints one rc per guard.

Run these commands outside the sandbox. Each shell invocation is zsh-safe. The shell drivers source the pinned tools, clear ambient GitHub credentials, keep per-leg state and cache isolated and compare against `$HOME/.ailang/state/world-iter468/base`. This block is a controller gate action.

````bash outside-gates
S="$HOME/.ailang/state/world-iter468/plan-scratch"
for m in M1 M2 M3; do
  /bin/bash "$S/outside.sh" "$S/st-$m" "$m" focused || exit
  /bin/bash "$S/outside.sh" "$S/st-$m" "$m" chrome || exit
done
/bin/bash "$S/outside.sh" "$S/st-M3" M3 whole
````

**PENDING — controller to measure** these whole cmd and daemon comparisons with the recorded base sets. `outside.sh whole` also compares store and surfacepage plain/race and inherited worktree plain/race. The Go argument below is literal after Bash sources `env.sh`.

````bash whole-cmd-daemon
go test -count=1 -timeout 45m ./cmd/ailang-worldd/
go test -count=1 -timeout 45m -race -skip "$CMD_SKIP" ./cmd/ailang-worldd/
go test -count=1 -timeout 45m ./host/daemon/
go test -count=1 -timeout 45m -race ./host/daemon/
````

**UNINFORMATIVE UNDER SANDBOX** for listener-selectable routes, the three paired Chrome readings per inherited package, whole `host/verifygate`, whole `host/broker` and the broker subprocess driver. The focused out-of-sandbox guard prints each exact selected command. No added Chrome legs. `git grep -n WORLD_CHROME -- .github/` has zero hits and the `go test` CI positive control is recorded in §6.


## 5. Branch traces and mutation gates

### 5.1 M1 — judge-467 carry

M1's before/after real-listener comparisons are **PENDING-OUTSIDE**. The identical selectivity may be checked with the supplemental recorder rehearsal without changing the stage. The exact named extra-draw witness increments the fake generator on the deliberately failed challenge draw. The refusal remains the same class and the original draw delta assertion must now fail at the named entropy row under either selector. The inherited empty review mutant removes the original empty-tree fence and must fail at `card/restart-expired`. Its instrumentation uses the subtest selector, with a required clean unmutated control.

Base recorder before rc=1, with the original 0-of-9 assertion. Stage recorder exact filter rc=0. The independent deepest read-back, record and cleanup selectors below passed.

````text m1-selectors
PATH_LENGTH TMPDIR=60 state=58 cache=58
=== RUN   TestOperatorFinishRouteWorker
=== RUN   TestOperatorFinishRouteWorker/card/restart-expired
--- PASS: TestOperatorFinishRouteWorker (6.22s)
PASS
ok  	github.com/sunholo-data/ailang-world/cmd/ailang-worldd	6.655s
PATH_LENGTH TMPDIR=60 state=58 cache=58
=== RUN   TestOperatorFinishRouteWorker
=== RUN   TestOperatorFinishRouteWorker/pr/cleanup
=== RUN   TestOperatorFinishRouteWorker/pr/cleanup/terminal-after-receipts
--- PASS: TestOperatorFinishRouteWorker (6.25s)
PASS
ok  	github.com/sunholo-data/ailang-world/cmd/ailang-worldd	6.594s
PATH_LENGTH TMPDIR=60 state=58 cache=58
=== RUN   TestOperatorFinishRouteWorker
=== RUN   TestOperatorFinishRouteWorker/pr/record-observed
=== RUN   TestOperatorFinishRouteWorker/pr/record-observed/lost-reply-once
=== RUN   TestOperatorFinishRouteWorker/pr/record-observed/lost-reply-once/stale-receipt-writer
--- PASS: TestOperatorFinishRouteWorker (6.12s)
PASS
ok  	github.com/sunholo-data/ailang-world/cmd/ailang-worldd	6.452s
PATH_LENGTH TMPDIR=60 state=58 cache=58
=== RUN   TestOperatorFinishRouteWorker
=== RUN   TestOperatorFinishRouteWorker/pr/label-unproven
--- PASS: TestOperatorFinishRouteWorker (8.75s)
PASS
ok  	github.com/sunholo-data/ailang-world/cmd/ailang-worldd	9.088s
````

````text m1-recorder-mutations
RECORDER_ONLY s11j-extra-draw-root rc=1 ran=True named_failure=True expected=True
RECORDER_ONLY s11j-extra-draw-filtered rc=1 ran=True named_failure=True expected=True
RECORDER_ONLY s11j-draw-comment-live rc=0 ran=True named_failure=False expected=True
RECORDER_ONLY s11i-inherited-empty-review-route rc=1 ran=True named_failure=True expected=True
ALL_DONE
````

````text m1-final-root
PATH_LENGTH TMPDIR=60 state=58 cache=58
--- PASS: TestOperatorFinishRouteWorker (11.95s)
PASS
PATH_LENGTH TMPDIR=60 state=58 cache=58
--- PASS: TestOperatorFinishRouteWorker (29.96s)
PASS
````

````text all-filtered-recording
RECORDER_ONLY original=215 passed=203 cleanup-dependent=12
RECORDER_ONLY cleanup-recheck=12 passed=12
RECORDER_ONLY final-selectors=215 red=0
ALL_DONE
````

### 5.2 M2 and M3 — Branch traces

| Trace | Independent witness |
|---|---|
| Source identity and exact terminal proof | Store uses the actual signed action, exact V3 frozen card, action id/digest/review and expired or failed writer. Sets a single persisted wrong source input for each negative. All receipt, DB and verb evidence comparisons begin after fixture setup. |
| HEAD and worktree | The alternate commit is real Git and matches tree, parent, author, accepted committer and message while carrying a deliberate different timestamp. Only the exact retained SHA comparison refuses it. An untracked file at the exact head isolates cleanliness. Dirty-before-readback isolates the new successor F6 check. |
| Pinned checks and World membership | The digest row changes the full pin input. Store check identities enforce receipt order, proof phase/version and source owner. The World row keeps the actual object hash and changes only the entry index. Live Git and the before/after registry snapshot stay fixed. |
| Claim binding and rollback | Both actions are signed by the repo fixture signer. A different signed source, moved generation, and a re-bound push/decision identity independently refuse. An insertion trigger rejects the last carried row after earlier inserts and the claim update have run, requiring all of them to roll back. Positive checks use the new action identity and new owner and assert that source state and authority are retained. |
| Freeze, dedup and old authorization | The carry checkpoint is re-read and verified under exclusion before the card issuer draws entropy or probes auth. Stale and changed source checks independently suppress the conditional remedy. Duplicate operation gets its own URL for both old and new actions. A simulated lost delivery uses the frozen card with identical bytes/challenge/times and no draw. The old card fails the linked action fence while otherwise pending and in time. Later the printed stale POST fails as superseded. Fresh approval of the new id can reserve only its own v1 push. |
| N3 title-only and double | Stock SHA/title reaches the existing exact-title positive/read-back path. The other title uses a matching canonical scope/title digest and World decision through the real mux. At exact retained SHA the title omission must fail the refusal. With moved HEAD and distinct subject, one omission alone still refuses and both together must fail the refusal at the paired row. |

### 5.3 Equivalence, controls and outside fixture audit

| Outside rows | Required durable or filesystem inputs and how the fixture establishes them |
|---|---|
| M1 root, entropy-challenge and restart-expired | `newFinishRoute` clones a real local bare from the temp repo, creates a registered episode worktree, launches the fixture child, writes the pinned changed path and creates the signed preparation, local commit and relevant V3 row. `finishFixtureRow` supplies the exact signed decision and request objects through the real V3 mux confirmation and drives the later reservation, Git push, PR and record even when the named positive row is filtered. The M1 root's own check/result history stays the original stub. It never uses the M2 carry reader. The restart-expired row deletes the pending V3 to simulate lost issuance and restores it afterwards. |
| M2 head, dirty, current report, checks and target receipt | Real store, outcome bytes and membership are present before the daemon launches. A real registered worktree has head, commondir, gitdir and index. The bare refs and tool traces derive from the established runner rig. The post-check report changes after local preparation, following the real MCP report aggregation shape. The exact SHA variant is a separately created matching commit using explicit command identity, then an exact compare-and-swap ref change restored by the fixture. The entry mutant starts with an existing object and an unused index above its exact membership. The target-receipt row changes only the new action's carried check after the atomic claim. |
| M2 duplicate operation, delivery and old-card | Both signed actions are created through the real mux using the original printed bar command and immutable operation id. The predecessor V3 exists as pending during the clock-isolated old-card arm. The fresh card has a separate id and challenge. Duplicate delivery deletes only the new V3 persisted row while the link evidence remains, then rechecks the full logical V3 ledger. The new-card proof publishes its own signed decision and request objects before the runner reads them. The expired row already has a retained commit and stored World outcome before it expects a fresh catalogue. |
| M3 title-only, both single-omission controls and double | The exact retained branch and base object already exist from the real Git route fixture. Each independently chosen row replaces the pending link with its own canonical request entered through the credentials store, confirms through the real mux, obtains the actual decision/request refs from the response and allows just those two GETs. The mismatch title is in the request, scope and signature. The double briefly moves the ref to the exact existing base. Restores original link, pending row and ref before the parent continues. World approvals created by the probes belong only to their own signed requests. |
| Inherited Chrome and asset pins | The captured selector inventory in §5.5 is the input. No new Chrome test. Both runs use separate temporary profiles via the inherited fixture and three paired comparisons. |

Schema implies a reserved check or commit has NULL receipt. Both typed decodes already reject it. The source reader checks the observation version and passes only decoded typed receipts, so it avoids an additional redundant phase test at that point. Branch mutants below include must-live controls. Pending rows compile before they can be classified outside.

### 5.4 Existing tests and helpers edited

| Milestone | Existing file or test | Change and assertion strength |
|---|---|---|
| M1 | `operator_finish_issue_test.go`, RouteWorker card rows | Replace parent nine-draw sum with exact per-row deltas. Keep first issuance at exactly two and subsequent replay at zero measured draws. |
| M1 | `operator_finish_route_test.go`, `operator_finish_readback_test.go`, `operator_finish_push_test.go`, `operator_finish_remote_test.go`, `operator_finish_record_test.go`, `operator_finish_cleanup_test.go` | Nine positive turns double as fixture setup under filtered selectors, with the original assertions and normal root order. |
| M2 | `operator_finish_route_test.go` fixture | Opt in to a real history for the new route. Existing stub shape and original rows retained. |
| M2 | `operator_finish_expiry_test.go`, `operator_finish_chrome_test.go` | Assert the shortened expiry remedy. The original stub remains insufficient to offer a fresh review. The Chrome DOM link-hidden assertion remains. |
| M2 | `host/store/operator_finish_terminal_test.go` | Optional real check reservation/observation setup before the existing commit. Original terminal evidence rows use the original zero-check fixture and keep their assertions. |
| M3 | `operator_finish_readback_test.go` | Add signed title-only and combined HEAD/title arms, with the original exact pass control and existing unmodified refusal arms. |

Commit-creating calls in the changed test fixtures use explicit command-line identity. Base branches unchanged by test-only selection setup still pass through the same fixture calls.

| Test call | Identity |
|---|---|
| RouteWorker existing temporary HEAD `commit-tree`, base `operator_finish_route_test.go:417–418` | `-c user.name=Fixture -c user.email=fixture@invalid` |
| F6 existing `commit -q --allow-empty`, base `operator_finish_readback_test.go:219–224` | `-c user.name=Fixture -c user.email=fixture@invalid` |
| Push fixture existing bare `commit-tree`, base `operator_finish_push_test.go:62` | `-c user.name=Fixture -c user.email=fixture@invalid` |
| Retained head row alternate `commit-tree` | `-c user.name=Fixture -c user.email=fixture@invalid`, plus the exact signed author/committer from the existing commit spec and deliberate alternate dates. |
| Production `commit-tree` exercised by the runner tests | Existing signed `GIT_COMMITTER_NAME/EMAIL` and pinned actor `GIT_AUTHOR_NAME/EMAIL` explicitly set in `operator_finish_tree.go:363–366`. The inherited initial Git fixture uses explicit `-c user.name=se -c user.email=se@example.invalid` at `cmd/ailang-worldd/session_new_test.go:43`. No GitHub service or real repository receives a write. |

### 5.5 Stem selectors and asset inventories

`stem-inventory.py` enumerates matching Go test files/functions, finish family helpers, golden/pin and QUICKSTART readers and the fixed scope guards. The output supplies each exact package selector to acceptance. Its independent fabricated name must read `MISSING`. `stem-list.txt` is the controller's union input. The stage logs below include file-by-file ancestry and package selectors.

````text stem-M1
FILE cmd/ailang-worldd/operator_finish_cleanup_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_issue_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_push_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_readback_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_record_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_remote_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_route_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
NEGATIVE TestEpisodeFinishFabricatedS11j MISSING
SELECT cmd/ailang-worldd TestAwaitVerbConfirmationEnds|TestCLICredentialWriterSites|TestCanonicalFinishArgv|TestConfirmPageConfirmsWithAPasskeyInChrome|TestConfirmPageShowsTheFinishPromptInChrome|TestDemoPublishManifestAbsent|TestDemoSeedApprovalBudgetControl|TestDemoSeedApprovalControls|TestDemoSeedApprovalPacket|TestDemoSeedAuthenticatedCommits|TestDemoSeedCommitFailures|TestDemoSeedEndToEnd|TestDemoSeedHelpPreparation|TestDemoSeedM4bBoundaryControls|TestDemoSeedManifestReferences|TestDemoSeedPacketControls|TestDemoSeedPacketObjectControls|TestDemoSeedPreflightRefusals|TestDemoSeedProofStage|TestDemoSeedReadTestCheck|TestDemoSeedRejectsToolReportRefusals|TestDemoSeedRequiredIdentities|TestDemoSeedRosterKindMismatchRefuses|TestDemoSeedRosterPageControls|TestDemoSeedToolGuardControls|TestDemoSeedWhyNamedLinks|TestEpisodeFinishApprovalReuse|TestEpisodeFinishAttributionCommitDryRunAC5AC6|TestEpisodeFinishBytesAC8|TestEpisodeFinishChangeBaseNewestFirstParent|TestEpisodeFinishChecksAC3|TestEpisodeFinishCredentialsMismatch|TestEpisodeFinishDeclineAC7|TestEpisodeFinishDetachAfterRecord|TestEpisodeFinishDetachedPushFailedRefuses|TestEpisodeFinishDispatchAC9AC11AC12|TestEpisodeFinishFenceAC1|TestEpisodeFinishFinishedRerun|TestEpisodeFinishFixupBranchMovedRefuses|TestEpisodeFinishFixupKilledAfterCommitNotFinished|TestEpisodeFinishFixupReattach|TestEpisodeFinishFixupRound|TestEpisodeFinishHelp|TestEpisodeFinishInfersPresetFromStartRecord|TestEpisodeFinishOutcomesAC10|TestEpisodeFinishProtected|TestEpisodeFinishRecordFailureKeepsSession|TestEpisodeFinishRerunAC10|TestEpisodeFinishResumeAC13|TestEpisodeFinishResumeGuards|TestEpisodeFinishReuseTermsEach|TestEpisodeFinishRevokeFailureF10|TestEpisodeFinishRevokeRealErrorIsF10|TestEpisodeFinishStaleRoundBodyRefused|TestEpisodeFinishUnsandboxedAC4|TestEpisodeFinishValidationAC2|TestFinishConfirmOnSurfaceDispatchesTheNamedDecision|TestFinishConfirmOnSurfaceInChrome|TestFinishConfirmOnSurfaceKeepsTheCommit|TestFinishConfirmOnSurfaceOpensThePR|TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision|TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck|TestFinishConfirmOnSurfaceRefusesBeforeTheStore|TestFinishConfirmOnSurfaceRerunsAndTypedPrompt|TestFinishConfirmOnSurfaceResumeReusesTheApproval|TestFinishMarkdownCLIRefusalsLoopback|TestFinishMarkdownOrderCapAndAC5|TestFinishProductionGHArgv|TestFinishProductionGHIdentity|TestFinishPromptIsTheGolden|TestFinishRepository|TestFinishRevokeSessionIDs|TestFinishSharedScrubVectors|TestFinishVerbRequestFields|TestMarketingDocumentedServeSelectsStill|TestOperatorCommitFailed|TestOperatorCommitFailureInputRecheck|TestOperatorCommitIdentity|TestOperatorCommitReconcile|TestOperatorCommitReservationFence|TestOperatorCommitResumeReserved|TestOperatorFakePresetEligibility|TestOperatorFileAllowanceOrigin|TestOperatorFilePublicationAdmission|TestOperatorFileReadbackMetadata|TestOperatorFilesReconcile|TestOperatorFinishAuth|TestOperatorFinishAuthInstall|TestOperatorFinishBodyChecks|TestOperatorFinishCaptureBounds|TestOperatorFinishCardState|TestOperatorFinishChecks|TestOperatorFinishCleanupCredentialFreeze|TestOperatorFinishCleanupFences|TestOperatorFinishConfigReplacement|TestOperatorFinishF1|TestOperatorFinishJournalOnce|TestOperatorFinishManifestCapture|TestOperatorFinishNoProof|TestOperatorFinishPrep|TestOperatorFinishPrepExpiry|TestOperatorFinishProofScope|TestOperatorFinishPushChildLock|TestOperatorFinishReadReplacement|TestOperatorFinishReadiness|TestOperatorFinishReadyRoute|TestOperatorFinishResumeEvidence|TestOperatorFinishRouteWorker|TestOperatorFinishStale|TestOperatorFinishSuccessorAdmissionRefused|TestOperatorFinishTTYParity|TestOperatorFinishToolPins|TestOperatorFinishUnsandboxed|TestOperatorFinishVerbArgv|TestOperatorFinishWalkthroughInChrome|TestOperatorFinishWorktreeFence|TestOperatorFinishWorldEvidence|TestOperatorMintRecovery|TestOperatorMintRecoveryArgs|TestOperatorMintRecoveryLockedRead|TestOperatorMintTokenReadback|TestOperatorProductionDeadlines|TestOperatorStartCollisions|TestOperatorStartOnce|TestOperatorStartWalkthroughInChrome|TestOperatorWorktreeDispositionCAS|TestOperatorWorktreeWindow|TestPasskeyFixtureGeneratorRefuses|TestPasskeyPageRecordsTheFixtures|TestPollVerbRequestRechecks|TestPresetCheckMatcherUsesProfileGrammarAndTimeout|TestPresetDeclineAndNoTerminal|TestPresetDerivedCollisionsAndExistingBranch|TestPresetInitSeToolsModeAndModel|TestPresetRefusalsBeforeDaemon|TestPresetSharedGraderVectors|TestPresetStartLocalBaseAndPinnedHistory|TestPresetVerbsAndService|TestProfileInitAilangAndLifecycle|TestProfileInitGoRepo|TestProfileInitHelp|TestProfileInitPackageJSON|TestProfileInitPythonUvRepo|TestProfileInitQuickstartLineMatchesTheCLI|TestProfileInitRefusals|TestProfileInitShapesMatchTheMeasuredProfiles|TestProfileInitWritesNothingWhenACommandIsNotInItsToolchain|TestProfileInitWritesOnceExclusively|TestPutFinishVerbRequestRefusals|TestQuickstartAttendedStepsBoxMatchesSection9|TestQuickstartRunnerMintRecovery|TestQuickstartSection10FlagsMatchTheCLI|TestQuickstartSection11FlagsMatchTheCLI|TestQuickstartSection18CardMatchesThePage|TestQuickstartSection18FlagsMatchTheCLI|TestQuickstartSection19MatchesTheBar|TestQuickstartSection20MatchesTheFinishFlag|TestQuickstartSection22RunsVerbatim|TestQuickstartSection9FlagsMatchTheCLI|TestQuickstartServiceSectionMatchesTheCLIHelp|TestReadBackFinishDecision|TestRunnerPathRefusalClasses|TestServeExamplesDirDefault|TestServeExecFlagsReachTheDaemonConfig|TestServeRunCapsFlags|TestSessionMintGrantsExpireWithTheSession|TestSessionRevokeByEpisode|TestSessionRootBudgets|TestSurfaceCardLinks|TestSurfaceIndexFetchReports|TestSurfaceIndexFlagRefusals|TestSurfaceIndexHelp|TestSurfaceIndexLoadRig|TestSurfaceIndexRigBounds|TestSurfaceIndexRigFlagRefusals|TestSurfaceIndexValidate|TestVerbBarEpisodeReportInChrome|TestVerbBarWhyInChrome|TestVerbRouteWhyIsTheCLIs|TestWhyBarAdmissionIsTheCLIs|TestWhyCharacterisedPaths|TestWriteFileAtomic
SELECT host/appmanifest TestNarrowGrants|TestParseIsClosed|TestReadCatalog|TestShippedExampleIsValid|TestValidateRefusals
SELECT host/broker TestQuickstartProtectedContract|TestQuickstartSection10ProfilesLoad
SELECT host/daemon TestAGUIBudgetDerivation|TestAGUIClientDisconnectReturns|TestAGUIEntryValueEqualsLogRoute|TestAGUIGlobalCap|TestAGUIGoldenRun|TestAGUIInputErrors|TestAGUIQuickstartControl|TestAGUIRESTGapCrossed|TestAGUIReadPostureMatchesLog|TestAGUIReadStoreSeam|TestAGUIRejectsGET|TestAGUIResumeExact|TestAGUISeesDirectStoreCommit|TestAGUISeveranceResumable|TestAGUIShutdownEndsRuns|TestAGUISlowBodyNeverTruncates|TestAGUISlowReaderCutIsResumable|TestAGUIStockClientStateResume|TestAGUIStoreErrorIsRunError|TestApprovalRoutesRefuseForeignHost|TestApprovalRoutesRegistered|TestApprovePageRoutes|TestConfirmPageAssetsServed|TestConfirmRoutesRegistered|TestConfirmationCardServed|TestConfirmationLinksRequireVerifiedEpisodeAndRecordedFinish|TestDaemonCallerInventoryAliasControl|TestDaemonCredentialWriterSites|TestDaemonDependencyAllowlist|TestDecidePageAssets|TestDecidePageFieldTable|TestEpisodeFinishApproveRefusesRecord|TestEpisodeFinishAuthorizationPrecedesBody|TestEpisodeFinishOperatorProofAC11|TestEpisodeFinishOperatorProofExpiryBoundary|TestEpisodeFinishRecordRechecksScopeExpiry|TestEpisodeFinishRecordReuseAndSingleUse|TestEpisodeFinishScopeExpiry|TestEpisodeFinishTerminalApprovalReuse|TestExecStartupRefusalTable|TestMCPAmbientExportsAbsent|TestMCPCrossSurfaceExactSet|TestMCPQuickstartPayloadsVerbatim|TestMCPToolsListMatchesAgentCard|TestOperatorAdmissionHTTP|TestOperatorCardAssets|TestOperatorConfirmHTTP|TestOperatorConfirmProjection|TestOperatorConfirmationAdmissionNeighbours|TestOperatorFinishAdmission|TestOperatorFinishCardRejectsForeignPRLink|TestOperatorFinishLinkedCard|TestOperatorLinksProjection|TestOperatorReplayConflicts|TestOperatorReviewRefusesForgedCatalogue|TestQuickstartDecisionPacketSection|TestRequestsJSONConfirmations|TestRequestsJSONConfirmationsGolden|TestSeToolsA2AEndToEnd|TestSeToolsA2APostEffectFailureIsMapped|TestSeToolsE2EBinaryVersions|TestSeToolsExamplesSearchWithoutCorpusRefuses|TestSeToolsMCPEndToEnd|TestSeToolsMCPPostEffectFailureIsLogged|TestSeToolsMCPVisibilityFollowsGrants|TestSeToolsModuleRootResolvesBareImports|TestSeToolsPackageCacheResolvesRegistryImports|TestSeToolsQuickstartPayloadsVerbatim|TestSeToolsSurfaceTaggedInLog|TestSeToolsWorkspaceExecWithoutProfileRefuses|TestSurfaceAppRoutes|TestSurfaceFollowChrome|TestSurfaceFontRoute|TestSurfaceLiveChrome|TestSurfaceModelLiveCursor|TestSurfacePage|TestSurfaceScriptRoute|TestSurfaceSecurityHeaders|TestSurfaceVerbOutcomes|TestWorkbenchLiveChromeDrill|TestWorkbenchLiveQuickstartControl|TestWorkbenchPacketEvidenceOnlyThroughRowOneOhFive|TestWorkbenchPacketRefusals|TestWorkbenchPacketValidated|TestWorkspaceExecEpisodeSelectsItsProfile
SELECT host/store TestCommitFinishRecord|TestNoNewDeadlineFreeStoreReads|TestOperatorActionLifecycleLaw|TestOperatorDerivationLaws|TestOperatorFinishPushStatus|TestOperatorSchema10|TestOperatorSchema10Constraints|TestProductionContextRoots|TestProductionGoSurface|TestStoreDeadlineGuardDynamic|TestStoreSurfaceTakesContext
SELECT host/surfacepage TestAddressHintsArePinned|TestConfirmCardGolden|TestConfirmPageAssets|TestConfirmPageFailsClosed|TestConfirmPageFieldTable|TestConfirmPageMessage|TestConfirmPageRendersText|TestConfirmPageShowsRefusals|TestConfirmPageStates|TestConfirmPageSubmitsAPasskey|TestConfirmPageSubmitsAnSSHSIG|TestGlyphsSevenBranes|TestHeadCameraUsesTimelineGeometry|TestHistoricalHeadSliceRetainsTheScene|TestLayoutDeterministic|TestLayoutGolden|TestLayoutRigFacts|TestLinksAndBadges|TestNeedsYouConfirmationEmbeddedNewline|TestNeedsYouConfirmationsNonArray|TestNeedsYouListsConfirmations|TestNeedsYouListsDecisions|TestOperatorBarStartReview|TestOperatorCardLinkAllowlist|TestOperatorCardStatusDisconnected|TestOperatorDuplicateTap|TestOperatorFinishBarReview|TestOperatorLinkAllowlist|TestOperatorLiteralTask|TestOperatorOtherVerbParity|TestOperatorPanelLatest|TestOperatorPanelNetwork|TestOperatorReconnect|TestPreviewScriptMatchesEmbeddedBundle|TestRelativeTimeBoundaries|TestSurfaceAppFollow|TestSurfaceAppMatchesWorkingCopy|TestSurfaceAppNoRootAttributeSelector|TestSurfaceAppPure|TestSurfaceAppShellAssembly|TestSurfaceAppTextIsSelectable|TestSurfaceAppVerbs|TestSurfaceDisplayTitle|TestSurfaceModelDeterministic|TestSurfaceModelGolden|TestSurfaceModelRules|TestSurfaceModelTitles|TestSurfaceModelToday|TestSurfaceStackModelGolden|TestSurfaceStackModelRules|TestVerbDecidePrefixBoundary
````

````text stem-M2
FILE cmd/ailang-worldd/operator_finish_card.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRetainedWalkthrough TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_chrome_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRetainedWalkthrough TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_cleanup_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRetainedWalkthrough TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_expiry_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRetainedWalkthrough TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_issue_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRetainedWalkthrough TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_local.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRetainedWalkthrough TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_push_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRetainedWalkthrough TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_readback.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRetainedWalkthrough TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_readback_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRetainedWalkthrough TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_record_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRetainedWalkthrough TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_remote_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRetainedWalkthrough TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_retained_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRetainedWalkthrough TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_route_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRetainedWalkthrough TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_runner.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRetainedWalkthrough TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_successor.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRetainedWalkthrough TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_tree.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRetainedWalkthrough TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE host/daemon/surface_operator_read.go TestOperatorAdmissionHTTP TestOperatorCardAssets TestOperatorConfirmHTTP TestOperatorConfirmProjection TestOperatorConfirmationAdmissionNeighbours TestOperatorFinishAdmission TestOperatorFinishCardRejectsForeignPRLink TestOperatorFinishLinkedCard TestOperatorLinksProjection TestOperatorReplayConflicts TestOperatorReviewRefusesForgedCatalogue
FILE host/store/operator_cas.go TestOperatorClaimBeforeExpiry TestOperatorClaimRace TestOperatorStepGuards TestOperatorStepRestart
FILE host/store/operator_finish_push.go TestCommitFinishRecord TestFailOperatorFinishPush TestNextOperatorFinishCard TestOperatorFinishAdmittedExpiry TestOperatorFinishCardExpiry TestOperatorFinishCardLink TestOperatorFinishCleanupCAS TestOperatorFinishCompletedLaunch TestOperatorFinishExpiryDispatchRace TestOperatorFinishLinkedCard TestOperatorFinishLinkedCardSchema9 TestOperatorFinishPushDispatch TestOperatorFinishPushReservation TestOperatorFinishPushStatus TestOperatorFinishReadiness TestOperatorFinishRemoteSteps TestOperatorFinishRetainedSource TestOperatorFinishRetryReady TestOperatorFinishSuccessorClaim TestOperatorFinishTerminalEvidence TestPutLinkedVerbRequest
FILE host/store/operator_finish_review.go TestCommitFinishRecord TestFailOperatorFinishPush TestNextOperatorFinishCard TestOperatorFinishAdmittedExpiry TestOperatorFinishCardExpiry TestOperatorFinishCardLink TestOperatorFinishCleanupCAS TestOperatorFinishCompletedLaunch TestOperatorFinishExpiryDispatchRace TestOperatorFinishLinkedCard TestOperatorFinishLinkedCardSchema9 TestOperatorFinishPushDispatch TestOperatorFinishPushReservation TestOperatorFinishPushStatus TestOperatorFinishReadiness TestOperatorFinishRemoteSteps TestOperatorFinishRetainedSource TestOperatorFinishRetryReady TestOperatorFinishSuccessorClaim TestOperatorFinishTerminalEvidence TestPutLinkedVerbRequest
FILE host/store/operator_finish_successor.go TestCommitFinishRecord TestFailOperatorFinishPush TestNextOperatorFinishCard TestOperatorFinishAdmittedExpiry TestOperatorFinishCardExpiry TestOperatorFinishCardLink TestOperatorFinishCleanupCAS TestOperatorFinishCompletedLaunch TestOperatorFinishExpiryDispatchRace TestOperatorFinishLinkedCard TestOperatorFinishLinkedCardSchema9 TestOperatorFinishPushDispatch TestOperatorFinishPushReservation TestOperatorFinishPushStatus TestOperatorFinishReadiness TestOperatorFinishRemoteSteps TestOperatorFinishRetainedSource TestOperatorFinishRetryReady TestOperatorFinishSuccessorClaim TestOperatorFinishTerminalEvidence TestPutLinkedVerbRequest
FILE host/store/operator_finish_successor_test.go TestCommitFinishRecord TestFailOperatorFinishPush TestNextOperatorFinishCard TestOperatorFinishAdmittedExpiry TestOperatorFinishCardExpiry TestOperatorFinishCardLink TestOperatorFinishCleanupCAS TestOperatorFinishCompletedLaunch TestOperatorFinishExpiryDispatchRace TestOperatorFinishLinkedCard TestOperatorFinishLinkedCardSchema9 TestOperatorFinishPushDispatch TestOperatorFinishPushReservation TestOperatorFinishPushStatus TestOperatorFinishReadiness TestOperatorFinishRemoteSteps TestOperatorFinishRetainedSource TestOperatorFinishRetryReady TestOperatorFinishSuccessorClaim TestOperatorFinishTerminalEvidence TestPutLinkedVerbRequest
FILE host/store/operator_finish_terminal_test.go TestCommitFinishRecord TestFailOperatorFinishPush TestNextOperatorFinishCard TestOperatorFinishAdmittedExpiry TestOperatorFinishCardExpiry TestOperatorFinishCardLink TestOperatorFinishCleanupCAS TestOperatorFinishCompletedLaunch TestOperatorFinishExpiryDispatchRace TestOperatorFinishLinkedCard TestOperatorFinishLinkedCardSchema9 TestOperatorFinishPushDispatch TestOperatorFinishPushReservation TestOperatorFinishPushStatus TestOperatorFinishReadiness TestOperatorFinishRemoteSteps TestOperatorFinishRetainedSource TestOperatorFinishRetryReady TestOperatorFinishSuccessorClaim TestOperatorFinishTerminalEvidence TestPutLinkedVerbRequest
NEGATIVE TestEpisodeFinishFabricatedS11j MISSING
SELECT cmd/ailang-worldd TestAwaitVerbConfirmationEnds|TestCLICredentialWriterSites|TestCanonicalFinishArgv|TestConfirmPageConfirmsWithAPasskeyInChrome|TestConfirmPageShowsTheFinishPromptInChrome|TestDemoPublishManifestAbsent|TestDemoSeedApprovalBudgetControl|TestDemoSeedApprovalControls|TestDemoSeedApprovalPacket|TestDemoSeedAuthenticatedCommits|TestDemoSeedCommitFailures|TestDemoSeedEndToEnd|TestDemoSeedHelpPreparation|TestDemoSeedM4bBoundaryControls|TestDemoSeedManifestReferences|TestDemoSeedPacketControls|TestDemoSeedPacketObjectControls|TestDemoSeedPreflightRefusals|TestDemoSeedProofStage|TestDemoSeedReadTestCheck|TestDemoSeedRejectsToolReportRefusals|TestDemoSeedRequiredIdentities|TestDemoSeedRosterKindMismatchRefuses|TestDemoSeedRosterPageControls|TestDemoSeedToolGuardControls|TestDemoSeedWhyNamedLinks|TestEpisodeFinishApprovalReuse|TestEpisodeFinishAttributionCommitDryRunAC5AC6|TestEpisodeFinishBytesAC8|TestEpisodeFinishChangeBaseNewestFirstParent|TestEpisodeFinishChecksAC3|TestEpisodeFinishCredentialsMismatch|TestEpisodeFinishDeclineAC7|TestEpisodeFinishDetachAfterRecord|TestEpisodeFinishDetachedPushFailedRefuses|TestEpisodeFinishDispatchAC9AC11AC12|TestEpisodeFinishFenceAC1|TestEpisodeFinishFinishedRerun|TestEpisodeFinishFixupBranchMovedRefuses|TestEpisodeFinishFixupKilledAfterCommitNotFinished|TestEpisodeFinishFixupReattach|TestEpisodeFinishFixupRound|TestEpisodeFinishHelp|TestEpisodeFinishInfersPresetFromStartRecord|TestEpisodeFinishOutcomesAC10|TestEpisodeFinishProtected|TestEpisodeFinishRecordFailureKeepsSession|TestEpisodeFinishRerunAC10|TestEpisodeFinishResumeAC13|TestEpisodeFinishResumeGuards|TestEpisodeFinishReuseTermsEach|TestEpisodeFinishRevokeFailureF10|TestEpisodeFinishRevokeRealErrorIsF10|TestEpisodeFinishStaleRoundBodyRefused|TestEpisodeFinishUnsandboxedAC4|TestEpisodeFinishValidationAC2|TestFinishConfirmOnSurfaceDispatchesTheNamedDecision|TestFinishConfirmOnSurfaceInChrome|TestFinishConfirmOnSurfaceKeepsTheCommit|TestFinishConfirmOnSurfaceOpensThePR|TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision|TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck|TestFinishConfirmOnSurfaceRefusesBeforeTheStore|TestFinishConfirmOnSurfaceRerunsAndTypedPrompt|TestFinishConfirmOnSurfaceResumeReusesTheApproval|TestFinishMarkdownCLIRefusalsLoopback|TestFinishMarkdownOrderCapAndAC5|TestFinishProductionGHArgv|TestFinishProductionGHIdentity|TestFinishPromptIsTheGolden|TestFinishRepository|TestFinishRevokeSessionIDs|TestFinishSharedScrubVectors|TestFinishVerbRequestFields|TestMarketingDocumentedServeSelectsStill|TestOperatorCommitFailed|TestOperatorCommitFailureInputRecheck|TestOperatorCommitIdentity|TestOperatorCommitReconcile|TestOperatorCommitReservationFence|TestOperatorCommitResumeReserved|TestOperatorFakePresetEligibility|TestOperatorFileAllowanceOrigin|TestOperatorFilePublicationAdmission|TestOperatorFileReadbackMetadata|TestOperatorFilesReconcile|TestOperatorFinishAuth|TestOperatorFinishAuthInstall|TestOperatorFinishBodyChecks|TestOperatorFinishCaptureBounds|TestOperatorFinishCardState|TestOperatorFinishChecks|TestOperatorFinishCleanupCredentialFreeze|TestOperatorFinishCleanupFences|TestOperatorFinishConfigReplacement|TestOperatorFinishF1|TestOperatorFinishJournalOnce|TestOperatorFinishManifestCapture|TestOperatorFinishNoProof|TestOperatorFinishPrep|TestOperatorFinishPrepExpiry|TestOperatorFinishProofScope|TestOperatorFinishPushChildLock|TestOperatorFinishReadReplacement|TestOperatorFinishReadiness|TestOperatorFinishReadyRoute|TestOperatorFinishResumeEvidence|TestOperatorFinishRetainedWalkthrough|TestOperatorFinishRouteWorker|TestOperatorFinishStale|TestOperatorFinishSuccessorAdmissionRefused|TestOperatorFinishTTYParity|TestOperatorFinishToolPins|TestOperatorFinishUnsandboxed|TestOperatorFinishVerbArgv|TestOperatorFinishWalkthroughInChrome|TestOperatorFinishWorktreeFence|TestOperatorFinishWorldEvidence|TestOperatorMintRecovery|TestOperatorMintRecoveryArgs|TestOperatorMintRecoveryLockedRead|TestOperatorMintTokenReadback|TestOperatorProductionDeadlines|TestOperatorStartCollisions|TestOperatorStartOnce|TestOperatorStartWalkthroughInChrome|TestOperatorWorktreeDispositionCAS|TestOperatorWorktreeWindow|TestPasskeyFixtureGeneratorRefuses|TestPasskeyPageRecordsTheFixtures|TestPollVerbRequestRechecks|TestPresetCheckMatcherUsesProfileGrammarAndTimeout|TestPresetDeclineAndNoTerminal|TestPresetDerivedCollisionsAndExistingBranch|TestPresetInitSeToolsModeAndModel|TestPresetRefusalsBeforeDaemon|TestPresetSharedGraderVectors|TestPresetStartLocalBaseAndPinnedHistory|TestPresetVerbsAndService|TestProfileInitAilangAndLifecycle|TestProfileInitGoRepo|TestProfileInitHelp|TestProfileInitPackageJSON|TestProfileInitPythonUvRepo|TestProfileInitQuickstartLineMatchesTheCLI|TestProfileInitRefusals|TestProfileInitShapesMatchTheMeasuredProfiles|TestProfileInitWritesNothingWhenACommandIsNotInItsToolchain|TestProfileInitWritesOnceExclusively|TestPutFinishVerbRequestRefusals|TestQuickstartAttendedStepsBoxMatchesSection9|TestQuickstartRunnerMintRecovery|TestQuickstartSection10FlagsMatchTheCLI|TestQuickstartSection11FlagsMatchTheCLI|TestQuickstartSection18CardMatchesThePage|TestQuickstartSection18FlagsMatchTheCLI|TestQuickstartSection19MatchesTheBar|TestQuickstartSection20MatchesTheFinishFlag|TestQuickstartSection22RunsVerbatim|TestQuickstartSection9FlagsMatchTheCLI|TestQuickstartServiceSectionMatchesTheCLIHelp|TestReadBackFinishDecision|TestRunnerPathRefusalClasses|TestServeExamplesDirDefault|TestServeExecFlagsReachTheDaemonConfig|TestServeRunCapsFlags|TestSessionMintGrantsExpireWithTheSession|TestSessionRevokeByEpisode|TestSessionRootBudgets|TestSurfaceCardLinks|TestSurfaceIndexFetchReports|TestSurfaceIndexFlagRefusals|TestSurfaceIndexHelp|TestSurfaceIndexLoadRig|TestSurfaceIndexRigBounds|TestSurfaceIndexRigFlagRefusals|TestSurfaceIndexValidate|TestVerbBarEpisodeReportInChrome|TestVerbBarWhyInChrome|TestVerbRouteWhyIsTheCLIs|TestWhyBarAdmissionIsTheCLIs|TestWhyCharacterisedPaths|TestWriteFileAtomic
SELECT host/appmanifest TestNarrowGrants|TestParseIsClosed|TestReadCatalog|TestShippedExampleIsValid|TestValidateRefusals
SELECT host/broker TestQuickstartProtectedContract|TestQuickstartSection10ProfilesLoad
SELECT host/daemon TestAGUIBudgetDerivation|TestAGUIClientDisconnectReturns|TestAGUIEntryValueEqualsLogRoute|TestAGUIGlobalCap|TestAGUIGoldenRun|TestAGUIInputErrors|TestAGUIQuickstartControl|TestAGUIRESTGapCrossed|TestAGUIReadPostureMatchesLog|TestAGUIReadStoreSeam|TestAGUIRejectsGET|TestAGUIResumeExact|TestAGUISeesDirectStoreCommit|TestAGUISeveranceResumable|TestAGUIShutdownEndsRuns|TestAGUISlowBodyNeverTruncates|TestAGUISlowReaderCutIsResumable|TestAGUIStockClientStateResume|TestAGUIStoreErrorIsRunError|TestApprovalRoutesRefuseForeignHost|TestApprovalRoutesRegistered|TestApprovePageRoutes|TestConfirmPageAssetsServed|TestConfirmRoutesRegistered|TestConfirmationCardServed|TestConfirmationLinksRequireVerifiedEpisodeAndRecordedFinish|TestDaemonCallerInventoryAliasControl|TestDaemonCredentialWriterSites|TestDaemonDependencyAllowlist|TestDecidePageAssets|TestDecidePageFieldTable|TestEpisodeFinishApproveRefusesRecord|TestEpisodeFinishAuthorizationPrecedesBody|TestEpisodeFinishOperatorProofAC11|TestEpisodeFinishOperatorProofExpiryBoundary|TestEpisodeFinishRecordRechecksScopeExpiry|TestEpisodeFinishRecordReuseAndSingleUse|TestEpisodeFinishScopeExpiry|TestEpisodeFinishTerminalApprovalReuse|TestExecStartupRefusalTable|TestLiveScriptContract|TestMCPAmbientExportsAbsent|TestMCPCrossSurfaceExactSet|TestMCPQuickstartPayloadsVerbatim|TestMCPToolsListMatchesAgentCard|TestOperatorAdmissionHTTP|TestOperatorCardAssets|TestOperatorConfirmHTTP|TestOperatorConfirmProjection|TestOperatorConfirmationAdmissionNeighbours|TestOperatorFinishAdmission|TestOperatorFinishCardRejectsForeignPRLink|TestOperatorFinishLinkedCard|TestOperatorLinksProjection|TestOperatorReplayConflicts|TestOperatorReviewRefusesForgedCatalogue|TestPasskeyPageRoutes|TestQuickstartDecisionPacketSection|TestRequestsJSONConfirmations|TestRequestsJSONConfirmationsGolden|TestSeToolsA2AEndToEnd|TestSeToolsA2APostEffectFailureIsMapped|TestSeToolsE2EBinaryVersions|TestSeToolsExamplesSearchWithoutCorpusRefuses|TestSeToolsMCPEndToEnd|TestSeToolsMCPPostEffectFailureIsLogged|TestSeToolsMCPVisibilityFollowsGrants|TestSeToolsModuleRootResolvesBareImports|TestSeToolsPackageCacheResolvesRegistryImports|TestSeToolsQuickstartPayloadsVerbatim|TestSeToolsRunBenchmarkTasksEndToEnd|TestSeToolsRunEnvGrantAndBudget|TestSeToolsRunReplayIsByteEqual|TestSeToolsSurfaceTaggedInLog|TestSeToolsWorkspaceExecWithoutProfileRefuses|TestSupportedWorkbenchQueryTruthTable|TestSurfaceAppRoutes|TestSurfaceFollowChrome|TestSurfaceFontRoute|TestSurfaceLiveChrome|TestSurfaceModelLiveCursor|TestSurfacePage|TestSurfaceScriptRoute|TestSurfaceSecurityHeaders|TestSurfaceVerbOutcomes|TestWorkbenchErrorPageInert|TestWorkbenchLiveChromeDrill|TestWorkbenchLiveCursorCrossesGap|TestWorkbenchLiveCursorIsResumable|TestWorkbenchLiveQuickstartControl|TestWorkbenchLiveScriptRoute|TestWorkbenchLiveScriptTag|TestWorkbenchLiveStoreError|TestWorkbenchNextLinkOverflowGuard|TestWorkbenchObjectGrade|TestWorkbenchObjectProvenanceWalk|TestWorkbenchPacketEvidenceOnlyThroughRowOneOhFive|TestWorkbenchPacketRefusals|TestWorkbenchPacketRosterAnchoredBounds|TestWorkbenchPacketRosterTestedAndProven|TestWorkbenchPacketValidated|TestWorkbenchPagingProbeStoreError|TestWorkbenchPayloadPreviewBound|TestWorkbenchRefusalBranches|TestWorkbenchRendersSeededWorldAndTimeline|TestWorkbenchRouteIsReadOnly|TestWorkbenchSecurityHeaders|TestWorkbenchSelectedEntry|TestWorkbenchStillAllRegions|TestWorkbenchTimelineBound|TestWorkbenchTimelinePaging|TestWorkbenchWorldPane|TestWorkspaceExecEpisodeSelectsItsProfile
SELECT host/store TestCommitFinishRecord|TestFailOperatorFinishPush|TestNextOperatorFinishCard|TestNoNewDeadlineFreeStoreReads|TestOperatorActionLifecycleLaw|TestOperatorClaimBeforeExpiry|TestOperatorClaimRace|TestOperatorDerivationLaws|TestOperatorFinishAdmittedExpiry|TestOperatorFinishCardExpiry|TestOperatorFinishCardLink|TestOperatorFinishCleanupCAS|TestOperatorFinishCompletedLaunch|TestOperatorFinishExpiryDispatchRace|TestOperatorFinishLinkedCard|TestOperatorFinishLinkedCardSchema9|TestOperatorFinishPushDispatch|TestOperatorFinishPushReservation|TestOperatorFinishPushStatus|TestOperatorFinishReadiness|TestOperatorFinishRemoteSteps|TestOperatorFinishRetainedSource|TestOperatorFinishRetryReady|TestOperatorFinishSuccessorClaim|TestOperatorFinishTerminalEvidence|TestOperatorSchema10|TestOperatorSchema10Constraints|TestOperatorStepGuards|TestOperatorStepRestart|TestProductionContextRoots|TestProductionGoSurface|TestPutLinkedVerbRequest|TestStoreDeadlineGuardDynamic|TestStoreSurfaceTakesContext
SELECT host/surfacepage TestAddressHintsArePinned|TestConfirmCardGolden|TestConfirmPageAssets|TestConfirmPageFailsClosed|TestConfirmPageFieldTable|TestConfirmPageMessage|TestConfirmPageRendersText|TestConfirmPageShowsRefusals|TestConfirmPageStates|TestConfirmPageSubmitsAPasskey|TestConfirmPageSubmitsAnSSHSIG|TestGlyphsSevenBranes|TestHeadCameraUsesTimelineGeometry|TestHistoricalHeadSliceRetainsTheScene|TestLayoutDeterministic|TestLayoutGolden|TestLayoutRigFacts|TestLinksAndBadges|TestNeedsYouConfirmationEmbeddedNewline|TestNeedsYouConfirmationsNonArray|TestNeedsYouListsConfirmations|TestNeedsYouListsDecisions|TestOperatorBarStartReview|TestOperatorCardLinkAllowlist|TestOperatorCardStatusDisconnected|TestOperatorDuplicateTap|TestOperatorFinishBarReview|TestOperatorLinkAllowlist|TestOperatorLiteralTask|TestOperatorOtherVerbParity|TestOperatorPanelLatest|TestOperatorPanelNetwork|TestOperatorReconnect|TestPreviewScriptMatchesEmbeddedBundle|TestRelativeTimeBoundaries|TestSurfaceAppFollow|TestSurfaceAppMatchesWorkingCopy|TestSurfaceAppNoRootAttributeSelector|TestSurfaceAppPure|TestSurfaceAppShellAssembly|TestSurfaceAppTextIsSelectable|TestSurfaceAppVerbs|TestSurfaceDisplayTitle|TestSurfaceModelDeterministic|TestSurfaceModelGolden|TestSurfaceModelRules|TestSurfaceModelTitles|TestSurfaceModelToday|TestSurfaceStackModelGolden|TestSurfaceStackModelRules|TestVerbDecidePrefixBoundary
````

````text stem-M3
FILE cmd/ailang-worldd/operator_finish_card.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRetainedWalkthrough TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_chrome_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRetainedWalkthrough TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_cleanup_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRetainedWalkthrough TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_expiry_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRetainedWalkthrough TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_issue_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRetainedWalkthrough TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_local.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRetainedWalkthrough TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_push_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRetainedWalkthrough TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_readback.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRetainedWalkthrough TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_readback_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRetainedWalkthrough TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_record_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRetainedWalkthrough TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_remote_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRetainedWalkthrough TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_retained_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRetainedWalkthrough TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_route_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRetainedWalkthrough TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_runner.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRetainedWalkthrough TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_successor.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRetainedWalkthrough TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_tree.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRetainedWalkthrough TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE host/daemon/surface_operator_read.go TestOperatorAdmissionHTTP TestOperatorCardAssets TestOperatorConfirmHTTP TestOperatorConfirmProjection TestOperatorConfirmationAdmissionNeighbours TestOperatorFinishAdmission TestOperatorFinishCardRejectsForeignPRLink TestOperatorFinishLinkedCard TestOperatorLinksProjection TestOperatorReplayConflicts TestOperatorReviewRefusesForgedCatalogue
FILE host/store/operator_cas.go TestOperatorClaimBeforeExpiry TestOperatorClaimRace TestOperatorStepGuards TestOperatorStepRestart
FILE host/store/operator_finish_push.go TestCommitFinishRecord TestFailOperatorFinishPush TestNextOperatorFinishCard TestOperatorFinishAdmittedExpiry TestOperatorFinishCardExpiry TestOperatorFinishCardLink TestOperatorFinishCleanupCAS TestOperatorFinishCompletedLaunch TestOperatorFinishExpiryDispatchRace TestOperatorFinishLinkedCard TestOperatorFinishLinkedCardSchema9 TestOperatorFinishPushDispatch TestOperatorFinishPushReservation TestOperatorFinishPushStatus TestOperatorFinishReadiness TestOperatorFinishRemoteSteps TestOperatorFinishRetainedSource TestOperatorFinishRetryReady TestOperatorFinishSuccessorClaim TestOperatorFinishTerminalEvidence TestPutLinkedVerbRequest
FILE host/store/operator_finish_review.go TestCommitFinishRecord TestFailOperatorFinishPush TestNextOperatorFinishCard TestOperatorFinishAdmittedExpiry TestOperatorFinishCardExpiry TestOperatorFinishCardLink TestOperatorFinishCleanupCAS TestOperatorFinishCompletedLaunch TestOperatorFinishExpiryDispatchRace TestOperatorFinishLinkedCard TestOperatorFinishLinkedCardSchema9 TestOperatorFinishPushDispatch TestOperatorFinishPushReservation TestOperatorFinishPushStatus TestOperatorFinishReadiness TestOperatorFinishRemoteSteps TestOperatorFinishRetainedSource TestOperatorFinishRetryReady TestOperatorFinishSuccessorClaim TestOperatorFinishTerminalEvidence TestPutLinkedVerbRequest
FILE host/store/operator_finish_successor.go TestCommitFinishRecord TestFailOperatorFinishPush TestNextOperatorFinishCard TestOperatorFinishAdmittedExpiry TestOperatorFinishCardExpiry TestOperatorFinishCardLink TestOperatorFinishCleanupCAS TestOperatorFinishCompletedLaunch TestOperatorFinishExpiryDispatchRace TestOperatorFinishLinkedCard TestOperatorFinishLinkedCardSchema9 TestOperatorFinishPushDispatch TestOperatorFinishPushReservation TestOperatorFinishPushStatus TestOperatorFinishReadiness TestOperatorFinishRemoteSteps TestOperatorFinishRetainedSource TestOperatorFinishRetryReady TestOperatorFinishSuccessorClaim TestOperatorFinishTerminalEvidence TestPutLinkedVerbRequest
FILE host/store/operator_finish_successor_test.go TestCommitFinishRecord TestFailOperatorFinishPush TestNextOperatorFinishCard TestOperatorFinishAdmittedExpiry TestOperatorFinishCardExpiry TestOperatorFinishCardLink TestOperatorFinishCleanupCAS TestOperatorFinishCompletedLaunch TestOperatorFinishExpiryDispatchRace TestOperatorFinishLinkedCard TestOperatorFinishLinkedCardSchema9 TestOperatorFinishPushDispatch TestOperatorFinishPushReservation TestOperatorFinishPushStatus TestOperatorFinishReadiness TestOperatorFinishRemoteSteps TestOperatorFinishRetainedSource TestOperatorFinishRetryReady TestOperatorFinishSuccessorClaim TestOperatorFinishTerminalEvidence TestPutLinkedVerbRequest
FILE host/store/operator_finish_terminal_test.go TestCommitFinishRecord TestFailOperatorFinishPush TestNextOperatorFinishCard TestOperatorFinishAdmittedExpiry TestOperatorFinishCardExpiry TestOperatorFinishCardLink TestOperatorFinishCleanupCAS TestOperatorFinishCompletedLaunch TestOperatorFinishExpiryDispatchRace TestOperatorFinishLinkedCard TestOperatorFinishLinkedCardSchema9 TestOperatorFinishPushDispatch TestOperatorFinishPushReservation TestOperatorFinishPushStatus TestOperatorFinishReadiness TestOperatorFinishRemoteSteps TestOperatorFinishRetainedSource TestOperatorFinishRetryReady TestOperatorFinishSuccessorClaim TestOperatorFinishTerminalEvidence TestPutLinkedVerbRequest
NEGATIVE TestEpisodeFinishFabricatedS11j MISSING
SELECT cmd/ailang-worldd TestAwaitVerbConfirmationEnds|TestCLICredentialWriterSites|TestCanonicalFinishArgv|TestConfirmPageConfirmsWithAPasskeyInChrome|TestConfirmPageShowsTheFinishPromptInChrome|TestDemoPublishManifestAbsent|TestDemoSeedApprovalBudgetControl|TestDemoSeedApprovalControls|TestDemoSeedApprovalPacket|TestDemoSeedAuthenticatedCommits|TestDemoSeedCommitFailures|TestDemoSeedEndToEnd|TestDemoSeedHelpPreparation|TestDemoSeedM4bBoundaryControls|TestDemoSeedManifestReferences|TestDemoSeedPacketControls|TestDemoSeedPacketObjectControls|TestDemoSeedPreflightRefusals|TestDemoSeedProofStage|TestDemoSeedReadTestCheck|TestDemoSeedRejectsToolReportRefusals|TestDemoSeedRequiredIdentities|TestDemoSeedRosterKindMismatchRefuses|TestDemoSeedRosterPageControls|TestDemoSeedToolGuardControls|TestDemoSeedWhyNamedLinks|TestEpisodeFinishApprovalReuse|TestEpisodeFinishAttributionCommitDryRunAC5AC6|TestEpisodeFinishBytesAC8|TestEpisodeFinishChangeBaseNewestFirstParent|TestEpisodeFinishChecksAC3|TestEpisodeFinishCredentialsMismatch|TestEpisodeFinishDeclineAC7|TestEpisodeFinishDetachAfterRecord|TestEpisodeFinishDetachedPushFailedRefuses|TestEpisodeFinishDispatchAC9AC11AC12|TestEpisodeFinishFenceAC1|TestEpisodeFinishFinishedRerun|TestEpisodeFinishFixupBranchMovedRefuses|TestEpisodeFinishFixupKilledAfterCommitNotFinished|TestEpisodeFinishFixupReattach|TestEpisodeFinishFixupRound|TestEpisodeFinishHelp|TestEpisodeFinishInfersPresetFromStartRecord|TestEpisodeFinishOutcomesAC10|TestEpisodeFinishProtected|TestEpisodeFinishRecordFailureKeepsSession|TestEpisodeFinishRerunAC10|TestEpisodeFinishResumeAC13|TestEpisodeFinishResumeGuards|TestEpisodeFinishReuseTermsEach|TestEpisodeFinishRevokeFailureF10|TestEpisodeFinishRevokeRealErrorIsF10|TestEpisodeFinishStaleRoundBodyRefused|TestEpisodeFinishUnsandboxedAC4|TestEpisodeFinishValidationAC2|TestFinishConfirmOnSurfaceDispatchesTheNamedDecision|TestFinishConfirmOnSurfaceInChrome|TestFinishConfirmOnSurfaceKeepsTheCommit|TestFinishConfirmOnSurfaceOpensThePR|TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision|TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck|TestFinishConfirmOnSurfaceRefusesBeforeTheStore|TestFinishConfirmOnSurfaceRerunsAndTypedPrompt|TestFinishConfirmOnSurfaceResumeReusesTheApproval|TestFinishMarkdownCLIRefusalsLoopback|TestFinishMarkdownOrderCapAndAC5|TestFinishProductionGHArgv|TestFinishProductionGHIdentity|TestFinishPromptIsTheGolden|TestFinishRepository|TestFinishRevokeSessionIDs|TestFinishSharedScrubVectors|TestFinishVerbRequestFields|TestMarketingDocumentedServeSelectsStill|TestOperatorCommitFailed|TestOperatorCommitFailureInputRecheck|TestOperatorCommitIdentity|TestOperatorCommitReconcile|TestOperatorCommitReservationFence|TestOperatorCommitResumeReserved|TestOperatorFakePresetEligibility|TestOperatorFileAllowanceOrigin|TestOperatorFilePublicationAdmission|TestOperatorFileReadbackMetadata|TestOperatorFilesReconcile|TestOperatorFinishAuth|TestOperatorFinishAuthInstall|TestOperatorFinishBodyChecks|TestOperatorFinishCaptureBounds|TestOperatorFinishCardState|TestOperatorFinishChecks|TestOperatorFinishCleanupCredentialFreeze|TestOperatorFinishCleanupFences|TestOperatorFinishConfigReplacement|TestOperatorFinishF1|TestOperatorFinishJournalOnce|TestOperatorFinishManifestCapture|TestOperatorFinishNoProof|TestOperatorFinishPrep|TestOperatorFinishPrepExpiry|TestOperatorFinishProofScope|TestOperatorFinishPushChildLock|TestOperatorFinishReadReplacement|TestOperatorFinishReadiness|TestOperatorFinishReadyRoute|TestOperatorFinishResumeEvidence|TestOperatorFinishRetainedWalkthrough|TestOperatorFinishRouteWorker|TestOperatorFinishStale|TestOperatorFinishSuccessorAdmissionRefused|TestOperatorFinishTTYParity|TestOperatorFinishToolPins|TestOperatorFinishUnsandboxed|TestOperatorFinishVerbArgv|TestOperatorFinishWalkthroughInChrome|TestOperatorFinishWorktreeFence|TestOperatorFinishWorldEvidence|TestOperatorMintRecovery|TestOperatorMintRecoveryArgs|TestOperatorMintRecoveryLockedRead|TestOperatorMintTokenReadback|TestOperatorProductionDeadlines|TestOperatorStartCollisions|TestOperatorStartOnce|TestOperatorStartWalkthroughInChrome|TestOperatorWorktreeDispositionCAS|TestOperatorWorktreeWindow|TestPasskeyFixtureGeneratorRefuses|TestPasskeyPageRecordsTheFixtures|TestPollVerbRequestRechecks|TestPresetCheckMatcherUsesProfileGrammarAndTimeout|TestPresetDeclineAndNoTerminal|TestPresetDerivedCollisionsAndExistingBranch|TestPresetInitSeToolsModeAndModel|TestPresetRefusalsBeforeDaemon|TestPresetSharedGraderVectors|TestPresetStartLocalBaseAndPinnedHistory|TestPresetVerbsAndService|TestProfileInitAilangAndLifecycle|TestProfileInitGoRepo|TestProfileInitHelp|TestProfileInitPackageJSON|TestProfileInitPythonUvRepo|TestProfileInitQuickstartLineMatchesTheCLI|TestProfileInitRefusals|TestProfileInitShapesMatchTheMeasuredProfiles|TestProfileInitWritesNothingWhenACommandIsNotInItsToolchain|TestProfileInitWritesOnceExclusively|TestPutFinishVerbRequestRefusals|TestQuickstartAttendedStepsBoxMatchesSection9|TestQuickstartRunnerMintRecovery|TestQuickstartSection10FlagsMatchTheCLI|TestQuickstartSection11FlagsMatchTheCLI|TestQuickstartSection18CardMatchesThePage|TestQuickstartSection18FlagsMatchTheCLI|TestQuickstartSection19MatchesTheBar|TestQuickstartSection20MatchesTheFinishFlag|TestQuickstartSection22RunsVerbatim|TestQuickstartSection9FlagsMatchTheCLI|TestQuickstartServiceSectionMatchesTheCLIHelp|TestReadBackFinishDecision|TestRunnerPathRefusalClasses|TestServeExamplesDirDefault|TestServeExecFlagsReachTheDaemonConfig|TestServeRunCapsFlags|TestSessionMintGrantsExpireWithTheSession|TestSessionRevokeByEpisode|TestSessionRootBudgets|TestSurfaceCardLinks|TestSurfaceIndexFetchReports|TestSurfaceIndexFlagRefusals|TestSurfaceIndexHelp|TestSurfaceIndexLoadRig|TestSurfaceIndexRigBounds|TestSurfaceIndexRigFlagRefusals|TestSurfaceIndexValidate|TestVerbBarEpisodeReportInChrome|TestVerbBarWhyInChrome|TestVerbRouteWhyIsTheCLIs|TestWhyBarAdmissionIsTheCLIs|TestWhyCharacterisedPaths|TestWriteFileAtomic
SELECT host/appmanifest TestNarrowGrants|TestParseIsClosed|TestReadCatalog|TestShippedExampleIsValid|TestValidateRefusals
SELECT host/broker TestQuickstartProtectedContract|TestQuickstartSection10ProfilesLoad
SELECT host/daemon TestAGUIBudgetDerivation|TestAGUIClientDisconnectReturns|TestAGUIEntryValueEqualsLogRoute|TestAGUIGlobalCap|TestAGUIGoldenRun|TestAGUIInputErrors|TestAGUIQuickstartControl|TestAGUIRESTGapCrossed|TestAGUIReadPostureMatchesLog|TestAGUIReadStoreSeam|TestAGUIRejectsGET|TestAGUIResumeExact|TestAGUISeesDirectStoreCommit|TestAGUISeveranceResumable|TestAGUIShutdownEndsRuns|TestAGUISlowBodyNeverTruncates|TestAGUISlowReaderCutIsResumable|TestAGUIStockClientStateResume|TestAGUIStoreErrorIsRunError|TestApprovalRoutesRefuseForeignHost|TestApprovalRoutesRegistered|TestApprovePageRoutes|TestConfirmPageAssetsServed|TestConfirmRoutesRegistered|TestConfirmationCardServed|TestConfirmationLinksRequireVerifiedEpisodeAndRecordedFinish|TestDaemonCallerInventoryAliasControl|TestDaemonCredentialWriterSites|TestDaemonDependencyAllowlist|TestDecidePageAssets|TestDecidePageFieldTable|TestEpisodeFinishApproveRefusesRecord|TestEpisodeFinishAuthorizationPrecedesBody|TestEpisodeFinishOperatorProofAC11|TestEpisodeFinishOperatorProofExpiryBoundary|TestEpisodeFinishRecordRechecksScopeExpiry|TestEpisodeFinishRecordReuseAndSingleUse|TestEpisodeFinishScopeExpiry|TestEpisodeFinishTerminalApprovalReuse|TestExecStartupRefusalTable|TestLiveScriptContract|TestMCPAmbientExportsAbsent|TestMCPCrossSurfaceExactSet|TestMCPQuickstartPayloadsVerbatim|TestMCPToolsListMatchesAgentCard|TestOperatorAdmissionHTTP|TestOperatorCardAssets|TestOperatorConfirmHTTP|TestOperatorConfirmProjection|TestOperatorConfirmationAdmissionNeighbours|TestOperatorFinishAdmission|TestOperatorFinishCardRejectsForeignPRLink|TestOperatorFinishLinkedCard|TestOperatorLinksProjection|TestOperatorReplayConflicts|TestOperatorReviewRefusesForgedCatalogue|TestPasskeyPageRoutes|TestQuickstartDecisionPacketSection|TestRequestsJSONConfirmations|TestRequestsJSONConfirmationsGolden|TestSeToolsA2AEndToEnd|TestSeToolsA2APostEffectFailureIsMapped|TestSeToolsE2EBinaryVersions|TestSeToolsExamplesSearchWithoutCorpusRefuses|TestSeToolsMCPEndToEnd|TestSeToolsMCPPostEffectFailureIsLogged|TestSeToolsMCPVisibilityFollowsGrants|TestSeToolsModuleRootResolvesBareImports|TestSeToolsPackageCacheResolvesRegistryImports|TestSeToolsQuickstartPayloadsVerbatim|TestSeToolsRunBenchmarkTasksEndToEnd|TestSeToolsRunEnvGrantAndBudget|TestSeToolsRunReplayIsByteEqual|TestSeToolsSurfaceTaggedInLog|TestSeToolsWorkspaceExecWithoutProfileRefuses|TestSupportedWorkbenchQueryTruthTable|TestSurfaceAppRoutes|TestSurfaceFollowChrome|TestSurfaceFontRoute|TestSurfaceLiveChrome|TestSurfaceModelLiveCursor|TestSurfacePage|TestSurfaceScriptRoute|TestSurfaceSecurityHeaders|TestSurfaceVerbOutcomes|TestWorkbenchErrorPageInert|TestWorkbenchLiveChromeDrill|TestWorkbenchLiveCursorCrossesGap|TestWorkbenchLiveCursorIsResumable|TestWorkbenchLiveQuickstartControl|TestWorkbenchLiveScriptRoute|TestWorkbenchLiveScriptTag|TestWorkbenchLiveStoreError|TestWorkbenchNextLinkOverflowGuard|TestWorkbenchObjectGrade|TestWorkbenchObjectProvenanceWalk|TestWorkbenchPacketEvidenceOnlyThroughRowOneOhFive|TestWorkbenchPacketRefusals|TestWorkbenchPacketRosterAnchoredBounds|TestWorkbenchPacketRosterTestedAndProven|TestWorkbenchPacketValidated|TestWorkbenchPagingProbeStoreError|TestWorkbenchPayloadPreviewBound|TestWorkbenchRefusalBranches|TestWorkbenchRendersSeededWorldAndTimeline|TestWorkbenchRouteIsReadOnly|TestWorkbenchSecurityHeaders|TestWorkbenchSelectedEntry|TestWorkbenchStillAllRegions|TestWorkbenchTimelineBound|TestWorkbenchTimelinePaging|TestWorkbenchWorldPane|TestWorkspaceExecEpisodeSelectsItsProfile
SELECT host/store TestCommitFinishRecord|TestFailOperatorFinishPush|TestNextOperatorFinishCard|TestNoNewDeadlineFreeStoreReads|TestOperatorActionLifecycleLaw|TestOperatorClaimBeforeExpiry|TestOperatorClaimRace|TestOperatorDerivationLaws|TestOperatorFinishAdmittedExpiry|TestOperatorFinishCardExpiry|TestOperatorFinishCardLink|TestOperatorFinishCleanupCAS|TestOperatorFinishCompletedLaunch|TestOperatorFinishExpiryDispatchRace|TestOperatorFinishLinkedCard|TestOperatorFinishLinkedCardSchema9|TestOperatorFinishPushDispatch|TestOperatorFinishPushReservation|TestOperatorFinishPushStatus|TestOperatorFinishReadiness|TestOperatorFinishRemoteSteps|TestOperatorFinishRetainedSource|TestOperatorFinishRetryReady|TestOperatorFinishSuccessorClaim|TestOperatorFinishTerminalEvidence|TestOperatorSchema10|TestOperatorSchema10Constraints|TestOperatorStepGuards|TestOperatorStepRestart|TestProductionContextRoots|TestProductionGoSurface|TestPutLinkedVerbRequest|TestStoreDeadlineGuardDynamic|TestStoreSurfaceTakesContext
SELECT host/surfacepage TestAddressHintsArePinned|TestConfirmCardGolden|TestConfirmPageAssets|TestConfirmPageFailsClosed|TestConfirmPageFieldTable|TestConfirmPageMessage|TestConfirmPageRendersText|TestConfirmPageShowsRefusals|TestConfirmPageStates|TestConfirmPageSubmitsAPasskey|TestConfirmPageSubmitsAnSSHSIG|TestGlyphsSevenBranes|TestHeadCameraUsesTimelineGeometry|TestHistoricalHeadSliceRetainsTheScene|TestLayoutDeterministic|TestLayoutGolden|TestLayoutRigFacts|TestLinksAndBadges|TestNeedsYouConfirmationEmbeddedNewline|TestNeedsYouConfirmationsNonArray|TestNeedsYouListsConfirmations|TestNeedsYouListsDecisions|TestOperatorBarStartReview|TestOperatorCardLinkAllowlist|TestOperatorCardStatusDisconnected|TestOperatorDuplicateTap|TestOperatorFinishBarReview|TestOperatorLinkAllowlist|TestOperatorLiteralTask|TestOperatorOtherVerbParity|TestOperatorPanelLatest|TestOperatorPanelNetwork|TestOperatorReconnect|TestPreviewScriptMatchesEmbeddedBundle|TestRelativeTimeBoundaries|TestSurfaceAppFollow|TestSurfaceAppMatchesWorkingCopy|TestSurfaceAppNoRootAttributeSelector|TestSurfaceAppPure|TestSurfaceAppShellAssembly|TestSurfaceAppTextIsSelectable|TestSurfaceAppVerbs|TestSurfaceDisplayTitle|TestSurfaceModelDeterministic|TestSurfaceModelGolden|TestSurfaceModelRules|TestSurfaceModelTitles|TestSurfaceModelToday|TestSurfaceStackModelGolden|TestSurfaceStackModelRules|TestVerbDecidePrefixBoundary
````

### 5.6 Named mutation ledger

Every row edits exact bytes and verifies a changed file hash, compiles, and checks the named witness and its unmutated control. Outside rows are **PENDING-OUTSIDE** until the controller runs the commands. A selected failure at an earlier assertion in the same row counts at that row and the ledger prints the attribution. Source/no-copy/review mutants and test-only draw mutations have separate anchors. Inherited duplicate and authorization fences and N3 use the explicitly indicated pre-existing sites exercised by new rows.

| Stage and id | Anchor | Exact named test | Disposition |
|---|---|---|---|
| M1 `s11j-extra-draw-root` | `cmd/ailang-worldd/operator_finish_issue_test.go:102` | `TestOperatorFinishRouteWorker/card/entropy-challenge` | PENDING-OUTSIDE (must-die outside) |
| M1 `s11j-extra-draw-filtered` | `cmd/ailang-worldd/operator_finish_issue_test.go:102` | `TestOperatorFinishRouteWorker/card/entropy-challenge` | PENDING-OUTSIDE (must-die outside) |
| M1 `s11j-draw-comment-live` | `cmd/ailang-worldd/operator_finish_issue_test.go:73` | `TestOperatorFinishRouteWorker/card/entropy-challenge` | PENDING-OUTSIDE (must-live control) |
| M1 `s11i-inherited-empty-review-route` | `cmd/ailang-worldd/operator_finish_manifest.go:33` | `TestOperatorFinishRouteWorker/card/restart-expired` | PENDING-OUTSIDE (must-die outside) |
| M2 `s11j-source-episode` | `host/store/operator_finish_successor.go:45` | `TestOperatorFinishRetainedSource/expired/wrong-episode` | KILLED |
| M2 `s11j-source-latest` | `host/store/operator_finish_successor.go:45` | `TestOperatorFinishRetainedSource/expired/uncertain` | KILLED |
| M2 `s11j-source-old-boundary` | `host/store/operator_finish_successor.go:47` | `TestOperatorFinishRetainedSource/expired/newer-boundary` | KILLED |
| M2 `s11j-source-commit-needed` | `host/store/operator_finish_successor.go:45` | `TestOperatorFinishRetainedSource/expired/cancelled-no-commit` | KILLED |
| M2 `s11j-source-id` | `host/store/operator_finish_successor.go:60` | `TestOperatorFinishRetainedSource/expired/source-id` | KILLED |
| M2 `s11j-source-digest` | `host/store/operator_finish_successor.go:60` | `TestOperatorFinishRetainedSource/expired/digest` | KILLED |
| M2 `s11j-source-review` | `host/store/operator_finish_successor.go:64` | `TestOperatorFinishRetainedSource/expired/review` | KILLED |
| M2 `s11j-source-card-id` | `host/store/operator_finish_successor.go:71` | `TestOperatorFinishRetainedSource/expired/card-identity` | KILLED |
| M2 `s11j-source-card-version` | `host/store/operator_finish_successor.go:71` | `TestOperatorFinishRetainedSource/expired/card-version` | KILLED |
| M2 `s11j-source-card-receipt` | `host/store/operator_finish_successor.go:74` | `TestOperatorFinishRetainedSource/expired/card-receipt` | KILLED |
| M2 `s11j-source-check-owner` | `host/store/operator_finish_successor.go:95` | `TestOperatorFinishRetainedSource/expired/check-owner` | KILLED |
| M2 `s11j-source-check-version` | `host/store/operator_finish_successor.go:95` | `TestOperatorFinishRetainedSource/expired/check-version` | KILLED |
| M2 `s11j-source-commit-sha` | `host/store/operator_finish_successor.go:110` | `TestOperatorFinishRetainedSource/expired/commit-sha` | KILLED |
| M2 `s11j-source-commit-order` | `host/store/operator_finish_successor.go:108` | `TestOperatorFinishRetainedSource/expired/commit-order` | KILLED |
| M2 `s11j-source-check-order` | `host/store/operator_finish_successor.go:115` | `TestOperatorFinishRetainedSource/expired/check-order` | KILLED |
| M2 `s11j-source-check-result` | `host/store/operator_finish_successor.go:116` | `TestOperatorFinishRetainedSource/expired/check-result` | KILLED |
| M2 `s11j-source-no-later` | `host/store/operator_finish_successor.go:144` | `TestOperatorFinishRetainedSource/expired/later` | KILLED |
| M2 `s11j-source-push-owner` | `host/store/operator_finish_successor.go:147` | `TestOperatorFinishRetainedSource/expired/push-owner` | KILLED |
| M2 `s11j-source-push-phase` | `host/store/operator_finish_successor.go:147` | `TestOperatorFinishRetainedSource/expired/push-phase` | KILLED |
| M2 `s11j-source-wrong-version-expiry` | `host/store/operator_finish_successor.go:147` | `TestOperatorFinishRetainedSource/expired/wrong-version` | KILLED |
| M2 `s11j-source-wrong-version-failure` | `host/store/operator_finish_successor.go:147` | `TestOperatorFinishRetainedSource/failed/wrong-version` | KILLED |
| M2 `s11j-source-wrong-decision` | `host/store/operator_finish_successor.go:148` | `TestOperatorFinishRetainedSource/expired/wrong-decision` | KILLED |
| M2 `s11j-source-wrong-outcome` | `host/store/operator_finish_successor.go:148` | `TestOperatorFinishRetainedSource/expired/wrong-outcome` | KILLED |
| M2 `s11j-source-verb-bytes` | `host/store/operator_finish_successor.go:149` | `TestOperatorFinishRetainedSource/expired/wrong-verb-bytes` | KILLED |
| M2 `s11j-source-verb-digest` | `host/store/operator_finish_successor.go:149` | `TestOperatorFinishRetainedSource/expired/wrong-verb-digest` | KILLED |
| M2 `s11j-source-verb-challenge` | `host/store/operator_finish_successor.go:149` | `TestOperatorFinishRetainedSource/expired/wrong-verb-challenge` | KILLED |
| M2 `s11j-source-verb-episode` | `host/store/operator_finish_successor.go:149` | `TestOperatorFinishRetainedSource/expired/wrong-verb-episode` | KILLED |
| M2 `s11j-source-verb-created` | `host/store/operator_finish_successor.go:149` | `TestOperatorFinishRetainedSource/expired/wrong-verb-created` | KILLED |
| M2 `s11j-source-verb-expiry` | `host/store/operator_finish_successor.go:149` | `TestOperatorFinishRetainedSource/expired/wrong-verb-expiry` | KILLED |
| M2 `s11j-source-sibling-push` | `host/store/operator_finish_successor.go:155` | `TestOperatorFinishRetainedSource/expired/sibling-push` | KILLED |
| M2 `s11j-source-clock` | `host/store/operator_finish_successor.go:155` | `TestOperatorFinishRetainedSource/expired/terminal-clock` | KILLED |
| M2 `s11j-source-succeeded` | `host/store/operator_finish_successor.go:156, host/store/operator_finish_successor.go:141` | `TestOperatorFinishRetainedSource/failed/succeeded` | KILLED |
| M2 `s11j-source-uncertain` | `host/store/operator_finish_successor.go:156, host/store/operator_finish_successor.go:141` | `TestOperatorFinishRetainedSource/failed/uncertain` | KILLED |
| M2 `s11j-source-cancelled` | `host/store/operator_finish_successor.go:156, host/store/operator_finish_successor.go:141` | `TestOperatorFinishRetainedSource/failed/cancelled` | KILLED |
| M2 `s11j-source-expired-accepted` | `host/store/operator_finish_successor.go:155` | `TestOperatorFinishRetainedSource/expired/accepted` | KILLED |
| M2 `s11j-source-expired-without-push` | `host/store/operator_finish_successor.go:155` | `TestOperatorFinishRetainedSource/expired/no-reservation` | KILLED |
| M2 `s11j-source-failed-accepted` | `host/store/operator_finish_successor.go:156` | `TestOperatorFinishRetainedSource/failed/accepted` | KILLED |
| M2 `s11j-source-failed-needs-push` | `host/store/operator_finish_successor.go:156` | `TestOperatorFinishRetainedSource/failed/no-reservation` | KILLED |
| M2 `s11j-source-comment-live` | `host/store/operator_finish_successor.go:15` | `TestOperatorFinishRetainedSource/expired/accepted` | SURVIVED |
| M2 `s11j-carry-signed-source` | `host/store/operator_finish_successor.go:179` | `TestOperatorFinishSuccessorClaim/signed-source` | KILLED |
| M2 `s11j-carry-source-cas` | `host/store/operator_finish_successor.go:186` | `TestOperatorFinishSuccessorClaim/source-cas` | KILLED |
| M2 `s11j-carry-effect-cas` | `host/store/operator_finish_successor.go:127` | `TestOperatorFinishSuccessorClaim/effect-cas` | KILLED |
| M2 `s11j-carry-atomic` | `host/store/operator_finish_successor.go:194` | `TestOperatorFinishSuccessorClaim/rollback` | KILLED |
| M2 `s11j-carry-identity` | `host/store/operator_finish_successor.go:193` | `TestOperatorFinishSuccessorClaim/accepted` | KILLED |
| M2 `s11j-carry-ownership` | `host/store/operator_finish_successor.go:193` | `TestOperatorFinishSuccessorClaim/accepted` | KILLED |
| M2 `s11j-carry-no-copy` | `host/store/operator_cas.go:160` | `TestOperatorFinishSuccessorClaim/accepted` | KILLED |
| M2 `s11j-retry-stale` | `host/store/operator_finish_successor.go:205` | `TestOperatorFinishRetryReady/expired/stale` | KILLED |
| M2 `s11j-retry-checkpoint` | `host/store/operator_finish_successor.go:217` | `TestOperatorFinishRetryReady/failed/checkpoint-changed` | KILLED |
| M2 `s11j-remedy-go-drift` | `host/store/operator_finish_push.go:43` | `TestOperatorDerivationLaws` | KILLED |
| M2 `s11j-remedy-ail-drift` | `design_docs/sketches/operatoraction.ail:360` | `TestOperatorDerivationLaws` | KILLED |
| M2 `s11j-remedy-ail-body` | `design_docs/sketches/operatoraction.ail:382` | `finishPushLine_test_5` | KILLED |
| M2 `s11j-head` | `cmd/ailang-worldd/operator_finish_successor.go:35` | `TestOperatorFinishRetainedWalkthrough/head` | PENDING-OUTSIDE (must-die outside) |
| M2 `s11j-clean` | `cmd/ailang-worldd/operator_finish_successor.go:30` | `TestOperatorFinishRetainedWalkthrough/dirty-worktree` | PENDING-OUTSIDE (must-die outside) |
| M2 `s11j-index-no-write` | `cmd/ailang-worldd/operator_finish_tree.go:204` | `TestOperatorFinishRetainedWalkthrough/dirty-worktree` | PENDING-OUTSIDE (must-die outside) |
| M2 `s11j-check-digest` | `cmd/ailang-worldd/operator_finish_successor.go:26` | `TestOperatorFinishRetainedWalkthrough/check-digest` | PENDING-OUTSIDE (must-die outside) |
| M2 `s11j-old-report-equality` | `cmd/ailang-worldd/operator_finish_successor.go:26` | `TestOperatorFinishRetainedWalkthrough/post-check-report` | PENDING-OUTSIDE (must-die outside) |
| M2 `s11j-world-entry` | `cmd/ailang-worldd/operator_finish_successor.go:42` | `TestOperatorFinishRetainedWalkthrough/world-entry` | PENDING-OUTSIDE (must-die outside) |
| M2 `s11j-duplicate-operation` | `host/daemon/surface_operator.go:245` | `TestOperatorFinishRetainedWalkthrough/duplicate-operation` | PENDING-OUTSIDE (must-die outside) |
| M2 `s11j-duplicate-delivery` | `cmd/ailang-worldd/operator_finish_card.go:92` | `TestOperatorFinishRetainedWalkthrough/duplicate-delivery` | PENDING-OUTSIDE (must-die outside) |
| M2 `s11j-old-card-linked` | `host/store/operator_finish_card.go:122` | `TestOperatorFinishRetainedWalkthrough/old-card` | PENDING-OUTSIDE (must-die outside) |
| M2 `s11j-fresh-proof` | `cmd/ailang-worldd/operator_finish_readback.go:62` | `TestOperatorFinishRetainedWalkthrough/new-card-authorized` | PENDING-OUTSIDE (must-die outside) |
| M2 `s11j-target-receipt` | `cmd/ailang-worldd/operator_finish_successor.go:73` | `TestOperatorFinishRetainedWalkthrough/carried-receipt` | PENDING-OUTSIDE (must-die outside) |
| M2 `s11j-dirty-dispatch` | `cmd/ailang-worldd/operator_finish_readback.go:131` | `TestOperatorFinishRetainedWalkthrough/new-card-authorized/dirty-before-readback` | PENDING-OUTSIDE (must-die outside) |
| M3 `n3-title-only` | `cmd/ailang-worldd/operator_finish_readback.go:125` | `TestOperatorFinishRouteWorker/readback/f6-title-only` | PENDING-OUTSIDE (must-die outside) |
| M3 `n3-head-only-on-double` | `cmd/ailang-worldd/operator_finish_readback.go:121` | `TestOperatorFinishRouteWorker/readback/f6-head-title` | PENDING-OUTSIDE (must-live control) |
| M3 `n3-title-only-on-double` | `cmd/ailang-worldd/operator_finish_readback.go:125` | `TestOperatorFinishRouteWorker/readback/f6-head-title` | PENDING-OUTSIDE (must-live control) |
| M3 `n3-head-title-double` | `cmd/ailang-worldd/operator_finish_readback.go:121, cmd/ailang-worldd/operator_finish_readback.go:125` | `TestOperatorFinishRouteWorker/readback/f6-head-title` | PENDING-OUTSIDE (must-die outside) |

````text pending-outside-commands
s11j-extra-draw-root  go test -v -count=1 -timeout 11m -run '^TestOperatorFinishRouteWorker$' ./cmd/ailang-worldd/
s11j-extra-draw-filtered  go test -v -count=1 -timeout 11m -run '^TestOperatorFinishRouteWorker$/^card$/^entropy-challenge$' ./cmd/ailang-worldd/
s11j-draw-comment-live  go test -v -count=1 -timeout 11m -run '^TestOperatorFinishRouteWorker$/^card$/^entropy-challenge$' ./cmd/ailang-worldd/
s11i-inherited-empty-review-route  go test -v -count=1 -timeout 11m -run '^TestOperatorFinishRouteWorker$/^card$/^restart-expired$' ./cmd/ailang-worldd/
s11j-head  go test -v -count=1 -timeout 11m -run '^TestOperatorFinishRetainedWalkthrough$/^head$' ./cmd/ailang-worldd/
s11j-clean  go test -v -count=1 -timeout 11m -run '^TestOperatorFinishRetainedWalkthrough$/^dirty-worktree$' ./cmd/ailang-worldd/
s11j-index-no-write  go test -v -count=1 -timeout 11m -run '^TestOperatorFinishRetainedWalkthrough$/^dirty-worktree$' ./cmd/ailang-worldd/
s11j-check-digest  go test -v -count=1 -timeout 11m -run '^TestOperatorFinishRetainedWalkthrough$/^check-digest$' ./cmd/ailang-worldd/
s11j-old-report-equality  go test -v -count=1 -timeout 11m -run '^TestOperatorFinishRetainedWalkthrough$/^post-check-report$' ./cmd/ailang-worldd/
s11j-world-entry  go test -v -count=1 -timeout 11m -run '^TestOperatorFinishRetainedWalkthrough$/^world-entry$' ./cmd/ailang-worldd/
s11j-duplicate-operation  go test -v -count=1 -timeout 11m -run '^TestOperatorFinishRetainedWalkthrough$/^duplicate-operation$' ./cmd/ailang-worldd/
s11j-duplicate-delivery  go test -v -count=1 -timeout 11m -run '^TestOperatorFinishRetainedWalkthrough$/^duplicate-delivery$' ./cmd/ailang-worldd/
s11j-old-card-linked  go test -v -count=1 -timeout 11m -run '^TestOperatorFinishRetainedWalkthrough$/^old-card$' ./cmd/ailang-worldd/
s11j-fresh-proof  go test -v -count=1 -timeout 11m -run '^TestOperatorFinishRetainedWalkthrough$/^new-card-authorized$' ./cmd/ailang-worldd/
s11j-target-receipt  go test -v -count=1 -timeout 11m -run '^TestOperatorFinishRetainedWalkthrough$/^carried-receipt$' ./cmd/ailang-worldd/
s11j-dirty-dispatch  go test -v -count=1 -timeout 11m -run '^TestOperatorFinishRetainedWalkthrough$/^new-card-authorized$/^dirty-before-readback$' ./cmd/ailang-worldd/
n3-title-only  go test -v -count=1 -timeout 11m -run '^TestOperatorFinishRouteWorker$/^readback$/^f6-title-only$' ./cmd/ailang-worldd/
n3-head-only-on-double  go test -v -count=1 -timeout 11m -run '^TestOperatorFinishRouteWorker$/^readback$/^f6-head-title$' ./cmd/ailang-worldd/
n3-title-only-on-double  go test -v -count=1 -timeout 11m -run '^TestOperatorFinishRouteWorker$/^readback$/^f6-head-title$' ./cmd/ailang-worldd/
n3-head-title-double  go test -v -count=1 -timeout 11m -run '^TestOperatorFinishRouteWorker$/^readback$/^f6-head-title$' ./cmd/ailang-worldd/
````

````text ledger-summary
M1 {'PENDING-OUTSIDE': 4}
M2 {'KILLED': 50, 'SURVIVED': 1, 'PENDING-OUTSIDE': 12}
M3 {'PENDING-OUTSIDE': 4}
````

Real-listener ledgers are produced by `PLAN_MUTATION_MODE=outside /bin/bash "$S/named-mutants.sh" "$S/st-M2" "$S/outside-M2-ledger" M2 "$S/named-mutant-ids-M2.txt"`, with the stage and ID file changed for M1/M3. Planner ledgers are in `rt-named-M1/ledger`, `rt-named-M2-final/ledger` `rt-named-M2-latest/ledger`, `rt-named-M2-laws-final/ledger`, `rt-named-M2-report/ledger` and `rt-named-M3/ledger`. The stage-specific ids files select the actual rows, while `named-mutant-ids.txt` inventories all stages.

````text recorder-only-M2
RECORDER_ONLY s11j-head rc=1 ran=True named_failure=True expected=True
RECORDER_ONLY s11j-clean rc=1 ran=True named_failure=True expected=True
RECORDER_ONLY s11j-index-no-write rc=1 ran=True named_failure=True expected=True
RECORDER_ONLY s11j-check-digest rc=1 ran=True named_failure=True expected=True
RECORDER_ONLY s11j-world-entry rc=1 ran=True named_failure=True expected=True
RECORDER_ONLY s11j-duplicate-operation rc=1 ran=True named_failure=True expected=True
RECORDER_ONLY s11j-duplicate-delivery rc=1 ran=True named_failure=True expected=True
RECORDER_ONLY s11j-old-card-linked rc=1 ran=True named_failure=True expected=True
RECORDER_ONLY s11j-fresh-proof rc=1 ran=True named_failure=True expected=True
RECORDER_ONLY s11j-target-receipt rc=1 ran=True named_failure=True expected=True
RECORDER_ONLY s11j-dirty-dispatch rc=1 ran=True named_failure=True expected=True
ALL_DONE
````

````text recorder-only-M3
RECORDER_ONLY n3-title-only rc=1 ran=True named_failure=True expected=True
RECORDER_ONLY n3-head-only-on-double rc=0 ran=True named_failure=False expected=True
RECORDER_ONLY n3-title-only-on-double rc=0 ran=True named_failure=False expected=True
RECORDER_ONLY n3-head-title-double rc=1 ran=True named_failure=True expected=True
ALL_DONE
````

````text post-check-report-recorder
RECORDER_ONLY s11j-old-report-equality rc=1 ran=True named_failure=True expected=True
ALL_DONE
````

## 6. Files, guards and gate scripts

````text guards-M1
ASSET_BYTES_IDENTICAL M1 51
LEG gofmt rc=0
BASH_VERSION 3.2.57(1)-release
LEG build rc=0
LEG test-compile rc=0
LEG vet-native rc=0
LEG vet-linux rc=0
verify-ail byte-identical M1 (sketches and gate)
GUARD                  RC
parser-control         0
verifygate-plain       77
broker-plain           77
lawratchet-plain       0
broker-named           77
lifecycle              0
derivation             0
semantic-share         0
semantic-arms          0
verify-ail             0
GATE_RESULT issue=0
````

````text guards-M2
ASSET_BYTES_IDENTICAL M2 51
LEG gofmt rc=0
BASH_VERSION 3.2.57(1)-release
LEG build rc=0
LEG test-compile rc=0
LEG vet-native rc=0
LEG vet-linux rc=0
GUARD                  RC
parser-control         0
verifygate-plain       77
broker-plain           77
lawratchet-plain       0
broker-named           77
lifecycle              0
derivation             0
semantic-share         0
semantic-arms          0
verify-ail             0
GATE_RESULT issue=0
````

````text guards-M3
ASSET_BYTES_IDENTICAL M3 51
LEG gofmt rc=0
BASH_VERSION 3.2.57(1)-release
LEG build rc=0
LEG test-compile rc=0
LEG vet-native rc=0
LEG vet-linux rc=0
GUARD                  RC
parser-control         0
verifygate-plain       77
broker-plain           77
lawratchet-plain       0
broker-named           77
lifecycle              0
derivation             0
semantic-share         0
semantic-arms          0
verify-ail             0
GATE_RESULT issue=0
````

````text base-anchors
BASH_VERSION 3.2.57(1)-release
CI_CHROME_GREP hits=0 positive_go_test=10
git version 2.54.0
ANCHOR_CONTROL fabricated=MISSING
````

````text bash-3.2-rehearsal
BASH_VERSION 3.2.57(1)-release
BASH_SYNTAX accept.sh rc=0
BASH_SYNTAX apply-extracted.sh rc=0
BASH_SYNTAX apply.sh rc=0
BASH_SYNTAX base-probes.sh rc=0
BASH_SYNTAX callers.sh rc=0
BASH_SYNTAX commit-M1.sh rc=0
BASH_SYNTAX commit-M2.sh rc=0
BASH_SYNTAX commit-M3.sh rc=0
BASH_SYNTAX commit-guards.sh rc=0
BASH_SYNTAX env.sh rc=0
BASH_SYNTAX gates.sh rc=0
BASH_SYNTAX measure.sh rc=0
BASH_SYNTAX named-mutants.sh rc=0
BASH_SYNTAX numstat.sh rc=0
BASH_SYNTAX outside.sh rc=0
BASH_SYNTAX race-cmd.sh rc=0
BASH_SYNTAX race-safe.sh rc=0
BASH_SYNTAX route-order.sh rc=0
BASH_SYNTAX rt-m1-check.sh rc=0
BASH_SYNTAX rt-race-pairs.sh rc=0
BASH_SYNTAX rt-shell-rehearse.sh rc=0
BASH_SYNTAX rt-sync-mux.sh rc=0
BASH_SYNTAX rt-trial-race.sh rc=0
BASH_SYNTAX selectors.sh rc=0
BASH_SYNTAX snapshot.sh rc=0
BASH_RUN env rc=0
BASH_RUN selectors rc=0
BASH_RUN measure rc=0
BASH_RUN numstat rc=0
BASH_RUN route-order rc=0
BASH_RUN race-M1 rc=0
BASH_RUN outside-M1-focused rc=0
BASH_RUN outside-M1-whole rc=0
BASH_RUN outside-M1-chrome rc=0
BASH_RUN commit-M1 rc=0
BASH_RUN race-M2 rc=0
BASH_RUN outside-M2-focused rc=0
BASH_RUN outside-M2-whole rc=0
BASH_RUN outside-M2-chrome rc=0
BASH_RUN commit-M2 rc=0
BASH_RUN race-M3 rc=0
BASH_RUN outside-M3-focused rc=0
BASH_RUN outside-M3-whole rc=0
BASH_RUN outside-M3-chrome rc=0
BASH_RUN commit-M3 rc=1
BASH_SYNTAX_FOLLOWUP issue=0
ALL_DONE
````

The sandbox guard uses rc 77 for deferred listener/subprocess legs and preserves their exact commands. A safe subset is checked on this lane. The final controller commit gate requires every guard to return 0 after recorded-base comparison. Guard outputs are in `rt-gates.M*/guards`.

````bash env.sh
STATE="$HOME/.ailang/state/world-iter468"
S="$STATE/plan-scratch"
B=ffc2a7aa4af4114195a34a4c05b1ada4b8b128cd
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

````bash accept.sh
#!/bin/bash
# TREE M1 [fast|outside]
set -uo pipefail
TOOL_HOME=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOL_HOME/env.sh"
. "$TOOL_HOME/selectors.sh"
. "$TOOL_HOME/measure.sh"
T=$(cd "$1" && pwd -P) || exit 2
M=$2
mode=$3
case "$M:$mode" in M1:fast|M1:outside|M2:fast|M2:outside|M3:fast|M3:outside) ;; *) exit 2;; esac
L=$(mktemp -d "${EXEC_LOG_ROOT:-$S}/accept.$M.$mode.XXXXXX") || exit 2
echo "ACCEPT_LOGS $L"
python3 "$TOOL_HOME/failset.py" --control || exit 2
python3 "$TOOL_HOME/stem-inventory.py" "$T" "$TOOL_HOME/changed-$M" > "$L/inventory" || exit 2
grep -Fx 'NEGATIVE TestEpisodeFinishFabricatedS11j MISSING' "$L/inventory" || exit 2
bad=0
export PLAN_STICKY=1
leg() {
  local p=$1 sel=$2 name=${3:-${1##*/}} r=0 base=
  measure_go "$T" "$L" "$name" "$p" 1250 -timeout 20m -v -run "$sel" || r=$?
  if [ "$r" -eq 0 ]; then
    if [ "$mode" = outside ] && [ -s "$L/$name.fails" ]; then
      case "$p" in cmd/ailang-worldd) base=cmd-plain;; host/daemon) base=daemon-plain;; host/store) base=store-plain;; host/broker) base=broker-plain;; host/worktree) base=worktree-plain;; host/surfacepage) base=surfacepage-plain;; esac
      # Real new rows and the exact existing finish root are required outright.
      if grep -Eq ' (TestOperatorFinishRouteWorker|TestOperatorFinishSuccessorAdmissionRefused|TestFailOperatorFinishPush|TestOperatorFinishTerminalEvidence|TestOperatorActionLifecycleLaw|TestOperatorDerivationLaws|TestPushIsolatedDefinitiveRejection|TestOperatorFinishRetainedWalkthrough|TestOperatorFinishRetainedSource|TestOperatorFinishSuccessorClaim|TestOperatorFinishRetryReady|TestOperatorFinishReadyRoute)$' "$L/$name.fails" ||
         [ -z "$base" ] || ! against_base "$L" "$name" "$base"; then
        r=1
      fi
    else
      all_pass "$L" "$name" || r=$?
    fi
  fi
  echo "$r" > "$L/$name.rc"
  echo "FOCUSED_LEG $name rc=$r"
  if [ "$r" -ne 0 ]; then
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
    if [ "${PLAN_REHEARSE:-0}" = 1 ]; then
      echo "UNINFORMATIVE UNDER SANDBOX: /bin/bash $TOOL_HOME/accept.sh $T $M outside"
      echo ALL_DONE
      exit 0
    fi
    while read -r label package names; do
      [ "$label" = SELECT ] || continue
      # Chrome cases run in outside.sh chrome with the actual browser.
      sel=$(printf '%s\n' "$names" | tr '|' '\n' | awk '!/Chrome|Browser|^TestOperatorFinishRouteWorker$|^TestOperatorFinishReadyRoute$/' | paste -sd'|' -)
      [ -n "$sel" ] || continue
      leg "$package" "^($sel)\$"
      if [ "$package" = cmd/ailang-worldd ]; then
        leg "$package" '^TestOperatorFinishRouteWorker$' routeworker
        leg "$package" '^TestOperatorFinishReadyRoute$' readyroute
      fi
    done < "$L/inventory"
    ;;
esac
[ "$bad" -eq 0 ] || exit 1
echo "ACCEPT_OK $M $mode"
````

````bash gates.sh
#!/bin/bash
# TREE M1 [local|outside]. Local guards explicitly record outside legs at rc 77.
set -uo pipefail
TOOL_HOME=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOL_HOME/env.sh"
T=$(cd "$1" && pwd -P) || exit 2
M=$2
mode=${3:-local}
case "$M:$mode" in M1:local|M1:outside|M2:local|M2:outside|M3:local|M3:outside) ;; *) exit 2;; esac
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
fixed_assets="host/store/operator_schema.sql design_docs/semantic-laws.json"
if [ "$M" = M1 ]; then fixed_assets="$fixed_assets docs/QUICKSTART.md design_docs/sketches/operatoraction.ail"; fi
for fixed in $fixed_assets; do
  cmp "$S/rt-base/$fixed" "$T/$fixed" || bad=1
done
echo "QUICKSTART_SCHEMA_AND_LAW_INVENTORY_COMPARED $M"
format=0
while IFS= read -r f; do
  case "$f" in
    *.go) paths=$(cd "$T" && gofmt -l "$f") && [ -z "$paths" ] || format=1;;
  esac
done < "$TOOL_HOME/changed-$M"
echo "$format" > "$L/gofmt.rc"
echo "LEG gofmt rc=$format"
[ "$format" -eq 0 ] || bad=1
set -- ./cmd/ailang-worldd/
if [ "$M" != M1 ]; then set -- "$@" ./host/store/ ./host/daemon/; fi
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
# snapshot.sh TREE M1|M2|M3. Cumulative snapshot of every file added or changed since the base export
# (repo-relative), plus DELETED, STATUS and MANIFEST.sha256. The two plan files and .git are
# excluded; a milestone with no docs/, app/ or cmd/ change is fine. SNAP_BASE overrides the base
# export and SNAP_PARENT overrides $STATE/snap (rehearsal). SNAPSHOT_OK <M> last.
set -euo pipefail
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
T=$(cd "$1" && pwd -P) || exit 2
M=$2
case "$M" in M1|M2|M3) ;; *) exit 2;; esac
BASE=${SNAP_BASE:-"$S/rt-base"}
[ -d "$BASE/cmd" ] || { echo "no base export $BASE"; exit 2; }
D="${SNAP_PARENT:-$STATE/snap}/$M"
[ ! -e "$D" ] && mkdir -p "$D" || { echo "snapshot already exists: $D"; exit 2; }
PLAN1=design_docs/planned/w-world-address-bar-verbs-v4s11j-sprint-plan.md
PLAN2=design_docs/planned/sprint_w-world-address-bar-verbs-v4s11j.json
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
# BASE_TREE STAGE_TREE M1. S11j (iteration 468). Production (non-test Go) caller census, base vs stage, with a firing
# positive control, plus production test-hook lines and the subprocess and context-root site
# inventory. CALLER_CENSUS_OK last.
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
B=$(cd "$1" && pwd -P) || exit 2
H=$(cd "$2" && pwd -P) || exit 2
M=$3
case "$M" in M1|M2|M3) ;; *) exit 2;; esac
all() { (cd "$1" && find cmd host -name '*.go' ! -name '*_test.go' -print0 | xargs -0 grep -E -nH "$2") | grep -vE ':[0-9]+:func |:[0-9]+:[[:space:]]*//' || true; }
n() { all "$1" "$2" | grep -c . || true; }
fail=0
row() {
  local b h expected=${4:-$3}
  b=$(n "$B" "$2"); h=$(n "$H" "$2")
  echo "CALLERS $1 base=$b stage=$h want=$3/$expected"
  [ "$b" = "$3" ] && [ "$h" = "$expected" ] || { all "$H" "$2"; echo "UNEXPECTED $1"; fail=1; }
}
# Positive control: one injected caller line must move the count by one.
ctl=$(mktemp -d "$S/rt-census.XXXXXX") || exit 2
mkdir -p "$ctl/cmd" "$ctl/host"
printf 'package x\n\nfunc f() {\n\t_ = db.PutVerbRequest(ctx, row, now)\n\tpost(FinishRequest{Phase: "record-observed"})\n\tj.PushStatus(request)\n\tdb.FailOperatorFinishPush(ctx, key, now)\n\tdb.ClaimOperatorFinishSuccessor(ctx, cas, runner, now, source)\n}\n' > "$ctl/host/control.go"
[ "$(n "$ctl" '\.PutVerbRequest\(')" = 1 ] && [ "$(n "$ctl" 'Phase: "record-observed"')" = 1 ] && [ "$(n "$ctl" '\.PushStatus\(')" = 1 ] && [ "$(n "$ctl" '\.FailOperatorFinishPush\(')" = 1 ] && [ "$(n "$ctl" '\.ClaimOperatorFinishSuccessor\(')" = 1 ] && echo "CALLER_CENSUS_CONTROL put=1 record-observed=1 push-status=1 push-failure=1 carry=1" || { echo "INSTRUMENT FAILURE: census control"; rm -rf "$ctl"; exit 2; }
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
row live-runner 'liveRunner\(' 13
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
row fail-push-turn '\.failFinishPush\(' 1
row fail-push-write '\.FailOperatorFinishPush\(' 1
row fail-push-state-site "UPDATE operator_actions SET state='failed', owner=NULL" 1
if [ "$M" = M1 ]; then carry_expected=0; retained_expected=0; retry_expected=0; else carry_expected=1; retained_expected=3; retry_expected=2; fi
row terminal-evidence-predicate 'finishNoLaterRemoteStep([[:space:]]*\+|,)' 2 "$((2+carry_expected))"
row successor-claim '\.ClaimOperatorFinishSuccessor\(' 0 "$carry_expected"
row successor-carry 'carryOperatorFinishSource\(' 0 "$carry_expected"
row retained-source '\.OperatorFinishRetained\(' 0 "$retained_expected"
row successor-remedy '\.OperatorFinishRetryReady\(' 0 "$retry_expected"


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
# TREE M1 [focused|whole|chrome]. Pre-executor validation outside the sandbox.
set -uo pipefail
TOOL_HOME=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOL_HOME/env.sh"
. "$TOOL_HOME/selectors.sh"
. "$TOOL_HOME/measure.sh"
T=$(cd "$1" && pwd -P) || exit 2
M=$2
mode=${3:-focused}
case "$M:$mode" in M1:focused|M1:whole|M1:chrome|M2:focused|M2:whole|M2:chrome|M3:focused|M3:whole|M3:chrome) ;; *) exit 2;; esac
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
for m in [milestone]:
    for row in json.loads((root / f"mutants-{m}.json").read_text()):
        if selection in {"all", "rehearse"} or not row.get("outside"):
            disposition = "PENDING-OUTSIDE" if row.get("outside") and selection == "rehearse" else "SKIPPED"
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
    if [ "$M" = M1 ]; then
      leg route-order /bin/bash "$TOOL_HOME/route-order.sh" "$T"
    fi
    leg cmd-race-budget /bin/bash "$TOOL_HOME/race-cmd.sh" "$T" "$M"
    leg named env PLAN_MUTATION_MODE=outside /bin/bash "$TOOL_HOME/named-mutants.sh" "$T" "$L/named" "$M" "$TOOL_HOME/named-mutant-ids-$M.txt"
    awk '/^[^ ]+ (KILLED|SURVIVED|EQUIVALENT-PROVEN|SKIPPED|INSTRUMENT-FAILURE) /' "$L/named/ledger" || bad=1
    ;;
  whole)
    for group in A B; do
      grep -Fxq "ALL_DONE group $group for $B" "$STATE/baseline.$group.done" || bad=1
    done
    if [ "$bad" -eq 0 ]; then
      for spec in 'cmd-plain cmd/ailang-worldd' 'cmd-race cmd/ailang-worldd' 'daemon-plain host/daemon' 'daemon-race host/daemon' 'store-plain host/store' 'store-race host/store' 'worktree-plain host/worktree' 'worktree-race host/worktree' 'surfacepage-plain host/surfacepage' 'surfacepage-race host/surfacepage'; do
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
if [ "$mode" = focused ]; then
  leg guards /bin/bash "$TOOL_HOME/commit-guards.sh" "$T" "$L/guards" "$M" outside
fi
echo "GATE_RESULT issue=$bad"
echo ALL_DONE
exit "$bad"
````

````bash commit-guards.sh
#!/bin/bash
# TREE LOGDIR M1 [outside|local]. Always collect every guard.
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
case "$M:$mode" in M1:outside|M1:local|M2:outside|M2:local|M3:outside|M3:local) ;; *) exit 2;; esac
export PLAN_STICKY=1
guards='parser-control verifygate-plain broker-plain lawratchet-plain broker-named lifecycle derivation semantic-share semantic-arms'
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
  if [ "$rc" -eq 0 ]; then
    if [ "$mode" = local ]; then
      [ "$(cat "$L/$tag.raw.rc")" = 0 ] || rc=1
    else
      against_base "$L" "$tag" "$tag" || rc=$?
    fi
  fi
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

parser_rc=0
python3 "$TOOL_HOME/failset.py" --control || parser_rc=$?
finish parser-control "$parser_rc"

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
if [ "$M" = M1 ]; then
  finish verify-ail 0
  echo "verify-ail byte-identical M1 (sketches and gate)"
else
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
  if [ ! -r "$basepath.fails" ] || [ ! -r "$basepath.rc" ] || ! grep -q '^FAILSET_CONTROL ' "$basepath.parser" ||
     grep -Eq 'INSTRUMENT FAILURE|UNINFORMATIVE' "$basepath.parser" ||
     grep -Eq 'panic: test timed out|BOUND EXCEEDED|\[build failed\]' "$basepath.raw"; then
    echo "INSTRUMENT FAILURE: missing or invalid pristine set $basepath.fails"
    return 2
  fi
  if [ "$(cat "$basepath.rc")" != 0 ] && [ ! -s "$basepath.fails" ]; then
    echo "INSTRUMENT FAILURE: pristine nonzero rc with empty fail set: $basepath"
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
  if [ -s "$logs/$name.fails" ] || [ -s "$basepath.fails" ]; then
    printf 'FAIL SET OK %s vs %s.fails\n' "$name" "$basepath"
  fi
  return 0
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

````bash race-cmd.sh
#!/bin/bash
# STAGE. Outside only. Pair exact route roots, never a slash-filtered suite.
set -uo pipefail
TOOL_HOME=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOL_HOME/env.sh"
. "$TOOL_HOME/measure.sh"
T=$(cd "$1" && pwd -P) || exit 2
base_selector='^(TestOperatorFinishRouteWorker|TestOperatorFinishReadyRoute)$'
stage_selector=$base_selector
if [ "$2" != M1 ]; then
  stage_selector='^(TestOperatorFinishRouteWorker|TestOperatorFinishReadyRoute|TestOperatorFinishRetainedWalkthrough)$'
fi
selector=$stage_selector
minimum() {
  awk -v limit=12 '
    /^RACE_DELTA cmd\/ailang-worldd [1-3] base=[0-9.]+ stage=[0-9.]+ delta=-?[0-9.]+$/ {
      delta=$NF
      sub(/^delta=/, "", delta)
      if (++count == 1 || delta+0 < min) min=delta+0
      seen[$3]++
    }
    END {
      if (count != 3 || seen[1] != 1 || seen[2] != 1 || seen[3] != 1) exit 2
      printf "RACE_MIN cmd/ailang-worldd %.2fs of %ds\n", min, limit
      exit !(min <= limit)
    }'
}
control_rc=0
control=$(printf '%s\n' \
  'RACE_DELTA cmd/ailang-worldd 1 base=12.00 stage=27.00 delta=15.00' \
  'RACE_DELTA cmd/ailang-worldd 2 base=12.00 stage=25.00 delta=13.00' \
  'RACE_DELTA cmd/ailang-worldd 3 base=12.00 stage=26.00 delta=14.00' | minimum) || control_rc=$?
[ "$control_rc" -eq 1 ] && [ "$control" = 'RACE_MIN cmd/ailang-worldd 13.00s of 12s' ] || {
  echo "INSTRUMENT FAILURE: cmd race threshold did not reject"
  exit 2
}
printf 'RACE_PARSER_CONTROL rc=%s %s\n' "$control_rc" "$control"
if [ "${PLAN_REHEARSE:-0}" = 1 ]; then
  printf "UNINFORMATIVE UNDER SANDBOX: go test -count=1 -timeout 20m -race -v -skip %q -run %q ./cmd/ailang-worldd/\n" "$CMD_SKIP" "$selector"
  echo ALL_DONE
  exit 0
fi
L=$(mktemp -d "$S/rt-cmd-race.XXXXXX") || exit 2
export PLAN_STICKY=1
bad=0
for n in 1 2 3; do
  for side in base stage; do
    tree="$S/rt-base"
    selector=$base_selector
    [ "$side" = base ] || { tree="$T"; selector=$stage_selector; }
    tag="$n-$side"
    if measure_go "$tree" "$L" "$tag" cmd/ailang-worldd 1250 -timeout 20m -race -v -skip "$CMD_SKIP" -run "$selector" &&
       all_pass "$L" "$tag" &&
       grep -q '^--- PASS: TestOperatorFinishRouteWorker (' "$L/$tag.raw" &&
       grep -q '^--- PASS: TestOperatorFinishReadyRoute (' "$L/$tag.raw"; then
      grep -E '^ *--- PASS: TestOperatorFinish(RouteWorker|ReadyRoute|RetainedWalkthrough) [(]|^ *--- PASS: TestOperatorFinishRouteWorker/readback/f6-(title-only|head-title) ' "$L/$tag.raw"
      if [ "$side" = stage ] && [ "$2" != M1 ]; then
        grep -q '^--- PASS: TestOperatorFinishRetainedWalkthrough (' "$L/$tag.raw" || bad=1
      fi
      if [ "$side" = stage ] && [ "$2" = M3 ]; then
        for row in f6-title-only f6-head-title; do
          grep -q "^ *--- PASS: TestOperatorFinishRouteWorker/readback/$row (" "$L/$tag.raw" || bad=1
        done
      fi
      elapsed "$L/$tag.raw" > "$L/$tag.seconds" || bad=1
    else
      bad=1
    fi
  done
  if [ -s "$L/$n-base.seconds" ] && [ -s "$L/$n-stage.seconds" ]; then
    awk -v n="$n" 'NR==1{b=$1} NR==2{printf "RACE_DELTA cmd/ailang-worldd %d base=%.2f stage=%.2f delta=%.2f\n",n,b,$1,$1-b}'       "$L/$n-base.seconds" "$L/$n-stage.seconds" | tee -a "$L/deltas"
  fi
done
if [ "$bad" -eq 0 ]; then
  minimum < "$L/deltas" || bad=1
fi
echo "RACE_LOGS $L"
echo ALL_DONE
exit "$bad"
````

````bash route-order.sh
#!/bin/bash
set -uo pipefail
TOOL_HOME=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOL_HOME/env.sh"
. "$TOOL_HOME/measure.sh"
L=$(mktemp -d "$S/route-order.XXXXXX") || exit 2
root='^TestOperatorFinishRouteWorker$'
row="$root/"'^card$/^restart-expired$'
printf 'ORDER_FILTER %s\n' "$row"
if [ "${PLAN_REHEARSE:-0}" = 1 ]; then
  printf "UNINFORMATIVE UNDER SANDBOX: go test -count=1 -timeout 20m -v -run %q ./cmd/ailang-worldd/\n" "$row"
  echo ALL_DONE
  exit 0
fi
export PLAN_STICKY=1 FAILSET_SUBTESTS=1
measure_go "$S/rt-base" "$L" before cmd/ailang-worldd 1250 -timeout 20m -v -run "$row" || exit
grep -qx 1 "$L/before.raw.rc" && grep -q 'refusals drew randomness 0 times, want 9' "$L/before.raw" || exit 1
measure_go "$1" "$L" after cmd/ailang-worldd 1250 -timeout 20m -v -run "$row" && all_pass "$L" after || exit
grep -q '^=== RUN *TestOperatorFinishRouteWorker/card/restart-expired$' "$L/after.raw" || exit 1
measure_go "$1" "$L" root cmd/ailang-worldd 1250 -timeout 20m -v -run "$root" && all_pass "$L" root || exit
printf 'ORDER_RC before=%s after=%s root=%s\n' "$(cat "$L/before.raw.rc")" "$(cat "$L/after.raw.rc")" "$(cat "$L/root.raw.rc")"
echo ALL_DONE
````

````bash base-probes.sh
#!/bin/bash
set -euo pipefail
TOOL_HOME=$(cd "$(dirname "$0")" && pwd -P)
. "$TOOL_HOME/env.sh"
T="$S/rt-base"
cd "$WORKTREE"
printf 'BASH_VERSION %s\n' "$BASH_VERSION"
[ "$(git rev-parse HEAD)" = "$B" ]
git diff --stat 0495f586 "$B"
if grep -rn WORLD_CHROME .github/; then exit 2; else [ "$?" = 1 ]; fi
count=$(grep -c 'go test' .github/workflows/ci.yml)
test "$count" -gt 0
printf 'CI_CHROME_GREP hits=0 positive_go_test=%s\n' "$count"
git --version
uptime
cd "$T"
grep -nF 'strings.TrimLeft(status, " ") == ref+" (non-fast-forward)"' host/worktree/push.go
grep -nF 'strings.TrimLeft(status, " ") == ref+" (pre-receive hook declined)"' host/worktree/push.go
grep -nF '|| len(tree.Paths) == 0' cmd/ailang-worldd/operator_finish_manifest.go
grep -nF 'refusals drew randomness' cmd/ailang-worldd/operator_finish_issue_test.go
grep -nF "a committed worktree's review" cmd/ailang-worldd/operator_finish_expiry_test.go
grep -nF 'len(m.Commit.Snapshot.Paths) == 0' cmd/ailang-worldd/operator_finish_local.go
grep -nF 'strings.TrimSpace(head) != card.SHA' cmd/ailang-worldd/operator_finish_readback.go
grep -nF 'strings.TrimSpace(subject) != r.Title' cmd/ailang-worldd/operator_finish_readback.go
grep -nF 'const finishCardCanExpire =' host/store/operator_finish_card.go
grep -nF 'UPDATE operator_actions SET state=' host/store/operator_finish_push.go
python3 - "$S" <<'PY'
from pathlib import Path
import json
import sys
s = Path(sys.argv[1])
for stage in ("M1", "M2", "M3"):
    for row in json.loads((s/f"mutants-{stage}.json").read_text()):
        for e in row["edits"]:
            p = (s/f"st-{stage}"/e["path"])
            assert p.read_text().count(e["old"]) == 1, (row["id"], p)
            assert "s11j fabricated anchor missing at all stages" not in p.read_text(), p
            print("ANCHOR",stage,row["id"],"count=1",e["path"])
print("ANCHOR_CONTROL fabricated=MISSING")
PY
echo ALL_DONE
````

````bash selectors.sh
BROKER_SUBPROCESS='^TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential$'
LIFECYCLE='^TestOperatorActionLifecycleLaw$'
DERIVATION='^TestOperatorDerivationLaws$'
LAWS='^(TestOperatorActionLifecycleLaw|TestOperatorDerivationLaws)$'
CMD_SAFE='^(TestFinishProductionGHArgv|TestFinishProductionGHIdentity|TestCLICredentialWriterSites|TestSessionRootBudgets|TestOperatorProductionDeadlines|TestRunnerPathRefusalClasses|TestQuickstartSection20MatchesTheFinishFlag|TestOperatorFinishWorktreeFence|TestOperatorFinishCaptureBounds|TestOperatorFinishReadReplacement|TestOperatorFinishConfigReplacement|TestOperatorCommitReservationFence|TestOperatorCommitIdentity|TestOperatorFinishCleanupFences|TestOperatorFinishCleanupCredentialFreeze|TestFinishRevokeSessionIDs|TestOperatorFinishSuccessorAdmissionRefused)$'
DAEMON_SAFE='^(TestEpisodeFinish.*|TestDaemonCredentialWriterSites|TestDaemonDependencyAllowlist|TestDaemonCallerInventoryAliasControl|TestOperatorFinishLinkedCard|TestQuickstartDecisionPacketSection)$'
STORE_SAFE='^(Test(Next)?OperatorFinish.*|TestFailOperatorFinishPush|TestOperatorActionLifecycleLaw|TestOperatorDerivationLaws|TestCommitFinishRecord|TestStoreSurfaceTakesContext|TestStoreDeadlineGuardDynamic|TestNoNewDeadlineFreeStoreReads|TestOperatorSchema10|TestOperatorSchema10Constraints)$'
WORKTREE_SAFE='^Test(Push|Output|Add|IsLinked|Remove).*'
````

````bash named-mutants.sh
#!/bin/bash
set -euo pipefail
S=$(cd "$(dirname "$0")" && pwd -P)
. "$S/env.sh"
exec python3 "$S/mutate.py" "$@"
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
for root in ["cmd", "host", "scripts"]:
    for f in sorted((tree / root).rglob("*_test.go")):
        relative = f.relative_to(tree)
        by_pkg.setdefault(str(relative.parent), {})[relative] = (
            f.read_text(), set(re.findall(r"(?m)^func (Test\w+)\(\w+ \*testing\.T\)", f.read_text())))
paths = [Path(x) for x in changed.read_text().splitlines()]
inventory = {p: set() for p in by_pkg}
for path in paths:
    pkg = str(path.parent)
    if path.as_posix() == "design_docs/sketches/operatoraction.ail":
        inventory["host/store"].update({"TestOperatorActionLifecycleLaw", "TestOperatorDerivationLaws"})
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
        if quickstart or finish_reader or asset_reader and (pkg in {str(p.parent) for p in paths} or pkg == "host/surfacepage"
                                             or pkg == "host/daemon" and f.name.startswith("surface")):
            inventory[pkg].update(tests)
for pkg, tests in {
    "cmd/ailang-worldd": ["TestOperatorFinishSuccessorAdmissionRefused", "TestFinishProductionGHArgv", "TestCLICredentialWriterSites", "TestSessionRootBudgets",
                         "TestOperatorProductionDeadlines", "TestRunnerPathRefusalClasses", "TestSessionRevokeByEpisode",
                         "TestFinishProductionGHIdentity", "TestOperatorFinishCleanupCredentialFreeze",
                         "TestFinishRevokeSessionIDs", "TestFinishConfirmOnSurfaceInChrome",
                         "TestConfirmPageConfirmsWithAPasskeyInChrome", "TestConfirmPageShowsTheFinishPromptInChrome"],
    "host/store": ["TestOperatorActionLifecycleLaw", "TestOperatorDerivationLaws", "TestStoreSurfaceTakesContext",
                   "TestStoreDeadlineGuardDynamic", "TestProductionGoSurface", "TestProductionContextRoots",
                   "TestNoNewDeadlineFreeStoreReads", "TestOperatorSchema10", "TestOperatorSchema10Constraints",
                   "TestCommitFinishRecord"],
    "host/daemon": ["TestDaemonCredentialWriterSites", "TestDaemonDependencyAllowlist", "TestDaemonCallerInventoryAliasControl", "TestOperatorCardAssets",
                     "TestOperatorFinishLinkedCard", "TestOperatorFinishCardRejectsForeignPRLink"],
}.items():
    inventory[pkg].update(tests)
# Keep every daemon TestEpisodeFinish member independently of the diff.
daemon = by_pkg["host/daemon"]
inventory["host/daemon"].update(n for _, ts in daemon.values() for n in ts if n.startswith("TestEpisodeFinish"))
available = {n for _, ts in daemon.values() for n in ts}
assert "TestEpisodeFinishTerminalApprovalReuse" in available
fake = "TestEpisodeFinishFabricatedS11j"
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
assert milestone in {"M1", "M2", "M3"}, milestone
mode = os.environ.get("PLAN_MUTATION_MODE", "sandbox")
assert mode in {"sandbox", "outside"}, mode
rows = json.loads((scratch / f"mutants-{milestone}.json").read_text())
by_id = {r["id"]: r for m in ("M1", "M2", "M3")
         for r in json.loads((scratch / f"mutants-{m}.json").read_text())}
stage_ids = {r["id"] for r in rows}
ids = set(Path(sys.argv[4]).read_text().split()) if len(sys.argv) > 4 else stage_ids
assert ids <= by_id.keys(), ids - by_id.keys()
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
for ident in sorted(ids - stage_ids):
    row = by_id[ident]
    test = row["test"] + ("/" + row["subtest"] if row["subtest"] else "")
    emit(f"{ident} SKIPPED {test}")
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
    return re.search(r"\[(?:build|setup) failed\]|BOUND EXCEEDED|panic: test timed out|no tests to run|bind: operation not permitted", raw)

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
                emit(f"EDIT_APPLIED {ident} {edit['path']} count=1 " + hashlib.sha256(data).hexdigest()
                     + " " + hashlib.sha256(updated).hexdigest())
            print("RUN", ident, subprocess.check_output(["uptime"], text=True).strip(), flush=True)
            if is_pending:
                compile_cmd = ["600", "go", "test", "-count=1", "-timeout", "9m",
                               "-run", "^$", "./" + row["package"] + "/"]
                compiled = run(root, compile_cmd, ident + ".compile.log")
                if compiled.returncode != 0 or "[no tests to run]" not in compiled.stdout:
                    raise ValueError(f"mutated test compile rc={compiled.returncode}")
                import shlex
                emit("UNINFORMATIVE UNDER SANDBOX " + shlex.join(command[1:]))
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
                    assertions = re.findall(r"(?m)^\s+\S+\.go:\d+: (.*)$", raw)
                    earlier = row.get("expected_earlier")
                    if earlier and any(earlier in assertion for assertion in assertions):
                        emit(f"ATTRIBUTION {ident} earlier assertion in {name}: {earlier}")
                    elif assertions:
                        emit(f"ATTRIBUTION {ident} {assertions[0]}")
                else:
                    raise ValueError(f"unattributed failure outside named row: {sorted(failures(raw))}")
            k = row["kind"]
            if (k == "equiv" and disposition == "SURVIVED"
                    and dispositions.get(row["proof"]) == "KILLED"
                    and all(dispositions.get(guard) == "SURVIVED" for guard in row.get("other_controls", []))):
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

````text changed-M1
cmd/ailang-worldd/operator_finish_cleanup_test.go
cmd/ailang-worldd/operator_finish_issue_test.go
cmd/ailang-worldd/operator_finish_push_test.go
cmd/ailang-worldd/operator_finish_readback_test.go
cmd/ailang-worldd/operator_finish_record_test.go
cmd/ailang-worldd/operator_finish_remote_test.go
cmd/ailang-worldd/operator_finish_route_test.go
````

````text named-mutant-ids-M1

````

````json mutants-M1
[
  {
    "id": "s11j-extra-draw-root",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "card/entropy-challenge",
    "selector": "^TestOperatorFinishRouteWorker$",
    "kind": "kill",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_issue_test.go",
        "old": "if calls++; calls == fail {\n\t\t\t\t\treturn errors.New",
        "new": "if calls++; calls == fail {\n\t\t\t\t\tif fail == 2 { _ = saved(b) }\n\t\t\t\t\treturn errors.New"
      }
    ]
  },
  {
    "id": "s11j-extra-draw-filtered",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "card/entropy-challenge",
    "selector": "^TestOperatorFinishRouteWorker$/^card$/^entropy-challenge$",
    "kind": "kill",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_issue_test.go",
        "old": "if calls++; calls == fail {\n\t\t\t\t\treturn errors.New",
        "new": "if calls++; calls == fail {\n\t\t\t\t\tif fail == 2 { _ = saved(b) }\n\t\t\t\t\treturn errors.New"
      }
    ]
  },
  {
    "id": "s11j-draw-comment-live",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "card/entropy-challenge",
    "selector": "^TestOperatorFinishRouteWorker$/^card$/^entropy-challenge$",
    "kind": "live",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_issue_test.go",
        "old": "beforeDraws := draws",
        "new": "beforeDraws := draws // Compare this row only."
      }
    ]
  },
  {
    "id": "s11i-inherited-empty-review-route",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "card/restart-expired",
    "selector": "^TestOperatorFinishRouteWorker$/^card$/^restart-expired$",
    "kind": "kill",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_manifest.go",
        "old": " || len(tree.Paths) == 0",
        "new": ""
      }
    ]
  }
]
````

````text changed-M2
cmd/ailang-worldd/operator_finish_card.go
cmd/ailang-worldd/operator_finish_chrome_test.go
cmd/ailang-worldd/operator_finish_cleanup_test.go
cmd/ailang-worldd/operator_finish_expiry_test.go
cmd/ailang-worldd/operator_finish_issue_test.go
cmd/ailang-worldd/operator_finish_local.go
cmd/ailang-worldd/operator_finish_push_test.go
cmd/ailang-worldd/operator_finish_readback.go
cmd/ailang-worldd/operator_finish_readback_test.go
cmd/ailang-worldd/operator_finish_record_test.go
cmd/ailang-worldd/operator_finish_remote_test.go
cmd/ailang-worldd/operator_finish_retained_test.go
cmd/ailang-worldd/operator_finish_route_test.go
cmd/ailang-worldd/operator_finish_runner.go
cmd/ailang-worldd/operator_finish_successor.go
cmd/ailang-worldd/operator_finish_tree.go
design_docs/sketches/operatoraction.ail
docs/QUICKSTART.md
host/daemon/surface_operator_read.go
host/store/operator_cas.go
host/store/operator_finish_push.go
host/store/operator_finish_review.go
host/store/operator_finish_successor.go
host/store/operator_finish_successor_test.go
host/store/operator_finish_terminal_test.go
````

````text named-mutant-ids-M2

````

````json mutants-M2
[
  {
    "id": "s11j-source-episode",
    "package": "host/store",
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "expired/wrong-episode",
    "selector": "^TestOperatorFinishRetainedSource$/^expired$/^wrong-episode$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "WHERE episode_id=? AND kind='finish'",
        "new": "WHERE ? IS NOT NULL AND kind='finish'"
      }
    ]
  },
  {
    "id": "s11j-source-latest",
    "package": "host/store",
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "expired/uncertain",
    "selector": "^TestOperatorFinishRetainedSource$/^expired$/^uncertain$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": " OR state='uncertain'",
        "new": ""
      }
    ]
  },
  {
    "id": "s11j-source-old-boundary",
    "package": "host/store",
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "expired/newer-boundary",
    "selector": "^TestOperatorFinishRetainedSource$/^expired$/^newer-boundary$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "ORDER BY rowid DESC LIMIT 1",
        "new": "ORDER BY terminal_at DESC, rowid DESC LIMIT 1"
      }
    ]
  },
  {
    "id": "s11j-source-commit-needed",
    "package": "host/store",
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "expired/cancelled-no-commit",
    "selector": "^TestOperatorFinishRetainedSource$/^expired$/^cancelled-no-commit$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "\n\t\tAND EXISTS (SELECT 1 FROM operator_action_steps s WHERE s.action_id=operator_actions.id AND s.kind='commit')",
        "new": ""
      }
    ]
  },
  {
    "id": "s11j-source-id",
    "package": "host/store",
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "expired/source-id",
    "selector": "^TestOperatorFinishRetainedSource$/^expired$/^source-id$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": " || action.ID != row.ID",
        "new": ""
      }
    ]
  },
  {
    "id": "s11j-source-digest",
    "package": "host/store",
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "expired/digest",
    "selector": "^TestOperatorFinishRetainedSource$/^expired$/^digest$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": " || !bytes.Equal(row.Digest, digest[:])",
        "new": ""
      }
    ]
  },
  {
    "id": "s11j-source-review",
    "package": "host/store",
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "expired/review",
    "selector": "^TestOperatorFinishRetainedSource$/^expired$/^review$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "if err != nil || !bytes.Equal(row.Review, review[:]) {",
        "new": "if err != nil || len(review) == 0 {"
      }
    ]
  },
  {
    "id": "s11j-source-card-id",
    "package": "host/store",
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "expired/card-identity",
    "selector": "^TestOperatorFinishRetainedSource$/^expired$/^card-identity$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "AND s.identity=? AND s.phase='observed'",
        "new": "AND ? IS NOT NULL AND s.phase='observed'"
      }
    ]
  },
  {
    "id": "s11j-source-card-version",
    "package": "host/store",
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "expired/card-version",
    "selector": "^TestOperatorFinishRetainedSource$/^expired$/^card-version$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "s.phase='observed' AND s.version=1",
        "new": "s.phase='observed'"
      }
    ]
  },
  {
    "id": "s11j-source-card-receipt",
    "package": "host/store",
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "expired/card-receipt",
    "selector": "^TestOperatorFinishRetainedSource$/^expired$/^card-receipt$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": " || card.Request != row.V3ID",
        "new": ""
      }
    ]
  },
  {
    "id": "s11j-source-check-owner",
    "package": "host/store",
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "expired/check-owner",
    "selector": "^TestOperatorFinishRetainedSource$/^expired$/^check-owner$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "stepOwner != owner || ",
        "new": ""
      }
    ]
  },
  {
    "id": "s11j-source-check-version",
    "package": "host/store",
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "expired/check-version",
    "selector": "^TestOperatorFinishRetainedSource$/^expired$/^check-version$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": " || version != 2",
        "new": ""
      }
    ]
  },
  {
    "id": "s11j-source-commit-sha",
    "package": "host/store",
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "expired/commit-sha",
    "selector": "^TestOperatorFinishRetainedSource$/^expired$/^commit-sha$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "journal.Commit.SHA != card.SHA || ",
        "new": ""
      }
    ]
  },
  {
    "id": "s11j-source-commit-order",
    "package": "host/store",
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "expired/commit-order",
    "selector": "^TestOperatorFinishRetainedSource$/^expired$/^commit-order$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": " || !operatorLocalOID.MatchString(tree)",
        "new": " || len(tree) == 0"
      }
    ]
  },
  {
    "id": "s11j-source-check-order",
    "package": "host/store",
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "expired/check-order",
    "selector": "^TestOperatorFinishRetainedSource$/^expired$/^check-order$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": " || step.Identity != fmt.Sprintf(\"%s:%02d\", row.ID, i)",
        "new": " || fmt.Sprintf(\"%s:%02d\", row.ID, i) == \"\""
      }
    ]
  },
  {
    "id": "s11j-source-check-result",
    "package": "host/store",
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "expired/check-result",
    "selector": "^TestOperatorFinishRetainedSource$/^expired$/^check-result$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": " || check.Result != \"passed\"",
        "new": ""
      }
    ]
  },
  {
    "id": "s11j-source-no-later",
    "package": "host/store",
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "expired/later",
    "selector": "^TestOperatorFinishRetainedSource$/^expired$/^later$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "SELECT `+finishNoLaterRemoteStep+`,",
        "new": "SELECT 1,"
      }
    ]
  },
  {
    "id": "s11j-source-push-owner",
    "package": "host/store",
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "expired/push-owner",
    "selector": "^TestOperatorFinishRetainedSource$/^expired$/^push-owner$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "s.owner=? AND s.phase",
        "new": "? IS NOT NULL AND s.phase"
      }
    ]
  },
  {
    "id": "s11j-source-push-phase",
    "package": "host/store",
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "expired/push-phase",
    "selector": "^TestOperatorFinishRetainedSource$/^expired$/^push-phase$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "AND s.phase='reserved' AND s.version=?",
        "new": "AND s.version=?"
      }
    ]
  },
  {
    "id": "s11j-source-wrong-version-expiry",
    "package": "host/store",
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "expired/wrong-version",
    "selector": "^TestOperatorFinishRetainedSource$/^expired$/^wrong-version$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "s.version=?\n\t\t AND",
        "new": "? IS NOT NULL\n\t\t AND"
      }
    ]
  },
  {
    "id": "s11j-source-wrong-version-failure",
    "package": "host/store",
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "failed/wrong-version",
    "selector": "^TestOperatorFinishRetainedSource$/^failed$/^wrong-version$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "s.version=?\n\t\t AND",
        "new": "? IS NOT NULL\n\t\t AND"
      }
    ]
  },
  {
    "id": "s11j-source-wrong-decision",
    "package": "host/store",
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "expired/wrong-decision",
    "selector": "^TestOperatorFinishRetainedSource$/^expired$/^wrong-decision$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": " AND s.identity=v.request_id||'@'||v.decision_ref",
        "new": ""
      }
    ]
  },
  {
    "id": "s11j-source-wrong-outcome",
    "package": "host/store",
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "expired/wrong-outcome",
    "selector": "^TestOperatorFinishRetainedSource$/^expired$/^wrong-outcome$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "v.outcome='approved' AND",
        "new": "v.outcome IS NOT NULL AND"
      }
    ]
  },
  {
    "id": "s11j-source-verb-bytes",
    "package": "host/store",
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "expired/wrong-verb-bytes",
    "selector": "^TestOperatorFinishRetainedSource$/^expired$/^wrong-verb-bytes$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "v.request=?",
        "new": "? IS NOT NULL"
      }
    ]
  },
  {
    "id": "s11j-source-verb-digest",
    "package": "host/store",
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "expired/wrong-verb-digest",
    "selector": "^TestOperatorFinishRetainedSource$/^expired$/^wrong-verb-digest$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "v.digest=?",
        "new": "? IS NOT NULL"
      }
    ]
  },
  {
    "id": "s11j-source-verb-challenge",
    "package": "host/store",
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "expired/wrong-verb-challenge",
    "selector": "^TestOperatorFinishRetainedSource$/^expired$/^wrong-verb-challenge$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "v.challenge=?",
        "new": "? IS NOT NULL"
      }
    ]
  },
  {
    "id": "s11j-source-verb-episode",
    "package": "host/store",
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "expired/wrong-verb-episode",
    "selector": "^TestOperatorFinishRetainedSource$/^expired$/^wrong-verb-episode$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "v.episode_id=operator_actions.episode_id AND ",
        "new": ""
      }
    ]
  },
  {
    "id": "s11j-source-verb-created",
    "package": "host/store",
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "expired/wrong-verb-created",
    "selector": "^TestOperatorFinishRetainedSource$/^expired$/^wrong-verb-created$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "v.created_at=?",
        "new": "? IS NOT NULL"
      }
    ]
  },
  {
    "id": "s11j-source-verb-expiry",
    "package": "host/store",
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "expired/wrong-verb-expiry",
    "selector": "^TestOperatorFinishRetainedSource$/^expired$/^wrong-verb-expiry$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "v.expires_at=?",
        "new": "? IS NOT NULL"
      }
    ]
  },
  {
    "id": "s11j-source-sibling-push",
    "package": "host/store",
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "expired/sibling-push",
    "selector": "^TestOperatorFinishRetainedSource$/^expired$/^sibling-push$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "(pushes == 0 || pushes == 1 && push != \"\")",
        "new": "(pushes == 0 || pushes >= 1 && push != \"\")"
      }
    ]
  },
  {
    "id": "s11j-source-clock",
    "package": "host/store",
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "expired/terminal-clock",
    "selector": "^TestOperatorFinishRetainedSource$/^expired$/^terminal-clock$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": " && row.TerminalAt == card.ExpiresAt",
        "new": ""
      }
    ]
  },
  {
    "id": "s11j-source-succeeded",
    "package": "host/store",
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "failed/succeeded",
    "selector": "^TestOperatorFinishRetainedSource$/^failed$/^succeeded$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "row.State == \"failed\" && pushes == 1",
        "new": "(row.State == \"failed\" || row.State == \"succeeded\") && pushes == 1"
      },
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "if row.State == \"failed\" {",
        "new": "if row.State == \"failed\" || row.State == \"succeeded\" {"
      }
    ]
  },
  {
    "id": "s11j-source-uncertain",
    "package": "host/store",
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "failed/uncertain",
    "selector": "^TestOperatorFinishRetainedSource$/^failed$/^uncertain$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "row.State == \"failed\" && pushes == 1",
        "new": "(row.State == \"failed\" || row.State == \"uncertain\") && pushes == 1"
      },
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "if row.State == \"failed\" {",
        "new": "if row.State == \"failed\" || row.State == \"uncertain\" {"
      }
    ]
  },
  {
    "id": "s11j-source-cancelled",
    "package": "host/store",
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "failed/cancelled",
    "selector": "^TestOperatorFinishRetainedSource$/^failed$/^cancelled$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "row.State == \"failed\" && pushes == 1",
        "new": "(row.State == \"failed\" || row.State == \"cancelled\") && pushes == 1"
      },
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "if row.State == \"failed\" {",
        "new": "if row.State == \"failed\" || row.State == \"cancelled\" {"
      }
    ]
  },
  {
    "id": "s11j-source-expired-accepted",
    "package": "host/store",
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "expired/accepted",
    "selector": "^TestOperatorFinishRetainedSource$/^expired$/^accepted$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "row.State == \"expired\" && row.TerminalAt",
        "new": "row.State == \"succeeded\" && row.TerminalAt"
      }
    ]
  },
  {
    "id": "s11j-source-expired-without-push",
    "package": "host/store",
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "expired/no-reservation",
    "selector": "^TestOperatorFinishRetainedSource$/^expired$/^no-reservation$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "(pushes == 0 || pushes == 1 && push != \"\")",
        "new": "(pushes == 1 && push != \"\")"
      }
    ]
  },
  {
    "id": "s11j-source-failed-accepted",
    "package": "host/store",
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "failed/accepted",
    "selector": "^TestOperatorFinishRetainedSource$/^failed$/^accepted$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "row.State == \"failed\" && pushes == 1",
        "new": "row.State == \"uncertain\" && pushes == 1"
      }
    ]
  },
  {
    "id": "s11j-source-failed-needs-push",
    "package": "host/store",
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "failed/no-reservation",
    "selector": "^TestOperatorFinishRetainedSource$/^failed$/^no-reservation$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "row.State == \"failed\" && pushes == 1 && push != \"\"",
        "new": "row.State == \"failed\" && (pushes == 0 || pushes == 1 && push != \"\")"
      }
    ]
  },
  {
    "id": "s11j-source-comment-live",
    "package": "host/store",
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "expired/accepted",
    "selector": "^TestOperatorFinishRetainedSource$/^expired$/^accepted$",
    "kind": "live",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "// OperatorFinishSuccessor binds a new review to exact retained preparation.",
        "new": "// OperatorFinishSuccessor binds a review to exact retained preparation."
      }
    ]
  },
  {
    "id": "s11j-carry-signed-source",
    "package": "host/store",
    "test": "TestOperatorFinishSuccessorClaim",
    "subtest": "signed-source",
    "selector": "^TestOperatorFinishSuccessorClaim$/^signed-source$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": " || *manifest.Successor != reviewed",
        "new": ""
      }
    ]
  },
  {
    "id": "s11j-carry-source-cas",
    "package": "host/store",
    "test": "TestOperatorFinishSuccessorClaim",
    "subtest": "source-cas",
    "selector": "^TestOperatorFinishSuccessorClaim$/^source-cas$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "if current != reviewed {",
        "new": "if current.SHA != reviewed.SHA {"
      }
    ]
  },
  {
    "id": "s11j-carry-effect-cas",
    "package": "host/store",
    "test": "TestOperatorFinishSuccessorClaim",
    "subtest": "effect-cas",
    "selector": "^TestOperatorFinishSuccessorClaim$/^effect-cas$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "}{row.State, owner, push, row.TerminalAt, card, steps}",
        "new": "}{row.State, owner, push[:0], row.TerminalAt, card, steps}"
      }
    ]
  },
  {
    "id": "s11j-carry-atomic",
    "package": "host/store",
    "test": "TestOperatorFinishSuccessorClaim",
    "subtest": "rollback",
    "selector": "^TestOperatorFinishSuccessorClaim$/^rollback$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "return err\n\t\t}\n\t}\n\treturn nil\n}\n\nconst OperatorFinishRetryRemedy",
        "new": "return nil\n\t\t}\n\t}\n\treturn nil\n}\n\nconst OperatorFinishRetryRemedy"
      }
    ]
  },
  {
    "id": "s11j-carry-identity",
    "package": "host/store",
    "test": "TestOperatorFinishSuccessorClaim",
    "subtest": "accepted",
    "selector": "^TestOperatorFinishSuccessorClaim$/^accepted$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "row.ID+\":\"+suffix, row.ID",
        "new": "row.ID+\":changed-\"+suffix, row.ID"
      }
    ]
  },
  {
    "id": "s11j-carry-ownership",
    "package": "host/store",
    "test": "TestOperatorFinishSuccessorClaim",
    "subtest": "accepted",
    "selector": "^TestOperatorFinishSuccessorClaim$/^accepted$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "row.ID, owner, now, s.Raw",
        "new": "row.ID, source.ID, now, s.Raw"
      }
    ]
  },
  {
    "id": "s11j-carry-no-copy",
    "package": "host/store",
    "test": "TestOperatorFinishSuccessorClaim",
    "subtest": "accepted",
    "selector": "^TestOperatorFinishSuccessorClaim$/^accepted$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_cas.go",
        "old": "if successor != nil {",
        "new": "if successor != nil && false {"
      }
    ]
  },
  {
    "id": "s11j-retry-stale",
    "package": "host/store",
    "test": "TestOperatorFinishRetryReady",
    "subtest": "expired/stale",
    "selector": "^TestOperatorFinishRetryReady$/^expired$/^stale$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": " || !h.Available(build, \"finish\", now)",
        "new": ""
      }
    ]
  },
  {
    "id": "s11j-retry-checkpoint",
    "package": "host/store",
    "test": "TestOperatorFinishRetryReady",
    "subtest": "failed/checkpoint-changed",
    "selector": "^TestOperatorFinishRetryReady$/^failed$/^checkpoint-changed$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "return err == nil && ref == *m.Successor",
        "new": "return err == nil && ref.SHA == m.Successor.SHA"
      }
    ]
  },
  {
    "id": "s11j-remedy-go-drift",
    "package": "host/store",
    "test": "TestOperatorDerivationLaws",
    "subtest": "",
    "selector": "^TestOperatorDerivationLaws$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_push.go",
        "old": "expired before the push was admitted; the commit stays local and unpushed\"",
        "new": "expired before the push was admitted; the commit stays local and unpushed, and the World app does not offer a fresh finish review for a committed worktree yet\""
      }
    ]
  },
  {
    "id": "s11j-remedy-ail-drift",
    "package": "host/store",
    "test": "TestOperatorDerivationLaws",
    "subtest": "",
    "selector": "^TestOperatorDerivationLaws$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "design_docs/sketches/operatoraction.ail",
        "old": "((\"abc\", \"vr-1\", \"\", 0, true, false),\n   \"local commit abc retained; PR confirmation vr-1 expired before the push was admitted; the commit stays local and unpushed\"",
        "new": "((\"abc\", \"vr-1\", \"\", 0, true, false),\n   \"local commit abc retained; PR confirmation vr-1 expired before the push was admitted; the commit stays local and unpushed, and the World app does not offer a fresh finish review for a committed worktree yet\""
      }
    ]
  },
  {
    "id": "s11j-remedy-ail-body",
    "package": "host/store",
    "test": "finishPushLine_test_5",
    "subtest": "",
    "selector": "^finishPushLine_test_5$",
    "kind": "kill",
    "outside": false,
    "edits": [
      {
        "path": "design_docs/sketches/operatoraction.ail",
        "old": "else \"${line}expired before the push was admitted; the commit stays local and unpushed\"",
        "new": "else \"${line}expired before the push was admitted; the commit stays local and unpushed, and the World app does not offer a fresh finish review for a committed worktree yet\""
      }
    ],
    "driver": "ail"
  },
  {
    "id": "s11j-head",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRetainedWalkthrough",
    "subtest": "head",
    "selector": "^TestOperatorFinishRetainedWalkthrough$/^head$",
    "kind": "kill",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_successor.go",
        "old": " || sha != ref.SHA",
        "new": " || sha == \"\""
      }
    ]
  },
  {
    "id": "s11j-clean",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRetainedWalkthrough",
    "subtest": "dirty-worktree",
    "selector": "^TestOperatorFinishRetainedWalkthrough$/^dirty-worktree$",
    "kind": "kill",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_successor.go",
        "old": " || len(clean.Paths) != 0",
        "new": ""
      }
    ]
  },
  {
    "id": "s11j-index-no-write",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRetainedWalkthrough",
    "subtest": "dirty-worktree",
    "selector": "^TestOperatorFinishRetainedWalkthrough$/^dirty-worktree$",
    "kind": "kill",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_tree.go",
        "old": "\"-c\", \"diff.autoRefreshIndex=false\", ",
        "new": ""
      }
    ]
  },
  {
    "id": "s11j-check-digest",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRetainedWalkthrough",
    "subtest": "check-digest",
    "selector": "^TestOperatorFinishRetainedWalkthrough$/^check-digest$",
    "kind": "kill",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_successor.go",
        "old": " || !finishReviewInputsMatch(i.manifest, previous)",
        "new": ""
      }
    ]
  },
  {
    "id": "s11j-old-report-equality",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRetainedWalkthrough",
    "subtest": "post-check-report",
    "selector": "^TestOperatorFinishRetainedWalkthrough$/^post-check-report$",
    "kind": "kill",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_successor.go",
        "old": "previous.Worktree != i.manifest.Worktree ||",
        "new": "previous.Worktree != i.manifest.Worktree || previous.Report != i.manifest.Report ||"
      }
    ]
  },
  {
    "id": "s11j-world-entry",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRetainedWalkthrough",
    "subtest": "world-entry",
    "selector": "^TestOperatorFinishRetainedWalkthrough$/^world-entry$",
    "kind": "kill",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_successor.go",
        "old": "if !finishWorldEvidence(ctx, c.World, check) {",
        "new": "if check.Entry < 1 {"
      }
    ]
  },
  {
    "id": "s11j-duplicate-operation",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRetainedWalkthrough",
    "subtest": "duplicate-operation",
    "selector": "^TestOperatorFinishRetainedWalkthrough$/^duplicate-operation$",
    "kind": "kill",
    "outside": true,
    "edits": [
      {
        "path": "host/daemon/surface_operator.go",
        "old": "writeApprovalJSON(w, http.StatusOK, operatorStatusFor(row, now))\n\t\treturn",
        "new": "d.operatorError(w, store.ErrOperatorConflict)\n\t\treturn"
      }
    ]
  },
  {
    "id": "s11j-duplicate-delivery",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRetainedWalkthrough",
    "subtest": "duplicate-delivery",
    "selector": "^TestOperatorFinishRetainedWalkthrough$/^duplicate-delivery$",
    "kind": "kill",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_card.go",
        "old": "return putFinishCard(e, c, h, cas, row.Episode, src.clock())\n\t}",
        "new": "return nil\n\t}"
      }
    ]
  },
  {
    "id": "s11j-old-card-linked",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRetainedWalkthrough",
    "subtest": "old-card",
    "selector": "^TestOperatorFinishRetainedWalkthrough$/^old-card$",
    "kind": "kill",
    "outside": true,
    "edits": [
      {
        "path": "host/store/operator_finish_card.go",
        "old": "if linked != 0 && live != 1 {",
        "new": "if linked != 0 && live > 1 {"
      }
    ]
  },
  {
    "id": "s11j-fresh-proof",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRetainedWalkthrough",
    "subtest": "new-card-authorized",
    "selector": "^TestOperatorFinishRetainedWalkthrough$/^new-card-authorized$",
    "kind": "kill",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_readback.go",
        "old": "return db.ReserveOperatorFinishPush(write, cas, row.Owner, card, v3.ApprovedBy, v3.DecisionRef, src.clock())",
        "new": "return db.ReserveOperatorFinishPush(write, cas, row.Owner, card, v3.ApprovedBy, v3.DecisionRef, card.ExpiresAt)"
      }
    ]
  },
  {
    "id": "s11j-target-receipt",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRetainedWalkthrough",
    "subtest": "carried-receipt",
    "selector": "^TestOperatorFinishRetainedWalkthrough$/^carried-receipt$",
    "kind": "kill",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_successor.go",
        "old": " || !reflect.DeepEqual(carried.Checks, journal.Checks)",
        "new": ""
      }
    ]
  },
  {
    "id": "s11j-dirty-dispatch",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRetainedWalkthrough",
    "subtest": "new-card-authorized/dirty-before-readback",
    "selector": "^TestOperatorFinishRetainedWalkthrough$/^new-card-authorized$/^dirty-before-readback$",
    "kind": "kill",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_readback.go",
        "old": " || len(snapshot.Paths) != 0",
        "new": ""
      }
    ]
  }
]
````

````text changed-M3
cmd/ailang-worldd/operator_finish_card.go
cmd/ailang-worldd/operator_finish_chrome_test.go
cmd/ailang-worldd/operator_finish_cleanup_test.go
cmd/ailang-worldd/operator_finish_expiry_test.go
cmd/ailang-worldd/operator_finish_issue_test.go
cmd/ailang-worldd/operator_finish_local.go
cmd/ailang-worldd/operator_finish_push_test.go
cmd/ailang-worldd/operator_finish_readback.go
cmd/ailang-worldd/operator_finish_readback_test.go
cmd/ailang-worldd/operator_finish_record_test.go
cmd/ailang-worldd/operator_finish_remote_test.go
cmd/ailang-worldd/operator_finish_retained_test.go
cmd/ailang-worldd/operator_finish_route_test.go
cmd/ailang-worldd/operator_finish_runner.go
cmd/ailang-worldd/operator_finish_successor.go
cmd/ailang-worldd/operator_finish_tree.go
design_docs/sketches/operatoraction.ail
docs/QUICKSTART.md
host/daemon/surface_operator_read.go
host/store/operator_cas.go
host/store/operator_finish_push.go
host/store/operator_finish_review.go
host/store/operator_finish_successor.go
host/store/operator_finish_successor_test.go
host/store/operator_finish_terminal_test.go
````

````text named-mutant-ids-M3

````

````json mutants-M3
[
  {
    "id": "n3-title-only",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "readback/f6-title-only",
    "selector": "^TestOperatorFinishRouteWorker$/^readback$/^f6-title-only$",
    "kind": "kill",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_readback.go",
        "old": "subject, err := g.git(ctx, nil, nil, \"log\", \"-1\", \"--format=%s\", \"HEAD\")\n\tif err != nil || strings.TrimSpace(subject) != r.Title {",
        "new": "_, err = g.git(ctx, nil, nil, \"log\", \"-1\", \"--format=%s\", \"HEAD\")\n\tif err != nil {"
      }
    ]
  },
  {
    "id": "n3-head-only-on-double",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "readback/f6-head-title",
    "selector": "^TestOperatorFinishRouteWorker$/^readback$/^f6-head-title$",
    "kind": "live",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_readback.go",
        "old": "head, err := g.git(ctx, nil, nil, \"rev-parse\", \"--verify\", \"HEAD\")\n\tif err != nil || strings.TrimSpace(head) != card.SHA {",
        "new": "_, err = g.git(ctx, nil, nil, \"rev-parse\", \"--verify\", \"HEAD\")\n\tif err != nil {"
      }
    ]
  },
  {
    "id": "n3-title-only-on-double",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "readback/f6-head-title",
    "selector": "^TestOperatorFinishRouteWorker$/^readback$/^f6-head-title$",
    "kind": "live",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_readback.go",
        "old": "subject, err := g.git(ctx, nil, nil, \"log\", \"-1\", \"--format=%s\", \"HEAD\")\n\tif err != nil || strings.TrimSpace(subject) != r.Title {",
        "new": "_, err = g.git(ctx, nil, nil, \"log\", \"-1\", \"--format=%s\", \"HEAD\")\n\tif err != nil {"
      }
    ]
  },
  {
    "id": "n3-head-title-double",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "readback/f6-head-title",
    "selector": "^TestOperatorFinishRouteWorker$/^readback$/^f6-head-title$",
    "kind": "kill",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_readback.go",
        "old": "head, err := g.git(ctx, nil, nil, \"rev-parse\", \"--verify\", \"HEAD\")\n\tif err != nil || strings.TrimSpace(head) != card.SHA {",
        "new": "_, err = g.git(ctx, nil, nil, \"rev-parse\", \"--verify\", \"HEAD\")\n\tif err != nil {"
      },
      {
        "path": "cmd/ailang-worldd/operator_finish_readback.go",
        "old": "subject, err := g.git(ctx, nil, nil, \"log\", \"-1\", \"--format=%s\", \"HEAD\")\n\tif err != nil || strings.TrimSpace(subject) != r.Title {",
        "new": "_, err = g.git(ctx, nil, nil, \"log\", \"-1\", \"--format=%s\", \"HEAD\")\n\tif err != nil {"
      }
    ]
  }
]
````

````text named-mutant-ids
s11j-extra-draw-root
s11j-extra-draw-filtered
s11j-draw-comment-live
s11i-inherited-empty-review-route
s11j-source-episode
s11j-source-latest
s11j-source-old-boundary
s11j-source-commit-needed
s11j-source-id
s11j-source-digest
s11j-source-review
s11j-source-card-id
s11j-source-card-version
s11j-source-card-receipt
s11j-source-check-owner
s11j-source-check-version
s11j-source-commit-sha
s11j-source-commit-order
s11j-source-check-order
s11j-source-check-result
s11j-source-no-later
s11j-source-push-owner
s11j-source-push-phase
s11j-source-wrong-version-expiry
s11j-source-wrong-version-failure
s11j-source-wrong-decision
s11j-source-wrong-outcome
s11j-source-verb-bytes
s11j-source-verb-digest
s11j-source-verb-challenge
s11j-source-verb-episode
s11j-source-verb-created
s11j-source-verb-expiry
s11j-source-sibling-push
s11j-source-clock
s11j-source-succeeded
s11j-source-uncertain
s11j-source-cancelled
s11j-source-expired-accepted
s11j-source-expired-without-push
s11j-source-failed-accepted
s11j-source-failed-needs-push
s11j-source-comment-live
s11j-carry-signed-source
s11j-carry-source-cas
s11j-carry-effect-cas
s11j-carry-atomic
s11j-carry-identity
s11j-carry-ownership
s11j-carry-no-copy
s11j-retry-stale
s11j-retry-checkpoint
s11j-remedy-go-drift
s11j-remedy-ail-drift
s11j-remedy-ail-body
s11j-head
s11j-clean
s11j-index-no-write
s11j-check-digest
s11j-old-report-equality
s11j-world-entry
s11j-duplicate-operation
s11j-duplicate-delivery
s11j-old-card-linked
s11j-fresh-proof
s11j-target-receipt
s11j-dirty-dispatch
n3-title-only
n3-head-only-on-double
n3-title-only-on-double
n3-head-title-double
````

## 7. Executor and snapshot contract

From the worktree containing the two untracked plan files, extract the single `bash apply` fence with the command below and run it using Bash. The executor checks the full base SHA and clean scope, applies only the incremental P patches with `/usr/bin/patch -p1 -E`, and checks the fast acceptance and snapshots after each milestone. The plans stay outside the snapshot. The final marker is `FINAL_APPLY_RC 0`.

Extract by exact fence label so backticks remain literal.

````bash extract-apply
PLAN=design_docs/planned/w-world-address-bar-verbs-v4s11j-sprint-plan.md
awk '$0=="````bash apply"{on=1; next} on&&$0=="````"{exit} on{print}' "$PLAN" | /bin/bash
````

````bash apply
(
set -euo pipefail
export GIT_OPTIONAL_LOCKS=0
B=ffc2a7aa4af4114195a34a4c05b1ada4b8b128cd
WT=/Users/voightkampff/.ailang-slots/ailang-world/world/exec-1
STATE="$HOME/.ailang/state/world-iter468"
S="$STATE/plan-scratch"
PLAN="$WT/design_docs/planned/w-world-address-bar-verbs-v4s11j-sprint-plan.md"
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
for m in M1 M2 M3; do
  extract "${fence_mark}text changed-$m" "$TOOLS/changed-$m"
  extract "${fence_mark}diff $m" "$R/$m.patch"
  (cd "$T" && umask 022 && /usr/bin/patch -p1 -E < "$R/$m.patch") | tee "$R/patch-$m.log"
  if grep -Eiq 'offset|fuzz|FAILED|saving rejects' "$R/patch-$m.log"; then exit 2; fi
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
set -uo pipefail
TOOL_HOME="$HOME/.ailang/state/world-iter468/plan-scratch"
. "$TOOL_HOME/env.sh"
L=$(mktemp -d "$S/rt-commit.M1.XXXXXX") || exit 2
T="$WORKTREE"
if [ "${PLAN_REHEARSE:-0}" = 1 ]; then T="$S/st-M1"; fi
accept=0 guards=0
EXEC_LOG_ROOT="$L" /bin/bash "$TOOL_HOME/accept.sh" "$T" M1 outside || accept=$?
printf 'COMMIT_RESULTS M1 accept=%s guards=%s logs=%s
' "$accept" "$guards" "$L"
[ "$accept" -eq 0 ] && [ "$guards" -eq 0 ] || exit 1
echo COMMIT_TEST_OK M1
````

````bash commit-M2
#!/bin/bash
set -uo pipefail
TOOL_HOME="$HOME/.ailang/state/world-iter468/plan-scratch"
. "$TOOL_HOME/env.sh"
L=$(mktemp -d "$S/rt-commit.M2.XXXXXX") || exit 2
T="$WORKTREE"
if [ "${PLAN_REHEARSE:-0}" = 1 ]; then T="$S/st-M2"; fi
accept=0 guards=0
EXEC_LOG_ROOT="$L" /bin/bash "$TOOL_HOME/accept.sh" "$T" M2 outside || accept=$?
printf 'COMMIT_RESULTS M2 accept=%s guards=%s logs=%s
' "$accept" "$guards" "$L"
[ "$accept" -eq 0 ] && [ "$guards" -eq 0 ] || exit 1
echo COMMIT_TEST_OK M2
````

````bash commit-M3
#!/bin/bash
set -uo pipefail
TOOL_HOME="$HOME/.ailang/state/world-iter468/plan-scratch"
. "$TOOL_HOME/env.sh"
L=$(mktemp -d "$S/rt-commit.M3.XXXXXX") || exit 2
T="$WORKTREE"
if [ "${PLAN_REHEARSE:-0}" = 1 ]; then T="$S/st-M3"; fi
accept=0 guards=0
EXEC_LOG_ROOT="$L" /bin/bash "$TOOL_HOME/accept.sh" "$T" M3 outside || accept=$?
if [ "${PLAN_REHEARSE:-0}" = 1 ]; then mode=local; else mode=outside; fi
/bin/bash "$TOOL_HOME/commit-guards.sh" "$T" "$L/guards" M3 "$mode" || guards=$?
printf 'COMMIT_RESULTS M3 accept=%s guards=%s logs=%s
' "$accept" "$guards" "$L"
[ "$accept" -eq 0 ] && [ "$guards" -eq 0 ] || exit 1
echo COMMIT_TEST_OK M3
````

````text executor-rehearsal
APPLY_OK M1
ACCEPT_OK M1 fast
SNAPSHOT_FILES M1 status=7 deleted=0 manifest=7
SNAPSHOT_OK M1
ROUND_TRIP_OK M1 diff-r=0
APPLY_OK M2
ACCEPT_OK M2 fast
SNAPSHOT_FILES M2 status=25 deleted=0 manifest=25
SNAPSHOT_OK M2
ROUND_TRIP_OK M2 diff-r=0
APPLY_OK M3
ACCEPT_OK M3 fast
SNAPSHOT_FILES M3 status=25 deleted=0 manifest=25
SNAPSHOT_OK M3
ROUND_TRIP_OK M3 diff-r=0
FINAL_APPLY_RC 0
````

## 8. S11k — the remainder

| Priority | Prerequisite |
|---|---|
| Second runner process | Two fixture processes sharing temp credentials and episode lock, observing real lifetime and handoff. The current `cmd/ailang-worldd/operator_service_test.go:401–424` witness contends in a goroutine. |
| Start-to-PR Chrome | One browser start → finish → exact PR URL, with lost reply and reconnect, and three outside paired readings. |
| Judge-456 | First-bar-entry flake diagnostics, the route fixture's historical wording, already-decided/unread V3 browser coverage and the `j-app-live-noconnected` double. Current Go route owns the outcome/bytes/expiry/state guards and DOM controls stay pinned. Judge-456 report :8–11,29–40,48–55. |

## Appendix P. Compiled patches

### M1 — Judge-467 filtered RouteWorker

````diff M1
--- a/cmd/ailang-worldd/operator_finish_cleanup_test.go
+++ b/cmd/ailang-worldd/operator_finish_cleanup_test.go
@@ -200,7 +200,7 @@
 		}()
 		refuse(t, errOperatorFinishFence, turn)
 	})
-	t.Run("detach-effect-on-replay", func(t *testing.T) {
+	finishFixtureRow(t, "detach-effect-on-replay", func(t *testing.T) {
 		do(t)
 		phase("detach", "observed", 3)
 		if head() != targets.SHA || string(readStartFixtureFile(t, filepath.Join(admin, "HEAD"))) != targets.SHA+"\n" ||
@@ -235,7 +235,7 @@
 		defer p.exec(t, q, frozen.Receipt, row.ID, row.ID+":targets", row.ID+":detach")
 		refuse(t, store.ErrOperatorConflict, turn)
 	})
-	t.Run("revoke-partial-replay", func(t *testing.T) {
+	finishFixtureRow(t, "revoke-partial-replay", func(t *testing.T) {
 		if err := runnerWrite(f.creds, func(db *store.Credentials) error { return authority.Revoke(ctx, db, first) }); err != nil {
 			t.Fatal(err)
 		}
@@ -250,7 +250,7 @@
 		present(foreign, true)
 		active(t)
 	})
-	t.Run("terminal-after-receipts", func(t *testing.T) {
+	finishFixtureRow(t, "terminal-after-receipts", func(t *testing.T) {
 		do(t)
 		got, err := f.db.OperatorAction(ctx, row.ID, f.now)
 		if err != nil || got.State != "succeeded" || got.Owner != "" || got.TerminalAt != f.now {
--- a/cmd/ailang-worldd/operator_finish_issue_test.go
+++ b/cmd/ailang-worldd/operator_finish_issue_test.go
@@ -65,21 +65,25 @@
 		f.h.Owner.Nonce = nonce
 	}
 	restart("restarted-runner-1")
-	refuse := func(name string, want error, text string, setup func() func()) {
+	refuse := func(name string, want error, text string, wantDraws int, setup func() func()) {
 		t.Helper()
 		t.Run("card/"+name, func(t *testing.T) {
 			undo := setup()
 			before, rows := p.state(t), p.cardRows(t)
+			beforeDraws := draws
 			err := p.run()
 			after, afterRows := p.state(t), p.cardRows(t)
 			undo()
 			if !errors.Is(err, want) || !strings.Contains(fmt.Sprint(err), text) || after != before || afterRows != rows {
 				t.Fatalf("%s: %v, want %v with the commit, link and V3 rows unchanged", name, err, want)
 			}
+			if delta := draws - beforeDraws; delta != wantDraws {
+				t.Fatalf("refusal drew randomness %d times, want %d", delta, wantDraws)
+			}
 		})
 	}
 	nothing := func() func() { return func() {} }
-	refuse("too-large", errOperatorFinishCard, "at most 131072", func() func() {
+	refuse("too-large", errOperatorFinishCard, "at most 131072", 0, func() func() {
 		// Each of the body's capped sections fills with bytes JSON spells as six: the 60,000-byte
 		// body passes V9 and its canonical request exceeds MaxVerbRequestBytes (V10).
 		saved, calls := p.report.Writes.Written, p.report.CallsByTool
@@ -106,24 +110,24 @@
 			return func() { f.env.terminal.random = saved }
 		}
 	}
-	refuse("entropy-id", errOperatorFinishCard, "no randomness", entropy(1))
-	refuse("entropy-challenge", errOperatorFinishCard, "no randomness", entropy(2))
-	refuse("entropy-absent", errOperatorFinishCard, "no randomness", entropy(0))
-	refuse("busy-store", errOperatorFinishCard, "writer", func() func() {
+	refuse("entropy-id", errOperatorFinishCard, "no randomness", 0, entropy(1))
+	refuse("entropy-challenge", errOperatorFinishCard, "no randomness", 1, entropy(2))
+	refuse("entropy-absent", errOperatorFinishCard, "no randomness", 0, entropy(0))
+	refuse("busy-store", errOperatorFinishCard, "writer", 2, func() func() {
 		held, err := store.OpenCredentials(f.creds)
 		if err != nil {
 			t.Fatal(err)
 		}
 		return func() { _ = held.Close() }
 	})
-	refuse("episode-busy", store.ErrOperatorConflict, "", func() func() {
+	refuse("episode-busy", store.ErrOperatorConflict, "", 0, func() func() {
 		held, err := store.OpenOperatorEpisodeLock(f.creds, row.Episode)
 		if err != nil {
 			t.Fatalf("could not hold the episode turn: %v", err)
 		}
 		return func() { _ = held.Close() }
 	})
-	refuse("episode-lock-unsafe", store.ErrOperatorConflict, "unsafe episode lock", func() func() {
+	refuse("episode-lock-unsafe", store.ErrOperatorConflict, "unsafe episode lock", 0, func() func() {
 		path := store.OperatorEpisodeLockPath(f.creds, row.Episode)
 		if err := os.Chmod(path, 0644); err != nil {
 			t.Fatal(err)
@@ -134,31 +138,31 @@
 			}
 		}
 	})
-	refuse("manifest-remote", approval.ErrNotVerified, "", func() func() {
+	refuse("manifest-remote", approval.ErrNotVerified, "", 0, func() func() {
 		saved := f.c.FinishRemotes
 		f.c.FinishRemotes = nil
 		return func() { f.c.FinishRemotes = saved }
 	})
-	refuse("github-tools", operatorGitHubAuth(2), "", func() func() {
+	refuse("github-tools", operatorGitHubAuth(2), "", 0, func() func() {
 		gh := filepath.Join(f.c.ToolDirs[0], "gh")
 		saved := f.c.Executables[gh]
 		delete(f.c.Executables, gh)
 		return func() { f.c.Executables[gh] = saved }
 	})
-	refuse("forged-approver", approval.ErrNotVerified, "", func() func() {
+	refuse("forged-approver", approval.ErrNotVerified, "", 0, func() func() {
 		p.exec(t, "UPDATE operator_actions SET approved_by='ssh:forged' WHERE id=?", row.ID)
 		return func() { p.exec(t, "UPDATE operator_actions SET approved_by=? WHERE id=?", row.ApprovedBy, row.ID) }
 	})
 	// Never take a live runner's action: here the claim's own process holds the live heartbeat.
-	refuse("live-claim-owner", store.ErrOperatorRunner, "", func() func() {
+	refuse("live-claim-owner", store.ErrOperatorRunner, "", 2, func() func() {
 		p.exec(t, "UPDATE operator_runner_state SET owner=?", claimOwner)
 		return func() { p.exec(t, "UPDATE operator_runner_state SET owner=?", f.h.Owner.Nonce) }
 	})
-	refuse("replaced-runner", store.ErrOperatorRunner, "", func() func() {
+	refuse("replaced-runner", store.ErrOperatorRunner, "", 2, func() func() {
 		p.exec(t, "UPDATE operator_runner_state SET owner='replaced'")
 		return func() { p.exec(t, "UPDATE operator_runner_state SET owner=?", f.h.Owner.Nonce) }
 	})
-	refuse("heartbeat-unreadable", store.ErrOperatorRunner, "", func() func() {
+	refuse("heartbeat-unreadable", store.ErrOperatorRunner, "", 2, func() func() {
 		var seen int64
 		if err := f.worktreeStartRig.db.QueryRowContext(ctx, "SELECT seen_at FROM operator_runner_state").Scan(&seen); err != nil {
 			t.Fatal(err)
@@ -166,7 +170,7 @@
 		p.exec(t, "UPDATE operator_runner_state SET seen_at='unreadable'")
 		return func() { p.exec(t, "UPDATE operator_runner_state SET seen_at=?", seen) }
 	})
-	refuse("github-auth", operatorGitHubAuth(3), "", func() func() {
+	refuse("github-auth", operatorGitHubAuth(3), "", 0, func() func() {
 		gh := filepath.Join(f.c.ToolDirs[0], "gh")
 		saved := readStartFixtureFile(t, gh)
 		writeFinishTestTool(t, &f.c, f.c.ToolDirs[0], "gh", "exit 7\n")
@@ -175,26 +179,26 @@
 			f.c.Executables[gh] = serviceFileHash(gh)
 		}
 	})
-	refuse("start-missing", errOperatorFinishUncertain, "", func() func() {
+	refuse("start-missing", errOperatorFinishUncertain, "", 0, func() func() {
 		p.exec(t, "DELETE FROM episode_starts WHERE episode=?", row.Episode)
 		return func() {
 			p.exec(t, "INSERT INTO episode_starts(episode,start_json) VALUES (?,?)", row.Episode, string(p.startWire))
 		}
 	})
-	refuse("commit-receipt-bad", errOperatorFinishUncertain, "", func() func() {
+	refuse("commit-receipt-bad", errOperatorFinishUncertain, "", 0, func() func() {
 		bad, _ := json.Marshal(store.OperatorFinishLocalCommit{State: store.OperatorLocalCommitDone, SHA: "HEAD"})
 		p.exec(t, "UPDATE operator_action_steps SET receipt=? WHERE action_id=? AND kind='commit'", bad, row.ID)
 		return func() {
 			p.exec(t, "UPDATE operator_action_steps SET receipt=? WHERE action_id=? AND kind='commit'", original, row.ID)
 		}
 	})
-	refuse("start-changed", errOperatorFinishUncertain, "", func() func() {
+	refuse("start-changed", errOperatorFinishUncertain, "", 0, func() func() {
 		changed := *p.start
 		changed.Base.Branch = "elsewhere"
 		p.setStart(t, &changed)
 		return func() { p.setStart(t, p.start) }
 	})
-	refuse("journal-renamed", errOperatorFinishJournalBody, "", func() func() {
+	refuse("journal-renamed", errOperatorFinishJournalBody, "", 0, func() func() {
 		renamed, _ := json.Marshal(store.OperatorFinishCheck{Name: "renamed", Result: j.Checks[0].Result, Ref: j.Checks[0].Ref, Entry: j.Checks[0].Entry})
 		passed, _ := json.Marshal(j.Checks[0])
 		p.exec(t, "UPDATE operator_action_steps SET receipt=? WHERE action_id=? AND kind='checks'", renamed, row.ID)
@@ -202,24 +206,19 @@
 			p.exec(t, "UPDATE operator_action_steps SET receipt=? WHERE action_id=? AND kind='checks'", passed, row.ID)
 		}
 	})
-	refuse("report-unreadable", errOperatorFinishEligibility, "", func() func() {
+	refuse("report-unreadable", errOperatorFinishEligibility, "", 0, func() func() {
 		*p.malformed = true
 		return func() { *p.malformed = false }
 	})
-	refuse("report-episode", errOperatorFinishEligibility, "", func() func() {
+	refuse("report-episode", errOperatorFinishEligibility, "", 0, func() func() {
 		p.report.Episode = "other"
 		return func() { p.report.Episode = row.Episode }
 	})
-	refuse("body-scrub", errOperatorFinishCard, "bearer credential shape", func() func() {
+	refuse("body-scrub", errOperatorFinishCard, "bearer credential shape", 0, func() func() {
 		saved := p.report.Writes.Written
 		p.report.Writes.Written = append(slices.Clone(saved), daemon.ReportWrite{Path: "bearer fixture", Op: "write", Count: 1})
 		return func() { p.report.Writes.Written = saved }
 	})
-	// busy-store, live-claim-owner, replaced-runner and heartbeat-unreadable refuse after the
-	// freeze (2 draws each) and entropy-challenge after one draw; none was ever stored.
-	if draws != 9 {
-		t.Fatalf("refusals drew randomness %d times, want 9", draws)
-	}
 	// S10c (judge-453 m3-link-err): only the link fails, because a concurrent writer moved the
 	// action while the card was frozen. The put must not run: the V3 table, the action and the
 	// commit are unchanged, so no unlinked standalone card exists.
@@ -296,7 +295,8 @@
 		return got
 	}
 	insertV3(competitor, row.Episode, f.now, f.now+600)
-	if err := p.run(); !errors.Is(err, errOperatorFinishCard) || !errors.Is(err, store.ErrVerbRequestCompetitor) || outcome(competitor) != "pending" || draws != 11 {
+	issuedDraws := draws + 2
+	if err := p.run(); !errors.Is(err, errOperatorFinishCard) || !errors.Is(err, store.ErrVerbRequestCompetitor) || outcome(competitor) != "pending" || draws != issuedDraws {
 		t.Fatalf("first issuance beside a pending request: %v, competitor %s, draws %d", err, outcome(competitor), draws)
 	}
 	p.exec(t, "DELETE FROM verb_requests WHERE request_id=?", competitor)
@@ -317,7 +317,7 @@
 	cas.Generation++
 	frozen, cardErr := f.db.OperatorFinishCard(ctx, cas)
 	if err != nil || cardErr != nil || awaiting.State != "awaiting-pr-confirmation" || awaiting.V3ID != frozen.Request ||
-		awaiting.Generation != row.Generation+1 || awaiting.Owner != row.Owner || frozen.SHA != j.Commit.SHA || draws != 11 {
+		awaiting.Generation != row.Generation+1 || awaiting.Owner != row.Owner || frozen.SHA != j.Commit.SHA || draws != issuedDraws {
 		t.Fatalf("V3 cap lost the awaiting record: %+v %+v %v %v draws=%d", awaiting, frozen, err, cardErr, draws)
 	}
 	if _, ok, err := f.db.VerbRequest(ctx, frozen.Request); ok || err != nil {
@@ -342,7 +342,7 @@
 	}
 	v3, ok, err := f.db.VerbRequest(ctx, frozen.Request)
 	if err != nil || !ok || !slices.Equal(v3.Request, frozen.Bytes) || v3.Digest != frozen.Digest || v3.Challenge != frozen.Challenge ||
-		v3.CreatedAt != frozen.CreatedAt || v3.ExpiresAt != frozen.ExpiresAt || v3.EpisodeID != row.Episode || draws != 11 {
+		v3.CreatedAt != frozen.CreatedAt || v3.ExpiresAt != frozen.ExpiresAt || v3.EpisodeID != row.Episode || draws != issuedDraws {
 		t.Fatalf("re-put is not the frozen card: %+v %v %v draws=%d", v3, ok, err, draws)
 	}
 
@@ -433,7 +433,7 @@
 			t.Fatalf("finish-status lost the issued card: rc=%d %q %q (QUICKSTART %q)", rc, &out, &errOut, example)
 		}
 	})
-	refuse("replay", store.ErrOperatorMissing, "", nothing)
+	refuse("replay", store.ErrOperatorMissing, "", 0, nothing)
 	// judge-453 B1 window 2 and the put's own clock: a new process re-puts the absent row from the
 	// frozen card at its current time, so a competitor that has since expired is superseded.
 	t.Run("card/restart-expired-competitor", func(t *testing.T) {
@@ -451,7 +451,7 @@
 			t.Fatalf("re-put after restart: %+v %v %v, expired competitor %s", again, ok, err, outcome("vr-000000000000c0df"))
 		}
 	})
-	refuse("live-owner-not-stolen", store.ErrOperatorRunner, "", func() func() {
+	refuse("live-owner-not-stolen", store.ErrOperatorRunner, "", 0, func() func() {
 		p.exec(t, "DELETE FROM verb_requests WHERE request_id=?", frozen.Request)
 		p.exec(t, "UPDATE operator_runner_state SET owner=?", claimOwner)
 		return func() {
@@ -460,7 +460,7 @@
 			p.exec(t, insertRow, v3.RequestID, v3.Request, v3.Digest, v3.Challenge, v3.EpisodeID, v3.CreatedAt, v3.ExpiresAt)
 		}
 	})
-	refuse("receipt-forged", store.ErrOperatorConflict, "", func() func() {
+	refuse("receipt-forged", store.ErrOperatorConflict, "", 0, func() func() {
 		p.exec(t, "DELETE FROM verb_requests WHERE request_id=?", frozen.Request)
 		other := frozen
 		other.Request = "vr-00000000000000ff"
@@ -489,7 +489,7 @@
 			t.Fatalf("absent row: %v", err)
 		}
 		again, ok, err := f.db.VerbRequest(ctx, frozen.Request)
-		if err != nil || !ok || !slices.Equal(again.Request, v3.Request) || again.Challenge != v3.Challenge || again.ExpiresAt != v3.ExpiresAt || draws != 11 {
+		if err != nil || !ok || !slices.Equal(again.Request, v3.Request) || again.Challenge != v3.Challenge || again.ExpiresAt != v3.ExpiresAt || draws != issuedDraws {
 			t.Fatalf("absent row was not re-put from the frozen card: %+v %v %v", again, ok, err)
 		}
 	})
--- a/cmd/ailang-worldd/operator_finish_push_test.go
+++ b/cmd/ailang-worldd/operator_finish_push_test.go
@@ -410,7 +410,7 @@
 		p.exec(t, "UPDATE operator_action_steps SET phase='reserved', version=1, receipt=NULL WHERE kind='push'")
 		presetGit(t, repo, "--git-dir="+p.bare, "update-ref", "-d", "refs/heads/"+branch)
 	})
-	t.Run("push/once", func(t *testing.T) {
+	finishFixtureRow(t, "push/once", func(t *testing.T) {
 		defer fresh()()
 		before := p.state(t)
 		seedStartFixtureFile(t, witness+".enabled", nil)
--- a/cmd/ailang-worldd/operator_finish_readback_test.go
+++ b/cmd/ailang-worldd/operator_finish_readback_test.go
@@ -254,7 +254,7 @@
 	})
 
 	// The last second of the card: the approval is 589 s old and the reservation lands, once.
-	t.Run("readback/reserved", func(t *testing.T) {
+	finishFixtureRow(t, "readback/reserved", func(t *testing.T) {
 		defer at(card.ExpiresAt - 1)()
 		before := p.state(t)
 		if err := p.run(); err != nil {
--- a/cmd/ailang-worldd/operator_finish_record_test.go
+++ b/cmd/ailang-worldd/operator_finish_record_test.go
@@ -100,7 +100,7 @@
 		})
 	}
 	p.recordGuards(t, row, card, j, scopeExpiresAt, input, snapshot, log)
-	t.Run("lost-reply-once", func(t *testing.T) {
+	finishFixtureRow(t, "lost-reply-once", func(t *testing.T) {
 		*p.recordGate = func(*http.Request) (bool, bool) { return true, true }
 		priorPosts := *p.recordPosts
 		remote, writes, push := refs(), log("writes"), pushes()
--- a/cmd/ailang-worldd/operator_finish_remote_test.go
+++ b/cmd/ailang-worldd/operator_finish_remote_test.go
@@ -303,7 +303,7 @@
 		return f.env.finishRemote(ctx, f.c, stale, f.src)
 	})
 
-	t.Run("pr/label-lost-reply", func(t *testing.T) {
+	finishFixtureRow(t, "pr/label-lost-reply", func(t *testing.T) {
 		if err := turn(); !errors.Is(err, errOperatorFinishLabelUncertain) || log("writes") != "label create\n" {
 			t.Fatalf("lost label reply dispatched once: %v %q", err, log("writes"))
 		}
@@ -390,7 +390,7 @@
 		deleteFile("writes")
 		save("writes", writes)
 	})
-	t.Run("pr/lost-reply", func(t *testing.T) {
+	finishFixtureRow(t, "pr/lost-reply", func(t *testing.T) {
 		writes, remote, push := log("writes")+"pr create\n", refs(), pushes()
 		if err := turn(); !errors.Is(err, errOperatorFinishPRUncertain) || log("writes") != writes ||
 			log("draft") != map[bool]string{true: "true\n", false: "false\n"}[scope.Draft] {
@@ -428,7 +428,7 @@
 			return f.env.finishRemote(ctx, f.c, f.h, f.src)
 		})
 	})
-	t.Run("pr/record-observed", func(t *testing.T) {
+	finishFixtureRow(t, "pr/record-observed", func(t *testing.T) {
 		p.recordObserved(t, row, card, scope.ExpiresAt, turn, refs, pushes, log, snapshot)
 		status(t, "pull request "+url+"; finish recorded", url)
 	})
--- a/cmd/ailang-worldd/operator_finish_route_test.go
+++ b/cmd/ailang-worldd/operator_finish_route_test.go
@@ -278,6 +278,20 @@
 	capture                       *bool
 	recordGate                    *func(*http.Request) (bool, bool)
 	recordPosts                   *int
+}
+
+// These rows also create the durable fixtures used by later rows. Go can
+// filter the named assertion while still requiring its setup for the next turn.
+func finishFixtureRow(t *testing.T, name string, run func(*testing.T)) {
+	t.Helper()
+	ran := false
+	t.Run(name, func(t *testing.T) {
+		ran = true
+		run(t)
+	})
+	if !ran {
+		run(t)
+	}
 }
 
 func TestOperatorFinishRouteWorker(t *testing.T) {
````

### M2 — Complete successor finish

````diff M2
--- a/cmd/ailang-worldd/operator_finish_card.go
+++ b/cmd/ailang-worldd/operator_finish_card.go
@@ -95,10 +95,6 @@
 	if err != nil {
 		return err
 	}
-	hasLabel, err := auth.prepare(ctx)
-	if err != nil {
-		return err
-	}
 	lock, err := store.OpenOperatorEpisodeLock(c.Credentials, row.Episode)
 	if errors.Is(err, syscall.EWOULDBLOCK) {
 		return operatorFinishBusy(row.ID)
@@ -112,6 +108,15 @@
 	if _, err := verifyOperatorFinishPrep(ctx, ro, a, min(src.clock(), row.ExpiresAt-1), cas, row.Owner); err != nil {
 		return err
 	}
+	if m.Successor != nil {
+		if err := e.verifyRetainedFinish(ctx, c, src, ro, row, m); err != nil {
+			return err
+		}
+	}
+	hasLabel, err := auth.prepare(ctx)
+	if err != nil {
+		return err
+	}
 	card, err := e.freezeFinishCard(ctx, c, ro, row, a, m, auth.Repo, hasLabel, src.clock())
 	if err != nil {
 		return err
--- a/cmd/ailang-worldd/operator_finish_chrome_test.go
+++ b/cmd/ailang-worldd/operator_finish_chrome_test.go
@@ -239,7 +239,7 @@
 		t.Fatalf("last second: %+v", s)
 	}
 	at(card.ExpiresAt)
-	expired := "Local commit " + card.SHA + " retained; PR confirmation " + card.Request + " expired before the push was admitted; the commit stays local and unpushed, and the World app does not offer a fresh finish review for a committed worktree yet"
+	expired := "Local commit " + card.SHA + " retained; PR confirmation " + card.Request + " expired before the push was admitted; the commit stays local and unpushed"
 	refreshed(false, expired)
 	if s := status(); s.ConfirmHref != "" || s.Reason != expired {
 		t.Fatalf("expired: %+v", s)
--- a/cmd/ailang-worldd/operator_finish_expiry_test.go
+++ b/cmd/ailang-worldd/operator_finish_expiry_test.go
@@ -43,7 +43,7 @@
 				awaiting.Owner, awaiting.Generation, row.ID)
 		}()
 		line := "local commit " + j.Commit.SHA + " retained; PR confirmation " + card.Request +
-			" expired before the push was admitted; the commit stays local and unpushed, and the World app does not offer a fresh finish review for a committed worktree yet"
+			" expired before the push was admitted; the commit stays local and unpushed"
 		status := func(when string) {
 			t.Helper()
 			if got := reason(); got != "L"+line[1:] {
--- a/cmd/ailang-worldd/operator_finish_local.go
+++ b/cmd/ailang-worldd/operator_finish_local.go
@@ -97,6 +97,12 @@
 	if err != nil {
 		return err
 	}
+	if m.Successor != nil {
+		if j.CommitPhase != "observed" || j.Commit.SHA != m.Successor.SHA {
+			return errOperatorFinishUncertain
+		}
+		return nil
+	}
 	if j.CommitPhase == "reserved" {
 		return w.reconcileCommit(j.CommitKey)
 	}
--- a/cmd/ailang-worldd/operator_finish_readback.go
+++ b/cmd/ailang-worldd/operator_finish_readback.go
@@ -126,6 +126,12 @@
 	if err != nil || strings.TrimSpace(subject) != r.Title {
 		return errOperatorFinishPreDispatch
 	}
+	if m.Successor != nil {
+		snapshot, _, err := g.snapshot(ctx, start)
+		if err != nil || len(snapshot.Paths) != 0 || snapshot.Config != m.Commit.Snapshot.Config {
+			return errOperatorFinishPreDispatch
+		}
+	}
 	if body != r.Body {
 		return errOperatorFinishPreDispatch
 	}
--- a/cmd/ailang-worldd/operator_finish_retained_test.go
+++ b/cmd/ailang-worldd/operator_finish_retained_test.go
@@ -0,0 +1,444 @@
+package main
+
+import (
+	"bytes"
+	"encoding/hex"
+	"errors"
+	"fmt"
+	"io"
+	"net/http"
+	"net/url"
+	"os"
+	"path/filepath"
+	"reflect"
+	"slices"
+	"strings"
+	"testing"
+
+	"github.com/sunholo-data/ailang-world/host/approval"
+	"github.com/sunholo-data/ailang-world/host/approval/approvaltest"
+	"github.com/sunholo-data/ailang-world/host/checkrun"
+	"github.com/sunholo-data/ailang-world/host/daemon"
+	"github.com/sunholo-data/ailang-world/host/hashref"
+	"github.com/sunholo-data/ailang-world/host/store"
+)
+
+func seedRetainedFinishHistory(t *testing.T, path string, rep daemon.EpisodeReport, check store.StartCheck, head string) []byte {
+	t.Helper()
+	ctx := activationTestContext(t)
+	raw := recordFixtureJSON(t, finishOutcome(rep, check, checkrun.Result{}, true))
+	canonical, _, err := parseTaskOutcome(raw)
+	if err != nil {
+		t.Fatal(err)
+	}
+	wire := makeOneObjectCommit(taskOutcomeObject(canonical), 2, 1, head, head, head, taskOutcomeWrittenBy)
+	parse := func(s string) hashref.HashRef {
+		t.Helper()
+		h, err := hashref.Parse(s)
+		if err != nil {
+			t.Fatal(err)
+		}
+		return h
+	}
+	w, err := store.Open(path)
+	if err != nil {
+		t.Fatal(err)
+	}
+	defer w.Close()
+	prior := store.World{Ref: parse(wire.ObservedHead), Revision: 1, StateRoot: parse(wire.ObservedHead), LogHead: parse(wire.Entry.Header.PrevEntryHash)}
+	if err := w.PutWorld(ctx, prior); err != nil {
+		t.Fatal(err)
+	}
+	if err := w.SelectHead(ctx, prior.Ref); err != nil {
+		t.Fatal(err)
+	}
+	o, next, hdr := wire.Objects[0], wire.NextWorld, wire.Entry.Header
+	obj := store.Object{Hash: parse(o.Hash), InterfaceHash: parse(o.InterfaceHash), SemanticID: o.SemanticID, Provenance: o.Provenance, Payload: o.Payload}
+	if err := w.Commit(ctx, store.Commit{ObservedHead: prior.Ref, Objects: []store.Object{obj},
+		NextWorld: store.World{Ref: parse(next.Ref), Revision: next.Revision, StateRoot: parse(next.StateRoot), LogHead: parse(next.LogHead)},
+		Entry: store.LogEntry{EntryHash: parse(wire.Entry.EntryHash), TransitionRef: parse(wire.Entry.TransitionRef),
+			Header: store.LogHeader{EntryIndex: hdr.EntryIndex, SemanticsEpoch: hdr.SemanticsEpoch, TransitionFn: parse(hdr.TransitionFn),
+				Interpreter: parse(hdr.Interpreter), PrevEntryHash: parse(hdr.PrevEntryHash), WrittenBy: hdr.WrittenBy}}}); err != nil {
+		t.Fatal(err)
+	}
+	return recordFixtureJSON(t, wire)
+}
+
+func TestOperatorFinishRetainedWalkthrough(t *testing.T) {
+	x := newFinishRouteWithHistory(t, true)
+	f, ctx, start, request := x.f, x.ctx, x.start, x.request
+	var draws byte
+	f.env.terminal.random = func(out []byte) error {
+		draws++
+		for i := range out {
+			out[i] = draws
+		}
+		return nil
+	}
+	key := approvaltest.NewSigner(73)
+	seedApprover(t, f.creds, "retained-operator", key.PublicKey(), f.now-1)
+	read := func(id string) store.OperatorActionRow {
+		t.Helper()
+		row, err := f.db.OperatorAction(ctx, id, f.now)
+		if err != nil {
+			t.Fatal(err)
+		}
+		return row
+	}
+	type testStatus struct {
+		ID, Href, StatusHref, State, ConfirmHref, Reason, LocalCommit string
+		Checks                                                        []struct{ Name, Result string }
+	}
+	review := func(command, headline string) ([]string, int64) {
+		t.Helper()
+		var out struct {
+			Outcome, Text       string
+			Argv                []string
+			CatalogueGeneration int64
+		}
+		request("GET", "/surface/verb.json?q="+url.QueryEscape(command), nil, &out)
+		if out.Outcome != "review" || !strings.HasPrefix(out.Text, headline) {
+			t.Fatalf("review: %+v", out)
+		}
+		return out.Argv, out.CatalogueGeneration
+	}
+	submit := func(payload map[string]any) testStatus {
+		t.Helper()
+		var out testStatus
+		request("POST", "/surface/operator-actions", payload, &out)
+		return out
+	}
+	prepare := func(status testStatus) {
+		t.Helper()
+		row := read(status.ID)
+		if row.State != "requested" || row.V3ID != "" || row.ApprovedBy != "" {
+			t.Fatalf("action was not inert: %s v3=%q", row.State, row.V3ID)
+		}
+		*x.activeID, *x.statusHref = row.ID, status.StatusHref
+		msg, err := approval.OperatorActionMessage([32]byte(row.Digest), [32]byte(row.Challenge), row.ExpiresAt)
+		if err != nil {
+			t.Fatal(err)
+		}
+		request("POST", status.Href+"/confirm", map[string]any{"v": 1, "digest": hex.EncodeToString(row.Digest), "sshsig": string(key.Sign(approval.OperatorActionNamespace, msg))}, nil)
+	}
+	turn := func() error {
+		bound, stop := f.env.operatorContext(activationTestBudget)
+		defer stop()
+		return f.env.consumeFinish(bound, f.c, f.h, f.src)
+	}
+	advance := func() {
+		t.Helper()
+		if err := turn(); err != nil {
+			t.Fatal(err)
+		}
+	}
+	card := func(action store.OperatorActionRow) store.OperatorFinishCard {
+		t.Helper()
+		card, err := f.db.OperatorFinishCard(ctx, operatorPreparationCAS(action))
+		if err != nil {
+			t.Fatal(err)
+		}
+		return card
+	}
+	journal := func(action store.OperatorActionRow) store.OperatorFinishJournal {
+		t.Helper()
+		j, err := f.db.ReadOperatorFinishJournal(ctx, operatorPreparationCAS(action))
+		if err != nil {
+			t.Fatal(err)
+		}
+		return j
+	}
+	git := func(args ...string) string { return presetGit(t, x.repo, append([]string{"-C", f.path()}, args...)...) }
+	admin := git("rev-parse", "--absolute-git-dir")
+	probe := finishRechecks{f: f, start: start, bare: x.bare, trace: x.trace, effectTrace: x.effectTrace, checks: x.checks, outcomes: x.outcomes}
+	snapshot := func(status testStatus) [6]string {
+		t.Helper()
+		refs := presetGit(t, x.repo, "--git-dir="+x.bare, "for-each-ref", "--format=%(refname) %(objectname)")
+		filePaths := []string{filepath.Join(f.path(), ".git"), filepath.Join(admin, "HEAD"),
+			filepath.Join(admin, "index"), filepath.Join(admin, "gitdir"), filepath.Join(admin, "commondir"), filepath.Join(f.home, "gh-call-log"),
+			filepath.Join(f.path(), "extra-change"), filepath.Join(f.path(), x.filename), filepath.Join(admin, "logs", "HEAD"),
+			filepath.Join(x.repo.repo, ".git", "config")}
+		files := make([]string, len(filePaths))
+		for i, path := range filePaths {
+			data, err := os.ReadFile(path)
+			switch {
+			case err == nil:
+				files[i] = fmt.Sprintf("%d:%s", bytes.Count(data, []byte{'\n'}), serviceHash(data))
+			case errors.Is(err, os.ErrNotExist):
+				files[i] = "absent"
+			default:
+				t.Fatal(err)
+			}
+		}
+		state := probe.state(t)
+		db := finishRecordFixtureFiles(t, f.creds, f.c.World)
+		return [6]string{strings.Join(state[:], "|"), probe.cardRows(t), strings.Join(files, " ") + git("rev-parse", "HEAD"), refs,
+			request("GET", status.StatusHref, nil, nil), hex.EncodeToString(db[:])}
+	}
+	command := "episode finish " + start.Episode + " --preset " + start.Preset.Name + " --confirm-on-surface"
+	payload := func(cmd, headline, operation string) map[string]any {
+		argv, generation := review(cmd, headline)
+		return map[string]any{"argv": argv, "operationId": operation, "catalogueGeneration": generation, "task": ""}
+	}
+	priorPayload := payload(command, "Prepare local commit", strings.Repeat("3", 32))
+	priorStatus := submit(priorPayload)
+	prepare(priorStatus)
+	advance()
+	// The real MCP workspace-exec adds its invocation to the report after
+	// the original signed review. The World outcome above retains its original bytes.
+	x.rep.TotalCalls++
+	x.rep.CallsByTool = map[string]int{"workspace-exec": 1}
+	advance()
+	oldCard := card(read(priorStatus.ID))
+	localEffects := serviceFileHash(x.effectTrace)
+	f.now = oldCard.ExpiresAt
+	if f.now >= f.self.ExpiresAt {
+		t.Fatalf("fixture session expired with card %d >= %d", f.now, f.self.ExpiresAt)
+	}
+	advance()
+	prior := read(priorStatus.ID)
+	kept := journal(prior)
+	if prior.State != "expired" || len(kept.Checks) != 1 || !finishWorldEvidence(ctx, f.c.World, kept.Checks[0]) || git("rev-parse", "HEAD") != oldCard.SHA {
+		t.Fatalf("retained World and Git evidence missing: %s %+v", prior.State, kept)
+	}
+	refresh := func() {
+		t.Helper()
+		f.h.Catalogue = f.env.readOperatorCatalogue(f.c, f.src)
+		if err := f.env.touchRunner(f.c, &f.h); err != nil {
+			t.Fatal(err)
+		}
+	}
+	ro := f.db
+	in, err := f.env.finishInputs(ctx, f.c, f.src, ro, start.Episode, nil)
+	if err != nil {
+		t.Fatal(err)
+	}
+	ref, source, evidence, err := ro.OperatorFinishRetained(ctx, start.Episode)
+	if err != nil {
+		t.Fatal(err)
+	}
+	refuse := func(name string, want error, test func() error) {
+		t.Helper()
+		t.Run(name, func(t *testing.T) {
+			before := snapshot(priorStatus)
+			if err := test(); !errors.Is(err, want) || snapshot(priorStatus) != before {
+				t.Fatalf("retained review refusal changed state: %v, want %v", err, want)
+			}
+		})
+	}
+	t.Run("post-check-report", func(t *testing.T) {
+		_, previous, _, err := finishManifestForRow(f.c, source)
+		if err != nil || previous.Report == in.manifest.Report {
+			t.Fatalf("the post-check report must differ from the predecessor's review: %v", err)
+		}
+		before := snapshot(priorStatus)
+		reviewed, err := in.retainedReview(ctx, f.c, ref, source, evidence)
+		if err != nil || reviewed.Report != in.manifest.Report || snapshot(priorStatus) != before {
+			t.Fatalf("fresh review did not sign the current report with retained checks: %v", err)
+		}
+	})
+	t.Run("dirty-worktree", func(t *testing.T) {
+		path := filepath.Join(f.path(), "extra-change")
+		seedStartFixtureFile(t, path, []byte("unreviewed\n"))
+		defer os.Remove(path)
+		before := snapshot(priorStatus)
+		_, err := in.retainedReview(ctx, f.c, ref, source, evidence)
+		after := snapshot(priorStatus)
+		if !errors.Is(err, errOperatorFinishFence) || after != before {
+			for n := range after {
+				if after[n] != before[n] {
+					t.Logf("changed snapshot field %d", n)
+				}
+			}
+			t.Fatalf("dirty worktree refusal changed state: %v", err)
+		}
+	})
+	t.Run("head", func(t *testing.T) {
+		_, m, _, err := finishManifestForRow(f.c, source)
+		if err != nil {
+			t.Fatal(err)
+		}
+		g := in.git
+		g.bin = x.repo.git
+		name, email, _ := strings.Cut(m.Commit.Committer, " <")
+		env := []string{"GIT_AUTHOR_NAME=" + start.Agent + " via AILANG World", "GIT_AUTHOR_EMAIL=ailang-world@invalid",
+			"GIT_COMMITTER_NAME=" + name, "GIT_COMMITTER_EMAIL=" + strings.TrimSuffix(email, ">"),
+			"GIT_AUTHOR_DATE=2002-01-02T03:04:05Z", "GIT_COMMITTER_DATE=2002-01-02T03:04:05Z"}
+		tree := strings.TrimPrefix(evidence.CommitKey.Identity, source.ID+":")
+		raw, err := g.git(ctx, strings.NewReader(m.Commit.Message), env,
+			"-c", "user.name=Fixture", "-c", "user.email=fixture@invalid", "commit-tree", tree, "-p", m.Commit.Snapshot.Head, "-F", "-")
+		other := strings.TrimSpace(raw)
+		if err != nil || other == ref.SHA {
+			t.Fatalf("wanted another matching commit identity: %q %v", other, err)
+		}
+		git("update-ref", m.Commit.Snapshot.Branch, other, ref.SHA)
+		defer git("update-ref", m.Commit.Snapshot.Branch, ref.SHA, other)
+		if got, err := in.git.inspectCommit(ctx, m.Commit, tree, start.Agent); err != nil || got != other {
+			t.Fatalf("the alternate commit must otherwise pass inspection: %q %v", got, err)
+		}
+		before := snapshot(priorStatus)
+		_, err = in.retainedReview(ctx, f.c, ref, source, evidence)
+		if !errors.Is(err, errOperatorFinishFence) || snapshot(priorStatus) != before {
+			t.Fatalf("HEAD refusal changed state: %v", err)
+		}
+	})
+	refuse("check-digest", errOperatorFinishReview, func() error {
+		changed := in
+		changed.manifest.Checks = slices.Clone(in.manifest.Checks)
+		changed.manifest.Checks[0].Exec += "-different"
+		_, err := changed.retainedReview(ctx, f.c, ref, source, evidence)
+		return err
+	})
+	refuse("world-entry", errOperatorFinishJournalBody, func() error {
+		j := evidence
+		j.Checks = slices.Clone(j.Checks)
+		j.Checks[0].Entry++
+		_, err := in.retainedReview(ctx, f.c, ref, source, j)
+		return err
+	})
+	refresh()
+	doc := string(readStartFixtureFile(t, "../../docs/QUICKSTART.md"))
+	_, example, found := strings.Cut(doc, "<!-- operator-finish-successor-fixture -->\n```text\n")
+	example, _, closed := strings.Cut(example, "\n```")
+	lines := strings.Split(strings.NewReplacer("EPISODE", start.Episode, "PRESET", start.Preset.Name, "COMMIT-SHA", oldCard.SHA,
+		"CHECK-NAME", kept.Checks[0].Name, "OLD-REQUEST-ID", oldCard.Request).Replace(example), "\n")
+	if !found || !closed || len(lines) != 9 || lines[0] != store.OperatorFinishRetryRemedy {
+		t.Fatalf("the successor walkthrough has unexpected lines: %q", example)
+	}
+	var out, errOut syncBuffer
+	if rc := runServiceRunner([]string{"finish-status", prior.ID}, &out, &errOut, f.env); rc != exitOK ||
+		!strings.Contains(out.String(), lines[0]+"\n") || !strings.Contains(request("GET", priorStatus.Href, nil, nil), lines[0]) {
+		t.Fatalf("successor remedy missing from CLI or card: %d %q %q", rc, &out, &errOut)
+	}
+	nextPayload := payload(lines[1], lines[2], strings.Repeat("5", 32))
+	nextStatus := submit(nextPayload)
+	if !strings.Contains(request("GET", nextStatus.Href, nil, nil), lines[3]) {
+		t.Fatalf("unexpected action approval step: %q", lines[3])
+	}
+	prepare(nextStatus)
+	advance()
+	claimed := read(nextStatus.ID)
+	if claimed.ID == prior.ID || claimed.State != "claimed" || claimed.V3ID != "" || reflect.DeepEqual(claimed.Artifact, prior.Artifact) ||
+		reflect.DeepEqual(claimed.Challenge, prior.Challenge) || journal(claimed).Commit != kept.Commit {
+		t.Fatalf("successor claim did not carry only the local checkpoint: %+v", claimed)
+	}
+	t.Run("carried-receipt", func(t *testing.T) {
+		const update = "UPDATE operator_action_steps SET receipt=? WHERE action_id=? AND kind='checks'"
+		mutated := kept.Checks[0]
+		mutated.Entry++
+		f.exec(t, update, recordFixtureJSON(t, mutated), claimed.ID)
+		defer f.exec(t, update, recordFixtureJSON(t, kept.Checks[0]), claimed.ID)
+		before := snapshot(nextStatus)
+		if err := turn(); !errors.Is(err, errOperatorFinishJournalBody) || snapshot(nextStatus) != before {
+			t.Fatalf("changed carry checkpoint issued a card or wrote evidence: %v", err)
+		}
+	})
+	t.Run("duplicate-operation", func(t *testing.T) {
+		before := snapshot(nextStatus)
+		if got := submit(nextPayload); got.ID != nextStatus.ID || got.StatusHref != nextStatus.StatusHref ||
+			submit(priorPayload).ID != priorStatus.ID || snapshot(nextStatus) != before {
+			t.Fatal("duplicate operation changed either action's durable identity or evidence")
+		}
+	})
+	t.Run("old-card", func(t *testing.T) {
+		// Isolate the linkage from clock/outcome checks while the old V3 row is
+		// still pending and before the fresh card supersedes it.
+		now := f.now
+		f.now = oldCard.ExpiresAt - 1
+		defer func() { f.now = now }()
+		before := snapshot(nextStatus)
+		assertStaleFinishCard(t, x, key, oldCard, lines[7], "belongs to a World app finish that no longer awaits it")
+		if snapshot(nextStatus) != before || journal(read(nextStatus.ID)).Push != "" || !reflect.DeepEqual(read(prior.ID), prior) {
+			t.Fatal("old card affected successor or predecessor authorization")
+		}
+	})
+	advance()
+	next := read(nextStatus.ID)
+	fresh := card(next)
+	j := journal(next)
+	requestLine := strings.ReplaceAll(lines[6], "NEW-REQUEST-ID", fresh.Request)
+	request("GET", nextStatus.StatusHref, nil, &nextStatus)
+	if next.State != "awaiting-pr-confirmation" || next.V3ID != fresh.Request || fresh.Request == oldCard.Request ||
+		fresh.Challenge == oldCard.Challenge || fresh.SHA != oldCard.SHA || j.Commit != kept.Commit || !reflect.DeepEqual(j.Checks, kept.Checks) ||
+		j.Push != "" || *x.checks != 1 || *x.outcomes != 1 || git("rev-list", "--count", start.Base.SHA+"..HEAD") != "1" ||
+		serviceFileHash(x.effectTrace) != localEffects || nextStatus.ConfirmHref != requestLine || len(nextStatus.Checks) != 1 || nextStatus.Checks[0].Name != kept.Checks[0].Name ||
+		nextStatus.Checks[0].Result != kept.Checks[0].Result || !reflect.DeepEqual(read(prior.ID), prior) {
+		t.Fatalf("successor changed local work or reused authority: %s, %+v", next.State, nextStatus)
+	}
+	out, errOut = syncBuffer{}, syncBuffer{}
+	argv := strings.Fields(strings.ReplaceAll(lines[4], "NEW-ACTION-ID", next.ID))
+	refusal, validRefusal := strings.CutPrefix(lines[8], "Conflict: ")
+	if !validRefusal {
+		t.Fatalf("printed refusal has no Conflict class: %q", lines[8])
+	}
+	if len(argv) < 4 || runServiceRunner(argv[3:], &out, &errOut, f.env) != exitOK || !strings.Contains(out.String(), "\n"+lines[5]+"\n") {
+		t.Fatalf("printed retained check was not displayed: %q %q", &out, &errOut)
+	}
+	request("GET", requestLine, nil, nil)
+	before := snapshot(nextStatus)
+	assertStaleFinishCard(t, x, key, oldCard, lines[7], refusal)
+	if snapshot(nextStatus) != before {
+		t.Fatal("the printed stale card attempt changed state")
+	}
+	t.Run("duplicate-delivery", func(t *testing.T) {
+		oldDraws, before, state := draws, snapshot(nextStatus), probe.state(t)
+		f.exec(t, "DELETE FROM verb_requests WHERE request_id=?", fresh.Request)
+		advance()
+		stored, found, err := f.db.VerbRequest(ctx, fresh.Request)
+		after, observed := snapshot(nextStatus), probe.state(t)
+		if err != nil || !found || !reflect.DeepEqual(stored, fresh.Row(start.Episode)) || draws != oldDraws ||
+			!slices.Equal(after[1:5], before[1:5]) || !slices.Equal(observed[1:], state[1:]) ||
+			!reflect.DeepEqual(card(read(next.ID)), fresh) || !reflect.DeepEqual(read(next.ID), next) {
+			t.Fatalf("restart did not deliver the one frozen successor card: %v", err)
+		}
+	})
+	t.Run("new-card-authorized", func(t *testing.T) {
+		probe.request, probe.objects = request, x.objects
+		probe.signVerb = func(msg []byte) []byte { return key.Sign(approval.VerbNamespace, msg) }
+		verb, _ := probe.confirmFinishCard(t, next, fresh)
+		f.now = fresh.CreatedAt + 20
+		t.Run("dirty-before-readback", func(t *testing.T) {
+			path := filepath.Join(f.path(), "extra-change")
+			seedStartFixtureFile(t, path, []byte("late unreviewed change\n"))
+			defer os.Remove(path)
+			before := snapshot(nextStatus)
+			if err := turn(); !errors.Is(err, errOperatorFinishPreDispatch) || snapshot(nextStatus) != before {
+				t.Fatalf("dirty successor crossed F6 or changed evidence: %v", err)
+			}
+		})
+		advance()
+		reserved := journal(read(next.ID))
+		if reserved.Push != fresh.Request+"@"+verb.DecisionRef || reserved.PushKey.Version != store.OperatorFinishPushAdmitted ||
+			journal(prior).Push != "" || !reflect.DeepEqual(read(prior.ID), prior) {
+			t.Fatalf("fresh approval did not bind only its own reservation: %+v", reserved)
+		}
+	})
+
+}
+
+func assertStaleFinishCard(t *testing.T, x *finishRoute, key *approvaltest.Signer, card store.OperatorFinishCard, path, reason string) {
+	t.Helper()
+	digest, _ := hex.DecodeString(card.Digest)
+	challenge, _ := hex.DecodeString(card.Challenge)
+	msg, err := approval.VerbMessage([32]byte(digest), [32]byte(challenge), card.ExpiresAt)
+	if err != nil {
+		t.Fatal(err)
+	}
+	raw := recordFixtureJSON(t, map[string]any{"v": 1, "digest": card.Digest, "sshsig": string(key.Sign(approval.VerbNamespace, msg))})
+	req, err := http.NewRequestWithContext(x.ctx, "POST", x.srv.URL+path, bytes.NewReader(raw))
+	if err != nil {
+		t.Fatal(err)
+	}
+	req.Header.Set("Origin", x.origin)
+	req.Header.Set("Content-Type", "application/json")
+	req.Header.Set("Sec-Fetch-Site", "same-origin")
+	res, err := x.srv.Client().Do(req)
+	if err != nil {
+		t.Fatal(err)
+	}
+	defer res.Body.Close()
+	body, err := io.ReadAll(res.Body)
+	if err != nil || res.StatusCode != http.StatusConflict || !strings.Contains(string(body), `"error":"Conflict"`) || !strings.Contains(string(body), reason) {
+		t.Fatalf("stale signed V3 card: %s %s (%v)", res.Status, body, err)
+	}
+}
--- a/cmd/ailang-worldd/operator_finish_route_test.go
+++ b/cmd/ailang-worldd/operator_finish_route_test.go
@@ -35,6 +35,10 @@
 // with one approved change, a bare local remote, fake gh and git, the real daemon behind an httptest
 // server, and the fake daemon the runner reaches (check MCP, report, world objects by name only).
 func newFinishRoute(t *testing.T) *finishRoute {
+	return newFinishRouteWithHistory(t, false)
+}
+
+func newFinishRouteWithHistory(t *testing.T, history bool) *finishRoute {
 	t.Helper()
 	f := newOperatorLaunchRigWithRemote(t, fakeLaunchMarker+"exit 0\n", "private-task-fixture-marker", fixtureFinishRemote)
 	if out := f.tick(t); !strings.Contains(out, ": stopped") {
@@ -74,6 +78,13 @@
 		t.Fatal(err)
 	}
 
+	rep := daemon.EpisodeReport{Episode: start.Episode, Start: start, Entries: [2]int64{1, 1},
+		Writes: daemon.ReportWrites{Written: []daemon.ReportWrite{{Path: filename, Op: "write", Count: 1}}}}
+	h := hashref.SumSHA256([]byte("selected world")).String()
+	var expectedCommit []byte
+	if history {
+		expectedCommit = seedRetainedFinishHistory(t, f.c.World, rep, start.Checks[0], h)
+	}
 	const origin = "http://localhost:7644"
 	log := &syncBuffer{}
 	d, err := daemon.New(ctx, daemon.Config{DBPath: f.c.World, CredentialsPath: f.creds, BindHost: daemon.DefaultBindHost,
@@ -114,9 +125,6 @@
 		return string(raw)
 	}
 
-	rep := daemon.EpisodeReport{Episode: start.Episode, Start: start, Entries: [2]int64{1, 1},
-		Writes: daemon.ReportWrites{Written: []daemon.ReportWrite{{Path: filename, Op: "write", Count: 1}}}}
-	h := hashref.SumSHA256([]byte("selected world")).String()
 	checks, outcomes := 0, 0
 	activeID, statusHref := "", ""
 	reportDown, reportMalformed := false, false
@@ -219,11 +227,15 @@
 			case "/v1/log/1":
 				_ = json.NewEncoder(w).Encode(wireEntry{Header: wireHeader{EntryIndex: 1, SemanticsEpoch: 1, Interpreter: h}})
 			case "/v1/commit":
+				wire, readErr := io.ReadAll(r.Body)
 				var commit demoCommit
-				if r.Header.Get("Authorization") != "Bearer "+f.token || json.NewDecoder(r.Body).Decode(&commit) != nil ||
+				if r.Header.Get("Authorization") != "Bearer "+f.token || readErr != nil || json.Unmarshal(wire, &commit) != nil ||
 					len(commit.Objects) != 1 || commit.Objects[0].SemanticID != taskOutcomeSemanticID {
 					t.Errorf("check outcome writer crossed the pinned evidence seam")
 				}
+				if history && !bytes.Equal(wire, expectedCommit) {
+					t.Fatalf("runner emitted different commit bytes than the stored history")
+				}
 				outcomes++
 				_ = json.NewEncoder(w).Encode(map[string]string{"selectedHead": commit.NextWorld.Ref})
 			default:
@@ -249,7 +261,7 @@
 		t.Fatal(err)
 	}
 	return &finishRoute{f: f, ctx: ctx, start: start, filename: filename, change: change, repo: repo, bare: bare, remoteHead: remoteHead,
-		trace: trace, effectTrace: effectTrace, log: log, srv: srv, request: request, rep: &rep, checks: &checks, outcomes: &outcomes,
+		trace: trace, effectTrace: effectTrace, log: log, srv: srv, request: request, origin: origin, rep: &rep, checks: &checks, outcomes: &outcomes,
 		activeID: &activeID, statusHref: &statusHref, reportDown: &reportDown, reportMalformed: &reportMalformed,
 		reportFetched: &reportFetched, objects: &objects, objectReads: &objectReads, proxied: proxied, raw: raw,
 		capture: &capture, refused: &refused, recordGate: &recordGate, recordPosts: &recordPosts}
@@ -266,6 +278,7 @@
 	effectTrace                   string
 	log                           *syncBuffer
 	srv                           *httptest.Server
+	origin                        string
 	request                       func(method, path string, input any, out any) string
 	rep                           *daemon.EpisodeReport
 	checks, outcomes              *int
--- a/cmd/ailang-worldd/operator_finish_runner.go
+++ b/cmd/ailang-worldd/operator_finish_runner.go
@@ -17,6 +17,7 @@
 	"github.com/sunholo-data/ailang-world/host/approval"
 	"github.com/sunholo-data/ailang-world/host/authority"
 	"github.com/sunholo-data/ailang-world/host/checkrun"
+	"github.com/sunholo-data/ailang-world/host/daemon"
 	"github.com/sunholo-data/ailang-world/host/store"
 	"github.com/sunholo-data/ailang-world/host/verbs"
 	"github.com/sunholo-data/ailang-world/host/worktree"
@@ -167,7 +168,7 @@
 		if err != nil {
 			continue
 		}
-		v, err := in.frozen(ctx)
+		v, err := in.freshReview(ctx, c, ro)
 		if err == nil {
 			if _, err := v.Action(1, false); err == nil {
 				catalogue[row.Episode] = v
@@ -275,7 +276,7 @@
 		return w, errOperatorFinishReview
 	}
 	if row.Owner == "" {
-		reviewed, err := in.frozen(ctx)
+		reviewed, err := in.freshReview(ctx, c, ro)
 		if err != nil {
 			return w, errors.Join(errOperatorFinishReview, err)
 		}
@@ -297,6 +298,9 @@
 				if err != nil || live.Owner != h.Owner || live.CatalogueGeneration != generation || !live.Available(h.Build, "finish", src.clock()) {
 					return store.ErrOperatorRunner
 				}
+				if m.Successor != nil {
+					return db.ClaimOperatorFinishSuccessor(write, cas, h.Owner, src.clock(), *m.Successor)
+				}
 				return db.ClaimOperatorAction(write, cas, h.Owner, src.clock())
 			})
 		} else {
@@ -412,6 +416,9 @@
 	} else if j.Commit.State == "commit-failed" {
 		fmt.Fprintln(out, errOperatorCommitFailed)
 	}
+	if h, err := ro.OperatorHeartbeat(ctx); err == nil && ro.OperatorFinishRetryReady(ctx, h, row, daemon.CurrentBuild().ExecutableSHA256, now) {
+		fmt.Fprintln(out, store.OperatorFinishRetryRemedy)
+	}
 	return nil
 }
 
--- a/cmd/ailang-worldd/operator_finish_successor.go
+++ b/cmd/ailang-worldd/operator_finish_successor.go
@@ -0,0 +1,77 @@
+package main
+
+import (
+	"context"
+	"errors"
+	"reflect"
+	"strings"
+
+	"github.com/sunholo-data/ailang-world/host/store"
+)
+
+func (i operatorFinishInputs) freshReview(ctx context.Context, c runnerConfig, ro *store.Credentials) (store.OperatorFinishReview, error) {
+	ref, row, journal, err := ro.OperatorFinishRetained(ctx, i.manifest.Episode)
+	if errors.Is(err, store.ErrOperatorMissing) {
+		return i.frozen(ctx)
+	}
+	if err != nil {
+		return store.OperatorFinishReview{}, errors.Join(errOperatorFinishReview, err)
+	}
+	return i.retainedReview(ctx, c, ref, row, journal)
+}
+
+func (i operatorFinishInputs) retainedReview(ctx context.Context, c runnerConfig, ref store.OperatorFinishSuccessor, row store.OperatorActionRow, journal store.OperatorFinishJournal) (store.OperatorFinishReview, error) {
+	var out store.OperatorFinishReview
+	_, previous, _, err := finishManifestForRow(c, row)
+	if err != nil || previous.Worktree != i.manifest.Worktree || !finishReviewInputsMatch(i.manifest, previous) {
+		return out, errOperatorFinishReview
+	}
+	clean, _, err := i.git.snapshot(ctx, i.report.Start)
+	if err != nil || len(clean.Paths) != 0 || clean.Config != previous.Commit.Snapshot.Config || !i.baseMatches(ctx) {
+		return out, errOperatorFinishFence
+	}
+	tree := strings.TrimPrefix(journal.CommitKey.Identity, row.ID+":")
+	sha, err := i.git.inspectCommit(ctx, previous.Commit, tree, i.report.Start.Agent)
+	if err != nil || sha != ref.SHA {
+		return out, errOperatorFinishFence
+	}
+	if _, err := operatorFinishBodyChecks(journal.Checks, i.manifest.Checks); err != nil {
+		return out, err
+	}
+	for _, check := range journal.Checks {
+		if !finishWorldEvidence(ctx, c.World, check) {
+			return out, errOperatorFinishJournalBody
+		}
+	}
+	out = i.manifest
+	out.Commit = previous.Commit
+	out.Protected, out.Unattributed = previous.Protected, previous.Unattributed
+	out.Successor = &ref
+	return out, nil
+}
+
+func (e serviceEnv) verifyRetainedFinish(ctx context.Context, c runnerConfig, src operatorStartSource, ro *store.Credentials, row store.OperatorActionRow, m store.OperatorFinishReview) error {
+	in, err := e.finishInputs(ctx, c, src, ro, m.Episode, nil)
+	if err != nil {
+		return err
+	}
+	ref, source, journal, err := ro.OperatorFinishRetained(ctx, m.Episode)
+	if err != nil {
+		return errors.Join(errOperatorFinishReview, err)
+	}
+	current, err := in.retainedReview(ctx, c, ref, source, journal)
+	if err != nil {
+		return err
+	}
+	if !reflect.DeepEqual(current, m) {
+		return errOperatorFinishReview
+	}
+	carried, err := ro.ReadOperatorFinishJournal(ctx, operatorPreparationCAS(row))
+	identity := row.ID + strings.TrimPrefix(journal.CommitKey.Identity, source.ID)
+	if err != nil || carried.OpenCheck || carried.CommitPhase != "observed" || carried.CommitKey.Version != 2 ||
+		carried.CommitKey.Owner != row.Owner || carried.CommitKey.Identity != identity ||
+		carried.Commit != journal.Commit || !reflect.DeepEqual(carried.Checks, journal.Checks) {
+		return errOperatorFinishJournalBody
+	}
+	return nil
+}
--- a/cmd/ailang-worldd/operator_finish_tree.go
+++ b/cmd/ailang-worldd/operator_finish_tree.go
@@ -199,13 +199,21 @@
 		}
 		trackedPaths[entry[2:]] = true
 	}
-	tracked, err := g.git(ctx, nil, nil, "diff", "--name-only", "--no-renames", "--no-ext-diff", "--no-textconv", "-z", "HEAD", "--")
+	// Porcelain diff refreshes the real index unless told otherwise.
+	// Numstat hashes stat-only changes away without rewriting the index.
+	tracked, err := g.git(ctx, nil, nil, "-c", "diff.autoRefreshIndex=false", "diff", "--numstat", "--no-renames", "--no-ext-diff", "--no-textconv", "-z", "HEAD", "--")
 	if err != nil {
 		return tree, nil, errOperatorFinishFence
 	}
 	var names []string
 	if tracked != "" {
-		names = strings.Split(strings.TrimSuffix(tracked, "\x00"), "\x00")
+		for record := range strings.SplitSeq(strings.TrimSuffix(tracked, "\x00"), "\x00") {
+			fields := strings.SplitN(record, "\t", 3)
+			if len(fields) != 3 {
+				return tree, nil, errOperatorFinishFence
+			}
+			names = append(names, fields[2])
+		}
 	}
 	root, err := os.OpenRoot(g.dir)
 	if err != nil {
--- a/design_docs/sketches/operatoraction.ail
+++ b/design_docs/sketches/operatoraction.ail
@@ -358,13 +358,13 @@
   (("abc", "vr-1", "reserved", 1, true, false),
    "local commit abc retained; PR confirmation vr-1 expired after the push was admitted; no push was dispatched and the commit stays local"),
   (("abc", "vr-1", "", 0, true, false),
-   "local commit abc retained; PR confirmation vr-1 expired before the push was admitted; the commit stays local and unpushed, and the World app does not offer a fresh finish review for a committed worktree yet"),
+   "local commit abc retained; PR confirmation vr-1 expired before the push was admitted; the commit stays local and unpushed"),
   (("abc", "vr-1", "reserved", 2, true, false),
    "local commit abc retained; PR confirmation vr-1 verified; push dispatched; outcome unproven, checking the remote without another push"),
   (("abc", "vr-1", "observed", 1, true, false),
-   "local commit abc retained; PR confirmation vr-1 expired before the push was admitted; the commit stays local and unpushed, and the World app does not offer a fresh finish review for a committed worktree yet"),
+   "local commit abc retained; PR confirmation vr-1 expired before the push was admitted; the commit stays local and unpushed"),
   (("abc", "vr-1", "reserved", 3, true, false),
-   "local commit abc retained; PR confirmation vr-1 expired before the push was admitted; the commit stays local and unpushed, and the World app does not offer a fresh finish review for a committed worktree yet"),
+   "local commit abc retained; PR confirmation vr-1 expired before the push was admitted; the commit stays local and unpushed"),
   (("abc", "vr-1", "reserved", 2, false, true),
    "local commit abc retained; PR confirmation vr-1 verified; push rejected; the runner stopped before opening a pull request"),
   (("abc", "vr-1", "reserved", 1, false, true),
@@ -379,7 +379,7 @@
   else if expired
   then if phase == "reserved" && version == 1
        then "${line}expired after the push was admitted; no push was dispatched and the commit stays local"
-       else "${line}expired before the push was admitted; the commit stays local and unpushed, and the World app does not offer a fresh finish review for a committed worktree yet"
+       else "${line}expired before the push was admitted; the commit stays local and unpushed"
   else "${line}verified; the push is admitted until the card expires"
 }
 
--- a/docs/QUICKSTART.md
+++ b/docs/QUICKSTART.md
@@ -2366,15 +2366,35 @@
 
 <!-- operator-finish-expired-fixture -->
 ```text
-local commit COMMIT-SHA retained; PR confirmation REQUEST-ID expired before the push was admitted; the commit stays local and unpushed, and the World app does not offer a fresh finish review for a committed worktree yet
+local commit COMMIT-SHA retained; PR confirmation REQUEST-ID expired before the push was admitted; the commit stays local and unpushed
 ```
 
 On its next turn the runner marks the action `expired` at the card's own expiry
-and releases the episode. The commit, the card and its receipts are kept. The
-worktree's change is now committed, and the World app's finish review covers
-only uncommitted changes, so it offers no fresh review for this worktree yet:
-the commit stays local and unpushed.
+and releases the episode. The commit, the card and its receipts are kept.
+After this expiry or a definitive push rejection, refresh the action card.
+The runner offers the following remedy when it verifies the retained commit,
+checks, and no-send evidence. Run the bar command and approve the new finish
+action. Its retained check status links to a fresh pull request confirmation
+for the same commit. Open the new link, then try approving the old card with
+its old key proof. The old card's approval attempt returns Conflict.
+
+<!-- operator-finish-successor-fixture -->
+```text
+Retained evidence verified; request a fresh finish review in the World bar.
+episode finish EPISODE --preset PRESET --confirm-on-surface
+Review retained commit COMMIT-SHA for EPISODE (draft pull request review follows)
+Confirm with SSH signature
+ailang-worldd service runner finish-status NEW-ACTION-ID
+check "CHECK-NAME": passed
+/surface/confirm/NEW-REQUEST-ID
+/surface/confirm/OLD-REQUEST-ID
+Conflict: request OLD-REQUEST-ID was superseded by a newer finish of EPISODE
+```
 
+`TestOperatorFinishRetainedWalkthrough` runs this sequence with real World
+history through the daemon mux. Each pull request confirmation requires its
+own key proof.
+
 In the browser, both key gestures happen on World pages. `TestOperatorFinishWalkthroughInChrome`
 runs this walkthrough on the fixture with a virtual passkey and the runner's turns. Enter the line
 above in the bar and choose **Request approval**. On the action card, choose **Confirm with
--- a/host/daemon/surface_operator_read.go
+++ b/host/daemon/surface_operator_read.go
@@ -175,6 +175,9 @@
 				line := j.PushStatus(row.V3ID, true, false)
 				status.Reason = "L" + line[1:]
 			}
+			if ro.OperatorFinishRetryReady(ctx, h, row, CurrentBuild().ExecutableSHA256, now) {
+				status.Reason += ". " + store.OperatorFinishRetryRemedy
+			}
 		case j.OpenCheck || j.CommitPhase == "reserved":
 			status.Reason = "Finish outcome uncertain; inspect durable receipts"
 		case j.Commit.State == "commit-failed":
--- a/host/store/operator_cas.go
+++ b/host/store/operator_cas.go
@@ -117,6 +117,10 @@
 // ClaimOperatorAction arbitrates one fresh claim. Runner effect readiness and
 // the shared kernel episode lock are prerequisites of the future runner.
 func (c *Credentials) ClaimOperatorAction(ctx context.Context, cas OperatorCAS, runner OperatorOwner, now int64) error {
+	return c.claimOperatorAction(ctx, cas, runner, now, nil)
+}
+
+func (c *Credentials) claimOperatorAction(ctx context.Context, cas OperatorCAS, runner OperatorOwner, now int64, successor *OperatorFinishSuccessor) error {
 	if err := c.operatorAccess(ctx); err != nil {
 		return err
 	}
@@ -153,6 +157,11 @@
 	if err := operatorChangedOne(res, err); err != nil {
 		return err
 	}
+	if successor != nil {
+		if err := carryOperatorFinishSource(ctx, tx, row, runner.Nonce, now, *successor); err != nil {
+			return err
+		}
+	}
 	return tx.Commit()
 }
 
--- a/host/store/operator_finish_push.go
+++ b/host/store/operator_finish_push.go
@@ -40,7 +40,7 @@
 		if j.PushPhase == "reserved" && j.PushKey.Version == OperatorFinishPushAdmitted {
 			return line + "expired after the push was admitted; no push was dispatched and the commit stays local"
 		}
-		return line + "expired before the push was admitted; the commit stays local and unpushed, and the World app does not offer a fresh finish review for a committed worktree yet"
+		return line + "expired before the push was admitted; the commit stays local and unpushed"
 	}
 	return line + "verified; the push is admitted until the card expires"
 }
--- a/host/store/operator_finish_review.go
+++ b/host/store/operator_finish_review.go
@@ -33,6 +33,7 @@
 	Checks                                    []StartCheck
 	Protected, Unattributed                   []string
 	Commit                                    OperatorLocalCommit
+	Successor                                 *OperatorFinishSuccessor `json:",omitempty"`
 }
 
 func (v OperatorFinishReview) Action(generation int64, ready bool) (approval.OperatorAction, error) {
@@ -51,6 +52,9 @@
 			{Name: "finish_manifest", Value: string(manifest)}},
 		Review: fmt.Sprintf("Prepare local commit for %s (%s pull request review follows)\n%s", v.Episode, intent, manifest),
 	}
+	if v.Successor != nil {
+		a.Review = fmt.Sprintf("Review retained commit %s for %s (%s pull request review follows)\n%s", v.Successor.SHA, v.Episode, intent, manifest)
+	}
 	_, err = approval.OperatorReviewDigest(a)
 	return a, err
 }
--- a/host/store/operator_finish_successor.go
+++ b/host/store/operator_finish_successor.go
@@ -0,0 +1,218 @@
+package store
+
+import (
+	"bytes"
+	"context"
+	"crypto/sha256"
+	"database/sql"
+	"encoding/json"
+	"fmt"
+	"strings"
+
+	"github.com/sunholo-data/ailang-world/host/approval"
+)
+
+// OperatorFinishSuccessor binds a new review to exact retained preparation.
+type OperatorFinishSuccessor struct {
+	Action        OperatorCAS
+	SHA           string
+	ReceiptDigest [32]byte
+}
+
+type operatorFinishCarriedStep struct {
+	Kind, Identity string
+	Raw            []byte
+}
+
+type operatorFinishSourceReader interface {
+	QueryRowContext(context.Context, string, ...any) *sql.Row
+	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
+}
+
+// OperatorFinishRetained reads the most recent committed finish boundary for
+// the episode. Missing means ordinary preparation may be reviewed. A present
+// boundary with unproven effects conflicts even if an older action could retry.
+func (c *Credentials) OperatorFinishRetained(ctx context.Context, episode string) (OperatorFinishSuccessor, OperatorActionRow, OperatorFinishJournal, error) {
+	if err := c.operatorAccess(ctx); err != nil {
+		return OperatorFinishSuccessor{}, OperatorActionRow{}, OperatorFinishJournal{}, err
+	}
+	ref, row, journal, _, err := readOperatorFinishSource(ctx, c.db, episode)
+	return ref, row, journal, err
+}
+
+func readOperatorFinishSource(ctx context.Context, q operatorFinishSourceReader, episode string) (OperatorFinishSuccessor, OperatorActionRow, OperatorFinishJournal, []operatorFinishCarriedStep, error) {
+	row, err := scanOperatorAction(q.QueryRowContext(ctx, `SELECT `+operatorColumns+` FROM operator_actions
+		WHERE episode_id=? AND kind='finish' AND (terminal_at IS NOT NULL OR state='uncertain')
+		AND EXISTS (SELECT 1 FROM operator_action_steps s WHERE s.action_id=operator_actions.id AND s.kind='commit')
+		ORDER BY rowid DESC LIMIT 1`, episode))
+	if err != nil {
+		return OperatorFinishSuccessor{}, row, OperatorFinishJournal{}, nil, err
+	}
+	ref, journal, steps, err := validateOperatorFinishSource(ctx, q, row)
+	return ref, row, journal, steps, err
+}
+
+func validateOperatorFinishSource(ctx context.Context, q operatorFinishSourceReader, row OperatorActionRow) (OperatorFinishSuccessor, OperatorFinishJournal, []operatorFinishCarriedStep, error) {
+	var ref OperatorFinishSuccessor
+	var journal OperatorFinishJournal
+	digest := sha256.Sum256(row.Action)
+	action, err := approval.DecodeOperatorAction(row.Action)
+	if err != nil || action.ID != row.ID || action.Kind != row.Kind || action.Episode != row.Episode || !bytes.Equal(row.Digest, digest[:]) {
+		return ref, journal, nil, ErrOperatorConflict
+	}
+	review, err := approval.OperatorReviewDigest(action)
+	if err != nil || !bytes.Equal(row.Review, review[:]) {
+		return ref, journal, nil, ErrOperatorConflict
+	}
+
+	var owner string
+	var raw []byte
+	err = q.QueryRowContext(ctx, `SELECT s.owner,s.receipt FROM operator_action_steps s
+		WHERE s.action_id=? AND s.kind='v3-card' AND s.identity=? AND s.phase='observed' AND s.version=1`,
+		row.ID, row.V3ID).Scan(&owner, &raw)
+	var card OperatorFinishCard
+	if err != nil || json.Unmarshal(raw, &card) != nil || card.Request != row.V3ID || checkVerbRequestRow(card.Row(row.Episode)) != nil {
+		return ref, journal, nil, ErrOperatorConflict
+	}
+	push, err := operatorFinishNoSend(ctx, q, row, owner, card)
+	if err != nil {
+		return ref, journal, nil, err
+	}
+	rows, err := q.QueryContext(ctx, `SELECT kind, identity, owner, receipt, version FROM operator_action_steps
+		WHERE action_id=? AND kind IN ('checks','commit') ORDER BY rowid LIMIT 33`, row.ID)
+	if err != nil {
+		return ref, journal, nil, err
+	}
+	defer rows.Close()
+	var steps []operatorFinishCarriedStep
+	for rows.Next() {
+		var s operatorFinishCarriedStep
+		var stepOwner string
+		var version int
+		if err := rows.Scan(&s.Kind, &s.Identity, &stepOwner, &s.Raw, &version); err != nil {
+			return ref, journal, nil, err
+		}
+		if stepOwner != owner || version != 2 {
+			return ref, journal, nil, ErrOperatorConflict
+		}
+		steps = append(steps, s)
+	}
+	if err := rows.Err(); err != nil {
+		return ref, journal, nil, err
+	}
+	if len(steps) == 0 || len(steps) > 32 {
+		return ref, journal, nil, ErrOperatorConflict
+	}
+	last := steps[len(steps)-1]
+	tree, exact := strings.CutPrefix(last.Identity, row.ID+":")
+	if last.Kind != "commit" || !exact || !operatorLocalOID.MatchString(tree) ||
+		json.Unmarshal(last.Raw, &journal.Commit) != nil || journal.Commit.State != OperatorLocalCommitDone ||
+		journal.Commit.SHA != card.SHA || !operatorLocalOID.MatchString(journal.Commit.SHA) {
+		return ref, journal, nil, ErrOperatorConflict
+	}
+	for i, step := range steps[:len(steps)-1] {
+		var check OperatorFinishCheck
+		if step.Kind != "checks" || step.Identity != fmt.Sprintf("%s:%02d", row.ID, i) ||
+			json.Unmarshal(step.Raw, &check) != nil || check.Result != "passed" {
+			return ref, journal, nil, ErrOperatorConflict
+		}
+		journal.Checks = append(journal.Checks, check)
+	}
+	journal.CommitKey.Identity = last.Identity
+	evidence, err := json.Marshal(struct {
+		State, Owner, Push string
+		TerminalAt         int64
+		Card               OperatorFinishCard
+		Steps              []operatorFinishCarriedStep
+	}{row.State, owner, push, row.TerminalAt, card, steps})
+	if err != nil {
+		return ref, journal, nil, err
+	}
+	ref = OperatorFinishSuccessor{Action: OperatorCAS{ID: row.ID, Digest: digest, Generation: row.Generation},
+		SHA: journal.Commit.SHA, ReceiptDigest: sha256.Sum256(evidence)}
+	return ref, journal, steps, nil
+}
+
+func operatorFinishNoSend(ctx context.Context, q operatorFinishSourceReader, row OperatorActionRow, owner string, card OperatorFinishCard) (string, error) {
+	var noLater bool
+	var pushes int
+	var push string
+	version := OperatorFinishPushAdmitted
+	if row.State == "failed" {
+		version = OperatorFinishPushDispatched
+	}
+	err := q.QueryRowContext(ctx, `SELECT `+finishNoLaterRemoteStep+`,
+		(SELECT count(*) FROM operator_action_steps s WHERE s.action_id=operator_actions.id AND s.kind='push'),
+		coalesce((SELECT s.identity FROM operator_action_steps s JOIN verb_requests v ON v.request_id=operator_actions.v3_id
+		 WHERE s.action_id=operator_actions.id AND s.kind='push' AND s.owner=? AND s.phase='reserved' AND s.version=?
+		 AND v.outcome='approved' AND s.identity=v.request_id||'@'||v.decision_ref
+		 AND v.episode_id=operator_actions.episode_id AND v.request=? AND v.digest=? AND v.challenge=? AND v.expires_at=? AND v.created_at=? LIMIT 1),'')
+		FROM operator_actions WHERE id=?`, owner, version, card.Bytes, card.Digest, card.Challenge, card.ExpiresAt, card.CreatedAt, row.ID).
+		Scan(&noLater, &pushes, &push)
+	if err != nil {
+		return "", err
+	}
+	if noLater && (row.State == "expired" && row.TerminalAt == card.ExpiresAt && (pushes == 0 || pushes == 1 && push != "") ||
+		row.State == "failed" && pushes == 1 && push != "") {
+		return push, nil
+	}
+	return "", ErrOperatorConflict
+}
+
+// ClaimOperatorFinishSuccessor claims the new signed action and carries the
+// exact source steps together. No terminal approval or outbound step is copied.
+func (c *Credentials) ClaimOperatorFinishSuccessor(ctx context.Context, cas OperatorCAS, runner OperatorOwner, now int64, source OperatorFinishSuccessor) error {
+	return c.claimOperatorAction(ctx, cas, runner, now, &source)
+}
+
+func carryOperatorFinishSource(ctx context.Context, tx *sql.Tx, row OperatorActionRow, owner string, now int64, reviewed OperatorFinishSuccessor) error {
+	action, err := approval.DecodeOperatorAction(row.Action)
+	if err != nil || row.Kind != "finish" {
+		return ErrOperatorConflict
+	}
+	var manifest OperatorFinishReview
+	for _, r := range action.Resolution {
+		if r.Name == "finish_manifest" && json.Unmarshal([]byte(r.Value), &manifest) != nil {
+			return ErrOperatorConflict
+		}
+	}
+	if manifest.Successor == nil || *manifest.Successor != reviewed {
+		return ErrOperatorConflict
+	}
+	current, source, _, steps, err := readOperatorFinishSource(ctx, tx, row.Episode)
+	if err != nil {
+		return err
+	}
+	if current != reviewed {
+		return ErrOperatorConflict
+	}
+	for _, s := range steps {
+		suffix := strings.TrimPrefix(s.Identity, source.ID+":")
+		if _, err := tx.ExecContext(ctx, `INSERT INTO operator_action_steps
+			(kind, identity, action_id, phase, version, owner, created_at, receipt)
+			VALUES (?, ?, ?, 'observed', 2, ?, ?, ?)`, s.Kind, row.ID+":"+suffix, row.ID, owner, now, s.Raw); err != nil {
+			return err
+		}
+	}
+	return nil
+}
+
+const OperatorFinishRetryRemedy = "Retained evidence verified; request a fresh finish review in the World bar."
+
+// OperatorFinishRetryReady checks the latest verified catalogue and its source
+// checkpoint. Surface reads do not invoke Git or recompute the catalogue.
+func (c *Credentials) OperatorFinishRetryReady(ctx context.Context, h OperatorHeartbeat, row OperatorActionRow, build string, now int64) bool {
+	if (row.State != "expired" && row.State != "failed") || h.CatalogueGeneration <= 0 || !h.Available(build, "finish", now) {
+		return false
+	}
+	action, err := approval.DecodeOperatorAction(row.Action)
+	if err != nil {
+		return false
+	}
+	m, err := h.FinishReview(row.Episode, action.Options.Preset)
+	if err != nil || m.Successor == nil || m.Successor.Action.ID != row.ID {
+		return false
+	}
+	ref, _, _, err := c.OperatorFinishRetained(ctx, row.Episode)
+	return err == nil && ref == *m.Successor
+}
--- a/host/store/operator_finish_successor_test.go
+++ b/host/store/operator_finish_successor_test.go
@@ -0,0 +1,300 @@
+package store
+
+import (
+	"bytes"
+	"encoding/json"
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
+func retainedFinishFixture(t *testing.T, failed bool) (*Credentials, OperatorActionRow, OperatorFinishCard, OperatorStepKey) {
+	t.Helper()
+	ctx := testCtx(t)
+	checks := []OperatorFinishCheck{
+		{Name: "first", Result: "passed", Ref: hashref.SumSHA256([]byte("first")).String(), Entry: 2},
+		{Name: "second", Result: "passed", Ref: hashref.SumSHA256([]byte("second")).String(), Entry: 3},
+	}
+	c, key, card := finishTerminalFixture(t, checks...)
+	now := card.ExpiresAt
+	if failed {
+		if err := c.BeginOperatorFinishPush(ctx, key.Action, key.Owner, card, key.Identity, now-1); err != nil {
+			t.Fatal(err)
+		}
+		key.Version = OperatorFinishPushDispatched
+		if err := c.FailOperatorFinishPush(ctx, key, now); err != nil {
+			t.Fatal(err)
+		}
+	} else if err := c.ExpireOperatorFinishCard(ctx, key.Action, key.Owner, card, now); err != nil {
+		t.Fatal(err)
+	}
+	return c, getOperator(t, c, key.Action.ID, now), card, key
+}
+
+func TestOperatorFinishRetainedSource(t *testing.T) {
+	for _, state := range []string{"expired", "failed"} {
+		t.Run(state, func(t *testing.T) {
+			ctx := testCtx(t)
+			c, prior, card, push := retainedFinishFixture(t, state == "failed")
+			read := func() (OperatorFinishSuccessor, OperatorActionRow, OperatorFinishJournal, error) {
+				return c.OperatorFinishRetained(ctx, prior.Episode)
+			}
+			pass := func(t *testing.T) {
+				t.Helper()
+				before, rows := cleanupStoreEvidence(t, c), cardState(t, c)
+				ref, row, journal, err := read()
+				want := OperatorCAS{ID: prior.ID, Digest: [32]byte(prior.Digest), Generation: prior.Generation}
+				if err != nil || ref.Action != want || ref.SHA != card.SHA || !reflect.DeepEqual(row, prior) ||
+					journal.Commit.SHA != card.SHA || len(journal.Checks) != 2 || journal.Checks[0].Name != "first" ||
+					journal.Checks[1].Name != "second" || journal.Push != "" || cleanupStoreEvidence(t, c) != before || cardState(t, c) != rows {
+					t.Fatalf("read-only proof did not keep exact retained evidence: %v %+v", err, journal)
+				}
+			}
+			t.Run("accepted", pass)
+			for _, row := range []struct {
+				name, query string
+				args        []any
+				want        error
+			}{
+				{"succeeded", "UPDATE operator_actions SET state='succeeded' WHERE id=?", []any{prior.ID}, ErrOperatorConflict},
+				{"uncertain", "UPDATE operator_actions SET state='uncertain',owner='runner',terminal_at=NULL WHERE id=?", []any{prior.ID}, ErrOperatorConflict},
+				{"cancelled", "UPDATE operator_actions SET state='cancelled' WHERE id=?", []any{prior.ID}, ErrOperatorConflict},
+				{"cancelled-no-commit", "UPDATE operator_actions SET state='cancelled' WHERE id=?; DELETE FROM operator_action_steps WHERE kind='commit'", []any{prior.ID}, ErrOperatorMissing},
+				{"card-identity", "UPDATE operator_action_steps SET identity='vr-0000000000000099' WHERE action_id=? AND kind='v3-card'", []any{prior.ID}, ErrOperatorConflict},
+				{"other-v3-id", "UPDATE operator_actions SET v3_id='vr-0000000000000099' WHERE id=?", []any{prior.ID}, ErrOperatorConflict},
+				{"digest", "UPDATE operator_actions SET digest=zeroblob(32) WHERE id=?", []any{prior.ID}, ErrOperatorConflict},
+				{"review", "UPDATE operator_actions SET review=zeroblob(32) WHERE id=?", []any{prior.ID}, ErrOperatorConflict},
+				{"card-version", "UPDATE operator_action_steps SET version=2 WHERE action_id=? AND kind='v3-card'", []any{prior.ID}, ErrOperatorConflict},
+				{"check-owner", "UPDATE operator_action_steps SET owner='other' WHERE action_id=? AND kind='checks'", []any{prior.ID}, ErrOperatorConflict},
+				{"check-order", "UPDATE operator_action_steps SET identity=identity||'-other' WHERE action_id=? AND kind='checks'", []any{prior.ID}, ErrOperatorConflict},
+				{"check-result", "UPDATE operator_action_steps SET receipt=json_set(receipt,'$.result','failed') WHERE action_id=? AND kind='checks'", []any{prior.ID}, ErrOperatorConflict},
+				{"check-phase", "UPDATE operator_action_steps SET phase='reserved',receipt=NULL WHERE action_id=? AND kind='checks'", []any{prior.ID}, ErrOperatorConflict},
+				{"commit-sha", "UPDATE operator_action_steps SET receipt=json_set(receipt,'$.sha',?) WHERE action_id=? AND kind='commit'", []any{strings.Repeat("a", 40), prior.ID}, ErrOperatorConflict},
+				{"push-owner", "UPDATE operator_action_steps SET owner='other' WHERE kind='push' AND identity=?", []any{push.Identity}, ErrOperatorConflict},
+				{"wrong-decision", "UPDATE operator_action_steps SET identity=identity||'-other' WHERE kind='push' AND identity=?", []any{push.Identity}, ErrOperatorConflict},
+				{"wrong-verb-bytes", "UPDATE verb_requests SET request=? WHERE request_id=?", []any{vrRow(t, 3, prior.Episode, card.CreatedAt).Request, card.Request}, ErrOperatorConflict},
+				{"wrong-verb-digest", "UPDATE verb_requests SET digest=? WHERE request_id=?", []any{strings.Repeat("f", 64), card.Request}, ErrOperatorConflict},
+				{"wrong-verb-challenge", "UPDATE verb_requests SET challenge=? WHERE request_id=?", []any{strings.Repeat("f", 64), card.Request}, ErrOperatorConflict},
+				{"wrong-verb-episode", "UPDATE verb_requests SET episode_id='elsewhere' WHERE request_id=?", []any{card.Request}, ErrOperatorConflict},
+				{"wrong-verb-created", "UPDATE verb_requests SET created_at=created_at-1 WHERE request_id=?", []any{card.Request}, ErrOperatorConflict},
+				{"wrong-verb-expiry", "UPDATE verb_requests SET expires_at=expires_at+1 WHERE request_id=?", []any{card.Request}, ErrOperatorConflict},
+				{"wrong-version", "UPDATE operator_action_steps SET version=3-version WHERE kind='push' AND identity=?", []any{push.Identity}, ErrOperatorConflict},
+				{"later", "INSERT INTO operator_action_steps(kind,identity,action_id,phase,version,owner,created_at) VALUES('label','unexpected',?,'reserved',2,?,?)", []any{prior.ID, push.Owner, card.CreatedAt}, ErrOperatorConflict},
+				{"sibling-push", "INSERT INTO operator_action_steps(kind,identity,action_id,phase,version,owner,created_at) VALUES('push','unexpected',?,'reserved',2,?,?)", []any{prior.ID, push.Owner, card.CreatedAt}, ErrOperatorConflict},
+				{"wrong-outcome", "UPDATE verb_requests SET outcome='superseded',approved_by=NULL,artifact=NULL WHERE request_id=?", []any{card.Request}, ErrOperatorConflict},
+				{"push-phase", "UPDATE operator_action_steps SET phase='observed' WHERE kind='push' AND identity=?", []any{push.Identity}, ErrOperatorConflict},
+				{"check-version", "UPDATE operator_action_steps SET version=3 WHERE action_id=? AND kind='checks'", []any{prior.ID}, ErrOperatorConflict},
+				{"card-receipt", "UPDATE operator_action_steps SET receipt=json_set(receipt,'$.request','vr-0000000000000099') WHERE action_id=? AND kind='v3-card'", []any{prior.ID}, ErrOperatorConflict},
+				{"commit-order", "UPDATE operator_action_steps SET identity=identity||'-other' WHERE action_id=? AND kind='commit'", []any{prior.ID}, ErrOperatorConflict},
+				{"wrong-episode", "UPDATE operator_actions SET episode_id='elsewhere' WHERE id=?", []any{prior.ID}, ErrOperatorMissing},
+			} {
+				t.Run(row.name, func(t *testing.T) {
+					c, _, _, _ := retainedFinishFixture(t, state == "failed")
+					operatorExec(t, c, row.query, row.args...)
+					before, rows := cleanupStoreEvidence(t, c), cardState(t, c)
+					ref, _, _, err := c.OperatorFinishRetained(ctx, prior.Episode)
+					if !errors.Is(err, row.want) || ref != (OperatorFinishSuccessor{}) ||
+						cleanupStoreEvidence(t, c) != before || cardState(t, c) != rows {
+						t.Fatalf("retained source refusal changed evidence: got %v, want %v", err, row.want)
+					}
+				})
+			}
+			t.Run("source-id", func(t *testing.T) {
+				c, current, _, _ := retainedFinishFixture(t, state == "failed")
+				a, err := approval.DecodeOperatorAction(current.Action)
+				if err != nil {
+					t.Fatal(err)
+				}
+				a.ID = "oa-" + strings.Repeat("e", 32)
+				wire, err := approval.CanonicalOperatorAction(a)
+				if err != nil {
+					t.Fatal(err)
+				}
+				digest, err := approval.OperatorSignatureDigest(a)
+				if err != nil {
+					t.Fatal(err)
+				}
+				operatorExec(t, c, "UPDATE operator_actions SET action=?,digest=? WHERE id=?", wire, digest[:], prior.ID)
+				before, rows := cleanupStoreEvidence(t, c), cardState(t, c)
+				_, _, _, err = c.OperatorFinishRetained(ctx, prior.Episode)
+				if !errors.Is(err, ErrOperatorConflict) || cleanupStoreEvidence(t, c) != before || cardState(t, c) != rows {
+					t.Fatalf("mismatched source identity changed evidence or passed: %v", err)
+				}
+			})
+			if state == "expired" {
+				t.Run("newer-boundary", func(t *testing.T) {
+					c, earlier, _, _ := retainedFinishFixture(t, false)
+					req := operatorRequest(t, c, 2, prior.Episode, "finish")
+					req.Action.Review = "a newer finish"
+					req.CreatedAt, req.ExpiresAt = card.ExpiresAt-20, card.ExpiresAt+580
+					newer := putOperator(t, c, req, card.ExpiresAt)
+					operatorExec(t, c, "UPDATE operator_actions SET state='succeeded',terminal_at=? WHERE id=?", earlier.TerminalAt-1, newer.ID)
+					operatorExec(t, c, `INSERT INTO operator_action_steps (kind,identity,action_id,phase,version,owner,created_at,receipt)
+						SELECT kind,?, ?, phase,version,owner,created_at,receipt FROM operator_action_steps WHERE action_id=? AND kind='commit'`,
+						newer.ID+":"+strings.Repeat("b", 40), newer.ID, earlier.ID)
+					before, rows := cleanupStoreEvidence(t, c), cardState(t, c)
+					_, selected, _, err := c.OperatorFinishRetained(ctx, prior.Episode)
+					if !errors.Is(err, ErrOperatorConflict) || selected.ID != newer.ID || cleanupStoreEvidence(t, c) != before || cardState(t, c) != rows {
+						t.Fatalf("newer committed boundary was bypassed after clock reversal: %q %v", selected.ID, err)
+					}
+				})
+				t.Run("terminal-clock", func(t *testing.T) {
+					c, _, _, _ := retainedFinishFixture(t, false)
+					operatorExec(t, c, "UPDATE operator_actions SET terminal_at=terminal_at+1 WHERE id=?", prior.ID)
+					before, rows := cleanupStoreEvidence(t, c), cardState(t, c)
+					_, _, _, err := c.OperatorFinishRetained(ctx, prior.Episode)
+					if !errors.Is(err, ErrOperatorConflict) || cleanupStoreEvidence(t, c) != before || cardState(t, c) != rows {
+						t.Fatalf("mismatched expiry clock changed evidence or passed: %v", err)
+					}
+				})
+			}
+			t.Run("no-reservation", func(t *testing.T) {
+				operatorExec(t, c, "DELETE FROM operator_action_steps WHERE kind='push' AND identity=?", push.Identity)
+				if state == "expired" {
+					pass(t)
+					return
+				}
+				before, rows := cleanupStoreEvidence(t, c), cardState(t, c)
+				_, _, _, err := read()
+				if !errors.Is(err, ErrOperatorConflict) || cleanupStoreEvidence(t, c) != before || cardState(t, c) != rows {
+					t.Fatalf("failed action without definitive push evidence was accepted: %v", err)
+				}
+			})
+		})
+	}
+}
+
+func TestOperatorFinishSuccessorClaim(t *testing.T) {
+	for _, name := range []string{"accepted", "signed-source", "source-cas", "effect-cas", "rollback"} {
+		t.Run(name, func(t *testing.T) {
+			ctx := testCtx(t)
+			c, old, card, key := retainedFinishFixture(t, false)
+			ref, _, kept, err := c.OperatorFinishRetained(ctx, old.Episode)
+			if err != nil {
+				t.Fatal(err)
+			}
+			binding := ref
+			if name == "signed-source" {
+				binding.ReceiptDigest[0] ^= 1
+			}
+			now := card.ExpiresAt + 1
+			r := operatorRequest(t, c, 2, old.Episode, "finish")
+			m := OperatorFinishReview{Store: r.Action.Store, Episode: old.Episode, Preset: "sol", Successor: &binding}
+			a, err := m.Action(2, false)
+			if err != nil {
+				t.Fatal(err)
+			}
+			a.ID = r.Action.ID
+			r.Action, r.CreatedAt, r.ExpiresAt, r.Challenge = a, now, now+600, [32]byte{2}
+			row := putOperator(t, c, r, now)
+			cas := OperatorCAS{ID: row.ID, Digest: [32]byte(row.Digest), Generation: row.Generation}
+			sign := approvaltest.NewSigner(93)
+			msg, err := approval.OperatorActionMessage(cas.Digest, r.Challenge, r.ExpiresAt)
+			if err != nil {
+				t.Fatal(err)
+			}
+			artifact := sign.Sign(approval.OperatorActionNamespace, msg)
+			proof, err := approval.ConfirmOperatorAction(approval.OperatorConfirmInput{Action: a, Challenge: r.Challenge, Artifact: artifact,
+				Format: "ssh", Approver: approval.Approver{Name: "expiry-fixture", Format: "ssh", Key: sign.PublicKey(), EnrolledAt: 999},
+				Admit: approval.AdmitInput{Now: now, CreatedAt: now, ExpiresAt: r.ExpiresAt, StoredDigest: cas.Digest, BytesDigest: cas.Digest}})
+			if err != nil {
+				t.Fatal(err)
+			}
+			if _, err := c.ConfirmOperatorAction(ctx, cas, artifact, storeOperatorProof{proof}, now); err != nil {
+				t.Fatal(err)
+			}
+			owner := OperatorOwner{Nonce: key.Owner + "-next"}
+			owner.Generation, err = c.PutOperatorHeartbeat(ctx, OperatorHeartbeat{Owner: owner, Protocol: OperatorRunnerProtocol, Build: "fixture", Readiness: "both", SeenAt: now})
+			if err != nil {
+				t.Fatal(err)
+			}
+			if name == "source-cas" {
+				operatorExec(t, c, "UPDATE operator_actions SET generation=generation+1 WHERE id=?", old.ID)
+			}
+			if name == "effect-cas" {
+				decision := hashref.SumSHA256([]byte("alternate decision")).String()
+				operatorExec(t, c, "UPDATE verb_requests SET decision_ref=? WHERE request_id=?", decision, card.Request)
+				operatorExec(t, c, "UPDATE operator_action_steps SET identity=? WHERE kind='push' AND identity=?", card.Request+"@"+decision, key.Identity)
+				current, _, _, err := c.OperatorFinishRetained(ctx, old.Episode)
+				if err != nil || current.Action != ref.Action || current.SHA != ref.SHA || current.ReceiptDigest == ref.ReceiptDigest {
+					t.Fatalf("the changed no-send lineage must independently change the checkpoint: %v", err)
+				}
+			}
+			if name == "rollback" {
+				operatorExec(t, c, `CREATE TRIGGER reject_carried_commit BEFORE INSERT ON operator_action_steps
+					WHEN new.kind='commit' BEGIN SELECT raise(ABORT, 'fixture rejects carry'); END`)
+			}
+			before, rows := cleanupStoreEvidence(t, c), cardState(t, c)
+			err = c.ClaimOperatorFinishSuccessor(ctx, cas, owner, now, ref)
+			if name != "accepted" {
+				wanted := errors.Is(err, ErrOperatorConflict)
+				if name == "rollback" {
+					wanted = err != nil && strings.Contains(err.Error(), "fixture rejects carry")
+				}
+				if !wanted || cleanupStoreEvidence(t, c) != before || cardState(t, c) != rows {
+					t.Fatalf("claim or partial copy survived refusal: %v", err)
+				}
+				return
+			}
+			claimed := getOperator(t, c, row.ID, now)
+			cas.Generation++
+			j, readErr := c.ReadOperatorFinishJournal(ctx, cas)
+			if err != nil || readErr != nil || claimed.ID == old.ID || claimed.Generation != cas.Generation || claimed.State != "claimed" || claimed.Owner != owner.Nonce ||
+				claimed.V3ID != "" || bytes.Equal(claimed.Artifact, old.Artifact) || j.CommitKey.Owner != owner.Nonce ||
+				j.CommitKey.Identity != strings.Replace(kept.CommitKey.Identity, old.ID, row.ID, 1) ||
+				!reflect.DeepEqual(j.Checks, kept.Checks) || j.Commit != kept.Commit || j.Push != "" ||
+				!reflect.DeepEqual(getOperator(t, c, old.ID, now), old) {
+				t.Fatalf("claim lost receipt or imported an old authority: %v %v %+v", err, readErr, j)
+			}
+		})
+	}
+}
+
+func TestOperatorFinishRetryReady(t *testing.T) {
+	for _, state := range []string{"expired", "failed"} {
+		t.Run(state, func(t *testing.T) {
+			ctx := testCtx(t)
+			c, prior, card, key := retainedFinishFixture(t, state == "failed")
+			ref, _, _, err := c.OperatorFinishRetained(ctx, prior.Episode)
+			if err != nil {
+				t.Fatal(err)
+			}
+			now := card.ExpiresAt
+			h := OperatorHeartbeat{Protocol: OperatorRunnerProtocol, Build: "fixture", Owner: OperatorOwner{Nonce: key.Owner, Generation: 1},
+				Readiness: "both", CatalogueGeneration: 2, SeenAt: now}
+			catalogue := func(t *testing.T, ref *OperatorFinishSuccessor) []byte {
+				raw, err := json.Marshal(map[string]map[string]OperatorFinishReview{OperatorFinishCatalogueKey: {
+					prior.Episode: {Episode: prior.Episode, Preset: "sol", Successor: ref},
+				}})
+				if err != nil {
+					t.Fatal(err)
+				}
+				return raw
+			}
+			h.Catalogue = catalogue(t, &ref)
+			probe := func(t *testing.T, h OperatorHeartbeat, want bool) {
+				t.Helper()
+				before, rows := cleanupStoreEvidence(t, c), cardState(t, c)
+				if got := c.OperatorFinishRetryReady(ctx, h, prior, h.Build, now); got != want ||
+					cleanupStoreEvidence(t, c) != before || cardState(t, c) != rows {
+					t.Fatalf("retry remedy: offer=%t, want %t with unchanged source state", got, want)
+				}
+			}
+			t.Run("verified", func(t *testing.T) { probe(t, h, true) })
+			t.Run("stale", func(t *testing.T) {
+				stale := h
+				stale.SeenAt = now - 10
+				probe(t, stale, false)
+			})
+			t.Run("checkpoint-changed", func(t *testing.T) {
+				operatorExec(t, c, "UPDATE operator_actions SET generation=generation+1 WHERE id=?", prior.ID)
+				probe(t, h, false)
+			})
+		})
+	}
+}
--- a/host/store/operator_finish_terminal_test.go
+++ b/host/store/operator_finish_terminal_test.go
@@ -3,6 +3,7 @@
 import (
 	"encoding/json"
 	"errors"
+	"fmt"
 	"reflect"
 	"strings"
 	"testing"
@@ -11,7 +12,7 @@
 	"github.com/sunholo-data/ailang-world/host/approval/approvaltest"
 )
 
-func finishTerminalFixture(t *testing.T) (*Credentials, OperatorStepKey, OperatorFinishCard) {
+func finishTerminalFixture(t *testing.T, checks ...OperatorFinishCheck) (*Credentials, OperatorStepKey, OperatorFinishCard) {
 	t.Helper()
 	ctx := testCtx(t)
 	c := vrStore(t)
@@ -49,6 +50,19 @@
 		t.Fatal(err)
 	}
 	cas.Generation++
+	for i, check := range checks {
+		key := OperatorStepKey{Action: cas, Kind: "checks", Identity: fmt.Sprintf("%s:%02d", row.ID, i), Owner: owner.Nonce, Version: 1}
+		raw, err := json.Marshal(check)
+		if err != nil {
+			t.Fatal(err)
+		}
+		if err := c.ReserveOperatorStep(ctx, key, now); err != nil {
+			t.Fatal(err)
+		}
+		if err := c.ObserveOperatorStep(ctx, key, raw); err != nil {
+			t.Fatal(err)
+		}
+	}
 	commit := OperatorStepKey{Action: cas, Kind: "commit", Identity: row.ID + ":" + strings.Repeat("e", 40), Owner: owner.Nonce, Version: 1}
 	if err := c.ReserveOperatorStep(ctx, commit, now); err != nil {
 		t.Fatal(err)
````

### M3 — Title-only F6 fence

````diff M3
--- a/cmd/ailang-worldd/operator_finish_readback_test.go
+++ b/cmd/ailang-worldd/operator_finish_readback_test.go
@@ -21,6 +21,7 @@
 	"testing"
 
 	"github.com/sunholo-data/ailang-world/host/approval"
+	"github.com/sunholo-data/ailang-world/host/broker"
 	"github.com/sunholo-data/ailang-world/host/daemon"
 	"github.com/sunholo-data/ailang-world/host/store"
 )
@@ -96,6 +97,11 @@
 	nothing := func() func() { return func() {} }
 	p.linkRow(t, "pending", row, func() string { return "/surface/confirm/" + card.Request }, nothing)
 
+	for _, name := range []string{"f6-title-only", "f6-head-title"} {
+		t.Run("readback/"+name, func(t *testing.T) {
+			p.titleMismatch(t, awaiting, card, r, name == "f6-head-title")
+		})
+	}
 	v3, requestRef := p.confirmFinishCard(t, awaiting, card)
 	t.Run("readback/objects-narrow", func(t *testing.T) {
 		for _, c := range []struct {
@@ -422,4 +428,82 @@
 	// judge-454 N4: the runner may read exactly these two world objects, by GET only.
 	*p.objects = []string{"/v1/objects/" + v3.DecisionRef, "/v1/objects/" + decided.RequestRef}
 	return v3, decided.RequestRef
+}
+
+// Exercise F6 with a canonical request whose signature, scope title digest
+// and actual World decision all agree, at the exact retained Git SHA.
+func (p finishRechecks) titleMismatch(t *testing.T, row store.OperatorActionRow, original store.OperatorFinishCard, req approval.VerbRequest, moveHead bool) {
+	t.Helper()
+	ctx, f := activationTestContext(t), p.f
+	scope, err := broker.ParseFinishApprovalScope(req.Scope)
+	if err != nil {
+		t.Fatal(err)
+	}
+	title, nextID := req.Title+" (changed)", "vr-0000000000000abc"
+	if moveHead {
+		title, nextID = req.Title+" (also moved)", "vr-0000000000000abd"
+	}
+	scope.TitleSHA256 = finishSHA([]byte(title))
+	_, canon, err := finishVerbRequest(surfaceFinish{ep: row.Episode, sha: original.SHA, argv: req.Argv,
+		scope: scope, scopeText: broker.FormatFinishApprovalScope(scope), title: title, body: req.Body,
+		committer: req.Committer, protected: req.Protected})
+	if err != nil {
+		t.Fatal(err)
+	}
+	card := original
+	card.Request, card.Bytes = nextID, canon
+	card.Digest, card.Challenge = finishSHA(canon), finishSHA([]byte(card.Request))
+	const link = "UPDATE operator_action_steps SET identity=?,receipt=? WHERE action_id=? AND kind='v3-card'"
+	const action = "UPDATE operator_actions SET v3_id=? WHERE id=?"
+	put := func(t *testing.T, c store.OperatorFinishCard) {
+		t.Helper()
+		if err := runnerWrite(f.creds, func(db *store.Credentials) error {
+			return db.PutVerbRequest(ctx, c.Row(row.Episode), c.CreatedAt)
+		}); err != nil {
+			t.Fatal(err)
+		}
+	}
+	p.exec(t, "DELETE FROM verb_requests WHERE request_id=?", original.Request)
+	p.exec(t, link, card.Request, recordFixtureJSON(t, card), row.ID)
+	p.exec(t, action, card.Request, row.ID)
+	put(t, card)
+	objects, reads, now := *p.objects, *p.objectReads, f.now
+	defer func() {
+		*p.objects, *p.objectReads, f.now = objects, reads, now
+		p.exec(t, "DELETE FROM verb_requests WHERE request_id=?", card.Request)
+		p.exec(t, link, original.Request, recordFixtureJSON(t, original), row.ID)
+		p.exec(t, action, original.Request, row.ID)
+		put(t, original)
+	}()
+	row.V3ID = card.Request
+	p.confirmFinishCard(t, row, card)
+	f.now = card.CreatedAt + 20
+	repo, wt := f.f.r.f, f.path()
+	git := func(args ...string) string { return presetGit(t, repo, append([]string{"-C", wt}, args...)...) }
+	if git("rev-parse", "HEAD") != original.SHA || git("log", "-1", "--format=%s", "HEAD") != req.Title {
+		t.Fatal("title mismatch requires the exact retained HEAD and original title")
+	}
+	ref := "refs/heads/" + p.start.Branch
+	if moveHead {
+		git("update-ref", ref, p.start.Base.SHA, original.SHA)
+		defer git("update-ref", ref, original.SHA, p.start.Base.SHA)
+		if git("log", "-1", "--format=%s", "HEAD") == title {
+			t.Fatal("double witness needs a different title at the moved HEAD")
+		}
+	}
+	admin := git("rev-parse", "--absolute-git-dir")
+	files := []string{filepath.Join(wt, ".git"), filepath.Join(admin, "HEAD"),
+		filepath.Join(admin, "index"), filepath.Join(admin, "commondir"), filepath.Join(admin, "gitdir")}
+	refs := func() string {
+		return presetGit(t, repo, "--git-dir="+p.bare, "for-each-ref", "--format=%(refname) %(objectname)")
+	}
+	status := "/surface/operator-actions/" + row.ID + "/status.json"
+	before, steps, disk, remote, projected, gh := p.state(t), p.cardRows(t), finishRecordFixtureFiles(t, files...), refs(),
+		p.request("GET", status, nil, nil), serviceFileHash(filepath.Join(f.home, "gh-call-log"))
+	err = p.run()
+	if !errors.Is(err, errOperatorFinishPreDispatch) || finishRefusal(err) != errOperatorFinishPreDispatch.Error() ||
+		p.state(t) != before || p.cardRows(t) != steps || finishRecordFixtureFiles(t, files...) != disk || refs() != remote ||
+		p.request("GET", status, nil, nil) != projected || serviceFileHash(filepath.Join(f.home, "gh-call-log")) != gh {
+		t.Fatalf("signed title mismatch changed state or escaped F6: %v", err)
+	}
 }
````
