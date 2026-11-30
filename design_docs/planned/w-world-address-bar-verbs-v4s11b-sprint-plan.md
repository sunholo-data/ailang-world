# w-world-address-bar-verbs-v4 — S11b sprint plan

## 0. Scope and outcome

**Outcome A for the planned landing**, M1 → M2 → M3. M1 closes the five judge-457 test gaps and has an empty production diff. M2 extends the single terminal PR query and its process boundary. M3 uses it after an observed push to create the authorized label and PR, reconcile lost responses and show the exact PR URL. §4 lists the outside evidence required before execution. If a gate cannot be closed within the sprint, cut M3 before M2. M1 is required in every outcome.

Row 243, iteration 458. The reviewed r1 design (quorum r2 PROCEED 3/3), the previous S11 plan §8 and record 457's **Next** govern the scope. D-WORLD-120 = A admits both draft and ready within the signed card's scope. The planner and executor are `codex:gpt-6.2-sol`. The controller owns Git writes and the real-listener and Chrome runs.

## 1. Measurements

### 1.1 Base and provenance

| Input | Evidence at pick |
|---|---|
| Base | `a9c6c39fe69dbe817ddb5f946a93f974f666e7ff`, `origin/dev`. Sprint worktree starts clean at this SHA. |
| S11 product | `git diff --stat 04ad1e5d a9c6c39f -- cmd host docs app` empty. Control `git diff --stat c0e597a6 04ad1e5d -- cmd host docs app` measured 17 files, +700/−34. |
| Judge and prior instrumentation | Judge-457 PASS 84. The five byte-exact edits come from `world-iter457/judge/jmut.py`. Its controller route and broker logs reproduce the env survivor. The guard establishes removal of registry authority and accepts an empty scrubbed environment. |
| Immutable inputs | Design §§2.2, 3.1–3.3, 4.3, 5.6, 6–8, 10, 11 E2/E5. Preceding S11 §§1.4, 1.5, 5–8 and Appendix P. Judge-454 N3 and the judge-456 carries are recorded in §8. |
| Controller baselines | `$HOME/.ailang/state/world-iter458/base` at this SHA. Older comparison reference `world-iter457/base` at `c0e597a6`. §4 lists the baseline marker and exact guard commands. |

### 1.2 Size and cut

Cap **1,400 changed lines**, cumulative `git diff -M --numstat <B> HEAD -- cmd host docs app`. The planner uses read-only `git diff --no-index -M --numstat` on the equivalent exported trees and checks against `numstat.sh`. Unfiltered stage totals are shown as well. The two mission plan artifacts are excluded from the product snapshots.

| Milestone | Files | Added | Deleted | Changed cumulative | Unfiltered product | Increment |
|---|---:|---:|---:|---:|---:|---:|
| M1 | 3 | 137 | 8 | 145 | 145 | 145 |
| M2 | 10 | 410 | 51 | 461 | 461 | 316 |
| M3 | 21 | 1217 | 80 | 1297 | 1297 | 836 |


````text numstat-M1
79	3	cmd/ailang-worldd/operator_finish_push_test.go
15	0	host/store/operator_finish_push_test.go
43	5	host/worktree/push_test.go
NUMSTAT_TOTAL 137 8 145
````



````text numstat-M2
91	23	cmd/ailang-worldd/episode_finish_dispatch.go
112	0	cmd/ailang-worldd/episode_finish_dispatch_test.go
7	6	cmd/ailang-worldd/episode_finish_m2_test.go
3	3	cmd/ailang-worldd/episode_finish_m3_test.go
8	4	cmd/ailang-worldd/operator_finish_auth.go
79	3	cmd/ailang-worldd/operator_finish_push_test.go
31	7	host/checkrun/checkrun.go
21	0	host/checkrun/checkrun_test.go
15	0	host/store/operator_finish_push_test.go
43	5	host/worktree/push_test.go
NUMSTAT_TOTAL 410 51 461
````



````text numstat-M3
91	23	cmd/ailang-worldd/episode_finish_dispatch.go
112	0	cmd/ailang-worldd/episode_finish_dispatch_test.go
7	6	cmd/ailang-worldd/episode_finish_m2_test.go
3	3	cmd/ailang-worldd/episode_finish_m3_test.go
8	4	cmd/ailang-worldd/operator_finish_auth.go
15	6	cmd/ailang-worldd/operator_finish_push.go
83	4	cmd/ailang-worldd/operator_finish_push_test.go
29	15	cmd/ailang-worldd/operator_finish_readback.go
218	0	cmd/ailang-worldd/operator_finish_remote.go
279	0	cmd/ailang-worldd/operator_finish_remote_test.go
5	1	cmd/ailang-worldd/operator_finish_runner.go
1	1	cmd/ailang-worldd/operator_runner.go
21	3	docs/QUICKSTART.md
31	7	host/checkrun/checkrun.go
21	0	host/checkrun/checkrun_test.go
5	1	host/daemon/surface_operator_read.go
11	1	host/store/operator_finish.go
15	0	host/store/operator_finish_push_test.go
98	0	host/store/operator_finish_remote.go
121	0	host/store/operator_finish_remote_test.go
43	5	host/worktree/push_test.go
NUMSTAT_TOTAL 1217 80 1297
````


### 1.3 Baseline, race budgets and timings

