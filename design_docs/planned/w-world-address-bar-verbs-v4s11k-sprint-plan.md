# Sprint S11k — row 243, address-bar verbs V4

## 0. Scope and outcome

**Outcome A.** M1 closes judge-468's test carries. M2 witnesses runner exclusion and crash recovery with two OS processes. M3 and M4 fit under the line cap. The controller runs the listener and browser rows on the staged trees before executor dispatch. A clean outside baseline, passing unmutated rows, the expected mutant dispositions and the paired race budget are release gates. Design r1 remains the reviewed design.

## 1. Measurements

### 1.1 Base and provenance

| Item | Reading |
|---|---|
| Worktree | `/Users/voightkampff/.ailang-slots/ailang-world/world/exec-1` on `sprint/world-iter469-row243-v4s11k`. HEAD and `origin/dev` at `bab76fa924f02168e774e3db5a3685a2ff233cf7`. Clean before writing these two plan files. |
| Prior sprint | S11j merged as `2f5d6d57`, PR #786, merge CI 46758796562 3/3 at attempt 1. Verified the diff to this base touches six `design_docs/` files. The iteration-468 record merge is PR #787. Dev CI run 46764178681 succeeded at attempt 1. CI readings are controller evidence. |
| Directive | `design_docs/world-mission-log.md:2807–2809` records the S11k pick. S11j plan §1.2, §1.5, §5–§8 and Appendix P establish the carry order, fail-set format and route fixture. Judge-468 report Non-blocking 1–6 and “S11k must carry” supply the M1 IDs. |
| Git log premise | `git log origin/dev --grep S11k` names the iteration record `f22e871b` and the S11j plan `1cd41001` because both mention the carry. The latter is a historical reference. HEAD has no S11k implementation commit. |
| Read-only evidence | `$HOME/.ailang/state/world-iter468/judge/{mut.py,mkspec.py,spec-m2.json,spec-m2b.json,mutants.ledger}` and `evaluator-r1.md`. Original replacements imported byte-for-byte, with report and ledger aliases recorded in §5. |

### 1.2 Size and cut

Counts are cumulative against B in `git diff -M --numstat B HEAD -- cmd host docs app design_docs/sketches`. Archive counts use actual incremental/cumulative unified diffs. The unfiltered code sum is the same. The two plan files are counted separately in the JSON.

| Milestone | Files | + | − | Cumulative filtered | Increment | Cumulative unfiltered code | Sketch +/− |
|---|---:|---:|---:|---:|---:|---:|---|
| M1 | 3 | 339 | 4 | 343 | 343 | 343 | 0/0 |
| M2 | 4 | 720 | 4 | 724 | 381 | 724 | 0/0 |
| M3 | 6 | 1026 | 11 | 1037 | 313 | 1037 | 0/0 |
| M4 | 8 | 1096 | 15 | 1111 | 74 | 1111 | 0/0 |

The smallest landing is M1 + M2. Each optional milestone has a complete patch and its own gate. If outside evidence forces a cut, record the measured reason and remove only a suffix, starting at M4. A fundamental fixture or mutation instrument problem is repaired and re-run. Any M1 production defect established outside sends the plan back with the failing row before executor dispatch. S11k currently includes all four milestones and uses 289 changed lines of headroom.

````text numstat-M1
204	4	cmd/ailang-worldd/operator_finish_retained_test.go
50	0	cmd/ailang-worldd/operator_finish_tree_test.go
85	0	host/store/operator_finish_successor_test.go
TOTAL	339	4	343
````

````text numstat-M2
204	4	cmd/ailang-worldd/operator_finish_retained_test.go
50	0	cmd/ailang-worldd/operator_finish_tree_test.go
381	0	cmd/ailang-worldd/operator_runner_process_test.go
85	0	host/store/operator_finish_successor_test.go
TOTAL	720	4	724
````

````text numstat-M3
204	4	cmd/ailang-worldd/operator_finish_retained_test.go
14	7	cmd/ailang-worldd/operator_finish_route_test.go
50	0	cmd/ailang-worldd/operator_finish_tree_test.go
381	0	cmd/ailang-worldd/operator_runner_process_test.go
292	0	cmd/ailang-worldd/operator_start_finish_chrome_test.go
85	0	host/store/operator_finish_successor_test.go
TOTAL	1026	11	1037
````

````text numstat-M4
33	3	cmd/ailang-worldd/operator_finish_chrome_test.go
204	4	cmd/ailang-worldd/operator_finish_retained_test.go
15	8	cmd/ailang-worldd/operator_finish_route_test.go
50	0	cmd/ailang-worldd/operator_finish_tree_test.go
381	0	cmd/ailang-worldd/operator_runner_process_test.go
292	0	cmd/ailang-worldd/operator_start_finish_chrome_test.go
85	0	host/store/operator_finish_successor_test.go
36	0	host/surfacepage/operator_test.go
TOTAL	1096	15	1111
````

### 1.3 Baseline, race budgets and timings

The S11j judge observed a walkthrough of 10.7 s and 12.1 s, and RouteWorker pairs 46.5 → 55.6 s and 45.2 → 46.95 s. Iteration 468's controller recorded a paired package minimum of **+2.47 s** (`world-mission-log.md:2777`). The unlike individual test sums and package minimum answer different questions. S11k adds successor rows to the same daemon boot. No separate daemon boot per row and no existing assertion weakened. No race credit is claimed from an unmeasured optimization.

| Package or leg | Measurement |
|---|---|
| cmd, local listener-free race | `TestOperatorFinishMalformedNumstat` and `TestOperatorRunnerProcessHandoff` are measured with `TestOperatorFinishWorktreeFence` on both sides. Pair data follow. The helper `TestOperatorRunnerFixtureProcess` is part of the parent wall time and intentionally skips when run as a root. |
| cmd, listener and Chrome | `TestOperatorFinishRetainedWalkthrough`, `TestOperatorFinishRouteWorker`, `TestOperatorStartToPRInChrome`, `TestOperatorFinishWalkthroughInChrome/decided-unread` are **PENDING-OUTSIDE**. Each new or changed top-level root is listed by name below. Every cmd race command carries the row-271 skip in `env.sh`. |
| store | Three focused pairs of RetainedSource, SuccessorClaim and RetryReady at B and M1. M2–M4 use the identical store test tree. Full suite plain/race uses only the controller's recorded fail sets. |
| daemon | Zero changed daemon test or production lines. Whole race duration and focused Chrome remain **PENDING — controller to measure** via `outside.sh`. Budget **+10 s**, whole package bound 900 s. |
| surfacepage | M4 adds one Node harness using the embedded script. Plain harness measured locally. Whole plain/race compares against recorded controller sets. |
| CI context | `scripts/verify_go.sh:162` sets 900 s. PR #786 race cmd 617.6 s, daemon 568.2 s, store 156.3 s. Merge race cmd 351.6 s, daemon 377.0 s. Cmd sprint ceiling **+12 s**, minimum of three paired package times. |

````text race-local-cmd
RACE_LOGS /Users/voightkampff/.ailang/state/world-iter469/plan-scratch/rt-race.M2.local.Ad0s7t
GO_LEG 1-base go test -count=1 -race -skip \^\(TestCLIAgainstSeToolsDaemon\|TestCLINoGenesisIsNoWorldHead\|TestDemoSeedApprovalPacket\|TestDemoSeedEndToEnd\|TestDemoSeedManifestReferences\|TestDemoSeedProofStage\|TestDemoSeedReadTestCheck\|TestDemoSeedRejectsToolReportRefusals\|TestDemoSeedRosterKindMismatchRefuses\|TestDemoSeedWhyNamedLinks\|TestMarketingStillRoutes\)\$ -timeout 12m -v -run \^\(TestOperatorFinishWorktreeFence\|TestOperatorFinishMalformedNumstat\|TestOperatorRunnerProcessHandoff\)\$ ./cmd/ailang-worldd/ load= 0:33  3 users, load averages: 6.93 6.80 6.81
--- PASS: TestOperatorFinishWorktreeFence (1.55s)
ok  	github.com/sunholo-data/ailang-world/cmd/ailang-worldd	3.522s
GO_LEG 1-stage go test -count=1 -race -skip \^\(TestCLIAgainstSeToolsDaemon\|TestCLINoGenesisIsNoWorldHead\|TestDemoSeedApprovalPacket\|TestDemoSeedEndToEnd\|TestDemoSeedManifestReferences\|TestDemoSeedProofStage\|TestDemoSeedReadTestCheck\|TestDemoSeedRejectsToolReportRefusals\|TestDemoSeedRosterKindMismatchRefuses\|TestDemoSeedWhyNamedLinks\|TestMarketingStillRoutes\)\$ -timeout 12m -v -run \^\(TestOperatorFinishWorktreeFence\|TestOperatorFinishMalformedNumstat\|TestOperatorRunnerProcessHandoff\)\$ ./cmd/ailang-worldd/ load= 0:34  3 users, load averages: 26.07 12.10 8.77
--- PASS: TestOperatorFinishMalformedNumstat (1.02s)
--- PASS: TestOperatorFinishWorktreeFence (1.04s)
--- PASS: TestOperatorRunnerProcessHandoff (6.10s)
ok  	github.com/sunholo-data/ailang-world/cmd/ailang-worldd	10.205s
RACE_PAIR 1 base=3.522 stage=10.205 delta=6.683
GO_LEG 2-base go test -count=1 -race -skip \^\(TestCLIAgainstSeToolsDaemon\|TestCLINoGenesisIsNoWorldHead\|TestDemoSeedApprovalPacket\|TestDemoSeedEndToEnd\|TestDemoSeedManifestReferences\|TestDemoSeedProofStage\|TestDemoSeedReadTestCheck\|TestDemoSeedRejectsToolReportRefusals\|TestDemoSeedRosterKindMismatchRefuses\|TestDemoSeedWhyNamedLinks\|TestMarketingStillRoutes\)\$ -timeout 12m -v -run \^\(TestOperatorFinishWorktreeFence\|TestOperatorFinishMalformedNumstat\|TestOperatorRunnerProcessHandoff\)\$ ./cmd/ailang-worldd/ load= 0:34  3 users, load averages: 24.32 12.18 8.84
--- PASS: TestOperatorFinishWorktreeFence (0.77s)
ok  	github.com/sunholo-data/ailang-world/cmd/ailang-worldd	2.598s
GO_LEG 2-stage go test -count=1 -race -skip \^\(TestCLIAgainstSeToolsDaemon\|TestCLINoGenesisIsNoWorldHead\|TestDemoSeedApprovalPacket\|TestDemoSeedEndToEnd\|TestDemoSeedManifestReferences\|TestDemoSeedProofStage\|TestDemoSeedReadTestCheck\|TestDemoSeedRejectsToolReportRefusals\|TestDemoSeedRosterKindMismatchRefuses\|TestDemoSeedWhyNamedLinks\|TestMarketingStillRoutes\)\$ -timeout 12m -v -run \^\(TestOperatorFinishWorktreeFence\|TestOperatorFinishMalformedNumstat\|TestOperatorRunnerProcessHandoff\)\$ ./cmd/ailang-worldd/ load= 0:34  3 users, load averages: 23.90 12.29 8.90
--- PASS: TestOperatorFinishMalformedNumstat (1.29s)
--- PASS: TestOperatorFinishWorktreeFence (1.05s)
--- PASS: TestOperatorRunnerProcessHandoff (4.82s)
ok  	github.com/sunholo-data/ailang-world/cmd/ailang-worldd	8.776s
RACE_PAIR 2 base=2.598 stage=8.776 delta=6.178
GO_LEG 3-base go test -count=1 -race -skip \^\(TestCLIAgainstSeToolsDaemon\|TestCLINoGenesisIsNoWorldHead\|TestDemoSeedApprovalPacket\|TestDemoSeedEndToEnd\|TestDemoSeedManifestReferences\|TestDemoSeedProofStage\|TestDemoSeedReadTestCheck\|TestDemoSeedRejectsToolReportRefusals\|TestDemoSeedRosterKindMismatchRefuses\|TestDemoSeedWhyNamedLinks\|TestMarketingStillRoutes\)\$ -timeout 12m -v -run \^\(TestOperatorFinishWorktreeFence\|TestOperatorFinishMalformedNumstat\|TestOperatorRunnerProcessHandoff\)\$ ./cmd/ailang-worldd/ load= 0:35  3 users, load averages: 24.29 12.96 9.20
--- PASS: TestOperatorFinishWorktreeFence (1.38s)
ok  	github.com/sunholo-data/ailang-world/cmd/ailang-worldd	3.030s
GO_LEG 3-stage go test -count=1 -race -skip \^\(TestCLIAgainstSeToolsDaemon\|TestCLINoGenesisIsNoWorldHead\|TestDemoSeedApprovalPacket\|TestDemoSeedEndToEnd\|TestDemoSeedManifestReferences\|TestDemoSeedProofStage\|TestDemoSeedReadTestCheck\|TestDemoSeedRejectsToolReportRefusals\|TestDemoSeedRosterKindMismatchRefuses\|TestDemoSeedWhyNamedLinks\|TestMarketingStillRoutes\)\$ -timeout 12m -v -run \^\(TestOperatorFinishWorktreeFence\|TestOperatorFinishMalformedNumstat\|TestOperatorRunnerProcessHandoff\)\$ ./cmd/ailang-worldd/ load= 0:35  3 users, load averages: 24.11 13.11 9.27
--- PASS: TestOperatorFinishMalformedNumstat (1.00s)
--- PASS: TestOperatorFinishWorktreeFence (1.04s)
--- PASS: TestOperatorRunnerProcessHandoff (5.16s)
ok  	github.com/sunholo-data/ailang-world/cmd/ailang-worldd	8.976s
RACE_PAIR 3 base=3.030 stage=8.976 delta=5.946
RACE_MIN_DELTA 5.946
````

````text race-standalone-runner
 0:29  3 users, load averages: 4.67 6.79 6.82
--- PASS: TestOperatorRunnerProcessHandoff (2.46s)
    --- PASS: TestOperatorRunnerProcessHandoff/after-exit (1.17s)
    --- PASS: TestOperatorRunnerProcessHandoff/after-kill (1.28s)
ok  	github.com/sunholo-data/ailang-world/cmd/ailang-worldd	4.100s
 0:29  3 users, load averages: 4.71 6.70 6.79
````

````text race-paired-store
GO_LEG 1-base go test -count=1 -race -timeout 12m -v -run \^\(TestOperatorFinishRetainedSource\|TestOperatorFinishSuccessorClaim\|TestOperatorFinishRetryReady\)\$ ./host/store/ load= 0:35  3 users, load averages: 25.05 13.88 9.61
--- PASS: TestOperatorFinishRetainedSource (15.75s)
--- PASS: TestOperatorFinishSuccessorClaim (2.79s)
--- PASS: TestOperatorFinishRetryReady (0.51s)
ok  	github.com/sunholo-data/ailang-world/host/store	20.802s
GO_LEG 1-stage go test -count=1 -race -timeout 12m -v -run \^\(TestOperatorFinishRetainedSource\|TestOperatorFinishSuccessorClaim\|TestOperatorFinishRetryReady\)\$ ./host/store/ load= 0:36  3 users, load averages: 24.58 15.08 10.23
--- PASS: TestOperatorFinishRetainedSource (10.65s)
--- PASS: TestOperatorFinishSuccessorClaim (0.76s)
--- PASS: TestOperatorFinishRetryReady (0.59s)
ok  	github.com/sunholo-data/ailang-world/host/store	13.543s
RACE_PAIR 1 base=20.802 stage=13.543 delta=-7.259
GO_LEG 2-base go test -count=1 -race -timeout 12m -v -run \^\(TestOperatorFinishRetainedSource\|TestOperatorFinishSuccessorClaim\|TestOperatorFinishRetryReady\)\$ ./host/store/ load= 0:36  3 users, load averages: 20.12 14.69 10.20
--- PASS: TestOperatorFinishRetainedSource (16.86s)
--- PASS: TestOperatorFinishSuccessorClaim (1.69s)
--- PASS: TestOperatorFinishRetryReady (0.57s)
ok  	github.com/sunholo-data/ailang-world/host/store	20.491s
GO_LEG 2-stage go test -count=1 -race -timeout 12m -v -run \^\(TestOperatorFinishRetainedSource\|TestOperatorFinishSuccessorClaim\|TestOperatorFinishRetryReady\)\$ ./host/store/ load= 0:36  3 users, load averages: 19.08 14.80 10.35
--- PASS: TestOperatorFinishRetainedSource (20.81s)
--- PASS: TestOperatorFinishSuccessorClaim (2.41s)
--- PASS: TestOperatorFinishRetryReady (2.29s)
ok  	github.com/sunholo-data/ailang-world/host/store	27.066s
RACE_PAIR 2 base=20.491 stage=27.066 delta=6.575
GO_LEG 3-base go test -count=1 -race -timeout 12m -v -run \^\(TestOperatorFinishRetainedSource\|TestOperatorFinishSuccessorClaim\|TestOperatorFinishRetryReady\)\$ ./host/store/ load= 0:37  3 users, load averages: 17.82 14.85 10.51
--- PASS: TestOperatorFinishRetainedSource (18.10s)
--- PASS: TestOperatorFinishSuccessorClaim (0.83s)
--- PASS: TestOperatorFinishRetryReady (0.30s)
ok  	github.com/sunholo-data/ailang-world/host/store	20.774s
GO_LEG 3-stage go test -count=1 -race -timeout 12m -v -run \^\(TestOperatorFinishRetainedSource\|TestOperatorFinishSuccessorClaim\|TestOperatorFinishRetryReady\)\$ ./host/store/ load= 0:37  3 users, load averages: 16.86 14.90 10.66
--- PASS: TestOperatorFinishRetainedSource (11.88s)
--- PASS: TestOperatorFinishSuccessorClaim (0.92s)
--- PASS: TestOperatorFinishRetryReady (0.66s)
ok  	github.com/sunholo-data/ailang-world/host/store	14.862s
RACE_PAIR 3 base=20.774 stage=14.862 delta=-5.912
RACE_MIN_DELTA -7.259
````

````text race-surfacepage
GO_LEG 1-base go test -count=1 -race -timeout 12m -v -run \^\(TestOperatorCardLinkAllowlist\|TestOperatorReviewDetachedLiveness\)\$ ./host/surfacepage/ load= 0:43  3 users, load averages: 4.80 7.97 8.72
--- PASS: TestOperatorCardLinkAllowlist (0.08s)
ok  	github.com/sunholo-data/ailang-world/host/surfacepage	1.615s
GO_LEG 1-stage go test -count=1 -race -timeout 12m -v -run \^\(TestOperatorCardLinkAllowlist\|TestOperatorReviewDetachedLiveness\)\$ ./host/surfacepage/ load= 0:43  3 users, load averages: 4.80 7.97 8.72
--- PASS: TestOperatorCardLinkAllowlist (0.08s)
--- PASS: TestOperatorReviewDetachedLiveness (0.10s)
ok  	github.com/sunholo-data/ailang-world/host/surfacepage	1.720s
RACE_PAIR 1 base=1.615 stage=1.720 delta=0.105
GO_LEG 2-base go test -count=1 -race -timeout 12m -v -run \^\(TestOperatorCardLinkAllowlist\|TestOperatorReviewDetachedLiveness\)\$ ./host/surfacepage/ load= 0:43  3 users, load averages: 6.53 8.23 8.81
--- PASS: TestOperatorCardLinkAllowlist (0.16s)
ok  	github.com/sunholo-data/ailang-world/host/surfacepage	1.589s
GO_LEG 2-stage go test -count=1 -race -timeout 12m -v -run \^\(TestOperatorCardLinkAllowlist\|TestOperatorReviewDetachedLiveness\)\$ ./host/surfacepage/ load= 0:43  3 users, load averages: 6.53 8.23 8.81
--- PASS: TestOperatorCardLinkAllowlist (0.05s)
--- PASS: TestOperatorReviewDetachedLiveness (0.07s)
ok  	github.com/sunholo-data/ailang-world/host/surfacepage	1.526s
RACE_PAIR 2 base=1.589 stage=1.526 delta=-0.063
GO_LEG 3-base go test -count=1 -race -timeout 12m -v -run \^\(TestOperatorCardLinkAllowlist\|TestOperatorReviewDetachedLiveness\)\$ ./host/surfacepage/ load= 0:43  3 users, load averages: 6.25 8.14 8.77
--- PASS: TestOperatorCardLinkAllowlist (0.08s)
ok  	github.com/sunholo-data/ailang-world/host/surfacepage	1.496s
GO_LEG 3-stage go test -count=1 -race -timeout 12m -v -run \^\(TestOperatorCardLinkAllowlist\|TestOperatorReviewDetachedLiveness\)\$ ./host/surfacepage/ load= 0:43  3 users, load averages: 7.35 8.34 8.84
--- PASS: TestOperatorCardLinkAllowlist (0.11s)
--- PASS: TestOperatorReviewDetachedLiveness (0.11s)
ok  	github.com/sunholo-data/ailang-world/host/surfacepage	1.727s
RACE_PAIR 3 base=1.496 stage=1.727 delta=0.231
RACE_MIN_DELTA -0.063
````

The controller's historical pair command uses an immutable pre-S11j export, ffc2a7aa. This compares the S11j addition against its actual prior tree. Stage budget pairs use bab76fa9 and the cumulative stage in that order. If the historical added time exceeds 12 s on those pairs, the controller returns the measured rows for fixture consolidation before dispatch. Current S11j controller minimum was within budget. The focused planning observations above neither use loopback nor substitute for the outside budget result.

````bash historical-and-stage-race
S="$HOME/.ailang/state/world-iter469/plan-scratch"
/bin/bash "$S/race-cmd.sh" "$S/rt-base" M1 history
for m in M1 M2 M3 M4; do /bin/bash "$S/race-cmd.sh" "$S/st-$m" "$m" budget || exit; done
````

````text base-recorded
Base SHA bab76fa924f02168e774e3db5a3685a2ff233cf7
BASE_FAILSETS /Users/voightkampff/.ailang/state/world-iter469/base
Reference /Users/voightkampff/.ailang/state/world-iter468/base
ALL_DONE group A for bab76fa924f02168e774e3db5a3685a2ff233cf7
ALL_DONE group B for bab76fa924f02168e774e3db5a3685a2ff233cf7
LEG store-plain rc=0 parser=0 timeouts=0 fails=0 secs=17
LEG store-race rc=0 parser=0 timeouts=0 fails=0 secs=69
LEG authority-plain rc=0 parser=0 timeouts=0 fails=0 secs=2
LEG agentrun-plain rc=0 parser=0 timeouts=0 fails=0 secs=16
LEG verbs-plain rc=0 parser=0 timeouts=0 fails=0 secs=1
LEG surfacepage-plain rc=0 parser=0 timeouts=0 fails=0 secs=4
LEG surfacepage-race rc=0 parser=0 timeouts=0 fails=0 secs=11
LEG checkrun-race rc=0 parser=0 timeouts=0 fails=0 secs=2
LEG worktree-race rc=0 parser=0 timeouts=0 fails=0 secs=8
LEG worktree-plain rc=0 parser=0 timeouts=0 fails=0 secs=6
LEG lawratchet-plain rc=0 parser=0 timeouts=0 fails=0 secs=1
LEG daemon-plain rc=1 parser=0 timeouts=0 fails=3 secs=394
LEG cmd-plain rc=1 parser=0 timeouts=0 fails=11 secs=397
LEG broker-plain rc=0 parser=0 timeouts=0 fails=0 secs=344
LEG verifygate-plain rc=1 parser=0 timeouts=0 fails=1 secs=270
LEG daemon-race rc=1 parser=0 timeouts=0 fails=4 secs=512
LEG cmd-race rc=0 parser=0 timeouts=0 fails=0 secs=625
````

### 1.4 Production callers

No production file has a content change. Every S11j §1.4 caller count is re-derived on each cumulative tree, including successor claim, carry, retained lookup and remedy. Original local commit, push dispatch and atomic record remain one production site each. No additional local or registry write has a production caller. The full census includes an injected call control, file-content change control and hook control.

````text callers-M4
CALLER_CENSUS_CONTROL put=1 record-observed=1 push-status=1 push-failure=1 carry=1
CALLERS request base=1 stage=1 want=1/1
CALLERS judge base=1 stage=1 want=1/1
CALLERS store-confirm base=1 stage=1 want=1/1
CALLERS claim base=2 stage=2 want=2/2
CALLERS private-entry base=1 stage=1 want=1/1
CALLERS local-commit base=1 stage=1 want=1/1
CALLERS attended-commit base=1 stage=1 want=1/1
CALLERS worktree-push base=1 stage=1 want=1/1
CALLERS worktree-push-isolated base=1 stage=1 want=1/1
CALLERS dispatch-push base=1 stage=1 want=1/1
CALLERS dispatch-label base=2 stage=2 want=2/2
CALLERS dispatch-view-pr base=2 stage=2 want=2/2
CALLERS dispatch-create-pr base=2 stage=2 want=2/2
CALLERS create-label-all base=2 stage=2 want=2/2
CALLERS view-pr-all base=2 stage=2 want=2/2
CALLERS create-pr-all base=2 stage=2 want=2/2
CALLERS finish-record base=1 stage=1 want=1/1
CALLERS finish-detach base=3 stage=3 want=3/3
CALLERS finish-revoke base=2 stage=2 want=2/2
CALLERS finish-revoke-seam base=2 stage=2 want=2/2
CALLERS finish-handler base=1 stage=1 want=1/1
CALLERS record-observed base=1 stage=1 want=1/1
CALLERS record-runner base=1 stage=1 want=1/1
CALLERS record-select base=1 stage=1 want=1/1
CALLERS record-dispatch-read base=2 stage=2 want=2/2
CALLERS record-receipt-write base=1 stage=1 want=1/1
CALLERS record-atomic-write base=1 stage=1 want=1/1
CALLERS v3-put base=2 stage=2 want=2/2
CALLERS v3-consume base=1 stage=1 want=1/1
CALLERS card-live-read base=1 stage=1 want=1/1
CALLERS card-live-guard base=3 stage=3 want=3/3
CALLERS card-link base=1 stage=1 want=1/1
CALLERS card-read base=7 stage=7 want=7/7
CALLERS card-select base=1 stage=1 want=1/1
CALLERS finish-select base=1 stage=1 want=1/1
CALLERS label-probe-site base=2 stage=2 want=2/2
CALLERS auth-prepare base=2 stage=2 want=2/2
CALLERS reusable-approval base=1 stage=1 want=1/1
CALLERS poll-verb base=2 stage=2 want=2/2
CALLERS recheck-verb base=2 stage=2 want=2/2
CALLERS decision-read-back base=2 stage=2 want=2/2
CALLERS live-runner base=13 stage=13 want=13/13
CALLERS push-reservation base=1 stage=1 want=1/1
CALLERS read-back-turn base=1 stage=1 want=1/1
CALLERS pre-dispatch-fence base=3 stage=3 want=3/3
CALLERS cancel-unstarted base=1 stage=1 want=1/1
CALLERS verb-request-read base=6 stage=6 want=6/6
CALLERS card-expiry base=1 stage=1 want=1/1
CALLERS expiry-turn base=1 stage=1 want=1/1
CALLERS confirm-href-writer base=1 stage=1 want=1/1
CALLERS confirm-href-template base=1 stage=1 want=1/1
CALLERS consume-finish base=1 stage=1 want=1/1
CALLERS finish-turn base=1 stage=1 want=1/1
CALLERS push-turn base=1 stage=1 want=1/1
CALLERS push-select base=1 stage=1 want=1/1
CALLERS push-begin base=1 stage=1 want=1/1
CALLERS push-observe base=2 stage=2 want=2/2
CALLERS step-observe base=4 stage=4 want=4/4
CALLERS remote-boundary base=3 stage=3 want=3/3
CALLERS remote-ref-parse base=2 stage=2 want=2/2
CALLERS runner-remote-turn base=1 stage=1 want=1/1
CALLERS remote-select base=1 stage=1 want=1/1
CALLERS remote-advance base=1 stage=1 want=1/1
CALLERS exact-ref-read base=2 stage=2 want=2/2
CALLERS verified-card base=3 stage=3 want=3/3
CALLERS episode-revoke-loop base=1 stage=1 want=1/1
CALLERS shared-revoke-loop base=2 stage=2 want=2/2
CALLERS authority-revoke base=3 stage=3 want=3/3
CALLERS cleanup-readback base=3 stage=3 want=3/3
CALLERS cleanup-runner base=1 stage=1 want=1/1
CALLERS cleanup-select base=1 stage=1 want=1/1
CALLERS cleanup-freeze base=1 stage=1 want=1/1
CALLERS cleanup-advance base=1 stage=1 want=1/1
CALLERS cleanup-terminal base=1 stage=1 want=1/1
CALLERS cleanup-sessions base=1 stage=1 want=1/1
CALLERS cleanup-head base=2 stage=2 want=2/2
CALLERS cleanup-state-site base=1 stage=1 want=1/1
CALLERS push-status base=4 stage=4 want=4/4
CALLERS card-expiry-state-site base=1 stage=1 want=1/1
CALLERS admitted-expiry-predicate base=2 stage=2 want=2/2
CALLERS fail-push-turn base=1 stage=1 want=1/1
CALLERS fail-push-write base=1 stage=1 want=1/1
CALLERS fail-push-state-site base=1 stage=1 want=1/1
CALLERS terminal-evidence-predicate base=3 stage=3 want=3/3
CALLERS successor-claim base=1 stage=1 want=1/1
CALLERS successor-carry base=1 stage=1 want=1/1
CALLERS retained-source base=3 stage=3 want=3/3
CALLERS successor-remedy base=2 stage=2 want=2/2
CALLERS production-files-changed stage=0 want=0 control=1
CALLERS production-test-hooks added=0 want=0 control=1
SUBPROCESS_AND_CONTEXT_ROOTS_IDENTICAL 90
ISOLATED_RUN_SITES base=4 stage=4
VIEW_PR_DEFINITIONS 1
CALLER_CENSUS_OK
````

