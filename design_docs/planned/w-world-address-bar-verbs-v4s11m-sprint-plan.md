# Sprint S11m — row 243, address-bar verbs V4

Iteration 471. Planner `agent-tool opus fail-closed:env-pin` (Agent-tool sub-agent, not sandboxed: loopback,
`node` and headless Chrome ran here). Executor `claude:claude-haiku-5-5`. Design
`design_docs/planned/w-world-address-bar-verbs-v4.md` (quorum r2 PROCEED 3/3, 2026-11-18), not reopened. Scope is
S11l §8 plus judge-470's three additions ("S11m must carry", `evaluator-r2.md:54–55`). **Test only.**

## 0. Scope and outcome

**Outcome A.** Three milestones, each a cumulative test-only diff against B:

| M | Title | Kills / proves |
|---|---|---|
| M1 | Judge-470 survivors | `j-numstat-name-field1`, `j-claim-readiness-any`, `j-liveRunner-nonce-only`, `j-live-connected-only`, `j-lateReply-guard-off`, `j-focus-guard-off`: each reproduced SURVIVED at B on the judge's named test, each KILLED at a new named subtest |
| M2 | Chrome-row pins | (a) `r2-pr-match-sha-ignored` reproduced; KILLED at B by two existing non-Chrome rows, so no duplicate row (§1.5 P2). (b) A World-evidence oracle derived from the commit the runner POSTed, with a mutant (`own-outcome-run2`) it kills |
| M3 | Shared Chrome driver HOME reach | Measured: with the inherited HOME empty, the B driver stalls 120 s (keychain-dependent storage) and a forced budget expiry leaves Chrome's helpers writing into the profile. Test-only driver fix (`--use-mock-keychain`, own HOME, own process group, group reap with drain) and `TestPasskeyBrowserConfinement` |

Production Go/JS diff: **empty** (§1.4). No `.ail`, law, schema, state or operator-action change.

## 1. Measurements

### 1.1 Base and provenance

