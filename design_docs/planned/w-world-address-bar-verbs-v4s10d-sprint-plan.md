# w-world-address-bar-verbs-v4 — S10d sprint plan

## 0. Scope and outcome

Row 243, iteration 455. Design r1 with its r2 quorum verdict (PROCEED 3/3) stays in force and is not reopened. This plan closes judge-454's two carried findings for S10d (N1, the expired awaiting card; N4, the route test's object proxy) and lands the first browser item of S10c plan §8, the action card's confirm link to its linked V3 card. Every fixture is local: stores from the real migrations under `t.TempDir()`, the repo's test SSH signer (`approvaltest.NewSigner(54)`, the route test's enrolled `finish-operator-fixture` key), V3 bytes from `approval.CanonicalVerb` through the runner's own freeze, the key's confirmation POSTed to `/surface/confirm/<id>` on an `httptest` server over the daemon's real mux, real `git` on temporary repositories with a bare local remote, a FAKE `gh`, the existing fake agent child, and `node` executing the served `card.js` bytes. Nothing reaches GitHub, pushes, labels, opens a PR, records, detaches, revokes, enrols a real key or touches a real store.

**Outcome B.** S10d lands **M1 + M2** (585 changed lines under `cmd host docs app`; cap 1,400). The remainder is **S10e** (§8): the live-Chrome finish flow with the linked V3 card as the second key gesture, the on-page finish-panel form of judge-447 C-01 and the QUICKSTART walkthrough of the second gesture. It is not compiled here (§1.5 says why, with the size).

- **M1 — judge-454 N1 and N4 (412 lines).**
  - **N1, the expiry transition** (§1.5, decided first with evidence). An awaiting finish action whose linked card expires before its push is reserved now has an exit: `ExpireOperatorFinishCard` (`host/store/operator_finish_card.go`), one CAS update, moves it `awaiting-pr-confirmation → expired` at the card's own `ExpiresAt`, releases its owner (so the episode is free for a fresh review) and advances its generation. The commit step, the `v3-card` step and receipt, `v3_id` and the V3 row are kept; a reserved push is never expired here. The selector `NextOperatorFinishCard` gains one disjunct that offers such an action once, and the runner's `issueFinishCard` dispatches it to `expireFinishCard` **before** any V3 read, re-put or read-back, so an expired card is never re-put, read back or reserved.
  - **Truthful status.** From the card's expiry, before or after the runner's turn, the action card and `finish-status` print `local commit <sha> retained; PR confirmation vr-<16 hex> expired before the push was admitted; review the finish again for a fresh confirmation` instead of promising a read-back. QUICKSTART prints the line; `TestOperatorFinishRouteWorker` runs it exactly as printed (rule 3k).
  - **N4.** The route test's fake daemon proxies a request to the real daemon only for a `GET` of the exact two world objects the read-back names (the linked card's decision and its request); any other method or object path reaches the default arm's failure. `readback/objects-narrow` fails if a non-GET or an unexpected object path would pass, and the test asserts every proxied read was one of the two and both were read.
- **M2 — the confirm link (173 lines).** `confirmHref` (the status field existed, unset, since S7) is set by the daemon's action status only for an awaiting action whose own linked card is fresh (`now < card.ExpiresAt`), issued (its V3 row exists with the card's exact bytes) and still pending, with a `vr-<16 hex>` id, and only ever as the same-origin path `/surface/confirm/vr-<16 hex>`. The card renders it server-side (`<a id="operator-confirm">`, hidden when absent) and `card.js` re-renders it on every status refresh through an exact anchored allowlist (the existing report-link pattern). Fifteen `link/*` rows pin its presence and its absence for no card, a standalone request, another action's card, a malformed id, changed bytes, an unreadable, superseded or consumed row, a reserved push, a non-awaiting action and the card's expiry. QUICKSTART names the link as the card prints it.
- **Why stop at M2.** The Chrome second gesture needs the finish route-worker rig (fake remote, `gh`, check MCP and report) composed with the live-Chrome passkey harness, which today drives only a start (`operator_browser_chrome_test.go:143`). It is a browser walkthrough over M1 and M2 and the riskiest piece to compile and measure in this slot (rule 7: ≥3 paired Chrome readings per stage). §8 specifies it as S10e with its size.

S10d stops before every remote write. There is no new production caller of `worktree.Push`, dispatch Push, CreateLabel, ViewPR, CreatePR, the finish record, detach or revoke (§1.4, base vs head with a firing positive control). Carried to S11, **not** in S10d: judge-454 **N2** (re-check the card's expiry and F6 at dispatch and push exactly `card.SHA`; a reserved push's own deadline), the **real second runner process**, and **N3** (the F6 title equivalent).

## 1. Measurements

### 1.1 Base and provenance

- Base `1d7191eab9d9e847a5bae75285a80f8cff1e482a` (origin/dev). Re-measured by this planner: the S10c merge `0c1e09e3` is its first-parent ancestor, and `git diff --stat 0c1e09e3 1d7191ea -- cmd host docs app` is **empty** (0 lines; the later commit is the iteration-454 record).
- The sprint worktree `/Users/voightkampff/dev/sunholo-data/.wt-world-iter455-row243-v4s10d` was clean at `1d7191ea`. This planner wrote only the two plan files there. No git write anywhere (numstats below come from `git diff --no-index`, read-only).
- Every stage is a `git archive 1d7191ea` export under `$S/st-M1` and `$S/st-M2` with cumulative changes; `$S/base-tree` is the pristine export (`$S` = `$HOME/.ailang/state/world-iter455/plan-scratch`).
- Iteration 454's scratch was read only. `bounded.py`, `failset.py` and `mkpatch.py` are byte-for-byte copies. `mutate.py` gains one change: a combined-edit mutant that names the siblings it `proves` is labelled `EQUIVALENT-PROVEN` when it kills (a double on the same source line cannot be two sequential edits). `accept.sh`, `gates.sh`, `callers.sh`, `outside.sh` (the `chrome` mode now takes ≥3 paired base/stage readings), `selectors.sh`, `snapshot.sh` and `env.sh` are re-based for this sprint; `numstat.sh` is new (read-only base-relative numstat).
- Controller base fail sets (`$STATE/base`, read only): the controller's pristine TEXT fail sets on `1d7191ea` were read while its baseline was still running (no `baseline.done` yet at plan time): cmd-plain 11 (the row-271 e2e reds), daemon-plain 4 (the three SeTools reds plus `TestSeToolsRunBenchmarkTasksEndToEnd`), store, surfacepage, verifygate, broker, agentrun, authority, verbs, checkrun and worktree legs 0; daemon-race was still recording. Every whole-package compare below that needs a missing base leg records its own base-tree leg (`outside.sh` `basefile`).

### 1.2 Size and cut

| Milestone | Cumulative added | Cumulative deleted | Cumulative changed | Increment |
|---|---:|---:|---:|---:|
| M1 N1 expiry transition + N4 | 394 | 18 | 412 | 412 |
| M2 confirm link | 566 | 19 | 585 | 173 |
| S10e (not compiled, §8) | — | — | — | estimate ≈ 300 |

- Measure: `git diff -M --numstat 1d7191eab9d9e847a5bae75285a80f8cff1e482a HEAD -- cmd host docs app`. No renames. M2's increment is its own patch against M1.
- Production (non-test) lines, cumulative after M2: 98 changed lines in non-test Go and `card.js`. The rest are tests and the QUICKSTART additions.
- Expected after the M1 commit:

````text numstat-M1
20	0	cmd/ailang-worldd/operator_finish_card.go
93	0	cmd/ailang-worldd/operator_finish_expiry_test.go
3	4	cmd/ailang-worldd/operator_finish_issue_test.go
59	2	cmd/ailang-worldd/operator_finish_readback_test.go
11	1	cmd/ailang-worldd/operator_finish_route_test.go
10	1	cmd/ailang-worldd/operator_finish_runner.go
13	1	docs/QUICKSTART.md
12	2	host/daemon/surface_operator_read.go
35	3	host/store/operator_finish_card.go
7	1	host/store/operator_finish_card_test.go
126	0	host/store/operator_finish_expiry_test.go
5	3	host/store/operator_finish_push_test.go
````

- Expected after the M2 commit (cumulative, base-relative):

````text numstat-M2
20	0	cmd/ailang-worldd/operator_finish_card.go
93	0	cmd/ailang-worldd/operator_finish_expiry_test.go
60	4	cmd/ailang-worldd/operator_finish_issue_test.go
70	0	cmd/ailang-worldd/operator_finish_link_test.go
66	2	cmd/ailang-worldd/operator_finish_readback_test.go
11	1	cmd/ailang-worldd/operator_finish_route_test.go
10	1	cmd/ailang-worldd/operator_finish_runner.go
16	1	docs/QUICKSTART.md
20	2	host/daemon/surface_operator_read.go
35	3	host/store/operator_finish_card.go
7	1	host/store/operator_finish_card_test.go
126	0	host/store/operator_finish_expiry_test.go
5	3	host/store/operator_finish_push_test.go
6	1	host/surfacepage/operator/card.js
21	0	host/surfacepage/operator_test.go
````

- Unfiltered sum with the two plan files committed as new files: **4207** (585 product + 3101 plan + 521 JSON lines).

### 1.3 Baseline, race budgets and timings

- **Paired `-race` readings** (`accept.sh … outside-race`, inside `outside.sh <M> focused`). Each reading runs the base tree, then the stage, on the same named tests (cmd: `TestOperatorFinishRouteWorker|TestOperatorFinishVerbArgv|TestOperatorFinishBodyChecks|TestOperatorFinishReadiness|TestOperatorFinishAuth` with the 11-test skip; daemon: `TestOperatorFinishLinkedCard` and `DAEMON_STEM`); the verdict is the minimum added total over three readings; a test absent from the base counts its whole stage time. Per-test lines are in each log's `legs.txt`. `uptime` is recorded with every reading.
- M2 (`outside.M2.focused.Yb9B1l`):
  - `RACE_READING cmd/ailang-worldd reading=1 added=32.85s base_load=[10.47 12.23 13.45] stage_load=[11.23 12.16 13.33]`
  - `RACE_READING cmd/ailang-worldd reading=2 added=14.48s base_load=[17.73 13.91 13.86] stage_load=[13.90 13.52 13.72]`
  - `RACE_READING cmd/ailang-worldd reading=3 added=2.22s base_load=[14.47 13.85 13.84] stage_load=[18.04 14.96 14.25]`
  - `RACE_BUDGET cmd/ailang-worldd added_min=2.22s cap=15s readings=32.85,14.48,2.22`
  - `RACE_READING host/daemon reading=1 added=6.76s base_load=[16.10 14.84 14.24] stage_load=[18.24 15.51 14.51]`
  - `RACE_READING host/daemon reading=2 added=0.00s base_load=[18.28 15.91 14.71] stage_load=[15.36 15.43 14.57]`
  - `RACE_READING host/daemon reading=3 added=0.13s base_load=[12.88 14.88 14.39] stage_load=[11.60 14.54 14.27]`
  - `RACE_BUDGET host/daemon added_min=0.00s cap=12s readings=6.76,0.00,0.13`
- M1 (`outside.M1.focused.ycKmn2`):
  - `RACE_READING cmd/ailang-worldd reading=1 added=6.60s base_load=[8.98 11.18 10.41] stage_load=[19.84 13.71 11.41]`
  - `RACE_READING cmd/ailang-worldd reading=2 added=4.26s base_load=[20.75 15.95 12.53] stage_load=[23.47 17.63 13.41]`
  - `RACE_READING cmd/ailang-worldd reading=3 added=1.70s base_load=[21.87 18.52 14.07] stage_load=[16.58 17.44 13.91]`
  - `RACE_BUDGET cmd/ailang-worldd added_min=1.70s cap=15s readings=6.60,4.26,1.70`
  - `RACE_READING host/daemon reading=1 added=6.94s base_load=[13.02 16.49 13.73] stage_load=[13.34 16.21 13.72]`
  - `RACE_READING host/daemon reading=2 added=3.34s base_load=[14.40 16.18 13.81] stage_load=[13.92 15.90 13.76]`
  - `RACE_READING host/daemon reading=3 added=4.75s base_load=[12.02 15.33 13.60] stage_load=[17.79 16.48 14.07]`
  - `RACE_BUDGET host/daemon added_min=3.34s cap=12s readings=6.94,3.34,4.75`
- M2, a second set of three paired readings at lower load (`accept.sh st-M2 M2 outside-race`, `$S/race-M2-r2.out`, `accept.M2.outside-race.elLMaz`):
  - `RACE_READING cmd/ailang-worldd reading=1 added=0.97s base_load=[14.47 12.58 12.87] stage_load=[11.43 12.01 12.65]`
  - `RACE_READING cmd/ailang-worldd reading=2 added=0.08s base_load=[8.11 11.18 12.34] stage_load=[6.89 10.64 12.11]`
  - `RACE_READING cmd/ailang-worldd reading=3 added=1.95s base_load=[5.68 10.11 11.88] stage_load=[3.99 9.36 11.56]`
  - `RACE_BUDGET cmd/ailang-worldd added_min=0.08s cap=15s readings=0.97,0.08,1.95`
  - `RACE_READING host/daemon reading=1 added=0.00s base_load=[3.96 8.92 11.33] stage_load=[3.65 8.61 11.18]`
  - `RACE_READING host/daemon reading=2 added=0.01s base_load=[3.56 8.43 11.09] stage_load=[2.91 8.04 10.90]`
  - `RACE_READING host/daemon reading=3 added=2.09s base_load=[2.68 7.83 10.79] stage_load=[2.57 7.63 10.69]`
  - `RACE_BUDGET host/daemon added_min=0.00s cap=12s readings=0.00,0.01,2.09`
