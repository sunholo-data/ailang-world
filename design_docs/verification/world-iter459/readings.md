# World iteration 459 — readings (row 243 V4 S11c)

All readings are first-party controller measurements unless marked otherwise. Paths under `~/.ailang/state/world-iter459/` are
rig-local scratch and are not published.

## Gate 0–2
- Kill switch absent (`mission-world.disabled`); `gh` = `sunholo-voight-kampff`; billing tripwire CLEAN.
- `mission_directives.sh --issue 635`: 0 allowlisted directives (49 comments; LEGACY watermark `2026-08-17T06:15:12Z`).
- Step 6a rc 0: 0 crash notices (control 107:4 ok; `#574` watermark absent → DEGRADED single-watermark read); 5 transcript-scan notices
  in the window, the same five iterations 451–458 reported; key names in the private controlplane notice only.
- Skill: all 14 files byte-identical between `origin/dev` and the resolved symlink target.
- Gate-1 base `63c88ded5b01ab5830d3e7728d46639e9cafe60e@2026-11-30T03:39:16Z`. Dev CI on `63c88ded`: 3/3 success.
- Ledger valid, 125 rows, 0 OPEN. Clause map: 1.0 clauses 1–7 MET. Pick = record-458 Next, row 243 V4 S11c.
- `git diff --stat f253d311 63c88ded -- cmd host docs app` empty; control `a9c6c39f..f253d311` 21 files, +1,217/−80.
- `gh` 2.99.0 `gh pr view --json` field list contains all 13 `finishPRFields` (judge-458 finding 1, field names only).

## Routing
- Resolver (followed verbatim): planner `recipe codex:gpt-6.2-sol declared:planner-lane-default-pin`; executor
  `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`; no designer.
- Codex ration 26.0% / 29.8% at Gate 3; 28.0% / 33.4% after the executor. Probe rc 0.
- Tokens: planner r1 551,845 (~68 min), r2 231,819 (~20 min); executor 64,694; evaluator Agent sonnet 152,985 (71 calls, ~35 min).

## Baseline (pristine `63c88ded`, outside, isolated state, v0.64.1)
store / authority / agentrun plain+race 0; verifygate 0 (176 s); verbs 0; broker 0 (264 s); surfacepage plain+race 0; checkrun race 0;
worktree race 0; cmd-plain 11 (row-271 e2e); daemon-plain 3; daemon-race 3 (the three SeTools e2e; 489 s).

## Planner, outside legs, round 2
- Round 1 outcome B: M1 389 / M2 550 / M3 1,400. Controller round trip `diff -r` rc 0 at all three stages.
- Outside before the executor: M1 focused `GATE_RESULT issue=0` (53 ids, `UNEXPECTED 0`, 946 s); M2 `issue=0` (1,153 s);
  M3 `issue=1`, `UNEXPECTED 2`: `s11c-record-key-expiry-at-write`, `s11c-record-daemon-historical-key` SURVIVED (whole route test PASS);
  M3 Chrome paired start/finish 3/3 vs 3/3.
- Round 2 (rc 0): both historical-clock branches redundant and removed; M1/M2 byte-identical; M3 1,398; round trip `diff -r` rc 0.
- Disk: `/System/Volumes/Data` 223 MiB → 149 MiB → 122 MiB free with World's runs stopped; first round-2 M3 run contaminated
  (pristine-base race reading: "no space left on device", "database or disk is full (13)") and discarded; a grep of every log this
  iteration found ENOSPC only in that run. Reclaimed World-owned scratch only (7 merged worktrees; 3,656 cache/state/export/tree dirs
  ≈ 11.6 GB; 312 repo-tree copies ≈ 34 GB, under `world-iter438..457`) → 36 GiB free. Ticket `disk-full:rig-data-volume`.
- Round-2 re-run: M3 focused `GATE_RESULT issue=0`, 52 ids, `UNEXPECTED 0` (4 must-lives survive; 1,396 s); Chrome paired 3/3 vs 3/3,
  finish under a 1777 parent PASS.

## Executor and commits
- `FINAL_APPLY_RC 0`; snapshots 6/0/6, 12/0/12, 24/0/24; manifests ok; `cmp` 6/6, 12/12, 24/24 equal to `st-M<k>`.
- Plan `411e35c3`; M1 `f1a84cbc` (389); M2 `032a1609` (550); M3 `97981f54` (1,398, `COMMIT_GUARDS_OK`); `git archive 97981f54` vs
  `st-M3` `diff -r` rc 0. Branch `sprint/world-iter459-row243-v4s11c` pushed (secret scan `scanned=27 hits=0 control=ok`); no PR.

## Judge (Agent sonnet, eval worktree at `97981f54`)
FAIL 62. B1: `TestEpisodeFinishRecordReuseAndSingleUse` red at head (`record push-failed: 200 want 409`), green at base.
B2: 16 of 26 own production mutants SURVIVED (list in the log entry). Report `~/.ailang/state/world-iter459/evaluator-r1.md`,
ledger `judge/mutants.ledger` (84 lines).
- Controller reproduction of B1: base worktree rc 0 (`--- PASS`), sprint head rc 1 (same line).
- Controller whole compare on `st-M3` (partial at record time): cmd-plain 11 = base; cmd-race 0 vs paired base 0 (753 s);
  daemon-plain 4 = base 3 ∪ {`TestEpisodeFinishRecordReuseAndSingleUse`}.