### 1.5 Decisions and premises, settled first

| Decision or premise | Measurement and implementation |
|---|---|
| Dirty conflicting source | `host/store/operator_finish_successor.go:43–52,136–159` selects a committed terminal boundary and returns Conflict for an unproven effect. `cmd/ailang-worldd/operator_finish_successor.go:12–21` permits ordinary `frozen` only on Missing. In the unmodified production probe, an attributed tracked edit with a conflicting committed terminal action produced an admissible ordinary review from `frozen` and Review + Conflict from `freshReview`. The real mux recorder probe passed. No production defect reproduced. The full listener fixture is PENDING-OUTSIDE. Design §3.1 :83–85 and §4.3 :144–148 bind reviewed inputs and reconciliation. |
| Signed report drift | `operator_finish_runner.go:135–147,357–361` hashes the actual report and uses a narrower compatibility predicate for predecessor pins. `operator_finish_successor.go:53–74` checks the current full manifest after claim, before `operator_finish_card.go:112–130` draws/links the card. Only the report changes in the row, via the fixture report's call count. |
| Base and configuration | `operator_finish_manifest.go:69–75` resolves the pinned base ref to a commit. `operator_finish_successor.go:29–35` independently checks clean paths, config bytes and the base. `operator_finish_tree.go:125–160,319–337` validates configuration and commit shape in separate steps. The new config is allowed syntax with a different digest. It does not change remote URL or worktree policy. F6 compares the successor digest at `operator_finish_readback.go:114–133`. |
| False independent phase premise | A reserved commit has a NULL receipt by `host/store/operator_schema.sql:48–61`. The journal decodes SHA only for observed at `host/store/operator_finish.go:67–78`. A bona fide carried successor binds a real 40-hex source SHA at `operator_finish_successor.go:106–110,131–132,179–195`. Dropping only the local phase check at `cmd/ailang-worldd/operator_finish_local.go:100–104` still refuses reserved via the SHA condition. The double and two single controls are pending on the named private-entry row. A wrong observed SHA uses the actual base commit and isolates the other guard. |
| Carried evidence checks | `host/store/operator_finish_successor.go:189–195` writes observed v2 under the new owner. `host/store/operator_finish.go:50–78,102–110` exposes the recorded commit owner and additional reserved check separately, so a post-carry fault can isolate each `verifyRetainedFinish` guard. The body still contains the original exact observed checks. |
| False older-remedy premise | Two separately signed and terminally expired actions in one episode measured locally, the newer selected and remedy eligible, the older withheld. Removing the action ID comparison reproduced the store defect in mutation only. Both surfaces call that same method at `operator_finish_runner.go:419–421` and `host/daemon/surface_operator_read.go:178–180`. The full CLI and old-card GET projection after the second expiry is PENDING-OUTSIDE. A live newer catalogue and the old row are different inputs. |
| Track-only changes | `operator_finish_tree.go:199–213,240–255` reads NUL numstat with refresh disabled. Both changed file mode and a deleted tracked file generate a dirty entry in real Git 2.54.0. Ordinary review can describe a deliberate dirty tree, while ordinary signed inputs drift refuses in `operator_finish_local.go:68–73`. Retained review refuses dirtiness at :29–31 of the successor file. |
| Runner lifetime and lock | Design §2.2 :67–72, §3.1 :84–85, §3.2 :91–101, §3.3 :108–117 and §6 :337–341. `operator_runner.go:47–65,80–88,215–225` holds kernel exclusivity separately from heartbeat. `host/store/operator_episode_lock.go:12–44` uses the canonical credentials-adjacent lock. `host/store/operator_runner.go:22–28,44–69` makes heartbeat expiry a read/admission condition and advances generation when a new owner publishes. `host/store/operator_cas.go:132–165` enforces the confirmed-state, deadline and live-owner CAS. `operator_finish_card.go:60–65,139–145` distinguishes the writer's live generation from the action's durable owner. Recovery observes the old nonce's exact step using `operator_finish_local.go:216–230` and `host/store/operator_steps.go:44–64`. |
| False store-handle and startup premises | M2's first prototype held a writer open across `runnerWrite` and got “another process already holds the writer lock”. The production seam uses read-only handles and scoped writes (`operator_finish_runner.go:181–186,290–305`, `operator_runner.go:290–296`). The finished fixture uses the same seams. It avoids `runnerTick`'s normal one-second budget and the service handshake/revoke paths that make `TestOperatorServiceStartup` and `TestSessionRevokeByEpisode` load-sensitive. |
| Subprocess and session controls | Broker walks `host` and `cmd` but skips `_test.go` at `host/broker/registry_publish_test.go:1085–1125`. Its scan-only selector ran the real top-level census and positive child-env control, 15 sites in 14 files. The full driver runs separately outside because the first driver uses a listener (:1264–1278). `cmd/ailang-worldd/session_budget_test.go:9–23` reads only `session.go`. Re-exec follows `session_pty_test.go:26–51` and avoids a production driver entry. Cmd test-only environment is constructed from scratch. |
| False browser PR refresh premise | `host/surfacepage/operator/card.js:62–85` refreshes status and the report/confirm links. The actual PR anchor is server-rendered at `host/daemon/surface_operator_read.go:87,169–172`. M3 reloads the same durable card URL after read-back. M4 observes already-decided V3 while still unread at :147–153. |
| Scope, schema and laws | Schema 10 already admits owned `checks`, `commit`, `v3-card`, `push`, `pull-request`, `record` and `cleanup` reservations and observations (`host/store/operator_schema.sql:12–32,48–61`). All use existing writers and state transitions. Credentials user_version remains 11. No migration or serve restart. Zero sketch lines change. The lifecycle drift test enumerates `countAllowed` (`operatoraction.ail:251–258`) as start **13**, finish **11**, launch **0**. Derivation bindings and `scripts/verify_ail.sh:628–631` pins stay fixed. No pure export or exemption added. |
| Reviewed remote and record anchors | Design §5.4 :244–282 and W17 :712–717 pin production GitHub read-back fields. W21 :736–741 and W28 :778–783 explain the operator-proof and existing registry primitives. Current `operator_finish_remote.go:110–123,175–199` reserves and observes one PR, `operator_finish_record.go:70–133` records and re-reads both heads, and `host/daemon/episode_finish.go:161–171` validates the observed phase and proof. M3 exercises those layers. |
| Fixture history | The base route fixture's `/v1/commit` fake returns a selected head (`operator_finish_route_test.go:217–231`). In M1, original `seedRetainedFinishHistory` calls `store.Open`, `PutWorld`, `SelectHead` and `Commit` before the daemon takes its writer, so successor checks read actual World history. M3 ordinary start uses that existing check transport seam and the actual daemon for canonical approvals, V3 world objects and committing the final registry heads. |

## 2. Milestones and gates

| Milestone | Increment | Acceptance |
|---|---:|---|
| M1 | 343 | Exact judge reproduction, named rows, both reachability measurements, race pairs and both single controls for each double. Production Go diff empty. |
| M2 | 381 | Two fixture processes, explicit control pipe, clean exit and SIGKILL handoff, same old step owner and one observed commit. Two kernel lock mutants and stale owner mutant die. |
| M3 | 313 | One real browser, one headless fake start, start reply dropped then reconnect, same episode finish, a lost PR create reply reconciled read-only, exact PR anchor after card reopen, one registry record and cleanup. Outside Chrome pairs and two named mutants. |
| M4 | 74 | First Enter evidence, truthful fixture comment, decided/unread Chrome row, and served-app liveness double under Node. |

## 3. Operator output

Zero product, asset, golden or QUICKSTART changed lines. The printed successor remedy in `docs/QUICKSTART.md` is executed as printed by `TestOperatorFinishRetainedWalkthrough`. The ordinary browser start and finish fixtures execute the documented input in `TestOperatorStartWalkthroughInChrome` and `TestOperatorFinishWalkthroughInChrome`. M3 drives the same start/finish commands and the existing PR link handler. The newer terminal action alone shows the same existing remedy, and the older terminal action still shows its own retained status. M2 adds no status event to the service.

````text before
Retained evidence verified; request a fresh finish review in the World bar.
````

````text after
Retained evidence verified; request a fresh finish review in the World bar.
````

## 4. Acceptance, timing and fail sets

Fast acceptance uses the local selector whitelist, sticky temp roots, the action-law tests, surfacepage tests under pinned Node, store and lawratchet. Compile, Apple and Linux vet, and gofmt have separate rc artifacts. Real listener and Chrome legs are **UNINFORMATIVE UNDER SANDBOX**. Pre-executor validation runs exact edits and selector cases outside. The M1 store and Git rows and M2 process rows do run in the workspace sandbox.

Treat each outside invocation as its own controller job. The iteration-468 record at :2798 reports the two-hour process budget on a combined outside batch.

````bash outside-gates
S="$HOME/.ailang/state/world-iter469/plan-scratch"
/bin/bash "$S/outside.sh" "$S/st-M1" M1 focused
/bin/bash "$S/outside.sh" "$S/st-M2" M2 focused
/bin/bash "$S/outside.sh" "$S/st-M3" M3 focused
/bin/bash "$S/outside.sh" "$S/st-M4" M4 focused
/bin/bash "$S/outside.sh" "$S/st-M1" M1 chrome
/bin/bash "$S/outside.sh" "$S/st-M2" M2 chrome
/bin/bash "$S/outside.sh" "$S/st-M3" M3 chrome
/bin/bash "$S/outside.sh" "$S/st-M4" M4 chrome
/bin/bash "$S/outside.sh" "$S/st-M4" M4 whole
````

Whole cmd and daemon are **PENDING — controller to measure**. Exact legs, in the short isolated env loaded from `env.sh`:

````bash whole-cmd-daemon
S="$HOME/.ailang/state/world-iter469/plan-scratch"
source "$S/env.sh"
cd "$S/st-M4" || exit
short_run 2900 go test -count=1 -timeout 45m ./cmd/ailang-worldd/
short_run 2900 go test -count=1 -race -skip "$CMD_SKIP" -timeout 45m ./cmd/ailang-worldd/
short_run 2900 go test -count=1 -timeout 45m ./host/daemon/
short_run 2900 go test -count=1 -race -timeout 45m ./host/daemon/
````

Whole comparisons run through `outside.sh whole`, which uses the controller's recorded `bab76fa9` sets under `$HOME/.ailang/state/world-iter469/base` and requires both baseline completion markers. Base test failures remain known reds. A missing parser firing control, an empty fail set on a nonzero process rc, compile failure and timeout are instrument failures. A passing leg can have no FAIL SET OK line. Chrome uses three paired readings against base for the affected browser inventory, plus the added start-to-PR row on M3/M4. The former S11j browser suites are the base side's control. CI's `WORLD_CHROME` count is 0 and the `go test` positive control is 10.

## 5. Branch traces and mutation gates

### 5.1 M1 — judge-468 carries

| Judge ID | Named row and assertion | Disposition |
|---|---|---|
| `cmd-missing-failopen` | `TestOperatorFinishRetainedWalkthrough/conflicting-dirty-boundary` must return both Review and Conflict. Ordinary fallback fits an attributed dirty file. | Exact edit count/hash verified at B. Original judge selector and named mutation PENDING-OUTSIDE. Unmutated real-mux probe refused. |
| `cmd-deepequal-v2` | `TestOperatorFinishRetainedWalkthrough/issue-report-drift` refuses Review after real sign and claim. | PENDING-OUTSIDE. `cmd-deepequal` without `-v2` was the judge's noncompiling attempt. |
| `cmd-base` | `TestOperatorFinishRetainedWalkthrough/moved-base` refuses Fence with changed existing base ref, real retained HEAD unchanged. | Exact original and named row PENDING-OUTSIDE. |
| `cmd-clean-config` | `TestOperatorFinishRetainedWalkthrough/review-config` refuses Fence when valid Git config bytes drift. | PENDING-OUTSIDE. |
| `readback-config` | `TestOperatorFinishRetainedWalkthrough/new-card-authorized/config-before-readback` refuses F6 with no push reservation. | PENDING-OUTSIDE. |
| `cmd-journal-owner` | `TestOperatorFinishRetainedWalkthrough/carried-owner` refuses JournalBody on observed commit recorded to another owner. | PENDING-OUTSIDE. |
| `cmd-journal-open` | `TestOperatorFinishRetainedWalkthrough/carried-open-check` refuses JournalBody despite an intact observed check sequence. | PENDING-OUTSIDE. |
| `local-sha` | `TestOperatorFinishRetainedWalkthrough/local-receipt-sha` refuses Uncertain at the signed private entry. | PENDING-OUTSIDE. |
| `local-phase` | `TestOperatorFinishRetainedWalkthrough/local-reserved-phase` refuses Uncertain. `local-sha-on-reserved-live` separately removes SHA. `local-phase-sha-double` removes both. | PENDING-OUTSIDE, planned equivalence from the SHA fence at `operator_finish_local.go:101` and the reserved decode at `host/store/operator_finish.go:71–78`. |
| `retry-action-id` | `TestOperatorFinishRetryReady/newest-terminal-action` with two real signed terminal actions. Newer remedy true and older false, evidence unchanged. `retry-action-id-cli-card` drives the same refusal through both displays. | Exact judge edit SURVIVED at B, local store row KILLED. Projection row PENDING-OUTSIDE. |
| `last-kind` | `TestOperatorFinishRetainedSource/expired/last-kind-boundary`. Two unchanged original receipts and their identities remain, kinds exchanged. It refuses Conflict. | Exact edit SURVIVED at B. EQUIVALENT-PROVEN by `last-kind-double`. Earlier-kind fence `host/store/operator_finish_successor.go:113–117` blocks the last-kind single because the source selector at :46 requires a commit. Earlier-kind single also survives. |
| `tree-fields` | `TestOperatorFinishMalformedNumstat/missing-fields`. Run real Git, remove its field boundaries only on numstat, require Fence and zero result. | Original judge selector PENDING-OUTSIDE. KILLED locally at the named sandbox-safe test. With the guard removed, the recovered index panic is the first failing assertion. |
| `tree-modeonly` | `TestOperatorFinishRetainedWalkthrough/tracked-mode` and `.../tracked-deletion`. Expected modes `100755` and `0`; retained Fence, ordinary Review on signed input drift and unchanged tracked/administrative state. | Both named rows and original judge selector PENDING-OUTSIDE. |

Refusal snapshots include Git HEAD, refs, index and pointer/admin files, file modes, World and credentials DBs and sidecars, projected status and action/check/receipt/counter rows, the relevant bare refs and fake gh log. The snapshot takes baseline after deliberate fixture corruption and excludes only the fixture's restoration. For the malformed-numstat private snapshot there is no remote or gh tool and the seam observes zero dispatch/check/record calls.

### 5.2 M2, M3 and M4 — Branch traces

| ID | Selector printed by `go test -v` | Test and assertion |
|---|---|---|
| `m2-runner-lock` | `TestOperatorRunnerProcessHandoff/after-exit` | Runner lock Busy on process B while A lives. KILLED. |
| `m2-episode-lock` | `TestOperatorRunnerProcessHandoff/after-exit` | Separate episode lock Busy while A lives. KILLED. |
| `m2-live-owner` | `TestOperatorRunnerProcessHandoff/after-kill` | Old lease rejected at real `liveRunner` after B publishes a fresh nonce and generation. KILLED. |
| `m2-must-live` | `TestOperatorRunnerProcessHandoff/after-kill` | A changed comment survives. |
| `m3-exact-pr-link` | `TestOperatorStartToPRInChrome/lost-reply-reconnect` | Wrong otherwise-renderable PR anchor fails exact DOM href after canonical record and cleanup. PENDING-OUTSIDE. |
| `m3-lost-pr-readback` | `TestOperatorStartToPRInChrome/lost-reply-reconnect` | Removing the dispatched v2 reconciliation arm fails the phase change on the named row. PENDING-OUTSIDE. |
| `m3-must-live` | `TestOperatorStartToPRInChrome/lost-reply-reconnect` | A changed comment survives. PENDING-OUTSIDE. |
| `j-daemon-outcome-guard` | `TestOperatorFinishWalkthroughInChrome/decided-unread` | A committed approved but unread V3 card has no clickable confirm link, zero push and no state change. PENDING-OUTSIDE. |
| `j-app-live-noconnected` | `TestOperatorReviewDetachedLiveness/detached-and-superseded` | Guard `current()` still blocks a superseded control, and `el.isConnected` separately blocks its detached element. Both singles survive, the double sends a request and dies. EQUIVALENT-PROVEN on this double-fenced input only. `host/surfacepage/app/app.js:1979–1994,4359–4375`. |

M2 A and B re-exec the test binary with isolated env and no external command path. A acquires both locks, publishes, claims by signed-action CAS, makes the one real commit and pauses after writing the Git effect while the SQLite reservation is unobserved. B probes both locks using its test clock eleven seconds ahead, still while A is alive. Pipe EOF and Wait prove a normal A exit. SIGKILL and the exact wait status prove the second lifetime boundary. B acquires both locks, writes a new heartbeat and attempts stale-owner and duplicate-claim controls. B observes the exact commit via the production inspector under A's durable action/step nonce. A second observation conflicts and leaves state unchanged. The parent tests the exact Git count, action generation, version, SHA and remote refs. The test owns both processes and runs cleanup for both on any failure. No wall-clock progression is used for scheduling.

### 5.3 Equivalence, controls and outside fixture audit

| Pending rows | Concrete fixture dependency |
|---|---|
| Original judge selectors `TestOperatorFinishRetainedWalkthrough`, `TestOperatorFinishRouteWorker` | Each constructs its own real migration, temp local bare clone, fake tools and real HTTP listener. The original source under mutation is assembled from B export. No mutant adds a fixture dependency. The source replacements are read-only imports from the judge. |
| M1 conflicting-dirty-boundary, moved-base, review-config | The route constructor creates `x.change` and the recorded report names that exact path. Initial preparation commits it. The first terminal action expires without authorizing any push, and its observed commit and V3 receipt stay. Marking that source failed without no-send proof makes Conflict. The base ref is verified as present and stays an existing commit on both sides of the temporary `update-ref`. Config is the linked common-dir's actual allowed config. |
| M1 tracked-mode and tracked-deletion | `git ls-files` must list the fixture file. A clean saved tree is derived from the exact retained HEAD. The file is nonexecutable before the mode-only edit. Restoration uses bytes and original permission. Both HEAD and index stay untouched. |
| M1 issue-report-drift, carried-owner, carried-open-check, local-receipt-sha, local-reserved-phase | Existing predecessor commits and first signed V3 card are minted by the real route. The successor is separately reviewed, confirmed and claimed, so carried commit/check rows are actually present. Report update changes only the digest ignored by the predecessor comparison. `checks:01` is free because the fixture has exactly one observed check. The observed wrong SHA is the real pinned base object. The reserved phase row clears the receipt as schema requires. |
| M1 config-before-readback | The outer authorizing row confirms a real V3 request and marks exactly its request/decision object paths for the runner. `finishFixtureRow` keeps continuation available when a later row is selected. Setup saves a read-only allowed config and restores it before the positive reservation. |
| M1 newest-terminal-remedy | First card remains terminal. The successor authorizes its own v1 push reservation and expires before dispatch. The live catalogue is refreshed at that second expiry with the current source, and both CLI and card use the same credentials file and clock. The real store fixture independently constructs this sequence. |
| M1 must-live | `post-check-report` already verifies history and re-derivation with live prior rows and real Git. The source comment edit has a unique anchor. |
| M3 named rows | Script starts through the actual browser at one daemon origin, then the same served episode has one signed manifest and V3 approval. The approved remote URL is rewritten only in fixture Git argv to the temp bare repo. Its episode branch starts absent. The observed ref is the approved committed SHA. Fake gh emits the original terminal decoder's `finishPRFields` shape at `episode_finish_dispatch.go:116–136,140–176`, using exact title/body, scope, SHA and identity. The fixture records creation independently of its failed subprocess output. The real daemon records with the same signed V3 decision and reads back both registry heads. |
| M4 decided-unread | A real approved V3 row is committed by the virtual authenticator, with push count zero and no runner turn between approval and reload. The same browser origin and linked action card are opened. The real server renders the hidden control without an href, and the real card script preserves that state on a status read. |

The retained walkthrough passed as a scratch-only in-process diagnostic with the real mux, Git, signed requests and stores. The M3 start-to-record diagnostic likewise drove that mux with repo SSH fixture signatures, through one lost fake PR result and cleanup. The shipped Chrome and listener rows use actual listeners and stay PENDING-OUTSIDE. The separate scratch diagnostics do not grant mutation credit. All fifteen M1 in-process mutation probes matched their expected local diagnostic rc and signature, including both singles and the local-phase double. See `mux-probe-mutants.out`. Its verdicts are probe evidence only.

### 5.4 Existing tests and helpers edited

| Milestone | Existing file | Change |
|---|---|---|
| M1 | `cmd/ailang-worldd/operator_finish_retained_test.go` | Add the per-guard rows in the existing workflow, capture modes and base refs, and preserve the positive authorization prerequisite through exact narrow selectors. |
| M1 | `cmd/ailang-worldd/operator_finish_tree_test.go` | Add malformed-numstat row and real tracked Git control. Existing tests unchanged. |
| M1 | `host/store/operator_finish_successor_test.go` | Add two terminal-action coverage and exchanged-kind double fixture. Existing rows unchanged. |
| M3 | `cmd/ailang-worldd/operator_finish_route_test.go` | Extract continuation of real launch into existing or newly created daemon server. Default listener, mock check transport and effect assertions stay in place. |
| M4 | `cmd/ailang-worldd/operator_finish_route_test.go` | Correct the S10e fixture's legacy comment. |
| M4 | `cmd/ailang-worldd/operator_finish_chrome_test.go` | Capture first Enter input/focus/request evidence, require ready DOM, add approved-but-unread browser row. All earlier status, expiry, proof and replay assertions remain. |
| M4 | `host/surfacepage/operator_test.go` | Add the detached-and-superseded row using the existing Node script runner and its live control. |

New commit-creating test calls use `-c user.name=Fixture -c user.email=fixture@invalid`. The table records the existing fixture identities too.

| Fixture | Command and identity |
|---|---|
| M1 malformed numstat | New `git -C "$WT" -c user.name=Fixture -c user.email=fixture@invalid commit -qm tracked`. |
| M1 tree and M2 parent | Existing `newFinishFixture` initial `commit --allow-empty -qm base`, `episode_finish_test.go:79`, same explicit identity. |
| M1 retained walkthrough | Existing alternate-HEAD `commit-tree tree -p signed-head -F -`, `operator_finish_retained_test.go:268–270` at B, with same `-c` flags plus exact reviewed author/committer env. |
| M2 and M3 runner closure | The existing production `operatorFinishGit.commit` at `operator_finish_tree.go:355–374` is the activity under test. It sets a signed fixture committer and `codex via AILANG World <ailang-world@invalid>` in the isolated env. No new test-side `commit-tree` call. |
| M3 construction and existing route guards | The inherited `session_new_test.go:43` initial commit passes `-c user.name=se -c user.email=se@example.invalid`. The inherited `preset_test.go:57` feature commit passes `-c user.name=test -c user.email=test@example.invalid`. Existing push guard creates an unrelated object using Fixture/fixture@invalid at `operator_finish_push_test.go:62`. New Git wrappers and update-ref setup create no commits. |

### 5.5 Stem selectors and asset inventories

`stem-inventory.py` derives roots from touched stems and reads of QUICKSTART, golden and pinned assets, CSP, app/card scripts and finish output. All roots in the stem check input are package/test pairs. The fabricated selector is absent. Full stem and asset inventory applies at each stage. The first fence records the final touched file matches and exact selector groups. The compile-only selector check found 364/364 roots across six packages. The other stage inventories are in scratch.

