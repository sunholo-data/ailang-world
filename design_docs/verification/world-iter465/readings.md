# Iteration 465 — controller readings (row 243 V4 S11h)

Base `e2800306b1c905d21d01b2feb3d5745c228f8cf6`. Plan `3ba7585a`, M1 `e24a0337`, M2a `8c91ad19` (PR #775, merge `7ef6ef48`).

## Pristine baseline (`base-1`, isolated AILANG state, pinned v0.64.1)

| Leg | rc | fails | secs |
|---|---|---|---|
| store-plain / store-race | 0 / 0 | 0 / 0 | 15 / 63 |
| authority, agentrun, verbs, surfacepage (plain) | 0 | 0 | 3 / 17 / 0 / 5 |
| surfacepage-race, checkrun-race | 0 | 0 | 12 / 2 |
| worktree-plain / worktree-race | 0 / 0 | 0 / 0 | 4 / 8 |
| lawratchet-plain | 0 | 0 | 1 |
| cmd-plain | 1 | 11 (row-271 real-binary e2e) | 383 |
| cmd-race (row-271 `-skip`) | 0 | 0 | 495 |
| daemon-plain | 1 | 4 (`TestSeTools*` ×3 + `TestSeToolsRunBenchmarkTasksEndToEnd`) | 381 |
| daemon-race | 1 | 3 (`TestSeTools*`) | 596 |
| broker-plain | 1 | 1 (`TestWorktreeSnapshotRefusesAConfiguredFilter`, load) | 331 |
| verifygate-plain | 1 | 1 (`TestMissionConfigDefaultFlowIntegration`, load) | 292 |

## Pre-executor controller checks

- Round trip of `diff M1` / `diff M2a` onto a fresh export: `diff -r` rc 0 for cmd, host, docs, scripts, design_docs/sketches.
- Go production diff vs base: none (changed: `episode_finish_test.go`, `operator_finish_successor_test.go` (new), `operator_finish_push_test.go`, `push_test.go`, `operatoraction.ail`, `verify_ail.sh`).
- Stem check: 41 derived tests, 41 present in the planner's 355-name list; fabricated-name control absent; known-present control present.

## Outside-sandbox legs (planner stages)

| Leg | Result |
|---|---|
| M1 focused | GATE_RESULT issue=0; 14 named mutants as labelled; UNEXPECTED 0; guards rc 0 |
| M1 chrome | cmd 3/3 vs 3/3; daemon base 3/3 vs stage 2/3 (`TestSurfaceLiveChrome` TempDir cleanup race, load 21; `host/daemon` byte-identical) |
| M2a focused | GATE_RESULT issue=0; 17 named mutants as labelled; UNEXPECTED 0; cmd race pairs +1.03 / +0.29 / +0.32 s; guards rc 0 |
| M2a chrome | cmd 3/3 vs 3/3; daemon base 2/3 vs stage 3/3 |
| M2a whole | fail sets = base: cmd-plain 11/11, cmd-race 0 (651 s, load ~20), daemon-plain 3 (base 4, base-only load flake), daemon-race 3/3, store and worktree plain+race 0 |

## Executor

`FINAL_APPLY_RC 0`; snapshot manifests 4/4 (M1) and 6/6 (M2a); `cmp` to stages 4/4 and 6/6.

## Commit gates

- M1: accept 0; guards verifygate, broker, lawratchet, broker-named, lifecycle, derivation, semantic-share, semantic-arms, verify-ail all rc 0.
- M2a attempt 1: accept 0; broker-plain rc 1 on `TestProtectedGitFilterPreflight/no-filter` ("open …/spawns: no such file or directory", 18.67 s in-package). Alone at stage and base, twice each: `ok` 1.81–1.87 s; `host/broker` identical. Attempt 2: all nine guards rc 0.
- Tree equality: `e24a0337^{tree}` = `eaf4d512^{tree}` = `91c223d4…`; `8c91ad19^{tree}` = `7e96c2db^{tree}` = `b0b0de58…`.

## Judge findings reproduced by the controller

- `o3` (non-fast-forward match ignoring the SHA; `HasSuffix(" -> "+branch+" (non-fast-forward)")`): count 1, vet ok; `TestPushIsolatedDefinitiveRejection` `ok` mutated and unmutated → test gap, carried.
- `empty-review` uniqueness: dropping `|| len(tree.Paths) == 0` (`cmd/ailang-worldd/operator_finish_manifest.go:33`, count 1, vet ok) → base `TestOperatorFinishRouteWorker` FAIL at `operator_finish_expiry_test.go:101` (58.9 s) → the plan's "unique" claim is false.

## CI

PR #775 CI 3/3 at attempt 1 on head `8c91ad19` (run 46603696104: verify, Go build+test, race; race `cmd/ailang-worldd` 346.4 s, `host/daemon` 373.6 s against the 900 s bound), then `MERGEABLE CLEAN` with `origin/dev` still at `e2800306` and merged `--match-head-commit` → `7ef6ef48` (tree identical to the head); merge CI run 46605645024 attempt 1 red on the race job only, at row 266's `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision` (instance 8, same message shape); `rerun --failed` → attempt 2 **3/3 success** (race `cmd/ailang-worldd` 594.9 s, `host/daemon` 551.8 s) → **LANDED**.
