# Sprint S11h — row 243, address-bar verbs V4

## 0. Scope and outcome

**Outcome B.** M1 closes judge-464’s eight carries. M2a pins the two existing clean-worktree refusal boundaries with independently selectable behavioural rows. The successor writer and fresh-card path carry first to S11i. N3 carries with them. The reviewed V4 r1 design remains the source for that work. The controller applies, tests and commits the cumulative stages in order.

## 1. Measurements

### 1.1 Base and provenance

| Item | Reading |
|---|---|
| Worktree | `/Users/voightkampff/.ailang-slots/ailang-world/world/exec-1`, `sprint/world-iter465-row243-v4s11h`, HEAD `e2800306b1c905d21d01b2feb3d5745c228f8cf6`, clean on entry. |
| S11g code | `ba93cdc503720461f2274b890948609087ebf847`, PR #773, controller-recorded merge CI 3/3 on 46576022834. Diff from that commit to the S11h base names six files, all in `design_docs/`. Base CI 46579594895 is controller-recorded 3/3. |
| Order | `design_docs/world-mission-log.md:2510,2582–2583`, S11g §8 at `design_docs/planned/w-world-address-bar-verbs-v4s11g-sprint-plan.md:3664–3672`, judge-464 PASS 88. |
| Lanes | Planner and executor `codex:gpt-6.2-sol`. Resolver pin `declared:planner-lane-default-pin`. Planner reads base and builds archive stages. Executor applies the printed diffs and reports a cumulative snapshot. Controller owns approval, outside verification, Git writes and the final commits. |
| Scratch | `$HOME/.ailang/state/world-iter465/plan-scratch`. Prior scratch and judge ledgers in iteration 464 stay read-only. Reused the scripts with explicit base, stage, plan and iteration edits. No changes to the shared checkout. |

The S11g phase/receipt equivalence rests on **writer invariants**. The store permits a reserved v3 step with a NULL receipt and does not have a schema CHECK coupling the observed phase to an exact receipt. The record and detach writers establish that link, and the cleanup CASes use the exact or matching receipt. Judge-464’s phase+receipt doubles each fail, while phase+version doubles survive. Keep the guards. [`host/store/operator_schema.sql:48–62`, `host/store/operator_finish_cleanup.go:10–11,80–82,96–98`, judge-464 report lines 20–25.]

### 1.2 Size and cut

| Milestone | Scoped insertions | Scoped deletions | Scoped cumulative | Increment | Unfiltered excluding plan files | Sketch +/− |
|---|---:|---:|---:|---:|---:|---:|
| M1 | 126 | 2 | 128 | 128 | 130 | 3/1 |
| M2a | 210 | 3 | 213 | 85 | 215 | 3/1 |

Reproduce after each commit with `git diff -M --numstat e2800306b1c905d21d01b2feb3d5745c228f8cf6 HEAD -- cmd host docs app design_docs/sketches` and without the pathspec for all tracked updates. The planner measured base-to-stage with read-only per-file Git numstat on the archive trees. No file was renamed. The two plan files are counted separately in the JSON record. Both stage results are below the 1,400-line cap. No gate was removed.

````text numstat-M1
3	1	design_docs/sketches/operatoraction.ail
14	0	host/store/operator_finish_push_test.go
109	1	host/worktree/push_test.go
1	1	scripts/verify_ail.sh
NUMSTAT_TOTAL 127 3 130
````

````text numstat-M2a
1	1	cmd/ailang-worldd/episode_finish_test.go
83	0	cmd/ailang-worldd/operator_finish_successor_test.go
3	1	design_docs/sketches/operatoraction.ail
14	0	host/store/operator_finish_push_test.go
109	1	host/worktree/push_test.go
1	1	scripts/verify_ail.sh
NUMSTAT_TOTAL 211 4 215
````

| Cut | Measured basis |
|---|---|
| Full M2 successor to S11i | The current clean-HEAD path encounters two independent refusal branches. The 41-line catalogue freezer has a 9-line snapshot/base/empty preamble. The private preparation path spans 90 lines (:79–168), including a second empty fence. Claim/revalidation spans 75 lines (:241–315). The 31-line card freeze and 25-line body generator require the *new action’s* observed commit and check journal. The 17-line operation/review dedup block (:168–184) returns an identical failed action, and the 11-line journal preamble (:43–53) filters on action id/generation/digest. These are measured seams, not additive implementation estimates. The compiled refusal slice earns two branch kills and its own cmd race budget. There is no compiled atomic evidence carry, fresh-card success, or full-successor race reading to credit. [`cmd/ailang-worldd/operator_finish_manifest.go:27–67`, `cmd/ailang-worldd/operator_finish_local.go:79–168`, `cmd/ailang-worldd/operator_finish_runner.go:241–315`, `cmd/ailang-worldd/operator_finish_card.go:143–167,171–201`, `host/store/operator_actions.go:168–184`, `host/store/operator_finish.go:43–53`.] |
| M3 N3 to S11i | Four-line exact-HEAD guard at :121–124 and independent three-line exact-title guard at :125–127. The present two one-line calls at :225–226 both move HEAD by making a commit. Their 6-line commit closure is :219–224. One names the original title and one a different title. Both can refuse before title. New title-only witness and isolation double are outstanding. No N3 patch credited. [`cmd/ailang-worldd/operator_finish_readback.go:121–127`, `cmd/ailang-worldd/operator_finish_readback_test.go:219–226`.] |

### 1.3 Baseline, race budgets and timings

The release race ceiling is 900 s/package (`scripts/verify_go.sh:162`). S11g merge CI recorded 341.6 s cmd and 373.7 s daemon, PR CI 599.0/559.7 s. S11e merge 533.8/508.4 s and S11d 618.8/622.9 s are the load context. S11g focused cmd deltas were 11.05/14.14/12.01 s. S11h uses a fresh 12/10 s budget. M1 adds 0 s in cmd and daemon by identical code and test files in both packages. M2a adds one cmd test and no daemon test. The changed existing fixture adds explicit command-line identity to one already executed Git command. It adds no runner turn or process. Compare the minimum of the three paired readings.

````text race-paired
store-1-base  7:42  4 users, load averages: 6.25 7.14 6.59
store-1-stage  7:42  4 users, load averages: 6.25 7.14 6.59
RACE_DELTA host/store 1 base=0.18 stage=0.22 delta=0.04
store-2-base  7:42  4 users, load averages: 6.63 7.20 6.62
store-2-stage  7:42  4 users, load averages: 6.63 7.20 6.62
RACE_DELTA host/store 2 base=0.21 stage=0.24 delta=0.03
store-3-base  7:42  4 users, load averages: 6.82 7.23 6.63
store-3-stage  7:42  4 users, load averages: 6.82 7.23 6.63
RACE_DELTA host/store 3 base=0.29 stage=0.35 delta=0.06
worktree-1-base  7:42  4 users, load averages: 7.39 7.34 6.67
worktree-1-stage  7:42  4 users, load averages: 7.44 7.36 6.68
RACE_DELTA host/worktree 1 base=2.71 stage=3.57 delta=0.86
worktree-2-base  7:42  4 users, load averages: 7.24 7.32 6.67
worktree-2-stage  7:42  4 users, load averages: 6.82 7.23 6.64
RACE_DELTA host/worktree 2 base=1.79 stage=3.24 delta=1.45
worktree-3-base  7:42  4 users, load averages: 6.44 7.14 6.62
worktree-3-stage  7:42  4 users, load averages: 6.44 7.14 6.62
RACE_DELTA host/worktree 3 base=1.57 stage=2.95 delta=1.38
1-base  7:35  4 users, load averages: 6.30 9.19 6.39
1-stage  7:35  4 users, load averages: 6.99 9.14 6.45
--- PASS: TestOperatorFinishSuccessorAdmissionRefused (1.01s)
RACE_CMD_PAIR 1 base=0.67 stage=1.92 delta=1.25
2-base  7:36  4 users, load averages: 9.21 9.52 6.72
2-stage  7:36  4 users, load averages: 10.15 9.71 6.80
--- PASS: TestOperatorFinishSuccessorAdmissionRefused (1.32s)
RACE_CMD_PAIR 2 base=1.53 stage=2.33 delta=0.80
3-base  7:36  4 users, load averages: 11.26 9.95 6.90
3-stage  7:36  4 users, load averages: 10.68 9.85 6.88
--- PASS: TestOperatorFinishSuccessorAdmissionRefused (1.12s)
RACE_CMD_PAIR 3 base=0.79 stage=2.32 delta=1.53
RACE_CMD_MIN 0.80s caps cmd=12s daemon=10s pairs=3
````

Whole cmd/daemon readings and outside race commands are in the next section. Tests and scripts print all uptime readings. Local timed store/worktree selectors use the same release-pinned env and sticky fixture parent.

The controller records pristine fail sets under `$HOME/.ailang/state/world-iter465/base/`. The barrier is `ALL_DONE group A for e2800306b1c905d21d01b2feb3d5745c228f8cf6` and the corresponding group B record. Use `.rc`, `.parser`, `.fails` and `.raw` together. The prior iteration’s `base/` was on `a103a984` and is reference only. Local guard legs with zero rc are accepted directly. Whole and red inherited outside legs compare against the **recorded** `.fails`. Never run the pristine whole package during a stage or commit gate.

````text base-recorded
ALL_DONE group A for e2800306b1c905d21d01b2feb3d5745c228f8cf6
PENDING baseline.B.done
LEG store-plain rc=0 parser=0 timeouts=0 fails=0 secs=15
LEG store-race rc=0 parser=0 timeouts=0 fails=0 secs=63
LEG authority-plain rc=0 parser=0 timeouts=0 fails=0 secs=3
LEG agentrun-plain rc=0 parser=0 timeouts=0 fails=0 secs=17
LEG verbs-plain rc=0 parser=0 timeouts=0 fails=0 secs=0
LEG surfacepage-plain rc=0 parser=0 timeouts=0 fails=0 secs=5
LEG surfacepage-race rc=0 parser=0 timeouts=0 fails=0 secs=12
LEG checkrun-race rc=0 parser=0 timeouts=0 fails=0 secs=2
LEG worktree-race rc=0 parser=0 timeouts=0 fails=0 secs=8
LEG worktree-plain rc=0 parser=0 timeouts=0 fails=0 secs=4
LEG lawratchet-plain rc=0 parser=0 timeouts=0 fails=0 secs=1
LEG daemon-plain rc=1 parser=0 timeouts=0 fails=4 secs=381
LEG cmd-plain rc=1 parser=0 timeouts=0 fails=11 secs=383
LEG broker-plain rc=1 parser=0 timeouts=0 fails=1 secs=331
LEG verifygate-plain rc=1 parser=0 timeouts=0 fails=1 secs=292
LEG daemon-race rc=1 parser=0 timeouts=0 fails=3 secs=596
BASE_RED cmd-plain cmd/ailang-worldd TestCLIAgainstSeToolsDaemon
BASE_RED cmd-plain cmd/ailang-worldd TestCLINoGenesisIsNoWorldHead
BASE_RED cmd-plain cmd/ailang-worldd TestDemoSeedApprovalPacket
BASE_RED cmd-plain cmd/ailang-worldd TestDemoSeedEndToEnd
BASE_RED cmd-plain cmd/ailang-worldd TestDemoSeedManifestReferences
BASE_RED cmd-plain cmd/ailang-worldd TestDemoSeedProofStage
BASE_RED cmd-plain cmd/ailang-worldd TestDemoSeedReadTestCheck
BASE_RED cmd-plain cmd/ailang-worldd TestDemoSeedRejectsToolReportRefusals
BASE_RED cmd-plain cmd/ailang-worldd TestDemoSeedRosterKindMismatchRefuses
BASE_RED cmd-plain cmd/ailang-worldd TestDemoSeedWhyNamedLinks
BASE_RED cmd-plain cmd/ailang-worldd TestMarketingStillRoutes
BASE_RED daemon-plain host/daemon TestSeToolsA2AEndToEnd
BASE_RED daemon-plain host/daemon TestSeToolsDescriptorLiveExactEight
BASE_RED daemon-plain host/daemon TestSeToolsMCPVisibilityFollowsGrants
BASE_RED daemon-plain host/daemon TestSeToolsRunBenchmarkTasksEndToEnd
BASE_RED daemon-race host/daemon TestSeToolsA2AEndToEnd
BASE_RED daemon-race host/daemon TestSeToolsDescriptorLiveExactEight
BASE_RED daemon-race host/daemon TestSeToolsMCPVisibilityFollowsGrants
BASE_RED broker-plain host/broker TestWorktreeSnapshotRefusesAConfiguredFilter
BASE_RED verifygate-plain host/verifygate TestMissionConfigDefaultFlowIntegration
````

### 1.4 Production callers

Every S11d §1.4 row is present with the re-derived base counts. The script also verifies the S11g push/status/terminal writers, production Go and asset hashes, subprocess and context-root inventory and added production test hooks. M1 and M2a use test facilities only. New local production write callers 0, registry write callers 0, subprocess sites 0, context roots 0, production test-hook fields 0. Scope retains the existing four isolated run sites and one `ViewPR` implementation.

| Row | Base | M1 | M2a |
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

````text caller-controls
CALLER_CENSUS_CONTROL put=1 record-observed=1 push-status=1 push-failure=1
CALLERS production-files-changed stage=0 want=0 control=1
CALLERS production-test-hooks added=0 want=0 control=1
SUBPROCESS_AND_CONTEXT_ROOTS_IDENTICAL 86
ISOLATED_RUN_SITES base=4 stage=4
VIEW_PR_DEFINITIONS 1
CALLER_CENSUS_OK
````

The firing controls create one dummy `PutVerbRequest`, `record-observed`, `PushStatus` and `FailOperatorFinishPush` caller, one production file delta, and one production hook-field delta in scratch. The previous landed M1 diff is a positive control for the filtered worktree census (125 lines over `a103a984..86699536`). Stage asset hashes and line counts match across all 51 tracked CSS/JS/HTML/golden assets inventoried by the gate. The QUICKSTART and schema files retain the base bytes.

### 1.5 Decisions and premises, settled first

