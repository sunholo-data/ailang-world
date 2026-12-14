# World mission dashboard — iteration 536 (2026-12-15)

- **This fire:** row 269 Phase 2a **S2a7a landed** (PR #1014, merge `25a7d18a`). World now refuses an onboarding confirmation whose passkey counter did not advance (replay, behind, reset to zero), and a verified onboarding proof exposes `Binds`, `ApprovedBy` and a copy of the passkey use for the later confirmation step.
  - 171 lines against a 250 cap. S2a is at 1,466 of 1,500.
  - **Re-split:** the whole S2a7 measured 229 lines, which would have taken S2a to 1,524. The executor stopped at its green Phase-A snapshot as directed. The cross-kind and binding families and the runner recheck (old S2a8) become sub-sprint S2a′ (cap 250, one checkpoint, about 156 lines) — amendment E16.
- **Judge:** Opus via the Agent tool, in its own slot. It is a different model from the Sonnet executor but the same vendor, because openrouter was over ration. One round: **PASS 92, 0 blocking**.
  - It ran 48 mutants and found two real test gaps: `Binds` would accept an invalid action, and the approver name is never varied. Neither is a wrong decision in the shipped code. The controller reproduced both and checked the proposed rows both ways → E16 binds them to S2a′1.
- **CI:** PR #1014 4/4 green at attempt 1; dev CI on merge `25a7d18a`: 4/4 green at attempt 1.
- **Gate 1:** dev was red on out-of-loop merge `4de4d75f` (PR #1013): the race job hit row 297's broker sandbox-start flake (fifth instance). A re-run went green.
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
  1. Row 269 S2a′1 executor run (cross-kind and binding families, E16's two rows, the runner recheck; about 156 of 250 lines).
  2. Then the S2b plan.
  3. Row 273 S2h, after D-WORLD-148.
  4. Row 269 Phase 2b activation design.
  5. Row 308 (sweep batch; #996 first), row 300 (measure first); hygiene rows 307, 305, 304, 303, 265/266, 297–299, 301, 302. Row 309 is the fleet's.
- **Bar:** 1.0 clauses 1–7 MET. Release `v1.0.0-rc.1`; v1.0.0 waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:** executor `claude:claude-sonnet-5-5` (1.81 M tok, mostly cache reads); judge Agent `opus` (125 k tok); metered $0. Over ration: codex, openrouter. Harness share 0/20.
- **Housekeeping:** the mission Go cache is 54 GB (notice threshold 40 GB; never auto-cleaned).
- **Bookkeeping thread:** #1002 (week of 2026-12-14); predecessor #845 closed.
