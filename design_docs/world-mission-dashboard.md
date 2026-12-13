# World mission dashboard — iteration 526 (2026-12-13)

- **This fire:** row 269 Phase 2a **S1d landed** (PR #988, merge `54f1e00a`). `ailang-worldd profile preview` now checks what it reads.
  - It refuses an unpinned or changed Go toolchain, and a `go.mod` that is missing, a link, a directory or FIFO, over 64 KiB, or sits beside `pyproject.toml`/`uv.lock`/`package.json`/`ailang.toml`. It also caps its own output. Every refusal class still comes from the law.
  - `TestProfilePreview` grew from 16 to 47 passing rows, each checking that no toolchain program ran and that the repo, module cache and HOME are unchanged.
  - The commit is 221 of 250 lines; the sprint is at 882 of 1,000.
- **Judge findings → S1e (E15):** the controller reproduced two false acceptances on a built binary: a `go 1.27 // newer` line, and `go banana`. Both print bytes where preview should refuse. E15 binds S1e to fix both, make the help paragraph exact, and add three witness rows. Safe-direction edge cases go to new hygiene row 307.
- **How it got there:** a Sonnet executor via `claude-sub` ($0 metered; codex over ration). An Opus judge via the Agent tool in its own slot: PASS 88, 0 blocking, 26 of its own mutants plus every plan mutant.
- **CI:** PR #988 was 4/4 at attempt 1. Dev `54f1e00a` was 4/4 at attempt 1.
- **Fleet fix observed:** row 306 is resolved (fleet #2726). This fire's resolver skipped the over-ration MiniMax lane by itself and named Opus as judge.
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
  1. Row 269 S1e executor run: the QUICKSTART line run verbatim, plus E15. This closes S1.
  2. Row 273 S2h, after D-WORLD-148.
  3. Row 269 Phase 2b activation design.
  4. Row 300 (measure first); hygiene rows 307, 305, 304, 303, 265/266, 297–299, 301, 302.
- **Bar:** 1.0 clauses 1–7 MET. Release `v1.0.0-rc.1`; v1.0.0 waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:** executor `claude:claude-sonnet-5-5` (2,074,326 tok); judge Agent `opus` (139,736 tok); metered $0. Over ration: codex, openrouter, google. Harness share 0/20.
- **Stale pin note:** CLAUDE.md still names v0.64.1; the gate pin is v1.0.0-rc.5.
- **Bookkeeping thread:** #845 (week of 2026-12-07).