The CI per-package race limit is 900 s (`scripts/verify_go.sh:162`). Merge CI run [46316601374](https://github.com/sunholo-data/ailang-world/actions/runs/46316601374) passed all three checks per record 457. The connected Actions tool requires reauthentication and the run page was unavailable. **PENDING — controller to measure** the exact cmd/daemon package seconds from that run's race log. No timings are inferred from the verdict. With a controller-provided race job log, count the exact package summary lines using `/bin/bash -c 'grep -E "github.com/sunholo-data/ailang-world/(cmd/ailang-worldd|host/daemon)[[:space:]]" "$1"' bash /path/to/46316601374-race.log`.

The controller's base capture ended in `ALL_DONE for a9c6c39fe69dbe817ddb5f946a93f974f666e7ff`. Pristine cmd plain 337.911 s / 11 reds, daemon plain 3 reds, daemon race 999.409 s / 4 reds (the fourth is `TestSeToolsRunBenchmarkTasksEndToEnd`), verifygate 170.565 s / 0 reds and broker 255.062 s / 1 red. The loaded pristine daemon race time is already over the CI package bound. Iteration 457’s matching reference has 11/3/0/0 reds for cmd plain, daemon race, verifygate and broker respectively. The outside comparison uses iteration 458’s sets and reports timing separately. The controller rechecks the CI bound on the merge runner. Both runner and V3 card clocks are injected. The route turns use nil stop and tick channels, with the rig's test budgets. The tests avoid the real runner heartbeat deadline. `TMPDIR` is scoped to the sticky-parent acceptance invocation.

| New or extended test | Sandbox race result |
|---|---|
| `TestOperatorFinishRouteWorker/push/{busy,foreign-start-remote,receipt-before,once}` | **PENDING-OUTSIDE** through `outside.sh … focused`. The controller's corrected-M1 scratch run is recorded in §1.5. The helper `TestOperatorFinishPushChildLock` is skipped standalone and measured inside `push/once`. |
| `TestOperatorFinishRouteWorker/pr/*` | **PENDING-OUTSIDE** through `outside.sh … focused`. The new rows reuse the route setup, real listener, fake gh and temporary bare Git evidence. |
| `TestFinishProductionGHIdentity` and strengthened `TestFinishProductionGHArgv` | Paired sandbox-safe measurements below. |
| `host/daemon` | Zero new top-level tests. Existing `TestOperatorFinishLinkedCard` and `TestOperatorCardAssets` contribute to the outside 12 s comparison, and the real route owns the new link assertions. |
| `host/checkrun`, `host/store`, `host/worktree` | Covered by named rows and final whole race fail-set comparison. §4 gives the command. |

| Pair | Base argv s | M2 argv s | M2 identity s | Added s | Base uptime | M2 uptime |
|---:|---:|---:|---:|---:|---|---|
| 1 | 0.61 | 0.60 | 1.07 | 1.07 | 1:07  4 users, load averages: 13.62 13.36 9.89 | 1:07  4 users, load averages: 13.41 13.32 9.90 |
| 2 | 1.11 | 0.62 | 0.96 | 0.96 | 1:08  4 users, load averages: 17.27 14.27 10.38 | 1:08  4 users, load averages: 19.73 14.83 10.60 |
| 3 | 1.03 | 0.61 | 1.64 | 1.64 | 1:08  4 users, load averages: 23.99 15.93 11.04 | 1:08  4 users, load averages: 25.35 16.34 11.21 |

Sandbox-safe paired minimum added **0.96 s**. The final aggregate caps require the real route and daemon runs outside.

The new sandbox-safe package tests also passed one stage race reading at load 17.52 / 19.34 / 18.05. `TestCheckrunCompleteOutput` took 0.04 s, `TestOperatorFinishRemoteSteps` took 2.54 s and `TestPushIsolatedPassesAllowlistedEnv` took 0.16 s. All three are absent at base. Their whole-package deltas remain pending.

**PENDING — controller to measure:** `/bin/bash "$S/outside.sh" "$S/st-M3" M3 whole` and the per-stage `focused` commands in §4. Compile-only runs are not race readings.

The base CI Chrome probe used `grep -rn WORLD_CHROME .github/` 0 hits, positive control `grep -c 'go test' .github/workflows/ci.yml` 9. Existing walk-throughs are skipped in CI. §4 requires three outside base/stage pairs with uptime.

### 1.4 Production callers

The census excludes test files, declaration lines and comments. `callers.sh` checks the exact counts, with an injected `PutVerbRequest` call count increase of one and separate production-file and test-hook controls. The direct exec/context-root inventory is byte-identical, 86 sites, with four isolated/complete-output wrapper calls. M2 moves the former readiness launch to the common bounded dispatcher, leaving one wrapper channel for GitHub. The S11 push, terminal effect and terminal cleanup sites remain as shown.

| Census row | Pattern | Base | M1 | M2 | M3 |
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
| `dispatch-label` | `seam\.CreateLabel\(` | 1 | 1 | 1 | 2 |
| `dispatch-view-pr` | `seam\.ViewPR\(` | 1 | 1 | 1 | 2 |
| `dispatch-create-pr` | `seam\.CreatePR\(` | 1 | 1 | 1 | 2 |
| `create-label-all` | `\.CreateLabel\(` | 1 | 1 | 1 | 2 |
| `view-pr-all` | `\.ViewPR\(` | 1 | 1 | 1 | 2 |
| `create-pr-all` | `\.CreatePR\(` | 1 | 1 | 1 | 2 |
| `finish-record` | `Phase: "record"` | 1 | 1 | 1 | 1 |
| `finish-detach` | `finishDetach\(` | 2 | 2 | 2 | 2 |
| `finish-revoke` | `revoke\(\)` | 2 | 2 | 2 | 2 |
| `v3-put` | `\.PutVerbRequest\(` | 2 | 2 | 2 | 2 |
| `v3-consume` | `\.ConsumeVerbRequest\b` | 1 | 1 | 1 | 1 |
| `card-live-read` | `\.OperatorCardLive\(` | 1 | 1 | 1 | 1 |
| `card-live-guard` | `operatorCardLive\(` | 3 | 3 | 3 | 3 |
| `card-link` | `\.LinkOperatorFinishCard\(` | 1 | 1 | 1 | 1 |
| `card-read` | `\.OperatorFinishCard\(` | 5 | 5 | 5 | 6 |
| `card-select` | `\.NextOperatorFinishCard\(` | 1 | 1 | 1 | 1 |
| `finish-select` | `\.NextOperatorFinish\(` | 1 | 1 | 1 | 1 |
| `label-probe-site` | `"label", "list"` | 2 | 2 | 2 | 2 |
| `auth-prepare` | `\.prepare\(ctx\)` | 2 | 2 | 2 | 2 |
| `reusable-approval` | `finishReusableApproval\(` | 1 | 1 | 1 | 1 |
| `poll-verb` | `pollVerbRequest\(` | 2 | 2 | 2 | 2 |
| `recheck-verb` | `authority\.RecheckVerb\(` | 1 | 1 | 1 | 1 |
| `decision-read-back` | `readBackFinishDecision\(` | 2 | 2 | 2 | 2 |
| `live-runner` | `liveRunner\(` | 6 | 6 | 6 | 7 |
| `push-reservation` | `\.ReserveOperatorFinishPush\(` | 1 | 1 | 1 | 1 |
| `read-back-turn` | `readBackFinishCard\(` | 1 | 1 | 1 | 1 |
| `pre-dispatch-fence` | `finishPreDispatchFence\(` | 2 | 2 | 2 | 3 |
| `cancel-unstarted` | `\.CancelUnstartedOperatorAction\(` | 1 | 1 | 1 | 1 |
| `verb-request-read` | `\.VerbRequest\(ctx` | 5 | 5 | 5 | 5 |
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
| `step-observe` | `\.ObserveOperatorStep\(` | 3 | 3 | 3 | 4 |
| `remote-boundary` | `remoteBoundary\(` | 2 | 2 | 2 | 3 |
| `remote-ref-parse` | `finishRemoteRef\(` | 2 | 2 | 2 | 2 |
| `runner-remote-turn` | `\.finishRemote\(` | 0 | 0 | 0 | 1 |
| `remote-select` | `\.NextOperatorFinishRemote\(` | 0 | 0 | 0 | 1 |
| `remote-advance` | `\.AdvanceOperatorFinishRemote\(` | 0 | 0 | 0 | 1 |
| `exact-ref-read` | `readFinishRemoteRef\(` | 0 | 0 | 0 | 2 |
| `verified-card` | `verifiedFinishCard\(` | 0 | 0 | 0 | 2 |
| production-test-hooks | Added hook fields | 0 | 0 | 0 | 0 |
| production-files-changed | Non-test Go and served assets under cmd and host | 0 | 0 | 3 | 11 |
| direct exec and context roots | `exec.Command*` and production context roots | 86 | 86 | 86 | 86 |
| isolated and complete-output wrappers | `.RunIsolated` and `.RunOutput` | 4 | 4 | 4 | 4 |

### 1.5 Decisions and premises, settled first

**M1 exact text and control.** The exact five edits each match once on the base and are checked again against each stage by the mutation instrument. At base the locations are `host/worktree/push.go:22`, `cmd/ailang-worldd/operator_finish_push.go:77`, `host/store/operator_finish_push.go:40`, `cmd/ailang-worldd/operator_finish_push.go:67` and `:137`. The positive control matches the actual base push launch and the dispatch-version change. The fake Git environment witness proves values reached the spawned process. The independent lock open takes place synchronously inside the fake push child. The store test selects its own reservation before changing only the push owner. A mismatched recorded start is tested with an already dispatched step and matching remote ref, so F6 cannot independently make the test pass. The receipt fixture preloads the remote with the approved SHA to force a nonempty `Before`.

**One PR seam.** The base `cmd/ailang-worldd/episode_finish_dispatch.go:106–107` has one `ViewPR` and requests four fields. The S11 plan's `:100–101` points to older line numbers. The terminal retains `pr view <branch> -R <repo>`, treats only open PRs as reusable, and uses the same extended JSON decoder as the runner. The runner asks for two candidates with `pr list -R <repo> --head <branch> --state all --limit 2`, then compares the actual head repository owner/name and ref, OID, base ref, title and body digests, draft and `ailang-world` label. GitHub CLI's head filter accepts a bare branch. Checking repository and base after the query keeps a fork or another base from turning a mismatch into apparent absence. A result needs an ID, a positive PR number and the exact canonical URL. Multiple candidates, truncated output, and malformed reads fail closed. [GitHub CLI list fields and flags](https://cli.github.com/manual/gh_pr_list), [GitHub CLI view fields](https://cli.github.com/manual/gh_pr_view), [GitHub CLI query shapes](https://raw.githubusercontent.com/cli/cli/trunk/api/query_builder.go).

**Output premise corrected.** The existing shared process wrapper kept only `HeadBytes=400` of stdout (`host/checkrun/checkrun.go:55–75` on base). The first duplicate mutation survived because its long reply was already truncated before the identity check. M2 captures a complete bounded GitHub response at that same execution site, 1 MiB for two JSON-escaped bodies capped at 60,000 bytes each (`host/approval/verb.go:44`), and treats overflow as an error. The diagnostic stderr cap and all existing check runs keep their original limits. The pinned runner `gh` gets its existing HOME/PATH allowlist and `GH_PROMPT_DISABLED=1`, `GIT_TERMINAL_PROMPT=0` with the same ten-second per-call budget as readiness. The terminal retains its inherited, scrubbed checkrun path and 30-second bound. `TestFinishProductionGHArgv` retains the original label/create/flags checks and adds the exact extended terminal lookup argv. The runner fake models the real terminal PR create URL reply and original four query fields, with the new JSON fields documented above.

**M3 applies the existing authorizations.** Under the episode lock, the runner selects the awaiting action only after an observed, owner-matching push and checks the exact frozen card, signed scope and typed receipt. A new effect requires F6, a fresh verified linked key/decision, the exact ref still at the approved OID, and a live runner CAS. The earlier of the signed card/approval deadlines caps new dispatch. Every turn queries for the exact PR before a new GitHub write. A pre-existing exact PR is observed with zero writes. For an absent PR, live label lookup plus the signed `CreateLabel` bit gates label creation. A label reply lost after sending leaves a version 2 reservation; only an exact live label observation advances it. A PR is dispatched at most once for its identity, using the frozen title/body/head/base and draft bit. An error or timeout leaves version 2. Exact positive read-back takes it to observed even after expiry. Missing, failed, mismatched or stale evidence leaves the step available for read-only reconciliation. The action card and CLI display only the canonical URL for the push receipt's repository, and the card link appears on reload.

**Schema 10 and row 275.** Base `host/store/operator_schema.sql:48–61` admits `label` and `pull-request`, reserved/observed phases, integer versions and a BLOB on observation. Each new external write has a version 1 reservation, advances to version 2 and pins its dispatch time before the child, then records the observation at version 3. A pre-existing verified PR can be observed from version 1 directly at version 2. The step's identity carries the same linked request and decision as the observed push. There is no migration and no operator-action state or state transition change. PR #745's operator-action drift sketch needs no new case. The card keeps `awaiting-pr-confirmation` while World record and cleanup are pending.

**Additional premise and boundary.** `record-observed` has zero hits in `cmd host docs` at base, positive control `Phase: "record"` in `cmd/ailang-worldd/episode_finish.go:487`. The daemon's route only admits `approve` and `record` (`host/daemon/episode_finish.go:154–157`) and its record writes the used head and episode head separately (`:231–237`). Item 3 therefore needs its own admitted and transactional slice. Its receipt and cleanup are carried with the measured surface in §8. This sprint's new code implements bounded Git/GitHub and SQLite effect boundaries using the existing store journal transition model. There are no new pure operator-action transitions, kernel laws or `.ail` files.

**Round 2.** The controller's pre-commit M1 focused run failed in `push/foreign-start-remote` because `update-ref` tried to point the bare remote at `card.SHA` before that repository had the object (Git rc 128, route worker 16.10 s). The log is `$S/accept.M1.outside.M67hd3/cmd-focused.raw`. On the controller's corrected M1 scratch copy the full route worker passed (rc 0, 11.3 s). Dropping the recorded-remote check with `j-remote-check-dropped` made the row return `<nil>` where it required `finish outcome uncertain`. All three stages now use the same fixture push as `push/receipt-before` to transfer the object and set the ref, then delete the ref on cleanup. The row still requires refusal and unchanged state. §5.4 records the fixture audit. The per-stage outside gates in §4 remain due.

## 2. Milestones and gates

| Gate | Measurement and stop condition |
|---|---|
| 1. Scope and boundaries | Scope lists and cumulative snapshot STATUS agree. M1 is test-only. The cited census includes every previous row, an injected caller control, and one new runner caller each for `CreateLabel` and `CreatePR`. Their only route is from a verified linked card and an observed push. Exactly one `ViewPR` definition. Context roots and direct subprocess sites are identical and production test-hook count is zero. |
| 2. Refusal and crash evidence | Route refusals assert classified error, exact temporary bare refs, push log, GitHub write log and the enumerated read calls, action and V3 rows, receipt bytes, counters and status line. Store refusals compare full `cardState`. For lost write replies, tests compare the known first dispatch and subsequent unchanged read-only turns separately. |
| 3. Operating envelope | Test compile, native + Linux vet, touched-file gofmt, pinned `verify_ail.sh`, whole `host/verifygate` and named broker guard. Whole-package fail sets require a firing parser and bounded timeout. Absolute Git/GitHub tools, per-process scratch state, and sticky-parent regression runs. |
| 4. Time and delivery | Whole cmd/daemon race per-package 900 s. Added focused race budgets ≤15 s and ≤12 s respectively, minimum of three paired readings. Chrome existing walkthroughs use at least three pairs outside. §7 replay marker and byte-identical round-trip required on each stage. |
| 5. Mutation | Exact base edits for M1 and changed-context anchors for M2/M3. Apply count and hash, compile fence, exact test row and failure text with a live control, then restore by hash. A sandbox denial is pending evidence. A confirmed survivor outside returns the plan with the ledger before the executor. |

## 3. Operator output

M1 produces an empty product and golden/asset diff. M2 extends remote reads while preserving the terminal flow. M3 shows three exact messages after the push. In order they say that the PR is pending, that it was dispatched and GitHub is being checked, and that the exact PR URL is ready with the finish record and cleanup pending. The action card links to the observed PR on reload. GitHub shows the `ailang-world` label and the approved draft or ready mode. The existing push refusal and expiry messages remain part of the gate matrix.

`TestOperatorFinishRouteWorker/push/once` and `TestOperatorFinishRouteWorker/pr/foreign-create-url`, `pr/lost-reply` and `pr/existing` execute the CLI and real daemon reads against the printed QUICKSTART fixtures. They substitute only the fixture identifiers and URL. Both already shipped browser walkthroughs still execute their printed input.

## 4. Acceptance, timing and fail sets

The controller runs the following in Bash after the baseline data for the needed legs is available. `focused` encompasses named tests, 1777 parent, paired race, verifygate and broker. The named-mutant ledger runs separately below, with `MUTANT_SANDBOX` unset. Chrome and real listeners are **UNINFORMATIVE UNDER SANDBOX**. No Chrome product leg is added. The browser comparison re-runs the existing start and finish walkthroughs because the action card's HTML changes in M3. Whole `cmd/ailang-worldd` and `host/daemon` comparisons are controller-only.

````bash outside-commands
set -euo pipefail
STATE="$HOME/.ailang/state/world-iter458"
S="$STATE/plan-scratch"
unset PLAN_REHEARSE MUTANT_SANDBOX
for M in M1 M2 M3; do
  OUTSIDE_SKIP_NAMED=1 /bin/bash "$S/outside.sh" "$S/st-$M" "$M" focused
  /bin/bash "$S/named-mutants.sh" "$S/st-$M" "$S/outside-mutants-$M-$(date +%s)" "$M"
  OUTSIDE_SKIP_GUARDS=1 CHROME_READINGS=3 /bin/bash "$S/outside.sh" "$S/st-$M" "$M" chrome
done
# PENDING — controller to measure after ALL_DONE for the given base.
/bin/bash "$S/outside.sh" "$S/st-M3" M3 whole
````

Commands in the mutation ledger marked `PENDING-OUTSIDE` are exact subprocess commands within the named-mutant harness. Its wrapper supplies tool pins, isolated AILANG state and the mutated scratch tree. A direct unmutated test invocation is a positive control only. §6 scripts print the firing parser controls and `ALL_DONE` last.

Whole compare uses `$STATE/base/<leg>.fails` from `a9c6c39f`, except cmd race, where the wrapper records a matched pristine base race fail set with the 11-test `-skip`. It requires `$STATE/baseline.done` to contain `ALL_DONE for a9c6c39fe69dbe817ddb5f946a93f974f666e7ff`. Nonzero with no qualified failure or any Go timeout is an instrument failure. The 11 real-binary CLI reds and the three daemon reds belong to the base. Load-sensitive failures must be attributed against base by the controller before deciding. The pristine broker leg already records `TestExecProbeNet6ForeignDialIsRetriedNotRefused`. This sprint makes no repair to those paths.

The Bash 3.2.57 rehearsal and gate receipts are below. The initial fast selector reached `TestOperatorCardAssets` and got a real listener denial, **UNINFORMATIVE UNDER SANDBOX**. It now runs under `outside.sh … focused`, which is also the exact broker subprocess and route follow-up command. The initial M2 duplicate mutation exposed the stdout precondition and was re-run against the corrected stage. The original M3 no-rebegin mutation survived because the INSERT predicate and the UPDATE CAS both checked the one source version. The final stage leaves the version and owner transition in the CAS and uses the INSERT predicate only to require an existing reservation. The named mutant then changes the sole version guard.

Final-stage semantic law inventory and self-test use the existing read-only Git index with `GIT_WORK_TREE` at the export. The report's tracked-file line counts exclude newly added files until commit; the validation arms still inspect the stage. The commit guard repeats it on the actual worktree. The comparator found 21 matching pre-existing golden/embedded asset hashes at every stage independently of the production census.


````text
M1
FAILSET_CONTROL host/store TestParserPositive
GATE_LOGS /Users/voightkampff/.ailang/state/world-iter458/plan-scratch/rt-final-gates/gates.M1.2LN86p
LEG scope OK 3 files
LEG gofmt OK 0s
LEG build OK 4s
LEG vet OK 2s
LEG linux-vet OK 4s
LEG test-compile OK 4s
LEG verify-ail OK 46s
FAILSET_CONTROL host/store TestParserPositive
host/verifygate TestMissionConfigDefaultFlowIntegration
LEG semantic-inventory-overlap OK 0s
LEG caller-census OK 23s
UNINFORMATIVE UNDER SANDBOX: /bin/bash /Users/voightkampff/.ailang/state/world-iter458/plan-scratch/rt-final-tools/outside.sh /Users/voightkampff/.ailang/state/world-iter458/plan-scratch/st-M1 M1 focused (broker subprocess driver binds)
LEG accept-fast OK 48s
GATE_RESULT issue=1
ALL_DONE

M1 quiet retry rc=0
FAILSET_CONTROL host/store TestParserPositive
GATE_LOGS /Users/voightkampff/.ailang/state/world-iter458/plan-scratch/rt-quiet-gates/gates.M1.NMk6AO
LEG scope OK 3 files
LEG gofmt OK 0s
LEG build OK 1s
LEG vet OK 1s
LEG linux-vet OK 0s
LEG test-compile OK 3s
LEG verify-ail OK 21s
FAILSET_CONTROL host/store TestParserPositive
LEG verifygate OK by fail set
LEG semantic-inventory-overlap OK 0s
LEG caller-census OK 9s
UNINFORMATIVE UNDER SANDBOX: /bin/bash /Users/voightkampff/.ailang/state/world-iter458/plan-scratch/outside.sh /Users/voightkampff/.ailang/state/world-iter458/plan-scratch/st-M1 M1 focused (broker subprocess driver binds)
LEG accept-fast OK 25s
GATE_RESULT issue=0
ALL_DONE

M2
FAILSET_CONTROL host/store TestParserPositive
GATE_LOGS /Users/voightkampff/.ailang/state/world-iter458/plan-scratch/rt-final-gates/gates.M2.iQVIbr
LEG scope OK 10 files
LEG gofmt OK 0s
LEG build OK 6s
LEG vet OK 3s
LEG linux-vet OK 2s
LEG test-compile OK 4s
LEG verify-ail OK 56s
FAILSET_CONTROL host/store TestParserPositive
host/verifygate TestMissionConfigDefaultFlowIntegration
LEG semantic-inventory-overlap OK 0s
LEG caller-census OK 19s
UNINFORMATIVE UNDER SANDBOX: /bin/bash /Users/voightkampff/.ailang/state/world-iter458/plan-scratch/rt-final-tools/outside.sh /Users/voightkampff/.ailang/state/world-iter458/plan-scratch/st-M2 M2 focused (broker subprocess driver binds)
LEG accept-fast OK 31s
GATE_RESULT issue=1
ALL_DONE

M2 quiet retry rc=0
FAILSET_CONTROL host/store TestParserPositive
GATE_LOGS /Users/voightkampff/.ailang/state/world-iter458/plan-scratch/rt-quiet-gates/gates.M2.RLqtNb
LEG scope OK 10 files
LEG gofmt OK 0s
LEG build OK 1s
LEG vet OK 1s
LEG linux-vet OK 1s
LEG test-compile OK 4s
LEG verify-ail OK 21s
FAILSET_CONTROL host/store TestParserPositive
LEG verifygate OK by fail set
LEG semantic-inventory-overlap OK 0s
LEG caller-census OK 6s
UNINFORMATIVE UNDER SANDBOX: /bin/bash /Users/voightkampff/.ailang/state/world-iter458/plan-scratch/outside.sh /Users/voightkampff/.ailang/state/world-iter458/plan-scratch/st-M2 M2 focused (broker subprocess driver binds)
LEG accept-fast OK 19s
GATE_RESULT issue=0
ALL_DONE

M3
FAILSET_CONTROL host/store TestParserPositive
GATE_LOGS /Users/voightkampff/.ailang/state/world-iter458/plan-scratch/rt-final-gates/gates.M3.CCfOfQ
LEG scope OK 21 files
LEG gofmt OK 0s
LEG build OK 9s
LEG vet OK 2s
LEG linux-vet OK 3s
LEG test-compile OK 4s
LEG verify-ail OK 68s
FAILSET_CONTROL host/store TestParserPositive
LEG verifygate OK by fail set
LEG semantic-inventory-overlap OK 0s
LEG caller-census OK 7s
UNINFORMATIVE UNDER SANDBOX: /bin/bash /Users/voightkampff/.ailang/state/world-iter458/plan-scratch/rt-final-tools/outside.sh /Users/voightkampff/.ailang/state/world-iter458/plan-scratch/st-M3 M3 focused (broker subprocess driver binds)
LEG accept-fast OK 19s
GATE_RESULT issue=0
ALL_DONE
````


````text
Round 1 Bash 3.2.57(1) receipts
env.sh rc=0 (sourced and standalone -u)
selectors.sh rc=0 (sourced and standalone -u), all referenced selectors found
callers.sh M1 rc=0, M2 rc=0, M3 rc=0
numstat.sh M1 rc=0, M2 rc=0, M3 rc=0, unfiltered totals independently match
accept.sh M2 sticky-parent sandbox fast rc=0
outside.sh focused, whole, chrome rehearsal dispatch rc=0 with PLAN_REHEARSE=1 (outside legs deferred)
commit-guards.sh rehearsal dispatch rc=0 with PLAN_REHEARSE=1 (outside legs deferred)
scripts/semantic_share.sh rc=0, scripts/test_semantic_share.sh rc=0, 10 arms
FAILSET_CONTROL host/store TestParserPositive
BASE_PAIR verifygate TestMissionConfigDefaultFlowIntegration rc=1 time=20.40s load=[25.29 22.93 17.49]
M1_PAIR verifygate TestMissionConfigDefaultFlowIntegration rc=1 time=20.38s load=[24.54 22.98 17.67]
Both fail the same private fixture's deadline. The full outside sweep remains required.
LOCK_CHILD_WITNESS held_rc=0 released_rc=1 (isolated harness only, route remains outside)
accept.sh via §7 M1 rc=0, M2 rc=0, M3 rc=0
snapshot.sh via §7 M1 rc=0, M2 rc=0, M3 rc=0
§7 apply fence rc=0, FINAL_APPLY_RC 0
gates.sh first local run M1 rc=1, M2 rc=1 (matched load-dependent fixture), M3 rc=0
named-mutants.sh cumulative M3 sandbox rehearsal rc=0, UNEXPECTED 0 and ALL_DONE
commit-M1, commit-M2, commit-M3 and outside-commands fences passed Bash 3.2 syntax check; execution pending outside
Cumulative MANIFEST.sha256 verification M1 rc=0 (3), M2 rc=0 (10), M3 rc=0 (21)
Final comparison of all 21 pre-existing golden and relevant embedded-asset hashes passed
Supplemental named-mutants.sh writes-ahead/turn rehearsal rc=0, UNEXPECTED 0 and ALL_DONE
gates.sh quiet retry M1 rc=0 and M2 rc=0; whole verifygate matched base fail sets
Verification package times after retry: 180.529s 159.872s 256.407s
````

Round 2 static checks passed on M1, M2 and M3. For each stage, `gofmt -l` on the changed Go files had empty output, and `go test -count=1 -run '^$' ./...`, `go vet ./...` and `GOOS=linux go vet ./...` all exited 0. Logs are in `$S/rt-r2/static-M{1,2,3}`.


## 5. Branch traces and mutation gates

### 5.1 M1 — judge-457's five gaps

| Mutant | Named behavioural row | Assertion |
|---|---|---|
| `j-env-dropped` | `TestPushIsolatedPassesAllowlistedEnv` | Child's exact HOME, PATH, prompt, SSH socket and command values present. Registry credential absent. Invalid ref refuses with the prior log byte-identical. |
| `j-lock-early` | `TestOperatorFinishRouteWorker/push/once` | A separate process tries `OpenOperatorEpisodeLock` in the fake push and must receive `EWOULDBLOCK`. The parent proves the lock is released after the effect. `push/busy` separately verifies the refusal class and unchanged state. |
| `j-select-owner` | `TestOperatorFinishPushReservation/foreign-push-owner` | Own reservation selected first. Foreign owner yields `ErrOperatorMissing` with the entire store state equal. |
| `j-remote-check-dropped` | `TestOperatorFinishRouteWorker/push/foreign-start-remote` | A fixture push seeds the approved OID in the bare remote. With a different recorded start remote, the runner must refuse with the journal, rows, bare ref, push log and status equal to their post-setup values. |
| `j-receipt-before` | `TestOperatorFinishRouteWorker/push/receipt-before` | The already-equal remote causes no new push, and the observed receipt must preserve the nonempty before OID. |

### 5.2 M2 and M3 — exact read and effect dispatch

| Branch | Named rows and mutants |
|---|---|
| One compatible PR query and complete output | `TestFinishProductionGHArgv`, `TestFinishProductionGHIdentity`, `TestCheckrunCompleteOutput`. The mutation ledger covers the two-candidate ambiguity, every returned identity field, open/closed/merged and ready, lookup argv, oversized stdout and isolated env. |
| Schema and eligibility | `TestOperatorFinishRemoteSteps` pins observed push version and owner, linked card, exact receipt and generation, expiry, kind, creation time, no dispatch before reservation, dispatch timestamp, no rebegin, expired reconciliation and observed stop. `pr/unobserved-push` proves no GitHub call before the observed-push gate. |
| Before any new write | `pr/mismatch`, `pr/moved-ref`, `pr/revoked-key`, `pr/label-out-of-scope`. Refusal snapshots include bare Git refs, writes, counters, receipts, action status and permitted reads. |
| Label absent or unknown | `pr/label-lost-reply`, its `pr/label-unproven` and `pr/label-removed` rows. One recorded dispatch, exact live read-back and no write on missing label after dispatch or observation. |
| PR already exists, wrong URL, or lost reply | `pr/existing`, `pr/foreign-create-url`, `pr/lost-reply` with `pr/lost-mismatch`, `pr/lost-empty-after-expiry` and `pr/once`. Scope flags and body bytes are verified through fake `gh`, followed by read-only reconciliation on a returned or lost reply. The URL pins both the read result and the creation result. |
| User projection | Present, absent and pending link on the real action/status mux and `finish-status`, verbatim guide lines. The new link is visible on full document reload. |

### 5.3 Equivalence and must-live

`s11b-live-push` rephrases the already classified remote-moved diagnostic. `s11b-live-view` reorders words in the ambiguous-result error. `s11b-live-pr` edits a comment. These controls must survive their named behavioural rows. None of the five judge-457 gaps is assigned equivalence credit. Judge-454 N3 and judge-456's `j-app-live-noconnected` retain their unresolved equivalence work in S11c.

### 5.4 Existing tests and helpers edited

| Stage | Existing file or test | Edit |
|---|---|---|
| M1 | `host/worktree/push_test.go` | Add an env-receiving child and its invalid-ref log control. Give each original Git commit fixture explicit identity. |
| M1 | `host/store/operator_finish_push_test.go` | Add foreign-reservation row after a firing own-owner control. |
| M1 | `cmd/ailang-worldd/operator_finish_push_test.go` | Add lock witness and busy/remote-mismatch/same-OID receipt rows. Seed the remote-mismatch and same-OID receipt refs by pushing the approved SHA into the bare fixture. The original push once, expiry and refusal assertions remain. |
| M2 | `episode_finish_m2_test.go`, `episode_finish_m3_test.go` | Adapt terminal fake result types. In `TestFinishProductionGHArgv`, keep four repository/label/create checks and assert the new exact lookup argv, with the same fixture URL/number/draft/state. Give two direct commit calls explicit identity. |
| M2 | `host/checkrun/checkrun_test.go` | Capture complete stdout over the old cap, pin diagnostic cap, and refuse overflow and invalid limits. |
| M3 | `operator_finish_push_test.go` | The pushed line now says PR pending. The second no-push turn runs after the card expires so it observes the same no-write assertions with M3 installed. Add the route continuation after restoring the fresh logical time. |

**Round 2 fixture audit.** Checked all 20 originally pending mutation entries across the three cumulative stages. The M1/M2 push fixtures either use the base object already in the bare clone or transfer the approved SHA with a fixture push. The lock witness uses the running test binary and the fixture's episode lock. M3's moved-ref row uses the cloned base and restores the already-pushed SHA. The M2 test writes the fake GitHub reader's reply before each invocation. M3 seeds the exact and mismatched PR replies and the expected body before dispatch. The fake creates the visible PR, label marker and write log when it simulates the corresponding operation. The exact PR URL matches the fixture repository and reply number. Foreign URLs, mismatched replies and absent replies exercise the intended refusal or reconciliation paths. The status requests use the action created by the route fixture. No additional missing-object or missing-path defects found.

**Commit-creating Git calls** (added or in the touched test files):

| Test file | Calls | Explicit identity |
|---|---|---|
| `host/worktree/push_test.go` | `commit --allow-empty -qm base` twice, `remote tip`, `tip`, and `commit -qm diverged` | Both `-c user.name=Fixture` and `-c user.email=fixture@invalid` on each command. |
| `operator_finish_push_test.go` | `--git-dir=<bare> commit-tree -m "not an ancestor"` | Both flags as above, already present at the base. |
| `episode_finish_m2_test.go` | `commit --allow-empty -qm "changed after approval"` | Both flags as above. |
| `episode_finish_m3_test.go` | `commit -qm "ep0…"` | Both flags as above. |
| New remote and PR query test files | None | Local bare ref probes use `update-ref`, and fixture creation uses the existing signed route. No added `tag -a` or merge. |

### 5.5 Stem selectors and asset inventories

The literal selectors are in §6. Every stage runs the inherited stem and asset list locally where possible, and in the outside focused or Chrome commands where it binds. The additional named `CMD_ASSETS`, `STORE_ASSETS`, and `DAEMON_ASSETS` groups cover the base golden and pinned-asset readers. Chrome-only readers are counted skips in the focused leg and the existing operator walkthroughs run in the paired browser leg.

| File family touched | Stem and pinned tests |
|---|---|
| `cmd/ailang-worldd/operator_finish_push{,_test}.go`, `operator_finish_readback.go`, `operator_finish_remote{,_test}.go` | `CMD_ROUTE` with every S10–S11b helper row and `CMD_M1` for the forked lock witness. `TestReadBackFinishDecision`. |
| `episode_finish_dispatch{,_test}.go`, `episode_finish_m2_test.go`, `episode_finish_m3_test.go` | `CMD_DISPATCH` (all tests in the terminal dispatch fixture files), `CMD_M2` for exact identity. Includes `TestFinishProductionGHArgv`. |
| `operator_finish_auth.go`, `operator_finish_runner.go`, `operator_runner.go` | `CMD_STEM`, `CMD_ADDED`, `CLI_GUARDS`, including `TestOperatorFinishAuth`, `TestOperatorFinishAuthInstall`, `TestOperatorFinishToolPins`, `TestOperatorFinishReadiness`, route status, `TestSessionRootBudgets`. |
| `host/checkrun/checkrun{,_test}.go` | `TestCheckrunHeadsAndSessionScrub`, `TestCheckrunWallCapKillsProcessGroup`, `TestCheckrunDeclaresInvalidInputs`, `TestCheckrunCompleteOutput` (M2 onward). |
| `host/store/operator_finish.go`, `operator_finish_push_test.go`, `operator_finish_remote{,_test}.go` | `STORE_ADDED`, `STORE_STEM`, `STORE_GUARDS`, `STORE_M3` with `TestOperatorFinishCompletedLaunch`, `TestOperatorFinishPushReservation`, `TestOperatorFinishPushDispatch`, `TestOperatorFinishRemoteSteps`. |
| `host/worktree/push_test.go` | `WORKTREE_STEM` including both original push tests and `TestPushIsolatedPassesAllowlistedEnv`. |
| `host/daemon/surface_operator_read.go` | `DAEMON_ADDED`, `DAEMON_STEM`, `DAEMON_LOAD`, `DAEMON_GUARDS`; the exact status and link are also covered by `CMD_ROUTE`. |
| `docs/QUICKSTART.md` | `CMD_QUICKSTART`, `CMD_LOAD`, `DAEMON_QUICKSTART`, `BROKER_QUICKSTART`, `host/appmanifest` example tests, both browser walkthroughs and all signed route fixture rows. Known red CLI/e2e readers stay in the plain fail-set compare. `TestWorkbenchLiveQuickstartControl` and `TestSeToolsQuickstartPayloadsVerbatim` run outside with the daemon reader list. |
| Served assets and CSP | `TestOperatorCardAssets`, `TestOperatorCardStatusDisconnected`, `TestOperatorCardLinkAllowlist`, full `host/surfacepage` and daemon reader checks. Embedded `card.js` and `app.js` bytes and golden files are preserved. |

### 5.6 Named mutation ledger

The cumulative sandbox ledger is `$S/rt-sealed-ledger`, concatenated from the 60-row run in `rt-final-mutants` and the three label/PR write-ahead and turn rows in `rt-pr-write-ahead`. Both runs ended `UNEXPECTED 0` and `ALL_DONE`. The Round 2 ledger at `$S/rt-r2/ledger` includes the controller's `j-remote-check-dropped` result on its corrected M1 scratch copy (§1.5). The remaining outside-dependent verdicts are pending. §4 gives the full per-stage controller commands. 42 KILLED, 19 PENDING-OUTSIDE, 2 SURVIVED.

````text
j-env-dropped KILLED TestPushIsolatedPassesAllowlistedEnv
j-lock-early PENDING-OUTSIDE TestOperatorFinishRouteWorker/push/once go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
j-select-owner KILLED TestOperatorFinishPushReservation/foreign-push-owner
j-remote-check-dropped KILLED TestOperatorFinishRouteWorker/push/foreign-start-remote go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
j-receipt-before PENDING-OUTSIDE TestOperatorFinishRouteWorker/push/receipt-before go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11b-live-push PENDING-OUTSIDE TestOperatorFinishRouteWorker/push/remote-moved (must-live) go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11b-view-duplicates KILLED TestFinishProductionGHIdentity/duplicate
s11b-view-nil-array KILLED TestFinishProductionGHIdentity/null
s11b-view-no-id KILLED TestFinishProductionGHIdentity/no-id
s11b-view-url KILLED TestFinishProductionGHIdentity/foreign-url
s11b-view-state KILLED TestFinishProductionGHIdentity/wrong-state
s11b-view-state-closed KILLED TestFinishProductionGHIdentity/closed
s11b-view-state-merged KILLED TestFinishProductionGHIdentity/merged
s11b-view-head-repo KILLED TestFinishProductionGHIdentity/foreign-repo
s11b-view-head-owner KILLED TestFinishProductionGHIdentity/foreign-owner
s11b-view-head-ref KILLED TestFinishProductionGHIdentity/wrong-ref
s11b-view-head-oid KILLED TestFinishProductionGHIdentity/wrong-oid
s11b-view-base KILLED TestFinishProductionGHIdentity/wrong-base
s11b-view-title KILLED TestFinishProductionGHIdentity/wrong-title
s11b-view-body KILLED TestFinishProductionGHIdentity/wrong-body
s11b-view-draft KILLED TestFinishProductionGHIdentity/wrong-draft
s11b-view-missing-draft KILLED TestFinishProductionGHIdentity/missing-ready
s11b-view-label KILLED TestFinishProductionGHIdentity/wrong-label
s11b-view-read-env KILLED TestFinishProductionGHIdentity/open
s11b-view-argv KILLED TestFinishProductionGHIdentity/open
s11b-output-truncation KILLED TestCheckrunCompleteOutput
s11b-output-old-cap KILLED TestFinishProductionGHIdentity/open
s11b-terminal-view-argv KILLED TestFinishProductionGHArgv
s11b-live-view SURVIVED TestFinishProductionGHIdentity/duplicate (must-live)
s11b-pr-push-gate PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/unobserved-push go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11b-pr-scope PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/label-out-of-scope go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11b-pr-label-removed PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/label-lost-reply/pr/label-removed go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11b-pr-label-resume PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/label-lost-reply/pr/label-unproven go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11b-pr-existing PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/existing go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11b-pr-revoke PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/revoked-key go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11b-pr-ref PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/moved-ref go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11b-pr-draft PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/lost-reply go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11b-pr-create-url PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/foreign-create-url go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11b-pr-second-create PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/lost-reply/pr/lost-empty-after-expiry go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11b-pr-skip-reconcile PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/lost-reply go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11b-pr-pending-text PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/foreign-create-url go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11b-pr-browser-url PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/existing go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11b-store-push-version KILLED TestOperatorFinishRemoteSteps/wrong-push-version
s11b-store-push-owner KILLED TestOperatorFinishRemoteSteps/push-owner
s11b-store-card-owner KILLED TestOperatorFinishRemoteSteps/card-owner
s11b-store-card-expiry KILLED TestOperatorFinishRemoteSteps/expired
s11b-store-scope-expiry KILLED TestOperatorFinishRemoteSteps/scope-expired
s11b-store-created KILLED TestOperatorFinishRemoteSteps/before-creation
s11b-store-kind KILLED TestOperatorFinishRemoteSteps/kind
s11b-store-before-reserve KILLED TestOperatorFinishRemoteSteps/before-reserve
s11b-store-generation KILLED TestOperatorFinishRemoteSteps/generation
s11b-store-receipt KILLED TestOperatorFinishRemoteSteps/receipt
s11b-store-card KILLED TestOperatorFinishRemoteSteps/card
s11b-store-dispatch-time KILLED TestOperatorFinishRemoteSteps/normal
s11b-store-no-rebegin KILLED TestOperatorFinishRemoteSteps/normal
s11b-store-offer-expired KILLED TestOperatorFinishRemoteSteps/normal
s11b-store-offer-dispatched KILLED TestOperatorFinishRemoteSteps/normal
s11b-store-skip-observed KILLED TestOperatorFinishRemoteSteps/normal
s11b-store-receipt-url KILLED TestOperatorFinishRemoteSteps/normal
s11b-live-pr SURVIVED TestOperatorFinishRemoteSteps/normal (must-live)
s11b-pr-label-write-ahead PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/label-lost-reply go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11b-pr-write-ahead PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/foreign-create-url go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
s11b-pr-turn PENDING-OUTSIDE TestOperatorFinishRouteWorker/pr/mismatch go test -count=1 -timeout 10m -run '^TestOperatorFinishRouteWorker$' -v ./cmd/ailang-worldd/
````


## 6. Files, guards and gate scripts

The following scripts rebase iteration 457's scratch instruments. They use Bash 3.2 and `set -u` with no empty-array expansion, `bounded.py` for limits, exact base and cumulative stage lists, and isolated state for Go processes. Real listeners and Chrome are outside modes. Apply fences omit the two plan files from snapshots and never write Git state.


````bash env.sh
STATE="$HOME/.ailang/state/world-iter458"
S="$STATE/plan-scratch"
B=a9c6c39fe69dbe817ddb5f946a93f974f666e7ff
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
# Exact selection fragments for iteration 458 (row 243 V4 S11). Selectors may be combined with |.
CMD_SKIP='^(TestCLIAgainstSeToolsDaemon|TestCLINoGenesisIsNoWorldHead|TestDemoSeedApprovalPacket|TestDemoSeedEndToEnd|TestDemoSeedManifestReferences|TestDemoSeedProofStage|TestDemoSeedReadTestCheck|TestDemoSeedRejectsToolReportRefusals|TestDemoSeedRosterKindMismatchRefuses|TestDemoSeedWhyNamedLinks|TestMarketingStillRoutes)$'
# The route worker drives issuance (S10b), the read-back (S10c), the expiry and confirm-link rows
# (S10d), runs on newFinishRoute (S10e) and, from S11 M1, the push rows (operator_finish_push_test.go,
# its helper) after the read-back; M3's expired line is read by its expiry rows.
CMD_ROUTE='TestOperatorFinishRouteWorker'
CMD_M1='TestOperatorFinishPushChildLock'
CMD_M2='TestFinishProductionGHIdentity'
STORE_M3='TestOperatorFinishRemoteSteps'
CMD_FAST='TestOperatorFinishAuth|TestOperatorFinishAuthInstall|TestOperatorFinishToolPins|TestOperatorFinishReadiness|TestReadBackFinishDecision|TestOperatorFinishVerbArgv|TestOperatorFinishBodyChecks|TestOperatorFakePresetEligibility'
DAEMON_FAST='TestDaemonCredentialWriterSites|TestDaemonDependencyAllowlist|TestDaemonCallerInventoryAliasControl'
selectors_for_stage() {
  CMD_NEW=$CMD_M1
  STORE_NEW=''
  case "$1" in
    M1) ;;
    M2) CMD_NEW="$CMD_M1|$CMD_M2";;
    M3) CMD_NEW="$CMD_M1|$CMD_M2"; STORE_NEW="|$STORE_M3";;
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
CMD_STEM='TestOperatorFinishAuth|TestOperatorFinishAuthInstall|TestOperatorFinishToolPins|TestOperatorServiceFence|TestOperatorServiceOwnership|TestRunnerPathRefusalClasses|TestOperatorServiceConfig|TestOperatorServicePair|TestOperatorServiceUpgradePairFence|TestOperatorServiceCancelConfirmation|TestOperatorRunnerKernelLock|TestOperatorServiceWriteScope|TestOperatorServiceEnvironment|TestOperatorStatusDisconnected|TestOperatorFlagParity|TestOperatorParsesLikeTheCLI|TestOperatorFinishPrep|TestOperatorCommitReconcile|TestOperatorCommitFailed|TestOperatorFinishChecks|TestOperatorFinishPrepExpiry|TestOperatorFinishJournalOnce|TestReadBackFinishDecision'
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
DAEMON_ASSETS='TestAGUIGoldenRun|TestAGUIResumeExact|TestPasskeyPageRoutes|TestApprovePageRoutes|TestSurfaceFontRoute|TestSurfaceSecurityHeaders|TestSurfaceVerbOutcomes|TestWorkbenchLiveScriptTag|TestWorkbenchLiveScriptRoute|TestLiveScriptContract|TestWorkbenchSecurityHeaders|TestWorkbenchErrorPageInert|TestWorkbenchStillAllRegions|TestSurfaceFollowChrome|TestSurfaceLiveChrome'
````



