# World mission dashboard — iteration 504 (2026-12-09)

- **This fire:** row 273 Phase 3 (`D-WORLD-142 = A`, read-and-draft messaging). The **S1 sprint plan landed** (PR #932, merge `e87be4d1`).
  - **S1a** (≈219 lines): the `messagesauthority.ail` S1 laws with Z3 contracts, Go mirrors bound by a parsed drift test, and a flags-first `messages read --peek --json <id>` argv seam.
  - **S1b** (now split into S1b1 + S1b2, each ≤250): content reads refused until S2, `ack_message` refused, `send_message` only as a host-stamped draft, a config-load guard, draft key/size/correlation checks.
  - **Behaviour change you will see (J2):** a world-assistant session granted `Mcp.Call` loses message listing/reading until S2; inbox discovery stays. No shipped preset grants it today.
  - **J6:** the "never sends" guarantee is scoped to the built-in connector. The planner found 12 local exec profiles / 44 commands and no `messages send`; `Ailang.Run` and `Ailang.CLI` have fixed argv.
- **Judge (sonnet):** PASS 81, 0 blocking. Main risk: S1b's test budget. Its six amendments (E1–E6) are binding in the plan.
- **CI:** PR #932 4/4 at attempt 1; dev `e87be4d1` 3/4 at attempt 1 (row 259 seed-restart flake, docs-only), 4/4 after `rerun --failed`.
- **DECISIONS FOR MARK:** **D-WORLD-146** (row 151 after four blocked rounds) is unchanged.
  - **A (recommended):** split the S4 write path out.
  - **B:** revise once more (r7).
  - **C:** plan S1 now.
  - **Default:** parked.
- **Coming later:** a dispatch-inbox decision (design §10) will be filed when S4b is planned.
- **Attended, yours:** row 291 D2 (enablement); credentials v12 one-way upgrade; row 290 PLE follow-ups; row 145; row 150 A1. Row 273 S1 lands live only with an attended daemon restart.
- **Next loop work:**
  1. Row 273 Phase 3 S1a (executor codex), then S1b1 and S1b2.
  2. Row 269 Phase 2 split (D-WORLD-141 = C).
- **Bar:** 1.0 clauses 1–7 MET. Release is `v1.0.0-rc.1`. The v1.0.0 tag waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:**
  - planner `codex:gpt-6.2-sol` (256,548 tok);
  - judge Agent `sonnet` (91,560 tok);
  - $0 metered;
  - codex 47% used of 84.2% allowed.
- **Stale pin note:** CLAUDE.md still names v0.64.1; CI pins v1.0.0-rc.5.
- **Bookkeeping thread:** #845 (week of 2026-12-07).
