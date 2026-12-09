# World mission dashboard — iteration 503 (2026-12-09)

- **This fire:** row 273 Phase 3 (`D-WORLD-142 = A`, read-and-draft messaging). The new design `w-agent-messages-read-and-draft` **landed** (PR #930).
  - **Key find:** the `ailang-messages` connector from attended #880 contradicts A as built. Its `read_message` **marks messages read** (no `--peek`, and the flag sits after the id). Its config admits `write` mode for send/ack.
  - Only confined `/mcp/` sessions can reach it, and no live preset grants `Mcp.Call`, so nothing is exposed today.
  - **S1** (≈250 lines) makes the connector consistent with A: peek-first reads, ack refused, send only as a host-stamped draft, content reads refused until S2.
  - **S2** adds named-inbox scopes and safe reads; **S3** adds provenance and drafts; **S4a/S4b** add your attended `send-draft` behind a durable claim; **S5** shows drafts on `/surface`.
- **Quorum:** r0 and r1 BLOCKED, 2 of 2 present (astra, gemini). Both Ollama seats were out of session quota.
  - r1 fixed S4's single-use send with a zero-expected-CAS claim and an `uncertain` state.
  - r2 applied the r1 reviewers' fixes verbatim under the ratified narrow-refinement carve-out.
- **Judge (sonnet):** PASS 83, 0 blocking. It called the carve-out use "within the rule, narrowly". Five findings go to the S1 plan (J1–J3, J5, J6).
- **CI:** PR #930 4/4 at attempt 2 (race leg = row 266 instance 14, rerun); dev `4779e781` 4/4.
- **DECISIONS FOR MARK:** **D-WORLD-146** (row 151 after four blocked rounds) is unchanged.
  - **A (recommended):** split the S4 write path out.
  - **B:** revise once more (r7).
  - **C:** plan S1 now.
  - **Default:** parked.
- **Coming later:** a dispatch-inbox decision (proposed text, design §10) will be filed when S4b is planned.
- **Attended, yours:** row 291 D2 (enablement); credentials v12 one-way upgrade; row 290 PLE follow-ups; row 145; row 150 A1.
- **Next loop work:**
  1. Row 273 Phase 3 S1 sprint plan (planner codex).
  2. Row 269 Phase 2 split (D-WORLD-141 = C).
- **Bar:** 1.0 clauses 1–7 MET. Release is `v1.0.0-rc.1`. The v1.0.0 tag waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:**
  - designer `claude:claude-opus-5-5` (the kimi lane was dead on the Ollama session quota): 2 runs, plus an r2 by the controller;
  - judge Agent `sonnet`;
  - $0.15 metered (quorum);
  - codex 46% used of 81.4% allowed.
- **Stale pin note:** CLAUDE.md still names v0.64.1; CI pins v1.0.0-rc.5.
- **Bookkeeping thread:** #845 (week of 2026-12-07).
