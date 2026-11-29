# w-world-address-bar-verbs-v4 — S10 sprint plan

## 0. Scope and outcome

Row 243, iteration 452. Design r1 with its r2 quorum verdict (PROCEED 3/3) stays in force and is not reopened. D-WORLD-122 reads RESOLVED A (attended, PR #725); this sprint uses fake presets only, so it does not act on it. All stores come from the real migrations under `t.TempDir()`, signatures from the repo's test signers, V3 bytes from `approval.CanonicalVerb`, HTTP through the daemon's real mux, and the browser leg through the existing live-Chrome virtual-authenticator harness.

**Outcome B.** S10 lands **M1 + M2** (592 changed lines), and the remainder is **S10b** (§8). The selected milestones do not reach the 1,400-line cap. The cut is set by evidence, not by lines.

- The design's S10 row has three parts. Part one is the linked-card authority fence and the durable frozen-card record. Part two is the runner's issuance of the real canonical V3 request and its restart windows. Part three is the read-back, own-bytes proof, pre-dispatch F6 fence and the Chrome V3 second gesture.
- Parts two and three depend on four facts measured at this base that the design does not settle (§1.5). The runner's auth probe discards the label lookup the V3 scope needs. Two different canonical finish argv orderings exist. The runner selector never revisits a committed action. The runner has no exposed check-result-to-body adapter.
- Landing issuance without its restart recovery would cut a recovery gate. The directive and design §8 forbid that cut. This planner could not compile and fully mutate that work together with its gates in this run.
- S10 therefore lands the parts that stand on their own and have full gates:
  - **M1** (test-only, 73 lines): closes the five carried judge findings x10, x4 and C-09/C-10/C-10b, and pins C-01/C-02 in Chrome.
  - **M2** (519 lines): the durable hand-off record (`LinkOperatorFinishCard`, `OperatorFinishCard` read-back). It also adds the linked-card gate in both places that consume a V3 confirmation: the daemon's read before any world decision (C8b) and the store's consume transaction.
- The gate goes in first, ahead of the effect it fences. M2's gate is live on every V3 confirmation from the moment it lands. Standalone V3 cards keep their behaviour because no runner links them. The record primitive has no production caller in S10. The S10b runner issuance is its first caller.

S10 stops before every remote write and before issuance. There is no new production caller of `worktree.Push`, dispatch Push, CreateLabel, ViewPR, CreatePR, the finish record, detach or revoke. **The V3 `PutVerbRequest` caller count stays at 1.** S10 does not activate the runner seam. S10b adds exactly that one caller (§1.4).

## 1. Measurements

### 1.1 Base and provenance

- Base `3f75717b33c1330d744ff830320d79e962476897` on `sprint/world-iter452-row243-v4s10`.
- `git diff --stat abedb3b9 3f75717b -- cmd host docs app` is **empty** (re-measured). The S9d merge `abedb3b9` is an ancestor. The six commits since then are records, the row-276 design documents and ledger rows, all under `design_docs`.
- Every stage is a `git archive 3f75717b` export under `$S/st-M1` and `$S/st-M2`, with cumulative changes.
- Iteration 451's scratch was read only. `bounded.py` and `failset.py` were copied byte-for-byte. The other tools were rewritten for this sprint's files, and the S10 tools are in §6.

### 1.2 Size and cut

| Milestone | Cumulative added | Cumulative deleted | Cumulative changed | Increment |
|---|---:|---:|---:|---:|
| M1 carried pins (test-only) | 73 | 0 | 73 | 73 |
| M2 frozen card + linked-card gate | 591 | 1 | 592 | 519 |
| S10b (not compiled, §8) | — | — | — | design estimate ≈ 820 raw |

- Measure: `git diff -M --numstat 3f75717b33c1330d744ff830320d79e962476897 HEAD -- cmd host docs app`.
- Expected after the M1 commit: `operator_browser_chrome_test.go` 39/0 and `operator_finish_route_test.go` 34/0, **73** total.
- Expected after the M2 commit: M1 plus `surface_confirm.go` 9/1, `surface_operator_card_test.go` 125/0, `operator_finish_card.go` 138/0, `operator_finish_card_test.go` 241/0 and `verb_requests.go` 5/0, **592** total. No renames.
- Production changes are 152 added lines and 1 deleted (`operator_finish_card.go` 138, `surface_confirm.go` 9/1, `verb_requests.go` 5), 153 changed in all. The other 439 changed lines are tests.
- Unfiltered sum with the two plan files committed as new files: **3480** (592 product +     2538 plan +      350 JSON lines, all additions).

### 1.3 Baseline, race budgets and timings

- **Primary base.** The pristine TEXT fail sets are in `$STATE/base`. The controller's `baseline.done` must end `ALL_DONE for 3f75717b…`. That file was complete (`ALL_DONE for 3f75717b33c1330d744ff830320d79e962476897`; base fail sets: cmd-plain 11, daemon-plain 3, daemon-race 3, every other leg 0) when the plan was finished. Its cmd-plain set is the 11 row-271 e2e tests, and its store-plain set is empty.
- **cmd race base.** The pristine baseline records cmd plain only. `outside.sh whole` therefore records its own skip-11 cmd race on `$S/base-tree` (`base-cmd-race`) before it compares.
- **Paired `-race` readings.** These come from `accept.sh … outside-race`. Each reading runs the base tree, then the stage. The verdict uses the minimum added total. Per-test lines are in each log's `legs.txt`.

- M1, `$S/accept.M1.outside-race.tR5tO8`:
  - `RACE_READING cmd/ailang-worldd reading=1 added=0.03s base_load=[5.37 5.79 5.66] stage_load=[5.61 5.82 5.67]`
  - `RACE_READING cmd/ailang-worldd reading=2 added=0.30s base_load=[7.74 6.28 5.84] stage_load=[8.34 6.48 5.92]`
  - `RACE_READING cmd/ailang-worldd reading=3 added=1.96s base_load=[8.14 6.50 5.93] stage_load=[8.39 6.64 5.99]`
  - `RACE_BUDGET cmd/ailang-worldd added_min=0.03s cap=15s readings=0.03,0.30,1.96`
- M2, `$S/accept.M2.outside-race.MC9sOp`:
  - `RACE_READING cmd/ailang-worldd reading=1 added=0.00s base_load=[9.00 6.85 6.08] stage_load=[9.69 7.10 6.18]`
  - `RACE_READING cmd/ailang-worldd reading=2 added=0.91s base_load=[9.84 7.28 6.26] stage_load=[9.47 7.32 6.29]`
  - `RACE_READING cmd/ailang-worldd reading=3 added=0.30s base_load=[16.37 8.91 6.88] stage_load=[17.45 9.54 7.14]`
  - `RACE_BUDGET cmd/ailang-worldd added_min=0.00s cap=15s readings=0.00,0.91,0.30`
  - `RACE_READING host/daemon reading=1 added=1.53s base_load=[15.79 9.56 7.19] stage_load=[19.17 10.46 7.53]`
  - `RACE_READING host/daemon reading=2 added=1.48s base_load=[16.83 10.36 7.54] stage_load=[15.47 10.28 7.55]`
  - `RACE_READING host/daemon reading=3 added=2.16s base_load=[15.52 10.37 7.60] stage_load=[13.89 10.20 7.57]`
  - `RACE_BUDGET host/daemon added_min=1.48s cap=12s readings=1.53,1.48,2.16`

- **New or changed tests with measured `-race` seconds.**
  - `cmd/ailang-worldd`: `TestOperatorFinishRouteWorker` (changed) 9.75–12.86 s on the stage against 9.45–11.52 s on base. That is **+0.03 s** at M1 and **+0.00 s** at M2 (minimum). This is the only cmd test whose race time changes.
  - `host/daemon`: `TestOperatorFinishLinkedCard` (new) 1.42–1.78 s. The existing confirm stem tests move by 0.01–0.14 s, for **+1.48 s** total.
  - `host/store`: the new store tests' race leg passed in 8 s.
- **Totals.** cmd **+0.03 s** (cap 15 s) and daemon **+1.48 s** (cap 12 s). A second independent set of three readings inside `outside.sh M1 focused` gave cmd 0.41/1.40/1.36 s, minimum **+0.41 s** (§4 receipts). The `outside.sh M2 focused` set is printed in §4 as well.
- **Chrome walkthrough.** `TestOperatorStartWalkthroughInChrome` takes 4.94 s at M1. That is about 2 s above S9d's 3.15 s, from its two 1 s observation windows. CI skips it because CI has no `WORLD_CHROME`.

### 1.4 Production callers

| Census (non-test Go, call sites, `func` lines excluded) | Base | M1 | M2 |
|---|---:|---:|---:|
| `RequestOperatorAction`, `JudgeOperatorAction`, store `ConfirmOperatorAction` | 1 each | 1 each | 1 each |
| `ClaimOperatorAction` | 2 | 2 | 2 |
| `runEpisodeFinishWithPrep`, private local Git commit, attended Git commit | 1 each | 1 each | 1 each |
| `worktree.Push`, dispatch Push, CreateLabel, ViewPR, CreatePR | 1 each | 1 each | 1 each |
| V3 `PutVerbRequest` / `ConsumeVerbRequest` | 1 / 1 | 1 / 1 | 1 / 1 |
| NEW `LinkOperatorFinishCard` / `OperatorFinishCard` (record, read-back) | 0 / 0 | 0 / 0 | **0 / 0** (no production caller; S10b activates) |
| NEW `OperatorCardLive` (daemon C8b) / `operatorCardLive` (guard) | 0 / 0 | 0 / 0 | **1 / 2** (C8b; `OperatorCardLive` and `ConsumeVerbRequest`) |
| Production test-hook lines added (package func vars, func-typed fields) | — | 0 | 0 |
| Subprocess and context-root sites (`exec.Command*`, `RunIsolated`, `context.Background/TODO/WithoutCancel`) | inventory | identical | identical |

- `callers.sh` re-measured every base number and printed `CALLER_CENSUS_CONTROL injected=1`. In that positive control, one injected `ClaimOperatorAction` line in a scratch tree moves the count by exactly one.
- The hook check diffs production files base→stage. Its control line `+var testSeam = func() {}` counts 1.
- S10 adds no `.ail` file, subprocess site, context root, schema change or migration. Schema 10 already has the `awaiting-pr-confirmation` state, the unique `v3_id` column and the `v3-card` step kind (`host/store/operator_schema.sql:13,19,28,50`). It needs no new column.
- The pinned `./scripts/verify_ail.sh` (AILANG v0.41.0 by exact bytes) passed on the M2 stage in 39 s.

### 1.5 Design premises measured at this base

1. **Label lookup.** Design §4.3 step 3 asks the runner to issue "the real canonical `VerbRequest` from actual commit/body". Its scope includes `CreateLabel: !hasLabel` (`cmd/ailang-worldd/episode_finish.go:422-430`). The runner's own readiness probe runs the same `gh label list` but discards its output and returns only an error (`cmd/ailang-worldd/operator_finish_auth.go:81-91`). S10b must return the label observation from that pinned probe and update the route fixture's fake `gh`. It must not add a second lookup site.
2. **Two canonical finish argv orderings.** `approval.OperatorArgv` gives `… --preset P --confirm-on-surface` (`host/approval/operator_action.go:95-110`). The V3 CLI's `canonicalFinishArgv` gives `fs.Visit` lexical order `… --confirm-on-surface --preset P` (`cmd/ailang-worldd/episode_finish_surface.go:51-69`). "The existing helper" therefore names two different byte strings. S10b must pick one and pin it with a test. The CLI form keeps V3 cards for the same command byte-identical.
3. **The runner never revisits a committed action.** `NextOperatorFinish` excludes every action with an observed `commit` step (`host/store/operator_finish.go:84-92`). After `local-commit-done` the runner therefore never sees the action again. Issuance and its restart windows need a new bounded selector. The selector covers owned finish actions with an observed local commit and no card, and awaiting actions whose V3 row is absent.
4. **Body rendering.** The PR body comes from `renderReportMarkdown(rep, db, reportAdditions{Checks []finishCheckResult…})` (`cmd/ailang-worldd/episode_markdown.go:41-59`). The runner journal holds `store.OperatorFinishCheck{Name, Result, Ref, Entry}` (`host/store/operator_finish.go:11-16`). The mapping is total, because the runner refuses unsandboxed checks before claim. It still needs one adapter with a parity test against the terminal path.
5. **C-02 on the served page.** `showOperatorReview` always rebuilds the panel from the same stored draft before `operatorRequestControl` reads it (`host/surfacepage/app/app.js:3541-3542`). On the served page, judge-447's C-02 edit is therefore unobservable. M1 kills it in Chrome at the exported-function level, where the draft and the panel differ.
6. **Unlinked V3 rows are standalone.** A V3 row no runner froze is a standalone card. Design §4.3 step 3 says "Standalone V3 cards have no linked action check". M2 identifies linkage by the permanent `v3-card` step, not by `operator_actions.v3_id`. A once-linked card therefore stays linked even if the action's `v3_id` later moves (`relinked` row).

## 2. Milestones and gates

| Gate | Measurement and stop condition |
|---|---|
| 1. Scope and boundaries | M1 changes exactly two test files, with no production byte. M2 adds the two store primitives, the guard, C8b and the consume-transaction repeat. `changed-M1`/`changed-M2` and the snapshot STATUS must match exactly. The census (§1.4) must be unchanged except the named M2 rows. Nothing may issue, push, label, open a PR, record, detach or revoke. |
| 2. Refusals with unchanged state | Each refusal row asserts the class or HTTP code. It also asserts the whole action, step and V3 state (`cardState`/`confirmState`, which includes world approval decisions and passkey counters) equal before and after, and that the commit receipt is retained. |
| 3. Surface and operating envelope | The live-Chrome walkthrough with the C-pins and the 1777-parent run must pass. Whole `host/verifygate` and the broker subprocess-site test run on every gate leg. The paired race budgets are cmd ≤ 15 s and daemon ≤ 12 s. |
| 4. Product verification and hand-off | gofmt, build, native and Linux vet, test compile, pinned `verify_ail.sh`, census, scope, and TEXT fail-set compares for cmd/daemon/store/surfacepage/verifygate/broker must all pass. The §7 replay must print `FINAL_APPLY_RC 0`. |
| 5. Mutation disposition | Every new branch has a named mutant, run against its row on the whole affected test function. KILLED needs the named subtest's failure. Equivalences need a killing multi-mutant with each sibling measured. Must-live controls must survive. A compile failure is not a kill. |

The controller may commit M1 alone if any M2 gate fails. M1 has no dependency on M2.

## 3. Operator output

- **M1.** The operator sees no change. M1 is tests only. The walkthrough shows that a reloaded draft and a reopened card do nothing without the operator's own tap.
- **M2.** A V3 confirmation for a request that a World-app finish froze is refused while that finish no longer awaits it. That covers a cancelled, expired or uncertain action, a replaced runner owner and a card that was re-linked. The refusal is `409 Conflict` "request vr-… belongs to a World app finish that no longer awaits it; open the finish action for its state". No world decision is recorded, no key counter moves, and the V3 row stays pending. A store failure in that read answers the existing `500 Internal` "retry" refusal, also before any decision.
  - At this base no runner links a card yet, so every existing V3 card is standalone and behaves exactly as before. The existing confirm stem tests are unchanged and green.
- **QUICKSTART** is unchanged. S10 adds no command or usage surface (rule 3k). S10b's linked card adds the first one.

## 4. Acceptance, timing and fail sets

All commands run outside a sandbox with the pinned tools from `env.sh`. Every Go test run gets its own isolated `AILANG_STATE_DIR`/`AILANG_CACHE_DIR`. Each wrapper prints `LEG` lines, a firing parser control and `GATE_RESULT`, then `ALL_DONE` last. Return code 1 is an issue, 2 is an instrument failure, and 77 means evidence is pending.

````bash outside-commands
STATE="$HOME/.ailang/state/world-iter452"
S="$STATE/plan-scratch"
for M in M1 M2; do
  /bin/bash "$S/gates.sh" "$S/st-$M" "$M" local
  /bin/bash "$S/outside.sh" "$S/st-$M" "$M" focused
  /bin/bash "$S/outside.sh" "$S/st-$M" "$M" chrome
done
/bin/bash "$S/outside.sh" "$S/st-M2" M2 whole
/bin/bash "$S/outside.sh" "$S/st-M1" M1 whole
# The named ledger alone, with a fresh log directory:
/bin/bash "$S/named-mutants.sh" "$S/st-M2" "$S/named-repeat-$(date +%s)" M2
````

Measured receipts (raw logs beside each `legs.txt`):

- gates.sh M1 local, `$S/gates-M1.out`:

````text
GATE_LOGS /Users/voightkampff/.ailang/state/world-iter452/plan-scratch/gates.M1.gXbp1M
LEG scope OK 2 files
LEG gofmt OK 0s
LEG build OK 1s
LEG vet OK 2s
LEG linux-vet OK 2s
LEG test-compile OK 3s
LEG verify-ail OK 38s
LEG caller-census OK 1s
LEG accept-fast OK 2s
GATE_RESULT issue=0
ALL_DONE
````

- gates.sh M2 local, `$S/gates-M2.out`:

````text
GATE_LOGS /Users/voightkampff/.ailang/state/world-iter452/plan-scratch/gates.M2.3m2ZD5
LEG scope OK 7 files
LEG gofmt OK 0s
LEG build OK 1s
LEG vet OK 1s
LEG linux-vet OK 1s
LEG test-compile OK 2s
LEG verify-ail OK 38s
LEG caller-census OK 2s
LEG accept-fast OK 5s
GATE_RESULT issue=0
ALL_DONE
````

- outside.sh M1 focused, `$S/outside.M1.focused.h5YJ3j/legs.txt`:

````text
LEG accept rc=0 ACCEPT_OK M1 outside
LEG accept-race rc=0 ACCEPT_OK M1 outside-race
  LEG ailang-worldd-race-1-base OK 13s load=[7.45 8.75 7.98]
  LEG ailang-worldd-race-1-stage OK 13s load=[7.46 8.71 7.98]
  RACE_READING cmd/ailang-worldd reading=1 added=0.41s base_load=[7.45 8.75 7.98] stage_load=[7.46 8.71 7.98]
  LEG ailang-worldd-race-2-base OK 12s load=[8.09 8.77 8.01]
  LEG ailang-worldd-race-2-stage OK 14s load=[7.91 8.71 8.00]
  RACE_READING cmd/ailang-worldd reading=2 added=1.40s base_load=[8.09 8.77 8.01] stage_load=[7.91 8.71 8.00]
  LEG ailang-worldd-race-3-base OK 12s load=[7.91 8.66 7.99]
  LEG ailang-worldd-race-3-stage OK 13s load=[7.30 8.51 7.95]
  RACE_READING cmd/ailang-worldd reading=3 added=1.36s base_load=[7.91 8.66 7.99] stage_load=[7.30 8.51 7.95]
  RACE_BUDGET cmd/ailang-worldd added_min=0.41s cap=15s readings=0.41,1.40,1.36
LEG accept-1777 rc=0 ACCEPT_OK M1 outside-1777
LEG named rc=0 11 ids
LEG verifygate-plain recorded rc=0 fails=0 227s load=[5.98 7.70 7.74]
LEG broker-subprocess recorded rc=0 fails=0 7s load=[5.70 6.36 7.12]
LEG compare-verifygate-plain OK (stage 0 base 0)
GATE_RESULT issue=0 pending=0
````

- outside.sh M2 focused, `$S/outside.M2.focused.d4CUSo/legs.txt`:

````text
LEG accept rc=0 ACCEPT_OK M2 outside
LEG accept-race rc=0 ACCEPT_OK M2 outside-race
  LEG ailang-worldd-race-1-base OK 12s load=[4.41 4.93 6.25]
  LEG ailang-worldd-race-1-stage OK 12s load=[4.25 4.87 6.20]
  RACE_READING cmd/ailang-worldd reading=1 added=0.39s base_load=[4.41 4.93 6.25] stage_load=[4.25 4.87 6.20]
  LEG ailang-worldd-race-2-base OK 11s load=[3.90 4.78 6.15]
  LEG ailang-worldd-race-2-stage OK 12s load=[3.77 4.72 6.12]
  RACE_READING cmd/ailang-worldd reading=2 added=0.37s base_load=[3.90 4.78 6.15] stage_load=[3.77 4.72 6.12]
  LEG ailang-worldd-race-3-base OK 12s load=[3.87 4.70 6.09]
  LEG ailang-worldd-race-3-stage OK 12s load=[3.98 4.69 6.07]
  RACE_READING cmd/ailang-worldd reading=3 added=0.00s base_load=[3.87 4.70 6.09] stage_load=[3.98 4.69 6.07]
  RACE_BUDGET cmd/ailang-worldd added_min=0.00s cap=15s readings=0.39,0.37,0.00
  LEG daemon-race-1-base OK 6s load=[3.97 4.66 6.03]
  LEG daemon-race-1-stage OK 9s load=[3.97 4.64 6.02]
  RACE_READING host/daemon reading=1 added=1.39s base_load=[3.97 4.66 6.03] stage_load=[3.97 4.64 6.02]
  LEG daemon-race-2-base OK 6s load=[3.89 4.62 6.00]
  LEG daemon-race-2-stage OK 9s load=[4.86 4.80 6.05]
  RACE_READING host/daemon reading=2 added=1.79s base_load=[3.89 4.62 6.00] stage_load=[4.86 4.80 6.05]
  LEG daemon-race-3-base OK 8s load=[5.04 4.83 6.05]
  LEG daemon-race-3-stage OK 8s load=[5.03 4.84 6.04]
  RACE_READING host/daemon reading=3 added=1.45s base_load=[5.04 4.83 6.05] stage_load=[5.03 4.84 6.04]
  RACE_BUDGET host/daemon added_min=1.39s cap=12s readings=1.39,1.79,1.45
  LEG store-race OK 5s load=[5.12 4.86 6.03]
LEG accept-1777 rc=0 ACCEPT_OK M2 outside-1777
LEG named rc=0 49 ids
LEG verifygate-plain recorded rc=0 fails=0 223s load=[9.15 6.99 6.67]
LEG broker-subprocess recorded rc=0 fails=0 6s load=[6.22 6.18 6.35]
LEG compare-verifygate-plain OK (stage 0 base 0)
GATE_RESULT issue=0 pending=0
````

- outside.sh M2 chrome, `$S/outside.M2.chrome.tx1BAa/legs.txt`:

````text
LEG chrome recorded rc=0 fails=0 7s load=[9.72 8.69 7.52]
--- PASS: TestOperatorStartWalkthroughInChrome (4.89s)
LEG verifygate-plain recorded rc=0 fails=0 242s load=[11.10 9.00 7.63]
LEG broker-subprocess recorded rc=0 fails=0 16s load=[8.99 9.31 8.11]
LEG compare-verifygate-plain OK (stage 0 base 0)
GATE_RESULT issue=0 pending=0
````

- outside.sh M2 whole, `$S/outside.M2.whole.QkxlIx/legs.txt`:

````text
LEG cmd-plain recorded rc=1 fails=11 415s load=[4.81 5.81 5.65]
LEG daemon-plain recorded rc=1 fails=3 446s load=[4.81 5.81 5.65]
LEG base-cmd-race recorded rc=0 fails=0 413s load=[9.45 9.59 7.51]
LEG daemon-race recorded rc=1 fails=3 534s load=[8.11 9.26 7.46]
LEG store-plain recorded rc=0 fails=0 14s load=[8.09 8.77 8.01]
LEG store-race recorded rc=0 fails=0 46s load=[7.60 8.63 7.98]
LEG surfacepage-plain recorded rc=0 fails=0 4s load=[8.03 8.60 8.00]
LEG cmd-race recorded rc=0 fails=0 401s load=[11.56 9.76 8.18]
LEG verifygate-plain recorded rc=0 fails=0 229s load=[5.20 7.22 7.56]
LEG broker-plain recorded rc=0 fails=0 240s load=[6.69 6.54 7.14]
LEG compare-cmd-plain OK (stage 11 base 11)
LEG compare-daemon-plain OK (stage 3 base 3)
LEG compare-daemon-race OK (stage 3 base 3)
LEG compare-store-plain OK (stage 0 base 0)
LEG compare-store-race OK (stage 0 base 0)
LEG compare-verifygate-plain OK (stage 0 base 0)
LEG compare-broker-plain OK (stage 0 base 0)
LEG compare-surfacepage-plain OK (stage 0 base 0)
LEG compare-cmd-race OK (stage 0 base 0)
LEG cmd-race-race-bound OK 392.694s<=900s
LEG daemon-race-race-bound OK 526.284s<=900s
GATE_RESULT issue=0 pending=0
````

- outside.sh M1 whole, `$S/outside.M1.whole.wsF1qR/legs.txt`:

````text
LEG cmd-plain recorded rc=1 fails=11 339s load=[4.78 5.85 6.23]
LEG daemon-plain recorded rc=1 fails=3 390s load=[4.78 5.85 6.23]
LEG base-cmd-race recorded rc=0 fails=0 381s load=[5.80 5.60 5.93]
LEG daemon-race recorded rc=1 fails=3 503s load=[4.82 5.34 5.81]
LEG store-plain recorded rc=0 fails=0 15s load=[3.96 4.35 5.06]
LEG store-race recorded rc=0 fails=0 43s load=[3.99 4.34 5.04]
LEG surfacepage-plain recorded rc=0 fails=0 5s load=[3.85 4.26 4.98]
LEG cmd-race recorded rc=0 fails=0 383s load=[4.90 4.78 5.35]
LEG verifygate-plain recorded rc=0 fails=0 222s load=[4.02 4.68 5.07]
LEG broker-plain recorded rc=1 fails=1 237s load=[4.26 4.24 4.77]
LEG compare-cmd-plain OK (stage 11 base 11)
LEG compare-daemon-plain OK (stage 3 base 3)
LEG compare-daemon-race OK (stage 3 base 3)
LEG compare-store-plain OK (stage 0 base 0)
LEG compare-store-race OK (stage 0 base 0)
LEG compare-verifygate-plain OK (stage 0 base 0)
LEG compare-broker-plain NEW FAIL SET: host/broker TestAilangRunCapsOnTheToolBinary
LEG compare-surfacepage-plain OK (stage 0 base 0)
LEG compare-cmd-race OK (stage 0 base 0)
LEG cmd-race-race-bound OK 381.200s<=900s
LEG daemon-race-race-bound OK 497.931s<=900s
GATE_RESULT issue=1 pending=0
````

- commit-guards.sh on st-M2 (rehearsal of the M2 commit guard), `$S/commit-guards-rehearsal.out`:

````text
FAILSET_CONTROL host/store TestParserPositive
 0:51  up 28 days,  6:10, 4 users, load averages: 3.90 4.78 6.15
FAILSET_CONTROL host/store TestParserPositive
COMMIT_GUARDS_OK
RC=0
````


**Attribution of the one red leg.** `outside.sh M1 whole` printed `compare-broker-plain NEW FAIL SET: host/broker TestAilangRunCapsOnTheToolBinary`, with "the second loopback port saw [\"GET / \"], want no request" at `handlers_ailang_run_test.go:555`, so that run printed `GATE_RESULT issue=1`. It is attributed to the rig, not to M1:

- `host/broker` is byte-identical to base on the M1 stage (`diff -rq`), and nothing under `cmd/` is in its import graph.
- The test is on the charter's load-sensitive list, and it was red in 3 of 6 broker runs at iteration 451.
- It passed alone twice on `st-M1` at load 3.9 (2.82 s and 2.78 s, `$S/broker-rerun-M1.txt`).
- The whole broker passed on `st-M2` (`outside.sh M2 whole` and `commit-guards.sh`), and the M2 stage contains the same M1 bytes.

The controller re-runs `outside.sh "$S/st-M1" M1 whole` or the commit guard before the M1 commit if it wants a green receipt.

Known baseline-only reds are compared as TEXT fail sets, never by rc:

- the 11 cmd real-binary e2e tests in `CMD_SKIP`;
- daemon `TestSeToolsDescriptorLiveExactEight`, `TestSeToolsMCPVisibilityFollowsGrants` and `TestSeToolsA2AEndToEnd`;
- the charter's load-sensitive list.

A new failure in a package S10 does not touch is attributed against that list before any retry.

`host/pins` cannot run on an archive export, because `TestReleaseLiteralsExplainedByManifest` needs `git ls-files`. It is red on the base export too. **PENDING — controller to measure on the committed worktree:** `go test -count=1 ./host/pins/`.

## 5. Branch traces and mutation gates

### 5.1 M1 — carried findings

| Finding | Branch and killing row | Assertion |
|---|---|---|
| **x10** finish-status read-only open (`operator_finish_runner.go:361`) | `TestOperatorFinishRouteWorker` · `cli/beside-writer` | The subtest holds the credentials store's real writer lock (`store.OpenCredentials`), then runs the QUICKSTART command line. A read-write open contends with the held lock (`WriterAlreadyActive`), so only a read-only handle can answer. Output must be byte-identical to `cli/printed-command`, with the eight-part state unchanged. This is behavioural, not an AST check. |
| **x10** S9c catalogue read-only open (`operator_finish_runner.go:152`) | `TestOperatorFinishRouteWorker` · `catalogue/beside-writer` | A positive control first shows the fixture episode in the catalogue. With the writer lock held, `finishCatalogue` must still publish that episode, and the state must be unchanged. |
| **x10** (third open, found while planning) `consumeFinish` read-only open (`operator_finish_runner.go:181`) | `TestOperatorFinishRouteWorker` (whole function) | Already pinned at base. A read-write open there holds the writer lock across the claim's own `runnerWrite`, so the route's claim fails. The `x10-consume` mutant is killed. It is listed so that all three runner read-only opens have a measured kill. |
| **x4** finish-status lookup class (`operator_finish_runner.go:368-370`) | `TestOperatorFinishRouteWorker` · `cli/lookup-error` | A schema-valid row whose generation column holds text makes `OperatorAction` fail with a scan error, which is not not-found. The CLI must answer `exitUsage` (1) with `store.ErrOperatorMissing`'s text and no raw SQL error. The row is restored in cleanup. |
| **C-09** delayed auto-click of Reconnect after reload | `TestOperatorStartWalkthroughInChrome` · settle after reload | For a 1 s observation window the page must stay on `/surface`, with Reconnect focused and the info line empty. Counts must still read `[1,0,0,1]` before the operator's tap. |
| **C-10 / C-10b** delayed auto-submit of the card's SSH or passkey control | same test · settle on the reopened card | For 1 s the title keeps focus, the answer line stays empty, both controls stay enabled and there is no `navigator.credentials.get`. Counts are unchanged before the tap. |
| **C-01** review liveness argument (`app.js:1562`) | same test · served `app.js` executed in Chrome | `goWith('one')` hands its review a liveness callback that is live during the call. After a newer `goWith('two')` it must read false. |
| **C-02** draft body on Reconnect (`app.js:1476`) | same test · served `app.js` executed in Chrome | With a stored draft and a panel whose body differs, `operatorRequestControl(...).submit` must store the draft's reviewed body. The offline reply must name Reconnect. |

The C-01/C-02 harness loads the served `/surface/app.js` a second time on the same-origin page with a global `module`. The script then exports its pure part, as it does for node. No product byte changes for this harness. The CSP stays `script-src 'self'`.

The settle windows are fixed 1 s browser observations, not product timers. A product with no automatic action passes them deterministically. An automatic action earlier than 1 s fails them. One later than 1 s (the C-10 family uses 300–400 ms) is outside the bound. This bound is declared, not hidden.

### 5.2 M2 — frozen card and linked-card gate

**Record (`LinkOperatorFinishCard`, `host/store/operator_finish_card.go`).** One transaction does the following, in order:

1. Input grammar: a non-empty owner, a 40-hex commit SHA, and `created ≤ now < expires`.
2. The owned finish action, matched by id, digest, generation, owner and kind, in state `claimed` or `running` with no `v3_id`.
3. PutVerbRequest's own grammar (`checkVerbRequestRow`) over the frozen V3 row for that action's episode.
4. The observed `local-commit-done` receipt with the same SHA.
5. One observed `v3-card` step keyed by the request id, holding the frozen bytes, id, challenge and expiry.
6. The action moves to `awaiting-pr-confirmation` with `v3_id` and generation+1.

**Read-back (`OperatorFinishCard`).** It needs the action awaiting at the given generation and digest, and the step identity equal to `v3_id` under the same owner. The receipt must name the same request. **Gate (`operatorCardLive`).** A request with no `v3-card` step passes. A frozen one needs its action awaiting it, with `v3_id` equal to the step identity and the owner equal to the freezing owner. The daemon runs `OperatorCardLive` as C8b, right after admission C8 and before key judgement, the world decision (C14) and consume (C15). `ConsumeVerbRequest` repeats the guard inside its transaction. On a schema-9 store, which has no operator tables, both are skipped.

| Row | Input | Decision | Test |
|---|---|---|---|
| Positive record | claimed finish, observed local commit, fresh card | awaiting, `v3_id`, generation+1, one observed `v3-card`, commit receipt retained, **no V3 row put**, read-back equals card, the frozen row puts and reads back byte-identical | `TestOperatorFinishCardLink/linked` |
| Record refusals | owner, no-owner, generation, digest, state, kind, commit-reserved, commit-failed (with SHA), other-sha, bad-sha, bytes-digest, too-large, expired, clock-behind, already-linked | the exact class (`ErrOperatorConflict`, `ErrOperatorInput` or `ErrBadVerbRequest`) and an unchanged `cardState` | `TestOperatorFinishCardLink/<row>` |
| Read-back refusals | stale generation, receipt naming another request, state uncertain, owner replaced, `v3_id` moved | `ErrOperatorMissing` / `ErrOperatorConflict` | `TestOperatorFinishCardLink/linked` |
| Linked gate, store | live, cancelled, expired, uncertain, replaced-owner, relinked; standalone row in the same store | live consumes; each other row gets `ErrOperatorCardUnlinked` from both the read and the consume, with nothing written; the standalone row still confirms | `TestOperatorFinishLinkedCard/<row>` (host/store) |
| Schema-9 store | real schema-9 DDL and version, standalone row | read passes; consume approves | `TestOperatorFinishLinkedCardSchema9` |
| Linked gate, HTTP | live, cancelled, expired, replaced-owner, relinked, store-error (renamed step column) | 200; 409 Conflict with the reason; 500 Internal, all with `confirmState` (V3 rows, approver use, passkey counters, world decisions, head) unchanged | `TestOperatorFinishLinkedCard/<row>` (host/daemon) |
| Cancelled between C8b and C15 | the judge seam cancels the action after a valid key verdict | 409 Conflict from `consumeRefusal`; credentials state unchanged. The world decision C14 already recorded is the design §9 RV2 orphan window, stated, not hidden | `TestOperatorFinishLinkedCard/cancelled-before-consume` |

### 5.3 Equivalence and must-live

- **`s10-link-commit-decode`** ignores the commit receipt's decode error. It survives alone because a NULL or undecodable receipt leaves the zero `OperatorFinishLocalCommit`, which the state and SHA comparisons both refuse. `json.Unmarshal` validates syntax before it fills anything, and unknown fields are no error. Neither sibling survives the proof:
  - `s10-link-commit-decode-sibling-state` (drop the state comparison) is killed by its own row, `commit-failed`.
  - `s10-link-commit-decode-sibling-sha` (force the SHA equal) survives `commit-reserved`.
  - `triple-s10-link-commit-decode` applies all three and is killed at `commit-reserved`.
- **Must-live controls.**
  - `x9-live`: the finish-status 1 s read budget becomes 2 s.
  - `s10-c8b-live`: a trailing space in the 409 reason.
  - `C-live-copy`: a trailing space in the task label, which no assertion reads.
  - All three survive, which shows the ledger is not killing everything.

### 5.4 Existing tests and helpers edited

| Existing function | Before | After | Named control |
|---|---|---|---|
| `TestOperatorFinishRouteWorker` | S9d: real routes, claim, local commit, redacted CLI mirror and every re-check row | Same assertions, plus three subtests (`catalogue/beside-writer`, `cli/beside-writer`, `cli/lookup-error`). No assertion removed or weakened (0 deleted lines). | x10-status, x10-catalogue, x4, x9-live |
| `TestOperatorStartWalkthroughInChrome` | S8 live-Chrome fake Sol start | Same steps and assertions, plus two settle windows with counts and the in-Chrome C-01/C-02 harness. A local `settle` helper is added. 0 deleted lines. | C-01, C-02, C-09, C-10, C-10b, C-live-copy |

No shared helper body changed. The new helpers `cardFixture`, `cardState`, `linkFinishCard` and `cardExec` live in the new test files.

### 5.5 Stem selectors and asset inventories

| Touched file | Stem-matched tests run on every stage (`selectors.sh`) |
|---|---|
| `cmd/ailang-worldd/operator_finish_route_test.go` | `TestOperatorFinishRouteWorker` |
| `cmd/ailang-worldd/operator_browser_chrome_test.go` | `TestOperatorStartWalkthroughInChrome`, `TestOperatorFakePresetEligibility` |
| `host/store/operator_finish_card{,_test}.go` | `TestOperatorFinishCardLink`, `TestOperatorFinishLinkedCard`, `TestOperatorFinishLinkedCardSchema9` |
| `host/store/verb_requests.go` | `TestCredentialsSchema9VerbRequests`, `TestCredentialsNewerThanTenIsRefused`, `TestPutVerbRequestSupersedes`, `TestPutVerbRequestGrammarCapPrune`, `TestVerbRequestsChecks`, `TestConsumeVerbRequest`, `TestVerbRequestExpiryBoundary` |
| `host/daemon/surface_confirm.go` | `TestConfirmPOSTGuards`, `TestConfirmPOSTRefusesBeforeAnyWrite`, `TestConfirmRoutesRegistered`, `TestConfirmPageAssetsServed`, `TestConfirmationCardServed`, `TestRequestsJSONConfirmations`, `TestConfirmationLinksRequireVerifiedEpisodeAndRecordedFinish`, `TestConfirmPOSTConfirms`, `TestConfirmPOSTHoldsHumanMu`, `TestConfirmPOSTRetriesAFailedWorldWrite`, `TestConfirmPOSTRetriesAFailedConsume`, `TestConfirmPOSTRefusedAtC15`, `TestConsumeRefusalOperands`, `TestConfirmPOSTRecordsAtItsClock` |
| `host/daemon/surface_operator_card_test.go` | `TestOperatorFinishLinkedCard` |
| guards (every stage) | store `TestProductionContextRoots`, `TestProductionGoSurface`, `TestCredentialsMethodsRequireADeadline`, `TestNoNewDeadlineFreeStoreReads`, `TestStoreDeadlineGuardDynamic`, `TestOperatorFinishCompletedLaunch`, `TestOperatorClaimRace`, `TestOperatorSchema10`, `TestOperatorSchema10Constraints`, `TestOperatorStepGuards`. cmd `TestCLICredentialWriterSites`, `TestSessionRootBudgets`, `TestOperatorProductionDeadlines`. daemon `TestDaemonCredentialWriterSites`, `TestDaemonDependencyAllowlist`, `TestDaemonCallerInventoryAliasControl`, `TestOperatorFinishAdmission`. broker `TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential`. Whole `host/verifygate`. |

- No golden file, surfacepage asset, CSP, index shell, `app.js`, card JS/CSS, testdata, `.ail` or schema byte changes. The `scope` leg asserts the exact changed-file set. The whole `host/surfacepage` leg runs the asset-hash tests on the M2 stage.

### 5.6 Named mutation ledger

KILLED means the named test failed **at its named subtest** (classifier `--- FAIL: Test/subtest`) on the exact stage, run outside the sandbox, on the whole test function. WRONG-ROW (the package failed elsewhere) is not a kill. Ledgers used for this table: M1 `$S/outside.M1.focused.h5YJ3j/named/ledger`, M2 `$S/outside.M2.focused.d4CUSo/named/ledger`. The first full runs are kept in `$S/named-M1/` and `$S/named-M2/`. Each has a `ledger` file and one raw log per id. The Chrome rows run with `WORLD_CHROME` and `WORLD_REQUIRE_PASSKEY_BROWSER=1`. Each Chrome kill fails at its own new assertion: C-09 at the reload settle, C-10/C-10b at the card settle, C-01/C-02 at the in-Chrome harness.

| Exact id | Source anchor | Named test · required subtest | Kind | M1 stage | M2 stage |
|---|---|---|---|---|---|
| `x10-status` | `cmd/ailang-worldd/operator_finish_runner.go:361` | `TestOperatorFinishRouteWorker` · cli/beside-writer | kill | KILLED | KILLED |
| `x10-catalogue` | `cmd/ailang-worldd/operator_finish_runner.go:152` | `TestOperatorFinishRouteWorker` · catalogue/beside-writer | kill | KILLED | KILLED |
| `x4` | `cmd/ailang-worldd/operator_finish_runner.go:369` | `TestOperatorFinishRouteWorker` · cli/lookup-error | kill | KILLED | KILLED |
| `x9-live` | `cmd/ailang-worldd/operator_finish_runner.go:366` | `TestOperatorFinishRouteWorker` · (whole function) | live | SURVIVED(must-live) | SURVIVED(must-live) |
| `x10-consume` | `cmd/ailang-worldd/operator_finish_runner.go:181` | `TestOperatorFinishRouteWorker` · (whole function) | kill | KILLED | KILLED |
| `s10-link-owner-empty` | `host/store/operator_finish_card.go:42` | `TestOperatorFinishCardLink` · no-owner | kill | SKIPPED (later milestone) | KILLED |
| `s10-link-sha-grammar` | `host/store/operator_finish_card.go:42` | `TestOperatorFinishCardLink` · bad-sha | kill | SKIPPED (later milestone) | KILLED |
| `s10-link-clock-behind` | `host/store/operator_finish_card.go:42` | `TestOperatorFinishCardLink` · clock-behind | kill | SKIPPED (later milestone) | KILLED |
| `s10-link-expiry` | `host/store/operator_finish_card.go:42` | `TestOperatorFinishCardLink` · expired | kill | SKIPPED (later milestone) | KILLED |
| `s10-link-select-digest` | `host/store/operator_finish_card.go:55` | `TestOperatorFinishCardLink` · digest | kill | SKIPPED (later milestone) | KILLED |
| `s10-link-select-generation` | `host/store/operator_finish_card.go:55` | `TestOperatorFinishCardLink` · generation | kill | SKIPPED (later milestone) | KILLED |
| `s10-link-select-owner` | `host/store/operator_finish_card.go:55` | `TestOperatorFinishCardLink` · owner | kill | SKIPPED (later milestone) | KILLED |
| `s10-link-select-kind` | `host/store/operator_finish_card.go:56` | `TestOperatorFinishCardLink` · kind | kill | SKIPPED (later milestone) | KILLED |
| `s10-link-select-state` | `host/store/operator_finish_card.go:56` | `TestOperatorFinishCardLink` · state | kill | SKIPPED (later milestone) | KILLED |
| `s10-link-select-v3` | `host/store/operator_finish_card.go:56` | `TestOperatorFinishCardLink` · already-linked | kill | SKIPPED (later milestone) | KILLED |
| `s10-link-grammar` | `host/store/operator_finish_card.go:63` | `TestOperatorFinishCardLink` · bytes-digest | kill | SKIPPED (later milestone) | KILLED |
| `s10-link-commit-state` | `host/store/operator_finish_card.go:70` | `TestOperatorFinishCardLink` · commit-failed | kill | SKIPPED (later milestone) | KILLED |
| `s10-link-commit-sha` | `host/store/operator_finish_card.go:70` | `TestOperatorFinishCardLink` · other-sha | kill | SKIPPED (later milestone) | KILLED |
| `s10-link-commit-decode` | `host/store/operator_finish_card.go:70` | `TestOperatorFinishCardLink` · commit-reserved | equivalent-single | SKIPPED (later milestone) | SURVIVED (single of an equivalence; see the multi row) |
| `s10-link-insert` | `host/store/operator_finish_card.go:74` | `TestOperatorFinishCardLink` · linked | kill | SKIPPED (later milestone) | KILLED |
| `s10-link-update-state` | `host/store/operator_finish_card.go:77` | `TestOperatorFinishCardLink` · linked | kill | SKIPPED (later milestone) | KILLED |
| `s10-link-generation` | `host/store/operator_finish_card.go:77` | `TestOperatorFinishCardLink` · linked | kill | SKIPPED (later milestone) | KILLED |
| `s10-card-read-state` | `host/store/operator_finish_card.go:96` | `TestOperatorFinishCardLink` · linked | kill | SKIPPED (later milestone) | KILLED |
| `s10-card-read-identity` | `host/store/operator_finish_card.go:95` | `TestOperatorFinishCardLink` · linked | kill | SKIPPED (later milestone) | KILLED |
| `s10-card-read-owner` | `host/store/operator_finish_card.go:95` | `TestOperatorFinishCardLink` · linked | kill | SKIPPED (later milestone) | KILLED |
| `s10-card-read-generation` | `host/store/operator_finish_card.go:96` | `TestOperatorFinishCardLink` · linked | kill | SKIPPED (later milestone) | KILLED |
| `s10-card-read-request` | `host/store/operator_finish_card.go:103` | `TestOperatorFinishCardLink` · linked | kill | SKIPPED (later milestone) | KILLED |
| `s10-live-state` | `host/store/operator_finish_card.go:116` | `TestOperatorFinishLinkedCard` · uncertain | kill | SKIPPED (later milestone) | KILLED |
| `s10-live-v3` | `host/store/operator_finish_card.go:116` | `TestOperatorFinishLinkedCard` · relinked | kill | SKIPPED (later milestone) | KILLED |
| `s10-live-owner` | `host/store/operator_finish_card.go:116` | `TestOperatorFinishLinkedCard` · replaced-owner | kill | SKIPPED (later milestone) | KILLED |
| `s10-live-linked` | `host/store/operator_finish_card.go:122` | `TestOperatorFinishLinkedCard` · live | kill | SKIPPED (later milestone) | KILLED |
| `s10-live-count` | `host/store/operator_finish_card.go:122` | `TestOperatorFinishLinkedCard` · cancelled | kill | SKIPPED (later milestone) | KILLED |
| `s10-live-version` | `host/store/operator_finish_card.go:134` | `TestOperatorFinishLinkedCardSchema9` · (whole function) | kill | SKIPPED (later milestone) | KILLED |
| `s10-consume-version` | `host/store/verb_requests.go:273` | `TestOperatorFinishLinkedCardSchema9` · (whole function) | kill | SKIPPED (later milestone) | KILLED |
| `s10-consume-call` | `host/store/verb_requests.go:274` | `TestOperatorFinishLinkedCard` · cancelled | kill | SKIPPED (later milestone) | KILLED |
| `s10-c8b-call` | `host/daemon/surface_confirm.go:159` | `TestOperatorFinishLinkedCard` · cancelled | kill | SKIPPED (later milestone) | KILLED |
| `s10-c8b-store-error` | `host/daemon/surface_confirm.go:162` | `TestOperatorFinishLinkedCard` · store-error | kill | SKIPPED (later milestone) | KILLED |
| `s10-c8b-class` | `host/daemon/surface_confirm.go:160` | `TestOperatorFinishLinkedCard` · cancelled | kill | SKIPPED (later milestone) | KILLED |
| `s10-consume-refusal-map` | `host/daemon/surface_confirm.go:93` | `TestOperatorFinishLinkedCard` · cancelled-before-consume | kill | SKIPPED (later milestone) | KILLED |
| `s10-c8b-live` | `host/daemon/surface_confirm.go:161` | `TestOperatorFinishLinkedCard` · (whole function) | live | SKIPPED (later milestone) | SURVIVED(must-live) |
| `s10-link-commit-decode-sibling-state` | `host/store/operator_finish_card.go:70` | `TestOperatorFinishCardLink` · commit-reserved | sibling | SKIPPED (later milestone) | KILLED at its own row `commit-failed` (sibling control) |
| `triple-s10-link-commit-decode` | `host/store/operator_finish_card.go:70` | `TestOperatorFinishCardLink` · commit-reserved | multi: `s10-link-commit-decode` + `s10-link-commit-decode-sibling-state` + `s10-link-commit-decode-sibling-sha` | SKIPPED (later milestone) | EQUIVALENT-PROVEN |
| `s10-link-commit-decode-sibling-sha` | `host/store/operator_finish_card.go:69` | `TestOperatorFinishCardLink` · commit-reserved | equivalent-single | SKIPPED (later milestone) | SURVIVED (single of an equivalence; see the multi row) |
| `C-01` | `host/surfacepage/app/app.js:1562` | `TestOperatorStartWalkthroughInChrome` · (whole function) | kill | KILLED | KILLED |
| `C-02` | `host/surfacepage/app/app.js:1476` | `TestOperatorStartWalkthroughInChrome` · (whole function) | kill | KILLED | KILLED |
| `C-09` | `host/surfacepage/app/app.js:3579` | `TestOperatorStartWalkthroughInChrome` · (whole function) | kill | KILLED | KILLED |
| `C-10` | `host/surfacepage/operator/card.js:101` | `TestOperatorStartWalkthroughInChrome` · (whole function) | kill | KILLED | KILLED |
| `C-10b` | `host/surfacepage/operator/card.js:101` | `TestOperatorStartWalkthroughInChrome` · (whole function) | kill | KILLED | KILLED |
| `C-live-copy` | `host/surfacepage/app/app.js:3551` | `TestOperatorStartWalkthroughInChrome` · (whole function) | live | SURVIVED(must-live) | SURVIVED(must-live) |

## 6. Files, guards and gate scripts

All tools live in `$STATE/plan-scratch` for the controller and judge. The §7 block extracts the same fences into `$STATE/exec-tools` for the executor.

**`/bin/bash` 3.2.57 `set -u` rehearsal receipts**

````text
env.sh syntax=0
selectors.sh syntax=0
accept.sh syntax=0
gates.sh syntax=0
outside.sh syntax=0
snapshot.sh syntax=0
callers.sh syntax=0
commit-guards.sh syntax=0
named-mutants.sh syntax=0
section7.sh syntax=0
env.sh runtime=0 (sourced under /bin/bash -u)
selectors.sh runtime=0 (sourced under /bin/bash -u)
accept.sh fast M1 runtime=0 (inside the section 7 rehearsal: ACCEPT_OK M1 fast)
accept.sh fast M2 runtime=0 (ACCEPT_OK M2 fast, also inside the section 7 rehearsal)
accept.sh outside M1/M2 runtime=0/0
accept.sh outside-race M1/M2 runtime=0/0 (twice each: direct and inside outside.sh focused)
accept.sh outside-1777 M1/M2 runtime=0/0
gates.sh M1 local runtime=0, M2 local runtime=0
outside.sh M1 focused runtime=0, M2 focused runtime=0
outside.sh M2 chrome runtime=0
outside.sh M2 whole runtime=0, M1 whole runtime=1 (one load-sensitive broker red, attributed in section 4)
snapshot.sh M1/M2 runtime=0/0 (stages), M1 on the clean worktree runtime=0 (empty change set)
callers.sh M1/M2 runtime=0/0
commit-guards.sh st-M2 runtime=0 (COMMIT_GUARDS_OK)
named-mutants.sh M1/M2 runtime=0/0 (UNEXPECTED 0, MUTANT_TREE_RESTORED, ALL_DONE)
section 7 apply (PLAN_APPLY_MODE=rehearsal) runtime=0 (FINAL_APPLY_RC 0)
````

````bash env.sh
STATE="$HOME/.ailang/state/world-iter452"
S="$STATE/plan-scratch"
B=3f75717b33c1330d744ff830320d79e962476897
export STATE
export AILANG_BIN="$HOME/.pinned-ailang/ailang" WORLD_REQUIRE_SSH_KEYGEN=1
export WORLD_EXEC_NODE=/opt/homebrew/bin/node WORLD_TOOL_AILANG_BIN="$HOME/.pinned-ailang-tools/v0.54.15/ailang"
export GOPROXY=off GIT_OPTIONAL_LOCKS=0
unset GOFLAGS WORLD_PASSKEY_RECORD_DIR WORLD_CHROME WORLD_REQUIRE_PASSKEY_BROWSER
````

````bash selectors.sh
# Exact selection fragments for iteration 452. Selectors may be combined with |.
CMD_SKIP='^(TestCLIAgainstSeToolsDaemon|TestCLINoGenesisIsNoWorldHead|TestDemoSeedApprovalPacket|TestDemoSeedEndToEnd|TestDemoSeedManifestReferences|TestDemoSeedProofStage|TestDemoSeedReadTestCheck|TestDemoSeedRejectsToolReportRefusals|TestDemoSeedRosterKindMismatchRefuses|TestDemoSeedWhyNamedLinks|TestMarketingStillRoutes)$'
CMD_ROUTE='TestOperatorFinishRouteWorker'
CMD_CHROME_STEM='TestOperatorFakePresetEligibility'
CMD_CHROME='TestOperatorStartWalkthroughInChrome'
CLI_GUARDS='TestCLICredentialWriterSites|TestSessionRootBudgets|TestOperatorProductionDeadlines'
STORE_ADDED='TestOperatorFinishCardLink|TestOperatorFinishLinkedCard|TestOperatorFinishLinkedCardSchema9'
STORE_STEM='TestCredentialsSchema9VerbRequests|TestCredentialsNewerThanTenIsRefused|TestPutVerbRequestSupersedes|TestPutVerbRequestGrammarCapPrune|TestVerbRequestsChecks|TestConsumeVerbRequest|TestVerbRequestExpiryBoundary'
STORE_GUARDS='TestProductionContextRoots|TestProductionGoSurface|TestCredentialsMethodsRequireADeadline|TestNoNewDeadlineFreeStoreReads|TestStoreDeadlineGuardDynamic|TestOperatorFinishCompletedLaunch|TestOperatorClaimRace|TestOperatorSchema10|TestOperatorSchema10Constraints|TestOperatorStepGuards'
DAEMON_ADDED='TestOperatorFinishLinkedCard'
DAEMON_STEM='TestConfirmPOSTGuards|TestConfirmPOSTRefusesBeforeAnyWrite|TestConfirmRoutesRegistered|TestConfirmPageAssetsServed|TestConfirmationCardServed|TestRequestsJSONConfirmations|TestConfirmationLinksRequireVerifiedEpisodeAndRecordedFinish|TestConfirmPOSTConfirms|TestConfirmPOSTHoldsHumanMu|TestConfirmPOSTRetriesAFailedWorldWrite|TestConfirmPOSTRetriesAFailedConsume|TestConfirmPOSTRefusedAtC15|TestConsumeRefusalOperands|TestConfirmPOSTRecordsAtItsClock'
DAEMON_GUARDS='TestDaemonCredentialWriterSites|TestDaemonDependencyAllowlist|TestDaemonCallerInventoryAliasControl|TestOperatorFinishAdmission'
BROKER_SUBPROCESS='TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential'
````

````bash accept.sh
#!/bin/bash
# TREE M1|M2 [fast|outside|outside-race|outside-1777]. Prints LEG lines and ACCEPT_OK <M> <mode> last.
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
. "$TOOLS/selectors.sh"
T=$(cd "$1" && pwd -P) || exit 2
M=$2 mode=${3:-fast}
case "$M" in M1|M2) ;; *) exit 2;; esac
root=${REHEARSAL_ROOT:-"$S"}
L=$(mktemp -d "$root/accept.$M.$mode.XXXXXX") || exit 2
export AILANG_STATE_DIR="$L/state" AILANG_CACHE_DIR="$L/cache"
mkdir "$AILANG_STATE_DIR" "$AILANG_CACHE_DIR" || exit 2
echo "ACCEPT_LOGS $L"
python3 "$TOOLS/failset.py" --control || exit 2
result=0
note() { printf '%s\n' "$*" | tee -a "$L/legs.txt"; }
named() {
  local tag=$1 pkg=$2 selector=$3 tree=$4 rc=0 parser=0 started name
  shift 4
  started=$(date +%s)
  { date -u; uptime; } > "$L/$tag.load"
  (cd "$tree" && python3 "$TOOLS/bounded.py" 680 go test -v -count=1 -timeout 10m "$@" "./$pkg/" -run "^($selector)\$") > "$L/$tag.raw" 2>&1 || rc=$?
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
compile() {
  local rc=0
  (cd "$T" && go test -count=1 -run '^$' ./cmd/ailang-worldd/ ./host/store/ ./host/daemon/) > "$L/compile.raw" 2>&1 || rc=$?
  if [ "$rc" -eq 0 ]; then note "LEG test-compile OK"; else note "LEG test-compile FAILED"; result=1; fi
}
# Paired -race readings: base tree then stage, up to three, decide on the minimum added total.
budget() {
  local pkg=$1 selector=$2 cap=$3 attempt totals="$L/${pkg##*/}.totals" min sum
  shift 3
  : > "$totals"
  for attempt in 1 2 3; do
    named "${pkg##*/}-race-$attempt-base" "$pkg" "$selector" "$S/base-tree" -race "$@"
    named "${pkg##*/}-race-$attempt-stage" "$pkg" "$selector" "$T" -race "$@"
    [ "$result" -eq 0 ] || return
    sum=$(awk -v pkg="$pkg" -v sel="^($selector)\$" -v n="$attempt" '
      $1=="---" && $2=="PASS:" && $3 ~ sel { t=$4; gsub(/[()s]/,"",t); if (FILENAME ~ /-base\.raw$/) b[$3]=t; else s[$3]=t }
      END { for (k in s) { d=s[k]-(k in b ? b[k] : 0); if (d<0) d=0; sum+=d
              printf "RACE_TEST %s reading=%s %s base=%.2fs stage=%.2fs added=%.2fs\n", pkg, n, k, (k in b ? b[k] : 0), s[k], d > "/dev/stderr" }
            printf "%.2f\n", sum }' "$L/${pkg##*/}-race-$attempt-base.raw" "$L/${pkg##*/}-race-$attempt-stage.raw" 2>> "$L/legs.txt")
    echo "$sum" >> "$totals"
    note "RACE_READING $pkg reading=$attempt added=${sum}s base_load=[$(tail -1 "$L/${pkg##*/}-race-$attempt-base.load" | sed 's/.*averages: //')] stage_load=[$(tail -1 "$L/${pkg##*/}-race-$attempt-stage.load" | sed 's/.*averages: //')]"
  done
  min=$(sort -n "$totals" | head -1)
  note "RACE_BUDGET $pkg added_min=${min}s cap=${cap}s readings=$(paste -sd, "$totals")"
  awk -v r="$min" -v c="$cap" 'BEGIN { exit !(r<=c) }' || result=1
}
case "$mode" in
  fast)
    compile
    if [ "$M" = M2 ]; then
      named store-m2 host/store "$STORE_ADDED|$STORE_STEM|$STORE_GUARDS" "$T"
      named daemon-m2 host/daemon "$DAEMON_ADDED|$DAEMON_STEM" "$T"
    fi
    ;;
  outside)
    compile
    named cmd-route cmd/ailang-worldd "$CMD_ROUTE|$CMD_CHROME_STEM|$CLI_GUARDS" "$T"
    if [ "$M" = M2 ]; then
      named store-m2 host/store "$STORE_ADDED|$STORE_STEM|$STORE_GUARDS" "$T"
      named daemon-m2 host/daemon "$DAEMON_ADDED|$DAEMON_STEM|$DAEMON_GUARDS" "$T"
    fi
    ;;
  outside-race)
    budget cmd/ailang-worldd "$CMD_ROUTE" 15 -skip "$CMD_SKIP"
    if [ "$M" = M2 ]; then
      budget host/daemon "$DAEMON_ADDED|$DAEMON_STEM" 12
      named store-race host/store "$STORE_ADDED|$STORE_STEM" "$T" -race
    fi
    ;;
  outside-1777)
    mkdir -m 1777 "$L/t1777" && mkdir -m 0700 "$L/t1777/inside" || exit 2
    TMPDIR="$L/t1777/inside" named cmd-1777 cmd/ailang-worldd "$CMD_ROUTE" "$T"
    if [ "$M" = M2 ]; then
      TMPDIR="$L/t1777/inside" named store-1777 host/store "$STORE_ADDED" "$T"
      TMPDIR="$L/t1777/inside" named daemon-1777 host/daemon "$DAEMON_ADDED" "$T"
    fi
    ;;
  *) exit 2;;