| Item | Reading |
|---|---|
| Worktree | `/Users/voightkampff/.ailang-slots/ailang-world/world/exec-1`, branch `sprint/world-iter471-row243-v4s11m`, B = `42dbcaad55d7dcad5ee237a6e427c2b670e7ad44` (record PR #791, S11l merged as PR #790). Planning wrote only the two plan files; no git writes. |
| Inputs read | S11l plan §1/§5/§7/§8/Appendix P; judge-470 `evaluator-r2.md` (whole); judge harness `own.sh`, `r2/own.sh`, `mut.py`, `r2/mut2.py`, `mutants.ledger`, `mutants.r2.ledger` (read-only). |
| Scratch | `$HOME/.ailang/state/world-iter471/plan-scratch/` (`$S`). Stage trees `$S/st-M1`, `$S/st-M2`, `$S/st-M3` are `git archive B` exports with cumulative changes; `$S/base` is a pristine export (never mutated); `$S/rt-base-a`, `$S/rt-base-b`, `$S/rt-base-c` are pristine exports used for base-side mutants, base Chrome, race and stem readings (every mutant edit restored and hash-checked by `mut.py`). |
| Env (every Go run) | `$S/tools/env.sh` (§6): pinned `AILANG_BIN`/`WORLD_PKG_AILANG_BIN` v0.64.1, `WORLD_TOOL_AILANG_BIN`, `WORLD_REQUIRE_SSH_KEYGEN=1`, `WORLD_EXEC_NODE=/opt/homebrew/bin/node`, fresh `AILANG_STATE_DIR`/`AILANG_CACHE_DIR` per run, `GOFLAGS`/tokens unset, `TMPDIR` unset, every run bounded by `$STATE/bounded.py`. |
| Controller baseline | `$STATE/base/legs.txt` at planning: store, surfacepage, lawratchet, verifygate, broker plain legs 0 fails; cmd-plain 11 fails (row-271 e2e), daemon-plain 4 fails. `baseline.both.done` present: BOTH_DONE 42dbcaad. |

### 1.2 Size and cut

`git diff -M --numstat B HEAD -- cmd host docs app design_docs/sketches` equivalent (no renames; computed by `mkpatch.py` over the changed list, base export vs stage):

| M | Files | + | − | Cumulative changed | Increment |
|---|---:|---:|---:|---:|---:|
| M1 | 4 | 130 | 0 | 130 | 130 |
| M2 | 6 | 152 | 1 | 153 | 23 |
| M3 | 9 | 290 | 6 | 296 | 143 |

````text numstat-M1
28	0	cmd/ailang-worldd/operator_finish_tree_test.go
12	0	cmd/ailang-worldd/operator_runner_process_test.go
6	0	host/store/operator_cas_test.go
84	0	host/surfacepage/operator_test.go
TOTAL	130	0	130
````

````text numstat-M2
4	1	cmd/ailang-worldd/operator_finish_route_test.go
28	0	cmd/ailang-worldd/operator_finish_tree_test.go
12	0	cmd/ailang-worldd/operator_runner_process_test.go
18	0	cmd/ailang-worldd/operator_start_finish_chrome_test.go
6	0	host/store/operator_cas_test.go
84	0	host/surfacepage/operator_test.go
TOTAL	152	1	153
````

````text numstat-M3
4	1	cmd/ailang-worldd/operator_finish_route_test.go
28	0	cmd/ailang-worldd/operator_finish_tree_test.go
12	0	cmd/ailang-worldd/operator_runner_process_test.go
18	0	cmd/ailang-worldd/operator_start_finish_chrome_test.go
108	0	cmd/ailang-worldd/passkey_page_driver_confine_darwin_test.go
20	3	cmd/ailang-worldd/passkey_page_driver_test.go
10	2	cmd/ailang-worldd/testdata/passkey_cdp.mjs
6	0	host/store/operator_cas_test.go
84	0	host/surfacepage/operator_test.go
TOTAL	290	6	296
````

All three fit the 1,400-line cap. Cut order if the controller must cut: M3, then M2 (suffix). M1 is required.

### 1.3 Race budgets and timings

Added `-race` time is measured by `$S/tools/race.sh` (§6) as three alternating base/stage readings of the touched rows per
package in the CI shape (no `WORLD_CHROME`, so Chrome rows skip exactly as in CI); the decision uses the minimum per side.
`host/daemon` has no touched file (added time 0 by construction; budget 10 s).

````text race-readings
RACE cmd/ailang-worldd 1 base pkgsecs=8.230 rc=0 load=[8.92 12.93 13.78]
RACE host/store 1 base pkgsecs=1.590 rc=0 load=[8.37 12.75 13.71]
RACE host/surfacepage 1 base pkgsecs=1.636 rc=0 load=[8.37 12.75 13.71]
RACE cmd/ailang-worldd 1 stage pkgsecs=10.299 rc=0 load=[9.03 12.55 13.61]
RACE host/store 1 stage pkgsecs=1.616 rc=0 load=[9.35 12.56 13.60]
RACE host/surfacepage 1 stage pkgsecs=2.275 rc=0 load=[9.35 12.56 13.60]
RACE cmd/ailang-worldd 2 stage pkgsecs=14.282 rc=0 load=[8.77 12.27 13.48]
RACE host/store 2 stage pkgsecs=2.135 rc=0 load=[9.03 12.26 13.47]
RACE host/surfacepage 2 stage pkgsecs=2.799 rc=0 load=[8.95 12.19 13.44]
RACE cmd/ailang-worldd 2 base pkgsecs=11.454 rc=0 load=[8.26 11.94 13.34]
RACE host/store 2 base pkgsecs=2.671 rc=0 load=[7.92 11.81 13.28]
RACE host/surfacepage 2 base pkgsecs=2.894 rc=0 load=[7.44 11.64 13.21]
RACE cmd/ailang-worldd 3 base pkgsecs=11.963 rc=0 load=[7.89 11.59 13.18]
RACE host/store 3 base pkgsecs=1.915 rc=0 load=[8.22 11.60 13.17]
RACE host/surfacepage 3 base pkgsecs=2.467 rc=0 load=[8.52 11.60 13.16]
RACE cmd/ailang-worldd 3 stage pkgsecs=16.772 rc=0 load=[10.85 11.95 13.26]
RACE host/store 3 stage pkgsecs=1.573 rc=0 load=[11.27 12.02 13.27]
RACE host/surfacepage 3 stage pkgsecs=2.214 rc=0 load=[10.92 11.94 13.24]
RACE_DELTA cmd/ailang-worldd min_base=8.230 min_stage=10.299 delta=+2.069
RACE_DELTA host/store min_base=1.590 min_stage=1.573 delta=-0.017
RACE_DELTA host/surfacepage min_base=1.636 min_stage=2.214 delta=+0.578
RACE_DONE
````

Verdict on the minima: `cmd/ailang-worldd` +2.07 s (budget 12 s), `host/daemon` 0 s (budget 10 s), `host/store` −0.02 s,
`host/surfacepage` +0.58 s (two node scripts; no budget named). Within budget.

The first CI-shape `-race` reading found a defect in the planner's own new test (not production): without `WORLD_CHROME`
the driver subtests skip, and `forced-expiry-reaps-tree` then failed its "0 of 0 processes" check
(`race-v1` below). Both confinement subtests now skip, counted, when their driver subtest did not start; with
`WORLD_REQUIRE_PASSKEY_BROWSER=1` and no Chrome they FAIL; with Chrome they PASS 3/3 (≈2 s). The readings above are
from the fixed stage.

````text race-v1-cmd-stage
RACE cmd/ailang-worldd 1 base pkgsecs=7.210 rc=0 load=[15.79 19.48 14.57]
RACE cmd/ailang-worldd 1 stage pkgsecs=NA rc=1 load=[12.94 18.24 14.34]
RACE cmd/ailang-worldd 2 stage pkgsecs=NA rc=1 load=[12.39 17.71 14.26]
RACE cmd/ailang-worldd 2 base pkgsecs=10.443 rc=0 load=[11.70 17.29 14.17]
RACE cmd/ailang-worldd 3 base pkgsecs=12.076 rc=0 load=[17.29 18.23 14.60]
RACE cmd/ailang-worldd 3 stage pkgsecs=NA rc=1 load=[21.23 19.08 14.99]
        passkey_page_driver_confine_darwin_test.go:97: forced expiry left 0 of 0 Chrome processes running: []
````

CI never runs a Chrome row: `grep -rn WORLD_CHROME .github/` = 0 lines, positive control `grep -c 'go test' .github/workflows/ci.yml` = 10.
`TestPasskeyBrowserConfinement` is a counted skip without `WORLD_CHROME` (`startPasskeyBrowser` first statement) and is
darwin-only (`_darwin_test.go`); `GOOS=linux go vet` of the package is clean.

### 1.4 Production diff

Every changed path is a `_test.go` file or `cmd/ailang-worldd/testdata/passkey_cdp.mjs` (test data, read only by
`startPasskeyBrowser`). `host/surfacepage/app/app.js` and every non-test `.go` file are byte-identical to B:

````text production-diff
M1 changed=4 non-_test.go=[]
M2 changed=6 non-_test.go=[]
M3 changed=9 non-_test.go=['cmd/ailang-worldd/testdata/passkey_cdp.mjs']
diff -rq base st-M3 | grep -v _test.go:
Files base/cmd/ailang-worldd/testdata/passkey_cdp.mjs and st-M3/cmd/ailang-worldd/testdata/passkey_cdp.mjs differ
app.js-identical
````

No new production subprocess site, context root or test-hook field: the broker subprocess census and
`TestSessionRootBudgets` pass on the final stage (§4), and `TestProductionContextRoots` (in `host/store`, see §1.5 P4)
passes inside whole `host/store`.

### 1.5 Premises checked (first, before any row)

| # | Premise (directive) | Reading |
|---|---|---|
| P1 | Each judge survivor still SURVIVES its named test at B (rule 3d) | TRUE for all six. Reproduced with the judge's exact edits (`own.sh`) on `$S/rt-base-a`: see `repro-ledger` below. |
| P2 | `r2-pr-match-sha-ignored` survives "because the fixture SHA always matches" and needs a new row | **Partly false.** True of the Chrome row only (`episode_finish_dispatch.go:183` clause removed: Chrome row SURVIVED at B). At B the same edit is KILLED by `TestFinishProductionGHIdentity/wrong-oid` (`episode_finish_dispatch_test.go:65`) and by `TestOperatorFinishRouteWorker/pr/mismatch` (`operator_finish_remote_test.go:238–239`: refusal `errOperatorFinishPRUncertain` with unchanged snapshot and reads `pr list\n`; the same fixture also serves `pr/lost-mismatch`, `:410–411`, after a lost create reply). Both go through the production `ViewPR`/`matches` path. A duplicate row would add nothing; M2(a) is closed by the ledger, not by a new row. |
| P3 | `j-claim-readiness-any` survives | TRUE on the judge's named cmd test. But at B it is already KILLED by `host/store` `TestOperatorClaimBeforeExpiry/readiness` (`operator_cas_test.go:37,46–49`, readiness `'none'`). M1 still adds `mismatched_readiness` (a live owner whose readiness is the *other valid kind*, `'finish'` for a start action), which kills the sharper `readiness <> 'none'` edit that the `'none'` row lets survive (`own-claim-readiness-not-none`). |
| P4 | `cmd -run '^(TestSessionRootBudgets\|TestProductionContextRoots)$'` | **Half vacuous.** `TestProductionContextRoots` is in `host/store/context_roots_test.go:146`, not in `cmd`; the cmd selector runs only `TestSessionRootBudgets`. The guard keeps the directive's selector (it PASSes `TestSessionRootBudgets` by name) and whole `host/store` covers `TestProductionContextRoots`. |
| P5 | The host/daemon Chrome tests share the driver | **False.** `host/daemon` Chrome tests (`surface_follow_chrome_test.go`, `surface_live_chrome_test.go`, `workbench_live_chrome_test.go`) start Chrome through `startWorkbenchChrome` (`workbench_live_chrome_test.go:59–84`), not `passkey_cdp.mjs`. Its comment (`:76–79`) records the same symptom M3 measures ("relocated HOME never loads its URL"). M3 does not touch it (no file in `host/daemon` changes); §8 carries it. |
| P6 | `j-liveRunner-nonce-only`: same nonce with a different generation is reachable | TRUE. `PutOperatorHeartbeat` with `Owner.Generation == 0` (`host/store/operator_runner.go:51–59`) bumps the generation for *any* owner nonce, the same nonce included, so a runner re-registering with its old nonce holds a new generation. The killing row uses the live heartbeat's nonce with the previous generation. |
| P7 | Chrome stalls with an empty HOME (iteration-470 memory, judge's `r2-home-first-must-die`) | TRUE and explained (M3): without `--use-mock-keychain`, Chrome's storage key lives in the keychain under HOME. Probe (`$S/homeprobe/probe.mjs`): empty HOME, real flags → `localStorage` "Access is denied for this document"; empty HOME + `--use-mock-keychain` → storage and cookies work; in both, **0 files** were created under the empty HOME. With the inherited (real) HOME every B Chrome test therefore reaches the real login keychain. |

````text repro-ledger
BASE JUDGE j-numstat-name-field1 ^TestOperatorFinishMalformedNumstat$ SURVIVED
BASE JUDGE r2-pr-match-sha-ignored@chrome ^TestOperatorStartToPRInChrome$ SURVIVED
BASE JUDGE r2-pr-match-sha-ignored@identity ^TestFinishProductionGHIdentity$ KILLED
BASE JUDGE j-claim-readiness-any ^TestOperatorRunnerProcessHandoff$/^after-exit$ SURVIVED
BASE JUDGE j-claim-readiness-any@store ^TestOperatorClaimBeforeExpiry$ KILLED
BASE JUDGE r2-pr-match-sha-ignored@route ^TestOperatorFinishReadyRoute$ SURVIVED
BASE JUDGE j-liveRunner-nonce-only ^TestOperatorRunnerProcessHandoff$/^after-kill$ SURVIVED
BASE JUDGE j-live-connected-only ^TestOperatorReviewDetachedLiveness$ SURVIVED
BASE JUDGE j-lateReply-guard-off ^TestOperatorReviewDetachedLiveness$ SURVIVED
BASE JUDGE j-focus-guard-off ^TestOperatorReviewDetachedLiveness$ SURVIVED
BASE JUDGE r2-pr-match-sha-ignored@routeworker ^TestOperatorFinishRouteWorker$ KILLED
````

## 2. Milestones and gates

### M1 — judge-470 survivors (4 files, all `_test.go`)

| Survivor (judge id, edit) | New named row (`-run`-selectable) | Refusal class and unchanged state asserted |
|---|---|---|
| `j-numstat-name-field1`: `operator_finish_tree.go:215` `fields[2]`→`fields[1]` | `TestOperatorFinishMalformedNumstat/third-field-is-path` | Positive row (the edit makes a wrong path, not a refusal): a git wrapper rewrites only the real record's deletions field to `7` (fixture-checked: `…\t7\ta.go\x00`); the snapshot must equal the plain snapshot, which must contain `a.go` with the digest of `tracked change\n`; fingerprint of credentials/World/git admin files and the bare remote's refs unchanged; zero seam calls, records, checks, outcomes. |
| `j-claim-readiness-any`: `operator_cas.go:144` | `TestOperatorClaimBeforeExpiry/mismatched_readiness` | `ErrOperatorRunner`; the action stays `confirmed`, no owner, generation unchanged, 1 action 1 step (`operatorCounts`). Live owner: fresh `seen_at`, right generation and nonce, readiness `'finish'` for a start action. |
| `j-liveRunner-nonce-only`: `operator_finish_card.go:142` | `TestOperatorRunnerProcessHandoff/{after-exit,after-kill}/same-nonce-other-generation` | Child process answers `stale-runner` (`store.ErrOperatorRunner`) for the live nonce with the superseded generation; `allState` (git, refs, gh absence, credentials file hash, counts) unchanged. Equivalence was NOT claimed (P6). |
| `j-live-connected-only`: `app.js:4359` | `TestOperatorReviewDetachedLiveness/connected-and-superseded` | A panel still connected whose bar turn moved on: 0 storage writes, 0 POSTs, 0 navigations, 0 focus calls; live control in the same script: 1 write, 1 POST, 1 focus. |
| `j-lateReply-guard-off` (`if (!live()) return;`) and `j-focus-guard-off` (`if (live()) …focus()`) | `TestOperatorReviewDetachedLiveness/closed-before-lost-reply` | Click on a live panel, close it, then the POST rejects. `operatorRequestControl.submit`'s second `current` check (`app.js:1996`) covers a *reply* but its `catch` (`:2004–2005`) returns the error unconditionally, so on a lost reply the click handler's two guards are the only defence. Asserted: status line text stays `''`, no focus call, 1 POST, 0 navigations, reconnect draft retained. Live control: the status line shows "Request outcome unavailable…" and focus goes to `operator-request`. Each guard is a separate named mutant and each is KILLED here; `j-lateReply-guard-off` still SURVIVES `closed-current-after-post` (the reply path), which is why that row could not kill it. |

### M2 — Chrome-row pins (2 files, `_test.go`)

- (a) PR identity: no new row (P2). Ledger: `r2-pr-match-sha-ignored@identity` KILLED at `TestFinishProductionGHIdentity/wrong-oid` (named re-run in `named-mutants.sh`), `@routeworker` KILLED at `TestOperatorFinishRouteWorker/pr/mismatch` (B reproduction), `@chrome` SURVIVED (Chrome row; expected, recorded).
- (b) Seed-independent World-evidence oracle in `TestOperatorStartToPRInChrome/lost-reply-reconnect`. The route fixture now keeps every `/v1/commit` body as sent (`commits *[][]byte`, `operator_finish_route_test.go`; additive). After local prep the test decodes the one posted commit and requires: exactly one commit; receipt `== {check.Name, "passed", posted.Objects[0].Hash, posted.Entry.Header.EntryIndex}`; `sha256(payload) == Ref`; and the payload's `episodeId`, `agent`, `task`, `label`, `arm`, `run`, `outcome.class` and `grading.argv` equal the fixture's own `start` (not values computed by `finishOutcome`). The existing `finishWorldEvidence` assertion and the route's byte-for-byte compare stay unchanged.
  Why the old oracle is seed-bound: `seedRetainedFinishHistory` builds the seeded object with the production `finishOutcome` (`operator_finish_retained_test.go:29`) and the route compares the POST against that seed, so an edit inside `finishOutcome` that keeps label, task and class moves the seed and the POST together and passes both. `own-outcome-run2` (`episode_finish.go:771` `Run: 1`→`Run: 2`): new oracle KILLED at `operator_start_finish_chrome_test.go:184 (the `World evidence differs from the runner's own write` Fatalf; condition at :180–183)`; at B the same edit SURVIVED the old oracle (`BASE-r2` reading: the Chrome row PASSed end to end with `Run: 2` in both the seed and the POST). An earlier B reading (`BASE`) died at `:100`, the first bar-entry wait, under load ≈19 — the known load-sensitive flake judge-470 also recorded — so it is not counted as a kill.

### M3 — shared Chrome driver HOME reach (3 files: 2 `_test.go` + `testdata/passkey_cdp.mjs`)

Measured at B (the helper refactor and new test applied, driver unchanged — `$S/rt-M3probe` first run):
`inherited-home-untouched/session` hung in `openCard` until the 120 s budget killed the driver (EOF), and
`forced-expiry-reaps-tree/driver` failed with `TempDir RemoveAll cleanup: …/profile/Default: directory not empty` — the
B cleanup SIGKILLs only Chrome's main pid and returns, so the helpers (9 at one reading) keep writing into the profile
while `t.TempDir` removes it.

Test-only change:
1. `passkey_cdp.mjs`: Chrome gets `--use-mock-keychain`, `HOME=<driver dir>/home` and `detached: true` (its own process
   group); on stdin EOF the driver kills the group (`process.kill(-pid)`) and removes `home` too.
2. `passkey_page_driver_test.go`: `startPasskeyBrowser(t)` delegates to `startPasskeyBrowserFrom(t, parent)` (a parent
   context, so a test can force the budget-expiry path); `passkeyBrowser.pid`; the cleanup, when the driver did not exit
   cleanly, SIGKILLs Chrome's process group and drains it (`kill(-pgid, 0)` until `ESRCH`, ≤ 200×25 ms) before `t.TempDir`
   cleanup runs. Every caller keeps `startPasskeyBrowser(t)`.
3. `passkey_page_driver_confine_darwin_test.go` (new): `TestPasskeyBrowserConfinement/inherited-home-untouched` sets HOME
   to an empty temp dir *before* the driver starts, drives an httptest page that sets a cookie, `localStorage` and
   `sessionStorage`, then (driver closed) requires the inherited HOME to have 0 entries.
   `…/forced-expiry-reaps-tree` reads the kernel process table (`unix.SysctlKinfoProcSlice`), requires ≥ 2 processes in
   Chrome's tree all in Chrome's process group, cancels the parent context (the expiry path: the driver is killed, not
   asked), requires the next driver call to fail, and after the subtest's cleanup requires every recorded pid to be gone
   (`kill(pid, 0) == ESRCH`), with no wait in the test itself.

What isolates Chrome from the real HOME after M3: the profile under `t.TempDir()` (unchanged), the mock keychain (the one
measured HOME dependency), and an explicit HOME under the driver's temp dir (defence in depth: no Chrome write under HOME
was observed in either mode, so `m3-inherit-home` SURVIVES — recorded, not credited).

## 3. Operator output

None. No CLI, page or status text changes.

## 4. Acceptance, guards and fail sets

Final stage = `$S/st-M3`. Fail sets via the controller's `failset.py`, compared with `$STATE/base/<leg>.fails`
(empty where the base leg had none):

````text guards-M3
GUARD surfacepage-plain rc=0 fails=0 base=surfacepage-plain.fails verdict=SAME load=[8.92 12.93 13.78]
GUARD store-plain rc=0 fails=0 base=store-plain.fails verdict=SAME load=[8.16 12.50 13.60]
GUARD lawratchet-plain rc=0 fails=0 base=lawratchet-plain.fails verdict=SAME load=[8.95 12.59 13.63]
GUARD broker-subprocess rc=0 fails=0 base=null verdict=SAME load=[9.35 12.56 13.60]
GUARD cmd-roots rc=0 fails=0 base=null verdict=SAME load=[9.35 12.56 13.60]
GUARD verifygate-plain rc=0 fails=0 base=verifygate-plain.fails verdict=SAME load=[17.42 13.05 13.31]
GUARDS_OK
````

Chrome: every Chrome test in `cmd/ailang-worldd` (42 `Test*` in the 27 files that call `startPasskeyBrowser` or read
`WORLD_CHROME`, list `$S/chrome-cmd-tests.txt`) in alternating base/stage readings with `WORLD_CHROME` and
`WORLD_REQUIRE_PASSKEY_BROWSER=1` (`$S/chrome-pair.sh`):

````text chrome-pairs-cmd
READING 1 base secs=210 rc=1 pass=38 fail=3 skip=1 load=[7.92 11.96 9.22]
READING 1 stage secs=195 rc=1 pass=39 fail=2 skip=1 load=[19.19 13.18 10.10]
READING 2 stage secs=272 rc=1 pass=39 fail=2 skip=1 load=[13.26 12.63 10.45]
READING 2 base secs=218 rc=1 pass=39 fail=2 skip=1 load=[32.93 22.06 15.00]
READING 3 base secs=220 rc=1 pass=39 fail=2 skip=1 load=[22.21 19.41 15.22]
READING 3 stage secs=227 rc=1 pass=38 fail=3 skip=1 load=[13.68 16.65 14.93]
PAIRS_DONE
1-base: FAIL={TestMarketingChromeSixShots,TestNeedsYouListsPendingRequests,TestSurfaceHeadOnSettlesPartialDragInChrome} SKIP={TestPasskeyPageRecordsTheFixtures}
1-stage: FAIL={TestMarketingChromeSixShots,TestNeedsYouListsPendingRequests} SKIP={TestPasskeyPageRecordsTheFixtures}
2-base: FAIL={TestMarketingChromeSixShots,TestNeedsYouListsPendingRequests} SKIP={TestPasskeyPageRecordsTheFixtures}
2-stage: FAIL={TestMarketingChromeSixShots,TestNeedsYouListsPendingRequests} SKIP={TestPasskeyPageRecordsTheFixtures}
3-base: FAIL={TestMarketingChromeSixShots,TestNeedsYouListsPendingRequests} SKIP={TestPasskeyPageRecordsTheFixtures}
3-stage: FAIL={TestMarketingChromeSixShots,TestNeedsYouListsPendingRequests,TestOperatorStartToPRInChrome} SKIP={TestPasskeyPageRecordsTheFixtures}
````

Reading the fail sets: `TestMarketingChromeSixShots` (requires `WORLD_MARKETING_RECTS`, `marketing_chrome_test.go:75`) and
`TestNeedsYouListsPendingRequests` (`needs_you_chrome_test.go:92`, a 404 resource error) fail in all six readings on both
sides: base reds, unchanged. `TestPasskeyPageRecordsTheFixtures` skips on both sides by design (a recorder that needs
`WORLD_PASSKEY_RECORD_DIR`, `passkey_fixture_record_test.go:26`), not a Chrome row. The two one-off reds are load flakes of
known classes: `TestSurfaceHeadOnSettlesPartialDragInChrome` (base reading 1 only, a frame-count assertion) and
`TestOperatorStartToPRInChrome` (stage reading 3 only, the 30 s first-bar-entry wait at `:136`, the flake judge-470 also
recorded); the latter PASSed 3/3 when re-run alone on the final stage right after (`startpr-reruns`). Same stable fail set
on both sides: no regression from the driver change. (Stage readings 1–2 ran before the skip-path fix to the new
confinement test, §1.3; that file is not in the listed set and the fix touches only its skip path, so the readings stand.)

````text startpr-reruns
--- PASS: TestOperatorStartToPRInChrome (7.13s) RC=0 load=9.91 13.48 13.99
--- PASS: TestOperatorStartToPRInChrome (4.90s) RC=0 load=8.61 13.09 13.85
--- PASS: TestOperatorStartToPRInChrome (5.13s) RC=0 load=8.08 12.90 13.78
````

`host/daemon` Chrome tests (they do not use the shared driver, P5; no `host/daemon` file changes) in the same alternating
shape, `$S/chrome-daemon-tests.txt`:

````text chrome-pairs-daemon
READING 1 base secs=32 rc=0 pass=4 fail=0 skip=0 load=[9.75 14.60 14.39]
READING 1 stage secs=34 rc=0 pass=4 fail=0 skip=0 load=[9.43 13.98 14.17]
READING 2 stage secs=24 rc=0 pass=4 fail=0 skip=0 load=[12.56 14.43 14.34]
READING 2 base secs=24 rc=0 pass=4 fail=0 skip=0 load=[12.46 14.21 14.26]
READING 3 base secs=21 rc=0 pass=4 fail=0 skip=0 load=[10.42 13.64 14.05]
READING 3 stage secs=23 rc=0 pass=4 fail=0 skip=0 load=[9.44 13.10 13.84]
PAIRS_DONE
````

````text stem-check-M3
STEM_CONTROL host/surfacepage TestS11mFabricatedStemControl MISSING
STEM cmd/ailang-worldd rc=1 tests=124 fails=TestDemoSeedApprovalPacket,TestDemoSeedEndToEnd,TestDemoSeedManifestReferences,TestDemoSeedProofStage,TestDemoSeedReadTestCheck,TestDemoSeedRejectsToolReportRefusals,TestDemoSeedRosterKindMismatchRefuses,TestDemoSeedWhyNamedLinks
STEM host/store rc=0 tests=4 fails=
STEM host/surfacepage rc=0 tests=54 fails=
STEM_PRESENCE_OK
STEM_CHECK_DONE
--- base (rt-base-b, same list minus the new TestPasskeyBrowserConfinement) ---
STEM_CONTROL host/surfacepage TestS11mFabricatedStemControl MISSING
STEM cmd/ailang-worldd rc=1 tests=123 fails=TestDemoSeedApprovalPacket,TestDemoSeedEndToEnd,TestDemoSeedManifestReferences,TestDemoSeedProofStage,TestDemoSeedReadTestCheck,TestDemoSeedRejectsToolReportRefusals,TestDemoSeedRosterKindMismatchRefuses,TestDemoSeedWhyNamedLinks
STEM host/store rc=0 tests=4 fails=
STEM host/surfacepage rc=0 tests=54 fails=
STEM_PRESENCE_OK
STEM_CHECK_DONE
````

## 5. Ledgers

### 5.1 Named mutants

`$S/mutants.disposition.ledger` holds the final dispositions (`<M> <id> <test> <status>`, judge ids included);
`$S/mutants.ledger` every raw reading (`<tag> <M> <id> <selector> <status>`); `$S/repro.ledger` the B reproductions.
`$S/named-mutants.sh <TREE> [M]` re-runs the named set; `$S/named-mutant-ids.txt` lists the ids. A pattern count ≠ 1, an
unchanged hash, a failed compile, "no tests to run" or a Chrome SKIP is `INSTRUMENT-FAILURE`.

````text mutants.disposition.ledger
# <M> <id> <test> <disposition>   (final; raw readings in mutants.ledger, B reproductions in repro.ledger)
JUDGE j-numstat-name-field1 ^TestOperatorFinishMalformedNumstat$ SURVIVED-AT-B
JUDGE j-claim-readiness-any ^TestOperatorRunnerProcessHandoff$/^after-exit$ SURVIVED-AT-B
JUDGE j-claim-readiness-any ^TestOperatorClaimBeforeExpiry$ KILLED-AT-B(existing-row:readiness)
JUDGE j-liveRunner-nonce-only ^TestOperatorRunnerProcessHandoff$/^after-kill$ SURVIVED-AT-B
JUDGE j-live-connected-only ^TestOperatorReviewDetachedLiveness$ SURVIVED-AT-B
JUDGE j-lateReply-guard-off ^TestOperatorReviewDetachedLiveness$ SURVIVED-AT-B
JUDGE j-focus-guard-off ^TestOperatorReviewDetachedLiveness$ SURVIVED-AT-B
JUDGE r2-pr-match-sha-ignored ^TestOperatorStartToPRInChrome$ SURVIVED-AT-B
JUDGE r2-pr-match-sha-ignored ^TestFinishProductionGHIdentity$ KILLED-AT-B(existing-row:wrong-oid)
JUDGE r2-pr-match-sha-ignored ^TestOperatorFinishRouteWorker$ KILLED-AT-B(existing-row:pr/mismatch)
M1 j-numstat-name-field1 ^TestOperatorFinishMalformedNumstat$/^third-field-is-path$ KILLED
M1 j-claim-readiness-any ^TestOperatorClaimBeforeExpiry$/^mismatched_readiness$ KILLED
M1 own-claim-readiness-not-none ^TestOperatorClaimBeforeExpiry$/^mismatched_readiness$ KILLED
M1 own-claim-readiness-not-none@old-row ^TestOperatorClaimBeforeExpiry$/^readiness$ SURVIVED
M1 j-liveRunner-nonce-only ^TestOperatorRunnerProcessHandoff$/^after-kill$/^same-nonce-other-generation$ KILLED
M1 j-liveRunner-nonce-only@after-exit ^TestOperatorRunnerProcessHandoff$/^after-exit$/^same-nonce-other-generation$ KILLED
M1 own-liveRunner-gen-only@new-row ^TestOperatorRunnerProcessHandoff$/^after-kill$/^same-nonce-other-generation$ SURVIVED
M1 j-live-connected-only ^TestOperatorReviewDetachedLiveness$/^connected-and-superseded$ KILLED
M1 j-lateReply-guard-off ^TestOperatorReviewDetachedLiveness$/^closed-before-lost-reply$ KILLED
M1 j-lateReply-guard-off@closed-current-after-post ^TestOperatorReviewDetachedLiveness$/^closed-current-after-post$ SURVIVED
M1 j-focus-guard-off ^TestOperatorReviewDetachedLiveness$/^closed-before-lost-reply$ KILLED
M1 ctl-numstat-comment ^TestOperatorFinishMalformedNumstat$/^third-field-is-path$ SURVIVED
M1 ctl-claim-comment ^TestOperatorClaimBeforeExpiry$/^mismatched_readiness$ SURVIVED
M1 ctl-liveRunner-comment ^TestOperatorRunnerProcessHandoff$/^after-kill$/^same-nonce-other-generation$ SURVIVED
M1 ctl-app-comment ^TestOperatorReviewDetachedLiveness$/^(connected-and-superseded|closed-before-lost-reply)$ SURVIVED
M2 own-outcome-run2 ^TestOperatorStartToPRInChrome$ KILLED
M2 own-outcome-run2@base ^TestOperatorStartToPRInChrome$ SURVIVED-AT-B(old-oracle)
M2 r2-entry-off ^TestOperatorStartToPRInChrome$ KILLED
M2 r2-pr-match-sha-ignored@identity ^TestFinishProductionGHIdentity$/^wrong-oid$ KILLED
M2 r2-pr-match-sha-ignored@chrome ^TestOperatorStartToPRInChrome$ SURVIVED
M2 ctl-outcome-comment ^TestOperatorStartToPRInChrome$ SURVIVED
M3 m3-no-mock-keychain ^TestPasskeyBrowserConfinement$/^inherited-home-untouched$ KILLED
M3 m3-inherit-home ^TestPasskeyBrowserConfinement$/^inherited-home-untouched$ SURVIVED
M3 m3-no-detached ^TestPasskeyBrowserConfinement$/^forced-expiry-reaps-tree$ KILLED
M3 m3-no-cleanup-kill ^TestPasskeyBrowserConfinement$/^forced-expiry-reaps-tree$ KILLED
M3 m3-cleanup-pid-kill ^TestPasskeyBrowserConfinement$/^forced-expiry-reaps-tree$ EQUIVALENT-PROVEN
M3 m3-no-drain ^TestPasskeyBrowserConfinement$/^forced-expiry-reaps-tree$ EQUIVALENT-PROVEN
M3 m3-pid-kill+no-drain ^TestPasskeyBrowserConfinement$/^forced-expiry-reaps-tree$ KILLED
M3 ctl-mjs-comment ^TestPasskeyBrowserConfinement$ SURVIVED
M3 m3-no-drain(first-form:remove-loop) ^TestPasskeyBrowserConfinement$/^forced-expiry-reaps-tree$ INSTRUMENT-FAILURE(unused-import;re-run-as-for-range-0)
````

Raw readings (tag = the tree or run they came from: `M2` = the first run on an st-M2 copy, `NM-M3` = `named-mutants.sh` on st-M3, `BASE*` = pristine exports):

````text mutants.ledger
M2 M1 j-numstat-name-field1 ^TestOperatorFinishMalformedNumstat$/^third-field-is-path$ KILLED
M2 M1 ctl-numstat-comment ^TestOperatorFinishMalformedNumstat$/^third-field-is-path$ SURVIVED
M2 M1 j-claim-readiness-any ^TestOperatorClaimBeforeExpiry$/^mismatched_readiness$ KILLED
M2 M1 own-claim-readiness-not-none ^TestOperatorClaimBeforeExpiry$/^mismatched_readiness$ KILLED
M2 M1 own-claim-readiness-not-none@old-row ^TestOperatorClaimBeforeExpiry$/^readiness$ SURVIVED
M2 M1 ctl-claim-comment ^TestOperatorClaimBeforeExpiry$/^mismatched_readiness$ SURVIVED
BASE M2 own-outcome-run2@base ^TestOperatorStartToPRInChrome$ KILLED
M2 M1 j-liveRunner-nonce-only ^TestOperatorRunnerProcessHandoff$/^after-kill$/^same-nonce-other-generation$ KILLED
M2 M1 j-liveRunner-nonce-only@after-exit ^TestOperatorRunnerProcessHandoff$/^after-exit$/^same-nonce-other-generation$ KILLED
M2 M1 own-liveRunner-gen-only@new-row ^TestOperatorRunnerProcessHandoff$/^after-kill$/^same-nonce-other-generation$ SURVIVED
M2 M1 ctl-liveRunner-comment ^TestOperatorRunnerProcessHandoff$/^after-kill$/^same-nonce-other-generation$ SURVIVED
M2 M1 j-live-connected-only ^TestOperatorReviewDetachedLiveness$/^connected-and-superseded$ KILLED
M2 M1 j-lateReply-guard-off ^TestOperatorReviewDetachedLiveness$/^closed-before-lost-reply$ KILLED
M2 M1 j-focus-guard-off ^TestOperatorReviewDetachedLiveness$/^closed-before-lost-reply$ KILLED
M2 M1 j-lateReply-guard-off@closed-current-after-post ^TestOperatorReviewDetachedLiveness$/^closed-current-after-post$ SURVIVED
M2 M1 ctl-app-comment ^TestOperatorReviewDetachedLiveness$/^(connected-and-superseded|closed-before-lost-reply)$ SURVIVED
M2 M2 own-outcome-run2 ^TestOperatorStartToPRInChrome$ KILLED
M2 M2 r2-entry-off ^TestOperatorStartToPRInChrome$ KILLED
M2 M2 ctl-outcome-comment ^TestOperatorStartToPRInChrome$ SURVIVED
M2 M2 r2-pr-match-sha-ignored@identity ^TestFinishProductionGHIdentity$/^wrong-oid$ KILLED
M2 M2 r2-pr-match-sha-ignored@chrome ^TestOperatorStartToPRInChrome$ SURVIVED
M3 M3 m3-no-mock-keychain ^TestPasskeyBrowserConfinement$/^inherited-home-untouched$ KILLED
M3 M3 m3-inherit-home ^TestPasskeyBrowserConfinement$/^inherited-home-untouched$ SURVIVED
M3 M3 m3-no-detached ^TestPasskeyBrowserConfinement$/^forced-expiry-reaps-tree$ KILLED
M3 M3 m3-cleanup-pid-kill ^TestPasskeyBrowserConfinement$/^forced-expiry-reaps-tree$ SURVIVED
M3 M3 m3-no-drain ^TestPasskeyBrowserConfinement$/^forced-expiry-reaps-tree$ INSTRUMENT-FAILURE
M3 M3 m3-no-cleanup-kill ^TestPasskeyBrowserConfinement$/^forced-expiry-reaps-tree$ KILLED
M3 M3 ctl-mjs-comment ^TestPasskeyBrowserConfinement$ SURVIVED
M3 M3 m3-no-drain ^TestPasskeyBrowserConfinement$/^forced-expiry-reaps-tree$ SURVIVED
M3 M3 m3-pid-kill+no-drain ^TestPasskeyBrowserConfinement$/^forced-expiry-reaps-tree$ KILLED
M3-r2 M3 m3-no-drain ^TestPasskeyBrowserConfinement$/^forced-expiry-reaps-tree$ SURVIVED
M3-r2 M3 m3-pid-kill+no-drain ^TestPasskeyBrowserConfinement$/^forced-expiry-reaps-tree$ KILLED
NM-M3 M1 j-numstat-name-field1 ^TestOperatorFinishMalformedNumstat$/^third-field-is-path$ KILLED
NM-M3 M1 ctl-numstat-comment ^TestOperatorFinishMalformedNumstat$/^third-field-is-path$ SURVIVED
NM-M3 M1 j-claim-readiness-any ^TestOperatorClaimBeforeExpiry$/^mismatched_readiness$ KILLED
NM-M3 M1 own-claim-readiness-not-none ^TestOperatorClaimBeforeExpiry$/^mismatched_readiness$ KILLED
NM-M3 M1 own-claim-readiness-not-none@old-row ^TestOperatorClaimBeforeExpiry$/^readiness$ SURVIVED
NM-M3 M1 ctl-claim-comment ^TestOperatorClaimBeforeExpiry$/^mismatched_readiness$ SURVIVED
NM-M3 M1 j-liveRunner-nonce-only ^TestOperatorRunnerProcessHandoff$/^after-kill$/^same-nonce-other-generation$ KILLED
NM-M3 M1 j-liveRunner-nonce-only@after-exit ^TestOperatorRunnerProcessHandoff$/^after-exit$/^same-nonce-other-generation$ KILLED
NM-M3 M1 own-liveRunner-gen-only@new-row ^TestOperatorRunnerProcessHandoff$/^after-kill$/^same-nonce-other-generation$ SURVIVED
NM-M3 M1 ctl-liveRunner-comment ^TestOperatorRunnerProcessHandoff$/^after-kill$/^same-nonce-other-generation$ SURVIVED
NM-M3 M1 j-live-connected-only ^TestOperatorReviewDetachedLiveness$/^connected-and-superseded$ KILLED
NM-M3 M1 j-lateReply-guard-off ^TestOperatorReviewDetachedLiveness$/^closed-before-lost-reply$ KILLED
NM-M3 M1 j-focus-guard-off ^TestOperatorReviewDetachedLiveness$/^closed-before-lost-reply$ KILLED
NM-M3 M1 j-lateReply-guard-off@closed-current-after-post ^TestOperatorReviewDetachedLiveness$/^closed-current-after-post$ SURVIVED
NM-M3 M1 ctl-app-comment ^TestOperatorReviewDetachedLiveness$/^(connected-and-superseded|closed-before-lost-reply)$ SURVIVED
BASE-r2 BASE own-outcome-run2@base ^TestOperatorStartToPRInChrome$ SURVIVED
NM-M3 M2 own-outcome-run2 ^TestOperatorStartToPRInChrome$ KILLED
NM-M3 M2 r2-entry-off ^TestOperatorStartToPRInChrome$ KILLED
NM-M3 M2 ctl-outcome-comment ^TestOperatorStartToPRInChrome$ SURVIVED
NM-M3 M2 r2-pr-match-sha-ignored@identity ^TestFinishProductionGHIdentity$/^wrong-oid$ KILLED
NM-M3 M2 r2-pr-match-sha-ignored@chrome ^TestOperatorStartToPRInChrome$ SURVIVED
NM-M3 M3 m3-no-mock-keychain ^TestPasskeyBrowserConfinement$/^inherited-home-untouched$ KILLED
NM-M3 M3 m3-inherit-home ^TestPasskeyBrowserConfinement$/^inherited-home-untouched$ SURVIVED
NM-M3 M3 m3-no-detached ^TestPasskeyBrowserConfinement$/^forced-expiry-reaps-tree$ KILLED
NM-M3 M3 m3-cleanup-pid-kill ^TestPasskeyBrowserConfinement$/^forced-expiry-reaps-tree$ SURVIVED
NM-M3 M3 m3-no-cleanup-kill ^TestPasskeyBrowserConfinement$/^forced-expiry-reaps-tree$ KILLED
NM-M3 M3 ctl-mjs-comment ^TestPasskeyBrowserConfinement$ SURVIVED
NM-M3 M3 m3-no-drain ^TestPasskeyBrowserConfinement$/^forced-expiry-reaps-tree$ SURVIVED
NM-M3 M3 m3-pid-kill+no-drain ^TestPasskeyBrowserConfinement$/^forced-expiry-reaps-tree$ KILLED
NM-FIRE CTL fire-numstat-field1 ^TestOperatorFinishMalformedNumstat$/^third-field-is-path$ KILLED
NM-M3-final M3 m3-no-mock-keychain ^TestPasskeyBrowserConfinement$/^inherited-home-untouched$ KILLED
NM-M3-final M3 m3-inherit-home ^TestPasskeyBrowserConfinement$/^inherited-home-untouched$ SURVIVED
NM-M3-final M3 m3-no-detached ^TestPasskeyBrowserConfinement$/^forced-expiry-reaps-tree$ KILLED
NM-M3-final M3 m3-cleanup-pid-kill ^TestPasskeyBrowserConfinement$/^forced-expiry-reaps-tree$ SURVIVED
NM-M3-final M3 m3-no-cleanup-kill ^TestPasskeyBrowserConfinement$/^forced-expiry-reaps-tree$ KILLED
NM-M3-final M3 ctl-mjs-comment ^TestPasskeyBrowserConfinement$ SURVIVED
NM-M3-final M3 m3-no-drain ^TestPasskeyBrowserConfinement$/^forced-expiry-reaps-tree$ SURVIVED
NM-M3-final M3 m3-pid-kill+no-drain ^TestPasskeyBrowserConfinement$/^forced-expiry-reaps-tree$ KILLED
NM-M3 M1 j-numstat-name-field1 ^TestOperatorFinishMalformedNumstat$/^third-field-is-path$ KILLED
NM-M3 M1 ctl-numstat-comment ^TestOperatorFinishMalformedNumstat$/^third-field-is-path$ SURVIVED
NM-M3 M1 j-claim-readiness-any ^TestOperatorClaimBeforeExpiry$/^mismatched_readiness$ KILLED
NM-M3 M1 own-claim-readiness-not-none ^TestOperatorClaimBeforeExpiry$/^mismatched_readiness$ KILLED
NM-M3 M1 own-claim-readiness-not-none@old-row ^TestOperatorClaimBeforeExpiry$/^readiness$ SURVIVED
NM-M3 M1 ctl-claim-comment ^TestOperatorClaimBeforeExpiry$/^mismatched_readiness$ SURVIVED
NM-M3 M1 j-liveRunner-nonce-only ^TestOperatorRunnerProcessHandoff$/^after-kill$/^same-nonce-other-generation$ KILLED
NM-M3 M1 j-liveRunner-nonce-only@after-exit ^TestOperatorRunnerProcessHandoff$/^after-exit$/^same-nonce-other-generation$ KILLED
NM-M3 M1 own-liveRunner-gen-only@new-row ^TestOperatorRunnerProcessHandoff$/^after-kill$/^same-nonce-other-generation$ SURVIVED
NM-M3 M1 ctl-liveRunner-comment ^TestOperatorRunnerProcessHandoff$/^after-kill$/^same-nonce-other-generation$ SURVIVED
NM-M3 M1 j-live-connected-only ^TestOperatorReviewDetachedLiveness$/^connected-and-superseded$ KILLED
NM-M3 M1 j-lateReply-guard-off ^TestOperatorReviewDetachedLiveness$/^closed-before-lost-reply$ KILLED
NM-M3 M1 j-focus-guard-off ^TestOperatorReviewDetachedLiveness$/^closed-before-lost-reply$ KILLED
NM-M3 M1 j-lateReply-guard-off@closed-current-after-post ^TestOperatorReviewDetachedLiveness$/^closed-current-after-post$ SURVIVED
NM-M3 M1 ctl-app-comment ^TestOperatorReviewDetachedLiveness$/^(connected-and-superseded|closed-before-lost-reply)$ SURVIVED
NM-M3 M2 own-outcome-run2 ^TestOperatorStartToPRInChrome$ KILLED
NM-M3 M2 r2-entry-off ^TestOperatorStartToPRInChrome$ KILLED
NM-M3 M2 ctl-outcome-comment ^TestOperatorStartToPRInChrome$ SURVIVED
NM-M3 M2 r2-pr-match-sha-ignored@identity ^TestFinishProductionGHIdentity$/^wrong-oid$ KILLED
NM-M3 M2 r2-pr-match-sha-ignored@chrome ^TestOperatorStartToPRInChrome$ SURVIVED
NM-M3 M3 m3-no-mock-keychain ^TestPasskeyBrowserConfinement$/^inherited-home-untouched$ KILLED
NM-M3 M3 m3-inherit-home ^TestPasskeyBrowserConfinement$/^inherited-home-untouched$ SURVIVED
NM-M3 M3 m3-no-detached ^TestPasskeyBrowserConfinement$/^forced-expiry-reaps-tree$ KILLED
NM-M3 M3 m3-cleanup-pid-kill ^TestPasskeyBrowserConfinement$/^forced-expiry-reaps-tree$ SURVIVED
NM-M3 M3 m3-no-cleanup-kill ^TestPasskeyBrowserConfinement$/^forced-expiry-reaps-tree$ KILLED
NM-M3 M3 ctl-mjs-comment ^TestPasskeyBrowserConfinement$ SURVIVED
NM-M3 M3 m3-no-drain ^TestPasskeyBrowserConfinement$/^forced-expiry-reaps-tree$ SURVIVED
NM-M3 M3 m3-pid-kill+no-drain ^TestPasskeyBrowserConfinement$/^forced-expiry-reaps-tree$ KILLED
NM-FIRE CTL fire-numstat-field1 ^TestOperatorFinishMalformedNumstat$/^third-field-is-path$ KILLED
````

````text named-mutant-ids.txt
M1 j-numstat-name-field1 ^TestOperatorFinishMalformedNumstat$/^third-field-is-path$ expect=KILLED disposition=KILLED
M1 ctl-numstat-comment ^TestOperatorFinishMalformedNumstat$/^third-field-is-path$ expect=SURVIVED disposition=SURVIVED
M1 j-claim-readiness-any ^TestOperatorClaimBeforeExpiry$/^mismatched_readiness$ expect=KILLED disposition=KILLED
M1 own-claim-readiness-not-none ^TestOperatorClaimBeforeExpiry$/^mismatched_readiness$ expect=KILLED disposition=KILLED
M1 own-claim-readiness-not-none@old-row ^TestOperatorClaimBeforeExpiry$/^readiness$ expect=SURVIVED disposition=SURVIVED
M1 ctl-claim-comment ^TestOperatorClaimBeforeExpiry$/^mismatched_readiness$ expect=SURVIVED disposition=SURVIVED
M1 j-liveRunner-nonce-only ^TestOperatorRunnerProcessHandoff$/^after-kill$/^same-nonce-other-generation$ expect=KILLED disposition=KILLED
M1 j-liveRunner-nonce-only@after-exit ^TestOperatorRunnerProcessHandoff$/^after-exit$/^same-nonce-other-generation$ expect=KILLED disposition=KILLED
M1 own-liveRunner-gen-only@new-row ^TestOperatorRunnerProcessHandoff$/^after-kill$/^same-nonce-other-generation$ expect=SURVIVED disposition=SURVIVED
M1 ctl-liveRunner-comment ^TestOperatorRunnerProcessHandoff$/^after-kill$/^same-nonce-other-generation$ expect=SURVIVED disposition=SURVIVED
M1 j-live-connected-only ^TestOperatorReviewDetachedLiveness$/^connected-and-superseded$ expect=KILLED disposition=KILLED
M1 j-lateReply-guard-off ^TestOperatorReviewDetachedLiveness$/^closed-before-lost-reply$ expect=KILLED disposition=KILLED
M1 j-focus-guard-off ^TestOperatorReviewDetachedLiveness$/^closed-before-lost-reply$ expect=KILLED disposition=KILLED
M1 j-lateReply-guard-off@closed-current-after-post ^TestOperatorReviewDetachedLiveness$/^closed-current-after-post$ expect=SURVIVED disposition=SURVIVED
M1 ctl-app-comment ^TestOperatorReviewDetachedLiveness$/^(connected-and-superseded|closed-before-lost-reply)$ expect=SURVIVED disposition=SURVIVED
M2 own-outcome-run2 ^TestOperatorStartToPRInChrome$ expect=KILLED disposition=KILLED
M2 r2-entry-off ^TestOperatorStartToPRInChrome$ expect=KILLED disposition=KILLED
M2 ctl-outcome-comment ^TestOperatorStartToPRInChrome$ expect=SURVIVED disposition=SURVIVED
M2 r2-pr-match-sha-ignored@identity ^TestFinishProductionGHIdentity$/^wrong-oid$ expect=KILLED disposition=KILLED
M2 r2-pr-match-sha-ignored@chrome ^TestOperatorStartToPRInChrome$ expect=SURVIVED disposition=SURVIVED
M3 m3-no-mock-keychain ^TestPasskeyBrowserConfinement$/^inherited-home-untouched$ expect=KILLED disposition=KILLED
M3 m3-inherit-home ^TestPasskeyBrowserConfinement$/^inherited-home-untouched$ expect=SURVIVED disposition=SURVIVED
M3 m3-no-detached ^TestPasskeyBrowserConfinement$/^forced-expiry-reaps-tree$ expect=KILLED disposition=KILLED
M3 m3-cleanup-pid-kill ^TestPasskeyBrowserConfinement$/^forced-expiry-reaps-tree$ expect=SURVIVED disposition=EQUIVALENT-PROVEN
M3 m3-no-cleanup-kill ^TestPasskeyBrowserConfinement$/^forced-expiry-reaps-tree$ expect=KILLED disposition=KILLED
M3 ctl-mjs-comment ^TestPasskeyBrowserConfinement$ expect=SURVIVED disposition=SURVIVED
M3 m3-no-drain ^TestPasskeyBrowserConfinement$/^forced-expiry-reaps-tree$ expect=SURVIVED disposition=EQUIVALENT-PROVEN
M3 m3-pid-kill+no-drain ^TestPasskeyBrowserConfinement$/^forced-expiry-reaps-tree$ expect=KILLED disposition=KILLED
````

Dispositions (judge ids first; `@x` suffixes name the selector of a second reading of the same edit):

| M | Id | Edit (file) | Named selector | Status |
|---|---|---|---|---|
| M1 | `j-numstat-name-field1` | `fields[2]`→`fields[1]` (`operator_finish_tree.go:215`) | `TestOperatorFinishMalformedNumstat/third-field-is-path` | KILLED (B: SURVIVED on the judge's whole test) |
| M1 | `j-claim-readiness-any` | `(1=1 OR readiness = ?)` (`operator_cas.go:144`) | `TestOperatorClaimBeforeExpiry/mismatched_readiness` | KILLED (B: SURVIVED on `TestOperatorRunnerProcessHandoff/after-exit`; KILLED on the existing store `readiness` row) |
| M1 | `own-claim-readiness-not-none` | `(readiness <> 'none' OR readiness = ?)` | `…/mismatched_readiness` | KILLED; `@old-row` (`…/readiness`) SURVIVED — the new row's added value |
| M1 | `j-liveRunner-nonce-only` | nonce-only compare (`operator_finish_card.go:142`) | `TestOperatorRunnerProcessHandoff/after-kill/same-nonce-other-generation` (and `after-exit`) | KILLED (B: SURVIVED) |
| M1 | `own-liveRunner-gen-only@new-row` | generation-only compare | `…/same-nonce-other-generation` | SURVIVED (expected: the sibling `same-generation-other-nonce` kills it, judge ledger `own-liveRunner-gen-only` KILLED) |
| M1 | `j-live-connected-only` | `live = () => el.isConnected` (`app.js:4359`) | `TestOperatorReviewDetachedLiveness/connected-and-superseded` | KILLED (B: SURVIVED) |
| M1 | `j-lateReply-guard-off` | drop `if (!live()) return;` (`app.js:4371`) | `…/closed-before-lost-reply` | KILLED (B: SURVIVED); `@closed-current-after-post` SURVIVED (reply path, covered by `submit`'s own check) |
| M1 | `j-focus-guard-off` | unconditional focus (`app.js:4377`) | `…/closed-before-lost-reply` | KILLED (B: SURVIVED) |
| M2 | `own-outcome-run2` | `Run: 1`→`Run: 2` (`episode_finish.go:771`) | `TestOperatorStartToPRInChrome` (Chrome) | KILLED at the new oracle; at B: see `run2-base` below |
| M2 | `r2-entry-off` | receipt `Entry: entry + 1` (`operator_finish_local.go:207`) | `TestOperatorStartToPRInChrome` (Chrome) | KILLED (control: the old clause still fires) |
| M2 | `r2-pr-match-sha-ignored` | drop `pr.HeadRefOid != intent.SHA ||` (`episode_finish_dispatch.go:183`) | `TestFinishProductionGHIdentity/wrong-oid`; `TestOperatorFinishRouteWorker/pr/mismatch` (B) | KILLED by existing rows; `@chrome` SURVIVED (recorded, not a gap: P2) |
| M3 | `m3-no-mock-keychain` | drop `--use-mock-keychain` | `TestPasskeyBrowserConfinement/inherited-home-untouched` | KILLED (120 s stall, the B behaviour) |
| M3 | `m3-inherit-home` | Chrome env keeps the inherited HOME | `…/inherited-home-untouched` | SURVIVED (Chrome writes nothing under HOME once the keychain is mocked; defence in depth, not credited) |
| M3 | `m3-no-detached` | Chrome in the driver's process group | `…/forced-expiry-reaps-tree` | KILLED |
| M3 | `m3-no-cleanup-kill` | cleanup sends no kill | `…/forced-expiry-reaps-tree` | KILLED |
| M3 | `m3-cleanup-pid-kill` | kill the pid, not the group | `…/forced-expiry-reaps-tree` | EQUIVALENT-PROVEN: the drain (`passkey_page_driver_test.go` cleanup loop) waits for the helpers, which exit after the main process; double `m3-pid-kill+no-drain` KILLED |
| M3 | `m3-no-drain` | `for range 200`→`for range 0` | `…/forced-expiry-reaps-tree` | EQUIVALENT-PROVEN: the group SIGKILL alone reaps; same double KILLED |
| — | controls `ctl-*` (comment insertions in each mutated file) | | each row's selector | SURVIVED (must live) |
| — | firing control `fire-numstat-field1` | | `third-field-is-path` | KILLED (instrument fires) |


````text named-mutants-final-st-M3
j-numstat-name-field1 KILLED ^TestOperatorFinishMalformedNumstat$/^third-field-is-path$ --- FAIL: TestOperatorFinishMalformedNumstat (0.25s); --- FAIL: TestOperatorFinishMalformedNumstat/third-field-is-path (0.06s)
ctl-numstat-comment SURVIVED ^TestOperatorFinishMalformedNumstat$/^third-field-is-path$ 
j-claim-readiness-any KILLED ^TestOperatorClaimBeforeExpiry$/^mismatched_readiness$ --- FAIL: TestOperatorClaimBeforeExpiry (0.01s); --- FAIL: TestOperatorClaimBeforeExpiry/mismatched_readiness (0.00s)
own-claim-readiness-not-none KILLED ^TestOperatorClaimBeforeExpiry$/^mismatched_readiness$ --- FAIL: TestOperatorClaimBeforeExpiry (0.01s); --- FAIL: TestOperatorClaimBeforeExpiry/mismatched_readiness (0.00s)
own-claim-readiness-not-none@old-row SURVIVED ^TestOperatorClaimBeforeExpiry$/^readiness$ 
ctl-claim-comment SURVIVED ^TestOperatorClaimBeforeExpiry$/^mismatched_readiness$ 
j-liveRunner-nonce-only KILLED ^TestOperatorRunnerProcessHandoff$/^after-kill$/^same-nonce-other-generation$ --- FAIL: TestOperatorRunnerProcessHandoff (0.62s); --- FAIL: TestOperatorRunnerProcessHandoff/after-kill (0.62s); --- FAIL: TestOperatorRunnerProcessHandoff/after-kill/same-nonce-other-generation (0.00s)
j-liveRunner-nonce-only@after-exit KILLED ^TestOperatorRunnerProcessHandoff$/^after-exit$/^same-nonce-other-generation$ --- FAIL: TestOperatorRunnerProcessHandoff (0.61s); --- FAIL: TestOperatorRunnerProcessHandoff/after-exit (0.61s); --- FAIL: TestOperatorRunnerProcessHandoff/after-exit/same-nonce-other-generation (0.00s)
own-liveRunner-gen-only@new-row SURVIVED ^TestOperatorRunnerProcessHandoff$/^after-kill$/^same-nonce-other-generation$ 
ctl-liveRunner-comment SURVIVED ^TestOperatorRunnerProcessHandoff$/^after-kill$/^same-nonce-other-generation$ 
j-live-connected-only KILLED ^TestOperatorReviewDetachedLiveness$/^connected-and-superseded$ --- FAIL: TestOperatorReviewDetachedLiveness (0.11s); --- FAIL: TestOperatorReviewDetachedLiveness/connected-and-superseded (0.11s)
j-lateReply-guard-off KILLED ^TestOperatorReviewDetachedLiveness$/^closed-before-lost-reply$ --- FAIL: TestOperatorReviewDetachedLiveness (0.07s); --- FAIL: TestOperatorReviewDetachedLiveness/closed-before-lost-reply (0.07s)
j-focus-guard-off KILLED ^TestOperatorReviewDetachedLiveness$/^closed-before-lost-reply$ --- FAIL: TestOperatorReviewDetachedLiveness (0.07s); --- FAIL: TestOperatorReviewDetachedLiveness/closed-before-lost-reply (0.07s)
j-lateReply-guard-off@closed-current-after-post SURVIVED ^TestOperatorReviewDetachedLiveness$/^closed-current-after-post$ 
ctl-app-comment SURVIVED ^TestOperatorReviewDetachedLiveness$/^(connected-and-superseded|closed-before-lost-reply)$ 
own-outcome-run2 KILLED ^TestOperatorStartToPRInChrome$ --- FAIL: TestOperatorStartToPRInChrome (4.40s); --- FAIL: TestOperatorStartToPRInChrome/lost-reply-reconnect (3.56s)
r2-entry-off KILLED ^TestOperatorStartToPRInChrome$ --- FAIL: TestOperatorStartToPRInChrome (4.01s); --- FAIL: TestOperatorStartToPRInChrome/lost-reply-reconnect (3.28s)
ctl-outcome-comment SURVIVED ^TestOperatorStartToPRInChrome$ 
r2-pr-match-sha-ignored@identity KILLED ^TestFinishProductionGHIdentity$/^wrong-oid$ --- FAIL: TestFinishProductionGHIdentity (0.21s); --- FAIL: TestFinishProductionGHIdentity/wrong-oid (0.20s)
r2-pr-match-sha-ignored@chrome SURVIVED ^TestOperatorStartToPRInChrome$ 
m3-no-mock-keychain KILLED ^TestPasskeyBrowserConfinement$/^inherited-home-untouched$ --- FAIL: TestPasskeyBrowserConfinement (120.07s); --- FAIL: TestPasskeyBrowserConfinement/inherited-home-untouched (120.07s); --- FAIL: TestPasskeyBrowserConfinement/inherited-home-untouched/session (120.07s)
m3-inherit-home SURVIVED ^TestPasskeyBrowserConfinement$/^inherited-home-untouched$ 
m3-no-detached KILLED ^TestPasskeyBrowserConfinement$/^forced-expiry-reaps-tree$ --- FAIL: TestPasskeyBrowserConfinement (0.42s); --- FAIL: TestPasskeyBrowserConfinement/forced-expiry-reaps-tree (0.42s); --- FAIL: TestPasskeyBrowserConfinement/forced-expiry-reaps-tree/driver (0.42s)
m3-cleanup-pid-kill SURVIVED ^TestPasskeyBrowserConfinement$/^forced-expiry-reaps-tree$ 
m3-no-cleanup-kill KILLED ^TestPasskeyBrowserConfinement$/^forced-expiry-reaps-tree$ --- FAIL: TestPasskeyBrowserConfinement (6.20s); --- FAIL: TestPasskeyBrowserConfinement/forced-expiry-reaps-tree (6.20s)
ctl-mjs-comment SURVIVED ^TestPasskeyBrowserConfinement$ 
m3-no-drain SURVIVED ^TestPasskeyBrowserConfinement$/^forced-expiry-reaps-tree$ 
m3-pid-kill+no-drain KILLED ^TestPasskeyBrowserConfinement$/^forced-expiry-reaps-tree$ --- FAIL: TestPasskeyBrowserConfinement (0.59s); --- FAIL: TestPasskeyBrowserConfinement/forced-expiry-reaps-tree (0.59s)
FIRING_CONTROL fire-numstat-field1 KILLED ^TestOperatorFinishMalformedNumstat$/^third-field-is-path$ --- FAIL: TestOperatorFinishMalformedNumstat (0.28s); --- FAIL: TestOperatorFinishMalformedNumstat/third-field-is-path (0.06s)
NAMED_MUTANTS_MATCH
ALL_DONE
````

This is `named-mutants.sh <final st-M3> M3` as run by the `commit-M3` rehearsal (all 28 named mutants and the firing control, `NAMED_MUTANTS_MATCH`). Earlier runs: the same script on the pre-fix M3 stage (tag `NM-M3`) and the M3 set alone on the final stage (tag `NM-M3-final`) gave the same statuses (`mutants.ledger`).

### 5.2 Existing tests modified

| File | Change | Why |
|---|---|---|
| `host/store/operator_cas_test.go` | one table row + one setup block in `TestOperatorClaimBeforeExpiry` | M1 row; no existing row or assertion changed |
| `cmd/ailang-worldd/operator_finish_tree_test.go` | one subtest appended to `TestOperatorFinishMalformedNumstat` | M1 row; the refusal table is untouched |
| `cmd/ailang-worldd/operator_runner_process_test.go` | one subtest inserted before the existing `stale-runner` probe of `old` | M1 row; it asserts `allState` against the same `before` as its sibling |
| `host/surfacepage/operator_test.go` | two subtests appended to `TestOperatorReviewDetachedLiveness` | M1 rows; existing scripts untouched |
| `cmd/ailang-worldd/operator_finish_route_test.go` | fixture keeps each `/v1/commit` body (`commits`) | M2 oracle input; additive, no existing check changed (`-1` line is the constructor line re-emitted with one more field) |
| `cmd/ailang-worldd/operator_start_finish_chrome_test.go` | oracle block after the existing `finishWorldEvidence` check; imports | M2(b); nothing removed |
| `cmd/ailang-worldd/passkey_page_driver_test.go` | `startPasskeyBrowser` → `startPasskeyBrowserFrom(t, context.Background())`; `pid` field; cleanup kills and drains the process group instead of the pid | M3; the only behavioural change is the stronger reap (all callers unchanged) |
| `cmd/ailang-worldd/testdata/passkey_cdp.mjs` | mock keychain, own HOME, own process group, group kill on EOF | M3 |

No `t.Skip` added, no assertion deleted, weakened or made conditional.

### 5.3 Stem selectors

`$S/stem-list.txt` (182 lines, `pkg TestName`) from `$S/tools/stem-inventory.py` over the M3 changed list: every
test in a file whose stem matches a touched file's stem in its package, every test that drives `passkey_cdp.mjs`, and every
surfacepage test reading `app.js`/QUICKSTART/CSP/asset hashes plus every cmd QUICKSTART reader. The fabricated
`host/surfacepage TestS11mFabricatedStemControl` must read MISSING.

### 5.4 Explicit git identity

New commit-creating git calls in tests: **none.** The new rows reuse fixtures whose commits already pass
`-c user.name=Fixture -c user.email=fixture@invalid` (`operator_finish_tree_test.go:37`); the git wrapper in
`third-field-is-path` only reshapes `diff --numstat` output. New child processes: the `fixture-git` wrapper (reaped by
`g.git`'s bounded run), node + Chrome (reaped by `startPasskeyBrowser`'s cleanup, now by process group), and `node` for
the surfacepage scripts (`runOperatorScript`). None touches the real HOME (Chrome now runs with its own HOME), real
credentials, launchd, `gh`, a remote or `127.0.0.1:7644`.

## 6. Tools

Tools live in `$S/tools/` and are reproduced here; the apply block extracts `env.sh`, `accept.sh` and `snapshot.sh` from
these fences.

````bash env.sh
# shellcheck shell=bash
# S11m env (iteration 471). Sourced by every plan tool. Pinned binaries, no ambient tokens, and
# a fresh AILANG_STATE_DIR/AILANG_CACHE_DIR per go test run (gotest prints RC=<n> last).
export PATH=/opt/homebrew/bin:/usr/bin:/bin:/usr/sbin:/sbin
export AILANG_BIN=$HOME/.pinned-ailang/v0.64.1/ailang WORLD_PKG_AILANG_BIN=$HOME/.pinned-ailang/v0.64.1/ailang
export WORLD_REQUIRE_SSH_KEYGEN=1 WORLD_EXEC_NODE=/opt/homebrew/bin/node
export WORLD_TOOL_AILANG_BIN=$HOME/.pinned-ailang-tools/v0.64.1/ailang
export GOCACHE=$HOME/.cache/ailang-mission-go GOPROXY=off GIT_OPTIONAL_LOCKS=0
unset GOFLAGS GH_TOKEN GITHUB_TOKEN WORLD_PASSKEY_RECORD_DIR TMPDIR
STATE=$HOME/.ailang/state/world-iter471
S=$STATE/plan-scratch
B=42dbcaad55d7dcad5ee237a6e427c2b670e7ad44
WORKTREE=/Users/voightkampff/.ailang-slots/ailang-world/world/exec-1
BOUNDED=$STATE/bounded.py
CHROME_BIN="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
RUNROOT=${RUNROOT:-$STATE/exec-tmp}
mkdir -p "$RUNROOT"
gotest() {
  local tree=$1 secs=$2; shift 2
  local r; r=$(mktemp -d "$RUNROOT/run.XXXXXX") || return 2
  mkdir -m700 "$r/s" "$r/c"
  ( cd "$tree" && AILANG_STATE_DIR=$r/s AILANG_CACHE_DIR=$r/c python3 "$BOUNDED" "$secs" go test -count=1 "$@" )
  local rc=$?
  rm -rf -- "$r"
  echo "RC=$rc"
  return $rc
}
````

````bash accept.sh
#!/bin/bash
# accept.sh TREE M1|M2|M3 fast|chrome. fast: compile and vet the touched packages (native and
# GOOS=linux), gofmt, node --check, then the cumulative named rows with -v, each required to PASS by
# name. chrome: the milestone's Chrome rows with WORLD_CHROME and WORLD_REQUIRE_PASSKEY_BROWSER=1;
# any SKIP fails. ACCEPT_OK <M> <mode> last.
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
T=$(cd "$1" && pwd -P) || exit 2
M=$2 MODE=$3
case "$M" in M1|M2|M3) ;; *) echo "bad milestone"; exit 2;; esac
L=${EXEC_LOG_ROOT:-$RUNROOT}/accept-$M-$MODE.$$
mkdir -p "$L"
fail=0
need() { # need LOG NAME...: every named test or subtest PASSed in LOG
  local log=$1; shift
  for n in "$@"; do grep -Fq -- "--- PASS: $n " "$log" || { echo "MISSING PASS $n in $(basename "$log")"; fail=1; }; done
  if grep -q -- '--- SKIP' "$log"; then echo "SKIP in $(basename "$log")"; fail=1; fi
}
PKGS="./cmd/ailang-worldd/ ./host/store/ ./host/surfacepage/"
if [ "$MODE" = fast ]; then
  (cd "$T" && go vet $PKGS) > "$L/vet.log" 2>&1 || { echo "VET FAILED"; fail=1; }
  (cd "$T" && GOOS=linux go vet $PKGS) > "$L/vet-linux.log" 2>&1 || { echo "VET LINUX FAILED"; fail=1; }
  files=$(cd "$T" && ls cmd/ailang-worldd/*_test.go host/store/*_test.go host/surfacepage/*_test.go | wc -l)
  [ "$files" -gt 0 ] || { echo "EMPTY GOFMT INPUT"; fail=1; }
  out=$(cd "$T" && gofmt -l cmd/ailang-worldd host/store host/surfacepage)
  [ -z "$out" ] || { echo "GOFMT $out"; fail=1; }
  /opt/homebrew/bin/node --check "$T/cmd/ailang-worldd/testdata/passkey_cdp.mjs" || { echo "NODE CHECK FAILED"; fail=1; }
  gotest "$T" 900 -timeout 800s -v -run '^TestOperatorClaimBeforeExpiry$' ./host/store/ > "$L/store.log" 2>&1
  need "$L/store.log" TestOperatorClaimBeforeExpiry TestOperatorClaimBeforeExpiry/mismatched_readiness TestOperatorClaimBeforeExpiry/readiness
  gotest "$T" 900 -timeout 800s -v -run '^TestOperatorReviewDetachedLiveness$' ./host/surfacepage/ > "$L/surfacepage.log" 2>&1
  need "$L/surfacepage.log" TestOperatorReviewDetachedLiveness/connected-and-superseded TestOperatorReviewDetachedLiveness/closed-before-lost-reply \
    TestOperatorReviewDetachedLiveness/detached-and-superseded TestOperatorReviewDetachedLiveness/closed-current-after-post
  gotest "$T" 1200 -timeout 1100s -v -run '^(TestOperatorFinishMalformedNumstat|TestOperatorRunnerProcessHandoff|TestFinishProductionGHIdentity)$' ./cmd/ailang-worldd/ > "$L/cmd.log" 2>&1
  need "$L/cmd.log" TestOperatorFinishMalformedNumstat/third-field-is-path TestOperatorFinishMalformedNumstat/two-fields \
    TestOperatorRunnerProcessHandoff/after-exit/same-nonce-other-generation TestOperatorRunnerProcessHandoff/after-kill/same-nonce-other-generation \
    TestFinishProductionGHIdentity/wrong-oid
elif [ "$MODE" = chrome ]; then
  export WORLD_CHROME="$CHROME_BIN" WORLD_REQUIRE_PASSKEY_BROWSER=1
  case "$M" in
    M1) sel=''; names='';; # M1 adds no Chrome row
    M2) sel='^TestOperatorStartToPRInChrome$'; names="TestOperatorStartToPRInChrome/lost-reply-reconnect";;
    M3) sel='^(TestOperatorStartToPRInChrome|TestPasskeyBrowserConfinement|TestOperatorFinishWalkthroughInChrome)$'
        names="TestOperatorStartToPRInChrome/lost-reply-reconnect TestPasskeyBrowserConfinement/inherited-home-untouched TestPasskeyBrowserConfinement/forced-expiry-reaps-tree TestOperatorFinishWalkthroughInChrome";;
  esac
  if [ -n "$sel" ]; then
    gotest "$T" 1500 -timeout 1400s -v -run "$sel" ./cmd/ailang-worldd/ > "$L/chrome.log" 2>&1
    # shellcheck disable=SC2086
    need "$L/chrome.log" $names
  else
    echo "NO_CHROME_ROWS $M"
  fi
else
  echo "bad mode"; exit 2
fi
echo "ACCEPT_LOGS $L"
[ "$fail" = 0 ] || { echo "ACCEPT_FAILED $M $MODE"; exit 1; }
echo "ACCEPT_OK $M $MODE"
````

````bash snapshot.sh
#!/bin/bash
# snapshot.sh TREE M1|M2|M3. Cumulative snapshot of every file added or changed since the base
# export (repo-relative), plus DELETED, STATUS and MANIFEST.sha256. The two plan files and .git are
# excluded. SNAP_BASE names the base export; SNAP_PARENT overrides $STATE/snap. SNAPSHOT_OK <M> last.
set -euo pipefail
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
T=$(cd "$1" && pwd -P) || exit 2
M=$2
case "$M" in M1|M2|M3) ;; *) exit 2;; esac
BASE=${SNAP_BASE:?SNAP_BASE must name the base export}
[ -d "$BASE/cmd" ] || { echo "no base export $BASE"; exit 2; }
D="${SNAP_PARENT:-$STATE/snap}/$M"
[ ! -e "$D" ] && mkdir -p "$D" || { echo "snapshot already exists: $D"; exit 2; }
PLAN1=design_docs/planned/w-world-address-bar-verbs-v4s11m-sprint-plan.md
PLAN2=design_docs/planned/sprint_w-world-address-bar-verbs-v4s11m.json
list() (cd "$1" && find . -path ./.git -prune -o -type f -print | sed 's|^\./||' | grep -vxF -e "$PLAN1" -e "$PLAN2" | LC_ALL=C sort)
list "$BASE" > "$D/.base"
list "$T" > "$D/.tree"
[ -s "$D/.base" ] && [ -s "$D/.tree" ] || { echo "empty file list"; exit 2; }
: > "$D/STATUS"
comm -13 "$D/.base" "$D/.tree" | while IFS= read -r f; do echo "A $f" >> "$D/STATUS"; done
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

````bash guards.sh
#!/bin/bash
# guards.sh TREE OUTDIR [all|light]: whole-package guards; each leg's fail set via the controller's
# failset.py, compared with the controller's recorded base fail set. GUARD <leg> rc= fails= base= verdict=.
# GUARDS_OK last when every leg's fail set equals its base set (empty base set where none recorded).
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
tree=$1 out=$2 mode=${3:-all}
mkdir -p "$out"
bad=0 n=0
leg() {
  local tag=$1 base=$2 secs=$3; shift 3
  n=$((n+1))
  gotest "$tree" "$secs" "$@" > "$out/$tag.raw" 2>&1; local rc=$?
  python3 "$STATE/failset.py" "$out/$tag.raw" "$rc" > "$out/$tag.fails" 2> "$out/$tag.parser" || { echo "GUARD $tag PARSER-FAILURE"; bad=1; return; }
  local want=/dev/null; [ -n "$base" ] && [ -f "$STATE/base/$base.fails" ] && want="$STATE/base/$base.fails"
  if [ -n "$base" ] && [ ! -f "$STATE/base/$base.fails" ]; then echo "GUARD $tag MISSING-BASE $base"; bad=1; return; fi
  if cmp -s <(sort "$out/$tag.fails") <(sort "$want"); then v=SAME; else v=DIFFERENT; bad=1; fi
  echo "GUARD $tag rc=$rc fails=$(wc -l < "$out/$tag.fails" | tr -d ' ') base=$(basename "$want") verdict=$v load=[$(uptime | sed 's/.*averages: //')]"
}
leg surfacepage-plain surfacepage-plain 1200 -timeout 18m ./host/surfacepage/
leg store-plain store-plain 1700 -timeout 20m ./host/store/
leg lawratchet-plain lawratchet-plain 900 -timeout 14m ./host/lawratchet/
leg broker-subprocess "" 900 -timeout 14m -v -run '^TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential$' ./host/broker/
leg cmd-roots "" 900 -timeout 14m -v -run '^(TestSessionRootBudgets|TestProductionContextRoots)$' ./cmd/ailang-worldd/
if [ "$mode" = all ]; then
  leg verifygate-plain verifygate-plain 1700 -timeout 20m ./host/verifygate/
fi
for f in "$out"/broker-subprocess.raw "$out"/cmd-roots.raw; do
  grep -q -- '^--- PASS' "$f" || { echo "GUARD $(basename "$f") NO-TEST-RAN"; bad=1; }
done
[ "$n" -ge 5 ] || { echo "GUARD too few legs"; bad=1; }
[ "$bad" = 0 ] && echo GUARDS_OK || echo GUARDS_FAILED
````

````bash stem-check.sh
#!/bin/bash
# stem-check.sh TREE STEM_LIST OUTDIR: every listed test must exist in TREE (go test -list), the
# fabricated control must read MISSING, then each package's listed tests run once (no WORLD_CHROME:
# Chrome rows are the chrome-pair legs). STEM <pkg> rc= fails=<sorted fail set>. STEM_CHECK_DONE last.
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
tree=$1 list=$2 out=$3
mkdir -p "$out"
[ -s "$list" ] || { echo "EMPTY STEM LIST"; exit 2; }
unset WORLD_CHROME WORLD_REQUIRE_PASSKEY_BROWSER
missing=0
{ cat "$list"; echo "host/surfacepage TestS11mFabricatedStemControl"; } > "$out/probe.txt"
for pkg in $(awk '{print $1}' "$out/probe.txt" | sort -u); do
  (cd "$tree" && go test -list '.*' "./$pkg/") > "$out/list.$(echo "$pkg" | tr / _)" 2>&1
done
while read -r pkg name; do
  if grep -qx "$name" "$out/list.$(echo "$pkg" | tr / _)"; then st=PRESENT; else st=MISSING; fi
  if [ "$name" = TestS11mFabricatedStemControl ]; then
    echo "STEM_CONTROL $pkg $name $st"; [ "$st" = MISSING ] || missing=1
  elif [ "$st" = MISSING ]; then echo "STEM_MISSING $pkg $name"; missing=1; fi
done < "$out/probe.txt"
for pkg in $(awk '{print $1}' "$list" | sort -u); do
  names=$(awk -v p="$pkg" '$1==p{print $2}' "$list" | paste -sd'|' -)
  tag=$(echo "$pkg" | tr / _)
  gotest "$tree" 2400 -timeout 2200s -run "^($names)\$" "./$pkg/" > "$out/run.$tag" 2>&1
  rc=$?
  echo "STEM $pkg rc=$rc tests=$(awk -v p="$pkg" '$1==p' "$list" | wc -l | tr -d ' ') fails=$(grep -E '^--- FAIL' "$out/run.$tag" | awk '{print $3}' | sort | paste -sd, -)"
done
[ "$missing" = 0 ] && echo STEM_PRESENCE_OK || echo STEM_PRESENCE_FAILED
echo STEM_CHECK_DONE
````

````bash race.sh
#!/bin/bash
# race.sh BASE_TREE STAGE_TREE OUTDIR [N=3]: N alternating base/stage -race readings of the touched
# rows per package (CI shape: no WORLD_CHROME, so Chrome rows skip as in CI). RACE <pkg> <k> <side>
# pkgsecs= rc= load=; then RACE_DELTA <pkg> min_base= min_stage= delta=. RACE_DONE last.
set -u
TOOLS=$(cd "$(dirname "$0")" && pwd -P) || exit 2
. "$TOOLS/env.sh"
base=$1 stage=$2 out=$3 n=${4:-3}
mkdir -p "$out"
unset WORLD_CHROME WORLD_REQUIRE_PASSKEY_BROWSER
sel_cmd='^(TestOperatorFinishMalformedNumstat|TestOperatorRunnerProcessHandoff|TestPasskeyBrowserConfinement|TestOperatorStartToPRInChrome|TestFinishProductionGHIdentity)$'
sel_store='^TestOperatorClaimBeforeExpiry$'
sel_sp='^TestOperatorReviewDetachedLiveness$'
for k in $(seq 1 "$n"); do
  if [ $((k % 2)) = 1 ]; then order="base stage"; else order="stage base"; fi
  for side in $order; do
    tree=$base; [ "$side" = stage ] && tree=$stage
    for leg in cmd/ailang-worldd:$sel_cmd host/store:$sel_store host/surfacepage:$sel_sp; do
      pkg=${leg%%:*} sel=${leg#*:}
      log="$out/$(echo "$pkg" | tr / _).$k.$side"
      gotest "$tree" 1500 -race -timeout 1400s -run "$sel" "./$pkg/" > "$log" 2>&1; rc=$?
      secs=$(grep -E "^ok[[:space:]]" "$log" | awk '{print $3}' | tr -d s)
      echo "RACE $pkg $k $side pkgsecs=${secs:-NA} rc=$rc load=[$(uptime | sed 's/.*averages: //')]" | tee -a "$out/summary.txt"
    done
  done
done
python3 - "$out/summary.txt" <<'PY'
import sys,re,collections
v=collections.defaultdict(lambda: collections.defaultdict(list))
for l in open(sys.argv[1]):
    m=re.match(r'RACE (\S+) \d+ (\w+) pkgsecs=([\d.]+) rc=0',l)
    if m: v[m[1]][m[2]].append(float(m[3]))
for pkg,d in v.items():
    if d['base'] and d['stage']:
        print(f"RACE_DELTA {pkg} min_base={min(d['base']):.3f} min_stage={min(d['stage']):.3f} delta={min(d['stage'])-min(d['base']):+.3f}")
PY
echo RACE_DONE
````

````bash chrome-pair.sh
#!/bin/bash
# chrome-pair.sh BASE_TREE STAGE_TREE PKG TESTLIST N OUTDIR: N alternating base/stage readings of every
# Chrome test in PKG with WORLD_CHROME set. Writes <OUTDIR>/<k>-<base|stage>.log and one summary line
# per reading: READING k side secs rc pass fail skip load. PAIRS_DONE last.
set -u
. "$HOME/.ailang/state/world-iter471/plan-scratch/env.sh"
base=$1 stage=$2 pkg=$3 list=$4 n=$5 out=$6
mkdir -p "$out"
names=$(paste -sd'|' "$list")
[ -n "$names" ] || { echo "EMPTY TEST LIST"; exit 2; }
export WORLD_CHROME="$CHROME_BIN" WORLD_REQUIRE_PASSKEY_BROWSER=1
for k in $(seq 1 "$n"); do
  if [ $((k % 2)) = 1 ]; then order="base stage"; else order="stage base"; fi
  for side in $order; do
    tree=$base; [ "$side" = stage ] && tree=$stage
    load=$(uptime | sed 's/.*averages: //')
    t0=$(date +%s)
    gotest "$tree" 2400 -timeout 2200s -v -run "^($names)\$" "./$pkg/" > "$out/$k-$side.log" 2>&1
    rc=$?
    t1=$(date +%s)
    p=$(grep -c -- '^--- PASS' "$out/$k-$side.log"); f=$(grep -c -- '^--- FAIL' "$out/$k-$side.log"); s=$(grep -c -- '--- SKIP' "$out/$k-$side.log")
    echo "READING $k $side secs=$((t1-t0)) rc=$rc pass=$p fail=$f skip=$s load=[$load]" | tee -a "$out/summary.txt"
  done
done
echo PAIRS_DONE | tee -a "$out/summary.txt"
````

````bash named-mutants.sh
#!/bin/bash
# named-mutants.sh TREE [M1|M2|M3]: copies TREE, re-runs every named mutant of the milestones up to M
# (default M3) from named-mutants.json against its named selector, prints one
# '<id> KILLED|SURVIVED|INSTRUMENT-FAILURE <selector>' line each, then the firing control (an edit
# that must be KILLED), a MATCH/MISMATCH summary against each mutant's expected status, ALL_DONE last.
set -u
S=$HOME/.ailang/state/world-iter471/plan-scratch
tree=$1 upto=${2:-M3}
[ -d "$tree/cmd" ] || { echo "no tree"; exit 2; }
spec=$S/named-mutants.json
w=$(mktemp -d "$S/nm.XXXXXX"); cp -R "$tree/." "$w/"
ids=$(python3 -c 'import json,sys; up=sys.argv[2]; print(" ".join(m["id"] for m in json.load(open(sys.argv[1])) if m["milestone"]<=up and m["milestone"].startswith("M")))' "$spec" "$upto")
[ -n "$ids" ] || { echo "EMPTY MUTANT LIST"; exit 2; }
out=$w.out
# shellcheck disable=SC2086
LEDGER=$S/mutants.ledger python3 "$S/mut.py" "$spec" "$w" "NM-$upto" $ids | tee "$out"
LEDGER=$S/mutants.ledger python3 "$S/mut.py" "$S/firing-control.json" "$w" "NM-FIRE" | sed 's/^/FIRING_CONTROL /' | tee -a "$out"
python3 - "$spec" "$out" <<'PY'
import json,sys
want={m["id"]:m["expect"] for m in json.load(open(sys.argv[1]))}
bad=[]
for line in open(sys.argv[2]):
    p=line.split()
    if not p: continue
    if p[0]=="FIRING_CONTROL":
        if p[2]!="KILLED": bad.append("firing control "+p[2])
        continue
    if p[0] in want and p[1]!=want[p[0]]: bad.append(f"{p[0]} got {p[1]} want {want[p[0]]}")
print("NAMED_MUTANTS_MATCH" if not bad else "NAMED_MUTANTS_MISMATCH "+"; ".join(bad))
PY
rm -rf -- "$w"
echo ALL_DONE
````

````python mut.py
#!/usr/bin/env python3
"""mut.py SPEC.json TREE LEDGER_TAG [id ...]
Applies each named mutant (every edit must match exactly once), compile-checks the package,
runs the named selector with -v, restores bytes (hash-asserted), and prints one line
  <id> KILLED|SURVIVED|INSTRUMENT-FAILURE <selector> <detail>
Appends '<tag> <id> <selector> <status>' to $LEDGER (default $S/mutants.ledger)."""
import sys, os, json, subprocess, hashlib
from pathlib import Path
S = Path(os.environ["HOME"]) / ".ailang/state/world-iter471/plan-scratch"
spec, tree, tag = sys.argv[1], Path(sys.argv[2]), sys.argv[3]
want = set(sys.argv[4:])
LED = Path(os.environ.get("LEDGER", str(S / "mutants.ledger")))
muts = json.load(open(spec))
if not muts: print("EMPTY SPEC"); sys.exit(2)
def sh(args, env):
    r = subprocess.run(["/bin/bash", "-c", '. "$0/env.sh"; gotest "$@"', str(S), str(tree)] + args,
                       capture_output=True, text=True, env=env)
    return r.stdout + r.stderr
ran = 0
for m in muts:
    if want and m["id"] not in want: continue
    ran += 1
    mid, sel = m["id"], m["run"]
    def led(st, detail=""):
        line = f'{m.get("milestone","-")} {mid} {sel} {st}'
        open(LED, "a").write(f"{tag} {line}\n")
        print(f"{mid} {st} {sel} {detail}"[:400], flush=True)
    files = {}
    status = None
    try:
        cur = {}
        for path, old, new in m["edits"]:
            if path not in files:
                files[path] = (tree / path).read_bytes(); cur[path] = files[path].decode()
            n = cur[path].count(old)
            if n != 1:
                status = ("INSTRUMENT-FAILURE", f"pattern-count={n} in {path}"); break
            cur[path] = cur[path].replace(old, new, 1)
        if status is None:
            for p, v in cur.items(): (tree / p).write_text(v)
            if any(hashlib.sha256((tree / p).read_bytes()).digest() == hashlib.sha256(files[p]).digest() for p in files):
                status = ("INSTRUMENT-FAILURE", "hash-same")
        if status is None:
            env = dict(os.environ)
            c = sh(["600", "-run", "^$", "./" + m["pkg"] + "/"], env)
            if "RC=0" not in c:
                status = ("INSTRUMENT-FAILURE", "no-compile " + c[-300:].replace("\n", " "))
        if status is None:
            if m.get("chrome"):
                env["WORLD_CHROME"] = "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
                env["WORLD_REQUIRE_PASSKEY_BROWSER"] = "1"
            out = sh([str(m.get("secs", 600)), "-timeout", str(m.get("secs", 600) - 30) + "s", "-v", "-run", sel, "./" + m["pkg"] + "/"], env)
            (S / "mutlogs").mkdir(exist_ok=True)
            (S / "mutlogs" / f"{tag}.{mid}.log").write_text(out)
            fails = [l.strip() for l in out.splitlines() if "--- FAIL" in l]
            skips = [l.strip() for l in out.splitlines() if "--- SKIP" in l]
            if "no tests to run" in out:
                status = ("INSTRUMENT-FAILURE", "no tests to run")
            elif skips and m.get("chrome"):
                status = ("INSTRUMENT-FAILURE", "skip " + skips[0])
            elif "RC=0" in out:
                status = ("SURVIVED", "")
            elif fails or "BOUND EXCEEDED" in out or "panic:" in out:
                status = ("KILLED", "; ".join(fails[-3:]) or "bound/panic")
            else:
                status = ("INSTRUMENT-FAILURE", "nonzero-without-FAIL " + out[-200:].replace("\n", " "))
    finally:
        for p, v in files.items():
            (tree / p).write_bytes(v)
            assert hashlib.sha256((tree / p).read_bytes()).digest() == hashlib.sha256(v).digest()
    led(*status)
if ran == 0: print("NO MUTANT SELECTED"); sys.exit(2)
````

````python stem-inventory.py
"""stem-inventory.py TREE CHANGED_LIST: 'pkg TestName' for every test whose file stem matches a
touched file's stem in its package, every test that reads app.js / QUICKSTART / CSP / asset hashes in
host/surfacepage and cmd/ailang-worldd, and every test that drives testdata/passkey_cdp.mjs."""
import re, sys
from pathlib import Path
tree, lst = Path(sys.argv[1]), Path(sys.argv[2])
changed = [l for l in lst.read_text().splitlines() if l]
if not changed: sys.exit("empty changed list")
out = set()
def tests(f):
    return re.findall(r'^func (Test\w+)\(t \*testing\.T\)', f.read_text(), re.M)
for c in changed:
    p = Path(c)
    pkg = p.parent if p.parent.name != "testdata" else p.parent.parent
    stem = p.name.split(".")[0].removesuffix("_test")
    stem = re.sub(r'_(darwin|linux)$', '', stem)
    for f in sorted((tree / pkg).glob("*_test.go")):
        s = f.name.removesuffix("_test.go")
        if s == stem or s.startswith(stem + "_"):
            out.update((str(pkg), t) for t in tests(f))
    if p.name.endswith(".mjs"):
        for f in sorted((tree / pkg).glob("*_test.go")):
            if "startPasskeyBrowser" in f.read_text():
                out.update((str(pkg), t) for t in tests(f))
for pkg, pat in (("host/surfacepage", r'AppScript|app\.js|QUICKSTART|Content-Security-Policy|sha256'),
                 ("cmd/ailang-worldd", r'QUICKSTART')):
    for f in sorted((tree / pkg).glob("*_test.go")):
        if re.search(pat, f.read_text()):
            out.update((pkg, t) for t in tests(f))
for pkg, t in sorted(out):
    print(pkg, t)
````

````python mkpatch.py
"""mkpatch.py OLD_TREE NEW_TREE CHANGED_LIST OUT.patch: unified diffs (a/ b/ labels, -N for new
files) over the listed repo-relative files, and a numstat on stdout (added deleted path)."""
import subprocess, sys
from pathlib import Path
old, new, lst, out = Path(sys.argv[1]), Path(sys.argv[2]), Path(sys.argv[3]), Path(sys.argv[4])
files = [l for l in lst.read_text().splitlines() if l]
if not files:
    sys.exit("empty changed list")
parts, total = [], [0, 0]
for f in files:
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

````text changed-M1
cmd/ailang-worldd/operator_finish_tree_test.go
cmd/ailang-worldd/operator_runner_process_test.go
host/store/operator_cas_test.go
host/surfacepage/operator_test.go
````

````text changed-M2
cmd/ailang-worldd/operator_finish_route_test.go
cmd/ailang-worldd/operator_finish_tree_test.go
cmd/ailang-worldd/operator_runner_process_test.go
cmd/ailang-worldd/operator_start_finish_chrome_test.go
host/store/operator_cas_test.go
host/surfacepage/operator_test.go
````

````text changed-M3
cmd/ailang-worldd/operator_finish_route_test.go
cmd/ailang-worldd/operator_finish_tree_test.go
cmd/ailang-worldd/operator_runner_process_test.go
cmd/ailang-worldd/operator_start_finish_chrome_test.go
cmd/ailang-worldd/passkey_page_driver_confine_darwin_test.go
cmd/ailang-worldd/passkey_page_driver_test.go
cmd/ailang-worldd/testdata/passkey_cdp.mjs
host/store/operator_cas_test.go
host/surfacepage/operator_test.go
````

## 7. Executor and snapshot contract

Start from the product tree at B (HEAD = B with the plan files untracked, or a descendant whose diff from B is exactly the
two plan files). Run the block verbatim; it uses `/usr/bin/patch -p1 -E` only, prints `APPLY_OK`, `ACCEPT_OK <M> fast`,
`SNAPSHOT_OK` per milestone and `FINAL_APPLY_RC 0` last. Logs: `$HOME/.ailang/state/world-iter471/exec-logs/`; snapshots:
`$HOME/.ailang/state/world-iter471/snap/<M>/`. `PLAN_APPLY_MODE=rehearsal` applies to a fresh export under `$S/rt-apply`
and additionally compares each milestone with `$S/st-M<k>` (`diff -r`).

````bash extract-apply
PLAN=design_docs/planned/w-world-address-bar-verbs-v4s11m-sprint-plan.md
awk -v marker='````bash apply' '$0==marker{f=1;next} f && $0=="````"{exit} f{print}' "$PLAN" | /bin/bash
````

````bash apply
(
set -euo pipefail
export GIT_OPTIONAL_LOCKS=0
B=42dbcaad55d7dcad5ee237a6e427c2b670e7ad44
WT=/Users/voightkampff/.ailang-slots/ailang-world/world/exec-1
STATE="$HOME/.ailang/state/world-iter471"
S="$STATE/plan-scratch"
PLAN="$WT/design_docs/planned/w-world-address-bar-verbs-v4s11m-sprint-plan.md"
trap 'r=$?; printf "FINAL_APPLY_RC %s\n" "$r"' EXIT
head=$(git -C "$WT" rev-parse HEAD)
if [ "$head" != "$B" ]; then
  git -C "$WT" merge-base --is-ancestor "$B" "$head"
  expected=$(printf '%s\n' \
    design_docs/planned/sprint_w-world-address-bar-verbs-v4s11m.json \
    design_docs/planned/w-world-address-bar-verbs-v4s11m-sprint-plan.md)
  actual=$(git -C "$WT" diff --name-only --no-renames "$B" "$head" | LC_ALL=C sort)
  test "$actual" = "$expected"
fi
printf 'APPLY_START_HEAD %s BASE %s\n' "$head" "$B"
test -z "$(git -C "$WT" status --porcelain --untracked-files=all -- cmd host docs app design_docs/sketches scripts)"
test -f "$PLAN"
case "${PLAN_APPLY_MODE:-executor}" in
  rehearsal)
    mkdir -p "$S/rt-apply"
    R=$(mktemp -d "$S/rt-apply/run.XXXXXX")
    T="$R/export"
    SNAPROOT="$R/snap"
    mkdir "$T"
    git -C "$WT" archive "$B" | tar -xf - -C "$T"
    ;;
  executor)
    T="$WT"
    mkdir -p "$STATE/exec-logs"
    R=$(mktemp -d "$STATE/exec-logs/apply.XXXXXX")
    SNAPROOT="$STATE/snap"
    ;;
  *) exit 2;;
esac
export EXEC_LOG_ROOT="$R/logs"
BASE="$R/base"
TOOLS="$R/tools"
mkdir "$BASE" "$TOOLS" "$EXEC_LOG_ROOT"
git -C "$WT" archive "$B" | tar -xf - -C "$BASE"
printf 'APPLY_LOG_ROOT %s\nAPPLY_TREE %s\n' "$R" "$T"
extract() {
  awk -v marker="$1" '
    $0 == marker { ++n; on=1; next }
    on && $0 == "````" { on=0; ++complete; next }
    on { print }
    END { if (n != 1 || complete != 1 || on) exit 2 }
  ' "$PLAN" > "$2"
  test -s "$2"
}
fence='````'
for name in env.sh accept.sh snapshot.sh; do extract "${fence}bash $name" "$TOOLS/$name"; done
for m in M1 M2 M3; do
  extract "${fence}text changed-$m" "$TOOLS/changed-$m"
  extract "${fence}diff $m" "$R/$m.patch"
  (cd "$T" && umask 022 && /usr/bin/patch -p1 -E < "$R/$m.patch") | tee "$R/patch-$m.log"
  if grep -Eiq 'offset|fuzz|FAILED|reject|malformed' "$R/patch-$m.log"; then exit 2; fi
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
# commit-M1: the controller's pre-commit test fence for M1 on the executor's tree (PLAN_REHEARSE=1: $S/st-M1).
set -u
TOOL_HOME="$HOME/.ailang/state/world-iter471/plan-scratch/tools"
. "$TOOL_HOME/env.sh"
M=M1
T="$WORKTREE"; [ "${PLAN_REHEARSE:-0}" = 1 ] && T="$S/st-$M"
L=$(mktemp -d "$STATE/exec-logs/commit-$M.XXXXXX") || exit 2
fast=0 chrome=0 stem=0 guards=0 named=0
EXEC_LOG_ROOT="$L" /bin/bash "$TOOL_HOME/accept.sh" "$T" "$M" fast > "$L/fast.log" 2>&1 || fast=$?
# Chrome rows: WORLD_CHROME and WORLD_REQUIRE_PASSKEY_BROWSER=1 are set inside accept.sh chrome; a SKIP fails.
EXEC_LOG_ROOT="$L" /bin/bash "$TOOL_HOME/accept.sh" "$T" "$M" chrome > "$L/chrome.log" 2>&1 || chrome=$?
/bin/bash "$TOOL_HOME/stem-check.sh" "$T" "$S/stem-list-$M.txt" "$L/stem" > "$L/stem.log" 2>&1 || stem=$?
grep -q '^STEM_PRESENCE_OK' "$L/stem.log" || stem=1
# No new red: every stem fail must be in the recorded base stem fail set (row-271 DemoSeed e2e).
python3 - "$L/stem.log" "$S/stem-base.out" <<'PY' || stem=1
import sys
def fails(p):
    out = {}
    for l in open(p):
        if l.startswith("STEM ") and " fails=" in l:
            out[l.split()[1]] = set(filter(None, l.rsplit(" fails=", 1)[1].strip().split(",")))
    return out
st, base = fails(sys.argv[1]), fails(sys.argv[2])
if not st: sys.exit("no STEM lines")
new = {k: sorted(v - base.get(k, set())) for k, v in st.items() if v - base.get(k, set())}
print("STEM_NEW_REDS", new if new else "none")
sys.exit(1 if new else 0)
PY
cat "$L"/fast.log "$L"/chrome.log | grep -E '^(ACCEPT_|MISSING|SKIP)'; grep -E '^STEM' "$L/stem.log"
[ -f "$L/guards.log" ] && grep -E '^GUARD' "$L/guards.log"
[ -f "$L/named.log" ] && grep -E '^NAMED_MUTANTS' "$L/named.log"
printf 'COMMIT_RESULTS %s fast=%s chrome=%s stem=%s guards=%s named=%s logs=%s\n' "$M" "$fast" "$chrome" "$stem" "$guards" "$named" "$L"
[ "$fast" = 0 ] && [ "$chrome" = 0 ] && [ "$stem" = 0 ] && [ "$guards" = 0 ] && [ "$named" = 0 ] || exit 1
echo "COMMIT_TEST_OK $M"
````

````bash commit-M2
#!/bin/bash
# commit-M2: the controller's pre-commit test fence for M2 on the executor's tree (PLAN_REHEARSE=1: $S/st-M2).
set -u
TOOL_HOME="$HOME/.ailang/state/world-iter471/plan-scratch/tools"
. "$TOOL_HOME/env.sh"
M=M2
T="$WORKTREE"; [ "${PLAN_REHEARSE:-0}" = 1 ] && T="$S/st-$M"
L=$(mktemp -d "$STATE/exec-logs/commit-$M.XXXXXX") || exit 2
fast=0 chrome=0 stem=0 guards=0 named=0
EXEC_LOG_ROOT="$L" /bin/bash "$TOOL_HOME/accept.sh" "$T" "$M" fast > "$L/fast.log" 2>&1 || fast=$?
# Chrome rows: WORLD_CHROME and WORLD_REQUIRE_PASSKEY_BROWSER=1 are set inside accept.sh chrome; a SKIP fails.
EXEC_LOG_ROOT="$L" /bin/bash "$TOOL_HOME/accept.sh" "$T" "$M" chrome > "$L/chrome.log" 2>&1 || chrome=$?
/bin/bash "$TOOL_HOME/stem-check.sh" "$T" "$S/stem-list-$M.txt" "$L/stem" > "$L/stem.log" 2>&1 || stem=$?
grep -q '^STEM_PRESENCE_OK' "$L/stem.log" || stem=1
# No new red: every stem fail must be in the recorded base stem fail set (row-271 DemoSeed e2e).
python3 - "$L/stem.log" "$S/stem-base.out" <<'PY' || stem=1
import sys
def fails(p):
    out = {}
    for l in open(p):
        if l.startswith("STEM ") and " fails=" in l:
            out[l.split()[1]] = set(filter(None, l.rsplit(" fails=", 1)[1].strip().split(",")))
    return out
st, base = fails(sys.argv[1]), fails(sys.argv[2])
if not st: sys.exit("no STEM lines")
new = {k: sorted(v - base.get(k, set())) for k, v in st.items() if v - base.get(k, set())}
print("STEM_NEW_REDS", new if new else "none")
sys.exit(1 if new else 0)
PY
cat "$L"/fast.log "$L"/chrome.log | grep -E '^(ACCEPT_|MISSING|SKIP)'; grep -E '^STEM' "$L/stem.log"
[ -f "$L/guards.log" ] && grep -E '^GUARD' "$L/guards.log"
[ -f "$L/named.log" ] && grep -E '^NAMED_MUTANTS' "$L/named.log"
printf 'COMMIT_RESULTS %s fast=%s chrome=%s stem=%s guards=%s named=%s logs=%s\n' "$M" "$fast" "$chrome" "$stem" "$guards" "$named" "$L"
[ "$fast" = 0 ] && [ "$chrome" = 0 ] && [ "$stem" = 0 ] && [ "$guards" = 0 ] && [ "$named" = 0 ] || exit 1
echo "COMMIT_TEST_OK $M"
````

````bash commit-M3
#!/bin/bash
# commit-M3: the controller's pre-commit test fence for M3 on the executor's tree (PLAN_REHEARSE=1: $S/st-M3).
set -u
TOOL_HOME="$HOME/.ailang/state/world-iter471/plan-scratch/tools"
. "$TOOL_HOME/env.sh"
M=M3
T="$WORKTREE"; [ "${PLAN_REHEARSE:-0}" = 1 ] && T="$S/st-$M"
L=$(mktemp -d "$STATE/exec-logs/commit-$M.XXXXXX") || exit 2
fast=0 chrome=0 stem=0 guards=0 named=0
EXEC_LOG_ROOT="$L" /bin/bash "$TOOL_HOME/accept.sh" "$T" "$M" fast > "$L/fast.log" 2>&1 || fast=$?
# Chrome rows: WORLD_CHROME and WORLD_REQUIRE_PASSKEY_BROWSER=1 are set inside accept.sh chrome; a SKIP fails.
EXEC_LOG_ROOT="$L" /bin/bash "$TOOL_HOME/accept.sh" "$T" "$M" chrome > "$L/chrome.log" 2>&1 || chrome=$?
/bin/bash "$TOOL_HOME/stem-check.sh" "$T" "$S/stem-list-$M.txt" "$L/stem" > "$L/stem.log" 2>&1 || stem=$?
grep -q '^STEM_PRESENCE_OK' "$L/stem.log" || stem=1
# No new red: every stem fail must be in the recorded base stem fail set (row-271 DemoSeed e2e).
python3 - "$L/stem.log" "$S/stem-base.out" <<'PY' || stem=1
import sys
def fails(p):
    out = {}
    for l in open(p):
        if l.startswith("STEM ") and " fails=" in l:
            out[l.split()[1]] = set(filter(None, l.rsplit(" fails=", 1)[1].strip().split(",")))
    return out
st, base = fails(sys.argv[1]), fails(sys.argv[2])
if not st: sys.exit("no STEM lines")
new = {k: sorted(v - base.get(k, set())) for k, v in st.items() if v - base.get(k, set())}
print("STEM_NEW_REDS", new if new else "none")
sys.exit(1 if new else 0)
PY
/bin/bash "$TOOL_HOME/guards.sh" "$T" "$L/guards" all > "$L/guards.log" 2>&1 || guards=$?
grep -qx GUARDS_OK "$L/guards.log" || guards=1
/bin/bash "$S/named-mutants.sh" "$T" M3 > "$L/named.log" 2>&1 || named=$?
grep -qx NAMED_MUTANTS_MATCH "$L/named.log" || named=1
cat "$L"/fast.log "$L"/chrome.log | grep -E '^(ACCEPT_|MISSING|SKIP)'; grep -E '^STEM' "$L/stem.log"
[ -f "$L/guards.log" ] && grep -E '^GUARD' "$L/guards.log"
[ -f "$L/named.log" ] && grep -E '^NAMED_MUTANTS' "$L/named.log"
printf 'COMMIT_RESULTS %s fast=%s chrome=%s stem=%s guards=%s named=%s logs=%s\n' "$M" "$fast" "$chrome" "$stem" "$guards" "$named" "$L"
[ "$fast" = 0 ] && [ "$chrome" = 0 ] && [ "$stem" = 0 ] && [ "$guards" = 0 ] && [ "$named" = 0 ] || exit 1
echo "COMMIT_TEST_OK $M"
````

Expected cumulative numstat after each commit: §1.2 fences. The controller commits M1, M2, M3 in order from the snapshots.

````text executor-rehearsal
APPLY_START_HEAD 42dbcaad55d7dcad5ee237a6e427c2b670e7ad44 BASE 42dbcaad55d7dcad5ee237a6e427c2b670e7ad44
APPLY_LOG_ROOT /Users/voightkampff/.ailang/state/world-iter471/plan-scratch/rt-apply/run.2DgLyQ
APPLY_TREE /Users/voightkampff/.ailang/state/world-iter471/plan-scratch/rt-apply/run.2DgLyQ/export
APPLY_OK M1
ACCEPT_LOGS /Users/voightkampff/.ailang/state/world-iter471/plan-scratch/rt-apply/run.2DgLyQ/logs/accept-M1-fast.59837
ACCEPT_OK M1 fast
SNAPSHOT_FILES M1 status=4 deleted=0 manifest=4
SNAPSHOT_OK M1
ROUND_TRIP_OK M1 diff-r=0
APPLY_OK M2
ACCEPT_LOGS /Users/voightkampff/.ailang/state/world-iter471/plan-scratch/rt-apply/run.2DgLyQ/logs/accept-M2-fast.63071
ACCEPT_OK M2 fast
SNAPSHOT_FILES M2 status=6 deleted=0 manifest=6
SNAPSHOT_OK M2
ROUND_TRIP_OK M2 diff-r=0
APPLY_OK M3
ACCEPT_LOGS /Users/voightkampff/.ailang/state/world-iter471/plan-scratch/rt-apply/run.2DgLyQ/logs/accept-M3-fast.65202
ACCEPT_OK M3 fast
SNAPSHOT_FILES M3 status=9 deleted=0 manifest=9
SNAPSHOT_OK M3
ROUND_TRIP_OK M3 diff-r=0
FINAL_APPLY_RC 0
````

The block above was extracted with the `extract-apply` awk to `$S/extracted-apply.sh` (`cmp` with the source: identical) and run by `/bin/bash` from the worktree with `PLAN_APPLY_MODE=rehearsal`. Commit fences rehearsed with `PLAN_REHEARSE=1` (stage trees; their logs are the three `commit-M*.*` directories already in
`$STATE/exec-logs/` — planner rehearsal, not executor output; `$STATE/snap/` does not exist yet):

````text commit-M1-rehearsal
STEM_NEW_REDS none
ACCEPT_LOGS /Users/voightkampff/.ailang/state/world-iter471/exec-logs/commit-M1.cTn3hA/accept-M1-fast.28489
ACCEPT_OK M1 fast
ACCEPT_LOGS /Users/voightkampff/.ailang/state/world-iter471/exec-logs/commit-M1.cTn3hA/accept-M1-chrome.30327
ACCEPT_OK M1 chrome
STEM_CONTROL host/surfacepage TestS11mFabricatedStemControl MISSING
STEM cmd/ailang-worldd rc=1 tests=85 fails=TestDemoSeedApprovalPacket,TestDemoSeedEndToEnd,TestDemoSeedManifestReferences,TestDemoSeedProofStage,TestDemoSeedReadTestCheck,TestDemoSeedRejectsToolReportRefusals,TestDemoSeedRosterKindMismatchRefuses,TestDemoSeedWhyNamedLinks
STEM host/store rc=0 tests=4 fails=
STEM host/surfacepage rc=0 tests=54 fails=
STEM_PRESENCE_OK
STEM_CHECK_DONE
COMMIT_RESULTS M1 fast=0 chrome=0 stem=0 guards=0 named=0 logs=/Users/voightkampff/.ailang/state/world-iter471/exec-logs/commit-M1.cTn3hA
COMMIT_TEST_OK M1
````

````text commit-M2-rehearsal
STEM_NEW_REDS none
ACCEPT_LOGS /Users/voightkampff/.ailang/state/world-iter471/exec-logs/commit-M2.S7lgI1/accept-M2-fast.28488
ACCEPT_OK M2 fast
ACCEPT_LOGS /Users/voightkampff/.ailang/state/world-iter471/exec-logs/commit-M2.S7lgI1/accept-M2-chrome.30364
ACCEPT_OK M2 chrome
STEM_CONTROL host/surfacepage TestS11mFabricatedStemControl MISSING
STEM cmd/ailang-worldd rc=1 tests=86 fails=TestDemoSeedApprovalPacket,TestDemoSeedEndToEnd,TestDemoSeedManifestReferences,TestDemoSeedProofStage,TestDemoSeedReadTestCheck,TestDemoSeedRejectsToolReportRefusals,TestDemoSeedRosterKindMismatchRefuses,TestDemoSeedWhyNamedLinks
STEM host/store rc=0 tests=4 fails=
STEM host/surfacepage rc=0 tests=54 fails=
STEM_PRESENCE_OK
STEM_CHECK_DONE
COMMIT_RESULTS M2 fast=0 chrome=0 stem=0 guards=0 named=0 logs=/Users/voightkampff/.ailang/state/world-iter471/exec-logs/commit-M2.S7lgI1
COMMIT_TEST_OK M2
````

````text commit-M3-rehearsal
STEM_NEW_REDS none
ACCEPT_LOGS /Users/voightkampff/.ailang/state/world-iter471/exec-logs/commit-M3.x4pAsI/accept-M3-fast.50367
ACCEPT_OK M3 fast
ACCEPT_LOGS /Users/voightkampff/.ailang/state/world-iter471/exec-logs/commit-M3.x4pAsI/accept-M3-chrome.52965
ACCEPT_OK M3 chrome
STEM_CONTROL host/surfacepage TestS11mFabricatedStemControl MISSING
STEM cmd/ailang-worldd rc=1 tests=124 fails=TestDemoSeedApprovalPacket,TestDemoSeedEndToEnd,TestDemoSeedManifestReferences,TestDemoSeedProofStage,TestDemoSeedReadTestCheck,TestDemoSeedRejectsToolReportRefusals,TestDemoSeedRosterKindMismatchRefuses,TestDemoSeedWhyNamedLinks
STEM host/store rc=0 tests=4 fails=
STEM host/surfacepage rc=0 tests=54 fails=
STEM_PRESENCE_OK
STEM_CHECK_DONE
GUARD surfacepage-plain rc=0 fails=0 base=surfacepage-plain.fails verdict=SAME load=[5.46 8.85 10.95]
GUARD store-plain rc=0 fails=0 base=store-plain.fails verdict=SAME load=[4.51 8.42 10.75]
GUARD lawratchet-plain rc=0 fails=0 base=lawratchet-plain.fails verdict=SAME load=[4.51 8.42 10.75]
GUARD broker-subprocess rc=0 fails=0 base=null verdict=SAME load=[4.43 8.27 10.67]
GUARD cmd-roots rc=0 fails=0 base=null verdict=SAME load=[4.43 8.27 10.67]
GUARD verifygate-plain rc=0 fails=0 base=verifygate-plain.fails verdict=SAME load=[12.81 8.95 10.31]
GUARDS_OK
NAMED_MUTANTS_MATCH
COMMIT_RESULTS M3 fast=0 chrome=0 stem=0 guards=0 named=0 logs=/Users/voightkampff/.ailang/state/world-iter471/exec-logs/commit-M3.x4pAsI
COMMIT_TEST_OK M3
````

## 8. Later sprint

- `host/daemon` `startWorkbenchChrome` (P5) inherits the real HOME by design (`workbench_live_chrome_test.go:76–79`) and so
  reaches the real login keychain; the M3 mock-keychain finding is the likely fix (needs its own paired daemon Chrome
  readings). Same for the other non-shared Chrome launchers in `cmd/ailang-worldd` (`marketing_chrome_test.go`).
- `m3-inherit-home` survives by construction (Chrome wrote nothing under HOME in any measured session); an observable
  for Chrome's effective HOME would need a Chrome-side witness.
- Defence-in-depth survivors carried from judge-470 (`r2-start-no-reuse`, `r2-js-new-opid-on-reconnect`,
  `r2-daemon-opid-lookup-off`) stay accepted as layered; no row requested.


## Appendix P. Compiled patches

Generated last from the compiled, vetted, gofmt-clean stage trees by `mkpatch.py` (M1: B→st-M1, M2: st-M1→st-M2,
M3: st-M2→st-M3) and round-tripped (§7 rehearsal).

### M1 — Judge-470 survivors

````diff M1
--- a/cmd/ailang-worldd/operator_finish_tree_test.go
+++ b/cmd/ailang-worldd/operator_finish_tree_test.go
@@ -102,6 +102,34 @@
 			}
 		})
 	}
+	// S11m (judge-470 j-numstat-name-field1): the path is the third field. A deletions count that
+	// differs from the real one, and names no file, must not change the snapshot.
+	t.Run("third-field-is-path", func(t *testing.T) {
+		plain, _, err := g.snapshot(ctx, f.rep.Start)
+		i := slices.IndexFunc(plain.Paths, func(p store.OperatorFinishPath) bool { return p.Path == "a.go" })
+		if err != nil || len(plain.Paths) != 3 || i < 0 || plain.Paths[i].Digest != finishSHA([]byte("tracked change\n")) {
+			t.Fatalf("real tracked diff control: %+v %v", plain.Paths, err)
+		}
+		wrapper := filepath.Join(t.TempDir(), "fixture-git")
+		bin := shellQuote(f.git)
+		script := "#!/bin/sh\nfor arg; do if [ \"$arg\" = --numstat ]; then " + bin +
+			" \"$@\" | /usr/bin/perl -0pe 's/\\A(\\d+)\\t\\d+\\t/${1}\\t7\\t/'; exit $?; fi; done\nexec " + bin + " \"$@\"\n"
+		if err := os.WriteFile(wrapper, []byte(script), 0700); err != nil {
+			t.Fatal(err)
+		}
+		varied := g
+		varied.bin = wrapper
+		raw, err := varied.git(ctx, nil, nil, "-c", "diff.autoRefreshIndex=false", "diff", "--numstat", "--no-renames", "--no-ext-diff", "--no-textconv", "-z", "HEAD", "--")
+		if err != nil || strings.Count(raw, "\x00") != 1 || !strings.HasSuffix(raw, "\t7\ta.go\x00") {
+			t.Fatalf("fixture did not vary the real deletions field: %q %v", raw, err)
+		}
+		before, remoteBefore := fingerprint(t), refs()
+		tree, _, err := varied.snapshot(ctx, f.rep.Start)
+		if err != nil || !reflect.DeepEqual(tree, plain) || before != fingerprint(t) || remoteBefore != refs() ||
+			len(f.seam.calls)+len(f.finishRecords)+f.checks+f.outcomes != 0 {
+			t.Fatalf("varied deletions field changed the snapshot: %+v, want %+v: %v", tree.Paths, plain.Paths, err)
+		}
+	})
 }
 
 func TestOperatorFinishWorktreeFence(t *testing.T) {
--- a/cmd/ailang-worldd/operator_runner_process_test.go
+++ b/cmd/ailang-worldd/operator_runner_process_test.go
@@ -415,6 +415,18 @@
 				second.ask(t, operatorRunnerProcessCommand{Op: "stale-runner", Previous: different}, "stale-runner")
 				if allState(t) != before {
 					t.Fatal("nonce-only liveness refusal changed evidence")
+				}
+			}) {
+				return
+			}
+			// S11m (judge-470 j-liveRunner-nonce-only): PutOperatorHeartbeat with generation zero
+			// supersedes any owner, the same nonce included, so the generation is checked on its own.
+			if !t.Run("same-nonce-other-generation", func(t *testing.T) {
+				superseded := current
+				superseded.Owner.Generation = old.Owner.Generation
+				second.ask(t, operatorRunnerProcessCommand{Op: "stale-runner", Previous: superseded}, "stale-runner")
+				if allState(t) != before {
+					t.Fatal("generation-only liveness refusal changed evidence")
 				}
 			}) {
 				return
--- a/host/store/operator_cas_test.go
+++ b/host/store/operator_cas_test.go
@@ -35,6 +35,8 @@
 		{"clock behind", cas, runner, 999, ErrOperatorConflict},
 		{"future heartbeat", cas, runner, 1589, ErrOperatorRunner},
 		{"readiness", cas, runner, 1599, ErrOperatorRunner},
+		// A live owner whose readiness names the other kind (S11m, judge-470 j-claim-readiness-any).
+		{"mismatched readiness", cas, runner, 1590, ErrOperatorRunner},
 		{"past heartbeat", cas, runner, 1599, ErrOperatorRunner},
 		{"owner", cas, OperatorOwner{Nonce: "other", Generation: 7}, 1590, ErrOperatorRunner},
 		{"runner generation", cas, OperatorOwner{Nonce: "runner", Generation: 6}, 1590, ErrOperatorRunner},
@@ -45,6 +47,10 @@
 		t.Run(tc.name, func(t *testing.T) {
 			if tc.name == "readiness" {
 				operatorExec(t, c, `UPDATE operator_runner_state SET readiness = 'none'`)
+				defer operatorExec(t, c, `UPDATE operator_runner_state SET readiness = 'start'`)
+			}
+			if tc.name == "mismatched readiness" {
+				operatorExec(t, c, `UPDATE operator_runner_state SET readiness = 'finish'`)
 				defer operatorExec(t, c, `UPDATE operator_runner_state SET readiness = 'start'`)
 			}
 			if tc.name == "past heartbeat" {
--- a/host/surfacepage/operator_test.go
+++ b/host/surfacepage/operator_test.go
@@ -262,6 +262,90 @@
     'the live exact reply must navigate and clear its reconnect draft');
   assert.deepEqual(await submit(true),{destinations:[],posts:1,draftCleared:false,draftRetained:true},
     'closed current panel consumed the late reply');
+})().catch(err=>{ process.exitCode=1; console.error(err); });
+`)
+	})
+	// S11m (judge-470 j-live-connected-only): a panel still in the document whose bar turn has
+	// moved on is not live.
+	t.Run("connected-and-superseded", func(t *testing.T) {
+		runOperatorScript(t, AppScript, `
+const assert = require('node:assert/strict');
+const {showOperatorReview} = require(process.argv[1]);
+const panel = {argv:['ailang-worldd','episode','finish','ep','--preset','p','--confirm-on-surface'],
+  catalogueGeneration:1, body:'fixture review'};
+async function press(current) {
+  let click, writes=0, posts=0, navigation=0, focuses=0;
+  const node = () => ({value:'', append(){}, focus(){ focuses++; }, setAttribute(){}, addEventListener(event, fn) {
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
+  focuses=0;
+  active=current;
+  await click();
+  return {connected:el.isConnected,writes,posts,navigation,focuses};
+}
+(async () => {
+  assert.deepEqual(await press(true),{connected:true,writes:1,posts:1,navigation:0,focuses:1},'live control must submit once');
+  assert.deepEqual(await press(false),{connected:true,writes:0,posts:0,navigation:0,focuses:0},
+    'connected superseded panel sent a request');
+})().catch(err=>{ process.exitCode=1; console.error(err); });
+`)
+	})
+	// S11m (judge-470 j-lateReply-guard-off, j-focus-guard-off): the submit's own current check
+	// covers a reply but not a lost one, so a reply lost after the panel closed reaches only the
+	// click handler's guards. Neither may write the status line nor move focus.
+	t.Run("closed-before-lost-reply", func(t *testing.T) {
+		runOperatorScript(t, AppScript, `
+const assert = require('node:assert/strict');
+const {showOperatorReview} = require(process.argv[1]);
+const panel = {argv:['ailang-worldd','episode','finish','ep','--preset','p','--confirm-on-surface'],
+  catalogueGeneration:1, body:'fixture review'};
+async function lose(close) {
+  let click, fail, posts=0, navigation=0, draft=null;
+  const nodes = [], focused = [];
+  const node = () => {
+    const n = {value:'', textContent:'', append(){}, setAttribute(){}, focus(){ focused.push(n.id); },
+      addEventListener(event, fn) { assert.equal(event, 'click'); click=fn; }};
+    nodes.push(n);
+    return n;
+  };
+  const body = {textContent:'fixture body', replaceWith(){}};
+  const el = {isConnected:true, querySelector(){return body;}};
+  showOperatorReview(panel, () => true, {
+    doc:{createElement:node}, show:()=>el, storage:{
+      getItem:()=>draft, setItem(_, value){ draft=value; }, removeItem(){ draft=null; }
+    },
+    fetch: () => { posts++; return new Promise((_, reject) => { fail=reject; }); },
+    assign: () => { navigation++; }, random: bytes => bytes, timeout: () => undefined,
+  });
+  const info = nodes.find(n => n.id === 'operator-request-info');
+  assert.ok(info && typeof click === 'function', 'the production status line and click handler exist');
+  focused.length = 0;
+  const pending = click();
+  assert.equal(posts,1);
+  const saved = draft;
+  assert.equal(typeof saved,'string');
+  if (close) el.isConnected=false;
+  fail(Error('fixture loses reply'));
+  await pending;
+  return {posts,navigation,info:info.textContent,focused:focused.slice(),draftRetained:draft===saved};
+}
+(async () => {
+  assert.deepEqual(await lose(false),{posts:1,navigation:0,
+    info:'Request outcome unavailable. Use Reconnect to read or retry this request.',
+    focused:['operator-request'],draftRetained:true},'the live panel must report the lost reply and focus Reconnect');
+  assert.deepEqual(await lose(true),{posts:1,navigation:0,info:'',focused:[],draftRetained:true},
+    'closed panel consumed the lost reply or took focus');
 })().catch(err=>{ process.exitCode=1; console.error(err); });
 `)
 	})
````

### M2 — Chrome-row pins

````diff M2
--- a/cmd/ailang-worldd/operator_finish_route_test.go
+++ b/cmd/ailang-worldd/operator_finish_route_test.go
@@ -142,6 +142,7 @@
 	}
 
 	checks, outcomes := 0, 0
+	var commits [][]byte // every outcome commit the runner POSTed, as sent
 	activeID, statusHref := "", ""
 	reportDown, reportMalformed := false, false
 	var recordGate func(*http.Request) (forward, dropReply bool)
@@ -252,6 +253,7 @@
 				if history && !bytes.Equal(wire, expectedCommit) {
 					t.Fatalf("runner emitted different commit bytes than the stored history")
 				}
+				commits = append(commits, wire)
 				outcomes++
 				_ = json.NewEncoder(w).Encode(map[string]string{"selectedHead": commit.NextWorld.Ref})
 			default:
@@ -277,7 +279,7 @@
 		t.Fatal(err)
 	}
 	return &finishRoute{f: f, ctx: ctx, start: start, filename: filename, change: change, repo: repo, bare: bare, remoteHead: remoteHead,
-		trace: trace, effectTrace: effectTrace, log: log, srv: srv, request: request, origin: origin, rep: &rep, checks: &checks, outcomes: &outcomes,
+		trace: trace, effectTrace: effectTrace, log: log, srv: srv, request: request, origin: origin, rep: &rep, checks: &checks, outcomes: &outcomes, commits: &commits,
 		activeID: &activeID, statusHref: &statusHref, reportDown: &reportDown, reportMalformed: &reportMalformed,
 		reportFetched: &reportFetched, objects: &objects, objectReads: &objectReads, proxied: proxied, raw: raw,
 		capture: &capture, refused: &refused, recordGate: &recordGate, recordPosts: &recordPosts}
@@ -298,6 +300,7 @@
 	request                       func(method, path string, input any, out any) string
 	rep                           *daemon.EpisodeReport
 	checks, outcomes              *int
+	commits                       *[][]byte
 	activeID, statusHref          *string
 	reportDown, reportMalformed   *bool
 	reportFetched                 *func()
--- a/cmd/ailang-worldd/operator_start_finish_chrome_test.go
+++ b/cmd/ailang-worldd/operator_start_finish_chrome_test.go
@@ -8,6 +8,7 @@
 	"net/http"
 	"net/http/httptest"
 	"path/filepath"
+	"slices"
 	"strings"
 	"sync/atomic"
 	"testing"
@@ -15,6 +16,7 @@
 	"github.com/sunholo-data/ailang-world/host/approval"
 	"github.com/sunholo-data/ailang-world/host/broker"
 	"github.com/sunholo-data/ailang-world/host/daemon"
+	"github.com/sunholo-data/ailang-world/host/hashref"
 	"github.com/sunholo-data/ailang-world/host/store"
 )
 
@@ -165,6 +167,22 @@
 		awaiting, prepared := read()
 		if len(prepared.Checks) != 1 || !finishWorldEvidence(ctx, c.World, prepared.Checks[0]) {
 			t.Fatal("local prep did not retain the exact check outcome in World")
+		}
+		// S11m (judge-470 B1): the receipt must name the one commit the runner POSTed, and that
+		// object must carry the fixture's own start, independently of the seeded history.
+		var posted demoCommit
+		if len(*x.commits) != 1 || json.Unmarshal((*x.commits)[0], &posted) != nil || len(posted.Objects) != 1 {
+			t.Fatalf("runner posted %d outcome commits, want exactly one", len(*x.commits))
+		}
+		var written taskOutcome
+		check := start.Checks[0]
+		want := store.OperatorFinishCheck{Name: check.Name, Result: "passed", Ref: posted.Objects[0].Hash, Entry: posted.Entry.Header.EntryIndex}
+		if err := json.Unmarshal(posted.Objects[0].Payload, &written); err != nil || prepared.Checks[0] != want ||
+			hashref.SumSHA256(posted.Objects[0].Payload).String() != want.Ref || written.EpisodeID != start.Episode ||
+			written.Agent != start.Agent || written.Task != check.Name || written.Label != "episode-finish" || written.Arm != "world" ||
+			written.Run != 1 || written.Outcome.Class != "PASS" || !slices.Equal(written.Grading.Argv, check.Argv) {
+			t.Fatalf("World evidence differs from the runner's own write: receipt %+v, want %+v; outcome %+v (%v)",
+				prepared.Checks[0], want, written, err)
 		}
 		card, err := ro.OperatorFinishCard(ctx, operatorPreparationCAS(awaiting))
 		if err != nil || awaiting.State != "awaiting-pr-confirmation" {
````

### M3 — Shared Chrome driver HOME reach

````diff M3
--- a/cmd/ailang-worldd/passkey_page_driver_confine_darwin_test.go
+++ b/cmd/ailang-worldd/passkey_page_driver_confine_darwin_test.go
@@ -0,0 +1,108 @@
+package main
+
+// S11m M3 (judge-470 carry): what keeps the shared Chrome driver (testdata/passkey_cdp.mjs,
+// startPasskeyBrowser) away from the HOME it inherits, and that a forced budget expiry reaps the
+// whole Chrome process tree. Gated like every passkey browser test.
+
+import (
+	"context"
+	"errors"
+	"net/http"
+	"net/http/httptest"
+	"os"
+	"slices"
+	"testing"
+
+	"golang.org/x/sys/unix"
+)
+
+// chromeTree is pid and every live descendant, from one kernel process table read, and the
+// members outside pid's process group.
+func chromeTree(t *testing.T, pid int) (tree, outside []int) {
+	t.Helper()
+	procs, err := unix.SysctlKinfoProcSlice("kern.proc.all")
+	if err != nil {
+		t.Fatal(err)
+	}
+	tree = []int{pid}
+	for grew := true; grew; {
+		grew = false
+		for _, p := range procs {
+			child, parent := int(p.Proc.P_pid), int(p.Eproc.Ppid)
+			if slices.Contains(tree, parent) && !slices.Contains(tree, child) {
+				tree, grew = append(tree, child), true
+			}
+		}
+	}
+	for _, p := range procs {
+		if slices.Contains(tree, int(p.Proc.P_pid)) && int(p.Eproc.Pgid) != pid {
+			outside = append(outside, int(p.Proc.P_pid))
+		}
+	}
+	return tree, outside
+}
+
+func TestPasskeyBrowserConfinement(t *testing.T) {
+	page := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
+		http.SetCookie(w, &http.Cookie{Name: "fixture", Value: "1", MaxAge: 600})
+		_, _ = w.Write([]byte("<!doctype html><title>confine</title><input type=password>"))
+	}))
+	t.Cleanup(page.Close)
+	t.Run("inherited-home-untouched", func(t *testing.T) {
+		inherited := t.TempDir()
+		t.Setenv("HOME", inherited) // before the driver starts: the HOME Chrome would inherit
+		drove := false
+		t.Run("session", func(t *testing.T) {
+			b := startPasskeyBrowser(t)
+			drove = true
+			b.do(t, nil, "tab", map[string]any{})
+			b.do(t, nil, "openCard", map[string]any{"url": page.URL + "/", "raw": true})
+			// Storage and cookies are what Chrome encrypts with a keychain key.
+			var stored bool
+			b.do(t, &stored, "waitFor", map[string]any{"ms": 10000, "expression": `(() => { localStorage.setItem('k', 'v');
+ sessionStorage.setItem('s', 't'); return localStorage.getItem('k') === 'v' && sessionStorage.getItem('s') === 't' &&
+ document.cookie.includes('fixture=1'); })()`})
+			if !stored {
+				t.Fatal("page storage unavailable")
+			}
+		})
+		if !drove {
+			t.Skip("SKIP COUNTED: the driver did not start (startPasskeyBrowser)")
+		}
+		entries, err := os.ReadDir(inherited)
+		if err != nil || len(entries) != 0 {
+			t.Fatalf("the driver wrote into the inherited HOME: %d entries %v", len(entries), err)
+		}
+	})
+	t.Run("forced-expiry-reaps-tree", func(t *testing.T) {
+		ctx, expire := context.WithCancel(context.Background())
+		defer expire()
+		var tree []int
+		t.Run("driver", func(t *testing.T) {
+			b := startPasskeyBrowserFrom(t, ctx)
+			b.do(t, nil, "tab", map[string]any{})
+			b.do(t, nil, "openCard", map[string]any{"url": page.URL + "/", "raw": true})
+			var outside []int
+			if tree, outside = chromeTree(t, b.pid); b.pid <= 0 || len(tree) < 2 || len(outside) != 0 {
+				t.Fatalf("Chrome %d: helpers %v, outside its process group %v", b.pid, tree, outside)
+			}
+			expire() // the budget's expiry path: the driver is killed, not asked to stop
+			if err := b.call(nil, "waitFor", map[string]any{"expression": "true"}); err == nil {
+				t.Fatal("the driver answered after its budget was forced to expire")
+			}
+		})
+		if tree == nil {
+			t.Skip("SKIP COUNTED: the driver did not start (startPasskeyBrowser)")
+		}
+		// The driver's cleanup has returned: nothing it started may still run.
+		var alive []int
+		for _, pid := range tree {
+			if err := unix.Kill(pid, 0); !errors.Is(err, unix.ESRCH) {
+				alive = append(alive, pid)
+			}
+		}
+		if len(tree) == 0 || len(alive) != 0 {
+			t.Fatalf("forced expiry left %d of %d Chrome processes running: %v", len(alive), len(tree), alive)
+		}
+	})
+}
--- a/cmd/ailang-worldd/passkey_page_driver_test.go
+++ b/cmd/ailang-worldd/passkey_page_driver_test.go
@@ -11,6 +11,7 @@
 	"bufio"
 	"context"
 	"encoding/json"
+	"errors"
 	"fmt"
 	"io"
 	"net"
@@ -57,11 +58,19 @@
 	in     io.WriteCloser
 	out    *bufio.Reader
 	chrome string
+	pid    int // Chrome's, as the driver reported it
 }
 
 // startPasskeyBrowser starts the driver, or skips (counted) when Chrome or node is missing.
 func startPasskeyBrowser(t *testing.T) *passkeyBrowser {
 	t.Helper()
+	return startPasskeyBrowserFrom(t, context.Background())
+}
+
+// startPasskeyBrowserFrom bounds the driver by parent as well, so a test can force the budget's
+// expiry path (TestPasskeyBrowserConfinement).
+func startPasskeyBrowserFrom(t *testing.T, parent context.Context) *passkeyBrowser {
+	t.Helper()
 	chrome := os.Getenv("WORLD_CHROME")
 	node, err := exec.LookPath("node")
 	if chrome == "" || err != nil {
@@ -71,7 +80,7 @@
 		}
 		t.Skip(msg)
 	}
-	ctx, cancel := context.WithTimeout(context.Background(), passkeyBrowserBudget)
+	ctx, cancel := context.WithTimeout(parent, passkeyBrowserBudget)
 	cmd := exec.CommandContext(ctx, node, filepath.Join("testdata", "passkey_cdp.mjs"), t.TempDir())
 	var stderr syncBuffer // cli_test.go's: os/exec's copier writes until Wait returns (TestSubprocessSinkGate)
 	cmd.Stderr = &stderr
@@ -98,7 +107,15 @@
 		werr := cmd.Wait()
 		cancel()
 		if werr != nil && ready.Pid > 0 { // the driver did not reap Chrome itself
-			_ = syscall.Kill(ready.Pid, syscall.SIGKILL)
+			// Chrome leads its own process group (passkey_cdp.mjs): kill every helper, then
+			// let the group drain before t.TempDir removes the profile they write into.
+			_ = syscall.Kill(-ready.Pid, syscall.SIGKILL)
+			for range 200 {
+				if err := syscall.Kill(-ready.Pid, 0); errors.Is(err, syscall.ESRCH) {
+					break
+				}
+				time.Sleep(25 * time.Millisecond)
+			}
 		}
 		if t.Failed() {
 			t.Logf("driver: %v\n%s", werr, stderr.String())
@@ -107,7 +124,7 @@
 	if err := b.read(&ready); err != nil || !ready.Ready {
 		t.Fatalf("the driver did not start: %v", err)
 	}
-	b.chrome = ready.Chrome
+	b.chrome, b.pid = ready.Chrome, ready.Pid
 	return b
 }
 
--- a/cmd/ailang-worldd/testdata/passkey_cdp.mjs
+++ b/cmd/ailang-worldd/testdata/passkey_cdp.mjs
@@ -12,8 +12,15 @@
 const dir = process.argv[2];
 const profile = path.join(dir, 'profile');
 fs.mkdirSync(profile);
+// Chrome never sees the HOME the test inherited: its own HOME is under argv[2], and the mock
+// keychain keeps its storage key out of any keychain (S11m M3; with a fresh HOME and the real
+// keychain, macOS Chrome stalls on the first page). Its own process group lets the test reap
+// every helper with one signal.
+const home = path.join(dir, 'home');
+fs.mkdirSync(home);
 const chrome = spawn(process.env.WORLD_CHROME, ['--headless=new', '--remote-debugging-port=0', '--user-data-dir=' + profile,
-  '--no-first-run', '--no-default-browser-check', '--disable-background-networking', 'about:blank'], { stdio: 'ignore' });
+  '--use-mock-keychain', '--no-first-run', '--no-default-browser-check', '--disable-background-networking', 'about:blank'],
+  { stdio: 'ignore', detached: true, env: { ...process.env, HOME: home } });
 const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
 const until = async (ok, ms, what) => {
   for (const end = Date.now() + ms; Date.now() < end; await sleep(25)) if (await ok()) return;
@@ -336,7 +343,8 @@
   }
 }
 ws.close();
-chrome.kill('SIGKILL');
+process.kill(-chrome.pid, 'SIGKILL');
 await sleep(300);
 fs.rmSync(profile, { recursive: true, force: true });
+fs.rmSync(home, { recursive: true, force: true });
 process.exit(0);
````
