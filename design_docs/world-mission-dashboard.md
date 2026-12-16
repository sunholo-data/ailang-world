# World mission dashboard — iteration 543 (2026-12-16)

- **This fire: row 269 S2b4 landed** (PR #1049, merge `a26e689d`).
  - The two admission laws are proved and bound. `onboardingQueueDecision` decides link, conflict, capacity or admit, each as an exact iff. `onboardingExpired` expires only draft, requested and confirmed work, at `expires <= now`.
  - The Go mirrors are internal, and `TestOnboardingQueueLaws` replays every sketch row and pins both contracts.
  - E4(a): the migration test now seeds every v13 table. Deleting the rows of any one of the 15 during the upgrade is caught, including the three that slipped through at S2b3.
  - It came to 221 of 250 lines; the plan estimated about 150. Nothing in production calls the onboarding API until S2d.
- **Judge:** Sonnet via the Agent tool, from a different vendor than the codex generator. **PASS 93**, with 0 blocking findings.
- **Budget, and the re-plan it triggers:** every S2b checkpoint has landed 45–89 lines over its estimate, always in the tests. The sprint is at 932 lines against the plan's 633, and the remaining estimates would pass the 1,400 cap before S2b8.
  - Amendment E5: the next fire re-plans S2b5–S2b8 from the measured test cost before any executor runs, and splits at the cap into S2b and the sub-sprint S2b′. No scope is cut.
- **CI:**
  - PR #1049: 4/4 green at attempt 1 (run 49898778940).
  - Dev on the merge: 4/4 green at attempt 1 (run 49903282720).
  - The local full `./...` had five reds at load 15–37, in three packages this change does not touch. All five passed alone on both the candidate and the base.
- **Flakes recorded:** row 289 (verifygate default-flow fixture: red 6/6 on candidate and base at load 25–37, green alone at ≈5) and row 296 (one local instance). Remote CI needed no reruns this fire.
- **DECISIONS FOR MARK:** none open.
- **Attended, yours:**
  - upgrade the worldd service to a build at or after `55aa026c` (#1023), for row 322;
  - row 294 §7 (`D-PROXY-1..4`, unblocks 323 M2);
  - row 310 approval (unblocks 311–318);
  - rows 273 S1/S2 live, the row 291 D2, the credentials v12 one-way upgrade, row 290 PLE follow-ups, row 145, row 150 A1.
- **Next loop work (P1 of the holiday reorder):**
  1. Row 269: re-plan S2b5–S2b8 per E5(a) (planner), then S2b5.
  2. Then S2b6–S2b7, then the sub-sprint S2b′.
  3. Then row 273 S2h, row 308 (#996 first) and row 300.
  4. Then P2: rows 320, 321, 317, 296, 322.
- **Bar:** 1.0 clauses 1–7 MET. Release `v1.0.0-rc.1`; v1.0.0 waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:** executor codex `gpt-6.2-sol` (164 k tokens); judge Agent `sonnet` (74 k tokens). $0 metered. Nothing over ration.
- **Housekeeping:** the mission Go cache is 67 GB. The notice threshold is 40 GB, and it is never cleaned automatically. Keep-markers are on `world-iter542` and `world-iter543`.
- **Bookkeeping thread:** #1002 (week of 2026-12-14).
