# Iteration 474 — readings (row 243 V4 S13)

All paths are under `~/.ailang/state/` on the rig. These are private scratch, cited so a later iteration can re-read them.

| Reading | Result | Evidence |
|---|---|---|
| Planner r1 | FINAL; 2 milestones, ~658 LOC, nothing cut; 353,625 tok | `world-iter474/codex_planner_last.txt` |
| Chrome leg r1 | "census incomplete": `ps -Eww` cannot read Chrome's env on macOS (own-shell control shows HOME) | `world-iter474/outside/chrome.log` |
| Chrome A/B | Crashpad `settings.dat` and RLZ land under `CFFIXED_USER_HOME`, else the real `~/Library`; `HOME` ignored | controller transcript |
| Planner r2 | FINAL; `CFFIXED_USER_HOME` in three Chrome drivers; 151,790 tok | `world-iter474/codex_planner_r2_last.txt` |
| Chrome leg r2 | PASS 7: base leaked 3/3, stage 0/3, no survivors | `world-iter474/outside/chrome_r2.log` |
| Live herdr r2 | flake: `herdr-client.sock` exceeds `sun_path` (103/104/105 chars at 8/9/10-digit suffix) | `world-iter474/outside/herdr_r2.log` |
| Planner r3 | FINAL; short `/private/tmp` root, both sockets length-checked; 151,285 tok | `world-iter474/codex_planner_r3_last.txt` |
| Live herdr r3 | 3/3 PASS; `HERDR-ADOPT` KILLED | `world-iter474/outside/herdr_r3_{1,2,3}.log`, `mutants_M2_r3.log` |
| Real herdr untouched | 14 workspaces before and after; no `s13`/`w474h`/`iter474` in its log | `world-iter474/outside/real-snap-{before,after,after-r3}.json` |
| Executor apply | FINAL_APPLY_RC 0; FAST M1 10, M2 18; snapshots = stage trees (5/16 files); blobs = snapshots | `world-iter474/exec/apply.log`, `snap/` |
| Whole legs M1/M2 | cmd plain+race = base (11 row-271 reds), daemon = base (3), 0 new | `world-iter474/outside/whole_M{1,2}.log` |
| Load reds | setools e2e 3/3 green alone at stage and base; verifygate `valid_ledger` red at base only | `world-iter474/outside/setools_rerun/` |
| Judge r1 | PASS 84, 0 blocking; 22 mutants, 20 killed; N1–N4 carries | `world-iter474/evaluator-r1.md`, `judge/mutants.ledger` |
| PR CI | attempt 1 race red (`scripts/marketingcheck` cleanup 125 s, run 46948225126), attempt 2 3/3 | `world-iter474/ci_pr802_head5f12c3fa*.verdict`, `ci_fail_143702236049.log` |
| Marketing rerun | `-race` green at stage and base (~28 s) | `world-iter474/outside/marketing_rerun/` |
| Merge CI | **3/3 success at attempt 1** (run 46957646922: verify, Go build+test, race) → **LANDED** | `world-iter474/ci_merge802_head85b5fa6f.verdict` |
