# w-world-address-bar-verbs-v4 — S10b sprint plan

## 0. Scope and outcome

Row 243, iteration 453. Design r1 with its r2 quorum verdict (PROCEED 3/3) stays in force and is not reopened. This plan is the runner half of the durable V3 hand-off named in the S10 plan §8. Every fixture is local: stores from the real migrations under `t.TempDir()`, signatures from the repo's test signers, V3 bytes from `approval.CanonicalVerb` (through the runner's own `finishVerbRequest`), HTTP through the daemon's real mux on an `httptest` server, real `git` on temporary repositories with a bare local remote, a FAKE `gh`, and the existing live-Chrome virtual-authenticator harness. Nothing reaches GitHub, pushes, labels, opens a PR or touches a real store.

**Round 2 (this revision).** The independent judge returned **FAIL 66/100** on M1 + M2 (`$STATE/evaluator-r1.md`). Its one blocker was verified first-party by the controller: the restart windows were bound to the per-process runner nonce (`rand.Text()`, `cmd/ailang-worldd/operator_runner.go:86`), because `NextOperatorFinishCard` filtered `owner=?` with this process's nonce and no store path hands a finish action to a new owner. A real runner restart therefore never issued a committed action's card and never re-put an absent row. The M2 tests modelled a restart with the same nonce, and the QUICKSTART restart sentence was false. M1 (`7092255e`) and M2 (`1a314398`) are committed on the sprint branch, and PR #731 CI is 3/3 on `1a314398`. Round 2 adds one incremental milestone, **M3** (304 lines against `1a314398`; cumulative 1117 from base), described in §R2 below. It fixes the blocker and closes the four non-blocking findings. The round-1 text below is kept as delivered, with its false claims marked.

**Outcome B.** S10b lands **M1 + M2 + M3** (1117 changed lines under `cmd host docs app` after M3; 901 after M2). The remainder is **S10c** (§8): read-back with the runner's own bytes, the F6 pre-dispatch fence and the linked card in Chrome as a second key gesture.

- **M1** (401 lines) settles the four S10 §1.5 premises with tests first and closes judge-452's carried residuals:
  - premise 1: the runner's pinned readiness probe now returns the label observation from its one existing `gh label list` call;
  - premise 2: one canonical V3 finish argv, the V3 CLI's, pinned against the CLI's own flag set;
  - premise 3: a new bounded selector, `NextOperatorFinishCard`, that revisits committed and awaiting actions;
  - premise 4: the journal → `finishCheckResult` body adapter, with a byte parity test against the terminal path's rows and render;
  - C14-then-cancel asserts the world store; C-01/C-02 are split; the Chrome settle is continuous; judge-452 j06 is EQUIVALENT-PROVEN by a double mutant.
- **M2** (508 lines) is the issuance and its restart windows together, because issuance without restart recovery would cut a recovery gate:
  - the runner's next turn after `local-commit-done` freezes the canonical V3 request from the actual commit and body, links it with `LinkOperatorFinishCard` (its first production caller), then makes the **one** new production `PutVerbRequest` call;
  - a restart that finds the linked row absent re-puts the frozen bytes through that same call site, only while the card is fresh and no pending request competes for the episode; it never draws a new id or challenge;
  - every write refusal (`TestOperatorFinishCardWriteRefusal`: prompt too large, entropy failure, busy store, V3 cap 16, and the other pre-link refusals) keeps the commit and the eight-part state;
  - the action status and `finish-status` name the issued card; QUICKSTART gains the walkthrough line, run exactly as printed.
- **Why stop at M2.** Read-back and F6 are the admission of the first remote write. At this base no durable state follows a verified confirmation: the next effect is the push reservation, which is S11. Landing them now would add a check with no consumer, re-run on every tick. The Chrome second gesture needs a finish flow in the browser harness, which today drives only a start, plus a confirm link on the action card (product `card.js` and status JSON). §8 sizes and orders S10c.

S10b stops before every remote write. There is no new production caller of `worktree.Push`, dispatch Push, CreateLabel, ViewPR, CreatePR, the finish record, detach or revoke (§1.4, measured base vs head with a positive control).

## 1. Measurements

### 1.1 Base and provenance

- Base `6401807821bd70c656afd5c13f9fab5862901c08` (origin/dev). Re-measured by this planner: `3b9bc360` (the S10 merge) is an ancestor, and `git diff --stat 3b9bc360 64018078 -- cmd host docs app` is **empty**. The later commits are the iteration-452 record.
- The sprint worktree `/Users/voightkampff/dev/sunholo-data/.wt-world-iter453-row243-v4s10b` was clean at `64018078`. This planner wrote only the two plan files there and ran one read-only `scripts/semantic_share.sh` in it (`GIT_OPTIONAL_LOCKS=0`, §6). No git write anywhere.
- Every stage is a `git archive 64018078` export under `$S/st-M1` and `$S/st-M2` with cumulative changes; `$S/base-tree` is the pristine export.
- One edit came after the M1 ledger, focused, Chrome and whole runs: the M1 header comment of `cmd/ailang-worldd/operator_finish_card.go` named the wrong sprint for the first caller. It is a comment line only (`go vet` and `gates.sh M1 local` re-ran green on the final bytes, and M2 replaces that header). Every other stage byte is the one measured.
- Iteration 452's scratch was read only. `bounded.py` and `failset.py` are byte-for-byte copies. `mutate.py` gains the judge-452 instrument rule (§6): an edit that did not apply, or left the file hash unchanged, is `INSTRUMENT-FAILURE`, and every line goes to the ledger file. The other tools were re-based for this sprint's files.

### 1.2 Size and cut

| Milestone | Cumulative added | Cumulative deleted | Cumulative changed | Increment |
|---|---:|---:|---:|---:|
| M1 premises + carried residuals | 363 | 38 | 401 | 401 |
| M2 issuance + restart windows | 859 | 42 | 901 | 508 |
| M3 (round 2) cross-process recovery + linked-card put guard | 1075 | 42 | 1117 | 304 |
| S10c (not compiled, §8) | — | — | — | estimate ≈ 560 |

- Measure: `git diff -M --numstat 6401807821bd70c656afd5c13f9fab5862901c08 HEAD -- cmd host docs app`. No renames. M2's increment is its own patch's lines against M1 (508); the cumulative count is base-relative and 8 lower, because M2 rewrites M1's 4-line header comment and one M1 line of the route test.
- Expected after the M1 commit:

````text numstat-M1
37	8	cmd/ailang-worldd/operator_browser_chrome_test.go
22	10	cmd/ailang-worldd/operator_finish_auth.go
31	15	cmd/ailang-worldd/operator_finish_auth_test.go
47	0	cmd/ailang-worldd/operator_finish_card.go
117	0	cmd/ailang-worldd/operator_finish_card_test.go
1	1	cmd/ailang-worldd/operator_finish_route_test.go
1	1	cmd/ailang-worldd/operator_finish_runner.go
1	1	cmd/ailang-worldd/operator_finish_runner_test.go
1	1	cmd/ailang-worldd/operator_runner.go
1	1	cmd/ailang-worldd/operator_service.go
15	0	host/daemon/surface_operator_card_test.go
22	0	host/store/operator_finish_card.go
67	0	host/store/operator_finish_card_test.go
````

- Expected after the M2 commit (cumulative, base-relative):

````text numstat-M2
37	8	cmd/ailang-worldd/operator_browser_chrome_test.go
22	10	cmd/ailang-worldd/operator_finish_auth.go
31	15	cmd/ailang-worldd/operator_finish_auth_test.go
182	0	cmd/ailang-worldd/operator_finish_card.go
117	0	cmd/ailang-worldd/operator_finish_card_test.go
328	0	cmd/ailang-worldd/operator_finish_issue_test.go
10	4	cmd/ailang-worldd/operator_finish_route_test.go
7	2	cmd/ailang-worldd/operator_finish_runner.go
1	1	cmd/ailang-worldd/operator_finish_runner_test.go
1	1	cmd/ailang-worldd/operator_runner.go
1	1	cmd/ailang-worldd/operator_service.go
15	0	docs/QUICKSTART.md
15	0	host/daemon/surface_operator_card_test.go
3	0	host/daemon/surface_operator_read.go
22	0	host/store/operator_finish_card.go
67	0	host/store/operator_finish_card_test.go
````

- Expected after the M3 commit (cumulative, base-relative):

````text numstat-M3
37	8	cmd/ailang-worldd/operator_browser_chrome_test.go
22	10	cmd/ailang-worldd/operator_finish_auth.go
31	15	cmd/ailang-worldd/operator_finish_auth_test.go
197	0	cmd/ailang-worldd/operator_finish_card.go
117	0	cmd/ailang-worldd/operator_finish_card_test.go
388	0	cmd/ailang-worldd/operator_finish_issue_test.go
10	4	cmd/ailang-worldd/operator_finish_route_test.go
7	2	cmd/ailang-worldd/operator_finish_runner.go
1	1	cmd/ailang-worldd/operator_finish_runner_test.go
1	1	cmd/ailang-worldd/operator_runner.go
1	1	cmd/ailang-worldd/operator_service.go
17	0	docs/QUICKSTART.md
15	0	host/daemon/surface_operator_card_test.go
3	0	host/daemon/surface_operator_read.go
51	0	host/store/operator_finish_card.go
172	0	host/store/operator_finish_card_test.go
5	0	host/store/verb_requests.go
````

- Production (non-test) lines, cumulative after M2: 252 changed lines in non-test Go. The rest are tests and the 15-line QUICKSTART addition.
- Unfiltered sum with the two plan files committed as new files: **5098** (901 product + 3595 plan + 602 JSON lines, all additions).

### 1.3 Baseline, race budgets and timings

- **Primary base.** The controller's pristine TEXT fail sets are in `$STATE/base`, and `baseline.done` ends `ALL_DONE for 6401807821bd70c656afd5c13f9fab5862901c08`. Base fail sets: cmd-plain 11 (the row-271 e2e tests), daemon-plain 3, daemon-race 3, every other leg 0 (agentrun, authority, broker, checkrun-race, store, surfacepage, verbs, verifygate, worktree-race). Iteration 452's base sets at `3f75717b` are the same shape.
- **cmd race base.** The pristine baseline records cmd plain only, so `outside.sh whole` records its own skip-11 cmd race on `$S/base-tree` (`base-cmd-race`, 544 s and 560 s, 0 fails) before it compares.
- **Paired `-race` readings** (`accept.sh … outside-race`, inside `outside.sh <M> focused`). Each reading runs the base tree, then the stage, on the same named tests; the verdict is the minimum added total. A test absent from the base tree counts its whole stage time. The rig was loaded by the concurrent whole runs (uptime per reading below). Per-test lines are in each log's `legs.txt`.

- M1 (`$S/outside.M1.focused.QrfGij`; accept logs beside it):
  - `RACE_READING cmd/ailang-worldd reading=1 added=18.32s base_load=[5.13 6.08 6.73] stage_load=[7.26 6.48 6.85]`
  - `RACE_READING cmd/ailang-worldd reading=2 added=2.13s base_load=[9.65 7.21 7.10] stage_load=[10.00 7.52 7.22]`
  - `RACE_READING cmd/ailang-worldd reading=3 added=1.32s base_load=[8.21 7.28 7.14] stage_load=[9.89 7.71 7.30]`
  - `RACE_BUDGET cmd/ailang-worldd added_min=1.32s cap=15s readings=18.32,2.13,1.32`
  - `RACE_READING host/daemon reading=1 added=0.12s`, `reading=2 added=0.94s`, `reading=3 added=0.00s` → `RACE_BUDGET host/daemon added_min=0.00s cap=12s readings=0.12,0.94,0.00`
- M2 (`$S/outside.M2.focused.upNvTs`):
  - `RACE_READING cmd/ailang-worldd reading=1 added=4.63s base_load=[5.91 5.58 5.29] stage_load=[5.59 5.52 5.27]`
  - `RACE_READING cmd/ailang-worldd reading=2 added=3.92s base_load=[8.49 6.16 5.51] stage_load=[7.05 5.96 5.45]`
  - `RACE_READING cmd/ailang-worldd reading=3 added=3.65s base_load=[6.19 5.83 5.41] stage_load=[6.08 5.82 5.42]`
  - `RACE_BUDGET cmd/ailang-worldd added_min=3.65s cap=15s readings=4.63,3.92,3.65`
  - `RACE_READING host/daemon reading=1 added=0.11s`, `reading=2 added=0.22s`, `reading=3 added=0.05s` → `RACE_BUDGET host/daemon added_min=0.05s cap=12s readings=0.11,0.22,0.05`

- **New or changed tests with measured `-race` seconds** (stage vs base, per reading).
  - `cmd/ailang-worldd`:
    - `TestOperatorFinishRouteWorker` (changed; the card sequence): M2 11.48–14.42 s vs 9.33–10.45 s, **+1.59 s** in the minimum reading (+2.15, +4.63 in the others). At M1 the stage was not slower in two readings (9.76/10.07 vs 15.25/13.77 s).
    - `TestOperatorFinishAuth` (changed, six new rows each spawning the fake `gh` and `git`): M2 6.15–6.64 s vs 4.09–7.01 s, **+2.06 s** in the minimum reading; M1 +1.32 s.
    - `TestOperatorFinishVerbArgv`, `TestOperatorFinishBodyChecks` (new): 0.00 s each.
  - `host/daemon`: `TestOperatorFinishLinkedCard` (changed) 1.35–1.49 s vs 1.30–1.45 s, **+0.05 s**; the confirm stem tests move by 0.00–0.10 s.
  - `host/store`: the new and changed store tests' race leg passed in 4–6 s.
- **Totals.** cmd **+3.65 s** (cap 15 s) and daemon **+0.05 s** (cap 12 s) at M2; cmd +1.32 s and daemon +0.00 s at M1. Whole-package race: cmd 536.6 s (M2) and 542.8 s (M1), daemon 670.9 s and 655.2 s, all ≤ 900 s, under the concurrent load.
- **Chrome walkthrough.** `TestOperatorStartWalkthroughInChrome`, paired on one rig at load 7.0–7.6 (`$S` transcript, §4 chrome receipts): base 5.02 s / 6.07 s, M2 stage 7.36 s / 8.62 s, so **+2.34 s** (minimum pair). That is the two settle windows growing from 1 s to 2 s each. CI skips it because CI has no `WORLD_CHROME`.
- **No new test depends on wall time.** Issuance and expiry use the injected `f.now` clock; the restart-expired row sets `f.now` to the card's expiry. The Chrome settle is a browser-side window of fixed length, and load only lengthens it (a risk of false pass under extreme load, never of false fail).

### 1.4 Production callers

| Census (non-test Go, call sites; `func` and comment lines excluded) | Base | M1 | M2 |
|---|---:|---:|---:|
| `RequestOperatorAction`, `JudgeOperatorAction`, store `ConfirmOperatorAction` | 1 each | 1 each | 1 each |
| `ClaimOperatorAction` | 2 | 2 | 2 |
| `runEpisodeFinishWithPrep`, private local Git commit, attended Git commit | 1 each | 1 each | 1 each |
| `worktree.Push`, dispatch Push, CreateLabel, ViewPR, CreatePR, finish record (`Phase: "record"`) | 1 each | 1 each | 1 each |
| `finishDetach`, `revoke()` (terminal finish only) | 2 / 2 | 2 / 2 | 2 / 2 |
| `finishReusableApproval`; read-back (`readBackFinishDecision`, `pollVerbRequest`, `authority.RecheckVerb`) | 1; 3 | 1; 3 | 1; 3 (no runner read-back: S10c) |
| **V3 `PutVerbRequest`** / `ConsumeVerbRequest` | 1 / 1 | 1 / 1 | **2** / 1 (`putFinishCard`, `operator_finish_card.go:176`) |
| **`LinkOperatorFinishCard`** | 0 | 0 | **1** (`issueFinishCard`, `operator_finish_card.go:113`) |
| **`OperatorFinishCard` read-back** | 0 | 0 | **1** (the restart re-put, `operator_finish_card.go:75`) |
| `OperatorCardLive` (daemon C8b) / `operatorCardLive` (guard) | 1 / 2 | 1 / 2 | 1 / 2 |
| NEW `NextOperatorFinishCard` (selector) | 0 | 0 (no caller; M2 activates) | 1 (`issueFinishCard`, `:65`) |
| `NextOperatorFinish`; `"label", "list"` exec argv sites | 1; 2 | 1; 2 | 1; 2 (no second label lookup) |
| `.prepare(ctx)` (the runner's pinned probe) | 1 | 1 | 2 (`issueFinishCard`, `:85`; same probe function) |
| Production test-hook lines added (package func vars, func-typed fields) | — | 0 | 0 |
| Subprocess and context-root sites (`exec.Command*`, `RunIsolated`, `context.Background/TODO/WithoutCancel`) | 90 | identical | identical |

- `callers.sh` re-measured every base number and printed `CALLER_CENSUS_CONTROL injected=1`: one injected `PutVerbRequest` line in a scratch tree moves the count by exactly one. The hook check's control line `+var testSeam = func() {}` counts 1. A call that passes a closure (`err = runnerWrite(..., func(db ...)`) is excluded as not a hook field; without that exclusion M2's `err = runnerWrite(c.Credentials, func(` line is the one false positive.
- `.prepare(ctx)` moves 1→2 because issuance needs the probe's label observation. The `gh label list` exec argument list is still one site inside `prepare` (the other `"label", "list"` site is the terminal's `productionFinishDispatch.Prepare`).
- **Activation.** `NextOperatorFinishCard`, `operatorFinishVerbArgv`, `operatorFinishBodyChecks` and the `prepare` label value land in M1 with no production consumer; M2 activates all four. M2's path is `runnerLoop` (`operator_runner.go:158`, every tick with readiness `both`) → `runFinishTurn` → `consumeFinish` (`operator_finish_runner.go:187-188`, when `NextOperatorFinish` finds no local work) → `issueFinishCard`.
- No `.ail` change, no subprocess site, no context root, no schema change and no migration. Schema 10 already has the `awaiting-pr-confirmation` state, the unique `v3_id` column and the `v3-card` step kind; the selector reads the frozen card's expiry from the step receipt with `json_extract`, already used in `host/store/surface_follow_reads.go:92`.

### 1.5 Premises, settled with tests first

| S10 §1.5 premise | Settlement in S10b | Killing test |
|---|---|---|
| 1. The runner's probe discards the label lookup (`operator_finish_auth.go:81-91` at base) | `prepare` returns `(hasLabel, error)` from the same `gh label list -R repo --search ailang-world --json name` call: an exact `"ailang-world"` name in a JSON list. Malformed, wrong-type, `null` or empty output is readiness step 4. All three fake `gh` fixtures now print `[]` for the lookup. | `TestOperatorFinishAuth` rows `label-present`, `label-near-miss`, `label-malformed`, `label-null`, `label-wrong-type`, `label-empty`; default rows assert `false` |
| 2. Two canonical finish argv orderings (`host/approval/operator_action.go:95-110` vs `episode_finish_surface.go:51-69`) | The V3 argv is the CLI's: `operatorFinishVerbArgv` emits `fs.Visit` lexical order (`--confirm-on-surface`, `--preset P`, `--ready`). A surface finish and the same typed command freeze byte-identical cards. | `TestOperatorFinishVerbArgv`: the reviewed `OperatorArgv` and a reordered spelling, each parsed by the CLI's own flag set (`cliEpisodeFlagSet`), give `canonicalFinishArgv` equal to the runner's; the review argv is asserted different (the premise) |
| 3. `NextOperatorFinish` never revisits a committed action (`host/store/operator_finish.go:84-92`) | NEW `NextOperatorFinishCard(owner, now)`, LIMIT 1: the owner's claimed/running finish with an observed `local-commit-done` receipt and no `v3-card` step, or its awaiting action whose fresh linked card has no V3 row and no pending competitor for the episode. | `TestNextOperatorFinishCard` (15 rows) — each row also re-asserts that `NextOperatorFinish` returns `ErrOperatorMissing` on the committed fixture |
| 4. Journal → `finishCheckResult` body adapter (`episode_markdown.go:41-59`, `host/store/operator_finish.go:11-16`) | `operatorFinishBodyChecks(journal, pinned)` maps one receipt per pinned check, in order and by name; unknown results and unsandboxed pins are refused. | `TestOperatorFinishBodyChecks`: rows built the terminal's way and the runner's way are `DeepEqual`, and `renderReportMarkdown` gives byte-identical bodies; refusal rows `missing-receipt`, `extra-receipt`, `renamed`, `unknown-result`, `unsandboxed-pin` |

Two further facts were measured while compiling M2:

- **Title.** The reviewed `m.Commit.Message` is the title, then the frozen paragraph and provenance trailer (`operator_finish_manifest.go:61-62`). The card's title is the text before the first blank line, which is the local commit's subject (`card/issued` compares it with `git log -1 --format=%s`).
- **Competitor.** `PutVerbRequest` supersedes the episode's pending request (S3, `host/store/verb_requests.go:136`). A restart re-put therefore waits while any other request for the episode is pending (design §3.3 "no competitor"); `awaiting-competitor` pins it.

## 2. Milestones and gates

| Gate | Measurement and stop condition |
|---|---|
| 1. Scope and boundaries | `changed-M1` (13 files) and `changed-M2` (16 files) must equal the snapshot STATUS exactly. The census (§1.4) must be unchanged except the named rows. Nothing may push, label, open a PR, record, detach or revoke; the route test asserts the bare remote, the fake `gh` trace and the world finish registry head unchanged through every card row. |
| 2. Refusals with unchanged state | Each refusal row asserts the class (and, where several rows share a class, the reason text) and that the eight-part state (`finishRechecks.state`: credentials file, world file, branch ref, bare HEAD and refs, effect trace, launch marker, check/outcome counters) and the card witness (`cardRows`: action state, generation and `v3_id`, every `v3-card` receipt, every V3 row) are equal before and after the run. Store rows use `cardState`; daemon rows `confirmState`. |
| 3. Surface and operating envelope | Live Chrome with the split C-pins and the continuous settle, the 1777-parent run, whole `host/verifygate` and the broker subprocess-site test on every gate leg, and the paired race budgets cmd ≤ 15 s and daemon ≤ 12 s. |
| 4. Product verification and hand-off | gofmt, build, native and Linux vet, test compile, pinned `verify_ail.sh`, the census, scope, the semantic-law inventory overlap, and TEXT fail-set compares for cmd/daemon/store/surfacepage/verifygate/broker. The §7 replay must print `FINAL_APPLY_RC 0`. |
| 5. Mutation disposition | Every new branch has a named mutant, run against its row on the whole affected test function. KILLED needs the named subtest's failure (and, for the Chrome rows, the mutant's own assertion text). An edit that did not apply is `INSTRUMENT-FAILURE`. Equivalences need a killing multi-mutant with each sibling measured. Must-live controls must survive. |

The controller may commit M1 alone if any M2 gate fails (`PLAN_LAST_MILESTONE=M1`). M1 has no dependency on M2.

## 3. Operator output

- **M1.** No new command or page. The runner's readiness now also fails closed (step 4, `finish blocked: github-auth`) when `gh label list` prints something other than a JSON list; real `gh` prints `[]` for no match. The surface's behaviour is unchanged; the Chrome walkthrough's two settle windows are now 2 s continuous observations instead of a 1 s end-of-window check.
- **M2.** After the runner's local commit, its next turn issues the pull-request confirmation card. The action card and `ailang-worldd service runner finish-status ACTION-ID` then print:
  `local commit <sha> retained; PR confirmation vr-<16 hex> awaits a key at /surface/confirm/vr-<16 hex>` (round 1; **M3 changes it** to `… issued at /surface/confirm/vr-<16 hex>; the runner does not read it back yet`, which stays true after a key confirms the card — judge-453 N3)
  - Before issuance they still print "PR confirmation has not been issued".
  - The card is the existing V3 confirm page; S10's linked-card gate already fences it. Confirming it records the decision and consumes the row; the runner does not read it back, push or open a PR until S10c/S11, so the commit is kept either way.
  - A refused issuance prints the runner's existing refusal line on each tick (`finishRefusal`), and nothing changes. The V3 cap is the one refusal after the link: the runner prints "operator finish blocked; inspect action status and durable evidence" while 16 other requests are pending, the action already names its frozen request, and that request's confirm page answers not-found until the next turn after one clears re-puts the same frozen card.
- **QUICKSTART** §"Prepare a local finish in the World app" gains the issued-card paragraph and the fixture line `<!-- operator-finish-card-fixture -->`. `TestOperatorFinishRouteWorker` · `card/issued` runs the printed `finish-status` command and compares its output with that printed line, with only `COMMIT-SHA` and `REQUEST-ID` substituted (rule 3k).

## 4. Acceptance, timing and fail sets

All commands run outside a sandbox with the pinned tools from `env.sh`. Every Go test run gets its own isolated `AILANG_STATE_DIR`/`AILANG_CACHE_DIR`. Each wrapper prints `LEG` lines, a firing parser control and `GATE_RESULT`, then `ALL_DONE` last. Return code 1 is an issue, 2 an instrument failure, 77 pending evidence.

````bash outside-commands
STATE="$HOME/.ailang/state/world-iter453"
S="$STATE/plan-scratch"
for M in M1 M2; do
  /bin/bash "$S/gates.sh" "$S/st-$M" "$M" local
  OUTSIDE_SKIP_NAMED=1 /bin/bash "$S/outside.sh" "$S/st-$M" "$M" focused
  /bin/bash "$S/outside.sh" "$S/st-$M" "$M" chrome
  /bin/bash "$S/outside.sh" "$S/st-$M" "$M" whole
done
# The named ledger, with a fresh log directory (outside.sh focused runs it too without OUTSIDE_SKIP_NAMED):
/bin/bash "$S/named-mutants.sh" "$S/st-M2" "$S/named-repeat-$(date +%s)" M2
/bin/bash "$S/named-mutants.sh" "$S/st-M1" "$S/named-repeat-M1-$(date +%s)" M1
````

Measured receipts (raw logs beside each `legs.txt`):

- gates.sh M1 local, `$S/gates.M1.npeaNd`:

````text
LEG scope OK 13 files
LEG gofmt OK 0s
LEG build OK 3s
LEG vet OK 0s
LEG linux-vet OK 2s
LEG test-compile OK 7s
LEG verify-ail OK 72s
LEG semantic-inventory-overlap OK 0s
LEG caller-census OK 5s
LEG accept-fast OK 30s
GATE_RESULT issue=0
ALL_DONE
````

- gates.sh M2 local, `$S/gates.M2.MjLPu6`:

````text
LEG scope OK 16 files
LEG gofmt OK 0s
LEG build OK 1s
LEG vet OK 1s
LEG linux-vet OK 2s
LEG test-compile OK 2s
LEG verify-ail OK 37s
LEG semantic-inventory-overlap OK 0s
LEG caller-census OK 3s
LEG accept-fast OK 31s
GATE_RESULT issue=0
ALL_DONE
````

- outside.sh M1 focused, `$S/outside.M1.focused.QrfGij`:

````text
LEG accept rc=0 ACCEPT_OK M1 outside
LEG accept-race rc=0 ACCEPT_OK M1 outside-race
  LEG ailang-worldd-race-1-base OK 26s load=[5.13 6.08 6.73]
  LEG ailang-worldd-race-1-stage OK 44s load=[7.26 6.48 6.85]
  RACE_READING cmd/ailang-worldd reading=1 added=18.32s base_load=[5.13 6.08 6.73] stage_load=[7.26 6.48 6.85]
  LEG ailang-worldd-race-2-base OK 24s load=[9.65 7.21 7.10]
  LEG ailang-worldd-race-2-stage OK 19s load=[10.00 7.52 7.22]
  RACE_READING cmd/ailang-worldd reading=2 added=2.13s base_load=[9.65 7.21 7.10] stage_load=[10.00 7.52 7.22]
  LEG ailang-worldd-race-3-base OK 21s load=[8.21 7.28 7.14]
  LEG ailang-worldd-race-3-stage OK 20s load=[9.89 7.71 7.30]
  RACE_READING cmd/ailang-worldd reading=3 added=1.32s base_load=[8.21 7.28 7.14] stage_load=[9.89 7.71 7.30]
  RACE_BUDGET cmd/ailang-worldd added_min=1.32s cap=15s readings=18.32,2.13,1.32
  LEG daemon-race-1-base OK 8s load=[8.53 7.55 7.25]
  LEG daemon-race-1-stage OK 8s load=[7.76 7.42 7.21]
  RACE_READING host/daemon reading=1 added=0.12s base_load=[8.53 7.55 7.25] stage_load=[7.76 7.42 7.21]
  LEG daemon-race-2-base OK 8s load=[7.70 7.41 7.20]
  LEG daemon-race-2-stage OK 9s load=[7.07 7.28 7.16]
  RACE_READING host/daemon reading=2 added=0.94s base_load=[7.70 7.41 7.20] stage_load=[7.07 7.28 7.16]
  LEG daemon-race-3-base OK 7s load=[6.51 7.16 7.12]
  LEG daemon-race-3-stage OK 8s load=[6.07 7.05 7.08]
  RACE_READING host/daemon reading=3 added=0.00s base_load=[6.51 7.16 7.12] stage_load=[6.07 7.05 7.08]
  RACE_BUDGET host/daemon added_min=0.00s cap=12s readings=0.12,0.94,0.00
  LEG store-race OK 4s load=[5.29 6.85 7.01]
LEG accept-1777 rc=0 ACCEPT_OK M1 outside-1777
LEG named SKIPPED (OUTSIDE_SKIP_NAMED=1; ledger run separately)
LEG verifygate-plain recorded rc=0 fails=0 396s load=[4.77 6.64 6.93]
LEG broker-subprocess recorded rc=0 fails=0 7s load=[6.77 8.12 7.65]
LEG compare-verifygate-plain OK (stage 0 base 0)
GATE_RESULT issue=0 pending=0
ALL_DONE
````

- outside.sh M2 focused, `$S/outside.M2.focused.upNvTs`:

````text
LEG accept rc=0 ACCEPT_OK M2 outside
LEG accept-race rc=0 ACCEPT_OK M2 outside-race
  LEG ailang-worldd-race-1-base OK 28s load=[5.91 5.58 5.29]
  LEG ailang-worldd-race-1-stage OK 33s load=[5.59 5.52 5.27]
  RACE_READING cmd/ailang-worldd reading=1 added=4.63s base_load=[5.91 5.58 5.29] stage_load=[5.59 5.52 5.27]
  LEG ailang-worldd-race-2-base OK 16s load=[8.49 6.16 5.51]
  LEG ailang-worldd-race-2-stage OK 20s load=[7.05 5.96 5.45]
  RACE_READING cmd/ailang-worldd reading=2 added=3.92s base_load=[8.49 6.16 5.51] stage_load=[7.05 5.96 5.45]
  LEG ailang-worldd-race-3-base OK 17s load=[6.19 5.83 5.41]
  LEG ailang-worldd-race-3-stage OK 21s load=[6.08 5.82 5.42]
  RACE_READING cmd/ailang-worldd reading=3 added=3.65s base_load=[6.19 5.83 5.41] stage_load=[6.08 5.82 5.42]
  RACE_BUDGET cmd/ailang-worldd added_min=3.65s cap=15s readings=4.63,3.92,3.65
  LEG daemon-race-1-base OK 13s load=[6.82 6.00 5.49]
  LEG daemon-race-1-stage OK 11s load=[8.76 6.45 5.66]
  RACE_READING host/daemon reading=1 added=0.11s base_load=[6.82 6.00 5.49] stage_load=[8.76 6.45 5.66]
  LEG daemon-race-2-base OK 7s load=[8.64 6.56 5.71]
  LEG daemon-race-2-stage OK 7s load=[8.35 6.53 5.71]
  RACE_READING host/daemon reading=2 added=0.22s base_load=[8.64 6.56 5.71] stage_load=[8.35 6.53 5.71]
  LEG daemon-race-3-base OK 7s load=[7.44 6.40 5.67]
  LEG daemon-race-3-stage OK 7s load=[7.16 6.36 5.66]
  RACE_READING host/daemon reading=3 added=0.05s base_load=[7.44 6.40 5.67] stage_load=[7.16 6.36 5.66]
  RACE_BUDGET host/daemon added_min=0.05s cap=12s readings=0.11,0.22,0.05
  LEG store-race OK 6s load=[6.75 6.29 5.64]
LEG accept-1777 rc=0 ACCEPT_OK M2 outside-1777
LEG named SKIPPED (OUTSIDE_SKIP_NAMED=1; ledger run separately)
LEG verifygate-plain recorded rc=0 fails=0 232s load=[6.55 6.26 5.65]
LEG broker-subprocess recorded rc=0 fails=0 8s load=[5.93 5.49 5.39]
LEG compare-verifygate-plain OK (stage 0 base 0)
GATE_RESULT issue=0 pending=0
ALL_DONE
````

- outside.sh M1 chrome, `$S/outside.M1.chrome.pdtIfT`:

````text
LEG chrome recorded rc=0 fails=0 10s load=[6.31 8.00 7.61]
--- PASS: TestOperatorStartWalkthroughInChrome (7.57s)
LEG verifygate-plain recorded rc=0 fails=0 489s load=[5.97 7.84 7.56]
LEG broker-subprocess recorded rc=0 fails=0 8s load=[10.72 9.35 8.21]
LEG compare-verifygate-plain OK (stage 0 base 0)
GATE_RESULT issue=0 pending=0
ALL_DONE
````

- outside.sh M2 chrome, `$S/outside.M2.chrome.gjiJ19`:

````text
LEG chrome recorded rc=0 fails=0 9s load=[6.13 5.71 5.49]
--- PASS: TestOperatorStartWalkthroughInChrome (7.03s)
LEG verifygate-plain recorded rc=0 fails=0 324s load=[6.88 5.89 5.55]
LEG broker-subprocess recorded rc=0 fails=0 12s load=[14.34 9.04 6.95]
LEG compare-verifygate-plain OK (stage 0 base 0)
GATE_RESULT issue=0 pending=0
ALL_DONE
````

