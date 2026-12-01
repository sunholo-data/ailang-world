# Sprint S11i — row 243, address-bar verbs V4

## 0. Scope and outcome

**Outcome B.** M1 closes judge-465’s classifier gap and records the two test-strength carries. M2a makes terminal no-effect evidence fail closed at the existing expiry and definitive-rejection writers. The full runner successor and N3 carry to S11j under the bottom cut. The 1,400-line cap is a ceiling. Crediting the full successor additionally requires its complete branch ledger, real-listener walkthrough and paired cmd race budget. The controller applies, verifies and commits the cumulative stages in order.

## 1. Measurements

### 1.1 Base and provenance

| Item | Reading |
|---|---|
| Worktree | `/Users/voightkampff/.ailang-slots/ailang-world/world/exec-1`, `sprint/world-iter467-row243-v4s11i`, clean on entry at `f22cecf237aa2a69e2357d2fbb97eeb0c6899fcc`. |
| Base relation | `git diff --stat 7ef6ef48 f22cecf2` names six files, all in `design_docs/`, 155 insertions and 16 deletions. The S11h code merge is `7ef6ef48`, merge CI 46605645024 attempt 2. Judge-465 PASS 86, judge-464 PASS 88. |
| Base CI | Controller-provided run 46613714154. Attempt 1 saw row 266 and a v0.64.1 download HTTP 22 error. Attempt 2 saw row 288 `TestAppsVerbSlowConfirmation` under race. The gate's injected DATA RACE line is its positive control. Attempt 3 was in flight at pick. |
| Order | `design_docs/world-mission-log.md:2663–2666`, S11h §1.2 and §8 at `design_docs/planned/w-world-address-bar-verbs-v4s11h-sprint-plan.md:48–51,2572–2580`, judge-465 report :8–14,54–55. The S11g push and cleanup background is at `design_docs/planned/w-world-address-bar-verbs-v4s11g-sprint-plan.md:3664–3672`. |
| Design | V4 r1 reviewed, quorum r2 PROCEED 3/3 on 2026-11-18. The two plan files use it as written. |
| Lanes | Planner and executor `codex:gpt-6.2-sol`. Planner resolver `declared:planner-lane-default-pin`. The stage trees came from `git archive` of the full base SHA. Controller owns outside tests and Git writes. |
| Scratch | `$HOME/.ailang/state/world-iter467/plan-scratch`. Iterations 456, 464, 465 and the interrupted iteration 466 were inputs. Iteration 466's wrong-SHA fixture and script shapes were rerun on independent archives after explicit base and path edits. |

Judge-464’s phase/receipt equivalence still rests on writer invariants. The schema allows reserved/NULL and permits observed receipts without a phase/version CHECK for every effect. Keep the existing guards. Judge-465’s raw spoof control is legitimate: the client pads the hook sideband and the second invocation uses the same real stderr, trimming only that line’s trailing spaces. S11i leaves the raw and relayed witnesses intact. The equivalent-proof rows and signed-empty scope in judge-465 remain as measured. [`host/store/operator_schema.sql:48–62`, `host/worktree/push_test.go:263–300`, judge-464 report :14–25, judge-465 report :8–23.]

### 1.2 Size and cut

| Milestone | Scoped insertions | Scoped deletions | Scoped cumulative | Increment | Unfiltered excluding plan files | Sketch +/− |
|---|---:|---:|---:|---:|---:|---:|
| M1 | 7 | 1 | 8 | 8 | 8 | 0/0 |
| M2a | 190 | 4 | 194 | 186 | 194 | 0/0 |

After each commit use `git diff -M --numstat f22cecf237aa2a69e2357d2fbb97eeb0c6899fcc HEAD -- cmd host docs app design_docs/sketches`. Run the same command without the pathspec for the unfiltered sum. All four sprint paths are under the scope, with zero renames. The JSON includes the separate plan-file line contribution.

````text numstat-M1
7	1	host/worktree/push_test.go
NUMSTAT_TOTAL 7 1 8
````

````text numstat-M2a
7	1	host/store/operator_finish_card.go
5	2	host/store/operator_finish_push.go
171	0	host/store/operator_finish_terminal_test.go
7	1	host/worktree/push_test.go
NUMSTAT_TOTAL 190 4 194
````

| Cut | Measured basis |
|---|---|
| Full M2 successor to S11j | At base, catalogue freeze 41 lines and empty-path preamble 9, private entry 90, claim/revalidation 75, persistent card freeze 31, body read 25, dedup 17, journal query preamble 11. The archived trial made `262` changed production lines across six files, then added a real-Git and real-store trial with a recorder round trip through the real daemon mux. The expired positive arm used one retained SHA, two action identities, two V3 ids and distinct challenges, one check and one outcome. That trial pre-seeds the exact expected World object and entry before the daemon opens and checks the runner-emitted commit bytes against it. Its scope is one positive arm. The terminal-state/effect conflicts, full source/target binding matrix, refusal state snapshots, failed-predecessor route, restart, duplicate and old-card proofs, published runbook and external race budget are outstanding. The trial consumes 4.78 s at its fastest recorder-based race reading before any real-listener or refusal work. Those outstanding proofs and their actual budget are required for a credited full milestone. The releasable M2a isolates the terminal evidence seam used by both expiry and rejection without creating a partially enabled successor. [`cmd/ailang-worldd/operator_finish_manifest.go:27–67,91–114`, `cmd/ailang-worldd/operator_finish_local.go:79–168`, `cmd/ailang-worldd/operator_finish_runner.go:241–315`, `cmd/ailang-worldd/operator_finish_card.go:143–167,171–201`, `host/store/operator_actions.go:168–184`, `host/store/operator_finish.go:43–53`.] |
| M3 N3 to S11j | Four-line exact-HEAD guard, three-line exact-title guard, six-line existing commit helper and both one-line callers move HEAD. A 78-line trial (see §8 for exact numstat and measured double) reaches the title fence at exact retained SHA and demonstrates the HEAD/title double. It exercises F6 directly with the existing in-process report seam, so it leaves the separately selectable signed real-mux row to S11j. N3 was cut first. [`cmd/ailang-worldd/operator_finish_readback.go:121–127`, `cmd/ailang-worldd/operator_finish_readback_test.go:219–226`.] |

````text numstat-successor-trial-with-witness
5	0	cmd/ailang-worldd/operator_finish_card.go
26	8	cmd/ailang-worldd/operator_finish_route_test.go
5	2	cmd/ailang-worldd/operator_finish_runner.go
67	0	cmd/ailang-worldd/operator_finish_successor.go
154	0	cmd/ailang-worldd/operator_finish_successor_trial_test.go
9	0	host/store/operator_cas.go
4	0	host/store/operator_finish_review.go
170	0	host/store/operator_finish_successor.go
NUMSTAT_TOTAL 440 10 450
````

### 1.3 Baseline, race budgets and timings

The per-package CI bound is 900 s at `scripts/verify_go.sh:162`. The S11h PR measured 346.4/373.6 s for cmd/daemon. Its merge retry measured 594.9/551.8 s. S11g merge read 341.6/373.7 s and S11d 618.8/622.9 s. S11i uses a fresh 12/10 s budget.

M1's cmd and daemon dependency bytes and tests are identical. Its added race cost for both is 0 s. M2a adds `TestOperatorFinishTerminalEvidence` in host/store and edits no cmd or daemon tests. Its changed store CASes execute in existing cmd route walks, so pair the two exact full roots in `race-cmd.sh` before crediting cmd overhead. `host/daemon` production calls neither changed writer nor the expiry selector. The added daemon test cost is 0 s by the caller and test census. Whole-package results remain controller readings. Current-run per-test timings count test wall time printed by `go test -v`, with three paired readings and uptime before each. Choose the minimum paired delta.

````text race-paired
GO_LEG worktree-1-base go test -count=1 -timeout 5m -race -v -run \^TestPushIsolatedDefinitiveRejection\$ ./host/worktree/ load=15:26  3 users, load averages: 6.73 10.72 12.63
GO_LEG worktree-1-stage go test -count=1 -timeout 5m -race -v -run \^TestPushIsolatedDefinitiveRejection\$ ./host/worktree/ load=15:26  3 users, load averages: 7.63 10.84 12.66
RACE_DELTA host/worktree 1 base=4.92 stage=4.17 delta=-0.75
GO_LEG store-1-base go test -count=1 -timeout 5m -race -v -run \^\(TestOperatorFinishAdmittedExpiry\|TestFailOperatorFinishPush\)\$ ./host/store/ load=15:26  3 users, load averages: 8.24 10.86 12.65
GO_LEG store-1-stage go test -count=1 -timeout 5m -race -v -run \^\(TestOperatorFinishTerminalEvidence\|TestOperatorFinishAdmittedExpiry\|TestFailOperatorFinishPush\)\$ ./host/store/ load=15:26  3 users, load averages: 7.81 10.69 12.56
--- PASS: TestOperatorFinishTerminalEvidence (0.74s)
RACE_DELTA host/store 1 base=1.17 stage=2.38 delta=1.21
GO_LEG worktree-2-base go test -count=1 -timeout 5m -race -v -run \^TestPushIsolatedDefinitiveRejection\$ ./host/worktree/ load=15:27  3 users, load averages: 9.49 10.96 12.64
GO_LEG worktree-2-stage go test -count=1 -timeout 5m -race -v -run \^TestPushIsolatedDefinitiveRejection\$ ./host/worktree/ load=15:27  3 users, load averages: 9.69 10.97 12.63
RACE_DELTA host/worktree 2 base=4.34 stage=3.50 delta=-0.84
GO_LEG store-2-base go test -count=1 -timeout 5m -race -v -run \^\(TestOperatorFinishAdmittedExpiry\|TestFailOperatorFinishPush\)\$ ./host/store/ load=15:27  3 users, load averages: 9.64 10.94 12.61
GO_LEG store-2-stage go test -count=1 -timeout 5m -race -v -run \^\(TestOperatorFinishTerminalEvidence\|TestOperatorFinishAdmittedExpiry\|TestFailOperatorFinishPush\)\$ ./host/store/ load=15:27  3 users, load averages: 9.35 10.86 12.57
--- PASS: TestOperatorFinishTerminalEvidence (0.43s)
RACE_DELTA host/store 2 base=0.77 stage=1.27 delta=0.50
GO_LEG worktree-3-base go test -count=1 -timeout 5m -race -v -run \^TestPushIsolatedDefinitiveRejection\$ ./host/worktree/ load=15:27  3 users, load averages: 9.00 10.76 12.53
GO_LEG worktree-3-stage go test -count=1 -timeout 5m -race -v -run \^TestPushIsolatedDefinitiveRejection\$ ./host/worktree/ load=15:27  3 users, load averages: 8.60 10.65 12.48
RACE_DELTA host/worktree 3 base=2.96 stage=3.33 delta=0.37
GO_LEG store-3-base go test -count=1 -timeout 5m -race -v -run \^\(TestOperatorFinishAdmittedExpiry\|TestFailOperatorFinishPush\)\$ ./host/store/ load=15:27  3 users, load averages: 8.39 10.57 12.44
GO_LEG store-3-stage go test -count=1 -timeout 5m -race -v -run \^\(TestOperatorFinishTerminalEvidence\|TestOperatorFinishAdmittedExpiry\|TestFailOperatorFinishPush\)\$ ./host/store/ load=15:27  3 users, load averages: 8.39 10.57 12.44
--- PASS: TestOperatorFinishTerminalEvidence (0.72s)
RACE_DELTA host/store 3 base=0.84 stage=1.77 delta=0.93
````

Minimum measured worktree delta −0.84 s (load noise), store delta +0.50 s. The new store test measured 0.74, 0.43 and 0.72 s. M2a cmd remains **PENDING-OUTSIDE** via §4.

````text race-trials
GO_LEG 1-rt-m2 go test -count=1 -timeout 3m -race -v -skip \^\(TestCLIAgainstSeToolsDaemon\|TestCLINoGenesisIsNoWorldHead\|TestDemoSeedApprovalPacket\|TestDemoSeedEndToEnd\|TestDemoSeedManifestReferences\|TestDemoSeedProofStage\|TestDemoSeedReadTestCheck\|TestDemoSeedRejectsToolReportRefusals\|TestDemoSeedRosterKindMismatchRefuses\|TestDemoSeedWhyNamedLinks\|TestMarketingStillRoutes\)\$ -run \^TestOperatorFinishSuccessorPrototype\$ ./cmd/ailang-worldd/ load=15:36  3 users, load averages: 4.75 5.29 8.67
--- PASS: TestOperatorFinishSuccessorPrototype (6.01s)
GO_LEG 1-rt-n3 go test -count=1 -timeout 3m -race -v -skip \^\(TestCLIAgainstSeToolsDaemon\|TestCLINoGenesisIsNoWorldHead\|TestDemoSeedApprovalPacket\|TestDemoSeedEndToEnd\|TestDemoSeedManifestReferences\|TestDemoSeedProofStage\|TestDemoSeedReadTestCheck\|TestDemoSeedRejectsToolReportRefusals\|TestDemoSeedRosterKindMismatchRefuses\|TestDemoSeedWhyNamedLinks\|TestMarketingStillRoutes\)\$ -run \^TestOperatorFinishTitleProbe\$ ./cmd/ailang-worldd/ load=15:36  3 users, load averages: 5.51 5.44 8.61
--- PASS: TestOperatorFinishTitleProbe (0.64s)
GO_LEG 2-rt-m2 go test -count=1 -timeout 3m -race -v -skip \^\(TestCLIAgainstSeToolsDaemon\|TestCLINoGenesisIsNoWorldHead\|TestDemoSeedApprovalPacket\|TestDemoSeedEndToEnd\|TestDemoSeedManifestReferences\|TestDemoSeedProofStage\|TestDemoSeedReadTestCheck\|TestDemoSeedRejectsToolReportRefusals\|TestDemoSeedRosterKindMismatchRefuses\|TestDemoSeedWhyNamedLinks\|TestMarketingStillRoutes\)\$ -run \^TestOperatorFinishSuccessorPrototype\$ ./cmd/ailang-worldd/ load=15:36  3 users, load averages: 4.80 5.29 8.50
--- PASS: TestOperatorFinishSuccessorPrototype (4.78s)
GO_LEG 2-rt-n3 go test -count=1 -timeout 3m -race -v -skip \^\(TestCLIAgainstSeToolsDaemon\|TestCLINoGenesisIsNoWorldHead\|TestDemoSeedApprovalPacket\|TestDemoSeedEndToEnd\|TestDemoSeedManifestReferences\|TestDemoSeedProofStage\|TestDemoSeedReadTestCheck\|TestDemoSeedRejectsToolReportRefusals\|TestDemoSeedRosterKindMismatchRefuses\|TestDemoSeedWhyNamedLinks\|TestMarketingStillRoutes\)\$ -run \^TestOperatorFinishTitleProbe\$ ./cmd/ailang-worldd/ load=15:36  3 users, load averages: 4.44 5.20 8.43
--- PASS: TestOperatorFinishTitleProbe (0.60s)
GO_LEG 3-rt-m2 go test -count=1 -timeout 3m -race -v -skip \^\(TestCLIAgainstSeToolsDaemon\|TestCLINoGenesisIsNoWorldHead\|TestDemoSeedApprovalPacket\|TestDemoSeedEndToEnd\|TestDemoSeedManifestReferences\|TestDemoSeedProofStage\|TestDemoSeedReadTestCheck\|TestDemoSeedRejectsToolReportRefusals\|TestDemoSeedRosterKindMismatchRefuses\|TestDemoSeedWhyNamedLinks\|TestMarketingStillRoutes\)\$ -run \^TestOperatorFinishSuccessorPrototype\$ ./cmd/ailang-worldd/ load=15:37  3 users, load averages: 4.44 5.20 8.43
--- PASS: TestOperatorFinishSuccessorPrototype (6.29s)
GO_LEG 3-rt-n3 go test -count=1 -timeout 3m -race -v -skip \^\(TestCLIAgainstSeToolsDaemon\|TestCLINoGenesisIsNoWorldHead\|TestDemoSeedApprovalPacket\|TestDemoSeedEndToEnd\|TestDemoSeedManifestReferences\|TestDemoSeedProofStage\|TestDemoSeedReadTestCheck\|TestDemoSeedRejectsToolReportRefusals\|TestDemoSeedRosterKindMismatchRefuses\|TestDemoSeedWhyNamedLinks\|TestMarketingStillRoutes\)\$ -run \^TestOperatorFinishTitleProbe\$ ./cmd/ailang-worldd/ load=15:37  3 users, load averages: 4.30 5.14 8.37
--- PASS: TestOperatorFinishTitleProbe (0.70s)
````

The two cmd trial tests never enter either stage. The successor trial measured 6.01, 4.78 and 6.29 s. The N3 trial measured 0.64, 0.60 and 0.70 s. These results establish fixture costs and do not stand in for the outside route budget.

The controller's pristine failsets live under `$HOME/.ailang/state/world-iter467/base/`. Use the recorded `.rc`, `.parser`, `.raw` and `.fails`; known reds are admitted only through the recorded package-qualified set. Compare after both `baseline.A.done` and `baseline.B.done` report the exact full SHA. Iteration 465’s sets from `e2800306` are historical evidence. They are never substituted. The 11 cmd row-271 CLI tests and three daemon SeTools cases remain baseline inputs. The row-266 and row-288 flakes and other charter-listed load reds remain baseline comparisons. The new fixtures never enter the episode-wide revoke loop. The inherited `TestSessionRevokeByEpisode` runs in the outside pinned inventory and retains its original baseline treatment.

