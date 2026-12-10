# World mission dashboard — iteration 512 (2026-12-10)

- **This fire:** row 273 Phase 3 (`D-WORLD-142 = A`, read-and-draft messaging). **S2c2 landed** (PR #959, merge `49f81364`), which completes S2c.
  - The connector can now resolve a named read grant, `connector:<connector>:inbox-read:<inbox>`. It is staged only: content reads still refuse, and what agents see is unchanged until S2g.
  - The three witnesses S2c1 owed are in. One shows that concurrent drafts against a budget of 1 admit exactly one. One kills a projection that splits a grant at the first colon. One compares the whole budget map on every refused draft.
  - Nothing is live until an attended daemon restart.
- **Judges (sonnet):**
  - Round 1: PASS 88, 0 blocking. It showed that a bare split-lock bug slipped past the concurrency test 3 times in 50.
  - The controller made the test repeat the race for 200 rounds. That bug is now caught 30/30.
  - Round 2 (fresh): PASS 92, 0 blocking, no surviving mutant.
- **CI:**
  - Dev `271f3e5b` (#958) was red on arrival: row-266 flake, rerun green.
  - PR #959: 4/4 at attempt 2 (a row-299 flake at attempt 1).
  - Dev `49f81364`: 4/4 at attempt 1.
- **Sprint size:** S2 is at 616 of 1,500 lines. The remaining allocations project **1,569**, over the cap. Amendment E33 re-sizes S2d–S2h before S2d runs. No witness gets trimmed to fit.
- **DECISIONS FOR MARK (unchanged):**
  - **D-WORLD-148: which messages store should the connector read?**
    - A (recommended) the connector config names the store.
    - B forward the daemon's storage variables.
    - C local-only.
    - Default: S2a–S2g proceed fixture-only; S2h and live named-read grants wait.
  - **D-WORLD-146** (row 151 after four blocked rounds): A (recommended) split the S4 write path out · B revise once more · C plan S1 now · default parked.
- **Attended, yours:** rows 273 S1/S2 go live only with an attended daemon restart. Also row 291 D2 (enablement); credentials v12 one-way upgrade; row 290 PLE follow-ups; row 145; row 150 A1.
- **Next loop work:**
  1. Row 273 E33 re-sizing, then the S2d executor (archived binary, bounded capture), then S2e…S2g.
  2. Row 269 Phase 2 split (D-WORLD-141 = C).
  3. Row 300 (PLE stateRoot cache, measure first).
  4. Rows 266, 297, 298 and 299 (hygiene; 266 and 299 each hit again this fire).
- **Bar:** 1.0 clauses 1–7 MET. Release is `v1.0.0-rc.1`. The v1.0.0 tag waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:**
  - executor `codex:gpt-6.2-sol` (101,455 tok);
  - judges Agent `sonnet` (46,511 + 46,128 tok);
  - $0 metered.
- **Stale pin note:** CLAUDE.md still names v0.64.1; CI pins v1.0.0-rc.5.
- **Bookkeeping thread:** #845 (week of 2026-12-07).
