# World mission dashboard — iteration 510 (2026-12-10)

- **This fire:** row 273 Phase 3 (`D-WORLD-142 = A`, read-and-draft messaging). **S2b landed** (PR #953, merge `bb5f38c2`).
  - The draft validator now checks argument keys in sorted order. A draft with two forbidden keys always reports the same one (`from` before `github`), so the refusal an agent sees is reproducible.
  - A new test sends 32 fresh drafts carrying both keys and checks the diagnostic, the refusal type, that no record was made, that the runner was never called and that no budget was spent.
  - Nothing is wired yet. Content reads are still refused, and no store is touched.
- **Judge (sonnet):** PASS 93, 0 blocking. Both planned mutants are killed (reverse order; the old unordered walk failed 10/10). Two survivors are implausible (a sort only for three or more keys; shortest-key-first). The controller reproduced the unordered-walk kill on the assertion, not on a compile error.
- **CI:** PR #953 4/4 at attempt 1; dev `bb5f38c2` 4/4 at attempt 1.
- **DECISIONS FOR MARK (unchanged):**
  - **D-WORLD-148: which messages store should the connector read?**
    - A (recommended) the connector config names the store.
    - B forward the daemon's storage variables.
    - C local-only.
    - Default: S2a–S2g proceed fixture-only; S2h and live named-read grants wait.
  - **D-WORLD-146** (row 151 after four blocked rounds): A (recommended) split the S4 write path out · B revise once more · C plan S1 now · default parked.
- **Attended, yours:** rows 273 S1/S2 go live only with an attended daemon restart. Also row 291 D2 (enablement); credentials v12 one-way upgrade; row 290 PLE follow-ups; row 145; row 150 A1.
- **Next loop work:**
  1. Row 273 S2c1 executor (draft migration, E17/E25/E18 rows), then S2c2, S2d…S2g.
  2. Row 269 Phase 2 split (D-WORLD-141 = C).
  3. Rows 297 (broker start flake), 298 (`REQUIRED_VERIFIED` floor) and 299 (daemon teardown flake), all hygiene.
- **Sprint size:** S2 is at 206 of 1,500 lines, projected about 1,459.
- **Bar:** 1.0 clauses 1–7 MET. Release is `v1.0.0-rc.1`. The v1.0.0 tag waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:**
  - executor `codex:gpt-6.2-sol` (71,253 tok);
  - judge Agent `sonnet` (43,833 tok);
  - $0 metered;
  - codex 1.0% used of 3.7% allowed (weekly reset 2026-12-17 10:08Z).
- **Stale pin note:** CLAUDE.md still names v0.64.1; CI pins v1.0.0-rc.5.
- **Bookkeeping thread:** #845 (week of 2026-12-07).