````text base-recorded
ALL_DONE group A for f22cecf237aa2a69e2357d2fbb97eeb0c6899fcc
ALL_DONE group B for f22cecf237aa2a69e2357d2fbb97eeb0c6899fcc
LEG store-plain rc=0 parser=0 timeouts=0 fails=0 secs=15
LEG store-race rc=0 parser=0 timeouts=0 fails=0 secs=46
LEG authority-plain rc=0 parser=0 timeouts=0 fails=0 secs=2
LEG agentrun-plain rc=0 parser=0 timeouts=0 fails=0 secs=16
LEG verbs-plain rc=0 parser=0 timeouts=0 fails=0 secs=0
LEG surfacepage-plain rc=0 parser=0 timeouts=0 fails=0 secs=4
LEG surfacepage-race rc=0 parser=0 timeouts=0 fails=0 secs=6
LEG checkrun-race rc=0 parser=0 timeouts=0 fails=0 secs=2
LEG worktree-race rc=0 parser=0 timeouts=0 fails=0 secs=8
LEG worktree-plain rc=0 parser=0 timeouts=0 fails=0 secs=6
LEG lawratchet-plain rc=0 parser=0 timeouts=0 fails=0 secs=1
LEG daemon-plain rc=1 parser=0 timeouts=0 fails=3 secs=369
LEG cmd-plain rc=1 parser=0 timeouts=0 fails=11 secs=342
LEG verifygate-plain rc=0 parser=0 timeouts=0 fails=0 secs=156
LEG broker-plain rc=0 parser=0 timeouts=0 fails=0 secs=269
LEG daemon-race rc=1 parser=0 timeouts=0 fails=3 secs=515
LEG cmd-race rc=0 parser=0 timeouts=0 fails=0 secs=643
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
daemon-plain host/daemon TestSeToolsA2AEndToEnd
daemon-plain host/daemon TestSeToolsDescriptorLiveExactEight
daemon-plain host/daemon TestSeToolsMCPVisibilityFollowsGrants
daemon-race host/daemon TestSeToolsA2AEndToEnd
daemon-race host/daemon TestSeToolsDescriptorLiveExactEight
daemon-race host/daemon TestSeToolsMCPVisibilityFollowsGrants
````

### 1.4 Production callers

This is the full S11d §1.4 census plus the inherited S11f–S11h observations and the new M2a predicate. Base values below are measured at f22cecf2. There are zero new writes. The two existing UPDATEs keep their previously inventoried runner callers and still perform a single compare-and-swap. `finishNoLaterRemoteStep` is read by the two SQL guards. The expiry selector uses the same guard as the expiry writer.

| Census row | Base | M1 | M2a |
|---|---:|---:|---:|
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
| `live-runner` | 13 | 13 | 13 |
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
| `fail-push-turn` | 1 | 1 | 1 |
| `fail-push-write` | 1 | 1 | 1 |
| `fail-push-state-site` | 1 | 1 | 1 |
| `terminal-evidence-predicate` | 0 | 0 | 2 |

````text caller-controls
CALLER_CENSUS_CONTROL put=1 record-observed=1 push-status=1 push-failure=1
CALLERS production-files-changed stage=0 want=0 control=1
CALLERS production-test-hooks added=0 want=0 control=1
SUBPROCESS_AND_CONTEXT_ROOTS_IDENTICAL 86
ISOLATED_RUN_SITES base=4 stage=4
VIEW_PR_DEFINITIONS 1
CALLER_CENSUS_OK
CALLER_CENSUS_CONTROL put=1 record-observed=1 push-status=1 push-failure=1
CALLERS production-files-changed stage=2 want=2 control=1
CALLERS production-test-hooks added=0 want=0 control=1
SUBPROCESS_AND_CONTEXT_ROOTS_IDENTICAL 86
ISOLATED_RUN_SITES base=4 stage=4
VIEW_PR_DEFINITIONS 1
CALLER_CENSUS_OK
````

### 1.5 Decisions and premises, settled first

| Decision or premise | Measurement and implementation |
|---|---|
| Native classification | Real `git` 2.54.0 emitted a same-branch `(non-fast-forward)` record about the parent of the retained tip. The production classifier expected the pushed argument (tip). The fixture executable substitutes the parent in the refspec and preserves native stderr, the local bare destination and exit 1. `ErrPushRejected` is absent, so the caller treats this as UNPROVEN. [`host/worktree/push.go:23–36,46–56`, `host/worktree/worktree.go:189–211`, `cmd/ailang-worldd/operator_finish_push.go:135–144`.] |
| False uniqueness premise | The existing expiry rows at `operator_finish_expiry_test.go:89–108` also exercise the empty-tree branch in `operator_finish_manifest.go:27–35`. The S11h `empty-review` row is a fast selectable witness of this already pinned guard. The independent signed-empty preparation fence remains in `operator_finish_local.go:79–96`, covered by the S11h signed row. |
| Filter dependence | The judge's “one -run set” had a second slash component `/^empty-review$`. Parent code reaches the test-local `draws` aggregate after Go skips the card rows supplying it. The exact nine draws come from `entropy-challenge` (1) and `busy-store`, `live-claim-owner`, `replaced-runner`, `heartbeat-unreadable` (2 each). A root alternation without a slash is a different experiment. [`cmd/ailang-worldd/operator_finish_issue_test.go:52–59,68–79,94–118,152–161,218–221`, `cmd/ailang-worldd/operator_finish_route_test.go:283–295,533–544`.] |
| Source effect proof | An awaiting card proves expiry through the exact linked card and no dispatched push. A definitive Git refusal proves failure only for the exact linked approved v2 push. M2a additionally rejects any colliding push on the same action and independent label/PR/record/cleanup evidence. Equal identities on another action do not affect admission. Approved V3 rows survive the unconsumed expiry prune. These are SQLite compare-and-swap predicates over persisted evidence. [`host/store/operator_finish_card.go:174–208,245–285`, `host/store/operator_finish_push.go:91–104`, `host/store/verb_requests.go:141–145`, `host/store/operator_finish_remote.go:41–75`.] |
| False World fixture premise | `newFinishRoute` increments its check/outcome counters and echoes `selectedHead` for `/v1/commit`. That reply creates neither an object nor its membership row. `finishWorldEvidence` requires both. An attempted second fixture writer while `daemon.New` owns the World store reproduced the writer-lock refusal. The successful prototype pre-seeded via the real store before opening the mux, then compared the exact generated commit. The real listener regression must create that history explicitly. [`cmd/ailang-worldd/operator_finish_route_test.go:79–85,215–229`, `cmd/ailang-worldd/operator_finish_manifest.go:91–114`, `cmd/ailang-worldd/operator_finish_manifest_test.go:75–91`.] |
| False retry-state premise | V3 consumes `approved` or `superseded`. No durable `declined` outcome exists here, and existing cancel admits only unstarted work. Terminal predicates admit `succeeded`, `failed`, `expired`, and `cancelled`; uncertain remains owned. The candidate must prove a permitted source effect history within the terminal set, per §3. [`host/store/verb_requests.go:30–38,50–54,71–84`, `host/store/operator_schema.sql:12–28`, `host/store/operator_runner.go:75–83`, design r1 :80–101,148.] |
| False earlier title witness | Both existing F6 rows :225–226 in `operator_finish_readback_test.go` change HEAD before the title predicate at `operator_finish_readback.go:125–127`. The trial's exact-SHA and double results are in §8. |
| Schema | Schema 10 already admits `checks`, `commit`, `v3-card` and all existing phases and receipt BLOBs at `host/store/operator_schema.sql:12–32,48–62`. M2a tightens comparisons over these rows. There is no DDL or migration. The credentials store's current `user_version` remains 11 at `host/store/credentials.go:44–52`. A later atomic copy can use the same schema with new action-prefixed identities. |
| Sketch scope | M1 and M2a change zero lines of `design_docs/sketches/operatoraction.ail`, the semantic-laws inventory and `scripts/verify_ail.sh`. Both SQL state-UPDATE sites and their source/destination pair sets are the existing ones. Status strings remain byte-identical. The pinned v0.64.1 `ailang prompt` rc 0 was reviewed before considering sketch edits. `countAllowed` inline tests executed at :253–255 with `start=13`, `finish=11`, unknown `launch=0`. `finishPushLine` remains pinned at 10. Both drift tests, whole lawratchet, semantic-share check/arms and pinned verify_ail passed. [`design_docs/sketches/operatoraction.ail:249–259,350–383`, `scripts/verify_ail.sh:628–631`, `design_docs/coding-standards.md` S3/S5.] |

## 2. Milestones and gates

| Milestone | Compiled patch | Release fence |
|---|---|---|
| M1 — judge-465 | Exact native wrong-SHA witness, stronger adjacent positive Git classification, corrected inherited evidence claims in this plan. | Two named kills, two must-live controls, one pending inherited expiry-retention mutant, exact historical and minimal RouteWorker selectors. M1 production Go diff empty. |
| M2a — terminal predecessor evidence | Existing failure and expiry CASes retain the exact push lineage and reject competing remote effects. The route and fresh-card machinery still use the existing paths. | Eleven named new branch mutants killed, one must-live control survived. Positive terminal arms prove exact action generation, owner and evidence retention, and independence from unrelated actions. Native and Linux vet, test compile, laws, full store/worktree and controller-focused gates. |
| M3 and later | Title-only trial and measured double carry after the successor cap cut. Second runner, N3, start-to-PR Chrome and judge-456 carries follow in §8. | Full successor still owes independent authority, immutable evidence and runbook gates. |

## 3. Operator output

Both milestones preserve QUICKSTART and the established CLI and action-card wording. With a clean valid history the before and after lines are identical. A contradictory persisted journal keeps the current action from reporting a new terminal no-effect result. On the push path the existing uncertain printout is selected when the rejection CAS fails. [`cmd/ailang-worldd/operator_finish_push.go:147–160`, `host/store/operator_finish_push.go:30–45`, `docs/QUICKSTART.md:2353–2376`.]

````text before-and-after
local commit COMMIT-SHA retained; PR confirmation REQUEST-ID verified; push rejected; the runner stopped before opening a pull request
local commit COMMIT-SHA retained; PR confirmation REQUEST-ID verified; push dispatched; outcome unproven, checking the remote without another push
local commit COMMIT-SHA retained; PR confirmation REQUEST-ID expired before the push was admitted; the commit stays local and unpushed, and the World app does not offer a fresh finish review for a committed worktree yet
````

The already executed-verbatim examples remain `TestOperatorFinishRouteWorker/push/definitively-rejected`, `TestOperatorFinishRouteWorker/card/issued` and `TestOperatorFinishRouteWorker/readback/expired`, plus `TestOperatorFinishWalkthroughInChrome`. These use the actual `docs/QUICKSTART.md` snippets. They are outside readings for this planner. No additional CLI command, schema/restart instruction, or production status text is introduced by this cut.

The r1 successor requires a new signed prep action using the canonical action envelope and one new V3 card at the actual retained commit. Terminal `expired` is eligible with a retained commit and affirmative proof the prior request stayed undispatched, including a matching v1 reservation where present. Terminal `failed` is eligible with the exact definitive refusal/no-send evidence and without later effects. Design r1 allows fresh authorization after a declined remote approval with proven history. This base has no distinct durable decline state. Expired prior card bytes or a superseded decision alone supply no authority. The current `cancelled` writer describes unstarted work and supplies no retained commit. Succeeded, uncertain, unproven dispatched, ownership conflict, incomplete or divergent record, changed worktree or revoked current authority refuse. An old action's bytes, key proof, V3 id, decisions, dispatch timestamps, scopes and credential rows remain evidence on that action. They do not authorize any new effect. [`design_docs/planned/w-world-address-bar-verbs-v4.md:74–101,111–117,144–150,244–281,327–337`.]

At re-review, independently recompute start/preset/remote/review identity and authenticate the exact retained HEAD on its registered branch with a clean index and tree. Compare original parent/tree/message/committer, full pinned check digests and order, exact typed successful receipts and committed World entries. Bind source CAS (id/generation/digest), target proof/CAS and the ordered evidence to one atomic checkpoint under episode exclusion. Copy checks and the observed commit with new action identities, then let the existing durable card issue path freeze one fresh canonical V3 request for the same SHA. A duplicate operation recovers its own action, a duplicate card delivery recovers the same frozen request, and the old card cannot dispatch for either action. Recheck current credentials at each effect boundary. New read-back can verify an already authorized effect only with its original exact receipt. Detach and revoke stay scoped to the pinned worktree and credentials; resumed credentials require a separate operation. [`design_docs/planned/w-world-address-bar-verbs-v4.md:62–72,80–85,103–117,146–150,255–281,328–337,714–716,738–740,780–782`.]

The prototype review headline before signing was `Review retained commit COMMIT-SHA for EPISODE (draft pull request review follows)`. It reached `awaiting-pr-confirmation` on a distinct action with the existing `issued at /surface/confirm/NEW-REQUEST-ID` line and carried check outcomes. For the full successor, the old expired remedy must be updated in the CLI/card/AILANG projection and QUICKSTART to conditionally offer a fresh review when retained evidence verifies. The new exact walkthrough must execute the printed bar command, approval, retained check display, new card and deliberately stale old-card refusal through the real mux. A 262-line prototype and its positive arm are sizing evidence. They do not provide present operator behavior.

## 4. Acceptance, timing and fail sets

Run the following outside the sandbox on the archive stage trees. `focused` runs named, stem and pinned-asset legs, every named mutant, the outside guards and the required focused race or RouteWorker probe. `chrome` pairs inherited examples three times at each stage. `whole` compares the last cumulative stage against the recorded pristine failsets. Commit gates never rerun pristine broad packages.

````bash controller-outside
S="$HOME/.ailang/state/world-iter467/plan-scratch"
for m in M1 M2a; do
  /bin/bash "$S/outside.sh" "$S/st-$m" "$m" focused || exit $?
  /bin/bash "$S/outside.sh" "$S/st-$m" "$m" chrome || exit $?
done
/bin/bash "$S/outside.sh" "$S/st-M2a" M2a whole
````

**UNINFORMATIVE UNDER SANDBOX** for listener, Chrome and the three broker/verifygate guards. **PENDING — controller to measure** these broad legs and compare by the recorded failsets and per-leg rc. `panic: test timed out`, missing package or nonzero rc with an empty failset is an instrument failure. The scripts show the firing failset parser control before trusting any empty set. An outright pass has no fail-set line.

````bash outside-guard-commands
go test -count=1 -timeout 20m -v -run '^TestOperatorFinishRouteWorker$' ./cmd/ailang-worldd/
go test -count=1 -timeout 20m -v -run '^TestOperatorFinishReadyRoute$' ./cmd/ailang-worldd/
go test -count=1 -timeout 20m ./host/verifygate/
go test -count=1 -timeout 20m ./host/broker/
go test -count=1 -timeout 20m -v -run '^TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential$' ./host/broker/
go test -count=1 -timeout 45m ./cmd/ailang-worldd/
go test -count=1 -timeout 45m -race -skip '^(TestCLIAgainstSeToolsDaemon|TestCLINoGenesisIsNoWorldHead|TestDemoSeedApprovalPacket|TestDemoSeedEndToEnd|TestDemoSeedManifestReferences|TestDemoSeedProofStage|TestDemoSeedReadTestCheck|TestDemoSeedRejectsToolReportRefusals|TestDemoSeedRosterKindMismatchRefuses|TestDemoSeedWhyNamedLinks|TestMarketingStillRoutes)$' ./cmd/ailang-worldd/
go test -count=1 -timeout 45m ./host/daemon/
go test -count=1 -timeout 45m -race ./host/daemon/
go test -count=1 -timeout 20m ./host/store/
go test -count=1 -timeout 20m -race ./host/store/
go test -count=1 -timeout 20m ./host/worktree/
go test -count=1 -timeout 20m -race ./host/worktree/
````

**PENDING-OUTSIDE**, M2a added cmd race budget, three pairs with uptime via the exact `race-cmd.sh` selector. No whole cmd or daemon comparisons ran in the planner lane.
 
````bash listener-witness
S="$HOME/.ailang/state/world-iter467/plan-scratch"
. "$S/env.sh"
cd "$S/st-M1"
PLAN_STICKY=1 TOOL_HOME="$S" short_run 1250 go test -count=1 -timeout 20m -v -run '^TestOperatorFinishRouteWorker$' ./cmd/ailang-worldd/
````

**PENDING-OUTSIDE**, three paired browser runs per stage and selector.

````text chrome-selectors
both stages: go test -count=1 -timeout 20m -v -run '^(TestConfirmPageConfirmsWithAPasskeyInChrome|TestConfirmPageShowsTheFinishPromptInChrome|TestFinishConfirmOnSurfaceInChrome|TestOperatorFinishWalkthroughInChrome|TestOperatorStartWalkthroughInChrome)$' ./cmd/ailang-worldd/
both stages: go test -count=1 -timeout 20m -v -run '^(TestSurfaceFollowChrome|TestSurfaceLiveChrome|TestWorkbenchLiveChromeDrill)$' ./host/daemon/
````

The Chrome selectors are inherited. `grep -rn WORLD_CHROME .github/` had zero matches with a firing positive control of 10 `go test` lines at `.github/workflows/ci.yml`. The script owns three paired local-browser trials per selector and stage. Chrome uses the temporary profiles allocated by those fixtures. The planner did not start a browser.

## 5. Branch traces and mutation gates

### 5.1 M1 — judge-465 classifier and carries

