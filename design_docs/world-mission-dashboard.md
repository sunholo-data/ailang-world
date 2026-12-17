# World mission dashboard — iteration 547 (2026-12-17)

- **This fire: row 269 S2b′ · S2b7b landed** (PR #1059, merge `8a7581ae`). It is test-only.
  - `TestOnboardingQueue/contention` pins A4 and E9's two active-key rows:
    - two operations on one target give one draft and a typed conflict, sequential and raced;
    - an expired draft frees its target while its original operation still links;
    - action IDs are disjoint across both tables, including a terminal V4 row;
    - a target differing only in device or only in basename is admitted.
  - `/taps` pins A6: for each kind, two identical taps give one durable row that matches the decoded envelope, with no review stored.
  - A new store-local `onboardingDraftFixture` covers both kinds, and the freeze rows (F1–F5) will reuse it.
  - 238 of 250 lines against a plan of about 127 (every witness present). **S2b′ stands at 488 of 1,000.** No production change.
- **Judge:** Sonnet via the Agent tool, a different vendor from the codex generator. **PASS 92**, 0 blocking.
  - It re-ran every plan-named mutant. Of its own nine mutants, eight were killed and one is equivalent.
  - The controller reproduced `o_terminal`'s kill.
- **Amendment E10:** the 1,000-line sub-sprint cap now binds S2b′'s tail (remainder ≈514+ at the observed overrun). The S2b8b fire re-measures and opens S2b″ at the green S2b8a boundary if it would pass 1,000. No witness is dropped and no cap is raised.
- **CI:** PR #1059 4/4 green at attempt 1. Dev on the merge: 4/4 green at attempt 1 (run 50053064603). Local full `./...` rc 0 in 490 s (52 packages).
- **Flakes:** none this fire (row 259 did not recur; local `./...` clean at load 2.5–7).
- **DECISIONS FOR MARK:** none open.
- **Attended, yours:**
  - upgrade the worldd service to a build at or after `55aa026c` (#1023), for row 322;
  - row 310 approval (unblocks 311–318);
  - rows 273 S1/S2 live, the row 291 D2, the credentials v12 one-way upgrade, row 290 PLE follow-ups, row 145, row 150 A1;
  - ranking row 259 (`host/broker` seed-restart flake, six dev reds since iteration 540).
- **Next loop work (P1 of the holiday reorder):**
  1. Row 269 S2b′ · S2b7c: A5 + E7's C5/C6 + E9's overflow row, about 97 planned, after re-measuring.
  2. Then S2b8a → S2b8b (S2b″ if the 1,000 cap would be passed).
  3. Then row 273 S2h, row 308 (#996 first) and row 300.
  4. Then P2: rows 320, 321, 317, 296, 322. P3 includes row 294 → 323 M2.
- **Bar:** 1.0 clauses 1–7 MET. Release `v1.0.0-rc.1`; v1.0.0 waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:** executor codex `gpt-6.2-sol` (108 k tokens); judge Agent `sonnet` (65 k tokens). No designer or planner was due. $0 metered. Nothing over ration.
- **Housekeeping:** keep-markers are on `world-iter546` and `world-iter547`. The mission Go cache is never cleaned automatically.
- **Bookkeeping thread:** #1002 (week of 2026-12-14).