esac
[ "$result" -eq 0 ] || exit "$result"
echo "ACCEPT_OK $M $mode"
````

````bash gates.sh
#!/bin/bash
# TREE M1|M2 [local|outside]. Static, census, scope and acceptance gates on one stage; LEG lines,
# GATE_RESULT and ALL_DONE last. Whole-package compares are outside.sh whole.
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
T=$(cd "$1" && pwd -P) || exit 2
M=$2 mode=${3:-local}
case "$M" in M1|M2) ;; *) exit 2;; esac
L=$(mktemp -d "$S/gates.$M.XXXXXX") || exit 2
export AILANG_STATE_DIR=$(mktemp -d "$L/state.XXXX") AILANG_CACHE_DIR=$(mktemp -d "$L/cache.XXXX")
echo "GATE_LOGS $L"
issue=0
leg() { local tag=$1 started rc=0; shift; started=$(date +%s); (cd "$T" && "$@") > "$L/$tag.raw" 2>&1 || rc=$?
  if [ "$rc" -eq 0 ]; then echo "LEG $tag OK $(( $(date +%s)-started ))s"; else echo "LEG $tag FAILED rc=$rc ($L/$tag.raw)"; issue=1; fi; }
SNAP_BASE="$S/base-tree" SNAP_PARENT="$L/snap" /bin/bash "$TOOLS/snapshot.sh" "$T" "$M" > "$L/snapshot.raw" 2>&1 || issue=1
if diff -u "$TOOLS/changed-$M" <(awk '{print $2}' "$L/snap/$M/STATUS") > "$L/scope.diff"; then echo "LEG scope OK $(grep -c . "$TOOLS/changed-$M") files"
else echo "LEG scope FAILED ($L/scope.diff)"; issue=1; fi
gofiles=$(grep '\.go$' "$TOOLS/changed-$M" | tr '\n' ' ')
leg gofmt bash -c "test -z \"\$(gofmt -l $gofiles)\""
leg build go build ./...
leg vet go vet ./...
leg linux-vet env GOOS=linux go vet ./...
leg test-compile go test -count=1 -run '^$' ./cmd/ailang-worldd/ ./host/store/ ./host/daemon/
leg verify-ail ./scripts/verify_ail.sh
leg caller-census /bin/bash "$TOOLS/callers.sh" "$S/base-tree" "$T" "$M"
if [ "$mode" = outside ]; then
  for a in outside outside-1777; do leg "accept-$a" /bin/bash "$TOOLS/accept.sh" "$T" "$M" "$a"; done
