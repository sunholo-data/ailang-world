# World iteration 460 — readings (row 243 V4 S11c round 2)

All readings are first-party controller measurements unless marked otherwise. Paths under `~/.ailang/state/world-iter460/` are
rig-local scratch and are not published.

## Gate 0–2
- Kill switch absent (`mission-world.disabled`); `gh` = `sunholo-voight-kampff`; billing tripwire CLEAN; disk 71% used.
- `mission_directives.sh --issue 752`: 0 allowlisted directives (2 comments; watermark file absent, whole issue read).
- Step 6a rc 0: 0 crash notices (control 107:4 ok); 5 transcript-scan notices in the window, all on #635, the same five iterations
  451–459 reported; key names in the private controlplane notice only.
- Skill: all 14 files byte-identical between `origin/dev` and the resolved symlink target.
- Gate-1 base `85c662d15dddec995bded78487bff072672d6b9b@2026-11-30T08:48:02Z`. Dev CI on `85c662d1`: 3/3 success.
- Ledger valid, 125 rows at Gate 1 (126 at record: attended D-WORLD-139), 0 OPEN. Clause map: 1.0 clauses 1–7 MET.
- `git diff 63c88ded 85c662d1 -- cmd host docs app` empty, so judge-459's base readings still describe dev.

## Routing
- Resolver (followed verbatim): planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin` (derive agreed); executor
  `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`; no designer. Probe rc 0.
- Tokens: planner 306,107 (~24 min); executor 44,928; evaluator Agent sonnet 98,947 (30 calls, ~30 min).
- First executor launch rc 1 in under a second: the controller's copied run script pointed at a non-existent `.wt-world-iter460-…`
  worktree (blanket `sed` of the iteration number). Fixed; relaunch rc 0.

## B1 and the outside legs (before the executor)
- B1 repro: `go test -run '^TestEpisodeFinishRecordReuseAndSingleUse$' ./host/daemon/` base `63c88ded` rc 0; `97981f54` rc 1
  (`episode_finish_m3_test.go:66: record push-failed: 200 want 409`).
- Round trip: plan `diff M4` (532 lines) on a fresh `git archive 97981f54`, `diff -r` vs `st-M4` rc 0 for cmd, host, docs (no app dir).
- Focused leg (874 s): accept outside / race / 1777 `ACCEPT_OK`; daemon race budget +0.09 s. Named mutants: all 16 judge-459 survivors
  KILLED at named rows; `m4-terminal-used-lookup-done-only`, `m4-terminal-non-done-consumes`, `j459-tx-episode-cas-dropped` KILLED;
  must-lives `j459-ctl-must-live-opmsg`, `-capacity` SURVIVED; `UNEXPECTED 0`, `GATE_RESULT issue=0`.
- Whole leg (1,329 s, parallel): cmd-plain 11 = base 11; daemon-plain 3 = 3; daemon-race 3 = 3 (503 s); verifygate 0; broker
  subprocess-site 0; `GATE_RESULT issue=0`. Chrome skipped (no UI change in M4).

## Executor, commits, stem check
- Executor: `APPLY_OK M4`, `ACCEPT_OK M4 fast`, `SNAPSHOT_OK M4`, `FINAL_APPLY_RC 0`; manifest 6/6 OK; `cmp` 6/6 equal to `st-M4`.
- Plan `56945b3f`; M4 `9b34e482` on `commit-M4` (`COMMIT_GUARDS_OK`), NUMSTAT 436 vs `97981f54`, 1,778 vs `63c88ded`; HEAD files
  `cmp`-equal to the snapshot. Secret scan `scanned=8 hits=0 control=ok`.
- Stem check (late; after the commit): 8 `TestEpisodeFinish*` in `host/daemon`, 8/8 in `DAEMON_RECORD`; fabricated name MISSING.

## Judge and controller re-measure
- Judge sonnet PASS 85, 0 blocking (report `evaluator-r1.md`, ledger 52 lines).
- Controller, judge worktree at `9b34e482`: `go test -run '^TestEpisodeFinish' ./host/daemon/` rc 0; with the done-only used-head
  clear deleted → `TestEpisodeFinishRecordReuseAndSingleUse` and `TestEpisodeFinishOperatorProofAC11` FAIL; restored, porcelain empty.

## Gate 3b
- PR #757 CI on `9b34e482`: verify SUCCESS, host build+test SUCCESS, race FAILURE: `cmd/world-publish` `TestAppsVerbSlowConfirmation`
  ("store: put object outcome is uncertain … context deadline exceeded" under a 50 ms per-phase budget; attended row-274 code, not in
  this diff; the two DATA RACE blocks in the log are the gate's own `racecontrol` positive control). Locally `-race -count=10` 10/10
  pass at head and at base under load ~14. Attempt 2: 3/3 SUCCESS.
- Dev moved during the fire (#741, #745, #754–#756, #758: 18 files incl. `docs/QUICKSTART.md`); `git merge-tree` clean; PR branch
  updated with dev → head `85e61f4c` (tree identical to the local merge-tree `155f8da4`); CI 3/3 SUCCESS.
- Merged `75cadb8b` (dev had moved once more, #759 row 275 S5 policy laws). Whole `host/store` at `75cadb8b` rc 0 (16.6 s).
- Merge CI: run 46404798577 attempt 1 on `75cadb8b`: 3/3 success (race, verify, host build+test).