````text stem-M4
FILE cmd/ailang-worldd/operator_finish_chrome_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishMalformedNumstat TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRetainedWalkthrough TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_retained_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishMalformedNumstat TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRetainedWalkthrough TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_route_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishMalformedNumstat TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRetainedWalkthrough TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_tree_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishMalformedNumstat TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRetainedWalkthrough TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_runner_process_test.go TestOperatorRunnerFixtureProcess TestOperatorRunnerProcessHandoff
FILE cmd/ailang-worldd/operator_start_finish_chrome_test.go TestOperatorStartToPRInChrome
FILE host/store/operator_finish_successor_test.go TestCommitFinishRecord TestFailOperatorFinishPush TestNextOperatorFinishCard TestOperatorFinishAdmittedExpiry TestOperatorFinishCardExpiry TestOperatorFinishCardLink TestOperatorFinishCleanupCAS TestOperatorFinishCompletedLaunch TestOperatorFinishExpiryDispatchRace TestOperatorFinishLinkedCard TestOperatorFinishLinkedCardSchema9 TestOperatorFinishPushDispatch TestOperatorFinishPushReservation TestOperatorFinishPushStatus TestOperatorFinishReadiness TestOperatorFinishRemoteSteps TestOperatorFinishRetainedSource TestOperatorFinishRetryReady TestOperatorFinishSuccessorClaim TestOperatorFinishTerminalEvidence TestPutLinkedVerbRequest
FILE host/surfacepage/operator_test.go TestOperatorBarStartReview TestOperatorCardLinkAllowlist TestOperatorCardStatusDisconnected TestOperatorDuplicateTap TestOperatorFinishBarReview TestOperatorLinkAllowlist TestOperatorLiteralTask TestOperatorOtherVerbParity TestOperatorPanelLatest TestOperatorPanelNetwork TestOperatorReconnect TestOperatorReviewDetachedLiveness
NEGATIVE TestEpisodeFinishFabricatedS11k MISSING
SELECT cmd/ailang-worldd TestAwaitVerbConfirmationEnds|TestCLICredentialWriterSites|TestCanonicalFinishArgv|TestConfirmPageConfirmsWithAPasskeyInChrome|TestConfirmPageShowsTheFinishPromptInChrome|TestDemoPublishManifestAbsent|TestDemoSeedApprovalBudgetControl|TestDemoSeedApprovalControls|TestDemoSeedApprovalPacket|TestDemoSeedAuthenticatedCommits|TestDemoSeedCommitFailures|TestDemoSeedEndToEnd|TestDemoSeedHelpPreparation|TestDemoSeedM4bBoundaryControls|TestDemoSeedManifestReferences|TestDemoSeedPacketControls|TestDemoSeedPacketObjectControls|TestDemoSeedPreflightRefusals|TestDemoSeedProofStage|TestDemoSeedReadTestCheck|TestDemoSeedRejectsToolReportRefusals|TestDemoSeedRequiredIdentities|TestDemoSeedRosterKindMismatchRefuses|TestDemoSeedRosterPageControls|TestDemoSeedToolGuardControls|TestDemoSeedWhyNamedLinks|TestEpisodeFinishApprovalReuse|TestEpisodeFinishAttributionCommitDryRunAC5AC6|TestEpisodeFinishBytesAC8|TestEpisodeFinishChangeBaseNewestFirstParent|TestEpisodeFinishChecksAC3|TestEpisodeFinishCredentialsMismatch|TestEpisodeFinishDeclineAC7|TestEpisodeFinishDetachAfterRecord|TestEpisodeFinishDetachedPushFailedRefuses|TestEpisodeFinishDispatchAC9AC11AC12|TestEpisodeFinishFenceAC1|TestEpisodeFinishFinishedRerun|TestEpisodeFinishFixupBranchMovedRefuses|TestEpisodeFinishFixupKilledAfterCommitNotFinished|TestEpisodeFinishFixupReattach|TestEpisodeFinishFixupRound|TestEpisodeFinishHelp|TestEpisodeFinishInfersPresetFromStartRecord|TestEpisodeFinishOutcomesAC10|TestEpisodeFinishProtected|TestEpisodeFinishRecordFailureKeepsSession|TestEpisodeFinishRerunAC10|TestEpisodeFinishResumeAC13|TestEpisodeFinishResumeGuards|TestEpisodeFinishReuseTermsEach|TestEpisodeFinishRevokeFailureF10|TestEpisodeFinishRevokeRealErrorIsF10|TestEpisodeFinishStaleRoundBodyRefused|TestEpisodeFinishUnsandboxedAC4|TestEpisodeFinishValidationAC2|TestFinishConfirmOnSurfaceDispatchesTheNamedDecision|TestFinishConfirmOnSurfaceInChrome|TestFinishConfirmOnSurfaceKeepsTheCommit|TestFinishConfirmOnSurfaceOpensThePR|TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision|TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck|TestFinishConfirmOnSurfaceRefusesBeforeTheStore|TestFinishConfirmOnSurfaceRerunsAndTypedPrompt|TestFinishConfirmOnSurfaceResumeReusesTheApproval|TestFinishMarkdownCLIRefusalsLoopback|TestFinishMarkdownOrderCapAndAC5|TestFinishProductionGHArgv|TestFinishProductionGHIdentity|TestFinishPromptIsTheGolden|TestFinishRepository|TestFinishRevokeSessionIDs|TestFinishSharedScrubVectors|TestFinishVerbRequestFields|TestMarketingDocumentedServeSelectsStill|TestOperatorCommitFailed|TestOperatorCommitFailureInputRecheck|TestOperatorCommitIdentity|TestOperatorCommitReconcile|TestOperatorCommitReservationFence|TestOperatorCommitResumeReserved|TestOperatorFakePresetEligibility|TestOperatorFileAllowanceOrigin|TestOperatorFilePublicationAdmission|TestOperatorFileReadbackMetadata|TestOperatorFilesReconcile|TestOperatorFinishAuth|TestOperatorFinishAuthInstall|TestOperatorFinishBodyChecks|TestOperatorFinishCaptureBounds|TestOperatorFinishCardState|TestOperatorFinishChecks|TestOperatorFinishCleanupCredentialFreeze|TestOperatorFinishCleanupFences|TestOperatorFinishConfigReplacement|TestOperatorFinishF1|TestOperatorFinishJournalOnce|TestOperatorFinishMalformedNumstat|TestOperatorFinishManifestCapture|TestOperatorFinishNoProof|TestOperatorFinishPrep|TestOperatorFinishPrepExpiry|TestOperatorFinishProofScope|TestOperatorFinishPushChildLock|TestOperatorFinishReadReplacement|TestOperatorFinishReadiness|TestOperatorFinishReadyRoute|TestOperatorFinishResumeEvidence|TestOperatorFinishRetainedWalkthrough|TestOperatorFinishRouteWorker|TestOperatorFinishStale|TestOperatorFinishSuccessorAdmissionRefused|TestOperatorFinishTTYParity|TestOperatorFinishToolPins|TestOperatorFinishUnsandboxed|TestOperatorFinishVerbArgv|TestOperatorFinishWalkthroughInChrome|TestOperatorFinishWorktreeFence|TestOperatorFinishWorldEvidence|TestOperatorMintRecovery|TestOperatorMintRecoveryArgs|TestOperatorMintRecoveryLockedRead|TestOperatorMintTokenReadback|TestOperatorProductionDeadlines|TestOperatorRunnerFixtureProcess|TestOperatorRunnerProcessHandoff|TestOperatorStartCollisions|TestOperatorStartOnce|TestOperatorStartToPRInChrome|TestOperatorStartWalkthroughInChrome|TestOperatorWorktreeDispositionCAS|TestOperatorWorktreeWindow|TestPasskeyFixtureGeneratorRefuses|TestPasskeyPageRecordsTheFixtures|TestPollVerbRequestRechecks|TestPresetCheckMatcherUsesProfileGrammarAndTimeout|TestPresetDeclineAndNoTerminal|TestPresetDerivedCollisionsAndExistingBranch|TestPresetInitSeToolsModeAndModel|TestPresetRefusalsBeforeDaemon|TestPresetSharedGraderVectors|TestPresetStartLocalBaseAndPinnedHistory|TestPresetVerbsAndService|TestProfileInitAilangAndLifecycle|TestProfileInitGoRepo|TestProfileInitHelp|TestProfileInitPackageJSON|TestProfileInitPythonUvRepo|TestProfileInitQuickstartLineMatchesTheCLI|TestProfileInitRefusals|TestProfileInitShapesMatchTheMeasuredProfiles|TestProfileInitWritesNothingWhenACommandIsNotInItsToolchain|TestProfileInitWritesOnceExclusively|TestPutFinishVerbRequestRefusals|TestQuickstartAttendedStepsBoxMatchesSection9|TestQuickstartRunnerMintRecovery|TestQuickstartSection10FlagsMatchTheCLI|TestQuickstartSection11FlagsMatchTheCLI|TestQuickstartSection18CardMatchesThePage|TestQuickstartSection18FlagsMatchTheCLI|TestQuickstartSection19MatchesTheBar|TestQuickstartSection20MatchesTheFinishFlag|TestQuickstartSection22RunsVerbatim|TestQuickstartSection9FlagsMatchTheCLI|TestQuickstartServiceSectionMatchesTheCLIHelp|TestReadBackFinishDecision|TestRunnerPathRefusalClasses|TestServeExamplesDirDefault|TestServeExecFlagsReachTheDaemonConfig|TestServeRunCapsFlags|TestSessionMintGrantsExpireWithTheSession|TestSessionRevokeByEpisode|TestSessionRootBudgets|TestSurfaceCardLinks|TestSurfaceIndexFetchReports|TestSurfaceIndexFlagRefusals|TestSurfaceIndexHelp|TestSurfaceIndexLoadRig|TestSurfaceIndexRigBounds|TestSurfaceIndexRigFlagRefusals|TestSurfaceIndexValidate|TestVerbBarEpisodeReportInChrome|TestVerbBarWhyInChrome|TestVerbRouteWhyIsTheCLIs|TestWhyBarAdmissionIsTheCLIs|TestWhyCharacterisedPaths|TestWriteFileAtomic
CHROME cmd/ailang-worldd TestConfirmPageConfirmsWithAPasskeyInChrome|TestConfirmPageShowsTheFinishPromptInChrome|TestFinishConfirmOnSurfaceInChrome|TestOperatorFakePresetEligibility|TestOperatorFinishWalkthroughInChrome|TestOperatorStartToPRInChrome|TestOperatorStartWalkthroughInChrome|TestVerbBarEpisodeReportInChrome|TestVerbBarWhyInChrome
SELECT host/appmanifest TestAllShippedExamplesAreValid|TestNarrowGrants|TestParseIsClosed|TestReadCatalog|TestShippedExampleIsValid|TestValidateRefusals
SELECT host/broker TestQuickstartProtectedContract|TestQuickstartSection10ProfilesLoad
SELECT host/daemon TestAGUIBudgetDerivation|TestAGUIClientDisconnectReturns|TestAGUIEntryValueEqualsLogRoute|TestAGUIGlobalCap|TestAGUIGoldenRun|TestAGUIInputErrors|TestAGUIQuickstartControl|TestAGUIRESTGapCrossed|TestAGUIReadPostureMatchesLog|TestAGUIReadStoreSeam|TestAGUIRejectsGET|TestAGUIResumeExact|TestAGUISeesDirectStoreCommit|TestAGUISeveranceResumable|TestAGUIShutdownEndsRuns|TestAGUISlowBodyNeverTruncates|TestAGUISlowReaderCutIsResumable|TestAGUIStockClientStateResume|TestAGUIStoreErrorIsRunError|TestApprovalRoutesRefuseForeignHost|TestApprovalRoutesRegistered|TestApprovePageRoutes|TestConfirmPageAssetsServed|TestConfirmRoutesRegistered|TestConfirmationCardServed|TestConfirmationLinksRequireVerifiedEpisodeAndRecordedFinish|TestDaemonCallerInventoryAliasControl|TestDaemonCredentialWriterSites|TestDaemonDependencyAllowlist|TestDecidePageAssets|TestDecidePageFieldTable|TestEpisodeFinishApproveRefusesRecord|TestEpisodeFinishAuthorizationPrecedesBody|TestEpisodeFinishOperatorProofAC11|TestEpisodeFinishOperatorProofExpiryBoundary|TestEpisodeFinishRecordRechecksScopeExpiry|TestEpisodeFinishRecordReuseAndSingleUse|TestEpisodeFinishScopeExpiry|TestEpisodeFinishTerminalApprovalReuse|TestExecStartupRefusalTable|TestMCPAmbientExportsAbsent|TestMCPCrossSurfaceExactSet|TestMCPQuickstartPayloadsVerbatim|TestMCPToolsListMatchesAgentCard|TestOperatorAdmissionHTTP|TestOperatorCardAssets|TestOperatorConfirmHTTP|TestOperatorConfirmProjection|TestOperatorConfirmationAdmissionNeighbours|TestOperatorFinishAdmission|TestOperatorFinishCardRejectsForeignPRLink|TestOperatorFinishLinkedCard|TestOperatorLinksProjection|TestOperatorReplayConflicts|TestOperatorReviewRefusesForgedCatalogue|TestQuickstartDecisionPacketSection|TestRequestsJSONConfirmations|TestRequestsJSONConfirmationsGolden|TestSeToolsA2AEndToEnd|TestSeToolsA2APostEffectFailureIsMapped|TestSeToolsE2EBinaryVersions|TestSeToolsExamplesSearchWithoutCorpusRefuses|TestSeToolsMCPEndToEnd|TestSeToolsMCPPostEffectFailureIsLogged|TestSeToolsMCPVisibilityFollowsGrants|TestSeToolsModuleRootResolvesBareImports|TestSeToolsPackageCacheResolvesRegistryImports|TestSeToolsQuickstartPayloadsVerbatim|TestSeToolsSurfaceTaggedInLog|TestSeToolsWorkspaceExecWithoutProfileRefuses|TestSurfaceAppRoutes|TestSurfaceBlobSecurityAndMediaContract|TestSurfaceEpisodeBlobServesOnlyVerifiedCommittedOutputs|TestSurfaceFollowChrome|TestSurfaceFontRoute|TestSurfaceLiveChrome|TestSurfaceModelLiveCursor|TestSurfacePage|TestSurfaceScriptRoute|TestSurfaceSecurityHeaders|TestSurfaceVerbOutcomes|TestWorkbenchLiveChromeDrill|TestWorkbenchLiveQuickstartControl|TestWorkbenchPacketEvidenceOnlyThroughRowOneOhFive|TestWorkbenchPacketRefusals|TestWorkbenchPacketValidated|TestWorkspaceExecEpisodeSelectsItsProfile
CHROME host/daemon TestSurfaceFollowChrome|TestSurfaceLiveChrome|TestWorkbenchLiveChromeDrill|TestWorkbenchLiveQuickstartControl
SELECT host/store TestCommitFinishRecord|TestFailOperatorFinishPush|TestNextOperatorFinishCard|TestNoNewDeadlineFreeStoreReads|TestOperatorActionLifecycleLaw|TestOperatorDerivationLaws|TestOperatorFinishAdmittedExpiry|TestOperatorFinishCardExpiry|TestOperatorFinishCardLink|TestOperatorFinishCleanupCAS|TestOperatorFinishCompletedLaunch|TestOperatorFinishExpiryDispatchRace|TestOperatorFinishLinkedCard|TestOperatorFinishLinkedCardSchema9|TestOperatorFinishPushDispatch|TestOperatorFinishPushReservation|TestOperatorFinishPushStatus|TestOperatorFinishReadiness|TestOperatorFinishRemoteSteps|TestOperatorFinishRetainedSource|TestOperatorFinishRetryReady|TestOperatorFinishSuccessorClaim|TestOperatorFinishTerminalEvidence|TestOperatorSchema10|TestOperatorSchema10Constraints|TestProductionContextRoots|TestProductionGoSurface|TestPutLinkedVerbRequest|TestStoreDeadlineGuardDynamic|TestStoreSurfaceTakesContext
SELECT host/surfacepage TestAddressHintsArePinned|TestConfirmCardGolden|TestConfirmPageAssets|TestConfirmPageFailsClosed|TestConfirmPageFieldTable|TestConfirmPageMessage|TestConfirmPageRendersText|TestConfirmPageShowsRefusals|TestConfirmPageStates|TestConfirmPageSubmitsAPasskey|TestConfirmPageSubmitsAnSSHSIG|TestGlyphsSevenBranes|TestHeadCameraUsesTimelineGeometry|TestHistoricalHeadSliceRetainsTheScene|TestLayoutDeterministic|TestLayoutGolden|TestLayoutRigFacts|TestLinksAndBadges|TestNeedsYouConfirmationEmbeddedNewline|TestNeedsYouConfirmationsNonArray|TestNeedsYouListsConfirmations|TestNeedsYouListsDecisions|TestOperatorBarStartReview|TestOperatorCardLinkAllowlist|TestOperatorCardStatusDisconnected|TestOperatorDuplicateTap|TestOperatorFinishBarReview|TestOperatorLinkAllowlist|TestOperatorLiteralTask|TestOperatorOtherVerbParity|TestOperatorPanelLatest|TestOperatorPanelNetwork|TestOperatorReconnect|TestOperatorReviewDetachedLiveness|TestPreviewScriptMatchesEmbeddedBundle|TestRelativeTimeBoundaries|TestSurfaceAppFollow|TestSurfaceAppMatchesWorkingCopy|TestSurfaceAppNoRootAttributeSelector|TestSurfaceAppPure|TestSurfaceAppShellAssembly|TestSurfaceAppTextIsSelectable|TestSurfaceAppVerbs|TestSurfaceDisplayTitle|TestSurfaceModelDeterministic|TestSurfaceModelGolden|TestSurfaceModelRules|TestSurfaceModelTitles|TestSurfaceModelToday|TestSurfaceStackModelGolden|TestSurfaceStackModelRules|TestVerbDecidePrefixBoundary
````

````text stem-check-rehearsal
PATH_LENGTH TMPDIR=60 state=58 cache=58
STEMS_OK cmd/ailang-worldd 187
PATH_LENGTH TMPDIR=60 state=58 cache=58
STEMS_OK host/appmanifest 6
PATH_LENGTH TMPDIR=60 state=58 cache=58
STEMS_OK host/broker 2
PATH_LENGTH TMPDIR=60 state=58 cache=58
STEMS_OK host/daemon 87
PATH_LENGTH TMPDIR=60 state=58 cache=58
STEMS_OK host/store 30
PATH_LENGTH TMPDIR=60 state=58 cache=58
STEMS_OK host/surfacepage 52
NEGATIVE TestEpisodeFinishFabricatedS11k MISSING
ALL_DONE
````

### 5.6 Named mutation ledger

| M | ID | Root / subtest | Disposition |
|---|---|---|---|
| M1 | `cmd-missing-failopen` | `TestOperatorFinishRetainedWalkthrough/conflicting-dirty-boundary` | PENDING-OUTSIDE |
| M1 | `cmd-deepequal-v2` | `TestOperatorFinishRetainedWalkthrough/issue-report-drift` | PENDING-OUTSIDE |
| M1 | `cmd-base` | `TestOperatorFinishRetainedWalkthrough/moved-base` | PENDING-OUTSIDE |
| M1 | `cmd-clean-config` | `TestOperatorFinishRetainedWalkthrough/review-config` | PENDING-OUTSIDE |
| M1 | `readback-config` | `TestOperatorFinishRetainedWalkthrough/new-card-authorized/config-before-readback` | PENDING-OUTSIDE |
| M1 | `cmd-journal-owner` | `TestOperatorFinishRetainedWalkthrough/carried-owner` | PENDING-OUTSIDE |
| M1 | `cmd-journal-open` | `TestOperatorFinishRetainedWalkthrough/carried-open-check` | PENDING-OUTSIDE |
| M1 | `local-sha` | `TestOperatorFinishRetainedWalkthrough/local-receipt-sha` | PENDING-OUTSIDE |
| M1 | `tree-modeonly` | `TestOperatorFinishRetainedWalkthrough/tracked-mode` | PENDING-OUTSIDE |
| M1 | `tree-modeonly-deletion` | `TestOperatorFinishRetainedWalkthrough/tracked-deletion` | PENDING-OUTSIDE |
| M1 | `tree-fields` | `TestOperatorFinishMalformedNumstat/missing-fields` | KILLED |
| M1 | `retry-action-id` | `TestOperatorFinishRetryReady/newest-terminal-action` | KILLED |
| M1 | `retry-action-id-cli-card` | `TestOperatorFinishRetainedWalkthrough/newest-terminal-remedy` | PENDING-OUTSIDE |
| M1 | `last-kind` | `TestOperatorFinishRetainedSource/expired/last-kind-boundary` | EQUIVALENT-PROVEN |
| M1 | `last-kind-earlier-kind-live` | `TestOperatorFinishRetainedSource/expired/last-kind-boundary` | SURVIVED |
| M1 | `last-kind-double` | `TestOperatorFinishRetainedSource/expired/last-kind-boundary` | KILLED |
| M1 | `local-phase` | `TestOperatorFinishRetainedWalkthrough/local-reserved-phase` | PENDING-OUTSIDE |
| M1 | `local-sha-on-reserved-live` | `TestOperatorFinishRetainedWalkthrough/local-reserved-phase` | PENDING-OUTSIDE |
| M1 | `local-phase-sha-double` | `TestOperatorFinishRetainedWalkthrough/local-reserved-phase` | PENDING-OUTSIDE |
| M1 | `m1-must-live` | `TestOperatorFinishRetainedWalkthrough/post-check-report` | PENDING-OUTSIDE |
| M1 | `m1-local-must-live` | `TestOperatorFinishRetainedSource/expired/last-kind-boundary` | SURVIVED |
| M2 | `m2-runner-lock` | `TestOperatorRunnerProcessHandoff/after-exit` | KILLED |
| M2 | `m2-episode-lock` | `TestOperatorRunnerProcessHandoff/after-exit` | KILLED |
| M2 | `m2-live-owner` | `TestOperatorRunnerProcessHandoff/after-kill` | KILLED |
| M2 | `m2-must-live` | `TestOperatorRunnerProcessHandoff/after-kill` | SURVIVED |
| M3 | `m3-exact-pr-link` | `TestOperatorStartToPRInChrome/lost-reply-reconnect` | PENDING-OUTSIDE |
| M3 | `m3-lost-pr-readback` | `TestOperatorStartToPRInChrome/lost-reply-reconnect` | PENDING-OUTSIDE |
| M3 | `m3-must-live` | `TestOperatorStartToPRInChrome/lost-reply-reconnect` | PENDING-OUTSIDE |
| M4 | `j-daemon-outcome-guard` | `TestOperatorFinishWalkthroughInChrome/decided-unread` | PENDING-OUTSIDE |
| M4 | `j-app-live-noconnected` | `TestOperatorReviewDetachedLiveness/detached-and-superseded` | EQUIVALENT-PROVEN |
| M4 | `m4-current-alone-live` | `TestOperatorReviewDetachedLiveness/detached-and-superseded` | SURVIVED |
| M4 | `m4-live-double` | `TestOperatorReviewDetachedLiveness/detached-and-superseded` | KILLED |

````text pending-outside-selectors
cmd-missing-failopen PENDING-OUTSIDE go test -count=1 -timeout 12m -run '^TestOperatorFinishRetainedWalkthrough$/^conflicting-dirty-boundary$' -v ./cmd/ailang-worldd/
cmd-deepequal-v2 PENDING-OUTSIDE go test -count=1 -timeout 12m -run '^TestOperatorFinishRetainedWalkthrough$/^issue-report-drift$' -v ./cmd/ailang-worldd/
cmd-base PENDING-OUTSIDE go test -count=1 -timeout 12m -run '^TestOperatorFinishRetainedWalkthrough$/^moved-base$' -v ./cmd/ailang-worldd/
cmd-clean-config PENDING-OUTSIDE go test -count=1 -timeout 12m -run '^TestOperatorFinishRetainedWalkthrough$/^review-config$' -v ./cmd/ailang-worldd/
readback-config PENDING-OUTSIDE go test -count=1 -timeout 12m -run '^TestOperatorFinishRetainedWalkthrough$/^new-card-authorized$/^config-before-readback$' -v ./cmd/ailang-worldd/
cmd-journal-owner PENDING-OUTSIDE go test -count=1 -timeout 12m -run '^TestOperatorFinishRetainedWalkthrough$/^carried-owner$' -v ./cmd/ailang-worldd/
cmd-journal-open PENDING-OUTSIDE go test -count=1 -timeout 12m -run '^TestOperatorFinishRetainedWalkthrough$/^carried-open-check$' -v ./cmd/ailang-worldd/
local-sha PENDING-OUTSIDE go test -count=1 -timeout 12m -run '^TestOperatorFinishRetainedWalkthrough$/^local-receipt-sha$' -v ./cmd/ailang-worldd/
tree-modeonly PENDING-OUTSIDE go test -count=1 -timeout 12m -run '^TestOperatorFinishRetainedWalkthrough$/^tracked-mode$' -v ./cmd/ailang-worldd/
tree-modeonly-deletion PENDING-OUTSIDE go test -count=1 -timeout 12m -run '^TestOperatorFinishRetainedWalkthrough$/^tracked-deletion$' -v ./cmd/ailang-worldd/
retry-action-id-cli-card PENDING-OUTSIDE go test -count=1 -timeout 12m -run '^TestOperatorFinishRetainedWalkthrough$/^newest-terminal-remedy$' -v ./cmd/ailang-worldd/
local-phase PENDING-OUTSIDE go test -count=1 -timeout 12m -run '^TestOperatorFinishRetainedWalkthrough$/^local-reserved-phase$' -v ./cmd/ailang-worldd/
local-sha-on-reserved-live PENDING-OUTSIDE go test -count=1 -timeout 12m -run '^TestOperatorFinishRetainedWalkthrough$/^local-reserved-phase$' -v ./cmd/ailang-worldd/
local-phase-sha-double PENDING-OUTSIDE go test -count=1 -timeout 12m -run '^TestOperatorFinishRetainedWalkthrough$/^local-reserved-phase$' -v ./cmd/ailang-worldd/
m1-must-live PENDING-OUTSIDE go test -count=1 -timeout 12m -run '^TestOperatorFinishRetainedWalkthrough$/^post-check-report$' -v ./cmd/ailang-worldd/
m3-exact-pr-link PENDING-OUTSIDE WORLD_CHROME="${OUTSIDE_CHROME_BIN:-/Applications/Google Chrome.app/Contents/MacOS/Google Chrome}" WORLD_REQUIRE_PASSKEY_BROWSER=1 go test -count=1 -timeout 12m -run '^TestOperatorStartToPRInChrome$/^lost-reply-reconnect$' -v ./cmd/ailang-worldd/
m3-lost-pr-readback PENDING-OUTSIDE WORLD_CHROME="${OUTSIDE_CHROME_BIN:-/Applications/Google Chrome.app/Contents/MacOS/Google Chrome}" WORLD_REQUIRE_PASSKEY_BROWSER=1 go test -count=1 -timeout 12m -run '^TestOperatorStartToPRInChrome$/^lost-reply-reconnect$' -v ./cmd/ailang-worldd/
m3-must-live PENDING-OUTSIDE WORLD_CHROME="${OUTSIDE_CHROME_BIN:-/Applications/Google Chrome.app/Contents/MacOS/Google Chrome}" WORLD_REQUIRE_PASSKEY_BROWSER=1 go test -count=1 -timeout 12m -run '^TestOperatorStartToPRInChrome$/^lost-reply-reconnect$' -v ./cmd/ailang-worldd/
j-daemon-outcome-guard PENDING-OUTSIDE WORLD_CHROME="${OUTSIDE_CHROME_BIN:-/Applications/Google Chrome.app/Contents/MacOS/Google Chrome}" WORLD_REQUIRE_PASSKEY_BROWSER=1 go test -count=1 -timeout 12m -run '^TestOperatorFinishWalkthroughInChrome$/^decided-unread$' -v ./cmd/ailang-worldd/
````

````text base-edit-reproduction
j468-cmd-missing-failopen PENDING-OUTSIDE go test -count=1 -timeout 12m -run '^(TestOperatorFinishRetainedWalkthrough|TestOperatorFinishRouteWorker)$' -v ./cmd/ailang-worldd/
j468-cmd-deepequal-v2 PENDING-OUTSIDE go test -count=1 -timeout 12m -run '^(TestOperatorFinishRetainedWalkthrough|TestOperatorFinishRouteWorker)$' -v ./cmd/ailang-worldd/
j468-cmd-base PENDING-OUTSIDE go test -count=1 -timeout 12m -run '^(TestOperatorFinishRetainedWalkthrough|TestOperatorFinishRouteWorker)$' -v ./cmd/ailang-worldd/
j468-local-sha PENDING-OUTSIDE go test -count=1 -timeout 12m -run '^(TestOperatorFinishRetainedWalkthrough|TestOperatorFinishRouteWorker)$' -v ./cmd/ailang-worldd/
j468-local-phase PENDING-OUTSIDE go test -count=1 -timeout 12m -run '^(TestOperatorFinishRetainedWalkthrough|TestOperatorFinishRouteWorker)$' -v ./cmd/ailang-worldd/
j468-cmd-clean-config PENDING-OUTSIDE go test -count=1 -timeout 12m -run '^(TestOperatorFinishRetainedWalkthrough|TestOperatorFinishRouteWorker)$' -v ./cmd/ailang-worldd/
j468-readback-config PENDING-OUTSIDE go test -count=1 -timeout 12m -run '^(TestOperatorFinishRetainedWalkthrough|TestOperatorFinishRouteWorker)$' -v ./cmd/ailang-worldd/
j468-cmd-journal-owner PENDING-OUTSIDE go test -count=1 -timeout 12m -run '^(TestOperatorFinishRetainedWalkthrough|TestOperatorFinishRouteWorker)$' -v ./cmd/ailang-worldd/
j468-cmd-journal-open PENDING-OUTSIDE go test -count=1 -timeout 12m -run '^(TestOperatorFinishRetainedWalkthrough|TestOperatorFinishRouteWorker)$' -v ./cmd/ailang-worldd/
j468-retry-action-id SURVIVED go test -count=1 -timeout 12m -run '^(TestOperatorFinishRetainedSource|TestOperatorFinishSuccessorClaim|TestOperatorFinishRetryReady)$' -v ./host/store/
j468-last-kind SURVIVED go test -count=1 -timeout 12m -run '^(TestOperatorFinishRetainedSource|TestOperatorFinishSuccessorClaim|TestOperatorFinishRetryReady)$' -v ./host/store/
j468-tree-fields PENDING-OUTSIDE go test -count=1 -timeout 12m -run '^(TestOperatorFinishRetainedWalkthrough|TestOperatorFinishRouteWorker)$' -v ./cmd/ailang-worldd/
j468-tree-modeonly PENDING-OUTSIDE go test -count=1 -timeout 12m -run '^(TestOperatorFinishRetainedWalkthrough|TestOperatorFinishRouteWorker)$' -v ./cmd/ailang-worldd/
ALL_DONE
````

````text pending-outside-compile-only
cmd-missing-failopen PENDING-OUTSIDE compile_rc=0 logs=/Users/voightkampff/.ailang/state/world-iter469/plan-scratch/rt-pending-compile.hwxxu5tl
cmd-deepequal-v2 PENDING-OUTSIDE compile_rc=0 logs=/Users/voightkampff/.ailang/state/world-iter469/plan-scratch/rt-pending-compile.hwxxu5tl
cmd-base PENDING-OUTSIDE compile_rc=0 logs=/Users/voightkampff/.ailang/state/world-iter469/plan-scratch/rt-pending-compile.hwxxu5tl
cmd-clean-config PENDING-OUTSIDE compile_rc=0 logs=/Users/voightkampff/.ailang/state/world-iter469/plan-scratch/rt-pending-compile.hwxxu5tl
readback-config PENDING-OUTSIDE compile_rc=0 logs=/Users/voightkampff/.ailang/state/world-iter469/plan-scratch/rt-pending-compile.hwxxu5tl
cmd-journal-owner PENDING-OUTSIDE compile_rc=0 logs=/Users/voightkampff/.ailang/state/world-iter469/plan-scratch/rt-pending-compile.hwxxu5tl
cmd-journal-open PENDING-OUTSIDE compile_rc=0 logs=/Users/voightkampff/.ailang/state/world-iter469/plan-scratch/rt-pending-compile.hwxxu5tl
local-sha PENDING-OUTSIDE compile_rc=0 logs=/Users/voightkampff/.ailang/state/world-iter469/plan-scratch/rt-pending-compile.hwxxu5tl
tree-modeonly PENDING-OUTSIDE compile_rc=0 logs=/Users/voightkampff/.ailang/state/world-iter469/plan-scratch/rt-pending-compile.hwxxu5tl
tree-modeonly-deletion PENDING-OUTSIDE compile_rc=0 logs=/Users/voightkampff/.ailang/state/world-iter469/plan-scratch/rt-pending-compile.hwxxu5tl
retry-action-id-cli-card PENDING-OUTSIDE compile_rc=0 logs=/Users/voightkampff/.ailang/state/world-iter469/plan-scratch/rt-pending-compile.hwxxu5tl
local-phase PENDING-OUTSIDE compile_rc=0 logs=/Users/voightkampff/.ailang/state/world-iter469/plan-scratch/rt-pending-compile.hwxxu5tl
local-sha-on-reserved-live PENDING-OUTSIDE compile_rc=0 logs=/Users/voightkampff/.ailang/state/world-iter469/plan-scratch/rt-pending-compile.hwxxu5tl
local-phase-sha-double PENDING-OUTSIDE compile_rc=0 logs=/Users/voightkampff/.ailang/state/world-iter469/plan-scratch/rt-pending-compile.hwxxu5tl
m1-must-live PENDING-OUTSIDE compile_rc=0 logs=/Users/voightkampff/.ailang/state/world-iter469/plan-scratch/rt-pending-compile.hwxxu5tl
m3-exact-pr-link PENDING-OUTSIDE compile_rc=0 logs=/Users/voightkampff/.ailang/state/world-iter469/plan-scratch/rt-pending-compile.hwxxu5tl
m3-lost-pr-readback PENDING-OUTSIDE compile_rc=0 logs=/Users/voightkampff/.ailang/state/world-iter469/plan-scratch/rt-pending-compile.hwxxu5tl
m3-must-live PENDING-OUTSIDE compile_rc=0 logs=/Users/voightkampff/.ailang/state/world-iter469/plan-scratch/rt-pending-compile.hwxxu5tl
j-daemon-outcome-guard PENDING-OUTSIDE compile_rc=0 logs=/Users/voightkampff/.ailang/state/world-iter469/plan-scratch/rt-pending-compile.hwxxu5tl
ALL_DONE
````

````text ledger-summary
EQUIVALENT-PROVEN 2
KILLED 7
PENDING-OUTSIDE 19
SURVIVED 4
````

Outside commands used by the controller for named rows and reproduction:

````bash pending-outside-commands
S="$HOME/.ailang/state/world-iter469/plan-scratch"
python3 "$S/repro.py" "$S/rt-repro" outside
for m in M1 M2 M3 M4; do
  /bin/bash "$S/named-mutants.sh" "$S/st-$m" "$m" outside || exit
