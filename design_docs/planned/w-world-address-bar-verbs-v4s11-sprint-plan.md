# w-world-address-bar-verbs-v4 — S11 sprint plan

## 0. Scope and outcome

Row 243, iteration 457. Design r1 with its r2 quorum verdict (PROCEED 3/3) stays in force and is not reopened. This plan lands the first remote write of the operator finish: **the push from S10c's durable reservation** (S10e plan §8 item 2, judge-454 N2) as the undisplaceable M1, and makes the S10d expired line truthful (S10e plan §8 item 1) as M3. Every fixture is local: stores from the real migrations under `t.TempDir()`, the route rig (`newFinishRoute`) with its real daemon behind an `httptest` server on its real mux, the rig's **local bare repository under `t.TempDir()` as the only remote**, a fake `git` wrapper that maps the approved `https://github.com/fixture/approved.git` to that bare repository and logs every push's argv, the rig's fake `gh` (it never sees a push), the existing fake agent child and the injected clock. Nothing reaches GitHub or any network, creates a label or PR, enrols a real key, launches a real model or touches a real store.

**Outcome B** (cut from the bottom only: M3 → reword, then M2). S11 lands **M1 + M3** (734 changed lines under `cmd host docs app`; cap 1,400). M1 is whole and was built first.

- **M1 — the push (698 lines).** A new runner turn `pushFinish` (reached from the runner's own `runFinishTurn` through `finishTurn` when `consumeFinish` has nothing due) selects an awaiting finish action whose push S10c reserved (`NextOperatorFinishPush`), and under the episode lock: reads the **exact remote ref** `refs/heads/<episode branch>` first (`ls-remote --heads` through the runner's isolated Git, the readiness credential boundary `remoteBoundary`); a branch that exists at any commit other than `card.SHA` is refused (`errOperatorFinishRemoteMoved`, no write); re-runs **F6** (`finishPreDispatchFence`, the S10c fence, now with a second caller); records the **write-ahead dispatch** (`BeginOperatorFinishPush`: the reserved push step version 1 → 2, only while `now < card.ExpiresAt` — the card's expiry re-checked **at dispatch** and the reserved push's own deadline); pushes exactly `card.SHA` **non-force** to the approved remote and branch (`worktree.PushIsolated`, the same validation and argv as the terminal's `worktree.Push`); and records the receipt (`ObserveOperatorStep`: observed version 3, `{state: pushed, remote, ref, sha, before}`). A dispatched push whose outcome was lost is **reconciled read-only** on the next turn from the exact remote ref: `card.SHA` there is recorded as the push; anything else is `errOperatorFinishPushUncertain` and **never dispatched again**. The action card and `finish-status` print the pushed line; the verified line no longer says "the runner does not push yet".
- **M3 — the expired line reworded (36 more lines), the successor finish carried to S11b with evidence.** The S10d expired line's "review the finish again for a fresh confirmation" is replaced, in the runner's `finish-status`, the daemon's action card, QUICKSTART and every test pinning it, by "the commit stays local and unpushed, and the World app does not offer a fresh finish review for a committed worktree yet". The S10d expiry row now **measures** why: on the expired episode `finishInputs` succeeds, `frozen` refuses with `errOperatorFinishReview` (no uncommitted path, `cmd/ailang-worldd/operator_finish_manifest.go:33` at base), and `finishCatalogue` offers no review.
- **M2 (label, PR, finish record, detach/revoke, uncertain-reply reconciliation) is cut to S11b**, not for the line cap but because its premise is false at this base (§1.5): the terminal path's one `ViewPR` seam (`cmd/ailang-worldd/episode_finish_dispatch.go:100-101`) queries `gh pr view <branch>` and returns only `url,number,isDraft,state`, while design §3.3 "GitHub PR" requires reconciliation by exact head repository/ref/OID and base across states with title/body digests, draft and label verified; and the runner's finish record needs design §4.3 step 6's NEW `record-observed` admission, which does not exist (`Phase: "record"` has its one terminal caller, `episode_finish.go:487`). Building M2 on the existing seam would either ship a weaker reconciliation than the design's or a second PR implementation; S11b extends the one seam first (§8).

M1 adds no `.ail` change, no new subprocess site and no new production context root (the inventory of `exec.Command*`, `.RunIsolated` and `context.Background/TODO/WithoutCancel` lines is **identical, 90 = 90**), no production test hook, no schema change and **no operator-action state or transition** (§1.5: PR #745's drift sketch is unaffected).

## 1. Measurements

### 1.1 Base and provenance

- Base `c0e597a69a3afbe2e3a09ad4a4830e3d12d842b4` (origin/dev; the sprint worktree's HEAD, clean). Re-measured by this planner: `git diff --stat 7abc656d c0e597a6 -- cmd host docs app` is **8 files, 56 insertions, 39 deletions** (95 lines): `docs/QUICKSTART.md` (22, the tool pin paths), `host/broker/handlers_ailang_run_test.go`, `host/daemon/setools_e2e_test.go`, `host/daemon/testdata/row135/prompt_injection.ail.txt`, `host/daemon/workspace.go`, `host/pins/{ailang-releases.json,manifest_test.go,verdict_test.go}` — attended #744 (workspace **tool** pin → AILANG v0.64.1) and the docs-only #740 and iteration-456 record. **None** is an operator-finish file; the only overlap with S11 is `docs/QUICKSTART.md`, whose pin lines S11 does not touch.
- The sprint worktree `/Users/voightkampff/dev/sunholo-data/.wt-world-iter457-row243-v4s11` was clean at `c0e597a6`; this planner wrote only the two plan files there (untracked) and made no Git write anywhere (numstats from `git diff --no-index`).
- Every stage is a `git archive c0e597a6` export with cumulative changes: `$S/st-M1`, `$S/st-M3`; `$S/base-tree` is the pristine export (`$S` = `$HOME/.ailang/state/world-iter457/plan-scratch`). Tools are pinned by `env.sh`: AILANG v0.64.1 for `AILANG_BIN`/`WORLD_PKG_AILANG_BIN`, **the v0.64.1 tool binary** (`$HOME/.pinned-ailang-tools/v0.64.1/ailang`, #744), node, `WORLD_REQUIRE_SSH_KEYGEN=1`, an isolated `AILANG_STATE_DIR`/`AILANG_CACHE_DIR` for every Go run.
- Controller base fail sets (`$STATE/base`, read only) as read at planning time: cmd-plain **11** (exactly the row-271 set in `CMD_SKIP`), daemon-plain **3** (the three SeTools reds), broker-plain **0** (iteration 456's `TestRunBoundedHeadTailTimeoutKeepsPartialOutput` red did not recur), every other recorded leg 0 (store plain/race, authority, agentrun, verifygate, verbs, surfacepage plain/race, checkrun, worktree race). `baseline.done` had not yet printed `ALL_DONE` (daemon race still running); `outside.sh whole` falls back to its own base-tree leg for any set the controller has not recorded.

### 1.2 Size and cut

| Milestone | Cumulative added | Cumulative deleted | Cumulative changed | Increment |
|---|---:|---:|---:|---:|
| M1 the push | 672 | 26 | 698 | 698 |
| M2 label, PR, record (cut to S11b, §1.5, §8) | — | — | — | premise false at base |
| M3 the expired line reworded + measured | 700 | 34 | 734 | 36 (its own patch against M1: 28 added, 8 deleted) |

- Measure: `git diff -M --numstat c0e597a69a3afbe2e3a09ad4a4830e3d12d842b4 HEAD -- cmd host docs app`. No renames, no deletions.
- **Production lines (M1):** `operator_finish_push.go` 153 (new), `host/store/operator_finish_push.go` 71 (new), `operator_finish_auth.go` +25/−14 (the credential boundary extracted, behaviour kept), `host/worktree/push.go` +15/−1, `host/store/operator_finish.go` +8/−1, `episode_finish_dispatch.go` +6 (the ref parser extracted), `operator_finish_runner.go` +4/−2, `host/daemon/surface_operator_read.go` +4/−1, `operator_runner.go` +1/−1: **≈ 290 production lines**, the rest tests and QUICKSTART.
- Expected after the M1 commit:

````text numstat-M1
6	0	cmd/ailang-worldd/episode_finish_dispatch.go
25	14	cmd/ailang-worldd/operator_finish_auth.go
153	0	cmd/ailang-worldd/operator_finish_push.go
200	0	cmd/ailang-worldd/operator_finish_push_test.go
2	2	cmd/ailang-worldd/operator_finish_readback_test.go
6	0	cmd/ailang-worldd/operator_finish_route_test.go
4	2	cmd/ailang-worldd/operator_finish_runner.go
1	1	cmd/ailang-worldd/operator_runner.go
21	4	docs/QUICKSTART.md
4	1	host/daemon/surface_operator_read.go
8	1	host/store/operator_finish.go
111	0	host/store/operator_finish_dispatch_test.go
71	0	host/store/operator_finish_push.go
15	1	host/worktree/push.go
45	0	host/worktree/push_test.go
````

- Expected after the M3 commit (cumulative, base-relative):

````text numstat-M3
6	0	cmd/ailang-worldd/episode_finish_dispatch.go
25	14	cmd/ailang-worldd/operator_finish_auth.go
1	1	cmd/ailang-worldd/operator_finish_chrome_test.go
20	2	cmd/ailang-worldd/operator_finish_expiry_test.go
153	0	cmd/ailang-worldd/operator_finish_push.go
200	0	cmd/ailang-worldd/operator_finish_push_test.go
2	2	cmd/ailang-worldd/operator_finish_readback_test.go
6	0	cmd/ailang-worldd/operator_finish_route_test.go
5	3	cmd/ailang-worldd/operator_finish_runner.go
1	1	cmd/ailang-worldd/operator_runner.go
26	7	docs/QUICKSTART.md
5	2	host/daemon/surface_operator_read.go
8	1	host/store/operator_finish.go
111	0	host/store/operator_finish_dispatch_test.go
71	0	host/store/operator_finish_push.go
15	1	host/worktree/push.go
45	0	host/worktree/push_test.go
````

- Unfiltered sum with the two plan files committed as new files: **3900 (734 product + 2739 plan + 427 JSON lines)**.

### 1.3 Baseline, race budgets and timings

- **Paired `-race` readings** (`accept.sh … outside-race`, inside `outside.sh <M> focused`): each reading runs the base tree, then the stage, on the same named tests (cmd: `TestOperatorFinishRouteWorker|TestOperatorFinishWalkthroughInChrome|TestOperatorFinishVerbArgv|TestOperatorFinishBodyChecks|TestOperatorFinishReadiness|TestOperatorFinishToolPins|TestOperatorFinishAuth` with the 11-test skip; daemon: `TestOperatorFinishLinkedCard|TestOperatorCardAssets`). The verdict is the minimum added total over three readings; a test absent from the base counts its whole stage time. `uptime` with every reading.
- M3 (`outside.M3.focused.GK2i1y`, `accept.M3.outside-race.94ATGK`):
  - `RACE_READING cmd/ailang-worldd reading=1 added=4.68s base_load=[4.94 6.66 6.66] stage_load=[4.15 6.28 6.52]`
  - `RACE_READING cmd/ailang-worldd reading=2 added=2.44s base_load=[3.64 5.84 6.35] stage_load=[3.26 5.61 6.25]`
  - `RACE_READING cmd/ailang-worldd reading=3 added=0.00s base_load=[3.71 5.48 6.18] stage_load=[8.90 6.53 6.53]`
  - `RACE_BUDGET cmd/ailang-worldd added_min=0.00s cap=15s readings=4.68,2.44,0.00`
  - `RACE_READING host/daemon reading=1 added=0.03s base_load=[7.49 6.39 6.48] stage_load=[6.79 6.28 6.44]`
  - `RACE_READING host/daemon reading=2 added=0.00s base_load=[6.49 6.22 6.42] stage_load=[6.05 6.14 6.39]`
  - `RACE_READING host/daemon reading=3 added=0.04s base_load=[5.56 6.04 6.35] stage_load=[5.56 6.04 6.35]`
  - `RACE_BUDGET host/daemon added_min=0.00s cap=12s readings=0.03,0.00,0.04`
  - `TestOperatorFinishRouteWorker` under `-race`: reading 1 base 15.68s → stage 20.06s (+4.38s); reading 2 base 13.73s → stage 16.15s (+2.42s); reading 3 base 19.64s → stage 15.82s (+0.00s).
  - focused `accept.sh outside`: test-compile OK; cmd-focused OK 58s load=[9.90 7.70 6.98]; store-focused OK 2s load=[6.71 7.20 6.84]; worktree-whole OK 3s; daemon-focused OK 31s load=[6.50 7.15 6.83]; surface-focused OK 1s load=[5.19 6.77 6.70]; surface-whole OK 5s; `outside-1777`: cmd-1777 OK 21s load=[5.36 5.98 6.33]; store-1777 OK 1s load=[5.13 5.90 6.29]; worktree-1777 OK 1s load=[5.52 5.97 6.31]; daemon-1777 OK 1s load=[5.52 5.97 6.31]; surface-1777 OK 1s load=[5.52 5.97 6.31]; guards: verifygate-plain recorded rc=0 fails=0 154s load=[5.52 5.97 6.31]; broker-subprocess recorded rc=0 fails=0 11s load=[5.50 5.29 5.94]; compare-verifygate-plain OK (stage 0 base 0).
- M1 (`outside.M1.focused.qRvkBg`, `accept.M1.outside-race.CFRETi`):
  - `RACE_READING cmd/ailang-worldd reading=1 added=3.79s base_load=[9.76 6.35 6.16] stage_load=[10.72 6.86 6.35]`
  - `RACE_READING cmd/ailang-worldd reading=2 added=4.46s base_load=[9.51 7.06 6.45] stage_load=[7.40 6.75 6.36]`
  - `RACE_READING cmd/ailang-worldd reading=3 added=0.94s base_load=[5.70 6.39 6.24] stage_load=[4.59 6.09 6.13]`
  - `RACE_BUDGET cmd/ailang-worldd added_min=0.94s cap=15s readings=3.79,4.46,0.94`
  - `RACE_READING host/daemon reading=1 added=0.00s base_load=[5.57 6.19 6.17] stage_load=[5.36 6.14 6.15]`
  - `RACE_READING host/daemon reading=2 added=0.07s base_load=[5.07 6.05 6.12] stage_load=[5.15 6.05 6.12]`
  - `RACE_READING host/daemon reading=3 added=0.00s base_load=[5.37 6.08 6.13] stage_load=[5.26 6.05 6.11]`
  - `RACE_BUDGET host/daemon added_min=0.00s cap=12s readings=0.00,0.07,0.00`
  - `TestOperatorFinishRouteWorker` under `-race`: reading 1 base 13.74s → stage 16.94s (+3.20s); reading 2 base 13.53s → stage 17.62s (+4.09s); reading 3 base 14.04s → stage 14.97s (+0.93s).
  - focused `accept.sh outside`: test-compile OK; cmd-focused OK 42s load=[5.97 5.26 5.83]; store-focused OK 4s load=[5.05 5.09 5.73]; worktree-whole OK 4s; daemon-focused OK 31s load=[5.53 5.19 5.76]; surface-focused OK 1s load=[10.00 6.34 6.16]; surface-whole OK 4s; `outside-1777`: cmd-1777 OK 18s load=[5.00 5.98 6.09]; store-1777 OK 2s load=[4.27 5.77 6.01]; worktree-1777 OK 1s load=[4.25 5.74 6.00]; daemon-1777 OK 1s load=[4.25 5.74 6.00]; surface-1777 OK 1s load=[4.25 5.74 6.00]; guards: verifygate-plain recorded rc=0 fails=0 160s load=[4.25 5.74 6.00]; broker-subprocess recorded rc=0 fails=0 7s load=[5.60 5.39 5.78]; compare-verifygate-plain OK (stage 0 base 0).
- **Totals.** By the minimum-reading rule: cmd **+0.94 s** at M1 and **+0.00 s** at M3 (cap 15 s), daemon **+0.00 s** on both (cap 12 s); every reading is printed above. Read per test, the 8 push rows cost **0.93–4.38 s** of `-race` time on `TestOperatorFinishRouteWorker` across the six paired readings (M3's reading 3 shows +0.00 s only because its base ran at a load spike, 19.64 s), at most 4.4 s against the 15 s cap; daemon is unchanged (S11 adds no daemon test; `surface_operator_read.go` changes only status strings). **PENDING — controller to measure:** `/bin/bash $S/outside.sh $S/st-M3 M3 whole` (whole cmd/daemon/store/verifygate/broker/surfacepage/worktree TEXT fail-set compares and the 900 s race bound; the S10e merge CI run 46290896974 is the reference).
- **New tests in `cmd/ailang-worldd` and `host/daemon`.** No new top-level test in either package: S11 adds 8 subtests to `TestOperatorFinishRouteWorker` (`push/expired`, `push/expires-at-dispatch`, `push/remote-moved`, `push/pre-dispatch-fence`, `push/dispatched-unproven`, `push/race-rejected`, `push/lost-response-reconciled`, `push/once`; 0.02–0.22 s each in a plain run, their `-race` cost is the route test's delta above) and no daemon test. New tests elsewhere: `host/store` `TestOperatorFinishPushDispatch` (12 subtests), `host/worktree` `TestPushIsolatedAppliesConfigAndNeverForces` (0.22 s plain).
- **Plain timing.** `go test -v -run '^TestOperatorFinishRouteWorker$'` on `st-M1`: PASS 15.01 s with all 8 push rows PASS (`push/once` 0.22 s, `push/race-rejected` 0.19 s, the rest 0.02–0.13 s).

- **Chrome walkthroughs** (`outside.sh <stage> <M> chrome`, `CHROME_READINGS=3`): each reading runs the base tree's `TestOperatorStartWalkthroughInChrome` and `TestOperatorFinishWalkthroughInChrome` (both exist at this base), then the stage's two walkthroughs and `TestOperatorFakePresetEligibility`, then one more stage reading of the finish walkthrough with `TMPDIR` under a 1777 parent. S11 changes no JS; the finish walkthrough reads the reworded QUICKSTART verified fixture (M1) and the reworded expired line (M3) and compares them with the daemon's `reason`.
- M3 (`outside.M3.chrome.lGlwHG`):
  - `CHROME_READING start base 1 --- PASS: TestOperatorStartWalkthroughInChrome (7.04s) load=[5.33 5.26 5.92]`
  - `CHROME_READING start stage 1 --- PASS: TestOperatorStartWalkthroughInChrome (6.75s) load=[4.57 5.10 5.85]`
  - `CHROME_READING finish base 1 --- PASS: TestOperatorFinishWalkthroughInChrome (5.72s) load=[5.33 5.26 5.92]`
  - `CHROME_READING finish stage 1 --- PASS: TestOperatorFinishWalkthroughInChrome (5.78s) load=[4.57 5.10 5.85]`
  - `CHROME_READING start base 2 --- PASS: TestOperatorStartWalkthroughInChrome (6.59s) load=[4.22 5.00 5.80]`
  - `CHROME_READING start stage 2 --- PASS: TestOperatorStartWalkthroughInChrome (6.65s) load=[3.95 4.90 5.75]`
  - `CHROME_READING finish base 2 --- PASS: TestOperatorFinishWalkthroughInChrome (5.68s) load=[4.22 5.00 5.80]`
  - `CHROME_READING finish stage 2 --- PASS: TestOperatorFinishWalkthroughInChrome (5.93s) load=[3.95 4.90 5.75]`
  - `CHROME_READING start base 3 --- FAIL: TestOperatorStartWalkthroughInChrome (11.55s) load=[4.16 4.90 5.73]`
  - `CHROME_READING start stage 3 --- PASS: TestOperatorStartWalkthroughInChrome (6.73s) load=[4.47 4.94 5.73]`
  - `CHROME_READING finish base 3 --- PASS: TestOperatorFinishWalkthroughInChrome (5.84s) load=[4.16 4.90 5.73]`
  - `CHROME_READING finish stage 3 --- PASS: TestOperatorFinishWalkthroughInChrome (5.67s) load=[4.47 4.94 5.73]`
  - `CHROME_PAIRED start base=2/3 stage=3/3 finish base=3/3 stage=3/3`
  - `CHROME_READING finish-1777 stage --- PASS: TestOperatorFinishWalkthroughInChrome (5.50s) load=[5.16 5.08 5.77]`
- M1 (`outside.M1.chrome.bO0T68`):
  - `CHROME_READING start base 1 --- PASS: TestOperatorStartWalkthroughInChrome (7.12s) load=[5.13 5.30 5.75]`
  - `CHROME_READING start stage 1 --- PASS: TestOperatorStartWalkthroughInChrome (6.70s) load=[6.07 5.49 5.81]`
  - `CHROME_READING finish base 1 --- PASS: TestOperatorFinishWalkthroughInChrome (5.97s) load=[5.13 5.30 5.75]`
  - `CHROME_READING finish stage 1 --- PASS: TestOperatorFinishWalkthroughInChrome (8.10s) load=[6.07 5.49 5.81]`
  - `CHROME_READING start base 2 --- PASS: TestOperatorStartWalkthroughInChrome (7.36s) load=[5.74 5.45 5.79]`
  - `CHROME_READING start stage 2 --- PASS: TestOperatorStartWalkthroughInChrome (6.73s) load=[5.52 5.41 5.77]`
  - `CHROME_READING finish base 2 --- PASS: TestOperatorFinishWalkthroughInChrome (6.93s) load=[5.74 5.45 5.79]`
  - `CHROME_READING finish stage 2 --- PASS: TestOperatorFinishWalkthroughInChrome (5.97s) load=[5.52 5.41 5.77]`
  - `CHROME_READING start base 3 --- PASS: TestOperatorStartWalkthroughInChrome (6.72s) load=[5.36 5.38 5.75]`
  - `CHROME_READING start stage 3 --- PASS: TestOperatorStartWalkthroughInChrome (6.72s) load=[4.68 5.23 5.69]`
  - `CHROME_READING finish base 3 --- PASS: TestOperatorFinishWalkthroughInChrome (5.74s) load=[5.36 5.38 5.75]`
  - `CHROME_READING finish stage 3 --- PASS: TestOperatorFinishWalkthroughInChrome (5.86s) load=[4.68 5.23 5.69]`
  - `CHROME_PAIRED start base=3/3 stage=3/3 finish base=3/3 stage=3/3`
  - `CHROME_READING finish-1777 stage --- PASS: TestOperatorFinishWalkthroughInChrome (5.87s) load=[4.96 5.26 5.69]`

- **CI.** `.github/workflows/ci.yml` sets neither `WORLD_CHROME` nor `WORLD_REQUIRE_PASSKEY_BROWSER` (re-checked at this base: no match for `WORLD_CHROME|PASSKEY_BROWSER|chrome`), so both walkthroughs are counted skips in CI; the Chrome legs here are rig evidence only. S11 changes no JS, HTML or CSS.
- **No new test depends on wall time.** The push rows run on the rig's injected `f.now` (the daemon's `ApprovalClock` and the runner's `src.clock`): the card's expiry is exactly `card.ExpiresAt`, the "expires at dispatch" row moves the clock to it from inside F6's report read (`reportFetched`), and every runner write keeps its own 1 s `operatorContext` budget. The turn is the production `runFinishTurn` with nil stop and tick channels, so `runnerTick`'s 1 s heartbeat never runs. No `time.Sleep`, no `time.After`.

### 1.4 Production callers

`callers.sh` (§6) re-measured every row of the S10e plan's §1.4 table on this base export and on each stage, printed `CALLER_CENSUS_CONTROL injected=1` (one injected `PutVerbRequest` line in a scratch tree moves the count by exactly one), the hook control (`+var testSeam = func() {}` counts 1) and the production-files control (one changed non-test Go file in a scratch pair counts 1). Every base count equals the S10e plan's M2 column (the script asserts it); the stage column is asserted too, and M3 equals M1 on every row.

| Census row (non-test Go call sites; `func` and comment lines excluded) | Pattern | S10e plan M2 | Base `c0e597a6` | M1 | M3 |
|---|---|---:|---:|---:|---:|
| `request` | `\.RequestOperatorAction\(` | 1 | 1 | 1 | 1 |
| `judge` | `\.JudgeOperatorAction\(` | 1 | 1 | 1 | 1 |
| `store-confirm` | `db\.ConfirmOperatorAction\(\|\.ConfirmOperatorAction\(ctx` | 1 | 1 | 1 | 1 |
| `claim` | `\.ClaimOperatorAction\(` | 2 | 2 | 2 | 2 |
| `private-entry` | `runEpisodeFinishWithPrep\(` | 1 | 1 | 1 | 1 |
| `local-commit` | `(\.git\|in\.git)\.commit\(` | 1 | 1 | 1 | 1 |
| `attended-commit` | `worktree\.CommitWithCommitter\(` | 1 | 1 | 1 | 1 |
| `worktree-push` | `worktree\.Push\(` | 1 | 1 | 1 | 1 |
| `worktree-push-isolated` | `worktree\.PushIsolated\(` | — | 0 | 1 | 1 |
| `dispatch-push` | `seam\.Push\(` | 1 | 1 | 1 | 1 |
| `dispatch-label` | `seam\.CreateLabel\(` | 1 | 1 | 1 | 1 |
| `dispatch-view-pr` | `seam\.ViewPR\(` | 1 | 1 | 1 | 1 |
| `dispatch-create-pr` | `seam\.CreatePR\(` | 1 | 1 | 1 | 1 |
| `finish-record` | `Phase: "record"` | 1 | 1 | 1 | 1 |
| `finish-detach` | `finishDetach\(` | 2 | 2 | 2 | 2 |
| `finish-revoke` | `revoke\(\)` | 2 | 2 | 2 | 2 |
| `v3-put` | `\.PutVerbRequest\(` | 2 | 2 | 2 | 2 |
| `v3-consume` | `\.ConsumeVerbRequest\b` | 1 | 1 | 1 | 1 |
| `card-live-read` | `\.OperatorCardLive\(` | 1 | 1 | 1 | 1 |
| `card-live-guard` | `operatorCardLive\(` | 3 | 3 | 3 | 3 |
| `card-link` | `\.LinkOperatorFinishCard\(` | 1 | 1 | 1 | 1 |
| `card-read` | `\.OperatorFinishCard\(` | 4 | 4 | 5 | 5 |
| `card-select` | `\.NextOperatorFinishCard\(` | 1 | 1 | 1 | 1 |
| `finish-select` | `\.NextOperatorFinish\(` | 1 | 1 | 1 | 1 |
| `label-probe-site` | `"label", "list"` | 2 | 2 | 2 | 2 |
| `auth-prepare` | `\.prepare\(ctx\)` | 2 | 2 | 2 | 2 |
| `reusable-approval` | `finishReusableApproval\(` | 1 | 1 | 1 | 1 |
| `poll-verb` | `pollVerbRequest\(` | 2 | 2 | 2 | 2 |
| `recheck-verb` | `authority\.RecheckVerb\(` | 1 | 1 | 1 | 1 |
| `decision-read-back` | `readBackFinishDecision\(` | 2 | 2 | 2 | 2 |
| `live-runner` | `liveRunner\(` | 4 | 4 | 6 | 6 |
| `push-reservation` | `\.ReserveOperatorFinishPush\(` | 1 | 1 | 1 | 1 |
| `read-back-turn` | `readBackFinishCard\(` | 1 | 1 | 1 | 1 |
| `pre-dispatch-fence` | `finishPreDispatchFence\(` | 1 | 1 | 2 | 2 |
| `cancel-unstarted` | `\.CancelUnstartedOperatorAction\(` | 1 | 1 | 1 | 1 |
| `verb-request-read` | `\.VerbRequest\(ctx` | 5 | 5 | 5 | 5 |
| `card-expiry` | `\.ExpireOperatorFinishCard\(` | 1 | 1 | 1 | 1 |
| `expiry-turn` | `expireFinishCard\(` | 1 | 1 | 1 | 1 |
| `confirm-href-writer` | `\.ConfirmHref = ` | 1 | 1 | 1 | 1 |
| `confirm-href-template` | `\.Status\.ConfirmHref` | 1 | 1 | 1 | 1 |
| `consume-finish` | `\.consumeFinish\(` | — | 1 | 1 | 1 |
| `finish-turn` | `finishTurn\(` | — | 0 | 1 | 1 |
| `push-turn` | `\.pushFinish\(` | — | 0 | 1 | 1 |
| `push-select` | `\.NextOperatorFinishPush\(` | — | 0 | 1 | 1 |
| `push-begin` | `\.BeginOperatorFinishPush\(` | — | 0 | 1 | 1 |
| `push-observe` | `observeFinishPush\(` | — | 0 | 2 | 2 |
| `step-observe` | `\.ObserveOperatorStep\(` | — | 2 | 3 | 3 |
| `remote-boundary` | `remoteBoundary\(` | — | 0 | 2 | 2 |
| `remote-ref-parse` | `finishRemoteRef\(` | — | 0 | 2 | 2 |
| `production-test-hooks` | hook fields | — | — | 0 | 0 |
| `production-files-changed` | non-test Go, embedded `.js`/`.html`/`.css` under `cmd host` (exact list asserted) | — | — | 9 | 9 |
| subprocess and context-root sites (`exec.Command*`, `.RunIsolated`, `context.Background/TODO/WithoutCancel`) | — | 90 | 90 | 90 (identical list) | 90 (identical list) |

- **The one new remote write has one production caller**, reached only after the reservation and the read-back's card: `worktree.PushIsolated` 0 → 1 (`pushFinish`), after `NextOperatorFinishPush` (the reserved push), `OperatorFinishCard` (the frozen card), the exact remote-ref read, F6 (`finishPreDispatchFence` 1 → 2) and `BeginOperatorFinishPush` 0 → 1 (the write-ahead record, under `liveRunner` 4 → 6 with the receipt). Every terminal remote seam keeps its one caller (`worktree.Push`, `seam.Push`, `seam.CreateLabel`, `seam.ViewPR`, `seam.CreatePR`, `Phase: "record"` 1/1; `finishDetach`, `revoke()` 2/2): S11 opens no label, PR, record, detach or revoke.
- No new subprocess site: the exact-ref read runs through the runner's existing isolated Git (`operatorFinishGit.git`, whose `worktree.RunIsolated` line is already counted), and `PushIsolated` runs through `host/worktree`'s existing `runGit` `exec.CommandContext` with `childenv.Scrubbed` (no new `exec.Command`; whole `TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential` rc 0 on both stages).

### 1.5 Decisions and premises, settled first

**M1 is the push and was built and measured first** (directive: not displaceable). Its production code compiled and vetted on the first build; `TestOperatorFinishRouteWorker` passed after three test-side fixes to the new rows (the rig's bare clone already holding the episode branch, §1.5; a lost-response row that set a ref to an object the bare remote lacked; the installed runner record re-pinned to the new fake git). Every later step (M3, the tools, the ledgers) was done after it was green.

**The receipt shape fits schema 10 with no migration and no new action state.** `operator_schema.sql` (schema 10) already admits `operator_action_steps.kind = 'push'`, phases `reserved`/`observed`, a free `version` and a receipt only on `observed` (`CHECK (phase <> 'reserved' OR receipt IS NULL)`). S11 uses them as a three-version step: **version 1 reserved** = admitted, never dispatched (S10c's `ReserveOperatorFinishPush`, unchanged); **version 2 reserved** = dispatched, written **before** the push (`BeginOperatorFinishPush`, one CAS `UPDATE … SET version=2 WHERE … phase='reserved' AND version=1 AND owner=?` joined to the awaiting action at its CAS and its exact linked card receipt, refused at or after `card.ExpiresAt`); **observed (version 3)** = the receipt `{"state":"pushed","remote","ref","sha","before"}` through the existing `ObserveOperatorStep`. The action stays `awaiting-pr-confirmation` throughout: **no operator-action state or transition is added or changed**, so attended PR #745's `operatoraction_drift_test.go` and its sketch need no update in this PR. No `serve` restart is needed beyond the usual binary upgrade (no schema bump).

**Crash windows (design §3.3 Git push, §6 crash/double runner).** (a) A crash before the write-ahead record leaves version 1: nothing was sent (the record precedes the push), so the next turn may dispatch while the card is fresh. (b) A crash after it, before or during the push, leaves version 2: the next turn only reads the exact ref; `card.SHA` there is the push (recorded, `Before` empty because the pre-dispatch read was lost), anything else is uncertain and the runner never pushes again — "a different or missing ref after an uncertain response is no proof of non-execution" (design §3.3). (c) A crash after the push and before the receipt is (b) with the ref at `card.SHA`: recorded, no second dispatch. Rows `push/dispatched-unproven` (b, ref absent), `push/lost-response-reconciled` (c) and `push/race-rejected` (b reached by a real rejected push) measure all three; the pushed row ends with a second turn that selects nothing.

**The remote ref rule.** The approved branch is the episode's own new branch (`start.Branch`); the runner accepts it absent or already at `card.SHA` and refuses any other value **before** F6 and before any write (`errOperatorFinishRemoteMoved`). This is stricter than the terminal's F7 (which fast-forwards from an ancestor, `episode_finish_dispatch.go:168`), deliberately: a runner never adopts a branch some other writer created. A move **between** the read and the push is caught by Git itself (non-force), leaving the step dispatched and uncertain (`push/race-rejected`, where the fake git moves the ref to an unrelated commit just before the real push).

**Rig premise corrected.** The route rig's bare remote is `git clone --bare` of the source repository taken after the start (`operator_finish_route_test.go:53`), so it already holds `refs/heads/world/ep` at the base commit — a real GitHub remote does not have the episode's branch before the push. The push rows delete that ref once at their start (the only rig change), and `push/remote-moved` re-creates it at the base to measure the refusal.

**Expiry at dispatch (judge-454 N2) and the reserved push's own deadline.** The write admission deadline is the card's signed expiry (S10b plan §8 item 0, `ReserveOperatorFinishPush`'s comment): `NextOperatorFinishPush` offers an admitted (version 1) push only while its card is fresh, and `BeginOperatorFinishPush` re-checks `now < card.ExpiresAt` at dispatch with the injected clock (`push/expired`, `push/expires-at-dispatch`). A dispatched (version 2) push is offered after expiry too, only for read-only reconciliation (design §4.3 step 4: "An in-flight remote request can still be reconciled after expiry"). An admitted push whose card expired before dispatch is **not** expired by S11: S10d's assertions that "a reserved push is never expired" (`host/store/operator_finish_expiry_test.go:13`, `readback/reserved-not-expired`) are kept, the action keeps its commit, and its status says "the push is admitted until the card expires" (true before and after). Its terminal transition is S11b's (§8).

**Reuse, not a second implementation.** `worktree.PushIsolated` is `worktree.Push` with leading `-c` options and `RunIsolated`'s scrubbed environment: both call one `push()` with the same destination validation and the same `push <remote> <sha>:refs/heads/<branch>` argv. The exact-ref parser is the terminal `RemoteHead`'s, extracted as `finishRemoteRef` (two callers). The credential boundary is readiness's, extracted from `operatorFinishAuth.prepare` as `remoteBoundary` (two callers; `TestOperatorFinishAuth`, `…AuthInstall` and `…ToolPins` pass unchanged). The runner never calls the terminal's `finishDispatchOutcome`: that path pushes, labels and opens a PR in one call and fast-forwards from an ancestor, which the runner's per-step receipts and stricter ref rule do not allow.

**What the card shows for an unproven dispatch (carried).** While a push step is at version 2 and the remote does not show `card.SHA`, the runner refuses on every turn with `errOperatorFinishPushUncertain` and never pushes again, but the action card and `finish-status` still print the verified line (`push/dispatched-unproven` asserts exactly that, so the carry is pinned); S11b adds the dispatched/uncertain line (§8 item 4).

**Refusal remedies.** `finishRefusal` gains the two new classes first, so the runner prints `the approved branch already exists on the remote at another commit; the local commit is retained and nothing was pushed` and `the push was dispatched and its outcome is not proven; the local commit is retained and the runner never pushes it again`, as QUICKSTART prints. An expiry at dispatch is `errOperatorFinishApproval` (the confirmation no longer admits the push).

**M3: reword, and why the successor finish is carried (measured).** The expired line's "review the finish again for a fresh confirmation" cannot be followed: on the expired episode `finishInputs` succeeds but `frozen` returns `errOperatorFinishReview` (`operator_finish_manifest.go:33`: no uncommitted path) and `finishCatalogue` drops the episode. The S10d expiry row now asserts exactly that, after the expiry transition, on every expiry row (`readback/expired-pending`, `readback/expired`, `card/restart-expired`). A successor needs the review to admit a committed-but-unpushed HEAD, the commit step reused without a second commit, the checks carried as receipts (design §3.3 "Fresh approval required", §4.3 step 5) and a fresh linked card — a change to the finish inputs, the local-commit step and the action's dedup keys that is larger than M2 and belongs after M2's seam work. M3 therefore rewords the product (both producers, QUICKSTART and every test pinning the text) so it makes no promise it refuses, and carries the successor to S11b with this evidence.

**Premises found false or corrected.**
- **The verified line's "the runner does not push yet"** (S10c, `operator_finish_runner.go:396`, `surface_operator_read.go:160` at base) is false once M1 lands: reworded in M1 to "the push is admitted until the card expires" (both producers, both QUICKSTART fixtures, `operator_finish_readback_test.go:293,315`; the Chrome walkthrough reads the QUICKSTART fixture and follows).
- **"Reuse the terminal path's tested seams" for the PR** (directive M2): the one `ViewPR` seam cannot reconcile a PR to design §3.3's contract (above); M2 is cut rather than shipped weaker or duplicated.
- **The finish record seam for a runner** (design §4.3 step 6): the NEW `record-observed` admission does not exist at base; the daemon's record route validates the approval's expiry (W28). S11b.
- **The rig's bare remote** holds the episode branch at base (above).
- `gofmt -l host cmd` lists `host/daemon/surface_conversation.go` on the **base** export too: pre-existing, not touched; the gofmt gate covers the touched files only.

## 2. Milestones and gates

| Gate | Measurement and stop condition |
|---|---|
| 1. Scope and boundaries | `changed-M1` (15 files) and `changed-M3` (17 files) must equal the snapshot STATUS exactly. `callers.sh`: every census row at its asserted base and stage count, exactly the 9 listed production files changed, hooks 0, the subprocess and context-root inventory identical (90). The new remote write `worktree.PushIsolated` has one caller, after the reservation, the card, the exact-ref read, F6 and the write-ahead record. No `.ail`, schema, JS, HTML or CSS change. |
| 2. Refusals with unchanged state | Every `push/*` refusal row asserts its class (`errors.Is` and the printed `finishRefusal` remedy) **and** that nothing changed: the bare remote's `for-each-ref` output, the fake git push log, the eight-part state (credentials and world stores, the local branch ref, the bare HEAD and refs, the effect trace, the child marker, check/outcome counts), `cardRows` (finish actions, the v3-card step, V3 rows, the push step's identity, phase, version and owner) and the action card's verified line. Store refusals (`TestOperatorFinishPushDispatch`, 11 rows) assert `cardState` unchanged. The race row asserts the step at version 2 and one push in the log, then a second turn that dispatches nothing. |
| 3. Operating envelope | Whole `host/verifygate` and the broker subprocess-site test on every gate leg (`outside.sh` `guards`), the 1777-parent runs (route test, store, worktree, daemon, surfacepage), the paired race budgets (cmd ≤ 15 s, daemon ≤ 12 s, minimum of three paired readings) and ≥ 3 paired Chrome readings per stage with `uptime`. |
| 4. Product verification and hand-off | gofmt (touched files), build, native and Linux vet, test compile, pinned `verify_ail.sh`, the census, scope, semantic-law inventory overlap, `scripts/semantic_share.sh` on the committed-style stage, TEXT fail-set compares. The §7 replay must print `FINAL_APPLY_RC 0`. |
| 5. Mutation disposition | Every new branch has a named mutant anchored to the diff, run against the row that names it (rule 3n, 3i); an edit that did not apply or does not compile is `INSTRUMENT-FAILURE`; the must-live control must survive. |

The controller may commit M1 alone if any M3 gate fails (`PLAN_LAST_MILESTONE=M1`). M1 has no dependency on M3; M3's text applies on top of M1.

## 3. Operator output

- **After a key confirms the card** (S10c), the action card and `finish-status` print `Local commit COMMIT-SHA retained; PR confirmation REQUEST-ID verified; the push is admitted until the card expires` (was "…, and the runner does not push yet"; both QUICKSTART fixtures `operator-finish-readback-fixture` and `operator-finish-browser-verified-fixture` follow).
- **After the runner's next turn** (M1) they print `local commit COMMIT-SHA pushed to refs/heads/BRANCH; PR confirmation REQUEST-ID verified; the runner does not open the pull request yet` (new QUICKSTART fixture `<!-- operator-finish-pushed-fixture -->`), and the approved branch exists on the remote at exactly the commit. A refused push prints one of the two new remedies (§1.5) and changes nothing.
- **An expired card** (M3) prints `local commit COMMIT-SHA retained; PR confirmation REQUEST-ID expired before the push was admitted; the commit stays local and unpushed, and the World app does not offer a fresh finish review for a committed worktree yet`; QUICKSTART no longer says "so a fresh `episode finish` review can be requested" and explains that the review covers only uncommitted changes.
- **Rule 3k.** `TestOperatorFinishRouteWorker/push/once` reads the pushed fixture, substitutes only `COMMIT-SHA`, `REQUEST-ID` and `BRANCH`, and compares it with the daemon's `reason` and the `finish-status` output exactly; `readback/reserved` does the same for the verified line, every expiry row for the expired line, and `TestOperatorFinishWalkthroughInChrome` reads the browser verified fixture and enters the finish line exactly as printed.

## 4. Acceptance, timing and fail sets

All commands run outside a sandbox with the pinned tools from `env.sh`. Every Go test run gets its own isolated `AILANG_STATE_DIR`/`AILANG_CACHE_DIR`. Each wrapper prints `LEG` lines, a firing parser control and `GATE_RESULT`, then `ALL_DONE` last. Return code 1 is an issue, 2 an instrument failure, 77 pending evidence. Every command is bounded by `bounded.py` (no GNU `timeout` on this rig).

````bash outside-commands
STATE="$HOME/.ailang/state/world-iter457"
S="$STATE/plan-scratch"
for M in M1 M3; do
  /bin/bash "$S/gates.sh" "$S/st-$M" "$M" local
  OUTSIDE_SKIP_NAMED=1 /bin/bash "$S/outside.sh" "$S/st-$M" "$M" focused
  OUTSIDE_SKIP_GUARDS=1 CHROME_READINGS=3 /bin/bash "$S/outside.sh" "$S/st-$M" "$M" chrome
done
# The named ledgers, each with a fresh log directory:
/bin/bash "$S/named-mutants.sh" "$S/st-M3" "$S/named-repeat-M3-$(date +%s)" M3
/bin/bash "$S/named-mutants.sh" "$S/st-M1" "$S/named-repeat-M1-$(date +%s)" M1
/bin/bash "$S/commit-guards.sh" "$S/st-M3" "$S/commit-guards-repeat-$(date +%s)"
# PENDING for the controller (whole packages, 30+ min each on this rig):
/bin/bash "$S/outside.sh" "$S/st-M3" M3 whole
````

Measured receipts (raw logs beside each `legs.txt`; `$S` = `$HOME/.ailang/state/world-iter457/plan-scratch`):

- `gates.sh st-M1 M1 local`, `gates.M1.ZHgHmX`:

````text
LEG scope OK 15 files
LEG gofmt OK 0s
LEG build OK 2s
LEG vet OK 2s
LEG linux-vet OK 6s
LEG test-compile OK 7s
LEG verify-ail OK 26s
LEG semantic-inventory-overlap OK 0s
LEG caller-census OK 7s
LEG accept-fast OK 26s
GATE_RESULT issue=0
ALL_DONE
````

- `gates.sh st-M3 M3 local`, `gates.M3.Zrd5q3`:

````text
LEG scope OK 17 files
LEG gofmt OK 0s
LEG build OK 2s
LEG vet OK 2s
LEG linux-vet OK 6s
LEG test-compile OK 7s
LEG verify-ail OK 36s
LEG semantic-inventory-overlap OK 0s
LEG caller-census OK 6s
LEG accept-fast OK 34s
GATE_RESULT issue=0
ALL_DONE
````

- `outside.sh st-M3 M3 focused` (`OUTSIDE_SKIP_NAMED=1`; the ledger ran separately), `outside.M3.focused.GK2i1y`:

````text
LEG accept rc=0 ACCEPT_OK M3 outside
LEG accept-race rc=0 ACCEPT_OK M3 outside-race
LEG accept-1777 rc=0 ACCEPT_OK M3 outside-1777
LEG named SKIPPED (OUTSIDE_SKIP_NAMED=1; ledger run separately)
LEG verifygate-plain recorded rc=0 fails=0 154s load=[5.52 5.97 6.31]
LEG broker-subprocess recorded rc=0 fails=0 11s load=[5.50 5.29 5.94]
LEG compare-verifygate-plain OK (stage 0 base 0)
GATE_RESULT issue=0 pending=0
````

- `outside.sh st-M1 M1 focused` (`OUTSIDE_SKIP_NAMED=1`; the ledger ran separately), `outside.M1.focused.qRvkBg`:

````text
LEG accept rc=0 ACCEPT_OK M1 outside
LEG accept-race rc=0 ACCEPT_OK M1 outside-race
LEG accept-1777 rc=0 ACCEPT_OK M1 outside-1777
LEG named SKIPPED (OUTSIDE_SKIP_NAMED=1; ledger run separately)
LEG verifygate-plain recorded rc=0 fails=0 160s load=[4.25 5.74 6.00]
LEG broker-subprocess recorded rc=0 fails=0 7s load=[5.60 5.39 5.78]
LEG compare-verifygate-plain OK (stage 0 base 0)
GATE_RESULT issue=0 pending=0
````

- `scripts/semantic_share.sh --check` and `scripts/test_semantic_share.sh` on a copy of `st-M3` (`$S/semantic-tree`), run read-only against the sprint worktree's git index (`GIT_DIR` = its absolute git dir, `GIT_WORK_TREE` = the copy, `GIT_OPTIONAL_LOCKS=0`; the worktree stayed clean): **check rc 0**, and `# semantic_share arms: 10 passed, 0 failed` (`$S/semantic-M3.out`). No changed file is named by `design_docs/semantic-laws.json` (`gates.sh` `semantic-inventory-overlap OK` on both stages). `commit-guards.sh` runs both scripts again on the committed worktree.
- `commit-guards.sh st-M3` rehearsal 1 (`$S/commit-guards-rehearsal-M3`, load 4.80 5.23 5.68): whole `host/verifygate` + `host/broker` in one `go test -timeout 20m` (ok host/verifygate 175.863s, FAIL host/broker 281.372s): **`COMMIT_GUARDS NEW FAIL SET: host/broker TestWorktreeSnapshotRefusesAConfiguredFilter (load-sensitive list: attribute before retrying)`** — `worktree_delta_test.go:432`, the test's own positive control (`plain git status did not run the clean filter`: Git's racy-clean stat cache skipped the filter). Attributed, not an S11 regression: the test drives `git status` through its own fixture and never reaches `host/worktree`'s push; isolated reruns `6`/6 ok (base-tree 1 ok host/broker 0.620s; base-tree 2 ok host/broker 0.506s; base-tree 3 ok host/broker 0.763s; st-M3 1 ok host/broker 0.699s; st-M3 2 ok host/broker 0.564s; st-M3 3 ok host/broker 0.560s). It is not in the directive's load-sensitive list; reported here for the controller.
- `commit-guards.sh st-M3` rehearsal 2 (`$S/commit-guards-rehearsal-M3b`, load 5.03 6.66 6.39): (ok host/verifygate 174.447s, ok host/broker 275.319s), SEMANTIC_SHARE_NOT_A_WORKTREE (export rehearsal;  the commit run measures it); COMMIT_GUARDS_OK, RC 0.
- QUICKSTART and load-sensitive readers outside the focused selectors, once each, stage then base (`$S/qs-extra.raw`): st-M3 cmd ok  	cmd/ailang-worldd	30.376s; st-M3 daemon ok  	host/daemon	0.951s; base-tree cmd ok  	cmd/ailang-worldd	26.702s; base-tree daemon ok  	host/daemon	0.951s (cmd = `TestOperatorFilesReconcile|TestOperatorWorktreeWindow`, daemon = `TestOperatorAdmissionHTTP`); whole `host/appmanifest` ok on `st-M1` (0.670 s), and in `commit-M3`.
- **`/bin/bash` 3.2.57 rehearsal of every script** (rc): `env.sh` and `selectors.sh` (sourced by every run) 0; `gates.sh` M1 0, M3 0; `accept.sh` fast (inside gates and §7, M1 and M3) 0, outside, outside-race and outside-1777 (inside `outside.sh focused`) 0; `outside.sh` focused M3 0, focused M1 0, chrome M3 0, chrome M1 0; `snapshot.sh` 0 (inside gates and §7); `callers.sh` M1 0, M3 0; `numstat.sh` 0; `commit-guards.sh` 1; `named-mutants.sh` M3 0, M1 0; the §7 `bash apply` block 0 (`FINAL_APPLY_RC 0`). A blank rc is a leg the controller must still run (§4 outside-commands).

## 5. Branch traces and mutation gates

Every id is in `named-mutant-ids.txt` and `mutants.json` (§6) and is run by `named-mutants.sh` on the whole named test function; KILLED requires the named subtest's own `--- FAIL:` line. No Chrome mutant is needed: S11 changes no JS, and no Chrome step reaches the push (the walkthrough ends at the read-back's verified line).

### 5.1 M1 — the push

| Branch (production code) | Killing row | Mutant(s) |
|---|---|---|
| The selector offers an admitted push only while its card is fresh (`NextOperatorFinishPush`, `p.version=1 AND EXISTS … expiresAt > ?`) | `push/expired` (the turn at `card.ExpiresAt` selects nothing, nothing written); store `dispatched-once` | `s11-select-expiry`, `s11-select-expiry-store` |
| The write-ahead record re-checks the card's expiry at dispatch (`BeginOperatorFinishPush`, `now >= card.ExpiresAt`) | `push/expires-at-dispatch` (the clock reaches the expiry during F6's report read: `errOperatorFinishApproval`, no push); store `expired` | `s11-begin-expiry`, `s11-begin-expiry-store` |
| One dispatch only (`… AND version=1 AND owner=?`) | store `dispatched` (a dispatched step is never re-begun), `step-owner` | `s11-begin-version-store`, `s11-begin-owner-store` |
| The exact remote ref is read first and a branch at another commit is refused | `push/remote-moved` (the branch at the base, an ancestor: a fast-forward would succeed without the check) | `s11-skip-remote-moved` |
| F6 at dispatch (`finishPreDispatchFence`, second caller) | `push/pre-dispatch-fence` (the worktree's remote URL changed) | `s11-no-f6` |
| The push names exactly `card.SHA` | `push/once` (argv suffix `push https://github.com/fixture/approved.git <card.SHA>:refs/heads/world/ep`, the bare ref at `card.SHA`) | `s11-push-head` |
| Non-force (`push()` in `host/worktree/push.go`, shared with `worktree.Push`) | `push/race-rejected` (the ref moved to an unrelated commit after the read: the real push is rejected) | `s11-force`, `s11-force-refspec` |
| The write-ahead record precedes the push | `push/race-rejected` (the step must be at version 2 after the rejected push, the class uncertain, and the next turn dispatches nothing) | `s11-receipt-after-dispatch` |
| A dispatched push is reconciled read-only, never dispatched again | `push/dispatched-unproven` (ref absent: uncertain, no push) | `s11-second-dispatch`, `s11-reconcile-unproven` |
| A dispatched push whose ref is at `card.SHA` is recorded without a dispatch | `push/lost-response-reconciled` | `s11-reconcile-inverted` |
| The receipt records the pushed SHA | `push/once` (journal `Pushed` equality) | `s11-receipt-sha` |
| The runner's own turn reaches the push (`runFinishTurn` → `finishTurn`) | `push/once` (driven through `runFinishTurn`) | `s11-turn-wiring` |
| The two new refusal remedies | `push/remote-moved` (`finishRefusal(err) == errOperatorFinishRemoteMoved.Error()`) | `s11-refusal-classes` |
| The pushed line on the action card and in `finish-status` | `push/once` | `s11-status-daemon-pushed`, `s11-status-cli-pushed` |
| The journal decodes only a well-formed observed push receipt | store `dispatched-once` (three malformed receipts refused) | `s11-journal-state`, `s11-journal-sha` |
| `PushIsolated` applies its leading config | `TestPushIsolatedAppliesConfigAndNeverForces` (`protocol.file.allow=never` refuses) | `s11-isolated-config` |
| The verified line no longer promises "does not push yet" | `readback/reserved` (the daemon's line against the test literal and QUICKSTART) | `s11-verified-line` |
| Must-live: the write-ahead record's 1 s write budget | — (no row depends on the budget's size) | `s11-live-begin-budget` (`2 * time.Second`) |

### 5.2 M3 — the expired line

| Branch | Killing row | Mutant(s) |
|---|---|---|
| The `finish-status` expired line (`operator_finish_runner.go`) | `readback/expired` (and the other expiry rows) | `s11m3-cli-expired-line` (the S10d text) |
| The action card's expired line (`surface_operator_read.go`) | `readback/expired` | `s11m3-daemon-expired-line` (the S10d text) |
| The reason the line is true: no fresh review of a committed worktree | every expiry row: `finishInputs` ok, `frozen` = `errOperatorFinishReview`, the catalogue has no entry | — (a product fact this sprint does not change; the successor is S11b's) |

### 5.3 Equivalence and must-live

| Id | Verdict | Why |
|---|---|---|
| `s11-live-begin-budget` | must-live | the write-ahead record's 1 s `operatorContext` is a liveness bound, not a decision; doubling it must not fail any row (it would mean a row depends on wall time) |

No EQUIVALENT-PROVEN pair is needed: no single mutant survived alone. A mutant that pushes HEAD's SHA rather than `card.SHA` would be equivalent by construction (F6 under the episode lock requires `HEAD == card.SHA` immediately before), so the named `s11-push-head` pushes the literal `HEAD` instead and is killed by the destination validation's refusal in `push/once`.

### 5.4 Existing tests and helpers edited

| Test / helper | Change | Strength |
|---|---|---|
| `TestOperatorFinishRouteWorker` (`operator_finish_route_test.go`) | M1: `probe.push(…)` after `probe.readBack(…)`, before the final checks/outcomes assertion | added (8 `push/*` rows); every existing row unchanged and still PASS |
| `readBack` (`operator_finish_readback_test.go`) | M1: the verified line's text at `readback/reserved` and `readback/reserved-not-expired` | same assertion, new text (the old text is false after M1); `s11-verified-line` kills the old producer |
| `expiry` (`operator_finish_expiry_test.go`) | M3: the expired line's text; after the expiry transition, `finishInputs` ok, `frozen` = `errOperatorFinishReview`, no catalogue entry | stronger (the reworded promise is measured on every expiry row) |
| `TestOperatorFinishWalkthroughInChrome` (`operator_finish_chrome_test.go`) | M3: the expired line's text | same assertion, new text |
| `TestPushLocalNeverForces` | unchanged (`Push` keeps its signature and argv) | — |
| `docs/QUICKSTART.md` | M1: the verified fixtures' text, the push paragraph and `<!-- operator-finish-pushed-fixture -->`; M3: the expired fixture and its paragraph | every fixture is read by a test that runs it exactly as printed |
| none deleted | — | — |

### 5.5 Stem selectors and asset inventories

`selectors.sh` (§6) holds every list. For each touched file, the tests in its package whose file stem matches, plus every test that reads `docs/QUICKSTART.md`, the operator card's assets or its status:

| Touched file | Stem-matched and asset tests |
|---|---|
| `cmd/ailang-worldd/operator_finish_push.go`, `operator_finish_push_test.go` (new) | `TestOperatorFinishRouteWorker` (`CMD_ROUTE`; the push rows are its helper) |
| `cmd/ailang-worldd/operator_finish_auth.go` | `TestOperatorFinishAuth`, `TestOperatorFinishAuthInstall`, `TestOperatorFinishToolPins` (`CMD_ADDED`/`CMD_STEM`) |
| `cmd/ailang-worldd/episode_finish_dispatch.go` | no stem file; the terminal dispatch's tests `CMD_DISPATCH` (23 `TestEpisodeFinish*`/`TestFinish*` in `episode_finish{,_m2,_m3}_test.go`, incl. `TestFinishProductionGHArgv`, `TestEpisodeFinishDispatchAC9AC11AC12`) |
| `cmd/ailang-worldd/operator_finish_runner.go` | `TestOperatorFinishReadiness` (`CMD_ADDED`), `CMD_ROUTE` (finish-status) |
| `cmd/ailang-worldd/operator_runner.go` | no stem file; the runner/service neighbours `CMD_STEM` and `CLI_GUARDS` (`TestSessionRootBudgets`, `TestOperatorProductionDeadlines`, `TestCLICredentialWriterSites`) |
| `cmd/ailang-worldd/operator_finish_{route,readback,expiry,chrome}_test.go` | `TestOperatorFinishRouteWorker`; `TestOperatorFinishWalkthroughInChrome` (`CMD_FINISH_CHROME`: counted skip in `accept.sh`, Chrome in `outside.sh chrome`) with its neighbours `TestOperatorStartWalkthroughInChrome`, `TestOperatorFakePresetEligibility` |
| `host/store/operator_finish.go`, `operator_finish_push.go` (new), `operator_finish_dispatch_test.go` (new) | `TestOperatorFinishCompletedLaunch`, `TestOperatorFinishPushReservation`, `TestOperatorFinishPushDispatch` and the S10d store lists (`STORE_ADDED`, `STORE_STEM`, `STORE_GUARDS`: `TestProductionContextRoots`, `TestCredentialsMethodsRequireADeadline`, `TestNoNewDeadlineFreeStoreReads`, `TestOperatorSchema10*`, `TestOperatorStepGuards`, …) |
| `host/worktree/push.go`, `push_test.go` | `TestPushLocalNeverForces`, `TestPushIsolatedAppliesConfigAndNeverForces` (`WORKTREE_STEM`); whole `host/worktree` in `accept.sh outside` |
| `host/daemon/surface_operator_read.go` | no stem file; every `surface_operator*_test.go` test (`DAEMON_ADDED`, `DAEMON_STEM`) and `TestOperatorAdmissionHTTP` (`DAEMON_LOAD`) |
| `docs/QUICKSTART.md` | cmd `CMD_QUICKSTART` (15) and daemon `DAEMON_QUICKSTART` (7) in `accept.sh outside`; whole `host/surfacepage`; `host/broker` and `host/appmanifest` in the commit guards; every route-test row reading a fixture (`card/*`, `readback/*`, `link/*`, expiry rows, `push/once`); both Chrome walkthroughs |

No golden or pinned asset hash covers `card.js`, `app.js`, `confirm.js` or the card page, and S11 changes none of them.

### 5.6 Named mutation ledger

Ledgers: `$S/final-M3/ledger` (every M1 and M3 id on `st-M3`; `final-M3.out`) and `$S/final-M1/ledger` (the M1 ids on `st-M1`, the M3 ids `SKIPPED (other milestone)`; `final-M1.out`). Both print `MUTANT_PARSER_CONTROL KILLED SURVIVED WRONG-ROW WRONG-REASON` first (the classifier's firing control), then `UNEXPECTED 0`, `MUTANT_TREE_RESTORED` and `ALL_DONE` (rc 0 both); every id has its log (`<id>.log`) beside the ledger.

**27 ids, final verdicts (M3 column; the M1 ids on `st-M1` agree):** KILLED 26, SURVIVED(must-live) 1 (`s11-live-begin-budget`), EQUIVALENT-PROVEN 0, SURVIVED 0, **INSTRUMENT-FAILURE 0**, WRONG-ROW 0. M1 ledger: KILLED 24, must-live 1, SKIPPED 2 (the two M3 ids). Every kill is the named subtest's own `--- FAIL:` line on a behavioural row (HTTP status, `finish-status`, the bare remote's refs, the push log, the store), never an inventory or grep test. Store mutants are killed by `TestOperatorFinishPushDispatch` rows and, for the same branch, a route row (`s11-begin-expiry`/`-store`, `s11-select-expiry`/`-store`).

| Exact id | Source anchor (stage) | Named test | Required subtest | M1 stage | M3 stage |
|---|---|---|---|---|---|
| `s11-begin-expiry` | `host/store/operator_finish_push.go:57` | `TestOperatorFinishRouteWorker` | `push/expires-at-dispatch` | KILLED | KILLED |
| `s11-begin-expiry-store` | `host/store/operator_finish_push.go:57` | `TestOperatorFinishPushDispatch` | `expired` | KILLED | KILLED |
| `s11-select-expiry` | `host/store/operator_finish_push.go:41` | `TestOperatorFinishRouteWorker` | `push/expired` | KILLED | KILLED |
| `s11-select-expiry-store` | `host/store/operator_finish_push.go:41` | `TestOperatorFinishPushDispatch` | `dispatched-once` | KILLED | KILLED |
| `s11-begin-version-store` | `host/store/operator_finish_push.go:65` | `TestOperatorFinishPushDispatch` | `dispatched` | KILLED | KILLED |
| `s11-begin-owner-store` | `host/store/operator_finish_push.go:65` | `TestOperatorFinishPushDispatch` | `step-owner` | KILLED | KILLED |
| `s11-no-f6` | `cmd/ailang-worldd/operator_finish_push.go:110` | `TestOperatorFinishRouteWorker` | `push/pre-dispatch-fence` | KILLED | KILLED |
| `s11-skip-remote-moved` | `cmd/ailang-worldd/operator_finish_push.go:107` | `TestOperatorFinishRouteWorker` | `push/remote-moved` | KILLED | KILLED |
| `s11-push-head` | `cmd/ailang-worldd/operator_finish_push.go:126` | `TestOperatorFinishRouteWorker` | `push/once` | KILLED | KILLED |
| `s11-force` | `host/worktree/push.go:30` | `TestOperatorFinishRouteWorker` | `push/race-rejected` | KILLED | KILLED |
| `s11-force-refspec` | `host/worktree/push.go:30` | `TestOperatorFinishRouteWorker` | `push/race-rejected` | KILLED | KILLED |
| `s11-receipt-after-dispatch` | `cmd/ailang-worldd/operator_finish_push.go:113` | `TestOperatorFinishRouteWorker` | `push/race-rejected` | KILLED | KILLED |
| `s11-second-dispatch` | `cmd/ailang-worldd/operator_finish_push.go:100` | `TestOperatorFinishRouteWorker` | `push/dispatched-unproven` | KILLED | KILLED |
| `s11-reconcile-unproven` | `cmd/ailang-worldd/operator_finish_push.go:102` | `TestOperatorFinishRouteWorker` | `push/dispatched-unproven` | KILLED | KILLED |
| `s11-reconcile-inverted` | `cmd/ailang-worldd/operator_finish_push.go:102` | `TestOperatorFinishRouteWorker` | `push/lost-response-reconciled` | KILLED | KILLED |
| `s11-receipt-sha` | `cmd/ailang-worldd/operator_finish_push.go:137` | `TestOperatorFinishRouteWorker` | `push/once` | KILLED | KILLED |
| `s11-turn-wiring` | `cmd/ailang-worldd/operator_finish_runner.go:417` | `TestOperatorFinishRouteWorker` | `push/once` | KILLED | KILLED |
| `s11-refusal-classes` | `cmd/ailang-worldd/operator_runner.go:188` | `TestOperatorFinishRouteWorker` | `push/remote-moved` | KILLED | KILLED |
| `s11-status-daemon-pushed` | `host/daemon/surface_operator_read.go:162` | `TestOperatorFinishRouteWorker` | `push/once` | KILLED | KILLED |
| `s11-status-cli-pushed` | `cmd/ailang-worldd/operator_finish_runner.go:395` | `TestOperatorFinishRouteWorker` | `push/once` | KILLED | KILLED |
| `s11-journal-state` | `host/store/operator_finish.go:76` | `TestOperatorFinishPushDispatch` | `dispatched-once` | KILLED | KILLED |
| `s11-journal-sha` | `host/store/operator_finish.go:76` | `TestOperatorFinishPushDispatch` | `dispatched-once` | KILLED | KILLED |
| `s11-isolated-config` | `host/worktree/push.go:30` | `TestPushIsolatedAppliesConfigAndNeverForces` | — | KILLED | KILLED |
| `s11-verified-line` | `host/daemon/surface_operator_read.go:160` | `TestOperatorFinishRouteWorker` | `readback/reserved` | KILLED | KILLED |
| `s11-live-begin-budget` | `cmd/ailang-worldd/operator_finish_push.go:114` | `TestOperatorFinishRouteWorker` | — | SURVIVED(must-live) | SURVIVED(must-live) |
| `s11m3-cli-expired-line` | `cmd/ailang-worldd/operator_finish_runner.go:394` | `TestOperatorFinishRouteWorker` | `readback/expired` | SKIPPED | KILLED |
| `s11m3-daemon-expired-line` | `host/daemon/surface_operator_read.go:166` | `TestOperatorFinishRouteWorker` | `readback/expired` | SKIPPED | KILLED |


## 6. Files, guards and gate scripts

| File | M1 | M3 |
|---|---|---|
| `cmd/ailang-worldd/operator_finish_push.go` (new) | `finishTurn`, `pushFinish`, `observeFinishPush`, the two refusal classes | — |
| `cmd/ailang-worldd/operator_finish_push_test.go` (new) | `finishRechecks.push`: the fake git for the bare remote, the 8 `push/*` rows | — |
| `cmd/ailang-worldd/operator_finish_auth.go` | `remoteBoundary` extracted from `prepare` (behaviour kept) | — |
| `cmd/ailang-worldd/episode_finish_dispatch.go` | `finishRemoteRef` extracted from `RemoteHead` | — |
| `cmd/ailang-worldd/operator_finish_runner.go` | `runFinishTurn` → `finishTurn`; the pushed and verified `finish-status` lines | the expired line |
| `cmd/ailang-worldd/operator_runner.go` | `finishRefusal`: the two new classes | — |
| `cmd/ailang-worldd/operator_finish_route_test.go` | `probe.push` after the read-back | — |
| `cmd/ailang-worldd/operator_finish_readback_test.go` | the verified line's text | — |
| `cmd/ailang-worldd/operator_finish_expiry_test.go` | — | the expired line; the measured "no fresh review" |
| `cmd/ailang-worldd/operator_finish_chrome_test.go` | — | the expired line |
| `host/store/operator_finish_push.go` (new) | `OperatorFinishPushed`, `NextOperatorFinishPush`, `BeginOperatorFinishPush` | — |
| `host/store/operator_finish.go` | the journal's `PushKey`, `PushPhase`, `Pushed` | — |
| `host/store/operator_finish_dispatch_test.go` (new) | `TestOperatorFinishPushDispatch` | — |
| `host/worktree/push.go`, `push_test.go` | `PushIsolated` over one shared `push()`; `TestPushIsolatedAppliesConfigAndNeverForces` | — |
| `host/daemon/surface_operator_read.go` | the pushed and verified card lines | the expired line |
| `docs/QUICKSTART.md` | the push paragraph and fixture; the verified fixtures | the expired fixture and paragraph |

Guards on every gate leg: whole `host/verifygate` and the broker subprocess-site test (`outside.sh` `guards`); at commit time `commit-guards.sh` runs `go test -count=1 -timeout 20m ./host/verifygate/ ./host/broker/` (TEXT fail set against `$STATE/base`), the subprocess-site test by name, and `scripts/semantic_share.sh --check` plus `scripts/test_semantic_share.sh` on the committed worktree.

The tools are iteration 456's, re-based (base SHA, iteration, paths, the v0.64.1 tool pin, milestone ids M1|M3): `bounded.py`, `failset.py`, `mutate.py`, `mkpatch.py`, `numstat.sh` and `commit-guards.sh` are byte-for-byte copies apart from those; `env.sh` adds the isolated state and cache dirs; `selectors.sh` gains `CMD_DISPATCH`, `WORKTREE_STEM` and S11's store test; `accept.sh` adds the store and worktree legs (focused, whole worktree in `outside`, 1777) and `host/worktree` to the test compile; `outside.sh chrome` pairs **both** walkthroughs base vs stage (both exist at this base) and `whole` adds the worktree race leg; `callers.sh` re-measures the S10e §1.4 rows with this base's counts, adds S11's rows and asserts the exact production-file list; `named-mutants.sh` takes M1|M3; `mutants.json` is generated by `gen_mutants.py`, which refuses any anchor whose count on `st-M3` is not exactly 1.

````bash env.sh
STATE="$HOME/.ailang/state/world-iter457"
S="$STATE/plan-scratch"
B=c0e597a69a3afbe2e3a09ad4a4830e3d12d842b4
export STATE
export AILANG_BIN="$HOME/.pinned-ailang/v0.64.1/ailang" WORLD_PKG_AILANG_BIN="$HOME/.pinned-ailang/v0.64.1/ailang" WORLD_REQUIRE_SSH_KEYGEN=1
export WORLD_EXEC_NODE=/opt/homebrew/bin/node WORLD_TOOL_AILANG_BIN="$HOME/.pinned-ailang-tools/v0.64.1/ailang"
export GOPROXY=off GIT_OPTIONAL_LOCKS=0
unset GOFLAGS WORLD_PASSKEY_RECORD_DIR WORLD_CHROME WORLD_REQUIRE_PASSKEY_BROWSER
export AILANG_STATE_DIR="$S/iso/state" AILANG_CACHE_DIR="$S/iso/cache"
````

````bash selectors.sh
# Exact selection fragments for iteration 457 (row 243 V4 S11). Selectors may be combined with |.
CMD_SKIP='^(TestCLIAgainstSeToolsDaemon|TestCLINoGenesisIsNoWorldHead|TestDemoSeedApprovalPacket|TestDemoSeedEndToEnd|TestDemoSeedManifestReferences|TestDemoSeedProofStage|TestDemoSeedReadTestCheck|TestDemoSeedRejectsToolReportRefusals|TestDemoSeedRosterKindMismatchRefuses|TestDemoSeedWhyNamedLinks|TestMarketingStillRoutes)$'
# The route worker drives issuance (S10b), the read-back (S10c), the expiry and confirm-link rows
# (S10d), runs on newFinishRoute (S10e) and, from S11 M1, the push rows (operator_finish_push_test.go,
# its helper) after the read-back; M3's expired line is read by its expiry rows.
CMD_ROUTE='TestOperatorFinishRouteWorker'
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
DAEMON_STEM='TestOperatorReviewRefusesForgedCatalogue|TestOperatorReplayConflicts|TestOperatorLinksProjection|TestOperatorFinishAdmission|TestOperatorCardAssets|TestOperatorConfirmHTTP|TestOperatorConfirmProjection|TestOperatorConfirmationAdmissionNeighbours|TestConfirmPOSTGuards|TestConfirmPOSTRefusesBeforeAnyWrite|TestConfirmPOSTConfirms|TestConfirmPOSTRefusedAtC15|TestConsumeRefusalOperands'
DAEMON_LOAD='TestOperatorAdmissionHTTP'
# S11 touches no host/surfacepage file; kept: the card's tests and the whole package reads QUICKSTART.
SURFACE_STEM='TestOperatorCardStatusDisconnected|TestOperatorCardLinkAllowlist'
DAEMON_QUICKSTART='TestAGUIQuickstartControl|TestMCPQuickstartPayloadsVerbatim|TestQuickstartDecisionPacketSection|TestCommitBudgetAndUncertainReconcile|TestExecStartupRefusalTable|TestWorkspaceExecEpisodeSelectsItsProfile|TestWorkspacePackageCacheCoversLock'
DAEMON_GUARDS='TestDaemonCredentialWriterSites|TestDaemonDependencyAllowlist|TestDaemonCallerInventoryAliasControl'
BROKER_SUBPROCESS='TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential'

# host/worktree/push.go: every test in push_test.go (stem), whole host/worktree in accept outside.
WORKTREE_STEM='TestPushLocalNeverForces|TestPushIsolatedAppliesConfigAndNeverForces'
````

````bash accept.sh
#!/bin/bash
# TREE M1|M3 [fast|outside|outside-race|outside-1777]. S11 (iteration 457). Prints LEG lines and ACCEPT_OK <M> <mode> last.
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
. "$TOOLS/selectors.sh"
T=$(cd "$1" && pwd -P) || exit 2
M=$2 mode=${3:-fast}
case "$M" in M1|M3) ;; *) exit 2;; esac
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
# The whole host/worktree package (seconds): push.go's package (PushIsolated shares Push's argv).
whole_worktree() {
  local rc=0 started; started=$(date +%s)
  (cd "$T" && python3 "$TOOLS/bounded.py" 600 go test -count=1 -timeout 8m ./host/worktree/) > "$L/worktree-whole.raw" 2>&1 || rc=$?
  if [ "$rc" -eq 0 ]; then note "LEG worktree-whole OK $(( $(date +%s)-started ))s"; else note "LEG worktree-whole FAILED ($L/worktree-whole.raw)"; result=1; fi
}
compile() {
  local rc=0
  (cd "$T" && go test -count=1 -run '^$' ./cmd/ailang-worldd/ ./host/store/ ./host/daemon/ ./host/surfacepage/ ./host/worktree/) > "$L/compile.raw" 2>&1 || rc=$?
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
    # No Chrome leg here (load-flaky): CMD_FINISH_CHROME is a counted skip (env.sh unsets WORLD_CHROME).
    compile
    named cmd-focused cmd/ailang-worldd "$CMD_ROUTE|$CMD_FINISH_CHROME|$CMD_ADDED|TestOperatorFinishAuth" "$T"
    named store-focused host/store "$STORE_ADDED" "$T"
    named worktree-focused host/worktree "$WORKTREE_STEM" "$T"
    named daemon-focused host/daemon "$DAEMON_ADDED|TestOperatorCardAssets" "$T"
    named surface-focused host/surfacepage "$SURFACE_STEM" "$T"
    ;;
  outside)
    compile
    named cmd-focused cmd/ailang-worldd "$CMD_ROUTE|$CMD_FINISH_CHROME|$CMD_ADDED|$CMD_STEM|$CMD_QUICKSTART|$CMD_CHROME_STEM|$CLI_GUARDS|$CMD_DISPATCH" "$T"
    named store-focused host/store "$STORE_ADDED|$STORE_STEM|$STORE_GUARDS" "$T"
    whole_worktree
    named daemon-focused host/daemon "$DAEMON_ADDED|$DAEMON_STEM|$DAEMON_QUICKSTART|$DAEMON_GUARDS" "$T"
    named surface-focused host/surfacepage "$SURFACE_STEM" "$T"
    whole_surface
    ;;
  outside-race)
    budget cmd/ailang-worldd "$CMD_ROUTE|$CMD_FINISH_CHROME|$CMD_ADDED|TestOperatorFinishAuth" 15 -skip "$CMD_SKIP"
    budget host/daemon "$DAEMON_ADDED|TestOperatorCardAssets" 12
    ;;
  outside-1777)
    mkdir -m 1777 "$L/t1777" && mkdir -m 0700 "$L/t1777/inside" || exit 2
    TMPDIR="$L/t1777/inside" named cmd-1777 cmd/ailang-worldd "$CMD_ROUTE|$CMD_ADDED|TestOperatorFinishAuth" "$T"
    TMPDIR="$L/t1777/inside" named store-1777 host/store "$STORE_ADDED" "$T"
    TMPDIR="$L/t1777/inside" named worktree-1777 host/worktree "$WORKTREE_STEM" "$T"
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
# TREE M1|M3 [local|outside]. S11 (iteration 457). Static, census, scope and acceptance gates on one stage; LEG lines,
# GATE_RESULT and ALL_DONE last. Whole-package compares are outside.sh whole.
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
T=$(cd "$1" && pwd -P) || exit 2
M=$2 mode=${3:-local}
case "$M" in M1|M3) ;; *) exit 2;; esac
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
leg test-compile go test -count=1 -run '^$' ./cmd/ailang-worldd/ ./host/store/ ./host/daemon/ ./host/surfacepage/ ./host/worktree/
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
# TREE M1|M3 [focused|whole|chrome]. S11 (iteration 457). Outside the sandbox. Prints LEG lines, a firing parser
# control, GATE_RESULT and ALL_DONE last. Whole legs compare TEXT fail sets with $STATE/base,
# or with this run's own base-tree leg when the controller has not recorded that leg.
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
. "$TOOLS/selectors.sh"
T=$(cd "$1" && pwd -P) || exit 2
M=$2 mode=${3:-focused}
case "$M" in M1|M3) ;; *) exit 2;; esac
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
    # Paired readings (rule 5): base tree then stage, CHROME_READINGS times (default 3), each with its
    # uptime; decide on the paired pass rate, never on one reading. S11: both walkthroughs exist on
    # the base, so base and stage each run both (the stage also runs the stem test). One more
    # stage reading of the finish walkthrough runs with TMPDIR under a 1777 parent (runnerPath).
    export WORLD_CHROME="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" WORLD_REQUIRE_PASSKEY_BROWSER=1
    n=${CHROME_READINGS:-3} i=1 bp=0 sp=0 fp=0 fb=0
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
    whole worktree-race 900 host/worktree "$T" -race -timeout 10m
    wait "$lane"
    for leg in cmd-plain daemon-plain daemon-race store-plain store-race verifygate-plain broker-plain surfacepage-plain worktree-race; do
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
# snapshot.sh TREE M1|M3. Cumulative snapshot of every file added or changed since the base export
# (repo-relative), plus DELETED, STATUS and MANIFEST.sha256. The two plan files and .git are
# excluded; a milestone with no docs/, app/ or cmd/ change is fine. SNAP_BASE overrides the base
# export and SNAP_PARENT overrides $STATE/snap (rehearsal). SNAPSHOT_OK <M> last.
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
T=$(cd "$1" && pwd -P) || exit 2
M=$2
case "$M" in M1|M3) ;; *) exit 2;; esac
BASE=${SNAP_BASE:-"$TOOLS/base-tree"}
[ -d "$BASE/cmd" ] || { echo "no base export $BASE"; exit 2; }
D="${SNAP_PARENT:-$STATE/snap}/$M"
rm -rf "$D" && mkdir -p "$D" || exit 2
PLAN1=design_docs/planned/w-world-address-bar-verbs-v4s11-sprint-plan.md
PLAN2=design_docs/planned/sprint_w-world-address-bar-verbs-v4s11.json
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
# BASE_TREE STAGE_TREE M1|M3. S11 (iteration 457). Production (non-test Go) caller census, base vs stage, with a firing
# positive control, plus production test-hook lines and the subprocess and context-root site
# inventory. CALLER_CENSUS_OK last.
set -u
B=$(cd "$1" && pwd -P) || exit 2
H=$(cd "$2" && pwd -P) || exit 2
M=$3
case "$M" in M1|M3) ;; *) exit 2;; esac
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
# Base c0e597a6 is S10e's merge (7abc656d) plus the iteration-456 record and attended #740/#744
# (docs; the workspace tool pin): every row of the S10e plan's §1.4 table keeps its base count. S11
# M1 adds the runner's push: one new remote write (worktree.PushIsolated) with one production
# caller (pushFinish), reached only after the reservation, the read-back's card and F6. M3 changes
# status text only, so its column equals M1's. Every terminal remote seam keeps its one caller.
row request '\.RequestOperatorAction\(' 1 1
row judge '\.JudgeOperatorAction\(' 1 1
row store-confirm 'db\.ConfirmOperatorAction\(|\.ConfirmOperatorAction\(ctx' 1 1
row claim '\.ClaimOperatorAction\(' 2 2
row private-entry 'runEpisodeFinishWithPrep\(' 1 1
row local-commit '(\.git|in\.git)\.commit\(' 1 1
row attended-commit 'worktree\.CommitWithCommitter\(' 1 1
row worktree-push 'worktree\.Push\(' 1 1
row worktree-push-isolated 'worktree\.PushIsolated\(' 0 1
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
row card-read '\.OperatorFinishCard\(' 4 5
row card-select '\.NextOperatorFinishCard\(' 1 1
row finish-select '\.NextOperatorFinish\(' 1 1
row label-probe-site '"label", "list"' 2 2
row auth-prepare '\.prepare\(ctx\)' 2 2
row reusable-approval 'finishReusableApproval\(' 1 1
row poll-verb 'pollVerbRequest\(' 2 2
row recheck-verb 'authority\.RecheckVerb\(' 1 1
row decision-read-back 'readBackFinishDecision\(' 2 2
row live-runner 'liveRunner\(' 4 6
row push-reservation '\.ReserveOperatorFinishPush\(' 1 1
row read-back-turn 'readBackFinishCard\(' 1 1
row pre-dispatch-fence 'finishPreDispatchFence\(' 1 2
row cancel-unstarted '\.CancelUnstartedOperatorAction\(' 1 1
row verb-request-read '\.VerbRequest\(ctx' 5 5
row card-expiry '\.ExpireOperatorFinishCard\(' 1 1
row expiry-turn 'expireFinishCard\(' 1 1
row confirm-href-writer '\.ConfirmHref = ' 1 1
row confirm-href-template '\.Status\.ConfirmHref' 1 1
row consume-finish '\.consumeFinish\(' 1 1
row finish-turn 'finishTurn\(' 0 1
row push-turn '\.pushFinish\(' 0 1
row push-select '\.NextOperatorFinishPush\(' 0 1
row push-begin '\.BeginOperatorFinishPush\(' 0 1
row push-observe 'observeFinishPush\(' 0 2
row step-observe '\.ObserveOperatorStep\(' 2 3
row remote-boundary 'remoteBoundary\(' 0 2
row remote-ref-parse 'finishRemoteRef\(' 0 2
prod() (cd "$1" && find cmd host \( -name '*.go' ! -name '*_test.go' -o -name '*.js' -o -name '*.html' -o -name '*.css' \) ! -path '*/testdata/*' -print0 | xargs -0 shasum -a 256 | LC_ALL=C sort -k2)
prod_n=$(diff <(prod "$B") <(prod "$H") | grep -c '^>' || true)
pc=$(mktemp -d) && mkdir -p "$pc/a/host" "$pc/b/host" "$pc/a/cmd" "$pc/b/cmd" && printf 'package x\n' > "$pc/a/host/x.go" && printf 'package y\n' > "$pc/b/host/x.go" || exit 2
pc_n=$(diff <(prod "$pc/a") <(prod "$pc/b") | grep -c '^>' || true); rm -rf "$pc"
[ "$pc_n" = 1 ] || { echo "INSTRUMENT FAILURE: production-file control"; exit 2; }
# S11 changes exactly these production files (M1; M3 rewords text in two of them).
want_prod='cmd/ailang-worldd/episode_finish_dispatch.go cmd/ailang-worldd/operator_finish_auth.go cmd/ailang-worldd/operator_finish_push.go cmd/ailang-worldd/operator_finish_runner.go cmd/ailang-worldd/operator_runner.go host/daemon/surface_operator_read.go host/store/operator_finish.go host/store/operator_finish_push.go host/worktree/push.go'
got_prod=$(diff <(prod "$B") <(prod "$H") | sed -n 's/^> [0-9a-f]*  //p' | LC_ALL=C sort | paste -sd' ' -)
echo "CALLERS production-files-changed stage=$prod_n want=9 control=$pc_n"
[ "$prod_n" = 9 ] && [ "$got_prod" = "$want_prod" ] || { echo "UNEXPECTED production files: $got_prod"; fail=1; }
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
# TREE LOGDIR M1|M3 [IDFILE]. Runs every named mutant of milestone <= M on a private copy of TREE.
# One "<id> KILLED|SURVIVED|EQUIVALENT-PROVEN|SKIPPED|INSTRUMENT-FAILURE|... <test>" line per id,
# each also appended to LOGDIR/ledger, then UNEXPECTED <n>, MUTANT_TREE_RESTORED and ALL_DONE last.
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
T=$(cd "$1" && pwd -P) || exit 2
LOG=$2 M=$3 IDS=${4:-"$TOOLS/named-mutant-ids.txt"}
case "$M" in M1) want='M1|M1-only';; M3) want='M1|M3|M3-only';; *) exit 2;; esac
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
mutant does not compile, or the run timed out). Every line is also written to LOGDIR/ledger.
S10e (rule 5): a mutant marked "pair" (a Chrome leg) runs the unmutated control first, then the
mutant, each with its uptime; it is KILLED only if the control passed in that pair. A failed
control or a WRONG-ROW mutant run retries the pair once (PAIR_TRIES, default 2); a pair whose
control never passed is INSTRUMENT-FAILURE (control-failed), never a verdict."""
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

def load():
    return subprocess.run(["uptime"], capture_output=True, text=True).stdout.strip().split("averages: ")[-1]

def run(tree, m, state):
    env = dict(os.environ)
    env["AILANG_STATE_DIR"] = tempfile.mkdtemp(dir=state, prefix="mst.")
    env["AILANG_CACHE_DIR"] = tempfile.mkdtemp(dir=state, prefix="mca.")
    env.update(m.get("env", {}))
    cmd = ["go", "test", "-count=1", "-timeout", "10m", "-run", "^" + m["test"] + "$", "-v", "./" + m["package"] + "/"]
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
    state = Path(__file__).resolve().parent / "iso"
    tries = int(os.environ.get("PAIR_TRIES", "2"))
    bad = 0
    for mid in ids:
        m = mutants[mid]
        edits = m.get("edits") or [m]
        if "double" in m:
            edits = [mutants[x] for x in m["double"]]
        verdict, text, pairs = "", "", []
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
                if hashlib.sha256(p.read_bytes()).hexdigest() == h0:
                    ok, why = False, "edit left %s unchanged" % e["path"]
                    break
            try:
                if not ok:
                    verdict, text = "INSTRUMENT-FAILURE", why
                else:
                    text, rc, mload = run(tree, m, state)
                    verdict = classify(text, rc, m["test"], m.get("subtest", ""), m.get("expect", ""))
                    if m.get("pair"):
                        pairs.append("mutant=%s load=%s" % (verdict, mload))
            finally:
                for p, b in saved.items():
                    p.write_bytes(b)
            if not ok or verdict in ("KILLED", "SURVIVED", "INSTRUMENT-FAILURE"):
                break
        (logdir / (mid + ".log")).write_text(("PAIRS " + "; ".join(pairs) + "\n" if pairs else "") + text)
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
        line = "%s %s %s" % (mid, label, target) + (" pairs: " + "; ".join(pairs) if pairs else "")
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
  "id": "s11-begin-expiry",
  "milestone": "M1",
  "path": "host/store/operator_finish_push.go",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "push/expires-at-dispatch",
  "old": "if owner == \"\" || identity == \"\" || now < card.CreatedAt || now >= card.ExpiresAt {",
  "new": "if owner == \"\" || identity == \"\" || now < card.CreatedAt {",
  "package": "cmd/ailang-worldd",
  "kind": "kill"
 },
 {
  "id": "s11-begin-expiry-store",
  "milestone": "M1",
  "path": "host/store/operator_finish_push.go",
  "package": "host/store",
  "test": "TestOperatorFinishPushDispatch",
  "subtest": "expired",
  "old": "if owner == \"\" || identity == \"\" || now < card.CreatedAt || now >= card.ExpiresAt {",
  "new": "if owner == \"\" || identity == \"\" || now < card.CreatedAt {",
  "kind": "kill"
 },
 {
  "id": "s11-select-expiry",
  "milestone": "M1",
  "path": "host/store/operator_finish_push.go",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "push/expired",
  "old": "AND (p.version=2 OR p.version=1 AND EXISTS",
  "new": "AND (p.version=2 OR p.version=1 OR EXISTS",
  "package": "cmd/ailang-worldd",
  "kind": "kill"
 },
 {
  "id": "s11-select-expiry-store",
  "milestone": "M1",
  "path": "host/store/operator_finish_push.go",
  "package": "host/store",
  "test": "TestOperatorFinishPushDispatch",
  "subtest": "dispatched-once",
  "old": "AND (p.version=2 OR p.version=1 AND EXISTS",
  "new": "AND (p.version=2 OR p.version=1 OR EXISTS",
  "kind": "kill"
 },
 {
  "id": "s11-begin-version-store",
  "milestone": "M1",
  "path": "host/store/operator_finish_push.go",
  "package": "host/store",
  "test": "TestOperatorFinishPushDispatch",
  "subtest": "dispatched",
  "old": "AND phase='reserved' AND version=1 AND owner=?",
  "new": "AND phase='reserved' AND version>=1 AND owner=?",
  "kind": "kill"
 },
 {
  "id": "s11-begin-owner-store",
  "milestone": "M1",
  "path": "host/store/operator_finish_push.go",
  "package": "host/store",
  "test": "TestOperatorFinishPushDispatch",
  "subtest": "step-owner",
  "old": "AND phase='reserved' AND version=1 AND owner=?",
  "new": "AND phase='reserved' AND version=1 AND ?<>''",
  "kind": "kill"
 },
 {
  "id": "s11-no-f6",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_push.go",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "push/pre-dispatch-fence",
  "old": "if err := finishPreDispatchFence(ctx, c, src, ro, row, m, card, r); err != nil {",
  "new": "if err := finishPreDispatchFence(ctx, c, src, ro, row, m, card, r); err != nil && false {",
  "package": "cmd/ailang-worldd",
  "kind": "kill"
 },
 {
  "id": "s11-skip-remote-moved",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_push.go",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "push/remote-moved",
  "old": "if before != \"\" && before != card.SHA {",
  "new": "if false && before != \"\" && before != card.SHA {",
  "package": "cmd/ailang-worldd",
  "kind": "kill"
 },
 {
  "id": "s11-push-head",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_push.go",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "push/once",
  "old": "g.dir, m.Remote.URL, card.SHA, branch)",
  "new": "g.dir, m.Remote.URL, \"HEAD\", branch)",
  "package": "cmd/ailang-worldd",
  "kind": "kill"
 },
 {
  "id": "s11-force",
  "milestone": "M1",
  "path": "host/worktree/push.go",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "push/race-rejected",
  "old": "\"-c\", \"core.hooksPath=/dev/null\", \"push\", remote,",
  "new": "\"-c\", \"core.hooksPath=/dev/null\", \"push\", \"--force\", remote,",
  "package": "cmd/ailang-worldd",
  "kind": "kill"
 },
 {
  "id": "s11-force-refspec",
  "milestone": "M1",
  "path": "host/worktree/push.go",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "push/race-rejected",
  "old": "remote, sha+\":refs/heads/\"+branch)",
  "new": "remote, \"+\"+sha+\":refs/heads/\"+branch)",
  "package": "cmd/ailang-worldd",
  "kind": "kill"
 },
 {
  "id": "s11-receipt-after-dispatch",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_push.go",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "push/race-rejected",
  "old": "\terr = runnerWrite(c.Credentials, func(db *store.Credentials) error {\n\t\twrite, cancel := e.operatorContext(time.Second)\n\t\tdefer cancel()\n\t\tif err := liveRunner(write, db, h); err != nil {\n\t\t\treturn err\n\t\t}\n\t\treturn db.BeginOperatorFinishPush(write, cas, row.Owner, card, j.Push, src.clock())\n\t})\n\tif err != nil {\n\t\treturn errors.Join(errOperatorFinishApproval, err)\n\t}\n\tkey.Version = store.OperatorFinishPushDispatched\n\tif before != card.SHA {\n\t\tif err := worktree.PushIsolated(ctx, auth.Git, config, env, g.dir, m.Remote.URL, card.SHA, branch); err != nil {\n\t\t\treturn errors.Join(errOperatorFinishPushUncertain, err)\n\t\t}\n\t}\n",
  "new": "\tif before != card.SHA {\n\t\tif err := worktree.PushIsolated(ctx, auth.Git, config, env, g.dir, m.Remote.URL, card.SHA, branch); err != nil {\n\t\t\treturn errors.Join(errOperatorFinishPushUncertain, err)\n\t\t}\n\t}\n\terr = runnerWrite(c.Credentials, func(db *store.Credentials) error {\n\t\twrite, cancel := e.operatorContext(time.Second)\n\t\tdefer cancel()\n\t\tif err := liveRunner(write, db, h); err != nil {\n\t\t\treturn err\n\t\t}\n\t\treturn db.BeginOperatorFinishPush(write, cas, row.Owner, card, j.Push, src.clock())\n\t})\n\tif err != nil {\n\t\treturn errors.Join(errOperatorFinishApproval, err)\n\t}\n\tkey.Version = store.OperatorFinishPushDispatched\n",
  "package": "cmd/ailang-worldd",
  "kind": "kill"
 },
 {
  "id": "s11-second-dispatch",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_push.go",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "push/dispatched-unproven",
  "old": "if j.PushKey.Version == store.OperatorFinishPushDispatched {",
  "new": "if false && j.PushKey.Version == store.OperatorFinishPushDispatched {",
  "package": "cmd/ailang-worldd",
  "kind": "kill"
 },
 {
  "id": "s11-reconcile-unproven",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_push.go",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "push/dispatched-unproven",
  "old": "if before != card.SHA {\n\t\t\treturn errOperatorFinishPushUncertain",
  "new": "if false && before != card.SHA {\n\t\t\treturn errOperatorFinishPushUncertain",
  "package": "cmd/ailang-worldd",
  "kind": "kill"
 },
 {
  "id": "s11-reconcile-inverted",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_push.go",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "push/lost-response-reconciled",
  "old": "if before != card.SHA {\n\t\t\treturn errOperatorFinishPushUncertain",
  "new": "if before == card.SHA {\n\t\t\treturn errOperatorFinishPushUncertain",
  "package": "cmd/ailang-worldd",
  "kind": "kill"
 },
 {
  "id": "s11-receipt-sha",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_push.go",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "push/once",
  "old": "Ref: \"refs/heads/\" + branch, SHA: sha, Before: before}",
  "new": "Ref: \"refs/heads/\" + branch, SHA: before, Before: before}",
  "package": "cmd/ailang-worldd",
  "kind": "kill"
 },
 {
  "id": "s11-turn-wiring",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_runner.go",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "push/once",
  "old": "go func() { reply <- e.finishTurn(ctx, c, look, src) }()",
  "new": "go func() { reply <- e.consumeFinish(ctx, c, look, src) }()",
  "package": "cmd/ailang-worldd",
  "kind": "kill"
 },
 {
  "id": "s11-refusal-classes",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_runner.go",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "push/remote-moved",
  "old": "[]error{errOperatorFinishRemoteMoved, errOperatorFinishPushUncertain, errOperatorFinishPreDispatch,",
  "new": "[]error{errOperatorFinishPreDispatch,",
  "package": "cmd/ailang-worldd",
  "kind": "kill"
 },
 {
  "id": "s11-status-daemon-pushed",
  "milestone": "M1",
  "path": "host/daemon/surface_operator_read.go",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "push/once",
  "old": "if row.State == \"awaiting-pr-confirmation\" && j.PushPhase == \"observed\" {",
  "new": "if row.State == \"awaiting-pr-confirmation\" && j.PushPhase == \"x\" {",
  "package": "cmd/ailang-worldd",
  "kind": "kill"
 },
 {
  "id": "s11-status-cli-pushed",
  "milestone": "M1",
  "path": "cmd/ailang-worldd/operator_finish_runner.go",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "push/once",
  "old": "row.State == \"awaiting-pr-confirmation\" && j.PushPhase == \"observed\" {",
  "new": "row.State == \"awaiting-pr-confirmation\" && j.PushPhase == \"x\" {",
  "package": "cmd/ailang-worldd",
  "kind": "kill"
 },
 {
  "id": "s11-journal-state",
  "milestone": "M1",
  "path": "host/store/operator_finish.go",
  "package": "host/store",
  "test": "TestOperatorFinishPushDispatch",
  "subtest": "dispatched-once",
  "old": "out.Pushed.State != OperatorFinishPushDone || ",
  "new": "",
  "kind": "kill"
 },
 {
  "id": "s11-journal-sha",
  "milestone": "M1",
  "path": "host/store/operator_finish.go",
  "package": "host/store",
  "test": "TestOperatorFinishPushDispatch",
  "subtest": "dispatched-once",
  "old": " || !operatorLocalOID.MatchString(out.Pushed.SHA))",
  "new": ")",
  "kind": "kill"
 },
 {
  "id": "s11-isolated-config",
  "milestone": "M1",
  "path": "host/worktree/push.go",
  "package": "host/worktree",
  "test": "TestPushIsolatedAppliesConfigAndNeverForces",
  "old": "append(slices.Clone(config), \"-C\", dir,",
  "new": "append(slices.Clone(config[:0]), \"-C\", dir,",
  "kind": "kill"
 },
 {
  "id": "s11-verified-line",
  "milestone": "M1",
  "path": "host/daemon/surface_operator_read.go",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/reserved",
  "old": "verified; the push is admitted until the card expires\"",
  "new": "verified; the push is admitted, and the runner does not push yet\"",
  "package": "cmd/ailang-worldd",
  "kind": "kill"
 },
 {
  "id": "s11-live-begin-budget",
  "milestone": "M1",
  "kind": "live",
  "path": "cmd/ailang-worldd/operator_finish_push.go",
  "test": "TestOperatorFinishRouteWorker",
  "old": "write, cancel := e.operatorContext(time.Second)\n\t\tdefer cancel()\n\t\tif err := liveRunner(write, db, h); err != nil {\n\t\t\treturn err\n\t\t}\n\t\treturn db.BeginOperatorFinishPush(",
  "new": "write, cancel := e.operatorContext(2 * time.Second)\n\t\tdefer cancel()\n\t\tif err := liveRunner(write, db, h); err != nil {\n\t\t\treturn err\n\t\t}\n\t\treturn db.BeginOperatorFinishPush(",
  "package": "cmd/ailang-worldd"
 },
 {
  "id": "s11m3-cli-expired-line",
  "milestone": "M3",
  "path": "cmd/ailang-worldd/operator_finish_runner.go",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/expired",
  "old": "\"expired before the push was admitted; the commit stays local and unpushed, and the World app does not offer a fresh finish review for a committed worktree yet\")",
  "new": "\"expired before the push was admitted; review the finish again for a fresh confirmation\")",
  "package": "cmd/ailang-worldd",
  "kind": "kill"
 },
 {
  "id": "s11m3-daemon-expired-line",
  "milestone": "M3",
  "path": "host/daemon/surface_operator_read.go",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/expired",
  "old": "\" expired before the push was admitted; the commit stays local and unpushed, and the World app does not offer a fresh finish review for a committed worktree yet\"",
  "new": "\" expired before the push was admitted; review the finish again for a fresh confirmation\"",
  "package": "cmd/ailang-worldd",
  "kind": "kill"
 }
]
````

````text changed-M1
cmd/ailang-worldd/episode_finish_dispatch.go
cmd/ailang-worldd/operator_finish_auth.go
cmd/ailang-worldd/operator_finish_push.go
cmd/ailang-worldd/operator_finish_push_test.go
cmd/ailang-worldd/operator_finish_readback_test.go
cmd/ailang-worldd/operator_finish_route_test.go
cmd/ailang-worldd/operator_finish_runner.go
cmd/ailang-worldd/operator_runner.go
docs/QUICKSTART.md
host/daemon/surface_operator_read.go
host/store/operator_finish.go
host/store/operator_finish_dispatch_test.go
host/store/operator_finish_push.go
host/worktree/push.go
host/worktree/push_test.go
````

````text changed-M3
cmd/ailang-worldd/episode_finish_dispatch.go
cmd/ailang-worldd/operator_finish_auth.go
cmd/ailang-worldd/operator_finish_chrome_test.go
cmd/ailang-worldd/operator_finish_expiry_test.go
cmd/ailang-worldd/operator_finish_push.go
cmd/ailang-worldd/operator_finish_push_test.go
cmd/ailang-worldd/operator_finish_readback_test.go
cmd/ailang-worldd/operator_finish_route_test.go
cmd/ailang-worldd/operator_finish_runner.go
cmd/ailang-worldd/operator_runner.go
docs/QUICKSTART.md
host/daemon/surface_operator_read.go
host/store/operator_finish.go
host/store/operator_finish_dispatch_test.go
host/store/operator_finish_push.go
host/worktree/push.go
host/worktree/push_test.go
````

````text named-mutant-ids.txt
# S11 named mutants: id milestone (ledger order)
s11-begin-expiry M1
s11-begin-expiry-store M1
s11-select-expiry M1
s11-select-expiry-store M1
s11-begin-version-store M1
s11-begin-owner-store M1
s11-no-f6 M1
s11-skip-remote-moved M1
s11-push-head M1
s11-force M1
s11-force-refspec M1
s11-receipt-after-dispatch M1
s11-second-dispatch M1
s11-reconcile-unproven M1
s11-reconcile-inverted M1
s11-receipt-sha M1
s11-turn-wiring M1
s11-refusal-classes M1
s11-status-daemon-pushed M1
s11-status-cli-pushed M1
s11-journal-state M1
s11-journal-sha M1
s11-isolated-config M1
s11-verified-line M1
s11-live-begin-budget M1
s11m3-cli-expired-line M3
s11m3-daemon-expired-line M3
````

## 7. Executor and snapshot contract

The executor (`claude:claude-haiku-5-5`) runs the `bash apply` fence below **verbatim** from the sprint worktree, and nothing else. The worktree starts at base `c0e597a6` with only the two plan files untracked.

1. The block asserts `HEAD == c0e597a69a3afbe2e3a09ad4a4830e3d12d842b4` and a clean `cmd host docs app`, extracts the tool fences into `$STATE/exec-tools`, and exports the base into `exec-tools/base-tree` with a read-only `git archive`.
2. For each milestone in order (M1, then M3) it extracts the `diff` fence, dry-runs it (no offset, fuzz or reject allowed), applies it with `/usr/bin/patch -p1 -E` and prints `APPLY_OK <M>`.
3. It runs `accept.sh <worktree> <M> fast` (`ACCEPT_OK <M> fast`; no Chrome leg: the walkthrough is a counted skip there) and writes the cumulative snapshot (`SNAPSHOT_OK <M>`).
4. It ends with `FINAL_APPLY_RC 0`. Any failure exits non-zero before the final marker.

The executor never commits, stages, pushes or edits any file by hand. It reports the printed markers and the exit code. The snapshots are `$STATE/snap/M1` and `$STATE/snap/M3`: cumulative against the full base SHA, every added or changed file (repo-relative) plus `DELETED`, `STATUS` and `MANIFEST.sha256`; both plan files and `.git` are excluded; neither milestone has an `app/` change.

| Snapshot | STATUS entries | DELETED | MANIFEST entries |
|---|---:|---:|---:|
| M1 | 15 | 0 | 15 |
| M3 | 17 | 0 | 17 |

The controller owns every Git write. It passes `commit-M1`, then `commit-M3`, to `$STATE/commit_ms.sh <M> <msgfile> <test-cmd…>`. Each fence is one test command with every environment variable it needs and the named tests, including the stem-matched ones (`accept.sh outside` and `outside-1777` name them, §5.5); none runs whole `cmd/ailang-worldd` or `host/daemon`, and none runs Chrome (the controller's `outside.sh <tree> <M> chrome` does). The last milestone's command carries `go test -count=1 -timeout 20m ./host/verifygate/ ./host/broker/` through `commit-guards.sh`, which also runs the semantic-share pair in the committed worktree. To land M1 alone, set `PLAN_LAST_MILESTONE=M1` and run `commit-guards.sh` after `commit-M1`.

Verbatim `/bin/bash` 3.2 execution of the block in rehearsal mode (`PLAN_APPLY_MODE=rehearsal`) on a fresh `git archive` export under `$S/rt-apply`, the block extracted from this file with `awk` exactly as the executor does, printed (twice: `$S/section7-final.raw` on the first full plan and `$S/section7-final2.raw` on this file; identical markers, every `diff -r` file empty, the extracted patches and tool fences byte-identical to the scratch files):

````text
APPLY_OK M1
ACCEPT_OK M1 fast
SNAPSHOT_FILES M1 status=15 deleted=0 manifest=15
SNAPSHOT_OK M1
ROUNDTRIP_DIFF_OK M1 cmd
ROUNDTRIP_DIFF_OK M1 host
ROUNDTRIP_DIFF_OK M1 docs
ROUNDTRIP_ABSENT M1 app
ROUNDTRIP_DIFF_OK M1 unfiltered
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

````bash commit-M1
export AILANG_BIN="$HOME/.pinned-ailang/v0.64.1/ailang" WORLD_PKG_AILANG_BIN="$HOME/.pinned-ailang/v0.64.1/ailang" WORLD_REQUIRE_SSH_KEYGEN=1
export WORLD_EXEC_NODE=/opt/homebrew/bin/node WORLD_TOOL_AILANG_BIN="$HOME/.pinned-ailang-tools/v0.64.1/ailang"
S="$HOME/.ailang/state/world-iter457/plan-scratch"
/bin/bash "$S/accept.sh" "$PWD" M1 outside &&
  /bin/bash "$S/accept.sh" "$PWD" M1 outside-1777 &&
  go test -count=1 -timeout 10m -run '^TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential$' ./host/broker/
````

````bash commit-M3
export AILANG_BIN="$HOME/.pinned-ailang/v0.64.1/ailang" WORLD_PKG_AILANG_BIN="$HOME/.pinned-ailang/v0.64.1/ailang" WORLD_REQUIRE_SSH_KEYGEN=1
export WORLD_EXEC_NODE=/opt/homebrew/bin/node WORLD_TOOL_AILANG_BIN="$HOME/.pinned-ailang-tools/v0.64.1/ailang"
S="$HOME/.ailang/state/world-iter457/plan-scratch"
/bin/bash "$S/accept.sh" "$PWD" M3 outside &&
  /bin/bash "$S/accept.sh" "$PWD" M3 outside-1777 &&
  go test -count=1 -timeout 10m ./host/appmanifest/ &&
  /bin/bash "$S/commit-guards.sh" "$PWD" "$S/commit-guards-M3-$(date +%s)"
````

````bash apply
(
set -euo pipefail
export GIT_OPTIONAL_LOCKS=0
B=c0e597a69a3afbe2e3a09ad4a4830e3d12d842b4
WT=/Users/voightkampff/dev/sunholo-data/.wt-world-iter457-row243-v4s11
STATE="$HOME/.ailang/state/world-iter457"
S="$STATE/plan-scratch"
PLAN="$WT/design_docs/planned/w-world-address-bar-verbs-v4s11-sprint-plan.md"
MODE=${PLAN_APPLY_MODE:-executor}
LAST=${PLAN_LAST_MILESTONE:-M3}
case "$LAST" in M1|M3) ;; *) exit 2;; esac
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
for name in changed-M1 changed-M3 named-mutant-ids.txt; do
  fence "text $name" "$TOOLS/$name"
done
mkdir "$TOOLS/base-tree"
git -C "$WT" archive "$B" | tar -x -C "$TOOLS/base-tree"
for M in M1 M3; do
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


## 8. S11b — the remainder (not in S11)

S11 lands the push. S11b takes, in this order (the design names S11 a fallback split point, §8):

1. **The PR seam first.** Extend the terminal's one `ViewPR` (`episode_finish_dispatch.go:100-101` at base: `gh pr view <branch> --json url,number,isDraft,state`) to the design §3.3 "GitHub PR" query — exact head repository/ref/OID and base, open/closed/merged, title/body digests, draft and label, a unique identity — keeping one implementation for the terminal and the runner (`TestFinishProductionGHArgv` pins the argv), and give `productionFinishDispatch` the runner's pinned `gh` and isolated environment (`GH_PROMPT_DISABLED=1`, `GIT_TERMINAL_PROMPT=0`, design §11 E2).
2. **M2 as planned here:** after an observed push, the label (only if the card's scope says `CreateLabel` and a live lookup still needs it) and the PR (draft or ready per the card, D-WORLD-120 = A) as reserved → dispatched → observed steps (schema 10 admits `label` and `pull-request` steps with the same versions, no new action state); the exact PR URL validated against the pinned repository; an uncertain `gh` reply (lost or timed out after dispatch) reconciled **read-only** with the extended `ViewPR` before any further write and never a second `gh pr create`; every remote step through fake `gh` with a call log.
3. **The finish record, detach and revoke**: design §4.3 step 6's NEW `record-observed` admission on the operator-proof route with a durable verified dispatch receipt (the push receipt above is its first part), then the existing detach and credential revoke for the exact worktree and credential set.
4. **A dispatched-but-unproven push on the action card.** S11's runner refuses it on every turn with `errOperatorFinishPushUncertain` (its log and `finishRefusal` remedy), but the action card and `finish-status` still print the verified line while the step is at version 2; S11b adds the dispatched/uncertain line (both producers, QUICKSTART, a row on `push/dispatched-unproven`).
5. **The terminal transition of an admitted push whose card expired before dispatch** (S11 keeps S10d's "a reserved push is never expired"; a version-1 push is not selected after its card's expiry, and nothing was sent, so it can expire with its commit kept).
6. **The successor finish after an expired card** (cut from S11 M3 with evidence, §1.5): the review must admit a committed-but-unpushed HEAD (its snapshot head the retained commit), reuse the commit step without a second commit, carry the checks as receipts (design §3.3 "Fresh approval required", §4.3 step 5) and issue a fresh linked card; extend `newFinishRoute` + `TestOperatorFinishWalkthroughInChrome` (expire, enter the finish line again, a second **Request approval**, a second card), and restore the expired line's promise only then.
7. The **real second runner process** (UNMEASURED; bound: the kernel runner lock plus `liveRunner` on every write, the episode lock around the push), judge-454 **N3** (the F6 title equivalent), the full start-to-PR Chrome pin with a lost remote response and reconnect plus the exact PR URL (design §5.6), and judge-456's non-blocking carries (a sturdier first-bar-entry wait in the Chrome rig; correct `newFinishRoute`'s "moved unchanged" comment, which gained the J56 capture hook; a Chrome row for a decided-but-unread card; `j-app-live-noconnected` claimed-equivalent unproven).

## Appendix P. Compiled patches

Generated last from the compiled, vetted, gofmt-clean, green stages `$S/st-M1` and `$S/st-M3` with `mkpatch.py` (`diff -u -N`, `a/`/`b/` labels). Each patch is incremental: M1 against the base export, M3 against M1. Both round-trip byte-identically onto a fresh export (§7 receipt).

### M1 — the push

````diff M1
--- a/cmd/ailang-worldd/episode_finish_dispatch.go
+++ b/cmd/ailang-worldd/episode_finish_dispatch.go
@@ -69,6 +69,12 @@
 	if err != nil {
 		return "", err
 	}
+	return finishRemoteRef(out, branch)
+}
+
+// finishRemoteRef parses one exact `git ls-remote --heads` read of refs/heads/<branch>: "" when the
+// branch is absent. The terminal dispatch and (S11) the operator runner's push share it.
+func finishRemoteRef(out, branch string) (string, error) {
 	fields := strings.Fields(out)
 	if len(fields) == 0 {
 		return "", nil
--- a/cmd/ailang-worldd/operator_finish_auth.go
+++ b/cmd/ailang-worldd/operator_finish_auth.go
@@ -107,21 +107,11 @@
 		return false, operatorGitHubAuth(5)
 	}
 
-	env = append(env, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null")
-	args := []string{"--git-dir=/dev/null", "-c", "credential.interactive=never", "-c", "credential.helper="}
-	if strings.HasPrefix(a.Remote, "https://") {
-		args = append(args, "-c", "credential.helper="+a.Helper)
-	} else {
-		if a.Socket != "" {
-			conn, err := (&net.Dialer{Timeout: time.Second}).DialContext(ctx, "unix", a.Socket)
-			if err != nil {
-				return false, operatorGitHubAuth(6)
-			}
-			conn.Close()
-			env = append(env, "SSH_AUTH_SOCK="+a.Socket)
-		}
-		args = append(args, "-c", "core.sshCommand=/usr/bin/ssh -F /dev/null -o BatchMode=yes -o StrictHostKeyChecking=yes")
+	config, env, err := a.remoteBoundary(ctx)
+	if err != nil {
+		return false, err
 	}
+	args := append([]string{"--git-dir=/dev/null"}, config...)
 	out, err := worktree.RunIsolated(ctx, a.Git, append(args, "ls-remote", "--symref", "--", a.Remote, "HEAD"), env, nil)
 	fields := strings.Fields(out)
 	if err != nil || len(fields) != 5 || fields[0] != "ref:" || !strings.HasPrefix(fields[1], "refs/heads/") ||
@@ -131,6 +121,27 @@
 	return hasLabel, nil
 }
 
+// remoteBoundary is the runner's noninteractive Git credential boundary (design §11 E2): the
+// leading -c options and the scrubbed environment of every remote Git call, readiness's
+// ls-remote and (S11) the finish push and its exact remote-ref reads.
+func (a operatorFinishAuth) remoteBoundary(ctx context.Context) ([]string, []string, error) {
+	env := []string{"HOME=" + a.Home, "PATH=" + a.Path, "GH_PROMPT_DISABLED=1", "GIT_TERMINAL_PROMPT=0",
+		"GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null"}
+	args := []string{"-c", "credential.interactive=never", "-c", "credential.helper="}
+	if strings.HasPrefix(a.Remote, "https://") {
+		return append(args, "-c", "credential.helper="+a.Helper), env, nil
+	}
+	if a.Socket != "" {
+		conn, err := (&net.Dialer{Timeout: time.Second}).DialContext(ctx, "unix", a.Socket)
+		if err != nil {
+			return nil, nil, operatorGitHubAuth(6)
+		}
+		conn.Close()
+		env = append(env, "SSH_AUTH_SOCK="+a.Socket)
+	}
+	return append(args, "-c", "core.sshCommand=/usr/bin/ssh -F /dev/null -o BatchMode=yes -o StrictHostKeyChecking=yes"), env, nil
+}
+
 func prepareOperatorFinish(ctx context.Context, c runnerConfig, remote string) (bool, error) {
 	a, err := planOperatorFinishAuth(c, remote)
 	if err != nil {
--- a/cmd/ailang-worldd/operator_finish_push.go
+++ b/cmd/ailang-worldd/operator_finish_push.go
@@ -0,0 +1,153 @@
+package main
+
+// Row 243 V4 S11 (design §3.3 Git push, §4.3 F1 steps 4-5, §6 TOCTOU and crash/double runner,
+// judge-454 N2): the runner's one push, from S10c's durable reservation. Under the episode lock it
+// reads the exact remote ref first, re-runs F6, records the dispatch write-ahead before the card's
+// own expiry, pushes exactly card.SHA non-force to the approved remote and branch, and records the
+// receipt. A dispatch whose outcome was lost is reconciled read-only from the exact remote ref and
+// is never dispatched again. Label, PR, record, detach and revoke are not here.
+
+import (
+	"context"
+	"encoding/json"
+	"errors"
+	"fmt"
+	"path/filepath"
+	"syscall"
+	"time"
+
+	"github.com/sunholo-data/ailang-world/host/approval"
+	"github.com/sunholo-data/ailang-world/host/store"
+	"github.com/sunholo-data/ailang-world/host/worktree"
+)
+
+var errOperatorFinishRemoteMoved = errors.New("the approved branch already exists on the remote at another commit; the local commit is retained and nothing was pushed")
+
+var errOperatorFinishPushUncertain = errors.New("the push was dispatched and its outcome is not proven; the local commit is retained and the runner never pushes it again")
+
+// finishTurn is one runner finish turn: local work, the card and its read-back (consumeFinish),
+// then, when none is due, the push of a reserved card.
+func (e serviceEnv) finishTurn(ctx context.Context, c runnerConfig, h store.OperatorHeartbeat, src operatorStartSource) error {
+	err := e.consumeFinish(ctx, c, h, src)
+	if !errors.Is(err, store.ErrOperatorMissing) {
+		return err
+	}
+	return e.pushFinish(ctx, c, h, src)
+}
+
+// pushFinish runs the reserved push of one awaiting action, or returns store.ErrOperatorMissing.
+func (e serviceEnv) pushFinish(ctx context.Context, c runnerConfig, h store.OperatorHeartbeat, src operatorStartSource) error {
+	ro, err := store.OpenCredentialsReadOnly(runnerDB(c.Credentials))
+	if err != nil {
+		return err
+	}
+	defer ro.Close()
+	row, err := ro.NextOperatorFinishPush(ctx, src.clock())
+	if err != nil {
+		return err
+	}
+	_, m, _, err := finishManifestForRow(c, row)
+	if err != nil {
+		return err
+	}
+	cas := operatorPreparationCAS(row)
+	card, err := ro.OperatorFinishCard(ctx, cas)
+	if err != nil {
+		return err
+	}
+	j, err := ro.ReadOperatorFinishJournal(ctx, cas)
+	if err != nil || j.PushPhase != "reserved" || j.Commit.SHA != card.SHA {
+		return errOperatorFinishUncertain
+	}
+	r, err := approval.DecodeVerb(card.Bytes)
+	if err != nil {
+		return errOperatorFinishUncertain
+	}
+	start, err := ro.EpisodeStart(ctx, row.Episode)
+	if err != nil || start == nil || start.Remote != m.Remote {
+		return errOperatorFinishUncertain
+	}
+	lock, err := store.OpenOperatorEpisodeLock(c.Credentials, row.Episode)
+	if errors.Is(err, syscall.EWOULDBLOCK) {
+		return operatorFinishBusy(row.ID)
+	}
+	if err != nil {
+		return err
+	}
+	defer lock.Close() // OpenOperatorEpisodeLock verified it; no descriptor is lent to Git.
+	auth, err := planOperatorFinishAuth(c, m.Remote.URL)
+	if err != nil {
+		return err
+	}
+	config, env, err := auth.remoteBoundary(ctx)
+	if err != nil {
+		return err
+	}
+	g, err := openOperatorFinishGit(auth, filepath.Join(src.workspace, row.Episode), start.Repo, nil)
+	if err != nil {
+		return errOperatorFinishPreDispatch
+	}
+	branch := start.Branch
+	read, err := g.git(ctx, nil, env, append(config, "ls-remote", "--heads", "--", m.Remote.URL, "refs/heads/"+branch)...)
+	if err != nil {
+		return errors.Join(errOperatorFinishPushUncertain, err)
+	}
+	before, err := finishRemoteRef(read, branch)
+	if err != nil {
+		return errors.Join(errOperatorFinishPushUncertain, err)
+	}
+	key := j.PushKey
+	if j.PushKey.Version == store.OperatorFinishPushDispatched {
+		// A dispatch began and its outcome was lost: the exact ref is the only evidence.
+		if before != card.SHA {
+			return errOperatorFinishPushUncertain
+		}
+		return e.observeFinishPush(c, h, key, m.Remote.URL, branch, card.SHA, "")
+	}
+	if before != "" && before != card.SHA {
+		return errOperatorFinishRemoteMoved
+	}
+	if err := finishPreDispatchFence(ctx, c, src, ro, row, m, card, r); err != nil {
+		return err
+	}
+	err = runnerWrite(c.Credentials, func(db *store.Credentials) error {
+		write, cancel := e.operatorContext(time.Second)
+		defer cancel()
+		if err := liveRunner(write, db, h); err != nil {
+			return err
+		}
+		return db.BeginOperatorFinishPush(write, cas, row.Owner, card, j.Push, src.clock())
+	})
+	if err != nil {
+		return errors.Join(errOperatorFinishApproval, err)
+	}
+	key.Version = store.OperatorFinishPushDispatched
+	if before != card.SHA {
+		if err := worktree.PushIsolated(ctx, auth.Git, config, env, g.dir, m.Remote.URL, card.SHA, branch); err != nil {
+			return errors.Join(errOperatorFinishPushUncertain, err)
+		}
+	}
+	return e.observeFinishPush(c, h, key, m.Remote.URL, branch, card.SHA, before)
+}
+
+// observeFinishPush records the push receipt on the dispatched step (version 2 to observed).
+func (e serviceEnv) observeFinishPush(c runnerConfig, h store.OperatorHeartbeat, key store.OperatorStepKey,
+	remote, branch, sha, before string) error {
+	receipt, err := json.Marshal(store.OperatorFinishPushed{State: store.OperatorFinishPushDone, Remote: remote,
+		Ref: "refs/heads/" + branch, SHA: sha, Before: before})
+	if err != nil {
+		return err
+	}
+	err = runnerWrite(c.Credentials, func(db *store.Credentials) error {
+		write, cancel := e.operatorContext(time.Second)
+		defer cancel()
+		if err := liveRunner(write, db, h); err != nil {
+			return err
+		}
+		return db.ObserveOperatorStep(write, key, receipt)
+	})
+	if err != nil {
+		return fmt.Errorf("%w: %v", errOperatorFinishPushUncertain, err)
+	}
+	return nil
+}
--- a/cmd/ailang-worldd/operator_finish_push_test.go
+++ b/cmd/ailang-worldd/operator_finish_push_test.go
@@ -0,0 +1,200 @@
+package main
+
+// Row 243 V4 S11 M1 (design §3.3 Git push, §4.3 F1 steps 4-5, §6 TOCTOU, crash/double runner,
+// judge-454 N2): after the read-back reserved the push, the runner's own turn (runFinishTurn) reads
+// the exact remote ref, re-runs F6, records the dispatch write-ahead before the card's expiry, pushes
+// exactly card.SHA non-force to the route rig's bare remote and records the receipt. Every refusal
+// writes nothing: the bare remote's refs, the fake git push log, the eight-part state and the card,
+// V3 and push rows are byte-identical before and after.
+
+import (
+	"encoding/json"
+	"errors"
+	"fmt"
+	"os"
+	"path/filepath"
+	"strings"
+	"testing"
+
+	"github.com/sunholo-data/ailang-world/host/store"
+)
+
+func (p finishRechecks) push(t *testing.T, row store.OperatorActionRow, j store.OperatorFinishJournal, reason func() string) {
+	t.Helper()
+	f := p.f
+	repo := f.f.r.f
+	ctx := activationTestContext(t)
+	awaiting, err := f.db.OperatorAction(ctx, row.ID, f.now)
+	if err != nil {
+		t.Fatal(err)
+	}
+	card, err := f.db.OperatorFinishCard(ctx, operatorPreparationCAS(awaiting))
+	if err != nil {
+		t.Fatal(err)
+	}
+	branch := p.start.Branch
+	pushLog := filepath.Join(f.home, "git-push-log")
+	race := filepath.Join(f.home, "push-race")
+	other := presetGit(t, repo, "--git-dir="+p.bare, "commit-tree", "-m", "not an ancestor", presetGit(t, repo, "--git-dir="+p.bare, "rev-parse", "HEAD^{tree}"))
+	// The fake git maps the approved remote to the bare repository for exact ref reads and pushes,
+	// logs each push's argv, and (push-race) moves the ref after the runner's read.
+	writeFinishTestTool(t, &f.c, f.c.ToolDirs[0], "git", "for arg; do case \"$arg\" in fetch|clone|pull|send-pack|fetch-pack|receive-pack|upload-pack|remote|submodule) touch "+shellQuote(p.trace)+"; exit 96;; esac; done\n"+
+		"case \" $* \" in *' ls-remote --symref '*) exec "+shellQuote(repo.git)+" --git-dir=/dev/null ls-remote --symref -- "+shellQuote(p.bare)+" HEAD;;\n"+
+		"*' ls-remote --heads '*|*' push '*)\n"+
+		"  case \" $* \" in *' push '*) printf '%s\\n' \"$*\" >> "+shellQuote(pushLog)+"; if [ -e "+shellQuote(race)+" ]; then "+shellQuote(repo.git)+" --git-dir="+shellQuote(p.bare)+" update-ref refs/heads/"+branch+" "+other+"; fi;; esac\n"+
+		"  n=$#; for a; do [ \"$a\" = "+shellQuote(fixtureFinishRemote)+" ] && a="+shellQuote(p.bare)+"; set -- \"$@\" \"$a\"; done; shift \"$n\"; exec "+shellQuote(repo.git)+" \"$@\";;\n"+
+		"esac\n"+
+		"for arg; do case \"$arg\" in commit-tree|update-ref|read-tree) printf '%s\\n' \"$arg\" >> "+shellQuote(p.effectTrace)+";; esac; done\n"+
+		"exec "+shellQuote(repo.git)+" \"$@\"\n")
+	// The installed runner record pins the new fake git, as newFinishRoute's does.
+	paths := f.env.runnerPaths()
+	config, err := json.Marshal(f.c)
+	if err != nil || f.env.atomic(paths.Record, config, 0600) != nil || f.env.atomic(paths.Plist, []byte(runnerPlist(paths, f.c, config)), 0600) != nil {
+		t.Fatal(err)
+	}
+	turn := func() error { return f.env.runFinishTurn(f.c, &f.h, f.src, nil, nil) }
+	refs := func() string {
+		return presetGit(t, repo, "--git-dir="+p.bare, "for-each-ref", "--format=%(refname) %(objectname)") + "\n"
+	}
+	// The rig's bare remote is a clone taken after the start, so it holds the episode branch at the
+	// base; the approved remote has no such branch until the push.
+	presetGit(t, repo, "--git-dir="+p.bare, "update-ref", "-d", "refs/heads/"+branch)
+	pushes := func() string {
+		raw, err := os.ReadFile(pushLog)
+		if errors.Is(err, os.ErrNotExist) {
+			return ""
+		}
+		if err != nil {
+			t.Fatal(err)
+		}
+		return string(raw)
+	}
+	at := func(now int64) func() {
+		saved := f.now
+		f.now = now
+		return func() { f.now = saved }
+	}
+	setRef := func(sha string) func() {
+		presetGit(t, repo, "--git-dir="+p.bare, "update-ref", "refs/heads/"+branch, sha)
+		return func() { presetGit(t, repo, "--git-dir="+p.bare, "update-ref", "-d", "refs/heads/"+branch) }
+	}
+	dispatched := func() func() {
+		p.exec(t, "UPDATE operator_action_steps SET version=2 WHERE kind='push'")
+		return func() { p.exec(t, "UPDATE operator_action_steps SET version=1 WHERE kind='push'") }
+	}
+	verified := "Local commit " + j.Commit.SHA + " retained; PR confirmation " + card.Request + " verified; the push is admitted until the card expires"
+	refuse := func(name string, want error, setup func() func()) {
+		t.Helper()
+		t.Run("push/"+name, func(t *testing.T) {
+			undo := setup()
+			defer undo()
+			before, rows, remote, log := p.state(t), p.cardRows(t), refs(), pushes()
+			err := turn()
+			if !errors.Is(err, want) || p.state(t) != before || p.cardRows(t) != rows || refs() != remote || pushes() != log ||
+				want != store.ErrOperatorMissing && finishRefusal(err) != want.Error() || reason() != verified {
+				t.Fatalf("%s: %v, want %v with no remote write and nothing recorded (%q)", name, err, want, reason())
+			}
+		})
+	}
+	fresh := func() func() { return at(card.CreatedAt + 30) }
+	// A reserved push's own deadline: an expired card is never selected for dispatch.
+	refuse("expired", store.ErrOperatorMissing, func() func() { return at(card.ExpiresAt) })
+	// The card expires while F6 reads the report: the write-ahead dispatch refuses (N2).
+	refuse("expires-at-dispatch", errOperatorFinishApproval, func() func() {
+		undo := fresh()
+		*p.fetched = func() { f.now = card.ExpiresAt }
+		return func() { *p.fetched = nil; undo() }
+	})
+	// The approved branch exists on the remote at another commit (here the base, an ancestor).
+	refuse("remote-moved", errOperatorFinishRemoteMoved, func() func() {
+		undo, unset := fresh(), setRef(p.start.Base.SHA)
+		return func() { unset(); undo() }
+	})
+	// F6 at dispatch: the worktree's remote changed after the confirmation.
+	refuse("pre-dispatch-fence", errOperatorFinishPreDispatch, func() func() {
+		undo := fresh()
+		presetGit(t, repo, "remote", "set-url", p.start.Remote.Name, "https://github.com/fixture/changed.git")
+		return func() { presetGit(t, repo, "remote", "set-url", p.start.Remote.Name, p.start.Remote.URL); undo() }
+	})
+	// A crash after the write-ahead record and before the push left: no proof, never dispatched again.
+	refuse("dispatched-unproven", errOperatorFinishPushUncertain, func() func() {
+		undo, restore := fresh(), dispatched()
+		return func() { restore(); undo() }
+	})
+	t.Run("push/race-rejected", func(t *testing.T) {
+		defer fresh()()
+		seedStartFixtureFile(t, race, nil)
+		defer os.Remove(race)
+		rows := p.cardRows(t)
+		err := turn()
+		if !errors.Is(err, errOperatorFinishPushUncertain) || finishRefusal(err) != errOperatorFinishPushUncertain.Error() ||
+			!strings.Contains(refs(), "refs/heads/"+branch+" "+other+"\n") ||
+			strings.Count(pushes(), "\n") != 1 || p.cardRows(t) != strings.Replace(rows, "reserved1", "reserved2", 1) {
+			t.Fatalf("a push rejected after the remote moved: %v, refs %q, pushes %q", err, refs(), pushes())
+		}
+		os.Remove(race)
+		// The next turn only reads the ref: no second dispatch.
+		after, log := p.cardRows(t), pushes()
+		if err := turn(); !errors.Is(err, errOperatorFinishPushUncertain) || pushes() != log || p.cardRows(t) != after {
+			t.Fatalf("a second dispatch after an unproven push: %v %q", err, pushes())
+		}
+		presetGit(t, repo, "--git-dir="+p.bare, "update-ref", "-d", "refs/heads/"+branch)
+		p.exec(t, "UPDATE operator_action_steps SET version=1 WHERE kind='push'")
+		if err := os.Remove(pushLog); err != nil || p.cardRows(t) != rows {
+			t.Fatal(err)
+		}
+	})
+	t.Run("push/lost-response-reconciled", func(t *testing.T) {
+		defer fresh()()
+		restore := dispatched()
+		presetGit(t, repo, "push", "-q", p.bare, card.SHA+":refs/heads/"+branch) // the dispatch landed; its reply was lost
+		err := turn()
+		reconciled, jErr := f.db.ReadOperatorFinishJournal(ctx, operatorPreparationCAS(awaiting))
+		if err != nil || jErr != nil || pushes() != "" || reconciled.PushPhase != "observed" || reconciled.Pushed != (store.OperatorFinishPushed{
+			State: "pushed", Remote: fixtureFinishRemote, Ref: "refs/heads/" + branch, SHA: card.SHA}) {
+			t.Fatalf("a lost push response was not reconciled read-only: %v %v %+v %q", err, jErr, reconciled, pushes())
+		}
+		_ = restore // the observation replaced the dispatched step; put the admitted one back
+		p.exec(t, "UPDATE operator_action_steps SET phase='reserved', version=1, receipt=NULL WHERE kind='push'")
+		presetGit(t, repo, "--git-dir="+p.bare, "update-ref", "-d", "refs/heads/"+branch)
+	})
+	t.Run("push/once", func(t *testing.T) {
+		defer fresh()()
+		before := p.state(t)
+		if err := turn(); err != nil {
+			t.Fatalf("the reserved push did not run: %v", err)
+		}
+		want := "push " + fixtureFinishRemote + " " + card.SHA + ":refs/heads/" + branch + "\n"
+		if log := pushes(); strings.Count(log, "\n") != 1 || !strings.HasSuffix(log, " "+want) || strings.Contains(log, "-f") ||
+			!strings.Contains(refs(), "refs/heads/"+branch+" "+card.SHA+"\n") {
+			t.Fatalf("push argv %q, remote %q", log, refs())
+		}
+		pushed, err := f.db.ReadOperatorFinishJournal(ctx, operatorPreparationCAS(awaiting))
+		if err != nil || pushed.PushPhase != "observed" || pushed.PushKey.Version != 3 || pushed.Pushed != (store.OperatorFinishPushed{
+			State: "pushed", Remote: fixtureFinishRemote, Ref: "refs/heads/" + branch, SHA: card.SHA}) || pushed.Commit != j.Commit {
+			t.Fatalf("push receipt: %+v %v", pushed, err)
+		}
+		if now := p.state(t); now[0] == before[0] || now[1] != before[1] || now[2] != before[2] || now[5] != before[5] {
+			t.Fatal("the push changed the world, the local ref or the effect trace, or recorded nothing")
+		}
+		line := "local commit " + j.Commit.SHA + " pushed to refs/heads/" + branch + "; PR confirmation " + card.Request + " verified; the runner does not open the pull request yet"
+		if got := reason(); got != "L"+line[1:] {
+			t.Fatalf("action status after the push: %q", got)
+		}
+		// QUICKSTART's printed line after the push, run exactly as printed (rule 3k).
+		docs := readStartFixtureFile(t, "../../docs/QUICKSTART.md")
+		_, example, found := strings.Cut(string(docs), "<!-- operator-finish-pushed-fixture -->\n```text\n")
+		example, _, closed := strings.Cut(example, "\n```")
+		printed := strings.NewReplacer("COMMIT-SHA", j.Commit.SHA, "REQUEST-ID", card.Request, "BRANCH", branch).Replace(example)
+		var out, errOut syncBuffer
+		if rc := runServiceRunner([]string{"finish-status", row.ID}, &out, &errOut, f.env); !found || !closed || printed != line ||
+			rc != exitOK || !strings.Contains(out.String(), "\n"+line+"\n") || errOut.String() != "" {
+			t.Fatalf("finish-status lost the push: rc=%d %q %q (QUICKSTART %q)", rc, &out, &errOut, example)
+		}
+		// A second turn never dispatches again.
+		rows, log, remote := p.cardRows(t), pushes(), refs()
+		if err := turn(); !errors.Is(err, store.ErrOperatorMissing) || p.cardRows(t) != rows || pushes() != log || refs() != remote {
+			t.Fatalf("a second push turn: %v", fmt.Sprint(err))
+		}
+	})
+}
--- a/cmd/ailang-worldd/operator_finish_readback_test.go
+++ b/cmd/ailang-worldd/operator_finish_readback_test.go
@@ -290,7 +290,7 @@
 		if now := p.state(t); !slices.Equal(now[1:], before[1:]) {
 			t.Fatal("the read-back changed the commit, refs, remote or effect trace")
 		}
-		line := "local commit " + j.Commit.SHA + " retained; PR confirmation " + card.Request + " verified; the push is admitted, and the runner does not push yet"
+		line := "local commit " + j.Commit.SHA + " retained; PR confirmation " + card.Request + " verified; the push is admitted until the card expires"
 		if got := reason(); got != "L"+line[1:] {
 			t.Fatalf("action status: %q", got)
 		}
@@ -312,7 +312,7 @@
 	t.Run("readback/reserved-not-expired", func(t *testing.T) {
 		defer at(card.ExpiresAt)()
 		before, rows := p.state(t), p.cardRows(t)
-		line := "local commit " + j.Commit.SHA + " retained; PR confirmation " + card.Request + " verified; the push is admitted, and the runner does not push yet"
+		line := "local commit " + j.Commit.SHA + " retained; PR confirmation " + card.Request + " verified; the push is admitted until the card expires"
 		var out, errOut syncBuffer
 		if err := p.run(); !errors.Is(err, store.ErrOperatorMissing) || p.state(t) != before || p.cardRows(t) != rows || reason() != "L"+line[1:] ||
 			runServiceRunner([]string{"finish-status", row.ID}, &out, &errOut, f.env) != exitOK || !strings.Contains(out.String(), "\n"+line+"\n") {
--- a/cmd/ailang-worldd/operator_finish_route_test.go
+++ b/cmd/ailang-worldd/operator_finish_route_test.go
@@ -476,6 +476,12 @@
 	})
 	// S10c: a key confirms the card on the real daemon; the runner reads it back and reserves the push.
 	probe.readBack(t, row, j, func() string {
+		status.Reason = ""
+		request("GET", status.StatusHref, nil, &status)
+		return status.Reason
+	})
+	// S11: the runner's next turn pushes exactly the approved commit to the bare remote, once.
+	probe.push(t, row, j, func() string {
 		status.Reason = ""
 		request("GET", status.StatusHref, nil, &status)
 		return status.Reason
--- a/cmd/ailang-worldd/operator_finish_runner.go
+++ b/cmd/ailang-worldd/operator_finish_runner.go
@@ -392,8 +392,10 @@
 	}
 	if j.Commit.State == store.OperatorLocalCommitDone && expired {
 		fmt.Fprintln(out, "local commit", j.Commit.SHA, "retained; PR confirmation", row.V3ID, "expired before the push was admitted; review the finish again for a fresh confirmation")
+	} else if j.Commit.State == store.OperatorLocalCommitDone && row.State == "awaiting-pr-confirmation" && j.PushPhase == "observed" {
+		fmt.Fprintln(out, "local commit", j.Commit.SHA, "pushed to", j.Pushed.Ref+"; PR confirmation", row.V3ID, "verified; the runner does not open the pull request yet")
 	} else if j.Commit.State == store.OperatorLocalCommitDone && row.State == "awaiting-pr-confirmation" && j.Push != "" {
-		fmt.Fprintln(out, "local commit", j.Commit.SHA, "retained; PR confirmation", row.V3ID, "verified; the push is admitted, and the runner does not push yet")
+		fmt.Fprintln(out, "local commit", j.Commit.SHA, "retained; PR confirmation", row.V3ID, "verified; the push is admitted until the card expires")
 	} else if j.Commit.State == store.OperatorLocalCommitDone && row.State == "awaiting-pr-confirmation" {
 		fmt.Fprintln(out, "local commit", j.Commit.SHA, "retained; PR confirmation", row.V3ID, "issued at /surface/confirm/"+row.V3ID+"; the runner reads it back after a key confirms it")
 	} else if j.Commit.State == store.OperatorLocalCommitDone {
@@ -412,7 +414,7 @@
 	defer cancel()
 	reply := make(chan error, 1)
 	look := *h
-	go func() { reply <- e.consumeFinish(ctx, c, look, src) }()
+	go func() { reply <- e.finishTurn(ctx, c, look, src) }()
 	for {
 		select {
 		case err := <-reply:
--- a/cmd/ailang-worldd/operator_runner.go
+++ b/cmd/ailang-worldd/operator_runner.go
@@ -185,7 +185,7 @@
 }
 
 func finishRefusal(err error) string {
-	for _, class := range []error{errOperatorFinishPreDispatch, errOperatorFinishApproval, errOperatorFinishReview, errOperatorFinishEligibility, errOperatorFinishTerminal,
+	for _, class := range []error{errOperatorFinishRemoteMoved, errOperatorFinishPushUncertain, errOperatorFinishPreDispatch, errOperatorFinishApproval, errOperatorFinishReview, errOperatorFinishEligibility, errOperatorFinishTerminal,
 		errOperatorFinishFence, errOperatorFinishCheck, errOperatorFinishUncertain, errOperatorCommitFailed} {
 		if errors.Is(err, class) {
 			return class.Error()
--- a/docs/QUICKSTART.md
+++ b/docs/QUICKSTART.md
@@ -2242,11 +2242,28 @@
 
 <!-- operator-finish-readback-fixture -->
 ```text
-local commit COMMIT-SHA retained; PR confirmation REQUEST-ID verified; the push is admitted, and the runner does not push yet
+local commit COMMIT-SHA retained; PR confirmation REQUEST-ID verified; the push is admitted until the card expires
 ```
 
-The runner does not push or open the pull request yet; that comes in a later
-sprint, so the commit is kept either way. If the confirmation does not verify,
+On the turn after that the runner pushes the commit. Under the episode lock it
+reads the approved branch on the remote first, checks the worktree again (F6),
+records that it is dispatching before the card's own expiry, pushes exactly the
+approved commit without force and records the receipt. The action card and
+`finish-status` then print:
+
+<!-- operator-finish-pushed-fixture -->
+```text
+local commit COMMIT-SHA pushed to refs/heads/BRANCH; PR confirmation REQUEST-ID verified; the runner does not open the pull request yet
+```
+
+If the branch already exists on the remote at another commit, the runner prints
+`the approved branch already exists on the remote at another commit; the local
+commit is retained and nothing was pushed`. If a push was dispatched and its
+outcome was lost, the next turn only reads the remote branch: the approved
+commit there is recorded as the push; anything else prints `the push was
+dispatched and its outcome is not proven; the local commit is retained and the
+runner never pushes it again`. The runner does not label or open the pull
+request yet, so the commit is kept either way. If the confirmation does not verify,
 the runner prints `the PR confirmation does not verify; the local commit is
 retained` on each turn. If the worktree, remote, title or body changed after the
 review, it prints `finish inputs changed after the PR confirmation (F6); the
@@ -2275,7 +2292,7 @@
 
 <!-- operator-finish-browser-verified-fixture -->
 ```text
-Local commit COMMIT-SHA retained; PR confirmation REQUEST-ID verified; the push is admitted, and the runner does not push yet
+Local commit COMMIT-SHA retained; PR confirmation REQUEST-ID verified; the push is admitted until the card expires
 ```
 
 If you choose **Refresh status** at or after the card's expiry instead, the link is gone and the
--- a/host/daemon/surface_operator_read.go
+++ b/host/daemon/surface_operator_read.go
@@ -157,8 +157,11 @@
 				status.Reason = "Local commit " + j.Commit.SHA + " retained; PR confirmation " + row.V3ID + " issued at /surface/confirm/" + row.V3ID + "; the runner reads it back after a key confirms it"
 			}
 			if row.State == "awaiting-pr-confirmation" && j.Push != "" {
-				status.Reason = "Local commit " + j.Commit.SHA + " retained; PR confirmation " + row.V3ID + " verified; the push is admitted, and the runner does not push yet"
+				status.Reason = "Local commit " + j.Commit.SHA + " retained; PR confirmation " + row.V3ID + " verified; the push is admitted until the card expires"
 			}
+			if row.State == "awaiting-pr-confirmation" && j.PushPhase == "observed" {
+				status.Reason = "Local commit " + j.Commit.SHA + " pushed to " + j.Pushed.Ref + "; PR confirmation " + row.V3ID + " verified; the runner does not open the pull request yet"
+			}
 			if expired {
 				status.Reason = "Local commit " + j.Commit.SHA + " retained; PR confirmation " + row.V3ID + " expired before the push was admitted; review the finish again for a fresh confirmation"
 			}
--- a/host/store/operator_finish.go
+++ b/host/store/operator_finish.go
@@ -31,6 +31,9 @@
 	CommitPhase string
 	OpenCheck   bool
 	Push        string // S10c: the reserved push's identity, request@decision, once a read-back verified the card
+	PushKey     OperatorStepKey
+	PushPhase   string               // S11: reserved (version 1 admitted, 2 dispatched) or observed
+	Pushed      OperatorFinishPushed // S11: the observed push receipt
 }
 
 // ReadOperatorFinishJournal projects only typed check and commit receipts.
@@ -69,7 +72,11 @@
 			}
 			out.CommitKey, out.CommitPhase = key, phase
 		case key.Kind == "push":
-			out.Push = key.Identity
+			if phase == "observed" && (json.Unmarshal(raw, &out.Pushed) != nil ||
+				out.Pushed.State != OperatorFinishPushDone || !operatorLocalOID.MatchString(out.Pushed.SHA)) {
+				return OperatorFinishJournal{}, ErrOperatorConflict
+			}
+			out.Push, out.PushKey, out.PushPhase = key.Identity, key, phase
 		case phase == "reserved":
 			out.OpenCheck = true
 		default:
--- a/host/store/operator_finish_dispatch_test.go
+++ b/host/store/operator_finish_dispatch_test.go
@@ -0,0 +1,111 @@
+package store
+
+import (
+	"encoding/json"
+	"errors"
+	"strings"
+	"testing"
+)
+
+// Row 243 V4 S11 M1 (design §3.3 Git push, judge-454 N2): the push's write-ahead dispatch record
+// admits one dispatch of the awaiting action's own reserved push, before its card's expiry, once;
+// every refusal writes nothing (cardState). The selector offers an admitted push only while its
+// card is fresh and a dispatched one at any time (read-only reconciliation), and never an observed
+// one; the journal decodes only a well-formed observed receipt.
+func TestOperatorFinishPushDispatch(t *testing.T) {
+	ctx := testCtx(t)
+	const approver = "ssh:mark-ssh"
+	reserved := func(t *testing.T) (*Credentials, OperatorCAS, OperatorFinishCard, string) {
+		t.Helper()
+		c, cas, card := cardFixture(t)
+		if err := c.LinkOperatorFinishCard(ctx, cas, "runner", card, card.CreatedAt); err != nil {
+			t.Fatal(err)
+		}
+		cas.Generation++
+		vrPut(t, c, card.Row("w1"), card.CreatedAt)
+		if err := c.ConsumeVerbRequest(ctx, card.Request, card.Digest, kdUse, approver, []byte("sig"), vrDecision, card.CreatedAt+10); err != nil {
+			t.Fatal(err)
+		}
+		if err := c.ReserveOperatorFinishPush(ctx, cas, "runner", card, approver, vrDecision, card.CreatedAt+20); err != nil {
+			t.Fatal(err)
+		}
+		cas.Generation++
+		return c, cas, card, card.Request + "@" + vrDecision
+	}
+	selected := func(t *testing.T, c *Credentials, now int64) bool {
+		t.Helper()
+		_, err := c.NextOperatorFinishPush(ctx, now)
+		if err != nil && !errors.Is(err, ErrOperatorMissing) {
+			t.Fatal(err)
+		}
+		return err == nil
+	}
+	for _, tc := range []struct {
+		name   string
+		owner  string
+		edit   func(*OperatorCAS, *OperatorFinishCard, *string, *int64)
+		update string
+		want   error
+	}{
+		{"owner", "other", nil, ``, ErrOperatorConflict},
+		{"no-owner", "", nil, ``, ErrOperatorInput},
+		{"expired", "runner", func(_ *OperatorCAS, card *OperatorFinishCard, _ *string, now *int64) { *now = card.ExpiresAt }, ``, ErrOperatorInput},
+		{"before-card", "runner", func(_ *OperatorCAS, card *OperatorFinishCard, _ *string, now *int64) { *now = card.CreatedAt - 1 }, ``, ErrOperatorInput},
+		{"generation", "runner", func(cas *OperatorCAS, _ *OperatorFinishCard, _ *string, _ *int64) { cas.Generation-- }, ``, ErrOperatorConflict},
+		{"card-receipt", "runner", func(_ *OperatorCAS, card *OperatorFinishCard, _ *string, _ *int64) {
+			card.SHA = strings.Repeat("d", 40)
+		}, ``, ErrOperatorConflict},
+		{"identity", "runner", func(_ *OperatorCAS, _ *OperatorFinishCard, id *string, _ *int64) { *id += "x" }, ``, ErrOperatorConflict},
+		{"no-identity", "runner", func(_ *OperatorCAS, _ *OperatorFinishCard, id *string, _ *int64) { *id = "" }, ``, ErrOperatorInput},
+		{"not-awaiting", "runner", nil, `UPDATE operator_actions SET state = 'uncertain'`, ErrOperatorConflict},
+		{"dispatched", "runner", nil, `UPDATE operator_action_steps SET version = 2 WHERE kind = 'push'`, ErrOperatorConflict},
+		{"step-owner", "runner", nil, `UPDATE operator_action_steps SET owner = 'other' WHERE kind = 'push'`, ErrOperatorConflict},
+	} {
+		t.Run(tc.name, func(t *testing.T) {
+			c, cas, card, id := reserved(t)
+			now := card.ExpiresAt - 1
+			if tc.edit != nil {
+				tc.edit(&cas, &card, &id, &now)
+			}
+			if tc.update != "" {
+				operatorExec(t, c, tc.update)
+			}
+			before := cardState(t, c)
+			if err := c.BeginOperatorFinishPush(ctx, cas, tc.owner, card, id, now); !errors.Is(err, tc.want) || cardState(t, c) != before {
+				t.Fatalf("%s: %v, want %v without a write", tc.name, err, tc.want)
+			}
+		})
+	}
+	t.Run("dispatched-once", func(t *testing.T) {
+		c, cas, card, id := reserved(t)
+		if !selected(t, c, card.ExpiresAt-1) || selected(t, c, card.ExpiresAt) {
+			t.Fatal("an admitted push is offered only while its card is fresh")
+		}
+		if err := c.BeginOperatorFinishPush(ctx, cas, "runner", card, id, card.ExpiresAt-1); err != nil {
+			t.Fatal(err)
+		}
+		before := cardState(t, c)
+		if err := c.BeginOperatorFinishPush(ctx, cas, "runner", card, id, card.ExpiresAt-1); !errors.Is(err, ErrOperatorConflict) || cardState(t, c) != before {
+			t.Fatalf("a second dispatch: %v", err)
+		}
+		if !selected(t, c, card.ExpiresAt) || !selected(t, c, card.ExpiresAt+3600) {
+			t.Fatal("a dispatched push is offered for read-only reconciliation after its card's expiry")
+		}
+		pushed := OperatorFinishPushed{State: OperatorFinishPushDone, Remote: "https://github.com/fixture/approved.git", Ref: "refs/heads/world/w1", SHA: card.SHA}
+		receipt, _ := json.Marshal(pushed)
+		key := OperatorStepKey{Action: cas, Owner: "runner", Kind: "push", Identity: id, Version: OperatorFinishPushDispatched}
+		if err := c.ObserveOperatorStep(ctx, key, receipt); err != nil {
+			t.Fatal(err)
+		}
+		j, err := c.ReadOperatorFinishJournal(ctx, cas)
+		if err != nil || j.Push != id || j.PushPhase != "observed" || j.PushKey.Version != 3 || j.Pushed != pushed || selected(t, c, card.CreatedAt+30) {
+			t.Fatalf("observed push: %+v %v", j, err)
+		}
+		for _, bad := range []string{`{"state":"pushed","sha":"x"}`, `{"state":"dispatched","sha":"` + card.SHA + `"}`, `[`} {
+			operatorExec(t, c, `UPDATE operator_action_steps SET receipt = '`+bad+`' WHERE kind = 'push'`)
+			if _, err := c.ReadOperatorFinishJournal(ctx, cas); !errors.Is(err, ErrOperatorConflict) {
+				t.Fatalf("malformed push receipt %s: %v", bad, err)
+			}
+		}
+	})
+}
--- a/host/store/operator_finish_push.go
+++ b/host/store/operator_finish_push.go
@@ -0,0 +1,71 @@
+package store
+
+import (
+	"context"
+	"encoding/json"
+)
+
+// OperatorFinishPushed is the observed receipt of a finish push (design §3.3 Git push): the
+// approved remote URL, the full branch ref, the exact SHA now at that ref and the ref's value the
+// runner read before it dispatched ("" when the branch was absent).
+type OperatorFinishPushed struct {
+	State  string `json:"state"`
+	Remote string `json:"remote"`
+	Ref    string `json:"ref"`
+	SHA    string `json:"sha"`
+	Before string `json:"before"`
+}
+
+// OperatorFinishPushDone is the one observed push state.
+const OperatorFinishPushDone = "pushed"
+
+// Push step versions (schema 10 admits them; no new state or column): the read-back reserves
+// version 1, BeginOperatorFinishPush records the write-ahead dispatch as version 2, and
+// ObserveOperatorStep records the receipt as observed version 3.
+const (
+	OperatorFinishPushAdmitted   int64 = 1
+	OperatorFinishPushDispatched int64 = 2
+)
+
+// NextOperatorFinishPush is the runner's bounded selector for the push turn (S11, judge-454 N2): an
+// awaiting finish action whose push is reserved and not observed, either never dispatched while its
+// linked card is fresh, or dispatched (any time), for read-only reconciliation.
+func (c *Credentials) NextOperatorFinishPush(ctx context.Context, now int64) (OperatorActionRow, error) {
+	if err := c.operatorAccess(ctx); err != nil {
+		return OperatorActionRow{}, err
+	}
+	return scanOperatorAction(c.db.QueryRowContext(ctx, `SELECT `+operatorColumns+` FROM operator_actions
+		WHERE kind='finish' AND state='awaiting-pr-confirmation'
+		AND EXISTS (SELECT 1 FROM operator_action_steps p WHERE p.action_id=operator_actions.id AND p.kind='push'
+			AND p.phase='reserved' AND p.owner=operator_actions.owner
+			AND (p.version=2 OR p.version=1 AND EXISTS (SELECT 1 FROM operator_action_steps s WHERE s.action_id=operator_actions.id
+				AND s.kind='v3-card' AND s.identity=operator_actions.v3_id AND s.owner=operator_actions.owner
+				AND json_extract(s.receipt,'$.expiresAt')>?)))
+		ORDER BY created_at,id LIMIT 1`, now))
+}
+
+// BeginOperatorFinishPush is the push's write-ahead record (design §3.3 Git push, §4.3 F1 step 4):
+// before the one dispatch, the admitted push of the awaiting action at cas, under owner, whose
+// linked card is exactly card, becomes dispatched, only before the card's own signed expiry (a
+// reserved push's own deadline). A second dispatch is refused: version 2 is never re-begun, so a
+// crash after it is reconciled read-only from the exact remote ref.
+func (c *Credentials) BeginOperatorFinishPush(ctx context.Context, cas OperatorCAS, owner string, card OperatorFinishCard,
+	identity string, now int64) error {
+	if err := c.operatorAccess(ctx); err != nil {
+		return err
+	}
+	if owner == "" || identity == "" || now < card.CreatedAt || now >= card.ExpiresAt {
+		return ErrOperatorInput
+	}
+	receipt, err := json.Marshal(card)
+	if err != nil {
+		return err
+	}
+	res, err := c.db.ExecContext(ctx, `UPDATE operator_action_steps SET version=2
+		WHERE kind='push' AND identity=? AND action_id=? AND phase='reserved' AND version=1 AND owner=?
+		AND EXISTS (SELECT 1 FROM operator_actions a JOIN operator_action_steps s ON s.action_id=a.id AND s.kind='v3-card'
+			AND s.identity=a.v3_id AND s.owner=a.owner AND s.receipt=?
+			WHERE a.id=? AND a.digest=? AND a.generation=? AND a.owner=? AND a.kind='finish' AND a.state='awaiting-pr-confirmation')`,
+		identity, cas.ID, owner, receipt, cas.ID, cas.Digest[:], cas.Generation, owner)
+	return operatorChangedOne(res, err)
+}
--- a/host/worktree/push.go
+++ b/host/worktree/push.go
@@ -4,14 +4,28 @@
 	"context"
 	"fmt"
 	"regexp"
+	"slices"
 	"strings"
+
+	"github.com/sunholo-data/ailang-world/host/childenv"
 )
 
 // Push sends exactly sha to branch without force, through the bounded git site.
 func Push(ctx context.Context, git, dir, remote, sha, branch string) error {
+	return push(ctx, git, nil, dir, remote, sha, branch)
+}
+
+// PushIsolated is Push through RunIsolated's scrubbed environment, with config (leading -c
+// options, the operator runner's credential boundary) before the push: the same validation,
+// argv and non-force refspec.
+func PushIsolated(ctx context.Context, git string, config, env []string, dir, remote, sha, branch string) error {
+	return push(context.WithValue(ctx, isolatedGitEnvKey{}, isolatedGitInput{env: childenv.Scrubbed(env)}), git, config, dir, remote, sha, branch)
+}
+
+func push(ctx context.Context, git string, config []string, dir, remote, sha, branch string) error {
 	if remote == "" || strings.HasPrefix(remote, "-") || !regexp.MustCompile(`^[0-9a-f]{40}$`).MatchString(sha) ||
 		branch == "" || strings.ContainsAny(branch, " :+~^?*[\\\r\n") || strings.HasPrefix(branch, "-") {
 		return fmt.Errorf("worktree: invalid push destination")
 	}
-	return runGit(ctx, git, []string{"-C", dir, "-c", "core.hooksPath=/dev/null", "push", remote, sha + ":refs/heads/" + branch}, nil)
+	return runGit(ctx, git, append(slices.Clone(config), "-C", dir, "-c", "core.hooksPath=/dev/null", "push", remote, sha+":refs/heads/"+branch), nil)
 }
--- a/host/worktree/push_test.go
+++ b/host/worktree/push_test.go
@@ -56,3 +56,48 @@
 		}
 	}
 }
+
+// Row 243 V4 S11 M1: the operator runner's push is Push with leading config and RunIsolated's
+// scrubbed environment: the config is applied, the push is still non-force, and the same
+// destination validation refuses before any Git runs.
+func TestPushIsolatedAppliesConfigAndNeverForces(t *testing.T) {
+	git, err := exec.LookPath("git")
+	if err != nil {
+		t.Skip("git unavailable")
+	}
+	ctx := context.Background()
+	root := t.TempDir()
+	repo, remote := filepath.Join(root, "repo"), filepath.Join(root, "remote.git")
+	query := func(args ...string) string {
+		t.Helper()
+		out, err := Output(ctx, git, args)
+		if err != nil {
+			t.Fatal(err)
+		}
+		return strings.TrimSpace(out)
+	}
+	query("init", "-q", repo)
+	query("init", "--bare", "-q", remote)
+	query("-C", repo, "config", "user.name", "Fixture")
+	query("-C", repo, "config", "user.email", "fixture@example.invalid")
+	query("-C", repo, "commit", "--allow-empty", "-qm", "base")
+	base := query("-C", repo, "rev-parse", "HEAD")
+	query("-C", repo, "commit", "--allow-empty", "-qm", "tip")
+	tip := query("-C", repo, "rev-parse", "HEAD")
+	env := []string{"HOME=" + root, "PATH=" + os.Getenv("PATH"), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null"}
+	if err := PushIsolated(ctx, git, []string{"-c", "protocol.file.allow=never"}, env, repo, remote, tip, "world/ep1"); err == nil {
+		t.Fatal("the leading config was not applied")
+	}
+	if err := PushIsolated(ctx, git, nil, env, repo, remote, tip, "world/ep1"); err != nil {
+		t.Fatal(err)
+	}
+	if err := PushIsolated(ctx, git, nil, env, repo, remote, base, "world/ep1"); err == nil ||
+		query("--git-dir", remote, "rev-parse", "refs/heads/world/ep1") != tip {
+		t.Fatal("a non-fast-forward isolated push moved the remote")
+	}
+	for _, branch := range []string{"+main", "-f", "a:b"} {
+		if err := PushIsolated(ctx, git, nil, env, repo, remote, tip, branch); err == nil || !strings.Contains(err.Error(), "invalid push destination") {
+			t.Fatalf("accepted unsafe branch %q: %v", branch, err)
+		}
+	}
+}
````


### M3 — the expired line reworded

````diff M3
--- a/cmd/ailang-worldd/operator_finish_chrome_test.go
+++ b/cmd/ailang-worldd/operator_finish_chrome_test.go
@@ -239,7 +239,7 @@
 		t.Fatalf("last second: %+v", s)
 	}
 	at(card.ExpiresAt)
-	expired := "Local commit " + card.SHA + " retained; PR confirmation " + card.Request + " expired before the push was admitted; review the finish again for a fresh confirmation"
+	expired := "Local commit " + card.SHA + " retained; PR confirmation " + card.Request + " expired before the push was admitted; the commit stays local and unpushed, and the World app does not offer a fresh finish review for a committed worktree yet"
 	refreshed(false, expired)
 	if s := status(); s.ConfirmHref != "" || s.Reason != expired {
 		t.Fatalf("expired: %+v", s)
--- a/cmd/ailang-worldd/operator_finish_expiry_test.go
+++ b/cmd/ailang-worldd/operator_finish_expiry_test.go
@@ -5,7 +5,8 @@
 // remote approval", judge-454 N1): an awaiting card that expires before the runner admits its push
 // is never re-put, read back or reserved. Before the runner's turn the action card and finish-status
 // already say so; the runner's turn expires the action at the card's own expiry and releases the
-// episode for a fresh review, keeping the commit, the link and the V3 row.
+// episode, keeping the commit, the link and the V3 row. S11 M3: the committed worktree gets no fresh
+// finish review yet, and the expired line says so.
 
 import (
 	"errors"
@@ -42,7 +43,7 @@
 				awaiting.Owner, awaiting.Generation, row.ID)
 		}()
 		line := "local commit " + j.Commit.SHA + " retained; PR confirmation " + card.Request +
-			" expired before the push was admitted; review the finish again for a fresh confirmation"
+			" expired before the push was admitted; the commit stays local and unpushed, and the World app does not offer a fresh finish review for a committed worktree yet"
 		status := func(when string) {
 			t.Helper()
 			if got := reason(); got != "L"+line[1:] {
@@ -85,6 +86,23 @@
 		if owner, err := store.ReadOperatorEpisodeOwner(ctx, f.creds, row.Episode); err != nil || owner != "" {
 			t.Fatalf("the expired action still holds the episode: %q %v", owner, err)
 		}
+		// S11 M3: as the expired line says, the finish inputs still pass but the committed worktree
+		// has no uncommitted path, so its review is refused and the catalogue offers none.
+		ro, err := store.OpenCredentialsReadOnly(runnerDB(f.c.Credentials))
+		if err != nil {
+			t.Fatal(err)
+		}
+		defer ro.Close()
+		in, err := f.env.finishInputs(ctx, f.c, f.src, ro, row.Episode, nil)
+		if err != nil {
+			t.Fatalf("the expired episode's finish inputs: %v", err)
+		}
+		if _, err := in.frozen(ctx); !errors.Is(err, errOperatorFinishReview) {
+			t.Fatalf("a committed worktree's review: %v, want %v", err, errOperatorFinishReview)
+		}
+		if _, offered := f.env.finishCatalogue(ctx, f.c, f.src)[row.Episode]; offered {
+			t.Fatal("the expired line says no fresh review is offered, but the catalogue offers one")
+		}
 		held, heldRows := p.state(t), p.cardRows(t)
 		if err := p.run(); !errors.Is(err, store.ErrOperatorMissing) || p.state(t) != held || p.cardRows(t) != heldRows {
 			t.Fatalf("an expired action was offered again: %v", err)
--- a/cmd/ailang-worldd/operator_finish_runner.go
+++ b/cmd/ailang-worldd/operator_finish_runner.go
@@ -391,7 +391,7 @@
 		expired = err == nil && e.terminal.now() >= card.ExpiresAt
 	}
 	if j.Commit.State == store.OperatorLocalCommitDone && expired {
-		fmt.Fprintln(out, "local commit", j.Commit.SHA, "retained; PR confirmation", row.V3ID, "expired before the push was admitted; review the finish again for a fresh confirmation")
+		fmt.Fprintln(out, "local commit", j.Commit.SHA, "retained; PR confirmation", row.V3ID, "expired before the push was admitted; the commit stays local and unpushed, and the World app does not offer a fresh finish review for a committed worktree yet")
 	} else if j.Commit.State == store.OperatorLocalCommitDone && row.State == "awaiting-pr-confirmation" && j.PushPhase == "observed" {
 		fmt.Fprintln(out, "local commit", j.Commit.SHA, "pushed to", j.Pushed.Ref+"; PR confirmation", row.V3ID, "verified; the runner does not open the pull request yet")
 	} else if j.Commit.State == store.OperatorLocalCommitDone && row.State == "awaiting-pr-confirmation" && j.Push != "" {
--- a/docs/QUICKSTART.md
+++ b/docs/QUICKSTART.md
@@ -2273,12 +2273,14 @@
 
 <!-- operator-finish-expired-fixture -->
 ```text
-local commit COMMIT-SHA retained; PR confirmation REQUEST-ID expired before the push was admitted; review the finish again for a fresh confirmation
+local commit COMMIT-SHA retained; PR confirmation REQUEST-ID expired before the push was admitted; the commit stays local and unpushed, and the World app does not offer a fresh finish review for a committed worktree yet
 ```
 
 On its next turn the runner marks the action `expired` at the card's own expiry
-and releases the episode, so a fresh `episode finish` review can be requested.
-The commit, the card and its receipts are kept.
+and releases the episode. The commit, the card and its receipts are kept. The
+worktree's change is now committed, and the World app's finish review covers
+only uncommitted changes, so it offers no fresh review for this worktree yet:
+the commit stays local and unpushed.
 
 In the browser, both key gestures happen on World pages. `TestOperatorFinishWalkthroughInChrome`
 runs this walkthrough on the fixture with a virtual passkey and the runner's turns. Enter the line
--- a/host/daemon/surface_operator_read.go
+++ b/host/daemon/surface_operator_read.go
@@ -163,7 +163,7 @@
 				status.Reason = "Local commit " + j.Commit.SHA + " pushed to " + j.Pushed.Ref + "; PR confirmation " + row.V3ID + " verified; the runner does not open the pull request yet"
 			}
 			if expired {
-				status.Reason = "Local commit " + j.Commit.SHA + " retained; PR confirmation " + row.V3ID + " expired before the push was admitted; review the finish again for a fresh confirmation"
+				status.Reason = "Local commit " + j.Commit.SHA + " retained; PR confirmation " + row.V3ID + " expired before the push was admitted; the commit stays local and unpushed, and the World app does not offer a fresh finish review for a committed worktree yet"
 			}
 		case j.OpenCheck || j.CommitPhase == "reserved":
 			status.Reason = "Finish outcome uncertain; inspect durable receipts"
````