- outside.sh M2 whole, `$S/outside.M2.whole.dXoNTb`:

````text
LEG cmd-plain recorded rc=1 fails=11 373s load=[4.52 5.20 5.28]
LEG daemon-plain recorded rc=1 fails=4 521s load=[4.52 5.20 5.28]
LEG base-cmd-race recorded rc=0 fails=0 544s load=[6.76 6.01 5.61]
LEG daemon-race recorded rc=1 fails=3 673s load=[6.46 6.38 5.84]
LEG store-plain recorded rc=0 fails=0 17s load=[10.01 8.51 7.38]
LEG store-race recorded rc=0 fails=0 63s load=[8.58 8.28 7.32]
LEG surfacepage-plain recorded rc=0 fails=0 7s load=[8.00 8.20 7.36]
LEG cmd-race recorded rc=0 fails=0 538s load=[6.88 7.77 6.91]
LEG verifygate-plain recorded rc=0 fails=0 371s load=[6.27 7.62 7.30]
LEG broker-plain recorded rc=0 fails=0 280s load=[10.30 8.12 7.51]
LEG compare-cmd-plain OK (stage 11 base 11)
LEG compare-daemon-plain NEW FAIL SET: host/daemon TestSeToolsPackageCacheResolvesRegistryImports
LEG compare-daemon-race OK (stage 3 base 3)
LEG compare-store-plain OK (stage 0 base 0)
LEG compare-store-race OK (stage 0 base 0)
LEG compare-verifygate-plain OK (stage 0 base 0)
LEG compare-broker-plain OK (stage 0 base 0)
LEG compare-surfacepage-plain OK (stage 0 base 0)
LEG compare-cmd-race OK (stage 0 base 0)
LEG cmd-race-race-bound OK 536.554s<=900s
LEG daemon-race-race-bound OK 670.901s<=900s
GATE_RESULT issue=1 pending=0
ALL_DONE
````

- outside.sh M1 whole, `$S/outside.M1.whole.eofxTs`:

````text
LEG cmd-plain recorded rc=1 fails=11 465s load=[5.62 5.61 5.45]
LEG daemon-plain recorded rc=1 fails=4 519s load=[5.62 5.61 5.45]
LEG base-cmd-race recorded rc=0 fails=0 560s load=[7.14 8.13 6.87]
LEG daemon-race recorded rc=1 fails=3 665s load=[7.63 8.12 6.94]
LEG store-plain recorded rc=0 fails=0 14s load=[7.33 7.66 7.32]
LEG store-race recorded rc=0 fails=0 68s load=[7.24 7.62 7.32]
LEG surfacepage-plain recorded rc=0 fails=0 6s load=[7.53 7.64 7.35]
LEG cmd-race recorded rc=0 fails=0 554s load=[7.51 8.12 7.40]
LEG verifygate-plain recorded rc=0 fails=0 353s load=[7.51 7.75 7.42]
LEG broker-plain recorded rc=0 fails=0 289s load=[9.60 7.48 7.21]
LEG compare-cmd-plain OK (stage 11 base 11)
LEG compare-daemon-plain NEW FAIL SET: host/daemon TestSeToolsRunBenchmarkTasksEndToEnd
LEG compare-daemon-race OK (stage 3 base 3)
LEG compare-store-plain OK (stage 0 base 0)
LEG compare-store-race OK (stage 0 base 0)
LEG compare-verifygate-plain OK (stage 0 base 0)
LEG compare-broker-plain OK (stage 0 base 0)
LEG compare-surfacepage-plain OK (stage 0 base 0)
LEG compare-cmd-race OK (stage 0 base 0)
LEG cmd-race-race-bound OK 542.821s<=900s
LEG daemon-race-race-bound OK 655.191s<=900s
GATE_RESULT issue=1 pending=0
ALL_DONE
````

- commit-guards.sh on st-M2 (rehearsal of the M2 commit guard), `commit-guards-rehearsal.out`:

````text
 5:32  up 28 days, 10:51, 4 users, load averages: 6.31 8.00 7.61
SEMANTIC_SHARE_NOT_A_WORKTREE (export rehearsal; the commit run measures it)
COMMIT_GUARDS_OK
RC=0
````

**Attribution of the one new daemon-plain red in each whole run.** The two whole runs ran concurrently with each other and with the M2 Chrome leg (load 5–10). Each recorded one SeTools real-binary test beside the three known SeTools reds: M2 `TestSeToolsPackageCacheResolvesRegistryImports` (`setools_e2e_test.go:1048` "ailang run produced no recognised outcome envelope … exceeded timeout_ms (8s); worker process group killed") and M1 `TestSeToolsRunBenchmarkTasksEndToEnd` (on the charter's load-sensitive list). Both are attributed to the rig, not to S10b:

- Both are real-binary SeTools end-to-end tests in the same files as the three charter reds; the M2 one failed on the broker's 8 s `ailang run` timeout firing under load.
- The M1 stage changes no `host/daemon` production byte (only `surface_operator_card_test.go`); M2 adds three lines to the operator status projection, which no SeTools test reads. Each run's extra red is absent from the other run.
- `TestSeToolsPackageCacheResolvesRegistryImports` alone passed on `st-M2`, on the base export and on `st-M2` again at load 7–10 (`$S/daemon-rerun.txt`): 3.97 s, 3.74 s, 4.46 s.

The controller re-runs `outside.sh "$S/st-M2" M2 whole` on a quiet rig, or that one test, if it wants a green receipt.

Known baseline-only reds are compared as TEXT fail sets, never by rc: the 11 cmd real-binary e2e tests in `CMD_SKIP`; daemon `TestSeToolsDescriptorLiveExactEight`, `TestSeToolsMCPVisibilityFollowsGrants` and `TestSeToolsA2AEndToEnd`; and the charter's load-sensitive list. A new failure in a package S10b does not touch is attributed against that list before any retry.

`host/pins` cannot run on an archive export (`TestReleaseLiteralsExplainedByManifest` needs `git ls-files`). **PENDING — controller to measure on the committed worktree:** `go test -count=1 ./host/pins/`.

## 5. Branch traces and mutation gates

### 5.1 M1 — premises and carried residuals

| Finding or premise | Branch and killing row | Assertion |
|---|---|---|
| Premise 1 label observation (`operator_finish_auth.go:96-104`) | `TestOperatorFinishAuth` · `label-read`, `label-wrong-type`, `label-null`, `label-near-miss`, `label-present`, `write` | The probe's own `gh label list` output is decoded; `has` must equal the row's expectation and every refusal is step 4 with the trace `auth label ` (no later child ran). |
| Premise 2 argv (`operator_finish_card.go:31-41`) | `TestOperatorFinishVerbArgv` · `surface`, `surface-ready`, `typed` | Runner argv == `canonicalFinishArgv` of the CLI's own flag set for two spellings; != `OperatorArgv` for surface rows. |
| Premise 3 selector (`host/store/operator_finish_card.go:145-160`) | `TestNextOperatorFinishCard` · one row per predicate | Selected rows return the action under its owner; every other row is `ErrOperatorMissing`; `cardState` unchanged (the selector never writes). |
| Premise 4 adapter (`operator_finish_card.go:46-58`) | `TestOperatorFinishBodyChecks` · parity + five refusal rows | `DeepEqual` rows and byte-equal `renderReportMarkdown` bodies; each refusal returns `errOperatorFinishJournalBody` and no rows. |
| **C14-then-cancel** (judge-452 rec. 4) | `TestOperatorFinishLinkedCard` · `cancelled-before-consume` (host/daemon) | See the disposition below. |
| **C-01/C-02 split** (rec. 5) | `TestOperatorStartWalkthroughInChrome` · its two harness reads | `__c01` and `__c02` are read one at a time; the failure text is `C-01: a review kept its liveness after a newer Enter` or `C-02: Reconnect stored a body other than the reviewed draft's`. Each Chrome mutant is KILLED only if its own text appears (`expect` in `mutants.json`). |
| **Continuous settle** (rec. 6) | same test · `settle reload`, `settle card` | The condition is polled every 20 ms for 2 s on one document (`performance.timeOrigin` must not change), so a delayed action up to 2 s, or one that reverts inside the window, fails with `settle <name>: changed after N ms` or `navigated`. `counts()` then shows any durable effect. |
| **j06** (controller-reproduced SURVIVED at 452) | `TestOperatorFinishCardLink` · NEW row `confirmed` | EQUIVALENT-PROVEN, see below. |

**C14-then-cancel disposition: accepted, inert, bounded to one, and asserted on the world store.**

- Evidence. The daemon records the world decision at C14 (`host/daemon/surface_confirm.go:213`, `broker.RecordOperatorApproval`) before C15 consumes the row in one credentials transaction (`:224`), whose repeat of the linked-card guard refuses a card whose action was cancelled in between (S10 M2, `host/store/verb_requests.go`). The file header already names the window: "A failure after C14 leaves an approval no row names (inert, design W62) and the row pending" (`surface_confirm.go:9-10`). Design §9 RV1/RV2 keep it: "The pre-existing V3 two-store orphan window can still leave a world decision with no usable row … Runner still requires row-bound evidence plus decision read-back; a standalone world decision cannot claim an action."
- Why it is inert. Every reader of a V3 decision reaches it through the consumed row's `decision_ref` (`cmd/ailang-worldd/episode_finish_surface.go:127-131`: `awaitVerbConfirmation` returns only an approved row, then `readBackFinishDecision(…, got.DecisionRef, …)`). The orphan's row stays pending with no `decision_ref`. The runner has no read-back yet (S10c) and S10c must use the same row-bound path.
- The test now asserts: exactly **one** new approval decision in the world store (`decideRig.decisions`), the credentials state unchanged (the V3 row pending, no `decision_ref`, no approver use, no counter), and that a retry of the same signature is refused 409 at C8b with the whole `confirmState` (credentials and world decisions and head) unchanged, so the orphan stays one. Mutant `s10b-c14-retry` (C8b disabled) is KILLED there: the retry then records a second decision.

**j06 disposition: EQUIVALENT-PROVEN.** Adding `'confirmed'` to `LinkOperatorFinishCard`'s state set cannot change a decision: the schema CHECK `(owner IS NOT NULL) = (state IN ('claimed','running','awaiting-pr-confirmation','uncertain'))` (`host/store/operator_schema.sql:25`) gives every confirmed action a NULL owner, and the same SELECT requires `owner=?` with a non-empty owner (`operator_finish_card.go:42`). The new row `confirmed` (state `confirmed`, owner NULL, observed commit present, built with SQL because no API reaches it) measures each part:

- `j06` alone SURVIVES at `confirmed` (owner refuses);
- `j06-sibling-owner` (the owner bind made always true) alone also refuses at `confirmed` (state refuses) and is KILLED at its own row `owner`;
- `double-j06` (both) links the confirmed action and is KILLED at `confirmed`.

Issuance does not make the state reachable: `NextOperatorFinishCard` selects only `claimed`/`running` or `awaiting-pr-confirmation` (mutant `s10b-sel-state`), and `verifyOperatorFinishPrep` requires `claimed`/`running` under the owner before any link.

### 5.2 M2 — issuance and restart windows

**Issuance (`issueFinishCard`, `cmd/ailang-worldd/operator_finish_card.go:63-119`).** In order:

1. `NextOperatorFinishCard(h.Owner.Nonce, now)`; `ErrOperatorMissing` returns as before.
2. `finishManifestForRow` (the signed action and frozen manifest).
3. Awaiting with no row → `OperatorFinishCard` read-back of the frozen card → `putFinishCard` (step 9). Nothing is re-derived and nothing is read from a served row.
4. Otherwise `planOperatorFinishAuth` + the pinned `prepare` probe, which yields the label observation.
5. The per-episode lock (`OpenOperatorEpisodeLock`, which verifies it).
6. `verifyOperatorFinishPrep` at `min(now, ExpiresAt-1)`: the commit is durable, so the signed deadline proves what was approved (as the observation path does), and the card carries its own key's expiry (design §4.3 step 4).
7. `freezeFinishCard`: journal, start (remote/base equal the manifest), the adapter, the report (`fetchReport`), `renderReportMarkdown` with the commit, the subject title, the scope (`CreateLabel: !hasLabel`, `Draft: !Ready`, 900 s), `finishVerbRequest` with `operatorFinishVerbArgv`, then the 8-byte id and 32-byte challenge from `terminal.random`. Nothing is written.
8. One writer: the live heartbeat owner must equal this runner's, then `LinkOperatorFinishCard` (S10: grammar, observed commit with the same SHA, one `v3-card` step, `awaiting-pr-confirmation`, generation+1).
9. `putFinishCard`: one writer, `PutVerbRequest(card.Row(episode))`, the **only** new V3 put.

| Row | Input | Decision | Test |
|---|---|---|---|
| Write refusals before the link | `too-large` (body sections of bytes JSON spells as six: V10), `entropy-id`, `entropy-challenge`, `entropy-absent`, `busy-store` (writer lock held), `episode-busy`, `episode-lock-unsafe` (mode 0644), `manifest-remote`, `github-tools`, `github-auth`, `heartbeat-unreadable`, `replaced-runner`, `forged-approver`, `start-missing`, `commit-receipt-bad`, `start-changed`, `journal-renamed`, `report-unreadable`, `report-episode`, `body-scrub` | the exact class (and reason text where shared); eight-part state and `cardRows` unchanged; no draw is ever stored | `TestOperatorFinishRouteWorker` · `card/<row>` |
| V3 cap 16 | 16 pending rows for other episodes; prep proof already expired | link lands (awaiting, generation+1, frozen card with the commit SHA), the put is refused (`ErrTooManyPendingVerbRequests` inside `errOperatorFinishCard`), no V3 row; commit, refs and remote unchanged | whole function (after `card/body-scrub`) |
| Restart after the cap clears | the 16 rows deleted | the same frozen bytes, id, challenge, created and expiry are put; no new draw | whole function |
| Issued card | the put row | canonical V3 request that validates; scope SHA/head/base/remote, `CreateLabel` true (fake `gh` prints `[]`), `Draft` = !ready, 900 s scope, body SHA; argv == `operatorFinishVerbArgv`; title == commit subject; body == the terminal render of the journal; 600 s lifetime from the issue time; status reason and `finish-status` name it | `card/issued` |
| Replay | the next turn | `ErrOperatorMissing`, nothing changes | `card/replay` |
| Forged frozen receipt | row absent, receipt names another request | `ErrOperatorConflict`, nothing put | `card/receipt-forged` |
| Restart, card expired | row absent at the card's expiry | `ErrOperatorMissing`, nothing put | `card/restart-expired` |
| Restart, row absent | the row deleted while fresh | re-put byte-identical; no new draw | `card/restart-absent-row` |
| No replay of local work | whole card sequence | `checks == 1`, `outcomes == 1` at the end | whole function |

### 5.3 Equivalence and must-live

- `double-j06` (above) is the only equivalence. Its singles are `j06` (`equivalent-single`, SURVIVED) and `j06-sibling-owner` (`sibling`, KILLED at its own row `owner`, so WRONG-ROW at `confirmed`).
- Removed rather than declared equivalent while compiling: the second `lock.Verify` (`OpenOperatorEpisodeLock` already verifies and issuance lends no descriptor), the selector's `s.phase='observed'` (a reserved commit has a NULL receipt by schema CHECK, so the `json_extract` state test subsumes it), `v3_id IS NULL` in the committed branch (subsumed by the no-`v3-card` test), freeze's own commit-state test (the selector and the link both require it), and `finishRepository` (issuance reuses the auth plan's repository).
- **Must-live controls:** `C-live-copy` (a trailing space in the task label) and `s10b-issue-live` (a trailing space in `errOperatorFinishCard`'s text, which every assertion reads through `errors.Is` or a substring). Both must survive.

### 5.4 Existing tests and helpers edited

| Existing function | Before | After | Named control |
|---|---|---|---|
| `TestOperatorFinishAuth` | 12 rows; the fake `gh` printed nothing for the label lookup | Same 12 rows, each now with `labels ""` (prints `[]`) and `has false` (12 lines gain `, "", false`); a `has` assertion; six new label rows. No assertion removed. | s10b-label-* |
| `TestOperatorFinishToolPins` | `err := prepareOperatorFinish(...)` | `_, err :=` (signature) | — |
| `TestOperatorFinishReadiness` (`operator_finish_runner_test.go`) | fake `gh` printed nothing for `label` | prints `[]` (1 line) | — |
| `TestOperatorFinishRouteWorker` | fake `gh` printed nothing for `label list`; after the hand-off a second `run()` had to return `ErrOperatorMissing` with `checks/outcomes == 1` | fake `gh` prints `[]`; the second-run check moves to the end of the test, after the card sequence: that `run()` now issues the card, so the no-replay property is asserted (`checks == 1 && outcomes == 1`) after every card row instead (3 lines deleted, 9 added). `probe.card` is one added call. | s10b-issue-*, s10b-freeze-* |
| `TestOperatorStartWalkthroughInChrome` | `settle(js)`: one 1 s window checked at its end; one conjoined `wait(__c01 && __c02)` | `settle(name, js)`: 20 ms polling for 2 s on one document; two named reads. 8 deleted lines are the old helper body, the two call lines and the conjoined wait. | C-01, C-02, C-09, C-09-late, C-09-transient, C-10, C-10-late, C-10b, C-live-copy |
| `TestOperatorFinishLinkedCard` (host/daemon) · `cancelled-before-consume` | `credState` unchanged | plus the world-store count and the retry row (0 deleted lines) | s10b-c14-retry |
| `TestOperatorFinishCardLink` (host/store) | 16 rows | plus `confirmed` (0 deleted) | j06, j06-sibling-owner, double-j06 |

No shared helper body changed. New helpers: `cardRows` and `finishRechecks.card` (`operator_finish_issue_test.go`).

### 5.5 Stem selectors and asset inventories

| Touched file | Stem-matched tests run on every stage (`selectors.sh`) |
|---|---|
| `cmd/ailang-worldd/operator_finish_auth{,_test}.go` | `TestOperatorFinishAuth`, `TestOperatorFinishAuthInstall`, `TestOperatorFinishToolPins` |
| `cmd/ailang-worldd/operator_finish_runner{,_test}.go` | `TestOperatorFinishReadiness` |
| `cmd/ailang-worldd/operator_runner.go` | no `operator_runner_test.go` test functions; the runner loop is covered by `TestOperatorFinishRouteWorker` (`f.tick`) and the whole cmd legs |
| `cmd/ailang-worldd/operator_service.go` | `TestOperatorServiceFence`, `TestOperatorServiceOwnership`, `TestRunnerPathRefusalClasses`, `TestOperatorServiceConfig`, `TestOperatorServicePair`, `TestOperatorServiceUpgradePairFence`, `TestOperatorServiceCancelConfirmation`, `TestOperatorRunnerKernelLock`, `TestOperatorServiceWriteScope`, `TestOperatorServiceEnvironment`, `TestOperatorStatusDisconnected` (`TestOperatorServiceStartup` is load-sensitive: whole legs only) |
| `cmd/ailang-worldd/operator_finish_card{,_test}.go` | `TestOperatorFinishVerbArgv`, `TestOperatorFinishBodyChecks`; neighbours `TestOperatorFlagParity`, `TestOperatorParsesLikeTheCLI` (`cliEpisodeFlagSet`) |
| `cmd/ailang-worldd/operator_finish_route_test.go`, `operator_finish_issue_test.go` | `TestOperatorFinishRouteWorker`; the local-finish neighbours `TestOperatorFinishPrep`, `TestOperatorCommitReconcile`, `TestOperatorCommitFailed`, `TestOperatorFinishChecks`, `TestOperatorFinishPrepExpiry`, `TestOperatorFinishJournalOnce` |
| `cmd/ailang-worldd/operator_browser_chrome_test.go` | `TestOperatorStartWalkthroughInChrome`, `TestOperatorFakePresetEligibility` |
| `docs/QUICKSTART.md` | every QUICKSTART reader runs in the whole cmd, daemon and broker legs (`quickstart_*_test.go`, `operator_finish_route_test.go`, `host/broker/exec_quickstart_test.go`, the daemon workspace/workbench readers) |
| `host/store/operator_finish_card{,_test}.go` | `TestNextOperatorFinishCard`, `TestOperatorFinishCardLink`, `TestOperatorFinishLinkedCard`, `TestOperatorFinishLinkedCardSchema9` |
| `host/daemon/surface_operator_read.go` | no stem test file; its readers `TestOperatorReviewRefusesForgedCatalogue`, `TestOperatorReplayConflicts`, `TestOperatorLinksProjection`, `TestOperatorFinishAdmission` (`surface_operator_test.go`, `surface_operator_finish_test.go`) |
| `host/daemon/surface_operator_card_test.go` | `TestOperatorFinishLinkedCard`; confirm neighbours `TestConfirmPOSTGuards`, `TestConfirmPOSTRefusesBeforeAnyWrite`, `TestConfirmPOSTConfirms`, `TestConfirmPOSTRefusedAtC15`, `TestConsumeRefusalOperands` |
| guards (every stage) | store `TestProductionContextRoots`, `TestProductionGoSurface`, `TestCredentialsMethodsRequireADeadline`, `TestNoNewDeadlineFreeStoreReads`, `TestStoreDeadlineGuardDynamic`, `TestOperatorFinishCompletedLaunch`, `TestOperatorClaimRace`, `TestOperatorSchema10`, `TestOperatorSchema10Constraints`, `TestOperatorStepGuards`, `TestPutVerbRequestSupersedes`, `TestPutVerbRequestGrammarCapPrune`, `TestVerbRequestsChecks`. cmd `TestCLICredentialWriterSites`, `TestSessionRootBudgets`, `TestOperatorProductionDeadlines`. daemon `TestDaemonCredentialWriterSites`, `TestDaemonDependencyAllowlist`, `TestDaemonCallerInventoryAliasControl`. broker `TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential`. Whole `host/verifygate`. |

- No golden file, surfacepage asset, CSP, index shell, `app.js`, card JS/CSS, testdata, `.ail`, schema or migration byte changes. The `scope` leg asserts the exact changed-file set, and the whole `host/surfacepage` leg runs the asset-hash tests. No changed file is named in `design_docs/semantic-laws.json` (gates leg `semantic-inventory-overlap`).

### 5.6 Named mutation ledger

KILLED means the named test failed **at its named subtest** (`--- FAIL: Test/subtest`) on the exact stage, outside the sandbox, on the whole test function; a Chrome kill also needs the mutant's own assertion text. WRONG-ROW is not a kill. `INSTRUMENT-FAILURE` means the edit did not apply or did not change the file's hash. Ledgers: M1 `$S/final-ledger-M1` (= `$S/named-M1-run1/ledger`, one full run of the 39 M1 ids on `st-M1`); M2 `$S/final-ledger-M2` (the full 77-id run `$S/named-M2-run1/ledger` on `st-M2`, with the nine ids re-run after their instrument was corrected taken from `$S/named-M2-rerun/ledger`). The first M2 run reported 7 unexpected lines: four mutants whose edits did not compile (`s10b-issue-lock-busy`, `s10b-issue-heartbeat`, `s10b-issue-heartbeat-err`, `s10b-freeze-title`: an unused import or variable, so NOT-A-MUTANT, never counted), two mis-targeted rows (`s10b-issue-reput`'s kill is the whole-function cap restart, which runs before `card/restart-absent-row`; `s10b-freeze-random-id` moves the challenge to the first draw, so `card/entropy-challenge` is its row) and two kind labels (`j06`, `j06-sibling-owner`). Each was corrected in `mutants.json` and re-run on the same stage bytes; the stage did not change between the runs. Each holds a `ledger` file and one raw log per id.

| Exact id | Source anchor | Named test · required subtest | Kind | M1 stage | M2 stage | M3 stage |
|---|---|---|---|---|---|---|
| `s10b-label-ok` | `cmd/ailang-worldd/operator_finish_auth.go:98` | `TestOperatorFinishAuth` · label-read | kill | KILLED | KILLED | KILLED |
| `s10b-label-decode` | `cmd/ailang-worldd/operator_finish_auth.go:98` | `TestOperatorFinishAuth` · label-wrong-type | kill | KILLED | KILLED | KILLED |
| `s10b-label-nil` | `cmd/ailang-worldd/operator_finish_auth.go:98` | `TestOperatorFinishAuth` · label-null | kill | KILLED | KILLED | KILLED |
| `s10b-label-exact` | `cmd/ailang-worldd/operator_finish_auth.go:103` | `TestOperatorFinishAuth` · label-near-miss | kill | KILLED | KILLED | KILLED |
| `s10b-label-or` | `cmd/ailang-worldd/operator_finish_auth.go:103` | `TestOperatorFinishAuth` · label-present | kill | KILLED | KILLED | KILLED |
| `s10b-label-return` | `cmd/ailang-worldd/operator_finish_auth.go:131` | `TestOperatorFinishAuth` · write | kill | KILLED | KILLED | KILLED |
| `s10b-argv-order` | `cmd/ailang-worldd/operator_finish_card.go:22` | `TestOperatorFinishVerbArgv` · surface | kill | KILLED | KILLED | KILLED |
| `s10b-argv-ready` | `cmd/ailang-worldd/operator_finish_card.go:26` | `TestOperatorFinishVerbArgv` · surface-ready | kill | KILLED | KILLED | KILLED |
| `s10b-argv-surface` | `cmd/ailang-worldd/operator_finish_card.go:22` | `TestOperatorFinishVerbArgv` · typed | kill | KILLED | KILLED | KILLED |
| `s10b-body-len` | `cmd/ailang-worldd/operator_finish_card.go:36` | `TestOperatorFinishBodyChecks` · missing-receipt | kill | KILLED | KILLED | KILLED |
| `s10b-body-name` | `cmd/ailang-worldd/operator_finish_card.go:41` | `TestOperatorFinishBodyChecks` · renamed | kill | KILLED | KILLED | KILLED |
| `s10b-body-unsandboxed` | `cmd/ailang-worldd/operator_finish_card.go:41` | `TestOperatorFinishBodyChecks` · unsandboxed-pin | kill | KILLED | KILLED | KILLED |
| `s10b-body-result` | `cmd/ailang-worldd/operator_finish_card.go:41` | `TestOperatorFinishBodyChecks` · unknown-result | kill | KILLED | KILLED | KILLED |
| `s10b-body-passed` | `cmd/ailang-worldd/operator_finish_card.go:44` | `TestOperatorFinishBodyChecks` · (whole function) | kill | KILLED | KILLED | KILLED |
| `s10b-sel-owner` | `host/store/operator_finish_card.go:150` | `TestNextOperatorFinishCard` · other-owner | kill | KILLED | KILLED | RETIRED (anchor replaced in M3) |
| `s10b-sel-kind` | `host/store/operator_finish_card.go:150` | `TestNextOperatorFinishCard` · start-kind | kill | KILLED | KILLED | RETIRED (anchor replaced in M3) |
| `s10b-sel-state` | `host/store/operator_finish_card.go:150` | `TestNextOperatorFinishCard` · uncertain | kill | KILLED | KILLED | KILLED |
| `s10b-sel-commit-state` | `host/store/operator_finish_card.go:152` | `TestNextOperatorFinishCard` · commit-failed | kill | KILLED | KILLED | KILLED |
| `s10b-sel-no-card` | `host/store/operator_finish_card.go:153` | `TestNextOperatorFinishCard` · card-unlinked | kill | KILLED | KILLED | KILLED |
| `s10b-sel-awaiting-identity` | `host/store/operator_finish_card.go:156` | `TestNextOperatorFinishCard` · awaiting-relinked | kill | KILLED | KILLED | KILLED |
| `s10b-sel-awaiting-owner` | `host/store/operator_finish_card.go:156` | `TestNextOperatorFinishCard` · awaiting-other-owner | kill | KILLED | KILLED | KILLED |
| `s10b-sel-expiry` | `host/store/operator_finish_card.go:156` | `TestNextOperatorFinishCard` · awaiting-expired | kill | KILLED | KILLED | KILLED |
| `s10b-sel-row` | `host/store/operator_finish_card.go:157` | `TestNextOperatorFinishCard` · awaiting-row-consumed | kill | KILLED | KILLED | KILLED |
| `s10b-sel-competitor` | `host/store/operator_finish_card.go:157` | `TestNextOperatorFinishCard` · awaiting-competitor | kill | KILLED | KILLED | RETIRED (anchor replaced in M3) |
| `s10b-sel-competitor-pending` | `host/store/operator_finish_card.go:158` | `TestNextOperatorFinishCard` · awaiting-consumed-competitor | kill | KILLED | KILLED | RETIRED (anchor replaced in M3) |
| `s10b-sel-awaiting` | `host/store/operator_finish_card.go:154` | `TestNextOperatorFinishCard` · awaiting-row-absent | kill | KILLED | KILLED | KILLED |
| `j06` | `host/store/operator_finish_card.go:56` | `TestOperatorFinishCardLink` · confirmed | equivalent-single | SURVIVED | SURVIVED | SURVIVED |
| `j06-sibling-owner` | `host/store/operator_finish_card.go:55` | `TestOperatorFinishCardLink` · confirmed | sibling | WRONG-ROW | WRONG-ROW | WRONG-ROW |
| `double-j06` | `host/store/operator_finish_card.go:56` | `TestOperatorFinishCardLink` · confirmed | multi: `j06` + `j06-sibling-owner` | EQUIVALENT-PROVEN | EQUIVALENT-PROVEN | EQUIVALENT-PROVEN |
| `s10b-c14-retry` | `host/daemon/surface_confirm.go:159` | `TestOperatorFinishLinkedCard` · cancelled-before-consume | kill | KILLED | KILLED | KILLED |
| `C-01` | `host/surfacepage/app/app.js:1562` | `TestOperatorStartWalkthroughInChrome` · (whole function) | kill (own text `C-01:`) | KILLED | KILLED | KILLED |
| `C-02` | `host/surfacepage/app/app.js:1476` | `TestOperatorStartWalkthroughInChrome` · (whole function) | kill (own text `C-02:`) | KILLED | KILLED | KILLED |
| `C-09` | `host/surfacepage/app/app.js:3580` | `TestOperatorStartWalkthroughInChrome` · (whole function) | kill (own text `settle reload:`) | KILLED | KILLED | KILLED |
| `C-09-late` | `host/surfacepage/app/app.js:3580` | `TestOperatorStartWalkthroughInChrome` · (whole function) | kill (own text `settle reload:`) | KILLED | KILLED | KILLED |
| `C-09-transient` | `host/surfacepage/app/app.js:3580` | `TestOperatorStartWalkthroughInChrome` · (whole function) | kill (own text `settle reload:`) | KILLED | KILLED | KILLED |
| `C-10` | `host/surfacepage/operator/card.js:102` | `TestOperatorStartWalkthroughInChrome` · (whole function) | kill (own text `settle card:`) | KILLED | KILLED | KILLED |
| `C-10-late` | `host/surfacepage/operator/card.js:102` | `TestOperatorStartWalkthroughInChrome` · (whole function) | kill (own text `settle card:`) | KILLED | KILLED | KILLED |
| `C-10b` | `host/surfacepage/operator/card.js:102` | `TestOperatorStartWalkthroughInChrome` · (whole function) | kill (own text `settle card:`) | KILLED | KILLED | KILLED |
| `C-live-copy` | `host/surfacepage/app/app.js:3551` | `TestOperatorStartWalkthroughInChrome` · (whole function) | live | SURVIVED(must-live) | SURVIVED(must-live) | SURVIVED(must-live) |
| `s10b-issue-branch` | `cmd/ailang-worldd/operator_finish_runner.go:187` | `TestOperatorFinishRouteWorker` · card/too-large | kill | SKIPPED (later milestone) | KILLED | KILLED |
| `s10b-issue-select-err` | `cmd/ailang-worldd/operator_finish_card.go:65` | `TestOperatorFinishRouteWorker` · card/replay | kill | SKIPPED (later milestone) | KILLED | RETIRED (anchor replaced in M3) |
| `s10b-issue-manifest` | `cmd/ailang-worldd/operator_finish_card.go:69` | `TestOperatorFinishRouteWorker` · card/manifest-remote | kill | SKIPPED (later milestone) | KILLED | KILLED |
| `s10b-issue-reput` | `cmd/ailang-worldd/operator_finish_card.go:74` | `TestOperatorFinishRouteWorker` · (whole function) | kill | SKIPPED (later milestone) | KILLED | KILLED |
| `s10b-issue-reput-err` | `cmd/ailang-worldd/operator_finish_card.go:75` | `TestOperatorFinishRouteWorker` · card/receipt-forged | kill | SKIPPED (later milestone) | KILLED | KILLED |
| `s10b-issue-auth-plan` | `cmd/ailang-worldd/operator_finish_card.go:81` | `TestOperatorFinishRouteWorker` · card/github-tools | kill | SKIPPED (later milestone) | KILLED | KILLED |
| `s10b-issue-prepare` | `cmd/ailang-worldd/operator_finish_card.go:85` | `TestOperatorFinishRouteWorker` · card/github-auth | kill | SKIPPED (later milestone) | KILLED | KILLED |
| `s10b-issue-lock-busy` | `cmd/ailang-worldd/operator_finish_card.go:90` | `TestOperatorFinishRouteWorker` · card/episode-busy | kill | SKIPPED (later milestone) | KILLED | KILLED |
| `s10b-issue-lock-err` | `cmd/ailang-worldd/operator_finish_card.go:93` | `TestOperatorFinishRouteWorker` · card/episode-lock-unsafe | kill | SKIPPED (later milestone) | KILLED | KILLED |
| `s10b-issue-verify` | `cmd/ailang-worldd/operator_finish_card.go:99` | `TestOperatorFinishRouteWorker` · card/forged-approver | kill | SKIPPED (later milestone) | KILLED | KILLED |
| `s10b-issue-verify-deadline` | `cmd/ailang-worldd/operator_finish_card.go:99` | `TestOperatorFinishRouteWorker` · (whole function) | kill | SKIPPED (later milestone) | KILLED | KILLED |
| `s10b-issue-heartbeat` | `cmd/ailang-worldd/operator_finish_card.go:110` | `TestOperatorFinishRouteWorker` · card/replaced-runner | kill | SKIPPED (later milestone) | KILLED | KILLED |
| `s10b-issue-heartbeat-err` | `cmd/ailang-worldd/operator_finish_card.go:110` | `TestOperatorFinishRouteWorker` · card/heartbeat-unreadable | kill | SKIPPED (later milestone) | KILLED | KILLED |
| `s10b-issue-link-err` | `cmd/ailang-worldd/operator_finish_card.go:115` | `TestOperatorFinishRouteWorker` · card/replaced-runner | kill | SKIPPED (later milestone) | KILLED | RETIRED (anchor replaced in M3) |
| `s10b-freeze-journal` | `cmd/ailang-worldd/operator_finish_card.go:127` | `TestOperatorFinishRouteWorker` · card/commit-receipt-bad | kill | SKIPPED (later milestone) | KILLED | KILLED |
| `s10b-freeze-start-err` | `cmd/ailang-worldd/operator_finish_card.go:132` | `TestOperatorFinishRouteWorker` · card/start-missing | kill | SKIPPED (later milestone) | KILLED | KILLED |
| `s10b-freeze-start` | `cmd/ailang-worldd/operator_finish_card.go:132` | `TestOperatorFinishRouteWorker` · card/start-changed | kill | SKIPPED (later milestone) | KILLED | KILLED |
| `s10b-freeze-checks` | `cmd/ailang-worldd/operator_finish_card.go:135` | `TestOperatorFinishRouteWorker` · card/journal-renamed | kill | SKIPPED (later milestone) | KILLED | KILLED |
| `s10b-freeze-report` | `cmd/ailang-worldd/operator_finish_card.go:140` | `TestOperatorFinishRouteWorker` · card/report-unreadable | kill | SKIPPED (later milestone) | KILLED | KILLED |
| `s10b-freeze-report-episode` | `cmd/ailang-worldd/operator_finish_card.go:140` | `TestOperatorFinishRouteWorker` · card/report-episode | kill | SKIPPED (later milestone) | KILLED | KILLED |
| `s10b-freeze-render` | `cmd/ailang-worldd/operator_finish_card.go:145` | `TestOperatorFinishRouteWorker` · card/body-scrub | kill | SKIPPED (later milestone) | KILLED | KILLED |
| `s10b-freeze-verb` | `cmd/ailang-worldd/operator_finish_card.go:156` | `TestOperatorFinishRouteWorker` · card/too-large | kill | SKIPPED (later milestone) | KILLED | KILLED |
| `s10b-freeze-random-nil` | `cmd/ailang-worldd/operator_finish_card.go:161` | `TestOperatorFinishRouteWorker` · card/entropy-absent | kill | SKIPPED (later milestone) | KILLED | KILLED |
| `s10b-freeze-random-id` | `cmd/ailang-worldd/operator_finish_card.go:161` | `TestOperatorFinishRouteWorker` · card/entropy-challenge | kill | SKIPPED (later milestone) | KILLED | KILLED |
| `s10b-freeze-random-challenge` | `cmd/ailang-worldd/operator_finish_card.go:161` | `TestOperatorFinishRouteWorker` · card/entropy-challenge | kill | SKIPPED (later milestone) | KILLED | KILLED |
| `s10b-freeze-title` | `cmd/ailang-worldd/operator_finish_card.go:149` | `TestOperatorFinishRouteWorker` · card/issued | kill | SKIPPED (later milestone) | KILLED | KILLED |
| `s10b-freeze-label` | `cmd/ailang-worldd/operator_finish_card.go:152` | `TestOperatorFinishRouteWorker` · card/issued | kill | SKIPPED (later milestone) | KILLED | KILLED |
| `s10b-freeze-draft` | `cmd/ailang-worldd/operator_finish_card.go:152` | `TestOperatorFinishRouteWorker` · card/issued | kill | SKIPPED (later milestone) | KILLED | KILLED |
| `s10b-freeze-scope-expiry` | `cmd/ailang-worldd/operator_finish_card.go:152` | `TestOperatorFinishRouteWorker` · card/issued | kill | SKIPPED (later milestone) | KILLED | KILLED |
| `s10b-freeze-body-commit` | `cmd/ailang-worldd/operator_finish_card.go:143` | `TestOperatorFinishRouteWorker` · card/issued | kill | SKIPPED (later milestone) | KILLED | KILLED |
| `s10b-freeze-argv` | `cmd/ailang-worldd/operator_finish_card.go:154` | `TestOperatorFinishRouteWorker` · card/issued | kill | SKIPPED (later milestone) | KILLED | KILLED |
| `s10b-freeze-created` | `cmd/ailang-worldd/operator_finish_card.go:166` | `TestOperatorFinishRouteWorker` · card/issued | kill | SKIPPED (later milestone) | KILLED | KILLED |
| `s10b-freeze-lifetime` | `cmd/ailang-worldd/operator_finish_card.go:167` | `TestOperatorFinishRouteWorker` · card/issued | kill | SKIPPED (later milestone) | KILLED | KILLED |
| `s10b-put-episode` | `cmd/ailang-worldd/operator_finish_card.go:176` | `TestOperatorFinishRouteWorker` · (whole function) | kill | SKIPPED (later milestone) | KILLED | KILLED |
| `s10b-put-err` | `cmd/ailang-worldd/operator_finish_card.go:178` | `TestOperatorFinishRouteWorker` · (whole function) | kill | SKIPPED (later milestone) | KILLED | KILLED |
| `s10b-status-cli` | `cmd/ailang-worldd/operator_finish_runner.go:386` | `TestOperatorFinishRouteWorker` · card/issued | kill | SKIPPED (later milestone) | KILLED | KILLED |
| `s10b-status-daemon` | `host/daemon/surface_operator_read.go:141` | `TestOperatorFinishRouteWorker` · card/issued | kill | SKIPPED (later milestone) | KILLED | KILLED |
| `s10b-issue-live` | `cmd/ailang-worldd/operator_finish_card.go:24` | `TestOperatorFinishRouteWorker` · (whole function) | live | SKIPPED (later milestone) | SURVIVED(must-live) | SURVIVED(must-live) |
| `m3-own-nonce-only` | `cmd/ailang-worldd/operator_finish_card.go:68` | `TestOperatorFinishRouteWorker` · card/too-large | kill | SKIPPED (later milestone) | — | KILLED |
| `m3-select-err` | `cmd/ailang-worldd/operator_finish_card.go:68` | `TestOperatorFinishRouteWorker` · card/replay | kill | SKIPPED (later milestone) | — | KILLED |
| `m3-reput-live` | `cmd/ailang-worldd/operator_finish_card.go:187` | `TestOperatorFinishRouteWorker` · card/live-owner-not-stolen | kill | SKIPPED (later milestone) | — | KILLED |
| `m3-link-live` | `cmd/ailang-worldd/operator_finish_card.go:111` | `TestOperatorFinishRouteWorker` · card/live-claim-owner | kill | SKIPPED (later milestone) | — | KILLED |
| `m3-link-err` | `cmd/ailang-worldd/operator_finish_card.go:117` | `TestOperatorFinishRouteWorker` · card/replaced-runner | kill | SKIPPED (later milestone) | — | SURVIVED |
| `m3-put-now` | `cmd/ailang-worldd/operator_finish_card.go:191` | `TestOperatorFinishRouteWorker` · card/restart-expired-competitor | kill | SKIPPED (later milestone) | — | KILLED |
| `m3-sel-kind` | `host/store/operator_finish_card.go:153` | `TestNextOperatorFinishCard` · start-kind | kill | SKIPPED (later milestone) | — | KILLED |
| `m3-sel-last-second` | `host/store/operator_finish_card.go:159` | `TestNextOperatorFinishCard` · awaiting-last-second | kill | SKIPPED (later milestone) | — | KILLED |
| `m3-sel-order` | `host/store/operator_finish_card.go:162` | `TestNextOperatorFinishCard` · older-first | kill | SKIPPED (later milestone) | — | KILLED |
| `m3-sel-competitor` | `host/store/operator_finish_card.go:160` | `TestNextOperatorFinishCard` · awaiting-competitor | kill | SKIPPED (later milestone) | — | KILLED |
| `m3-sel-competitor-pending` | `host/store/operator_finish_card.go:161` | `TestNextOperatorFinishCard` · awaiting-consumed-competitor | kill | SKIPPED (later milestone) | — | KILLED |
| `m3-sel-competitor-live` | `host/store/operator_finish_card.go:161` | `TestNextOperatorFinishCard` · awaiting-expired-competitor | kill | SKIPPED (later milestone) | — | KILLED |
| `m3-guard-call` | `host/store/verb_requests.go:136` | `TestPutLinkedVerbRequest` · live-competitor | kill | SKIPPED (later milestone) | — | KILLED |
| `m3-guard-err` | `host/store/operator_finish_card.go:179` | `TestPutLinkedVerbRequest` · store-error | kill | SKIPPED (later milestone) | — | KILLED |
| `m3-guard-linked` | `host/store/operator_finish_card.go:179` | `TestPutLinkedVerbRequest` · live-competitor | kill | SKIPPED (later milestone) | — | KILLED |
| `m3-guard-live` | `host/store/operator_finish_card.go:182` | `TestPutLinkedVerbRequest` · unlinked-action | kill | SKIPPED (later milestone) | — | KILLED |
| `m3-guard-competitor` | `host/store/operator_finish_card.go:185` | `TestPutLinkedVerbRequest` · live-competitor | kill | SKIPPED (later milestone) | — | KILLED |
| `m3-guard-expiry` | `host/store/operator_finish_card.go:177` | `TestPutLinkedVerbRequest` · expired-competitor | kill | SKIPPED (later milestone) | — | KILLED |
| `m3-guard-consumed` | `host/store/operator_finish_card.go:177` | `TestPutLinkedVerbRequest` · consumed-competitor | kill | SKIPPED (later milestone) | — | KILLED |
| `m3-guard-episode` | `host/store/operator_finish_card.go:177` | `TestPutLinkedVerbRequest` · other-episode | kill | SKIPPED (later milestone) | — | KILLED |
| `m3-guard-cmd` | `host/store/verb_requests.go:136` | `TestOperatorFinishRouteWorker` · (whole function) | kill | SKIPPED (later milestone) | — | KILLED |
| `m3-status-cli` | `cmd/ailang-worldd/operator_finish_runner.go:387` | `TestOperatorFinishRouteWorker` · card/issued | kill | SKIPPED (later milestone) | — | KILLED |
| `m3-live` | `host/store/operator_finish_card.go:167` | `TestPutLinkedVerbRequest` · (whole function) | live | SKIPPED (later milestone) | — | SURVIVED(must-live) |

Summary: **M2 stage, 77 ids:** 72 KILLED, 1 EQUIVALENT-PROVEN (`double-j06` = `j06` + `j06-sibling-owner`; `j06` SURVIVED alone at `confirmed`, `j06-sibling-owner` KILLED alone at its own row `owner`, printed WRONG-ROW at `confirmed`), 2 must-live SURVIVED (`C-live-copy`, `s10b-issue-live`), 0 SURVIVED kill mutants, 0 INSTRUMENT-FAILURE, 0 NOT-A-MUTANT, `UNEXPECTED 0`. **M1 stage, 39 ids:** 35 KILLED, the same equivalence triple, 1 must-live; the 38 M2 ids print `SKIPPED (later milestone)`. Every Chrome kill printed its own assertion: `C-01:` / `C-02:` for the split harness, `settle reload: navigated` (C-09, C-09-late at 1500 ms), `settle reload: changed after 714 ms` (C-09-transient, which reverts after 60 ms), `settle card: changed after 331 ms` (C-10), `1511 ms` (C-10-late), `401 ms` (C-10b)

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
section7 (bash apply) syntax=0
env.sh + selectors.sh runtime=0 (sourced under /bin/bash -u)
accept.sh fast M1/M2 runtime=0/0 (inside gates.sh and inside the section 7 rehearsal)
accept.sh outside, outside-race, outside-1777 M1/M2 runtime=0/0 each (inside outside.sh focused)
gates.sh M1 local runtime=0 (re-run after the M1 header comment fix), M2 local runtime=0
outside.sh M1 focused runtime=0, M2 focused runtime=0 (OUTSIDE_SKIP_NAMED=1; ledgers run separately)
outside.sh M1 chrome runtime=0, M2 chrome runtime=0
outside.sh M2 whole runtime=1, M1 whole runtime=1 (one load-attributed daemon SeTools red each, section 4)
snapshot.sh M1/M2 runtime=0/0 (stages into $S/rt-snap, and inside the section 7 rehearsal)
callers.sh M1/M2 runtime=0/0 (CALLER_CENSUS_OK)
commit-guards.sh st-M2 runtime=0 (COMMIT_GUARDS_OK; SEMANTIC_SHARE_NOT_A_WORKTREE on the export)
named-mutants.sh M1 runtime=0 (UNEXPECTED 0, MUTANT_TREE_RESTORED, ALL_DONE); M2 first run runtime=1 (UNEXPECTED 7, corrected, section 5.6); M2 re-run of the nine ids runtime=0
mkpatch.py / render.py / gen_mutants.py / gen_json.py runtime=0
section 7 apply (PLAN_APPLY_MODE=rehearsal) runtime=0 (FINAL_APPLY_RC 0)
````

- `scripts/semantic_share.sh` needs `git ls-files`, so it cannot run on an archive export. It ran read-only in the sprint worktree at base (`GIT_OPTIONAL_LOCKS=0`): rc 0, `--check` rc 0, `bound_laws` 96, `share_all_unique_pct` 6.9 (`$S/semantic-base-worktree.out`); `git status --porcelain` stayed empty. It validates the law inventory only; it has no share threshold. No S10b file is named in the inventory, so the stage result equals base. `test_semantic_share.sh` writes a scratch directory inside the repository, so it was not run in the worktree. **PENDING — controller to measure on the committed M2 worktree** (also inside `commit-guards.sh`): `./scripts/semantic_share.sh --check && ./scripts/test_semantic_share.sh`.

````bash env.sh
STATE="$HOME/.ailang/state/world-iter453"
S="$STATE/plan-scratch"
B=6401807821bd70c656afd5c13f9fab5862901c08
export STATE
export AILANG_BIN="$HOME/.pinned-ailang/ailang" WORLD_REQUIRE_SSH_KEYGEN=1
export WORLD_EXEC_NODE=/opt/homebrew/bin/node WORLD_TOOL_AILANG_BIN="$HOME/.pinned-ailang-tools/v0.54.15/ailang"
export GOPROXY=off GIT_OPTIONAL_LOCKS=0
unset GOFLAGS WORLD_PASSKEY_RECORD_DIR WORLD_CHROME WORLD_REQUIRE_PASSKEY_BROWSER
````

````bash selectors.sh
# Exact selection fragments for iteration 453 (row 243 V4 S10b). Selectors may be combined with |.
CMD_SKIP='^(TestCLIAgainstSeToolsDaemon|TestCLINoGenesisIsNoWorldHead|TestDemoSeedApprovalPacket|TestDemoSeedEndToEnd|TestDemoSeedManifestReferences|TestDemoSeedProofStage|TestDemoSeedReadTestCheck|TestDemoSeedRejectsToolReportRefusals|TestDemoSeedRosterKindMismatchRefuses|TestDemoSeedWhyNamedLinks|TestMarketingStillRoutes)$'
CMD_ROUTE='TestOperatorFinishRouteWorker'
CMD_ADDED='TestOperatorFinishVerbArgv|TestOperatorFinishBodyChecks'
CMD_STEM='TestOperatorFinishAuth|TestOperatorFinishAuthInstall|TestOperatorFinishToolPins|TestOperatorFinishReadiness|TestOperatorServiceFence|TestOperatorServiceOwnership|TestRunnerPathRefusalClasses|TestOperatorServiceConfig|TestOperatorServicePair|TestOperatorServiceUpgradePairFence|TestOperatorServiceCancelConfirmation|TestOperatorRunnerKernelLock|TestOperatorServiceWriteScope|TestOperatorServiceEnvironment|TestOperatorStatusDisconnected|TestOperatorFlagParity|TestOperatorParsesLikeTheCLI|TestOperatorFinishPrep|TestOperatorCommitReconcile|TestOperatorCommitFailed|TestOperatorFinishChecks|TestOperatorFinishPrepExpiry|TestOperatorFinishJournalOnce'
CMD_CHROME_STEM='TestOperatorFakePresetEligibility'
CMD_CHROME='TestOperatorStartWalkthroughInChrome'
CLI_GUARDS='TestCLICredentialWriterSites|TestSessionRootBudgets|TestOperatorProductionDeadlines'
STORE_ADDED='TestNextOperatorFinishCard|TestOperatorFinishCardLink|TestOperatorFinishLinkedCard|TestOperatorFinishLinkedCardSchema9'
# Round 2 (M3): the linked-card put guard and the PutVerbRequest stem tests.
STORE_M3='TestPutLinkedVerbRequest|TestCredentialsSchema9VerbRequests|TestConsumeVerbRequest|TestVerbRequestExpiryBoundary'
STORE_GUARDS='TestProductionContextRoots|TestProductionGoSurface|TestCredentialsMethodsRequireADeadline|TestNoNewDeadlineFreeStoreReads|TestStoreDeadlineGuardDynamic|TestOperatorFinishCompletedLaunch|TestOperatorClaimRace|TestOperatorSchema10|TestOperatorSchema10Constraints|TestOperatorStepGuards|TestPutVerbRequestSupersedes|TestPutVerbRequestGrammarCapPrune|TestVerbRequestsChecks'
DAEMON_ADDED='TestOperatorFinishLinkedCard'
DAEMON_STEM='TestOperatorReviewRefusesForgedCatalogue|TestOperatorReplayConflicts|TestOperatorLinksProjection|TestOperatorFinishAdmission|TestConfirmPOSTGuards|TestConfirmPOSTRefusesBeforeAnyWrite|TestConfirmPOSTConfirms|TestConfirmPOSTRefusedAtC15|TestConsumeRefusalOperands'
DAEMON_GUARDS='TestDaemonCredentialWriterSites|TestDaemonDependencyAllowlist|TestDaemonCallerInventoryAliasControl'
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
case "$M" in M1|M2|M3) ;; *) exit 2;; esac
root=${REHEARSAL_ROOT:-"$S"}
if [ "$M" = M3 ]; then STORE_ADDED="$STORE_ADDED|$STORE_M3"; fi
BASE_TREE=${ACCEPT_BASE_TREE:-"$TOOLS/base-tree"}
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
    note "RACE_READING $pkg reading=$attempt added=${sum}s base_load=[$(tail -1 "$L/${pkg##*/}-race-$attempt-base.load" | sed 's/.*averages: //')] stage_load=[$(tail -1 "$L/${pkg##*/}-race-$attempt-stage.load" | sed 's/.*averages: //')]"
  done
  min=$(sort -n "$totals" | head -1)
  note "RACE_BUDGET $pkg added_min=${min}s cap=${cap}s readings=$(paste -sd, "$totals")"
  awk -v r="$min" -v c="$cap" 'BEGIN { exit !(r<=c) }' || result=1
}
case "$mode" in
  fast)
    compile
    named cmd-focused cmd/ailang-worldd "$CMD_ROUTE|$CMD_ADDED|TestOperatorFinishAuth|TestOperatorFinishReadiness" "$T"
    named store-focused host/store "$STORE_ADDED|$STORE_GUARDS" "$T"
    named daemon-focused host/daemon "$DAEMON_ADDED|$DAEMON_STEM" "$T"
    ;;
  outside)
    compile
    named cmd-focused cmd/ailang-worldd "$CMD_ROUTE|$CMD_ADDED|$CMD_STEM|$CMD_CHROME_STEM|$CLI_GUARDS" "$T"
    named store-focused host/store "$STORE_ADDED|$STORE_GUARDS" "$T"
    named daemon-focused host/daemon "$DAEMON_ADDED|$DAEMON_STEM|$DAEMON_GUARDS" "$T"
    ;;
  outside-race)
    budget cmd/ailang-worldd "$CMD_ROUTE|$CMD_ADDED|TestOperatorFinishAuth" 15 -skip "$CMD_SKIP"
    budget host/daemon "$DAEMON_ADDED|$DAEMON_STEM" 12
    named store-race host/store "$STORE_ADDED" "$T" -race
    ;;
  outside-1777)
    mkdir -m 1777 "$L/t1777" && mkdir -m 0700 "$L/t1777/inside" || exit 2
    TMPDIR="$L/t1777/inside" named cmd-1777 cmd/ailang-worldd "$CMD_ROUTE|$CMD_ADDED|TestOperatorFinishAuth" "$T"
    TMPDIR="$L/t1777/inside" named store-1777 host/store "$STORE_ADDED" "$T"
    TMPDIR="$L/t1777/inside" named daemon-1777 host/daemon "$DAEMON_ADDED" "$T"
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
case "$M" in M1|M2|M3) ;; *) exit 2;; esac
L=$(mktemp -d "$S/gates.$M.XXXXXX") || exit 2
export AILANG_STATE_DIR=$(mktemp -d "$L/state.XXXX") AILANG_CACHE_DIR=$(mktemp -d "$L/cache.XXXX")
echo "GATE_LOGS $L"
issue=0
leg() { local tag=$1 started rc=0; shift; started=$(date +%s); (cd "$T" && "$@") > "$L/$tag.raw" 2>&1 || rc=$?
  if [ "$rc" -eq 0 ]; then echo "LEG $tag OK $(( $(date +%s)-started ))s"; else echo "LEG $tag FAILED rc=$rc ($L/$tag.raw)"; issue=1; fi; }
