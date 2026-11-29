# w-world-address-bar-verbs-v4 — S10e sprint plan

## 0. Scope and outcome

Row 243, iteration 456. Design r1 with its r2 quorum verdict (PROCEED 3/3) stays in force and is not reopened. This plan lands the browser half the S10d plan's §8 left: the live-Chrome finish walkthrough in which the operator's key confirms the linked V3 card as the **second key gesture**, reached from the action card's **Confirm the pull request with your key** link (S10d M2) and read back by the runner (S10c) to the verified line; the Chrome expiry row; judge-447 C-01's on-page finish-panel form; the QUICKSTART walkthrough of the second gesture, run by the Chrome test exactly as printed; and judge-455's J56 and J49. Every fixture is local: stores from the real migrations under `t.TempDir()`, the route rig's fake remote (a bare repository under `t.TempDir()`), fake `gh` and `git` wrappers, the fake check MCP and report, the existing fake agent child, the real daemon behind an `httptest` server on its real mux, the served `app.js`, `card.js` and `confirm.js` bytes in a headless Chrome with its own temporary profile and port, and a CDP virtual authenticator holding approvaltest's ES256 key (`virtualPasskey`, D-WORLD-109). Nothing reaches GitHub or any network, pushes, labels, opens a PR, records, detaches, revokes, enrols a real key or touches a real store.

**Outcome A.** S10e lands **M1 + M2** whole (424 changed lines under `cmd host docs app`; cap 1,400). M3 (the successor finish after an expired card) was "only if it fits, else S11" with "if this needs a production change, specify it for S11 with evidence": it needs one (measured, §1.5), so it is specified for S11 (§8), not cut from a landing milestone. Nothing in M1 or M2 is cut; M1 is not displaced.

- **M1 — the Chrome second gesture and the Chrome expiry row (317 lines).** `TestOperatorFinishWalkthroughInChrome` (`cmd/ailang-worldd/operator_finish_chrome_test.go`, new) runs on `newFinishRoute`, the route-worker rig **moved** out of `TestOperatorFinishRouteWorker` into a helper (the 174 setup lines are byte-identical inside the helper at M1, §1.5; the route test keeps every row: the same 127 subtests in the same order on base and stage, §1.3). In Chrome: the finish line from QUICKSTART entered on the bar → **Request approval** → the one stable action URL → **Confirm with passkey** (the first gesture, `sign_count` 1 → 2, one WebAuthn get with the action's own challenge) → a runner turn that claims, checks and commits → a runner turn that issues the linked card → **Refresh status** shows the issued line and the link → the expiry row: the link at the card's last second, gone at `ExpiresAt` with the S10d expired line, back after the clock returns → the link tapped → the confirmation card's **Approve with your passkey** (the second gesture, `sign_count` 2 → 3, one WebAuthn get with the V3 card's own challenge, `Approval recorded`) → a runner turn that reads it back and reserves the push → the same action card shows `verified; the push is admitted` with the link gone. Counts (finish actions, V3 rows, push reservations, passkey counter) after every step; no CSP violation on any page; the bare remote's HEAD and the fake `gh`/`git` remote-write trace unchanged.
- **M2 — C-01's finish-panel form, QUICKSTART, J56 and J49 (151 more lines).**
  - **C-01 (judge-447), on-page finish-panel form.** In the walkthrough: the finish review is shown, a newer line that only says (no panel) is entered, and the stale panel's **Request approval** is tapped: no POST (a page-side fetch counter), no action row, no navigation, no stored draft. The production mutant `const live = () => el.isConnected;` (`host/surfacepage/app/app.js:3557`) is KILLED; the pure C-01 (`app.js:1562`) is KILLED again on the stage by `TestOperatorStartWalkthroughInChrome` and also by the new walkthrough.
  - **QUICKSTART** extends "Prepare a local finish in the World app" with the browser walkthrough of both gestures and prints the verified line the action card shows; the Chrome test reads the finish line and the verified line from the fixture markers and runs them exactly as printed (rule 3k), and checks each control by the name QUICKSTART prints.
  - **J56 (judge-455):** `readback/objects-use-site` drives the fake daemon's use site (`if proxied(r.Method, r.URL.Path)`, `operator_finish_route_test.go:134` on the stage): with only the decision named, a GET and a POST of the request object must reach the default arm's refusal (recorded, 400) and never be proxied. The revert to the S10c GET-prefix proxy is KILLED by that row.
  - **J49 (judge-455):** the `card.js` allowlist test gains the protocol-relative `//surface/confirm/vr-<16 hex>` case; `^\/{0,2}surface` is KILLED by node executing the served bytes.