````bash accept.sh
#!/bin/bash
# TREE M1|M2|M3 [fast|outside|outside-race|outside-1777]. S11 (iteration 458). Prints LEG lines and ACCEPT_OK <M> <mode> last.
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
    note "RACE_READING $pkg reading=$attempt added=${sum}s base_load=[$(tail -1 "$L/${pkg##*/}-race-$attempt-base.load" | sed 's/.*averages: //')] stage_load=[$(tail -1 "$L/${pkg##*/}-race-$attempt-stage.load" | sed 's/.*averages: //')]"
  done
  min=$(sort -n "$totals" | head -1)
  note "RACE_BUDGET $pkg added_min=${min}s cap=${cap}s readings=$(paste -sd, "$totals")"
  awk -v r="$min" -v c="$cap" 'BEGIN { exit !(r<=c) }' || result=1
}
checkrun='TestCheckrunHeadsAndSessionScrub|TestCheckrunWallCapKillsProcessGroup|TestCheckrunDeclaresInvalidInputs'
if [ "$M" != M1 ]; then checkrun="$checkrun|TestCheckrunCompleteOutput"; fi
case "$mode" in
  fast)
    compile
    named cmd-fast cmd/ailang-worldd "$CMD_NEW|$CMD_FAST|$CLI_GUARDS|TestFinishProductionGHArgv" "$T"
    named store-fast host/store "$STORE_ADDED|$STORE_GUARDS$STORE_NEW" "$T"
    named worktree-fast host/worktree "$WORKTREE_STEM" "$T"
    named checkrun-fast host/checkrun "$checkrun" "$T"
    named daemon-fast host/daemon "$DAEMON_FAST" "$T"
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
    named daemon-focused host/daemon "$DAEMON_ADDED|$DAEMON_STEM|$DAEMON_QUICKSTART|$DAEMON_GUARDS|$DAEMON_LOAD|$DAEMON_ASSETS" "$T"
    named surface-focused host/surfacepage "$SURFACE_STEM" "$T"
    whole surface-whole host/surfacepage 18m "$STATE/base/surfacepage-plain.fails"
    named appmanifest-runbook host/appmanifest "$APPMANIFEST_QUICKSTART" "$T"
    named broker-runbook host/broker "$BROKER_QUICKSTART" "$T"
    ;;
  outside-race)
    budget cmd/ailang-worldd "$CMD_ROUTE|$CMD_NEW|TestFinishProductionGHArgv|TestOperatorFinishAuth" 15 -skip "$CMD_SKIP"
    budget host/daemon "$DAEMON_ADDED|TestOperatorCardAssets" 12
    ;;
  outside-1777)
    mkdir -m 1777 "$L/t1777" && mkdir -m 0700 "$L/t1777/inside" || exit 2
    LEG_TMPDIR="$L/t1777/inside" named cmd-1777 cmd/ailang-worldd "$CMD_ROUTE|$CMD_NEW|$CMD_FAST" "$T"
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
# TREE M1|M2|M3 [local|outside]. S11 (iteration 458). Static, census, scope and acceptance gates on one stage; LEG lines,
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
leg verify-ail ./scripts/verify_ail.sh
rc=0
isolate_go "$L" || exit 2
(cd "$T" && TMPDIR="$L/tmp" python3 "$TOOLS/bounded.py" 1500 go test -count=1 -timeout 20m ./host/verifygate/) > "$L/verifygate.raw" 2>&1 || rc=$?
if python3 "$TOOLS/failset.py" "$L/verifygate.raw" "$rc" host/verifygate > "$L/verifygate.fails"; then
  if [ -f "$STATE/base/verifygate-plain.fails" ]; then
    comm -13 <(sort -u "$STATE/base/verifygate-plain.fails") "$L/verifygate.fails" > "$L/verifygate.new"
    [ ! -s "$L/verifygate.new" ] && echo 'LEG verifygate OK by fail set' || { cat "$L/verifygate.new"; issue=1; }
  else
    echo "PENDING — controller to measure: /bin/bash $TOOLS/outside.sh $T $M focused"
  fi
else
  issue=1
fi
# semantic_share.sh needs git ls-files, so on an export it checks that no changed file is one the
# law inventory names; commit-guards.sh runs both scripts on the committed worktree.
leg semantic-inventory-overlap bash -c "! grep -Fq -f <(sed 's|.*/||' '$TOOLS/changed-$M') design_docs/semantic-laws.json"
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
# TREE M1|M2|M3 [focused|whole|chrome]. S11 (iteration 458). Outside the sandbox. Prints LEG lines, a firing parser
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
PLAN1=design_docs/planned/w-world-address-bar-verbs-v4s11b-sprint-plan.md
PLAN2=design_docs/planned/sprint_w-world-address-bar-verbs-v4s11b.json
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
# BASE_TREE STAGE_TREE M1|M2|M3. S11 (iteration 458). Production (non-test Go) caller census, base vs stage, with a firing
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
printf 'package x\n\nfunc f() {\n\t_ = db.PutVerbRequest(ctx, row, now)\n}\n' > "$ctl/host/control.go"
[ "$(n "$ctl" '\.PutVerbRequest\(')" = 1 ] && echo "CALLER_CENSUS_CONTROL injected=1" || { echo "INSTRUMENT FAILURE: census control"; rm -rf "$ctl"; exit 2; }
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
row dispatch-label 'seam\.CreateLabel\(' 1 1 2
row dispatch-view-pr 'seam\.ViewPR\(' 1 1 2
row dispatch-create-pr 'seam\.CreatePR\(' 1 1 2
row create-label-all '\.CreateLabel\(' 1 1 2
row view-pr-all '\.ViewPR\(' 1 1 2
row create-pr-all '\.CreatePR\(' 1 1 2
row finish-record 'Phase: "record"' 1 1
row finish-detach 'finishDetach\(' 2 2
row finish-revoke 'revoke\(\)' 2 2
row v3-put '\.PutVerbRequest\(' 2 2
row v3-consume '\.ConsumeVerbRequest\b' 1 1
row card-live-read '\.OperatorCardLive\(' 1 1
row card-live-guard 'operatorCardLive\(' 3 3
row card-link '\.LinkOperatorFinishCard\(' 1 1
row card-read '\.OperatorFinishCard\(' 5 5 6
row card-select '\.NextOperatorFinishCard\(' 1 1
row finish-select '\.NextOperatorFinish\(' 1 1
row label-probe-site '"label", "list"' 2 2
row auth-prepare '\.prepare\(ctx\)' 2 2
row reusable-approval 'finishReusableApproval\(' 1 1
row poll-verb 'pollVerbRequest\(' 2 2
row recheck-verb 'authority\.RecheckVerb\(' 1 1
row decision-read-back 'readBackFinishDecision\(' 2 2
row live-runner 'liveRunner\(' 6 6 7
row push-reservation '\.ReserveOperatorFinishPush\(' 1 1
row read-back-turn 'readBackFinishCard\(' 1 1
row pre-dispatch-fence 'finishPreDispatchFence\(' 2 2 3
row cancel-unstarted '\.CancelUnstartedOperatorAction\(' 1 1
row verb-request-read '\.VerbRequest\(ctx' 5 5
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
row step-observe '\.ObserveOperatorStep\(' 3 3 4
row remote-boundary 'remoteBoundary\(' 2 2 3
row remote-ref-parse 'finishRemoteRef\(' 2 2
row runner-remote-turn '\.finishRemote\(' 0 0 1
row remote-select '\.NextOperatorFinishRemote\(' 0 0 1
row remote-advance '\.AdvanceOperatorFinishRemote\(' 0 0 1
row exact-ref-read 'readFinishRemoteRef\(' 0 0 2
row verified-card 'verifiedFinishCard\(' 0 0 2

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
hook_n=$(printf '%s\n' "$hooks" | grep -cE "$hook_re" || true)
ctl_n=$(printf '+var testSeam = func() {}\n' | grep -cE "$hook_re" || true)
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
    if (k, s, w, e) != ("KILLED", "SURVIVED", "WRONG-ROW", "WRONG-ROW"):
        sys.exit("INSTRUMENT FAILURE: classifier control did not fire")
    print("MUTANT_PARSER_CONTROL KILLED SURVIVED WRONG-ROW WRONG-REASON", flush=True)

def load():
    return subprocess.run(["uptime"], capture_output=True, text=True).stdout.strip().split("averages: ")[-1]

def test_cmd(m, compile_only=False):
    selector = "^$" if compile_only else "^" + m["test"] + "$"
    sub = m.get("subtest")
    # Route rows share a real chronological setup and need the enclosing test.
    if sub and not compile_only and m["test"] != "TestOperatorFinishRouteWorker":
        selector += "".join("/^" + re.escape(part) + "$" for part in sub.split("/"))
    return ["go", "test", "-count=1", "-timeout", "10m", "-run", selector, "-v", "./" + m["package"] + "/"]