| Decision or premise | Measurement and implementation |
|---|---|
| Classifier effect boundary | `runGit` supplies stderr and the isolated child environment at `host/worktree/worktree.go:189–211`. The exact rejection parser is `host/worktree/push.go:23–36`. Keep it byte-for-byte. The operator runner converts an untyped push error to its unproven class, while an exact rejection dispatch retains evidence and uses the failure CAS. [`cmd/ailang-worldd/operator_finish_push.go:135–160`.] |
| Actual Git framing | Raw pre-receive sideband emits `remote: ! [rejected] …` **with eight trailing spaces**. A fixture with only raw Git output leaves the exact `TrimPrefix` judge mutant alive. In the proof’s second invocation the relay removes only this forged record’s trailing spaces, preserves the `remote:` prefix, leaves Git's own `(hook declined)` line intact, and returns the actual client’s exit status. `j465-spoof-raw-only-control` confirms the raw-only premise false. |
| Actual Git other reason and source | The bare repo writes a child of the initially pushed tip by real `commit-tree` and advances only its fixture destination. The source repo never receives the new object, so the real client emits `(fetch first)` on the exact requested SHA and branch. For the other SHA, an explicit fixture executable replaces the refspec with the base commit and calls real Git. The real pre-receive hook declines it and the client prints the actual other full SHA against the same target. The Git status is observed in §5. |
| LC and exit | Git 2.54.0 emitted the same English status in C, `de_DE.UTF-8` and `fr_FR.UTF-8` (the probe sets both `LC_ALL` and `LANGUAGE`). The argv-preserving locale observer delegates to real Git and gives `LC_ALL=POSIX` as the pre-child value. Only effective `LC_ALL=C` plus a definitive native rejection passes. Locale translation is unnecessary for that proof. Natural rejection exits 1 and missing transport exits 128 on this rig. Another wrapper runs Git’s real rejecting push without changing its stderr and reports exit 2, pinning the exact equality at the existing executable boundary. |
| Store kind | Schema forces `awaiting-pr-confirmation` ⇒ V3 id non-NULL ⇒ `kind=finish` (two CHECKs at `host/store/operator_schema.sql:27–28`). The forged sibling is SQL-valid `start`/`uncertain` with NULL V3 link and its exact owned reserved v2 push. `kind` and `state` single omissions leave opposite guards holding. Removing both lets it transition. The plan calls this REDUNDANT, measured as EQUIVALENT-PROVEN in the ledger. Keep the kind guard for later review and preserve the action law. |
| Store version | Schema 10 has unconstrained INTEGER version and allows reserved-with-NULL-receipt (:54,61). A real v2 dispatched row with only version forged to 3 proves the `version<>1` mutant admits it. Actual writers reserve v1, dispatch v2, observe v3. This is a fail-closed fence for a schema-valid corrupted row. [`host/store/operator_finish_push.go:22–28,82–87,99–104`, `host/store/operator_steps.go:56–62`.] |
| Status | Failed plus non-v2 is outside this failure CAS’s ordinary write path, but the total projection already defines it. The inline reserved v1, `expired=false`, `failed=true` row expects the existing `verified; the push is admitted until the card expires` text. Both the exact Go mutant and the equivalent AILANG-first mutant die. [`host/store/operator_finish_push.go:30–45,99–104`, `host/store/operatorderive_drift_test.go:103–110`.] |
| Sketch scope | After reading the pinned v0.64.1 `ailang prompt` (module, function syntax, booleans, contracts, inline tests), M1 changes only the comma on base `design_docs/sketches/operatoraction.ail:369` and appends the two literal inline test lines at stage :370–371. `scripts/verify_ail.sh:631` pins `finishPushLine` 9 → 10. `allowed`, `countAllowed("finish")=11`, all Go state writers and `design_docs/semantic-laws.json` are byte-identical. M2a changes zero sketch/pin lines. The gate uses the binary pin, both drift tests, whole lawratchet, semantic-share check and its test arms. |
| Clean HEAD | A clean retained commit gives an empty Git diff against HEAD, and an independent path remains through a signed private entry. Catalogue `frozen` refuses empty `tree.Paths`; `runEpisodeFinishWithPrep` separately refuses empty `m.Commit.Snapshot.Paths` after verifying the claimed proof and its signed manifest. M2a proves both with a clean real commit distinct from the original base and with byte/sequence equality before and after each refusal. `frozen` return alone is an incomplete successor fix. [`cmd/ailang-worldd/operator_finish_tree.go:202–209`, `cmd/ailang-worldd/operator_finish_manifest.go:27–35`, `cmd/ailang-worldd/operator_finish_local.go:79–96`.] |
| Existing exit remedy | Judge-456’s historical promise of a fresh review is stale at this base. QUICKSTART :2369 and the law :360–361 now say the app cannot offer a fresh review yet, and the old route fixture already proves expired worktree refusal and missing re-offer. M2a witnesses each guard separately in a lean test. [`docs/QUICKSTART.md:2367–2376`, `cmd/ailang-worldd/operator_finish_expiry_test.go:89–108`.] |
| Schema and replay | Schema 10 already has action terminal states, the active episode exclusion, `checks`, `commit` and `v3-card` rows with per-effect uniqueness and receipt payloads. M1/M2a add none. Live credentials user_version remains 11 (`host/store/credentials.go:52`). For the successor, prefer existing fields and step types with distinct identities before proposing any migration. |

## 2. Milestones and gates

| Milestone | Compiled patch | Release fence |
|---|---|---|
| M1 — judge-464 behavioural gaps | Real local Git classification, exact store CAS malformed-state fences, reserved/v1 failed projection law. | Seven exact Go survivors killed and one equivalent-proven, plus an inline AILANG mutant and behavioural controls. All eight dispositions are in §5. No Go production diff. |
| M2a — clean retained-HEAD refusal slice | Two independent bindings for the existing `frozen` and signed-preparation refusals. The fresh card and successor write remain out of this stage. | Standalone, selectable, real Git and real credentials-store fixture, both gates killed against their own row with state evidence retained and a must-live control. Phase and receipt bytes are identical after each refusal. Added cmd race budget measured in §1.3. |
| M3 and later | N3 carries under the bottom cut. S11i starts with full successor, then second runner process, N3, start-to-PR Chrome, and judge-456 carries. | §8 records outstanding test and recovery work. |

## 3. Operator output

M1 and M2a preserve the current CLI and card status and the QUICKSTART walkthrough. Before and after this sprint’s patches, definitive Git rejection shows failed with no V3 or PR approval link, and unproven dispatch continues read-only reconciliation. Expired pre-admission shows the existing retained-commit remedy. The card capitalizes the first letter. The displayed lines, read from code and QUICKSTART, are identical across the two milestones.

````text before-and-after
local commit COMMIT-SHA retained; PR confirmation REQUEST-ID verified; push rejected; the runner stopped before opening a pull request
local commit COMMIT-SHA retained; PR confirmation REQUEST-ID verified; push dispatched; outcome unproven, checking the remote without another push
local commit COMMIT-SHA retained; PR confirmation REQUEST-ID expired before the push was admitted; the commit stays local and unpushed, and the World app does not offer a fresh finish review for a committed worktree yet
````

The retained successor design requires a new action and fresh preparation approval under §3.1 :80–85, and a fresh independent V3 card and key under §4.3 :146–148. It should keep the prior terminal action, its old approval and V3 id, and its durable check/commit evidence available for status/history. It may adopt only the exact retained local HEAD and matching successful, observed checks and their world entries, with fresh verification against the episode, workspace registration, commit parent/tree/message, repository, branch, remote, base, pinned input digest and current credential/runner facts. Bind carried evidence to the new action’s own CAS and identities, with a unique, atomic journal checkpoint under the episode lock, before issuing its own fresh card. The predecessor’s key proof, V3 id/approval, counters, dispatch timestamps/scope and revoked credential authority cannot authorize new writes. Current eligible credentials are verified freshly. A successor neither rechecks executed effects by rerunning the check nor creates another commit.

Eligibility follows evidence, with the terminal rules in r1 §3.2 :91–101, §3.3 :111–117 and the no-blind-retry rule in §4.3 steps 5–7 :148–150. A failed attempt can qualify only with verified definitive no-effect evidence for the failed remote step, exact retained prep, and no contradictory later record/cleanup. An expired or explicitly declined V3 approval can qualify when the retained commit exists and read-only reconciliation proves no outstanding write. “Rejected” in S11g is a push refusal class stored as `failed`, not an action-state label. V3 stores pending, approved or superseded (`host/store/verb_requests.go:52–53,81`); a superseded card alone does not establish a safe predecessor. Cancelled is terminal in schema, but existing attended cancel admits unstarted actions only, so it supplies no retained finish commit. Succeeded and uncertain are excluded, as are an unresolved dispatched push, missing/mismatched receipts, changed HEAD or start inputs, revoked authority, a live competing action, or mismatching PR/record evidence. Never convert exact-record recovery into a new PR or detach/revoke an unrelated worktree or newly resumed credential. The exact record, detach and revoke rule is r1 §3.3 :117, linked to W17 :714–716, W21 :738–740 and W28 :780–782. §5.4 :255–278 and §6 :328–338 are the refusal and replay gates.

For S11i the after-state should show the old action’s retained status, then a distinct requested action and a distinct confirmation link with the same commit and explicit carried check outcomes. This plan reserves those strings for the implementation and its same-milestone law binding, with the before line printed above. The existing verbatim QUICKSTART witness for failed/expired is `TestOperatorFinishRouteWorker/push/definitively-rejected` and the inherited expired readback row printed as `TestOperatorFinishRouteWorker/readback/expired`. For the future successor, execute the printed fresh-review/approval walkthrough through the real daemon mux and assert the two distinct ids and stable commit before any remote effects. `TestOperatorFinishSuccessorAdmissionRefused` is a guard test, with no new operator walkthrough in M2a.

## 4. Acceptance, timing and fail sets

Run the following on the controller, outside the sandbox, once the baseline marker and relevant recorded failsets are available. `focused` repeats all named rows and the exact inventory, with the whole commit guards. `whole` compares each broad stage leg to its recorded baseline. `chrome` gives three paired runs of inherited witnesses, using an ephemeral profile. S11h adds no browser tests. In the planner lane each listener, browser and whole cmd/daemon comparison is **UNINFORMATIVE UNDER SANDBOX** and remains pending. The controller can run `whole` on the last cumulative stage; the focused and Chrome coverage is per stage.

````bash controller-outside
S="$HOME/.ailang/state/world-iter465/plan-scratch"
for m in M1 M2a; do
  /bin/bash "$S/outside.sh" "$S/st-$m" "$m" focused || exit $?
  /bin/bash "$S/outside.sh" "$S/st-$m" "$m" chrome || exit $?
done
/bin/bash "$S/outside.sh" "$S/st-M2a" M2a whole
````

PENDING — controller to measure the following exact legs. The scripts wrap them with the short-state pinned environment, bounded runtime, recorded fail sets and the exact per-stage selectors from §5.5.

````bash outside-guard-commands
go test -count=1 -timeout 20m -v -run '^TestOperatorFinishRouteWorker$' ./cmd/ailang-worldd/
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

````bash listener-witness
S="$HOME/.ailang/state/world-iter465/plan-scratch"
. "$S/env.sh"
cd "$S/st-M2a"
PLAN_STICKY=1 short_run 1250 go test -count=1 -timeout 20m -v -run '^TestOperatorFinishRouteWorker$' ./cmd/ailang-worldd/
````

**PENDING-OUTSIDE**, three base/stage pairs per stage and selector, with WORLD_CHROME set only in the outside wrapper. The first field denotes the stage; the remaining fields give the exact Go command.

````text chrome-selectors
M1 go test -count=1 -timeout 20m -v -run '^(TestConfirmPageConfirmsWithAPasskeyInChrome|TestConfirmPageShowsTheFinishPromptInChrome|TestFinishConfirmOnSurfaceInChrome|TestOperatorFinishWalkthroughInChrome|TestOperatorStartWalkthroughInChrome)$' ./cmd/ailang-worldd/
M1 go test -count=1 -timeout 20m -v -run '^(TestSurfaceFollowChrome|TestSurfaceLiveChrome|TestWorkbenchLiveChromeDrill)$' ./host/daemon/
M2a go test -count=1 -timeout 20m -v -run '^(TestConfirmPageConfirmsWithAPasskeyInChrome|TestConfirmPageShowsTheFinishPromptInChrome|TestFinishConfirmOnSurfaceInChrome|TestOperatorFinishWalkthroughInChrome|TestOperatorStartWalkthroughInChrome|TestVerbBarEpisodeReportInChrome|TestVerbBarWhyInChrome)$' ./cmd/ailang-worldd/
M2a go test -count=1 -timeout 20m -v -run '^(TestSurfaceFollowChrome|TestSurfaceLiveChrome|TestWorkbenchLiveChromeDrill)$' ./host/daemon/
````

The named runner subrows are only attribution labels. Use the complete root command above. The only new cmd subtests are selectable directly and were measured in sandbox.

`panic: test timed out`, a package result without the expected executions, and nonzero-with-empty fail set are instrument failures. Both parser positive controls must fire. Legacy row-271 CLI reds stay outside the cmd race selector and in the recorded cmd plain baseline. Daemon 3 real-binary reds and known load reds remain in the baseline. The new tests use no session revoke path or heartbeat and make no wall-clock eligibility assertion. They compare snapshots with injected fixture clocks/budgets and run under a sticky 1777 ancestor. An unmutated focused leg that is all green does not print a fail-set line. Read its own `.rc` file and the empty `.fails`.

## 5. Branch traces and mutation gates

### 5.1 M1 — judge-464 behavioural gaps

| Exact survivor | Named row | Observation and disposition |
|---|---|---|
| `nff-accepts-remote-prefix` | `TestPushIsolatedDefinitiveRejection/remote-spoof` | Raw real hook unproven; trimmed-padding relay also unproven. The exact judge mutant fails the latter refusal class assertion. KILLED in sandbox. |
| `nff-prefix-match` | `TestPushIsolatedDefinitiveRejection/fetch-first` | Exact SHA/ref and real `fetch first` instead of `non-fast-forward`. KILLED in sandbox. |
| `hook-sha-dropped` | `TestPushIsolatedDefinitiveRejection/pre-receive/wrong-sha` | Exact branch and hook refusal with a different object id in the real client status. KILLED in sandbox. |
| `lc-all-dropped` | `TestPushIsolatedDefinitiveRejection/child-locale` | The child prints `LC_ALL=C`, delegates unchanged argv to real Git, and demonstrates the definitive rejection without changing state. Removing the assignment shows `LC_ALL=POSIX`. KILLED in sandbox. |
| `exit-not-128` | `TestPushIsolatedDefinitiveRejection/other-exit` | Real Git stderr with non-fast-forward status and observed wrapper exit 2 stays unproven. KILLED in sandbox. |
| `status-failed-first` | `TestOperatorDerivationLaws` | Named Go root reports the inline reserved v1 failed row’s exact text discrepancy. The projection is pure and changes no state. KILLED in sandbox. |
| `store-kind-dropped` | `TestFailOperatorFinishPush/start-with-foreign-push` | Conflict and unchanged evidence. REDUNDANT since removing `kind` alone leaves the awaiting state guard and vice versa. `j464-store-kind-plus-state-dropped` KILLED, and both singles refuse. The ledger reports EQUIVALENT-PROVEN. |
| `store-version-not1` | `TestFailOperatorFinishPush/reserved-version-three` | Valid migrated fixture, exact deployed CAS arguments, reserved push row v3, conflict and unchanged evidence. KILLED in sandbox. |

All new Git refusal rows check the classification, diagnostic, local HEAD and the byte inventory of the local Git administrative directory, plus every bare-remote ref. The test only pushes to `t.TempDir()` bare repositories. The observer retains Git's exit 1 except for the explicit exit-code witness. No DB, registry, approval counter or fake gh is reachable from this leaf. Store refusals snapshot the real credentials store and its sidecars through `cleanupStoreEvidence`. They retain credentials, action, step, receipt and approver evidence. The test’s restoration runs after the refusal snapshot and affects only its own fixture. The store helper hashes SQLite files and sidecars at host/store/operator_finish_cleanup_test.go:233, and the admitted-expiry fixture enrolls a test signer and consumes a real V3 row at host/store/operator_finish_admitted_expiry_test.go:18–56. No branch kill depends on an AST, grep, selector or census check.

