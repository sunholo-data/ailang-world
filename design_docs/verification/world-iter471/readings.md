# Iteration 471 — controller readings (row 243 V4 S11m)

Base `42dbcaad55d7dcad5ee237a6e427c2b670e7ad44`. Plan `d46a15bf`; M1 `9734511a`, M2 `b4d05008`, M3 `94ee3fa9` (PR #793, merge `ea65c895`). Test only; the production diff is one test-data file (`cmd/ailang-worldd/testdata/passkey_cdp.mjs`).

## Premise (controller, first-party)

`j-live-connected-only` (`host/surfacepage/app/app.js:4359` `current() && el.isConnected` → `el.isConnected`) on a `git archive` of the base: control `TestOperatorReviewDetachedLiveness` ok; mutant edit applied (count 1, hash changed) and the test still PASSED — SURVIVED at base.

## Pristine baseline (`base-1`, isolated AILANG state, pinned v0.64.1, TMPDIR unset)

| Leg | rc | fails | secs |
|---|---|---|---|
| store-plain / store-race | 0 / 0 | 0 / 0 | 19 / 64 |
| authority, agentrun, verbs, surfacepage (plain) | 0 | 0 | 3 / 16 / 1 / 4 |
| surfacepage-race, checkrun-race | 0 | 0 | 8 / 2 |
| worktree-plain / worktree-race | 0 / 0 | 0 / 0 | 6 / 9 |
| lawratchet-plain | 0 | 0 | 2 |
| cmd-plain | 1 | 11 (row-271 real-binary e2e) | 455 |
| cmd-race | 0 | 0 | 853 |
| daemon-plain / daemon-race | 1 / 1 | 4 / 4 (`TestSeTools*`) | 425 / 653 |
| broker-plain, verifygate-plain | 0 | 0 | 363 / 319 |

## Executor and commits

Haiku executor: `FINAL_APPLY_RC 0` with `APPLY_OK`/`ACCEPT_OK fast`/`SNAPSHOT_OK` for M1–M3. Snapshot manifests verify (`shasum -c`); the applied tree is `cmp`-equal to the planner's `st-M3`. Each milestone committed from its snapshot after `cmp` against the planner's `st-M<k>`.

| Gate | fast | chrome | stem (new reds vs base) | guards | named mutants |
|---|---|---|---|---|---|
| M1 `9734511a` | 0 | 0 | none | — | — |
| M2 `b4d05008` | 0 | 0 | none | — | — |
| M3 `94ee3fa9` | 0 | 0 | none | surfacepage, store, lawratchet, broker-subprocess, cmd-roots, verifygate: all SAME | `NAMED_MUTANTS_MATCH` (28 + control) |

Census (`git diff -M --numstat 42dbcaad <sha> -- cmd host docs app design_docs/sketches`): M1 130, M2 153, M3 296.

## Controller whole legs (independent export, `cmp`-equal to M3)

| Leg | rc | fails | new vs base | secs |
|---|---|---|---|---|
| store-race | 0 | 0 | none | 77 |
| surfacepage-race | 0 | 0 | none | 14 |
| cmd-plain | 1 | 11 | none | 450 |
| cmd-race | 0 | 0 | none | 690 |

`host/daemon` has no changed file and was not re-run.

## Judge

Agent sonnet, own slot at `94ee3fa9`: PASS 85, 0 blocking. Report at `$HOME/.ailang/state/world-iter471/evaluator-r1.md`, ledger (55 rows) at `$HOME/.ailang/state/world-iter471/judge/mutants.ledger`; not committed, summarised in the log entry.

## CI

PR #793: 3/3 success at attempt 1 on `94ee3fa9` (run 46851306495). Merge `ea65c895`: run 46854293636 red at attempt 1 on an untouched-package flake (`host/broker` `TestExecLongFallbackCopyAndOutputCapture/protected-path-check-on-git-snapshot`: `lstat …/.git/objects/maintenance.lock` vanished mid-snapshot; zero `host/broker` diff, the same tree green on the PR head, 3/3 green alone at base locally), **3/3 success at attempt 2** after `rerun --failed`.
