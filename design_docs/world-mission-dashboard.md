# World mission dashboard — iteration 523 (2026-12-12)

- **This fire:** row 269 Phase 2a **S1a landed** (PR #982, merge `bceda260`). This is the law floor for `profile preview`, the terminal command that will print the exact profile bytes `profile init` would write.
  - It adds `design_docs/sketches/onboarding.ail`. Its refusal law `goPreviewRefusal` has ten classes in precedence order, and `previewSizeOk` is the 64 KiB cap. Both are proved in Z3 on the rc.5 pin.
  - It adds the Go mirror and `TestProfilePreviewLaws`, which replays all 25 sketch rows against Go. `verify_ail.sh` gains Leg 2j, and the five verifygate census pins move in the same commit.
  - The change is 236 of 250 lines, and the sprint stands at 236 of 1,000. The command itself arrives in S1b–S1d.
- **How it got there:** codex was over ration, so a Sonnet executor ran through `claude-sub` (5 min, $0 metered). The judge was MiniMax M3 on pi, in its own slot ($1.15 metered): PASS 92, 0 blocking, 15 mutants.
  - It found that a class string's spelling goes unchecked. The controller reproduced that, and amendment E11 binds it to the S1c/S1d rows.
  - It also found a pre-existing gate gap: a missing `REQUIRED_VERIFIED` entry means nothing is required. That is filed as row 304.
- **CI:** PR #982 was 4/4 at attempt 1. Dev `bceda260`: 4/4 at attempt 1 (run 49013467105) → LANDED.
- **DECISIONS FOR MARK (unchanged):**
  - **D-WORLD-148: which messages store should the connector read?** A (recommended) the connector config names the store · B forward the daemon's storage variables · C local-only · default: S2h and live named-read grants wait.
  - **D-WORLD-146** (row 151 after four blocked rounds): A (recommended) split the S4 write path out · B revise once more · C plan S1 now · default parked.
- **Attended, yours:** rows 273 S1/S2 go live only with an attended daemon restart (E42(f) stderr check at the first live grant). Also row 291 D2, the credentials v12 one-way upgrade, row 290 PLE follow-ups, row 145, row 150 A1.
- **Next loop work:**
  1. Row 269 S1b executor run (the seam shared with init, plus the exact-byte core), then S1c and S1d (E1–E4, E11).
  2. Row 273 S2h after D-WORLD-148.
  3. Row 269 Phase 2b activation design (try a live load first; size from a trial).
  4. Row 300 (measure first); hygiene rows 304, 303, 265/266, 297–299, 301, 302.
- **Bar:** 1.0 clauses 1–7 MET. Release `v1.0.0-rc.1`; v1.0.0 waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:** executor `claude:claude-sonnet-5-5` (990,143 tok); judge `pi:openrouter/minimax/minimax-m3` (16.1M tok, mostly cache reads); $1.15 metered. Harness share 0/20.
- **Stale pin note:** CLAUDE.md still names v0.64.1; the gate pin is v1.0.0-rc.5.
- **Bookkeeping thread:** #845 (week of 2026-12-07).