````text real-git-diagnostics
exit status 2: To <bare fixture>
exit status 1: child LC_ALL=C
         ! [rejected]        dcd9f4d50758252695d238d35112e74e4b0c9bb2 -> world/rejection (fetch first)
exit status 1: remote: ! [rejected] 1eec1b634244e2986d689fc8d70e95e7dbd59fe4 -> world/rejection (non-fast-forward)
         ! [remote rejected] 1eec1b634244e2986d689fc8d70e95e7dbd59fe4 -> world/rejection (hook declined)
         ! [remote rejected] dcd9f4d50758252695d238d35112e74e4b0c9bb2 -> world/rejection (pre-receive hook declined)
````

````text locale-and-ci-controls
PATH_LENGTH TMPDIR=58 state=58 cache=58
git version 2.54.0
C exit=1
 ! [rejected]        54411fb5e4b9ed616e772da59effd0457f42b79c -> world/probe (non-fast-forward)
de_DE.UTF-8 exit=1
 ! [rejected]        54411fb5e4b9ed616e772da59effd0457f42b79c -> world/probe (non-fast-forward)
fr_FR.UTF-8 exit=1
 ! [rejected]        54411fb5e4b9ed616e772da59effd0457f42b79c -> world/probe (non-fast-forward)
missing transport exit=128
fatal: '/Users/voightkampff/.ailang/state/world-iter465/g.DtAb0W/t/probe/missing.git' does not appear to be a git repository
fatal: Could not read from remote repository.
WORLD_CHROME_COUNT 0 positive_go_test 10
N3_HEAD_LINES 4
N3_TITLE_LINES 3
ALL_DONE
````

Exact raw bytes, including Git sideband padding, are in the worktree test log. Git exit 1 accompanies the native spoof, other-reason and other-SHA lines. The exit-2 test preserves the native non-fast-forward stderr while modifying only the wrapper exit.

### 5.2 M2a — retained-HEAD admission refusal

| Evidence | Behavioural row and mutant |
|---|---|
| Exact retained HEAD differs from the original base and has zero dirty paths. Correct base ref and real Git config pass; the empty clause is the differentiator. | `TestOperatorFinishSuccessorAdmissionRefused/empty-review`, `successor-empty-review` removes just the empty clause from `operator_finish_manifest.go:33`. The test requires `errOperatorFinishReview` and identical before/after evidence. |
| Positive control holds a real migrated, signed, claimed candidate whose manifest matches the verified signed bytes, so it reaches the independent private fence. | `TestOperatorFinishSuccessorAdmissionRefused/signed-empty-preparation`, `successor-signed-empty` removes only the empty-clause operand at `operator_finish_local.go:93`. The test requires `errOperatorFinishFence`, an identical finish journal and identical before/after evidence. |
| Git, credentials, World, counters and remote refs are fixture observations. | The fixture uses a real worktree and bare clone, isolated HOME, real World and credentials migrations, enrolled test signer, exact commits, and a memory-only fake dispatch that must receive no calls. It exercises no HTTP route. The snapshots hash World and credentials DBs, SQLite sidecars, worktree registration and admin/config paths. The actual HEAD/ref query, bare refs, checks/outcomes and fake-call/record lists are observed before and after. Neither test forges a terminal predecessor or claims that a retry succeeded. The existing inherited real expired route covers the terminal scenario. |

### 5.3 Equivalence, controls and outside fixture audit

| ID | Control or fixture audit |
|---|---|
| `j464-ctl-must-die` / `j464-ctl-must-live` | Existing positive non-fast-forward row distinguishes no status marker from a comment-only change. |
| `j465-spoof-raw-only-control` | Proof is load-bearing. Disable only the relay row and apply the exact classifier prefix mutant. The real raw Git hook still runs and passes. |
| `j464-store-state-only-dropped` / `j464-store-kind-plus-state-dropped` | State-only and kind-only survive the malformed-for-this-flow `start` + `uncertain` row with a reserved v2 push. Combined removal changes action state under a valid database constraint and fails at the named CAS refusal. Keep both production guards. |
| `j465-ail-failed-first` | Exact stage-side string branch move in the sketch. The `finishPushLine_test_10` inline test fails. The Go replay does not create its own version of the row. |
| `successor-review-comment-live` | An edit to the private freezer comment leaves `empty-review` refusal and evidence identical. |
| PENDING-OUTSIDE named mutant audit | Zero. Every named mutant runs without a real listener or Chrome. Inherited real listener and browser acceptance is separate, and all required fixtures are named below. |
| Inherited finish route fixture | `newFinishRoute` constructs a completed fake launch, approved file change, bare local repo, fake gh/git, pinned runner config, real local credentials and daemon with real mux. The route builds the canonical action from review and uses the test signer. Real V3 verification reads only exact stored decision/request objects; the route creates them after canonical V3 issuance/consume. Its fake gh reads use fixture auth, `label list` JSON and `repo view` permission; the actual parser consumes these shapes. Pinned check output, old commit, branch and bare refs are created before takeover or readback. The failed/expired status rows use their own actual V3 request and stored objects. This test needs a real `httptest` listener and is UNINFORMATIVE UNDER SANDBOX. Run the whole `TestOperatorFinishRouteWorker` root. [`cmd/ailang-worldd/operator_finish_route_test.go:37–85,126–139,325–333,462–478`, `cmd/ailang-worldd/operator_finish_readback_test.go:45–70`, `cmd/ailang-worldd/operator_finish_auth.go:93–106`.] |
| Inherited browser fixtures | The start and finish witnesses use their own fixture workspace, real localhost server, generated enrolment/signing keys, pinned launch/run commands and a new test Chrome profile. The finish browser test uses the real route fixture and the linked V3 card. The served asset/link, first Enter and virtual authenticator need headless Chrome outside. Daemon workbench/surface drills seed their own objects and do not assume production refs. `outside.sh chrome` uses exact inventory selectors and repeats three base/stage pairs. [`cmd/ailang-worldd/operator_finish_chrome_test.go:29–44,68–91,98–123`, `cmd/ailang-worldd/operator_browser_chrome_test.go:143`, `host/daemon/workbench_live_chrome_test.go:130`, `host/daemon/surface_follow_chrome_test.go:24`, `host/daemon/surface_live_chrome_test.go:22`.] |
| Whole/guard acceptance | Released tools from `env.sh`, short private HOME fixtures, scratch AILANG state/cache. Broker registry mock uses `httptest`, verifygate’s full integration includes listener-backed paths, and its release tools use pinned env. Run outside against baseline files. [`host/broker/registry_publish_test.go:116,1143`, `host/verifygate/mission_config_gate_test.go:272`.] |

### 5.4 Existing tests and helpers edited

| File / existing test | Change and retained assertions |
|---|---|
| `host/worktree/push_test.go`, `TestPushIsolatedDefinitiveRejection` | Add five rows and Git admin byte snapshots, retain all existing positive/refusal rows and exact outcome checks. The unmutated remote spoof runs raw plus boundary relay. |
| `host/store/operator_finish_push_test.go`, `TestFailOperatorFinishPush` | Add reserved v3 and schema-valid foreign kind/state rows. Existing qualifiers, positive transition, diagnostic, terminal repeat and evidence assertions remain. |
| `design_docs/sketches/operatoraction.ail`, `finishPushLine`, and `scripts/verify_ail.sh` | Add one inline projection input and increment its pinned count. Existing rows and function logic remain byte-for-byte apart from the preceding row’s comma. |
| `cmd/ailang-worldd/episode_finish_test.go`, shared `newFinishFixture` | One existing base commit invocation gets explicit identity flags. Test assertions are identical. Derived SHA and start fixture still come from real Git. |
| `cmd/ailang-worldd/operator_finish_successor_test.go` | New standalone guard test with two small subtests. It calls existing seams with no production hooks or new route. |

Each commit-creating git call added or carried by the edited fixtures:

| Call | Identity |
|---|---|
| `host/worktree/push_test.go:39,41,51`, base, remote tip and diverged commits in existing local push | `-c user.name=Fixture -c user.email=fixture@invalid` per call. |
| `host/worktree/push_test.go:89,91`, existing isolated test base and tip | Same explicit identity. |
| `host/worktree/push_test.go:166,168`, existing rejection base/tip | Same explicit identity. |
| New M1 remote-only `commit-tree` (stage `host/worktree/push_test.go:254–255`) | Same explicit identity. |
| `cmd/ailang-worldd/episode_finish_test.go:79`, base and new M2a retained commit (`operator_finish_successor_test.go:30`) | Same explicit identity on both calls. |
| `base-probes.sh`, two locale probe commits | Same explicit identity on each invocation. |

Inherited outside route includes the explicit-identity commit-tree in `operator_finish_route_test.go:417–418`, alternate bare SHA in `operator_finish_push_test.go:60`, and readback subject variants in `operator_finish_readback_test.go:221`. The production writer uses its pinned test committer. The new rows take no revoke path, never rely on the shared session revoke timing, and use no real gh or model CLI.

### 5.5 Stem selectors and asset inventories

The inventory scans matching Go stems, their finish-family callers (including helper files with no Test function), all direct QUICKSTART readers, pinned browser assets, CSP, golden fixtures and finish-status readers. `TestFinishProductionGHArgv`, credential/context roots, and named status/asset fixtures are explicitly guarded. Sandbox-safe groups are in `selectors.sh`, and the exact full groups run via `outside.sh` in both stages. The controller’s `stem-list.txt` contains the final cumulative list. Actual output follows.