| ID | Diff anchor and exact named witness | State evidence |
|---|---|---|
| `j465-o3-nff-sha-dropped` | Exact judge replacement at `host/worktree/push.go:27` drops SHA equality from the non-fast-forward match. KILLED at `TestPushIsolatedDefinitiveRejection/non-fast-forward/wrong-sha`. Select `^TestPushIsolatedDefinitiveRejection$/^non-fast-forward$/^wrong-sha$`. | Wrong native SHA on the exact branch and reason, exit 1, non-nil untyped err. The repo HEAD, full local admin bytes and bare refs compare equal. No credentials, actions, registry, approval or GitHub log are inputs in this unit. |
| `s11i-nff-status-reason-must-die` | Change the exact comparison's reason at the same line. KILLED at `TestPushIsolatedDefinitiveRejection/non-fast-forward`. Select `^TestPushIsolatedDefinitiveRejection$/^non-fast-forward$`. | Exact SHA/branch native diagnostic and typed rejection, with the same unchanged local and remote state witness. |
| `s11i-nff-wrong-sha-must-live` | Comment-only edit. The wrong-SHA row passes. | Same real tool, positive branch setup and state observations. |
| `s11i-nff-wrong-sha-class-assert-removed` | Exact `o3` plus test-only deletion of the refusal-class comparison. The wrong-SHA row passes. | Non-vacuity control. The diagnostic and state witnesses are still in place. |
| `s11i-inherited-empty-review-route` | Drop ` || len(tree.Paths) == 0` at `cmd/ailang-worldd/operator_finish_manifest.go:33`. The named existing row is `TestOperatorFinishRouteWorker/card/restart-expired`. Whole-root selector `^TestOperatorFinishRouteWorker$`. **PENDING-OUTSIDE**, edited once, hash changed, compiled. | Direct guard witness of the judge's correction. The expiry helper checks exact class and worktree/catalogue refusal. Its before/after checks also cover the status, linked V3/receipt and effect trace. |

Both test rows execute real Git. The nominal exact pair is local `base` versus a remote branch already at `tip` and the command's attempted SHA is `base`. The wrong-SHA pair starts from the same real local and remote repositories. `PushIsolated` receives `tip`, while the fixture executable passes `base:refs/heads/world/rejection` to real Git on the same repo and same bare destination. `base` is the parent of `tip`. This yields the intended rejecting client status without rewriting stderr or inventing hook output. The wrapper is called by its explicit path under `t.TempDir`; Git hooks are disabled on the client invocation. [`host/worktree/push_test.go:147–225`, staged :227–234.]

````text real-git-diagnostics
! [rejected]        c7319ac253be450b4216306668964ba7e2fcd2c5 -> world/rejection (non-fast-forward)
! [rejected]        c7319ac253be450b4216306668964ba7e2fcd2c5 -> world/rejection (non-fast-forward)
````

Both lines are native exit 1 output. The wrong-SHA invocation’s outer attempted SHA was `be478af17e63bf6d4b263e4d18c152f30cff8556`.

**Empty-review correction.** Judge-465's historical `RouteWorker|ReadyRoute` result killed the existing guard omission in `card/restart-expired`, `readback/expired-pending` and `readback/expired`, all through the expectation at :101. The inherited `empty-review` unit is a fast selectable witness of this already pinned guard. The `signed-empty-preparation` uniqueness statement stays scoped to judge-465’s measured test sets. The S11h plan stays untouched.

**RouteWorker carry.** The exact historical filter is in `judge-stem-reproducer.txt`. A usable minimal reproducer uses the root and a second component `/^empty-review$`. Judge log counts re-derived here were 83 roots, 0 RouteWorker children, 0 card children and 0/9 draws for the historical selector. The full RouteWorker log had 1 root, 215 RouteWorker children and 30 card children, and the 9/9 assertion passed. An independent native Go probe copied the five load-bearing row names and draw counts. It produced five contributing rows and nine draws with the full root, and 0 rows and zero draws with either the minimal or the exact historical filter. These are counts from different fixtures. The base's real RouteWorker reaches a denied `httptest.NewServer` in the planner lane. Reproduce the three real readings via `route-order.sh` outside and keep the full-root selector for mutation and commit gates. The issue is the shared test-local counter and parent/child filter, so the existing nine-draw assertion remains intact.

````bash route-order-outside
S="$HOME/.ailang/state/world-iter467/plan-scratch"
/bin/bash "$S/route-order.sh" "$S/st-M1"
````

**UNINFORMATIVE UNDER SANDBOX** for `go test -count=1 -timeout 20m -v -run '^TestOperatorFinishRouteWorker$/^empty-review$' ./cmd/ailang-worldd/` and the same command with the historical value from the text fence. `route-order.sh` prints native exit codes and root/child counts outside. The recorded judge-465 log included the first failing assertion at `operator_finish_issue_test.go:221`, attributed to the parent via `t.Helper()`.

### 5.2 M2a — terminal predecessor evidence

All new M2a mutators are diff-anchored. Rows are in `TestOperatorFinishTerminalEvidence`. Each selector is `^TestOperatorFinishTerminalEvidence$/^STATE$/^ROW$`. Real migrations, a sealed operator proof from the shared signer, canonical V3 bytes and signed V3 consumption establish the precondition. Negative history is then injected using schema-valid rows after those genuine writes. The test asserts the exact conflict and byte-identical credentials store plus logical action/step/V3 state. The clock stays fixed across each before/after read, so all status inputs are the same. No fixture opens a World writer, worktree, remote or gh seam on these storage-only rows. The positive cross-action rows require the exact update and byte-equal unrelated action and all step/V3 evidence.

| Mutant | Exact row suffix | Effect and first attribution |
|---|---|---|
| `s11i-terminal-omits-label` | `expired/label` | Later label enters candidate selection, then write. |
| `s11i-terminal-omits-pull-request` | `expired/pull-request` | Later PR enters candidate selection, then write. |
| `s11i-terminal-omits-record` | `expired/record` | Later record enters candidate selection, then write. |
| `s11i-terminal-omits-cleanup` | `expired/cleanup` | Later cleanup enters candidate selection, then write. |
| `s11i-terminal-unscoped` | `expired/foreign-action` | Missing action correlation makes another episode's evidence block this expiry. |
| `s11i-expiry-ignores-later` | `expired/label` | Remove the shared new guard from the expiry selector/writer expression. |
| `s11i-failed-ignores-later` | `failed/label` | Remove the shared guard from the rejection writer only. |
| `s11i-failed-sibling-push` | `failed/push` | A double push reservation would let a different effect become untracked. |
| `s11i-failed-wrong-approval` | `failed/unlinked-approval` | Real different signed V3 approval exists with the supplied push identity. The linked request is still the original one. |
| `s11i-failed-non-approved` | `failed/approval-outcome` | After making the originally approved row superseded, the old decision pointer remains in the fixture. The outcome still has to be approved. |
| `s11i-failed-wrong-decision` | `failed/wrong-decision` | The attempted key and step agree with one another, but disagree with the linked approval's exact decision. |
| `s11i-terminal-comment-live` | `failed/foreign-action` | Lexically visible comment-only edit. Positive control still transitions only this action. |

The five selector-first failures in the omission/expiry arms are KILLED at their exact named row. They reach the earlier `conflicting effects selected for expiry` assertion. The correlation arm dies at its same-row earlier `foreign action affected expiry selection` assertion. The refusal-class rows around push use the existing typed v1/v2 difference and reject a sibling on exactly one action. No assertion from a previous test was weakened. `TestOperatorFinishAdmittedExpiry/admitted` and `TestFailOperatorFinishPush` remain separate existing positives on the original durable writes.

### 5.3 Equivalence, controls and outside fixture audit

| Pending row or leg | Concrete objects, refs and files |
|---|---|
| `s11i-inherited-empty-review-route`, `TestOperatorFinishRouteWorker/card/restart-expired` | Use the full route test. It starts a confined fixture child in `newFinishRoute`, creates a fixture worktree/branch and approved untracked file, clones the real repo as a bare remote and observes its HEAD, then builds a real daemon mux over the fixture World/credentials DBs. The signed prep at :325–342 creates the retained local Git commit at :463–472. The card rows get canonical bytes from the real freeze at :299–345 of issue_test, keeping commit, card and V3 row. `p.expiry` advances the injected clock to the actual card expiry, checks the literal QUICKSTART marker and restores state. The guard deliberately uses the now-clean retained worktree and doesn't read a committed outcome object for this refusal. |
| Whole RouteWorker/ReadyRoute acceptance and route-order probes | Same temp repos, TEST-only fixture token/profile, configured executable files, fake git/gh and actual fixture daemon. The remaining full-root readback `confirmFinishCard` (`operator_finish_readback_test.go:397–431`) persists the V3 request/decision via the mux and allowlists those two actual object paths in the runner stub. It does not merely substitute a SHA string for an object. The fake /v1/commit ack is sufficient only for the already-present checks/outcomes counts. Stage-two terminal guards consume the same canonical approved V3 row that `ReserveOperatorFinishPush` stored. Neither a hand-written remote SHA nor a present real user profile is required. |
| Browser suite, inherited only | Finish walkthrough uses the same rig and docs snippets, a virtual passkey from `fixture-sol`, then the real DOM `confirmHref`. Start walkthrough has its own temp World/store/base/fixture. Confirm-page browser fixtures create their own temp stores and canonical requests. Daemon surface/follow/workbench browser tests seed their own fixture log/files and allocate temporary profiles. `WORLD_CHROME` must point to an executable Chrome, Node is pinned and `WORLD_REQUIRE_PASSKEY_BROWSER=1` detects a skip. |
| Broker/verifygate | The driven-site subprocess test enumerates built-in fixture drivers and supplies the sentinel credential itself. Its dry-run publisher uses temp httptest validation, so the complete coverage is outside. Whole verifygate/broker use existing pristine runner fixtures and pinned binaries. Stage code adds no subprocess driver or executable dependency. |

M1's denied route root in the first instrumentation attempt was **UNINFORMATIVE UNDER SANDBOX**. The final mutation runner defaults to sandbox mode, checks count and SHA-256, compiles the pending arm, writes `PENDING-OUTSIDE`, and does not attempt another listener in this lane. When the controller executes outside, the same arm must be KILLED at its actually printed child label. Raw denial diagnostics are evidence of the sandbox restriction only.

````bash named-outside
S="$HOME/.ailang/state/world-iter467/plan-scratch"
PLAN_MUTATION_MODE=outside /bin/bash "$S/named-mutants.sh" "$S/st-M1" "$S/rt-ctl-mutants-M1" M1 "$S/named-mutant-ids-M1.txt"
PLAN_MUTATION_MODE=outside /bin/bash "$S/named-mutants.sh" "$S/st-M2a" "$S/rt-ctl-mutants-M2a" M2a "$S/named-mutant-ids-M2a.txt"
````

For the inherited pending row the actual named test command on the isolated mutant overlay is `go test -v -count=1 -timeout 11m -run '^TestOperatorFinishRouteWorker$' ./cmd/ailang-worldd/`. M1 has no new loopback mutant. Both stage ledgers repeat the pending inherited row so the final tree retains it.

### 5.4 Existing tests and helpers edited

| Stage | Existing test file | Change | Required prior checks retained |
|---|---|---|---|
| M1 | `host/worktree/push_test.go`, `TestPushIsolatedDefinitiveRejection` | Positive non-fast-forward case now also checks the exact source SHA, branch and exit 1, plus independent `wrong-sha` case. | Existing typed class, diagnostic, local admin, HEAD and bare ref comparisons. Other cases unedited. |
| M2a | None | New store test file with its own fixture helper using existing signer and store APIs. | Existing expiry/rejection/drift suites run through the same sources. |

Every commit-creating git command in the touched test file is explicit. At base `host/worktree/push_test.go:39,41,51` use `commit --allow-empty … base`, `commit --allow-empty … remote tip`, and `commit … diverged`. Lines :89 and :91 use `commit --allow-empty … base` and `… tip`. The classifier helper uses `commit --allow-empty … base` at :166 and `… tip` at :168, and `commit-tree tree -p tip -m remote-only` at :254–255. Each passes `-c user.name=Fixture -c user.email=fixture@invalid`. There are zero new commit-creating calls. The inherited outside readback branch helper passes those flags at `operator_finish_readback_test.go:221`, and the inherited route foreign HEAD fixture does so at `operator_finish_route_test.go:417–418`. The guarded production `commit-tree` reached through a fixture sets author/committer identity in the existing isolated env at `operator_finish_tree.go:347–370`.

### 5.5 Stem selectors and asset inventories

`stem-inventory.py` derives the lists from the cumulative changed paths and detected QUICKSTART, golden/CSP/assets, card.js/app.js, status and argv readers. The fabricated `TestEpisodeFinishFabricatedS11i` is MISSING and an actual daemon finish test is its positive control. `stem-list.txt` is the controller's package/name inventory. The outside gate runs the full inventory on each stage. The executor runs the sandbox-safe subset. Route roots are run on their own full selectors in the pinned cmd leg. Chrome tests are executed in the three-pair browser leg. This avoids the judge’s historical slash-filter failure and still visits every selector. The load-sensitive revoke witness maintains its baseline treatment.