SNAP_BASE="$TOOLS/base-tree" SNAP_PARENT="$L/snap" /bin/bash "$TOOLS/snapshot.sh" "$T" "$M" > "$L/snapshot.raw" 2>&1 || issue=1
if diff -u "$TOOLS/changed-$M" <(awk '{print $2}' "$L/snap/$M/STATUS") > "$L/scope.diff"; then echo "LEG scope OK $(grep -c . "$TOOLS/changed-$M") files"
else echo "LEG scope FAILED ($L/scope.diff)"; issue=1; fi
gofiles=$(grep '\.go$' "$TOOLS/changed-$M" | tr '\n' ' ')
leg gofmt bash -c "test -z \"\$(gofmt -l $gofiles)\""
leg build go build ./...
leg vet go vet ./...
leg linux-vet env GOOS=linux go vet ./...
leg test-compile go test -count=1 -run '^$' ./cmd/ailang-worldd/ ./host/store/ ./host/daemon/
leg verify-ail ./scripts/verify_ail.sh
# semantic_share.sh needs git ls-files, so on an export it checks that no changed file is one the
# law inventory names; commit-guards.sh runs both scripts on the committed worktree.
leg semantic-inventory-overlap bash -c "! grep -Fq -f <(sed 's|.*/||' '$TOOLS/changed-$M') design_docs/semantic-laws.json"
leg caller-census /bin/bash "$TOOLS/callers.sh" "$TOOLS/base-tree" "$T" "$M"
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
basefile() { if [ -f "$STATE/base/$1.fails" ]; then echo "$STATE/base/$1.fails"; else echo "$L/base-$1.fails"; fi; }
guards() {
  whole verifygate-plain 1500 host/verifygate "$T" -timeout 20m
  whole broker-subprocess 600 host/broker "$T" -timeout 10m -run "^($BROKER_SUBPROCESS)\$"
  compare verifygate-plain "$(basefile verifygate-plain)"
  [ "$(cat "$L/broker-subprocess.rc")" = 0 ] || issue=1
}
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
    export WORLD_CHROME="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" WORLD_REQUIRE_PASSKEY_BROWSER=1
    whole chrome 600 cmd/ailang-worldd "$T" -v -timeout 8m -run "^($CMD_CHROME|$CMD_CHROME_STEM)\$"
    grep -Fq -- "--- PASS: $CMD_CHROME (" "$L/chrome.raw" && [ "$(cat "$L/chrome.rc")" = 0 ] || issue=1
    grep -E -- "^--- (PASS|FAIL): $CMD_CHROME" "$L/chrome.raw" | tee -a "$L/legs.txt"
    unset WORLD_CHROME WORLD_REQUIRE_PASSKEY_BROWSER
    guards
    ;;
  whole)
    # Two lanes keep the rig below the load where the listed load-sensitive fixtures flake.
    (
      whole cmd-plain 2900 cmd/ailang-worldd "$T" -timeout 45m
      whole base-cmd-race 2900 cmd/ailang-worldd "$TOOLS/base-tree" -race -timeout 45m -skip "$CMD_SKIP"
      whole cmd-race 2900 cmd/ailang-worldd "$T" -race -timeout 45m -skip "$CMD_SKIP"
      whole verifygate-plain 1500 host/verifygate "$T" -timeout 20m
      whole broker-plain 1500 host/broker "$T" -timeout 20m
    ) &
    lane=$!
    whole daemon-plain 2900 host/daemon "$T" -timeout 45m
    [ -f "$STATE/base/daemon-race.fails" ] || whole base-daemon-race 2900 host/daemon "$TOOLS/base-tree" -race -timeout 45m
    whole daemon-race 2900 host/daemon "$T" -race -timeout 45m
    whole store-plain 1500 host/store "$T" -timeout 20m
    whole store-race 1500 host/store "$T" -race -timeout 20m
    whole surfacepage-plain 1500 host/surfacepage "$T" -timeout 18m
    wait "$lane"
    for leg in cmd-plain daemon-plain daemon-race store-plain store-race verifygate-plain broker-plain surfacepage-plain; do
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
PLAN1=design_docs/planned/w-world-address-bar-verbs-v4s10b-sprint-plan.md
PLAN2=design_docs/planned/sprint_w-world-address-bar-verbs-v4s10b.json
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
# BASE_TREE STAGE_TREE M1|M2|M3. Production (non-test Go) caller census, base vs stage, with a firing
# positive control, plus production test-hook lines and the subprocess and context-root site
# inventory. CALLER_CENSUS_OK last.
set -u
B=$(cd "$1" && pwd -P) || exit 2
H=$(cd "$2" && pwd -P) || exit 2
M=$3
case "$M" in M1|M2|M3) ;; *) exit 2;; esac
all() { (cd "$1" && find cmd host -name '*.go' ! -name '*_test.go' -print0 | xargs -0 grep -E -nH "$2") | grep -vE ':[0-9]+:func |:[0-9]+:[[:space:]]*//' || true; }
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
printf 'package x\n\nfunc f() {\n\t_ = db.PutVerbRequest(ctx, row, now)\n}\n' > "$ctl/host/control.go"
[ "$(n "$ctl" '\.PutVerbRequest\(')" = 1 ] && echo "CALLER_CENSUS_CONTROL injected=1" || { echo "INSTRUMENT FAILURE: census control"; rm -rf "$ctl"; exit 2; }
rm -rf "$ctl"
if [ "$M" = M1 ]; then two=0; one=1; else two=1; one=2; fi
guard=2; [ "$M" = M3 ] && guard=3 # M3: PutVerbRequest's linked-card put guard repeats operatorCardLive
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
row finish-record 'Phase: "record"' 1 1
row finish-detach 'finishDetach\(' 2 2
row finish-revoke 'revoke\(\)' 2 2
row v3-put '\.PutVerbRequest\(' 1 "$one"
row v3-consume '\.ConsumeVerbRequest\b' 1 1
row card-live-read '\.OperatorCardLive\(' 1 1
row card-live-guard 'operatorCardLive\(' 2 "$guard"
row card-link '\.LinkOperatorFinishCard\(' 0 "$two"
row card-read '\.OperatorFinishCard\(' 0 "$two"
row card-select '\.NextOperatorFinishCard\(' 0 "$two"
row finish-select '\.NextOperatorFinish\(' 1 1
row label-probe-site '"label", "list"' 2 2
row auth-prepare '\.prepare\(ctx\)' 1 "$one"
row reusable-approval 'finishReusableApproval\(' 1 1
row read-back 'readBackFinishDecision\(|pollVerbRequest\(|authority\.RecheckVerb\(' 3 3
hooks=$(diff -ruN -x '*_test.go' "$B/cmd" "$H/cmd"; diff -ruN -x '*_test.go' "$B/host" "$H/host")
# A call that passes a closure (err = runnerWrite(..., func(db ...) is not a hook field.
hook_n=$(printf '%s\n' "$hooks" | grep -E '^\+[^+]' | grep -vE '^\+\t(defer|go|return|if|for) |^\+\t[a-z]+ :?= [A-Za-z.]+\([^)]*, func\(' | grep -cE '^\+(var [A-Za-z_]+ *=.*func|\t[A-Za-z_]+ +func\(|\t[A-Za-z_]+ += .*func)' || true)
ctl_n=$(printf '+var testSeam = func() {}\n' | grep -cE '^\+(var [A-Za-z_]+ *=.*func|\t[A-Za-z_]+ +func\(|\t[A-Za-z_]+ += .*func)' || true)
echo "CALLERS production-test-hooks added=$hook_n want=0 control=$ctl_n"
[ "$hook_n" = 0 ] && [ "$ctl_n" = 1 ] || fail=1
sites() (cd "$1" && find cmd host -name '*.go' ! -name '*_test.go' -print0 | xargs -0 grep -EH '(exec\.Command(Context)?|\.RunIsolated|context\.(Background|TODO|WithoutCancel))\(' | LC_ALL=C sort)
if diff -u <(sites "$B") <(sites "$H"); then echo "SUBPROCESS_AND_CONTEXT_SITE_CENSUS_OK $(sites "$H" | grep -c .)"; else fail=1; fi
[ "$fail" -eq 0 ] || { echo CALLER_CENSUS_FAILED; exit 1; }
echo CALLER_CENSUS_OK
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
rc=0
(cd "$T" && python3 "$TOOLS/bounded.py" 1500 go test -count=1 -timeout 20m ./host/verifygate/ ./host/broker/) > "$L/guards.raw" 2>&1 || rc=$?
python3 "$TOOLS/failset.py" "$L/guards.raw" "$rc" host/verifygate host/broker > "$L/guards.fails" || { echo "INSTRUMENT FAILURE guards"; exit 2; }
cat "$STATE/base/verifygate-plain.fails" "$STATE/base/broker-plain.fails" 2>/dev/null | sort -u > "$L/base.fails"
new=$(comm -13 "$L/base.fails" <(sort -u "$L/guards.fails"))
if [ -n "$new" ]; then echo "COMMIT_GUARDS NEW FAIL SET: $new (load-sensitive list: attribute before retrying)"; exit 1; fi
src=0
(cd "$T" && go test -count=1 -timeout 10m -run "^($BROKER_SUBPROCESS)\$" ./host/broker/) > "$L/subprocess.raw" 2>&1 || src=$?
[ "$src" -eq 0 ] || { echo "COMMIT_GUARDS subprocess-site test rc=$src"; exit 1; }
# semantic_share.sh reads git ls-files: it runs on the committed worktree, never on an export.
if git -C "$T" rev-parse --is-inside-work-tree > /dev/null 2>&1; then
  (cd "$T" && ./scripts/semantic_share.sh --check && ./scripts/test_semantic_share.sh) > "$L/semantic.raw" 2>&1 || { echo "COMMIT_GUARDS semantic_share failed"; exit 1; }
  echo "SEMANTIC_SHARE_OK"
else
  echo "SEMANTIC_SHARE_NOT_A_WORKTREE (export rehearsal; the commit run measures it)"