````text stem-inventory-M1
FILE host/store/operator_finish_push_test.go TestCommitFinishRecord TestFailOperatorFinishPush TestNextOperatorFinishCard TestOperatorFinishAdmittedExpiry TestOperatorFinishCardExpiry TestOperatorFinishCardLink TestOperatorFinishCleanupCAS TestOperatorFinishCompletedLaunch TestOperatorFinishExpiryDispatchRace TestOperatorFinishLinkedCard TestOperatorFinishLinkedCardSchema9 TestOperatorFinishPushDispatch TestOperatorFinishPushReservation TestOperatorFinishPushStatus TestOperatorFinishReadiness TestOperatorFinishRemoteSteps TestPutLinkedVerbRequest
FILE host/worktree/push_test.go TestPushIsolatedAppliesConfigAndNeverForces TestPushIsolatedDefinitiveRejection TestPushIsolatedPassesAllowlistedEnv TestPushLocalNeverForces
NEGATIVE TestEpisodeFinishFabricatedS11h MISSING
SELECT cmd/ailang-worldd TestCLICredentialWriterSites|TestConfirmPageConfirmsWithAPasskeyInChrome|TestConfirmPageShowsTheFinishPromptInChrome|TestDemoPublishManifestAbsent|TestDemoSeedApprovalBudgetControl|TestDemoSeedApprovalControls|TestDemoSeedApprovalPacket|TestDemoSeedAuthenticatedCommits|TestDemoSeedCommitFailures|TestDemoSeedEndToEnd|TestDemoSeedHelpPreparation|TestDemoSeedM4bBoundaryControls|TestDemoSeedManifestReferences|TestDemoSeedPacketControls|TestDemoSeedPacketObjectControls|TestDemoSeedPreflightRefusals|TestDemoSeedProofStage|TestDemoSeedReadTestCheck|TestDemoSeedRejectsToolReportRefusals|TestDemoSeedRequiredIdentities|TestDemoSeedRosterKindMismatchRefuses|TestDemoSeedRosterPageControls|TestDemoSeedToolGuardControls|TestDemoSeedWhyNamedLinks|TestEpisodeFinishBytesAC8|TestEpisodeFinishCredentialsMismatch|TestEpisodeFinishDeclineAC7|TestEpisodeFinishDispatchAC9AC11AC12|TestEpisodeFinishOutcomesAC10|TestEpisodeFinishProtected|TestEpisodeFinishRecordFailureKeepsSession|TestEpisodeFinishRevokeFailureF10|TestFinishConfirmOnSurfaceInChrome|TestFinishProductionGHArgv|TestFinishProductionGHIdentity|TestFinishPromptIsTheGolden|TestFinishRepository|TestFinishRevokeSessionIDs|TestMarketingDocumentedServeSelectsStill|TestOperatorFakePresetEligibility|TestOperatorFileAllowanceOrigin|TestOperatorFilePublicationAdmission|TestOperatorFileReadbackMetadata|TestOperatorFilesReconcile|TestOperatorFinishCardState|TestOperatorFinishCleanupCredentialFreeze|TestOperatorFinishCleanupFences|TestOperatorFinishPushChildLock|TestOperatorFinishReadyRoute|TestOperatorFinishRouteWorker|TestOperatorFinishWalkthroughInChrome|TestOperatorMintRecovery|TestOperatorMintRecoveryArgs|TestOperatorMintRecoveryLockedRead|TestOperatorMintTokenReadback|TestOperatorProductionDeadlines|TestOperatorStartCollisions|TestOperatorStartOnce|TestOperatorStartWalkthroughInChrome|TestOperatorWorktreeDispositionCAS|TestOperatorWorktreeWindow|TestProfileInitAilangAndLifecycle|TestProfileInitGoRepo|TestProfileInitHelp|TestProfileInitPackageJSON|TestProfileInitPythonUvRepo|TestProfileInitQuickstartLineMatchesTheCLI|TestProfileInitRefusals|TestProfileInitShapesMatchTheMeasuredProfiles|TestProfileInitWritesNothingWhenACommandIsNotInItsToolchain|TestProfileInitWritesOnceExclusively|TestQuickstartAttendedStepsBoxMatchesSection9|TestQuickstartRunnerMintRecovery|TestQuickstartSection10FlagsMatchTheCLI|TestQuickstartSection11FlagsMatchTheCLI|TestQuickstartSection18CardMatchesThePage|TestQuickstartSection18FlagsMatchTheCLI|TestQuickstartSection19MatchesTheBar|TestQuickstartSection20MatchesTheFinishFlag|TestQuickstartSection22RunsVerbatim|TestQuickstartSection9FlagsMatchTheCLI|TestQuickstartServiceSectionMatchesTheCLIHelp|TestRunnerPathRefusalClasses|TestServeExamplesDirDefault|TestServeExecFlagsReachTheDaemonConfig|TestServeRunCapsFlags|TestSessionMintGrantsExpireWithTheSession|TestSessionRevokeByEpisode|TestSessionRootBudgets
SELECT host/appmanifest TestNarrowGrants|TestParseIsClosed|TestReadCatalog|TestShippedExampleIsValid|TestValidateRefusals
SELECT host/broker TestQuickstartProtectedContract|TestQuickstartSection10ProfilesLoad
SELECT host/daemon TestAGUIBudgetDerivation|TestAGUIClientDisconnectReturns|TestAGUIEntryValueEqualsLogRoute|TestAGUIGlobalCap|TestAGUIGoldenRun|TestAGUIInputErrors|TestAGUIQuickstartControl|TestAGUIRESTGapCrossed|TestAGUIReadPostureMatchesLog|TestAGUIReadStoreSeam|TestAGUIRejectsGET|TestAGUIResumeExact|TestAGUISeesDirectStoreCommit|TestAGUISeveranceResumable|TestAGUIShutdownEndsRuns|TestAGUISlowBodyNeverTruncates|TestAGUISlowReaderCutIsResumable|TestAGUIStockClientStateResume|TestAGUIStoreErrorIsRunError|TestApprovalRoutesRefuseForeignHost|TestApprovalRoutesRegistered|TestApprovePageRoutes|TestConfirmPageAssetsServed|TestConfirmRoutesRegistered|TestConfirmationCardServed|TestConfirmationLinksRequireVerifiedEpisodeAndRecordedFinish|TestDaemonCallerInventoryAliasControl|TestDaemonCredentialWriterSites|TestDaemonDependencyAllowlist|TestDecidePageAssets|TestDecidePageFieldTable|TestEpisodeFinishApproveRefusesRecord|TestEpisodeFinishAuthorizationPrecedesBody|TestEpisodeFinishOperatorProofAC11|TestEpisodeFinishOperatorProofExpiryBoundary|TestEpisodeFinishRecordRechecksScopeExpiry|TestEpisodeFinishRecordReuseAndSingleUse|TestEpisodeFinishScopeExpiry|TestEpisodeFinishTerminalApprovalReuse|TestExecStartupRefusalTable|TestMCPAmbientExportsAbsent|TestMCPCrossSurfaceExactSet|TestMCPQuickstartPayloadsVerbatim|TestMCPToolsListMatchesAgentCard|TestOperatorAdmissionHTTP|TestOperatorCardAssets|TestOperatorConfirmHTTP|TestOperatorConfirmProjection|TestOperatorConfirmationAdmissionNeighbours|TestOperatorFinishAdmission|TestOperatorFinishCardRejectsForeignPRLink|TestOperatorFinishLinkedCard|TestOperatorLinksProjection|TestOperatorReplayConflicts|TestOperatorReviewRefusesForgedCatalogue|TestQuickstartDecisionPacketSection|TestRequestsJSONConfirmations|TestRequestsJSONConfirmationsGolden|TestSeToolsA2AEndToEnd|TestSeToolsA2APostEffectFailureIsMapped|TestSeToolsE2EBinaryVersions|TestSeToolsExamplesSearchWithoutCorpusRefuses|TestSeToolsMCPEndToEnd|TestSeToolsMCPPostEffectFailureIsLogged|TestSeToolsMCPVisibilityFollowsGrants|TestSeToolsModuleRootResolvesBareImports|TestSeToolsPackageCacheResolvesRegistryImports|TestSeToolsQuickstartPayloadsVerbatim|TestSeToolsSurfaceTaggedInLog|TestSeToolsWorkspaceExecWithoutProfileRefuses|TestSurfaceAppRoutes|TestSurfaceFollowChrome|TestSurfaceFontRoute|TestSurfaceLiveChrome|TestSurfaceModelLiveCursor|TestSurfacePage|TestSurfaceScriptRoute|TestSurfaceSecurityHeaders|TestSurfaceVerbOutcomes|TestWorkbenchLiveChromeDrill|TestWorkbenchLiveQuickstartControl|TestWorkbenchPacketEvidenceOnlyThroughRowOneOhFive|TestWorkbenchPacketRefusals|TestWorkbenchPacketValidated|TestWorkspaceExecEpisodeSelectsItsProfile
SELECT host/store TestCommitFinishRecord|TestFailOperatorFinishPush|TestNextOperatorFinishCard|TestNoNewDeadlineFreeStoreReads|TestOperatorActionLifecycleLaw|TestOperatorDerivationLaws|TestOperatorFinishAdmittedExpiry|TestOperatorFinishCardExpiry|TestOperatorFinishCardLink|TestOperatorFinishCleanupCAS|TestOperatorFinishCompletedLaunch|TestOperatorFinishExpiryDispatchRace|TestOperatorFinishLinkedCard|TestOperatorFinishLinkedCardSchema9|TestOperatorFinishPushDispatch|TestOperatorFinishPushReservation|TestOperatorFinishPushStatus|TestOperatorFinishReadiness|TestOperatorFinishRemoteSteps|TestOperatorSchema10|TestOperatorSchema10Constraints|TestProductionContextRoots|TestProductionGoSurface|TestPutLinkedVerbRequest|TestStoreDeadlineGuardDynamic|TestStoreSurfaceTakesContext
SELECT host/surfacepage TestAddressHintsArePinned|TestConfirmCardGolden|TestConfirmPageAssets|TestConfirmPageFailsClosed|TestConfirmPageFieldTable|TestConfirmPageMessage|TestConfirmPageRendersText|TestConfirmPageShowsRefusals|TestConfirmPageStates|TestConfirmPageSubmitsAPasskey|TestConfirmPageSubmitsAnSSHSIG|TestGlyphsSevenBranes|TestHeadCameraUsesTimelineGeometry|TestHistoricalHeadSliceRetainsTheScene|TestLayoutDeterministic|TestLayoutGolden|TestLayoutRigFacts|TestLinksAndBadges|TestNeedsYouConfirmationEmbeddedNewline|TestNeedsYouConfirmationsNonArray|TestNeedsYouListsConfirmations|TestNeedsYouListsDecisions|TestOperatorBarStartReview|TestOperatorCardLinkAllowlist|TestOperatorCardStatusDisconnected|TestOperatorDuplicateTap|TestOperatorFinishBarReview|TestOperatorLinkAllowlist|TestOperatorLiteralTask|TestOperatorOtherVerbParity|TestOperatorPanelLatest|TestOperatorPanelNetwork|TestOperatorReconnect|TestPreviewScriptMatchesEmbeddedBundle|TestRelativeTimeBoundaries|TestSurfaceAppFollow|TestSurfaceAppMatchesWorkingCopy|TestSurfaceAppNoRootAttributeSelector|TestSurfaceAppPure|TestSurfaceAppShellAssembly|TestSurfaceAppTextIsSelectable|TestSurfaceAppVerbs|TestSurfaceDisplayTitle|TestSurfaceModelDeterministic|TestSurfaceModelGolden|TestSurfaceModelRules|TestSurfaceModelTitles|TestSurfaceModelToday|TestSurfaceStackModelGolden|TestSurfaceStackModelRules|TestVerbDecidePrefixBoundary
SELECT host/worktree TestPushIsolatedAppliesConfigAndNeverForces|TestPushIsolatedDefinitiveRejection|TestPushIsolatedPassesAllowlistedEnv|TestPushLocalNeverForces
````

