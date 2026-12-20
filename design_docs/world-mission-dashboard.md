# World mission dashboard — iteration 577 (2026-12-20)

- **This fire: row 269 S2d6a landed** (PR #1131, merge `561bf27a`). **S2d′ is at 216 of 1,000.**
  - `GET /surface/onboarding-actions/<id>/status.json` reads a drafted action back: a read-only store open, one `ro.ReadOnboardingAction` call, the status projection at the approval clock (+22 production). The card `GET /<id>` stays 405 until S2d6b.
  - Three new `TestOnboardingRequest` children (`status`, `missing`, `methods`) and the two owed witnesses: E7(b) M-order and E8(a) M21.
  - Production still refuses every kind with 503, because `New` never sets `onboardingDirs`.
- **Split:** S2d6 re-estimated at ≈255 (1.74×), above 225, so the pre-declared S2d6a/S2d6b split was taken. S2d6a landed at 103.
- **Executor:** `codex:gpt-6.2-sol`, 501 s, on a recorder-patched rig (E7(d)); 10 mutants killed there.
- **Controller, outside any sandbox:** base negative controls rc 3 (`named-s2d6a`, `no-onboarding-caller`, `build-pair`); executor fence 14/14; commit fence **42/42** on the first pass.
- **Judge:** Agent `sonnet` (cross-vendor, $0), on the real `httptest` server: **PASS 94**, 0 blocking.
  - The controller re-killed D4, D6, M-order and M21 on the real server.
  - **Survivor X5 is a real gap:** a writer open instead of read-only answers 503 `Busy` while another writer is held; no committed test sees it.
  - **The judge's X10 measured the wrong function** (its regex anchored on a call site and mutated the POST); re-measured on the read itself, killed.
  - **Amendment E9** binds S2d6b: witnesses for X5 and X1, a HEAD pin with X13, declaration-anchored mutant regexes.
- **CI:** PR #1131 code commit `7a59f598` 4/4 green at attempt 1; head `00f84555` 4/4 green at attempt 1 (run 50616219480). Dev CI on the merge: 4/4 green at attempt 1 (run 50618189673, `push`).
- **DECISIONS FOR MARK:** none open.
- **Attended, yours:**
  - upgrade the worldd service to a build at or after `55aa026c` (#1023), for row 322;
  - row 310 approval (unblocks 311–318);
  - rows 273 S1/S2 live, the row 291 D2, the credentials v12 one-way upgrade, row 290 PLE follow-ups, row 145, row 150 A1;
  - ranking row 259 (`host/broker` flake), row 200 (worktree-filter flake) and the dev race and load flakes (rows 145, 265, 266, 289, 297, 299). **Row 266 recurred on dev at `1c7716f7`** (#1128, run 50605063192, race job).
  - the uncommitted section9 / MCP workbench edits in the main checkout touch `host/daemon/daemon.go`, and S2d3a changed that file. Rebase before landing them.
- **Next loop work (P1 of the holiday reorder):**
  1. Row 269 **S2d′ · S2d6b**: the card (template, `card`, `verbs`; O02 verbs still work). Owes E9(a) X5, E9(b) X1, E9(c) HEAD/X13. Add a `named-s2d6b` leg, `chmod +x` the copied runner, copy `.snap/` out before the fence.
  2. Then S2e (confirm route); then row 273 S2h, row 308 (#996 first) and row 300.
  3. Then P2: rows 320, 321, 317, 296, 322.
- **Bar:** 1.0 clauses 1–7 MET. Release `v1.0.0-rc.1`; v1.0.0 waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:** executor `codex:gpt-6.2-sol` (resolver `recipe … declared:provider-pin`); judge Agent `sonnet` (`agent-tool sonnet declared:alias-pin`); $0 metered of $5.
- **Housekeeping:**
  - Keep-markers: `world-iter577` (S2 runner, now with `named-s2d6a` and the one-read-call guard) and `world-iter569` (plan trials).
  - `chmod +x` a copied runner, never edit it while it runs, and read leg verdicts from the `.rc` files. Its `whole` legs delete `$TREE/.snap`.
  - Run local gates with an isolated `AILANG_STATE_DIR`. Run the judge after the full fence, not beside it.
- **Bookkeeping thread:** #1002 (week of 2026-12-14).