done
````

The ledger is `$HOME/.ailang/state/world-iter469/plan-scratch/mutants.ledger`; `named-mutant-ids.txt` and the exact byte edits in `mutants.json` are its index and replay input. The instrument applies exact anchored changes with count one, checks the file hash changes, compiles through `go test -run '^$'`, additionally syntax-checks JS and requires a passing pristine selector. A runtime kill needs the named test and the assigned assertion signature. A known earlier assertion in the same row can be recorded when it also demonstrates the same property. Control maps an unrelated sibling failure to INSTRUMENT-FAILURE. The two single mutations must both survive and the double die before an equivalence is printed. The initial local edit-family base ledger lives at `base-repro-ledger.txt`.

## 6. Files, guards and gate scripts

````text guards-M1
gofmt 0
PATH_LENGTH TMPDIR=60 state=58 cache=58
ok  	github.com/sunholo-data/ailang-world/cmd/ailang-worldd	0.757s [no tests to run]
ok  	github.com/sunholo-data/ailang-world/host/store	0.465s [no tests to run]
compile 0
PATH_LENGTH TMPDIR=60 state=58 cache=58
vet-native 0
PATH_LENGTH TMPDIR=60 state=58 cache=58
vet-linux 0
````

````text guards-M2
gofmt 0
PATH_LENGTH TMPDIR=60 state=58 cache=58
ok  	github.com/sunholo-data/ailang-world/cmd/ailang-worldd	0.487s [no tests to run]
ok  	github.com/sunholo-data/ailang-world/host/store	0.953s [no tests to run]
compile 0
PATH_LENGTH TMPDIR=60 state=58 cache=58
vet-native 0
PATH_LENGTH TMPDIR=60 state=58 cache=58
vet-linux 0
````

````text guards-M3
gofmt 0
PATH_LENGTH TMPDIR=60 state=58 cache=58
ok  	github.com/sunholo-data/ailang-world/cmd/ailang-worldd	0.439s [no tests to run]
ok  	github.com/sunholo-data/ailang-world/host/store	0.711s [no tests to run]
compile 0
PATH_LENGTH TMPDIR=60 state=58 cache=58
vet-native 0
PATH_LENGTH TMPDIR=60 state=58 cache=58
vet-linux 0
````

````text guards-M4
gofmt 0
PATH_LENGTH TMPDIR=60 state=58 cache=58
ok  	github.com/sunholo-data/ailang-world/cmd/ailang-worldd	0.953s [no tests to run]
ok  	github.com/sunholo-data/ailang-world/host/store	0.334s [no tests to run]
ok  	github.com/sunholo-data/ailang-world/host/surfacepage	0.584s [no tests to run]
compile 0
PATH_LENGTH TMPDIR=60 state=58 cache=58
vet-native 0
PATH_LENGTH TMPDIR=60 state=58 cache=58
vet-linux 0
````

````text commit-guards-M1
FAILSET_CONTROL host/store TestParserPositive
UNINFORMATIVE UNDER SANDBOX: go test -count=1 -timeout 20m ./host/verifygate/
UNINFORMATIVE UNDER SANDBOX: go test -count=1 -timeout 20m ./host/broker/
GO_LEG lawratchet-plain go test -count=1 -timeout 20m ./host/lawratchet/ load= 0:50  3 users, load averages: 15.31 13.75 11.21
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
UNINFORMATIVE UNDER SANDBOX: go test -count=1 -timeout 20m -run '^TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential$' ./host/broker/
GO_LEG context-root go test -count=1 -timeout 20m -v -run \^TestSessionRootBudgets\$ ./cmd/ailang-worldd/ load= 0:50  3 users, load averages: 15.12 13.74 11.22
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
GO_LEG lifecycle go test -count=1 -timeout 20m -v -run \^TestOperatorActionLifecycleLaw\$ ./host/store/ load= 0:50  3 users, load averages: 15.12 13.74 11.22
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
GO_LEG derivation go test -count=1 -timeout 20m -v -run \^TestOperatorDerivationLaws\$ ./host/store/ load= 0:50  3 users, load averages: 15.67 13.88 11.28
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
PATH_LENGTH TMPDIR=60 state=58 cache=58
PATH_LENGTH TMPDIR=60 state=58 cache=58
PATH_LENGTH TMPDIR=60 state=58 cache=58
GUARD                  RC
context-root           0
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
ALL_DONE
````

````text commit-guards-M2
FAILSET_CONTROL host/store TestParserPositive
UNINFORMATIVE UNDER SANDBOX: go test -count=1 -timeout 20m ./host/verifygate/
UNINFORMATIVE UNDER SANDBOX: go test -count=1 -timeout 20m ./host/broker/
GO_LEG lawratchet-plain go test -count=1 -timeout 20m ./host/lawratchet/ load= 0:51  3 users, load averages: 12.66 13.54 11.35
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
UNINFORMATIVE UNDER SANDBOX: go test -count=1 -timeout 20m -run '^TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential$' ./host/broker/
GO_LEG context-root go test -count=1 -timeout 20m -v -run \^TestSessionRootBudgets\$ ./cmd/ailang-worldd/ load= 0:51  3 users, load averages: 12.66 13.54 11.35
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
GO_LEG lifecycle go test -count=1 -timeout 20m -v -run \^TestOperatorActionLifecycleLaw\$ ./host/store/ load= 0:51  3 users, load averages: 12.21 13.43 11.32
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
GO_LEG derivation go test -count=1 -timeout 20m -v -run \^TestOperatorDerivationLaws\$ ./host/store/ load= 0:51  3 users, load averages: 12.21 13.43 11.32
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
PATH_LENGTH TMPDIR=60 state=58 cache=58
PATH_LENGTH TMPDIR=60 state=58 cache=58
PATH_LENGTH TMPDIR=60 state=58 cache=58
GUARD                  RC
context-root           0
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
ALL_DONE
````

````text commit-guards-M3
FAILSET_CONTROL host/store TestParserPositive
UNINFORMATIVE UNDER SANDBOX: go test -count=1 -timeout 20m ./host/verifygate/
UNINFORMATIVE UNDER SANDBOX: go test -count=1 -timeout 20m ./host/broker/
GO_LEG lawratchet-plain go test -count=1 -timeout 20m ./host/lawratchet/ load= 0:52  3 users, load averages: 7.10 11.89 10.87
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
UNINFORMATIVE UNDER SANDBOX: go test -count=1 -timeout 20m -run '^TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential$' ./host/broker/
GO_LEG context-root go test -count=1 -timeout 20m -v -run \^TestSessionRootBudgets\$ ./cmd/ailang-worldd/ load= 0:52  3 users, load averages: 7.10 11.89 10.87
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
GO_LEG lifecycle go test -count=1 -timeout 20m -v -run \^TestOperatorActionLifecycleLaw\$ ./host/store/ load= 0:52  3 users, load averages: 7.10 11.89 10.87
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
GO_LEG derivation go test -count=1 -timeout 20m -v -run \^TestOperatorDerivationLaws\$ ./host/store/ load= 0:52  3 users, load averages: 6.93 11.78 10.84
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
PATH_LENGTH TMPDIR=60 state=58 cache=58
PATH_LENGTH TMPDIR=60 state=58 cache=58
PATH_LENGTH TMPDIR=60 state=58 cache=58
GUARD                  RC
context-root           0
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
ALL_DONE
````

````text commit-guards-M4
FAILSET_CONTROL host/store TestParserPositive
UNINFORMATIVE UNDER SANDBOX: go test -count=1 -timeout 20m ./host/verifygate/
UNINFORMATIVE UNDER SANDBOX: go test -count=1 -timeout 20m ./host/broker/
GO_LEG lawratchet-plain go test -count=1 -timeout 20m ./host/lawratchet/ load= 0:53  3 users, load averages: 8.93 11.69 10.86
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
UNINFORMATIVE UNDER SANDBOX: go test -count=1 -timeout 20m -run '^TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential$' ./host/broker/
GO_LEG context-root go test -count=1 -timeout 20m -v -run \^TestSessionRootBudgets\$ ./cmd/ailang-worldd/ load= 0:53  3 users, load averages: 8.93 11.69 10.86
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
GO_LEG lifecycle go test -count=1 -timeout 20m -v -run \^TestOperatorActionLifecycleLaw\$ ./host/store/ load= 0:53  3 users, load averages: 8.93 11.69 10.86
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
GO_LEG derivation go test -count=1 -timeout 20m -v -run \^TestOperatorDerivationLaws\$ ./host/store/ load= 0:53  3 users, load averages: 8.93 11.69 10.86
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
PATH_LENGTH TMPDIR=60 state=58 cache=58
PATH_LENGTH TMPDIR=60 state=58 cache=58
PATH_LENGTH TMPDIR=60 state=58 cache=58
GUARD                  RC
context-root           0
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
ALL_DONE
````

````text base-anchors
PATH_LENGTH TMPDIR=60 state=58 cache=58
=== RUN   TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential
    registry_publish_test.go:1166: AC10(a) re-derived N = 15 production subprocess launch sites in 14 files:
    registry_publish_test.go:1169:     host/agentrun/agentrun.go:23 exec.Command
    registry_publish_test.go:1169:     host/agentrun/agentrun.go:74 exec.CommandContext
    registry_publish_test.go:1169:     host/archive/archive.go:479 exec.CommandContext
    registry_publish_test.go:1169:     host/archive/check.go:95 exec.CommandContext
    registry_publish_test.go:1169:     host/broker/exec_long.go:541 exec.Command
    registry_publish_test.go:1169:     host/broker/handlers.go:159 exec.CommandContext
    registry_publish_test.go:1169:     host/capsule/capsule.go:236 exec.CommandContext
    registry_publish_test.go:1169:     host/checkrun/checkrun.go:125 exec.CommandContext
    registry_publish_test.go:1169:     host/evidence/proof_producer.go:178 exec.CommandContext
    registry_publish_test.go:1169:     host/pkgproj/iface.go:171 exec.CommandContext
    registry_publish_test.go:1169:     host/pkgproj/pkgproj.go:259 exec.Command
    registry_publish_test.go:1169:     host/replay/replay.go:336 exec.CommandContext
    registry_publish_test.go:1169:     host/sshsign/sshsign.go:51 exec.CommandContext
    registry_publish_test.go:1169:     host/toolprobe/toolprobe.go:43 exec.CommandContext
    registry_publish_test.go:1169:     host/worktree/worktree.go:176 exec.CommandContext
--- PASS: TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential (0.61s)
testing: warning: no tests to run
PASS
ok  	github.com/sunholo-data/ailang-world/host/broker	0.984s [no tests to run]
PATH_LENGTH TMPDIR=60 state=58 cache=58
=== RUN   TestSessionRootBudgets
--- PASS: TestSessionRootBudgets (0.00s)
PASS
ok  	github.com/sunholo-data/ailang-world/cmd/ailang-worldd	0.493s
CI_WORLD_CHROME 0
CI_GO_TEST_CONTROL 10
ALL_DONE
````

````text bash-3.2-rehearsal
BASH 3.2.57(1)-release
syntax-env.sh 0
syntax-accept.sh 0
syntax-gates.sh 0
syntax-snapshot.sh 0
syntax-callers.sh 0
syntax-outside.sh 0
syntax-commit-guards.sh 0
syntax-measure.sh 0
syntax-numstat.sh 0
syntax-race-cmd.sh 0
syntax-store-race.sh 0
syntax-base-probes.sh 0
syntax-selectors.sh 0
syntax-selector-check.sh 0
syntax-named-mutants.sh 0
syntax-apply.sh 0
syntax-commit-M1.sh 0
syntax-commit-M2.sh 0
syntax-commit-M3.sh 0
syntax-commit-M4.sh 0
syntax-bash-rehearse.sh 0
env 0
selectors 0
numstat 0
outside-M1-focused 0
outside-M1-whole 0
outside-M1-chrome 0
commit-M1 0
outside-M2-focused 0
outside-M2-whole 0
outside-M2-chrome 0
commit-M2 0
outside-M3-focused 0
outside-M3-whole 0
outside-M3-chrome 0
commit-M3 0
outside-M4-focused 0
outside-M4-whole 0
outside-M4-chrome 0
commit-M4 1
gates-M4 1
ALL_DONE
````

````text runtime-script-results
M1 guard-collection 1
M1 compile-vet 0
M1 named-mutants-local 0
M1 caller-census 0
M2 guard-collection 1
M2 compile-vet 0
M2 named-mutants-local 0
M2 caller-census 0
M3 guard-collection 1
M3 compile-vet 0
M3 named-mutants-local 0
M3 caller-census 0
M4 guard-collection 1
M4 compile-vet 0
M4 named-mutants-local 0
M4 caller-census 0
base-probes 0
selector-check 0
race-cmd-local 0
store-race 0
surfacepage-race 0
verbatim-apply 0
````

````bash env.sh
STATE="$HOME/.ailang/state/world-iter469"
S="$STATE/plan-scratch"
B=bab76fa924f02168e774e3db5a3685a2ff233cf7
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
case "$M:$mode" in M1:fast|M1:outside|M2:fast|M2:outside|M3:fast|M3:outside|M4:fast|M4:outside) ;; *) exit 2;; esac
L=$(mktemp -d "${EXEC_LOG_ROOT:-$S}/accept.$M.$mode.XXXXXX") || exit 2
echo "ACCEPT_LOGS $L"
python3 "$TOOL_HOME/failset.py" --control || exit 2
python3 "$TOOL_HOME/stem-inventory.py" "$T" "$TOOL_HOME/changed-$M" > "$L/inventory" || exit 2
grep -Fx 'NEGATIVE TestEpisodeFinishFabricatedS11k MISSING' "$L/inventory" || exit 2
bad=0
export PLAN_STICKY=1
leg() {
  local p=$1 sel=$2 name=${3:-${1##*/}} r=0 base=
  measure_go "$T" "$L" "$name" "$p" 1250 -timeout 20m -v -run "$sel" || r=$?
  if [ "$r" -eq 0 ]; then
    if [ "$mode" = outside ] && [ -s "$L/$name.fails" ]; then
      case "$p" in cmd/ailang-worldd) base=cmd-plain;; host/daemon) base=daemon-plain;; host/store) base=store-plain;; host/broker) base=broker-plain;; host/worktree) base=worktree-plain;; host/surfacepage) base=surfacepage-plain;; esac
      # Real new rows and the exact existing finish root are required outright.
      if grep -Eq ' (TestOperatorFinishRouteWorker|TestOperatorFinishSuccessorAdmissionRefused|TestFailOperatorFinishPush|TestOperatorFinishTerminalEvidence|TestOperatorActionLifecycleLaw|TestOperatorDerivationLaws|TestPushIsolatedDefinitiveRejection|TestOperatorFinishRetainedWalkthrough|TestOperatorFinishRetainedSource|TestOperatorFinishSuccessorClaim|TestOperatorFinishRetryReady|TestOperatorFinishReadyRoute|TestOperatorFinishMalformedNumstat|TestOperatorRunnerProcessHandoff)$' "$L/$name.fails" ||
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
    safe="${CMD_SAFE%\)\$}|TestOperatorFinishMalformedNumstat)\$"
    case "$M" in M2|M3|M4) safe="${safe%\)\$}|TestOperatorRunnerProcessHandoff)\$";; esac
    leg cmd/ailang-worldd "$safe"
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
      chrome=$(awk -v p="$package" '$1=="CHROME"&&$2==p{print $3}' "$L/inventory")
      sel=$(printf '%s\n' "$names" | tr '|' '\n' |
        awk -v chrome="$chrome" 'BEGIN{n=split(chrome,a,"|");for(i=1;i<=n;i++)skip[a[i]]=1} !skip[$0] && !/^TestOperatorFinish(RouteWorker|ReadyRoute)$/' | paste -sd'|' -)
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
# TREE M [local|outside]. Gate commands collect individual rc independently.
set -uo pipefail
TOOL_HOME=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOL_HOME/env.sh"
T=$(cd "$1" && pwd -P) || exit 2
M=$2
mode=${3:-local}
L=$(mktemp -d "$S/rt-gates.$M.$mode.XXXXXX") || exit 2
echo "GATE_LOGS $L"
export PLAN_STICKY=1
ret=0
leg() {
  local name=$1 rc=0
  shift
  "$@" > "$L/$name.out" 2>&1 || rc=$?
  printf '%s\n' "$rc" > "$L/$name.rc"
  printf 'GATE %s rc=%s\n' "$name" "$rc"
  if [ "$rc" != 0 ]; then tail -20 "$L/$name.out"; ret=1; fi
}
run() { (cd "$T" && short_run "$@"); }
style() {
  (
    cd "$T" || exit 2
    rg '\.go$' "$TOOL_HOME/changed-$M" | xargs gofmt -l > "$L/gofmt.files"
    test ! -s "$L/gofmt.files" || { cat "$L/gofmt.files"; exit 1; }
  )
}
leg census /bin/bash "$TOOL_HOME/callers.sh" "$S/rt-base" "$T" "$M"
leg gofmt style
set -- ./cmd/ailang-worldd/ ./host/store/
if [ "$M" = M4 ]; then set -- "$@" ./host/surfacepage/; fi
leg compile run 600 go test -timeout 8m -run '^$' "$@"
leg vet-native run 700 go vet "$@"
leg vet-linux run 700 env GOOS=linux go vet "$@"
if [ "$mode" = local ]; then
  leg focused /bin/bash "$TOOL_HOME/accept.sh" "$T" "$M" fast
else
  leg focused /bin/bash "$TOOL_HOME/accept.sh" "$T" "$M" outside
fi
# Deliberately keep every guard even if the compile, style or focus leg was red.
leg guards /bin/bash "$TOOL_HOME/commit-guards.sh" "$T" "$L/guards" "$M" "$mode"
printf 'GATE_RESULT %s\n' "$ret"
echo ALL_DONE
exit "$ret"
````

````bash snapshot.sh
#!/bin/bash
# snapshot.sh TREE M1|M2|M3|M4. Cumulative snapshot of every file added or changed since the base export
# (repo-relative), plus DELETED, STATUS and MANIFEST.sha256. The two plan files and .git are
# excluded; a milestone with no docs/, app/ or cmd/ change is fine. SNAP_BASE overrides the base
# export and SNAP_PARENT overrides $STATE/snap (rehearsal). SNAPSHOT_OK <M> last.
set -euo pipefail
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
T=$(cd "$1" && pwd -P) || exit 2
M=$2
case "$M" in M1|M2|M3|M4) ;; *) exit 2;; esac
BASE=${SNAP_BASE:-"$S/rt-base"}
[ -d "$BASE/cmd" ] || { echo "no base export $BASE"; exit 2; }
D="${SNAP_PARENT:-$STATE/snap}/$M"
[ ! -e "$D" ] && mkdir -p "$D" || { echo "snapshot already exists: $D"; exit 2; }
PLAN1=design_docs/planned/w-world-address-bar-verbs-v4s11k-sprint-plan.md
PLAN2=design_docs/planned/sprint_w-world-address-bar-verbs-v4s11k.json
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
# BASE_TREE STAGE_TREE M1. S11k (iteration 469). Production (non-test Go) caller census, base vs stage, with a firing
# positive control, plus production test-hook lines and the subprocess and context-root site
# inventory. CALLER_CENSUS_OK last.
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
B=$(cd "$1" && pwd -P) || exit 2
H=$(cd "$2" && pwd -P) || exit 2
M=$3
case "$M" in M1|M2|M3|M4) ;; *) exit 2;; esac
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
row terminal-evidence-predicate 'finishNoLaterRemoteStep([[:space:]]*\+|,)' 3
row successor-claim '\.ClaimOperatorFinishSuccessor\(' 1
row successor-carry 'carryOperatorFinishSource\(' 1
row retained-source '\.OperatorFinishRetained\(' 3
row successor-remedy '\.OperatorFinishRetryReady\(' 2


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
# TREE M [focused|whole|chrome]. Pre-executor legs and paired measurements.
set -uo pipefail
TOOL_HOME=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOL_HOME/env.sh"
. "$TOOL_HOME/measure.sh"
T=$(cd "$1" && pwd -P) || exit 2
M=$2
mode=${3:-focused}
case "$M:$mode" in M[1-4]:focused|M[1-4]:whole|M[1-4]:chrome) ;; *) exit 2;; esac
L=$(mktemp -d "$S/outside.$M.$mode.XXXXXX") || exit 2
echo "OUTSIDE_LOGS $L"
python3 "$TOOL_HOME/failset.py" --control || exit 2
export PLAN_STICKY=1
skips() {
  python3 - "$TOOL_HOME/mutants.json" "$M" <<'PYTHON'
import json
from pathlib import Path
import sys
for row in json.loads(Path(sys.argv[1]).read_text()):
    if row["stage"]==sys.argv[2]:
        selector=row["test"]+("/"+row["subtest"] if row["subtest"] else "")
        print(row["id"], "SKIPPED", selector)
PYTHON
}
if [ "${PLAN_REHEARSE:-0}" = 1 ]; then
  echo "UNINFORMATIVE UNDER SANDBOX: /bin/bash $TOOL_HOME/outside.sh $T $M $mode"
  skips || exit 2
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
  case "$tag" in
    *mutants|*repro|*race*) cat "$L/$tag.out";;
    *) if [ "$rc" -ne 0 ]; then tail -45 "$L/$tag.out"; fi;;
  esac
  if [ "$rc" -ne 0 ]; then bad=1; fi
}
whole() {
  local tag=$1 p=$2 bound=2900 wall=45m result=0
  case "$p" in host/store|host/worktree|host/surfacepage) bound=1250; wall=20m;; esac
  set --
  case "$tag" in *-race) set -- -race;; esac
  if [ "$tag" = cmd-race ]; then set -- "$@" -skip "$CMD_SKIP"; fi
  measure_go "$T" "$L" "$tag" "$p" "$bound" -timeout "$wall" "$@" || return
  against_base "$L" "$tag" "$tag" || result=$?
  case "$tag" in *-race)
    awk '/^(ok|FAIL)[[:space:]]+github.com/{s=$NF+0} END{print "WHOLE_RACE_SECONDS",s;exit !(s>0&&s<=900)}' "$L/$tag.raw" || result=1
    ;;
  esac
  return "$result"
}
chrome_pair() {
  local p=$1 base=$2 stage=$3 n side tree sel tag bp=0 sp=0
  for n in 1 2 3; do
    for side in base stage; do
      tree="$S/rt-base"; sel="$base"
      if [ "$side" = stage ]; then tree="$T"; sel="$stage"; fi
      tag="chrome-${p##*/}-$n-$side"
      if measure_go "$tree" "$L" "$tag" "$p" 1250 -timeout 20m -v -run "$sel" &&
         all_pass "$L" "$tag" && ! grep -Eq '^--- SKIP:' "$L/$tag.raw"; then
        if [ "$side" = base ]; then bp=$((bp+1)); else sp=$((sp+1)); fi
      fi
      grep -E '^--- (PASS|FAIL|SKIP):|^ok[[:space:]]' "$L/$tag.raw" || true
    done
  done
  printf 'CHROME_PAIRED %s base=%s/3 stage=%s/3\n' "$p" "$bp" "$sp"
  [ "$sp" -ge 1 ] && [ "$sp" -ge "$bp" ]
}
case "$mode" in
  focused)
    if [ "$M" = M1 ]; then
      leg judge-base-repro python3 "$TOOL_HOME/repro.py" "$S/rt-repro" outside
      leg prior-cmd-race /bin/bash "$TOOL_HOME/race-cmd.sh" "$S/rt-base" "$M" history
    fi
    leg focused /bin/bash "$TOOL_HOME/accept.sh" "$T" "$M" outside
    leg cmd-race /bin/bash "$TOOL_HOME/race-cmd.sh" "$T" "$M" budget
    leg named-mutants /bin/bash "$TOOL_HOME/named-mutants.sh" "$T" "$M" outside
    leg guards /bin/bash "$TOOL_HOME/commit-guards.sh" "$T" "$L/guards" "$M" outside
    ;;
  whole)
    for group in A B; do
      grep -Fxq "ALL_DONE group $group for $B" "$STATE/baseline.$group.done" || bad=1
    done
    if [ "$bad" = 0 ]; then
      for spec in 'cmd-plain cmd/ailang-worldd' 'cmd-race cmd/ailang-worldd' 'daemon-plain host/daemon' 'daemon-race host/daemon' 'store-plain host/store' 'store-race host/store' 'surfacepage-plain host/surfacepage' 'surfacepage-race host/surfacepage'; do
        read -r tag package <<< "$spec"
        leg "$tag" whole "$tag" "$package"
      done
    else
      echo "PENDING — controller to measure: /bin/bash $TOOL_HOME/outside.sh $T $M whole"
    fi
    ;;
  chrome)
    export WORLD_CHROME="${OUTSIDE_CHROME_BIN:-/Applications/Google Chrome.app/Contents/MacOS/Google Chrome}"
    export WORLD_REQUIRE_PASSKEY_BROWSER=1
    if [ ! -x "$WORLD_CHROME" ]; then
      echo "INSTRUMENT FAILURE: Chrome pathname unavailable"
      bad=1
    else
      python3 "$TOOL_HOME/stem-inventory.py" "$T" "$TOOL_HOME/changed-$M" > "$L/chrome-inventory" || exit 2
      while read -r label package names; do
        [ "$label" = CHROME ] || continue
        base=$(printf '%s\n' "$names" | tr '|' '\n' | awk '!/^TestOperatorStartToPRInChrome$/' | paste -sd'|' -)
        [ -n "$base" ] || continue
        leg "chrome-${package##*/}" chrome_pair "$package" "^($base)\$" "^($names)\$"
      done < "$L/chrome-inventory"
    fi
    ;;
esac
if [ "$mode" != focused ]; then skips || bad=1; fi
printf 'GATE_RESULT %s\n' "$bad"
echo ALL_DONE
exit "$bad"
````

````bash commit-guards.sh
#!/bin/bash
# TREE LOGDIR M [outside|local]. Always collect every guard.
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
case "$M:$mode" in M1:outside|M1:local|M2:outside|M2:local|M3:outside|M3:local|M4:outside|M4:local) ;; *) exit 2;; esac
export PLAN_STICKY=1
guards='context-root parser-control verifygate-plain broker-plain lawratchet-plain broker-named lifecycle derivation semantic-share semantic-arms'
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
run_named context-root cmd/ailang-worldd "^TestSessionRootBudgets$"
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
# TREE M [budget|history|local]. Three base/stage pairs. Local rows bind no listener.
set -uo pipefail
TOOL_HOME=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOL_HOME/env.sh"
. "$TOOL_HOME/measure.sh"
T=$(cd "$1" && pwd -P) || exit 2
M=$2
mode=${3:-budget}
L=$(mktemp -d "$S/rt-race.$M.$mode.XXXXXX") || exit 2
export PLAN_STICKY=1
baseline="$S/rt-base"
case "$mode" in
  budget) regex='^(TestOperatorFinishRouteWorker|TestOperatorFinishRetainedWalkthrough|TestOperatorFinishMalformedNumstat|TestOperatorRunnerProcessHandoff)$';;
  history) baseline="$S/rt-pre-s11j"; regex='^(TestOperatorFinishRouteWorker|TestOperatorFinishRetainedWalkthrough)$';;
  local) regex='^(TestOperatorFinishWorktreeFence|TestOperatorFinishMalformedNumstat|TestOperatorRunnerProcessHandoff)$';;
  *) exit 2;;
esac
test -d "$baseline" || exit 2
echo "RACE_LOGS $L"
bad=0
for n in 1 2 3; do
  for side in base stage; do
    tree="$baseline"
    [ "$side" = base ] || tree="$T"
    tag="$n-$side"
    if ! measure_go "$tree" "$L" "$tag" cmd/ailang-worldd 750 -race -skip "$CMD_SKIP" -timeout 12m -v -run "$regex" ||
       ! all_pass "$L" "$tag"; then
      bad=1
      continue
    fi
    grep -E '^--- PASS: |^ok[[:space:]]' "$L/$tag.raw"
    awk '/^ok[[:space:]]/{sub(/s$/,"",$3);print $3}' "$L/$tag.raw" > "$L/$tag.seconds"
  done
  if [ -s "$L/$n-base.seconds" ] && [ -s "$L/$n-stage.seconds" ]; then
    awk 'NR==1 { b=$1; next } { printf "%.3f\n",$1-b }' "$L/$n-base.seconds" "$L/$n-stage.seconds" >> "$L/deltas"
    printf 'RACE_PAIR %s base=%s stage=%s delta=%s\n' "$n" "$(cat "$L/$n-base.seconds")" "$(cat "$L/$n-stage.seconds")" "$(tail -1 "$L/deltas")"
  fi
done
if [ "$bad" = 0 ] && [ "$(wc -l < "$L/deltas" | tr -d ' ')" = 3 ]; then
  awk -v mode="$mode" 'NR==1 || $1<m{m=$1} END{printf "RACE_MIN_DELTA %.3f\n",m;exit ((mode=="budget" || mode=="history") && m>12)}' "$L/deltas" || bad=1
else
  bad=1
fi
echo ALL_DONE
exit "$bad"
````

````bash store-race.sh
#!/bin/bash
set -uo pipefail
TOOL_HOME=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOL_HOME/env.sh"
. "$TOOL_HOME/measure.sh"
T=$1
L=$(mktemp -d "$S/rt-store-race.XXXXXX") || exit 2
case "${2:-store}" in
  store)
    p=host/store
    select='^(TestOperatorFinishRetainedSource|TestOperatorFinishSuccessorClaim|TestOperatorFinishRetryReady)$';;
  surfacepage)
    p=host/surfacepage
    select='^(TestOperatorCardLinkAllowlist|TestOperatorReviewDetachedLiveness)$';;
  *) exit 2;;
