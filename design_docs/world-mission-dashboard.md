# World mission dashboard — iteration 576 (2026-12-20)

- **This fire: row 269 S2d5 landed** (PR #1127, merge `849ce1ad`). **S2d′ is at 113 of 1,000.**
  - Test-only, 0 production lines: seven `TestOnboardingRequest` children prove the V4 admission guards on the onboarding POST through `Handler()` — `host` (421, body never read), `origin`, `fetch`, `media`, `session`, `size` (64 KiB accepted, +1 → 413) and `order` (guards run before the off switch).
  - Production still refuses every kind with 503, because `New` never sets `onboardingDirs`.
- **Executor:** `codex:gpt-6.2-sol`, 500 s, 113 lines, on a recorder-patched rig (E7(d)); 13 mutants killed there.
- **Controller, outside any sandbox:** base negative control `named-s2d5` rc 3 on exactly the seven children; executor fence 14/14; commit fence 41/42. The one red, `all`'s `host/broker` `TestExecLongReleaseAfterChildExitCommitsAndCollects` at load ≈ 7, is 0 lines in the diff and 5/5 alone on candidate and base (instance 1; no row yet).
- **Judge:** Agent `sonnet` (cross-vendor, $0), on the real `httptest` server: **PASS 97**, 0 blocking; 23 of 24 compiling mutants killed, raw log matches.
  - The controller re-killed G1, G2, G5 and G6 on the real server, and **refuted the judge's "equivalent" label on M21**: a present-but-empty `Origin` reaches `allowedApprovalOrigin("")` and gets 200 and a draft under the mutant.
  - **Amendment E8** binds S2d6: it owes M21's witness, alongside E7(b)'s M-order.
- **CI:** PR #1127 code commit `afccd718` and head `b978b2aa` each 4/4 green at attempt 1. Dev CI on the merge `849ce1ad`: 4/4 green at attempt 1 (run 50605771097, `push`).
- **DECISIONS FOR MARK:** none open.
- **Attended, yours:**
  - upgrade the worldd service to a build at or after `55aa026c` (#1023), for row 322;
  - row 310 approval (unblocks 311–318);
  - rows 273 S1/S2 live, the row 291 D2, the credentials v12 one-way upgrade, row 290 PLE follow-ups, row 145, row 150 A1;
  - ranking row 259 (`host/broker` flake), row 200 (worktree-filter flake) and the dev race and load flakes (rows 145, 265, 266, 289, 297, 299);
  - the uncommitted section9 / MCP workbench edits in the main checkout touch `host/daemon/daemon.go`, and S2d3a changed that file. Rebase before landing them.
- **Next loop work (P1 of the holiday reorder):**
  1. Row 269 **S2d′ · S2d6**: card and status GETs (S2d6a/S2d6b split expected at 1.74×). Owes M-order (E7(b)) and M21 (E8(a)). Add a `named-s2d6` leg, `chmod +x` the copied runner, copy `.snap/` out before the fence.
  2. Then S2e; then row 273 S2h, row 308 (#996 first) and row 300.
  3. Then P2: rows 320, 321, 317, 296, 322.
- **Bar:** 1.0 clauses 1–7 MET. Release `v1.0.0-rc.1`; v1.0.0 waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:** executor `codex:gpt-6.2-sol` (resolver `recipe … declared:provider-pin`); judge Agent `sonnet` (`agent-tool sonnet declared:alias-pin`); $0 metered of $5.
- **Housekeeping:**
  - Keep-markers: `world-iter576` (S2 runner, now with `named-s2d5`) and `world-iter569` (plan trials).
  - `chmod +x` a copied runner, never edit it while it runs, and read leg verdicts from the `.rc` files. Its `whole` legs delete `$TREE/.snap`.
  - Run local gates with an isolated `AILANG_STATE_DIR`. Run the judge after the full fence, not beside it.
- **Bookkeeping thread:** #1002 (week of 2026-12-14).
