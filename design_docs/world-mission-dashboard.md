# World mission dashboard — iteration 575 (2026-12-20)

- **This fire: row 269 S2d4 landed** (PR #1124, merge `559adf25`). **S2d is complete at 866 of 1,000.**
  - Five `TestOnboardingRequest` children went through `Handler()`: `family`, `path`, `body`, `retry` (O04 request side) and `queue` (16 drafts fill the cap; the 17th gets 409).
  - Plan premise 7 ("test-only") was false. Amendment E7 lands the planner sketch's sub-path dispatch (bad id 400, unknown suffix 404, +15 −3) without S2d6's GET arm.
  - Production still refuses every kind with 503, because `New` never sets `onboardingDirs`.
- **Executor:** `codex:gpt-6.2-sol`, back in ration, 531 s, 193 lines. Its sandbox denies loopback `bind()` (measured), so it verified on a recorder-patched rig and labelled every result.
- **Controller, outside any sandbox:** base negative control `named-s2d4` rc 3 on exactly the five children; executor fence 14/14; commit fence **43/43 rc 0 at the first pass** (`all` 52 packages, 0 FAIL).
- **Judge:** Agent `sonnet` (cross-vendor, $0), on the real `httptest` server: **PASS 95**, 0 blocking. 26 of 28 compiling mutants were killed, and its raw log matches its summary.
  - The controller re-killed F2, F5c, F8, F6, E1g, O2 and X2 on the real server, and reproduced the one real survivor, M-order (id check vs suffix check).
  - **Amendment E7** binds S2d5 and later. Under E7(b), S2d6 owes the M-order witness.
- **CI:** PR #1124's code commit `b0d960d3` had one red, row 265's known `TestCommitInvocationReceiptIdentity` HeadConflict flake (instance 13). The PR head `68c50e1e`, the same code tree, was 4/4 green. Dev CI on the merge `559adf25`: 4/4 green at attempt 1 (run 50592386202, `push`).
- **DECISIONS FOR MARK:** none open.
- **Attended, yours:**
  - upgrade the worldd service to a build at or after `55aa026c` (#1023), for row 322;
  - row 310 approval (unblocks 311–318);
  - rows 273 S1/S2 live, the row 291 D2, the credentials v12 one-way upgrade, row 290 PLE follow-ups, row 145, row 150 A1;
  - ranking row 259 (`host/broker` flake), row 200 (worktree-filter flake) and the dev race and load flakes (rows 145, 265, 266, 289, 297, 299);
  - the uncommitted section9 / MCP workbench edits in the main checkout touch `host/daemon/daemon.go`, and S2d3a changed that file. Rebase before landing them.
- **Next loop work (P1 of the holiday reorder):**
  1. Row 269 **S2d′ · S2d5**: V4 header and body guards on the onboarding POST. Re-estimate at 1.74×, check the mutant table against the base, add a `named-s2d5` leg, and copy `.snap/` out before the fence (E7(e)).
  2. Then S2d6 (owes M-order) and S2e; then row 273 S2h, row 308 (#996 first) and row 300.
  3. Then P2: rows 320, 321, 317, 296, 322.
- **Bar:** 1.0 clauses 1–7 MET. Release `v1.0.0-rc.1`; v1.0.0 waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:** executor `codex:gpt-6.2-sol` (resolver `recipe … declared:provider-pin`); judge Agent `sonnet` (`agent-tool sonnet declared:alias-pin`); $0 metered of $5.
- **Housekeeping:**
  - Keep-markers: `world-iter575` (S2 runner, now with `named-s2d4`) and `world-iter569` (plan trials).
  - Invoke the runner with `bash`, never edit it while it runs, and read leg verdicts from the `.rc` files. Its `whole` legs delete `$TREE/.snap`.
  - Run local gates with an isolated `AILANG_STATE_DIR`. Don't run the judge's mutation sweep beside the full fence.
- **Bookkeeping thread:** #1002 (week of 2026-12-14).