else
  leg accept-fast /bin/bash "$TOOLS/accept.sh" "$T" "$M" fast
fi
echo "GATE_RESULT issue=$issue"
echo ALL_DONE
exit "$issue"
````

````bash outside.sh
#!/bin/bash
# TREE M1|M2 [focused|whole|chrome]. Outside the sandbox. Prints LEG lines, a firing parser
# control, GATE_RESULT and ALL_DONE last. Whole legs compare TEXT fail sets with $STATE/base.
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
. "$TOOLS/selectors.sh"
T=$(cd "$1" && pwd -P) || exit 2
M=$2 mode=${3:-focused}
case "$M" in M1|M2) ;; *) exit 2;; esac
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
  if [ "$parser" -ne 0 ]; then note "LEG $tag INSTRUMENT FAILURE rc=$rc parser=$parser"; issue=1; return; fi
  note "LEG $tag recorded rc=$rc fails=$(grep -c . "$L/$tag.fails") $(( $(date +%s)-started ))s load=[$(tail -1 "$L/$tag.load" | sed 's/.*averages: //')]"
}
compare() {
  local tag=$1 base=$2
  if [ ! -f "$base" ]; then note "LEG compare-$tag PENDING (no base fail set $base)"; pending=1; return; fi
  if [ ! -f "$L/$tag.fails" ]; then note "LEG compare-$tag SKIPPED (no stage evidence)"; issue=1; return; fi
  if grep -q 'INSTRUMENT FAILURE\|UNINFORMATIVE' "$L/$tag.parser"; then note "LEG compare-$tag INSTRUMENT FAILURE ($(cat "$L/$tag.parser"))"; issue=1; return; fi
  local new; new=$(comm -13 <(sort "$base") <(sort "$L/$tag.fails"))
  if [ -z "$new" ]; then note "LEG compare-$tag OK (stage $(grep -c . "$L/$tag.fails") base $(grep -c . "$base"))"
  else note "LEG compare-$tag NEW FAIL SET: $(echo $new)"; issue=1; fi
}
case "$mode" in
  focused)
    /bin/bash "$TOOLS/accept.sh" "$T" "$M" outside > "$L/accept.out" 2>&1; note "LEG accept rc=$? $(tail -1 "$L/accept.out")"
    /bin/bash "$TOOLS/accept.sh" "$T" "$M" outside-race > "$L/race.out" 2>&1; note "LEG accept-race rc=$? $(tail -1 "$L/race.out")"
    grep -E '^(RACE_|LEG )' "$L/race.out" | sed 's/^/  /' | tee -a "$L/legs.txt"
    /bin/bash "$TOOLS/accept.sh" "$T" "$M" outside-1777 > "$L/1777.out" 2>&1; note "LEG accept-1777 rc=$? $(tail -1 "$L/1777.out")"
    for f in accept race 1777; do tail -1 "$L/$f.out" | grep -q '^ACCEPT_OK' || issue=1; done
    /bin/bash "$TOOLS/named-mutants.sh" "$T" "$L/named" "$M" > "$L/named.out" 2>&1; note "LEG named rc=$? $(grep -c . "$L/named/ledger" 2>/dev/null) ids"
    tail -1 "$L/named.out" | grep -q ALL_DONE && grep -q '^UNEXPECTED 0$' "$L/named.out" || issue=1
    whole verifygate-plain 1500 host/verifygate "$T" -timeout 20m
    whole broker-subprocess 600 host/broker "$T" -timeout 10m -run "^($BROKER_SUBPROCESS)\$"
    compare verifygate-plain "$STATE/base/verifygate-plain.fails"
    [ "$(cat "$L/broker-subprocess.rc")" = 0 ] || issue=1
    ;;
  chrome)
    export WORLD_CHROME="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" WORLD_REQUIRE_PASSKEY_BROWSER=1
    whole chrome 600 cmd/ailang-worldd "$T" -v -timeout 8m -run "^($CMD_CHROME|$CMD_CHROME_STEM)\$"
    grep -Fq -- "--- PASS: $CMD_CHROME (" "$L/chrome.raw" && [ "$(cat "$L/chrome.rc")" = 0 ] || issue=1
    grep -E -- "^--- (PASS|FAIL): $CMD_CHROME" "$L/chrome.raw" | tee -a "$L/legs.txt"
    whole verifygate-plain 1500 host/verifygate "$T" -timeout 20m
    whole broker-subprocess 600 host/broker "$T" -timeout 10m -run "^($BROKER_SUBPROCESS)\$"
    compare verifygate-plain "$STATE/base/verifygate-plain.fails"
    [ "$(cat "$L/broker-subprocess.rc")" = 0 ] || issue=1
    ;;
  whole)
    # Two lanes keep the rig below the load where the listed load-sensitive fixtures flake.
    (
      whole cmd-plain 2900 cmd/ailang-worldd "$T" -timeout 45m
      whole base-cmd-race 2900 cmd/ailang-worldd "$S/base-tree" -race -timeout 45m -skip "$CMD_SKIP"
      whole cmd-race 2900 cmd/ailang-worldd "$T" -race -timeout 45m -skip "$CMD_SKIP"
      whole verifygate-plain 1500 host/verifygate "$T" -timeout 20m
      whole broker-plain 1500 host/broker "$T" -timeout 20m
    ) &
    lane=$!
    whole daemon-plain 2900 host/daemon "$T" -timeout 45m
    whole daemon-race 2900 host/daemon "$T" -race -timeout 45m
    whole store-plain 1500 host/store "$T" -timeout 20m
    whole store-race 1500 host/store "$T" -race -timeout 20m
    whole surfacepage-plain 1500 host/surfacepage "$T" -timeout 18m
    wait "$lane"
    for leg in cmd-plain daemon-plain daemon-race store-plain store-race verifygate-plain broker-plain surfacepage-plain; do
      compare "$leg" "$STATE/base/$leg.fails"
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
````

