# World iteration 454 — readings (row 243 V4 S10c)

All readings are first-party controller measurements unless marked otherwise. Paths under `~/.ailang/state/world-iter454/` are
rig-local scratch and are not published.

## Gate 0–2
- Kill switch absent (`mission-world.disabled`); `gh` = `sunholo-voight-kampff`; billing tripwire CLEAN.
- `mission_directives.sh --issue 635`: 0 allowlisted directives (43 comments; LEGACY watermark `2026-08-17T06:15:12Z`).
- Step 6a rc 0: 0 crash notices (control 107:4 ok; `#574` watermark absent → DEGRADED single-watermark read); 5 transcript-scan
  notices in the window, the same five iterations 451–453 reported.
- Skill: all 14 files (SKILL.md + 13 resources) byte-identical between `origin/dev` and the resolved symlink target.
- Main checkout `dev` 2 behind `origin/dev`; none of the 4 untracked paths exists in `origin/dev` (`git cat-file -e` absent ×4) →
  `merge --ff-only` to `d32a3bf9`. Gate-1 base `d32a3bf9…@2026-11-29T07:27:50Z`.
- Ledger valid, 124 rows, 0 OPEN. Clause map: 1.0 clauses 1–7 MET. Pick = record-453 Next, row 243 V4 S10c.
- `git diff --stat fb2d1a1c d32a3bf9 -- cmd host docs app` → empty; no `iter454` branch/worktree/PR.

## Routing
- Resolver: planner `agent-tool opus fail-closed:env-pin` (derive-planner-lane same); executor `recipe claude:claude-haiku-5-5
  declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`. Driver note: codex `gpt-6.2-sol` over ration (rc 75).
- Executor lane probe `claude-role -- claude-sub -p 'reply with exactly: ok' --model claude-haiku-5-5`: rc 0, `ok`.

## Baseline (pristine d32a3bf9, outside)
- 0 fails: store/authority/agentrun plain+race, verifygate (306 s), verbs, broker (265 s), surfacepage plain+race, checkrun-race, worktree-race.
- cmd-plain 11 (row-271 e2e, 377 s); daemon-plain 3 (404 s); daemon-race 4 (658 s; the three SeTools reds + `TestSeToolsRunBenchmarkTasksEndToEnd`).

## Planner premises, controller-verified
- `host/approval/verb.go:25` `VerbRequestLifetime = 10 * time.Minute`; `cmd/ailang-worldd/episode_finish.go:429` scope `time.Now().Unix() + 900`.
- `host/store/operator_schema.sql:49-61`: `kind` admits `'push'`, `phase IN ('reserved','observed')`, `CHECK (phase <> 'reserved' OR receipt IS NULL)`.
- `host/store/operator_steps.go:36`: `reserveOperatorStep` requires `state IN ('claimed', 'running') AND expires_at > ?`.

## Build
- `ctl_roundtrip.sh M1 M2` on a fresh `git archive d32a3bf9`: M1 162-line patch, M2 832-line patch; `diff -r` cmd/host/docs rc 0 at both.
- `exec-apply.log`: APPLY_OK/ACCEPT_OK fast/SNAPSHOT_OK for M1 and M2, FINAL_APPLY_RC 0; manifests ok; snapshot files `cmp`-equal to
  `st-M1` (4/4) and `st-M2` (13/13), 0 deleted.
- Plan `eb353bda`; M1 `a4528e9a` NUMSTAT 88 (`ACCEPT_OK` outside/outside-1777, broker subprocess test ok).
- M2 attempt 1 refused: `COMMIT_GUARDS NEW FAIL SET: host/broker TestPublisherErrorRedactsTheSecretAndKeepsTheMarker` —
  `registry_publish_test.go:1533: validator observed [{GET / … HasAPIKey:false} {POST /publish … HasAPIKey:true APIKeyLen:40}]`.
  Attribution: alone on the M2 tree 3/3 ok, alone on base 2/2 ok; `go list -deps ./host/broker/` includes `host/store`.
- M2 attempt 2 unchanged: `ACCEPT_OK` outside/outside-1777, `host/appmanifest` ok, `COMMIT_GUARDS_OK`; `48efbb48` NUMSTAT 735;
  HEAD files `cmp`-equal to the snapshot (0 differ).
- Public-publish scan of the pushed files (15): `verdict=clean hits=0 control=ok` (run after the push — recorded slip). PR body
  scanned before `gh pr create`: clean.

## Judge and controller re-measure
- Judge sonnet PASS 86 (26/26/18/8/8), ledger 63 lines: 45 KILLED, 12 SURVIVED, 6 INSTRUMENT-FAILURE.
- Controller mutants on the judge worktree at `48efbb48` (unmutated `TestOperatorFinishPushReservation` and
  `TestOperatorFinishRouteWorker` rc 0):
  - `ctl-res-once` (drop the `NOT EXISTS … kind='push'` clause) KILLED `TestOperatorFinishPushReservation/reserved`.
  - `ctl-res-expiry` INSTRUMENT-FAILURE (anchor matched 2×); `ctl-res-expiry2` (expiry check removed) and `ctl-res-expiry3`
    (`>=` → `>`) KILLED `…/expired`.
  - `ctl-res-approved` (drop `v.outcome='approved'`) SURVIVED — equivalent: `credentials_schema.sql:132`
    `CHECK ((outcome IS 'approved') = (approved_by IS NOT NULL AND artifact IS NOT NULL AND decision_ref IS NOT NULL))`.
  - `ctl-f6-head` KILLED `readback/f6-head-same-title`, `f6-head-new-title`; `ctl-f6-body` KILLED `readback/f6-body`.
  - Tree restored: `git status --porcelain` empty.

## Gate 3b
- PR #733 on `48efbb48`: ailang-code verify gate, go host build + test gate, go race gate — all SUCCESS (attempt 1).
- `MERGEABLE CLEAN`, `origin/dev` `d32a3bf9` unmoved → `gh pr merge --merge --match-head-commit 48efbb48…` → `0c1e09e3`.
- Merge `0c1e09e3`: merge CI 3/3 at attempt 1 (run 46246847248: race, host build + test and ailang-code verify gates all success) → **LANDED.**
