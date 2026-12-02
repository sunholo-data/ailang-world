# Sprint S11l — row 243, address-bar verbs V4

## Round 2

Judge-470 failed round 1 at **66/100**. The first-party controller log reproduced B1 once, and the judge reproduced it three times. M1 was LAND-able. The judge's measured M3 browser and Node rows were LAND-able, with the cumulative tree blocked by M2.

| Round-1 finding | Round-2 disposition |
|---|---|
| B1 — second World writer | Preference (a). Seed through the existing real-store helper before daemon startup, then run start and finish on one daemon. Keep both the exact runner-emitted commit comparison and the read-only World-evidence assertion. The listener-free scratch probe passed through record and replay. The revised exact Chrome row is **PENDING-OUTSIDE**, and a browser run here would be **UNINFORMATIVE UNDER SANDBOX**. |
| B2 — unreachable exact PR, read-back and replay assertions | Retain the exact browser href, check immediate read-only PR adoption and the one create/push logs, then compare terminal status, refs, stores and effects on replay. The four named Chrome edits compile. Run pristine and mutated selectors plus the paired readings through `outside.sh <TREE> M2 chrome`. |
| `m4-live-double` and `m3-legacy-current-guard-live` | Measure `live = () => true` as one exact replacement of the original composed predicate. It is KILLED under Node. The legacy current-only edit is SURVIVED at the detached-and-superseded case and KILLED at the dedicated closed-current case. See §5.6. |
| Caller census and vacuous gofmt | Replace the three script uses of `rg` with `grep`. Count the `ViewPR` definition in both trees, record the changed Go input list and fail on an empty matched list or a missing input. |
| S11m carries | Preserve the named survivor and shared-driver carries in §8. |

## 0. Scope and outcome

**Outcome A.** M1 fixes the two-process fixture on macOS and covers judge-469's four surviving edits. M2 ports the start-to-exact-PR browser witness. M3 ports judge-456's carries and tests the late-reply case that makes the connected-panel guard observable. Controller measurements from outside the sandbox gate dispatch. The reviewed V4 r1 design remains the source of scope.

## 1. Measurements

### 1.1 Base and provenance

