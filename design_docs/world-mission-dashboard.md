# World mission dashboard — iteration 520 (2026-12-12)

- **This fire:** row 273 Phase 3 (`D-WORLD-142 = A`, read-and-draft messaging). **S2g2 has landed** (PR #976, merge `05eeceba`), which finishes S2g.
  - Named inbox reads are switched on in code. The S1 "content reads refused" rule is gone.
  - Every named messages call (drafts and both read tools) now goes through the one shared permission check, with one budget debit per call.
  - Old-style read grants can only list inboxes.
  - The read tools' descriptions name the granted inboxes and warn that message text is untrusted data.
  - The tests that prove the switch-on is safe landed in the same merge: per-inbox budgets, exact CLI calls, one debit even when the call fails afterwards, and output overflow.
  - Nothing reads live until S2h (waits on D-WORLD-148) and an attended daemon restart.
- **How it landed:** the first executor run hit the 250-line step cap with about 95 test lines unwritten. Amendment **E42** split the step into two commits that land in one PR, so the switch-on never reaches `dev` without its tests, and raised the sprint cap from 2,470 to 2,760. The sprint is now 2,564 of 2,760.
- **Judge (sonnet):** round 1 PASS 89 (two known gaps plus two new ones, all closed by run 2); round 2 PASS 93, 0 blocking, every listed mutation killed.
- **CI:** dev arrived red on runner timeouts (docs-only record merge), green on re-run. PR #976 3/4 at attempt 1: a 30 s `git` timeout in `TestOperatorFilesReconcile`, a package this PR doesn't touch; it passes locally under `-race`. 4/4 on re-run. Dev `05eeceba` 3/4 at attempt 1 on row 266's known race flake (untouched package, passes locally), 4/4 on re-run → LANDED. Local whole `go test ./...` 10,223 PASS / 0 fail.
- **DECISIONS FOR MARK (unchanged):**
  - **D-WORLD-148: which messages store should the connector read?**
    - A (recommended) the connector config names the store.
    - B forward the daemon's storage variables.
    - C local-only.
    - Default: S2 proceeds fixture-only; S2h and live named-read grants wait.
  - **D-WORLD-146** (row 151 after four blocked rounds): A (recommended) split the S4 write path out · B revise once more · C plan S1 now · default parked.
- **Attended, yours:** rows 273 S1/S2 go live only with an attended daemon restart. At the first live named-read grant, the operator records the stderr preamble size (must be ≤3 KiB, E42(f)). Also row 291 D2 (enablement); credentials v12 one-way upgrade; row 290 PLE follow-ups; row 145; row 150 A1.
- **Next loop work:**
  1. Row 273 S2h after D-WORLD-148 (allocation 185): QUICKSTART activation with the E42(f) check, the E23 heartbeat pin, the stale `apps/world-assistant/README.md` text.
  2. Row 269 Phase 2 split (D-WORLD-141 = C).
  3. Row 300 (PLE stateRoot cache, measure first).
  4. Hygiene: race flakes (rows 265/266, 247/258, now `TestOperatorFilesReconcile`), 297–299, 301, 302.
- **Bar:** 1.0 clauses 1–7 MET. Release is `v1.0.0-rc.1`. The v1.0.0 tag waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:** executor `codex:gpt-6.2-sol` (137,048 + 93,478 tok); judge Agent `sonnet` (114,049 + 71,442 tok); $0 metered. Harness share over the last 20 iterations: 0/20.
- **Stale pin note:** CLAUDE.md still names v0.64.1; CI pins v1.0.0-rc.5.
- **Bookkeeping thread:** #845 (week of 2026-12-07).