S10e stops before every remote write and is **test + docs only**: no production file changes (§1.4: `production-files-changed 0` with a firing control, every row of the S10d plan's §1.4 table equal on base and both stages, `SUBPROCESS_AND_CONTEXT_SITE_CENSUS_OK 90` identical). No `.ail` change, no new subprocess site, no new production context root, no production test hook. Carried to S11, **not** in S10e: judge-454 **N2** (re-check the card's expiry and F6 at dispatch, push exactly `card.SHA`, a reserved push's own deadline), the **real second runner process**, **N3** (the F6 title equivalent), the push, label, PR and finish record themselves, and the **successor finish after an expired card** (§1.5, measured: it needs a production change).

## 1. Measurements

### 1.1 Base and provenance

- Base `43fe9dfb5fb07a244ec572f0db911b7669bd3dbd` (origin/dev). Re-measured by this planner: the S10d merge `ebc24f843aab19c56f716f3b8af6ac1eab41eb31` is an ancestor (`git merge-base --is-ancestor`), and `git diff --stat ebc24f84 43fe9dfb -- cmd host docs app` is **38 files, 530 insertions, 181 deletions** (711 lines): the iteration-455 record (`f0bb39ec`, docs only, outside these paths) and attended PR #743 (row 275 S2, AILANG v0.64.1 for every role but tool): `cmd/ailang-worldd/{cliwalk_e2e,demo_proof,demo,marketing_chrome}_test.go`, `cmd/world-publish/fences.go`, `docs/QUICKSTART.md` and `docs/SELF_MOD_PUBLISH.md` (pin paths), and `host/{capsule,coordinator,daemon,evidence,pins,pkgproj,sketchtest,verifygate}` pin tests and fixtures. **None** is an operator-finish file (`grep -c operator_finish` = 0); the only overlap with S10e's files is `docs/QUICKSTART.md`, whose pin lines S10e does not touch.
- The sprint worktree `/Users/voightkampff/dev/sunholo-data/.wt-world-iter456-row243-v4s10e` was clean at `43fe9dfb`. This planner wrote only the two plan files there (untracked). No git write anywhere: numstats come from `git diff --no-index` (read-only), status reads used `GIT_OPTIONAL_LOCKS=0`.
- Every stage is a `git archive 43fe9dfb` export under `$S/st-M1` and `$S/st-M2` with cumulative changes; `$S/base-tree` is the pristine export (`$S` = `$HOME/.ailang/state/world-iter456/plan-scratch`).
- Controller base fail sets (`$STATE/base`, read only; `baseline.done` ends `ALL_DONE for 43fe9dfb…`): cmd-plain **11** (exactly the row-271 set in `CMD_SKIP`: `TestCLIAgainstSeToolsDaemon`, `TestCLINoGenesisIsNoWorldHead`, eight `TestDemoSeed*`, `TestMarketingStillRoutes`; #743 did not change it), daemon-plain 3 and daemon-race 3 (the three SeTools reds), broker-plain **1** (`TestRunBoundedHeadTailTimeoutKeepsPartialOutput`, a load-sensitive fixture), every other leg 0 (store, surfacepage, verifygate, agentrun, authority, verbs, checkrun, worktree).

### 1.2 Size and cut

| Milestone | Cumulative added | Cumulative deleted | Cumulative changed | Increment |
|---|---:|---:|---:|---:|
| M1 Chrome second gesture + Chrome expiry row | 305 | 12 | 317 | 317 |
| M2 C-01 finish panel + QUICKSTART + J56 + J49 | 409 | 15 | 424 | 151 (its own patch against M1: 126 added, 25 deleted) |
| M3 successor finish (cut to S11, §1.5) | — | — | — | needs a production change |

- Measure: `git diff -M --numstat 43fe9dfb5fb07a244ec572f0db911b7669bd3dbd HEAD -- cmd host docs app`. No renames, no deletions.
- **Production lines: 0.** Every changed line is a test or QUICKSTART line (§1.4). The S10d plan's §8 estimate was ≈ 260 for M1 (measured 317: the rig is reused, and the walkthrough adds counts, CSP, `__gets`, a page-state dump for the load-sensitive first bar entry and the remote checks) and ≈ 60 for C-01 + QUICKSTART + J56/J49 (measured 151; the C-01 block and the QUICKSTART-reading assertions are larger than estimated, and gofmt realigns the `finishRoute` struct when M2 adds two fields).
- Expected after the M1 commit:

````text numstat-M1
255	0	cmd/ailang-worldd/operator_finish_chrome_test.go
49	12	cmd/ailang-worldd/operator_finish_route_test.go
1	0	docs/QUICKSTART.md
````

- Expected after the M2 commit (cumulative, base-relative):

````text numstat-M2
303	0	cmd/ailang-worldd/operator_finish_chrome_test.go
26	0	cmd/ailang-worldd/operator_finish_readback_test.go
60	14	cmd/ailang-worldd/operator_finish_route_test.go
19	0	docs/QUICKSTART.md
1	1	host/surfacepage/operator_test.go
````

- Unfiltered sum with the two plan files committed as new files: **3043** (424 product + 2247 plan + 372 JSON lines).

### 1.3 Baseline, race budgets and timings

- **Paired `-race` readings** (`accept.sh … outside-race`, inside `outside.sh <M> focused`): each reading runs the base tree, then the stage, on the same named tests (cmd: `TestOperatorFinishRouteWorker|TestOperatorFinishWalkthroughInChrome|TestOperatorFinishVerbArgv|TestOperatorFinishBodyChecks|TestOperatorFinishReadiness|TestOperatorFinishAuth` with the 11-test skip; daemon: `TestOperatorFinishLinkedCard|TestOperatorCardAssets`, the walkthrough's daemon neighbours, unchanged by S10e). The verdict is the minimum added total over three readings; a test absent from the base counts its whole stage time. `uptime` with every reading.
- M2 (`outside.M2.focused.E8Exnn`, `accept.M2.outside-race.nA9Lzw`):
  - `RACE_READING cmd/ailang-worldd reading=1 added=5.55s base_load=[6.61 6.48 6.93] stage_load=[6.33 6.40 6.88]` (all of it `TestOperatorFinishAuth`, which S10e does not touch: 8.56 → 14.11 s)
  - `RACE_READING cmd/ailang-worldd reading=2 added=1.45s base_load=[5.13 6.07 6.73] stage_load=[4.93 5.97 6.68]` (again `TestOperatorFinishAuth`, 7.09 → 8.54 s)
  - `RACE_READING cmd/ailang-worldd reading=3 added=0.02s base_load=[5.32 5.98 6.66] stage_load=[4.89 5.82 6.58]`
  - `RACE_BUDGET cmd/ailang-worldd added_min=0.02s cap=15s readings=5.55,1.45,0.02`
  - `RACE_READING host/daemon reading=1 added=0.00s` / `reading=2 added=0.01s` / `reading=3 added=0.03s` (load 4.7–5.2); `RACE_BUDGET host/daemon added_min=0.00s cap=12s readings=0.00,0.01,0.03`
  - `TestOperatorFinishRouteWorker` under `-race`: stage 12.43/11.55/12.36 s vs base 12.50/12.15/13.46 s (added 0.00 on every reading).
- M1 (`outside.M1.focused.RuUcrf`):
  - `RACE_READING cmd/ailang-worldd reading=1 added=0.36s base_load=[5.04 5.61 6.10] stage_load=[4.76 5.51 6.05]`
  - `RACE_READING cmd/ailang-worldd reading=2 added=0.80s base_load=[5.84 5.75 6.12] stage_load=[6.20 5.83 6.14]`
  - `RACE_READING cmd/ailang-worldd reading=3 added=0.92s base_load=[6.53 5.92 6.17] stage_load=[5.97 5.84 6.13]`
  - `RACE_BUDGET cmd/ailang-worldd added_min=0.36s cap=15s readings=0.36,0.80,0.92`
  - `RACE_READING host/daemon reading=1 added=0.07s` / `reading=2 added=0.02s` / `reading=3 added=0.03s` (load 4.2–5.1); `RACE_BUDGET host/daemon added_min=0.02s cap=12s readings=0.07,0.02,0.03`
  - `TestOperatorFinishRouteWorker` under `-race`: stage 10.81/11.59/12.50 s vs base 11.29/11.19/11.81 s (added 0.00/0.40/0.69).
- **Totals.** By the minimum-reading rule: cmd **+0.02 s** at M2 (M1 +0.36 s; cap 15 s), daemon **+0.00 s** at M2 (M1 +0.02 s; cap 12 s). S10e adds no daemon test, and the cmd test it adds is a 0.00 s skip under `-race`; the only cmd race cost is the route test's one new subtest. **PENDING — controller to measure:** `/bin/bash $S/outside.sh $S/st-M2 M2 whole` (whole cmd/daemon/store/verifygate/broker/surfacepage TEXT fail-set compares and the 900 s race bound; the S10d merge CI run 46271228423 read the daemon race at 413.1 s).
- **New tests in `cmd/ailang-worldd` and `host/daemon`.** One: `TestOperatorFinishWalkthroughInChrome` (cmd). Under `-race` without `WORLD_CHROME` (CI, and every leg above) it is a counted skip in **0.00 s** (`--- SKIP: TestOperatorFinishWalkthroughInChrome (0.00s)` on all three stage readings; `startPasskeyBrowser` skips before the rig is built), so it adds 0 s to the CI race budget. One new subtest of `TestOperatorFinishRouteWorker` (`readback/objects-use-site`, M2). No daemon test is added or changed.
- **`TestOperatorFinishRouteWorker`, same rows.** `go test -v -run '^TestOperatorFinishRouteWorker$'`: base 127 `=== RUN` names, `st-M1` the same 127 in the same order (`diff` empty), `st-M2` 128 (plus `readback/objects-use-site` after `readback/objects-narrow`); all PASS (base 9.38 s, M1 10.40 s, M2 9.15 s; `$S/route-*.raw`, `$S/subtests-*.txt`).
- **Chrome walkthroughs** (`outside.sh <stage> <M> chrome`, `CHROME_READINGS=3`): each reading runs the base tree's `TestOperatorStartWalkthroughInChrome`, then the stage's start walkthrough, the new finish walkthrough and `TestOperatorFakePresetEligibility`, then one more stage reading of the finish walkthrough with `TMPDIR` under a 1777 parent.
- M2, final stage (`outside.M2.chrome.xY79pb`):
  - `CHROME_READING start base 1 --- PASS: TestOperatorStartWalkthroughInChrome (6.52s) load=[6.12 5.83 5.98]`
  - `CHROME_READING start stage 1 --- PASS: TestOperatorStartWalkthroughInChrome (6.43s) load=[7.31 6.08 6.07]`
  - `CHROME_READING finish stage 1 --- PASS: TestOperatorFinishWalkthroughInChrome (5.36s) load=[7.31 6.08 6.07]`
  - `CHROME_READING start base 2 --- PASS: TestOperatorStartWalkthroughInChrome (6.48s) load=[11.40 7.04 6.41]`
  - `CHROME_READING start stage 2 --- PASS: TestOperatorStartWalkthroughInChrome (6.39s) load=[10.80 6.99 6.40]`
  - `CHROME_READING finish stage 2 --- PASS: TestOperatorFinishWalkthroughInChrome (5.68s) load=[10.80 6.99 6.40]`
  - `CHROME_READING start base 3 --- PASS: TestOperatorStartWalkthroughInChrome (6.54s) load=[9.75 6.94 6.39]`
  - `CHROME_READING start stage 3 --- PASS: TestOperatorStartWalkthroughInChrome (6.60s) load=[9.37 6.91 6.38]`
  - `CHROME_READING finish stage 3 --- PASS: TestOperatorFinishWalkthroughInChrome (5.69s) load=[9.37 6.91 6.38]`
  - `CHROME_PAIRED start base=3/3 stage=3/3 finish stage=3/3`
  - `CHROME_READING finish-1777 stage --- PASS: TestOperatorFinishWalkthroughInChrome (5.61s) load=[12.31 7.67 6.66]`
- M1, final stage (`outside.M1.chrome.ZmgWHC`):
  - `CHROME_READING start base 1 --- PASS: TestOperatorStartWalkthroughInChrome (6.61s) load=[3.50 5.01 5.71]`
  - `CHROME_READING start stage 1 --- PASS: TestOperatorStartWalkthroughInChrome (6.65s) load=[5.79 5.46 5.86]`
  - `CHROME_READING finish stage 1 --- PASS: TestOperatorFinishWalkthroughInChrome (3.97s) load=[5.79 5.46 5.86]`
  - `CHROME_READING start base 2 --- PASS: TestOperatorStartWalkthroughInChrome (6.50s) load=[6.43 5.62 5.91]`
  - `CHROME_READING start stage 2 --- PASS: TestOperatorStartWalkthroughInChrome (6.71s) load=[8.50 6.10 6.08]`
  - `CHROME_READING finish stage 2 --- PASS: TestOperatorFinishWalkthroughInChrome (4.88s) load=[8.50 6.10 6.08]`
  - `CHROME_READING start base 3 --- PASS: TestOperatorStartWalkthroughInChrome (6.27s) load=[8.10 6.10 6.08]`
  - `CHROME_READING start stage 3 --- FAIL: TestOperatorStartWalkthroughInChrome (11.05s) load=[7.78 6.09 6.08]`
  - `CHROME_READING finish stage 3 --- PASS: TestOperatorFinishWalkthroughInChrome (3.72s) load=[7.78 6.09 6.08]`
  - `CHROME_PAIRED start base=3/3 stage=2/3 finish stage=3/3`
  - `CHROME_READING finish-1777 stage --- PASS: TestOperatorFinishWalkthroughInChrome (3.74s) load=[6.48 5.89 6.00]`
- **Earlier readings on the stages before their last test-only edit** (the HTTP review pre-read and the first-entry page dump; superseded, kept in `$S/superseded/`): M2 `outside.M2.chrome.6CYmPZ` start base 2/3, stage 3/3, finish 3/3, 1777 PASS (base reading 3 failed at the known `operator_browser_chrome_test.go:224` first bar entry at load 8.7); M1 `outside.M1.chrome.VkWSnO` start base 3/3, stage 3/3, finish **2/3** (reading 1, the first run of a freshly built M1 binary, at load 6.2: the finish review did not show within the 30 s bound at the walkthrough's first bar entry, the same pre-card step as the start walkthrough's `:224`), 1777 PASS.
- **Verdict.** Final stages: start walkthrough base 3/3 + 3/3, stage 3/3 + 2/3 (the one stage failure is the start test's own `:224` first entry, unchanged code, load 7.8); finish walkthrough **6/6** plus both 1777 readings. Over every reading on both stages the finish walkthrough passed **11 of 12** (including the superseded set); its one failure is its first bar entry, before any card exists. After the HTTP pre-read was added, the daemon answers the review in 2 ms on a fresh binary (`the review over HTTP: "review" in 2ms`, `$S/chrome-m1-warm-*.raw`), so the slow step is the browser's first `verb.json` ask, not the daemon; the walkthrough now dumps the page's message, panel and `verb.json` resource timings if it recurs (`the finish review never showed in the browser`). Like the start walkthrough's `:224`, this is load evidence, not an S10e regression: no production file changed. Added seconds: none on the start walkthrough (stage minus base by minima: 6.29 vs 6.27 s); the finish walkthrough is new (3.72–5.69 s per reading).
- **PENDING — controller may repeat on a quiet rig:** `OUTSIDE_SKIP_GUARDS=1 CHROME_READINGS=5 /bin/bash $S/outside.sh $S/st-M2 M2 chrome`.
- **CI.** Every Chrome test, the new one included, is skipped in CI (`WORLD_CHROME` and `WORLD_REQUIRE_PASSKEY_BROWSER` unset in `.github/workflows/ci.yml`; `passkey_page_driver_test.go:63-73`). The Chrome legs here are rig evidence only.
- **No new test depends on wall time.** The walkthrough's clock is the rig's injected `f.now` (also the daemon's `ApprovalClock`): the card's last second is `ExpiresAt-1`, its expiry exactly `ExpiresAt`, the confirmation at `CreatedAt+10`, the read-back at `CreatedAt+20`. Its only real-time waits are the driver's bounded `waitFor` steps (10 s, 30 s for the first review and the confirmation card's close) and C-01's 1.5 s same-document window, read on the page's own `Date.now()`; no `time.Sleep`, no `time.After`.

### 1.4 Production callers

`callers.sh` (§6) re-measured every row of the S10d plan's §1.4 table on this base export and on each stage, printed `CALLER_CENSUS_CONTROL injected=1` (one injected `PutVerbRequest` line in a scratch tree moves the count by exactly one), the hook control (`+var testSeam = func() {}` counts 1), and the new production-files control (one changed non-test Go file in a scratch pair counts 1). Every row's base count equals the S10d plan's M2 column (the script asserts it), and both stages equal the base.

| Census row (non-test Go call sites; `func` and comment lines excluded) | Pattern | S10d plan M2 | Base `43fe9dfb` | M1 | M2 |
|---|---|---:|---:|---:|---:|
| `request` | `\.RequestOperatorAction\(` | 1 | 1 | 1 | 1 |
| `judge` | `\.JudgeOperatorAction\(` | 1 | 1 | 1 | 1 |
| `store-confirm` | `db\.ConfirmOperatorAction\(\|\.ConfirmOperatorAction\(ctx` | 1 | 1 | 1 | 1 |
| `claim` | `\.ClaimOperatorAction\(` | 2 | 2 | 2 | 2 |
| `private-entry` | `runEpisodeFinishWithPrep\(` | 1 | 1 | 1 | 1 |
| `local-commit` | `(\.git\|in\.git)\.commit\(` | 1 | 1 | 1 | 1 |
| `attended-commit` | `worktree\.CommitWithCommitter\(` | 1 | 1 | 1 | 1 |
| `worktree-push` | `worktree\.Push\(` | 1 | 1 | 1 | 1 |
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
| `card-read` | `\.OperatorFinishCard\(` | 4 | 4 | 4 | 4 |
| `card-select` | `\.NextOperatorFinishCard\(` | 1 | 1 | 1 | 1 |
| `finish-select` | `\.NextOperatorFinish\(` | 1 | 1 | 1 | 1 |
| `label-probe-site` | `"label", "list"` | 2 | 2 | 2 | 2 |
| `auth-prepare` | `\.prepare\(ctx\)` | 2 | 2 | 2 | 2 |
| `reusable-approval` | `finishReusableApproval\(` | 1 | 1 | 1 | 1 |
| `poll-verb` | `pollVerbRequest\(` | 2 | 2 | 2 | 2 |
| `recheck-verb` | `authority\.RecheckVerb\(` | 1 | 1 | 1 | 1 |
| `decision-read-back` | `readBackFinishDecision\(` | 2 | 2 | 2 | 2 |
| `live-runner` | `liveRunner\(` | 4 | 4 | 4 | 4 |
| `push-reservation` | `\.ReserveOperatorFinishPush\(` | 1 | 1 | 1 | 1 |
| `read-back-turn` | `readBackFinishCard\(` | 1 | 1 | 1 | 1 |
| `pre-dispatch-fence` | `finishPreDispatchFence\(` | 1 | 1 | 1 | 1 |
| `cancel-unstarted` | `\.CancelUnstartedOperatorAction\(` | 1 | 1 | 1 | 1 |
| `verb-request-read` | `\.VerbRequest\(ctx` | 5 | 5 | 5 | 5 |
| `card-expiry` | `\.ExpireOperatorFinishCard\(` | 1 | 1 | 1 | 1 |
| `expiry-turn` | `expireFinishCard\(` | 1 | 1 | 1 | 1 |
| `confirm-href-writer` | `\.ConfirmHref = ` | 1 | 1 | 1 | 1 |
| `confirm-href-template` | `\.Status\.ConfirmHref` | 1 | 1 | 1 | 1 |
| `production-test-hooks` | hook fields | — | — | 0 | 0 |
| `production-files-changed` | non-test Go, embedded `.js`/`.html`/`.css` under `cmd host` | — | — | 0 | 0 |
| subprocess and context-root sites (`exec.Command*`, `.RunIsolated`, `context.Background/TODO/WithoutCancel`) | — | 90 | 90 | 90 (identical list) | 90 (identical list) |

- S10e adds no production caller of anything: no `worktree.Push`, dispatch Push, CreateLabel, ViewPR, CreatePR, finish record, detach or revoke (each row 1/1/1 or 2/2/2 as at S10d), no `.ail` change, no new subprocess site, no new context root, no production test hook, no schema change.

### 1.5 Decisions and premises, settled first

**The Chrome walkthrough is M1 and was built and measured first** (directive: not displaceable). It compiled and passed in Chrome on the first full build of the rig (`$S/chrome-try4.raw`, 14.40 s at load ≈ 12); every later step in this plan was done after it was green.

**The rig is moved, not rewritten.** `newFinishRoute(t)` (`cmd/ailang-worldd/operator_finish_route_test.go`) is the route test's setup, base lines 35–208, moved into a helper: in M1 the helper's body is **byte-identical** to those 174 base lines (`diff <(sed -n 35,208p base) <(helper body)` is empty, `$S/st-M1`). The helper returns `*finishRoute`, whose pointer fields are the fake daemon's own variables (`checks`, `outcomes`, `activeID`, `statusHref`, `reportDown`, `reportMalformed`, `reportFetched`, `objects`, `objectReads`), so the closures are unchanged; the test head takes local aliases and the eight lines that wrote or read those variables dereference them (`*checks+*outcomes`, `*reportDown = true`, the `finishRechecks` literal). No assertion is removed or weakened (§5.4). **Same rows, base vs stage:** `go test -v -run '^TestOperatorFinishRouteWorker$'` lists the same **127** `=== RUN` names in the same order on base and `st-M1` (`diff` empty, `$S/subtests-*.txt`), all 127 PASS on both; `st-M2` lists 128 (the 127 plus `readback/objects-use-site`, inserted after `readback/objects-narrow`).

**M2 adds the J56 capture to the moved rig, and only that.** The fake daemon's default arm still fails the test on any unexpected operation; a row may set `capture` to have it record `METHOD path` in `refused` instead (still 400). Only `readback/objects-use-site` sets it, and restores it with `defer`.

**The Chrome rig needs no production hook.** The daemon's surface origins already admit the listener's own `http://localhost:<port>` (`surfaceOrigins`, `host/daemon/surface_approve_guard.go:21-28`) beside the route rig's configured `http://localhost:7644`, and the virtual passkey is enrolled for the listener's origin (`virtualPasskey`, `cmd/ailang-worldd/approve_page_driver_test.go:77`). The runner turns are the route test's own (`f.tick` for the claim, checks and commit; `consumeFinish` for the card and the read-back), with the rig's deterministic `terminal.random` draws; the clock is the rig's injected `f.now` (the daemon's `ApprovalClock` is the same closure, `operator_launch_test.go:53`). No sleep, no wall time.

**Two passkey gestures, one key.** Both gestures are the virtual authenticator's `webauthn:fixture-sol`: the S10c read-back requires the card's approver to be the action's (`v3.ApprovedBy == awaiting.ApprovedBy`), which the walkthrough asserts by reaching the verified line. The route test's SSH key (`finish-operator-fixture`) is not used by the Chrome test.

**The action card's status line is capitalised.** The daemon renders `Local commit … retained; …` on the action card (`host/daemon/surface_operator_read.go:155-163`); `finish-status` prints `local commit …` (QUICKSTART's existing fixtures). The browser walkthrough's fixture prints the card's form, and the test compares it with the daemon's `reason` and with the card's text after **Refresh status**.

**C-01's finish-panel form, re-verified at this base.** `go()` removes the panel only when it has a task field (`app.js:3502`, `if ($('operator-task')) $('verb').remove();`), so a finish review panel survives a newer Enter that only says. Its **Request approval** is then guarded only by `live = () => current() && el.isConnected` (`app.js:3557`) inside `operatorRequestControl`'s `submit` (`if (busy || !io.current()) return {};`, `app.js:1469`). The newer line is `c01-nowhere`: the verb route answers it as an address the bar cannot resolve, `say` writes `#hmsg`, and the stale panel stays on the page (asserted before the tap). The pure C-01 (`review: p => fx.act.review(p, current)`, `app.js:1562`) is KILLED on the stage by `TestOperatorStartWalkthroughInChrome` (as at S10d) and by the new walkthrough (§5.6).

**M3, the successor finish after an expired card, needs a production change: cut to S11 (measured).** The S10d expired line promises "review the finish again for a fresh confirmation". At this base the finish catalogue never offers a review for a worktree whose change is already committed: `operatorFinishInputs.frozen` refuses with `errOperatorFinishReview` when the worktree has no uncommitted path (`cmd/ailang-worldd/operator_finish_manifest.go:33`, `if !i.baseMatches(ctx) || len(tree.Paths) == 0`), and `finishCatalogue` drops the episode on that error (`cmd/ailang-worldd/operator_finish_runner.go:170-174`). Measured on a scratch-only probe of the route rig right after the local hand-off (`$S/rt-m3probe`, never shipped; `$S/m3probe.raw`): the runner's catalogue reads `"@finish":{}` and `frozen` returns `finish inputs changed; request fresh review`. So after the expiry releases the episode, the bar has no finish review to show. A successor needs the review to admit a committed-but-unpushed HEAD (its snapshot head = the retained commit, the commit step reused, a fresh linked card) — a production change to the finish inputs and the local-commit step, which S10e's test+docs scope forbids. S11 owns it; until then the expired line's promise is not met for this case (design premise found false, §8).

**Premises found false or corrected.**
- **The expired line's remedy** (S10d M1; design §3.3 "Fresh approval required", §4.3): not reachable on the committed worktree at this base (above). QUICKSTART repeats the promise ("so a fresh `episode finish` review can be requested", `docs/QUICKSTART.md:2245-2246` at this base); S10e leaves that S10d sentence as is and S11 must make it true (§8), rather than S10e rewording a line whose product fix is S11's.
- **"`TestOperatorFinishRouteWorker` subtests"**: the route test's refusal and hand-off phases are not subtests; only its probe rows are (`t.Run` inside `finishRechecks`). "Same subtest list" is therefore measured as the `=== RUN` list (127 names), plus the top-level PASS.
- **Directive item "the second gesture's POST target"**: the second gesture's POST is made by the confirmation page (`host/surfacepage/confirm/confirm.js:306`, `/surface/confirm/<id>`), not by `card.js`; the first gesture's is `card.js:89` (`path + '/confirm'`). Both are mutated (§5.6).
- **CI.** The new test, like every Chrome test, is skipped in CI: `startPasskeyBrowser` (`cmd/ailang-worldd/passkey_page_driver_test.go:63-73`) skips with `SKIP COUNTED` unless `WORLD_CHROME` is set and fails only under `WORLD_REQUIRE_PASSKEY_BROWSER=1`; `.github/workflows/ci.yml` sets neither (no match for `WORLD_CHROME|PASSKEY_BROWSER|chrome`). The skip happens before the rig is built, so under `-race` in CI it costs ≈ 0 s. The Chrome legs in this plan are rig evidence only.
- `gofmt -l host cmd` lists `host/daemon/surface_conversation.go` on the **base** export too: pre-existing, not touched; the gofmt gate covers the touched files only.
## 2. Milestones and gates

| Gate | Measurement and stop condition |
|---|---|
| 1. Scope and boundaries | `changed-M1` (3 files) and `changed-M2` (5 files) must equal the snapshot STATUS exactly. No production file may change (`callers.sh` `production-files-changed 0`, control 1), every census row equal base vs stage, the subprocess and context-root inventory identical. The walkthrough asserts the bare remote's HEAD and the fake `gh`/`git` remote-write trace unchanged after the read-back, and no push reservation before it. |
| 2. Refusals with unchanged state | C-01's stale tap: no POST (page counter 0), no action row (`counts` 0), no navigation, no stored draft. The Chrome expiry row: at `ExpiresAt` the link is gone and the expired line shows while finish actions, V3 rows, reservations and the counter are unchanged (`counts`), and the card returns when the clock does. J56: the unnamed object read is refused (400), recorded once per request, and `objectReads` is unchanged. Every S10c/S10d refusal row of the route test still runs (127 names). |
| 3. Operating envelope | Whole `host/verifygate` and the broker subprocess-site test on every gate leg (`outside.sh` `guards`), the 1777-parent runs (route test and one Chrome finish reading), the paired race budgets (cmd ≤ 15 s, daemon ≤ 12 s, minimum of three paired readings) and ≥ 3 paired Chrome readings per stage with `uptime`. |
| 4. Product verification and hand-off | gofmt (touched files), build, native and Linux vet, test compile, pinned `verify_ail.sh`, the census, scope, semantic-law inventory overlap, `scripts/semantic_share.sh` on the committed-style stage, TEXT fail-set compares. The §7 replay must print `FINAL_APPLY_RC 0`. |
| 5. Mutation disposition | Every new assertion has a named production mutant (or, for J56, a test-of-test mutant) anchored to the code the walkthrough executes, run against the row that names it. A Chrome mutant is KILLED only in a pair whose unmutated control passed (rule 5) and only with its own assertion text; an edit that did not apply or does not compile is `INSTRUMENT-FAILURE`. Must-live controls must survive. JS mutants are killed only by Chrome or node executing the served bytes. |

The controller may commit M1 alone if any M2 gate fails (`PLAN_LAST_MILESTONE=M1`). M1 has no dependency on M2; M2's C-01 block, QUICKSTART text and J56 capture apply on top of M1.

## 3. Operator output

- **No product behaviour changes in S10e.** What changes is what is proven and printed: the browser path of both key gestures, run in Chrome.
- **QUICKSTART** §"Prepare a local finish in the World app": M1 marks the bar line `episode finish ep --preset p` with `<!-- operator-finish-browser-fixture -->`, which `TestOperatorFinishWalkthroughInChrome` reads and enters exactly as printed. M2 adds the browser walkthrough: **Request approval** → **Confirm with passkey** (the first key gesture) → **Refresh status** shows the issued line and the **Confirm the pull request with your key** link → the link opens the confirmation card → **Approve with your passkey** (the second key gesture) → **Approval recorded** → after the runner's next turn, **Refresh status** prints `Local commit COMMIT-SHA retained; PR confirmation REQUEST-ID verified; the push is admitted, and the runner does not push yet` (fixture `<!-- operator-finish-browser-verified-fixture -->`) and the link is gone; at or after the card's expiry the link is gone and the expired line shows.
- **Rule 3k.** `TestOperatorFinishWalkthroughInChrome` reads both fixtures, enters the line, checks every bold control name in the paragraph against the element the test taps (`textContent` equality), and compares the verified line (only `COMMIT-SHA` and `REQUEST-ID` substituted) with both the card's text after **Refresh status** and the daemon's `reason`.

## 4. Acceptance, timing and fail sets

All commands run outside a sandbox with the pinned tools from `env.sh` (AILANG v0.64.1 for `AILANG_BIN` and `WORLD_PKG_AILANG_BIN`, the v0.54.15 tool binary, node, `WORLD_REQUIRE_SSH_KEYGEN=1`). Every Go test run gets its own isolated `AILANG_STATE_DIR`/`AILANG_CACHE_DIR`. Each wrapper prints `LEG` lines, a firing parser control and `GATE_RESULT`, then `ALL_DONE` last. Return code 1 is an issue, 2 an instrument failure, 77 pending evidence. Every command is bounded by `bounded.py` (no GNU `timeout` on this rig).

````bash outside-commands
STATE="$HOME/.ailang/state/world-iter456"
S="$STATE/plan-scratch"
for M in M1 M2; do
  /bin/bash "$S/gates.sh" "$S/st-$M" "$M" local
  OUTSIDE_SKIP_NAMED=1 /bin/bash "$S/outside.sh" "$S/st-$M" "$M" focused
  OUTSIDE_SKIP_GUARDS=1 CHROME_READINGS=3 /bin/bash "$S/outside.sh" "$S/st-$M" "$M" chrome
done
# The named ledgers (Chrome ids are paired with their unmutated control), each with a fresh log directory:
/bin/bash "$S/named-mutants.sh" "$S/st-M2" "$S/named-repeat-M2-$(date +%s)" M2
/bin/bash "$S/named-mutants.sh" "$S/st-M1" "$S/named-repeat-M1-$(date +%s)" M1
/bin/bash "$S/commit-guards.sh" "$S/st-M2" "$S/commit-guards-repeat-$(date +%s)"
# PENDING for the controller (whole packages, 30+ min each on this rig):
/bin/bash "$S/outside.sh" "$S/st-M2" M2 whole
````

Measured receipts (raw logs beside each `legs.txt`; `$S` = `$HOME/.ailang/state/world-iter456/plan-scratch`):

- `gates.sh st-M1 M1 local`, `gates.M1.5Y9Bke`:

````text
LEG scope OK 3 files
LEG gofmt OK 0s
LEG build OK 1s
LEG vet OK 1s
LEG linux-vet OK 1s
LEG test-compile OK 2s
LEG verify-ail OK 19s
LEG semantic-inventory-overlap OK 0s
LEG caller-census OK 3s
LEG accept-fast OK 20s
GATE_RESULT issue=0
ALL_DONE
````

- `gates.sh st-M2 M2 local`, `gates.M2.lIe8Rn`:

````text
LEG scope OK 5 files
LEG gofmt OK 0s
LEG build OK 0s
LEG vet OK 1s
LEG linux-vet OK 1s
LEG test-compile OK 1s
LEG verify-ail OK 20s
LEG semantic-inventory-overlap OK 0s
LEG caller-census OK 4s
LEG accept-fast OK 20s
GATE_RESULT issue=0
ALL_DONE
````

- `outside.sh st-M1 M1 focused` (`OUTSIDE_SKIP_NAMED=1`; the ledger ran separately), `outside.M1.focused.RuUcrf`:

````text
LEG accept rc=0 ACCEPT_OK M1 outside
LEG accept-race rc=0 ACCEPT_OK M1 outside-race
LEG accept-1777 rc=0 ACCEPT_OK M1 outside-1777
LEG named SKIPPED (OUTSIDE_SKIP_NAMED=1; ledger run separately)
LEG verifygate-plain recorded rc=0 fails=0 120s load=[5.00 5.55 6.00]
LEG broker-subprocess recorded rc=0 fails=0 7s load=[6.42 6.07 6.16]
LEG compare-verifygate-plain OK (stage 0 base 0)
GATE_RESULT issue=0 pending=0
````

- `outside.sh st-M2 M2 focused` (`OUTSIDE_SKIP_NAMED=1`), `outside.M2.focused.E8Exnn`:

````text
LEG accept rc=0 ACCEPT_OK M2 outside
LEG accept-race rc=0 ACCEPT_OK M2 outside-race
LEG accept-1777 rc=0 ACCEPT_OK M2 outside-1777
LEG named SKIPPED (OUTSIDE_SKIP_NAMED=1; ledger run separately)
LEG verifygate-plain recorded rc=0 fails=0 126s load=[3.67 5.32 6.33]
LEG broker-subprocess recorded rc=0 fails=0 10s load=[7.80 6.11 6.49]
LEG compare-verifygate-plain OK (stage 0 base 0)
GATE_RESULT issue=0 pending=0
````

- The focused legs above ran on the stages before their last edit, which touched only `operator_finish_chrome_test.go` (the HTTP review pre-read and the first-entry page dump); that test is a counted skip in every focused leg (`env.sh` unsets `WORLD_CHROME`), so the legs stand. `gates.sh` (with `accept.sh fast`, the census and the scope) ran again on the final stages (receipts above), and the §7 rehearsal runs `accept.sh fast` on the patches themselves.
- QUICKSTART and load-sensitive readers outside the focused selectors, once each, stage then base (`$S/qs-extra-st-M2.raw`, `$S/qs-extra-base-tree.raw`, load 4.6–5.8): `TestOperatorFilesReconcile|TestOperatorWorktreeWindow` `ok … cmd/ailang-worldd 21.278s` (base 20.390 s); daemon `TestOperatorAdmissionHTTP` `ok 0.885s` (base 0.898 s); whole `host/appmanifest` `ok 0.293s` (base 0.375 s).
- `scripts/semantic_share.sh --check` and `scripts/test_semantic_share.sh` on a copy of `st-M2` (`$S/semantic-tree`), run read-only against the sprint worktree's git index (`GIT_DIR` = its absolute git dir, `GIT_WORK_TREE` = the copy, `GIT_OPTIONAL_LOCKS=0`; the worktree stayed clean): **check rc 0**, and `# semantic_share arms: 10 passed, 0 failed` (`$S/semantic-M2.out`). No changed file is named by `design_docs/semantic-laws.json` (`gates.sh` `semantic-inventory-overlap OK` on both stages). `commit-guards.sh` runs both scripts again on the committed worktree.
- `commit-guards.sh st-M2` rehearsal (`$S/commit-guards-rehearsal-M2`, load 4.6–6.0): whole `host/verifygate` (`ok 121.256s`) + `host/broker` (`ok 230.077s`) in one `go test -timeout 20m`, TEXT fail set **0** (base: broker 1, `TestRunBoundedHeadTailTimeoutKeepsPartialOutput`; nothing new), the subprocess-site test rc 0, `SEMANTIC_SHARE_NOT_A_WORKTREE` on the export, `COMMIT_GUARDS_OK`.
- **`/bin/bash` 3.2.57 rehearsal of every script** (rc): `env.sh` and `selectors.sh` (sourced by every run) 0; `gates.sh` M1 0 (three runs), M2 0 (four runs); `accept.sh` fast (inside gates and §7), outside, outside-race and outside-1777 on M1 and M2 0; `outside.sh` focused M1 0, M2 0, chrome M1 0, M2 0 (twice each); `snapshot.sh` 0 (inside gates and §7); `callers.sh` M1 0, M2 0; `numstat.sh` 0; `commit-guards.sh` 0; `named-mutants.sh` final M2 0, final M1 0 (earlier runs on superseded stages: `named-M2-run1` rc 2, `named-M2-run2` rc 1, `superseded/final-M2-pre-warmup` rc 0, `superseded/final-M1` stopped by this planner when the stage changed; §5.6); the §7 `bash apply` block 0 (`FINAL_APPLY_RC 0`).
- **PENDING — controller to measure** (whole packages, 30+ min each on this rig): `/bin/bash $S/outside.sh $S/st-M2 M2 whole` — cmd plain and skip-11 race (with its own base-tree race leg), daemon plain and race, store, verifygate, broker, surfacepage, TEXT fail sets against `$STATE/base`, and the 900 s race bound.

## 5. Branch traces and mutation gates

S10e is test + docs only, so every mutant below is a **production** mutant the new walkthrough must kill (rule 3n: anchored to the production code the walkthrough executes, run against the row that names it), plus the two test-of-test mutants J56 and J49 that judge-455 measured as survivors. Every id is in `named-mutant-ids.txt` and `mutants.json` (§6) and is run by `named-mutants.sh` on the whole named test function. A Chrome id is **paired** (rule 5): `mutate.py` runs the unmutated control first, then the mutant, each with its `uptime`; it is KILLED only when that control passed and the mutant failed with its own assertion text (`expect`).

### 5.1 M1 — the Chrome second gesture and the expiry row

| Walkthrough step (production code it executes) | Assertion (`operator_finish_chrome_test.go`) | Mutant(s) |
|---|---|---|
| The requested action card has no confirm link (`card.js:70`) | `no confirm link on the requested action card` | `s10e-js-link-shown` (`hidden = false`) |
| The first gesture's POST (`card.js:89`, `path + '/confirm'`) | `Confirmed by webauthn:fixture-sol`, one WebAuthn get with the action's challenge, `sign_count` 2 | `s10e-js-first-post` |
| The issued card's link, rendered by the daemon (`surface_operator_read.go:145`) and re-rendered on **Refresh status** (`card.js:70-72`) | `the action card after Refresh status` (issued line, link shown with the exact `/surface/confirm/vr-<16 hex>` href) | `s10e-daemon-link-set`, `s10e-js-link-hidden` (`hidden = true`) |
| The status line on the card (`card.js:65`) | the issued, expired and verified lines in `#operator-progress` | `s10e-js-reason` |
| **Chrome expiry row**: at `ExpiresAt` the daemon withholds the link (`surface_operator_read.go:142`, `now < card.ExpiresAt`) and `card.js` removes the href (`:72`); back when the clock returns (`:71`) | last second shown, `ExpiresAt` gone with the expired line and `status().ConfirmHref == ""`, restored after | `s10e-daemon-link-fresh` (`<=`), `s10e-js-remove`, `s10e-js-href` |
| The second gesture's POST on the confirmation card (`confirm.js:306`) | the card reaches `closed`, `Approval recorded`, the V3 row approved by `webauthn:fixture-sol`, one get with the V3 challenge, `sign_count` 3 | `s10e-confirm-post` |
| The read-back's verified line (`surface_operator_read.go:160`) | the QUICKSTART verified line on the card after **Refresh status**, link gone, `status().Reason` equal | `s10e-daemon-verified-line` |
| Must-live: the card's 5 s poll period (`card.js:78`) | — (the walkthrough taps **Refresh status**; it never waits on the poll) | `s10e-live-poll` (`5001`) |

### 5.2 M2 — C-01, QUICKSTART, J56, J49

| Branch | Killing row | Mutant(s) |
|---|---|---|
| A stale finish panel's **Request approval** keeps only its own Enter's liveness (`app.js:3557`) | `C-01: a stale finish panel acted after a newer Enter` (no POST, path `/surface`, no draft) | `s10e-c01-live` (`const live = () => el.isConnected;`) |
| The bar's review keeps the Enter's `current` (`app.js:1562`, the pure C-01) | `TestOperatorStartWalkthroughInChrome` (`C-01: a review kept its liveness after a newer Enter`) and the new walkthrough's C-01 row | `s10e-c01-pure-start`, `s10e-c01-pure-finish` |
| The fake daemon proxies a world object only through `proxied` at its use site (`operator_finish_route_test.go:134`) | `TestOperatorFinishRouteWorker/readback/objects-use-site` | `s10e-j56-use-site` (the S10c GET-prefix proxy) |
| `card.js`'s confirm-link allowlist is anchored to one leading `/` (`card.js:7`) | `TestOperatorCardLinkAllowlist` (node on the served bytes; `'/'+v` refused) | `s10e-j49-protocol-relative` (`^\/{0,2}surface`) |
| QUICKSTART's walkthrough | the Chrome test reads both fixtures and every control name (§3); a renamed control or a changed line fails `QUICKSTART's browser finish does not name …` or the verified-line comparison | — (docs; the `s10e-daemon-verified-line` and `s10e-js-reason` kills cover the printed line's source) |

### 5.3 Equivalence and must-live

| Id | Verdict | Why |
|---|---|---|
| `s10e-live-poll` | must-live | the walkthrough reads every status after an explicit **Refresh status** tap and never depends on the 5 s poll; a poll period change must not fail it (it would mean the test waits on the poll) |

No EQUIVALENT-PROVEN pair is needed: no single mutant survived alone.

### 5.4 Existing tests and helpers edited

| Test / helper | Change | Strength |
|---|---|---|
| `TestOperatorFinishRouteWorker` (`operator_finish_route_test.go`) | M1: its setup (base lines 35–208) moved byte-identically into `newFinishRoute`; the head takes aliases; eight reads/writes of the fake daemon's variables dereference the helper's pointers. M2: the default arm may record (not fail) while a row sets `capture` | unchanged: the same 127 `=== RUN` names in the same order and all PASS on base and `st-M1` (§1.3); every assertion kept; the default arm still fails the test whenever `capture` is false |
| `finishRechecks` (same file) | M2: `capture *bool`, `refused *[]string` | added |
| `readBack` (`operator_finish_readback_test.go`) | M2: `readback/objects-use-site` after `readback/objects-narrow` | added (J56) |
| `TestOperatorCardLinkAllowlist` (`host/surfacepage/operator_test.go`) | M2: `'/'+v` added to the confirm link's refusals | stronger (J49) |
| `docs/QUICKSTART.md` | M1: one marker line; M2: the browser walkthrough paragraph and its fixture | every existing fixture unchanged (the S10b/S10c/S10d fixtures and their tests run on both stages) |
| none deleted | — | — |

### 5.5 Stem selectors and asset inventories

`selectors.sh` (§6) holds every list. For each touched file, the tests in its package whose file stem matches, plus every test that reads `docs/QUICKSTART.md`, the operator card's assets or its status:

| Touched file | Stem-matched and asset tests |
|---|---|
| `cmd/ailang-worldd/operator_finish_chrome_test.go` (new) | `TestOperatorFinishWalkthroughInChrome` (`CMD_FINISH_CHROME`: counted skip in `accept.sh`; Chrome in `outside.sh chrome` and the ledger); its harness neighbours `TestOperatorStartWalkthroughInChrome` (`CMD_CHROME`) and `TestOperatorFakePresetEligibility` (`CMD_CHROME_STEM`) |
| `cmd/ailang-worldd/operator_finish_route_test.go`, `operator_finish_readback_test.go` | `TestOperatorFinishRouteWorker` (`CMD_ROUTE`; the readback file is its helper); kept from S10d: `CMD_ADDED` (`TestOperatorFinishVerbArgv`, `TestOperatorFinishBodyChecks`, `TestOperatorFinishReadiness`), `TestOperatorFinishAuth` and `CMD_STEM` (23 operator-finish and runner-service neighbours) |
| `host/surfacepage/operator_test.go` | `TestOperatorCardStatusDisconnected`, `TestOperatorCardLinkAllowlist` (`SURFACE_STEM`); whole `host/surfacepage` (`app_test.go` reads QUICKSTART and `app.js`); daemon `TestOperatorCardAssets` (served-bytes equality with the embedded `card.js`) |
| `docs/QUICKSTART.md` | cmd `CMD_QUICKSTART` (15 tests) and daemon `DAEMON_QUICKSTART` (7 tests) in `accept.sh outside`; whole `host/surfacepage`; `host/broker` (`exec_quickstart_test.go`) and `host/appmanifest` whole in the commit guards; every route-test row that reads a QUICKSTART fixture (`card/*`, `readback/*`, `link/*`); both Chrome walkthroughs (`outside.sh chrome`). The row-271 reds stay skipped; the load-sensitive `TestOperatorFilesReconcile` and `TestOperatorWorktreeWindow` are run once (§4) |

No golden or pinned asset hash covers `card.js`, `app.js`, `confirm.js` or the card page (re-verified: S10d §1.5); S10e changes none of them.

### 5.6 Named mutation ledger

Ledgers: `$S/final-M2/ledger` (every M1 and M2 id on `st-M2`; `final-M2.out`) and `$S/final-M1/ledger` (the M1 ids on `st-M1`, the M2 ids `SKIPPED (other milestone)`; `final-M1.out`). Both print `MUTANT_PARSER_CONTROL KILLED SURVIVED WRONG-ROW WRONG-REASON` first (the classifier's firing control), then `UNEXPECTED <n>`, `MUTANT_TREE_RESTORED` and `ALL_DONE`; every id has its log (`<id>.log`, its first line the `PAIRS` record of each control and mutant run with `uptime`) beside the ledger.

**16 ids, final verdicts (M2 column; the M1 ids on `st-M1` agree):** KILLED 15, SURVIVED(must-live) 1 (`s10e-live-poll`), EQUIVALENT-PROVEN 0, SURVIVED 0, **INSTRUMENT-FAILURE 0**; `UNEXPECTED 0`, `MUTANT_TREE_RESTORED`, `ALL_DONE` in both ledgers (`final-M2.out` rc 0, `final-M1.out` rc 0; M1: 10 KILLED, 1 must-live, 5 M2 ids SKIPPED). Every Chrome id was paired (rule 5): across both final ledgers the unmutated control passed **28 of 29** runs (the one failure, at load 3.1, was `s10e-js-reason`'s first control on `st-M1`; its pair was re-run and its mutant KILLED against a passing control). Three mutant runs failed first at another assertion (`WRONG-ROW`: `s10e-js-link-shown` and `s10e-c01-pure-finish` on `st-M2`, `s10e-js-remove` on `st-M1`), each on a freshly built mutant binary; each pair was re-run once and the mutant then failed at its own assertion against a passing control. No pair was decided on a failed control. The JS mutants are killed only by Chrome executing the served `card.js`/`confirm.js`/`app.js` (the walkthroughs) or node on the served bytes (`TestOperatorCardLinkAllowlist`); J56 is killed by its named subtest's own failure (`--- FAIL: TestOperatorFinishRouteWorker/readback/objects-use-site`).

Superseded ledgers, kept as evidence of how the rows were strengthened (`$S/named-M2-run1`, `$S/named-M2-run2`, `$S/superseded/`): run1 found `s10e-js-expiry-keeps-link` (`hidden = false`) failing at the requested card's wait rather than at an expiry assertion — now the named row `no confirm link on the requested action card` and the id `s10e-js-link-shown`; run1 and run2 found C-01's mutants navigating away before the page-side read (now reported as `navigated to …` on the same document, never waited out) and a stale-panel race in the second review (the second review now waits for a panel that is not the marked stale one); the pre-warm-up final ledger was complete (`UNEXPECTED 0`) but ran before the last test-only edit, so it was re-run. The S10d ledger (70 ids) is not re-run: S10e changes no production line, and every S10c/S10d row of `TestOperatorFinishRouteWorker` runs and passes on both stages (127 names). **PENDING — controller may re-run:** `/bin/bash $HOME/.ailang/state/world-iter455/plan-scratch/named-mutants.sh $S/st-M2 $S/s10d-ids-on-M2 M2` (iteration 455's tools; an anchor that moved reports `INSTRUMENT-FAILURE`, never a verdict).

| Exact id | Source anchor (stage) | Named test · required subtest / assertion | Kind | M1 stage | M2 stage |
|---|---|---|---|---|---|
| `s10e-js-link-hidden` | `host/surfacepage/operator/card.js:70` | `TestOperatorFinishWalkthroughInChrome` · `the action card after Refresh status` | kill (paired Chrome) | KILLED | KILLED |
| `s10e-js-link-shown` | `host/surfacepage/operator/card.js:70` | `TestOperatorFinishWalkthroughInChrome` · `no confirm link on the requested action card` | kill (paired Chrome) | KILLED | KILLED |
| `s10e-js-href` | `host/surfacepage/operator/card.js:71` | `TestOperatorFinishWalkthroughInChrome` · `the action card after Refresh status` | kill (paired Chrome) | KILLED | KILLED |
| `s10e-js-remove` | `host/surfacepage/operator/card.js:72` | `TestOperatorFinishWalkthroughInChrome` · `the action card after Refresh status` | kill (paired Chrome) | KILLED | KILLED |
| `s10e-js-reason` | `host/surfacepage/operator/card.js:65` | `TestOperatorFinishWalkthroughInChrome` · `the action card after Refresh status` | kill (paired Chrome) | KILLED | KILLED |
| `s10e-js-first-post` | `host/surfacepage/operator/card.js:89` | `TestOperatorFinishWalkthroughInChrome` · `Confirmed by webauthn:fixture-sol` | kill (paired Chrome) | KILLED | KILLED |
| `s10e-confirm-post` | `host/surfacepage/confirm/confirm.js:306` | `TestOperatorFinishWalkthroughInChrome` · `state === 'closed'` | kill (paired Chrome) | KILLED | KILLED |
| `s10e-daemon-link-set` | `host/daemon/surface_operator_read.go:145` | `TestOperatorFinishWalkthroughInChrome` · `the action card after Refresh status` | kill (paired Chrome) | KILLED | KILLED |
| `s10e-daemon-link-fresh` | `host/daemon/surface_operator_read.go:142` | `TestOperatorFinishWalkthroughInChrome` · `the action card after Refresh status` | kill (paired Chrome) | KILLED | KILLED |
| `s10e-daemon-verified-line` | `host/daemon/surface_operator_read.go:160` | `TestOperatorFinishWalkthroughInChrome` · `the action card after Refresh status` | kill (paired Chrome) | KILLED | KILLED |
| `s10e-live-poll` | `host/surfacepage/operator/card.js:78` | `TestOperatorFinishWalkthroughInChrome` · — | live (paired Chrome) | SURVIVED(must-live) | SURVIVED(must-live) |
| `s10e-c01-live` | `host/surfacepage/app/app.js:3557` | `TestOperatorFinishWalkthroughInChrome` · `C-01: a stale finish panel acted after a newer Enter` | kill (paired Chrome) | SKIPPED | KILLED |
| `s10e-c01-pure-start` | `host/surfacepage/app/app.js:1562` | `TestOperatorStartWalkthroughInChrome` · `C-01: a review kept its liveness after a newer Enter` | kill (paired Chrome) | SKIPPED | KILLED |
| `s10e-c01-pure-finish` | `host/surfacepage/app/app.js:1562` | `TestOperatorFinishWalkthroughInChrome` · `C-01: a stale finish panel acted after a newer Enter` | kill (paired Chrome) | SKIPPED | KILLED |
| `s10e-j56-use-site` | `cmd/ailang-worldd/operator_finish_route_test.go:134` | `TestOperatorFinishRouteWorker` · `readback/objects-use-site` | kill | SKIPPED | KILLED |
| `s10e-j49-protocol-relative` | `host/surfacepage/operator/card.js:7` | `TestOperatorCardLinkAllowlist` · — | kill | SKIPPED | KILLED |

## 6. Files, guards and gate scripts

| File | M1 | M2 |
|---|---|---|
| `cmd/ailang-worldd/operator_finish_chrome_test.go` (new) | `TestOperatorFinishWalkthroughInChrome`: both gestures, the runner turns, the Chrome expiry row, counts, CSP, `__gets`, remote unchanged | the C-01 finish-panel block; the QUICKSTART walkthrough read and its control names |
| `cmd/ailang-worldd/operator_finish_route_test.go` | `newFinishRoute` (the moved setup) and `finishRoute`; the test head's aliases and eight dereferences | the J56 `capture`/`refused` default-arm record; `finishRechecks.capture`, `.refused` |
| `cmd/ailang-worldd/operator_finish_readback_test.go` | — | `readback/objects-use-site` (J56) |
| `host/surfacepage/operator_test.go` | — | `'/'+v` in the confirm-link allowlist's refusals (J49) |
| `docs/QUICKSTART.md` | the `<!-- operator-finish-browser-fixture -->` marker on the bar line | the browser walkthrough of both gestures and `<!-- operator-finish-browser-verified-fixture -->` |

No production file changes in either milestone (§1.4).

Guards on every gate leg: whole `host/verifygate` and the broker subprocess-site test (`outside.sh` `guards`); at commit time `commit-guards.sh` runs `go test -count=1 -timeout 20m ./host/verifygate/ ./host/broker/` (TEXT fail set against `$STATE/base`), the subprocess-site test by name, and `scripts/semantic_share.sh --check` plus `scripts/test_semantic_share.sh` on the committed worktree.

The tools are iteration 455's, re-based (base SHA, iteration, paths, `AILANG_BIN` v0.64.1 and `WORLD_PKG_AILANG_BIN`): `bounded.py`, `failset.py`, `mkpatch.py`, `numstat.sh`, `snapshot.sh` (plan names only), `named-mutants.sh` and `commit-guards.sh` are byte-for-byte copies apart from those; `mutate.py` gains the rule-5 **pair** (each Chrome mutant runs its unmutated control first, each with `uptime`; KILLED only when that control passed; a failed control or a WRONG-ROW mutant retries the pair once; a pair whose control never passed is `INSTRUMENT-FAILURE`); `callers.sh` re-measures the S10d §1.4 rows with this base's counts and adds the production-files row and its control; `accept.sh`, `selectors.sh`, `gates.sh` and `outside.sh` (the `chrome` mode now pairs the start walkthrough base vs stage, runs the finish walkthrough on the stage, and adds one 1777 reading) are re-scoped to S10e.

````bash env.sh
STATE="$HOME/.ailang/state/world-iter456"
S="$STATE/plan-scratch"
B=43fe9dfb5fb07a244ec572f0db911b7669bd3dbd
export STATE
export AILANG_BIN="$HOME/.pinned-ailang/v0.64.1/ailang" WORLD_PKG_AILANG_BIN="$HOME/.pinned-ailang/v0.64.1/ailang" WORLD_REQUIRE_SSH_KEYGEN=1
export WORLD_EXEC_NODE=/opt/homebrew/bin/node WORLD_TOOL_AILANG_BIN="$HOME/.pinned-ailang-tools/v0.54.15/ailang"
export GOPROXY=off GIT_OPTIONAL_LOCKS=0
unset GOFLAGS WORLD_PASSKEY_RECORD_DIR WORLD_CHROME WORLD_REQUIRE_PASSKEY_BROWSER
````

````bash selectors.sh
# Exact selection fragments for iteration 456 (row 243 V4 S10e). Selectors may be combined with |.
CMD_SKIP='^(TestCLIAgainstSeToolsDaemon|TestCLINoGenesisIsNoWorldHead|TestDemoSeedApprovalPacket|TestDemoSeedEndToEnd|TestDemoSeedManifestReferences|TestDemoSeedProofStage|TestDemoSeedReadTestCheck|TestDemoSeedRejectsToolReportRefusals|TestDemoSeedRosterKindMismatchRefuses|TestDemoSeedWhyNamedLinks|TestMarketingStillRoutes)$'
# The route worker drives issuance (S10b), the read-back (S10c), the expiry and confirm-link rows
# (S10d) and, from S10e, runs on newFinishRoute (M1) with the J56 use-site row (M2).
CMD_ROUTE='TestOperatorFinishRouteWorker'
# S10e's Chrome walkthrough (skipped and counted without WORLD_CHROME, as in CI): counted in the race
# budget at its skip time; run for real only by outside.sh chrome and the named Chrome mutants.
CMD_FINISH_CHROME='TestOperatorFinishWalkthroughInChrome'
# S10e touches no production cmd file. Kept from S10d: the operator_finish_card (VerbArgv, BodyChecks) and
# operator_finish_runner (Readiness) stems the walkthrough drives; operator_finish_readback_test.go is a
# helper of TestOperatorFinishRouteWorker; operator_finish_chrome_test.go is CMD_FINISH_CHROME.
CMD_ADDED='TestOperatorFinishVerbArgv|TestOperatorFinishBodyChecks|TestOperatorFinishReadiness'
CMD_STEM='TestOperatorFinishAuth|TestOperatorFinishAuthInstall|TestOperatorFinishToolPins|TestOperatorServiceFence|TestOperatorServiceOwnership|TestRunnerPathRefusalClasses|TestOperatorServiceConfig|TestOperatorServicePair|TestOperatorServiceUpgradePairFence|TestOperatorServiceCancelConfirmation|TestOperatorRunnerKernelLock|TestOperatorServiceWriteScope|TestOperatorServiceEnvironment|TestOperatorStatusDisconnected|TestOperatorFlagParity|TestOperatorParsesLikeTheCLI|TestOperatorFinishPrep|TestOperatorCommitReconcile|TestOperatorCommitFailed|TestOperatorFinishChecks|TestOperatorFinishPrepExpiry|TestOperatorFinishJournalOnce|TestReadBackFinishDecision'
# Every cmd test that reads docs/QUICKSTART.md and needs no real-binary e2e (the row-271 reds and the
# load-sensitive TestOperatorFilesReconcile/TestOperatorWorktreeWindow are run once, see the plan §5.5).
CMD_QUICKSTART='TestProfileInitQuickstartLineMatchesTheCLI|TestQuickstartAttendedStepsBoxMatchesSection9|TestQuickstartRunnerMintRecovery|TestQuickstartSection9FlagsMatchTheCLI|TestQuickstartSection10FlagsMatchTheCLI|TestQuickstartSection11FlagsMatchTheCLI|TestQuickstartSection18CardMatchesThePage|TestQuickstartSection18FlagsMatchTheCLI|TestQuickstartSection19MatchesTheBar|TestQuickstartSection20MatchesTheFinishFlag|TestQuickstartSection22RunsVerbatim|TestQuickstartServiceSectionMatchesTheCLIHelp|TestServeExecFlagsReachTheDaemonConfig|TestWhoamiServiceMessages|TestFinishPromptIsTheGolden'
CMD_CHROME_STEM='TestOperatorFakePresetEligibility'
CMD_CHROME='TestOperatorStartWalkthroughInChrome'
CLI_GUARDS='TestCLICredentialWriterSites|TestSessionRootBudgets|TestOperatorProductionDeadlines'
# host/store is not touched by S10e; kept as the walkthrough's store neighbours (S10d's lists).
STORE_ADDED='TestOperatorFinishCardExpiry|TestOperatorFinishPushReservation|TestNextOperatorFinishCard|TestOperatorFinishCardLink|TestOperatorFinishLinkedCard|TestOperatorFinishLinkedCardSchema9|TestPutLinkedVerbRequest|TestOperatorFinishCompletedLaunch'
STORE_STEM='TestCredentialsSchema9VerbRequests|TestConsumeVerbRequest|TestVerbRequestExpiryBoundary|TestPutVerbRequestSupersedes|TestPutVerbRequestGrammarCapPrune|TestVerbRequestsChecks'
STORE_GUARDS='TestProductionContextRoots|TestProductionGoSurface|TestCredentialsMethodsRequireADeadline|TestNoNewDeadlineFreeStoreReads|TestStoreDeadlineGuardDynamic|TestOperatorClaimRace|TestOperatorSchema10|TestOperatorSchema10Constraints|TestOperatorStepGuards'
DAEMON_ADDED='TestOperatorFinishLinkedCard'
# Every surface_operator*_test.go test (the card, its served asset and its status) except the
# load-sensitive TestOperatorAdmissionHTTP (DAEMON_LOAD, run once outside), and the V3 confirm route.
DAEMON_STEM='TestOperatorReviewRefusesForgedCatalogue|TestOperatorReplayConflicts|TestOperatorLinksProjection|TestOperatorFinishAdmission|TestOperatorCardAssets|TestOperatorConfirmHTTP|TestOperatorConfirmProjection|TestOperatorConfirmationAdmissionNeighbours|TestConfirmPOSTGuards|TestConfirmPOSTRefusesBeforeAnyWrite|TestConfirmPOSTConfirms|TestConfirmPOSTRefusedAtC15|TestConsumeRefusalOperands'
DAEMON_LOAD='TestOperatorAdmissionHTTP'
# host/surfacepage/operator_test.go (M2, J49): every test in it (node on the served card.js bytes);
# accept.sh runs the whole host/surfacepage package (app_test.go reads QUICKSTART and app.js).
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
    # No Chrome leg here (load-flaky): CMD_FINISH_CHROME is a counted skip (env.sh unsets WORLD_CHROME).
    compile
    named cmd-focused cmd/ailang-worldd "$CMD_ROUTE|$CMD_FINISH_CHROME|$CMD_ADDED|TestOperatorFinishAuth" "$T"
    named daemon-focused host/daemon "$DAEMON_ADDED|TestOperatorCardAssets" "$T"
    named surface-focused host/surfacepage "$SURFACE_STEM" "$T"
    ;;
  outside)
    compile
    named cmd-focused cmd/ailang-worldd "$CMD_ROUTE|$CMD_FINISH_CHROME|$CMD_ADDED|$CMD_STEM|$CMD_QUICKSTART|$CMD_CHROME_STEM|$CLI_GUARDS" "$T"
    named store-focused host/store "$STORE_ADDED|$STORE_STEM|$STORE_GUARDS" "$T"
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
leg test-compile go test -count=1 -run '^$' ./cmd/ailang-worldd/ ./host/store/ ./host/daemon/ ./host/surfacepage/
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
    # Paired readings (rule 5): base tree then stage, CHROME_READINGS times (default 3), each with its
    # uptime; decide on the paired pass rate, never on one reading. The base runs the start
    # walkthrough (the finish walkthrough is new); the stage runs both and the stem test. One more
    # stage reading of the finish walkthrough runs with TMPDIR under a 1777 parent (runnerPath).
    export WORLD_CHROME="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" WORLD_REQUIRE_PASSKEY_BROWSER=1
    n=${CHROME_READINGS:-3} i=1 bp=0 sp=0 fp=0
    while [ "$i" -le "$n" ]; do
      whole chrome-base-$i 600 cmd/ailang-worldd "$TOOLS/base-tree" -v -timeout 8m -run "^($CMD_CHROME)\$"
      whole chrome-stage-$i 600 cmd/ailang-worldd "$T" -v -timeout 8m -run "^($CMD_CHROME|$CMD_FINISH_CHROME|$CMD_CHROME_STEM)\$"
      for side in base stage; do
        r=$(grep -E -- "^--- (PASS|FAIL): $CMD_CHROME " "$L/chrome-$side-$i.raw" | head -1)
        note "CHROME_READING start $side $i ${r:-NO RESULT} load=[$(tail -1 "$L/chrome-$side-$i.load" | sed 's/.*averages: //')]"
      done
      r=$(grep -E -- "^--- (PASS|FAIL): $CMD_FINISH_CHROME " "$L/chrome-stage-$i.raw" | head -1)
      note "CHROME_READING finish stage $i ${r:-NO RESULT} load=[$(tail -1 "$L/chrome-stage-$i.load" | sed 's/.*averages: //')]"
      grep -Fq -- "--- PASS: $CMD_CHROME (" "$L/chrome-base-$i.raw" && bp=$((bp + 1))
      grep -Fq -- "--- PASS: $CMD_CHROME (" "$L/chrome-stage-$i.raw" && sp=$((sp + 1))
      grep -Fq -- "--- PASS: $CMD_FINISH_CHROME (" "$L/chrome-stage-$i.raw" && fp=$((fp + 1))
      grep -Fq -- "--- PASS: $CMD_CHROME_STEM (" "$L/chrome-stage-$i.raw" || issue=1
      i=$((i + 1))
    done
    note "CHROME_PAIRED start base=$bp/$n stage=$sp/$n finish stage=$fp/$n"
    [ "$sp" -ge $((bp - 1)) ] && [ "$sp" -ge 1 ] && [ "$fp" -ge $((n - 1)) ] || issue=1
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
PLAN1=design_docs/planned/w-world-address-bar-verbs-v4s10e-sprint-plan.md
PLAN2=design_docs/planned/sprint_w-world-address-bar-verbs-v4s10e.json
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
# BASE_TREE STAGE_TREE M1|M2. S10e (iteration 456). Production (non-test Go) caller census, base vs stage, with a firing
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
# Base 43fe9dfb is S10d's merge (ebc24f84) plus the iteration-455 record and row 275 S2 (#743).
# S10e is test + docs only: every row of the S10d plan's §1.4 table is re-measured with the S10d
# M2 column as this base's count, and the stage must equal the base on every row.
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
row card-read '\.OperatorFinishCard\(' 4 4
row card-select '\.NextOperatorFinishCard\(' 1 1
row finish-select '\.NextOperatorFinish\(' 1 1
row label-probe-site '"label", "list"' 2 2
row auth-prepare '\.prepare\(ctx\)' 2 2
row reusable-approval 'finishReusableApproval\(' 1 1
row poll-verb 'pollVerbRequest\(' 2 2
row recheck-verb 'authority\.RecheckVerb\(' 1 1
row decision-read-back 'readBackFinishDecision\(' 2 2
row live-runner 'liveRunner\(' 4 4
row push-reservation '\.ReserveOperatorFinishPush\(' 1 1
row read-back-turn 'readBackFinishCard\(' 1 1
row pre-dispatch-fence 'finishPreDispatchFence\(' 1 1
row cancel-unstarted '\.CancelUnstartedOperatorAction\(' 1 1
row verb-request-read '\.VerbRequest\(ctx' 5 5
row card-expiry '\.ExpireOperatorFinishCard\(' 1 1
row expiry-turn 'expireFinishCard\(' 1 1
row confirm-href-writer '\.ConfirmHref = ' 1 1
row confirm-href-template '\.Status\.ConfirmHref' 1 1
prod() (cd "$1" && find cmd host \( -name '*.go' ! -name '*_test.go' -o -name '*.js' -o -name '*.html' -o -name '*.css' \) ! -path '*/testdata/*' -print0 | xargs -0 shasum -a 256 | LC_ALL=C sort -k2)
prod_n=$(diff <(prod "$B") <(prod "$H") | grep -c '^>' || true)
pc=$(mktemp -d) && mkdir -p "$pc/a/host" "$pc/b/host" "$pc/a/cmd" "$pc/b/cmd" && printf 'package x\n' > "$pc/a/host/x.go" && printf 'package y\n' > "$pc/b/host/x.go" || exit 2
pc_n=$(diff <(prod "$pc/a") <(prod "$pc/b") | grep -c '^>' || true); rm -rf "$pc"
[ "$pc_n" = 1 ] || { echo "INSTRUMENT FAILURE: production-file control"; exit 2; }
echo "CALLERS production-files-changed stage=$prod_n want=0 control=$pc_n"
[ "$prod_n" = 0 ] || { diff <(prod "$B") <(prod "$H"); fail=1; }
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
  "id": "s10e-js-link-hidden",
  "milestone": "M1",
  "path": "host/surfacepage/operator/card.js",
  "old": "$('operator-confirm').hidden = !s.confirmHref;",
  "new": "$('operator-confirm').hidden = true;",
  "expect": "the action card after Refresh status",
  "test": "TestOperatorFinishWalkthroughInChrome",
  "package": "cmd/ailang-worldd",
  "kind": "kill",
  "env": {
   "WORLD_CHROME": "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
   "WORLD_REQUIRE_PASSKEY_BROWSER": "1"
  },
  "pair": true
 },
 {
  "id": "s10e-js-link-shown",
  "milestone": "M1",
  "path": "host/surfacepage/operator/card.js",
  "old": "$('operator-confirm').hidden = !s.confirmHref;",
  "new": "$('operator-confirm').hidden = false;",
  "expect": "no confirm link on the requested action card",
  "test": "TestOperatorFinishWalkthroughInChrome",
  "package": "cmd/ailang-worldd",
  "kind": "kill",
  "env": {
   "WORLD_CHROME": "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
   "WORLD_REQUIRE_PASSKEY_BROWSER": "1"
  },
  "pair": true
 },
 {
  "id": "s10e-js-href",
  "milestone": "M1",
  "path": "host/surfacepage/operator/card.js",
  "old": "if (s.confirmHref) $('operator-confirm').href = s.confirmHref;",
  "new": "if (s.confirmHref) {}",
  "expect": "the action card after Refresh status",
  "test": "TestOperatorFinishWalkthroughInChrome",
  "package": "cmd/ailang-worldd",
  "kind": "kill",
  "env": {
   "WORLD_CHROME": "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
   "WORLD_REQUIRE_PASSKEY_BROWSER": "1"
  },
  "pair": true
 },
 {
  "id": "s10e-js-remove",
  "milestone": "M1",
  "path": "host/surfacepage/operator/card.js",
  "old": "else $('operator-confirm').removeAttribute('href');",
  "new": "else {}",
  "expect": "the action card after Refresh status",
  "test": "TestOperatorFinishWalkthroughInChrome",
  "package": "cmd/ailang-worldd",
  "kind": "kill",
  "env": {
   "WORLD_CHROME": "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
   "WORLD_REQUIRE_PASSKEY_BROWSER": "1"
  },
  "pair": true
 },
 {
  "id": "s10e-js-reason",
  "milestone": "M1",
  "path": "host/surfacepage/operator/card.js",
  "old": "[s.reason, 'Status at ' + s.now,",
  "new": "['Status at ' + s.now,",
  "expect": "the action card after Refresh status",
  "test": "TestOperatorFinishWalkthroughInChrome",
  "package": "cmd/ailang-worldd",
  "kind": "kill",
  "env": {
   "WORLD_CHROME": "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
   "WORLD_REQUIRE_PASSKEY_BROWSER": "1"
  },
  "pair": true
 },
 {
  "id": "s10e-js-first-post",
  "milestone": "M1",
  "path": "host/surfacepage/operator/card.js",
  "old": "await read(path + '/confirm', { method: 'POST',",
  "new": "await read(path + '/confirmed', { method: 'POST',",
  "expect": "Confirmed by webauthn:fixture-sol",
  "test": "TestOperatorFinishWalkthroughInChrome",
  "package": "cmd/ailang-worldd",
  "kind": "kill",
  "env": {
   "WORLD_CHROME": "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
   "WORLD_REQUIRE_PASSKEY_BROWSER": "1"
  },
  "pair": true
 },
 {
  "id": "s10e-confirm-post",
  "milestone": "M1",
  "path": "host/surfacepage/confirm/confirm.js",
  "old": "res = await net('/surface/confirm/' + id, { method: 'POST',",
  "new": "res = await net('/surface/confirm/' + id + 'x', { method: 'POST',",
  "expect": "state === 'closed'",
  "test": "TestOperatorFinishWalkthroughInChrome",
  "package": "cmd/ailang-worldd",
  "kind": "kill",
  "env": {
   "WORLD_CHROME": "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
   "WORLD_REQUIRE_PASSKEY_BROWSER": "1"
  },
  "pair": true
 },
 {
  "id": "s10e-daemon-link-set",
  "milestone": "M1",
  "path": "host/daemon/surface_operator_read.go",
  "old": "status.ConfirmHref = \"/surface/confirm/\" + card.Request",
  "new": "_ = \"/surface/confirm/\" + card.Request",
  "expect": "the action card after Refresh status",
  "test": "TestOperatorFinishWalkthroughInChrome",
  "package": "cmd/ailang-worldd",
  "kind": "kill",
  "env": {
   "WORLD_CHROME": "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
   "WORLD_REQUIRE_PASSKEY_BROWSER": "1"
  },
  "pair": true
 },
 {
  "id": "s10e-daemon-link-fresh",
  "milestone": "M1",
  "path": "host/daemon/surface_operator_read.go",
  "old": "if err == nil && now < card.ExpiresAt && store.VerbRequestIDPattern",
  "new": "if err == nil && now <= card.ExpiresAt && store.VerbRequestIDPattern",
  "expect": "the action card after Refresh status",
  "test": "TestOperatorFinishWalkthroughInChrome",
  "package": "cmd/ailang-worldd",
  "kind": "kill",
  "env": {
   "WORLD_CHROME": "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
   "WORLD_REQUIRE_PASSKEY_BROWSER": "1"
  },
  "pair": true
 },
 {
  "id": "s10e-daemon-verified-line",
  "milestone": "M1",
  "path": "host/daemon/surface_operator_read.go",
  "old": "\" verified; the push is admitted, and the runner does not push yet\"",
  "new": "\" verified; the push is admitted\"",
  "expect": "the action card after Refresh status",
  "test": "TestOperatorFinishWalkthroughInChrome",
  "package": "cmd/ailang-worldd",
  "kind": "kill",
  "env": {
   "WORLD_CHROME": "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
   "WORLD_REQUIRE_PASSKEY_BROWSER": "1"
  },
  "pair": true
 },
 {
  "id": "s10e-live-poll",
  "milestone": "M1",
  "path": "host/surfacepage/operator/card.js",
  "old": "polling = setTimeout(refresh, 5000);",
  "new": "polling = setTimeout(refresh, 5001);",
  "kind": "live",
  "test": "TestOperatorFinishWalkthroughInChrome",
  "package": "cmd/ailang-worldd",
  "env": {
   "WORLD_CHROME": "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
   "WORLD_REQUIRE_PASSKEY_BROWSER": "1"
  },
  "pair": true
 },
 {
  "id": "s10e-c01-live",
  "milestone": "M2",
  "path": "host/surfacepage/app/app.js",
  "old": "const live = () => current() && el.isConnected;",
  "new": "const live = () => el.isConnected;",
  "expect": "C-01: a stale finish panel acted after a newer Enter",
  "test": "TestOperatorFinishWalkthroughInChrome",
  "package": "cmd/ailang-worldd",
  "kind": "kill",
  "env": {
   "WORLD_CHROME": "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
   "WORLD_REQUIRE_PASSKEY_BROWSER": "1"
  },
  "pair": true
 },
 {
  "id": "s10e-c01-pure-start",
  "milestone": "M2",
  "path": "host/surfacepage/app/app.js",
  "old": "review: p => fx.act.review(p, current) });",
  "new": "review: p => fx.act.review(p, () => true) });",
  "test": "TestOperatorStartWalkthroughInChrome",
  "expect": "C-01: a review kept its liveness after a newer Enter",
  "package": "cmd/ailang-worldd",
  "kind": "kill",
  "env": {
   "WORLD_CHROME": "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
   "WORLD_REQUIRE_PASSKEY_BROWSER": "1"
  },
  "pair": true
 },
 {
  "id": "s10e-c01-pure-finish",
  "milestone": "M2",
  "path": "host/surfacepage/app/app.js",
  "old": "review: p => fx.act.review(p, current) });",
  "new": "review: p => fx.act.review(p, () => true) });",
  "expect": "C-01: a stale finish panel acted after a newer Enter",
  "test": "TestOperatorFinishWalkthroughInChrome",
  "package": "cmd/ailang-worldd",
  "kind": "kill",
  "env": {
   "WORLD_CHROME": "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
   "WORLD_REQUIRE_PASSKEY_BROWSER": "1"
  },
  "pair": true
 },
 {
  "id": "s10e-j56-use-site",
  "milestone": "M2",
  "path": "cmd/ailang-worldd/operator_finish_route_test.go",
  "old": "if proxied(r.Method, r.URL.Path) {",
  "new": "if r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, \"/v1/objects/\") {",
  "test": "TestOperatorFinishRouteWorker",
  "subtest": "readback/objects-use-site",
  "package": "cmd/ailang-worldd",
  "kind": "kill"
 },
 {
  "id": "s10e-j49-protocol-relative",
  "milestone": "M2",
  "path": "host/surfacepage/operator/card.js",
  "old": "const confirmPath = /^\\/surface\\/confirm\\/vr-",
  "new": "const confirmPath = /^\\/{0,2}surface\\/confirm\\/vr-",
  "test": "TestOperatorCardLinkAllowlist",
  "package": "host/surfacepage",
  "kind": "kill"
 }
]
````

````text changed-M1
cmd/ailang-worldd/operator_finish_chrome_test.go
cmd/ailang-worldd/operator_finish_route_test.go
docs/QUICKSTART.md
````

````text changed-M2
cmd/ailang-worldd/operator_finish_chrome_test.go
cmd/ailang-worldd/operator_finish_readback_test.go
cmd/ailang-worldd/operator_finish_route_test.go
docs/QUICKSTART.md
host/surfacepage/operator_test.go
````

````text named-mutant-ids.txt
# S10e named mutants: id milestone (ledger order)
s10e-js-link-hidden M1
s10e-js-link-shown M1
s10e-js-href M1
s10e-js-remove M1
s10e-js-reason M1
s10e-js-first-post M1
s10e-confirm-post M1
s10e-daemon-link-set M1
s10e-daemon-link-fresh M1
s10e-daemon-verified-line M1
s10e-live-poll M1
s10e-c01-live M2
s10e-c01-pure-start M2
s10e-c01-pure-finish M2
s10e-j56-use-site M2
s10e-j49-protocol-relative M2
````

## 7. Executor and snapshot contract

The executor (`claude:claude-haiku-5-5`) runs the `bash apply` fence below **verbatim** from the sprint worktree, and nothing else. The worktree starts at base `43fe9dfb` with only the two plan files untracked.

1. The block asserts `HEAD == 43fe9dfb5fb07a244ec572f0db911b7669bd3dbd` and a clean `cmd host docs app`, extracts the tool fences into `$STATE/exec-tools`, and exports the base into `exec-tools/base-tree` with a read-only `git archive`.
2. For each milestone in order it extracts the `diff` fence, dry-runs it (no offset, fuzz or reject allowed), applies it with `/usr/bin/patch -p1 -E` and prints `APPLY_OK <M>`.
3. It runs `accept.sh <worktree> <M> fast` (`ACCEPT_OK <M> fast`; no Chrome leg: the walkthrough is a counted skip there) and writes the cumulative snapshot (`SNAPSHOT_OK <M>`).
4. It ends with `FINAL_APPLY_RC 0`. Any failure exits non-zero before the final marker.

The executor never commits, stages, pushes or edits any file by hand. It reports the printed markers and the exit code. The snapshots are `$STATE/snap/M1` and `$STATE/snap/M2`: cumulative against the full base SHA, every added or changed file (repo-relative) plus `DELETED`, `STATUS` and `MANIFEST.sha256`; both plan files and `.git` are excluded; a milestone without an `app/` change is fine.

| Snapshot | STATUS entries | DELETED | MANIFEST entries |
|---|---:|---:|---:|
| M1 | 3 | 0 | 3 |
| M2 | 5 | 0 | 5 |

The controller owns every Git write. It passes `commit-M1`, then `commit-M2`, to `$STATE/commit_ms.sh <M> <msgfile> <test-cmd…>`. Each fence is one test command with every environment variable it needs and the named tests, including the stem-matched ones (`accept.sh outside` and `outside-1777` name them, §5.5); none runs whole `cmd/ailang-worldd` or `host/daemon`, and none runs Chrome (the controller's `outside.sh <tree> <M> chrome` does). The last milestone's command carries `go test -count=1 -timeout 20m ./host/verifygate/ ./host/broker/` through `commit-guards.sh`, which also runs the semantic-share pair in the committed worktree. To land M1 alone, set `PLAN_LAST_MILESTONE=M1` and run `commit-guards.sh` after `commit-M1`.

Verbatim `/bin/bash` 3.2 execution of the block in rehearsal mode (`PLAN_APPLY_MODE=rehearsal`) on a fresh `git archive` export under `$S/rt-apply`, the block extracted from this file with `awk` exactly as the executor does, printed (twice: `$S/section7-rehearsal.raw` on the first full plan and `$S/section7-final.raw` on this file; identical markers, every `diff -r` file empty, the extracted patches and tool fences byte-identical to the scratch files):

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
SNAPSHOT_FILES M2 status=5 deleted=0 manifest=5
SNAPSHOT_OK M2
ROUNDTRIP_DIFF_OK M2 cmd
ROUNDTRIP_DIFF_OK M2 host
ROUNDTRIP_DIFF_OK M2 docs
ROUNDTRIP_ABSENT M2 app
ROUNDTRIP_DIFF_OK M2 unfiltered
FINAL_APPLY_RC 0
````

````bash commit-M1
export AILANG_BIN="$HOME/.pinned-ailang/v0.64.1/ailang" WORLD_PKG_AILANG_BIN="$HOME/.pinned-ailang/v0.64.1/ailang" WORLD_REQUIRE_SSH_KEYGEN=1
export WORLD_EXEC_NODE=/opt/homebrew/bin/node WORLD_TOOL_AILANG_BIN="$HOME/.pinned-ailang-tools/v0.54.15/ailang"
S="$HOME/.ailang/state/world-iter456/plan-scratch"
/bin/bash "$S/accept.sh" "$PWD" M1 outside &&
  /bin/bash "$S/accept.sh" "$PWD" M1 outside-1777 &&
  go test -count=1 -timeout 10m -run '^TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential$' ./host/broker/
````

````bash commit-M2
export AILANG_BIN="$HOME/.pinned-ailang/v0.64.1/ailang" WORLD_PKG_AILANG_BIN="$HOME/.pinned-ailang/v0.64.1/ailang" WORLD_REQUIRE_SSH_KEYGEN=1
export WORLD_EXEC_NODE=/opt/homebrew/bin/node WORLD_TOOL_AILANG_BIN="$HOME/.pinned-ailang-tools/v0.54.15/ailang"
S="$HOME/.ailang/state/world-iter456/plan-scratch"
/bin/bash "$S/accept.sh" "$PWD" M2 outside &&
  /bin/bash "$S/accept.sh" "$PWD" M2 outside-1777 &&
  go test -count=1 -timeout 10m ./host/appmanifest/ &&
  /bin/bash "$S/commit-guards.sh" "$PWD" "$S/commit-guards-M2-$(date +%s)"
````

````bash apply
(
set -euo pipefail
export GIT_OPTIONAL_LOCKS=0
B=43fe9dfb5fb07a244ec572f0db911b7669bd3dbd
WT=/Users/voightkampff/dev/sunholo-data/.wt-world-iter456-row243-v4s10e
STATE="$HOME/.ailang/state/world-iter456"
S="$STATE/plan-scratch"
PLAN="$WT/design_docs/planned/w-world-address-bar-verbs-v4s10e-sprint-plan.md"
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

## 8. S11 — the remainder (not in S10e)

S10e closes the browser half of the finish. S11 takes, in this order:

1. **The successor finish after an expired card (judge-455 residual; cut from S10e M3 with evidence, §1.5).** After the S10d expiry releases the episode, the finish catalogue must offer a fresh review for a worktree whose change is already committed and unpushed: its snapshot head the retained commit (not base), the commit step reused without a second commit, the checks re-run or carried as receipts (design §3.3 line 99 "Fresh approval required", §4.3 step 5), and a fresh linked card. Production change in `operatorFinishInputs.frozen` (`cmd/ailang-worldd/operator_finish_manifest.go:33`) and the local-commit step; the S10e Chrome rig (`newFinishRoute` + `TestOperatorFinishWalkthroughInChrome`) is the harness to extend: expire the card, enter the finish line again, a second **Request approval**, a second card.
2. **The push itself** from S10c's reservation: read the exact remote ref first, push the approved `card.SHA` non-force, re-run F6 and the card expiry at dispatch (judge-454 **N2**), and a reserved push's own deadline.
3. The label, the PR and the finish record; the **real second runner process**; judge-454 **N3** (the F6 title equivalent).

The S10e walkthrough already asserts the bare remote's HEAD, the remote-write trace and one push reservation after the read-back, so S11's first push row can extend it in place.

## Appendix P. Compiled patches

Generated last from the compiled, vetted, gofmt-clean, green stages `$S/st-M1` and `$S/st-M2` with `mkpatch.py` (`diff -u -N`, `a/`/`b/` labels). Each patch is incremental: M1 against the base export, M2 against M1. Both round-trip byte-identically onto a fresh export (§7 receipt).

### M1 — the Chrome second gesture and the Chrome expiry row

````diff M1
--- a/cmd/ailang-worldd/operator_finish_chrome_test.go
+++ b/cmd/ailang-worldd/operator_finish_chrome_test.go
@@ -0,0 +1,255 @@
+package main
+
+// Row 243 V4 S10e (design §4.3 Finish steps 3-6, §5.6; S10d plan §8 item 1): the finish in a live
+// Chrome on the finish route-worker rig (newFinishRoute: fake remote, fake gh, check MCP and report)
+// with the passkey harness. The review is entered on the bar; the operator's key confirms the
+// action (the first gesture); runner turns claim, check and commit, then issue the linked V3 card;
+// the card's confirm link is tapped and the virtual authenticator confirms the card (the second
+// gesture); the runner reads it back to the verified line on the same action card, link gone.
+// Gated as XB1 (WORLD_CHROME, WORLD_REQUIRE_PASSKEY_BROWSER=1; skipped and counted without them).
+// Nothing pushes, labels, opens a PR or records.
+
+import (
+	"encoding/base64"
+	"encoding/hex"
+	"encoding/json"
+	"fmt"
+	"net/url"
+	"os"
+	"path/filepath"
+	"strings"
+	"testing"
+	"time"
+
+	"github.com/sunholo-data/ailang-world/host/approval"
+	"github.com/sunholo-data/ailang-world/host/store"
+)
+
+func TestOperatorFinishWalkthroughInChrome(t *testing.T) {
+	b := startPasskeyBrowser(t)
+	x := newFinishRoute(t)
+	f, ctx, start := x.f, x.ctx, x.start
+	srv := x.srv
+	origin := strings.Replace(srv.URL, "127.0.0.1", "localhost", 1)
+	tab := map[string]any{"authenticator": "uv", "inject": "getRecorder", "viewport": map[string]any{"width": 390, "height": 844}}
+	b.do(t, nil, "tab", tab)
+	virtualPasskey(t, b, f.creds, origin, "fixture-sol", 95, f.now-10)
+	wait := func(js string) { t.Helper(); b.do(t, nil, "waitFor", map[string]any{"expression": js, "ms": 10000}) }
+	open := func(path string) {
+		t.Helper()
+		b.do(t, nil, "openCard", map[string]any{"url": origin + path, "raw": true})
+	}
+	tap := func(id string) { t.Helper(); b.do(t, nil, "tap", map[string]any{"id": id}) }
+	key := func(k string) { t.Helper(); b.do(t, nil, "key", map[string]any{"key": k}) }
+	enter := func(line string) {
+		t.Helper()
+		wait(fmt.Sprintf(`(() => { const e=document.getElementById('addr'); e.focus(); e.value=%q; return document.activeElement===e; })()`, line))
+		key("Enter")
+	}
+	// counts: finish actions, V3 rows, push reservations and the passkey's counter.
+	counts := func(want [4]int) {
+		t.Helper()
+		var got [4]int
+		err := f.worktreeStartRig.db.QueryRowContext(ctx, `SELECT (SELECT count(*) FROM operator_actions WHERE kind='finish'),
+  (SELECT count(*) FROM verb_requests),(SELECT count(*) FROM operator_action_steps WHERE kind='push'),
+  (SELECT sign_count FROM webauthn_credentials WHERE name='fixture-sol')`).Scan(&got[0], &got[1], &got[2], &got[3])
+		if err != nil || got != want {
+			t.Fatalf("finish actions/V3 rows/reservations/counter: %v want %v (%v)", got, want, err)
+		}
+	}
+	status := func() (s struct{ State, Reason, ConfirmHref string }) {
+		t.Helper()
+		if err := json.Unmarshal([]byte(x.request("GET", *x.statusHref, nil, nil)), &s); err != nil {
+			t.Fatal(err)
+		}
+		return s
+	}
+	// The QUICKSTART walkthrough is run exactly as printed (rule 3k).
+	doc, err := os.ReadFile(filepath.Join("..", "..", "docs", "QUICKSTART.md"))
+	if err != nil {
+		t.Fatal(err)
+	}
+	_, example, present := strings.Cut(string(doc), "<!-- operator-finish-browser-fixture -->\n")
+	line, _, lineOK := strings.Cut(strings.TrimPrefix(example, "```text\n"), "\n```")
+	if !present || !lineOK || line != "episode finish "+start.Episode+" --preset "+start.Preset.Name {
+		t.Fatalf("QUICKSTART's finish line %q is not the fixture's", line)
+	}
+
+	// The review exists on the real daemon before the browser asks for it. The first review on a
+	// freshly built test binary took longer than one browser step on this rig (> 10 s, once > 30 s,
+	// $S/chrome-M1.out); this read absorbs it under the rig's own budget and is logged.
+	asked := time.Now()
+	var review struct{ Outcome string }
+	x.request("GET", "/surface/verb.json?q="+url.QueryEscape(line), nil, &review)
+	t.Logf("the review over HTTP: %q in %s", review.Outcome, time.Since(asked).Round(time.Millisecond))
+	if review.Outcome != "review" {
+		t.Fatalf("no finish review for %q: %+v", line, review)
+	}
+
+	open("/surface")
+	wait(`Boolean(window.World)`)
+	wait(`(() => { window.__posts=0; const original=window.fetch.bind(window);
+  window.fetch=(path, options) => { if (path==='/surface/operator-actions' && options?.method==='POST') window.__posts++; return original(path, options); };
+  return true; })()`)
+	enter(line)
+	// The first review on a freshly built binary can take longer than one step's 10 s (measured on
+	// mutant binaries); the review itself is bounded at 30 s like the confirmation card's close.
+	if err := b.call(nil, "waitFor", map[string]any{"ms": 30000, "expression": `document.getElementById('operator-request')?.textContent==='Request approval' &&
+   document.querySelector('#verb .verb-head')?.textContent==='Review ` + start.Episode + `' && !document.getElementById('operator-task')`}); err != nil {
+		// Attribution for the load-sensitive first bar entry: what the page shows and when it asked.
+		var page string
+		_ = b.call(&page, "waitFor", map[string]any{"expression": `JSON.stringify({hmsg: document.getElementById('hmsg')?.textContent,
+  verb: document.getElementById('verb')?.textContent, asks: performance.getEntriesByType('resource').filter(e => e.name.includes('/surface/verb.json')).map(e => [Math.round(e.startTime), Math.round(e.duration)])})`})
+		t.Fatalf("the finish review never showed in the browser: %v\n%s", err, page)
+	}
+	counts([4]int{0, 0, 0, 1})
+	// The review's request and the durable card: the first key gesture.
+	tap("operator-request")
+	wait(`location.pathname.startsWith('/surface/operator-actions/oa-') && document.getElementById('operator-key')?.disabled===false &&
+   !document.getElementById('operator-key').hidden && document.getElementById('operator-state').textContent==='requested'`)
+	if err := b.call(nil, "waitFor", map[string]any{"expression": `document.getElementById('operator-confirm').hidden===true &&
+   !document.getElementById('operator-confirm').hasAttribute('href')`, "ms": 10000}); err != nil {
+		t.Fatalf("no confirm link on the requested action card: %v", err)
+	}
+	counts([4]int{1, 0, 0, 1})
+	var operations int
+	if err := f.worktreeStartRig.db.QueryRowContext(ctx, "SELECT count(*) FROM operator_action_steps s JOIN operator_actions a ON a.id=s.action_id WHERE s.kind='operation' AND a.kind='finish'").Scan(&operations); err != nil || operations != 1 {
+		t.Fatalf("Request approval stored %d operations: %v", operations, err)
+	}
+	var path string
+	b.do(t, &path, "waitFor", map[string]any{"expression": `location.pathname`})
+	id := strings.TrimPrefix(path, "/surface/operator-actions/")
+	*x.activeID, *x.statusHref = id, path+"/status.json"
+	tap("operator-key")
+	wait(`document.getElementById('operator-answer')?.textContent==='Confirmed by webauthn:fixture-sol'`)
+	counts([4]int{1, 0, 0, 2})
+	row, err := f.db.OperatorAction(ctx, id, f.now)
+	var first struct {
+		Gets       []cardGet
+		Violations []string
+	}
+	b.do(t, &first, "waitFor", map[string]any{"expression": `({gets:window.__gets||[],violations:window.__cspv||[]})`})
+	gesture, hashErr := approval.OperatorActionMessageHash([32]byte(row.Digest), [32]byte(row.Challenge), row.ExpiresAt)
+	if err != nil || hashErr != nil || row.State != "confirmed" || row.ApprovedBy != "webauthn:fixture-sol" || len(first.Gets) != 1 ||
+		first.Gets[0].UserVerification != "required" || first.Gets[0].Challenge != base64.RawURLEncoding.EncodeToString(gesture[:]) ||
+		len(first.Violations) != 0 {
+		t.Fatalf("the first gesture did not confirm the finish: %+v %v %+v", row, err, first)
+	}
+
+	// Runner turns: claim, check and commit; then the linked card.
+	f.env.operatorCatalogue = func(runnerConfig) []byte { return x.raw }
+	if out := f.tick(t); strings.Contains(out, "blocked") {
+		t.Fatalf("local hand-off: %s", out)
+	}
+	draws := 0
+	f.env.terminal.random = func(b []byte) error {
+		draws++
+		for i := range b {
+			b[i] = byte(draws*16 + i)
+		}
+		return nil
+	}
+	run := func() error {
+		turn, stop := f.env.operatorContext(activationTestBudget)
+		defer stop()
+		return f.env.consumeFinish(turn, f.c, f.h, f.src)
+	}
+	if err := run(); err != nil {
+		t.Fatalf("card turn: %v", err)
+	}
+	row, err = f.db.OperatorAction(ctx, id, f.now)
+	if err != nil || row.State != "awaiting-pr-confirmation" || *x.checks != 1 || *x.outcomes != 1 {
+		t.Fatalf("no awaiting card: %+v %v checks %d outcomes %d", row, err, *x.checks, *x.outcomes)
+	}
+	card, err := f.db.OperatorFinishCard(ctx, operatorPreparationCAS(row))
+	if err != nil || card.Request != row.V3ID {
+		t.Fatalf("linked card: %+v %v", card, err)
+	}
+	counts([4]int{1, 1, 0, 2})
+	confirmPath := "/surface/confirm/" + card.Request
+	issued := "Local commit " + card.SHA + " retained; PR confirmation " + card.Request + " issued at " + confirmPath + "; the runner reads it back after a key confirms it"
+	at := func(now int64) { f.now = now }
+	// The card's confirm link, read on the action card in Chrome after Refresh status.
+	refreshed := func(link bool, reason string) {
+		t.Helper()
+		tap("operator-refresh")
+		js := `document.getElementById('operator-progress').textContent.includes(` + fmt.Sprintf("%q", reason) + `) && document.getElementById('operator-confirm').hidden===false && document.getElementById('operator-confirm').getAttribute('href')===` + fmt.Sprintf("%q", confirmPath)
+		if !link {
+			js = `document.getElementById('operator-progress').textContent.includes(` + fmt.Sprintf("%q", reason) + `) && document.getElementById('operator-confirm').hidden===true && !document.getElementById('operator-confirm').hasAttribute('href')`
+		}
+		if err := b.call(nil, "waitFor", map[string]any{"expression": `!document.getElementById('operator-refresh').disabled && ` + js, "ms": 10000}); err != nil {
+			var page string
+			_ = b.call(&page, "waitFor", map[string]any{"expression": `JSON.stringify({p: document.getElementById('operator-progress').textContent, h: document.getElementById('operator-confirm').hidden, a: document.getElementById('operator-confirm').getAttribute('href'), s: document.getElementById('operator-state').textContent})`})
+			t.Fatalf("the action card after Refresh status: %v\n%s", err, page)
+		}
+	}
+	open(path)
+	wait(`document.getElementById('operator-state')?.textContent==='awaiting-pr-confirmation'`)
+	refreshed(true, issued)
+	// The Chrome expiry row: the card's last second, then its expiry on the injected clock.
+	at(card.ExpiresAt - 1)
+	refreshed(true, issued)
+	if s := status(); s.ConfirmHref != confirmPath {
+		t.Fatalf("last second: %+v", s)
+	}
+	at(card.ExpiresAt)
+	expired := "Local commit " + card.SHA + " retained; PR confirmation " + card.Request + " expired before the push was admitted; review the finish again for a fresh confirmation"
+	refreshed(false, expired)
+	if s := status(); s.ConfirmHref != "" || s.Reason != expired {
+		t.Fatalf("expired: %+v", s)
+	}
+	counts([4]int{1, 1, 0, 2})
+	at(card.CreatedAt + 10)
+	refreshed(true, issued)
+
+	// The second key gesture: the link tapped, the V3 card confirmed by the virtual authenticator.
+	b.do(t, nil, "waitFor", map[string]any{"expression": `(window.__gets=[], true)`})
+	tap("operator-confirm")
+	wait(`location.pathname===` + fmt.Sprintf("%q", confirmPath) + ` && document.body.dataset.state === 'ready' && !document.getElementById('go').hidden`)
+	tap("go")
+	var v confirmView
+	b.do(t, &v, "waitFor", map[string]any{"ms": 30000, "expression": `document.body.dataset.state === 'closed' && { state: document.body.dataset.state,
+		status: document.getElementById('status').textContent, receipt: document.getElementById('approval-decision').textContent, approver: document.getElementById('approval-signer').textContent, gets: window.__gets || [], violations: window.__cspv || [] }`})
+	v3, ok, err := f.db.VerbRequest(ctx, card.Request)
+	digest, _ := hex.DecodeString(card.Digest)
+	challenge, _ := hex.DecodeString(card.Challenge)
+	h, _ := approval.VerbMessageHash([32]byte(digest), [32]byte(challenge), card.ExpiresAt)
+	if err != nil || !ok || v3.Outcome != store.VerbOutcomeApproved || v3.ApprovedBy != "webauthn:fixture-sol" || v.Receipt != v3.DecisionRef ||
+		v.Status != "Approval recorded" || len(v.Violations) != 0 || len(v.Gets) != 1 || v.Gets[0].UserVerification != "required" ||
+		v.Gets[0].Challenge != base64.RawURLEncoding.EncodeToString(h[:]) {
+		t.Fatalf("the second gesture: card %+v row %+v %v %v", v, v3, ok, err)
+	}
+	counts([4]int{1, 1, 0, 3})
+
+	// The runner reads it back (S10c) on its next turn; the same action card shows the verified line.
+	var decision struct{ Payload []byte }
+	x.request("GET", "/v1/objects/"+v3.DecisionRef+"?payload=true", nil, &decision)
+	var decided struct{ RequestRef string }
+	if err := json.Unmarshal(decision.Payload, &decided); err != nil || decided.RequestRef == "" {
+		t.Fatalf("decision object: %v", err)
+	}
+	*x.objects = []string{"/v1/objects/" + v3.DecisionRef, "/v1/objects/" + decided.RequestRef}
+	at(card.CreatedAt + 20)
+	if err := run(); err != nil {
+		t.Fatalf("read-back turn: %v", err)
+	}
+	counts([4]int{1, 1, 1, 3})
+	verified := "Local commit " + card.SHA + " retained; PR confirmation " + card.Request + " verified; the push is admitted, and the runner does not push yet"
+	open(path)
+	wait(`document.getElementById('operator-state')?.textContent==='awaiting-pr-confirmation'`)
+	refreshed(false, verified)
+	var web struct {
+		Violations []string
+	}
+	b.do(t, &web, "waitFor", map[string]any{"expression": `({violations:window.__cspv||[]})`})
+	if s := status(); s.Reason != verified || s.ConfirmHref != "" || len(web.Violations) != 0 || len(*x.objectReads) != 2 {
+		t.Fatalf("verified: %+v, CSP %v, object reads %v", s, web.Violations, *x.objectReads)
+	}
+	if got := presetGit(t, x.repo, "--git-dir="+x.bare, "rev-parse", "HEAD"); got != x.remoteHead {
+		t.Fatalf("the walkthrough changed the bare remote: %s", got)
+	}
+	if _, err := os.Lstat(x.trace); !os.IsNotExist(err) {
+		t.Fatalf("a remote write escaped the walkthrough: %v", err)
+	}
+	b.do(t, nil, "tab", map[string]any{})
+}
--- a/cmd/ailang-worldd/operator_finish_route_test.go
+++ b/cmd/ailang-worldd/operator_finish_route_test.go
@@ -31,7 +31,11 @@
 	"github.com/sunholo-data/ailang-world/host/worktree"
 )
 
-func TestOperatorFinishRouteWorker(t *testing.T) {
+// newFinishRoute is TestOperatorFinishRouteWorker's rig, moved unchanged (S10e): a stopped fake launch
+// with one approved change, a bare local remote, fake gh and git, the real daemon behind an httptest
+// server, and the fake daemon the runner reaches (check MCP, report, world objects by name only).
+func newFinishRoute(t *testing.T) *finishRoute {
+	t.Helper()
 	f := newOperatorLaunchRigWithRemote(t, fakeLaunchMarker+"exit 0\n", "private-task-fixture-marker", fixtureFinishRemote)
 	if out := f.tick(t); !strings.Contains(out, ": stopped") {
 		t.Fatalf("the fake child never completed: %s", out)
@@ -206,6 +210,39 @@
 	if err := f.env.touchRunner(f.c, &f.h); err != nil {
 		t.Fatal(err)
 	}
+	return &finishRoute{f: f, ctx: ctx, start: start, filename: filename, change: change, repo: repo, bare: bare, remoteHead: remoteHead,
+		trace: trace, effectTrace: effectTrace, log: log, srv: srv, request: request, rep: &rep, checks: &checks, outcomes: &outcomes,
+		activeID: &activeID, statusHref: &statusHref, reportDown: &reportDown, reportMalformed: &reportMalformed,
+		reportFetched: &reportFetched, objects: &objects, objectReads: &objectReads, proxied: proxied, raw: raw}
+}
+
+// finishRoute is newFinishRoute's rig; the pointers are the fake daemon's own state.
+type finishRoute struct {
+	f                           *operatorLaunchRig
+	ctx                         context.Context
+	start                       *store.EpisodeStart
+	filename, change            string
+	repo                        episodeFixture
+	bare, remoteHead, trace     string
+	effectTrace                 string
+	log                         *syncBuffer
+	srv                         *httptest.Server
+	request                     func(method, path string, input any, out any) string
+	rep                         *daemon.EpisodeReport
+	checks, outcomes            *int
+	activeID, statusHref        *string
+	reportDown, reportMalformed *bool
+	reportFetched               *func()
+	objects, objectReads        *[]string
+	proxied                     func(method, path string) bool
+	raw                         []byte
+}
+
+func TestOperatorFinishRouteWorker(t *testing.T) {
+	x := newFinishRoute(t)
+	f, ctx, start, filename, change, repo, bare, remoteHead := x.f, x.ctx, x.start, x.filename, x.change, x.repo, x.bare, x.remoteHead
+	trace, effectTrace, log, request, raw := x.trace, x.effectTrace, x.log, x.request, x.raw
+	checks, outcomes, reportDown := x.checks, x.outcomes, x.reportDown
 	var review struct {
 		Outcome             string
 		Argv                []string
@@ -245,7 +282,7 @@
 		t.Fatalf("signed route did not leave an unclaimed row: %s %v", row.State, err)
 	}
 
-	activeID, statusHref = row.ID, status.StatusHref
+	*x.activeID, *x.statusHref = row.ID, status.StatusHref
 	run := func() error {
 		turn, stop := f.env.operatorContext(activationTestBudget)
 		defer stop()
@@ -269,7 +306,7 @@
 		before := serviceFileHash(f.creds)
 		err := run()
 		_, remoteWrite := os.Lstat(trace)
-		if !errors.Is(err, want) || before != serviceFileHash(f.creds) || checks+outcomes != 0 ||
+		if !errors.Is(err, want) || before != serviceFileHash(f.creds) || *checks+*outcomes != 0 ||
 			!errors.Is(remoteWrite, os.ErrNotExist) || finishRefusal(err) != want.Error() {
 			t.Fatalf("%s changed evidence or lost the remedy before claim: %v", name, err)
 		}
@@ -295,9 +332,9 @@
 	f.health.DegradedEpisodes = []string{start.Episode}
 	refuse("degraded health", errOperatorFinishEligibility)
 	f.health = originalHealth
-	reportDown = true
+	*reportDown = true
 	refuse("report unavailable", errOperatorFinishEligibility)
-	reportDown = false
+	*reportDown = false
 	if err := os.Remove(change); err != nil {
 		t.Fatal(err)
 	}
@@ -345,10 +382,10 @@
 	refuse("expired session", errOperatorFinishEligibility)
 	f.exec(t, "UPDATE session_credentials SET expires_at=? WHERE episode_id=?", f.self.ExpiresAt, start.Episode)
 
-	probe := finishRechecks{f: f, start: start, report: &rep, row: row, sign: func(msg []byte) []byte { return key.Sign(approval.OperatorActionNamespace, msg) },
+	probe := finishRechecks{f: f, start: start, report: x.rep, row: row, sign: func(msg []byte) []byte { return key.Sign(approval.OperatorActionNamespace, msg) },
 		run: run, bare: bare, trace: trace, change: change, effectTrace: effectTrace, startWire: startWire,
-		checks: &checks, outcomes: &outcomes, malformed: &reportMalformed, fetched: &reportFetched, request: request,
-		objects: &objects, objectReads: &objectReads, proxied: proxied,
+		checks: checks, outcomes: outcomes, malformed: x.reportMalformed, fetched: x.reportFetched, request: request,
+		objects: x.objects, objectReads: x.objectReads, proxied: x.proxied,
 		signVerb: func(msg []byte) []byte { return key.Sign(approval.VerbNamespace, msg) }}
 	probe.inputs(t)
 	probe.catalogue(t)
@@ -362,8 +399,8 @@
 	j, err := f.db.ReadOperatorFinishJournal(ctx, operatorPreparationCAS(row))
 	head, headErr := worktree.Output(ctx, repo.git, []string{"-C", f.path(), "rev-parse", "HEAD"})
 	if err != nil || headErr != nil || j.Commit.SHA != strings.TrimSpace(head) || j.Commit.State != store.OperatorLocalCommitDone ||
-		row.V3ID != "" || checks != 1 || outcomes != 1 || len(j.Checks) != 1 || j.Checks[0].Result != "passed" {
-		t.Fatalf("local hand-off: %+v %v head %v, checks %d, outcomes %d", j, err, headErr, checks, outcomes)
+		row.V3ID != "" || *checks != 1 || *outcomes != 1 || len(j.Checks) != 1 || j.Checks[0].Result != "passed" {
+		t.Fatalf("local hand-off: %+v %v head %v, checks %d, outcomes %d", j, err, headErr, *checks, *outcomes)
 	}
 	request("GET", status.StatusHref, nil, &status)
 	if row.Owner != f.h.Owner.Nonce || row.Generation == 0 || status.LocalCommit != j.Commit.SHA || len(status.Checks) != 1 ||
@@ -436,8 +473,8 @@
 		request("GET", status.StatusHref, nil, &status)
 		return status.Reason
 	})
-	if checks != 1 || outcomes != 1 {
-		t.Fatalf("durable local hand-off replayed: checks %d, outcomes %d", checks, outcomes)
+	if *checks != 1 || *outcomes != 1 {
+		t.Fatalf("durable local hand-off replayed: checks %d, outcomes %d", *checks, *outcomes)
 	}
 }
 
--- a/docs/QUICKSTART.md
+++ b/docs/QUICKSTART.md
@@ -2191,6 +2191,7 @@
 The fake Git tools read a bare local repository. With a stopped launch and
 one World-attributed worktree change, enter this fixture command in the bar.
 
+<!-- operator-finish-browser-fixture -->
 ```text
 episode finish ep --preset p
 ```
````

### M2 — C-01's finish-panel form, QUICKSTART, J56 and J49

````diff M2
--- a/cmd/ailang-worldd/operator_finish_chrome_test.go
+++ b/cmd/ailang-worldd/operator_finish_chrome_test.go
@@ -17,6 +17,7 @@
 	"net/url"
 	"os"
 	"path/filepath"
+	"strconv"
 	"strings"
 	"testing"
 	"time"
@@ -74,6 +75,25 @@
 	if !present || !lineOK || line != "episode finish "+start.Episode+" --preset "+start.Preset.Name {
 		t.Fatalf("QUICKSTART's finish line %q is not the fixture's", line)
 	}
+	// S10e: the second gesture's walkthrough, its controls by the names QUICKSTART prints, and the
+	// verified line as printed (only COMMIT-SHA and REQUEST-ID substituted).
+	walk, printed, walkOK := strings.Cut(string(doc), "<!-- operator-finish-browser-verified-fixture -->\n```text\n")
+	printed, _, printedOK := strings.Cut(printed, "\n```")
+	walk = strings.Join(strings.Fields(walk[max(0, strings.LastIndex(walk, "In the browser, both key gestures")):]), " ")
+	names := map[string]string{"Request approval": "operator-request", "Confirm with passkey": "operator-key",
+		"Refresh status": "operator-refresh", "Confirm the pull request with your key": "operator-confirm", "Approve with your passkey": "go"}
+	for name := range names {
+		if !strings.Contains(walk, "**"+name+"**") {
+			t.Fatalf("QUICKSTART's browser finish does not name %q", name)
+		}
+	}
+	if !walkOK || !printedOK || !strings.Contains(walk, "TestOperatorFinishWalkthroughInChrome") || !strings.Contains(walk, "**Approval recorded**") {
+		t.Fatal("QUICKSTART lost the browser finish walkthrough")
+	}
+	named := func(name string) {
+		t.Helper()
+		wait(fmt.Sprintf(`document.getElementById(%q)?.textContent===%q`, names[name], name))
+	}
 
 	// The review exists on the real daemon before the browser asks for it. The first review on a
 	// freshly built test binary took longer than one browser step on this rig (> 10 s, once > 30 s,
@@ -103,8 +123,32 @@
 		t.Fatalf("the finish review never showed in the browser: %v\n%s", err, page)
 	}
 	counts([4]int{0, 0, 0, 1})
-	// The review's request and the durable card: the first key gesture.
+	// judge-447 C-01, the on-page finish-panel form: a newer Enter that only says leaves the finish
+	// panel on the page (it has no task field), and its stale Request approval posts nothing.
+	enter("c01-nowhere")
+	wait(`document.getElementById('hmsg').textContent!=='' && document.querySelector('#verb .verb-head')?.textContent==='Review ` + start.Episode + `' &&
+   Boolean(document.getElementById('operator-request')) && location.pathname==='/surface'`)
+	var page, said string
+	b.do(t, &page, "waitFor", map[string]any{"expression": `(window.__c01at=Date.now(), String(performance.timeOrigin))`})
 	tap("operator-request")
+	// Read 1.5 s after the tap on the same document; a navigation is reported, never waited out.
+	b.do(t, &said, "waitFor", map[string]any{"expression": `(() => {
+  if (String(performance.timeOrigin) !== ` + strconv.Quote(page) + ` || window.__c01at === undefined) return 'navigated to ' + location.pathname;
+  if (Date.now() - window.__c01at < 1500) return false;
+  return JSON.stringify({posts: window.__posts, path: location.pathname, draft: sessionStorage.getItem('world.operator-request.v1')});
+ })()`, "ms": 10000})
+	if said != `{"posts":0,"path":"/surface","draft":null}` {
+		t.Fatalf("C-01: a stale finish panel acted after a newer Enter: %s", said)
+	}
+	counts([4]int{0, 0, 0, 1})
+
+	// The review again, its request, and the durable card: the first key gesture.
+	wait(`(document.getElementById('verb').dataset.stale='c01', true)`)
+	enter(line)
+	b.do(t, nil, "waitFor", map[string]any{"ms": 30000, "expression": `!document.getElementById('verb')?.dataset.stale &&
+   document.getElementById('operator-request')?.textContent==='Request approval' && document.querySelector('#verb .verb-head')?.textContent==='Review ` + start.Episode + `'`})
+	named("Request approval")
+	tap("operator-request")
 	wait(`location.pathname.startsWith('/surface/operator-actions/oa-') && document.getElementById('operator-key')?.disabled===false &&
    !document.getElementById('operator-key').hidden && document.getElementById('operator-state').textContent==='requested'`)
 	if err := b.call(nil, "waitFor", map[string]any{"expression": `document.getElementById('operator-confirm').hidden===true &&
@@ -120,6 +164,7 @@
 	b.do(t, &path, "waitFor", map[string]any{"expression": `location.pathname`})
 	id := strings.TrimPrefix(path, "/surface/operator-actions/")
 	*x.activeID, *x.statusHref = id, path+"/status.json"
+	named("Confirm with passkey")
 	tap("operator-key")
 	wait(`document.getElementById('operator-answer')?.textContent==='Confirmed by webauthn:fixture-sol'`)
 	counts([4]int{1, 0, 0, 2})
@@ -172,6 +217,7 @@
 	// The card's confirm link, read on the action card in Chrome after Refresh status.
 	refreshed := func(link bool, reason string) {
 		t.Helper()
+		named("Refresh status")
 		tap("operator-refresh")
 		js := `document.getElementById('operator-progress').textContent.includes(` + fmt.Sprintf("%q", reason) + `) && document.getElementById('operator-confirm').hidden===false && document.getElementById('operator-confirm').getAttribute('href')===` + fmt.Sprintf("%q", confirmPath)
 		if !link {
@@ -204,8 +250,10 @@
 
 	// The second key gesture: the link tapped, the V3 card confirmed by the virtual authenticator.
 	b.do(t, nil, "waitFor", map[string]any{"expression": `(window.__gets=[], true)`})
+	named("Confirm the pull request with your key")
 	tap("operator-confirm")
 	wait(`location.pathname===` + fmt.Sprintf("%q", confirmPath) + ` && document.body.dataset.state === 'ready' && !document.getElementById('go').hidden`)
+	named("Approve with your passkey")
 	tap("go")
 	var v confirmView
 	b.do(t, &v, "waitFor", map[string]any{"ms": 30000, "expression": `document.body.dataset.state === 'closed' && { state: document.body.dataset.state,
@@ -234,7 +282,7 @@
 		t.Fatalf("read-back turn: %v", err)
 	}
 	counts([4]int{1, 1, 1, 3})
-	verified := "Local commit " + card.SHA + " retained; PR confirmation " + card.Request + " verified; the push is admitted, and the runner does not push yet"
+	verified := strings.NewReplacer("COMMIT-SHA", card.SHA, "REQUEST-ID", card.Request).Replace(printed)
 	open(path)
 	wait(`document.getElementById('operator-state')?.textContent==='awaiting-pr-confirmation'`)
 	refreshed(false, verified)
--- a/cmd/ailang-worldd/operator_finish_readback_test.go
+++ b/cmd/ailang-worldd/operator_finish_readback_test.go
@@ -12,6 +12,7 @@
 	"encoding/json"
 	"errors"
 	"fmt"
+	"net/http"
 	"os"
 	"slices"
 	"strings"
@@ -124,8 +125,33 @@
 			{"GET", "/v1/objects/" + card.Digest, false}, {"GET", "/v1/objects/", false}, {"GET", "/v1/objects/by-semantic-id/x", false}} {
 			if p.proxied(c.method, c.path) != c.want {
 				t.Fatalf("object proxy %s %s: want %v", c.method, c.path, c.want)
+			}
+		}
+	})
+	// S10e (judge-455 J56): the narrowing holds at the fake daemon's use site too. With only the
+	// decision named, a GET of the request object reaches the default arm's refusal, unread.
+	t.Run("readback/objects-use-site", func(t *testing.T) {
+		named, reads := *p.objects, len(*p.objectReads)
+		*p.objects, *p.capture, *p.refused = named[:1], true, nil
+		defer func() { *p.objects, *p.capture, *p.refused = named, false, nil }()
+		c := finishClient("")
+		for _, method := range []string{http.MethodGet, http.MethodPost} {
+			req, err := http.NewRequest(method, c.base+named[1], nil)
+			if err != nil {
+				t.Fatal(err)
 			}
+			res, err := c.http.Do(req)
+			if err != nil {
+				t.Fatal(err)
+			}
+			_ = res.Body.Close()
+			if res.StatusCode != http.StatusBadRequest {
+				t.Fatalf("%s %s through the fake daemon: %d, want the default arm's refusal", method, named[1], res.StatusCode)
+			}
 		}
+		if want := []string{"GET " + named[1], "POST " + named[1]}; !slices.Equal(*p.refused, want) || len(*p.objectReads) != reads {
+			t.Fatalf("refused %v, want %v; object reads %v", *p.refused, want, *p.objectReads)
+		}
 	})
 	// S10d: a consumed card has no confirm link.
 	p.linkRow(t, "consumed", row, func() string { return "" }, nothing)
--- a/cmd/ailang-worldd/operator_finish_route_test.go
+++ b/cmd/ailang-worldd/operator_finish_route_test.go
@@ -123,7 +123,8 @@
 	// S10d (judge-454 N4): only a GET of the exact world objects the read-back names (the linked
 	// card's decision and its request) is read from the real daemon; every other method or object
 	// path still reaches the default arm's failure. objectReads records each proxied read.
-	var objects, objectReads []string
+	var objects, objectReads, refused []string
+	capture := false // S10e (judge-455 J56): a row asks the default arm to record, not fail
 	proxied := func(method, path string) bool { return method == http.MethodGet && slices.Contains(objects, path) }
 	original := finishClient
 	t.Cleanup(func() { finishClient = original })
@@ -193,7 +194,11 @@
 				outcomes++
 				_ = json.NewEncoder(w).Encode(map[string]string{"selectedHead": commit.NextWorld.Ref})
 			default:
-				t.Errorf("unexpected remote, V3 or finish-record operation: %s %s", r.Method, r.URL.Path)
+				if capture {
+					refused = append(refused, r.Method+" "+r.URL.Path)
+				} else {
+					t.Errorf("unexpected remote, V3 or finish-record operation: %s %s", r.Method, r.URL.Path)
+				}
 				w.WriteHeader(http.StatusBadRequest)
 			}
 		})
@@ -213,29 +218,31 @@
 	return &finishRoute{f: f, ctx: ctx, start: start, filename: filename, change: change, repo: repo, bare: bare, remoteHead: remoteHead,
 		trace: trace, effectTrace: effectTrace, log: log, srv: srv, request: request, rep: &rep, checks: &checks, outcomes: &outcomes,
 		activeID: &activeID, statusHref: &statusHref, reportDown: &reportDown, reportMalformed: &reportMalformed,
-		reportFetched: &reportFetched, objects: &objects, objectReads: &objectReads, proxied: proxied, raw: raw}
+		reportFetched: &reportFetched, objects: &objects, objectReads: &objectReads, proxied: proxied, raw: raw,
+		capture: &capture, refused: &refused}
 }
 
 // finishRoute is newFinishRoute's rig; the pointers are the fake daemon's own state.
 type finishRoute struct {
-	f                           *operatorLaunchRig
-	ctx                         context.Context
-	start                       *store.EpisodeStart
-	filename, change            string
-	repo                        episodeFixture
-	bare, remoteHead, trace     string
-	effectTrace                 string
-	log                         *syncBuffer
-	srv                         *httptest.Server
-	request                     func(method, path string, input any, out any) string
-	rep                         *daemon.EpisodeReport
-	checks, outcomes            *int
-	activeID, statusHref        *string
-	reportDown, reportMalformed *bool
-	reportFetched               *func()
-	objects, objectReads        *[]string
-	proxied                     func(method, path string) bool
-	raw                         []byte
+	f                             *operatorLaunchRig
+	ctx                           context.Context
+	start                         *store.EpisodeStart
+	filename, change              string
+	repo                          episodeFixture
+	bare, remoteHead, trace       string
+	effectTrace                   string
+	log                           *syncBuffer
+	srv                           *httptest.Server
+	request                       func(method, path string, input any, out any) string
+	rep                           *daemon.EpisodeReport
+	checks, outcomes              *int
+	activeID, statusHref          *string
+	reportDown, reportMalformed   *bool
+	reportFetched                 *func()
+	objects, objectReads, refused *[]string
+	proxied                       func(method, path string) bool
+	raw                           []byte
+	capture                       *bool
 }
 
 func TestOperatorFinishRouteWorker(t *testing.T) {
@@ -385,7 +392,7 @@
 	probe := finishRechecks{f: f, start: start, report: x.rep, row: row, sign: func(msg []byte) []byte { return key.Sign(approval.OperatorActionNamespace, msg) },
 		run: run, bare: bare, trace: trace, change: change, effectTrace: effectTrace, startWire: startWire,
 		checks: checks, outcomes: outcomes, malformed: x.reportMalformed, fetched: x.reportFetched, request: request,
-		objects: x.objects, objectReads: x.objectReads, proxied: x.proxied,
+		objects: x.objects, objectReads: x.objectReads, proxied: x.proxied, capture: x.capture, refused: x.refused,
 		signVerb: func(msg []byte) []byte { return key.Sign(approval.VerbNamespace, msg) }}
 	probe.inputs(t)
 	probe.catalogue(t)
@@ -492,6 +499,8 @@
 	fetched                          *func()
 	objects, objectReads             *[]string
 	proxied                          func(method, path string) bool
+	capture                          *bool
+	refused                          *[]string
 	request                          func(method, path string, input any, out any) string
 	signVerb                         func([]byte) []byte
 }
--- a/docs/QUICKSTART.md
+++ b/docs/QUICKSTART.md
@@ -2247,7 +2247,25 @@
 On its next turn the runner marks the action `expired` at the card's own expiry
 and releases the episode, so a fresh `episode finish` review can be requested.
 The commit, the card and its receipts are kept.
+
+In the browser, both key gestures happen on World pages. `TestOperatorFinishWalkthroughInChrome`
+runs this walkthrough on the fixture with a virtual passkey and the runner's turns. Enter the line
+above in the bar and choose **Request approval**. On the action card, choose **Confirm with
+passkey**; that is the first key gesture. After the runner commits and issues the card, choose
+**Refresh status**. The action card shows the issued line and the **Confirm the pull request with
+your key** link. Choose the link. On the confirmation card that opens, choose **Approve with your
+passkey**; that is the second key gesture. The card shows **Approval recorded**. Reopen the action
+card after the runner's next turn and choose **Refresh status**. The card prints the following, and
+the link is gone:
 
+<!-- operator-finish-browser-verified-fixture -->
+```text
+Local commit COMMIT-SHA retained; PR confirmation REQUEST-ID verified; the push is admitted, and the runner does not push yet
+```
+
+If you choose **Refresh status** at or after the card's expiry instead, the link is gone and the
+action card prints the expired line above.
+
 If the runner process
 restarts after the commit or before the request is stored, the new runner
 issues the card, or stores the same frozen request again while it is still
--- a/host/surfacepage/operator_test.go
+++ b/host/surfacepage/operator_test.go
@@ -165,7 +165,7 @@
 assert.equal(statusFor(s,p).confirmHref,'');
 for (const bad of [v+'x','x'+v,v+'\n','x\n'+v,v+'\nx',v.toUpperCase(),'/surface/confirm/vr-0123456789ABCDEF',v.slice(0,-1),v+'0',
   '/surface/confirm/vr-0123456789abcdeg','/surface/confirm/xr-0123456789abcdef','/surface/confirm/0123456789abcdef','/surface/confirm/vr-',
-  v+'?x',v+'#x',v+'/','//localhost'+v,'https://localhost:7644'+v,'http://user@localhost'+v,'/surface/confirm/../confirm/vr-0123456789abcdef',
+  v+'?x',v+'#x',v+'/','/'+v,'//localhost'+v,'https://localhost:7644'+v,'http://user@localhost'+v,'/surface/confirm/../confirm/vr-0123456789abcdef',
   '/surface/confirmations/vr-0123456789abcdef',p+'/confirm',h,{toString:()=>v},[v],1,null])
   assert.equal(statusFor({...s,confirmHref:bad},p).confirmHref,'',JSON.stringify(bad));
 for (const episode of ['A', '_a', '-a', 'a_b', '', 'a'.repeat(65), 'a\n','!a','!\na']) assert.equal(statusFor({...s,episode},p),null);
````