| Item | Reading |
|---|---|
| Worktree | `/Users/voightkampff/.ailang-slots/ailang-world/world/exec-1` on `sprint/world-iter470-row243-v4s11l`. Base and origin/dev at pick were `84bbd3cb6eee58d1d513d00557c0546b2ea59a8f`. Round-2 planning HEAD is the round-1 plan commit `483e1101`. Its two plan paths are the entire diff from base. |
| Prior sprint | S11k merged as `fadbff8e`, PR #788. PR CI 46787484035 and merge CI 46789318773 succeeded 3/3 at attempt 1 per the controller's record. `git diff --stat fadbff8e 84bbd3cb` shows seven files under `design_docs/`. Current base is record PR #789. |
| Directive | `design_docs/world-mission-log.md:1543,1566–1582,1593–1608` records S11k, its M3/M4 cut, and the S11l pick. `design_docs/verification/world-iter469/readings.md:7–19,25–47` holds historical comparisons. |
| Read-only evidence | Iteration 469's `evaluator-r1.md`, `judge/own.py:16,18,26,30`, `judge/mutants.ledger`, S11k §1 and §§5–8, and Appendix P. Iteration 456's `evaluator-r1.md:8–11,29–40,48–55`. The stage patches contain zero controller DIAG lines. |
| Execution lane | Planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin`. Executor `codex:gpt-6.2-sol`. |

### 1.2 Size and cut

Counts are cumulative against B in `git diff -M --numstat B HEAD -- cmd host docs app design_docs/sketches`. The archive has no renames. Only the two plan files contribute to the difference between the unfiltered code sum and the full unfiltered sum.

| Milestone | Files | + | − | Cumulative filtered | Increment | Cumulative unfiltered code | Sketch +/− |
|---|---:|---:|---:|---:|---:|---:|---|
| M1 | 4 | 194 | 41 | 235 | 235 | 235 | 0/0 |
| M2 | 6 | 539 | 54 | 593 | 358 | 593 | 0/0 |
| M3 | 8 | 658 | 58 | 716 | 123 | 716 | 0/0 |

````text numstat-M1
58	31	cmd/ailang-worldd/operator_finish_tree_test.go
75	7	cmd/ailang-worldd/operator_runner_process_test.go
48	0	host/store/operator_finish_successor_test.go
13	3	host/store/operator_finish_terminal_test.go
TOTAL	194	41	235
````

````text numstat-M2
29	13	cmd/ailang-worldd/operator_finish_route_test.go
58	31	cmd/ailang-worldd/operator_finish_tree_test.go
75	7	cmd/ailang-worldd/operator_runner_process_test.go
316	0	cmd/ailang-worldd/operator_start_finish_chrome_test.go
48	0	host/store/operator_finish_successor_test.go
13	3	host/store/operator_finish_terminal_test.go
TOTAL	539	54	593
````

````text numstat-M3
39	3	cmd/ailang-worldd/operator_finish_chrome_test.go
30	14	cmd/ailang-worldd/operator_finish_route_test.go
58	31	cmd/ailang-worldd/operator_finish_tree_test.go
75	7	cmd/ailang-worldd/operator_runner_process_test.go
316	0	cmd/ailang-worldd/operator_start_finish_chrome_test.go
48	0	host/store/operator_finish_successor_test.go
13	3	host/store/operator_finish_terminal_test.go
79	0	host/surfacepage/operator_test.go
TOTAL	658	58	716
````

Outcome A stays within 1,400 changed code lines. M1 is required. If outside evidence forces a cut, record the test, comparison, and readings here, then remove a suffix in the order M3, M2 and keep `commit-guards.sh` in the last retained commit fence. A compile failure, unmatched fixture, unexpected mutant survivor, or browser skip returns the plan for correction. Judge-470’s round-1 M2 Chrome run failed 3/3 on the writer lock. The revised stage still requires outside measurement.

### 1.3 Baseline, race budgets and timings

The fail-set source is the controller's recorded `$HOME/.ailang/state/world-iter470/base/` for the exact B above. Both completion markers must say `ALL_DONE group A|B for <B>` before whole comparisons. Known base reds are recorded there, including row 271, the SeTools e2e tests, and `TestOperatorRunnerProcessHandoff` on the macOS alias. The runner fix also has an outright green gate for both TMPDIR shapes. The remaining known reds stay in the base comparison scope. The completed cmd-race baseline covers the alias failure alone and reads 945.835 s of package time (954 s of controller wall time). The loaded Studio whole gate compares failure sets and reports time. CI applies its own 900 s bound, and the focused new-test pair enforces the added-time cap.

| CI event | cmd race | daemon race | store race |
|---|---:|---:|---:|
| S11k PR 46787484035 | 347.7 s | 375.1 s | 98.4 s |
| S11k merge 46789318773 | 358.5 s | 380.4 s | 101.0 s |
| S11j PR 46755507095 | 617.6 s | 568.2 s | 156.3 s |
| CI cap `scripts/verify_go.sh` | 900 s | 900 s | 900 s |
| Added per-package cap | 12 s | 10 s | Whole CI cap |

The S11k judge measured +14.7/+6.8/+7.9 s for its M1/M2 cmd test cost. Iteration 469 separately measured a package-time minimum of −1.96 s (readings.md:42); the scopes differ. The exact S11k historical full pair includes the route/retained fixtures that bind a real listener. Local historical readings cover the listener-free part over pre-S11k `bab76fa9` vs B. New M1 rows share the existing checkout and the existing runner process pair for each exit path. No timing credit is booked against a removed assertion.

| Milestone | Added non-Chrome selectors in cmd | Added in daemon |
|---|---|---|
| M1 | `TestOperatorFinishMalformedNumstat/two-fields`; `TestOperatorRunnerProcessHandoff/{wrong-private-store,wrong-private-home,wrong-manifest-store}`; `TestOperatorRunnerProcessHandoff/{after-exit,after-kill}/{stale-claim-window,same-generation-other-nonce}`. Per-row readings below. | 0 selectors, 0 added code |
| M2 | 0 new non-Chrome selectors; existing route helper accepts the already-started server. | 0 |
| M3 | 0 new non-Chrome cmd selectors; new Node selector in host/surfacepage. | 0 |

`grep -rn WORLD_CHROME .github/` gives zero hits. `grep -c 'go test' .github/workflows/ci.yml` gives 10. With no browser variable the Chrome selectors report `SKIP COUNTED`, giving near-zero CI execution. An outside Chrome skip is an instrument failure. The scripts print uptime on each reading and compare the minimum of three successful pairs. A focused rerun has the same selector and injected clock. The historical controller used the same 900 s CI cap with a separate Studio fail-set comparison.

````text race-historical-cmd
RACE_LOGS /Users/voightkampff/.ailang/state/world-iter470/plan-scratch/rt-race.M1.history-local.ydHrNY
GO_LEG 1-base go test -count=1 -race -skip \^\(TestCLIAgainstSeToolsDaemon\|TestCLINoGenesisIsNoWorldHead\|TestDemoSeedApprovalPacket\|TestDemoSeedEndToEnd\|TestDemoSeedManifestReferences\|TestDemoSeedProofStage\|TestDemoSeedReadTestCheck\|TestDemoSeedRejectsToolReportRefusals\|TestDemoSeedRosterKindMismatchRefuses\|TestDemoSeedWhyNamedLinks\|TestMarketingStillRoutes\)\$ -timeout 12m -v -run \^\(TestOperatorFinishWorktreeFence\|TestOperatorFinishMalformedNumstat\|TestOperatorRunnerProcessHandoff\)\$ ./cmd/ailang-worldd/ load= 4:38  3 users, load averages: 8.86 9.01 7.87
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
--- PASS: TestOperatorFinishWorktreeFence (1.44s)
ok  	github.com/sunholo-data/ailang-world/cmd/ailang-worldd	3.154s
GO_LEG 1-stage go test -count=1 -race -skip \^\(TestCLIAgainstSeToolsDaemon\|TestCLINoGenesisIsNoWorldHead\|TestDemoSeedApprovalPacket\|TestDemoSeedEndToEnd\|TestDemoSeedManifestReferences\|TestDemoSeedProofStage\|TestDemoSeedReadTestCheck\|TestDemoSeedRejectsToolReportRefusals\|TestDemoSeedRosterKindMismatchRefuses\|TestDemoSeedWhyNamedLinks\|TestMarketingStillRoutes\)\$ -timeout 12m -v -run \^\(TestOperatorFinishWorktreeFence\|TestOperatorFinishMalformedNumstat\|TestOperatorRunnerProcessHandoff\)\$ ./cmd/ailang-worldd/ load= 4:39  3 users, load averages: 24.41 13.63 9.69
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
--- PASS: TestOperatorFinishMalformedNumstat (1.96s)
    --- PASS: TestOperatorFinishMalformedNumstat/missing-fields (1.16s)
--- PASS: TestOperatorFinishWorktreeFence (1.50s)
--- PASS: TestOperatorRunnerProcessHandoff (8.18s)
    --- PASS: TestOperatorRunnerProcessHandoff/after-exit (3.55s)
    --- PASS: TestOperatorRunnerProcessHandoff/after-kill (4.62s)
ok  	github.com/sunholo-data/ailang-world/cmd/ailang-worldd	13.213s
RACE_PAIR 1 base=3.154 stage=13.213 delta=10.059
GO_LEG 2-base go test -count=1 -race -skip \^\(TestCLIAgainstSeToolsDaemon\|TestCLINoGenesisIsNoWorldHead\|TestDemoSeedApprovalPacket\|TestDemoSeedEndToEnd\|TestDemoSeedManifestReferences\|TestDemoSeedProofStage\|TestDemoSeedReadTestCheck\|TestDemoSeedRejectsToolReportRefusals\|TestDemoSeedRosterKindMismatchRefuses\|TestDemoSeedWhyNamedLinks\|TestMarketingStillRoutes\)\$ -timeout 12m -v -run \^\(TestOperatorFinishWorktreeFence\|TestOperatorFinishMalformedNumstat\|TestOperatorRunnerProcessHandoff\)\$ ./cmd/ailang-worldd/ load= 4:40  3 users, load averages: 21.82 13.60 9.75
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
--- PASS: TestOperatorFinishWorktreeFence (1.53s)
ok  	github.com/sunholo-data/ailang-world/cmd/ailang-worldd	3.282s
GO_LEG 2-stage go test -count=1 -race -skip \^\(TestCLIAgainstSeToolsDaemon\|TestCLINoGenesisIsNoWorldHead\|TestDemoSeedApprovalPacket\|TestDemoSeedEndToEnd\|TestDemoSeedManifestReferences\|TestDemoSeedProofStage\|TestDemoSeedReadTestCheck\|TestDemoSeedRejectsToolReportRefusals\|TestDemoSeedRosterKindMismatchRefuses\|TestDemoSeedWhyNamedLinks\|TestMarketingStillRoutes\)\$ -timeout 12m -v -run \^\(TestOperatorFinishWorktreeFence\|TestOperatorFinishMalformedNumstat\|TestOperatorRunnerProcessHandoff\)\$ ./cmd/ailang-worldd/ load= 4:40  3 users, load averages: 24.40 14.42 10.09
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
--- PASS: TestOperatorFinishMalformedNumstat (1.90s)
    --- PASS: TestOperatorFinishMalformedNumstat/missing-fields (1.14s)
--- PASS: TestOperatorFinishWorktreeFence (2.17s)
--- PASS: TestOperatorRunnerProcessHandoff (9.26s)
    --- PASS: TestOperatorRunnerProcessHandoff/after-exit (4.52s)
    --- PASS: TestOperatorRunnerProcessHandoff/after-kill (4.73s)
ok  	github.com/sunholo-data/ailang-world/cmd/ailang-worldd	15.524s
RACE_PAIR 2 base=3.282 stage=15.524 delta=12.242
GO_LEG 3-base go test -count=1 -race -skip \^\(TestCLIAgainstSeToolsDaemon\|TestCLINoGenesisIsNoWorldHead\|TestDemoSeedApprovalPacket\|TestDemoSeedEndToEnd\|TestDemoSeedManifestReferences\|TestDemoSeedProofStage\|TestDemoSeedReadTestCheck\|TestDemoSeedRejectsToolReportRefusals\|TestDemoSeedRosterKindMismatchRefuses\|TestDemoSeedWhyNamedLinks\|TestMarketingStillRoutes\)\$ -timeout 12m -v -run \^\(TestOperatorFinishWorktreeFence\|TestOperatorFinishMalformedNumstat\|TestOperatorRunnerProcessHandoff\)\$ ./cmd/ailang-worldd/ load= 4:40  3 users, load averages: 23.82 14.95 10.38
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
--- PASS: TestOperatorFinishWorktreeFence (1.49s)
ok  	github.com/sunholo-data/ailang-world/cmd/ailang-worldd	3.161s
GO_LEG 3-stage go test -count=1 -race -skip \^\(TestCLIAgainstSeToolsDaemon\|TestCLINoGenesisIsNoWorldHead\|TestDemoSeedApprovalPacket\|TestDemoSeedEndToEnd\|TestDemoSeedManifestReferences\|TestDemoSeedProofStage\|TestDemoSeedReadTestCheck\|TestDemoSeedRejectsToolReportRefusals\|TestDemoSeedRosterKindMismatchRefuses\|TestDemoSeedWhyNamedLinks\|TestMarketingStillRoutes\)\$ -timeout 12m -v -run \^\(TestOperatorFinishWorktreeFence\|TestOperatorFinishMalformedNumstat\|TestOperatorRunnerProcessHandoff\)\$ ./cmd/ailang-worldd/ load= 4:40  3 users, load averages: 22.63 14.98 10.44
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
--- PASS: TestOperatorFinishMalformedNumstat (1.47s)
    --- PASS: TestOperatorFinishMalformedNumstat/missing-fields (0.99s)
--- PASS: TestOperatorFinishWorktreeFence (1.46s)
--- PASS: TestOperatorRunnerProcessHandoff (8.00s)
    --- PASS: TestOperatorRunnerProcessHandoff/after-exit (4.74s)
    --- PASS: TestOperatorRunnerProcessHandoff/after-kill (3.25s)
ok  	github.com/sunholo-data/ailang-world/cmd/ailang-worldd	12.664s
RACE_PAIR 3 base=3.161 stage=12.664 delta=9.503
RACE_MIN_DELTA 9.503
ALL_DONE
````

````text race-local-cmd
RACE_LOGS /Users/voightkampff/.ailang/state/world-iter470/plan-scratch/rt-race.M1.local.dhbwFC
GO_LEG 1-base go test -count=1 -race -skip \^\(TestCLIAgainstSeToolsDaemon\|TestCLINoGenesisIsNoWorldHead\|TestDemoSeedApprovalPacket\|TestDemoSeedEndToEnd\|TestDemoSeedManifestReferences\|TestDemoSeedProofStage\|TestDemoSeedReadTestCheck\|TestDemoSeedRejectsToolReportRefusals\|TestDemoSeedRosterKindMismatchRefuses\|TestDemoSeedWhyNamedLinks\|TestMarketingStillRoutes\)\$ -timeout 12m -v -run \^\(TestOperatorFinishWorktreeFence\|TestOperatorFinishMalformedNumstat\|TestOperatorRunnerProcessHandoff\)\$ ./cmd/ailang-worldd/ load= 4:38  3 users, load averages: 8.86 9.01 7.87
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
--- PASS: TestOperatorFinishMalformedNumstat (1.41s)
    --- PASS: TestOperatorFinishMalformedNumstat/missing-fields (0.61s)
--- PASS: TestOperatorFinishWorktreeFence (1.47s)
--- PASS: TestOperatorRunnerProcessHandoff (9.52s)
    --- PASS: TestOperatorRunnerProcessHandoff/after-exit (4.55s)
    --- PASS: TestOperatorRunnerProcessHandoff/after-kill (4.96s)
ok  	github.com/sunholo-data/ailang-world/cmd/ailang-worldd	14.645s
GO_LEG 1-stage go test -count=1 -race -skip \^\(TestCLIAgainstSeToolsDaemon\|TestCLINoGenesisIsNoWorldHead\|TestDemoSeedApprovalPacket\|TestDemoSeedEndToEnd\|TestDemoSeedManifestReferences\|TestDemoSeedProofStage\|TestDemoSeedReadTestCheck\|TestDemoSeedRejectsToolReportRefusals\|TestDemoSeedRosterKindMismatchRefuses\|TestDemoSeedWhyNamedLinks\|TestMarketingStillRoutes\)\$ -timeout 12m -v -run \^\(TestOperatorFinishWorktreeFence\|TestOperatorFinishMalformedNumstat\|TestOperatorRunnerProcessHandoff\)\$ ./cmd/ailang-worldd/ load= 4:40  3 users, load averages: 22.93 13.67 9.76
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
--- PASS: TestOperatorFinishMalformedNumstat (2.43s)
    --- PASS: TestOperatorFinishMalformedNumstat/missing-fields (0.71s)
    --- PASS: TestOperatorFinishMalformedNumstat/two-fields (0.69s)
--- PASS: TestOperatorFinishWorktreeFence (1.35s)
--- PASS: TestOperatorRunnerProcessHandoff (6.82s)
    --- PASS: TestOperatorRunnerProcessHandoff/wrong-private-store (0.43s)
    --- PASS: TestOperatorRunnerProcessHandoff/wrong-private-home (0.31s)
    --- PASS: TestOperatorRunnerProcessHandoff/wrong-manifest-store (0.29s)
    --- PASS: TestOperatorRunnerProcessHandoff/after-exit (2.97s)
        --- PASS: TestOperatorRunnerProcessHandoff/after-exit/stale-claim-window (0.27s)
        --- PASS: TestOperatorRunnerProcessHandoff/after-exit/same-generation-other-nonce (0.02s)
    --- PASS: TestOperatorRunnerProcessHandoff/after-kill (2.82s)
        --- PASS: TestOperatorRunnerProcessHandoff/after-kill/stale-claim-window (0.08s)
        --- PASS: TestOperatorRunnerProcessHandoff/after-kill/same-generation-other-nonce (0.04s)
ok  	github.com/sunholo-data/ailang-world/cmd/ailang-worldd	12.762s
RACE_PAIR 1 base=14.645 stage=12.762 delta=-1.883
GO_LEG 2-base go test -count=1 -race -skip \^\(TestCLIAgainstSeToolsDaemon\|TestCLINoGenesisIsNoWorldHead\|TestDemoSeedApprovalPacket\|TestDemoSeedEndToEnd\|TestDemoSeedManifestReferences\|TestDemoSeedProofStage\|TestDemoSeedReadTestCheck\|TestDemoSeedRejectsToolReportRefusals\|TestDemoSeedRosterKindMismatchRefuses\|TestDemoSeedWhyNamedLinks\|TestMarketingStillRoutes\)\$ -timeout 12m -v -run \^\(TestOperatorFinishWorktreeFence\|TestOperatorFinishMalformedNumstat\|TestOperatorRunnerProcessHandoff\)\$ ./cmd/ailang-worldd/ load= 4:41  3 users, load averages: 23.34 15.52 10.72
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
--- PASS: TestOperatorFinishMalformedNumstat (1.38s)
    --- PASS: TestOperatorFinishMalformedNumstat/missing-fields (0.95s)
--- PASS: TestOperatorFinishWorktreeFence (1.54s)
--- PASS: TestOperatorRunnerProcessHandoff (8.50s)
    --- PASS: TestOperatorRunnerProcessHandoff/after-exit (5.14s)
    --- PASS: TestOperatorRunnerProcessHandoff/after-kill (3.36s)
ok  	github.com/sunholo-data/ailang-world/cmd/ailang-worldd	12.995s
GO_LEG 2-stage go test -count=1 -race -skip \^\(TestCLIAgainstSeToolsDaemon\|TestCLINoGenesisIsNoWorldHead\|TestDemoSeedApprovalPacket\|TestDemoSeedEndToEnd\|TestDemoSeedManifestReferences\|TestDemoSeedProofStage\|TestDemoSeedReadTestCheck\|TestDemoSeedRejectsToolReportRefusals\|TestDemoSeedRosterKindMismatchRefuses\|TestDemoSeedWhyNamedLinks\|TestMarketingStillRoutes\)\$ -timeout 12m -v -run \^\(TestOperatorFinishWorktreeFence\|TestOperatorFinishMalformedNumstat\|TestOperatorRunnerProcessHandoff\)\$ ./cmd/ailang-worldd/ load= 4:41  3 users, load averages: 24.76 16.21 11.05
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
--- PASS: TestOperatorFinishMalformedNumstat (3.10s)
    --- PASS: TestOperatorFinishMalformedNumstat/missing-fields (0.94s)
    --- PASS: TestOperatorFinishMalformedNumstat/two-fields (1.20s)
--- PASS: TestOperatorFinishWorktreeFence (1.86s)
--- PASS: TestOperatorRunnerProcessHandoff (12.48s)
    --- PASS: TestOperatorRunnerProcessHandoff/wrong-private-store (1.13s)
    --- PASS: TestOperatorRunnerProcessHandoff/wrong-private-home (0.70s)
    --- PASS: TestOperatorRunnerProcessHandoff/wrong-manifest-store (0.78s)
    --- PASS: TestOperatorRunnerProcessHandoff/after-exit (4.99s)
        --- PASS: TestOperatorRunnerProcessHandoff/after-exit/stale-claim-window (0.24s)
        --- PASS: TestOperatorRunnerProcessHandoff/after-exit/same-generation-other-nonce (0.03s)
    --- PASS: TestOperatorRunnerProcessHandoff/after-kill (4.83s)
        --- PASS: TestOperatorRunnerProcessHandoff/after-kill/stale-claim-window (0.26s)
        --- PASS: TestOperatorRunnerProcessHandoff/after-kill/same-generation-other-nonce (0.15s)
ok  	github.com/sunholo-data/ailang-world/cmd/ailang-worldd	19.294s
RACE_PAIR 2 base=12.995 stage=19.294 delta=6.299
GO_LEG 3-base go test -count=1 -race -skip \^\(TestCLIAgainstSeToolsDaemon\|TestCLINoGenesisIsNoWorldHead\|TestDemoSeedApprovalPacket\|TestDemoSeedEndToEnd\|TestDemoSeedManifestReferences\|TestDemoSeedProofStage\|TestDemoSeedReadTestCheck\|TestDemoSeedRejectsToolReportRefusals\|TestDemoSeedRosterKindMismatchRefuses\|TestDemoSeedWhyNamedLinks\|TestMarketingStillRoutes\)\$ -timeout 12m -v -run \^\(TestOperatorFinishWorktreeFence\|TestOperatorFinishMalformedNumstat\|TestOperatorRunnerProcessHandoff\)\$ ./cmd/ailang-worldd/ load= 4:42  3 users, load averages: 31.09 20.15 12.98
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
--- PASS: TestOperatorFinishMalformedNumstat (1.35s)
    --- PASS: TestOperatorFinishMalformedNumstat/missing-fields (0.70s)
--- PASS: TestOperatorFinishWorktreeFence (1.79s)
--- PASS: TestOperatorRunnerProcessHandoff (11.27s)
    --- PASS: TestOperatorRunnerProcessHandoff/after-exit (5.57s)
    --- PASS: TestOperatorRunnerProcessHandoff/after-kill (5.69s)
ok  	github.com/sunholo-data/ailang-world/cmd/ailang-worldd	16.188s
GO_LEG 3-stage go test -count=1 -race -skip \^\(TestCLIAgainstSeToolsDaemon\|TestCLINoGenesisIsNoWorldHead\|TestDemoSeedApprovalPacket\|TestDemoSeedEndToEnd\|TestDemoSeedManifestReferences\|TestDemoSeedProofStage\|TestDemoSeedReadTestCheck\|TestDemoSeedRejectsToolReportRefusals\|TestDemoSeedRosterKindMismatchRefuses\|TestDemoSeedWhyNamedLinks\|TestMarketingStillRoutes\)\$ -timeout 12m -v -run \^\(TestOperatorFinishWorktreeFence\|TestOperatorFinishMalformedNumstat\|TestOperatorRunnerProcessHandoff\)\$ ./cmd/ailang-worldd/ load= 4:42  3 users, load averages: 31.70 21.02 13.46
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
--- PASS: TestOperatorFinishMalformedNumstat (3.49s)
    --- PASS: TestOperatorFinishMalformedNumstat/missing-fields (1.37s)
    --- PASS: TestOperatorFinishMalformedNumstat/two-fields (1.10s)
--- PASS: TestOperatorFinishWorktreeFence (1.28s)
--- PASS: TestOperatorRunnerProcessHandoff (13.77s)
    --- PASS: TestOperatorRunnerProcessHandoff/wrong-private-store (0.85s)
    --- PASS: TestOperatorRunnerProcessHandoff/wrong-private-home (0.72s)
    --- PASS: TestOperatorRunnerProcessHandoff/wrong-manifest-store (1.13s)
    --- PASS: TestOperatorRunnerProcessHandoff/after-exit (6.03s)
        --- PASS: TestOperatorRunnerProcessHandoff/after-exit/stale-claim-window (0.32s)
        --- PASS: TestOperatorRunnerProcessHandoff/after-exit/same-generation-other-nonce (0.10s)
    --- PASS: TestOperatorRunnerProcessHandoff/after-kill (5.00s)
        --- PASS: TestOperatorRunnerProcessHandoff/after-kill/stale-claim-window (0.14s)
        --- PASS: TestOperatorRunnerProcessHandoff/after-kill/same-generation-other-nonce (0.06s)
ok  	github.com/sunholo-data/ailang-world/cmd/ailang-worldd	20.219s
RACE_PAIR 3 base=16.188 stage=20.219 delta=4.031
RACE_MIN_DELTA -1.883
ALL_DONE
````

````text race-paired-store
GO_LEG 1-base go test -count=1 -race -timeout 12m -v -run \^\(TestOperatorFinishRetainedSource\|TestOperatorFinishSuccessorClaim\|TestOperatorFinishRetryReady\)\$ ./host/store/ load= 4:40  3 users, load averages: 23.97 14.83 10.31
PATH_LENGTH TMPDIR=58 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
--- PASS: TestOperatorFinishRetainedSource (21.52s)
--- PASS: TestOperatorFinishSuccessorClaim (1.29s)
--- PASS: TestOperatorFinishRetryReady (1.15s)
ok  	github.com/sunholo-data/ailang-world/host/store	25.711s
GO_LEG 1-stage go test -count=1 -race -timeout 12m -v -run \^\(TestOperatorFinishRetainedSource\|TestOperatorFinishSuccessorClaim\|TestOperatorFinishRetryReady\)\$ ./host/store/ load= 4:41  3 users, load averages: 23.23 15.63 10.78
PATH_LENGTH TMPDIR=58 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
--- PASS: TestOperatorFinishRetainedSource (42.12s)
--- PASS: TestOperatorFinishSuccessorClaim (3.33s)
--- PASS: TestOperatorFinishRetryReady (1.75s)
ok  	github.com/sunholo-data/ailang-world/host/store	48.800s
RACE_PAIR 1 base=25.711 stage=48.800 delta=23.089
GO_LEG 2-base go test -count=1 -race -timeout 12m -v -run \^\(TestOperatorFinishRetainedSource\|TestOperatorFinishSuccessorClaim\|TestOperatorFinishRetryReady\)\$ ./host/store/ load= 4:42  3 users, load averages: 32.01 19.38 12.51
PATH_LENGTH TMPDIR=58 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
--- PASS: TestOperatorFinishRetainedSource (39.22s)
--- PASS: TestOperatorFinishSuccessorClaim (1.95s)
--- PASS: TestOperatorFinishRetryReady (1.40s)
ok  	github.com/sunholo-data/ailang-world/host/store	43.969s
GO_LEG 2-stage go test -count=1 -race -timeout 12m -v -run \^\(TestOperatorFinishRetainedSource\|TestOperatorFinishSuccessorClaim\|TestOperatorFinishRetryReady\)\$ ./host/store/ load= 4:43  3 users, load averages: 30.53 20.95 13.48
PATH_LENGTH TMPDIR=58 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
--- PASS: TestOperatorFinishRetainedSource (29.07s)
--- PASS: TestOperatorFinishSuccessorClaim (1.18s)
--- PASS: TestOperatorFinishRetryReady (0.75s)
ok  	github.com/sunholo-data/ailang-world/host/store	32.847s
RACE_PAIR 2 base=43.969 stage=32.847 delta=-11.122
GO_LEG 3-base go test -count=1 -race -timeout 12m -v -run \^\(TestOperatorFinishRetainedSource\|TestOperatorFinishSuccessorClaim\|TestOperatorFinishRetryReady\)\$ ./host/store/ load= 4:43  3 users, load averages: 28.39 21.59 14.02
PATH_LENGTH TMPDIR=58 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
--- PASS: TestOperatorFinishRetainedSource (17.77s)
--- PASS: TestOperatorFinishSuccessorClaim (1.08s)
--- PASS: TestOperatorFinishRetryReady (0.58s)
ok  	github.com/sunholo-data/ailang-world/host/store	20.825s
GO_LEG 3-stage go test -count=1 -race -timeout 12m -v -run \^\(TestOperatorFinishRetainedSource\|TestOperatorFinishSuccessorClaim\|TestOperatorFinishRetryReady\)\$ ./host/store/ load= 4:44  3 users, load averages: 25.67 21.46 14.15
PATH_LENGTH TMPDIR=58 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
--- PASS: TestOperatorFinishRetainedSource (11.11s)
--- PASS: TestOperatorFinishSuccessorClaim (1.04s)
--- PASS: TestOperatorFinishRetryReady (0.55s)
ok  	github.com/sunholo-data/ailang-world/host/store	14.118s
RACE_PAIR 3 base=20.825 stage=14.118 delta=-6.707
RACE_MIN_DELTA -11.122
ALL_DONE
````

````text race-surfacepage
GO_LEG 1-base go test -count=1 -race -timeout 12m -v -run \^\(TestOperatorCardLinkAllowlist\|TestOperatorReviewDetachedLiveness\)\$ ./host/surfacepage/ load= 4:58  3 users, load averages: 11.33 14.69 15.77
PATH_LENGTH TMPDIR=58 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
--- PASS: TestOperatorCardLinkAllowlist (0.19s)
ok  	github.com/sunholo-data/ailang-world/host/surfacepage	1.772s
GO_LEG 1-stage go test -count=1 -race -timeout 12m -v -run \^\(TestOperatorCardLinkAllowlist\|TestOperatorReviewDetachedLiveness\)\$ ./host/surfacepage/ load= 4:58  3 users, load averages: 15.86 15.57 16.07
PATH_LENGTH TMPDIR=58 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
--- PASS: TestOperatorCardLinkAllowlist (0.11s)
--- PASS: TestOperatorReviewDetachedLiveness (0.21s)
ok  	github.com/sunholo-data/ailang-world/host/surfacepage	1.834s
RACE_PAIR 1 base=1.772 stage=1.834 delta=0.062
GO_LEG 2-base go test -count=1 -race -timeout 12m -v -run \^\(TestOperatorCardLinkAllowlist\|TestOperatorReviewDetachedLiveness\)\$ ./host/surfacepage/ load= 4:58  3 users, load averages: 14.91 15.38 16.00
PATH_LENGTH TMPDIR=58 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
--- PASS: TestOperatorCardLinkAllowlist (0.10s)
ok  	github.com/sunholo-data/ailang-world/host/surfacepage	1.517s
GO_LEG 2-stage go test -count=1 -race -timeout 12m -v -run \^\(TestOperatorCardLinkAllowlist\|TestOperatorReviewDetachedLiveness\)\$ ./host/surfacepage/ load= 4:58  3 users, load averages: 14.91 15.38 16.00
PATH_LENGTH TMPDIR=58 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
--- PASS: TestOperatorCardLinkAllowlist (0.13s)
--- PASS: TestOperatorReviewDetachedLiveness (0.26s)
ok  	github.com/sunholo-data/ailang-world/host/surfacepage	1.771s
RACE_PAIR 2 base=1.517 stage=1.771 delta=0.254
GO_LEG 3-base go test -count=1 -race -timeout 12m -v -run \^\(TestOperatorCardLinkAllowlist\|TestOperatorReviewDetachedLiveness\)\$ ./host/surfacepage/ load= 4:58  3 users, load averages: 14.84 15.36 15.99
PATH_LENGTH TMPDIR=58 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
--- PASS: TestOperatorCardLinkAllowlist (0.11s)
ok  	github.com/sunholo-data/ailang-world/host/surfacepage	1.562s
GO_LEG 3-stage go test -count=1 -race -timeout 12m -v -run \^\(TestOperatorCardLinkAllowlist\|TestOperatorReviewDetachedLiveness\)\$ ./host/surfacepage/ load= 4:58  3 users, load averages: 14.84 15.36 15.99
PATH_LENGTH TMPDIR=58 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
--- PASS: TestOperatorCardLinkAllowlist (0.39s)
--- PASS: TestOperatorReviewDetachedLiveness (1.04s)
ok  	github.com/sunholo-data/ailang-world/host/surfacepage	2.954s
RACE_PAIR 3 base=1.562 stage=2.954 delta=1.392
RACE_MIN_DELTA 0.062
ALL_DONE
````

````bash historical-and-stage-race
S="$HOME/.ailang/state/world-iter470/plan-scratch"
# PENDING-OUTSIDE and UNINFORMATIVE UNDER SANDBOX for the full historical and cumulative cmd selectors.
/bin/bash "$S/race-cmd.sh" "$S/rt-base" M1 history
for m in M1 M2 M3; do /bin/bash "$S/race-cmd.sh" "$S/st-$m" "$m" budget || exit; done
````

````text ci-chrome-skip
PATH_LENGTH TMPDIR=58 state=58 cache=58
=== RUN   TestOperatorFinishWalkthroughInChrome
    operator_finish_chrome_test.go:30: SKIP COUNTED: the passkey page browser test needs WORLD_CHROME ("") and node on PATH (<nil>)
--- SKIP: TestOperatorFinishWalkthroughInChrome (0.00s)
=== RUN   TestOperatorStartToPRInChrome
    operator_start_finish_chrome_test.go:22: SKIP COUNTED: the passkey page browser test needs WORLD_CHROME ("") and node on PATH (<nil>)
--- SKIP: TestOperatorStartToPRInChrome (0.00s)
PASS
ok  	github.com/sunholo-data/ailang-world/cmd/ailang-worldd	0.316s
````

````text base-recorded
LEG store-plain rc=0 parser=0 timeouts=0 fails=0 secs=16
LEG store-race rc=0 parser=0 timeouts=0 fails=0 secs=74
LEG authority-plain rc=0 parser=0 timeouts=0 fails=0 secs=2
LEG agentrun-plain rc=0 parser=0 timeouts=0 fails=0 secs=16
LEG verbs-plain rc=0 parser=0 timeouts=0 fails=0 secs=2
LEG surfacepage-plain rc=0 parser=0 timeouts=0 fails=0 secs=5
LEG surfacepage-race rc=0 parser=0 timeouts=0 fails=0 secs=8
LEG checkrun-race rc=0 parser=0 timeouts=0 fails=0 secs=2
LEG worktree-race rc=0 parser=0 timeouts=0 fails=0 secs=8
LEG worktree-plain rc=0 parser=0 timeouts=0 fails=0 secs=5
LEG lawratchet-plain rc=0 parser=0 timeouts=0 fails=0 secs=1
LEG daemon-plain rc=1 parser=0 timeouts=0 fails=3 secs=381
LEG cmd-plain rc=1 parser=0 timeouts=0 fails=12 secs=385
LEG broker-plain rc=0 parser=0 timeouts=0 fails=0 secs=324
LEG verifygate-plain rc=0 parser=0 timeouts=0 fails=0 secs=246
LEG daemon-race rc=1 parser=0 timeouts=0 fails=4 secs=517
LEG cmd-race rc=1 parser=0 timeouts=0 fails=1 secs=954
````

````text tmpdir-pair-base
TMPDIR_PAIR default path=/var/folders/kr/h0wr2sj94vd6ljtmsxv8jkt00000gn/T/ length=49 state=58 cache=58
 4:45  3 users, load averages: 14.26 18.34 13.76
=== RUN   TestOperatorRunnerProcessHandoff
=== RUN   TestOperatorRunnerProcessHandoff/after-exit
    operator_runner_process_test.go:295: runner-lock: child 28070 did not reply: EOF, stderr --- FAIL: TestOperatorRunnerFixtureProcess (0.00s)
            operator_runner_process_test.go:59: runner fixture did not receive its private store and HOME
        FAIL
=== RUN   TestOperatorRunnerProcessHandoff/after-kill
    operator_runner_process_test.go:295: runner-lock: child 28119 did not reply: EOF, stderr --- FAIL: TestOperatorRunnerFixtureProcess (0.00s)
            operator_runner_process_test.go:59: runner fixture did not receive its private store and HOME
        FAIL
--- FAIL: TestOperatorRunnerProcessHandoff (1.33s)
    --- FAIL: TestOperatorRunnerProcessHandoff/after-exit (0.73s)
    --- FAIL: TestOperatorRunnerProcessHandoff/after-kill (0.60s)
FAIL
FAIL	github.com/sunholo-data/ailang-world/cmd/ailang-worldd	1.831s
FAIL
TMPDIR_PAIR physical path=/Users/voightkampff/.ailang/state/world-iter470/t.8T8cke/t length=58 state=58 cache=58
 4:46  3 users, load averages: 24.84 20.78 14.85
=== RUN   TestOperatorRunnerProcessHandoff
=== RUN   TestOperatorRunnerProcessHandoff/after-exit
=== RUN   TestOperatorRunnerProcessHandoff/after-kill
--- PASS: TestOperatorRunnerProcessHandoff (8.32s)
    --- PASS: TestOperatorRunnerProcessHandoff/after-exit (4.21s)
    --- PASS: TestOperatorRunnerProcessHandoff/after-kill (4.11s)
PASS
ok  	github.com/sunholo-data/ailang-world/cmd/ailang-worldd	8.695s
ALL_DONE
````

````text tmpdir-pair-M1
TMPDIR_PAIR default path=/var/folders/kr/h0wr2sj94vd6ljtmsxv8jkt00000gn/T/ length=49 state=58 cache=58
 4:38  3 users, load averages: 8.86 9.01 7.87
=== RUN   TestOperatorRunnerProcessHandoff
=== RUN   TestOperatorRunnerProcessHandoff/wrong-private-store
=== RUN   TestOperatorRunnerProcessHandoff/wrong-private-home
=== RUN   TestOperatorRunnerProcessHandoff/wrong-manifest-store
=== RUN   TestOperatorRunnerProcessHandoff/after-exit
=== RUN   TestOperatorRunnerProcessHandoff/after-exit/stale-claim-window
=== RUN   TestOperatorRunnerProcessHandoff/after-exit/same-generation-other-nonce
=== RUN   TestOperatorRunnerProcessHandoff/after-kill
=== RUN   TestOperatorRunnerProcessHandoff/after-kill/stale-claim-window
=== RUN   TestOperatorRunnerProcessHandoff/after-kill/same-generation-other-nonce
--- PASS: TestOperatorRunnerProcessHandoff (6.76s)
    --- PASS: TestOperatorRunnerProcessHandoff/wrong-private-store (0.04s)
    --- PASS: TestOperatorRunnerProcessHandoff/wrong-private-home (0.21s)
    --- PASS: TestOperatorRunnerProcessHandoff/wrong-manifest-store (0.03s)
    --- PASS: TestOperatorRunnerProcessHandoff/after-exit (3.08s)
        --- PASS: TestOperatorRunnerProcessHandoff/after-exit/stale-claim-window (0.07s)
        --- PASS: TestOperatorRunnerProcessHandoff/after-exit/same-generation-other-nonce (0.02s)
    --- PASS: TestOperatorRunnerProcessHandoff/after-kill (3.40s)
        --- PASS: TestOperatorRunnerProcessHandoff/after-kill/stale-claim-window (0.25s)
        --- PASS: TestOperatorRunnerProcessHandoff/after-kill/same-generation-other-nonce (0.05s)
PASS
ok  	github.com/sunholo-data/ailang-world/cmd/ailang-worldd	7.232s
TMPDIR_PAIR physical path=/Users/voightkampff/.ailang/state/world-iter470/t.HLXGJr/t length=58 state=58 cache=58
 4:39  3 users, load averages: 11.30 9.54 8.07
=== RUN   TestOperatorRunnerProcessHandoff
=== RUN   TestOperatorRunnerProcessHandoff/wrong-private-store
=== RUN   TestOperatorRunnerProcessHandoff/wrong-private-home
=== RUN   TestOperatorRunnerProcessHandoff/wrong-manifest-store
=== RUN   TestOperatorRunnerProcessHandoff/after-exit
=== RUN   TestOperatorRunnerProcessHandoff/after-exit/stale-claim-window
=== RUN   TestOperatorRunnerProcessHandoff/after-exit/same-generation-other-nonce
=== RUN   TestOperatorRunnerProcessHandoff/after-kill
=== RUN   TestOperatorRunnerProcessHandoff/after-kill/stale-claim-window
=== RUN   TestOperatorRunnerProcessHandoff/after-kill/same-generation-other-nonce
--- PASS: TestOperatorRunnerProcessHandoff (5.34s)
    --- PASS: TestOperatorRunnerProcessHandoff/wrong-private-store (0.05s)
    --- PASS: TestOperatorRunnerProcessHandoff/wrong-private-home (0.07s)
    --- PASS: TestOperatorRunnerProcessHandoff/wrong-manifest-store (0.04s)
    --- PASS: TestOperatorRunnerProcessHandoff/after-exit (2.68s)
        --- PASS: TestOperatorRunnerProcessHandoff/after-exit/stale-claim-window (0.12s)
        --- PASS: TestOperatorRunnerProcessHandoff/after-exit/same-generation-other-nonce (0.02s)
    --- PASS: TestOperatorRunnerProcessHandoff/after-kill (2.49s)
        --- PASS: TestOperatorRunnerProcessHandoff/after-kill/stale-claim-window (0.11s)
        --- PASS: TestOperatorRunnerProcessHandoff/after-kill/same-generation-other-nonce (0.11s)
PASS
ok  	github.com/sunholo-data/ailang-world/cmd/ailang-worldd	5.682s
ALL_DONE
````

### 1.4 Production callers

The census walks production Go by alias-aware patterns inherited from S11k. Each row has the same base and stage count for M1, M2, and M3. The census includes positive insertions for a claim caller, a production subprocess, a context root, and a production test-hook field. New runner-path local and registry write callers, production context roots, subprocess sites, and test-hook fields are all zero.

````text callers-M3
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

- **TMPDIR.** At B, `episode_finish_test.go:60,88–90` takes the literal fixture root from `t.TempDir()`. `operator_finish_local_test.go:42,55` canonicalizes the credentials path before signing the manifest. `host/store/credentials.go:189–196` calls `resolveDSN`, which uses symlink resolution at `host/store/writer_lock.go:144,154–172` to define DB/writer-lock identity. `operator_runner_process_test.go:284–288` supplies the raw root to `cfg.Home`, and :214–216 uses that value for child HOME. The `filepath.Dir(cfg.Credentials) != cfg.Home` comparison at :58 is the failing term under the `/var -> /private/var` alias. The first and third comparisons still hold there. Canonical credentials identity is correct production behavior. The runner separately checks the installed login home and rejects symlinks in path walks (`operator_service.go:65–91,117–125`). M1 resolves only the process fixture's root before serializing it and supplying the child's environment. Each unchanged identity predicate has a wrong-path child and a named must-die bypass. Both child HOME values in those controls are private real directories.
- **Carried-step limit.** The 33-step source is unreachable through the base writer. The 33rd operation-excluded step is refused in `host/store/operator_steps.go:31–41`. With 31 checks plus one commit, the 32-step source reaches `operator_finish_successor.go:81–119` and is valid. Widening only the writer builds a legitimate full 33-row source through the same APIs and proves the reader independently refuses. Removing only the reader cap stays equivalent on writer-reachable sources. The double widens the writer and removes the reader cap. Neither fixture fabricates a database row. The finish runner independently caps the manifest at 31 checks in `cmd/ailang-worldd/operator_finish_local.go:93`; the store-layer writer is the second guard used in the proof.
- **Two-process liveness.** V4 r1 §2.2 at :62–74 and §3.1–3.3 at :76–117 require a ten-second liveness lease separate from OS lock ownership, exact CAS, and recovery of a previously reserved effect. The nonce row uses the current generation, with every other heartbeat field unchanged. The stale-claim row uses the current nonce, generation and readiness with a confirmed unexpired action and challenges the strict ten-second cutoff in `host/store/operator_cas.go:132–156`. A later call with the original fresh injected clock claims that same action and enters the unchanged recovery witness. Neither row uses a sleep or waits for a heartbeat to age.
- **Chrome timing diagnosis.** The 469 record :1580 attributed the stall to waiting for the dropped-reply UI. The controller's measured first blocked operation is the earlier first `open("/surface")` from S11k Appendix P M3 :89 in that proposed file. The real mux saw zero `/surface` requests. Chrome launched with temporary HOME fails before navigation (controller 3/3 in iteration 470, historical 3/3 in iteration 469). Browser-first succeeds 1/1 in the controller's isolated diagnosis. At the current base `operator_browser_chrome_test.go:143–145` is the positive browser-first control. Its :72–74 HOME-before-looking line belongs to `TestOperatorFakePresetEligibility`, which never starts a browser. Source scan below found zero other HOME-before-`startPasskeyBrowser` tests. The port logs first-navigation failures at the named subtest. No further HOME ordering dependency was found in the Go or CDP path. An outside full-path rerun still gates any later defect.
- **Browser process boundary.** `passkey_page_driver_test.go:63–110` launches Node with a profile parent under `t.TempDir()` and no explicit `cmd.Env`. `testdata/passkey_cdp.mjs:12–28` creates `profile`, sets `--user-data-dir`, `--headless=new`, `--remote-debugging-port=0`, `--no-first-run`, `--no-default-browser-check`, `--disable-background-networking` and starts at `about:blank`. Node passes inherited env to Chrome. Browser data, DevTools port file and the virtual authenticator live in this fixture profile; the driver shuts down its recorded child on stdin EOF and removes the profile (:328–342). The Go cleanup waits for Node and on abnormal exit signals only its reported Chrome child (:96–104). No explicit driver access to a real HOME path is present. Both processes can still read inherited HOME, platform preferences or Keychain and per-user Chrome/XDG paths outside the profile if the OS or browser chooses to use them. Flags and a virtual authenticator do not provide filesystem confinement. No actual real-HOME write was established in the supplied outside readings or the source audit. Isolation beyond the shared helper's profile and its grandchild cleanup on forced driver timeout remain S11m carries. This plan uses the controller's browser-first fixture convention and overrides HOME before starting the private World/Git fixtures. Chrome process execution and cleanup are outside-only evidence.
- **Judge-456 detached review.** S11k's double is valid for a panel both disconnected and superseded. The broader redundancy claim is false at B. `host/surfacepage/app/app.js:4320–4332` closes the panel with `el.remove()` and does not advance `barTurn` from :2067–2073. A POST already made can resolve after Close. The new Node row holds the same turn, disconnects after the POST, then resolves the exact valid response. `operatorRequestControl` uses liveness at :1980,1996 and `showOperatorReview` rechecks at :4359,4371. The must-live positive proves one navigation and draft removal. The closed panel retains the exact draft and neither posts again nor navigates.
- **Laws and schema.** Zero lines of `design_docs/sketches/operatoraction.ail` change. `countAllowed` counts start 13, finish 11, launch 0 at :251–258, checked against extracted Go sites by `host/store/operatoraction_drift_test.go:72–95`. `host/store/operatorderive_drift_test.go`, the semantic-laws manifest and the lawratchet still gate the stage. There are no new production states, transitions, derivations, rows or step kinds. The existing schema-10 step kinds and receipt bytes are exercised as-is. The database user version remains 11 (`host/store/credentials.go:38–50,87,413`). No migration, upgrade parity leg or QUICKSTART restart change is introduced.

````text home-scan
HOME cmd/ailang-worldd/decide_page_sshsig_test.go:67 TestDecidePageSSHSIGPaste
HOME cmd/ailang-worldd/operator_browser_chrome_test.go:73 TestOperatorFakePresetEligibility
HOME cmd/ailang-worldd/operator_browser_chrome_test.go:145 TestOperatorStartWalkthroughInChrome
POSITIVE cmd/ailang-worldd/operator_browser_chrome_test.go:144,145 TestOperatorStartWalkthroughInChrome browser first
BASE_BROWSER_CALLS 36 HOME_BEFORE_BROWSER 0
ALL_DONE
````

In the staged M2 file, :22 starts the browser, :23 changes the Go fixture HOME and :88–90 names the first navigation failure. The other grep hits use HOME in preset eligibility and memory SSHSIG fixtures. The scan found 36 browser starts and one explicit browser-first HOME control.

````bash premise-search
S="$HOME/.ailang/state/world-iter470/plan-scratch"
python3 "$S/premises.py" "$S/rt-base"
/usr/bin/grep -rn WORLD_CHROME .github/
/usr/bin/grep -c 'go test' .github/workflows/ci.yml
````

## 2. Milestones and gates

| Milestone | Change | Gate |
|---|---|---|
| M1 | Canonical fixture HOME under both TMPDIR spellings, cap equivalence plus real 32-step positive, two-field real numstat record reshaped at subprocess boundary, same-generation other nonce and stale claim in the two-process handoff. | Exact judge base reproductions, named local mutations, outside TMPDIR pair, caller census, safe compile/vet/race readings and full outside stems/guards. |
| M2 | Start to exact PR on one real mux and a private Chrome profile. A dropped response reconnects to the same inert start, then the fixture drives two finish approvals, one local bare push, a lost PR-create response, verified read-back, record, detach, revoke and replay refusal. | Browser-first fixture, named HOME-first negative, exact record proof and outside-only browser mutants, three paired browser runs. The fake launch uses a closed tick channel and injected time, skips the service startup path, and drives revoke against fixture credentials through explicit finish turns. |
| M3 | Wait for first-Enter readiness and capture event/focus/network diagnostics; fix the S10e fixture comment; assert no second V3 gesture for a decided-but-unread card; run both judge-456 liveness scenarios and the original double under Node. | Browser row names and explicit refusal evidence, Node single and double coverage, stage caps and all whole-repo guards at the last commit. |

V4 §4.2 and §4.3 (`:130–151`) govern exact launch intent and the second approval. Read-back and no automatic repeat for unknown push/PR outcomes are in §3.3 and §5.4 (`:103–117,244–282`). Isolation and process evidence follow §6 (`:325–346`), §8's S11 split (`:367–396`) and §10's authority boundary (`:430–439`). W11 (:676–681), W13–W15 (:688–705), W26 (:766–771), W35–W37 (:827–857) are the corresponding start, credentials, ceremony and race anchors.

## 3. Operator output

The operator sees identical production text and assets. The tests read the currently shipped stopped launch, linked V3 card, exact finished PR, and successor remedy. The test-specific diagnostics are emitted only on a test failure.

````text before
Open pull request
````

````text after
Open pull request
````

`host/daemon/surface_operator_read.go:85–88` supplies the link. `docs/QUICKSTART.md` is byte-identical. `TestOperatorFinishRetainedWalkthrough/new-card-authorized` reads the existing printed successor walkthrough (`operator_finish_retained_test.go:408`), and `TestQuickstartSection20MatchesTheFinishFlag` covers the finish help. There is no new walkthrough or operator wording.

## 4. Acceptance, timing and fail sets

The controller runs outside the current tool sandbox. `outside.sh` is the stage entry point. Go test output is text, and every whole leg uses package-qualified fail sets compared with the recorded base, a firing parser control, explicit timeout and per-leg rc. Timeout or nonzero rc without attributed test failure is an instrument failure. Cmd race adds the fixed row-271 test skip. Whole cmd and daemon comparisons are **PENDING — controller to measure**.

````bash outside-gates
S="$HOME/.ailang/state/world-iter470/plan-scratch"
for m in M1 M2 M3; do
  /bin/bash "$S/outside.sh" "$S/st-$m" "$m" focused || exit
  /bin/bash "$S/outside.sh" "$S/st-$m" "$m" chrome || exit
done
````

````bash whole-cmd-daemon
S="$HOME/.ailang/state/world-iter470/plan-scratch"
# Recorded base fail sets, 45m for cmd/daemon Go legs, 20m for store/surfacepage.
# See outside.sh whole() and env.sh CMD_SKIP for the exact expanded go test commands.
exec /bin/bash "$S/outside.sh" "$S/st-M3" M3 whole
````

````bash tmpdir-paired
S="$HOME/.ailang/state/world-iter470/plan-scratch"
/bin/bash "$S/tmpdir-pair.sh" "$S/st-M1" default || exit
/bin/bash "$S/tmpdir-pair.sh" "$S/st-M1" physical
````

Every whole command is bounded by the shipped `bounded.py`. Commit gates consume recorded base sets and execute every guard regardless of earlier guard rc. Any missing guard file is `NOT-RUN` and fails the gate. The listener and Chrome arms are **UNINFORMATIVE UNDER SANDBOX** and **PENDING-OUTSIDE**. Focused runs the listener guards, race budget, and listener-free named mutants. Chrome runs three base/stage pairs per inventory package from a fresh base export, requires each new named witness to pass three times, and runs its stage’s browser mutants. Any `--- SKIP` or `SKIP COUNTED` is an instrument failure. See §5.6 for the exact commands.

## 5. Branch traces and mutation gates

### 5.1 M1 — Judge-469 test carries and runner fixture

| Comparison | Positive | Refusal or incompatible state | Unchanged evidence |
|---|---|---|---|
| Private test process config | Both real child processes open the same canonical private store under the fixture HOME, do pipe work, then are reaped. | `wrong-private-store`, `wrong-private-home`, `wrong-manifest-store` each change one input. Child exits 1 with the exact fixture refusal. | Two migrated private credential DBs and sidecars. No worktree, remote, registry, action or side-effect fixtures exist in these control rows. |
| Source step cap | `TestOperatorFinishRetainedSource/step-cap-32` builds 31 checks and one commit with the real writer, plus card/push/operation entries outside the query's selected kinds. The exact checks, stored action and SHA read back. | `step-cap-33` attempts 32 checks and one commit. Writer returns `ErrOperatorConflict`. With writer widened, read side returns the same class and an empty successor/journal. | Logical row fingerprints and database/sidecar evidence, including credentials, steps, receipts and counters. Store-only row has no Git or runner subprocess effects. |
| Malformed numstat | Existing three tracked/untracked paths from real Git with no wrapper. | `missing-fields` remains. `two-fields` removes the first field and tab from real Git output with a NUL-delimited filter and prechecks exact width. `errOperatorFinishFence` and a zero tree. Under mutant `fields[2]` panics and the named row reports it. | World and credentials DBs, worktree HEAD/admin/reflog/index/config/branch and file content, nonempty bare refs and absent fake gh log. The memory daemon counters remain zero. |
| Heartbeat nonce equality | The second live heartbeat passes unchanged. The exact previously claimed reservation is observed once by the second process. | `after-kill/same-generation-other-nonce` swaps only to the old nonce at the successor's live generation. It must return `stale-runner`. The after-exit path exercises the same row. | Existing full handoff fingerprint (worktree admin, Git state, world/credentials DBs, remote refs, counters, absent gh log). |
| Claim age | At the first process's injected fresh time, a confirmed action with the same digest, generation and current owner is claimed exactly once. | `after-kill/stale-claim-window` requests the same claim at observed heartbeat plus ten seconds, before the action deadline. `ErrOperatorRunner`. The after-exit path exercises the same row. | Same fingerprint before and after the refused claim. The child still holds both locks. |

### 5.2 M2 and M3 — Branch traces

| M | Slice | Pin |
|---|---|---|
| M2 | Start approval response lost | Fake loss in browser fetch after real mux returns 200. Exact durable requested ID then Reconnect read-only task and the same confirmed signed browser task. |
| M2 | Finish preparation and V3 | Real exact signed action, real local commit and linked V3 request generated by production. A store-backed check outcome is verified by ref and log entry. The virtual enrolled key records the actual decision/request objects, fetched from the same real mux. |
| M2 | Push then one lost PR reply | Local bare push matches the approved SHA. Fake gh create checks the actual signed body file and writes one call before return 2. Browser shows unproven and no PR link. |
| M2 | Exact adoption, record and replay | Remote reconciliation matches pinned repo, head/OID, base, title/body/draft and label. An immediate journal read proves exact PR adoption and one create/push line before record. Real record through mux, cleanup turns and one stable HTML PR href. Terminal repeat is `ErrOperatorMissing`, with unchanged stores, status JSON, local/bare refs, check/outcome/record counters, process marker and fake tool logs. |
| M2 | Browser launch environment | `m2-home-first-must-die` inverts exactly the two fixture lines. A pristine exact row must succeed. The mutant must fail at the first navigation, with a timed-out or EOF driver annotation rather than a later assertion. |
| M3 | First Enter | Browser readiness and input focus, capture-phase trusted Enter/active target/value, document state and resource timings if the panel never opens. S11k route capture and catalogue history wording at the same helper. |
| M3 | Decided but unread | The real ceremony advances passkey count. V3 is durable approved; the runner has not read it back; the action still awaits confirmation and holds that exact issued reason. DOM and refreshed JSON have an absent link. No writer turn intervenes or changes anything. |
| M3 | Node liveness | Detached-and-superseded row with a live submit control, two single-clause removals and a direct both-clause removal. A connected/current control starts POST, then Close detaches the same-turn panel with the reply pending. The stale UI keeps the reconnect draft. |

### 5.3 Equivalence, controls and outside fixture audit

| ID group | Fixtures audited at stage |
|---|---|
| `m3-exact-pr-link` and `m3-must-live` | Stdout marker `ran` comes from `fakeLaunchMarker` (operator_launch_test.go). `newPresetFixture` creates the `dev` base ref and real commit from `newEpisodeFixture`. `finishRouteForLaunch` clones its local repo into `remote.git`, writes the nominated change to the actual episode worktree, pins test tools and stores. The browser uses the same test daemon mux and ephemeral listener throughout. Real terminal lookup parses the fields in `episode_finish_dispatch.go:116–185`; `pinBrowserPRTools` writes the JSON and body before any read and derives reply identity from exact decoded card scope. The expected HTTP links arise from the real V3 decision objects and the completed finish record. The inherited ordinary route stub only echoed the check commit without storing its object (base :229–240). M2 seeds before opening the daemon, supplies the preseed bytes at :132 and compares exact emitted bytes in the route fixture at :245–255. `finishWorldEvidence` checks the resulting receipt ref and entry against committed World history. `surface_operator_read.go:87` renders the exact anchor and `operator/card.js` does not rewrite it. |
| `m3-lost-pr-readback` | Same fixture. `pinBrowserPRTools` removes the fixture head before the push, substitutes only the approved remote with the local bare repo, and writes the two runtime logs on their corresponding effects. Git sees a populated bare HEAD and actual approved branch after push. The read-back kill is at `finish turn:` because using the fall-through when the PR is already reserved at version 2 sends version 1 to `ObserveOperatorStep` (`operator_finish_remote.go:104–140`). Body, reply, logs, HEAD/index and admin files have real creators. |
| `m2-home-first-must-die` | Same fixture and same mutation runner; failure signature is the first navigation in the named row. The mutant often never reaches creation of the remote/PR files. Temporary browser profile, Node/CDP handshake, virtual passkey and the fresh real httptest listener are the only required setup up to the expected failure. The pristine control requires the complete end-to-end fixture. |
| `j-daemon-outcome-guard` | The route fixture creates the completed fake launch, approved file, nonempty local bare repo and the real daemon. `consumeFinish` calls readiness before local checks and commit, creating the fake `gh-call-log` (base `operator_finish_runner.go:219`, `operator_finish_route_test.go:63–64`). Git worktree admin metadata is produced by real worktree creation. Chrome uses the production V3 put/consume path and a virtual enrolled key before the named row. Near inspection `refreshed(false, issued)` and direct DOM hide checks protect the same branch. The first failing assertion is the direct `already decided card still offers confirmation` before the refresh, for the same named row. |
| M1 store double | `finishTerminalFixtureWithCommit` supplies real migration, approvaltest signer, confirmed action, live owner, exact sequential check reservations/observations, local commit receipt, canonical V3 and push reserve. Stage observer counts exactly 33 checks/commit rows under the writer mutant before the reader is tested. |
| M3 Node | `runOperatorScript` writes the embedded production `AppScript` to a test temp file, executes the exact exported review in Node and uses an explicit response promise. Each clause independently blocks the detached-and-superseded row. The explicit two-clause removal fails that row. The current-only edit also fails the reachable same-turn late-reply row. |

M2 uses the current service fixture's `activationTestBudget` (3 min), which replaces the one-second default through `operatorContext` (`operator_runner.go:36–44,197–224`). Its closed tick channel drives one turn each time (`operator_launch_test.go:105–113`). It calls no real launchctl or daemon address. The cleanup binds revocation to the fixture's minted session and store, and advances an injected atomic clock for HTTP. This bypasses the scheduling pattern of the load-sensitive `TestOperatorServiceStartup` and `TestSessionRevokeByEpisode`, whose existing tests remain in the outside inventories. The validated fake gh environment excludes token/config variables. Test-owned filesystem writes occur under test temporaries or scratch.

Preference (a) uses the test-only seed at `operator_finish_retained_test.go:26–64`. It opens the writer at :43 and closes it on return at :47. The pre-launch catalogue has the pinned agent and check. `host/store/operator_review.go:38–47` derives the signed start from the same catalogue fields, and `episode_finish.go:746–775` consumes those fields, episode identity, report entries and check output to build the outcome. Both seed and runner fixture derive an identical report and synthetic head through `operator_finish_route_test.go:50–57`. Chrome :25–35 seeds first, :62–67 opens the one long-lived daemon writer (`host/daemon/daemon.go:817–824`), and :132 supplies the preseed bytes. The existing history-backed route callers continue seeding in their helper before starting their daemon. The new guard at Route :96–100 refuses a history request with an open server and missing preseed bytes.

The evidence read was already read-only in `operator_finish_manifest.go:96`, so changing that read would leave the second writer intact. The daemon keeps its store internal at `host/daemon/daemon.go:845–849`. Seeding before startup uses the existing real store without requiring a production seam or more fixture routing. Turning history off removes the lock conflict but the judge measured that the evidence assertion then fails. The controller's history-off diagnostic completed in 8.83 s with the assertion omitted. It supports browser-first fixture ordering and subsequent path feasibility, while the history-on check is kept here.

#### M2 audit from the round-1 writer failure to the last assertion

Line numbers in this table refer to the revised M2 tree. `Chrome` means `cmd/ailang-worldd/operator_start_finish_chrome_test.go`, and `Route` means `cmd/ailang-worldd/operator_finish_route_test.go`. Judge-470 reached the helper call in round 1 and reached none of the later Chrome assertions. The controller's history-off diagnostic completed the older body, including Git cleanup and fingerprints, in `dg/run5.log`. Round 2 still requires the exact browser tests outside.

| Code | Assumptions checked against creators and readers |
|---|---|
| Chrome :132; Route :59–101, :268–278 | The browser start already minted one real `EpisodeStart` with a pinned sandboxed check, prepared a linked worktree and wrote the session token (`operator_launch_test.go:87–103`). The closed tick and stopped card establish that the fake child exited. Route writes the attributed change in that worktree, clones the populated temporary repo into a local bare remote with a resolvable HEAD, pins fake gh/git in the validated tool dir, rewrites private record/plist, and publishes a generation-matched finish catalogue at the start base. The existing runner lock lives through the row (`operator_activation_test.go:98–103`). The seed writer has closed at Chrome :35, and the same daemon owns the World writer at :62–67. Route checks for preseed bytes before it could attempt a second writer. |
| Chrome :133–151; Route :114–142, :166–208 | The same listener and origin still serve the new finish review, inert action, enabled key and confirmation. The registered virtual key belongs to that private credentials DB and origin (Chrome :68–72, :88–95). The action ID/status path are filled before the check. The fixture report has the exact minted start, attributed file and entry interval. The local turn takes the episode lock, uses the real mint's token and pinned argv against the MCP stub, exposes the check reservation, and refuses the competing terminal lock with `ErrOperatorConflict` naming this action (Route :181–208). |
| Chrome :151–172; Route :239–256; `operator_finish_manifest.go:91–114` | The report, synthetic head/world/log replies and existing check writer produce the one exact canonical outcome commit, including the seeded head and log index. The fake commit arm compares the emitted bytes with the preseed; it only echoes that commit's selected head. The credentials journal contains exactly one receipt, whose object ref, payload hash, semantic ID, check/class and commit index must match the preseed through a read-only World handle. Local Git writes a real commit for the change. The second turn freezes the signed V3 card with an exact linked request and persisted action state. Deterministic entropy supplies the V3 bytes. |
| Chrome :173–195; Route :150–164 | The actual same-origin confirmation page exposes the issued V3 link and records an approved request. The World decision object exists at `decision.DecisionRef` and contains the exact request-object ref. Both are fetched from the real mux; the runner's proxy forwards only the explicit GET allowlist. The injected browser/runner clock advances to `card.CreatedAt + 20`, still inside the live session and card limits, and refreshes the private runner lease before the exact proof reserves the push. |
| Chrome :196–210 and :262–315 | `pinBrowserPRTools` decodes the canonical card and scope, creates signed-body/reference reply files and executable scripts, updates pinned hashes and rewrites record/plist. The branch target is removed from the **local** bare remote, with the original bare HEAD available for base probes. Git uses the existing temporary repo's Git binary, redirects the exact approved URL to the bare clone, and logs one push which writes the approved SHA. Fake gh reads the exact body file on create, appends the create log before dropping the reply, and exposes the typed list reply only after that log exists. Both logs must exist by the reconciliation turn. The pending reservation has an empty PR URL and the card has no link. Read-back observes the exact approved PR and leaves both logs at one write. |
| Chrome :211–225; Route :209–238; `operator_finish_cleanup.go:39–154` | The runner sends one POST through the allowlisted record gate to the real mux with the minted session and verified V3 proof. The daemon persists a finish record in the same World DB; cleanup verifies its ref as well as push, commit, manifest, config and journal identities. The six turns reserve targets, dispatch and observe same-OID detach, dispatch and observe revoke of the persisted episode session IDs, then publish terminal state. `episode_finish_resume.go:133–143` changes the worktree HEAD without removing the branch, worktree or its admin directory. Success requires a nonempty record ref and the exact PR URL in journal and HTML. |
| Chrome :226–239; `operator_launch_test.go:25` | The migrated credentials DB contains one start, one finish, one V3 request, one push reservation and the enrolled `fixture-sol` credential. Its counter is 4 after the three successful ceremonies over the enrolled fixture. The real bare branch resolves to the card SHA. The check, outcome, and record counters each read one. The push and create log files each contain one line. The fake child created `r.bin/ran` by appending its single byte. |
| Chrome :241–258; `operator_finish_record_fields_test.go:17–33`; `surface_operator_read.go:44–46,93–105` | The retained worktree and real repo still resolve its admin dir, the worktree `.git` pointer and the admin `HEAD`, `index`, `gitdir` and `commondir`. The real repo created `.git/config`; the stores and effect logs exist. Fingerprints include DB WAL/journal sidecars or record their absence. Both refs listings use the private repo and bare clone, and status JSON uses the same injected clock. The drained runner returns `ErrOperatorMissing`; the fingerprint, status, both refs listings and counters must still agree. The driver resets its own tab and the registered cleanups reap fixture processes and close the test listener/daemon. |

Fixture isolation follows the code paths above. The literal `http://localhost:7644` is a header allow-list value at Chrome :63 and Route :102, :129. Requests use the ephemeral `srv.URL` or the explicit in-memory transport. Fake gh/git are installed in the fixture tool dir and pinned. The displayed `github.com` PR link is observed in the DOM and never navigated. The real browser run is **PENDING-OUTSIDE**. The shared driver’s inherited HOME reach is in §8.


