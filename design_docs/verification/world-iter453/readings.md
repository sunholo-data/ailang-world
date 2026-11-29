# World iteration 453 — readings (row 243 V4 S10b)

All readings are first-party controller measurements unless marked otherwise. Paths under `~/.ailang/state/world-iter453/` are
rig-local scratch and are not published.

## Gate 0–2
- Kill switch absent (`mission-world.disabled`); `gh` = `sunholo-voight-kampff`; billing tripwire CLEAN.
- `mission_directives.sh --issue 635`: 0 allowlisted directives (42 comments; LEGACY watermark `2026-08-17T06:15:12Z`).
- Step 6a rc 0: 0 crash notices (control 107:4 ok; `#574` watermark absent → DEGRADED single-watermark read); 5 transcript-scan
  notices in the window, the same five iterations 451–452 reported.
- Skill: all 14 files (SKILL.md + 13 resources) byte-identical between `origin/dev` and the resolved symlink target.
- Main checkout `dev` 66 behind `origin/dev`; none of the 4 untracked paths exists in `origin/dev` (`git cat-file -e` absent ×4) →
  `merge --ff-only` to `64018078`. Gate-1 base `64018078…@2026-11-29T02:57:57Z`. Dev check-runs 3/3 success.
- Ledger valid, 124 rows, 0 OPEN. Clause map: 1.0 clauses 1–7 MET. Pick = record-452 Next, row 243 V4 S10b.
- `git diff --stat 3b9bc360 64018078 -- cmd host docs app` → empty; no `iter453` branch/worktree/PR.

## Routing
- Resolver: planner `agent-tool opus fail-closed:env-pin` (derive-planner-lane same); executor `recipe claude:claude-haiku-5-5
  declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`. Driver note: codex `gpt-6.2-sol` over ration (rc 75).
- Executor lane probe `claude-role -- claude-sub -p 'reply with exactly: ok' --model claude-haiku-5-5`: rc 0, `ok`.

## Baseline (pristine 64018078, outside)
- 0 fails: store/authority/agentrun plain+race, verifygate (225 s), verbs, broker (240 s), surfacepage plain+race, checkrun-race, worktree-race.
- cmd-plain 11 (row-271 e2e, 315 s); daemon-plain 3 (433 s); daemon-race 3 (497 s).

## Round 1
- `ctl_roundtrip.sh M1 M2` on a fresh `git archive 64018078`: M1 597-line patch, M2 582-line patch; `diff -r` cmd/host/docs rc 0 at both.
- `exec-apply.log`: APPLY_OK/ACCEPT_OK fast/SNAPSHOT_OK for M1 (13/0/13) and M2 (16/0/16), FINAL_APPLY_RC 0; manifests ok; every
  snapshot file `cmp`-equal to `st-M1`/`st-M2`.
- Plan `e603d810`; M1 `7092255e` NUMSTAT 401; M2 `1a314398` NUMSTAT 901; both `ACCEPT_OK … outside`/`outside-1777`, Chrome, broker
  subprocess test; M2 `COMMIT_GUARDS_OK`, semantic_share arms 10/10. HEAD files `cmp`-equal to the snapshots.
- PR #731 CI on `1a314398`: 3/3 SUCCESS.
- Judge r1 FAIL 66; blocker verified first-party: selector `owner=?` (`host/store/operator_finish_card.go:145-160`) bound to
  `h.Owner.Nonce` (`cmd/ailang-worldd/operator_finish_card.go:65`), `Nonce: rand.Text()` per start (`operator_runner.go:86`);
  `grep "SET owner" host/store/*.go` → only the claim (`operator_cas.go:147`).

## Round 2
- Plan `c7d2a6dd`; `exec-apply-r2.log`: APPLY_OK M3, ACCEPT_OK M3 fast, SNAPSHOT_OK M3 (17/0/17), FINAL_APPLY_RC 0; 17/17 `cmp`-equal to `st-M3`.
- M3 `6addb5f5` NUMSTAT 1,117 cumulative; `ACCEPT_OK M3 outside`/`outside-1777`, Chrome, `COMMIT_GUARDS_OK`, semantic_share 10/10.
- Judge r2 PASS 86. Controller mutants on the judge worktree at `6addb5f5` (apply-checked: pattern count ≥ 1 and hash changed):
  control-store rc 0; control-cmd rc 0; competitor check off → KILLED `TestPutLinkedVerbRequest/live-competitor`; put-writer
  `liveRunner` removed → KILLED `TestOperatorFinishRouteWorker/card/live-owner-not-stolen`; selector owner filter restored (NULL owner)
  → KILLED on every `card/*` row; `git status --porcelain` empty after.
- PR #731 CI on `6addb5f5`: 3/3 SUCCESS at attempt 1; `MERGEABLE CLEAN`; `origin/dev` = `64018078` at merge time.
- Merge `fb2d1a1c`: Merge CI 3/3 at attempt 1 (run 46235442976: race, host build + test and ailang-code verify gates all success) → **LANDED.**
