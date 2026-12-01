# Iteration 467 — controller readings (row 243 V4 S11i)

Base `f22cecf237aa2a69e2357d2fbb97eeb0c6899fcc`. Plan `96dec93b`, M1 `fe68f127`, M2a `88fe72ac` (PR #777, merge `0495f586`).
Iteration 466 started this sprint and died mid-planner at a rig reboot; nothing from it was committed (see log 467).

## Pristine baseline (`base-1`, isolated AILANG state, pinned v0.64.1; groups A and B overlapped, load 3–25)

| Leg | rc | fails | secs |
|---|---|---|---|
| store-plain / store-race | 0 / 0 | 0 / 0 | 15 / 46 |
| authority, agentrun, verbs, surfacepage (plain) | 0 | 0 | 2 / 16 / 0 / 4 |
| surfacepage-race, checkrun-race | 0 | 0 | 6 / 2 |
| worktree-plain / worktree-race | 0 / 0 | 0 / 0 | 6 / 8 |
| lawratchet-plain | 0 | 0 | 1 |
| cmd-plain | 1 | 11 (row-271 real-binary e2e) | 342 |
| cmd-race (row-271 `-skip`) | 0 | 0 | 643 |
| daemon-plain | 1 | 3 (`TestSeTools*`) | 369 |
| daemon-race | 1 | 3 (`TestSeTools*`) | 515 |
| broker-plain | 0 | 0 | 269 |
| verifygate-plain | 0 | 0 | 156 |

## Dev CI on `f22cecf2` (run 46613714154), read from the job logs

| Attempt | Race job | Host build+test | Verify |
|---|---|---|---|
| 1 | FAIL `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision` (row 266) | FAIL post-test `curl: (22) … 618` (`go test` passed) | ok |
| 2 | FAIL `cmd/world-publish` `TestAppsVerbSlowConfirmation` (row 288, `put object` phase) | ok | ok |
| 3 (this fire's `rerun --failed`) | ok | ok | ok |

The race job's two `WARNING: DATA RACE` lines come from `design_docs/verification/w-race-gate-blindspot/racecontrol` — the gate's positive control.

## Outside-sandbox legs on the planner stages

| Leg | Result |
|---|---|
| Round trip (`diff M1`, `diff M2a` onto `git archive f22cecf2`) | `diff -r` rc 0 for cmd, host, docs, scripts, sketches |
| Stem check | 13 derived / 13 in the planner's 264-name list; fabricated name absent |
| M1 focused | GATE_RESULT 0; `j465-o3-nff-sha-dropped` KILLED at `non-fast-forward/wrong-sha`; must-lives SURVIVED; `s11i-inherited-empty-review-route` KILLED at `TestOperatorFinishRouteWorker/card/restart-expired` (whole-root selector); guards rc 0 |
| M1 route-order | historical slash selector: 83 roots, 0 RouteWorker children, "drew randomness 0 times, want 9"; full root passes |
| M1 Chrome paired | cmd 3/3 vs 3/3; daemon 3/3 vs 3/3 |
| M2a focused | GATE_RESULT 0; 12 M2a mutants KILLED at named `TestOperatorFinishTerminalEvidence` rows; comment must-live SURVIVED; cmd race route pairs +3.04 / +0.66 s (no cmd code changed); guards rc 0 |
| M2a Chrome paired | cmd 2/3 vs 2/3; daemon 3/3 vs 3/3 |
| M2a whole vs base | cmd-plain 11 = 11; cmd-race 0 (367 s); daemon-plain 3 = 3; daemon-race 3 = 3 (439 s); store, worktree plain and race 0 |

## Executor and commits

- Executor (`codex:gpt-6.2-sol`): all six markers and `FINAL_APPLY_RC 0`; manifests 1/1, 4/4; `cmp` to stages 1/1, 4/4.
- Commit gates: M1 accept 0 guards 0; M2a accept 0, guards all rc 0 (verifygate, broker whole, broker subprocess-site test, lawratchet, lifecycle and derivation law tests, semantic share and arms, `verify_ail.sh`).
- Tree equality: `fe68f127^{tree}` = `6abe9c71^{tree}` = `133f76ca`; `88fe72ac^{tree}` = `1376b810^{tree}` = `8c54b933`.
- Numstat (`cmd host docs app design_docs/sketches`, renames on): M1 8; M2a 194 cumulative.
- Secret scan (committed files as a tar + PR body): `scanned=7 hits=0 control=ok`.

## Judge (Agent sonnet, own slot `judge-1`)

PASS 88, 0 blocking. Report and ledger kept in the controller state dir (`world-iter467/evaluator-r1.md`, `judge/mutants.ledger`, 37 lines).

## CI

PR #777 CI 3/3 at attempt 1 on head `88fe72ac` (run 46688969827: verify, Go build+test, race; race `cmd/ailang-worldd` 347.0 s, `host/daemon` 375.5 s against the 900 s bound). While the sprint ran, attended PR #768 (`world-core`, 14 files, disjoint from this diff — `comm -12` empty) merged as `23f24871`, whose dev CI hit row 265's race flake (instance 4; `rerun --failed` issued). #777 stayed `MERGEABLE CLEAN` and merged `--match-head-commit` → `0495f586`; merge CI run 46692435336 **3/3 success at attempt 1** (race `cmd/ailang-worldd` 348.4 s, `host/daemon` 375.7 s) → **LANDED**.
