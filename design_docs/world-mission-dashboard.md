# World mission dashboard — iteration 527 (2026-12-13)

- **This fire:** row 269 Phase 2a **S1e landed** (PR #990, merge `5f9500a5`). **Sprint S1 is complete** at 996 of 1,000 lines.
  - QUICKSTART now has a `profile preview` block, and a test runs its one command line verbatim through `/bin/sh`.
  - Preview now refuses a `go`/`toolchain` line with a trailing comment (`go 1.27 // newer`) or an invalid version (`go banana`). Both were false acceptances found by 526's judge.
  - The help paragraph and the QUICKSTART text now say exactly what preview reads and refuses.
- **Judge:** an Opus judge via the Agent tool in its own slot scored it PASS 91 with 0 blocking findings. QUICKSTART's line, run on a real Go repo, printed bytes identical to `profile init`.
  - It found one more false acceptance, on a malformed `go.mod`: a three-field `toolchain` line. The controller reproduced it. That finding and five minor ones go to hygiene row 307.
- **How it got there:** a Sonnet executor via `claude-sub` (283 s, $0 metered; codex over ration). Every claim it made was re-measured.
- **CI:** PR #990 was 2/4 at attempt 1, on two known flakes in untouched code (rows 259 and 266), and 4/4 at attempt 2. Dev `5f9500a5` was 4/4 at attempt 1.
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
  1. Row 269 Phase 2a S2 sprint plan (planner; 2,000–2,600 lines, expected cut S2a/S2b/S2c).
  2. Row 273 S2h, after D-WORLD-148.
  3. Row 269 Phase 2b activation design.
  4. Row 300 (measure first); hygiene rows 307, 305, 304, 303, 265/266, 297–299, 301, 302.
- **Bar:** 1.0 clauses 1–7 MET. Release `v1.0.0-rc.1`; v1.0.0 waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:** executor `claude:claude-sonnet-5-5` (756,729 tok); judge Agent `opus` (97,824 tok); metered $0. Over ration: codex, openrouter, google. Harness share 0/20.
- **Stale pin note:** CLAUDE.md still names v0.64.1; the gate pin is v1.0.0-rc.5.
- **Bookkeeping thread:** #845 (week of 2026-12-07).