### 5.4 Existing tests and helpers edited

| M | Base file/test | Existing assertions |
|---|---|---|
| M1 | `operator_runner_process_test.go` / `TestOperatorRunnerFixtureProcess`, `TestOperatorRunnerProcessHandoff` | Re-exec and pipe protocols, original strict equality fence, stale-but-live exclusion, clean exit/SIGKILL, owner and generation, recovery and replay retained. Add three bad-config controls and two nested comparisons. |
| M1 | `operator_finish_tree_test.go` / `TestOperatorFinishMalformedNumstat`, `TestOperatorCommitReservationFence` | Keep missing-fields assertion and positive Git control, extend state evidence, and pass explicit identity on the existing foreign commit. |
| M1 | `host/store/operator_finish_successor_test.go` / `TestOperatorFinishRetainedSource` | Existing topology/receipt refusals retained, add step boundaries. |
| M1 | `host/store/operator_finish_terminal_test.go` / `finishTerminalFixture` | Existing callers still require successful reservation. New helper permits a store-layer refusal to be inspected before the finish boundary. |
| M2 | `operator_finish_route_test.go` / `newFinishRouteWithHistory` used by RouteWorker, ReadyRoute and retained walkthrough | Extract common setup with optional already-open server. The Chrome caller supplies preseed bytes. Existing route constructors seed when requested before starting their daemon and keep their catalogue/capture/assertion paths. |
| M3 | `operator_finish_route_test.go` / `newFinishRoute` | Correct the S10e comment. |
| M3 | `operator_finish_chrome_test.go` / `TestOperatorFinishWalkthroughInChrome` | First-Enter readiness/diagnostics and decided-unread row. Exact two signatures, expiry boundary, approval + read-back checks preserved. HOME changes after the browser is started, before private fixture construction. |
| M3 | `host/surfacepage/operator_test.go` | Existing tests unchanged. Add `TestOperatorReviewDetachedLiveness` with two exact Node cases. |

**Commit-creating Git identities.**

| Call | Identity |
|---|---|
| M1 tracked `git commit`, stage tree `operator_finish_tree_test.go` | `-c user.name=Fixture -c user.email=fixture@invalid` |
| M1 foreign `git commit-tree`, same file's reservation-fence test | Same explicit flags. |
| M1 shared `newFinishFixture`, base `episode_finish_test.go:79` | Same explicit flags. |
| M2/M3 shared `newEpisodeFixture`, base `session_new_test.go:43` | Existing explicit `user.name=se`, `user.email=se@example.invalid`. |
| M2/M3 shared `newPresetFixture`, base `preset_test.go:57` | Existing explicit `user.name=test`, `user.email=test@example.invalid`. |
| M2/M3 route fixture foreign `commit-tree` | Existing explicit `user.name=Fixture`, `user.email=fixture@invalid`. |
| Production `g.commit`, exercised by M1/2/3 | `operator_finish_tree.go:355–374` passes explicit author `<agent> via AILANG World <ailang-world@invalid>` and the manifest committer `Fixture Operator <fixture@example.invalid>` via the Git env. |

### 5.5 Stem selectors and asset inventories

The inventory is generated from every cumulative touched file in every stage and widened to pinned/golden surface assets, CSP, card/app JS, QUICKSTART readers, status lines, exact GH argv, and the existing mandatory guards. The final controller input is `plan-scratch/stem-list.txt` with one `pkg TestName` per line. Each outside stage includes the full applicable inventory via focused plus browser legs, with direct no-skip browser witnesses. Fast acceptance executes the inspected listener-free subset plus the named store/host law tests.

