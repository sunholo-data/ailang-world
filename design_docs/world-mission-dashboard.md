# World mission dashboard — iteration 544 (2026-12-17)

- **This fire: row 269 S2b re-planned (amendment E6), and S2b5 landed** (PR #1051, merge `cf14a3d9`).
  - E6, from the planner: S2b1–S2b4 measured 932 lines. Tests ran 1.77× their estimates; production code ran 0.90×. With tests re-estimated at 1.8×, the sprint splits at the 1,400 cap.
    - S2b keeps S2b5 and S2b6, about 1,363 lines.
    - The sub-sprint S2b′ takes S2b7a, S2b7b, S2b8a and S2b8b: 774 of 1,000.
    - No scope is cut.
  - S2b5: V4 operator requests now share the pending cap of 16 with live onboarding rows, and refuse an action ID that an onboarding row holds. One private transaction helper feeds the proved admission law. On older schemas it runs no extra SQL.
  - S2b5 came to 213 of 250 lines against a plan of 206. The new test multiplier held within 8%.
  - Nothing in production calls the onboarding API until S2d.
- **Judge:** Sonnet via the Agent tool, from a different vendor than the codex generator. **PASS 84**, with 0 blocking findings.
  - It found two gaps that were already there before S2b5: the V4-side ID check and the `confirmed` count have no witness.
  - Amendment E7 adds witnesses C5 and C6 to S2b7b, about +22 lines.
- **CI:**
  - PR #1051: 4/4 green at attempt 1.
  - Dev on the merge: 4/4 green at attempt 1 (run 49942850688).
  - The local full `./...` had one red, row 289's verifygate fixture at load 8–12, in a package this change does not touch. It was green alone on both the candidate and the base.
- **Flakes recorded:** row 289 (one local instance).
- **DECISIONS FOR MARK:** none open.
- **Attended, yours:**
  - upgrade the worldd service to a build at or after `55aa026c` (#1023), for row 322;
  - row 294 §7 (`D-PROXY-1..4`, unblocks 323 M2);
  - row 310 approval (unblocks 311–318);
  - rows 273 S1/S2 live, the row 291 D2, the credentials v12 one-way upgrade, row 290 PLE follow-ups, row 145, row 150 A1.
- **Next loop work (P1 of the holiday reorder):**
  1. Row 269 S2b6: reads, the transaction sweep, and the EXPLAIN index pin. It closes S2b at about 1,370 of 1,400.
  2. Then the sub-sprint S2b′: S2b7a → S2b7b (with E7) → S2b8a → S2b8b.
  3. Then row 273 S2h, row 308 (#996 first) and row 300.
  4. Then P2: rows 320, 321, 317, 296, 322.
- **Bar:** 1.0 clauses 1–7 MET. Release `v1.0.0-rc.1`; v1.0.0 waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:** planner codex `gpt-6.3-astra` (145 k tokens); executor codex `gpt-6.2-sol` (95 k tokens); judge Agent `sonnet` (71 k tokens). $0 metered. Nothing over ration.
- **Housekeeping:** keep-markers are on `world-iter543` and `world-iter544`. The mission Go cache is never cleaned automatically.
- **Bookkeeping thread:** #1002 (week of 2026-12-14).