- **Totals.** By the minimum-reading rule over all readings: cmd **+0.08 s** (M2 readings 32.85, 14.48, 2.22, 0.97, 0.08, 1.95; M1 6.60, 4.26, 1.70; cap 15 s) and daemon **+0.00 s** (M2 6.76, 0.00, 0.13, 0.00, 0.01, 2.09; M1 6.94, 3.34, 4.75; cap 12 s). The two outliers (cmd 32.85 s, all of it `TestOperatorFinishAuth`, which S10d does not touch, 7.29 → 40.12 s; daemon 6.9 s spread over unchanged tests) ran at load 13–23 beside this planner's Chrome, commit-guard and mutant legs. Whole-package race at S10c's merge (run 46246847248) was not re-read; S10d adds 20 subtests to one cmd test (≈ +1 s) and no daemon test. **PENDING — controller to measure:** `/bin/bash $S/outside.sh $S/st-M2 M2 whole` (whole cmd/daemon/store/verifygate/broker/surfacepage TEXT fail-set compares and the 900 s race bound).
- **New tests in `cmd/ailang-worldd` and `host/daemon`.** S10d adds **no** new top-level test function in either package: every new cmd row is a subtest of `TestOperatorFinishRouteWorker` (`card/restart-expired`, `readback/expired-pending`, `readback/expired`, `readback/expired-live-owner`, `readback/status-unreadable-card`, `readback/objects-narrow`, `readback/reserved-not-expired` and the fifteen `link/*` rows), and no daemon test changes. The new store test `TestOperatorFinishCardExpiry` and the surfacepage changes are outside both caps (`store-race` leg and the whole `host/surfacepage` leg, seconds).
- `TestOperatorFinishRouteWorker` (the one cmd test S10d grows: 20 new subtests, 5 in M1 and 15 in M2, and 2 rewritten rows): M1 stage 39.31/40.31/28.84 s vs base 33.73/47.83/27.18 s (readings 1/2/3, load 9–23); minimum stage minus minimum base = **+1.66 s** (28.84 − 27.18). M2: stage 36.70/36.66/29.97 s vs base 37.70/22.53/28.85 s (load 10–18); per reading +0.00/+14.13/+1.12 s, and minimum stage minus minimum base **+7.44 s** (29.97 − 22.53; the base's 22.53 s reading ran at load 17.7 with the stage at 13.9). At lower load (second set, load 4–14): stage 12.30/12.59/14.02 s vs base 11.34/14.77/12.37 s; per reading +0.96/+0.00/+1.65 s, minima **+0.96 s** (12.30 − 11.34).
- `TestOperatorFinishLinkedCard` and every `DAEMON_STEM` test are unchanged; their per-reading differences (up to +4 s for `TestOperatorFinishLinkedCard` under load 13–18) are rig noise, which is why the budget is decided on the minimum reading.
- **Chrome walkthrough.** M2 changes the action card's page (`host/daemon/surface_operator_read.go` template) and `card.js`, which `TestOperatorStartWalkthroughInChrome` executes (every status refresh now re-renders `#operator-confirm`). Paired readings (`outside.sh <stage> M2 chrome`, `CHROME_READINGS=3`, each base tree then stage, same load window):
  - `CHROME_READING base 1 PASS 7.92s` / `stage 1 PASS 8.68s` (load 9.2 / 8.6); `base 2 FAIL` / `stage 2 FAIL` (load 10.0 / 10.3); `base 3 PASS 11.83s` / `stage 3 PASS 15.34s` (load 10.1 / 10.0). **`CHROME_PAIRED base=2/3 stage=2/3`** (`$S/outside.M2.chrome.Q2wfcU`, `chrome-M2.out`). Both failures, base and stage, are the same pre-finish step: the walkthrough's first bar entry (`operator_browser_chrome_test.go:224`, `driver waitFor: timed out waiting for … 'terminal'`), which runs before any operator card page is opened, so they are the load-sensitive step S10c measured, not S10d. `TestOperatorFakePresetEligibility` passed on every stage reading. Added seconds on passing runs, by minima: **+0.76 s** (8.68 vs 7.92). **PENDING — controller may repeat on a quiet rig:** `OUTSIDE_SKIP_GUARDS=1 CHROME_READINGS=5 /bin/bash $S/outside.sh $S/st-M2 M2 chrome`.
- **CI.** The Chrome walkthrough is skipped in CI: `startPasskeyBrowser` (`cmd/ailang-worldd/passkey_page_driver_test.go:63-73`) skips with `SKIP COUNTED` unless `WORLD_CHROME` is set, and fails only under `WORLD_REQUIRE_PASSKEY_BROWSER=1`; the CI workflow sets neither. So the Chrome legs above are rig evidence only.
- **No new test depends on wall time.** Every expiry row uses the injected clock (`f.now`, the rig's `ApprovalClock` for the daemon, `e.terminal.now()` for `finish-status`): the card's last second is `ExpiresAt-1` (`link/last-second`, `readback/reserved`), its expiry exactly `ExpiresAt` (`card/restart-expired`, `readback/expired*`, `link/expired`, `readback/reserved-not-expired`). No sleep, no `time.After`.

### 1.4 Production callers

`callers.sh` (§6) re-measured every row of the S10c plan §1.4 table on this base export and on each stage, and printed `CALLER_CENSUS_CONTROL injected=1` (one injected `PutVerbRequest` line in a scratch tree moves the count by exactly one) and the hook control (`+var testSeam = func() {}` counts 1). At this base, S10c's M2 column is the base column.

| Census row (non-test Go call sites; `func` and comment lines excluded) | Pattern | Base | M1 | M2 | Note |
|---|---|---:|---:|---:|---|
| `request` | `\.RequestOperatorAction\(` | 1 | 1 | 1 |  |
| `judge` | `\.JudgeOperatorAction\(` | 1 | 1 | 1 |  |
| `store-confirm` | `db\.ConfirmOperatorAction\(\|\.ConfirmOperatorAction\(ctx` | 1 | 1 | 1 |  |
| `claim` | `\.ClaimOperatorAction\(` | 2 | 2 | 2 |  |
| `private-entry` | `runEpisodeFinishWithPrep\(` | 1 | 1 | 1 |  |
| `local-commit` | `(\.git\|in\.git)\.commit\(` | 1 | 1 | 1 |  |
| `attended-commit` | `worktree\.CommitWithCommitter\(` | 1 | 1 | 1 |  |
| `worktree-push` | `worktree\.Push\(` | 1 | 1 | 1 |  |
| `dispatch-push` | `seam\.Push\(` | 1 | 1 | 1 |  |
| `dispatch-label` | `seam\.CreateLabel\(` | 1 | 1 | 1 |  |
| `dispatch-view-pr` | `seam\.ViewPR\(` | 1 | 1 | 1 |  |
| `dispatch-create-pr` | `seam\.CreatePR\(` | 1 | 1 | 1 |  |
| `finish-record` | `Phase: "record"` | 1 | 1 | 1 |  |
| `finish-detach` | `finishDetach\(` | 2 | 2 | 2 |  |
| `finish-revoke` | `revoke\(\)` | 2 | 2 | 2 |  |
| `v3-put` | `\.PutVerbRequest\(` | 2 | 2 | 2 | unchanged: the expiry never re-puts |
| `v3-consume` | `\.ConsumeVerbRequest\b` | 1 | 1 | 1 |  |
| `card-live-read` | `\.OperatorCardLive\(` | 1 | 1 | 1 |  |
| `card-live-guard` | `operatorCardLive\(` | 3 | 3 | 3 |  |
| `card-link` | `\.LinkOperatorFinishCard\(` | 1 | 1 | 1 |  |
| `card-read` | `\.OperatorFinishCard\(` | 2 | 4 | 4 | M1 +2: `finish-status` and the daemon's action status read the frozen card's expiry (M2's link reuses the daemon read) |
| `card-select` | `\.NextOperatorFinishCard\(` | 1 | 1 | 1 |  |
| `finish-select` | `\.NextOperatorFinish\(` | 1 | 1 | 1 |  |
| `label-probe-site` | `"label", "list"` | 2 | 2 | 2 |  |
| `auth-prepare` | `\.prepare\(ctx\)` | 2 | 2 | 2 |  |
| `reusable-approval` | `finishReusableApproval\(` | 1 | 1 | 1 | unchanged |
| `poll-verb` | `pollVerbRequest\(` | 2 | 2 | 2 |  |
| `recheck-verb` | `authority\.RecheckVerb\(` | 1 | 1 | 1 |  |
| `decision-read-back` | `readBackFinishDecision\(` | 2 | 2 | 2 |  |
| `live-runner` | `liveRunner\(` | 3 | 4 | 4 | M1 +1: `expireFinishCard` |
| `push-reservation` | `\.ReserveOperatorFinishPush\(` | 1 | 1 | 1 | unchanged |
| `read-back-turn` | `readBackFinishCard\(` | 1 | 1 | 1 |  |
| `pre-dispatch-fence` | `finishPreDispatchFence\(` | 1 | 1 | 1 |  |
| `cancel-unstarted` | `\.CancelUnstartedOperatorAction\(` | 1 | 1 | 1 | unchanged: the expiry is a separate writer |
| `card-expiry` | `\.ExpireOperatorFinishCard\(` | 0 | 1 | 1 | NEW, the N1 expiry transition's one writer (`expireFinishCard`) |
| `expiry-turn` | `expireFinishCard\(` | 0 | 1 | 1 | NEW: `issueFinishCard`'s awaiting branch |
| `verb-request-read` | `\.VerbRequest\(ctx` | 4 | 4 | 5 | M2 +1: the daemon's confirm-link row read |
| `confirm-href-writer` | `\.ConfirmHref = ` | 0 | 0 | 1 | NEW (M2): `handleOperatorRead` |
| `confirm-href-template` | `\.Status\.ConfirmHref` | 0 | 0 | 1 | NEW (M2): the card's anchor |
| `production-test-hooks` | hook fields | — | 0 | 0 |  |
| subprocess and context-root sites (`exec.Command*`, `.RunIsolated`, `context.Background/TODO/WithoutCancel`) | — | 90 | 90 (identical list) | 90 (identical list) | |

- **Activation.** Every new function has a production caller from the existing runner and daemon paths:
  - M1: `runnerLoop` (`operator_runner.go`, every tick with readiness `both`) → `runFinishTurn` → `consumeFinish` (when `NextOperatorFinish` finds no local work, `operator_finish_runner.go:188`) → `issueFinishCard` → for an awaiting action whose frozen card is at or past its expiry (`operator_finish_card.go:84`), `expireFinishCard` → `runnerWrite` → `liveRunner` → `ExpireOperatorFinishCard`. The status reads run from `finish-status` (`printFinishStatus`) and the daemon's `GET /surface/operator-actions/{id}[/status.json]` (`handleOperatorRead`).
  - M2: `handleOperatorRead` sets `confirmHref` and the template renders it; `card.js` (served at `/surface/operator-card.js`) reads it on every refresh. No new route.
- No `.ail` change, no new subprocess site, no new context root (the runner's writer uses the existing `runnerWrite` and `operatorContext(time.Second)`; the daemon uses its existing `readCtx`), no schema change and no migration (`expired` is already a schema-10 state with `owner IS NULL` and `terminal_at` set, `host/store/operator_schema.sql:12-26`). `SUBPROCESS_AND_CONTEXT_SITE_CENSUS_OK 90` on both stages, identical to base. `PutVerbRequest` stays 2, `finishReusableApproval` 1, `ReserveOperatorFinishPush` 1.

### 1.5 Decisions and premises, settled first

**N1: the action expires with its card (design §3.3), the runner never re-issues.** Evidence, re-verified at this base:

- The limbo is real. `NextOperatorFinishCard` offers an awaiting action only while `json_extract(s.receipt,'$.expiresAt')>?` (`host/store/operator_finish_card.go:159-165`); `CancelUnstartedOperatorAction` takes only `requested`/`confirmed` with no owner (`host/store/operator_runner.go:75-83`); the status lines still promise a read-back (`cmd/ailang-worldd/operator_finish_runner.go:388`, `host/daemon/surface_operator_read.go:141-143`). An awaiting action holds its owner, so it also holds the episode (`ReadOperatorEpisodeOwner`, `operator_runner.go:105`; `operator_active_episode` index, `operator_schema.sql:29-30`).
- The design names the transition. §3.3's lifecycle row "Awaiting PR confirmation … runner recovers checkpoint and proves own V3 bytes, **or expires/cancels**. Durable prep is not erased" (design line 95) and the row "Expired / cancelled — Preserve effects and status … Fresh approval required to take any permitted new effect" (line 99); "superseded or expired status requires a new review" (line 113); §4.3 step 5 "Finish retains the commit for expired or declined remote approval" (line 148); and "Expired and cancelled intents require an **explicit** fresh review" (line 80).
- Re-freezing and re-issuing a fresh card automatically (the directive's first example) is rejected: it is not an *explicit* fresh review (line 80), it would issue a new card every 600 s for an abandoned action and hold the episode indefinitely, and it needs a second writer path through `LinkOperatorFinishCard`, which admits only `claimed`/`running` with `v3_id IS NULL` (`operator_finish_card.go:55-56`).
- So the transition is the schema's existing terminal state: `expired` requires `owner IS NULL` and `terminal_at` set (`operator_schema.sql:25-26`), which releases the episode for a fresh `episode finish` review (`insertOperatorAction` admits a new action once `terminal_at` is set, `operator_actions.go:189-201`; the review dedupe skips `expired`, `:173`). The commit is kept: the `commit` and `v3-card` steps are never deleted, and the worktree is not collected while its HEAD is unmerged (`checkWorktreeUnsafe`, `host/daemon/auto_gc.go:346-351`). The linked card can no longer be consumed: `operatorCardLive` needs its action awaiting under the card's owner (`operator_finish_card.go:116-118`), pinned by `TestOperatorFinishCardExpiry/expired-*` (`ErrOperatorCardUnlinked`).
- **One writer**, `ExpireOperatorFinishCard`, one `UPDATE` at the action's CAS (id, digest, generation), owner, `kind='finish'`, `state='awaiting-pr-confirmation'`, `v3_id = card.Request`, whose `v3-card` step under the action's owner has exactly the card's receipt, and with **no** `push` step; input refusal unless `now >= card.ExpiresAt` and an owner is named. `terminal_at` is the card's own expiry, not the runner's clock. The runner's caller proves its heartbeat first (`liveRunner`), like every runner write, and keeps the action's recorded owner as the CAS owner.
- **Never reserve on an expired card**: `ReserveOperatorFinishPush` already refuses `now >= card.ExpiresAt` (`operator_finish_card.go:208`), and from M1 the runner dispatches an expired card to the expiry before any read-back. A reserved push is never expired (S11 owns it, N2): the selector's new disjunct and the writer both require no `push` step (`readback/reserved-not-expired`, `TestOperatorFinishCardExpiry/reserved`, `reserved-not-offered`).
- **The re-review path, bounded.** After the transition the episode has no owner (`ReadOperatorEpisodeOwner == ""`, asserted in every cmd expiry row), so the surface admits a fresh `episode finish` review. Whether a successor action on a worktree that already carries this commit runs to a new card is the existing finish path's behaviour (design line 83, "Reauthorization can approve a successor … with explicitly carried receipts") and is **not** exercised here; it is an S11 residual, named in §8.

**Premise found false (directive, judge-447 C-01).** "The `review` liveness argument `() => true` instead of the Enter's `current` survives." At this base it is **KILLED in Chrome**: `TestOperatorStartWalkthroughInChrome` executes the served `app.js`'s `goWith` and asserts the first review's liveness becomes false after a newer Enter (`operator_browser_chrome_test.go:422-451`, judge-452 rec. 5). Measured: the exact mutant (`review: p => fx.act.review(p, () => true)`, `host/surfacepage/app/app.js:1562`) on the base tree fails the test at `operator_browser_chrome_test.go:450` (`C-01: a review kept its liveness after a newer Enter (false)`); the same mutant on `st-M2` fails the same assertion (`$S/c01-stage-1.raw`, `C-01: a review kept its liveness after a newer Enter (false)`, `--- FAIL: TestOperatorStartWalkthroughInChrome (10.80s)`), so C-01 is KILLED in Chrome on both trees. What remains is its **on-page finish-panel form**: a finish review panel has no task field, so `go()` does not remove it on a newer Enter (`app.js:3502`), and only `current()` inside `showOperatorReview`'s `live` (`app.js:3557`) keeps its stale "Request approval" tap from posting. That needs a finish review in Chrome, so it is S10e's (§8).

**Premise found false (directive item 1).** "Surfacepage asset hashes and CSP re-pinned." No test pins a hash of `card.js` or the card page at this base (`grep` for `Sum256(…Script` and asset digests in `host/surfacepage` and `host/daemon` tests finds none); `TestOperatorCardAssets` pins the served bytes by equality with the embedded `surfacepage.OperatorScript` and the header set, so it follows the new bytes. The link is a plain same-origin anchor and adds no inline script, style or connect target, so `surfaceCSP` (`host/daemon/surface_page.go:19`) and the asset CSP `default-src 'none'` are unchanged; the existing walkthrough asserts no CSP violation (`window.__cspv`).

**Existing rows whose expectation N1 changes (product change, not a weakening).** Three assertions said "an expired card is not selected and nothing is written": `TestNextOperatorFinishCard/awaiting-expired` (`host/store/operator_finish_card_test.go:278`), `TestOperatorFinishPushReservation/admitted-once`'s `selected(…, card.ExpiresAt)` (`operator_finish_push_test.go:89`), and the cmd rows `card/restart-expired` (`operator_finish_issue_test.go:419`) and `readback/expired` (`operator_finish_readback_test.go:114`). N1 requires that an expired card *is* offered — for its expiry only. Each is replaced by a stronger row: the selector offers it (and four new rows pin each guard of the new disjunct), the reservation still refuses at expiry (`TestOperatorFinishPushReservation/expired`, unchanged) and after a reservation the card is offered neither for read-back nor for expiry; the two cmd rows now assert the transition itself, that no V3 row is re-put, read back or reserved (`cardRows` after the action column, no `@sha256:` push), the eight-part state otherwise unchanged, both status lines before and after, the QUICKSTART line, the released episode and that the action is never offered again (§5.4).

## 2. Milestones and gates

| Gate | Measurement and stop condition |
|---|---|
| 1. Scope and boundaries | `changed-M1` (12 files) and `changed-M2` (15 files) must equal the snapshot STATUS exactly. The census (§1.4) must be unchanged except the named rows. Nothing may push, label, open a PR, record, detach or revoke; every expiry and link row asserts the bare remote, the fake `gh` trace and the effect trace unchanged (`p.state`). |
| 2. Refusals with unchanged state | Each refusal row asserts the class and that the eight-part state (`finishRechecks.state`) and the card witness (`cardRows`: action state, generation and `v3_id`, every `v3-card` receipt, every V3 row, every push reservation) are equal before and after; store rows use `cardState`. The expiry rows assert exactly one change (the action's state, owner, `terminal_at` and generation) and everything else equal; every link row asserts the read wrote nothing (`cardRows`). |
| 3. Operating envelope | The 1777-parent run, whole `host/verifygate` and the broker subprocess-site test on every gate leg, the paired race budgets cmd ≤ 15 s and daemon ≤ 12 s, and ≥ 3 paired Chrome readings. |
| 4. Product verification and hand-off | gofmt, build, native and Linux vet, test compile, pinned `verify_ail.sh`, the census, scope, the semantic-law inventory overlap, `scripts/semantic_share.sh` on the committed tree, and TEXT fail-set compares. The §7 replay must print `FINAL_APPLY_RC 0`. |
| 5. Mutation disposition | Every new branch has a named mutant, run against its row on the whole affected test function. KILLED needs the named subtest's failure (and, where named, its own assertion text). An edit that did not apply, or a mutant that does not compile, is `INSTRUMENT-FAILURE`. Equivalences need a killing multi-mutant with each sibling measured alone. Must-live controls must survive. JS mutants are run only against tests that execute the served bytes. |

The controller may commit M1 alone if any M2 gate fails (`PLAN_LAST_MILESTONE=M1`). M1 has no dependency on M2.

## 3. Operator output

- **M1.** A card that expires before the push is admitted no longer leaves a promise on screen. From its expiry, the action card and `ailang-worldd service runner finish-status ACTION-ID` print
  `local commit <sha> retained; PR confirmation vr-<16 hex> expired before the push was admitted; review the finish again for a fresh confirmation`
  (before the runner's turn the action state still reads `awaiting-pr-confirmation`; after it, `expired`). The runner's next turn expires the action at the card's own expiry and releases the episode; nothing is re-put, read back, reserved or pushed. A reserved push keeps its `verified; the push is admitted` line after the card's expiry (S11 acts on it).
- **M2.** While the linked card is fresh, issued and unconfirmed, the action card shows **Confirm the pull request with your key**, a link to `/surface/confirm/vr-<16 hex>` (the card the operator's key confirms as the second gesture). It disappears once a key confirms the card, once the push is admitted and after the card expires; the status JSON carries it as `confirmHref`.
- **QUICKSTART** §"Prepare a local finish in the World app": M1 replaces "A card that expires before the runner admits the push is never read back." with the expiry paragraph and the fixture line `<!-- operator-finish-expired-fixture -->`; M2 adds the link sentence. `TestOperatorFinishRouteWorker` · `card/restart-expired`, `readback/expired-pending` and `readback/expired` run the printed `finish-status` command and compare the printed line (only `COMMIT-SHA` and `REQUEST-ID` substituted, rule 3k); every `link/*` row checks the card prints the link's name exactly as QUICKSTART names it.

## 4. Acceptance, timing and fail sets

All commands run outside a sandbox with the pinned tools from `env.sh`. Every Go test run gets its own isolated `AILANG_STATE_DIR`/`AILANG_CACHE_DIR`. Each wrapper prints `LEG` lines, a firing parser control and `GATE_RESULT`, then `ALL_DONE` last. Return code 1 is an issue, 2 an instrument failure, 77 pending evidence.

````bash outside-commands
STATE="$HOME/.ailang/state/world-iter455"
S="$STATE/plan-scratch"
for M in M1 M2; do
  /bin/bash "$S/gates.sh" "$S/st-$M" "$M" local
  OUTSIDE_SKIP_NAMED=1 /bin/bash "$S/outside.sh" "$S/st-$M" "$M" focused
done
OUTSIDE_SKIP_GUARDS=1 CHROME_READINGS=3 /bin/bash "$S/outside.sh" "$S/st-M2" M2 chrome
# The named ledgers, each with a fresh log directory:
/bin/bash "$S/named-mutants.sh" "$S/st-M2" "$S/named-repeat-M2-$(date +%s)" M2
/bin/bash "$S/named-mutants.sh" "$S/st-M1" "$S/named-repeat-M1-$(date +%s)" M1
# PENDING for the controller (whole packages, 30+ min each on this rig):
/bin/bash "$S/outside.sh" "$S/st-M2" M2 whole
````

Measured receipts (raw logs beside each `legs.txt`; `$S` = `$HOME/.ailang/state/world-iter455/plan-scratch`):

- `gates.sh st-M1 M1 local`, `gates.M1.ispBrg`:

````text
LEG scope OK 12 files
LEG gofmt OK 0s
LEG build OK 3s
LEG vet OK 4s
LEG linux-vet OK 6s
LEG test-compile OK 6s
LEG verify-ail OK 81s
LEG semantic-inventory-overlap OK 1s
LEG caller-census OK 8s
LEG accept-fast OK 37s
GATE_RESULT issue=0
ALL_DONE
````

- `gates.sh st-M2 M2 local`, `gates.M2.VYpOZY`:

````text
LEG scope OK 15 files
LEG gofmt OK 0s
LEG build OK 10s
LEG vet OK 5s
LEG linux-vet OK 15s
LEG test-compile OK 18s
LEG verify-ail OK 120s
LEG semantic-inventory-overlap OK 0s
LEG caller-census OK 18s
LEG accept-fast OK 57s
GATE_RESULT issue=0
ALL_DONE
````

- `outside.sh st-M1 M1 focused` (`OUTSIDE_SKIP_NAMED=1`; the ledger ran separately), `outside.M1.focused.ycKmn2`:

````text
LEG accept rc=0 ACCEPT_OK M1 outside
LEG accept-race rc=0 ACCEPT_OK M1 outside-race
LEG accept-1777 rc=0 ACCEPT_OK M1 outside-1777
LEG named SKIPPED (OUTSIDE_SKIP_NAMED=1; ledger run separately)
LEG verifygate-plain recorded rc=0 fails=0 511s load=[19.71 17.70 14.82]
LEG broker-subprocess recorded rc=0 fails=0 10s load=[13.30 13.34 13.96]
LEG compare-verifygate-plain OK (stage 0 base 0)
GATE_RESULT issue=0 pending=0
````

- `outside.sh st-M2 M2 focused` (`OUTSIDE_SKIP_NAMED=1`; the ledger ran separately), `outside.M2.focused.Yb9B1l`:

````text
LEG accept rc=0 ACCEPT_OK M2 outside
LEG accept-race rc=0 ACCEPT_OK M2 outside-race
LEG accept-1777 rc=0 ACCEPT_OK M2 outside-1777
LEG named SKIPPED (OUTSIDE_SKIP_NAMED=1; ledger run separately)
LEG verifygate-plain recorded rc=0 fails=0 492s load=[13.57 14.43 14.23]
LEG broker-subprocess recorded rc=0 fails=0 9s load=[16.20 12.84 12.96]
LEG compare-verifygate-plain OK (stage 0 base 0)
GATE_RESULT issue=0 pending=0
````

- QUICKSTART readers outside the focused selectors, once each on `st-M2`: `TestOperatorFilesReconcile|TestOperatorWorktreeWindow` (load-sensitive, directive list) failed on a first reading at load 10.7 (output not kept) and passed on the second (`$S/qs-load-M2.raw`: `ok … cmd/ailang-worldd 52.474s`, load 14.6). They exercise the start worktree and files reconcile, which S10d does not touch. **PENDING — controller to attribute with a paired reading:** `cd $S/base-tree && go test -count=1 -run '^(TestOperatorFilesReconcile|TestOperatorWorktreeWindow)$' ./cmd/ailang-worldd/` then the same in `$S/st-M2`. The load-sensitive daemon `TestOperatorAdmissionHTTP` (`DAEMON_LOAD`): `ok … host/daemon 4.706s`; whole `host/appmanifest`: `ok … 3.994s`.

- `scripts/semantic_share.sh --check` and `scripts/test_semantic_share.sh` on a copy of `st-M2` (`$S/semantic-tree`), run read-only against the sprint worktree's git index (`GIT_DIR` = its absolute git dir, `GIT_WORK_TREE` = the copy, `GIT_OPTIONAL_LOCKS=0`; the worktree stayed clean): **check rc 0**, and `# semantic_share arms: 10 passed, 0 failed` (`$S/semantic-M2.out`). No changed file is named by `design_docs/semantic-laws.json` (`gates.sh` `semantic-inventory-overlap OK` on both stages). `commit-guards.sh` runs both scripts again on the committed worktree.

- `commit-guards.sh st-M2` rehearsal, two readings. First (`$S/commit-guards-rehearsal-M2`, load 8.6–13): `COMMIT_GUARDS NEW FAIL SET: host/broker TestAilangRunCapsOnTheToolBinary host/verifygate TestMissionConfigDefaultFlowIntegration` (`mission_config_gate_test.go:286: default-flow fixture timed out`), both on the directive's load-sensitive list and concurrent with this planner's Chrome, race and C-01 legs; attributed by name on both trees at load 10 (`$S/attr-st-M2.out`, `$S/attr-base-tree.out`: each `ok` on stage and base). Second (`$S/commit-guards-rehearsal-M2-r2`): whole `host/verifygate` (491 s) + `host/broker` (319 s) in one `go test -timeout 20m`, TEXT fail set **0 = base 0**, the subprocess-site test rc 0, `SEMANTIC_SHARE_NOT_A_WORKTREE` on the export, `COMMIT_GUARDS_OK`.

- **`/bin/bash` 3.2.57 rehearsal of every script** (rc): `env.sh` and `selectors.sh` (sourced by every run) 0; `gates.sh` M1 0, M2 0; `accept.sh` fast (inside gates and §7), outside, outside-race and outside-1777 on M1 and M2 0; `outside.sh` focused M1 0, M2 0, chrome M2 0; `snapshot.sh` 0 (inside gates and §7); `callers.sh` M1 0, M2 0; `numstat.sh` 0; `commit-guards.sh` 1 then 0 (first reading's load-sensitive reds, attributed above); `named-mutants.sh` final M1 0, final M2 0 (preliminary runs `named-M1-run1` rc 1 and `named-M2-run1` rc 1: their only unexpected lines were compile-failing mutants, `INSTRUMENT-FAILURE`, each rewritten to compile and measured in the final ledgers); the §7 `bash apply` block 0 (`FINAL_APPLY_RC 0`).

- **PENDING — controller to measure** (whole packages, 30+ min each on this rig): `/bin/bash $S/outside.sh $S/st-M2 M2 whole` — cmd plain and skip-11 race (with its own base-tree race leg), daemon plain and race, store, verifygate, broker, surfacepage, TEXT fail sets against `$STATE/base`, and the 900 s race bound.

## 5. Branch traces and mutation gates

Every id below is in `named-mutant-ids.txt` and `mutants.json` (§6), anchored to the diff, and run by `named-mutants.sh` on the whole named test function. A double (or triple) mutant applies its siblings' exact edits together (a combined edit when they share a line); each sibling is also measured alone.

### 5.1 M1 — the expiry transition (judge-454 N1) and N4

| Branch (file) | Killing row | Mutant(s) |
|---|---|---|
| Selector: an awaiting action whose card expired (`<= now`) is offered (`host/store/operator_finish_card.go`) | `TestNextOperatorFinishCard/awaiting-expired`; cmd `card/restart-expired` | `s10d-sel-expired`, `s10d-sel-expired-cmd`, `s10d-sel-boundary` (`<`) |
| …only for its own linked card under its owner, while awaiting | `awaiting-expired-relinked`, `-card-owner`, `-not-awaiting` | `s10d-sel-link`, `s10d-sel-card-owner`, `s10d-sel-state` |
| …and never once its push is reserved | `awaiting-expired-reserved`; cmd `readback/reserved-not-expired` | `s10d-sel-push`, `s10d-sel-push-cmd` |
| Writer input: an owner, and `now >= card.ExpiresAt` | `TestOperatorFinishCardExpiry/no-owner`, `fresh`; cmd `card/restart-expired` at exactly `ExpiresAt` | `s10d-exp-no-owner`, `s10d-exp-fresh`, `s10d-exp-boundary` |
| Writer CAS: generation, digest, owner, state | `generation`, `digest-cas`, `owner`, `not-awaiting` | `s10d-exp-gen`, `-digest`, `-owner`, `-state` |
| Writer: the linked card is exactly this card (`v3_id`, step identity, step owner, receipt) | `card-receipt`, `card-owner`, `card-request`, `relinked` | `s10d-exp-receipt`, `s10d-exp-card-owner` KILLED; `s10d-exp-v3id` and `s10d-exp-card-link` each alone equivalent (§5.3), `double-exp-v3id-receipt`, `double-exp-v3id-link` |
| Writer: no reserved push | `reserved` | `s10d-exp-push` |
| Writer effect: `terminal_at` = the card's expiry, owner released, generation +1 | `expired-confirmed`, `expired-pending`; cmd `readback/expired` | `s10d-exp-terminal`, `s10d-exp-release`, `s10d-exp-advance`, `s10d-exp-advance-cmd` |
| `kind='finish'` in the writer | — | `s10d-exp-kind` must-live (a `v3_id` exists only on a finish, schema CHECK `v3_id IS NULL OR kind = 'finish'`, and the step join needs `s.identity = v3_id`) |
| Runner: an expired card goes to the expiry before any V3 read (`cmd/ailang-worldd/operator_finish_card.go`) | `card/restart-expired` (row lost), `readback/expired` (confirmed), `readback/expired-pending` (at exactly `ExpiresAt`) | `s10d-run-branch`, `s10d-run-branch-confirmed`, `s10d-run-boundary` |
| Runner: the action's recorded owner as the CAS owner; the live heartbeat first | `readback/expired`; `readback/expired-live-owner` | `s10d-run-owner`, `s10d-run-live` |
| `finish-status` (`cmd/ailang-worldd/operator_finish_runner.go`): the expired state, the projected expiry (unreserved, readable card, at `>=`), the line | `readback/expired` ("after/before the runner's turn"), `readback/reserved-not-expired`, `readback/status-unreadable-card`, `card/restart-expired` | `s10d-cli-state`, `s10d-cli-projected`, `s10d-cli-push`, `s10d-cli-card-err`, `s10d-cli-boundary`, `s10d-cli-line` |
| Daemon action status (`host/daemon/surface_operator_read.go`): the journal read for an expired action, the same four guards, the line | same rows | `s10d-daemon-read`, `-state`, `-projected`, `-push`, `-card-err`, `-boundary`, `-line` |
| N4: the fake daemon proxies only a GET of the two named objects (`operator_finish_route_test.go`) | `readback/objects-narrow` | `s10d-n4-method`, `s10d-n4-path` (the S10c relaxation itself) |

### 5.2 M2 — the confirm link

| Branch (file) | Killing row | Mutant(s) |
|---|---|---|
| The daemon sets `confirmHref` (`surface_operator_read.go`) | `link/issued`, `link/pending` | `s10d-link-set` |
| …only while the card is fresh (`now < card.ExpiresAt`) | `link/expired` (at `ExpiresAt`), `link/last-second` (`ExpiresAt-1`) | `s10d-link-fresh`, `s10d-link-boundary`, `s10d-link-last-second` |
| …only for a `vr-<16 hex>` id | `link/malformed-id` (uppercase hex accepted by the table's GLOB); `link/well-formed-id` (positive control) | `s10d-link-pattern` |
| …only when the V3 row is readable, exists, is pending and holds the card's bytes | `link/row-superseded`, `link/consumed`, `link/row-bytes`; `link/not-issued`, `link/row-unreadable` | `s10d-link-pending`, `s10d-link-pending-consumed`, `s10d-link-bytes` KILLED; `s10d-link-found`, `s10d-link-v3-err` each alone equivalent, `double-link-found-bytes`, `double-link-err-bytes` (§5.3) |
| …only after the card read succeeded | `link/other-card` | `s10d-link-card-err` must-live (§5.3) |
| The template's anchor: href when set, hidden otherwise | `link/issued`, `link/not-issued` | `s10d-tpl-href`, `s10d-tpl-hidden` |
| `card.js` allowlist: anchored start and end, lowercase hex, a string, filtered on return | `TestOperatorCardLinkAllowlist` (node executes the served bytes) | `s10d-js-start`, `-end`, `-hex`, `-typeof`, `-unfiltered` |
| `card.js` refresh: hidden, href set, href removed | `TestOperatorCardStatusDisconnected` (node executes the served bytes with a fake DOM) | `s10d-js-hidden`, `-href`, `-remove` |

The link's absences required by the directive map to rows: no card → `link/not-issued`; standalone card → `link/standalone`; expired → `link/expired`; reserved/consumed → `link/reserved`, `link/consumed`, `link/row-superseded`; another action's card → `link/other-card` (the action's `v3_id` names a request whose `v3-card` step is not this action's); non-awaiting → `link/not-awaiting`; only `/surface/confirm/vr-<16 hex>` → `link/malformed-id`, `link/well-formed-id` and the `card.js` allowlist rows (absolute, scheme-relative, userinfo, query, fragment, traversal, other routes, objects with `toString`).

### 5.3 Equivalence and must-live

| Id | Alone | With its sibling | Why it is equivalent alone |
|---|---|---|---|
| `s10d-exp-v3id` | SURVIVED | `double-exp-v3id-receipt` at `card-request`; `double-exp-v3id-link` at `relinked` | the step's receipt (which carries the request id) and `s.identity = v3_id` both pin the card the action links |
| `s10d-exp-card-link` | SURVIVED | `double-exp-v3id-link` at `relinked` | `v3_id = card.Request` and the receipt's request id pin the same identity |
| `s10d-link-found` | SURVIVED | `double-link-found-bytes` at `not-issued` | an absent row has no bytes, so the bytes compare refuses |
| `s10d-link-v3-err` | SURVIVED | `double-link-err-bytes` (err + found + bytes) at `row-unreadable` | an unreadable row is reported absent with no bytes |
| `s10d-exp-kind` | must-live | — | schema CHECK `v3_id IS NULL OR kind = 'finish'` with `s.identity = v3_id` |
| `s10d-link-card-err` | must-live | — | a failed card read leaves the zero card, which fails both `now < card.ExpiresAt` (0) and the id pattern (""); two independent guards, so no single sibling proves it |

### 5.4 Existing tests and helpers edited

| Test / helper | Change | Strength |
|---|---|---|
| `TestNextOperatorFinishCard/awaiting-expired` (`host/store/operator_finish_card_test.go`) | expects the expired card offered (N1, for its expiry); four new rows `awaiting-expired-relinked`, `-card-owner`, `-not-awaiting`, `-reserved` | product change; each guard of the new disjunct pinned |
| `TestOperatorFinishPushReservation/admitted-once` (`operator_finish_push_test.go`) | at `ExpiresAt` the unreserved card is offered (for expiry); after the reservation it is offered neither at `CreatedAt+20` nor at `ExpiresAt` | product change plus one more assertion; the reservation's own `expired` row is unchanged |
| `card/restart-expired` (`operator_finish_issue_test.go`) | was "nothing selected, nothing written"; now the expiry row (`finishRechecks.expiry`): the transition, no re-put, both status lines, QUICKSTART, released episode, never re-offered; the action is restored after | stronger (it still proves no V3 row is re-put) |
| `readback/expired` (`operator_finish_readback_test.go`) | same, for a confirmed card | stronger (it still proves no read-back or reservation) |
| `readback/once` neighbour | new `readback/reserved-not-expired` beside it | added |
| `TestOperatorFinishRouteWorker` (`operator_finish_route_test.go`) | the object proxy narrows from any `GET /v1/objects/*` to a GET of the two named objects; `finishRechecks` gains `objects`, `objectReads`, `proxied` | stronger (N4: the S10c relaxation is removed) |
| `TestOperatorCardLinkAllowlist`, `TestOperatorCardStatusDisconnected` (`host/surfacepage/operator_test.go`) | confirm-link allowlist and refresh rows appended | added |
| none deleted | — | — |

### 5.5 Stem selectors and asset inventories

`selectors.sh` (§6) holds every list. For each touched file, the tests in its package whose file stem matches, plus every test that reads `docs/QUICKSTART.md`, the operator card's assets or its status:

| Touched file | Stem-matched and asset tests |
|---|---|
| `cmd/ailang-worldd/operator_finish_card.go` | `TestOperatorFinishVerbArgv`, `TestOperatorFinishBodyChecks` (`CMD_ADDED`) |
| `cmd/ailang-worldd/operator_finish_runner.go` | `TestOperatorFinishReadiness` (`CMD_ADDED`) |
| new `operator_finish_expiry_test.go`, `operator_finish_link_test.go`; `operator_finish_issue_test.go`, `operator_finish_readback_test.go`, `operator_finish_route_test.go` | helpers and rows of `TestOperatorFinishRouteWorker` (`CMD_ROUTE`) |
| `docs/QUICKSTART.md` | cmd `CMD_QUICKSTART` (15 tests) and daemon `DAEMON_QUICKSTART` (7 tests) in `accept.sh outside`; whole `host/surfacepage` (`app_test.go` reads QUICKSTART); `host/broker` (`exec_quickstart_test.go`) and `host/appmanifest` whole in the commit guards. The row-271 reds stay skipped; the load-sensitive `TestOperatorFilesReconcile` and `TestOperatorWorktreeWindow` are run once (§4) |
| `host/store/operator_finish_card.go` | `TestOperatorFinishCardLink`, `TestOperatorFinishLinkedCard`, `TestOperatorFinishLinkedCardSchema9`, `TestNextOperatorFinishCard`, `TestPutLinkedVerbRequest`, `TestOperatorFinishCompletedLaunch`, `TestOperatorFinishPushReservation`, new `TestOperatorFinishCardExpiry` (`STORE_ADDED`); the PutVerbRequest stems `STORE_STEM` |
| `host/daemon/surface_operator_read.go` | no `surface_operator_read_test.go`; every `surface_operator*_test.go` test: `TestOperatorFinishAdmission`, `TestOperatorFinishLinkedCard`, `TestOperatorCardAssets`, `TestOperatorConfirmHTTP`, `TestOperatorConfirmProjection`, `TestOperatorConfirmationAdmissionNeighbours`, `TestOperatorReviewRefusesForgedCatalogue`, `TestOperatorReplayConflicts`, `TestOperatorLinksProjection` (`DAEMON_STEM`), and the load-sensitive `TestOperatorAdmissionHTTP` (`DAEMON_LOAD`, run once, §4) |
| `host/surfacepage/operator/card.js` | `TestOperatorCardStatusDisconnected`, `TestOperatorCardLinkAllowlist` (`SURFACE_STEM`), whole `host/surfacepage`, daemon `TestOperatorCardAssets` (served-bytes equality and headers), and `TestOperatorStartWalkthroughInChrome` (executes it in Chrome, §1.3) |

No golden or pinned asset hash covers `card.js` or the card page (§1.5); `TestOperatorCardAssets` follows the embedded bytes.

### 5.6 Named mutation ledger

Ledgers: `$S/final-M2/ledger` (every M1 and M2 id on `st-M2`; `UNEXPECTED 0`, `MUTANT_TREE_RESTORED`, `ALL_DONE`, `final-M2.out`) and `$S/final-M1/ledger` (the M1 ids on `st-M1`; `UNEXPECTED 0`, `MUTANT_TREE_RESTORED`, `ALL_DONE`, `final-M1.out`). Both print `MUTANT_PARSER_CONTROL KILLED SURVIVED WRONG-ROW WRONG-REASON` first (the classifier's firing control); every line has its log (`<id>.log`) beside the ledger.

**70 ids, final verdicts (M2 column; M1 ids on `st-M1` agree):** EQUIVALENT-PROVEN 4, KILLED 60, SURVIVED 4, SURVIVED(must-live) 2. No survivor is unexplained: every SURVIVED id is the measured-alone half of an EQUIVALENT-PROVEN multi-mutant (§5.3), and both must-live controls survived. **0 INSTRUMENT-FAILURE** in the final ledgers. Preliminary runs (`$S/named-M1-run1`, `$S/named-M2-run1`, superseded) had seven compile-failing mutants (`INSTRUMENT-FAILURE`: edits that left `err`, `found` or the `slices` import unused); each was rewritten to compile (`(err == nil || true)`, `(found || true)`) and is measured above. The JS mutants are killed by `node` executing the served `card.js` bytes (`runOperatorScript`, `host/surfacepage/operator_test.go:19`); their Chrome execution on a finish card is S10e's (§8). The S10c ledger (69 ids) was not re-run: S10d's only edits inside S10c code are the dispatch branch before the V3 read and the status blocks, and every S10c row passes on both stages (`accept.sh outside`). **PENDING — controller may re-run:** `/bin/bash $HOME/.ailang/state/world-iter454/plan-scratch/named-mutants.sh $S/st-M2 $S/s10c-ids-on-M2 M2` (iteration 454's tools; an anchor S10d moved reports `INSTRUMENT-FAILURE`, never a verdict).

| Exact id | Source anchor | Named test · required subtest | Kind | M1 stage | M2 stage |
|---|---|---|---|---|---|
| `s10d-sel-expired` | `host/store/operator_finish_card.go:169` | `TestNextOperatorFinishCard` · `awaiting-expired` | kill | KILLED | KILLED |
| `s10d-sel-expired-cmd` | `host/store/operator_finish_card.go:169` | `TestOperatorFinishRouteWorker` · `card/restart-expired` | kill | KILLED | KILLED |
| `s10d-sel-boundary` | `host/store/operator_finish_card.go:169` | `TestNextOperatorFinishCard` · `awaiting-expired` | kill | KILLED | KILLED |
| `s10d-sel-link` | `host/store/operator_finish_card.go:169` | `TestNextOperatorFinishCard` · `awaiting-expired-relinked` | kill | KILLED | KILLED |
| `s10d-sel-card-owner` | `host/store/operator_finish_card.go:169` | `TestNextOperatorFinishCard` · `awaiting-expired-card-owner` | kill | KILLED | KILLED |
| `s10d-sel-push` | `host/store/operator_finish_card.go:169` | `TestNextOperatorFinishCard` · `awaiting-expired-reserved` | kill | KILLED | KILLED |
| `s10d-sel-push-cmd` | `host/store/operator_finish_card.go:169` | `TestOperatorFinishRouteWorker` · `readback/reserved-not-expired` | kill | KILLED | KILLED |
| `s10d-sel-state` | `host/store/operator_finish_card.go:167` | `TestNextOperatorFinishCard` · `awaiting-expired-not-awaiting` | kill | KILLED | KILLED |
| `s10d-exp-fresh` | `host/store/operator_finish_card.go:185` | `TestOperatorFinishCardExpiry` · `fresh` | kill | KILLED | KILLED |
| `s10d-exp-boundary` | `host/store/operator_finish_card.go:185` | `TestOperatorFinishRouteWorker` · `card/restart-expired` | kill | KILLED | KILLED |
| `s10d-exp-no-owner` | `host/store/operator_finish_card.go:185` | `TestOperatorFinishCardExpiry` · `no-owner` | kill | KILLED | KILLED |
| `s10d-exp-gen` | `host/store/operator_finish_card.go:193` | `TestOperatorFinishCardExpiry` · `generation` | kill | KILLED | KILLED |
| `s10d-exp-digest` | `host/store/operator_finish_card.go:193` | `TestOperatorFinishCardExpiry` · `digest-cas` | kill | KILLED | KILLED |
| `s10d-exp-owner` | `host/store/operator_finish_card.go:193` | `TestOperatorFinishCardExpiry` · `owner` | kill | KILLED | KILLED |
| `s10d-exp-state` | `host/store/operator_finish_card.go:193` | `TestOperatorFinishCardExpiry` · `not-awaiting` | kill | KILLED | KILLED |
| `s10d-exp-kind` | `host/store/operator_finish_card.go:193` | `TestOperatorFinishCardExpiry` | live | SURVIVED(must-live) | SURVIVED(must-live) |
| `s10d-exp-v3id` | `host/store/operator_finish_card.go:193` | `TestOperatorFinishCardExpiry` · `card-request` | equivalent-single | SURVIVED | SURVIVED |
| `s10d-exp-receipt` | `host/store/operator_finish_card.go:195` | `TestOperatorFinishCardExpiry` · `card-receipt` | kill | KILLED | KILLED |
| `s10d-exp-card-owner` | `host/store/operator_finish_card.go:195` | `TestOperatorFinishCardExpiry` · `card-owner` | kill | KILLED | KILLED |
| `s10d-exp-card-link` | `host/store/operator_finish_card.go:195` | `TestOperatorFinishCardExpiry` · `relinked` | equivalent-single | SURVIVED | SURVIVED |
| `double-exp-v3id-receipt` | `host/store/operator_finish_card.go:193` | `TestOperatorFinishCardExpiry` · `card-request` | multi: `s10d-exp-v3id` + `s10d-exp-receipt` | EQUIVALENT-PROVEN | EQUIVALENT-PROVEN |
| `double-exp-v3id-link` | `host/store/operator_finish_card.go:193` | `TestOperatorFinishCardExpiry` · `relinked` | multi: `s10d-exp-v3id` + `s10d-exp-card-link` | EQUIVALENT-PROVEN | EQUIVALENT-PROVEN |
| `s10d-exp-push` | `host/store/operator_finish_card.go:196` | `TestOperatorFinishCardExpiry` · `reserved` | kill | KILLED | KILLED |
| `s10d-exp-terminal` | `host/store/operator_finish_card.go:197` | `TestOperatorFinishCardExpiry` · `expired-confirmed` | kill | KILLED | KILLED |
| `s10d-exp-advance` | `host/store/operator_finish_card.go:192` | `TestOperatorFinishCardExpiry` · `expired-pending` | kill | KILLED | KILLED |
| `s10d-exp-advance-cmd` | `host/store/operator_finish_card.go:192` | `TestOperatorFinishRouteWorker` · `readback/expired` | kill | KILLED | KILLED |
| `s10d-exp-release` | `host/store/operator_finish_card.go:192` | `TestOperatorFinishCardExpiry` · `expired-confirmed` | kill | KILLED | KILLED |
| `s10d-run-branch` | `cmd/ailang-worldd/operator_finish_card.go:84` | `TestOperatorFinishRouteWorker` · `card/restart-expired` | kill | KILLED | KILLED |
| `s10d-run-branch-confirmed` | `cmd/ailang-worldd/operator_finish_card.go:84` | `TestOperatorFinishRouteWorker` · `readback/expired` | kill | KILLED | KILLED |
| `s10d-run-boundary` | `cmd/ailang-worldd/operator_finish_card.go:84` | `TestOperatorFinishRouteWorker` · `readback/expired-pending` | kill | KILLED | KILLED |
| `s10d-run-owner` | `cmd/ailang-worldd/operator_finish_card.go:85` | `TestOperatorFinishRouteWorker` · `readback/expired` | kill | KILLED | KILLED |
| `s10d-run-live` | `cmd/ailang-worldd/operator_finish_card.go:236` | `TestOperatorFinishRouteWorker` · `readback/expired-live-owner` | kill | KILLED | KILLED |
| `s10d-cli-state` | `cmd/ailang-worldd/operator_finish_runner.go:388` | `TestOperatorFinishRouteWorker` · `readback/expired` | kill | KILLED | KILLED |
| `s10d-cli-projected` | `cmd/ailang-worldd/operator_finish_runner.go:389` | `TestOperatorFinishRouteWorker` · `readback/expired` | kill | KILLED | KILLED |
| `s10d-cli-push` | `cmd/ailang-worldd/operator_finish_runner.go:389` | `TestOperatorFinishRouteWorker` · `readback/reserved-not-expired` | kill | KILLED | KILLED |
| `s10d-cli-card-err` | `cmd/ailang-worldd/operator_finish_runner.go:391` | `TestOperatorFinishRouteWorker` · `readback/status-unreadable-card` | kill | KILLED | KILLED |
| `s10d-cli-boundary` | `cmd/ailang-worldd/operator_finish_runner.go:391` | `TestOperatorFinishRouteWorker` · `readback/expired` | kill | KILLED | KILLED |
| `s10d-cli-line` | `cmd/ailang-worldd/operator_finish_runner.go:393` | `TestOperatorFinishRouteWorker` · `card/restart-expired` | kill | KILLED | KILLED |
| `s10d-daemon-read` | `host/daemon/surface_operator_read.go:130` | `TestOperatorFinishRouteWorker` · `readback/expired` | kill | KILLED | KILLED |
| `s10d-daemon-state` | `host/daemon/surface_operator_read.go:137` | `TestOperatorFinishRouteWorker` · `readback/expired` | kill | KILLED | KILLED |
| `s10d-daemon-projected` | `host/daemon/surface_operator_read.go:138` | `TestOperatorFinishRouteWorker` · `readback/expired` | kill | KILLED | KILLED |
| `s10d-daemon-push` | `host/daemon/surface_operator_read.go:138` | `TestOperatorFinishRouteWorker` · `readback/reserved-not-expired` | kill | KILLED | KILLED |
| `s10d-daemon-card-err` | `host/daemon/surface_operator_read.go:140` | `TestOperatorFinishRouteWorker` · `readback/status-unreadable-card` | kill | KILLED | KILLED |
| `s10d-daemon-boundary` | `host/daemon/surface_operator_read.go:140` | `TestOperatorFinishRouteWorker` · `readback/expired-pending` | kill | KILLED | KILLED |
| `s10d-daemon-line` | `host/daemon/surface_operator_read.go:162` | `TestOperatorFinishRouteWorker` · `card/restart-expired` | kill | KILLED | KILLED |
| `s10d-n4-method` | `cmd/ailang-worldd/operator_finish_route_test.go:123` | `TestOperatorFinishRouteWorker` · `readback/objects-narrow` | kill | KILLED | KILLED |
| `s10d-n4-path` | `cmd/ailang-worldd/operator_finish_route_test.go:123` | `TestOperatorFinishRouteWorker` · `readback/objects-narrow` | kill | KILLED | KILLED |
| `s10d-link-set` | `host/daemon/surface_operator_read.go:145` | `TestOperatorFinishRouteWorker` · `link/issued` | kill | SKIPPED | KILLED |
| `s10d-link-fresh` | `host/daemon/surface_operator_read.go:142` | `TestOperatorFinishRouteWorker` · `link/expired` | kill | SKIPPED | KILLED |
| `s10d-link-boundary` | `host/daemon/surface_operator_read.go:142` | `TestOperatorFinishRouteWorker` · `link/expired` | kill | SKIPPED | KILLED |
| `s10d-link-last-second` | `host/daemon/surface_operator_read.go:142` | `TestOperatorFinishRouteWorker` · `link/last-second` | kill | SKIPPED | KILLED |
| `s10d-link-pattern` | `host/daemon/surface_operator_read.go:142` | `TestOperatorFinishRouteWorker` · `link/malformed-id` | kill | SKIPPED | KILLED |
| `s10d-link-card-err` | `host/daemon/surface_operator_read.go:142` | `TestOperatorFinishRouteWorker` · `link/other-card` | live | SKIPPED | SURVIVED(must-live) |
| `s10d-link-v3-err` | `host/daemon/surface_operator_read.go:144` | `TestOperatorFinishRouteWorker` · `link/row-unreadable` | equivalent-single | SKIPPED | SURVIVED |
| `s10d-link-found` | `host/daemon/surface_operator_read.go:144` | `TestOperatorFinishRouteWorker` · `link/not-issued` | equivalent-single | SKIPPED | SURVIVED |
| `s10d-link-pending` | `host/daemon/surface_operator_read.go:144` | `TestOperatorFinishRouteWorker` · `link/row-superseded` | kill | SKIPPED | KILLED |
| `s10d-link-pending-consumed` | `host/daemon/surface_operator_read.go:144` | `TestOperatorFinishRouteWorker` · `link/consumed` | kill | SKIPPED | KILLED |
| `s10d-link-bytes` | `host/daemon/surface_operator_read.go:144` | `TestOperatorFinishRouteWorker` · `link/row-bytes` | kill | SKIPPED | KILLED |
| `double-link-found-bytes` | `host/daemon/surface_operator_read.go:144` | `TestOperatorFinishRouteWorker` · `link/not-issued` | multi (one combined edit): `s10d-link-found` + `s10d-link-bytes` | SKIPPED | EQUIVALENT-PROVEN |
| `double-link-err-bytes` | `host/daemon/surface_operator_read.go:144` | `TestOperatorFinishRouteWorker` · `link/row-unreadable` | multi (one combined edit): `s10d-link-v3-err` + `s10d-link-found` + `s10d-link-bytes` | SKIPPED | EQUIVALENT-PROVEN |
| `s10d-tpl-href` | `host/daemon/surface_operator_read.go:84` | `TestOperatorFinishRouteWorker` · `link/issued` | kill | SKIPPED | KILLED |
| `s10d-tpl-hidden` | `host/daemon/surface_operator_read.go:84` | `TestOperatorFinishRouteWorker` · `link/not-issued` | kill | SKIPPED | KILLED |
| `s10d-js-start` | `host/surfacepage/operator/card.js:7` | `TestOperatorCardLinkAllowlist` | kill | SKIPPED | KILLED |
| `s10d-js-end` | `host/surfacepage/operator/card.js:7` | `TestOperatorCardLinkAllowlist` | kill | SKIPPED | KILLED |
| `s10d-js-hex` | `host/surfacepage/operator/card.js:7` | `TestOperatorCardLinkAllowlist` | kill | SKIPPED | KILLED |
| `s10d-js-typeof` | `host/surfacepage/operator/card.js:18` | `TestOperatorCardLinkAllowlist` | kill | SKIPPED | KILLED |
| `s10d-js-unfiltered` | `host/surfacepage/operator/card.js:19` | `TestOperatorCardLinkAllowlist` | kill | SKIPPED | KILLED |
| `s10d-js-hidden` | `host/surfacepage/operator/card.js:70` | `TestOperatorCardStatusDisconnected` | kill | SKIPPED | KILLED |
| `s10d-js-href` | `host/surfacepage/operator/card.js:71` | `TestOperatorCardStatusDisconnected` | kill | SKIPPED | KILLED |
| `s10d-js-remove` | `host/surfacepage/operator/card.js:72` | `TestOperatorCardStatusDisconnected` | kill | SKIPPED | KILLED |

## 6. Files, guards and gate scripts

| File | M1 | M2 |
|---|---|---|
| `host/store/operator_finish_card.go` | the selector's expiry disjunct; `ExpireOperatorFinishCard` | — |
| `cmd/ailang-worldd/operator_finish_card.go` | the expiry dispatch in `issueFinishCard`; `expireFinishCard` | — |
| `cmd/ailang-worldd/operator_finish_runner.go` | `finish-status`'s expired line | — |
| `host/daemon/surface_operator_read.go` | the action status's expired line (and its journal read for an expired action) | `confirmHref`; the card's `#operator-confirm` anchor |
| `host/surfacepage/operator/card.js` | — | the confirm-link allowlist and refresh |
| `docs/QUICKSTART.md` | the expiry paragraph and fixture line | the link sentence |
| tests | new `cmd/ailang-worldd/operator_finish_expiry_test.go`, `host/store/operator_finish_expiry_test.go`; `operator_finish_issue_test.go`, `operator_finish_readback_test.go`, `operator_finish_route_test.go`, `host/store/operator_finish_card_test.go`, `operator_finish_push_test.go` | new `cmd/ailang-worldd/operator_finish_link_test.go`; `operator_finish_issue_test.go`, `operator_finish_readback_test.go`, `host/surfacepage/operator_test.go` |

Guards on every gate leg: whole `host/verifygate` and the broker subprocess-site test (`outside.sh` `guards`); at commit time `commit-guards.sh` runs `go test -count=1 -timeout 20m ./host/verifygate/ ./host/broker/` (TEXT fail set against `$STATE/base`), the subprocess-site test by name, and `scripts/semantic_share.sh --check` plus `scripts/test_semantic_share.sh` on the committed worktree.

````bash env.sh
STATE="$HOME/.ailang/state/world-iter455"
S="$STATE/plan-scratch"
B=1d7191eab9d9e847a5bae75285a80f8cff1e482a
export STATE
export AILANG_BIN="$HOME/.pinned-ailang/ailang" WORLD_REQUIRE_SSH_KEYGEN=1
export WORLD_EXEC_NODE=/opt/homebrew/bin/node WORLD_TOOL_AILANG_BIN="$HOME/.pinned-ailang-tools/v0.54.15/ailang"
export GOPROXY=off GIT_OPTIONAL_LOCKS=0
unset GOFLAGS WORLD_PASSKEY_RECORD_DIR WORLD_CHROME WORLD_REQUIRE_PASSKEY_BROWSER
````

````bash selectors.sh
# Exact selection fragments for iteration 455 (row 243 V4 S10d). Selectors may be combined with |.
CMD_SKIP='^(TestCLIAgainstSeToolsDaemon|TestCLINoGenesisIsNoWorldHead|TestDemoSeedApprovalPacket|TestDemoSeedEndToEnd|TestDemoSeedManifestReferences|TestDemoSeedProofStage|TestDemoSeedReadTestCheck|TestDemoSeedRejectsToolReportRefusals|TestDemoSeedRosterKindMismatchRefuses|TestDemoSeedWhyNamedLinks|TestMarketingStillRoutes)$'
# The route worker drives issuance (S10b), the read-back (S10c), the expiry rows (S10d M1) and the
# confirm-link rows (S10d M2).
CMD_ROUTE='TestOperatorFinishRouteWorker'
# Stem tests of the touched cmd files: operator_finish_card (VerbArgv, BodyChecks), operator_finish_runner
# (Readiness); the new expiry and link test files are helpers of TestOperatorFinishRouteWorker.
CMD_ADDED='TestOperatorFinishVerbArgv|TestOperatorFinishBodyChecks|TestOperatorFinishReadiness'
CMD_STEM='TestOperatorFinishAuth|TestOperatorFinishAuthInstall|TestOperatorFinishToolPins|TestOperatorServiceFence|TestOperatorServiceOwnership|TestRunnerPathRefusalClasses|TestOperatorServiceConfig|TestOperatorServicePair|TestOperatorServiceUpgradePairFence|TestOperatorServiceCancelConfirmation|TestOperatorRunnerKernelLock|TestOperatorServiceWriteScope|TestOperatorServiceEnvironment|TestOperatorStatusDisconnected|TestOperatorFlagParity|TestOperatorParsesLikeTheCLI|TestOperatorFinishPrep|TestOperatorCommitReconcile|TestOperatorCommitFailed|TestOperatorFinishChecks|TestOperatorFinishPrepExpiry|TestOperatorFinishJournalOnce|TestReadBackFinishDecision'
# Every cmd test that reads docs/QUICKSTART.md and needs no real-binary e2e (the row-271 reds and the
# load-sensitive TestOperatorFilesReconcile/TestOperatorWorktreeWindow are run once, see the plan §5.5).
CMD_QUICKSTART='TestProfileInitQuickstartLineMatchesTheCLI|TestQuickstartAttendedStepsBoxMatchesSection9|TestQuickstartRunnerMintRecovery|TestQuickstartSection9FlagsMatchTheCLI|TestQuickstartSection10FlagsMatchTheCLI|TestQuickstartSection11FlagsMatchTheCLI|TestQuickstartSection18CardMatchesThePage|TestQuickstartSection18FlagsMatchTheCLI|TestQuickstartSection19MatchesTheBar|TestQuickstartSection20MatchesTheFinishFlag|TestQuickstartSection22RunsVerbatim|TestQuickstartServiceSectionMatchesTheCLIHelp|TestServeExecFlagsReachTheDaemonConfig|TestWhoamiServiceMessages|TestFinishPromptIsTheGolden'
CMD_CHROME_STEM='TestOperatorFakePresetEligibility'
CMD_CHROME='TestOperatorStartWalkthroughInChrome'
CLI_GUARDS='TestCLICredentialWriterSites|TestSessionRootBudgets|TestOperatorProductionDeadlines'
# The new expiry test, the changed selector and reservation tests, and every operator_finish_card stem.
STORE_ADDED='TestOperatorFinishCardExpiry|TestOperatorFinishPushReservation|TestNextOperatorFinishCard|TestOperatorFinishCardLink|TestOperatorFinishLinkedCard|TestOperatorFinishLinkedCardSchema9|TestPutLinkedVerbRequest|TestOperatorFinishCompletedLaunch'
STORE_STEM='TestCredentialsSchema9VerbRequests|TestConsumeVerbRequest|TestVerbRequestExpiryBoundary|TestPutVerbRequestSupersedes|TestPutVerbRequestGrammarCapPrune|TestVerbRequestsChecks'
STORE_GUARDS='TestProductionContextRoots|TestProductionGoSurface|TestCredentialsMethodsRequireADeadline|TestNoNewDeadlineFreeStoreReads|TestStoreDeadlineGuardDynamic|TestOperatorClaimRace|TestOperatorSchema10|TestOperatorSchema10Constraints|TestOperatorStepGuards'
DAEMON_ADDED='TestOperatorFinishLinkedCard'
# Every surface_operator*_test.go test (the card, its served asset and its status) except the
# load-sensitive TestOperatorAdmissionHTTP (DAEMON_LOAD, run once outside), and the V3 confirm route.
DAEMON_STEM='TestOperatorReviewRefusesForgedCatalogue|TestOperatorReplayConflicts|TestOperatorLinksProjection|TestOperatorFinishAdmission|TestOperatorCardAssets|TestOperatorConfirmHTTP|TestOperatorConfirmProjection|TestOperatorConfirmationAdmissionNeighbours|TestConfirmPOSTGuards|TestConfirmPOSTRefusesBeforeAnyWrite|TestConfirmPOSTConfirms|TestConfirmPOSTRefusedAtC15|TestConsumeRefusalOperands'
DAEMON_LOAD='TestOperatorAdmissionHTTP'
# card.js (M2): its executing tests (node on the served bytes) and every surfacepage test that reads
# QUICKSTART or the operator scripts; accept.sh runs the whole host/surfacepage package.
SURFACE_STEM='TestOperatorCardStatusDisconnected|TestOperatorCardLinkAllowlist'
DAEMON_QUICKSTART='TestAGUIQuickstartControl|TestMCPQuickstartPayloadsVerbatim|TestQuickstartDecisionPacketSection|TestCommitBudgetAndUncertainReconcile|TestExecStartupRefusalTable|TestWorkspaceExecEpisodeSelectsItsProfile|TestWorkspacePackageCacheCoversLock'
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
case "$M" in M1|M2) ;; *) exit 2;; esac
root=${REHEARSAL_ROOT:-"$S"}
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
# The whole host/surfacepage package (seconds): every test that reads card.js, app.js or QUICKSTART.
whole_surface() {
  local rc=0 started; started=$(date +%s)
  (cd "$T" && python3 "$TOOLS/bounded.py" 600 go test -count=1 -timeout 8m ./host/surfacepage/) > "$L/surface-whole.raw" 2>&1 || rc=$?
  if [ "$rc" -eq 0 ]; then note "LEG surface-whole OK $(( $(date +%s)-started ))s"; else note "LEG surface-whole FAILED ($L/surface-whole.raw)"; result=1; fi
}
compile() {
  local rc=0
  (cd "$T" && go test -count=1 -run '^$' ./cmd/ailang-worldd/ ./host/store/ ./host/daemon/ ./host/surfacepage/) > "$L/compile.raw" 2>&1 || rc=$?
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
    named cmd-focused cmd/ailang-worldd "$CMD_ROUTE|$CMD_ADDED|TestOperatorFinishAuth" "$T"
    named store-focused host/store "$STORE_ADDED|$STORE_STEM|$STORE_GUARDS" "$T"
    named daemon-focused host/daemon "$DAEMON_ADDED|$DAEMON_STEM" "$T"
    named surface-focused host/surfacepage "$SURFACE_STEM" "$T"
    ;;
  outside)
    compile
    named cmd-focused cmd/ailang-worldd "$CMD_ROUTE|$CMD_ADDED|$CMD_STEM|$CMD_QUICKSTART|$CMD_CHROME_STEM|$CLI_GUARDS" "$T"
    named store-focused host/store "$STORE_ADDED|$STORE_STEM|$STORE_GUARDS" "$T"
    named daemon-focused host/daemon "$DAEMON_ADDED|$DAEMON_STEM|$DAEMON_QUICKSTART|$DAEMON_GUARDS" "$T"
    named surface-focused host/surfacepage "$SURFACE_STEM" "$T"
    whole_surface
    ;;
  outside-race)
    budget cmd/ailang-worldd "$CMD_ROUTE|$CMD_ADDED|TestOperatorFinishAuth" 15 -skip "$CMD_SKIP"
    budget host/daemon "$DAEMON_ADDED|$DAEMON_STEM" 12
    named store-race host/store "$STORE_ADDED|$STORE_STEM" "$T" -race
    ;;
  outside-1777)
    mkdir -m 1777 "$L/t1777" && mkdir -m 0700 "$L/t1777/inside" || exit 2
    TMPDIR="$L/t1777/inside" named cmd-1777 cmd/ailang-worldd "$CMD_ROUTE|$CMD_ADDED|TestOperatorFinishAuth" "$T"
    TMPDIR="$L/t1777/inside" named store-1777 host/store "$STORE_ADDED" "$T"
    TMPDIR="$L/t1777/inside" named daemon-1777 host/daemon "$DAEMON_ADDED|TestOperatorCardAssets" "$T"
    TMPDIR="$L/t1777/inside" named surface-1777 host/surfacepage "$SURFACE_STEM" "$T"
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
    # Paired readings (rule 7): base tree then stage, CHROME_READINGS times (default 3); decide on
    # the paired pass rate, never on one reading. The stage leg also runs the stem test.
    export WORLD_CHROME="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" WORLD_REQUIRE_PASSKEY_BROWSER=1
    n=${CHROME_READINGS:-3} i=1 bp=0 sp=0
    while [ "$i" -le "$n" ]; do
      whole chrome-base-$i 600 cmd/ailang-worldd "$TOOLS/base-tree" -v -timeout 8m -run "^($CMD_CHROME)\$"
      whole chrome-stage-$i 600 cmd/ailang-worldd "$T" -v -timeout 8m -run "^($CMD_CHROME|$CMD_CHROME_STEM)\$"
      for side in base stage; do
        r=$(grep -E -- "^--- (PASS|FAIL): $CMD_CHROME " "$L/chrome-$side-$i.raw" | head -1)
        note "CHROME_READING $side $i ${r:-NO RESULT} load=[$(tail -1 "$L/chrome-$side-$i.load" | sed 's/.*averages: //')]"
      done
      grep -Fq -- "--- PASS: $CMD_CHROME (" "$L/chrome-base-$i.raw" && bp=$((bp + 1))
      grep -Fq -- "--- PASS: $CMD_CHROME (" "$L/chrome-stage-$i.raw" && sp=$((sp + 1))
      grep -Fq -- "--- PASS: $CMD_CHROME_STEM (" "$L/chrome-stage-$i.raw" || issue=1
      i=$((i + 1))
    done
    note "CHROME_PAIRED base=$bp/$n stage=$sp/$n"
    [ "$sp" -ge $((bp - 1)) ] && [ "$sp" -ge 1 ] || issue=1
    unset WORLD_CHROME WORLD_REQUIRE_PASSKEY_BROWSER
    if [ "${OUTSIDE_SKIP_GUARDS:-0}" = 1 ]; then note "LEG guards SKIPPED (OUTSIDE_SKIP_GUARDS=1; run by focused)"; else guards; fi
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
# snapshot.sh TREE M1|M2. Cumulative snapshot of every file added or changed since the base export
# (repo-relative), plus DELETED, STATUS and MANIFEST.sha256. The two plan files and .git are
# excluded; a milestone with no docs/, app/ or cmd/ change is fine. SNAP_BASE overrides the base
# export and SNAP_PARENT overrides $STATE/snap (rehearsal). SNAPSHOT_OK <M> last.
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
T=$(cd "$1" && pwd -P) || exit 2
M=$2
case "$M" in M1|M2) ;; *) exit 2;; esac
BASE=${SNAP_BASE:-"$TOOLS/base-tree"}
[ -d "$BASE/cmd" ] || { echo "no base export $BASE"; exit 2; }
D="${SNAP_PARENT:-$STATE/snap}/$M"
rm -rf "$D" && mkdir -p "$D" || exit 2
PLAN1=design_docs/planned/w-world-address-bar-verbs-v4s10d-sprint-plan.md
PLAN2=design_docs/planned/sprint_w-world-address-bar-verbs-v4s10d.json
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
# positive control, plus production test-hook lines and the subprocess and context-root site
# inventory. CALLER_CENSUS_OK last.
set -u
B=$(cd "$1" && pwd -P) || exit 2
H=$(cd "$2" && pwd -P) || exit 2
M=$3
case "$M" in M1|M2) ;; *) exit 2;; esac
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
# Base 1d7191ea is S10c's head (merge 0c1e09e3 plus the iteration-454 record). M1 adds the expiry
# transition (one runner writer, expireFinishCard, through runnerWrite and liveRunner) and the two
# status reads of the frozen card (finish-status and the daemon's action status). M2 adds the
# confirm link: one ConfirmHref writer, its template reader and one V3 row read in the daemon.
if [ "$M" = M1 ]; then m2=0; else m2=1; fi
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
row v3-put '\.PutVerbRequest\(' 2 2
row v3-consume '\.ConsumeVerbRequest\b' 1 1
row card-live-read '\.OperatorCardLive\(' 1 1
row card-live-guard 'operatorCardLive\(' 3 3
row card-link '\.LinkOperatorFinishCard\(' 1 1
row card-read '\.OperatorFinishCard\(' 2 4
row card-select '\.NextOperatorFinishCard\(' 1 1
row finish-select '\.NextOperatorFinish\(' 1 1
row label-probe-site '"label", "list"' 2 2
row auth-prepare '\.prepare\(ctx\)' 2 2
row reusable-approval 'finishReusableApproval\(' 1 1
row poll-verb 'pollVerbRequest\(' 2 2
row recheck-verb 'authority\.RecheckVerb\(' 1 1
row decision-read-back 'readBackFinishDecision\(' 2 2
row live-runner 'liveRunner\(' 3 4
row push-reservation '\.ReserveOperatorFinishPush\(' 1 1
row read-back-turn 'readBackFinishCard\(' 1 1
row pre-dispatch-fence 'finishPreDispatchFence\(' 1 1
row cancel-unstarted '\.CancelUnstartedOperatorAction\(' 1 1
row card-expiry '\.ExpireOperatorFinishCard\(' 0 1
row expiry-turn 'expireFinishCard\(' 0 1
row verb-request-read '\.VerbRequest\(ctx' 4 $((4 + m2))
row confirm-href-writer '\.ConfirmHref = ' 0 "$m2"
row confirm-href-template '\.Status\.ConfirmHref' 0 "$m2"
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
# TREE LOGDIR M1|M2 [IDFILE]. Runs every named mutant of milestone <= M on a private copy of TREE.
# One "<id> KILLED|SURVIVED|EQUIVALENT-PROVEN|SKIPPED|INSTRUMENT-FAILURE|... <test>" line per id,
# each also appended to LOGDIR/ledger, then UNEXPECTED <n>, MUTANT_TREE_RESTORED and ALL_DONE last.
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
T=$(cd "$1" && pwd -P) || exit 2
LOG=$2 M=$3 IDS=${4:-"$TOOLS/named-mutant-ids.txt"}
case "$M" in M1) want='M1|M1-only';; M2) want='M1|M2|M2-only';; *) exit 2;; esac
mkdir -p "$LOG" "$TOOLS/iso" || exit 2
W=$(mktemp -d "$TOOLS/iso/mutant-tree.XXXXXX") || exit 2
cp -R "$T/." "$W/" || exit 2
grep -E "^[^#[:space:]]+[[:space:]]+($want)\$" "$IDS" | awk '{print $1}' > "$LOG/ids"
grep -E '^[^#[:space:]]+[[:space:]]+M[0-9]+(-only)?$' "$IDS" | grep -Ev "[[:space:]]($want)\$" | awk '{print $1" SKIPPED (other milestone)"}' | tee -a "$LOG/ledger"
NO_ALL_DONE=1 python3 "$TOOLS/mutate.py" "$W" "$TOOLS/mutants.json" "$LOG/ids" "$LOG"
rc=$?
(cd "$T" && find . -type f \( -name '*.go' -o -name '*.js' \) | sort | xargs shasum -a 256) > "$LOG/tree.sha" || exit 2
(cd "$W" && find . -type f \( -name '*.go' -o -name '*.js' \) | sort | xargs shasum -a 256) > "$LOG/copy.sha" || exit 2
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
mutant does not compile, or the run timed out). Every line is also written to LOGDIR/ledger."""
import hashlib, json, os, re, subprocess, sys, tempfile
from pathlib import Path

def classify(text, rc, test, sub, expect=""):
    if re.search(r"\[build failed\]|\[setup failed\]|cannot use|undefined:|declared and not used", text):
        return "INSTRUMENT-FAILURE"  # a mutant that does not compile is not a mutant (iteration-454 rule)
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
            good = verdict != "INSTRUMENT-FAILURE"
        label = verdict
        if kind == "live" and verdict == "SURVIVED":
            label = "SURVIVED(must-live)"
        if ("double" in m or "proves" in m) and verdict == "KILLED":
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
  "id": "s10d-sel-expired",
  "milestone": "M1",
  "path": "host/store/operator_finish_card.go",
  "old": "json_extract(s.receipt,'$.expiresAt')<=?)",
  "new": "json_extract(s.receipt,'$.expiresAt')<=? AND 0)",
  "package": "host/store",
  "test": "TestNextOperatorFinishCard",
  "subtest": "awaiting-expired",
  "kind": "kill"
 },
 {
  "id": "s10d-sel-expired-cmd",
  "milestone": "M1",
  "path": "host/store/operator_finish_card.go",
  "old": "json_extract(s.receipt,'$.expiresAt')<=?)",
  "new": "json_extract(s.receipt,'$.expiresAt')<=? AND 0)",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/restart-expired",
  "kind": "kill"
 },
 {
  "id": "s10d-sel-boundary",
  "milestone": "M1",
  "path": "host/store/operator_finish_card.go",
  "old": "json_extract(s.receipt,'$.expiresAt')<=?)",
  "new": "json_extract(s.receipt,'$.expiresAt')<?)",
  "package": "host/store",
  "test": "TestNextOperatorFinishCard",
  "subtest": "awaiting-expired",
  "kind": "kill"
 },
 {
  "id": "s10d-sel-link",
  "milestone": "M1",
  "path": "host/store/operator_finish_card.go",
  "old": "AND s.identity=operator_actions.v3_id AND s.owner=operator_actions.owner AND json_extract(s.receipt,'$.expiresAt')<=?)",
  "new": "AND s.owner=operator_actions.owner AND json_extract(s.receipt,'$.expiresAt')<=?)",
  "package": "host/store",
  "test": "TestNextOperatorFinishCard",
  "subtest": "awaiting-expired-relinked",
  "kind": "kill"
 },
 {
  "id": "s10d-sel-card-owner",
  "milestone": "M1",
  "path": "host/store/operator_finish_card.go",
  "old": "AND s.identity=operator_actions.v3_id AND s.owner=operator_actions.owner AND json_extract(s.receipt,'$.expiresAt')<=?)",
  "new": "AND s.identity=operator_actions.v3_id AND json_extract(s.receipt,'$.expiresAt')<=?)",
  "package": "host/store",
  "test": "TestNextOperatorFinishCard",
  "subtest": "awaiting-expired-card-owner",
  "kind": "kill"
 },
 {
  "id": "s10d-sel-push",
  "milestone": "M1",
  "path": "host/store/operator_finish_card.go",
  "old": "AND json_extract(s.receipt,'$.expiresAt')<=?)\n\t\tAND NOT EXISTS (SELECT 1 FROM operator_action_steps s WHERE s.action_id=operator_actions.id AND s.kind='push'))",
  "new": "AND json_extract(s.receipt,'$.expiresAt')<=?))",
  "package": "host/store",
  "test": "TestNextOperatorFinishCard",
  "subtest": "awaiting-expired-reserved",
  "kind": "kill"
 },
 {
  "id": "s10d-sel-push-cmd",
  "milestone": "M1",
  "path": "host/store/operator_finish_card.go",
  "old": "AND json_extract(s.receipt,'$.expiresAt')<=?)\n\t\tAND NOT EXISTS (SELECT 1 FROM operator_action_steps s WHERE s.action_id=operator_actions.id AND s.kind='push'))",
  "new": "AND json_extract(s.receipt,'$.expiresAt')<=?))",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/reserved-not-expired",
  "kind": "kill"
 },
 {
  "id": "s10d-sel-state",
  "milestone": "M1",
  "path": "host/store/operator_finish_card.go",
  "old": "\t\tOR state='awaiting-pr-confirmation'\n\t\tAND EXISTS (SELECT 1 FROM operator_action_steps s WHERE s.action_id=operator_actions.id AND s.kind='v3-card'\n\t\t\tAND s.identity=operator_actions.v3_id AND s.owner=operator_actions.owner AND json_extract(s.receipt,'$.expiresAt')<=?)",
  "new": "\t\tOR state IN ('awaiting-pr-confirmation','uncertain')\n\t\tAND EXISTS (SELECT 1 FROM operator_action_steps s WHERE s.action_id=operator_actions.id AND s.kind='v3-card'\n\t\t\tAND s.identity=operator_actions.v3_id AND s.owner=operator_actions.owner AND json_extract(s.receipt,'$.expiresAt')<=?)",
  "package": "host/store",
  "test": "TestNextOperatorFinishCard",
  "subtest": "awaiting-expired-not-awaiting",
  "kind": "kill"
 },
 {
  "id": "s10d-exp-fresh",
  "milestone": "M1",
  "path": "host/store/operator_finish_card.go",
  "old": "if owner == \"\" || now < card.ExpiresAt {\n\t\treturn ErrOperatorInput\n\t}\n\treceipt, err := json.Marshal(card)\n\tif err != nil {\n\t\treturn err\n\t}\n\tres, err",
  "new": "if owner == \"\" {\n\t\treturn ErrOperatorInput\n\t}\n\treceipt, err := json.Marshal(card)\n\tif err != nil {\n\t\treturn err\n\t}\n\tres, err",
  "package": "host/store",
  "test": "TestOperatorFinishCardExpiry",
  "subtest": "fresh",
  "kind": "kill"
 },
 {
  "id": "s10d-exp-boundary",
  "milestone": "M1",
  "path": "host/store/operator_finish_card.go",
  "old": "if owner == \"\" || now < card.ExpiresAt {\n\t\treturn ErrOperatorInput\n\t}\n\treceipt, err := json.Marshal(card)\n\tif err != nil {\n\t\treturn err\n\t}\n\tres, err",
  "new": "if owner == \"\" || now <= card.ExpiresAt {\n\t\treturn ErrOperatorInput\n\t}\n\treceipt, err := json.Marshal(card)\n\tif err != nil {\n\t\treturn err\n\t}\n\tres, err",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/restart-expired",
  "kind": "kill"
 },
 {
  "id": "s10d-exp-no-owner",
  "milestone": "M1",
  "path": "host/store/operator_finish_card.go",
  "old": "if owner == \"\" || now < card.ExpiresAt {\n\t\treturn ErrOperatorInput\n\t}\n\treceipt, err := json.Marshal(card)\n\tif err != nil {\n\t\treturn err\n\t}\n\tres, err",
  "new": "if now < card.ExpiresAt {\n\t\treturn ErrOperatorInput\n\t}\n\treceipt, err := json.Marshal(card)\n\tif err != nil {\n\t\treturn err\n\t}\n\tres, err",
  "package": "host/store",
  "test": "TestOperatorFinishCardExpiry",
  "subtest": "no-owner",
  "kind": "kill"
 },
 {
  "id": "s10d-exp-gen",
  "milestone": "M1",
  "path": "host/store/operator_finish_card.go",
  "old": "WHERE id=? AND digest=? AND generation=? AND owner=? AND kind='finish' AND state='awaiting-pr-confirmation' AND v3_id=?",
  "new": "WHERE id=? AND digest=? AND (generation=? OR 1) AND owner=? AND kind='finish' AND state='awaiting-pr-confirmation' AND v3_id=?",
  "package": "host/store",
  "test": "TestOperatorFinishCardExpiry",
  "subtest": "generation",
  "kind": "kill"
 },
 {
  "id": "s10d-exp-digest",
  "milestone": "M1",
  "path": "host/store/operator_finish_card.go",
  "old": "WHERE id=? AND digest=? AND generation=? AND owner=? AND kind='finish' AND state='awaiting-pr-confirmation' AND v3_id=?",
  "new": "WHERE id=? AND (digest=? OR 1) AND generation=? AND owner=? AND kind='finish' AND state='awaiting-pr-confirmation' AND v3_id=?",
  "package": "host/store",
  "test": "TestOperatorFinishCardExpiry",
  "subtest": "digest-cas",
  "kind": "kill"
 },
 {
  "id": "s10d-exp-owner",
  "milestone": "M1",
  "path": "host/store/operator_finish_card.go",
  "old": "WHERE id=? AND digest=? AND generation=? AND owner=? AND kind='finish' AND state='awaiting-pr-confirmation' AND v3_id=?",
  "new": "WHERE id=? AND digest=? AND generation=? AND (owner=? OR 1) AND kind='finish' AND state='awaiting-pr-confirmation' AND v3_id=?",
  "package": "host/store",
  "test": "TestOperatorFinishCardExpiry",
  "subtest": "owner",
  "kind": "kill"
 },
 {
  "id": "s10d-exp-state",
  "milestone": "M1",
  "path": "host/store/operator_finish_card.go",
  "old": "WHERE id=? AND digest=? AND generation=? AND owner=? AND kind='finish' AND state='awaiting-pr-confirmation' AND v3_id=?",
  "new": "WHERE id=? AND digest=? AND generation=? AND owner=? AND kind='finish' AND state IN ('awaiting-pr-confirmation','uncertain') AND v3_id=?",
  "package": "host/store",
  "test": "TestOperatorFinishCardExpiry",
  "subtest": "not-awaiting",
  "kind": "kill"
 },
 {
  "id": "s10d-exp-kind",
  "milestone": "M1",
  "path": "host/store/operator_finish_card.go",
  "old": "WHERE id=? AND digest=? AND generation=? AND owner=? AND kind='finish' AND state='awaiting-pr-confirmation' AND v3_id=?",
  "new": "WHERE id=? AND digest=? AND generation=? AND owner=? AND state='awaiting-pr-confirmation' AND v3_id=?",
  "package": "host/store",
  "test": "TestOperatorFinishCardExpiry",
  "subtest": "",
  "kind": "live"
 },
 {
  "id": "s10d-exp-v3id",
  "milestone": "M1",
  "path": "host/store/operator_finish_card.go",
  "old": "WHERE id=? AND digest=? AND generation=? AND owner=? AND kind='finish' AND state='awaiting-pr-confirmation' AND v3_id=?",
  "new": "WHERE id=? AND digest=? AND generation=? AND owner=? AND kind='finish' AND state='awaiting-pr-confirmation' AND (v3_id=? OR 1)",
  "package": "host/store",
  "test": "TestOperatorFinishCardExpiry",
  "subtest": "card-request",
  "kind": "equivalent-single"
 },
 {
  "id": "s10d-exp-receipt",
  "milestone": "M1",
  "path": "host/store/operator_finish_card.go",
  "old": "\t\t\tAND s.identity=operator_actions.v3_id AND s.owner=operator_actions.owner AND s.receipt=?)",
  "new": "\t\t\tAND s.identity=operator_actions.v3_id AND s.owner=operator_actions.owner AND (s.receipt=? OR 1))",
  "package": "host/store",
  "test": "TestOperatorFinishCardExpiry",
  "subtest": "card-receipt",
  "kind": "kill"
 },
 {
  "id": "s10d-exp-card-owner",
  "milestone": "M1",
  "path": "host/store/operator_finish_card.go",
  "old": "\t\t\tAND s.identity=operator_actions.v3_id AND s.owner=operator_actions.owner AND s.receipt=?)",
  "new": "\t\t\tAND s.identity=operator_actions.v3_id AND (s.owner=operator_actions.owner OR 1) AND s.receipt=?)",
  "package": "host/store",
  "test": "TestOperatorFinishCardExpiry",
  "subtest": "card-owner",
  "kind": "kill"
 },
 {
  "id": "s10d-exp-card-link",
  "milestone": "M1",
  "path": "host/store/operator_finish_card.go",
  "old": "\t\t\tAND s.identity=operator_actions.v3_id AND s.owner=operator_actions.owner AND s.receipt=?)",
  "new": "\t\t\tAND (s.identity=operator_actions.v3_id OR 1) AND s.owner=operator_actions.owner AND s.receipt=?)",
  "package": "host/store",
  "test": "TestOperatorFinishCardExpiry",
  "subtest": "relinked",
  "kind": "equivalent-single"
 },
 {
  "id": "double-exp-v3id-receipt",
  "milestone": "M1",
  "double": [
   "s10d-exp-v3id",
   "s10d-exp-receipt"
  ],
  "package": "host/store",
  "test": "TestOperatorFinishCardExpiry",
  "subtest": "card-request",
  "kind": "kill",
  "anchor": "host/store/operator_finish_card.go"
 },
 {
  "id": "double-exp-v3id-link",
  "milestone": "M1",
  "double": [
   "s10d-exp-v3id",
   "s10d-exp-card-link"
  ],
  "package": "host/store",
  "test": "TestOperatorFinishCardExpiry",
  "subtest": "relinked",
  "kind": "kill",
  "anchor": "host/store/operator_finish_card.go"
 },
 {
  "id": "s10d-exp-push",
  "milestone": "M1",
  "path": "host/store/operator_finish_card.go",
  "old": "\t\tAND NOT EXISTS (SELECT 1 FROM operator_action_steps p WHERE p.action_id=operator_actions.id AND p.kind='push')`,\n\t\tcard.ExpiresAt,",
  "new": "\t\tAND 1`,\n\t\tcard.ExpiresAt,",
  "package": "host/store",
  "test": "TestOperatorFinishCardExpiry",
  "subtest": "reserved",
  "kind": "kill"
 },
 {
  "id": "s10d-exp-terminal",
  "milestone": "M1",
  "path": "host/store/operator_finish_card.go",
  "old": "\t\tcard.ExpiresAt, cas.ID, cas.Digest[:], cas.Generation, owner, card.Request, receipt)",
  "new": "\t\tnow, cas.ID, cas.Digest[:], cas.Generation, owner, card.Request, receipt)",
  "package": "host/store",
  "test": "TestOperatorFinishCardExpiry",
  "subtest": "expired-confirmed",
  "kind": "kill"
 },
 {
  "id": "s10d-exp-advance",
  "milestone": "M1",
  "path": "host/store/operator_finish_card.go",
  "old": "SET state='expired', owner=NULL, terminal_at=?, generation=generation+1",
  "new": "SET state='expired', owner=NULL, terminal_at=?, generation=generation",
  "package": "host/store",
  "test": "TestOperatorFinishCardExpiry",
  "subtest": "expired-pending",
  "kind": "kill"
 },
 {
  "id": "s10d-exp-advance-cmd",
  "milestone": "M1",
  "path": "host/store/operator_finish_card.go",
  "old": "SET state='expired', owner=NULL, terminal_at=?, generation=generation+1",
  "new": "SET state='expired', owner=NULL, terminal_at=?, generation=generation",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/expired",
  "kind": "kill"
 },
 {
  "id": "s10d-exp-release",
  "milestone": "M1",
  "path": "host/store/operator_finish_card.go",
  "old": "SET state='expired', owner=NULL, terminal_at=?, generation=generation+1",
  "new": "SET state='expired', owner=owner, terminal_at=?, generation=generation+1",
  "package": "host/store",
  "test": "TestOperatorFinishCardExpiry",
  "subtest": "expired-confirmed",
  "kind": "kill"
 },
 {
  "id": "s10d-run-branch",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "\t\tif src.clock() >= card.ExpiresAt {\n\t\t\treturn expireFinishCard(",
  "new": "\t\tif false && src.clock() >= card.ExpiresAt {\n\t\t\treturn expireFinishCard(",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/restart-expired",
  "kind": "kill"
 },
 {
  "id": "s10d-run-branch-confirmed",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "\t\tif src.clock() >= card.ExpiresAt {\n\t\t\treturn expireFinishCard(",
  "new": "\t\tif false && src.clock() >= card.ExpiresAt {\n\t\t\treturn expireFinishCard(",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/expired",
  "kind": "kill"
 },
 {
  "id": "s10d-run-boundary",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "\t\tif src.clock() >= card.ExpiresAt {\n\t\t\treturn expireFinishCard(",
  "new": "\t\tif src.clock() > card.ExpiresAt {\n\t\t\treturn expireFinishCard(",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/expired-pending",
  "kind": "kill"
 },
 {
  "id": "s10d-run-owner",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "return expireFinishCard(e, c, h, cas, row.Owner, card, src.clock())",
  "new": "return expireFinishCard(e, c, h, cas, h.Owner.Nonce, card, src.clock())",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/expired",
  "kind": "kill"
 },
 {
  "id": "s10d-run-live",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_card.go",
  "old": "\t\tif err := liveRunner(write, db, h); err != nil {\n\t\t\treturn err\n\t\t}\n\t\treturn db.ExpireOperatorFinishCard(",
  "new": "\t\treturn db.ExpireOperatorFinishCard(",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/expired-live-owner",
  "kind": "kill"
 },
 {
  "id": "s10d-cli-state",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_runner.go",
  "old": "\texpired := row.State == \"expired\"\n",
  "new": "\texpired := false\n",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/expired",
  "kind": "kill",
  "expect": "after the runner"
 },
 {
  "id": "s10d-cli-projected",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_runner.go",
  "old": "\tif row.State == \"awaiting-pr-confirmation\" && j.Push == \"\" {\n\t\tcard, err := ro.OperatorFinishCard(",
  "new": "\tif false && row.State == \"awaiting-pr-confirmation\" && j.Push == \"\" {\n\t\tcard, err := ro.OperatorFinishCard(",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/expired",
  "kind": "kill",
  "expect": "before the runner"
 },
 {
  "id": "s10d-cli-push",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_runner.go",
  "old": "\tif row.State == \"awaiting-pr-confirmation\" && j.Push == \"\" {\n\t\tcard, err := ro.OperatorFinishCard(",
  "new": "\tif row.State == \"awaiting-pr-confirmation\" {\n\t\tcard, err := ro.OperatorFinishCard(",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/reserved-not-expired",
  "kind": "kill"
 },
 {
  "id": "s10d-cli-card-err",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_runner.go",
  "old": "expired = err == nil && e.terminal.now() >= card.ExpiresAt",
  "new": "expired = (err == nil || true) && e.terminal.now() >= card.ExpiresAt",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/status-unreadable-card",
  "kind": "kill"
 },
 {
  "id": "s10d-cli-boundary",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_runner.go",
  "old": "expired = err == nil && e.terminal.now() >= card.ExpiresAt",
  "new": "expired = err == nil && e.terminal.now() > card.ExpiresAt",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/expired",
  "kind": "kill",
  "expect": "before the runner"
 },
 {
  "id": "s10d-cli-line",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_runner.go",
  "old": "\tif j.Commit.State == store.OperatorLocalCommitDone && expired {",
  "new": "\tif j.Commit.State == store.OperatorLocalCommitDone && expired && false {",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/restart-expired",
  "kind": "kill"
 },
 {
  "id": "s10d-daemon-read",
  "milestone": "M1",
  "path": "host/daemon/surface_operator_read.go",
  "old": "row.Kind == \"finish\" && (row.Owner != \"\" || row.State == \"expired\") {",
  "new": "row.Kind == \"finish\" && row.Owner != \"\" {",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/expired",
  "kind": "kill",
  "expect": "after the runner"
 },
 {
  "id": "s10d-daemon-state",
  "milestone": "M1",
  "path": "host/daemon/surface_operator_read.go",
  "old": "\t\texpired := row.State == \"expired\"\n",
  "new": "\t\texpired := false\n",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/expired",
  "kind": "kill",
  "expect": "after the runner"
 },
 {
  "id": "s10d-daemon-projected",
  "milestone": "M1",
  "path": "host/daemon/surface_operator_read.go",
  "old": "\t\tif row.State == \"awaiting-pr-confirmation\" && j.Push == \"\" {\n\t\t\tcard, err := ro.OperatorFinishCard(ctx, cas)",
  "new": "\t\tif false && row.State == \"awaiting-pr-confirmation\" && j.Push == \"\" {\n\t\t\tcard, err := ro.OperatorFinishCard(ctx, cas)",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/expired",
  "kind": "kill",
  "expect": "before the runner"
 },
 {
  "id": "s10d-daemon-push",
  "milestone": "M1",
  "path": "host/daemon/surface_operator_read.go",
  "old": "\t\tif row.State == \"awaiting-pr-confirmation\" && j.Push == \"\" {\n\t\t\tcard, err := ro.OperatorFinishCard(ctx, cas)",
  "new": "\t\tif row.State == \"awaiting-pr-confirmation\" {\n\t\t\tcard, err := ro.OperatorFinishCard(ctx, cas)",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/reserved-not-expired",
  "kind": "kill"
 },
 {
  "id": "s10d-daemon-card-err",
  "milestone": "M1",
  "path": "host/daemon/surface_operator_read.go",
  "old": "expired = err == nil && now >= card.ExpiresAt",
  "new": "expired = (err == nil || true) && now >= card.ExpiresAt",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/status-unreadable-card",
  "kind": "kill"
 },
 {
  "id": "s10d-daemon-boundary",
  "milestone": "M1",
  "path": "host/daemon/surface_operator_read.go",
  "old": "expired = err == nil && now >= card.ExpiresAt",
  "new": "expired = err == nil && now > card.ExpiresAt",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/expired-pending",
  "kind": "kill",
  "expect": "before the runner"
 },
 {
  "id": "s10d-daemon-line",
  "milestone": "M1",
  "path": "host/daemon/surface_operator_read.go",
  "old": "\t\t\tif expired {\n\t\t\t\tstatus.Reason",
  "new": "\t\t\tif false && expired {\n\t\t\t\tstatus.Reason",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "card/restart-expired",
  "kind": "kill"
 },
 {
  "id": "s10d-n4-method",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_route_test.go",
  "old": "proxied := func(method, path string) bool { return method == http.MethodGet && slices.Contains(objects, path) }",
  "new": "proxied := func(method, path string) bool { return slices.Contains(objects, path) }",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/objects-narrow",
  "kind": "kill"
 },
 {
  "id": "s10d-n4-path",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_route_test.go",
  "old": "proxied := func(method, path string) bool { return method == http.MethodGet && slices.Contains(objects, path) }",
  "new": "proxied := func(method, path string) bool { return method == http.MethodGet && (strings.HasPrefix(path, \"/v1/objects/\") || slices.Contains(objects, path)) }",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/objects-narrow",
  "kind": "kill"
 },
 {
  "id": "s10d-link-set",
  "milestone": "M2",
  "path": "host/daemon/surface_operator_read.go",
  "old": "\t\t\t\t\tstatus.ConfirmHref = \"/surface/confirm/\" + card.Request\n",
  "new": "\t\t\t\t\tstatus.ConfirmHref = \"\"\n",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "link/issued",
  "kind": "kill"
 },
 {
  "id": "s10d-link-fresh",
  "milestone": "M2",
  "path": "host/daemon/surface_operator_read.go",
  "old": "if err == nil && now < card.ExpiresAt && store.VerbRequestIDPattern.MatchString(card.Request) {",
  "new": "if err == nil && store.VerbRequestIDPattern.MatchString(card.Request) {",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "link/expired",
  "kind": "kill"
 },
 {
  "id": "s10d-link-boundary",
  "milestone": "M2",
  "path": "host/daemon/surface_operator_read.go",
  "old": "if err == nil && now < card.ExpiresAt && store.VerbRequestIDPattern.MatchString(card.Request) {",
  "new": "if err == nil && now <= card.ExpiresAt && store.VerbRequestIDPattern.MatchString(card.Request) {",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "link/expired",
  "kind": "kill"
 },
 {
  "id": "s10d-link-last-second",
  "milestone": "M2",
  "path": "host/daemon/surface_operator_read.go",
  "old": "if err == nil && now < card.ExpiresAt && store.VerbRequestIDPattern.MatchString(card.Request) {",
  "new": "if err == nil && now < card.ExpiresAt-1 && store.VerbRequestIDPattern.MatchString(card.Request) {",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "link/last-second",
  "kind": "kill"
 },
 {
  "id": "s10d-link-pattern",
  "milestone": "M2",
  "path": "host/daemon/surface_operator_read.go",
  "old": "if err == nil && now < card.ExpiresAt && store.VerbRequestIDPattern.MatchString(card.Request) {",
  "new": "if err == nil && now < card.ExpiresAt {",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "link/malformed-id",
  "kind": "kill"
 },
 {
  "id": "s10d-link-card-err",
  "milestone": "M2",
  "path": "host/daemon/surface_operator_read.go",
  "old": "if err == nil && now < card.ExpiresAt && store.VerbRequestIDPattern.MatchString(card.Request) {",
  "new": "if (err == nil || true) && now < card.ExpiresAt && store.VerbRequestIDPattern.MatchString(card.Request) {",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "link/other-card",
  "kind": "live"
 },
 {
  "id": "s10d-link-v3-err",
  "milestone": "M2",
  "path": "host/daemon/surface_operator_read.go",
  "old": "if err == nil && found && v3.Outcome == \"\" && bytes.Equal(v3.Request, card.Bytes) {",
  "new": "if (err == nil || true) && found && v3.Outcome == \"\" && bytes.Equal(v3.Request, card.Bytes) {",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "link/row-unreadable",
  "kind": "equivalent-single"
 },
 {
  "id": "s10d-link-found",
  "milestone": "M2",
  "path": "host/daemon/surface_operator_read.go",
  "old": "if err == nil && found && v3.Outcome == \"\" && bytes.Equal(v3.Request, card.Bytes) {",
  "new": "if err == nil && (found || true) && v3.Outcome == \"\" && bytes.Equal(v3.Request, card.Bytes) {",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "link/not-issued",
  "kind": "equivalent-single"
 },
 {
  "id": "s10d-link-pending",
  "milestone": "M2",
  "path": "host/daemon/surface_operator_read.go",
  "old": "if err == nil && found && v3.Outcome == \"\" && bytes.Equal(v3.Request, card.Bytes) {",
  "new": "if err == nil && found && bytes.Equal(v3.Request, card.Bytes) {",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "link/row-superseded",
  "kind": "kill"
 },
 {
  "id": "s10d-link-pending-consumed",
  "milestone": "M2",
  "path": "host/daemon/surface_operator_read.go",
  "old": "if err == nil && found && v3.Outcome == \"\" && bytes.Equal(v3.Request, card.Bytes) {",
  "new": "if err == nil && found && bytes.Equal(v3.Request, card.Bytes) {",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "link/consumed",
  "kind": "kill"
 },
 {
  "id": "s10d-link-bytes",
  "milestone": "M2",
  "path": "host/daemon/surface_operator_read.go",
  "old": "if err == nil && found && v3.Outcome == \"\" && bytes.Equal(v3.Request, card.Bytes) {",
  "new": "if err == nil && found && v3.Outcome == \"\" {",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "link/row-bytes",
  "kind": "kill"
 },
 {
  "id": "double-link-found-bytes",
  "milestone": "M2",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "link/not-issued",
  "kind": "kill",
  "anchor": "host/daemon/surface_operator_read.go",
  "proves": [
   "s10d-link-found",
   "s10d-link-bytes"
  ],
  "edits": [
   {
    "path": "host/daemon/surface_operator_read.go",
    "old": "if err == nil && found && v3.Outcome == \"\" && bytes.Equal(v3.Request, card.Bytes) {",
    "new": "if err == nil && (found || true) && v3.Outcome == \"\" {"
   }
  ]
 },
 {
  "id": "double-link-err-bytes",
  "milestone": "M2",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "link/row-unreadable",
  "kind": "kill",
  "anchor": "host/daemon/surface_operator_read.go",
  "proves": [
   "s10d-link-v3-err",
   "s10d-link-found",
   "s10d-link-bytes"
  ],
  "edits": [
   {
    "path": "host/daemon/surface_operator_read.go",
    "old": "if err == nil && found && v3.Outcome == \"\" && bytes.Equal(v3.Request, card.Bytes) {",
    "new": "if (err == nil || true) && (found || true) && v3.Outcome == \"\" {"
   }
  ]
 },
 {
  "id": "s10d-tpl-href",
  "milestone": "M2",
  "path": "host/daemon/surface_operator_read.go",
  "old": "{{if .Status.ConfirmHref}}href=\"{{.Status.ConfirmHref}}\"{{else}}hidden{{end}}>Confirm",
  "new": "{{if .Status.ConfirmHref}}{{else}}hidden{{end}}>Confirm",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "link/issued",
  "kind": "kill"
 },
 {
  "id": "s10d-tpl-hidden",
  "milestone": "M2",
  "path": "host/daemon/surface_operator_read.go",
  "old": "{{if .Status.ConfirmHref}}href=\"{{.Status.ConfirmHref}}\"{{else}}hidden{{end}}>Confirm",
  "new": "{{if .Status.ConfirmHref}}href=\"{{.Status.ConfirmHref}}\"{{else}}{{end}}>Confirm",
  "package": "cmd/ailang-worldd",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "link/not-issued",
  "kind": "kill"
 },
 {
  "id": "s10d-js-start",
  "milestone": "M2",
  "path": "host/surfacepage/operator/card.js",
  "old": "const confirmPath = /^\\/surface\\/confirm\\/vr-[0-9a-f]{16}(?![\\s\\S])/;",
  "new": "const confirmPath = /\\/surface\\/confirm\\/vr-[0-9a-f]{16}(?![\\s\\S])/;",
  "package": "host/surfacepage",
  "test": "TestOperatorCardLinkAllowlist",
  "subtest": "",
  "kind": "kill"
 },
 {
  "id": "s10d-js-end",
  "milestone": "M2",
  "path": "host/surfacepage/operator/card.js",
  "old": "const confirmPath = /^\\/surface\\/confirm\\/vr-[0-9a-f]{16}(?![\\s\\S])/;",
  "new": "const confirmPath = /^\\/surface\\/confirm\\/vr-[0-9a-f]{16}/;",
  "package": "host/surfacepage",
  "test": "TestOperatorCardLinkAllowlist",
  "subtest": "",
  "kind": "kill"
 },
 {
  "id": "s10d-js-hex",
  "milestone": "M2",
  "path": "host/surfacepage/operator/card.js",
  "old": "const confirmPath = /^\\/surface\\/confirm\\/vr-[0-9a-f]{16}(?![\\s\\S])/;",
  "new": "const confirmPath = /^\\/surface\\/confirm\\/vr-[0-9a-fA-F]{16}(?![\\s\\S])/;",
  "package": "host/surfacepage",
  "test": "TestOperatorCardLinkAllowlist",
  "subtest": "",
  "kind": "kill"
 },
 {
  "id": "s10d-js-typeof",
  "milestone": "M2",
  "path": "host/surfacepage/operator/card.js",
  "old": "typeof s.confirmHref === 'string' && confirmPath.test(s.confirmHref)",
  "new": "confirmPath.test(s.confirmHref)",
  "package": "host/surfacepage",
  "test": "TestOperatorCardLinkAllowlist",
  "subtest": "",
  "kind": "kill"
 },
 {
  "id": "s10d-js-unfiltered",
  "milestone": "M2",
  "path": "host/surfacepage/operator/card.js",
  "old": "confirmHref: link };",
  "new": "confirmHref: s.confirmHref };",
  "package": "host/surfacepage",
  "test": "TestOperatorCardLinkAllowlist",
  "subtest": "",
  "kind": "kill"
 },
 {
  "id": "s10d-js-hidden",
  "milestone": "M2",
  "path": "host/surfacepage/operator/card.js",
  "old": "$('operator-confirm').hidden = !s.confirmHref;",
  "new": "$('operator-confirm').hidden = false;",
  "package": "host/surfacepage",
  "test": "TestOperatorCardStatusDisconnected",
  "subtest": "",
  "kind": "kill"
 },
 {
  "id": "s10d-js-href",
  "milestone": "M2",
  "path": "host/surfacepage/operator/card.js",
  "old": "      if (s.confirmHref) $('operator-confirm').href = s.confirmHref;\n",
  "new": "",
  "package": "host/surfacepage",
  "test": "TestOperatorCardStatusDisconnected",
  "subtest": "",
  "kind": "kill"
 },
 {
  "id": "s10d-js-remove",
  "milestone": "M2",
  "path": "host/surfacepage/operator/card.js",
  "old": "      else $('operator-confirm').removeAttribute('href');\n",
  "new": "",
  "package": "host/surfacepage",
  "test": "TestOperatorCardStatusDisconnected",
  "subtest": "",
  "kind": "kill"
 }
]
````

````text changed-M1
cmd/ailang-worldd/operator_finish_card.go
cmd/ailang-worldd/operator_finish_expiry_test.go
cmd/ailang-worldd/operator_finish_issue_test.go
cmd/ailang-worldd/operator_finish_readback_test.go
cmd/ailang-worldd/operator_finish_route_test.go
cmd/ailang-worldd/operator_finish_runner.go
docs/QUICKSTART.md
host/daemon/surface_operator_read.go
host/store/operator_finish_card.go
host/store/operator_finish_card_test.go
host/store/operator_finish_expiry_test.go
host/store/operator_finish_push_test.go
````

````text changed-M2
cmd/ailang-worldd/operator_finish_card.go
cmd/ailang-worldd/operator_finish_expiry_test.go
cmd/ailang-worldd/operator_finish_issue_test.go
cmd/ailang-worldd/operator_finish_link_test.go
cmd/ailang-worldd/operator_finish_readback_test.go
cmd/ailang-worldd/operator_finish_route_test.go
cmd/ailang-worldd/operator_finish_runner.go
docs/QUICKSTART.md
host/daemon/surface_operator_read.go
host/store/operator_finish_card.go
host/store/operator_finish_card_test.go
host/store/operator_finish_expiry_test.go
host/store/operator_finish_push_test.go
host/surfacepage/operator/card.js
host/surfacepage/operator_test.go
````

````text named-mutant-ids.txt
# S10d named mutants: id milestone (ledger order)
s10d-sel-expired M1
s10d-sel-expired-cmd M1
s10d-sel-boundary M1
s10d-sel-link M1
s10d-sel-card-owner M1
s10d-sel-push M1
s10d-sel-push-cmd M1
s10d-sel-state M1
s10d-exp-fresh M1
s10d-exp-boundary M1
s10d-exp-no-owner M1
s10d-exp-gen M1
s10d-exp-digest M1
s10d-exp-owner M1
s10d-exp-state M1
s10d-exp-kind M1
s10d-exp-v3id M1
s10d-exp-receipt M1
s10d-exp-card-owner M1
s10d-exp-card-link M1
double-exp-v3id-receipt M1
double-exp-v3id-link M1
s10d-exp-push M1
s10d-exp-terminal M1
s10d-exp-advance M1
s10d-exp-advance-cmd M1
s10d-exp-release M1
s10d-run-branch M1
s10d-run-branch-confirmed M1
s10d-run-boundary M1
s10d-run-owner M1
s10d-run-live M1
s10d-cli-state M1
s10d-cli-projected M1
s10d-cli-push M1
s10d-cli-card-err M1
s10d-cli-boundary M1
s10d-cli-line M1
s10d-daemon-read M1
s10d-daemon-state M1
s10d-daemon-projected M1
s10d-daemon-push M1
s10d-daemon-card-err M1
s10d-daemon-boundary M1
s10d-daemon-line M1
s10d-n4-method M1
s10d-n4-path M1
s10d-link-set M2
s10d-link-fresh M2
s10d-link-boundary M2
s10d-link-last-second M2
s10d-link-pattern M2
s10d-link-card-err M2
s10d-link-v3-err M2
s10d-link-found M2
s10d-link-pending M2
s10d-link-pending-consumed M2
s10d-link-bytes M2
double-link-found-bytes M2
double-link-err-bytes M2
s10d-tpl-href M2
s10d-tpl-hidden M2
s10d-js-start M2
s10d-js-end M2
s10d-js-hex M2
s10d-js-typeof M2
s10d-js-unfiltered M2
s10d-js-hidden M2
s10d-js-href M2
s10d-js-remove M2
````

## 7. Executor and snapshot contract

The executor (`claude:claude-haiku-5-5`) runs the `bash apply` fence below **verbatim** from the sprint worktree, and nothing else. The worktree starts at base `1d7191ea` with only the two plan files untracked.

1. The block asserts `HEAD == 1d7191eab9d9e847a5bae75285a80f8cff1e482a` and a clean `cmd host docs app`, extracts the tool fences into `$STATE/exec-tools`, and exports the base into `exec-tools/base-tree` with a read-only `git archive`.
2. For each milestone in order it extracts the `diff` fence, dry-runs it (no offset, fuzz or reject allowed), applies it with `/usr/bin/patch -p1 -E` and prints `APPLY_OK <M>`.
3. It runs `accept.sh <worktree> <M> fast` (`ACCEPT_OK <M> fast`) and writes the cumulative snapshot (`SNAPSHOT_OK <M>`).
4. It ends with `FINAL_APPLY_RC 0`. Any failure exits non-zero before the final marker.

The executor never commits, stages, pushes or edits any file by hand. It reports the printed markers and the exit code. The snapshots are `$STATE/snap/M1` and `$STATE/snap/M2`: cumulative against the full base SHA, every added or changed file (repo-relative) plus `DELETED`, `STATUS` and `MANIFEST.sha256`; both plan files and `.git` are excluded.

| Snapshot | STATUS entries | DELETED | MANIFEST entries |
|---|---:|---:|---:|
| M1 | 12 | 0 | 12 |
| M2 | 15 | 0 | 15 |

The controller owns every Git write. It passes `commit-M1`, then `commit-M2`, to `$STATE/commit_ms.sh <M> <msgfile> <test-cmd…>`. Each fence is one test command with every environment variable it needs and the named tests, including the stem-matched ones; none runs whole `cmd/ailang-worldd` or `host/daemon`. The last milestone's command carries `go test -count=1 -timeout 20m ./host/verifygate/ ./host/broker/` through `commit-guards.sh`, which also runs the semantic-share pair in the committed worktree. To land M1 alone, set `PLAN_LAST_MILESTONE=M1` and use `commit-guards.sh` after `commit-M1`.

Verbatim `/bin/bash` 3.2 execution of the block in rehearsal mode on a fresh `git archive` export under `$S/rt-apply` printed:

````text
APPLY_OK M1
ACCEPT_OK M1 fast
SNAPSHOT_FILES M1 status=12 deleted=0 manifest=12
SNAPSHOT_OK M1
ROUNDTRIP_DIFF_OK M1 cmd
ROUNDTRIP_DIFF_OK M1 host
ROUNDTRIP_DIFF_OK M1 docs
ROUNDTRIP_ABSENT M1 app
ROUNDTRIP_DIFF_OK M1 unfiltered
APPLY_OK M2
ACCEPT_OK M2 fast
SNAPSHOT_FILES M2 status=15 deleted=0 manifest=15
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
S="$HOME/.ailang/state/world-iter455/plan-scratch"
/bin/bash "$S/accept.sh" "$PWD" M1 outside &&
  /bin/bash "$S/accept.sh" "$PWD" M1 outside-1777 &&
  go test -count=1 -timeout 10m -run '^TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential$' ./host/broker/
````

````bash commit-M2
export AILANG_BIN="$HOME/.pinned-ailang/ailang" WORLD_REQUIRE_SSH_KEYGEN=1
export WORLD_EXEC_NODE=/opt/homebrew/bin/node WORLD_TOOL_AILANG_BIN="$HOME/.pinned-ailang-tools/v0.54.15/ailang"
S="$HOME/.ailang/state/world-iter455/plan-scratch"
/bin/bash "$S/accept.sh" "$PWD" M2 outside &&
  /bin/bash "$S/accept.sh" "$PWD" M2 outside-1777 &&
  go test -count=1 -timeout 10m ./host/appmanifest/ &&
  /bin/bash "$S/commit-guards.sh" "$PWD" "$S/commit-guards-M2-$(date +%s)"
````

````bash apply
(
set -euo pipefail
export GIT_OPTIONAL_LOCKS=0
B=1d7191eab9d9e847a5bae75285a80f8cff1e482a
WT=/Users/voightkampff/dev/sunholo-data/.wt-world-iter455-row243-v4s10d
STATE="$HOME/.ailang/state/world-iter455"
S="$STATE/plan-scratch"
PLAN="$WT/design_docs/planned/w-world-address-bar-verbs-v4s10d-sprint-plan.md"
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
for name in accept.sh gates.sh snapshot.sh env.sh selectors.sh callers.sh outside.sh commit-guards.sh named-mutants.sh numstat.sh; do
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

## 8. S10e — the remainder (not compiled in this run)

S10e is the browser half of S10d, built only on M1's expiry and M2's link. Estimates use this sprint's measured rates (M2: ≈ 30 production lines for 173 total; S10c's route-rig rows ≈ 10 lines each).

1. **Chrome second gesture (≈ 260).** A new `TestOperatorFinishWalkthroughInChrome` on the finish route-worker rig (fake remote, fake `gh`, check MCP and report; factor its setup out of `TestOperatorFinishRouteWorker` into a helper, ≈ 120 lines moved, not rewritten) composed with the passkey harness (`startPasskeyBrowser`, `virtualPasskey`, `confirmInChrome`): the finish review entered on the bar → the one stable action URL → the first key gesture (passkey) → a runner turn that claims, checks and commits → a runner turn that issues the card → the card's **Confirm the pull request with your key** link (M2) tapped → the V3 card confirmed by the virtual authenticator (the second gesture) → a runner turn that reads it back (S10c) to the `verified; the push is admitted` line on the same card, with the link gone. Plus the expiry row in Chrome at the card's last second vs `ExpiresAt` on the injected clock (the link disappears and the expired line shows), and the counts/CSP/`__gets` assertions the start walkthrough already makes. Rule 7: ≥ 3 paired readings.
2. **judge-447 C-01, on-page finish-panel form (≈ 20).** In that walkthrough: show the finish review, enter a newer line that only says (no panel), then tap the stale panel's **Request approval**: no POST, no action row, no navigation. The mutant is `const live = () => el.isConnected;` (`app.js:3557`) and the pure C-01 (`app.js:1562`, already KILLED, §1.5) is re-run on the stage.
3. **QUICKSTART (≈ 20)** extends the browser walkthrough to the second gesture and the status after a key confirms, run as printed by the Chrome test (rule 3k).

S11 then takes the push itself from S10c's reservation (read the exact remote ref first, push the approved `card.SHA` non-force, re-run F6 and the card expiry at dispatch: judge-454 N2), the label, the PR and the record; the real second runner process; N3; and the successor finish on an already committed worktree after an expired card (§1.5).

## Appendix P. Compiled patches

Generated last from the compiled, vetted, gofmt-clean, green stages `$S/st-M1` and `$S/st-M2` with `mkpatch.py` (`diff -u -N`, `a/`/`b/` labels). Each patch is incremental: M1 against the base export, M2 against M1. Both round-trip byte-identically onto a fresh export (§7 receipt).

### M1 — the expiry transition (judge-454 N1) and N4

````diff M1
--- a/cmd/ailang-worldd/operator_finish_card.go
+++ b/cmd/ailang-worldd/operator_finish_card.go
@@ -79,6 +79,11 @@
 		if err != nil {
 			return err
 		}
+		// S10d (judge-454 N1): a card that expired before its push was reserved is never re-put or
+		// read back; the action expires with it and keeps its commit.
+		if src.clock() >= card.ExpiresAt {
+			return expireFinishCard(e, c, h, cas, row.Owner, card, src.clock())
+		}
 		// The selector chose it for a lost row (re-put) or an approved one (read-back); a row it
 		// cannot read is the read-back's refusal, never a re-put.
 		if _, found, err := ro.VerbRequest(ctx, card.Request); err != nil || found {
@@ -219,3 +224,18 @@
 	}
 	return nil
 }
+
+// expireFinishCard is the runner's one expiry transition of an awaiting card (design §3.3, judge-454
+// N1). Like every runner write it first proves this runner's heartbeat is the live one, and the
+// store keeps everything but the action's state, owner and generation.
+func expireFinishCard(e serviceEnv, c runnerConfig, h store.OperatorHeartbeat, cas store.OperatorCAS, owner string,
+	card store.OperatorFinishCard, now int64) error {
+	return runnerWrite(c.Credentials, func(db *store.Credentials) error {
+		write, cancel := e.operatorContext(time.Second)
+		defer cancel()
+		if err := liveRunner(write, db, h); err != nil {
+			return err
+		}
+		return db.ExpireOperatorFinishCard(write, cas, owner, card, now)
+	})
+}
--- a/cmd/ailang-worldd/operator_finish_expiry_test.go
+++ b/cmd/ailang-worldd/operator_finish_expiry_test.go
@@ -0,0 +1,93 @@
+package main
+
+// Row 243 V4 S10d (design §3.3 "Awaiting PR confirmation ... expires/cancels", "Expired / cancelled:
+// preserve effects and status", §4.3 step 5 "Finish retains the commit for expired or declined
+// remote approval", judge-454 N1): an awaiting card that expires before the runner admits its push
+// is never re-put, read back or reserved. Before the runner's turn the action card and finish-status
+// already say so; the runner's turn expires the action at the card's own expiry and releases the
+// episode for a fresh review, keeping the commit, the link and the V3 row.
+
+import (
+	"errors"
+	"slices"
+	"strings"
+	"testing"
+
+	"github.com/sunholo-data/ailang-world/host/store"
+)
+
+// expiry runs one expiry row at the awaiting card's own expiry and then restores the awaiting
+// action (state, owner, generation), so the rows that follow run on the same rig.
+func (p finishRechecks) expiry(t *testing.T, name string, row store.OperatorActionRow, j store.OperatorFinishJournal,
+	reason func() string, setup func() func()) {
+	t.Helper()
+	f := p.f
+	t.Run(name, func(t *testing.T) {
+		ctx := activationTestContext(t)
+		undo := setup()
+		defer undo()
+		awaiting, err := f.db.OperatorAction(ctx, row.ID, f.now)
+		if err != nil {
+			t.Fatal(err)
+		}
+		card, err := f.db.OperatorFinishCard(ctx, operatorPreparationCAS(awaiting))
+		if err != nil || awaiting.State != "awaiting-pr-confirmation" {
+			t.Fatalf("no awaiting card: %v %s", err, awaiting.State)
+		}
+		saved := f.now
+		f.now = card.ExpiresAt
+		defer func() {
+			f.now = saved
+			p.exec(t, "UPDATE operator_actions SET state='awaiting-pr-confirmation', owner=?, terminal_at=NULL, generation=? WHERE id=?",
+				awaiting.Owner, awaiting.Generation, row.ID)
+		}()
+		line := "local commit " + j.Commit.SHA + " retained; PR confirmation " + card.Request +
+			" expired before the push was admitted; review the finish again for a fresh confirmation"
+		status := func(when string) {
+			t.Helper()
+			if got := reason(); got != "L"+line[1:] {
+				t.Fatalf("%s: action status %q", when, got)
+			}
+			var out, errOut syncBuffer
+			if rc := runServiceRunner([]string{"finish-status", row.ID}, &out, &errOut, f.env); rc != exitOK ||
+				!strings.Contains(out.String(), "\n"+line+"\n") || errOut.String() != "" {
+				t.Fatalf("%s: finish-status rc=%d %q %q", when, rc, &out, &errOut)
+			}
+		}
+		// The card's last second is still the read-back's (readback/reserved); at its expiry the
+		// status no longer promises one, even before the runner's turn.
+		status("before the runner's turn")
+		before, rows := p.state(t), p.cardRows(t)
+		if err := p.run(); err != nil {
+			t.Fatalf("expiry transition: %v", err)
+		}
+		expired, err := f.db.OperatorAction(ctx, row.ID, f.now)
+		_, rowsKept, _ := strings.Cut(rows, "|")
+		_, afterKept, _ := strings.Cut(p.cardRows(t), "|")
+		if err != nil || expired.State != "expired" || expired.Owner != "" || expired.TerminalAt != card.ExpiresAt ||
+			expired.V3ID != card.Request || expired.Generation != awaiting.Generation+1 || afterKept != rowsKept ||
+			strings.Contains(afterKept, "@sha256:") {
+			t.Fatalf("expiry transition: %+v %v (rows %q, want %q)", expired, err, afterKept, rowsKept)
+		}
+		if now := p.state(t); !slices.Equal(now[1:], before[1:]) {
+			t.Fatal("the expiry changed the commit, refs, remote or effect trace")
+		}
+		status("after the runner's turn")
+		// QUICKSTART's printed expired-card line, run exactly as printed (rule 3k).
+		docs := readStartFixtureFile(t, "../../docs/QUICKSTART.md")
+		_, example, found := strings.Cut(string(docs), "<!-- operator-finish-expired-fixture -->\n```text\n")
+		example, _, closed := strings.Cut(example, "\n```")
+		if printed := strings.NewReplacer("COMMIT-SHA", j.Commit.SHA, "REQUEST-ID", card.Request).Replace(example); !found || !closed || printed != line {
+			t.Fatalf("QUICKSTART expired line %q", example)
+		}
+		// The re-review path: the episode is free for a fresh finish review, and the action is never
+		// offered again.
+		if owner, err := store.ReadOperatorEpisodeOwner(ctx, f.creds, row.Episode); err != nil || owner != "" {
+			t.Fatalf("the expired action still holds the episode: %q %v", owner, err)
+		}
+		held, heldRows := p.state(t), p.cardRows(t)
+		if err := p.run(); !errors.Is(err, store.ErrOperatorMissing) || p.state(t) != held || p.cardRows(t) != heldRows {
+			t.Fatalf("an expired action was offered again: %v", err)
+		}
+	})
+}
--- a/cmd/ailang-worldd/operator_finish_issue_test.go
+++ b/cmd/ailang-worldd/operator_finish_issue_test.go
@@ -416,12 +416,11 @@
 				v3.RequestID, v3.Request, v3.Digest, v3.Challenge, v3.EpisodeID, v3.CreatedAt, v3.ExpiresAt)
 		}
 	})
-	refuse("restart-expired", store.ErrOperatorMissing, "", func() func() {
+	// S10d (judge-454 N1): a card whose row a restart lost is never re-put after its expiry; the
+	// action expires with it and keeps its commit.
+	p.expiry(t, "card/restart-expired", row, j, reason, func() func() {
 		p.exec(t, "DELETE FROM verb_requests WHERE request_id=?", frozen.Request)
-		at := f.now
-		f.now = frozen.ExpiresAt
 		return func() {
-			f.now = at
 			p.exec(t, "INSERT INTO verb_requests (request_id, request, digest, challenge, episode_id, created_at, expires_at) VALUES (?,?,?,?,?,?,?)",
 				v3.RequestID, v3.Request, v3.Digest, v3.Challenge, v3.EpisodeID, v3.CreatedAt, v3.ExpiresAt)
 		}
--- a/cmd/ailang-worldd/operator_finish_readback_test.go
+++ b/cmd/ailang-worldd/operator_finish_readback_test.go
@@ -86,6 +86,9 @@
 		return func() { p.exec(t, "DELETE FROM verb_requests WHERE request_id='vr-00000000000000aa'") }
 	})
 
+	// S10d (judge-454 N1): a pending card that expires unconfirmed.
+	p.expiry(t, "readback/expired-pending", row, j, reason, func() func() { return func() {} })
+
 	// The key confirms the linked card through the real daemon route (C8b live), 10 s in.
 	digest, _ := hex.DecodeString(card.Digest)
 	challenge, _ := hex.DecodeString(card.Challenge)
@@ -106,12 +109,47 @@
 	if err := json.Unmarshal(decision.Payload, &decided); err != nil || decided.RequestRef == "" {
 		t.Fatalf("decision object: %v", err)
 	}
+	// judge-454 N4: the runner may read exactly these two world objects, by GET only.
+	*p.objects = []string{"/v1/objects/" + v3.DecisionRef, "/v1/objects/" + decided.RequestRef}
+	t.Run("readback/objects-narrow", func(t *testing.T) {
+		for _, c := range []struct {
+			method, path string
+			want         bool
+		}{{"GET", (*p.objects)[0], true}, {"GET", (*p.objects)[1], true}, {"POST", (*p.objects)[0], false},
+			{"PUT", (*p.objects)[1], false}, {"HEAD", (*p.objects)[0], false}, {"GET", (*p.objects)[0] + "/x", false},
+			{"GET", "/v1/objects/" + card.Digest, false}, {"GET", "/v1/objects/", false}, {"GET", "/v1/objects/by-semantic-id/x", false}} {
+			if p.proxied(c.method, c.path) != c.want {
+				t.Fatalf("object proxy %s %s: want %v", c.method, c.path, c.want)
+			}
+		}
+	})
 	// Item 0 (S10b plan §8): a new runner process reads it back; the action keeps its owner.
 	restart("restarted-runner-4")
 	defer at(card.CreatedAt + 20)()
 
 	// TestOperatorFinishCardRefusal and TestOperatorFinishOwnBytes.
-	refuse("expired", store.ErrOperatorMissing, "", func() func() { return at(card.ExpiresAt) })
+	// S10d (judge-454 N1): a confirmed card that expires before the read-back is never read back or
+	// reserved; the action expires with it, and a runner that is not the live one writes nothing.
+	p.expiry(t, "readback/expired", row, j, reason, func() func() { return func() {} })
+	refuse("expired-live-owner", store.ErrOperatorRunner, "", func() func() {
+		undo := at(card.ExpiresAt)
+		p.exec(t, "UPDATE operator_runner_state SET owner=?", awaiting.Owner)
+		return func() {
+			p.exec(t, "UPDATE operator_runner_state SET owner=?", f.h.Owner.Nonce)
+			undo()
+		}
+	})
+	// S10d: a card the status cannot read is never reported expired.
+	t.Run("readback/status-unreadable-card", func(t *testing.T) {
+		defer at(card.ExpiresAt)()
+		p.exec(t, "UPDATE operator_actions SET v3_id='vr-00000000000000ff' WHERE id=?", row.ID)
+		defer p.exec(t, "UPDATE operator_actions SET v3_id=? WHERE id=?", card.Request, row.ID)
+		var out, errOut syncBuffer
+		rc := runServiceRunner([]string{"finish-status", row.ID}, &out, &errOut, f.env)
+		if got := reason(); strings.Contains(got, " expired before ") || rc != exitOK || strings.Contains(out.String(), " expired before ") {
+			t.Fatalf("an unreadable card was reported expired: %q %q", got, &out)
+		}
+	})
 	refuse("wrong-v3-id", store.ErrOperatorMissing, "", func() func() {
 		p.exec(t, "UPDATE operator_actions SET v3_id='vr-00000000000000ff' WHERE id=?", row.ID)
 		return func() { p.exec(t, "UPDATE operator_actions SET v3_id=? WHERE id=?", card.Request, row.ID) }
@@ -236,8 +274,27 @@
 		}
 		reservedYet = true
 	})
-	// Once its outcome is durable the read-back never runs again.
+	// Once its outcome is durable the read-back never runs again, and (S10d) a reserved push is
+	// never expired by the runner (S11 owns it).
 	refuse("once", store.ErrOperatorMissing, "", func() func() { return at(card.CreatedAt + 30) })
+	t.Run("readback/reserved-not-expired", func(t *testing.T) {
+		defer at(card.ExpiresAt)()
+		before, rows := p.state(t), p.cardRows(t)
+		line := "local commit " + j.Commit.SHA + " retained; PR confirmation " + card.Request + " verified; the push is admitted, and the runner does not push yet"
+		var out, errOut syncBuffer
+		if err := p.run(); !errors.Is(err, store.ErrOperatorMissing) || p.state(t) != before || p.cardRows(t) != rows || reason() != "L"+line[1:] ||
+			runServiceRunner([]string{"finish-status", row.ID}, &out, &errOut, f.env) != exitOK || !strings.Contains(out.String(), "\n"+line+"\n") {
+			t.Fatalf("a reserved push expired or lost its verified line: %v %q", err, &out)
+		}
+	})
+	for _, read := range *p.objectReads {
+		if !slices.Contains(*p.objects, read) {
+			t.Fatalf("the runner read an unnamed world object: %s", read)
+		}
+	}
+	if !slices.Contains(*p.objectReads, (*p.objects)[0]) || !slices.Contains(*p.objectReads, (*p.objects)[1]) {
+		t.Fatalf("the read-back did not read its decision and request: %v", *p.objectReads)
+	}
 }
 
 func nullable(s string) any {
--- a/cmd/ailang-worldd/operator_finish_route_test.go
+++ b/cmd/ailang-worldd/operator_finish_route_test.go
@@ -15,6 +15,7 @@
 	"os"
 	"path/filepath"
 	"reflect"
+	"slices"
 	"strings"
 	"sync"
 	"syscall"
@@ -115,12 +116,18 @@
 	activeID, statusHref := "", ""
 	reportDown, reportMalformed := false, false
 	var reportFetched func() // S10c: a concurrent writer while the runner reads the report
+	// S10d (judge-454 N4): only a GET of the exact world objects the read-back names (the linked
+	// card's decision and its request) is read from the real daemon; every other method or object
+	// path still reaches the default arm's failure. objectReads records each proxied read.
+	var objects, objectReads []string
+	proxied := func(method, path string) bool { return method == http.MethodGet && slices.Contains(objects, path) }
 	original := finishClient
 	t.Cleanup(func() { finishClient = original })
 	finishClient = func(string) *client {
 		return memoryDaemon(func(w http.ResponseWriter, r *http.Request) {
 			// S10c: the read-back's world decision, read from the real daemon (read-only).
-			if r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/v1/objects/") {
+			if proxied(r.Method, r.URL.Path) {
+				objectReads = append(objectReads, r.URL.Path)
 				fmt.Fprint(w, request("GET", r.URL.RequestURI(), nil, nil))
 				return
 			}
@@ -341,6 +348,7 @@
 	probe := finishRechecks{f: f, start: start, report: &rep, row: row, sign: func(msg []byte) []byte { return key.Sign(approval.OperatorActionNamespace, msg) },
 		run: run, bare: bare, trace: trace, change: change, effectTrace: effectTrace, startWire: startWire,
 		checks: &checks, outcomes: &outcomes, malformed: &reportMalformed, fetched: &reportFetched, request: request,
+		objects: &objects, objectReads: &objectReads, proxied: proxied,
 		signVerb: func(msg []byte) []byte { return key.Sign(approval.VerbNamespace, msg) }}
 	probe.inputs(t)
 	probe.catalogue(t)
@@ -445,6 +453,8 @@
 	checks, outcomes                 *int
 	malformed                        *bool
 	fetched                          *func()
+	objects, objectReads             *[]string
+	proxied                          func(method, path string) bool
 	request                          func(method, path string, input any, out any) string
 	signVerb                         func([]byte) []byte
 }
--- a/cmd/ailang-worldd/operator_finish_runner.go
+++ b/cmd/ailang-worldd/operator_finish_runner.go
@@ -383,7 +383,16 @@
 	if j.OpenCheck || j.CommitPhase == "reserved" {
 		fmt.Fprintln(out, errOperatorFinishUncertain)
 	}
-	if j.Commit.State == store.OperatorLocalCommitDone && row.State == "awaiting-pr-confirmation" && j.Push != "" {
+	// S10d (judge-454 N1): an expired card never promises a read-back, before or after the runner's
+	// expiry transition.
+	expired := row.State == "expired"
+	if row.State == "awaiting-pr-confirmation" && j.Push == "" {
+		card, err := ro.OperatorFinishCard(ctx, operatorPreparationCAS(row))
+		expired = err == nil && e.terminal.now() >= card.ExpiresAt
+	}
+	if j.Commit.State == store.OperatorLocalCommitDone && expired {
+		fmt.Fprintln(out, "local commit", j.Commit.SHA, "retained; PR confirmation", row.V3ID, "expired before the push was admitted; review the finish again for a fresh confirmation")
+	} else if j.Commit.State == store.OperatorLocalCommitDone && row.State == "awaiting-pr-confirmation" && j.Push != "" {
 		fmt.Fprintln(out, "local commit", j.Commit.SHA, "retained; PR confirmation", row.V3ID, "verified; the push is admitted, and the runner does not push yet")
 	} else if j.Commit.State == store.OperatorLocalCommitDone && row.State == "awaiting-pr-confirmation" {
 		fmt.Fprintln(out, "local commit", j.Commit.SHA, "retained; PR confirmation", row.V3ID, "issued at /surface/confirm/"+row.V3ID+"; the runner reads it back after a key confirms it")
--- a/docs/QUICKSTART.md
+++ b/docs/QUICKSTART.md
@@ -2232,7 +2232,19 @@
 retained` on each turn. If the worktree, remote, title or body changed after the
 review, it prints `finish inputs changed after the PR confirmation (F6); the
 local commit is retained, request fresh review`. Either way it admits nothing.
-A card that expires before the runner admits the push is never read back. If the runner process
+A card that expires before the runner admits the push is never read back or
+re-issued. From its expiry the action card and `finish-status` print:
+
+<!-- operator-finish-expired-fixture -->
+```text
+local commit COMMIT-SHA retained; PR confirmation REQUEST-ID expired before the push was admitted; review the finish again for a fresh confirmation
+```
+
+On its next turn the runner marks the action `expired` at the card's own expiry
+and releases the episode, so a fresh `episode finish` review can be requested.
+The commit, the card and its receipts are kept.
+
+If the runner process
 restarts after the commit or before the request is stored, the new runner
 issues the card, or stores the same frozen request again while it is still
 valid; it never draws a new id or challenge. While another request for the
--- a/host/daemon/surface_operator_read.go
+++ b/host/daemon/surface_operator_read.go
@@ -125,12 +125,19 @@
 			return
 		}
 	}
-	if status.Href != "" && row.Kind == "finish" && row.Owner != "" {
-		j, err := ro.ReadOperatorFinishJournal(ctx, store.OperatorCAS{ID: row.ID, Digest: [32]byte(row.Digest), Generation: row.Generation})
+	// S10d (judge-454 N1): an expired linked card keeps its commit and its status line.
+	if status.Href != "" && row.Kind == "finish" && (row.Owner != "" || row.State == "expired") {
+		cas := store.OperatorCAS{ID: row.ID, Digest: [32]byte(row.Digest), Generation: row.Generation}
+		j, err := ro.ReadOperatorFinishJournal(ctx, cas)
 		if err != nil {
 			d.operatorError(w, err)
 			return
 		}
+		expired := row.State == "expired"
+		if row.State == "awaiting-pr-confirmation" && j.Push == "" {
+			card, err := ro.OperatorFinishCard(ctx, cas)
+			expired = err == nil && now >= card.ExpiresAt
+		}
 		for _, check := range j.Checks {
 			status.Checks = append(status.Checks, operatorCheckStatus{Name: check.Name, Result: check.Result})
 		}
@@ -144,6 +151,9 @@
 			if row.State == "awaiting-pr-confirmation" && j.Push != "" {
 				status.Reason = "Local commit " + j.Commit.SHA + " retained; PR confirmation " + row.V3ID + " verified; the push is admitted, and the runner does not push yet"
 			}
+			if expired {
+				status.Reason = "Local commit " + j.Commit.SHA + " retained; PR confirmation " + row.V3ID + " expired before the push was admitted; review the finish again for a fresh confirmation"
+			}
 		case j.OpenCheck || j.CommitPhase == "reserved":
 			status.Reason = "Finish outcome uncertain; inspect durable receipts"
 		case j.Commit.State == "commit-failed":
--- a/host/store/operator_finish_card.go
+++ b/host/store/operator_finish_card.go
@@ -143,7 +143,8 @@
 // awaiting action whose fresh frozen card has no V3 row and no live pending
 // competitor for the episode (design §3.3), or (S10c) an awaiting action whose
 // fresh card's V3 row was approved and whose push is not yet reserved, for the
-// read-back; once reserved it is never selected again. It selects by the action's own
+// read-back; once reserved it is never selected again; or (S10d, judge-454 N1) an awaiting action
+// whose card expired before its push was reserved, for the expiry transition. It selects by the action's own
 // recorded owner, as NextOperatorFinish does: the caller acts on it only while
 // its own heartbeat is the live one (one kernel runner lock), so a previous
 // runner process's action is recovered and a live runner's is never taken.
@@ -162,8 +163,39 @@
 		AND (NOT EXISTS (SELECT 1 FROM verb_requests v WHERE v.request_id=operator_actions.v3_id
 			OR v.episode_id=operator_actions.episode_id AND v.consumed_at IS NULL AND v.expires_at>?)
 		OR EXISTS (SELECT 1 FROM verb_requests v WHERE v.request_id=operator_actions.v3_id AND v.outcome='approved')
-		AND NOT EXISTS (SELECT 1 FROM operator_action_steps s WHERE s.action_id=operator_actions.id AND s.kind='push')))
-		ORDER BY created_at,id LIMIT 1`, now, now))
+		AND NOT EXISTS (SELECT 1 FROM operator_action_steps s WHERE s.action_id=operator_actions.id AND s.kind='push'))
+		OR state='awaiting-pr-confirmation'
+		AND EXISTS (SELECT 1 FROM operator_action_steps s WHERE s.action_id=operator_actions.id AND s.kind='v3-card'
+			AND s.identity=operator_actions.v3_id AND s.owner=operator_actions.owner AND json_extract(s.receipt,'$.expiresAt')<=?)
+		AND NOT EXISTS (SELECT 1 FROM operator_action_steps s WHERE s.action_id=operator_actions.id AND s.kind='push'))
+		ORDER BY created_at,id LIMIT 1`, now, now, now))
+}
+
+// ExpireOperatorFinishCard is the awaiting card's expiry transition (design §3.3 "Awaiting PR
+// confirmation ... expires/cancels", "Expired / cancelled: preserve effects and status", judge-454
+// N1): in one CAS update the awaiting finish action at cas, under owner, whose linked card is
+// exactly card, whose card has expired at now and whose push was never reserved, becomes expired
+// at the card's own expiry. Its owner is released, so a fresh finish review may be requested; the
+// commit, the v3-card step, v3_id and the V3 row are kept, and a linked card whose action no
+// longer awaits it is never consumed (operatorCardLive). A reserved push is never expired here.
+func (c *Credentials) ExpireOperatorFinishCard(ctx context.Context, cas OperatorCAS, owner string, card OperatorFinishCard, now int64) error {
+	if err := c.operatorAccess(ctx); err != nil {
+		return err
+	}
+	if owner == "" || now < card.ExpiresAt {
+		return ErrOperatorInput
+	}
+	receipt, err := json.Marshal(card)
+	if err != nil {
+		return err
+	}
+	res, err := c.db.ExecContext(ctx, `UPDATE operator_actions SET state='expired', owner=NULL, terminal_at=?, generation=generation+1
+		WHERE id=? AND digest=? AND generation=? AND owner=? AND kind='finish' AND state='awaiting-pr-confirmation' AND v3_id=?
+		AND EXISTS (SELECT 1 FROM operator_action_steps s WHERE s.action_id=operator_actions.id AND s.kind='v3-card'
+			AND s.identity=operator_actions.v3_id AND s.owner=operator_actions.owner AND s.receipt=?)
+		AND NOT EXISTS (SELECT 1 FROM operator_action_steps p WHERE p.action_id=operator_actions.id AND p.kind='push')`,
+		card.ExpiresAt, cas.ID, cas.Digest[:], cas.Generation, owner, card.Request, receipt)
+	return operatorChangedOne(res, err)
 }
 
 // ErrVerbRequestCompetitor refuses a runner's linked card while another live
--- a/host/store/operator_finish_card_test.go
+++ b/host/store/operator_finish_card_test.go
@@ -275,7 +275,13 @@
 		{"card-unlinked", "runner", true, false, `UPDATE operator_actions SET state = 'running', v3_id = NULL`, nil, false},
 		{"awaiting-row-absent", "runner", true, false, ``, nil, true},
 		{"awaiting-row-present", "runner", true, true, ``, nil, false},
-		{"awaiting-expired", "runner", true, false, ``, func(card OperatorFinishCard) int64 { return card.ExpiresAt }, false},
+		// S10d (judge-454 N1): an expired card is offered once more, for its expiry transition only.
+		{"awaiting-expired", "runner", true, false, ``, func(card OperatorFinishCard) int64 { return card.ExpiresAt }, true},
+		{"awaiting-expired-relinked", "runner", true, false, `UPDATE operator_actions SET v3_id = 'vr-00000000000000ff'`, func(card OperatorFinishCard) int64 { return card.ExpiresAt }, false},
+		{"awaiting-expired-card-owner", "runner", true, false, `UPDATE operator_action_steps SET owner = 'other' WHERE kind = 'v3-card'`, func(card OperatorFinishCard) int64 { return card.ExpiresAt }, false},
+		{"awaiting-expired-not-awaiting", "runner", true, false, `UPDATE operator_actions SET state = 'uncertain'`, func(card OperatorFinishCard) int64 { return card.ExpiresAt }, false},
+		{"awaiting-expired-reserved", "runner", true, false, `INSERT INTO operator_action_steps (kind, identity, action_id, phase, version, owner, created_at)
+			SELECT 'push', 'other', id, 'reserved', 1, owner, 1600 FROM operator_actions`, func(card OperatorFinishCard) int64 { return card.ExpiresAt }, false},
 		{"awaiting-last-second", "runner", true, false, ``, func(card OperatorFinishCard) int64 { return card.ExpiresAt - 1 }, true},
 		{"awaiting-other-owner", "other", true, false, `UPDATE operator_actions SET owner = 'other'`, nil, false},
 		{"awaiting-relinked", "runner", true, false, `UPDATE operator_actions SET v3_id = 'vr-00000000000000ff'`, nil, false},
--- a/host/store/operator_finish_expiry_test.go
+++ b/host/store/operator_finish_expiry_test.go
@@ -0,0 +1,126 @@
+package store
+
+import (
+	"errors"
+	"strings"
+	"testing"
+)
+
+// Row 243 V4 S10d (design §3.3 "Awaiting PR confirmation ... expires/cancels", judge-454 N1): an
+// awaiting action whose linked card expired before its push was reserved is offered once for the
+// expiry transition and becomes expired at the card's own expiry with its owner released. The
+// commit, the v3-card step, v3_id and the V3 row are kept, the linked card can no longer be
+// consumed, and a reserved push is never expired here. Every refusal writes nothing (cardState).
+func TestOperatorFinishCardExpiry(t *testing.T) {
+	ctx := testCtx(t)
+	linked := func(t *testing.T, approve bool) (*Credentials, OperatorCAS, OperatorFinishCard) {
+		t.Helper()
+		c, cas, card := cardFixture(t)
+		if err := c.LinkOperatorFinishCard(ctx, cas, "runner", card, card.CreatedAt); err != nil {
+			t.Fatal(err)
+		}
+		cas.Generation++
+		vrPut(t, c, card.Row("w1"), card.CreatedAt)
+		if approve {
+			if err := c.ConsumeVerbRequest(ctx, card.Request, card.Digest, kdUse, "ssh:mark-ssh", []byte("sig"), vrDecision, card.CreatedAt+10); err != nil {
+				t.Fatal(err)
+			}
+		}
+		return c, cas, card
+	}
+	selected := func(t *testing.T, c *Credentials, now int64) bool {
+		t.Helper()
+		_, err := c.NextOperatorFinishCard(ctx, now)
+		if err != nil && !errors.Is(err, ErrOperatorMissing) {
+			t.Fatal(err)
+		}
+		return err == nil
+	}
+	for _, tc := range []struct {
+		name   string
+		owner  string
+		edit   func(*OperatorCAS, *OperatorFinishCard, *int64)
+		update string
+		want   error
+	}{
+		{"fresh", "runner", func(_ *OperatorCAS, card *OperatorFinishCard, now *int64) { *now = card.ExpiresAt - 1 }, ``, ErrOperatorInput},
+		{"owner", "other", nil, ``, ErrOperatorConflict},
+		{"no-owner", "", nil, ``, ErrOperatorInput},
+		{"generation", "runner", func(cas *OperatorCAS, _ *OperatorFinishCard, _ *int64) { cas.Generation-- }, ``, ErrOperatorConflict},
+		{"digest-cas", "runner", func(cas *OperatorCAS, _ *OperatorFinishCard, _ *int64) { cas.Digest[0] ^= 1 }, ``, ErrOperatorConflict},
+		{"not-awaiting", "runner", nil, `UPDATE operator_actions SET state = 'uncertain'`, ErrOperatorConflict},
+		{"relinked", "runner", nil, `UPDATE operator_actions SET v3_id = 'vr-00000000000000ff'`, ErrOperatorConflict},
+		{"card-owner", "runner", nil, `UPDATE operator_action_steps SET owner = 'other' WHERE kind = 'v3-card'`, ErrOperatorConflict},
+		{"card-receipt", "runner", func(_ *OperatorCAS, card *OperatorFinishCard, _ *int64) { card.SHA = strings.Repeat("d", 40) }, ``, ErrOperatorConflict},
+		{"card-request", "runner", func(_ *OperatorCAS, card *OperatorFinishCard, _ *int64) { card.Request = "vr-00000000000000ff" }, ``, ErrOperatorConflict},
+		{"reserved", "runner", nil, `INSERT INTO operator_action_steps (kind, identity, action_id, phase, version, owner, created_at)
+			SELECT 'push', 'other', id, 'reserved', 1, owner, 1600 FROM operator_actions`, ErrOperatorConflict},
+	} {
+		t.Run(tc.name, func(t *testing.T) {
+			c, cas, card := linked(t, true)
+			now := card.ExpiresAt
+			if tc.edit != nil {
+				tc.edit(&cas, &card, &now)
+			}
+			if tc.update != "" {
+				operatorExec(t, c, tc.update)
+			}
+			before := cardState(t, c)
+			if err := c.ExpireOperatorFinishCard(ctx, cas, tc.owner, card, now); !errors.Is(err, tc.want) || cardState(t, c) != before {
+				t.Fatalf("%s: %v, want %v without a write", tc.name, err, tc.want)
+			}
+		})
+	}
+	for _, approve := range []bool{false, true} {
+		name := map[bool]string{false: "expired-pending", true: "expired-confirmed"}[approve]
+		t.Run(name, func(t *testing.T) {
+			c, cas, card := linked(t, approve)
+			if selected(t, c, card.ExpiresAt-1) != approve || !selected(t, c, card.ExpiresAt) {
+				t.Fatal("the expired card is offered for its transition, the fresh one only once approved")
+			}
+			v3Before := vrState(t, c)
+			if err := c.ExpireOperatorFinishCard(ctx, cas, "runner", card, card.ExpiresAt+5); err != nil {
+				t.Fatal(err)
+			}
+			row, err := c.OperatorAction(ctx, cas.ID, card.ExpiresAt+5)
+			var steps, kept int
+			if err := c.db.QueryRow(`SELECT count(*), count(CASE WHEN kind IN ('commit','v3-card') THEN 1 END) FROM operator_action_steps
+				WHERE kind <> 'operation'`).Scan(&steps, &kept); err != nil {
+				t.Fatal(err)
+			}
+			if err != nil || row.State != "expired" || row.Owner != "" || row.TerminalAt != card.ExpiresAt || row.V3ID != card.Request ||
+				row.Generation != cas.Generation+1 || steps != 2 || kept != 2 || vrState(t, c) != v3Before {
+				t.Fatalf("expiry transition: %+v %v steps %d/%d", row, err, steps, kept)
+			}
+			j, err := c.ReadOperatorFinishJournal(ctx, OperatorCAS{ID: cas.ID, Digest: cas.Digest, Generation: row.Generation})
+			if err != nil || j.Commit.SHA != card.SHA || j.Push != "" {
+				t.Fatalf("the expired action lost its commit: %+v %v", j, err)
+			}
+			if err := c.OperatorCardLive(ctx, card.Request); !errors.Is(err, ErrOperatorCardUnlinked) {
+				t.Fatalf("an expired action's card is still live: %v", err)
+			}
+			var path string
+			if err := c.db.QueryRow(`SELECT file FROM pragma_database_list WHERE name = 'main'`).Scan(&path); err != nil {
+				t.Fatal(err)
+			}
+			owner, err := ReadOperatorEpisodeOwner(ctx, path, "w1")
+			if err != nil || owner != "" || selected(t, c, card.ExpiresAt+6) {
+				t.Fatalf("the episode is still held or the action re-offered: %q %v", owner, err)
+			}
+			before := cardState(t, c)
+			if err := c.ExpireOperatorFinishCard(ctx, OperatorCAS{ID: cas.ID, Digest: cas.Digest, Generation: row.Generation}, "runner", card,
+				card.ExpiresAt+6); !errors.Is(err, ErrOperatorConflict) || cardState(t, c) != before {
+				t.Fatalf("a second expiry: %v", err)
+			}
+		})
+	}
+	t.Run("reserved-not-offered", func(t *testing.T) {
+		c, cas, card := linked(t, true)
+		if err := c.ReserveOperatorFinishPush(ctx, cas, "runner", card, "ssh:mark-ssh", vrDecision, card.ExpiresAt-1); err != nil {
+			t.Fatal(err)
+		}
+		if selected(t, c, card.ExpiresAt) || selected(t, c, card.ExpiresAt+600) {
+			t.Fatal("a reserved push was offered for the expiry transition")
+		}
+	})
+}
--- a/host/store/operator_finish_push_test.go
+++ b/host/store/operator_finish_push_test.go
@@ -86,8 +86,10 @@
 	}
 	t.Run("admitted-once", func(t *testing.T) {
 		c, cas, card := approved(t)
-		if !selected(t, c, card.ExpiresAt-1) || selected(t, c, card.ExpiresAt) {
-			t.Fatal("the approved card is offered for read-back only while it is fresh")
+		// S10d (judge-454 N1): at its expiry the unreserved card is offered for the expiry
+		// transition (the reservation itself refuses then, row "expired").
+		if !selected(t, c, card.ExpiresAt-1) || !selected(t, c, card.ExpiresAt) {
+			t.Fatal("the approved card is offered for read-back while it is fresh, and for its expiry after")
 		}
 		if err := c.ReserveOperatorFinishPush(ctx, cas, "runner", card, approver, vrDecision, card.ExpiresAt-1); err != nil {
 			t.Fatal(err)
@@ -106,7 +108,7 @@
 		before := cardState(t, c)
 		cas.Generation++
 		if err := c.ReserveOperatorFinishPush(ctx, cas, "runner", card, approver, vrDecision, card.ExpiresAt-1); !errors.Is(err, ErrOperatorConflict) ||
-			cardState(t, c) != before || selected(t, c, card.CreatedAt+20) {
+			cardState(t, c) != before || selected(t, c, card.CreatedAt+20) || selected(t, c, card.ExpiresAt) {
 			t.Fatalf("a second reservation or read-back: %v", err)
 		}
 	})
````

### M2 — the action card's confirm link

````diff M2
--- a/cmd/ailang-worldd/operator_finish_issue_test.go
+++ b/cmd/ailang-worldd/operator_finish_issue_test.go
@@ -329,6 +329,14 @@
 	for _, id := range fill {
 		p.exec(t, "DELETE FROM verb_requests WHERE request_id=?", id)
 	}
+	// S10d: a linked card that is not stored yet has no confirm link, nor does a standalone
+	// request for the same episode.
+	none := func() string { return "" }
+	p.linkRow(t, "not-issued", row, none, nothing)
+	p.linkRow(t, "standalone", row, none, func() func() {
+		insertV3("vr-000000000000beef", row.Episode, f.now, f.now+600)
+		return func() { p.exec(t, "DELETE FROM verb_requests WHERE request_id='vr-000000000000beef'") }
+	})
 	if err := p.run(); err != nil {
 		t.Fatalf("restart did not re-put the frozen card: %v", err)
 	}
@@ -338,6 +346,55 @@
 		t.Fatalf("re-put is not the frozen card: %+v %v %v draws=%d", v3, ok, err, draws)
 	}
 
+	// S10d: the issued card's confirm link, to its last second; never another action's request, a
+	// malformed id, a changed row or a non-awaiting action.
+	link := func() string { return "/surface/confirm/" + frozen.Request }
+	p.linkRow(t, "issued", row, link, nothing)
+	p.linkRow(t, "last-second", row, link, func() func() {
+		at := f.now
+		f.now = frozen.ExpiresAt - 1
+		return func() { f.now = at }
+	})
+	p.linkRow(t, "expired", row, none, func() func() {
+		at := f.now
+		f.now = frozen.ExpiresAt
+		return func() { f.now = at }
+	})
+	p.linkRow(t, "other-card", row, none, func() func() {
+		p.exec(t, `INSERT INTO verb_requests (request_id, request, digest, challenge, episode_id, created_at, expires_at)
+			SELECT 'vr-00000000000000ab', request, digest, challenge, 'other-episode', created_at, expires_at FROM verb_requests WHERE request_id=?`, frozen.Request)
+		p.exec(t, "UPDATE operator_actions SET v3_id='vr-00000000000000ab' WHERE id=?", row.ID)
+		return func() {
+			p.exec(t, "UPDATE operator_actions SET v3_id=? WHERE id=?", frozen.Request, row.ID)
+			p.exec(t, "DELETE FROM verb_requests WHERE request_id='vr-00000000000000ab'")
+		}
+	})
+	p.linkRow(t, "malformed-id", row, none, func() func() { return p.forgeCardID(t, row, frozen, "vr-0123456789ABCDEF") })
+	p.linkRow(t, "well-formed-id", row, func() string { return "/surface/confirm/vr-0123456789abcdef" }, func() func() {
+		return p.forgeCardID(t, row, frozen, "vr-0123456789abcdef")
+	})
+	p.linkRow(t, "row-bytes", row, none, func() func() {
+		p.exec(t, "UPDATE verb_requests SET request=x'00' WHERE request_id=?", frozen.Request)
+		return func() {
+			p.exec(t, "UPDATE verb_requests SET request=? WHERE request_id=?", frozen.Bytes, frozen.Request)
+		}
+	})
+	p.linkRow(t, "row-superseded", row, none, func() func() {
+		p.exec(t, "UPDATE verb_requests SET consumed_at=?, outcome='superseded' WHERE request_id=?", frozen.CreatedAt+5, frozen.Request)
+		return func() {
+			p.exec(t, "UPDATE verb_requests SET consumed_at=NULL, outcome=NULL WHERE request_id=?", frozen.Request)
+		}
+	})
+	p.linkRow(t, "row-unreadable", row, none, func() func() {
+		p.exec(t, "UPDATE verb_requests SET expires_at='unreadable' WHERE request_id=?", frozen.Request)
+		return func() {
+			p.exec(t, "UPDATE verb_requests SET expires_at=? WHERE request_id=?", frozen.ExpiresAt, frozen.Request)
+		}
+	})
+	p.linkRow(t, "not-awaiting", row, none, func() func() {
+		p.exec(t, "UPDATE operator_actions SET state='uncertain' WHERE id=?", row.ID)
+		return func() { p.exec(t, "UPDATE operator_actions SET state='awaiting-pr-confirmation' WHERE id=?", row.ID) }
+	})
 	// The card is the canonical V3 request of the actual commit and body (§1.5 premises 1-4).
 	t.Run("card/issued", func(t *testing.T) {
 		r, err := approval.DecodeVerb(frozen.Bytes)
--- a/cmd/ailang-worldd/operator_finish_link_test.go
+++ b/cmd/ailang-worldd/operator_finish_link_test.go
@@ -0,0 +1,70 @@
+package main
+
+// Row 243 V4 S10d (design §5.6, S10c plan §8 item 1): the action card links to its own linked V3
+// card only while that card is fresh, issued and still pending: never before the card is stored,
+// for a standalone or another action's request, for a malformed id, a changed row, a superseded,
+// consumed or reserved card, a non-awaiting action or after the card's expiry; and only ever the
+// same-origin path /surface/confirm/vr-<16 hex>. The status JSON and the card's anchor agree.
+
+import (
+	"encoding/json"
+	"strings"
+	"testing"
+
+	"github.com/sunholo-data/ailang-world/host/store"
+)
+
+// confirmLink asserts the action status's confirmHref and the card's anchor: want is the exact
+// path, or "" for no link (no href, hidden).
+func (p finishRechecks) confirmLink(t *testing.T, row store.OperatorActionRow, want string) {
+	t.Helper()
+	href := "/surface/operator-actions/" + row.ID
+	var s map[string]any
+	if err := json.Unmarshal([]byte(p.request("GET", href+"/status.json", nil, nil)), &s); err != nil {
+		t.Fatal(err)
+	}
+	got, present := s["confirmHref"]
+	anchor := `<a id="operator-confirm" hidden>`
+	if want != "" {
+		anchor = `<a id="operator-confirm" href="` + want + `">`
+	}
+	// QUICKSTART names the link exactly as the card prints it (rule 3k).
+	docs := strings.Join(strings.Fields(string(readStartFixtureFile(t, "../../docs/QUICKSTART.md"))), " ")
+	if !strings.Contains(docs, "shows a **Confirm the pull request with your key** link to that path") {
+		t.Fatal("QUICKSTART lost the confirm link's name")
+	}
+	if card := p.request("GET", href, nil, nil); present != (want != "") || want != "" && got != want ||
+		!strings.Contains(card, `>Confirm the pull request with your key</a>`) ||
+		strings.Count(card, `id="operator-confirm"`) != 1 || !strings.Contains(card, anchor) {
+		t.Fatalf("confirm link %v (%v), want %q", got, present, want)
+	}
+}
+
+// linkRow runs one confirm-link row: setup edits the rig, the link must be want, and undo restores it.
+func (p finishRechecks) linkRow(t *testing.T, name string, row store.OperatorActionRow, want func() string, setup func() func()) {
+	t.Helper()
+	t.Run("link/"+name, func(t *testing.T) {
+		undo := setup()
+		defer undo()
+		before := p.cardRows(t)
+		p.confirmLink(t, row, want())
+		if p.cardRows(t) != before {
+			t.Fatal("reading the confirm link wrote")
+		}
+	})
+}
+
+// forgeCardID moves the linked card, its step, receipt and V3 row to id in step, and back.
+func (p finishRechecks) forgeCardID(t *testing.T, row store.OperatorActionRow, card store.OperatorFinishCard, id string) func() {
+	t.Helper()
+	move := func(from, to string) {
+		moved := card
+		moved.Request = to
+		receipt, _ := json.Marshal(moved)
+		p.exec(t, "UPDATE operator_action_steps SET identity=?, receipt=? WHERE kind='v3-card' AND identity=?", to, receipt, from)
+		p.exec(t, "UPDATE operator_actions SET v3_id=? WHERE id=?", to, row.ID)
+		p.exec(t, "UPDATE verb_requests SET request_id=? WHERE request_id=?", to, from)
+	}
+	move(card.Request, id)
+	return func() { move(id, card.Request) }
+}
--- a/cmd/ailang-worldd/operator_finish_readback_test.go
+++ b/cmd/ailang-worldd/operator_finish_readback_test.go
@@ -89,6 +89,10 @@
 	// S10d (judge-454 N1): a pending card that expires unconfirmed.
 	p.expiry(t, "readback/expired-pending", row, j, reason, func() func() { return func() {} })
 
+	// S10d: the pending card's confirm link, the operator's second key gesture.
+	nothing := func() func() { return func() {} }
+	p.linkRow(t, "pending", row, func() string { return "/surface/confirm/" + card.Request }, nothing)
+
 	// The key confirms the linked card through the real daemon route (C8b live), 10 s in.
 	digest, _ := hex.DecodeString(card.Digest)
 	challenge, _ := hex.DecodeString(card.Challenge)
@@ -123,6 +127,8 @@
 			}
 		}
 	})
+	// S10d: a consumed card has no confirm link.
+	p.linkRow(t, "consumed", row, func() string { return "" }, nothing)
 	// Item 0 (S10b plan §8): a new runner process reads it back; the action keeps its owner.
 	restart("restarted-runner-4")
 	defer at(card.CreatedAt + 20)()
@@ -287,6 +293,7 @@
 			t.Fatalf("a reserved push expired or lost its verified line: %v %q", err, &out)
 		}
 	})
+	p.linkRow(t, "reserved", row, func() string { return "" }, func() func() { return at(card.CreatedAt + 30) })
 	for _, read := range *p.objectReads {
 		if !slices.Contains(*p.objects, read) {
 			t.Fatalf("the runner read an unnamed world object: %s", read)
--- a/docs/QUICKSTART.md
+++ b/docs/QUICKSTART.md
@@ -2215,6 +2215,9 @@
 local commit COMMIT-SHA retained; PR confirmation REQUEST-ID issued at /surface/confirm/REQUEST-ID; the runner reads it back after a key confirms it
 ```
 
+While that card is fresh and unconfirmed, the action card shows a **Confirm the
+pull request with your key** link to that path; the link disappears once a key
+confirms the card, once the push is admitted and after the card expires.
 Confirm the card with the enrolled key at that path before it expires. On its
 next turn the runner reads the confirmation back with its own frozen request
 (never the stored row's values), checks that the worktree is still on the
--- a/host/daemon/surface_operator_read.go
+++ b/host/daemon/surface_operator_read.go
@@ -81,6 +81,7 @@
 <p id="operator-answer" role="status" tabindex="-1"></p>
 <button id="operator-refresh" type="button">Refresh status</button>
 {{if .Status.StatusHref}}<p><a href="{{.Status.StatusHref}}">Action status (JSON)</a></p>{{end}}
+<p><a id="operator-confirm" {{if .Status.ConfirmHref}}href="{{.Status.ConfirmHref}}"{{else}}hidden{{end}}>Confirm the pull request with your key</a></p>
 <p><a id="operator-report" {{if .Status.ReportHref}}href="{{.Status.ReportHref}}"{{else}}hidden{{end}}>Episode report</a></p>
 <p><a id="operator-back" href="/surface">Back to World</a></p>
 </body></html>`))
@@ -137,6 +138,13 @@
 		if row.State == "awaiting-pr-confirmation" && j.Push == "" {
 			card, err := ro.OperatorFinishCard(ctx, cas)
 			expired = err == nil && now >= card.ExpiresAt
+			// S10d: the confirm link, only to this action's own fresh, issued and still pending card.
+			if err == nil && now < card.ExpiresAt && store.VerbRequestIDPattern.MatchString(card.Request) {
+				v3, found, err := ro.VerbRequest(ctx, card.Request)
+				if err == nil && found && v3.Outcome == "" && bytes.Equal(v3.Request, card.Bytes) {
+					status.ConfirmHref = "/surface/confirm/" + card.Request
+				}
+			}
 		}
 		for _, check := range j.Checks {
 			status.Checks = append(status.Checks, operatorCheckStatus{Name: check.Name, Result: check.Result})
--- a/host/surfacepage/operator/card.js
+++ b/host/surfacepage/operator/card.js
@@ -4,6 +4,7 @@
   const episodeID = /^[a-z0-9][a-z0-9-]{0,63}(?![\s\S])/;
   const hex64 = /^[0-9a-f]{64}(?![\s\S])/;
   const hexBytes = /^(?:[0-9a-f]{2})+(?![\s\S])/;
+  const confirmPath = /^\/surface\/confirm\/vr-[0-9a-f]{16}(?![\s\S])/;
   const pathID = path => typeof path === 'string' ? cardPath.exec(path)?.[1] : undefined;
   const states = new Set(['requested', 'confirmed', 'claimed', 'running', 'awaiting-pr-confirmation',
     'succeeded', 'failed', 'expired', 'cancelled', 'uncertain', 'launched', 'stopped', 'capped', 'spawn-refused']);
@@ -14,7 +15,8 @@
         ![s.terminalAt, s.runnerSeenAt].every(n => n === undefined || Number.isSafeInteger(n)) ||
         (s.reason !== undefined && typeof s.reason !== 'string')) return null;
     const report = '/v1/episodes/' + s.episode + '/report';
-    return { ...s, reportHref: s.reportHref === report ? report : '' };
+    const link = typeof s.confirmHref === 'string' && confirmPath.test(s.confirmHref) ? s.confirmHref : '';
+    return { ...s, reportHref: s.reportHref === report ? report : '', confirmHref: link };
   }
   function ceremonyFor(c, path) {
     return c && c.post === path + '/confirm' && typeof c.digest === 'string' && hex64.test(c.digest) &&
@@ -65,6 +67,9 @@
       $('operator-report').hidden = !s.reportHref;
       if (s.reportHref) $('operator-report').href = s.reportHref;
       else $('operator-report').removeAttribute('href');
+      $('operator-confirm').hidden = !s.confirmHref;
+      if (s.confirmHref) $('operator-confirm').href = s.confirmHref;
+      else $('operator-confirm').removeAttribute('href');
     } catch (_) {
       progress.textContent = 'Disconnected. ' + last + '. Use Refresh status to reconnect.';
     } finally {
--- a/host/surfacepage/operator_test.go
+++ b/host/surfacepage/operator_test.go
@@ -131,6 +131,18 @@
   response = {...response,reportHref:{toString:()=>'/v1/episodes/e-1/report'}}; await poll();
   assert.equal(node('operator-report').href,undefined);
   assert.equal(node('operator-report').hidden,true);
+  // S10d: the confirm link to the linked V3 card is shown only for an exact same-origin path.
+  const confirm = '/surface/confirm/vr-0123456789abcdef';
+  response = {...get,kind:'finish',state:'awaiting-pr-confirmation',confirmHref:confirm}; await poll();
+  assert.equal(node('operator-confirm').href,confirm);
+  assert.equal(node('operator-confirm').hidden,false);
+  for (const bad of [undefined, confirm+'x', {toString:()=>confirm}]) {
+    response = {...get,kind:'finish',state:'awaiting-pr-confirmation',confirmHref:bad}; await poll();
+    assert.equal(node('operator-confirm').href,undefined,String(bad));
+    assert.equal(node('operator-confirm').hidden,true,String(bad));
+    response = {...get,kind:'finish',state:'awaiting-pr-confirmation',confirmHref:confirm}; await poll();
+    assert.equal(node('operator-confirm').href,confirm);
+  }
 })().catch(e=>{ console.error(e); process.exitCode=1; });
 `)
 }
@@ -147,6 +159,15 @@
   '//localhost'+p,'https://user@localhost:7644'+p,{toString:()=>p}]) assert.equal(pathID(bad),undefined,JSON.stringify(bad));
 for (const bad of [h+'x','x'+h,h+'\n',h.toUpperCase(),h+'?q',h+'#f','//localhost'+h,'https://localhost:2'+h,
   'http://user@localhost'+h,'/surface/confirm/vr-0123456789abcdef','https://github.com/sunholo-data/ailang-world/pull/604','/v1/episodes/other/report',{toString:()=>h}]) assert.equal(statusFor({...s,reportHref:bad},p).reportHref,'');
+// S10d: the confirm link is exactly /surface/confirm/vr-<16 hex>, a string, same-origin.
+const v = '/surface/confirm/vr-0123456789abcdef';
+assert.equal(statusFor({...s,confirmHref:v},p).confirmHref,v);
+assert.equal(statusFor(s,p).confirmHref,'');
+for (const bad of [v+'x','x'+v,v+'\n','x\n'+v,v+'\nx',v.toUpperCase(),'/surface/confirm/vr-0123456789ABCDEF',v.slice(0,-1),v+'0',
+  '/surface/confirm/vr-0123456789abcdeg','/surface/confirm/xr-0123456789abcdef','/surface/confirm/0123456789abcdef','/surface/confirm/vr-',
+  v+'?x',v+'#x',v+'/','//localhost'+v,'https://localhost:7644'+v,'http://user@localhost'+v,'/surface/confirm/../confirm/vr-0123456789abcdef',
+  '/surface/confirmations/vr-0123456789abcdef',p+'/confirm',h,{toString:()=>v},[v],1,null])
+  assert.equal(statusFor({...s,confirmHref:bad},p).confirmHref,'',JSON.stringify(bad));
 for (const episode of ['A', '_a', '-a', 'a_b', '', 'a'.repeat(65), 'a\n','!a','!\na']) assert.equal(statusFor({...s,episode},p),null);
 for (const [k,v] of Object.entries({v:'1',episode:['e-1'],id:id+'x',href:p+'#',statusHref:{href:p},state:'ok',now:'1',expiresAt:null,createdAt:[],runnerSeenAt:'1',terminalAt:'2',reason:1,kind:'unknown'}))
   assert.equal(statusFor({...s,[k]:v},p),null,k);
````