````text stem-inventory-M1
FILE host/worktree/push_test.go TestPushIsolatedAppliesConfigAndNeverForces TestPushIsolatedDefinitiveRejection TestPushIsolatedPassesAllowlistedEnv TestPushLocalNeverForces
NEGATIVE TestEpisodeFinishFabricatedS11i MISSING
SELECT cmd/ailang-worldd TestCLICredentialWriterSites|TestConfirmPageConfirmsWithAPasskeyInChrome|TestConfirmPageShowsTheFinishPromptInChrome|TestDemoPublishManifestAbsent|TestDemoSeedApprovalBudgetControl|TestDemoSeedApprovalControls|TestDemoSeedApprovalPacket|TestDemoSeedAuthenticatedCommits|TestDemoSeedCommitFailures|TestDemoSeedEndToEnd|TestDemoSeedHelpPreparation|TestDemoSeedM4bBoundaryControls|TestDemoSeedManifestReferences|TestDemoSeedPacketControls|TestDemoSeedPacketObjectControls|TestDemoSeedPreflightRefusals|TestDemoSeedProofStage|TestDemoSeedReadTestCheck|TestDemoSeedRejectsToolReportRefusals|TestDemoSeedRequiredIdentities|TestDemoSeedRosterKindMismatchRefuses|TestDemoSeedRosterPageControls|TestDemoSeedToolGuardControls|TestDemoSeedWhyNamedLinks|TestEpisodeFinishBytesAC8|TestEpisodeFinishCredentialsMismatch|TestEpisodeFinishDeclineAC7|TestEpisodeFinishDispatchAC9AC11AC12|TestEpisodeFinishOutcomesAC10|TestEpisodeFinishProtected|TestEpisodeFinishRecordFailureKeepsSession|TestEpisodeFinishRevokeFailureF10|TestFinishConfirmOnSurfaceInChrome|TestFinishProductionGHArgv|TestFinishProductionGHIdentity|TestFinishPromptIsTheGolden|TestFinishRepository|TestFinishRevokeSessionIDs|TestMarketingDocumentedServeSelectsStill|TestOperatorFakePresetEligibility|TestOperatorFileAllowanceOrigin|TestOperatorFilePublicationAdmission|TestOperatorFileReadbackMetadata|TestOperatorFilesReconcile|TestOperatorFinishCardState|TestOperatorFinishCleanupCredentialFreeze|TestOperatorFinishCleanupFences|TestOperatorFinishPushChildLock|TestOperatorFinishReadyRoute|TestOperatorFinishRouteWorker|TestOperatorFinishSuccessorAdmissionRefused|TestOperatorFinishWalkthroughInChrome|TestOperatorMintRecovery|TestOperatorMintRecoveryArgs|TestOperatorMintRecoveryLockedRead|TestOperatorMintTokenReadback|TestOperatorProductionDeadlines|TestOperatorStartCollisions|TestOperatorStartOnce|TestOperatorStartWalkthroughInChrome|TestOperatorWorktreeDispositionCAS|TestOperatorWorktreeWindow|TestProfileInitAilangAndLifecycle|TestProfileInitGoRepo|TestProfileInitHelp|TestProfileInitPackageJSON|TestProfileInitPythonUvRepo|TestProfileInitQuickstartLineMatchesTheCLI|TestProfileInitRefusals|TestProfileInitShapesMatchTheMeasuredProfiles|TestProfileInitWritesNothingWhenACommandIsNotInItsToolchain|TestProfileInitWritesOnceExclusively|TestQuickstartAttendedStepsBoxMatchesSection9|TestQuickstartRunnerMintRecovery|TestQuickstartSection10FlagsMatchTheCLI|TestQuickstartSection11FlagsMatchTheCLI|TestQuickstartSection18CardMatchesThePage|TestQuickstartSection18FlagsMatchTheCLI|TestQuickstartSection19MatchesTheBar|TestQuickstartSection20MatchesTheFinishFlag|TestQuickstartSection22RunsVerbatim|TestQuickstartSection9FlagsMatchTheCLI|TestQuickstartServiceSectionMatchesTheCLIHelp|TestRunnerPathRefusalClasses|TestServeExamplesDirDefault|TestServeExecFlagsReachTheDaemonConfig|TestServeRunCapsFlags|TestSessionMintGrantsExpireWithTheSession|TestSessionRevokeByEpisode|TestSessionRootBudgets
SELECT host/appmanifest TestNarrowGrants|TestParseIsClosed|TestReadCatalog|TestShippedExampleIsValid|TestValidateRefusals
SELECT host/broker TestQuickstartProtectedContract|TestQuickstartSection10ProfilesLoad
SELECT host/daemon TestAGUIBudgetDerivation|TestAGUIClientDisconnectReturns|TestAGUIEntryValueEqualsLogRoute|TestAGUIGlobalCap|TestAGUIGoldenRun|TestAGUIInputErrors|TestAGUIQuickstartControl|TestAGUIRESTGapCrossed|TestAGUIReadPostureMatchesLog|TestAGUIReadStoreSeam|TestAGUIRejectsGET|TestAGUIResumeExact|TestAGUISeesDirectStoreCommit|TestAGUISeveranceResumable|TestAGUIShutdownEndsRuns|TestAGUISlowBodyNeverTruncates|TestAGUISlowReaderCutIsResumable|TestAGUIStockClientStateResume|TestAGUIStoreErrorIsRunError|TestApprovalRoutesRefuseForeignHost|TestApprovalRoutesRegistered|TestApprovePageRoutes|TestConfirmPageAssetsServed|TestConfirmRoutesRegistered|TestConfirmationCardServed|TestConfirmationLinksRequireVerifiedEpisodeAndRecordedFinish|TestDaemonCallerInventoryAliasControl|TestDaemonCredentialWriterSites|TestDaemonDependencyAllowlist|TestDecidePageAssets|TestDecidePageFieldTable|TestEpisodeFinishApproveRefusesRecord|TestEpisodeFinishAuthorizationPrecedesBody|TestEpisodeFinishOperatorProofAC11|TestEpisodeFinishOperatorProofExpiryBoundary|TestEpisodeFinishRecordRechecksScopeExpiry|TestEpisodeFinishRecordReuseAndSingleUse|TestEpisodeFinishScopeExpiry|TestEpisodeFinishTerminalApprovalReuse|TestExecStartupRefusalTable|TestMCPAmbientExportsAbsent|TestMCPCrossSurfaceExactSet|TestMCPQuickstartPayloadsVerbatim|TestMCPToolsListMatchesAgentCard|TestOperatorAdmissionHTTP|TestOperatorCardAssets|TestOperatorConfirmHTTP|TestOperatorConfirmProjection|TestOperatorConfirmationAdmissionNeighbours|TestOperatorFinishAdmission|TestOperatorFinishCardRejectsForeignPRLink|TestOperatorFinishLinkedCard|TestOperatorLinksProjection|TestOperatorReplayConflicts|TestOperatorReviewRefusesForgedCatalogue|TestQuickstartDecisionPacketSection|TestRequestsJSONConfirmations|TestRequestsJSONConfirmationsGolden|TestSeToolsA2AEndToEnd|TestSeToolsA2APostEffectFailureIsMapped|TestSeToolsE2EBinaryVersions|TestSeToolsExamplesSearchWithoutCorpusRefuses|TestSeToolsMCPEndToEnd|TestSeToolsMCPPostEffectFailureIsLogged|TestSeToolsMCPVisibilityFollowsGrants|TestSeToolsModuleRootResolvesBareImports|TestSeToolsPackageCacheResolvesRegistryImports|TestSeToolsQuickstartPayloadsVerbatim|TestSeToolsSurfaceTaggedInLog|TestSeToolsWorkspaceExecWithoutProfileRefuses|TestSurfaceAppRoutes|TestSurfaceFollowChrome|TestSurfaceFontRoute|TestSurfaceLiveChrome|TestSurfaceModelLiveCursor|TestSurfacePage|TestSurfaceScriptRoute|TestSurfaceSecurityHeaders|TestSurfaceVerbOutcomes|TestWorkbenchLiveChromeDrill|TestWorkbenchLiveQuickstartControl|TestWorkbenchPacketEvidenceOnlyThroughRowOneOhFive|TestWorkbenchPacketRefusals|TestWorkbenchPacketValidated|TestWorkspaceExecEpisodeSelectsItsProfile
SELECT host/store TestCommitFinishRecord|TestNoNewDeadlineFreeStoreReads|TestOperatorActionLifecycleLaw|TestOperatorDerivationLaws|TestOperatorFinishPushStatus|TestOperatorSchema10|TestOperatorSchema10Constraints|TestProductionContextRoots|TestProductionGoSurface|TestStoreDeadlineGuardDynamic|TestStoreSurfaceTakesContext
SELECT host/surfacepage TestAddressHintsArePinned|TestConfirmCardGolden|TestConfirmPageAssets|TestConfirmPageFailsClosed|TestConfirmPageFieldTable|TestConfirmPageMessage|TestConfirmPageRendersText|TestConfirmPageShowsRefusals|TestConfirmPageStates|TestConfirmPageSubmitsAPasskey|TestConfirmPageSubmitsAnSSHSIG|TestGlyphsSevenBranes|TestHeadCameraUsesTimelineGeometry|TestHistoricalHeadSliceRetainsTheScene|TestLayoutDeterministic|TestLayoutGolden|TestLayoutRigFacts|TestLinksAndBadges|TestNeedsYouConfirmationEmbeddedNewline|TestNeedsYouConfirmationsNonArray|TestNeedsYouListsConfirmations|TestNeedsYouListsDecisions|TestOperatorBarStartReview|TestOperatorCardLinkAllowlist|TestOperatorCardStatusDisconnected|TestOperatorDuplicateTap|TestOperatorFinishBarReview|TestOperatorLinkAllowlist|TestOperatorLiteralTask|TestOperatorOtherVerbParity|TestOperatorPanelLatest|TestOperatorPanelNetwork|TestOperatorReconnect|TestPreviewScriptMatchesEmbeddedBundle|TestRelativeTimeBoundaries|TestSurfaceAppFollow|TestSurfaceAppMatchesWorkingCopy|TestSurfaceAppNoRootAttributeSelector|TestSurfaceAppPure|TestSurfaceAppShellAssembly|TestSurfaceAppTextIsSelectable|TestSurfaceAppVerbs|TestSurfaceDisplayTitle|TestSurfaceModelDeterministic|TestSurfaceModelGolden|TestSurfaceModelRules|TestSurfaceModelTitles|TestSurfaceModelToday|TestSurfaceStackModelGolden|TestSurfaceStackModelRules|TestVerbDecidePrefixBoundary
SELECT host/worktree TestPushIsolatedAppliesConfigAndNeverForces|TestPushIsolatedDefinitiveRejection|TestPushIsolatedPassesAllowlistedEnv|TestPushLocalNeverForces
````

````text stem-inventory-M2a
FILE host/store/operator_finish_card.go TestCommitFinishRecord TestFailOperatorFinishPush TestNextOperatorFinishCard TestOperatorFinishAdmittedExpiry TestOperatorFinishCardExpiry TestOperatorFinishCardLink TestOperatorFinishCleanupCAS TestOperatorFinishCompletedLaunch TestOperatorFinishExpiryDispatchRace TestOperatorFinishLinkedCard TestOperatorFinishLinkedCardSchema9 TestOperatorFinishPushDispatch TestOperatorFinishPushReservation TestOperatorFinishPushStatus TestOperatorFinishReadiness TestOperatorFinishRemoteSteps TestOperatorFinishTerminalEvidence TestPutLinkedVerbRequest
FILE host/store/operator_finish_push.go TestCommitFinishRecord TestFailOperatorFinishPush TestNextOperatorFinishCard TestOperatorFinishAdmittedExpiry TestOperatorFinishCardExpiry TestOperatorFinishCardLink TestOperatorFinishCleanupCAS TestOperatorFinishCompletedLaunch TestOperatorFinishExpiryDispatchRace TestOperatorFinishLinkedCard TestOperatorFinishLinkedCardSchema9 TestOperatorFinishPushDispatch TestOperatorFinishPushReservation TestOperatorFinishPushStatus TestOperatorFinishReadiness TestOperatorFinishRemoteSteps TestOperatorFinishTerminalEvidence TestPutLinkedVerbRequest
FILE host/store/operator_finish_terminal_test.go TestCommitFinishRecord TestFailOperatorFinishPush TestNextOperatorFinishCard TestOperatorFinishAdmittedExpiry TestOperatorFinishCardExpiry TestOperatorFinishCardLink TestOperatorFinishCleanupCAS TestOperatorFinishCompletedLaunch TestOperatorFinishExpiryDispatchRace TestOperatorFinishLinkedCard TestOperatorFinishLinkedCardSchema9 TestOperatorFinishPushDispatch TestOperatorFinishPushReservation TestOperatorFinishPushStatus TestOperatorFinishReadiness TestOperatorFinishRemoteSteps TestOperatorFinishTerminalEvidence TestPutLinkedVerbRequest
FILE host/worktree/push_test.go TestPushIsolatedAppliesConfigAndNeverForces TestPushIsolatedDefinitiveRejection TestPushIsolatedPassesAllowlistedEnv TestPushLocalNeverForces
NEGATIVE TestEpisodeFinishFabricatedS11i MISSING
SELECT cmd/ailang-worldd TestCLICredentialWriterSites|TestConfirmPageConfirmsWithAPasskeyInChrome|TestConfirmPageShowsTheFinishPromptInChrome|TestDemoPublishManifestAbsent|TestDemoSeedApprovalBudgetControl|TestDemoSeedApprovalControls|TestDemoSeedApprovalPacket|TestDemoSeedAuthenticatedCommits|TestDemoSeedCommitFailures|TestDemoSeedEndToEnd|TestDemoSeedHelpPreparation|TestDemoSeedM4bBoundaryControls|TestDemoSeedManifestReferences|TestDemoSeedPacketControls|TestDemoSeedPacketObjectControls|TestDemoSeedPreflightRefusals|TestDemoSeedProofStage|TestDemoSeedReadTestCheck|TestDemoSeedRejectsToolReportRefusals|TestDemoSeedRequiredIdentities|TestDemoSeedRosterKindMismatchRefuses|TestDemoSeedRosterPageControls|TestDemoSeedToolGuardControls|TestDemoSeedWhyNamedLinks|TestEpisodeFinishBytesAC8|TestEpisodeFinishCredentialsMismatch|TestEpisodeFinishDeclineAC7|TestEpisodeFinishDispatchAC9AC11AC12|TestEpisodeFinishOutcomesAC10|TestEpisodeFinishProtected|TestEpisodeFinishRecordFailureKeepsSession|TestEpisodeFinishRevokeFailureF10|TestFinishConfirmOnSurfaceInChrome|TestFinishProductionGHArgv|TestFinishProductionGHIdentity|TestFinishPromptIsTheGolden|TestFinishRepository|TestFinishRevokeSessionIDs|TestMarketingDocumentedServeSelectsStill|TestOperatorFakePresetEligibility|TestOperatorFileAllowanceOrigin|TestOperatorFilePublicationAdmission|TestOperatorFileReadbackMetadata|TestOperatorFilesReconcile|TestOperatorFinishCardState|TestOperatorFinishCleanupCredentialFreeze|TestOperatorFinishCleanupFences|TestOperatorFinishPushChildLock|TestOperatorFinishReadyRoute|TestOperatorFinishRouteWorker|TestOperatorFinishSuccessorAdmissionRefused|TestOperatorFinishWalkthroughInChrome|TestOperatorMintRecovery|TestOperatorMintRecoveryArgs|TestOperatorMintRecoveryLockedRead|TestOperatorMintTokenReadback|TestOperatorProductionDeadlines|TestOperatorStartCollisions|TestOperatorStartOnce|TestOperatorStartWalkthroughInChrome|TestOperatorWorktreeDispositionCAS|TestOperatorWorktreeWindow|TestProfileInitAilangAndLifecycle|TestProfileInitGoRepo|TestProfileInitHelp|TestProfileInitPackageJSON|TestProfileInitPythonUvRepo|TestProfileInitQuickstartLineMatchesTheCLI|TestProfileInitRefusals|TestProfileInitShapesMatchTheMeasuredProfiles|TestProfileInitWritesNothingWhenACommandIsNotInItsToolchain|TestProfileInitWritesOnceExclusively|TestQuickstartAttendedStepsBoxMatchesSection9|TestQuickstartRunnerMintRecovery|TestQuickstartSection10FlagsMatchTheCLI|TestQuickstartSection11FlagsMatchTheCLI|TestQuickstartSection18CardMatchesThePage|TestQuickstartSection18FlagsMatchTheCLI|TestQuickstartSection19MatchesTheBar|TestQuickstartSection20MatchesTheFinishFlag|TestQuickstartSection22RunsVerbatim|TestQuickstartSection9FlagsMatchTheCLI|TestQuickstartServiceSectionMatchesTheCLIHelp|TestRunnerPathRefusalClasses|TestServeExamplesDirDefault|TestServeExecFlagsReachTheDaemonConfig|TestServeRunCapsFlags|TestSessionMintGrantsExpireWithTheSession|TestSessionRevokeByEpisode|TestSessionRootBudgets
SELECT host/appmanifest TestNarrowGrants|TestParseIsClosed|TestReadCatalog|TestShippedExampleIsValid|TestValidateRefusals
SELECT host/broker TestQuickstartProtectedContract|TestQuickstartSection10ProfilesLoad
SELECT host/daemon TestAGUIBudgetDerivation|TestAGUIClientDisconnectReturns|TestAGUIEntryValueEqualsLogRoute|TestAGUIGlobalCap|TestAGUIGoldenRun|TestAGUIInputErrors|TestAGUIQuickstartControl|TestAGUIRESTGapCrossed|TestAGUIReadPostureMatchesLog|TestAGUIReadStoreSeam|TestAGUIRejectsGET|TestAGUIResumeExact|TestAGUISeesDirectStoreCommit|TestAGUISeveranceResumable|TestAGUIShutdownEndsRuns|TestAGUISlowBodyNeverTruncates|TestAGUISlowReaderCutIsResumable|TestAGUIStockClientStateResume|TestAGUIStoreErrorIsRunError|TestApprovalRoutesRefuseForeignHost|TestApprovalRoutesRegistered|TestApprovePageRoutes|TestConfirmPageAssetsServed|TestConfirmRoutesRegistered|TestConfirmationCardServed|TestConfirmationLinksRequireVerifiedEpisodeAndRecordedFinish|TestDaemonCallerInventoryAliasControl|TestDaemonCredentialWriterSites|TestDaemonDependencyAllowlist|TestDecidePageAssets|TestDecidePageFieldTable|TestEpisodeFinishApproveRefusesRecord|TestEpisodeFinishAuthorizationPrecedesBody|TestEpisodeFinishOperatorProofAC11|TestEpisodeFinishOperatorProofExpiryBoundary|TestEpisodeFinishRecordRechecksScopeExpiry|TestEpisodeFinishRecordReuseAndSingleUse|TestEpisodeFinishScopeExpiry|TestEpisodeFinishTerminalApprovalReuse|TestExecStartupRefusalTable|TestMCPAmbientExportsAbsent|TestMCPCrossSurfaceExactSet|TestMCPQuickstartPayloadsVerbatim|TestMCPToolsListMatchesAgentCard|TestOperatorAdmissionHTTP|TestOperatorCardAssets|TestOperatorConfirmHTTP|TestOperatorConfirmProjection|TestOperatorConfirmationAdmissionNeighbours|TestOperatorFinishAdmission|TestOperatorFinishCardRejectsForeignPRLink|TestOperatorFinishLinkedCard|TestOperatorLinksProjection|TestOperatorReplayConflicts|TestOperatorReviewRefusesForgedCatalogue|TestQuickstartDecisionPacketSection|TestRequestsJSONConfirmations|TestRequestsJSONConfirmationsGolden|TestSeToolsA2AEndToEnd|TestSeToolsA2APostEffectFailureIsMapped|TestSeToolsE2EBinaryVersions|TestSeToolsExamplesSearchWithoutCorpusRefuses|TestSeToolsMCPEndToEnd|TestSeToolsMCPPostEffectFailureIsLogged|TestSeToolsMCPVisibilityFollowsGrants|TestSeToolsModuleRootResolvesBareImports|TestSeToolsPackageCacheResolvesRegistryImports|TestSeToolsQuickstartPayloadsVerbatim|TestSeToolsSurfaceTaggedInLog|TestSeToolsWorkspaceExecWithoutProfileRefuses|TestSurfaceAppRoutes|TestSurfaceFollowChrome|TestSurfaceFontRoute|TestSurfaceLiveChrome|TestSurfaceModelLiveCursor|TestSurfacePage|TestSurfaceScriptRoute|TestSurfaceSecurityHeaders|TestSurfaceVerbOutcomes|TestWorkbenchLiveChromeDrill|TestWorkbenchLiveQuickstartControl|TestWorkbenchPacketEvidenceOnlyThroughRowOneOhFive|TestWorkbenchPacketRefusals|TestWorkbenchPacketValidated|TestWorkspaceExecEpisodeSelectsItsProfile
SELECT host/store TestCommitFinishRecord|TestFailOperatorFinishPush|TestNextOperatorFinishCard|TestNoNewDeadlineFreeStoreReads|TestOperatorActionLifecycleLaw|TestOperatorDerivationLaws|TestOperatorFinishAdmittedExpiry|TestOperatorFinishCardExpiry|TestOperatorFinishCardLink|TestOperatorFinishCleanupCAS|TestOperatorFinishCompletedLaunch|TestOperatorFinishExpiryDispatchRace|TestOperatorFinishLinkedCard|TestOperatorFinishLinkedCardSchema9|TestOperatorFinishPushDispatch|TestOperatorFinishPushReservation|TestOperatorFinishPushStatus|TestOperatorFinishReadiness|TestOperatorFinishRemoteSteps|TestOperatorFinishTerminalEvidence|TestOperatorSchema10|TestOperatorSchema10Constraints|TestProductionContextRoots|TestProductionGoSurface|TestPutLinkedVerbRequest|TestStoreDeadlineGuardDynamic|TestStoreSurfaceTakesContext
SELECT host/surfacepage TestAddressHintsArePinned|TestConfirmCardGolden|TestConfirmPageAssets|TestConfirmPageFailsClosed|TestConfirmPageFieldTable|TestConfirmPageMessage|TestConfirmPageRendersText|TestConfirmPageShowsRefusals|TestConfirmPageStates|TestConfirmPageSubmitsAPasskey|TestConfirmPageSubmitsAnSSHSIG|TestGlyphsSevenBranes|TestHeadCameraUsesTimelineGeometry|TestHistoricalHeadSliceRetainsTheScene|TestLayoutDeterministic|TestLayoutGolden|TestLayoutRigFacts|TestLinksAndBadges|TestNeedsYouConfirmationEmbeddedNewline|TestNeedsYouConfirmationsNonArray|TestNeedsYouListsConfirmations|TestNeedsYouListsDecisions|TestOperatorBarStartReview|TestOperatorCardLinkAllowlist|TestOperatorCardStatusDisconnected|TestOperatorDuplicateTap|TestOperatorFinishBarReview|TestOperatorLinkAllowlist|TestOperatorLiteralTask|TestOperatorOtherVerbParity|TestOperatorPanelLatest|TestOperatorPanelNetwork|TestOperatorReconnect|TestPreviewScriptMatchesEmbeddedBundle|TestRelativeTimeBoundaries|TestSurfaceAppFollow|TestSurfaceAppMatchesWorkingCopy|TestSurfaceAppNoRootAttributeSelector|TestSurfaceAppPure|TestSurfaceAppShellAssembly|TestSurfaceAppTextIsSelectable|TestSurfaceAppVerbs|TestSurfaceDisplayTitle|TestSurfaceModelDeterministic|TestSurfaceModelGolden|TestSurfaceModelRules|TestSurfaceModelTitles|TestSurfaceModelToday|TestSurfaceStackModelGolden|TestSurfaceStackModelRules|TestVerbDecidePrefixBoundary
SELECT host/worktree TestPushIsolatedAppliesConfigAndNeverForces|TestPushIsolatedDefinitiveRejection|TestPushIsolatedPassesAllowlistedEnv|TestPushLocalNeverForces
````