esac
rc=0
for n in 1 2 3; do
  for side in base stage; do
    tree="$S/rt-base"
    [ "$side" = base ] || tree="$T"
    tag="$n-$side"
    if measure_go "$tree" "$L" "$tag" "$p" 750 -race -timeout 12m -v -run "$select" && all_pass "$L" "$tag"; then
      grep -E '^--- PASS: |^ok[[:space:]]' "$L/$tag.raw"
      awk '/^ok[[:space:]]/{sub(/s$/,"",$3);print $3}' "$L/$tag.raw" > "$L/$tag.seconds"
    else
      rc=1
    fi
  done
  if [ -s "$L/$n-base.seconds" ] && [ -s "$L/$n-stage.seconds" ]; then
    awk 'NR==1 { b=$1; next } { printf "%.3f\n",$1-b }' "$L/$n-base.seconds" "$L/$n-stage.seconds" >> "$L/deltas"
    printf 'RACE_PAIR %s base=%s stage=%s delta=%s\n' "$n" "$(cat "$L/$n-base.seconds")" "$(cat "$L/$n-stage.seconds")" "$(tail -1 "$L/deltas")"
  fi
done
if [ "$rc" = 0 ]; then
  awk 'NR==1 || $1<m{m=$1} END{printf "RACE_MIN_DELTA %.3f\n",m;exit (NR!=3)}' "$L/deltas" || rc=1
fi
echo ALL_DONE
exit "$rc"
````

````bash base-probes.sh
#!/bin/bash
set -uo pipefail
TOOL_HOME=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOL_HOME/env.sh"
T=$1
export PLAN_STICKY=1
r=0
(cd "$T" && short_run 180 go test -count=1 -timeout 2m -v -run '^TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential$/^ScanOnlyFabricated$' ./host/broker/) || r=1
(cd "$T" && short_run 180 go test -count=1 -timeout 2m -v -run '^TestSessionRootBudgets$' ./cmd/ailang-worldd/) || r=1
if rg -n WORLD_CHROME "$T/.github/"; then r=1; else echo "CI_WORLD_CHROME 0"; fi
n=$(rg -c 'go test' "$T/.github/workflows/ci.yml") || r=1
printf 'CI_GO_TEST_CONTROL %s\n' "$n"
[ "${n:-0}" -gt 0 ] || r=1
echo ALL_DONE
exit "$r"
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

````bash selector-check.sh
#!/bin/bash
set -uo pipefail
TOOL_HOME=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOL_HOME/env.sh"
T=$1
export PLAN_STICKY=1
D=$(mktemp -d "$S/rt-selectors.XXXXXX") || exit 2
bad=0
for package in $(awk '{print $1}' "$TOOL_HOME/stem-list.txt" | LC_ALL=C sort -u); do
  tag=${package//\//-}
  raw="$D/$tag.out"
  if ! (cd "$T" && short_run 300 go test -count=1 -timeout 4m -list '^Test' "./$package/") > "$raw" 2>&1; then
    tail -25 "$raw"
    bad=1
    continue
  fi
  sed -n '/^PATH_LENGTH /p' "$raw"
  awk -v p="$package" '$1==p{print $2}' "$TOOL_HOME/stem-list.txt" > "$D/wanted"
  LC_ALL=C sort -u -o "$D/wanted" "$D/wanted"
  awk '/^Test[[:alnum:]_]+$/{print}' "$raw" | LC_ALL=C sort -u > "$D/available"
  comm -23 "$D/wanted" "$D/available" > "$D/missing"
  if [ -s "$D/missing" ]; then
    sed 's/^/MISSING /' "$D/missing"
    bad=1
  else
    printf 'STEMS_OK %s %s\n' "$package" "$(wc -l < "$D/wanted" | tr -d ' ')"
  fi
  if grep -Fxq TestEpisodeFinishFabricatedS11k "$D/available"; then bad=1; fi
done
echo "NEGATIVE TestEpisodeFinishFabricatedS11k MISSING"
echo ALL_DONE
exit "$bad"
````

````bash named-mutants.sh
#!/bin/bash
set -eu
T=$(cd "$(dirname "$0")" && pwd -P)
exec python3 "$T/named-mutants.py" "$@"
````

````bash bash-rehearse.sh
#!/bin/bash
set -uo pipefail
TOOL_HOME=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOL_HOME/env.sh"
run() {
  name=$1
  shift
  rc=0
  "$@" > "$S/rt-rehearse-$name.out" 2>&1 || rc=$?
  printf '%s %s\n' "$name" "$rc"
  printf '%s\n' "$rc" > "$S/rt-rehearse-$name.rc"
}
printf 'BASH %s\n' "$BASH_VERSION"
for f in "$S"/{env,accept,gates,snapshot,callers,outside,commit-guards,measure,numstat,race-cmd,store-race,base-probes,selectors,selector-check,named-mutants,apply,commit-M1,commit-M2,commit-M3,commit-M4,bash-rehearse}.sh; do
  run "syntax-${f##*/}" /bin/bash -n "$f"
done
run env /bin/bash -c 'set -eu; source "$1"; export PLAN_STICKY=1; short_run 10 true' env "$S/env.sh"
run selectors /bin/bash -c 'set -eu; source "$1"; test -n "$CMD_SAFE"' env "$S/selectors.sh"
run numstat /bin/bash "$S/numstat.sh" "$S/rt-base" "$S/st-M4" "$S/changed-M4"
for m in M1 M2 M3 M4; do
  for mode in focused whole chrome; do
    run "outside-$m-$mode" env PLAN_REHEARSE=1 /bin/bash "$S/outside.sh" "$S/st-$m" "$m" "$mode"
  done
  run "commit-$m" env PLAN_REHEARSE=1 /bin/bash "$S/commit-$m.sh"
done
run gates-M4 /bin/bash "$S/gates.sh" "$S/st-M4" M4 local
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
fake = "TestEpisodeFinishFabricatedS11k"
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
    chrome = {name for file, (_, names) in by_pkg[pkg].items() for name in names & tests
              if file.name.endswith("_chrome_test.go") or "InChrome" in name}
    if chrome:
        print("CHROME", pkg, "|".join(sorted(chrome)))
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

````python judge-input.py
"""Read-only import of the two judge specs. Keep edited texts byte-for-byte."""
import json
import sys
from pathlib import Path

ids = "cmd-missing-failopen cmd-deepequal-v2 cmd-base local-sha local-phase cmd-clean-config readback-config cmd-journal-owner cmd-journal-open retry-action-id last-kind tree-fields tree-modeonly".split()
judge = Path.home() / ".ailang/state/world-iter468/judge"
rows = {}
for filename in ("spec-m2.json", "spec-m2b.json"):
    for row in json.loads((judge / filename).read_text()):
        key = row["id"].removeprefix("j468-")
        if key in ids:
            row["source"] = filename
            row["outside"] = row["package"].startswith("cmd/")
            rows[key] = row
assert set(ids) == rows.keys()
json.dump([rows[k] for k in ids], sys.stdout, indent=2)
print()
````

````python repro.py
import hashlib
import json
import os
import re
import subprocess
import sys
from pathlib import Path

scratch = Path(__file__).resolve().parent
tree = Path(sys.argv[1]).resolve()
mode = sys.argv[2]
assert mode in ("local", "outside")
failed = False
for row in json.loads((scratch / "judge-base.json").read_text()):
    if len(sys.argv) > 3 and row["id"] not in sys.argv[3:]:
        continue
    selector = "^" + row["test"] + "$"
    cmd = ["go", "test", "-count=1", "-timeout", "12m", "-run", selector, "-v", "./" + row["package"] + "/"]
    saved = {}
    try:
        for edit in row["edits"]:
            path = tree / edit["path"]
            data = path.read_bytes()
            saved.setdefault(path, data)
            old, new = (edit[k].encode() for k in ("old", "new"))
            assert data.count(old) == 1, (path, data.count(old))
            path.write_bytes(data.replace(old, new))
            assert hashlib.sha256(path.read_bytes()).digest() != hashlib.sha256(data).digest()
        if row["outside"] and mode == "local":
            result = "PENDING-OUTSIDE"
        else:
            proc = subprocess.run(
                ["/bin/bash", "-c", 'set -eu; source "$1"; shift; short_run 735 "$@"', "env", str(scratch / "env.sh"), *cmd],
                cwd=tree, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True,
            )
            (scratch / ("base-" + row["id"] + ".out")).write_text(proc.stdout)
            ran = re.search(r"^--- (PASS|FAIL): Test", proc.stdout, re.M)
            if not ran or re.search(r"test timed out|BOUND EXCEEDED|\[build failed\]|listen tcp", proc.stdout):
                result = "INSTRUMENT-FAILURE"
            elif proc.returncode == 0:
                result = "SURVIVED"
            else:
                result = "DOES-NOT-REPRODUCE"
    except (AssertionError, OSError) as exc:
        print(f"EDIT ERROR {exc}")
        result = "INSTRUMENT-FAILURE"
    finally:
        for path, data in saved.items():
            path.write_bytes(data)
    import shlex
    print(row["id"], result, shlex.join(cmd), flush=True)
    failed |= result not in ("SURVIVED", "PENDING-OUTSIDE")
print("ALL_DONE")
sys.exit(int(failed))
````

````python named-mutants.py
"""TREE M [local|outside] [ID ...]. Per-id isolated source, compiled mutations, exact test failures."""
import hashlib
import json
import re
import shlex
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

scratch = Path(__file__).resolve().parent
tree, stage = Path(sys.argv[1]).resolve(), sys.argv[2]
mode = sys.argv[3] if len(sys.argv) > 3 else "outside"
only = sys.argv[4:]
assert mode in ("local","outside") and stage in ("M1","M2","M3","M4")
rows = [r for r in json.loads((scratch/"mutants.json").read_text()) if r["stage"]==stage]
if only:
    assert set(only) <= {r["id"] for r in rows}
    rows = [r for r in rows if r["id"] in only]
assert rows
runroot = Path(tempfile.mkdtemp(prefix=f"rt-named-{stage}-{mode}.", dir=scratch))
ledger = scratch/"mutants.ledger"
print("MUTATION_RUN", runroot, flush=True)

def named_result(raw, test, rc, signature):
    failed = set(re.findall(r"^\s*--- FAIL: (\S+)",raw,re.M))
    passed = set(re.findall(r"^\s*--- PASS: (\S+)",raw,re.M))
    if re.search(r"BOUND EXCEEDED|panic: test timed out|\[build failed\]|listen tcp|no tests to run",raw):
        return "INSTRUMENT-FAILURE"
    if rc == 0 and test in passed:
        return "SURVIVED"
    if rc != 0 and test in failed and signature and signature in raw:
        return "KILLED"
    return "INSTRUMENT-FAILURE"

assert named_result("    --- FAIL: TestControl/row (0.01s)\nfixture assertion", "TestControl/row", 1, "fixture assertion") == "KILLED"
assert named_result("    --- FAIL: TestControl/sibling (0.01s)\nfixture assertion", "TestControl/row", 1, "fixture assertion") == "INSTRUMENT-FAILURE"
assert named_result("    --- PASS: TestControl/row (0.01s)", "TestControl/row", 0, "") == "SURVIVED"
print("MUTANT_PARSER_CONTROL fired named=KILLED sibling=INSTRUMENT-FAILURE live=SURVIVED")
fail = False
proofs = [
    ("last-kind","last-kind-earlier-kind-live","last-kind-double"),
    ("local-phase","local-sha-on-reserved-live","local-phase-sha-double"),
    ("j-app-live-noconnected","m4-current-alone-live","m4-live-double"),
]
chosen = {row["id"] for row in rows}
combined = {a for a, single, double in proofs if {a,single,double} <= chosen}

def run(tree, args, log, chrome=False):
    script = 'set -eu; source "$1"; export PLAN_STICKY=1; if [ "$2" = yes ]; then export WORLD_CHROME="${OUTSIDE_CHROME_BIN:-/Applications/Google Chrome.app/Contents/MacOS/Google Chrome}" WORLD_REQUIRE_PASSKEY_BROWSER=1; fi; shift 2; short_run 735 "$@"'
    p = subprocess.run(["/bin/bash", "-c", script, "mutant", str(scratch/"env.sh"), "yes" if chrome else "no", *args],
        cwd=tree, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
    (runroot/log).write_text(p.stdout)
    return p

def record(row, result, why=""):
    msg=f'{row["id"]} {result} {row["test"]}'+("/"+row["subtest"] if row["subtest"] else "")
    if why:
        msg += " " + why
    print(msg,flush=True)
    with ledger.open("a") as out:
        print(stage,mode,msg,file=out)

for row in rows:
    id=row["id"]
    name=row["test"] + ("/"+row["subtest"] if row["subtest"] else "")
    selector="/".join("^"+re.escape(part)+"$" for part in name.split("/"))
    common=["go","test","-count=1","-timeout","12m"]
    package="./"+row["package"]+"/"
    cmd=[*common,"-run",selector,"-v",package]
    if row["outside"] and mode=="local":
        browser_env = 'WORLD_CHROME="${OUTSIDE_CHROME_BIN:-/Applications/Google Chrome.app/Contents/MacOS/Google Chrome}" WORLD_REQUIRE_PASSKEY_BROWSER=1 ' if row.get("chrome") else ""
        record(row,"SKIPPED","PENDING-OUTSIDE "+browser_env+shlex.join(cmd))
        continue
    want=row["expected"]
    # Rehearse locally on an export. Never edit the named stage or checkout.
    mutant=runroot/"tree"
    try:
        if not mutant.is_dir():
            shutil.copytree(tree, mutant, ignore=shutil.ignore_patterns(".git"))
        pristine=run(mutant,cmd,id+".pristine",row.get("chrome",False))
        if named_result(pristine.stdout,name,pristine.returncode,"") != "SURVIVED":
            raise ValueError(f"unmutated named test did not pass ({pristine.returncode})")
        saved={}
        for e in row["edits"]:
            f=mutant/e["path"]
            data=f.read_bytes()
            saved.setdefault(f,data)
            old,new=(e[k].encode() for k in ("old","new"))
            if not old or data.count(old)!=1:
                raise ValueError(f'{e["path"]} edit count={data.count(old)}')
            mutated=data.replace(old,new)
            if hashlib.sha256(mutated).digest()==hashlib.sha256(data).digest():
                raise ValueError(f'{e["path"]} file hash unchanged')
            f.write_bytes(mutated)
        if not saved:
            raise ValueError("no edits")
        for f in saved:
            if f.suffix==".js":
                check=run(mutant,["/opt/homebrew/bin/node","--check",str(f)],id+".js-compile")
                if check.returncode:
                    raise ValueError("JS compile fence failed")
        compile=run(mutant,[*common,"-run","^$",package],id+".compile")
        if compile.returncode:
            raise ValueError("Go test compile fence failed")
        got=run(mutant,cmd,id+".mutated",row.get("chrome",False))
        result=named_result(got.stdout,name,got.returncode,row["signature"])
        # A combined proof emits one disposition after both singles and the double.
        if result != "SURVIVED" or id not in combined:
            record(row,result)
        fail |= result != ("SURVIVED" if want=="EQUIVALENT-PROVEN" else want)
    except (OSError,ValueError) as e:
        fail=True
        record(row,"INSTRUMENT-FAILURE",str(e))
    finally:
        for path, data in locals().get("saved",{}).items():
            path.write_bytes(data)
        saved={}

for a, single, double in proofs:
    if a not in combined:
        continue
    seen={}
    for id in (a,single,double):
        log=runroot/(id+".mutated")
        if log.exists():
            row=next(r for r in rows if r["id"]==id)
            name=row["test"] + ("/"+row["subtest"] if row["subtest"] else "")
            raw=log.read_text()
            seen[id]=named_result(raw,name,int("FAIL\t" in raw or "\nFAIL\n" in raw),row["signature"])
    if seen=={a:"SURVIVED",single:"SURVIVED",double:"KILLED"}:
        record(next(r for r in rows if r["id"]==a),"EQUIVALENT-PROVEN","by "+double)
    elif seen:
        print("EQUIVALENCE INSTRUMENT-FAILURE", a, seen)
        if seen.get(a) == "SURVIVED":
            record(next(r for r in rows if r["id"]==a),"INSTRUMENT-FAILURE","incomplete combined proof")
        fail=True
shutil.rmtree(runroot/"tree",ignore_errors=True)
print("ALL_DONE")
sys.exit(int(fail))
````

````text changed-M1
cmd/ailang-worldd/operator_finish_retained_test.go
cmd/ailang-worldd/operator_finish_tree_test.go
host/store/operator_finish_successor_test.go
````

````text changed-M2
cmd/ailang-worldd/operator_finish_retained_test.go
cmd/ailang-worldd/operator_finish_tree_test.go
cmd/ailang-worldd/operator_runner_process_test.go
host/store/operator_finish_successor_test.go
````

````text changed-M3
cmd/ailang-worldd/operator_finish_retained_test.go
cmd/ailang-worldd/operator_finish_route_test.go
cmd/ailang-worldd/operator_finish_tree_test.go
cmd/ailang-worldd/operator_runner_process_test.go
cmd/ailang-worldd/operator_start_finish_chrome_test.go
host/store/operator_finish_successor_test.go
````

````text changed-M4
cmd/ailang-worldd/operator_finish_chrome_test.go
cmd/ailang-worldd/operator_finish_retained_test.go
cmd/ailang-worldd/operator_finish_route_test.go
cmd/ailang-worldd/operator_finish_tree_test.go
cmd/ailang-worldd/operator_runner_process_test.go
cmd/ailang-worldd/operator_start_finish_chrome_test.go
host/store/operator_finish_successor_test.go
host/surfacepage/operator_test.go
````

````text named-mutant-ids.txt
cmd-missing-failopen
cmd-deepequal-v2
cmd-base
cmd-clean-config
readback-config
cmd-journal-owner
cmd-journal-open
local-sha
tree-modeonly
tree-modeonly-deletion
tree-fields
retry-action-id
retry-action-id-cli-card
last-kind
last-kind-earlier-kind-live
last-kind-double
local-phase
local-sha-on-reserved-live
local-phase-sha-double
m1-must-live
m1-local-must-live
m2-runner-lock
m2-episode-lock
m2-live-owner
m2-must-live
m3-exact-pr-link
m3-lost-pr-readback
m3-must-live
j-daemon-outcome-guard
j-app-live-noconnected
m4-current-alone-live
m4-live-double
````

````json mutants.json
[
  {
    "id": "cmd-missing-failopen",
    "stage": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRetainedWalkthrough",
    "subtest": "conflicting-dirty-boundary",
    "expected": "KILLED",
    "signature": "conflicting boundary reached",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_successor.go",
        "old": "if errors.Is(err, store.ErrOperatorMissing) {",
        "new": "if err != nil {"
      }
    ]
  },
  {
    "id": "cmd-deepequal-v2",
    "stage": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRetainedWalkthrough",
    "subtest": "issue-report-drift",
    "expected": "KILLED",
    "signature": "issue accepted drift",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_successor.go",
        "old": "if !reflect.DeepEqual(current, m) {",
        "new": "if !reflect.DeepEqual(current, m) && false {"
      }
    ]
  },
  {
    "id": "cmd-base",
    "stage": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRetainedWalkthrough",
    "subtest": "moved-base",
    "expected": "KILLED",
    "signature": "retained review with a moved base",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_successor.go",
        "old": "clean.Config != previous.Commit.Snapshot.Config || !i.baseMatches(ctx)",
        "new": "clean.Config != previous.Commit.Snapshot.Config"
      }
    ]
  },
  {
    "id": "cmd-clean-config",
    "stage": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRetainedWalkthrough",
    "subtest": "review-config",
    "expected": "KILLED",
    "signature": "retained review accepted config drift",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_successor.go",
        "old": "|| clean.Config != previous.Commit.Snapshot.Config",
        "new": ""
      }
    ]
  },
  {
    "id": "readback-config",
    "stage": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRetainedWalkthrough",
    "subtest": "new-card-authorized/config-before-readback",
    "expected": "KILLED",
    "signature": "config drift crossed F6",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_readback.go",
        "old": "len(snapshot.Paths) != 0 || snapshot.Config != m.Commit.Snapshot.Config",
        "new": "len(snapshot.Paths) != 0"
      }
    ]
  },
  {
    "id": "cmd-journal-owner",
    "stage": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRetainedWalkthrough",
    "subtest": "carried-owner",
    "expected": "KILLED",
    "signature": "issue accepted a different commit owner",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_successor.go",
        "old": "carried.CommitKey.Owner != row.Owner ||",
        "new": ""
      }
    ]
  },
  {
    "id": "cmd-journal-open",
    "stage": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRetainedWalkthrough",
    "subtest": "carried-open-check",
    "expected": "KILLED",
    "signature": "issue accepted an extra open check",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_successor.go",
        "old": "carried.OpenCheck || ",
        "new": ""
      }
    ]
  },
  {
    "id": "local-sha",
    "stage": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRetainedWalkthrough",
    "subtest": "local-receipt-sha",
    "expected": "KILLED",
    "signature": "successor accepted the changed local receipt",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_local.go",
        "old": "j.CommitPhase != \"observed\" || j.Commit.SHA != m.Successor.SHA",
        "new": "j.CommitPhase != \"observed\""
      }
    ]
  },
  {
    "id": "tree-modeonly",
    "stage": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRetainedWalkthrough",
    "subtest": "tracked-mode",
    "expected": "KILLED",
    "signature": "tracked-only change passed retained review",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_tree.go",
        "old": "names = append(names, fields[2])",
        "new": "if fields[0] != \"0\" {\n\t\t\t\tnames = append(names, fields[2])\n\t\t\t}"
      }
    ]
  },
  {
    "id": "tree-modeonly-deletion",
    "stage": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRetainedWalkthrough",
    "subtest": "tracked-deletion",
    "expected": "KILLED",
    "signature": "tracked-only change passed retained review",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_tree.go",
        "old": "names = append(names, fields[2])",
        "new": "if fields[0] != \"0\" {\n\t\t\t\tnames = append(names, fields[2])\n\t\t\t}"
      }
    ]
  },
  {
    "id": "tree-fields",
    "stage": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishMalformedNumstat",
    "subtest": "missing-fields",
    "expected": "KILLED",
    "signature": "malformed numstat panicked",
    "outside": false,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_tree.go",
        "old": "len(fields) != 3",
        "new": "len(fields) < 0"
      }
    ]
  },
  {
    "id": "retry-action-id",
    "stage": "M1",
    "package": "host/store",
    "test": "TestOperatorFinishRetryReady",
    "subtest": "newest-terminal-action",
    "expected": "KILLED",
    "signature": "retry remedy was not exclusive",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "m.Successor == nil || m.Successor.Action.ID != row.ID",
        "new": "m.Successor == nil"
      }
    ]
  },
  {
    "id": "retry-action-id-cli-card",
    "stage": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRetainedWalkthrough",
    "subtest": "newest-terminal-remedy",
    "expected": "KILLED",
    "signature": "remedy want false",
    "outside": true,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "m.Successor == nil || m.Successor.Action.ID != row.ID",
        "new": "m.Successor == nil"
      }
    ]
  },
  {
    "id": "last-kind",
    "stage": "M1",
    "package": "host/store",
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "expired/last-kind-boundary",
    "expected": "EQUIVALENT-PROVEN",
    "signature": "",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "last.Kind != \"commit\" ||",
        "new": ""
      }
    ]
  },
  {
    "id": "last-kind-earlier-kind-live",
    "stage": "M1",
    "package": "host/store",
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "expired/last-kind-boundary",
    "expected": "SURVIVED",
    "signature": "",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "step.Kind != \"checks\" || ",
        "new": ""
      }
    ]
  },
  {
    "id": "last-kind-double",
    "stage": "M1",
    "package": "host/store",
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "expired/last-kind-boundary",
    "expected": "KILLED",
    "signature": "the exchanged boundary did not refuse",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "last.Kind != \"commit\" ||",
        "new": ""
      },
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "step.Kind != \"checks\" || ",
        "new": ""
      }
    ]
  },
  {
    "id": "local-phase",
    "stage": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRetainedWalkthrough",
    "subtest": "local-reserved-phase",
    "expected": "EQUIVALENT-PROVEN",
    "signature": "",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_local.go",
        "old": "j.CommitPhase != \"observed\" || j.Commit.SHA != m.Successor.SHA",
        "new": "j.Commit.SHA != m.Successor.SHA"
      }
    ]
  },
  {
    "id": "local-sha-on-reserved-live",
    "stage": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRetainedWalkthrough",
    "subtest": "local-reserved-phase",
    "expected": "SURVIVED",
    "signature": "",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_local.go",
        "old": "j.CommitPhase != \"observed\" || j.Commit.SHA != m.Successor.SHA",
        "new": "j.CommitPhase != \"observed\""
      }
    ]
  },
  {
    "id": "local-phase-sha-double",
    "stage": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRetainedWalkthrough",
    "subtest": "local-reserved-phase",
    "expected": "KILLED",
    "signature": "successor accepted the changed local receipt",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_local.go",
        "old": "j.CommitPhase != \"observed\" || j.Commit.SHA != m.Successor.SHA",
        "new": "j.Commit.SHA != m.Successor.SHA"
      },
      {
        "path": "cmd/ailang-worldd/operator_finish_local.go",
        "old": "if j.Commit.SHA != m.Successor.SHA {",
        "new": "if j.Commit.SHA != m.Successor.SHA && false {"
      }
    ]
  },
  {
    "id": "m1-must-live",
    "stage": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRetainedWalkthrough",
    "subtest": "post-check-report",
    "expected": "SURVIVED",
    "signature": "",
    "outside": true,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_successor.go",
        "old": "return out, nil\n}",
        "new": "return out, nil // retained control\n}"
      }
    ]
  },
  {
    "id": "m1-local-must-live",
    "stage": "M1",
    "package": "host/store",
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "expired/last-kind-boundary",
    "expected": "SURVIVED",
    "signature": "",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "last := steps[len(steps)-1]",
        "new": "last := steps[len(steps)-1] // control"
      }
    ]
  },
  {
    "id": "m2-runner-lock",
    "stage": "M2",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorRunnerProcessHandoff",
    "subtest": "after-exit",
    "expected": "KILLED",
    "signature": "runner-lock: expected pid",
    "outside": false,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_runner.go",
        "old": "syscall.LOCK_EX|syscall.LOCK_NB); err != nil {",
        "new": "syscall.LOCK_EX|syscall.LOCK_NB); err != nil && false {"
      }
    ]
  },
  {
    "id": "m2-episode-lock",
    "stage": "M2",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorRunnerProcessHandoff",
    "subtest": "after-exit",
    "expected": "KILLED",
    "signature": "episode-lock: expected pid",
    "outside": false,
    "edits": [
      {
        "path": "host/store/operator_episode_lock.go",
        "old": "syscall.LOCK_EX|syscall.LOCK_NB); err != nil {",
        "new": "syscall.LOCK_EX|syscall.LOCK_NB); err != nil && false {"
      }
    ]
  },
  {
    "id": "m2-live-owner",
    "stage": "M2",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorRunnerProcessHandoff",
    "subtest": "after-kill",
    "expected": "KILLED",
    "signature": "stale-runner: expected pid",
    "outside": false,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_card.go",
        "old": "err != nil || live.Owner != h.Owner",
        "new": "err != nil || live.Owner != h.Owner && false"
      }
    ]
  },
  {
    "id": "m2-must-live",
    "stage": "M2",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorRunnerProcessHandoff",
    "subtest": "after-kill",
    "expected": "SURVIVED",
    "signature": "",
    "outside": false,
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_runner.go",
        "old": "return openRunnerLock(path, os.O_CREATE)",
        "new": "return openRunnerLock(path, os.O_CREATE) // control"
      }
    ]
  },
  {
    "id": "m3-exact-pr-link",
    "stage": "M3",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorStartToPRInChrome",
    "subtest": "lost-reply-reconnect",
    "edits": [
      {
        "path": "host/daemon/surface_operator_read.go",
        "old": "id=\"operator-pr\" href=\"{{.Status.PRHref}}\"",
        "new": "id=\"operator-pr\" href=\"/somewhere-else\""
      }
    ],
    "signature": "exact recorded PR URL missing in Chrome",
    "expected": "KILLED",
    "outside": true,
    "chrome": true
  },
  {
    "id": "m3-lost-pr-readback",
    "stage": "M3",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorStartToPRInChrome",
    "subtest": "lost-reply-reconnect",
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_remote.go",
        "old": "if prStep.Version == 2 {",
        "new": "if prStep.Version == 2 && false {"
      }
    ],
    "signature": "finish turn:",
    "expected": "KILLED",
    "outside": true,
    "chrome": true
  },
  {
    "id": "m3-must-live",
    "stage": "M3",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorStartToPRInChrome",
    "subtest": "lost-reply-reconnect",
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_remote.go",
        "old": "if prStep.Version == 2 {",
        "new": "if prStep.Version == 2 { // live control"
      }
    ],
    "signature": "",
    "expected": "SURVIVED",
    "outside": true,
    "chrome": true
  },
  {
    "id": "j-daemon-outcome-guard",
    "stage": "M4",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishWalkthroughInChrome",
    "subtest": "decided-unread",
    "edits": [
      {
        "path": "host/daemon/surface_operator_read.go",
        "old": "found && v3.Outcome == \"\" && bytes.Equal",
        "new": "found && bytes.Equal"
      }
    ],
    "signature": "already decided card still offers confirmation",
    "expected": "KILLED",
    "outside": true,
    "chrome": true
  },
  {
    "id": "j-app-live-noconnected",
    "stage": "M4",
    "package": "host/surfacepage",
    "test": "TestOperatorReviewDetachedLiveness",
    "subtest": "detached-and-superseded",
    "edits": [
      {
        "path": "host/surfacepage/app/app.js",
        "old": "const live = () => current() && el.isConnected;",
        "new": "const live = () => current();"
      }
    ],
    "signature": "",
    "expected": "EQUIVALENT-PROVEN",
    "outside": false,
    "chrome": false
  },
  {
    "id": "m4-current-alone-live",
    "stage": "M4",
    "package": "host/surfacepage",
    "test": "TestOperatorReviewDetachedLiveness",
    "subtest": "detached-and-superseded",
    "edits": [
      {
        "path": "host/surfacepage/app/app.js",
        "old": "const live = () => current() && el.isConnected;",
        "new": "const live = () => el.isConnected;"
      }
    ],
    "signature": "",
    "expected": "SURVIVED",
    "outside": false,
    "chrome": false
  },
  {
    "id": "m4-live-double",
    "stage": "M4",
    "package": "host/surfacepage",
    "test": "TestOperatorReviewDetachedLiveness",
    "subtest": "detached-and-superseded",
    "edits": [
      {
        "path": "host/surfacepage/app/app.js",
        "old": "const live = () => current() && el.isConnected;",
        "new": "const live = () => current();"
      },
      {
        "path": "host/surfacepage/app/app.js",
        "old": "const live = () => current();",
        "new": "const live = () => true;"
      }
    ],
    "signature": "detached superseded panel sent a request",
    "expected": "KILLED",
    "outside": false,
    "chrome": false
  }
]
````