````bash snapshot.sh
#!/bin/bash
# snapshot.sh TREE M1|M2. Cumulative snapshot of every file added or changed since the base export
# $S/base-tree (repo-relative), plus DELETED, STATUS and MANIFEST.sha256. The two plan files and .git
# are excluded. SNAP_PARENT overrides $STATE/snap for rehearsal. SNAPSHOT_OK <M> last.
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
T=$(cd "$1" && pwd -P) || exit 2
M=$2
case "$M" in M1|M2) ;; *) exit 2;; esac
BASE=${SNAP_BASE:-"$S/base-tree"}
[ -d "$BASE/cmd" ] || { echo "no base export $BASE"; exit 2; }
D="${SNAP_PARENT:-$STATE/snap}/$M"
rm -rf "$D" && mkdir -p "$D" || exit 2
PLAN1=design_docs/planned/w-world-address-bar-verbs-v4s10-sprint-plan.md
PLAN2=design_docs/planned/sprint_w-world-address-bar-verbs-v4s10.json
list() (cd "$1" && find . -path ./.git -prune -o -type f -print | sed 's|^\./||' | grep -vxF -e "$PLAN1" -e "$PLAN2" | LC_ALL=C sort)
list "$BASE" > "$D/.base"
list "$T" > "$D/.tree"
: > "$D/STATUS"
comm -13 "$D/.base" "$D/.tree" | while IFS= read -r f; do echo "A $f" >> "$D/STATUS"; done
comm -12 "$D/.base" "$D/.tree" | while IFS= read -r f; do cmp -s "$BASE/$f" "$T/$f" || echo "M $f" >> "$D/STATUS"; done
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
# BASE_TREE STAGE_TREE M1|M2. Production (non-test Go) caller census, base vs stage, with a firing
# positive control, plus the subprocess and context-root site inventory. CALLER_CENSUS_OK last.
set -u
B=$(cd "$1" && pwd -P) || exit 2
H=$(cd "$2" && pwd -P) || exit 2
M=$3
case "$M" in M1|M2) ;; *) exit 2;; esac
all() { (cd "$1" && find cmd host -name '*.go' ! -name '*_test.go' -print0 | xargs -0 grep -E -nH "$2") | grep -vE ':[0-9]+:func ' || true; }
n() { all "$1" "$2" | grep -c . || true; }
fail=0
row() { # name pattern base-want stage-want
  local b h; b=$(n "$B" "$2"); h=$(n "$H" "$2")
  echo "CALLERS $1 base=$b stage=$h want=$3/$4"
  [ "$b" = "$3" ] && [ "$h" = "$4" ] || { all "$H" "$2"; echo "UNEXPECTED $1"; fail=1; }
}
# Positive control: one injected caller line must move the count by one.
ctl=$(mktemp -d) || exit 2
mkdir -p "$ctl/cmd" "$ctl/host"
printf 'package x\n\nfunc f() {\n\t_ = db.ClaimOperatorAction(ctx, cas, owner, now)\n}\n' > "$ctl/host/control.go"
[ "$(n "$ctl" '\.ClaimOperatorAction\(')" = 1 ] && echo "CALLER_CENSUS_CONTROL injected=1" || { echo "INSTRUMENT FAILURE: census control"; exit 2; }
rm -rf "$ctl"
row request '\.RequestOperatorAction\(' 1 1
row judge '\.JudgeOperatorAction\(' 1 1
row store-confirm 'db\.ConfirmOperatorAction\(|\.ConfirmOperatorAction\(ctx' 1 1
row claim '\.ClaimOperatorAction\(' 2 2
row private-entry 'runEpisodeFinishWithPrep\(' 1 1
row local-commit '(\.git|in\.git)\.commit\(' 1 1
row attended-commit 'worktree\.CommitWithCommitter\(' 1 1
row worktree-push 'worktree\.Push\(' 1 1
row dispatch-push 'seam\.Push\(' 1 1
row dispatch-label 'seam\.CreateLabel\(' 1 1
row dispatch-view-pr 'seam\.ViewPR\(' 1 1
row dispatch-create-pr 'seam\.CreatePR\(' 1 1
row v3-put '\.PutVerbRequest\(' 1 1
row v3-consume '\.ConsumeVerbRequest\b' 1 1
if [ "$M" = M1 ]; then
  row card-link '\.LinkOperatorFinishCard\(' 0 0
  row card-read '\.OperatorFinishCard\(' 0 0
  row card-live-read '\.OperatorCardLive\(' 0 0
  row card-live-guard 'operatorCardLive\(' 0 0
else
  row card-link '\.LinkOperatorFinishCard\(' 0 0
  row card-read '\.OperatorFinishCard\(' 0 0
  row card-live-read '\.OperatorCardLive\(' 0 1
  row card-live-guard 'operatorCardLive\(' 0 2
fi
hooks=$(diff -ruN -x '*_test.go' "$B/cmd" "$H/cmd"; diff -ruN -x '*_test.go' "$B/host" "$H/host")
hook_n=$(printf '%s\n' "$hooks" | grep -E '^\+[^+]' | grep -vE '^\+\t(defer|go|return|if|for) ' | grep -cE '^\+(var [A-Za-z_]+ *=.*func|\t[A-Za-z_]+ +func\(|\t[A-Za-z_]+ += .*func)' || true)
ctl_n=$(printf '+var testSeam = func() {}\n' | grep -cE '^\+(var [A-Za-z_]+ *=.*func|\t[A-Za-z_]+ +func\(|\t[A-Za-z_]+ += .*func)' || true)
echo "CALLERS production-test-hooks added=$hook_n want=0 control=$ctl_n"
[ "$hook_n" = 0 ] && [ "$ctl_n" = 1 ] || fail=1
sites() (cd "$1" && find cmd host -name '*.go' ! -name '*_test.go' -print0 | xargs -0 grep -EH '(exec\.Command(Context)?|\.RunIsolated|context\.(Background|TODO|WithoutCancel))\(' | LC_ALL=C sort)
if diff -u <(sites "$B") <(sites "$H"); then echo SUBPROCESS_AND_CONTEXT_SITE_CENSUS_OK; else fail=1; fi
[ "$fail" -eq 0 ] || { echo CALLER_CENSUS_FAILED; exit 1; }
echo CALLER_CENSUS_OK
````

````bash commit-guards.sh
#!/bin/bash
# TREE LOGDIR. Commit-time whole-repo guards: whole host/verifygate and host/broker (one go test
# call, as the directive names it) compared by TEXT fail set with $STATE/base, plus the broker
# subprocess-site test by name. COMMIT_GUARDS_OK last.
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
rc=0
(cd "$T" && python3 "$TOOLS/bounded.py" 1500 go test -count=1 -timeout 20m ./host/verifygate/ ./host/broker/) > "$L/guards.raw" 2>&1 || rc=$?
python3 "$TOOLS/failset.py" "$L/guards.raw" "$rc" host/verifygate host/broker > "$L/guards.fails" || { echo "INSTRUMENT FAILURE guards"; exit 2; }
cat "$STATE/base/verifygate-plain.fails" "$STATE/base/broker-plain.fails" 2>/dev/null | sort -u > "$L/base.fails"
new=$(comm -13 "$L/base.fails" <(sort -u "$L/guards.fails"))
if [ -n "$new" ]; then echo "COMMIT_GUARDS NEW FAIL SET: $new (load-sensitive list: attribute before retrying)"; exit 1; fi
src=0
(cd "$T" && go test -count=1 -timeout 10m -run "^($BROKER_SUBPROCESS)\$" ./host/broker/) > "$L/subprocess.raw" 2>&1 || src=$?
[ "$src" -eq 0 ] || { echo "COMMIT_GUARDS subprocess-site test rc=$src"; exit 1; }
echo "COMMIT_GUARDS_OK"
````