### 5.6 Named mutation ledger

````text named-ledger
M1
MUTANT_PARSER_CONTROL TestMutantPositive/row
j465-o3-nff-sha-dropped KILLED TestPushIsolatedDefinitiveRejection/non-fast-forward/wrong-sha
s11i-nff-wrong-sha-must-live SURVIVED TestPushIsolatedDefinitiveRejection/non-fast-forward/wrong-sha
s11i-nff-wrong-sha-class-assert-removed SURVIVED TestPushIsolatedDefinitiveRejection/non-fast-forward/wrong-sha
s11i-nff-status-reason-must-die KILLED TestPushIsolatedDefinitiveRejection/non-fast-forward
s11i-inherited-empty-review-route PENDING-OUTSIDE TestOperatorFinishRouteWorker/card/restart-expired
UNEXPECTED 0
ALL_DONE

M2a
MUTANT_PARSER_CONTROL TestMutantPositive/row
j465-o3-nff-sha-dropped KILLED TestPushIsolatedDefinitiveRejection/non-fast-forward/wrong-sha
s11i-nff-wrong-sha-must-live SURVIVED TestPushIsolatedDefinitiveRejection/non-fast-forward/wrong-sha
s11i-nff-wrong-sha-class-assert-removed SURVIVED TestPushIsolatedDefinitiveRejection/non-fast-forward/wrong-sha
s11i-nff-status-reason-must-die KILLED TestPushIsolatedDefinitiveRejection/non-fast-forward
s11i-inherited-empty-review-route PENDING-OUTSIDE TestOperatorFinishRouteWorker/card/restart-expired
ATTRIBUTION s11i-terminal-omits-label earlier assertion in TestOperatorFinishTerminalEvidence/expired/label: conflicting effects selected for expiry
s11i-terminal-omits-label KILLED TestOperatorFinishTerminalEvidence/expired/label
ATTRIBUTION s11i-terminal-omits-pull-request earlier assertion in TestOperatorFinishTerminalEvidence/expired/pull-request: conflicting effects selected for expiry
s11i-terminal-omits-pull-request KILLED TestOperatorFinishTerminalEvidence/expired/pull-request
ATTRIBUTION s11i-terminal-omits-record earlier assertion in TestOperatorFinishTerminalEvidence/expired/record: conflicting effects selected for expiry
s11i-terminal-omits-record KILLED TestOperatorFinishTerminalEvidence/expired/record
ATTRIBUTION s11i-terminal-omits-cleanup earlier assertion in TestOperatorFinishTerminalEvidence/expired/cleanup: conflicting effects selected for expiry
s11i-terminal-omits-cleanup KILLED TestOperatorFinishTerminalEvidence/expired/cleanup
ATTRIBUTION s11i-terminal-unscoped earlier assertion in TestOperatorFinishTerminalEvidence/expired/foreign-action: foreign action affected expiry selection
s11i-terminal-unscoped KILLED TestOperatorFinishTerminalEvidence/expired/foreign-action
ATTRIBUTION s11i-expiry-ignores-later earlier assertion in TestOperatorFinishTerminalEvidence/expired/label: conflicting effects selected for expiry
s11i-expiry-ignores-later KILLED TestOperatorFinishTerminalEvidence/expired/label
s11i-failed-ignores-later KILLED TestOperatorFinishTerminalEvidence/failed/label
s11i-failed-sibling-push KILLED TestOperatorFinishTerminalEvidence/failed/push
s11i-failed-wrong-approval KILLED TestOperatorFinishTerminalEvidence/failed/unlinked-approval
s11i-failed-non-approved KILLED TestOperatorFinishTerminalEvidence/failed/approval-outcome
s11i-failed-wrong-decision KILLED TestOperatorFinishTerminalEvidence/failed/wrong-decision
s11i-terminal-comment-live SURVIVED TestOperatorFinishTerminalEvidence/failed/foreign-action
UNEXPECTED 0
ALL_DONE
````

All disposition lines carry exact Go test names. Entry and diagnostic text, selector strings, count=1, original and revised hashes, controls and refusal attributions are logged in `rt-named-final-M1/ledger` and `rt-named-final-M2a/ledger` (under `plan-scratch`). These are cumulative. The earlier-assertion attribution is recorded in the ledger for the same-row failures. Outside runs publish equivalent ledgers under the printed `OUTSIDE_LOGS` path. Any named survivor expected to die, instrument failure, or failing unmutated control stops the outside gate.

## 6. Files, guards and gate scripts

The committed paths are the two plan files and the scoped stage paths in §1.2. Testing tools, stage exports, rehearsal and raw logs are under `$HOME/.ailang/state/world-iter467/plan-scratch/`. The short-lived `g.*` test roots use the adjacent iteration directory to meet the 60-character absolute path cap. The printed lengths were 58/58/58 normally and 60/58/58 with a 1777 ancestor. Tool pins are set by `env.sh` plus a fresh isolated AILANG cache and state per command. These commands use the archive tree and their own temp repositories, tool paths and DBs.

| Guard | M1 planner rc | M2a planner rc | Reading |
|---|---:|---:|---|
| gofmt | 0 | 0 | Zero formatted-file output |
| go build ./... | 0 | 0 | Stage build |
| test compile, `go test -run '^$'` | 0 | 0 | Changed packages |
| vet native | 0 | 0 | Changed packages |
| vet GOOS=linux | 0 | 0 | Changed packages |
| production, caller and asset census | 0 | 0 | Snapshot path and digest equality gates with firing controls |
| whole verifygate | 77 | 77 | UNINFORMATIVE UNDER SANDBOX, §4 outside |
| whole broker | 77 | 77 | UNINFORMATIVE UNDER SANDBOX, §4 outside |
| broker driven/scrubbed-site test | 77 | 77 | UNINFORMATIVE UNDER SANDBOX, §4 outside |
| whole lawratchet | 0 | 0 | `go test -count=1 -timeout 20m ./host/lawratchet/` |
| lifecycle drift | 0 | 0 | `TestOperatorActionLifecycleLaw` |
| derivation drift | 0 | 0 | `TestOperatorDerivationLaws` |
| semantic-share --check | 0 | 0 | Compared to ratchet lock |
| semantic-share arms | 0 | 0 | Isolated copy |
| verify_ail with pinned AILANG_BIN | 0 | 0 | 16 identities, 42 named tests, 594 SeTools named tests |
| Go safe focused acceptance | 0 | 0 | `ACCEPT_OK <M> fast` |
| Named mutations | 0 | 0 | `UNEXPECTED 0` including the compiled pending row |
| Whole changed host/store and host/worktree | — | 0 | 27.919 and 11.520 test package seconds, run concurrently on one Go command |

The local aggregate `commit-guards.sh` exits 1 on the three status-77 guards. `gates.sh ... local` checks those exact rc values and the other greens. The controller's aggregate requires every guard to return 0 after its recorded-baseline comparison. It runs each guard even following a failure and prints `NOT-RUN` for missing files. Each guard has one current-run `.rc`.

````text bash-3.2-rehearsals
SHELL_LOGS /Users/voightkampff/.ailang/state/world-iter467/plan-scratch/rt-shell.swVbdS
BASH_VERSION 3.2.57(1)-release
accept.sh-syntax	0
apply-extracted.sh-syntax	0
apply.sh-syntax	0
base-probes.sh-syntax	0
callers.sh-syntax	0
commit-M1.sh-syntax	0
commit-M2a.sh-syntax	0
commit-guards.sh-syntax	0
env.sh-syntax	0
filter-probe.sh-syntax	0
gates.sh-syntax	0
measure.sh-syntax	0
named-mutants.sh-syntax	0
numstat.sh-syntax	0
outside.sh-syntax	0
race-cmd.sh-syntax	0
race-safe.sh-syntax	0
route-order.sh-syntax	0
rt-shell-rehearse.sh-syntax	0
selectors.sh-syntax	0
snapshot.sh-syntax	0
source-rehearsal	0
commit-M1-outside-dry	0
outside-M1-focused-dry	0
outside-M1-whole-dry	0
outside-M1-chrome-dry	0
numstat-M1	0
commit-M2a-outside-dry	0
outside-M2a-focused-dry	0
outside-M2a-whole-dry	0
outside-M2a-chrome-dry	0
numstat-M2a	0
route-order-dry	0
race-cmd-dry	0
ALL_DONE
````

````text scripts-executed
base-probes.sh      0
callers.sh M1       0
callers.sh M2a      0
gates.sh M1         0
gates.sh M2a        0
filter-probe.sh     0
race-safe.sh        0
accept.sh fast      0 both stages
named-mutants.sh    0 both stages, sandbox mode
commit-guards.sh    1 both stages, local mode, per-guard rc above
commit-M1           0 shell rehearsal, outside gate pending
commit-M2a          0 shell rehearsal, outside gate pending
outside.sh          0 focused/whole/chrome shell rehearsal, real modes pending
route-order.sh      0 shell rehearsal, real-root measurements pending
race-cmd.sh         0 shell rehearsal, real-route race readings pending
snapshot.sh         0 both stages
apply               see §7
````

````bash env.sh
STATE="$HOME/.ailang/state/world-iter467"
S="$STATE/plan-scratch"
B=f22cecf237aa2a69e2357d2fbb97eeb0c6899fcc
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
BROKER_SUBPROCESS='^TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential$'
LIFECYCLE='^TestOperatorActionLifecycleLaw$'
DERIVATION='^TestOperatorDerivationLaws$'
LAWS='^(TestOperatorActionLifecycleLaw|TestOperatorDerivationLaws)$'
CMD_SAFE='^(TestFinishProductionGHArgv|TestFinishProductionGHIdentity|TestCLICredentialWriterSites|TestSessionRootBudgets|TestOperatorProductionDeadlines|TestRunnerPathRefusalClasses|TestQuickstartSection20MatchesTheFinishFlag|TestOperatorFinishCleanupFences|TestOperatorFinishCleanupCredentialFreeze|TestFinishRevokeSessionIDs|TestOperatorFinishSuccessorAdmissionRefused)$'
DAEMON_SAFE='^(TestEpisodeFinish.*|TestDaemonCredentialWriterSites|TestDaemonDependencyAllowlist|TestDaemonCallerInventoryAliasControl|TestOperatorFinishLinkedCard|TestQuickstartDecisionPacketSection)$'
STORE_SAFE='^(Test(Next)?OperatorFinish.*|TestFailOperatorFinishPush|TestOperatorActionLifecycleLaw|TestOperatorDerivationLaws|TestCommitFinishRecord|TestStoreSurfaceTakesContext|TestStoreDeadlineGuardDynamic|TestNoNewDeadlineFreeStoreReads|TestOperatorSchema10|TestOperatorSchema10Constraints)$'
WORKTREE_SAFE='^Test(Push|Output|Add|IsLinked|Remove).*'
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
# TREE M1 [fast|outside]
set -uo pipefail
TOOL_HOME=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOL_HOME/env.sh"
. "$TOOL_HOME/selectors.sh"
. "$TOOL_HOME/measure.sh"
T=$(cd "$1" && pwd -P) || exit 2
M=$2
mode=$3
case "$M:$mode" in M1:fast|M1:outside|M2a:fast|M2a:outside) ;; *) exit 2;; esac
L=$(mktemp -d "${EXEC_LOG_ROOT:-$S}/accept.$M.$mode.XXXXXX") || exit 2
echo "ACCEPT_LOGS $L"
python3 "$TOOL_HOME/failset.py" --control || exit 2
python3 "$TOOL_HOME/stem-inventory.py" "$T" "$TOOL_HOME/changed-$M" > "$L/inventory" || exit 2
grep -Fx 'NEGATIVE TestEpisodeFinishFabricatedS11i MISSING' "$L/inventory" || exit 2
bad=0
export PLAN_STICKY=1
leg() {
  local p=$1 sel=$2 name=${3:-${1##*/}} r=0 base=
  measure_go "$T" "$L" "$name" "$p" 1250 -timeout 20m -v -run "$sel" || r=$?
  if [ "$r" -eq 0 ]; then
    if [ "$mode" = outside ] && [ -s "$L/$name.fails" ]; then
      case "$p" in cmd/ailang-worldd) base=cmd-plain;; host/daemon) base=daemon-plain;; host/store) base=store-plain;; host/broker) base=broker-plain;; host/worktree) base=worktree-plain;; host/surfacepage) base=surfacepage-plain;; esac
      # Real new rows and the exact existing finish root are required outright.
      if grep -Eq ' (TestOperatorFinishRouteWorker|TestOperatorFinishSuccessorAdmissionRefused|TestFailOperatorFinishPush|TestOperatorFinishTerminalEvidence|TestOperatorActionLifecycleLaw|TestOperatorDerivationLaws|TestPushIsolatedDefinitiveRejection)$' "$L/$name.fails" ||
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
case "$M:$mode" in M1:local|M1:outside|M2a:local|M2a:outside) ;; *) exit 2;; esac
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
for fixed in docs/QUICKSTART.md host/store/operator_schema.sql design_docs/semantic-laws.json design_docs/sketches/operatoraction.ail; do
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
set -- ./host/worktree/
if [ "$M" = M2a ]; then set -- "$@" ./host/store/; fi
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
# snapshot.sh TREE M1|M2a. Cumulative snapshot of every file added or changed since the base export
# (repo-relative), plus DELETED, STATUS and MANIFEST.sha256. The two plan files and .git are
# excluded; a milestone with no docs/, app/ or cmd/ change is fine. SNAP_BASE overrides the base
# export and SNAP_PARENT overrides $STATE/snap (rehearsal). SNAPSHOT_OK <M> last.
set -euo pipefail
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
T=$(cd "$1" && pwd -P) || exit 2
M=$2
case "$M" in M1|M2a) ;; *) exit 2;; esac
BASE=${SNAP_BASE:-"$S/rt-base"}
[ -d "$BASE/cmd" ] || { echo "no base export $BASE"; exit 2; }
D="${SNAP_PARENT:-$STATE/snap}/$M"
[ ! -e "$D" ] && mkdir -p "$D" || { echo "snapshot already exists: $D"; exit 2; }
PLAN1=design_docs/planned/w-world-address-bar-verbs-v4s11i-sprint-plan.md
PLAN2=design_docs/planned/sprint_w-world-address-bar-verbs-v4s11i.json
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
# BASE_TREE STAGE_TREE M1. S11i (iteration 467). Production (non-test Go) caller census, base vs stage, with a firing
# positive control, plus production test-hook lines and the subprocess and context-root site
# inventory. CALLER_CENSUS_OK last.
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
B=$(cd "$1" && pwd -P) || exit 2
H=$(cd "$2" && pwd -P) || exit 2
M=$3
case "$M" in M1|M2a) ;; *) exit 2;; esac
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
if [ "$M" = M1 ]; then new_expected=0; else new_expected=2; fi
row terminal-evidence-predicate 'finishNoLaterRemoteStep(,| \+)' 0 "$new_expected"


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
case "$M:$mode" in M1:focused|M1:whole|M1:chrome|M2a:focused|M2a:whole|M2a:chrome) ;; *) exit 2;; esac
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
      echo "RACE_BUDGET cmd=0 daemon=0, identical dependencies for both"
      leg route-order /bin/bash "$TOOL_HOME/route-order.sh" "$T"
    else
      leg cmd-race-budget /bin/bash "$TOOL_HOME/race-cmd.sh" "$T"
    fi
    leg named env PLAN_MUTATION_MODE=outside /bin/bash "$TOOL_HOME/named-mutants.sh" "$T" "$L/named" "$M" "$TOOL_HOME/named-mutant-ids-$M.txt"
    awk '/^[^ ]+ (KILLED|SURVIVED|EQUIVALENT-PROVEN|SKIPPED|INSTRUMENT-FAILURE) /' "$L/named/ledger" || bad=1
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
case "$M:$mode" in M1:outside|M1:local|M2a:outside|M2a:local) ;; *) exit 2;; esac
export PLAN_STICKY=1
python3 "$TOOL_HOME/failset.py" --control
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

