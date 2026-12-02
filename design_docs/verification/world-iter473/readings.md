# Iteration 473 — readings (row 243 V4 S12)

All paths are under `~/.ailang/state/` on the rig. These are private scratch, cited so a later iteration can re-read them.

| Reading | Result | Evidence |
|---|---|---|
| Iteration 472 residue | plan 236,908 B + JSON salvaged, sha256 `00231a3c` / `2e61e43c` | `world-iter473/salvage-472/`, slot salvage `slots/ailang-world_world_plan-1/salvage-20261202T141821-47292` |
| Planner resume | FINAL; store gate rc 0; 9 mutant compiles rc 0; plan sha256 `e73d5af5` | `world-iter473/codex_planner_last.txt` |
| Executor r1 apply | FINAL_APPLY_RC 0; snapshots = stage trees (29/31/38), manifests OK | `world-iter473/exec/apply.out` |
| Sticky-TMPDIR control | `TestEpisodeFinishCredentialsMismatch` red at base and M1 with `PLAN_STICKY_TMP=1`, green at both without | controller transcript; `world-iter473/outside/` |
| Judge r1 | FAIL 58 (B1 ignored fixture, B2 catalogue guard) | `world-iter473/evaluator-r1.md`, `judge/mutants.ledger` |
| B2 reproduction | `TestOperatorLaunchWorker` ok at `st-base`, FAIL `catalogue` at `st-M1`, `st-M3` | controller transcript |
| Executor r2 rows | 11 killed of 13 attempted; J03/J07 equivalent; J08 untestable without root; J20 must-live | `world-iter473/exec/r2-mutants.txt` |
| Judge r2 | PASS 83, 0 blocking | `world-iter473/evaluator-r2.md`, `judge2/mutants.ledger` |
| Round-2 outside legs @ `cbd55b74` | new rows rc 0; whole cmd/daemon plain+race = base (+ sticky instrument red); guards OK; race rc 0; Chrome 2/2 alone | `world-iter473/outside/r2/summary` |
| Trial merge onto `0e001301` | clean; build/vet/verify_ail green; surfacepage 114/114; cmd = 11 row-271 reds | `world-iter473/merge/summary` |
| PR CI | `cbd55b74` attempt 1 race red (`host/surfacefollow` `TestBackoff`), attempt 2 3/3 | run 46897754515 |
| Merge CI | **3/3 success at attempt 1** (run 46908486714: verify, Go build+test, race) → **LANDED** | `world-iter473/ci_merge795_head365d5a63.verdict` |