````json judge-base.json
[
  {
    "id": "j468-cmd-missing-failopen",
    "package": "cmd/ailang-worldd",
    "test": "(TestOperatorFinishRetainedWalkthrough|TestOperatorFinishRouteWorker)",
    "subtest": null,
    "kind": "kill",
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_successor.go",
        "old": "if errors.Is(err, store.ErrOperatorMissing) {",
        "new": "if err != nil {"
      }
    ],
    "source": "spec-m2.json",
    "outside": true
  },
  {
    "id": "j468-cmd-deepequal-v2",
    "package": "cmd/ailang-worldd",
    "test": "(TestOperatorFinishRetainedWalkthrough|TestOperatorFinishRouteWorker)",
    "subtest": null,
    "kind": "kill",
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_successor.go",
        "old": "if !reflect.DeepEqual(current, m) {",
        "new": "if !reflect.DeepEqual(current, m) && false {"
      }
    ],
    "source": "spec-m2b.json",
    "outside": true
  },
  {
    "id": "j468-cmd-base",
    "package": "cmd/ailang-worldd",
    "test": "(TestOperatorFinishRetainedWalkthrough|TestOperatorFinishRouteWorker)",
    "subtest": null,
    "kind": "kill",
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_successor.go",
        "old": "clean.Config != previous.Commit.Snapshot.Config || !i.baseMatches(ctx)",
        "new": "clean.Config != previous.Commit.Snapshot.Config"
      }
    ],
    "source": "spec-m2.json",
    "outside": true
  },
  {
    "id": "j468-local-sha",
    "package": "cmd/ailang-worldd",
    "test": "(TestOperatorFinishRetainedWalkthrough|TestOperatorFinishRouteWorker)",
    "subtest": null,
    "kind": "kill",
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_local.go",
        "old": "j.CommitPhase != \"observed\" || j.Commit.SHA != m.Successor.SHA",
        "new": "j.CommitPhase != \"observed\""
      }
    ],
    "source": "spec-m2.json",
    "outside": true
  },
  {
    "id": "j468-local-phase",
    "package": "cmd/ailang-worldd",
    "test": "(TestOperatorFinishRetainedWalkthrough|TestOperatorFinishRouteWorker)",
    "subtest": null,
    "kind": "kill",
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_local.go",
        "old": "j.CommitPhase != \"observed\" || j.Commit.SHA != m.Successor.SHA",
        "new": "j.Commit.SHA != m.Successor.SHA"
      }
    ],
    "source": "spec-m2.json",
    "outside": true
  },
  {
    "id": "j468-cmd-clean-config",
    "package": "cmd/ailang-worldd",
    "test": "(TestOperatorFinishRetainedWalkthrough|TestOperatorFinishRouteWorker)",
    "subtest": null,
    "kind": "kill",
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_successor.go",
        "old": "|| clean.Config != previous.Commit.Snapshot.Config",
        "new": ""
      }
    ],
    "source": "spec-m2.json",
    "outside": true
  },
  {
    "id": "j468-readback-config",
    "package": "cmd/ailang-worldd",
    "test": "(TestOperatorFinishRetainedWalkthrough|TestOperatorFinishRouteWorker)",
    "subtest": null,
    "kind": "kill",
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_readback.go",
        "old": "len(snapshot.Paths) != 0 || snapshot.Config != m.Commit.Snapshot.Config",
        "new": "len(snapshot.Paths) != 0"
      }
    ],
    "source": "spec-m2.json",
    "outside": true
  },
  {
    "id": "j468-cmd-journal-owner",
    "package": "cmd/ailang-worldd",
    "test": "(TestOperatorFinishRetainedWalkthrough|TestOperatorFinishRouteWorker)",
    "subtest": null,
    "kind": "kill",
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_successor.go",
        "old": "carried.CommitKey.Owner != row.Owner ||",
        "new": ""
      }
    ],
    "source": "spec-m2.json",
    "outside": true
  },
  {
    "id": "j468-cmd-journal-open",
    "package": "cmd/ailang-worldd",
    "test": "(TestOperatorFinishRetainedWalkthrough|TestOperatorFinishRouteWorker)",
    "subtest": null,
    "kind": "kill",
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_successor.go",
        "old": "carried.OpenCheck || ",
        "new": ""
      }
    ],
    "source": "spec-m2.json",
    "outside": true
  },
  {
    "id": "j468-retry-action-id",
    "package": "host/store",
    "test": "(TestOperatorFinishRetainedSource|TestOperatorFinishSuccessorClaim|TestOperatorFinishRetryReady)",
    "subtest": null,
    "kind": "kill",
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "m.Successor == nil || m.Successor.Action.ID != row.ID",
        "new": "m.Successor == nil"
      }
    ],
    "source": "spec-m2.json",
    "outside": false
  },
  {
    "id": "j468-last-kind",
    "package": "host/store",
    "test": "(TestOperatorFinishRetainedSource|TestOperatorFinishSuccessorClaim|TestOperatorFinishRetryReady)",
    "subtest": null,
    "kind": "kill",
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "last.Kind != \"commit\" ||",
        "new": ""
      }
    ],
    "source": "spec-m2.json",
    "outside": false
  },
  {
    "id": "j468-tree-fields",
    "package": "cmd/ailang-worldd",
    "test": "(TestOperatorFinishRetainedWalkthrough|TestOperatorFinishRouteWorker)",
    "subtest": null,
    "kind": "kill",
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_tree.go",
        "old": "len(fields) != 3",
        "new": "len(fields) < 0"
      }
    ],
    "source": "spec-m2.json",
    "outside": true
  },
  {
    "id": "j468-tree-modeonly",
    "package": "cmd/ailang-worldd",
    "test": "(TestOperatorFinishRetainedWalkthrough|TestOperatorFinishRouteWorker)",
    "subtest": null,
    "kind": "kill",
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_tree.go",
        "old": "names = append(names, fields[2])",
        "new": "if fields[0] != \"0\" {\n\t\t\t\tnames = append(names, fields[2])\n\t\t\t}"
      }
    ],
    "source": "spec-m2.json",
    "outside": true
  }
]
````

## 7. Executor and snapshot contract

Executor lane `codex:gpt-6.2-sol`. Run exactly the `bash apply` fence, once, at the base with the two plan files present. The block extracts each named unified patch and applies only with `/usr/bin/patch -p1 -E`. Cumulative snapshots contain changed paths, DELETED, STATUS and verified MANIFEST.sha256. It runs only fast local acceptance. The planner used the exact extracted block and verified all four cumulative exports against the staged trees. Rehearsal at a fresh archive uses `PLAN_APPLY_MODE=rehearsal`; default executor mode writes to the controller's snapshot and execution directories.

````bash extract-apply
PLAN=design_docs/planned/w-world-address-bar-verbs-v4s11k-sprint-plan.md
awk '$0=="````bash apply"{on=1; next} on && $0=="````"{exit} on{print}' "$PLAN" | /bin/bash
````

````bash apply
(
set -euo pipefail
export GIT_OPTIONAL_LOCKS=0
B=bab76fa924f02168e774e3db5a3685a2ff233cf7
WT=/Users/voightkampff/.ailang-slots/ailang-world/world/exec-1
STATE="$HOME/.ailang/state/world-iter469"
S="$STATE/plan-scratch"
PLAN="$WT/design_docs/planned/w-world-address-bar-verbs-v4s11k-sprint-plan.md"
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
for m in M1 M2 M3 M4; do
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
TOOL_HOME="$HOME/.ailang/state/world-iter469/plan-scratch"
. "$TOOL_HOME/env.sh"
M=M1
L=$(mktemp -d "$S/rt-commit.$M.XXXXXX") || exit 2
T="$WORKTREE"
if [ "${PLAN_REHEARSE:-0}" = 1 ]; then T="$S/st-$M"; fi
accept=0 guards=0
EXEC_LOG_ROOT="$L" /bin/bash "$TOOL_HOME/accept.sh" "$T" "$M" outside || accept=$?
if [ "$M" = M4 ]; then
  mode=outside
  if [ "${PLAN_REHEARSE:-0}" = 1 ]; then mode=local; fi
  if [ "$mode" = local ] && [ -f "$S/rt-final-guards.rc" ]; then
    guards=$(cat "$S/rt-final-guards.rc")
    echo "REHEARSED LOCAL COMMIT GUARDS rc=$guards $S/rt-final-guards"
  else
    /bin/bash "$TOOL_HOME/commit-guards.sh" "$T" "$L/guards" "$M" "$mode" || guards=$?
  fi
fi
printf 'COMMIT_RESULTS %s accept=%s guards=%s logs=%s\n' "$M" "$accept" "$guards" "$L"
[ "$accept" -eq 0 ] && [ "$guards" -eq 0 ] || exit 1
echo "COMMIT_TEST_OK $M"
````

````bash commit-M2
#!/bin/bash
set -uo pipefail
TOOL_HOME="$HOME/.ailang/state/world-iter469/plan-scratch"
. "$TOOL_HOME/env.sh"
M=M2
L=$(mktemp -d "$S/rt-commit.$M.XXXXXX") || exit 2
T="$WORKTREE"
if [ "${PLAN_REHEARSE:-0}" = 1 ]; then T="$S/st-$M"; fi
accept=0 guards=0
EXEC_LOG_ROOT="$L" /bin/bash "$TOOL_HOME/accept.sh" "$T" "$M" outside || accept=$?
if [ "$M" = M4 ]; then
  mode=outside
  if [ "${PLAN_REHEARSE:-0}" = 1 ]; then mode=local; fi
  if [ "$mode" = local ] && [ -f "$S/rt-final-guards.rc" ]; then
    guards=$(cat "$S/rt-final-guards.rc")
    echo "REHEARSED LOCAL COMMIT GUARDS rc=$guards $S/rt-final-guards"
  else
    /bin/bash "$TOOL_HOME/commit-guards.sh" "$T" "$L/guards" "$M" "$mode" || guards=$?
  fi
fi
printf 'COMMIT_RESULTS %s accept=%s guards=%s logs=%s\n' "$M" "$accept" "$guards" "$L"
[ "$accept" -eq 0 ] && [ "$guards" -eq 0 ] || exit 1
echo "COMMIT_TEST_OK $M"
````

````bash commit-M3
#!/bin/bash
set -uo pipefail
TOOL_HOME="$HOME/.ailang/state/world-iter469/plan-scratch"
. "$TOOL_HOME/env.sh"
M=M3
L=$(mktemp -d "$S/rt-commit.$M.XXXXXX") || exit 2
T="$WORKTREE"
if [ "${PLAN_REHEARSE:-0}" = 1 ]; then T="$S/st-$M"; fi
accept=0 guards=0
EXEC_LOG_ROOT="$L" /bin/bash "$TOOL_HOME/accept.sh" "$T" "$M" outside || accept=$?
if [ "$M" = M4 ]; then
  mode=outside
  if [ "${PLAN_REHEARSE:-0}" = 1 ]; then mode=local; fi
  if [ "$mode" = local ] && [ -f "$S/rt-final-guards.rc" ]; then
    guards=$(cat "$S/rt-final-guards.rc")
    echo "REHEARSED LOCAL COMMIT GUARDS rc=$guards $S/rt-final-guards"
  else
    /bin/bash "$TOOL_HOME/commit-guards.sh" "$T" "$L/guards" "$M" "$mode" || guards=$?
  fi
fi
printf 'COMMIT_RESULTS %s accept=%s guards=%s logs=%s\n' "$M" "$accept" "$guards" "$L"
[ "$accept" -eq 0 ] && [ "$guards" -eq 0 ] || exit 1
echo "COMMIT_TEST_OK $M"
````

````bash commit-M4
#!/bin/bash
set -uo pipefail
TOOL_HOME="$HOME/.ailang/state/world-iter469/plan-scratch"
. "$TOOL_HOME/env.sh"
M=M4
L=$(mktemp -d "$S/rt-commit.$M.XXXXXX") || exit 2
T="$WORKTREE"
if [ "${PLAN_REHEARSE:-0}" = 1 ]; then T="$S/st-$M"; fi
accept=0 guards=0
EXEC_LOG_ROOT="$L" /bin/bash "$TOOL_HOME/accept.sh" "$T" "$M" outside || accept=$?
if [ "$M" = M4 ]; then
  mode=outside
  if [ "${PLAN_REHEARSE:-0}" = 1 ]; then mode=local; fi
  if [ "$mode" = local ] && [ -f "$S/rt-final-guards.rc" ]; then
    guards=$(cat "$S/rt-final-guards.rc")
    echo "REHEARSED LOCAL COMMIT GUARDS rc=$guards $S/rt-final-guards"
  else
    /bin/bash "$TOOL_HOME/commit-guards.sh" "$T" "$L/guards" "$M" "$mode" || guards=$?
  fi
fi
printf 'COMMIT_RESULTS %s accept=%s guards=%s logs=%s\n' "$M" "$accept" "$guards" "$L"
[ "$accept" -eq 0 ] && [ "$guards" -eq 0 ] || exit 1
echo "COMMIT_TEST_OK $M"
````

````text executor-rehearsal
APPLY_LOG_ROOT /Users/voightkampff/.ailang/state/world-iter469/plan-scratch/rt-apply/run.F0X0UL
APPLY_TREE /Users/voightkampff/.ailang/state/world-iter469/plan-scratch/rt-apply/run.F0X0UL/export
patching file 'cmd/ailang-worldd/operator_finish_retained_test.go'
patching file 'cmd/ailang-worldd/operator_finish_tree_test.go'
patching file 'host/store/operator_finish_successor_test.go'
APPLY_OK M1
ACCEPT_LOGS /Users/voightkampff/.ailang/state/world-iter469/plan-scratch/rt-apply/run.F0X0UL/logs/accept.M1.fast.9r706A
FAILSET_CONTROL host/store TestParserPositive
NEGATIVE TestEpisodeFinishFabricatedS11k MISSING
FAILSET_CONTROL host/store TestParserPositive
FOCUSED_LEG ailang-worldd rc=0
FAILSET_CONTROL host/store TestParserPositive
FOCUSED_LEG daemon rc=0
FAILSET_CONTROL host/store TestParserPositive
FOCUSED_LEG appmanifest rc=0
FAILSET_CONTROL host/store TestParserPositive
FOCUSED_LEG store rc=0
FAILSET_CONTROL host/store TestParserPositive
FOCUSED_LEG surfacepage rc=0
FAILSET_CONTROL host/store TestParserPositive
FOCUSED_LEG lawratchet rc=0
ACCEPT_OK M1 fast
SNAPSHOT_FILES M1 status=3 deleted=0 manifest=3
SNAPSHOT_OK M1
ROUND_TRIP_OK M1 diff-r=0
patching file 'cmd/ailang-worldd/operator_runner_process_test.go'
APPLY_OK M2
ACCEPT_LOGS /Users/voightkampff/.ailang/state/world-iter469/plan-scratch/rt-apply/run.F0X0UL/logs/accept.M2.fast.QUI92g
FAILSET_CONTROL host/store TestParserPositive
NEGATIVE TestEpisodeFinishFabricatedS11k MISSING
FAILSET_CONTROL host/store TestParserPositive
FOCUSED_LEG ailang-worldd rc=0
FAILSET_CONTROL host/store TestParserPositive
FOCUSED_LEG daemon rc=0
FAILSET_CONTROL host/store TestParserPositive
FOCUSED_LEG appmanifest rc=0
FAILSET_CONTROL host/store TestParserPositive
FOCUSED_LEG store rc=0
FAILSET_CONTROL host/store TestParserPositive
FOCUSED_LEG surfacepage rc=0
FAILSET_CONTROL host/store TestParserPositive
FOCUSED_LEG lawratchet rc=0
ACCEPT_OK M2 fast
SNAPSHOT_FILES M2 status=4 deleted=0 manifest=4
SNAPSHOT_OK M2
ROUND_TRIP_OK M2 diff-r=0
patching file 'cmd/ailang-worldd/operator_finish_route_test.go'
patching file 'cmd/ailang-worldd/operator_start_finish_chrome_test.go'
APPLY_OK M3
ACCEPT_LOGS /Users/voightkampff/.ailang/state/world-iter469/plan-scratch/rt-apply/run.F0X0UL/logs/accept.M3.fast.bfxDow
FAILSET_CONTROL host/store TestParserPositive
NEGATIVE TestEpisodeFinishFabricatedS11k MISSING
FAILSET_CONTROL host/store TestParserPositive
FOCUSED_LEG ailang-worldd rc=0
FAILSET_CONTROL host/store TestParserPositive
FOCUSED_LEG daemon rc=0
FAILSET_CONTROL host/store TestParserPositive
FOCUSED_LEG appmanifest rc=0
FAILSET_CONTROL host/store TestParserPositive
FOCUSED_LEG store rc=0
FAILSET_CONTROL host/store TestParserPositive
FOCUSED_LEG surfacepage rc=0
FAILSET_CONTROL host/store TestParserPositive
FOCUSED_LEG lawratchet rc=0
ACCEPT_OK M3 fast
SNAPSHOT_FILES M3 status=6 deleted=0 manifest=6
SNAPSHOT_OK M3
ROUND_TRIP_OK M3 diff-r=0
patching file 'cmd/ailang-worldd/operator_finish_chrome_test.go'
patching file 'cmd/ailang-worldd/operator_finish_route_test.go'
patching file 'host/surfacepage/operator_test.go'
APPLY_OK M4
ACCEPT_LOGS /Users/voightkampff/.ailang/state/world-iter469/plan-scratch/rt-apply/run.F0X0UL/logs/accept.M4.fast.9hJgFO
FAILSET_CONTROL host/store TestParserPositive
NEGATIVE TestEpisodeFinishFabricatedS11k MISSING
FAILSET_CONTROL host/store TestParserPositive
FOCUSED_LEG ailang-worldd rc=0
FAILSET_CONTROL host/store TestParserPositive
FOCUSED_LEG daemon rc=0
FAILSET_CONTROL host/store TestParserPositive
FOCUSED_LEG appmanifest rc=0
FAILSET_CONTROL host/store TestParserPositive
FOCUSED_LEG store rc=0
FAILSET_CONTROL host/store TestParserPositive
FOCUSED_LEG surfacepage rc=0
FAILSET_CONTROL host/store TestParserPositive
FOCUSED_LEG lawratchet rc=0
ACCEPT_OK M4 fast
SNAPSHOT_FILES M4 status=8 deleted=0 manifest=8
SNAPSHOT_OK M4
ROUND_TRIP_OK M4 diff-r=0
FINAL_APPLY_RC 0
````

## 8. S11l — the remainder

All ordered S11k code fits. The outstanding acceptance is outside: real-listener base reproductions and named mutant rows, three Chrome pairs and the cumulative race/fail-set readings. A real failure or unexpected survivor is sent back with that ledger while this sprint is still open. The pre-existing load-sensitive cases are tracked by the controller's baseline. The judge-456 bytes, expiry and state guards remain covered by their existing RouteWorker rows. Browser coverage newly pins approved-but-unread, as requested. The reviewed row 243 sequence and row 274 follow the iteration-468 record.

## Appendix P. Compiled patches

### M1 — Judge-468 test carries

````diff M1
--- a/cmd/ailang-worldd/operator_finish_retained_test.go
+++ b/cmd/ailang-worldd/operator_finish_retained_test.go
@@ -157,13 +157,18 @@
 		filePaths := []string{filepath.Join(f.path(), ".git"), filepath.Join(admin, "HEAD"),
 			filepath.Join(admin, "index"), filepath.Join(admin, "gitdir"), filepath.Join(admin, "commondir"), filepath.Join(f.home, "gh-call-log"),
 			filepath.Join(f.path(), "extra-change"), filepath.Join(f.path(), x.filename), filepath.Join(admin, "logs", "HEAD"),
-			filepath.Join(x.repo.repo, ".git", "config")}
+			filepath.Join(x.repo.repo, ".git", "config"), filepath.Join(x.repo.repo, ".git", "packed-refs"),
+			filepath.Join(x.repo.repo, ".git", "refs", "heads", start.Base.Branch)}
 		files := make([]string, len(filePaths))
 		for i, path := range filePaths {
 			data, err := os.ReadFile(path)
 			switch {
 			case err == nil:
-				files[i] = fmt.Sprintf("%d:%s", bytes.Count(data, []byte{'\n'}), serviceHash(data))
+				info, err := os.Lstat(path)
+				if err != nil {
+					t.Fatal(err)
+				}
+				files[i] = fmt.Sprintf("%o:%d:%s", info.Mode(), bytes.Count(data, []byte{'\n'}), serviceHash(data))
 			case errors.Is(err, os.ErrNotExist):
 				files[i] = "absent"
 			default:
@@ -251,8 +256,111 @@
 				}
 			}
 			t.Fatalf("dirty worktree refusal changed state: %v", err)
+		}
+	})
+	t.Run("conflicting-dirty-boundary", func(t *testing.T) {
+		const state = "UPDATE operator_actions SET state=? WHERE id=?"
+		f.exec(t, state, "failed", prior.ID) // no definitive no-send push reservation
+		defer f.exec(t, state, "expired", prior.ID)
+		original := readStartFixtureFile(t, x.change)
+		seedStartFixtureFile(t, x.change, []byte("another attributed change\n"))
+		defer seedStartFixtureFile(t, x.change, original)
+		before := snapshot(priorStatus)
+		if _, _, _, err := ro.OperatorFinishRetained(ctx, start.Episode); !errors.Is(err, store.ErrOperatorConflict) {
+			t.Fatalf("want a committed conflicting boundary: %v", err)
+		}
+		if ordinary, err := in.frozen(ctx); err != nil || len(ordinary.Commit.Snapshot.Paths) != 1 ||
+			len(ordinary.Unattributed)+len(ordinary.Protected) != 0 {
+			t.Fatalf("ordinary fallback would not admit this attributed change: %+v %v", ordinary, err)
+		}
+		if _, err := in.freshReview(ctx, f.c, ro); !errors.Is(err, errOperatorFinishReview) ||
+			!errors.Is(err, store.ErrOperatorConflict) || snapshot(priorStatus) != before {
+			t.Fatalf("conflicting boundary reached ordinary review or changed evidence: %v", err)
+		}
+	})
+	t.Run("moved-base", func(t *testing.T) {
+		baseRef := "refs/heads/" + start.Base.Branch
+		if git("rev-parse", "--verify", baseRef) != start.Base.SHA || ref.SHA == start.Base.SHA {
+			t.Fatal("fixture requires distinct existing base and retained commits")
+		}
+		git("update-ref", baseRef, ref.SHA, start.Base.SHA)
+		defer git("update-ref", baseRef, start.Base.SHA, ref.SHA)
+		before := snapshot(priorStatus)
+		if _, err := in.retainedReview(ctx, f.c, ref, source, evidence); !errors.Is(err, errOperatorFinishFence) ||
+			snapshot(priorStatus) != before {
+			t.Fatalf("retained review with a moved base: %v", err)
+		}
+	})
+	changeConfig := func(t *testing.T) {
+		t.Helper()
+		path := filepath.Join(in.git.common, "config")
+		raw := readStartFixtureFile(t, path)
+		// An allowed config change preserves semantics but invalidates the signed digest.
+		seedStartFixtureFile(t, path, append(raw, []byte("\n# fixture drift\n")...))
+		t.Cleanup(func() { seedStartFixtureFile(t, path, raw) })
+	}
+	t.Run("review-config", func(t *testing.T) {
+		changeConfig(t)
+		clean, _, err := in.git.snapshot(ctx, start)
+		_, signed, _, decodeErr := finishManifestForRow(f.c, source)
+		if err != nil || decodeErr != nil || clean.Config == signed.Commit.Snapshot.Config ||
+			len(clean.Paths) != 0 || !in.baseMatches(ctx) {
+			t.Fatalf("config fixture crossed a different fence: %v %v", err, decodeErr)
 		}
+		before := snapshot(priorStatus)
+		if _, err := in.retainedReview(ctx, f.c, ref, source, evidence); !errors.Is(err, errOperatorFinishFence) ||
+			snapshot(priorStatus) != before {
+			t.Fatalf("retained review accepted config drift or changed evidence: %v", err)
+		}
 	})