def run(tree, m, state, compile_only=False):
    env = dict(os.environ)
    env["AILANG_STATE_DIR"] = tempfile.mkdtemp(dir=state, prefix="mst.")
    env["AILANG_CACHE_DIR"] = tempfile.mkdtemp(dir=state, prefix="mca.")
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
    for mid in ids:
        m = mutants[mid]
        target = m["test"] + ("/" + m["subtest"] if m.get("subtest") else "")
        if m["milestone"] not in selected:
            line = f"{mid} SKIPPED {target}"
            print(line, flush=True)
            with open(logdir / "ledger", "a") as f:
                f.write(line + "\n")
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
    "id": "j-env-dropped",
    "milestone": "M1",
    "path": "host/worktree/push.go",
    "old": "isolatedGitInput{env: childenv.Scrubbed(env)}",
    "new": "isolatedGitInput{env: childenv.Scrubbed(nil)}",
    "test": "TestPushIsolatedPassesAllowlistedEnv",
    "subtest": "",
    "package": "host/worktree",
    "expect": "push child did not receive the scrubbed allowlist",
    "outside": false,
    "kind": "kill"
  },
  {
    "id": "j-lock-early",
    "milestone": "M1",
    "path": "cmd/ailang-worldd/operator_finish_push.go",
    "old": "defer lock.Close() // OpenOperatorEpisodeLock verified it; no descriptor is lent to Git.",
    "new": "lock.Close()",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "push/once",
    "package": "cmd/ailang-worldd",
    "expect": "episode lock was not held during git push",
    "outside": true,
    "kind": "kill"
  },
  {
    "id": "j-select-owner",
    "milestone": "M1",
    "path": "host/store/operator_finish_push.go",
    "old": "AND p.owner=operator_actions.owner\n",
    "new": "\n",
    "test": "TestOperatorFinishPushReservation",
    "subtest": "foreign-push-owner",
    "package": "host/store",
    "expect": "foreign reservation must be invisible",
    "outside": false,
    "kind": "kill"
  },
  {
    "id": "j-remote-check-dropped",
    "milestone": "M1",
    "path": "cmd/ailang-worldd/operator_finish_push.go",
    "old": "start == nil || start.Remote != m.Remote",
    "new": "start == nil",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "push/foreign-start-remote",
    "package": "cmd/ailang-worldd",
    "expect": "foreign-start-remote:",
    "outside": true,
    "kind": "kill"
  },
  {
    "id": "j-receipt-before",
    "milestone": "M1",
    "path": "cmd/ailang-worldd/operator_finish_push.go",
    "old": "SHA: sha, Before: before})",
    "new": "SHA: sha, Before: \"\"})",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "push/receipt-before",
    "package": "cmd/ailang-worldd",
    "expect": "same-SHA observation lost before",
    "outside": true,
    "kind": "kill"
  },
  {
    "id": "s11b-live-push",
    "milestone": "M1",
    "path": "cmd/ailang-worldd/operator_finish_push.go",
    "old": "the approved branch already exists on the remote at another commit;",
    "new": "the approved branch is already on the remote at another commit;",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "push/remote-moved",
    "package": "cmd/ailang-worldd",
    "expect": "",
    "outside": true,
    "kind": "live"
  },
  {
    "id": "s11b-view-duplicates",
    "milestone": "M2",
    "path": "cmd/ailang-worldd/episode_finish_dispatch.go",
    "old": " || len(matches) > 1",
    "new": "",
    "test": "TestFinishProductionGHIdentity",
    "subtest": "duplicate",
    "package": "cmd/ailang-worldd",
    "expect": "PR identity duplicate",
    "outside": false,
    "kind": "kill"
  },
  {
    "id": "s11b-view-nil-array",
    "milestone": "M2",
    "path": "cmd/ailang-worldd/episode_finish_dispatch.go",
    "old": " || matches == nil",
    "new": "",
    "test": "TestFinishProductionGHIdentity",
    "subtest": "null",
    "package": "cmd/ailang-worldd",
    "expect": "PR identity null",
    "outside": false,
    "kind": "kill"
  },
  {
    "id": "s11b-view-no-id",
    "milestone": "M2",
    "path": "cmd/ailang-worldd/episode_finish_dispatch.go",
    "old": "pr.ID == \"\" || ",
    "new": "",
    "test": "TestFinishProductionGHIdentity",
    "subtest": "no-id",
    "package": "cmd/ailang-worldd",
    "expect": "PR identity no-id",
    "outside": false,
    "kind": "kill"
  },
  {
    "id": "s11b-view-url",
    "milestone": "M2",
    "path": "cmd/ailang-worldd/episode_finish_dispatch.go",
    "old": " || pr.URL != \"https://github.com/\"+repo+\"/pull/\"+strconv.Itoa(pr.Number)",
    "new": "",
    "test": "TestFinishProductionGHIdentity",
    "subtest": "foreign-url",
    "package": "cmd/ailang-worldd",
    "expect": "PR identity foreign-url",
    "outside": false,
    "kind": "kill"
  },
  {
    "id": "s11b-view-state",
    "milestone": "M2",
    "path": "cmd/ailang-worldd/episode_finish_dispatch.go",
    "old": "(pr.State != \"OPEN\" && pr.State != \"CLOSED\" && pr.State != \"MERGED\")",
    "new": "false",
    "test": "TestFinishProductionGHIdentity",
    "subtest": "wrong-state",
    "package": "cmd/ailang-worldd",
    "expect": "PR identity wrong-state",
    "outside": false,
    "kind": "kill"
  },
  {
    "id": "s11b-view-state-closed",
    "milestone": "M2",
    "path": "cmd/ailang-worldd/episode_finish_dispatch.go",
    "old": " && pr.State != \"CLOSED\"",
    "new": " && pr.State != \"EXCLUDED-STATE\"",
    "test": "TestFinishProductionGHIdentity",
    "subtest": "closed",
    "package": "cmd/ailang-worldd",
    "expect": "PR identity closed",
    "outside": false,
    "kind": "kill"
  },
  {
    "id": "s11b-view-state-merged",
    "milestone": "M2",
    "path": "cmd/ailang-worldd/episode_finish_dispatch.go",
    "old": " && pr.State != \"MERGED\"",
    "new": " && pr.State != \"EXCLUDED-STATE\"",
    "test": "TestFinishProductionGHIdentity",
    "subtest": "merged",
    "package": "cmd/ailang-worldd",
    "expect": "PR identity merged",
    "outside": false,
    "kind": "kill"
  },
  {
    "id": "s11b-view-head-repo",
    "milestone": "M2",
    "path": "cmd/ailang-worldd/episode_finish_dispatch.go",
    "old": "!strings.EqualFold(pr.HeadRepositoryOwner.Login+\"/\"+pr.HeadRepository.Name, repo) ||",
    "new": "false ||",
    "test": "TestFinishProductionGHIdentity",
    "subtest": "foreign-repo",
    "package": "cmd/ailang-worldd",
    "expect": "PR identity foreign-repo",
    "outside": false,
    "kind": "kill"
  },
  {
    "id": "s11b-view-head-owner",
    "milestone": "M2",
    "path": "cmd/ailang-worldd/episode_finish_dispatch.go",
    "old": "pr.HeadRepositoryOwner.Login+\"/\"+pr.HeadRepository.Name",
    "new": "strings.SplitN(repo, \"/\", 2)[0]+\"/\"+pr.HeadRepository.Name",
    "test": "TestFinishProductionGHIdentity",
    "subtest": "foreign-owner",
    "package": "cmd/ailang-worldd",
    "expect": "PR identity foreign-owner",
    "outside": false,
    "kind": "kill"
  },
  {
    "id": "s11b-view-head-ref",
    "milestone": "M2",
    "path": "cmd/ailang-worldd/episode_finish_dispatch.go",
    "old": "pr.HeadRefName != branch || ",
    "new": "",
    "test": "TestFinishProductionGHIdentity",
    "subtest": "wrong-ref",
    "package": "cmd/ailang-worldd",
    "expect": "PR identity wrong-ref",
    "outside": false,
    "kind": "kill"
  },
  {
    "id": "s11b-view-head-oid",
    "milestone": "M2",
    "path": "cmd/ailang-worldd/episode_finish_dispatch.go",
    "old": "pr.HeadRefOid != intent.SHA || ",
    "new": "",
    "test": "TestFinishProductionGHIdentity",
    "subtest": "wrong-oid",
    "package": "cmd/ailang-worldd",
    "expect": "PR identity wrong-oid",
    "outside": false,
    "kind": "kill"
  },
  {
    "id": "s11b-view-base",
    "milestone": "M2",
    "path": "cmd/ailang-worldd/episode_finish_dispatch.go",
    "old": "pr.BaseRefName != intent.Base ||",
    "new": "false ||",
    "test": "TestFinishProductionGHIdentity",
    "subtest": "wrong-base",
    "package": "cmd/ailang-worldd",
    "expect": "PR identity wrong-base",
    "outside": false,
    "kind": "kill"
  },
  {
    "id": "s11b-view-title",
    "milestone": "M2",
    "path": "cmd/ailang-worldd/episode_finish_dispatch.go",
    "old": "finishSHA([]byte(pr.Title)) != intent.TitleSHA || ",
    "new": "",
    "test": "TestFinishProductionGHIdentity",
    "subtest": "wrong-title",
    "package": "cmd/ailang-worldd",
    "expect": "PR identity wrong-title",
    "outside": false,
    "kind": "kill"
  },
  {
    "id": "s11b-view-body",
    "milestone": "M2",
    "path": "cmd/ailang-worldd/episode_finish_dispatch.go",
    "old": "finishSHA([]byte(pr.Body)) != intent.BodySHA ||",
    "new": "false ||",
    "test": "TestFinishProductionGHIdentity",
    "subtest": "wrong-body",
    "package": "cmd/ailang-worldd",
    "expect": "PR identity wrong-body",
    "outside": false,
    "kind": "kill"
  },
  {
    "id": "s11b-view-draft",
    "milestone": "M2",
    "path": "cmd/ailang-worldd/episode_finish_dispatch.go",
    "old": "pr.Draft != intent.Draft)",
    "new": "false)",
    "test": "TestFinishProductionGHIdentity",
    "subtest": "wrong-draft",
    "package": "cmd/ailang-worldd",
    "expect": "PR identity wrong-draft",
    "outside": false,
    "kind": "kill"
  },
  {
    "id": "s11b-view-missing-draft",
    "milestone": "M2",
    "path": "cmd/ailang-worldd/episode_finish_dispatch.go",
    "old": "pr.IsDraft == nil || ",
    "new": "",
    "test": "TestFinishProductionGHIdentity",
    "subtest": "missing-ready",
    "package": "cmd/ailang-worldd",
    "expect": "PR identity missing-ready",
    "outside": false,
    "kind": "kill"
  },
  {
    "id": "s11b-view-label",
    "milestone": "M2",
    "path": "cmd/ailang-worldd/episode_finish_dispatch.go",
    "old": "if label.Name == \"ailang-world\" {",
    "new": "if label.Name != \"\" {",
    "test": "TestFinishProductionGHIdentity",
    "subtest": "wrong-label",
    "package": "cmd/ailang-worldd",
    "expect": "PR identity wrong-label",
    "outside": false,
    "kind": "kill"
  },
  {
    "id": "s11b-view-read-env",
    "milestone": "M2",
    "path": "cmd/ailang-worldd/episode_finish_dispatch.go",
    "old": "checkrun.RunOutput(ctx, argv, wt, timeout, p.env, 1<<20)",
    "new": "checkrun.RunOutput(ctx, argv, wt, timeout, nil, 1<<20)",
    "test": "TestFinishProductionGHIdentity",
    "subtest": "open",
    "package": "cmd/ailang-worldd",
    "expect": "PR identity open",
    "outside": false,
    "kind": "kill"
  },
  {
    "id": "s11b-view-argv",
    "milestone": "M2",
    "path": "cmd/ailang-worldd/episode_finish_dispatch.go",
    "old": "\"--state\", \"all\", \"--limit\", \"2\"",
    "new": "\"--state\", \"open\", \"--limit\", \"1\"",
    "test": "TestFinishProductionGHIdentity",
    "subtest": "open",
    "package": "cmd/ailang-worldd",
    "expect": "PR query argv",
    "outside": false,
    "kind": "kill"
  },
  {
    "id": "s11b-output-truncation",
    "milestone": "M2",
    "path": "host/checkrun/checkrun.go",
    "old": "if outputLimit != 0 && out.truncated {",
    "new": "if false && out.truncated {",
    "test": "TestCheckrunCompleteOutput",
    "subtest": "",
    "package": "host/checkrun",
    "expect": "truncated complete stdout was accepted",
    "outside": false,
    "kind": "kill"
  },
  {
    "id": "s11b-output-old-cap",
    "milestone": "M2",
    "path": "cmd/ailang-worldd/episode_finish_dispatch.go",
    "old": "timeout, p.env, 1<<20)",
    "new": "timeout, p.env, checkrun.HeadBytes)",
    "test": "TestFinishProductionGHIdentity",
    "subtest": "open",
    "package": "cmd/ailang-worldd",
    "expect": "PR identity open",
    "outside": false,
    "kind": "kill"
  },
  {
    "id": "s11b-terminal-view-argv",
    "milestone": "M2",
    "path": "cmd/ailang-worldd/episode_finish_dispatch.go",
    "old": "\"--jq\", \"[.]\"",
    "new": "\"--jq\", \".\"",
    "test": "TestFinishProductionGHArgv",
    "subtest": "",
    "package": "cmd/ailang-worldd",
    "expect": "pr",
    "outside": false,
    "kind": "kill"
  },
  {
    "id": "s11b-live-view",
    "milestone": "M2",
    "path": "cmd/ailang-worldd/episode_finish_dispatch.go",
    "old": "invalid or ambiguous PR lookup result",
    "new": "ambiguous or invalid PR lookup result",
    "test": "TestFinishProductionGHIdentity",
    "subtest": "duplicate",
    "package": "cmd/ailang-worldd",
    "expect": "",
    "outside": false,
    "kind": "live"
  },
  {
    "id": "s11b-pr-push-gate",
    "milestone": "M3",
    "path": "host/store/operator_finish_remote.go",
    "old": "AND p.owner=a.owner AND p.phase='observed' AND p.version=3)",
    "new": "AND p.owner=a.owner AND p.phase='observed')",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/unobserved-push",
    "package": "cmd/ailang-worldd",
    "expect": "PR refusal unobserved-push",
    "outside": true,
    "kind": "kill"
  },
  {
    "id": "s11b-pr-scope",
    "milestone": "M3",
    "path": "cmd/ailang-worldd/operator_finish_remote.go",
    "old": "!scope.CreateLabel || label.Phase == \"observed\"",
    "new": "label.Phase == \"observed\"",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/label-out-of-scope",
    "package": "cmd/ailang-worldd",
    "expect": "PR refusal label-out-of-scope",
    "outside": true,
    "kind": "kill"
  },
  {
    "id": "s11b-pr-label-removed",
    "milestone": "M3",
    "path": "cmd/ailang-worldd/operator_finish_remote.go",
    "old": "!scope.CreateLabel || label.Phase == \"observed\"",
    "new": "!scope.CreateLabel",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/label-lost-reply/pr/label-removed",
    "package": "cmd/ailang-worldd",
    "expect": "PR refusal label-removed",
    "outside": true,
    "kind": "kill"
  },
  {
    "id": "s11b-pr-label-resume",
    "milestone": "M3",
    "path": "cmd/ailang-worldd/operator_finish_remote.go",
    "old": "if label.Version == 2 && label.Phase == \"reserved\" {",
    "new": "if label.Version == -1 && label.Phase == \"reserved\" {",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/label-lost-reply/pr/label-unproven",
    "package": "cmd/ailang-worldd",
    "expect": "PR refusal label-unproven",
    "outside": true,
    "kind": "kill"
  },
  {
    "id": "s11b-pr-existing",
    "milestone": "M3",
    "path": "cmd/ailang-worldd/operator_finish_remote.go",
    "old": "\tif found {\n\t\tif prStep.Version == 0 {",
    "new": "\tif false && found {\n\t\tif prStep.Version == 0 {",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/existing",
    "package": "cmd/ailang-worldd",
    "expect": "an exact existing PR required a new write",
    "outside": true,
    "kind": "kill"
  },
  {
    "id": "s11b-pr-revoke",
    "milestone": "M3",
    "path": "cmd/ailang-worldd/operator_finish_remote.go",
    "old": "if err != nil || j.Push != card.Request+\"@\"+v3.DecisionRef {",
    "new": "if err == nil && j.Push != card.Request+\"@\"+v3.DecisionRef {",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/revoked-key",
    "package": "cmd/ailang-worldd",
    "expect": "PR refusal revoked-key",
    "outside": true,
    "kind": "kill"
  },
  {
    "id": "s11b-pr-ref",
    "milestone": "M3",
    "path": "cmd/ailang-worldd/operator_finish_remote.go",
    "old": "if err != nil || head != scope.SHA {",
    "new": "if err != nil || head == \"\" {",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/moved-ref",
    "package": "cmd/ailang-worldd",
    "expect": "PR refusal moved-ref",
    "outside": true,
    "kind": "kill"
  },
  {
    "id": "s11b-pr-draft",
    "milestone": "M3",
    "path": "cmd/ailang-worldd/operator_finish_remote.go",
    "old": "r.Title, body.Name(), scope.Draft)",
    "new": "r.Title, body.Name(), !scope.Draft)",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/lost-reply",
    "package": "cmd/ailang-worldd",
    "expect": "lost PR reply:",
    "outside": true,
    "kind": "kill"
  },
  {
    "id": "s11b-pr-create-url",
    "milestone": "M3",
    "path": "cmd/ailang-worldd/episode_finish_dispatch.go",
    "old": "if !strings.HasPrefix(out, prefix) || parseErr != nil || number <= 0 {",
    "new": "if !strings.HasPrefix(out, prefix) {\n\t\treturn daemon.FinishPR{URL: out, Number: 19, Draft: draft}, nil\n\t}\n\tif parseErr != nil || number <= 0 {",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/foreign-create-url",
    "package": "cmd/ailang-worldd",
    "expect": "foreign create URL must stay unproven",
    "outside": true,
    "kind": "kill"
  },
  {
    "id": "s11b-pr-second-create",
    "milestone": "M3",
    "path": "cmd/ailang-worldd/operator_finish_remote.go",
    "old": "if prStep.Version == 2 {\n\t\tif !found {",
    "new": "if prStep.Version == 2 {\n\t\tif !found {\n\t\t\t_, _ = seam.CreatePR(ctx, wt, auth.Repo, scope.Base, scope.Head, r.Title, \"/dev/null\", scope.Draft)",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/lost-reply/pr/lost-empty-after-expiry",
    "package": "cmd/ailang-worldd",
    "expect": "PR refusal lost-empty-after-expiry",
    "outside": true,
    "kind": "kill"
  },
  {
    "id": "s11b-pr-skip-reconcile",
    "milestone": "M3",
    "path": "cmd/ailang-worldd/operator_finish_remote.go",
    "old": "if prStep.Version == 2 {",
    "new": "if prStep.Version == 2 {\n\t\tfound = false",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/lost-reply",
    "package": "cmd/ailang-worldd",
    "expect": "PR was not reconciled read-only after expiry",
    "outside": true,
    "kind": "kill"
  },
  {
    "id": "s11b-pr-pending-text",
    "milestone": "M3",
    "path": "host/store/operator_finish_remote.go",
    "old": "pull request dispatched; outcome unproven, checking GitHub without another create",
    "new": "pull request pending",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/foreign-create-url",
    "package": "cmd/ailang-worldd",
    "expect": "PR status:",
    "outside": true,
    "kind": "kill"
  },
  {
    "id": "s11b-pr-browser-url",
    "milestone": "M3",
    "path": "host/daemon/surface_operator_read.go",
    "old": "status.PRHref = j.PR.Href(githubOriginSlug(j.Pushed.Remote))",
    "new": "status.PRHref = \"\"",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/existing",
    "package": "cmd/ailang-worldd",
    "expect": "PR status:",
    "outside": true,
    "kind": "kill"
  },
  {
    "id": "s11b-store-push-version",
    "milestone": "M3",
    "path": "host/store/operator_finish_remote.go",
    "old": "AND p.phase='observed' AND p.version=3 AND p.identity=?",
    "new": "AND p.phase='observed' AND p.identity=?",
    "test": "TestOperatorFinishRemoteSteps",
    "subtest": "wrong-push-version",
    "package": "host/store",
    "expect": "remote reservation:",
    "outside": false,
    "kind": "kill"
  },
  {
    "id": "s11b-store-push-owner",
    "milestone": "M3",
    "path": "host/store/operator_finish_remote.go",
    "old": "p.kind='push' AND p.owner=a.owner\n\t\t\tAND p.phase",
    "new": "p.kind='push'\n\t\t\tAND p.phase",
    "test": "TestOperatorFinishRemoteSteps",
    "subtest": "push-owner",
    "package": "host/store",
    "expect": "remote reservation:",
    "outside": false,
    "kind": "kill"
  },
  {
    "id": "s11b-store-card-owner",
    "milestone": "M3",
    "path": "host/store/operator_finish_remote.go",
    "old": "AND s.owner=a.owner AND s.identity=a.v3_id AND s.receipt=?",
    "new": "AND s.identity=a.v3_id AND s.receipt=?",
    "test": "TestOperatorFinishRemoteSteps",
    "subtest": "card-owner",
    "package": "host/store",
    "expect": "remote reservation:",
    "outside": false,
    "kind": "kill"
  },
  {
    "id": "s11b-store-card-expiry",
    "milestone": "M3",
    "path": "host/store/operator_finish_remote.go",
    "old": "now >= min(card.ExpiresAt, deadline)",
    "new": "now >= deadline",
    "test": "TestOperatorFinishRemoteSteps",
    "subtest": "expired",
    "package": "host/store",
    "expect": "remote reservation:",
    "outside": false,
    "kind": "kill"
  },
  {
    "id": "s11b-store-scope-expiry",
    "milestone": "M3",
    "path": "host/store/operator_finish_remote.go",
    "old": "now >= min(card.ExpiresAt, deadline)",
    "new": "now >= card.ExpiresAt",
    "test": "TestOperatorFinishRemoteSteps",
    "subtest": "scope-expired",
    "package": "host/store",
    "expect": "remote reservation:",
    "outside": false,
    "kind": "kill"
  },
  {
    "id": "s11b-store-created",
    "milestone": "M3",
    "path": "host/store/operator_finish_remote.go",
    "old": "now < card.CreatedAt || ",
    "new": "",
    "test": "TestOperatorFinishRemoteSteps",
    "subtest": "before-creation",
    "package": "host/store",
    "expect": "remote reservation:",
    "outside": false,
    "kind": "kill"
  },
  {
    "id": "s11b-store-kind",
    "milestone": "M3",
    "path": "host/store/operator_finish_remote.go",
    "old": "(key.Kind != \"label\" && key.Kind != \"pull-request\") || ",
    "new": "",
    "test": "TestOperatorFinishRemoteSteps",
    "subtest": "kind",
    "package": "host/store",
    "expect": "remote reservation:",
    "outside": false,
    "kind": "kill"
  },
  {
    "id": "s11b-store-before-reserve",
    "milestone": "M3",
    "path": "host/store/operator_finish_remote.go",
    "old": "AND (?=1 OR EXISTS",
    "new": "AND (?=2 OR EXISTS",
    "test": "TestOperatorFinishRemoteSteps",
    "subtest": "before-reserve",
    "package": "host/store",
    "expect": "remote reservation:",
    "outside": false,
    "kind": "kill"
  },
  {
    "id": "s11b-store-generation",
    "milestone": "M3",
    "path": "host/store/operator_finish_remote.go",
    "old": "a.generation=? AND a.owner=?",
    "new": "(? IS NOT NULL) AND a.owner=?",
    "test": "TestOperatorFinishRemoteSteps",
    "subtest": "generation",
    "package": "host/store",
    "expect": "remote reservation:",
    "outside": false,
    "kind": "kill"
  },
  {
    "id": "s11b-store-receipt",
    "milestone": "M3",
    "path": "host/store/operator_finish_remote.go",
    "old": "p.identity=? AND p.receipt=?",
    "new": "p.identity=? AND (? IS NOT NULL)",
    "test": "TestOperatorFinishRemoteSteps",
    "subtest": "receipt",
    "package": "host/store",
    "expect": "remote reservation:",
    "outside": false,
    "kind": "kill"
  },
  {
    "id": "s11b-store-card",
    "milestone": "M3",
    "path": "host/store/operator_finish_remote.go",
    "old": "s.identity=a.v3_id AND s.receipt=?",
    "new": "s.identity=a.v3_id AND (? IS NOT NULL)",
    "test": "TestOperatorFinishRemoteSteps",
    "subtest": "card",
    "package": "host/store",
    "expect": "remote reservation:",
    "outside": false,
    "kind": "kill"
  },
  {
    "id": "s11b-store-dispatch-time",
    "milestone": "M3",
    "path": "host/store/operator_finish_remote.go",
    "old": "version=2, created_at=excluded.created_at",
    "new": "version=2",
    "test": "TestOperatorFinishRemoteSteps",
    "subtest": "normal",
    "package": "host/store",
    "expect": "dispatch time:",
    "outside": false,
    "kind": "kill"
  },
  {
    "id": "s11b-store-no-rebegin",
    "milestone": "M3",
    "path": "host/store/operator_finish_remote.go",
    "old": "AND owner=excluded.owner AND phase='reserved' AND version=1",
    "new": "AND owner=excluded.owner AND phase='reserved'",
    "test": "TestOperatorFinishRemoteSteps",
    "subtest": "normal",
    "package": "host/store",
    "expect": "re-dispatch:",
    "outside": false,
    "kind": "kill"
  },
  {
    "id": "s11b-store-offer-expired",
    "milestone": "M3",
    "path": "host/store/operator_finish_remote.go",
    "old": "json_extract(s.receipt,'$.expiresAt')>?",
    "new": "json_extract(s.receipt,'$.expiresAt')>=?",
    "test": "TestOperatorFinishRemoteSteps",
    "subtest": "normal",
    "package": "host/store",
    "expect": "expired undispatched PR selected",
    "outside": false,
    "kind": "kill"
  },
  {
    "id": "s11b-store-offer-dispatched",
    "milestone": "M3",
    "path": "host/store/operator_finish_remote.go",
    "old": "AND d.kind IN ('label','pull-request') AND d.phase='reserved' AND d.version=2))",
    "new": "AND d.kind IN ('label','pull-request') AND d.phase='reserved' AND d.version=3))",
    "test": "TestOperatorFinishRemoteSteps",
    "subtest": "normal",
    "package": "host/store",
    "expect": "dispatched PR was not selected",
    "outside": false,
    "kind": "kill"
  },
  {
    "id": "s11b-store-skip-observed",
    "milestone": "M3",
    "path": "host/store/operator_finish_remote.go",
    "old": "AND r.owner=a.owner AND r.phase='observed')",
    "new": "AND r.owner=a.owner AND r.phase='reserved')",
    "test": "TestOperatorFinishRemoteSteps",
    "subtest": "normal",
    "package": "host/store",
    "expect": "fresh observed push not selected",
    "outside": false,
    "kind": "kill"
  },
  {
    "id": "s11b-store-receipt-url",
    "milestone": "M3",
    "path": "host/store/operator_finish_remote.go",
    "old": "!strings.EqualFold(p.URL, want)",
    "new": "(!strings.EqualFold(p.URL, want) && p.Number < 0)",
    "test": "TestOperatorFinishRemoteSteps",
    "subtest": "normal",
    "package": "host/store",
    "expect": "observed PR identity or link",
    "outside": false,
    "kind": "kill"
  },
  {
    "id": "s11b-live-pr",
    "milestone": "M3",
    "path": "host/store/operator_finish_remote.go",
    "old": "immediately before the write. Both arms",
    "new": "before the write. Both arms",
    "test": "TestOperatorFinishRemoteSteps",
    "subtest": "normal",
    "package": "host/store",
    "expect": "",
    "outside": false,
    "kind": "live"
  },
  {
    "id": "s11b-pr-label-write-ahead",
    "milestone": "M3",
    "path": "cmd/ailang-worldd/operator_finish_remote.go",
    "old": "\t\tif err := advance(labelKey); err != nil {\n\t\t\treturn err\n\t\t}\n\t\tif err := seam.CreateLabel(ctx, auth.Home, auth.Repo); err != nil {\n\t\t\treturn errOperatorFinishLabelUncertain\n\t\t}",
    "new": "\t\tif err := seam.CreateLabel(ctx, auth.Home, auth.Repo); err != nil {\n\t\t\treturn errOperatorFinishLabelUncertain\n\t\t}\n\t\tif err := advance(labelKey); err != nil {\n\t\t\treturn err\n\t\t}",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/label-lost-reply",
    "package": "cmd/ailang-worldd",
    "expect": "label step:",
    "outside": true,
    "kind": "kill"
  },
  {
    "id": "s11b-pr-write-ahead",
    "milestone": "M3",
    "path": "cmd/ailang-worldd/operator_finish_remote.go",
    "old": "\tif err := advance(key); err != nil {\n\t\treturn err\n\t}\n\tif _, err := seam.CreatePR(ctx, wt, auth.Repo, scope.Base, scope.Head, r.Title, body.Name(), scope.Draft); err != nil {\n\t\treturn errOperatorFinishPRUncertain\n\t}",
    "new": "\tif _, err := seam.CreatePR(ctx, wt, auth.Repo, scope.Base, scope.Head, r.Title, body.Name(), scope.Draft); err != nil {\n\t\treturn errOperatorFinishPRUncertain\n\t}\n\tif err := advance(key); err != nil {\n\t\treturn err\n\t}",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/foreign-create-url",
    "package": "cmd/ailang-worldd",
    "expect": "pull-request step:",
    "outside": true,
    "kind": "kill"
  },
  {
    "id": "s11b-pr-turn",
    "milestone": "M3",
    "path": "cmd/ailang-worldd/operator_finish_push.go",
    "old": "return e.finishRemote(ctx, c, h, src)",
    "new": "return err",
    "test": "TestOperatorFinishRouteWorker",
    "subtest": "pr/mismatch",
    "package": "cmd/ailang-worldd",
    "expect": "PR refusal mismatch:",
    "outside": true,
    "kind": "kill"
  }
]
````



````text changed-M1
cmd/ailang-worldd/operator_finish_push_test.go
host/store/operator_finish_push_test.go
host/worktree/push_test.go
````



````text changed-M2
cmd/ailang-worldd/episode_finish_dispatch.go
cmd/ailang-worldd/episode_finish_dispatch_test.go
cmd/ailang-worldd/episode_finish_m2_test.go
cmd/ailang-worldd/episode_finish_m3_test.go
cmd/ailang-worldd/operator_finish_auth.go
cmd/ailang-worldd/operator_finish_push_test.go
host/checkrun/checkrun.go
host/checkrun/checkrun_test.go
host/store/operator_finish_push_test.go
host/worktree/push_test.go
````



````text changed-M3
cmd/ailang-worldd/episode_finish_dispatch.go
cmd/ailang-worldd/episode_finish_dispatch_test.go
cmd/ailang-worldd/episode_finish_m2_test.go
cmd/ailang-worldd/episode_finish_m3_test.go
cmd/ailang-worldd/operator_finish_auth.go
cmd/ailang-worldd/operator_finish_push.go
cmd/ailang-worldd/operator_finish_push_test.go
cmd/ailang-worldd/operator_finish_readback.go
cmd/ailang-worldd/operator_finish_remote.go
cmd/ailang-worldd/operator_finish_remote_test.go
cmd/ailang-worldd/operator_finish_runner.go
cmd/ailang-worldd/operator_runner.go
docs/QUICKSTART.md
host/checkrun/checkrun.go
host/checkrun/checkrun_test.go
host/daemon/surface_operator_read.go
host/store/operator_finish.go
host/store/operator_finish_push_test.go
host/store/operator_finish_remote.go
host/store/operator_finish_remote_test.go
host/worktree/push_test.go
````



````text named-mutant-ids.txt
j-env-dropped M1
j-lock-early M1
j-select-owner M1
j-remote-check-dropped M1
j-receipt-before M1
s11b-live-push M1
s11b-view-duplicates M2
s11b-view-nil-array M2
s11b-view-no-id M2
s11b-view-url M2
s11b-view-state M2
s11b-view-state-closed M2
s11b-view-state-merged M2
s11b-view-head-repo M2
s11b-view-head-owner M2
s11b-view-head-ref M2
s11b-view-head-oid M2
s11b-view-base M2
s11b-view-title M2
s11b-view-body M2
s11b-view-draft M2
s11b-view-missing-draft M2
s11b-view-label M2
s11b-view-read-env M2
s11b-view-argv M2
s11b-output-truncation M2
s11b-output-old-cap M2
s11b-terminal-view-argv M2
s11b-live-view M2
s11b-pr-push-gate M3
s11b-pr-scope M3
s11b-pr-label-removed M3
s11b-pr-label-resume M3
s11b-pr-existing M3
s11b-pr-revoke M3
s11b-pr-ref M3
s11b-pr-draft M3
s11b-pr-create-url M3
s11b-pr-second-create M3
s11b-pr-skip-reconcile M3
s11b-pr-pending-text M3
s11b-pr-browser-url M3
s11b-store-push-version M3
s11b-store-push-owner M3
s11b-store-card-owner M3
s11b-store-card-expiry M3
s11b-store-scope-expiry M3
s11b-store-created M3
s11b-store-kind M3
s11b-store-before-reserve M3
s11b-store-generation M3
s11b-store-receipt M3
s11b-store-card M3
s11b-store-dispatch-time M3
s11b-store-no-rebegin M3
s11b-store-offer-expired M3
s11b-store-offer-dispatched M3
s11b-store-skip-observed M3
s11b-store-receipt-url M3
s11b-live-pr M3
s11b-pr-label-write-ahead M3
s11b-pr-write-ahead M3
s11b-pr-turn M3
````

## 7. Executor and snapshot contract

The executor is `codex:gpt-6.2-sol`. From the sprint worktree it extracts the `bash apply` fence with awk and runs it under `/bin/bash`. The block checks the full HEAD and clean product directories, extracts the named tools and diff fences and applies each incremental patch only with `/usr/bin/patch -p1 -E`. It runs sandbox-safe fast acceptance and writes a cumulative snapshot under `$HOME/.ailang/state/world-iter458/snap/<M>`. Any failed guard exits before the final success marker. The two plan artifacts stay untracked while the executor runs.

| Snapshot | STATUS entries | DELETED | MANIFEST entries |
|---|---:|---:|---:|
| M1 | 3 | 0 | 3 |
| M2 | 10 | 0 | 10 |
| M3 | 21 | 0 | 21 |

The controller runs each `commit-M<k>` fence outside the sandbox through `commit_ms.sh`. A bottom cut uses `PLAN_LAST_MILESTONE` for the last applied milestone and runs the final guard there. The commit gates exercise the inherited file/asset selectors, sticky parent and broker subprocess-site guard, followed by the whole guards on the last milestone. They never run whole cmd/daemon.


Round 2 ran the Bash 3.2 apply fence below verbatim in rehearsal mode on a fresh `git archive a9c6c39f` export under `$S/rt-apply-r2`. The log is `$S/rt-r2/apply.raw`. An independent extraction of Appendix P applied to a second fresh archive also gave full-tree `diff -r` rc 0 with empty output at each milestone (`$S/rt-r2/roundtrip.raw`).

````text
APPLY_OK M1
ACCEPT_OK M1 fast
SNAPSHOT_FILES M1 status=3 deleted=0 manifest=3
SNAPSHOT_OK M1
ROUNDTRIP_DIFF_OK M1 cmd
ROUNDTRIP_DIFF_OK M1 host
ROUNDTRIP_DIFF_OK M1 docs
ROUNDTRIP_ABSENT M1 app
ROUNDTRIP_DIFF_OK M1 unfiltered
APPLY_OK M2
ACCEPT_OK M2 fast
SNAPSHOT_FILES M2 status=10 deleted=0 manifest=10
SNAPSHOT_OK M2
ROUNDTRIP_DIFF_OK M2 cmd
ROUNDTRIP_DIFF_OK M2 host
ROUNDTRIP_DIFF_OK M2 docs
ROUNDTRIP_ABSENT M2 app
ROUNDTRIP_DIFF_OK M2 unfiltered
APPLY_OK M3
ACCEPT_OK M3 fast
SNAPSHOT_FILES M3 status=21 deleted=0 manifest=21
SNAPSHOT_OK M3
ROUNDTRIP_DIFF_OK M3 cmd
ROUNDTRIP_DIFF_OK M3 host
ROUNDTRIP_DIFF_OK M3 docs
ROUNDTRIP_ABSENT M3 app
ROUNDTRIP_DIFF_OK M3 unfiltered
FINAL_APPLY_RC 0
````



