# World iteration 452 — readings (row 243 V4 S10)

All readings are first-party controller measurements unless marked otherwise. Paths under `~/.ailang/state/world-iter452/` are
rig-local scratch and are not published.

## Gate 0–2
- Kill switch absent (`mission-world.disabled`); `gh` = `sunholo-voight-kampff`; billing tripwire CLEAN.
- `mission_directives.sh --issue 635`: 0 allowlisted directives (40 comments; LEGACY watermark `2026-08-17T06:15:12Z`).
- Step 6a rc 0: 0 crash notices (control 107:4 ok; `#574` watermark absent → DEGRADED single-watermark read); 5 transcript-scan
  notices in the window, the same five iteration 451 reported.
- Skill: all 14 files (SKILL.md + 13 resources) byte-identical between `origin/dev` and the resolved symlink target.
- Local `dev` `9a40fe68` behind `origin/dev` `3f75717b`; state read from origin. Gate-1 base `3f75717b…@2026-11-28T22:57:42Z`.
- Ledger valid, 124 rows, 0 OPEN. Clause map: 1.0 clauses 1–7 MET. Pick = record-451 Next, row 243 V4 S10.
- `git diff --stat abedb3b9 3f75717b -- cmd host docs app` → empty; `abedb3b9` ancestor of `3f75717b`; quorum reader rc 0.

## Routing
- Resolver: designer `recipe claude:claude-opus-5-5` (not needed); planner `agent-tool opus fail-closed:env-pin`
  (derive-planner-lane same); executor `recipe claude:claude-haiku-5-5 declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`.
- Driver routing note: codex `gpt-6.2-sol` over daily ration (probe rc 75) for planner and executor.
- Executor lane probe `claude-role -- claude-sub -p 'reply with exactly: ok' --model claude-haiku-5-5`: rc 0, `ok`.
- Tokens: planner 420,376; executor in 6 / out 874 / cache read 64,526 / cache create 1,714; judge 99,209.

## Baseline (pristine 3f75717b, outside)
- 0 fails: store/authority/agentrun plain+race, verifygate (229 s), verbs, broker (254 s), surfacepage plain+race, checkrun-race, worktree-race.
- cmd-plain 11 (row-271 e2e, 344 s); daemon-plain 3 (362 s); daemon-race 3 (606 s).

## Plan checks (controller)
- Worktree after planner: only the two plan files untracked; HEAD = base; JSON `jq -e` ok.
- `ctl_roundtrip.sh M1 M2` on a fresh `git archive 3f75717b`: M1 113-line patch, M2 553-line patch; `diff -r` cmd/host/docs rc 0 at both.
- Planner ledgers: M1 `outside.M1.focused.h5YJ3j/named/ledger` 9 KILLED + 2 SURVIVED(must-live); M2 `outside.M2.focused.d4CUSo/named/ledger`
  42 KILLED, 1 EQUIVALENT-PROVEN, 2 SURVIVED (singles of the triple), 3 SURVIVED(must-live), 1 WRONG-ROW (the sibling killed at its own row).
- Planner whole compares on the M2 stage (`outside.M2.whole.QkxlIx/legs.txt`): all OK vs base; cmd race 392.694 s, daemon race 526.284 s ≤ 900 s.

## Executor and commits
- `exec-apply.log`: APPLY_OK M1, ACCEPT_OK M1 fast, SNAPSHOT_OK M1 (2/0/2), APPLY_OK M2, ACCEPT_OK M2 fast, SNAPSHOT_OK M2 (7/0/7),
  FINAL_APPLY_RC 0; manifests `shasum -c` ok; every snapshot file `cmp`-equal to `st-M1`/`st-M2`.
- Plan `ecdb1566`; M1 `e5a81edb` NUMSTAT 73 (`git diff 3f75717b e5a81edb -- cmd host app ':!*_test.go'` = 0 lines);
  M2 `7d12c827` NUMSTAT 592; both on `ACCEPT_OK … outside`/`outside-1777`, Chrome + broker subprocess test; M2 `COMMIT_GUARDS_OK`.
- HEAD files `cmp`-equal to the M2 snapshot.

## Judge re-measurement (controller, judge worktree at 7d12c827)
- Unmutated control: `TestOperatorFinishCardLink|TestOperatorFinishLinkedCard` in host/store + host/daemon rc 0.
- c1 `state IN ('claimed','running','confirmed')` (judge j06, applied): SURVIVED — defence in depth (a confirmed action holds no observed commit step).
- c2 `(owner=? OR 1)` (judge j07 intent): KILLED `TestOperatorFinishCardLink/owner`.
- c3 guard query error → `return nil` (judge j28): KILLED `TestOperatorFinishLinkedCard/store-error` (HTTP 200).
- c4 C8b disabled (judge j22): KILLED `TestOperatorFinishLinkedCard/cancelled` (reason text differs).
- c5 `linked > 1 && live != 1`: KILLED `TestOperatorFinishLinkedCard/cancelled`.
- Worktree restored clean.

## Merge check (scratch merge of 1d032152 + 7d12c827 = 0da3c8c0)
- build, vet (store/daemon/cmd), `go test -run '^$' ./...`, whole host/store, focused daemon, focused cmd, Chrome, `test_semantic_share.sh`,
  `semantic_share.sh --check` + report, `verify_ail.sh`: all rc 0.
- `go test -count=5 -run '^TestSeedRestartIgnoresASurvivingOldCopy$' ./host/broker/`: ok; `exec_seed*.go` unchanged 3f75717b → merge.

## Gate 3b
- PR #729 on `7d12c827`: attempt 1 red on `host/broker TestSeedRestartIgnoresASurvivingOldCopy/survivor` only; `rerun --failed` attempt 2 3/3 → MERGEABLE/CLEAN, `origin/dev` `1d032152` unmoved → merged `--match-head-commit` → **`3b9bc360`**. merge CI 3/3 at attempt 1 (run 46209912391: race, host build + test and ailang-code verify gates all success) → **LANDED.**
