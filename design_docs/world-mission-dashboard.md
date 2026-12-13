# World mission dashboard — iteration 525 (2026-12-13)

- **This fire:** row 269 Phase 2a **S1c landed** (PR #986, merge `ebec8f6e`). `ailang-worldd profile preview` now exists as a terminal command.
  - It refuses a missing or malformed argument with one line naming the class (`missing-argument` / `invalid-argument`), or prints the exact bytes `profile init` would write. It runs no program and writes no file.
  - `TestProfilePreview` now drives the real CLI. It checks one success, a second project name, `--help`, and 14 argument rows + a precedence row. Each row asserts that no toolchain program ran and that the repo, module cache and HOME are unchanged.
  - The commit is 210 of 250 lines; the sprint is at 661 of 1,000.
- **Re-split (E13):** the first executor run came in at 266 lines and stopped, as the cap rule says. The QUICKSTART line and the test that runs it verbatim move to a new final checkpoint S1e, after S1d. That way the quickstart's description of what preview reads is true when it lands.
- **How it got there:** a Sonnet executor via `claude-sub`, 2 runs ($0 metered; codex over ration). The MiniMax judge ran on pi in its own slot ($0.92): PASS 86, 0 blocking, 48 mutants. The controller reproduced two survivors (no nonexistent-`--repo` row; the usage line is unasserted), and amendment E14 binds both to S1d.
- **CI:** PR #986 was 4/4 at attempt 1. Dev `ebec8f6e`: 3/4 at attempt 1 (row 299's known `host/daemon` teardown flake) → 4/4 at attempt 2.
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
  1. Row 269 S1d executor run: toolchain, marker, version and output-cap checks (E1–E4, E11, E13(c), E14).
  2. Then S1e: the QUICKSTART line, run verbatim.
  3. Row 273 S2h, after D-WORLD-148.
  4. Row 269 Phase 2b activation design.
  5. Row 300 (measure first); hygiene rows 305, 304, 303, 265/266, 297–299, 301, 302.
- **Bar:** 1.0 clauses 1–7 MET. Release `v1.0.0-rc.1`; v1.0.0 waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:** executor `claude:claude-sonnet-5-5` (1,339,658 tok); judge `pi:openrouter/minimax/minimax-m3` (13,766,242 tok, $0.92); metered $0.92. Over ration: codex, google. Harness share 0/20.
- **Stale pin note:** CLAUDE.md still names v0.64.1; the gate pin is v1.0.0-rc.5.
- **Bookkeeping thread:** #845 (week of 2026-12-07).