````text stem-M3
FILE cmd/ailang-worldd/operator_finish_chrome_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishMalformedNumstat TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRetainedWalkthrough TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_route_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishMalformedNumstat TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRetainedWalkthrough TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_tree_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishMalformedNumstat TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRetainedWalkthrough TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_runner_process_test.go TestOperatorRunnerFixtureProcess TestOperatorRunnerProcessHandoff
FILE cmd/ailang-worldd/operator_start_finish_chrome_test.go TestOperatorStartToPRInChrome
FILE host/store/operator_finish_successor_test.go TestCommitFinishRecord TestFailOperatorFinishPush TestNextOperatorFinishCard TestOperatorFinishAdmittedExpiry TestOperatorFinishCardExpiry TestOperatorFinishCardLink TestOperatorFinishCleanupCAS TestOperatorFinishCompletedLaunch TestOperatorFinishExpiryDispatchRace TestOperatorFinishLinkedCard TestOperatorFinishLinkedCardSchema9 TestOperatorFinishPushDispatch TestOperatorFinishPushReservation TestOperatorFinishPushStatus TestOperatorFinishReadiness TestOperatorFinishRemoteSteps TestOperatorFinishRetainedSource TestOperatorFinishRetryReady TestOperatorFinishSuccessorClaim TestOperatorFinishTerminalEvidence TestPutLinkedVerbRequest
FILE host/store/operator_finish_terminal_test.go TestCommitFinishRecord TestFailOperatorFinishPush TestNextOperatorFinishCard TestOperatorFinishAdmittedExpiry TestOperatorFinishCardExpiry TestOperatorFinishCardLink TestOperatorFinishCleanupCAS TestOperatorFinishCompletedLaunch TestOperatorFinishExpiryDispatchRace TestOperatorFinishLinkedCard TestOperatorFinishLinkedCardSchema9 TestOperatorFinishPushDispatch TestOperatorFinishPushReservation TestOperatorFinishPushStatus TestOperatorFinishReadiness TestOperatorFinishRemoteSteps TestOperatorFinishRetainedSource TestOperatorFinishRetryReady TestOperatorFinishSuccessorClaim TestOperatorFinishTerminalEvidence TestPutLinkedVerbRequest
FILE host/surfacepage/operator_test.go TestOperatorBarStartReview TestOperatorCardLinkAllowlist TestOperatorCardStatusDisconnected TestOperatorDuplicateTap TestOperatorFinishBarReview TestOperatorLinkAllowlist TestOperatorLiteralTask TestOperatorOtherVerbParity TestOperatorPanelLatest TestOperatorPanelNetwork TestOperatorReconnect TestOperatorReviewDetachedLiveness
NEGATIVE TestEpisodeFinishFabricatedS11l MISSING
SELECT cmd/ailang-worldd TestAwaitVerbConfirmationEnds|TestCLICredentialWriterSites|TestCanonicalFinishArgv|TestConfirmPageConfirmsWithAPasskeyInChrome|TestConfirmPageShowsTheFinishPromptInChrome|TestDemoPublishManifestAbsent|TestDemoSeedApprovalBudgetControl|TestDemoSeedApprovalControls|TestDemoSeedApprovalPacket|TestDemoSeedAuthenticatedCommits|TestDemoSeedCommitFailures|TestDemoSeedEndToEnd|TestDemoSeedHelpPreparation|TestDemoSeedM4bBoundaryControls|TestDemoSeedManifestReferences|TestDemoSeedPacketControls|TestDemoSeedPacketObjectControls|TestDemoSeedPreflightRefusals|TestDemoSeedProofStage|TestDemoSeedReadTestCheck|TestDemoSeedRejectsToolReportRefusals|TestDemoSeedRequiredIdentities|TestDemoSeedRosterKindMismatchRefuses|TestDemoSeedRosterPageControls|TestDemoSeedToolGuardControls|TestDemoSeedWhyNamedLinks|TestEpisodeFinishApprovalReuse|TestEpisodeFinishAttributionCommitDryRunAC5AC6|TestEpisodeFinishBytesAC8|TestEpisodeFinishChangeBaseNewestFirstParent|TestEpisodeFinishChecksAC3|TestEpisodeFinishCredentialsMismatch|TestEpisodeFinishDeclineAC7|TestEpisodeFinishDetachAfterRecord|TestEpisodeFinishDetachedPushFailedRefuses|TestEpisodeFinishDispatchAC9AC11AC12|TestEpisodeFinishFenceAC1|TestEpisodeFinishFinishedRerun|TestEpisodeFinishFixupBranchMovedRefuses|TestEpisodeFinishFixupKilledAfterCommitNotFinished|TestEpisodeFinishFixupReattach|TestEpisodeFinishFixupRound|TestEpisodeFinishHelp|TestEpisodeFinishInfersPresetFromStartRecord|TestEpisodeFinishOutcomesAC10|TestEpisodeFinishProtected|TestEpisodeFinishRecordFailureKeepsSession|TestEpisodeFinishRerunAC10|TestEpisodeFinishResumeAC13|TestEpisodeFinishResumeGuards|TestEpisodeFinishReuseTermsEach|TestEpisodeFinishRevokeFailureF10|TestEpisodeFinishRevokeRealErrorIsF10|TestEpisodeFinishStaleRoundBodyRefused|TestEpisodeFinishUnsandboxedAC4|TestEpisodeFinishValidationAC2|TestFinishConfirmOnSurfaceDispatchesTheNamedDecision|TestFinishConfirmOnSurfaceInChrome|TestFinishConfirmOnSurfaceKeepsTheCommit|TestFinishConfirmOnSurfaceOpensThePR|TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision|TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck|TestFinishConfirmOnSurfaceRefusesBeforeTheStore|TestFinishConfirmOnSurfaceRerunsAndTypedPrompt|TestFinishConfirmOnSurfaceResumeReusesTheApproval|TestFinishMarkdownCLIRefusalsLoopback|TestFinishMarkdownOrderCapAndAC5|TestFinishProductionGHArgv|TestFinishProductionGHIdentity|TestFinishPromptIsTheGolden|TestFinishRepository|TestFinishRevokeSessionIDs|TestFinishSharedScrubVectors|TestFinishVerbRequestFields|TestMarketingDocumentedServeSelectsStill|TestOperatorCommitFailed|TestOperatorCommitFailureInputRecheck|TestOperatorCommitIdentity|TestOperatorCommitReconcile|TestOperatorCommitReservationFence|TestOperatorCommitResumeReserved|TestOperatorFakePresetEligibility|TestOperatorFileAllowanceOrigin|TestOperatorFilePublicationAdmission|TestOperatorFileReadbackMetadata|TestOperatorFilesReconcile|TestOperatorFinishAuth|TestOperatorFinishAuthInstall|TestOperatorFinishBodyChecks|TestOperatorFinishCaptureBounds|TestOperatorFinishCardState|TestOperatorFinishChecks|TestOperatorFinishCleanupCredentialFreeze|TestOperatorFinishCleanupFences|TestOperatorFinishConfigReplacement|TestOperatorFinishF1|TestOperatorFinishJournalOnce|TestOperatorFinishMalformedNumstat|TestOperatorFinishManifestCapture|TestOperatorFinishNoProof|TestOperatorFinishPrep|TestOperatorFinishPrepExpiry|TestOperatorFinishProofScope|TestOperatorFinishPushChildLock|TestOperatorFinishReadReplacement|TestOperatorFinishReadiness|TestOperatorFinishReadyRoute|TestOperatorFinishResumeEvidence|TestOperatorFinishRetainedWalkthrough|TestOperatorFinishRouteWorker|TestOperatorFinishStale|TestOperatorFinishSuccessorAdmissionRefused|TestOperatorFinishTTYParity|TestOperatorFinishToolPins|TestOperatorFinishUnsandboxed|TestOperatorFinishVerbArgv|TestOperatorFinishWalkthroughInChrome|TestOperatorFinishWorktreeFence|TestOperatorFinishWorldEvidence|TestOperatorMintRecovery|TestOperatorMintRecoveryArgs|TestOperatorMintRecoveryLockedRead|TestOperatorMintTokenReadback|TestOperatorProductionDeadlines|TestOperatorRunnerFixtureProcess|TestOperatorRunnerProcessHandoff|TestOperatorStartCollisions|TestOperatorStartOnce|TestOperatorStartToPRInChrome|TestOperatorStartWalkthroughInChrome|TestOperatorWorktreeDispositionCAS|TestOperatorWorktreeWindow|TestPasskeyFixtureGeneratorRefuses|TestPasskeyPageRecordsTheFixtures|TestPollVerbRequestRechecks|TestPresetCheckMatcherUsesProfileGrammarAndTimeout|TestPresetDeclineAndNoTerminal|TestPresetDerivedCollisionsAndExistingBranch|TestPresetInitSeToolsModeAndModel|TestPresetRefusalsBeforeDaemon|TestPresetSharedGraderVectors|TestPresetStartLocalBaseAndPinnedHistory|TestPresetVerbsAndService|TestProfileInitAilangAndLifecycle|TestProfileInitGoRepo|TestProfileInitHelp|TestProfileInitPackageJSON|TestProfileInitPythonUvRepo|TestProfileInitQuickstartLineMatchesTheCLI|TestProfileInitRefusals|TestProfileInitShapesMatchTheMeasuredProfiles|TestProfileInitWritesNothingWhenACommandIsNotInItsToolchain|TestProfileInitWritesOnceExclusively|TestPutFinishVerbRequestRefusals|TestQuickstartAttendedStepsBoxMatchesSection9|TestQuickstartRunnerMintRecovery|TestQuickstartSection10FlagsMatchTheCLI|TestQuickstartSection11FlagsMatchTheCLI|TestQuickstartSection18CardMatchesThePage|TestQuickstartSection18FlagsMatchTheCLI|TestQuickstartSection19MatchesTheBar|TestQuickstartSection20MatchesTheFinishFlag|TestQuickstartSection22RunsVerbatim|TestQuickstartSection9FlagsMatchTheCLI|TestQuickstartServiceSectionMatchesTheCLIHelp|TestReadBackFinishDecision|TestRunnerPathRefusalClasses|TestServeExamplesDirDefault|TestServeExecFlagsReachTheDaemonConfig|TestServeRunCapsFlags|TestSessionMintGrantsExpireWithTheSession|TestSessionRevokeByEpisode|TestSessionRootBudgets|TestSurfaceCardLinks|TestSurfaceIndexFetchReports|TestSurfaceIndexFlagRefusals|TestSurfaceIndexHelp|TestSurfaceIndexLoadRig|TestSurfaceIndexRigBounds|TestSurfaceIndexRigFlagRefusals|TestSurfaceIndexValidate|TestVerbBarEpisodeReportInChrome|TestVerbBarWhyInChrome|TestVerbRouteWhyIsTheCLIs|TestWhyBarAdmissionIsTheCLIs|TestWhyCharacterisedPaths|TestWriteFileAtomic
CHROME cmd/ailang-worldd TestConfirmPageConfirmsWithAPasskeyInChrome|TestConfirmPageShowsTheFinishPromptInChrome|TestFinishConfirmOnSurfaceInChrome|TestOperatorFinishWalkthroughInChrome|TestOperatorStartToPRInChrome|TestOperatorStartWalkthroughInChrome|TestVerbBarEpisodeReportInChrome|TestVerbBarWhyInChrome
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
NEGATIVE TestEpisodeFinishFabricatedS11l MISSING
ALL_DONE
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
cmd/ailang-worldd TestOperatorFinishCardState
cmd/ailang-worldd TestOperatorFinishChecks
cmd/ailang-worldd TestOperatorFinishCleanupCredentialFreeze
cmd/ailang-worldd TestOperatorFinishCleanupFences
cmd/ailang-worldd TestOperatorFinishConfigReplacement
cmd/ailang-worldd TestOperatorFinishF1
cmd/ailang-worldd TestOperatorFinishJournalOnce
cmd/ailang-worldd TestOperatorFinishMalformedNumstat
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
cmd/ailang-worldd TestOperatorFinishRetainedWalkthrough
cmd/ailang-worldd TestOperatorFinishRouteWorker
cmd/ailang-worldd TestOperatorFinishStale
cmd/ailang-worldd TestOperatorFinishSuccessorAdmissionRefused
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
cmd/ailang-worldd TestOperatorRunnerFixtureProcess
cmd/ailang-worldd TestOperatorRunnerProcessHandoff
cmd/ailang-worldd TestOperatorStartCollisions
cmd/ailang-worldd TestOperatorStartOnce
cmd/ailang-worldd TestOperatorStartToPRInChrome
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
host/appmanifest TestAllShippedExamplesAreValid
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
host/daemon TestSeToolsSurfaceTaggedInLog
host/daemon TestSeToolsWorkspaceExecWithoutProfileRefuses
host/daemon TestSurfaceAppRoutes
host/daemon TestSurfaceBlobSecurityAndMediaContract
host/daemon TestSurfaceEpisodeBlobServesOnlyVerifiedCommittedOutputs
host/daemon TestSurfaceFollowChrome
host/daemon TestSurfaceFontRoute
host/daemon TestSurfaceLiveChrome
host/daemon TestSurfaceModelLiveCursor
host/daemon TestSurfacePage
host/daemon TestSurfaceScriptRoute
host/daemon TestSurfaceSecurityHeaders
host/daemon TestSurfaceVerbOutcomes
host/daemon TestWorkbenchLiveChromeDrill
host/daemon TestWorkbenchLiveQuickstartControl
host/daemon TestWorkbenchPacketEvidenceOnlyThroughRowOneOhFive
host/daemon TestWorkbenchPacketRefusals
host/daemon TestWorkbenchPacketValidated
host/daemon TestWorkspaceExecEpisodeSelectsItsProfile
host/store TestCommitFinishRecord
host/store TestFailOperatorFinishPush
host/store TestNextOperatorFinishCard
host/store TestNoNewDeadlineFreeStoreReads
host/store TestOperatorActionLifecycleLaw
host/store TestOperatorDerivationLaws
host/store TestOperatorFinishAdmittedExpiry
host/store TestOperatorFinishCardExpiry
host/store TestOperatorFinishCardLink
host/store TestOperatorFinishCleanupCAS
host/store TestOperatorFinishCompletedLaunch
host/store TestOperatorFinishExpiryDispatchRace
host/store TestOperatorFinishLinkedCard
host/store TestOperatorFinishLinkedCardSchema9
host/store TestOperatorFinishPushDispatch
host/store TestOperatorFinishPushReservation
host/store TestOperatorFinishPushStatus
host/store TestOperatorFinishReadiness
host/store TestOperatorFinishRemoteSteps
host/store TestOperatorFinishRetainedSource
host/store TestOperatorFinishRetryReady
host/store TestOperatorFinishSuccessorClaim
host/store TestOperatorFinishTerminalEvidence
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
host/surfacepage TestOperatorBarStartReview
host/surfacepage TestOperatorCardLinkAllowlist
host/surfacepage TestOperatorCardStatusDisconnected
host/surfacepage TestOperatorDuplicateTap
host/surfacepage TestOperatorFinishBarReview
host/surfacepage TestOperatorLinkAllowlist
host/surfacepage TestOperatorLiteralTask
host/surfacepage TestOperatorOtherVerbParity
host/surfacepage TestOperatorPanelLatest
host/surfacepage TestOperatorPanelNetwork
host/surfacepage TestOperatorReconnect
host/surfacepage TestOperatorReviewDetachedLiveness
host/surfacepage TestPreviewScriptMatchesEmbeddedBundle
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

````text r2-node-ledger
MUTATION_RUN /Users/voightkampff/.ailang/state/world-iter470/plan-scratch/rt-named-M3-local.yh9vqnfd
MUTANT_PARSER_CONTROL fired named=KILLED sibling=INSTRUMENT-FAILURE live=SURVIVED
m3-legacy-current-guard-live SURVIVED TestOperatorReviewDetachedLiveness/detached-and-superseded
j-app-live-noconnected KILLED TestOperatorReviewDetachedLiveness/closed-current-after-post
m4-current-alone-live SURVIVED TestOperatorReviewDetachedLiveness/detached-and-superseded
m4-live-double KILLED TestOperatorReviewDetachedLiveness/detached-and-superseded
ALL_DONE
````

````text r2-listener-free-diagnostic
PATH_LENGTH TMPDIR=60 state=58 cache=58
=== RUN   TestRound2SeededFinishMuxProbe
=== RUN   TestRound2SeededFinishMuxProbe/lost-reply-reconnect
--- PASS: TestRound2SeededFinishMuxProbe (6.48s)
    --- PASS: TestRound2SeededFinishMuxProbe/lost-reply-reconnect (6.48s)
PASS
ok  	github.com/sunholo-data/ailang-world/cmd/ailang-worldd	6.898s
PATH_LENGTH TMPDIR=60 state=58 cache=58
=== RUN   TestRound2SeededFinishMuxProbe
=== RUN   TestRound2SeededFinishMuxProbe/lost-reply-reconnect
    operator_start_finish_chrome_test.go:198: finish turn: store: operator action conflicts with existing work, want <nil>
--- FAIL: TestRound2SeededFinishMuxProbe (6.09s)
    --- FAIL: TestRound2SeededFinishMuxProbe/lost-reply-reconnect (6.09s)
FAIL
FAIL	github.com/sunholo-data/ailang-world/cmd/ailang-worldd	6.592s
FAIL
````

The diagnostic used a scratch export and the real daemon handler with an in-memory HTTP transport and the repository test signer. It exercised the preseeded writer handoff, the exact emitted check outcome, reconnect through the same request ID, a real signed V3 decision, bare push, exact PR, cleanup, and stable status/refs/files on terminal replay. The exact read-back mutation fails at the planned signature in that diagnostic. The Chrome, passkey and real-listener readings remain **PENDING-OUTSIDE**, independent of this diagnostic.

| M | ID | Root / subtest | Disposition |
|---|---|---|---|
| M1 | `own-steps-cap` | `TestOperatorFinishRetainedSource/step-cap-33` | EQUIVALENT-PROVEN |
| M1 | `own-tree-fields-lt2` | `TestOperatorFinishMalformedNumstat/two-fields` | KILLED |
| M1 | `own-liveRunner-gen-only` | `TestOperatorRunnerProcessHandoff/after-kill/same-generation-other-nonce` | KILLED |
| M1 | `own-claim-stale-window` | `TestOperatorRunnerProcessHandoff/after-kill/stale-claim-window` | KILLED |
| M1 | `m1-private-store-must-die` | `TestOperatorRunnerProcessHandoff/wrong-private-store` | KILLED |
| M1 | `m1-private-home-must-die` | `TestOperatorRunnerProcessHandoff/wrong-private-home` | KILLED |
| M1 | `m1-manifest-store-must-die` | `TestOperatorRunnerProcessHandoff/wrong-manifest-store` | KILLED |
| M1 | `m1-must-live` | `TestOperatorRunnerProcessHandoff/after-exit` | SURVIVED |
| M1 | `own-steps-cap-writer-only` | `TestOperatorFinishRetainedSource/step-cap-33` | SURVIVED |
| M1 | `own-steps-cap-double` | `TestOperatorFinishRetainedSource/step-cap-33` | KILLED |
| M2 | `m3-exact-pr-link` | `TestOperatorStartToPRInChrome/lost-reply-reconnect` | PENDING-OUTSIDE |
| M2 | `m3-lost-pr-readback` | `TestOperatorStartToPRInChrome/lost-reply-reconnect` | PENDING-OUTSIDE |
| M2 | `m3-must-live` | `TestOperatorStartToPRInChrome/lost-reply-reconnect` | PENDING-OUTSIDE |
| M3 | `j-daemon-outcome-guard` | `TestOperatorFinishWalkthroughInChrome/decided-unread` | PENDING-OUTSIDE |
| M3 | `m3-legacy-current-guard-live` | `TestOperatorReviewDetachedLiveness/detached-and-superseded` | SURVIVED |
| M3 | `j-app-live-noconnected` | `TestOperatorReviewDetachedLiveness/closed-current-after-post` | KILLED |
| M3 | `m4-current-alone-live` | `TestOperatorReviewDetachedLiveness/detached-and-superseded` | SURVIVED |
| M3 | `m4-live-double` | `TestOperatorReviewDetachedLiveness/detached-and-superseded` | KILLED |
| M2 | `m2-home-first-must-die` | `TestOperatorStartToPRInChrome/lost-reply-reconnect` | PENDING-OUTSIDE |

````text pending-outside-selectors
m3-exact-pr-link PENDING-OUTSIDE WORLD_CHROME="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" WORLD_REQUIRE_PASSKEY_BROWSER=1 go test -count=1 -timeout 12m -run '^TestOperatorStartToPRInChrome$/^lost-reply-reconnect$' -v ./cmd/ailang-worldd/
m3-lost-pr-readback PENDING-OUTSIDE WORLD_CHROME="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" WORLD_REQUIRE_PASSKEY_BROWSER=1 go test -count=1 -timeout 12m -run '^TestOperatorStartToPRInChrome$/^lost-reply-reconnect$' -v ./cmd/ailang-worldd/
m3-must-live PENDING-OUTSIDE WORLD_CHROME="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" WORLD_REQUIRE_PASSKEY_BROWSER=1 go test -count=1 -timeout 12m -run '^TestOperatorStartToPRInChrome$/^lost-reply-reconnect$' -v ./cmd/ailang-worldd/
j-daemon-outcome-guard PENDING-OUTSIDE WORLD_CHROME="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" WORLD_REQUIRE_PASSKEY_BROWSER=1 go test -count=1 -timeout 12m -run '^TestOperatorFinishWalkthroughInChrome$/^decided-unread$' -v ./cmd/ailang-worldd/
m2-home-first-must-die PENDING-OUTSIDE WORLD_CHROME="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" WORLD_REQUIRE_PASSKEY_BROWSER=1 go test -count=1 -timeout 12m -run '^TestOperatorStartToPRInChrome$/^lost-reply-reconnect$' -v ./cmd/ailang-worldd/
````

````text base-edit-reproduction
MUTATION_RUN /Users/voightkampff/.ailang/state/world-iter470/plan-scratch/rt-named-M1-local.gtqinwt3
MUTANT_PARSER_CONTROL fired named=KILLED sibling=INSTRUMENT-FAILURE live=SURVIVED
own-steps-cap SURVIVED TestOperatorFinishRetainedSource
own-tree-fields-lt2 SURVIVED TestOperatorFinishMalformedNumstat
own-liveRunner-gen-only SURVIVED TestOperatorRunnerProcessHandoff/after-kill
own-claim-stale-window SURVIVED TestOperatorRunnerProcessHandoff/after-kill
ALL_DONE
````

````text pending-outside-compile-only
m3-exact-pr-link PENDING-OUTSIDE compile_rc=0 logs=/Users/voightkampff/.ailang/state/world-iter470/plan-scratch/rt-pending-compile.hhd66604
m3-lost-pr-readback PENDING-OUTSIDE compile_rc=0 logs=/Users/voightkampff/.ailang/state/world-iter470/plan-scratch/rt-pending-compile.hhd66604
m3-must-live PENDING-OUTSIDE compile_rc=0 logs=/Users/voightkampff/.ailang/state/world-iter470/plan-scratch/rt-pending-compile.hhd66604
m2-home-first-must-die PENDING-OUTSIDE compile_rc=0 logs=/Users/voightkampff/.ailang/state/world-iter470/plan-scratch/rt-pending-compile.hhd66604
j-daemon-outcome-guard PENDING-OUTSIDE compile_rc=0 logs=/Users/voightkampff/.ailang/state/world-iter470/plan-scratch/rt-pending-compile.hhd66604
ALL_DONE
````

````text ledger-summary
EQUIVALENT-PROVEN 1
KILLED 9
PENDING-OUTSIDE 5
SURVIVED 4
````

Round-2 dispositions are recorded in `/Users/voightkampff/.ailang/state/world-iter470/plan-scratch/mutants.r2.ledger`. The mutable run ledger used by the outside tool remains `mutants.ledger`. The rehearsal attempts are kept in `mutants.attempts.ledger`. The first private-HOME mutant trial did fail at its named row, but the instrument expected uppercase HOME and refused to call it a kill. The final selector requires the actual lowercase failure line. Chrome rows retain **PENDING-OUTSIDE** status even with compiled edits. Attempting them here is **UNINFORMATIVE UNDER SANDBOX**.

The judge ledger recorded SURVIVED for both `m4-live-double` and `m3-legacy-current-guard-live` on its single-edit replays. The report does not preserve the exact replacement byte strings. The round-1 planned double listed two consecutive edits to the same line, starting from `current() && el.isConnected`, passing through `current()`, and ending at `true`. Round 2 directly replaces the original with `true` in one uniquely matched edit. The rerun checks JS syntax and Go test compilation, and confirms the pristine row and both single-clause controls. With `false,false` at `host/surfacepage/operator_test.go:215–222`, either clause in `host/surfacepage/app/app.js:4359–4360` blocks `operatorRequestControl.submit` at :1980. Disabling both admits a write and POST, which fails the exact assertion. For `closed-current-after-post` (operator_test.go:226–265), dropping only `isConnected` admits the late reply after close and fails on the draft/navigation assertion. The two measured SURVIVED single-clause cases remain controls. `j-live-connected-only` carries to §8.

The mutation instrument checks one exact replacement and changed bytes per edit, compiles through `go test -run '^$'`, additionally Node syntax-checks touched JS, and runs an unmutated exact selector before replay. A noncompiling, nonapplied or off-row failure is `INSTRUMENT-FAILURE`. A first assertion earlier in the same row is a kill only when it demonstrates the named comparison, as recorded with its signature. An instrument defect or unrelated browser startup/load failure goes back to the planner.

````bash pending-outside-commands
S="$HOME/.ailang/state/world-iter470/plan-scratch"
export WORLD_CHROME="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
export WORLD_REQUIRE_PASSKEY_BROWSER=1
# Normal paired + mutation gates.
/bin/bash "$S/outside.sh" "$S/st-M2" M2 chrome || exit
/bin/bash "$S/outside.sh" "$S/st-M3" M3 chrome || exit
# Isolated reproductions of the same edits, if investigating a failed gate.
/bin/bash "$S/named-mutants.sh" "$S/st-M2" M2 outside m3-exact-pr-link m3-lost-pr-readback m3-must-live m2-home-first-must-die || exit
/bin/bash "$S/named-mutants.sh" "$S/st-M3" M3 outside j-daemon-outcome-guard
````

## 6. Files, guards and gate scripts

The grep-based caller census passed for all three stages. The Go formatting ledger records the input count separately from the empty list of format violations.

````text portable-instrument-results
M1 SUBPROCESS_AND_CONTEXT_ROOTS_IDENTICAL 90, ISOLATED_RUN_SITES base=4 stage=4, VIEW_PR_DEFINITIONS 1, CALLER_CENSUS_OK
M2 SUBPROCESS_AND_CONTEXT_ROOTS_IDENTICAL 90, ISOLATED_RUN_SITES base=4 stage=4, VIEW_PR_DEFINITIONS 1, CALLER_CENSUS_OK
M3 SUBPROCESS_AND_CONTEXT_ROOTS_IDENTICAL 90, ISOLATED_RUN_SITES base=4 stage=4, VIEW_PR_DEFINITIONS 1, CALLER_CENSUS_OK
M2 GOFMT_INPUT_COUNT 6
M3 GOFMT_INPUT_COUNT 8
GOFMT_INPUT_COUNT 1
FORMATTED rc=0 inputs=       1 bad=       0
GOFMT_INPUT_COUNT 1
sample.go
UNFORMATTED rc=1 bad=sample.go
GOFMT_INPUT_COUNT 1
INSTRUMENT FAILURE: missing Go file missing.go
MISSING_GO_FILE rc=2
````

The controller's M1 outside focused log from the round-1 tools reports rc 0 for base repro, both TMPDIR shapes, focused tests, networked guards and named mutants. Its aggregate rc 1 comes from the missing rg caller check. The stage/base race minima are +7.114 s for historical S11k and −1.240 s for M1. Round 2 measured caller census rc 0 and the portable format controls separately. The revised focused driver is listed in §4.

````text guards-M1
GATE_LOGS /Users/voightkampff/.ailang/state/world-iter470/plan-scratch/rt-gates.M1.local.4cuVsA
GATE census rc=0
GATE gofmt rc=0
GATE compile rc=0
GATE vet-native rc=0
GATE vet-linux rc=0
GATE focused rc=0
GATE guards rc=1
FAILSET_CONTROL host/store TestParserPositive
GO_LEG derivation go test -count=1 -timeout 20m -v -run \^TestOperatorDerivationLaws\$ ./host/store/ load= 4:42  3 users, load averages: 31.78 20.67 13.25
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
GATE_RESULT 1
ALL_DONE
````

````text commit-guards-M1
broker-named rc=77
broker-plain rc=77
context-root.raw rc=0
context-root rc=0
derivation.raw rc=0
derivation rc=0
lawratchet-plain.raw rc=0
lawratchet-plain rc=0
lifecycle.raw rc=0
lifecycle rc=0
parser-control rc=0
semantic-arms rc=0
semantic-share rc=0
verify-ail rc=0
verifygate-plain rc=77
````

````text guards-M2
GATE_LOGS /Users/voightkampff/.ailang/state/world-iter470/plan-scratch/rt-gates.M2.local.kCL9gl
GATE census rc=0
GATE gofmt rc=0
GATE compile rc=0
GATE vet-native rc=0
GATE vet-linux rc=0
GATE focused rc=0
GATE guards rc=1
FAILSET_CONTROL host/store TestParserPositive
GO_LEG derivation go test -count=1 -timeout 20m -v -run \^TestOperatorDerivationLaws\$ ./host/store/ load= 5:31  3 users, load averages: 14.37 10.35 10.64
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
GATE_RESULT 1
ALL_DONE
````

