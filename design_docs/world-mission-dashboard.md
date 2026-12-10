# World mission dashboard — iteration 508 (2026-12-10)

- **This fire:** row 273 Phase 3 (`D-WORLD-142 = A`, read-and-draft messaging). **The S2 sprint plan landed** (PR #941, merge `9d36fd35`).
  - S2 gives agents reads of named inboxes. It runs in eight checkpoints (S2a–S2h), each ≤250 lines, about 1,440 lines against a 1,500 cap.
  - The temporary content-read refusal is lifted only in S2g, after the row check, list re-filter, output allowlist, untrusted wrapping, stdout cap and payload cap all have tests.
- **New finding:** the connector's child process receives only six environment variables, so it opens the daemon user's **local** SQLite messages store, which may not be the store your inboxes live in. This already holds for S1's `list_inboxes`. Filed as **D-WORLD-148**.
- **Judges (sonnet):** PASS 77 with one blocking finding (test-runner timeouts below measured durations), fixed; then PASS 84, 0 blocking. Amendments E14–E30 bind the plan.
- **CI:** PR #941 4/4 and dev `9d36fd35` 4/4, both at attempt 1.
- **DECISIONS FOR MARK:**
  - **D-WORLD-148 (new): which messages store should the connector read?**
    - **A (recommended):** the connector config names the store (`local`, or `gcp` plus a project); the host passes exactly that; without it, content reads refuse.
    - **B:** forward a fixed list of storage variables from the daemon's own environment.
    - **C:** local-only, documented.
    - **Default:** S2a–S2g proceed (fixture-only); S2h and any live named-read grant wait.
  - **D-WORLD-146** (row 151 after four blocked rounds) is unchanged. A (recommended) split the S4 write path out · B revise once more · C plan S1 now · default parked.
- **Attended, yours:** rows 273 S1 (and later S2) go live only with an attended daemon restart. Also row 291 D2 (enablement); credentials v12 one-way upgrade; row 290 PLE follow-ups; row 145; row 150 A1.
- **Next loop work:**
  1. Row 273 S2a executor run (laws, J3 order rows, export census), then S2b…S2g.
  2. Row 269 Phase 2 split (D-WORLD-141 = C).
  3. Row 297 (exec-long sandbox-start flake), four observed instances.
- **Sizing note:** the design's slice estimates are 3–6× low (S1 816 vs ~250, S2 ≈1,440 vs ~250), so S3–S5 are likely several thousand lines.
- **Bar:** 1.0 clauses 1–7 MET. Release is `v1.0.0-rc.1`. The v1.0.0 tag waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:**
  - planner `codex:gpt-6.2-sol` (255,237 tok);
  - judges Agent `sonnet` (190,291 + 61,650 tok);
  - $0 metered;
  - codex 54% used of 98.4% allowed.
- **Stale pin note:** CLAUDE.md still names v0.64.1; CI pins v1.0.0-rc.5.
- **Bookkeeping thread:** #845 (week of 2026-12-07).
