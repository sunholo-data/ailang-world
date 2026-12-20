# World mission dashboard — iteration 581 (2026-12-20)

- **This fire: row 269 S2e2 landed** (PR #1140, merge `6251eee5`). **S2e at 351 of 950.** Test-only.
  - `newFrozenOnboarding`: a frozen, passkey-signed onboarding action for both kinds, built through the real draft route and `FreezeOnboardingDraft`. S2e3–S2e8 reuse it.
  - A read-only evidence helper (table counts, the row, `sign_count`/`last_used_at`, a sha256 walk of each destination directory).
  - Children `confirmFixture` (the judge accepts each kind's own assertion without consuming the key) and `confirmReview` (requested status and card against independent literals; no proof material on the card).
- **Executor:** `codex:gpt-6.2-sol`, 667 s, 225 lines; 11/11 mutants on a recorder-patched rig.
- **Controller:** base negative control rc 3 naming exactly the two children; executor fence 14/14 and commit fence 43/43 green outside any sandbox; reproduced the judge's O5 survivor and its one-line kill, F1 and F3, on the real server.
- **Judge:** Agent `sonnet` (cross-vendor, $0), real `httptest` server: **PASS 93**, 0 blocking, write proofs logged for every write mutant.
  - **Amendment E3:** S2e3 compares the fixture's stored challenge byte-for-byte (O5); the directory walk stays in every evidence comparison; measured kill lines.
- **CI:** PR #1140 code commit `6aed04c5` 4/4 green at attempt 1; head `8781405d` red at attempt 1 on row 259's `host/broker` seed-restart flake (docs-only increment; 10/10 locally on base and head) and green at attempt 2. Dev CI on the merge `6251eee5` 4/4 GREEN AT ATTEMPT 1 (run 50672584706).
- **DECISIONS FOR MARK:** none open.
- **Attended, yours:**
  - upgrade the worldd service to a build at or after `55aa026c` (#1023), for row 322;
  - row 310 approval (unblocks 311–318);
  - rows 273 S1/S2 live, the row 291 D2, the credentials v12 one-way upgrade, row 290 PLE follow-ups, row 145, row 150 A1;
  - ranking row 259 (`host/broker` seed-restart flake: hit on a docs-only PR head at both 580 and 581), row 200 (worktree-filter flake) and the dev race and load flakes (rows 145, 254/258, 265, 266, 289, 297, 299).
  - the uncommitted section9 / MCP workbench edits in the main checkout touch `host/daemon/daemon.go`. Rebase before landing them.
- **Next loop work (P1 of the holiday reorder):**
  1. Row 269 **S2e3** (confirm POST and inert round trip, 197 planned, declared a/b split). First: runner edits 2–4 as diffs with controls and the G-override rc 1/0 re-run (E1(e)). Carries E1(c), E2(a), E3(a). Then S2e4, then S2e′.
  2. Then row 273 S2h, row 308 (#996 first) and row 300.
  3. Then P2: rows 320, 321, 317, 296, 322.
- **Bar:** 1.0 clauses 1–7 MET. Release `v1.0.0-rc.1`; v1.0.0 waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:** executor `codex:gpt-6.2-sol` (resolver `recipe … declared:provider-pin`); judge Agent `sonnet` (`agent-tool sonnet declared:alias-pin`); $0 metered of $5.
- **Housekeeping:**
  - Keep-markers: `world-iter581` (S2 runner with `named-s2e2`, repro, copies of `rig.patch` and `mutate.py` under `ref/`) and `world-iter580`.
  - `chmod +x` a copied runner, never edit it while it runs, and read leg verdicts from the `.rc` files.
  - Run local gates with an isolated `AILANG_STATE_DIR`.
- **Bookkeeping thread:** #1002 (week of 2026-12-14). Monday 07:00 rotates it.
