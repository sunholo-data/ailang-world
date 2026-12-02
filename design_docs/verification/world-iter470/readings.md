# Iteration 470 — controller readings (row 243 V4 S11l)

Base `84bbd3cb6eee58d1d513d00557c0546b2ea59a8f`. Plan `483e1101` (round 1), `db6b6eba` (round 2); M1 `755c83dd`, M2 `7e70ea77`, M3 `e508b0bd` (PR #790, merge `bee1722b`). Test only; the production diff is empty.

## Pristine baseline (`base-1`, isolated AILANG state, pinned v0.64.1, TMPDIR unset)

| Leg | rc | fails | secs |
|---|---|---|---|
| store-plain / store-race | 0 / 0 | 0 / 0 | 16 / 74 |
| authority, agentrun, verbs, surfacepage (plain) | 0 | 0 | 2 / 16 / 2 / 5 |
| surfacepage-race, checkrun-race | 0 | 0 | 8 / 2 |
| worktree-plain / worktree-race | 0 / 0 | 0 / 0 | 5 / 8 |
| lawratchet-plain | 0 | 0 | 1 |
| cmd-plain | 1 | 12 (11 row-271 real-binary e2e + `TestOperatorRunnerProcessHandoff`, the macOS TMPDIR defect M1 fixes) | 385 |
| cmd-race | 1 | 1 (`TestOperatorRunnerProcessHandoff`) | 954 |
| daemon-plain | 1 | 3 (`TestSeTools*` e2e) | 381 |
| daemon-race | 1 | 4 (the three + `TestSeToolsRunBenchmarkTasksEndToEnd`) | 517 |
| broker-plain | 0 | 0 | 324 |
| verifygate-plain | 0 | 0 | 246 |

## The S11k Chrome stall, diagnosed before planning

S11k's `TestOperatorStartToPRInChrome/lost-reply-reconnect` hung in its FIRST `open("/surface")`: the test server received no `/surface` request, every connection sat idle in `readRequest`, and the daemon error log was empty. The test set `t.Setenv("HOME", t.TempDir())` before `startPasskeyBrowser(t)`, and headless Chrome launched with a fresh, empty HOME never navigated. With only those two lines swapped (one variable), the whole test passed (rc 0). HOME-first was red 3 of 3 here, plus 3 of 3 in iteration 469.

## TMPDIR defect in the landed S11k test

At base, `TestOperatorRunnerProcessHandoff` fails under the macOS default TMPDIR (`/var/folders/...`) and passes under a non-symlinked TMPDIR. The fixture checks `filepath.Dir(cfg.Credentials) != cfg.Home`, comparing `/private/var/...` (the canonical path the child derives, `host/store/credentials.go`) with `/var/...`. M1's `tmpdir-pair` leg passes both shapes (rc 0).

## Outside-sandbox legs on the planner's stage trees

| Stage / mode | Result |
|---|---|
| M1 focused (round-1 stages; M1 byte-identical in round 2) | `judge-base-repro`: all 4 judge-469 survivors SURVIVE at base. Named rows: `own-tree-fields-lt2`, `own-liveRunner-gen-only`, `own-claim-stale-window` and three must-die rows KILLED; `own-steps-cap` EQUIVALENT-PROVEN (double KILLED, writer-only SURVIVED); `m1-must-live` SURVIVED. `tmpdir-pair` rc 0. Gates rc 1: an INSTRUMENT defect (`rg` absent outside the sandbox, so the census was red and gofmt was vacuous); round 2 replaced it |
| M1 gates (round 2 scripts) | GATE_RESULT 0: census `VIEW_PR_DEFINITIONS 1`, gofmt over 4 real inputs, compile, vet native and Linux, focused, guards |
| M2 Chrome, round 1 | `lost-reply-reconnect` red at `:123` with "another process already holds the writer lock" on `world.db` (controller 1 of 1, judge 3 of 3) |
| M2 Chrome, round 2 (3 paired readings) | cmd base 3/3, stage 3/3, witnesses 3/3; daemon 3/3, 3/3. `m2-home-first-must-die`, `m3-exact-pr-link` and `m3-lost-pr-readback` KILLED; `m3-must-live` SURVIVED (its design). No SKIP |
| M3 Chrome, round 2 | cmd 3/3 vs 3/3; daemon 3/3 vs 3/3; `j-daemon-outcome-guard` KILLED at `TestOperatorFinishWalkthroughInChrome/decided-unread` |
| M2 focused | GATE_RESULT 0 |
| M3 focused | GATE_RESULT 0. `m4-live-double` and `j-app-live-noconnected` KILLED; `m3-legacy-current-guard-live` and `m4-current-alone-live` SURVIVE at `detached-and-superseded` (as the plan now states); surfacepage race minimum +0.11 s |
| M3 whole vs base sets | GATE_RESULT 0: every leg equal to or inside base (cmd-plain, cmd-race, daemon-plain, then daemon-race, store and surfacepage in a re-run after the batch hit its 2-hour background cap); race totals cmd 704.1 s, daemon 470.6 s, store 66.7 s, surfacepage 6.4 s against the 900 s CI cap |

## cmd race budget (paired base/stage package seconds; cap 12 s on the minimum)

| Stage | readings (delta s) | minimum | load |
|---|---|---|---|
| prior S11k cost (reference) | +24.16 / +7.11 / +16.61 | +7.11 | |
| M1 | +0.85 / −1.24 / +50.84 | −1.24 | |
| M2 | +103.07 / −148.68 / −1.63 | −148.68 | 13 → 83 → 45 (the judge, the commit gate and these legs overlapped; readings 1–2 are noise, reading 3 is the honest one) |
| M3 | +1.63 / +14.24 / +9.42 | +1.63 | |

## Commit gates

M1 `755c83dd` and M2 `7e70ea77`: accept 0, browser 0, `COMMIT_TEST_OK`. M3, attempt 1: guards 1, from `host/broker` `TestPublishApprovalRefusalSetWithALandedPositiveControl`. Every subrow read `POST=1` before any dispatch, while the M3 whole leg was running. This package is untouched; the test passes 3/3 alone on the M3 tree and passes at base. Attempt 2, the full gate: every guard 0, giving M3 `e508b0bd`. The three commits are tree-equal to the judge's candidates (`66269977`, `00d6af34`, `b9ef736f`).

## Judge

Round 1: FAIL 66 (B1, the writer lock; B2, the M2 Chrome mutants unmeasurable). Round 2: PASS 88, 0 blocking. The reports are at `$HOME/.ailang/state/world-iter470/evaluator-r1.md` and `evaluator-r2.md`; they are not committed and are summarised in the log entry.
