# World mission dashboard — iteration 578 (2026-12-20)

- **This fire: row 269 S2d6b landed** (PR #1133, merge `a4df58c5`). **S2d′ closes at 386 of 1,000.**
  - `GET /surface/onboarding-actions/<id>` renders the onboarding card: an `html/template` card under `setSurfaceHeaders`, sharing the one read-only `ro.ReadOnboardingAction` call with `status.json`. A wrong or undecodable stored envelope is 409 (+43 −6 production).
  - Two new `TestOnboardingRequest` children (`card`, `verbs`) and E9's three owed witnesses (a held writer, an absent credentials path, HEAD 405).
  - Production still refuses every kind with 503, because `New` never sets `onboardingDirs`.
- **Size:** re-estimated ≈155 (under 225), so it ran whole; 170 lines.
- **Executor:** `codex:gpt-6.2-sol`, 666 s, on a recorder-patched rig (E7(d)); 12 mutants killed there.
- **Controller, outside any sandbox:** base negative control `named-s2d6b` rc 3 naming exactly `card` and `verbs`; executor fence 13/13; commit fence **43/43** on the first pass.
- **Judge:** Agent `sonnet` (cross-vendor, $0), on the real `httptest` server: **PASS 95**, 0 blocking, 35 builds.
  - The controller re-killed D2, X5, X13 and D3 on the real server.
  - **Survivors T5–T8 are real gaps:** the card's reason text, status link, style and title are unpinned (T6 and T8 reproduced).
  - **Amendment E10** binds S2e: pin those four fields; no credit for a mutant without a printed diff.
- **CI:** PR #1133 code commit `dda7e5ed`: host gate red at attempts 1 and 2 on known flakes in packages with no `host/daemon` dependency (row 297 `host/broker`; row 254/258 `scripts/marketingcheck`), AND 4/4 GREEN AT ATTEMPT 3. Head `266e4351` 4/4 GREEN AT ATTEMPT 1. Dev CI on the merge: 4/4 GREEN AT ATTEMPT 1.
- **DECISIONS FOR MARK:** none open.
- **Attended, yours:**
  - upgrade the worldd service to a build at or after `55aa026c` (#1023), for row 322;
  - row 310 approval (unblocks 311–318);
  - rows 273 S1/S2 live, the row 291 D2, the credentials v12 one-way upgrade, row 290 PLE follow-ups, row 145, row 150 A1;
  - ranking row 259 (`host/broker` flake), row 200 (worktree-filter flake) and the dev race and load flakes (rows 145, 254/258, 265, 266, 289, 297, 299). **Rows 297 and 254/258 both fired on PR #1133** (one re-run each).
  - the uncommitted section9 / MCP workbench edits in the main checkout touch `host/daemon/daemon.go`. Rebase before landing them.
- **Next loop work (P1 of the holiday reorder):**
  1. Row 269 **S2e plan** (the confirm route; ≈820 extrapolated): a planner fire, judge on the plan. It must carry E10(a) (T5–T8 card witnesses), O04's confirm transport, row 303's non-dependency and the QUICKSTART rebase rule.
  2. Then row 273 S2h, row 308 (#996 first) and row 300.
  3. Then P2: rows 320, 321, 317, 296, 322.
- **Bar:** 1.0 clauses 1–7 MET. Release `v1.0.0-rc.1`; v1.0.0 waits on rows 150/151 (D-WORLD-81).
- **Routing this fire:** executor `codex:gpt-6.2-sol` (resolver `recipe … declared:provider-pin`); judge Agent `sonnet` (`agent-tool sonnet declared:alias-pin`); $0 metered of $5.
- **Housekeeping:**
  - Keep-markers: `world-iter578` (S2 runner, now with `named-s2d6b`) and `world-iter569` (plan trials); `world-iter577` can go.
  - `chmod +x` a copied runner, never edit it while it runs, and read leg verdicts from the `.rc` files. Count `rc=` lines, not prose.
  - Run local gates with an isolated `AILANG_STATE_DIR`. Run the judge after the full fence, not beside it.
- **Bookkeeping thread:** #1002 (week of 2026-12-14).