````bash race-safe.sh
#!/bin/bash
# Paired base vs staged test timings, in package wall seconds reported with -v.
set -uo pipefail
TOOL_HOME=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOL_HOME/env.sh"
. "$TOOL_HOME/measure.sh"
T=$(cd "$1" && pwd -P) || exit 2
L=$(mktemp -d "$S/rt-race-safe.XXXXXX") || exit 2
printf 'RACE_LOGS %s\n' "$L"
export PLAN_STICKY=1
bad=0
for n in 1 2 3; do
  for pkg in host/worktree host/store; do
    for side in base stage; do
      tree="$S/rt-base"
      if [ "$side" = stage ]; then tree="$T"; fi
      case "$pkg:$side" in
        host/worktree:*) select='^TestPushIsolatedDefinitiveRejection$';;
        host/store:base) select='^(TestOperatorFinishAdmittedExpiry|TestFailOperatorFinishPush)$';;
        host/store:stage) select='^(TestOperatorFinishTerminalEvidence|TestOperatorFinishAdmittedExpiry|TestFailOperatorFinishPush)$';;
      esac
      tag="${pkg##*/}-$n-$side"
      if measure_go "$tree" "$L" "$tag" "$pkg" 350 -timeout 5m -race -v -run "$select" && all_pass "$L" "$tag"; then
        grep -E '^--- PASS:' "$L/$tag.raw"
        elapsed "$L/$tag.raw" > "$L/$tag.seconds" || bad=1
      else
        bad=1
      fi
    done
    if [ -s "$L/${pkg##*/}-$n-base.seconds" ] && [ -s "$L/${pkg##*/}-$n-stage.seconds" ]; then
      awk -v p="$pkg" -v n="$n" 'NR==1{b=$1} NR==2{printf "RACE_DELTA %s %d base=%.2f stage=%.2f delta=%.2f\n",p,n,b,$1,$1-b}' \
        "$L/${pkg##*/}-$n-base.seconds" "$L/${pkg##*/}-$n-stage.seconds"
    fi
  done
done
echo ALL_DONE
exit "$bad"
````

````bash race-cmd.sh
#!/bin/bash
# STAGE. Outside only. Pair exact route roots, never a slash-filtered suite.
set -uo pipefail
TOOL_HOME=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOL_HOME/env.sh"
. "$TOOL_HOME/measure.sh"
T=$(cd "$1" && pwd -P) || exit 2
selector='^(TestOperatorFinishRouteWorker|TestOperatorFinishReadyRoute)$'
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
    [ "$side" = base ] || tree="$T"
    tag="$n-$side"
    if measure_go "$tree" "$L" "$tag" cmd/ailang-worldd 1250 -timeout 20m -race -v -skip "$CMD_SKIP" -run "$selector" &&
       all_pass "$L" "$tag" &&
       grep -q '^--- PASS: TestOperatorFinishRouteWorker (' "$L/$tag.raw" &&
       grep -q '^--- PASS: TestOperatorFinishReadyRoute (' "$L/$tag.raw"; then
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

````bash base-probes.sh
#!/bin/bash
set -euo pipefail
TOOL_HOME=$(cd "$(dirname "$0")" && pwd -P)
. "$TOOL_HOME/env.sh"
T="$S/rt-base"
cd "$WORKTREE"
printf 'BASH_VERSION %s\n' "$BASH_VERSION"
[ "$(git rev-parse HEAD)" = "$B" ]
git diff --stat 7ef6ef48 "$B"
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
for stage in ("M1", "M2a"):
    for row in json.loads((s/f"mutants-{stage}.json").read_text()):
        for e in row["edits"]:
            p = (s/f"st-{stage}"/e["path"])
            assert p.read_text().count(e["old"]) == 1, (row["id"], p)
            assert "s11i fabricated anchor missing at all stages" not in p.read_text(), p
            print("ANCHOR",stage,row["id"],"count=1",e["path"])
print("ANCHOR_CONTROL fabricated=MISSING")
PY
echo ALL_DONE
````

````bash route-order.sh
#!/bin/bash
# TREE. Reproduce the judge's filtered-parent artefact outside; use the full root for acceptance.
set -uo pipefail
TOOL_HOME=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOL_HOME/env.sh"
. "$TOOL_HOME/measure.sh"
T=$(cd "$1" && pwd -P) || exit 2
L=$(mktemp -d "$S/rt-route-order.XXXXXX") || exit 2
printf 'ROUTE_ORDER_LOGS %s\n' "$L"
export PLAN_STICKY=1
historical=$(cat "$S/judge-stem-reproducer.txt") || exit 2
minimal='^TestOperatorFinishRouteWorker$/^empty-review$'
if [ "${PLAN_REHEARSE:-0}" = 1 ]; then
  for selector in "$historical" "$minimal"; do
    printf "UNINFORMATIVE UNDER SANDBOX: go test -count=1 -timeout 20m -v -run %q ./cmd/ailang-worldd/\n" "$selector"
  done
  echo ALL_DONE
  exit 0
fi
bad=0
count_runs() {
  awk -v re="$2" '$0 ~ re {n++} END {print n+0}' "$1"
}
probe() {
  local tag=$1 selector=$2 rc=0 roots children card
  measure_go "$T" "$L" "$tag" cmd/ailang-worldd 1250 -timeout 20m -v -run "$selector" || rc=$?
  printf '%s\n' "$rc" > "$L/$tag.rc"
  [ "$rc" -eq 0 ] || return "$rc"
  roots=$(count_runs "$L/$tag.raw" '^=== RUN +[^/]+$')
  children=$(count_runs "$L/$tag.raw" '^=== RUN +TestOperatorFinishRouteWorker/')
  card=$(count_runs "$L/$tag.raw" '^=== RUN +TestOperatorFinishRouteWorker/card/')
  printf 'ROUTE_ORDER %s roots=%s route_children=%s card_children=%s\n' "$tag" "$roots" "$children" "$card"
}
expect_filtered() {
  local tag=$1 selector=$2
  probe "$tag" "$selector" &&
    [ "$(cat "$L/$tag.raw.rc")" = 1 ] &&
    [ "$(cat "$L/$tag.fails")" = "cmd/ailang-worldd TestOperatorFinishRouteWorker" ] &&
    [ "$(count_runs "$L/$tag.raw" '^=== RUN +TestOperatorFinishRouteWorker/')" = 0 ] &&
    grep -F 'refusals drew randomness 0 times, want 9' "$L/$tag.raw"
}
probe full '^TestOperatorFinishRouteWorker$' && all_pass "$L" full || bad=1
expect_filtered minimal "$minimal" || bad=1
expect_filtered historical "$historical" || bad=1
echo ALL_DONE
exit "$bad"
````

````bash filter-probe.sh
#!/bin/bash
# Direct measurement of Go test selection. This fixture has no listeners.
set -uo pipefail
TOOL_HOME=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOL_HOME/env.sh"
cd "$S/rt-route-filter" || exit 2
bad=0
for tag in root filtered historical; do
  case "$tag" in
    root) selector='^TestOperatorFinishRouteWorker$'; want_rc=0; want_count=5; draws=9;;
    filtered) selector='^TestOperatorFinishRouteWorker$/^empty-review$'; want_rc=1; want_count=0; draws=0;;
    historical) selector=$(cat "$S/judge-stem-reproducer.txt"); want_rc=1; want_count=0; draws=0;;
  esac
  rc=0
  short_run 120 go test -count=1 -timeout 1m -v -run "$selector" selector_test.go > "$S/rt-filter-$tag.raw" 2>&1 || rc=$?
  n=$(awk '/^=== RUN +TestOperatorFinishRouteWorker\/card\// {n++} END {print n+0}' "$S/rt-filter-$tag.raw")
  printf 'FILTER_TRIAL %s rc=%s card_children=%s\n' "$tag" "$rc" "$n"
  grep -F "draws=$draws" "$S/rt-filter-$tag.raw" || bad=1
  [ "$rc" -eq "$want_rc" ] && [ "$n" -eq "$want_count" ] || bad=1
done
echo ALL_DONE
exit "$bad"
````

