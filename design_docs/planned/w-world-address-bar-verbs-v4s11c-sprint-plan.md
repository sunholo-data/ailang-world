# w-world-address-bar-verbs-v4 — S11c sprint plan

[Round 2 (iteration 460) — M4](#round-2-iteration-460--m4) repairs the built S11c branch.

## 0. Scope and outcome

**Outcome B** for the planned landing. M1 closes judge-458's surviving behavioural gaps with an empty production diff. M2 accepts GitHub's repository casing and shows truthful expiry and observed PR status. M3 lands **M3a, the finish record**, through the existing private proof route and a single durable world transaction. §8 carries detach and revoke first. The M3a stage uses 1,398 of the 1,400 changed lines. Each stage must close the outside gates before execution.

Row 243, iteration 459. The reviewed r1 design (quorum r2 PROCEED 3/3), S11b §8 and record 458 **Next** govern scope. D-WORLD-120 = A admits READY and DRAFT on their signed cards. The planner and executor are `codex:gpt-6.2-sol`. The controller owns Git writes and the listener and Chrome verdicts.

## 1. Measurements

### 1.1 Base and provenance

| Input | Evidence at pick |
|---|---|
| Base | `63c88ded5b01ab5830d3e7728d46639e9cafe60e`, `origin/dev`. The sprint worktree starts clean at this SHA. |
| S11b product | `git diff --stat f253d311 63c88ded -- cmd host docs app` is empty. The control `git diff --shortstat a9c6c39f f253d311 -- cmd host docs app` reports 21 files, +1,217/−80. |
| Judge and earlier instrument | Judge-458 PASS 85. Exact edits rechecked at this base (§5). Judge-458's `href-suffix-only3-daemon` is in `judge/mutants_pl.json`. |
| Immutable inputs | r1 §§2.2, 3.1–3.3, 4.3, 5.4, 6–8, 10–11 (E2/E5), W17/W21/W28. S11b §§1.4, 1.5, 5–8 and Appendix P. Record 458 starts at `design_docs/world-mission-log.md:1995`. |
| Controller inputs | Iteration-459 `base/` and `baseline.done` at this SHA. Older reference iteration 458 at `a9c6c39f`. The previous controller templates `world-iter458/commit_ms.sh` and `ctl_roundtrip.sh` were inspected. The 459 copies were absent at planning. |

### 1.2 Size and cut

Cap **1,400 changed lines**. The numbers below are cumulative rename-aware `git diff --no-index -M --numstat` on the archived base and each stage. Reproduce after each commit with `git diff -M --numstat 63c88ded5b01ab5830d3e7728d46639e9cafe60e HEAD -- cmd host docs app`. Unfiltered product totals exclude the two plan artifacts. §8 gives measured cleanup seam sizes and the remaining carries.

| Milestone | Files | Added | Deleted | Changed cumulative | Unfiltered product | Increment |
|---|---:|---:|---:|---:|---:|---:|
| M1 | 6 | 345 | 44 | 389 | 389 | 389 |
| M2 | 12 | 485 | 65 | 550 | 550 | 161 |
| M3 | 24 | 1276 | 122 | 1398 | 1398 | 848 |

````text numstat-M1
11	3	cmd/ailang-worldd/operator_finish_push_test.go
32	23	cmd/ailang-worldd/operator_finish_readback_test.go
163	17	cmd/ailang-worldd/operator_finish_remote_test.go
27	1	cmd/ailang-worldd/operator_finish_route_test.go
11	0	host/checkrun/checkrun_test.go
101	0	host/daemon/surface_operator_card_test.go
NUMSTAT_TOTAL 345 44 389
````


````text numstat-M2
4	5	cmd/ailang-worldd/episode_finish_dispatch.go
36	1	cmd/ailang-worldd/episode_finish_dispatch_test.go
11	3	cmd/ailang-worldd/operator_finish_push_test.go
32	23	cmd/ailang-worldd/operator_finish_readback_test.go
196	18	cmd/ailang-worldd/operator_finish_remote_test.go
27	1	cmd/ailang-worldd/operator_finish_route_test.go
8	3	cmd/ailang-worldd/operator_finish_runner.go
21	2	docs/QUICKSTART.md
11	0	host/checkrun/checkrun_test.go
101	0	host/daemon/surface_operator_card_test.go
8	4	host/daemon/surface_operator_read.go
30	5	host/store/operator_finish_remote.go
NUMSTAT_TOTAL 485 65 550
````


````text numstat-M3
4	5	cmd/ailang-worldd/episode_finish_dispatch.go
36	1	cmd/ailang-worldd/episode_finish_dispatch_test.go
11	2	cmd/ailang-worldd/episode_finish_operator.go
5	1	cmd/ailang-worldd/operator_finish_push.go
11	3	cmd/ailang-worldd/operator_finish_push_test.go
32	23	cmd/ailang-worldd/operator_finish_readback_test.go
153	0	cmd/ailang-worldd/operator_finish_record.go
105	0	cmd/ailang-worldd/operator_finish_record_test.go
205	19	cmd/ailang-worldd/operator_finish_remote_test.go
65	2	cmd/ailang-worldd/operator_finish_route_test.go
8	3	cmd/ailang-worldd/operator_finish_runner.go
29	2	docs/QUICKSTART.md
11	0	host/checkrun/checkrun_test.go
96	33	host/daemon/episode_finish.go
74	0	host/daemon/episode_finish_record.go
101	0	host/daemon/surface_operator_card_test.go
8	4	host/daemon/surface_operator_read.go
1	0	host/store/deadline_guard_test.go
62	0	host/store/episode_finish_record.go
87	0	host/store/episode_finish_record_test.go
26	14	host/store/operator_finish.go
104	0	host/store/operator_finish_record.go
33	5	host/store/operator_finish_remote.go
9	5	host/store/store.go
NUMSTAT_TOTAL 1276 122 1398
````



### 1.3 Baseline, race budgets and timings

`scripts/verify_go.sh:162` sets the CI per-package race limit to 900 s. Merge CI 46340501191 passed all three checks per record 458. The connected Actions app requires reauthentication and the run page returned a cache miss. **PENDING — controller to measure** exact package seconds from the race job log. On a local copy of that log use `/bin/bash -c 'grep -E "github.com/sunholo-data/ailang-world/(cmd/ailang-worldd|host/daemon)[[:space:]]" "$1"' bash /path/to/46340501191-race.log`. [Merge CI](https://github.com/sunholo-data/ailang-world/actions/runs/46340501191)

Controller baseline complete with `ALL_DONE for 63c88ded5b01ab5830d3e7728d46639e9cafe60e`. Pristine cmd plain was 314.575 s / 11 reds, daemon plain 325.913 s / 3 reds, daemon race 482.646 s / 3 reds, verifygate 174.506 s / 0 reds and broker 260.053 s / 0 reds. The stage marker and per-leg parser controls are required for the compares. Iteration 458 measured broker 1 and daemon race 4 reds.

| New or extended test | Race evidence or exact controller leg |
|---|---|
| `TestOperatorFinishRouteWorker` including `pr/f6-detached`, `pr/stale-writer`, `pr/expired-after-label`, `pr/record-observed` and the lock witnesses | **PENDING-OUTSIDE**. `/bin/bash "$S/accept.sh" "$S/st-M3" M3 outside-race`. |
| `TestOperatorFinishReadyRoute/pr/ready` | **PENDING-OUTSIDE**. Same race leg. `TestOperatorFinishPushChildLock` is skipped standalone and measured within the parent routes. |
| `TestOperatorFinishCardRejectsForeignPRLink` in `host/daemon` | **PENDING-OUTSIDE**. Same race leg. The parent fixture and real mux are timed as part of the named test. |
| `TestFinishProductionGHIdentity`, `TestCheckrunCompleteOutputScrubsInheritedEnv`, `TestCommitFinishRecord` | Sandbox-safe readings below. |


````text race-readings
RACE reading=1 base cmd TestFinishProductionGHIdentity 0.42s uptime=[5:14  4 users, load averages: 4.69 6.30 6.48]
RACE reading=1 M3 cmd TestFinishProductionGHIdentity 0.46s uptime=[5:14  4 users, load averages: 4.79 6.25 6.46]
RACE reading=1 cmd added=0.04s
RACE reading=2 base cmd TestFinishProductionGHIdentity 0.32s uptime=[5:14  4 users, load averages: 4.79 6.25 6.46]
RACE reading=2 M3 cmd TestFinishProductionGHIdentity 0.45s uptime=[5:14  4 users, load averages: 4.55 6.10 6.40]
RACE reading=2 cmd added=0.13s
RACE cmd sandbox-safe added_min=0.04s, listener-inclusive budget PENDING-OUTSIDE
RACE reading=1 M3 checkrun TestCheckrunCompleteOutputScrubsInheritedEnv 0.01s uptime=[5:14  4 users, load averages: 4.78 6.17 6.42]
RACE reading=2 M3 checkrun TestCheckrunCompleteOutputScrubsInheritedEnv 0.01s uptime=[5:14  4 users, load averages: 4.55 6.10 6.40]
RACE reading=1 M3 store TestCommitFinishRecord 0.11s uptime=[5:14  4 users, load averages: 4.78 6.17 6.42]
RACE reading=2 M3 store TestCommitFinishRecord 0.11s uptime=[5:14  4 users, load averages: 4.51 6.06 6.38]
RACE checkrun and store new-test minima 0.01s and 0.11s; base tests absent; whole comparisons below
WHOLE store -race base=54.690s stage=115.971s delta=+61.281s uptime=[5:37  4 users, load averages: 17.64 19.95 17.38] fail-set additions=0
WHOLE checkrun -race base=1.838s stage=2.353s delta=+0.515s uptime=[5:39  4 users, load averages: 20.03 20.14 17.80] fail-set additions=0
````



Run each pair independently, report every reading with uptime, and use the minimum of up to three readings for the aggregate 15 s cmd and 12 s daemon budgets. The route rig supplies an injected clock and operator budget, including at its heartbeat writes. It uses nil stop and tick channels for `runFinishTurn`. The sticky-parent leg scopes `TMPDIR` to a 0700 directory under a 1777 parent. The whole cmd and daemon comparisons are **PENDING — controller to measure** through `/bin/bash "$S/outside.sh" "$S/st-M3" M3 whole`. The exact subcommands are in §6.

`grep -rn WORLD_CHROME .github/` has zero hits at base. Its positive control `grep -c 'go test' .github/workflows/ci.yml` is recorded with the script rehearsals. The inherited Chrome leg has three paired base/stage readings and a sticky-parent run. The start-to-PR Chrome expansion moves to S11d.

### 1.4 Production callers

The census excludes test code, declaration and comment lines. Each row comes from the re-based `callers.sh` and points to its literal pattern. Its temporary positive controls each return one caller for `PutVerbRequest` and `record-observed`, one changed production file and one added test-hook field. Every stage scans the direct exec and context-root lists and compares the site text byte for byte. M1 additionally requires zero changed production files and served assets.

| Census row | Pattern in callers.sh | Base | M1 | M2 | M3 |
|---|---|---:|---:|---:|---:|
| `request` | `\.RequestOperatorAction\(` | 1 | 1 | 1 | 1 |
| `judge` | `\.JudgeOperatorAction\(` | 1 | 1 | 1 | 1 |
| `store-confirm` | `db\.ConfirmOperatorAction\(\|\.ConfirmOperatorAction\(ctx` | 1 | 1 | 1 | 1 |
| `claim` | `\.ClaimOperatorAction\(` | 2 | 2 | 2 | 2 |
| `private-entry` | `runEpisodeFinishWithPrep\(` | 1 | 1 | 1 | 1 |
| `local-commit` | `(\.git\|in\.git)\.commit\(` | 1 | 1 | 1 | 1 |
| `attended-commit` | `worktree\.CommitWithCommitter\(` | 1 | 1 | 1 | 1 |
| `worktree-push` | `worktree\.Push\(` | 1 | 1 | 1 | 1 |
| `worktree-push-isolated` | `worktree\.PushIsolated\(` | 1 | 1 | 1 | 1 |
| `dispatch-push` | `seam\.Push\(` | 1 | 1 | 1 | 1 |
| `dispatch-label` | `seam\.CreateLabel\(` | 2 | 2 | 2 | 2 |
| `dispatch-view-pr` | `seam\.ViewPR\(` | 2 | 2 | 2 | 2 |
| `dispatch-create-pr` | `seam\.CreatePR\(` | 2 | 2 | 2 | 2 |
| `create-label-all` | `\.CreateLabel\(` | 2 | 2 | 2 | 2 |
| `view-pr-all` | `\.ViewPR\(` | 2 | 2 | 2 | 2 |
| `create-pr-all` | `\.CreatePR\(` | 2 | 2 | 2 | 2 |
| `finish-record` | `Phase: "record"` | 1 | 1 | 1 | 1 |
| `finish-detach` | `finishDetach\(` | 2 | 2 | 2 | 2 |
| `finish-revoke` | `revoke\(\)` | 2 | 2 | 2 | 2 |
| `finish-revoke-seam` | `finishRevoke\(` | 1 | 1 | 1 | 1 |
| `finish-handler` | `\.handleEpisodeFinish\b` | 1 | 1 | 1 | 1 |
| `record-observed` | `Phase: "record-observed"` | 0 | 0 | 0 | 1 |
| `record-runner` | `\.recordFinish\(` | 0 | 0 | 0 | 1 |
| `record-select` | `\.NextOperatorFinishRecord\(` | 0 | 0 | 0 | 1 |
| `record-dispatch-read` | `\.ReadOperatorFinishDispatch\(` | 0 | 0 | 0 | 2 |
| `record-receipt-write` | `\.AdvanceOperatorFinishRecord\(` | 0 | 0 | 0 | 1 |
| `record-atomic-write` | `\.CommitFinishRecord\(` | 0 | 0 | 0 | 1 |
| `v3-put` | `\.PutVerbRequest\(` | 2 | 2 | 2 | 2 |
| `v3-consume` | `\.ConsumeVerbRequest\b` | 1 | 1 | 1 | 1 |
| `card-live-read` | `\.OperatorCardLive\(` | 1 | 1 | 1 | 1 |
| `card-live-guard` | `operatorCardLive\(` | 3 | 3 | 3 | 3 |
| `card-link` | `\.LinkOperatorFinishCard\(` | 1 | 1 | 1 | 1 |
| `card-read` | `\.OperatorFinishCard\(` | 6 | 6 | 6 | 7 |
| `card-select` | `\.NextOperatorFinishCard\(` | 1 | 1 | 1 | 1 |
| `finish-select` | `\.NextOperatorFinish\(` | 1 | 1 | 1 | 1 |
| `label-probe-site` | `"label", "list"` | 2 | 2 | 2 | 2 |
| `auth-prepare` | `\.prepare\(ctx\)` | 2 | 2 | 2 | 2 |
| `reusable-approval` | `finishReusableApproval\(` | 1 | 1 | 1 | 1 |
| `poll-verb` | `pollVerbRequest\(` | 2 | 2 | 2 | 2 |
| `recheck-verb` | `authority\.RecheckVerb\(` | 1 | 1 | 1 | 2 |
| `decision-read-back` | `readBackFinishDecision\(` | 2 | 2 | 2 | 2 |
| `live-runner` | `liveRunner\(` | 7 | 7 | 7 | 9 |
| `push-reservation` | `\.ReserveOperatorFinishPush\(` | 1 | 1 | 1 | 1 |
| `read-back-turn` | `readBackFinishCard\(` | 1 | 1 | 1 | 1 |
| `pre-dispatch-fence` | `finishPreDispatchFence\(` | 3 | 3 | 3 | 3 |
| `cancel-unstarted` | `\.CancelUnstartedOperatorAction\(` | 1 | 1 | 1 | 1 |
| `verb-request-read` | `\.VerbRequest\(ctx` | 5 | 5 | 5 | 6 |
| `card-expiry` | `\.ExpireOperatorFinishCard\(` | 1 | 1 | 1 | 1 |
| `expiry-turn` | `expireFinishCard\(` | 1 | 1 | 1 | 1 |
| `confirm-href-writer` | `\.ConfirmHref = ` | 1 | 1 | 1 | 1 |
| `confirm-href-template` | `\.Status\.ConfirmHref` | 1 | 1 | 1 | 1 |
| `consume-finish` | `\.consumeFinish\(` | 1 | 1 | 1 | 1 |
| `finish-turn` | `finishTurn\(` | 1 | 1 | 1 | 1 |
| `push-turn` | `\.pushFinish\(` | 1 | 1 | 1 | 1 |
| `push-select` | `\.NextOperatorFinishPush\(` | 1 | 1 | 1 | 1 |
| `push-begin` | `\.BeginOperatorFinishPush\(` | 1 | 1 | 1 | 1 |
| `push-observe` | `observeFinishPush\(` | 2 | 2 | 2 | 2 |
| `step-observe` | `\.ObserveOperatorStep\(` | 4 | 4 | 4 | 4 |
| `remote-boundary` | `remoteBoundary\(` | 3 | 3 | 3 | 3 |
| `remote-ref-parse` | `finishRemoteRef\(` | 2 | 2 | 2 | 2 |
| `runner-remote-turn` | `\.finishRemote\(` | 1 | 1 | 1 | 1 |
| `remote-select` | `\.NextOperatorFinishRemote\(` | 1 | 1 | 1 | 1 |
| `remote-advance` | `\.AdvanceOperatorFinishRemote\(` | 1 | 1 | 1 | 1 |
| `exact-ref-read` | `readFinishRemoteRef\(` | 2 | 2 | 2 | 2 |
| `verified-card` | `verifiedFinishCard\(` | 2 | 2 | 2 | 3 |
| Production Go and served asset files changed | content hashes | 0 | 0 | 4 | 13 |
| Added production test-hook fields | textual site plus positive control | 0 | 0 | 0 | 0 |
| Direct exec and context-root site inventory | source list unchanged | 86 | 86 | 86 | 86 |
| Isolated/complete-output wrapper calls | source list | 4 | 4 | 4 | 4 |

### 1.5 Decisions and premises, settled first

**M1 anchors and refusal boundary.** §5 records each exact judge edit and its base line. Positive control is the real `seam.CreatePR(ctx, wt, auth.Repo` call at `cmd/ailang-worldd/operator_finish_remote.go:209`. The route's own snapshot covers both stores, the local branch and exact worktree HEAD, the bare ref snapshot, the Git push log, all GitHub write calls, card rows, approval counters and status. Read-only calls are checked separately against the expected log suffix. There are no production, golden, or asset hash changes.

**URL identity and operator state.** Base `cmd/ailang-worldd/episode_finish_dispatch.go:180` compares the entire view URL case-sensitively. Its create path uses a case-sensitive prefix and parses a number at :206–209. Base `host/store/operator_finish_remote.go:78–84` case-folds the entire link. M2 shares one parser. It folds only the two ASCII owner/repository segments and requires the literal `https://github.com/`, the exact `/pull/` segment and one canonical positive decimal PR number. Observation and Href compare that number with the independent numeric evidence. Create receives only a URL and learns the number from it. Head repository, ref, OID, base, title/body, label and draft checks keep their scope. Controller verified the **13 field names** of `finishPRFields` at base (dispatch :116) against local gh 2.99.0. Actual JSON against a live PR remains unmeasured.

**Expiry and adoption.** M2 projects the card's own expiry after an observed push. A PR that never dispatched gets a terminal status line while retaining commit, pushed ref, and any observed label. A dispatched PR stays in read-only reconciliation across expiry. A closed or merged exact match keeps its URL and shows its observed state. This is a read projection. The selector and operator-action transitions stay unchanged. The retained expired commit still cannot enter successor finish at base `cmd/ailang-worldd/operator_finish_manifest.go:27–35`.

**Record route and durable authority.** Prior to M3a the operator-proof route admits approve and record only (`host/daemon/episode_finish.go:154–157`), and its done path installs used and episode heads in separate transactions (:231–237). M3a extends that same handler with `record-observed` and uses the existing decision scope read at the historical start of the already-issued effect. The runner's sole new call is at stage `cmd/ailang-worldd/operator_finish_record.go:143`. It starts only with a linked, verified card, an observed push and an exact observed PR. Under the episode lock, it pins the dispatch receipt to action ID, digest, generation, owner, card request/decision, approver and approval/start/deadline, exact PR and push and the previous episode head. The private proof file binds a fresh short-lived operator proof to the hash of that durable receipt. The daemon recomputes the receipt from its credentials journal, compares the record against scope and episode start, rechecks the stored signature and key against current enrollment and revocation, and checks the world decision's approver and scope at dispatch time. Session-bearing requests fail before body decode. A pre-existing adopted PR has observation version 2 without an outbound PR dispatch. It is eligible for recording while the approval is live. Post-expiry recording needs version 3 with its historical write-ahead dispatch and originally live key. No late authorization starts a new GitHub effect.

**One W28 transaction and read-back.** The terminal and private observed paths share the handler and `CommitFinishRecord` at stage `host/daemon/episode_finish.go:292`. The store uses `beginDurable`, `registryHeadTx` and `finishDurable` to insert the immutable object and install both heads with one cutoff. A matching used-head-only record keeps its original bytes and CASes the episode head from that record's original predecessor. A newer episode head or a different used record conflicts and returns the verified PR link. Reopening an exact world record reads both heads and its immutable object before the runner observes the record reference. A lost POST reply never leads to a second record if both heads already match. S11d's cleanup can consume this observed receipt.

**Schema 10 and #745.** Base `host/store/operator_schema.sql:48–61` already allows the `record` kind, a receipt BLOB on observed steps and integer versions. M3a uses record version 2 for the pinned dispatch evidence and version 3 for that same evidence plus observed record ref. The existing `cleanup` kind can support S11d's separate detach and revoke identities. Migration 0. Operator-action state and transition changes 0. There are no lines to reconcile with PR #745's state/transition drift sketch (`host/store/operator_actions.go` and `design_docs/sketches/operatoraction.ail` untouched).

**Round 2.** The controller's M1 and M2 focused gates reported `issue=0` and `UNEXPECTED 0`. M3 reported `issue=1` and `UNEXPECTED 2` in `$S/outside.M3.focused.WAaoSo`. Its ledger recorded `s11c-record-key-expiry-at-write` surviving `pr/record-observed` and `s11c-record-daemon-historical-key` surviving `lost-reply-once`. The first mutant's whole route passed in 15.67 s. Diagnosis (b) follows from the recheck's deliberate omission of admission expiry. A socket-free copy of the real mux read time 2513 on both sides, with card expiry 2212, scope expiry 2512 and dispatch start 1642. The original control and the combined edit passed at those times. See §5.3 for the source and bounds.

M3 removes the redundant historical signature clocks and retires both mutants. The fixture now advances the shared clock from the actual two deadlines and exercises the late-start refusal one second after card expiry. Its proxy drops only a committed reply, and the store success rows now read the immutable object as well as its heads. The M1 and M2 product trees are byte-identical to the first pass. M3 fits with two lines to spare and moves no work to S11d.

## 2. Milestones and gates

| Gate | Measurement and stop condition |
|---|---|
| 1. M1 boundary | Test-only census, snapshot and assets. Every judge survivor needs the specific behavioural row in §5. Already certified observed-push double and the vacuous owner edit carry the controller's dispositions. |
| 2. M2 exact PR and status | Case-compatible view and create, exact foreign refusals, exact adopted closed/merged link and terminal expiry after label. The CLI and real daemon agree with QUICKSTART. |
| 3. M3a operator admission | Existing handler and proof seam. Refuse session-bearing, missing/mismatched proof, foreign action, PR or scope, and never-issued/late-start receipts. Recovery from the lost reply reads both heads and exact record, with one registry write path. |
| 4. Durable record | One transaction for immutable object and applicable heads. Prove fresh, used-only repair, newer episode head, foreign used head, rollback, terminal failed outcome and replay. |
| 5. Mutation and fit | Each ledger verdict requires a changed hash, compilation and its exact test result. Wrong-row, timeout and zero-match failures block. Base proof, scope, cap, outside gates and round trip all close before executor. |
| 6. Whole-repo guards | Native and Linux vet, test compile and pinned verify-ail, semantic share and its arms, entire verifygate and the broker subprocess-site test. The last commit runs whole verifygate and broker by fail set. |

## 3. Operator output

After label observation an expired approval whose PR never dispatched shows `PR approval expired before dispatch; the commit and push are retained`. A dispatched unproven PR keeps its existing checking line and cannot dispatch again. A verified URL remains linked. Closed and merged PRs show `(closed)` and `(merged)`. Once both World heads and the immutable finish record are read back, the line appends `finish recorded`. `TestOperatorFinishRouteWorker` executes the real action/status mux and `finish-status` while reading the exact QUICKSTART fixtures for pending, uncertain, expired, open, closed, merged and recorded. READY exercises the signed runner path through the fake GitHub argv and typed receipt. Cleanup remains a separate carry.

## 4. Acceptance, timing and fail sets

All listener, browser and whole cmd/daemon results below are **UNINFORMATIVE UNDER SANDBOX**. Run the focused and Chrome legs on the actual stage bytes before starting the executor. Reference the iteration-459 `base/*.fails` only after `baseline.done` ends with the specified full SHA. The skipped cmd race comparison uses a paired base export with the identical eleven-test skip selector. A nonzero rc with an empty fail set, or any `panic: test timed out`, is an instrument failure. Record old load-sensitive names and attribute any newly appearing failure to a repeated base/stage drill. Bash scripts print their parser controls and finish with `ALL_DONE` where specified.


````bash outside-commands
set -euo pipefail
S="$HOME/.ailang/state/world-iter459/plan-scratch"
for M in M1 M2 M3; do
  /bin/bash "$S/outside.sh" "$S/st-$M" "$M" focused
  OUTSIDE_SKIP_GUARDS=1 /bin/bash "$S/outside.sh" "$S/st-$M" "$M" chrome
done
grep -Fx "ALL_DONE for 63c88ded5b01ab5830d3e7728d46639e9cafe60e" "$S/../baseline.done"
/bin/bash "$S/outside.sh" "$S/st-M3" M3 whole
# Separate exact mutation command for a fresh log dir, if routing the ledger separately.
# Use OUTSIDE_SKIP_NAMED=1 on the focused leg only when this separate run is required.
# /bin/bash "$S/named-mutants.sh" "$S/st-M1" "$S/outside-mutants-M1-$(date +%s)" M1
# /bin/bash "$S/named-mutants.sh" "$S/st-M2" "$S/outside-mutants-M2-$(date +%s)" M2
# /bin/bash "$S/named-mutants.sh" "$S/st-M3" "$S/outside-mutants-M3-$(date +%s)" M3
````


The controller's M1 and M2 focused readings remain valid for their unchanged exports. Repeat `/bin/bash "$S/outside.sh" "$S/st-M3" M3 focused` for Round 2. The focused leg executes the touched package selectors, recorded parser control, three paired race readings and sticky 1777. It runs the named ledger by default. The final whole leg runs these exact expensive commands under the re-based environment and bounded timings:

| Arm | Command after `env.sh` and one isolated state/cache pair |
|---|---|
| cmd plain | `go test -count=1 -timeout 45m ./cmd/ailang-worldd/` |
| cmd race paired on base and stage | `go test -count=1 -race -timeout 45m -skip "$CMD_SKIP" ./cmd/ailang-worldd/` |
| daemon plain | `go test -count=1 -timeout 45m ./host/daemon/` |
| daemon race | `go test -count=1 -race -timeout 45m ./host/daemon/` |
| whole verifygate | `go test -count=1 -timeout 20m ./host/verifygate/` |
| whole broker | `go test -count=1 -timeout 20m ./host/broker/` |
| subprocess-site guard | `go test -count=1 -timeout 10m -run '^TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential$' ./host/broker/` |

All results that require listeners, Chrome or the bound probe in the broker subprocess driver are **UNINFORMATIVE UNDER SANDBOX**. Use the exact Bash fences and the iteration-459 base fail sets. The controller's iteration-458 sets serve as a second reference only. Known-red cmd e2es appear in the plain comparison and are excluded from every cmd race run. The daemon known reds remain in the plain and race baseline sets. QUICKSTART and asset selectors are named in §5 and §6. The fixture state/tool env contains only temporary fake Git or GitHub endpoints and pinned test tooling.


## 5. Branch traces and mutation gates

### 5.1 M1 — judge-458's behavioural gaps

| Judge survivor | Base anchor | Behavioural row | Disposition and exact command |
|---|---|---|---|
| `jr1-lock-released-early` | `cmd/ailang-worldd/operator_finish_remote.go:39` | `TestOperatorFinishRouteWorker/pr/label-lost-reply` | **PENDING-OUTSIDE**. `go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/` via named-mutants.sh. |
| `jr1-prefence-dropped` | `cmd/ailang-worldd/operator_finish_remote.go:150` | `TestOperatorFinishRouteWorker/pr/f6-detached` | **PENDING-OUTSIDE**. `go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/` via named-mutants.sh. |
| `jr1-repo-scope-dropped` | `cmd/ailang-worldd/operator_finish_remote.go:66` | `TestOperatorFinishRouteWorker/pr/repository-scope` | **PENDING-OUTSIDE**. `go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/` via named-mutants.sh. |
| `jr1-titlesha-dropped` | `cmd/ailang-worldd/operator_finish_remote.go:66` | `TestOperatorFinishRouteWorker/pr/title-digest` | **PENDING-OUTSIDE**. `go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/` via named-mutants.sh. |
| `jr1-owner-dropped-step` | `cmd/ailang-worldd/operator_finish_remote.go:99` | `TestOperatorFinishRouteWorker/pr/foreign-step-owner` | **PENDING-OUTSIDE**. `go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/` via named-mutants.sh. |
| `jr1-liverunner-dropped-in-write` | `cmd/ailang-worldd/operator_finish_remote.go:78` | `TestOperatorFinishRouteWorker/pr/stale-writer` | **PENDING-OUTSIDE**. `go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/` via named-mutants.sh. |
| `jr1-pr-receipt-state-dropped` | `cmd/ailang-worldd/operator_finish_remote.go:216` | `TestOperatorFinishRouteWorker/pr/lost-reply` | **PENDING-OUTSIDE**. `go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/` via named-mutants.sh. |
| `jr1-dispatch-cwd-home` | `cmd/ailang-worldd/operator_finish_remote.go:209` | `TestOperatorFinishRouteWorker/pr/lost-reply` | **PENDING-OUTSIDE**. `go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/` via named-mutants.sh. |
| `jr1-draft-hardcoded-true` | `cmd/ailang-worldd/operator_finish_remote.go:209` | `TestOperatorFinishReadyRoute/pr/ready` | **PENDING-OUTSIDE**. `go test -count=1 -timeout 10m -run '^TestOperatorFinishReadyRoute$' -v ./cmd/ailang-worldd/` via named-mutants.sh. |
| `jr1-runoutput-nilenv-unscrubbed` | `host/checkrun/checkrun.go:112` | `TestCheckrunCompleteOutputScrubsInheritedEnv` | **KILLED in sandbox**. `go test -count=1 -timeout 10m -run '^TestCheckrunCompleteOutputScrubsInheritedEnv$' -v ./host/checkrun/` via named-mutants.sh. |
| `jr1-href-suffix-only2` | `host/store/operator_finish_remote.go:80` | `TestOperatorFinishRouteWorker/pr/existing/foreign-status-link` | **PENDING-OUTSIDE**. `go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/` via named-mutants.sh. |
| `jr1-href-suffix-only3-daemon` | `host/store/operator_finish_remote.go:80` | `TestOperatorFinishCardRejectsForeignPRLink` | **PENDING-OUTSIDE**. `go test -count=1 -timeout 10m -run '^TestOperatorFinishCardRejectsForeignPRLink$' -v ./host/daemon/` via named-mutants.sh. |


The lock child runs the existing `TestOperatorFinishPushChildLock` synchronously inside the fake GitHub label and PR children. Each child reopens the real episode lock and requires `EWOULDBLOCK`. Its local `GORACE=atexit_sleep_ms=0` leaves the test's verification unchanged. F6's detached HEAD keeps the approved commit, bare branch ref and worktree pointer intact while changing the symbolic HEAD state. Removing F6 allows later checks and a write to proceed. The repository and title digest rows bypass the card's early digest mismatch only in the fixture's stored frozen bytes. They demand the actual early refusal and zero GitHub calls before any later verification can refuse. The owner row attaches a foreign label reservation to the observed push identity. The stale writer invokes the real effect after journal selection with a mismatching live heartbeat owner. The receipt-state and working directory rows compare the exact typed PR and the process's physical working directory respectively.

### 5.2 M2 and M3a — exact read and effect dispatch

| Branch | Named rows and mutants |
|---|---|
| GitHub URL | `TestFinishProductionGHIdentity` exercises canonical owner/repo case, wrong repository, wrong host, wrong host case, wrong scheme, wrong path, suffix match, leading zero, overflow and different number. The create route uses the same fake subprocess and real terminal reply shape. Exact argv retained. M2's Href mutants replace the M1 href anchors and exercise both projections. |
| Terminal expiry and retained effects | `pr/expired-after-label` reaches the exact deadline after label version 3. The turn returns missing and cannot dispatch a PR. Both read models reproduce the retained commit/push status. `pr/lost-empty-after-expiry` keeps the already-dispatched uncertainty. |
| Closed and merged adoption | `pr/existing-closed` and `pr/existing-merged` require zero new writes and validate the status via CLI and real mux. Candidate JSON is marshalled through the field names already parsed by `ViewPR`. |
| Write admission and proof | `pr/record-observed/{never-dispatched-after-expiry,dispatch-started-after-expiry,session-refused,missing-proof,foreign-proof-binding,foreign-action,foreign-pr,foreign-scope}` proves strict classes, same state and permitted request count. The late-start row moves the actual PR journal timestamp to card expiry plus one and requires `ErrOperatorConflict` before any POST. The never-issued row requires `ErrOperatorMissing` at the same current clock. A no-send fixture first leaves the dispatch evidence durable. |
| Atomic world record | `TestCommitFinishRecord/{fresh,used-only,old-with-newer-head,foreign-used,rollback,terminal-failure}` checks exact heads and reads the expected immutable payload on success. The rollback fixture fails the used-head write inside the transaction and verifies the absence of the record object. |
| Replay and status | `pr/record-observed/lost-reply-once` lets the real mux commit and drops its HTTP 200 response. Any refusal status and body reach the runner. The shared logical clock is one second past the later of the card and signed finish scope deadlines. The next turn reads and records the exact reference without reposting or writing remotely. The subsequent turn is missing. The parent executes the exact recorded QUICKSTART line. |

### 5.3 Equivalence and must-live

Controller-458's `jr1-runner-observed-gate-dropped` + `jr1-store-select-observed-dropped` remain **EQUIVALENT-PROVEN** under the controller's ruling. The measured double made `pr/unobserved-push` fail. This plan does not rerun it. `jr1-store-select-owner-dropped` is vacuous (`AND 1=1`) and excluded from kill totals. None of the remaining survivors rely on equivalence. Must-live controls change comments at the env, lock, URL and atomic record seams. They prove the ledger can report a survivor after an applied, compiled edit.

For M3's removed historical signature clocks, the original runner used `evidence.StartedAt` in `operator_finish_record.go:53–57` and the daemon passed `actual.StartedAt` to `RecheckVerb` at `episode_finish_record.go:68–69` (pre-Round-2 line numbers). The launch rig closes over `f.now` at `cmd/ailang-worldd/operator_launch_test.go:52–54`. The route passes that closure as `ApprovalClock` at `cmd/ailang-worldd/operator_finish_route_test.go:78–79`. The real mux selects it and passes its value to the record verifier at `host/daemon/episode_finish.go:167–170,209`. The runner passes its source clock to `pollVerbRequest` at `cmd/ailang-worldd/operator_finish_readback.go:79–80` and into `RecheckVerb` at `cmd/ailang-worldd/episode_finish_surface.go:238–239`.

`host/authority/judge_verb.go:101–108,124` calls `CheckConfirmation`, which skips P1 for a consumed request and uses expiry as signed data (`host/approval/verb_signed.go:116–143`). Its only time comparison checks enrollment. Any nonzero revocation is refused for either time (`host/approval/signed.go:75–90`). Production confirmation binds the verified signer in `host/daemon/surface_confirm.go:178–185,209–216` and consumes the row with the exact active enrolled key in `host/store/verb_requests.go:271–292` and `host/store/approvers.go:241–247`. `ReadOperatorFinishDispatch` proves the same card and `consumedAt <= startedAt < cardExpiry` and `startedAt <= now` (`host/store/operator_finish_record.go:68–81`). The enrollment predicate is therefore satisfied at either time for valid persisted approvals. Both sides still recheck the artifact and approver. The daemon still checks the signed world's scope at dispatch time (`host/daemon/episode_finish_record.go:58`, `host/daemon/episode_finish.go:214,336–340`). Changing that clock to the current clock makes the first POST in `lost-reply-once` return HTTP 403 with `record does not match an approved finish scope`. The old single and double key-clock substitutions added no expiry admission. The two obsolete edits are removed from the active ledger.

### 5.4 Existing tests and helpers edited

| Stage | Existing file or test | Edit |
|---|---|---|
| M1 | `operator_finish_route_test.go` | Add a separate actual READY route using the canonical bar option, signed action and shared route harness. Original draft route and assertions stay. |
| M1 | `operator_finish_readback_test.go` | Extract shared real confirmation and decision-request setup for the second route. Original signature, result, world read and assertions stay. |
| M1 | `operator_finish_push_test.go` | READY takes the genuine push once. DRAFT keeps its original rows and explicit identity. Match force options in argv so the inherited no-force check is independent of TMPDIR. Reuse the child lock helper. |
| M1 | `operator_finish_remote_test.go` | Add exact refusal and PR receipt witnesses, real child lock and cwd, and foreign stored-link CLI check. |
| M1 | `checkrun_test.go`, `surface_operator_card_test.go` | Add nil-env child and real-mux foreign-link checks. Existing tests remain. |
| M2 | `episode_finish_dispatch_test.go`, `operator_finish_remote_test.go` | Add case and malformed URL rows, exact status fixtures and adoption receipts. Preserve existing argv and replay assertions. |
| M3 | `host/store/deadline_guard_test.go` | Register the new store method in the dynamic quarantine/deadline guard. Existing guard keys and assertions remain. |
| M3 | `operator_finish_route_test.go`, `operator_finish_remote_test.go` | Add private POST/lost-reply trace on the real mux. The existing PR `once` row still tests the same remote turn after the record turn is added. Round 2 uses the actual signed deadlines and drops only a 200. Both expiry refusals still require zero POSTs and preserve the snapshots. |

| Touched test file | Commit-creating Git call | Explicit identity |
|---|---|---|
| `cmd/ailang-worldd/operator_finish_push_test.go` | `--git-dir=<bare> commit-tree -m "not an ancestor"`, existing | `-c user.name=Fixture -c user.email=fixture@invalid`. |
| `cmd/ailang-worldd/operator_finish_route_test.go` | `commit-tree <tree> -p <base> -m "new fixture HEAD"`, existing. This is the only direct commit-creating call in that file. | `-c user.name=Fixture -c user.email=fixture@invalid` on each. |
| `cmd/ailang-worldd/operator_finish_readback_test.go` | `commit --allow-empty --no-verify -m <subject>` in the inherited F6 paired row. | `-c user.name=Fixture -c user.email=fixture@invalid`. |
| New rows | Zero new commit-creating Git calls. The READY route uses the real local-commit seam and the fixture's pre-existing base. | The commit identity is the pinned reviewed committer. |

**Outside fixture audit.** Both signed routes clone a real temporary local repository after start. The bare remote already contains the base object. `push/once` and the READY push transfer the approved commit before the GitHub rows. Before either ref move, `cat-file -e` checks both commit objects in the bare remote. The inherited `push/foreign-start-remote` and `push/receipt-before` push objects before setting their ref. F6 detaches the local worktree only at its already-verified local SHA, then restores the real attached branch. The fake `gh` seed files (`exact`, `mismatch`, body, pinned executable) are created before calls. Label and PR observations use the fake's durable state, including explicit seed and restore steps for all reads after simulated reply loss. The witness re-exec uses the actual test executable, existing private episode lock and fixed argv. All fixture GitHub and git tools use the existing allowlisted environment, with ambient gh tokens/config stripped. `cardExec` inserts or updates only migrated temporary DB rows. The daemon foreign-link fixture creates the observed push and PR through real store methods after the actual fixture signature is consumed. M3's record proxy forwards exactly its episode and operator-proof header, and each world read names a real migrated local store, existing verified decision or both registry heads. No outside fixture presumes a Git object exists from `update-ref` alone.

The listener-free fixture audit in scratch exercised the actual mux and local git with a temporary in-memory HTTP transport. It caught missing READY entropy and confirmed the fixed fixture generated its exact signed route. The port audit removed a fixed Host override from the real ephemeral listener fixture. The 1777 rehearsal caught the inherited no-force assertion treating a scratch path containing `-f` as a force option. The assertion now tests argv option boundaries. The final sticky-parent shadow audit passed the worker, READY and daemon link rows. The audit also confirmed sibling PR test paths really print as `pr/label-removed`, `pr/label-unproven`, and `pr/lost-empty-after-expiry`. Live listener and Chrome legs remain **PENDING-OUTSIDE**. No listener-dependent mutant verdict from the audit is credited.

### 5.5 Stem selectors and asset inventories

The named selector values in §6 are the literal inventory for every stage. Existing stem and pinned-reader names run on every stage. New names apply when introduced. Existing CLI e2e, load neighbours and Chrome fixtures retain their separate modes and baseline comparison.

| Family | Literal selectors and additional witnesses |
|---|---|
| `operator_finish_{push,readback,remote,route,record}*_test.go`, `operator_finish_push.go`, `operator_finish_record.go` | `CMD_ROUTE` (both actual route parents and all chronological subtests), `CMD_M1` for the lock child, `CMD_STEM` for the existing read-back and status neighbours. |
| `episode_finish_dispatch{,_test}.go`, `episode_finish_operator.go`, `operator_finish_runner.go` | `CMD_NEW`, `CMD_DISPATCH`, `CMD_STEM`, `CLI_GUARDS`, `CMD_ADDED`. Explicitly includes `TestFinishProductionGHIdentity`, `TestFinishProductionGHArgv`, `TestOperatorFinishReadiness` and `TestSessionRootBudgets`. |
| `host/checkrun/checkrun_test.go` | `TestCheckrunHeadsAndSessionScrub`, `TestCheckrunWallCapKillsProcessGroup`, `TestCheckrunDeclaresInvalidInputs`, `TestCheckrunCompleteOutput`, `TestCheckrunCompleteOutputScrubsInheritedEnv`. |
| `host/daemon/{surface_operator_card_test,surface_operator_read,episode_finish,episode_finish_record}.go` | `DAEMON_ADDED`, `DAEMON_OUTSIDE`, `DAEMON_STEM`, `DAEMON_LOAD`, `DAEMON_GUARDS`, `DAEMON_RECORD`, `DAEMON_ASSETS`. |
| `host/store/{operator_finish,operator_finish_remote,operator_finish_record,episode_finish_record,episode_finish_record_test,store}.go` | `STORE_ADDED`, `STORE_STEM`, `STORE_GUARDS`, `STORE_ASSETS`, `STORE_NEW` with `TestOperatorFinishRemoteSteps` and M3's `TestCommitFinishRecord` plus all eight `store_test.go` stems and the dynamic deadline guard. `deadline_guard_test.go` adds `TestStoreSurfaceTakesContext` to the selected existing `TestStoreDeadlineGuardDynamic`. |
| `docs/QUICKSTART.md`, served assets/CSP/goldens and finish status | `CMD_QUICKSTART`, `CMD_LOAD`, `CMD_CHROME`, `CMD_FINISH_CHROME`, `CMD_CHROME_STEM`, `CMD_ASSETS`, `DAEMON_QUICKSTART`, `DAEMON_ASSETS`, `BROKER_QUICKSTART` and `APPMANIFEST_QUICKSTART`. The whole surfacepage leg runs the inherited card, CSP and asset checks. The eleven real-binary cmd e2es and daemon SeTools e2es stay in the plain fail-set comparisons. |

### 5.6 Named mutation ledger

The M1 and M2 sandbox ledgers remain under `$S/rt-final-ledger-M1/ledger` and `$S/rt-final-ledger-M2/ledger`. Their focused outside logs report `UNEXPECTED 0`. The Round 2 M3 sandbox ledger is `$S/rt-r2/named-stage/ledger`. The removed IDs `s11c-record-key-expiry-at-write` and `s11c-record-daemon-historical-key` were **SURVIVED** in the controller's Round 1 ledger and are now **RETIRED**. The new `s11c-heads-no-object` is M3-only and dies at `TestCommitFinishRecord/fresh`. The scratch transport probe killed all ten active M3 record mutants at their named rows (`$S/rt-r2/named-offline-route/ledger`). The real listener verdicts remain **PENDING-OUTSIDE** for the corrected M3. Re-run the M3 focused gate with the revised 52-ID manifest. The affected subset is `$S/rt-r2/affected-ids.txt` when routing the named gate separately.

````text ledger-M1
1 KILLED, 15 PENDING-OUTSIDE, 34 SKIPPED, 1 SURVIVED
jr1-lock-released-early PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/label-lost-reply go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
jr1-prefence-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/f6-detached go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
jr1-repo-scope-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/repository-scope go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
jr1-titlesha-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/title-digest go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
jr1-owner-dropped-step PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/foreign-step-owner go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
jr1-liverunner-dropped-in-write PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/stale-writer go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
jr1-pr-receipt-state-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/lost-reply go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
jr1-dispatch-cwd-home PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/lost-reply go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
jr1-draft-hardcoded-true PENDING-OUTSIDE TestOperatorFinishReadyRoute/pr/ready go test -count=1 -timeout 10m -run '^TestOperatorFinishReadyRoute$' -v ./cmd/ailang-worldd/
jr1-runoutput-nilenv-unscrubbed KILLED TestCheckrunCompleteOutputScrubsInheritedEnv
jr1-href-suffix-only2 PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/existing/foreign-status-link go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
jr1-href-suffix-only3-daemon PENDING-OUTSIDE TestOperatorFinishCardRejectsForeignPRLink go test -count=1 -timeout 10m -run '^TestOperatorFinishCardRejectsForeignPRLink$' -v ./host/daemon/
s11b-pr-label-removed PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/label-removed go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11b-pr-label-resume PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/label-unproven go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11b-pr-second-create PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/lost-empty-after-expiry go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11c-env-must-live SURVIVED TestCheckrunCompleteOutputScrubsInheritedEnv (must-live)
s11c-lock-must-live PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/label-lost-reply (must-live) go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11c-url-exact-case SKIPPED TestFinishProductionGHIdentity/canonical-case
s11c-url-foreign-repo SKIPPED TestFinishProductionGHIdentity/foreign-url
s11c-url-foreign-host SKIPPED TestFinishProductionGHIdentity/foreign-host
s11c-url-case-host SKIPPED TestFinishProductionGHIdentity/wrong-case-host
s11c-url-http SKIPPED TestFinishProductionGHIdentity/http-url
s11c-url-suffix SKIPPED TestFinishProductionGHIdentity/suffix-url
s11c-url-path-case SKIPPED TestFinishProductionGHIdentity/wrong-path-case
s11c-url-leading-zero SKIPPED TestFinishProductionGHIdentity/leading-zero
s11c-url-overflow SKIPPED TestFinishProductionGHIdentity/overflow-url
s11c-url-number SKIPPED TestFinishProductionGHIdentity/wrong-number
s11c-url-create-validation SKIPPED TestFinishProductionGHIdentity/create/foreign-repo
s11c-href-cmd SKIPPED TestOperatorFinishRouteWorker/pr/existing/foreign-status-link
s11c-href-daemon SKIPPED TestOperatorFinishCardRejectsForeignPRLink
s11c-expiry-stays-pending SKIPPED TestOperatorFinishRouteWorker/pr/expired-after-label
s11c-expiry-after-issued SKIPPED TestOperatorFinishRouteWorker/pr/lost-reply
s11c-closed-status SKIPPED TestOperatorFinishRouteWorker/pr/existing-closed
s11c-merged-status SKIPPED TestOperatorFinishRouteWorker/pr/existing-merged
s11c-url-must-live SKIPPED TestFinishProductionGHIdentity/canonical-case
s11c-record-no-runner SKIPPED TestOperatorFinishRouteWorker/pr/record-observed
s11c-record-adopted-after-expiry SKIPPED TestOperatorFinishRouteWorker/pr/record-observed/never-dispatched-after-expiry
s11c-record-start-after-expiry SKIPPED TestOperatorFinishRouteWorker/pr/record-observed/dispatch-started-after-expiry
s11c-record-key-expiry-at-write SKIPPED TestOperatorFinishRouteWorker/pr/record-observed
s11c-record-proof-binding SKIPPED TestOperatorFinishRouteWorker/pr/record-observed/foreign-proof-binding
s11c-record-pr-binding SKIPPED TestOperatorFinishRouteWorker/pr/record-observed/foreign-pr
s11c-record-scope-binding SKIPPED TestOperatorFinishRouteWorker/pr/record-observed/foreign-scope
s11c-record-written-twice SKIPPED TestOperatorFinishRouteWorker/pr/record-observed/lost-reply-once
s11c-record-no-credential-observation SKIPPED TestOperatorFinishRouteWorker/pr/record-observed/lost-reply-once
s11c-record-status SKIPPED TestOperatorFinishRouteWorker/pr/record-observed
s11c-heads-repair-clobbers SKIPPED TestCommitFinishRecord/old-with-newer-head
s11c-heads-foreign-used SKIPPED TestCommitFinishRecord/foreign-used
s11c-heads-no-repair SKIPPED TestCommitFinishRecord/fresh
s11c-heads-only-episode SKIPPED TestCommitFinishRecord/fresh
s11c-heads-must-live SKIPPED TestCommitFinishRecord/used-only
s11c-heads-no-rollback SKIPPED TestCommitFinishRecord/rollback
````


````text ledger-M2
12 KILLED, 19 PENDING-OUTSIDE, 18 SKIPPED, 2 SURVIVED
jr1-lock-released-early PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/label-lost-reply go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
jr1-prefence-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/f6-detached go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
jr1-repo-scope-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/repository-scope go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
jr1-titlesha-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/title-digest go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
jr1-owner-dropped-step PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/foreign-step-owner go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
jr1-liverunner-dropped-in-write PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/stale-writer go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
jr1-pr-receipt-state-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/lost-reply go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
jr1-dispatch-cwd-home PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/lost-reply go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
jr1-draft-hardcoded-true PENDING-OUTSIDE TestOperatorFinishReadyRoute/pr/ready go test -count=1 -timeout 10m -run '^TestOperatorFinishReadyRoute$' -v ./cmd/ailang-worldd/
jr1-runoutput-nilenv-unscrubbed KILLED TestCheckrunCompleteOutputScrubsInheritedEnv
jr1-href-suffix-only2 SKIPPED TestOperatorFinishRouteWorker/pr/existing/foreign-status-link
jr1-href-suffix-only3-daemon SKIPPED TestOperatorFinishCardRejectsForeignPRLink
s11b-pr-label-removed PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/label-removed go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11b-pr-label-resume PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/label-unproven go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11b-pr-second-create PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/lost-empty-after-expiry go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11c-env-must-live SURVIVED TestCheckrunCompleteOutputScrubsInheritedEnv (must-live)
s11c-lock-must-live PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/label-lost-reply (must-live) go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11c-url-exact-case KILLED TestFinishProductionGHIdentity/canonical-case
s11c-url-foreign-repo KILLED TestFinishProductionGHIdentity/foreign-url
s11c-url-foreign-host KILLED TestFinishProductionGHIdentity/foreign-host
s11c-url-case-host KILLED TestFinishProductionGHIdentity/wrong-case-host
s11c-url-http KILLED TestFinishProductionGHIdentity/http-url
s11c-url-suffix KILLED TestFinishProductionGHIdentity/suffix-url
s11c-url-path-case KILLED TestFinishProductionGHIdentity/wrong-path-case
s11c-url-leading-zero KILLED TestFinishProductionGHIdentity/leading-zero
s11c-url-overflow KILLED TestFinishProductionGHIdentity/overflow-url
s11c-url-number KILLED TestFinishProductionGHIdentity/wrong-number
s11c-url-create-validation KILLED TestFinishProductionGHIdentity/create/foreign-repo
s11c-href-cmd PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/existing/foreign-status-link go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11c-href-daemon PENDING-OUTSIDE TestOperatorFinishCardRejectsForeignPRLink go test -count=1 -timeout 10m -run '^TestOperatorFinishCardRejectsForeignPRLink$' -v ./host/daemon/
s11c-expiry-stays-pending PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/expired-after-label go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11c-expiry-after-issued PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/lost-reply go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11c-closed-status PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/existing-closed go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11c-merged-status PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/existing-merged go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11c-url-must-live SURVIVED TestFinishProductionGHIdentity/canonical-case (must-live)
s11c-record-no-runner SKIPPED TestOperatorFinishRouteWorker/pr/record-observed
s11c-record-adopted-after-expiry SKIPPED TestOperatorFinishRouteWorker/pr/record-observed/never-dispatched-after-expiry
s11c-record-start-after-expiry SKIPPED TestOperatorFinishRouteWorker/pr/record-observed/dispatch-started-after-expiry
s11c-record-key-expiry-at-write SKIPPED TestOperatorFinishRouteWorker/pr/record-observed
s11c-record-proof-binding SKIPPED TestOperatorFinishRouteWorker/pr/record-observed/foreign-proof-binding
s11c-record-pr-binding SKIPPED TestOperatorFinishRouteWorker/pr/record-observed/foreign-pr
s11c-record-scope-binding SKIPPED TestOperatorFinishRouteWorker/pr/record-observed/foreign-scope
s11c-record-written-twice SKIPPED TestOperatorFinishRouteWorker/pr/record-observed/lost-reply-once
s11c-record-no-credential-observation SKIPPED TestOperatorFinishRouteWorker/pr/record-observed/lost-reply-once
s11c-record-status SKIPPED TestOperatorFinishRouteWorker/pr/record-observed
s11c-heads-repair-clobbers SKIPPED TestCommitFinishRecord/old-with-newer-head
s11c-heads-foreign-used SKIPPED TestCommitFinishRecord/foreign-used
s11c-heads-no-repair SKIPPED TestCommitFinishRecord/fresh
s11c-heads-only-episode SKIPPED TestCommitFinishRecord/fresh
s11c-heads-must-live SKIPPED TestCommitFinishRecord/used-only
s11c-heads-no-rollback SKIPPED TestCommitFinishRecord/rollback
````


````text ledger-M3
17 KILLED, 31 PENDING-OUTSIDE, 2 SKIPPED, 3 SURVIVED
jr1-lock-released-early PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/label-lost-reply go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
jr1-prefence-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/f6-detached go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
jr1-repo-scope-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/repository-scope go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
jr1-titlesha-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/title-digest go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
jr1-owner-dropped-step PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/foreign-step-owner go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
jr1-liverunner-dropped-in-write PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/stale-writer go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
jr1-pr-receipt-state-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/lost-reply go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
jr1-dispatch-cwd-home PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/lost-reply go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
jr1-draft-hardcoded-true PENDING-OUTSIDE TestOperatorFinishReadyRoute/pr/ready go test -count=1 -timeout 10m -run '^TestOperatorFinishReadyRoute$' -v ./cmd/ailang-worldd/
jr1-runoutput-nilenv-unscrubbed KILLED TestCheckrunCompleteOutputScrubsInheritedEnv
jr1-href-suffix-only2 SKIPPED TestOperatorFinishRouteWorker/pr/existing/foreign-status-link
jr1-href-suffix-only3-daemon SKIPPED TestOperatorFinishCardRejectsForeignPRLink
s11b-pr-label-removed PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/label-removed go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11b-pr-label-resume PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/label-unproven go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11b-pr-second-create PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/lost-empty-after-expiry go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11c-env-must-live SURVIVED TestCheckrunCompleteOutputScrubsInheritedEnv (must-live)
s11c-lock-must-live PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/label-lost-reply (must-live) go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11c-url-exact-case KILLED TestFinishProductionGHIdentity/canonical-case
s11c-url-foreign-repo KILLED TestFinishProductionGHIdentity/foreign-url
s11c-url-foreign-host KILLED TestFinishProductionGHIdentity/foreign-host
s11c-url-case-host KILLED TestFinishProductionGHIdentity/wrong-case-host
s11c-url-http KILLED TestFinishProductionGHIdentity/http-url
s11c-url-suffix KILLED TestFinishProductionGHIdentity/suffix-url
s11c-url-path-case KILLED TestFinishProductionGHIdentity/wrong-path-case
s11c-url-leading-zero KILLED TestFinishProductionGHIdentity/leading-zero
s11c-url-overflow KILLED TestFinishProductionGHIdentity/overflow-url
s11c-url-number KILLED TestFinishProductionGHIdentity/wrong-number
s11c-url-create-validation KILLED TestFinishProductionGHIdentity/create/foreign-repo
s11c-href-cmd PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/existing/foreign-status-link go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11c-href-daemon PENDING-OUTSIDE TestOperatorFinishCardRejectsForeignPRLink go test -count=1 -timeout 10m -run '^TestOperatorFinishCardRejectsForeignPRLink$' -v ./host/daemon/
s11c-expiry-stays-pending PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/expired-after-label go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11c-expiry-after-issued PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/lost-reply go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11c-closed-status PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/existing-closed go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11c-merged-status PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/existing-merged go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11c-url-must-live SURVIVED TestFinishProductionGHIdentity/canonical-case (must-live)
s11c-record-no-runner PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/record-observed go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11c-record-adopted-after-expiry PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/record-observed/never-dispatched-after-expiry go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11c-record-start-after-expiry PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/record-observed/dispatch-started-after-expiry go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11c-record-proof-binding PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/record-observed/foreign-proof-binding go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11c-record-pr-binding PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/record-observed/foreign-pr go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11c-record-scope-binding PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/record-observed/foreign-scope go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11c-record-written-twice PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/record-observed/lost-reply-once go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11c-record-no-credential-observation PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/record-observed/lost-reply-once go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11c-record-world-scope-clock PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/record-observed/lost-reply-once go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11c-record-status PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/record-observed go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11c-heads-repair-clobbers KILLED TestCommitFinishRecord/old-with-newer-head
s11c-heads-foreign-used KILLED TestCommitFinishRecord/foreign-used
s11c-heads-no-repair KILLED TestCommitFinishRecord/fresh
s11c-heads-only-episode KILLED TestCommitFinishRecord/fresh
s11c-heads-no-object KILLED TestCommitFinishRecord/fresh
s11c-heads-must-live SURVIVED TestCommitFinishRecord/used-only (must-live)
s11c-heads-no-rollback KILLED TestCommitFinishRecord/rollback
````



## 6. Files, guards and gate scripts

The scripts below are re-based on iteration 458. Run them with `/bin/bash` 3.2 and an isolated Go test state and cache for each command. The five pinned tool variables are exported once by `env.sh`. The script's temp locations are private scratch or the individual test fixture. `gates.sh` runs the whole verifygate process and invokes the broker subprocess test in its outside mode. The two scripts and the exact scope verification are required even for the test-only stage. The final commit compares whole verifygate and broker, checks the broker guard by name and runs both semantic-share scripts. A context-root and exec-site census verifies exact equality. The final output artifact includes scope and goldens guards.

The prior M3 sandbox gate returned `GATE_RESULT issue=0` under `rt-guards-final.ExGBcM/gates.out`. It passed scope, native build, test-compile, native/Linux vet, pinned verify-ail, whole `host/verifygate` by fail set, semantic share, all ten semantic arms, caller census and fast acceptance. Round 2 reran gofmt on every changed Go file, repo-wide `go test -count=1 -run '^$' ./...`, native `go vet ./...`, `GOOS=linux go vet ./...` and fast acceptance at every stage. All returned 0 (`$S/rt-r2/static.raw`). The independent audit compared all 97 .ail, JS, CSS and golden paths by SHA-256 and line count at every stage. No asset hash moved. Whole store and checkrun race comparisons added zero failures at current base (`rt-safe-whole.CmM3dX`) during co-load. The terminal dispatch family plus detach/revoke regressions had 25 passes (`rt-terminal.IX5UjQ/tests.raw`). M3 registers the real exported store writer in the dynamic deadline/quarantine guard that caught the missing entry on the first sweep. `TestSessionRootBudgets`, `TestProductionContextRoots` and the daemon credential/writer inventories pass in fast acceptance.

| Bash 3.2.57 rehearsal | rc and evidence |
|---|---|
| `env.sh`, `selectors.sh`, `numstat.sh` | 0, actual invocation |
| `accept.sh`, `snapshot.sh` | 0, each milestone via the exact §7 block |
| `gates.sh`, `callers.sh` | 0, actual M3 gate and stage censuses |
| `outside.sh` focused/whole/chrome | 0 in `PLAN_REHEARSE=1` protocol. Actual listener/broker/Chrome verdicts are **UNINFORMATIVE UNDER SANDBOX**. The exact real invocations are in §4. |
| `commit-guards.sh` | 0 in `PLAN_REHEARSE=1`. Final whole broker and named broker guard require the controller. Both semantic scripts also ran on the final archive with read-only base Git metadata. |
| `named-mutants.sh` | See §5.6. Actual ledger, compile fence, firing parser control and copy hash restoration. |
| `bounded.py`, `failset.py`, `mutate.py`, `mkpatch.py` | Actual script, control or enclosing wrapper rc 0 on completed measures. |
| `commit-M1`, `commit-M2`, `commit-M3` | Syntax rc 0. Actual commit-time acceptance depends on the real listener and guards. |
| §7 `bash apply` | Actual rc 0 and `FINAL_APPLY_RC 0` on the final bytes. |

`grep -rn WORLD_CHROME .github/` found 0 hits. `grep -c 'go test' .github/workflows/ci.yml` returned 9. Whole verifygate produced no fail-set additions locally. The named subprocess test and final whole-broker run remain **UNINFORMATIVE UNDER SANDBOX**. The pre-executor command to close them is `/bin/bash "$S/outside.sh" "$S/st-M3" M3 focused` followed by `/bin/bash "$S/outside.sh" "$S/st-M3" M3 whole` against the completed iteration-459 base sets.


````bash env.sh
STATE="$HOME/.ailang/state/world-iter459"
S="$STATE/plan-scratch"
B=63c88ded5b01ab5830d3e7728d46639e9cafe60e
WORKTREE=/Users/voightkampff/dev/sunholo-data/.wt-world-iter459-row243-v4s11c
export STATE
export AILANG_BIN="$HOME/.pinned-ailang/v0.64.1/ailang" WORLD_PKG_AILANG_BIN="$HOME/.pinned-ailang/v0.64.1/ailang" WORLD_REQUIRE_SSH_KEYGEN=1
export WORLD_EXEC_NODE=/opt/homebrew/bin/node WORLD_TOOL_AILANG_BIN="$HOME/.pinned-ailang-tools/v0.64.1/ailang"
export GOPROXY=off GIT_OPTIONAL_LOCKS=0
unset GOFLAGS GH_TOKEN GITHUB_TOKEN GH_ENTERPRISE_TOKEN GITHUB_ENTERPRISE_TOKEN GH_CONFIG_DIR GH_HOST WORLD_PASSKEY_RECORD_DIR WORLD_CHROME WORLD_REQUIRE_PASSKEY_BROWSER
export AILANG_STATE_DIR="$S/iso/state" AILANG_CACHE_DIR="$S/iso/cache"

isolate_go() {
  AILANG_STATE_DIR=$(mktemp -d "$1/state.XXXXXX") || return 2
  AILANG_CACHE_DIR=$(mktemp -d "$1/cache.XXXXXX") || return 2
  export AILANG_STATE_DIR AILANG_CACHE_DIR
}
````


````bash selectors.sh
# Exact selection fragments for iteration 459 (row 243 V4 S11). Selectors may be combined with |.
CMD_SKIP='^(TestCLIAgainstSeToolsDaemon|TestCLINoGenesisIsNoWorldHead|TestDemoSeedApprovalPacket|TestDemoSeedEndToEnd|TestDemoSeedManifestReferences|TestDemoSeedProofStage|TestDemoSeedReadTestCheck|TestDemoSeedRejectsToolReportRefusals|TestDemoSeedRosterKindMismatchRefuses|TestDemoSeedWhyNamedLinks|TestMarketingStillRoutes)$'
# The route worker drives issuance (S10b), the read-back (S10c), the expiry and confirm-link rows
# (S10d), runs on newFinishRoute (S10e) and, from S11 M1, the push rows (operator_finish_push_test.go,
# its helper) after the read-back; M3's expired line is read by its expiry rows.
CMD_ROUTE='TestOperatorFinishRouteWorker|TestOperatorFinishReadyRoute'
CMD_M1='TestOperatorFinishPushChildLock'
CMD_M2='TestFinishProductionGHIdentity'
STORE_RECORD_STEMS='TestStoreSurfaceTakesContext|TestObjectPersistenceRoundTrip|TestObjectContentVerificationRejectsMismatch|TestWorldPersistenceRoundTrip|TestFrozenHeaderRoundTrip|TestCommitConflictOnStaleHead|TestRegistryHeadRoundTrip|TestCompareAndSetRegistryHead|TestVerificationCacheKeyIsExactlyThePair'
CMD_FAST='TestOperatorFinishAuth|TestOperatorFinishAuthInstall|TestOperatorFinishToolPins|TestOperatorFinishReadiness|TestReadBackFinishDecision|TestOperatorFinishVerbArgv|TestOperatorFinishBodyChecks|TestOperatorFakePresetEligibility'
DAEMON_FAST='TestDaemonCredentialWriterSites|TestDaemonDependencyAllowlist|TestDaemonCallerInventoryAliasControl'
selectors_for_stage() {
  CMD_NEW=$CMD_M1
  STORE_NEW="|TestOperatorFinishRemoteSteps|$STORE_RECORD_STEMS"
  DAEMON_RECORD='|TestEpisodeFinishOperatorProofAC11|TestEpisodeFinishScopeExpiry|TestEpisodeFinishOperatorProofExpiryBoundary|TestEpisodeFinishRecordRechecksScopeExpiry|TestEpisodeFinishAuthorizationPrecedesBody'
  DAEMON_OUTSIDE='TestOperatorFinishCardRejectsForeignPRLink'
  case "$1" in
    M1) CMD_NEW="$CMD_M1|$CMD_M2";;
    M2) CMD_NEW="$CMD_M1|$CMD_M2";;
    M3) CMD_NEW="$CMD_M1|$CMD_M2"; STORE_NEW="$STORE_NEW|TestCommitFinishRecord";;
    *) return 2;;
  esac
}
# S10e's Chrome walkthrough (skipped and counted without WORLD_CHROME, as in CI): counted in the race
# budget at its skip time; run for real only by outside.sh chrome and the named Chrome mutants.
CMD_FINISH_CHROME='TestOperatorFinishWalkthroughInChrome'
# S11 touched cmd files and their stems: operator_finish_runner.go (TestOperatorFinishReadiness),
# operator_finish_auth.go (TestOperatorFinishAuth, ...AuthInstall, ...ToolPins), operator_finish_push.go
# (helpers of CMD_ROUTE), operator_runner.go (CMD_STEM service neighbours), episode_finish_dispatch.go
# (the terminal dispatch's tests, CMD_DISPATCH: finishRemoteRef is extracted from its RemoteHead).
# Kept from S10d/S10e: the operator_finish_card stems (VerbArgv, BodyChecks).
CMD_ADDED='TestOperatorFinishVerbArgv|TestOperatorFinishBodyChecks|TestOperatorFinishReadiness|TestOperatorFinishToolPins'
CMD_DISPATCH='TestEpisodeFinishFenceAC1|TestEpisodeFinishValidationAC2|TestEpisodeFinishChecksAC3|TestEpisodeFinishUnsandboxedAC4|TestEpisodeFinishAttributionCommitDryRunAC5AC6|TestEpisodeFinishHelp|TestEpisodeFinishInfersPresetFromStartRecord|TestEpisodeFinishDeclineAC7|TestEpisodeFinishBytesAC8|TestEpisodeFinishDispatchAC9AC11AC12|TestEpisodeFinishOutcomesAC10|TestFinishRepository|TestEpisodeFinishProtected|TestFinishProductionGHArgv|TestEpisodeFinishRecordFailureKeepsSession|TestEpisodeFinishRevokeFailureF10|TestEpisodeFinishCredentialsMismatch|TestEpisodeFinishResumeAC13|TestEpisodeFinishRerunAC10|TestEpisodeFinishApprovalReuse|TestEpisodeFinishFixupRound|TestEpisodeFinishFinishedRerun|TestEpisodeFinishResumeGuards'
CMD_STEM='TestOperatorFinishAuth|TestOperatorFinishAuthInstall|TestOperatorFinishToolPins|TestOperatorServiceFence|TestOperatorServiceOwnership|TestRunnerPathRefusalClasses|TestOperatorServiceConfig|TestOperatorServicePair|TestOperatorServiceUpgradePairFence|TestOperatorServiceCancelConfirmation|TestOperatorRunnerKernelLock|TestOperatorServiceWriteScope|TestOperatorServiceEnvironment|TestOperatorStatusDisconnected|TestOperatorFlagParity|TestOperatorParsesLikeTheCLI|TestOperatorFinishPrep|TestOperatorCommitReconcile|TestOperatorCommitFailed|TestOperatorFinishChecks|TestOperatorFinishPrepExpiry|TestOperatorFinishJournalOnce|TestReadBackFinishDecision|TestFinishConfirmOnSurfaceRefusesBeforeTheStore|TestEpisodeFinishDetachAfterRecord|TestEpisodeFinishRevokeRealErrorIsF10'
# Every cmd test that reads docs/QUICKSTART.md and needs no real-binary e2e (the row-271 reds and the
# load-sensitive TestOperatorFilesReconcile/TestOperatorWorktreeWindow are run once, see the plan §5.5).
CMD_QUICKSTART='TestProfileInitQuickstartLineMatchesTheCLI|TestQuickstartAttendedStepsBoxMatchesSection9|TestQuickstartRunnerMintRecovery|TestQuickstartSection9FlagsMatchTheCLI|TestQuickstartSection10FlagsMatchTheCLI|TestQuickstartSection11FlagsMatchTheCLI|TestQuickstartSection18CardMatchesThePage|TestQuickstartSection18FlagsMatchTheCLI|TestQuickstartSection19MatchesTheBar|TestQuickstartSection20MatchesTheFinishFlag|TestQuickstartSection22RunsVerbatim|TestQuickstartServiceSectionMatchesTheCLIHelp|TestServeExecFlagsReachTheDaemonConfig|TestWhoamiServiceMessages|TestFinishPromptIsTheGolden'
CMD_CHROME_STEM='TestOperatorFakePresetEligibility'
CMD_CHROME='TestOperatorStartWalkthroughInChrome'
CLI_GUARDS='TestCLICredentialWriterSites|TestSessionRootBudgets|TestOperatorProductionDeadlines'
# host/store: operator_finish.go (TestOperatorFinishCompletedLaunch) and operator_finish_push.go
# (TestOperatorFinishPushReservation, and S11's TestOperatorFinishPushDispatch), plus S10d's lists.
STORE_ADDED='TestOperatorFinishPushDispatch|TestOperatorFinishCardExpiry|TestOperatorFinishPushReservation|TestNextOperatorFinishCard|TestOperatorFinishCardLink|TestOperatorFinishLinkedCard|TestOperatorFinishLinkedCardSchema9|TestPutLinkedVerbRequest|TestOperatorFinishCompletedLaunch'
STORE_STEM='TestCredentialsSchema9VerbRequests|TestConsumeVerbRequest|TestVerbRequestExpiryBoundary|TestPutVerbRequestSupersedes|TestPutVerbRequestGrammarCapPrune|TestVerbRequestsChecks'
STORE_GUARDS='TestProductionContextRoots|TestProductionGoSurface|TestCredentialsMethodsRequireADeadline|TestNoNewDeadlineFreeStoreReads|TestStoreDeadlineGuardDynamic|TestOperatorClaimRace|TestOperatorSchema10|TestOperatorSchema10Constraints|TestOperatorStepGuards'
# host/daemon/surface_operator_read.go has no stem test file: every surface_operator*_test.go test.
DAEMON_ADDED='TestOperatorFinishLinkedCard'
# Every surface_operator*_test.go test (the card, its served asset and its status) except the
# load-sensitive TestOperatorAdmissionHTTP (DAEMON_LOAD, run once outside), and the V3 confirm route.
DAEMON_STEM='TestSurfaceAppRoutes|TestSurfaceScriptRoute|TestSurfacePage|TestApprovalRoutesRefuseForeignHost|TestConfirmPageAssetsServed|TestDecidePageAssets|TestRequestsJSONConfirmationsGolden|TestOperatorReviewRefusesForgedCatalogue|TestOperatorReplayConflicts|TestOperatorLinksProjection|TestOperatorFinishAdmission|TestOperatorCardAssets|TestOperatorConfirmHTTP|TestOperatorConfirmProjection|TestOperatorConfirmationAdmissionNeighbours|TestConfirmPOSTGuards|TestConfirmPOSTRefusesBeforeAnyWrite|TestConfirmPOSTConfirms|TestConfirmPOSTRefusedAtC15|TestConsumeRefusalOperands'
DAEMON_LOAD='TestOperatorAdmissionHTTP'
# S11 touches no host/surfacepage file; kept: the card's tests and the whole package reads QUICKSTART.
SURFACE_STEM='TestOperatorCardStatusDisconnected|TestOperatorCardLinkAllowlist'
DAEMON_QUICKSTART='TestWorkbenchLiveQuickstartControl|TestWorkbenchLiveChromeDrill|TestSeToolsQuickstartPayloadsVerbatim|TestAGUIQuickstartControl|TestMCPQuickstartPayloadsVerbatim|TestQuickstartDecisionPacketSection|TestCommitBudgetAndUncertainReconcile|TestExecStartupRefusalTable|TestWorkspaceExecEpisodeSelectsItsProfile|TestWorkspacePackageCacheCoversLock'
DAEMON_GUARDS='TestDaemonCredentialWriterSites|TestDaemonDependencyAllowlist|TestDaemonCallerInventoryAliasControl'
BROKER_SUBPROCESS='TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential'

# host/worktree/push.go: every test in push_test.go (stem), whole host/worktree in accept outside.
WORKTREE_STEM='TestPushLocalNeverForces|TestPushIsolatedAppliesConfigAndNeverForces|TestPushIsolatedPassesAllowlistedEnv'

CMD_LOAD='TestOperatorFilesReconcile|TestOperatorWorktreeWindow'
# Added Quickstart readers (base inventory in §5.5).
BROKER_QUICKSTART='TestQuickstartSection10ProfilesLoad|TestQuickstartProtectedContract'
APPMANIFEST_QUICKSTART='TestShippedExampleIsValid'
CMD_ASSETS='TestLaunchSharedVectors|TestLaunchArgvFloorGoldens|TestWhyCharacterisedPaths|TestSurfaceIndexValidate|TestConfirmPageShowsTheFinishPromptInChrome'
STORE_ASSETS='TestJournalPayloadGoldenBytes|TestEffectJournalPayloadGoldenBytes|TestSchemaDDLMatchesCanonicalManifest'
DAEMON_ASSETS='TestApprovalRoutesRegistered|TestConfirmRoutesRegistered|TestConfirmationCardServed|TestRequestsJSONConfirmations|TestConfirmationLinksRequireVerifiedEpisodeAndRecordedFinish|TestAGUIGoldenRun|TestAGUIResumeExact|TestPasskeyPageRoutes|TestApprovePageRoutes|TestSurfaceFontRoute|TestSurfaceSecurityHeaders|TestSurfaceVerbOutcomes|TestWorkbenchLiveScriptTag|TestWorkbenchLiveScriptRoute|TestLiveScriptContract|TestWorkbenchSecurityHeaders|TestWorkbenchErrorPageInert|TestWorkbenchStillAllRegions|TestSurfaceFollowChrome|TestSurfaceLiveChrome'
````


````bash accept.sh
#!/bin/bash
# TREE M1|M2|M3 [fast|outside|outside-race|outside-1777]. S11 (iteration 459). Prints LEG lines and ACCEPT_OK <M> <mode> last.
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
. "$TOOLS/selectors.sh"
T=$(cd "$1" && pwd -P) || exit 2
M=$2 mode=${3:-fast}
selectors_for_stage "$M" || exit 2
root=${REHEARSAL_ROOT:-"$S"}
BASE_TREE=${ACCEPT_BASE_TREE:-"$TOOLS/base-tree"}
L=$(mktemp -d "$root/accept.$M.$mode.XXXXXX") || exit 2
export AILANG_STATE_DIR="$L/state" AILANG_CACHE_DIR="$L/cache"
mkdir "$AILANG_STATE_DIR" "$AILANG_CACHE_DIR" "$L/tmp" || exit 2
echo "ACCEPT_LOGS $L"
python3 "$TOOLS/failset.py" --control || exit 2
result=0
note() { printf '%s\n' "$*" | tee -a "$L/legs.txt"; }
named() {
  local tag=$1 pkg=$2 selector=$3 tree=$4 rc=0 parser=0 started name
  shift 4
  isolate_go "$L" || exit 2
  started=$(date +%s)
  { date -u; uptime; } > "$L/$tag.load"
  (cd "$tree" && TMPDIR="${LEG_TMPDIR:-$L/tmp}" python3 "$TOOLS/bounded.py" 680 go test -v -count=1 -timeout 10m "$@" "./$pkg/" -run "^($selector)\$") > "$L/$tag.raw" 2>&1 || rc=$?
  python3 "$TOOLS/failset.py" "$L/$tag.raw" "$rc" "$pkg" > "$L/$tag.fails" 2> "$L/$tag.parser" || parser=$?
  if [ "$parser" -eq 77 ]; then note "LEG $tag UNINFORMATIVE UNDER SANDBOX ($L/$tag.raw)"; [ "$result" -ne 0 ] || result=77; return; fi
  if [ "$parser" -ne 0 ]; then note "LEG $tag INSTRUMENT FAILURE ($L/$tag.raw)"; result=2; return; fi
  if [ "$rc" -ne 0 ]; then note "LEG $tag FAILED $(paste -sd, "$L/$tag.fails")"; result=1; return; fi
  for name in $(printf '%s\n' "$selector" | tr '|' ' '); do
    if [ "$tree" = "$T" ] && ! grep -Fq -- "--- PASS: $name (" "$L/$tag.raw" && ! grep -Fq -- "--- SKIP: $name (" "$L/$tag.raw"; then
      note "LEG $tag INSTRUMENT FAILURE missing named result $name"; result=2
    fi
  done
  note "LEG $tag OK $(( $(date +%s)-started ))s load=[$(tail -1 "$L/$tag.load" | sed 's/.*averages: //')]"
}
# Selected whole legs compare qualified fail sets to the controllers' base.
whole() {
  local tag=$1 pkg=$2 limit=$3 baseline=$4 rc=0
  isolate_go "$L" || exit 2
  (cd "$T" && TMPDIR="$L/tmp" python3 "$TOOLS/bounded.py" 1700 go test -count=1 -timeout "$limit" "./$pkg/") > "$L/$tag.raw" 2>&1 || rc=$?
  python3 "$TOOLS/failset.py" "$L/$tag.raw" "$rc" "$pkg" > "$L/$tag.fails" || { result=2; return; }
  if [ ! -f "$baseline" ]; then note "LEG $tag INSTRUMENT FAILURE missing baseline $baseline"; result=2; return; fi
  comm -13 <(sort -u "$baseline") "$L/$tag.fails" > "$L/$tag.new"
  if [ -s "$L/$tag.new" ]; then note "LEG $tag NEW FAIL SET $(cat "$L/$tag.new")"; result=1
  else note "LEG $tag OK fail-set vs $baseline"; fi
}
compile() {
  local rc=0
  isolate_go "$L" || exit 2
  (cd "$T" && TMPDIR="$L/tmp" python3 "$TOOLS/bounded.py" 450 go test -count=1 -run '^$' ./cmd/ailang-worldd/ ./host/store/ ./host/daemon/ ./host/surfacepage/ ./host/worktree/ ./host/checkrun/) > "$L/compile.raw" 2>&1 || rc=$?
  if [ "$rc" -eq 0 ]; then note "LEG test-compile OK"; else note "LEG test-compile FAILED"; result=1; fi
}
# Paired -race readings: base tree then stage, three readings, decide on the minimum added total.
# A test absent on the base tree counts its whole stage time as added.
budget() {
  local pkg=$1 selector=$2 cap=$3 attempt totals="$L/${pkg##*/}.totals" min sum
  shift 3
  : > "$totals"
  for attempt in 1 2 3; do
    named "${pkg##*/}-race-$attempt-base" "$pkg" "$selector" "$BASE_TREE" -race "$@"
    named "${pkg##*/}-race-$attempt-stage" "$pkg" "$selector" "$T" -race "$@"
    [ "$result" -eq 0 ] || return
    sum=$(awk -v pkg="$pkg" -v sel="^($selector)\$" -v n="$attempt" '
      $1=="---" && $2=="PASS:" && $3 ~ sel { t=$4; gsub(/[()s]/,"",t); if (FILENAME ~ /-base\.raw$/) b[$3]=t; else s[$3]=t }
      END { for (k in s) { d=s[k]-(k in b ? b[k] : 0); if (d<0) d=0; sum+=d
              printf "RACE_TEST %s reading=%s %s base=%.2fs stage=%.2fs added=%.2fs\n", pkg, n, k, (k in b ? b[k] : 0), s[k], d > "/dev/stderr" }
            printf "%.2f\n", sum }' "$L/${pkg##*/}-race-$attempt-base.raw" "$L/${pkg##*/}-race-$attempt-stage.raw" 2>> "$L/legs.txt")
    echo "$sum" >> "$totals"
    grep '^RACE_TEST' "$L/legs.txt" | grep -F "RACE_TEST $pkg reading=$attempt " || true
    note "RACE_READING $pkg reading=$attempt added=${sum}s base_uptime=[$(tail -1 "$L/${pkg##*/}-race-$attempt-base.load")] stage_uptime=[$(tail -1 "$L/${pkg##*/}-race-$attempt-stage.load")]"
  done
  min=$(sort -n "$totals" | head -1)
  note "RACE_BUDGET $pkg added_min=${min}s cap=${cap}s readings=$(paste -sd, "$totals")"
  awk -v r="$min" -v c="$cap" 'BEGIN { exit !(r<=c) }' || result=1
}
checkrun='TestCheckrunHeadsAndSessionScrub|TestCheckrunWallCapKillsProcessGroup|TestCheckrunDeclaresInvalidInputs|TestCheckrunCompleteOutput|TestCheckrunCompleteOutputScrubsInheritedEnv'
case "$mode" in
  fast)
    compile
    named cmd-fast cmd/ailang-worldd "$CMD_NEW|$CMD_FAST|$CLI_GUARDS|TestFinishProductionGHArgv" "$T"
    named store-fast host/store "$STORE_ADDED|$STORE_GUARDS$STORE_NEW" "$T"
    named worktree-fast host/worktree "$WORKTREE_STEM" "$T"
    named checkrun-fast host/checkrun "$checkrun" "$T"
    named daemon-fast host/daemon "$DAEMON_FAST$DAEMON_RECORD" "$T"
    named surface-fast host/surfacepage "$SURFACE_STEM" "$T"
    note "UNINFORMATIVE UNDER SANDBOX: /bin/bash $TOOLS/outside.sh $T $M focused"
    note "UNINFORMATIVE UNDER SANDBOX: /bin/bash $TOOLS/outside.sh $T $M chrome"
    ;;
  outside)
    compile
    named cmd-focused cmd/ailang-worldd "$CMD_ROUTE|$CMD_FINISH_CHROME|$CMD_NEW|$CMD_ADDED|$CMD_STEM|$CMD_QUICKSTART|$CMD_CHROME_STEM|$CLI_GUARDS|$CMD_DISPATCH|$CMD_ASSETS" "$T"
    named cmd-load cmd/ailang-worldd "$CMD_LOAD" "$T"
    named store-focused host/store "$STORE_ADDED|$STORE_STEM|$STORE_GUARDS|$STORE_ASSETS$STORE_NEW" "$T"
    named worktree-focused host/worktree "$WORKTREE_STEM" "$T"
    named checkrun-focused host/checkrun "$checkrun" "$T"
    named daemon-focused host/daemon "$DAEMON_ADDED|$DAEMON_OUTSIDE|$DAEMON_STEM|$DAEMON_QUICKSTART|$DAEMON_GUARDS|$DAEMON_LOAD|$DAEMON_ASSETS$DAEMON_RECORD" "$T"
    named surface-focused host/surfacepage "$SURFACE_STEM" "$T"
    whole surface-whole host/surfacepage 18m "$STATE/base/surfacepage-plain.fails"
    named appmanifest-runbook host/appmanifest "$APPMANIFEST_QUICKSTART" "$T"
    named broker-runbook host/broker "$BROKER_QUICKSTART" "$T"
    ;;
  outside-race)
    budget cmd/ailang-worldd "$CMD_ROUTE|$CMD_NEW|TestFinishProductionGHArgv|TestOperatorFinishAuth" 15 -skip "$CMD_SKIP"
    budget host/daemon "$DAEMON_ADDED|$DAEMON_OUTSIDE|TestOperatorCardAssets$DAEMON_RECORD" 12
    ;;
  outside-1777)
    mkdir -m 1777 "$L/t1777" && mkdir -m 0700 "$L/t1777/inside" || exit 2
    LEG_TMPDIR="$L/t1777/inside" named cmd-1777 cmd/ailang-worldd "$CMD_ROUTE|$CMD_NEW|$CMD_FAST" "$T"
    LEG_TMPDIR="$L/t1777/inside" named daemon-1777 host/daemon "$DAEMON_OUTSIDE" "$T"
    ;;
  rehearsal)
    note "ACCEPT_REHEARSAL shell=$BASH_VERSION"
    ;;
  *) exit 2;;
esac
[ "$result" -eq 0 ] || exit "$result"
echo "ACCEPT_OK $M $mode"
````


````bash gates.sh
#!/bin/bash
# TREE M1|M2|M3 [local|outside]. S11 (iteration 459). Static, census, scope and acceptance gates on one stage; LEG lines,
# GATE_RESULT and ALL_DONE last. Whole-package compares are outside.sh whole.
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
T=$(cd "$1" && pwd -P) || exit 2
M=$2 mode=${3:-local}
case "$M" in M1|M2|M3) ;; *) exit 2;; esac
L=$(mktemp -d "${REHEARSAL_ROOT:-$S}/gates.$M.XXXXXX") || exit 2
export AILANG_STATE_DIR=$(mktemp -d "$L/state.XXXX") AILANG_CACHE_DIR=$(mktemp -d "$L/cache.XXXX")
mkdir "$L/tmp" || exit 2
python3 "$TOOLS/failset.py" --control || exit 2
echo "GATE_LOGS $L"
issue=0
leg() { local tag=$1 started rc=0; shift; isolate_go "$L" || exit 2; started=$(date +%s); (cd "$T" && TMPDIR="$L/tmp" python3 "$TOOLS/bounded.py" 800 "$@") > "$L/$tag.raw" 2>&1 || rc=$?
  if [ "$rc" -eq 0 ]; then echo "LEG $tag OK $(( $(date +%s)-started ))s"; else echo "LEG $tag FAILED rc=$rc ($L/$tag.raw)"; issue=1; fi; }
SNAP_BASE="$TOOLS/base-tree" SNAP_PARENT="$L/snap" /bin/bash "$TOOLS/snapshot.sh" "$T" "$M" > "$L/snapshot.raw" 2>&1 || issue=1
if diff -u "$TOOLS/changed-$M" <(awk '{print $2}' "$L/snap/$M/STATUS") > "$L/scope.diff"; then echo "LEG scope OK $(grep -c . "$TOOLS/changed-$M") files"
else echo "LEG scope FAILED ($L/scope.diff)"; issue=1; fi
gofiles=$(grep '\.go$' "$TOOLS/changed-$M" | tr '\n' ' ')
leg gofmt bash -c "test -z \"\$(gofmt -l $gofiles)\""
leg build go build ./...
leg vet go vet ./...
leg linux-vet env GOOS=linux go vet ./...
leg test-compile go test -count=1 -run '^$' ./cmd/ailang-worldd/ ./host/store/ ./host/daemon/ ./host/surfacepage/ ./host/worktree/ ./host/checkrun/
leg verify-ail /bin/bash ./scripts/verify_ail.sh
rc=0
isolate_go "$L" || exit 2
(cd "$T" && TMPDIR="$L/tmp" python3 "$TOOLS/bounded.py" 1500 go test -count=1 -timeout 20m ./host/verifygate/) > "$L/verifygate.raw" 2>&1 || rc=$?
parse=0
python3 "$TOOLS/failset.py" "$L/verifygate.raw" "$rc" host/verifygate > "$L/verifygate.fails" || parse=$?
if [ "$parse" -eq 77 ] && [ "$mode" = local ]; then
  echo "LEG verifygate UNINFORMATIVE UNDER SANDBOX: /bin/bash $TOOLS/outside.sh $T $M focused"
elif [ "$parse" -eq 0 ]; then
  if [ -f "$STATE/base/verifygate-plain.fails" ]; then
    comm -13 <(sort -u "$STATE/base/verifygate-plain.fails") "$L/verifygate.fails" > "$L/verifygate.new"
    [ ! -s "$L/verifygate.new" ] && echo 'LEG verifygate OK by fail set' || { cat "$L/verifygate.new"; issue=1; }
  else
    echo "PENDING — controller to measure: /bin/bash $TOOLS/outside.sh $T $M focused"
  fi
else
  issue=1
fi
# Use the pinned base index read-only to run inventory and drift arms on an archive.
repo_index=$(git -C "$WORKTREE" rev-parse --absolute-git-dir) || exit 2
leg semantic-share env GIT_DIR="$repo_index" GIT_WORK_TREE="$T" /bin/bash ./scripts/semantic_share.sh --check
leg semantic-arms env GIT_DIR="$repo_index" GIT_WORK_TREE="$T" /bin/bash ./scripts/test_semantic_share.sh
leg caller-census /bin/bash "$TOOLS/callers.sh" "$TOOLS/base-tree" "$T" "$M"
if [ "$mode" = outside ]; then
  leg broker-subprocess go test -count=1 -timeout 10m -run '^TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential$' ./host/broker/
  for a in outside outside-1777; do leg "accept-$a" /bin/bash "$TOOLS/accept.sh" "$T" "$M" "$a"; done
else
  echo "UNINFORMATIVE UNDER SANDBOX: /bin/bash $TOOLS/outside.sh $T $M focused (broker subprocess driver binds)"
  leg accept-fast /bin/bash "$TOOLS/accept.sh" "$T" "$M" fast
fi
echo "GATE_RESULT issue=$issue"
echo ALL_DONE
exit "$issue"
````


````bash outside.sh
#!/bin/bash
# TREE M1|M2|M3 [focused|whole|chrome]. S11 (iteration 459). Outside the sandbox. Prints LEG lines, a firing parser
# control, GATE_RESULT and ALL_DONE last. Whole legs compare TEXT fail sets with $STATE/base,
# or with this run's own base-tree leg when the controller has not recorded that leg.
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
. "$TOOLS/selectors.sh"
T=$(cd "$1" && pwd -P) || exit 2
M=$2 mode=${3:-focused}
case "$M" in M1|M2|M3) ;; *) exit 2;; esac
L=$(mktemp -d "$S/outside.$M.$mode.XXXXXX") || exit 2
echo "OUTSIDE_LOGS $L"
python3 "$TOOLS/failset.py" --control || exit 2
issue=0 pending=0
note() { printf '%s\n' "$*" | tee -a "$L/legs.txt"; }
iso() { export AILANG_STATE_DIR=$(mktemp -d "$L/state.XXXX") AILANG_CACHE_DIR=$(mktemp -d "$L/cache.XXXX"); }
whole() {
  local tag=$1 bound=$2 pkg=$3 tree=$4 rc=0 parser=0 started
  shift 4
  iso; started=$(date +%s)
  { date -u; uptime; } > "$L/$tag.load"
  (cd "$tree" && python3 "$TOOLS/bounded.py" "$bound" go test -count=1 "$@" "./$pkg/") > "$L/$tag.raw" 2>&1 || rc=$?
  echo "$rc" > "$L/$tag.rc"
  python3 "$TOOLS/failset.py" "$L/$tag.raw" "$rc" "$pkg" > "$L/$tag.fails" 2> "$L/$tag.parser" || parser=$?
  if [ "$parser" -eq 77 ]; then note "LEG $tag UNINFORMATIVE UNDER SANDBOX ($L/$tag.raw)"; issue=1; return; fi
  if [ "$parser" -ne 0 ]; then note "LEG $tag INSTRUMENT FAILURE rc=$rc parser=$parser"; issue=1; return; fi
  note "LEG $tag recorded rc=$rc fails=$(grep -c . "$L/$tag.fails") $(( $(date +%s)-started ))s load=[$(tail -1 "$L/$tag.load" | sed 's/.*averages: //')]"
}
compare() {
  local tag=$1 base=$2
  if [ ! -f "$base" ]; then note "LEG compare-$tag PENDING (no base fail set $base)"; pending=1; return; fi
  if [ ! -f "$L/$tag.fails" ]; then note "LEG compare-$tag SKIPPED (no stage evidence)"; issue=1; return; fi
  if grep -q 'INSTRUMENT FAILURE\|UNINFORMATIVE' "$L/$tag.parser"; then note "LEG compare-$tag INSTRUMENT FAILURE ($(cat "$L/$tag.parser"))"; issue=1; return; fi
  local new; new=$(comm -13 <(sort -u "$base") <(sort -u "$L/$tag.fails"))
  if [ -z "$new" ]; then note "LEG compare-$tag OK (stage $(grep -c . "$L/$tag.fails") base $(grep -c . "$base"))"
  else note "LEG compare-$tag NEW FAIL SET: $(echo $new)"; issue=1; fi
}
basefile() { if [ -f "$STATE/base/$1.fails" ]; then echo "$STATE/base/$1.fails"; else echo "$L/base-$1.fails"; fi; }
guards() {
  if [ "${PLAN_REHEARSE:-0}" = 1 ]; then note "LEG guards UNINFORMATIVE UNDER SANDBOX (broker subprocess driver binds loopback)"; return; fi
  whole verifygate-plain 1500 host/verifygate "$T" -timeout 20m
  whole broker-subprocess 600 host/broker "$T" -timeout 10m -run "^($BROKER_SUBPROCESS)\$"
  compare verifygate-plain "$(basefile verifygate-plain)"
  [ "$(cat "$L/broker-subprocess.rc")" = 0 ] || issue=1
}
if [ "${PLAN_REHEARSE:-0}" = 1 ]; then
  case "$mode" in focused|whole|chrome) ;; *) exit 2;; esac
  note "UNINFORMATIVE UNDER SANDBOX: /bin/bash $TOOLS/outside.sh $T $M $mode"
  echo ALL_DONE
  exit 0
fi
case "$mode" in
  focused)
    /bin/bash "$TOOLS/accept.sh" "$T" "$M" outside > "$L/accept.out" 2>&1; note "LEG accept rc=$? $(tail -1 "$L/accept.out")"
    /bin/bash "$TOOLS/accept.sh" "$T" "$M" outside-race > "$L/race.out" 2>&1; note "LEG accept-race rc=$? $(tail -1 "$L/race.out")"
    grep -E '^(RACE_|LEG )' "$L/race.out" | sed 's/^/  /' | tee -a "$L/legs.txt"
    /bin/bash "$TOOLS/accept.sh" "$T" "$M" outside-1777 > "$L/1777.out" 2>&1; note "LEG accept-1777 rc=$? $(tail -1 "$L/1777.out")"
    for f in accept race 1777; do tail -1 "$L/$f.out" | grep -q '^ACCEPT_OK' || issue=1; done
    if [ "${OUTSIDE_SKIP_NAMED:-0}" = 1 ]; then note "LEG named SKIPPED (OUTSIDE_SKIP_NAMED=1; ledger run separately)"
    else
      /bin/bash "$TOOLS/named-mutants.sh" "$T" "$L/named" "$M" > "$L/named.out" 2>&1; note "LEG named rc=$? $(grep -c . "$L/named/ledger" 2>/dev/null) ids"
      tail -1 "$L/named.out" | grep -q ALL_DONE && grep -q '^UNEXPECTED 0$' "$L/named.out" || issue=1
    fi
    guards
    ;;
  chrome)
    # Paired readings (rule 5): base tree then stage, CHROME_READINGS times (default 3), each with its
    # uptime; decide on the paired pass rate, never on one reading. S11: both walkthroughs exist on
    # the base, so base and stage each run both (the stage also runs the stem test). One more
    # stage reading of the finish walkthrough runs with TMPDIR under a 1777 parent (runnerPath).
    export WORLD_CHROME="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" WORLD_REQUIRE_PASSKEY_BROWSER=1
    n=${CHROME_READINGS:-3}; [ "$n" -ge 3 ] || exit 2
    i=1 bp=0 sp=0 fp=0 fb=0
    while [ "$i" -le "$n" ]; do
      whole chrome-base-$i 600 cmd/ailang-worldd "$TOOLS/base-tree" -v -timeout 8m -run "^($CMD_CHROME|$CMD_FINISH_CHROME)\$"
      whole chrome-stage-$i 600 cmd/ailang-worldd "$T" -v -timeout 8m -run "^($CMD_CHROME|$CMD_FINISH_CHROME|$CMD_CHROME_STEM)\$"
      for side in base stage; do
        r=$(grep -E -- "^--- (PASS|FAIL): $CMD_CHROME " "$L/chrome-$side-$i.raw" | head -1)
        note "CHROME_READING start $side $i ${r:-NO RESULT} load=[$(tail -1 "$L/chrome-$side-$i.load" | sed 's/.*averages: //')]"
      done
      for side in base stage; do
        r=$(grep -E -- "^--- (PASS|FAIL): $CMD_FINISH_CHROME " "$L/chrome-$side-$i.raw" | head -1)
        note "CHROME_READING finish $side $i ${r:-NO RESULT} load=[$(tail -1 "$L/chrome-$side-$i.load" | sed 's/.*averages: //')]"
      done
      grep -Fq -- "--- PASS: $CMD_FINISH_CHROME (" "$L/chrome-base-$i.raw" && fb=$((fb + 1))
      grep -Fq -- "--- PASS: $CMD_CHROME (" "$L/chrome-base-$i.raw" && bp=$((bp + 1))
      grep -Fq -- "--- PASS: $CMD_CHROME (" "$L/chrome-stage-$i.raw" && sp=$((sp + 1))
      grep -Fq -- "--- PASS: $CMD_FINISH_CHROME (" "$L/chrome-stage-$i.raw" && fp=$((fp + 1))
      grep -Fq -- "--- PASS: $CMD_CHROME_STEM (" "$L/chrome-stage-$i.raw" || issue=1
      i=$((i + 1))
    done
    note "CHROME_PAIRED start base=$bp/$n stage=$sp/$n finish base=$fb/$n stage=$fp/$n"
    [ "$sp" -ge $((bp - 1)) ] && [ "$sp" -ge 1 ] && [ "$fp" -ge $((fb - 1)) ] && [ "$fp" -ge 1 ] || issue=1
    mkdir -m 1777 "$L/t1777" && mkdir -m 0700 "$L/t1777/inside" || exit 2
    TMPDIR="$L/t1777/inside" whole chrome-finish-1777 600 cmd/ailang-worldd "$T" -v -timeout 8m -run "^($CMD_FINISH_CHROME)\$"
    r=$(grep -E -- "^--- (PASS|FAIL): $CMD_FINISH_CHROME " "$L/chrome-finish-1777.raw" | head -1)
    note "CHROME_READING finish-1777 stage ${r:-NO RESULT} load=[$(tail -1 "$L/chrome-finish-1777.load" | sed 's/.*averages: //')]"
    grep -Fq -- "--- PASS: $CMD_FINISH_CHROME (" "$L/chrome-finish-1777.raw" || issue=1
    unset WORLD_CHROME WORLD_REQUIRE_PASSKEY_BROWSER
    if [ "${OUTSIDE_SKIP_GUARDS:-0}" = 1 ]; then note "LEG guards SKIPPED (OUTSIDE_SKIP_GUARDS=1; run by focused)"; else guards; fi
    ;;
  whole)
    if ! grep -Fxq "ALL_DONE for $B" "$STATE/baseline.done" 2>/dev/null; then
      note "PENDING — controller to measure: /bin/bash $TOOLS/outside.sh $T $M whole"
      echo ALL_DONE
      exit 75
    fi
    whole cmd-plain 2900 cmd/ailang-worldd "$T" -timeout 45m
    whole base-cmd-race 2900 cmd/ailang-worldd "$TOOLS/base-tree" -race -timeout 45m -skip "$CMD_SKIP"
    whole cmd-race 2900 cmd/ailang-worldd "$T" -race -timeout 45m -skip "$CMD_SKIP"
    whole daemon-plain 2900 host/daemon "$T" -timeout 45m
    whole daemon-race 2900 host/daemon "$T" -race -timeout 45m
    whole store-plain 1500 host/store "$T" -timeout 20m
    whole store-race 1500 host/store "$T" -race -timeout 20m
    whole surfacepage-plain 1500 host/surfacepage "$T" -timeout 18m
    whole checkrun-race 900 host/checkrun "$T" -race -timeout 14m
    whole worktree-race 900 host/worktree "$T" -race -timeout 14m
    whole verifygate-plain 1500 host/verifygate "$T" -timeout 20m
    whole broker-plain 1500 host/broker "$T" -timeout 20m
    whole broker-subprocess 600 host/broker "$T" -timeout 10m -run "^($BROKER_SUBPROCESS)\$"
    [ "$(cat "$L/broker-subprocess.rc")" = 0 ] || issue=1
    for leg in cmd-plain daemon-plain daemon-race store-plain store-race verifygate-plain broker-plain surfacepage-plain worktree-race checkrun-race; do
      compare "$leg" "$(basefile "$leg")"
    done
    compare cmd-race "$L/base-cmd-race.fails"
    for leg in cmd-race daemon-race; do
      secs=$(awk '/^(ok|FAIL)[[:space:]]+github.com/{print $NF}' "$L/$leg.raw" | tr -d s | tail -1)
      if awk -v s="${secs:-0}" 'BEGIN{exit !(s>0 && s<=900)}'; then note "LEG $leg-race-bound OK ${secs}s<=900s"
      else note "LEG $leg-race-bound CHECK ${secs:-none}s (repeat quietly; merge CI decides)"; pending=1; fi
    done
    ;;
  *) exit 2;;
esac
note "GATE_RESULT issue=$issue pending=$pending"
echo ALL_DONE
[ "$issue" -eq 0 ] || exit 1
[ "$pending" -eq 0 ] || exit 77
[ "$issue" -eq 0 ] && [ "$pending" -eq 0 ]
````


````bash snapshot.sh
#!/bin/bash
# snapshot.sh TREE M1|M2|M3. Cumulative snapshot of every file added or changed since the base export
# (repo-relative), plus DELETED, STATUS and MANIFEST.sha256. The two plan files and .git are
# excluded; a milestone with no docs/, app/ or cmd/ change is fine. SNAP_BASE overrides the base
# export and SNAP_PARENT overrides $STATE/snap (rehearsal). SNAPSHOT_OK <M> last.
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
T=$(cd "$1" && pwd -P) || exit 2
M=$2
case "$M" in M1|M2|M3) ;; *) exit 2;; esac
BASE=${SNAP_BASE:-"$TOOLS/base-tree"}
[ -d "$BASE/cmd" ] || { echo "no base export $BASE"; exit 2; }
D="${SNAP_PARENT:-$STATE/snap}/$M"
rm -rf "$D" && mkdir -p "$D" || exit 2
PLAN1=design_docs/planned/w-world-address-bar-verbs-v4s11c-sprint-plan.md
PLAN2=design_docs/planned/sprint_w-world-address-bar-verbs-v4s11c.json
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
# BASE_TREE STAGE_TREE M1|M2|M3. S11 (iteration 459). Production (non-test Go) caller census, base vs stage, with a firing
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
row() { # name pattern base-want stage-want
  local b h expected=$4; if [ "$M" = M3 ] && [ "$#" -gt 4 ]; then expected=$5; fi; b=$(n "$B" "$2"); h=$(n "$H" "$2")
  echo "CALLERS $1 base=$b stage=$h want=$3/$expected"
  [ "$b" = "$3" ] && [ "$h" = "$expected" ] || { all "$H" "$2"; echo "UNEXPECTED $1"; fail=1; }
}
# Positive control: one injected caller line must move the count by one.
ctl=$(mktemp -d "$S/rt-census.XXXXXX") || exit 2
mkdir -p "$ctl/cmd" "$ctl/host"
printf 'package x\n\nfunc f() {\n\t_ = db.PutVerbRequest(ctx, row, now)\n\tpost(FinishRequest{Phase: "record-observed"})\n}\n' > "$ctl/host/control.go"
[ "$(n "$ctl" '\.PutVerbRequest\(')" = 1 ] && [ "$(n "$ctl" 'Phase: "record-observed"')" = 1 ] && echo "CALLER_CENSUS_CONTROL put=1 record-observed=1" || { echo "INSTRUMENT FAILURE: census control"; rm -rf "$ctl"; exit 2; }
rm -rf "$ctl"
row request '\.RequestOperatorAction\(' 1 1
row judge '\.JudgeOperatorAction\(' 1 1
row store-confirm 'db\.ConfirmOperatorAction\(|\.ConfirmOperatorAction\(ctx' 1 1
row claim '\.ClaimOperatorAction\(' 2 2
row private-entry 'runEpisodeFinishWithPrep\(' 1 1
row local-commit '(\.git|in\.git)\.commit\(' 1 1
row attended-commit 'worktree\.CommitWithCommitter\(' 1 1
row worktree-push 'worktree\.Push\(' 1 1
row worktree-push-isolated 'worktree\.PushIsolated\(' 1 1
row dispatch-push 'seam\.Push\(' 1 1
row dispatch-label 'seam\.CreateLabel\(' 2 2 2
row dispatch-view-pr 'seam\.ViewPR\(' 2 2 2
row dispatch-create-pr 'seam\.CreatePR\(' 2 2 2
row create-label-all '\.CreateLabel\(' 2 2 2
row view-pr-all '\.ViewPR\(' 2 2 2
row create-pr-all '\.CreatePR\(' 2 2 2
row finish-record 'Phase: "record"' 1 1
row finish-detach 'finishDetach\(' 2 2
row finish-revoke 'revoke\(\)' 2 2
row finish-revoke-seam 'finishRevoke\(' 1 1
row finish-handler '\.handleEpisodeFinish\b' 1 1
row record-observed 'Phase: "record-observed"' 0 0 1
row record-runner '\.recordFinish\(' 0 0 1
row record-select '\.NextOperatorFinishRecord\(' 0 0 1
row record-dispatch-read '\.ReadOperatorFinishDispatch\(' 0 0 2
row record-receipt-write '\.AdvanceOperatorFinishRecord\(' 0 0 1
row record-atomic-write '\.CommitFinishRecord\(' 0 0 1
row v3-put '\.PutVerbRequest\(' 2 2
row v3-consume '\.ConsumeVerbRequest\b' 1 1
row card-live-read '\.OperatorCardLive\(' 1 1
row card-live-guard 'operatorCardLive\(' 3 3
row card-link '\.LinkOperatorFinishCard\(' 1 1
row card-read '\.OperatorFinishCard\(' 6 6 7
row card-select '\.NextOperatorFinishCard\(' 1 1
row finish-select '\.NextOperatorFinish\(' 1 1
row label-probe-site '"label", "list"' 2 2
row auth-prepare '\.prepare\(ctx\)' 2 2
row reusable-approval 'finishReusableApproval\(' 1 1
row poll-verb 'pollVerbRequest\(' 2 2
row recheck-verb 'authority\.RecheckVerb\(' 1 1 2
row decision-read-back 'readBackFinishDecision\(' 2 2
row live-runner 'liveRunner\(' 7 7 9
row push-reservation '\.ReserveOperatorFinishPush\(' 1 1
row read-back-turn 'readBackFinishCard\(' 1 1
row pre-dispatch-fence 'finishPreDispatchFence\(' 3 3 3
row cancel-unstarted '\.CancelUnstartedOperatorAction\(' 1 1
row verb-request-read '\.VerbRequest\(ctx' 5 5 6
row card-expiry '\.ExpireOperatorFinishCard\(' 1 1
row expiry-turn 'expireFinishCard\(' 1 1
row confirm-href-writer '\.ConfirmHref = ' 1 1
row confirm-href-template '\.Status\.ConfirmHref' 1 1
row consume-finish '\.consumeFinish\(' 1 1
row finish-turn 'finishTurn\(' 1 1
row push-turn '\.pushFinish\(' 1 1
row push-select '\.NextOperatorFinishPush\(' 1 1
row push-begin '\.BeginOperatorFinishPush\(' 1 1
row push-observe 'observeFinishPush\(' 2 2
row step-observe '\.ObserveOperatorStep\(' 4 4 4
row remote-boundary 'remoteBoundary\(' 3 3 3
row remote-ref-parse 'finishRemoteRef\(' 2 2
row runner-remote-turn '\.finishRemote\(' 1 1 1
row remote-select '\.NextOperatorFinishRemote\(' 1 1 1
row remote-advance '\.AdvanceOperatorFinishRemote\(' 1 1 1
row exact-ref-read 'readFinishRemoteRef\(' 2 2 2
row verified-card 'verifiedFinishCard\(' 2 2 3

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
if [ "$M" = M1 ]; then
  test "$prod_n" = 0 && echo M1_PRODUCTION_DIFF_EMPTY || fail=1
fi
if [ "$M" != M1 ]; then
  definitions=$(rg -c '^func \(p \*productionFinishDispatch\) ViewPR\(' "$H/cmd/ailang-worldd/episode_finish_dispatch.go")
  [ "$definitions" = 1 ] || fail=1
  echo "VIEW_PR_DEFINITIONS $definitions"
fi
[ "$fail" -eq 0 ] || { echo CALLER_CENSUS_FAILED; exit 1; }
echo CALLER_CENSUS_OK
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


````bash commit-guards.sh
#!/bin/bash
# TREE LOGDIR. Commit-time whole-repo guards: whole host/verifygate and host/broker (one go test
# call, as the directive names it) compared by TEXT fail set with $STATE/base, the broker
# subprocess-site test by name, and the semantic-share check. COMMIT_GUARDS_OK last.
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
. "$TOOLS/selectors.sh"
T=$(cd "$1" && pwd -P) || exit 2
L=$2
mkdir -p "$L" || exit 2
export AILANG_STATE_DIR=$(mktemp -d "$L/state.XXXX") AILANG_CACHE_DIR=$(mktemp -d "$L/cache.XXXX")
python3 "$TOOLS/failset.py" --control || exit 2
uptime | tee "$L/load"
if [ "${PLAN_REHEARSE:-0}" = 1 ]; then
  echo "UNINFORMATIVE UNDER SANDBOX: /bin/bash $TOOLS/commit-guards.sh $T $L"
  echo ALL_DONE
  exit 0
fi
for tag in verifygate-plain broker-plain; do
  test -f "$STATE/base/$tag.fails" &&
    grep -q FAILSET_CONTROL "$STATE/base/$tag.parser" &&
    ! grep -q 'INSTRUMENT FAILURE' "$STATE/base/$tag.parser" ||
    { echo "INSTRUMENT FAILURE missing controller baseline $tag"; exit 2; }
done
rc=0
(cd "$T" && python3 "$TOOLS/bounded.py" 1500 go test -count=1 -timeout 20m ./host/verifygate/ ./host/broker/) > "$L/guards.raw" 2>&1 || rc=$?
python3 "$TOOLS/failset.py" "$L/guards.raw" "$rc" host/verifygate host/broker > "$L/guards.fails" || { echo "INSTRUMENT FAILURE guards"; exit 2; }
cat "$STATE/base/verifygate-plain.fails" "$STATE/base/broker-plain.fails" | sort -u > "$L/base.fails"
new=$(comm -13 "$L/base.fails" <(sort -u "$L/guards.fails"))
if [ -n "$new" ]; then echo "COMMIT_GUARDS NEW FAIL SET: $new (load-sensitive list: attribute before retrying)"; exit 1; fi
src=0
isolate_go "$L" || exit 2
(cd "$T" && python3 "$TOOLS/bounded.py" 660 go test -count=1 -timeout 10m -run "^($BROKER_SUBPROCESS)\$" ./host/broker/) > "$L/subprocess.raw" 2>&1 || src=$?
[ "$src" -eq 0 ] || { echo "COMMIT_GUARDS subprocess-site test rc=$src"; exit 1; }
# semantic_share.sh reads git ls-files: it runs on the committed worktree, never on an export.
if git -C "$T" rev-parse --is-inside-work-tree > /dev/null 2>&1; then
  (cd "$T" && ./scripts/semantic_share.sh --check && ./scripts/test_semantic_share.sh) > "$L/semantic.raw" 2>&1 || { echo "COMMIT_GUARDS semantic_share failed"; exit 1; }
  echo "SEMANTIC_SHARE_OK"
else
  echo "SEMANTIC_SHARE_NOT_A_WORKTREE (export rehearsal; the commit run measures it)"
fi
echo "COMMIT_GUARDS_OK"
echo ALL_DONE
````


````bash named-mutants.sh
#!/bin/bash
# TREE LOGDIR M1|M2|M3 [IDFILE]. Runs every named mutant of milestone <= M on a private copy of TREE.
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
  M3) export MUTANT_STAGE_SELECTION="M1 M2 M3";;
  *) exit 2;;
esac
export MUTANT_TARGET_MILESTONE="$M"
mkdir -p "$LOG" || exit 2
[ ! -e "$LOG/ledger" ] || { echo "INSTRUMENT FAILURE: choose a fresh log directory"; exit 2; }
W=$(mktemp -d "$LOG/tree.XXXXXX") || exit 2
cp -R "$T/." "$W/" || exit 2
NO_ALL_DONE=1 python3 "$TOOLS/mutate.py" "$W" "$TOOLS/mutants.json" "$IDS" "$LOG"
rc=$?
(cd "$T" && find . -type f ! -path './.git/*' | sort | xargs shasum -a 256) > "$LOG/tree.sha" || exit 2
(cd "$W" && find . -type f ! -path './.git/*' | sort | xargs shasum -a 256) > "$LOG/copy.sha" || exit 2
cmp -s "$LOG/tree.sha" "$LOG/copy.sha" \
  && echo "MUTANT_TREE_RESTORED" || { echo "INSTRUMENT FAILURE: mutant tree not restored"; rc=2; }
rm -rf "$W"
echo ALL_DONE
exit $rc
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
        failed = re.match(r"^--- FAIL: ([^/\s]+) \(", line)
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
    return "KILLED" if want in text and expect in text else "WRONG-ROW"

def control():
    k = classify("--- FAIL: TestX/a (0.00s)\nFAIL\n", 1, "TestX", "a")
    s = classify("ok\n", 0, "TestX", "a")
    w = classify("--- FAIL: TestX/b (0.00s)\nFAIL\n", 1, "TestX", "a")
    e = classify("x.go:1: C-02: other\n--- FAIL: TestX (0.00s)\nFAIL\n", 1, "TestX", "", "C-01:")
    c = classify("# compile failed\nFAIL pkg [build failed]\n", 1, "TestX", "a")
    if (k, s, w, e, c) != ("KILLED", "SURVIVED", "WRONG-ROW", "WRONG-ROW", "INSTRUMENT-FAILURE"):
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
    env["TMPDIR"] = tempfile.mkdtemp(dir=state, prefix="mtmp.")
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
        if m["milestone"] not in selected or stage > m.get("through", "M3"):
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


````json mutants.json
[
 {
  "id": "jr1-lock-released-early",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_remote.go",
  "old": "defer lock.Close()",
  "new": "lock.Close()",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "pr/label-lost-reply",
  "expect": "lost label reply dispatched once:",
  "outside": true
 },
 {
  "id": "jr1-prefence-dropped",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_remote.go",
  "old": "if err := finishPreDispatchFence(ctx, c, src, ro, row, m, card, r); err != nil {\n\t\treturn err\n\t}",
  "new": "",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "pr/f6-detached",
  "expect": "PR refusal f6-detached",
  "outside": true
 },
 {
  "id": "jr1-repo-scope-dropped",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_remote.go",
  "old": "scope.Repository != auth.Repo || ",
  "new": "",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "pr/repository-scope",
  "expect": "PR refusal repository-scope",
  "outside": true
 },
 {
  "id": "jr1-titlesha-dropped",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_remote.go",
  "old": " ||\n\t\tscope.TitleSHA256 != finishSHA([]byte(r.Title)) || scope.BodySHA256 != finishSHA([]byte(r.Body))",
  "new": "",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "pr/title-digest",
  "expect": "PR refusal title-digest",
  "outside": true
 },
 {
  "id": "jr1-owner-dropped-step",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_remote.go",
  "old": "s.Owner != key.Owner",
  "new": "false",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "pr/foreign-step-owner",
  "expect": "PR refusal foreign-step-owner",
  "outside": true
 },
 {
  "id": "jr1-liverunner-dropped-in-write",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_remote.go",
  "old": "\t\t\tif err := liveRunner(writeCtx, db, h); err != nil {\n\t\t\t\treturn err\n\t\t\t}\n",
  "new": "",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "pr/stale-writer",
  "expect": "PR refusal stale-writer",
  "outside": true
 },
 {
  "id": "jr1-pr-receipt-state-dropped",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_remote.go",
  "old": "State: pr.State, ",
  "new": "",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "pr/lost-reply",
  "expect": "observed PR receipt:",
  "outside": true
 },
 {
  "id": "jr1-dispatch-cwd-home",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_remote.go",
  "old": "seam.CreatePR(ctx, wt, auth.Repo",
  "new": "seam.CreatePR(ctx, auth.Home, auth.Repo",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "pr/lost-reply",
  "expect": "PR lock or cwd witness:",
  "outside": true
 },
 {
  "id": "jr1-draft-hardcoded-true",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_remote.go",
  "old": "r.Title, body.Name(), scope.Draft)",
  "new": "r.Title, body.Name(), true)",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishReadyRoute",
  "subtest": "pr/ready",
  "expect": "ready PR dispatch:",
  "outside": true
 },
 {
  "id": "jr1-runoutput-nilenv-unscrubbed",
  "milestone": "M1",
  "path": "host/checkrun/checkrun.go",
  "old": "\tif env == nil {\n\t\tenv = os.Environ()\n\t}\n\treturn run(ctx, argv, dir, timeout, checkEnv(env, nil, nil), limit)",
  "new": "\tif env == nil {\n\t\tenv = os.Environ()\n\t\treturn run(ctx, argv, dir, timeout, env, limit)\n\t}\n\treturn run(ctx, argv, dir, timeout, checkEnv(env, nil, nil), limit)",
  "package": "host/checkrun",
  "test": "TestCheckrunCompleteOutputScrubsInheritedEnv",
  "subtest": "",
  "expect": "nil-env child scrub:",
  "outside": false
 },
 {
  "id": "jr1-href-suffix-only2",
  "milestone": "M1",
  "path": "host/store/operator_finish_remote.go",
  "old": "!strings.EqualFold(p.URL, want)",
  "new": "!strings.HasSuffix(p.URL, want[strings.LastIndex(want, \"/pull/\"):])",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "pr/existing/foreign-status-link",
  "expect": "finish-status accepted foreign PR URL",
  "outside": true,
  "through": "M1"
 },
 {
  "id": "jr1-href-suffix-only3-daemon",
  "milestone": "M1",
  "path": "host/store/operator_finish_remote.go",
  "old": "!strings.EqualFold(p.URL, want)",
  "new": "!strings.HasSuffix(p.URL, want[strings.LastIndex(want, \"/pull/\"):])",
  "package": "host/daemon",
  "test": "TestOperatorFinishCardRejectsForeignPRLink",
  "subtest": "",
  "expect": "foreign PR link was served",
  "outside": true,
  "through": "M1"
 },
 {
  "id": "s11b-pr-label-removed",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_remote.go",
  "old": "!scope.CreateLabel || label.Phase == \"observed\"",
  "new": "!scope.CreateLabel",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "pr/label-removed",
  "expect": "PR refusal label-removed",
  "outside": true
 },
 {
  "id": "s11b-pr-label-resume",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_remote.go",
  "old": "if label.Version == 2 && label.Phase == \"reserved\" {",
  "new": "if label.Version == -1 && label.Phase == \"reserved\" {",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "pr/label-unproven",
  "expect": "PR refusal label-unproven",
  "outside": true
 },
 {
  "id": "s11b-pr-second-create",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_remote.go",
  "old": "if prStep.Version == 2 {\n\t\tif !found {",
  "new": "if prStep.Version == 2 {\n\t\tif !found {\n\t\t\t_, _ = seam.CreatePR(ctx, wt, auth.Repo, scope.Base, scope.Head, r.Title, \"/dev/null\", scope.Draft)",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "pr/lost-empty-after-expiry",
  "expect": "PR refusal lost-empty-after-expiry",
  "outside": true
 },
 {
  "id": "s11c-env-must-live",
  "milestone": "M1",
  "path": "host/checkrun/checkrun.go",
  "old": "func RunOutput(",
  "new": "// Named mutation comment control.\nfunc RunOutput(",
  "package": "host/checkrun",
  "test": "TestCheckrunCompleteOutputScrubsInheritedEnv",
  "subtest": "",
  "expect": "",
  "outside": false,
  "kind": "live"
 },
 {
  "id": "s11c-lock-must-live",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_remote.go",
  "old": "// episode lock covers all reconciliation, admission and GitHub writes.",
  "new": "// episode lock covers admission, reconciliation and all GitHub writes.",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "pr/label-lost-reply",
  "expect": "",
  "outside": true,
  "kind": "live"
 },
 {
  "id": "s11c-url-exact-case",
  "milestone": "M2",
  "path": "host/store/operator_finish_remote.go",
  "old": "!strings.EqualFold(parts[1], repo)",
  "new": "(!strings.EqualFold(parts[1], repo) || parts[1] != repo)",
  "package": "cmd/ailang-worldd",
  "test": "TestFinishProductionGHIdentity",
  "subtest": "canonical-case",
  "expect": "PR identity canonical-case",
  "outside": false
 },
 {
  "id": "s11c-url-foreign-repo",
  "milestone": "M2",
  "path": "host/store/operator_finish_remote.go",
  "old": "!strings.EqualFold(parts[1], repo)",
  "new": "(false && !strings.EqualFold(parts[1], repo))",
  "package": "cmd/ailang-worldd",
  "test": "TestFinishProductionGHIdentity",
  "subtest": "foreign-url",
  "expect": "PR identity foreign-url",
  "outside": false
 },
 {
  "id": "s11c-url-foreign-host",
  "milestone": "M2",
  "path": "host/store/operator_finish_remote.go",
  "old": "^https://github\\.com/([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)/pull/([1-9][0-9]*)$",
  "new": "^https://[^/]+/([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)/pull/([1-9][0-9]*)$",
  "package": "cmd/ailang-worldd",
  "test": "TestFinishProductionGHIdentity",
  "subtest": "foreign-host",
  "expect": "PR identity foreign-host",
  "outside": false
 },
 {
  "id": "s11c-url-case-host",
  "milestone": "M2",
  "path": "host/store/operator_finish_remote.go",
  "old": "^https://github\\.com/([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)/pull/([1-9][0-9]*)$",
  "new": "^https://[Gg][Ii][Tt][Hh][Uu][Bb]\\.com/([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)/pull/([1-9][0-9]*)$",
  "package": "cmd/ailang-worldd",
  "test": "TestFinishProductionGHIdentity",
  "subtest": "wrong-case-host",
  "expect": "PR identity wrong-case-host",
  "outside": false
 },
 {
  "id": "s11c-url-http",
  "milestone": "M2",
  "path": "host/store/operator_finish_remote.go",
  "old": "^https://github\\.com/([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)/pull/([1-9][0-9]*)$",
  "new": "^https?://github\\.com/([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)/pull/([1-9][0-9]*)$",
  "package": "cmd/ailang-worldd",
  "test": "TestFinishProductionGHIdentity",
  "subtest": "http-url",
  "expect": "PR identity http-url",
  "outside": false
 },
 {
  "id": "s11c-url-suffix",
  "milestone": "M2",
  "path": "host/store/operator_finish_remote.go",
  "old": "^https://github\\.com/([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)/pull/([1-9][0-9]*)$",
  "new": "^https://github\\.com/([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)(?:/extra)?/pull/([1-9][0-9]*)$",
  "package": "cmd/ailang-worldd",
  "test": "TestFinishProductionGHIdentity",
  "subtest": "suffix-url",
  "expect": "PR identity suffix-url",
  "outside": false
 },
 {
  "id": "s11c-url-path-case",
  "milestone": "M2",
  "path": "host/store/operator_finish_remote.go",
  "old": "^https://github\\.com/([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)/pull/([1-9][0-9]*)$",
  "new": "^https://github\\.com/([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)/[pP]ull/([1-9][0-9]*)$",
  "package": "cmd/ailang-worldd",
  "test": "TestFinishProductionGHIdentity",
  "subtest": "wrong-path-case",
  "expect": "PR identity wrong-path-case",
  "outside": false
 },
 {
  "id": "s11c-url-leading-zero",
  "milestone": "M2",
  "path": "host/store/operator_finish_remote.go",
  "old": "^https://github\\.com/([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)/pull/([1-9][0-9]*)$",
  "new": "^https://github\\.com/([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)/pull/([0-9]+)$",
  "package": "cmd/ailang-worldd",
  "test": "TestFinishProductionGHIdentity",
  "subtest": "leading-zero",
  "expect": "PR identity leading-zero",
  "outside": false
 },
 {
  "id": "s11c-url-overflow",
  "milestone": "M2",
  "path": "host/store/operator_finish_remote.go",
  "old": "if err != nil {\n\t\treturn 0\n\t}",
  "new": "if err != nil {\n\t\treturn 7\n\t}",
  "package": "cmd/ailang-worldd",
  "test": "TestFinishProductionGHIdentity",
  "subtest": "overflow-url",
  "expect": "PR identity overflow-url",
  "outside": false
 },
 {
  "id": "s11c-url-number",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/episode_finish_dispatch.go",
  "old": "store.OperatorFinishPRNumber(pr.URL, repo) != pr.Number",
  "new": "store.OperatorFinishPRNumber(pr.URL, repo) == 0",
  "package": "cmd/ailang-worldd",
  "test": "TestFinishProductionGHIdentity",
  "subtest": "wrong-number",
  "expect": "PR identity wrong-number",
  "outside": false
 },
 {
  "id": "s11c-url-create-validation",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/episode_finish_dispatch.go",
  "old": "if number == 0 {",
  "new": "if number == -1 {",
  "package": "cmd/ailang-worldd",
  "test": "TestFinishProductionGHIdentity",
  "subtest": "create/foreign-repo",
  "expect": "create URL foreign-repo",
  "outside": false
 },
 {
  "id": "s11c-href-cmd",
  "milestone": "M2",
  "path": "host/store/operator_finish_remote.go",
  "old": "OperatorFinishPRNumber(p.URL, repo) != p.Number",
  "new": "(OperatorFinishPRNumber(p.URL, repo) != p.Number && !strings.HasSuffix(p.URL, \"/pull/\"+strconv.Itoa(p.Number)))",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "pr/existing/foreign-status-link",
  "expect": "finish-status accepted foreign PR URL",
  "outside": true
 },
 {
  "id": "s11c-href-daemon",
  "milestone": "M2",
  "path": "host/store/operator_finish_remote.go",
  "old": "OperatorFinishPRNumber(p.URL, repo) != p.Number",
  "new": "(OperatorFinishPRNumber(p.URL, repo) != p.Number && !strings.HasSuffix(p.URL, \"/pull/\"+strconv.Itoa(p.Number)))",
  "package": "host/daemon",
  "test": "TestOperatorFinishCardRejectsForeignPRLink",
  "subtest": "",
  "expect": "foreign PR link was served",
  "outside": true
 },
 {
  "id": "s11c-expiry-stays-pending",
  "milestone": "M2",
  "path": "host/store/operator_finish_remote.go",
  "old": "case j.PR.ID == \"\" && expiresAt > 0 && now >= expiresAt:",
  "new": "case j.PR.ID == \"\" && expiresAt > 0 && now > expiresAt:",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "pr/expired-after-label",
  "expect": "PR status:",
  "outside": true
 },
 {
  "id": "s11c-expiry-after-issued",
  "milestone": "M2",
  "path": "host/store/operator_finish_remote.go",
  "old": "case j.PRPending:",
  "new": "case j.PRPending && now < expiresAt:",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "pr/lost-reply",
  "expect": "PR status:",
  "outside": true
 },
 {
  "id": "s11c-closed-status",
  "milestone": "M2",
  "path": "host/store/operator_finish_remote.go",
  "old": "line += \" (closed)\"",
  "new": "line += \" (open)\"",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "pr/existing-closed",
  "expect": "PR status:",
  "outside": true
 },
 {
  "id": "s11c-merged-status",
  "milestone": "M2",
  "path": "host/store/operator_finish_remote.go",
  "old": "line += \" (merged)\"",
  "new": "line += \" (closed)\"",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "pr/existing-merged",
  "expect": "PR status:",
  "outside": true
 },
 {
  "id": "s11c-url-must-live",
  "milestone": "M2",
  "path": "host/store/operator_finish_remote.go",
  "old": "// GitHub to return a different case for the owner and repository.",
  "new": "// GitHub to return owner and repository casing from its own record.",
  "package": "cmd/ailang-worldd",
  "test": "TestFinishProductionGHIdentity",
  "subtest": "canonical-case",
  "expect": "",
  "outside": false,
  "kind": "live"
 },
 {
  "id": "s11c-record-no-runner",
  "milestone": "M3",
  "path": "cmd/ailang-worldd/operator_finish_push.go",
  "old": "return e.recordFinish(ctx, c, h, src)",
  "new": "return store.ErrOperatorMissing",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "pr/record-observed",
  "expect": "the proof must be durable before POST",
  "outside": true
 },
 {
  "id": "s11c-record-adopted-after-expiry",
  "milestone": "M3",
  "path": "host/store/operator_finish_record.go",
  "old": "AND (p.version=3 OR (p.version=2 AND json_extract(v.receipt,'$.expiresAt')>?))",
  "new": "AND (p.version=3 OR (p.version=2 AND (json_extract(v.receipt,'$.expiresAt')>? OR 1=1)))",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "pr/record-observed/never-dispatched-after-expiry",
  "expect": "record refusal changed evidence",
  "outside": true
 },
 {
  "id": "s11c-record-start-after-expiry",
  "milestone": "M3",
  "path": "host/store/operator_finish_record.go",
  "old": " || j.PRStartedAt >= card.ExpiresAt",
  "new": "",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "pr/record-observed/dispatch-started-after-expiry",
  "expect": "record refusal changed evidence",
  "outside": true
 },
 {
  "id": "s11c-record-proof-binding",
  "milestone": "M3",
  "path": "host/daemon/episode_finish.go",
  "old": " || p.Evidence != evidence",
  "new": "",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "pr/record-observed/foreign-proof-binding",
  "expect": "forged record changed evidence",
  "outside": true
 },
 {
  "id": "s11c-record-pr-binding",
  "milestone": "M3",
  "path": "host/daemon/episode_finish_record.go",
  "old": "record.PR != (FinishPR{URL: pr.URL, Number: pr.Number, Draft: pr.Draft})",
  "new": "false && record.PR != (FinishPR{URL: pr.URL, Number: pr.Number, Draft: pr.Draft})",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "pr/record-observed/foreign-pr",
  "expect": "forged record changed evidence",
  "outside": true
 },
 {
  "id": "s11c-record-scope-binding",
  "milestone": "M3",
  "path": "host/daemon/episode_finish_record.go",
  "old": " || record.Scope != actual.Scope",
  "new": "",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "pr/record-observed/foreign-scope",
  "expect": "forged record changed evidence",
  "outside": true
 },
 {
  "id": "s11c-record-written-twice",
  "milestone": "M3",
  "path": "cmd/ailang-worldd/operator_finish_record.go",
  "old": "if ref == \"\" {",
  "new": "if ref == \"\" || ref != \"\" {",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "pr/record-observed/lost-reply-once",
  "expect": "read-back repeated the record",
  "outside": true
 },
 {
  "id": "s11c-record-no-credential-observation",
  "milestone": "M3",
  "path": "cmd/ailang-worldd/operator_finish_record.go",
  "old": "return write(receipt, step.Receipt)",
  "new": "return nil",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "pr/record-observed/lost-reply-once",
  "expect": "record receipt was not observed",
  "outside": true
 },
 {
  "id": "s11c-record-world-scope-clock",
  "milestone": "M3",
  "path": "host/daemon/episode_finish.go",
  "old": "scopeClock = func() int64 { return evidence.StartedAt }",
  "new": "scopeClock = d.approveNow",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "pr/record-observed/lost-reply-once",
  "expect": "record POST did not commit before the lost reply",
  "outside": true
 },
 {
  "id": "s11c-record-status",
  "milestone": "M3",
  "path": "host/store/operator_finish_remote.go",
  "old": "line += \"; finish recorded\"",
  "new": "line += \"; finish record pending\"",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "pr/record-observed",
  "expect": "PR status:",
  "outside": true
 },
 {
  "id": "s11c-heads-repair-clobbers",
  "milestone": "M3",
  "path": "host/store/episode_finish_record.go",
  "old": "if actual != previous {",
  "new": "if actual != previous && !repair {",
  "package": "host/store",
  "test": "TestCommitFinishRecord",
  "subtest": "old-with-newer-head",
  "expect": "conflict wrote heads",
  "outside": false
 },
 {
  "id": "s11c-heads-foreign-used",
  "milestone": "M3",
  "path": "host/store/episode_finish_record.go",
  "old": "if actual != expect {",
  "new": "if actual != expect && repair {",
  "package": "host/store",
  "test": "TestCommitFinishRecord",
  "subtest": "foreign-used",
  "expect": "conflict wrote heads",
  "outside": false
 },
 {
  "id": "s11c-heads-no-repair",
  "milestone": "M3",
  "path": "host/store/episode_finish_record.go",
  "old": "if repair && actual == obj.Hash {",
  "new": "if repair && actual == obj.Hash && false {",
  "package": "host/store",
  "test": "TestCommitFinishRecord",
  "subtest": "fresh",
  "expect": "exact record must be idempotent",
  "outside": false
 },
 {
  "id": "s11c-heads-only-episode",
  "milestone": "M3",
  "path": "host/store/episode_finish_record.go",
  "old": "AND NOT ?",
  "new": "AND ?",
  "package": "host/store",
  "test": "TestCommitFinishRecord",
  "subtest": "fresh",
  "expect": "record was not committed",
  "outside": false
 },
 {
  "id": "s11c-heads-no-object",
  "milestone": "M3",
  "path": "host/store/episode_finish_record.go",
  "old": "if err := putObjectTx(ctx, tx, obj); err != nil {",
  "new": "if err := error(nil); err != nil {",
  "package": "host/store",
  "test": "TestCommitFinishRecord",
  "subtest": "fresh",
  "expect": "record was not committed",
  "outside": false
 },
 {
  "id": "s11c-heads-must-live",
  "milestone": "M3",
  "path": "host/store/episode_finish_record.go",
  "old": "// Repair can advance only the episode head named by the old used-head record.",
  "new": "// Repair advances the episode head named by the old used-head record.",
  "package": "host/store",
  "test": "TestCommitFinishRecord",
  "subtest": "used-only",
  "expect": "",
  "outside": false,
  "kind": "live"
 },
 {
  "id": "s11c-heads-no-rollback",
  "milestone": "M3",
  "path": "host/store/episode_finish_record.go",
  "old": "\tif err := putObjectTx(ctx, tx, obj); err != nil {\n\t\treturn fmt.Errorf(\"store: %s: %w\", op, err)\n\t}\n",
  "new": "",
  "package": "host/store",
  "test": "TestCommitFinishRecord",
  "subtest": "rollback",
  "expect": "failed used-head write",
  "outside": false,
  "edits": [
   {
    "path": "host/store/episode_finish_record.go",
    "old": "\tif err := putObjectTx(ctx, tx, obj); err != nil {\n\t\treturn fmt.Errorf(\"store: %s: %w\", op, err)\n\t}\n",
    "new": ""
   },
   {
    "path": "host/store/episode_finish_record.go",
    "old": "\ttx, err := s.beginDurable(ctx, op)",
    "new": "\tif err := s.PutObject(ctx, obj); err != nil {\n\t\treturn fmt.Errorf(\"store: %s: %w\", op, err)\n\t}\n\ttx, err := s.beginDurable(ctx, op)"
   }
  ]
 }
]
````


````text changed-M1
cmd/ailang-worldd/operator_finish_push_test.go
cmd/ailang-worldd/operator_finish_readback_test.go
cmd/ailang-worldd/operator_finish_remote_test.go
cmd/ailang-worldd/operator_finish_route_test.go
host/checkrun/checkrun_test.go
host/daemon/surface_operator_card_test.go
````


````text changed-M2
cmd/ailang-worldd/episode_finish_dispatch.go
cmd/ailang-worldd/episode_finish_dispatch_test.go
cmd/ailang-worldd/operator_finish_push_test.go
cmd/ailang-worldd/operator_finish_readback_test.go
cmd/ailang-worldd/operator_finish_remote_test.go
cmd/ailang-worldd/operator_finish_route_test.go
cmd/ailang-worldd/operator_finish_runner.go
docs/QUICKSTART.md
host/checkrun/checkrun_test.go
host/daemon/surface_operator_card_test.go
host/daemon/surface_operator_read.go
host/store/operator_finish_remote.go
````


````text changed-M3
cmd/ailang-worldd/episode_finish_dispatch.go
cmd/ailang-worldd/episode_finish_dispatch_test.go
cmd/ailang-worldd/episode_finish_operator.go
cmd/ailang-worldd/operator_finish_push.go
cmd/ailang-worldd/operator_finish_push_test.go
cmd/ailang-worldd/operator_finish_readback_test.go
cmd/ailang-worldd/operator_finish_record.go
cmd/ailang-worldd/operator_finish_record_test.go
cmd/ailang-worldd/operator_finish_remote_test.go
cmd/ailang-worldd/operator_finish_route_test.go
cmd/ailang-worldd/operator_finish_runner.go
docs/QUICKSTART.md
host/checkrun/checkrun_test.go
host/daemon/episode_finish.go
host/daemon/episode_finish_record.go
host/daemon/surface_operator_card_test.go
host/daemon/surface_operator_read.go
host/store/deadline_guard_test.go
host/store/episode_finish_record.go
host/store/episode_finish_record_test.go
host/store/operator_finish.go
host/store/operator_finish_record.go
host/store/operator_finish_remote.go
host/store/store.go
````


````text named-mutant-ids.txt
jr1-lock-released-early
jr1-prefence-dropped
jr1-repo-scope-dropped
jr1-titlesha-dropped
jr1-owner-dropped-step
jr1-liverunner-dropped-in-write
jr1-pr-receipt-state-dropped
jr1-dispatch-cwd-home
jr1-draft-hardcoded-true
jr1-runoutput-nilenv-unscrubbed
jr1-href-suffix-only2
jr1-href-suffix-only3-daemon
s11b-pr-label-removed
s11b-pr-label-resume
s11b-pr-second-create
s11c-env-must-live
s11c-lock-must-live
s11c-url-exact-case
s11c-url-foreign-repo
s11c-url-foreign-host
s11c-url-case-host
s11c-url-http
s11c-url-suffix
s11c-url-path-case
s11c-url-leading-zero
s11c-url-overflow
s11c-url-number
s11c-url-create-validation
s11c-href-cmd
s11c-href-daemon
s11c-expiry-stays-pending
s11c-expiry-after-issued
s11c-closed-status
s11c-merged-status
s11c-url-must-live
s11c-record-no-runner
s11c-record-adopted-after-expiry
s11c-record-start-after-expiry
s11c-record-proof-binding
s11c-record-pr-binding
s11c-record-scope-binding
s11c-record-written-twice
s11c-record-no-credential-observation
s11c-record-world-scope-clock
s11c-record-status
s11c-heads-repair-clobbers
s11c-heads-foreign-used
s11c-heads-no-repair
s11c-heads-only-episode
s11c-heads-no-object
s11c-heads-must-live
s11c-heads-no-rollback
````



## 7. Executor and snapshot contract

The executor is `codex:gpt-6.2-sol`. From the sprint worktree extract `bash apply` with awk and invoke it under `/bin/bash`. It verifies the exact HEAD and a clean product tree, extracts each named tool and diff fence, and applies each incremental patch only with `/usr/bin/patch -p1 -E`. It runs sandbox-safe fast acceptance and writes the cumulative snapshot. The controller owns every Git commit. The plan and manifest are excluded from snapshots.

| Snapshot | STATUS entries | DELETED | MANIFEST entries |
|---|---:|---:|---:|
| M1 | 6 | 0 | 6 |
| M2 | 12 | 0 | 12 |
| M3 | 24 | 0 | 24 |

Round 2 executes the exact apply fence in rehearsal mode on a fresh export under `$S/rt-apply-r2`. The controller executes each `commit-M<k>` fence outside. The last milestone runs `commit-guards.sh` including whole guard packages by fail set. These fences do not run whole cmd or daemon.


````text apply-rehearsal
APPLY_OK M1
ACCEPT_OK M1 fast
SNAPSHOT_FILES M1 status=6 deleted=0 manifest=6
SNAPSHOT_OK M1
ROUNDTRIP_DIFF_OK M1 cmd
ROUNDTRIP_DIFF_OK M1 host
ROUNDTRIP_DIFF_OK M1 docs
ROUNDTRIP_ABSENT M1 app
ROUNDTRIP_DIFF_OK M1 unfiltered
APPLY_OK M2
ACCEPT_OK M2 fast
SNAPSHOT_FILES M2 status=12 deleted=0 manifest=12
SNAPSHOT_OK M2
ROUNDTRIP_DIFF_OK M2 cmd
ROUNDTRIP_DIFF_OK M2 host
ROUNDTRIP_DIFF_OK M2 docs
ROUNDTRIP_ABSENT M2 app
ROUNDTRIP_DIFF_OK M2 unfiltered
APPLY_OK M3
ACCEPT_OK M3 fast
SNAPSHOT_FILES M3 status=24 deleted=0 manifest=24
SNAPSHOT_OK M3
ROUNDTRIP_DIFF_OK M3 cmd
ROUNDTRIP_DIFF_OK M3 host
ROUNDTRIP_DIFF_OK M3 docs
ROUNDTRIP_ABSENT M3 app
ROUNDTRIP_DIFF_OK M3 unfiltered
FINAL_APPLY_RC 0
INDEPENDENT_ROUNDTRIP $S/rt-r2/independent-roundtrip/export
INDEPENDENT_DIFF_R M1 rc=0
INDEPENDENT_DIFF_R M2 rc=0
INDEPENDENT_DIFF_R M3 rc=0
````


````bash commit-M1
set -euo pipefail
S="$HOME/.ailang/state/world-iter459/plan-scratch"
. "$S/env.sh"
. "$S/selectors.sh"
L=$(mktemp -d "$S/commit-M1.XXXXXX")
isolate_go "$L"
/bin/bash "$S/accept.sh" "$PWD" M1 outside
/bin/bash "$S/accept.sh" "$PWD" M1 outside-1777
if [ "${PLAN_LAST_MILESTONE:-M3}" = M1 ]; then
  /bin/bash "$S/commit-guards.sh" "$PWD" "$L/guards"
else
  isolate_go "$L"
  python3 "$S/bounded.py" 660 go test -count=1 -timeout 10m -run "^($BROKER_SUBPROCESS)\$" ./host/broker/
fi
````


````bash commit-M2
set -euo pipefail
S="$HOME/.ailang/state/world-iter459/plan-scratch"
. "$S/env.sh"
. "$S/selectors.sh"
L=$(mktemp -d "$S/commit-M2.XXXXXX")
isolate_go "$L"
/bin/bash "$S/accept.sh" "$PWD" M2 outside
/bin/bash "$S/accept.sh" "$PWD" M2 outside-1777
if [ "${PLAN_LAST_MILESTONE:-M3}" = M2 ]; then
  /bin/bash "$S/commit-guards.sh" "$PWD" "$L/guards"
else
  isolate_go "$L"
  python3 "$S/bounded.py" 660 go test -count=1 -timeout 10m -run "^($BROKER_SUBPROCESS)\$" ./host/broker/
fi
````


````bash commit-M3
set -euo pipefail
S="$HOME/.ailang/state/world-iter459/plan-scratch"
. "$S/env.sh"
. "$S/selectors.sh"
L=$(mktemp -d "$S/commit-M3.XXXXXX")
isolate_go "$L"
/bin/bash "$S/accept.sh" "$PWD" M3 outside
/bin/bash "$S/accept.sh" "$PWD" M3 outside-1777
if [ "${PLAN_LAST_MILESTONE:-M3}" = M3 ]; then
  /bin/bash "$S/commit-guards.sh" "$PWD" "$L/guards"
else
  isolate_go "$L"
  python3 "$S/bounded.py" 660 go test -count=1 -timeout 10m -run "^($BROKER_SUBPROCESS)\$" ./host/broker/
fi
````


````bash apply
(
set -euo pipefail
export GIT_OPTIONAL_LOCKS=0
B=63c88ded5b01ab5830d3e7728d46639e9cafe60e
WT=/Users/voightkampff/dev/sunholo-data/.wt-world-iter459-row243-v4s11c
STATE="$HOME/.ailang/state/world-iter459"
S="$STATE/plan-scratch"
PLAN="$WT/design_docs/planned/w-world-address-bar-verbs-v4s11c-sprint-plan.md"
MODE=${PLAN_APPLY_MODE:-executor}
LAST=${PLAN_LAST_MILESTONE:-M3}
case "$LAST" in M1|M2|M3) ;; *) exit 2;; esac
test "$(git -C "$WT" rev-parse HEAD)" = "$B"
test -z "$(git -C "$WT" status --porcelain -- cmd host docs app)"
case "$MODE" in
  rehearsal)
    R="$S/rt-apply-r2"
    mkdir "$R"
    T="$R/export"
    TOOLS="$R/tools"
    mkdir "$T" "$TOOLS"
    git -C "$WT" archive "$B" | tar -x -C "$T"
    export REHEARSAL_ROOT="$R"
    SNAPROOT="$R/snap"
    ;;
  executor)
    T="$WT"
    TOOLS=$(mktemp -d "$STATE/exec-tools.XXXXXX")
    SNAPROOT="$STATE/snap"
    ;;
  *) exit 2;;
esac
fence() {
  awk -v label="$1" '$0 == "````" label {p=1; next} p && $0 == "````" {exit} p' "$PLAN" > "$2"
  test -s "$2"
}
for name in accept.sh gates.sh snapshot.sh env.sh selectors.sh callers.sh outside.sh commit-guards.sh named-mutants.sh numstat.sh; do
  fence "bash $name" "$TOOLS/$name"
done
for name in bounded.py failset.py mutate.py mkpatch.py; do
  fence "python $name" "$TOOLS/$name"
done
fence 'json mutants.json' "$TOOLS/mutants.json"
for name in changed-M1 changed-M2 changed-M3 named-mutant-ids.txt; do
  fence "text $name" "$TOOLS/$name"
done
mkdir "$TOOLS/base-tree"
git -C "$WT" archive "$B" | tar -x -C "$TOOLS/base-tree"
for M in M1 M2 M3; do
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
    for d in cmd host docs app; do
      if [ -d "$T/$d" ] || [ -d "$S/st-$M/$d" ]; then
        diff -r "$T/$d" "$S/st-$M/$d" > "$R/diff-$M-$d"
        echo "ROUNDTRIP_DIFF_OK $M $d"
      else
        echo "ROUNDTRIP_ABSENT $M $d"
      fi
    done
    diff -r "$T" "$S/st-$M" > "$R/diff-$M-unfiltered"
    echo "ROUNDTRIP_DIFF_OK $M unfiltered"
  fi
  if [ "$M" = "$LAST" ]; then break; fi
done
echo "FINAL_APPLY_RC 0"
)
````



## 8. S11d — the remainder

| Carry | Measured surface for the next sprint |
|---|---|
| M3b. Detach and revoke | Base terminal sequence `cmd/ailang-worldd/episode_finish.go:483–497` is 15 lines. The existing detach and revoke seam bodies are 5 and 13 lines at `:133–137` and `:148–160` of `episode_finish_resume.go`. Session enumeration `host/store/credentials.go:626–631` is 6 lines of public seam. The shared episode revoke loop `cmd/ailang-worldd/session.go:586–601` is 16 lines. The existing revoke-error test is 23 lines and the detach ordering test is 16 lines at `cmd/ailang-worldd/episode_finish_r2_test.go:102–124` and `:161–176`. Those existing detach and revoke source plus witness surfaces total 94 lines. This is a measured seam footprint. The new pinned target reservations, separate dispatched and observed stages, exact HEAD and each credential read-back, crash replay and mutants require their own implementation. Freeze the exact manifest worktree/admin/ref/SHA and exact credential IDs before first cleanup. Reuse the terminal seam with explicit target and read-back. A conflicting/moved HEAD blocks without changing it. Revoke only the reserved credential IDs and read their absence. A resumed credential is outside that set. Reuse the observed World record and keep its PR URL. |
| 4. Dispatched-but-unproven push status | Two producers, QUICKSTART and `push/dispatched-unproven`. The S11 wording-only comparison measured 36 changed lines. |
| 5. Expired admitted push that never dispatched | The existing selector `host/store/operator_finish_push.go:34–44` is 11 lines. The existing expiry CAS at `host/store/operator_finish_card.go:181–199` is 19 lines. The `push/expired` row supplies the behavioural fixture. Distinguish expired undispatched from uncertain dispatched and retain the commit. Review any proposed new state or transition with row 275. |
| Definitive push rejection | The existing `PushIsolated` and shared push implementation at `host/worktree/push.go:21–31` are 11 lines. The `push/race-rejected` row supplies the behavioural fixture. Add positive no-send/rejection evidence through the same boundary. |
| 6. Successor finish | The no-path refusal at `cmd/ailang-worldd/operator_finish_manifest.go:27–35` is 9 lines. Successor authorization needs an exact existing HEAD, check and commit receipt reuse and a fresh V3 card. |
| 7. Exit evidence | Second actual runner process. The present runner lock test uses a 24-line in-process witness at `cmd/ailang-worldd/operator_service_test.go:401–424`. Judge-454 N3 covers the three-line F6 title check at `operator_finish_readback.go:125–127`. Then start-to-PR Chrome with lost reply, reconnect and exact URL, then judge-456's first-bar-entry wait, `newFinishRoute` comment, decided-but-unread Chrome and `j-app-live-noconnected` equivalence. At least three paired outside readings for Chrome. |

## Appendix P. Compiled patches

Patches are incremental against the immediately previous archive state. New paths use `/dev/null`. Apply with `/usr/bin/patch -p1 -E` in milestone order. The full-tree byte comparisons are in §7.

### M1 — Judge-458 behavioural guards (test-only)

````diff M1
--- a/cmd/ailang-worldd/operator_finish_push_test.go
+++ b/cmd/ailang-worldd/operator_finish_push_test.go
@@ -34,7 +34,7 @@
 	}
 }
 
-func (p finishRechecks) push(t *testing.T, row store.OperatorActionRow, j store.OperatorFinishJournal, reason func() string) {
+func (p finishRechecks) push(t *testing.T, row store.OperatorActionRow, j store.OperatorFinishJournal, reason func() string, ready bool) {
 	t.Helper()
 	f := p.f
 	repo := f.f.r.f
@@ -95,6 +95,14 @@
 		saved := f.now
 		f.now = now
 		return func() { f.now = saved }
+	}
+	if ready {
+		defer at(card.CreatedAt + 30)()
+		if err := turn(); err != nil {
+			t.Fatalf("ready card push: %v", err)
+		}
+		p.remoteFinish(t, awaiting, card, turn, pushes, refs, reason, true)
+		return
 	}
 	setRef := func(sha string) func() {
 		presetGit(t, repo, "--git-dir="+p.bare, "update-ref", "refs/heads/"+branch, sha)
@@ -241,7 +249,7 @@
 		}
 		_ = released.Close()
 		want := "push " + fixtureFinishRemote + " " + card.SHA + ":refs/heads/" + branch + "\n"
-		if log := pushes(); strings.Count(log, "\n") != 1 || !strings.HasSuffix(log, " "+want) || strings.Contains(log, "-f") ||
+		if log := pushes(); strings.Count(log, "\n") != 1 || !strings.HasSuffix(log, " "+want) || strings.Contains(" "+log, " -f ") || strings.Contains(" "+log, " --force") ||
 			!strings.Contains(refs(), "refs/heads/"+branch+" "+card.SHA+"\n") {
 			t.Fatalf("push argv %q, remote %q", log, refs())
 		}
@@ -275,5 +283,5 @@
 		}
 	})
 	defer fresh()()
-	p.remoteFinish(t, awaiting, card, turn, pushes, refs, reason)
+	p.remoteFinish(t, awaiting, card, turn, pushes, refs, reason, false)
 }
--- a/cmd/ailang-worldd/operator_finish_readback_test.go
+++ b/cmd/ailang-worldd/operator_finish_readback_test.go
@@ -94,28 +94,7 @@
 	nothing := func() func() { return func() {} }
 	p.linkRow(t, "pending", row, func() string { return "/surface/confirm/" + card.Request }, nothing)
 
-	// The key confirms the linked card through the real daemon route (C8b live), 10 s in.
-	digest, _ := hex.DecodeString(card.Digest)
-	challenge, _ := hex.DecodeString(card.Challenge)
-	message, err := approval.VerbMessage([32]byte(digest), [32]byte(challenge), card.ExpiresAt)
-	if err != nil {
-		t.Fatal(err)
-	}
-	undo := at(card.CreatedAt + 10)
-	p.request("POST", "/surface/confirm/"+card.Request, map[string]any{"v": 1, "digest": card.Digest, "sshsig": string(p.signVerb(message))}, nil)
-	undo()
-	v3, ok, err := f.db.VerbRequest(ctx, card.Request)
-	if err != nil || !ok || v3.Outcome != store.VerbOutcomeApproved || v3.ApprovedBy != awaiting.ApprovedBy {
-		t.Fatalf("the daemon did not approve the linked card: %+v %v %v", v3, ok, err)
-	}
-	var decision struct{ Payload []byte }
-	p.request("GET", "/v1/objects/"+v3.DecisionRef+"?payload=true", nil, &decision)
-	var decided struct{ RequestRef string }
-	if err := json.Unmarshal(decision.Payload, &decided); err != nil || decided.RequestRef == "" {
-		t.Fatalf("decision object: %v", err)
-	}
-	// judge-454 N4: the runner may read exactly these two world objects, by GET only.
-	*p.objects = []string{"/v1/objects/" + v3.DecisionRef, "/v1/objects/" + decided.RequestRef}
+	v3, requestRef := p.confirmFinishCard(t, awaiting, card)
 	t.Run("readback/objects-narrow", func(t *testing.T) {
 		for _, c := range []struct {
 			method, path string
@@ -195,7 +174,7 @@
 		p.exec(t, "UPDATE approvers SET revoked_at=? WHERE name='finish-operator-fixture'", card.CreatedAt+15)
 		return func() { p.exec(t, "UPDATE approvers SET revoked_at=NULL WHERE name='finish-operator-fixture'") }
 	})
-	refuse("decision-not-approval", errOperatorFinishApproval, "not a finish approval decision", v3sql("decision_ref=?", decided.RequestRef))
+	refuse("decision-not-approval", errOperatorFinishApproval, "not a finish approval decision", v3sql("decision_ref=?", requestRef))
 	refuse("live-owner", store.ErrOperatorRunner, "", func() func() {
 		p.exec(t, "UPDATE operator_runner_state SET owner=?", awaiting.Owner)
 		return func() { p.exec(t, "UPDATE operator_runner_state SET owner=?", f.h.Owner.Nonce) }
@@ -336,3 +315,33 @@
 	}
 	return s
 }
+
+func (p finishRechecks) confirmFinishCard(t *testing.T, awaiting store.OperatorActionRow, card store.OperatorFinishCard) (store.VerbRequestRow, string) {
+	t.Helper()
+	f := p.f
+	ctx := activationTestContext(t)
+	// The key confirms the linked card through the real daemon route (C8b live), 10 s in.
+	digest, _ := hex.DecodeString(card.Digest)
+	challenge, _ := hex.DecodeString(card.Challenge)
+	message, err := approval.VerbMessage([32]byte(digest), [32]byte(challenge), card.ExpiresAt)
+	if err != nil {
+		t.Fatal(err)
+	}
+	saved := f.now
+	f.now = card.CreatedAt + 10
+	p.request("POST", "/surface/confirm/"+card.Request, map[string]any{"v": 1, "digest": card.Digest, "sshsig": string(p.signVerb(message))}, nil)
+	f.now = saved
+	v3, ok, err := f.db.VerbRequest(ctx, card.Request)
+	if err != nil || !ok || v3.Outcome != store.VerbOutcomeApproved || v3.ApprovedBy != awaiting.ApprovedBy {
+		t.Fatalf("the daemon did not approve the linked card: %+v %v %v", v3, ok, err)
+	}
+	var decision struct{ Payload []byte }
+	p.request("GET", "/v1/objects/"+v3.DecisionRef+"?payload=true", nil, &decision)
+	var decided struct{ RequestRef string }
+	if err := json.Unmarshal(decision.Payload, &decided); err != nil || decided.RequestRef == "" {
+		t.Fatalf("decision object: %v", err)
+	}
+	// judge-454 N4: the runner may read exactly these two world objects, by GET only.
+	*p.objects = []string{"/v1/objects/" + v3.DecisionRef, "/v1/objects/" + decided.RequestRef}
+	return v3, decided.RequestRef
+}
--- a/cmd/ailang-worldd/operator_finish_remote_test.go
+++ b/cmd/ailang-worldd/operator_finish_remote_test.go
@@ -17,7 +17,7 @@
 // Continue the signed real-mux route with a pushed commit. The fake GitHub
 // persists the effect independently of what the subprocess reports.
 func (p finishRechecks) remoteFinish(t *testing.T, row store.OperatorActionRow, card store.OperatorFinishCard,
-	turn func() error, pushes, refs, reason func() string) {
+	turn func() error, pushes, refs, reason func() string, ready bool) {
 	t.Helper()
 	f := p.f
 	r, err := approval.DecodeVerb(card.Bytes)
@@ -28,6 +28,9 @@
 	if err != nil {
 		t.Fatal(err)
 	}
+	if scope.Draft == ready {
+		t.Fatalf("signed card draft=%v, ready route=%v", scope.Draft, ready)
+	}
 	const url = "https://github.com/fixture/approved/pull/19"
 	dir := filepath.Join(f.home, "github-fixture")
 	pr := map[string]any{"url": url, "number": 19, "isDraft": scope.Draft, "state": "OPEN", "id": "PR_fixture",
@@ -52,7 +55,17 @@
 	save("body", r.Body)
 	// Preserve the current terminal's CreatePR argv/stdout and ViewPR wire
 	// fields (episode_finish_dispatch.go). This child sees only fixture env.
+	child, err := os.Executable()
+	if err != nil {
+		t.Fatal(err)
+	}
+	wt := f.path()
 	script := `d=` + shellQuote(dir) + `
+check_lock() {
+  GORACE=atexit_sleep_ms=0 ` + shellQuote(child) + ` -test.run='^TestOperatorFinishPushChildLock$' -- --finish-push-lock ` +
+		shellQuote(f.c.Credentials) + " " + shellQuote(row.Episode) + ` > "$d/$1-lock" 2>&1
+}
+
 [ "$GH_PROMPT_DISABLED:$GIT_TERMINAL_PROMPT" = 1:0 ] || exit 97
 [ -z "${GH_TOKEN+x}${GH_CONFIG_DIR+x}" ] || exit 98
 case " $* " in *' -R fixture/approved '*) ;; *) exit 99;; esac
@@ -64,10 +77,13 @@
     printf 'label list\n' >> "$d/reads"
     if [ -f "$d/label" ] && [ ! -f "$d/hide-label" ]; then printf 'true\n'; else printf 'false\n'; fi ;;
   "label create")
+    check_lock label || exit 97
     printf 'label create\n' >> "$d/writes"
     : > "$d/label"
     exit 2 ;;
   "pr create")
+    check_lock pr || exit 97
+    /bin/pwd -P > "$d/pr-cwd"
     printf '%s\n' "$@" > "$d/pr-argv"
     printf 'pr create\n' >> "$d/writes"
     draft=false
@@ -117,22 +133,32 @@
 			t.Fatal(err)
 		}
 	}
-	snapshot := func() [6]string {
+	physicalWT, err := filepath.EvalSymlinks(wt)
+	if err != nil {
+		t.Fatal(err)
+	}
+	repo := f.f.r.f
+	headPath := filepath.Join(presetGit(t, repo, "-C", wt, "rev-parse", "--absolute-git-dir"), "HEAD")
+	snapshot := func() [7]string {
 		state := p.state(t)
-		return [6]string{strings.Join(state[:], "|"), p.cardRows(t), pushes(), refs(), log("writes"), reason()}
+		return [7]string{strings.Join(state[:], "|"), p.cardRows(t), pushes(), refs(), log("writes"), reason(), serviceFileHash(headPath)}
 	}
 	refuse := func(name string, want error, reads string, run func() error) {
 		t.Helper()
 		t.Run("pr/"+name, func(t *testing.T) {
 			before, readBefore := snapshot(), log("reads")
 			err := run()
-			if !errors.Is(err, want) || want != store.ErrOperatorMissing && finishRefusal(err) != want.Error() ||
+			remedy := want.Error()
+			if want == store.ErrOperatorRunner || want == store.ErrOperatorConflict {
+				remedy = "operator finish blocked; inspect action status and durable evidence"
+			}
+			if !errors.Is(err, want) || want != store.ErrOperatorMissing && finishRefusal(err) != remedy ||
 				snapshot() != before || strings.TrimPrefix(log("reads"), readBefore) != reads {
 				t.Fatalf("PR refusal %s: %v, want %v with unchanged state and reads %q", name, err, want, reads)
 			}
 		})
 	}
-	status := func(suffix, href string) {
+	status := func(t *testing.T, suffix, href string) {
 		t.Helper()
 		line := "local commit " + card.SHA + " pushed to refs/heads/" + scope.Head + "; PR confirmation " + card.Request + " verified; " + suffix
 		id := "/surface/operator-actions/" + row.ID
@@ -155,7 +181,7 @@
 			t.Fatalf("PR status: rc %d, %s %s, reason %q, href %q (QUICKSTART %q)", rc, &out, &errOut, reason(), got.PRHref, example)
 		}
 	}
-	journalStep := func(kind, phase string, version int64) {
+	journalStep := func(t *testing.T, kind, phase string, version int64) {
 		t.Helper()
 		key := store.OperatorStepKey{Action: cas, Owner: row.Owner, Kind: kind, Identity: j.Push}
 		s, err := f.db.OperatorStep(ctx, key)
@@ -163,6 +189,31 @@
 			t.Fatalf("%s step: %+v %v", kind, s, err)
 		}
 	}
+	checkPR := func(t *testing.T, draft bool) {
+		t.Helper()
+		finished, err := f.db.ReadOperatorFinishJournal(ctx, cas)
+		want := store.OperatorFinishPR{ID: "PR_fixture", URL: url, State: "OPEN", Number: 19, Draft: draft}
+		if err != nil || finished.PR != want {
+			t.Fatalf("observed PR receipt: %+v, want %+v: %v", finished.PR, want, err)
+		}
+	}
+	if ready {
+		t.Run("pr/ready", func(t *testing.T) {
+			save("label", "")
+			save("create-output", url+"\n")
+			remote := refs()
+			if err := turn(); err != nil || log("writes") != "pr create\n" ||
+				strings.Contains(log("pr-argv"), "--draft\n") || log("draft") != "false\n" {
+				t.Fatalf("ready PR dispatch: %v, argv %q, writes %q", err, log("pr-argv"), log("writes"))
+			}
+			if err := turn(); err != nil || log("writes") != "pr create\n" || refs() != remote {
+				t.Fatalf("ready PR observation: %v", err)
+			}
+			journalStep(t, "pull-request", "observed", 3)
+			checkPR(t, false)
+		})
+		return
+	}
 	clear := func(kind string) {
 		p.exec(t, "DELETE FROM operator_action_steps WHERE action_id=? AND kind=?", row.ID, kind)
 	}
@@ -174,8 +225,9 @@
 	save("visible", log("mismatch"))
 	refuse("mismatch", errOperatorFinishPRUncertain, "pr list\n", turn)
 	deleteFile("visible")
-	repo := f.f.r.f
 	ref := "refs/heads/" + scope.Head
+	presetGit(t, repo, "--git-dir="+p.bare, "cat-file", "-e", p.start.Base.SHA+"^{commit}")
+	presetGit(t, repo, "--git-dir="+p.bare, "cat-file", "-e", scope.SHA+"^{commit}")
 	presetGit(t, repo, "--git-dir="+p.bare, "update-ref", ref, p.start.Base.SHA)
 	refuse("moved-ref", errOperatorFinishPreDispatch, "pr list\nlabel list\n", turn)
 	presetGit(t, repo, "--git-dir="+p.bare, "update-ref", ref, scope.SHA)
@@ -203,19 +255,56 @@
 	freeze(noLabel)
 	refuse("label-out-of-scope", errOperatorFinishLabelUncertain, "pr list\nlabel list\n", turn)
 	freeze(card)
+
+	for _, tc := range []struct {
+		name string
+		edit func(*broker.FinishApprovalScope)
+	}{
+		{"repository-scope", func(s *broker.FinishApprovalScope) { s.Repository = "other/approved" }},
+		{"title-digest", func(s *broker.FinishApprovalScope) { s.TitleSHA256 = finishSHA([]byte("different title")) }},
+	} {
+		bad, badScope, frozen := r, scope, card
+		tc.edit(&badScope)
+		bad.Scope = broker.FormatFinishApprovalScope(badScope)
+		frozen.Bytes, err = approval.CanonicalVerb(bad)
+		if err != nil {
+			t.Fatal(err)
+		}
+		freeze(frozen)
+		refuse(tc.name, errOperatorFinishApproval, "", turn)
+		freeze(card)
+	}
+	// The real ref and OID remain identical. Only F6 requires a symbolic HEAD.
+	presetGit(t, repo, "-C", wt, "update-ref", "--no-deref", "HEAD", card.SHA)
+	refuse("f6-detached", errOperatorFinishPreDispatch, "pr list\nlabel list\n", turn)
+	presetGit(t, repo, "-C", wt, "symbolic-ref", "HEAD", ref)
+
+	p.exec(t, `INSERT INTO operator_action_steps(kind,identity,action_id,phase,version,owner,created_at)
+		VALUES('label',?,?,'reserved',1,'foreign-owner',?)`, j.Push, row.ID, f.now)
+	refuse("foreign-step-owner", store.ErrOperatorConflict, "pr list\n", turn)
+	clear("label")
 
+	stale := f.h
+	stale.Owner.Nonce = "stale-runner"
+	refuse("stale-writer", store.ErrOperatorRunner, "pr list\nlabel list\n", func() error {
+		return f.env.finishRemote(ctx, f.c, stale, f.src)
+	})
+
 	t.Run("pr/label-lost-reply", func(t *testing.T) {
 		if err := turn(); !errors.Is(err, errOperatorFinishLabelUncertain) || log("writes") != "label create\n" {
 			t.Fatalf("lost label reply dispatched once: %v %q", err, log("writes"))
 		}
-		journalStep("label", "reserved", 2)
+		if log("label-lock") != "PASS\n" {
+			t.Fatalf("label lock witness: %s", log("label-lock"))
+		}
+		journalStep(t, "label", "reserved", 2)
 		save("hide-label", "")
 		refuse("label-unproven", errOperatorFinishLabelUncertain, "pr list\nlabel list\n", turn)
 		deleteFile("hide-label")
 		if err := turn(); err != nil || log("writes") != "label create\n" {
 			t.Fatalf("label was not reconciled read-only: %v %q", err, log("writes"))
 		}
-		journalStep("label", "observed", 3)
+		journalStep(t, "label", "observed", 3)
 		save("hide-label", "")
 		refuse("label-removed", errOperatorFinishLabelUncertain, "pr list\nlabel list\n", turn)
 		deleteFile("hide-label")
@@ -226,8 +315,27 @@
 		if err := turn(); err != nil || log("writes") != writes || refs() != remote || pushes() != push {
 			t.Fatalf("an exact existing PR required a new write: %v", err)
 		}
-		journalStep("pull-request", "observed", 2)
-		status("pull request "+url+"; finish record and cleanup pending", url)
+		journalStep(t, "pull-request", "observed", 2)
+		status(t, "pull request "+url+"; finish record and cleanup pending", url)
+		t.Run("foreign-status-link", func(t *testing.T) {
+			pr, err := f.db.ReadOperatorFinishJournal(ctx, cas)
+			if err != nil {
+				t.Fatal(err)
+			}
+			pr.PR.URL = "https://github.com/other/approved/pull/19"
+			raw, err := json.Marshal(pr.PR)
+			if err != nil {
+				t.Fatal(err)
+			}
+			p.exec(t, "UPDATE operator_action_steps SET receipt=? WHERE kind='pull-request' AND action_id=?", raw, row.ID)
+			before := snapshot()
+			var out, errOut syncBuffer
+			want := "; pull request pending\n"
+			if rc := runServiceRunner([]string{"finish-status", row.ID}, &out, &errOut, f.env); rc != exitOK ||
+				!strings.Contains(out.String(), want) || strings.Contains(out.String(), pr.PR.URL) || errOut.String() != "" || snapshot() != before {
+				t.Fatalf("finish-status accepted foreign PR URL or wrote evidence: rc=%d stdout=%q stderr=%q", rc, &out, &errOut)
+			}
+		})
 		clear("pull-request")
 		deleteFile("visible")
 	})
@@ -237,8 +345,8 @@
 		if err := turn(); !errors.Is(err, errOperatorFinishPRUncertain) || log("writes") != writes+"pr create\n" {
 			t.Fatalf("foreign create URL must stay unproven: %v", err)
 		}
-		journalStep("pull-request", "reserved", 2)
-		status("pull request dispatched; outcome unproven, checking GitHub without another create", "")
+		journalStep(t, "pull-request", "reserved", 2)
+		status(t, "pull request dispatched; outcome unproven, checking GitHub without another create", "")
 		clear("pull-request")
 		deleteFile("create-output")
 		deleteFile("visible")
@@ -251,13 +359,16 @@
 			log("draft") != map[bool]string{true: "true\n", false: "false\n"}[scope.Draft] {
 			t.Fatalf("lost PR reply: %v writes=%q draft=%q", err, log("writes"), log("draft"))
 		}
+		if log("pr-lock") != "PASS\n" || strings.TrimSpace(log("pr-cwd")) != physicalWT {
+			t.Fatalf("PR lock or cwd witness: %q %q want %q", log("pr-lock"), log("pr-cwd"), physicalWT)
+		}
 		for _, want := range []string{"--base\n" + scope.Base + "\n", "--head\n" + scope.Head + "\n", "--title\n" + r.Title + "\n", "--label\nailang-world\n"} {
 			if !strings.Contains(log("pr-argv"), want) {
 				t.Fatalf("PR create argv missed %q: %q", want, log("pr-argv"))
 			}
 		}
-		journalStep("pull-request", "reserved", 2)
-		status("pull request dispatched; outcome unproven, checking GitHub without another create", "")
+		journalStep(t, "pull-request", "reserved", 2)
+		status(t, "pull request dispatched; outcome unproven, checking GitHub without another create", "")
 		deleteFile("visible")
 		save("visible", log("mismatch"))
 		refuse("lost-mismatch", errOperatorFinishPRUncertain, "pr list\n", turn)
@@ -272,8 +383,43 @@
 			refs() != remote || pushes() != push {
 			t.Fatalf("PR was not reconciled read-only after expiry: %v", err)
 		}
-		journalStep("pull-request", "observed", 3)
-		status("pull request "+url+"; finish record and cleanup pending", url)
+		journalStep(t, "pull-request", "observed", 3)
+		checkPR(t, true)
+		status(t, "pull request "+url+"; finish record and cleanup pending", url)
 		refuse("once", store.ErrOperatorMissing, "", turn)
 	})
 }
+
+// Use the same two signed route approvals and frozen bytes in the READY path.
+func (p finishRechecks) ready(t *testing.T, row store.OperatorActionRow, reason func() string) {
+	t.Helper()
+	f := p.f
+	ctx := activationTestContext(t)
+	var entropy byte
+	f.env.terminal.random = func(dst []byte) error {
+		entropy++
+		for i := range dst {
+			dst[i] = entropy
+		}
+		return nil
+	}
+	for _, phase := range []string{"local commit", "issue card"} {
+		if err := p.run(); err != nil {
+			t.Fatalf("ready route %s: %v", phase, err)
+		}
+	}
+	row, err := f.db.OperatorAction(ctx, row.ID, f.now)
+	if err != nil {
+		t.Fatal(err)
+	}
+	card, err := f.db.OperatorFinishCard(ctx, operatorPreparationCAS(row))
+	if err != nil {
+		t.Fatal(err)
+	}
+	p.confirmFinishCard(t, row, card)
+	f.now = card.CreatedAt + 30
+	if err := p.run(); err != nil {
+		t.Fatalf("ready card read-back: %v", err)
+	}
+	p.push(t, row, store.OperatorFinishJournal{}, reason, true)
+}
--- a/cmd/ailang-worldd/operator_finish_route_test.go
+++ b/cmd/ailang-worldd/operator_finish_route_test.go
@@ -246,6 +246,15 @@
 }
 
 func TestOperatorFinishRouteWorker(t *testing.T) {
+	testOperatorFinishRoute(t, false)
+}
+
+func TestOperatorFinishReadyRoute(t *testing.T) {
+	testOperatorFinishRoute(t, true)
+}
+
+func testOperatorFinishRoute(t *testing.T, ready bool) {
+	t.Helper()
 	x := newFinishRoute(t)
 	f, ctx, start, filename, change, repo, bare, remoteHead := x.f, x.ctx, x.start, x.filename, x.change, x.repo, x.bare, x.remoteHead
 	trace, effectTrace, log, request, raw := x.trace, x.effectTrace, x.log, x.request, x.raw
@@ -256,6 +265,9 @@
 		CatalogueGeneration int64
 	}
 	command := "episode finish " + start.Episode + " --preset " + start.Preset.Name + " --confirm-on-surface"
+	if ready {
+		command += " --ready"
+	}
 	request("GET", "/surface/verb.json?q="+url.QueryEscape(command), nil, &review)
 	if review.Outcome != "review" {
 		t.Fatalf("missing review: %+v", review)
@@ -294,6 +306,20 @@
 		turn, stop := f.env.operatorContext(activationTestBudget)
 		defer stop()
 		return f.env.consumeFinish(turn, f.c, f.h, f.src)
+	}
+	if ready {
+		p := finishRechecks{f: f, start: start, bare: bare, run: run, request: request, objects: x.objects,
+			signVerb: func(msg []byte) []byte { return key.Sign(approval.VerbNamespace, msg) }}
+		f.env.operatorCatalogue = func(runnerConfig) []byte { return raw }
+		p.ready(t, row, func() string {
+			status.Reason = ""
+			request("GET", status.StatusHref, nil, &status)
+			return status.Reason
+		})
+		if *checks != 1 || *outcomes != 1 {
+			t.Fatalf("ready route replayed local work: %d/%d", *checks, *outcomes)
+		}
+		return
 	}
 	before := serviceFileHash(f.creds)
 	held, err := openTerminalEpisodeLock(f.creds, start.Episode, nil, os.O_CREATE, 5*time.Second)
@@ -485,7 +511,7 @@
 		status.Reason = ""
 		request("GET", status.StatusHref, nil, &status)
 		return status.Reason
-	})
+	}, false)
 	if *checks != 1 || *outcomes != 1 {
 		t.Fatalf("durable local hand-off replayed: checks %d, outcomes %d", *checks, *outcomes)
 	}
--- a/host/checkrun/checkrun_test.go
+++ b/host/checkrun/checkrun_test.go
@@ -56,3 +56,14 @@
 		}
 	}
 }
+
+func TestCheckrunCompleteOutputScrubsInheritedEnv(t *testing.T) {
+	t.Setenv("AILANG_REGISTRY_API_KEY", "fixture-registry")
+	t.Setenv("WORLD_SESSION", "fixture-session")
+	t.Setenv("CHECKRUN_PUBLIC_FIXTURE", "present")
+	argv := []string{"/bin/sh", "-c", `test -z "${AILANG_REGISTRY_API_KEY+x}${WORLD_SESSION+x}" || exit 42; printf '%s' "$CHECKRUN_PUBLIC_FIXTURE"`}
+	r, err := RunOutput(context.Background(), argv, t.TempDir(), 30*time.Second, nil, 64)
+	if err != nil || r.ExitCode != 0 || r.Stdout != "present" {
+		t.Fatalf("nil-env child scrub: result %+v, error %v", r, err)
+	}
+}
--- a/host/daemon/surface_operator_card_test.go
+++ b/host/daemon/surface_operator_card_test.go
@@ -8,8 +8,12 @@
 import (
 	"context"
 	"database/sql"
+	"encoding/json"
 	"fmt"
+	"io"
 	"net/http"
+	"net/http/httptest"
+	"os"
 	"strings"
 	"testing"
 
@@ -138,3 +142,100 @@
 		}
 	})
 }
+
+func TestOperatorFinishCardRejectsForeignPRLink(t *testing.T) {
+	a, v := newConfirmRig(t)
+	linkFinishCard(t, a, v)
+	if got := a.confirm(cfID, confirmSSH(t, apSigner, approval.VerbNamespace, v)); got.Code != http.StatusOK {
+		t.Fatalf("confirm fixture: %d %s", got.Code, got.Body.String())
+	}
+	id := "oa-" + strings.Repeat("c", 32)
+	const local = "https://github.com/fixture/repo/pull/8"
+	const foreign = "https://github.com/other/repo/pull/8"
+	pr := store.OperatorFinishPR{ID: "PR_fixture", URL: local, State: "OPEN", Number: 8, Draft: true}
+	a.write(func(ctx context.Context, c *store.Credentials) error {
+		row, err := c.OperatorAction(ctx, id, apT0)
+		if err != nil {
+			return err
+		}
+		cas := store.OperatorCAS{ID: id, Digest: [32]byte(row.Digest), Generation: row.Generation}
+		card, err := c.OperatorFinishCard(ctx, cas)
+		if err != nil {
+			return err
+		}
+		consumed, _, err := c.VerbRequest(ctx, card.Request)
+		if err != nil {
+			return err
+		}
+		if err := c.ReserveOperatorFinishPush(ctx, cas, row.Owner, card, consumed.ApprovedBy, consumed.DecisionRef, apT0); err != nil {
+			return err
+		}
+		cas.Generation++
+		key := store.OperatorStepKey{Action: cas, Kind: "push", Owner: row.Owner, Identity: card.Request + "@" + consumed.DecisionRef, Version: 2}
+		if err := c.BeginOperatorFinishPush(ctx, cas, row.Owner, card, key.Identity, apT0); err != nil {
+			return err
+		}
+		pushed := store.OperatorFinishPushed{State: store.OperatorFinishPushDone, Remote: "https://github.com/fixture/repo.git", Ref: "refs/heads/world/fixture", SHA: card.SHA}
+		pushBytes, err := json.Marshal(pushed)
+		if err != nil {
+			return err
+		}
+		if err := c.ObserveOperatorStep(ctx, key, pushBytes); err != nil {
+			return err
+		}
+		key.Kind, key.Version = "pull-request", 1
+		if err := c.AdvanceOperatorFinishRemote(ctx, key, card, pushed, apT0, card.ExpiresAt); err != nil {
+			return err
+		}
+		prBytes, err := json.Marshal(pr)
+		if err != nil {
+			return err
+		}
+		return c.ObserveOperatorStep(ctx, key, prBytes)
+	})
+	server := httptest.NewServer(a.d.Handler())
+	t.Cleanup(server.Close)
+	read := func(suffix string) string {
+		t.Helper()
+		req, err := http.NewRequestWithContext(boundedTestContext(t), "GET", server.URL+operatorPath+"/"+id+suffix, nil)
+		if err != nil {
+			t.Fatal(err)
+		}
+		res, err := server.Client().Do(req)
+		if err != nil {
+			t.Fatal(err)
+		}
+		defer res.Body.Close()
+		body, err := io.ReadAll(res.Body)
+		if err != nil || res.StatusCode != http.StatusOK {
+			t.Fatalf("finish card read: %d %s %v", res.StatusCode, body, err)
+		}
+		return string(body)
+	}
+	if page, status := read(""), read("/status.json"); !strings.Contains(page, `href="`+local+`"`) || !strings.Contains(status, local) {
+		t.Fatalf("local exact URL positive control missing: %s", status)
+	}
+	pr.URL = foreign
+	raw, err := json.Marshal(pr)
+	if err != nil {
+		t.Fatal(err)
+	}
+	cardExec(t, a, fmt.Sprintf("UPDATE operator_action_steps SET receipt=x'%x' WHERE kind='pull-request'", raw))
+	state := func() [3]string {
+		t.Helper()
+		readFile := func(path string) string {
+			data, err := os.ReadFile(path)
+			if err != nil {
+				t.Fatal(err)
+			}
+			return string(data)
+		}
+		return [3]string{readFile(a.d.credentialsPath), readFile(a.d.cfg.DBPath), a.confirmState()}
+	}
+	before := state()
+	page, status := read(""), read("/status.json")
+	if strings.Contains(page, `id="operator-pr"`) || strings.Contains(status, "prHref") ||
+		!strings.Contains(status, "pull request pending") || before != state() {
+		t.Fatalf("foreign PR link was served or durable state changed: %s", status)
+	}
+}
````

### M2 — Exact PR URL and truthful remote status

````diff M2
--- a/cmd/ailang-worldd/episode_finish_dispatch.go
+++ b/cmd/ailang-worldd/episode_finish_dispatch.go
@@ -7,12 +7,12 @@
 	"fmt"
 	"os/exec"
 	"regexp"
-	"strconv"
 	"strings"
 	"time"
 
 	"github.com/sunholo-data/ailang-world/host/checkrun"
 	"github.com/sunholo-data/ailang-world/host/daemon"
+	"github.com/sunholo-data/ailang-world/host/store"
 	"github.com/sunholo-data/ailang-world/host/worktree"
 )
 
@@ -177,7 +177,7 @@
 }
 
 func (pr finishPRObservation) matches(repo, branch string, intent finishPRIntent) bool {
-	if pr.ID == "" || pr.URL != "https://github.com/"+repo+"/pull/"+strconv.Itoa(pr.Number) ||
+	if pr.ID == "" || store.OperatorFinishPRNumber(pr.URL, repo) != pr.Number ||
 		(pr.State != "OPEN" && pr.State != "CLOSED" && pr.State != "MERGED") ||
 		!strings.EqualFold(pr.HeadRepositoryOwner.Login+"/"+pr.HeadRepository.Name, repo) ||
 		pr.HeadRefName != branch || pr.HeadRefOid != intent.SHA || pr.BaseRefName != intent.Base ||
@@ -203,9 +203,8 @@
 	if err != nil {
 		return daemon.FinishPR{}, err
 	}
-	prefix := "https://github.com/" + repo + "/pull/"
-	number, parseErr := strconv.Atoi(strings.TrimPrefix(out, prefix))
-	if !strings.HasPrefix(out, prefix) || parseErr != nil || number <= 0 {
+	number := store.OperatorFinishPRNumber(out, repo)
+	if number == 0 {
 		return daemon.FinishPR{}, fmt.Errorf("invalid PR create result")
 	}
 	return daemon.FinishPR{URL: out, Number: number, Draft: draft}, nil
--- a/cmd/ailang-worldd/episode_finish_dispatch_test.go
+++ b/cmd/ailang-worldd/episode_finish_dispatch_test.go
@@ -46,7 +46,15 @@
 		{"merged", "state", "MERGED", true},
 		{"wrong-state", "state", "UNKNOWN", false},
 		{"no-id", "id", "", false},
+		{"canonical-case", "url", "https://github.com/Fixture/Repo/pull/7", true},
 		{"foreign-url", "url", "https://github.com/other/repo/pull/7", false},
+		{"foreign-host", "url", "https://other.example/fixture/repo/pull/7", false},
+		{"wrong-case-host", "url", "https://GitHub.com/fixture/repo/pull/7", false},
+		{"http-url", "url", "http://github.com/fixture/repo/pull/7", false},
+		{"suffix-url", "url", "https://github.com/fixture/repo/extra/pull/7", false},
+		{"wrong-path-case", "url", "https://github.com/fixture/repo/Pull/7", false},
+		{"leading-zero", "url", "https://github.com/fixture/repo/pull/07", false},
+		{"overflow-url", "url", "https://github.com/fixture/repo/pull/99999999999999999999999999", false},
 		{"wrong-number", "number", 8, false},
 		{"missing-url", "url", "", false},
 		{"invalid-number", "number", 0, false},
@@ -98,7 +106,7 @@
 			if found != tc.want || (err != nil) != (!tc.want && tc.name != "empty") {
 				t.Fatalf("PR identity %s: found=%v err=%v", tc.name, found, err)
 			}
-			if found && (got.ID != "PR_fixture" || got.State != result["state"] || got.Number != 7 || got.Draft != result["isDraft"]) {
+			if found && (got.ID != "PR_fixture" || got.URL != result["url"] || got.State != result["state"] || got.Number != 7 || got.Draft != result["isDraft"]) {
 				t.Fatalf("PR identity %s: unexpected verified result %+v", tc.name, got)
 			}
 			log, err := os.ReadFile(gitHub + ".args")
@@ -109,4 +117,31 @@
 			}
 		})
 	}
+	for _, tc := range []struct {
+		name, url string
+		want      int
+	}{
+		{"canonical-case", "https://github.com/Fixture/Repo/pull/7", 7},
+		{"foreign-repo", "https://github.com/other/repo/pull/7", 0},
+		{"foreign-host", "https://other.example/fixture/repo/pull/7", 0},
+		{"http", "http://github.com/fixture/repo/pull/7", 0},
+		{"suffix-only", "https://github.com/fixture/repo/extra/pull/7", 0},
+		{"wrong-path-case", "https://github.com/fixture/repo/Pull/7", 0},
+		{"overflow", "https://github.com/fixture/repo/pull/99999999999999999999999999", 0},
+	} {
+		t.Run("create/"+tc.name, func(t *testing.T) {
+			if err := os.WriteFile(gitHub+".reply", []byte(tc.url+"\n"), 0o600); err != nil {
+				t.Fatal(err)
+			}
+			pr, err := p.CreatePR(boundedTestContext(t), dir, repo, base, branch, "title", "body-file", false)
+			log, readErr := os.ReadFile(gitHub + ".args")
+			const argv = "pr\ncreate\n-R\nfixture/repo\n--base\ndev\n--head\nworld/ep1\n--title\ntitle\n--body-file\nbody-file\n--label\nailang-world\n"
+			if pr.Number != tc.want || tc.want > 0 && (err != nil || pr.URL != tc.url || pr.Draft) ||
+				tc.want == 0 && (err == nil || err.Error() != "invalid PR create result" || pr.URL != "") ||
+				readErr != nil || string(log) != argv {
+				t.Fatalf("create URL %s: %+v %v, argv %q %v", tc.name, pr, err, log, readErr)
+			}
+		})
+	}
+
 }
--- a/cmd/ailang-worldd/operator_finish_remote_test.go
+++ b/cmd/ailang-worldd/operator_finish_remote_test.go
@@ -167,7 +167,14 @@
 		p.request(http.MethodGet, id+"/status.json", nil, &got)
 		docs := string(readStartFixtureFile(t, "../../docs/QUICKSTART.md"))
 		fixture := "uncertain"
-		if href != "" {
+		switch {
+		case strings.HasPrefix(suffix, "PR approval expired"):
+			fixture = "expired"
+		case strings.HasSuffix(suffix, " (closed)"):
+			fixture = "closed"
+		case strings.HasSuffix(suffix, " (merged)"):
+			fixture = "merged"
+		case href != "":
 			fixture = "observed"
 		}
 		_, example, found := strings.Cut(docs, "<!-- operator-finish-pr-"+fixture+"-fixture -->\n```text\n")
@@ -309,6 +316,30 @@
 		refuse("label-removed", errOperatorFinishLabelUncertain, "pr list\nlabel list\n", turn)
 		deleteFile("hide-label")
 	})
+	func() {
+		saved := f.now
+		f.now = card.ExpiresAt
+		defer func() { f.now = saved }()
+		refuse("expired-after-label", store.ErrOperatorMissing, "", func() error {
+			status(t, "PR approval expired before dispatch; the commit and push are retained", "")
+			return turn()
+		})
+	}()
+	for _, state := range []string{"CLOSED", "MERGED"} {
+		t.Run("pr/existing-"+strings.ToLower(state), func(t *testing.T) {
+			writes, remote, push := log("writes"), refs(), pushes()
+			pr["state"] = state
+			writePR("visible")
+			pr["state"] = "OPEN"
+			if err := turn(); err != nil || log("writes") != writes || refs() != remote || pushes() != push {
+				t.Fatalf("existing %s PR required a write: %v", state, err)
+			}
+			defer clear("pull-request")
+			defer deleteFile("visible")
+			journalStep(t, "pull-request", "observed", 2)
+			status(t, "pull request "+url+" ("+strings.ToLower(state)+")", url)
+		})
+	}
 	t.Run("pr/existing", func(t *testing.T) {
 		writes, remote, push := log("writes"), refs(), pushes()
 		save("visible", log("exact"))
@@ -316,7 +347,7 @@
 			t.Fatalf("an exact existing PR required a new write: %v", err)
 		}
 		journalStep(t, "pull-request", "observed", 2)
-		status(t, "pull request "+url+"; finish record and cleanup pending", url)
+		status(t, "pull request "+url, url)
 		t.Run("foreign-status-link", func(t *testing.T) {
 			pr, err := f.db.ReadOperatorFinishJournal(ctx, cas)
 			if err != nil {
@@ -376,6 +407,7 @@
 		saved := f.now
 		f.now = card.ExpiresAt
 		defer func() { f.now = saved }()
+		status(t, "pull request dispatched; outcome unproven, checking GitHub without another create", "")
 		refuse("lost-empty-after-expiry", errOperatorFinishPRUncertain, "pr list\n", turn)
 		save("visible", log("exact"))
 		reads := log("reads")
@@ -385,7 +417,7 @@
 		}
 		journalStep(t, "pull-request", "observed", 3)
 		checkPR(t, true)
-		status(t, "pull request "+url+"; finish record and cleanup pending", url)
+		status(t, "pull request "+url, url)
 		refuse("once", store.ErrOperatorMissing, "", turn)
 	})
 }
--- a/cmd/ailang-worldd/operator_finish_runner.go
+++ b/cmd/ailang-worldd/operator_finish_runner.go
@@ -385,10 +385,15 @@
 	}
 	// S10d (judge-454 N1): an expired card never promises a read-back, before or after the runner's
 	// expiry transition.
+	now := e.terminal.now()
 	expired := row.State == "expired"
-	if row.State == "awaiting-pr-confirmation" && j.Push == "" {
+	var expiresAt int64
+	if row.State == "awaiting-pr-confirmation" {
 		card, err := ro.OperatorFinishCard(ctx, operatorPreparationCAS(row))
-		expired = err == nil && e.terminal.now() >= card.ExpiresAt
+		if err == nil {
+			expiresAt = card.ExpiresAt
+			expired = j.Push == "" && now >= expiresAt
+		}
 	}
 	if j.Commit.State == store.OperatorLocalCommitDone && expired {
 		fmt.Fprintln(out, "local commit", j.Commit.SHA, "retained; PR confirmation", row.V3ID, "expired before the push was admitted; the commit stays local and unpushed, and the World app does not offer a fresh finish review for a committed worktree yet")
@@ -397,7 +402,7 @@
 		if repo, err := finishRepository(j.Pushed.Remote); err == nil {
 			href = j.PR.Href(repo)
 		}
-		fmt.Fprintln(out, j.RemoteStatus(row.V3ID, href))
+		fmt.Fprintln(out, j.RemoteStatus(row.V3ID, href, now, expiresAt))
 	} else if j.Commit.State == store.OperatorLocalCommitDone && row.State == "awaiting-pr-confirmation" && j.Push != "" {
 		fmt.Fprintln(out, "local commit", j.Commit.SHA, "retained; PR confirmation", row.V3ID, "verified; the push is admitted until the card expires")
 	} else if j.Commit.State == store.OperatorLocalCommitDone && row.State == "awaiting-pr-confirmation" {
--- a/docs/QUICKSTART.md
+++ b/docs/QUICKSTART.md
@@ -2267,14 +2267,33 @@
 local commit COMMIT-SHA pushed to refs/heads/BRANCH; PR confirmation REQUEST-ID verified; pull request dispatched; outcome unproven, checking GitHub without another create
 ```
 
+If approval expires before the runner dispatches the pull request, the local
+commit and its pushed ref are retained. You may already see the label in GitHub.
+
+<!-- operator-finish-pr-expired-fixture -->
+```text
+local commit COMMIT-SHA pushed to refs/heads/BRANCH; PR confirmation REQUEST-ID verified; PR approval expired before dispatch; the commit and push are retained
+```
+
 When GitHub returns one exact match, reload the action card to open the verified
-pull request. The runner retains the result for the finish record and cleanup.
+pull request. An exact closed or merged match remains linked with its observed
+state.
 
 <!-- operator-finish-pr-observed-fixture -->
 ```text
-local commit COMMIT-SHA pushed to refs/heads/BRANCH; PR confirmation REQUEST-ID verified; pull request PR-URL; finish record and cleanup pending
+local commit COMMIT-SHA pushed to refs/heads/BRANCH; PR confirmation REQUEST-ID verified; pull request PR-URL
 ```
 
+<!-- operator-finish-pr-closed-fixture -->
+```text
+local commit COMMIT-SHA pushed to refs/heads/BRANCH; PR confirmation REQUEST-ID verified; pull request PR-URL (closed)
+```
+
+<!-- operator-finish-pr-merged-fixture -->
+```text
+local commit COMMIT-SHA pushed to refs/heads/BRANCH; PR confirmation REQUEST-ID verified; pull request PR-URL (merged)
+```
+
 If the branch already exists on the remote at another commit, the runner prints
 `the approved branch already exists on the remote at another commit; the local
 commit is retained and nothing was pushed`. If a push was dispatched and its
--- a/host/daemon/surface_operator_read.go
+++ b/host/daemon/surface_operator_read.go
@@ -137,11 +137,15 @@
 			return
 		}
 		expired := row.State == "expired"
-		if row.State == "awaiting-pr-confirmation" && j.Push == "" {
+		var expiresAt int64
+		if row.State == "awaiting-pr-confirmation" {
 			card, err := ro.OperatorFinishCard(ctx, cas)
-			expired = err == nil && now >= card.ExpiresAt
+			if err == nil {
+				expiresAt = card.ExpiresAt
+				expired = j.Push == "" && now >= expiresAt
+			}
 			// S10d: the confirm link, only to this action's own fresh, issued and still pending card.
-			if err == nil && now < card.ExpiresAt && store.VerbRequestIDPattern.MatchString(card.Request) {
+			if err == nil && j.Push == "" && now < card.ExpiresAt && store.VerbRequestIDPattern.MatchString(card.Request) {
 				v3, found, err := ro.VerbRequest(ctx, card.Request)
 				if err == nil && found && v3.Outcome == "" && bytes.Equal(v3.Request, card.Bytes) {
 					status.ConfirmHref = "/surface/confirm/" + card.Request
@@ -163,7 +167,7 @@
 			}
 			if row.State == "awaiting-pr-confirmation" && j.PushPhase == "observed" {
 				status.PRHref = j.PR.Href(githubOriginSlug(j.Pushed.Remote))
-				line := j.RemoteStatus(row.V3ID, status.PRHref)
+				line := j.RemoteStatus(row.V3ID, status.PRHref, now, expiresAt)
 				status.Reason = "L" + line[1:]
 			}
 			if expired {
--- a/host/store/operator_finish_remote.go
+++ b/host/store/operator_finish_remote.go
@@ -4,6 +4,7 @@
 	"context"
 	"encoding/json"
 	"fmt"
+	"regexp"
 	"strconv"
 	"strings"
 )
@@ -74,10 +75,25 @@
 	return operatorChangedOne(res, err)
 }
 
-// Href returns only the canonical GitHub pull-request URL for the pinned repository.
+var operatorPRURL = regexp.MustCompile(`^https://github\.com/([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)/pull/([1-9][0-9]*)$`)
+
+// OperatorFinishPRNumber accepts the exact GitHub PR path for repo, allowing
+// GitHub to return a different case for the owner and repository.
+func OperatorFinishPRNumber(url, repo string) int {
+	parts := operatorPRURL.FindStringSubmatch(url)
+	if parts == nil || !strings.EqualFold(parts[1], repo) {
+		return 0
+	}
+	number, err := strconv.Atoi(parts[2])
+	if err != nil {
+		return 0
+	}
+	return number
+}
+
+// Href returns only the GitHub pull-request URL for the pinned repository and number.
 func (p OperatorFinishPR) Href(repo string) string {
-	want := "https://github.com/" + repo + "/pull/" + strconv.Itoa(p.Number)
-	if repo == "" || p.Number <= 0 || !strings.EqualFold(p.URL, want) {
+	if p.Number <= 0 || OperatorFinishPRNumber(p.URL, repo) != p.Number {
 		return ""
 	}
 	return p.URL
@@ -85,13 +101,22 @@
 
 // RemoteStatus projects the durable result shared by the CLI and action card.
 // The caller supplies the pinned repository's validated PR URL if observed.
-func (j OperatorFinishJournal) RemoteStatus(request, href string) string {
+func (j OperatorFinishJournal) RemoteStatus(request, href string, now, expiresAt int64) string {
 	line := fmt.Sprintf("local commit %s pushed to %s; PR confirmation %s verified; ", j.Commit.SHA, j.Pushed.Ref, request)
 	switch {
 	case href != "":
-		return line + "pull request " + href + "; finish record and cleanup pending"
+		line += "pull request " + href
+		switch j.PR.State {
+		case "CLOSED":
+			line += " (closed)"
+		case "MERGED":
+			line += " (merged)"
+		}
+		return line
 	case j.PRPending:
 		return line + "pull request dispatched; outcome unproven, checking GitHub without another create"
+	case j.PR.ID == "" && expiresAt > 0 && now >= expiresAt:
+		return line + "PR approval expired before dispatch; the commit and push are retained"
 	default:
 		return line + "pull request pending"
 	}
````

### M3 — M3a: verified finish record through the operator proof and W28 transaction

````diff M3
--- a/cmd/ailang-worldd/episode_finish_operator.go
+++ b/cmd/ailang-worldd/episode_finish_operator.go
@@ -27,6 +27,10 @@
 // writeOperatorProof never puts the proof itself on disk. Its hash is beside
 // the independently protected credentials store, not in the episode worktree.
 func writeOperatorProof(credentials, episode, phase string) (string, error) {
+	return writeBoundOperatorProof(credentials, episode, phase, "", time.Now().Unix())
+}
+
+func writeBoundOperatorProof(credentials, episode, phase, evidence string, now int64) (string, error) {
 	raw := make([]byte, 32)
 	if _, err := rand.Read(raw); err != nil {
 		return "", err
@@ -44,7 +48,8 @@
 		SHA256    string `json:"sha256"`
 		Phase     string `json:"phase"`
 		ExpiresAt int64  `json:"expires_at"`
-	}{finishSHA([]byte(proof)), phase, time.Now().Unix() + 300})
+		Evidence  string `json:"evidence,omitempty"`
+	}{finishSHA([]byte(proof)), phase, now + 300, evidence})
 	if err != nil {
 		return "", err
 	}
@@ -72,7 +77,11 @@
 }
 
 func finishOperatorPost(ctx context.Context, c *client, credentials, ep string, input daemon.FinishRequest, out any) error {
-	proof, err := writeOperatorProof(credentials, ep, input.Phase)
+	return finishOperatorPostAt(ctx, c, credentials, ep, input, out, time.Now().Unix())
+}
+
+func finishOperatorPostAt(ctx context.Context, c *client, credentials, ep string, input daemon.FinishRequest, out any, now int64) error {
+	proof, err := writeBoundOperatorProof(credentials, ep, input.Phase, input.Evidence, now)
 	if err != nil {
 		return err
 	}
--- a/cmd/ailang-worldd/operator_finish_push.go
+++ b/cmd/ailang-worldd/operator_finish_push.go
@@ -36,7 +36,11 @@
 	if !errors.Is(err, store.ErrOperatorMissing) {
 		return err
 	}
-	return e.finishRemote(ctx, c, h, src)
+	err = e.finishRemote(ctx, c, h, src)
+	if !errors.Is(err, store.ErrOperatorMissing) {
+		return err
+	}
+	return e.recordFinish(ctx, c, h, src)
 }
 
 // pushFinish runs the reserved push of one awaiting action, or returns store.ErrOperatorMissing.
--- a/cmd/ailang-worldd/operator_finish_record.go
+++ b/cmd/ailang-worldd/operator_finish_record.go
@@ -0,0 +1,153 @@
+package main
+
+import (
+	"context"
+	"encoding/json"
+	"errors"
+	"fmt"
+	"strings"
+	"syscall"
+	"time"
+
+	"github.com/sunholo-data/ailang-world/host/approval"
+	"github.com/sunholo-data/ailang-world/host/broker"
+	"github.com/sunholo-data/ailang-world/host/daemon"
+	"github.com/sunholo-data/ailang-world/host/store"
+)
+
+func (e serviceEnv) recordFinish(ctx context.Context, c runnerConfig, h store.OperatorHeartbeat, src operatorStartSource) error {
+	ro, err := store.OpenCredentialsReadOnly(runnerDB(c.Credentials))
+	if err != nil {
+		return err
+	}
+	defer ro.Close()
+	now := src.clock()
+	row, err := ro.NextOperatorFinishRecord(ctx, now)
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
+	evidence, key, card, _, err := ro.ReadOperatorFinishDispatch(ctx, row, now)
+	if err != nil {
+		return err
+	}
+	_, manifest, _, err := finishManifestForRow(c, row)
+	if err != nil {
+		return err
+	}
+	r, err := approval.DecodeVerb(card.Bytes)
+	if err != nil {
+		return errOperatorFinishApproval
+	}
+	scope, err := broker.ParseFinishApprovalScope(r.Scope)
+	if err != nil || evidence.PR.Href(scope.Repository) == "" {
+		return errOperatorFinishApproval
+	}
+	if _, err := verifiedFinishCard(ctx, c, src, row, card, r); err != nil {
+		return err
+	}
+	j, err := ro.ReadOperatorFinishJournal(ctx, key.Action)
+	if err != nil {
+		return err
+	}
+	record := daemon.EpisodeFinish{Episode: row.Episode, Branch: scope.Head, Base: manifest.Base.SHA,
+		Commit: scope.SHA, Remote: scope.Remote, PR: daemon.FinishPR{URL: evidence.PR.URL, Number: evidence.PR.Number, Draft: evidence.PR.Draft},
+		Approval: evidence.Decision, Scope: evidence.Scope, Outcome: "done",
+		Checks: make([]string, 0, len(j.Checks)), Unattributed: manifest.Unattributed,
+		ReportSHA256: scope.BodySHA256, FinishedAt: time.Unix(evidence.StartedAt, 0).UTC().Format(time.RFC3339),
+	}
+	for _, check := range j.Checks {
+		record.Checks = append(record.Checks, check.Ref)
+	}
+	message := strings.TrimSpace(manifest.Commit.Message)
+	record.Trailer = message[strings.LastIndexByte(message, '\n')+1:]
+	world, err := store.OpenReadOnly(c.World)
+	if err != nil {
+		return err
+	}
+	defer world.Close()
+	episodeHead := "world/episode-finish/" + row.Episode
+	usedHead := "world/episode-finish-used/" + strings.TrimPrefix(record.Approval, "sha256:")
+	readBack := func() (string, error) {
+		ref, found, err := world.GetRegistryHead(ctx, usedHead)
+		if err != nil || !found {
+			return "", err
+		}
+		current, _, err := world.GetRegistryHead(ctx, episodeHead)
+		if err != nil || current != ref {
+			return "", err
+		}
+		obj, found, err := world.GetObject(ctx, ref)
+		var got daemon.EpisodeFinish
+		if err != nil || !found || obj.SemanticID != daemon.EpisodeFinishV1 || json.Unmarshal(obj.Payload, &got) != nil ||
+			!got.MatchesObserved(record) {
+			return "", fmt.Errorf("finish record at a mismatching head; inspect pull request %s", record.PR.URL)
+		}
+		return ref.String(), nil
+	}
+	write := func(receipt store.OperatorFinishRecordReceipt, prior []byte) error {
+		return runnerWrite(c.Credentials, func(db *store.Credentials) error {
+			writeCtx, cancel := e.operatorContext(time.Second)
+			defer cancel()
+			if err := liveRunner(writeCtx, db, h); err != nil {
+				return err
+			}
+			return db.AdvanceOperatorFinishRecord(writeCtx, key, receipt, prior, now)
+		})
+	}
+
+	step, err := ro.OperatorStep(ctx, key)
+	receipt := store.OperatorFinishRecordReceipt{Dispatch: evidence}
+	switch {
+	case errors.Is(err, store.ErrOperatorMissing):
+		previous, _, err := world.GetRegistryHead(ctx, episodeHead)
+		if err != nil {
+			return err
+		}
+		receipt.Dispatch.Previous = previous.String()
+		if err := write(receipt, nil); err != nil {
+			return err
+		}
+		step, err = ro.OperatorStep(ctx, key)
+		if err != nil {
+			return err
+		}
+	case err != nil:
+		return err
+	}
+	if step.Owner != row.Owner || step.Version != 2 || step.Phase != "observed" ||
+		json.Unmarshal(step.Receipt, &receipt) != nil || receipt.Ref != "" {
+		return store.ErrOperatorConflict
+	}
+	evidence.Previous = receipt.Dispatch.Previous
+	if receipt.Dispatch != evidence {
+		return store.ErrOperatorConflict
+	}
+	ref, err := readBack()
+	if err != nil {
+		return err
+	}
+	if ref == "" {
+		if err := liveRunner(ctx, ro, h); err != nil {
+			return err
+		}
+		input := daemon.FinishRequest{Phase: "record-observed", Action: row.ID, Evidence: finishSHA(step.Receipt), Record: &record}
+		var output struct{ Record string }
+		if err := finishOperatorPostAt(ctx, finishClient(c.Address), c.Credentials, row.Episode, input, &output, src.clock()); err != nil {
+			return err
+		}
+		ref, err = readBack()
+		if err != nil || ref == "" || ref != output.Record {
+			return fmt.Errorf("finish record is unproven; inspect pull request %s: %v", record.PR.URL, err)
+		}
+	}
+	receipt.Ref = ref
+	return write(receipt, step.Receipt)
+}
--- a/cmd/ailang-worldd/operator_finish_record_test.go
+++ b/cmd/ailang-worldd/operator_finish_record_test.go
@@ -0,0 +1,105 @@
+package main
+
+import (
+	"bytes"
+	"encoding/json"
+	"errors"
+	"io"
+	"net/http"
+	"strings"
+	"testing"
+
+	"github.com/sunholo-data/ailang-world/host/daemon"
+	"github.com/sunholo-data/ailang-world/host/store"
+)
+
+func (p finishRechecks) recordObserved(t *testing.T, row store.OperatorActionRow, card store.OperatorFinishCard, scopeExpiresAt int64,
+	turn func() error, refs, pushes func() string, log func(string) string, snapshot func() [7]string) {
+	t.Helper()
+	f := p.f
+	ctx := activationTestContext(t)
+	saved := f.now
+	f.now = max(card.ExpiresAt, scopeExpiresAt) + 1
+	defer func() { f.now = saved; *p.recordGate = nil }()
+	cas := operatorPreparationCAS(row)
+	j, err := f.db.ReadOperatorFinishJournal(ctx, cas)
+	if err != nil || j.PRVersion != 3 || j.PRStartedAt >= min(card.ExpiresAt, scopeExpiresAt) {
+		t.Fatalf("pre-expiry outbound reservation: %+v %v", j, err)
+	}
+	noPost := func(t *testing.T, want error) {
+		t.Helper()
+		before, posts := snapshot(), *p.recordPosts
+		if err := turn(); !errors.Is(err, want) || snapshot() != before || *p.recordPosts != posts {
+			t.Fatalf("record refusal changed evidence or posted: %v, want %v", err, want)
+		}
+	}
+	t.Run("never-dispatched-after-expiry", func(t *testing.T) {
+		p.exec(t, "UPDATE operator_action_steps SET version=2 WHERE kind='pull-request'")
+		defer p.exec(t, "UPDATE operator_action_steps SET version=3 WHERE kind='pull-request'")
+		noPost(t, store.ErrOperatorMissing)
+	})
+	t.Run("dispatch-started-after-expiry", func(t *testing.T) {
+		p.exec(t, "UPDATE operator_action_steps SET created_at=? WHERE kind='pull-request'", card.ExpiresAt+1)
+		defer p.exec(t, "UPDATE operator_action_steps SET created_at=? WHERE kind='pull-request'", j.PRStartedAt)
+		noPost(t, store.ErrOperatorConflict)
+	})
+	*p.recordGate = func(*http.Request) (bool, bool) { return false, false }
+	if err := turn(); err == nil || !strings.Contains(err.Error(), "HTTP 502") {
+		t.Fatalf("the proof must be durable before POST: %v", err)
+	}
+
+	for _, tc := range []struct {
+		name, reason string
+		edit         func(*http.Request, *daemon.FinishRequest)
+	}{
+		{"session-refused", "session credentials are refused", func(r *http.Request, _ *daemon.FinishRequest) {
+			r.Header.Set("Authorization", "Bearer synthetic-fixture")
+		}},
+		{"missing-proof", "proof is invalid", func(r *http.Request, _ *daemon.FinishRequest) {
+			r.Header.Del("X-World-Operator-Proof")
+		}},
+		{"foreign-proof-binding", "proof phase or expiry is invalid", func(_ *http.Request, in *daemon.FinishRequest) { in.Evidence = "other-receipt" }},
+		{"foreign-action", "dispatch receipt does not prove", func(_ *http.Request, in *daemon.FinishRequest) { in.Action = "oa-" + strings.Repeat("0", 32) }},
+		{"foreign-pr", "dispatch receipt does not prove", func(_ *http.Request, in *daemon.FinishRequest) { in.Record.PR.Number++ }},
+		{"foreign-scope", "dispatch receipt does not prove", func(_ *http.Request, in *daemon.FinishRequest) { in.Record.Scope += "#wrong" }},
+	} {
+		t.Run(tc.name, func(t *testing.T) {
+			*p.recordGate = func(r *http.Request) (bool, bool) {
+				var in daemon.FinishRequest
+				if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
+					t.Fatal(err)
+				}
+				tc.edit(r, &in)
+				raw, err := json.Marshal(in)
+				if err != nil {
+					t.Fatal(err)
+				}
+				r.Body = io.NopCloser(bytes.NewReader(raw))
+				return true, false
+			}
+			before, posts := snapshot(), *p.recordPosts
+			if err := turn(); err == nil || !strings.Contains(err.Error(), "HTTP 403") || !strings.Contains(err.Error(), tc.reason) ||
+				snapshot() != before || *p.recordPosts != posts+1 {
+				t.Fatalf("forged record changed evidence or was accepted: %v", err)
+			}
+		})
+	}
+	t.Run("lost-reply-once", func(t *testing.T) {
+		*p.recordGate = func(*http.Request) (bool, bool) { return true, true }
+		priorPosts := *p.recordPosts
+		remote, writes, push := refs(), log("writes"), pushes()
+		if err := turn(); err == nil || !strings.Contains(err.Error(), "HTTP 502") {
+			t.Fatalf("record POST did not commit before the lost reply: %v", err)
+		}
+		recorded := serviceFileHash(f.c.World)
+		if err := turn(); err != nil || *p.recordPosts != priorPosts+1 || recorded != serviceFileHash(f.c.World) ||
+			refs() != remote || log("writes") != writes || pushes() != push {
+			t.Fatalf("read-back repeated the record or remote write: %v", err)
+		}
+		got, err := f.db.ReadOperatorFinishJournal(ctx, cas)
+		if err != nil || got.RecordRef == "" || got.PR != j.PR || got.Pushed != j.Pushed {
+			t.Fatalf("record receipt was not observed: %+v %v", got, err)
+		}
+		noPost(t, store.ErrOperatorMissing)
+	})
+}
--- a/cmd/ailang-worldd/operator_finish_remote_test.go
+++ b/cmd/ailang-worldd/operator_finish_remote_test.go
@@ -168,6 +168,8 @@
 		docs := string(readStartFixtureFile(t, "../../docs/QUICKSTART.md"))
 		fixture := "uncertain"
 		switch {
+		case strings.HasSuffix(suffix, "; finish recorded"):
+			fixture = "recorded"
 		case strings.HasPrefix(suffix, "PR approval expired"):
 			fixture = "expired"
 		case strings.HasSuffix(suffix, " (closed)"):
@@ -418,8 +420,14 @@
 		journalStep(t, "pull-request", "observed", 3)
 		checkPR(t, true)
 		status(t, "pull request "+url, url)
-		refuse("once", store.ErrOperatorMissing, "", turn)
+		refuse("once", store.ErrOperatorMissing, "", func() error {
+			return f.env.finishRemote(ctx, f.c, f.h, f.src)
+		})
 	})
+	t.Run("pr/record-observed", func(t *testing.T) {
+		p.recordObserved(t, row, card, scope.ExpiresAt, turn, refs, pushes, log, snapshot)
+		status(t, "pull request "+url+"; finish recorded", url)
+	})
 }
 
 // Use the same two signed route approvals and frozen bytes in the READY path.
--- a/cmd/ailang-worldd/operator_finish_route_test.go
+++ b/cmd/ailang-worldd/operator_finish_route_test.go
@@ -119,6 +119,8 @@
 	checks, outcomes := 0, 0
 	activeID, statusHref := "", ""
 	reportDown, reportMalformed := false, false
+	var recordGate func(*http.Request) (forward, dropReply bool)
+	recordPosts := 0
 	var reportFetched func() // S10c: a concurrent writer while the runner reads the report
 	// S10d (judge-454 N4): only a GET of the exact world objects the read-back names (the linked
 	// card's decision and its request) is read from the real daemon; every other method or object
@@ -179,6 +181,36 @@
 				checks++
 				w.Header().Set("Content-Type", "text/event-stream")
 				fmt.Fprintf(w, "data: {\"jsonrpc\":\"2.0\",\"id\":1,\"result\":{\"content\":[{\"type\":\"text\",\"text\":%q}]}}\n\n", `{"exit_code":0}`)
+			case "/v1/episodes/" + start.Episode + "/finish":
+				if r.Method != http.MethodPost || recordGate == nil {
+					t.Errorf("unexpected finish record operation: %s %s", r.Method, r.URL.Path)
+					w.WriteHeader(http.StatusBadRequest)
+					return
+				}
+				recordPosts++
+				forward, drop := recordGate(r)
+				if !forward {
+					w.WriteHeader(http.StatusBadGateway)
+					return
+				}
+				dst, err := http.NewRequestWithContext(r.Context(), r.Method, srv.URL+r.URL.Path, r.Body)
+				if err != nil {
+					t.Fatal(err)
+				}
+				dst.Header = r.Header.Clone()
+				res, err := srv.Client().Do(dst)
+				if err != nil {
+					t.Fatal(err)
+				}
+				defer res.Body.Close()
+				if drop && res.StatusCode == http.StatusOK {
+					w.WriteHeader(http.StatusBadGateway)
+					return
+				}
+				w.WriteHeader(res.StatusCode)
+				if _, err := io.Copy(w, res.Body); err != nil {
+					t.Fatal(err)
+				}
 			case "/v1/head":
 				fmt.Fprint(w, h)
 			case "/v1/worlds/" + h:
@@ -219,7 +251,7 @@
 		trace: trace, effectTrace: effectTrace, log: log, srv: srv, request: request, rep: &rep, checks: &checks, outcomes: &outcomes,
 		activeID: &activeID, statusHref: &statusHref, reportDown: &reportDown, reportMalformed: &reportMalformed,
 		reportFetched: &reportFetched, objects: &objects, objectReads: &objectReads, proxied: proxied, raw: raw,
-		capture: &capture, refused: &refused}
+		capture: &capture, refused: &refused, recordGate: &recordGate, recordPosts: &recordPosts}
 }
 
 // finishRoute is newFinishRoute's rig; the pointers are the fake daemon's own state.
@@ -243,6 +275,8 @@
 	proxied                       func(method, path string) bool
 	raw                           []byte
 	capture                       *bool
+	recordGate                    *func(*http.Request) (bool, bool)
+	recordPosts                   *int
 }
 
 func TestOperatorFinishRouteWorker(t *testing.T) {
@@ -419,6 +453,7 @@
 		run: run, bare: bare, trace: trace, change: change, effectTrace: effectTrace, startWire: startWire,
 		checks: checks, outcomes: outcomes, malformed: x.reportMalformed, fetched: x.reportFetched, request: request,
 		objects: x.objects, objectReads: x.objectReads, proxied: x.proxied, capture: x.capture, refused: x.refused,
+		recordGate: x.recordGate, recordPosts: x.recordPosts,
 		signVerb: func(msg []byte) []byte { return key.Sign(approval.VerbNamespace, msg) }}
 	probe.inputs(t)
 	probe.catalogue(t)
@@ -535,6 +570,8 @@
 	refused                          *[]string
 	request                          func(method, path string, input any, out any) string
 	signVerb                         func([]byte) []byte
+	recordGate                       *func(*http.Request) (bool, bool)
+	recordPosts                      *int
 }
 
 // Observe the entire credentials store (including action generations, passkey
--- a/docs/QUICKSTART.md
+++ b/docs/QUICKSTART.md
@@ -2292,6 +2292,14 @@
 <!-- operator-finish-pr-merged-fixture -->
 ```text
 local commit COMMIT-SHA pushed to refs/heads/BRANCH; PR confirmation REQUEST-ID verified; pull request PR-URL (merged)
+```
+
+When the runner confirms that both World registry heads name the finish
+record, the card and `finish-status` show:
+
+<!-- operator-finish-pr-recorded-fixture -->
+```text
+local commit COMMIT-SHA pushed to refs/heads/BRANCH; PR confirmation REQUEST-ID verified; pull request PR-URL; finish recorded
 ```
 
 If the branch already exists on the remote at another commit, the runner prints
--- a/host/daemon/episode_finish.go
+++ b/host/daemon/episode_finish.go
@@ -48,9 +48,11 @@
 }
 
 type FinishRequest struct {
-	Phase  string         `json:"phase"`
-	Scope  string         `json:"scope,omitempty"`
-	Record *EpisodeFinish `json:"record,omitempty"`
+	Phase    string         `json:"phase"`
+	Scope    string         `json:"scope,omitempty"`
+	Record   *EpisodeFinish `json:"record,omitempty"`
+	Action   string         `json:"action,omitempty"`
+	Evidence string         `json:"evidence,omitempty"`
 }
 
 type FinishApproval struct {
@@ -62,6 +64,7 @@
 	SHA256    string `json:"sha256"`
 	Phase     string `json:"phase"`
 	ExpiresAt int64  `json:"expires_at"`
+	Evidence  string `json:"evidence,omitempty"`
 }
 
 var finishEpisodeName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)
@@ -90,6 +93,10 @@
 // consumeOperatorProof runs under humanMu. Lstat refuses links and permissions
 // before opening; unlink precedes every store mutation, including approval.
 func (d *Daemon) consumeOperatorProof(episode, phase, proof string) error {
+	return d.consumeBoundOperatorProof(episode, phase, proof, "", d.finishNow)
+}
+
+func (d *Daemon) consumeBoundOperatorProof(episode, phase, proof, evidence string, clock func() int64) error {
 	dir := filepath.Join(filepath.Dir(d.credentialsPath), "operator-proofs")
 	dirInfo, err := os.Lstat(dir)
 	if err != nil {
@@ -113,8 +120,8 @@
 		return fmt.Errorf("operator proof cannot be read")
 	}
 	var p operatorProof
-	now := d.finishNow()
-	if json.Unmarshal(data, &p) != nil || p.Phase != phase || p.ExpiresAt <= now || p.ExpiresAt > now+300 {
+	now := clock()
+	if json.Unmarshal(data, &p) != nil || p.Phase != phase || p.Evidence != evidence || p.ExpiresAt <= now || p.ExpiresAt > now+300 {
 		return fmt.Errorf("operator proof phase or expiry is invalid")
 	}
 	raw, err := hex.DecodeString(proof)
@@ -151,13 +158,25 @@
 	var input FinishRequest
 	dec := json.NewDecoder(io.LimitReader(r.Body, 128<<10))
 	dec.DisallowUnknownFields()
-	if dec.Decode(&input) != nil || dec.Decode(new(any)) != io.EOF || (input.Phase != "approve" && input.Phase != "record") {
+	if dec.Decode(&input) != nil || dec.Decode(new(any)) != io.EOF || (input.Phase != "approve" && input.Phase != "record" && input.Phase != "record-observed") {
 		refuse("operator route: invalid finish request")
 		return
 	}
 	d.humanMu.Lock()
 	defer d.humanMu.Unlock()
-	if err := d.consumeOperatorProof(episode, input.Phase, r.Header.Get("X-World-Operator-Proof")); err != nil {
+	observed := input.Phase == "record-observed"
+	proofClock := d.finishNow
+	if observed {
+		proofClock = d.approveNow
+		if input.Action == "" || input.Evidence == "" {
+			refuse("operator route: observed record needs dispatch evidence")
+			return
+		}
+	} else if input.Action != "" || input.Evidence != "" {
+		refuse("operator route: unexpected dispatch evidence")
+		return
+	}
+	if err := d.consumeBoundOperatorProof(episode, input.Phase, r.Header.Get("X-World-Operator-Proof"), input.Evidence, proofClock); err != nil {
 		refuse("operator route: " + err.Error())
 		return
 	}
@@ -183,7 +202,18 @@
 		refuse("operator route: record episode does not match")
 		return
 	}
-	scope, scopeText, err := d.finishDecisionScope(ctx, record.Approval)
+	var evidence store.OperatorFinishDispatch
+	scopeClock := d.finishNow
+	if observed {
+		var err error
+		evidence, err = d.verifyObservedFinish(ctx, input, proofClock())
+		if err != nil {
+			refuse("operator route: " + err.Error())
+			return
+		}
+		scopeClock = func() int64 { return evidence.StartedAt }
+	}
+	scope, scopeText, err := d.finishDecisionScope(ctx, record.Approval, evidence.Approver, scopeClock)
 	if err != nil || scope.Head != record.Branch || scope.SHA != record.Commit || scope.Remote != record.Remote {
 		refuse("operator route: record does not match an approved finish scope")
 		return
@@ -203,36 +233,67 @@
 		refuse("operator route: done requires an open PR")
 		return
 	}
-	usedHead := "world/episode-finish-used/" + strings.TrimPrefix(record.Approval, "sha256:")
-	if _, used, err := d.store.GetRegistryHead(ctx, usedHead); err != nil {
-		d.writeInternalError(w, r, err)
-		return
-	} else if used {
-		writeAPIError(w, "Conflict", "finish approval already consumed\nwhy: done is single use\nnext: inspect the episode report", http.StatusConflict)
-		return
+	episodeHead := finishHead(episode)
+	usedHead := ""
+	if record.Outcome == "done" {
+		usedHead = "world/episode-finish-used/" + strings.TrimPrefix(record.Approval, "sha256:")
 	}
-	previous, ok, err := d.store.GetRegistryHead(ctx, finishHead(episode))
+	conflict := func() {
+		reason := "finish approval already consumed\nwhy: done is single use\nnext: inspect the episode report"
+		if observed {
+			reason = "finish approval already consumed or the episode finish head changed; inspect pull request " + record.PR.URL
+		}
+		writeAPIError(w, "Conflict", reason, http.StatusConflict)
+	}
+	var obj store.Object
+	var previous hashref.HashRef
+	var repair bool
+	if usedHead != "" {
+		ref, found, err := d.store.GetRegistryHead(ctx, usedHead)
+		if err != nil {
+			d.writeInternalError(w, r, err)
+			return
+		}
+		if found {
+			if !observed {
+				conflict()
+				return
+			}
+			var old EpisodeFinish
+			obj, found, err = d.store.GetObject(ctx, ref)
+			if err != nil || !found || obj.SemanticID != EpisodeFinishV1 || json.Unmarshal(obj.Payload, &old) != nil || !old.MatchesObserved(*record) {
+				conflict()
+				return
+			}
+			evidence.Previous, repair = old.Previous, true
+		}
+	}
+	if observed {
+		if evidence.Previous != "" {
+			previous, err = hashref.Parse(evidence.Previous)
+		}
+	} else {
+		previous, _, err = d.store.GetRegistryHead(ctx, episodeHead)
+	}
 	if err != nil {
 		d.writeInternalError(w, r, err)
 		return
 	}
-	record.Previous = ""
-	if ok {
+	if !repair {
 		record.Previous = previous.String()
+		payload, err := json.Marshal(record)
+		if err != nil {
+			d.writeInternalError(w, r, err)
+			return
+		}
+		obj = store.Object{Hash: hashref.SumSHA256(payload), InterfaceHash: hashref.SumSHA256([]byte(EpisodeFinishV1)),
+			SemanticID: EpisodeFinishV1, Provenance: "operator:episode-finish", Payload: payload}
 	}
-	payload, err := json.Marshal(record)
-	if err != nil {
-		d.writeInternalError(w, r, err)
+	err = d.store.CommitFinishRecord(ctx, episodeHead, usedHead, previous, obj, repair)
+	if store.IsRegistryCASConflict(err) {
+		conflict()
 		return
 	}
-	obj := store.Object{Hash: hashref.SumSHA256(payload), InterfaceHash: hashref.SumSHA256([]byte(EpisodeFinishV1)),
-		SemanticID: EpisodeFinishV1, Provenance: "operator:episode-finish", Payload: payload}
-	if err = d.store.PutObject(ctx, obj); err == nil && record.Outcome == "done" {
-		err = d.store.SetRegistryHead(ctx, usedHead, obj.Hash)
-	}
-	if err == nil {
-		err = d.store.SetRegistryHead(ctx, finishHead(episode), obj.Hash)
-	}
 	if err != nil {
 		d.writeInternalError(w, r, err)
 		return
@@ -240,7 +301,7 @@
 	writeJSON(w, http.StatusOK, map[string]string{"record": obj.Hash.String()})
 }
 
-func (d *Daemon) finishDecisionScope(ctx context.Context, text string) (broker.FinishApprovalScope, string, error) {
+func (d *Daemon) finishDecisionScope(ctx context.Context, text, approver string, clock func() int64) (broker.FinishApprovalScope, string, error) {
 	bad := func() (broker.FinishApprovalScope, string, error) {
 		return broker.FinishApprovalScope{}, "", fmt.Errorf("invalid finish approval")
 	}
@@ -255,8 +316,9 @@
 	var decision struct {
 		RequestRef string `json:"requestRef"`
 		Decision   string `json:"decision"`
+		DecidedBy  string `json:"decidedBy"`
 	}
-	if json.Unmarshal(obj.Payload, &decision) != nil || decision.Decision != "approve" {
+	if json.Unmarshal(obj.Payload, &decision) != nil || decision.Decision != "approve" || approver != "" && decision.DecidedBy != approver {
 		return bad()
 	}
 	ref, err = hashref.Parse(decision.RequestRef)
@@ -272,8 +334,9 @@
 		return bad()
 	}
 	scope, err := broker.ParseFinishApprovalScope(request.Scope)
-	now := d.finishNow()
-	if err != nil || scope.ExpiresAt <= now || scope.ExpiresAt > now+3600 {
+	now := clock()
+	if err != nil || scope.ExpiresAt <= now || scope.ExpiresAt > now+3600 ||
+		approver != "" && (request.Effect != broker.EffectHumanApprove || request.Requester != "operator:episode-finish") {
 		return bad()
 	}
 	return scope, request.Scope, nil
--- a/host/daemon/episode_finish_record.go
+++ b/host/daemon/episode_finish_record.go
@@ -0,0 +1,74 @@
+package daemon
+
+import (
+	"context"
+	"crypto/sha256"
+	"encoding/hex"
+	"encoding/json"
+	"errors"
+	"strings"
+
+	"github.com/sunholo-data/ailang-world/host/authority"
+	"github.com/sunholo-data/ailang-world/host/broker"
+	"github.com/sunholo-data/ailang-world/host/store"
+)
+
+// MatchesObserved also recognizes a matching historical terminal write
+// whose used head landed and whose episode head did not.
+func (a EpisodeFinish) MatchesObserved(b EpisodeFinish) bool {
+	return a.Episode == b.Episode && a.Branch == b.Branch && a.Base == b.Base && a.Commit == b.Commit &&
+		a.Remote == b.Remote && a.PR == b.PR && a.Approval == b.Approval && a.Scope == b.Scope && a.Outcome == b.Outcome
+}
+
+func (d *Daemon) verifyObservedFinish(ctx context.Context, in FinishRequest, now int64) (store.OperatorFinishDispatch, error) {
+	var empty store.OperatorFinishDispatch
+	bad := errors.New("dispatch receipt does not prove this finish")
+	ro, err := store.OpenCredentialsReadOnly(d.credentialsPath)
+	if err != nil {
+		return empty, err
+	}
+	defer ro.Close()
+	row, err := ro.OperatorAction(ctx, in.Action, now)
+	if err != nil || row.Episode != in.Record.Episode {
+		return empty, bad
+	}
+	actual, key, card, verb, err := ro.ReadOperatorFinishDispatch(ctx, row, now)
+	if err != nil {
+		return empty, bad
+	}
+	step, err := ro.OperatorStep(ctx, key)
+	sum := sha256.Sum256(step.Receipt)
+	var receipt store.OperatorFinishRecordReceipt
+	if err != nil || step.Owner != row.Owner || step.Phase != "observed" || step.Version != 2 ||
+		in.Evidence != hex.EncodeToString(sum[:]) || json.Unmarshal(step.Receipt, &receipt) != nil {
+		return empty, bad
+	}
+	actual.Previous = receipt.Dispatch.Previous
+	if receipt.Dispatch != actual || receipt.Ref != "" {
+		return empty, bad
+	}
+	scope, err := broker.ParseFinishApprovalScope(actual.Scope)
+	start, startErr := ro.EpisodeStart(ctx, row.Episode)
+	pr := actual.PR
+	record := in.Record
+	if err != nil || startErr != nil || start == nil || start.Remote.URL != scope.Remote ||
+		start.Branch != scope.Head || start.Base.Branch != scope.Base || start.Base.SHA != record.Base ||
+		actual.Push.Remote != scope.Remote || actual.Push.Ref != "refs/heads/"+scope.Head || actual.Push.SHA != scope.SHA ||
+		!strings.EqualFold(scope.Repository, githubOriginSlug(scope.Remote)) ||
+		actual.StartedAt >= scope.ExpiresAt || pr.Draft != scope.Draft ||
+		pr.Href(scope.Repository) == "" || actual.Decision != record.Approval || record.Scope != actual.Scope ||
+		record.ReportSHA256 != scope.BodySHA256 || record.Outcome != "done" ||
+		record.PR != (FinishPR{URL: pr.URL, Number: pr.Number, Draft: pr.Draft}) {
+		return empty, bad
+	}
+	challenge, err := hex.DecodeString(card.Challenge)
+	if err != nil || len(challenge) != 32 {
+		return empty, bad
+	}
+	signed, err := authority.RecheckVerb(ctx, ro, authority.VerbJudgeInput{Digest: sha256.Sum256(card.Bytes),
+		Challenge: [32]byte(challenge), ExpiresAt: card.ExpiresAt, Now: now}, verb.Artifact)
+	if err != nil || signed.ApprovedBy() != actual.Approver {
+		return empty, bad
+	}
+	return actual, nil
+}
--- a/host/store/deadline_guard_test.go
+++ b/host/store/deadline_guard_test.go
@@ -90,6 +90,7 @@
 			return []any{id, EffectOutcome{InvocationID: id, Status: "succeeded", RecordRef: ref("record")}}
 		},
 		"Commit": simple(commit), "CommitLanded": simple(commit),
+		"CommitFinishRecord": simple("episode", "used", hashref.HashRef{}, obj1, false),
 		"CompareAndSetRegistryHead": func(t *testing.T, s *Store, ctx context.Context) []any {
 			next := obj("next", "guard")
 			if err := s.PutObject(ctx, next); err != nil {
--- a/host/store/episode_finish_record.go
+++ b/host/store/episode_finish_record.go
@@ -0,0 +1,62 @@
+package store
+
+import (
+	"context"
+	"fmt"
+
+	"github.com/sunholo-data/ailang-world/host/hashref"
+)
+
+// CommitFinishRecord installs the record and its heads at one durable cutoff.
+// Repair can advance only the episode head named by the old used-head record.
+func (s *Store) CommitFinishRecord(ctx context.Context, episode, used string, previous hashref.HashRef, obj Object, repair bool) (err error) {
+	if err := s.checkQuarantine(); err != nil {
+		return err
+	}
+	if err := requireDeadline(ctx); err != nil {
+		return err
+	}
+	const op = "commit finish record"
+	defer func() { err = notCommitted(ctx, op, err) }()
+	if err := verifyObject(obj); err != nil {
+		return err
+	}
+	tx, err := s.beginDurable(ctx, op)
+	if err != nil {
+		return err
+	}
+	defer tx.Rollback()
+	if used != "" {
+		actual, found, err := registryHeadTx(ctx, tx, used)
+		if err != nil {
+			return err
+		}
+		var expect hashref.HashRef
+		if repair {
+			expect = obj.Hash
+		}
+		if actual != expect {
+			return &RegistryCASConflict{Name: used, Expected: expect, Actual: actual, HadHead: found}
+		}
+	}
+	actual, found, err := registryHeadTx(ctx, tx, episode)
+	if err != nil {
+		return err
+	}
+	if repair && actual == obj.Hash {
+		return nil
+	}
+	if actual != previous {
+		return &RegistryCASConflict{Name: episode, Expected: previous, Actual: actual, HadHead: found}
+	}
+	if err := putObjectTx(ctx, tx, obj); err != nil {
+		return fmt.Errorf("store: %s: %w", op, err)
+	}
+	if _, err := tx.ExecContext(ctx, `INSERT INTO epoch_registry_heads(registry_name,object_ref)
+		SELECT ?,? UNION ALL SELECT ?,? WHERE ?<>'' AND NOT ?
+		ON CONFLICT(registry_name) DO UPDATE SET object_ref=excluded.object_ref`,
+		episode, obj.Hash.String(), used, obj.Hash.String(), used, repair); err != nil {
+		return err
+	}
+	return s.finishDurable(ctx, op, tx)
+}
--- a/host/store/episode_finish_record_test.go
+++ b/host/store/episode_finish_record_test.go
@@ -0,0 +1,87 @@
+package store
+
+import (
+	"bytes"
+	"strings"
+	"testing"
+
+	"github.com/sunholo-data/ailang-world/host/hashref"
+)
+
+func TestCommitFinishRecord(t *testing.T) {
+	const episode, used = "world/episode-finish/test", "world/episode-finish-used/test"
+	for _, mode := range []string{"fresh", "used-only", "old-with-newer-head", "foreign-used", "rollback", "terminal-failure"} {
+		t.Run(mode, func(t *testing.T) {
+			s := openMem(t)
+			ctx := boundedTestContext(t)
+			old, newer := obj("old", "world/episode-finish/v1"), obj("newer", "world/episode-finish/v1")
+			next := obj("next", "world/episode-finish/v1")
+			put := func(name string, object Object) {
+				t.Helper()
+				if err := s.PutObject(ctx, object); err != nil {
+					t.Fatal(err)
+				}
+				if err := s.SetRegistryHead(ctx, name, object.Hash); err != nil {
+					t.Fatal(err)
+				}
+			}
+			heads := func() [2]hashref.HashRef {
+				t.Helper()
+				var out [2]hashref.HashRef
+				for i, name := range []string{episode, used} {
+					ref, _, err := s.GetRegistryHead(ctx, name)
+					if err != nil {
+						t.Fatal(err)
+					}
+					out[i] = ref
+				}
+				return out
+			}
+			put(episode, old)
+			usedName := used
+			switch mode {
+			case "used-only":
+				put(used, next)
+			case "old-with-newer-head":
+				put(used, next)
+				put(episode, newer)
+			case "foreign-used":
+				put(used, newer)
+			case "terminal-failure":
+				usedName = ""
+			case "rollback":
+				_, err := s.db.ExecContext(ctx, `CREATE TRIGGER block_finish BEFORE INSERT ON epoch_registry_heads
+					WHEN NEW.registry_name='world/episode-finish-used/test' BEGIN SELECT RAISE(ABORT,'fixture used head refused'); END`)
+				if err != nil {
+					t.Fatal(err)
+				}
+			}
+			before := heads()
+			repair := mode == "used-only" || mode == "old-with-newer-head"
+			err := s.CommitFinishRecord(ctx, episode, usedName, old.Hash, next, repair)
+			switch mode {
+			case "old-with-newer-head", "foreign-used":
+				if !IsRegistryCASConflict(err) || heads() != before {
+					t.Fatalf("%s: conflict wrote heads: %v", mode, err)
+				}
+			case "rollback":
+				_, found, readErr := s.GetObject(ctx, next.Hash)
+				if err == nil || !strings.Contains(err.Error(), "fixture used head refused") || heads() != before || found || readErr != nil {
+					t.Fatalf("failed used-head write leaked object or heads: %v %v", err, readErr)
+				}
+			default:
+				want := [2]hashref.HashRef{next.Hash, next.Hash}
+				if usedName == "" {
+					want[1] = hashref.HashRef{}
+				}
+				saved, found, readErr := s.GetObject(ctx, next.Hash)
+				if err != nil || heads() != want || readErr != nil || !found || !bytes.Equal(saved.Payload, next.Payload) {
+					t.Fatalf("%s: record was not committed: %v (object: %v)", mode, err, readErr)
+				}
+				if usedName != "" && s.CommitFinishRecord(ctx, episode, used, old.Hash, next, true) != nil {
+					t.Fatal("read-back of the exact record must be idempotent")
+				}
+			}
+		})
+	}
+}
--- a/host/store/operator_finish.go
+++ b/host/store/operator_finish.go
@@ -25,17 +25,19 @@
 var operatorLocalOID = regexp.MustCompile(`^[0-9a-f]{40}$`)
 
 type OperatorFinishJournal struct {
-	Checks      []OperatorFinishCheck
-	Commit      OperatorFinishLocalCommit
-	CommitKey   OperatorStepKey
-	CommitPhase string
-	OpenCheck   bool
-	Push        string // S10c: the reserved push's identity, request@decision, once a read-back verified the card
-	PushKey     OperatorStepKey
-	PushPhase   string               // S11: reserved (version 1 admitted, 2 dispatched) or observed
-	Pushed      OperatorFinishPushed // S11: the observed push receipt
-	PR          OperatorFinishPR
-	PRPending   bool
+	Checks                 []OperatorFinishCheck
+	Commit                 OperatorFinishLocalCommit
+	CommitKey              OperatorStepKey
+	CommitPhase            string
+	OpenCheck              bool
+	Push                   string // S10c: the reserved push's identity, request@decision, once a read-back verified the card
+	PushKey                OperatorStepKey
+	PushPhase              string               // S11: reserved (version 1 admitted, 2 dispatched) or observed
+	Pushed                 OperatorFinishPushed // S11: the observed push receipt
+	PR                     OperatorFinishPR
+	PRPending              bool
+	PRStartedAt, PRVersion int64
+	RecordRef              string
 }
 
 // ReadOperatorFinishJournal projects only typed check and commit receipts.
@@ -45,9 +47,9 @@
 	if err := c.operatorAccess(ctx); err != nil {
 		return out, err
 	}
-	rows, err := c.db.QueryContext(ctx, `SELECT s.kind,s.identity,s.phase,s.version,s.owner,s.receipt
+	rows, err := c.db.QueryContext(ctx, `SELECT s.kind,s.identity,s.phase,s.version,s.owner,s.created_at,s.receipt
 		FROM operator_action_steps s JOIN operator_actions a ON a.id=s.action_id
-		WHERE a.id=? AND a.generation=? AND a.digest=? AND a.kind='finish' AND s.kind IN ('checks','commit','push','pull-request')
+		WHERE a.id=? AND a.generation=? AND a.digest=? AND a.kind='finish' AND s.kind IN ('checks','commit','push','pull-request','record')
 		ORDER BY s.rowid`, action.ID, action.Generation, action.Digest[:])
 	if err != nil {
 		return out, err
@@ -57,7 +59,8 @@
 		key := OperatorStepKey{Action: action}
 		var phase string
 		var raw []byte
-		if err := rows.Scan(&key.Kind, &key.Identity, &phase, &key.Version, &key.Owner, &raw); err != nil {
+		var at int64
+		if err := rows.Scan(&key.Kind, &key.Identity, &phase, &key.Version, &key.Owner, &at, &raw); err != nil {
 			return out, err
 		}
 		switch {
@@ -87,6 +90,15 @@
 				return OperatorFinishJournal{}, ErrOperatorConflict
 			}
 			out.PRPending = phase == "reserved" && key.Version == 2
+			out.PRStartedAt, out.PRVersion = at, key.Version
+		case key.Kind == "record":
+			if key.Version == 3 && key.Owner == out.PushKey.Owner && key.Identity == out.Push {
+				var receipt OperatorFinishRecordReceipt
+				if json.Unmarshal(raw, &receipt) != nil {
+					return OperatorFinishJournal{}, ErrOperatorConflict
+				}
+				out.RecordRef = receipt.Ref
+			}
 		case phase == "reserved":
 			out.OpenCheck = true
 		default:
--- a/host/store/operator_finish_record.go
+++ b/host/store/operator_finish_record.go
@@ -0,0 +1,104 @@
+package store
+
+import (
+	"bytes"
+	"context"
+	"crypto/sha256"
+	"encoding/hex"
+	"encoding/json"
+
+	"github.com/sunholo-data/ailang-world/host/approval"
+)
+
+// OperatorFinishDispatch binds the exact observed PR to the action, its key
+// gesture, push receipt and outbound start. Only the runner adds Previous.
+type OperatorFinishDispatch struct {
+	Action, Digest, Owner, Approver, Decision, Request, Scope, Previous string
+	Generation, ApprovedAt, StartedAt, ExpiresAt, PRVersion             int64
+	PR                                                                  OperatorFinishPR
+	Push                                                                OperatorFinishPushed
+}
+
+type OperatorFinishRecordReceipt struct {
+	Dispatch OperatorFinishDispatch
+	Ref      string // Set only after both world heads have been read back.
+}
+
+func (c *Credentials) NextOperatorFinishRecord(ctx context.Context, now int64) (OperatorActionRow, error) {
+	if err := c.operatorAccess(ctx); err != nil {
+		return OperatorActionRow{}, err
+	}
+	return scanOperatorAction(c.db.QueryRowContext(ctx, `SELECT `+operatorColumns+` FROM operator_actions a
+		WHERE a.kind='finish' AND a.state='awaiting-pr-confirmation'
+		AND EXISTS (SELECT 1 FROM operator_action_steps p
+			JOIN operator_action_steps v ON v.action_id=a.id AND v.kind='v3-card' AND v.identity=a.v3_id AND v.owner=a.owner
+			WHERE p.action_id=a.id AND p.kind='pull-request' AND p.phase='observed' AND p.owner=a.owner
+			AND (p.version=3 OR (p.version=2 AND json_extract(v.receipt,'$.expiresAt')>?))
+			AND NOT EXISTS (SELECT 1 FROM operator_action_steps r WHERE r.action_id=a.id AND r.kind='record'
+				AND r.identity=p.identity AND r.version=3 AND r.owner=a.owner))
+		ORDER BY a.created_at,a.id LIMIT 1`, now))
+}
+
+// ReadOperatorFinishDispatch supplies facts from the journal and original key
+// decision. Callers still verify the artifact and the world decision.
+func (c *Credentials) ReadOperatorFinishDispatch(ctx context.Context, row OperatorActionRow, now int64) (
+	OperatorFinishDispatch, OperatorStepKey, OperatorFinishCard, VerbRequestRow, error) {
+	cas := OperatorCAS{ID: row.ID, Digest: [32]byte(row.Digest), Generation: row.Generation}
+	j, err := c.ReadOperatorFinishJournal(ctx, cas)
+	key := OperatorStepKey{Action: cas, Kind: "record", Identity: j.Push, Owner: row.Owner}
+	var empty OperatorFinishDispatch
+	var card OperatorFinishCard
+	var v VerbRequestRow
+	bad := func() (OperatorFinishDispatch, OperatorStepKey, OperatorFinishCard, VerbRequestRow, error) {
+		return empty, key, card, v, ErrOperatorConflict
+	}
+	if err != nil || row.State != "awaiting-pr-confirmation" || j.PushPhase != "observed" ||
+		j.PushKey.Version != 3 || j.PushKey.Owner != row.Owner || j.PR.ID == "" ||
+		(j.PRVersion != 3 && j.PRVersion != 2) {
+		return bad()
+	}
+	card, err = c.OperatorFinishCard(ctx, cas)
+	if err != nil || j.Commit.SHA != card.SHA || j.Pushed.SHA != card.SHA {
+		return bad()
+	}
+	r, err := approval.DecodeVerb(card.Bytes)
+	if err != nil {
+		return bad()
+	}
+	v, ok, err := c.VerbRequest(ctx, card.Request)
+	digest := sha256.Sum256(card.Bytes)
+	if err != nil || !ok || v.Outcome != VerbOutcomeApproved || v.ApprovedBy == "" || v.DecisionRef == "" ||
+		key.Identity != card.Request+"@"+v.DecisionRef || v.EpisodeID != row.Episode ||
+		!bytes.Equal(v.Request, card.Bytes) || v.Digest != hex.EncodeToString(digest[:]) || card.Digest != v.Digest ||
+		card.Challenge != v.Challenge || card.ExpiresAt != v.ExpiresAt ||
+		v.ConsumedAt < card.CreatedAt || j.PRStartedAt < v.ConsumedAt || j.PRStartedAt >= card.ExpiresAt ||
+		j.PRStartedAt > now || (j.PRVersion == 2 && now >= card.ExpiresAt) {
+		return bad()
+	}
+	return OperatorFinishDispatch{Action: row.ID, Digest: hex.EncodeToString(row.Digest), Owner: row.Owner,
+		Approver: v.ApprovedBy, Decision: v.DecisionRef, Request: card.Request, Scope: r.Scope,
+		Generation: row.Generation, ApprovedAt: v.ConsumedAt, StartedAt: j.PRStartedAt,
+		ExpiresAt: card.ExpiresAt, PRVersion: j.PRVersion, PR: j.PR, Push: j.Pushed}, key, card, v, nil
+}
+
+// AdvanceOperatorFinishRecord pins verified dispatch evidence at v2. After
+// read-back v3 carries the same evidence and the one world record reference.
+func (c *Credentials) AdvanceOperatorFinishRecord(ctx context.Context, key OperatorStepKey,
+	receipt OperatorFinishRecordReceipt, current []byte, now int64) error {
+	if err := c.operatorAccess(ctx); err != nil {
+		return err
+	}
+	raw, err := json.Marshal(receipt)
+	if err != nil {
+		return err
+	}
+	res, err := c.db.ExecContext(ctx, `INSERT INTO operator_action_steps(kind,identity,action_id,phase,version,owner,created_at,receipt)
+		SELECT 'record',?,id,'observed',2,owner,?,? FROM operator_actions
+		WHERE id=? AND digest=? AND generation=? AND owner=? AND state='awaiting-pr-confirmation'
+		AND (? IS NULL OR EXISTS(SELECT 1 FROM operator_action_steps r
+			WHERE r.kind='record' AND r.identity=? AND r.action_id=operator_actions.id))
+		ON CONFLICT(kind,identity) DO UPDATE SET version=3,receipt=excluded.receipt
+		WHERE action_id=excluded.action_id AND owner=excluded.owner AND phase='observed' AND version=2 AND receipt=?`,
+		key.Identity, now, raw, key.Action.ID, key.Action.Digest[:], key.Action.Generation, key.Owner, current, key.Identity, current)
+	return operatorChangedOne(res, err)
+}
--- a/host/store/operator_finish_remote.go
+++ b/host/store/operator_finish_remote.go
@@ -112,6 +112,9 @@
 		case "MERGED":
 			line += " (merged)"
 		}
+		if j.RecordRef != "" {
+			line += "; finish recorded"
+		}
 		return line
 	case j.PRPending:
 		return line + "pull request dispatched; outcome unproven, checking GitHub without another create"
--- a/host/store/store.go
+++ b/host/store/store.go
@@ -616,16 +616,20 @@
 		return err
 	}
 	defer func() { _ = tx.Rollback() }()
-	_, err = tx.ExecContext(ctx,
+	if err := putObjectTx(ctx, tx, o); err != nil {
+		return fmt.Errorf("store: put object %q: %w", o.Hash.String(), err)
+	}
+	return s.finishDurable(ctx, "put object", tx)
+}
+
+func putObjectTx(ctx context.Context, tx *sql.Tx, o Object) error {
+	_, err := tx.ExecContext(ctx,
 		`INSERT OR IGNORE INTO objects
 			(hash_ref, interface_hash_ref, semantic_id, provenance, payload)
 		 VALUES (?, ?, ?, ?, ?);`,
 		o.Hash.String(), o.InterfaceHash.String(), o.SemanticID, o.Provenance, o.Payload,
 	)
-	if err != nil {
-		return fmt.Errorf("store: put object %q: %w", o.Hash.String(), err)
-	}
-	return s.finishDurable(ctx, "put object", tx)
+	return err
 }
 
 // GetObject loads an immutable object by its HashRef. It returns (Object{}, nil,
````




## Round 2 (iteration 460) — M4

### R2.1 Measurements and provenance

M4 is incremental against **`97981f54d6d671fff7d7174a240ff5f8851d9d2f`**, on `sprint/world-iter459-row243-v4s11c`. The iteration 459 judge scored that head FAIL 62. The scope is the Next paragraph of origin/dev's mission-log entry 459. The planner and executor lane is `codex:gpt-6.2-sol` (`recipe codex:gpt-6.2-sol declared:planner-lane-default-pin`). M1–M3 are committed.

The stage is `$HOME/.ailang/state/world-iter460/plan-scratch/st-M4`. It is a full `git archive 97981f54` plus the M4 patch. The table uses `git diff -M --numstat` on archived trees (`--no-index` for stage reads) with the product scope `cmd host docs app`.

| Comparison | Files | Added | Deleted | Changed |
|---|---:|---:|---:|---:|
| `63c88ded..97981f54` | 24 | 1,276 | 122 | 1,398 |
| `97981f54..st-M4` | 6 | 412 | 24 | **436 / 550** |
| `63c88ded..st-M4` | 26 | 1,660 | 118 | **1,778** |

The unfiltered M4 archive diff is also 436 lines. The unfiltered cumulative archive diff is 7,050 lines including the two committed round-1 plan files (5,272 lines). The round-2 plan edits are separate artifacts. The M4 product commit can reproduce the incremental figure with `git diff -M --numstat 97981f54 HEAD -- cmd host docs app`. The cumulative base is `63c88ded5b01ab5830d3e7728d46639e9cafe60e`. The controller confirmed that `git diff 63c88ded origin/dev -- cmd host docs app` is empty.

| M4 product file | Added | Deleted |
|---|---:|---:|
| `cmd/ailang-worldd/episode_finish_dispatch_test.go` | 2 | 0 |
| `cmd/ailang-worldd/operator_finish_record_guards_test.go` | 274 | 0 |
| `cmd/ailang-worldd/operator_finish_record_test.go` | 13 | 1 |
| `host/daemon/episode_finish.go` | 18 | 20 |
| `host/daemon/episode_finish_round2_test.go` | 97 | 0 |
| `host/store/episode_finish_record_test.go` | 8 | 3 |

#### Production census

`callers.sh rt-before st-M4 M4` checked the full round-1 census. Counts below are production caller sites, excluding declarations and tests.

| Inventory | 97981f54 | M4 |
|---|---:|---:|
| Terminal record and observed record POST | 1 + 1 | 1 + 1 |
| Private finish handler and runner record turn | 1 + 1 | 1 + 1 |
| Dispatch reads, receipt advance, atomic finish commit | 2 / 1 / 1 | 2 / 1 / 1 |
| V3 put and consume | 2 / 1 | 2 / 1 |
| RecheckVerb and liveRunner | 2 / 9 | 2 / 9 |
| Detach, terminal revoke call sites in `revoke()` census, finishRevoke seam | 2 / 2 / 1 | 2 / 2 / 1 |
| Direct subprocess and context-root sites | 86 | 86 |
| Isolated/output wrappers | 4 | 4 |

The census found one changed production file and zero added production test hooks. A synthetic file makes the caller counters reach one for both `PutVerbRequest` and `record-observed`; an isolated change makes the production-file count reach one; an injected hook line reaches one. The new child witness calls the existing scrubbed and bounded `checkrun.RunOutput` entry. The diff adds zero direct `exec.Command` or context-root sites. `.github/workflows/ci.yml` has 9 `go test` textual hits as a CI grep control.

The operator-action schema introduced in credentials version 10 is intact. Both input commits already have credentials `user_version` 11 for standing allowances and the draw ledger (`host/store/credentials.go:44–52`). M4 changes zero migrations, schema files, operator-action states or transitions, `.ail` files, or served assets. It restores a host-side registry admission check using the current transaction. The attended PR #745 file `host/store/operator_actions.go` is outside the diff.

### R2.4 Acceptance and timings

Sandbox stage gates run gofmt, Go build, native and Linux vet, test compile, pinned `verify_ail.sh`, whole `host/verifygate`, semantic-share and its refusal arms, the caller census, and fast acceptance. Whole `host/verifygate` passed by fail set (163.438 s, empty set on both trees). Semantic-share arms passed 10/10. Whole `host/surfacepage` retained the empty fail set. Fast uses isolated AILANG state and cache for every leg.

The canonical listener-backed finish route, Chrome fixtures and broker subprocess-site test are **UNINFORMATIVE UNDER SANDBOX**. The outside commands below run before the executor is eligible to start. The parent `-run` for route mutants is intentional because the parent performs signed card, push and PR setup chronologically. The mutation parser insists on the full named failing row and its assertion text after a passing unmodified control and a test compile. Each exact judge anchor has one occurrence on `97981f54` and one on the stage, with the original byte window and grep line verified in `anchors.log`.

````bash
/bin/bash -c '
S="$HOME/.ailang/state/world-iter460/plan-scratch"
T="$S/st-M4"
/bin/bash "$S/outside.sh" "$T" M4 focused
/bin/bash "$S/outside.sh" "$T" M4 chrome
/bin/bash "$S/outside.sh" "$T" M4 whole
'
````

The focused command includes plain focused names, paired focused race, sticky-parent repetition, named mutants, whole verifygate and the broker subprocess-site test. For separate named-mutant dispatch, use `/bin/bash "$S/named-mutants.sh" "$T" "$S/outside-mutants-M4-$(date +%s)" M4` in Bash. `OUTSIDE_SKIP_NAMED=1` on focused runs is reserved for this separate run. Each listener-dependent mutant's underlying command is `go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/`, with the pins and isolated state from `env.sh`. The sandbox rehearsal substitutes an in-memory HTTP transport only in `rt-shadow`. That exercised the real mux, signed fixtures, local bare git and the child lock guard under a 1777 parent. Its results are fixture diagnostics. The actual listener-backed verdicts remain PENDING-OUTSIDE.

**PENDING — controller to measure** against iteration 459's pristine fail sets in `$HOME/.ailang/state/world-iter459/base/`, with the pinned exports and isolated directories in `env.sh`. `outside.sh ... M4 whole` executes these exact Go commands and compares the package-qualified fail sets:

````bash
go test -count=1 -timeout 45m ./cmd/ailang-worldd/
go test -count=1 -timeout 45m ./host/daemon/
go test -count=1 -race -timeout 45m ./host/daemon/
````

Commit-time guards outside run `go test -count=1 -timeout 20m ./host/verifygate/ ./host/broker/` by fail set, plus `go test -count=1 -timeout 10m -run '^TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential$' ./host/broker/`, and both semantic-share scripts. Keep the controller's known reds as baseline evidence. All cmd race legs pass the existing `CMD_SKIP` regex for the 11 real-binary e2e reds.

#### Race, limit 10 s added per package

Each `TestFinishProductionGHIdentity/pulls-plural` and `TestFinishProductionGHIdentity/create/pulls-plural` printed **0.01 / 0.01 / 0.01 s**. Paired parent timings before→after were 0.44→0.43, 0.41→0.42, and 1.09→0.84 s (positive added sum 0.00 / 0.01 / 0.00 s). Before→after load readings were `3.69 4.14 3.71`→`7.41 4.98 4.03`, `8.57 5.44 4.22`→`8.60 5.50 4.25`, and `9.11 5.65 4.31`→`10.39 5.97 4.43`.

`TestEpisodeFinishTerminalApprovalReuse` took **0.09 / 0.09 / 0.10 s** added (absent on 97981f54). Its `unexpected-action`, `unexpected-evidence`, `pr-failed` and `ambiguous` subtests each printed **0.00 / 0.00 / 0.00 s**. Before→after loads were `7.12 5.00 4.04`→`8.97 5.46 4.22`, `8.60 5.50 4.25`→`9.11 5.65 4.31`, and `9.96 5.96 4.43`→`9.96 5.96 4.43`.

Every new cmd route row in R2.5, including `TestOperatorFinishRouteWorker/pr/record-observed/superseded-approval`, is **PENDING-OUTSIDE** for race. The live added cmd package total is pending. Reproduce with `/bin/bash "$S/accept.sh" "$T" M4 outside-race`. It executes paired `go test -v -count=1 -timeout 10m -race -skip "$CMD_SKIP" ./cmd/ailang-worldd/ -run '^(TestOperatorFinishRouteWorker|TestFinishProductionGHIdentity)$'`, measures each new row, prints all uptimes and uses the minimum of three added differences. The same script records the paired daemon named leg. The proc-lock child uses `GORACE=atexit_sleep_ms=0`.

### R2.5 Fix, terminal audit and survivor evidence

**B1.** At `97981f54:host/daemon/episode_finish.go:237–242`, the handler computed the used-head name only for `done`. The guarded lookup skipped consumed approvals for all three other terminal outcomes. After a done record, a replay therefore returned HTTP 200 and moved the episode head. M4 computes the name for every validated outcome at `host/daemon/episode_finish.go:237`. The lookup and existing terminal HTTP 409 text run at lines 248–257. Lines 287–290 supply the used-head name to the transaction only for `done`. The operator sees the original 409 remedy with the done record still in the episode report.

The byte-identical existing `TestEpisodeFinishRecordReuseAndSingleUse` passed at 63c88ded, failed at 97981f54 with `episode_finish_m3_test.go:66: record push-failed: 200 want 409`, and passed on M4. Its existing `done` and `push-failed` replay rows preserve the done head and its separate approval can record a fix-up. The new terminal row covers the missing `pr-failed` and `ambiguous` replay cases with exact 409, same used and episode heads, and same world DB bytes. Those two rows also passed when copied onto a pristine 63c88ded archive with only the round-2-specific Action/Evidence refusal fixture omitted for the older struct. The unchanged `TestEpisodeFinishOperatorProofAC11` confirms all three non-done outcomes accept on an unused approval before the first done.

**Rest of the terminal diff.** The proof helper continues binding terminal proof phase, hash, permissions and current expiry. The optional Action/Evidence JSON fields added by M3a return 403 on a terminal request before proof consumption (one new row per field). The used-head and episode-head writes are atomic with the immutable record. The episode predecessor CAS adds conflict protection if the head has moved. The PR parser's deliberate M2 change admits ASCII owner/repo casing and requires literal github.com, exact `/pull/` with a canonical positive number and no suffix. Existing terminal argv, scope, predecessor, report, detach/revoke ordering, proof, reuse and rerun tests stay in the selectors. No further terminal regression appeared in the focused terminal audit.

`^TestEpisodeFinish` plus the cmd PR identity/argv witnesses produced **32 cmd passes, 0 fails** on each of 63c88ded, 97981f54 and M4. Daemon terminal tests produced **7 passes** on 63c88ded, **6 passes and only B1 red** on 97981f54, and **8 passes** on M4 including the new four-row terminal test. The full stem inventory follows below. It starts from `git diff --name-only 63c88ded 97981f54 -- cmd host docs app` (24 paths), cross-checks M3a with `git diff --name-only 032a1609 97981f54`, and adds the six M4 paths. It checks CamelCase test names, matching test files, the enclosing finish families and surface-operator neighbours. The selector expressly includes `TestEpisodeFinishRecordReuseAndSingleUse`. 

#### Refusal witnesses

For route refusals, the signed route fixture reads the actual stored version-2 step and sends the captured request through the same operator-proof writer and real daemon mux. It compares the world and credentials database bytes, action and card rows, receipts, local and bare refs, fake GitHub read and write logs, push log and exact POST delta. A refusal can consume its own one-shot proof. The terminal evidence refusal happens before that consumption. Synthetic competing state is prepared before each comparison.

The revoked-approver and different-approver rows isolate the daemon from any prior runner refusal. The latter substitutes a valid second enrolled signer's signature over the very same digest/challenge/expiry and retains the original recorded approver and linked world decision. The supersession row removes the prior approval authority with a valid migrated superseded row. The scope-clock row uses a later signed card deadline and sets the journal and v2 receipt's dispatch time at the unchanged world scope's exact expiry. It asserts the dispatch-receipt 403 reason. Removing the first scope gate leaves the downstream decision-scope check returning the separate 403 reason, so the row pins the earlier behavioural refusal even in that overlap.

The stale pre-POST row has v2 evidence already durable and requires `ErrOperatorRunner` with zero POSTs. The stale receipt writer follows the deliberately lost successful reply in the existing case. It refuses the stale writer after real read-back with no v3 change and zero additional POSTs, then the live runner completes the original assertions. The POST lock row re-executes the existing S11b push child as the caller enters the POST, expects the independent episode lock open to return `EWOULDBLOCK`, and deliberately returns 502 before the mux commit. It checks unchanged durable evidence and one attempt. The stale receipt CAS compares distinct valid JSON encodings byte-for-byte using the real store writer. Dispatch tests use the exact journal with either a stale row state supplied to the reader or a different real base SHA in the push receipt.

For mismatching used records, one pre-existing typed object is seeded into the migrated temporary world and only its used head is set. The daemon must return 409 with the PR link and leave the episode head absent. Publishing that same mismatching ref on both heads exercises the runner's read-back refusal without a POST. The reply-ref row forwards a real successful POST and alters only the response's record reference. It compares the full snapshot after the actual daemon effect and asserts the runner leaves the v2 receipt unchanged. Clearing the test's heads restores the original lost-reply scenario.

The `/pulls/N` view and create rows reuse the fake `gh` there already. The list JSON matches the fields parsed by `ViewPR` in `episode_finish_dispatch.go`, and create returns one line of URL as `CreatePR` already parses. Both assert the refusal with the expected single argv trace. No new test creates a Git commit directly. The enclosing route keeps its existing explicit Git identity, pinned subprocess environment, local bare fixture and logical clock.

#### Existing tests and helpers edited

| File | Added coverage |
|---|---|
| `episode_finish_dispatch_test.go` | Two `pulls-plural` rows, existing identity, create and argv expectations intact. |
| `operator_finish_record_test.go` | Captures the original no-send v2 POST and adds the stale-writer assertion to the existing lost-reply sequence. |
| `operator_finish_record_guards_test.go` | Adds focused daemon, runner and store refusals inside `TestOperatorFinishRouteWorker`. |
| `episode_finish_round2_test.go` | Adds missing terminal replay rows and Action/Evidence refusal rows through the recorder mux. |
| `episode_finish_record_test.go` (store) | Adds repair with a foreign used head. Asserts CAS conflict, unchanged heads and no inserted object. |

#### M4 dispositions

| Judge survivor | Exact anchor at 97981f54 | Exact failing row | Disposition |
|---|---|---|---|
| `j459-recheck-dropped` | `host/daemon/episode_finish_record.go:70` | `TestOperatorFinishRouteWorker/pr/record-observed/revoked-approver` | **PENDING-OUTSIDE** |
| `j459-approver-match-dropped` | `host/daemon/episode_finish_record.go:70` | `TestOperatorFinishRouteWorker/pr/record-observed/different-approver` | **PENDING-OUTSIDE** |
| `j459-runner-liverunner-prepost-dropped` | `cmd/ailang-worldd/operator_finish_record.go:138` | `TestOperatorFinishRouteWorker/pr/record-observed/stale-before-post` | **PENDING-OUTSIDE** |
| `j459-runner-liverunner-write-dropped` | `cmd/ailang-worldd/operator_finish_record.go:99` | `TestOperatorFinishRouteWorker/pr/record-observed/lost-reply-once/stale-receipt-writer` | **PENDING-OUTSIDE** |
| `j459-runner-lock-released` | `cmd/ailang-worldd/operator_finish_record.go:36` | `TestOperatorFinishRouteWorker/pr/record-observed/episode-lock-at-post` | **PENDING-OUTSIDE** |
| `j459-advance-receipt-cas-dropped` | `host/store/operator_finish_record.go:101` | `TestOperatorFinishRouteWorker/pr/record-observed/stale-receipt-cas` | **PENDING-OUTSIDE** |
| `j459-daemon-matches-observed-dropped` | `host/daemon/episode_finish.go:264` | `TestOperatorFinishRouteWorker/pr/record-observed/mismatching-used-record` | **PENDING-OUTSIDE** |
| `j459-tx-repair-expect-any` | `host/store/episode_finish_record.go:38` | `TestCommitFinishRecord/repair-foreign-used` | **KILLED in sandbox** |
| `j459-verify-outcome-done-dropped` | `host/daemon/episode_finish_record.go:60` | `TestOperatorFinishRouteWorker/pr/record-observed/non-done-outcome` | **PENDING-OUTSIDE** |
| `j459-runner-readback-match-dropped` | `cmd/ailang-worldd/operator_finish_record.go:89` | `TestOperatorFinishRouteWorker/pr/record-observed/mismatching-used-record/runner-readback` | **PENDING-OUTSIDE** |
| `j459-runner-ref-output-dropped` | `cmd/ailang-worldd/operator_finish_record.go:147` | `TestOperatorFinishRouteWorker/pr/record-observed/reply-ref-mismatch` | **PENDING-OUTSIDE** |
| `j459-daemon-nonobserved-evidence-allowed` | `host/daemon/episode_finish.go:175` | `TestEpisodeFinishTerminalApprovalReuse/unexpected-action` | **KILLED in sandbox** |
| `j459-runner-dispatch-state-dropped` | `host/store/operator_finish_record.go:55` | `TestOperatorFinishRouteWorker/pr/record-observed/dispatch-row-state` | **PENDING-OUTSIDE** |
| `j459-runner-pushsha-card-dropped` | `host/store/operator_finish_record.go:61` | `TestOperatorFinishRouteWorker/pr/record-observed/dispatch-push-sha` | **PENDING-OUTSIDE** |
| `j459-url-pulls-plural` | `host/store/operator_finish_remote.go:78` | `TestFinishProductionGHIdentity/pulls-plural` | **KILLED in sandbox** |
| `j459-startedat-ge-scope-expiry` | `host/daemon/episode_finish_record.go:58` | `TestOperatorFinishRouteWorker/pr/record-observed/scope-expiry` | **PENDING-OUTSIDE** |

The judge's positive store control `j459-tx-episode-cas-dropped` fires at `TestCommitFinishRecord/old-with-newer-head`. Both directions of the B1 contract have firing mutants: `m4-terminal-used-lookup-done-only` regresses the unchanged reproducer, and `m4-terminal-non-done-consumes` makes `TestEpisodeFinishOperatorProofAC11` fail. The changed diagnostic control `j459-ctl-must-live-opmsg` survived. The capacity-only control `j459-ctl-must-live-capacity` is PENDING-OUTSIDE and must survive the unmodified live listener route.

Ledger `$S/rt-named-final/ledger` and per-mutant logs record unique checked anchors, hash changes, compile controls and exact failing tests. Summary is 6 sandbox kills (3 of the 16 survivors and 3 must-die pins), 13 surviving-judge rows plus 1 must-live control PENDING-OUTSIDE, 1 measured must-live survivor, zero unexpected. The fixture-only audit log is `$S/rt-shadow-mutations.out`.

````text R2 named ledger
j459-recheck-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/record-observed/revoked-approver go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
j459-approver-match-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/record-observed/different-approver go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
j459-runner-liverunner-prepost-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/record-observed/stale-before-post go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
j459-runner-liverunner-write-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/record-observed/lost-reply-once/stale-receipt-writer go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
j459-runner-lock-released PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/record-observed/episode-lock-at-post go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
j459-advance-receipt-cas-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/record-observed/stale-receipt-cas go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
j459-daemon-matches-observed-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/record-observed/mismatching-used-record go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
j459-tx-repair-expect-any KILLED TestCommitFinishRecord/repair-foreign-used
j459-verify-outcome-done-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/record-observed/non-done-outcome go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
j459-runner-readback-match-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/record-observed/mismatching-used-record/runner-readback go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
j459-runner-ref-output-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/record-observed/reply-ref-mismatch go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
j459-daemon-nonobserved-evidence-allowed KILLED TestEpisodeFinishTerminalApprovalReuse/unexpected-action
j459-runner-dispatch-state-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/record-observed/dispatch-row-state go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
j459-runner-pushsha-card-dropped PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/record-observed/dispatch-push-sha go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
j459-url-pulls-plural KILLED TestFinishProductionGHIdentity/pulls-plural
j459-startedat-ge-scope-expiry PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/record-observed/scope-expiry go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
j459-ctl-must-live-opmsg SURVIVED TestCommitFinishRecord/repair-foreign-used (must-live)
j459-ctl-must-live-capacity PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/record-observed/lost-reply-once (must-live) go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
j459-tx-episode-cas-dropped KILLED TestCommitFinishRecord/old-with-newer-head
m4-terminal-used-lookup-done-only KILLED TestEpisodeFinishRecordReuseAndSingleUse
m4-terminal-non-done-consumes KILLED TestEpisodeFinishOperatorProofAC11
UNEXPECTED 0
MUTANT_TREE_RESTORED
ALL_DONE
````

#### Stem and pinned-reader inventory

The complete mechanical selector inventory is below. FAST cmd, daemon and store names use the in-sandbox selectors. The standalone push lock child skips without its sentinel arguments and the route invokes it as a subprocess for the actual witness. Stage-only additions are listed next to their parent tests. Exact source-file-to-stem mapping is in `$S/stem-inventory.log`; `selectors.sh` also retains the original approved asset, golden-file and QUICKSTART reader selectors.

````text R2 stem-matched names
STEM cmd/ailang-worldd FAST TestAwaitVerbConfirmationEnds
STEM cmd/ailang-worldd FAST TestCanonicalFinishArgv
STEM cmd/ailang-worldd FAST TestEpisodeFinishApprovalReuse
STEM cmd/ailang-worldd FAST TestEpisodeFinishAttributionCommitDryRunAC5AC6
STEM cmd/ailang-worldd FAST TestEpisodeFinishBytesAC8
STEM cmd/ailang-worldd FAST TestEpisodeFinishChangeBaseNewestFirstParent
STEM cmd/ailang-worldd FAST TestEpisodeFinishChecksAC3
STEM cmd/ailang-worldd FAST TestEpisodeFinishCredentialsMismatch
STEM cmd/ailang-worldd FAST TestEpisodeFinishDeclineAC7
STEM cmd/ailang-worldd FAST TestEpisodeFinishDetachAfterRecord
STEM cmd/ailang-worldd FAST TestEpisodeFinishDetachedPushFailedRefuses
STEM cmd/ailang-worldd FAST TestEpisodeFinishDispatchAC9AC11AC12
STEM cmd/ailang-worldd FAST TestEpisodeFinishFenceAC1
STEM cmd/ailang-worldd FAST TestEpisodeFinishFinishedRerun
STEM cmd/ailang-worldd FAST TestEpisodeFinishFixupBranchMovedRefuses
STEM cmd/ailang-worldd FAST TestEpisodeFinishFixupKilledAfterCommitNotFinished
STEM cmd/ailang-worldd FAST TestEpisodeFinishFixupReattach
STEM cmd/ailang-worldd FAST TestEpisodeFinishFixupRound
STEM cmd/ailang-worldd FAST TestEpisodeFinishHelp
STEM cmd/ailang-worldd FAST TestEpisodeFinishInfersPresetFromStartRecord
STEM cmd/ailang-worldd FAST TestEpisodeFinishOutcomesAC10
STEM cmd/ailang-worldd FAST TestEpisodeFinishProtected
STEM cmd/ailang-worldd FAST TestEpisodeFinishRecordFailureKeepsSession
STEM cmd/ailang-worldd FAST TestEpisodeFinishRerunAC10
STEM cmd/ailang-worldd FAST TestEpisodeFinishResumeAC13
STEM cmd/ailang-worldd FAST TestEpisodeFinishResumeGuards
STEM cmd/ailang-worldd FAST TestEpisodeFinishReuseTermsEach
STEM cmd/ailang-worldd FAST TestEpisodeFinishRevokeFailureF10
STEM cmd/ailang-worldd FAST TestEpisodeFinishRevokeRealErrorIsF10
STEM cmd/ailang-worldd FAST TestEpisodeFinishStaleRoundBodyRefused
STEM cmd/ailang-worldd FAST TestEpisodeFinishUnsandboxedAC4
STEM cmd/ailang-worldd FAST TestEpisodeFinishValidationAC2
STEM cmd/ailang-worldd FAST TestFinishConfirmOnSurfaceDispatchesTheNamedDecision
STEM cmd/ailang-worldd FAST TestFinishConfirmOnSurfaceKeepsTheCommit
STEM cmd/ailang-worldd FAST TestFinishConfirmOnSurfaceOpensThePR
STEM cmd/ailang-worldd FAST TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision
STEM cmd/ailang-worldd FAST TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck
STEM cmd/ailang-worldd FAST TestFinishConfirmOnSurfaceRefusesBeforeTheStore
STEM cmd/ailang-worldd FAST TestFinishConfirmOnSurfaceRerunsAndTypedPrompt
STEM cmd/ailang-worldd FAST TestFinishConfirmOnSurfaceResumeReusesTheApproval
STEM cmd/ailang-worldd FAST TestFinishProductionGHArgv
STEM cmd/ailang-worldd FAST TestFinishProductionGHIdentity
STEM cmd/ailang-worldd FAST TestFinishRepository
STEM cmd/ailang-worldd FAST TestFinishVerbRequestFields
STEM cmd/ailang-worldd FAST TestOperatorFinishAuth
STEM cmd/ailang-worldd FAST TestOperatorFinishAuthInstall
STEM cmd/ailang-worldd FAST TestOperatorFinishBodyChecks
STEM cmd/ailang-worldd FAST TestOperatorFinishCaptureBounds
STEM cmd/ailang-worldd FAST TestOperatorFinishChecks
STEM cmd/ailang-worldd FAST TestOperatorFinishConfigReplacement
STEM cmd/ailang-worldd FAST TestOperatorFinishF1
STEM cmd/ailang-worldd FAST TestOperatorFinishJournalOnce
STEM cmd/ailang-worldd FAST TestOperatorFinishManifestCapture
STEM cmd/ailang-worldd FAST TestOperatorFinishNoProof
STEM cmd/ailang-worldd FAST TestOperatorFinishPrep
STEM cmd/ailang-worldd FAST TestOperatorFinishPrepExpiry
STEM cmd/ailang-worldd FAST TestOperatorFinishProofScope
STEM cmd/ailang-worldd FAST TestOperatorFinishPushChildLock
STEM cmd/ailang-worldd FAST TestOperatorFinishReadReplacement
STEM cmd/ailang-worldd FAST TestOperatorFinishReadiness
STEM cmd/ailang-worldd FAST TestOperatorFinishResumeEvidence
STEM cmd/ailang-worldd FAST TestOperatorFinishStale
STEM cmd/ailang-worldd FAST TestOperatorFinishTTYParity
STEM cmd/ailang-worldd FAST TestOperatorFinishToolPins
STEM cmd/ailang-worldd FAST TestOperatorFinishUnsandboxed
STEM cmd/ailang-worldd FAST TestOperatorFinishVerbArgv
STEM cmd/ailang-worldd FAST TestOperatorFinishWorktreeFence
STEM cmd/ailang-worldd FAST TestOperatorFinishWorldEvidence
STEM cmd/ailang-worldd FAST TestPollVerbRequestRechecks
STEM cmd/ailang-worldd FAST TestPutFinishVerbRequestRefusals
STEM cmd/ailang-worldd FAST TestReadBackFinishDecision
STEM cmd/ailang-worldd FAST TestSurfaceCardLinks
STEM cmd/ailang-worldd PENDING-OUTSIDE TestOperatorFinishReadyRoute
STEM cmd/ailang-worldd PENDING-OUTSIDE TestOperatorFinishRouteWorker
STEM cmd/ailang-worldd PENDING-OUTSIDE TestOperatorFinishWalkthroughInChrome
STEM host/daemon FAST TestEpisodeFinishApproveRefusesRecord
STEM host/daemon FAST TestEpisodeFinishAuthorizationPrecedesBody
STEM host/daemon FAST TestEpisodeFinishOperatorProofAC11
STEM host/daemon FAST TestEpisodeFinishOperatorProofExpiryBoundary
STEM host/daemon FAST TestEpisodeFinishRecordRechecksScopeExpiry
STEM host/daemon FAST TestEpisodeFinishRecordReuseAndSingleUse
STEM host/daemon FAST TestEpisodeFinishScopeExpiry
STEM host/daemon FAST TestEpisodeFinishTerminalApprovalReuse
STEM host/daemon FAST TestOperatorFinishLinkedCard
STEM host/daemon FAST TestOperatorLinksProjection
STEM host/daemon FAST TestOperatorReplayConflicts
STEM host/daemon FAST TestOperatorReviewRefusesForgedCatalogue
STEM host/daemon PENDING-OUTSIDE TestOperatorAdmissionHTTP
STEM host/daemon PENDING-OUTSIDE TestOperatorCardAssets
STEM host/daemon PENDING-OUTSIDE TestOperatorConfirmHTTP
STEM host/daemon PENDING-OUTSIDE TestOperatorConfirmProjection
STEM host/daemon PENDING-OUTSIDE TestOperatorConfirmationAdmissionNeighbours
STEM host/daemon PENDING-OUTSIDE TestOperatorFinishAdmission
STEM host/daemon PENDING-OUTSIDE TestOperatorFinishCardRejectsForeignPRLink
STEM host/store FAST TestCommitConflictOnStaleHead
STEM host/store FAST TestCommitFinishRecord
STEM host/store FAST TestCompareAndSetRegistryHead
STEM host/store FAST TestConvertedStoreMethodsM5a
STEM host/store FAST TestConvertedStoreMethodsM5b
STEM host/store FAST TestCredentialsSessionVerbsLeaveAVersion1StoreAlone
STEM host/store FAST TestDefaultCredentialsPathIsBesideTheWorldStore
STEM host/store FAST TestFrozenHeaderRoundTrip
STEM host/store FAST TestLegacyVersionZeroStoreIsRejectedUnmodified
STEM host/store FAST TestMigrateCredentialsFreshStore
STEM host/store FAST TestMigrateCredentialsRefusesTheWorldStoreAsTarget
STEM host/store FAST TestNextOperatorFinishCard
STEM host/store FAST TestNoNewDeadlineFreeStoreReads
STEM host/store FAST TestObjectContentVerificationRejectsMismatch
STEM host/store FAST TestObjectPersistenceRoundTrip
STEM host/store FAST TestOlderCredentialsStoreErrorText
STEM host/store FAST TestOpenCredentialsRefusesAWorldStore
STEM host/store FAST TestOpenRejectsPreJournalLegacyStore
STEM host/store FAST TestOperatorFileStoreReadPins
STEM host/store FAST TestOperatorFileStoreReservePins
STEM host/store FAST TestOperatorFinishCardExpiry
STEM host/store FAST TestOperatorFinishCardLink
STEM host/store FAST TestOperatorFinishCompletedLaunch
STEM host/store FAST TestOperatorFinishLinkedCard
STEM host/store FAST TestOperatorFinishLinkedCardSchema9
STEM host/store FAST TestOperatorFinishPushDispatch
STEM host/store FAST TestOperatorFinishPushReservation
STEM host/store FAST TestOperatorFinishReadiness
STEM host/store FAST TestOperatorFinishRemoteSteps
STEM host/store FAST TestOperatorMintStoreFilesFence
STEM host/store FAST TestOperatorWorktreeStoreRecoveryPins
STEM host/store FAST TestOperatorWorktreeStoreReservePins
STEM host/store FAST TestOverlayStartReadOnOlderStore
STEM host/store FAST TestPreSplitStoreOpenModes
STEM host/store FAST TestRecoverCommitPathDeterministicallyReconcilesUntouchedStore
STEM host/store FAST TestRegistryHeadRoundTrip
STEM host/store FAST TestSqliteXProbeVersionZeroStoreIsLegacy
STEM host/store FAST TestStoreDeadlineGuardDynamic
STEM host/store FAST TestStoreJournalSketchLaws
STEM host/store FAST TestStoreSurfaceTakesContext
STEM host/store FAST TestVerificationCacheKeyIsExactlyThePair
STEM host/store FAST TestVersionOneStoreIsRejectedUnmodifiedByWriterAndReader
STEM host/store FAST TestVersionThreeStoreIsRefusedUnmodified
STEM host/store FAST TestWorldPersistenceRoundTrip
````

Additional pinned readers and runtime witnesses are the exact values in `CMD_QUICKSTART`, `CMD_LOAD`, `CMD_ASSETS`, `DAEMON_QUICKSTART`, `DAEMON_ASSETS`, `STORE_ASSETS`, `BROKER_QUICKSTART` and `APPMANIFEST_QUICKSTART` (Appendix R2). Surfacepage runs whole by fail set. Related finish witnesses include the existing read-back closeout, pre-dispatch proof, fake GitHub argv, ready and draft routes. The exact printed QUICKSTART recorded line is read and checked by `TestOperatorFinishRouteWorker/pr/record-observed`. Chrome runs via `outside.sh … M4 chrome` with isolated temporary profiles. Known real-binary e2es run in the listed whole-package comparisons.

### R2.6 Guards and rehearsal

Bash 3.2.57 rehearsals used `set -u`. Here are the measured status codes. The outside-only legs used the inherited shell rehearsal branches. The commit fence was syntax-checked and its composed acceptance, guard and env scripts were rehearsed separately.

| Script or instrument | Rehearsal |
|---|---|
| `env.sh`, `selectors.sh` | rc 0, source and isolation/selector controls |
| `accept.sh` | rc 0, both fast and rehearsal |
| `gates.sh` | rc 0, local with whole verifygate and semantic arms |
| `snapshot.sh`, `callers.sh`, `numstat.sh` | rc 0, real measurements |
| `outside.sh` | rc 0, Bash rehearsal in focused, whole and chrome modes |
| `named-mutants.sh` | rc 0, 21 IDs, exact fixture controls, restored tree |
| `commit-guards.sh` | rc 0, Bash rehearsal, live broker guards PENDING-OUTSIDE |
| `bounded.py`, `failset.py`, `mutate.py`, `mkpatch.py` | rc 0, timeout wrapper smoke test, firing parser controls, compiled patch |
| `bash commit-M4` | rc 0 via `/bin/bash -n`, whole guard execution PENDING-OUTSIDE |
| `bash apply-r2` | rc 0, `FINAL_APPLY_RC 0` on a fresh archive, `diff -r` rc 0 with empty output, snapshot 6 files / 0 deletes / 6 verified hashes |

Verbatim log `$S/rt-apply-verbatim.log`. Full archive round-trip and the six-file manifest were measured at `$S/rt-apply/run.frwW3F/`.

Exact stem selectors in that rehearsal gave cmd 71 PASS and 1 standalone lock child SKIP, daemon 12 PASS, and store 44 PASS. The 3 cmd and 7 daemon listener/browser names shown above remain PENDING-OUTSIDE.

### R2.7 Executor and commit contract

The controller extracts only the **`bash apply-r2`** block below for M4. It checks the full SHA and clean product paths, extracts the sealed appendix and uses only the system patch command to mutate product files. The rehearsed archive copy and its snapshot are private to plan scratch. The executor writes `$HOME/.ailang/state/world-iter460/snap/M4/` and the controller commits the resulting product files. `STATUS`, `DELETED` and `MANIFEST.sha256` cover the patch files. Both plan artifacts are excluded.

````bash apply-r2
(
set -euo pipefail
export GIT_OPTIONAL_LOCKS=0
B=97981f54d6d671fff7d7174a240ff5f8851d9d2f
WT=/Users/voightkampff/dev/sunholo-data/.wt-world-iter459-row243-v4s11c
STATE="$HOME/.ailang/state/world-iter460"
S="$STATE/plan-scratch"
PLAN="$WT/design_docs/planned/w-world-address-bar-verbs-v4s11c-sprint-plan.md"
MODE=${PLAN_APPLY_MODE:-executor}
test "$(git -C "$WT" rev-parse HEAD)" = "$B"
test -z "$(git -C "$WT" status --porcelain -- cmd host docs app)"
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
    echo "APPLY_REHEARSAL_ROOT $R"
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
for name in accept.sh gates.sh snapshot.sh env.sh selectors.sh callers.sh outside.sh commit-guards.sh named-mutants.sh numstat.sh; do
  fence "bash r2-$name" "$TOOLS/$name"
done
for name in bounded.py failset.py mutate.py mkpatch.py; do
  fence "python r2-$name" "$TOOLS/$name"
done
fence 'json r2-mutants.json' "$TOOLS/mutants.json"
for name in changed-M4 named-mutant-ids.txt; do
  fence "text r2-$name" "$TOOLS/$name"
done
mkdir "$TOOLS/base-tree"
git -C "$WT" archive "$B" | tar -x -C "$TOOLS/base-tree"
fence 'diff M4' "$TOOLS/M4.patch"
(cd "$T" && /usr/bin/patch -p1 -E --dry-run < "$TOOLS/M4.patch") > "$TOOLS/M4.dry-run" 2>&1
if grep -Eiq 'offset|fuzz|FAILED|reject' "$TOOLS/M4.dry-run"; then
  cat "$TOOLS/M4.dry-run"
  exit 1
fi
(cd "$T" && /usr/bin/patch -p1 -E < "$TOOLS/M4.patch")
echo "APPLY_OK M4"
/bin/bash "$TOOLS/accept.sh" "$T" M4 fast
SNAP_BASE="$TOOLS/base-tree" SNAP_PARENT="$SNAPROOT" /bin/bash "$TOOLS/snapshot.sh" "$T" M4
diff -u "$TOOLS/changed-M4" <(awk '{print $2}' "$SNAPROOT/M4/STATUS")
test ! -s "$SNAPROOT/M4/DELETED"
if [ "$MODE" = rehearsal ]; then
  diff -r "$T" "$S/st-M4" > "$R/diff-M4"
  echo "ROUNDTRIP_DIFF_OK M4 full archive"
fi
echo "FINAL_APPLY_RC 0"
)
````

````bash commit-M4
set -euo pipefail
S="$HOME/.ailang/state/world-iter460/plan-scratch"
. "$S/env.sh"
. "$S/selectors.sh"
selectors_for_stage M4
# These exact selector inventories are shared with the outside stage gate.
# In particular, the daemon's named selector must keep the B1 reproducer.
case "$DAEMON_RECORD" in
  *'|TestEpisodeFinishRecordReuseAndSingleUse|'*) ;;
  *) echo "Missing TestEpisodeFinishRecordReuseAndSingleUse from daemon focus"; exit 2;;
esac
L=$(mktemp -d "$S/commit-M4.XXXXXX")
isolate_go "$L"
/bin/bash "$S/accept.sh" "$PWD" M4 outside
/bin/bash "$S/accept.sh" "$PWD" M4 outside-1777
PLAN_REHEARSE=0 /bin/bash "$S/commit-guards.sh" "$PWD" "$L/guards"
````

### R2.8 S11d

All 16 survivor rows fit in M4. S11d retains the terminal action state and separate detach and revoke milestones, then the measured §8 and S11b carries: unproven already-dispatched push status (36-line prior probe), expiry before push dispatch (11-line selector and 19-line expiry CAS seams), definitive push rejection (11-line existing worktree wrapper), successor finish (9-line existing no-path refusal seam), second real runner process and the start-to-PR browser evidence. No round-2 mutant row moves to S11d.

### Appendix R2 — Rebased instruments and compiled patch

The corresponding files in `$HOME/.ailang/state/world-iter460/plan-scratch/` are the controller handoff. The executor extracts the copies below.

````bash r2-env.sh
STATE="$HOME/.ailang/state/world-iter460"
S="$STATE/plan-scratch"
B=97981f54d6d671fff7d7174a240ff5f8851d9d2f
WORKTREE=/Users/voightkampff/dev/sunholo-data/.wt-world-iter459-row243-v4s11c
BASE_FAILSETS="$HOME/.ailang/state/world-iter459/base"
FAILSET_BASE_COMMIT=63c88ded5b01ab5830d3e7728d46639e9cafe60e
export STATE BASE_FAILSETS FAILSET_BASE_COMMIT
export AILANG_BIN="$HOME/.pinned-ailang/v0.64.1/ailang" WORLD_PKG_AILANG_BIN="$HOME/.pinned-ailang/v0.64.1/ailang" WORLD_REQUIRE_SSH_KEYGEN=1
export WORLD_EXEC_NODE=/opt/homebrew/bin/node WORLD_TOOL_AILANG_BIN="$HOME/.pinned-ailang-tools/v0.64.1/ailang"
export GOCACHE="$HOME/.cache/ailang-mission-go"
export GOPROXY=off GIT_OPTIONAL_LOCKS=0
unset GOFLAGS GH_TOKEN GITHUB_TOKEN GH_ENTERPRISE_TOKEN GITHUB_ENTERPRISE_TOKEN GH_CONFIG_DIR GH_HOST WORLD_PASSKEY_RECORD_DIR WORLD_CHROME WORLD_REQUIRE_PASSKEY_BROWSER
export AILANG_STATE_DIR="$S/iso/state" AILANG_CACHE_DIR="$S/iso/cache"

isolate_go() {
  AILANG_STATE_DIR=$(mktemp -d "$1/state.XXXXXX") || return 2
  AILANG_CACHE_DIR=$(mktemp -d "$1/cache.XXXXXX") || return 2
  export AILANG_STATE_DIR AILANG_CACHE_DIR
}
````

````bash r2-selectors.sh
# Exact selection fragments for iteration 460 (row 243 V4 S11). Selectors may be combined with |.
CMD_SKIP='^(TestCLIAgainstSeToolsDaemon|TestCLINoGenesisIsNoWorldHead|TestDemoSeedApprovalPacket|TestDemoSeedEndToEnd|TestDemoSeedManifestReferences|TestDemoSeedProofStage|TestDemoSeedReadTestCheck|TestDemoSeedRejectsToolReportRefusals|TestDemoSeedRosterKindMismatchRefuses|TestDemoSeedWhyNamedLinks|TestMarketingStillRoutes)$'
# The route worker drives issuance (S10b), the read-back (S10c), the expiry and confirm-link rows
# (S10d), runs on newFinishRoute (S10e) and, from S11 M1, the push rows (operator_finish_push_test.go,
# its helper) after the read-back; M3's expired line is read by its expiry rows.
CMD_ROUTE='TestOperatorFinishRouteWorker|TestOperatorFinishReadyRoute'
CMD_M1='TestOperatorFinishPushChildLock'
CMD_M2='TestFinishProductionGHIdentity'
STORE_RECORD_STEMS='TestStoreSurfaceTakesContext|TestObjectPersistenceRoundTrip|TestObjectContentVerificationRejectsMismatch|TestWorldPersistenceRoundTrip|TestFrozenHeaderRoundTrip|TestCommitConflictOnStaleHead|TestRegistryHeadRoundTrip|TestCompareAndSetRegistryHead|TestVerificationCacheKeyIsExactlyThePair'
CMD_FAST='TestOperatorFinishAuth|TestOperatorFinishAuthInstall|TestOperatorFinishToolPins|TestOperatorFinishReadiness|TestReadBackFinishDecision|TestOperatorFinishVerbArgv|TestOperatorFinishBodyChecks|TestOperatorFakePresetEligibility'
DAEMON_FAST='TestDaemonCredentialWriterSites|TestDaemonDependencyAllowlist|TestDaemonCallerInventoryAliasControl'
selectors_for_stage() {
  [ "$1" = M4 ] || return 2
  CMD_NEW="$CMD_M1|$CMD_M2"
  STORE_NEW="|TestOperatorFinishRemoteSteps|$STORE_RECORD_STEMS|TestCommitFinishRecord"
  DAEMON_RECORD="|$DAEMON_EPISODE_M4"
  DAEMON_OUTSIDE="$DAEMON_STEM_OUTSIDE_M4"
}

# S10e's Chrome walkthrough (skipped and counted without WORLD_CHROME, as in CI): counted in the race
# budget at its skip time; run for real only by outside.sh chrome and the named Chrome mutants.
CMD_FINISH_CHROME='TestOperatorFinishWalkthroughInChrome'
# S11 touched cmd files and their stems: operator_finish_runner.go (TestOperatorFinishReadiness),
# operator_finish_auth.go (TestOperatorFinishAuth, ...AuthInstall, ...ToolPins), operator_finish_push.go
# (helpers of CMD_ROUTE), operator_runner.go (CMD_STEM service neighbours), episode_finish_dispatch.go
# (the terminal dispatch's tests, CMD_DISPATCH: finishRemoteRef is extracted from its RemoteHead).
# Kept from S10d/S10e: the operator_finish_card stems (VerbArgv, BodyChecks).
CMD_ADDED='TestOperatorFinishVerbArgv|TestOperatorFinishBodyChecks|TestOperatorFinishReadiness|TestOperatorFinishToolPins'
CMD_DISPATCH='TestEpisodeFinishFenceAC1|TestEpisodeFinishValidationAC2|TestEpisodeFinishChecksAC3|TestEpisodeFinishUnsandboxedAC4|TestEpisodeFinishAttributionCommitDryRunAC5AC6|TestEpisodeFinishHelp|TestEpisodeFinishInfersPresetFromStartRecord|TestEpisodeFinishDeclineAC7|TestEpisodeFinishBytesAC8|TestEpisodeFinishDispatchAC9AC11AC12|TestEpisodeFinishOutcomesAC10|TestFinishRepository|TestEpisodeFinishProtected|TestFinishProductionGHArgv|TestEpisodeFinishRecordFailureKeepsSession|TestEpisodeFinishRevokeFailureF10|TestEpisodeFinishCredentialsMismatch|TestEpisodeFinishResumeAC13|TestEpisodeFinishRerunAC10|TestEpisodeFinishApprovalReuse|TestEpisodeFinishFixupRound|TestEpisodeFinishFinishedRerun|TestEpisodeFinishResumeGuards'
CMD_STEM='TestOperatorFinishAuth|TestOperatorFinishAuthInstall|TestOperatorFinishToolPins|TestOperatorServiceFence|TestOperatorServiceOwnership|TestRunnerPathRefusalClasses|TestOperatorServiceConfig|TestOperatorServicePair|TestOperatorServiceUpgradePairFence|TestOperatorServiceCancelConfirmation|TestOperatorRunnerKernelLock|TestOperatorServiceWriteScope|TestOperatorServiceEnvironment|TestOperatorStatusDisconnected|TestOperatorFlagParity|TestOperatorParsesLikeTheCLI|TestOperatorFinishPrep|TestOperatorCommitReconcile|TestOperatorCommitFailed|TestOperatorFinishChecks|TestOperatorFinishPrepExpiry|TestOperatorFinishJournalOnce|TestReadBackFinishDecision|TestFinishConfirmOnSurfaceRefusesBeforeTheStore|TestEpisodeFinishDetachAfterRecord|TestEpisodeFinishRevokeRealErrorIsF10'
# Every cmd test that reads docs/QUICKSTART.md and needs no real-binary e2e (the row-271 reds and the
# load-sensitive TestOperatorFilesReconcile/TestOperatorWorktreeWindow are run once, see the plan §5.5).
CMD_QUICKSTART='TestProfileInitQuickstartLineMatchesTheCLI|TestQuickstartAttendedStepsBoxMatchesSection9|TestQuickstartRunnerMintRecovery|TestQuickstartSection9FlagsMatchTheCLI|TestQuickstartSection10FlagsMatchTheCLI|TestQuickstartSection11FlagsMatchTheCLI|TestQuickstartSection18CardMatchesThePage|TestQuickstartSection18FlagsMatchTheCLI|TestQuickstartSection19MatchesTheBar|TestQuickstartSection20MatchesTheFinishFlag|TestQuickstartSection22RunsVerbatim|TestQuickstartServiceSectionMatchesTheCLIHelp|TestServeExecFlagsReachTheDaemonConfig|TestWhoamiServiceMessages|TestFinishPromptIsTheGolden'
CMD_CHROME_STEM='TestOperatorFakePresetEligibility'
CMD_CHROME='TestOperatorStartWalkthroughInChrome'
CLI_GUARDS='TestCLICredentialWriterSites|TestSessionRootBudgets|TestOperatorProductionDeadlines'
# host/store: operator_finish.go (TestOperatorFinishCompletedLaunch) and operator_finish_push.go
# (TestOperatorFinishPushReservation, and S11's TestOperatorFinishPushDispatch), plus S10d's lists.
STORE_ADDED='TestOperatorFinishPushDispatch|TestOperatorFinishCardExpiry|TestOperatorFinishPushReservation|TestNextOperatorFinishCard|TestOperatorFinishCardLink|TestOperatorFinishLinkedCard|TestOperatorFinishLinkedCardSchema9|TestPutLinkedVerbRequest|TestOperatorFinishCompletedLaunch'
STORE_STEM='TestCredentialsSchema9VerbRequests|TestConsumeVerbRequest|TestVerbRequestExpiryBoundary|TestPutVerbRequestSupersedes|TestPutVerbRequestGrammarCapPrune|TestVerbRequestsChecks'
STORE_GUARDS='TestProductionContextRoots|TestProductionGoSurface|TestCredentialsMethodsRequireADeadline|TestNoNewDeadlineFreeStoreReads|TestStoreDeadlineGuardDynamic|TestOperatorClaimRace|TestOperatorSchema10|TestOperatorSchema10Constraints|TestOperatorStepGuards'
# host/daemon/surface_operator_read.go has no stem test file: every surface_operator*_test.go test.
DAEMON_ADDED='TestOperatorFinishLinkedCard'
# Every surface_operator*_test.go test (the card, its served asset and its status) except the
# load-sensitive TestOperatorAdmissionHTTP (DAEMON_LOAD, run once outside), and the V3 confirm route.
DAEMON_STEM='TestSurfaceAppRoutes|TestSurfaceScriptRoute|TestSurfacePage|TestApprovalRoutesRefuseForeignHost|TestConfirmPageAssetsServed|TestDecidePageAssets|TestRequestsJSONConfirmationsGolden|TestOperatorReviewRefusesForgedCatalogue|TestOperatorReplayConflicts|TestOperatorLinksProjection|TestOperatorFinishAdmission|TestOperatorCardAssets|TestOperatorConfirmHTTP|TestOperatorConfirmProjection|TestOperatorConfirmationAdmissionNeighbours|TestConfirmPOSTGuards|TestConfirmPOSTRefusesBeforeAnyWrite|TestConfirmPOSTConfirms|TestConfirmPOSTRefusedAtC15|TestConsumeRefusalOperands'
DAEMON_LOAD='TestOperatorAdmissionHTTP'
# S11 touches no host/surfacepage file; kept: the card's tests and the whole package reads QUICKSTART.
SURFACE_STEM='TestOperatorCardStatusDisconnected|TestOperatorCardLinkAllowlist'
DAEMON_QUICKSTART='TestWorkbenchLiveQuickstartControl|TestWorkbenchLiveChromeDrill|TestSeToolsQuickstartPayloadsVerbatim|TestAGUIQuickstartControl|TestMCPQuickstartPayloadsVerbatim|TestQuickstartDecisionPacketSection|TestCommitBudgetAndUncertainReconcile|TestExecStartupRefusalTable|TestWorkspaceExecEpisodeSelectsItsProfile|TestWorkspacePackageCacheCoversLock'
DAEMON_GUARDS='TestDaemonCredentialWriterSites|TestDaemonDependencyAllowlist|TestDaemonCallerInventoryAliasControl'
BROKER_SUBPROCESS='TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential'

# host/worktree/push.go: every test in push_test.go (stem), whole host/worktree in accept outside.
WORKTREE_STEM='TestPushLocalNeverForces|TestPushIsolatedAppliesConfigAndNeverForces|TestPushIsolatedPassesAllowlistedEnv'

CMD_LOAD='TestOperatorFilesReconcile|TestOperatorWorktreeWindow'
# Added Quickstart readers (base inventory in §5.5).
BROKER_QUICKSTART='TestQuickstartSection10ProfilesLoad|TestQuickstartProtectedContract'
APPMANIFEST_QUICKSTART='TestShippedExampleIsValid'
CMD_ASSETS='TestLaunchSharedVectors|TestLaunchArgvFloorGoldens|TestWhyCharacterisedPaths|TestSurfaceIndexValidate|TestConfirmPageShowsTheFinishPromptInChrome'
STORE_ASSETS='TestJournalPayloadGoldenBytes|TestEffectJournalPayloadGoldenBytes|TestSchemaDDLMatchesCanonicalManifest'
DAEMON_ASSETS='TestApprovalRoutesRegistered|TestConfirmRoutesRegistered|TestConfirmationCardServed|TestRequestsJSONConfirmations|TestConfirmationLinksRequireVerifiedEpisodeAndRecordedFinish|TestAGUIGoldenRun|TestAGUIResumeExact|TestPasskeyPageRoutes|TestApprovePageRoutes|TestSurfaceFontRoute|TestSurfaceSecurityHeaders|TestSurfaceVerbOutcomes|TestWorkbenchLiveScriptTag|TestWorkbenchLiveScriptRoute|TestLiveScriptContract|TestWorkbenchSecurityHeaders|TestWorkbenchErrorPageInert|TestWorkbenchStillAllRegions|TestSurfaceFollowChrome|TestSurfaceLiveChrome'

# Mechanical inventory from 63c88ded..97981f54, 032a1609..97981f54 and M4.
CMD_STEM_FAST_M4='TestAwaitVerbConfirmationEnds|TestCanonicalFinishArgv|TestEpisodeFinishApprovalReuse|TestEpisodeFinishAttributionCommitDryRunAC5AC6|TestEpisodeFinishBytesAC8|TestEpisodeFinishChangeBaseNewestFirstParent|TestEpisodeFinishChecksAC3|TestEpisodeFinishCredentialsMismatch|TestEpisodeFinishDeclineAC7|TestEpisodeFinishDetachAfterRecord|TestEpisodeFinishDetachedPushFailedRefuses|TestEpisodeFinishDispatchAC9AC11AC12|TestEpisodeFinishFenceAC1|TestEpisodeFinishFinishedRerun|TestEpisodeFinishFixupBranchMovedRefuses|TestEpisodeFinishFixupKilledAfterCommitNotFinished|TestEpisodeFinishFixupReattach|TestEpisodeFinishFixupRound|TestEpisodeFinishHelp|TestEpisodeFinishInfersPresetFromStartRecord|TestEpisodeFinishOutcomesAC10|TestEpisodeFinishProtected|TestEpisodeFinishRecordFailureKeepsSession|TestEpisodeFinishRerunAC10|TestEpisodeFinishResumeAC13|TestEpisodeFinishResumeGuards|TestEpisodeFinishReuseTermsEach|TestEpisodeFinishRevokeFailureF10|TestEpisodeFinishRevokeRealErrorIsF10|TestEpisodeFinishStaleRoundBodyRefused|TestEpisodeFinishUnsandboxedAC4|TestEpisodeFinishValidationAC2|TestFinishConfirmOnSurfaceDispatchesTheNamedDecision|TestFinishConfirmOnSurfaceKeepsTheCommit|TestFinishConfirmOnSurfaceOpensThePR|TestFinishConfirmOnSurfaceRefusesAnUnrecordedDecision|TestFinishConfirmOnSurfaceRefusesBeforeAnyCheck|TestFinishConfirmOnSurfaceRefusesBeforeTheStore|TestFinishConfirmOnSurfaceRerunsAndTypedPrompt|TestFinishConfirmOnSurfaceResumeReusesTheApproval|TestFinishProductionGHArgv|TestFinishProductionGHIdentity|TestFinishRepository|TestFinishVerbRequestFields|TestOperatorFinishAuth|TestOperatorFinishAuthInstall|TestOperatorFinishBodyChecks|TestOperatorFinishCaptureBounds|TestOperatorFinishChecks|TestOperatorFinishConfigReplacement|TestOperatorFinishF1|TestOperatorFinishJournalOnce|TestOperatorFinishManifestCapture|TestOperatorFinishNoProof|TestOperatorFinishPrep|TestOperatorFinishPrepExpiry|TestOperatorFinishProofScope|TestOperatorFinishPushChildLock|TestOperatorFinishReadReplacement|TestOperatorFinishReadiness|TestOperatorFinishResumeEvidence|TestOperatorFinishStale|TestOperatorFinishTTYParity|TestOperatorFinishToolPins|TestOperatorFinishUnsandboxed|TestOperatorFinishVerbArgv|TestOperatorFinishWorktreeFence|TestOperatorFinishWorldEvidence|TestPollVerbRequestRechecks|TestPutFinishVerbRequestRefusals|TestReadBackFinishDecision|TestSurfaceCardLinks'
CMD_STEM_OUTSIDE_M4='TestOperatorFinishReadyRoute|TestOperatorFinishRouteWorker|TestOperatorFinishWalkthroughInChrome'
DAEMON_STEM_FAST_M4='TestEpisodeFinishApproveRefusesRecord|TestEpisodeFinishAuthorizationPrecedesBody|TestEpisodeFinishOperatorProofAC11|TestEpisodeFinishOperatorProofExpiryBoundary|TestEpisodeFinishRecordRechecksScopeExpiry|TestEpisodeFinishRecordReuseAndSingleUse|TestEpisodeFinishScopeExpiry|TestEpisodeFinishTerminalApprovalReuse|TestOperatorFinishLinkedCard|TestOperatorLinksProjection|TestOperatorReplayConflicts|TestOperatorReviewRefusesForgedCatalogue'
DAEMON_STEM_OUTSIDE_M4='TestOperatorAdmissionHTTP|TestOperatorCardAssets|TestOperatorConfirmHTTP|TestOperatorConfirmProjection|TestOperatorConfirmationAdmissionNeighbours|TestOperatorFinishAdmission|TestOperatorFinishCardRejectsForeignPRLink'
STORE_STEM_FAST_M4='TestCommitConflictOnStaleHead|TestCommitFinishRecord|TestCompareAndSetRegistryHead|TestConvertedStoreMethodsM5a|TestConvertedStoreMethodsM5b|TestCredentialsSessionVerbsLeaveAVersion1StoreAlone|TestDefaultCredentialsPathIsBesideTheWorldStore|TestFrozenHeaderRoundTrip|TestLegacyVersionZeroStoreIsRejectedUnmodified|TestMigrateCredentialsFreshStore|TestMigrateCredentialsRefusesTheWorldStoreAsTarget|TestNextOperatorFinishCard|TestNoNewDeadlineFreeStoreReads|TestObjectContentVerificationRejectsMismatch|TestObjectPersistenceRoundTrip|TestOlderCredentialsStoreErrorText|TestOpenCredentialsRefusesAWorldStore|TestOpenRejectsPreJournalLegacyStore|TestOperatorFileStoreReadPins|TestOperatorFileStoreReservePins|TestOperatorFinishCardExpiry|TestOperatorFinishCardLink|TestOperatorFinishCompletedLaunch|TestOperatorFinishLinkedCard|TestOperatorFinishLinkedCardSchema9|TestOperatorFinishPushDispatch|TestOperatorFinishPushReservation|TestOperatorFinishReadiness|TestOperatorFinishRemoteSteps|TestOperatorMintStoreFilesFence|TestOperatorWorktreeStoreRecoveryPins|TestOperatorWorktreeStoreReservePins|TestOverlayStartReadOnOlderStore|TestPreSplitStoreOpenModes|TestRecoverCommitPathDeterministicallyReconcilesUntouchedStore|TestRegistryHeadRoundTrip|TestSqliteXProbeVersionZeroStoreIsLegacy|TestStoreDeadlineGuardDynamic|TestStoreJournalSketchLaws|TestStoreSurfaceTakesContext|TestVerificationCacheKeyIsExactlyThePair|TestVersionOneStoreIsRejectedUnmodifiedByWriterAndReader|TestVersionThreeStoreIsRefusedUnmodified|TestWorldPersistenceRoundTrip'
STORE_STEM_OUTSIDE_M4=''

DAEMON_EPISODE_M4='TestEpisodeFinishApproveRefusesRecord|TestEpisodeFinishAuthorizationPrecedesBody|TestEpisodeFinishOperatorProofAC11|TestEpisodeFinishOperatorProofExpiryBoundary|TestEpisodeFinishRecordRechecksScopeExpiry|TestEpisodeFinishRecordReuseAndSingleUse|TestEpisodeFinishScopeExpiry|TestEpisodeFinishTerminalApprovalReuse'
CMD_CHROME_M4='TestOperatorStartWalkthroughInChrome|TestOperatorFinishWalkthroughInChrome|TestConfirmPageShowsTheFinishPromptInChrome|TestFinishConfirmOnSurfaceInChrome'
DAEMON_CHROME_M4='TestSurfaceFollowChrome|TestSurfaceLiveChrome|TestWorkbenchLiveChromeDrill'
````

````bash r2-accept.sh
#!/bin/bash
# TREE M4 [fast|outside|outside-race|outside-1777]. S11 (iteration 460). Prints LEG lines and ACCEPT_OK <M> <mode> last.
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
. "$TOOLS/selectors.sh"
T=$(cd "$1" && pwd -P) || exit 2
M=$2 mode=${3:-fast}
selectors_for_stage "$M" || exit 2
root=${REHEARSAL_ROOT:-"$S"}
BASE_TREE=${ACCEPT_BASE_TREE:-"$S/rt-before"}
L=$(mktemp -d "$root/accept.$M.$mode.XXXXXX") || exit 2
export AILANG_STATE_DIR="$L/state" AILANG_CACHE_DIR="$L/cache"
mkdir "$AILANG_STATE_DIR" "$AILANG_CACHE_DIR" "$L/tmp" || exit 2
echo "ACCEPT_LOGS $L"
python3 "$TOOLS/failset.py" --control || exit 2
result=0
note() { printf '%s\n' "$*" | tee -a "$L/legs.txt"; }
named() {
  local tag=$1 pkg=$2 selector=$3 tree=$4 rc=0 parser=0 started name
  shift 4
  isolate_go "$L" || exit 2
  started=$(date +%s)
  { date -u; uptime; } > "$L/$tag.load"
  (cd "$tree" && TMPDIR="${LEG_TMPDIR:-$L/tmp}" python3 "$TOOLS/bounded.py" 680 go test -v -count=1 -timeout 10m "$@" "./$pkg/" -run "^($selector)\$") > "$L/$tag.raw" 2>&1 || rc=$?
  python3 "$TOOLS/failset.py" "$L/$tag.raw" "$rc" "$pkg" > "$L/$tag.fails" 2> "$L/$tag.parser" || parser=$?
  if [ "$parser" -eq 77 ]; then note "LEG $tag UNINFORMATIVE UNDER SANDBOX ($L/$tag.raw)"; [ "$result" -ne 0 ] || result=77; return; fi
  if [ "$parser" -ne 0 ]; then note "LEG $tag INSTRUMENT FAILURE ($L/$tag.raw)"; result=2; return; fi
  if [ "$rc" -ne 0 ]; then note "LEG $tag FAILED $(paste -sd, "$L/$tag.fails")"; result=1; return; fi
  for name in $(printf '%s\n' "$selector" | tr '|' ' '); do
    if [ "$tree" = "$T" ] && ! grep -Fq -- "--- PASS: $name (" "$L/$tag.raw" && ! grep -Fq -- "--- SKIP: $name (" "$L/$tag.raw"; then
      note "LEG $tag INSTRUMENT FAILURE missing named result $name"; result=2
    fi
  done
  note "LEG $tag OK $(( $(date +%s)-started ))s load=[$(tail -1 "$L/$tag.load" | sed 's/.*averages: //')]"
}
# Selected whole legs compare qualified fail sets to the controllers' base.
whole() {
  local tag=$1 pkg=$2 limit=$3 baseline=$4 rc=0
  isolate_go "$L" || exit 2
  (cd "$T" && TMPDIR="$L/tmp" python3 "$TOOLS/bounded.py" 1700 go test -count=1 -timeout "$limit" "./$pkg/") > "$L/$tag.raw" 2>&1 || rc=$?
  python3 "$TOOLS/failset.py" "$L/$tag.raw" "$rc" "$pkg" > "$L/$tag.fails" || { result=2; return; }
  if [ ! -f "$baseline" ]; then note "LEG $tag INSTRUMENT FAILURE missing baseline $baseline"; result=2; return; fi
  comm -13 <(sort -u "$baseline") "$L/$tag.fails" > "$L/$tag.new"
  if [ -s "$L/$tag.new" ]; then note "LEG $tag NEW FAIL SET $(cat "$L/$tag.new")"; result=1
  else note "LEG $tag OK fail-set vs $baseline"; fi
}
compile() {
  local rc=0
  isolate_go "$L" || exit 2
  (cd "$T" && TMPDIR="$L/tmp" python3 "$TOOLS/bounded.py" 450 go test -count=1 -run '^$' ./cmd/ailang-worldd/ ./host/store/ ./host/daemon/ ./host/surfacepage/ ./host/worktree/ ./host/checkrun/) > "$L/compile.raw" 2>&1 || rc=$?
  if [ "$rc" -eq 0 ]; then note "LEG test-compile OK"; else note "LEG test-compile FAILED"; result=1; fi
}
# Paired -race readings: base tree then stage, three readings, decide on the minimum added total.
# A test absent on the base tree counts its whole stage time as added.
budget() {
  local pkg=$1 selector=$2 cap=$3 attempt min sum
  local totals="$L/${pkg##*/}.totals"
  shift 3
  : > "$totals"
  for attempt in 1 2 3; do
    named "${pkg##*/}-race-$attempt-base" "$pkg" "$selector" "$BASE_TREE" -race "$@"
    named "${pkg##*/}-race-$attempt-stage" "$pkg" "$selector" "$T" -race "$@"
    [ "$result" -eq 0 ] || return
    sum=$(awk -v pkg="$pkg" -v sel="^($selector)\$" -v n="$attempt" '
      $1=="---" && $2=="PASS:" && $3 ~ sel { t=$4; gsub(/[()s]/,"",t); if (FILENAME ~ /-base\.raw$/) b[$3]=t; else s[$3]=t }
      END { for (k in s) { d=s[k]-(k in b ? b[k] : 0); if (d<0) d=0; sum+=d
              printf "RACE_TEST %s reading=%s %s base=%.2fs stage=%.2fs added=%.2fs\n", pkg, n, k, (k in b ? b[k] : 0), s[k], d > "/dev/stderr" }
            printf "%.2f\n", sum }' "$L/${pkg##*/}-race-$attempt-base.raw" "$L/${pkg##*/}-race-$attempt-stage.raw" 2>> "$L/legs.txt")
    echo "$sum" >> "$totals"
    grep '^RACE_TEST' "$L/legs.txt" | grep -F "RACE_TEST $pkg reading=$attempt " || true
    note "RACE_READING $pkg reading=$attempt added=${sum}s base_uptime=[$(tail -1 "$L/${pkg##*/}-race-$attempt-base.load")] stage_uptime=[$(tail -1 "$L/${pkg##*/}-race-$attempt-stage.load")]"
  done
  for attempt in 1 2 3; do
    awk -v attempt="$attempt" '$1=="---" && $2=="PASS:" &&
      ($3 ~ /TestOperatorFinishRouteWorker\/pr\/record-observed\// ||
       $3 ~ /TestEpisodeFinishTerminalApprovalReuse\// || $3 ~ /TestFinishProductionGHIdentity.*pulls-plural/) {
      print "RACE_SUBTEST reading=" attempt, $3, $4
    }' "$L/${pkg##*/}-race-$attempt-stage.raw"
  done
  min=$(sort -n "$totals" | head -1)
  note "RACE_BUDGET $pkg added_min=${min}s cap=${cap}s readings=$(paste -sd, "$totals")"
  awk -v r="$min" -v c="$cap" 'BEGIN { exit !(r<=c) }' || result=1
}
checkrun='TestCheckrunHeadsAndSessionScrub|TestCheckrunWallCapKillsProcessGroup|TestCheckrunDeclaresInvalidInputs|TestCheckrunCompleteOutput|TestCheckrunCompleteOutputScrubsInheritedEnv'
case "$mode" in
  fast)
    compile
    named cmd-fast cmd/ailang-worldd "$CMD_NEW|$CMD_FAST|$CLI_GUARDS|$CMD_STEM_FAST_M4" "$T"
    named store-fast host/store "$STORE_ADDED|$STORE_GUARDS|$STORE_STEM_FAST_M4$STORE_NEW" "$T"
    named worktree-fast host/worktree "$WORKTREE_STEM" "$T"
    named checkrun-fast host/checkrun "$checkrun" "$T"
    named daemon-fast host/daemon "$DAEMON_FAST|$DAEMON_STEM_FAST_M4" "$T"
    named surface-fast host/surfacepage "$SURFACE_STEM" "$T"
    whole surface-whole host/surfacepage 18m "$BASE_FAILSETS/surfacepage-plain.fails"
    note "UNINFORMATIVE UNDER SANDBOX: /bin/bash $TOOLS/outside.sh $T $M focused (listeners and broker subprocess guard)"
    note "UNINFORMATIVE UNDER SANDBOX: /bin/bash $TOOLS/outside.sh $T $M chrome"
    ;;
  outside)
    compile
    named cmd-focused cmd/ailang-worldd "$CMD_ROUTE|$CMD_FINISH_CHROME|$CMD_NEW|$CMD_ADDED|$CMD_STEM|$CMD_QUICKSTART|$CMD_CHROME_STEM|$CLI_GUARDS|$CMD_DISPATCH|$CMD_ASSETS|$CMD_STEM_FAST_M4|$CMD_STEM_OUTSIDE_M4" "$T"
    named cmd-load cmd/ailang-worldd "$CMD_LOAD" "$T"
    named store-focused host/store "$STORE_ADDED|$STORE_STEM|$STORE_GUARDS|$STORE_ASSETS|$STORE_STEM_FAST_M4$STORE_NEW" "$T"
    named worktree-focused host/worktree "$WORKTREE_STEM" "$T"
    named checkrun-focused host/checkrun "$checkrun" "$T"
    named daemon-focused host/daemon "$DAEMON_ADDED|$DAEMON_OUTSIDE|$DAEMON_STEM|$DAEMON_QUICKSTART|$DAEMON_GUARDS|$DAEMON_LOAD|$DAEMON_ASSETS|$DAEMON_STEM_FAST_M4$DAEMON_RECORD" "$T"
    named surface-focused host/surfacepage "$SURFACE_STEM" "$T"
    whole surface-whole host/surfacepage 18m "$BASE_FAILSETS/surfacepage-plain.fails"
    named appmanifest-runbook host/appmanifest "$APPMANIFEST_QUICKSTART" "$T"
    named broker-runbook host/broker "$BROKER_QUICKSTART" "$T"
    ;;
  outside-race)
    budget cmd/ailang-worldd "TestOperatorFinishRouteWorker|TestFinishProductionGHIdentity" 10 -skip "$CMD_SKIP"
    budget host/daemon "TestEpisodeFinishTerminalApprovalReuse" 10
    ;;
  outside-1777)
    mkdir -m 1777 "$L/t1777" && mkdir -m 0700 "$L/t1777/inside" || exit 2
    LEG_TMPDIR="$L/t1777/inside" named cmd-1777 cmd/ailang-worldd "$CMD_ROUTE|$CMD_NEW|$CMD_FAST" "$T"
    LEG_TMPDIR="$L/t1777/inside" named daemon-1777 host/daemon "$DAEMON_OUTSIDE" "$T"
    ;;
  rehearsal)
    note "ACCEPT_REHEARSAL shell=$BASH_VERSION"
    ;;
  *) exit 2;;
esac
[ "$result" -eq 0 ] || exit "$result"
echo "ACCEPT_OK $M $mode"
````

````bash r2-gates.sh
#!/bin/bash
# TREE M4 [local|outside]. S11 (iteration 460). Static, census, scope and acceptance gates on one stage; LEG lines,
# GATE_RESULT and ALL_DONE last. Whole-package compares are outside.sh whole.
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
T=$(cd "$1" && pwd -P) || exit 2
M=$2 mode=${3:-local}
case "$M" in M4) ;; *) exit 2;; esac
L=$(mktemp -d "${REHEARSAL_ROOT:-$S}/gates.$M.XXXXXX") || exit 2
export AILANG_STATE_DIR=$(mktemp -d "$L/state.XXXX") AILANG_CACHE_DIR=$(mktemp -d "$L/cache.XXXX")
mkdir "$L/tmp" || exit 2
python3 "$TOOLS/failset.py" --control || exit 2
echo "GATE_LOGS $L"
issue=0
leg() { local tag=$1 started rc=0; shift; isolate_go "$L" || exit 2; started=$(date +%s); (cd "$T" && TMPDIR="$L/tmp" python3 "$TOOLS/bounded.py" 800 "$@") > "$L/$tag.raw" 2>&1 || rc=$?
  if [ "$rc" -eq 0 ]; then echo "LEG $tag OK $(( $(date +%s)-started ))s"; else echo "LEG $tag FAILED rc=$rc ($L/$tag.raw)"; issue=1; fi; }
SNAP_BASE="$S/rt-before" SNAP_PARENT="$L/snap" /bin/bash "$TOOLS/snapshot.sh" "$T" "$M" > "$L/snapshot.raw" 2>&1 || issue=1
if diff -u "$TOOLS/changed-$M" <(awk '{print $2}' "$L/snap/$M/STATUS") > "$L/scope.diff"; then echo "LEG scope OK $(grep -c . "$TOOLS/changed-$M") files"
else echo "LEG scope FAILED ($L/scope.diff)"; issue=1; fi
gofiles=$(grep '\.go$' "$TOOLS/changed-$M" | tr '\n' ' ')
leg gofmt bash -c "test -z \"\$(gofmt -l $gofiles)\""
leg build go build ./...
leg vet go vet ./...
leg linux-vet env GOOS=linux go vet ./...
leg test-compile go test -count=1 -run '^$' ./cmd/ailang-worldd/ ./host/store/ ./host/daemon/ ./host/surfacepage/ ./host/worktree/ ./host/checkrun/
leg verify-ail /bin/bash ./scripts/verify_ail.sh
rc=0
isolate_go "$L" || exit 2
(cd "$T" && TMPDIR="$L/tmp" python3 "$TOOLS/bounded.py" 1500 go test -count=1 -timeout 20m ./host/verifygate/) > "$L/verifygate.raw" 2>&1 || rc=$?
parse=0
python3 "$TOOLS/failset.py" "$L/verifygate.raw" "$rc" host/verifygate > "$L/verifygate.fails" || parse=$?
if [ "$parse" -eq 77 ] && [ "$mode" = local ]; then
  echo "LEG verifygate UNINFORMATIVE UNDER SANDBOX: /bin/bash $TOOLS/outside.sh $T $M focused"
elif [ "$parse" -eq 0 ]; then
  if [ -f "$BASE_FAILSETS/verifygate-plain.fails" ]; then
    comm -13 <(sort -u "$BASE_FAILSETS/verifygate-plain.fails") "$L/verifygate.fails" > "$L/verifygate.new"
    [ ! -s "$L/verifygate.new" ] && echo 'LEG verifygate OK by fail set' || { cat "$L/verifygate.new"; issue=1; }
  else
    echo "PENDING — controller to measure: /bin/bash $TOOLS/outside.sh $T $M focused"
  fi
else
  issue=1
fi
# Use the pinned base index read-only to run inventory and drift arms on an archive.
repo_index=$(git -C "$WORKTREE" rev-parse --absolute-git-dir) || exit 2
leg semantic-share env GIT_DIR="$repo_index" GIT_WORK_TREE="$T" /bin/bash ./scripts/semantic_share.sh --check
leg semantic-arms env GIT_DIR="$repo_index" GIT_WORK_TREE="$T" /bin/bash ./scripts/test_semantic_share.sh
leg caller-census /bin/bash "$TOOLS/callers.sh" "$S/rt-before" "$T" "$M"
if [ "$mode" = outside ]; then
  leg broker-subprocess go test -count=1 -timeout 10m -run '^TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential$' ./host/broker/
  for a in outside outside-1777; do leg "accept-$a" /bin/bash "$TOOLS/accept.sh" "$T" "$M" "$a"; done
else
  echo "UNINFORMATIVE UNDER SANDBOX: /bin/bash $TOOLS/outside.sh $T $M focused (broker subprocess driver binds)"
  leg accept-fast /bin/bash "$TOOLS/accept.sh" "$T" "$M" fast
fi
echo "GATE_RESULT issue=$issue"
echo ALL_DONE
exit "$issue"
````

````bash r2-snapshot.sh
#!/bin/bash
# snapshot.sh TREE M4. Cumulative snapshot of every file added or changed since the base export
# (repo-relative), plus DELETED, STATUS and MANIFEST.sha256. The two plan files and .git are
# excluded; a milestone with no docs/, app/ or cmd/ change is fine. SNAP_BASE overrides the base
# export and SNAP_PARENT overrides $STATE/snap (rehearsal). SNAPSHOT_OK <M> last.
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
T=$(cd "$1" && pwd -P) || exit 2
M=$2
case "$M" in M4) ;; *) exit 2;; esac
BASE=${SNAP_BASE:-"$S/rt-before"}
[ -d "$BASE/cmd" ] || { echo "no base export $BASE"; exit 2; }
D="${SNAP_PARENT:-$STATE/snap}/$M"
rm -rf "$D" && mkdir -p "$D" || exit 2
PLAN1=design_docs/planned/w-world-address-bar-verbs-v4s11c-sprint-plan.md
PLAN2=design_docs/planned/sprint_w-world-address-bar-verbs-v4s11c.json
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

````bash r2-callers.sh
#!/bin/bash
# BASE_TREE STAGE_TREE M4. S11 (iteration 460). Production (non-test Go) caller census, base vs stage, with a firing
# positive control, plus production test-hook lines and the subprocess and context-root site
# inventory. CALLER_CENSUS_OK last.
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
B=$(cd "$1" && pwd -P) || exit 2
H=$(cd "$2" && pwd -P) || exit 2
M=$3
case "$M" in M4) ;; *) exit 2;; esac
all() { (cd "$1" && find cmd host -name '*.go' ! -name '*_test.go' -print0 | xargs -0 grep -E -nH "$2") | grep -vE ':[0-9]+:func |:[0-9]+:[[:space:]]*//' || true; }
n() { all "$1" "$2" | grep -c . || true; }
fail=0
row() { # name pattern base-want stage-want
  local b h expected=${5:-$4}; b=$(n "$B" "$2"); h=$(n "$H" "$2")
  echo "CALLERS $1 base=$b stage=$h want=$expected/$expected"
  [ "$b" = "$expected" ] && [ "$h" = "$expected" ] || { all "$H" "$2"; echo "UNEXPECTED $1"; fail=1; }
}
# Positive control: one injected caller line must move the count by one.
ctl=$(mktemp -d "$S/rt-census.XXXXXX") || exit 2
mkdir -p "$ctl/cmd" "$ctl/host"
printf 'package x\n\nfunc f() {\n\t_ = db.PutVerbRequest(ctx, row, now)\n\tpost(FinishRequest{Phase: "record-observed"})\n}\n' > "$ctl/host/control.go"
[ "$(n "$ctl" '\.PutVerbRequest\(')" = 1 ] && [ "$(n "$ctl" 'Phase: "record-observed"')" = 1 ] && echo "CALLER_CENSUS_CONTROL put=1 record-observed=1" || { echo "INSTRUMENT FAILURE: census control"; rm -rf "$ctl"; exit 2; }
rm -rf "$ctl"
row request '\.RequestOperatorAction\(' 1 1
row judge '\.JudgeOperatorAction\(' 1 1
row store-confirm 'db\.ConfirmOperatorAction\(|\.ConfirmOperatorAction\(ctx' 1 1
row claim '\.ClaimOperatorAction\(' 2 2
row private-entry 'runEpisodeFinishWithPrep\(' 1 1
row local-commit '(\.git|in\.git)\.commit\(' 1 1
row attended-commit 'worktree\.CommitWithCommitter\(' 1 1
row worktree-push 'worktree\.Push\(' 1 1
row worktree-push-isolated 'worktree\.PushIsolated\(' 1 1
row dispatch-push 'seam\.Push\(' 1 1
row dispatch-label 'seam\.CreateLabel\(' 2 2 2
row dispatch-view-pr 'seam\.ViewPR\(' 2 2 2
row dispatch-create-pr 'seam\.CreatePR\(' 2 2 2
row create-label-all '\.CreateLabel\(' 2 2 2
row view-pr-all '\.ViewPR\(' 2 2 2
row create-pr-all '\.CreatePR\(' 2 2 2
row finish-record 'Phase: "record"' 1 1
row finish-detach 'finishDetach\(' 2 2
row finish-revoke 'revoke\(\)' 2 2
row finish-revoke-seam 'finishRevoke\(' 1 1
row finish-handler '\.handleEpisodeFinish\b' 1 1
row record-observed 'Phase: "record-observed"' 0 0 1
row record-runner '\.recordFinish\(' 0 0 1
row record-select '\.NextOperatorFinishRecord\(' 0 0 1
row record-dispatch-read '\.ReadOperatorFinishDispatch\(' 0 0 2
row record-receipt-write '\.AdvanceOperatorFinishRecord\(' 0 0 1
row record-atomic-write '\.CommitFinishRecord\(' 0 0 1
row v3-put '\.PutVerbRequest\(' 2 2
row v3-consume '\.ConsumeVerbRequest\b' 1 1
row card-live-read '\.OperatorCardLive\(' 1 1
row card-live-guard 'operatorCardLive\(' 3 3
row card-link '\.LinkOperatorFinishCard\(' 1 1
row card-read '\.OperatorFinishCard\(' 6 6 7
row card-select '\.NextOperatorFinishCard\(' 1 1
row finish-select '\.NextOperatorFinish\(' 1 1
row label-probe-site '"label", "list"' 2 2
row auth-prepare '\.prepare\(ctx\)' 2 2
row reusable-approval 'finishReusableApproval\(' 1 1
row poll-verb 'pollVerbRequest\(' 2 2
row recheck-verb 'authority\.RecheckVerb\(' 1 1 2
row decision-read-back 'readBackFinishDecision\(' 2 2
row live-runner 'liveRunner\(' 7 7 9
row push-reservation '\.ReserveOperatorFinishPush\(' 1 1
row read-back-turn 'readBackFinishCard\(' 1 1
row pre-dispatch-fence 'finishPreDispatchFence\(' 3 3 3
row cancel-unstarted '\.CancelUnstartedOperatorAction\(' 1 1
row verb-request-read '\.VerbRequest\(ctx' 5 5 6
row card-expiry '\.ExpireOperatorFinishCard\(' 1 1
row expiry-turn 'expireFinishCard\(' 1 1
row confirm-href-writer '\.ConfirmHref = ' 1 1
row confirm-href-template '\.Status\.ConfirmHref' 1 1
row consume-finish '\.consumeFinish\(' 1 1
row finish-turn 'finishTurn\(' 1 1
row push-turn '\.pushFinish\(' 1 1
row push-select '\.NextOperatorFinishPush\(' 1 1
row push-begin '\.BeginOperatorFinishPush\(' 1 1
row push-observe 'observeFinishPush\(' 2 2
row step-observe '\.ObserveOperatorStep\(' 4 4 4
row remote-boundary 'remoteBoundary\(' 3 3 3
row remote-ref-parse 'finishRemoteRef\(' 2 2
row runner-remote-turn '\.finishRemote\(' 1 1 1
row remote-select '\.NextOperatorFinishRemote\(' 1 1 1
row remote-advance '\.AdvanceOperatorFinishRemote\(' 1 1 1
row exact-ref-read 'readFinishRemoteRef\(' 2 2 2
row verified-card 'verifiedFinishCard\(' 2 2 3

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

````bash r2-outside.sh
#!/bin/bash
# TREE M4 [focused|whole|chrome]. S11 (iteration 460). Outside the sandbox. Prints LEG lines, a firing parser
# control, GATE_RESULT and ALL_DONE last. Whole legs compare TEXT fail sets with $STATE/base,
# or with this run's own base-tree leg when the controller has not recorded that leg.
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
. "$TOOLS/selectors.sh"
T=$(cd "$1" && pwd -P) || exit 2
M=$2 mode=${3:-focused}
case "$M" in M4) ;; *) exit 2;; esac
L=$(mktemp -d "$S/outside.$M.$mode.XXXXXX") || exit 2
echo "OUTSIDE_LOGS $L"
python3 "$TOOLS/failset.py" --control || exit 2
issue=0 pending=0
note() { printf '%s\n' "$*" | tee -a "$L/legs.txt"; }
iso() { export AILANG_STATE_DIR=$(mktemp -d "$L/state.XXXX") AILANG_CACHE_DIR=$(mktemp -d "$L/cache.XXXX"); }
whole() {
  local tag=$1 bound=$2 pkg=$3 tree=$4 rc=0 parser=0 started
  shift 4
  iso; started=$(date +%s)
  { date -u; uptime; } > "$L/$tag.load"
  (cd "$tree" && python3 "$TOOLS/bounded.py" "$bound" go test -count=1 "$@" "./$pkg/") > "$L/$tag.raw" 2>&1 || rc=$?
  echo "$rc" > "$L/$tag.rc"
  python3 "$TOOLS/failset.py" "$L/$tag.raw" "$rc" "$pkg" > "$L/$tag.fails" 2> "$L/$tag.parser" || parser=$?
  if [ "$parser" -eq 77 ]; then note "LEG $tag UNINFORMATIVE UNDER SANDBOX ($L/$tag.raw)"; issue=1; return; fi
  if [ "$parser" -ne 0 ]; then note "LEG $tag INSTRUMENT FAILURE rc=$rc parser=$parser"; issue=1; return; fi
  note "LEG $tag recorded rc=$rc fails=$(grep -c . "$L/$tag.fails") $(( $(date +%s)-started ))s load=[$(tail -1 "$L/$tag.load" | sed 's/.*averages: //')]"
}
compare() {
  local tag=$1 base=$2
  if [ ! -f "$base" ]; then note "LEG compare-$tag PENDING (no base fail set $base)"; pending=1; return; fi
  if [ ! -f "$L/$tag.fails" ]; then note "LEG compare-$tag SKIPPED (no stage evidence)"; issue=1; return; fi
  if grep -q 'INSTRUMENT FAILURE\|UNINFORMATIVE' "$L/$tag.parser"; then note "LEG compare-$tag INSTRUMENT FAILURE ($(cat "$L/$tag.parser"))"; issue=1; return; fi
  local new; new=$(comm -13 <(sort -u "$base") <(sort -u "$L/$tag.fails"))
  if [ -z "$new" ]; then note "LEG compare-$tag OK (stage $(grep -c . "$L/$tag.fails") base $(grep -c . "$base"))"
  else note "LEG compare-$tag NEW FAIL SET: $(echo $new)"; issue=1; fi
}
basefile() { if [ -f "$BASE_FAILSETS/$1.fails" ]; then echo "$BASE_FAILSETS/$1.fails"; else echo "$L/base-$1.fails"; fi; }
named_skipped() {
  python3 "$TOOLS/mutate.py" --control || return 2
  python3 - "$TOOLS/mutants.json" <<'PYTHON'
import json
import sys
for m in json.load(open(sys.argv[1])):
    print(m["id"], "SKIPPED", m["test"] + ("/" + m["subtest"] if m.get("subtest") else ""))
PYTHON
}
guards() {
  if [ "${PLAN_REHEARSE:-0}" = 1 ]; then note "LEG guards UNINFORMATIVE UNDER SANDBOX (broker subprocess driver binds loopback)"; return; fi
  whole verifygate-plain 1500 host/verifygate "$T" -timeout 20m
  whole broker-subprocess 600 host/broker "$T" -timeout 10m -run "^($BROKER_SUBPROCESS)\$"
  compare verifygate-plain "$(basefile verifygate-plain)"
  [ "$(cat "$L/broker-subprocess.rc")" = 0 ] || issue=1
}
if [ "${PLAN_REHEARSE:-0}" = 1 ]; then
  case "$mode" in focused|whole|chrome) ;; *) exit 2;; esac
  note "UNINFORMATIVE UNDER SANDBOX: /bin/bash $TOOLS/outside.sh $T $M $mode"
  named_skipped || exit 2
  echo ALL_DONE
  exit 0
fi
case "$mode" in
  focused)
    /bin/bash "$TOOLS/accept.sh" "$T" "$M" outside > "$L/accept.out" 2>&1; note "LEG accept rc=$? $(tail -1 "$L/accept.out")"
    /bin/bash "$TOOLS/accept.sh" "$T" "$M" outside-race > "$L/race.out" 2>&1; note "LEG accept-race rc=$? $(tail -1 "$L/race.out")"
    grep -E '^(RACE_|LEG )' "$L/race.out" | sed 's/^/  /' | tee -a "$L/legs.txt"
    /bin/bash "$TOOLS/accept.sh" "$T" "$M" outside-1777 > "$L/1777.out" 2>&1; note "LEG accept-1777 rc=$? $(tail -1 "$L/1777.out")"
    for f in accept race 1777; do tail -1 "$L/$f.out" | grep -q '^ACCEPT_OK' || issue=1; done
    if [ "${OUTSIDE_SKIP_NAMED:-0}" = 1 ]; then
      note "LEG named SKIPPED (OUTSIDE_SKIP_NAMED=1; ledger run separately)"
      named_skipped || issue=1
    else
      MUTANT_SANDBOX=0 /bin/bash "$TOOLS/named-mutants.sh" "$T" "$L/named" "$M" > "$L/named.out" 2>&1
      named_rc=$?
      note "LEG named rc=$named_rc"
      sed '$d' "$L/named.out"
      [ "$named_rc" -eq 0 ] && tail -1 "$L/named.out" | grep -qx ALL_DONE && grep -qx 'UNEXPECTED 0' "$L/named.out" || issue=1
    fi
    guards
    ;;
  chrome)
    # Paired readings (rule 5): base tree then stage, CHROME_READINGS times (default 3), each with its
    # uptime; decide on the paired pass rate, never on one reading. S11: both walkthroughs exist on
    # the base, so base and stage each run both (the stage also runs the stem test). One more
    # stage reading of the finish walkthrough runs with TMPDIR under a 1777 parent (runnerPath).
    export WORLD_CHROME="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" WORLD_REQUIRE_PASSKEY_BROWSER=1
    n=${CHROME_READINGS:-3}; [ "$n" -ge 3 ] || exit 2
    i=1 bp=0 sp=0 fp=0 fb=0
    while [ "$i" -le "$n" ]; do
      whole chrome-base-$i 600 cmd/ailang-worldd "$S/rt-before" -v -timeout 8m -run "^($CMD_CHROME|$CMD_FINISH_CHROME)\$"
      whole chrome-stage-$i 600 cmd/ailang-worldd "$T" -v -timeout 8m -run "^($CMD_CHROME|$CMD_FINISH_CHROME|$CMD_CHROME_STEM)\$"
      for side in base stage; do
        r=$(grep -E -- "^--- (PASS|FAIL): $CMD_CHROME " "$L/chrome-$side-$i.raw" | head -1)
        note "CHROME_READING start $side $i ${r:-NO RESULT} load=[$(tail -1 "$L/chrome-$side-$i.load" | sed 's/.*averages: //')]"
      done
      for side in base stage; do
        r=$(grep -E -- "^--- (PASS|FAIL): $CMD_FINISH_CHROME " "$L/chrome-$side-$i.raw" | head -1)
        note "CHROME_READING finish $side $i ${r:-NO RESULT} load=[$(tail -1 "$L/chrome-$side-$i.load" | sed 's/.*averages: //')]"
      done
      grep -Fq -- "--- PASS: $CMD_FINISH_CHROME (" "$L/chrome-base-$i.raw" && fb=$((fb + 1))
      grep -Fq -- "--- PASS: $CMD_CHROME (" "$L/chrome-base-$i.raw" && bp=$((bp + 1))
      grep -Fq -- "--- PASS: $CMD_CHROME (" "$L/chrome-stage-$i.raw" && sp=$((sp + 1))
      grep -Fq -- "--- PASS: $CMD_FINISH_CHROME (" "$L/chrome-stage-$i.raw" && fp=$((fp + 1))
      grep -Fq -- "--- PASS: $CMD_CHROME_STEM (" "$L/chrome-stage-$i.raw" || issue=1
      i=$((i + 1))
    done
    note "CHROME_PAIRED start base=$bp/$n stage=$sp/$n finish base=$fb/$n stage=$fp/$n"
    [ "$sp" -ge $((bp - 1)) ] && [ "$sp" -ge 1 ] && [ "$fp" -ge $((fb - 1)) ] && [ "$fp" -ge 1 ] || issue=1
    mkdir -m 1777 "$L/t1777" && mkdir -m 0700 "$L/t1777/inside" || exit 2
    TMPDIR="$L/t1777/inside" whole chrome-finish-1777 600 cmd/ailang-worldd "$T" -v -timeout 8m -run "^($CMD_FINISH_CHROME)\$"
    r=$(grep -E -- "^--- (PASS|FAIL): $CMD_FINISH_CHROME " "$L/chrome-finish-1777.raw" | head -1)
    note "CHROME_READING finish-1777 stage ${r:-NO RESULT} load=[$(tail -1 "$L/chrome-finish-1777.load" | sed 's/.*averages: //')]"
    grep -Fq -- "--- PASS: $CMD_FINISH_CHROME (" "$L/chrome-finish-1777.raw" || issue=1
    whole chrome-cmd-assets 600 cmd/ailang-worldd "$T" -v -timeout 8m -run '^(TestConfirmPageShowsTheFinishPromptInChrome|TestFinishConfirmOnSurfaceInChrome)$'
    whole chrome-daemon-assets 600 host/daemon "$T" -v -timeout 8m -run "^($DAEMON_CHROME_M4)\$"
    for tag in chrome-cmd-assets chrome-daemon-assets; do
      [ "$(cat "$L/$tag.rc")" = 0 ] && ! grep -Eq '^--- SKIP:' "$L/$tag.raw" || issue=1
    done
    named_skipped || issue=1
    unset WORLD_CHROME WORLD_REQUIRE_PASSKEY_BROWSER
    if [ "${OUTSIDE_SKIP_GUARDS:-0}" = 1 ]; then note "LEG guards SKIPPED (OUTSIDE_SKIP_GUARDS=1; run by focused)"; else guards; fi
    ;;
  whole)
    if ! grep -Fxq "ALL_DONE for $FAILSET_BASE_COMMIT" "$(dirname "$BASE_FAILSETS")/baseline.done"; then
      note "PENDING — controller to measure: /bin/bash $TOOLS/outside.sh $T $M whole"
      echo ALL_DONE
      exit 75
    fi
    whole cmd-plain 2900 cmd/ailang-worldd "$T" -timeout 45m
    whole daemon-plain 2900 host/daemon "$T" -timeout 45m
    whole daemon-race 2900 host/daemon "$T" -race -timeout 45m
    for leg in cmd-plain daemon-plain daemon-race; do
      compare "$leg" "$BASE_FAILSETS/$leg.fails"
    done
    secs=$(awk '/^(ok|FAIL)[[:space:]]+github.com/{print $NF}' "$L/daemon-race.raw" | tr -d s | tail -1)
    if awk -v s="${secs:-0}" 'BEGIN{exit !(s>0 && s<=900)}'; then note "LEG daemon-race-bound OK ${secs}s<=900s"
    else note "LEG daemon-race-bound CHECK ${secs:-none}s (repeat quietly; merge CI decides)"; pending=1; fi
    guards
    named_skipped || issue=1
    ;;
  *) exit 2;;
esac
note "GATE_RESULT issue=$issue pending=$pending"
echo ALL_DONE
[ "$issue" -eq 0 ] || exit 1
[ "$pending" -eq 0 ] || exit 77
[ "$issue" -eq 0 ] && [ "$pending" -eq 0 ]
````

````bash r2-commit-guards.sh
#!/bin/bash
# TREE LOGDIR. Commit-time whole-repo guards: whole host/verifygate and host/broker (one go test
# call, as the directive names it) compared by TEXT fail set with $STATE/base, the broker
# subprocess-site test by name, and the semantic-share check. COMMIT_GUARDS_OK last.
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
. "$TOOLS/selectors.sh"
T=$(cd "$1" && pwd -P) || exit 2
L=$2
mkdir -p "$L" || exit 2
export AILANG_STATE_DIR=$(mktemp -d "$L/state.XXXX") AILANG_CACHE_DIR=$(mktemp -d "$L/cache.XXXX")
python3 "$TOOLS/failset.py" --control || exit 2
uptime | tee "$L/load"
if [ "${PLAN_REHEARSE:-0}" = 1 ]; then
  echo "UNINFORMATIVE UNDER SANDBOX: /bin/bash $TOOLS/commit-guards.sh $T $L"
  echo ALL_DONE
  exit 0
fi
for tag in verifygate-plain broker-plain; do
  test -f "$BASE_FAILSETS/$tag.fails" &&
    grep -q FAILSET_CONTROL "$BASE_FAILSETS/$tag.parser" &&
    ! grep -q 'INSTRUMENT FAILURE' "$BASE_FAILSETS/$tag.parser" ||
    { echo "INSTRUMENT FAILURE missing controller baseline $tag"; exit 2; }
done
rc=0
(cd "$T" && python3 "$TOOLS/bounded.py" 1500 go test -count=1 -timeout 20m ./host/verifygate/ ./host/broker/) > "$L/guards.raw" 2>&1 || rc=$?
python3 "$TOOLS/failset.py" "$L/guards.raw" "$rc" host/verifygate host/broker > "$L/guards.fails" || { echo "INSTRUMENT FAILURE guards"; exit 2; }
cat "$BASE_FAILSETS/verifygate-plain.fails" "$BASE_FAILSETS/broker-plain.fails" | sort -u > "$L/base.fails"
new=$(comm -13 "$L/base.fails" <(sort -u "$L/guards.fails"))
if [ -n "$new" ]; then echo "COMMIT_GUARDS NEW FAIL SET: $new (load-sensitive list: attribute before retrying)"; exit 1; fi
src=0
isolate_go "$L" || exit 2
(cd "$T" && python3 "$TOOLS/bounded.py" 660 go test -count=1 -timeout 10m -run "^($BROKER_SUBPROCESS)\$" ./host/broker/) > "$L/subprocess.raw" 2>&1 || src=$?
[ "$src" -eq 0 ] || { echo "COMMIT_GUARDS subprocess-site test rc=$src"; exit 1; }
# semantic_share.sh reads git ls-files: it runs on the committed worktree, never on an export.
if git -C "$T" rev-parse --is-inside-work-tree > /dev/null 2>&1; then
  (cd "$T" && ./scripts/semantic_share.sh --check && ./scripts/test_semantic_share.sh) > "$L/semantic.raw" 2>&1 || { echo "COMMIT_GUARDS semantic_share failed"; exit 1; }
  echo "SEMANTIC_SHARE_OK"
else
  echo "SEMANTIC_SHARE_NOT_A_WORKTREE (export rehearsal; the commit run measures it)"
fi
echo "COMMIT_GUARDS_OK"
echo ALL_DONE
````

````bash r2-named-mutants.sh
#!/bin/bash
# TREE LOGDIR M4 [IDFILE]. Runs every named mutant of milestone <= M on a private copy of TREE.
# One "<id> KILLED|SURVIVED|EQUIVALENT-PROVEN|SKIPPED|INSTRUMENT-FAILURE|... <test>" line per id,
# each also appended to LOGDIR/ledger, then UNEXPECTED <n>, MUTANT_TREE_RESTORED and ALL_DONE last.
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
T=$(cd "$1" && pwd -P) || exit 2
LOG=$2 M=$3 IDS=${4:-"$TOOLS/named-mutant-ids.txt"}
case "$M" in
  M4) export MUTANT_STAGE_SELECTION="M4";;
  *) exit 2;;
esac
export MUTANT_TARGET_MILESTONE="$M"
mkdir -p "$LOG" || exit 2
[ ! -e "$LOG/ledger" ] || { echo "INSTRUMENT FAILURE: choose a fresh log directory"; exit 2; }
W=$(mktemp -d "$LOG/tree.XXXXXX") || exit 2
cp -R "$T/." "$W/" || exit 2
NO_ALL_DONE=1 python3 "$TOOLS/mutate.py" "$W" "$TOOLS/mutants.json" "$IDS" "$LOG"
rc=$?
(cd "$T" && find . -type f ! -path './.git/*' | sort | xargs shasum -a 256) > "$LOG/tree.sha" || exit 2
(cd "$W" && find . -type f ! -path './.git/*' | sort | xargs shasum -a 256) > "$LOG/copy.sha" || exit 2
cmp -s "$LOG/tree.sha" "$LOG/copy.sha" \
  && echo "MUTANT_TREE_RESTORED" || { echo "INSTRUMENT FAILURE: mutant tree not restored"; rc=2; }
rm -rf "$W"
echo ALL_DONE
exit $rc
````

````bash r2-numstat.sh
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

````python r2-bounded.py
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

````python r2-failset.py
"""Parse package-qualified Go TEXT fail sets. Reject incomplete evidence."""
from pathlib import Path
import re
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
        failed = re.match(r"^--- FAIL: ([^/\s]+) \(", line)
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

````python r2-mutate.py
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
    return "KILLED" if want in text and expect in text else "WRONG-ROW"

def control():
    k = classify("--- FAIL: TestX/a (0.00s)\nFAIL\n", 1, "TestX", "a")
    s = classify("ok\n", 0, "TestX", "a")
    w = classify("--- FAIL: TestX/b (0.00s)\nFAIL\n", 1, "TestX", "a")
    e = classify("x.go:1: C-02: other\n--- FAIL: TestX (0.00s)\nFAIL\n", 1, "TestX", "", "C-01:")
    c = classify("# compile failed\nFAIL pkg [build failed]\n", 1, "TestX", "a")
    if (k, s, w, e, c) != ("KILLED", "SURVIVED", "WRONG-ROW", "WRONG-ROW", "INSTRUMENT-FAILURE"):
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
    env["TMPDIR"] = tempfile.mkdtemp(dir=state, prefix="mtmp.")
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
        if m["milestone"] not in selected or stage > m.get("through", "M4"):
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

````python r2-mkpatch.py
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

````json r2-mutants.json
[
  {
    "id": "j459-recheck-dropped",
    "path": "host/daemon/episode_finish_record.go",
    "old": "if err != nil || signed.ApprovedBy() != actual.Approver {",
    "new": "if false && (err != nil || signed.ApprovedBy() != actual.Approver) {",
    "kind": "kill",
    "milestone": "M4",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/record-observed/revoked-approver",
    "outside": true,
    "expect": "record refusal"
  },
  {
    "id": "j459-approver-match-dropped",
    "path": "host/daemon/episode_finish_record.go",
    "old": "err != nil || signed.ApprovedBy() != actual.Approver",
    "new": "err != nil || signed.ApprovedBy() == \"\\x00\"",
    "kind": "kill",
    "milestone": "M4",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/record-observed/different-approver",
    "outside": true,
    "expect": "record refusal"
  },
  {
    "id": "j459-runner-liverunner-prepost-dropped",
    "path": "cmd/ailang-worldd/operator_finish_record.go",
    "old": "if err := liveRunner(ctx, ro, h); err != nil {\n\t\t\treturn err\n\t\t}\n\t\tinput",
    "new": "\t\tinput",
    "kind": "kill",
    "milestone": "M4",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/record-observed/stale-before-post",
    "outside": true,
    "expect": "stale record runner crossed its fence"
  },
  {
    "id": "j459-runner-liverunner-write-dropped",
    "path": "cmd/ailang-worldd/operator_finish_record.go",
    "old": "if err := liveRunner(writeCtx, db, h); err != nil {\n\t\t\t\treturn err\n\t\t\t}",
    "new": "",
    "kind": "kill",
    "milestone": "M4",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/record-observed/lost-reply-once/stale-receipt-writer",
    "outside": true,
    "expect": "stale record runner crossed its fence"
  },
  {
    "id": "j459-runner-lock-released",
    "path": "cmd/ailang-worldd/operator_finish_record.go",
    "old": "defer lock.Close()",
    "new": "lock.Close()",
    "kind": "kill",
    "milestone": "M4",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/record-observed/episode-lock-at-post",
    "outside": true,
    "expect": "episode lock was not held across the record POST"
  },
  {
    "id": "j459-advance-receipt-cas-dropped",
    "path": "host/store/operator_finish_record.go",
    "old": "AND receipt=?",
    "new": "AND ? IS NOT NULL",
    "kind": "kill",
    "milestone": "M4",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/record-observed/stale-receipt-cas",
    "outside": true,
    "expect": "record refusal"
  },
  {
    "id": "j459-daemon-matches-observed-dropped",
    "path": "host/daemon/episode_finish.go",
    "old": "!old.MatchesObserved(*record)",
    "new": "false",
    "kind": "kill",
    "milestone": "M4",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/record-observed/mismatching-used-record",
    "outside": true,
    "expect": "expected HTTP 409 from daemon"
  },
  {
    "id": "j459-tx-repair-expect-any",
    "path": "host/store/episode_finish_record.go",
    "old": "if actual != expect {",
    "new": "if actual != expect && !repair {",
    "kind": "kill",
    "milestone": "M4",
    "package": "host/store",
    "test": "TestCommitFinishRecord",
    "subtest": "repair-foreign-used",
    "outside": false,
    "expect": "repair accepted a foreign used head"
  },
  {
    "id": "j459-verify-outcome-done-dropped",
    "path": "host/daemon/episode_finish_record.go",
    "old": "record.Outcome != \"done\" ||",
    "new": "",
    "kind": "kill",
    "milestone": "M4",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/record-observed/non-done-outcome",
    "outside": true,
    "expect": "record refusal"
  },
  {
    "id": "j459-runner-readback-match-dropped",
    "path": "cmd/ailang-worldd/operator_finish_record.go",
    "old": "||\n\t\t\t!got.MatchesObserved(record)",
    "new": "",
    "kind": "kill",
    "milestone": "M4",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/record-observed/mismatching-used-record/runner-readback",
    "outside": true,
    "expect": "finish record at a mismatching head"
  },
  {
    "id": "j459-runner-ref-output-dropped",
    "path": "cmd/ailang-worldd/operator_finish_record.go",
    "old": "|| ref != output.Record",
    "new": "",
    "kind": "kill",
    "milestone": "M4",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/record-observed/reply-ref-mismatch",
    "outside": true,
    "expect": "runner credited a mismatching POST record reference"
  },
  {
    "id": "j459-daemon-nonobserved-evidence-allowed",
    "path": "host/daemon/episode_finish.go",
    "old": "} else if input.Action != \"\" || input.Evidence != \"\" {",
    "new": "} else if false {",
    "kind": "kill",
    "milestone": "M4",
    "package": "host/daemon",
    "test": "TestEpisodeFinishTerminalApprovalReuse",
    "subtest": "unexpected-action",
    "outside": false,
    "expect": "terminal action evidence was not refused before writing"
  },
  {
    "id": "j459-runner-dispatch-state-dropped",
    "path": "host/store/operator_finish_record.go",
    "old": "row.State != \"awaiting-pr-confirmation\" ||",
    "new": "",
    "kind": "kill",
    "milestone": "M4",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/record-observed/dispatch-row-state",
    "outside": true,
    "expect": "record refusal"
  },
  {
    "id": "j459-runner-pushsha-card-dropped",
    "path": "host/store/operator_finish_record.go",
    "old": "|| j.Pushed.SHA != card.SHA",
    "new": "",
    "kind": "kill",
    "milestone": "M4",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/record-observed/dispatch-push-sha",
    "outside": true,
    "expect": "record refusal"
  },
  {
    "id": "j459-url-pulls-plural",
    "path": "host/store/operator_finish_remote.go",
    "old": "/pull/([1-9][0-9]*)$",
    "new": "/pulls?/([1-9][0-9]*)$",
    "kind": "kill",
    "milestone": "M4",
    "package": "cmd/ailang-worldd",
    "test": "TestFinishProductionGHIdentity",
    "subtest": "pulls-plural",
    "outside": false,
    "expect": "PR identity pulls-plural"
  },
  {
    "id": "j459-startedat-ge-scope-expiry",
    "path": "host/daemon/episode_finish_record.go",
    "old": "actual.StartedAt >= scope.ExpiresAt ||",
    "new": "false ||",
    "kind": "kill",
    "milestone": "M4",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/record-observed/scope-expiry",
    "outside": true,
    "expect": "record refusal"
  },
  {
    "id": "j459-ctl-must-live-opmsg",
    "path": "host/store/episode_finish_record.go",
    "old": "const op = \"commit finish record\"",
    "new": "const op = \"commit finish record.\"",
    "kind": "live",
    "milestone": "M4",
    "package": "host/store",
    "test": "TestCommitFinishRecord",
    "subtest": "repair-foreign-used",
    "outside": false,
    "expect": ""
  },
  {
    "id": "j459-ctl-must-live-capacity",
    "path": "cmd/ailang-worldd/operator_finish_record.go",
    "old": "Checks: make([]string, 0, len(j.Checks)),",
    "new": "Checks: make([]string, 0),",
    "kind": "live",
    "milestone": "M4",
    "package": "cmd/ailang-worldd",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/record-observed/lost-reply-once",
    "outside": true,
    "expect": ""
  },
  {
    "id": "j459-tx-episode-cas-dropped",
    "path": "host/store/episode_finish_record.go",
    "old": "if actual != previous {",
    "new": "if false {",
    "kind": "kill",
    "milestone": "M4",
    "package": "host/store",
    "test": "TestCommitFinishRecord",
    "subtest": "old-with-newer-head",
    "outside": false,
    "expect": "conflict wrote heads"
  },
  {
    "milestone": "M4",
    "package": "host/daemon",
    "path": "host/daemon/episode_finish.go",
    "kind": "kill",
    "id": "m4-terminal-used-lookup-done-only",
    "old": "if found {\n\t\tif !observed {",
    "new": "if found && (observed || record.Outcome == \"done\") {\n\t\tif !observed {",
    "test": "TestEpisodeFinishRecordReuseAndSingleUse",
    "outside": false,
    "expect": "record push-failed: 200 want 409"
  },
  {
    "milestone": "M4",
    "package": "host/daemon",
    "path": "host/daemon/episode_finish.go",
    "kind": "kill",
    "id": "m4-terminal-non-done-consumes",
    "old": "if record.Outcome != \"done\" {\n\t\tusedHead = \"\"",
    "new": "if false {\n\t\tusedHead = \"\"",
    "test": "TestEpisodeFinishOperatorProofAC11",
    "outside": false,
    "expect": "pr-failed: 409"
  }
]
````

````text r2-changed-M4
cmd/ailang-worldd/episode_finish_dispatch_test.go
cmd/ailang-worldd/operator_finish_record_guards_test.go
cmd/ailang-worldd/operator_finish_record_test.go
host/daemon/episode_finish.go
host/daemon/episode_finish_round2_test.go
host/store/episode_finish_record_test.go
````

````text r2-named-mutant-ids.txt
j459-recheck-dropped
j459-approver-match-dropped
j459-runner-liverunner-prepost-dropped
j459-runner-liverunner-write-dropped
j459-runner-lock-released
j459-advance-receipt-cas-dropped
j459-daemon-matches-observed-dropped
j459-tx-repair-expect-any
j459-verify-outcome-done-dropped
j459-runner-readback-match-dropped
j459-runner-ref-output-dropped
j459-daemon-nonobserved-evidence-allowed
j459-runner-dispatch-state-dropped
j459-runner-pushsha-card-dropped
j459-url-pulls-plural
j459-startedat-ge-scope-expiry
j459-ctl-must-live-opmsg
j459-ctl-must-live-capacity
j459-tx-episode-cas-dropped
m4-terminal-used-lookup-done-only
m4-terminal-non-done-consumes
````

````diff M4
--- a/cmd/ailang-worldd/episode_finish_dispatch_test.go
+++ b/cmd/ailang-worldd/episode_finish_dispatch_test.go
@@ -52,6 +52,7 @@
 		{"wrong-case-host", "url", "https://GitHub.com/fixture/repo/pull/7", false},
 		{"http-url", "url", "http://github.com/fixture/repo/pull/7", false},
 		{"suffix-url", "url", "https://github.com/fixture/repo/extra/pull/7", false},
+		{"pulls-plural", "url", "https://github.com/fixture/repo/pulls/7", false},
 		{"wrong-path-case", "url", "https://github.com/fixture/repo/Pull/7", false},
 		{"leading-zero", "url", "https://github.com/fixture/repo/pull/07", false},
 		{"overflow-url", "url", "https://github.com/fixture/repo/pull/99999999999999999999999999", false},
@@ -127,6 +128,7 @@
 		{"http", "http://github.com/fixture/repo/pull/7", 0},
 		{"suffix-only", "https://github.com/fixture/repo/extra/pull/7", 0},
 		{"wrong-path-case", "https://github.com/fixture/repo/Pull/7", 0},
+		{"pulls-plural", "https://github.com/fixture/repo/pulls/7", 0},
 		{"overflow", "https://github.com/fixture/repo/pull/99999999999999999999999999", 0},
 	} {
 		t.Run("create/"+tc.name, func(t *testing.T) {
--- a/cmd/ailang-worldd/operator_finish_record_guards_test.go
+++ b/cmd/ailang-worldd/operator_finish_record_guards_test.go
@@ -0,0 +1,274 @@
+package main
+
+import (
+	"database/sql"
+	"encoding/hex"
+	"encoding/json"
+	"errors"
+	"io"
+	"net/http"
+	"os"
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
+func recordFixtureJSON(t *testing.T, value any) []byte {
+	t.Helper()
+	data, err := json.Marshal(value)
+	if err != nil {
+		t.Fatal(err)
+	}
+	return data
+}
+
+func (p finishRechecks) staleRecordRunner(t *testing.T, turn func() error, snapshot func() [7]string, log func(string) string) {
+	t.Helper()
+	owner := p.f.h.Owner.Nonce
+	p.exec(t, "UPDATE operator_runner_state SET owner=?", owner+"-successor")
+	defer p.exec(t, "UPDATE operator_runner_state SET owner=?", owner)
+	before, posts, reads := snapshot(), *p.recordPosts, log("reads")
+	if err := turn(); !errors.Is(err, store.ErrOperatorRunner) ||
+		snapshot() != before || *p.recordPosts != posts || log("reads") != reads {
+		t.Fatalf("stale record runner crossed its fence: %v (POST delta %d)", err, *p.recordPosts-posts)
+	}
+}
+
+func (p finishRechecks) recordGuards(t *testing.T, row store.OperatorActionRow, card store.OperatorFinishCard,
+	j store.OperatorFinishJournal, scopeExpiresAt int64, input daemon.FinishRequest,
+	snapshot func() [7]string, log func(string) string) {
+	t.Helper()
+	f := p.f
+	ctx := activationTestContext(t)
+	turn := func() error { return f.env.recordFinish(ctx, f.c, f.h, f.src) }
+	row, err := f.db.OperatorAction(ctx, row.ID, f.now)
+	if err != nil {
+		t.Fatal(err)
+	}
+	_, key, _, verb, err := f.db.ReadOperatorFinishDispatch(ctx, row, f.now)
+	if err != nil {
+		t.Fatal(err)
+	}
+	step, err := f.db.OperatorStep(ctx, key)
+	var receipt store.OperatorFinishRecordReceipt
+	if err != nil || step.Version != 2 || json.Unmarshal(step.Receipt, &receipt) != nil ||
+		input.Record == nil || input.Evidence != finishSHA(step.Receipt) {
+		t.Fatalf("expected a captured record POST and its durable v2 receipt: %v", err)
+	}
+	*p.recordGate = func(*http.Request) (bool, bool) { return true, false }
+	refusal := func(t *testing.T, want error, text string, postDelta int, attempt func() error) {
+		t.Helper()
+		before, posts, reads := snapshot(), *p.recordPosts, log("reads")
+		err := attempt()
+		if (want != nil && !errors.Is(err, want)) || err == nil || !strings.Contains(err.Error(), text) ||
+			snapshot() != before || *p.recordPosts != posts+postDelta || log("reads") != reads {
+			t.Fatalf("record refusal %q changed evidence or admitted the request: %v (POST delta %d)", text, err, *p.recordPosts-posts)
+		}
+	}
+	post := func(in daemon.FinishRequest) func() error {
+		return func() error {
+			return finishOperatorPostAt(ctx, finishClient(f.c.Address), f.c.Credentials, row.Episode, in, nil, f.now)
+		}
+	}
+	denyDispatch := func(t *testing.T, in daemon.FinishRequest) {
+		t.Helper()
+		refusal(t, nil, "dispatch receipt does not prove this finish", 1, func() error {
+			err := post(in)()
+			if err == nil || !strings.Contains(err.Error(), "HTTP 403:") {
+				return errors.New("expected HTTP 403 from daemon")
+			}
+			return err
+		})
+	}
+	t.Run("revoked-approver", func(t *testing.T) {
+		name := strings.TrimPrefix(verb.ApprovedBy, "ssh:")
+		revokeSeeded(t, f.creds, name, f.now)
+		defer p.exec(t, "UPDATE approvers SET revoked_at=NULL WHERE name=?", name)
+		denyDispatch(t, input)
+	})
+	t.Run("superseded-approval", func(t *testing.T) {
+		p.exec(t, "UPDATE verb_requests SET outcome='superseded',approved_by=NULL,artifact=NULL,decision_ref=NULL WHERE request_id=?", card.Request)
+		defer p.exec(t, "UPDATE verb_requests SET outcome=?,approved_by=?,artifact=?,decision_ref=? WHERE request_id=?",
+			verb.Outcome, verb.ApprovedBy, verb.Artifact, verb.DecisionRef, card.Request)
+		denyDispatch(t, input)
+	})
+	sign := func(t *testing.T, expiry int64, signer func([]byte) []byte) []byte {
+		t.Helper()
+		digest, digestErr := hex.DecodeString(card.Digest)
+		challenge, challengeErr := hex.DecodeString(card.Challenge)
+		if digestErr != nil || challengeErr != nil || len(digest) != 32 || len(challenge) != 32 {
+			t.Fatal("fixture card lacks its original digest or challenge")
+		}
+		msg, err := approval.VerbMessage([32]byte(digest), [32]byte(challenge), expiry)
+		if err != nil {
+			t.Fatal(err)
+		}
+		return signer(msg)
+	}
+	t.Run("different-approver", func(t *testing.T) {
+		key := approvaltest.NewSigner(73)
+		seedApprover(t, f.creds, "other-finish-key", key.PublicKey(), card.CreatedAt-1)
+		artifact := sign(t, card.ExpiresAt, func(msg []byte) []byte { return key.Sign(approval.VerbNamespace, msg) })
+		p.exec(t, "UPDATE verb_requests SET artifact=? WHERE request_id=?", artifact, card.Request)
+		defer p.exec(t, "UPDATE verb_requests SET artifact=? WHERE request_id=?", verb.Artifact, card.Request)
+		denyDispatch(t, input)
+	})
+	t.Run("non-done-outcome", func(t *testing.T) {
+		in, record := input, *input.Record
+		record.Outcome = "pr-failed"
+		in.Record = &record
+		denyDispatch(t, in)
+	})
+	t.Run("scope-expiry", func(t *testing.T) {
+		// Give the signed card the later deadline so only the world scope expires at dispatch.
+		later, delayed, in := card, receipt, input
+		later.ExpiresAt = scopeExpiresAt + 2
+		delayed.Dispatch.StartedAt, delayed.Dispatch.ExpiresAt = scopeExpiresAt, later.ExpiresAt
+		raw := recordFixtureJSON(t, delayed)
+		p.exec(t, "UPDATE operator_action_steps SET receipt=? WHERE kind='v3-card' AND action_id=?", recordFixtureJSON(t, later), row.ID)
+		defer p.exec(t, "UPDATE operator_action_steps SET receipt=? WHERE kind='v3-card' AND action_id=?", recordFixtureJSON(t, card), row.ID)
+		p.exec(t, "UPDATE verb_requests SET expires_at=?,artifact=? WHERE request_id=?", later.ExpiresAt, sign(t, later.ExpiresAt, p.signVerb), card.Request)
+		defer p.exec(t, "UPDATE verb_requests SET expires_at=?,artifact=? WHERE request_id=?", card.ExpiresAt, verb.Artifact, card.Request)
+		p.exec(t, "UPDATE operator_action_steps SET created_at=? WHERE kind='pull-request' AND action_id=?", scopeExpiresAt, row.ID)
+		defer p.exec(t, "UPDATE operator_action_steps SET created_at=? WHERE kind='pull-request' AND action_id=?", j.PRStartedAt, row.ID)
+		p.exec(t, "UPDATE operator_action_steps SET receipt=? WHERE kind='record' AND action_id=?", raw, row.ID)
+		defer p.exec(t, "UPDATE operator_action_steps SET receipt=? WHERE kind='record' AND action_id=?", step.Receipt, row.ID)
+		in.Evidence = finishSHA(raw)
+		denyDispatch(t, in)
+	})
+	t.Run("stale-before-post", func(t *testing.T) { p.staleRecordRunner(t, turn, snapshot, log) })
+	t.Run("episode-lock-at-post", func(t *testing.T) {
+		bin, err := os.Executable()
+		if err != nil {
+			t.Fatal(err)
+		}
+		var witnessed bool
+		var diagnostic string
+		*p.recordGate = func(*http.Request) (bool, bool) {
+			argv := []string{bin, "-test.run=^TestOperatorFinishPushChildLock$", "--", "--finish-push-lock", f.c.Credentials, row.Episode}
+			result, err := checkrun.RunOutput(ctx, argv, f.home, activationTestBudget, []string{"GORACE=atexit_sleep_ms=0"}, 4096)
+			witnessed = err == nil && result.ExitCode == 0 && result.Stdout == "PASS\n"
+			diagnostic = result.Stdout + result.Stderr
+			return false, false
+		}
+		defer func() { *p.recordGate = func(*http.Request) (bool, bool) { return true, false } }()
+		refusal(t, nil, "HTTP 502", 1, turn)
+		if !witnessed {
+			t.Fatalf("episode lock was not held across the record POST: %s", diagnostic)
+		}
+	})
+	t.Run("stale-receipt-cas", func(t *testing.T) {
+		next := receipt
+		next.Ref = serviceHash([]byte("already observed fixture reference"))
+		stale := append(append([]byte(nil), step.Receipt...), '\n')
+		refusal(t, store.ErrOperatorConflict, "", 0, func() error {
+			return runnerWrite(f.creds, func(db *store.Credentials) error {
+				return db.AdvanceOperatorFinishRecord(ctx, key, next, stale, f.now)
+			})
+		})
+	})
+	t.Run("dispatch-row-state", func(t *testing.T) {
+		candidate := row
+		candidate.State = "running"
+		refusal(t, store.ErrOperatorConflict, "", 0, func() error {
+			_, _, _, _, err := f.db.ReadOperatorFinishDispatch(ctx, candidate, f.now)
+			return err
+		})
+	})
+	t.Run("dispatch-push-sha", func(t *testing.T) {
+		pushed := j.Pushed
+		pushed.SHA = p.start.Base.SHA
+		if pushed.SHA == card.SHA {
+			t.Fatal("fixture requires distinct base and pushed commits")
+		}
+		p.exec(t, "UPDATE operator_action_steps SET receipt=? WHERE kind='push' AND action_id=?", recordFixtureJSON(t, pushed), row.ID)
+		defer p.exec(t, "UPDATE operator_action_steps SET receipt=? WHERE kind='push' AND action_id=?", recordFixtureJSON(t, j.Pushed), row.ID)
+		refusal(t, store.ErrOperatorConflict, "", 0, func() error {
+			_, _, _, _, err := f.db.ReadOperatorFinishDispatch(ctx, row, f.now)
+			return err
+		})
+	})
+
+	world, err := sql.Open("sqlite", runnerDB(f.c.World))
+	if err != nil {
+		t.Fatal(err)
+	}
+	defer world.Close()
+	worldSQL := func(t *testing.T, query string, args ...any) {
+		t.Helper()
+		if _, err := world.ExecContext(ctx, query, args...); err != nil {
+			t.Fatal(err)
+		}
+	}
+	used := "world/episode-finish-used/" + strings.TrimPrefix(input.Record.Approval, "sha256:")
+	episode := "world/episode-finish/" + row.Episode
+	storeRecord := func(t *testing.T, record daemon.EpisodeFinish) string {
+		t.Helper()
+		raw := recordFixtureJSON(t, record)
+		ref := hashref.SumSHA256(raw).String()
+		worldSQL(t, "INSERT INTO objects(hash_ref,interface_hash_ref,semantic_id,provenance,payload) VALUES(?,?,?,?,?)",
+			ref, hashref.SumSHA256([]byte(daemon.EpisodeFinishV1)).String(), daemon.EpisodeFinishV1, "operator:episode-finish", raw)
+		return ref
+	}
+	setHead := func(t *testing.T, name, ref string) {
+		t.Helper()
+		worldSQL(t, "INSERT INTO epoch_registry_heads(registry_name,object_ref) VALUES(?,?)", name, ref)
+	}
+	clearHeads := func(t *testing.T) {
+		t.Helper()
+		worldSQL(t, "DELETE FROM epoch_registry_heads WHERE registry_name IN (?,?)", used, episode)
+	}
+	t.Run("mismatching-used-record", func(t *testing.T) {
+		record := *input.Record
+		record.PR.Number++
+		ref := storeRecord(t, record)
+		defer clearHeads(t)
+		setHead(t, used, ref)
+		refusal(t, nil, "inspect pull request "+input.Record.PR.URL, 1, func() error {
+			err := post(input)()
+			if err == nil || !strings.Contains(err.Error(), "HTTP 409:") {
+				return errors.New("expected HTTP 409 from daemon")
+			}
+			return err
+		})
+		setHead(t, episode, ref)
+		t.Run("runner-readback", func(t *testing.T) {
+			refusal(t, nil, "finish record at a mismatching head; inspect pull request "+input.Record.PR.URL, 0, turn)
+		})
+	})
+	t.Run("reply-ref-mismatch", func(t *testing.T) {
+		original := finishClient
+		defer func() { finishClient = original }()
+		defer clearHeads(t)
+		var afterEffect [7]string
+		finishClient = func(addr string) *client {
+			c := original(addr)
+			wrapped := c.http.Transport
+			c.http.Transport = finishTransport(func(r *http.Request) (*http.Response, error) {
+				res, err := wrapped.RoundTrip(r)
+				if err != nil || r.Method != http.MethodPost || r.URL.Path != "/v1/episodes/"+row.Episode+"/finish" || res.StatusCode != http.StatusOK {
+					return res, err
+				}
+				afterEffect = snapshot()
+				oldBody := res.Body
+				replacement := recordFixtureJSON(t, map[string]string{"record": serviceHash([]byte("foreign reply"))})
+				res.Body = io.NopCloser(strings.NewReader(string(replacement)))
+				res.ContentLength = int64(len(replacement))
+				return res, oldBody.Close()
+			})
+			return c
+		}
+		posts, reads := *p.recordPosts, log("reads")
+		err := turn()
+		if err == nil || !strings.Contains(err.Error(), "finish record is unproven; inspect pull request "+input.Record.PR.URL) ||
+			snapshot() != afterEffect || *p.recordPosts != posts+1 || log("reads") != reads {
+			t.Fatalf("runner credited a mismatching POST record reference: %v", err)
+		}
+	})
+}
--- a/cmd/ailang-worldd/operator_finish_record_test.go
+++ b/cmd/ailang-worldd/operator_finish_record_test.go
@@ -43,7 +43,13 @@
 		defer p.exec(t, "UPDATE operator_action_steps SET created_at=? WHERE kind='pull-request'", j.PRStartedAt)
 		noPost(t, store.ErrOperatorConflict)
 	})
-	*p.recordGate = func(*http.Request) (bool, bool) { return false, false }
+	var input daemon.FinishRequest
+	*p.recordGate = func(r *http.Request) (bool, bool) {
+		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
+			t.Error(err)
+		}
+		return false, false
+	}
 	if err := turn(); err == nil || !strings.Contains(err.Error(), "HTTP 502") {
 		t.Fatalf("the proof must be durable before POST: %v", err)
 	}
@@ -84,6 +90,7 @@
 			}
 		})
 	}
+	p.recordGuards(t, row, card, j, scopeExpiresAt, input, snapshot, log)
 	t.Run("lost-reply-once", func(t *testing.T) {
 		*p.recordGate = func(*http.Request) (bool, bool) { return true, true }
 		priorPosts := *p.recordPosts
@@ -91,6 +98,11 @@
 		if err := turn(); err == nil || !strings.Contains(err.Error(), "HTTP 502") {
 			t.Fatalf("record POST did not commit before the lost reply: %v", err)
 		}
+		t.Run("stale-receipt-writer", func(t *testing.T) {
+			p.staleRecordRunner(t, func() error {
+				return f.env.recordFinish(ctx, f.c, f.h, f.src)
+			}, snapshot, log)
+		})
 		recorded := serviceFileHash(f.c.World)
 		if err := turn(); err != nil || *p.recordPosts != priorPosts+1 || recorded != serviceFileHash(f.c.World) ||
 			refs() != remote || log("writes") != writes || pushes() != push {
--- a/host/daemon/episode_finish.go
+++ b/host/daemon/episode_finish.go
@@ -234,10 +234,7 @@
 		return
 	}
 	episodeHead := finishHead(episode)
-	usedHead := ""
-	if record.Outcome == "done" {
-		usedHead = "world/episode-finish-used/" + strings.TrimPrefix(record.Approval, "sha256:")
-	}
+	usedHead := "world/episode-finish-used/" + strings.TrimPrefix(record.Approval, "sha256:")
 	conflict := func() {
 		reason := "finish approval already consumed\nwhy: done is single use\nnext: inspect the episode report"
 		if observed {
@@ -248,25 +245,23 @@
 	var obj store.Object
 	var previous hashref.HashRef
 	var repair bool
-	if usedHead != "" {
-		ref, found, err := d.store.GetRegistryHead(ctx, usedHead)
-		if err != nil {
-			d.writeInternalError(w, r, err)
+	ref, found, err := d.store.GetRegistryHead(ctx, usedHead)
+	if err != nil {
+		d.writeInternalError(w, r, err)
+		return
+	}
+	if found {
+		if !observed {
+			conflict()
 			return
 		}
-		if found {
-			if !observed {
-				conflict()
-				return
-			}
-			var old EpisodeFinish
-			obj, found, err = d.store.GetObject(ctx, ref)
-			if err != nil || !found || obj.SemanticID != EpisodeFinishV1 || json.Unmarshal(obj.Payload, &old) != nil || !old.MatchesObserved(*record) {
-				conflict()
-				return
-			}
-			evidence.Previous, repair = old.Previous, true
+		var old EpisodeFinish
+		obj, found, err = d.store.GetObject(ctx, ref)
+		if err != nil || !found || obj.SemanticID != EpisodeFinishV1 || json.Unmarshal(obj.Payload, &old) != nil || !old.MatchesObserved(*record) {
+			conflict()
+			return
 		}
+		evidence.Previous, repair = old.Previous, true
 	}
 	if observed {
 		if evidence.Previous != "" {
@@ -289,6 +284,9 @@
 		obj = store.Object{Hash: hashref.SumSHA256(payload), InterfaceHash: hashref.SumSHA256([]byte(EpisodeFinishV1)),
 			SemanticID: EpisodeFinishV1, Provenance: "operator:episode-finish", Payload: payload}
 	}
+	if record.Outcome != "done" {
+		usedHead = ""
+	}
 	err = d.store.CommitFinishRecord(ctx, episodeHead, usedHead, previous, obj, repair)
 	if store.IsRegistryCASConflict(err) {
 		conflict()
--- a/host/daemon/episode_finish_round2_test.go
+++ b/host/daemon/episode_finish_round2_test.go
@@ -0,0 +1,97 @@
+package daemon
+
+import (
+	"encoding/json"
+	"net/http"
+	"os"
+	"path/filepath"
+	"strings"
+	"testing"
+
+	"github.com/sunholo-data/ailang-world/host/broker"
+	"github.com/sunholo-data/ailang-world/host/hashref"
+)
+
+func TestEpisodeFinishTerminalApprovalReuse(t *testing.T) {
+	d := newHandlerDaemon(t)
+	pinFinishClock(d, finishClockAt)
+	scopeText := finishScopeAt(finishClockAt + 900)
+	scope, err := broker.ParseFinishApprovalScope(scopeText)
+	if err != nil {
+		t.Fatal(err)
+	}
+	ctx := boundedTestContext(t)
+	worldBytes := func(t *testing.T) string {
+		t.Helper()
+		raw, err := os.ReadFile(d.cfg.DBPath)
+		if err != nil {
+			t.Fatal(err)
+		}
+		return hashref.SumSHA256(raw).String()
+	}
+	post := func(in FinishRequest) (int, string) {
+		t.Helper()
+		proof := finishProofFile(t, d, in.Phase, finishClockAt+100, 0o600)
+		w := finishRoute(t, d, in, proof, "")
+		return w.Code, w.Body.String()
+	}
+	code, body := post(FinishRequest{Phase: "approve", Scope: scopeText})
+	var approval FinishApproval
+	if code != http.StatusOK || json.Unmarshal([]byte(body), &approval) != nil {
+		t.Fatalf("approve: %d %s", code, body)
+	}
+	record := EpisodeFinish{Episode: "ep1", Branch: scope.Head, Commit: scope.SHA, Remote: scope.Remote,
+		Approval: approval.Approval, Outcome: "done", PR: FinishPR{URL: "https://github.com/o/r/pull/1", Number: 1}}
+	in := FinishRequest{Phase: "record", Record: &record}
+	used := "world/episode-finish-used/" + strings.TrimPrefix(approval.Approval, "sha256:")
+	heads := func(t *testing.T) [2]hashref.HashRef {
+		t.Helper()
+		var result [2]hashref.HashRef
+		for i, name := range []string{finishHead("ep1"), used} {
+			ref, _, err := d.store.GetRegistryHead(ctx, name)
+			if err != nil {
+				t.Fatal(err)
+			}
+			result[i] = ref
+		}
+		return result
+	}
+	for _, field := range []string{"action", "evidence"} {
+		t.Run("unexpected-"+field, func(t *testing.T) {
+			attempt := in
+			if field == "action" {
+				attempt.Action = "unrelated-action"
+			} else {
+				attempt.Evidence = "unrelated-evidence"
+			}
+			proof := finishProofFile(t, d, in.Phase, finishClockAt+100, 0o600)
+			path := filepath.Join(filepath.Dir(d.credentialsPath), "operator-proofs", "ep1.json")
+			before := worldBytes(t)
+			w := finishRoute(t, d, attempt, proof, "")
+			if w.Code != http.StatusForbidden || !strings.Contains(w.Body.String(), "unexpected dispatch evidence") ||
+				heads(t) != [2]hashref.HashRef{} || worldBytes(t) != before {
+				t.Fatalf("terminal %s evidence was not refused before writing: %d %s", field, w.Code, w.Body)
+			}
+			if _, err := os.Stat(path); err != nil {
+				t.Fatalf("refusal consumed the terminal proof: %v", err)
+			}
+		})
+	}
+	if code, body := post(in); code != http.StatusOK {
+		t.Fatalf("record done: %d %s", code, body)
+	}
+	done := heads(t)
+	if done[0].IsZero() || done[0] != done[1] {
+		t.Fatalf("done did not consume the approval: %v", done)
+	}
+	for _, outcome := range []string{"pr-failed", "ambiguous"} {
+		t.Run(outcome, func(t *testing.T) {
+			record.Outcome = outcome
+			before := worldBytes(t)
+			code, body := post(in)
+			if code != http.StatusConflict || !strings.Contains(body, "done is single use") || heads(t) != done || worldBytes(t) != before {
+				t.Fatalf("consumed approval changed a terminal record: %d %s", code, body)
+			}
+		})
+	}
+}
--- a/host/store/episode_finish_record_test.go
+++ b/host/store/episode_finish_record_test.go
@@ -10,7 +10,7 @@
 
 func TestCommitFinishRecord(t *testing.T) {
 	const episode, used = "world/episode-finish/test", "world/episode-finish-used/test"
-	for _, mode := range []string{"fresh", "used-only", "old-with-newer-head", "foreign-used", "rollback", "terminal-failure"} {
+	for _, mode := range []string{"fresh", "used-only", "old-with-newer-head", "foreign-used", "repair-foreign-used", "rollback", "terminal-failure"} {
 		t.Run(mode, func(t *testing.T) {
 			s := openMem(t)
 			ctx := boundedTestContext(t)
@@ -45,7 +45,7 @@
 			case "old-with-newer-head":
 				put(used, next)
 				put(episode, newer)
-			case "foreign-used":
+			case "foreign-used", "repair-foreign-used":
 				put(used, newer)
 			case "terminal-failure":
 				usedName = ""
@@ -57,9 +57,14 @@
 				}
 			}
 			before := heads()
-			repair := mode == "used-only" || mode == "old-with-newer-head"
+			repair := mode == "used-only" || mode == "old-with-newer-head" || mode == "repair-foreign-used"
 			err := s.CommitFinishRecord(ctx, episode, usedName, old.Hash, next, repair)
 			switch mode {
+			case "repair-foreign-used":
+				_, found, readErr := s.GetObject(ctx, next.Hash)
+				if !IsRegistryCASConflict(err) || heads() != before || found || readErr != nil {
+					t.Fatalf("repair accepted a foreign used head or leaked a record: %v %v", err, readErr)
+				}
 			case "old-with-newer-head", "foreign-used":
 				if !IsRegistryCASConflict(err) || heads() != before {
 					t.Fatalf("%s: conflict wrote heads: %v", mode, err)
````