````text stem-inventory-M2a
FILE cmd/ailang-worldd/episode_finish_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE cmd/ailang-worldd/operator_finish_successor_test.go TestAwaitVerbConfirmationEnds TestCanonicalFinishArgv TestEpisodeFinishApprovalReuse TestEpisodeFinishAttributionCommitDryRunAC5AC6 TestEpisodeFinishBytesAC8 TestEpisodeFinishChangeBaseNewestFirstParent TestEpisodeFinishChecksAC3 TestEpisodeFinishCredentialsMismatch TestEpisodeFinishDeclineAC7 TestEpisodeFinishDetachAfterRecord TestEpisodeFinishDetachedPushFailedRefuses TestEpisodeFinishDispatchAC9AC11AC12 TestEpisodeFinishFenceAC1 TestEpisodeFinishFinishedRerun TestEpisodeFinishFixupBranchMovedRefuses TestEpisodeFinishFixupKilledAfterCommitNotFinished TestEpisodeFinishFixupReattach TestEpisodeFinishFixupRound TestEpisodeFinishHelp TestEpisodeFinishInfersPresetFromStartRecord TestEpisodeFinishOutcomesAC10 TestEpisodeFinishProtected TestEpisodeFinishRecordFailureKeepsSession TestEpisodeFinishRerunAC10 TestEpisodeFinishResumeAC13 TestEpisodeFinishResumeGuards TestEpisodeFinishReuseTermsEach TestEpisodeFinishRevokeFailureF10 TestEpisodeFinishRevokeRealErrorIsF10 TestEpisodeFinishStaleRoundBodyRefused TestEpisodeFinishUnsandboxedAC4 TestEpisodeFinishValidationAC2 TestFinishConfirmOnSurfaceDispatchesTheNamedDecision TestFinishConfirmOnSurfaceKeepsTheCommit TestFinishConfirmOnSurfaceOpensThePR TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck TestFinishConfirmOnSurfaceRefusesBeforeTheStore TestFinishConfirmOnSurfaceRerunsAndTypedPrompt TestFinishConfirmOnSurfaceResumeReusesTheApproval TestFinishProductionGHArgv TestFinishProductionGHIdentity TestFinishRepository TestFinishVerbRequestFields TestOperatorCommitFailed TestOperatorCommitFailureInputRecheck TestOperatorCommitIdentity TestOperatorCommitReconcile TestOperatorCommitReservationFence TestOperatorCommitResumeReserved TestOperatorFinishAuth TestOperatorFinishAuthInstall TestOperatorFinishBodyChecks TestOperatorFinishCaptureBounds TestOperatorFinishCardState TestOperatorFinishChecks TestOperatorFinishCleanupCredentialFreeze TestOperatorFinishCleanupFences TestOperatorFinishConfigReplacement TestOperatorFinishF1 TestOperatorFinishJournalOnce TestOperatorFinishManifestCapture TestOperatorFinishNoProof TestOperatorFinishPrep TestOperatorFinishPrepExpiry TestOperatorFinishProofScope TestOperatorFinishPushChildLock TestOperatorFinishReadReplacement TestOperatorFinishReadiness TestOperatorFinishReadyRoute TestOperatorFinishResumeEvidence TestOperatorFinishRouteWorker TestOperatorFinishStale TestOperatorFinishSuccessorAdmissionRefused TestOperatorFinishTTYParity TestOperatorFinishToolPins TestOperatorFinishUnsandboxed TestOperatorFinishVerbArgv TestOperatorFinishWalkthroughInChrome TestOperatorFinishWorktreeFence TestOperatorFinishWorldEvidence TestPollVerbRequestRechecks TestPutFinishVerbRequestRefusals TestReadBackFinishDecision TestSurfaceCardLinks
FILE host/store/operator_finish_push_test.go TestCommitFinishRecord TestFailOperatorFinishPush TestNextOperatorFinishCard TestOperatorFinishAdmittedExpiry TestOperatorFinishCardExpiry TestOperatorFinishCardLink TestOperatorFinishCleanupCAS TestOperatorFinishCompletedLaunch TestOperatorFinishExpiryDispatchRace TestOperatorFinishLinkedCard TestOperatorFinishLinkedCardSchema9 TestOperatorFinishPushDispatch TestOperatorFinishPushReservation TestOperatorFinishPushStatus TestOperatorFinishReadiness TestOperatorFinishRemoteSteps TestPutLinkedVerbRequest
FILE host/worktree/push_test.go TestPushIsolatedAppliesConfigAndNeverForces TestPushIsolatedDefinitiveRejection TestPushIsolatedPassesAllowlistedEnv TestPushLocalNeverForces
NEGATIVE TestEpisodeFinishFabricatedS11h MISSING
SELECT cmd/ailang-worldd TestAwaitVerbConfirmationEnds|TestCLICredentialWriterSites|TestCanonicalFinishArgv|TestConfirmPageConfirmsWithAPasskeyInChrome|TestConfirmPageShowsTheFinishPromptInChrome|TestDemoPublishManifestAbsent|TestDemoSeedApprovalBudgetControl|TestDemoSeedApprovalControls|TestDemoSeedApprovalPacket|TestDemoSeedAuthenticatedCommits|TestDemoSeedCommitFailures|TestDemoSeedEndToEnd|TestDemoSeedHelpPreparation|TestDemoSeedM4bBoundaryControls|TestDemoSeedManifestReferences|TestDemoSeedPacketControls|TestDemoSeedPacketObjectControls|TestDemoSeedPreflightRefusals|TestDemoSeedProofStage|TestDemoSeedReadTestCheck|TestDemoSeedRejectsToolReportRefusals|TestDemoSeedRequiredIdentities|TestDemoSeedRosterKindMismatchRefuses|TestDemoSeedRosterPageControls|TestDemoSeedToolGuardControls|TestDemoSeedWhyNamedLinks|TestEpisodeFinishApprovalReuse|TestEpisodeFinishAttributionCommitDryRunAC5AC6|TestEpisodeFinishBytesAC8|TestEpisodeFinishChangeBaseNewestFirstParent|TestEpisodeFinishChecksAC3|TestEpisodeFinishCredentialsMismatch|TestEpisodeFinishDeclineAC7|TestEpisodeFinishDetachAfterRecord|TestEpisodeFinishDetachedPushFailedRefuses|TestEpisodeFinishDispatchAC9AC11AC12|TestEpisodeFinishFenceAC1|TestEpisodeFinishFinishedRerun|TestEpisodeFinishFixupBranchMovedRefuses|TestEpisodeFinishFixupKilledAfterCommitNotFinished|TestEpisodeFinishFixupReattach|TestEpisodeFinishFixupRound|TestEpisodeFinishHelp|TestEpisodeFinishInfersPresetFromStartRecord|TestEpisodeFinishOutcomesAC10|TestEpisodeFinishProtected|TestEpisodeFinishRecordFailureKeepsSession|TestEpisodeFinishRerunAC10|TestEpisodeFinishResumeAC13|TestEpisodeFinishResumeGuards|TestEpisodeFinishReuseTermsEach|TestEpisodeFinishRevokeFailureF10|TestEpisodeFinishRevokeRealErrorIsF10|TestEpisodeFinishStaleRoundBodyRefused|TestEpisodeFinishUnsandboxedAC4|TestEpisodeFinishValidationAC2|TestFinishConfirmOnSurfaceDispatchesTheNamedDecision|TestFinishConfirmOnSurfaceInChrome|TestFinishConfirmOnSurfaceKeepsTheCommit|TestFinishConfirmOnSurfaceOpensThePR|TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision|TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck|TestFinishConfirmOnSurfaceRefusesBeforeTheStore|TestFinishConfirmOnSurfaceRerunsAndTypedPrompt|TestFinishConfirmOnSurfaceResumeReusesTheApproval|TestFinishMarkdownCLIRefusalsLoopback|TestFinishMarkdownOrderCapAndAC5|TestFinishProductionGHArgv|TestFinishProductionGHIdentity|TestFinishPromptIsTheGolden|TestFinishRepository|TestFinishRevokeSessionIDs|TestFinishSharedScrubVectors|TestFinishVerbRequestFields|TestMarketingDocumentedServeSelectsStill|TestOperatorCommitFailed|TestOperatorCommitFailureInputRecheck|TestOperatorCommitIdentity|TestOperatorCommitReconcile|TestOperatorCommitReservationFence|TestOperatorCommitResumeReserved|TestOperatorFakePresetEligibility|TestOperatorFileAllowanceOrigin|TestOperatorFilePublicationAdmission|TestOperatorFileReadbackMetadata|TestOperatorFilesReconcile|TestOperatorFinishAuth|TestOperatorFinishAuthInstall|TestOperatorFinishBodyChecks|TestOperatorFinishCaptureBounds|TestOperatorFinishCardState|TestOperatorFinishChecks|TestOperatorFinishCleanupCredentialFreeze|TestOperatorFinishCleanupFences|TestOperatorFinishConfigReplacement|TestOperatorFinishF1|TestOperatorFinishJournalOnce|TestOperatorFinishManifestCapture|TestOperatorFinishNoProof|TestOperatorFinishPrep|TestOperatorFinishPrepExpiry|TestOperatorFinishProofScope|TestOperatorFinishPushChildLock|TestOperatorFinishReadReplacement|TestOperatorFinishReadiness|TestOperatorFinishReadyRoute|TestOperatorFinishResumeEvidence|TestOperatorFinishRouteWorker|TestOperatorFinishStale|TestOperatorFinishSuccessorAdmissionRefused|TestOperatorFinishTTYParity|TestOperatorFinishToolPins|TestOperatorFinishUnsandboxed|TestOperatorFinishVerbArgv|TestOperatorFinishWalkthroughInChrome|TestOperatorFinishWorktreeFence|TestOperatorFinishWorldEvidence|TestOperatorMintRecovery|TestOperatorMintRecoveryArgs|TestOperatorMintRecoveryLockedRead|TestOperatorMintTokenReadback|TestOperatorProductionDeadlines|TestOperatorStartCollisions|TestOperatorStartOnce|TestOperatorStartWalkthroughInChrome|TestOperatorWorktreeDispositionCAS|TestOperatorWorktreeWindow|TestPasskeyFixtureGeneratorRefuses|TestPasskeyPageRecordsTheFixtures|TestPollVerbRequestRechecks|TestPresetCheckMatcherUsesProfileGrammarAndTimeout|TestPresetDeclineAndNoTerminal|TestPresetDerivedCollisionsAndExistingBranch|TestPresetInitSeToolsModeAndModel|TestPresetRefusalsBeforeDaemon|TestPresetSharedGraderVectors|TestPresetStartLocalBaseAndPinnedHistory|TestPresetVerbsAndService|TestProfileInitAilangAndLifecycle|TestProfileInitGoRepo|TestProfileInitHelp|TestProfileInitPackageJSON|TestProfileInitPythonUvRepo|TestProfileInitQuickstartLineMatchesTheCLI|TestProfileInitRefusals|TestProfileInitShapesMatchTheMeasuredProfiles|TestProfileInitWritesNothingWhenACommandIsNotInItsToolchain|TestProfileInitWritesOnceExclusively|TestPutFinishVerbRequestRefusals|TestQuickstartAttendedStepsBoxMatchesSection9|TestQuickstartRunnerMintRecovery|TestQuickstartSection10FlagsMatchTheCLI|TestQuickstartSection11FlagsMatchTheCLI|TestQuickstartSection18CardMatchesThePage|TestQuickstartSection18FlagsMatchTheCLI|TestQuickstartSection19MatchesTheBar|TestQuickstartSection20MatchesTheFinishFlag|TestQuickstartSection22RunsVerbatim|TestQuickstartSection9FlagsMatchTheCLI|TestQuickstartServiceSectionMatchesTheCLIHelp|TestReadBackFinishDecision|TestRunnerPathRefusalClasses|TestServeExamplesDirDefault|TestServeExecFlagsReachTheDaemonConfig|TestServeRunCapsFlags|TestSessionMintGrantsExpireWithTheSession|TestSessionRevokeByEpisode|TestSessionRootBudgets|TestSurfaceCardLinks|TestSurfaceIndexFetchReports|TestSurfaceIndexFlagRefusals|TestSurfaceIndexHelp|TestSurfaceIndexLoadRig|TestSurfaceIndexRigBounds|TestSurfaceIndexRigFlagRefusals|TestSurfaceIndexValidate|TestVerbBarEpisodeReportInChrome|TestVerbBarWhyInChrome|TestVerbRouteWhyIsTheCLIs|TestWhyBarAdmissionIsTheCLIs|TestWhyCharacterisedPaths|TestWriteFileAtomic
SELECT host/appmanifest TestNarrowGrants|TestParseIsClosed|TestReadCatalog|TestShippedExampleIsValid|TestValidateRefusals
SELECT host/broker TestQuickstartProtectedContract|TestQuickstartSection10ProfilesLoad
SELECT host/daemon TestAGUIBudgetDerivation|TestAGUIClientDisconnectReturns|TestAGUIEntryValueEqualsLogRoute|TestAGUIGlobalCap|TestAGUIGoldenRun|TestAGUIInputErrors|TestAGUIQuickstartControl|TestAGUIRESTGapCrossed|TestAGUIReadPostureMatchesLog|TestAGUIReadStoreSeam|TestAGUIRejectsGET|TestAGUIResumeExact|TestAGUISeesDirectStoreCommit|TestAGUISeveranceResumable|TestAGUIShutdownEndsRuns|TestAGUISlowBodyNeverTruncates|TestAGUISlowReaderCutIsResumable|TestAGUIStockClientStateResume|TestAGUIStoreErrorIsRunError|TestApprovalRoutesRefuseForeignHost|TestApprovalRoutesRegistered|TestApprovePageRoutes|TestConfirmPageAssetsServed|TestConfirmRoutesRegistered|TestConfirmationCardServed|TestConfirmationLinksRequireVerifiedEpisodeAndRecordedFinish|TestDaemonCallerInventoryAliasControl|TestDaemonCredentialWriterSites|TestDaemonDependencyAllowlist|TestDecidePageAssets|TestDecidePageFieldTable|TestEpisodeFinishApproveRefusesRecord|TestEpisodeFinishAuthorizationPrecedesBody|TestEpisodeFinishOperatorProofAC11|TestEpisodeFinishOperatorProofExpiryBoundary|TestEpisodeFinishRecordRechecksScopeExpiry|TestEpisodeFinishRecordReuseAndSingleUse|TestEpisodeFinishScopeExpiry|TestEpisodeFinishTerminalApprovalReuse|TestExecStartupRefusalTable|TestMCPAmbientExportsAbsent|TestMCPCrossSurfaceExactSet|TestMCPQuickstartPayloadsVerbatim|TestMCPToolsListMatchesAgentCard|TestOperatorAdmissionHTTP|TestOperatorCardAssets|TestOperatorConfirmHTTP|TestOperatorConfirmProjection|TestOperatorConfirmationAdmissionNeighbours|TestOperatorFinishAdmission|TestOperatorFinishCardRejectsForeignPRLink|TestOperatorFinishLinkedCard|TestOperatorLinksProjection|TestOperatorReplayConflicts|TestOperatorReviewRefusesForgedCatalogue|TestQuickstartDecisionPacketSection|TestRequestsJSONConfirmations|TestRequestsJSONConfirmationsGolden|TestSeToolsA2AEndToEnd|TestSeToolsA2APostEffectFailureIsMapped|TestSeToolsE2EBinaryVersions|TestSeToolsExamplesSearchWithoutCorpusRefuses|TestSeToolsMCPEndToEnd|TestSeToolsMCPPostEffectFailureIsLogged|TestSeToolsMCPVisibilityFollowsGrants|TestSeToolsModuleRootResolvesBareImports|TestSeToolsPackageCacheResolvesRegistryImports|TestSeToolsQuickstartPayloadsVerbatim|TestSeToolsSurfaceTaggedInLog|TestSeToolsWorkspaceExecWithoutProfileRefuses|TestSurfaceAppRoutes|TestSurfaceFollowChrome|TestSurfaceFontRoute|TestSurfaceLiveChrome|TestSurfaceModelLiveCursor|TestSurfacePage|TestSurfaceScriptRoute|TestSurfaceSecurityHeaders|TestSurfaceVerbOutcomes|TestWorkbenchLiveChromeDrill|TestWorkbenchLiveQuickstartControl|TestWorkbenchPacketEvidenceOnlyThroughRowOneOhFive|TestWorkbenchPacketRefusals|TestWorkbenchPacketValidated|TestWorkspaceExecEpisodeSelectsItsProfile
SELECT host/store TestCommitFinishRecord|TestFailOperatorFinishPush|TestNextOperatorFinishCard|TestNoNewDeadlineFreeStoreReads|TestOperatorActionLifecycleLaw|TestOperatorDerivationLaws|TestOperatorFinishAdmittedExpiry|TestOperatorFinishCardExpiry|TestOperatorFinishCardLink|TestOperatorFinishCleanupCAS|TestOperatorFinishCompletedLaunch|TestOperatorFinishExpiryDispatchRace|TestOperatorFinishLinkedCard|TestOperatorFinishLinkedCardSchema9|TestOperatorFinishPushDispatch|TestOperatorFinishPushReservation|TestOperatorFinishPushStatus|TestOperatorFinishReadiness|TestOperatorFinishRemoteSteps|TestOperatorSchema10|TestOperatorSchema10Constraints|TestProductionContextRoots|TestProductionGoSurface|TestPutLinkedVerbRequest|TestStoreDeadlineGuardDynamic|TestStoreSurfaceTakesContext
SELECT host/surfacepage TestAddressHintsArePinned|TestConfirmCardGolden|TestConfirmPageAssets|TestConfirmPageFailsClosed|TestConfirmPageFieldTable|TestConfirmPageMessage|TestConfirmPageRendersText|TestConfirmPageShowsRefusals|TestConfirmPageStates|TestConfirmPageSubmitsAPasskey|TestConfirmPageSubmitsAnSSHSIG|TestGlyphsSevenBranes|TestHeadCameraUsesTimelineGeometry|TestHistoricalHeadSliceRetainsTheScene|TestLayoutDeterministic|TestLayoutGolden|TestLayoutRigFacts|TestLinksAndBadges|TestNeedsYouConfirmationEmbeddedNewline|TestNeedsYouConfirmationsNonArray|TestNeedsYouListsConfirmations|TestNeedsYouListsDecisions|TestOperatorBarStartReview|TestOperatorCardLinkAllowlist|TestOperatorCardStatusDisconnected|TestOperatorDuplicateTap|TestOperatorFinishBarReview|TestOperatorLinkAllowlist|TestOperatorLiteralTask|TestOperatorOtherVerbParity|TestOperatorPanelLatest|TestOperatorPanelNetwork|TestOperatorReconnect|TestPreviewScriptMatchesEmbeddedBundle|TestRelativeTimeBoundaries|TestSurfaceAppFollow|TestSurfaceAppMatchesWorkingCopy|TestSurfaceAppNoRootAttributeSelector|TestSurfaceAppPure|TestSurfaceAppShellAssembly|TestSurfaceAppTextIsSelectable|TestSurfaceAppVerbs|TestSurfaceDisplayTitle|TestSurfaceModelDeterministic|TestSurfaceModelGolden|TestSurfaceModelRules|TestSurfaceModelTitles|TestSurfaceModelToday|TestSurfaceStackModelGolden|TestSurfaceStackModelRules|TestVerbDecidePrefixBoundary
SELECT host/worktree TestPushIsolatedAppliesConfigAndNeverForces|TestPushIsolatedDefinitiveRejection|TestPushIsolatedPassesAllowlistedEnv|TestPushLocalNeverForces
````

### 5.6 Named mutation ledger

````text named-ledger
MUTANT_PARSER_CONTROL TestMutantPositive/row
j464-ctl-must-die KILLED TestPushIsolatedDefinitiveRejection/non-fast-forward
j464-ctl-must-live SURVIVED TestPushIsolatedDefinitiveRejection/non-fast-forward
j464-nff-accepts-remote-prefix KILLED TestPushIsolatedDefinitiveRejection/remote-spoof
j464-nff-prefix-match KILLED TestPushIsolatedDefinitiveRejection/fetch-first
j464-hook-sha-dropped KILLED TestPushIsolatedDefinitiveRejection/pre-receive/wrong-sha
j464-lc-all-dropped KILLED TestPushIsolatedDefinitiveRejection/child-locale
j464-exit-not-128 KILLED TestPushIsolatedDefinitiveRejection/other-exit
j464-status-failed-first KILLED TestOperatorDerivationLaws
j464-store-state-only-dropped SURVIVED TestFailOperatorFinishPush/start-with-foreign-push
j464-store-kind-plus-state-dropped KILLED TestFailOperatorFinishPush/start-with-foreign-push
j464-store-kind-dropped EQUIVALENT-PROVEN TestFailOperatorFinishPush/start-with-foreign-push
j464-store-version-not1 KILLED TestFailOperatorFinishPush/reserved-version-three
j465-spoof-raw-only-control SURVIVED TestPushIsolatedDefinitiveRejection/remote-spoof
j465-ail-failed-first KILLED finishPushLine_test_10
successor-empty-review KILLED TestOperatorFinishSuccessorAdmissionRefused/empty-review
successor-signed-empty KILLED TestOperatorFinishSuccessorAdmissionRefused/signed-empty-preparation
successor-review-comment-live SURVIVED TestOperatorFinishSuccessorAdmissionRefused/empty-review
UNEXPECTED 0
ALL_DONE
````

Ledger path `/Users/voightkampff/.ailang/state/world-iter465/plan-scratch/rt-named-M2a/ledger`. Summary 12 KILLED, 4 SURVIVED, 1 EQUIVALENT-PROVEN. The cumulative outside replay uses `named-mutant-ids-M2a.txt`.

The anchor census uses the six judge-464 JSON specs at the pristine base. Every reused exact anchor for the eight survivors and controls matched once (with positive and missing controls). The script records the edit count, changed file hash, reruns the initial exact selected root, and classifies an attributed red or preservation. Any mismatch, compile error, timeout, skipped/missing row or unattributed rc is an instrument failure. The first status selector rehearsal incorrectly included `/finishPushLine`. The Go replay uses one top-level test and emits individual row diagnostics. The final selector is the exact root, and the separate AILANG selector is `finishPushLine_test_10`. No earlier instrument failure is filed as a behavioural kill.

## 6. Files, guards and gate scripts

| Guard | M1 sandbox rc | M2a sandbox rc | Outside contract |
|---|---:|---:|---|
| `build` | 0 | 0 | go build ./... |
| `test-compile` | 0 | 0 | go test -run '^$' on touched packages |
| `vet-native` | 0 | 0 | go vet on touched packages |
| `vet-linux` | 0 | 0 | GOOS=linux go vet on touched packages |
| `verifygate-plain` | 77 | 77 | whole host/verifygate, recorded fail set |
| `broker-plain` | 77 | 77 | whole host/broker, recorded fail set |
| `lawratchet-plain` | 0 | 0 | whole host/lawratchet, recorded fail set |
| `broker-named` | 77 | 77 | TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential |
| `lifecycle` | 0 | 0 | TestOperatorActionLifecycleLaw |
| `derivation` | 0 | 0 | TestOperatorDerivationLaws |
| `semantic-share` | 0 | 0 | scripts/semantic_share.sh --check |
| `semantic-arms` | 0 | 0 | scripts/test_semantic_share.sh |
| `verify-ail` | 0 | 0 | scripts/verify_ail.sh with AILANG v0.64.1 |

77 denotes an outside-only guard, **UNINFORMATIVE UNDER SANDBOX**. Local gates exit zero with exactly those deferred guards, and the raw local commit-guards collector exits 1 with all nine per-leg .rc files present. The outside collector requires all nine to be green or matched against the appropriate recorded fail set. AILANG verification reported 16 required identities, 42 named tests and 594 se-tools tests for both stages.