````text commit-guards-M2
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

````text guards-M3
GATE_LOGS /Users/voightkampff/.ailang/state/world-iter470/plan-scratch/rt-gates.M3.local.Q4Kub7
GATE census rc=0
GATE gofmt rc=0
GATE compile rc=0
GATE vet-native rc=0
GATE vet-linux rc=0
GATE focused rc=0
GATE guards rc=1
FAILSET_CONTROL host/store TestParserPositive
GO_LEG derivation go test -count=1 -timeout 20m -v -run \^TestOperatorDerivationLaws\$ ./host/store/ load= 5:34  3 users, load averages: 14.37 11.82 11.17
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
GATE_RESULT 1
ALL_DONE
````

````text commit-guards-M3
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
84bbd3cb6eee58d1d513d00557c0546b2ea59a8f
84bbd3cb6eee58d1d513d00557c0546b2ea59a8f
sprint/world-iter470-row243-v4s11l
 design_docs/verification/world-iter469/readings.md |   51 +
 design_docs/world-mission-dashboard.md             |   22 +-
 design_docs/world-mission-index.md                 |    9 +-
 design_docs/world-mission-log-archive.md           | 1268 +++++++++++++++++++
 design_docs/world-mission-log.md                   | 1335 +-------------------
 design_docs/world-mission-status-archive.md        |    2 +
 design_docs/world-mission.md                       |    6 +-
 7 files changed, 1406 insertions(+), 1287 deletions(-)
ab638a0e record: iteration 469 — row 243 V4 sprint 11k LANDED (PR #788, merge fadbff8e), round 1, outcome A as cut, test only (production diff empty): judge-468's thirteen surviving mutants die at named -run-selectable rows, last-kind and local-phase equivalent by killed doubles (M1, 343); two real runner processes share credentials and the episode lock — the second excluded while the first lives, taking over after exit or SIGKILL with a new nonce and generation over one commit (M2, 724). M3 (start-to-PR Chrome) and M4 cut to S11l: lost-reply-reconnect red 3/3 at stage, base 3/3 green. Codex planner and executor, outside legs (round trip diff -r rc 0, stem check 20/20, M1 and M2 focused GATE_RESULT 0, M4-stage whole fail sets within base), Agent sonnet judge PASS 87, 0 blocking, judged at candidates tree-equal to the commits. PR CI and merge CI 3/3 at attempt 1. Next: S11l.
62:### 2.2 Lifecycle and configuration
76:### 3.1 Persistence, claim and proof
87:### 3.2 States and restart
103:### 3.3 Side-effect identities and replay rules
130:### 4.2 Start, one headless Sol
140:### 4.3 Finish and F1
244:### 5.4 Finish, F1 and remote reconciliation
host/store/writer_lock.go:154:func canonicalDBPath(path string) (string, error) {
cmd/ailang-worldd/operator_runner_process_test.go:59:		t.Fatal("runner fixture did not receive its private store and HOME")
host/store/operator_cas.go:145:		runner.Generation, runner.Nonce, now-10, now, row.Kind).Scan(&current); err != nil {
cmd/ailang-worldd/operator_finish_card.go:142:	if err != nil || live.Owner != h.Owner {
cmd/ailang-worldd/operator_finish_tree.go:212:			if len(fields) != 3 {
cmd/ailang-worldd/operator_finish_tree.go:215:			names = append(names, fields[2])
host/store/operator_finish_successor.go:103:	if len(steps) == 0 || len(steps) > 32 {
38:		AND (SELECT count(*) FROM operator_action_steps WHERE action_id = ? AND kind <> 'operation') < 32
````

````text bash-3.2-rehearsal
GNU bash, version 3.2.57(1)-release (arm64-apple-darwin25)
accept.sh 0
apply-extracted.sh 0
apply.sh 0
base-probes.sh 0
bash-rehearse.sh 0
callers.sh 0
commit-M1.sh 0
commit-M2.sh 0
commit-M3.sh 0
commit-guards.sh 0
env.sh 0
gates.sh 0
measure.sh 0
named-mutants.sh 0
numstat.sh 0
outside.sh 0
race-cmd.sh 0
selector-check.sh 0
selectors.sh 0
snapshot.sh 0
store-race.sh 0
tmpdir-pair.sh 0
````

````text runtime-script-results
probe-r2.rc 0
probe-r2-readback.rc 1
named-M3-r2.rc 0
pending-compile-r2.rc 0
compile-M3-r2.rc 0
gates-M2-r2.rc 1
gates-M3-r2.rc 1
stem-check.rc 0
ci-skip.rc 0
build-all-r2.rc 0
style-controls-r2.rc 0
rehearse-outside-M1-focused-r2.rc 0
rehearse-outside-M1-whole-r2.rc 0
rehearse-outside-M1-chrome-r2.rc 0
rehearse-outside-M2-focused-r2.rc 0
rehearse-outside-M2-whole-r2.rc 0
rehearse-outside-M2-chrome-r2.rc 0
rehearse-outside-M3-focused-r2.rc 0
rehearse-outside-M3-whole-r2.rc 0
rehearse-outside-M3-chrome-r2.rc 0
````

Guard rc 77 means **UNINFORMATIVE UNDER SANDBOX** and remains red in the local aggregate. Outside focused invokes the full guard set. The known listener-dependent guards use these exact commands under the pinned environment and bounded timeout.

````bash pending-guard-commands
go test -count=1 -timeout 20m ./host/verifygate/
go test -count=1 -timeout 20m ./host/broker/
go test -count=1 -timeout 20m -v -run '^TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential$' ./host/broker/
go test -count=1 -timeout 45m ./cmd/ailang-worldd/
go test -count=1 -timeout 45m ./host/daemon/
go test -count=1 -race -timeout 45m ./host/daemon/
# Source env.sh first for the existing row-271 selector.
go test -count=1 -race -skip "$CMD_SKIP" -timeout 45m ./cmd/ailang-worldd/
````

````bash env.sh
STATE="/Users/voightkampff/.ailang/state/world-iter470"
S="$STATE/plan-scratch"
B=84bbd3cb6eee58d1d513d00557c0546b2ea59a8f
WORKTREE=/Users/voightkampff/.ailang-slots/ailang-world/world/exec-1
BASE_FAILSETS="$STATE/base"
export STATE BASE_FAILSETS
export AILANG_BIN="$HOME/.pinned-ailang/v0.64.1/ailang" WORLD_PKG_AILANG_BIN="$HOME/.pinned-ailang/v0.64.1/ailang" WORLD_REQUIRE_SSH_KEYGEN=1
export WORLD_EXEC_NODE=/opt/homebrew/bin/node WORLD_TOOL_AILANG_BIN="$HOME/.pinned-ailang-tools/v0.64.1/ailang"
export GOCACHE="/Users/voightkampff/.cache/ailang-mission-go" GOPROXY=off GIT_OPTIONAL_LOCKS=0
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
case "$M:$mode" in M1:fast|M1:outside|M2:fast|M2:outside|M3:fast|M3:outside|M1:browser|M2:browser|M3:browser) ;; *) exit 2;; esac
L=$(mktemp -d "${EXEC_LOG_ROOT:-$S}/accept.$M.$mode.XXXXXX") || exit 2
echo "ACCEPT_LOGS $L"
python3 "$TOOL_HOME/failset.py" --control || exit 2
python3 "$TOOL_HOME/stem-inventory.py" "$T" "$TOOL_HOME/changed-$M" > "$L/inventory" || exit 2
grep -Fx 'NEGATIVE TestEpisodeFinishFabricatedS11l MISSING' "$L/inventory" || exit 2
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
    safe="${safe%\)\$}|TestOperatorRunnerProcessHandoff)\$"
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
  browser)
    if [ "${PLAN_REHEARSE:-0}" = 1 ]; then
      echo "UNINFORMATIVE UNDER SANDBOX: /bin/bash $TOOL_HOME/accept.sh $T $M browser"
      echo ALL_DONE
      exit 0
    fi
    export WORLD_CHROME="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
    export WORLD_REQUIRE_PASSKEY_BROWSER=1
    while read -r label package names; do
      [ "$label" = CHROME ] || continue
      leg "$package" "^($names)\$" "${package##*/}-chrome"
      if grep -Eq '^[[:space:]]*--- SKIP:|SKIP COUNTED' "$L/${package##*/}-chrome.raw"; then
        echo "INSTRUMENT FAILURE: Chrome selector skipped"
        bad=1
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
    changed="$TOOL_HOME/changed-$M"
    match=0
    grep -E '\.go$' "$changed" > "$L/gofmt.inputs" || match=$?
    case "$match" in
      0) ;;
      1) echo "gofmt: no changed Go files"; : > "$L/gofmt.files"; exit 0;;
      *) echo "INSTRUMENT FAILURE: cannot read $changed"; exit 2;;
    esac
    if [ ! -s "$L/gofmt.inputs" ]; then
      echo "INSTRUMENT FAILURE: changed Go files but gofmt input list is empty"
      exit 2
    fi
    printf 'GOFMT_INPUT_COUNT %s\n' "$(grep -c . "$L/gofmt.inputs")"
    while IFS= read -r file; do
      test -f "$file" || { echo "INSTRUMENT FAILURE: missing Go file $file" >&2; exit 2; }
      gofmt -l "$file" || exit 2
    done < "$L/gofmt.inputs" > "$L/gofmt.files"
    test ! -s "$L/gofmt.files" || { cat "$L/gofmt.files"; exit 1; }
  )
}
leg census /bin/bash "$TOOL_HOME/callers.sh" "$S/rt-base" "$T" "$M"
leg gofmt style
set -- ./cmd/ailang-worldd/ ./host/store/
if [ "$M" = M3 ]; then set -- "$@" ./host/surfacepage/; fi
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
PLAN1=design_docs/planned/w-world-address-bar-verbs-v4s11l-sprint-plan.md
PLAN2=design_docs/planned/sprint_w-world-address-bar-verbs-v4s11l.json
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
# BASE_TREE STAGE_TREE M1. S11l (iteration 470). Production (non-test Go) caller census, base vs stage, with a firing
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
base_definitions=$(grep -Ec '^func \(p \*productionFinishDispatch\) ViewPR\(' "$B/cmd/ailang-worldd/episode_finish_dispatch.go")
definitions=$(grep -Ec '^func \(p \*productionFinishDispatch\) ViewPR\(' "$H/cmd/ailang-worldd/episode_finish_dispatch.go")
[ "$base_definitions" = 1 ] || fail=1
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
case "$M:$mode" in M[1-3]:focused|M[1-3]:whole|M[1-3]:chrome) ;; *) exit 2;; esac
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
run_mutants() {
  local kind=$1 ids
  ids=$(python3 - "$TOOL_HOME/mutants.json" "$M" "$kind" <<'PYTHON'
import json
from pathlib import Path
import sys
for row in json.loads(Path(sys.argv[1]).read_text()):
    if row["stage"] == sys.argv[2] and row["chrome"] == (sys.argv[3] == "chrome"):
        print(row["id"])
PYTHON
  ) || return
  if [ -n "$ids" ]; then
    # The spec emits one whitespace-free ID per line.
    /bin/bash "$TOOL_HOME/named-mutants.sh" "$T" "$M" outside $ids
  elif [ "$M:$kind" = M2:chrome ] || [ "$M:$kind" = M3:chrome ]; then
    echo "INSTRUMENT FAILURE: missing named Chrome mutants for $M"
    return 2
  fi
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
    *repro) sed 's/^/BASE_REPRO /' "$L/$tag.out";;
    chrome-*|*mutants|*race*) cat "$L/$tag.out";;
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
    awk '/^(ok|FAIL)[[:space:]]+github.com/{s=$NF+0} END{print "WHOLE_RACE_SECONDS",s,"CI_CAP",900}' "$L/$tag.raw"
    ;;
  esac
  return "$result"
}
chrome_pair() {
  local p=$1 base=$2 stage=$3 n side tree sel tag bp=0 sp=0 witnesses=0 require_start=0 require_decided=0 invalid=0
  case "$stage" in *TestOperatorStartToPRInChrome*) require_start=1;; esac
  case "$M:$p" in M3:cmd/ailang-worldd) require_decided=1;; esac
  for n in 1 2 3; do
    for side in base stage; do
      tree="$L/base"; sel="$base"
      if [ "$side" = stage ]; then tree="$T"; sel="$stage"; fi
      tag="chrome-${p##*/}-$n-$side"
      if measure_go "$tree" "$L" "$tag" "$p" 1250 -timeout 20m -v -run "$sel" &&
         all_pass "$L" "$tag" && ! grep -Eq '^[[:space:]]*--- SKIP:|SKIP COUNTED' "$L/$tag.raw"; then
        if [ "$side" = base ]; then bp=$((bp+1)); else sp=$((sp+1)); fi
      else
        if [ ! -r "$L/$tag.parser" ] || grep -Eq 'INSTRUMENT FAILURE|UNINFORMATIVE' "$L/$tag.parser"; then invalid=1; fi
      fi
      if grep -Eq '^[[:space:]]*--- SKIP:|SKIP COUNTED' "$L/$tag.raw"; then
        echo "INSTRUMENT FAILURE: skipped Chrome row $tag"
        invalid=1
      fi
      if [ "$side" = stage ] &&
         { [ "$require_start" = 0 ] || grep -Eq -- '--- PASS: TestOperatorStartToPRInChrome/lost-reply-reconnect ' "$L/$tag.raw"; } &&
         { [ "$require_decided" = 0 ] || grep -Eq -- '--- PASS: TestOperatorFinishWalkthroughInChrome/decided-unread ' "$L/$tag.raw"; }; then
        witnesses=$((witnesses+1))
      fi
      grep -E '^[[:space:]]*--- (PASS|FAIL|SKIP):|^ok[[:space:]]' "$L/$tag.raw" || true
    done
  done
  printf 'CHROME_PAIRED %s base=%s/3 stage=%s/3 required-stage-witnesses=%s/3\n' "$p" "$bp" "$sp" "$witnesses"
  [ "$invalid" = 0 ] || return 2
  [ "$bp" -ge 1 ] && [ "$sp" -ge "$bp" ] && [ "$witnesses" = 3 ]
}
case "$mode" in
  focused)
    if [ "$M" = M1 ]; then
      leg judge-base-repro /bin/bash "$TOOL_HOME/base-probes.sh"
      leg prior-cmd-race /bin/bash "$TOOL_HOME/race-cmd.sh" "$S/rt-base" "$M" history
      leg tmpdir-pair /bin/bash "$TOOL_HOME/tmpdir-pair.sh" "$T" both
    fi
    leg gates /bin/bash "$TOOL_HOME/gates.sh" "$T" "$M" outside
    leg cmd-race /bin/bash "$TOOL_HOME/race-cmd.sh" "$T" "$M" budget
    leg named-mutants run_mutants non-chrome
    if [ "$M" = M3 ]; then
      leg surfacepage-race /bin/bash "$TOOL_HOME/store-race.sh" "$T" surfacepage
    fi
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
    export WORLD_CHROME="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
    export WORLD_REQUIRE_PASSKEY_BROWSER=1
    if [ ! -x "$WORLD_CHROME" ]; then
      echo "INSTRUMENT FAILURE: Chrome pathname unavailable"
      bad=1
    else
      mkdir "$L/base" || exit 2
      git -C "$WORKTREE" archive "$B" | tar -xf - -C "$L/base" || exit 2
      python3 "$TOOL_HOME/stem-inventory.py" "$T" "$TOOL_HOME/changed-$M" > "$L/chrome-inventory" || exit 2
      paired=0
      while read -r label package names; do
        [ "$label" = CHROME ] || continue
        base=$(printf '%s\n' "$names" | tr '|' '\n' | awk '!/^TestOperatorStartToPRInChrome$/' | paste -sd'|' -)
        [ -n "$base" ] || continue
        paired=$((paired+1))
        leg "chrome-${package##*/}" chrome_pair "$package" "^($base)\$" "^($names)\$"
      done < "$L/chrome-inventory"
      if [ "$paired" = 0 ] || { [ "$M" != M1 ] &&
           ! grep -Eq '^CHROME cmd/ailang-worldd .*TestOperatorStartToPRInChrome' "$L/chrome-inventory"; }; then
        echo "INSTRUMENT FAILURE: missing Chrome inventory for $M"
        bad=1
      fi
      leg chrome-mutants run_mutants chrome
    fi
    ;;
esac
if [ "$mode" = whole ]; then skips || bad=1; fi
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
case "$M:$mode" in M1:outside|M1:local|M2:outside|M2:local|M3:outside|M3:local) ;; *) exit 2;; esac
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
# TREE M [budget|history|local|history-local]. Three base/stage pairs. Local rows bind no listener.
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
  history) baseline="$S/rt-pre-s11k"; regex='^(TestOperatorFinishRouteWorker|TestOperatorFinishRetainedWalkthrough|TestOperatorFinishMalformedNumstat|TestOperatorRunnerProcessHandoff)$';;
  history-local) baseline="$S/rt-pre-s11k"; regex='^(TestOperatorFinishWorktreeFence|TestOperatorFinishMalformedNumstat|TestOperatorRunnerProcessHandoff)$';;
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
    grep -E '^[[:space:]]*--- PASS: |^ok[[:space:]]' "$L/$tag.raw"
    awk '/^ok[[:space:]]/{sub(/s$/,"",$3);print $3}' "$L/$tag.raw" > "$L/$tag.seconds"
  done
  if [ -s "$L/$n-base.seconds" ] && [ -s "$L/$n-stage.seconds" ]; then
    awk 'NR==1 { b=$1; next } { printf "%.3f\n",$1-b }' "$L/$n-base.seconds" "$L/$n-stage.seconds" >> "$L/deltas"
    printf 'RACE_PAIR %s base=%s stage=%s delta=%s\n' "$n" "$(cat "$L/$n-base.seconds")" "$(cat "$L/$n-stage.seconds")" "$(tail -1 "$L/deltas")"
  fi
done
if [ "$bad" = 0 ] && [ "$(wc -l < "$L/deltas" | tr -d ' ')" = 3 ]; then
  awk -v mode="$mode" 'NR==1 || $1<m{m=$1} END{printf "RACE_MIN_DELTA %.3f\n",m;exit ((mode=="budget" || mode=="local") && m>12)}' "$L/deltas" || bad=1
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

````bash bash-rehearse.sh
#!/bin/bash
set -euo pipefail
TOOL_HOME=$(cd "$(dirname "$0")" && pwd -P)
. "$TOOL_HOME/env.sh"
. "$TOOL_HOME/selectors.sh"
. "$TOOL_HOME/measure.sh"
test -n "$CMD_SAFE" && test -n "$DAEMON_SAFE"
test "${WORLD_EXEC_NODE}" = /opt/homebrew/bin/node && test -x "$AILANG_BIN"
python3 "$TOOL_HOME/failset.py" --control
for m in M1 M2 M3; do
  /bin/bash "$TOOL_HOME/numstat.sh" "$S/rt-base" "$S/st-$m" "$S/changed-$m"
  /bin/bash "$TOOL_HOME/callers.sh" "$S/rt-base" "$S/st-$m" "$m" | tail -6
done
echo ALL_DONE
````