+	for _, arm := range []struct{ name, mode string }{{"tracked-deletion", "0"}, {"tracked-mode", "100755"}} {
+		t.Run(arm.name, func(t *testing.T) {
+			stat, err := os.Stat(x.change)
+			if err != nil || stat.Mode()&0111 != 0 || git("ls-files", "--", x.filename) != x.filename {
+				t.Fatalf("need an existing nonexecutable tracked file: %v", err)
+			}
+			cleanTree, _, err := in.git.snapshot(ctx, start)
+			if err != nil || len(cleanTree.Paths) != 0 {
+				t.Fatalf("ordinary signed snapshot was not clean: %v", err)
+			}
+			raw := readStartFixtureFile(t, x.change)
+			restore := func() {
+				if err := os.WriteFile(x.change, raw, stat.Mode().Perm()); err != nil {
+					t.Fatal(err)
+				}
+				if err := os.Chmod(x.change, stat.Mode().Perm()); err != nil {
+					t.Fatal(err)
+				}
+			}
+			t.Cleanup(restore)
+			if arm.mode == "0" {
+				err = os.Remove(x.change)
+			} else {
+				err = os.Chmod(x.change, stat.Mode().Perm()|0100)
+			}
+			if err != nil {
+				t.Fatal(err)
+			}
+			before := snapshot(priorStatus)
+			_, refusal := in.retainedReview(ctx, f.c, ref, source, evidence)
+			dirty, _, snapErr := in.git.snapshot(ctx, start)
+			if !errors.Is(refusal, errOperatorFinishFence) || snapErr != nil || len(dirty.Paths) != 1 ||
+				dirty.Paths[0].Path != x.filename || dirty.Paths[0].Mode != arm.mode || snapshot(priorStatus) != before {
+				t.Fatalf("tracked-only change passed retained review or changed evidence: %v, %v, %+v", refusal, snapErr, dirty.Paths)
+			}
+			ordinary, err := in.frozen(ctx)
+			if err != nil || !reflect.DeepEqual(ordinary.Commit.Snapshot, dirty) || len(ordinary.Unattributed)+len(ordinary.Protected) != 0 ||
+				snapshot(priorStatus) != before {
+				t.Fatalf("ordinary review did not describe the deliberate tracked change: %v", err)
+			}
+			restore()
+			afterRestore := snapshot(priorStatus)
+			work := operatorFinishWork{git: in.git, report: in.report, manifest: ordinary}
+			if _, err := work.inputs(ctx); !errors.Is(err, errOperatorFinishReview) || snapshot(priorStatus) != afterRestore {
+				t.Fatalf("ordinary preparation accepted drift from its approved tracked change: %v", err)
+			}
+		})
+	}
 	t.Run("head", func(t *testing.T) {
 		_, m, _, err := finishManifestForRow(f.c, source)
 		if err != nil {
@@ -322,6 +430,68 @@
 		reflect.DeepEqual(claimed.Challenge, prior.Challenge) || journal(claimed).Commit != kept.Commit {
 		t.Fatalf("successor claim did not carry only the local checkpoint: %+v", claimed)
 	}
+	t.Run("issue-report-drift", func(t *testing.T) {
+		_, signed, _, err := finishManifestForRow(f.c, claimed)
+		if err != nil {
+			t.Fatal(err)
+		}
+		x.rep.TotalCalls++
+		t.Cleanup(func() { x.rep.TotalCalls-- })
+		current, err := f.env.finishInputs(ctx, f.c, f.src, ro, start.Episode, nil)
+		if err != nil || current.manifest.Report == signed.Report || !finishReviewInputsMatch(current.manifest, signed) {
+			t.Fatalf("signed successor did not encounter isolated report drift: %v", err)
+		}
+		before := snapshot(nextStatus)
+		if err := turn(); !errors.Is(err, errOperatorFinishReview) || snapshot(nextStatus) != before {
+			t.Fatalf("issue accepted drift or changed evidence: %v", err)
+		}
+	})
+	t.Run("carried-owner", func(t *testing.T) {
+		const query = "UPDATE operator_action_steps SET owner=? WHERE action_id=? AND kind='commit'"
+		f.exec(t, query, "unexpected-carried-owner", claimed.ID)
+		t.Cleanup(func() { f.exec(t, query, claimed.Owner, claimed.ID) })
+		before := snapshot(nextStatus)
+		if err := turn(); !errors.Is(err, errOperatorFinishJournalBody) || snapshot(nextStatus) != before {
+			t.Fatalf("issue accepted a different commit owner or changed evidence: %v", err)
+		}
+	})
+	t.Run("carried-open-check", func(t *testing.T) {
+		identity := claimed.ID + ":01"
+		f.exec(t, "INSERT INTO operator_action_steps(kind,identity,action_id,phase,version,owner,created_at) VALUES('checks',?,?,'reserved',1,?,?)",
+			identity, claimed.ID, claimed.Owner, f.now)
+		t.Cleanup(func() { f.exec(t, "DELETE FROM operator_action_steps WHERE kind='checks' AND identity=?", identity) })
+		before := snapshot(nextStatus)
+		if err := turn(); !errors.Is(err, errOperatorFinishJournalBody) || snapshot(nextStatus) != before {
+			t.Fatalf("issue accepted an extra open check or changed evidence: %v", err)
+		}
+	})
+	for _, arm := range []string{"local-receipt-sha", "local-reserved-phase"} {
+		t.Run(arm, func(t *testing.T) {
+			action, manifest, generation, err := finishManifestForRow(f.c, claimed)
+			if err != nil {
+				t.Fatal(err)
+			}
+			prep, err := verifyOperatorFinishPrep(ctx, ro, action, f.now, operatorPreparationCAS(claimed), claimed.Owner)
+			if err != nil || !prep.claimed() || manifest.Successor == nil {
+				t.Fatalf("need the verified successor claim: %v", err)
+			}
+			receipt := recordFixtureJSON(t, kept.Commit)
+			const change = "UPDATE operator_action_steps SET phase=?,receipt=? WHERE action_id=? AND kind='commit'"
+			t.Cleanup(func() { f.exec(t, change, "observed", receipt, claimed.ID) })
+			if arm == "local-receipt-sha" {
+				wrong := kept.Commit
+				wrong.SHA = start.Base.SHA // another real commit, distinct from the retained HEAD
+				f.exec(t, change, "observed", recordFixtureJSON(t, wrong), claimed.ID)
+			} else {
+				f.exec(t, change, "reserved", nil, claimed.ID)
+			}
+			w := operatorFinishWork{prep: prep, generation: generation, manifest: manifest, report: in.report, read: ro}
+			before := snapshot(nextStatus)
+			if err := runEpisodeFinishWithPrep(ctx, w); !errors.Is(err, errOperatorFinishUncertain) || snapshot(nextStatus) != before {
+				t.Fatalf("successor accepted the changed local receipt or changed state: %v", err)
+			}
+		})
+	}
 	t.Run("carried-receipt", func(t *testing.T) {
 		const update = "UPDATE operator_action_steps SET receipt=? WHERE action_id=? AND kind='checks'"
 		mutated := kept.Checks[0]
@@ -392,7 +562,7 @@
 			t.Fatalf("restart did not deliver the one frozen successor card: %v", err)
 		}
 	})
-	t.Run("new-card-authorized", func(t *testing.T) {
+	finishFixtureRow(t, "new-card-authorized", func(t *testing.T) {
 		probe.request, probe.objects = request, x.objects
 		probe.signVerb = func(msg []byte) []byte { return key.Sign(approval.VerbNamespace, msg) }
 		verb, _ := probe.confirmFinishCard(t, next, fresh)
@@ -406,6 +576,13 @@
 				t.Fatalf("dirty successor crossed F6 or changed evidence: %v", err)
 			}
 		})
+		t.Run("config-before-readback", func(t *testing.T) {
+			changeConfig(t)
+			before := snapshot(nextStatus)
+			if err := turn(); !errors.Is(err, errOperatorFinishPreDispatch) || snapshot(nextStatus) != before {
+				t.Fatalf("config drift crossed F6 or changed evidence: %v", err)
+			}
+		})
 		advance()
 		reserved := journal(read(next.ID))
 		if reserved.Push != fresh.Request+"@"+verb.DecisionRef || reserved.PushKey.Version != store.OperatorFinishPushAdmitted ||
@@ -413,7 +590,30 @@
 			t.Fatalf("fresh approval did not bind only its own reservation: %+v", reserved)
 		}
 	})
-
+	t.Run("newest-terminal-remedy", func(t *testing.T) {
+		f.now = fresh.ExpiresAt
+		advance()
+		latest := read(next.ID)
+		if latest.State != "expired" || prior.State != "expired" {
+			t.Fatalf("need both cards terminal: %s %s", prior.State, latest.State)
+		}
+		refresh()
+		beforeOld, beforeNew := snapshot(priorStatus), snapshot(nextStatus)
+		for _, display := range []struct {
+			status testStatus
+			offer  bool
+		}{{priorStatus, false}, {nextStatus, true}} {
+			var out, errOut syncBuffer
+			rc := runServiceRunner([]string{"finish-status", display.status.ID}, &out, &errOut, f.env)
+			if rc != exitOK || strings.Contains(out.String(), store.OperatorFinishRetryRemedy) != display.offer ||
+				strings.Contains(request("GET", display.status.Href, nil, nil), store.OperatorFinishRetryRemedy) != display.offer {
+				t.Fatalf("action %s remedy want %t: %d %q %q", display.status.ID, display.offer, rc, &out, &errOut)
+			}
+		}
+		if snapshot(priorStatus) != beforeOld || snapshot(nextStatus) != beforeNew {
+			t.Fatal("terminal card and CLI reads changed finish evidence")
+		}
+	})
 }
 
 func assertStaleFinishCard(t *testing.T, x *finishRoute, key *approvaltest.Signer, card store.OperatorFinishCard, path, reason string) {
--- a/cmd/ailang-worldd/operator_finish_tree_test.go
+++ b/cmd/ailang-worldd/operator_finish_tree_test.go
@@ -26,6 +26,56 @@
 		t.Fatal(err)
 	}
 	return g
+}
+
+func TestOperatorFinishMalformedNumstat(t *testing.T) {
+	t.Setenv("HOME", t.TempDir())
+	f := newFinishFixture(t)
+	g := operatorFinishGitFixture(t, f)
+	ctx := activationTestContext(t)
+	f.gitOutput("-C", f.wt, "add", "--", "a.go")
+	f.gitOutput("-C", f.wt, "-c", "user.name=Fixture", "-c", "user.email=fixture@invalid", "commit", "-qm", "tracked")
+	f.write("a.go", "tracked change\n")
+	world, err := store.Open(f.db)
+	if err != nil {
+		t.Fatal(err)
+	}
+	if err := world.Close(); err != nil {
+		t.Fatal(err)
+	}
+	t.Run("missing-fields", func(t *testing.T) {
+		plain, _, err := g.snapshot(ctx, f.rep.Start)
+		if err != nil || len(plain.Paths) != 3 {
+			t.Fatalf("real tracked diff control: %+v %v", plain.Paths, err)
+		}
+		wrapper := filepath.Join(f.root, "fixture-git")
+		bin := shellQuote(f.git)
+		script := "#!/bin/sh\nfor arg; do if [ \"$arg\" = --numstat ]; then " + bin +
+			" \"$@\" | /usr/bin/tr -d '\t'; exit $?; fi; done\nexec " + bin + " \"$@\"\n"
+		if err := os.WriteFile(wrapper, []byte(script), 0700); err != nil {
+			t.Fatal(err)
+		}
+		bad := g
+		bad.bin = wrapper
+		before := finishRecordFixtureFiles(t, f.health.CredentialsDB, f.db, filepath.Join(g.dir, ".git"),
+			filepath.Join(g.admin, "HEAD"), filepath.Join(g.admin, "index"), filepath.Join(g.admin, "gitdir"),
+			filepath.Join(g.admin, "commondir"), filepath.Join(g.common, "config"),
+			filepath.Join(g.common, "refs", "heads", f.rep.Start.Branch), filepath.Join(g.dir, "a.go"))
+		defer func() {
+			if failure := recover(); failure != nil {
+				t.Fatalf("malformed numstat panicked instead of returning the worktree fence: %v", failure)
+			}
+		}()
+		tree, _, err := bad.snapshot(ctx, f.rep.Start)
+		after := finishRecordFixtureFiles(t, f.health.CredentialsDB, f.db, filepath.Join(g.dir, ".git"),
+			filepath.Join(g.admin, "HEAD"), filepath.Join(g.admin, "index"), filepath.Join(g.admin, "gitdir"),
+			filepath.Join(g.admin, "commondir"), filepath.Join(g.common, "config"),
+			filepath.Join(g.common, "refs", "heads", f.rep.Start.Branch), filepath.Join(g.dir, "a.go"))
+		if !errors.Is(err, errOperatorFinishFence) || !reflect.DeepEqual(tree, store.OperatorFinishTree{}) || before != after ||
+			len(f.seam.calls)+len(f.finishRecords)+f.checks+f.outcomes != 0 {
+			t.Fatalf("malformed numstat did not refuse with unchanged evidence: %v", err)
+		}
+	})
 }
 
 func TestOperatorFinishWorktreeFence(t *testing.T) {
--- a/host/store/operator_finish_successor_test.go
+++ b/host/store/operator_finish_successor_test.go
@@ -56,6 +56,20 @@
 				}
 			}
 			t.Run("accepted", pass)