````bash named-mutants.sh
#!/bin/bash
# TREE LOGDIR M1|M2 [IDFILE]. Runs every named mutant of milestone <= M on a private copy of TREE.
# One "<id> KILLED|SURVIVED|EQUIVALENT-PROVEN|... <test>" line per id, UNEXPECTED <n>, ALL_DONE last.
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
T=$(cd "$1" && pwd -P) || exit 2
LOG=$2 M=$3 IDS=${4:-"$TOOLS/named-mutant-ids.txt"}
case "$M" in M1) want='M1';; M2) want='M1|M2';; *) exit 2;; esac
mkdir -p "$LOG" "$TOOLS/iso" || exit 2
W=$(mktemp -d "$TOOLS/iso/mutant-tree.XXXXXX") || exit 2
cp -R "$T/." "$W/" || exit 2
grep -E "^[^#[:space:]]+[[:space:]]+($want)\$" "$IDS" | awk '{print $1}' > "$LOG/ids"
grep -E '^[^#[:space:]]+[[:space:]]+M[0-9]+$' "$IDS" | grep -Ev "[[:space:]]($want)\$" | awk '{print $1" SKIPPED (later milestone)"}'
NO_ALL_DONE=1 python3 "$TOOLS/mutate.py" "$W" "$TOOLS/mutants.json" "$LOG/ids" "$LOG"
rc=$?
cmp -s <(cd "$T" && find . -type f -name '*.go' -o -type f -name '*.js' | sort | xargs shasum -a 256) \
       <(cd "$W" && find . -type f -name '*.go' -o -type f -name '*.js' | sort | xargs shasum -a 256) \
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
Each mutant edits exact old->new text (occurrence-checked) in TREE, runs the named Go test
function under an isolated state dir, restores the file byte-identically, and classifies:
KILLED (required subtest failed), WRONG-ROW (package failed elsewhere: not a kill),
SURVIVED, NOT-A-MUTANT (does not compile or edit anchor missing)."""
import json, os, re, subprocess, sys, tempfile
from pathlib import Path

def classify(text, rc, test, sub):
    if re.search(r"\[build failed\]|\[setup failed\]|cannot use|undefined:|declared and not used", text):
        return "NOT-A-MUTANT"
    if re.search(r"panic: test timed out|BOUND EXCEEDED", text):
        return "INSTRUMENT-FAILURE"
    if rc == 0:
        return "SURVIVED"
    want = "--- FAIL: " + test + ("/" + sub if sub else "") + " ("
    return "KILLED" if want in text else "WRONG-ROW"

def control():
    k = classify("--- FAIL: TestX/a (0.00s)\nFAIL\n", 1, "TestX", "a")
    s = classify("ok\n", 0, "TestX", "a")
    w = classify("--- FAIL: TestX/b (0.00s)\nFAIL\n", 1, "TestX", "a")
    if (k, s, w) != ("KILLED", "SURVIVED", "WRONG-ROW"):
        sys.exit("INSTRUMENT FAILURE: classifier control did not fire")
    print("MUTANT_PARSER_CONTROL KILLED SURVIVED WRONG-ROW", flush=True)

def main():
    tree, spec, idfile, logdir = sys.argv[1:5]
    control()
    tree, logdir = Path(tree), Path(logdir)
    logdir.mkdir(parents=True, exist_ok=True)
    mutants = {m["id"]: m for m in json.loads(Path(spec).read_text())}
    ids = [l.split()[0] for l in Path(idfile).read_text().splitlines() if l.strip() and not l.startswith("#")]
    state = Path(__file__).resolve().parent / "iso"
    bad = 0
    for mid in ids:
        m = mutants[mid]
        edits = m.get("edits") or [m]
        if "double" in m:
            edits = [mutants[x] for x in m["double"]]
        saved = {}
        ok = True
        for e in edits:
            p = tree / e["path"]
            if p not in saved:
                saved[p] = p.read_bytes()
            s = p.read_text()
            if s.count(e["old"]) != 1:
                ok = False
                break
            p.write_text(s.replace(e["old"], e["new"]))
        try:
            if not ok:
                verdict, text = "NOT-A-MUTANT", "anchor count != 1"
            else:
                env = dict(os.environ)
                env["AILANG_STATE_DIR"] = tempfile.mkdtemp(dir=state, prefix="mst.")
                env["AILANG_CACHE_DIR"] = tempfile.mkdtemp(dir=state, prefix="mca.")
                env.update(m.get("env", {}))
                cmd = ["go", "test", "-count=1", "-timeout", "10m", "-run", "^" + m["test"] + "$", "-v", "./" + m["package"] + "/"]
                p = subprocess.run([sys.executable, str(Path(__file__).with_name("bounded.py")), "660"] + cmd,
                                   cwd=tree, env=env, capture_output=True, text=True)
                text, rc = p.stdout + p.stderr, p.returncode
                verdict = classify(text, rc, m["test"], m.get("subtest", ""))
        finally:
            for p, b in saved.items():
                p.write_bytes(b)
        (logdir / (mid + ".log")).write_text(text)
        kind = m.get("kind", "kill")
        good = verdict in (("SURVIVED",) if kind == "live" else ("KILLED",))
        if kind == "equivalent-single":
            good = verdict == "SURVIVED"
        if kind == "sibling":
            good = verdict != "NOT-A-MUTANT"
        label = verdict
        if kind == "live" and verdict == "SURVIVED":
            label = "SURVIVED(must-live)"
        if "double" in m and verdict == "KILLED":
            label = "EQUIVALENT-PROVEN"
        bad += 0 if good else 1
        target = m["test"] + ("/" + m["subtest"] if m.get("subtest") else "")
        line = "%s %s %s" % (mid, label, target)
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

````json mutants.json
[
 {
  "id": "x10-status",
  "path": "cmd/ailang-worldd/operator_finish_runner.go",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "cli/beside-writer",
  "milestone": "M1",
  "old": "ro, err := store.OpenCredentialsReadOnly(runnerDB(c.Credentials))\n\tif err != nil {\n\t\treturn errOperatorFinishEligibility",
  "new": "ro, err := store.OpenCredentials(runnerDB(c.Credentials))\n\tif err != nil {\n\t\treturn errOperatorFinishEligibility"
 },
 {
  "id": "x10-catalogue",
  "path": "cmd/ailang-worldd/operator_finish_runner.go",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "catalogue/beside-writer",
  "milestone": "M1",
  "old": "ro, err := store.OpenCredentialsReadOnly(runnerDB(c.Credentials))\n\tif err != nil {\n\t\treturn catalogue",
  "new": "ro, err := store.OpenCredentials(runnerDB(c.Credentials))\n\tif err != nil {\n\t\treturn catalogue"
 },
 {
  "id": "x4",
  "path": "cmd/ailang-worldd/operator_finish_runner.go",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "cli/lookup-error",
  "milestone": "M1",
  "old": "\tif err != nil || row.Kind != \"finish\" {\n\t\treturn store.ErrOperatorMissing\n\t}",
  "new": "\tif err != nil {\n\t\treturn err\n\t}\n\tif row.Kind != \"finish\" {\n\t\treturn store.ErrOperatorMissing\n\t}"
 },
 {
  "id": "x9-live",
  "path": "cmd/ailang-worldd/operator_finish_runner.go",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "",
  "kind": "live",
  "milestone": "M1",
  "old": "ctx, cancel := e.operatorContext(time.Second)\n\tdefer cancel()\n\trow, err := ro.OperatorAction(ctx, id, e.terminal.now())",
  "new": "ctx, cancel := e.operatorContext(2 * time.Second)\n\tdefer cancel()\n\trow, err := ro.OperatorAction(ctx, id, e.terminal.now())"
 },
 {
  "id": "x10-consume",
  "path": "cmd/ailang-worldd/operator_finish_runner.go",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "",
  "milestone": "M1",
  "old": "\tro, err := store.OpenCredentialsReadOnly(runnerDB(c.Credentials))\n\tif err != nil {\n\t\treturn err\n\t}\n\tdefer ro.Close()\n\trow, err := ro.NextOperatorFinish(",
  "new": "\tro, err := store.OpenCredentials(runnerDB(c.Credentials))\n\tif err != nil {\n\t\treturn err\n\t}\n\tdefer ro.Close()\n\trow, err := ro.NextOperatorFinish("
 },
 {
  "id": "s10-link-owner-empty",
  "path": "host/store/operator_finish_card.go",
  "old": "if owner == \"\" || !operatorLocalOID",
  "new": "if !operatorLocalOID",
  "package": "host/store",
  "test": "TestOperatorFinishCardLink",
  "subtest": "no-owner",
  "kind": "kill",
  "milestone": "M2"
 },
 {
  "id": "s10-link-sha-grammar",
  "path": "host/store/operator_finish_card.go",
  "old": "owner == \"\" || !operatorLocalOID.MatchString(card.SHA) || now",
  "new": "owner == \"\" || now",
  "package": "host/store",
  "test": "TestOperatorFinishCardLink",
  "subtest": "bad-sha",
  "kind": "kill",
  "milestone": "M2"
 },
 {
  "id": "s10-link-clock-behind",
  "path": "host/store/operator_finish_card.go",
  "old": "|| now < card.CreatedAt || now >= card.ExpiresAt",
  "new": "|| now >= card.ExpiresAt",
  "package": "host/store",
  "test": "TestOperatorFinishCardLink",
  "subtest": "clock-behind",
  "kind": "kill",
  "milestone": "M2"
 },
 {
  "id": "s10-link-expiry",
  "path": "host/store/operator_finish_card.go",
  "old": "now >= card.ExpiresAt {",
  "new": "now > card.ExpiresAt {",
  "package": "host/store",
  "test": "TestOperatorFinishCardLink",
  "subtest": "expired",
  "kind": "kill",
  "milestone": "M2"
 },
 {
  "id": "s10-link-select-digest",
  "path": "host/store/operator_finish_card.go",
  "old": "WHERE id=? AND digest=? AND generation=? AND owner=?\n\t\tAND kind='finish'",
  "new": "WHERE id=? AND ? IS NOT NULL AND generation=? AND owner=?\n\t\tAND kind='finish'",
  "package": "host/store",
  "test": "TestOperatorFinishCardLink",
  "subtest": "digest",
  "kind": "kill",
  "milestone": "M2"
 },
 {
  "id": "s10-link-select-generation",
  "path": "host/store/operator_finish_card.go",
  "old": "WHERE id=? AND digest=? AND generation=? AND owner=?\n\t\tAND kind='finish'",
  "new": "WHERE id=? AND digest=? AND ? IS NOT NULL AND owner=?\n\t\tAND kind='finish'",
  "package": "host/store",
  "test": "TestOperatorFinishCardLink",
  "subtest": "generation",
  "kind": "kill",
  "milestone": "M2"
 },
 {
  "id": "s10-link-select-owner",
  "path": "host/store/operator_finish_card.go",
  "old": "WHERE id=? AND digest=? AND generation=? AND owner=?\n\t\tAND kind='finish'",
  "new": "WHERE id=? AND digest=? AND generation=? AND ? IS NOT NULL\n\t\tAND kind='finish'",
  "package": "host/store",
  "test": "TestOperatorFinishCardLink",
  "subtest": "owner",
  "kind": "kill",
  "milestone": "M2"
 },
 {
  "id": "s10-link-select-kind",
  "path": "host/store/operator_finish_card.go",
  "old": "AND kind='finish' AND state IN ('claimed','running') AND v3_id IS NULL`",
  "new": "AND state IN ('claimed','running') AND v3_id IS NULL`",
  "package": "host/store",
  "test": "TestOperatorFinishCardLink",
  "subtest": "kind",
  "kind": "kill",
  "milestone": "M2"
 },
 {
  "id": "s10-link-select-state",
  "path": "host/store/operator_finish_card.go",
  "old": "AND kind='finish' AND state IN ('claimed','running') AND v3_id IS NULL`",
  "new": "AND kind='finish' AND v3_id IS NULL`",
  "package": "host/store",
  "test": "TestOperatorFinishCardLink",
  "subtest": "state",
  "kind": "kill",
  "milestone": "M2"
 },
 {
  "id": "s10-link-select-v3",
  "path": "host/store/operator_finish_card.go",
  "old": "AND kind='finish' AND state IN ('claimed','running') AND v3_id IS NULL`",
  "new": "AND kind='finish' AND state IN ('claimed','running')`",
  "package": "host/store",
  "test": "TestOperatorFinishCardLink",
  "subtest": "already-linked",
  "kind": "kill",
  "milestone": "M2"
 },
 {
  "id": "s10-link-grammar",
  "path": "host/store/operator_finish_card.go",
  "old": "\tif err := checkVerbRequestRow(card.Row(episode)); err != nil {\n\t\treturn err\n\t}\n",
  "new": "",
  "package": "host/store",
  "test": "TestOperatorFinishCardLink",
  "subtest": "bytes-digest",
  "kind": "kill",
  "milestone": "M2"
 },
 {
  "id": "s10-link-commit-state",
  "path": "host/store/operator_finish_card.go",
  "old": "commit.State != OperatorLocalCommitDone || commit.SHA",
  "new": "commit.SHA",
  "package": "host/store",
  "test": "TestOperatorFinishCardLink",
  "subtest": "commit-failed",
  "kind": "kill",
  "milestone": "M2"
 },
 {
  "id": "s10-link-commit-sha",
  "path": "host/store/operator_finish_card.go",
  "old": "commit.State != OperatorLocalCommitDone || commit.SHA != card.SHA {",
  "new": "commit.State != OperatorLocalCommitDone {",
  "package": "host/store",
  "test": "TestOperatorFinishCardLink",
  "subtest": "other-sha",
  "kind": "kill",
  "milestone": "M2"
 },
 {
  "id": "s10-link-commit-decode",
  "path": "host/store/operator_finish_card.go",
  "old": "if err != nil || json.Unmarshal(raw, &commit) != nil || commit.State",
  "new": "if err != nil || json.Unmarshal(raw, &commit) != nil && false || commit.State",
  "package": "host/store",
  "test": "TestOperatorFinishCardLink",
  "subtest": "commit-reserved",
  "kind": "equivalent-single",
  "milestone": "M2"
 },
 {
  "id": "s10-link-insert",
  "path": "host/store/operator_finish_card.go",
  "old": "VALUES ('v3-card', ?, ?, 'observed', 1, ?, ?, ?)`, card.Request, cas.ID, owner, now, receipt); err != nil {",
  "new": "VALUES ('v3-card', ?, ?, 'observed', 1, ?, ?, ?)`, card.Request, cas.ID, owner, now, receipt); err == nil {",
  "package": "host/store",
  "test": "TestOperatorFinishCardLink",
  "subtest": "linked",
  "kind": "kill",
  "milestone": "M2"
 },
 {
  "id": "s10-link-update-state",
  "path": "host/store/operator_finish_card.go",
  "old": "SET state='awaiting-pr-confirmation', v3_id=?",
  "new": "SET state='running', v3_id=?",
  "package": "host/store",
  "test": "TestOperatorFinishCardLink",
  "subtest": "linked",
  "kind": "kill",
  "milestone": "M2"
 },
 {
  "id": "s10-link-generation",
  "path": "host/store/operator_finish_card.go",
  "old": "v3_id=?, generation=generation+1\n\t\tWHERE id=?`",
  "new": "v3_id=?\n\t\tWHERE id=?`",
  "package": "host/store",
  "test": "TestOperatorFinishCardLink",
  "subtest": "linked",
  "kind": "kill",
  "milestone": "M2"
 },
 {
  "id": "s10-card-read-state",
  "path": "host/store/operator_finish_card.go",
  "old": "AND a.generation=? AND a.state='awaiting-pr-confirmation'`",
  "new": "AND a.generation=?`",
  "package": "host/store",
  "test": "TestOperatorFinishCardLink",
  "subtest": "linked",
  "kind": "kill",
  "milestone": "M2"
 },
 {
  "id": "s10-card-read-identity",
  "path": "host/store/operator_finish_card.go",
  "old": "AND s.identity=a.v3_id AND s.owner=a.owner",
  "new": "AND s.owner=a.owner",
  "package": "host/store",
  "test": "TestOperatorFinishCardLink",
  "subtest": "linked",
  "kind": "kill",
  "milestone": "M2"
 },
 {
  "id": "s10-card-read-owner",
  "path": "host/store/operator_finish_card.go",
  "old": "AND s.identity=a.v3_id AND s.owner=a.owner",
  "new": "AND s.identity=a.v3_id",
  "package": "host/store",
  "test": "TestOperatorFinishCardLink",
  "subtest": "linked",
  "kind": "kill",
  "milestone": "M2"
 },
 {
  "id": "s10-card-read-generation",
  "path": "host/store/operator_finish_card.go",
  "old": "WHERE a.id=? AND a.digest=? AND a.generation=? AND a.state",
  "new": "WHERE a.id=? AND a.digest=? AND ? IS NOT NULL AND a.state",
  "package": "host/store",
  "test": "TestOperatorFinishCardLink",
  "subtest": "linked",
  "kind": "kill",
  "milestone": "M2"
 },
 {
  "id": "s10-card-read-request",
  "path": "host/store/operator_finish_card.go",
  "old": "|| card.Request != linked {",
  "new": "{",
  "package": "host/store",
  "test": "TestOperatorFinishCardLink",
  "subtest": "linked",
  "kind": "kill",
  "milestone": "M2"
 },
 {
  "id": "s10-live-state",
  "path": "host/store/operator_finish_card.go",
  "old": "count(CASE WHEN a.state='awaiting-pr-confirmation' AND a.v3_id=s.identity",
  "new": "count(CASE WHEN a.v3_id=s.identity",
  "package": "host/store",
  "test": "TestOperatorFinishLinkedCard",
  "subtest": "uncertain",
  "kind": "kill",
  "milestone": "M2"
 },
 {
  "id": "s10-live-v3",
  "path": "host/store/operator_finish_card.go",
  "old": "WHEN a.state='awaiting-pr-confirmation' AND a.v3_id=s.identity\n\t\tAND a.owner=s.owner",
  "new": "WHEN a.state='awaiting-pr-confirmation'\n\t\tAND a.owner=s.owner",
  "package": "host/store",
  "test": "TestOperatorFinishLinkedCard",
  "subtest": "relinked",
  "kind": "kill",
  "milestone": "M2"
 },
 {
  "id": "s10-live-owner",
  "path": "host/store/operator_finish_card.go",
  "old": "\n\t\tAND a.owner=s.owner THEN 1 END)",
  "new": "\n\t\tTHEN 1 END)",
  "package": "host/store",
  "test": "TestOperatorFinishLinkedCard",
  "subtest": "replaced-owner",
  "kind": "kill",
  "milestone": "M2"
 },
 {
  "id": "s10-live-linked",
  "path": "host/store/operator_finish_card.go",
  "old": "if linked != 0 && live != 1 {",
  "new": "if live != 1 {",
  "package": "host/store",
  "test": "TestOperatorFinishLinkedCard",
  "subtest": "live",
  "kind": "kill",
  "milestone": "M2"
 },
 {
  "id": "s10-live-count",
  "path": "host/store/operator_finish_card.go",
  "old": "if linked != 0 && live != 1 {",
  "new": "if linked != 0 && live < 0 {",
  "package": "host/store",
  "test": "TestOperatorFinishLinkedCard",
  "subtest": "cancelled",
  "kind": "kill",
  "milestone": "M2"
 },
 {
  "id": "s10-live-version",
  "path": "host/store/operator_finish_card.go",
  "old": "\tif c.version < 10 {\n\t\treturn nil\n\t}\n\treturn operatorCardLive",
  "new": "\treturn operatorCardLive",
  "package": "host/store",
  "test": "TestOperatorFinishLinkedCardSchema9",
  "subtest": "",
  "kind": "kill",
  "milestone": "M2"
 },
 {
  "id": "s10-consume-version",
  "path": "host/store/verb_requests.go",
  "old": "if c.version >= 10 { // a schema-9",
  "new": "if true { // a schema-9",
  "package": "host/store",
  "test": "TestOperatorFinishLinkedCardSchema9",
  "subtest": "",
  "kind": "kill",
  "milestone": "M2"
 },
 {
  "id": "s10-consume-call",
  "path": "host/store/verb_requests.go",
  "old": "\t\tif err := operatorCardLive(ctx, tx, id); err != nil {\n\t\t\treturn err\n\t\t}\n",
  "new": "",
  "package": "host/store",
  "test": "TestOperatorFinishLinkedCard",
  "subtest": "cancelled",
  "kind": "kill",
  "milestone": "M2"
 },
 {
  "id": "s10-c8b-call",
  "path": "host/daemon/surface_confirm.go",
  "old": "if err := ro.OperatorCardLive(ctx, id); err != nil {",
  "new": "if err := error(nil); err != nil {",
  "package": "host/daemon",
  "test": "TestOperatorFinishLinkedCard",
  "subtest": "cancelled",
  "kind": "kill",
  "milestone": "M2"
 },
 {
  "id": "s10-c8b-store-error",
  "path": "host/daemon/surface_confirm.go",
  "old": "\t\t} else {\n\t\t\td.confirmStoreError(w, r, err)\n\t\t}\n\t\treturn\n\t}\n\tif body.Digest",
  "new": "\t\t\treturn\n\t\t}\n\t}\n\tif body.Digest",
  "package": "host/daemon",
  "test": "TestOperatorFinishLinkedCard",
  "subtest": "store-error",
  "kind": "kill",
  "milestone": "M2"
 },
 {
  "id": "s10-c8b-class",
  "path": "host/daemon/surface_confirm.go",
  "old": "\t\tif errors.Is(err, store.ErrOperatorCardUnlinked) {\n\t\t\twriteApprovalRefusal(w, http.StatusConflict",
  "new": "\t\tif false {\n\t\t\twriteApprovalRefusal(w, http.StatusConflict",
  "package": "host/daemon",
  "test": "TestOperatorFinishLinkedCard",
  "subtest": "cancelled",
  "kind": "kill",
  "milestone": "M2"
 },
 {
  "id": "s10-consume-refusal-map",
  "path": "host/daemon/surface_confirm.go",
  "old": ", errors.Is(err, store.ErrOperatorCardUnlinked):",
  "new": ":",
  "package": "host/daemon",
  "test": "TestOperatorFinishLinkedCard",
  "subtest": "cancelled-before-consume",
  "kind": "kill",
  "milestone": "M2"
 },
 {
  "id": "s10-c8b-live",
  "path": "host/daemon/surface_confirm.go",
  "old": "\"Conflict\", \"request \"+id+\" belongs to a World app finish that no longer awaits it; open the finish action for its state\")",
  "new": "\"Conflict\", \"request \"+id+\" belongs to a World app finish that no longer awaits it; open the finish action for its state \")",
  "package": "host/daemon",
  "test": "TestOperatorFinishLinkedCard",
  "subtest": "",
  "kind": "live",
  "milestone": "M2"
 },
 {
  "id": "s10-link-commit-decode-sibling-state",
  "path": "host/store/operator_finish_card.go",
  "old": "commit.State != OperatorLocalCommitDone || commit.SHA != card.SHA {",
  "new": "commit.SHA != card.SHA {",
  "package": "host/store",
  "test": "TestOperatorFinishCardLink",
  "subtest": "commit-reserved",
  "kind": "sibling",
  "milestone": "M2"
 },
 {
  "id": "triple-s10-link-commit-decode",
  "double": [
   "s10-link-commit-decode",
   "s10-link-commit-decode-sibling-state",
   "s10-link-commit-decode-sibling-sha"
  ],
  "package": "host/store",
  "test": "TestOperatorFinishCardLink",
  "subtest": "commit-reserved",
  "milestone": "M2"
 },
 {
  "id": "s10-link-commit-decode-sibling-sha",
  "path": "host/store/operator_finish_card.go",
  "old": "\tvar commit OperatorFinishLocalCommit\n",
  "new": "\tvar commit OperatorFinishLocalCommit\n\tcommit.SHA = card.SHA\n",
  "package": "host/store",
  "test": "TestOperatorFinishCardLink",
  "subtest": "commit-reserved",
  "kind": "equivalent-single",
  "milestone": "M2"
 },
 {
  "id": "C-01",
  "path": "host/surfacepage/app/app.js",
  "old": "review: p => fx.act.review(p, current) });",
  "new": "review: p => fx.act.review(p, () => true) });",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorStartWalkthroughInChrome",
  "subtest": "",
  "env": {
   "WORLD_CHROME": "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
   "WORLD_REQUIRE_PASSKEY_BROWSER": "1"
  },
  "milestone": "M1",
  "source": "judge-447 C-01-review-live"
 },
 {
  "id": "C-02",
  "path": "host/surfacepage/app/app.js",
  "old": "body: draft?.body ?? panel.body",
  "new": "body: panel.body",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorStartWalkthroughInChrome",
  "subtest": "",
  "env": {
   "WORLD_CHROME": "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
   "WORLD_REQUIRE_PASSKEY_BROWSER": "1"
  },
  "milestone": "M1",
  "source": "judge-447 C-02-draftbody"
 },
 {
  "id": "C-09",
  "path": "host/surfacepage/app/app.js",
  "old": "  const outstandingOperatorRequest = operatorDraft(operatorStorage);\n  if (outstandingOperatorRequest) {\n    const turn = barTurn;",
  "new": "  const outstandingOperatorRequest = operatorDraft(operatorStorage);\n  if (outstandingOperatorRequest) {\n    const turn = barTurn; setTimeout(()=>document.getElementById('operator-request').click(),300);",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorStartWalkthroughInChrome",
  "subtest": "",
  "env": {
   "WORLD_CHROME": "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
   "WORLD_REQUIRE_PASSKEY_BROWSER": "1"
  },
  "milestone": "M1",
  "source": "judge-447 C-09-autoreq"
 },
 {
  "id": "C-10",
  "path": "host/surfacepage/operator/card.js",
  "old": "  buttons();\n  $('operator-title').focus();",
  "new": "  buttons();\n  if (ceremony) setTimeout(()=>$('operator-sign').click(),300);\n  $('operator-title').focus();",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorStartWalkthroughInChrome",
  "subtest": "",
  "env": {
   "WORLD_CHROME": "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
   "WORLD_REQUIRE_PASSKEY_BROWSER": "1"
  },
  "milestone": "M1",
  "source": "judge-447 C-10-card-autoconfirm"
 },
 {
  "id": "C-10b",
  "path": "host/surfacepage/operator/card.js",
  "old": "  buttons();\n  $('operator-title').focus();",
  "new": "  buttons();\n  if (ceremony) setTimeout(()=>$('operator-key').click(),400);\n  $('operator-title').focus();",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorStartWalkthroughInChrome",
  "subtest": "",
  "env": {
   "WORLD_CHROME": "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
   "WORLD_REQUIRE_PASSKEY_BROWSER": "1"
  },
  "milestone": "M1",
  "source": "judge-447 C-10b-card-autopasskey"
 },
 {
  "id": "C-live-copy",
  "path": "host/surfacepage/app/app.js",
  "old": "label.textContent = 'Task (1\u20138192 UTF-8 bytes)';",
  "new": "label.textContent = 'Task (1\u20138192 UTF-8 bytes) ';",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorStartWalkthroughInChrome",
  "subtest": "",
  "env": {
   "WORLD_CHROME": "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
   "WORLD_REQUIRE_PASSKEY_BROWSER": "1"
  },
  "kind": "live",
  "milestone": "M1"
 }
]
````

````text changed-M1
cmd/ailang-worldd/operator_browser_chrome_test.go
cmd/ailang-worldd/operator_finish_route_test.go
````

````text changed-M2
cmd/ailang-worldd/operator_browser_chrome_test.go
cmd/ailang-worldd/operator_finish_route_test.go
host/daemon/surface_confirm.go
host/daemon/surface_operator_card_test.go
host/store/operator_finish_card.go
host/store/operator_finish_card_test.go
host/store/verb_requests.go
````

````text named-mutant-ids.txt
x10-status M1
x10-catalogue M1
x4 M1
x9-live M1
x10-consume M1
s10-link-owner-empty M2
s10-link-sha-grammar M2
s10-link-clock-behind M2
s10-link-expiry M2
s10-link-select-digest M2
s10-link-select-generation M2
s10-link-select-owner M2
s10-link-select-kind M2
s10-link-select-state M2
s10-link-select-v3 M2
s10-link-grammar M2
s10-link-commit-state M2
s10-link-commit-sha M2
s10-link-commit-decode M2
s10-link-insert M2
s10-link-update-state M2
s10-link-generation M2
s10-card-read-state M2
s10-card-read-identity M2
s10-card-read-owner M2
s10-card-read-generation M2
s10-card-read-request M2
s10-live-state M2
s10-live-v3 M2
s10-live-owner M2
s10-live-linked M2
s10-live-count M2
s10-live-version M2
s10-consume-version M2
s10-consume-call M2
s10-c8b-call M2
s10-c8b-store-error M2
s10-c8b-class M2
s10-consume-refusal-map M2
s10-c8b-live M2
s10-link-commit-decode-sibling-state M2
triple-s10-link-commit-decode M2
s10-link-commit-decode-sibling-sha M2
C-01 M1
C-02 M1
C-09 M1
C-10 M1
C-10b M1
C-live-copy M1
````

## 7. Executor and snapshot contract

The executor (`claude:claude-haiku-5-5`) runs the `bash apply` fence below **verbatim** from the sprint worktree, and nothing else. The worktree starts at base `3f75717b` with only the two plan files untracked.

The block works through these steps:

1. It extracts the tool fences into `$STATE/exec-tools` and exports the base into `exec-tools/base-tree` with a read-only `git archive`.
2. For each milestone in order, it extracts that milestone's `diff` fence. It runs a dry run, which must print no offset, fuzz or reject. It applies the patch with `/usr/bin/patch -p1 -E` and prints `APPLY_OK <M>`.
3. It runs `accept.sh <worktree> <M> fast`, which prints `ACCEPT_OK <M> fast`.
4. It writes the cumulative snapshot, which prints `SNAPSHOT_OK <M>`.
5. It ends with `FINAL_APPLY_RC 0`.

Any failure exits non-zero before the final marker. The executor never commits, stages, pushes or edits any file by hand. It reports the printed markers and the exit code.

The snapshots sit at `$STATE/snap/M1` and `$STATE/snap/M2`. Each is cumulative against the full base SHA, holding every added or changed file (repo-relative) plus `DELETED`, `STATUS` and `MANIFEST.sha256`. Both plan files and `.git` are excluded.

| Snapshot | STATUS entries | DELETED | MANIFEST entries |
|---|---:|---:|---:|
| M1 | 2 | 0 | 2 |
| M2 | 7 | 0 | 7 |

The controller owns every Git write. It passes `commit-M1`, then `commit-M2`, to `$STATE/commit_ms.sh <M> <msgfile> <test-cmd…>`. Each fence is one test command with every environment variable it needs and the named tests, including the stem-matched ones. No fence runs whole `cmd/ailang-worldd` or `host/daemon`. The last milestone's command carries `go test -count=1 -timeout 20m ./host/verifygate/ ./host/broker/` through `commit-guards.sh`. To land M1 alone, set `PLAN_LAST_MILESTONE=M1`.

Verbatim `/bin/bash` 3.2 execution of the block in rehearsal mode on a fresh `git archive` export under `$S/rt-apply` printed:

````text
APPLY_OK M1
ACCEPT_OK M1 fast
SNAPSHOT_FILES M1 status=2 deleted=0 manifest=2
SNAPSHOT_OK M1
ROUNDTRIP_DIFF_OK M1 cmd
ROUNDTRIP_DIFF_OK M1 host
ROUNDTRIP_DIFF_OK M1 docs
ROUNDTRIP_ABSENT M1 app
ROUNDTRIP_DIFF_OK M1 unfiltered
APPLY_OK M2
ACCEPT_OK M2 fast
SNAPSHOT_FILES M2 status=7 deleted=0 manifest=7
SNAPSHOT_OK M2
ROUNDTRIP_DIFF_OK M2 cmd
ROUNDTRIP_DIFF_OK M2 host
ROUNDTRIP_DIFF_OK M2 docs
ROUNDTRIP_ABSENT M2 app
ROUNDTRIP_DIFF_OK M2 unfiltered
FINAL_APPLY_RC 0
````

````bash commit-M1
export AILANG_BIN="$HOME/.pinned-ailang/ailang" WORLD_REQUIRE_SSH_KEYGEN=1
export WORLD_EXEC_NODE=/opt/homebrew/bin/node WORLD_TOOL_AILANG_BIN="$HOME/.pinned-ailang-tools/v0.54.15/ailang"
S="$HOME/.ailang/state/world-iter452/plan-scratch"
/bin/bash "$S/accept.sh" "$PWD" M1 outside &&
  /bin/bash "$S/accept.sh" "$PWD" M1 outside-1777 &&
  WORLD_CHROME="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" WORLD_REQUIRE_PASSKEY_BROWSER=1 \
    go test -count=1 -timeout 8m -run '^(TestOperatorStartWalkthroughInChrome|TestOperatorFakePresetEligibility)$' ./cmd/ailang-worldd/ &&
  go test -count=1 -timeout 10m -run '^TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential$' ./host/broker/
````

````bash commit-M2
export AILANG_BIN="$HOME/.pinned-ailang/ailang" WORLD_REQUIRE_SSH_KEYGEN=1
export WORLD_EXEC_NODE=/opt/homebrew/bin/node WORLD_TOOL_AILANG_BIN="$HOME/.pinned-ailang-tools/v0.54.15/ailang"
S="$HOME/.ailang/state/world-iter452/plan-scratch"
/bin/bash "$S/accept.sh" "$PWD" M2 outside &&
  /bin/bash "$S/accept.sh" "$PWD" M2 outside-1777 &&
  WORLD_CHROME="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" WORLD_REQUIRE_PASSKEY_BROWSER=1 \
    go test -count=1 -timeout 8m -run '^(TestOperatorStartWalkthroughInChrome|TestOperatorFakePresetEligibility)$' ./cmd/ailang-worldd/ &&
  /bin/bash "$S/commit-guards.sh" "$PWD" "$S/commit-guards-M2-$(date +%s)"
````

````bash apply
(
set -euo pipefail
export GIT_OPTIONAL_LOCKS=0
B=3f75717b33c1330d744ff830320d79e962476897
WT=/Users/voightkampff/dev/sunholo-data/.wt-world-iter452-row243-v4s10
STATE="$HOME/.ailang/state/world-iter452"
S="$STATE/plan-scratch"
PLAN="$WT/design_docs/planned/w-world-address-bar-verbs-v4s10-sprint-plan.md"
MODE=${PLAN_APPLY_MODE:-executor}
LAST=${PLAN_LAST_MILESTONE:-M2}
case "$LAST" in M1|M2) ;; *) exit 2;; esac
case "$MODE" in
  rehearsal)
    R="$S/rt-apply"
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
    TOOLS="$STATE/exec-tools"
    rm -rf "$TOOLS"
    mkdir -p "$TOOLS"
    test "$(git -C "$T" rev-parse HEAD)" = "$B"
    test -z "$(git -C "$T" status --porcelain -- cmd host docs app)"
    SNAPROOT="$STATE/snap"
    ;;
  *) exit 2;;
esac
fence() {
  awk -v label="$1" '$0 == "````" label {p=1; next} p && $0 == "````" {exit} p' "$PLAN" > "$2"
  test -s "$2"
}
for name in accept.sh gates.sh snapshot.sh env.sh selectors.sh callers.sh outside.sh commit-guards.sh named-mutants.sh; do
  fence "bash $name" "$TOOLS/$name"
done
for name in bounded.py failset.py mutate.py; do
  fence "python $name" "$TOOLS/$name"
done
fence 'json mutants.json' "$TOOLS/mutants.json"
for name in changed-M1 changed-M2 named-mutant-ids.txt; do
  fence "text $name" "$TOOLS/$name"
done
mkdir "$TOOLS/base-tree"
git -C "$WT" archive "$B" | tar -x -C "$TOOLS/base-tree"
for M in M1 M2; do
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

## 8. S10b — the remainder (not compiled in this run)

S10b is the runner half of design §4.3 F1 steps 3–4 and the §5.4/§5.6 rows that need it. It builds only on M2's record and gate. None of it was compiled here (§0), so it carries **no** Appendix P patch and no measured size. The design's own S10 estimate leaves about 820 raw lines after M1/M2, which the next planner re-measures. Ordered:

1. **Issuance (activates M2).** After `runEpisodeFinishWithPrep` observes `local-commit-done`, the runner builds the canonical V3 request.
   - It uses the actual commit SHA, the body rendered from the journal receipts, the scope with the probe's label observation, the pinned committer and the protected paths. §1.5 1, 2 and 4 must be settled with tests first.
   - It calls `LinkOperatorFinishCard`, then makes the **one** new production `PutVerbRequest` call with `card.Row(episode)` bytes. Census: `v3-put` 1→2, `card-link` 0→1.
   - Rows: `TestOperatorFinishCardWriteRefusal` (prompt too large, entropy failure, busy store, V3 cap 16) keeps the commit and the awaiting record.
2. **Restart windows.** A new bounded selector (§1.5 3) covers owned committed actions with no card, and awaiting actions with no V3 row.
   - An absent row is re-put from the frozen bytes only while the card is fresh and nothing superseded it. An expired or superseded card needs fresh review. The id and challenge are never rotated, and nothing is read back from the served row.
   - Row: `TestOperatorFinishCardRestart`.
3. **Read-back and own bytes.** `pollVerbRequest`, `authority.RecheckVerb` and `readBackFinishDecision` run with the runner's frozen digest, challenge and expiry, read through `OperatorFinishCard`.
   - Rows: `TestOperatorFinishCardRefusal` (missing, superseded, expired or revoked card, or a failed read), `TestOperatorFinishRejectReuse` (no `finishReusableApproval` import) and `TestOperatorFinishOwnBytes`.
4. **Pre-dispatch fence (F6)** before any remote effect: changed HEAD, remote, body, title or branch target keeps the commit and asks for fresh review.
   - Row: `TestOperatorFinishPreDispatchFence`. It stops before push. Push, label, PR, record, detach and revoke stay in S11.
5. **Linked card in Chrome.** The browser leg adds the V3 card as a second key gesture on the one stable action URL, with expiry. It also covers judge-447 C-01's on-page form: a finish review panel has no task field, so `go()` keeps it on a newer Enter (`app.js:3502`).
   - QUICKSTART gains the linked-card walkthrough, run as printed.

**PENDING — the next planner measures:** the S10b sizes and gates above. Start from `git diff -M --numstat <S10 merge> HEAD -- cmd host docs app` on compiled stages.

## Appendix P. Compiled patches

Generated last from the compiled, vetted, gofmt-clean, green stages `$S/st-M1` and `$S/st-M2`. Each patch is incremental: M1 against the base export, M2 against M1. Both round-trip byte-identically onto a fresh export (§7 receipt).

### M1 — carried findings x10, x4 and judge-447 C-01/C-02/C-09/C-10/C-10b (test-only)

````diff M1
--- a/cmd/ailang-worldd/operator_browser_chrome_test.go
+++ b/cmd/ailang-worldd/operator_browser_chrome_test.go
@@ -180,6 +180,13 @@
 		wait(fmt.Sprintf(`(() => { const e=document.getElementById('addr'); e.focus(); e.value=%q; return document.activeElement===e; })()`, line))
 		key("Enter")
 	}
+	// settle holds a condition across a fixed observation window, so a delayed
+	// automatic action shows as a changed page or a new count.
+	settle := func(js string) {
+		t.Helper()
+		wait(`(window.__settled=false, setTimeout(() => { window.__settled=true }, 1000), true)`)
+		wait(`window.__settled===true && (` + js + `)`)
+	}
 	counts := func(want [4]int) {
 		t.Helper()
 		var got [4]int
@@ -242,8 +249,15 @@
 	counts([4]int{1, 0, 0, 1})
 	open("/surface")
 	wait(`document.activeElement?.id==='operator-request' && document.getElementById('operator-request').textContent==='Reconnect' && document.getElementById('operator-task').readOnly`)
+	// judge-447 C-09: nothing but the operator's tap may act on a reloaded draft.
+	settle(`document.activeElement?.id==='operator-request' && document.getElementById('operator-request').textContent==='Reconnect' &&
+   location.pathname==='/surface' && document.getElementById('operator-request-info').textContent===''`)
+	counts([4]int{1, 0, 0, 1})
 	tap("operator-request")
 	wait(`document.activeElement?.id==='operator-title' && document.getElementById('operator-key')?.disabled===false && !document.getElementById('operator-controls').hidden`)
+	// judge-447 C-10/C-10b: the reopened card neither signs nor asks the passkey without a tap.
+	settle(`document.activeElement?.id==='operator-title' && document.getElementById('operator-answer').textContent==='' &&
+   !document.getElementById('operator-key').disabled && !document.getElementById('operator-sign').disabled && !(window.__gets||[]).length`)
 	counts([4]int{1, 0, 0, 1})
 	ctx := activationTestContext(t)
 	ro, err := store.OpenCredentialsReadOnly(c.Credentials)
@@ -385,5 +399,30 @@
 	}
 	tap("operator-back")
 	wait(`location.pathname==='/surface' && !location.search && !location.hash && Boolean(document.getElementById('addr'))`)
+	// judge-447 C-01/C-02 execute the served app.js in Chrome: its pure part is exported when
+	// module exists. A review keeps only its own Enter's liveness, and a Reconnect stores the
+	// reviewed draft body rather than a later panel's.
+	wait(`(window.module={exports:{}}, document.head.append(Object.assign(document.createElement('script'),
+   {src: '/surface/app.js', onload: () => { window.__pure=window.module.exports; }})), true)`)
+	wait(`Boolean(window.__pure?.goWith && window.__pure?.operatorRequestControl)`)
+	wait(`(() => {
+  const W=window.__pure, argv=['ailang-worldd','episode','start','ep','--preset','p','--launch','--headless'];
+  let first, live;
+  const fx=(ask, review) => ({ask, out() {}, address() {}, act: {review, say() {}, retry() {}, clear() {}, panel() {}, assign() {}}});
+  window.__c01=undefined;
+  W.goWith('one', fx(async () => ({review: {argv, catalogueGeneration: 1, body: 'b'}}), (p, current) => { first=current; live=current(); }))
+    .then(() => W.goWith('two', fx(async () => ({say: 'newer'}), () => {})))
+    .then(() => { window.__c01 = live===true && typeof first==='function' && first()===false; });
+  const request={argv, operationId: 'a'.repeat(32), catalogueGeneration: 1, task: 'x'}, writes=[];
+  const storage={getItem: () => JSON.stringify({body: 'reviewed body', request}), setItem: (k, v) => writes.push([k, v]), removeItem() {}};
+  window.__c02=undefined;
+  W.operatorRequestControl({argv, catalogueGeneration: 1, body: 'later panel body'}, {storage, current: () => true, random: b => b,
+    timeout: () => undefined, fetch: async () => { throw Error('fixture offline'); }}).submit('x').then(r => {
+    window.__c02 = writes.length===1 && writes[0][0]==='world.operator-request.v1' && JSON.parse(writes[0][1]).body==='reviewed body' &&
+      /Reconnect/.test(r.error);
+  });
+  return true;
+ })()`)
+	wait(`window.__c01===true && window.__c02===true`)
 	b.do(t, nil, "tab", map[string]any{})
 }
--- a/cmd/ailang-worldd/operator_finish_route_test.go
+++ b/cmd/ailang-worldd/operator_finish_route_test.go
@@ -661,6 +661,22 @@
 	t.Helper()
 	f := p.f
 	ctx := activationTestContext(t)
+	// The catalogue is read while other runner writes may hold the writer
+	// lock, so it must use a read-only handle (judge-451 x10, S9c open).
+	t.Run("catalogue/beside-writer", func(t *testing.T) {
+		if _, ok := f.env.finishCatalogue(ctx, f.c, f.src)[p.start.Episode]; !ok {
+			t.Fatal("fixture finish never entered the runner catalogue")
+		}
+		writer, err := store.OpenCredentials(f.creds)
+		if err != nil {
+			t.Fatal(err)
+		}
+		defer writer.Close()
+		before := p.state(t)
+		if _, ok := f.env.finishCatalogue(ctx, f.c, f.src)[p.start.Episode]; !ok || before != p.state(t) {
+			t.Fatal("finish catalogue needed the credentials writer or changed state")
+		}
+	})
 	t.Run("catalogue/approval-size", func(t *testing.T) {
 		report := *p.report
 		t.Cleanup(func() {
@@ -1013,6 +1029,24 @@
 	check := fmt.Sprintf("check %q: passed\n", j.Checks[0].Name)
 	commit := fmt.Sprintf("local commit %s retained; PR confirmation has not been issued\n", j.Commit.SHA)
 	t.Run("cli/printed-command", func(t *testing.T) { call(t, f.env, args(row.ID), exitOK, line+check+commit, "") })
+	// A held writer lock refuses every read-write open, so this read must be
+	// served by a read-only handle (judge-451 x10).
+	t.Run("cli/beside-writer", func(t *testing.T) {
+		writer, err := store.OpenCredentials(f.creds)
+		if err != nil {
+			t.Fatal(err)
+		}
+		defer writer.Close()
+		call(t, f.env, args(row.ID), exitOK, line+check+commit, "")
+	})
+	// A lookup failure other than not-found keeps the redacted missing class
+	// (judge-451 x4).
+	t.Run("cli/lookup-error", func(t *testing.T) {
+		const update = "UPDATE operator_actions SET generation=? WHERE id=?"
+		p.exec(t, update, "not-a-generation", row.ID)
+		t.Cleanup(func() { p.exec(t, update, row.Generation, row.ID) })
+		call(t, f.env, args(row.ID), exitUsage, "", store.ErrOperatorMissing.Error())
+	})
 	t.Run("cli/help", func(t *testing.T) {
 		before := p.state(t)
 		var out, errOut syncBuffer
````

### M2 — frozen V3 card record and the linked-card gate

````diff M2
--- a/host/daemon/surface_confirm.go
+++ b/host/daemon/surface_confirm.go
@@ -90,7 +90,7 @@
 	case errors.Is(err, store.ErrVerbRequestSuperseded):
 		writeApprovalRefusal(w, http.StatusConflict, "Conflict", "request "+row.RequestID+" was superseded by a newer finish of "+row.EpisodeID)
 	case errors.Is(err, store.ErrVerbRequestConsumed), errors.Is(err, store.ErrVerbRequestUnknown), errors.Is(err, store.ErrVerbRequestExpired),
-		errors.Is(err, store.ErrVerbRequestClockBehind), errors.Is(err, store.ErrVerbRequestDigestChanged):
+		errors.Is(err, store.ErrVerbRequestClockBehind), errors.Is(err, store.ErrVerbRequestDigestChanged), errors.Is(err, store.ErrOperatorCardUnlinked):
 		writeApprovalRefusal(w, http.StatusConflict, "Conflict", "request "+row.RequestID+" changed while it was confirmed: "+err.Error())
 	case isApproverRace(err), isCounterRefusal(err):
 		writeApprovalRefusal(w, http.StatusUnprocessableEntity, "NotApproved", "the key changed since it was judged: "+err.Error())
@@ -156,6 +156,14 @@
 		writeApprovalRefusal(w, http.StatusConflict, "Conflict", reason)
 		return
 	}
+	if err := ro.OperatorCardLive(ctx, id); err != nil { // C8b: a runner's linked card, before any decision
+		if errors.Is(err, store.ErrOperatorCardUnlinked) {
+			writeApprovalRefusal(w, http.StatusConflict, "Conflict", "request "+id+" belongs to a World app finish that no longer awaits it; open the finish action for its state")
+		} else {
+			d.confirmStoreError(w, r, err)
+		}
+		return
+	}
 	if body.Digest != row.Digest { // C9
 		writeApprovalRefusal(w, http.StatusConflict, "Conflict", "the request changed since the card was shown; reload it")
 		return
--- a/host/daemon/surface_operator_card_test.go
+++ b/host/daemon/surface_operator_card_test.go
@@ -0,0 +1,125 @@
+package daemon
+
+// Row 243 V4 S10 (design §4.3 F1 step 3, §5.4 TestOperatorFinishLinkedCard): a V3 card that a
+// finish runner froze is confirmable only while its action awaits it under the owner that froze it.
+// The action, claim, commit receipt and link use the migrated store's own APIs; the V3 row and the
+// SSH signature are newConfirmRig's. Every refusal leaves both stores unchanged.
+
+import (
+	"context"
+	"database/sql"
+	"fmt"
+	"net/http"
+	"strings"
+	"testing"
+
+	"github.com/sunholo-data/ailang-world/host/approval"
+	"github.com/sunholo-data/ailang-world/host/authority"
+	"github.com/sunholo-data/ailang-world/host/store"
+)
+
+// linkFinishCard creates a claimed finish action for cfEp with an observed local commit, and links
+// row to it as the runner's frozen card.
+func linkFinishCard(t *testing.T, a approvalRig, row store.VerbRequestRow) {
+	t.Helper()
+	path, err := store.CanonicalPath(a.d.credentialsPath)
+	if err != nil {
+		t.Fatal(err)
+	}
+	action := approval.OperatorAction{Schema: approval.OperatorActionSchema, ID: "oa-" + strings.Repeat("c", 32), Kind: "finish",
+		Episode: cfEp, Store: path, Review: "review", Options: approval.OperatorOptions{Preset: "sol"},
+		Resolution: []approval.OperatorResolved{{Name: "agent", Value: "codex"}}}
+	action.Argv = approval.OperatorArgv(action.Kind, action.Episode, action.Options)
+	var cas store.OperatorCAS
+	a.write(func(ctx context.Context, c *store.Credentials) error {
+		pending, err := c.RequestOperatorAction(ctx, store.OperatorRequest{Action: action, OperationID: strings.Repeat("c", 32),
+			CreatedAt: apT0 - 100, ExpiresAt: apT0 + 500}, apT0-100)
+		cas = store.OperatorCAS{ID: pending.ID, Digest: [32]byte(pending.Digest), Generation: pending.Generation}
+		return err
+	})
+	// The store's own confirm needs a signed operator artifact, which host/authority covers.
+	cardExec(t, a, `UPDATE operator_actions SET state = 'confirmed', approved_by = 'ssh:mark-ssh', artifact = action`)
+	cardExec(t, a, fmt.Sprintf(`INSERT INTO operator_runner_state VALUES(1, 7, 'runner', 1, 'test', %d, 'both', 1, NULL)`, apT0-40))
+	sha := strings.Repeat("c", 40)
+	a.write(func(ctx context.Context, c *store.Credentials) error {
+		if err := c.ClaimOperatorAction(ctx, cas, store.OperatorOwner{Nonce: "runner", Generation: 7}, apT0-40); err != nil {
+			return err
+		}
+		cas.Generation++
+		key := store.OperatorStepKey{Action: cas, Owner: "runner", Kind: "commit", Identity: cas.ID + ":" + strings.Repeat("e", 40), Version: 1}
+		if err := c.ReserveOperatorStep(ctx, key, apT0-40); err != nil {
+			return err
+		}
+		if err := c.ObserveOperatorStep(ctx, key, []byte(`{"state":"local-commit-done","sha":"`+sha+`"}`)); err != nil {
+			return err
+		}
+		return c.LinkOperatorFinishCard(ctx, cas, "runner", store.OperatorFinishCard{Request: row.RequestID, SHA: sha, Bytes: row.Request,
+			Digest: row.Digest, Challenge: row.Challenge, CreatedAt: row.CreatedAt, ExpiresAt: row.ExpiresAt}, row.CreatedAt)
+	})
+}
+
+func cardExec(t *testing.T, a approvalRig, query string) {
+	t.Helper()
+	db, err := sql.Open("sqlite", a.d.credentialsPath)
+	if err != nil {
+		t.Fatal(err)
+	}
+	defer func() { _ = db.Close() }()
+	if _, err := db.Exec(query); err != nil {
+		t.Fatal(err)
+	}
+}
+
+func TestOperatorFinishLinkedCard(t *testing.T) {
+	for _, tc := range []struct {
+		name, update string
+		code         int
+	}{
+		{"live", ``, http.StatusOK},
+		{"cancelled", `UPDATE operator_actions SET state = 'cancelled', owner = NULL, terminal_at = 1`, http.StatusConflict},
+		{"expired", `UPDATE operator_actions SET state = 'expired', owner = NULL, terminal_at = 1`, http.StatusConflict},
+		{"replaced-owner", `UPDATE operator_actions SET owner = 'other'`, http.StatusConflict},
+		{"relinked", `UPDATE operator_actions SET v3_id = 'vr-00000000000000ff'`, http.StatusConflict},
+		{"store-error", `ALTER TABLE operator_action_steps RENAME COLUMN identity TO renamed_identity`, http.StatusInternalServerError},
+	} {
+		t.Run(tc.name, func(t *testing.T) {
+			a, row := newConfirmRig(t)
+			linkFinishCard(t, a, row)
+			if tc.update != "" {
+				cardExec(t, a, tc.update)
+			}
+			before := a.confirmState()
+			got := a.confirm(cfID, confirmSSH(t, apSigner, approval.VerbNamespace, row))
+			if got.Code != tc.code {
+				t.Fatalf("linked card: HTTP %d %s, want %d", got.Code, got.Body.String(), tc.code)
+			}
+			reason := "no longer awaits it"
+			if tc.code == http.StatusInternalServerError {
+				reason = `"Internal"`
+			}
+			if tc.code != http.StatusOK && (!strings.Contains(got.Body.String(), reason) || a.confirmState() != before) {
+				t.Fatalf("linked card refusal wrote or lost its reason: %s", got.Body.String())
+			}
+			if tc.code == http.StatusOK && a.confirmState() == before {
+				t.Fatal("live linked card was not confirmed")
+			}
+		})
+	}
+	// The consume transaction repeats the guard: an action cancelled after the read-only check
+	// answers the same 409 class, and the V3 row and key counters stay unchanged.
+	t.Run("cancelled-before-consume", func(t *testing.T) {
+		a, row := newConfirmRig(t)
+		linkFinishCard(t, a, row)
+		t.Cleanup(func() { judgeVerbSSH = authority.JudgeVerbSSH })
+		judgeVerbSSH = func(ctx context.Context, ro *store.Credentials, in authority.VerbJudgeInput, armored []byte) (*approval.SignedVerb, error) {
+			signed, err := authority.JudgeVerbSSH(ctx, ro, in, armored)
+			cardExec(t, a, `UPDATE operator_actions SET state = 'cancelled', owner = NULL, terminal_at = 1`)
+			return signed, err
+		}
+		before := a.credState()
+		got := a.confirm(cfID, confirmSSH(t, apSigner, approval.VerbNamespace, row))
+		if got.Code != http.StatusConflict || !strings.Contains(got.Body.String(), "no longer awaits it") || a.credState() != before {
+			t.Fatalf("consume-time linked card: HTTP %d %s", got.Code, got.Body.String())
+		}
+	})
+}
--- a/host/store/operator_finish_card.go
+++ b/host/store/operator_finish_card.go
@@ -0,0 +1,138 @@
+package store
+
+import (
+	"context"
+	"database/sql"
+	"encoding/json"
+	"errors"
+	"fmt"
+)
+
+// OperatorFinishCard is the exact V3 confirmation a finish runner freezes
+// before it issues the card (design §3.3 finish body and PR prompt, §4.3 F1
+// step 3). Recovery re-puts or matches the V3 row from these bytes only.
+type OperatorFinishCard struct {
+	Request   string `json:"request"`
+	SHA       string `json:"sha"`
+	Bytes     []byte `json:"bytes"`
+	Digest    string `json:"digest"`
+	Challenge string `json:"challenge"`
+	CreatedAt int64  `json:"createdAt"`
+	ExpiresAt int64  `json:"expiresAt"`
+}
+
+// ErrOperatorCardUnlinked refuses a V3 confirmation whose linked finish action
+// no longer awaits it under the owner that froze it.
+var ErrOperatorCardUnlinked = errors.New("store: the confirmation belongs to a finish action that no longer awaits it")
+
+// Row is the pending V3 row these frozen bytes describe for episode.
+func (card OperatorFinishCard) Row(episode string) VerbRequestRow {
+	return VerbRequestRow{RequestID: card.Request, Request: card.Bytes, Digest: card.Digest, Challenge: card.Challenge,
+		EpisodeID: episode, CreatedAt: card.CreatedAt, ExpiresAt: card.ExpiresAt}
+}
+
+// LinkOperatorFinishCard freezes card for the owned finish action whose
+// observed local commit is card.SHA, in one transaction: one observed v3-card
+// step keyed by the request id, then awaiting-pr-confirmation with v3_id. The
+// caller puts the V3 row afterwards from the same bytes.
+func (c *Credentials) LinkOperatorFinishCard(ctx context.Context, cas OperatorCAS, owner string, card OperatorFinishCard, now int64) error {
+	if err := c.operatorAccess(ctx); err != nil {
+		return err
+	}
+	if owner == "" || !operatorLocalOID.MatchString(card.SHA) || now < card.CreatedAt || now >= card.ExpiresAt {
+		return ErrOperatorInput
+	}
+	receipt, err := json.Marshal(card)
+	if err != nil {
+		return err
+	}
+	tx, err := c.db.BeginTx(ctx, nil)
+	if err != nil {
+		return err
+	}
+	defer func() { _ = tx.Rollback() }()
+	var episode string
+	err = tx.QueryRowContext(ctx, `SELECT episode_id FROM operator_actions WHERE id=? AND digest=? AND generation=? AND owner=?
+		AND kind='finish' AND state IN ('claimed','running') AND v3_id IS NULL`, cas.ID, cas.Digest[:], cas.Generation, owner).Scan(&episode)
+	if errors.Is(err, sql.ErrNoRows) {
+		return ErrOperatorConflict
+	}
+	if err != nil {
+		return err
+	}
+	if err := checkVerbRequestRow(card.Row(episode)); err != nil {
+		return err
+	}
+	// A reserved commit has no receipt (schema CHECK), so only an observation decodes.
+	var raw []byte
+	err = tx.QueryRowContext(ctx, `SELECT receipt FROM operator_action_steps WHERE action_id=? AND kind='commit'`, cas.ID).Scan(&raw)
+	var commit OperatorFinishLocalCommit
+	if err != nil || json.Unmarshal(raw, &commit) != nil || commit.State != OperatorLocalCommitDone || commit.SHA != card.SHA {
+		return ErrOperatorConflict
+	}
+	if _, err := tx.ExecContext(ctx, `INSERT INTO operator_action_steps (kind, identity, action_id, phase, version, owner, created_at, receipt)
+		VALUES ('v3-card', ?, ?, 'observed', 1, ?, ?, ?)`, card.Request, cas.ID, owner, now, receipt); err != nil {
+		return fmt.Errorf("%w: %v", ErrOperatorConflict, err)
+	}
+	res, err := tx.ExecContext(ctx, `UPDATE operator_actions SET state='awaiting-pr-confirmation', v3_id=?, generation=generation+1
+		WHERE id=?`, card.Request, cas.ID)
+	if err := operatorChangedOne(res, err); err != nil {
+		return err
+	}
+	return tx.Commit()
+}
+
+// OperatorFinishCard reads back the frozen card of an awaiting finish action
+// across a restart. The receipt must name the action's own linked request.
+func (c *Credentials) OperatorFinishCard(ctx context.Context, cas OperatorCAS) (OperatorFinishCard, error) {
+	var card OperatorFinishCard
+	if err := c.operatorAccess(ctx); err != nil {
+		return card, err
+	}
+	var raw []byte
+	var linked string
+	err := c.db.QueryRowContext(ctx, `SELECT s.receipt, a.v3_id FROM operator_actions a JOIN operator_action_steps s
+		ON s.action_id=a.id AND s.kind='v3-card' AND s.identity=a.v3_id AND s.owner=a.owner
+		WHERE a.id=? AND a.digest=? AND a.generation=? AND a.state='awaiting-pr-confirmation'`, cas.ID, cas.Digest[:], cas.Generation).Scan(&raw, &linked)
+	if errors.Is(err, sql.ErrNoRows) {
+		return card, ErrOperatorMissing
+	}
+	if err != nil {
+		return card, err
+	}
+	if json.Unmarshal(raw, &card) != nil || card.Request != linked {
+		return OperatorFinishCard{}, ErrOperatorConflict
+	}
+	return card, nil
+}
+
+// operatorCardLive is the linked-card guard (design §4.3 F1 step 3, AM6). A
+// V3 request no runner froze is a standalone card and passes. A frozen one
+// needs its action awaiting it under the owner that froze it.
+func operatorCardLive(ctx context.Context, q interface {
+	QueryRowContext(context.Context, string, ...any) *sql.Row
+}, id string) error {
+	var linked, live int
+	err := q.QueryRowContext(ctx, `SELECT count(*), count(CASE WHEN a.state='awaiting-pr-confirmation' AND a.v3_id=s.identity
+		AND a.owner=s.owner THEN 1 END) FROM operator_action_steps s JOIN operator_actions a ON a.id=s.action_id
+		WHERE s.kind='v3-card' AND s.identity=?`, id).Scan(&linked, &live)
+	if err != nil {
+		return err
+	}
+	if linked != 0 && live != 1 {
+		return fmt.Errorf("%w: %s", ErrOperatorCardUnlinked, id)
+	}
+	return nil
+}
+
+// OperatorCardLive is the daemon's read of the linked-card guard before it
+// records a world decision. ConsumeVerbRequest repeats it in its transaction.
+func (c *Credentials) OperatorCardLive(ctx context.Context, id string) error {
+	if err := requireDeadline(ctx); err != nil {
+		return err
+	}
+	if c.version < 10 {
+		return nil
+	}
+	return operatorCardLive(ctx, c.db, id)
+}
--- a/host/store/operator_finish_card_test.go
+++ b/host/store/operator_finish_card_test.go
@@ -0,0 +1,241 @@
+package store
+
+import (
+	"bytes"
+	"encoding/json"
+	"errors"
+	"path/filepath"
+	"reflect"
+	"strings"
+	"testing"
+)
+
+// cardFixture is a claimed finish action with an observed local commit and
+// the frozen V3 card a runner would issue for it. The V3 bytes are
+// approval.CanonicalVerb's (vrRow); approvers are vrStore's.
+func cardFixture(t *testing.T) (*Credentials, OperatorCAS, OperatorFinishCard) {
+	t.Helper()
+	c := vrStore(t)
+	ctx := testCtx(t)
+	row := putOperator(t, c, operatorRequest(t, c, 1, "w1", "finish"), 1000)
+	operatorExec(t, c, `UPDATE operator_actions SET state = 'confirmed', approved_by = 'ssh:fixture', artifact = action`)
+	operatorExec(t, c, `INSERT INTO operator_runner_state VALUES(1, 7, 'runner', 1, 'test', 1590, 'both', 1, NULL)`)
+	cas := OperatorCAS{ID: row.ID, Digest: [32]byte(row.Digest), Generation: row.Generation}
+	if err := c.ClaimOperatorAction(ctx, cas, OperatorOwner{Nonce: "runner", Generation: 7}, 1590); err != nil {
+		t.Fatal(err)
+	}
+	cas.Generation++
+	key := OperatorStepKey{Action: cas, Owner: "runner", Kind: "commit", Identity: row.ID + ":" + strings.Repeat("e", 40), Version: 1}
+	if err := c.ReserveOperatorStep(ctx, key, 1590); err != nil {
+		t.Fatal(err)
+	}
+	sha := strings.Repeat("c", 40)
+	if err := c.ObserveOperatorStep(ctx, key, []byte(`{"state":"local-commit-done","sha":"`+sha+`"}`)); err != nil {
+		t.Fatal(err)
+	}
+	v := vrRow(t, 1, "w1", 1590)
+	return c, cas, OperatorFinishCard{Request: v.RequestID, SHA: sha, Bytes: v.Request, Digest: v.Digest,
+		Challenge: v.Challenge, CreatedAt: v.CreatedAt, ExpiresAt: v.ExpiresAt}
+}
+
+// cardState is every operator action and step column plus vrState: the
+// "nothing written" witness for each refusal.
+func cardState(t *testing.T, c *Credentials) string {
+	t.Helper()
+	var out string
+	if err := c.db.QueryRow(`SELECT coalesce((SELECT group_concat(id||state||generation||quote(owner)||quote(v3_id)||quote(terminal_at), ';') FROM operator_actions), '')
+		|| '|' || coalesce((SELECT group_concat(kind||identity||phase||version||quote(owner)||quote(receipt), ';') FROM operator_action_steps), '')`).Scan(&out); err != nil {
+		t.Fatal(err)
+	}
+	return out + "|" + vrState(t, c)
+}
+
+func TestOperatorFinishCardLink(t *testing.T) {
+	ctx := testCtx(t)
+	for _, tc := range []struct {
+		name  string
+		owner string
+		edit  func(*OperatorCAS, *OperatorFinishCard, *int64)
+		prep  func(*testing.T, *Credentials)
+		want  error
+	}{
+		{"owner", "other", nil, nil, ErrOperatorConflict},
+		{"no-owner", "", nil, nil, ErrOperatorInput},
+		{"generation", "runner", func(cas *OperatorCAS, _ *OperatorFinishCard, _ *int64) { cas.Generation-- }, nil, ErrOperatorConflict},
+		{"digest", "runner", func(cas *OperatorCAS, _ *OperatorFinishCard, _ *int64) { cas.Digest[0] ^= 1 }, nil, ErrOperatorConflict},
+		{"state", "runner", nil, func(t *testing.T, c *Credentials) {
+			operatorExec(t, c, `UPDATE operator_actions SET state = 'uncertain'`)
+		}, ErrOperatorConflict},
+		{"kind", "runner", nil, func(t *testing.T, c *Credentials) {
+			operatorExec(t, c, `UPDATE operator_actions SET kind = 'start'`)
+		}, ErrOperatorConflict},
+		{"commit-reserved", "runner", nil, func(t *testing.T, c *Credentials) {
+			operatorExec(t, c, `UPDATE operator_action_steps SET phase = 'reserved', receipt = NULL WHERE kind = 'commit'`)
+		}, ErrOperatorConflict},
+		{"commit-failed", "runner", nil, func(t *testing.T, c *Credentials) {
+			operatorExec(t, c, `UPDATE operator_action_steps SET receipt = '{"state":"commit-failed","sha":"`+strings.Repeat("c", 40)+`"}' WHERE kind = 'commit'`)
+		}, ErrOperatorConflict},
+		{"other-sha", "runner", func(_ *OperatorCAS, card *OperatorFinishCard, _ *int64) { card.SHA = strings.Repeat("d", 40) }, nil, ErrOperatorConflict},
+		{"bad-sha", "runner", func(_ *OperatorCAS, card *OperatorFinishCard, _ *int64) { card.SHA = "HEAD" }, nil, ErrOperatorInput},
+		{"bytes-digest", "runner", func(_ *OperatorCAS, card *OperatorFinishCard, _ *int64) {
+			card.Bytes = append(bytes.Clone(card.Bytes), ' ')
+		}, nil, ErrBadVerbRequest},
+		{"too-large", "runner", func(_ *OperatorCAS, card *OperatorFinishCard, _ *int64) {
+			card.Bytes = bytes.Repeat([]byte("x"), MaxVerbRequestBytes+1)
+			card.Digest = sha256Hex(card.Bytes)
+		}, nil, ErrBadVerbRequest},
+		{"expired", "runner", func(_ *OperatorCAS, card *OperatorFinishCard, now *int64) { *now = card.ExpiresAt }, nil, ErrOperatorInput},
+		{"clock-behind", "runner", func(_ *OperatorCAS, card *OperatorFinishCard, now *int64) { *now = card.CreatedAt - 1 }, nil, ErrOperatorInput},
+		{"already-linked", "runner", nil, func(t *testing.T, c *Credentials) {
+			operatorExec(t, c, `UPDATE operator_actions SET v3_id = 'vr-00000000000000ff'`)
+		}, ErrOperatorConflict},
+	} {
+		t.Run(tc.name, func(t *testing.T) {
+			c, cas, card := cardFixture(t)
+			now := card.CreatedAt
+			if tc.prep != nil {
+				tc.prep(t, c)
+			}
+			if tc.edit != nil {
+				tc.edit(&cas, &card, &now)
+			}
+			before := cardState(t, c)
+			if err := c.LinkOperatorFinishCard(ctx, cas, tc.owner, card, now); !errors.Is(err, tc.want) || cardState(t, c) != before {
+				t.Fatalf("link: %v, want %v without a write", err, tc.want)
+			}
+		})
+	}
+	t.Run("linked", func(t *testing.T) {
+		c, cas, card := cardFixture(t)
+		journal, err := c.ReadOperatorFinishJournal(ctx, cas)
+		if err != nil {
+			t.Fatal(err)
+		}
+		if err := c.LinkOperatorFinishCard(ctx, cas, "runner", card, card.CreatedAt); err != nil {
+			t.Fatal(err)
+		}
+		row := getOperator(t, c, cas.ID, card.CreatedAt)
+		linked := cas
+		linked.Generation++
+		got, err := c.OperatorFinishCard(ctx, linked)
+		after, journalErr := c.ReadOperatorFinishJournal(ctx, linked)
+		if row.State != "awaiting-pr-confirmation" || row.V3ID != card.Request || row.Generation != linked.Generation || row.Owner != "runner" ||
+			err != nil || !reflect.DeepEqual(got, card) || journalErr != nil || after.Commit != journal.Commit {
+			t.Fatalf("durable hand-off: %+v card %+v %v journal %+v %v", row, got, err, after, journalErr)
+		}
+		var steps int
+		if err := c.db.QueryRow(`SELECT count(*) FROM operator_action_steps WHERE kind = 'v3-card' AND identity = ? AND owner = 'runner' AND phase = 'observed'`, card.Request).Scan(&steps); err != nil || steps != 1 {
+			t.Fatalf("v3-card receipt: %d %v", steps, err)
+		}
+		if _, ok, err := c.VerbRequest(ctx, card.Request); ok || err != nil {
+			t.Fatalf("linking issued the V3 row: %v %v", ok, err)
+		}
+		before := cardState(t, c)
+		if err := c.LinkOperatorFinishCard(ctx, linked, "runner", card, card.CreatedAt); !errors.Is(err, ErrOperatorConflict) || cardState(t, c) != before {
+			t.Fatalf("second link: %v", err)
+		}
+		if _, err := c.OperatorFinishCard(ctx, cas); !errors.Is(err, ErrOperatorMissing) {
+			t.Fatalf("stale generation read the card: %v", err)
+		}
+		receipt, _ := json.Marshal(card)
+		other := card
+		other.Request = "vr-00000000000000ff"
+		forged, _ := json.Marshal(other)
+		operatorExec(t, c, `UPDATE operator_action_steps SET receipt = ? WHERE kind = 'v3-card'`, forged)
+		if _, err := c.OperatorFinishCard(ctx, linked); !errors.Is(err, ErrOperatorConflict) {
+			t.Fatalf("card naming another request: %v", err)
+		}
+		operatorExec(t, c, `UPDATE operator_action_steps SET receipt = ? WHERE kind = 'v3-card'`, receipt)
+		for _, update := range []string{`UPDATE operator_actions SET state = 'uncertain'`, `UPDATE operator_actions SET owner = 'other'`,
+			`UPDATE operator_actions SET v3_id = 'vr-00000000000000ff'`} {
+			operatorExec(t, c, update)
+			if _, err := c.OperatorFinishCard(ctx, linked); !errors.Is(err, ErrOperatorMissing) {
+				t.Fatalf("%s still read the card: %v", update, err)
+			}
+			operatorExec(t, c, `UPDATE operator_actions SET state = 'awaiting-pr-confirmation', owner = 'runner', v3_id = ?`, card.Request)
+		}
+		if got, err := c.OperatorFinishCard(ctx, linked); err != nil || !reflect.DeepEqual(got, card) {
+			t.Fatalf("restored card: %v", err)
+		}
+		vrPut(t, c, card.Row(row.Episode), card.CreatedAt)
+		if v := vrGet(t, c, card.Request); !bytes.Equal(v.Request, card.Bytes) || v.Digest != card.Digest || v.Challenge != card.Challenge || v.ExpiresAt != card.ExpiresAt {
+			t.Fatalf("issued row is not the frozen card: %+v", v)
+		}
+	})
+}
+
+func TestOperatorFinishLinkedCard(t *testing.T) {
+	ctx := testCtx(t)
+	consume := func(c *Credentials, id, digest string) error {
+		return c.ConsumeVerbRequest(ctx, id, digest, kdUse, "ssh:mark-ssh", []byte("sig"), vrDecision, 1700)
+	}
+	for _, tc := range []struct {
+		name, update string
+		want         error
+	}{
+		{"live", ``, nil},
+		{"cancelled", `UPDATE operator_actions SET state = 'cancelled', owner = NULL, terminal_at = 1650`, ErrOperatorCardUnlinked},
+		{"expired", `UPDATE operator_actions SET state = 'expired', owner = NULL, terminal_at = 1650`, ErrOperatorCardUnlinked},
+		{"uncertain", `UPDATE operator_actions SET state = 'uncertain'`, ErrOperatorCardUnlinked},
+		{"replaced-owner", `UPDATE operator_actions SET owner = 'other'`, ErrOperatorCardUnlinked},
+		{"relinked", `UPDATE operator_actions SET v3_id = 'vr-00000000000000ff'`, ErrOperatorCardUnlinked},
+	} {
+		t.Run(tc.name, func(t *testing.T) {
+			c, cas, card := cardFixture(t)
+			if err := c.LinkOperatorFinishCard(ctx, cas, "runner", card, card.CreatedAt); err != nil {
+				t.Fatal(err)
+			}
+			vrPut(t, c, card.Row("w1"), card.CreatedAt)
+			standalone := vrRow(t, 2, "w2", 1600)
+			vrPut(t, c, standalone, 1600)
+			if tc.update != "" {
+				operatorExec(t, c, tc.update)
+			}
+			before := cardState(t, c)
+			if err := c.OperatorCardLive(ctx, card.Request); !errors.Is(err, tc.want) || cardState(t, c) != before {
+				t.Fatalf("linked read: %v, want %v", err, tc.want)
+			}
+			err := consume(c, card.Request, card.Digest)
+			if !errors.Is(err, tc.want) || tc.want != nil && cardState(t, c) != before {
+				t.Fatalf("linked consume: %v, want %v without a write", err, tc.want)
+			}
+			if tc.want == nil && vrGet(t, c, card.Request).Outcome != VerbOutcomeApproved {
+				t.Fatal("live linked card was not confirmed")
+			}
+			if err := c.OperatorCardLive(ctx, standalone.RequestID); err != nil {
+				t.Fatalf("standalone read: %v", err)
+			}
+			if err := consume(c, standalone.RequestID, standalone.Digest); err != nil || vrGet(t, c, standalone.RequestID).Outcome != VerbOutcomeApproved {
+				t.Fatalf("standalone V3 card stopped confirming: %v", err)
+			}
+		})
+	}
+}
+
+// A schema-9 store has no operator tables: standalone V3 confirmation is unchanged there.
+func TestOperatorFinishLinkedCardSchema9(t *testing.T) {
+	path := filepath.Join(t.TempDir(), CredentialsFileName)
+	raw := rawDB(t, path)
+	if _, err := raw.Exec(credentialsSchemaSQL); err != nil {
+		t.Fatal(err)
+	}
+	setPositiveFixtureVersion(t, raw, 9)
+	c, err := OpenCredentials(path)
+	if err != nil {
+		t.Fatal(err)
+	}
+	t.Cleanup(func() { _ = c.Close() })
+	ctx := testCtx(t)
+	if err := c.EnrolApprover(ctx, ApproverRow{Name: "mark-ssh", Format: "ssh", PublicKey: []byte("k1"), EnrolledAt: 900}); err != nil {
+		t.Fatal(err)
+	}
+	r := vrRow(t, 1, "w1", 1000)
+	vrPut(t, c, r, 1000)
+	if err := c.OperatorCardLive(ctx, r.RequestID); c.Version() != 9 || err != nil {
+		t.Fatalf("schema-9 linked read: %v", err)
+	}
+	if err := c.ConsumeVerbRequest(ctx, r.RequestID, r.Digest, kdUse, "ssh:mark-ssh", []byte("sig"), vrDecision, 1100); err != nil ||
+		vrGet(t, c, r.RequestID).Outcome != VerbOutcomeApproved {
+		t.Fatalf("schema-9 standalone consume: %v", err)
+	}
+}
--- a/host/store/verb_requests.go
+++ b/host/store/verb_requests.go
@@ -270,6 +270,11 @@
 	case digest != row.Digest || sha256Hex(row.Request) != row.Digest:
 		return fmt.Errorf("%w: %s", ErrVerbRequestDigestChanged, id)
 	}
+	if c.version >= 10 { // a schema-9 store has no finish action to link
+		if err := operatorCardLive(ctx, tx, id); err != nil {
+			return err
+		}
+	}
 	if err := useApprover(ctx, tx, use, now); err != nil {
 		return err
 	}
````