````bash commit-M1
set -euo pipefail
S="$HOME/.ailang/state/world-iter458/plan-scratch"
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
S="$HOME/.ailang/state/world-iter458/plan-scratch"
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
S="$HOME/.ailang/state/world-iter458/plan-scratch"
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
B=a9c6c39fe69dbe817ddb5f946a93f974f666e7ff
WT=/Users/voightkampff/dev/sunholo-data/.wt-world-iter458-row243-v4s11b
STATE="$HOME/.ailang/state/world-iter458"
S="$STATE/plan-scratch"
PLAN="$WT/design_docs/planned/w-world-address-bar-verbs-v4s11b-sprint-plan.md"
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

## 8. S11c — the remainder

The following carries retain S11 §8 order. This sprint has 103 changed lines of capacity left. The touch-point counts below measure existing source, tests or prior patches. They are sizing inputs for S11c and do not claim that a compiled implementation of each carry already exists.

| Carry | Measured surface and next admission |
|---|---|
| 3. Finish record, detach and revoke | Existing finish handler 107 lines (`host/daemon/episode_finish.go:135–241`); terminal record/detach/revoke sequence 15 lines (`cmd/ailang-worldd/episode_finish.go:483–497`), plus the detached-head/ref and credential readbacks. Needs new `record-observed` proof, atomic heads, exact repair/refusal cases, and cleanup. This full trace and its gates take the next slot. |
| 4. Dispatched-but-unproven push status | Two producers, one QUICKSTART fixture and the existing `push/dispatched-unproven` route row. S11's comparable wording-only milestone measured 36 lines. |
| 5. Terminal transition for admitted push expired before dispatch | Base selector `host/store/operator_finish_push.go:34–44` (11 lines), existing card expiry transaction and `push/expired`/expiry rows. Discuss state-transition drift with row 275 if changing it. Preserve the retained commit. |
| Definitive push rejection | The existing proof surface is the one `PushIsolated` call with a shared uncertain error and the `push/race-rejected` row. Classify only positive rejection evidence through the same push boundary; retain read-only reconcile for uncertainty. |
| 6. Successor finish | The exact refusal is at `cmd/ailang-worldd/operator_finish_manifest.go:27–35` (9 lines in shell), and at its expiry fixture. Needs review admission for a committed HEAD, dedup and commit/check receipt reuse and a fresh V3 key card. Only then restore the fresh-review instruction. |
| 7. Exit evidence | Second actual runner process with the installed-kernel and episode locks, judge-454 N3 title double-mutant proof, start-to-PR Chrome with lost reply and reconnect and the exact URL. Judge-456 carries the first-bar-entry wait, the `newFinishRoute` comment, a decided-but-unread Chrome row, and the `j-app-live-noconnected` equivalence proof. Browser evidence needs at least three paired outside readings. |

## Appendix P. Compiled patches

The patches are generated from the gofmt-clean stage exports using §6's `mkpatch.py`. M1 is based on the pristine archive, M2 is incremental from M1, and M3 is incremental from M2. §7 checks each cumulative stage against a fresh archive.

### M1 — Close the five judge-457 behavioural gaps


````diff M1
--- a/cmd/ailang-worldd/operator_finish_push_test.go
+++ b/cmd/ailang-worldd/operator_finish_push_test.go
@@ -14,11 +14,26 @@
 	"os"
 	"path/filepath"
 	"strings"
+	"syscall"
 	"testing"
 
 	"github.com/sunholo-data/ailang-world/host/store"
 )
 
+// The push child's synchronous witness uses an independent open description.
+func TestOperatorFinishPushChildLock(t *testing.T) {
+	if len(os.Args) < 4 || os.Args[len(os.Args)-3] != "--finish-push-lock" {
+		t.Skip("only invoked inside the fake push")
+	}
+	lock, err := store.OpenOperatorEpisodeLock(os.Args[len(os.Args)-2], os.Args[len(os.Args)-1])
+	if lock != nil {
+		_ = lock.Close()
+	}
+	if !errors.Is(err, syscall.EWOULDBLOCK) {
+		t.Fatalf("episode lock was not held during git push: %v", err)
+	}
+}
+
 func (p finishRechecks) push(t *testing.T, row store.OperatorActionRow, j store.OperatorFinishJournal, reason func() string) {
 	t.Helper()
 	f := p.f
@@ -34,6 +49,13 @@
 	}
 	branch := p.start.Branch
 	pushLog := filepath.Join(f.home, "git-push-log")
+	witness := filepath.Join(f.home, "push-lock-witness")
+	binary, err := os.Executable()
+	if err != nil {
+		t.Fatal(err)
+	}
+	checkLock := "GORACE=atexit_sleep_ms=0 " + shellQuote(binary) + " -test.run='^TestOperatorFinishPushChildLock$' -- --finish-push-lock " +
+		shellQuote(f.c.Credentials) + " " + shellQuote(row.Episode) + " > " + shellQuote(witness) + " 2>&1 || exit 97; "
 	race := filepath.Join(f.home, "push-race")
 	other := presetGit(t, repo, "-c", "user.name=Fixture", "-c", "user.email=fixture@invalid", "--git-dir="+p.bare, "commit-tree", "-m", "not an ancestor", presetGit(t, repo, "--git-dir="+p.bare, "rev-parse", "HEAD^{tree}"))
 	// The fake git maps the approved remote to the bare repository for exact ref reads and pushes,
@@ -41,7 +63,7 @@
 	writeFinishTestTool(t, &f.c, f.c.ToolDirs[0], "git", "for arg; do case \"$arg\" in fetch|clone|pull|send-pack|fetch-pack|receive-pack|upload-pack|remote|submodule) touch "+shellQuote(p.trace)+"; exit 96;; esac; done\n"+
 		"case \" $* \" in *' ls-remote --symref '*) exec "+shellQuote(repo.git)+" --git-dir=/dev/null ls-remote --symref -- "+shellQuote(p.bare)+" HEAD;;\n"+
 		"*' ls-remote --heads '*|*' push '*)\n"+
-		"  case \" $* \" in *' push '*) printf '%s\\n' \"$*\" >> "+shellQuote(pushLog)+"; if [ -e "+shellQuote(race)+" ]; then "+shellQuote(repo.git)+" --git-dir="+shellQuote(p.bare)+" update-ref refs/heads/"+branch+" "+other+"; fi;; esac\n"+
+		"  case \" $* \" in *' push '*) printf '%s\\n' \"$*\" >> "+shellQuote(pushLog)+"; if [ -e "+shellQuote(witness+".enabled")+" ]; then "+checkLock+" fi; if [ -e "+shellQuote(race)+" ]; then "+shellQuote(repo.git)+" --git-dir="+shellQuote(p.bare)+" update-ref refs/heads/"+branch+" "+other+"; fi;; esac\n"+
 		"  n=$#; for a; do [ \"$a\" = "+shellQuote(fixtureFinishRemote)+" ] && a="+shellQuote(p.bare)+"; set -- \"$@\" \"$a\"; done; shift \"$n\"; exec "+shellQuote(repo.git)+" \"$@\";;\n"+
 		"esac\n"+
 		"for arg; do case \"$arg\" in commit-tree|update-ref|read-tree) printf '%s\\n' \"$arg\" >> "+shellQuote(p.effectTrace)+";; esac; done\n"+
@@ -89,9 +111,14 @@
 			undo := setup()
 			defer undo()
 			before, rows, remote, log := p.state(t), p.cardRows(t), refs(), pushes()
+			wantRemedy := want.Error()
+			var busy operatorFinishBusy
+			if errors.As(want, &busy) {
+				wantRemedy = "operator finish blocked; inspect action status and durable evidence"
+			}
 			err := turn()
 			if !errors.Is(err, want) || p.state(t) != before || p.cardRows(t) != rows || refs() != remote || pushes() != log ||
-				want != store.ErrOperatorMissing && finishRefusal(err) != want.Error() || reason() != verified {
+				want != store.ErrOperatorMissing && finishRefusal(err) != wantRemedy || reason() != verified {
 				t.Fatalf("%s: %v, want %v with no remote write and nothing recorded (%q)", name, err, want, reason())
 			}
 		})
@@ -116,6 +143,28 @@
 		presetGit(t, repo, "remote", "set-url", p.start.Remote.Name, "https://github.com/fixture/changed.git")
 		return func() { presetGit(t, repo, "remote", "set-url", p.start.Remote.Name, p.start.Remote.URL); undo() }
 	})
+	refuse("foreign-start-remote", errOperatorFinishUncertain, func() func() {
+		undo, restore := fresh(), dispatched()
+		presetGit(t, repo, "push", "-q", p.bare, card.SHA+":refs/heads/"+branch)
+		unset := func() { presetGit(t, repo, "--git-dir="+p.bare, "update-ref", "-d", "refs/heads/"+branch) }
+		changed := *p.start
+		changed.Remote.URL = "https://github.com/fixture/other.git"
+		p.setStart(t, &changed)
+		return func() { p.setStart(t, p.start); unset(); restore(); undo() }
+	})
+	refuse("busy", operatorFinishBusy(row.ID), func() func() {
+		undo := fresh()
+		held, err := store.OpenOperatorEpisodeLock(f.c.Credentials, row.Episode)
+		if err != nil {
+			t.Fatal(err)
+		}
+		return func() {
+			if err := held.Close(); err != nil {
+				t.Fatal(err)
+			}
+			undo()
+		}
+	})
 	// A crash after the write-ahead record and before the push left: no proof, never dispatched again.
 	refuse("dispatched-unproven", errOperatorFinishPushUncertain, func() func() {
 		undo, restore := fresh(), dispatched()
@@ -158,12 +207,39 @@
 		p.exec(t, "UPDATE operator_action_steps SET phase='reserved', version=1, receipt=NULL WHERE kind='push'")
 		presetGit(t, repo, "--git-dir="+p.bare, "update-ref", "-d", "refs/heads/"+branch)
 	})
+	t.Run("push/receipt-before", func(t *testing.T) {
+		defer fresh()()
+		presetGit(t, repo, "push", "-q", p.bare, card.SHA+":refs/heads/"+branch)
+		remote, log := refs(), pushes()
+		if err := turn(); err != nil {
+			t.Fatal(err)
+		}
+		observed, err := f.db.ReadOperatorFinishJournal(ctx, operatorPreparationCAS(awaiting))
+		if err != nil || observed.PushPhase != "observed" ||
+			observed.Pushed != (store.OperatorFinishPushed{State: "pushed", Remote: fixtureFinishRemote,
+				Ref: "refs/heads/" + branch, SHA: card.SHA, Before: card.SHA}) ||
+			refs() != remote || pushes() != log {
+			t.Fatalf("same-SHA observation lost before or wrote remotely: %+v %v", observed.Pushed, err)
+		}
+		p.exec(t, "UPDATE operator_action_steps SET phase='reserved', version=1, receipt=NULL WHERE kind='push'")
+		presetGit(t, repo, "--git-dir="+p.bare, "update-ref", "-d", "refs/heads/"+branch)
+	})
 	t.Run("push/once", func(t *testing.T) {
 		defer fresh()()
 		before := p.state(t)
+		seedStartFixtureFile(t, witness+".enabled", nil)
 		if err := turn(); err != nil {
-			t.Fatalf("the reserved push did not run: %v", err)
+			probe, _ := os.ReadFile(witness)
+			t.Fatalf("the reserved push did not run: %v (lock witness: %s)", err, probe)
 		}
+		if probe, err := os.ReadFile(witness); err != nil || string(probe) != "PASS\n" {
+			t.Fatalf("push lock witness: %q %v", probe, err)
+		}
+		released, err := store.OpenOperatorEpisodeLock(f.c.Credentials, row.Episode)
+		if err != nil {
+			t.Fatalf("push did not release episode lock: %v", err)
+		}
+		_ = released.Close()
 		want := "push " + fixtureFinishRemote + " " + card.SHA + ":refs/heads/" + branch + "\n"
 		if log := pushes(); strings.Count(log, "\n") != 1 || !strings.HasSuffix(log, " "+want) || strings.Contains(log, "-f") ||
 			!strings.Contains(refs(), "refs/heads/"+branch+" "+card.SHA+"\n") {
--- a/host/store/operator_finish_push_test.go
+++ b/host/store/operator_finish_push_test.go
@@ -112,6 +112,21 @@
 			t.Fatalf("a second reservation or read-back: %v", err)
 		}
 	})