+			t.Run("last-kind-boundary", func(t *testing.T) {
+				// Exchange only the kinds of the first check and the last commit.
+				// Both contain the original writer's receipts and exact identities.
+				c, row, _, _ := retainedFinishFixture(t, state == "failed")
+				operatorExec(t, c, `UPDATE operator_action_steps SET kind=CASE kind WHEN 'commit' THEN 'checks' ELSE 'commit' END
+					WHERE action_id=? AND (kind='commit' OR kind='checks' AND identity=?)`, row.ID, row.ID+":00")
+				before, rows := cleanupStoreEvidence(t, c), cardState(t, c)
+				ref, selected, _, err := c.OperatorFinishRetained(ctx, row.Episode)
+				if !errors.Is(err, ErrOperatorConflict) || selected.ID != row.ID || ref != (OperatorFinishSuccessor{}) ||
+					cleanupStoreEvidence(t, c) != before || cardState(t, c) != rows {
+					t.Fatalf("the exchanged boundary did not refuse with unchanged evidence: %q %+v %v", selected.ID, ref, err)
+				}
+			})
+
 			for _, row := range []struct {
 				name, query string
 				args        []any
@@ -256,6 +270,77 @@
 }
 
 func TestOperatorFinishRetryReady(t *testing.T) {
+	t.Run("newest-terminal-action", func(t *testing.T) {
+		ctx := testCtx(t)
+		c, old, oldCard, _ := retainedFinishFixture(t, false)
+		ref, _, _, err := c.OperatorFinishRetained(ctx, old.Episode)
+		if err != nil {
+			t.Fatal(err)
+		}
+		now := oldCard.ExpiresAt + 1
+		req := operatorRequest(t, c, 2, old.Episode, "finish")
+		manifest := OperatorFinishReview{Store: req.Action.Store, Episode: old.Episode, Preset: "sol", Successor: &ref}
+		action, err := manifest.Action(2, false)
+		if err != nil {
+			t.Fatal(err)
+		}
+		action.ID = req.Action.ID
+		req.Action, req.Challenge, req.CreatedAt, req.ExpiresAt = action, [32]byte{2}, now, now+600
+		row := putOperator(t, c, req, now)
+		cas := OperatorCAS{ID: row.ID, Digest: [32]byte(row.Digest), Generation: row.Generation}
+		key := approvaltest.NewSigner(93)
+		message, err := approval.OperatorActionMessage(cas.Digest, req.Challenge, req.ExpiresAt)
+		if err != nil {
+			t.Fatal(err)
+		}
+		artifact := key.Sign(approval.OperatorActionNamespace, message)
+		proof, err := approval.ConfirmOperatorAction(approval.OperatorConfirmInput{Action: action, Challenge: req.Challenge, Artifact: artifact,
+			Format: "ssh", Approver: approval.Approver{Name: "expiry-fixture", Format: "ssh", Key: key.PublicKey(), EnrolledAt: 999},
+			Admit: approval.AdmitInput{Now: now, CreatedAt: now, ExpiresAt: req.ExpiresAt, StoredDigest: cas.Digest, BytesDigest: cas.Digest}})
+		if err != nil {
+			t.Fatal(err)
+		}
+		if _, err := c.ConfirmOperatorAction(ctx, cas, artifact, storeOperatorProof{proof}, now); err != nil {
+			t.Fatal(err)
+		}
+		owner := OperatorOwner{Nonce: "newest-runner"}
+		owner.Generation, err = c.PutOperatorHeartbeat(ctx, OperatorHeartbeat{Owner: owner, Protocol: OperatorRunnerProtocol, Build: "fixture", Readiness: "both", SeenAt: now})
+		if err != nil {
+			t.Fatal(err)
+		}
+		if err := c.ClaimOperatorFinishSuccessor(ctx, cas, owner, now, ref); err != nil {
+			t.Fatal(err)
+		}
+		cas.Generation++
+		verb := vrRow(t, 2, old.Episode, now)
+		card := OperatorFinishCard{Request: verb.RequestID, SHA: ref.SHA, Bytes: verb.Request,
+			Digest: verb.Digest, Challenge: verb.Challenge, CreatedAt: verb.CreatedAt, ExpiresAt: verb.ExpiresAt}
+		if err := c.LinkOperatorFinishCard(ctx, cas, owner.Nonce, card, now); err != nil {
+			t.Fatal(err)
+		}
+		cas.Generation++
+		vrPut(t, c, card.Row(old.Episode), now)
+		now = card.ExpiresAt
+		if err := c.ExpireOperatorFinishCard(ctx, cas, owner.Nonce, card, now); err != nil {
+			t.Fatal(err)
+		}
+		current, latest, _, err := c.OperatorFinishRetained(ctx, old.Episode)
+		if err != nil || current.Action.ID != row.ID || latest.State != "expired" || old.State != "expired" {
+			t.Fatalf("want two valid terminal actions and the newer retained boundary: %+v %v", latest, err)
+		}
+		manifest.Successor = &current
+		catalogue, err := json.Marshal(map[string]map[string]OperatorFinishReview{OperatorFinishCatalogueKey: {old.Episode: manifest}})
+		if err != nil {
+			t.Fatal(err)
+		}
+		h := OperatorHeartbeat{Owner: owner, Protocol: OperatorRunnerProtocol, Build: "fixture", Readiness: "both", SeenAt: now,
+			CatalogueGeneration: 3, Catalogue: catalogue}
+		before, cards := cleanupStoreEvidence(t, c), cardState(t, c)
+		if !c.OperatorFinishRetryReady(ctx, h, latest, h.Build, now) || c.OperatorFinishRetryReady(ctx, h, old, h.Build, now) ||
+			cleanupStoreEvidence(t, c) != before || cardState(t, c) != cards {
+			t.Fatal("retry remedy was not exclusive to the newest valid terminal action or changed evidence")
+		}
+	})
 	for _, state := range []string{"expired", "failed"} {
 		t.Run(state, func(t *testing.T) {
 			ctx := testCtx(t)
````

### M2 — Second real runner process

````diff M2
--- a/cmd/ailang-worldd/operator_runner_process_test.go
+++ b/cmd/ailang-worldd/operator_runner_process_test.go
@@ -0,0 +1,381 @@
+package main
+
+import (
+	"encoding/json"
+	"errors"
+	"fmt"
+	"io"
+	"os"
+	"os/exec"
+	"path/filepath"
+	"reflect"
+	"strings"
+	"syscall"
+	"testing"
+
+	"github.com/sunholo-data/ailang-world/host/daemon"
+	"github.com/sunholo-data/ailang-world/host/store"
+)
+
+const operatorRunnerFixtureNonce = "WORLD_TEST_RUNNER_PROCESS_NONCE"
+
+type operatorRunnerProcessConfig struct {
+	Credentials, Home, Git, Worktree, Repo string
+	Now                                    int64
+	Manifest                               store.OperatorFinishReview
+	Start                                  *store.EpisodeStart
+	CAS                                    store.OperatorCAS
+}
+
+type operatorRunnerProcessCommand struct {
+	Op       string
+	Previous store.OperatorHeartbeat
+	Step     store.OperatorStepKey
+}
+
+type operatorRunnerProcessReply struct {
+	PID       int
+	Result    string
+	Error     string
+	Heartbeat store.OperatorHeartbeat
+	Step      store.OperatorStepKey
+}
+
+func TestOperatorRunnerFixtureProcess(t *testing.T) {
+	nonce := os.Getenv(operatorRunnerFixtureNonce)
+	if nonce == "" {
+		t.Skip("only the runner lifetime test supplies the fixture pipe")
+	}
+	ctx := activationTestContext(t)
+	reply := os.NewFile(3, "runner-fixture-reply")
+	syscall.CloseOnExec(3)
+	defer reply.Close()
+	input, output := json.NewDecoder(os.Stdin), json.NewEncoder(reply)
+	var cfg operatorRunnerProcessConfig
+	if err := input.Decode(&cfg); err != nil {
+		t.Fatal(err)
+	}
+	if cfg.Home != os.Getenv("HOME") || filepath.Dir(cfg.Credentials) != cfg.Home || cfg.Manifest.Store != cfg.Credentials {
+		t.Fatal("runner fixture did not receive its private store and HOME")
+	}
+	db, err := store.OpenCredentialsReadOnly(runnerDB(cfg.Credentials))
+	if err != nil {
+		t.Fatal(err)
+	}
+	defer db.Close()
+	env := serviceEnv{operatorBudget: activationTestBudget, terminal: sessionEnv{now: func() int64 { return cfg.Now }}}
+	config := runnerConfig{Credentials: cfg.Credentials, FinishRemotes: []string{cfg.Manifest.Remote.URL}}
+	h := store.OperatorHeartbeat{Owner: store.OperatorOwner{Nonce: nonce}, Readiness: "both",
+		Build: "fixture", Protocol: store.OperatorRunnerProtocol, SeenAt: cfg.Now}
+	claim := func(cas store.OperatorCAS) error {
+		return runnerWrite(cfg.Credentials, func(db *store.Credentials) error {
+			return db.ClaimOperatorAction(ctx, cas, h.Owner, cfg.Now)
+		})
+	}
+	var runner *os.File
+	var episode *store.OperatorEpisodeLock
+	defer func() {
+		if episode != nil {
+			_ = episode.Close()
+		}
+		if runner != nil {
+			_ = runner.Close()
+		}
+	}()
+
+	for {
+		var req operatorRunnerProcessCommand
+		if err := input.Decode(&req); errors.Is(err, io.EOF) {
+			return
+		} else if err != nil {
+			t.Fatal(err)
+		}
+		out := operatorRunnerProcessReply{PID: os.Getpid(), Result: "ok"}
+		var err error
+		switch req.Op {
+		case "runner-lock":
+			runner, err = runnerKernelLock(cfg.Credentials + ".operator-runner.lock")
+		case "episode-lock":
+			episode, err = store.OpenOperatorEpisodeLock(cfg.Credentials, cfg.Start.Episode)
+		case "heartbeat":
+			if runner == nil || episode == nil {
+				t.Fatal("publish requires both fixture locks")
+			}
+			err = env.touchRunner(config, &h)
+			out.Heartbeat = h
+		case "stale-runner":
+			err = liveRunner(ctx, db, req.Previous)
+		case "claim-again":
+			err = claim(req.Step.Action)
+		case "commit", "observe":
+			fd, verifyErr := episode.Verify(cfg.Credentials, cfg.Start.Episode)
+			if verifyErr != nil {
+				t.Fatal(verifyErr)
+			}
+			if err := liveRunner(ctx, db, h); err != nil {
+				t.Fatal(err)
+			}
+			g, err := openOperatorFinishGit(operatorFinishAuth{Git: cfg.Git, Home: cfg.Home, Path: runnerSystemPath}, cfg.Worktree, cfg.Repo, fd)
+			if err != nil {
+				t.Fatal(err)
+			}
+			if req.Op == "commit" {
+				if err := claim(cfg.CAS); err != nil {
+					t.Fatal(err)
+				}
+			}
+			row, err := db.OperatorAction(ctx, cfg.CAS.ID, cfg.Now)
+			if err != nil {
+				t.Fatal(err)
+			}
+			action, manifest, generation, err := finishManifestForRow(config, row)
+			if err != nil || !reflect.DeepEqual(manifest, cfg.Manifest) {
+				t.Fatalf("private runner action changed: %v", err)
+			}
+			prep, err := verifyOperatorFinishPrep(ctx, db, action, cfg.Now, operatorPreparationCAS(row), row.Owner)
+			if err != nil {
+				t.Fatal(err)
+			}
+			work := operatorFinishWork{prep: prep, generation: generation, manifest: manifest,
+				report: daemon.EpisodeReport{Start: cfg.Start}, git: g, spool: cfg.Home,
+				read: db, now: func() int64 { return cfg.Now }, budget: env.operatorContext}
+			if req.Op == "commit" {
+				contents, err := work.inputs(ctx)
+				if err != nil {
+					t.Fatal(err)
+				}
+				tree, err := g.planTree(ctx, work.spool, manifest.Commit, contents)
+				if err != nil {
+					t.Fatal(err)
+				}
+				out.Step = work.step("commit", tree)
+				if err := work.reserve(out.Step); err != nil {
+					t.Fatal(err)
+				}
+				if err := g.commit(ctx, work.spool, manifest.Commit, contents, tree, cfg.Start); err != nil {
+					t.Fatal(err)
+				}
+			} else {
+				// This is the actual finish recovery entry. The newer runner
+				// observes the existing Git effect under the old durable key.
+				if reconcileErr := work.reconcileCommit(req.Step); reconcileErr != nil {
+					out.Result, out.Error = runnerProcessError(reconcileErr), reconcileErr.Error()
+				}
+			}
+		default:
+			t.Fatalf("unknown runner fixture command %q", req.Op)
+		}
+		if err != nil {
+			out.Result, out.Error = runnerProcessError(err), err.Error()
+		}
+		if err := output.Encode(out); err != nil {
+			t.Fatal(err)
+		}
+	}
+}
+
+func runnerProcessError(err error) string {
+	switch {
+	case err == nil:
+		return "ok"
+	case errors.Is(err, syscall.EWOULDBLOCK):
+		return "lock-busy"
+	case errors.Is(err, store.ErrOperatorRunner):
+		return "stale-runner"
+	case errors.Is(err, store.ErrOperatorConflict):
+		return "action-conflict"
+	default:
+		return err.Error()
+	}
+}
+
+type operatorRunnerFixtureProcess struct {
+	replies *os.File
+	cmd     *exec.Cmd
+	stdin   io.WriteCloser
+	in      *json.Encoder
+	out     *json.Decoder
+	stderr  syncBuffer
+	waited  bool
+}
+
+func spawnOperatorRunnerFixture(t *testing.T, cfg operatorRunnerProcessConfig, nonce string) *operatorRunnerFixtureProcess {
+	t.Helper()
+	p := &operatorRunnerFixtureProcess{}
+	p.cmd = exec.CommandContext(activationTestContext(t), os.Args[0], "-test.run=^TestOperatorRunnerFixtureProcess$", "-test.count=1")
+	p.cmd.Dir = cfg.Home
+	p.cmd.Env = []string{"HOME=" + cfg.Home, "TMPDIR=" + cfg.Home, "PATH=" + runnerSystemPath,
+		"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1", "GORACE=atexit_sleep_ms=0", operatorRunnerFixtureNonce + "=" + nonce}
+	p.cmd.Stdout, p.cmd.Stderr = &p.stderr, &p.stderr
+	var err error
+	p.stdin, err = p.cmd.StdinPipe()
+	if err != nil {
+		t.Fatal(err)
+	}
+	replies, writer, err := os.Pipe()
+	if err != nil {
+		_ = p.stdin.Close()
+		t.Fatal(err)
+	}
+	p.replies = replies
+	p.cmd.ExtraFiles = []*os.File{writer}
+	if err := p.cmd.Start(); err != nil {
+		_ = p.stdin.Close()
+		_ = replies.Close()
+		_ = writer.Close()
+		t.Fatal(err)
+	}
+	_ = writer.Close()
+	t.Cleanup(func() {
+		if !p.waited {
+			_ = p.cmd.Process.Kill()
+			_ = p.wait()
+		}
+	})
+	p.in, p.out = json.NewEncoder(p.stdin), json.NewDecoder(replies)
+	if err := p.in.Encode(cfg); err != nil {
+		t.Fatal(err)
+	}
+	return p
+}
+
+func (p *operatorRunnerFixtureProcess) wait() error {
+	_ = p.stdin.Close()
+	p.waited = true
+	err := p.cmd.Wait()
+	_ = p.replies.Close()
+	return err
+}
+
+func (p *operatorRunnerFixtureProcess) ask(t *testing.T, req operatorRunnerProcessCommand, want string) operatorRunnerProcessReply {
+	t.Helper()
+	if err := p.in.Encode(req); err != nil {
+		t.Fatal(err)
+	}
+	var out operatorRunnerProcessReply
+	if err := p.out.Decode(&out); err != nil {
+		_ = p.cmd.Process.Kill()
+		_ = p.wait()
+		t.Fatalf("%s: child %d did not reply: %v, stderr %s", req.Op, p.cmd.Process.Pid, err, p.stderr.String())
+	}
+	if out.PID != p.cmd.Process.Pid || out.Result != want {
+		t.Fatalf("%s: expected pid %d and %s, got %+v", req.Op, p.cmd.Process.Pid, want, out)
+	}
+	return out
+}
+
+func TestOperatorRunnerProcessHandoff(t *testing.T) {
+	for _, name := range []string{"after-exit", "after-kill"} {
+		t.Run(name, func(t *testing.T) {
+			t.Setenv("HOME", t.TempDir())
+			f, work, now := operatorLocalFinishFixture(t, func(m *store.OperatorFinishReview) { m.Checks = nil }, true)
+			repo := filepath.Join(f.root, "repo")
+			bare := filepath.Join(f.root, "remote.git")
+			f.gitOutput("clone", "-q", "--local", "--bare", "--", repo, bare)
+			world, err := store.Open(f.db)
+			if err != nil {
+				t.Fatal(err)
+			}
+			if err := world.Close(); err != nil {
+				t.Fatal(err)
+			}
+			cfg := operatorRunnerProcessConfig{Credentials: work.manifest.Store, Home: f.root, Git: f.git,
+				Worktree: f.wt, Repo: repo, Manifest: work.manifest, CAS: operatorPreparationCAS(work.prep.row), Start: f.rep.Start, Now: *now}
+			first := spawnOperatorRunnerFixture(t, cfg, "fixture-first")
+			cfg.Now += 11 // old heartbeat is stale while the first process remains alive.
+			second := spawnOperatorRunnerFixture(t, cfg, "fixture-second")
+			if first.cmd.Process.Pid == second.cmd.Process.Pid ||
+				first.cmd.Process.Pid == os.Getpid() || second.cmd.Process.Pid == os.Getpid() {
+				t.Fatal("the test did not start two distinct runner processes")
+			}
+			ask := func(p *operatorRunnerFixtureProcess, op, want string) operatorRunnerProcessReply {
+				t.Helper()
+				return p.ask(t, operatorRunnerProcessCommand{Op: op}, want)
+			}
+			ask(first, "runner-lock", "ok")
+			ask(first, "episode-lock", "ok")
+			old := ask(first, "heartbeat", "ok").Heartbeat
+			key := ask(first, "commit", "ok").Step
+			ctx := activationTestContext(t)
+			refs := func() string {
+				return f.gitOutput("--git-dir="+bare, "for-each-ref", "--format=%(refname) %(objectname)")
+			}
+			remoteBefore := refs()
+			if remoteBefore == "" || old.Available(old.Build, "finish", cfg.Now) {
+				t.Fatal("need a live process with a stale heartbeat and populated remote")
+			}
+			tree := work.git
+			gitState := func(t *testing.T) string {
+				t.Helper()
+				if _, err := os.Lstat(filepath.Join(f.root, "gh-call-log")); !errors.Is(err, os.ErrNotExist) {
+					t.Fatalf("unexpected gh effect: %v", err)
+				}
+				stat := finishRecordFixtureFiles(t, f.db, filepath.Join(tree.dir, ".git"),
+					filepath.Join(tree.admin, "HEAD"), filepath.Join(tree.admin, "index"), filepath.Join(tree.admin, "gitdir"),
+					filepath.Join(tree.admin, "commondir"), filepath.Join(tree.admin, "logs", "HEAD"),
+					filepath.Join(tree.common, "config"), filepath.Join(tree.common, "refs", "heads", f.rep.Start.Branch))
+				return fmt.Sprintf("%x/%s/%s/%d/%d/%d", stat, f.gitOutput("-C", f.wt, "rev-parse", "HEAD"), refs(),
+					f.checks, f.outcomes, len(f.seam.calls))
+			}
+			allState := func(t *testing.T) string {
+				t.Helper()
+				return fmt.Sprintf("%s/%x", gitState(t), finishRecordFixtureFiles(t, cfg.Credentials))
+			}
+			before := allState(t)
+			ask(second, "runner-lock", "lock-busy")
+			ask(second, "episode-lock", "lock-busy")
+			if allState(t) != before {
+				t.Fatal("contender changed the claimed reservation or external effects while first runner lived")
+			}
+			if name == "after-kill" {
+				if err := first.cmd.Process.Kill(); err != nil {
+					t.Fatal(err)
+				}
+				var exited *exec.ExitError
+				if err := first.wait(); !errors.As(err, &exited) || exited.Sys().(syscall.WaitStatus).Signal() != syscall.SIGKILL {
+					t.Fatalf("first process was not killed mid-hold: %v", err)
+				}
+			} else if err := first.wait(); err != nil {
+				t.Fatalf("first process did not exit after closing its control pipe: %v", err)
+			}
+			step, err := work.read.OperatorStep(ctx, key)
+			if err != nil || step.Phase != "reserved" || step.Version != 1 || len(step.Receipt) != 0 ||
+				step.Owner != old.Owner.Nonce || allState(t) != before {
+				t.Fatalf("process exit lost or observed the first reservation: %+v %v", step, err)
+			}
+			ask(second, "runner-lock", "ok")
+			ask(second, "episode-lock", "ok")
+			current := ask(second, "heartbeat", "ok").Heartbeat
+			if current.Owner.Generation != old.Owner.Generation+1 || current.Owner.Nonce == old.Owner.Nonce ||
+				!current.Available(current.Build, "finish", cfg.Now) {
+				t.Fatalf("successor did not replace the lease: old=%+v current=%+v", old, current)
+			}
+			before = allState(t)
+			second.ask(t, operatorRunnerProcessCommand{Op: "stale-runner", Previous: old}, "stale-runner")
+			second.ask(t, operatorRunnerProcessCommand{Op: "claim-again", Step: key}, "action-conflict")
+			if allState(t) != before {
+				t.Fatal("stale heartbeat or duplicate claim changed the action")
+			}
+			effects := gitState(t)
+			second.ask(t, operatorRunnerProcessCommand{Op: "observe", Step: key}, "ok")
+			row, err := work.read.OperatorAction(ctx, key.Action.ID, cfg.Now)
+			j, journalErr := work.read.ReadOperatorFinishJournal(ctx, key.Action)
+			head := strings.TrimSpace(f.gitOutput("-C", f.wt, "rev-parse", "HEAD"))
+			if err != nil || journalErr != nil || row.Generation != cfg.CAS.Generation+1 || row.Owner != old.Owner.Nonce ||
+				row.State != "claimed" || j.CommitPhase != "observed" || j.CommitKey.Version != 2 || j.CommitKey.Owner != old.Owner.Nonce ||
+				j.Commit.State != store.OperatorLocalCommitDone || j.Commit.SHA != head || gitState(t) != effects ||
+				strings.TrimSpace(f.gitOutput("-C", f.wt, "rev-list", "--count", f.before+"..HEAD")) != "1" || refs() != remoteBefore {
+				t.Fatalf("recovery duplicated or lost the exact commit: state=%s owner=%s generation=%d phase=%s version=%d sha=%s Head=%s %v %v",
+					row.State, row.Owner, row.Generation, j.CommitPhase, j.CommitKey.Version, j.Commit.SHA, head, err, journalErr)
+			}
+			before = allState(t)
+			second.ask(t, operatorRunnerProcessCommand{Op: "observe", Step: key}, "action-conflict")
+			if allState(t) != before {
+				t.Fatal("duplicate observation changed the one receipt or Git effect")
+			}
+			if err := second.wait(); err != nil {
+				t.Fatalf("second process did not exit: %v", err)
+			}
+		})
+	}
+}
````

### M3 — Start to exact PR in Chrome

````diff M3
--- a/cmd/ailang-worldd/operator_finish_route_test.go
+++ b/cmd/ailang-worldd/operator_finish_route_test.go
@@ -44,6 +44,11 @@
 	if out := f.tick(t); !strings.Contains(out, ": stopped") {
 		t.Fatalf("the fake child never completed: %s", out)
 	}
+	return finishRouteForLaunch(t, history, f, nil)
+}
+
+func finishRouteForLaunch(t *testing.T, history bool, f *operatorLaunchRig, srv *httptest.Server) *finishRoute {
+	t.Helper()
 	ctx := activationTestContext(t)
 	start, err := f.db.EpisodeStart(ctx, f.action.Episode)
 	if err != nil || start == nil || len(start.Checks) != 1 || start.Checks[0].Unsandboxed {
@@ -87,14 +92,16 @@
 	}
 	const origin = "http://localhost:7644"
 	log := &syncBuffer{}
-	d, err := daemon.New(ctx, daemon.Config{DBPath: f.c.World, CredentialsPath: f.creds, BindHost: daemon.DefaultBindHost,
-		SurfaceOrigins: []string{origin}, ErrorLog: log, ApprovalClock: f.src.clock})
-	if err != nil {
-		t.Fatal(err)
+	if srv == nil {
+		d, err := daemon.New(ctx, daemon.Config{DBPath: f.c.World, CredentialsPath: f.creds, BindHost: daemon.DefaultBindHost,
+			SurfaceOrigins: []string{origin}, ErrorLog: log, ApprovalClock: f.src.clock})
+		if err != nil {
+			t.Fatal(err)
+		}
+		t.Cleanup(func() { _ = d.Close() })
+		srv = httptest.NewServer(d.Handler())
+		t.Cleanup(srv.Close)
 	}
-	t.Cleanup(func() { _ = d.Close() })
-	srv := httptest.NewServer(d.Handler())
-	t.Cleanup(srv.Close)
 	request := func(method, path string, input any, out any) string {
 		t.Helper()
 		var data []byte
--- a/cmd/ailang-worldd/operator_start_finish_chrome_test.go
+++ b/cmd/ailang-worldd/operator_start_finish_chrome_test.go
@@ -0,0 +1,292 @@
+package main
+
+import (
+	"encoding/json"
+	"errors"
+	"fmt"
+	"io"
+	"net/http"
+	"net/http/httptest"
+	"path/filepath"
+	"strings"
+	"sync/atomic"
+	"testing"
+
+	"github.com/sunholo-data/ailang-world/host/approval"
+	"github.com/sunholo-data/ailang-world/host/broker"
+	"github.com/sunholo-data/ailang-world/host/daemon"
+	"github.com/sunholo-data/ailang-world/host/store"
+)
+
+func TestOperatorStartToPRInChrome(t *testing.T) {
+	t.Setenv("HOME", t.TempDir())
+	b := startPasskeyBrowser(t)
+	t.Run("lost-reply-reconnect", func(t *testing.T) {
+		r, c, h, runner := operatorActivationFixtureWithRemote(t, fakeLaunchMarker+"exit 0\n", browserTask, fixtureFinishRemote)
+		entry, _ := browserPreset(t, r, c)
+		h = publishBrowserCatalogue(t, r, c, h, entry)
+		r.exec(t, "DELETE FROM operator_action_steps; DELETE FROM operator_actions")
+		ctx := activationTestContext(t)
+		ro, err := store.OpenCredentialsReadOnly(c.Credentials)
+		if err != nil {
+			t.Fatal(err)
+		}
+		t.Cleanup(func() { _ = ro.Close() })
+		f := &operatorLaunchRig{worktreeStartRig: r, c: c, h: h, runner: runner, ctx: ctx, db: ro, now: r.src.clock()}
+		r.src.clock = func() int64 { return f.now }
+		r.env.terminal.now = r.src.clock
+		health := r.env.client.Transport
+		r.env.client.Transport = serviceTransport(func(req *http.Request) (*http.Response, error) {
+			if req.URL.Path != "/v1/session/self" {
+				return health.RoundTrip(req)
+			}
+			if req.URL.Host != c.Address || f.token == "" || req.Header.Get("Authorization") != "Bearer "+f.token {
+				t.Fatal("fake launch used a session other than the minted fixture")
+			}
+			data, _ := json.Marshal(f.self)
+			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(data))), Header: make(http.Header)}, nil
+		})
+		r.env.operatorSupervisor = func(job operatorLaunchJob, out io.Writer) error { return r.env.executeOperatorLaunch(ctx, job, out) }
+		var browserClock atomic.Int64
+		browserClock.Store(f.now)
+		log := &syncBuffer{}
+		d, err := daemon.New(ctx, daemon.Config{DBPath: c.World, CredentialsPath: c.Credentials,
+			BindHost: daemon.DefaultBindHost, SurfaceOrigins: []string{"http://localhost:7644"}, ErrorLog: log, ApprovalClock: browserClock.Load})
+		if err != nil {
+			t.Fatal(err)
+		}
+		t.Cleanup(func() { _ = d.Close() })
+		srv := httptest.NewServer(d.Handler())
+		t.Cleanup(srv.Close)
+		origin := strings.Replace(srv.URL, "127.0.0.1", "localhost", 1)
+		b.do(t, nil, "tab", map[string]any{"authenticator": "uv", "inject": "getRecorder"})
+		virtualPasskey(t, b, c.Credentials, origin, "fixture-sol", 97, f.now-10)
+		wait := func(js string) {
+			t.Helper()
+			b.do(t, nil, "waitFor", map[string]any{"expression": js, "ms": 30000})
+		}
+		open := func(path string) {
+			t.Helper()
+			b.do(t, nil, "openCard", map[string]any{"url": origin + path, "raw": true})
+		}
+		tap := func(id string) { t.Helper(); b.do(t, nil, "tap", map[string]any{"id": id}) }
+		enter := func(line, control string) {
+			t.Helper()
+			open("/surface")
+			wait(fmt.Sprintf(`(() => { const e=document.getElementById('addr'); if (!e || !window.World) return false; e.focus(); e.value=%q; return document.activeElement===e; })()`, line))
+			b.do(t, nil, "key", map[string]any{"key": "Enter"})
+			wait(fmt.Sprintf(`document.getElementById('operator-request')?.textContent===%q`, control))
+		}
+		confirm := func() (path, id string) {
+			t.Helper()
+			wait(`location.pathname.startsWith('/surface/operator-actions/oa-') && document.getElementById('operator-key')?.disabled===false &&
+ !document.getElementById('operator-key').hidden && document.getElementById('operator-state').textContent==='requested'`)
+			b.do(t, &path, "waitFor", map[string]any{"expression": "location.pathname"})
+			tap("operator-key")
+			wait(`document.getElementById('operator-answer')?.textContent==='Confirmed by webauthn:fixture-sol'`)
+			return path, strings.TrimPrefix(path, "/surface/operator-actions/")
+		}
+		enter(browserStart, "Request action")
+		wait(fmt.Sprintf(`(() => { const el=document.getElementById('operator-task'); el.value=%q; el.dispatchEvent(new Event('input')); return true; })()`, browserTask))
+		wait(`(() => { const fetchReal=window.fetch.bind(window); window.fetch=async (path, options) => {
+ const reply=await fetchReal(path, options); if (path==='/surface/operator-actions' && options?.method==='POST') {
+ window.__dropped=reply.status; throw new Error('fixture drops the committed start reply'); } return reply;
+ }; return true; })()`)
+		tap("operator-request")
+		wait(`window.__dropped===200 && document.getElementById('operator-request-info')?.textContent.includes('Request outcome unavailable')`)
+		var startID string
+		if err := r.db.QueryRowContext(ctx, "SELECT id FROM operator_actions WHERE kind='start' AND state='requested'").Scan(&startID); err != nil {
+			t.Fatal(err)
+		}
+		open("/surface")
+		wait(`document.getElementById('operator-request')?.textContent==='Reconnect' && document.getElementById('operator-task').readOnly`)
+		tap("operator-request")
+		startPath, confirmed := confirm()
+		startRow, err := ro.OperatorAction(ctx, confirmed, f.now)
+		if err != nil || confirmed != startID || startRow.State != "confirmed" {
+			t.Fatalf("start reconnect did not reuse the inert action: %s %s %v", confirmed, startRow.State, err)
+		}
+		if r.action, err = approval.DecodeOperatorAction(startRow.Action); err != nil || r.action.Task != browserTask {
+			t.Fatalf("reconnect changed the signed task: %v", err)
+		}
+		if out := f.tick(t); out != "" {
+			t.Fatalf("prepare the browser start: %s", out)
+		}
+		f.readPrepared(t)
+		if out := f.tick(t); !strings.Contains(out, ": stopped") {
+			t.Fatalf("run the fake episode: %s", out)
+		}
+		open(startPath)
+		wait(`document.getElementById('operator-state')?.textContent==='stopped' && document.getElementById('operator-report')?.getAttribute('href')==='/v1/episodes/ep/report'`)
+		x := finishRouteForLaunch(t, false, f, srv)
+		enter("episode finish "+x.start.Episode+" --preset "+x.start.Preset.Name, "Request approval")
+		tap("operator-request")
+		finishPath, finishID := confirm()
+		*x.activeID, *x.statusHref = finishID, finishPath+"/status.json"
+		f.env.terminal.random = func(out []byte) error {
+			for n := range out {
+				out[n] = byte(n + 17)
+			}
+			return nil
+		}
+		turn := func(want error) {
+			t.Helper()
+			err := f.env.finishTurn(ctx, f.c, f.h, f.src)
+			if !errors.Is(err, want) {
+				t.Fatalf("finish turn: %v, want %v", err, want)
+			}
+		}
+		turn(nil) // claim, check and commit
+		turn(nil) // freeze and put the V3 card
+		read := func() (store.OperatorActionRow, store.OperatorFinishJournal) {
+			t.Helper()
+			row, err := ro.OperatorAction(ctx, finishID, f.now)
+			if err != nil {
+				t.Fatal(err)
+			}
+			j, err := ro.ReadOperatorFinishJournal(ctx, operatorPreparationCAS(row))
+			if err != nil {
+				t.Fatal(err)
+			}
+			return row, j
+		}
+		awaiting, _ := read()
+		card, err := ro.OperatorFinishCard(ctx, operatorPreparationCAS(awaiting))
+		if err != nil || awaiting.State != "awaiting-pr-confirmation" {
+			t.Fatalf("finish has no linked confirmation: %s %v", awaiting.State, err)
+		}
+		open(finishPath)
+		wait(fmt.Sprintf(`document.getElementById('operator-confirm')?.getAttribute('href')===%q`, "/surface/confirm/"+card.Request))
+		tap("operator-confirm")
+		wait(`document.body.dataset.state==='ready' && !document.getElementById('go').hidden`)
+		tap("go")
+		wait(`document.body.dataset.state==='closed' && document.getElementById('status')?.textContent==='Approval recorded'`)
+		decision, found, err := ro.VerbRequest(ctx, card.Request)
+		if err != nil || !found || decision.Outcome != store.VerbOutcomeApproved {
+			t.Fatalf("browser V3 confirmation was not durable: %v", err)
+		}
+		var object struct{ Payload []byte }
+		x.request("GET", "/v1/objects/"+decision.DecisionRef+"?payload=true", nil, &object)
+		var proof struct{ RequestRef string }
+		if err := json.Unmarshal(object.Payload, &proof); err != nil || proof.RequestRef == "" {
+			t.Fatalf("browser decision missing exact request link: %v", err)
+		}
+		*x.objects = []string{"/v1/objects/" + decision.DecisionRef, "/v1/objects/" + proof.RequestRef}
+		f.now = card.CreatedAt + 20
+		browserClock.Store(f.now)
+		if err := f.env.touchRunner(f.c, &f.h); err != nil {
+			t.Fatal(err)
+		}
+		turn(nil) // read back exact V3 proof and reserve push
+		url, calls, pushLog := pinBrowserPRTools(t, x, card)
+		turn(nil)                          // push once to the bare remote
+		turn(errOperatorFinishPRUncertain) // create writes one PR and loses the reply
+		_, pending := read()
+		if !pending.PRPending || pending.PR.URL != "" || string(readStartFixtureFile(t, calls)) != "create\n" {
+			t.Fatal("lost create reply did not leave exactly one unproven PR reservation")
+		}
+		open(finishPath)
+		wait(`document.getElementById('operator-progress')?.textContent.includes('outcome unproven') && !document.getElementById('operator-pr')`)
+		turn(nil) // adopt exactly the matching PR through read-back
+		*x.recordGate = func(*http.Request) (bool, bool) { return true, false }
+		turn(nil) // record through the actual daemon mux
+		// Freeze targets, dispatch and observe detach, dispatch and observe
+		// revoke, then publish the terminal receipt.
+		for range 6 {
+			turn(nil)
+		}
+		row, journal := read()
+		if row.State != "succeeded" || journal.PR.URL != url || journal.RecordRef == "" {
+			t.Fatalf("runner omitted the exact recorded PR: %s %q %q", row.State, journal.PR.URL, journal.RecordRef)
+		}
+		open(finishPath)
+		if err := b.call(nil, "waitFor", map[string]any{"ms": 10000, "expression": fmt.Sprintf(`document.getElementById('operator-state')?.textContent==='succeeded' && document.getElementById('operator-pr')?.getAttribute('href')===%q`, url)}); err != nil {
+			t.Fatalf("exact recorded PR URL missing in Chrome: %v", err)
+		}
+		var starts, finishes, verbs, pushes, counter int
+		err = r.db.QueryRowContext(ctx, `SELECT
+			(SELECT count(*) FROM operator_actions WHERE kind='start'),
+			(SELECT count(*) FROM operator_actions WHERE kind='finish'),
+			(SELECT count(*) FROM verb_requests),
+			(SELECT count(*) FROM operator_action_steps WHERE kind='push'),
+			(SELECT sign_count FROM webauthn_credentials WHERE name='fixture-sol')`).Scan(&starts, &finishes, &verbs, &pushes, &counter)
+		remoteHead := presetGit(t, x.repo, "--git-dir="+x.bare, "rev-parse", "refs/heads/"+x.start.Branch)
+		if err != nil || starts != 1 || finishes != 1 || verbs != 1 || pushes != 1 || counter != 4 ||
+			*x.checks != 1 || *x.outcomes != 1 || *x.recordPosts != 1 || remoteHead != card.SHA ||
+			string(readStartFixtureFile(t, calls)) != "create\n" || string(readStartFixtureFile(t, pushLog)) != "push\n" ||
+			string(readStartFixtureFile(t, filepath.Join(r.bin, "ran"))) != "x" {
+			t.Fatalf("browser reconnect replayed effects: start=%d finish=%d verbs=%d pushes=%d counter=%d %v",
+				starts, finishes, verbs, pushes, counter, err)
+		}
+		terminal := func() [32]byte {
+			admin := presetGit(t, x.repo, "-C", f.path(), "rev-parse", "--absolute-git-dir")
+			return finishRecordFixtureFiles(t, f.creds, f.c.World, filepath.Join(f.path(), ".git"),
+				filepath.Join(admin, "HEAD"), filepath.Join(admin, "index"), filepath.Join(admin, "gitdir"),
+				filepath.Join(admin, "commondir"), filepath.Join(x.repo.repo, ".git", "config"), calls, pushLog)
+		}
+		before := terminal()
+		remoteRefs := presetGit(t, x.repo, "--git-dir="+x.bare, "for-each-ref", "--format=%(refname) %(objectname)")
+		turn(store.ErrOperatorMissing)
+		if terminal() != before || *x.checks != 1 || *x.outcomes != 1 || *x.recordPosts != 1 ||
+			presetGit(t, x.repo, "--git-dir="+x.bare, "for-each-ref", "--format=%(refname) %(objectname)") != remoteRefs {
+			t.Fatal("terminal replay changed the recorded finish")
+		}
+		b.do(t, nil, "tab", map[string]any{})
+	})
+}
+
+func pinBrowserPRTools(t *testing.T, x *finishRoute, card store.OperatorFinishCard) (url, calls, pushes string) {
+	t.Helper()
+	f := x.f
+	req, err := approval.DecodeVerb(card.Bytes)
+	if err != nil {
+		t.Fatal(err)
+	}
+	scope, err := broker.ParseFinishApprovalScope(req.Scope)
+	if err != nil {
+		t.Fatal(err)
+	}
+	url = "https://github.com/" + scope.Repository + "/pull/19"
+	fixture := t.TempDir()
+	calls, pushes = filepath.Join(fixture, "create"), filepath.Join(fixture, "push")
+	body, answer := filepath.Join(fixture, "body"), filepath.Join(fixture, "answer")
+	seedStartFixtureFile(t, body, []byte(req.Body))
+	// Use the typed terminal lookup's exact fields (ViewPR and finishPRObservation).
+	answerWire := []map[string]any{{
+		"url": url, "number": 19, "isDraft": scope.Draft, "state": "OPEN", "id": "browser-fixture-pr",
+		"headRepository": map[string]string{"name": "approved"}, "headRepositoryOwner": map[string]string{"login": "fixture"},
+		"headRefName": scope.Head, "headRefOid": scope.SHA, "baseRefName": scope.Base,
+		"title": req.Title, "body": req.Body, "labels": []map[string]string{{"name": "ailang-world"}},
+	}}
+	seedStartFixtureFile(t, answer, recordFixtureJSON(t, answerWire))
+	writeFinishTestTool(t, &f.c, f.c.ToolDirs[0], "gh",
+		"[ -z \"${GH_TOKEN+x}${GH_CONFIG_DIR+x}\" ] || exit 98\n"+
+			"case \"$1 $2\" in\n"+
+			"  'auth status') ;; 'repo view') printf 'WRITE\\n';;\n"+
+			"  'label list') case \" $* \" in *' --jq '*) printf 'true\\n';; *) printf '[{\"name\":\"ailang-world\"}]\\n';; esac;;\n"+
+			"  'pr list') if [ -e "+shellQuote(calls)+" ]; then /bin/cat "+shellQuote(answer)+"; else printf '[]\\n'; fi;;\n"+
+			"  'pr create') while [ \"$#\" -gt 0 ]; do if [ \"$1\" = --body-file ]; then /usr/bin/cmp -s \"$2\" "+shellQuote(body)+" || exit 95; fi; shift; done; printf 'create\\n' >> "+shellQuote(calls)+"; exit 2;;\n"+
+			"  *) exit 96;; esac\n")
+	git, bare := shellQuote(x.repo.git), shellQuote(x.bare)
+	approved := shellQuote(fixtureFinishRemote)
+	writeFinishTestTool(t, &f.c, f.c.ToolDirs[0], "git",
+		"for arg; do case \"$arg\" in fetch|clone|pull|send-pack|fetch-pack|receive-pack|upload-pack|remote|submodule) exit 96;; esac; done\n"+
+			"case \" $* \" in\n"+
+			" *' ls-remote --symref '*) exec "+git+" --git-dir=/dev/null ls-remote --symref -- "+bare+" HEAD;;\n"+
+			" *' ls-remote --heads '*|*' push '*) case \" $* \" in *' push '*) printf 'push\\n' >> "+shellQuote(pushes)+";; esac;\n"+
+			"   n=$#; replaced=0; for a; do if [ \"$a\" = "+approved+" ]; then a="+bare+"; replaced=1; fi; set -- \"$@\" \"$a\"; done; [ \"$replaced\" = 1 ] || exit 96; shift \"$n\";;\n"+
+			"esac\nexec "+git+" \"$@\"\n")
+	presetGit(t, x.repo, "--git-dir="+x.bare, "update-ref", "-d", "refs/heads/"+scope.Head)
+	paths := f.env.runnerPaths()
+	raw, err := json.Marshal(f.c)
+	if err != nil {
+		t.Fatal(err)
+	}
+	if err := f.env.atomic(paths.Record, raw, 0600); err != nil {
+		t.Fatal(err)
+	}
+	if err := f.env.atomic(paths.Plist, []byte(runnerPlist(paths, f.c, raw)), 0600); err != nil {
+		t.Fatal(err)
+	}
+	return url, calls, pushes
+}
````

### M4 — Judge-456 browser and liveness carries

````diff M4
--- a/cmd/ailang-worldd/operator_finish_chrome_test.go
+++ b/cmd/ailang-worldd/operator_finish_chrome_test.go
@@ -107,8 +107,14 @@
 	}
 
 	open("/surface")
-	wait(`Boolean(window.World)`)
-	wait(`(() => { window.__posts=0; const original=window.fetch.bind(window);
+	wait(`Boolean(window.World) && document.readyState==='complete'`)
+	wait(`(() => {
+  window.__firstEnter=[];
+  document.addEventListener('keydown', e => {
+    if (e.key==='Enter') window.__firstEnter.push({target:e.target.id, active:document.activeElement?.id,
+      value:e.target.id==='addr'?e.target.value:'', trusted:e.isTrusted});
+  }, true);
+  window.__posts=0; const original=window.fetch.bind(window);
   window.fetch=(path, options) => { if (path==='/surface/operator-actions' && options?.method==='POST') window.__posts++; return original(path, options); };
   return true; })()`)
 	enter(line)
@@ -119,7 +125,8 @@
 		// Attribution for the load-sensitive first bar entry: what the page shows and when it asked.
 		var page string
 		_ = b.call(&page, "waitFor", map[string]any{"expression": `JSON.stringify({hmsg: document.getElementById('hmsg')?.textContent,
-  verb: document.getElementById('verb')?.textContent, asks: performance.getEntriesByType('resource').filter(e => e.name.includes('/surface/verb.json')).map(e => [Math.round(e.startTime), Math.round(e.duration)])})`})
+  verb: document.getElementById('verb')?.textContent, active:document.activeElement?.id,
+  focused:document.hasFocus(), ready:document.readyState, enter:window.__firstEnter, asks: performance.getEntriesByType('resource').filter(e => e.name.includes('/surface/verb.json')).map(e => [Math.round(e.startTime), Math.round(e.duration)])})`})
 		t.Fatalf("the finish review never showed in the browser: %v\n%s", err, page)
 	}
 	counts([4]int{0, 0, 0, 1})
@@ -268,6 +275,29 @@
 		t.Fatalf("the second gesture: card %+v row %+v %v %v", v, v3, ok, err)
 	}
 	counts([4]int{1, 1, 0, 3})
+	t.Run("decided-unread", func(t *testing.T) {
+		probe := finishRechecks{f: f, start: start, bare: x.bare, trace: x.trace, effectTrace: x.effectTrace, checks: x.checks, outcomes: x.outcomes}
+		admin := presetGit(t, x.repo, "-C", f.path(), "rev-parse", "--absolute-git-dir")
+		observe := func() [32]byte {
+			return finishRecordFixtureFiles(t, f.creds, f.c.World, filepath.Join(f.path(), ".git"),
+				filepath.Join(admin, "HEAD"), filepath.Join(admin, "index"), filepath.Join(admin, "gitdir"),
+				filepath.Join(admin, "commondir"), filepath.Join(x.repo.repo, ".git", "config"), filepath.Join(f.home, "gh-call-log"))
+		}
+		before, effects, rows := observe(), probe.state(t), probe.cardRows(t)
+		s := status()
+		open(path)
+		var href string
+		b.do(t, &href, "waitFor", map[string]any{"expression": `JSON.stringify([document.getElementById('operator-confirm').hidden, document.getElementById('operator-confirm').getAttribute('href')])`})
+		if href != "[true,null]" {
+			t.Fatalf("already decided card still offers confirmation: %s", href)
+		}
+		refreshed(false, issued)
+		if s.State != "awaiting-pr-confirmation" || s.ConfirmHref != "" || s.Reason != issued || status() != s ||
+			observe() != before || probe.state(t) != effects || probe.cardRows(t) != rows {
+			t.Fatalf("browser reads changed an approved but unread card: %+v", s)
+		}
+		counts([4]int{1, 1, 0, 3})
+	})
 
 	// The runner reads it back (S10c) on its next turn; the same action card shows the verified line.
 	var decision struct{ Payload []byte }
--- a/cmd/ailang-worldd/operator_finish_route_test.go
+++ b/cmd/ailang-worldd/operator_finish_route_test.go
@@ -31,7 +31,7 @@
 	"github.com/sunholo-data/ailang-world/host/worktree"
 )
 
-// newFinishRoute is TestOperatorFinishRouteWorker's rig, moved unchanged (S10e): a stopped fake launch
+// newFinishRoute is the route worker's S10e fixture, with the route capture and catalogue hooks: a stopped fake launch
 // with one approved change, a bare local remote, fake gh and git, the real daemon behind an httptest
 // server, and the fake daemon the runner reaches (check MCP, report, world objects by name only).
 func newFinishRoute(t *testing.T) *finishRoute {
--- a/host/surfacepage/operator_test.go
+++ b/host/surfacepage/operator_test.go
@@ -187,3 +187,39 @@
   assert.equal(ceremonyFor({...c,[k]:v},p),null,k);
 `)
 }
+
+func TestOperatorReviewDetachedLiveness(t *testing.T) {
+	t.Run("detached-and-superseded", func(t *testing.T) {
+		runOperatorScript(t, AppScript, `
+const assert = require('node:assert/strict');
+const {showOperatorReview} = require(process.argv[1]);
+const panel = {argv:['ailang-worldd','episode','finish','ep','--preset','p','--confirm-on-surface'],
+  catalogueGeneration:1, body:'fixture review'};
+async function press(connected, current) {
+  let click, writes=0, posts=0, navigation=0;
+  const node = () => ({value:'', append(){}, focus(){}, setAttribute(){}, addEventListener(event, fn) {
+    assert.equal(event, 'click'); click=fn;
+  }});
+  const body = {textContent:'fixture body', replaceWith(){}};
+  const el = {isConnected:true, querySelector(){return body;}};
+  let active=true;
+  showOperatorReview(panel, () => active, {
+    doc:{createElement:node}, show:()=>el, storage:{
+      getItem:()=>null, setItem(){ writes++; }, removeItem(){ writes++; }
+    },
+    fetch: async () => { posts++; throw Error('fixture loses reply'); },
+    assign: () => { navigation++; }, random: bytes => bytes, timeout: () => undefined,
+  });
+  assert.equal(typeof click,'function','the production click handler was installed');
+  el.isConnected=connected;
+  active=current;
+  await click();
+  return {writes,posts,navigation};
+}
+(async () => {
+  assert.deepEqual(await press(true,true),{writes:1,posts:1,navigation:0},'live control must submit once');
+  assert.deepEqual(await press(false,false),{writes:0,posts:0,navigation:0},'detached superseded panel sent a request');
+})().catch(err=>{ process.exitCode=1; console.error(err); });
+`)
+	})
+}
````