Go build and test compile are distinct legs. Stages run native and GOOS=linux vet and one gofmt check per touched Go file. Guard exit status is tabulated per leg, with `.rc`, `NOT-RUN` when missing, and all guards run regardless of earlier red. Workspace controls use an observed hash and line count or absence before/after. No guard generates an artificial write in the worktree.

````text bash-3.2-rehearsals
SHELL_LOGS /Users/voightkampff/.ailang/state/world-iter465/plan-scratch/rt-shell.krFNNr
BASH_VERSION 3.2.57(1)-release
accept.sh-syntax	0
apply.sh-syntax	0
base-probes.sh-syntax	0
callers.sh-syntax	0
commit-M1.sh-syntax	0
commit-M2a.sh-syntax	0
commit-guards.sh-syntax	0
env.sh-syntax	0
gates.sh-syntax	0
measure.sh-syntax	0
named-mutants.sh-syntax	0
numstat.sh-syntax	0
outside.sh-syntax	0
race-cmd.sh-syntax	0
race-safe.sh-syntax	0
rt-apply-verbatim.sh-syntax	0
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
ALL_DONE
````

````text scripts-executed
rt-base-probes rc=0
rt-gates-M1-final rc=0
rt-gates-M2a-final rc=0
rt-named-M2a rc=0
rt-race-safe rc=0
rt-race-cmd rc=0
rt-shell-rehearsal rc=0
rt-apply-verbatim rc=0
````

Go and timed script legs print path lengths. Default short scratch siblings are under the iteration state root and are unique to this invocation. Sticky legs use TMPDIR=60, AILANG_STATE_DIR=58 and AILANG_CACHE_DIR=58, a private 0700 child under a 1777 ancestor, and a bounded foreground command. Scratch log directory names do not become TMPDIR. No global TMPDIR or GOTMPDIR setting.

````bash env.sh
STATE="$HOME/.ailang/state/world-iter465"
S="$STATE/plan-scratch"
B=e2800306b1c905d21d01b2feb3d5745c228f8cf6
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
CMD_SUCCESSOR_SAFE="${CMD_SAFE%\)\$}|TestOperatorFinishSuccessorAdmissionRefused)\$"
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
# TREE M1 [fast|outside]
set -uo pipefail
TOOL_HOME=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOL_HOME/env.sh"
. "$TOOL_HOME/selectors.sh"
. "$TOOL_HOME/measure.sh"
T=$(cd "$1" && pwd -P) || exit 2
M=$2
mode=$3
case "$M:$mode" in M1:fast|M2a:fast|M1:outside|M2a:outside) ;; *) exit 2;; esac
L=$(mktemp -d "${EXEC_LOG_ROOT:-$S}/accept.$M.$mode.XXXXXX") || exit 2
echo "ACCEPT_LOGS $L"
python3 "$TOOL_HOME/failset.py" --control || exit 2
python3 "$TOOL_HOME/stem-inventory.py" "$T" "$TOOL_HOME/changed-$M" > "$L/inventory" || exit 2
grep -Fx 'NEGATIVE TestEpisodeFinishFabricatedS11h MISSING' "$L/inventory" || exit 2
bad=0
export PLAN_STICKY=1
leg() {
  local p=$1 sel=$2 name=${1##*/} r=0 base=
  measure_go "$T" "$L" "$name" "$p" 1250 -timeout 20m -v -run "$sel" || r=$?
  if [ "$r" -eq 0 ]; then
    if [ "$mode" = outside ] && [ -s "$L/$name.fails" ]; then
      case "$p" in cmd/ailang-worldd) base=cmd-plain;; host/daemon) base=daemon-plain;; host/store) base=store-plain;; host/broker) base=broker-plain;; host/worktree) base=worktree-plain;; host/surfacepage) base=surfacepage-plain;; esac
      # Real new rows and the exact existing finish root are required outright.
      if grep -Eq ' (TestOperatorFinishRouteWorker|TestOperatorFinishSuccessorAdmissionRefused|TestFailOperatorFinishPush|TestOperatorActionLifecycleLaw|TestOperatorDerivationLaws|TestPushIsolatedDefinitiveRejection)$' "$L/$name.fails" ||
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
    if [ "$M" = M2a ]; then
      leg cmd/ailang-worldd "$CMD_SUCCESSOR_SAFE"
    else
      leg cmd/ailang-worldd "$CMD_SAFE"
    fi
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
# TREE M1 [local|outside]. Local guards explicitly record outside legs at rc 77.
set -uo pipefail
TOOL_HOME=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOL_HOME/env.sh"
T=$(cd "$1" && pwd -P) || exit 2
M=$2
mode=${3:-local}
case "$M:$mode" in M1:local|M2a:local|M1:outside|M2a:outside) ;; *) exit 2;; esac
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
for fixed in docs/QUICKSTART.md host/store/operator_schema.sql design_docs/semantic-laws.json; do
  cmp "$S/rt-base/$fixed" "$T/$fixed" || bad=1
done
echo "QUICKSTART_SCHEMA_AND_LAW_INVENTORY_COMPARED $M"
while IFS= read -r f; do
  case "$f" in *.go) [ -z "$(cd "$T" && gofmt -l "$f")" ] || { echo "gofmt: $f"; bad=1; };; esac
done < "$TOOL_HOME/changed-$M"
set -- ./host/store/ ./host/worktree/
if [ "$M" = M2a ]; then set -- "$@" ./cmd/ailang-worldd/; fi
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
PLAN1=design_docs/planned/w-world-address-bar-verbs-v4s11h-sprint-plan.md
PLAN2=design_docs/planned/sprint_w-world-address-bar-verbs-v4s11h.json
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
# BASE_TREE STAGE_TREE M1|M2a. S11h (iteration 465). Production (non-test Go) caller census, base vs stage, with a firing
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
  local b h expected=$3
  if [ "$M" = M2a ]; then expected=${4:-$3}; fi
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
case "$M:$mode" in M1:focused|M2a:focused|M1:whole|M2a:whole|M1:chrome|M2a:chrome) ;; *) exit 2;; esac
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
for m in (["M1"] if milestone == "M1" else ["M1", "M2a"]):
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
    if [ "$M" = M2a ]; then
      leg race-cmd /bin/bash "$TOOL_HOME/race-cmd.sh" "$T"
      grep -E '^(RACE_|GO_LEG)' "$L/race-cmd.out" || true
    else
      echo "RACE_BUDGET cmd=0 daemon=0"
    fi
    PLAN_MUTATION_MODE=outside leg named /bin/bash "$TOOL_HOME/named-mutants.sh" "$T" "$L/named" "$M" "$TOOL_HOME/named-mutant-ids-$M.txt"
    sed '/^ALL_DONE$/d' "$L/named/ledger" 2>/dev/null || bad=1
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
# TREE LOGDIR M1|M2a [outside|local]. Always collect every guard.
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
case "$M:$mode" in M1:outside|M2a:outside|M1:local|M2a:local) ;; *) exit 2;; esac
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
set -uo pipefail
TOOL_HOME=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOL_HOME/env.sh"
. "$TOOL_HOME/measure.sh"
T=$(cd "$1" && pwd -P) || exit 2
L=$(mktemp -d "$S/rt-race-safe.XXXXXX") || exit 2
echo "RACE_LOGS $L"
export PLAN_STICKY=1
bad=0
for spec in 'host/store TestFailOperatorFinishPush|TestOperatorDerivationLaws' 'host/worktree TestPushIsolatedDefinitiveRejection'; do
  read -r pkg selector <<< "$spec"
  for n in 1 2 3; do
    for side in base stage; do
      tree="$S/rt-base"
      [ "$side" = base ] || tree="$T"
      tag="${pkg##*/}-$n-$side"
      if measure_go "$tree" "$L" "$tag" "$pkg" 350 -timeout 5m -race -v -run "^($selector)\$" && all_pass "$L" "$tag"; then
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
set -uo pipefail
TOOL_HOME=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOL_HOME/env.sh"
. "$TOOL_HOME/measure.sh"
T=$(cd "$1" && pwd -P) || exit 2
L=$(mktemp -d "$S/rt-race-cmd.XXXXXX") || exit 2
echo "RACE_LOGS $L"
export PLAN_STICKY=1
max=3
: > "$L/deltas"
bad=0
for ((n=1; n<=max; n++)); do
  for side in base stage; do
    tree="$S/rt-base"
    selector='^TestOperatorFinishManifestCapture$'
    if [ "$side" = stage ]; then
      tree="$T"
      selector='^(TestOperatorFinishManifestCapture|TestOperatorFinishSuccessorAdmissionRefused)$'
    fi
    tag="$n-$side"
    if measure_go "$tree" "$L" "$tag" cmd/ailang-worldd 350 -timeout 5m -race -v -skip "$CMD_SKIP" -run "$selector" &&
        all_pass "$L" "$tag"; then
      elapsed "$L/$tag.raw" > "$L/$tag.seconds" || bad=1
      grep -E '^--- PASS: TestOperatorFinish(ManifestCapture|SuccessorAdmissionRefused)' "$L/$tag.raw"
    else
      bad=1
    fi
  done
  if [ -s "$L/$n-base.seconds" ] && [ -s "$L/$n-stage.seconds" ]; then
    awk 'NR==1{b=$1} NR==2{printf "%.2f\n",$1-b}' "$L/$n-base.seconds" "$L/$n-stage.seconds" >> "$L/deltas"
    printf 'RACE_CMD_PAIR %s base=%s stage=%s delta=%s\n' "$n" "$(cat "$L/$n-base.seconds")" \
      "$(cat "$L/$n-stage.seconds")" "$(tail -1 "$L/deltas")"
  fi
done
awk -v count="$max" '
  NR==1||$1<min{min=$1}
  END{printf "RACE_CMD_MIN %.2fs caps cmd=12s daemon=10s pairs=%d\n",min,NR;exit !(NR==count&&min<=12)}
' "$L/deltas" || bad=1
echo ALL_DONE
exit "$bad"
````

````bash base-probes.sh
#!/bin/bash
set -euo pipefail
TOOL_HOME=$(cd "$(dirname "$0")" && pwd -P)
. "$TOOL_HOME/env.sh"
cd "$S/rt-base"
short_run 120 /bin/bash -s <<'PROBE'
set -eu
d="$TMPDIR/probe"
mkdir -p "$d/home"
export HOME="$d/home" GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null
git --version
git init -q "$d/local"
git init -q --bare "$d/bare.git"
git -C "$d/local" -c user.name=Fixture -c user.email=fixture@invalid commit --allow-empty -qm base
b=$(git -C "$d/local" rev-parse HEAD)
git -C "$d/local" -c user.name=Fixture -c user.email=fixture@invalid commit --allow-empty -qm tip
t=$(git -C "$d/local" rev-parse HEAD)
git -C "$d/local" push -q "$d/bare.git" "$t:refs/heads/world/probe"
for locale in C de_DE.UTF-8 fr_FR.UTF-8; do
  rc=0
  LC_ALL="$locale" LANGUAGE="$locale" git -C "$d/local" push "$d/bare.git" "$b:refs/heads/world/probe" >"$d/stderr" 2>&1 || rc=$?
  printf '%s exit=%s\n' "$locale" "$rc"
  sed -n '/^ ! /p' "$d/stderr"
  [ "$rc" = 1 ]
done
rc=0
LC_ALL=C git -C "$d/local" push "$d/missing.git" "$b:refs/heads/world/probe" >"$d/stderr" 2>&1 || rc=$?
printf 'missing transport exit=%s\n' "$rc"
sed -n '/^fatal:/p' "$d/stderr"
[ "$rc" = 128 ]
[ "$(git --git-dir="$d/bare.git" rev-parse refs/heads/world/probe)" = "$t" ]
[ "$(git -C "$d/local" rev-parse HEAD)" = "$t" ]
PROBE
printf 'WORLD_CHROME_COUNT %s positive_go_test %s\n' \
  "$(rg -c WORLD_CHROME .github/ | wc -l | tr -d ' ')" "$(rg -c 'go test' .github/workflows/ci.yml)"