+	t.Run("foreign-push-owner", func(t *testing.T) {
+		c, cas, card := approved(t)
+		now := card.ExpiresAt - 1
+		if err := c.ReserveOperatorFinishPush(ctx, cas, "runner", card, approver, vrDecision, now); err != nil {
+			t.Fatal(err)
+		}
+		if row, err := c.NextOperatorFinishPush(ctx, now); err != nil || row.ID != cas.ID {
+			t.Fatalf("own reservation not selected: %q %v", row.ID, err)
+		}
+		operatorExec(t, c, "UPDATE operator_action_steps SET owner='foreign-runner' WHERE kind='push'")
+		before := cardState(t, c)
+		if _, err := c.NextOperatorFinishPush(ctx, now); !errors.Is(err, ErrOperatorMissing) || cardState(t, c) != before {
+			t.Fatalf("foreign reservation must be invisible without writing: %v", err)
+		}
+	})
 	t.Run("superseded-not-offered", func(t *testing.T) {
 		c, cas, card := cardFixture(t)
 		if err := c.LinkOperatorFinishCard(ctx, cas, "runner", card, card.CreatedAt); err != nil {
--- a/host/worktree/push_test.go
+++ b/host/worktree/push_test.go
@@ -7,6 +7,8 @@
 	"path/filepath"
 	"strings"
 	"testing"
+
+	"github.com/sunholo-data/ailang-world/host/childenv"
 )
 
 func TestPushLocalNeverForces(t *testing.T) {
@@ -30,9 +32,9 @@
 	query("-C", repo, "config", "user.name", "Fixture")
 	query("-C", repo, "config", "user.email", "fixture@example.invalid")
 	query("-C", repo, "config", "commit.gpgsign", "false")
-	query("-C", repo, "commit", "--allow-empty", "-qm", "base")
+	query("-C", repo, "-c", "user.name=Fixture", "-c", "user.email=fixture@invalid", "commit", "--allow-empty", "-qm", "base")
 	base := query("-C", repo, "rev-parse", "HEAD")
-	query("-C", repo, "commit", "--allow-empty", "-qm", "remote tip")
+	query("-C", repo, "-c", "user.name=Fixture", "-c", "user.email=fixture@invalid", "commit", "--allow-empty", "-qm", "remote tip")
 	tip := query("-C", repo, "rev-parse", "HEAD")
 	if err := Push(ctx, git, repo, remote, tip, "world/ep1"); err != nil {
 		t.Fatal(err)
@@ -42,7 +44,7 @@
 		t.Fatal(err)
 	}
 	query("-C", repo, "add", "different")
-	query("-C", repo, "commit", "-qm", "diverged")
+	query("-C", repo, "-c", "user.name=Fixture", "-c", "user.email=fixture@invalid", "commit", "-qm", "diverged")
 	sha := query("-C", repo, "rev-parse", "HEAD")
 	if err := Push(ctx, git, repo, remote, sha, "world/ep1"); err == nil {
 		t.Fatal("non-fast-forward push succeeded")
@@ -80,9 +82,9 @@
 	query("init", "--bare", "-q", remote)
 	query("-C", repo, "config", "user.name", "Fixture")
 	query("-C", repo, "config", "user.email", "fixture@example.invalid")
-	query("-C", repo, "commit", "--allow-empty", "-qm", "base")
+	query("-C", repo, "-c", "user.name=Fixture", "-c", "user.email=fixture@invalid", "commit", "--allow-empty", "-qm", "base")
 	base := query("-C", repo, "rev-parse", "HEAD")
-	query("-C", repo, "commit", "--allow-empty", "-qm", "tip")
+	query("-C", repo, "-c", "user.name=Fixture", "-c", "user.email=fixture@invalid", "commit", "--allow-empty", "-qm", "tip")
 	tip := query("-C", repo, "rev-parse", "HEAD")
 	env := []string{"HOME=" + root, "PATH=" + os.Getenv("PATH"), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null"}
 	if err := PushIsolated(ctx, git, []string{"-c", "protocol.file.allow=never"}, env, repo, remote, tip, "world/ep1"); err == nil {
@@ -101,3 +103,39 @@
 		}
 	}
 }
+
+func TestPushIsolatedPassesAllowlistedEnv(t *testing.T) {
+	ctx := context.Background()
+	dir := t.TempDir()
+	git := filepath.Join(dir, "git")
+	log := git + ".env"
+	script := `#!/bin/sh
+printf '%s\n' "${HOME-}" "${PATH-}" "${GIT_TERMINAL_PROMPT-}" "${SSH_AUTH_SOCK-}" "${GIT_SSH_COMMAND-}" "${` + childenv.CredentialVariable + `-}" >> "${0}.env"
+`
+	if err := os.WriteFile(git, []byte(script), 0o700); err != nil {
+		t.Fatal(err)
+	}
+	path := dir + ":/usr/bin:/bin"
+	socket := filepath.Join(dir, "fixture.sock")
+	const ssh = "/usr/bin/ssh -o BatchMode=yes"
+	env := []string{"HOME=" + dir, "PATH=" + path, "GIT_TERMINAL_PROMPT=0",
+		"SSH_AUTH_SOCK=" + socket, "GIT_SSH_COMMAND=" + ssh, childenv.CredentialVariable + "=fixture-only"}
+	t.Setenv(childenv.CredentialVariable, "ambient-fixture-only")
+	sha := strings.Repeat("a", 40)
+	if err := PushIsolated(ctx, git, nil, env, dir, "/fixture.git", sha, "world/ep1"); err != nil {
+		t.Fatal(err)
+	}
+	want := strings.Join([]string{dir, path, "0", socket, ssh, "", ""}, "\n")
+	got, err := os.ReadFile(log)
+	if err != nil || string(got) != want {
+		t.Fatalf("push child did not receive the scrubbed allowlist: %q (%v)", got, err)
+	}
+	if err := PushIsolated(ctx, git, nil, env, dir, "/fixture.git", sha, "+world/ep1"); err == nil ||
+		!strings.Contains(err.Error(), "invalid push destination") {
+		t.Fatalf("unsafe destination: %v", err)
+	}
+	after, err := os.ReadFile(log)
+	if err != nil || string(after) != string(got) {
+		t.Fatalf("refusal changed the child log: %q (%v)", after, err)
+	}
+}
````


### M2 — Extend the one GitHub PR lookup


````diff M2
--- a/cmd/ailang-worldd/episode_finish_dispatch.go
+++ b/cmd/ailang-worldd/episode_finish_dispatch.go
@@ -26,7 +26,7 @@
 	Ancestor(context.Context, string, string, string, string) (bool, error)
 	Push(context.Context, string, string, string, string, string) error
 	CreateLabel(context.Context, string, string) error
-	ViewPR(context.Context, string, string, string) (daemon.FinishPR, bool, error)
+	ViewPR(context.Context, string, string, string, *finishPRIntent) (finishPRObservation, bool, error)
 	CreatePR(context.Context, string, string, string, string, string, string, bool) (daemon.FinishPR, error)
 }
 
@@ -34,11 +34,19 @@
 var finishBeforeDispatch func()
 
 type productionFinishDispatch struct {
-	gh string
+	gh      string
+	env     []string
+	timeout time.Duration
 }
 
 func (p *productionFinishDispatch) ghRun(ctx context.Context, wt string, args ...string) (string, error) {
-	result, err := checkrun.Run(ctx, append([]string{p.gh}, args...), wt, 30*time.Second)
+	argv := append([]string{p.gh}, args...)
+	timeout := p.timeout
+	if timeout == 0 {
+		timeout = 30 * time.Second
+	}
+	// Two PRs can include the V3 body's full JSON-escaped 60 kB each.
+	result, err := checkrun.RunOutput(ctx, argv, wt, timeout, p.env, 1<<20)
 	if err != nil {
 		return "", err
 	}
@@ -49,10 +57,12 @@
 }
 
 func (p *productionFinishDispatch) Prepare(ctx context.Context, wt, repo string) (bool, error) {
-	var err error
-	p.gh, err = exec.LookPath("gh")
-	if err != nil {
-		return false, err
+	if p.gh == "" {
+		var err error
+		p.gh, err = exec.LookPath("gh")
+		if err != nil {
+			return false, err
+		}
 	}
 	out, err := p.ghRun(ctx, wt, "label", "list", "-R", repo, "--search", "ailang-world", "--json", "name", "--jq", `any(.[]; .name == "ailang-world")`)
 	if err != nil {
@@ -103,29 +113,86 @@
 	return err
 }
 
-func (p *productionFinishDispatch) ViewPR(ctx context.Context, wt, repo, branch string) (daemon.FinishPR, bool, error) {
-	out, err := p.ghRun(ctx, wt, "pr", "view", branch, "-R", repo, "--json", "url,number,isDraft,state", "--jq", "{url,number,isDraft,state}")
+const finishPRFields = "url,number,isDraft,state,id,headRepository,headRepositoryOwner,headRefName,headRefOid,baseRefName,title,body,labels"
+
+type finishPRIntent struct {
+	Base, SHA, TitleSHA, BodySHA string
+	Draft                        bool
+}
+
+type finishPRObservation struct {
+	daemon.FinishPR
+	IsDraft             *bool
+	ID                  string
+	State               string
+	HeadRefName         string
+	HeadRefOid          string
+	BaseRefName         string
+	Title               string
+	Body                string
+	HeadRepository      struct{ Name string }
+	HeadRepositoryOwner struct{ Login string }
+	Labels              []struct{ Name string }
+}
+
+// ViewPR preserves the terminal's branch lookup. A runner intent instead
+// demands a unique candidate across all states and verifies its signed fields.
+func (p *productionFinishDispatch) ViewPR(ctx context.Context, wt, repo, branch string, intent *finishPRIntent) (finishPRObservation, bool, error) {
+	args := []string{"pr", "view", branch, "-R", repo, "--json", finishPRFields, "--jq", "[.]"}
+	if intent != nil {
+		// Keep competing base branches and forks visible so they cannot
+		// turn a mismatched PR into an apparently empty result.
+		args = []string{"pr", "list", "-R", repo, "--head", branch,
+			"--state", "all", "--limit", "2", "--json", finishPRFields}
+	}
+	out, err := p.ghRun(ctx, wt, args...)
 	if err != nil {
-		if strings.Contains(err.Error(), "no pull requests found") {
-			return daemon.FinishPR{}, false, nil
+		if intent == nil && strings.Contains(err.Error(), "no pull requests found") {
+			return finishPRObservation{}, false, nil
 		}
-		return daemon.FinishPR{}, false, err
+		return finishPRObservation{}, false, err
 	}
-	if out == "null" {
-		return daemon.FinishPR{}, false, nil
+	if intent == nil && out == "null" {
+		return finishPRObservation{}, false, nil
 	}
-	var wire struct {
-		URL     string `json:"url"`
-		Number  int    `json:"number"`
-		IsDraft bool   `json:"isDraft"`
-		State   string `json:"state"`
+	var matches []finishPRObservation
+	if err := json.Unmarshal([]byte(out), &matches); err != nil || matches == nil || len(matches) > 1 {
+		return finishPRObservation{}, false, fmt.Errorf("invalid or ambiguous PR lookup result")
 	}
-	if json.Unmarshal([]byte(out), &wire) != nil || wire.URL == "" || wire.Number <= 0 {
-		return daemon.FinishPR{}, false, fmt.Errorf("invalid PR lookup result")
+	if len(matches) == 0 {
+		return finishPRObservation{}, false, nil
 	}
-	return daemon.FinishPR{URL: wire.URL, Number: wire.Number, Draft: wire.IsDraft}, wire.State == "OPEN", nil
+	pr := matches[0]
+	pr.Draft = pr.IsDraft != nil && *pr.IsDraft
+	if pr.URL == "" || pr.Number <= 0 {
+		return finishPRObservation{}, false, fmt.Errorf("invalid PR lookup result")
+	}
+	if intent == nil {
+		return pr, pr.State == "OPEN", nil
+	}
+	if !pr.matches(repo, branch, *intent) {
+		return finishPRObservation{}, false, fmt.Errorf("PR lookup differs from the approved identity")
+	}
+	return pr, true, nil
 }
 
+func (pr finishPRObservation) matches(repo, branch string, intent finishPRIntent) bool {
+	if pr.ID == "" || pr.URL != "https://github.com/"+repo+"/pull/"+strconv.Itoa(pr.Number) ||
+		(pr.State != "OPEN" && pr.State != "CLOSED" && pr.State != "MERGED") ||
+		!strings.EqualFold(pr.HeadRepositoryOwner.Login+"/"+pr.HeadRepository.Name, repo) ||
+		pr.HeadRefName != branch || pr.HeadRefOid != intent.SHA || pr.BaseRefName != intent.Base ||
+		finishSHA([]byte(pr.Title)) != intent.TitleSHA || finishSHA([]byte(pr.Body)) != intent.BodySHA ||
+		(pr.IsDraft == nil || pr.Draft != intent.Draft) {
+		return false
+	}
+	for _, label := range pr.Labels {
+		if label.Name == "ailang-world" {
+			return true
+		}
+	}
+	return false
+}
+
 func (p *productionFinishDispatch) CreatePR(ctx context.Context, wt, repo, base, branch, title, body string, draft bool) (daemon.FinishPR, error) {
 	args := []string{"pr", "create", "-R", repo, "--base", base, "--head", branch, "--title", title, "--body-file", body, "--label", "ailang-world"}
 	if draft {
@@ -191,10 +258,11 @@
 			return fail(err)
 		}
 	}
-	pr, found, err := seam.ViewPR(ctx, wt, repo, branch)
+	observed, found, err := seam.ViewPR(ctx, wt, repo, branch, nil)
 	if err != nil {
 		return fail(err)
 	}
+	pr := observed.FinishPR
 	if !found {
 		pr, err = seam.CreatePR(ctx, wt, repo, base, branch, title, body, draft)
 		if err != nil {
--- a/cmd/ailang-worldd/episode_finish_dispatch_test.go
+++ b/cmd/ailang-worldd/episode_finish_dispatch_test.go
@@ -0,0 +1,112 @@
+package main
+
+import (
+	"encoding/json"
+	"os"
+	"path/filepath"
+	"strings"
+	"testing"
+)
+
+func TestFinishProductionGHIdentity(t *testing.T) {
+	dir := t.TempDir()
+	gitHub := filepath.Join(dir, "pinned-gh")
+	script := `#!/bin/sh
+[ "$HOME" = "${0%/*}" ] && [ "$PATH" = /usr/bin:/bin ] || exit 90
+[ "$GH_PROMPT_DISABLED:$GIT_TERMINAL_PROMPT" = 1:0 ] || exit 91
+[ -z "${GH_TOKEN+x}${GH_CONFIG_DIR+x}" ] || exit 92
+printf '%s\n' "$@" > "${0}.args"
+/bin/cat "${0}.reply"
+`
+	if err := os.WriteFile(gitHub, []byte(script), 0o700); err != nil {
+		t.Fatal(err)
+	}
+	t.Setenv("GH_TOKEN", "fixture-only")
+	t.Setenv("GH_CONFIG_DIR", filepath.Join(dir, "ambient-config"))
+	p := (operatorFinishAuth{GH: gitHub, Home: dir, Path: "/usr/bin:/bin"}).dispatch()
+	const repo, branch, base = "fixture/repo", "world/ep1", "dev"
+	const sha = "0123456789012345678901234567890123456789"
+	body := strings.Repeat("body\n", 300)
+	intent := finishPRIntent{Base: base, SHA: sha, TitleSHA: finishSHA([]byte("title")), BodySHA: finishSHA([]byte(body)), Draft: true}
+	// CLI JSON exported by the shared ViewPR query. The terminal's four
+	// fields retain their shape inside each element.
+	candidate := map[string]any{"url": "https://github.com/fixture/repo/pull/7", "number": 7,
+		"isDraft": true, "state": "OPEN", "id": "PR_fixture", "headRepository": map[string]string{"name": "repo"},
+		"headRepositoryOwner": map[string]string{"login": "fixture"}, "headRefName": branch, "headRefOid": sha,
+		"baseRefName": base, "title": "title", "body": body, "labels": []map[string]string{{"name": "ailang-world"}}}
+	for _, tc := range []struct {
+		name, field string
+		value       any
+		want        bool
+	}{
+		{"open", "state", "OPEN", true},
+		{"closed", "state", "CLOSED", true},
+		{"ready", "isDraft", false, true},
+		{"missing-ready", "isDraft", nil, false},
+		{"merged", "state", "MERGED", true},
+		{"wrong-state", "state", "UNKNOWN", false},
+		{"no-id", "id", "", false},
+		{"foreign-url", "url", "https://github.com/other/repo/pull/7", false},
+		{"wrong-number", "number", 8, false},
+		{"missing-url", "url", "", false},
+		{"invalid-number", "number", 0, false},
+		{"foreign-repo", "headRepository", map[string]string{"name": "fork"}, false},
+		{"foreign-owner", "headRepositoryOwner", map[string]string{"login": "fork"}, false},
+		{"wrong-ref", "headRefName", "world/ep2", false},
+		{"wrong-oid", "headRefOid", strings.Repeat("f", 40), false},
+		{"wrong-base", "baseRefName", "main", false},
+		{"wrong-title", "title", "edited", false},
+		{"wrong-body", "body", "body", false},
+		{"wrong-draft", "isDraft", false, false},
+		{"wrong-label", "labels", []map[string]string{{"name": "other"}}, false},
+		{"duplicate", "", nil, false},
+		{"empty", "", nil, false},
+		{"malformed", "", nil, false},
+		{"null", "", nil, false},
+	} {
+		t.Run(tc.name, func(t *testing.T) {
+			result := candidate
+			if tc.field != "" {
+				result = make(map[string]any, len(candidate))
+				for k, v := range candidate {
+					result[k] = v
+				}
+				result[tc.field] = tc.value
+			}
+			matches := []map[string]any{result}
+			switch tc.name {
+			case "duplicate":
+				matches = append(matches, result)
+			case "empty":
+				matches = matches[:0]
+			case "null":
+				matches = nil
+			}
+			reply, err := json.Marshal(matches)
+			if err != nil {
+				t.Fatal(err)
+			}
+			if tc.name == "malformed" {
+				reply = []byte("{")
+			}
+			if err := os.WriteFile(gitHub+".reply", reply, 0o600); err != nil {
+				t.Fatal(err)
+			}
+			approved := intent
+			approved.Draft = tc.name != "ready" && tc.name != "missing-ready"
+			got, found, err := p.ViewPR(boundedTestContext(t), dir, repo, branch, &approved)
+			if found != tc.want || (err != nil) != (!tc.want && tc.name != "empty") {
+				t.Fatalf("PR identity %s: found=%v err=%v", tc.name, found, err)
+			}
+			if found && (got.ID != "PR_fixture" || got.State != result["state"] || got.Number != 7 || got.Draft != result["isDraft"]) {
+				t.Fatalf("PR identity %s: unexpected verified result %+v", tc.name, got)
+			}
+			log, err := os.ReadFile(gitHub + ".args")
+			const want = "pr\nlist\n-R\nfixture/repo\n--head\nworld/ep1\n--state\nall\n--limit\n2\n--json\n" +
+				"url,number,isDraft,state,id,headRepository,headRepositoryOwner,headRefName,headRefOid,baseRefName,title,body,labels\n"
+			if err != nil || string(log) != want {
+				t.Fatalf("PR query argv: %q %v", log, err)
+			}
+		})
+	}
+}
--- a/cmd/ailang-worldd/episode_finish_m2_test.go
+++ b/cmd/ailang-worldd/episode_finish_m2_test.go
@@ -75,10 +75,10 @@
 	return f.event("label-create")
 }
 
-func (f *fakeFinishDispatch) ViewPR(_ context.Context, _, repo, _ string) (daemon.FinishPR, bool, error) {
+func (f *fakeFinishDispatch) ViewPR(_ context.Context, _, repo, _ string, _ *finishPRIntent) (finishPRObservation, bool, error) {
 	f.repo = repo
 	err := f.event("pr-view")
-	return daemon.FinishPR{URL: "https://github.com/fixture/repo/pull/1", Number: 1, Draft: true}, f.existing, err
+	return finishPRObservation{FinishPR: daemon.FinishPR{URL: "https://github.com/fixture/repo/pull/1", Number: 1, Draft: true}}, f.existing, err
 }
 
 func (f *fakeFinishDispatch) CreatePR(_ context.Context, _, _, base, _, title, body string, draft bool) (daemon.FinishPR, error) {
@@ -116,7 +116,7 @@
 					b[0] ^= 1
 					os.WriteFile(path, b, 0o600)
 				case "HEAD":
-					f.gitOutput("-C", f.wt, "commit", "--allow-empty", "-qm", "changed after approval")
+					f.gitOutput("-C", f.wt, "-c", "user.name=Fixture", "-c", "user.email=fixture@invalid", "commit", "--allow-empty", "-qm", "changed after approval")
 				case "remote":
 					f.gitOutput("-C", f.wt, "remote", "set-url", "origin", "https://github.com/other/repo")
 				}
@@ -326,7 +326,7 @@
 printf '%s\n' "$@" >> "$FINISH_ARGV"
 case "$1 $2" in
   "label list") printf 'true\n' ;;
-  "pr view") printf '{"url":"https://github.com/fixture/repo/pull/1","number":1,"isDraft":true,"state":"OPEN"}\n' ;;
+  "pr view") printf '[{"url":"https://github.com/fixture/repo/pull/1","number":1,"isDraft":true,"state":"OPEN"}]\n' ;;
   "pr create") printf 'https://github.com/fixture/repo/pull/1\n' ;;
   "label create") exit 0 ;;
   *) exit 21 ;;
@@ -345,7 +345,7 @@
 	if err := p.CreateLabel(boundedTestContext(t), f.wt, "fixture/repo"); err != nil {
 		t.Fatal(err)
 	}
-	if _, found, err := p.ViewPR(boundedTestContext(t), f.wt, "fixture/repo", "custom-branch"); err != nil || !found {
+	if _, found, err := p.ViewPR(boundedTestContext(t), f.wt, "fixture/repo", "custom-branch", nil); err != nil || !found {
 		t.Fatalf("view %v %v", found, err)
 	}
 	body := filepath.Join(f.sessions, "body.md")
@@ -358,7 +358,8 @@
 	if strings.Count(text, "-R\nfixture/repo\n") != 4 {
 		t.Fatal(text)
 	}
-	for _, want := range []string{"--base\ndev\n--head\ncustom-branch\n--title\nFixture title\n--body-file\n" + body,
+	for _, want := range []string{"pr\nview\ncustom-branch\n-R\nfixture/repo\n--json\nurl,number,isDraft,state,id,headRepository,headRepositoryOwner,headRefName,headRefOid,baseRefName,title,body,labels\n--jq\n[.]\n",
+		"--base\ndev\n--head\ncustom-branch\n--title\nFixture title\n--body-file\n" + body,
 		"--label\nailang-world\n--draft\n", "--color\ne73c17\n--description\n" + finishLabelDescription} {
 		if !strings.Contains(text, want) {
 			t.Fatal(text)
--- a/cmd/ailang-worldd/episode_finish_m3_test.go
+++ b/cmd/ailang-worldd/episode_finish_m3_test.go
@@ -76,9 +76,9 @@
 	return s.event("label-create", func() { s.label = true })
 }
 
-func (s *statefulFinishDispatch) ViewPR(context.Context, string, string, string) (daemon.FinishPR, bool, error) {
+func (s *statefulFinishDispatch) ViewPR(context.Context, string, string, string, *finishPRIntent) (finishPRObservation, bool, error) {
 	err := s.event("pr-view", func() {})
-	return m3PR(), s.pr, err
+	return finishPRObservation{FinishPR: m3PR()}, s.pr, err
 }
 
 func (s *statefulFinishDispatch) CreatePR(context.Context, string, string, string, string, string, string, bool) (daemon.FinishPR, error) {
@@ -398,7 +398,7 @@
 		f, _ := m3Fixture(t)
 		f.write("ep0.txt", "previous episode\n")
 		f.gitOutput("-C", f.wt, "add", "ep0.txt")
-		f.gitOutput("-C", f.wt, "commit", "-qm", "ep0\n\nWorld-Provenance: store=fixture episode=ep0 entries=1-2")
+		f.gitOutput("-C", f.wt, "-c", "user.name=Fixture", "-c", "user.email=fixture@invalid", "commit", "-qm", "ep0\n\nWorld-Provenance: store=fixture episode=ep0 entries=1-2")
 		previous := strings.TrimSpace(f.gitOutput("-C", f.wt, "rev-parse", "HEAD"))
 		f.rep.Start.BranchExisted = true
 		m3Run(t, f, "y\n", 0)
--- a/cmd/ailang-worldd/operator_finish_auth.go
+++ b/cmd/ailang-worldd/operator_finish_auth.go
@@ -12,7 +12,6 @@
 	"syscall"
 	"time"
 
-	"github.com/sunholo-data/ailang-world/host/checkrun"
 	"github.com/sunholo-data/ailang-world/host/worktree"
 )
 
@@ -83,10 +82,10 @@
 // observation the V3 scope needs (CreateLabel: !hasLabel), read from the same
 // pinned label lookup: an exact "ailang-world" name in gh's JSON list.
 func (a operatorFinishAuth) prepare(ctx context.Context) (bool, error) {
-	env := []string{"HOME=" + a.Home, "PATH=" + a.Path, "GH_PROMPT_DISABLED=1", "GIT_TERMINAL_PROMPT=0"}
+	dispatch := a.dispatch()
 	gh := func(args ...string) (string, bool) {
-		r, err := checkrun.RunIsolated(ctx, append([]string{a.GH}, args...), a.Home, 10*time.Second, env)
-		return strings.TrimSpace(r.Stdout), err == nil && r.ExitCode == 0
+		out, err := dispatch.ghRun(ctx, a.Home, args...)
+		return out, err == nil
 	}
 	if _, ok := gh("auth", "status", "--hostname", "github.com"); !ok {
 		return false, operatorGitHubAuth(3)
@@ -142,6 +141,11 @@
 	return append(args, "-c", "core.sshCommand=/usr/bin/ssh -F /dev/null -o BatchMode=yes -o StrictHostKeyChecking=yes"), env, nil
 }
 
+func (a operatorFinishAuth) dispatch() *productionFinishDispatch {
+	return &productionFinishDispatch{gh: a.GH, timeout: 10 * time.Second,
+		env: []string{"HOME=" + a.Home, "PATH=" + a.Path, "GH_PROMPT_DISABLED=1", "GIT_TERMINAL_PROMPT=0"}}
+}
+
 func prepareOperatorFinish(ctx context.Context, c runnerConfig, remote string) (bool, error) {
 	a, err := planOperatorFinishAuth(c, remote)
 	if err != nil {
--- a/host/checkrun/checkrun.go
+++ b/host/checkrun/checkrun.go
@@ -61,15 +61,19 @@
 }
 
 type head struct {
-	mu  sync.Mutex
-	buf bytes.Buffer
+	mu        sync.Mutex
+	buf       bytes.Buffer
+	limit     int
+	truncated bool
 }
 
 func (h *head) Write(p []byte) (int, error) {
 	h.mu.Lock()
 	defer h.mu.Unlock()
 	n := len(p)
-	if room := HeadBytes - h.buf.Len(); room > 0 {
+	room := h.limit - h.buf.Len()
+	h.truncated = h.truncated || n > room
+	if room > 0 {
 		h.buf.Write(p[:min(room, n)])
 	}
 	return n, nil
@@ -89,15 +93,29 @@
 
 // RunEnv overlays the pinned profile on the scrubbed inherited environment.
 func RunEnv(ctx context.Context, argv []string, dir string, timeout time.Duration, env map[string]string, pathPrefix []string) (Result, error) {
-	return run(ctx, argv, dir, timeout, checkEnv(os.Environ(), env, pathPrefix))
+	return run(ctx, argv, dir, timeout, checkEnv(os.Environ(), env, pathPrefix), 0)
 }
 
 // RunIsolated uses only the approved child environment.
 func RunIsolated(ctx context.Context, argv []string, dir string, timeout time.Duration, env []string) (Result, error) {
-	return run(ctx, argv, dir, timeout, checkEnv(env, nil, nil))
+	return run(ctx, argv, dir, timeout, checkEnv(env, nil, nil), 0)
 }
 
-func run(ctx context.Context, argv []string, dir string, timeout time.Duration, env []string) (Result, error) {
+// RunOutput captures a complete bounded stdout document. A nil environment
+// uses the scrubbed terminal environment, as Run does. A non-nil environment
+// uses only the supplied values, as RunIsolated does. Stderr stays diagnostic.
+func RunOutput(ctx context.Context, argv []string, dir string, timeout time.Duration, env []string, limit int) (Result, error) {
+	const maxOutputBytes = 1 << 20
+	if limit <= 0 || limit > maxOutputBytes {
+		return Result{ExitCode: -1}, fmt.Errorf("checkrun: complete stdout limit is out of range")
+	}
+	if env == nil {
+		env = os.Environ()
+	}
+	return run(ctx, argv, dir, timeout, checkEnv(env, nil, nil), limit)
+}
+
+func run(ctx context.Context, argv []string, dir string, timeout time.Duration, env []string, outputLimit int) (Result, error) {
 	r := Result{ExitCode: -1}
 	if len(argv) == 0 || timeout <= 0 {
 		return r, fmt.Errorf("checkrun: argv and a positive wall cap are required")
@@ -110,7 +128,10 @@
 	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
 	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
 	cmd.WaitDelay = 100 * time.Millisecond
-	var out, errout head
+	out, errout := head{limit: HeadBytes}, head{limit: HeadBytes}
+	if outputLimit != 0 {
+		out.limit = outputLimit
+	}
 	cmd.Stdout, cmd.Stderr = &out, &errout
 	release, err := procbound.Admit()
 	if err != nil {
@@ -137,6 +158,9 @@
 	if runCtx.Err() != nil {
 		return r, runCtx.Err()
 	}
+	if outputLimit != 0 && out.truncated {
+		return r, fmt.Errorf("checkrun: complete stdout limit exceeded")
+	}
 	var exit *exec.ExitError
 	if errors.As(err, &exit) && (killErr == nil || procbound.NothingToKill(killErr, func() bool { return procbound.GroupEmpty(cmd.Process.Pid) })) {
 		return r, nil
--- a/host/checkrun/checkrun_test.go
+++ b/host/checkrun/checkrun_test.go
@@ -35,3 +35,24 @@
 		t.Fatal("empty argv accepted")
 	}
 }
+
+func TestCheckrunCompleteOutput(t *testing.T) {
+	ctx, cancel := context.WithCancel(context.Background())
+	defer cancel()
+	dir := t.TempDir()
+	payload := strings.Repeat("body\n", 1000)
+	argv := []string{"/bin/sh", "-c", `printf '%s' "$1"; printf '%s' "$1" >&2`, "fixture", payload}
+	r, err := RunOutput(ctx, argv, dir, 5*time.Second, []string{"PATH=/usr/bin:/bin"}, len(payload))
+	if err != nil || r.ExitCode != 0 || r.Stdout != payload || r.Stderr != payload[:HeadBytes] {
+		t.Fatalf("complete stdout and bounded diagnostic: stdout=%d stderr=%d err=%v", len(r.Stdout), len(r.Stderr), err)
+	}
+	r, err = RunOutput(ctx, argv, dir, 5*time.Second, nil, len(payload)-1)
+	if err == nil || !strings.Contains(err.Error(), "complete stdout limit exceeded") || len(r.Stdout) != len(payload)-1 {
+		t.Fatalf("truncated complete stdout was accepted: %d bytes, %v", len(r.Stdout), err)
+	}
+	for _, limit := range []int{0, 1<<20 + 1} {
+		if _, err := RunOutput(ctx, argv, dir, 5*time.Second, nil, limit); err == nil {
+			t.Fatalf("invalid output limit %d was accepted", limit)
+		}
+	}
+}
````


### M3 — Dispatch and reconcile label and PR after the push


````diff M3
--- a/cmd/ailang-worldd/operator_finish_push.go
+++ b/cmd/ailang-worldd/operator_finish_push.go
@@ -32,7 +32,11 @@
 	if !errors.Is(err, store.ErrOperatorMissing) {
 		return err
 	}
-	return e.pushFinish(ctx, c, h, src)
+	err = e.pushFinish(ctx, c, h, src)
+	if !errors.Is(err, store.ErrOperatorMissing) {
+		return err
+	}
+	return e.finishRemote(ctx, c, h, src)
 }
 
 // pushFinish runs the reserved push of one awaiting action, or returns store.ErrOperatorMissing.
@@ -88,14 +92,10 @@
 		return errOperatorFinishPreDispatch
 	}
 	branch := start.Branch
-	read, err := g.git(ctx, nil, env, append(config, "ls-remote", "--heads", "--", m.Remote.URL, "refs/heads/"+branch)...)
+	before, err := readFinishRemoteRef(ctx, g, config, env, m.Remote.URL, branch)
 	if err != nil {
 		return errors.Join(errOperatorFinishPushUncertain, err)
 	}
-	before, err := finishRemoteRef(read, branch)
-	if err != nil {
-		return errors.Join(errOperatorFinishPushUncertain, err)
-	}
 	key := j.PushKey
 	if j.PushKey.Version == store.OperatorFinishPushDispatched {
 		// A dispatch began and its outcome was lost: the exact ref is the only evidence.
@@ -130,6 +130,15 @@
 	return e.observeFinishPush(c, h, key, m.Remote.URL, branch, card.SHA, before)
 }
 
+// readFinishRemoteRef reads one exact ref under the runner's pinned Git boundary.
+func readFinishRemoteRef(ctx context.Context, g operatorFinishGit, config, env []string, remote, branch string) (string, error) {
+	read, err := g.git(ctx, nil, env, append(config, "ls-remote", "--heads", "--", remote, "refs/heads/"+branch)...)
+	if err != nil {
+		return "", err
+	}
+	return finishRemoteRef(read, branch)
+}
+
 // observeFinishPush records the push receipt on the dispatched step (version 2 to observed).
 func (e serviceEnv) observeFinishPush(c runnerConfig, h store.OperatorHeartbeat, key store.OperatorStepKey,
 	remote, branch, sha, before string) error {
--- a/cmd/ailang-worldd/operator_finish_push_test.go
+++ b/cmd/ailang-worldd/operator_finish_push_test.go
@@ -253,7 +253,7 @@
 		if now := p.state(t); now[0] == before[0] || now[1] != before[1] || now[2] != before[2] || now[5] != before[5] {
 			t.Fatal("the push changed the world, the local ref or the effect trace, or recorded nothing")
 		}
-		line := "local commit " + j.Commit.SHA + " pushed to refs/heads/" + branch + "; PR confirmation " + card.Request + " verified; the runner does not open the pull request yet"
+		line := "local commit " + j.Commit.SHA + " pushed to refs/heads/" + branch + "; PR confirmation " + card.Request + " verified; pull request pending"
 		if got := reason(); got != "L"+line[1:] {
 			t.Fatalf("action status after the push: %q", got)
 		}
@@ -269,8 +269,11 @@
 		}
 		// A second turn never dispatches again.
 		rows, log, remote := p.cardRows(t), pushes(), refs()
+		defer at(card.ExpiresAt)()
 		if err := turn(); !errors.Is(err, store.ErrOperatorMissing) || p.cardRows(t) != rows || pushes() != log || refs() != remote {
 			t.Fatalf("a second push turn: %v", fmt.Sprint(err))
 		}
 	})
+	defer fresh()()
+	p.remoteFinish(t, awaiting, card, turn, pushes, refs, reason)
 }
--- a/cmd/ailang-worldd/operator_finish_readback.go
+++ b/cmd/ailang-worldd/operator_finish_readback.go
@@ -35,24 +35,13 @@
 func (e serviceEnv) readBackFinishCard(ctx context.Context, c runnerConfig, h store.OperatorHeartbeat, src operatorStartSource,
 	ro *store.Credentials, row store.OperatorActionRow, m store.OperatorFinishReview, cas store.OperatorCAS, card store.OperatorFinishCard) error {
 	r, err := approval.DecodeVerb(card.Bytes)
-	digest, digestErr := hex.DecodeString(card.Digest)
-	challenge, challengeErr := hex.DecodeString(card.Challenge)
-	if err != nil || digestErr != nil || challengeErr != nil || len(digest) != 32 || len(challenge) != 32 {
+	if err != nil {
 		return errOperatorFinishUncertain
 	}
-	own := verbOwn{id: card.Request, ep: row.Episode, digest: [32]byte(digest), challenge: [32]byte(challenge), expires: card.ExpiresAt}
-	v3, refusal, err := pollVerbRequest(runnerDB(c.Credentials), own, src.clock())
-	switch {
-	case err != nil:
-		return errors.Join(errOperatorFinishApproval, err)
-	case refusal != "":
-		return fmt.Errorf("%w: %s", errOperatorFinishApproval, refusal)
-	case v3.Outcome != store.VerbOutcomeApproved:
-		return fmt.Errorf("%w: request %s is not approved", errOperatorFinishApproval, card.Request)
+	v3, err := verifiedFinishCard(ctx, c, src, row, card, r)
+	if err != nil {
+		return err
 	}
-	if refusal := readBackFinishDecision(worldReader{ctx: ctx, c: finishClient(c.Address)}, v3.DecisionRef, v3.ApprovedBy, r.Scope); refusal != "" {
-		return fmt.Errorf("%w: %s", errOperatorFinishApproval, refusal)
-	}
 	lock, err := store.OpenOperatorEpisodeLock(c.Credentials, row.Episode)
 	if errors.Is(err, syscall.EWOULDBLOCK) {
 		return operatorFinishBusy(row.ID)
@@ -78,6 +67,31 @@
 	return nil
 }
 
+// verifiedFinishCard verifies only the exact frozen card's consumed approval.
+func verifiedFinishCard(ctx context.Context, c runnerConfig, src operatorStartSource, row store.OperatorActionRow,
+	card store.OperatorFinishCard, r approval.VerbRequest) (store.VerbRequestRow, error) {
+	var v3 store.VerbRequestRow
+	digest, digestErr := hex.DecodeString(card.Digest)
+	challenge, challengeErr := hex.DecodeString(card.Challenge)
+	if digestErr != nil || challengeErr != nil || len(digest) != 32 || len(challenge) != 32 {
+		return v3, errOperatorFinishUncertain
+	}
+	own := verbOwn{id: card.Request, ep: row.Episode, digest: [32]byte(digest), challenge: [32]byte(challenge), expires: card.ExpiresAt}
+	v3, refusal, err := pollVerbRequest(runnerDB(c.Credentials), own, src.clock())
+	switch {
+	case err != nil:
+		return v3, errors.Join(errOperatorFinishApproval, err)
+	case refusal != "":
+		return v3, fmt.Errorf("%w: %s", errOperatorFinishApproval, refusal)
+	case v3.Outcome != store.VerbOutcomeApproved:
+		return v3, fmt.Errorf("%w: request %s is not approved", errOperatorFinishApproval, card.Request)
+	}
+	if refusal := readBackFinishDecision(worldReader{ctx: ctx, c: finishClient(c.Address)}, v3.DecisionRef, v3.ApprovedBy, r.Scope); refusal != "" {
+		return v3, fmt.Errorf("%w: %s", errOperatorFinishApproval, refusal)
+	}
+	return v3, nil
+}
+
 // finishPreDispatchFence is F6, immediately before the push reservation and under the episode
 // lock: the episode's worktree of the start's repository (one branch per worktree, so it is the
 // approved one), its remote is the approved one, HEAD is on the approved branch at the
--- a/cmd/ailang-worldd/operator_finish_remote.go
+++ b/cmd/ailang-worldd/operator_finish_remote.go
@@ -0,0 +1,218 @@
+package main
+
+import (
+	"context"
+	"encoding/json"
+	"errors"
+	"os"
+	"path/filepath"
+	"syscall"
+	"time"
+
+	"github.com/sunholo-data/ailang-world/host/approval"
+	"github.com/sunholo-data/ailang-world/host/broker"
+	"github.com/sunholo-data/ailang-world/host/store"
+)
+
+var errOperatorFinishPRUncertain = errors.New("the pull request outcome is unproven; the runner only checks GitHub after dispatch")
+var errOperatorFinishLabelUncertain = errors.New("the approved label is missing or its creation is unproven")
+
+// finishRemote consumes only the verified read-back and observed push. The
+// episode lock covers all reconciliation, admission and GitHub writes.
+func (e serviceEnv) finishRemote(ctx context.Context, c runnerConfig, h store.OperatorHeartbeat, src operatorStartSource) error {
+	ro, err := store.OpenCredentialsReadOnly(runnerDB(c.Credentials))
+	if err != nil {
+		return err
+	}
+	defer ro.Close()
+	row, err := ro.NextOperatorFinishRemote(ctx, src.clock())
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
+
+	_, m, _, err := finishManifestForRow(c, row)
+	if err != nil {
+		return err
+	}
+	cas := operatorPreparationCAS(row)
+	card, err := ro.OperatorFinishCard(ctx, cas)
+	if err != nil {
+		return err
+	}
+	r, err := approval.DecodeVerb(card.Bytes)
+	if err != nil {
+		return errOperatorFinishApproval
+	}
+	scope, err := broker.ParseFinishApprovalScope(r.Scope)
+	if err != nil {
+		return errOperatorFinishApproval
+	}
+	auth, err := planOperatorFinishAuth(c, m.Remote.URL)
+	if err != nil {
+		return err
+	}
+	j, err := ro.ReadOperatorFinishJournal(ctx, cas)
+	if err != nil || j.PushPhase != "observed" || j.PushKey.Version != 3 || j.PushKey.Owner != row.Owner ||
+		j.Pushed.SHA != card.SHA || j.Commit.SHA != card.SHA || scope.SHA != card.SHA ||
+		j.Pushed.Ref != "refs/heads/"+scope.Head || j.Pushed.Remote != scope.Remote || scope.Remote != m.Remote.URL ||
+		scope.Repository != auth.Repo || scope.Base != m.Base.Branch ||
+		scope.TitleSHA256 != finishSHA([]byte(r.Title)) || scope.BodySHA256 != finishSHA([]byte(r.Body)) {
+		return errOperatorFinishApproval
+	}
+	wt := filepath.Join(src.workspace, row.Episode)
+	seam := auth.dispatch()
+	intent := finishPRIntent{Base: scope.Base, SHA: scope.SHA, TitleSHA: scope.TitleSHA256, BodySHA: scope.BodySHA256, Draft: scope.Draft}
+	key := store.OperatorStepKey{Action: cas, Owner: row.Owner, Kind: "pull-request", Identity: j.Push, Version: 1}
+	write := func(fn func(context.Context, *store.Credentials) error) error {
+		return runnerWrite(c.Credentials, func(db *store.Credentials) error {
+			writeCtx, cancel := e.operatorContext(time.Second)
+			defer cancel()
+			if err := liveRunner(writeCtx, db, h); err != nil {
+				return err
+			}
+			return fn(writeCtx, db)
+		})
+	}
+	advance := func(key store.OperatorStepKey) error {
+		return write(func(ctx context.Context, db *store.Credentials) error {
+			return db.AdvanceOperatorFinishRemote(ctx, key, card, j.Pushed, src.clock(), scope.ExpiresAt)
+		})
+	}
+	observe := func(key store.OperatorStepKey, receipt []byte) error {
+		return write(func(ctx context.Context, db *store.Credentials) error {
+			return db.ObserveOperatorStep(ctx, key, receipt)
+		})
+	}
+	step := func(key store.OperatorStepKey) (store.OperatorStepReceipt, error) {
+		s, err := ro.OperatorStep(ctx, key)
+		if errors.Is(err, store.ErrOperatorMissing) {
+			return s, nil
+		}
+		if err == nil && s.Owner != key.Owner {
+			err = store.ErrOperatorConflict
+		}
+		return s, err
+	}
+	prStep, err := step(key)
+	if err != nil {
+		return err
+	}
+	pr, found, err := seam.ViewPR(ctx, auth.Home, auth.Repo, scope.Head, &intent)
+	if err != nil {
+		return errOperatorFinishPRUncertain
+	}
+	if prStep.Version == 2 {
+		if !found {
+			return errOperatorFinishPRUncertain
+		}
+		key.Version = 2
+		return observe(key, finishPRReceipt(pr))
+	}
+
+	labelKey := key
+	labelKey.Kind = "label"
+	label, err := step(labelKey)
+	if err != nil {
+		return err
+	}
+	if label.Version == 2 && label.Phase == "reserved" {
+		hasLabel, err := seam.Prepare(ctx, auth.Home, auth.Repo)
+		if err != nil || !hasLabel {
+			return errOperatorFinishLabelUncertain
+		}
+		labelKey.Version = 2
+		return observe(labelKey, []byte(`"ailang-world"`))
+	}
+	if found {
+		if prStep.Version == 0 {
+			if err := advance(key); err != nil {
+				return err
+			}
+		}
+		return observe(key, finishPRReceipt(pr))
+	}
+
+	hasLabel, err := seam.Prepare(ctx, auth.Home, auth.Repo)
+	if err != nil {
+		return errOperatorFinishLabelUncertain
+	}
+	if !hasLabel && (!scope.CreateLabel || label.Phase == "observed") {
+		return errOperatorFinishLabelUncertain
+	}
+	if err := finishPreDispatchFence(ctx, c, src, ro, row, m, card, r); err != nil {
+		return err
+	}
+	v3, err := verifiedFinishCard(ctx, c, src, row, card, r)
+	if err != nil || j.Push != card.Request+"@"+v3.DecisionRef {
+		return errOperatorFinishApproval
+	}
+	config, env, err := auth.remoteBoundary(ctx)
+	if err != nil {
+		return err
+	}
+	start, err := ro.EpisodeStart(ctx, row.Episode)
+	if err != nil || start == nil || start.Remote != m.Remote || start.Branch != scope.Head {
+		return errOperatorFinishPreDispatch
+	}
+	g, err := openOperatorFinishGit(auth, wt, start.Repo, nil)
+	if err != nil {
+		return errOperatorFinishPreDispatch
+	}
+	head, err := readFinishRemoteRef(ctx, g, config, env, scope.Remote, scope.Head)
+	if err != nil || head != scope.SHA {
+		return errOperatorFinishPreDispatch
+	}
+	if !hasLabel {
+		if label.Version == 0 {
+			if err := advance(labelKey); err != nil {
+				return err
+			}
+		}
+		labelKey.Version = 2
+		if err := advance(labelKey); err != nil {
+			return err
+		}
+		if err := seam.CreateLabel(ctx, auth.Home, auth.Repo); err != nil {
+			return errOperatorFinishLabelUncertain
+		}
+		return nil
+	}
+
+	// Keep the approved body out of argv and outside the episode worktree.
+	// A private, uniquely named file keeps this independent of terminal finish.
+	body, err := os.CreateTemp(auth.Home, ".runner-pr-body-*")
+	if err != nil {
+		return err
+	}
+	defer os.Remove(body.Name())
+	_, err = body.WriteString(r.Body)
+	if err = errors.Join(err, body.Close()); err != nil {
+		return err
+	}
+	if prStep.Version == 0 {
+		if err := advance(key); err != nil {
+			return err
+		}
+	}
+	key.Version = 2
+	if err := advance(key); err != nil {
+		return err
+	}
+	if _, err := seam.CreatePR(ctx, wt, auth.Repo, scope.Base, scope.Head, r.Title, body.Name(), scope.Draft); err != nil {
+		return errOperatorFinishPRUncertain
+	}
+	return nil
+}
+
+func finishPRReceipt(pr finishPRObservation) []byte {
+	raw, _ := json.Marshal(store.OperatorFinishPR{ID: pr.ID, URL: pr.URL, State: pr.State, Number: pr.Number, Draft: pr.Draft})
+	return raw
+}
--- a/cmd/ailang-worldd/operator_finish_remote_test.go
+++ b/cmd/ailang-worldd/operator_finish_remote_test.go
@@ -0,0 +1,279 @@
+package main
+
+import (
+	"encoding/json"
+	"errors"
+	"net/http"
+	"os"
+	"path/filepath"
+	"strings"
+	"testing"
+
+	"github.com/sunholo-data/ailang-world/host/approval"
+	"github.com/sunholo-data/ailang-world/host/broker"
+	"github.com/sunholo-data/ailang-world/host/store"
+)
+
+// Continue the signed real-mux route with a pushed commit. The fake GitHub
+// persists the effect independently of what the subprocess reports.
+func (p finishRechecks) remoteFinish(t *testing.T, row store.OperatorActionRow, card store.OperatorFinishCard,
+	turn func() error, pushes, refs, reason func() string) {
+	t.Helper()
+	f := p.f
+	r, err := approval.DecodeVerb(card.Bytes)
+	if err != nil {
+		t.Fatal(err)
+	}
+	scope, err := broker.ParseFinishApprovalScope(r.Scope)
+	if err != nil {
+		t.Fatal(err)
+	}
+	const url = "https://github.com/fixture/approved/pull/19"
+	dir := filepath.Join(f.home, "github-fixture")
+	pr := map[string]any{"url": url, "number": 19, "isDraft": scope.Draft, "state": "OPEN", "id": "PR_fixture",
+		"headRepository": map[string]string{"name": "approved"}, "headRepositoryOwner": map[string]string{"login": "fixture"},
+		"headRefName": scope.Head, "headRefOid": scope.SHA, "baseRefName": scope.Base,
+		"title": r.Title, "body": r.Body, "labels": []map[string]string{{"name": "ailang-world"}}}
+	if err := os.Mkdir(dir, 0700); err != nil {
+		t.Fatal(err)
+	}
+	save := func(name, data string) { seedStartFixtureFile(t, filepath.Join(dir, name), []byte(data)) }
+	writePR := func(name string) {
+		wire, err := json.Marshal([]any{pr})
+		if err != nil {
+			t.Fatal(err)
+		}
+		save(name, string(wire))
+	}
+	writePR("exact")
+	pr["headRefOid"] = p.start.Base.SHA
+	writePR("mismatch")
+	pr["headRefOid"] = scope.SHA
+	save("body", r.Body)
+	// Preserve the current terminal's CreatePR argv/stdout and ViewPR wire
+	// fields (episode_finish_dispatch.go). This child sees only fixture env.
+	script := `d=` + shellQuote(dir) + `
+[ "$GH_PROMPT_DISABLED:$GIT_TERMINAL_PROMPT" = 1:0 ] || exit 97
+[ -z "${GH_TOKEN+x}${GH_CONFIG_DIR+x}" ] || exit 98
+case " $* " in *' -R fixture/approved '*) ;; *) exit 99;; esac
+case "$1 $2" in
+  "pr list")
+    printf 'pr list\n' >> "$d/reads"
+    if [ -f "$d/visible" ]; then /bin/cat "$d/visible"; else printf '[]\n'; fi ;;
+  "label list")
+    printf 'label list\n' >> "$d/reads"
+    if [ -f "$d/label" ] && [ ! -f "$d/hide-label" ]; then printf 'true\n'; else printf 'false\n'; fi ;;
+  "label create")
+    printf 'label create\n' >> "$d/writes"
+    : > "$d/label"
+    exit 2 ;;
+  "pr create")
+    printf '%s\n' "$@" > "$d/pr-argv"
+    printf 'pr create\n' >> "$d/writes"
+    draft=false
+    while [ "$#" -gt 0 ]; do
+      case "$1" in
+        --body-file) /usr/bin/cmp -s "$2" "$d/body" || exit 95 ;;
+        --draft) draft=true ;;
+      esac
+      shift
+    done
+    printf '%s\n' "$draft" > "$d/draft"
+    /bin/cp "$d/exact" "$d/visible"
+    if [ -e "$d/create-output" ]; then /bin/cat "$d/create-output"; else exit 2; fi ;;
+  *) exit 96 ;;
+esac
+`
+	t.Setenv("GH_TOKEN", "fixture-only")
+	t.Setenv("GH_CONFIG_DIR", filepath.Join(dir, "ambient"))
+	writeFinishTestTool(t, &f.c, f.c.ToolDirs[0], "gh", script)
+	config, err := json.Marshal(f.c)
+	if err != nil {
+		t.Fatal(err)
+	}
+	paths := f.env.runnerPaths()
+	if err := f.env.atomic(paths.Record, config, 0600); err != nil {
+		t.Fatal(err)
+	}
+	if err := f.env.atomic(paths.Plist, []byte(runnerPlist(paths, f.c, config)), 0600); err != nil {
+		t.Fatal(err)
+	}
+	ctx := activationTestContext(t)
+	cas := operatorPreparationCAS(row)
+	j, err := f.db.ReadOperatorFinishJournal(ctx, cas)
+	if err != nil {
+		t.Fatal(err)
+	}
+	log := func(name string) string {
+		data, err := os.ReadFile(filepath.Join(dir, name))
+		if err != nil && !errors.Is(err, os.ErrNotExist) {
+			t.Fatal(err)
+		}
+		return string(data)
+	}
+	deleteFile := func(name string) {
+		t.Helper()
+		if err := os.Remove(filepath.Join(dir, name)); err != nil {
+			t.Fatal(err)
+		}
+	}
+	snapshot := func() [6]string {
+		state := p.state(t)
+		return [6]string{strings.Join(state[:], "|"), p.cardRows(t), pushes(), refs(), log("writes"), reason()}
+	}
+	refuse := func(name string, want error, reads string, run func() error) {
+		t.Helper()
+		t.Run("pr/"+name, func(t *testing.T) {
+			before, readBefore := snapshot(), log("reads")
+			err := run()
+			if !errors.Is(err, want) || want != store.ErrOperatorMissing && finishRefusal(err) != want.Error() ||
+				snapshot() != before || strings.TrimPrefix(log("reads"), readBefore) != reads {
+				t.Fatalf("PR refusal %s: %v, want %v with unchanged state and reads %q", name, err, want, reads)
+			}
+		})
+	}
+	status := func(suffix, href string) {
+		t.Helper()
+		line := "local commit " + card.SHA + " pushed to refs/heads/" + scope.Head + "; PR confirmation " + card.Request + " verified; " + suffix
+		id := "/surface/operator-actions/" + row.ID
+		var got struct{ PRHref string }
+		page := p.request(http.MethodGet, id, nil, nil)
+		p.request(http.MethodGet, id+"/status.json", nil, &got)
+		docs := string(readStartFixtureFile(t, "../../docs/QUICKSTART.md"))
+		fixture := "uncertain"
+		if href != "" {
+			fixture = "observed"
+		}
+		_, example, found := strings.Cut(docs, "<!-- operator-finish-pr-"+fixture+"-fixture -->\n```text\n")
+		example, _, closed := strings.Cut(example, "\n```")
+		printed := strings.NewReplacer("COMMIT-SHA", card.SHA, "BRANCH", scope.Head, "REQUEST-ID", card.Request, "PR-URL", url).Replace(example)
+		var out, errOut syncBuffer
+		if rc := runServiceRunner([]string{"finish-status", row.ID}, &out, &errOut, f.env); rc != exitOK ||
+			!found || !closed || printed != line || !strings.Contains(out.String(), "\n"+printed+"\n") || errOut.String() != "" ||
+			reason() != "L"+printed[1:] || got.PRHref != href || strings.Contains(page, `id="operator-pr"`) != (href != "") ||
+			href != "" && !strings.Contains(page, `href="`+href+`"`) {
+			t.Fatalf("PR status: rc %d, %s %s, reason %q, href %q (QUICKSTART %q)", rc, &out, &errOut, reason(), got.PRHref, example)
+		}
+	}
+	journalStep := func(kind, phase string, version int64) {
+		t.Helper()
+		key := store.OperatorStepKey{Action: cas, Owner: row.Owner, Kind: kind, Identity: j.Push}
+		s, err := f.db.OperatorStep(ctx, key)
+		if err != nil || s.Phase != phase || s.Version != version {
+			t.Fatalf("%s step: %+v %v", kind, s, err)
+		}
+	}
+	clear := func(kind string) {
+		p.exec(t, "DELETE FROM operator_action_steps WHERE action_id=? AND kind=?", row.ID, kind)
+	}
+	p.exec(t, "UPDATE operator_action_steps SET version=2 WHERE kind='push'")
+	refuse("unobserved-push", store.ErrOperatorMissing, "", func() error {
+		return f.env.finishRemote(ctx, f.c, f.h, f.src)
+	})
+	p.exec(t, "UPDATE operator_action_steps SET version=3 WHERE kind='push'")
+	save("visible", log("mismatch"))
+	refuse("mismatch", errOperatorFinishPRUncertain, "pr list\n", turn)
+	deleteFile("visible")
+	repo := f.f.r.f
+	ref := "refs/heads/" + scope.Head
+	presetGit(t, repo, "--git-dir="+p.bare, "update-ref", ref, p.start.Base.SHA)
+	refuse("moved-ref", errOperatorFinishPreDispatch, "pr list\nlabel list\n", turn)
+	presetGit(t, repo, "--git-dir="+p.bare, "update-ref", ref, scope.SHA)
+	p.exec(t, "UPDATE approvers SET revoked_at=? WHERE name='finish-operator-fixture'", f.now)
+	refuse("revoked-key", errOperatorFinishApproval, "pr list\nlabel list\n", turn)
+	p.exec(t, "UPDATE approvers SET revoked_at=NULL WHERE name='finish-operator-fixture'")
+
+	// A denied label scope is constructed with the canonical encoder from the
+	// already confirmed card. The refusal must precede any attempt to write.
+	alternate, alternateScope := r, scope
+	alternateScope.CreateLabel = false
+	alternate.Scope = broker.FormatFinishApprovalScope(alternateScope)
+	noLabel := card
+	noLabel.Bytes, err = approval.CanonicalVerb(alternate)
+	if err != nil {
+		t.Fatal(err)
+	}
+	freeze := func(c store.OperatorFinishCard) {
+		raw, err := json.Marshal(c)
+		if err != nil {
+			t.Fatal(err)
+		}
+		p.exec(t, "UPDATE operator_action_steps SET receipt=? WHERE kind='v3-card'", raw)
+	}
+	freeze(noLabel)
+	refuse("label-out-of-scope", errOperatorFinishLabelUncertain, "pr list\nlabel list\n", turn)
+	freeze(card)
+
+	t.Run("pr/label-lost-reply", func(t *testing.T) {
+		if err := turn(); !errors.Is(err, errOperatorFinishLabelUncertain) || log("writes") != "label create\n" {
+			t.Fatalf("lost label reply dispatched once: %v %q", err, log("writes"))
+		}
+		journalStep("label", "reserved", 2)
+		save("hide-label", "")
+		refuse("label-unproven", errOperatorFinishLabelUncertain, "pr list\nlabel list\n", turn)
+		deleteFile("hide-label")
+		if err := turn(); err != nil || log("writes") != "label create\n" {
+			t.Fatalf("label was not reconciled read-only: %v %q", err, log("writes"))
+		}
+		journalStep("label", "observed", 3)
+		save("hide-label", "")
+		refuse("label-removed", errOperatorFinishLabelUncertain, "pr list\nlabel list\n", turn)
+		deleteFile("hide-label")
+	})
+	t.Run("pr/existing", func(t *testing.T) {
+		writes, remote, push := log("writes"), refs(), pushes()
+		save("visible", log("exact"))
+		if err := turn(); err != nil || log("writes") != writes || refs() != remote || pushes() != push {
+			t.Fatalf("an exact existing PR required a new write: %v", err)
+		}
+		journalStep("pull-request", "observed", 2)
+		status("pull request "+url+"; finish record and cleanup pending", url)
+		clear("pull-request")
+		deleteFile("visible")
+	})
+	t.Run("pr/foreign-create-url", func(t *testing.T) {
+		writes := log("writes")
+		save("create-output", "https://github.com/other/repo/pull/19\n")
+		if err := turn(); !errors.Is(err, errOperatorFinishPRUncertain) || log("writes") != writes+"pr create\n" {
+			t.Fatalf("foreign create URL must stay unproven: %v", err)
+		}
+		journalStep("pull-request", "reserved", 2)
+		status("pull request dispatched; outcome unproven, checking GitHub without another create", "")
+		clear("pull-request")
+		deleteFile("create-output")
+		deleteFile("visible")
+		deleteFile("writes")
+		save("writes", writes)
+	})
+	t.Run("pr/lost-reply", func(t *testing.T) {
+		writes, remote, push := log("writes")+"pr create\n", refs(), pushes()
+		if err := turn(); !errors.Is(err, errOperatorFinishPRUncertain) || log("writes") != writes ||
+			log("draft") != map[bool]string{true: "true\n", false: "false\n"}[scope.Draft] {
+			t.Fatalf("lost PR reply: %v writes=%q draft=%q", err, log("writes"), log("draft"))
+		}
+		for _, want := range []string{"--base\n" + scope.Base + "\n", "--head\n" + scope.Head + "\n", "--title\n" + r.Title + "\n", "--label\nailang-world\n"} {
+			if !strings.Contains(log("pr-argv"), want) {
+				t.Fatalf("PR create argv missed %q: %q", want, log("pr-argv"))
+			}
+		}
+		journalStep("pull-request", "reserved", 2)
+		status("pull request dispatched; outcome unproven, checking GitHub without another create", "")
+		deleteFile("visible")
+		save("visible", log("mismatch"))
+		refuse("lost-mismatch", errOperatorFinishPRUncertain, "pr list\n", turn)
+		deleteFile("visible")
+		saved := f.now
+		f.now = card.ExpiresAt
+		defer func() { f.now = saved }()
+		refuse("lost-empty-after-expiry", errOperatorFinishPRUncertain, "pr list\n", turn)
+		save("visible", log("exact"))
+		reads := log("reads")
+		if err := turn(); err != nil || log("reads") != reads+"pr list\n" || log("writes") != writes ||
+			refs() != remote || pushes() != push {
+			t.Fatalf("PR was not reconciled read-only after expiry: %v", err)
+		}
+		journalStep("pull-request", "observed", 3)
+		status("pull request "+url+"; finish record and cleanup pending", url)
+		refuse("once", store.ErrOperatorMissing, "", turn)
+	})
+}
--- a/cmd/ailang-worldd/operator_finish_runner.go
+++ b/cmd/ailang-worldd/operator_finish_runner.go
@@ -393,7 +393,11 @@
 	if j.Commit.State == store.OperatorLocalCommitDone && expired {
 		fmt.Fprintln(out, "local commit", j.Commit.SHA, "retained; PR confirmation", row.V3ID, "expired before the push was admitted; the commit stays local and unpushed, and the World app does not offer a fresh finish review for a committed worktree yet")
 	} else if j.Commit.State == store.OperatorLocalCommitDone && row.State == "awaiting-pr-confirmation" && j.PushPhase == "observed" {
-		fmt.Fprintln(out, "local commit", j.Commit.SHA, "pushed to", j.Pushed.Ref+"; PR confirmation", row.V3ID, "verified; the runner does not open the pull request yet")
+		href := ""
+		if repo, err := finishRepository(j.Pushed.Remote); err == nil {
+			href = j.PR.Href(repo)
+		}
+		fmt.Fprintln(out, j.RemoteStatus(row.V3ID, href))
 	} else if j.Commit.State == store.OperatorLocalCommitDone && row.State == "awaiting-pr-confirmation" && j.Push != "" {
 		fmt.Fprintln(out, "local commit", j.Commit.SHA, "retained; PR confirmation", row.V3ID, "verified; the push is admitted until the card expires")
 	} else if j.Commit.State == store.OperatorLocalCommitDone && row.State == "awaiting-pr-confirmation" {
--- a/cmd/ailang-worldd/operator_runner.go
+++ b/cmd/ailang-worldd/operator_runner.go
@@ -185,7 +185,7 @@
 }
 
 func finishRefusal(err error) string {
-	for _, class := range []error{errOperatorFinishRemoteMoved, errOperatorFinishPushUncertain, errOperatorFinishPreDispatch, errOperatorFinishApproval, errOperatorFinishReview, errOperatorFinishEligibility, errOperatorFinishTerminal,
+	for _, class := range []error{errOperatorFinishPRUncertain, errOperatorFinishLabelUncertain, errOperatorFinishRemoteMoved, errOperatorFinishPushUncertain, errOperatorFinishPreDispatch, errOperatorFinishApproval, errOperatorFinishReview, errOperatorFinishEligibility, errOperatorFinishTerminal,
 		errOperatorFinishFence, errOperatorFinishCheck, errOperatorFinishUncertain, errOperatorCommitFailed} {
 		if errors.Is(err, class) {
 			return class.Error()
--- a/docs/QUICKSTART.md
+++ b/docs/QUICKSTART.md
@@ -2253,17 +2253,35 @@
 
 <!-- operator-finish-pushed-fixture -->
 ```text
-local commit COMMIT-SHA pushed to refs/heads/BRANCH; PR confirmation REQUEST-ID verified; the runner does not open the pull request yet
+local commit COMMIT-SHA pushed to refs/heads/BRANCH; PR confirmation REQUEST-ID verified; pull request pending
+```
+
+After the push receipt, the runner looks for the approved pull request. If it
+needs the `ailang-world` label, it creates the label only when the approved card
+allows it and GitHub still reports it missing. The runner opens the pull request
+in the draft or ready mode shown on the card. After an interrupted or lost reply
+the action card and `finish-status` show:
+
+<!-- operator-finish-pr-uncertain-fixture -->
+```text
+local commit COMMIT-SHA pushed to refs/heads/BRANCH; PR confirmation REQUEST-ID verified; pull request dispatched; outcome unproven, checking GitHub without another create
 ```
 
+When GitHub returns one exact match, reload the action card to open the verified
+pull request. The runner retains the result for the finish record and cleanup.
+
+<!-- operator-finish-pr-observed-fixture -->
+```text
+local commit COMMIT-SHA pushed to refs/heads/BRANCH; PR confirmation REQUEST-ID verified; pull request PR-URL; finish record and cleanup pending
+```
+
 If the branch already exists on the remote at another commit, the runner prints
 `the approved branch already exists on the remote at another commit; the local
 commit is retained and nothing was pushed`. If a push was dispatched and its
 outcome was lost, the next turn only reads the remote branch: the approved
 commit there is recorded as the push; anything else prints `the push was
 dispatched and its outcome is not proven; the local commit is retained and the
-runner never pushes it again`. The runner does not label or open the pull
-request yet, so the commit is kept either way. If the confirmation does not verify,
+runner never pushes it again`. If the confirmation does not verify,
 the runner prints `the PR confirmation does not verify; the local commit is
 retained` on each turn. If the worktree, remote, title or body changed after the
 review, it prints `finish inputs changed after the PR confirmation (F6); the
--- a/host/daemon/surface_operator_read.go
+++ b/host/daemon/surface_operator_read.go
@@ -32,6 +32,7 @@
 	StatusHref   string `json:"statusHref,omitempty"`
 	ReportHref   string `json:"reportHref,omitempty"`
 	ConfirmHref  string `json:"confirmHref,omitempty"`
+	PRHref       string `json:"prHref,omitempty"`
 	Reason       string `json:"reason,omitempty"`
 	Now          int64  `json:"now"`
 	CreatedAt    int64  `json:"createdAt"`
@@ -83,6 +84,7 @@
 {{if .Status.StatusHref}}<p><a href="{{.Status.StatusHref}}">Action status (JSON)</a></p>{{end}}
 <p><a id="operator-confirm" {{if .Status.ConfirmHref}}href="{{.Status.ConfirmHref}}"{{else}}hidden{{end}}>Confirm the pull request with your key</a></p>
 <p><a id="operator-report" {{if .Status.ReportHref}}href="{{.Status.ReportHref}}"{{else}}hidden{{end}}>Episode report</a></p>
+{{if .Status.PRHref}}<p><a id="operator-pr" href="{{.Status.PRHref}}">Open pull request</a></p>{{end}}
 <p><a id="operator-back" href="/surface">Back to World</a></p>
 </body></html>`))
 
@@ -160,7 +162,9 @@
 				status.Reason = "Local commit " + j.Commit.SHA + " retained; PR confirmation " + row.V3ID + " verified; the push is admitted until the card expires"
 			}
 			if row.State == "awaiting-pr-confirmation" && j.PushPhase == "observed" {
-				status.Reason = "Local commit " + j.Commit.SHA + " pushed to " + j.Pushed.Ref + "; PR confirmation " + row.V3ID + " verified; the runner does not open the pull request yet"
+				status.PRHref = j.PR.Href(githubOriginSlug(j.Pushed.Remote))
+				line := j.RemoteStatus(row.V3ID, status.PRHref)
+				status.Reason = "L" + line[1:]
 			}
 			if expired {
 				status.Reason = "Local commit " + j.Commit.SHA + " retained; PR confirmation " + row.V3ID + " expired before the push was admitted; the commit stays local and unpushed, and the World app does not offer a fresh finish review for a committed worktree yet"
--- a/host/store/operator_finish.go
+++ b/host/store/operator_finish.go
@@ -34,6 +34,8 @@
 	PushKey     OperatorStepKey
 	PushPhase   string               // S11: reserved (version 1 admitted, 2 dispatched) or observed
 	Pushed      OperatorFinishPushed // S11: the observed push receipt
+	PR          OperatorFinishPR
+	PRPending   bool
 }
 
 // ReadOperatorFinishJournal projects only typed check and commit receipts.
@@ -45,7 +47,7 @@
 	}
 	rows, err := c.db.QueryContext(ctx, `SELECT s.kind,s.identity,s.phase,s.version,s.owner,s.receipt
 		FROM operator_action_steps s JOIN operator_actions a ON a.id=s.action_id
-		WHERE a.id=? AND a.generation=? AND a.digest=? AND a.kind='finish' AND s.kind IN ('checks','commit','push')
+		WHERE a.id=? AND a.generation=? AND a.digest=? AND a.kind='finish' AND s.kind IN ('checks','commit','push','pull-request')
 		ORDER BY s.rowid`, action.ID, action.Generation, action.Digest[:])
 	if err != nil {
 		return out, err
@@ -77,6 +79,14 @@
 				return OperatorFinishJournal{}, ErrOperatorConflict
 			}
 			out.Push, out.PushKey, out.PushPhase = key.Identity, key, phase
+		case key.Kind == "pull-request":
+			if key.Identity != out.Push || key.Owner != out.PushKey.Owner || out.PushPhase != "observed" {
+				return OperatorFinishJournal{}, ErrOperatorConflict
+			}
+			if phase == "observed" && (json.Unmarshal(raw, &out.PR) != nil || out.PR.ID == "" || out.PR.Number <= 0) {
+				return OperatorFinishJournal{}, ErrOperatorConflict
+			}
+			out.PRPending = phase == "reserved" && key.Version == 2
 		case phase == "reserved":
 			out.OpenCheck = true
 		default:
--- a/host/store/operator_finish_remote.go
+++ b/host/store/operator_finish_remote.go
@@ -0,0 +1,98 @@
+package store
+
+import (
+	"context"
+	"encoding/json"
+	"fmt"
+	"strconv"
+	"strings"
+)
+
+// OperatorFinishPR is the exact observed GitHub identity. The step's identity
+// carries the linked card request and verified approval decision.
+type OperatorFinishPR struct {
+	ID, URL, State string
+	Number         int
+	Draft          bool
+}
+
+// NextOperatorFinishRemote selects work with an observed push. Give fresh work
+// priority over read-only recovery so an uncertain reply cannot block it.
+func (c *Credentials) NextOperatorFinishRemote(ctx context.Context, now int64) (OperatorActionRow, error) {
+	if err := c.operatorAccess(ctx); err != nil {
+		return OperatorActionRow{}, err
+	}
+	return scanOperatorAction(c.db.QueryRowContext(ctx, `SELECT `+operatorColumns+` FROM operator_actions a
+		WHERE kind='finish' AND state='awaiting-pr-confirmation'
+		AND EXISTS (SELECT 1 FROM operator_action_steps p WHERE p.action_id=a.id AND p.kind='push'
+			AND p.owner=a.owner AND p.phase='observed' AND p.version=3)
+		AND NOT EXISTS (SELECT 1 FROM operator_action_steps r WHERE r.action_id=a.id AND r.kind='pull-request'
+			AND r.owner=a.owner AND r.phase='observed')
+		AND (EXISTS (SELECT 1 FROM operator_action_steps s WHERE s.action_id=a.id AND s.kind='v3-card'
+			AND s.owner=a.owner AND s.identity=a.v3_id AND json_extract(s.receipt,'$.expiresAt')>?)
+			OR EXISTS (SELECT 1 FROM operator_action_steps d WHERE d.action_id=a.id AND d.owner=a.owner
+				AND d.kind IN ('label','pull-request') AND d.phase='reserved' AND d.version=2))
+		ORDER BY EXISTS (SELECT 1 FROM operator_action_steps d WHERE d.action_id=a.id
+			AND d.kind IN ('label','pull-request') AND d.phase='reserved' AND d.version=2),
+			created_at,id LIMIT 1`, now))
+}
+
+// AdvanceOperatorFinishRemote reserves version 1 or records version 2
+// immediately before the write. Both arms require the exact card and observed
+// push, live key deadline, action CAS and the recorded owner.
+func (c *Credentials) AdvanceOperatorFinishRemote(ctx context.Context, key OperatorStepKey,
+	card OperatorFinishCard, pushed OperatorFinishPushed, now, deadline int64) error {
+	if err := c.operatorAccess(ctx); err != nil {
+		return err
+	}
+	if (key.Kind != "label" && key.Kind != "pull-request") || key.Version < 1 || key.Version > 2 ||
+		now < card.CreatedAt || now >= min(card.ExpiresAt, deadline) {
+		return ErrOperatorInput
+	}
+	cardBytes, err := json.Marshal(card)
+	if err != nil {
+		return err
+	}
+	pushBytes, err := json.Marshal(pushed)
+	if err != nil {
+		return err
+	}
+	res, err := c.db.ExecContext(ctx, `INSERT INTO operator_action_steps(kind,identity,action_id,phase,version,owner,created_at)
+		SELECT ?,p.identity,a.id,'reserved',1,a.owner,? FROM operator_actions a
+		JOIN operator_action_steps p ON p.action_id=a.id AND p.kind='push' AND p.owner=a.owner
+			AND p.phase='observed' AND p.version=3 AND p.identity=? AND p.receipt=?
+		JOIN operator_action_steps s ON s.action_id=a.id AND s.kind='v3-card'
+			AND s.owner=a.owner AND s.identity=a.v3_id AND s.receipt=?
+		WHERE a.id=? AND a.digest=? AND a.generation=? AND a.owner=? AND a.kind='finish'
+			AND a.state='awaiting-pr-confirmation'
+			AND (?=1 OR EXISTS (SELECT 1 FROM operator_action_steps d WHERE d.action_id=a.id
+				AND d.kind=? AND d.identity=p.identity))
+		ON CONFLICT(kind,identity) DO UPDATE SET version=2, created_at=excluded.created_at
+		WHERE ?=2 AND action_id=excluded.action_id AND owner=excluded.owner AND phase='reserved' AND version=1`,
+		key.Kind, now, key.Identity, pushBytes, cardBytes, key.Action.ID, key.Action.Digest[:], key.Action.Generation,
+		key.Owner, key.Version, key.Kind, key.Version)
+	return operatorChangedOne(res, err)
+}
+
+// Href returns only the canonical GitHub pull-request URL for the pinned repository.
+func (p OperatorFinishPR) Href(repo string) string {
+	want := "https://github.com/" + repo + "/pull/" + strconv.Itoa(p.Number)
+	if repo == "" || p.Number <= 0 || !strings.EqualFold(p.URL, want) {
+		return ""
+	}
+	return p.URL
+}
+
+// RemoteStatus projects the durable result shared by the CLI and action card.
+// The caller supplies the pinned repository's validated PR URL if observed.
+func (j OperatorFinishJournal) RemoteStatus(request, href string) string {
+	line := fmt.Sprintf("local commit %s pushed to %s; PR confirmation %s verified; ", j.Commit.SHA, j.Pushed.Ref, request)
+	switch {
+	case href != "":
+		return line + "pull request " + href + "; finish record and cleanup pending"
+	case j.PRPending:
+		return line + "pull request dispatched; outcome unproven, checking GitHub without another create"
+	default:
+		return line + "pull request pending"
+	}
+}
--- a/host/store/operator_finish_remote_test.go
+++ b/host/store/operator_finish_remote_test.go
@@ -0,0 +1,121 @@
+package store
+
+import (
+	"encoding/json"
+	"errors"
+	"testing"
+)
+
+func TestOperatorFinishRemoteSteps(t *testing.T) {
+	ctx := testCtx(t)
+	for _, tc := range []struct {
+		name, sql string
+		prepare   func(*OperatorStepKey, *OperatorFinishCard, *OperatorFinishPushed, *int64, *int64)
+		want      error
+	}{
+		{name: "normal"},
+		{name: "push-not-observed", sql: "UPDATE operator_action_steps SET phase='reserved', version=2, receipt=NULL WHERE kind='push'", want: ErrOperatorConflict},
+		{name: "wrong-push-version", sql: "UPDATE operator_action_steps SET version=2 WHERE kind='push'", want: ErrOperatorConflict},
+		{name: "push-owner", sql: "UPDATE operator_action_steps SET owner='other' WHERE kind='push'", want: ErrOperatorConflict},
+		{name: "card-owner", sql: "UPDATE operator_action_steps SET owner='other' WHERE kind='v3-card'", want: ErrOperatorConflict},
+		{name: "expired", prepare: func(_ *OperatorStepKey, c *OperatorFinishCard, _ *OperatorFinishPushed, now, _ *int64) {
+			*now = c.ExpiresAt
+		}, want: ErrOperatorInput},
+		{name: "scope-expired", prepare: func(_ *OperatorStepKey, _ *OperatorFinishCard, _ *OperatorFinishPushed, now, deadline *int64) {
+			*deadline = *now
+		}, want: ErrOperatorInput},
+		{name: "before-creation", prepare: func(_ *OperatorStepKey, c *OperatorFinishCard, _ *OperatorFinishPushed, now, _ *int64) {
+			*now = c.CreatedAt - 1
+		}, want: ErrOperatorInput},
+		{name: "kind", prepare: func(k *OperatorStepKey, _ *OperatorFinishCard, _ *OperatorFinishPushed, _, _ *int64) {
+			k.Kind = "record"
+		}, want: ErrOperatorInput},
+		{name: "before-reserve", prepare: func(k *OperatorStepKey, _ *OperatorFinishCard, _ *OperatorFinishPushed, _, _ *int64) {
+			k.Version = 2
+		}, want: ErrOperatorConflict},
+		{name: "generation", prepare: func(k *OperatorStepKey, _ *OperatorFinishCard, _ *OperatorFinishPushed, _, _ *int64) {
+			k.Action.Generation--
+		}, want: ErrOperatorConflict},
+		{name: "receipt", prepare: func(_ *OperatorStepKey, _ *OperatorFinishCard, p *OperatorFinishPushed, _, _ *int64) {
+			p.Remote += "/other"
+		}, want: ErrOperatorConflict},
+		{name: "card", prepare: func(_ *OperatorStepKey, c *OperatorFinishCard, _ *OperatorFinishPushed, _, _ *int64) {
+			c.ExpiresAt++
+		}, want: ErrOperatorConflict},
+	} {
+		t.Run(tc.name, func(t *testing.T) {
+			c, cas, card := cardFixture(t)
+			if err := c.LinkOperatorFinishCard(ctx, cas, "runner", card, card.CreatedAt); err != nil {
+				t.Fatal(err)
+			}
+			cas.Generation++
+			const approver = "ssh:mark-ssh"
+			vrPut(t, c, card.Row("w1"), card.CreatedAt)
+			if err := c.ConsumeVerbRequest(ctx, card.Request, card.Digest, kdUse, approver, []byte("sig"), vrDecision, card.CreatedAt+10); err != nil {
+				t.Fatal(err)
+			}
+			now, deadline := card.CreatedAt+20, card.ExpiresAt+10
+			if err := c.ReserveOperatorFinishPush(ctx, cas, "runner", card, approver, vrDecision, now); err != nil {
+				t.Fatal(err)
+			}
+			cas.Generation++
+			key := OperatorStepKey{Action: cas, Owner: "runner", Kind: "push", Identity: card.Request + "@" + vrDecision, Version: 2}
+			if err := c.BeginOperatorFinishPush(ctx, cas, key.Owner, card, key.Identity, now); err != nil {
+				t.Fatal(err)
+			}
+			pushed := OperatorFinishPushed{State: OperatorFinishPushDone, Remote: "https://github.com/fixture/repo.git", Ref: "refs/heads/ep1", SHA: card.SHA}
+			raw, _ := json.Marshal(pushed)
+			if err := c.ObserveOperatorStep(ctx, key, raw); err != nil {
+				t.Fatal(err)
+			}
+			key.Kind, key.Version = "pull-request", 1
+			if tc.sql != "" {
+				operatorExec(t, c, tc.sql)
+			}
+			if tc.prepare != nil {
+				tc.prepare(&key, &card, &pushed, &now, &deadline)
+			}
+			before := cardState(t, c)
+			got := c.AdvanceOperatorFinishRemote(ctx, key, card, pushed, now, deadline)
+			if !errors.Is(got, tc.want) || tc.want != nil && cardState(t, c) != before {
+				t.Fatalf("remote reservation: %v, want %v", got, tc.want)
+			}
+			if tc.want != nil {
+				return
+			}
+			if row, err := c.NextOperatorFinishRemote(ctx, now); err != nil || row.ID != cas.ID {
+				t.Fatalf("fresh observed push not selected: %q %v", row.ID, err)
+			}
+			if _, err := c.NextOperatorFinishRemote(ctx, card.ExpiresAt); !errors.Is(err, ErrOperatorMissing) {
+				t.Fatalf("expired undispatched PR selected: %v", err)
+			}
+			key.Version = 2
+			if err := c.AdvanceOperatorFinishRemote(ctx, key, card, pushed, now+1, deadline); err != nil {
+				t.Fatal(err)
+			}
+			var dispatchedAt int64
+			if err := c.db.QueryRowContext(ctx, "SELECT created_at FROM operator_action_steps WHERE kind='pull-request'").Scan(&dispatchedAt); err != nil || dispatchedAt != now+1 {
+				t.Fatalf("dispatch time: %d %v", dispatchedAt, err)
+			}
+			before = cardState(t, c)
+			if err := c.AdvanceOperatorFinishRemote(ctx, key, card, pushed, now, deadline); !errors.Is(err, ErrOperatorConflict) || cardState(t, c) != before {
+				t.Fatalf("re-dispatch: %v", err)
+			}
+			if row, err := c.NextOperatorFinishRemote(ctx, card.ExpiresAt); err != nil || row.ID != cas.ID {
+				t.Fatalf("dispatched PR was not selected for reconciliation: %q %v", row.ID, err)
+			}
+			pr := OperatorFinishPR{ID: "PR_fixture", State: "MERGED", Number: 8, URL: "https://github.com/fixture/repo/pull/8"}
+			raw, _ = json.Marshal(pr)
+			if err := c.ObserveOperatorStep(ctx, key, raw); err != nil {
+				t.Fatal(err)
+			}
+			j, err := c.ReadOperatorFinishJournal(ctx, cas)
+			if err != nil || j.PRPending || j.PR != pr || j.PR.Href("other/repo") != "" || j.PR.Href("fixture/repo") != pr.URL {
+				t.Fatalf("observed PR identity or link: %+v %v", j, err)
+			}
+			if _, err := c.NextOperatorFinishRemote(ctx, now); !errors.Is(err, ErrOperatorMissing) {
+				t.Fatalf("completed PR selected again: %v", err)
+			}
+		})
+	}
+}
````
