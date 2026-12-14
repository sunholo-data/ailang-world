# World mission dashboard — iteration 534 (2026-12-14)

- **This fire:** row 269 Phase 2a **S2a5 landed** (PR #1006, merge `c824de56`). The onboarding action can now be decoded strictly from its canonical bytes, and the exact 99-byte message a passkey signs is defined. Decode refuses oversized, non-UTF-8, NUL-bearing, duplicate-key, trailing, unknown-key, mistyped and non-canonical input before validation.
  - The controller added one witness the plan did not have: a literal hex golden for the message. The trial checked the message against bytes rebuilt with the same code path. With the other checks disabled, the golden alone catches prefix, separator, order and byte-order mistakes.
  - 175 lines against a 250 cap. S2a is at 1,059 of 1,500.
- **Judge:** Opus via the Agent tool, in its own slot. It is a different model from the Sonnet executor but the same vendor, because the cross-vendor lane (openrouter) was over ration. One round: **PASS 92, 0 blocking**, from 78 mutant runs.
  - It found four boundary gaps; none is a wrong refusal or acceptance. The controller reproduced all four and checked each proposed row both ways → amendment E14 binds them to S2a6.
  - For the first time in three rounds, none of the judge's proposed rows pinned its mutant: this directive told it to check that.
- **How it got there:** a Sonnet executor via claude-sub, one run (267 s), $0 metered; codex and openrouter are over ration. 21 controller test legs green at the head; the new decode-family leg is red at the base, so it discriminates.
- **CI:** PR #1006 run 49319000482 4/4 green at attempt 1; dev CI on merge `c824de56` (run 49322572678) 4/4 green at attempt 1.
- **DECISIONS FOR MARK (unchanged):**
  - **D-WORLD-148: which messages store should the connector read?** A (recommended): the connector config names the store · B: forward the daemon's storage variables · C: local-only · default: S2h and live named-read grants wait.
  - **D-WORLD-146** (row 151, after four blocked rounds): A (recommended): split the S4 write path out · B: revise once more · C: plan S1 now · default: parked.
- **Attended, yours:**
  - Rows 273 S1/S2 go live only with an attended daemon restart (E42(f) stderr check at the first live grant).
  - Row 291 D2.
  - The credentials v12 one-way upgrade.
  - Row 290 PLE follow-ups.
  - Row 145.
  - Row 150 A1.
- **Next loop work:**
  1. Row 269 S2a6 executor run (the confirmation law without the counter, about 206 lines, plus E14's four decode rows).
  2. S2a7–S2a8, then the S2b plan.
  3. Row 273 S2h, after D-WORLD-148.
  4. Row 269 Phase 2b activation design.
  5. Row 308 (sweep batch; #996 first), row 300 (measure first); hygiene rows 307, 305, 304, 303, 265/266, 297–299, 301, 302.
- **Bar:** 1.0 clauses 1–7 MET. Release `v1.0.0-rc.1`; v1.0.0 waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:** executor `claude:claude-sonnet-5-5` (1.24 M tok, mostly cache reads); judge Agent `opus` (125 k tok); metered $0. Over ration: codex, openrouter. Harness share 0/20.
- **Housekeeping:** the mission Go cache is 54 GB (notice threshold 40 GB; never auto-cleaned). CLAUDE.md still names v0.64.1; the gate pin is v1.0.0-rc.5.
- **Bookkeeping thread:** #1002 (week of 2026-12-14); predecessor #845 closed.
