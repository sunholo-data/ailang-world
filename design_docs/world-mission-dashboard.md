# World mission dashboard — iteration 507 (2026-12-10)

- **This fire:** row 273 Phase 3 (`D-WORLD-142 = A`, read-and-draft messaging). **S1b2 landed** (PR #939, merge `67a1fc37`). **S1 is complete.**
  - A `send_message` draft is validated in the gateway before any budget is spent: only `inbox`, `message`, `title` and `correlation` are accepted, as strings, within the size and correlation laws.
  - The host then stamps `from = world:<episode>`. A caller-supplied `from` is refused, even an empty one, one equal to the stamp, or one set through `pin_args`.
  - The assistant's morning digest no longer asks for unread messages, and the README describes draft-only sending.
- **Controller fix after judge round 1:** a blank message was accepted, and an inbox of `" -x"` slipped past the dash guard. Both now refuse (`6899ca82`).
- **Judges (sonnet):** PASS 90, then PASS 93 on the fix, 0 blocking. S1b2 is 214 lines; S1 totals 816 of its 900 cap.
- **Full suite:** red only under rig load (10→23, other sessions). The four packages passed alone or fail identically at base (verifygate, row 289); CI passed all four.
- **CI:** PR #939 4/4 at attempt 1; dev `67a1fc37` 3/4 at attempt 1 (row 297 sandbox-start flake, fourth instance), 4/4 at attempt 2.
- **DECISIONS FOR MARK:** **D-WORLD-146** (row 151 after four blocked rounds) is unchanged.
  - **A (recommended):** split the S4 write path out.
  - **B:** revise once more (r7).
  - **C:** plan S1 now.
  - **Default:** parked.
- **Attended, yours:** row 273 S1 goes live only with an attended daemon restart. Also row 291 D2 (enablement); credentials v12 one-way upgrade; row 290 PLE follow-ups; row 145; row 150 A1.
- **Next loop work:**
  1. Row 273 S2 sprint plan: named-inbox reads that lift the content refusal (planner codex).
  2. Row 269 Phase 2 split (D-WORLD-141 = C).
  3. Row 297 (exec-long sandbox-start flake), now at four observed instances.
- **Bar:** 1.0 clauses 1–7 MET. Release is `v1.0.0-rc.1`. The v1.0.0 tag waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:**
  - executor `codex:gpt-6.2-sol` (88,768 tok);
  - judges Agent `sonnet` (61,915 + 41,258 tok);
  - $0 metered;
  - codex 50% used of 94.2% allowed.
- **Stale pin note:** CLAUDE.md still names v0.64.1; CI pins v1.0.0-rc.5.
- **Bookkeeping thread:** #845 (week of 2026-12-07).
