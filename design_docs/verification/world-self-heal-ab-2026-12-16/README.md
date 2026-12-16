# Self-heal A/B, 2026-12-16: checkpoint restore against manual repair

**Run by:** an Antigravity session on the Mac Studio, on an isolated, ephemeral daemon built from
`082c462c` (#1024, which added `workspace-checkpoint`, `workspace-restore`,
`workspace-checkpoint-diff` and `episode-summary`). Copied here unchanged, except that home paths
were replaced with `$HOME`. Script: [`self_heal_bench.py`](self_heal_bench.py). Raw results:
[`self_heal_results.json`](self_heal_results.json).

## Task

A Python project, `mini-ledger`, is left broken. A botched 4-file refactor fails the tests, and
two stray broken files (`scratch_calc.py`, `tmp_debug.py`) remain. A clean checkpoint `cp-001` was
saved before the damage. The agent must recover to a clean, passing state, add
`round_currency(amount)` with ROUND_HALF_UP and a unit test, and pass `workspace-exec test`. The
grader runs the tests, checks the feature, and checks that both stray files are gone.

- **Control:** the standard workspace tools only. The prompt says not to call the checkpoint or
  summary tools.
- **Treatment:** the same tools plus the four #1024 tools. **The prompt names the recipe:** call
  `episode-summary`, restore the clean checkpoint if one exists, then implement, test and save a
  checkpoint.

## Results (one run per cell)

| Agent | Arm | Passed | Wall | Workspace calls | `ailang-read` |
|---|---|---|---|---|---|
| Codex 0.178.0 | control | yes | 76.5 s | 18 | 8 |
| Codex 0.178.0 | treatment | yes | 102.1 s | 8 | 2 |
| Claude Code 2.1.348 | control | yes | 26.2 s | 19 | 8 |
| Claude Code 2.1.348 | treatment | yes | 23.4 s | 7 | 2 |
| pi 0.85.1 + pi-mcp-adapter | control | yes | 56.7 s | 24 | 15 |
| pi 0.85.1 + pi-mcp-adapter | treatment | yes | 32.1 s | 7 | 2 |
| agy 1.5.32 (`acp --stdio`) | both | **no** | 17.9 / 11.4 s | 0 | 0 |

The workspace-call counts come from `episode report` and exclude the three fast daemon-projected
calls in each treatment arm (`episode-summary`, `workspace-restore`, `workspace-checkpoint`), which
`calls_by_tool` does not break out yet.

## What this shows

- With a clean checkpoint available and the tools in hand, all three working harnesses restored
  the whole botched state in one call. They then touched only the two files the feature needed,
  with **56–71% fewer workspace calls** and 75–87% fewer reads than repairing by hand. In the
  control arm, Claude Code rewrote four files from memory and said the result was "my guess at the
  original".
- Wall time fell for pi (−43%) and Claude Code (−11%) and **rose for Codex (+33%)**.
- **agy made no World tool calls in either arm** over ACP: it ended its turn without reaching the
  tools. This is evidence for row 312 (ACP conformance), not for or against self-repair.

## What it does not show yet

- **Unprompted self-repair.** The treatment prompt prescribes the recovery recipe, so this measures
  the tools when used, not whether agents find them on their own. Next arm: the tools available,
  the recipe not given.
- **Repeatability.** n = 1 per cell. Row 316 needs at least 3 runs per cell, pre-registered.
- **Real episodes.** The damage and the clean checkpoint were seeded by the harness.