awk 'END{print "N3_HEAD_LINES " NR}' <(sed -n '121,124p' cmd/ailang-worldd/operator_finish_readback.go)
awk 'END{print "N3_TITLE_LINES " NR}' <(sed -n '125,127p' cmd/ailang-worldd/operator_finish_readback.go)
echo ALL_DONE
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
' s11h "$S"
export PLAN_REHEARSE=1
for m in M1 M2a; do
  run "commit-$m-outside-dry" /bin/bash "$S/commit-$m.sh"
  for mode in focused whole chrome; do
    run "outside-$m-$mode-dry" /bin/bash "$S/outside.sh" "$S/st-$m" "$m" "$mode"
  done
  run "numstat-$m" /bin/bash "$S/numstat.sh" "$S/rt-base" "$S/st-$m" "$S/changed-$m"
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
    "cmd/ailang-worldd": ["TestFinishProductionGHArgv", "TestCLICredentialWriterSites", "TestSessionRootBudgets",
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
fake = "TestEpisodeFinishFabricatedS11h"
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
mode = os.environ.get("PLAN_MUTATION_MODE", "outside")
assert mode in {"sandbox", "outside"}, mode
rows = json.loads((scratch / "mutants-M1.json").read_text())
if milestone == "M2a":
    rows.extend(json.loads((scratch / "mutants-M2a.json").read_text()))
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
                print("EDIT_APPLIED", ident, edit["path"], "count=1", hashlib.sha256(data).hexdigest(),
                      hashlib.sha256(updated).hexdigest(), flush=True)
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
                    for assertion in re.findall(r"(?m)^\s+\S+\.go:\d+: (.*)$", raw):
                        if re.search(r"want|Go mirror|must|changed", assertion):
                            print("ATTRIBUTION", ident, assertion, flush=True)
                            break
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
    "id": "j464-ctl-must-die",
    "kind": "kill",
    "edits": [
      {
        "path": "host/worktree/push.go",
        "old": "\" ! [rejected] \"",
        "new": "\" ! [rejectedX] \""
      }
    ],
    "package": "host/worktree",
    "test": "TestPushIsolatedDefinitiveRejection",
    "subtest": "non-fast-forward",
    "selector": "^TestPushIsolatedDefinitiveRejection$/^non\\-fast\\-forward$"
  },
  {
    "id": "j464-ctl-must-live",
    "kind": "live",
    "edits": [
      {
        "path": "host/worktree/push.go",
        "old": "local status record for this exact refspec.",
        "new": "local status record for this very refspec."
      }
    ],
    "package": "host/worktree",
    "test": "TestPushIsolatedDefinitiveRejection",
    "subtest": "non-fast-forward",
    "selector": "^TestPushIsolatedDefinitiveRejection$/^non\\-fast\\-forward$"
  },
  {
    "id": "j464-nff-accepts-remote-prefix",
    "kind": "kill",
    "edits": [
      {
        "path": "host/worktree/push.go",
        "old": "strings.CutPrefix(line, \" ! [rejected] \")",
        "new": "strings.CutPrefix(strings.TrimPrefix(line, \"remote:\"), \" ! [rejected] \")"
      }
    ],
    "package": "host/worktree",
    "test": "TestPushIsolatedDefinitiveRejection",
    "subtest": "remote-spoof",
    "selector": "^TestPushIsolatedDefinitiveRejection$/^remote\\-spoof$"
  },
  {
    "id": "j464-nff-prefix-match",
    "kind": "kill",
    "edits": [
      {
        "path": "host/worktree/push.go",
        "old": "strings.TrimLeft(status, \" \") == ref+\" (non-fast-forward)\"",
        "new": "strings.HasPrefix(strings.TrimLeft(status, \" \"), ref)"
      }
    ],
    "package": "host/worktree",
    "test": "TestPushIsolatedDefinitiveRejection",
    "subtest": "fetch-first",
    "selector": "^TestPushIsolatedDefinitiveRejection$/^fetch\\-first$"
  },
  {
    "id": "j464-hook-sha-dropped",
    "kind": "kill",
    "edits": [
      {
        "path": "host/worktree/push.go",
        "old": "strings.TrimLeft(status, \" \") == ref+\" (pre-receive hook declined)\"",
        "new": "strings.HasSuffix(strings.TrimLeft(status, \" \"), \" -> \"+r.branch+\" (pre-receive hook declined)\")"
      }
    ],
    "package": "host/worktree",
    "test": "TestPushIsolatedDefinitiveRejection",
    "subtest": "pre-receive/wrong-sha",
    "selector": "^TestPushIsolatedDefinitiveRejection$/^pre\\-receive$/^wrong\\-sha$"
  },
  {
    "id": "j464-lc-all-dropped",
    "kind": "kill",
    "edits": [
      {
        "path": "host/worktree/worktree.go",
        "old": "cmd.Env = append(cmd.Env, \"LC_ALL=C\")",
        "new": "_ = 0"
      }
    ],
    "package": "host/worktree",
    "test": "TestPushIsolatedDefinitiveRejection",
    "subtest": "child-locale",
    "selector": "^TestPushIsolatedDefinitiveRejection$/^child\\-locale$"
  },
  {
    "id": "j464-exit-not-128",
    "kind": "kill",
    "edits": [
      {
        "path": "host/worktree/worktree.go",
        "old": "exit.ExitCode() == 1",
        "new": "exit.ExitCode() != 128"
      }
    ],
    "package": "host/worktree",
    "test": "TestPushIsolatedDefinitiveRejection",
    "subtest": "other-exit",
    "selector": "^TestPushIsolatedDefinitiveRejection$/^other\\-exit$"
  },
  {
    "id": "j464-status-failed-first",
    "kind": "kill",
    "edits": [
      {
        "path": "host/store/operator_finish_push.go",
        "old": "\tif j.PushPhase == \"reserved\" && j.PushKey.Version == OperatorFinishPushDispatched {\n\t\tif failed {",
        "new": "\tif failed && j.PushPhase == \"reserved\" {\n\t\treturn line + \"verified; push rejected; the runner stopped before opening a pull request\"\n\t}\n\tif j.PushPhase == \"reserved\" && j.PushKey.Version == OperatorFinishPushDispatched {\n\t\tif failed {"
      }
    ],
    "package": "host/store",
    "test": "TestOperatorDerivationLaws",
    "subtest": "",
    "selector": "^TestOperatorDerivationLaws$"
  },
  {
    "id": "j464-store-state-only-dropped",
    "kind": "live",
    "edits": [
      {
        "path": "host/store/operator_finish_push.go",
        "old": "owner=? AND kind='finish' AND state='awaiting-pr-confirmation'\n\t\tAND EXISTS",
        "new": "owner=? AND kind='finish'\n\t\tAND EXISTS"
      }
    ],
    "package": "host/store",
    "test": "TestFailOperatorFinishPush",
    "subtest": "start-with-foreign-push",
    "selector": "^TestFailOperatorFinishPush$/^start\\-with\\-foreign\\-push$"
  },
  {
    "id": "j464-store-kind-plus-state-dropped",
    "kind": "kill",
    "edits": [
      {
        "path": "host/store/operator_finish_push.go",
        "old": "owner=? AND kind='finish' AND state='awaiting-pr-confirmation'\n\t\tAND EXISTS",
        "new": "owner=?\n\t\tAND EXISTS"
      }
    ],
    "package": "host/store",
    "test": "TestFailOperatorFinishPush",
    "subtest": "start-with-foreign-push",
    "selector": "^TestFailOperatorFinishPush$/^start\\-with\\-foreign\\-push$"
  },
  {
    "id": "j464-store-kind-dropped",
    "kind": "equiv",
    "edits": [
      {
        "path": "host/store/operator_finish_push.go",
        "old": "owner=? AND kind='finish' AND state='awaiting-pr-confirmation'\n\t\tAND EXISTS",
        "new": "owner=? AND state='awaiting-pr-confirmation'\n\t\tAND EXISTS"
      }
    ],
    "package": "host/store",
    "test": "TestFailOperatorFinishPush",
    "subtest": "start-with-foreign-push",
    "selector": "^TestFailOperatorFinishPush$/^start\\-with\\-foreign\\-push$",
    "proof": "j464-store-kind-plus-state-dropped",
    "other_controls": [
      "j464-store-state-only-dropped"
    ]
  },
  {
    "id": "j464-store-version-not1",
    "kind": "kill",
    "edits": [
      {
        "path": "host/store/operator_finish_push.go",
        "old": "p.phase='reserved' AND p.version=2)",
        "new": "p.phase='reserved' AND p.version<>1)"
      }
    ],
    "package": "host/store",
    "test": "TestFailOperatorFinishPush",
    "subtest": "reserved-version-three",
    "selector": "^TestFailOperatorFinishPush$/^reserved\\-version\\-three$"
  },
  {
    "id": "j465-spoof-raw-only-control",
    "kind": "live",
    "edits": [
      {
        "path": "host/worktree/push.go",
        "old": "strings.CutPrefix(line, \" ! [rejected] \")",
        "new": "strings.CutPrefix(strings.TrimPrefix(line, \"remote:\"), \" ! [rejected] \")"
      },
      {
        "path": "host/worktree/push_test.go",
        "old": "\t\tassert(t, ctx, tool, remote, tip, spoof+\"\\n\", false, client, \"exit status 1\")",
        "new": "\t\t_ = tool // control: the raw Git sideband check above still executes"
      }
    ],
    "package": "host/worktree",
    "test": "TestPushIsolatedDefinitiveRejection",
    "subtest": "remote-spoof",
    "selector": "^TestPushIsolatedDefinitiveRejection$/^remote\\-spoof$"
  },
  {
    "id": "j465-ail-failed-first",
    "kind": "kill",
    "edits": [
      {
        "path": "design_docs/sketches/operatoraction.ail",
        "old": "  if phase == \"reserved\" && version == 2\n  then if failed",
        "new": "  if failed && phase == \"reserved\"\n  then \"${line}verified; push rejected; the runner stopped before opening a pull request\"\n  else if phase == \"reserved\" && version == 2\n  then if failed"
      }
    ],
    "package": "host/store",
    "test": "finishPushLine_test_10",
    "subtest": "",
    "selector": "^finishPushLine_test_10$",
    "driver": "ail"
  }
]
````

````json mutants-M2a.json
[
  {
    "id": "successor-empty-review",
    "kind": "kill",
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_manifest.go",
        "old": " || len(tree.Paths) == 0",
        "new": ""
      }
    ],
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishSuccessorAdmissionRefused",
    "subtest": "empty-review",
    "selector": "^TestOperatorFinishSuccessorAdmissionRefused$/^empty-review$"
  },
  {
    "id": "successor-signed-empty",
    "kind": "kill",
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_local.go",
        "old": " || len(m.Commit.Snapshot.Paths) == 0",
        "new": ""
      }
    ],
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishSuccessorAdmissionRefused",
    "subtest": "signed-empty-preparation",
    "selector": "^TestOperatorFinishSuccessorAdmissionRefused$/^signed-empty-preparation$"
  },
  {
    "id": "successor-review-comment-live",
    "kind": "live",
    "edits": [
      {
        "path": "cmd/ailang-worldd/operator_finish_manifest.go",
        "old": "var paths []string",
        "new": "var paths []string // Preserve path ordering below."
      }
    ],
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishSuccessorAdmissionRefused",
    "subtest": "empty-review",
    "selector": "^TestOperatorFinishSuccessorAdmissionRefused$/^empty-review$"
  }
]
````

````text changed-M1
design_docs/sketches/operatoraction.ail
host/store/operator_finish_push_test.go
host/worktree/push_test.go
scripts/verify_ail.sh
````

````text changed-M2a
cmd/ailang-worldd/episode_finish_test.go
cmd/ailang-worldd/operator_finish_successor_test.go
design_docs/sketches/operatoraction.ail
host/store/operator_finish_push_test.go
host/worktree/push_test.go
scripts/verify_ail.sh
````

````text named-mutant-ids.txt
j464-ctl-must-die
j464-ctl-must-live
j464-nff-accepts-remote-prefix
j464-nff-prefix-match
j464-hook-sha-dropped
j464-lc-all-dropped
j464-exit-not-128
j464-status-failed-first
j464-store-state-only-dropped
j464-store-kind-plus-state-dropped
j464-store-kind-dropped
j464-store-version-not1
j465-spoof-raw-only-control
j465-ail-failed-first
successor-empty-review
successor-signed-empty
successor-review-comment-live
````

````text named-mutant-ids-M1.txt
j464-ctl-must-die
j464-ctl-must-live
j464-nff-accepts-remote-prefix
j464-nff-prefix-match
j464-hook-sha-dropped
j464-lc-all-dropped
j464-exit-not-128
j464-status-failed-first
j464-store-state-only-dropped
j464-store-kind-plus-state-dropped
j464-store-kind-dropped
j464-store-version-not1
j465-spoof-raw-only-control
j465-ail-failed-first
````

````text named-mutant-ids-M2a.txt
j464-ctl-must-die
j464-ctl-must-live
j464-nff-accepts-remote-prefix
j464-nff-prefix-match
j464-hook-sha-dropped
j464-lc-all-dropped
j464-exit-not-128
j464-status-failed-first
j464-store-state-only-dropped
j464-store-kind-plus-state-dropped
j464-store-kind-dropped
j464-store-version-not1
j465-spoof-raw-only-control
j465-ail-failed-first
successor-empty-review
successor-signed-empty
successor-review-comment-live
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

From the exact mission worktree with these two plan files untracked, extract the `bash apply` fence and run it with `/bin/bash`. Do not edit the patch or hand-edit a stage. The executor invokes patch -p1 -E only, runs fast acceptance, and snapshots each cumulative milestone. Rehearsal selects two fresh archives in the scratch tree. The commit commands are controller-outside legs. Only the controller commits; its pristine baseline sets are inputs, and neither commit command reruns a pristine broad leg.

````bash apply
(
set -euo pipefail
export GIT_OPTIONAL_LOCKS=0
B=e2800306b1c905d21d01b2feb3d5745c228f8cf6
WT=/Users/voightkampff/.ailang-slots/ailang-world/world/exec-1
STATE="$HOME/.ailang/state/world-iter465"
S="$STATE/plan-scratch"
PLAN="$WT/design_docs/planned/w-world-address-bar-verbs-v4s11h-sprint-plan.md"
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
TOOL_HOME="$HOME/.ailang/state/world-iter465/plan-scratch"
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
TOOL_HOME="$HOME/.ailang/state/world-iter465/plan-scratch"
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
APPLY_OK M1
ACCEPT_OK M1 fast
SNAPSHOT_OK M1
ROUND_TRIP_OK M1 diff-r=0
APPLY_OK M2a
ACCEPT_OK M2a fast
SNAPSHOT_OK M2a
ROUND_TRIP_OK M2a diff-r=0
FINAL_APPLY_RC 0
````

## 8. S11i — the remainder

| Priority | Measured surface and prerequisite |
|---|---|
| 6. Complete successor | M2a measures both clean-worktree refusals. Start from the 41/90/75/31-line catalogue, prep, claim and card seams and the store dedup/journal measurements in §1.2. Prove an allowed terminal predecessor, atomic/checkpointed action-specific evidence carry, exact retained HEAD, a new signed action and one fresh V3 card. Independently mutate predecessor identity/state/effect proof, HEAD and worktree cleanliness, check digest/order/receipt/world entry, owner/review/digest and duplicate/old-card app authorization. Require pass controls, exact QUICKSTART walkthrough and a fresh cmd race budget. |
| 7. Second runner process | `cmd/ailang-worldd/operator_service_test.go:401–424` has a 24-line in-process lock witness. Use two actual fixture processes and acquire/release evidence under one credentials store without an attended World operation. |
| N3 | `cmd/ailang-worldd/operator_finish_readback.go:121–127` has the four-line HEAD fence and three-line title fence. At exact retained SHA, sign a fixture title mismatch and mutate just the title check plus the measured HEAD/title double. Existing `TestOperatorFinishRouteWorker` root needs an outside listener; make any new row independently selectable if possible. |
| Start-to-PR Chrome | One browser start → finish → exact PR URL, with lost reply and reconnect, three paired base/stage readings outside. Existing browser acceptance in S11h is inherited. |
| Judge-456 | Test first-bar-entry failure and diagnostics at current `operator_finish_chrome_test.go:98–123`, fix the stale “moved unchanged” comment at `operator_finish_route_test.go:34–36`, add already-decided/unread card browser coverage, and measure `j-app-live-noconnected` in a double. Keep the route-backed outcome/bytes/expiry/state guards and existing DOM controls. |

## Appendix P. Compiled patches

Patches below are incremental, generated from the compiled, vetted and gofmt-clean stages. The rehearsal compares every file against its cumulative stage with `diff -r`.

### M1 — Judge-464 behavioural guards

````diff M1
--- a/design_docs/sketches/operatoraction.ail
+++ b/design_docs/sketches/operatoraction.ail
@@ -366,7 +366,9 @@
   (("abc", "vr-1", "reserved", 3, true, false),
    "local commit abc retained; PR confirmation vr-1 expired before the push was admitted; the commit stays local and unpushed, and the World app does not offer a fresh finish review for a committed worktree yet"),
   (("abc", "vr-1", "reserved", 2, false, true),
-   "local commit abc retained; PR confirmation vr-1 verified; push rejected; the runner stopped before opening a pull request")
+   "local commit abc retained; PR confirmation vr-1 verified; push rejected; the runner stopped before opening a pull request"),
+  (("abc", "vr-1", "reserved", 1, false, true),
+   "local commit abc retained; PR confirmation vr-1 verified; the push is admitted until the card expires")
 ]
 {
   let line = "local commit ${sha} retained; PR confirmation ${request} "
--- a/host/store/operator_finish_push_test.go
+++ b/host/store/operator_finish_push_test.go
@@ -212,6 +212,20 @@
 		defer operatorExec(t, c, edit, "reserved", push)
 		refuse(t, ctx, key, ErrOperatorConflict)
 	})
