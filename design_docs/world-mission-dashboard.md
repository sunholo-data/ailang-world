# World mission dashboard — iteration 545 (2026-12-17)

- **This fire: row 269 S2b6 landed, closing sub-sprint S2b** (PR #1053, merge `d13bd825`).
  - The store can now read an onboarding action under a deadline (`ReadOnboardingAction`), projecting expiry on the returned row without writing.
  - A transaction-only sweep expires due pending rows one guarded UPDATE per ID, stamping the original deadline.
  - New test `TestOnboardingQueue` (`/read`, `/expiry`): all ten states on both sides of the deadline and at equality, checked against the proved expiry and transition laws; an `EXPLAIN QUERY PLAN` pin on the `onboarding_pending` index.
  - 250 of 250 lines against a plan of 225 (every witness present). **S2b closes at 1,395 of 1,400.**
  - Nothing in production calls the onboarding API until S2d.
- **Judge:** Sonnet via the Agent tool, a different vendor from the codex generator. **PASS 89**, 0 blocking. It re-ran all ten executor kills itself.
  - One gap, reproduced by the controller: swapping the scanner's `Input`/`InputDigest` columns survives. Amendment E8 adds a read-back witness to S2b7a, about +4 lines.
- **CI:**
  - PR #1053: 4/4 green at attempt 2. Attempt 1's host leg hit row 259's `host/broker` flake (0 broker lines in the diff).
  - Dev on the merge: 4/4 green at attempt 1 (run 49979791498).
  - The local full `./...` was green (689 s).
- **Flakes recorded:** row 259 (PR #1053 attempt 1).
- **DECISIONS FOR MARK:** none open.
- **Attended, yours:**
  - upgrade the worldd service to a build at or after `55aa026c` (#1023), for row 322;
  - row 294 §7 (`D-PROXY-1..4`, unblocks 323 M2);
  - row 310 approval (unblocks 311–318);
  - rows 273 S1/S2 live, the row 291 D2, the credentials v12 one-way upgrade, row 290 PLE follow-ups, row 145, row 150 A1.
- **Next loop work (P1 of the holiday reorder):**
  1. Row 269 S2b′ · S2b7a: `RequestOnboardingDraft` (A1–A3 + E8), the first production INSERT. Re-measure first; about 220 of 250.
  2. Then S2b7b (with E7) → S2b8a → S2b8b, about 800 of 1,000.
  3. Then row 273 S2h, row 308 (#996 first) and row 300.
  4. Then P2: rows 320, 321, 317, 296, 322.
- **Bar:** 1.0 clauses 1–7 MET. Release `v1.0.0-rc.1`; v1.0.0 waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:** executor codex `gpt-6.2-sol` (109 k tokens); judge Agent `sonnet` (67 k tokens). No designer or planner was due. $0 metered. Nothing over ration.
- **Housekeeping:** keep-markers are on `world-iter544` and `world-iter545`. The mission Go cache is never cleaned automatically.
- **Bookkeeping thread:** #1002 (week of 2026-12-14).