````bash rt-shell-rehearse.sh
#!/bin/bash
set -uo pipefail
TOOL_HOME=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOL_HOME/env.sh"
L=$(mktemp -d "$S/rt-shell.XXXXXX")
echo "SHELL_LOGS $L"
printf 'BASH_VERSION %s\n' "$BASH_VERSION"
bad=0
run() {
  local name=$1 rc=0
  shift
  "$@" > "$L/$name.log" 2>&1 || rc=$?
  printf '%s\t%s\n' "$name" "$rc"
  if [ "$rc" -ne 0 ]; then tail -20 "$L/$name.log"; bad=1; fi
}
for script in "$S"/*.sh; do
  run "$(basename "$script")-syntax" /bin/bash -n "$script"
done
run source-rehearsal /bin/bash -uc '
  TOOL_HOME=$1
  . "$TOOL_HOME/env.sh"
  . "$TOOL_HOME/selectors.sh"
  . "$TOOL_HOME/measure.sh"
  PLAN_STICKY=1 short_run 10 /bin/bash -uc "test -d \"\$AILANG_STATE_DIR\" && :"
' s11i "$S"
export PLAN_REHEARSE=1
for m in M1 M2a; do
  run "commit-$m-outside-dry" /bin/bash "$S/commit-$m.sh"
  for mode in focused whole chrome; do
    run "outside-$m-$mode-dry" /bin/bash "$S/outside.sh" "$S/st-$m" "$m" "$mode"
  done
  run "numstat-$m" /bin/bash "$S/numstat.sh" "$S/rt-base" "$S/st-$m" "$S/changed-$m"
done
run route-order-dry /bin/bash "$S/route-order.sh" "$S/st-M1"
run race-cmd-dry /bin/bash "$S/race-cmd.sh" "$S/st-M2a"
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
fake = "TestEpisodeFinishFabricatedS11i"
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
assert milestone in {"M1", "M2a"}, milestone
mode = os.environ.get("PLAN_MUTATION_MODE", "sandbox")
assert mode in {"sandbox", "outside"}, mode
rows = json.loads((scratch / f"mutants-{milestone}.json").read_text())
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

````json mutants-M1.json
[
  {
    "package": "host/worktree",
    "test": "TestPushIsolatedDefinitiveRejection",
    "subtest": "non-fast-forward/wrong-sha",
    "selector": "^TestPushIsolatedDefinitiveRejection$/^non-fast-forward$/^wrong-sha$",
    "id": "j465-o3-nff-sha-dropped",
    "kind": "kill",
    "edits": [
      {
        "path": "host/worktree/push.go",
        "old": "strings.TrimLeft(status, \" \") == ref+\" (non-fast-forward)\"",
        "new": "strings.HasSuffix(strings.TrimLeft(status, \" \"), \" -> \"+r.branch+\" (non-fast-forward)\")"
      }
    ]
  },
  {
    "package": "host/worktree",
    "test": "TestPushIsolatedDefinitiveRejection",
    "subtest": "non-fast-forward/wrong-sha",
    "selector": "^TestPushIsolatedDefinitiveRejection$/^non-fast-forward$/^wrong-sha$",
    "id": "s11i-nff-wrong-sha-must-live",
    "kind": "live",
    "edits": [
      {
        "path": "host/worktree/push.go",
        "old": "// Git's non-porcelain report emits the ref status on stderr.",
        "new": "// Git's non-porcelain push report emits the ref status on stderr."
      }
    ]
  },
  {
    "package": "host/worktree",
    "test": "TestPushIsolatedDefinitiveRejection",
    "subtest": "non-fast-forward/wrong-sha",
    "selector": "^TestPushIsolatedDefinitiveRejection$/^non-fast-forward$/^wrong-sha$",
    "id": "s11i-nff-wrong-sha-class-assert-removed",
    "kind": "live",
    "edits": [
      {
        "path": "host/worktree/push.go",
        "old": "strings.TrimLeft(status, \" \") == ref+\" (non-fast-forward)\"",
        "new": "strings.HasSuffix(strings.TrimLeft(status, \" \"), \" -> \"+r.branch+\" (non-fast-forward)\")"
      },
      {
        "path": "host/worktree/push_test.go",
        "old": " || errors.Is(err, ErrPushRejected) != rejected",
        "new": ""
      }
    ]
  },
  {
    "package": "host/worktree",
    "test": "TestPushIsolatedDefinitiveRejection",
    "subtest": "non-fast-forward",
    "selector": "^TestPushIsolatedDefinitiveRejection$/^non-fast-forward$",
    "id": "s11i-nff-status-reason-must-die",
    "kind": "kill",
    "edits": [
      {
        "path": "host/worktree/push.go",
        "old": "strings.TrimLeft(status, \" \") == ref+\" (non-fast-forward)\"",
        "new": "strings.TrimLeft(status, \" \") == ref+\" (changed-reason)\""
      }
    ]
  },
  {
    "id": "s11i-inherited-empty-review-route",
    "kind": "kill",
    "outside": true,
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "card/restart-expired",
    "selector": "^TestOperatorFinishRouteWorker$",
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

````json mutants-M2a.json
[
  {
    "package": "host/worktree",
    "test": "TestPushIsolatedDefinitiveRejection",
    "subtest": "non-fast-forward/wrong-sha",
    "selector": "^TestPushIsolatedDefinitiveRejection$/^non-fast-forward$/^wrong-sha$",
    "id": "j465-o3-nff-sha-dropped",
    "kind": "kill",
    "edits": [
      {
        "path": "host/worktree/push.go",
        "old": "strings.TrimLeft(status, \" \") == ref+\" (non-fast-forward)\"",
        "new": "strings.HasSuffix(strings.TrimLeft(status, \" \"), \" -> \"+r.branch+\" (non-fast-forward)\")"
      }
    ]
  },
  {
    "package": "host/worktree",
    "test": "TestPushIsolatedDefinitiveRejection",
    "subtest": "non-fast-forward/wrong-sha",
    "selector": "^TestPushIsolatedDefinitiveRejection$/^non-fast-forward$/^wrong-sha$",
    "id": "s11i-nff-wrong-sha-must-live",
    "kind": "live",
    "edits": [
      {
        "path": "host/worktree/push.go",
        "old": "// Git's non-porcelain report emits the ref status on stderr.",
        "new": "// Git's non-porcelain push report emits the ref status on stderr."
      }
    ]
  },
  {
    "package": "host/worktree",
    "test": "TestPushIsolatedDefinitiveRejection",
    "subtest": "non-fast-forward/wrong-sha",
    "selector": "^TestPushIsolatedDefinitiveRejection$/^non-fast-forward$/^wrong-sha$",
    "id": "s11i-nff-wrong-sha-class-assert-removed",
    "kind": "live",
    "edits": [
      {
        "path": "host/worktree/push.go",
        "old": "strings.TrimLeft(status, \" \") == ref+\" (non-fast-forward)\"",
        "new": "strings.HasSuffix(strings.TrimLeft(status, \" \"), \" -> \"+r.branch+\" (non-fast-forward)\")"
      },
      {
        "path": "host/worktree/push_test.go",
        "old": " || errors.Is(err, ErrPushRejected) != rejected",
        "new": ""
      }
    ]
  },
  {
    "package": "host/worktree",
    "test": "TestPushIsolatedDefinitiveRejection",
    "subtest": "non-fast-forward",
    "selector": "^TestPushIsolatedDefinitiveRejection$/^non-fast-forward$",
    "id": "s11i-nff-status-reason-must-die",
    "kind": "kill",
    "edits": [
      {
        "path": "host/worktree/push.go",
        "old": "strings.TrimLeft(status, \" \") == ref+\" (non-fast-forward)\"",
        "new": "strings.TrimLeft(status, \" \") == ref+\" (changed-reason)\""
      }
    ]
  },
  {
    "id": "s11i-inherited-empty-review-route",
    "kind": "kill",
    "outside": true,
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "card/restart-expired",
    "selector": "^TestOperatorFinishRouteWorker$",
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_manifest.go",
        "old": " || len(tree.Paths) == 0",
        "new": ""
      }
    ]
  },
  {
    "id": "s11i-terminal-omits-label",
    "kind": "kill",
    "package": "host/store",
    "test": "TestOperatorFinishTerminalEvidence",
    "subtest": "expired/label",
    "selector": "^TestOperatorFinishTerminalEvidence$/^expired$/^label$",
    "edits": [
      {
        "path": "host/store/operator_finish_card.go",
        "old": "later.kind IN ('label','pull-request','record','cleanup')",
        "new": "later.kind IN ('pull-request','record','cleanup')"
      }
    ],
    "expected_earlier": "conflicting effects selected for expiry"
  },
  {
    "id": "s11i-terminal-omits-pull-request",
    "kind": "kill",
    "package": "host/store",
    "test": "TestOperatorFinishTerminalEvidence",
    "subtest": "expired/pull-request",
    "selector": "^TestOperatorFinishTerminalEvidence$/^expired$/^pull-request$",
    "edits": [
      {
        "path": "host/store/operator_finish_card.go",
        "old": "later.kind IN ('label','pull-request','record','cleanup')",
        "new": "later.kind IN ('label','record','cleanup')"
      }
    ],
    "expected_earlier": "conflicting effects selected for expiry"
  },
  {
    "id": "s11i-terminal-omits-record",
    "kind": "kill",
    "package": "host/store",
    "test": "TestOperatorFinishTerminalEvidence",
    "subtest": "expired/record",
    "selector": "^TestOperatorFinishTerminalEvidence$/^expired$/^record$",
    "edits": [
      {
        "path": "host/store/operator_finish_card.go",
        "old": "later.kind IN ('label','pull-request','record','cleanup')",
        "new": "later.kind IN ('label','pull-request','cleanup')"
      }
    ],
    "expected_earlier": "conflicting effects selected for expiry"
  },
  {
    "id": "s11i-terminal-omits-cleanup",
    "kind": "kill",
    "package": "host/store",
    "test": "TestOperatorFinishTerminalEvidence",
    "subtest": "expired/cleanup",
    "selector": "^TestOperatorFinishTerminalEvidence$/^expired$/^cleanup$",
    "edits": [
      {
        "path": "host/store/operator_finish_card.go",
        "old": "later.kind IN ('label','pull-request','record','cleanup')",
        "new": "later.kind IN ('label','pull-request','record')"
      }
    ],
    "expected_earlier": "conflicting effects selected for expiry"
  },
  {
    "id": "s11i-terminal-unscoped",
    "kind": "kill",
    "package": "host/store",
    "test": "TestOperatorFinishTerminalEvidence",
    "subtest": "expired/foreign-action",
    "selector": "^TestOperatorFinishTerminalEvidence$/^expired$/^foreign-action$",
    "edits": [
      {
        "path": "host/store/operator_finish_card.go",
        "old": "later.action_id=operator_actions.id AND ",
        "new": ""
      }
    ],
    "expected_earlier": "foreign action affected expiry selection"
  },
  {
    "id": "s11i-expiry-ignores-later",
    "kind": "kill",
    "package": "host/store",
    "test": "TestOperatorFinishTerminalEvidence",
    "subtest": "expired/label",
    "selector": "^TestOperatorFinishTerminalEvidence$/^expired$/^label$",
    "edits": [
      {
        "path": "host/store/operator_finish_card.go",
        "old": "finishNoLaterRemoteStep + ` AND NOT EXISTS (",
        "new": "`NOT EXISTS ("
      }
    ],
    "expected_earlier": "conflicting effects selected for expiry"
  },
  {
    "id": "s11i-failed-ignores-later",
    "kind": "kill",
    "package": "host/store",
    "test": "TestOperatorFinishTerminalEvidence",
    "subtest": "failed/label",
    "selector": "^TestOperatorFinishTerminalEvidence$/^failed$/^label$",
    "edits": [
      {
        "path": "host/store/operator_finish_push.go",
        "old": "\n\t\tAND `+finishNoLaterRemoteStep,",
        "new": "`,"
      }
    ]
  },
  {
    "id": "s11i-failed-sibling-push",
    "kind": "kill",
    "package": "host/store",
    "test": "TestOperatorFinishTerminalEvidence",
    "subtest": "failed/push",
    "selector": "^TestOperatorFinishTerminalEvidence$/^failed$/^push$",
    "edits": [
      {
        "path": "host/store/operator_finish_push.go",
        "old": "AND p.kind='push')=1",
        "new": "AND p.kind='push')>=1"
      }
    ]
  },
  {
    "id": "s11i-failed-wrong-approval",
    "kind": "kill",
    "package": "host/store",
    "test": "TestOperatorFinishTerminalEvidence",
    "subtest": "failed/unlinked-approval",
    "selector": "^TestOperatorFinishTerminalEvidence$/^failed$/^unlinked-approval$",
    "edits": [
      {
        "path": "host/store/operator_finish_push.go",
        "old": "JOIN verb_requests v ON v.request_id=operator_actions.v3_id",
        "new": "JOIN verb_requests v ON 1=1"
      }
    ]
  },
  {
    "id": "s11i-failed-non-approved",
    "kind": "kill",
    "package": "host/store",
    "test": "TestOperatorFinishTerminalEvidence",
    "subtest": "failed/approval-outcome",
    "selector": "^TestOperatorFinishTerminalEvidence$/^failed$/^approval-outcome$",
    "edits": [
      {
        "path": "host/store/operator_finish_push.go",
        "old": " AND v.outcome='approved'",
        "new": ""
      }
    ]
  },
  {
    "id": "s11i-failed-wrong-decision",
    "kind": "kill",
    "package": "host/store",
    "test": "TestOperatorFinishTerminalEvidence",
    "subtest": "failed/wrong-decision",
    "selector": "^TestOperatorFinishTerminalEvidence$/^failed$/^wrong-decision$",
    "edits": [
      {
        "path": "host/store/operator_finish_push.go",
        "old": " AND p.identity=v.request_id||'@'||v.decision_ref",
        "new": ""
      }
    ]
  },
  {
    "id": "s11i-terminal-comment-live",
    "kind": "live",
    "package": "host/store",
    "test": "TestOperatorFinishTerminalEvidence",
    "subtest": "failed/foreign-action",
    "selector": "^TestOperatorFinishTerminalEvidence$/^failed$/^foreign-action$",
    "edits": [
      {
        "path": "host/store/operator_finish_card.go",
        "old": "// no-effect boundary if the same action has any later remote reservation.",
        "new": "// no-effect boundary if any later remote reservation belongs to that action."
      }
    ]
  }
]
````

````text changed-M1
host/worktree/push_test.go
````

````text changed-M2a
host/store/operator_finish_card.go
host/store/operator_finish_push.go
host/store/operator_finish_terminal_test.go
host/worktree/push_test.go
````

````text named-mutant-ids.txt
j465-o3-nff-sha-dropped
s11i-nff-wrong-sha-must-live
s11i-nff-wrong-sha-class-assert-removed
s11i-nff-status-reason-must-die
s11i-inherited-empty-review-route
s11i-terminal-omits-label
s11i-terminal-omits-pull-request
s11i-terminal-omits-record
s11i-terminal-omits-cleanup
s11i-terminal-unscoped
s11i-expiry-ignores-later
s11i-failed-ignores-later
s11i-failed-sibling-push
s11i-failed-wrong-approval
s11i-failed-non-approved
s11i-failed-wrong-decision
s11i-terminal-comment-live
````

````text named-mutant-ids-M1.txt
j465-o3-nff-sha-dropped
s11i-nff-wrong-sha-must-live
s11i-nff-wrong-sha-class-assert-removed
s11i-nff-status-reason-must-die
s11i-inherited-empty-review-route
````

````text named-mutant-ids-M2a.txt
j465-o3-nff-sha-dropped
s11i-nff-wrong-sha-must-live
s11i-nff-wrong-sha-class-assert-removed
s11i-nff-status-reason-must-die
s11i-inherited-empty-review-route
s11i-terminal-omits-label
s11i-terminal-omits-pull-request
s11i-terminal-omits-record
s11i-terminal-omits-cleanup
s11i-terminal-unscoped
s11i-expiry-ignores-later
s11i-failed-ignores-later
s11i-failed-sibling-push
s11i-failed-wrong-approval
s11i-failed-non-approved
s11i-failed-wrong-decision
s11i-terminal-comment-live
````

````text judge-stem-reproducer.txt
^(TestAwaitVerbConfirmationEnds|TestCanonicalFinishArgv|TestEpisodeFinishApprovalReuse|TestEpisodeFinishAttributionCommitDryRunAC5AC6|TestEpisodeFinishBytesAC8|TestEpisodeFinishChangeBaseNewestFirstParent|TestEpisodeFinishChecksAC3|TestEpisodeFinishCredentialsMismatch|TestEpisodeFinishDeclineAC7|TestEpisodeFinishDetachAfterRecord|TestEpisodeFinishDetachedPushFailedRefuses|TestEpisodeFinishDispatchAC9AC11AC12|TestEpisodeFinishFenceAC1|TestEpisodeFinishFinishedRerun|TestEpisodeFinishFixupBranchMovedRefuses|TestEpisodeFinishFixupKilledAfterCommitNotFinished|TestEpisodeFinishFixupReattach|TestEpisodeFinishFixupRound|TestEpisodeFinishHelp|TestEpisodeFinishInfersPresetFromStartRecord|TestEpisodeFinishOutcomesAC10|TestEpisodeFinishProtected|TestEpisodeFinishRecordFailureKeepsSession|TestEpisodeFinishRerunAC10|TestEpisodeFinishResumeAC13|TestEpisodeFinishResumeGuards|TestEpisodeFinishReuseTermsEach|TestEpisodeFinishRevokeFailureF10|TestEpisodeFinishRevokeRealErrorIsF10|TestEpisodeFinishStaleRoundBodyRefused|TestEpisodeFinishUnsandboxedAC4|TestEpisodeFinishValidationAC2|TestFinishConfirmOnSurfaceDispatchesTheNamedDecision|TestFinishConfirmOnSurfaceKeepsTheCommit|TestFinishConfirmOnSurfaceOpensThePR|TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision|TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck|TestFinishConfirmOnSurfaceRefusesBeforeTheStore|TestFinishConfirmOnSurfaceRerunsAndTypedPrompt|TestFinishConfirmOnSurfaceResumeReusesTheApproval|TestFinishProductionGHArgv|TestFinishProductionGHIdentity|TestFinishRepository|TestFinishVerbRequestFields|TestOperatorCommitFailed|TestOperatorCommitFailureInputRecheck|TestOperatorCommitIdentity|TestOperatorCommitReconcile|TestOperatorCommitReservationFence|TestOperatorCommitResumeReserved|TestOperatorFinishAuth|TestOperatorFinishAuthInstall|TestOperatorFinishBodyChecks|TestOperatorFinishCaptureBounds|TestOperatorFinishCardState|TestOperatorFinishChecks|TestOperatorFinishCleanupCredentialFreeze|TestOperatorFinishCleanupFences|TestOperatorFinishConfigReplacement|TestOperatorFinishF1|TestOperatorFinishJournalOnce|TestOperatorFinishManifestCapture|TestOperatorFinishNoProof|TestOperatorFinishPrep|TestOperatorFinishPrepExpiry|TestOperatorFinishProofScope|TestOperatorFinishPushChildLock|TestOperatorFinishReadReplacement|TestOperatorFinishReadiness|TestOperatorFinishReadyRoute|TestOperatorFinishResumeEvidence|TestOperatorFinishRouteWorker|TestOperatorFinishStale|TestOperatorFinishTTYParity|TestOperatorFinishToolPins|TestOperatorFinishUnsandboxed|TestOperatorFinishVerbArgv|TestOperatorFinishWorktreeFence|TestOperatorFinishWorldEvidence|TestPollVerbRequestRechecks|TestPutFinishVerbRequestRefusals|TestReadBackFinishDecision|TestSurfaceCardLinks)$/^empty-review$
````

````text stem-list.txt
cmd/ailang-worldd TestCLICredentialWriterSites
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
cmd/ailang-worldd TestEpisodeFinishBytesAC8
cmd/ailang-worldd TestEpisodeFinishCredentialsMismatch
cmd/ailang-worldd TestEpisodeFinishDeclineAC7
cmd/ailang-worldd TestEpisodeFinishDispatchAC9AC11AC12
cmd/ailang-worldd TestEpisodeFinishOutcomesAC10
cmd/ailang-worldd TestEpisodeFinishProtected
cmd/ailang-worldd TestEpisodeFinishRecordFailureKeepsSession
cmd/ailang-worldd TestEpisodeFinishRevokeFailureF10
cmd/ailang-worldd TestFinishConfirmOnSurfaceInChrome
cmd/ailang-worldd TestFinishProductionGHArgv
cmd/ailang-worldd TestFinishProductionGHIdentity
cmd/ailang-worldd TestFinishPromptIsTheGolden
cmd/ailang-worldd TestFinishRepository
cmd/ailang-worldd TestFinishRevokeSessionIDs
cmd/ailang-worldd TestMarketingDocumentedServeSelectsStill
cmd/ailang-worldd TestOperatorFakePresetEligibility
cmd/ailang-worldd TestOperatorFileAllowanceOrigin
cmd/ailang-worldd TestOperatorFilePublicationAdmission
cmd/ailang-worldd TestOperatorFileReadbackMetadata
cmd/ailang-worldd TestOperatorFilesReconcile
cmd/ailang-worldd TestOperatorFinishCardState
cmd/ailang-worldd TestOperatorFinishCleanupCredentialFreeze
cmd/ailang-worldd TestOperatorFinishCleanupFences
cmd/ailang-worldd TestOperatorFinishPushChildLock
cmd/ailang-worldd TestOperatorFinishReadyRoute
cmd/ailang-worldd TestOperatorFinishRouteWorker
cmd/ailang-worldd TestOperatorFinishSuccessorAdmissionRefused
cmd/ailang-worldd TestOperatorFinishWalkthroughInChrome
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
cmd/ailang-worldd TestRunnerPathRefusalClasses
cmd/ailang-worldd TestServeExamplesDirDefault
cmd/ailang-worldd TestServeExecFlagsReachTheDaemonConfig
cmd/ailang-worldd TestServeRunCapsFlags
cmd/ailang-worldd TestSessionMintGrantsExpireWithTheSession
cmd/ailang-worldd TestSessionRevokeByEpisode
cmd/ailang-worldd TestSessionRootBudgets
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
host/worktree TestPushIsolatedAppliesConfigAndNeverForces
host/worktree TestPushIsolatedDefinitiveRejection
host/worktree TestPushIsolatedPassesAllowlistedEnv
host/worktree TestPushLocalNeverForces
````

## 7. Executor and snapshot contract

From the exact mission worktree with the two plan files untracked, extract the `bash apply` fence and run it using `/bin/bash`. The executor uses only the printed patch and passes no flags or choices. It checks full HEAD and scoped cleanliness, applies via `/usr/bin/patch -p1 -E`, runs `fast` and snapshots changed/deleted files cumulatively. Snapshots contain `STATUS`, `DELETED` and `MANIFEST.sha256`. Executor logs are under `$HOME/.ailang/state/world-iter467/exec-logs/`. The rehearsal mode uses fresh archives and logs below `plan-scratch/rt-apply/`. The controller owns outside execution, approval and commits.

````bash apply
(
set -euo pipefail
export GIT_OPTIONAL_LOCKS=0
B=f22cecf237aa2a69e2357d2fbb97eeb0c6899fcc
WT=/Users/voightkampff/.ailang-slots/ailang-world/world/exec-1
STATE="$HOME/.ailang/state/world-iter467"
S="$STATE/plan-scratch"
PLAN="$WT/design_docs/planned/w-world-address-bar-verbs-v4s11i-sprint-plan.md"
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
for m in M1 M2a; do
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
TOOL_HOME="$HOME/.ailang/state/world-iter467/plan-scratch"
. "$TOOL_HOME/env.sh"
L=$(mktemp -d "$S/rt-commit.M1.XXXXXX") || exit 2
if [ "${PLAN_REHEARSE:-0}" = 1 ]; then
  EXEC_LOG_ROOT="$L" /bin/bash "$TOOL_HOME/accept.sh" "$S/st-M1" M1 outside || exit
  echo "UNINFORMATIVE UNDER SANDBOX: /bin/bash $TOOL_HOME/commit-guards.sh $S/st-M1 $L/guards M1 outside"
  echo COMMIT_SHELL_REHEARSAL_OK
  exit 0
fi
accept=0 guards=0
EXEC_LOG_ROOT="$L" /bin/bash "$TOOL_HOME/accept.sh" "$WORKTREE" M1 outside || accept=$?
/bin/bash "$TOOL_HOME/commit-guards.sh" "$WORKTREE" "$L/guards" M1 outside || guards=$?

printf 'COMMIT_RESULTS M1 accept=%s guards=%s logs=%s\n' "$accept" "$guards" "$L"
[ "$accept" -eq 0 ] && [ "$guards" -eq 0 ] || exit 1
echo COMMIT_TEST_OK M1
````

````bash commit-M2a
#!/bin/bash
set -uo pipefail
TOOL_HOME="$HOME/.ailang/state/world-iter467/plan-scratch"
. "$TOOL_HOME/env.sh"
L=$(mktemp -d "$S/rt-commit.M2a.XXXXXX") || exit 2
if [ "${PLAN_REHEARSE:-0}" = 1 ]; then
  EXEC_LOG_ROOT="$L" /bin/bash "$TOOL_HOME/accept.sh" "$S/st-M2a" M2a outside || exit
  echo "UNINFORMATIVE UNDER SANDBOX: /bin/bash $TOOL_HOME/commit-guards.sh $S/st-M2a $L/guards M2a outside"
  echo COMMIT_SHELL_REHEARSAL_OK
  exit 0
fi
accept=0 guards=0
EXEC_LOG_ROOT="$L" /bin/bash "$TOOL_HOME/accept.sh" "$WORKTREE" M2a outside || accept=$?
/bin/bash "$TOOL_HOME/commit-guards.sh" "$WORKTREE" "$L/guards" M2a outside || guards=$?
printf 'COMMIT_RESULTS M2a accept=%s guards=%s logs=%s\n' "$accept" "$guards" "$L"
[ "$accept" -eq 0 ] && [ "$guards" -eq 0 ] || exit 1
echo COMMIT_TEST_OK M2a
````

````text executor-rehearsal
APPLY_LOG_ROOT /Users/voightkampff/.ailang/state/world-iter467/plan-scratch/rt-apply/run.o2budy
APPLY_TREE /Users/voightkampff/.ailang/state/world-iter467/plan-scratch/rt-apply/run.o2budy/export
APPLY_OK M1
ACCEPT_OK M1 fast
SNAPSHOT_FILES M1 status=1 deleted=0 manifest=1
SNAPSHOT_OK M1
ROUND_TRIP_OK M1 diff-r=0
APPLY_OK M2a
ACCEPT_OK M2a fast
SNAPSHOT_FILES M2a status=4 deleted=0 manifest=4
SNAPSHOT_OK M2a
ROUND_TRIP_OK M2a diff-r=0
FINAL_APPLY_RC 0
````

## 8. S11j — the remainder

| Priority | Measured surface and prerequisite |
|---|---|
| 6. Complete successor, first | Preserve the M2a terminal proof, then finish the runner's signed route and atomic carry. Test exact identity/state/effect proof, HEAD and cleanliness, pinned check digest/order/receipt/world entry, owner/review/digest, duplicate operation and old-card authorization as separate rows. Add the exact QUICKSTART walkthrough and new unchanged-state refusal snapshots. Pair cmd race under the 12 s budget. Keep only a complete verified stage within 1,400. The production-only prototype measured 262 lines, adding 67 cmd retained-review lines and 170 store source/carry lines. These are measurements of a trial, separate from the 194 landed-scope lines. |
| 7. Second runner process | The existing 24-line lock witness at `cmd/ailang-worldd/operator_service_test.go:401–424` competes in a goroutine. Use two fixture processes with a shared temp credential store and prove handoff and exclusion across their actual lifetimes. |
| N3 | 78 inserted lines in the read-only trial test and zero stage lines. The exact HEAD gate spans four lines and exact title three lines at `operator_finish_readback.go:121–127`. The two current route rows change HEAD, as shown at `operator_finish_readback_test.go:219–226`. Start the release row with the actually pinned SHA, exact repo/branch/body and signed canonical request with a deliberately different title and corresponding scope digest. Issue the actual V3 request/decision objects in the real mux, allowlist their exact object paths, and assert refusal class and unchanged complete state. Keep a full exact-title pass and a measured HEAD/title double as below. |
| Start-to-PR Chrome | One browser start → finish → exact PR URL, with lost reply and reconnect, three paired base/stage readings under controller. Existing inherited browser acceptance stays on both S11i stages. |
| Judge-456 | First-bar-entry failure and diagnostics at current `operator_finish_chrome_test.go:98–123`, stale “moved unchanged” wording at `operator_finish_route_test.go:34–36`, already-decided/unread card browser coverage, `j-app-live-noconnected` double. Keep route-backed outcome/bytes/expiry/state guards and DOM controls. Judge-456's historical promised fresh-review line has already been corrected at this base, QUICKSTART :2369–2376. [Judge-456 report :8–11,29–40,48–55.] |

The N3 experiment used the actual `finishPreDispatchFence`, a real registered worktree and Git commit, canonical Verb bytes and a fixture report over the existing in-process transport. The exact-HEAD positive and title-only cases hold HEAD at the same retained SHA. In the double arm a fixture-only `update-ref` moves the branch to its real base, whose existing subject differs as well. A single predicate omission still refuses there because the other predicate holds. The double passes the mutated fence and kills the mutant at the expected refusal. The release trial still needs a signed request through the real listener, with the exact request and decision objects stored before readback.

````text n3-trial
N3_PARSER_CONTROL TestParserControl
N3_TRIAL control PASS control
N3_TRIAL title-only FAIL title-only
N3_TRIAL head-only-on-double PASS head-and-title
N3_TRIAL title-only-on-double PASS head-and-title
N3_TRIAL head-title-double FAIL head-and-title
ALL_DONE
````

## Appendix P. Compiled patches

Apply the cumulative milestones in the order below. Diffs are incremental, with `a/` and `b/` labels for `/usr/bin/patch -p1 -E`. Native and Linux vet, test compile and gofmt precede the final generation. Section 7 rehearses the round trip from the printed fences and compares every file against the corresponding archive stage.

### M1 — Judge-465 classifier guard

````diff M1
--- a/host/worktree/push_test.go
+++ b/host/worktree/push_test.go
@@ -225,7 +225,13 @@
 	}
 	gitWord := strconv.Quote(git)
 	t.Run("non-fast-forward", func(t *testing.T) {
-		assert(t, ctx, git, remote, base, "(non-fast-forward)", true)
+		assert(t, ctx, git, remote, base, base+" -> "+branch+" (non-fast-forward)", true, "exit status 1")
+		t.Run("wrong-sha", func(t *testing.T) {
+			// The wrapper changes the refspec, so the real Git client reports
+			// base while the classifier is checking the attempted tip.
+			tool := wrapper(t, "exec "+gitWord+" -C "+strconv.Quote(repo)+" -c core.hooksPath=/dev/null push "+strconv.Quote(remote)+" "+base+":refs/heads/"+branch)
+			assert(t, ctx, tool, remote, tip, base+" -> "+branch+" (non-fast-forward)\n", false, "exit status 1")
+		})
 	})
 	t.Run("wrong-exit", func(t *testing.T) {
 		tool := wrapper(t, gitWord+` "$@"; exit 128`)
````

### M2a — Terminal predecessor evidence

````diff M2a
--- a/host/store/operator_finish_card.go
+++ b/host/store/operator_finish_card.go
@@ -174,7 +174,13 @@
 // An existing push permits expiry only while it is the linked decision's
 // undispatched reservation under the action's owner. Its exact identity is
 // unique by schema, so any second or malformed push also blocks expiry.
-const finishCardCanExpire = `NOT EXISTS (
+// Neither expiry nor definitive push rejection can certify a terminal
+// no-effect boundary if the same action has any later remote reservation.
+const finishNoLaterRemoteStep = `NOT EXISTS (
+	SELECT 1 FROM operator_action_steps later
+	WHERE later.action_id=operator_actions.id AND later.kind IN ('label','pull-request','record','cleanup'))`
+
+const finishCardCanExpire = finishNoLaterRemoteStep + ` AND NOT EXISTS (
 	SELECT 1 FROM operator_action_steps p
 	WHERE p.action_id=operator_actions.id AND p.kind='push'
 	AND (p.phase<>'reserved' OR p.version<>1 OR p.owner<>operator_actions.owner
--- a/host/store/operator_finish_push.go
+++ b/host/store/operator_finish_push.go
@@ -98,8 +98,11 @@
 	cas := key.Action
 	res, err := c.db.ExecContext(ctx, `UPDATE operator_actions SET state='failed', owner=NULL, terminal_at=?, generation=generation+1
 		WHERE id=? AND digest=? AND generation=? AND owner=? AND kind='finish' AND state='awaiting-pr-confirmation'
-		AND EXISTS (SELECT 1 FROM operator_action_steps p WHERE p.action_id=operator_actions.id
-			AND p.kind='push' AND p.identity=? AND p.owner=operator_actions.owner AND p.phase='reserved' AND p.version=2)`,
+		AND EXISTS (SELECT 1 FROM operator_action_steps p JOIN verb_requests v ON v.request_id=operator_actions.v3_id
+			WHERE p.action_id=operator_actions.id AND p.kind='push' AND p.identity=? AND p.owner=operator_actions.owner
+			AND p.phase='reserved' AND p.version=2 AND v.outcome='approved' AND p.identity=v.request_id||'@'||v.decision_ref)
+		AND (SELECT count(*) FROM operator_action_steps p WHERE p.action_id=operator_actions.id AND p.kind='push')=1
+		AND `+finishNoLaterRemoteStep,
 		now, cas.ID, cas.Digest[:], cas.Generation, key.Owner, key.Identity)
 	return operatorChangedOne(res, err)
 }
--- a/host/store/operator_finish_terminal_test.go
+++ b/host/store/operator_finish_terminal_test.go
@@ -0,0 +1,171 @@
+package store
+
+import (
+	"encoding/json"
+	"errors"
+	"reflect"
+	"strings"
+	"testing"
+
+	"github.com/sunholo-data/ailang-world/host/approval"
+	"github.com/sunholo-data/ailang-world/host/approval/approvaltest"
+)
+
+func finishTerminalFixture(t *testing.T) (*Credentials, OperatorStepKey, OperatorFinishCard) {
+	t.Helper()
+	ctx := testCtx(t)
+	c := vrStore(t)
+	const now int64 = 1001
+	const name = "expiry-fixture"
+	signer := approvaltest.NewSigner(93)
+	public := signer.PublicKey()
+	if err := c.EnrolApprover(ctx, ApproverRow{Name: name, Format: "ssh", PublicKey: public.Blob, EnrolledAt: now - 2}); err != nil {
+		t.Fatal(err)
+	}
+	req := operatorRequest(t, c, 1, "w1", "finish")
+	req.Challenge = [32]byte{1}
+	row := putOperator(t, c, req, now)
+	cas := OperatorCAS{ID: row.ID, Digest: [32]byte(row.Digest), Generation: row.Generation}
+	msg, err := approval.OperatorActionMessage(cas.Digest, req.Challenge, req.ExpiresAt)
+	if err != nil {
+		t.Fatal(err)
+	}
+	artifact := signer.Sign(approval.OperatorActionNamespace, msg)
+	proof, err := approval.ConfirmOperatorAction(approval.OperatorConfirmInput{Action: req.Action, Challenge: req.Challenge, Artifact: artifact,
+		Format: "ssh", Approver: approval.Approver{Name: name, Format: "ssh", Key: public, EnrolledAt: now - 2},
+		Admit: approval.AdmitInput{Now: now, CreatedAt: req.CreatedAt, ExpiresAt: req.ExpiresAt, StoredDigest: cas.Digest, BytesDigest: cas.Digest}})
+	if err != nil {
+		t.Fatal(err)
+	}
+	if _, err := c.ConfirmOperatorAction(ctx, cas, artifact, storeOperatorProof{proof}, now); err != nil {
+		t.Fatal(err)
+	}
+	owner := OperatorOwner{Nonce: "runner"}
+	owner.Generation, err = c.PutOperatorHeartbeat(ctx, OperatorHeartbeat{Owner: owner, Protocol: OperatorRunnerProtocol, Build: "fixture", Readiness: "both", SeenAt: now})
+	if err != nil {
+		t.Fatal(err)
+	}
+	if err := c.ClaimOperatorAction(ctx, cas, owner, now); err != nil {
+		t.Fatal(err)
+	}
+	cas.Generation++
+	commit := OperatorStepKey{Action: cas, Kind: "commit", Identity: row.ID + ":" + strings.Repeat("e", 40), Owner: owner.Nonce, Version: 1}
+	if err := c.ReserveOperatorStep(ctx, commit, now); err != nil {
+		t.Fatal(err)
+	}
+	sha := strings.Repeat("c", 40)
+	receipt, err := json.Marshal(OperatorFinishLocalCommit{State: OperatorLocalCommitDone, SHA: sha})
+	if err != nil {
+		t.Fatal(err)
+	}
+	if err := c.ObserveOperatorStep(ctx, commit, receipt); err != nil {
+		t.Fatal(err)
+	}
+	verb := vrRow(t, 1, row.Episode, now)
+	card := OperatorFinishCard{Request: verb.RequestID, SHA: sha, Bytes: verb.Request, Digest: verb.Digest,
+		Challenge: verb.Challenge, CreatedAt: verb.CreatedAt, ExpiresAt: verb.ExpiresAt}
+	if err := c.LinkOperatorFinishCard(ctx, cas, owner.Nonce, card, now); err != nil {
+		t.Fatal(err)
+	}
+	cas.Generation++
+	vrPut(t, c, card.Row(row.Episode), now)
+	decision := approveExpiryVerb(t, c, verb)
+	if err := c.ReserveOperatorFinishPush(ctx, cas, owner.Nonce, card, "ssh:"+name, decision, now+20); err != nil {
+		t.Fatal(err)
+	}
+	cas.Generation++
+	return c, OperatorStepKey{Action: cas, Kind: "push", Identity: card.Request + "@" + decision, Owner: owner.Nonce, Version: 1}, card
+}
+
+// A terminal no-effect transition is useful as retained-preparation evidence
+// only if the journal does not also carry a competing remote effect.
+func TestOperatorFinishTerminalEvidence(t *testing.T) {
+	ctx := testCtx(t)
+	for _, state := range []string{"expired", "failed"} {
+		t.Run(state, func(t *testing.T) {
+			c, key, card := finishTerminalFixture(t)
+			now := card.ExpiresAt
+			advance := func(key OperatorStepKey) error {
+				return c.ExpireOperatorFinishCard(ctx, key.Action, key.Owner, card, now)
+			}
+			if state == "failed" {
+				if err := c.BeginOperatorFinishPush(ctx, key.Action, key.Owner, card, key.Identity, now-1); err != nil {
+					t.Fatal(err)
+				}
+				key.Version = OperatorFinishPushDispatched
+				advance = func(key OperatorStepKey) error { return c.FailOperatorFinishPush(ctx, key, now) }
+			}
+			refuse := func(t *testing.T, attempt OperatorStepKey) {
+				t.Helper()
+				before, rows := cleanupStoreEvidence(t, c), cardState(t, c)
+				if state == "expired" {
+					selected, err := c.NextOperatorFinishCard(ctx, now)
+					if !errors.Is(err, ErrOperatorMissing) || selected.ID != "" {
+						t.Errorf("conflicting effects selected for expiry: %q, %v", selected.ID, err)
+					}
+				}
+				err := advance(attempt)
+				if !errors.Is(err, ErrOperatorConflict) || cleanupStoreEvidence(t, c) != before || cardState(t, c) != rows {
+					t.Fatalf("want conflict with action, checks, steps, credentials and V3 unchanged, got %v", err)
+				}
+			}
+			const insert = `INSERT INTO operator_action_steps (kind,identity,action_id,phase,version,owner,created_at)
+				VALUES (?, ?, ?, 'reserved', 2, ?, ?)`
+			for _, kind := range []string{"label", "pull-request", "record", "cleanup", "push"} {
+				t.Run(kind, func(t *testing.T) {
+					id := key.Action.ID + ":conflict"
+					operatorExec(t, c, insert, kind, id, key.Action.ID, key.Owner, now-1)
+					defer operatorExec(t, c, "DELETE FROM operator_action_steps WHERE kind=? AND identity=?", kind, id)
+					refuse(t, key)
+				})
+			}
+			if state == "failed" {
+				t.Run("approval-outcome", func(t *testing.T) {
+					verb := vrGet(t, c, card.Request)
+					operatorExec(t, c, `UPDATE verb_requests SET outcome='superseded',approved_by=NULL,artifact=NULL WHERE request_id=?`, card.Request)
+					defer operatorExec(t, c, `UPDATE verb_requests SET outcome=?,approved_by=?,artifact=? WHERE request_id=?`,
+						verb.Outcome, verb.ApprovedBy, verb.Artifact, card.Request)
+					refuse(t, key)
+				})
+				for _, witness := range []string{"wrong-decision", "unlinked-approval"} {
+					t.Run(witness, func(t *testing.T) {
+						stale := key
+						stale.Identity += "-wrong"
+						if witness == "unlinked-approval" {
+							old := vrGet(t, c, card.Request)
+							other := vrRow(t, 2, old.EpisodeID, card.CreatedAt)
+							vrPut(t, c, other, other.CreatedAt)
+							decision := approveExpiryVerb(t, c, other)
+							stale.Identity = other.RequestID + "@" + decision
+							defer operatorExec(t, c, "DELETE FROM verb_requests WHERE request_id=?", other.RequestID)
+						}
+						const move = "UPDATE operator_action_steps SET identity=? WHERE kind='push' AND identity=?"
+						operatorExec(t, c, move, stale.Identity, key.Identity)
+						defer operatorExec(t, c, move, key.Identity, stale.Identity)
+						refuse(t, stale)
+					})
+				}
+			}
+			t.Run("foreign-action", func(t *testing.T) {
+				other := putOperator(t, c, operatorRequest(t, c, 2, "w2", "finish"), 1001)
+				operatorExec(t, c, insert, "label", other.ID+":competing", other.ID, "other-runner", now-1)
+				want, oldRows := getOperator(t, c, key.Action.ID, now), cardState(t, c)
+				if state == "expired" {
+					selected, err := c.NextOperatorFinishCard(ctx, now)
+					if err != nil || !reflect.DeepEqual(selected, want) || cardState(t, c) != oldRows {
+						t.Fatalf("foreign action affected expiry selection: %q, %v", selected.ID, err)
+					}
+				}
+				want.State, want.Owner, want.TerminalAt, want.Generation = state, "", now, key.Action.Generation+1
+				err := advance(key)
+				got := getOperator(t, c, key.Action.ID, now)
+				_, evidenceBefore, _ := strings.Cut(oldRows, "|")
+				_, evidenceAfter, _ := strings.Cut(cardState(t, c), "|")
+				if err != nil || !reflect.DeepEqual(got, want) || evidenceAfter != evidenceBefore ||
+					!reflect.DeepEqual(getOperator(t, c, other.ID, 1001), other) {
+					t.Fatalf("foreign action affected the exact terminal CAS: %+v %v", got, err)
+				}
+			})
+		})
+	}
+}
````