fi
echo "COMMIT_GUARDS_OK"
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
case "$M" in M1) want='M1';; M2) want='M1|M2';; M3) want='M1|M2|M3';; *) exit 2;; esac
mkdir -p "$LOG" "$TOOLS/iso" || exit 2
W=$(mktemp -d "$TOOLS/iso/mutant-tree.XXXXXX") || exit 2
cp -R "$T/." "$W/" || exit 2
grep -E "^[^#[:space:]]+[[:space:]]+($want)\$" "$IDS" | awk '{print $1}' > "$LOG/ids"
grep -E '^[^#[:space:]]+[[:space:]]+M[0-9]+$' "$IDS" | grep -Ev "[[:space:]]($want)\$" | awk '{print $1" SKIPPED (later milestone)"}' | tee -a "$LOG/ledger"
NO_ALL_DONE=1 python3 "$TOOLS/mutate.py" "$W" "$TOOLS/mutants.json" "$LOG/ids" "$LOG"
rc=$?
cmp -s <(cd "$T" && find . -type f \( -name '*.go' -o -name '*.js' \) | sort | xargs shasum -a 256) \
       <(cd "$W" && find . -type f \( -name '*.go' -o -name '*.js' \) | sort | xargs shasum -a 256) \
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
kill), SURVIVED, NOT-A-MUTANT (does not compile) or INSTRUMENT-FAILURE (the edit did not
apply, the hash did not change, or the run timed out). Every line is also written to LOGDIR/ledger."""
import hashlib, json, os, re, subprocess, sys, tempfile
from pathlib import Path

def classify(text, rc, test, sub, expect=""):
    if re.search(r"\[build failed\]|\[setup failed\]|cannot use|undefined:|declared and not used", text):
        return "NOT-A-MUTANT"
    if re.search(r"panic: test timed out|BOUND EXCEEDED", text):
        return "INSTRUMENT-FAILURE"
    if rc == 0:
        return "SURVIVED"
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
            if hashlib.sha256(p.read_bytes()).hexdigest() == h0:
                ok, why = False, "edit left %s unchanged" % e["path"]
                break
        try:
            if not ok:
                verdict, text = "INSTRUMENT-FAILURE", why
            else:
                env = dict(os.environ)
                env["AILANG_STATE_DIR"] = tempfile.mkdtemp(dir=state, prefix="mst.")
                env["AILANG_CACHE_DIR"] = tempfile.mkdtemp(dir=state, prefix="mca.")
                env.update(m.get("env", {}))
                cmd = ["go", "test", "-count=1", "-timeout", "10m", "-run", "^" + m["test"] + "$", "-v", "./" + m["package"] + "/"]
                p = subprocess.run([sys.executable, str(Path(__file__).with_name("bounded.py")), "660"] + cmd,
                                   cwd=tree, env=env, capture_output=True, text=True)
                text, rc = p.stdout + p.stderr, p.returncode
                verdict = classify(text, rc, m["test"], m.get("subtest", ""), m.get("expect", ""))
        finally:
            for p, b in saved.items():
                p.write_bytes(b)
        (logdir / (mid + ".log")).write_text(text)
        kind = m.get("kind", "kill")
        good = verdict in (("SURVIVED",) if kind == "live" else ("KILLED",))
        if kind == "equivalent-single":
            good = verdict == "SURVIVED"
        if kind == "sibling":
            good = verdict not in ("NOT-A-MUTANT", "INSTRUMENT-FAILURE")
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
  "id": "s10b-label-ok",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_auth.go",
  "old": "if !ok || json.Unmarshal([]byte(listed), &labels) != nil || labels == nil {",
  "new": "if json.Unmarshal([]byte(listed), &labels) != nil || labels == nil {",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishAuth",
  "subtest": "label-read",
  "kind": "kill"
 },
 {
  "id": "s10b-label-decode",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_auth.go",
  "old": "if !ok || json.Unmarshal([]byte(listed), &labels) != nil || labels == nil {",
  "new": "if _ = json.Unmarshal([]byte(listed), &labels); !ok || labels == nil {",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishAuth",
  "subtest": "label-wrong-type",
  "kind": "kill"
 },
 {
  "id": "s10b-label-nil",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_auth.go",
  "old": "json.Unmarshal([]byte(listed), &labels) != nil || labels == nil {",
  "new": "json.Unmarshal([]byte(listed), &labels) != nil {",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishAuth",
  "subtest": "label-null",
  "kind": "kill"
 },
 {
  "id": "s10b-label-exact",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_auth.go",
  "old": "hasLabel = hasLabel || label.Name == \"ailang-world\"",
  "new": "hasLabel = hasLabel || strings.HasPrefix(label.Name, \"ailang-world\")",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishAuth",
  "subtest": "label-near-miss",
  "kind": "kill"
 },
 {
  "id": "s10b-label-or",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_auth.go",
  "old": "hasLabel = hasLabel || label.Name == \"ailang-world\"",
  "new": "hasLabel = label.Name == \"ailang-world\"",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishAuth",
  "subtest": "label-present",
  "kind": "kill"
 },
 {
  "id": "s10b-label-return",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_auth.go",
  "old": "\treturn hasLabel, nil\n",
  "new": "\treturn true, nil\n",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishAuth",
  "subtest": "write",
  "kind": "kill"
 },
 {
  "id": "s10b-argv-order",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "\tif o.ConfirmOnSurface {\n\t\targv = append(argv, \"--confirm-on-surface\")\n\t}\n\targv = append(argv, \"--preset\", o.Preset)\n",
  "new": "\targv = append(argv, \"--preset\", o.Preset)\n\tif o.ConfirmOnSurface {\n\t\targv = append(argv, \"--confirm-on-surface\")\n\t}\n",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishVerbArgv",
  "subtest": "surface",
  "kind": "kill"
 },
 {
  "id": "s10b-argv-ready",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "\tif o.Ready {\n\t\targv = append(argv, \"--ready\")\n\t}\n",
  "new": "",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishVerbArgv",
  "subtest": "surface-ready",
  "kind": "kill"
 },
 {
  "id": "s10b-argv-surface",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "\tif o.ConfirmOnSurface {\n\t\targv = append(argv, \"--confirm-on-surface\")",
  "new": "\tif true {\n\t\targv = append(argv, \"--confirm-on-surface\")",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishVerbArgv",
  "subtest": "typed",
  "kind": "kill"
 },
 {
  "id": "s10b-body-len",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "\tif len(journal) != len(pinned) {\n\t\treturn nil, errOperatorFinishJournalBody\n\t}\n",
  "new": "",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishBodyChecks",
  "subtest": "missing-receipt",
  "kind": "kill"
 },
 {
  "id": "s10b-body-name",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "if receipt.Name != pinned[i].Name || pinned[i].Unsandboxed ||",
  "new": "if pinned[i].Unsandboxed ||",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishBodyChecks",
  "subtest": "renamed",
  "kind": "kill"
 },
 {
  "id": "s10b-body-unsandboxed",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "if receipt.Name != pinned[i].Name || pinned[i].Unsandboxed ||",
  "new": "if receipt.Name != pinned[i].Name ||",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishBodyChecks",
  "subtest": "unsandboxed-pin",
  "kind": "kill"
 },
 {
  "id": "s10b-body-result",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": " || receipt.Result != \"passed\" && receipt.Result != \"failed\" {",
  "new": " {",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishBodyChecks",
  "subtest": "unknown-result",
  "kind": "kill"
 },
 {
  "id": "s10b-body-passed",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "Passed: receipt.Result == \"passed\"",
  "new": "Passed: true",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishBodyChecks",
  "subtest": "",
  "kind": "kill"
 },
 {
  "id": "s10b-sel-owner",
  "milestone": "M1",
  "path": "host/store/operator_finish_card.go",
  "old": "WHERE kind='finish' AND owner=? AND (state IN",
  "new": "WHERE kind='finish' AND ? IS NOT NULL AND (state IN",
  "package": "host/store",
  "test": "TestNextOperatorFinishCard",
  "subtest": "other-owner",
  "kind": "kill"
 },
 {
  "id": "s10b-sel-kind",
  "milestone": "M1",
  "path": "host/store/operator_finish_card.go",
  "old": "WHERE kind='finish' AND owner=? AND (state IN",
  "new": "WHERE owner=? AND (state IN",
  "package": "host/store",
  "test": "TestNextOperatorFinishCard",
  "subtest": "start-kind",
  "kind": "kill"
 },
 {
  "id": "s10b-sel-state",
  "milestone": "M1",
  "path": "host/store/operator_finish_card.go",
  "old": "(state IN ('claimed','running')\n",
  "new": "(state IN ('claimed','running','uncertain')\n",
  "package": "host/store",
  "test": "TestNextOperatorFinishCard",
  "subtest": "uncertain",
  "kind": "kill"
 },
 {
  "id": "s10b-sel-commit-state",
  "milestone": "M1",
  "path": "host/store/operator_finish_card.go",
  "old": "\t\t\tAND json_extract(s.receipt,'$.state')='local-commit-done')",
  "new": "\t\t\tAND 1)",
  "package": "host/store",
  "test": "TestNextOperatorFinishCard",
  "subtest": "commit-failed",
  "kind": "kill"
 },
 {
  "id": "s10b-sel-no-card",
  "milestone": "M1",
  "path": "host/store/operator_finish_card.go",
  "old": "\t\tAND NOT EXISTS (SELECT 1 FROM operator_action_steps s WHERE s.action_id=operator_actions.id AND s.kind='v3-card')\n",
  "new": "\n",
  "package": "host/store",
  "test": "TestNextOperatorFinishCard",
  "subtest": "card-unlinked",
  "kind": "kill"
 },
 {
  "id": "s10b-sel-awaiting-identity",
  "milestone": "M1",
  "path": "host/store/operator_finish_card.go",
  "old": "\t\t\tAND s.identity=operator_actions.v3_id AND s.owner=",
  "new": "\t\t\tAND s.owner=",
  "package": "host/store",
  "test": "TestNextOperatorFinishCard",
  "subtest": "awaiting-relinked",
  "kind": "kill"
 },
 {
  "id": "s10b-sel-awaiting-owner",
  "milestone": "M1",
  "path": "host/store/operator_finish_card.go",
  "old": "AND s.owner=operator_actions.owner AND json_extract",
  "new": "AND json_extract",
  "package": "host/store",
  "test": "TestNextOperatorFinishCard",
  "subtest": "awaiting-other-owner",
  "kind": "kill"
 },
 {
  "id": "s10b-sel-expiry",
  "milestone": "M1",
  "path": "host/store/operator_finish_card.go",
  "old": "json_extract(s.receipt,'$.expiresAt')>?)",
  "new": "json_extract(s.receipt,'$.expiresAt')>=?)",
  "package": "host/store",
  "test": "TestNextOperatorFinishCard",
  "subtest": "awaiting-expired",
  "kind": "kill"
 },
 {
  "id": "s10b-sel-row",
  "milestone": "M1",
  "path": "host/store/operator_finish_card.go",
  "old": "WHERE v.request_id=operator_actions.v3_id\n\t\t\tOR v.episode_id",
  "new": "WHERE 0\n\t\t\tOR v.episode_id",
  "package": "host/store",
  "test": "TestNextOperatorFinishCard",
  "subtest": "awaiting-row-consumed",
  "kind": "kill"
 },
 {
  "id": "s10b-sel-competitor",
  "milestone": "M1",
  "path": "host/store/operator_finish_card.go",
  "old": "\n\t\t\tOR v.episode_id=operator_actions.episode_id AND v.consumed_at IS NULL))",
  "new": "))",
  "package": "host/store",
  "test": "TestNextOperatorFinishCard",
  "subtest": "awaiting-competitor",
  "kind": "kill"
 },
 {
  "id": "s10b-sel-competitor-pending",
  "milestone": "M1",
  "path": "host/store/operator_finish_card.go",
  "old": "v.episode_id=operator_actions.episode_id AND v.consumed_at IS NULL))",
  "new": "v.episode_id=operator_actions.episode_id))",
  "package": "host/store",
  "test": "TestNextOperatorFinishCard",
  "subtest": "awaiting-consumed-competitor",
  "kind": "kill"
 },
 {
  "id": "s10b-sel-awaiting",
  "milestone": "M1",
  "path": "host/store/operator_finish_card.go",
  "old": "\t\tOR state='awaiting-pr-confirmation'\n",
  "new": "\t\tOR state='uncertain'\n",
  "package": "host/store",
  "test": "TestNextOperatorFinishCard",
  "subtest": "awaiting-row-absent",
  "kind": "kill"
 },
 {
  "id": "j06",
  "milestone": "M1",
  "path": "host/store/operator_finish_card.go",
  "old": "AND kind='finish' AND state IN ('claimed','running') AND v3_id IS NULL`",
  "new": "AND kind='finish' AND state IN ('claimed','running','confirmed') AND v3_id IS NULL`",
  "package": "host/store",
  "test": "TestOperatorFinishCardLink",
  "subtest": "confirmed",
  "kind": "equivalent-single"
 },
 {
  "id": "j06-sibling-owner",
  "milestone": "M1",
  "path": "host/store/operator_finish_card.go",
  "old": "WHERE id=? AND digest=? AND generation=? AND owner=?\n\t\tAND kind='finish'",
  "new": "WHERE id=? AND digest=? AND generation=? AND ? IS NOT NULL\n\t\tAND kind='finish'",
  "package": "host/store",
  "test": "TestOperatorFinishCardLink",
  "subtest": "confirmed",
  "kind": "sibling"
 },
 {
  "id": "double-j06",
  "milestone": "M1",
  "double": [
   "j06",
   "j06-sibling-owner"
  ],
  "package": "host/store",
  "test": "TestOperatorFinishCardLink",
  "subtest": "confirmed",
  "kind": "kill"
 },
 {
  "id": "s10b-c14-retry",
  "milestone": "M1",
  "path": "host/daemon/surface_confirm.go",
  "old": "\tif err := ro.OperatorCardLive(ctx, id); err != nil {",
  "new": "\tif err := error(nil); err != nil {",
  "package": "host/daemon",
  "test": "TestOperatorFinishLinkedCard",
  "subtest": "cancelled-before-consume",
  "kind": "kill"
 },
 {
  "id": "C-01",
  "milestone": "M1",
  "path": "host/surfacepage/app/app.js",
  "old": "review: p => fx.act.review(p, current) });",
  "new": "review: p => fx.act.review(p, () => true) });",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorStartWalkthroughInChrome",
  "subtest": "",
  "kind": "kill",
  "env": {
   "WORLD_CHROME": "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
   "WORLD_REQUIRE_PASSKEY_BROWSER": "1"
  },
  "expect": "C-01:"
 },
 {
  "id": "C-02",
  "milestone": "M1",
  "path": "host/surfacepage/app/app.js",
  "old": "body: draft?.body ?? panel.body",
  "new": "body: panel.body",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorStartWalkthroughInChrome",
  "subtest": "",
  "kind": "kill",
  "env": {
   "WORLD_CHROME": "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
   "WORLD_REQUIRE_PASSKEY_BROWSER": "1"
  },
  "expect": "C-02:"
 },
 {
  "id": "C-09",
  "milestone": "M1",
  "path": "host/surfacepage/app/app.js",
  "old": "  if (outstandingOperatorRequest) {\n    const turn = barTurn;",
  "new": "  if (outstandingOperatorRequest) {\n    const turn = barTurn; setTimeout(()=>document.getElementById('operator-request').click(),300);",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorStartWalkthroughInChrome",
  "subtest": "",
  "kind": "kill",
  "env": {
   "WORLD_CHROME": "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
   "WORLD_REQUIRE_PASSKEY_BROWSER": "1"
  },
  "expect": "settle reload:"
 },
 {
  "id": "C-09-late",
  "milestone": "M1",
  "path": "host/surfacepage/app/app.js",
  "old": "  if (outstandingOperatorRequest) {\n    const turn = barTurn;",
  "new": "  if (outstandingOperatorRequest) {\n    const turn = barTurn; setTimeout(()=>document.getElementById('operator-request').click(),1500);",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorStartWalkthroughInChrome",
  "subtest": "",
  "kind": "kill",
  "env": {
   "WORLD_CHROME": "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
   "WORLD_REQUIRE_PASSKEY_BROWSER": "1"
  },
  "expect": "settle reload:"
 },
 {
  "id": "C-09-transient",
  "milestone": "M1",
  "path": "host/surfacepage/app/app.js",
  "old": "  if (outstandingOperatorRequest) {\n    const turn = barTurn;",
  "new": "  if (outstandingOperatorRequest) {\n    const turn = barTurn; setTimeout(()=>{const i=document.getElementById('operator-request-info'); i.textContent='x'; setTimeout(()=>{i.textContent=''},60);},700);",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorStartWalkthroughInChrome",
  "subtest": "",
  "kind": "kill",
  "env": {
   "WORLD_CHROME": "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
   "WORLD_REQUIRE_PASSKEY_BROWSER": "1"
  },
  "expect": "settle reload:"
 },
 {
  "id": "C-10",
  "milestone": "M1",
  "path": "host/surfacepage/operator/card.js",
  "old": "  $('operator-title').focus();",
  "new": "  if (ceremony) setTimeout(()=>$('operator-sign').click(),300);\n  $('operator-title').focus();",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorStartWalkthroughInChrome",
  "subtest": "",
  "kind": "kill",
  "env": {
   "WORLD_CHROME": "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
   "WORLD_REQUIRE_PASSKEY_BROWSER": "1"
  },
  "expect": "settle card:"
 },
 {
  "id": "C-10-late",
  "milestone": "M1",
  "path": "host/surfacepage/operator/card.js",
  "old": "  $('operator-title').focus();",
  "new": "  if (ceremony) setTimeout(()=>$('operator-sign').click(),1500);\n  $('operator-title').focus();",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorStartWalkthroughInChrome",
  "subtest": "",
  "kind": "kill",
  "env": {
   "WORLD_CHROME": "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
   "WORLD_REQUIRE_PASSKEY_BROWSER": "1"
  },
  "expect": "settle card:"
 },
 {
  "id": "C-10b",
  "milestone": "M1",
  "path": "host/surfacepage/operator/card.js",
  "old": "  $('operator-title').focus();",
  "new": "  if (ceremony) setTimeout(()=>$('operator-key').click(),400);\n  $('operator-title').focus();",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorStartWalkthroughInChrome",
  "subtest": "",
  "kind": "kill",
  "env": {
   "WORLD_CHROME": "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
   "WORLD_REQUIRE_PASSKEY_BROWSER": "1"
  },
  "expect": "settle card:"
 },
 {
  "id": "C-live-copy",
  "milestone": "M1",
  "path": "host/surfacepage/app/app.js",
  "old": "label.textContent = 'Task (1–8192 UTF-8 bytes)';",
  "new": "label.textContent = 'Task (1–8192 UTF-8 bytes) ';",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorStartWalkthroughInChrome",
  "subtest": "",
  "kind": "live",
  "env": {
   "WORLD_CHROME": "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
   "WORLD_REQUIRE_PASSKEY_BROWSER": "1"
  }
 },
 {
  "id": "s10b-issue-branch",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_runner.go",
  "old": "\tif errors.Is(err, store.ErrOperatorMissing) {\n\t\treturn e.issueFinishCard",
  "new": "\tif false && errors.Is(err, store.ErrOperatorMissing) {\n\t\treturn e.issueFinishCard",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/too-large",
  "kind": "kill"
 },
 {
  "id": "s10b-issue-select-err",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "\trow, err := ro.NextOperatorFinishCard(ctx, h.Owner.Nonce, src.clock())\n\tif err != nil {\n\t\treturn err\n\t}\n",
  "new": "\trow, _ := ro.NextOperatorFinishCard(ctx, h.Owner.Nonce, src.clock())\n",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/replay",
  "kind": "kill"
 },
 {
  "id": "s10b-issue-manifest",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "\ta, m, _, err := finishManifestForRow(c, row)\n\tif err != nil {\n\t\treturn err\n\t}\n",
  "new": "\ta, m, _, _ := finishManifestForRow(c, row)\n",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/manifest-remote",
  "kind": "kill"
 },
 {
  "id": "s10b-issue-reput",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "\tif row.State == \"awaiting-pr-confirmation\" {",
  "new": "\tif false {",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "",
  "kind": "kill"
 },
 {
  "id": "s10b-issue-reput-err",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "\t\tcard, err := ro.OperatorFinishCard(ctx, cas)\n\t\tif err != nil {\n\t\t\treturn err\n\t\t}\n",
  "new": "\t\tcard, _ := ro.OperatorFinishCard(ctx, cas)\n",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/receipt-forged",
  "kind": "kill"
 },
 {
  "id": "s10b-issue-auth-plan",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "\tauth, err := planOperatorFinishAuth(c, m.Remote.URL)\n\tif err != nil {\n\t\treturn err\n\t}\n",
  "new": "\tauth, _ := planOperatorFinishAuth(c, m.Remote.URL)\n",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/github-tools",
  "kind": "kill"
 },
 {
  "id": "s10b-issue-prepare",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "\thasLabel, err := auth.prepare(ctx)\n\tif err != nil {\n\t\treturn err\n\t}\n",
  "new": "\thasLabel, _ := auth.prepare(ctx)\n",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/github-auth",
  "kind": "kill"
 },
 {
  "id": "s10b-issue-lock-busy",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "\tif errors.Is(err, syscall.EWOULDBLOCK) {\n\t\treturn operatorFinishBusy(row.ID)",
  "new": "\tif errors.Is(err, syscall.EINVAL) {\n\t\treturn operatorFinishBusy(row.ID)",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/episode-busy",
  "kind": "kill"
 },
 {
  "id": "s10b-issue-lock-err",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "\tif err != nil {\n\t\treturn err\n\t}\n\tdefer lock.Close()",
  "new": "\tdefer lock.Close()",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/episode-lock-unsafe",
  "kind": "kill"
 },
 {
  "id": "s10b-issue-verify",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "\tif _, err := verifyOperatorFinishPrep(ctx, ro, a, min(src.clock(), row.ExpiresAt-1), cas, row.Owner); err != nil {\n\t\treturn err\n\t}\n",
  "new": "",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/forged-approver",
  "kind": "kill"
 },
 {
  "id": "s10b-issue-verify-deadline",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "min(src.clock(), row.ExpiresAt-1)",
  "new": "src.clock()",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "",
  "kind": "kill"
 },
 {
  "id": "s10b-issue-heartbeat",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "if err != nil || live.Owner != h.Owner {",
  "new": "if err != nil || live.Owner != h.Owner && false {",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/replaced-runner",
  "kind": "kill"
 },
 {
  "id": "s10b-issue-heartbeat-err",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "if err != nil || live.Owner != h.Owner {",
  "new": "if err != nil && false || live.Owner != h.Owner {",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/heartbeat-unreadable",
  "kind": "kill"
 },
 {
  "id": "s10b-issue-link-err",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "\tif err != nil {\n\t\treturn errors.Join(errOperatorFinishCard, err)\n\t}\n\treturn putFinishCard(e, c, card, row.Episode, src.clock())\n}",
  "new": "\treturn putFinishCard(e, c, card, row.Episode, src.clock())\n}",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/replaced-runner",
  "kind": "kill"
 },
 {
  "id": "s10b-freeze-journal",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "\tj, err := ro.ReadOperatorFinishJournal(ctx, operatorPreparationCAS(row))\n\tif err != nil {\n\t\treturn card, errOperatorFinishUncertain\n\t}\n",
  "new": "\tj, _ := ro.ReadOperatorFinishJournal(ctx, operatorPreparationCAS(row))\n",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/commit-receipt-bad",
  "kind": "kill"
 },
 {
  "id": "s10b-freeze-start-err",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "if err != nil || start == nil || start.Remote != m.Remote",
  "new": "if start.Remote != m.Remote",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/start-missing",
  "kind": "kill"
 },
 {
  "id": "s10b-freeze-start",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": " || start.Remote != m.Remote || start.Base != m.Base {",
  "new": " {",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/start-changed",
  "kind": "kill"
 },
 {
  "id": "s10b-freeze-checks",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "\tchecks, err := operatorFinishBodyChecks(j.Checks, m.Checks)\n\tif err != nil {\n\t\treturn card, err\n\t}\n",
  "new": "\tchecks, _ := operatorFinishBodyChecks(j.Checks, m.Checks)\n",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/journal-renamed",
  "kind": "kill"
 },
 {
  "id": "s10b-freeze-report",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "\tif err != nil || rep.Episode != m.Episode {",
  "new": "\tif rep.Episode != m.Episode {",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/report-unreadable",
  "kind": "kill"
 },
 {
  "id": "s10b-freeze-report-episode",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "\tif err != nil || rep.Episode != m.Episode {",
  "new": "\tif err != nil {",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/report-episode",
  "kind": "kill"
 },
 {
  "id": "s10b-freeze-render",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "\tif err != nil {\n\t\treturn card, errors.Join(errOperatorFinishCard, err)\n\t}\n\t// The reviewed message",
  "new": "\t// The reviewed message",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/body-scrub",
  "kind": "kill"
 },
 {
  "id": "s10b-freeze-verb",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "\tif err != nil {\n\t\treturn card, errors.Join(errOperatorFinishCard, err)\n\t}\n\tvar id [8]byte",
  "new": "\tvar id [8]byte",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/too-large",
  "kind": "kill"
 },
 {
  "id": "s10b-freeze-random-nil",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "if e.terminal.random == nil || e.terminal.random(id[:])",
  "new": "if e.terminal.random(id[:])",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/entropy-absent",
  "kind": "kill"
 },
 {
  "id": "s10b-freeze-random-id",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "e.terminal.random == nil || e.terminal.random(id[:]) != nil || e.terminal",
  "new": "e.terminal.random == nil || e.terminal",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/entropy-challenge",
  "kind": "kill"
 },
 {
  "id": "s10b-freeze-random-challenge",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": " || e.terminal.random(challenge[:]) != nil {",
  "new": " {",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/entropy-challenge",
  "kind": "kill"
 },
 {
  "id": "s10b-freeze-title",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "title, _, _ := strings.Cut(m.Commit.Message, \"\\n\\n\")",
  "new": "title, _, _ := strings.Cut(m.Commit.Message, \"\\x00\")",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/issued",
  "kind": "kill"
 },
 {
  "id": "s10b-freeze-label",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "CreateLabel: !hasLabel",
  "new": "CreateLabel: hasLabel",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/issued",
  "kind": "kill"
 },
 {
  "id": "s10b-freeze-draft",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "Draft: !a.Options.Ready",
  "new": "Draft: a.Options.Ready",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/issued",
  "kind": "kill"
 },
 {
  "id": "s10b-freeze-scope-expiry",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "ExpiresAt: now + 900}",
  "new": "ExpiresAt: now + 901}",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/issued",
  "kind": "kill"
 },
 {
  "id": "s10b-freeze-body-commit",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "reportAdditions{Checks: checks, Commit: j.Commit.SHA,",
  "new": "reportAdditions{Checks: checks, Commit: \"\",",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/issued",
  "kind": "kill"
 },
 {
  "id": "s10b-freeze-argv",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "argv: operatorFinishVerbArgv(m.Episode, a.Options),",
  "new": "argv: approval.OperatorArgv(\"finish\", m.Episode, a.Options),",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/issued",
  "kind": "kill"
 },
 {
  "id": "s10b-freeze-created",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "Challenge: hex.EncodeToString(challenge[:]), CreatedAt: now,",
  "new": "Challenge: hex.EncodeToString(challenge[:]), CreatedAt: now - 1,",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/issued",
  "kind": "kill"
 },
 {
  "id": "s10b-freeze-lifetime",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "ExpiresAt: now + int64(approval.VerbRequestLifetime/time.Second)}, nil",
  "new": "ExpiresAt: now + 1 + int64(approval.VerbRequestLifetime/time.Second)}, nil",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/issued",
  "kind": "kill"
 },
 {
  "id": "s10b-put-episode",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "return db.PutVerbRequest(write, card.Row(episode), now)",
  "new": "return db.PutVerbRequest(write, card.Row(episode+\"x\"), now)",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "",
  "kind": "kill"
 },
 {
  "id": "s10b-put-err",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "\tif err != nil {\n\t\treturn errors.Join(errOperatorFinishCard, err)\n\t}\n\treturn nil\n}",
  "new": "\t_ = err\n\treturn nil\n}",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "",
  "kind": "kill"
 },
 {
  "id": "s10b-status-cli",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_runner.go",
  "old": "\tif j.Commit.State == store.OperatorLocalCommitDone && row.State == \"awaiting-pr-confirmation\" {",
  "new": "\tif false {",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/issued",
  "kind": "kill"
 },
 {
  "id": "s10b-status-daemon",
  "milestone": "M2",
  "path": "host/daemon/surface_operator_read.go",
  "old": "\t\t\tif row.State == \"awaiting-pr-confirmation\" {",
  "new": "\t\t\tif false {",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/issued",
  "kind": "kill"
 },
 {
  "id": "s10b-issue-live",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "var errOperatorFinishCard = errors.New(\"PR confirmation was not issued; the local commit is retained\")",
  "new": "var errOperatorFinishCard = errors.New(\"PR confirmation was not issued; the local commit is retained \")",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "",
  "kind": "live"
 },
 {
  "id": "m3-own-nonce-only",
  "milestone": "M3",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "\trow, err := ro.NextOperatorFinishCard(ctx, src.clock())\n\tif err != nil {\n\t\treturn err\n\t}\n",
  "new": "\trow, err := ro.NextOperatorFinishCard(ctx, src.clock())\n\tif err != nil {\n\t\treturn err\n\t}\n\tif row.Owner != h.Owner.Nonce {\n\t\treturn store.ErrOperatorMissing\n\t}\n",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/too-large",
  "kind": "kill"
 },
 {
  "id": "m3-select-err",
  "milestone": "M3",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "\trow, err := ro.NextOperatorFinishCard(ctx, src.clock())\n\tif err != nil {\n\t\treturn err\n\t}\n",
  "new": "\trow, _ := ro.NextOperatorFinishCard(ctx, src.clock())\n",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/replay",
  "kind": "kill"
 },
 {
  "id": "m3-reput-live",
  "milestone": "M3",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "\t\tdefer cancel()\n\t\tif err := liveRunner(write, db, h); err != nil {\n\t\t\treturn err\n\t\t}\n\t\treturn db.PutVerbRequest(",
  "new": "\t\tdefer cancel()\n\t\treturn db.PutVerbRequest(",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/live-owner-not-stolen",
  "kind": "kill"
 },
 {
  "id": "m3-link-live",
  "milestone": "M3",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "\t\tdefer cancel()\n\t\tif err := liveRunner(write, db, h); err != nil {\n\t\t\treturn err\n\t\t}\n\t\treturn db.LinkOperatorFinishCard(",
  "new": "\t\tdefer cancel()\n\t\treturn db.LinkOperatorFinishCard(",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/live-claim-owner",
  "kind": "kill"
 },
 {
  "id": "m3-link-err",
  "milestone": "M3",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "\tif err != nil {\n\t\treturn errors.Join(errOperatorFinishCard, err)\n\t}\n\treturn putFinishCard(e, c, h, card, row.Episode, src.clock())\n}",
  "new": "\treturn putFinishCard(e, c, h, card, row.Episode, src.clock())\n}",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/replaced-runner",
  "kind": "kill"
 },
 {
  "id": "m3-put-now",
  "milestone": "M3",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "return db.PutVerbRequest(write, card.Row(episode), now)",
  "new": "return db.PutVerbRequest(write, card.Row(episode), card.CreatedAt)",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/restart-expired-competitor",
  "kind": "kill"
 },
 {
  "id": "m3-sel-kind",
  "milestone": "M3",
  "path": "host/store/operator_finish_card.go",
  "old": "\t\tWHERE kind='finish' AND (state IN ('claimed','running')",
  "new": "\t\tWHERE (state IN ('claimed','running')",
  "package": "host/store",
  "test": "TestNextOperatorFinishCard",
  "subtest": "start-kind",
  "kind": "kill"
 },
 {
  "id": "m3-sel-last-second",
  "milestone": "M3",
  "path": "host/store/operator_finish_card.go",
  "old": "json_extract(s.receipt,'$.expiresAt')>?)",
  "new": "json_extract(s.receipt,'$.expiresAt')>?+1)",
  "package": "host/store",
  "test": "TestNextOperatorFinishCard",
  "subtest": "awaiting-last-second",
  "kind": "kill"
 },
 {
  "id": "m3-sel-order",
  "milestone": "M3",
  "path": "host/store/operator_finish_card.go",
  "old": "\t\tORDER BY created_at,id LIMIT 1`, now, now))",
  "new": "\t\tORDER BY created_at DESC,id DESC LIMIT 1`, now, now))",
  "package": "host/store",
  "test": "TestNextOperatorFinishCard",
  "subtest": "older-first",
  "kind": "kill"
 },
 {
  "id": "m3-sel-competitor",
  "milestone": "M3",
  "path": "host/store/operator_finish_card.go",
  "old": "\n\t\t\tOR v.episode_id=operator_actions.episode_id AND v.consumed_at IS NULL AND v.expires_at>?))",
  "new": "\n\t\t\tOR 0*?))",
  "package": "host/store",
  "test": "TestNextOperatorFinishCard",
  "subtest": "awaiting-competitor",
  "kind": "kill"
 },
 {
  "id": "m3-sel-competitor-pending",
  "milestone": "M3",
  "path": "host/store/operator_finish_card.go",
  "old": "v.episode_id=operator_actions.episode_id AND v.consumed_at IS NULL AND v.expires_at>?))",
  "new": "v.episode_id=operator_actions.episode_id AND v.expires_at>?))",
  "package": "host/store",
  "test": "TestNextOperatorFinishCard",
  "subtest": "awaiting-consumed-competitor",
  "kind": "kill"
 },
 {
  "id": "m3-sel-competitor-live",
  "milestone": "M3",
  "path": "host/store/operator_finish_card.go",
  "old": "AND v.consumed_at IS NULL AND v.expires_at>?))",
  "new": "AND v.consumed_at IS NULL AND v.expires_at>?*0-1))",
  "package": "host/store",
  "test": "TestNextOperatorFinishCard",
  "subtest": "awaiting-expired-competitor",
  "kind": "kill"
 },
 {
  "id": "m3-guard-call",
  "milestone": "M3",
  "path": "host/store/verb_requests.go",
  "old": "\tif c.version >= 10 { // S2b",
  "new": "\tif c.version >= 99 { // S2b",
  "package": "host/store",
  "test": "TestPutLinkedVerbRequest",
  "subtest": "live-competitor",
  "kind": "kill"
 },
 {
  "id": "m3-guard-err",
  "milestone": "M3",
  "path": "host/store/operator_finish_card.go",
  "old": "\tif err != nil || linked == 0 {\n\t\treturn err\n\t}",
  "new": "\tif err != nil || linked == 0 {\n\t\treturn nil\n\t}",
  "package": "host/store",
  "test": "TestPutLinkedVerbRequest",
  "subtest": "store-error",
  "kind": "kill"
 },
 {
  "id": "m3-guard-linked",
  "milestone": "M3",
  "path": "host/store/operator_finish_card.go",
  "old": "\tif err != nil || linked == 0 {\n\t\treturn err\n\t}",
  "new": "\tif err != nil {\n\t\treturn err\n\t}",
  "package": "host/store",
  "test": "TestPutLinkedVerbRequest",
  "subtest": "live-competitor",
  "kind": "kill"
 },
 {
  "id": "m3-guard-live",
  "milestone": "M3",
  "path": "host/store/operator_finish_card.go",
  "old": "\tif err := operatorCardLive(ctx, tx, row.RequestID); err != nil {\n\t\treturn err\n\t}\n\tif competing",
  "new": "\tif competing",
  "package": "host/store",
  "test": "TestPutLinkedVerbRequest",
  "subtest": "unlinked-action",
  "kind": "kill"
 },
 {
  "id": "m3-guard-competitor",
  "milestone": "M3",
  "path": "host/store/operator_finish_card.go",
  "old": "\tif competing != 0 {",
  "new": "\tif competing < 0 {",
  "package": "host/store",
  "test": "TestPutLinkedVerbRequest",
  "subtest": "live-competitor",
  "kind": "kill"
 },
 {
  "id": "m3-guard-expiry",
  "milestone": "M3",
  "path": "host/store/operator_finish_card.go",
  "old": "WHERE episode_id=? AND consumed_at IS NULL AND expires_at>?)`",
  "new": "WHERE episode_id=? AND consumed_at IS NULL AND expires_at>?-600)`",
  "package": "host/store",
  "test": "TestPutLinkedVerbRequest",
  "subtest": "expired-competitor",
  "kind": "kill"
 },
 {
  "id": "m3-guard-consumed",
  "milestone": "M3",
  "path": "host/store/operator_finish_card.go",
  "old": "WHERE episode_id=? AND consumed_at IS NULL AND expires_at>?)`",
  "new": "WHERE episode_id=? AND expires_at>?)`",
  "package": "host/store",
  "test": "TestPutLinkedVerbRequest",
  "subtest": "consumed-competitor",
  "kind": "kill"
 },
 {
  "id": "m3-guard-episode",
  "milestone": "M3",
  "path": "host/store/operator_finish_card.go",
  "old": "WHERE episode_id=? AND consumed_at IS NULL AND expires_at>?)`",
  "new": "WHERE ?<>'' AND consumed_at IS NULL AND expires_at>?)`",
  "package": "host/store",
  "test": "TestPutLinkedVerbRequest",
  "subtest": "other-episode",
  "kind": "kill"
 },
 {
  "id": "m3-guard-cmd",
  "milestone": "M3",
  "path": "host/store/verb_requests.go",
  "old": "\tif c.version >= 10 { // S2b",
  "new": "\tif c.version >= 99 { // S2b",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "",
  "kind": "kill"
 },
 {
  "id": "m3-status-cli",
  "milestone": "M3",
  "path": "cmd/ailang-worldd/operator_finish_runner.go",
  "old": "\"issued at /surface/confirm/\"+row.V3ID+\"; the runner does not read it back yet\"",
  "new": "\"awaits a key at /surface/confirm/\"+row.V3ID",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/issued",
  "kind": "kill"
 },
 {
  "id": "m3-live",
  "milestone": "M3",
  "path": "host/store/operator_finish_card.go",
  "old": "var ErrVerbRequestCompetitor = errors.New(\"store: another verb request for the episode is pending; a linked card does not supersede it\")",
  "new": "var ErrVerbRequestCompetitor = errors.New(\"store: another verb request for the episode is pending; a linked card does not supersede it \")",
  "package": "host/store",
  "test": "TestPutLinkedVerbRequest",
  "subtest": "",
  "kind": "live"
 }
]
````

````text changed-M1
cmd/ailang-worldd/operator_browser_chrome_test.go
cmd/ailang-worldd/operator_finish_auth.go
cmd/ailang-worldd/operator_finish_auth_test.go
cmd/ailang-worldd/operator_finish_card.go
cmd/ailang-worldd/operator_finish_card_test.go
cmd/ailang-worldd/operator_finish_route_test.go
cmd/ailang-worldd/operator_finish_runner.go
cmd/ailang-worldd/operator_finish_runner_test.go
cmd/ailang-worldd/operator_runner.go
cmd/ailang-worldd/operator_service.go
host/daemon/surface_operator_card_test.go
host/store/operator_finish_card.go
host/store/operator_finish_card_test.go
````

````text changed-M2
cmd/ailang-worldd/operator_browser_chrome_test.go
cmd/ailang-worldd/operator_finish_auth.go
cmd/ailang-worldd/operator_finish_auth_test.go
cmd/ailang-worldd/operator_finish_card.go
cmd/ailang-worldd/operator_finish_card_test.go
cmd/ailang-worldd/operator_finish_issue_test.go
cmd/ailang-worldd/operator_finish_route_test.go
cmd/ailang-worldd/operator_finish_runner.go
cmd/ailang-worldd/operator_finish_runner_test.go
cmd/ailang-worldd/operator_runner.go
cmd/ailang-worldd/operator_service.go
docs/QUICKSTART.md
host/daemon/surface_operator_card_test.go
host/daemon/surface_operator_read.go
host/store/operator_finish_card.go
host/store/operator_finish_card_test.go
````

````text changed-M3
cmd/ailang-worldd/operator_browser_chrome_test.go
cmd/ailang-worldd/operator_finish_auth.go
cmd/ailang-worldd/operator_finish_auth_test.go
cmd/ailang-worldd/operator_finish_card.go
cmd/ailang-worldd/operator_finish_card_test.go
cmd/ailang-worldd/operator_finish_issue_test.go
cmd/ailang-worldd/operator_finish_route_test.go
cmd/ailang-worldd/operator_finish_runner.go
cmd/ailang-worldd/operator_finish_runner_test.go
cmd/ailang-worldd/operator_runner.go
cmd/ailang-worldd/operator_service.go
docs/QUICKSTART.md
host/daemon/surface_operator_card_test.go
host/daemon/surface_operator_read.go
host/store/operator_finish_card.go
host/store/operator_finish_card_test.go
host/store/verb_requests.go
````

````text named-mutant-ids.txt
s10b-label-ok M1
s10b-label-decode M1
s10b-label-nil M1
s10b-label-exact M1
s10b-label-or M1
s10b-label-return M1
s10b-argv-order M1
s10b-argv-ready M1
s10b-argv-surface M1
s10b-body-len M1
s10b-body-name M1
s10b-body-unsandboxed M1
s10b-body-result M1
s10b-body-passed M1
s10b-sel-owner M1
s10b-sel-kind M1
s10b-sel-state M1
s10b-sel-commit-state M1
s10b-sel-no-card M1
s10b-sel-awaiting-identity M1
s10b-sel-awaiting-owner M1
s10b-sel-expiry M1
s10b-sel-row M1
s10b-sel-competitor M1
s10b-sel-competitor-pending M1
s10b-sel-awaiting M1
j06 M1
j06-sibling-owner M1
double-j06 M1
s10b-c14-retry M1
C-01 M1
C-02 M1
C-09 M1
C-09-late M1
C-09-transient M1
C-10 M1
C-10-late M1
C-10b M1
C-live-copy M1
s10b-issue-branch M2
s10b-issue-select-err M2
s10b-issue-manifest M2
s10b-issue-reput M2
s10b-issue-reput-err M2
s10b-issue-auth-plan M2
s10b-issue-prepare M2
s10b-issue-lock-busy M2
s10b-issue-lock-err M2
s10b-issue-verify M2
s10b-issue-verify-deadline M2
s10b-issue-heartbeat M2
s10b-issue-heartbeat-err M2
s10b-issue-link-err M2
s10b-freeze-journal M2
s10b-freeze-start-err M2
s10b-freeze-start M2
s10b-freeze-checks M2
s10b-freeze-report M2
s10b-freeze-report-episode M2
s10b-freeze-render M2
s10b-freeze-verb M2
s10b-freeze-random-nil M2
s10b-freeze-random-id M2
s10b-freeze-random-challenge M2
s10b-freeze-title M2
s10b-freeze-label M2
s10b-freeze-draft M2
s10b-freeze-scope-expiry M2
s10b-freeze-body-commit M2
s10b-freeze-argv M2
s10b-freeze-created M2
s10b-freeze-lifetime M2
s10b-put-episode M2
s10b-put-err M2
s10b-status-cli M2
s10b-status-daemon M2
s10b-issue-live M2
m3-own-nonce-only M3
m3-select-err M3
m3-reput-live M3
m3-link-live M3
m3-link-err M3
m3-put-now M3
m3-sel-kind M3
m3-sel-last-second M3
m3-sel-order M3
m3-sel-competitor M3
m3-sel-competitor-pending M3
m3-sel-competitor-live M3
m3-guard-call M3
m3-guard-err M3
m3-guard-linked M3
m3-guard-live M3
m3-guard-competitor M3
m3-guard-expiry M3
m3-guard-consumed M3
m3-guard-episode M3
m3-guard-cmd M3
m3-status-cli M3
m3-live M3
````

````text named-mutant-ids-M3.txt
s10b-label-ok M1
s10b-label-decode M1
s10b-label-nil M1
s10b-label-exact M1
s10b-label-or M1
s10b-label-return M1
s10b-argv-order M1
s10b-argv-ready M1
s10b-argv-surface M1
s10b-body-len M1
s10b-body-name M1
s10b-body-unsandboxed M1
s10b-body-result M1
s10b-body-passed M1
s10b-sel-state M1
s10b-sel-commit-state M1
s10b-sel-no-card M1
s10b-sel-awaiting-identity M1
s10b-sel-awaiting-owner M1
s10b-sel-expiry M1
s10b-sel-row M1
s10b-sel-awaiting M1
j06 M1
j06-sibling-owner M1
double-j06 M1
s10b-c14-retry M1
C-01 M1
C-02 M1
C-09 M1
C-09-late M1
C-09-transient M1
C-10 M1
C-10-late M1
C-10b M1
C-live-copy M1
s10b-issue-branch M2
s10b-issue-manifest M2
s10b-issue-reput M2
s10b-issue-reput-err M2
s10b-issue-auth-plan M2
s10b-issue-prepare M2
s10b-issue-lock-busy M2
s10b-issue-lock-err M2
s10b-issue-verify M2
s10b-issue-verify-deadline M2
s10b-issue-heartbeat M2
s10b-issue-heartbeat-err M2
s10b-freeze-journal M2
s10b-freeze-start-err M2
s10b-freeze-start M2
s10b-freeze-checks M2
s10b-freeze-report M2
s10b-freeze-report-episode M2
s10b-freeze-render M2
s10b-freeze-verb M2
s10b-freeze-random-nil M2
s10b-freeze-random-id M2
s10b-freeze-random-challenge M2
s10b-freeze-title M2
s10b-freeze-label M2
s10b-freeze-draft M2
s10b-freeze-scope-expiry M2
s10b-freeze-body-commit M2
s10b-freeze-argv M2
s10b-freeze-created M2
s10b-freeze-lifetime M2
s10b-put-episode M2
s10b-put-err M2
s10b-status-cli M2
s10b-status-daemon M2
s10b-issue-live M2
m3-own-nonce-only M3
m3-select-err M3
m3-reput-live M3
m3-link-live M3
m3-link-err M3
m3-put-now M3
m3-sel-kind M3
m3-sel-last-second M3
m3-sel-order M3
m3-sel-competitor M3
m3-sel-competitor-pending M3
m3-sel-competitor-live M3
m3-guard-call M3
m3-guard-err M3
m3-guard-linked M3
m3-guard-live M3
m3-guard-competitor M3
m3-guard-expiry M3
m3-guard-consumed M3
m3-guard-episode M3
m3-guard-cmd M3
m3-status-cli M3
m3-live M3
````

## 7. Executor and snapshot contract

The executor (`claude:claude-haiku-5-5`) runs the `bash apply` fence below **verbatim** from the sprint worktree, and nothing else. The worktree starts at base `64018078` with only the two plan files untracked.

1. The block asserts `HEAD == 64018078` and a clean `cmd host docs app`, extracts the tool fences into `$STATE/exec-tools`, and exports the base into `exec-tools/base-tree` with a read-only `git archive`.
2. For each milestone in order it extracts the `diff` fence, dry-runs it (no offset, fuzz or reject allowed), applies it with `/usr/bin/patch -p1 -E` and prints `APPLY_OK <M>`.
3. It runs `accept.sh <worktree> <M> fast` (`ACCEPT_OK <M> fast`) and writes the cumulative snapshot (`SNAPSHOT_OK <M>`).
4. It ends with `FINAL_APPLY_RC 0`. Any failure exits non-zero before the final marker.

The executor never commits, stages, pushes or edits any file by hand. It reports the printed markers and the exit code. The snapshots are `$STATE/snap/M1` and `$STATE/snap/M2`: cumulative against the full base SHA, every added or changed file (repo-relative) plus `DELETED`, `STATUS` and `MANIFEST.sha256`; both plan files and `.git` are excluded.

| Snapshot | STATUS entries | DELETED | MANIFEST entries |
|---|---:|---:|---:|
| M1 | 13 | 0 | 13 |
| M2 | 16 | 0 | 16 |

The controller owns every Git write. It passes `commit-M1`, then `commit-M2`, to `$STATE/commit_ms.sh <M> <msgfile> <test-cmd…>`. Each fence is one test command with every environment variable it needs and the named tests, including the stem-matched ones; none runs whole `cmd/ailang-worldd` or `host/daemon`. The last milestone's command carries `go test -count=1 -timeout 20m ./host/verifygate/ ./host/broker/` through `commit-guards.sh`, which also runs the semantic-share pair in the committed worktree. To land M1 alone, set `PLAN_LAST_MILESTONE=M1`.

Verbatim `/bin/bash` 3.2 execution of the block in rehearsal mode on a fresh `git archive` export under `$S/rt-apply` printed:

````text
APPLY_OK M1
ACCEPT_OK M1 fast
SNAPSHOT_FILES M1 status=13 deleted=0 manifest=13
SNAPSHOT_OK M1
ROUNDTRIP_DIFF_OK M1 cmd
ROUNDTRIP_DIFF_OK M1 host
ROUNDTRIP_DIFF_OK M1 docs
ROUNDTRIP_ABSENT M1 app
ROUNDTRIP_DIFF_OK M1 unfiltered
APPLY_OK M2
ACCEPT_OK M2 fast
SNAPSHOT_FILES M2 status=16 deleted=0 manifest=16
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
S="$HOME/.ailang/state/world-iter453/plan-scratch"
/bin/bash "$S/accept.sh" "$PWD" M1 outside &&
  /bin/bash "$S/accept.sh" "$PWD" M1 outside-1777 &&
  WORLD_CHROME="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" WORLD_REQUIRE_PASSKEY_BROWSER=1 \
    go test -count=1 -timeout 8m -run '^(TestOperatorStartWalkthroughInChrome|TestOperatorFakePresetEligibility)$' ./cmd/ailang-worldd/ &&
  go test -count=1 -timeout 10m -run '^TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential$' ./host/broker/
````

````bash commit-M2
export AILANG_BIN="$HOME/.pinned-ailang/ailang" WORLD_REQUIRE_SSH_KEYGEN=1
export WORLD_EXEC_NODE=/opt/homebrew/bin/node WORLD_TOOL_AILANG_BIN="$HOME/.pinned-ailang-tools/v0.54.15/ailang"
S="$HOME/.ailang/state/world-iter453/plan-scratch"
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
B=6401807821bd70c656afd5c13f9fab5862901c08
WT=/Users/voightkampff/dev/sunholo-data/.wt-world-iter453-row243-v4s10b
STATE="$HOME/.ailang/state/world-iter453"
S="$STATE/plan-scratch"
PLAN="$WT/design_docs/planned/w-world-address-bar-verbs-v4s10b-sprint-plan.md"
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
    test "$(git -C "$T" rev-parse HEAD)" = "$B"
    test -z "$(git -C "$T" status --porcelain -- cmd host docs app)"
    rm -rf "$TOOLS"
    mkdir -p "$TOOLS"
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
for name in bounded.py failset.py mutate.py mkpatch.py; do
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

### 7.2 Round 2 — M3: findings, fix, measurements and the `apply-r2` contract

**The fix (judge-453 B1), and why it fits the design.**

- `NextOperatorFinishCard(ctx, now)` no longer takes an owner. It selects by the action's own recorded owner, exactly as `NextOperatorFinish` already does (`host/store/operator_finish.go:84-92`, owner-agnostic). It is still bounded (`LIMIT 1`, one query) and read-only.
- Every write the issuance makes first proves that **this** runner's heartbeat is the live one: the new `liveRunner` (`cmd/ailang-worldd/operator_finish_card.go`) runs inside both the link writer and the put writer, so the restart re-put now has the same check the link had. Only one process can be the live runner: it holds the kernel runner lock before it draws its nonce (`operator_runner.go:80-87`), and a new owner may publish the heartbeat only under that lock (`host/store/operator_runner.go:44-45`). So an action whose recorded owner is not the live heartbeat's belongs to a process that is gone, and the live runner recovers it; an action whose owner *is* the live heartbeat's but is not this process (or any action, when this process is not the live runner) is refused with `ErrOperatorRunner`.
- The effect keeps the action's recorded owner, with no adoption. Link already takes `row.Owner` (the claim owner), and the card's `v3-card` step therefore carries that owner, which is what S10's linked-card gate requires (`operatorCardLive`: `a.owner=s.owner`; its `replaced-owner` row refuses an owner change). This is the existing model for a dead owner's work: start recovery acts on old owners' rows by their recorded owner under the kernel lock (`host/store/operator_start_recovery.go:190-191, 206`), and `consumeFinish`'s observation path verifies and reconciles a reserved commit under `row.Owner` (`cmd/ailang-worldd/operator_finish_runner.go:199-206, 243-252`). Design §3.3 asks for exactly this recovery ("An absent row may be inserted with that same id if still fresh and no competitor"), and §3.2 keeps owner loss distinct from new authority: nothing here creates new authority beyond the card the reviewed commit already earned, and the card itself is the key's new authority.
- Adoption (rewriting the owner and generation) was rejected: it would make S10's gate refuse every card linked before the restart (`replaced-owner`), or require rewriting an observed `v3-card` step.

**Findings and their killing rows.**

| Finding | Disposition | Killing row(s) and mutant(s) |
|---|---|---|
| **B1** restart bound to the process nonce | Fixed as above, for both windows. The route test now restarts the runner (a new nonce in the live heartbeat and in `f.h`) right after the local commit, so every issuance row runs as a new process; it restarts again before each re-put. | Window 1: every `card/*` row from `card/too-large` on (`m3-own-nonce-only` restores the old nonce filter and dies at `card/too-large`). Window 2: `card/restart-expired-competitor` and `card/restart-absent-row` (new nonces `restarted-runner-2`, `-3`). Store: `TestNextOperatorFinishCard/previous-owner`. |
| B1 live owner never taken | `liveRunner` in both writers. | `card/live-claim-owner` (issuance path: the claim's own process holds the live heartbeat → `ErrOperatorRunner`, nothing written; `m3-link-live`) and `card/live-owner-not-stolen` (re-put path; `m3-reput-live`). `card/replaced-runner` and `card/heartbeat-unreadable` still pin the shared check (`s10b-issue-heartbeat`, `-err`). |
| **N1** first issuance superseded a pending request | Decided per design §3.3 ("no competitor"): the runner never supersedes another live request for the episode; it waits. | Store: `TestPutLinkedVerbRequest/live-competitor` (the competitor stays pending; a standalone put still supersedes it — the control). Cmd: the first-issuance step before the V3 cap (link lands, put refused with `ErrVerbRequestCompetitor`, competitor still pending, no own row). Mutants `m3-guard-call`, `m3-guard-competitor`, `m3-guard-cmd`. |
| **N2** re-put race (separate read, then put) | Closed: the competitor test now also runs **inside `PutVerbRequest`'s own transaction**, before S3's supersede, through the same single call site (`linkedCardPut`, schema ≥ 10, linked cards only). The selector's test is now only a filter. The guard also repeats the linked-card liveness check. | `TestPutLinkedVerbRequest` rows `live-competitor`, `expired-competitor`, `consumed-competitor`, `other-episode`, `unlinked-action`, `store-error`; mutants `m3-guard-*`. |
| Selector, competitor expiry (found while fixing N2) | M2's selector treated an *expired* unconsumed competitor as live, which would have held a re-put for up to a day until the prune. Now only `expires_at > now` competes, in both the selector and the guard. | `TestNextOperatorFinishCard/awaiting-expired-competitor` (`m3-sel-competitor-live`), `TestPutLinkedVerbRequest/expired-competitor` (`m3-guard-expiry`). |
| **N3** stale "awaits a key" after a confirmation | Made truthful without a read-back: the action status and `finish-status` now say `PR confirmation <id> issued at /surface/confirm/<id>; the runner does not read it back yet`, true before and after a key confirms it. QUICKSTART says so; reading the decision back stays S10c (§8 item 0). | `card/issued` (the printed QUICKSTART line run exactly as printed; `m3-status-cli`, `s10b-status-daemon`). |
| **N4** selector boundary `ExpiresAt-1` | Killed. | `TestNextOperatorFinishCard/awaiting-last-second` (`m3-sel-last-second`). |
| N4 ordering | Killed: a second committed finish that sorts first is selected first. | `older-first` (`m3-sel-order`). |
| N4 put timestamp (`j453-put-now`) | Killed: the re-put after a restart runs at its own clock, so a competitor that expired between the card's creation and now is superseded, not waited on. | `card/restart-expired-competitor` (`m3-put-now`). |
| N4 Protected field (`j453-body-protected`) | **Equivalent, argued (no double mutant measured).** `m.Protected` is empty at every issuance: the claim refuses a manifest with protected or unattributed paths (`operator_finish_runner.go:279`), the private entry refuses them before any commit (`operator_finish_local.go:92-93`), the selector needs that commit, and the manifest is bound by the signed digest that `verifyOperatorFinishPrep` checks before the freeze (`operator_finish_preflight.go:46-48`). No fixture can reach issuance with a protected path without forging the signed action. | — |
| N5 redundant per-row witnesses | No change: the judge measured the witnesses as redundant with whole-flow assertions, not vacuous. | — |

**Corrections to the round-1 text above.** §0's M2 bullet and §5.2 said a restart re-puts the frozen card; that held only within one runner process until M3. §3's status line is replaced as noted there. QUICKSTART's restart paragraph is rewritten in M3 and now matches the test.

**Census after M3** (`callers.sh … M3`, control `CALLER_CENSUS_CONTROL injected=1`): every row equals M2's, except `operatorCardLive(` 2 → **3** (the guard inside `PutVerbRequest`). `PutVerbRequest` stays 2 (no new call site), `LinkOperatorFinishCard` 1, `OperatorFinishCard` 1, `NextOperatorFinishCard` 1, push/label/PR/record/detach/revoke unchanged, test hooks 0, subprocess and context-root sites 90, identical.

**M3 named-mutant ledger** (`$S/final-ledger-M3`, from `$S/named-M3-run1/`; every round-1 id whose anchor still exists, re-run on `st-M3`, plus 23 M3 ids). The round-1 ids whose anchor M3 replaced are retired with their successor: `s10b-sel-owner` → m3-own-nonce-only (the owner filter is gone by design: B1), `s10b-sel-kind` → m3-sel-kind, `s10b-sel-competitor` → m3-sel-competitor, `s10b-sel-competitor-pending` → m3-sel-competitor-pending, `s10b-issue-select-err` → m3-select-err, `s10b-issue-link-err` → m3-link-err.

**`st-M3`, 94 ids (`UNEXPECTED 1`, `MUTANT_TREE_RESTORED`, `ALL_DONE`):** 87 KILLED, 1 EQUIVALENT-PROVEN (`double-j06`, with `j06` SURVIVED and `j06-sibling-owner` WRONG-ROW at `confirmed` as in round 1), 3 must-live SURVIVED (`C-live-copy`, `s10b-issue-live`, `m3-live`), 0 INSTRUMENT-FAILURE, 0 NOT-A-MUTANT, and **one survivor, `m3-link-err`**. Of the 23 M3 ids: 21 KILLED, 1 must-live, 1 survivor.

- **`m3-link-err` SURVIVED** (drop the link error return, then put). It is the unexpected line. M3's new `liveRunner` check in the put writer refuses again with the same class whenever the link refused for runner replacement, so `card/replaced-runner` cannot tell the difference. The remaining link refusals happen inside `LinkOperatorFinishCard`'s transaction: the action moved between `verifyOperatorFinishPrep` and the link, or a commit or grammar conflict. No row reaches them without interleaving a second writer. Under such a race the put's guard would see no `v3-card` step and store the card as a standalone request. That is a real residual, not an equivalence. **S10c must add a row**, for example a link conflict forced through an existing store seam, or make `putFinishCard` require the link receipt (`OperatorFinishCard`) before the put. It is reported as a survivor, not hidden.

**Measurements on `st-M3`:**

- `gates.sh st-M3 M3 local` (`$S/gates-M3.out`): scope OK (17 files), gofmt, build, vet, linux-vet, test-compile, pinned `verify_ail.sh` (62 s), semantic-inventory overlap OK, accept-fast OK. **caller-census FAILED on the first run** because `callers.sh` still expected `operatorCardLive(` = 2. That count is now 3 by design (the put guard). The census row was updated (`guard=3` for M3), and the M1, M2 and M3 censuses re-ran `CALLER_CENSUS_OK`.
- `outside.sh st-M3 M3 focused` (`$S/outside.M3.focused.NrjAfQ`, `OUTSIDE_SKIP_NAMED=1`): `ACCEPT_OK M3 outside`, `ACCEPT_OK M3 outside-race`, `ACCEPT_OK M3 outside-1777`. The broker subprocess-site test passed.
  - The rig was heavily loaded (load 12–23) by the concurrent ledger, the whole run and the race pairs.
  - `RACE_BUDGET cmd/ailang-worldd added_min=0.00s cap=15s readings=0.00,4.56,7.85`.
  - `RACE_BUDGET host/daemon added_min=1.51s cap=12s readings=1.51,2.49,2.66`.
  - Store race OK in 18 s.
  - Whole `host/verifygate`: `NEW FAIL SET: host/verifygate TestMissionConfigDefaultFlowIntegration`. Its `valid_ledger` subtest failed with "default-flow fixture timed out" (10 s) at load 17. That test is on the charter's load-sensitive list, judge-453 saw it time out under load and pass alone, and M3 changes no verifygate input. **PENDING — controller to measure:** `go test -count=1 -timeout 20m -run '^TestMissionConfigDefaultFlowIntegration$' ./host/verifygate/` on a quiet rig.
- `outside.sh st-M3 M3 chrome` (`$S/outside.M3.chrome.azTFxW`): `--- PASS: TestOperatorStartWalkthroughInChrome (9.02s)` at load 20. M3 changes no Chrome input. The leg's own verifygate and broker legs were stopped at the controller's request: **PENDING — controller to measure:** `/bin/bash $S/outside.sh $S/st-M3 M3 chrome`.
- `outside.sh st-M3 M3 whole` (`$S/outside.M3.whole.akhP2M`), stopped at the controller's request after these legs:
  - `cmd-plain` rc=1, 11 fails (= base: the row-271 e2e tests).
  - `daemon-plain` rc=1, 4 fails: the three charter SeTools reds plus `TestSeToolsRunBenchmarkTasksEndToEnd`, which is load-sensitive and was M1's attributed red in round 1.
  - `daemon-race` rc=1, 4 fails in 893 s: the same four, at load 12–15. That is at the 900 s bound under this load; round 1 measured 655–671 s.
  - `store-plain` and `store-race` 0 fails; `surfacepage-plain` 0 fails; `base-cmd-race` 0 fails in 898 s.
  - Not reached: `cmd-race`, `verifygate-plain`, `broker-plain`. **PENDING — controller to measure:** `/bin/bash $S/outside.sh $S/st-M3 M3 whole` on a quiet rig (the M3 commit's CI also races cmd and daemon).
- Focused M3 tests alone: `TestOperatorFinishRouteWorker` PASS (8.6 s); whole `host/store` PASS (13.4 s); `TestPutLinkedVerbRequest` (7 rows) and `TestNextOperatorFinishCard` (19 rows) PASS.

**Round-2 executor contract.** The executor runs the `bash apply-r2` fence verbatim from the sprint worktree at `1a314398` (clean `cmd host docs app`; the two plan files modified). It extracts the tool fences into `$STATE/exec-tools-r2`, dry-runs then applies `diff M3` with `/usr/bin/patch -p1 -E` (`APPLY_OK M3`), runs `accept.sh <worktree> M3 fast` (`ACCEPT_OK M3 fast`), writes the cumulative-since-base snapshot `$STATE/snap/M3` against a fresh `64018078` export (`SNAPSHOT_OK M3`; STATUS 17, DELETED 0, MANIFEST 17 (the 16 M2 files plus `host/store/verb_requests.go`)), and ends `FINAL_APPLY_RC 0`. The controller commits with `commit-M3`.

Verbatim `/bin/bash` 3.2 execution of `apply-r2` in rehearsal mode on a fresh `git archive 1a314398` export under `$S/rt-apply-r2` printed:

````text
APPLY_OK M3
ACCEPT_OK M3 fast
SNAPSHOT_FILES M3 status=17 deleted=0 manifest=17
SNAPSHOT_OK M3
ROUNDTRIP_DIFF_OK M3 cmd
ROUNDTRIP_DIFF_OK M3 host
ROUNDTRIP_DIFF_OK M3 docs
ROUNDTRIP_ABSENT M3 app
ROUNDTRIP_DIFF_OK M3 unfiltered
FINAL_APPLY_RC 0
````

````bash commit-M3
export AILANG_BIN="$HOME/.pinned-ailang/ailang" WORLD_REQUIRE_SSH_KEYGEN=1
export WORLD_EXEC_NODE=/opt/homebrew/bin/node WORLD_TOOL_AILANG_BIN="$HOME/.pinned-ailang-tools/v0.54.15/ailang"
S="$HOME/.ailang/state/world-iter453/plan-scratch"
/bin/bash "$S/accept.sh" "$PWD" M3 outside &&
  /bin/bash "$S/accept.sh" "$PWD" M3 outside-1777 &&
  WORLD_CHROME="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" WORLD_REQUIRE_PASSKEY_BROWSER=1 \
    go test -count=1 -timeout 8m -run '^(TestOperatorStartWalkthroughInChrome|TestOperatorFakePresetEligibility)$' ./cmd/ailang-worldd/ &&
  /bin/bash "$S/commit-guards.sh" "$PWD" "$S/commit-guards-M3-$(date +%s)"
````

````bash apply-r2
(
set -euo pipefail
export GIT_OPTIONAL_LOCKS=0
B=6401807821bd70c656afd5c13f9fab5862901c08
H=1a3143983ef1fc3a35996b45125de631830d0be6
WT=/Users/voightkampff/dev/sunholo-data/.wt-world-iter453-row243-v4s10b
STATE="$HOME/.ailang/state/world-iter453"
S="$STATE/plan-scratch"
PLAN="$WT/design_docs/planned/w-world-address-bar-verbs-v4s10b-sprint-plan.md"
MODE=${PLAN_APPLY_MODE:-executor}
case "$MODE" in
  rehearsal)
    R="$S/rt-apply-r2"
    mkdir "$R"
    T="$R/export"
    TOOLS="$R/tools"
    mkdir "$T" "$TOOLS"
    git -C "$WT" archive "$H" | tar -x -C "$T"
    export REHEARSAL_ROOT="$R"
    SNAPROOT="$R/snap"
    ;;
  executor)
    T="$WT"
    TOOLS="$STATE/exec-tools-r2"
    test "$(git -C "$T" rev-parse HEAD)" = "$H"
    test -z "$(git -C "$T" status --porcelain -- cmd host docs app)"
    rm -rf "$TOOLS"
    mkdir -p "$TOOLS"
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
for name in bounded.py failset.py mutate.py mkpatch.py; do
  fence "python $name" "$TOOLS/$name"
done
fence 'json mutants.json' "$TOOLS/mutants.json"
for name in changed-M1 changed-M2 changed-M3 named-mutant-ids.txt named-mutant-ids-M3.txt; do
  fence "text $name" "$TOOLS/$name"
done
mkdir "$TOOLS/base-tree"
git -C "$WT" archive "$B" | tar -x -C "$TOOLS/base-tree"
fence "diff M3" "$TOOLS/M3.patch"
(cd "$T" && /usr/bin/patch -p1 -E --dry-run < "$TOOLS/M3.patch") > "$TOOLS/M3.dry-run" 2>&1
if grep -Eiq 'offset|fuzz|FAILED|reject' "$TOOLS/M3.dry-run"; then
  cat "$TOOLS/M3.dry-run"
  exit 1
fi
(cd "$T" && /usr/bin/patch -p1 -E < "$TOOLS/M3.patch")
echo "APPLY_OK M3"
/bin/bash "$TOOLS/accept.sh" "$T" M3 fast
SNAP_BASE="$TOOLS/base-tree" SNAP_PARENT="$SNAPROOT" /bin/bash "$TOOLS/snapshot.sh" "$T" M3
if [ "$MODE" = rehearsal ]; then
  for d in cmd host docs app; do
    if [ -d "$T/$d" ] || [ -d "$S/st-M3/$d" ]; then
      diff -r "$T/$d" "$S/st-M3/$d" > "$R/diff-M3-$d"
      echo "ROUNDTRIP_DIFF_OK M3 $d"
    else
      echo "ROUNDTRIP_ABSENT M3 $d"
    fi
  done
  diff -r "$T" "$S/st-M3" > "$R/diff-M3-unfiltered"
  echo "ROUNDTRIP_DIFF_OK M3 unfiltered"
fi
echo "FINAL_APPLY_RC 0"
)
````

## 8. S10c — the remainder (not compiled in this run)

S10c is the runner's read-back and the browser gesture, built only on S10b's linked, put card. Ordered, with estimates from this sprint's measured rates (M2's issuance was 500 lines for ~150 production lines):

0. **Round 2 carries into S10c:** after a key confirms a linked card the action stays `awaiting-pr-confirmation` and nothing consumes the decision until read-back lands; M3 made the status line truthful in that state rather than reading the V3 row (judge-453 N3). S10c's read-back must accept an approval whose recorded scope (+900 s) is older than the card, and must act on an awaiting action whatever runner process linked it, with the same live-heartbeat rule M3 uses (§R2).
1. **Read-back with own bytes (≈ 260).** On an awaiting action whose linked row is approved: `pollVerbRequest`, `authority.RecheckVerb` and `readBackFinishDecision` with the digest, challenge and expiry from `OperatorFinishCard` (never from the served row), the exact V3 id and key, decision scope and expiry, under the episode lock.
   - Rows `TestOperatorFinishCardRefusal` (missing, superseded, expired, revoked key, failed read), `TestOperatorFinishRejectReuse` (the runner never calls `finishReusableApproval`; census row `reusable-approval` stays 1) and `TestOperatorFinishOwnBytes`.
   - It needs a durable outcome to be useful: either S11's push reservation in the same sprint, or a NEW receipt step (schema 10 has no slot for "approval verified"; adding one is a migration with upgrade parity tests).
2. **F6 pre-dispatch fence (≈ 120).** HEAD, remote, body, title and branch target recomputed immediately before the first remote effect; a change keeps the commit and asks for fresh review (`TestOperatorFinishPreDispatchFence`). It belongs to the same turn as the push reservation.
3. **Linked card in Chrome (≈ 180).** The action card shows the confirm link for an awaiting action (`card.js` plus a `confirmHref` status field, both asset-hash and CSP covered) and the live-Chrome harness gains a finish flow: the V3 card as the second key gesture on the one stable action URL, with expiry, and judge-447 C-01's on-page form (a finish review panel has no task field, so `go()` keeps it on a newer Enter, `app.js:3502`). QUICKSTART's walkthrough extends to the second gesture.

**Recommendation for the next planner:** plan S10c's items 1–2 together with S11's push reservation, because read-back and F6 are that write's admission, and measure the S10c sizes on compiled stages from `git diff -M --numstat <S10b merge> HEAD -- cmd host docs app`.

## Appendix P. Compiled patches

Generated last from the compiled, vetted, gofmt-clean, green stages `$S/st-M1` and `$S/st-M2` with `mkpatch.py` (`diff -u -N`, `a/`/`b/` labels). Each patch is incremental: M1 against the base export, M2 against M1. Both round-trip byte-identically onto a fresh export (§7 receipt).

### M1 — premises 1–4 and the carried residuals

````diff M1
--- a/cmd/ailang-worldd/operator_browser_chrome_test.go
+++ b/cmd/ailang-worldd/operator_browser_chrome_test.go
@@ -13,6 +13,7 @@
 	"path/filepath"
 	"reflect"
 	"slices"
+	"strconv"
 	"strings"
 	"testing"
 	"time"
@@ -180,12 +181,31 @@
 		wait(fmt.Sprintf(`(() => { const e=document.getElementById('addr'); e.focus(); e.value=%q; return document.activeElement===e; })()`, line))
 		key("Enter")
 	}
-	// settle holds a condition across a fixed observation window, so a delayed
-	// automatic action shows as a changed page or a new count.
-	settle := func(js string) {
+	// settle holds a condition continuously, polled every 20 ms across a 2 s window on one
+	// document (judge-452 rec. 6), so a delayed automatic action up to 2 s, even one that
+	// reverts, shows as a broken settle; counts() then shows any durable effect.
+	settle := func(name, js string) {
 		t.Helper()
-		wait(`(window.__settled=false, setTimeout(() => { window.__settled=true }, 1000), true)`)
-		wait(`window.__settled===true && (` + js + `)`)
+		var page, said string
+		b.do(t, &page, "waitFor", map[string]any{"expression": `String(performance.timeOrigin)`, "ms": 10000})
+		b.do(t, &said, "waitFor", map[string]any{"expression": `(() => {
+  if (String(performance.timeOrigin) !== ` + strconv.Quote(page) + `) return 'navigated';
+  if (!window.__settle) {
+    const s = {start: Date.now(), broken: '', done: false};
+    window.__settle = s;
+    const tick = () => { if (!s.broken && !(` + js + `)) s.broken = 'changed after ' + (Date.now() - s.start) + ' ms'; };
+    tick();
+    const timer = setInterval(tick, 20);
+    setTimeout(() => { clearInterval(timer); tick(); s.done = true; }, 2000);
+  }
+  const s = window.__settle;
+  if (!s.done) return false;
+  window.__settle = undefined;
+  return s.broken || 'held';
+ })()`, "ms": 10000})
+		if said != "held" {
+			t.Fatalf("settle %s: %s", name, said)
+		}
 	}
 	counts := func(want [4]int) {
 		t.Helper()
@@ -250,13 +270,13 @@
 	open("/surface")
 	wait(`document.activeElement?.id==='operator-request' && document.getElementById('operator-request').textContent==='Reconnect' && document.getElementById('operator-task').readOnly`)
 	// judge-447 C-09: nothing but the operator's tap may act on a reloaded draft.
-	settle(`document.activeElement?.id==='operator-request' && document.getElementById('operator-request').textContent==='Reconnect' &&
+	settle("reload", `document.activeElement?.id==='operator-request' && document.getElementById('operator-request').textContent==='Reconnect' &&
    location.pathname==='/surface' && document.getElementById('operator-request-info').textContent===''`)
 	counts([4]int{1, 0, 0, 1})
 	tap("operator-request")
 	wait(`document.activeElement?.id==='operator-title' && document.getElementById('operator-key')?.disabled===false && !document.getElementById('operator-controls').hidden`)
 	// judge-447 C-10/C-10b: the reopened card neither signs nor asks the passkey without a tap.
-	settle(`document.activeElement?.id==='operator-title' && document.getElementById('operator-answer').textContent==='' &&
+	settle("card", `document.activeElement?.id==='operator-title' && document.getElementById('operator-answer').textContent==='' &&
    !document.getElementById('operator-key').disabled && !document.getElementById('operator-sign').disabled && !(window.__gets||[]).length`)
 	counts([4]int{1, 0, 0, 1})
 	ctx := activationTestContext(t)
@@ -423,6 +443,15 @@
   });
   return true;
  })()`)
-	wait(`window.__c01===true && window.__c02===true`)
+	// judge-452 rec. 5: each pin is read on its own, so a failure names its own assertion.
+	var c01, c02 string
+	b.do(t, &c01, "waitFor", map[string]any{"expression": `window.__c01 !== undefined && String(window.__c01)`, "ms": 10000})
+	if c01 != "true" {
+		t.Fatalf("C-01: a review kept its liveness after a newer Enter (%s)", c01)
+	}
+	b.do(t, &c02, "waitFor", map[string]any{"expression": `window.__c02 !== undefined && String(window.__c02)`, "ms": 10000})
+	if c02 != "true" {
+		t.Fatalf("C-02: Reconnect stored a body other than the reviewed draft's (%s)", c02)
+	}
 	b.do(t, nil, "tab", map[string]any{})
 }
--- a/cmd/ailang-worldd/operator_finish_auth.go
+++ b/cmd/ailang-worldd/operator_finish_auth.go
@@ -2,6 +2,7 @@
 
 import (
 	"context"
+	"encoding/json"
 	"fmt"
 	"net"
 	"os"
@@ -78,21 +79,32 @@
 	return operatorFinishAuth{gh, git, repo, remote, c.Home, socket, strings.Join(dirs, ":"), helper}, nil
 }
 
-func (a operatorFinishAuth) prepare(ctx context.Context) error {
+// prepare is the runner's readiness probe. It also returns the label
+// observation the V3 scope needs (CreateLabel: !hasLabel), read from the same
+// pinned label lookup: an exact "ailang-world" name in gh's JSON list.
+func (a operatorFinishAuth) prepare(ctx context.Context) (bool, error) {
 	env := []string{"HOME=" + a.Home, "PATH=" + a.Path, "GH_PROMPT_DISABLED=1", "GIT_TERMINAL_PROMPT=0"}
 	gh := func(args ...string) (string, bool) {
 		r, err := checkrun.RunIsolated(ctx, append([]string{a.GH}, args...), a.Home, 10*time.Second, env)
 		return strings.TrimSpace(r.Stdout), err == nil && r.ExitCode == 0
 	}
 	if _, ok := gh("auth", "status", "--hostname", "github.com"); !ok {
-		return operatorGitHubAuth(3)
+		return false, operatorGitHubAuth(3)
 	}
-	if _, ok := gh("label", "list", "-R", a.Repo, "--search", "ailang-world", "--json", "name"); !ok {
-		return operatorGitHubAuth(4)
+	listed, ok := gh("label", "list", "-R", a.Repo, "--search", "ailang-world", "--json", "name")
+	var labels []struct {
+		Name string `json:"name"`
 	}
+	if !ok || json.Unmarshal([]byte(listed), &labels) != nil || labels == nil {
+		return false, operatorGitHubAuth(4)
+	}
+	hasLabel := false
+	for _, label := range labels {
+		hasLabel = hasLabel || label.Name == "ailang-world"
+	}
 	permission, ok := gh("repo", "view", a.Repo, "--json", "viewerPermission", "--jq", ".viewerPermission")
 	if !ok || (permission != "WRITE" && permission != "MAINTAIN" && permission != "ADMIN") {
-		return operatorGitHubAuth(5)
+		return false, operatorGitHubAuth(5)
 	}
 
 	env = append(env, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null")
@@ -103,7 +115,7 @@
 		if a.Socket != "" {
 			conn, err := (&net.Dialer{Timeout: time.Second}).DialContext(ctx, "unix", a.Socket)
 			if err != nil {
-				return operatorGitHubAuth(6)
+				return false, operatorGitHubAuth(6)
 			}
 			conn.Close()
 			env = append(env, "SSH_AUTH_SOCK="+a.Socket)
@@ -114,15 +126,15 @@
 	fields := strings.Fields(out)
 	if err != nil || len(fields) != 5 || fields[0] != "ref:" || !strings.HasPrefix(fields[1], "refs/heads/") ||
 		fields[2] != "HEAD" || !operatorFinishSHA.MatchString(fields[3]) || fields[4] != "HEAD" {
-		return operatorGitHubAuth(6)
+		return false, operatorGitHubAuth(6)
 	}
-	return nil
+	return hasLabel, nil
 }
 
-func prepareOperatorFinish(ctx context.Context, c runnerConfig, remote string) error {
+func prepareOperatorFinish(ctx context.Context, c runnerConfig, remote string) (bool, error) {
 	a, err := planOperatorFinishAuth(c, remote)
 	if err != nil {
-		return err
+		return false, err
 	}
 	return a.prepare(ctx)
 }
--- a/cmd/ailang-worldd/operator_finish_auth_test.go
+++ b/cmd/ailang-worldd/operator_finish_auth_test.go
@@ -50,21 +50,33 @@
 	for _, tc := range []struct {
 		name, remote, ghFailure, permission, gitResult string
 		step                                           operatorGitHubAuth
+		labels                                         string // the label lookup's stdout; "" is []
+		has                                            bool
 	}{
-		{"missing-unpinned-tool", fixtureFinishRemote, "", "WRITE", "", 2},
-		{"login", fixtureFinishRemote, "auth", "WRITE", "", 3},
-		{"label-read", fixtureFinishRemote, "label", "WRITE", "", 4},
-		{"repo-read", fixtureFinishRemote, "repo", "WRITE", "", 5},
-		{"permission", fixtureFinishRemote, "", "READ", "", 5},
-		{"https-helper", fixtureFinishRemote, "", "WRITE", "exit 1", 6},
-		{"ssh-read", "git@github.com:fixture/approved.git", "", "WRITE", "exit 1", 6},
-		{"empty", fixtureFinishRemote, "", "WRITE", "exit 0", 6},
-		{"write", fixtureFinishRemote, "", "WRITE", "", 0},
-		{"maintain", fixtureFinishRemote, "", "MAINTAIN", "", 0},
-		{"keychain", fixtureFinishRemote, "", "WRITE", "", 0},
-		{"admin", "ssh://git@github.com/fixture/approved.git", "", "ADMIN", "", 0},
+		{"missing-unpinned-tool", fixtureFinishRemote, "", "WRITE", "", 2, "", false},
+		{"login", fixtureFinishRemote, "auth", "WRITE", "", 3, "", false},
+		{"label-read", fixtureFinishRemote, "label", "WRITE", "", 4, "", false},
+		{"repo-read", fixtureFinishRemote, "repo", "WRITE", "", 5, "", false},
+		{"permission", fixtureFinishRemote, "", "READ", "", 5, "", false},
+		{"https-helper", fixtureFinishRemote, "", "WRITE", "exit 1", 6, "", false},
+		{"ssh-read", "git@github.com:fixture/approved.git", "", "WRITE", "exit 1", 6, "", false},
+		{"empty", fixtureFinishRemote, "", "WRITE", "exit 0", 6, "", false},
+		{"write", fixtureFinishRemote, "", "WRITE", "", 0, "", false},
+		{"maintain", fixtureFinishRemote, "", "MAINTAIN", "", 0, "", false},
+		{"keychain", fixtureFinishRemote, "", "WRITE", "", 0, "", false},
+		{"admin", "ssh://git@github.com/fixture/approved.git", "", "ADMIN", "", 0, "", false},
+		// S10 plan §1.5 premise 1: the same pinned lookup returns the V3 scope's label observation.
+		{"label-present", fixtureFinishRemote, "", "WRITE", "", 0, `[{"name":"ailang-world"},{"name":"other"}]`, true},
+		{"label-near-miss", fixtureFinishRemote, "", "WRITE", "", 0, `[{"name":"ailang-world-old"},{"name":"Ailang-World"}]`, false},
+		{"label-malformed", fixtureFinishRemote, "", "WRITE", "", 4, `[{"name":`, false},
+		{"label-null", fixtureFinishRemote, "", "WRITE", "", 4, `null`, false},
+		{"label-wrong-type", fixtureFinishRemote, "", "WRITE", "", 4, `[{"name":1}]`, false},
+		{"label-empty", fixtureFinishRemote, "", "WRITE", "", 4, ` `, false},
 	} {
 		t.Run(tc.name, func(t *testing.T) {
+			if tc.labels == "" {
+				tc.labels = "[]"
+			}
 			tools := filepath.Join(dir, tc.name)
 			if err := os.Mkdir(tools, 0700); err != nil {
 				t.Fatal(err)
@@ -83,8 +95,9 @@
 esac
 printf '%%s ' "$1" >> %s
 if [ "$1" = repo ]; then printf '%%s\n' %s; fi
+if [ "$1" = label ]; then printf '%%s\n' %s; fi
 [ "$1" != %s ]
-`, shellQuote(trace), shellQuote(trace), shellQuote(tc.permission), shellQuote(tc.ghFailure)))
+`, shellQuote(trace), shellQuote(trace), shellQuote(tc.permission), shellQuote(tc.labels), shellQuote(tc.ghFailure)))
 			if tc.name == "keychain" {
 				c.FinishHTTPSHelper = "osxkeychain"
 				writeFinishTestTool(t, &c, tools, "git-credential-osxkeychain", "exit 1\n")
@@ -113,7 +126,10 @@
 			if tc.step == 2 {
 				delete(c.Executables, filepath.Join(tools, "gh"))
 			}
-			err := prepareOperatorFinish(boundedTestContext(t), c, tc.remote)
+			has, err := prepareOperatorFinish(boundedTestContext(t), c, tc.remote)
+			if has != tc.has {
+				t.Fatalf("label observation %v, want %v", has, tc.has)
+			}
 			if tc.step == 0 && err != nil || tc.step != 0 && (!errors.Is(err, tc.step) || !strings.Contains(err.Error(), "blocked: github-auth")) {
 				t.Fatalf("want readiness %d, got %v", tc.step, err)
 			}
@@ -180,7 +196,7 @@
 			if err := f.env.checkRunnerConfig(f.config); err != nil {
 				t.Fatalf("finish-only gh must leave start available: %v", err)
 			}
-			if err := prepareOperatorFinish(boundedTestContext(t), f.config, fixtureFinishRemote); !errors.Is(err, operatorGitHubAuth(2)) {
+			if _, err := prepareOperatorFinish(boundedTestContext(t), f.config, fixtureFinishRemote); !errors.Is(err, operatorGitHubAuth(2)) {
 				t.Fatalf("changed readiness executable was accepted: %v", err)
 			}
 		} else if err := f.env.checkRunnerConfig(f.config); err == nil || !strings.Contains(err.Error(), "executable changed") {
--- a/cmd/ailang-worldd/operator_finish_card.go
+++ b/cmd/ailang-worldd/operator_finish_card.go
@@ -0,0 +1,47 @@
+package main
+
+// Row 243 V4 S10b M1 (design §4.3 F1 step 3, S10 plan §1.5 premises 2 and 4): the pure parts the
+// runner's V3 issuance uses. One canonical finish argv, the V3 CLI's, so a surface finish and the
+// same typed command freeze byte-identical cards; and the journal's check receipts as the terminal
+// body's check rows. M2 of this sprint, the runner's issuance, is their first caller.
+
+import (
+	"errors"
+
+	"github.com/sunholo-data/ailang-world/host/approval"
+	"github.com/sunholo-data/ailang-world/host/store"
+)
+
+var errOperatorFinishJournalBody = errors.New("finish journal does not match its pinned checks; the PR body cannot be rendered")
+
+// operatorFinishVerbArgv is canonicalFinishArgv's line for an admitted surface finish: the
+// flags in fs.Visit's lexical order (--confirm-on-surface, --preset, --ready), never
+// approval.OperatorArgv's review order.
+func operatorFinishVerbArgv(episode string, o approval.OperatorOptions) []string {
+	argv := []string{"ailang-worldd", "episode", "finish", episode}
+	if o.ConfirmOnSurface {
+		argv = append(argv, "--confirm-on-surface")
+	}
+	argv = append(argv, "--preset", o.Preset)
+	if o.Ready {
+		argv = append(argv, "--ready")
+	}
+	return argv
+}
+
+// operatorFinishBodyChecks maps the runner journal's check receipts onto the terminal body's
+// rows. The journal must hold one receipt per pinned check, in order and by name. A runner never
+// runs an unsandboxed check, so such a pin is refused here as well.
+func operatorFinishBodyChecks(journal []store.OperatorFinishCheck, pinned []store.StartCheck) ([]finishCheckResult, error) {
+	if len(journal) != len(pinned) {
+		return nil, errOperatorFinishJournalBody
+	}
+	out := make([]finishCheckResult, 0, len(journal))
+	for i, receipt := range journal {
+		if receipt.Name != pinned[i].Name || pinned[i].Unsandboxed || receipt.Result != "passed" && receipt.Result != "failed" {
+			return nil, errOperatorFinishJournalBody
+		}
+		out = append(out, finishCheckResult{Name: receipt.Name, Passed: receipt.Result == "passed", Entry: receipt.Entry, Ref: receipt.Ref})
+	}
+	return out, nil
+}
--- a/cmd/ailang-worldd/operator_finish_card_test.go
+++ b/cmd/ailang-worldd/operator_finish_card_test.go
@@ -0,0 +1,117 @@
+package main
+
+// Row 243 V4 S10b M1 (S10 plan §1.5 premises 2 and 4): the runner's V3 card uses the V3 CLI's
+// canonical argv for the same command, read through the CLI's own flag set, and renders its PR
+// body from the journal exactly as the terminal renders it from its own check results.
+
+import (
+	"encoding/json"
+	"errors"
+	"path/filepath"
+	"reflect"
+	"slices"
+	"strings"
+	"testing"
+
+	"github.com/sunholo-data/ailang-world/host/approval"
+	"github.com/sunholo-data/ailang-world/host/checkrun"
+	"github.com/sunholo-data/ailang-world/host/daemon"
+	"github.com/sunholo-data/ailang-world/host/store"
+	"github.com/sunholo-data/ailang-world/host/verbs"
+)
+
+func TestOperatorFinishVerbArgv(t *testing.T) {
+	const ep = "ep-argv"
+	for _, tc := range []struct {
+		name string
+		o    approval.OperatorOptions
+		args []string // another spelling of the same command
+	}{
+		{"surface", approval.OperatorOptions{Preset: "sol", ConfirmOnSurface: true}, []string{"--confirm-on-surface", ep, "--preset=sol"}},
+		{"surface-ready", approval.OperatorOptions{Preset: "sol", ConfirmOnSurface: true, Ready: true}, []string{"--ready", "--preset", "sol", ep, "--confirm-on-surface"}},
+		{"typed", approval.OperatorOptions{Preset: "sol"}, []string{ep, "--preset", "sol"}},
+	} {
+		t.Run(tc.name, func(t *testing.T) {
+			reviewed := approval.OperatorArgv("finish", ep, tc.o)
+			got := operatorFinishVerbArgv(ep, tc.o)
+			for _, args := range [][]string{reviewed[3:], tc.args} {
+				fs := cliEpisodeFlagSet(t, "finish")
+				pos, err := verbs.ParseInterleaved(fs, args)
+				if err != nil || !slices.Equal(pos, []string{ep}) {
+					t.Fatalf("CLI parse of %q: %v %v", args, pos, err)
+				}
+				if want := canonicalFinishArgv(fs, nil, ep); !slices.Equal(got, want) {
+					t.Fatalf("runner argv %q, CLI canonical %q", got, want)
+				}
+			}
+			if tc.o.ConfirmOnSurface && slices.Equal(got, reviewed) {
+				t.Fatalf("premise 2 changed: the review argv is the V3 argv %q", got)
+			}
+		})
+	}
+}
+
+func TestOperatorFinishBodyChecks(t *testing.T) {
+	rep := daemon.EpisodeReport{Episode: "ep-body", Entries: [2]int64{3, 9}, TotalCalls: 4,
+		Start: &store.EpisodeStart{Episode: "ep-body", Agent: "codex", Model: "fixture"}}
+	pinned := []store.StartCheck{{Name: "unit", Argv: []string{"go", "test"}, Cwd: ".", TimeoutS: 30, Sandbox: "workspace-exec"},
+		{Name: "lint", Argv: []string{"go", "vet"}, Cwd: ".", TimeoutS: 30, Sandbox: "workspace-exec"}}
+	// Each side builds its rows the way its own path does: the terminal's finishCheckResult
+	// (episode_finish.go) and the runner's observed journal receipt (operator_finish_local.go).
+	var terminal []finishCheckResult
+	var journal []store.OperatorFinishCheck
+	for i, check := range pinned {
+		passed := i == 0
+		outcome := finishOutcome(rep, check, checkrun.Result{ExitCode: map[bool]int{true: 0, false: 1}[passed]}, passed)
+		raw, _ := json.Marshal(outcome)
+		canonical, _, err := parseTaskOutcome(raw)
+		if err != nil {
+			t.Fatal(err)
+		}
+		entry := int64(11 + i)
+		terminal = append(terminal, finishCheckResult{check.Name, check.Unsandboxed, passed, entry, taskOutcomeObject(canonical).Hash})
+		class := map[bool]string{true: "passed", false: "failed"}[passed]
+		journal = append(journal, store.OperatorFinishCheck{Name: check.Name, Result: class, Ref: taskOutcomeObject(canonical).Hash, Entry: entry})
+	}
+	got, err := operatorFinishBodyChecks(journal, pinned)
+	if err != nil || !reflect.DeepEqual(got, terminal) {
+		t.Fatalf("journal rows %+v %v, terminal rows %+v", got, err, terminal)
+	}
+	db := filepath.Join(t.TempDir(), "world.db")
+	sha := strings.Repeat("a", 40)
+	want, wantErr := renderReportMarkdown(rep, db, reportAdditions{Checks: terminal, Commit: sha, Finish: true})
+	body, bodyErr := renderReportMarkdown(rep, db, reportAdditions{Checks: got, Commit: sha, Finish: true})
+	if wantErr != nil || bodyErr != nil || body != want || !strings.Contains(body, "- lint: FAILED (sandboxed), outcome entry 12") {
+		t.Fatalf("PR body differs from the terminal's: %v %v\n%s", wantErr, bodyErr, body)
+	}
+	for _, tc := range []struct {
+		name string
+		edit func([]store.OperatorFinishCheck, []store.StartCheck) ([]store.OperatorFinishCheck, []store.StartCheck)
+	}{
+		{"missing-receipt", func(j []store.OperatorFinishCheck, p []store.StartCheck) ([]store.OperatorFinishCheck, []store.StartCheck) {
+			return j[:1], p
+		}},
+		{"extra-receipt", func(j []store.OperatorFinishCheck, p []store.StartCheck) ([]store.OperatorFinishCheck, []store.StartCheck) {
+			return j, p[:1]
+		}},
+		{"renamed", func(j []store.OperatorFinishCheck, p []store.StartCheck) ([]store.OperatorFinishCheck, []store.StartCheck) {
+			j[1].Name = "other"
+			return j, p
+		}},
+		{"unknown-result", func(j []store.OperatorFinishCheck, p []store.StartCheck) ([]store.OperatorFinishCheck, []store.StartCheck) {
+			j[1].Result = "skipped"
+			return j, p
+		}},
+		{"unsandboxed-pin", func(j []store.OperatorFinishCheck, p []store.StartCheck) ([]store.OperatorFinishCheck, []store.StartCheck) {
+			p[0].Unsandboxed = true
+			return j, p
+		}},
+	} {
+		t.Run(tc.name, func(t *testing.T) {
+			j, p := tc.edit(slices.Clone(journal), slices.Clone(pinned))
+			if rows, err := operatorFinishBodyChecks(j, p); !errors.Is(err, errOperatorFinishJournalBody) || rows != nil {
+				t.Fatalf("adapter accepted %s: %+v %v", tc.name, rows, err)
+			}
+		})
+	}
+}
--- a/cmd/ailang-worldd/operator_finish_route_test.go
+++ b/cmd/ailang-worldd/operator_finish_route_test.go
@@ -51,7 +51,7 @@
 	effectTrace := filepath.Join(f.home, "git-effect-trace")
 	tools := f.c.ToolDirs[0]
 	f.c.FinishRemotes = []string{fixtureFinishRemote}
-	writeFinishTestTool(t, &f.c, tools, "gh", "case \"$1 $2\" in 'auth status'|'label list') ;; 'repo view') printf 'WRITE\\n';; *) touch "+shellQuote(trace)+"; exit 96;; esac\n")
+	writeFinishTestTool(t, &f.c, tools, "gh", "case \"$1 $2\" in 'auth status') ;; 'label list') printf '[]\\n';; 'repo view') printf 'WRITE\\n';; *) touch "+shellQuote(trace)+"; exit 96;; esac\n")
 	writeFinishTestTool(t, &f.c, tools, "git", "for arg; do case \"$arg\" in push|fetch|clone|pull|send-pack|fetch-pack|receive-pack|upload-pack|remote|submodule) touch "+shellQuote(trace)+"; exit 96;; esac; done\n"+
 		"case \" $* \" in *' ls-remote '*) exec "+shellQuote(repo.git)+" --git-dir=/dev/null ls-remote --symref -- "+shellQuote(bare)+" HEAD;; esac\n"+
 		"for arg; do case \"$arg\" in commit-tree|update-ref|read-tree) printf '%s\\n' \"$arg\" >> "+shellQuote(effectTrace)+";; esac; done\n"+
--- a/cmd/ailang-worldd/operator_finish_runner.go
+++ b/cmd/ailang-worldd/operator_finish_runner.go
@@ -212,7 +212,7 @@
 			return errOperatorFinishTerminal
 		}
 	}
-	if err := prepareOperatorFinish(ctx, c, m.Remote.URL); err != nil {
+	if _, err := prepareOperatorFinish(ctx, c, m.Remote.URL); err != nil {
 		return err
 	}
 
--- a/cmd/ailang-worldd/operator_finish_runner_test.go
+++ b/cmd/ailang-worldd/operator_finish_runner_test.go
@@ -34,7 +34,7 @@
 			trace := filepath.Join(tools, "trace")
 			c := runnerConfig{Home: path, Credentials: work.manifest.Store, UID: os.Getuid(), ToolDirs: []string{tools},
 				Executables: make(map[string]string), FinishRemotes: []string{work.manifest.Remote.URL}}
-			writeFinishTestTool(t, &c, tools, "gh", "case \"$1\" in auth|label) ;; repo) printf 'WRITE\\n';; *) exit 83;; esac\n")
+			writeFinishTestTool(t, &c, tools, "gh", "case \"$1\" in auth) ;; label) printf '[]\\n';; repo) printf 'WRITE\\n';; *) exit 83;; esac\n")
 			writeFinishTestTool(t, &c, tools, "git", "printf 'remote-read\\n' >> "+shellQuote(trace)+"\nexit 1\n")
 			before := serviceFileHash(work.manifest.Store)
 			ctx := activationTestContext(t)
--- a/cmd/ailang-worldd/operator_runner.go
+++ b/cmd/ailang-worldd/operator_runner.go
@@ -96,7 +96,7 @@
 		ctx, cancel := e.operatorContext(30 * time.Second)
 		h.Readiness = "both"
 		for _, remote := range c.FinishRemotes {
-			if err := prepareOperatorFinish(ctx, c, remote); err != nil {
+			if _, err := prepareOperatorFinish(ctx, c, remote); err != nil {
 				fmt.Fprintln(errOut, err)
 				h.Readiness = "start"
 				break
--- a/cmd/ailang-worldd/operator_service.go
+++ b/cmd/ailang-worldd/operator_service.go
@@ -352,7 +352,7 @@
 			}
 			ctx, done := e.operatorContext(30 * time.Second)
 			for _, remote := range c.FinishRemotes {
-				if err := prepareOperatorFinish(ctx, c, remote); err != nil {
+				if _, err := prepareOperatorFinish(ctx, c, remote); err != nil {
 					fmt.Fprintln(out, err)
 					break
 				}
--- a/host/daemon/surface_operator_card_test.go
+++ b/host/daemon/surface_operator_card_test.go
@@ -117,9 +117,24 @@
 			return signed, err
 		}
 		before := a.credState()
+		decisions, _ := decideRig{a}.decisions()
 		got := a.confirm(cfID, confirmSSH(t, apSigner, approval.VerbNamespace, row))
 		if got.Code != http.StatusConflict || !strings.Contains(got.Body.String(), "no longer awaits it") || a.credState() != before {
 			t.Fatalf("consume-time linked card: HTTP %d %s", got.Code, got.Body.String())
 		}
+		// judge-452 residual (design §9 RV2, surface_confirm.go C14/C15): the cancel landed after
+		// C14, so the world store holds exactly one approval decision for the scope, which no V3
+		// row names (credState above: the row stays pending with no decision_ref). It is inert: a
+		// runner reads a decision only through its consumed row's decision_ref. A retry is refused
+		// at C8b before any decision, so the orphan stays one.
+		if n, _ := (decideRig{a}).decisions(); n != decisions+1 {
+			t.Fatalf("C14-then-cancel recorded %d world decisions, want exactly one", n-decisions)
+		}
+		after := a.confirmState()
+		judgeVerbSSH = authority.JudgeVerbSSH
+		retry := a.confirm(cfID, confirmSSH(t, apSigner, approval.VerbNamespace, row))
+		if retry.Code != http.StatusConflict || !strings.Contains(retry.Body.String(), "no longer awaits it") || a.confirmState() != after {
+			t.Fatalf("retry after C14-then-cancel: HTTP %d %s", retry.Code, retry.Body.String())
+		}
 	})
 }
--- a/host/store/operator_finish_card.go
+++ b/host/store/operator_finish_card.go
@@ -136,3 +136,25 @@
 	}
 	return operatorCardLive(ctx, c.db, id)
 }
+
+// NextOperatorFinishCard is the runner's bounded selector for the V3 hand-off
+// (S10 plan §1.5 premise 3), which NextOperatorFinish never revisits: owner's
+// finish action with an observed local commit and no frozen card yet, or its
+// awaiting action whose fresh frozen card has no V3 row and no pending
+// competitor for the episode (design §3.3: a re-put would supersede it).
+func (c *Credentials) NextOperatorFinishCard(ctx context.Context, owner string, now int64) (OperatorActionRow, error) {
+	if err := c.operatorAccess(ctx); err != nil {
+		return OperatorActionRow{}, err
+	}
+	return scanOperatorAction(c.db.QueryRowContext(ctx, `SELECT `+operatorColumns+` FROM operator_actions
+		WHERE kind='finish' AND owner=? AND (state IN ('claimed','running')
+		AND EXISTS (SELECT 1 FROM operator_action_steps s WHERE s.action_id=operator_actions.id AND s.kind='commit'
+			AND json_extract(s.receipt,'$.state')='local-commit-done')
+		AND NOT EXISTS (SELECT 1 FROM operator_action_steps s WHERE s.action_id=operator_actions.id AND s.kind='v3-card')
+		OR state='awaiting-pr-confirmation'
+		AND EXISTS (SELECT 1 FROM operator_action_steps s WHERE s.action_id=operator_actions.id AND s.kind='v3-card'
+			AND s.identity=operator_actions.v3_id AND s.owner=operator_actions.owner AND json_extract(s.receipt,'$.expiresAt')>?)
+		AND NOT EXISTS (SELECT 1 FROM verb_requests v WHERE v.request_id=operator_actions.v3_id
+			OR v.episode_id=operator_actions.episode_id AND v.consumed_at IS NULL))
+		ORDER BY created_at,id LIMIT 1`, owner, now))
+}
--- a/host/store/operator_finish_card_test.go
+++ b/host/store/operator_finish_card_test.go
@@ -86,6 +86,10 @@
 		}, nil, ErrBadVerbRequest},
 		{"expired", "runner", func(_ *OperatorCAS, card *OperatorFinishCard, now *int64) { *now = card.ExpiresAt }, nil, ErrOperatorInput},
 		{"clock-behind", "runner", func(_ *OperatorCAS, card *OperatorFinishCard, now *int64) { *now = card.CreatedAt - 1 }, nil, ErrOperatorInput},
+		// judge-452 j06: a confirmed action has no owner (schema CHECK), so owner=? refuses it too.
+		{"confirmed", "runner", nil, func(t *testing.T, c *Credentials) {
+			operatorExec(t, c, `UPDATE operator_actions SET state = 'confirmed', owner = NULL`)
+		}, ErrOperatorConflict},
 		{"already-linked", "runner", nil, func(t *testing.T, c *Credentials) {
 			operatorExec(t, c, `UPDATE operator_actions SET v3_id = 'vr-00000000000000ff'`)
 		}, ErrOperatorConflict},
@@ -239,3 +243,66 @@
 		t.Fatalf("schema-9 standalone consume: %v", err)
 	}
 }
+
+// S10 plan §1.5 premise 3: NextOperatorFinish never revisits a committed action, so the V3
+// hand-off has its own bounded selector. It returns only the owner's action that still needs a
+// card, or whose fresh frozen card has no V3 row; every other row is ErrOperatorMissing.
+func TestNextOperatorFinishCard(t *testing.T) {
+	ctx := testCtx(t)
+	for _, tc := range []struct {
+		name, owner string
+		link, put   bool
+		update      string
+		at          func(OperatorFinishCard) int64
+		selected    bool
+	}{
+		{"committed", "runner", false, false, ``, nil, true},
+		{"other-owner", "other", false, false, ``, nil, false},
+		{"commit-reserved", "runner", false, false, `UPDATE operator_action_steps SET phase = 'reserved', receipt = NULL WHERE kind = 'commit'`, nil, false},
+		{"commit-failed", "runner", false, false, `UPDATE operator_action_steps SET receipt = '{"state":"commit-failed"}' WHERE kind = 'commit'`, nil, false},
+		{"uncertain", "runner", false, false, `UPDATE operator_actions SET state = 'uncertain'`, nil, false},
+		{"start-kind", "runner", false, false, `UPDATE operator_actions SET kind = 'start'`, nil, false},
+		{"card-unlinked", "runner", true, false, `UPDATE operator_actions SET state = 'running', v3_id = NULL`, nil, false},
+		{"awaiting-row-absent", "runner", true, false, ``, nil, true},
+		{"awaiting-row-present", "runner", true, true, ``, nil, false},
+		{"awaiting-expired", "runner", true, false, ``, func(card OperatorFinishCard) int64 { return card.ExpiresAt }, false},
+		{"awaiting-other-owner", "other", true, false, `UPDATE operator_actions SET owner = 'other'`, nil, false},
+		{"awaiting-relinked", "runner", true, false, `UPDATE operator_actions SET v3_id = 'vr-00000000000000ff'`, nil, false},
+		{"awaiting-row-consumed", "runner", true, true, `UPDATE verb_requests SET consumed_at = 1600, outcome = 'superseded'`, nil, false},
+		{"awaiting-competitor", "runner", true, false, ``, nil, false},
+		{"awaiting-consumed-competitor", "runner", true, false, `UPDATE verb_requests SET consumed_at = 1600, outcome = 'superseded'`, nil, true},
+	} {
+		t.Run(tc.name, func(t *testing.T) {
+			c, cas, card := cardFixture(t)
+			if _, err := c.NextOperatorFinish(ctx, card.CreatedAt); !errors.Is(err, ErrOperatorMissing) {
+				t.Fatalf("NextOperatorFinish revisited a committed action: %v", err)
+			}
+			if tc.link {
+				if err := c.LinkOperatorFinishCard(ctx, cas, "runner", card, card.CreatedAt); err != nil {
+					t.Fatal(err)
+				}
+			}
+			if tc.put {
+				vrPut(t, c, card.Row("w1"), card.CreatedAt)
+			}
+			if strings.Contains(tc.name, "competitor") {
+				vrPut(t, c, vrRow(t, 2, "w1", 1600), 1600)
+			}
+			if tc.update != "" {
+				operatorExec(t, c, tc.update)
+			}
+			now := card.CreatedAt
+			if tc.at != nil {
+				now = tc.at(card)
+			}
+			before := cardState(t, c)
+			row, err := c.NextOperatorFinishCard(ctx, tc.owner, now)
+			if cardState(t, c) != before {
+				t.Fatal("the selector wrote")
+			}
+			if tc.selected && (err != nil || row.ID != cas.ID || row.Owner != tc.owner) || !tc.selected && !errors.Is(err, ErrOperatorMissing) {
+				t.Fatalf("selector: %+v %v, selected=%v", row, err, tc.selected)
+			}
+		})
+	}
+}
````

### M2 — runner issuance of the linked V3 card and its restart windows

````diff M2
--- a/cmd/ailang-worldd/operator_finish_card.go
+++ b/cmd/ailang-worldd/operator_finish_card.go
@@ -1,17 +1,28 @@
 package main
 
-// Row 243 V4 S10b M1 (design §4.3 F1 step 3, S10 plan §1.5 premises 2 and 4): the pure parts the
-// runner's V3 issuance uses. One canonical finish argv, the V3 CLI's, so a surface finish and the
-// same typed command freeze byte-identical cards; and the journal's check receipts as the terminal
-// body's check rows. M2 of this sprint, the runner's issuance, is their first caller.
+// Row 243 V4 S10b (design §4.3 F1 step 3, §3.3 finish body and PR prompt, S10 plan §1.5): the
+// runner's V3 issuance. One canonical finish argv, the V3 CLI's, so a surface finish and the same
+// typed command freeze byte-identical cards; the journal's check receipts as the terminal body's
+// check rows; then the frozen card, linked before its V3 row is put, and re-put only from those
+// frozen bytes after a restart.
 
 import (
+	"context"
+	"crypto/sha256"
+	"encoding/hex"
 	"errors"
+	"fmt"
+	"strings"
+	"syscall"
+	"time"
 
 	"github.com/sunholo-data/ailang-world/host/approval"
+	"github.com/sunholo-data/ailang-world/host/broker"
 	"github.com/sunholo-data/ailang-world/host/store"
 )
 
+var errOperatorFinishCard = errors.New("PR confirmation was not issued; the local commit is retained")
+
 var errOperatorFinishJournalBody = errors.New("finish journal does not match its pinned checks; the PR body cannot be rendered")
 
 // operatorFinishVerbArgv is canonicalFinishArgv's line for an admitted surface finish: the
@@ -45,3 +56,127 @@
 	}
 	return out, nil
 }
+
+// issueFinishCard is consumeFinish's turn when no finish needs local work: the owner's committed
+// action gets its frozen V3 card, or its awaiting card gets the V3 row a restart lost. It returns
+// store.ErrOperatorMissing when neither exists, as NextOperatorFinish does.
+func (e serviceEnv) issueFinishCard(ctx context.Context, c runnerConfig, h store.OperatorHeartbeat, src operatorStartSource,
+	ro *store.Credentials) error {
+	row, err := ro.NextOperatorFinishCard(ctx, h.Owner.Nonce, src.clock())
+	if err != nil {
+		return err
+	}
+	a, m, _, err := finishManifestForRow(c, row)
+	if err != nil {
+		return err
+	}
+	cas := operatorPreparationCAS(row)
+	if row.State == "awaiting-pr-confirmation" {
+		card, err := ro.OperatorFinishCard(ctx, cas)
+		if err != nil {
+			return err
+		}
+		return putFinishCard(e, c, card, row.Episode, src.clock())
+	}
+	auth, err := planOperatorFinishAuth(c, m.Remote.URL)
+	if err != nil {
+		return err
+	}
+	hasLabel, err := auth.prepare(ctx)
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
+	defer lock.Close() // OpenOperatorEpisodeLock verified it; no descriptor is lent here.
+	// The commit is durable, so the signed deadline proves what was approved (as an observation
+	// does); the card is a new key's authority and carries its own expiry.
+	if _, err := verifyOperatorFinishPrep(ctx, ro, a, min(src.clock(), row.ExpiresAt-1), cas, row.Owner); err != nil {
+		return err
+	}
+	card, err := e.freezeFinishCard(ctx, c, ro, row, a, m, auth.Repo, hasLabel, src.clock())
+	if err != nil {
+		return err
+	}
+	err = runnerWrite(c.Credentials, func(db *store.Credentials) error {
+		write, cancel := e.operatorContext(time.Second)
+		defer cancel()
+		live, err := db.OperatorHeartbeat(write)
+		if err != nil || live.Owner != h.Owner {
+			return store.ErrOperatorRunner
+		}
+		return db.LinkOperatorFinishCard(write, cas, row.Owner, card, src.clock())
+	})
+	if err != nil {
+		return errors.Join(errOperatorFinishCard, err)
+	}
+	return putFinishCard(e, c, card, row.Episode, src.clock())
+}
+
+// freezeFinishCard builds the canonical V3 request from the actual commit and body (§1.5
+// premises 1, 2 and 4) and draws its id and challenge. Nothing is written.
+func (e serviceEnv) freezeFinishCard(ctx context.Context, c runnerConfig, ro *store.Credentials, row store.OperatorActionRow,
+	a approval.OperatorAction, m store.OperatorFinishReview, repo string, hasLabel bool, now int64) (store.OperatorFinishCard, error) {
+	var card store.OperatorFinishCard
+	// The selector and LinkOperatorFinishCard both require the observed local-commit-done SHA.
+	j, err := ro.ReadOperatorFinishJournal(ctx, operatorPreparationCAS(row))
+	if err != nil {
+		return card, errOperatorFinishUncertain
+	}
+	start, err := ro.EpisodeStart(ctx, m.Episode)
+	if err != nil || start == nil || start.Remote != m.Remote || start.Base != m.Base {
+		return card, errOperatorFinishUncertain
+	}
+	checks, err := operatorFinishBodyChecks(j.Checks, m.Checks)
+	if err != nil {
+		return card, err
+	}
+	_, rep, err := fetchReport(ctx, finishClient(c.Address), m.Episode)
+	if err != nil || rep.Episode != m.Episode {
+		return card, errors.Join(errOperatorFinishCard, errOperatorFinishEligibility)
+	}
+	body, err := renderReportMarkdown(rep, c.World, reportAdditions{Checks: checks, Commit: j.Commit.SHA,
+		Unattributed: m.Unattributed, Protected: m.Protected, Finish: true})
+	if err != nil {
+		return card, errors.Join(errOperatorFinishCard, err)
+	}
+	// The reviewed message is the title, then the frozen paragraph and trailer (frozen()).
+	title, _, _ := strings.Cut(m.Commit.Message, "\n\n")
+	scope := broker.FinishApprovalScope{Repository: repo, Remote: m.Remote.URL, Head: start.Branch, SHA: j.Commit.SHA,
+		Base: start.Base.Branch, TitleSHA256: finishSHA([]byte(title)), BodySHA256: finishSHA([]byte(body)),
+		Draft: !a.Options.Ready, CreateLabel: !hasLabel, ExpiresAt: now + 900}
+	scopeText := broker.FormatFinishApprovalScope(scope)
+	_, canon, err := finishVerbRequest(surfaceFinish{ep: m.Episode, sha: j.Commit.SHA, argv: operatorFinishVerbArgv(m.Episode, a.Options),
+		scope: scope, scopeText: scopeText, title: title, body: body, committer: m.Commit.Committer, protected: m.Protected})
+	if err != nil {
+		return card, errors.Join(errOperatorFinishCard, err)
+	}
+	var id [8]byte
+	var challenge [32]byte
+	if e.terminal.random == nil || e.terminal.random(id[:]) != nil || e.terminal.random(challenge[:]) != nil {
+		return card, fmt.Errorf("%w: no randomness for the request id and challenge", errOperatorFinishCard)
+	}
+	digest := sha256.Sum256(canon)
+	return store.OperatorFinishCard{Request: "vr-" + hex.EncodeToString(id[:]), SHA: j.Commit.SHA, Bytes: canon,
+		Digest: hex.EncodeToString(digest[:]), Challenge: hex.EncodeToString(challenge[:]), CreatedAt: now,
+		ExpiresAt: now + int64(approval.VerbRequestLifetime/time.Second)}, nil
+}
+
+// putFinishCard is the runner's one V3 put: the row is the frozen card's own bytes, id,
+// challenge and expiry, both on issuance and when a restart finds the row absent.
+func putFinishCard(e serviceEnv, c runnerConfig, card store.OperatorFinishCard, episode string, now int64) error {
+	err := runnerWrite(c.Credentials, func(db *store.Credentials) error {
+		write, cancel := e.operatorContext(time.Second)
+		defer cancel()
+		return db.PutVerbRequest(write, card.Row(episode), now)
+	})
+	if err != nil {
+		return errors.Join(errOperatorFinishCard, err)
+	}
+	return nil
+}
--- a/cmd/ailang-worldd/operator_finish_issue_test.go
+++ b/cmd/ailang-worldd/operator_finish_issue_test.go
@@ -0,0 +1,328 @@
+package main
+
+// Row 243 V4 S10b M2 (design §4.3 F1 step 3, §3.3 finish body and PR prompt, §5.4
+// TestOperatorFinishCardWriteRefusal and TestOperatorFinishCardRestart): the runner issues the
+// linked V3 card for the route's own committed action. Every refusal keeps the commit, the eight-
+// part state and the V3 table; the card is linked before its row is put, and a lost row is re-put
+// from the frozen bytes only, while fresh.
+
+import (
+	"crypto/sha256"
+	"encoding/hex"
+	"encoding/json"
+	"errors"
+	"fmt"
+	"os"
+	"path/filepath"
+	"slices"
+	"strings"
+	"testing"
+
+	"github.com/sunholo-data/ailang-world/host/approval"
+	"github.com/sunholo-data/ailang-world/host/broker"
+	"github.com/sunholo-data/ailang-world/host/daemon"
+	"github.com/sunholo-data/ailang-world/host/store"
+)
+
+// cardRows is the V3 and link witness beside p.state: the action's state, generation and v3_id,
+// every v3-card step and every verb_requests row.
+func (p finishRechecks) cardRows(t *testing.T) string {
+	t.Helper()
+	ctx, stop := p.f.env.operatorContext(activationTestBudget)
+	defer stop()
+	var out string
+	if err := p.f.worktreeStartRig.db.QueryRowContext(ctx, `SELECT
+  (SELECT group_concat(state||generation||quote(v3_id), ';') FROM operator_actions WHERE kind='finish') || '|' ||
+  coalesce((SELECT group_concat(identity||hex(receipt), ';') FROM operator_action_steps WHERE kind='v3-card'), '') || '|' ||
+  coalesce((SELECT group_concat(request_id||hex(request)||challenge||expires_at||quote(outcome), ';') FROM verb_requests), '')`).Scan(&out); err != nil {
+		t.Fatal(err)
+	}
+	return out
+}
+
+func (p finishRechecks) card(t *testing.T, row store.OperatorActionRow, j store.OperatorFinishJournal, reason func() string) {
+	t.Helper()
+	f := p.f
+	ctx := activationTestContext(t)
+	// Undo recovery's commit-failed probe: the committed action of the local hand-off.
+	original, _ := json.Marshal(j.Commit)
+	p.exec(t, "UPDATE operator_action_steps SET phase='observed',version=?,receipt=? WHERE action_id=? AND kind='commit'",
+		j.CommitKey.Version, original, row.ID)
+	draws := 0
+	f.env.terminal.random = func(b []byte) error {
+		draws++
+		for i := range b {
+			b[i] = byte(draws*16 + i)
+		}
+		return nil
+	}
+	refuse := func(name string, want error, text string, setup func() func()) {
+		t.Helper()
+		t.Run("card/"+name, func(t *testing.T) {
+			undo := setup()
+			before, rows := p.state(t), p.cardRows(t)
+			err := p.run()
+			after, afterRows := p.state(t), p.cardRows(t)
+			undo()
+			if !errors.Is(err, want) || !strings.Contains(fmt.Sprint(err), text) || after != before || afterRows != rows {
+				t.Fatalf("%s: %v, want %v with the commit, link and V3 rows unchanged", name, err, want)
+			}
+		})
+	}
+	nothing := func() func() { return func() {} }
+	refuse("too-large", errOperatorFinishCard, "at most 131072", func() func() {
+		// Each of the body's capped sections fills with bytes JSON spells as six: the 60,000-byte
+		// body passes V9 and its canonical request exceeds MaxVerbRequestBytes (V10).
+		saved, calls := p.report.Writes.Written, p.report.CallsByTool
+		p.report.Writes.Written, p.report.CallsByTool = nil, map[string]int{}
+		for i := 0; i < 200; i++ {
+			name := fmt.Sprintf("%03d-", i) + strings.Repeat("\x01", 200)
+			p.report.Writes.Written = append(p.report.Writes.Written, daemon.ReportWrite{Path: name, Op: "write", Count: 1})
+			p.report.CallsByTool[name] = 1
+		}
+		return func() { p.report.Writes.Written, p.report.CallsByTool = saved, calls }
+	})
+	entropy := func(fail int) func() func() {
+		return func() func() {
+			saved, calls := f.env.terminal.random, 0
+			f.env.terminal.random = func(b []byte) error {
+				if calls++; calls == fail {
+					return errors.New("fixture entropy failure")
+				}
+				return saved(b)
+			}
+			if fail == 0 {
+				f.env.terminal.random = nil
+			}
+			return func() { f.env.terminal.random = saved }
+		}
+	}
+	refuse("entropy-id", errOperatorFinishCard, "no randomness", entropy(1))
+	refuse("entropy-challenge", errOperatorFinishCard, "no randomness", entropy(2))
+	refuse("entropy-absent", errOperatorFinishCard, "no randomness", entropy(0))
+	refuse("busy-store", errOperatorFinishCard, "writer", func() func() {
+		held, err := store.OpenCredentials(f.creds)
+		if err != nil {
+			t.Fatal(err)
+		}
+		return func() { _ = held.Close() }
+	})
+	refuse("episode-busy", store.ErrOperatorConflict, "", func() func() {
+		held, err := store.OpenOperatorEpisodeLock(f.creds, row.Episode)
+		if err != nil {
+			t.Fatalf("could not hold the episode turn: %v", err)
+		}
+		return func() { _ = held.Close() }
+	})
+	refuse("episode-lock-unsafe", store.ErrOperatorConflict, "unsafe episode lock", func() func() {
+		path := store.OperatorEpisodeLockPath(f.creds, row.Episode)
+		if err := os.Chmod(path, 0644); err != nil {
+			t.Fatal(err)
+		}
+		return func() {
+			if err := os.Chmod(path, 0600); err != nil {
+				t.Fatal(err)
+			}
+		}
+	})
+	refuse("manifest-remote", approval.ErrNotVerified, "", func() func() {
+		saved := f.c.FinishRemotes
+		f.c.FinishRemotes = nil
+		return func() { f.c.FinishRemotes = saved }
+	})
+	refuse("github-tools", operatorGitHubAuth(2), "", func() func() {
+		gh := filepath.Join(f.c.ToolDirs[0], "gh")
+		saved := f.c.Executables[gh]
+		delete(f.c.Executables, gh)
+		return func() { f.c.Executables[gh] = saved }
+	})
+	refuse("forged-approver", approval.ErrNotVerified, "", func() func() {
+		p.exec(t, "UPDATE operator_actions SET approved_by='ssh:forged' WHERE id=?", row.ID)
+		return func() { p.exec(t, "UPDATE operator_actions SET approved_by=? WHERE id=?", row.ApprovedBy, row.ID) }
+	})
+	refuse("replaced-runner", store.ErrOperatorRunner, "", func() func() {
+		p.exec(t, "UPDATE operator_runner_state SET owner='replaced'")
+		return func() { p.exec(t, "UPDATE operator_runner_state SET owner=?", f.h.Owner.Nonce) }
+	})
+	refuse("heartbeat-unreadable", store.ErrOperatorRunner, "", func() func() {
+		var seen int64
+		if err := f.worktreeStartRig.db.QueryRowContext(ctx, "SELECT seen_at FROM operator_runner_state").Scan(&seen); err != nil {
+			t.Fatal(err)
+		}
+		p.exec(t, "UPDATE operator_runner_state SET seen_at='unreadable'")
+		return func() { p.exec(t, "UPDATE operator_runner_state SET seen_at=?", seen) }
+	})
+	refuse("github-auth", operatorGitHubAuth(3), "", func() func() {
+		gh := filepath.Join(f.c.ToolDirs[0], "gh")
+		saved := readStartFixtureFile(t, gh)
+		writeFinishTestTool(t, &f.c, f.c.ToolDirs[0], "gh", "exit 7\n")
+		return func() {
+			seedStartFixtureFile(t, gh, saved)
+			f.c.Executables[gh] = serviceFileHash(gh)
+		}
+	})
+	refuse("start-missing", errOperatorFinishUncertain, "", func() func() {
+		p.exec(t, "DELETE FROM episode_starts WHERE episode=?", row.Episode)
+		return func() {
+			p.exec(t, "INSERT INTO episode_starts(episode,start_json) VALUES (?,?)", row.Episode, string(p.startWire))
+		}
+	})
+	refuse("commit-receipt-bad", errOperatorFinishUncertain, "", func() func() {
+		bad, _ := json.Marshal(store.OperatorFinishLocalCommit{State: store.OperatorLocalCommitDone, SHA: "HEAD"})
+		p.exec(t, "UPDATE operator_action_steps SET receipt=? WHERE action_id=? AND kind='commit'", bad, row.ID)
+		return func() {
+			p.exec(t, "UPDATE operator_action_steps SET receipt=? WHERE action_id=? AND kind='commit'", original, row.ID)
+		}
+	})
+	refuse("start-changed", errOperatorFinishUncertain, "", func() func() {
+		changed := *p.start
+		changed.Base.Branch = "elsewhere"
+		p.setStart(t, &changed)
+		return func() { p.setStart(t, p.start) }
+	})
+	refuse("journal-renamed", errOperatorFinishJournalBody, "", func() func() {
+		renamed, _ := json.Marshal(store.OperatorFinishCheck{Name: "renamed", Result: j.Checks[0].Result, Ref: j.Checks[0].Ref, Entry: j.Checks[0].Entry})
+		passed, _ := json.Marshal(j.Checks[0])
+		p.exec(t, "UPDATE operator_action_steps SET receipt=? WHERE action_id=? AND kind='checks'", renamed, row.ID)
+		return func() {
+			p.exec(t, "UPDATE operator_action_steps SET receipt=? WHERE action_id=? AND kind='checks'", passed, row.ID)
+		}
+	})
+	refuse("report-unreadable", errOperatorFinishEligibility, "", func() func() {
+		*p.malformed = true
+		return func() { *p.malformed = false }
+	})
+	refuse("report-episode", errOperatorFinishEligibility, "", func() func() {
+		p.report.Episode = "other"
+		return func() { p.report.Episode = row.Episode }
+	})
+	refuse("body-scrub", errOperatorFinishCard, "bearer credential shape", func() func() {
+		saved := p.report.Writes.Written
+		p.report.Writes.Written = append(slices.Clone(saved), daemon.ReportWrite{Path: "bearer fixture", Op: "write", Count: 1})
+		return func() { p.report.Writes.Written = saved }
+	})
+	// busy-store, replaced-runner and heartbeat-unreadable refuse after the freeze (2 draws each)
+	// and entropy-challenge after one draw; none of those draws was ever stored.
+	if draws != 7 {
+		t.Fatalf("refusals drew randomness %d times, want 7", draws)
+	}
+
+	// V3 cap: the link lands and the put is refused, so the action awaits with its frozen card
+	// and no row; the next turn re-puts that card once the table has room (the runner died
+	// before the V3 row insert).
+	// Issue after the preparation proof expired: the commit is durable, so the signed deadline
+	// proves what was approved, and the card carries its own key's expiry (design §4.3 step 4).
+	now := f.now
+	f.now = row.ExpiresAt
+	t.Cleanup(func() { f.now = now })
+	cas := operatorPreparationCAS(row)
+	var fill []string
+	for i := 0; i < store.MaxPendingVerbRequests; i++ {
+		id := fmt.Sprintf("vr-%016x", 0xf000+i)
+		sum := sha256.Sum256([]byte(id))
+		p.exec(t, "INSERT INTO verb_requests (request_id, request, digest, challenge, episode_id, created_at, expires_at) VALUES (?,?,?,?,?,?,?)",
+			id, []byte(id), hex.EncodeToString(sum[:]), strings.Repeat("0", 64), fmt.Sprintf("fill-%02d", i), f.now, f.now+600)
+		fill = append(fill, id)
+	}
+	before := p.state(t)
+	if err := p.run(); !errors.Is(err, errOperatorFinishCard) || !errors.Is(err, store.ErrTooManyPendingVerbRequests) {
+		t.Fatalf("V3 cap: %v", err)
+	}
+	awaiting, err := f.db.OperatorAction(ctx, row.ID, f.now)
+	cas.Generation++
+	frozen, cardErr := f.db.OperatorFinishCard(ctx, cas)
+	if err != nil || cardErr != nil || awaiting.State != "awaiting-pr-confirmation" || awaiting.V3ID != frozen.Request ||
+		awaiting.Generation != row.Generation+1 || awaiting.Owner != row.Owner || frozen.SHA != j.Commit.SHA || draws != 9 {
+		t.Fatalf("V3 cap lost the awaiting record: %+v %+v %v %v draws=%d", awaiting, frozen, err, cardErr, draws)
+	}
+	if _, ok, err := f.db.VerbRequest(ctx, frozen.Request); ok || err != nil {
+		t.Fatalf("V3 cap stored the card: %v %v", ok, err)
+	}
+	if after := p.state(t); !slices.Equal(after[1:], before[1:]) {
+		t.Fatal("V3 cap changed the commit, refs or remote")
+	}
+	for _, id := range fill {
+		p.exec(t, "DELETE FROM verb_requests WHERE request_id=?", id)
+	}
+	if err := p.run(); err != nil {
+		t.Fatalf("restart did not re-put the frozen card: %v", err)
+	}
+	v3, ok, err := f.db.VerbRequest(ctx, frozen.Request)
+	if err != nil || !ok || !slices.Equal(v3.Request, frozen.Bytes) || v3.Digest != frozen.Digest || v3.Challenge != frozen.Challenge ||
+		v3.CreatedAt != frozen.CreatedAt || v3.ExpiresAt != frozen.ExpiresAt || v3.EpisodeID != row.Episode || draws != 9 {
+		t.Fatalf("re-put is not the frozen card: %+v %v %v draws=%d", v3, ok, err, draws)
+	}
+
+	// The card is the canonical V3 request of the actual commit and body (§1.5 premises 1-4).
+	t.Run("card/issued", func(t *testing.T) {
+		r, err := approval.DecodeVerb(frozen.Bytes)
+		if err != nil || r.Validate() != nil || frozen.CreatedAt != row.ExpiresAt || frozen.ExpiresAt != frozen.CreatedAt+600 {
+			t.Fatalf("frozen bytes or lifetime: %v %+v", err, frozen)
+		}
+		subject := presetGit(t, f.f.r.f, "-C", f.path(), "log", "-1", "--format=%s", j.Commit.SHA)
+		if r.Title != subject || r.Committer == "" || len(r.Protected) != 0 {
+			t.Fatalf("card title %q, commit subject %q", r.Title, subject)
+		}
+		scope, err := broker.ParseFinishApprovalScope(r.Scope)
+		action, actionErr := approval.DecodeOperatorAction(awaiting.Action)
+		if err != nil || actionErr != nil || scope.SHA != j.Commit.SHA || scope.Head != p.start.Branch || scope.Base != p.start.Base.Branch ||
+			scope.Remote != p.start.Remote.URL || !scope.CreateLabel || scope.Draft == action.Options.Ready || scope.ExpiresAt != frozen.CreatedAt+900 ||
+			scope.BodySHA256 != finishSHA([]byte(r.Body)) || scope.TitleSHA256 != finishSHA([]byte(r.Title)) ||
+			!slices.Equal(r.Argv, operatorFinishVerbArgv(row.Episode, action.Options)) || r.Episode != row.Episode {
+			t.Fatalf("card scope or argv: %+v %+v %v %v", scope, r.Argv, err, actionErr)
+		}
+		checks, _ := operatorFinishBodyChecks(j.Checks, p.start.Checks)
+		body, err := renderReportMarkdown(*p.report, f.c.World, reportAdditions{Checks: checks, Commit: j.Commit.SHA, Finish: true})
+		if err != nil || r.Body != body || !strings.Contains(r.Prompt, "label: ailang-world (will be created)") {
+			t.Fatalf("card body is not the terminal's render of the journal: %v", err)
+		}
+		line := "local commit " + j.Commit.SHA + " retained; PR confirmation " + frozen.Request + " awaits a key at /surface/confirm/" + frozen.Request
+		if got := reason(); got != "L"+line[1:] {
+			t.Fatalf("action status: %q", got)
+		}
+		// QUICKSTART's printed finish-status line, run exactly as printed (rule 3k).
+		docs := readStartFixtureFile(t, "../../docs/QUICKSTART.md")
+		_, example, found := strings.Cut(string(docs), "<!-- operator-finish-card-fixture -->\n```text\n")
+		example, _, closed := strings.Cut(example, "\n```")
+		printed := strings.NewReplacer("COMMIT-SHA", j.Commit.SHA, "REQUEST-ID", frozen.Request).Replace(example)
+		var out, errOut syncBuffer
+		if rc := runServiceRunner([]string{"finish-status", row.ID}, &out, &errOut, f.env); !found || !closed || printed != line ||
+			rc != exitOK || !strings.Contains(out.String(), "\n"+line+"\n") || errOut.String() != "" {
+			t.Fatalf("finish-status lost the issued card: rc=%d %q %q (QUICKSTART %q)", rc, &out, &errOut, example)
+		}
+	})
+	refuse("replay", store.ErrOperatorMissing, "", nothing)
+	refuse("receipt-forged", store.ErrOperatorConflict, "", func() func() {
+		p.exec(t, "DELETE FROM verb_requests WHERE request_id=?", frozen.Request)
+		other := frozen
+		other.Request = "vr-00000000000000ff"
+		forged, _ := json.Marshal(other)
+		receipt, _ := json.Marshal(frozen)
+		p.exec(t, "UPDATE operator_action_steps SET receipt=? WHERE kind='v3-card'", forged)
+		return func() {
+			p.exec(t, "UPDATE operator_action_steps SET receipt=? WHERE kind='v3-card'", receipt)
+			p.exec(t, "INSERT INTO verb_requests (request_id, request, digest, challenge, episode_id, created_at, expires_at) VALUES (?,?,?,?,?,?,?)",
+				v3.RequestID, v3.Request, v3.Digest, v3.Challenge, v3.EpisodeID, v3.CreatedAt, v3.ExpiresAt)
+		}
+	})
+	refuse("restart-expired", store.ErrOperatorMissing, "", func() func() {
+		p.exec(t, "DELETE FROM verb_requests WHERE request_id=?", frozen.Request)
+		at := f.now
+		f.now = frozen.ExpiresAt
+		return func() {
+			f.now = at
+			p.exec(t, "INSERT INTO verb_requests (request_id, request, digest, challenge, episode_id, created_at, expires_at) VALUES (?,?,?,?,?,?,?)",
+				v3.RequestID, v3.Request, v3.Digest, v3.Challenge, v3.EpisodeID, v3.CreatedAt, v3.ExpiresAt)
+		}
+	})
+	t.Run("card/restart-absent-row", func(t *testing.T) {
+		p.exec(t, "DELETE FROM verb_requests WHERE request_id=?", frozen.Request)
+		if err := p.run(); err != nil {
+			t.Fatalf("absent row: %v", err)
+		}
+		again, ok, err := f.db.VerbRequest(ctx, frozen.Request)
+		if err != nil || !ok || !slices.Equal(again.Request, v3.Request) || again.Challenge != v3.Challenge || again.ExpiresAt != v3.ExpiresAt || draws != 9 {
+			t.Fatalf("absent row was not re-put from the frozen card: %+v %v %v", again, ok, err)
+		}
+	})
+}
--- a/cmd/ailang-worldd/operator_finish_route_test.go
+++ b/cmd/ailang-worldd/operator_finish_route_test.go
@@ -346,9 +346,6 @@
 	if err != nil || headErr != nil || j.Commit.SHA != strings.TrimSpace(head) || j.Commit.State != store.OperatorLocalCommitDone ||
 		row.V3ID != "" || checks != 1 || outcomes != 1 || len(j.Checks) != 1 || j.Checks[0].Result != "passed" {
 		t.Fatalf("local hand-off: %+v %v head %v, checks %d, outcomes %d", j, err, headErr, checks, outcomes)
-	}
-	if err := run(); !errors.Is(err, store.ErrOperatorMissing) || checks != 1 || outcomes != 1 {
-		t.Fatalf("durable local hand-off replayed: %v", err)
 	}
 	request("GET", status.StatusHref, nil, &status)
 	if row.Owner != f.h.Owner.Nonce || row.Generation == 0 || status.LocalCommit != j.Commit.SHA || len(status.Checks) != 1 ||
@@ -408,7 +405,16 @@
 			!strings.Contains(out.String(), want+"\n") || errOut.String() != "" {
 			t.Fatalf("CLI mirror lost journal remedy: rc=%d stdout=%q stderr=%q", rc, &out, &errOut)
 		}
+	})
+	// S10b: the next turn issues the linked V3 card and never replays a check or the commit.
+	probe.card(t, row, j, func() string {
+		status.Reason = ""
+		request("GET", status.StatusHref, nil, &status)
+		return status.Reason
 	})
+	if checks != 1 || outcomes != 1 {
+		t.Fatalf("durable local hand-off replayed: checks %d, outcomes %d", checks, outcomes)
+	}
 }
 
 type finishRechecks struct {
--- a/cmd/ailang-worldd/operator_finish_runner.go
+++ b/cmd/ailang-worldd/operator_finish_runner.go
@@ -184,6 +184,9 @@
 	}
 	defer ro.Close()
 	row, err := ro.NextOperatorFinish(ctx, src.clock())
+	if errors.Is(err, store.ErrOperatorMissing) {
+		return e.issueFinishCard(ctx, c, h, src, ro)
+	}
 	if err != nil {
 		return err
 	}
@@ -380,7 +383,9 @@
 	if j.OpenCheck || j.CommitPhase == "reserved" {
 		fmt.Fprintln(out, errOperatorFinishUncertain)
 	}
-	if j.Commit.State == store.OperatorLocalCommitDone {
+	if j.Commit.State == store.OperatorLocalCommitDone && row.State == "awaiting-pr-confirmation" {
+		fmt.Fprintln(out, "local commit", j.Commit.SHA, "retained; PR confirmation", row.V3ID, "awaits a key at /surface/confirm/"+row.V3ID)
+	} else if j.Commit.State == store.OperatorLocalCommitDone {
 		fmt.Fprintln(out, "local commit", j.Commit.SHA, "retained; PR confirmation has not been issued")
 	} else if j.Commit.State == "commit-failed" {
 		fmt.Fprintln(out, errOperatorCommitFailed)
--- a/docs/QUICKSTART.md
+++ b/docs/QUICKSTART.md
@@ -2206,6 +2206,21 @@
 GitHub login or Git credential helper in the attended runner setup. The start
 flow remains available.
 
+On its next turn the runner issues the pull-request confirmation card for that
+commit: one V3 request linked to the action, frozen before it is stored, valid
+for ten minutes. The action card and `finish-status` then name it:
+
+<!-- operator-finish-card-fixture -->
+```text
+local commit COMMIT-SHA retained; PR confirmation REQUEST-ID awaits a key at /surface/confirm/REQUEST-ID
+```
+
+The runner does not yet read a confirmation back, push or open the pull
+request; that comes in a later sprint, so the commit is kept either way. If the
+runner restarts before the request is stored, it stores the same frozen request
+again while it is still valid and nothing else holds the episode's turn; it
+never draws a new id or challenge.
+
 ## 22. Check and install an app (row 274 M1)
 
 An app is an extension package with an `app.json` manifest (schema `world/app/v1`). It holds a
--- a/host/daemon/surface_operator_read.go
+++ b/host/daemon/surface_operator_read.go
@@ -138,6 +138,9 @@
 		case j.Commit.State == store.OperatorLocalCommitDone:
 			status.LocalCommit = j.Commit.SHA
 			status.Reason = "Local commit " + j.Commit.SHA + " retained; PR confirmation has not been issued"
+			if row.State == "awaiting-pr-confirmation" {
+				status.Reason = "Local commit " + j.Commit.SHA + " retained; PR confirmation " + row.V3ID + " awaits a key at /surface/confirm/" + row.V3ID
+			}
 		case j.OpenCheck || j.CommitPhase == "reserved":
 			status.Reason = "Finish outcome uncertain; inspect durable receipts"
 		case j.Commit.State == "commit-failed":
````

### M3 — round 2: cross-process restart recovery and the linked-card put guard (against `1a314398`)

````diff M3
--- a/cmd/ailang-worldd/operator_finish_card.go
+++ b/cmd/ailang-worldd/operator_finish_card.go
@@ -57,12 +57,15 @@
 	return out, nil
 }
 
-// issueFinishCard is consumeFinish's turn when no finish needs local work: the owner's committed
-// action gets its frozen V3 card, or its awaiting card gets the V3 row a restart lost. It returns
-// store.ErrOperatorMissing when neither exists, as NextOperatorFinish does.
+// issueFinishCard is consumeFinish's turn when no finish needs local work: a committed action gets
+// its frozen V3 card, or an awaiting card gets the V3 row a restart lost. It returns
+// store.ErrOperatorMissing when neither exists, as NextOperatorFinish does. The action may belong
+// to a previous runner process: every write first proves this runner's heartbeat is the live one
+// (one kernel runner lock, operator_runner.go), and the effect keeps the action's recorded owner,
+// as consumeFinish's observation and start recovery do, so a live runner's action is never taken.
 func (e serviceEnv) issueFinishCard(ctx context.Context, c runnerConfig, h store.OperatorHeartbeat, src operatorStartSource,
 	ro *store.Credentials) error {
-	row, err := ro.NextOperatorFinishCard(ctx, h.Owner.Nonce, src.clock())
+	row, err := ro.NextOperatorFinishCard(ctx, src.clock())
 	if err != nil {
 		return err
 	}
@@ -76,7 +79,7 @@
 		if err != nil {
 			return err
 		}
-		return putFinishCard(e, c, card, row.Episode, src.clock())
+		return putFinishCard(e, c, h, card, row.Episode, src.clock())
 	}
 	auth, err := planOperatorFinishAuth(c, m.Remote.URL)
 	if err != nil {
@@ -106,18 +109,26 @@
 	err = runnerWrite(c.Credentials, func(db *store.Credentials) error {
 		write, cancel := e.operatorContext(time.Second)
 		defer cancel()
-		live, err := db.OperatorHeartbeat(write)
-		if err != nil || live.Owner != h.Owner {
-			return store.ErrOperatorRunner
+		if err := liveRunner(write, db, h); err != nil {
+			return err
 		}
 		return db.LinkOperatorFinishCard(write, cas, row.Owner, card, src.clock())
 	})
 	if err != nil {
 		return errors.Join(errOperatorFinishCard, err)
 	}
-	return putFinishCard(e, c, card, row.Episode, src.clock())
+	return putFinishCard(e, c, h, card, row.Episode, src.clock())
 }
 
+// liveRunner refuses unless this runner's heartbeat is the live one in the store it writes.
+func liveRunner(ctx context.Context, db *store.Credentials, h store.OperatorHeartbeat) error {
+	live, err := db.OperatorHeartbeat(ctx)
+	if err != nil || live.Owner != h.Owner {
+		return store.ErrOperatorRunner
+	}
+	return nil
+}
+
 // freezeFinishCard builds the canonical V3 request from the actual commit and body (§1.5
 // premises 1, 2 and 4) and draws its id and challenge. Nothing is written.
 func (e serviceEnv) freezeFinishCard(ctx context.Context, c runnerConfig, ro *store.Credentials, row store.OperatorActionRow,
@@ -168,11 +179,15 @@
 }
 
 // putFinishCard is the runner's one V3 put: the row is the frozen card's own bytes, id,
-// challenge and expiry, both on issuance and when a restart finds the row absent.
-func putFinishCard(e serviceEnv, c runnerConfig, card store.OperatorFinishCard, episode string, now int64) error {
+// challenge and expiry, both on issuance and when a restart finds the row absent. The store
+// refuses it while the action no longer awaits the card or another live request is pending.
+func putFinishCard(e serviceEnv, c runnerConfig, h store.OperatorHeartbeat, card store.OperatorFinishCard, episode string, now int64) error {
 	err := runnerWrite(c.Credentials, func(db *store.Credentials) error {
 		write, cancel := e.operatorContext(time.Second)
 		defer cancel()
+		if err := liveRunner(write, db, h); err != nil {
+			return err
+		}
 		return db.PutVerbRequest(write, card.Row(episode), now)
 	})
 	if err != nil {
--- a/cmd/ailang-worldd/operator_finish_issue_test.go
+++ b/cmd/ailang-worldd/operator_finish_issue_test.go
@@ -56,6 +56,14 @@
 		}
 		return nil
 	}
+	// judge-453 B1: the local commit was the previous runner process's. Each restart below is a new
+	// process: a new nonce in the live heartbeat. The action keeps its recorded (claim) owner.
+	claimOwner := row.Owner
+	restart := func(nonce string) {
+		p.exec(t, "UPDATE operator_runner_state SET owner=?", nonce)
+		f.h.Owner.Nonce = nonce
+	}
+	restart("restarted-runner-1")
 	refuse := func(name string, want error, text string, setup func() func()) {
 		t.Helper()
 		t.Run("card/"+name, func(t *testing.T) {
@@ -140,6 +148,11 @@
 		p.exec(t, "UPDATE operator_actions SET approved_by='ssh:forged' WHERE id=?", row.ID)
 		return func() { p.exec(t, "UPDATE operator_actions SET approved_by=? WHERE id=?", row.ApprovedBy, row.ID) }
 	})
+	// Never take a live runner's action: here the claim's own process holds the live heartbeat.
+	refuse("live-claim-owner", store.ErrOperatorRunner, "", func() func() {
+		p.exec(t, "UPDATE operator_runner_state SET owner=?", claimOwner)
+		return func() { p.exec(t, "UPDATE operator_runner_state SET owner=?", f.h.Owner.Nonce) }
+	})
 	refuse("replaced-runner", store.ErrOperatorRunner, "", func() func() {
 		p.exec(t, "UPDATE operator_runner_state SET owner='replaced'")
 		return func() { p.exec(t, "UPDATE operator_runner_state SET owner=?", f.h.Owner.Nonce) }
@@ -201,27 +214,47 @@
 		p.report.Writes.Written = append(slices.Clone(saved), daemon.ReportWrite{Path: "bearer fixture", Op: "write", Count: 1})
 		return func() { p.report.Writes.Written = saved }
 	})
-	// busy-store, replaced-runner and heartbeat-unreadable refuse after the freeze (2 draws each)
-	// and entropy-challenge after one draw; none of those draws was ever stored.
-	if draws != 7 {
-		t.Fatalf("refusals drew randomness %d times, want 7", draws)
+	// busy-store, live-claim-owner, replaced-runner and heartbeat-unreadable refuse after the
+	// freeze (2 draws each) and entropy-challenge after one draw; none was ever stored.
+	if draws != 9 {
+		t.Fatalf("refusals drew randomness %d times, want 9", draws)
 	}
 
-	// V3 cap: the link lands and the put is refused, so the action awaits with its frozen card
-	// and no row; the next turn re-puts that card once the table has room (the runner died
-	// before the V3 row insert).
 	// Issue after the preparation proof expired: the commit is durable, so the signed deadline
 	// proves what was approved, and the card carries its own key's expiry (design §4.3 step 4).
 	now := f.now
 	f.now = row.ExpiresAt
 	t.Cleanup(func() { f.now = now })
 	cas := operatorPreparationCAS(row)
+
+	// judge-453 N1: another live request for the episode is pending. The link lands and the put is
+	// refused in its own transaction, so the competitor is not superseded; the action awaits with
+	// its frozen card and no row.
+	const competitor = "vr-000000000000c0de"
+	insertV3 := func(id, ep string, created, expires int64) {
+		sum := sha256.Sum256([]byte(id))
+		p.exec(t, "INSERT INTO verb_requests (request_id, request, digest, challenge, episode_id, created_at, expires_at) VALUES (?,?,?,?,?,?,?)",
+			id, []byte(id), hex.EncodeToString(sum[:]), strings.Repeat("0", 64), ep, created, expires)
+	}
+	outcome := func(id string) string {
+		var got string
+		if err := f.worktreeStartRig.db.QueryRowContext(ctx, "SELECT coalesce(outcome,'pending') FROM verb_requests WHERE request_id=?", id).Scan(&got); err != nil {
+			t.Fatal(err)
+		}
+		return got
+	}
+	insertV3(competitor, row.Episode, f.now, f.now+600)
+	if err := p.run(); !errors.Is(err, errOperatorFinishCard) || !errors.Is(err, store.ErrVerbRequestCompetitor) || outcome(competitor) != "pending" || draws != 11 {
+		t.Fatalf("first issuance beside a pending request: %v, competitor %s, draws %d", err, outcome(competitor), draws)
+	}
+	p.exec(t, "DELETE FROM verb_requests WHERE request_id=?", competitor)
+
+	// V3 cap: the next turn's re-put is refused, so the action still awaits with its frozen card
+	// and no row; the turn after re-puts that card once the table has room.
 	var fill []string
 	for i := 0; i < store.MaxPendingVerbRequests; i++ {
 		id := fmt.Sprintf("vr-%016x", 0xf000+i)
-		sum := sha256.Sum256([]byte(id))
-		p.exec(t, "INSERT INTO verb_requests (request_id, request, digest, challenge, episode_id, created_at, expires_at) VALUES (?,?,?,?,?,?,?)",
-			id, []byte(id), hex.EncodeToString(sum[:]), strings.Repeat("0", 64), fmt.Sprintf("fill-%02d", i), f.now, f.now+600)
+		insertV3(id, fmt.Sprintf("fill-%02d", i), f.now, f.now+600)
 		fill = append(fill, id)
 	}
 	before := p.state(t)
@@ -232,7 +265,7 @@
 	cas.Generation++
 	frozen, cardErr := f.db.OperatorFinishCard(ctx, cas)
 	if err != nil || cardErr != nil || awaiting.State != "awaiting-pr-confirmation" || awaiting.V3ID != frozen.Request ||
-		awaiting.Generation != row.Generation+1 || awaiting.Owner != row.Owner || frozen.SHA != j.Commit.SHA || draws != 9 {
+		awaiting.Generation != row.Generation+1 || awaiting.Owner != row.Owner || frozen.SHA != j.Commit.SHA || draws != 11 {
 		t.Fatalf("V3 cap lost the awaiting record: %+v %+v %v %v draws=%d", awaiting, frozen, err, cardErr, draws)
 	}
 	if _, ok, err := f.db.VerbRequest(ctx, frozen.Request); ok || err != nil {
@@ -249,7 +282,7 @@
 	}
 	v3, ok, err := f.db.VerbRequest(ctx, frozen.Request)
 	if err != nil || !ok || !slices.Equal(v3.Request, frozen.Bytes) || v3.Digest != frozen.Digest || v3.Challenge != frozen.Challenge ||
-		v3.CreatedAt != frozen.CreatedAt || v3.ExpiresAt != frozen.ExpiresAt || v3.EpisodeID != row.Episode || draws != 9 {
+		v3.CreatedAt != frozen.CreatedAt || v3.ExpiresAt != frozen.ExpiresAt || v3.EpisodeID != row.Episode || draws != 11 {
 		t.Fatalf("re-put is not the frozen card: %+v %v %v draws=%d", v3, ok, err, draws)
 	}
 
@@ -276,7 +309,7 @@
 		if err != nil || r.Body != body || !strings.Contains(r.Prompt, "label: ailang-world (will be created)") {
 			t.Fatalf("card body is not the terminal's render of the journal: %v", err)
 		}
-		line := "local commit " + j.Commit.SHA + " retained; PR confirmation " + frozen.Request + " awaits a key at /surface/confirm/" + frozen.Request
+		line := "local commit " + j.Commit.SHA + " retained; PR confirmation " + frozen.Request + " issued at /surface/confirm/" + frozen.Request + "; the runner does not read it back yet"
 		if got := reason(); got != "L"+line[1:] {
 			t.Fatalf("action status: %q", got)
 		}
@@ -292,6 +325,32 @@
 		}
 	})
 	refuse("replay", store.ErrOperatorMissing, "", nothing)
+	// judge-453 B1 window 2 and the put's own clock: a new process re-puts the absent row from the
+	// frozen card at its current time, so a competitor that has since expired is superseded.
+	t.Run("card/restart-expired-competitor", func(t *testing.T) {
+		at := f.now
+		f.now = frozen.CreatedAt + 60
+		defer func() { f.now = at }()
+		p.exec(t, "DELETE FROM verb_requests WHERE request_id=?", frozen.Request)
+		insertV3("vr-000000000000c0df", row.Episode, frozen.CreatedAt-10, frozen.CreatedAt+30)
+		restart("restarted-runner-2")
+		if err := p.run(); err != nil {
+			t.Fatalf("a new runner did not re-put the frozen card: %v", err)
+		}
+		again, ok, err := f.db.VerbRequest(ctx, frozen.Request)
+		if err != nil || !ok || !slices.Equal(again.Request, v3.Request) || again.Challenge != v3.Challenge || outcome("vr-000000000000c0df") != "superseded" {
+			t.Fatalf("re-put after restart: %+v %v %v, expired competitor %s", again, ok, err, outcome("vr-000000000000c0df"))
+		}
+	})
+	refuse("live-owner-not-stolen", store.ErrOperatorRunner, "", func() func() {
+		p.exec(t, "DELETE FROM verb_requests WHERE request_id=?", frozen.Request)
+		p.exec(t, "UPDATE operator_runner_state SET owner=?", claimOwner)
+		return func() {
+			p.exec(t, "UPDATE operator_runner_state SET owner=?", f.h.Owner.Nonce)
+			insertRow := "INSERT INTO verb_requests (request_id, request, digest, challenge, episode_id, created_at, expires_at) VALUES (?,?,?,?,?,?,?)"
+			p.exec(t, insertRow, v3.RequestID, v3.Request, v3.Digest, v3.Challenge, v3.EpisodeID, v3.CreatedAt, v3.ExpiresAt)
+		}
+	})
 	refuse("receipt-forged", store.ErrOperatorConflict, "", func() func() {
 		p.exec(t, "DELETE FROM verb_requests WHERE request_id=?", frozen.Request)
 		other := frozen
@@ -317,11 +376,12 @@
 	})
 	t.Run("card/restart-absent-row", func(t *testing.T) {
 		p.exec(t, "DELETE FROM verb_requests WHERE request_id=?", frozen.Request)
+		restart("restarted-runner-3")
 		if err := p.run(); err != nil {
 			t.Fatalf("absent row: %v", err)
 		}
 		again, ok, err := f.db.VerbRequest(ctx, frozen.Request)
-		if err != nil || !ok || !slices.Equal(again.Request, v3.Request) || again.Challenge != v3.Challenge || again.ExpiresAt != v3.ExpiresAt || draws != 9 {
+		if err != nil || !ok || !slices.Equal(again.Request, v3.Request) || again.Challenge != v3.Challenge || again.ExpiresAt != v3.ExpiresAt || draws != 11 {
 			t.Fatalf("absent row was not re-put from the frozen card: %+v %v %v", again, ok, err)
 		}
 	})
--- a/cmd/ailang-worldd/operator_finish_runner.go
+++ b/cmd/ailang-worldd/operator_finish_runner.go
@@ -384,7 +384,7 @@
 		fmt.Fprintln(out, errOperatorFinishUncertain)
 	}
 	if j.Commit.State == store.OperatorLocalCommitDone && row.State == "awaiting-pr-confirmation" {
-		fmt.Fprintln(out, "local commit", j.Commit.SHA, "retained; PR confirmation", row.V3ID, "awaits a key at /surface/confirm/"+row.V3ID)
+		fmt.Fprintln(out, "local commit", j.Commit.SHA, "retained; PR confirmation", row.V3ID, "issued at /surface/confirm/"+row.V3ID+"; the runner does not read it back yet")
 	} else if j.Commit.State == store.OperatorLocalCommitDone {
 		fmt.Fprintln(out, "local commit", j.Commit.SHA, "retained; PR confirmation has not been issued")
 	} else if j.Commit.State == "commit-failed" {
--- a/docs/QUICKSTART.md
+++ b/docs/QUICKSTART.md
@@ -2212,14 +2212,16 @@
 
 <!-- operator-finish-card-fixture -->
 ```text
-local commit COMMIT-SHA retained; PR confirmation REQUEST-ID awaits a key at /surface/confirm/REQUEST-ID
+local commit COMMIT-SHA retained; PR confirmation REQUEST-ID issued at /surface/confirm/REQUEST-ID; the runner does not read it back yet
 ```
 
 The runner does not yet read a confirmation back, push or open the pull
-request; that comes in a later sprint, so the commit is kept either way. If the
-runner restarts before the request is stored, it stores the same frozen request
-again while it is still valid and nothing else holds the episode's turn; it
-never draws a new id or challenge.
+request; that comes in a later sprint, so the commit is kept either way and the
+line above stays the same after a key confirms the card. If the runner process
+restarts after the commit or before the request is stored, the new runner
+issues the card, or stores the same frozen request again while it is still
+valid; it never draws a new id or challenge. While another request for the
+episode is pending, the runner waits rather than replace it.
 
 ## 22. Check and install an app (row 274 M1)
 
--- a/host/daemon/surface_operator_read.go
+++ b/host/daemon/surface_operator_read.go
@@ -139,7 +139,7 @@
 			status.LocalCommit = j.Commit.SHA
 			status.Reason = "Local commit " + j.Commit.SHA + " retained; PR confirmation has not been issued"
 			if row.State == "awaiting-pr-confirmation" {
-				status.Reason = "Local commit " + j.Commit.SHA + " retained; PR confirmation " + row.V3ID + " awaits a key at /surface/confirm/" + row.V3ID
+				status.Reason = "Local commit " + j.Commit.SHA + " retained; PR confirmation " + row.V3ID + " issued at /surface/confirm/" + row.V3ID + "; the runner does not read it back yet"
 			}
 		case j.OpenCheck || j.CommitPhase == "reserved":
 			status.Reason = "Finish outcome uncertain; inspect durable receipts"
--- a/host/store/operator_finish_card.go
+++ b/host/store/operator_finish_card.go
@@ -138,16 +138,19 @@
 }
 
 // NextOperatorFinishCard is the runner's bounded selector for the V3 hand-off
-// (S10 plan §1.5 premise 3), which NextOperatorFinish never revisits: owner's
-// finish action with an observed local commit and no frozen card yet, or its
-// awaiting action whose fresh frozen card has no V3 row and no pending
-// competitor for the episode (design §3.3: a re-put would supersede it).
-func (c *Credentials) NextOperatorFinishCard(ctx context.Context, owner string, now int64) (OperatorActionRow, error) {
+// (S10 plan §1.5 premise 3), which NextOperatorFinish never revisits: an owned
+// finish action with an observed local commit and no frozen card yet, or an
+// awaiting action whose fresh frozen card has no V3 row and no live pending
+// competitor for the episode (design §3.3). It selects by the action's own
+// recorded owner, as NextOperatorFinish does: the caller acts on it only while
+// its own heartbeat is the live one (one kernel runner lock), so a previous
+// runner process's action is recovered and a live runner's is never taken.
+func (c *Credentials) NextOperatorFinishCard(ctx context.Context, now int64) (OperatorActionRow, error) {
 	if err := c.operatorAccess(ctx); err != nil {
 		return OperatorActionRow{}, err
 	}
 	return scanOperatorAction(c.db.QueryRowContext(ctx, `SELECT `+operatorColumns+` FROM operator_actions
-		WHERE kind='finish' AND owner=? AND (state IN ('claimed','running')
+		WHERE kind='finish' AND (state IN ('claimed','running')
 		AND EXISTS (SELECT 1 FROM operator_action_steps s WHERE s.action_id=operator_actions.id AND s.kind='commit'
 			AND json_extract(s.receipt,'$.state')='local-commit-done')
 		AND NOT EXISTS (SELECT 1 FROM operator_action_steps s WHERE s.action_id=operator_actions.id AND s.kind='v3-card')
@@ -155,6 +158,32 @@
 		AND EXISTS (SELECT 1 FROM operator_action_steps s WHERE s.action_id=operator_actions.id AND s.kind='v3-card'
 			AND s.identity=operator_actions.v3_id AND s.owner=operator_actions.owner AND json_extract(s.receipt,'$.expiresAt')>?)
 		AND NOT EXISTS (SELECT 1 FROM verb_requests v WHERE v.request_id=operator_actions.v3_id
-			OR v.episode_id=operator_actions.episode_id AND v.consumed_at IS NULL))
-		ORDER BY created_at,id LIMIT 1`, owner, now))
+			OR v.episode_id=operator_actions.episode_id AND v.consumed_at IS NULL AND v.expires_at>?))
+		ORDER BY created_at,id LIMIT 1`, now, now))
 }
+
+// ErrVerbRequestCompetitor refuses a runner's linked card while another live
+// request for the episode is pending: S3 would supersede it (design §3.3).
+var ErrVerbRequestCompetitor = errors.New("store: another verb request for the episode is pending; a linked card does not supersede it")
+
+// linkedCardPut is PutVerbRequest's guard for a card a finish runner froze, in
+// the put's own transaction: the linked action must still await it under the
+// owner that froze it, and no other live request for the episode may be
+// pending, so the runner's put never supersedes a competitor (design §3.3).
+// A standalone request has no v3-card step and passes unchanged.
+func linkedCardPut(ctx context.Context, tx *sql.Tx, row VerbRequestRow, now int64) error {
+	var linked, competing int
+	err := tx.QueryRowContext(ctx, `SELECT (SELECT count(*) FROM operator_action_steps WHERE kind='v3-card' AND identity=?),
+		(SELECT count(*) FROM verb_requests WHERE episode_id=? AND consumed_at IS NULL AND expires_at>?)`,
+		row.RequestID, row.EpisodeID, now).Scan(&linked, &competing)
+	if err != nil || linked == 0 {
+		return err
+	}
+	if err := operatorCardLive(ctx, tx, row.RequestID); err != nil {
+		return err
+	}
+	if competing != 0 {
+		return ErrVerbRequestCompetitor
+	}
+	return nil
+}
--- a/host/store/operator_finish_card_test.go
+++ b/host/store/operator_finish_card_test.go
@@ -245,8 +245,9 @@
 }
 
 // S10 plan §1.5 premise 3: NextOperatorFinish never revisits a committed action, so the V3
-// hand-off has its own bounded selector. It returns only the owner's action that still needs a
-// card, or whose fresh frozen card has no V3 row; every other row is ErrOperatorMissing.
+// hand-off has its own bounded selector. It returns an action that still needs a card, or whose
+// fresh frozen card has no V3 row, whatever runner process owns it (judge-453 B1: the caller
+// proves its own heartbeat is live before any write); every other row is ErrOperatorMissing.
 func TestNextOperatorFinishCard(t *testing.T) {
 	ctx := testCtx(t)
 	for _, tc := range []struct {
@@ -257,7 +258,8 @@
 		selected    bool
 	}{
 		{"committed", "runner", false, false, ``, nil, true},
-		{"other-owner", "other", false, false, ``, nil, false},
+		{"previous-owner", "previous", false, false, `UPDATE operator_actions SET owner = 'previous'`, nil, true},
+		{"older-first", "runner", false, false, ``, nil, true},
 		{"commit-reserved", "runner", false, false, `UPDATE operator_action_steps SET phase = 'reserved', receipt = NULL WHERE kind = 'commit'`, nil, false},
 		{"commit-failed", "runner", false, false, `UPDATE operator_action_steps SET receipt = '{"state":"commit-failed"}' WHERE kind = 'commit'`, nil, false},
 		{"uncertain", "runner", false, false, `UPDATE operator_actions SET state = 'uncertain'`, nil, false},
@@ -266,14 +268,19 @@
 		{"awaiting-row-absent", "runner", true, false, ``, nil, true},
 		{"awaiting-row-present", "runner", true, true, ``, nil, false},
 		{"awaiting-expired", "runner", true, false, ``, func(card OperatorFinishCard) int64 { return card.ExpiresAt }, false},
+		{"awaiting-last-second", "runner", true, false, ``, func(card OperatorFinishCard) int64 { return card.ExpiresAt - 1 }, true},
 		{"awaiting-other-owner", "other", true, false, `UPDATE operator_actions SET owner = 'other'`, nil, false},
 		{"awaiting-relinked", "runner", true, false, `UPDATE operator_actions SET v3_id = 'vr-00000000000000ff'`, nil, false},
 		{"awaiting-row-consumed", "runner", true, true, `UPDATE verb_requests SET consumed_at = 1600, outcome = 'superseded'`, nil, false},
 		{"awaiting-competitor", "runner", true, false, ``, nil, false},
 		{"awaiting-consumed-competitor", "runner", true, false, `UPDATE verb_requests SET consumed_at = 1600, outcome = 'superseded'`, nil, true},
+		{"awaiting-expired-competitor", "runner", true, false, `UPDATE verb_requests SET created_at = 1500, expires_at = 1590`, nil, true},
 	} {
 		t.Run(tc.name, func(t *testing.T) {
 			c, cas, card := cardFixture(t)
+			if tc.name == "older-first" {
+				cas = olderCommittedFinish(t, c)
+			}
 			if _, err := c.NextOperatorFinish(ctx, card.CreatedAt); !errors.Is(err, ErrOperatorMissing) {
 				t.Fatalf("NextOperatorFinish revisited a committed action: %v", err)
 			}
@@ -296,7 +303,7 @@
 				now = tc.at(card)
 			}
 			before := cardState(t, c)
-			row, err := c.NextOperatorFinishCard(ctx, tc.owner, now)
+			row, err := c.NextOperatorFinishCard(ctx, now)
 			if cardState(t, c) != before {
 				t.Fatal("the selector wrote")
 			}
@@ -304,5 +311,103 @@
 				t.Fatalf("selector: %+v %v, selected=%v", row, err, tc.selected)
 			}
 		})
+	}
+}
+
+// olderCommittedFinish adds a second claimed finish (episode w2) that sorts before cardFixture's
+// (same created_at, lower id), with its own observed local commit: the selector returns it first.
+func olderCommittedFinish(t *testing.T, c *Credentials) OperatorCAS {
+	t.Helper()
+	ctx := testCtx(t)
+	// Same creation second as cardFixture's action: the id breaks the tie, and oa-0… sorts first.
+	row := putOperator(t, c, operatorRequest(t, c, 0, "w2", "finish"), 1000)
+	operatorExec(t, c, `UPDATE operator_actions SET state = 'confirmed', approved_by = 'ssh:fixture', artifact = action WHERE id = ?`, row.ID)
+	cas := OperatorCAS{ID: row.ID, Digest: [32]byte(row.Digest), Generation: row.Generation}
+	if err := c.ClaimOperatorAction(ctx, cas, OperatorOwner{Nonce: "runner", Generation: 7}, 1590); err != nil {
+		t.Fatal(err)
 	}
+	cas.Generation++
+	key := OperatorStepKey{Action: cas, Owner: "runner", Kind: "commit", Identity: row.ID + ":" + strings.Repeat("f", 40), Version: 1}
+	if err := c.ReserveOperatorStep(ctx, key, 1590); err != nil {
+		t.Fatal(err)
+	}
+	if err := c.ObserveOperatorStep(ctx, key, []byte(`{"state":"local-commit-done","sha":"`+strings.Repeat("d", 40)+`"}`)); err != nil {
+		t.Fatal(err)
+	}
+	return cas
 }
+
+// judge-453 N1/N2: PutVerbRequest refuses a runner's linked card, in its own transaction, while
+// the linked action no longer awaits it or another live request for the episode is pending, so
+// neither first issuance nor a restart re-put supersedes a competitor. A competitor that has
+// expired, and every standalone request, keep S3's supersede.
+var errGuardRead = errors.New("the guard's own read fails")
+
+func TestPutLinkedVerbRequest(t *testing.T) {
+	ctx := testCtx(t)
+	for _, tc := range []struct {
+		name, competitor, update string
+		want                     error
+	}{
+		{"linked", "", ``, nil},
+		{"live-competitor", "pending", ``, ErrVerbRequestCompetitor},
+		{"expired-competitor", "expired", ``, nil},
+		{"consumed-competitor", "consumed", ``, nil},
+		{"other-episode", "elsewhere", ``, nil},
+		{"unlinked-action", "", `UPDATE operator_actions SET state = 'cancelled', owner = NULL, terminal_at = 1595`, ErrOperatorCardUnlinked},
+		{"store-error", "", `ALTER TABLE operator_action_steps RENAME COLUMN identity TO renamed_identity`, errGuardRead},
+	} {
+		t.Run(tc.name, func(t *testing.T) {
+			c, cas, card := cardFixture(t)
+			if err := c.LinkOperatorFinishCard(ctx, cas, "runner", card, card.CreatedAt); err != nil {
+				t.Fatal(err)
+			}
+			other := vrRow(t, 2, "w1", 1500)
+			switch tc.competitor {
+			case "pending":
+				vrPut(t, c, other, 1500)
+			case "expired":
+				vrPut(t, c, other, 1500)
+				operatorExec(t, c, `UPDATE verb_requests SET expires_at = ? WHERE request_id = ?`, card.CreatedAt, other.RequestID)
+			case "consumed":
+				vrPut(t, c, other, 1500)
+				operatorExec(t, c, `UPDATE verb_requests SET consumed_at = 1550, outcome = 'superseded' WHERE request_id = ?`, other.RequestID)
+			case "elsewhere":
+				vrPut(t, c, vrRow(t, 2, "w2", 1500), 1500)
+			}
+			if tc.update != "" {
+				operatorExec(t, c, tc.update)
+			}
+			if tc.want == errGuardRead {
+				err := c.PutVerbRequest(ctx, card.Row("w1"), card.CreatedAt)
+				if _, ok, _ := c.VerbRequest(ctx, card.Request); err == nil || ok {
+					t.Fatalf("a failed guard read still put the card: %v", err)
+				}
+				return
+			}
+			before := cardState(t, c)
+			err := c.PutVerbRequest(ctx, card.Row("w1"), card.CreatedAt)
+			if !errors.Is(err, tc.want) || tc.want != nil && cardState(t, c) != before {
+				t.Fatalf("linked put: %v, want %v without a write", err, tc.want)
+			}
+			if tc.want == nil && !bytes.Equal(vrGet(t, c, card.Request).Request, card.Bytes) {
+				t.Fatal("linked card was not stored")
+			}
+			if tc.competitor == "pending" && vrGet(t, c, other.RequestID).Outcome != "" {
+				t.Fatal("a live competitor was superseded")
+			}
+			if tc.competitor == "expired" && vrGet(t, c, other.RequestID).Outcome != VerbOutcomeSuperseded {
+				t.Fatal("an expired competitor kept its pending row")
+			}
+			standalone := vrRow(t, 3, "w1", 1500)
+			standalone.RequestID = "vr-00000000000000aa"
+			if tc.name == "live-competitor" {
+				// The control: a standalone request still supersedes the episode's pending one.
+				vrPut(t, c, standalone, 1595)
+				if vrGet(t, c, other.RequestID).Outcome != VerbOutcomeSuperseded {
+					t.Fatal("standalone put stopped superseding")
+				}
+			}
+		})
+	}
+}
--- a/host/store/verb_requests.go
+++ b/host/store/verb_requests.go
@@ -133,6 +133,11 @@
 		return fmt.Errorf("store: put verb request: begin: %w", err)
 	}
 	defer func() { _ = tx.Rollback() }()
+	if c.version >= 10 { // S2b: a runner's linked card is put only while its action awaits it, never over a live competitor
+		if err := linkedCardPut(ctx, tx, row, now); err != nil {
+			return err
+		}
+	}
 	if _, err := tx.ExecContext(ctx, `UPDATE verb_requests SET consumed_at = ?, outcome = 'superseded' WHERE episode_id = ? AND consumed_at IS NULL`, now, row.EpisodeID); err != nil { // S3
 		return fmt.Errorf("store: put verb request: supersede: %w", err)
 	}
````