````bash tmpdir-pair.sh
#!/bin/bash
set -euo pipefail
TOOL_HOME=$(cd "$(dirname "$0")" && pwd -P)
. "$TOOL_HOME/env.sh"
T=$(cd "$1" && pwd -P)
shape=${2:-both}
rc=0
for mode in default physical; do
  [ "$shape" = both ] || [ "$shape" = "$mode" ] || continue
  (
    umask 077
    dir=$(mktemp -d "$STATE/t.XXXXXX")
    trap 'rm -rf -- "${dir:?}"' EXIT
    export AILANG_STATE_DIR="$dir/s" AILANG_CACHE_DIR="$dir/c"
    mkdir "$AILANG_STATE_DIR" "$AILANG_CACHE_DIR" "$dir/t"
    if [ "$mode" = default ]; then
      TMPDIR=$(/usr/bin/getconf DARWIN_USER_TEMP_DIR)
      case "$TMPDIR" in /var/folders/*) ;; *) echo "INSTRUMENT FAILURE: expected /var alias: $TMPDIR"; exit 2;; esac
    else
      TMPDIR="$dir/t"
    fi
    printf 'TMPDIR_PAIR %s path=%s length=%s state=%s cache=%s\n' "$mode" "$TMPDIR" "${#TMPDIR}" "${#AILANG_STATE_DIR}" "${#AILANG_CACHE_DIR}"
    [ "${#TMPDIR}" -le 60 ] && [ "${#AILANG_STATE_DIR}" -le 60 ] && [ "${#AILANG_CACHE_DIR}" -le 60 ] || exit 2
    export TMPDIR
    uptime
    cd "$T"
    python3 "$TOOL_HOME/bounded.py" 390 go test -count=1 -timeout 6m -run '^TestOperatorRunnerProcessHandoff$' -v ./cmd/ailang-worldd/
  ) || rc=$?
done
echo ALL_DONE
exit "$rc"
````

````bash base-probes.sh
#!/bin/bash
set -eu
S=$(cd "$(dirname "$0")" && pwd)
export MUTANT_SPEC=judge-base.json MUTANT_LEDGER=base-repro-ledger.txt
exec /bin/bash "$S/named-mutants.sh" "$S/rt-base" M1 local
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
  if grep -Fxq TestEpisodeFinishFabricatedS11l "$D/available"; then bad=1; fi
done
echo "NEGATIVE TestEpisodeFinishFabricatedS11l MISSING"
echo ALL_DONE
exit "$bad"
````

````bash named-mutants.sh
#!/bin/bash
set -eu
T=$(cd "$(dirname "$0")" && pwd -P)
exec python3 "$T/named-mutants.py" "$@"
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
fake = "TestEpisodeFinishFabricatedS11l"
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
              if (file.name.endswith("_chrome_test.go") or "InChrome" in name) and name != "TestOperatorFakePresetEligibility"}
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

````python premises.py
"""Audit base test functions containing the browser call and the exact HOME override."""
from pathlib import Path
import re, subprocess, sys
root=Path(sys.argv[1])
files=subprocess.run(
    ['grep','-rEl','--include=*_test.go',r'startPasskeyBrowser\(t\)','cmd','host'],
    cwd=root,text=True,capture_output=True,check=True,
)
before, launches, named=0,0,[]
for path in sorted(files.stdout.splitlines()):
    name=''
    home=[]
    for n,line in enumerate((root/path).read_text().splitlines(),1):
        m=re.match(r'^func (\w+)\(',line)
        if m:
            name=m[1]; home=[]
        if 't.Setenv("HOME"' in line:
            home.append(n)
            print(f'HOME {path}:{n} {name}')
        if 'startPasskeyBrowser(t)' in line:
            launches+=1
            if home:
                before+=1
                print(f'HOME_BEFORE_BROWSER {path}:{home[-1]},{n} {name}')
            if name=='TestOperatorStartWalkthroughInChrome':
                named.append((path,n,name))
assert launches>0 and len(named)==1
for path,n,name in named:
    nextline=(root/path).read_text().splitlines()[n]
    assert 't.Setenv("HOME"' in nextline
    print(f'POSITIVE {path}:{n},{n+1} {name} browser first')
print(f'BASE_BROWSER_CALLS {launches} HOME_BEFORE_BROWSER {before}')
assert before==0
print('ALL_DONE')
````

````python pending-compile.py
"""Check every pending replacement and compile it without running a listener test."""
from pathlib import Path
import hashlib,json,shutil,subprocess,tempfile
s=Path(__file__).parent.resolve()
r=Path(tempfile.mkdtemp(prefix="rt-pending-compile.",dir=s))
rows=json.loads((s/"mutants.json").read_text())
failed=False
for m in ("M1","M2","M3"):
    if not any(row["stage"]==m and row["outside"] for row in rows):
        continue
    original=s/f"st-{m}"
    tree=r/"tree"
    shutil.copytree(original,tree)
    for row in rows:
        if row["stage"]!=m or not row["outside"]:
            continue
        saved={}
        rc=0
        try:
            for e in row["edits"]:
                p=tree/e["path"]
                data=p.read_bytes()
                saved.setdefault(p,data)
                a,b=e["old"].encode(),e["new"].encode()
                if data.count(a)!=1:
                    raise ValueError(f"{e['path']} count={data.count(a)}")
                new=data.replace(a,b)
                assert hashlib.sha256(new).digest()!=hashlib.sha256(data).digest()
                p.write_bytes(new)
            rcmd=["/bin/bash","-c",'set -eu; source "$1"; shift; short_run 300 "$@"',"env",str(s/"env.sh"),
                "go","test","-count=1","-timeout","4m","-run","^$","./"+row["package"]+"/"]
            p=subprocess.run(rcmd,cwd=tree,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
            (r/(row["id"]+".compile")).write_text(p.stdout)
            rc=p.returncode
        except (ValueError, AssertionError) as err:
            print(row["id"], "INSTRUMENT-FAILURE", err, flush=True)
            rc=1
        finally:
            for p,data in saved.items():
                p.write_bytes(data)
        print(row["id"], "INSTRUMENT-FAILURE" if rc else "PENDING-OUTSIDE", "compile_rc="+str(rc), "logs="+str(r), flush=True)
        failed|=rc!=0
    shutil.rmtree(tree)
print("ALL_DONE")
raise SystemExit(int(failed))
````

````python named-mutants.py
"""TREE M [local|outside] [ID ...]. Per-id isolated source, compiled mutations, exact test failures."""
import hashlib
import os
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
assert mode in ("local","outside") and stage in ("M1","M2","M3")
rows = [r for r in json.loads((scratch/os.environ.get("MUTANT_SPEC", "mutants.json")).read_text()) if r["stage"]==stage]
if only:
    assert set(only) <= {r["id"] for r in rows}
    rows = [r for r in rows if r["id"] in only]
assert rows
runroot = Path(tempfile.mkdtemp(prefix=f"rt-named-{stage}-{mode}.", dir=scratch))
ledger = scratch/os.environ.get("MUTANT_LEDGER", "mutants.ledger")
print("MUTATION_RUN", runroot, flush=True)

def named_result(raw, test, rc, signature):
    failed = set(re.findall(r"^\s*--- FAIL: (\S+)",raw,re.M))
    passed = set(re.findall(r"^\s*--- PASS: (\S+)",raw,re.M))
    if re.search(r"BOUND EXCEEDED|panic: test timed out|\[build failed\]|listen tcp|no tests to run|--- SKIP:",raw):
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
    ("own-steps-cap","own-steps-cap-writer-only","own-steps-cap-double"),
]
chosen = {row["id"] for row in rows}
combined = {a for a, single, double in proofs if {a,single,double} <= chosen}

def run(tree, args, log, chrome=False):
    script = 'set -eu; source "$1"; export PLAN_STICKY=1; if [ "$2" = yes ]; then export WORLD_CHROME="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" WORLD_REQUIRE_PASSKEY_BROWSER=1; fi; shift 2; short_run 735 "$@"'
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
    selector="/".join("^"+re.escape(part).replace(r"\-", "-")+"$" for part in name.split("/"))
    common=["go","test","-count=1","-timeout","12m"]
    package="./"+row["package"]+"/"
    cmd=[*common,"-run",selector,"-v",package]
    if row["outside"] and mode=="local":
        browser_env = 'WORLD_CHROME="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" WORLD_REQUIRE_PASSKEY_BROWSER=1 ' if row.get("chrome") else ""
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

````python make-mutants.py
import ast
import json
from pathlib import Path
s=Path(__file__).parent
judge=s.parent.parent/'world-iter469'/'judge'/'own.py'
old=s.parent.parent/'world-iter469'/'plan-scratch'
calls={}
for n in ast.walk(ast.parse(judge.read_text())):
    if isinstance(n,ast.Call) and isinstance(n.func,ast.Name) and n.func.id=='run':
        mid=n.args[1].value
        if mid in {'own-steps-cap','own-tree-fields-lt2','own-liveRunner-gen-only','own-claim-stale-window'}:
            e=n.args[5]
            prefix={'C':'cmd/ailang-worldd/','S':'host/store/'}[e.args[0].left.id]
            calls[mid]=dict(id=mid,stage='M1',package=ast.literal_eval(n.args[2]),outside=False,chrome=False,expected='SURVIVED',signature='',
                edits=[dict(path=prefix+e.args[0].right.value,old=ast.literal_eval(e.args[1]),new=ast.literal_eval(e.args[2]))])
roots=[
 ('own-steps-cap','TestOperatorFinishRetainedSource','','step-cap-33','33 carried steps did not refuse'),
 ('own-tree-fields-lt2','TestOperatorFinishMalformedNumstat','','two-fields','malformed numstat panicked instead of returning the worktree fence'),
 ('own-liveRunner-gen-only','TestOperatorRunnerProcessHandoff','after-kill','after-kill/same-generation-other-nonce','expected pid'),
 ('own-claim-stale-window','TestOperatorRunnerProcessHandoff','after-kill','after-kill/stale-claim-window','stale claim did not refuse'),
]
base=[dict(calls[mid],test=root,subtest=base_row) for mid,root,base_row,_,_ in roots]
stage=[dict(calls[mid],test=root,expected='KILLED',subtest=row,signature=sig) for mid,root,_,row,sig in roots]
def edit(path, old, new):
    return [dict(path=path,old=old,new=new)]
def row(mid,m,pkg,test,subtest,expected,edits,signature='',chrome=False):
    return dict(id=mid,stage=m,package=pkg,test=test,subtest=subtest,expected=expected,edits=edits,signature=signature,outside=chrome,chrome=chrome)
cmd='cmd/ailang-worldd'
stage += [
 row('m1-private-store-must-die','M1',cmd,'TestOperatorRunnerProcessHandoff','wrong-private-store','KILLED',
     edit(cmd+'/operator_runner_process_test.go',' || filepath.Dir(cfg.Credentials) != cfg.Home',''),
     'wrong private store escaped fixture refusal'),
 row('m1-private-home-must-die','M1',cmd,'TestOperatorRunnerProcessHandoff','wrong-private-home','KILLED',
     edit(cmd+'/operator_runner_process_test.go','cfg.Home != os.Getenv("HOME") || ',''),
     'wrong private home escaped fixture refusal'),
 row('m1-manifest-store-must-die','M1',cmd,'TestOperatorRunnerProcessHandoff','wrong-manifest-store','KILLED',
     edit(cmd+'/operator_runner_process_test.go',' || cfg.Manifest.Store != cfg.Credentials',''),
     'wrong manifest store escaped fixture refusal'),
 row('m1-must-live','M1',cmd,'TestOperatorRunnerProcessHandoff','after-exit','SURVIVED',
     edit(cmd+'/operator_finish_card.go','live.Owner != h.Owner {','live.Owner != h.Owner { // live control')),
]
cap=stage[0]
cap['expected']='EQUIVALENT-PROVEN'
writer=edit('host/store/operator_steps.go',"kind <> 'operation') < 32","kind <> 'operation') < 33")
stage += [
 dict(cap,id='own-steps-cap-writer-only',edits=writer,expected='SURVIVED'),
 dict(cap,id='own-steps-cap-double',edits=cap['edits']+writer,expected='KILLED'),
]
for r in json.loads((old/'browser-mutants.json').read_text()):
    ported=dict(r,stage={'M3':'M2','M4':'M3'}[r['stage']])
    if r['id']=='m3-lost-pr-readback':
        ported['signature']='finish turn: store: operator action conflicts with existing work, want <nil>'
    if r['id']=='j-app-live-noconnected':
        stage.append(dict(ported,id='m3-legacy-current-guard-live',expected='SURVIVED'))
        ported.update(subtest='closed-current-after-post',expected='KILLED',signature='closed current panel consumed the late reply')
    if r['id']=='m4-live-double':
        first, second = ported['edits']
        assert first['path'] == second['path'] and first['new'] == second['old']
        ported['edits'] = edit(first['path'],first['old'],second['new'])
    stage.append(ported)
stage.append(row('m2-home-first-must-die','M2',cmd,'TestOperatorStartToPRInChrome','lost-reply-reconnect','KILLED',
    edit(cmd+'/operator_start_finish_chrome_test.go','b := startPasskeyBrowser(t)\n\tt.Setenv("HOME", t.TempDir())','t.Setenv("HOME", t.TempDir())\n\tb := startPasskeyBrowser(t)'),
    'first /surface navigation:',True))
for fname,rows in [('judge-base.json',base),('mutants.json',stage),('browser-mutants.json',[r for r in stage if r['stage']!='M1'])]:
    tmp = s/(fname+'.r2.new')
    tmp.write_text(json.dumps(rows,indent=2)+'\n')
    tmp.replace(s/fname)
tmp = s/'named-mutant-ids.r2.new'
tmp.write_text(''.join(r['id']+'\n' for r in stage))
tmp.replace(s/'named-mutant-ids.txt')
````

````text changed-M1
cmd/ailang-worldd/operator_finish_tree_test.go
cmd/ailang-worldd/operator_runner_process_test.go
host/store/operator_finish_successor_test.go
host/store/operator_finish_terminal_test.go
````

````text changed-M2
cmd/ailang-worldd/operator_finish_route_test.go
cmd/ailang-worldd/operator_finish_tree_test.go
cmd/ailang-worldd/operator_runner_process_test.go
cmd/ailang-worldd/operator_start_finish_chrome_test.go
host/store/operator_finish_successor_test.go
host/store/operator_finish_terminal_test.go
````

````text changed-M3
cmd/ailang-worldd/operator_finish_chrome_test.go
cmd/ailang-worldd/operator_finish_route_test.go
cmd/ailang-worldd/operator_finish_tree_test.go
cmd/ailang-worldd/operator_runner_process_test.go
cmd/ailang-worldd/operator_start_finish_chrome_test.go
host/store/operator_finish_successor_test.go
host/store/operator_finish_terminal_test.go
host/surfacepage/operator_test.go
````

````text named-mutant-ids.txt
own-steps-cap
own-tree-fields-lt2
own-liveRunner-gen-only
own-claim-stale-window
m1-private-store-must-die
m1-private-home-must-die
m1-manifest-store-must-die
m1-must-live
own-steps-cap-writer-only
own-steps-cap-double
m3-exact-pr-link
m3-lost-pr-readback
m3-must-live
j-daemon-outcome-guard
m3-legacy-current-guard-live
j-app-live-noconnected
m4-current-alone-live
m4-live-double
m2-home-first-must-die
````

````json mutants.json
[
  {
    "id": "own-steps-cap",
    "stage": "M1",
    "package": "host/store",
    "outside": false,
    "chrome": false,
    "expected": "EQUIVALENT-PROVEN",
    "signature": "33 carried steps did not refuse",
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "len(steps) == 0 || len(steps) > 32",
        "new": "len(steps) == 0"
      }
    ],
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "step-cap-33"
  },
  {
    "id": "own-tree-fields-lt2",
    "stage": "M1",
    "package": "cmd/ailang-worldd",
    "outside": false,
    "chrome": false,
    "expected": "KILLED",
    "signature": "malformed numstat panicked instead of returning the worktree fence",
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_tree.go",
        "old": "len(fields) != 3",
        "new": "len(fields) < 2"
      }
    ],
    "test": "TestOperatorFinishMalformedNumstat",
    "subtest": "two-fields"
  },
  {
    "id": "own-liveRunner-gen-only",
    "stage": "M1",
    "package": "cmd/ailang-worldd",
    "outside": false,
    "chrome": false,
    "expected": "KILLED",
    "signature": "expected pid",
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_card.go",
        "old": "err != nil || live.Owner != h.Owner {",
        "new": "err != nil || live.Owner.Generation != h.Owner.Generation {"
      }
    ],
    "test": "TestOperatorRunnerProcessHandoff",
    "subtest": "after-kill/same-generation-other-nonce"
  },
  {
    "id": "own-claim-stale-window",
    "stage": "M1",
    "package": "cmd/ailang-worldd",
    "outside": false,
    "chrome": false,
    "expected": "KILLED",
    "signature": "stale claim did not refuse",
    "edits": [
      {
        "path": "host/store/operator_cas.go",
        "old": "runner.Generation, runner.Nonce, now-10, now,",
        "new": "runner.Generation, runner.Nonce, now-100000, now,"
      }
    ],
    "test": "TestOperatorRunnerProcessHandoff",
    "subtest": "after-kill/stale-claim-window"
  },
  {
    "id": "m1-private-store-must-die",
    "stage": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorRunnerProcessHandoff",
    "subtest": "wrong-private-store",
    "expected": "KILLED",
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_runner_process_test.go",
        "old": " || filepath.Dir(cfg.Credentials) != cfg.Home",
        "new": ""
      }
    ],
    "signature": "wrong private store escaped fixture refusal",
    "outside": false,
    "chrome": false
  },
  {
    "id": "m1-private-home-must-die",
    "stage": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorRunnerProcessHandoff",
    "subtest": "wrong-private-home",
    "expected": "KILLED",
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_runner_process_test.go",
        "old": "cfg.Home != os.Getenv(\"HOME\") || ",
        "new": ""
      }
    ],
    "signature": "wrong private home escaped fixture refusal",
    "outside": false,
    "chrome": false
  },
  {
    "id": "m1-manifest-store-must-die",
    "stage": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorRunnerProcessHandoff",
    "subtest": "wrong-manifest-store",
    "expected": "KILLED",
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_runner_process_test.go",
        "old": " || cfg.Manifest.Store != cfg.Credentials",
        "new": ""
      }
    ],
    "signature": "wrong manifest store escaped fixture refusal",
    "outside": false,
    "chrome": false
  },
  {
    "id": "m1-must-live",
    "stage": "M1",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorRunnerProcessHandoff",
    "subtest": "after-exit",
    "expected": "SURVIVED",
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_card.go",
        "old": "live.Owner != h.Owner {",
        "new": "live.Owner != h.Owner { // live control"
      }
    ],
    "signature": "",
    "outside": false,
    "chrome": false
  },
  {
    "id": "own-steps-cap-writer-only",
    "stage": "M1",
    "package": "host/store",
    "outside": false,
    "chrome": false,
    "expected": "SURVIVED",
    "signature": "33 carried steps did not refuse",
    "edits": [
      {
        "path": "host/store/operator_steps.go",
        "old": "kind <> 'operation') < 32",
        "new": "kind <> 'operation') < 33"
      }
    ],
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "step-cap-33"
  },
  {
    "id": "own-steps-cap-double",
    "stage": "M1",
    "package": "host/store",
    "outside": false,
    "chrome": false,
    "expected": "KILLED",
    "signature": "33 carried steps did not refuse",
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "len(steps) == 0 || len(steps) > 32",
        "new": "len(steps) == 0"
      },
      {
        "path": "host/store/operator_steps.go",
        "old": "kind <> 'operation') < 32",
        "new": "kind <> 'operation') < 33"
      }
    ],
    "test": "TestOperatorFinishRetainedSource",
    "subtest": "step-cap-33"
  },
  {
    "id": "m3-exact-pr-link",
    "stage": "M2",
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
    "stage": "M2",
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
    "signature": "finish turn: store: operator action conflicts with existing work, want <nil>",
    "expected": "KILLED",
    "outside": true,
    "chrome": true
  },
  {
    "id": "m3-must-live",
    "stage": "M2",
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
    "stage": "M3",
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
    "id": "m3-legacy-current-guard-live",
    "stage": "M3",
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
    "expected": "SURVIVED",
    "outside": false,
    "chrome": false
  },
  {
    "id": "j-app-live-noconnected",
    "stage": "M3",
    "package": "host/surfacepage",
    "test": "TestOperatorReviewDetachedLiveness",
    "subtest": "closed-current-after-post",
    "edits": [
      {
        "path": "host/surfacepage/app/app.js",
        "old": "const live = () => current() && el.isConnected;",
        "new": "const live = () => current();"
      }
    ],
    "signature": "closed current panel consumed the late reply",
    "expected": "KILLED",
    "outside": false,
    "chrome": false
  },
  {
    "id": "m4-current-alone-live",
    "stage": "M3",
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
    "stage": "M3",
    "package": "host/surfacepage",
    "test": "TestOperatorReviewDetachedLiveness",
    "subtest": "detached-and-superseded",
    "edits": [
      {
        "path": "host/surfacepage/app/app.js",
        "old": "const live = () => current() && el.isConnected;",
        "new": "const live = () => true;"
      }
    ],
    "signature": "detached superseded panel sent a request",
    "expected": "KILLED",
    "outside": false,
    "chrome": false
  },
  {
    "id": "m2-home-first-must-die",
    "stage": "M2",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorStartToPRInChrome",
    "subtest": "lost-reply-reconnect",
    "expected": "KILLED",
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_start_finish_chrome_test.go",
        "old": "b := startPasskeyBrowser(t)\n\tt.Setenv(\"HOME\", t.TempDir())",
        "new": "t.Setenv(\"HOME\", t.TempDir())\n\tb := startPasskeyBrowser(t)"
      }
    ],
    "signature": "first /surface navigation:",
    "outside": true,
    "chrome": true
  }
]
````

````json browser-mutants.json
[
  {
    "id": "m3-exact-pr-link",
    "stage": "M2",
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
    "stage": "M2",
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
    "signature": "finish turn: store: operator action conflicts with existing work, want <nil>",
    "expected": "KILLED",
    "outside": true,
    "chrome": true
  },
  {
    "id": "m3-must-live",
    "stage": "M2",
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
    "stage": "M3",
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
    "id": "m3-legacy-current-guard-live",
    "stage": "M3",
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
    "expected": "SURVIVED",
    "outside": false,
    "chrome": false
  },
  {
    "id": "j-app-live-noconnected",
    "stage": "M3",
    "package": "host/surfacepage",
    "test": "TestOperatorReviewDetachedLiveness",
    "subtest": "closed-current-after-post",
    "edits": [
      {
        "path": "host/surfacepage/app/app.js",
        "old": "const live = () => current() && el.isConnected;",
        "new": "const live = () => current();"
      }
    ],
    "signature": "closed current panel consumed the late reply",
    "expected": "KILLED",
    "outside": false,
    "chrome": false
  },
  {
    "id": "m4-current-alone-live",
    "stage": "M3",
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
    "stage": "M3",
    "package": "host/surfacepage",
    "test": "TestOperatorReviewDetachedLiveness",
    "subtest": "detached-and-superseded",
    "edits": [
      {
        "path": "host/surfacepage/app/app.js",
        "old": "const live = () => current() && el.isConnected;",
        "new": "const live = () => true;"
      }
    ],
    "signature": "detached superseded panel sent a request",
    "expected": "KILLED",
    "outside": false,
    "chrome": false
  },
  {
    "id": "m2-home-first-must-die",
    "stage": "M2",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorStartToPRInChrome",
    "subtest": "lost-reply-reconnect",
    "expected": "KILLED",
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_start_finish_chrome_test.go",
        "old": "b := startPasskeyBrowser(t)\n\tt.Setenv(\"HOME\", t.TempDir())",
        "new": "t.Setenv(\"HOME\", t.TempDir())\n\tb := startPasskeyBrowser(t)"
      }
    ],
    "signature": "first /surface navigation:",
    "outside": true,
    "chrome": true
  }
]
````

````json judge-base.json
[
  {
    "id": "own-steps-cap",
    "stage": "M1",
    "package": "host/store",
    "outside": false,
    "chrome": false,
    "expected": "SURVIVED",
    "signature": "",
    "edits": [
      {
        "path": "host/store/operator_finish_successor.go",
        "old": "len(steps) == 0 || len(steps) > 32",
        "new": "len(steps) == 0"
      }
    ],
    "test": "TestOperatorFinishRetainedSource",
    "subtest": ""
  },
  {
    "id": "own-tree-fields-lt2",
    "stage": "M1",
    "package": "cmd/ailang-worldd",
    "outside": false,
    "chrome": false,
    "expected": "SURVIVED",
    "signature": "",
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_tree.go",
        "old": "len(fields) != 3",
        "new": "len(fields) < 2"
      }
    ],
    "test": "TestOperatorFinishMalformedNumstat",
    "subtest": ""
  },
  {
    "id": "own-liveRunner-gen-only",
    "stage": "M1",
    "package": "cmd/ailang-worldd",
    "outside": false,
    "chrome": false,
    "expected": "SURVIVED",
    "signature": "",
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_card.go",
        "old": "err != nil || live.Owner != h.Owner {",
        "new": "err != nil || live.Owner.Generation != h.Owner.Generation {"
      }
    ],
    "test": "TestOperatorRunnerProcessHandoff",
    "subtest": "after-kill"
  },
  {
    "id": "own-claim-stale-window",
    "stage": "M1",
    "package": "cmd/ailang-worldd",
    "outside": false,
    "chrome": false,
    "expected": "SURVIVED",
    "signature": "",
    "edits": [
      {
        "path": "host/store/operator_cas.go",
        "old": "runner.Generation, runner.Nonce, now-10, now,",
        "new": "runner.Generation, runner.Nonce, now-100000, now,"
      }
    ],
    "test": "TestOperatorRunnerProcessHandoff",
    "subtest": "after-kill"
  }
]
````

## 7. Executor and snapshot contract

Start with the product tree reset to B. HEAD can be B with untracked plans or a descendant plan commit, including `483e1101` or the committed round-2 revision, whose full diff from B consists of the two tracked plan files. The apply block checks both cases and asserts a clean product tree. Extract one complete fence from the plan. The same apply block supports a rehearsal using a fresh archive in scratch. Executor work uses exact patch bytes and the original checkout, takes cumulative snapshots in `$HOME/.ailang/state/world-iter470/snap/<M>/`, and leaves logs in `$HOME/.ailang/state/world-iter470/exec-logs/`. The manifests omit the two plan files and record additions, modifications and deletions. The controller checks hashes, snapshots and commit-time rc before any commit.

````bash extract-apply
PLAN=design_docs/planned/w-world-address-bar-verbs-v4s11l-sprint-plan.md
awk -v marker='````bash apply' '$0==marker{f=1;next} f && $0=="````"{exit} f{print}' "$PLAN" | /bin/bash
````

````bash apply
(
set -euo pipefail
export GIT_OPTIONAL_LOCKS=0
B=84bbd3cb6eee58d1d513d00557c0546b2ea59a8f
WT=/Users/voightkampff/.ailang-slots/ailang-world/world/exec-1
STATE="$HOME/.ailang/state/world-iter470"
S="$STATE/plan-scratch"
PLAN="$WT/design_docs/planned/w-world-address-bar-verbs-v4s11l-sprint-plan.md"
trap 'r=$?; printf "FINAL_APPLY_RC %s\n" "$r"' EXIT
head=$(git -C "$WT" rev-parse HEAD)
if [ "$head" != "$B" ]; then
  git -C "$WT" merge-base --is-ancestor "$B" "$head"
  expected=$(printf '%s\n' \
    design_docs/planned/sprint_w-world-address-bar-verbs-v4s11l.json \
    design_docs/planned/w-world-address-bar-verbs-v4s11l-sprint-plan.md)
  actual=$(git -C "$WT" diff --name-only --no-renames "$B" "$head" | LC_ALL=C sort)
  test "$actual" = "$expected"
  for path in $expected; do git -C "$WT" cat-file -e "$head:$path"; done
fi
printf 'APPLY_START_HEAD %s BASE %s\n' "$head" "$B"
test -z "$(git -C "$WT" status --porcelain --untracked-files=all -- cmd host docs app design_docs/sketches design_docs/semantic-laws.json scripts)"
case "${PLAN_APPLY_MODE:-executor}" in
  rehearsal)
    mkdir -p "$S/rt-apply-r2"
    R=$(mktemp -d "$S/rt-apply-r2/run.XXXXXX")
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
TOOL_HOME="$HOME/.ailang/state/world-iter470/plan-scratch"
. "$TOOL_HOME/env.sh"
M=M1
L=$(mktemp -d "$S/rt-commit.$M.XXXXXX") || exit 2
T="$WORKTREE"
if [ "${PLAN_REHEARSE:-0}" = 1 ]; then T="$S/st-$M"; fi
accept=0 browser=0 guards=0
EXEC_LOG_ROOT="$L" /bin/bash "$TOOL_HOME/accept.sh" "$T" "$M" outside || accept=$?
EXEC_LOG_ROOT="$L" /bin/bash "$TOOL_HOME/accept.sh" "$T" "$M" browser || browser=$?
if [ "$M" = M3 ]; then
  mode=outside
  if [ "${PLAN_REHEARSE:-0}" = 1 ]; then mode=local; fi
  /bin/bash "$TOOL_HOME/commit-guards.sh" "$T" "$L/guards" "$M" "$mode" || guards=$?
fi
printf 'COMMIT_RESULTS %s accept=%s browser=%s guards=%s logs=%s\n' "$M" "$accept" "$browser" "$guards" "$L"
[ "$accept" -eq 0 ] && [ "$browser" -eq 0 ] && [ "$guards" -eq 0 ] || exit 1
echo "COMMIT_TEST_OK $M"
````

````bash commit-M2
#!/bin/bash
set -uo pipefail
TOOL_HOME="$HOME/.ailang/state/world-iter470/plan-scratch"
. "$TOOL_HOME/env.sh"
M=M2
L=$(mktemp -d "$S/rt-commit.$M.XXXXXX") || exit 2
T="$WORKTREE"
if [ "${PLAN_REHEARSE:-0}" = 1 ]; then T="$S/st-$M"; fi
accept=0 browser=0 guards=0
EXEC_LOG_ROOT="$L" /bin/bash "$TOOL_HOME/accept.sh" "$T" "$M" outside || accept=$?
EXEC_LOG_ROOT="$L" /bin/bash "$TOOL_HOME/accept.sh" "$T" "$M" browser || browser=$?
if [ "$M" = M3 ]; then
  mode=outside
  if [ "${PLAN_REHEARSE:-0}" = 1 ]; then mode=local; fi
  /bin/bash "$TOOL_HOME/commit-guards.sh" "$T" "$L/guards" "$M" "$mode" || guards=$?
fi
printf 'COMMIT_RESULTS %s accept=%s browser=%s guards=%s logs=%s\n' "$M" "$accept" "$browser" "$guards" "$L"
[ "$accept" -eq 0 ] && [ "$browser" -eq 0 ] && [ "$guards" -eq 0 ] || exit 1
echo "COMMIT_TEST_OK $M"
````

````bash commit-M3
#!/bin/bash
set -uo pipefail
TOOL_HOME="$HOME/.ailang/state/world-iter470/plan-scratch"
. "$TOOL_HOME/env.sh"
M=M3
L=$(mktemp -d "$S/rt-commit.$M.XXXXXX") || exit 2
T="$WORKTREE"
if [ "${PLAN_REHEARSE:-0}" = 1 ]; then T="$S/st-$M"; fi
accept=0 browser=0 guards=0
EXEC_LOG_ROOT="$L" /bin/bash "$TOOL_HOME/accept.sh" "$T" "$M" outside || accept=$?
EXEC_LOG_ROOT="$L" /bin/bash "$TOOL_HOME/accept.sh" "$T" "$M" browser || browser=$?
if [ "$M" = M3 ]; then
  mode=outside
  if [ "${PLAN_REHEARSE:-0}" = 1 ]; then mode=local; fi
  /bin/bash "$TOOL_HOME/commit-guards.sh" "$T" "$L/guards" "$M" "$mode" || guards=$?
fi
printf 'COMMIT_RESULTS %s accept=%s browser=%s guards=%s logs=%s\n' "$M" "$accept" "$browser" "$guards" "$L"
[ "$accept" -eq 0 ] && [ "$browser" -eq 0 ] && [ "$guards" -eq 0 ] || exit 1
echo "COMMIT_TEST_OK $M"
````

````text executor-rehearsal
APPLY_START_HEAD 483e1101303d38d9b16c56b3f09f64c566e1c0dc BASE 84bbd3cb6eee58d1d513d00557c0546b2ea59a8f
APPLY_LOG_ROOT /Users/voightkampff/.ailang/state/world-iter470/plan-scratch/rt-apply-r2/run.FQn8gp
APPLY_TREE /Users/voightkampff/.ailang/state/world-iter470/plan-scratch/rt-apply-r2/run.FQn8gp/export
patching file 'cmd/ailang-worldd/operator_finish_tree_test.go'
patching file 'cmd/ailang-worldd/operator_runner_process_test.go'
patching file 'host/store/operator_finish_successor_test.go'
patching file 'host/store/operator_finish_terminal_test.go'
APPLY_OK M1
ACCEPT_LOGS /Users/voightkampff/.ailang/state/world-iter470/plan-scratch/rt-apply-r2/run.FQn8gp/logs/accept.M1.fast.5aHF3d
FAILSET_CONTROL host/store TestParserPositive
NEGATIVE TestEpisodeFinishFabricatedS11l MISSING
GO_LEG ailang-worldd go test -count=1 -timeout 20m -v -run \^\(TestFinishProductionGHArgv\|TestFinishProductionGHIdentity\|TestCLICredentialWriterSites\|TestSessionRootBudgets\|TestOperatorProductionDeadlines\|TestRunnerPathRefusalClasses\|TestQuickstartSection20MatchesTheFinishFlag\|TestOperatorFinishWorktreeFence\|TestOperatorFinishCaptureBounds\|TestOperatorFinishReadReplacement\|TestOperatorFinishConfigReplacement\|TestOperatorCommitReservationFence\|TestOperatorCommitIdentity\|TestOperatorFinishCleanupFences\|TestOperatorFinishCleanupCredentialFreeze\|TestFinishRevokeSessionIDs\|TestOperatorFinishSuccessorAdmissionRefused\|TestOperatorFinishMalformedNumstat\|TestOperatorRunnerProcessHandoff\)\$ ./cmd/ailang-worldd/ load= 5:37  3 users, load averages: 5.16 9.01 10.14
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
FOCUSED_LEG ailang-worldd rc=0
GO_LEG daemon go test -count=1 -timeout 20m -v -run \^\(TestEpisodeFinish.\*\|TestDaemonCredentialWriterSites\|TestDaemonDependencyAllowlist\|TestDaemonCallerInventoryAliasControl\|TestOperatorFinishLinkedCard\|TestQuickstartDecisionPacketSection\)\$ ./host/daemon/ load= 5:37  3 users, load averages: 5.87 8.93 10.09
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
FOCUSED_LEG daemon rc=0
GO_LEG appmanifest go test -count=1 -timeout 20m -v -run \^\(TestAllShippedExamplesAreValid\|TestNarrowGrants\|TestParseIsClosed\|TestReadCatalog\|TestShippedExampleIsValid\|TestValidateRefusals\)\$ ./host/appmanifest/ load= 5:37  3 users, load averages: 5.64 8.83 10.04
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
FOCUSED_LEG appmanifest rc=0
GO_LEG store go test -count=1 -timeout 20m -v -run \^\(TestCommitFinishRecord\|TestFailOperatorFinishPush\|TestNextOperatorFinishCard\|TestNoNewDeadlineFreeStoreReads\|TestOperatorActionLifecycleLaw\|TestOperatorDerivationLaws\|TestOperatorFinishAdmittedExpiry\|TestOperatorFinishCardExpiry\|TestOperatorFinishCardLink\|TestOperatorFinishCleanupCAS\|TestOperatorFinishCompletedLaunch\|TestOperatorFinishExpiryDispatchRace\|TestOperatorFinishLinkedCard\|TestOperatorFinishLinkedCardSchema9\|TestOperatorFinishPushDispatch\|TestOperatorFinishPushReservation\|TestOperatorFinishPushStatus\|TestOperatorFinishReadiness\|TestOperatorFinishRemoteSteps\|TestOperatorFinishRetainedSource\|TestOperatorFinishRetryReady\|TestOperatorFinishSuccessorClaim\|TestOperatorFinishTerminalEvidence\|TestOperatorSchema10\|TestOperatorSchema10Constraints\|TestProductionContextRoots\|TestProductionGoSurface\|TestPutLinkedVerbRequest\|TestStoreDeadlineGuardDynamic\|TestStoreSurfaceTakesContext\)\$ ./host/store/ load= 5:37  3 users, load averages: 5.64 8.83 10.04
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
FOCUSED_LEG store rc=0
GO_LEG surfacepage go test -count=1 -timeout 20m -v -run \^\(TestAddressHintsArePinned\|TestConfirmCardGolden\|TestConfirmPageAssets\|TestConfirmPageFailsClosed\|TestConfirmPageFieldTable\|TestConfirmPageMessage\|TestConfirmPageRendersText\|TestConfirmPageShowsRefusals\|TestConfirmPageStates\|TestConfirmPageSubmitsAPasskey\|TestConfirmPageSubmitsAnSSHSIG\|TestGlyphsSevenBranes\|TestHeadCameraUsesTimelineGeometry\|TestHistoricalHeadSliceRetainsTheScene\|TestLayoutDeterministic\|TestLayoutGolden\|TestLayoutRigFacts\|TestLinksAndBadges\|TestNeedsYouConfirmationEmbeddedNewline\|TestNeedsYouConfirmationsNonArray\|TestNeedsYouListsConfirmations\|TestNeedsYouListsDecisions\|TestOperatorBarStartReview\|TestOperatorCardLinkAllowlist\|TestOperatorCardStatusDisconnected\|TestOperatorDuplicateTap\|TestOperatorFinishBarReview\|TestOperatorLinkAllowlist\|TestOperatorLiteralTask\|TestOperatorOtherVerbParity\|TestOperatorPanelLatest\|TestOperatorPanelNetwork\|TestOperatorReconnect\|TestPreviewScriptMatchesEmbeddedBundle\|TestRelativeTimeBoundaries\|TestSurfaceAppFollow\|TestSurfaceAppMatchesWorkingCopy\|TestSurfaceAppNoRootAttributeSelector\|TestSurfaceAppPure\|TestSurfaceAppShellAssembly\|TestSurfaceAppTextIsSelectable\|TestSurfaceAppVerbs\|TestSurfaceDisplayTitle\|TestSurfaceModelDeterministic\|TestSurfaceModelGolden\|TestSurfaceModelRules\|TestSurfaceModelTitles\|TestSurfaceModelToday\|TestSurfaceStackModelGolden\|TestSurfaceStackModelRules\|TestVerbDecidePrefixBoundary\)\$ ./host/surfacepage/ load= 5:38  3 users, load averages: 6.47 8.95 10.08
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
FOCUSED_LEG surfacepage rc=0
GO_LEG lawratchet go test -count=1 -timeout 20m -v -run .\* ./host/lawratchet/ load= 5:38  3 users, load averages: 6.11 8.83 10.03
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
FOCUSED_LEG lawratchet rc=0
ACCEPT_OK M1 fast
SNAPSHOT_FILES M1 status=4 deleted=0 manifest=4
SNAPSHOT_OK M1
ROUND_TRIP_OK M1 diff-r=0
patching file 'cmd/ailang-worldd/operator_finish_route_test.go'
patching file 'cmd/ailang-worldd/operator_start_finish_chrome_test.go'
APPLY_OK M2
ACCEPT_LOGS /Users/voightkampff/.ailang/state/world-iter470/plan-scratch/rt-apply-r2/run.FQn8gp/logs/accept.M2.fast.DpzOhP
FAILSET_CONTROL host/store TestParserPositive
NEGATIVE TestEpisodeFinishFabricatedS11l MISSING
GO_LEG ailang-worldd go test -count=1 -timeout 20m -v -run \^\(TestFinishProductionGHArgv\|TestFinishProductionGHIdentity\|TestCLICredentialWriterSites\|TestSessionRootBudgets\|TestOperatorProductionDeadlines\|TestRunnerPathRefusalClasses\|TestQuickstartSection20MatchesTheFinishFlag\|TestOperatorFinishWorktreeFence\|TestOperatorFinishCaptureBounds\|TestOperatorFinishReadReplacement\|TestOperatorFinishConfigReplacement\|TestOperatorCommitReservationFence\|TestOperatorCommitIdentity\|TestOperatorFinishCleanupFences\|TestOperatorFinishCleanupCredentialFreeze\|TestFinishRevokeSessionIDs\|TestOperatorFinishSuccessorAdmissionRefused\|TestOperatorFinishMalformedNumstat\|TestOperatorRunnerProcessHandoff\)\$ ./cmd/ailang-worldd/ load= 5:38  3 users, load averages: 5.78 8.72 9.98
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
FOCUSED_LEG ailang-worldd rc=0
GO_LEG daemon go test -count=1 -timeout 20m -v -run \^\(TestEpisodeFinish.\*\|TestDaemonCredentialWriterSites\|TestDaemonDependencyAllowlist\|TestDaemonCallerInventoryAliasControl\|TestOperatorFinishLinkedCard\|TestQuickstartDecisionPacketSection\)\$ ./host/daemon/ load= 5:38  3 users, load averages: 5.02 8.41 9.85
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
FOCUSED_LEG daemon rc=0
GO_LEG appmanifest go test -count=1 -timeout 20m -v -run \^\(TestAllShippedExamplesAreValid\|TestNarrowGrants\|TestParseIsClosed\|TestReadCatalog\|TestShippedExampleIsValid\|TestValidateRefusals\)\$ ./host/appmanifest/ load= 5:38  3 users, load averages: 4.94 8.33 9.81
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
FOCUSED_LEG appmanifest rc=0
GO_LEG store go test -count=1 -timeout 20m -v -run \^\(TestCommitFinishRecord\|TestFailOperatorFinishPush\|TestNextOperatorFinishCard\|TestNoNewDeadlineFreeStoreReads\|TestOperatorActionLifecycleLaw\|TestOperatorDerivationLaws\|TestOperatorFinishAdmittedExpiry\|TestOperatorFinishCardExpiry\|TestOperatorFinishCardLink\|TestOperatorFinishCleanupCAS\|TestOperatorFinishCompletedLaunch\|TestOperatorFinishExpiryDispatchRace\|TestOperatorFinishLinkedCard\|TestOperatorFinishLinkedCardSchema9\|TestOperatorFinishPushDispatch\|TestOperatorFinishPushReservation\|TestOperatorFinishPushStatus\|TestOperatorFinishReadiness\|TestOperatorFinishRemoteSteps\|TestOperatorFinishRetainedSource\|TestOperatorFinishRetryReady\|TestOperatorFinishSuccessorClaim\|TestOperatorFinishTerminalEvidence\|TestOperatorSchema10\|TestOperatorSchema10Constraints\|TestProductionContextRoots\|TestProductionGoSurface\|TestPutLinkedVerbRequest\|TestStoreDeadlineGuardDynamic\|TestStoreSurfaceTakesContext\)\$ ./host/store/ load= 5:38  3 users, load averages: 4.94 8.33 9.81
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
FOCUSED_LEG store rc=0
GO_LEG surfacepage go test -count=1 -timeout 20m -v -run \^\(TestAddressHintsArePinned\|TestConfirmCardGolden\|TestConfirmPageAssets\|TestConfirmPageFailsClosed\|TestConfirmPageFieldTable\|TestConfirmPageMessage\|TestConfirmPageRendersText\|TestConfirmPageShowsRefusals\|TestConfirmPageStates\|TestConfirmPageSubmitsAPasskey\|TestConfirmPageSubmitsAnSSHSIG\|TestGlyphsSevenBranes\|TestHeadCameraUsesTimelineGeometry\|TestHistoricalHeadSliceRetainsTheScene\|TestLayoutDeterministic\|TestLayoutGolden\|TestLayoutRigFacts\|TestLinksAndBadges\|TestNeedsYouConfirmationEmbeddedNewline\|TestNeedsYouConfirmationsNonArray\|TestNeedsYouListsConfirmations\|TestNeedsYouListsDecisions\|TestOperatorBarStartReview\|TestOperatorCardLinkAllowlist\|TestOperatorCardStatusDisconnected\|TestOperatorDuplicateTap\|TestOperatorFinishBarReview\|TestOperatorLinkAllowlist\|TestOperatorLiteralTask\|TestOperatorOtherVerbParity\|TestOperatorPanelLatest\|TestOperatorPanelNetwork\|TestOperatorReconnect\|TestPreviewScriptMatchesEmbeddedBundle\|TestRelativeTimeBoundaries\|TestSurfaceAppFollow\|TestSurfaceAppMatchesWorkingCopy\|TestSurfaceAppNoRootAttributeSelector\|TestSurfaceAppPure\|TestSurfaceAppShellAssembly\|TestSurfaceAppTextIsSelectable\|TestSurfaceAppVerbs\|TestSurfaceDisplayTitle\|TestSurfaceModelDeterministic\|TestSurfaceModelGolden\|TestSurfaceModelRules\|TestSurfaceModelTitles\|TestSurfaceModelToday\|TestSurfaceStackModelGolden\|TestSurfaceStackModelRules\|TestVerbDecidePrefixBoundary\)\$ ./host/surfacepage/ load= 5:38  3 users, load averages: 4.94 8.33 9.81
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
FOCUSED_LEG surfacepage rc=0
GO_LEG lawratchet go test -count=1 -timeout 20m -v -run .\* ./host/lawratchet/ load= 5:38  3 users, load averages: 4.86 8.26 9.78
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
FOCUSED_LEG lawratchet rc=0
ACCEPT_OK M2 fast
SNAPSHOT_FILES M2 status=6 deleted=0 manifest=6
SNAPSHOT_OK M2
ROUND_TRIP_OK M2 diff-r=0
patching file 'cmd/ailang-worldd/operator_finish_chrome_test.go'
patching file 'cmd/ailang-worldd/operator_finish_route_test.go'
patching file 'host/surfacepage/operator_test.go'
APPLY_OK M3
ACCEPT_LOGS /Users/voightkampff/.ailang/state/world-iter470/plan-scratch/rt-apply-r2/run.FQn8gp/logs/accept.M3.fast.yRgrqu
FAILSET_CONTROL host/store TestParserPositive
NEGATIVE TestEpisodeFinishFabricatedS11l MISSING
GO_LEG ailang-worldd go test -count=1 -timeout 20m -v -run \^\(TestFinishProductionGHArgv\|TestFinishProductionGHIdentity\|TestCLICredentialWriterSites\|TestSessionRootBudgets\|TestOperatorProductionDeadlines\|TestRunnerPathRefusalClasses\|TestQuickstartSection20MatchesTheFinishFlag\|TestOperatorFinishWorktreeFence\|TestOperatorFinishCaptureBounds\|TestOperatorFinishReadReplacement\|TestOperatorFinishConfigReplacement\|TestOperatorCommitReservationFence\|TestOperatorCommitIdentity\|TestOperatorFinishCleanupFences\|TestOperatorFinishCleanupCredentialFreeze\|TestFinishRevokeSessionIDs\|TestOperatorFinishSuccessorAdmissionRefused\|TestOperatorFinishMalformedNumstat\|TestOperatorRunnerProcessHandoff\)\$ ./cmd/ailang-worldd/ load= 5:38  3 users, load averages: 4.71 8.17 9.74
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
FOCUSED_LEG ailang-worldd rc=0
GO_LEG daemon go test -count=1 -timeout 20m -v -run \^\(TestEpisodeFinish.\*\|TestDaemonCredentialWriterSites\|TestDaemonDependencyAllowlist\|TestDaemonCallerInventoryAliasControl\|TestOperatorFinishLinkedCard\|TestQuickstartDecisionPacketSection\)\$ ./host/daemon/ load= 5:38  3 users, load averages: 5.82 8.27 9.75
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
FOCUSED_LEG daemon rc=0
GO_LEG appmanifest go test -count=1 -timeout 20m -v -run \^\(TestAllShippedExamplesAreValid\|TestNarrowGrants\|TestParseIsClosed\|TestReadCatalog\|TestShippedExampleIsValid\|TestValidateRefusals\)\$ ./host/appmanifest/ load= 5:38  3 users, load averages: 5.82 8.27 9.75
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
FOCUSED_LEG appmanifest rc=0
GO_LEG store go test -count=1 -timeout 20m -v -run \^\(TestCommitFinishRecord\|TestFailOperatorFinishPush\|TestNextOperatorFinishCard\|TestNoNewDeadlineFreeStoreReads\|TestOperatorActionLifecycleLaw\|TestOperatorDerivationLaws\|TestOperatorFinishAdmittedExpiry\|TestOperatorFinishCardExpiry\|TestOperatorFinishCardLink\|TestOperatorFinishCleanupCAS\|TestOperatorFinishCompletedLaunch\|TestOperatorFinishExpiryDispatchRace\|TestOperatorFinishLinkedCard\|TestOperatorFinishLinkedCardSchema9\|TestOperatorFinishPushDispatch\|TestOperatorFinishPushReservation\|TestOperatorFinishPushStatus\|TestOperatorFinishReadiness\|TestOperatorFinishRemoteSteps\|TestOperatorFinishRetainedSource\|TestOperatorFinishRetryReady\|TestOperatorFinishSuccessorClaim\|TestOperatorFinishTerminalEvidence\|TestOperatorSchema10\|TestOperatorSchema10Constraints\|TestProductionContextRoots\|TestProductionGoSurface\|TestPutLinkedVerbRequest\|TestStoreDeadlineGuardDynamic\|TestStoreSurfaceTakesContext\)\$ ./host/store/ load= 5:38  3 users, load averages: 5.68 8.20 9.72
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
FOCUSED_LEG store rc=0
GO_LEG surfacepage go test -count=1 -timeout 20m -v -run \^\(TestAddressHintsArePinned\|TestConfirmCardGolden\|TestConfirmPageAssets\|TestConfirmPageFailsClosed\|TestConfirmPageFieldTable\|TestConfirmPageMessage\|TestConfirmPageRendersText\|TestConfirmPageShowsRefusals\|TestConfirmPageStates\|TestConfirmPageSubmitsAPasskey\|TestConfirmPageSubmitsAnSSHSIG\|TestGlyphsSevenBranes\|TestHeadCameraUsesTimelineGeometry\|TestHistoricalHeadSliceRetainsTheScene\|TestLayoutDeterministic\|TestLayoutGolden\|TestLayoutRigFacts\|TestLinksAndBadges\|TestNeedsYouConfirmationEmbeddedNewline\|TestNeedsYouConfirmationsNonArray\|TestNeedsYouListsConfirmations\|TestNeedsYouListsDecisions\|TestOperatorBarStartReview\|TestOperatorCardLinkAllowlist\|TestOperatorCardStatusDisconnected\|TestOperatorDuplicateTap\|TestOperatorFinishBarReview\|TestOperatorLinkAllowlist\|TestOperatorLiteralTask\|TestOperatorOtherVerbParity\|TestOperatorPanelLatest\|TestOperatorPanelNetwork\|TestOperatorReconnect\|TestOperatorReviewDetachedLiveness\|TestPreviewScriptMatchesEmbeddedBundle\|TestRelativeTimeBoundaries\|TestSurfaceAppFollow\|TestSurfaceAppMatchesWorkingCopy\|TestSurfaceAppNoRootAttributeSelector\|TestSurfaceAppPure\|TestSurfaceAppShellAssembly\|TestSurfaceAppTextIsSelectable\|TestSurfaceAppVerbs\|TestSurfaceDisplayTitle\|TestSurfaceModelDeterministic\|TestSurfaceModelGolden\|TestSurfaceModelRules\|TestSurfaceModelTitles\|TestSurfaceModelToday\|TestSurfaceStackModelGolden\|TestSurfaceStackModelRules\|TestVerbDecidePrefixBoundary\)\$ ./host/surfacepage/ load= 5:39  3 users, load averages: 5.68 8.20 9.72
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
FOCUSED_LEG surfacepage rc=0
GO_LEG lawratchet go test -count=1 -timeout 20m -v -run .\* ./host/lawratchet/ load= 5:39  3 users, load averages: 5.78 8.18 9.70
PATH_LENGTH TMPDIR=60 state=58 cache=58
FAILSET_CONTROL host/store TestParserPositive
FOCUSED_LEG lawratchet rc=0
ACCEPT_OK M3 fast
SNAPSHOT_FILES M3 status=8 deleted=0 manifest=8
SNAPSHOT_OK M3
ROUND_TRIP_OK M3 diff-r=0
FINAL_APPLY_RC 0
````

## 8. S11m — the remainder

The three milestones remain in scope. The controller’s pending measurements are in §4–§6. The judge’s remaining carries are:

- `j-numstat-name-field1`. Pin the third numstat field as the path with independently varied second-field data.
- `j-live-connected-only`. Same edit as m4-current-alone-live. Add the connected-but-superseded row.
- `j-lateReply-guard-off`. Target the separate late-reply guard while accounting for the controller’s second current check.
- `j-focus-guard-off`. Assert the focus outcome on a stale panel.
- `j-claim-readiness-any`. Exercise a mismatched readiness for a live owner.
- `j-liveRunner-nonce-only`. Audit generation and nonce reachability before claiming equivalence.
- `shared Chrome driver inherited HOME reach`. Prove inherited-HOME confinement and forced-timeout process reaping in the shared driver.

Judge-456 bytes, expiry and state guards remain covered by their existing RouteWorker rows. The reviewed row 243 sequence and row 274 follow the iteration-469 record. Leave the observed known-red tests in the existing baseline queues.

## Appendix P. Compiled patches

### M1 — Runner fixture portability and judge-469 test carries

````diff M1
--- a/cmd/ailang-worldd/operator_finish_tree_test.go
+++ b/cmd/ailang-worldd/operator_finish_tree_test.go
@@ -43,39 +43,65 @@
 	if err := world.Close(); err != nil {
 		t.Fatal(err)
 	}
-	t.Run("missing-fields", func(t *testing.T) {
-		plain, _, err := g.snapshot(ctx, f.rep.Start)
-		if err != nil || len(plain.Paths) != 3 {
-			t.Fatalf("real tracked diff control: %+v %v", plain.Paths, err)
-		}
-		wrapper := filepath.Join(f.root, "fixture-git")
-		bin := shellQuote(f.git)
-		script := "#!/bin/sh\nfor arg; do if [ \"$arg\" = --numstat ]; then " + bin +
-			" \"$@\" | /usr/bin/tr -d '\t'; exit $?; fi; done\nexec " + bin + " \"$@\"\n"
-		if err := os.WriteFile(wrapper, []byte(script), 0700); err != nil {
-			t.Fatal(err)
-		}
-		bad := g
-		bad.bin = wrapper
-		before := finishRecordFixtureFiles(t, f.health.CredentialsDB, f.db, filepath.Join(g.dir, ".git"),
+	bare := filepath.Join(f.root, "remote.git")
+	f.gitOutput("clone", "-q", "--local", "--bare", "--", filepath.Join(f.root, "repo"), bare)
+	refs := func() string {
+		return f.gitOutput("--git-dir="+bare, "for-each-ref", "--format=%(refname) %(objectname)")
+	}
+	if refs() == "" {
+		t.Fatal("fixture bare remote has no refs")
+	}
+	fingerprint := func(t *testing.T) [32]byte {
+		t.Helper()
+		return finishRecordFixtureFiles(t, f.health.CredentialsDB, f.db, filepath.Join(g.dir, ".git"),
 			filepath.Join(g.admin, "HEAD"), filepath.Join(g.admin, "index"), filepath.Join(g.admin, "gitdir"),
-			filepath.Join(g.admin, "commondir"), filepath.Join(g.common, "config"),
+			filepath.Join(g.admin, "commondir"), filepath.Join(g.admin, "logs", "HEAD"), filepath.Join(g.common, "config"),
 			filepath.Join(g.common, "refs", "heads", f.rep.Start.Branch), filepath.Join(g.dir, "a.go"))
-		defer func() {
-			if failure := recover(); failure != nil {
-				t.Fatalf("malformed numstat panicked instead of returning the worktree fence: %v", failure)
+	}
+	for _, row := range []struct {
+		name, filter string
+		tabs         int
+	}{
+		{"missing-fields", `/usr/bin/tr -d '\t'`, 0},
+		{"two-fields", `/usr/bin/perl -0pe 's/\A[^\t]*\t//'`, 1},
+	} {
+		t.Run(row.name, func(t *testing.T) {
+			plain, _, err := g.snapshot(ctx, f.rep.Start)
+			if err != nil || len(plain.Paths) != 3 {
+				t.Fatalf("real tracked diff control: %+v %v", plain.Paths, err)
 			}
-		}()
-		tree, _, err := bad.snapshot(ctx, f.rep.Start)
-		after := finishRecordFixtureFiles(t, f.health.CredentialsDB, f.db, filepath.Join(g.dir, ".git"),
-			filepath.Join(g.admin, "HEAD"), filepath.Join(g.admin, "index"), filepath.Join(g.admin, "gitdir"),
-			filepath.Join(g.admin, "commondir"), filepath.Join(g.common, "config"),
-			filepath.Join(g.common, "refs", "heads", f.rep.Start.Branch), filepath.Join(g.dir, "a.go"))
-		if !errors.Is(err, errOperatorFinishFence) || !reflect.DeepEqual(tree, store.OperatorFinishTree{}) || before != after ||
-			len(f.seam.calls)+len(f.finishRecords)+f.checks+f.outcomes != 0 {
-			t.Fatalf("malformed numstat did not refuse with unchanged evidence: %v", err)
-		}
-	})
+			wrapper := filepath.Join(t.TempDir(), "fixture-git")
+			bin := shellQuote(f.git)
+			script := "#!/bin/sh\nfor arg; do if [ \"$arg\" = --numstat ]; then " + bin +
+				" \"$@\" | " + row.filter + "; exit $?; fi; done\nexec " + bin + " \"$@\"\n"
+			if err := os.WriteFile(wrapper, []byte(script), 0700); err != nil {
+				t.Fatal(err)
+			}
+			bad := g
+			bad.bin = wrapper
+			raw, err := bad.git(ctx, nil, nil, "-c", "diff.autoRefreshIndex=false", "diff", "--numstat", "--no-renames", "--no-ext-diff", "--no-textconv", "-z", "HEAD", "--")
+			if err != nil || strings.Count(raw, "\x00") != 1 || !strings.HasSuffix(raw, "a.go\x00") || strings.Count(raw, "\t") != row.tabs {
+				t.Fatalf("fixture did not reshape the real numstat record: %q %v", raw, err)
+			}
+			if _, err := os.Lstat(filepath.Join(f.root, "gh-call-log")); !errors.Is(err, os.ErrNotExist) {
+				t.Fatalf("fixture unexpectedly reached gh: %v", err)
+			}
+			before, remoteBefore := fingerprint(t), refs()
+			defer func() {
+				if failure := recover(); failure != nil {
+					t.Fatalf("malformed numstat panicked instead of returning the worktree fence: %v", failure)
+				}
+			}()
+			tree, _, err := bad.snapshot(ctx, f.rep.Start)
+			if _, statErr := os.Lstat(filepath.Join(f.root, "gh-call-log")); !errors.Is(statErr, os.ErrNotExist) {
+				t.Fatalf("malformed numstat reached gh: %v", statErr)
+			}
+			if !errors.Is(err, errOperatorFinishFence) || !reflect.DeepEqual(tree, store.OperatorFinishTree{}) || before != fingerprint(t) || remoteBefore != refs() ||
+				len(f.seam.calls)+len(f.finishRecords)+f.checks+f.outcomes != 0 {
+				t.Fatalf("malformed numstat did not refuse with unchanged evidence: %v", err)
+			}
+		})
+	}
 }
 
 func TestOperatorFinishWorktreeFence(t *testing.T) {
@@ -348,7 +374,8 @@
 		t.Fatalf("refusal changed Git state: %v", err)
 	}
 	// Advance the pinned branch at the update-ref seam, after the final snapshot.
-	foreign := strings.TrimSpace(f.gitOutput("-C", f.wt, "commit-tree", tree, "-p", initial.Head, "-m", "foreign"))
+	foreign := strings.TrimSpace(f.gitOutput("-C", f.wt, "-c", "user.name=Fixture", "-c", "user.email=fixture@invalid",
+		"commit-tree", tree, "-p", initial.Head, "-m", "foreign"))
 	refArgs := " --git-dir=" + shellQuote(g.admin) + " update-ref " + shellQuote(initial.Branch) + " " + shellQuote(foreign)
 	race := wrap(g, "for x; do if [ \"$x\" = update-ref ]; then "+shellQuote(f.git)+refArgs+"; fi; done")
 	if err := race.commit(ctx, f.root, spec, contents, tree, f.rep.Start); err == nil ||
--- a/cmd/ailang-worldd/operator_runner_process_test.go
+++ b/cmd/ailang-worldd/operator_runner_process_test.go
@@ -199,12 +199,12 @@
 	waited  bool
 }
 
-func spawnOperatorRunnerFixture(t *testing.T, cfg operatorRunnerProcessConfig, nonce string) *operatorRunnerFixtureProcess {
+func spawnOperatorRunnerFixture(t *testing.T, cfg operatorRunnerProcessConfig, childHome, nonce string) *operatorRunnerFixtureProcess {
 	t.Helper()
 	p := &operatorRunnerFixtureProcess{}
 	p.cmd = exec.CommandContext(activationTestContext(t), os.Args[0], "-test.run=^TestOperatorRunnerFixtureProcess$", "-test.count=1")
-	p.cmd.Dir = cfg.Home
-	p.cmd.Env = []string{"HOME=" + cfg.Home, "TMPDIR=" + cfg.Home, "PATH=" + runnerSystemPath,
+	p.cmd.Dir = childHome
+	p.cmd.Env = []string{"HOME=" + childHome, "TMPDIR=" + childHome, "PATH=" + runnerSystemPath,
 		"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1", "GORACE=atexit_sleep_ms=0", operatorRunnerFixtureNonce + "=" + nonce}
 	p.cmd.Stdout, p.cmd.Stderr = &p.stderr, &p.stderr
 	var err error
@@ -265,6 +265,47 @@
 }
 
 func TestOperatorRunnerProcessHandoff(t *testing.T) {
+	for _, name := range []string{"wrong-private-store", "wrong-private-home", "wrong-manifest-store"} {
+		t.Run(name, func(t *testing.T) {
+			root, err := filepath.EvalSymlinks(t.TempDir())
+			if err != nil {
+				t.Fatal(err)
+			}
+			other, err := filepath.EvalSymlinks(t.TempDir())
+			if err != nil {
+				t.Fatal(err)
+			}
+			credentials, spare := filepath.Join(root, "credentials.db"), filepath.Join(other, "credentials.db")
+			for _, path := range []string{credentials, spare} {
+				db, err := store.OpenCredentials(path)
+				if err != nil {
+					t.Fatal(err)
+				}
+				if err := db.Close(); err != nil {
+					t.Fatal(err)
+				}
+			}
+			cfg := operatorRunnerProcessConfig{Credentials: credentials, Home: root, Manifest: store.OperatorFinishReview{Store: credentials}}
+			childHome := root
+			switch name {
+			case "wrong-private-store":
+				cfg.Credentials, cfg.Manifest.Store = spare, spare
+			case "wrong-private-home":
+				childHome = other
+			case "wrong-manifest-store":
+				cfg.Manifest.Store = spare
+			}
+			before := finishRecordFixtureFiles(t, credentials, spare)
+			p := spawnOperatorRunnerFixture(t, cfg, childHome, "fixture-refusal")
+			var exit *exec.ExitError
+			err = p.wait()
+			if !errors.As(err, &exit) || exit.ExitCode() != 1 ||
+				!strings.Contains(p.stderr.String(), "runner fixture did not receive its private store and HOME") ||
+				finishRecordFixtureFiles(t, credentials, spare) != before {
+				t.Fatalf("%s escaped fixture refusal or changed evidence: %v %s", strings.ReplaceAll(name, "-", " "), err, p.stderr.String())
+			}
+		})
+	}
 	for _, name := range []string{"after-exit", "after-kill"} {
 		t.Run(name, func(t *testing.T) {
 			t.Setenv("HOME", t.TempDir())
@@ -279,11 +320,16 @@
 			if err := world.Close(); err != nil {
 				t.Fatal(err)
 			}
-			cfg := operatorRunnerProcessConfig{Credentials: work.manifest.Store, Home: f.root, Git: f.git,
+			// The signed store has canonical path identity; TempDir may be under /var on macOS.
+			home, err := filepath.EvalSymlinks(f.root)
+			if err != nil {
+				t.Fatal(err)
+			}
+			cfg := operatorRunnerProcessConfig{Credentials: work.manifest.Store, Home: home, Git: f.git,
 				Worktree: f.wt, Repo: repo, Manifest: work.manifest, CAS: operatorPreparationCAS(work.prep.row), Start: f.rep.Start, Now: *now}
-			first := spawnOperatorRunnerFixture(t, cfg, "fixture-first")
+			first := spawnOperatorRunnerFixture(t, cfg, home, "fixture-first")
 			cfg.Now += 11 // old heartbeat is stale while the first process remains alive.
-			second := spawnOperatorRunnerFixture(t, cfg, "fixture-second")
+			second := spawnOperatorRunnerFixture(t, cfg, home, "fixture-second")
 			if first.cmd.Process.Pid == second.cmd.Process.Pid ||
 				first.cmd.Process.Pid == os.Getpid() || second.cmd.Process.Pid == os.Getpid() {
 				t.Fatal("the test did not start two distinct runner processes")
@@ -295,7 +341,6 @@
 			ask(first, "runner-lock", "ok")
 			ask(first, "episode-lock", "ok")
 			old := ask(first, "heartbeat", "ok").Heartbeat
-			key := ask(first, "commit", "ok").Step
 			ctx := activationTestContext(t)
 			refs := func() string {
 				return f.gitOutput("--git-dir="+bare, "for-each-ref", "--format=%(refname) %(objectname)")
@@ -321,6 +366,18 @@
 				t.Helper()
 				return fmt.Sprintf("%s/%x", gitState(t), finishRecordFixtureFiles(t, cfg.Credentials))
 			}
+			if !t.Run("stale-claim-window", func(t *testing.T) {
+				before := allState(t)
+				err := runnerWrite(cfg.Credentials, func(db *store.Credentials) error {
+					return db.ClaimOperatorAction(ctx, cfg.CAS, old.Owner, old.SeenAt+10)
+				})
+				if !errors.Is(err, store.ErrOperatorRunner) || allState(t) != before {
+					t.Fatalf("stale claim did not refuse with unchanged evidence: %v", err)
+				}
+			}) {
+				return
+			}
+			key := ask(first, "commit", "ok").Step // same confirmed action and owner at the fresh clock
 			before := allState(t)
 			ask(second, "runner-lock", "lock-busy")
 			ask(second, "episode-lock", "lock-busy")
@@ -351,6 +408,17 @@
 				t.Fatalf("successor did not replace the lease: old=%+v current=%+v", old, current)
 			}
 			before = allState(t)
+			if !t.Run("same-generation-other-nonce", func(t *testing.T) {
+				different := current
+				different.Owner.Nonce = old.Owner.Nonce
+				second.ask(t, operatorRunnerProcessCommand{Op: "stale-runner", Previous: current}, "ok")
+				second.ask(t, operatorRunnerProcessCommand{Op: "stale-runner", Previous: different}, "stale-runner")
+				if allState(t) != before {
+					t.Fatal("nonce-only liveness refusal changed evidence")
+				}
+			}) {
+				return
+			}
 			second.ask(t, operatorRunnerProcessCommand{Op: "stale-runner", Previous: old}, "stale-runner")
 			second.ask(t, operatorRunnerProcessCommand{Op: "claim-again", Step: key}, "action-conflict")
 			if allState(t) != before {
--- a/host/store/operator_finish_successor_test.go
+++ b/host/store/operator_finish_successor_test.go
@@ -2,8 +2,10 @@
 
 import (
 	"bytes"
+	"context"
 	"encoding/json"
 	"errors"
+	"fmt"
 	"reflect"
 	"strings"
 	"testing"
@@ -37,6 +39,52 @@
 }
 
 func TestOperatorFinishRetainedSource(t *testing.T) {
+	for _, stepCount := range []int{32, 33} {
+		t.Run(fmt.Sprintf("step-cap-%d", stepCount), func(t *testing.T) {
+			ctx := testCtx(t)
+			checks := make([]OperatorFinishCheck, stepCount-1)
+			for i := range checks {
+				name := fmt.Sprintf("check-%02d", i)
+				checks[i] = OperatorFinishCheck{Name: name, Result: "passed", Ref: hashref.SumSHA256([]byte(name)).String(), Entry: int64(i + 2)}
+			}
+			reserve := func(c *Credentials, ctx context.Context, key OperatorStepKey, now int64) error {
+				before, rows := cleanupStoreEvidence(t, c), cardState(t, c)
+				err := c.ReserveOperatorStep(ctx, key, now)
+				if err != nil && (cleanupStoreEvidence(t, c) != before || cardState(t, c) != rows) {
+					t.Fatal("commit reservation refused after changing evidence")
+				}
+				return err
+			}
+			c, key, card, err := finishTerminalFixtureWithCommit(t, reserve, checks...)
+			// A widened writer can make the oversized source reach the read-side fence.
+			if stepCount == 33 && errors.Is(err, ErrOperatorConflict) {
+				return
+			}
+			if err != nil {
+				t.Fatal(err)
+			}
+			if err := c.ExpireOperatorFinishCard(ctx, key.Action, key.Owner, card, card.ExpiresAt); err != nil {
+				t.Fatal(err)
+			}
+			var persisted int
+			if err := c.db.QueryRowContext(ctx, `SELECT count(*) FROM operator_action_steps WHERE action_id=? AND kind IN ('checks','commit')`, key.Action.ID).Scan(&persisted); err != nil || persisted != stepCount {
+				t.Fatalf("want %d durable carried steps, got %d: %v", stepCount, persisted, err)
+			}
+			prior := getOperator(t, c, key.Action.ID, card.ExpiresAt)
+			before, rows := cleanupStoreEvidence(t, c), cardState(t, c)
+			ref, selected, journal, err := c.OperatorFinishRetained(ctx, prior.Episode)
+			unchanged := cleanupStoreEvidence(t, c) == before && cardState(t, c) == rows && reflect.DeepEqual(selected, prior)
+			if stepCount == 33 {
+				if !errors.Is(err, ErrOperatorConflict) || ref != (OperatorFinishSuccessor{}) ||
+					!reflect.DeepEqual(journal, OperatorFinishJournal{}) || !unchanged {
+					t.Fatalf("33 carried steps did not refuse with unchanged evidence: %v", err)
+				}
+			} else if err != nil || ref.Action.ID != prior.ID || ref.SHA != card.SHA ||
+				journal.Commit.SHA != card.SHA || !reflect.DeepEqual(journal.Checks, checks) || !unchanged {
+				t.Fatalf("32 carried steps lost their exact retained evidence: %v", err)
+			}
+		})
+	}
 	for _, state := range []string{"expired", "failed"} {
 		t.Run(state, func(t *testing.T) {
 			ctx := testCtx(t)
--- a/host/store/operator_finish_terminal_test.go
+++ b/host/store/operator_finish_terminal_test.go
@@ -1,6 +1,7 @@
 package store
 
 import (
+	"context"
 	"encoding/json"
 	"errors"
 	"fmt"
@@ -14,6 +15,15 @@
 
 func finishTerminalFixture(t *testing.T, checks ...OperatorFinishCheck) (*Credentials, OperatorStepKey, OperatorFinishCard) {
 	t.Helper()
+	c, key, card, err := finishTerminalFixtureWithCommit(t, (*Credentials).ReserveOperatorStep, checks...)
+	if err != nil {
+		t.Fatal(err)
+	}
+	return c, key, card
+}
+
+func finishTerminalFixtureWithCommit(t *testing.T, reserve func(*Credentials, context.Context, OperatorStepKey, int64) error, checks ...OperatorFinishCheck) (*Credentials, OperatorStepKey, OperatorFinishCard, error) {
+	t.Helper()
 	ctx := testCtx(t)
 	c := vrStore(t)
 	const now int64 = 1001
@@ -64,8 +74,8 @@
 		}
 	}
 	commit := OperatorStepKey{Action: cas, Kind: "commit", Identity: row.ID + ":" + strings.Repeat("e", 40), Owner: owner.Nonce, Version: 1}
-	if err := c.ReserveOperatorStep(ctx, commit, now); err != nil {
-		t.Fatal(err)
+	if err := reserve(c, ctx, commit, now); err != nil {
+		return c, commit, OperatorFinishCard{}, err
 	}
 	sha := strings.Repeat("c", 40)
 	receipt, err := json.Marshal(OperatorFinishLocalCommit{State: OperatorLocalCommitDone, SHA: sha})
@@ -88,7 +98,7 @@
 		t.Fatal(err)
 	}
 	cas.Generation++
-	return c, OperatorStepKey{Action: cas, Kind: "push", Identity: card.Request + "@" + decision, Owner: owner.Nonce, Version: 1}, card
+	return c, OperatorStepKey{Action: cas, Kind: "push", Identity: card.Request + "@" + decision, Owner: owner.Nonce, Version: 1}, card, nil
 }
 
 // A terminal no-effect transition is useful as retained-preparation evidence
````

### M2 — Start to exact PR in Chrome

````diff M2
--- a/cmd/ailang-worldd/operator_finish_route_test.go
+++ b/cmd/ailang-worldd/operator_finish_route_test.go
@@ -44,12 +44,26 @@
 	if out := f.tick(t); !strings.Contains(out, ": stopped") {
 		t.Fatalf("the fake child never completed: %s", out)
 	}
+	return finishRouteForLaunch(t, history, f, nil, nil)
+}
+
+const finishFixtureFilename = "private-path-fixture-marker"
+
+func finishFixtureReport(start *store.EpisodeStart) daemon.EpisodeReport {
+	return daemon.EpisodeReport{Episode: start.Episode, Start: start, Entries: [2]int64{1, 1},
+		Writes: daemon.ReportWrites{Written: []daemon.ReportWrite{{Path: finishFixtureFilename, Op: "write", Count: 1}}}}
+}
+
+func finishFixtureHead() string { return hashref.SumSHA256([]byte("selected world")).String() }
+
+func finishRouteForLaunch(t *testing.T, history bool, f *operatorLaunchRig, srv *httptest.Server, expectedCommit []byte) *finishRoute {
+	t.Helper()
 	ctx := activationTestContext(t)
 	start, err := f.db.EpisodeStart(ctx, f.action.Episode)
 	if err != nil || start == nil || len(start.Checks) != 1 || start.Checks[0].Unsandboxed {
 		t.Fatalf("completed start missing pinned checks: %v", err)
 	}
-	const filename = "private-path-fixture-marker"
+	const filename = finishFixtureFilename
 	change := filepath.Join(f.path(), filename)
 	seedStartFixtureFile(t, change, []byte("approved change\n"))
 	repo := f.f.r.f
@@ -78,23 +92,25 @@
 		t.Fatal(err)
 	}
 
-	rep := daemon.EpisodeReport{Episode: start.Episode, Start: start, Entries: [2]int64{1, 1},
-		Writes: daemon.ReportWrites{Written: []daemon.ReportWrite{{Path: filename, Op: "write", Count: 1}}}}
-	h := hashref.SumSHA256([]byte("selected world")).String()
-	var expectedCommit []byte
-	if history {
+	rep, h := finishFixtureReport(start), finishFixtureHead()
+	if history && expectedCommit == nil {
+		if srv != nil {
+			t.Fatal("seed retained finish history before opening the supplied daemon")
+		}
 		expectedCommit = seedRetainedFinishHistory(t, f.c.World, rep, start.Checks[0], h)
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
@@ -0,0 +1,316 @@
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
+	b := startPasskeyBrowser(t)
+	t.Setenv("HOME", t.TempDir())
+	t.Run("lost-reply-reconnect", func(t *testing.T) {
+		r, c, h, runner := operatorActivationFixtureWithRemote(t, fakeLaunchMarker+"exit 0\n", browserTask, fixtureFinishRemote)
+		entry, _ := browserPreset(t, r, c)
+		// The catalogue supplies the pinned agent and check before start mints
+		// the EpisodeStart. The runner must later emit the exact seeded bytes.
+		start := entry.Start
+		start.Episode = "ep"
+		if len(start.Checks) != 1 || start.Checks[0].Unsandboxed {
+			t.Fatal("browser preset missing its one pinned sandboxed check")
+		}
+		// The fixture writer is closed before daemon.New takes writer authority.
+		expectedCommit := seedRetainedFinishHistory(t, c.World, finishFixtureReport(&start), start.Checks[0], finishFixtureHead())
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
+		if err := b.call(nil, "openCard", map[string]any{"url": origin + "/surface", "raw": true}); err != nil {
+			t.Fatalf("first /surface navigation: %v", err)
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
+		x := finishRouteForLaunch(t, true, f, srv, expectedCommit)
+		open("/surface")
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
+		awaiting, prepared := read()
+		if len(prepared.Checks) != 1 || !finishWorldEvidence(ctx, c.World, prepared.Checks[0]) {
+			t.Fatal("local prep did not retain the exact check outcome in World")
+		}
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
+		_, reconciled := read()
+		if reconciled.PRPending || reconciled.PR.URL != url ||
+			string(readStartFixtureFile(t, calls)) != "create\n" || string(readStartFixtureFile(t, pushLog)) != "push\n" {
+			t.Fatal("lost create reply was not reconciled read-only to the exact PR")
+		}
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
+		statusBefore := x.request("GET", finishPath+"/status.json", nil, nil)
+		localRefs := presetGit(t, x.repo, "for-each-ref", "--format=%(refname) %(objectname)")
+		remoteRefs := presetGit(t, x.repo, "--git-dir="+x.bare, "for-each-ref", "--format=%(refname) %(objectname)")
+		turn(store.ErrOperatorMissing)
+		if terminal() != before || x.request("GET", finishPath+"/status.json", nil, nil) != statusBefore ||
+			presetGit(t, x.repo, "for-each-ref", "--format=%(refname) %(objectname)") != localRefs ||
+			*x.checks != 1 || *x.outcomes != 1 || *x.recordPosts != 1 ||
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

### M3 — Judge-456 browser and liveness carries

````diff M3
--- a/cmd/ailang-worldd/operator_finish_chrome_test.go
+++ b/cmd/ailang-worldd/operator_finish_chrome_test.go
@@ -28,6 +28,7 @@
 
 func TestOperatorFinishWalkthroughInChrome(t *testing.T) {
 	b := startPasskeyBrowser(t)
+	t.Setenv("HOME", t.TempDir())
 	x := newFinishRoute(t)
 	f, ctx, start := x.f, x.ctx, x.start
 	srv := x.srv
@@ -107,8 +108,14 @@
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
@@ -119,7 +126,8 @@
 		// Attribution for the load-sensitive first bar entry: what the page shows and when it asked.
 		var page string
 		_ = b.call(&page, "waitFor", map[string]any{"expression": `JSON.stringify({hmsg: document.getElementById('hmsg')?.textContent,
-  verb: document.getElementById('verb')?.textContent, asks: performance.getEntriesByType('resource').filter(e => e.name.includes('/surface/verb.json')).map(e => [Math.round(e.startTime), Math.round(e.duration)])})`})
+  verb: document.getElementById('verb')?.textContent, active:document.activeElement?.id,
+  focused:document.hasFocus(), ready:document.readyState, enter:window.__firstEnter, asks: performance.getEntriesByType('resource').filter(e => e.name.includes('/surface/verb.json')).map(e => [Math.round(e.startTime), Math.round(e.duration)])})`})
 		t.Fatalf("the finish review never showed in the browser: %v\n%s", err, page)
 	}
 	counts([4]int{0, 0, 0, 1})
@@ -268,6 +276,34 @@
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
+		refs := func() string {
+			return presetGit(t, x.repo, "--git-dir="+x.bare, "for-each-ref", "--format=%(refname) %(objectname)")
+		}
+		beforeRefs, records := refs(), *x.recordPosts
+		s := status()
+		open(path)
+		var href string
+		b.do(t, &href, "waitFor", map[string]any{"expression": `JSON.stringify([document.getElementById('operator-confirm').hidden, document.getElementById('operator-confirm').getAttribute('href')])`})
+		if href != "[true,null]" {
+			t.Fatalf("already decided card still offers confirmation: %s", href)
+		}
+		refreshed(false, issued)
+		if s.State != "awaiting-pr-confirmation" || s.ConfirmHref != "" || s.Reason != issued || status() != s ||
+			observe() != before || probe.state(t) != effects || probe.cardRows(t) != rows ||
+			refs() != beforeRefs || *x.recordPosts != records {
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
@@ -187,3 +187,82 @@
   assert.equal(ceremonyFor({...c,[k]:v},p),null,k);
 `)
 }
+
+func TestOperatorReviewDetachedLiveness(t *testing.T) {
+	t.Setenv("HOME", t.TempDir())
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
+	t.Run("closed-current-after-post", func(t *testing.T) {
+		runOperatorScript(t, AppScript, `
+const assert = require('node:assert/strict');
+const {showOperatorReview} = require(process.argv[1]);
+const panel = {argv:['ailang-worldd','episode','finish','ep','--preset','p','--confirm-on-surface'],
+  catalogueGeneration:1, body:'fixture review'};
+const id = 'oa-' + 'a'.repeat(32), href = '/surface/operator-actions/' + id;
+const status = {v:1, id, href, statusHref:href+'/status.json', episode:'ep', kind:'finish',
+  state:'requested', now:1001, createdAt:1001, expiresAt:1601};
+async function submit(close) {
+  let click, reply, posts=0, draft=null;
+  const destinations = [];
+  const node = () => ({value:'', append(){}, focus(){}, setAttribute(){}, addEventListener(event, fn) {
+    assert.equal(event, 'click'); click=fn;
+  }});
+  const body = {textContent:'fixture body', replaceWith(){}};
+  const el = {isConnected:true, querySelector(){return body;}};
+  // Closing a panel disconnects it without changing the bar turn.
+  showOperatorReview(panel, () => true, {
+    doc:{createElement:node}, show:()=>el, storage:{
+      getItem:()=>draft, setItem(_, value){ draft=value; }, removeItem(){ draft=null; }
+    },
+    fetch: () => { posts++; return new Promise(resolve => { reply=resolve; }); },
+    assign: path => { destinations.push(path); }, random: bytes => bytes, timeout: () => undefined,
+  });
+  const pending = click();
+  assert.equal(posts,1);
+  const originalDraft = draft;
+  assert.equal(typeof originalDraft,'string');
+  if (close) el.isConnected=false;
+  reply({status:200,json:async () => status});
+  await pending;
+  return {destinations,posts,draftCleared:draft===null,draftRetained:draft===originalDraft};
+}
+(async () => {
+  assert.deepEqual(await submit(false),{destinations:[href],posts:1,draftCleared:true,draftRetained:false},
+    'the live exact reply must navigate and clear its reconnect draft');
+  assert.deepEqual(await submit(true),{destinations:[],posts:1,draftCleared:false,draftRetained:true},
+    'closed current panel consumed the late reply');
+})().catch(err=>{ process.exitCode=1; console.error(err); });
+`)
+	})
+}
````
