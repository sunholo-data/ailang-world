# World mission dashboard — iteration 506 (2026-12-09)

- **This fire:** row 273 Phase 3 (`D-WORLD-142 = A`, read-and-draft messaging). **S1b1 landed** (PR #936, merge `5a9aba75`).
  - Config load now refuses any `ailang-messages` tool in a mode the checked law rejects: `send_message` only as a draft; `ack_message` and unknown tools never.
  - The gateway refuses write tools and message-content reads before scope and budget. `list_messages`/`read_message` stay refused until S2; `list_inboxes` still works.
  - The connector can no longer run `messages ack` or `messages send` at all.
- **Over the cap, ruled OK by the judge:** S1b1 is 346 lines against its 250 cap. Production code is +28/−44; the rest is forced migration of the existing tests. Amendment E10 raises the sprint cap from 700 to 900, so S1b2 gets ≤298.
- **Judge (sonnet):** PASS 84, 0 blocking, nine mutants reproduced. Its findings become E11 (S1b2) and E12 (S2).
- **Full suite:** base 9,729 PASS / 0 FAIL. On S1b1, `cmd/ailang-worldd` timed out once under overlapping runs; alone it passed (2,394 PASS in 465 s).
- **CI:** PR #936 4/4 at attempt 1; dev `5a9aba75` 3/4 at attempt 1 (`host/broker` sandbox-start flake, third observed instance → row 297), 4/4 at attempt 2.
- **DECISIONS FOR MARK:** **D-WORLD-146** (row 151 after four blocked rounds) is unchanged.
  - **A (recommended):** split the S4 write path out.
  - **B:** revise once more (r7).
  - **C:** plan S1 now.
  - **Default:** parked.
- **Attended, yours:** row 291 D2 (enablement); credentials v12 one-way upgrade; row 290 PLE follow-ups; row 145; row 150 A1. Row 273 S1 goes live only with an attended daemon restart.
- **Next loop work:**
  1. Row 273 S1b2: draft key/size/correlation checks, `world:<ep>` stamp, README and heartbeat text, plus E11.
  2. Row 273 S2: named-inbox reads, which lift the content refusal.
  3. Row 269 Phase 2 split (D-WORLD-141 = C).
- **Bar:** 1.0 clauses 1–7 MET. Release is `v1.0.0-rc.1`. The v1.0.0 tag waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:**
  - executor `codex:gpt-6.2-sol` (111,491 tok);
  - judge Agent `sonnet` (63,849 tok);
  - $0 metered;
  - codex 50% used of 90.9% allowed.
- **Stale pin note:** CLAUDE.md still names v0.64.1; CI pins v1.0.0-rc.5.
- **Bookkeeping thread:** #845 (week of 2026-12-07).
