# World mission dashboard — iteration 524 (2026-12-12)

- **This fire:** row 269 Phase 2a **S1b landed** (PR #984, merge `fa2ba187`). This is the shared seam and the generator core for `profile preview`, the terminal command that will print the exact profile bytes `profile init` would write.
  - `profile init` now builds proposals through three extracted helpers (`proposalBytes`, `assembleProposal`, `goResolved`). Preview's `previewGoProposal` uses the same helpers, so its bytes are init's.
  - `TestProfilePreview` proves preview's bytes equal real init's file, that no toolchain program runs (counter 1 → 0), and that a path the parser refuses gives `unrepresentable`.
  - The change is 215 of 250 lines, and the sprint stands at 451 of 1,000. The command and its argument checks arrive in S1c, the toolchain/marker checks in S1d.
- **How it got there:** a Sonnet executor ran through `claude-sub` (4 min, $0 metered), because codex was over ration. The resolver's MiniMax judge lane was over ration too (`openrouter`), so the judge was Agent Opus in its own slot ($0): PASS 93, 0 blocking, 41 mutants.
  - It found two survivors, which the controller reproduced: preview ignoring its project name, and the refusal helper hard-coding its class. Amendment E12 binds both to S1c.
  - It also found a pre-existing gap: no test pins `GOPROXY=off` and the other Go env hardening values. That is filed as row 305.
- **CI:** PR #984 was 4/4 at attempt 1. Dev `fa2ba187`: 4/4 at attempt 1 (run 49036479719) → LANDED.
- **DECISIONS FOR MARK (unchanged):**
  - **D-WORLD-148: which messages store should the connector read?** A (recommended) the connector config names the store · B forward the daemon's storage variables · C local-only · default: S2h and live named-read grants wait.
  - **D-WORLD-146** (row 151 after four blocked rounds): A (recommended) split the S4 write path out · B revise once more · C plan S1 now · default parked.
- **Attended, yours:** rows 273 S1/S2 go live only with an attended daemon restart (E42(f) stderr check at the first live grant). Also row 291 D2, the credentials v12 one-way upgrade, row 290 PLE follow-ups, row 145, row 150 A1.
- **Next loop work:**
  1. Row 269 S1c executor run (CLI, argument rows, the quickstart line run verbatim; E4, E11, E12), then S1d (E1–E4, E11).
  2. Row 273 S2h after D-WORLD-148.
  3. Row 269 Phase 2b activation design (try a live load first; size from a trial).
  4. Row 300 (measure first); hygiene rows 305, 304, 303, 265/266, 297–299, 301, 302.
- **Bar:** 1.0 clauses 1–7 MET. Release `v1.0.0-rc.1`; v1.0.0 waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:** executor `claude:claude-sonnet-5-5` (1,044,284 tok); judge Agent `opus` (110,323 tok); $0 metered. Over ration: codex, openrouter, google. Harness share 0/20.
- **Stale pin note:** CLAUDE.md still names v0.64.1; the gate pin is v1.0.0-rc.5.
- **Bookkeeping thread:** #845 (week of 2026-12-07).