+	t.Run("reserved-version-three", func(t *testing.T) {
+		const edit = "UPDATE operator_action_steps SET version=? WHERE kind='push' AND identity=?"
+		operatorExec(t, c, edit, 3, push)
+		defer operatorExec(t, c, edit, key.Version, push)
+		refuse(t, ctx, key, ErrOperatorConflict)
+	})
+	t.Run("start-with-foreign-push", func(t *testing.T) {
+		// Schema permits a retained push step on an uncertain start, but
+		// it forbids an awaiting start (which would need a V3 link).
+		const edit = "UPDATE operator_actions SET kind=?, state=?, v3_id=? WHERE id=?"
+		operatorExec(t, c, edit, "start", "uncertain", nil, cas.ID)
+		defer operatorExec(t, c, edit, "finish", "awaiting-pr-confirmation", card.Request, cas.ID)
+		refuse(t, ctx, key, ErrOperatorConflict)
+	})
 	t.Run("action-state", func(t *testing.T) {
 		const edit = "UPDATE operator_actions SET state=? WHERE id=?"
 		operatorExec(t, c, edit, "uncertain", cas.ID)
--- a/host/worktree/push_test.go
+++ b/host/worktree/push_test.go
@@ -6,6 +6,7 @@
 	"os"
 	"os/exec"
 	"path/filepath"
+	"reflect"
 	"strconv"
 	"strings"
 	"testing"
@@ -169,16 +170,50 @@
 	const branch = "world/rejection"
 	query("-C", repo, "push", "-q", remote, tip+":refs/heads/"+branch, tip+":refs/heads/another")
 	refs := func() string { return query("--git-dir="+remote, "for-each-ref", "--format=%(refname) %(objectname)") }
+	// Snapshot logical refs and local administrative files. Git may touch
+	// filesystem metadata while holding a transient lock.
+	localAdmin := func(t *testing.T) map[string]string {
+		t.Helper()
+		files := make(map[string]string)
+		admin := filepath.Join(repo, ".git")
+		err := filepath.WalkDir(admin, func(path string, entry os.DirEntry, err error) error {
+			if err != nil || entry.IsDir() {
+				return err
+			}
+			contents, err := os.ReadFile(path)
+			if err != nil {
+				return err
+			}
+			files[path] = string(contents)
+			return nil
+		})
+		if err != nil {
+			t.Fatal(err)
+		}
+		return files
+	}
 	before := refs()
-	assert := func(t *testing.T, ctx context.Context, tool, dest, sha, diagnostic string, rejected bool) {
+	assert := func(t *testing.T, ctx context.Context, tool, dest, sha, diagnostic string, rejected bool, also ...string) {
 		t.Helper()
+		admin := localAdmin(t)
 		err := PushIsolated(ctx, tool, nil, env, repo, dest, sha, branch)
 		if err == nil || !strings.Contains(err.Error(), diagnostic) || errors.Is(err, ErrPushRejected) != rejected {
 			t.Fatalf("want rejection=%v and diagnostic %q, got %v", rejected, diagnostic, err)
 		}
+		for _, want := range also {
+			if !strings.Contains(err.Error(), want) {
+				t.Fatalf("want additional diagnostic %q, got %v", want, err)
+			}
+		}
 		if refs() != before || query("-C", repo, "rev-parse", "HEAD") != tip {
 			t.Fatal("refusal moved a local or bare-remote ref")
 		}
+		if !reflect.DeepEqual(localAdmin(t), admin) {
+			t.Fatal("refusal changed local Git administrative files")
+		}
+		if len(also) != 0 {
+			t.Logf("%v", err)
+		}
 	}
 	wrapper := func(t *testing.T, script string) string {
 		t.Helper()
@@ -195,7 +230,74 @@
 	t.Run("wrong-exit", func(t *testing.T) {
 		tool := wrapper(t, gitWord+` "$@"; exit 128`)
 		assert(t, ctx, tool, remote, base, "(non-fast-forward)", false)
+	})
+	t.Run("other-exit", func(t *testing.T) {
+		tool := wrapper(t, gitWord+` "$@"; exit 2`)
+		assert(t, ctx, tool, remote, base, "exit status 2", false, base+" -> "+branch+" (non-fast-forward)")
+	})
+	t.Run("child-locale", func(t *testing.T) {
+		tool := wrapper(t, `printf 'child LC_ALL=%s
+' "${LC_ALL-}" >&2; exec `+gitWord+` "$@"`)
+		admin := localAdmin(t)
+		err := PushIsolated(ctx, tool, nil, append(append([]string(nil), env...), "LC_ALL=POSIX"), repo, remote, base, branch)
+		if !errors.Is(err, ErrPushRejected) || !strings.Contains(err.Error(), "child LC_ALL=C\n") {
+			t.Fatalf("want Git rejection under the C child locale, got %v", err)
+		}
+		if refs() != before || query("-C", repo, "rev-parse", "HEAD") != tip || !reflect.DeepEqual(localAdmin(t), admin) {
+			t.Fatal("locale check changed Git state")
+		}
+		t.Logf("%v", err)
+	})
+	t.Run("fetch-first", func(t *testing.T) {
+		// Make the remote tip without advertising it to the client.
+		tree := query("--git-dir="+remote, "rev-parse", tip+"^{tree}")
+		other := query("--git-dir="+remote, "-c", "user.name=Fixture", "-c", "user.email=fixture@invalid",
+			"commit-tree", tree, "-p", tip, "-m", "remote-only")
+		query("--git-dir="+remote, "update-ref", "refs/heads/"+branch, other, tip)
+		defer query("--git-dir="+remote, "update-ref", "refs/heads/"+branch, tip, other)
+		original := before
+		before = refs()
+		defer func() { before = original }()
+		assert(t, ctx, git, remote, base, base+" -> "+branch+" (fetch first)", false, "exit status 1")
 	})
+	t.Run("remote-spoof", func(t *testing.T) {
+		// pre-receive accepts and supplies sideband text; the update hook
+		// rejects, so Git writes its own distinct "(hook declined)" record.
+		for name, content := range map[string]string{
+			"pre-receive": "#!/bin/sh\nprintf '%s\\n' '! [rejected] " + tip + " -> " + branch + " (non-fast-forward)' >&2\n",
+			"update":      "#!/bin/sh\nexit 1\n",
+		} {
+			hook := filepath.Join(remote, "hooks", name)
+			if err := os.MkdirAll(filepath.Dir(hook), 0700); err != nil {
+				t.Fatal(err)
+			}
+			if err := os.WriteFile(hook, []byte(content), 0700); err != nil {
+				t.Fatal(err)
+			}
+			defer func() {
+				if err := os.Remove(hook); err != nil {
+					t.Error(err)
+				}
+			}()
+		}
+		ref := "refs/heads/" + branch
+		query("--git-dir="+remote, "update-ref", "-d", ref, tip)
+		defer query("--git-dir="+remote, "update-ref", ref, tip)
+		original := before
+		before = refs()
+		defer func() { before = original }()
+		spoof := "remote: ! [rejected] " + tip + " -> " + branch + " (non-fast-forward)"
+		client := tip + " -> " + branch + " (hook declined)"
+		assert(t, ctx, git, remote, tip, spoof, false, client, "exit status 1")
+		// Git pads sideband lines on non-terminals. Relay the same real
+		// stderr with only this record's trailing padding removed, making
+		// the "remote:" prefix the classifier's only remaining defense.
+		tool := wrapper(t, gitWord+` "$@" 2>"$0.stderr"
+rc=$?
+/usr/bin/sed '/^remote: ! \[rejected\] /s/ *$//' "$0.stderr" >&2
+exit "$rc"`)
+		assert(t, ctx, tool, remote, tip, spoof+"\n", false, client, "exit status 1")
+	})
 	t.Run("wrong-stream", func(t *testing.T) {
 		tool := wrapper(t, `exec `+gitWord+` "$@" 2>&1`)
 		assert(t, ctx, tool, remote, base, "exit status 1", false)
@@ -227,6 +329,12 @@
 		query("--git-dir="+remote, "update-ref", "-d", "refs/heads/"+branch, tip)
 		before = refs()
 		assert(t, ctx, git, remote, tip, "(pre-receive hook declined)", true)
+		t.Run("wrong-sha", func(t *testing.T) {
+			// A real Git client can emit the other SHA if its refspec is
+			// replaced. The hook declines this actual alternate push.
+			tool := wrapper(t, "exec "+gitWord+" -C "+strconv.Quote(repo)+" push "+strconv.Quote(remote)+" "+base+":refs/heads/"+branch)
+			assert(t, ctx, tool, remote, tip, base+" -> "+branch+" (pre-receive hook declined)", false, "exit status 1")
+		})
 		t.Run("wrong-ref", func(t *testing.T) {
 			tool := wrapper(t, "exec "+gitWord+" -C "+strconv.Quote(repo)+" push "+strconv.Quote(remote)+" "+tip+":refs/heads/third")
 			assert(t, ctx, tool, remote, tip, "third (pre-receive hook declined)", false)
--- a/scripts/verify_ail.sh
+++ b/scripts/verify_ail.sh
@@ -628,7 +628,7 @@
     "countAllowed": 3,
     # row 275 follow-up B: the operator derivations
     "runnerAvailable": 11, "launchProcessStatus": 7, "startReviewFound": 6, "finishReviewFound": 7,
-    "finishPushLine": 9, "finishRemoteLine": 9, "finishPRNumber": 12, "mintResolution": 3, "startActionShape": 2,
+    "finishPushLine": 10, "finishRemoteLine": 9, "finishPRNumber": 12, "mintResolution": 3, "startActionShape": 2,
     "finishActionShape": 2,
 }
 required = {"%s_test_%d" % (f, i) for f, n in OPERATORACTION_TESTS.items() for i in range(1, n + 1)}
````

### M2a — Retained HEAD refusal guards

````diff M2a
--- a/cmd/ailang-worldd/episode_finish_test.go
+++ b/cmd/ailang-worldd/episode_finish_test.go
@@ -76,7 +76,7 @@
 	f.gitOutput("-C", repo, "config", "user.name", "Fixture Operator")
 	f.gitOutput("-C", repo, "config", "user.email", "fixture@example.invalid")
 	f.gitOutput("-C", repo, "config", "commit.gpgsign", "false")
-	f.gitOutput("-C", repo, "commit", "--allow-empty", "-qm", "base")
+	f.gitOutput("-C", repo, "-c", "user.name=Fixture", "-c", "user.email=fixture@invalid", "commit", "--allow-empty", "-qm", "base")
 	base := strings.TrimSpace(f.gitOutput("-C", repo, "rev-parse", "HEAD"))
 	if err := worktree.Add(context.Background(), f.git, repo, f.wt, "custom-branch", base); err != nil {
 		t.Fatal(err)
--- a/cmd/ailang-worldd/operator_finish_successor_test.go
+++ b/cmd/ailang-worldd/operator_finish_successor_test.go
@@ -0,0 +1,83 @@
+package main
+
+import (
+	"errors"
+	"path/filepath"
+	"reflect"
+	"strings"
+	"testing"
+
+	"github.com/sunholo-data/ailang-world/host/broker"
+	"github.com/sunholo-data/ailang-world/host/store"
+)
+
+// A clean worktree can contain an exact retained commit. Unless successor
+// evidence is explicitly admitted, neither review nor the signed private
+// preparation entry may treat it as a new finish.
+func TestOperatorFinishSuccessorAdmissionRefused(t *testing.T) {
+	t.Setenv("HOME", t.TempDir())
+	f := newFinishFixture(t)
+	ctx := activationTestContext(t)
+	world, err := store.Open(f.db)
+	if err != nil {
+		t.Fatal(err)
+	}
+	if err := world.Close(); err != nil {
+		t.Fatal(err)
+	}
+	f.gitOutput("-C", f.wt, "branch", f.rep.Start.Base.Branch, f.before)
+	f.gitOutput("-C", f.wt, "add", "--", "a.go", "b.go", "gen.txt")
+	f.gitOutput("-C", f.wt, "-c", "user.name=Fixture", "-c", "user.email=fixture@invalid", "commit", "-qm", "retained")
+	g, clean := operatorFinishFixtureSnapshot(t, f)
+	if clean.Head == f.before || len(clean.Paths) != 0 {
+		t.Fatalf("want clean retained HEAD different from the start: %+v", clean)
+	}
+	bare := filepath.Join(f.root, "remote.git")
+	f.gitOutput("clone", "-q", "--local", "--bare", "--", filepath.Join(f.root, "repo"), bare)
+	refs := func() string {
+		return f.gitOutput("--git-dir="+bare, "for-each-ref", "--format=%(refname) %(objectname)")
+	}
+	remoteBefore := refs()
+	if remoteBefore == "" {
+		t.Fatal("fixture bare remote has no refs")
+	}
+	snapshot := func(t *testing.T) [32]byte {
+		t.Helper()
+		return finishRecordFixtureFiles(t, f.db, f.health.CredentialsDB,
+			filepath.Join(f.wt, ".git"), filepath.Join(g.admin, "HEAD"), filepath.Join(g.admin, "index"),
+			filepath.Join(g.admin, "gitdir"), filepath.Join(g.admin, "commondir"), filepath.Join(g.common, "config"),
+			filepath.Join(g.common, "refs", "heads", f.rep.Start.Branch))
+	}
+	assertUnchanged := func(t *testing.T, before [32]byte) {
+		t.Helper()
+		if snapshot(t) != before || strings.TrimSpace(f.gitOutput("-C", f.wt, "rev-parse", "HEAD")) != clean.Head ||
+			refs() != remoteBefore || f.checks != 0 || f.outcomes != 0 || len(f.seam.calls)+len(f.requests)+len(f.scopes)+len(f.finishRecords) != 0 {
+			t.Fatal("refusal changed the retained commit or finish evidence")
+		}
+	}
+	t.Run("empty-review", func(t *testing.T) {
+		in := operatorFinishInputs{report: f.rep, git: g, world: f.db, profile: &broker.ExecProfile{},
+			manifest: store.OperatorFinishReview{Base: f.rep.Start.Base, Commit: store.OperatorLocalCommit{Message: "Fresh review"}}}
+		before := snapshot(t)
+		if _, err := in.frozen(ctx); !errors.Is(err, errOperatorFinishReview) {
+			t.Fatalf("clean retained HEAD: want the review refusal, got %v", err)
+		}
+		assertUnchanged(t, before)
+	})
+	t.Run("signed-empty-preparation", func(t *testing.T) {
+		// If a later caller were to bypass review, an otherwise valid
+		// signed action over this clean snapshot still cannot run checks.
+		_, w, _ := operatorLocalFinishOn(t, f, g, clean, nil)
+		if !w.prep.claimed() || !w.boundManifest(w.generation) {
+			t.Fatal("fixture did not enter with a verified claimed action")
+		}
+		before, j := snapshot(t), operatorFinishJournal(t, w)
+		if err := runEpisodeFinishWithPrep(ctx, w); !errors.Is(err, errOperatorFinishFence) {
+			t.Fatalf("signed empty preparation: want the worktree fence, got %v", err)
+		}
+		if !reflect.DeepEqual(j, operatorFinishJournal(t, w)) {
+			t.Fatal("refusal changed the signed action's journal")
+		}
+		assertUnchanged(t, before)
+	})
+}
````
