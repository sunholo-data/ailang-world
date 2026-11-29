# World iteration 456 — readings (row 243 V4 S10e)

All readings are first-party controller measurements unless marked otherwise. Paths under `~/.ailang/state/world-iter456/` are
rig-local scratch and are not published.

## Gate 0–2
- Kill switch absent (`mission-world.disabled`); `gh` = `sunholo-voight-kampff`; billing tripwire CLEAN.
- `mission_directives.sh --issue 635`: 0 allowlisted directives (46 comments; LEGACY watermark `2026-08-17T06:15:12Z`).
- Step 6a rc 0: 0 crash notices (control 107:4 ok; `#574` watermark absent → DEGRADED single-watermark read); 5 transcript-scan
  notices in the window, the same five iterations 451–455 reported.
- `mission-world` inbox: 0 unread. No rotation (#635 opened 2026-11-23; next Monday 2026-11-30).
- Skill: all 14 files (SKILL.md + 13 resources) byte-identical between `origin/dev` and the resolved symlink target.
- Main checkout `dev` `48723697`, 6 behind `origin/dev` `f0bb39ec`; state read from origin. Gate-1 base `f0bb39ec…@2026-11-29T15:39:05Z`. Dev CI on `f0bb39ec`: 3/3 success.
- Ledger valid, 125 rows, 0 OPEN. Clause map: 1.0 clauses 1–7 MET. Pick = record-455 Next, row 243 V4 S10e.
- No `s10e`/`iter456` branch, worktree or PR; `git log origin/dev --grep S10e` names only record 455 and the S10d plan.

## Base drift
- Pre-worktree read `43fe9dfb…@2026-11-29T15:41:39Z`; `mission-base.sh drift gate1` rc 1 (4 commits: attended PR #743, row 275 S2).
- #743 touches 0 operator-finish files. Every gate exports `AILANG_BIN=WORLD_PKG_AILANG_BIN=~/.pinned-ailang/v0.64.1/ailang` (`AILANG v0.64.1`);
  `WORLD_TOOL_AILANG_BIN` stays v0.54.15. Dev CI on `43fe9dfb`: 3/3 success.

## Routing
- Resolver: planner `agent-tool opus fail-closed:env-pin` (derive-planner-lane same); executor `recipe claude:claude-haiku-5-5
  declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`. Driver note: codex `gpt-6.2-sol` over ration (rc 75).
- Executor lane probe `claude-sub -p 'reply with exactly: ok' --model claude-haiku-5-5` via `claude-role`: rc 0, `ok` (scope kept 1, stripped 7).

## Baseline (pristine `43fe9dfb`, outside, isolated state, v0.64.1)
- 0 failures: store plain/race, authority plain/race, agentrun plain/race, verifygate (179 s), verbs, surfacepage plain/race, checkrun race,
  worktree race. broker 1 (`TestRunBoundedHeadTailTimeoutKeepsPartialOutput`, 381 s). cmd-plain 11 (row-271 e2e). daemon-plain 3. daemon-race 3 (493 s).

## Planner (Agent opus, ~59 min, 385,486 tok, 227 tool calls) → plan `231c7fcf`, outcome A
- M1 317 (Chrome walkthrough + expiry row; `newFinishRoute`), M2 424 cumulative (C-01 finish panel, QUICKSTART, J56, J49). 0 production lines.
- Chrome paired readings: M2 start base 3/3 vs stage 3/3, finish 3/3; M1 start 3/3 vs 2/3 (`:224` at load 7.8), finish 3/3.
- Ledger 16 ids: 15 KILLED, 1 must-live. Race added: cmd +0.02 s, daemon +0.00 s.
- Premise found false: a fresh finish review is refused on a committed worktree (`cmd/ailang-worldd/operator_finish_manifest.go:33`,
  `len(tree.Paths) == 0` → `errOperatorFinishReview`; controller read the line). The S10d expired line's "review the finish again" cannot be followed yet.
- Controller round trip (`ctl_roundtrip.sh M1 M2`, fresh `git archive 43fe9dfb`): `diff -r` cmd/host/docs rc 0 at both stages, every diff file 0 bytes.
  Patches touch only `cmd/ailang-worldd/operator_finish_{chrome,readback,route}_test.go`, `host/surfacepage/operator_test.go`, `docs/QUICKSTART.md`.

## Executor (`claude-haiku-5-5`, 2 turns, in 4 / out 1,333 / cache read 42,846 / cache create 20,656, 71 s)
- `exec_run.rc` rc=0; `APPLY_OK M1`, `ACCEPT_OK M1 fast`, `SNAPSHOT_FILES M1 status=3 deleted=0 manifest=3`, `APPLY_OK M2`,
  `ACCEPT_OK M2 fast`, `SNAPSHOT_FILES M2 status=5 deleted=0 manifest=5`, `FINAL_APPLY_RC 0`.
- Both snapshot manifests verify; every snapshot file `cmp`-equal to the planner's `st-M1`/`st-M2`. Main checkout untouched.

## Commits (controller, `commit_ms.sh` under `bounded.py`)
- Plan `231c7fcf`. M1 `f1ed5c28`: `ACCEPT_OK M1 outside`, `ACCEPT_OK M1 outside-1777`, broker subprocess-site test ok → NUMSTAT 317.
- M2 `91cae9fa`: `ACCEPT_OK M2 outside`, `ACCEPT_OK M2 outside-1777`, appmanifest ok, `SEMANTIC_SHARE_OK`, `COMMIT_GUARDS_OK` at attempt 1 → NUMSTAT 424.

## Controller whole-package compare (`outside.sh st-M2 M2 whole`)
- `GATE_RESULT issue=0 pending=0`: cmd-plain 11 vs base 11; daemon-plain 3 vs 3; daemon-race 3 vs 3; broker 0 vs 1; store plain/race 0;
  verifygate 0; surfacepage 0; cmd-race 0 vs its own base-tree leg 0. Race bounds: cmd 446.2 s, daemon 682.1 s (≤ 900 s).

## Judge (Agent sonnet, ~20 min, 93,576 tok, 27 tool calls): PASS 88, 0 blocking
- Ledger 34 lines: 7 Chrome KILLED, 4 Chrome-SURVIVED re-run KILLED by `TestOperatorFinishRouteWorker`, 2 must-live, 1 SURVIVED
  (`j-app-live-noconnected`, claimed equivalent, unproven), C-01 ×3 / J56 / J49 KILLED, non-vacuity probes, instrument failures redone.
- Unmutated Chrome ≈ 96% over ~27 runs at load 5–10 (one first-bar-entry flake).

## Controller re-measure (judge worktree at `91cae9fa`; paired unmutated controls rc 0)
- `ctl-js-link-never-shown` (`card.js:70` `hidden = true`) → KILLED at `operator_finish_chrome_test.go:234`.
- `ctl-go-verified-never` (`surface_operator_read.go:159` condition never true) → KILLED at `:288`.
- Tree restored clean.

## Publish
- `mission_evidence_secret_scan.sh` on the 7 branch files + PR body: `verdict=clean values=18 scanned=8 hits=0 control=ok` (the first call
  under zsh read `scanned=1`, an instrument failure from an unsplit `$files`; re-run under `/bin/bash`).

## Mid-iteration `origin/dev` move
- Attended PR #739 merged → `4a8f1396`. Overlap with S10e: `docs/QUICKSTART.md` only (different hunks; control 7/7). PR #746 `MERGEABLE CLEAN`.
- Scratch merge `4dd9ec09` (not pushed): build, vet, test-compile, cmd QUICKSTART groups (89 s), daemon QUICKSTART readers (131 s), broker quickstart, surfacepage, appmanifest, world-publish TTY all rc 0;
  `TestOperatorStartWalkthroughInChrome` PASS 6.89 s and `TestOperatorFinishWalkthroughInChrome` PASS 5.71 s with `-v` at load 3.8.

## Gate 3b
- PR #746 CI 3/3 at attempt 1 on `91cae9fa` (verify gate, host build + test, race gate all success)
- Merge `7abc656`: merge CI 3/3 at attempt 1 (run 46290896974: race, host build + test and ailang-code verify gates all success)
