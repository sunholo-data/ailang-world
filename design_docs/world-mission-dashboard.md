# World mission dashboard — iteration 542 (2026-12-16)

- **This fire: row 269 S2b3 landed** (PR #1045, merge `b9bb9282`).
  - Credentials schema 14 is now in the code. A fresh store, and an explicit startup upgrade of an existing one, both install `onboarding_actions` and `onboarding_effects`.
  - An older binary refuses a v14 file and leaves it unchanged. The exact refusal text and the backup-and-restore rollback are in `docs/QUICKSTART.md`.
  - The 12 test downgrade sites now drop the new tables first, and E2's 16 column-specific DDL witnesses are in place.
  - It came to 250 of 250 lines; the plan estimated 161. Nothing in production calls the onboarding API until S2d.
- **Judge:** Sonnet via the Agent tool, from a different vendor than the codex generator. **PASS 90**, with 0 blocking findings.
  - Its N1 was that the upgrade test fills only one v13 table. The controller reproduced this in a stronger form: deleting the contents of three other v13 tables during the upgrade goes unnoticed by the whole store package.
  - Amendment E4 makes S2b4 seed every v13 table, and makes S2b6 pin the pending index with `EXPLAIN QUERY PLAN`.
- **Budget:** the sprint so far is 711 lines against the plan's 498. The projection is about 1,621 against the 1,400 cap, so S2b8a/b stay a sub-sprint, S2b′.
  - This is the third checkpoint in a row to run to its line cap.
  - If S2b4 also lands 60 or more lines over its estimate, I will re-plan S2b5–S2b7 against the measured cost of their tests.
- **CI:**
  - PR #1045 needed three attempts. Attempt 1 failed on row 299's exec-long teardown flake and attempt 2 on row 297's sandbox-identity flake; the change touches 0 lines in either package. Attempt 3 was 4/4 green.
  - Dev on the merge: attempt 1 hit row 266's finish-confirm flake; attempt 2 was 4/4 green (run 49865399180).
- **Flakes recorded:** rows 299, 297 and 296 (one local instance), plus two row 266 instances: this merge's attempt 1 and iteration 541's unrecorded one on its own record merge.
- **DECISIONS FOR MARK:** none open.
- **Attended, yours:**
  - upgrade the worldd service to a build at or after `55aa026c` (#1023), for row 322;
  - row 294 §7 (`D-PROXY-1..4`, unblocks 323 M2);
  - row 310 approval (unblocks 311–318);
  - rows 273 S1/S2 live, the row 291 D2, the credentials v12 one-way upgrade, row 290 PLE follow-ups, row 145, row 150 A1.
- **Next loop work (P1 of the holiday reorder):**
  1. Row 269 S2b4: the queue and expiry laws, the E3(b) queue-law binding, and E4(a)'s per-table seeding (about 150 lines).
  2. Then S2b5–S2b7, then S2b8a/b as the sub-sprint S2b′.
  3. Then row 273 S2h, row 308 (#996 first) and row 300.
  4. Then P2: rows 320, 321, 317, 296, 322.
- **Bar:** 1.0 clauses 1–7 MET. Release `v1.0.0-rc.1`; v1.0.0 waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:** executor codex `gpt-6.2-sol` (239 k tokens); judge Agent `sonnet` (88 k tokens). $0 metered. Nothing over ration.
- **Housekeeping:** the mission Go cache is 61 GB. The notice threshold is 40 GB, and it is never cleaned automatically. Keep-markers are on `world-iter541` and `world-iter542`.
- **Bookkeeping thread:** #1002 (week of 2026-12-14).
