# World mission dashboard — iteration 513 (2026-12-11)

- **This fire:** row 273 Phase 3 (`D-WORLD-142 = A`, read-and-draft messaging). The **E33 re-size** is done and **S2d1 has landed** (PR #961, merge `4a05dcc9`).
  - The re-size used scratch trials that carry every planned test. They measure the rest of S2 at 1,504 lines, which puts the sprint at about 2,120 against the 1,500 cap (planned: 1,569).
  - S2d is too big for one checkpoint, so it splits into S2d1 and S2d2. The cap stands. **S2f is where it would be crossed**, and before S2f runs, a judged amendment chooses between raising the cap and moving S2h (the assistant restore and documentation) to S3.
  - S2d1 makes the messages connector run only the daemon's archived, verified `ailang` binary. It no longer runs whatever is on PATH. A missing, relative or empty binary is refused before anything starts, and store failures no longer leak diagnostics.
  - Content reads still refuse. Nothing is live until an attended daemon restart.
- **Judges (sonnet):**
  - Round 1: PASS 86, 0 blocking. It found that an empty workspace path would have become the current directory. The controller added that row.
  - Round 2 (fresh): PASS 88, 0 blocking.
  - The controller also fixed its own directive, which had asked for the wrong error type for a missing binary.
- **CI:**
  - Dev `97048b45` was red on arrival with a new flake (`TestOperatorRunnerProcessHandoff/after-kill`, broken pipe, first instance). It was green on rerun.
  - PR #961: 4/4 at attempt 1.
  - Dev `4a05dcc9`: 4/4 at attempt 1.
- **Sprint size:** 849 of 1,500 lines. S2d2 is allocated 218 and S2e 387.
- **DECISIONS FOR MARK (unchanged):**
  - **D-WORLD-148: which messages store should the connector read?**
    - A (recommended) the connector config names the store.
    - B forward the daemon's storage variables.
    - C local-only.
    - Default: S2a–S2g proceed fixture-only; S2h and live named-read grants wait.
  - **D-WORLD-146** (row 151 after four blocked rounds): A (recommended) split the S4 write path out · B revise once more · C plan S1 now · default parked.
- **FYI, not a decision yet:** the S2 cap choice at S2f (raise the cap or move S2h to S3). The loop will propose it with S2e's measured lines. Comment on the bookkeeping issue if you want to steer it.
- **Attended, yours:** rows 273 S1/S2 go live only with an attended daemon restart. Also row 291 D2 (enablement); credentials v12 one-way upgrade; row 290 PLE follow-ups; row 145; row 150 A1.
- **Next loop work:**
  1. Row 273 S2d2 (bounded capture plus the E35 witnesses), then S2e1/S2e2, then the S2f cap amendment.
  2. Row 269 Phase 2 split (D-WORLD-141 = C).
  3. Row 300 (PLE stateRoot cache, measure first).
  4. Hygiene rows 266, 297, 298 and 299.
- **Bar:** 1.0 clauses 1–7 MET. Release is `v1.0.0-rc.1`. The v1.0.0 tag waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:**
  - planner `codex:gpt-6.2-sol` (220,161 tok);
  - executor `codex:gpt-6.2-sol` (107,208 tok);
  - judges Agent `sonnet` (52,741 + 51,458 tok);
  - $0 metered.
- **Stale pin note:** CLAUDE.md still names v0.64.1; CI pins v1.0.0-rc.5.
- **Bookkeeping thread:** #845 (week of 2026-12-07).
