# Ailang World Mission — iteration log

Append-only. One entry per outer-loop iteration. Newest at the bottom.

---

> **Older entries are ARCHIVED.** This file holds the newest 20. The full record of every
> iteration is in `world-mission-log-archive.md`, and a one-line index of ALL of them —
> the thing to grep before picking work, so the loop never repeats itself — is in
> `world-mission-index.md`.

## 562 — 2026-12-18 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2c′ · S2c7a LANDED (PR #1092): `CancelOnboarding` on one transaction (the plan's literal UPDATE, draft/requested/confirmed → cancelled) + the sixth writer registered + six group-A `TestOnboardingClaim/cancel` children, 126 of 225 after a pre-routing split (E12); executor `claude-sonnet-5-5` (codex over ration); judge Agent opus r1 PASS 94, 0 blocking, its N1 controller-reproduced and bound to S2c7b; amendments E12–E13 [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a S2c′ advances: S2c7 (cancel before claim) is half done. A pending onboarding action can now be cancelled at its observed generation on one transaction, and a claimed action cannot. The cancel writer is the sixth registered onboarding writer. S2c′ stands at 743 of 1,000. Next is S2c7b (the access matrix and the direct-writer WHERE probes), which is also S2c′'s exit.

**Pick.** Row 269 S2c′ · S2c7 executor. It was 561's **Next**, P1 in Mark's holiday reorder (#1040: "row 269 Phase 2a (`S2b2`–`S2e`)"), and first in the 2026-12-15 directive order.

- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 0 OPEN (`mission_decisions.sh --check`).
- **Gate 0:**
  - Stamped first. `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 holds 1 allowlisted directive, already processed (id `IC_kwDOThhN288AAAABzJjpCg`). 0 are new.
  - Step 6a: rc 0, 0 crash notices since the watermark (single-watermark DEGRADED read, as at 543–561); 0 transcript notices in window.
  - Inbox: `mission-world` 1 unread — the fleet's `harness-resolved` reply `inbox_1797632708836_a0ecd0a6` for ticket `slow:pi-run-untracked-fingerprint:per-file-hash` (filed iteration 558; fixed by ailang PR #2829, merge `6c999c282`: untracked files are hashed in one `git hash-object --stdin-paths` batch, 20,000 files 124 s → 1.3 s). The ticket was filed `--blocking none` and has no queue row, so nothing unparks; acknowledged after this record.
  - Skill: the resolved symlink equals origin on SKILL.md and all 13 resource files (per-file `cmp`); no CWD-relative copy exists. The driver checkout is 51 commits behind its own origin; no skill file differs.
  - Not a rotation week (#1002, week of 2026-12-14).
- **Gate 1:** local dev `78b02165` was eight merges behind origin/dev `407be9a0`, so state was read from origin. Dev CI on `407be9a0`: 4 check runs, all success. Open PRs from the account: #1028 and #1027 (attended website branches), neither touching `host/` or the plan.
- **Orphan traces:** none. `exec-1` held 561's merged PR head `5f48b11b`, `record-1` its merged record `6c051b65`; neither was dirty. No branch, PR or commit named S2c7 existed (`git log origin/dev --grep S2c7` finds only the plan commits; `CancelOnboarding` absent from `host/`).
- **Re-measure before routing:** every non-`design_docs/` path at `407be9a0` equals S2c6b's merge `8b558085` (`git diff --quiet`, rc 0). The functions and lines the directive cites were read at `407be9a0`. `ConfirmOnboarding`'s replay branch (`onboarding_confirm.go:54–62`) returns the stored row without a write on a matching assertion, so the plan's `retained` row needs no production change.
- **E11(b) re-estimate (→ E12):** production ~30, registration ~2, a public `cancel` helper and draft fixture ~45, 16 children at ~10 ≈ 235, over the 225 re-split line. Split at whole table rows before routing, as E9 split S2c6: S2c7a = production, registration and the group-A children `draft requested confirmed claimed ignore retained`; S2c7b = `deadline old reader begin missing foreign key stale early due`. S2c7a estimate ~130; delivered 126.

**Routing evidence:**
- **Bases.**
  - Gate 1 base `407be9a08240b4b68e24492afb12805d1ad82b1b`@2026-12-18T22:29:35Z; Gate 3 `snap` equal. Exec slot `exec-1` on branch `sprint/world-iter562-row269-s2c7a`, base slot `base-1` at it; judge slot `judge-1` at the fenced commit `dd799c15`.
  - Gate 3b targets: PR head `180fc64cadd1373b9c9c973bac51b52dbf432f32`, then merge `66e43dff725cf556b9b3a65a107551f9b5db7e9a`.
  - Gate 4 base=66e43dff725cf556b9b3a65a107551f9b5db7e9a@2026-12-18T23:26:52Z.
- **Resolver (driver env):**
  - executor: `resolve-role-spawn.sh executor` → `recipe claude:claude-sonnet-5-5 declared:provider-pin` (`MISSION_ROUTING_NOTE`: codex probe rc 75 for planner and executor, quota observation stale);
  - evaluator: `reroute opus generator-equals-judge`. `MISSION_OVER_RATION` = `codex openrouter`, so no pi/openrouter lane was offered; the reroute target `opus` is an Agent-tool lane and was used as printed.
  - No designer or planner was due (the S2c7 rows are in the 553 plan; the re-estimate and split are controller steps).
- **Executor:** `claude-sub -p --model claude-sonnet-5-5` through `mission_scoped_run.sh claude-role`, `--permission-mode bypassPermissions`, stdin closed, directive asserted ≥200 B (`exec-scratch/directive-run1.md`, 19,819 B), cap 1,800 s. Probe rc 0 (`ok`). Run: rc 0, not capped, 333 s, `STATUS: DONE`, no git writes; snapshot `cmp`-identical to the tree on all three files; exactly the three planned files changed. The JSON's top-level turn is a late task-notification turn; `modelUsage` covers the whole session.
- **Evaluator:** Agent tool, `general-purpose`, model `opus`, foreground, in slot `judge-1` at `dd799c15`, brief `judge-scratch/directive-r1.md` (the plan's S2c7 paragraph, SQL and table, E2(a), E4(a), E5(d), E8(b), E11(a), the E12 split; no controller candidate findings). 382 s, 34 tool uses, 122,668 tokens, report `judge-1/.judge/REPORT-r1.md`.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `claude:claude-sonnet-5-5` 1,145,794 (34 in + 82,079 cache-create + 1,048,274 cache-read + 15,407 out, from the JSON `modelUsage`; list-price $0.59, subscription so $0 metered) · evaluator Agent `opus` 122,668 (subscription).
- **Metered:** $0 of the $5 budget.
- **Operator's standing request met.** It asks for the Agent tool for each role exactly as the routing table specifies. The resolver answered `recipe claude:claude-sonnet-5-5` for the executor, which the routing table runs through its lane recipe (the Agent tool is not a valid path for a `provider:model` lane), and `reroute opus` for the evaluator, an Agent-tool lane: the judge was spawned with the Agent tool on `opus`. Generator (sonnet) ≠ judge (opus). No role failed to spawn; no fallback was used.

**What landed (PR #1092; commits `dd799c15` S2c7a, `180fc64c` plan note; merge `66e43dff725cf556b9b3a65a107551f9b5db7e9a`):**
- **`host/store/onboarding_cancel.go` (+30, new):** the private `cancelOnboardingCAS` holds the plan's SQL block verbatim (`UPDATE onboarding_actions SET state = 'cancelled', terminal_at = ?, generation = generation + 1 WHERE id = ? AND state IN ('draft','requested','confirmed') AND generation = ? AND created_at <= ? AND expires_at > ?`, binds `now, id, generation, now, now`, `operatorChangedOne`); `CancelOnboarding(ctx, id, generation, now)` = `beginOnboardingWrite`, `defer Rollback`, `onboardingWriteRow` (keyed, store identity), the writer, commit. No Go state or time check; no production caller.
- **`host/store/onboarding_transition_drift_test.go` (+2):** the sixth writer (`onboarding_cancel.go`, destination `cancelled`, sources `confirmed, draft, requested`, line 9).
- **`host/store/onboarding_claim_test.go` (+94):** helpers `cancel` (public path; durable before/after on every refusal; names any SQLite code) and `action` (whole stored row). Children: `draft`, `requested`, `confirmed` (one loop; each cancelled at 1599, the reopened row equal to the pre-cancel row with only state, `terminal_at` 1599 and generation +1 patched, then a claim refused with durable state unchanged); `claimed` (cancel at generation 3 → conflict, row identical after reopen; twin confirmed row cancels); `ignore` (`BEFORE UPDATE OF state` IGNORE → conflict; dropped → success); `retained` (after cancel and reopen, an identical-proof `ConfirmOnboarding` retry returns `cancelled`, last use 1010, count 2).
- **Plan:** "S2c7a result, judge r1 and amendments E12–E13" and JSON `.controller_amendments[]` E12, E13.
- **Size:** 126 against 225 (estimate ~130; plan 153 for all of S2c7). S2c′ stands at **743 of 1,000**.
- **Executor evidence (claims, then checked):** every plan-named S2c7a edit killed on its named child (the `'claimed'` relaxation observed as SQLite **275**, the owner CHECK, at `:594`); `sites` state edit and SQL drift killed by `/sites`; fence lines all `true` (178 names, the machine plan's 188 minus the ten S2c7b names); `-count=10`, `-race -count=2`, whole `./host/store` and `-race -run ^TestOnboarding` green.

**Controller checks:** the executor's snapshot `cmp`-identical to the tree for all three files (sha256 `ffbd3137…`, `d660e565…`, `871619e6…`); `gofmt -l` clean; the diff read in full; closing-keyword scan 0 (control 1) on both commit messages and the PR body; secret scan clean (`verdict=clean`, `hits=0`, `control=ok`) on the branch patch, both messages and the PR body.
- **Judge N1 reproduced** (copy of `dd799c15`, `onboarding_confirm.go:29` `WHERE id = ?` → `WHERE id <> ?`): `draft` rc 0 (survives — its store holds two rows, so the lookup returns the sibling while the keyed UPDATE still cancels the draft); `requested` rc 1 at `onboarding_claim_test.go:575` "operator action missing" (its own assertion); restore sha-identical. → E13(a).

**Runner:**
- `world-iter562/run-scratch/outside-s2.sh` is 561's runner re-pinned to `407be9a0`, with `probe/` copied; new legs `named-s2c7a` (the `named-s2c6b` set + `TestOnboardingClaim/cancel` and its six group-A children) and `named-s2c7` (all 17 cancel names, for S2c7b); TOUCHED += `onboarding_cancel.go`; `no-onboarding-caller` bounds `CancelOnboarding` (≤1 declaration, in `onboarding_cancel.go`, 0 references, injected scan-only live control); `build-pair` renames and injects `CancelOnboarding` (six APIs).
- **Base negative control** (`base-1` at `407be9a0`): `named-s2c7a-store` rc 3 with exactly the 7 new names missing and `named-s2c7-store` rc 3 with exactly 17 (464 passes each); `named-s2c6b` and `no-onboarding-caller` green; `build-pair` rc 3 on `CancelOnboarding declaring files=0`. Sketch 186/186.
- **Commit fence** at `dd799c15` (`legs1`): Gc plus `verify_ail` (32 s), `broker-guard` (41), `boundary`, `build`, `ripple` and `authority`, every leg rc 0; `named-s2c7a-store` 471 passes, `race` 436; `build-pair` "all six injected uses refused by name". S2c7a is not a sub-sprint exit, so no U legs were due (the plan's S2c7 commit fence is Gc).

**Judge r1 (Agent `opus`): PASS 94, 0 blocking, 5 non-blocking** (fidelity 24, gates 20, mutation 24, size 15, safety 11).
- It ran `TestProductionGoSurface` before creating `.judge/` and kept `GOTMPDIR` outside the tree (E8(b)); every gate green (`TestOnboardingClaim` 49 PASS; `/sites` six writers; context roots Background 70, WithoutCancel 7, 505 production files).
- It re-ran every plan-named S2c7a edit from the plan text on its named child (275 observed), the `sites` edits (state, and key drift in file, destination, sources and SQL) and 7 production mutants of its own (all killed); survivors are S2c7b-owned (`stale`, `early`, `due`, `missing`/`foreign`, the access matrix) or E4(a)'s registered line.
- **N1:** the keyed-lookup edit is killed only by `requested`; `draft` survives and the other failures are `k.confirm` setup. Reproduced by the controller (above). → **E13(a)**.
- **N2:** two mislabelled mutants in the executor's report ("key drift" was SQL-text drift). The judge ran the real key drift; killed.
- **N3:** the post-cancel claim is refused by the claim's state check and, independently, its SQL; only `draft` kills a disabled state check. S2c6 `claim/cancelled` owns that guard. **N4:** the registered line is documentation (E4(a)). **N5:** the `cancel` helper names but does not pin 275, as S2c6's `direct`.

**Gate 3b:** PR #1092 attempt 1 (run 50405031354, head `180fc64c`): 3/4 — `go host build + test gate` red only on row 259's flake (`host/broker` `TestSeedRestartIgnoresASurvivingOldCopy/survivor`, `exec_seed_test.go:656`, "the old staging dir survived the restart: <nil>"; 0 `host/broker` lines in the diff; locally `-count=5` rc 0 on the candidate `180fc64c` and on base `407be9a0`). `gh run rerun --failed` → attempt 2 4/4 green. MERGEABLE/CLEAN; closing-keyword scan 0 (control 1) on the commit messages and the PR body; secret scan clean on the branch patch, messages and body (`verdict=clean`, `control=ok`). Merged with `--match-head-commit 180fc64c…` → merge `66e43dff725cf556b9b3a65a107551f9b5db7e9a`, whose tree equals the PR head tree. Dev CI on the merge (run 50410272710) 4/4 green at attempt 1. Row 259 gains this instance.

**Ruled out:**
- That S2c7 could route whole. The re-estimate (~235) was over the 225 re-split line; the split delivered 126.
- That `retained` needed a production change. `ConfirmOnboarding`'s replay branch already returns the stored row unwritten on a matching assertion, and `onboardingExpired` does not project a cancelled row.
- That the keyed-lookup mutant is witnessed by every success child (executor claim). Only `requested` kills it on its own assertion; S2c7b `missing`/`foreign` own it.

**Retro:**
- **A harness that credits "the child failed" still credits setup inside the child.** E11(a) asked every harness to reject a diagnostic at a fixture constructor; the executor's report again credited three `k.confirm` lines. The directive said it, the report did not enforce it, and the judge caught it. E13(a) repeats it for S2c7b; a mechanical check (reject any diagnostic line that is a helper call the child shares with a passing control) would make it enforceable rather than advisory.
- **A two-row fixture can hide a keyed-lookup mutant.** `draft` admits a second action into a store that already holds one, so `id <> ?` returns the sibling and the keyed UPDATE still succeeds. Single-row fixtures are what make lookup mutants observable.
- **Pre-routing splits keep paying.** S2c6 (E9) and S2c7 (E12) were both re-estimated over 225 and split before routing; both halves landed under the line on the first run, with no mid-run stop.

**Next:** row 269 **S2c′ · S2c7b** executor (the access matrix `deadline old reader begin missing foreign` on `CancelOnboarding` and the direct-writer probes `key stale early due`; re-estimate at E5(c) first, against 257 of S2c′; reuse the `cancel` and `action` helpers and the S2c6b `direct` idiom; E13(a): `missing`/`foreign` are the keyed lookup's witnesses and kills count only on the child's own assertion; S2c7b is S2c′'s exit, Gc + U (E13(c))). Runner: `world-iter562/run-scratch/outside-s2.sh` (re-pin `BASE_SHA` to the record merge; copy `run-scratch/probe/`; `named-s2c7` is ready; keep `OLDER_SHA` at `ffb2a018`); judge directives keep `GOTMPDIR` outside the worktree (E8(b)).

## 563 — 2026-12-19 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2c′ · S2c7b LANDED (PR #1094): the ten remaining `TestOnboardingClaim/cancel` children (the access matrix on `CancelOnboarding`'s public path and the direct-writer WHERE probes on `cancelOnboardingCAS`) + a `directCancel` helper, +128 test-only, S2c7 COMPLETE, **S2c′ EXITS at 871 of 1,000** with Gc + U; executor `claude-sonnet-5-5` (codex over ration); judge `pi:openrouter/minimax/minimax-m3` r1 PASS 100, 0 blocking; amendment E14 [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a closes sub-sprint S2c′: cancel before claim is complete, and every cancel refusal (no deadline, older store, read-only handle, cancelled context, absent ID, foreign store, wrong key, stale generation, too early, due) is witnessed on its own child. S2c8 (the read-only authority judges) and S2c9 (O04 contention) open sub-sprint S2c″.

**Pick.** Row 269 S2c′ · S2c7b executor. It was 562's **Next**, P1 in Mark's holiday reorder (#1040: "row 269 Phase 2a (`S2b2`–`S2e`)"), and first in the 2026-12-15 directive order.

- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 0 OPEN (`mission_decisions.sh --check`: valid, 134 rows).
- **Gate 0:**
  - Stamped first. `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 holds 1 allowlisted directive, already processed (id `IC_kwDOThhN288AAAABzJjpCg`). 0 are new.
  - Step 6a: rc 0, 0 crash notices since the watermark (single-watermark DEGRADED read, as at 543–562); 0 transcript notices in window.
  - Inbox: `mission-world` 0 unread.
  - Skill: the resolved symlink equals origin on SKILL.md and all 13 resource files (per-file `cmp`); no CWD-relative copy exists. The driver checkout is 56 commits behind its own origin; no skill file differs.
  - Not a rotation week (#1002, week of 2026-12-14).
- **Gate 1:** local dev `78b02165` was ten merges behind origin/dev `01a6d7f4`, so state was read from origin. Dev CI on `01a6d7f4` (562's record merge): 4 check runs, all success, attempt 1 (run 50419158978). Open PRs from the account: #1028 and #1027 (attended website branches), neither touching `host/` or the plan.
- **Orphan traces:** none. `exec-1` held 562's merged PR head `180fc64c`, `record-1` its merged record `8978bdd9`; neither was dirty. No branch, PR or commit named S2c7b existed besides the 562 plan and record commits.
- **Re-measure before routing:** every non-`design_docs/` path at `01a6d7f4` equals S2c7a's fenced commit `dd799c15` (`git diff --quiet`, rc 0; control against `407be9a0` rc 1). The functions and lines the directive cites were read at `01a6d7f4`.
- **E13(b) re-estimate:** a direct-cancel helper ~25, the access matrix 6 × ~10, the direct-writer children 4 × ~8 ≈ **120**, under 225 and against S2c′'s remaining 257, so S2c7b routed whole with a pre-declared split order (the helper and `key stale early due`; `deadline old reader begin`; `missing foreign`). Delivered 128.

**Routing evidence:**
- **Bases.**
  - Gate 1 base `01a6d7f4b258fc7b63c9c1f6712169d50da7a229`@2026-12-19T00:57:39Z. Exec slot `exec-1` on branch `sprint/world-iter563-row269-s2c7b`, base slot `base-1` at it; judge slot `judge-1` at the fenced commit `0484d655`.
  - Gate 3b targets: PR head `37ab57ab18e474059e55c32cc76492bbe3f0e901`, then merge `e2aa0437876124b0dbad75db0c1fe5fc8ff860cc`.
  - Gate 4 base=e2aa0437876124b0dbad75db0c1fe5fc8ff860cc@2026-12-19T01:53:00Z.
- **Resolver (driver env):**
  - executor: `resolve-role-spawn.sh executor` → `recipe claude:claude-sonnet-5-5 declared:provider-pin` (`MISSION_ROUTING_NOTE`: codex probe rc 75 for planner and executor, quota observation stale);
  - evaluator: `reroute pi:openrouter/minimax/minimax-m3 generator-equals-judge`. `MISSION_OVER_RATION` = `codex` only, so the 557–558 minimax pi lane was back in ration and was used as printed.
  - No designer or planner was due (the S2c7 rows are in the 553 plan; the re-estimate is a controller step).
- **Executor:** `claude-sub -p --model claude-sonnet-5-5` through `mission_scoped_run.sh claude-role`, `--permission-mode bypassPermissions`, stdin closed, directive asserted ≥200 B (`exec-scratch/directive-run1.md`, 18,390 B), cap 1,800 s. Probe rc 0 (`ok`). Run: rc 0, not capped, 485 s, 20 turns, `STATUS: DONE`, no git writes; snapshot `cmp`-identical to the tree; exactly the one planned file changed.
- **Evaluator:** `scripts/mission_pi_run.sh --model openrouter/minimax/minimax-m3`, slot `judge-1` at `0484d655`, `--max-seconds 3000 --tool-stall-seconds 900`.
  - Probe: a raw `pi --mode json --no-session --no-tools --no-extensions` returned rc 0 with `ok` and `final_error=false`. (The same probe through `mission_scoped_run.sh pi-role` is refused rc 64, "unsupported role lane"; that wrapper launches only `mission_pi_run.sh`.)
  - The PI handshake preamble was delivered verbatim (extracted from the skill text, 8 lines); `session_protocol_ack` returned `acked=true`.
  - Verdict `ok`, 399 s, 126 tool executions, 0 commits, 1 changed path (`.judge/`), 0 provider errors. Tokens: 266,521 in + 7,718,528 cache-read + 57,281 out over 127 assistant turns. **$0.61 metered** (NDJSON `usage.cost`, assistant `message_end` events only). The post-run fingerprint no longer stalls (ailang #2829).
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `claude:claude-sonnet-5-5` 1,112,490 (36 in + 60,414 cache-create + 1,033,311 cache-read + 18,729 out, from the JSON `modelUsage`; list-price $0.53, subscription so $0 metered) · evaluator `pi:openrouter/minimax/minimax-m3` 8,042,330.
- **Metered:** $0.61 of the $5 budget.
- **Operator's standing request met.** It asks for the Agent tool for each role exactly as the routing table specifies. The resolver answered `recipe <provider:model>` for the executor and `reroute <provider:model>` for the evaluator, and the routing table says the Agent tool is not a valid path for a `provider:model` lane, so each role ran through its own lane recipe (as at 533 and 556–558). The independent evaluator ran: generator `claude-sonnet-5-5` (Anthropic), judge `minimax-m3` (MiniMax), a different model and vendor in its own worktree. No role failed to spawn; no fallback was used.

**What landed (PR #1094; commits `0484d655` S2c7b, `37ab57ab` plan note; merge `e2aa0437876124b0dbad75db0c1fe5fc8ff860cc`):**
- **`host/store/onboarding_claim_test.go` (+128/−0):** `directCancel` drives `cancelOnboardingCAS` on a rolled-back writer tx (a hit changes one row; a miss changes none, leaves the row identical and is the typed conflict, never a SQLite code). Children, inside `t.Run("cancel", …)` after `retained`:
  - `deadline`, `old`, `reader`, `begin` (confirmed fixture, generation 2): `ErrNoDeadline`; the older-store error for 13, need 14; `ErrOperatorInput` on a read-only handle; `context.Canceled` — each refusal with durable state unchanged, then the same fixture cancels.
  - `missing`, `foreign` (single-action **requested** fixtures at the fixture's own generation): `ErrOperatorMissing` for `"absent"`, `ErrOperatorInput` for a foreign store, then the real cancel.
  - `key`, `stale`, `early`, `due`: a direct miss (absent ID; generation 1; 999; 1600), a direct hit neighbour (real ID; 2; 1000; 1599), the public refusal (`ErrOperatorMissing`, else the typed conflict, durable unchanged) and a public success.
- **Plan:** "S2c7b result, judge r1 and amendment E14" and JSON `.controller_amendments[]` E14.
- **Size:** 128 against 225 (estimate ~120). S2c7 total 254 (plan 153). **S2c′ closes at 871 of 1,000.**
- **Executor evidence (claims, then checked):** fence under G with all **188** names, 35 lines `true`; 17 `--- PASS` under `cancel`; each new child alone green; `-count=10` and `-race -count=2` green; whole `./host/store` and `-race -run ^TestOnboarding` green. Every plan-named edit killed on its named child (`deadline` :664, `old` :676, `reader` :690, `begin` :701, `missing` :707, `foreign` :713, `stale` :730, `early` :738, `due` :746; `key` reported as :722, really :720 — judge F5, controller-checked); the `onboarding_actions.go:48` H edit setup-killed at `:706` (`newConfirmCase`), labelled as such; the `WithoutCancel` begin edit survives `begin` and reds `TestProductionContextRoots` (`WithoutCancel=8`), credited to the census per E5(d).
- **Executor's own deviation:** its first draft used confirmed fixtures for `missing`/`foreign`, where the keyed-lookup mutant died in `k.confirm` setup; it switched both to requested fixtures so the kill lands on the child's own line (E13(a) working as intended). It also found the controller's directive wrong about the requested fixture's generation (1; it is 2) → E14(b).

**Controller checks:** the executor's snapshot `cmp`-identical to the tree (sha256 `e8495291…`, 750 lines); `gofmt -l` clean; `git status` exactly the one file; the diff read in full; closing-keyword scan 0 (control 1) on both commit messages and the PR body; secret scan clean (`verdict=clean`, `hits=0`, `control=ok`) on the branch patch, both messages and the PR body.
- **E13(a) reproduced** (copy of `0484d655`, `onboarding_confirm.go:29` `WHERE id = ?` → `WHERE id <> ?`; control rc 0): `missing` rc 1 at `onboarding_claim_test.go:707` ("conflicts with existing work, want … missing") and `foreign` rc 1 at `:713` ("missing, want invalid operator request") — each the child's own `k.cancel` refusal; restore sha-identical.

**Runner:**
- `world-iter563/run-scratch/outside-s2.sh` is 562's runner re-pinned to `01a6d7f4` (sha256 `8b2be2ae…`), with `probe/` copied; no leg changed — `named-s2c7` has carried all 17 cancel names since 562.
- **Base negative control** (`base-1` at `01a6d7f4`): `named-s2c7-store` rc 3 with exactly the ten S2c7b names missing (471 passes); `named-s2c7a`, `no-onboarding-caller` and `build-pair` green. Sketch 186/186.
- **Exit fence** at `0484d655` (`legs1`, E13(c): Gc + U): Gc plus `verify_ail`, `broker-guard`, `boundary`, `build`, `ripple`, `authority`, `daemon` (445 s), `cmdworldd` (455 s) and `older-reader` (pass 5, fail 1 by design, rc 0) — every leg rc 0; `named-s2c7-store` 481 passes with all 17 cancel names, `race` 446, `broker-guard` 41; `build-pair` refuses all six injected uses by name. The long U legs at `37ab57ab` (`legs2`, before the merge): `verifygate` rc 0 (307 s, load ~13); `all` (`go test ./...`, 1,056 s, load 7–13) rc 1 on two load-bound flakes in untouched packages (0 lines of either in the diff): row 289's `host/verifygate` `TestMissionConfigDefaultFlowIntegration/{valid,invalid}_ledger` (`mission_config_gate_test.go:286` "default-flow fixture timed out") and `host/surfacepage` `TestDecidePageScript` (`approve_decide_script_test.go:51`, `'loading' !== 'ready'`, the load flake 546 saw). Alone at load ≈6–11 both were rc 0 on the candidate `37ab57ab` (verifygate 12.0 s) and on base `01a6d7f4` (12.3 s); PR CI ran both packages green. Recorded on row 289.

**Judge r1 (`pi:openrouter/minimax/minimax-m3`): PASS 100, 0 blocking, 6 non-blocking** (fidelity 25, gates 20, mutation 25, size 15, safety 15).
- It ran `TestProductionGoSurface` before creating `.judge/` and kept `GOTMPDIR` outside the tree (E8(b)); every gate green (17 cancel `--- PASS`, each child alone, `-count=10`, `-race -count=2`).
- It re-ran every plan-named S2c7b edit from the plan text on its named child (all killed on the child's own line; the H edit setup-killed at `:706`) and seven mutants of its own (two compile failures, counted as nothing).
- **F1:** the directive's generation-1 premise was false; the executor's `k.row.Generation` is right → **E14(b)**. **F2:** the setup-kill label is right. **F3/F4:** weakening the `cancel` helper's durable compare or `directCancel`'s row identity survives every current mutant; E2(a) requires both. **F5:** the `key` kill line is `:720`, not `:722` (controller-checked). **F6:** `TestProductionGoSurface` reds once `.judge/` copies exist; the pre-copy run was green.
- Its OWN-MUT-5 (skip the writer) survives the access-matrix children, whose positive neighbours check only the error; S2c7a's `draft`, `requested` and `confirmed` kill it on the reopened row. Not a gap.
- Its scores are generous (a 100 with six findings); the controller relied on its reproduced kills, not on the number.

**Gate 3b:** PR #1094 attempt 1 (run 50425538360, head `37ab57ab`): 4/4 green. MERGEABLE/CLEAN; closing-keyword scan 0 (control 1) on the commit messages and the PR body; secret scan clean on the branch patch, messages and body (`verdict=clean`, `control=ok`). Merged with `--match-head-commit 37ab57ab…` → merge `e2aa0437876124b0dbad75db0c1fe5fc8ff860cc`, whose tree equals the PR head tree. Dev CI on the merge (run 50428054265): attempt 1 3/4 — `go host build + test gate` red only on row 259's flake (`host/broker` `TestSeedRestartIgnoresASurvivingOldCopy/survivor`, `exec_seed_test.go:656`, "the old staging dir survived the restart: <nil>", job 155594390495; 0 `host/broker` lines in the diff; locally `-count=5` rc 0 on the candidate tree `37ab57ab` and on base `01a6d7f4`). `rerun --failed` → attempt 2 red before any test ran: the job's Z3 4.16.0 download failed (`curl: (28) SSL connection timeout`, job 155600970010 — runner network, not a test). `rerun --failed` → attempt 3 4/4 green. Row 259 gains this instance.

**Ruled out:**
- That S2c7b needed a split. The re-estimate (~120) was well under 225; it delivered 128.
- That a requested `newConfirmCase` fixture sits at generation 1 (controller directive). The freeze advances it to 2.
- That a confirmed fixture can witness the keyed lookup on the cancel path. `k.confirm` itself reads by key, so the mutant dies in setup; a requested fixture is needed (the executor's own measurement).

**Retro:**
- **A directive premise is a claim too.** The controller wrote "generation is 1 for requested" from memory of the draft fixture, not from the freeze. The executor measured it and deviated correctly, and said so. Directives should cite the line a constant comes from, or tell the executor to read it from the fixture.
- **E13(a) paid off on the first run.** The rule that a kill counts only on the child's own line made the executor notice that a confirmed fixture's setup absorbed the keyed-lookup kill, and change the fixture before reporting.
- **The minimax judge returned in 399 s with a reproduction table but generous scoring.** Its F5 (a two-line drift in the executor's table) was right and checkable; a 100 alongside six findings means the score carries less information than the findings.

**Next:** row 269 **S2c″ · S2c8** executor (read-only authority judges and domain separation: `TestOnboardingJudge` and the mint control in the new `host/authority/judge_onboarding.go`, planned 221; re-estimate at E5(c) first and re-split over 225; the S2c8 fence adds `authority` to vet and compile, and the runner needs a `named-s2c8` leg with the authority package, `judge_onboarding.go` in `no-exec-site`, and `JudgeOnboardingAction`/`RecheckOnboardingAction` in `no-onboarding-caller` and `build-pair`). S2c″ counts from 0 (E14(a)). Runner: `world-iter563/run-scratch/outside-s2.sh` (re-pin `BASE_SHA` to the record merge; copy `run-scratch/probe/`; keep `OLDER_SHA` at `ffb2a018`); judge directives keep `GOTMPDIR` outside the worktree (E8(b)).

## 564 — 2026-12-19 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2c″ · S2c8a LANDED (PR #1096): `JudgeOnboardingAction`, the read-only onboarding confirmation judge in the new `host/authority/judge_onboarding.go` (+52), and `TestOnboardingJudge` with nine of its 22 children on an onboarding rig (+192), 244 of 1,000 after a pre-routing split (E15); executor `claude-sonnet-5-5` (codex over ration); judge Agent `opus` r1 PASS 84, 0 blocking, its F1 (a controller premise) and F2 (a surviving mutant) controller-reproduced and bound to S2c8b [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a opens sub-sprint S2c″: the onboarding confirmation now has a read-only judge on the authority boundary, which the guarded routes (S2d/S2e) will call to preview a confirmation without writing. It accepts only a passkey assertion over the onboarding domain and refuses mint, allowance, operator-action and verb signatures from the same key over the same digest. S2c8b (the runner's recheck judge and 13 more children) and S2c9 (O04 contention) close S2c″.

**Pick.** Row 269 S2c″ · S2c8 executor. It was 563's **Next**, P1 in Mark's holiday reorder (#1040: "row 269 Phase 2a (`S2b2`–`S2e`)"), and first in the 2026-12-15 directive order.

- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 0 OPEN (`mission_decisions.sh --check`: valid, 134 rows).
- **Gate 0:**
  - Stamped first. `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 holds 1 allowlisted directive, already processed (id `IC_kwDOThhN288AAAABzJjpCg`). 0 are new.
  - Step 6a: rc 0, 0 crash notices since the watermark (single-watermark DEGRADED read, as at 543–563); 0 transcript notices in window.
  - Inbox: `mission-world` 0 unread.
  - Skill: the resolved symlink equals origin on SKILL.md and all 13 resource files (per-file `cmp`); no CWD-relative copy exists. The driver checkout is 56 commits behind its own origin; no skill file differs.
  - Not a rotation week (#1002, week of 2026-12-14).
- **Gate 1:** local dev `78b02165` was 30 commits behind origin/dev `e0508b85` and fast-forwarded (only untracked files in the tree). Dev CI on `e0508b85` (563's record merge): 4 check runs, in progress at Gate 1, all success when re-read before routing the PR. Open PRs from the account: #1028 and #1027 (attended website branches), neither touching `host/` or the plan.
- **Orphan traces:** none. `exec-1` held 563's merged PR head `37ab57ab`, `record-1` its merged record `d6804526`; neither was dirty. `plan-1` and `judge-1` held untracked leftovers from earlier fires (`plan-1`: the S2c plan's own copies, which `origin/dev` already carries; `judge-1`: a `.judge/` directory). No branch, PR or commit named S2c8 existed.
- **E14(c) re-estimate:** both judges ~62, an onboarding rig in package `authority` ~50 (the store fixture is not importable there), 22 children at ~10 ≈ **340**, over 225. S2c8 was split before routing (E15(a)): S2c8a = `JudgeOnboardingAction` + rig + the first three table rows (nine children), estimated ~175, with a pre-declared stop order; S2c8b = `RecheckOnboardingAction` + the other 13 children.

**Routing evidence:**
- **Bases.**
  - Gate 1 base `e0508b8505a7e8aea8c160b16ed8c01af1fe41c5`@2026-12-19T03:19:00Z. Exec slot `exec-1` on branch `sprint/world-iter564-row269-s2c8a`, base slot `base-1` at it; judge slot `judge-1` at the fenced commit `18c30f12`.
  - Gate 3b targets: PR head `55259cca86eaa2c97dfecb1be158da5a59fbe5b3`, then merge `95942bd1`.
  - Gate 4 base=`95942bd13102cef842dab15688eb91ca12f5e49a`@2026-12-19 (record slot `record-1`, branch `record/world-iter564`).
- **Resolver (driver env):**
  - executor: `resolve-role-spawn.sh executor` → `recipe claude:claude-sonnet-5-5 declared:provider-pin` (`MISSION_ROUTING_NOTE`: codex probe rc 75 for planner and executor, quota observation stale; `MISSION_OVER_RATION` = `codex openrouter`);
  - evaluator: `reroute opus generator-equals-judge`. With openrouter over ration, the first in-ration entry of `$MISSION_EVALUATOR_FALLBACK` outside the executor's model family was the bare alias `opus`, so the judge ran through the Agent tool.
  - No designer or planner was due (the S2c8 rows are in the 553 plan; the re-estimate and split are controller steps).
- **Executor:** `claude-sub -p --model claude-sonnet-5-5` through `mission_scoped_run.sh claude-role`, `--permission-mode bypassPermissions`, stdin closed, directive asserted ≥200 B (`exec-scratch/directive-run1.md`, 21,315 B), cap 1,800 s. Probe rc 0 (`ok`). Run: rc 0, not capped, 379 s, 22 turns, `STATUS: DONE`, no git writes; both new files `cmp`-identical to its `.snap/S2c8a/` copies; exactly the two planned files changed.
- **Evaluator:** `Agent(subagent_type="general-purpose", model="opus")`, prompt opening `MISSION-ROLE: evaluator`, slot `judge-1` at `18c30f12`, background with the controller polling the report artifact; 476 s, 28 tool uses, 111,335 tokens. Report `.judge/REPORT-r1.md` in the slot; only that and `orig.sha` left under `.judge/`.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `claude:claude-sonnet-5-5` 1,482,552 (42 in + 73,963 cache-create + 1,385,516 cache-read + 23,031 out, from the JSON `modelUsage`; list-price $0.66, subscription so $0 metered) · evaluator Agent `opus` 111,335 (subscription).
- **Metered:** $0.00 of the $5 budget.
- **Operator's standing request met.** It asks for the Agent tool for each role exactly as the routing table specifies. The resolver answered `recipe <provider:model>` for the executor, so it ran through the claude lane recipe (the routing table says the Agent tool is not a valid path for a `provider:model` lane), and `reroute opus` for the evaluator, which ran through the **Agent tool**. The independent evaluator ran: generator `claude-sonnet-5-5`, judge `opus`, different models in separate worktrees. No role failed to spawn; no fallback was used.

**What landed (PR #1096; commits `18c30f12` S2c8a, `55259cca` plan note; merge `95942bd1`):**
- **`host/authority/judge_onboarding.go` (+52, new):** `JudgeOnboardingAction(ctx, ro, row, raw, now) (*approval.SignedOnboardingAction, error)`. In order: digest and challenge must be 32 bytes before any conversion (`JudgeStepRequest`); strict decode of the stored envelope (`JudgeStepRequest`, wrapping `ErrOnboardingDecode`); passkey assertion only (`JudgeStepParse`); the approver from `passkeyApprover` on `ro`; `approval.ConfirmOnboardingAction` with admission from the row (`Consumed: row.State != "requested"`, the stored digest, the SHA-256 of the stored bytes, `Format: FormatWebAuthn`) at `JudgeStepLaw`. No approver parameter, no write, no proof with an error.
- **`host/authority/judge_onboarding_test.go` (+192, new):** `obOpen` requests and freezes a canonical profile-propose or preset-create action with a multi-line review on a `jgRig` store (generation from the draft row, E14(b)), optionally cancels it, and reads it on a read-only handle; `obSign`, `obJudge` (the passkey's counter and last use read back unchanged around every call), `obRefused`, `obSibling`. Children of `TestOnboardingJudge`:
  - `profile-propose`, `preset-create`: the proof binds the action, challenge and expiry; `webauthn:mark-mac`; counter 2.
  - `mint` (`MessageHash`), `allowance` (SHA-256 of `AllowanceMessage`), `start` (`OperatorActionMessageHash`), `finish` (`VerbMessageHash`): the same key over the same digest, challenge and expiry, each refused with `ErrChallenge` at the law.
  - `shape`: one trailing space in the envelope, `ErrOnboardingDecode` at the request step.
  - `length`: 31 and 33 bytes for each of digest and challenge, refused at the request step.
  - `consumed`: a cancelled row, `RefuseConsumed` at the law.
- **Plan:** "S2c8a result, judge r1 and amendment E15" and JSON `.controller_amendments[]` E15.
- **Size:** 244 against the plan's 225 planning line and 250 hard cap (estimate ~175). Accepted (E15): the directive's stricter stop rule would have moved `mint allowance start finish` (~23 lines) to S2c8b; nothing was trimmed, every child is witnessed, and the judge reached the same adjudication independently. **S2c″ stands at 244 of 1,000.**
- **Executor evidence (claims, then checked):** fence under G with **197** names (210 minus the 13 S2c8b names), every line `true`; 10 `--- PASS` (nine children + parent); each child alone green; `-count=10` and `-race -count=2` green; whole `./host/authority` green; `TestProductionGoSurface` and `TestProductionContextRoots` green. Every plan-named edit killed on its named child's own line (`profile-propose`/`preset-create` :138, `mint` :147, `allowance` :149, `start` :154, `finish` :155, `shape` :161, `length` :176 on each 33-byte arm, `consumed` :182); its own `Now: row.CreatedAt` survives (the S2c8b `expiry` row's mutant → E15(c)).
- **Executor's own deviations:** (1) 244 > 225 (above); (2) one `||` line holds both length spans, each still mutable on its own; (3) the rig resolves the store path with `filepath.EvalSymlinks`, because a request's `Store` must equal the store's resolved path and macOS temp dirs sit under `/var → /private/var`.

**Controller checks:** both files `cmp`-identical to the executor's snapshots (sha256 `300380f3…` 52 lines, `019fdb86…` 192 lines); `gofmt -l` clean; `git status` exactly the two new files; both files read in full against plan item 6 and the S2c8 rows; closing-keyword scan 0 (control 1) on both commit messages and the PR body; secret scan clean (`verdict=clean`, `hits=0`, `control=ok`) on the branch patch, the messages and the PR body.
- **F1 reproduced** (judge): every `AllowanceMessage(` caller is SSH-only (`allowance.go:251`) or a test; the passkey grant judges through `authority.JudgeAssertion` with a synthetic `MintRequestRow` (`surface_allowances.go:517-526`) — the directive's `world-allowance/v1` reading was false.
- **F2 reproduced** (judge): on a copy of `18c30f12`, `StoredDigest: [32]byte(row.Digest.V)` → `StoredDigest: sha256.Sum256(row.Envelope.V)`: control rc 0, mutant rc 0 (survives every child).

**Runner:**
- `world-iter564/run-scratch/outside-s2.sh`: 563's runner re-pinned to `e0508b85`, with `probe/` copied, plus the S2c8 runner edits (plan "Controller runner edits"): `named-s2c8a` (nine judge children + `TestJudgeAssertionIsTheCLIJudge` in `./host/authority`) and `named-s2c8` (all 22, for S2c8b); `race` also runs `^TestOnboardingJudge$` in `./host/authority`; `no-exec-site` covers `judge_onboarding.go`; `no-onboarding-caller` holds each authority judge to one declaration there and no other reference, allows one `approval.ConfirmOnboardingAction` in each of `onboarding_proof.go` and `judge_onboarding.go` and one `approval.CheckOnboardingAction` in the judge file only, with duplicate and moved live controls; `build-pair` renames the declared judges and refuses an original-name use in a disposable daemon file importing `authority`.
- **Base negative control** (`base-1` at `e0508b85`): `named-s2c8a-authority` rc 3 with exactly `TestOnboardingJudge` and its nine children missing; the store part 481 passes, approval, preview and sketch (186/186) green; `no-onboarding-caller`, `build-pair`, `no-exec-site` green with no judge declared.
- **Live controls** (scratch copies of `18c30f12`, plan V35): unmodified copy green on `no-exec-site`, `no-mint-judge`, `no-onboarding-caller`; `exec.Command("probe")` in the judge file → `no-exec-site` rc 1 (exec sites=1); `JudgeAssertion` in it → `no-mint-judge` rc 1 (references=1); a second `ConfirmOnboardingAction` call in it, a `JudgeOnboardingAction` use in the daemon, and a `CheckOnboardingAction` call in the daemon → `no-onboarding-caller` rc 3 each, on the injected line.
- **Commit fence** at `18c30f12` (the S2c8 row: Gc + `authority`): all 25 legs rc 0 (load 11–17). `named-s2c8a-store` 481 passes with every earlier family, `named-s2c8a-authority` 25 with all nine judge children, `race` 456 (446 + `TestOnboardingJudge`), `build-pair` refuses the injected judge use by name.

**Judge r1 (Agent `opus`): PASS 84, 0 blocking, 7 non-blocking** (fidelity 20, gates 20, mutation 21, size 9, safety 14).
- It ran `TestProductionGoSurface` before creating `.judge/` and kept `GOTMPDIR` outside the tree (E8(b)); every gate green (10 `--- PASS`, `-count=10`, `-race -count=2`, whole `./host/authority`, the three store censuses, both vets).
- It re-ran all 12 plan-named child kills from the plan text (each on the child's own line; none setup-killed, a compile error or a panic) and 15 mutants of its own.
- **F1:** `allowance` signs `world-allowance/v1`, a domain no passkey signs; the plan's grant fixture is mint-shaped (`world-approval/v1`) → **E15(d)**. **F2:** the `StoredDigest` source is unwitnessed and no S2c8b row covers it → **E15(e)**. **F3:** `consumed` covers only a cancelled row → **E15(f)**. **F4:** the 31-byte arms can fail only by a panic (inherent). **F5:** the size deviation, which it would accept; the S2c8 `file_budgets` are already exceeded → **E15(g)**. **F6:** the counter read-back and the verdict check never decide a result (a read-only handle cannot write). **F7:** it agrees with both executor deviations.

**Gate 3b:** PR #1096 CI 4/4 green at attempt 1 (run 50439274593) on head `55259cca`; MERGEABLE/CLEAN; merged with `--match-head-commit` as `95942bd1`. Dev CI on the merge `95942bd1`: 4/4 green at attempt 1 (run 50441373654). LANDED.

**Ruled out:**
- That S2c8 could route whole. The re-estimate (~340) was over 225; it was split.
- That the plan's `allowance` sibling is the `world-allowance/v1` domain (controller directive). The passkey grant is mint-shaped (`world-approval/v1`) (judge F1, controller-reproduced).
- That the counter read-back around a read-only judge is a kill-capable witness. Nothing can write through the handle (judge F6); it satisfies the plan's sentence and nothing more.

**Retro:**
- **A directive's reading of the plan is a premise too, and this time it was the controller's.** 563's retro said directives should cite the line a constant comes from. This iteration the controller labelled its sibling-domain mapping "a reading, not a measurement" and asked both the executor and the judge to check it. The executor accepted it; the judge measured it against the design doc and the grant call site and refuted it. Labelling the premise was what turned a silent wrong witness into a finding.
- **The stop rule in the directive was stricter than the plan's, and the executor followed the plan.** 244 sits between the plan's 225 planning line and its 250 hard cap. A directive that wants a hard stop at 225 has to say why it is stricter than the plan, or use the plan's rule.
- **The opus judge found two real gaps the plan's table does not cover** (F2 and F3), both one-line production spans with no witness. A table-derived mutant list misses what the diff ships (verification rule 3n); the judge's own mutants found them.

**Carried from 563 (addendum, recorded after the record merge):** record PR #1095 (head `d6804526`) run 50432659609 attempt 1 was red only on the `go race gate`: `TestMarketingCaptureFakeChromeSixShots/single-pass` at `capture_test.go:389`, rc=-1 at 120 s, in a docs-only diff; attempt 2 green. Appended to row 247 (folded into row 258, rule (d)). Dev CI on 563's record merge `e0508b85`: 4/4 green at attempt 1 (run 50436531501). The 564 record missed this carried item and an addendum PR added it, the same miss as at 549. Mid-run re-check before the addendum: `mission_directives.sh --issue 1002` 1 directive (the processed one), `mission-world` inbox 0 unread.

**Next:** row 269 **S2c″ · S2c8b** executor (`RecheckOnboardingAction` in `host/authority/judge_onboarding.go` and the 13 children `parse unknown closed key counter revoked expiry recheck signer moved forged late lost`, plus E15(c)–(f): the `expiry` child kills `Now: row.CreatedAt`, a mint-shaped `allowance` over a distinct grant digest, a row-digest arm, a confirmed `consumed` arm; re-estimate at E5(c) first against S2c″'s remaining 756 and re-split over 225). Runner: `world-iter564/run-scratch/outside-s2.sh` (re-pin `BASE_SHA` to the record merge; copy `run-scratch/probe/`; keep `OLDER_SHA` at `ffb2a018`; the `named-s2c8` leg already carries all 22 names); judge directives keep `GOTMPDIR` outside the worktree (E8(b)).

## 565 — 2026-12-19 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2c″ · S2c8b1 LANDED (PR #1099): seven `TestOnboardingJudge` children on the unchanged `JudgeOnboardingAction` (`parse unknown closed key counter revoked expiry`) plus the S2c8a judge's follow-ups E15(c)–(f), +89 −12 test-only, 345 of 1,000 after a pre-routing split (E16); executor `claude-sonnet-5-5` (codex over ration); judge Agent `opus` r1 PASS 97, 0 blocking, its F1 (an unchecked cause on `key`) controller-reproduced and bound to S2c8b2 [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. The onboarding confirmation judge now has witnesses for every refusal its lookup, law and admission can return: a non-passkey artifact, an unknown credential, a closed handle, an unparsable stored key, an equal sign counter, a revoked approver, the row's expiry, a mismatched row digest and a confirmed row. The `allowance` sibling now signs the domain the passkey grant really signs. S2c8b2 (`RecheckOnboardingAction`, the runner's recheck judge, and six children) and S2c9 (O04 contention) close S2c″.

**Pick.** Row 269 S2c″ · S2c8b executor. It was 564's **Next**, P1 in Mark's holiday reorder (#1040: "row 269 Phase 2a (`S2b2`–`S2e`)"), and first in the 2026-12-15 directive order.

- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 0 OPEN (`mission_decisions.sh --check`: valid, 134 rows).
- **Gate 0:**
  - Stamped first. `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 holds 1 allowlisted directive, already processed (id `IC_kwDOThhN288AAAABzJjpCg`). 0 are new.
  - Step 6a: rc 0, 0 crash notices since the watermark (single-watermark DEGRADED read, as at 543–564); 0 transcript notices in window.
  - Inbox: `mission-world` 0 unread addressed to this loop (the unread list holds only this loop's own `[fyi]` reports and a sibling's Go-cache notice).
  - Skill: the resolved symlink equals origin on SKILL.md and all 13 resource files (per-file `cmp`); no CWD-relative copy exists. The driver checkout is 56 commits behind its own origin; no skill file differs.
  - Not a rotation week (#1002, week of 2026-12-14).
- **Gate 1:** local dev = origin/dev = `15b0ceca` (564's addendum merge; only untracked files in the tree). Dev CI: `b597f2c3` (564's record merge) was **red** on the `go race gate` only — `TestDaemonBindsExecLongAndShutsItDown/shutdown`, `workspace_exec_long_test.go:68` "daemon teardown = {PGID:58419 Status:abandoned}, <nil>, active=0" (run 50445336743 attempt 1, job 155650976409), a docs-only diff. That is row 299's signature; `rerun --failed` → attempt 2 green, so it did not outrank the queue and is appended to row 299. `15b0ceca`: 4/4 green at attempt 1 (run 50446907034). Open PRs from the account: #1028 and #1027 (attended website branches), neither touching `host/` or the plan.
- **Orphan traces:** none. `exec-1` held 564's merged PR head `55259cca`; `judge-1` held an untracked `.judge/` (salvaged by this fire's acquire); `plan-1` held the S2c plan's own copies, which `origin/dev` already carries. No branch, PR or commit named S2c8b existed.
- **E15(b) re-estimate:** the recheck function ~27 and a helper ~15, 13 children at ~12 (the S2c8a rate with its rig reused), E15(d)–(f) ~27, rig variants ~12 ≈ **237**, over 225. S2c8b was split before routing (E16(a)): S2c8b1 = the seven children judged through the existing `JudgeOnboardingAction` (`parse unknown closed key`, `counter revoked expiry`) plus E15(c)–(f), test-only, estimated ~125, with a pre-declared stop order; S2c8b2 = `RecheckOnboardingAction` and the rows `recheck signer`, `moved forged late lost`.

**Routing evidence:**
- **Bases.**
  - Gate 1 base `15b0ceca84671eb116e3f8fc350caad51cac7b0d`@2026-12-19T05:20:20Z, unchanged at the slot acquire (`snap` = `last gate1`). Exec slot `exec-1` on branch `sprint/world-iter565-row269-s2c8b1`, base slot `base-1` at it; judge slot `judge-1` at the fenced commit `7317ce09`.
  - Gate 3b targets: PR head `cd1fa7155b6df907930542a63c9f3ad36968883b`, then merge `6a4430d0`.
  - Gate 4 base=`6a4430d0d66ea34a990072e2106111ef9504b8c1` (record slot `record-1`, branch `record/world-iter565`).
- **Resolver (driver env):**
  - executor: `resolve-role-spawn.sh executor` → `recipe claude:claude-sonnet-5-5 declared:provider-pin` (`MISSION_ROUTING_NOTE`: codex probe rc 75 for planner and executor, quota observation stale; `MISSION_OVER_RATION` = `codex openrouter`);
  - evaluator: `reroute opus generator-equals-judge`. With openrouter over ration, the first in-ration entry of `$MISSION_EVALUATOR_FALLBACK` outside the executor's model family was the bare alias `opus`, so the judge ran through the Agent tool.
  - No designer or planner was due (the S2c8 rows are in the 553 plan; the re-estimate and split are controller steps).
- **Executor:** `claude-sub -p --model claude-sonnet-5-5` through `mission_scoped_run.sh claude-role`, `--permission-mode bypassPermissions`, stdin closed, directive asserted ≥200 B (`exec-scratch/directive-run1.md`), cap 1,800 s. Probe rc 0 (`ok`). Run: rc 0, not capped, 303 s, 16 turns, `STATUS: DONE`, no git writes; the test file `cmp`-identical to its `.snap/S2c8b1/` copy; exactly the one planned file changed.
- **Evaluator:** `Agent(subagent_type="general-purpose", model="opus")`, prompt opening `MISSION-ROLE: evaluator`, slot `judge-1` at `7317ce09`, foreground; 458 s, 28 tool uses, 118,284 tokens. Report `world-iter565/judge-scratch/REPORT-r1.md`; all mutation in `judge-scratch/copy`, the slot left clean.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `claude:claude-sonnet-5-5` 1,136,550 (32 in + 79,836 cache-create + 1,034,158 cache-read + 22,524 out, from the JSON `modelUsage`; list-price $0.65, subscription so $0 metered) · evaluator Agent `opus` 118,284 (subscription).
- **Metered:** $0.00 of the $5 budget.
- **Operator's standing request met.** It asks for the Agent tool for each role exactly as the routing table specifies. The resolver answered `recipe <provider:model>` for the executor, so it ran through the claude lane recipe (the routing table says the Agent tool is not a valid path for a `provider:model` lane), and `reroute opus` for the evaluator, which ran through the **Agent tool**. The independent evaluator ran: generator `claude-sonnet-5-5`, judge `opus`, different models in separate worktrees. No role failed to spawn; no fallback was used.

**What landed (PR #1099; commits `7317ce09` S2c8b1, `cd1fa715` plan note; merge `6a4430d0`):**
- **`host/authority/judge_onboarding_test.go` (+89 −12):**
  - Rig: `obOpen` takes `pre` hooks run on the writer with the frozen row before the read-only handle opens (`obSQL` wraps `jgExec`); `obAssert` signs with a chosen passkey and count; `obJudgeAt` judges at a chosen time with the expected stored count. `obSign` and `obJudge` delegate to them.
  - `parse`: an SSHSIG by `jgSigner`, `y\n` and an empty artifact, each `JudgeStepParse` with `approval.ErrPasskeyResponse`. `unknown`: a stranger passkey, `JudgeStepUnknownKey`, `ErrNotEnrolled`, its raw ID. `closed`: the read-only handle closed, `JudgeStepStore` (no counter read-back; it needs that handle). `key`: `public_key = X'00'`, `JudgeStepStoredKey` naming `mark-mac`. `counter`: count 1 against the stored 1, `ErrSignCountRegression`. `revoked`: `revoked_at = 950`, `ErrApproverRevoked`. `expiry`: judged at the row's `ExpiresAt`, `RefuseExpired`.
  - E15(c): `expiry` kills `Now: now` → `Now: row.CreatedAt`. E15(d): `allowance` signs `approval.MessageHash` over `sha256("grant")` with the row's challenge and expiry; `AllowanceMessage` no longer appears. E15(e): `shape` adds a row-digest arm refused with `RefuseDigestMismatch`. E15(f): `consumed` adds a confirmed row (`ConfirmOnboarding` at 1010, CAS from the frozen row the API returned) refused with `RefuseConsumed`.
- **Plan:** "S2c8b1 result, judge r1 and amendment E16" and JSON `.controller_amendments[]` E16.
- **Size:** 101 against 225/250 (estimate ~125). **S2c″ stands at 345 of 1,000.**
- **Executor evidence (claims, then checked):** fence under G with **204** names (210 minus the six S2c8b2 names), every line `true`; 17 `--- PASS` (16 children + parent); each child alone green; `-count=10` and `-race -count=2` green; whole `./host/authority` green; `TestProductionGoSurface` and `TestProductionContextRoots` green. Every plan and amendment mutant killed on its named child's own line (`parse` :221; the lookup-error edit on `unknown` :227, `closed` :236, `key` :241; `judge_verb.go:47` on `closed`, `:54` on `key`; the law-step edit on `counter` :249, `revoked` :254, `expiry` :259; `:56` on `revoked`; `Now: row.CreatedAt` on `expiry`; W6 on `allowance` :171; the row-digest edit on `shape` :186; `== "cancelled"` on `consumed` :215; `Consumed: false` on both `consumed` arms). Four own mutants killed; one did not compile and was not counted.

**Controller checks:** the test file `cmp`-identical to the executor's snapshot (sha256 `674e66f0…`, 269 lines); `gofmt -l host/authority` clean; `git status` exactly the one modified file; the diff read in full against the plan rows and E15; closing-keyword scan 0 (control 1) on both commit messages and the PR body; secret scan clean (`verdict=clean`, `hits=0`, `control=ok`) on the branch patch, the messages and the PR body.
- **F1 reproduced** (judge): on an archive of `7317ce09`, `judge_verb.go:54` `Err: err` → `Err: ErrNotEnrolled`: control rc 0, mutant rc 0 (`key` stays green).

**Runner:**
- `world-iter565/run-scratch/outside-s2.sh`: 564's runner re-pinned to `15b0ceca`, with `probe/` copied, plus a `named-s2c8b1` leg (`named-s2c8a` + the seven E16 children, 16 judge names). `named-s2c8` (all 22) stays the S2c8b2 leg. The script's own exit is 0 whatever a leg reads; the verdict is the per-leg `.rc` files and the printed family lines.
- **Base negative control** (`base-1` at `15b0ceca`): `named-s2c8b1-authority.rc` = 3 with exactly the seven new children missing; store 481 passes, approval, preview and sketch (186/186) green.
- **Commit fence** at `7317ce09` (the S2c8 row: Gc + `authority`): all 26 `.rc` files 0. `named-s2c8b1-store` 481, `named-s2c8b1-authority` 32 with all 16 judge children, `race` 463 (456 + 7), `no-mint-judge`, `no-exec-site`, `no-onboarding-caller` and `build-pair` green.

**Judge r1 (Agent `opus`): PASS 97, 0 blocking, 5 non-blocking** (fidelity 23, gates 20, mutation 24, size 10, safety 20).
- It ran the store censuses before any copy existed and kept all mutation in `judge-scratch/copy`; every gate green (17 `--- PASS`, `-count=10`, `-race -count=2`, whole `./host/authority`, gofmt, vet); the slot clean afterwards.
- It re-derived all 13 plan and amendment mutants from the text (each killed on the child's own line; in 7 the mutated code returned a proof) and ran 22 edits of its own: 11 production kills (including the `>=`/`>` expiry and `<=`/`<` counter boundaries), 9 fixture edits showing no fixture is vacuous, 1 equivalent for its child, 2 gaps.
- **F1:** `closed` and `key` check the step, not the cause; the cause edits at `judge_verb.go:47` and `:54` survive → **E16(c)** (`key` adds `approval.ErrCOSEKey`; the closed-handle error has no exported sentinel). **F2:** `closed` skips the read-back. **F3:** the E15(e) witness is an arm of `shape`. **F4:** `pre` hooks get the frozen row even with `cancel` set → **E16(d)**. **F5:** setup failures report at the child's `obOpen` line.

**Gate 3b:** PR #1099 CI 4/4 green at attempt 1 (run 50450231996) on head `cd1fa715`; MERGEABLE/CLEAN re-read on that head; merged with `--match-head-commit` as `6a4430d0`. Dev CI on the merge `6a4430d0`: 4/4 green at attempt 1 (run 50452020994). LANDED.

**Ruled out:**
- That S2c8b could route whole. The re-estimate (~237) was over 225; it was split.
- That this fire's dev red on `b597f2c3` was new or caused by the record. The diff was docs-only, the signature is row 299's, and `rerun --failed` went green.
- That the runner's process exit reports a leg's verdict. It exits 0 even when a family check writes 3 to the leg's `.rc` file; the base control was read from the `.rc` files.

**Retro:**
- **A split along the production seam made S2c8b1 test-only, and it came in under its estimate.** 101 against ~125, where S2c8a landed 244 against ~175. Children that reuse a rig whole cost ~10 lines here; children that need a new helper cost ~15 (E5(c)'s upper bound).
- **The judge's two gaps were in what the plan row did not ask for.** "Exact steps" let `closed` and `key` assert the step alone. Each table-derived mutant was killed; the judge's own mutants found the unchecked causes (verification rule 3n again, as at 564).
- **The runner's exit code is not its verdict.** The base control printed `rc=0` at the end while the authority family check had written 3. The 564 record read the same leg as "rc 3", so the `.rc` files were the reading then too; this note makes it explicit.

**Carried:** row 299 gains the `b597f2c3` instance (564's record merge, race leg, `/shutdown`, PGID 58419; attempt 2 green). Mid-run re-check before the record: `mission_directives.sh --issue 1002` 1 directive (the processed one), 0 new; `mission-world` inbox 0 unread.

**Next:** row 269 **S2c″ · S2c8b2** executor (`RecheckOnboardingAction(ctx, ro, a, challenge, expiry, now, raw, by)` in `host/authority/judge_onboarding.go` and the six children `recheck signer moved forged late lost` with their table mutants, plus E16(c): `key` adds `errors.Is(err, approval.ErrCOSEKey)`; re-estimate at E5(c) first against S2c″'s remaining 655 and re-split over 225). Runner: `world-iter565/run-scratch/outside-s2.sh` (re-pin `BASE_SHA` to the record merge; copy `run-scratch/probe/`; keep `OLDER_SHA` at `ffb2a018`; the `named-s2c8` leg already carries all 22 names; read verdicts from the `.rc` files); judge directives keep all scratch outside the worktree (E8(b)).

## 566 — 2026-12-19 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2c″ · S2c8b2 LANDED (PR #1101): `RecheckOnboardingAction`, the runner's read-only onboarding recheck in `host/authority/judge_onboarding.go` (+28 −1), and the last six `TestOnboardingJudge` children (`recheck signer moved forged late lost`) plus E16(c) (+89 −1), 119 lines routed whole, **S2c8 COMPLETE**, 464 of 1,000; executor `claude-sonnet-5-5` (codex over ration); judge Agent `opus` r1 PASS 97, 0 blocking, its F1 (an unwitnessed recheck parse refusal) controller-reproduced and bound to S2c9 (E17) [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. The runner now has a read-only recheck for an onboarding action before any effect. It takes the runner's own frozen action and the recorded challenge, expiry and assertion. It judges the current enrolled passkey on the read-only handle at now, and it requires the exact recorded signer. It refuses a different or absent signer, a revocation since confirmation, an altered action, a recheck at expiry, a counter the confirmation never recorded and an unknown key. It still reports the confirmed count when the live counter has moved on. All 22 judge children of the S2c8 table now exist. S2c9 (O04 reconnect and races) closes S2c″.

**Pick.** Row 269 S2c″ · S2c8b2 executor. It was 565's **Next**, P1 in Mark's holiday reorder (#1040: "row 269 Phase 2a (`S2b2`–`S2e`)"), and first in the 2026-12-15 directive order.

- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 0 OPEN (`mission_decisions.sh --check`: valid, 134 rows).
- **Gate 0:**
  - Stamped first. `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 holds 1 allowlisted directive, already processed (id `IC_kwDOThhN288AAAABzJjpCg`). 0 are new.
  - Step 6a: rc 0, 0 crash notices since the watermark (single-watermark DEGRADED read, as at 543–565); 0 transcript notices in window.
  - Inbox: `mission-world` 0 unread.
  - Skill: the resolved symlink equals origin on SKILL.md and all 13 resource files (per-file `cmp`); no CWD-relative copy exists.
  - Not a rotation week (#1002, week of 2026-12-14; a Saturday fire).
- **Gate 1:** local dev `15b0ceca`, origin/dev `66cd29df` (565's record merge); state read from origin. Dev CI on `66cd29df`: 4 checks, none non-green. Open PRs from the account: #1028 and #1027 (attended website branches), neither touching `host/` or the plan.
- **Orphan traces:** none. `exec-1` held 565's merged PR head `cd1fa715`; `plan-1` held the S2c plan's own copies, which `origin/dev` already carries. No branch, PR or commit named S2c8b2 existed.
- **Premises checked first-party:** `approval.CheckOnboardingAction`, `ApprovedBy`, `PasskeyUse`, `ErrOperatorApprover` (`judge_operator.go:29`), `approval.ErrOperatorCounter` and `approval.ErrCOSEKey` exist; `onboarding_signed.go:111` is the R2 line the plan's `lost` mutant names; `RecheckOperatorAction` is the operator analogue.
- **E16(b) re-estimate:** the recheck ~25, two helpers ~20, six children ~60, E16(c) ~2 ≈ **110**, under 225. S2c8b2 routed whole, with a pre-declared stop order.

**Routing evidence:**
- **Bases.**
  - Gate 1 base `66cd29df69dd6ccbaf344b4a5734af823ea01dd5`@2026-12-19T07:18:50Z, unchanged at the slot acquire (`snap` = `last gate1`). Exec slot `exec-1` on branch `sprint/world-iter566-row269-s2c8b2`, base slot `base-1` at it; judge slot `judge-1` at the fenced commit `ec5f4e5a`.
  - Gate 3b targets: PR head `53ffcc6366a18c8e5fa9b0e295d76e66f48cc4c0`, then merge `fa53aa8f`.
  - Gate 4 base=`fa53aa8f2ff40ee682b93e6861be478c23f89477`@2026-12-19T07:55:12Z (record slot `record-1`, branch `record/world-iter566`).
- **Resolver (driver env):**
  - executor: `resolve-role-spawn.sh executor` → `recipe claude:claude-sonnet-5-5 declared:provider-pin` (`MISSION_ROUTING_NOTE`: codex probe rc 75 for planner and executor, quota observation stale; `MISSION_OVER_RATION` = `codex openrouter`);
  - evaluator: `reroute opus generator-equals-judge`. With openrouter over ration, the first in-ration entry of `$MISSION_EVALUATOR_FALLBACK` outside the executor's model family was the bare alias `opus`, so the judge ran through the Agent tool.
  - No designer or planner was due (the S2c8 rows are in the 553 plan; the re-estimate is a controller step).
- **Executor:** `claude-sub -p --model claude-sonnet-5-5` through `mission_scoped_run.sh claude-role`, `--permission-mode bypassPermissions`, stdin closed, directive asserted ≥200 B (`exec-scratch/directive-run1.md`), cap 1,800 s. Probe rc 0 (`ok`). Run: rc 0, not capped, 182 s, 16 turns, `STATUS: DONE`, no git writes; both files `cmp`-identical to their `.snap/S2c8b2/` copies; exactly the two planned files changed. Its report file was a stub; the full report was its final message (in `claude_out_run1.json`).
- **Evaluator:** `Agent(subagent_type="general-purpose", model="opus")`, prompt opening `MISSION-ROLE: evaluator`, slot `judge-1` at `ec5f4e5a`, foreground; 495 s, 28 tool uses, 129,227 tokens. Report `world-iter566/judge-scratch/REPORT-r1.md`; all mutation in judge-scratch, the slot clean afterwards (also with `--ignored`).
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `claude:claude-sonnet-5-5` 858,129 (30 in + 52,727 cache-create + 791,633 cache-read + 13,739 out, from the JSON `modelUsage`; list-price $0.43, subscription so $0 metered) · evaluator Agent `opus` 129,227 (subscription).
- **Metered:** $0.00 of the $5 budget.
- **Operator's standing request met.** It asks for the Agent tool for each role exactly as the routing table specifies. The resolver answered `recipe <provider:model>` for the executor, so it ran through the claude lane recipe (the routing table says the Agent tool is not a valid path for a `provider:model` lane). It answered `reroute opus` for the evaluator, which ran through the **Agent tool**. The independent evaluator ran: generator `claude-sonnet-5-5`, judge `opus`, different models in separate worktrees. No role failed to spawn; no fallback was used.

**What landed (PR #1101; commits `ec5f4e5a` S2c8b2, `53ffcc63` plan note; merge `fa53aa8f`):**
- **`host/authority/judge_onboarding.go` (+28 −1):** `RecheckOnboardingAction(ctx, ro, a, challenge, expiry, now, raw, by)`. `approval.ParseAssertionResponse` → `JudgeStepParse`; `passkeyApprover` on ro, its error unchanged; `approval.CheckOnboardingAction` over the runner's frozen action, the recorded challenge and expiry at now → `JudgeStepLaw`; `s.ApprovedBy() != by` → `JudgeStepLaw` with `ErrOperatorApprover`. No writes; nil proof on every error. The header comment names the recheck.
- **`host/authority/judge_onboarding_test.go` (+89 −1):**
  - Rig: `obConfirmed` (the row confirmed on the writer at 1010 by `jgPasskey` at count 2, the confirming bytes captured, then each `pre`), `obRecheck` (the counter and last use read back unchanged at a stated count), `obProved` (signer, `PasskeyUse` ID and count, `Binds`).
  - `recheck`: accepted at count 2; with `webauthn_credentials.sign_count` raised to 7, still accepted and `PasskeyUse` still 2 (read-back 7). `signer`: `webauthn:mark-ssh`, `ssh:mark-mac` and `""` → `ErrOperatorApprover`. `moved`: revoked at 1015, rechecked at 1020 → `ErrApproverRevoked`. `forged`: `Review` altered → `ErrChallenge`. `late`: `now == expiry` → `RefuseExpired`. `lost`: never confirmed → `ErrOperatorCounter`; a stranger passkey → `JudgeStepUnknownKey`, `ErrNotEnrolled`, its raw ID.
  - E16(c): `key` requires `approval.ErrCOSEKey`.
- **Plan:** "S2c8b2 result, judge r1 and amendment E17" and JSON `.controller_amendments[]` E17.
- **Size:** 119 against 225/250 (estimate ~110). **S2c8 complete at 464 (244 + 101 + 119); S2c″ stands at 464 of 1,000.**
- **Executor evidence (claims, then checked):** fence under G with the full **210** names (22 under `TestOnboardingJudge/`), every line `true`; 23 `--- PASS`; each child alone, `-count=10` and `-race -count=2` green; whole `./host/authority`, `go build ./...`, `go vet` green; every plan and amendment mutant killed on its child's own line (`signer` :276, `recheck` :265, the law-error edit on `moved` :283 and `forged` :291, `late` :297, R2 on `lost` :302, the lookup edit on `lost` :305/:307, E16(c) on `key` :241); two own mutants killed.

**Controller checks:** both files `cmp`-identical to the executor's snapshot (sha256 `bc62160d…` 79 lines, `7201d6a1…` 357 lines); `gofmt -l host/authority` clean; `git status` exactly the two modified files; the diff read in full against the plan rows and E16; closing-keyword scan 0 (control 1) on both commit messages and the PR body; secret scan clean (`verdict=clean`, `hits=0`, `control=ok`) on the branch patch, the messages and the PR body.
- **F1 reproduced** (judge): on an archive of `ec5f4e5a`, the recheck's parse return `return nil, &JudgeError{Step: JudgeStepParse, Err: err}` → `return nil, nil`: control rc 0, mutant rc 0, zero `--- FAIL`.

**Runner:**
- `world-iter566/run-scratch/outside-s2.sh`: 565's runner re-pinned to `66cd29df` (= `6a4430d0` outside `design_docs`, checked against a control diff), with `probe/` copied. `named-s2c8` (all 22 judge names) is this checkpoint's leg, unchanged. Verdicts are the per-leg `.rc` files.
- **Base negative control** (`base-1` at `66cd29df`): `named-s2c8-authority.rc` = 3 with exactly the six new children missing; store 481 passes, approval, preview and sketch (186/186) green.
- **Commit fence** at `ec5f4e5a` (the S2c8 row: Gc + `authority`): all 26 `.rc` files 0. `named-s2c8-store` 481, `named-s2c8-authority` 38 with all 22 judge children, `race` 469 (463 + 6), `no-mint-judge`, `no-exec-site`, `no-onboarding-caller` (the declaration's doc comment is a standalone line comment, which the API scan ignores) and `build-pair` green.

**Judge r1 (Agent `opus`): PASS 97, 0 blocking, 4 non-blocking** (fidelity 24, gates 20, mutation 23, size 10, safety 20).
- It ran the store censuses before any copy existed and kept all mutation in judge-scratch; every gate green (fence 210/22, 23 `--- PASS`, each child alone, `-count=10`, `-race -count=2`, whole `./host/authority`, gofmt, vet, build).
- It re-derived every plan and amendment mutant from the text (each killed on the child's own line; the law-error edit also on `late` and `lost`) and confirmed the E16(c) kill depends on the new `key` line. 16 own mutants killed, including the R1 `>=`/`>` and R2 `>`/`>=` boundaries and a recheck proof reporting the live count; 1 equivalent (`Now: 1014` on `moved`: revocation does not depend on now); 1 setup-killed; test-side weakenings show no arm is vacuous.
- **F1:** the recheck's parse refusal has no witness → **E17(b)**. **F2:** the recheck children pass the bytes handed to `ConfirmOnboarding`, not the stored `Assertion` column (probed byte-equal) → **E17(c)**. **F3:** one own mutant setup-killed only; its recheck-only variant is killed. **F4:** the live-count arm, R1 equality and the `""` signer are each a sole witness; keep them.

**Gate 3b:** PR #1101 CI 4/4 green at attempt 1 (run 50460683570) on head `53ffcc63`; MERGEABLE/CLEAN re-read on that head; merged with `--match-head-commit` as `fa53aa8f`. Dev CI on the merge `fa53aa8f`: 4/4 green at attempt 1 (run 50462297626). LANDED.

**Ruled out:**
- That S2c8b2 needed a split. The re-estimate (~110) was under 225; it landed at 119.
- That the executor's 182-second run was a stub. Its report file was one line, but its final message carried the full report, and every claim it made was re-measured by the controller's fence and the judge.
- That the recheck's doc comment trips the `no-onboarding-caller` census. The leg is green; the API scan ignores standalone line comments.

**Retro:**
- **The second half of a split along the production seam came in near its estimate.** 119 against ~110; the confirmed-row hook from S2c8b1's `consumed` arm became the shared `obConfirmed` rig, so six children cost ~13 lines each.
- **The judge's gap was again in what the plan row did not ask for.** The plan's table has no recheck parse row, so the parse refusal had no witness. Every table-derived mutant was killed; the judge's own mutants found it (verification rule 3n, as at 564 and 565).
- **A short executor report file is not a short report.** The 1-line `REPORT-S2c8b2.md` read as a stub; the JSON `result` held the full report. Future directives should keep asking for both, and the controller should read the JSON first.

**Carried:** none. Mid-run re-check before the record: `mission_directives.sh --issue 1002` 1 directive (the processed one), 0 new; `mission-world` inbox 0 unread.

**Next:** row 269 **S2c″ · S2c9** executor (O04 reconnect and races, `host/store/onboarding_claim_test.go`, planned 194; re-estimate at E5(c) first against S2c″'s remaining 536, counting race rows at ≈2×, plus E17(b) (a recheck parse arm: SSHSIG, typed, empty → `JudgeStepParse`, `ErrPasskeyResponse`) and E17(c) (`obConfirmed` reads the stored `Assertion` column), and re-split over 225; S2c9 is S2c″'s exit with Gc + U). Runner: `world-iter566/run-scratch/outside-s2.sh` (re-pin `BASE_SHA` to the record merge; copy `run-scratch/probe/`; keep `OLDER_SHA` at `ffb2a018`; add a `named-s2c9` leg; read verdicts from the `.rc` files); judge directives keep all scratch outside the worktree (E8(b)).

## 567 — 2026-12-19 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2c″ · S2c9a LANDED (PR #1103): `TestOnboardingClaim/reconnect` with `sequential race changed` — trigger-counted O04 dropped and doubled replies on request, confirmation and claim, both kinds, sequential and raced (+131 −0) — plus E17(b)–(c) in the authority judge tests (+10 −2), 143 test-only lines, 607 of 1,000 after a pre-routing split (E18); executor `claude-sonnet-5-5` (codex over ration); judge Agent `opus` r1 PASS 95, 0 blocking, its F1, F2 and F5 (F5 controller-reproduced) bound to S2c9b [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Onboarding's store path now has O04's reconnect witnesses. A dropped request reply and its retry recover the original action ID. A doubled confirmation returns one row, and a lost confirmation reply replays it. Two identical claims have exactly one winner, and a retried claim after a lost reply conflicts. A reconfirm after the claim returns the claimed row. Trigger counts, read again after a reopen, show 1 action, 1 confirmation, 1 key use, 1 claim and 0 effects. Each child runs both kinds and, for the shared body, both a sequential and a raced form. S2c9b (`target cap cancel-first claim-first duel`) closes S2c″.

**Pick.** Row 269 S2c″ · S2c9 executor. It was 566's **Next**, P1 in Mark's holiday reorder (#1040: "row 269 Phase 2a (`S2b2`–`S2e`)"), and first in the 2026-12-15 directive order.

- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 0 OPEN (`mission_decisions.sh --check`: valid, 134 rows).
- **Gate 0:**
  - Stamped first. `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 holds 1 allowlisted directive, already processed (id `IC_kwDOThhN288AAAABzJjpCg`). 0 are new.
  - Step 6a: 0 crash notices since the watermark (single-watermark DEGRADED read, as at 543–566); 0 transcript notices in window.
  - Inbox: `mission-world` 0 unread.
  - Skill: the resolved symlink equals origin on SKILL.md and all 13 resource files (per-file `cmp`); no CWD-relative copy exists.
  - Not a rotation week (#1002, week of 2026-12-14; a Saturday fire); the weekly sweep ran at 532.
- **Gate 1:** local dev `15b0ceca` fast-forwarded to origin/dev `8346ca5a` (566's record merge; the main checkout held only untracked files). Dev CI on `8346ca5a`: 4 checks, none non-green. Open PRs from the account: #1028 and #1027 (attended website branches), neither touching `host/` or the plan.
- **Orphan traces:** none. No branch, PR or commit named S2c9 existed; `exec-1` held 566's merged PR head; `plan-1` held the S2c plan's own copies, which `origin/dev` already carries.
- **Premises checked first-party:** the plan's line cites hold at `8346ca5a` (`onboarding_actions.go:148` `same := bytes.Equal(row.InputDigest, sum[:])`, :162–163 `switch onboardingQueueDecision(…) { case "link":`, `onboarding_queue.go:15` and :45, `onboarding_schema.sql:42`); `ConfirmOnboarding`'s identical-replay branch is `onboarding_confirm.go:54–61` and `ClaimOnboarding`'s state check is `onboarding_claim.go:36`; `raceTwo` is `onboarding_capacity_test.go:13`.
- **E17(d) re-estimate:** trigger and two-mode helpers ~40, `sequential`+`race` ~55, `changed` ~18, `target` ~25, `cap` ~25, `cancel-first claim-first duel` ~40, E17(b)–(c) ~8 ≈ **240**, over 225. S2c9 was split at whole table rows before routing: **S2c9a** (`sequential, race`, `changed`, E17(b)–(c); ~125, stop order helpers + `sequential` + `race` → `changed` → E17) and **S2c9b** (`target`, `cap`, `cancel-first, claim-first, duel`; S2c″'s exit with Gc + U).

**Routing evidence:**
- **Bases.**
  - Gate 1 base `8346ca5a8759c41c05ef36371243d75897b27037`@2026-12-19T09:19:32Z, unchanged at the slot acquire (`snap` = `last gate1`). Exec slot `exec-1` on branch `sprint/world-iter567-row269-s2c9a`, base slot `base-1` at it; judge slot `judge-1` at the fenced commit `d542b37b`.
  - Gate 3b targets: PR head `0d701f2060a1240479872ece75ff4e5c4d305edd`, then merge `ae0a1499`.
  - Gate 4 base=`ae0a1499ad573e77349b5fce3ba56e772349edd9`@2026-12-19T10:41:52Z (record slot `record-1`, branch `record/world-iter567`).
- **Resolver (driver env):**
  - executor: `resolve-role-spawn.sh executor` → `recipe claude:claude-sonnet-5-5 declared:provider-pin` (`MISSION_ROUTING_NOTE`: codex probe rc 75 for planner and executor, quota UNREADABLE; `MISSION_OVER_RATION` = `codex openrouter`);
  - evaluator: `reroute opus generator-equals-judge`. With openrouter over ration, the first in-ration entry of `$MISSION_EVALUATOR_FALLBACK` outside the executor's model family was the bare alias `opus`, so the judge ran through the Agent tool.
  - No designer or planner was due (the S2c9 rows are in the 553 plan; the re-estimate and split are controller steps).
- **Executor:** `claude-sub -p --model claude-sonnet-5-5` through `mission_scoped_run.sh claude-role`, `--permission-mode bypassPermissions`, stdin closed, directive asserted ≥200 B (`exec-scratch/directive-run1.md`, 19,851 B), cap 1,800 s. Probe rc 0 (`ok`). Run: rc 0, not capped, 334 s, 28 turns, `STATUS: DONE`, no git writes; both files `cmp`-identical to their `.snap/S2c9a/` copies; exactly the two planned files changed. Its report file and its final message both carry the full evidence.
- **Evaluator:** `Agent(subagent_type="general-purpose", model="opus")`, prompt opening `MISSION-ROLE: evaluator`, slot `judge-1` at `d542b37b`, foreground; 803 s, 55 tool uses, 165,332 tokens. Report `world-iter567/judge-scratch/REPORT-r1.md`; all mutation in judge-scratch, the slot clean afterwards (also with `--ignored`).
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `claude:claude-sonnet-5-5` 2,505,113 (54 in + 111,138 cache-create + 2,363,019 cache-read + 30,902 out, from the JSON `modelUsage`; list-price $0.99, subscription so $0 metered) · evaluator Agent `opus` 165,332 (subscription).
- **Metered:** $0.00 of the $5 budget.
- **Operator's standing request met.** It asks for the Agent tool for each role exactly as the routing table specifies. The resolver answered `recipe <provider:model>` for the executor, so it ran through the claude lane recipe (the routing table says the Agent tool is not a valid path for a `provider:model` lane). It answered `reroute opus` for the evaluator, which ran through the **Agent tool**. The independent evaluator ran: generator `claude-sonnet-5-5`, judge `opus`, different models in separate worktrees. No role failed to spawn; no fallback was used.

**What landed (PR #1103; commits `d542b37b` S2c9a, `0d701f20` plan note; merge `ae0a1499`):**
- **`host/store/onboarding_claim_test.go` (+131 −0):**
  - Rig: `reconnectSlot` and `both` (two calls through `raceTwo`, one result slot each, read after the join); `confirmCase.tally` (three `AFTER UPDATE` triggers in the fixture's disposable store: mark-mac `sign_count`, transitions to `confirmed`, transitions to `claimed`, each appending an `s2c9` row to `package_reservations`); `confirmCase.events` (those counts plus action and effect row counts); `reconnect(t, mode)`, the shared body.
  - `sequential`, `race` (both kinds): two request retries for the same operation with candidate IDs `oa-aaaa…`/`oa-bbbb…` return the original ID, and a third after a reopen does too; a double confirmation returns one row twice, counts [key 1, confirm 1, claim 0, actions 1, effects 0]; after a reopen the lost confirmation reply replays the same row; two identical claims have exactly one winner and one `ErrOperatorConflict`, a retried claim after a reopen conflicts and the row stays claimed by the owner; [1 1 1 1 0] after reopen; a reconfirm after the claim returns the claimed row, no new event.
  - `changed` (both kinds): one altered request input byte conflicts with no durable change; a changed assertion on the confirmed ID conflicts with no durable change and [1 1 0 1 0].
- **`host/authority/judge_onboarding_test.go` (+10 −2):** E17(b) — `parse` also rechecks the SSHSIG, typed and empty artifacts (`JudgeStepParse`, `approval.ErrPasskeyResponse`, nil proof). E17(c) — `obConfirmed` records the row's stored `Assertion.V`, read on the read-only handle.
- **Plan:** "S2c9a result, judge r1 and amendment E18" and JSON `.controller_amendments[]` E18.
- **Size:** 143 against 225/250 (estimate ~125). **S2c″ stands at 607 of 1,000** (464 + 143).
- **Executor deviation (judge-adjudicated sound, measured):** a new trigger-log table is impossible because a reopen's schema check requires the exact credentials table set (`credentials.go:95–99`); the log rows go to the existing `package_reservations` table, in the disposable store only. The double-confirm count is also read before the reopen, as an extra read.
- **Executor evidence (claims, then checked):** fence under G with **214** names (219 minus the five S2c9b names), every line `true`; each child alone, `-count=10` and `-race -count=3` green; whole `./host/store` and `./host/authority`, `go build ./...`, `go vet` green; every plan and amendment mutant killed in its child in each mode (the `link` edit, the replay's extra counter update — a second mark-mac event, the claimed-state shortcut, the input-digest and assertion edits on `changed`, both E17(b) edits on `parse`, an E17(c) stored-column edit on `recheck`); four own mutants killed, one equivalent.

**Controller checks:** both files `cmp`-identical to the executor's snapshot (sha256 `8c56b53f…` 881 lines, `4b417086…` 365 lines); `gofmt -l host/store host/authority` clean; `git status` exactly the two modified files; the diff read in full against the plan rows and E17; closing-keyword scan 0 (control 1) on both commit messages and the PR body; secret scan clean (`verdict=clean`, `hits=0`, `control=ok`) on the branch patch, the messages and the PR body.
- **F5 reproduced** (judge O9): on an archive of `d542b37b`, `onboarding_claim.go:12` `generation = generation + 1` → `generation = generation`: `reconnect` control rc 0, mutant rc 0 with zero `--- FAIL`; `claim/generation` rc 1, 3 `--- FAIL`.
- **F2 read** in the diff: the confirm and claim closures in `reconnect` take `(int, context.Context)` and call with the shared `k.ctx`.

**Runner:**
- `world-iter567/run-scratch/outside-s2.sh`: 566's runner re-pinned to `8346ca5a`, with `probe/` copied; new legs `named-s2c9a` (= `named-s2c8` + `TestOnboardingClaim/reconnect` and `sequential race changed`) and `named-s2c9` (all eight reconnect children, the S2c9b leg). Verdicts are the per-leg `.rc` files.
- **Base negative control** (`base-1` at `8346ca5a`): `named-s2c9a-store.rc` = 3 with exactly the four new names missing; store 481, authority 38 (all 22 judge children), approval, preview and sketch (186/186) green.
- **Commit fence** at `d542b37b` (Gc + `authority`): all 26 `.rc` files 0. `named-s2c9a-store` 485 with all four reconnect names, `named-s2c9a-authority` 38, `race` 473 (469 + 4), `no-onboarding-caller`, `no-exec-site` and `build-pair` green.

**Judge r1 (Agent `opus`): PASS 95, 0 blocking, 6 non-blocking** (fidelity 22, gates 20, mutation 23, size 10, safety 20).
- It ran the store censuses before any copy existed and kept all mutation in judge-scratch; every gate green (fence 214 names with 37 `onboarding_gate` lines `true`, each child alone, `-count=10`, `-race -count=3`, whole packages, gofmt, vet, build).
- It re-derived every plan mutant from the text (all five killed, in each mode for the shared body) and both E17(b) edits (killed on `parse`, surviving on base), and an E17(c) stored-bytes edit (killed on five recheck children, surviving on base). Own production mutants: 10 killed, 5 survivors on `reconnect` (each killed by an existing owner child or equivalent). Test-side weakenings: each trigger, the key count and `want` are load-bearing; `both` with one competitor reds.
- Measured with `-count=200`: the raced calls overlap (request 394/400, confirm 400/400, claim 399/400), and either competitor wins the claim; the single writer connection (`SetMaxOpenConns(1)`) serialises the transactions, so every claim refusal comes from the `:36` state check.
- **F1:** `t.Helper()` in `reconnect` and `want` reports every failure, setup included, at the child line → **E18(c)**. **F2:** confirm and claim competitors share `k.ctx` → **E18(d)**. **F3:** the race serialises at the writer; `claim/state` owns the CAS guard. **F4:** the request leg retries an already-frozen row; S2b `TestOnboardingQueue/retry` and `/taps` own admission races and draft links. **F5:** no `last_used_at` or post-claim generation read → **E18(e)**. **F6:** both executor deviations sound. Its own size figure (141) is an arithmetic slip: +131 −0 and +10 −2 are 143, as `git diff --numstat` reads.

**Gate 3b:** PR #1103 CI 4/4 green at attempt 1 (run 50472416606) on head `0d701f20`; MERGEABLE/CLEAN re-read on that head; merged with `--match-head-commit` as `ae0a1499`. Dev CI on the merge `ae0a1499`, run 50473860354: attempt 1 3/4 — `go race gate` job 155740767751 red on `host/daemon` `TestDaemonBindsExecLongAndShutsItDown/shutdown` (`workspace_exec_long_test.go:68` "daemon teardown = {PGID:58615 Status:abandoned}, <nil>, active=0"; the two `DATA RACE` reports in the log are the gate's known-positive control; `host/store` ok under `-race`), row 299's flake on a diff with 0 `host/daemon` lines; `rerun --failed` → attempt 2 4/4 green. LANDED. The instance is recorded on row 299.

**Ruled out:**
- That S2c9 could route whole. The re-estimate (~240) was over 225; S2c9a alone landed at 143.
- That the trigger log needs a test-only table. A reopen's schema check rejects any extra table (the judge's DEV1 reproduced the refusal), so the executor's existing-table log is the only form that survives a reopen.
- That the dev race red on `ae0a1499` came from this checkpoint. The failing test is `host/daemon`'s exec-long teardown (row 299, now its fifth recorded instance); the diff has 0 `host/daemon` lines, `host/store` (with the new raced children) passed under `-race` in the same job, and `rerun --failed` went 4/4 green.
- That the `race` child degrades to sequential. The judge measured overlap in nearly every pair and either competitor winning; the serialisation is the store's single writer connection, not the test.

**Retro:**
- **The split came in near its estimate.** 143 against ~125; the shared `reconnect` body made `race` cost one line on top of `sequential`.
- **Sharing a body across two children hid the line attribution.** `t.Helper()` on the shared body moves every failure to the child's call line, which is right for an assertion and wrong for setup; the judge attributed kills by message instead. Carried to S2c9b as E18(c), where three more children share bodies.
- **The judge's gaps were again outside the plan's mutant column.** All five plan mutants and both amendment mutants were killed; its own diff-anchored mutants found the unread generation and last-use columns (verification rule 3n, as at 564–566).

**Carried:** none. Mid-run re-check before the record: `mission_directives.sh --issue 1002` 1 directive (the processed one), 0 new; `mission-world` inbox 0 unread; ledger valid, 134 rows.

**Next:** row 269 **S2c″ · S2c9b** executor (O04 `target`, `cap` and `cancel-first, claim-first, duel` in `host/store/onboarding_claim_test.go` with their plan table mutants, reusing `both`, `tally`, `events` and the `confirmCase` rig; plus E18(c) no `t.Helper()` on `reconnect` or a new shared body, E18(d) per-competitor contexts for confirm and claim in `both`, E18(e) the retried-claim read requires generation 3 and `last_used_at` 1010; re-estimate at E5(c) first against S2c″'s remaining 393, race rows at ≈2×, and re-split over 225; S2c9b is S2c″'s exit with Gc + U). Runner: `world-iter567/run-scratch/outside-s2.sh` (re-pin `BASE_SHA` to the record merge; copy `run-scratch/probe/`; keep `OLDER_SHA` at `ffb2a018`; its `named-s2c9` leg carries all eight reconnect names; read verdicts from the `.rc` files); judge directives keep all scratch outside the worktree (E8(b)).

## 568 — 2026-12-19 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2c″ · S2c9b LANDED (PR #1105): `TestOnboardingClaim/reconnect` gains `target cap cancel-first claim-first duel` — O04's claimed-target conflict with a SQLite 2067 backstop, the 16-action cap freed by a claim but not the target, and ordered and raced cancel-vs-claim with exactly one winner — plus E18(c)–(e) (+124 −7, 131 test-only lines); **S2c″ closes at 738 of 1,000 and S2c/S2c′ are complete**; executor `claude-sonnet-5-5` (codex over ration); judge Agent `opus` r1 PASS 94, 0 blocking, its F1–F4 (F3 controller-reproduced) carried to the S2d plan as E19(b) [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Onboarding's store path now has all of O04's contention witnesses. While an action is claimed, a competing operation on its destination conflicts, distinct destinations are admitted, and the unique active-target index rejects a direct duplicate with SQLite 2067. Fifteen V4 actions plus one confirmed onboarding action refuse a seventeenth request while a retry still links; a claim frees the slot and keeps the target. Cancel and claim at one generation, ordered either way or raced, have exactly one winner, a conflicting loser, the winner's durable status and no effect. This closes sub-sprint S2c″ (738 of 1,000) and with it S2c and S2c′: confirmation, replay, claim, cancellation, the read-only judges and O04 contention, all private store seams with no live caller. Row 269's next step is the S2d planner (draft/read routes).

**Pick.** Row 269 S2c″ · S2c9b executor. It was 567's **Next**, P1 in Mark's holiday reorder ("row 269 Phase 2a (`S2b2`–`S2e`)"), and first in the 2026-12-15 directive order.

- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 0 OPEN (`mission_decisions.sh --check`: valid, 134 rows).
- **Gate 0:**
  - Stamped first. `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 holds 1 allowlisted directive, already processed (id `IC_kwDOThhN288AAAABzJjpCg`). 0 are new.
  - Step 6a: rc 0, 0 crash notices since the watermark (single-watermark DEGRADED read, as at 543–567); 0 transcript notices since the watermark (the one transcript notice on #845 is outside the window).
  - Inbox: `mission-world` 0 unread.
  - Skill: the resolved symlink equals origin on SKILL.md and all 13 resource files (per-file `cmp` against the driver checkout's `origin/dev`); no CWD-relative copy exists in this repo.
  - Not a rotation week (#1002, week of 2026-12-14; a Saturday fire); the weekly sweep ran at 532.
- **Gate 1:** origin/dev `e5f2a0bd` (567's record merge); the main checkout's local `dev` is 5 behind with a modified `world-mission-status-archive.md` that origin also changed, so state was read from origin and all work ran in slots (no reconcile). Dev CI on `e5f2a0bd`: `CI` success, 4 checks, none non-green. Open PRs from the account: #1028 and #1027 (attended website branches), neither touching `host/` or the plan.
- **Orphan traces:** none. No branch, PR or commit named S2c9b existed; `exec-1` held 567's merged PR head; no slot held uncommitted work except `plan-1`'s copies of the S2c plan, which origin already carries.
- **Premises checked first-party at `e5f2a0bd`:** `onboarding_actions.go:162` `switch onboardingQueueDecision(seen, same, idBusy || targetBusy, pending)`; `onboarding_schema.sql:42` `CREATE UNIQUE INDEX onboarding_active_target … WHERE terminal_at IS NULL`; `onboarding_queue.go:15` `case pending >= 16:` and :45 `state IN ('draft','requested','confirmed')`; `onboarding_claim.go:12` `generation = generation + 1`, :36 `if row.State != "confirmed" {`, :52 `return tx.Commit()`; `onboarding_cancel.go:26–28` the CAS error return, :29 `return tx.Commit()`; `beginOnboardingWrite` at `onboarding_confirm.go:17`; `k.stored` returns `approvers.last_used_at` for mark-mac (`onboarding_confirm_test.go:253`).
- **E18(b) re-estimate:** `target` ~25, `cap` ~25, `cancel-first claim-first duel` ~40, E18(c)–(e) ~10 ≈ **100** against the remaining 393, under the 225 re-split line, so S2c9b routed whole with a pre-declared stop order (E18 + `target`; `cap`; the three cancel/claim rows).

**Routing evidence:**
- **Bases.**
  - Gate 1 base `e5f2a0bdc3d45aa0be370690aedfb55ce63c3b65`@2026-12-19T11:25:06Z, unchanged at the slot acquire (`snap` = `last gate1`). Exec slot `exec-1` on branch `sprint/world-iter568-row269-s2c9b`, base slot `base-1` at it; judge slot `judge-1` at the fenced commit `673e082c`.
  - Gate 3b targets: PR head `a209ffdcef7bc0a8ecdbeaa0cf4cc7f3b92017b4`, then merge `59af492d`.
  - Gate 4 base=`59af492da5b67bb03703212d1a6345de24a5e6b7`@2026-12-19T13:22:19Z (record slot `record-1`, branch `record/world-iter568`).
- **Resolver (driver env):**
  - executor: `resolve-role-spawn.sh executor` → `recipe claude:claude-sonnet-5-5 declared:provider-pin` (`MISSION_ROUTING_NOTE`: codex probe rc 75 for planner and executor, quota UNREADABLE; `MISSION_OVER_RATION` = `codex openrouter`);
  - evaluator: `reroute opus generator-equals-judge` (the first in-ration `$MISSION_EVALUATOR_FALLBACK` entry outside the executor's model family is the bare alias `opus`), so the judge ran through the Agent tool.
  - No designer or planner was due (the S2c9 rows are in the 553 plan; the re-estimate is a controller step).
- **Executor:** `claude-sub -p --model claude-sonnet-5-5` through `mission_scoped_run.sh claude-role`, `--permission-mode bypassPermissions`, stdin closed, directive asserted ≥200 B (`exec-scratch/directive-run1.md`, 22,026 B), cap 1,800 s. Probe rc 0 (`ok`). Run: rc 0, not capped, 442 s, 28 turns, `STATUS: DONE`, no git writes; the file `cmp`-identical to its `.snap/S2c9b/` copy (sha256 `93f7ffa9…`, 998 lines); exactly the one planned file changed.
- **Evaluator:** `Agent(subagent_type="general-purpose", model="opus")`, prompt opening `MISSION-ROLE: evaluator`, slot `judge-1` at `673e082c`, foreground; 1,250 s, 35 tool uses, 140,353 tokens. Report `world-iter568/judge-scratch/REPORT-r1.md`; all mutation in judge-scratch, the slot clean afterwards. The directive carried no candidate finding of the controller's (verification rule (c)).
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `claude:claude-sonnet-5-5` 2,282,199 (52 in + 104,259 cache-create + 2,144,360 cache-read + 33,528 out, from the JSON `modelUsage`; list-price $0.97, subscription so $0 metered) · evaluator Agent `opus` 140,353 (subscription).
- **Metered:** $0.00 of the $5 budget.
- **Operator's standing request met.** It asks for the Agent tool for each role exactly as the routing table specifies. The resolver answered `recipe <provider:model>` for the executor, so it ran through the claude lane recipe (the routing table says the Agent tool is not a valid path for a `provider:model` lane). It answered `reroute opus` for the evaluator, which ran through the **Agent tool**. The independent evaluator ran: generator `claude-sonnet-5-5`, judge `opus`, different models in separate worktrees. No role failed to spawn; no fallback was used.

**What landed (PR #1105; commits `673e082c` S2c9b, `a209ffdc` plan note; merge `59af492d`):**
- **`host/store/onboarding_claim_test.go` (+124 −7):**
  - E18(c): `reconnect` no longer calls `t.Helper()` (its `want` closure keeps it and reports at its call line in the body); E18(d): its confirm and claim competitors use their own contexts; E18(e): the retried-claim read requires generation 3 and last use 1010. New fixture helper `readyClaim` (confirmed fixture, tally, CAS from the confirmed row, heartbeat at 1011).
  - `target` (both kinds): with the action claimed, a competing operation on the same destination is `ErrOperatorConflict` with an unchanged dump; an inode+1 destination and an `other.json` basename are admitted as drafts; a direct `INSERT` of a second non-terminal row on the active target fails `errors.As` SQLite 2067, not the typed conflict, with an unchanged dump.
  - `cap` (both kinds): 15 V4 actions (`putOperator`, IDs offset by 100 to avoid the fixture's) plus 1 confirmed onboarding action refuse #17 with `ErrOperatorCapacity` and an unchanged dump, `operatorCounts` 15/15; a retry links to the original row; after the claim, the claimed destination conflicts (target retained) and #17 is admitted (slot freed).
  - `cancel-first`, `claim-first` (both kinds, at 1011): the second call is `ErrOperatorConflict` via the `k.claim`/`k.cancel` assertion helpers; durable `cancelled` at 1011, or `claimed` by the owner and not terminal; counts [1 1 0 1 0] and [1 1 1 1 0].
  - `duel` (both kinds): cancel and claim raced with a `"duel"`-marked context on both competitors only; exactly one winner, a conflicting loser, the winner's durable status, claims = winner, 0 effects.
- **Plan:** "S2c9b result, judge r1 and amendment E19" and JSON `.controller_amendments[]` E19.
- **Size:** 131 against 225/250 (estimate ~100). **S2c″ closes at 738 of 1,000** (607 + 131); S2c9 as a whole is 274 against the planned 194.
- **Executor evidence (claims, then checked):** fence under G with **219** names (9 reconnect), every line `true`; each child alone, `-count=10`, `-race -count=3` green; whole `./host/store`, `go build ./...`, `go vet` green; every plan mutant killed on its own child line (target probe bypassed at :896 with a `(2067)` diagnostic; non-unique index :911; `> 16` :929; `'claimed'` in the count :940; claim state refusal → `nil` on `cancel-first` :948; cancel CAS return → `nil` on `claim-first` :961; the `duel` begin marker :990 "0 winners"); the two `now == 1011` ordered controls killed on `claim-first` :960 and `cancel-first` :947 and surviving `duel` (the plan's vacuous forced winner); E18(e)'s claim-generation edit and a `last_used_at = now+1` replay edit killed at :372 in each mode; the three S2c9a regression mutants still killed in each mode, now at lines inside `reconnect` (:332, :347, :365 — E18(c)'s witness); three own mutants killed. Duel split over 400 runs: cancel 97, claim 303.

**Controller checks:** the file `cmp`-identical to the executor's snapshot; `gofmt -l host/store` clean; `git status` exactly the one modified file; the diff read in full against the plan rows and E18(c)–(e); no linter in CI objects to the string context key (`ci.yml` runs no staticcheck/golangci); closing-keyword scan 0 (control 1) on both commit messages and the PR body; secret scan clean (`verdict=clean`, `hits=0`, `control=ok`) on the branch patch, the messages and the PR body.
- **F3 reproduced** (judge): on an archive of `673e082c`, an `UPDATE approvers SET last_used_at = ? … now` plus commit before `ConfirmOnboarding`'s identical-replay `return row, nil`: `reconnect/sequential` rc 0 and `reconnect/race` rc 0, zero `--- FAIL`; `TestOnboardingConfirmation` rc 1 at `onboarding_confirm_test.go:431` and `:449`; restored byte-identical (sha256 `766e1811…`) and green.

**Runner:**
- `world-iter568/run-scratch/outside-s2.sh`: 567's runner re-pinned to `e5f2a0bd` (sha256 `6ba234f0…`), with `probe/`, `bounded.py` and `sketch_count.py` copied; its `named-s2c9` leg (all eight reconnect children) is this checkpoint's, unchanged. Verdicts are the per-leg `.rc` files.
- **Base negative control** (`base-1` at `e5f2a0bd`): `named-s2c9-store.rc` = 3 with exactly the five new names missing; store 485, authority 38, approval, preview and sketch (186/186) green.
- **Commit fence** at `673e082c` (Gc + U, the machine plan's full `commit_fence`): 38 of 40 `.rc` files 0 (`named-s2c9-store` with all nine reconnect names, `named-s2c9-authority` 38, `race`, `no-onboarding-caller`, `no-exec-site`, `build-pair`, `verifygate`, `ripple`, `cmdworldd`, `older-reader` (its usual `pass=5 fail=1`, rc 0), `verify_ail`, `broker-guard`, `boundary`, `build`). Two reds, both load in packages with 0 diff lines: `daemon` (load ~22 while the judge ran; three `host/daemon` tests timed out — `broker: handler subprocess timed out after 10s`, `context deadline exceeded`) and `all` (`host/surfacepage` `TestApprovePageScript`/`TestDecidePageScript`, `'loading' !== 'ready'`, the archive's known full-parallel-run flake). Same-tree witnesses: `host/daemon` `ok` (719.6 s) inside that same `all` run; alone, `host/daemon` rc 0 on `673e082c`, and `host/surfacepage` rc 0 twice on `673e082c` and twice on the base `e5f2a0bd`.

**Judge r1 (Agent `opus`): PASS 94, 0 blocking, 6 non-blocking** (fidelity 21, gates 20, mutation 23, size 10, safety 20).
- It re-ran every gate (9 reconnect families exactly `pass` in `-json`; `-count=10` 100/100; `-race -count=3` 30/30, no race report; whole `./host/store` ok) and derived the plan mutants itself: all killed on their own child lines; the two ordered controls killed where the plan puts them and surviving `duel`, which it judged the plan's vacuous forced winner.
- Own diff-anchored production mutants: 14, of which 10 killed on their child's line, 1 setup-only (not credited), 4 surviving their child but killed elsewhere (`cancel/claimed` :752, `cancel/stale` :848, `claim/state` :584, the queue drift test :52). Six test-side weakenings were each still caught elsewhere in the suite.
- Measured `duel` overlap 400/400 (cancel 23 : claim 377 plain; 53 : 47 under `-race`); the single writer connection serialises the transactions, so `duel` witnesses one winner in either order and the ordered children carry one-sided kills.
- **F1:** `target`'s request-path refusal does not read the SQLite extended code on the mutant path (the kill is real) → **E19(b)**. **F2:** `cap`'s target-retained refusal has no unchanged-state check → **E19(b)**. **F3:** E18(e) misses a replay writing `last_used_at = now` (all replays before the read run at 1010; controller-reproduced, killed elsewhere) → **E19(b)**. **F4:** `duel`'s cancel-won branch checks `TerminalAt.Valid`, not 1011 → **E19(b)**. **F5:** the duel split leans to the claim; one-sided kills are probabilistic there, owned by the ordered children. **F6:** the `"duel"` string context key is the repo's only one; vet and CI accept it and the plan's mutant needs it.

**Gate 3b:** PR #1105 head `a209ffdc`, run 50487707761. Attempt 1 2/4: `go race gate` job 155783295378 red on `host/broker` `TestSeedRestartIgnoresASurvivingOldCopy/survivor` (row 259's seed-restart flake; the two `DATA RACE` reports are the gate's known-positive control) and `go host build + test gate` job 155783295343 red on `scripts/marketingcheck` `TestMarketingCaptureFakeChromeSixShots/inventory` (its 120 s capture timeout, recorded in the archive). `rerun --failed` → attempt 2: race green, host gate red on `host/broker` `TestWorktreeSnapshotRefusesAConfiguredFilter` (`worktree_delta_test.go:432`, its control step: plain `git status` did not run the clean filter — row 200's flake). `rerun --failed` → attempt 3 4/4 green. The diff has 0 lines in `host/broker` or `scripts/marketingcheck`; dev's own last 12 CI runs include attempts 2 and 3 for the same reason. MERGEABLE/CLEAN re-read on `a209ffdc`; merged with `--match-head-commit` as `59af492d`. Dev CI on the merge `59af492d`, run 50492532800: attempt 1 3/4 — `go race gate` job 155798081519 red on `host/daemon` `TestCommitInvocationReceiptIdentity/A_landed_uncertain_then_B_on_top` (`commit_budget_test.go:323` HeadConflict, `FAIL host/daemon 638.0 s`), row 265's flake on a diff with 0 `host/daemon` lines; `rerun --failed` → attempt 2 4/4 green. LANDED. The instance is recorded on row 265 as (12).

**Ruled out:**
- That S2c9b needed a split. The re-estimate was ~100 against the 225 line; it landed at 131.
- That the fence's `daemon` and `all` reds came from this checkpoint. The diff has 0 lines in `host/daemon` or `host/surfacepage`; `host/daemon` passed inside the same `all` run and alone; `host/surfacepage` passed alone twice on the candidate and twice on the base. The red runs had load ~22 (judge and fence concurrent).
- That F3 is a suite gap. The `last_used_at = now` replay edit survives `reconnect` but `TestOnboardingConfirmation` kills it at :431 and :449.
- That `duel` alone must kill the `now == 1011` controls. Forcing one side to refuse makes the other the only winner in either order — the plan's vacuous forced winner; the ordered children kill both.

**Retro:**
- **The estimate held for a whole-row route.** ~100 estimated, 131 landed; the race rows reused 567's `both`/`tally`/`events` rig, so `duel` cost no new harness.
- **Concurrency of judge and fence manufactured two load reds.** Running the judge's mutation sweep beside the full fence put load at ~22, and two untouched packages timed out; the row's standing note ("if host load passes ~40, run `daemon`/`cmdworldd` alone afterwards") was the right remedy at a lower threshold. Instance noted, not a rule change.
- **The judge's gaps were again outside the plan's mutant column**, and this time none was a suite gap: each was killed by an older child elsewhere (verification rule 3n's diff-anchored enumeration, as at 564–567).

**Carried:** none. Mid-run re-check before the record: `mission_directives.sh --issue 1002` 1 directive (the processed one), 0 new; `mission-world` inbox 0 unread; ledger valid, 134 rows, 0 OPEN.

**Next:** row 269 **S2d planner** (draft/read routes, outlined at ~860 in the S2 plan; plan against design r2 §§2.2–2.2.2 and the S2 outline; carry E19(b)'s ~15-line test-only rider for the S2c9b judge's F1–F4 into S2d's first checkpoint; inherit N4 (simultaneous runner readiness) as S3's open question and the O04 transport repeat for S2d/e). Planner lane per `derive-planner-lane.sh` (codex was over ration this fire → `opus`). Runner: `world-iter568/run-scratch/outside-s2.sh` (the S2 runner; re-pin `BASE_SHA` to the record merge, copy `run-scratch/probe/`, keep `OLDER_SHA` at `ffb2a018`, add S2d legs as the plan specifies; read verdicts from the `.rc` files); judge directives keep all scratch outside the worktree (E8(b)); don't run the judge's mutation sweep and the full fence at the same time.

## 569 — 2026-12-19 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2d sprint plan LANDED (PR #1108): guarded draft and read routes in S2d1–S2d4 (698 of 1,000) plus S2d′ · S2d5–S2d6 (289 of 1,000), inert in production behind a nil `onboardingDirs`; S2d1 trialled at 176, 20/20 mutants; planner Agent `opus`; judge Agent `sonnet` r1 PASS 82, 0 blocking; amendment E1 [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a now has its S2d plan: the guarded `POST /surface/onboarding-actions` and the card and status GETs, inert in production until S3/S5, with O02 `TestOnboardingRequest` and the request side of the O04 transport repeat. Its first checkpoint, S2d1, is executor-ready.

**Pick.** Row 269 S2d planner run. It was 568's **Next**, P1 in Mark's holiday reorder, and first in the 2026-12-15 directive order (row 269 → row 273 S2h → 308 → 300). S2c, S2c′ and S2c″ closed at 568.

- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 0 OPEN (`mission_decisions.sh --check`: valid, 134 rows).
- **Gate 0:**
  - Stamped first. `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 holds 1 allowlisted directive, already processed (id `IC_kwDOThhN288AAAABzJjpCg`). 0 are new.
  - Step 6a: rc 0, 0 crash notices and 0 transcript notices since the watermark (single-watermark DEGRADED read, as at 543–568; the one transcript notice on #845 is outside the window).
  - Inbox: `mission-world` 0 unread.
  - Skill: the resolved symlink equals the driver checkout's `origin/dev` on SKILL.md and all 13 resource files (per-file `cmp`); the pin worktree's copy matches too.
  - Not a rotation week (#1002, week of 2026-12-14; a Saturday fire).
- **Gate 1:** origin/dev `fdf35317` (568's record merge); local `dev` is 10 behind with a modified `world-mission-status-archive.md`, so state was read from origin and all work ran in slots (no reconcile). Dev CI on `fdf35317`: 4 checks, all success. Open PRs from the account: #1028 and #1027 (attended website branches), neither touching `design_docs/planned` or `host/`.
- **Orphan traces:** none. No branch, PR or commit named row 269 S2d existed (`git log origin/dev --grep S2d` shows only rows 291/273); no S2d plan file existed.
- **Quorum-at-pick:** the design r2 has an artifact (`mc_quorum_gate2` rc 0: `w-ui-profile-propose-and-presets-2026-12-12T10-20-27Z.json`).

**Routing evidence:**
- **Bases.**
  - Gate 1 base `fdf35317cf2fbfc4f60d197bd4f3f94eefe4f830`@2026-12-19T14:58:05Z, unchanged at the slot acquire (`snap` = `last gate1`). Plan slot `plan-1` detached at it, then branch `sprint/world-iter569-row269-s2d-plan`; judge slot `judge-1` at the plan commit `bcdb8ba5`.
  - Gate 3b targets: PR head `9407676bb4f17e5cff3e6d26e0f446b2ed704869`, then merge `096b2d21e413f52b8b042601648d80371d7983ab`.
  - Gate 4 base=096b2d21e413f52b8b042601648d80371d7983ab@2026-12-19T15:58:49Z (record slot `record-1`, branch `record/world-iter569`). Attended #1107 (`f4e5b577`, surface stderr diagnostics) merged between the Gate 1 base and this merge; it touches no plan file.
- **Resolver (driver env):**
  - planner: `derive-planner-lane.sh` → `opus fail-closed:env-pin`, `resolve-role-spawn.sh planner` → `agent-tool opus fail-closed:env-pin` (`MISSION_ROUTING_NOTE`: codex probe rc 75 for planner and executor, quota UNREADABLE; `MISSION_OVER_RATION` = `codex openrouter`).
  - evaluator: the driver env answered `reroute opus generator-equals-judge`, because it compares against the executor lane (`claude:claude-sonnet-5-5`). No executor ran this fire; the generator was the **opus planner**, so an opus judge would have judged its own model's work. Re-run with the actual generator, `MISSION_EXECUTOR_RESOLVED=opus resolve-role-spawn.sh evaluator` → `agent-tool sonnet declared:alias-pin`, which is the configured `$MISSION_EVALUATOR_MODEL`. The judge ran as `sonnet`; the spawn-pin hook allowed it.
  - No designer was due (design r2 is landed). No executor was due, because this iteration plans.
- **Planner:** `Agent(subagent_type="general-purpose", model="opus")`, prompt opening `MISSION-ROLE: planner`, directive in a file (`world-iter569/ctl-scratch/planner-directive.md`), foreground; 2,004 s, 146 tool uses, 179,623 tokens; `STATUS: DONE`; trials in `world-iter569/plan-scratch/` (T, T2, T3, `mut-*`, `tools/`), the slot changed only in the three planned paths.
- **Evaluator:** `Agent(subagent_type="general-purpose", model="sonnet")`, prompt opening `MISSION-ROLE: evaluator`, slot `judge-1` at `bcdb8ba5`, foreground; 401 s, 54 tool uses, 149,588 tokens. Report `world-iter569/judge-scratch/REPORT-r1.md`; all mutation in judge-scratch, the slot clean afterwards. The directive carried no candidate finding of the controller's.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · planner Agent `opus` 179,623 · evaluator Agent `sonnet` 149,588 (both subscription).
- **Metered:** $0.00 of the $5 budget.
- **Operator's standing request met.** The planner resolved to `agent-tool opus` and was spawned with the Agent tool. The evaluator was spawned with the Agent tool as `sonnet`, a different model from the opus planner, in its own worktree and a fresh context. No role failed to spawn; the one deviation from the driver-env resolver answer (the evaluator) is recorded above with both resolver readings.

**What landed (PR #1108; commits `bcdb8ba5` plan r1, `9407676b` judge r1 + E1; merge `096b2d21`):**
- **`w-ui-profile-propose-and-presets-s2d-sprint-plan.md` + `sprint_w-ui-profile-propose-and-presets-s2d.json` (new), and one sentence in the S2 plan's S2d outline.**
- **Allocation:** S2d1 200 (the POST decode/kind seam + E19(b)'s F1–F4 rider), S2d2 193, S2d3 189, S2d4 116 (O04 request-side transport) → S2d 698 of 1,000; S2d′ · S2d5 115, S2d6 174 → 289 of 1,000. Pre-declared a/b split points for S2d2, S2d3 and S2d6.
- **Plan decisions (design made concrete, judged licensed by design §6 and the S2 plan's "S2d decides"):** an unexported `onboardingDirs` map on `Daemon`, nil from `New`, so the POST answers `503 OnboardingDisabled` after the V4 guards and decode and before any store open (precedent `episodeLauncher`, `daemon.go:460`); GETs stay live and read-only (every id 404 in production); a `d.onboardingRoutes` wrapper chained at `daemon.go:1350` (+1 −1) rather than direct mux registration, measured; the POST reuses `openConfirmationWriter` (a direct `OpenCredentials` reds `TestDaemonCredentialWriterSites` at `:169`); O04 request side in S2d4, confirm side in S2e; N4 stays with S3; no QUICKSTART text (row 273 S2h not landed).
- **Premises found false (planner):** the design §7 / S2-plan cites `daemon.go:1313–1314` and `:1334` are `:1321–1322` and `:1350` at this base; the S2c runner bullet "reject `/surface/onboarding-actions` anywhere in production Go" describes a check the runner does not have; `build-pair` reds as soon as a production caller lands, so it needs an edit; five `host/daemon` files besides `daemon.go` are not gofmt-clean at base; the S2 outline's ~860 is superseded.
- **Measured cost:** first-parent numstat of the 15 S2c merges excluding `design_docs/`: production 387 → 402 (1.04×); tests 1,286 → **2,234 (1.74×)** after E1(a)'s correction.
- **Trial (planner, scratch, reference-only):** S2d1 at 176 (76 production / 89 test / rider +9 −2); 20/20 mutants killed on named children; a context-root mutant reds `TestProductionContextRoots` (Background 70 → 71); 23 V4 daemon parity tests and the `fmt`/`no-exec-site`/`no-mint-judge`/`no-onboarding-caller`/`named-s2c9`/`build-pair` legs green on T3.

**Judge r1 (Agent `sonnet`): PASS 82, 0 blocking, 12 non-blocking** (fidelity 21, premises 16, executability 20, budget 11, safety 14).
- It re-ran all 20 S2d1 mutants in a scratch copy of T3: each killed on the planned child and line (R4 at `-count=40`); with the base claim test R2 and R3 survive, so the rider adds coverage. It re-measured 36 premises: 33 matched.
- Findings carried into **E1**: (1) the test column sums to 2,234, not 2,034 → 1.74×, stress S2d ≈920 / S2d′ ≈457, S2d3 ≈262 and S2d6 ≈257 over the hard cap at stress; (2) S2d4 F2 survives as planned (judge-reproduced on the T2 sketch); (3) S2d4 F5 under-specified; (4) S2d5 G6 is not a two-line swap; (5) S2d6 D1 does not compile; (6) R2/R3 worded so they roll back; (7) no `humanMu` mutant; (8) `v4-daemon` leg has no negative control; (9) the "claim test absent from `TOUCHED`" premise is wrong; (10) an unqualified `context_roots_test.go` cite; (11)–(12) disclosed deferrals and the three design concretions.
- **Controller reproduction:** (1) shell arithmetic over the plan's own table: 160+181+178+302+173+359+224+383+274 = 2,234; 2,234 ÷ 1,286 = 1.737; the production column and planned totals re-add exactly. (9) `outside-s2.sh:62` lists `host/store/onboarding_claim_test.go` (added iteration 559, header `:13`).
- **Amendment E1** (in the plan and `.controller_amendments[]`): (a) cost 1.74× and re-estimates before S2d3/S2d6 route, whose a/b splits are the expected route; (b) F2's child asserts the reason text or a `./status.json` 404 case; (c) F5 uses an existing row id; (d) G6's concrete reorder by the executor; (e) D1 replaced by a compiling escaping mutant; (f) R2/R3's binding form is the planner's executed `s2d1p-mutants.json`; (g) a `humanMu` removal mutant killed by S2d4's `retry` under `-race`; (h) a `v4-daemon` negative control, the `TOUCHED` edit void; (i) `host/store/context_roots_test.go`; (j) the three concretions are plan decisions.

**Controller checks:** both artifacts present, `jq -e .` on the JSON, no `MILESTONE_ID`/`auto-parse failed` placeholders (0 each), the plan names the design doc; the slot changed only in the three planned paths; spot-checked `daemon.go:460` (`episodeLauncher`), `:1321–1322` (allowance routes) and `:1350` (`d.operatorRoutes(mux)`) at the base; closing-keyword scan 0 on both commit messages, the PR title and body; secret scan clean (`verdict=clean`, `hits=0`, `control=ok`) on the branch patch, the messages and the PR body.

**Gate 3b:** PR #1108 head `9407676b`, run 50506464781: 4/4 green at attempt 1. `mergeable` read `UNKNOWN` (GitHub still computing) immediately before the merge; merged with `--match-head-commit` as `096b2d21`. Dev CI on the merge `096b2d21`, run 50508044474: 4/4 green at attempt 1. Docs-only change.

**Ruled out:**
- That the driver-env evaluator answer (`reroute opus`) fit this fire. It is computed against the executor lane; in a planning iteration the generator is the planner, so following it would have put an opus judge on an opus plan. The resolver itself, given the real generator, answers `agent-tool sonnet`.
- That E1's findings needed a round-2 planner. None is blocking, none changes the design, and each has a concrete fix the executor or the controller applies at routing time; the cost correction changes no allocation, only the stress margin.
- That the three plan concretions (`onboardingDirs`, `503 OnboardingDisabled`, `d.onboardingRoutes`) are design changes needing Mark: they add no route, flag, schema or CLI surface beyond the design's, implement §6's "disabled in production", and S3/S5 fill or remove them.

**Retro:**
- **The resolver's generator≠judge check assumes the executor generated.** In a plan-only fire it rerouted the judge onto the planner's own model. The workaround (pass the actual generator as `MISSION_EXECUTOR_RESOLVED`) is mechanical; `resolve-role-spawn.sh` is driver-owned, so it is filed as fleet ticket `resolver:evaluator-collision-assumes-executor-generator` (blocking none, `inbox_1797697173303_60db7af4`) and queue row 323a.
- **A plan judge caught arithmetic the planner's own trial could not.** The trial proved the mutants; only re-adding the measured-cost table exposed the 200-line slip. Keep "recompute every total" in the plan-judge directive.
- **A new queue row must not gap the numbering.** The record first filed the ticket as row 337, leaving 324–336 to open PR #1027, and the record PR's host gate went red on `scripts/queue_census.sh` (`numbering gap: expected 1..337, missing 324 … 336`). Renumbered to the suffixed `323a`, which neither gaps the census nor collides with #1027; the census is rc 0 locally. Run `scripts/queue_census.sh --doc design_docs/world-mission.md --control-closed 1 --control-open 79` before pushing any record that adds a row.
- **A 33-minute opus planner held the slot well under the cap**; the bounded-wait wording in the directive kept it from ending on a wait.

**Carried:** row 323a (the fleet ticket above), new this fire. **Addendum (after the record merge):** 568's carried item — row 266's race flake on the record merge `fdf35317` (run 50498047944 attempt 1, job 155814961959, `episode_finish_surface_rig_test.go:410`; attempt 2 green) — was missed in this entry and is now recorded on row 266 by a follow-up PR. Mid-run re-check before the record: `mission_directives.sh --issue 1002` 1 directive (the processed one), 0 new; `mission-world` inbox 0 unread; ledger valid, 134 rows, 0 OPEN.

**Next:** row 269 **S2d1 executor** (the POST decode/kind seam plus E19(b)'s F1–F4 rider, 200 planned, trialled 176). Before it routes: re-pin `world-iter568/run-scratch/outside-s2.sh` to the record merge (copy `run-scratch/probe/`, `bounded.py`, `sketch_count.py`; keep `OLDER_SHA` at `ffb2a018`), add the `named-s2d1` leg with a base negative control and the `v4-daemon` leg with E1(h)'s negative control; use E1(f)'s R2/R3 mutants from `world-iter569/plan-scratch/tools/s2d1p-mutants.json`. The `no-onboarding-caller` allow-one-call, route-literal and `onboardingDirs` checks and the `build-pair` edit land before S2d3. Executor lane per the resolver (codex `gpt-6.2-sol` if in ration). Keep-markers: `world-iter568` (runner) and `world-iter569` (plan trials, judge report). Don't run a judge's mutation sweep beside the full fence.

## 570 — 2026-12-19 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2d · S2d1 LANDED (PR #1111): `decodeOnboardingDraft`, the strict profile draft decoder in new `host/daemon/surface_onboarding_actions.go` (+76), with `TestOnboardingRequest` (`profile-propose json kind input`, +95) and E19(b)'s F1–F4 rider on `TestOnboardingClaim/reconnect` (+9 −2), 182 of 200 planned, **S2d at 182 of 1,000**; executor codex `gpt-6.2-sol`; judge Agent `sonnet` r1 PASS 93, 0 blocking → amendment E2; row 323a resolved by the fleet [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a's draft route now has its decoder: a closed body for `profile-propose` becomes a typed, re-encoded draft with a lexical checkout and project check, and every other kind is refused until S2d2. Nothing calls it yet; the route, the off switch and the store write arrive in S2d3.

**Pick.** Row 269 S2d1 executor, 569's **Next**, P1 in Mark's holiday reorder, first in the 2026-12-15 directive order (row 269 → row 273 S2h → 308 → 300).

- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 0 OPEN (`mission_decisions.sh --check`: valid, 134 rows).
- **Gate 0:**
  - Stamped first. `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 holds 1 allowlisted directive, already processed (id `IC_kwDOThhN288AAAABzJjpCg`). 0 are new.
  - Step 6a: rc 0, 0 crash notices and 0 transcript notices since the watermark (single-watermark DEGRADED read, as at 543–569).
  - Inbox: `mission-world` 1 unread, a `harness-resolved` reply from `mission-fleet` (`inbox_1797703493038_d85c0362`) for signature `resolver:evaluator-collision-assumes-executor-generator`: fixed in #2845 (squash `4327f064d`), `resolve-role-spawn.sh evaluator --generator <role>`. Row 323a is unparked and marked RESOLVED in this record; the message is acked after the record lands.
  - Skill: the resolved symlink equals the driver checkout's `origin/dev` on SKILL.md and 12 of 13 resource files (per-file `cmp`); `gate-3-route.md` differed in one section (the resolver's spawn pattern) because the main checkout predates #2845. The `origin/dev` version was followed: run `resolve-role-spawn.sh evaluator`, with `--generator` when judging a non-executor's work.
  - Not a rotation week (#1002, week of 2026-12-14; a Saturday fire).
- **Gate 1:** origin/dev `b0592789` (569's record addendum merge); local `dev` is 20 behind with a modified `world-mission-status-archive.md`, so state was read from origin and all work ran in slots (no reconcile). Open PRs from the account: #1028 and #1027 (attended website branches), neither touching `host/` or the S2d plan.
- **Orphan traces:** none. No branch, PR or commit named S2d1 existed (`git log origin/dev --grep S2d1`: plan commits only).
- **Base drift since the plan's base `fdf35317`:** only attended #1107 touched Go (`host/daemon/surface_app_agentq.go`, `surface_app_runs.go` and its test; 45 added lines with no `Background`, `WithoutCancel`, `exec.` or `context.` hit). Every S2d1-scope file is byte-identical at both bases.

**Routing evidence:**
- **Bases.**
  - Gate 1 base `b0592789c6700034b23dc919f20e3652ddd48c7f`@2026-12-19T18:09:11Z, unchanged at the slot acquire (`snap` = `last gate1`). Exec slot `exec-1` on branch `sprint/world-iter570-row269-s2d1`; base slot `base-1` detached at the same SHA; judge slot `judge-1` at the sprint commit `8bad74e6`.
  - Gate 3b targets: PR head `e27cf56944ed6ccc76fa52aff978f9dc7bca1da9`, then merge ``133215f321af79c91557aee40cda99f747c44a74``.
  - Gate 4 base=`133215f321af79c91557aee40cda99f747c44a74`@2026-12-19T18:57:38Z (record slot `record-1`, branch `record/world-iter570`).
- **Resolver (pin `4327f064d`):** `resolve-role-spawn.sh executor` → `recipe codex:gpt-6.2-sol declared:provider-pin`; `resolve-role-spawn.sh evaluator` and `… evaluator --generator executor` → `agent-tool sonnet declared:alias-pin`. `MISSION_OVER_RATION` = `openrouter` only, so codex was in ration (`ailang mission quota --bucket codex`: 26.0% of 80.0% used on the 7-day window). No designer or planner was due.
- **Executor:** codex `gpt-6.2-sol` through the lane recipe: probe rc 0 (`ok`); directive `world-iter570/exec-scratch/directive-run1.md` (12 KB, delivery asserted ≥200 B); `--sandbox workspace-write` with `--add-dir` on the shared GOCACHE and GOMODCACHE; stdin `/dev/null`; 1,800 s cap; **rc 0, 561 s, not capped**; final message `codex_last_run1.txt` ending `STATUS: DONE`. Reference inputs staged in the slot's `.snap/ref/`: the planner's trial patch, `s2d1p-mutants.json`, `mut.py`, `bounded.py` and the Executor G script. The executor reported one deviation: it applied the trial patch with `git apply` (working tree only, no index).
- **Evaluator:** `Agent(subagent_type="general-purpose", model="sonnet")`, prompt opening `MISSION-ROLE: evaluator`, directive in `world-iter570/judge-scratch/directive-r1.md`, slot `judge-1` at `8bad74e6`, foreground; 286 s, 18 tool uses, 66,694 tokens. Report `judge-scratch/REPORT-r1.md`; all mutation in `judge-scratch/T` (41 mutant logs); the slot clean afterwards apart from the gate script's untracked `.snap/`. The directive named provenance (the planner's trial, the executor's report as claims) and carried no candidate finding of the controller's.
- **Judge independence:** cross-vendor. The executor was OpenAI codex; the production file and the rider it delivered are the Anthropic opus planner's trial byte for byte; the judge is Anthropic sonnet, a different model from both.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor codex `gpt-6.2-sol` (ChatGPT subscription; tok: not reported by the run log) · evaluator Agent `sonnet` 66,694 (subscription).
- **Metered:** $0.00 of the $5 budget.
- **Operator's standing request met.** The executor resolved to the codex recipe and ran through it (the Agent tool is not a valid path for a `recipe` role). The evaluator was spawned with the Agent tool as `sonnet`, in its own worktree and a fresh context. No role failed to spawn.

**What landed (PR #1111; commits `8bad74e6` code, `e27cf569` plan result + E2; merge `133215f3`):**
- **`host/daemon/surface_onboarding_actions.go` (new, +76):** `errOnboardingKind`, `errOnboardingInput`, `onboardingDraftBody`, `onboardingProfileInput`, `onboardingDraft`, `badOnboardingInput`, `decodeOnboardingDraft`. Strict top-level and input decode through `approval.DecodeOperatorObject` (UTF-8, NUL, unknown key, duplicate key, trailing data), `store.ValidOperatorOperationID`, `verbs.EpisodeIDPattern`, `path.IsAbs` and `path.Clean` stability, an encoded-NUL refusal, target `<project>.proposed.json`, input = `json.Marshal` of the typed struct.
- **`host/daemon/surface_onboarding_actions_test.go` (new, +95):** `TestOnboardingRequest/{profile-propose,json,kind,input}`, with a second project, a nested case alias, a short kind alias and a digit-leading project beyond the trial.
- **`host/store/onboarding_claim_test.go` (+9 −2):** F1 `target` refuses a raw SQLite error before the typed-conflict check (`:900`); F2 `cap`'s target-retained refusal compares `k.dump` (`:944`); F3 last use stays 1010 after the reconfirm (`:380`); F4 `duel`'s cancel branch requires `terminal_at` 1011 (`:997`).
- **S2d plan:** "S2d1 result, judge r1 and amendment E2" and `.controller_amendments[]` E2.

**Runner** (`world-iter570/run-scratch/outside-s2.sh`, sha256 `998b468c3cd859d1b10f600fca9e40b53344ef6b151c6fd00cadf340b4e41c41`, 1,010 lines; copied from `world-iter568/run-scratch/` with `probe/`, `bounded.py`, `sketch_count.py`): `BASE_SHA` → `b0592789`, `S` → iteration 570, `OLDER_SHA` kept at `ffb2a018`; new legs `named-s2d1` (`named-s2c9` + `named-s2d1-daemon` with the four children), `v4-daemon` (V19's 23 tests) and `v4-daemon-negctl` (the same plus one absent name, E1(h)).
- **Base negative control** at `b0592789`: `named-s2d1-daemon` rc 3 with exactly the five new names missing; store 490, authority 38, preview, sketch 186/186 and approval green; `v4-daemon` rc 0 (68 PASS lines); `v4-daemon-negctl` rc 3 naming only the absent name.
- **Directive gate list baselined** (codex false-green (4)): the S2d1 `executor_fence` on `base-1` — only the gofmt line (absent files) and `onboarding_gate TestOnboardingRequest` (`false`) red.

**Controller checks (outside the sandbox, at `8bad74e6`):**
- Scope: `git status` exactly the three files; numstat 76 + 95 + 11 = 182. sha256 of the production file and the rider equal the trial's (`176300df…`, `18be26e5…`); the test file differs (`ed92d93a…` vs `a567fa3a…`).
- Executor fence, line by line: every line rc 0 (gofmt, vet, linux vet, compile, seven `onboarding_gate`s `true`, `-race -count=3` reconnect, `-race -count=10` `TestOnboardingRequest`).
- Commit fence (`named-s2d1` + Gc + `v4-daemon`): all 21 legs rc 0, including `named-s2d1-daemon` (5 PASS), `race` (478), `no-onboarding-caller`, `build-pair`, `no-exec-site`, `no-mint-judge`, `lawratchet`, `semantic-share`.
- Secret scan clean (`verdict=clean`, `hits=0`, `control=ok`) on the branch patch, both commit messages and the PR body; closing-keyword scan 0 on each (its positive control fired).

**Judge r1 (Agent `sonnet`): PASS 93, 0 blocking, 3 non-blocking** (fidelity 24/25, non-vacuity 29/30, test quality 19/20, scope 15/15, safety 6/10).
- It re-ran the fence (rc 0), all 19 JSON mutants, the plan-table M4 and C1: each killed on its own child line. The JSON's M4 form does not compile and earned nothing. Against the base claim test, R2, R3 and R4 survive and R1 is killed at `:896`. Of its 12 diff-anchored mutants, 11 were killed and one (an empty-checkout `IsAbs` bypass) survives as equivalent, because `path.Clean("")` is `"."`.
- Findings: (1) `EpisodeIDPattern`'s `{0,63}` bound has no 64/65-character case; (2) on the NUL path the decoder returns a populated draft with the error (`surface_onboarding_actions.go:75`); (3) the equivalent survivor.
- **Controller reproduction:** (1) `host/verbs/operator.go:48` reads `` `^[a-z0-9][a-z0-9-]{0,63}$` ``, and no test value has 64 or more characters. (2) `:75` returns `onboardingDraft{Kind: body.Kind, …}, err`. Both are real, and neither is blocking: the bound lives in `verbs`, and S2d3's handler refuses on `err` before using the draft (plan decision 7, step 2).
- **Amendment E2**, binding on S2d2: (a) the zero draft with every error, and `obRefused` asserts it; (b) `input` gains a 64-character project (admitted) and a 65-character project (refused).

**Gate 3b:** PR #1111 head `e27cf569`, run 50524955250: 4/4 green at attempt 1 (`ailang-code verify gate`, `go real AILANG binary gate`, `go host build + test gate`, `go race gate`). `mergeable` MERGEABLE/CLEAN re-read on `e27cf569` immediately before the merge; merged with `--match-head-commit` as `133215f3`. Dev CI on the merge `133215f3`, run 50526683416: 4/4 green at attempt 1. LANDED.

**Ruled out:**
- That the JSON's M4 compile error was a test gap. It is an instrument defect in the mutant spec: `→ false` removes the file's only `verbs` use. The plan-table form `… && false` compiles and is killed on `input` `:92` (executor, judge).
- That E2 needed a round-2 executor. Neither finding is blocking, and each is a two- or three-line change that sits with S2d2's own diff.
- That #1107 moved anything S2d1 depends on. Every scope file and every cited base line is byte-identical at `fdf35317` and `b0592789`, and the runner's census legs are green.

**Retro:**
- **My own fence splitter broke the one compound line in the fence.** Running each `;`-separated line in its own `$( … )` subshell lost `f=$(gofmt -l …)` before `test -z "$f"`, so at the base gofmt failed (rc 2, absent files) and the next line still read rc 0. Caught by reading the base output line by line, and fixed by rewriting the pair as one `test -z "$(gofmt -l … 2>&1)"`. The executor and the judge ran the fence whole (`eval "$fence"`), so neither depended on it.
- **A machine-readable mutant spec needs the same compile check as a test.** The planner's `s2d1p-mutants.json` M4 does not compile, though the plan table's M4 does, and both the executor and the judge had to find that out. `mut.py` already labels COMPILE-ERROR, so a plan's mutant JSON can be compile-checked at plan time.
- **A trialled checkpoint mostly re-verifies the plan.** The production code and the rider are the planner's trial byte for byte. The independent value came from the executor's extra witnesses and from the judge's own diff-anchored mutants, so future trialled checkpoints should keep asking both for those.
- **The codex lane ran cleanly** now that it is back in ration: 561 s, no sandbox denial (S2d1's tests open no socket), and the controller re-ran every gate outside the sandbox.

**Carried:** row 323a RESOLVED (fleet #2845). Mid-run re-check before the record: `mission_directives.sh --issue 1002` 1 directive (the processed one), 0 new; `mission-world` inbox 1 unread (the `harness-resolved` reply, acked after this record merges); ledger valid, 134 rows, 0 OPEN.

**Next:** row 269 **S2d2 executor**: preset draft input, the status projection and the refusal map, plus E2(a)–(b). It is planned at 193. First re-estimate it at 1.74× for tests per E1(a), and take the pre-declared S2d2a (preset) / S2d2b (projection and refusal map) split if the estimate is over 225. Before it routes, add a `named-s2d2` leg to `world-iter570/run-scratch/outside-s2.sh` with a base negative control naming exactly S2d2's new children. Use `verbs.MaxPresetName`, not a literal `51`. Executor lane per the resolver. Keep-markers: `world-iter570` (runner) and `world-iter569` (plan trials). Never run a judge's mutation sweep beside the full fence.

## 571 — 2026-12-19 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2d · S2d2a LANDED (PR #1114): `preset-create` draft input in `decodeOnboardingDraft` plus amendment E2 (zero draft on every error; 64/65-character projects), +37 −1 production and +52 −5 tests = 95, **S2d at 277 of 1,000**; S2d2 split at its E1(a) re-estimate; executor codex `gpt-6.2-sol`; judge Agent `sonnet` r1 PASS 95, 0 blocking, its M7 a compile error counted as a kill (controller-reproduced as a real kill) → amendment E3 [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a's draft decoder now covers both onboarding kinds. A closed `preset-create` body becomes a typed, re-encoded draft targeting `<name>.json`, and a refused body can no longer hand a caller a target or input. Nothing calls the decoder yet. The status projection and refusal map are S2d2b. The route, the off switch and the store write arrive in S2d3.

**Pick.** Row 269 S2d2 executor, 570's **Next**. It is P1 in Mark's holiday reorder and first in the 2026-12-15 directive order (row 269 → row 273 S2h → 308 → 300).

- **Clause map:** 1.0 clauses 1–7 are MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Re-estimate (E1(a)) and split:**
  - S2d2 was planned at 193 (86 production, 107 tests). With tests at 1.74× (89 raw → 155), plus E2's ≈10 lines, it comes to ≈250, over 225.
  - So it routed as the pre-declared **S2d2a**: preset input plus E2, re-estimated at ≈119 (39 production, 80 tests).
  - **S2d2b** (projection and refusal map) is the next run.
- **Ledger:** 0 OPEN.
- **Gate 0:**
  - Stamped first. `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 holds 1 allowlisted directive, already processed (id `IC_kwDOThhN288AAAABzJjpCg`); 0 are new.
  - Step 6a: rc 0, with 0 crash notices and 0 transcript notices since the watermark (single-watermark DEGRADED read, as at 543–570).
  - Inbox `mission-world`: 0 unread.
  - Skill: the resolved symlink equals the driver's `origin/dev` on SKILL.md and on 12 of 13 resource files (per-file `cmp`). `gate-3-route.md` differs because the main ailang checkout is 85 behind. The `origin/dev` copy was followed.
  - Not a rotation week (#1002, week of 2026-12-14; a Saturday fire).
- **Gate 1:**
  - origin/dev is `f5487feb`: #1113, a `world-ui-polish` scheduler episode touching only `host/surfacepage/app/app.css` (+19 −1) and `app.js` (+1 −1), on top of 570's record merge `a5dbca96`.
  - Dev CI on `f5487feb`: 4/4 success.
  - Local `dev` is 21 behind with unrelated attended edits, so state was read from origin and all work ran in slots.
  - Open PRs from the account: #1028 and #1027 (attended website branches). Neither touches `host/` or the S2d plan.
- **Orphan traces:** none. `git log origin/dev --grep S2d2` shows only plan and record mentions. Slots `exec-1` and `record-1` held 570's merged branches.
- **Base drift since 570's base `b0592789`:** S2d1 itself plus #1113 (CSS/JS only). Both S2d2a files are byte-identical at `a5dbca96` and `f5487feb`.

**Routing evidence:**
- **Bases.**
  - Gate 1 base `f5487febc175ffd3045acf1f535a0879dce5e07a`@2026-12-19T20:09:04Z. It was unchanged at the slot acquire (`mission-base.sh record acquire` → the same SHA at 20:10:24Z).
  - Slots: exec `exec-1` on branch `sprint/world-iter571-row269-s2d2a`; base `base-1` detached at the same SHA; judge `judge-1` at the sprint commit `f1b60c44`.
  - Gate 3b targets: PR head `7e59b8ae955507327e3c2f565fd9cf74ed61dc8f`, then merge `1a8e09b49fdb64eb4d1d16d7c0357ec683c52a57`.
- **Resolver (driver pin `d9919b388`):**
  - `resolve-role-spawn.sh executor` → `recipe codex:gpt-6.2-sol declared:provider-pin`.
  - `resolve-role-spawn.sh evaluator` and `… evaluator --generator executor` → `agent-tool sonnet declared:alias-pin`.
  - `MISSION_OVER_RATION` = `openrouter` only, so codex was in ration (`ailang mission quota --bucket codex`: 26.0% of 80.0% used on the 7-day window).
  - No designer or planner was due.
- **Executor:** codex `gpt-6.2-sol` through the lane recipe.
  - Probe rc 0 (`ok`). Directive `world-iter571/exec-scratch/directive-run1.md`, about 14 KB, with delivery asserted ≥200 B.
  - `--sandbox workspace-write` with `--add-dir` on the shared GOCACHE and GOMODCACHE; stdin `/dev/null`; 1,800 s cap.
  - Result: **rc 0, 439 s, not capped**. The final message `codex_last_run1.txt` ends `STATUS: DONE`.
  - Reference inputs staged in the slot's `.snap/ref/`: the planner's iteration-569 full-decoder trial files (`plan-scratch/T`), `mut.py`, `bounded.py`, and an 11-name Executor G (`world-iter571/exec-scratch/g.sh`). The JSON has no S2d2a milestone, so `names` is S2d1's ten plus `preset-create`, and the fence is S2d2's, byte-identical to S2d1's.
- **Evaluator:** `Agent(subagent_type="general-purpose", model="sonnet")`, prompt opening `MISSION-ROLE: evaluator`.
  - Directive `world-iter571/judge-scratch/directive-r1.md`; slot `judge-1` at `f1b60c44`; run in the foreground.
  - 219 s, 11 tool uses, 60,472 tokens.
  - Report `judge-scratch/REPORT-r1.md`; mutation log `judge-scratch/mut1.out`. Afterwards the slot was clean apart from the gate script's untracked `.snap/`.
  - The directive named provenance (the planner's trial and the executor's report, both as claims) and carried no candidate finding from the controller.
- **Judge independence:** cross-vendor. The executor was OpenAI codex. The production code follows the Anthropic opus planner's trial, except for `verbs.MaxPresetName` and E2(a). The judge was Anthropic sonnet.
- **Token use:**
  - controller `claude-opus-5-5`: not reported;
  - executor codex `gpt-6.2-sol`: 97,046 (`tokens used`, run log);
  - evaluator Agent `sonnet`: 60,472.
- **Metered:** $0.00 of the $5 budget.
- **Operator's standing request met.** The executor resolved to the codex recipe and ran through it; the Agent tool is not a valid path for a `recipe` role. The evaluator was spawned with the Agent tool as `sonnet`, in its own worktree and a fresh context. No role failed to spawn.

**What landed (PR #1114; commits `f1b60c44` code and `7e59b8ae` plan result + E3; merge `1a8e09b49fdb64eb4d1d16d7c0357ec683c52a57`):**
- **`host/daemon/surface_onboarding_actions.go` (+37 −1):**
  - adds `onboardingPresetInput` (nine closed keys in declared order);
  - adds the `preset-create` arm, using `verbs.MaxPresetName`;
  - the error path returns `onboardingDraft{}` (E2(a)).
- **`host/daemon/surface_onboarding_actions_test.go` (+52 −5):**
  - `obPreset` and `obPresetWith`;
  - `obRefused` asserts the zero draft;
  - new child `preset-create`: the full draft, six accepted controls each checking its exact re-encoded bytes (one is a 51-byte name built from `verbs.MaxPresetName`), and omitted optional members encoded empty;
  - `json`: an unknown preset key, and a preset `se_tools` type error with the zero draft asserted;
  - `kind` drops `preset-create`;
  - `input`: the 64-character project admitted (`:116–118`), the 65-character project refused (`:120`), and ten preset field refusals.

  Every S2d1 witness is kept.
- **S2d plan:** "S2d2a result, judge r1 and amendment E3", plus `.controller_amendments[]` E3.

**Runner** (`world-iter571/run-scratch/outside-s2.sh`, 1,012 lines, copied from `world-iter570/run-scratch/` with `probe/`, `bounded.py` and `sketch_count.py`):
- `BASE_SHA` → `f5487feb`; `S` → iteration 571; `OLDER_SHA` stays `ffb2a018`.
- `named-s2d1|named-s2d2a` share one body. The daemon child list adds `preset-create` when the leg is `named-s2d2a`.
- **Base negative control** at `f5487feb`: `named-s2d2a-daemon` gave `.rc` 3, with exactly `TestOnboardingRequest/preset-create` reported missing. Store 490, authority 38, preview, sketch 186/186 and daemon 5 were green. The predecessor `named-s2d1` gave all `.rc` 0.

**Controller checks (outside the sandbox, at `f1b60c44`):**
- **Scope:** `git status` showed exactly the two files. Numstat 37/1 + 52/5 = 95. sha256 of the two files equal the executor's `.snap/S2d2a` copies (`f50b11bf…`, `068e4fff…`).
- **Executor fence, line by line (11 names):** every line rc 0. That covers gofmt, vet, linux vet, compile, seven `onboarding_gate`s returning `true`, the `-race -count=3` reconnect run and the `-race -count=10` `TestOnboardingRequest` run.
- **Commit fence** (`named-s2d2a` + Gc + `v4-daemon`): all 27 `.rc` files are 0, including `named-s2d2a-daemon` (6 PASS), `race` (478), `v4-daemon` (68), `no-onboarding-caller`, `build-pair`, `no-exec-site`, `no-mint-judge`, `lawratchet` and `semantic-share`.
- **Scans:** the secret scan was clean (`verdict=clean`, `hits=0`, `control=ok`) on the branch patch, both commit messages and the PR body. The closing-keyword scan found 0 in each; its positive control fired.

**Judge r1 (Agent `sonnet`): PASS 95, 0 blocking, 2 non-blocking** (fidelity 29, verification 30, test quality 18, scope 10, safety 8).
- It re-ran the fence (rc 0) and M7–M18.
- It ran E2(a) populated-draft mutants on the preset path (`:139`) and on the final return (`:132`). The preset mutant survives the base `obRefused`.
- It ran both E2(b) halves (`:118`, `:120`).
- It ran nine diff-anchored mutants of its own: a dropped `model` or `profile` key, the `agy` literal, the `se_tools` tag, `omitempty` on `Model`, a `Model`/`Mode` swap, the profile gate, the `se-tools` literal, and a server-side `remote` default. All were killed on their own child lines.
- Findings: (1) the preset `profile` has no 65-character witness; (2) NUL is witnessed only through the profile checkout.
- **Controller reproduction:**
  - **(a) The judge's M7 is a miscount.** `judge-scratch/mut1.out` reads `== M7 control_rc=0 mut_rc=1 json` / `COMPILE/OTHER: … [build failed]` / `undefined: approval.Unmarshal`, yet the report lists M7 as killed at `:101`. The controller re-ran M7 in a copy of `f1b60c44` (`ctl-scratch/m7.sh`):
    - the control passed;
    - the mutant compiles and fails only `json`, at `:101` (`"protocol":"acp"` accepted), with the other four children passing;
    - the file was restored (sha256 equal) and passed again.

    M7 is killed, as the executor reported, but the judge's line was not evidence. Every other judge kill line was read in its log.
  - **(b) Both findings are real.** `grep -n 'u0000'` finds only `:130` (the profile checkout). No preset `profile` case has 64 or more characters. Neither is blocking: the NUL check is shared and runs after encoding, and the profile shares `EpisodeIDPattern` with `project`, whose boundary E2(b) witnesses.
- **Amendment E3**, binding on S2d2b:
  - (a) re-estimate at 1.74× (≈138);
  - (b) a preset NUL case in `model` (the free-text field with no lexical filter), plus a 65-character preset `profile`;
  - (c) judge directives require per-mutant compile status, and a `COMPILE-ERROR` never counts as a kill.

**Gate 3b:**
- PR #1114 head `7e59b8ae`: run 50535900604, 4/4 green at attempt 1 (`ailang-code verify gate`, `go real AILANG binary gate`, `go host build + test gate`, `go race gate`).
- `mergeable` was re-read on `7e59b8ae` immediately before the merge, and the PR was merged with `--match-head-commit` as `1a8e09b4`.
- Dev CI on the merge: run 50537953844: 2/4 at attempt 1. `go host build + test gate` was red on row 247's `TestMarketingCaptureFakeChromeSixShots/version-changed` (`capture_test.go:410`, the 120 s deadline), and `go race gate` was red on row 259's `TestSeedRestartIgnoresASurvivingOldCopy/survivor` (`exec_seed_test.go:656`). Both packages have 0 lines in this diff, and the merge tree is byte-identical to the 4/4-green PR head (`git diff 7e59b8ae 1a8e09b4` is empty). `rerun --failed` → attempt 2 4/4 green. Both instances are recorded on their rows.
- LANDED.

**Ruled out:**
- That S2d2 fit one run. At E1(a)'s 1.74×, S2d2 plus E2 is ≈250, over the 225 plan line. The plan's declared split point held: S2d2a came in at 95.
- That #1113 moved anything S2d2a depends on. It is CSS and JS under `host/surfacepage/app/`. Both S2d2a files are byte-identical at `a5dbca96` and `f5487feb`, and the runner's census legs are green.
- That the dev reds on the merge were S2d2a's. The merge tree equals the green PR head, both failing packages (`scripts/marketingcheck`, `host/broker`) have 0 lines in the diff, each failure is a recorded flake row's own subtest, line and message, and the re-run was 4/4 green. The `WARNING: DATA RACE` blocks in both logs are the race gate's deliberate positive control (`design_docs/verification/w-race-gate-blindspot/racecontrol/main.go:16`), not a finding.
- That a judge PASS with every kill listed means every kill was measured. The judge's M7 was a compile error (finding (a) above).

**Retro:**
- **A judge's kill list is a claim until its raw log agrees.** In 11 tool calls the judge batched 30+ mutants into one script whose own output labelled M7 `COMPILE/OTHER`. Its summary still credited M7 as killed at the executor's line. The verdict survives because the controller reproduced the real kill. But without reading `mut1.out`, a compile error would have been banked as non-vacuity evidence, which is exactly what the Checkpoints preamble forbids. E3(c) puts the compile status in the judge's required output.
- **The 1.74× factor did its job.** At the 1.2× the plan was written with, S2d2 would have been routed whole (≈193 + E2). At 1.74× the declared split was taken before routing, and S2d2a came in under its re-estimate (95 against ≈119). Using the trial's tests as reference made them cheaper than the factor assumed.
- **Codex ran cleanly a second time** (439 s, no sandbox denial). The controller re-ran every gate outside the sandbox.

**Carried:**
- Mid-run re-check before the record: `mission_directives.sh --issue 1002` shows 1 directive (the processed one), 0 new; `mission-world` inbox has 0 unread; the ledger has 0 OPEN.

**Next:** row 269 **S2d2b executor**. It covers:
- the status projection (`onboardingStatus`, `onboardingStatusFor`);
- the refusal map (`onboardingError`);
- children `projection` and `errors`, with mutants S1–S4 and E1–E4;
- E3(b): a preset NUL case in `model` and a 65-character preset `profile`.

Before it routes:
- Re-estimate it at 1.74× (≈138).
- Add a `named-s2d2b` leg to `world-iter571/run-scratch/outside-s2.sh`, with a base negative control naming exactly `projection` and `errors`.
- Put E3(c) in the judge directive.

Executor lane per the resolver. Keep-markers: `world-iter571` (runner) and `world-iter569` (plan trials). Never run a judge's mutation sweep beside the full fence.

## 572 — 2026-12-19 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2d · S2d2b LANDED (PR #1116): the onboarding status projection (`onboardingStatus`, `onboardingStatusFor`) and refusal map (`onboardingError`) with `const onboardingPath`, plus amendment E3(b), +56 production and +88 tests = 144, **S2d at 421 of 1,000**; executor codex `gpt-6.2-sol`; judge Agent `sonnet` r1 PASS 96, 0 blocking, 49 compiled mutants killed and 1 compile error not counted → amendment E4; runner `families()` now covers the S2d legs [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a's draft side is now complete at the function level: a decoded draft, the status projection a caller returns, and the refusal map a caller writes. Nothing calls them yet. S2d3 adds the route, the production-off switch and the store write.

**Pick.** Row 269 S2d2b executor, 571's **Next**. It is P1 in Mark's holiday reorder and first in the 2026-12-15 directive order (row 269 → row 273 S2h → 308 → 300).

- **Clause map:** 1.0 clauses 1–7 are MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Re-estimate (E3(a)):** planned ≈101, ≈138 with tests at 1.74×, under 225. It routed whole.
- **Ledger:** 0 OPEN (`mission_decisions.sh --open` printed nothing, rc 0).
- **Gate 0:**
  - Stamped first. `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 holds 1 allowlisted directive, already processed (id `IC_kwDOThhN288AAAABzJjpCg`); 0 are new.
  - Step 6a: rc 0, with 0 crash notices and 0 transcript notices since the watermark (single-watermark DEGRADED read, as at 543–571).
  - Inbox `mission-world`: 0 unread.
  - Skill: the resolved symlink equals the driver's `origin/dev` on SKILL.md and on 12 of 13 resource files (per-file `cmp`). `gate-3-route.md` differs (the main ailang checkout is 86 behind); the `origin/dev` copy was followed.
  - Not a rotation week (#1002, week of 2026-12-14; a Saturday fire).
- **Gate 1:**
  - origin/dev is `12f55eca`, 571's record merge. Dev CI on it: 4/4 check-runs, none not-green.
  - Local `dev` is 31 behind with unrelated attended edits, so state was read from origin and all work ran in slots.
  - Open PRs from the account: #1028 and #1027 (attended website branches). Neither touches `host/` or the S2d plan.
- **Orphan traces:** none. `git log origin/dev --grep S2d2b` shows only plan and record mentions; slots `exec-1` and `record-1` held 571's merged branches.
- **Base drift since 571's base `f5487feb`:** S2d2a itself and 571's record. Both S2d2b files are byte-identical at `1a8e09b4` and `12f55eca`.

**Routing evidence:**
- **Bases.**
  - Gate 1 base `12f55eca5fd36010c3e65e243b709dbde2ad7b1b`@2026-12-19T22:09:01Z. Slots acquired at the same SHA: exec `exec-1` on branch `sprint/world-iter572-row269-s2d2b`; base `base-1` detached; judge `judge-1` at the sprint commit `5b8b709f`.
  - Gate 3b targets: PR head `522a733216a7a6a67c342de18702c21eb194a5bf`, then merge `95affad791ea0f0840126715ed19147ecda6a13a`.
- **Resolver (driver pin `d9919b388`):**
  - `resolve-role-spawn.sh executor` → `recipe codex:gpt-6.2-sol declared:provider-pin`.
  - `resolve-role-spawn.sh evaluator` and `… evaluator --generator executor` → `agent-tool sonnet declared:alias-pin`.
  - `MISSION_OVER_RATION` = `openrouter` only, so codex was in ration (`ailang mission quota --bucket codex`: 0.0% used on the 7-day window).
  - No designer or planner was due.
- **Executor:** codex `gpt-6.2-sol` through the lane recipe.
  - Probe rc 0 (`ok`). Directive `world-iter572/exec-scratch/directive-run1.md`, 15,132 B, with delivery asserted ≥200 B.
  - `--sandbox workspace-write` with `--add-dir` on the shared GOCACHE and GOMODCACHE; stdin `/dev/null`; 1,800 s cap.
  - Result: **rc 0, 575 s, not capped**. The final message `codex_last_run1.txt` (29,879 B) ends `STATUS: DONE`.
  - Reference inputs staged in the slot's `.snap/ref/`: the planner's iteration-569 HTTP sketch (`plan-scratch/T2`) as reference only, `mut.py`, `bounded.py`, and a 13-name Executor G (`world-iter572/exec-scratch/g.sh`: S2d1's ten families plus `preset-create`, `projection` and `errors`; the fence is S2d2's).
- **Evaluator:** `Agent(subagent_type="general-purpose", model="sonnet")`, prompt opening `MISSION-ROLE: evaluator`.
  - Directive `world-iter572/judge-scratch/directive-r1.md` (carries E3(c): a build line per mutant, COMPILE-ERROR never a kill); slot `judge-1` at `5b8b709f`; run in the foreground.
  - 270 s, 13 tool uses, 71,256 tokens.
  - Report `judge-scratch/REPORT-r1.md`; mutation log `judge-scratch/mut1.out`.
  - The directive named provenance (the planner's sketch and the executor's report, both as claims) and carried no candidate finding from the controller.
- **Judge independence:** cross-vendor. The executor was OpenAI codex; the judge was Anthropic sonnet.
- **Token use:**
  - controller `claude-opus-5-5`: not reported;
  - executor codex `gpt-6.2-sol`: 117,028 (`tokens used`, run log);
  - evaluator Agent `sonnet`: 71,256.
- **Metered:** $0.00 of the $5 budget.
- **Operator's standing request met.** The executor resolved to the codex recipe and ran through it; the Agent tool is not a valid path for a `recipe` role. The evaluator was spawned with the Agent tool as `sonnet`, in its own worktree and a fresh context. No role failed to spawn.

**What landed (PR #1116; commits `5b8b709f` code and `522a7332` plan result + E4; merge `95affad791ea0f0840126715ed19147ecda6a13a`):**
- **`host/daemon/surface_onboarding_actions.go` (+56):**
  - `const onboardingPath = "/surface/onboarding-actions"`, moved forward from S2d3 because the projection needs it; it is the only production occurrence of the literal;
  - `onboardingStatus` (twelve fields in decision 9's order) and `onboardingStatusFor`: an exact switch over the schema's ten states, then the id and kind check, then `href` and `statusHref`;
  - `onboardingError`: decision 8's seven classes in V4's `operatorError` order, every refusal through `writeApprovalRefusal`.
- **`host/daemon/surface_onboarding_actions_test.go` (+88):**
  - new child `projection`: all ten states for both kinds with exact links; the exact JSON of a full, a draft and an unavailable projection; seven unavailable cases;
  - new child `errors`: the seven classes through `httptest.NewRecorder` with wrapped errors, each checking status, class, a non-empty reason, `no-store`, `nosniff`, and `Retry-After` exactly `1` on Busy only;
  - `input` (E3(b)): a 64-character preset profile admitted (`:122–124`), a 65-character one refused (`:125`), and a preset NUL in `model` refused (`:126`).

  Every S2d2a witness is kept (−0).
- **S2d plan:** "S2d2b result, judge r1 and amendment E4", plus `.controller_amendments[]` E4.

**Runner** (`world-iter572/run-scratch/outside-s2.sh`, 1,013 lines, copied from `world-iter571/run-scratch/` with `probe/`, `bounded.py` and `sketch_count.py`):
- `BASE_SHA` → `12f55eca`; `S` → iteration 572; `OLDER_SHA` stays `ffb2a018`.
- `named-s2d1|named-s2d2a|named-s2d2b` share one body. The daemon child list adds `preset-create projection errors` when the leg is `named-s2d2b`.
- **`families()` fixed:** its case list had no `named-s2d*` arm, so since iteration 570 the S2d legs had checked only the `envelope` proof family instead of all eight. It now covers `named-s2d*`, and all eight pass at the base and at the sprint commit.
- **Base negative control** at `12f55eca`: `named-s2d2b-daemon` gave `.rc` 3, with exactly `TestOnboardingRequest/projection` and `/errors` reported missing. Store 490, authority 38, preview, sketch 186/186 and daemon 6 were green. The predecessor `named-s2d2a` gave all `.rc` 0.

**Controller checks (outside the sandbox, at `5b8b709f`):**
- **Scope:** `git status` showed exactly the two files. Numstat 56/0 + 88/0 = 144. sha256 of the two files equal the executor's `.snap/S2d2b` copies (`934af3c8…`, `ea77f07e…`).
- **Executor fence, line by line (13 names):** every line rc 0, including seven `onboarding_gate`s returning `true` and both race runs. At the base only `TestOnboardingRequest` was `false`, as expected.
- **Directive gate list baselined on the base** before routing: the fence as above, `go build ./...` rc 0, and the route-literal grep 0 hits (control `surface/operator-actions` in 13 files).
- **Commit fence** (`named-s2d2b` + Gc + `v4-daemon`): all 27 `.rc` files are 0, including `named-s2d2b-daemon` (8 PASS), `race` (478), `v4-daemon` (68), `no-onboarding-caller`, `build-pair`, `no-exec-site`, `no-mint-judge`, `lawratchet` and `semantic-share`.
- **Scans:** the secret scan was clean (`verdict=clean`, `hits=0`, `control=ok`) on the branch patch, both commit messages and the PR body. The closing-keyword scan found 0 in each; its positive control fired.

**Judge r1 (Agent `sonnet`): PASS 96, 0 blocking, 2 non-blocking** (fidelity 29, verification 30, test quality 18, scope 10, safety 9).
- It re-ran the fence (rc 0) and ran 50 mutants: the plan's S1–S4 and E1–E4, four E3(b) mutants (a NUL check that skips the preset, `{0,64}` and `{0,62}` in a copy of `host/verbs/operator.go`, a dropped preset profile pattern), and 35 of its own derived from the diff.
- Per E3(c) each mutant carries a build line. 49 built and were killed on their named child. O17 (`&&` → `||` in the kind check) was `COMPILE-ERROR` because `go test`'s vet pass rejects it as a "suspect or"; it was not counted, and its compiling replacements O17b and O17c were killed at `:163`.
- Findings: (1) `onboardingError` never uses its receiver (the plan's shape; the test calls it on a nil `*Daemon`); (2) the `errors` child checks only that each reason is non-empty, so a reworded reason survives.
- **Controller reproduction:**
  - **(a) The raw log agrees with the summary.** `judge-scratch/mut1.out` holds 49 `build: OK` lines, each followed by a kill on its named child (28 `projection`, 17 `errors`, 4 `input`), and one `build: COMPILE-ERROR` (O17, `surface_onboarding_actions.go:141:46: suspect or`). E3(c) worked: the one compile error was reported as one.
  - **(b) Finding 2 is real.** The test's only reason check is `body.Reason == ""` (`:219`). Not blocking: the classes and statuses are pinned, and the reasons gain a caller only at S2d3.
  - **(c) One controller observation.** The BadRequest reason is V4's "invalid reviewed action", which the directive asked for; a draft has not been reviewed, and the planner's sketch said "invalid onboarding draft".
- **Amendment E4**, binding on S2d3:
  - (a) S2d3 reuses `onboardingPath` and never re-adds it; the runner's route check counts exactly one production line, the const;
  - (b) the BadRequest reason becomes "invalid onboarding draft", and the `errors` child pins each class's exact reason text;
  - (c) re-estimate at 1.74×; the pre-declared S2d3a/S2d3b split is the expected route.

**Gate 3b:**
- PR #1116 head `522a7332`: run 50548208831, 3/4 green at attempt 1. `go host build + test gate` (job 155971135532) was red on row 259's `TestSeedRestartIgnoresASurvivingOldCopy/survivor` (`exec_seed_test.go:656`, "the old staging dir survived the restart: <nil>"), in `host/broker`, which has 0 lines in this diff; the same run's race job was green. `rerun --failed` → attempt 2 4/4 green (run 50548208831). The instance is recorded on row 259.
- `mergeable` was re-read on `522a7332` immediately before the merge, and the PR was merged with `--match-head-commit` as `95affad7`.
- Dev CI on the merge: run 50552048091, 3/4 at attempt 1. `go race gate` (job 155983117863) was red on two recorded flakes, both in packages with 0 lines in this diff: row 266's `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision` (`episode_finish_surface_rig_test.go:410`, `cmd/ailang-worldd`) and row 254's `TestMarketingSupervisorFakeDaemonCleanup/shell-wait` (`supervisor_test.go:781/785/791`, the shell-cleanup bound exceeded at 29.9 s, `scripts/marketingcheck`; folded into row 258). The merge tree is byte-identical to the PR head (`git diff 522a7332 95affad7` is empty), whose race job was green at attempts 1 and 2. `rerun --failed` → attempt 2 4/4 green. Both instances are recorded on their rows.
- LANDED.

**Ruled out:**
- That S2d2b needed a split. At E3(a)'s 1.74× it was ≈138, and it came in at 144.
- That the PR-head red was S2d2b's. `host/broker` has 0 lines in the diff, the failure is row 259's own subtest, line and message, and the re-run was green.
- That the S2d runner legs had been checking every proof family. `families()` had no `named-s2d*` arm, so 570 and 571's legs checked `envelope` only. All eight pass at the base and the sprint commit, so nothing was missed in fact; the check is now real.

**Retro:**
- **E3(c) did its job on its first use.** The judge reported its one compile error as `COMPILE-ERROR`, and its summary and raw log agreed line for line. At iteration 571 the same judge had counted a compile error as a kill.
- **A runner leg can quietly check less than its name says.** `families()` dispatched on leg names, and the S2d legs fell through to the default. Base and candidate both read green, so nothing showed it. It was found by reading the function while adding the new leg. When a leg is added, read every function that dispatches on leg names.
- **Codex ran cleanly a third time in a row** (575 s, no sandbox denial). The controller re-ran every gate outside the sandbox.

**Carried:**
- Mid-run re-check before the record: `mission_directives.sh --issue 1002` shows 1 directive (the processed one), 0 new; the `mission-world` inbox has 0 unread; the ledger has 0 OPEN (re-read at the record slot on `95affad7`).

**Next:** row 269 **S2d3**: the family wrapper, POST write and production-off switch. Before it routes:
- Re-estimate at 1.74×. E1(a)'s stress figure (≈262) is over the 250 cap, so the pre-declared S2d3a (wrapper, dispatch, decode, `off`) / S2d3b (store write, `draft`) split is the expected route.
- Apply E4(a)–(b).
- Wire the plan's runner edits 2 (`daemon-hunk`), 5 (route literal = the one const; no production `onboardingDirs` assignment; each with an injected control) and 6 (`build-pair` covers the new file), plus a `named-s2d3a` leg with a base negative control.
- Keep E3(c) in the judge directive.

Executor lane per the resolver. Keep-markers: `world-iter572` (runner) and `world-iter569` (plan trials). Never run a judge's mutation sweep beside the full fence.

## 573 — 2026-12-20 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2d · S2d3a LANDED (PR #1119): the onboarding family wrapper, POST-only dispatch and production-off switch (`daemon.go` +4/−1: the `onboardingDirs` field `New` never sets and the `onboardingRoutes` chain; guards → decode 400 → 503 `OnboardingDisabled` before any lock, store or clock), plus E4(b)'s exact reasons and the `off` child, 139 lines, **S2d at 560 of 1,000**; executor `claude:claude-sonnet-5-5` (codex over ration); judge `pi:openrouter/minimax/minimax-m3` r1 PASS 97, 0 blocking → amendment E5 [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. The onboarding route family is now registered on the real handler chain. Production refuses every kind `503 OnboardingDisabled`, because nothing sets the destination map. S2d3b adds the store write behind that switch.

**Pick.** Row 269 S2d3, 572's **Next**. It is P1 in Mark's holiday reorder and first in the 2026-12-15 directive order (row 269 → row 273 S2h → 308 → 300).

- **Clause map:** 1.0 clauses 1–7 are MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Re-estimate (E4(c)):** the whole of S2d3 was over the 250 cap at 1.74× (E1(a)'s stress figure ≈ 262), so the pre-declared split routed. S2d3a was ≈ 160 and ran whole; it landed at 139.
- **Ledger:** 0 OPEN (`mission_decisions.sh --open` printed nothing).
- **Gate 0:**
  - Stamped first. `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 holds 1 allowlisted directive, already processed (id `IC_kwDOThhN288AAAABzJjpCg`); 0 are new.
  - Step 6a: rc 0, with 0 crash notices and 0 transcript notices since the watermark (single-watermark DEGRADED read, as at 543–572).
  - Inbox: no message addressed to `mission-world` needed action; the two `mission-world` controlplane notices were the driver's own (Go cache at cap; lane degraded).
  - Skill: the resolved symlink equals the driver's `origin/dev` on SKILL.md and on 12 of 13 resource files (per-file `cmp`). `gate-3-route.md` differs (the main ailang checkout is 86 behind); the `origin/dev` copy was followed.
  - Not a rotation week (#1002, week of 2026-12-14; a Sunday fire).
- **Gate 1:**
  - origin/dev was `96656126`: #1118, a `world-ui-polish` episode that touched `host/surfacepage/app/app.css` only. Its CI was still running at Gate 1, and its parent `cc160f08` was 4/4 green. That push run (50558719207) completed 4/4 green before the merge.
  - Local `dev` is 37 behind, with unrelated attended edits (section9 / MCP workbench), so state was read from origin and all work ran in slots.
  - Open PRs from the account: #1028 and #1027 (attended website branches). Neither touches `host/` or the S2d plan.
- **Orphan traces:** none. `git log origin/dev --grep S2d3` shows only plan and record mentions. Slots `exec-1`, `record-1`, `plan-1`, `judge-1` and `base-1` held 572's merged or detached state, with 0 tracked-dirty files.
- **Collision surface:** the main checkout's uncommitted `host/daemon/daemon.go` edit (attended section9 work) is NOT on origin. When it lands it will need to rebase over this PR's two `daemon.go` lines.

**Routing evidence:**
- **Bases.**
  - Gate 1 base `96656126137e1abbc710417068e07ebb9bb1eaa6`@2026-12-20T00:26:28Z. It was re-measured at the slot acquire and was the same.
  - Slots: exec `exec-1` on branch `sprint/world-iter573-row269-s2d3a`; base `base-1` detached at `96656126`; judge `judge-1` at the sprint commit `452128b5`.
  - Gate 3b targets: the code commit `452128b5` (CI'd early), then PR head `6756c9adc4e80e0012f503d8290830a0cf038bfa`, then merge `52e96b9d313411ab68c984f985a2c57888924e26`.
- **Resolver (driver pin):**
  - `resolve-role-spawn.sh executor` → `recipe claude:claude-sonnet-5-5 declared:provider-pin`. `MISSION_OVER_RATION` = `codex` (the driver's routing note says codex `gpt-6.2-sol` probed rc 75, over its daily ration, and handed the executor to `claude:claude-sonnet-5-5`).
  - `resolve-role-spawn.sh evaluator` and `… evaluator --generator executor` → `reroute pi:openrouter/minimax/minimax-m3 generator-equals-judge`. The `sonnet` pin is the executor's own model; openrouter was in ration.
  - No designer or planner was due: the design r2 was quorum-reviewed and the S2d plan landed at 569.
- **Executor:** `claude:claude-sonnet-5-5` through the claude lane recipe (`mission_scoped_run.sh claude-role -- claude-sub -p --permission-mode bypassPermissions --output-format json`).
  - Probe rc 0 (`ok`). Directive `world-iter573/exec-scratch/directive-run1.md`, 16,880 B, with delivery asserted ≥ 200 B. stdin was `/dev/null`, under a 2,700 s cap.
  - Result: **rc 0, 200 s, 15 turns**. The `.result` ends `STATUS: DONE`.
  - The claude lane has no sandbox, so the directive's scope rules were the only fence. Afterwards `git status` in the main checkout still showed its 22 pre-existing entries, and the worktree showed exactly the three files plus `.snap/`.
- **Evaluator:** `scripts/mission_pi_run.sh --model openrouter/minimax/minimax-m3`, slot `judge-1` at `452128b5`, `--max-seconds 3600 --tool-stall-seconds 900`.
  - Probe (`pi --no-tools --no-extensions`) rc 0, `stop`.
  - The directive opened with the pi evaluator handshake preamble and carried no candidate finding from the controller.
  - Lane verdict `ok`, 379 s, 148 tool executions, 0 reaped.
  - Its report is `judge-1/.judge/REPORT-r1.md` and its raw log `.judge/m1/mut1.out`; both are copied to `world-iter573/judge-scratch/`.
- **Judge independence:** cross-vendor. The executor was Anthropic Sonnet; the judge was MiniMax. The controller is Anthropic Opus.
- **Token use:**
  - controller `claude-opus-5-5`: not reported;
  - executor `claude:claude-sonnet-5-5`: 919,284 (30 in + 62,084 cache-create + 844,869 cache-read + 12,301 out, from the JSON `usage`; list-price $0.46, subscription so $0 metered);
  - evaluator `pi:openrouter/minimax/minimax-m3`: 10,435,063 (230,598 in + 10,146,944 cache-read + 57,521 out).
- **Metered:** $0.75 of the $5 budget (judge $0.747, provider-reported; probe < $0.001).
- **Operator's standing request.** It asks for the Agent tool for each role exactly as the routing table specifies.
  - The resolver answered `recipe <provider:model>` for the executor and `reroute <provider:model>` for the evaluator. The routing table says the Agent tool is not a valid path for a `provider:model` lane, so each role ran through its own lane recipe.
  - Both roles ran in their own worktrees and fresh contexts. No role failed to spawn, and an independent judge reviewed the work before it landed.

**What landed (PR #1119; commits `452128b5` code and `6756c9ad` plan result + E5; merge `52e96b9d`):**
- **`host/daemon/daemon.go` (+4/−1):**
  - the field `onboardingDirs onboardingDestinations`, after `approveNow`; `New` never sets it;
  - the chain `d.surfaceFontPaths(d.onboardingRoutes(d.operatorRoutes(mux)))`.
- **`host/daemon/surface_onboarding_actions.go` (+49 −1):**
  - `onboardingDestinations`;
  - `onboardingRoutes`, a sibling of V4's `operatorRoutes`;
  - `handleOnboardingRoutes`, POST branch only: an unclean path gets 400, an exact-path POST is dispatched, anything else gets 405;
  - `handleOnboardingRequest`: `readOperatorPOST`, then decode (400), then 503 `OnboardingDisabled`, then E5(a)'s interim `501 NotWired` arm, which is unreachable in production;
  - E4(b): "invalid onboarding draft".
- **`host/daemon/surface_onboarding_actions_test.go` (+72 −12):**
  - `errors` pins all seven exact reasons;
  - new child `off`, on `newOperatorHTTP` through `Handler()`:
    - `onboardingDirs` is nil;
    - both kinds get 503;
    - with only `profile-propose` enabled, `preset-create` still gets 503 and `profile-propose` gets 501;
    - two decode failures get 400 while off;
    - the credentials sha256 and size, the `onboarding_actions` count (0, via `mode=ro`) and `f.evidence()` are unchanged.
- **S2d plan:** "S2d3a result, judge r1 and amendment E5", plus `.controller_amendments[]` E5.

**Runner** (`world-iter573/run-scratch/outside-s2.sh`, 1,040 lines, copied from `world-iter572/run-scratch/` with `probe/`, `bounded.py` and `sketch_count.py`):
- `BASE_SHA` → `96656126`; `S` → iteration 573; `OLDER_SHA` stays `ffb2a018`.
- `named-s2d3a` joins the shared S2d leg body, and its daemon child list adds `off`.
- **New leg `daemon-hunk`** (plan runner edit 2): `daemon.go` must be exactly +4/−1 against the base. Its negative control, the candidate plus one blank line, reads `5	1` (≠ `4	1`).
- **`no-onboarding-caller`** gains two checks from runner edit 5, each with an injected scan-only control:
  - the route literal appears in production Go only as the `const onboardingPath` line (1 and 1);
  - production holds 0 assignments to `onboardingDirs`, while test files hold ≥ 1 (the positive control).
- Runner edits 5 (first half) and 6 are due with S2d3b, the first checkpoint that calls `RequestOnboardingDraft`.
- **Base negative control** at `96656126`:
  - `named-s2d3a-daemon` gave rc 3, naming exactly `TestOnboardingRequest/off`;
  - `daemon-hunk` gave rc 1 (`[]`);
  - `no-onboarding-caller` gave rc 3, on the test-assignment positive control alone (0), with the literal and production-assignment checks green;
  - the predecessor `named-s2d2b` stayed green, and all eight proof families passed.

**Controller checks (outside any sandbox, at `452128b5`):**
- **Scope:** `git status` showed exactly the three files. Numstat 4/1 + 49/1 + 72/12 = 139. The sha256 of each file equals the executor's `.snap/S2d3a` copy.
- **Executor fence, line by line** (S2d3's `executor_fence` with the 14 S2d3a families):
  - at the candidate, all 15 lines were rc 0, including seven `onboarding_gate`s returning `true`, both race runs and the `daemon.go` numstat `4	1`;
  - at the base, only `onboarding_gate TestOnboardingRequest` (`false`) and the numstat line were red.
- **Commit fence** (`named-s2d3a` + `daemon-hunk` + `v4-daemon` + Gc + U): all **43** `.rc` files are 0.
  - That includes `named-s2d3a-daemon` (9 PASS), `v4-daemon` (68), `race` (478), whole `daemon` and `cmdworldd`, `verifygate`, `no-onboarding-caller`, `build-pair`, `verify_ail`, and `all` (52 packages ok, 0 FAIL).
  - `older-reader`'s one `--- FAIL` line is its designed negative arm ("all arms as expected").
- **Scans:** the secret scan was clean (`verdict=clean`, `hits=0`, `control=ok`) on both branch patches, both commit messages and the PR body. The closing-keyword scan found 0 in each; its positive control fired.

**Judge r1 (`pi:openrouter/minimax/minimax-m3`): PASS 97, 0 blocking, 4 non-blocking** (fidelity 25, gates 19, mutation 23, scope 15, safety 15).
- pi's sandbox denies `bind()`, so it ran `off` and `TestOperatorAdmissionHTTP` in its `.judge/m1` copy through a patched local transport: 8/8 and 9/9 PASS, and race ×10 PASS. The tracked worktree was left byte-clean.
- It ran 21 mutants, each with a build line:
  - P1, P3, P7, the seven E4(b) reason pins and its own O1–O5 and O8 were built and killed on their named child;
  - O6 (chain order) survived and is equivalent;
  - O7 (`path.Clean` family check), O10 (405) and O11 (unclean path) survived and are owned by S2d4;
  - O9 (body cap) survived and is owned by S2d5.
- **Controller reproduction:**
  - **(a) The raw log agrees with the summary.** `.judge/m1/mut1.out` holds 21 `build: OK` lines, 16 kills and 5 survivals.
  - **(b) The judge's kills are re-measured on the real server.** P2, P3 and O5 were re-run on the real `httptest` server in a fresh extract of `452128b5`, each restored by sha256, with a green final control. P2 was killed at `:237` ("New set onboardingDirs = map[profile-propose:{0 0}]"), P3 at `:273` ("404 404 page not found"), O5 at `:273` ("200 , want 503").
  - **(c) The judge's NB4 is wrong.** It said P2 could not be a one-line mutant because `daemon.go` does not import `approval`. The string-keyed literal needs no import (the executor ran it that way), and (b) shows the kill.
- **Amendment E5**, binding on S2d3b and later:
  - (a) the interim 501 arm goes in S2d3b, and the `off` child's enabled-`profile-propose` assertion moves into `draft`;
  - (b) S2d3b is decision 7 steps 4–10, `newOnboardingHTTP`, `draft`, P4–P6, and runner edits 5 (exactly one `wr.RequestOnboardingDraft(`) and 6 (`build-pair`), re-estimated at 1.74×;
  - (c) tighten the runner's test-assignment positive control to statement-shaped assignments (today a diagnostic string at `:237` also matches);
  - (d) the S2d4 and S2d5 survivors are carried by name into those directives;
  - (e) the judge's P2 note is corrected.

**Gate 3b:**
- PR #1119 on the code commit `452128b5`: 4/4 green at attempt 1 (run 50561230260).
- PR #1119 on the head `6756c9adc4e80e0012f503d8290830a0cf038bfa`: 4/4 green at attempt 1 (run 50563700031). `mergeable` was MERGEABLE/CLEAN, re-read just before the merge.
- Merged with `--match-head-commit` → `52e96b9d313411ab68c984f985a2c57888924e26`. Dev CI on the merge: **4/4 green at attempt 1** (push run 50565378043; host build + test, race, real AILANG binary, ailang-code verify).
- No flake this fire: rows 259, 266 and 254 did not recur.

**Ruled out:**
- That S2d3 could route whole. At 1.74× it was over the 250 cap, so the pre-declared split routed; S2d3a came in at 139.
- That the docs-only plan commit broke `verify_ail`. A bare `./scripts/verify_ail.sh` in the slot was rc 1 with "contract quality gate: Extra data: line 1 column 5". It was rc 1 again with only the pin set, and **rc 0 with an isolated `AILANG_STATE_DIR`**. The runner's `verify_ail` leg was also rc 0. This is the observatory-log pollution of captured JSON already recorded for local gates (a > 3 GB `observatory.db` this fire), not the change.
- That the controller's first P2/P3/O5 reproduction meant anything. Its helper's `run()` overwrote the global `$f`, so "restore" copied the original onto a stray file named `2`, checked that file's sha, and left P2 applied. Every later line therefore reported P2's failure, and the final control was red. It was caught because the final control was red. The helper was fixed with `local` variables and re-run from a fresh extract.

**Retro:**
- **A restore check can verify the wrong file.** My reproduction helper printed "restored" after a byte-identical sha check, while the mutant was still applied. The check hashed a path the clobbered variable now named. The green-final-control step is what exposed it. Keep a final control after every mutant batch, and make helper variables `local`.
- **A sandboxed judge can only measure a socket test through a patched transport.** That is a narrowing (rule 3b(ii)), not equivalence. The controller's re-run of P2/P3/O5 on the real server is what turns the judge's `off` kills into evidence on the shipped rig. When a pi judge reports a patched rig, re-run a sample of its kills on the real one.
- **Codex was over its daily ration**, so the Sonnet executor and MiniMax judge pairing ran again, as at 533 and 563. Sonnet finished in 200 s, the fastest S2d run so far, with every gate green on the first pass.

**Carried:**
- Mid-run re-check before the record: none needed. origin/dev stayed at `96656126` from Gate 1 to the merge (the PR merged clean with no rebase), and its push CI went green.

**Next:** row 269 **S2d3b**: the store write and the `draft` child. Before it routes:
- Re-estimate at 1.74× (planned ≈ 77).
- Apply E5(a)–(c): delete the 501 arm and move its assertion into `draft`; add runner edit 5's one-call allowance and edit 6's `build-pair` rename; tighten the test-assignment positive control.
- Add a `named-s2d3b` leg with a base negative control.
- Keep E3(c) in the judge directive.

Executor lane per the resolver. Keep-markers: `world-iter573` (runner) and `world-iter569` (plan trials). Never run a judge's mutation sweep beside the full fence.

## 574 — 2026-12-20 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2d · S2d3b LANDED (PR #1121): the onboarding draft store write (plan decision 7 steps 4–10 after the unchanged off switch; the interim 501 arm deleted per E5(a)) and the `draft` child, 113 lines, **S2d3 complete, S2d at 673 of 1,000**; executor `claude:claude-sonnet-5-5` (codex over ration); judge `pi:openrouter/minimax/minimax-m3` r1 PASS 100, 0 blocking, on a recorder-patched rig, with P4/O1/O6/P1 re-killed by the controller on the real server → amendment E6 [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. An enabled onboarding kind now gets one inert draft row and the status projection. Production still refuses every kind `503 OnboardingDisabled`, because `New` never sets `onboardingDirs`. S2d4 (family, path and body over HTTP, and O04 request transport) is next.

**Pick.** Row 269 S2d3b, 573's **Next**. It is P1 in Mark's holiday reorder and first in the 2026-12-15 directive order (row 269 → row 273 S2h → 308 → 300).

- **Clause map:** 1.0 clauses 1–7 are MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Re-estimate (E5(b)):** ≈ 145 at 1.74× tests (production ≈ 33, tests ≈ 112), under 225, so it ran whole. It landed at 113.
- **Ledger:** 0 OPEN (`mission_decisions.sh --open` printed nothing).
- **Gate 0:**
  - Stamped first. `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 holds 1 allowlisted directive, already processed (id `IC_kwDOThhN288AAAABzJjpCg`); 0 are new.
  - Step 6a: rc 0, with 0 crash notices and 0 transcript notices since the watermark (single-watermark DEGRADED read, as at 543–573).
  - Inbox: no message addressed to `mission-world` needed action; the `mission-world` controlplane notices were the driver's own (iteration 573's report; Go cache at cap).
  - Skill: the resolved symlink equals the driver's `origin/dev` on SKILL.md and on 12 of 13 resource files (per-file `cmp`). `gate-3-route.md` differs (the main ailang checkout is 86 behind); the pin's copy, which equals `origin/dev`, was followed.
  - Not a rotation week (#1002, week of 2026-12-14; a Sunday fire).
- **Gate 1:**
  - origin/dev was `a18801ea` (the iteration-573 record merge), CI 4/4 green.
  - Local `dev` is 42 behind, with unrelated attended edits (section9 / MCP workbench), so state was read from origin and all work ran in slots.
  - Open PRs from the account: #1028 and #1027 (attended website branches). Neither touches `host/`.
- **Orphan traces:** none. `git log origin/dev --grep S2d3b` was empty; every slot held 573's merged or detached state with 0 tracked-dirty files.

**Routing evidence:**
- **Bases.** Gate 1 base `a18801ea53cfefbc1cdc523bd13c103f424e71ff`@2026-12-20T02:29:16Z, re-measured at Gate 3 (`mission-base.sh snap`) and the same. Slots: exec `exec-1` on `sprint/world-iter574-row269-s2d3b`; base `base-1` detached at `a18801ea`; judge `judge-1` at the sprint commit `fd9bc829`. Gate 3b targets: the code commit `fd9bc829` (CI'd early), then PR head `52535aa734198bad964f857c9b78e0cb9d0942d1`, then the merge `d2fa7885b0653cdd184490c8b18a438230b162b2`.
- **Resolver (driver pin):**
  - `resolve-role-spawn.sh executor` → `recipe claude:claude-sonnet-5-5 declared:provider-pin`. `MISSION_OVER_RATION` = `codex` (the driver's routing note: codex `gpt-6.2-sol` probe rc 75, over its daily ration, handed to `claude:claude-sonnet-5-5`).
  - `resolve-role-spawn.sh evaluator` and `… evaluator --generator executor` → `reroute pi:openrouter/minimax/minimax-m3 generator-equals-judge`. The `sonnet` pin is the executor's own model family.
  - No designer or planner was due: the design r2 was quorum-reviewed and the S2d plan landed at 569.
- **Executor:** `claude:claude-sonnet-5-5` through the claude lane recipe (`mission_scoped_run.sh claude-role -- claude-sub -p --permission-mode bypassPermissions --output-format json`).
  - Probe rc 0 (`ok`). Directive `world-iter574/exec-scratch/directive-run1.md`, 16,628 B, delivery asserted ≥ 200 B, stdin `/dev/null`, 2,700 s cap.
  - Result: **rc 0, 440 s, 17 turns**, `.result` ending `STATUS: DONE`.
  - The claude lane has no sandbox, so the directive's scope rules were the only fence. Afterwards the main checkout still showed its 22 pre-existing entries, and the worktree showed exactly the two files plus `.snap/`.
- **Evaluator:** `scripts/mission_pi_run.sh --model openrouter/minimax/minimax-m3`, slot `judge-1` at `fd9bc829`, `--max-seconds 3600 --tool-stall-seconds 900`.
  - Probe (`pi --no-tools --no-extensions`) rc 0, `stop`, replied `ok`. (A first probe through `mission_scoped_run.sh pi-role` was refused rc 64, "unsupported role lane": my instrument, not the lane; the scoped wrapper has no pi lane and `mission_pi_run.sh` applies its own scope.)
  - The directive opened with the pi evaluator handshake preamble and carried no candidate finding from the controller.
  - Lane verdict `ok`, 483 s, 93 tool executions, 0 provider errors, 0 reaped. Report and raw log copied to `world-iter574/judge-scratch/` (`REPORT-r1.md`, `mut1.out`).
- **Judge independence:** cross-vendor. The executor was Anthropic Sonnet; the judge was MiniMax. The controller is Anthropic Opus.
- **Token use:**
  - controller `claude-opus-5-5`: not reported;
  - executor `claude:claude-sonnet-5-5`: 1,034,468 (32 in + 68,074 cache-create + 952,027 cache-read + 14,335 out, from the JSON `usage`; list-price $0.51, subscription so $0 metered);
  - evaluator `pi:openrouter/minimax/minimax-m3`: 5,030,855 (167,267 in + 4,814,720 cache-read + 48,868 out).
- **Metered:** $0.40 of the $5 budget (judge $0.398, provider-reported; probe $0.0002).
- **Operator's standing request.** It asks for the Agent tool for each role exactly as the routing table specifies. The resolver answered `recipe <provider:model>` for the executor and `reroute <provider:model>` for the evaluator, and the routing table says a `provider:model` lane runs through its own recipe, not the Agent tool. So each role ran through its lane recipe, in its own worktree and fresh context. No role failed to spawn, and an independent cross-vendor judge reviewed the work before it landed.

**What landed (PR #1121; commits `fd9bc829` code and `52535aa7` plan result + E6; merge `d2fa7885`):**
- **`host/daemon/surface_onboarding_actions.go` (+30 −3):** after the unchanged off switch (now `dir, enabled := …`): `humanMu`; `readCtx`; `store.CanonicalPath`; the reused `openConfirmationWriter`; a random `oa-` + 32-hex id from `crypto/rand`; exactly one `wr.RequestOnboardingDraft(` with the kind's trusted `DestinationID`; `writeApprovalJSON(200, onboardingStatusFor(row, d.approveNow()))`. E5(a): the interim `501 NotWired` arm is deleted.
- **`host/daemon/surface_onboarding_actions_test.go` (+78 −2):**
  - `newOnboardingHTTP(t, kinds...)`: each kind on its own `t.TempDir()`, whose `syscall.Stat_t` device and inode become its `OnboardingFileID`;
  - `countOnboardingRows` (a `mode=ro` count);
  - new child `draft`: both kinds through `Handler()`; 200 JSON `no-store`; the exact projection; the stored row read through `OpenCredentialsReadOnly` + `ReadOnboardingAction` (canonical store path, the kind's dev and ino, basename, state, operationId, canonical input bytes as literal JSON); 2 rows; V4's tables unchanged;
  - E5(a): the `off` child's 501 assertion is deleted; the rest of `off` is kept.
- **S2d plan:** "S2d3b result, judge r1 and amendment E6", plus `.controller_amendments[]` E6.

**Runner** (`world-iter574/run-scratch/outside-s2.sh`, 1,067 lines, copied from `world-iter573/run-scratch/` with `probe/`, `bounded.py` and `sketch_count.py`):
- `BASE_SHA` → `a18801ea`; `S` → iteration 574; `OLDER_SHA` stays `ffb2a018`.
- `named-s2d3b` = `named-s2d3a` + `TestOnboardingRequest/draft`.
- Runner edit 5, first half: exactly one `wr.RequestOnboardingDraft(` in `surface_onboarding_actions.go`, filtered from the API-use count, with a duplicated-call control (count 2) and a moved-call control (a use in a copy of `surface_operator.go`).
- E5(c): the test-assignment positive control is statement-shaped; a diagnostic-string control reads 0 statement-shaped, 1 loose.
- Runner edit 6: `build-pair` renames the due API in `surface_onboarding_actions.go` too and asserts exactly one renamed call.
- Two instrument fixes this iteration's own runs found: `daemon-hunk` anchored to the plan base `fdf35317` (against the re-pinned `BASE_SHA` it read `[]` on the base, and would have on every S2d3b tree); `build-pair`'s probe prefix made the exported `ZzProbe` (the candidate run went red: "cannot refer to unexported method zzProbeRequestOnboardingDraft").
- **Base negative control** at `a18801ea`: `named-s2d3b-daemon` rc 3 naming exactly `draft`; `no-onboarding-caller` rc 3 at the allowed-call count (0); `build-pair` rc 3 at the renamed-call count (0); `named-s2d3a` green; `daemon-hunk` green (`4	1`; negative control `5	1`).

**Controller checks (outside any sandbox, at `fd9bc829`):**
- **Scope:** `git status` showed exactly the two files. Numstat 30/3 + 78/2 = 113. The sha256 of each equals the executor's `.snap/S2d3b` copy.
- **Executor fence:** all 14 measured lines of S2d3's `executor_fence` rc 0 (the `gofmt` assignment and its test run as one line), with all 15 families, `onboarding_gate` `true` ×7 and `-race -count=10` on `TestOnboardingRequest`.
- **Commit fence** (`named-s2d3b` + `daemon-hunk` + `v4-daemon` + Gc + U): 41 of 43 `.rc` files 0 on the first pass, including `named-s2d3b-daemon`, `v4-daemon`, `race`, whole `daemon` (721 s at load 30–60) and `cmdworldd`, `verifygate`, `no-onboarding-caller` (every injected control firing) and `verify_ail`.
  - `build-pair` rc 3 was the unexported-prefix instrument defect above; fixed, rc 0 on the candidate (renamed build OK, all six injected uses refused by name) and rc 3 on the base.
  - `all` rc 1: 50 packages ok, two failures in packages with 0 lines in the diff. `host/surfacepage` `TestDecidePageScript` (`'loading' !== 'ready'`, the node-harness load flake of 546 and 563) was green alone on the candidate and the base. `host/verifygate` `TestMissionConfigDefaultFlowIntegration` (row 289's 10 s fixture deadline): an interleaved A/B at load ≈ 10 was red 3/3 on the base and 2/3 on the candidate, while the whole-`verifygate` leg on the candidate was rc 0. Load-bound and present at base: row 289, another instance.
- **Scans:** the secret scan was clean (`verdict=clean`, `hits=0`, `control=ok`) on both branch patches, both commit messages and the PR body. The closing-keyword scan found 0 in each.

**Judge r1 (`pi:openrouter/minimax/minimax-m3`): PASS 100, 0 blocking** (fidelity 25, gates 20, mutation 25, scope 15, safety 15).
- pi's sandbox denies `bind()`, so `draft`, `off`, `TestOperatorAdmissionHTTP` and the race run were measured through a recorder-patched `do()` in its `.judge/m1` copy, and it labelled each such result. The tracked worktree was left clean.
- 12 mutants, each with a build line: P1, P4, P5, P6 (P1 and P5 in the executor's compiling forms) and its own O1–O8 (zero id, `ob-` prefix, 201, projection clock 0, target, input bytes, operationId, store path). All killed. One first attempt was `COMPILE-ERROR`, not counted, and rewritten.
- It checked the executor's four deviations and found each sound.
- **Controller reproduction:**
  - **(a) The raw log agrees with the summary.** `mut1.out` holds 12 `build: OK`, 12 kills and 1 `COMPILE-ERROR`.
  - **(b) Its kills hold on the real server.** In a fresh extract of `fd9bc829` on the real `httptest` rig, each file restored by sha256, with green final controls: P4 killed at `:279` (400), O1 at `:279` (the preset's 409 on the reused zero id), O6 at `:302` (stored input), P1 in `off` at `:351` (400 "invalid onboarding draft").
  - **(c) The executor's one survivor is equivalent.** X8 (`served := d.credentialsPath`, no `CanonicalPath`) survives under the default macOS `TMPDIR` (`/var` → `/private/var`) and a canonical one. `New` already stores `d.credentialsPath` canonical (`resolveCredentialsPath`, `host/daemon/credentials.go:23`), and a path whose parent moves after start is refused by the store's `r.Store != c.lock.dbPath`.
  - **A score of 100 is not taken at face value.** The kills that matter were re-measured on the shipped rig, and the survivor the judge did not try was adjudicated by the controller.
- **Amendment E6**, binding on S2d4 and later:
  - (a) S2d4 next, re-estimated at 1.74×, with E5(d)'s survivors as its mutants and O04 transport using one operationId per intended row;
  - (b) plan mutant tables are written in compiling form (P1 `if !enabled && false {`, P5 `{Dev: 0 * dir.Dev, Ino: 0 * dir.Ino}`);
  - (c) X8 is equivalent; no witness is owed;
  - (d) the runner's `daemon-hunk` anchor and exported `build-pair` prefix carry forward;
  - (e) a sandboxed judge's socket results stay patched-rig results until re-run on the real server.

**Gate 3b:**
- PR #1121 on the code commit `fd9bc829`: 4/4 green at attempt 1.
- PR #1121 on the head `52535aa7`: 4/4 green at attempt 1 (MERGEABLE CLEAN re-read on that head; marked ready, merged with `--match-head-commit`).
- Dev CI on the merge `d2fa7885`: 4/4 green at attempt 1 (run 50579804966, `push`).

**Ruled out:**
- That `daemon-hunk`'s red on the base meant anything about daemon.go. Re-pinning `BASE_SHA` past S2d3a made it diff daemon.go against a tree that already had the +4/−1; anchored to `fdf35317` it reads `4	1` on the base, as the executor fence does.
- That the first `build-pair` red was the product. The renamed build failed only because the probe prefix made the method unexported for a cross-package call; with an exported prefix the same tree builds and every injected use is refused.
- That `TestMissionConfigDefaultFlowIntegration` was this change. It was red on the base in 3 of 3 interleaved runs at the same load.
- That the judge's PASS 100 could be banked on its own rig. Its socket children ran through a recorder; four of its kills were re-measured on the real server.

**Retro:**
- **A re-pinned base can invalidate a leg that compares against it.** `daemon-hunk` was written when `BASE_SHA` was the pre-S2d3a tree. The base negative control caught it before any candidate ran, which is what the base control is for. Any leg that diffs against `BASE_SHA` should say which tree it means.
- **Editing a runner while it executes is unsafe in bash.** I patched `outside-s2.sh` while the commit fence was still running it; bash had parsed the leg loop already but reads the rest of the file by byte offset. I restored the original bytes and kept the fix in a separate file until the run ended. Fix instruments in a copy while a run is live.
- **Codex was over its daily ration again**, so the Sonnet executor and MiniMax judge pairing ran for the fourth time (533, 563, 573, 574). Sonnet finished in 440 s with every fence line green on the first pass.

**Carried:**
- Mid-run re-check before the record: #1002 still holds only the one processed allowlisted directive (`IC_kwDOThhN288AAAABzJjpCg`), 0 new; origin/dev was our merge `d2fa7885` when the record slot was cut.

**Next:** row 269 **S2d4**: family, path and body over HTTP, and O04 request transport (test-only). Before it routes:
- Re-estimate at 1.74× (planned 116).
- Apply E6(a): E5(d)'s survivors (family prefix, `path.Clean` family check, unclean-path arm, 405 status) are its mutants; one operationId per intended row.
- Add a `named-s2d4` leg with a base negative control.
- Keep E3(c) and E6(b) in the directives.

Executor lane per the resolver. Keep-markers: `world-iter574` (runner) and `world-iter569` (plan trials). Never run a judge's mutation sweep beside the full fence.

## 575 — 2026-12-20 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2d · S2d4 LANDED (PR #1124): family, path and body over HTTP and O04 request transport (five `TestOnboardingRequest` children through `Handler()`), plus amendment E7's sub-path dispatch (+15 −3; plan premise 7 "test-only" found false), 193 lines, **S2d complete at 866 of 1,000**; executor `codex:gpt-6.2-sol` (back in ration; its sandbox denies loopback, so it verified on a recorder-patched rig); judge Agent `sonnet` r1 PASS 95, 0 blocking, on the real `httptest` server → amendment E7 [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. The onboarding route family now refuses every wrong method, path, sub-path, body and Host with the right JSON class, links identical retries and refuses changed input and a full queue over HTTP. Production still refuses every kind `503 OnboardingDisabled`, because `New` never sets `onboardingDirs`. S2d′ (S2d5 guards, then S2d6 GETs and card) is next.

**Pick.** Row 269 S2d4, 574's **Next**. It is P1 in Mark's holiday reorder and first in the 2026-12-15 directive order (row 269 → row 273 S2h → 308 → 300).

- **Clause map:** 1.0 clauses 1–7 are MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Re-estimate (E6(a)):** tests 116 × 1.74 ≈ 202, plus E7 production ≈ 15, ≈ 217. That is under 225, so it ran whole, with a pre-declared split (S2d4a = E7 + `family` + `path` + `body`) that was not needed. It landed at 193.
- **Premise found false (7).** The plan calls S2d4 test-only, but its `family` child and mutants F4/F5 need a sub-path dispatch S2d3a never shipped: at `e84b6196` every request other than the collection POST got 405. The planner's compiled sketch (`world-iter569/plan-scratch/T2`, lines 136–160) carries the dispatch. E7 lands it without S2d6's GET arm. A concretion, not a design change; the judge checked it.
- **Ledger:** 0 OPEN (`mission_decisions.sh --open` printed nothing).
- **Gate 0:**
  - Stamped first. `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 holds 1 allowlisted directive, already processed (id `IC_kwDOThhN288AAAABzJjpCg`); 0 are new. (`mission_directives.sh` lives in the driver checkout, `$MISSION_DRIVER_ROOT/scripts/`; the relative `scripts/` path exits 127 from World.)
  - Step 6a: rc 0, with 0 crash notices and 0 transcript notices since the watermark (single-watermark DEGRADED read, as at 543–574).
  - Inbox: no unread message addressed to `mission-world`.
  - Skill: the resolved symlink equals the driver's `origin/dev` on SKILL.md and on 12 of 13 resource files (per-file `cmp`). `gate-3-route.md` differs, because the main ailang checkout is 88 behind. The pin's copy, which equals `origin/dev`, was followed.
  - Not a rotation week (#1002, week of 2026-12-14; a Sunday fire).
- **Gate 1:**
  - origin/dev was `e84b6196` (the iteration-574 record merge plus #1122, a ui-polish episode under `design_docs/` only). CI 4/4 green.
  - Local `dev` is 48 behind, with unrelated attended edits (section9 / MCP workbench), so state was read from origin and all work ran in slots.
  - Open PRs from the account: #1028 and #1027 (attended website branches). Neither touches `host/`.
- **Orphan traces:** none. `git log origin/dev --grep S2d4` held only planning commits; every slot held 574's merged or detached state with 0 tracked-dirty files.

**Routing evidence:**
- **Bases.** Gate 1 base `e84b619602acf0f2dc493a293bcb5a05df84267b`@2026-12-20T05:32:00Z, re-measured at Gate 3 (`mission-base.sh snap`) and the same. Slots: exec `exec-1` on `sprint/world-iter575-row269-s2d4`; base `base-1` detached at `e84b6196`; judge `judge-1` at the sprint commit `b0d960d3`. Gate 3b targets: the code commit `b0d960d3` (CI'd early), then PR head `68c50e1e1f0a76f1809c2e7a6daf496b8e11a6f1`, then the merge `559adf25d63abc96e0e275c2c612bfae6488c324`.
- **Resolver (driver pin):**
  - `resolve-role-spawn.sh executor` → `recipe codex:gpt-6.2-sol declared:provider-pin`. `MISSION_OVER_RATION` was empty: codex is back in ration.
  - `resolve-role-spawn.sh evaluator` and `… evaluator --generator executor` → `agent-tool sonnet declared:alias-pin`. Sonnet is a different vendor from the OpenAI executor.
  - No designer or planner was due: the design r2 was quorum-reviewed and the S2d plan landed at 569. E7 is a controller amendment.
- **Executor:** `codex:gpt-6.2-sol` through the codex lane recipe (`mission_scoped_run.sh codex-role -- codex exec … --sandbox workspace-write --add-dir` GOCACHE and GOMODCACHE, stdin `/dev/null`).
  - Probe rc 0 (`ok`). Directive `world-iter575/exec-scratch/directive-run1.md`, 18,939 B, delivery asserted ≥ 200 B, cap 1,800 s.
  - **Sandbox capability, measured first:** `codex sandbox -- python3 -c 'socket.bind(("127.0.0.1",0))'` → `PermissionError: [Errno 1] Operation not permitted`, with and without `-c sandbox_workspace_write.network_access=true`. An unsandboxed control bound. Every S2d4 child runs on `httptest.NewServer`, so the directive told the executor to verify on a recorder-patched copy of `newOperatorHTTP`/`do` and to label each result PATCHED-RIG, or UNINFORMATIVE UNDER SANDBOX for a socket line in the real tree. A capability limit, not a quota park; the lane stayed the resolver's.
  - Result: **rc 0, 531 s**, final message ending `STATUS: DONE`. 16 mutants, all killed on its patched rig.
- **Evaluator:** Anthropic `sonnet` through the Agent tool (`subagent_type general-purpose`, `model sonnet`, foreground), as the resolver and the operator's standing request both specify. Slot `judge-1` at `b0d960d3`. Directive `world-iter575/judge-scratch/directive-r1.md` (9,464 B), with no candidate finding from the controller. 18 tool calls, 265 s.
- **Judge independence:** cross-vendor. The executor was OpenAI; the judge was Anthropic Sonnet; the controller is Anthropic Opus (a different model from the judge).
- **Token use:**
  - controller `claude-opus-5-5`: not reported;
  - executor `codex:gpt-6.2-sol`: 119,480 (codex `tokens used`; the probe used 10,467);
  - evaluator `sonnet` (Agent tool): 69,828 (subagent usage).
- **Metered:** $0 of the $5 budget (codex and Agent-tool Sonnet are subscription lanes).
- **Operator's standing request.** It asks for the Agent tool for each role exactly as the routing table specifies. The resolver answered `agent-tool sonnet` for the evaluator, so the judge ran through the Agent tool. It answered `recipe codex:gpt-6.2-sol` for the executor, and the routing table runs a `provider:model` lane through its own recipe, not the Agent tool, so the executor ran through the codex recipe. No designer or planner was due. Every role spawned; nothing fell back.

**What landed (PR #1124; commits `b0d960d3` code and `68c50e1e` plan result + E7; merge `559adf25`):**
- **`host/daemon/surface_onboarding_actions.go` (+15 −3), E7:** `handleOnboardingRoutes` gains the sketch's sub-path dispatch. An id that is not `oa-` and 32 lowercase hex digits gets 400 `BadRequest` "an onboarding action id is oa- and 32 lowercase hex digits". A suffix other than `status.json` gets 404 `NotFound` "no onboarding action route". Everything else keeps the base 405.
- **`host/daemon/surface_onboarding_actions_test.go` (+175)**, five children through `Handler()`:
  - `family`: 405 on GET of the collection, on POST/GET `/<id>` and on GET `/<id>/status.json`; 400 on a bad id (GET and POST); 404 on `/confirm` and `/x`; `onboarding-actionsx` falls through to the mux text 404 (body, content type and `!json.Valid` pinned); V4's operator 405 is unchanged; a foreign Host gets 421 `MisdirectedRequest` on GET, POST, PUT and DELETE across five sub-paths; no row and V4 evidence unchanged.
  - `path`: `/./`, a trailing slash, `?x=1` and a `%2F`-escaped id path each get 400 "use the exact onboarding action path", with no `Location` and no row.
  - `body`: malformed JSON, `profile-activate` and an unknown member each get 400 "send kind, operationId and the kind's closed input", with no row and evidence unchanged.
  - `retry`: the same body twice gives one id and one row; a lost reply gives the same id; changed input on the same operationId gives 409 `Conflict`, with the row unchanged; two concurrent POSTs give one id and one row.
  - `queue`: 16 drafts with distinct operationIds and targets each get 200; the 17th gets 409 `QueueFull`, and the count stays 16.
- **S2d plan:** "S2d4 result, judge r1 and amendment E7"; `.controller_amendments[]` E7; S2d4's `changed_files` now lists the production file.

**Runner** (`world-iter575/run-scratch/outside-s2.sh`, 1,068 lines, copied from `world-iter574/run-scratch/` with `probe/`, `bounded.py` and `sketch_count.py`):
- `BASE_SHA` → `e84b6196`; `S` → iteration 575; `OLDER_SHA` stays `ffb2a018`; `daemon-hunk` keeps `fdf35317` (E6(d)).
- `named-s2d4` = `named-s2d3b` + `TestOnboardingRequest/{family,path,body,retry,queue}`. No new store API, so `no-onboarding-caller` and `build-pair` are unchanged.
- **Base negative control** at `e84b6196`: `named-s2d4` rc 3 naming exactly the five new children (`REQUEST-FAMILIES(14)`); `named-s2d3b` green.
- **Executor-fence baseline** at the base, outside any sandbox: every line green except `onboarding_gate TestOnboardingRequest` (`false`). The `retry` race line was rc 0 but vacuous (`[no tests to run]`). The directive said so and asked the executor to show `retry` ran.

**Controller checks (outside any sandbox, at `b0d960d3`):**
- **Scope:** `git status` showed exactly the two files. Numstat 15/3 + 175/0 = 193. The sha256 of each equals the executor's `.snap/S2d4` copy.
- **Executor fence:** all 14 lines rc 0. `onboarding_gate TestOnboardingRequest` was `true`; the `retry` race line ran `retry` (3.0 s, no longer vacuous).
- **Commit fence** (`named-s2d4` + `daemon-hunk` + `v4-daemon` + Gc + U): **43 of 43** `.rc` files 0 on the first pass, including `named-s2d4-daemon`, `v4-daemon`, `race`, `build-pair`, `no-onboarding-caller`, whole `daemon` (403 s) and `cmdworldd` (362 s), `verify_ail` and `all` (52 packages ok, 0 FAIL). `older-reader`'s one `--- FAIL` is its designed negative arm.
- **Scans:** the secret scan was clean (`verdict=clean`, `hits=0`, `control=ok`) on both branch patches, both commit messages and the PR body. The closing-keyword scan found 0 in each.

**Judge r1 (Agent `sonnet`): PASS 95, 0 blocking** (fidelity 24, gates 20, mutation 22, scope 15, safety 14). Every result came from the real `httptest` server.
- **Fidelity.** E7 matches the sketch minus the GET arm. Every plan bullet maps to an asserting line. The test diff is additions only. The executor's deviations are sound.
- **Mutants.** 31 entries in `.judge/mut1.out`: 28 `build: OK` and 3 `COMPILE-ERROR` (F4 and F5 in the plan's own form, and a first M-order attempt), none counted.
  - Killed: F1–F3, F6–F8, compiling F4c/F5c, the E5(d) statuses, and its own mutants: id/suffix statuses and reasons, the `status.json` literal, a weakened id check, the escaped-path term, the `Location` helper, `humanMu` (503 Busy), the store cap, the `QueueFull` class, the body reason and status, the decode result ignored, and the enabled lookup ignored.
  - Survived: X2 in `family` (killed by `path` at `:416`), and **M-order**: swapping the id and suffix checks, which no child can see.
- **Non-blocking notes.** M-order is a real gap (→ E7(b)). The inherited `f.do` calls `t.Fatal` from the `retry` goroutines; a nil reply is caught after `Wait`.
- **Controller reproduction:**
  - **(a) The raw log agrees with the summary.** 28 `build: OK`, 26 kills, 2 survivors, 3 `COMPILE-ERROR`. The executor's 16 PATCHED-RIG kills overlap the same lines.
  - **(b) Its kills hold on the real server.** In a fresh extract of `b0d960d3` (`ctl-scratch/repro.out`), each file restored by sha256, final control 15 PASS: F2 at `:416` (the reason pin), F5c at `:386`, F8 at `:399`, F6 at `:440`, E1g at `:481`, O2 at `:502`, X2 at `:416` (307).
  - **(c) The survivor is real.** M-order passes `family` on the real server too.
- **Amendment E7**, binding on S2d5 and later:
  - (a) premise 7 is corrected: the dispatch has landed, and S2d6 adds only the GET arm;
  - (b) S2d6 owes M-order's witness: `GET /surface/onboarding-actions/oa-XYZ/confirm` → 400;
  - (c) F4 and F5 have compiling forms (`… && false:`);
  - (d) a codex executor verifies `newOperatorHTTP` children on a recorder-patched copy, and the controller re-runs every socket gate and a sample of kills on the real server;
  - (e) copy an executor's `.snap/` evidence out of the slot before a commit fence.

**Gate 3b:**
- PR #1124 on the code commit `b0d960d3`: 3/4. `go host build + test gate` (run 50590018910, attempt 1, job 156101712888) failed on `TestCommitInvocationReceiptIdentity/A_landed_uncertain_then_B_on_top`, `commit_budget_test.go:323`, the HeadConflict shape of row 265, `FAIL host/daemon 245.3 s`. `commit_budget_test.go` has 0 lines in the diff. The local whole-`daemon` leg passed it. Negative control: the PR head `68c50e1e` (the same code tree plus plan docs) went 4/4 green. Not re-run; recorded as row 265 instance (13).
- PR #1124 on the head `68c50e1e`: 4/4 green at attempt 1 (MERGEABLE CLEAN re-read on that head; marked ready, merged with `--match-head-commit`).
- Dev CI on the merge `559adf25`: 4/4 green at attempt 1 (run 50592386202, `push`).

**Ruled out:**
- That S2d4 could land test-only. Its own `family` child and F4/F5 need the dispatch; at base the bad-id and `/confirm` requests both got 405.
- That codex's sandbox could serve loopback tests with network access enabled. The bind was refused with and without `network_access=true`.
- That the code commit's CI red was this change. The failing test sits in the commit path, untouched, and is row 265's known shape. The same code tree went 4/4 on the PR head.
- That the judge's 95 could be banked unread. Its raw log was tabulated against its summary, seven of its kills were re-measured on the real server, and its survivor was reproduced.

**Retro:**
- **The runner deletes the slot's `.snap/`.** `outside-s2.sh`'s `whole` legs `rm -rf "$TREE/.snap"`, and I ran the commit fence on the executor's slot before copying its evidence out. The on-disk report and mutant logs were lost. The full report survived in codex's `-o` final message, and the snapshot copies' sha256 match the commit, so nothing the record cites is missing. Iteration 574 copied `.snap` first (`snap-copy`); I did not. E7(e) makes it a rule.
- **A plan's "test-only" label is a claim too.** The planner's sketch had the dispatch; the split S2d3a landed a smaller form, and S2d4 inherited a label written before that split. The mutant table named code that did not exist, which is the tell: a plan mutant whose `old` text is absent from the base file is a premise to measure before routing.
- **Codex is back in ration**, and this was its first HTTP-heavy checkpoint since the S2c sandbox runs. The recorder-patched rig worked: its 16 kills matched the judge's real-server kills line for line.

**Carried:**
- Mid-run re-check before the record: #1002 still holds only the one processed allowlisted directive (`IC_kwDOThhN288AAAABzJjpCg`), 0 new; origin/dev was our merge `559adf25` when the record slot was cut.
- **Addendum (iteration 575, after its record merged).** Carried from 574 and missed by the record: dev CI on 574's record merge `e84b6196` (run 50583228600) was red at attempt 1 and 4/4 green at attempt 2 via `rerun --failed`. Race leg (job 156080779289): row 299 instance, `TestDaemonBindsExecLongAndShutsItDown/shutdown` teardown `abandoned`, now in row 299's list. Host leg (job 156080779470): `cmd/ailang-worldd` `TestOperatorFilePublicationAdmission/wrong_approved_address`, `operator_files_test.go:445`, `git rev-parse --path-format=absolute --git-common-dir` timed out after 30 s on the runner; instance 1 of a load-class red with no row yet (a row is due at a second instance).

**Next:** row 269 **S2d′ · S2d5**: V4 header and body guards on the onboarding POST (test-only; planned 115). Before it routes:
- Re-estimate at 1.74×.
- Check its mutant table against the base, per this iteration's retro. G1–G4 are H edits in `surface_operator.go`; G6 is the two-line enabled-check swap.
- Add a `named-s2d5` leg with a base negative control.
- Copy the executor's `.snap/` out before the commit fence (E7(e)).
- Keep E3(c), E6(b), E7(c) and E7(d) in the directives.

Then S2d6, which owes E7(b)'s M-order witness. Executor lane per the resolver. Keep-markers: `world-iter575` (runner) and `world-iter569` (plan trials). Never run a judge's mutation sweep beside the full fence.

## 576 — 2026-12-20 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2d′ · S2d5 LANDED (PR #1127): V4 header and body guards on the onboarding POST, test-only (seven `TestOnboardingRequest` children through `Handler()`: `host`, `origin`, `fetch`, `media`, `session`, `size`, `order`), 113 lines, 0 production, **S2d′ at 113 of 1,000**; executor `codex:gpt-6.2-sol` (recorder-patched rig, E7(d)); judge Agent `sonnet` r1 PASS 97, 0 blocking, on the real `httptest` server; the controller refuted the judge's "equivalent" label on its one survivor → amendment E8 [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. The onboarding POST now has every V4 admission guard pinned through the real handler chain: a foreign Host is refused before any body read, a bad, absent or doubled Origin, Sec-Fetch-Site or Content-Type is refused with its own class and reason, a session or cookie is refused, the 64 KiB body cap holds on both sides, and the guards run before the production-off switch. Production is unchanged and still refuses every kind `503 OnboardingDisabled`. S2d6 (card and status GETs) is next.

**Pick.** Row 269 S2d5, 575's **Next**. It is P1 in Mark's holiday reorder and first in the 2026-12-15 directive order (row 269 → row 273 S2h → 308 → 300).

- **Clause map:** 1.0 clauses 1–7 are MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Re-estimate (E6(a)):** tests 115 × 1.74 ≈ 200, under 225, so it ran whole, with a pre-declared split (S2d5a = `host`, `origin`, `fetch`, `media`, `session`) that was not needed. It landed at 113.
- **Mutant table checked against the base first** (575's retro): G1–G4 sit at `surface_operator.go:190/192/194/196` as written; G5's `readOperatorPOST(w, r, origins, 64<<10)` is present once in `surface_onboarding_actions.go`; G6 is E1(d)'s concrete reorder, left to the executor.
- **Ledger:** 0 OPEN (`mission_decisions.sh --open` printed nothing).
- **Gate 0:**
  - Stamped first. `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 holds 1 allowlisted directive, already processed (id `IC_kwDOThhN288AAAABzJjpCg`); 0 are new.
  - Step 6a: rc 0, with 0 crash notices and 0 transcript notices since the watermark (single-watermark DEGRADED read, as at 543–575).
  - Inbox: no unread message addressed to `mission-world`.
  - Skill: the resolved symlink equals the driver's `origin/dev` on SKILL.md and on 12 of 13 resource files (per-file `cmp`). `gate-3-route.md` differs, because the main ailang checkout is 88 behind. The pin's copy, which equals `origin/dev`, was followed.
  - Not a rotation week (#1002, week of 2026-12-14; a Sunday fire).
- **Gate 1:**
  - origin/dev was `08c9a22b` (the iteration-575 record and its addendum). CI 4/4 green on it (SHA-addressed check-runs: 4, none non-green).
  - Local `dev` is behind, with unrelated attended edits (section9 / MCP workbench), so state was read from origin and all work ran in slots.
  - Open PRs from the account: #1028 and #1027 (attended website branches). Neither touches `host/`.
- **Orphan traces:** none. `git log origin/dev --grep S2d5` held only planning commits; every slot held 575's merged or detached state with 0 tracked-dirty files.

**Routing evidence:**
- **Bases.** Gate 1 base `08c9a22b69e87125cf0da88d9f21704122ff9e9b`@2026-12-20T08:04:11Z, re-measured at Gate 3 (`mission-base.sh snap`) and the same. Slots: exec `exec-1` on `sprint/world-iter576-row269-s2d5`; base `base-1` detached at `08c9a22b`; judge `judge-1` at the sprint commit `afccd718`. Gate 3b targets: the code commit `afccd718` (CI'd early), then PR head `b978b2aa51f81594f42a94cf7bd3c394adc0214a`, then the merge `849ce1ad1be48f09a56377abf3adb8e181e44d8d`.
- **Resolver (driver pin):**
  - `resolve-role-spawn.sh executor` → `recipe codex:gpt-6.2-sol declared:provider-pin`. `MISSION_OVER_RATION` was empty.
  - `resolve-role-spawn.sh evaluator` and `… evaluator --generator executor` → `agent-tool sonnet declared:alias-pin`. Sonnet is a different vendor from the OpenAI executor.
  - No designer or planner was due: the design r2 was quorum-reviewed and the S2d plan landed at 569.
- **Executor:** `codex:gpt-6.2-sol` through the codex lane recipe (`mission_scoped_run.sh codex-role -- codex exec … --sandbox workspace-write --add-dir` GOCACHE and GOMODCACHE, stdin `/dev/null`).
  - Probe rc 0 (`ok`). Directive `world-iter576/exec-scratch/directive-run1.md`, 16,520 B, delivery asserted ≥ 200 B, cap 1,800 s.
  - Its sandbox denies loopback binds (measured at 575), so the directive told it to verify on a recorder-patched copy and label each result PATCHED-RIG or UNINFORMATIVE UNDER SANDBOX (E7(d)).
  - Result: **rc 0, 500 s**, final message ending `STATUS: DONE`. 13 mutants (G1–G6, O1–O7), all killed on its patched rig, with V4's `TestOperatorAdmissionHTTP` red for every shared-helper mutant.
  - Its `.snap/` evidence was copied to `world-iter576/exec-scratch/snap-copy/` before any fence ran (E7(e)).
- **Evaluator:** Anthropic `sonnet` through the Agent tool (`subagent_type general-purpose`, `model sonnet`, foreground), as the resolver and the operator's standing request both specify. Slot `judge-1` at `afccd718`. Directive `world-iter576/judge-scratch/directive-r1.md` (8,370 B), with no candidate finding from the controller. 16 tool calls, 297 s. It ran after the commit fence finished, not beside it.
- **Judge independence:** cross-vendor. The executor was OpenAI; the judge was Anthropic Sonnet; the controller is Anthropic Opus (a different model from the judge).
- **Token use:**
  - controller `claude-opus-5-5`: not reported;
  - executor `codex:gpt-6.2-sol`: 126,543 (codex `tokens used`);
  - evaluator `sonnet` (Agent tool): 68,608 (subagent usage).
- **Metered:** $0 of the $5 budget (codex and Agent-tool Sonnet are subscription lanes).
- **Operator's standing request.** It asks for the Agent tool for each role exactly as the routing table specifies. The resolver answered `agent-tool sonnet` for the evaluator, so the judge ran through the Agent tool. It answered `recipe codex:gpt-6.2-sol` for the executor, and the routing table runs a `provider:model` lane through its own recipe, not the Agent tool, so the executor ran through the codex recipe. No designer or planner was due. Every role spawned; nothing fell back.

**What landed (PR #1127; commits `afccd718` tests and `b978b2aa` plan result + E8; merge `849ce1ad`):**
- **`host/daemon/surface_onboarding_actions_test.go` (+113, 0 production)**, seven children through `Handler()` and a helper `obGuardRefusal` that pins status, class, exact reason, zero onboarding rows and unchanged durable evidence for every refusal:
  - `host`: a foreign Host gets 421 `MisdirectedRequest` through `f.do`, and through `f.handler.ServeHTTP` with an `operatorBodySpy` body whose `reads` stays 0.
  - `origin`: absent, foreign, `null`, and two values with the valid one first each get 403 `CrossOrigin`.
  - `fetch`: `cross-site`, and two values with `same-origin` first, each get 403.
  - `media`: `text/plain`, absent, and two values with `application/json` first each get 415.
  - `session`: `Authorization` alone and `Cookie` alone each get 403 `Forbidden`.
  - `size`: exactly 65,536 bytes of padded valid JSON gives one draft; 65,537 bytes on a fresh store gets 413 `TooLarge`.
  - `order`: on the off rig a foreign Origin gets 403, not 503; a valid POST gets 503 `OnboardingDisabled`.
- **S2d plan:** "S2d5 result, judge r1 and amendment E8"; `.controller_amendments[]` E8.

**Runner** (`world-iter576/run-scratch/outside-s2.sh`, 1,069 lines, copied from `world-iter575/run-scratch/` with `probe/`, `bounded.py` and `sketch_count.py`):
- `BASE_SHA` → `08c9a22b`; `S` → iteration 576; `OLDER_SHA` stays `ffb2a018`; `daemon-hunk` keeps `fdf35317`.
- `named-s2d5` = `named-s2d4` + `TestOnboardingRequest/{host,origin,fetch,media,session,size,order}`. No new store API and no production change, so `no-onboarding-caller` and `build-pair` are unchanged.
- **Base negative control** at `08c9a22b`: `named-s2d5` rc 3 naming exactly the seven new children (`REQUEST-FAMILIES(21)`); `named-s2d4` green. (The first attempt died rc 126: `cp` kept the 0644 mode of 575's copy, so the script was not executable. Fixed with `chmod +x` and re-run; no leg had run.)
- **Executor-fence baseline** at the base, outside any sandbox: every line green except `onboarding_gate TestOnboardingRequest` (`false`).

**Controller checks (outside any sandbox, at `afccd718`):**
- **Scope:** `git status` showed exactly the test file. Numstat 113/0. Its sha256 equals the executor's `.snap/S2d5` copy (`382f084f…`).
- **Executor fence:** all 14 lines rc 0. `onboarding_gate TestOnboardingRequest` was `true`.
- **Commit fence** (`named-s2d5` + `daemon-hunk` + `v4-daemon` + Gc + U): **41 of 42** legs rc 0, including `named-s2d5-daemon` (22 PASS), `v4-daemon`, `race`, `build-pair`, `no-onboarding-caller`, `verifygate`, `broker-guard`, whole `daemon` (405 s) and `cmdworldd` (388 s), and `verify_ail`. `older-reader`'s one `--- FAIL` is its designed negative arm.
- **The one red:** `all` rc 1 on `host/broker` `TestExecLongReleaseAfterChildExitCommitsAndCollects` ("sandbox node did not exit before gate release", `exec_long_gate_test.go:106`, a 5 s bound, load average ≈ 7). `host/broker` has 0 lines in the diff. Re-run alone with `-count=5`: 5/5 PASS on `afccd718` and 5/5 PASS on `08c9a22b`. PR CI on `afccd718` was 4/4 green, including the host gate that runs `host/broker`. A load-class red; instance 1 (0 prior mentions of this test in the charter, log or index), so no row yet — a row is due at a second instance.
- **Scans:** the secret scan was clean (`verdict=clean`, `hits=0`, `control=ok`) on both branch patches, both commit messages and the PR body. The closing-keyword scan found 0 in each.

**Judge r1 (Agent `sonnet`): PASS 97, 0 blocking** (fidelity 24, gates 20, mutation 24, scope 15, safety 14). Every result came from the real `httptest` server.
- **Fidelity.** Each S2d5 requirement maps to an asserting line (`:523`–`:607`). The diff is additions only. The executor's PATCHED-RIG labelling is sound and the committed test does not depend on the patch.
- **Mutants.** 24 entries in `.judge/mut1.out`, all `build: OK`, 0 `COMPILE-ERROR`: 23 RED, 1 GREEN.
  - Killed: G1–G6 (G2–G4 as `(len(x) … && false) ||`, G6 as an early `len(d.onboardingDirs) == 0` 503), and its own: the Cookie half, the three predicates, the Host check and its 421, the `CrossOrigin` class, the media and fetch reasons, the cap at `64<<10-1`, the 413 and 503 statuses, the session 401, `null` accepted, and three helper checks (a row after a refusal, a changed credentials file, a body read before the Host refusal).
  - Survived: **M21**, `allowedApprovalOrigin` accepting `""`, which it labelled equivalent.
- **Controller reproduction:**
  - **(a) The raw log agrees with the summary.** 24 `build: OK`, 23 RED, 1 GREEN, 0 `COMPILE-ERROR`.
  - **(b) Its kills hold on the real server.** In a fresh extract of `afccd718` (`ctl-scratch/repro/repro.out`), each file restored by sha256, whole `TestOnboardingRequest` green before and after: G2 at `:548`, G5 at `:600`, G6 at `:606`, G1 at `:579`.
  - **(c) The survivor is NOT equivalent.** The judge reasoned that `len(origin) != 1` refuses an absent Origin, which is true, but a *present, empty* Origin has length 1. A probe test sending `r.Header["Origin"] = []string{""}` got 403 `CrossOrigin` unmutated and **200 with a draft row** under M21, while `origin` stayed green. Production is correct; the witness is missing (V4's `""` case deletes the header, so V4 does not pin it either).
- **Amendment E8**, binding on S2d6 and later:
  - (a) S2d6 owes M21's witness: a present-but-empty Origin → 403 `CrossOrigin`, zero rows, in `origin`;
  - (b) compiling forms: G2–G4 `(len(x) … && false) ||`, G6 an early `len(d.onboardingDirs) == 0` 503 before `readOperatorPOST`;
  - (c) a judge's "equivalent" is a claim: probe it with a request that reaches the mutated branch before accepting it.

**Gate 3b:**
- PR #1127 on the code commit `afccd718`: 4/4 green at attempt 1.
- PR #1127 on the head `b978b2aa`: 4/4 green at attempt 1 (run 50604233151; MERGEABLE CLEAN re-read on that head; marked ready, merged with `--match-head-commit`). origin/dev had moved to `1c7716f7` (#1128, a ui-polish episode in `host/surfacepage/` only, no file overlap) before the merge.
- Dev CI on the merge `849ce1ad`: 4/4 green at attempt 1 (run 50605771097, `push`).

**Ruled out:**
- That `all`'s `host/broker` red was this change: 0 lines in the diff, 5/5 alone on both trees, and CI's host gate green on the same commit.
- That the judge's M21 "equivalent" label could be banked: a present-but-empty Origin reaches the mutated branch and is accepted under it.
- That G2–G4 could be written as the plan's bare `false ||`: that leaves `origin`/`fetch`/`media` unused, a compile error (E6(b)), so both the executor and the judge used `(… && false) ||`.

**Retro:**
- **A judge's "equivalent" is a claim with the same status as its kills.** E3(c) and E6(e) made the loop read every kill line; nothing made it probe a survivor's label. The probe here took one 15-line test file and a 2-minute run, and it turned a "nothing to add" into an owed witness. E8(c) makes the probe routine.
- **`cp` of a runner keeps its mode.** 575's runner was 0644 and its log says "invoke it with `bash`"; I invoked it directly and lost one base run (rc 126, nothing executed). The S2d6 Next names the `chmod +x`.
- **Executor fence first, judge after.** Running the 42-leg commit fence alone and spawning the judge only after it finished kept the judge's mutants off a loaded box (575's carried rule); the one load-class red still came from `all` at load ≈ 7.

**Carried:**
- Mid-run re-check before the record: #1002 still holds only the one processed allowlisted directive (`IC_kwDOThhN288AAAABzJjpCg`), 0 new; origin/dev was our merge `849ce1ad` when the record slot was cut.
- **Addendum (iteration 576, after its record merged).** Carried from 575 and missed by the record (the third iteration running to miss a carried CI item: 569, 575, 576). Dev CI on 575's record merge `4bc6cbda` (run 50595473675, a docs-only merge) was red at both attempts, each time on the race job only, and differently:
  - attempt 1, race job 156118422463: `cmd/ailang-worldd` hit the 900 s per-package bound (`panic: test timed out after 15m0s`, `FAIL … 900.236s`); the same package took 632 s under race on `559adf25`. A row 154 headroom / row 267 AC8 instance, not a new row;
  - attempt 2 (`rerun --failed`), race job 156126013746: `scripts/marketingcheck` `TestMarketingCaptureFakeChromeSixShots/scheme` timed out at 120 s (`--- FAIL … (120.02s)`, `FAIL … 276.555s`). Instance 1 of a load-class red with no row yet; a row is due at a second instance;
  - not re-run a third time: the dev tip `08c9a22b` (the 575 addendum merge, tree ⊇ `4bc6cbda`, run 50596972064) went 4/4 green at attempt 1, and so did 576's merge `849ce1ad` (run 50605771097).

**Next:** row 269 **S2d′ · S2d6**: card and status GETs; O02 verbs still work (planned 174; pre-declared S2d6a/S2d6b split, the expected route at 1.74×). Before it routes:
- Re-estimate at 1.74× and check its mutant table against the base; D1 uses E1(e)'s compiling replacement.
- S2d6 owes two witnesses: E7(b) M-order (`GET …/oa-XYZ/confirm` → 400) and E8(a) M21 (a present-but-empty Origin → 403).
- Add a `named-s2d6` (or `named-s2d6a`/`b`) leg with a base negative control; runner edit 5's second half (one `ro.ReadOnboardingAction(`) and `build-pair`'s rename apply.
- `chmod +x` the copied runner; copy the executor's `.snap/` out before the commit fence (E7(e)); run the judge after the fence.

Then row 273 S2h per the directive order. Executor lane per the resolver. Keep-markers: `world-iter576` (runner) and `world-iter569` (plan trials).

## 577 — 2026-12-20 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2d′ · S2d6a LANDED (PR #1131): the onboarding status read (`GET /<id>/status.json`, read-only store open, one `ro.ReadOnboardingAction` call) and three `TestOnboardingRequest` children (`status`, `missing`, `methods`) plus the owed M-order and M21 witnesses, 103 lines, **S2d′ at 216 of 1,000**; executor `codex:gpt-6.2-sol` (recorder-patched rig, E7(d)); judge Agent `sonnet` r1 PASS 94, 0 blocking, on the real `httptest` server; the controller confirmed survivor X5 is a real gap and re-measured the judge's mis-anchored X10 → amendment E9 [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. A drafted onboarding action can now be read back by id: `status.json` projects it at the approval clock, `expired` once its window passes, without changing the store. An unknown id is 404 and a pre-v14 store is 503. The card (`GET /<id>`) stays 405 until S2d6b. Production still refuses every kind `503 OnboardingDisabled`, because `New` never sets `onboardingDirs`.

**Pick.** Row 269 S2d′ · S2d6, 576's **Next**. It is P1 in Mark's holiday reorder and first in the 2026-12-15 directive order (row 269 → row 273 S2h → 308 → 300).

- **Clause map:** 1.0 clauses 1–7 are MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Re-estimate (E1(a)):** 65 + 109 × 1.74 ≈ 255, above 225, so the pre-declared split was taken: **S2d6a** = the read handler with `status`, `missing`, `methods` and the two owed witnesses (re-estimate ≈140; landed 103); **S2d6b** = the card template with `card` and `verbs`.
- **Ledger:** 0 OPEN (`mission_decisions.sh --open` printed nothing).
- **Gate 0:**
  - Stamped first. `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 holds 1 allowlisted directive, already processed (id `IC_kwDOThhN288AAAABzJjpCg`); 0 are new.
  - Step 6a: rc 0, with 0 crash notices and 0 transcript notices since the watermark (single-watermark DEGRADED read, as at 543–576).
  - Inbox: no unread message addressed to `mission-world`.
  - Skill: SKILL.md and 12 of 13 resource files equal the driver's `origin/dev`; `gate-3-route.md` differs because the main ailang checkout is 88 behind, so the `origin/dev` copy was followed.
  - Not a rotation week (#1002, week of 2026-12-14).
- **Gate 1:**
  - origin/dev was `1ea57dc7` (#1130, 576's addendum). Its CI was in progress at Gate 1 and finished green (run `CI`, success). `9d53e55b` and `849ce1ad` were green.
  - **`1c7716f7`** (#1128, a world-ui-polish episode merge) **failed** on dev: run 50605063192, race job 156148432145, row 266's known flake `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision` (`episode_finish_surface_rig_test.go:410`, `cmd/ailang-worldd`). The two `DATA RACE` warnings in that job are the race detector's positive control. Carried below as a row 266 instance.
  - Local `dev` is behind, with unrelated attended edits (section9 / MCP workbench), so state was read from origin and all work ran in slots.
  - Open PRs from the account: #1028 and #1027 (attended website branches). Neither touches `host/`.
- **Orphan traces:** none. No `iter577` branches; every slot held 576's merged or detached state with 0 tracked-dirty files.

**Routing evidence:**
- **Bases.** Gate 1 base `1ea57dc7792890df96de0cfbee192e6ad8d95c18`@2026-12-20T10:09:40Z, re-measured at Gate 3 and the same. Slots: exec `exec-1` on `sprint/world-iter577-row269-s2d6a`; base `base-1` detached at `1ea57dc7`; judge `judge-1` at the sprint commit `7a59f598`. Gate 3b targets: the code commit `7a59f598` (CI'd early), then PR head `00f8455556650bf11d6faf12657d6c7262d3eebd`, then the merge `561bf27aba60e2866b8f03b30d2d0b59c84e94a8`. Gate 4 base: `561bf27aba60e2866b8f03b30d2d0b59c84e94a8`@2026-12-20T11:17:53Z (`mission-base.sh record gate4`; our merge).
- **Resolver (driver pin):**
  - `resolve-role-spawn.sh executor` → `recipe codex:gpt-6.2-sol declared:provider-pin`. `MISSION_OVER_RATION` was empty.
  - `resolve-role-spawn.sh evaluator` and `… evaluator --generator executor` → `agent-tool sonnet declared:alias-pin`. Sonnet is a different vendor from the OpenAI executor.
  - No designer or planner was due: the design r2 was quorum-reviewed and the S2d plan landed at 569.
- **Executor:** `codex:gpt-6.2-sol` through the codex lane recipe (`mission_scoped_run.sh codex-role -- codex exec … --sandbox workspace-write --add-dir` GOCACHE and GOMODCACHE, stdin `/dev/null`).
  - Probe rc 0 (`ok`). Directive `world-iter577/exec-scratch/directive-run1.md`, 18,204 B, delivery asserted ≥ 200 B, cap 1,800 s.
  - Its sandbox denies loopback binds, so the directive told it to verify on a recorder-patched copy and label each result PATCHED-RIG or UNINFORMATIVE UNDER SANDBOX (E7(d)).
  - Result: **rc 0, 501 s**, final message ending `STATUS: DONE`. 10 mutants (D4, D6, D6b, M-order, M21, O1–O5), all compiled and killed on its patched rig.
  - Its `.snap/` evidence was moved to `world-iter577/exec-scratch/snap-copy/` before any fence ran (E7(e)).
- **Evaluator:** Anthropic `sonnet` through the Agent tool (`subagent_type general-purpose`, `model sonnet`, foreground), as the resolver and the operator's standing request both specify. Slot `judge-1` at `7a59f598`. Directive `world-iter577/judge-scratch/directive-r1.md` (9,839 B), with no candidate finding from the controller. 19 tool calls, 241 s. It ran after the commit fence finished, not beside it.
- **Judge independence:** cross-vendor. The executor was OpenAI; the judge was Anthropic Sonnet; the controller is Anthropic Opus (a different model from the judge).
- **Token use:**
  - controller `claude-opus-5-5`: not reported;
  - executor `codex:gpt-6.2-sol`: 112,504 (codex `tokens used`);
  - evaluator `sonnet` (Agent tool): 78,002 (subagent usage).
- **Metered:** $0 of the $5 budget (codex and Agent-tool Sonnet are subscription lanes).
- **Operator's standing request.** It asks for the Agent tool for each role exactly as the routing table specifies. The resolver answered `agent-tool sonnet` for the evaluator, so the judge ran through the Agent tool. It answered `recipe codex:gpt-6.2-sol` for the executor, and the routing table runs a `provider:model` lane through its own recipe, not the Agent tool, so the executor ran through the codex recipe. No designer or planner was due. Every role spawned; nothing fell back.

**What landed (PR #1131; commits `7a59f598` code + tests and `00f84555` plan result + E9; merge `561bf27a`):**
- **`host/daemon/surface_onboarding_actions.go` (+22).** The sub-path switch gains `case r.Method == http.MethodGet && hasSuffix:`; only `GET /<id>/status.json` reaches it, because the suffix case before it refuses any other suffix with 404. `handleOnboardingRead` runs `readCtx`, `store.OpenCredentialsReadOnly`, `d.approveNow()` once, one `ro.ReadOnboardingAction(ctx, id, now)` and `writeApprovalJSON(200, onboardingStatusFor(row, now))`; errors go through the existing `onboardingError`.
- **`host/daemon/surface_onboarding_actions_test.go` (+78 −3):**
  - `status`: a drafted row's `status.json` equals `onboardingStatusFor` at the rig clock; at `ExpiresAt + 600` it projects `expired` with `terminalAt = expiresAt`; the credentials sha256, the row count and the stored row are unchanged by both GETs (the store journals in rollback mode, so a committed write changes the hashed file).
  - `missing`: an unknown valid id gives 404 `NotFound`; a v13 store (both v14 tables dropped, `user_version = 13`) gives 503 `Unavailable`.
  - `methods`: on an existing row, POST, PUT and DELETE on `/<id>` and `/<id>/status.json`, and GET `/<id>`, each give 405; the row is unchanged.
  - `family`: the base pin "GET `/<id>/status.json` → 405" is now 404 on the unknown id, and it carries E7(b)'s M-order witness (`GET …/oa-XYZ/confirm` → 400).
  - `origin`: carries E8(a)'s M21 witness (a present, empty `Origin` → 403 `CrossOrigin`, zero rows).
- **S2d plan:** "S2d6a result, judge r1 and amendment E9"; `.controller_amendments[]` E9.

**Runner** (`world-iter577/run-scratch/outside-s2.sh`, 1,084 lines, copied from `world-iter576/run-scratch/` with `probe/`, `bounded.py` and `sketch_count.py`, then `chmod +x`):
- `BASE_SHA` → `1ea57dc7`; `S` → iteration 577; `OLDER_SHA` stays `ffb2a018`; `daemon-hunk` keeps `fdf35317`.
- `named-s2d6a` = `named-s2d5` + `TestOnboardingRequest/{status,missing,methods}`.
- Runner edit 5, second half: `no-onboarding-caller` requires exactly one `ro.ReadOnboardingAction(` in `surface_onboarding_actions.go` and admits it there only, with a duplicated-read control (count 2) and a moved-read control (1 use in a copy of `surface_operator.go`). `build-pair` asserts its rename hit exactly one `ro.` call (E6(d)).
- **Base negative control** at `1ea57dc7`: `named-s2d6a` rc 3 naming exactly `status`, `missing` and `methods`; `no-onboarding-caller` rc 3 (allowed read calls 0); `build-pair` rc 3 (renamed read calls 0); `named-s2d5` green.
- **Executor-fence baseline** at the base, outside any sandbox: every line green except `onboarding_gate TestOnboardingRequest` (`false`).

**Controller checks (outside any sandbox, at `7a59f598`):**
- **Scope:** `git status` showed exactly the two files. Numstat production +22, test +78 −3 (103). Both sha256s equal the executor's `.snap/` copies.
- **Executor fence:** all 14 lines rc 0. `onboarding_gate TestOnboardingRequest` was `true`.
- **Commit fence** (`named-s2d6a` + `daemon-hunk` + `v4-daemon` + Gc + U): **42 of 42** legs rc 0 on the first pass, including `all`, whole `daemon` and `cmdworldd`, `race`, `build-pair`, `no-onboarding-caller` and `named-s2d6a-daemon` (25 PASS). `older-reader`'s one `--- FAIL` is its designed negative arm.
- **Scans:** the secret scan was clean (`verdict=clean`, `hits=0`, `control=ok`) on the branch patch, both commit messages and the PR body. The closing-keyword scan found 0 in each (control 1).

**Judge r1 (Agent `sonnet`): PASS 94, 0 blocking** (fidelity 24, gates 20, mutation 21, scope 15, safety 14). Every result came from the real `httptest` server.
- **Mutants.** `.judge/mut1.out` holds 23 entries: 20 `build: OK`, 3 `COMPILE-ERROR` (none credited; two rewritten and re-measured).
  - Killed: D4 (:649), D6 (:676), M-order on `family` (:380), M21 (:548), X2 read-error mapping (:661), X3 status code, X4 projection clock (:638), X6 an extra write (:649), X7/X7b with no suffix condition (:679/:378), X8 suffix check (:388), X9 404→410 (:661), X14 stale clock (:638).
  - Survived: X1 (the open-error mapping), X5 (a writer open instead of read-only), X11/X12 (`defer cancel`/`defer ro.Close` dropped: leaks with the same 200 body), X13 (HEAD routed to the read: base 405, mutant 200).
- **Controller reproduction** (a fresh extract of `7a59f598`, each file restored by sha256, final controls green):
  - **(a) Its kills hold on the real server:** D4 at `:649`, D6 at `:676`, M-order at `:380`, M21 at `:548`.
  - **(b) X5 is a real gap.** A probe test holds a second credentials writer open (`d.openConfirmationWriter()`) and GETs `status.json`: 200 unmutated, **503 `Busy`** under X5. No committed test sees it.
  - **(c) The judge's X10 measured the wrong function.** Its regex anchored on the GET arm's call site of `handleOnboardingRead`, so it rewrote `handleOnboardingRequest`'s `readCtx` (line 233); its "kill" at `:614` was the draft POST failing. Re-run on the read itself (line 262, anchored on the declaration): killed by `status` at `:635`, because `onboardingAccess` requires a deadline.
- **Amendment E9**, binding on S2d6b and later:
  - (a) S2d6b owes X5's witness: the card and status GETs return 200 while another credentials writer is held open; X5 named as a mutant.
  - (b) S2d6b owes X1's witness: a credentials path that does not exist gives `onboardingError`'s open-failure class and reason (measure first; the judge read 503 `Disconnected`), and the path stays absent.
  - (c) HEAD on `/<id>` and `/<id>/status.json` pinned at the base's 405, X13 named as a mutant.
  - (d) X11/X12 are accepted unwitnessed, not labelled equivalent.
  - (e) Anchor a mutant regex on the function's declaration (`func (d *Daemon) <name>(`), and check the printed line against the function meant before crediting a kill.

**Gate 3b:**
- PR #1131 on the code commit `7a59f598`: 4/4 green at attempt 1.
- PR #1131 on the head `00f84555`: 4/4 green at attempt 1 (run 50616219480) (MERGEABLE CLEAN re-read on that head; marked ready, merged with `--match-head-commit`).
- Dev CI on the merge `561bf27a`: 4/4 green at attempt 1 (run 50618189673, `push`).

**Ruled out:**
- That the judge's X10 kill could be credited as written: the printed diff's line was the POST handler's, not the read's. The read's own deadline is witnessed, measured separately.
- That X5 is harmless: under a held writer the mutant answers 503 where the read-only open answers 200.
- That X11/X12 can be witnessed over HTTP: the response is identical; they stay unwitnessed by name (E9(d)), not "equivalent".

**Retro:**
- **A mutant regex is an instrument, and it can measure the wrong function.** Anchoring on a name matched a call site; the judge's "kill" was real but belonged to another handler. Reading the printed line number against the intended function caught it in one re-run. E9(e) makes the declaration anchor routine.
- **E8(c)'s survivor probe paid again.** The judge did not call X5 equivalent, but no committed test saw it; a 30-line probe holding a writer turned it into an owed witness rather than a silent gap.
- **Executor fence first, judge after** held for a second iteration: 42/42 on the first pass with the judge spawned only after the fence finished.

**Carried:**
- **Row 266 instance:** dev CI on `1c7716f7` (#1128, ui-polish episode merge) failed the race job (run 50605063192, job 156148432145) on `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision` (`episode_finish_surface_rig_test.go:410`). 0 lines of this iteration touch it; Mark's ranking of row 266 is still owed (dashboard "Attended").
- Mid-run re-check before the record: #1002 still holds only the one processed allowlisted directive (`IC_kwDOThhN288AAAABzJjpCg`), 0 new; the `mission-world` inbox had no unread message; origin/dev was our merge `561bf27a` when the record slot was cut.

**Next:** row 269 **S2d′ · S2d6b**: the card (template, `card`, `verbs`; O02's normal Repos and Read verbs still work; D1–D3/D5 with E1(e)'s compiling D1). Before it routes:
- Re-estimate at 1.74× and check its mutant table's `old` text against the base.
- It owes E9(a) X5 (200 while a writer is held), E9(b) X1 (missing credentials path, path stays absent) and E9(c) HEAD → 405 with X13.
- Add a `named-s2d6b` leg with a base negative control; widen runner edit 5's read count if the card makes its own read.
- `chmod +x` the copied runner; copy the executor's `.snap/` out before the commit fence (E7(e)); run the judge after the fence; anchor mutant regexes on declarations (E9(e)).

Then S2e (confirm route), then row 273 S2h per the directive order. Executor lane per the resolver. Keep-markers: `world-iter577` (runner) and `world-iter569` (plan trials).

## 578 — 2026-12-20 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2d′ · S2d6b LANDED (PR #1133): the onboarding card (`GET /surface/onboarding-actions/<id>`, an `html/template` card under `setSurfaceHeaders` sharing the one read-only `ro.ReadOnboardingAction` call; a wrong or undecodable stored envelope is 409) and two `TestOnboardingRequest` children (`card`, `verbs`) plus E9's three owed witnesses (a held writer, an absent credentials path, HEAD), 170 lines, **S2d′ closes at 386 of 1,000**; executor `codex:gpt-6.2-sol` (recorder-patched rig, E7(d)); judge Agent `sonnet` r1 PASS 95, 0 blocking, on the real `httptest` server; the controller reproduced four kills and two of the four survivors (server-built card fields) → amendment E10 [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. A drafted or frozen onboarding action now has a card: kind, target and state, the checkout, and once frozen the review and the reviewed file, each escaped. Repos and the Read verbs still answer 200 beside it, and no onboarding GET writes. S2d′ is complete; S2d (866) and S2d′ (386) together deliver the draft and read routes. Production still refuses every kind `503 OnboardingDisabled`, because `New` never sets `onboardingDirs`.

**Pick.** Row 269 S2d′ · S2d6b, 577's **Next**. It is P1 in Mark's holiday reorder and first in the 2026-12-15 directive order (row 269 → row 273 S2h → 308 → 300).

- **Clause map:** 1.0 clauses 1–7 are MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Re-estimate (E1(a)):** production ≈ 43 + tests (≈ 36 planned + E9's three witnesses) at 1.74× ≈ 155, under 225, so it ran whole. A split point was declared (card and E9 first; `verbs` after) and was not needed.
- **Ledger:** 0 OPEN (`mission_decisions.sh --open` printed nothing).
- **Gate 0:**
  - Stamped first. `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 holds 1 allowlisted directive, already processed (id `IC_kwDOThhN288AAAABzJjpCg`); 0 are new.
  - Step 6a: rc 0, with 0 crash notices and 0 transcript notices since the watermark (single-watermark DEGRADED read, as at 543–577).
  - Inbox: no unread message addressed to `mission-world`.
  - Skill: SKILL.md and 12 of 13 resource files equal the driver's `origin/dev`; `gate-3-route.md` differs because the main ailang checkout is 91 behind, so the `origin/dev` copy was followed.
  - Not a rotation week (#1002, week of 2026-12-14).
- **Gate 1:**
  - origin/dev was `8142ab4b` (#1132, 577's record). Its CI was in progress at Gate 1; the S2d6a merge `561bf27a` before it was 4/4 green.
  - Local `dev` is 68 behind, with unrelated attended edits (section9 / MCP workbench), so state was read from origin and all work ran in slots.
  - Open PRs from the account: #1028 and #1027 (attended website branches). Neither touches `host/`.
- **Orphan traces:** none. No `iter578` branches; every slot held 577's merged or detached state with 0 tracked-dirty files.

**Routing evidence:**
- **Bases.** Gate 1 base `8142ab4b0b8603173a7b86aba41adb09ca133f06`@2026-12-20T12:09:43Z, re-measured at Gate 3 (`snap`) and the same. Slots: exec `exec-1` on `sprint/world-iter578-row269-s2d6b`; base `base-1` detached at `8142ab4b`; judge `judge-1` at the sprint commit `dda7e5ed`. Gate 3b targets: the code commit `dda7e5ed` (CI'd early), then PR head `266e43513c86fb8b812ccc997dac096267ca74ef`, then the merge `a4df58c5e830c10cde75e637d6283c98969e9125`. Gate 4 base: `a4df58c5e830c10cde75e637d6283c98969e9125`@2026-12-20T13:51:26Z (`mission-base.sh record gate4`; our merge).
- **Resolver (driver pin):**
  - `resolve-role-spawn.sh executor` → `recipe codex:gpt-6.2-sol declared:provider-pin`. `MISSION_OVER_RATION` was empty.
  - `resolve-role-spawn.sh evaluator` and `… evaluator --generator executor` → `agent-tool sonnet declared:alias-pin`. Sonnet is a different vendor from the OpenAI executor.
  - No designer or planner was due: the design r2 was quorum-reviewed and the S2d plan landed at 569.
- **Executor:** `codex:gpt-6.2-sol` through the codex lane recipe (`mission_scoped_run.sh codex-role -- codex exec … --sandbox workspace-write --add-dir` GOCACHE and GOMODCACHE, stdin `/dev/null`).
  - Probe rc 0 (`ok`). Directive `world-iter578/exec-scratch/directive-run1.md`, delivery asserted ≥ 200 B, cap 1,800 s.
  - Its sandbox denies loopback binds, so the directive told it to verify on a recorder-patched copy and label each result PATCHED-RIG or UNINFORMATIVE UNDER SANDBOX (E7(d)).
  - Result: **rc 0, 666 s**, final message ending `STATUS: DONE`. 12 mutants (D1–D3, D5, D6, X5, X1, X13, O1–O4), all compiled and killed on its patched rig.
  - Its `.snap/` evidence was moved to `world-iter578/exec-scratch/snap-copy/` before any fence ran (E7(e)); its two snapshot sha256s equal the committed files.
- **Evaluator:** Anthropic `sonnet` through the Agent tool (`subagent_type general-purpose`, `model sonnet`, foreground), as the resolver and the operator's standing request both specify. Slot `judge-1` at `dda7e5ed`. Directive `world-iter578/judge-scratch/directive-r1.md` (10,633 B), with no candidate finding from the controller. 21 tool calls, 341 s. It ran after the commit fence finished, not beside it.
- **Judge independence:** cross-vendor. The executor was OpenAI; the judge was Anthropic Sonnet; the controller is Anthropic Opus (a different model from the judge).
- **Token use:**
  - controller `claude-opus-5-5`: not reported;
  - executor `codex:gpt-6.2-sol`: 154,803 (codex `tokens used`);
  - evaluator `sonnet` (Agent tool): 79,185 (subagent usage).
- **Metered:** $0 of the $5 budget (codex and Agent-tool Sonnet are subscription lanes).
- **Operator's standing request.** It asks for the Agent tool for each role exactly as the routing table specifies. The resolver answered `agent-tool sonnet` for the evaluator, so the judge ran through the Agent tool. It answered `recipe codex:gpt-6.2-sol` for the executor, and the routing table runs a `provider:model` lane through its own recipe, not the Agent tool, so the executor ran through the codex recipe. No designer or planner was due. Every role spawned; nothing fell back.

**What landed (PR #1133; commits `dda7e5ed` code + tests and `266e4351` plan result + E10; merge `a4df58c5`):**
- **`host/daemon/surface_onboarding_actions.go` (+43 −6).** The sub-path switch's GET arm is now `case r.Method == http.MethodGet:` and passes `hasSuffix` as `statusJSON`; the suffix case before it still refuses any suffix but `status.json` with 404. The 405 reason is now "use GET for a card or status, or POST to request a draft"; HEAD keeps the 405. `onboardingCard` is the plan sketch's `html/template` (no script). `handleOnboardingRead` keeps the one read-only open and the one `ro.ReadOnboardingAction`; after the projection it writes the JSON for `status.json`, and otherwise builds the card — the checkout from the stored input, a present envelope decoded with `approval.DecodeOnboardingAction` (a decode error or `a.ID != row.ID` → 409 `Conflict`), then `setSurfaceHeaders` and `Execute`.
- **`host/daemon/surface_onboarding_actions_test.go` (+117 −4):**
  - `card`: a draft with checkout `/rig/<b>x</b>` renders 200 HTML with `surfaceCSP` and `nosniff`, the checkout escaped and no `<script`; the row is then frozen through `FreezeOnboardingDraft` with the review `<script>x</script>&` and a file holding `</pre>`, and the frozen card escapes all three; a stored envelope rewritten to another id gives 409, and so does a canonical envelope with an empty review (the fixture drops the `onboarding_immutable_review` trigger in its temporary store first).
  - `verbs`: `/surface/repos`, `/surface/profiles.json`, `/surface/presets.json` and `/surface/verb.json?q=profile+list` each give 200 (a bare `verb.json` is 400 `q is required` at the base); card and status GETs leave the credentials sha256 and row count unchanged, and both answer 200 while another credentials writer is held (E9(a)).
  - `missing`: an absent credentials path gives 503 `Disconnected` on the status and the card, and the path still does not exist after each (E9(b)).
  - `methods`: HEAD on `/<id>` and `/<id>/status.json` gives 405 with the approval headers and no `Allow` (E9(c)); the old "GET card → 405" pin is gone.
  - `family`: `GET /<id>` on the unknown id is now 404 `NotFound`; both reason constants carry the new text.
- **S2d plan:** "S2d6b result, judge r1 and amendment E10"; `.controller_amendments[]` E10.

**Runner** (`world-iter578/run-scratch/outside-s2.sh`, 1,085 lines, copied from `world-iter577/run-scratch/` with `probe/`, `bounded.py` and `sketch_count.py`, then `chmod +x`):
- `BASE_SHA` → `8142ab4b`; `S` → iteration 578; `OLDER_SHA` stays `ffb2a018`; `daemon-hunk` keeps `fdf35317`.
- `named-s2d6b` = `named-s2d6a` + `TestOnboardingRequest/{card,verbs}`. The card shares the one read, so `no-onboarding-caller` and `build-pair` are unchanged.
- **Base negative control** at `8142ab4b`: `named-s2d6b` rc 3 naming exactly `card` and `verbs`; `named-s2d6a`, `no-onboarding-caller` and `build-pair` green.
- **Executor-fence baseline** at the base, outside any sandbox: all 13 lines green except `onboarding_gate TestOnboardingRequest` (`false`).

**Controller checks (outside any sandbox, at `dda7e5ed`):**
- **Scope:** `git status` showed exactly the two files. Numstat production +43 −6, test +117 −4 (170). Both sha256s equal the executor's `.snap/` copies.
- **Executor fence:** all 13 lines rc 0. `onboarding_gate TestOnboardingRequest` was `true`. (577's record says "14 lines"; its fence file holds 13 `rc=` lines.)
- **Commit fence** (`named-s2d6b` + `daemon-hunk` + `v4-daemon` + Gc + U): **43 of 43** leg `.rc` files 0 on the first pass, including `all` (517 s), whole `daemon` and `cmdworldd`, `race`, `build-pair`, `no-onboarding-caller` and `named-s2d6b-daemon` (27 PASS). `older-reader`'s one `--- FAIL` is its designed negative arm.
- **Scans:** the secret scan was clean (`verdict=clean`, `hits=0`, `control=ok`) on the branch patch, the plan patch, both commit messages and the PR body. The closing-keyword scan found 0 in each (control 1).

**Judge r1 (Agent `sonnet`): PASS 95, 0 blocking** (fidelity 24, gates 20, mutation 22, scope 15, safety 14). Every result came from the real `httptest` server.
- **Mutants.** `.judge/mut1.out` holds 36 entries: 35 `build: OK`, 1 `COMPILE-ERROR` (M3, not credited; rewritten as M3b/M3c, both killed). A first X2 entry printed no diff and read "SURVIVED"; its re-run applied the edit and was killed, and only the re-run is credited.
  - Killed: D1 (as `template.HTML`, separately on checkout, review and artifact), D2, D3, D5, D6, X5 (`verbs` :793 and `missing`), X1, X13 (and a status-only variant, :692), a card GET that writes, headers after `Execute`, the read clock, the read-error mapping, the checkout decode, both envelope-guard conditions, the review, the artifact, the 405 reason, the GET arm and four template fields.
  - Survived: T5 (the state's reason text), T6 (the status link), T7 (the `<style>` element), T8 (the title's target). All four are server-built card fields; the judge filed them as real gaps, not equivalents.
- **Controller reproduction** (a fresh extract of `dda7e5ed`, each mutant anchored inside its declaration, the file restored by sha256, the whole `TestOnboardingRequest` green before and after):
  - **(a) Its kills hold on the real server:** D2 at `:760`, X5 at `:793`, X13 at `:692`, D3 at `:725`.
  - **(b) T8 and T6 survive.** T6 survives in a sharper form too: the status link's href rewritten to `/x`, not just removed. No test reads the card's title, link, reason or style.
- **Amendment E10**, binding on S2e and later:
  - (a) S2e (the confirm route, the next planned checkpoint on these files; V4's analogue added its ceremony to its card) pins the card's title (kind and target), the status link's href, the state's reason when set, and the `<style>` element carrying `surfacepage.OperatorStyle`, naming T5–T8 as mutants.
  - (b) HEAD is pinned by status and headers; a later HEAD witness must not rely on a HEAD body (the `methods` body branch runs only on the recorder).
  - (c) A mutant log entry without a printed diff is not a measurement.
  - (d) Each re-measured CI red is named in the result with its queue row.

**Gate 3b:**
- PR #1133 on the code commit `dda7e5ed`: the host gate was red at attempts 1 and 2 on two different known flakes, each in a package with no dependency on `host/daemon` (`go list -test -deps` → 0), and the other three gates were green each time:
  - attempt 1 (run 50624923603, job 156210634451): `host/broker` `TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential/…/exec_long.go/driver0`, "sandbox-start: cannot identify gated sandbox process" — **row 297**'s flake. Re-run alone, interleaved base/candidate/base/candidate at `-count=3`: 6/6 PASS on each; it also passed inside the candidate's `all` leg.
  - attempt 2 (job 156220305002): `scripts/marketingcheck` `TestMarketingSupervisorFakeDaemonCleanup/{shell-exit,shell-hup}`, "shell trap cleanup exceeded bound: 29.9s" — **row 254**'s flake (folded into row 258).
  - attempt 3 (run 50624923603): 4/4 green.
- PR #1133 on the head `266e4351`: 4/4 green at attempt 1 (run 50629943432).
- Dev CI on the merge `a4df58c5`: 4/4 green at attempt 1 (run 50631942868, `push`).

**Ruled out:**
- That the attempt-1 `host/broker` red is this change: the package's test binary has no dependency on `host/daemon`, and the test passed 6/6 alone on both the candidate and the base.
- That the judge's T5–T8 are equivalent: T6 and T8 reproduced as survivors on the real server, and each removes or rewrites a field a reader of the card sees.
- That the judge's first X2 entry was a survivor: it printed no diff, so no edit was applied.

**Retro:**
- **Two different known flakes on two attempts of one PR.** Rows 297 and 254/258 each cost one re-run here. Neither is new, but this is the first time both fired on one head; it belongs with Mark's pending ranking of the flake rows.
- **An executor fence miscount travelled into a record.** 577's "14/14" was 13 lines; reading the `rc=` count, not the prose, caught it. Count the `rc=` lines in the record.
- **A mutant log line without its diff reads like a result.** The judge's no-op X2 sat in the raw log as "SURVIVED". E10(c) makes the printed diff the condition for any credit.

**Carried:**
- #1002 still holds only the one processed allowlisted directive (`IC_kwDOThhN288AAAABzJjpCg`), 0 new; the `mission-world` inbox had no unread message; origin/dev was our merge `a4df58c5` when the record slot was cut.
- Row 297 instance (PR #1133 attempt 1) and row 254/258 instance (attempt 2), above. Mark's ranking of the flake rows is still owed (dashboard "Attended").

**Next:** row 269 **S2e** (the confirm POST route and HTTP cross-kind arms). Its plan has not been written: the S2 outline sizes it ≈820 (cap ≈950, extrapolated from `1aa6badc`), so the next fire is a planner run (plan-only iteration: planner per `derive-planner-lane.sh`, judge on the plan). The plan must carry E10(a)'s card witnesses (T5–T8), O04's confirm transport (double confirm, lost confirm reply, one counter use over HTTP), row 303's non-dependency (S2 collision table) and the QUICKSTART rebase rule over row 273 S2h. Then row 273 S2h → 308 (#996 first) → 300 per the directive order. Keep-markers: `world-iter578` (runner, now with `named-s2d6b`) and `world-iter569` (plan trials); `world-iter577` can go.

## 579 — 2026-12-20 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2e sprint plan LANDED (PR #1136): the onboarding confirm route and the HTTP cross-kind arms in S2e1–S2e4 (606 of 950) plus S2e′ · S2e5–S2e8 (666 of 950), inert in production behind the nil `onboardingDirs`; S2e1 trialled at 85, 11/11 mutants; planner `codex:gpt-6.3-astra`; judge Agent `sonnet` r1 PASS 92, 0 blocking, 11/11 S2e1 mutants re-killed on the real `httptest` server; amendment E1 [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a now has its S2e plan, the last S2 sub-sprint: the guarded `POST /surface/onboarding-actions/<id>/confirm`, still inert in production. The plan also covers the O04 confirm transport (a double confirm, a lost reply, one counter use), the O03 crossings in both directions (onboarding against V4 start and finish, mint and the allowance grant), and E10's four card witnesses. S2e1 is executor-ready.

**Pick.** Row 269 S2e planner run. It was 578's **Next**, P1 in Mark's holiday reorder, and first in the 2026-12-15 directive order (row 269 → row 273 S2h → 308 → 300). S2d′ closed at 578.

- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 0 OPEN (`mission_decisions.sh --open` printed nothing).
- **Gate 0:**
  - Stamped first. `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 holds 1 allowlisted directive, already processed (id `IC_kwDOThhN288AAAABzJjpCg`); 0 are new.
  - Step 6a: rc 0, 0 crash notices and 0 transcript notices since the watermark (single-watermark DEGRADED read, as at 543–578; the one transcript notice on #845 is outside the window).
  - Inbox: `mission-world` had no unread message.
  - Skill: SKILL.md and 12 of 13 resource files in the resolved symlink equal the driver's `origin/dev`. `gate-3-route.md` differs because the main ailang checkout is 93 behind. The pin worktree's copy (`$MISSION_DRIVER_ROOT`) equals `origin/dev` on all 14 files, and it is the copy that was followed.
  - Not a rotation week (#1002, week of 2026-12-14; a Sunday fire).
- **Gate 1:** origin/dev was `7eaadcf2` (#1135, 578's record). Its CI was in progress at Gate 1 (the S2d6b merge `a4df58c5` before it was 4/4 green). Local `dev` is 73 behind with unrelated attended edits (section9 / MCP workbench), so state was read from origin and all work ran in slots. Open PRs from the account: #1134 (`world/mission/world-ui-polish`, a Codex UI-polish run: no slot in this clone and outside this loop's branch naming, so not attributed here and left alone), #1028 and #1027 (attended website branches). None touches `design_docs/planned/`.
- **Orphan traces:** none. No `iter579` or `s2e` branch existed (`git log origin/dev --grep S2e` shows only row 273's S2e and the S2 plan's outline), and every slot held 578's merged or detached state with 0 tracked-dirty files.
- **Quorum-at-pick:** not due. The design r2 has a quorum artifact (`mc_quorum_gate2` rc 0 at 569), and this fire wrote a sprint plan, not a design.

**Routing evidence:**
- **Bases.** Gate 1 base `7eaadcf25aef069de44982ad912a26def3193cdf`@2026-12-20T14:14:54Z, re-measured at Gate 3 (`snap`, 14:16:03Z) and the same. Plan slot `plan-1` detached at it, then branch `sprint/world-iter579-row269-s2e-plan`; judge slot `judge-1` at the plan commit `84720221`. Gate 3b targets: PR head `f248d9dfe08b00ee408f1380998062de744300bd`, then merge `0b84e4d2`. Gate 4 base: `0b84e4d2f5ea65a85c98622731728b2f07611c55`@2026-12-20T15:08:41Z (`mission-base.sh record gate4`; our merge).
- **Resolver (driver pin):**
  - planner: `derive-planner-lane.sh design_docs/planned/w-ui-profile-propose-and-presets.md` → `codex:gpt-6.3-astra declared:planner-lane-default-pin`; `resolve-role-spawn.sh planner …` → `recipe codex:gpt-6.3-astra declared:planner-lane-default-pin`. `MISSION_OVER_RATION` and `MISSION_ROUTING_NOTE` were empty.
  - evaluator: `resolve-role-spawn.sh evaluator --generator planner` → `agent-tool sonnet declared:alias-pin`.
  - No designer (design r2 is landed) and no executor (plan-only fire) was due.
- **Planner:** `codex:gpt-6.3-astra` through the codex lane recipe, parameterized for the planner (`mission_scoped_run.sh codex-role -- codex exec … --sandbox workspace-write --add-dir` GOCACHE, GOMODCACHE and `world-iter579/plan-scratch`, `-C` the plan slot, stdin `/dev/null`). Probe rc 0 (`ok`). Directive `world-iter579/ctl-scratch/planner-directive.md` (12,495 B, delivery asserted ≥ 200 B), cap 1,800 s. Result: **rc 0, 1,273 s, not capped**, final message `STATUS: DONE`; it changed exactly the three planned paths. Its sandbox denies loopback binds, so its S2e1 trial ran on a recorder-patched rig and is labelled PATCHED-RIG.
- **Evaluator:** Anthropic `sonnet` through the Agent tool (`subagent_type general-purpose`, `model sonnet`, foreground, prompt opening `MISSION-ROLE: evaluator`), as the resolver and the operator's standing request both specify. Slot `judge-1` at `84720221`, outside any sandbox. Directive `world-iter579/ctl-scratch/judge-directive-r1.md`, with no candidate finding from the controller. 37 tool calls, 241 s. Report `world-iter579/judge-scratch/REPORT-r1.md`; the slot was clean afterwards.
- **Judge independence:** cross-vendor. The planner was OpenAI; the judge was Anthropic Sonnet; the controller is Anthropic Opus (a different model from the judge).
- **Token use:**
  - controller `claude-opus-5-5`: not reported;
  - planner `codex:gpt-6.3-astra`: 264,010 (codex `tokens used`, printed `264.010`);
  - evaluator `sonnet` (Agent tool): 131,192 (subagent usage).
- **Metered:** $0 of the $5 budget (codex and Agent-tool Sonnet are subscription lanes).
- **Operator's standing request.** It asks for the Agent tool for each role exactly as the routing table specifies. The resolver answered `agent-tool sonnet` for the evaluator, so the judge ran through the Agent tool. It answered `recipe codex:gpt-6.3-astra` for the planner, and the routing table runs a `provider:model` lane through its own recipe, not the Agent tool, so the planner ran through the codex recipe. No designer or executor was due. Every role spawned; nothing fell back.

**What landed (PR #1136; commits `84720221` plan r1 and `f248d9df` judge r1 + E1; merge `0b84e4d2`):**
- **`w-ui-profile-propose-and-presets-s2e-sprint-plan.md` + `sprint_w-ui-profile-propose-and-presets-s2e.json` (new), and one sentence in the S2 plan's S2e outline.**
- **Allocation:** S2e1 115 (the confirm body decoder + E10's card witnesses), S2e2 155 (frozen review and passkey fixture), S2e3 197 (the confirm POST, the only big production checkpoint, + the inert round trip), S2e4 139 (O02 guard order) → S2e 606 of 950 (788 stressed); S2e′ · S2e5 173 (proof refusals, binding, fresh clock), S2e6 155 (O04 confirm transport and exact replay), S2e7 176 (O03 V4 start and finish), S2e8 162 (O03 mint and allowance grant) → 666 of 950 (913 stressed). Pre-declared a/b splits for S2e3, S2e5 and S2e7.
- **Measured cost (planner, re-run by the judge):** first-parent numstat of the nine S2d-family merges excluding `design_docs/`: production 326 → 347 (**1.06×**), tests 661 → 905 (**1.37×**), lower than S2c's 1.74×.
- **Plan decisions:** only `POST /<id>/confirm` is added, inside the existing wrapper; it reuses `readOperatorPOST` with the 20 KiB approve-body cap and V4's guard order; after the guards and decode, a nil `onboardingDirs` gives 503 `OnboardingDisabled` before `humanMu`, any lookup or any writer; the read-only preflight calls `authority.JudgeOnboardingAction`, and the store's `ConfirmOnboarding` independently verifies, consumes the passkey and CASes in one transaction (no counter advance or second CAS in HTTP); evidence assertions are observations (sha256 and row counts), never seeded writes; the crossings hold whether or not row 303 lands; no QUICKSTART text (row 273 S2h has not landed; the routes are off in production; the rebase rule carries to S3).
- **Premises found false (planner):** the S2 outline's ≈820 is too low; S2d's measured test ratio differs from S2c's 1.74×; the allowance grant's judging moved to `surface_allowances.go:526`; V4 start and finish share one handler; origin construction can open credentials before the disabled check; only `unavailable` carries a projection reason; `ConfirmOnboarding` takes raw assertion bytes; the runner's inherited name-count floor and private authority rename probe need adjustment.
- **Trial (planner, scratch, PATCHED-RIG):** S2e1 at 85 (14 production, 71 test); 11/11 mutants compiled and killed on the named children with applied diffs logged; the request family ×10 under `-race`.

**Judge r1 (Agent `sonnet`): PASS 92, 0 blocking** (fidelity 23, premises 19, executability 22, budget 14, safety 14).
- Premises: 197 of 197 quoted `path:line` citations matched at `7eaadcf2`. It re-measured the `1aa6badc` stats, the `daemon.go` numstat and the nine merge ids, re-ran the cost command and re-added every total (stress 1,701; largest per-checkpoint stress 241 < 250).
- **On the real `httptest` server:** `s2e1.patch` applies to the base; `TestOnboardingRequest` passes with 30 tests; all 11 S2e1 mutants (B1–B7, T5–T8) were killed on their named children at the plan's lines, each with its diff printed. S2e2–S2e8 were judged by reading.
- Non-blocking: (1) X1–X8 are one shared W6 edit; (2) no handler mutant for the first-use projected-expiry 409 or draft/cancelled 409 beyond J10; (3) `cardReason` hand-builds the card struct; (4) `decodeOnboardingConfirm` is unused in production between S2e1 and S2e3; (5) runner edits 2–4 are prose; (6) B6 edits `host/surfacepage/approve_model.go` in scratch; (7) it did not re-run the plan's G-override rc claim.
- **Controller reproduction** (fresh extract of `7eaadcf2` + `s2e1.patch`, real server, `world-iter579/ctl-scratch/repro.sh`): the three new children green; **T6** (the status anchor's href → `/x`, line 270) and **T8** (`{{.Status.Target}}` removed from the title, line 265) each red `cardFields` with the diff printed; file restored by sha256, children green again. Note (4) measured: World CI has no `unused`/lint gate (`grep -E 'go vet|golangci|staticcheck|unused'` over `.github/` and `scripts/verify_go.sh` = 0, control `go build` = 3), and `go vet ./host/daemon` is rc 0 on the trial tree.
- **Amendment E1** (in the plan and `.controller_amendments[]`): (a) S2e7/S2e8 add one arm-specific mutant per receiving route beyond the shared W6 edit; (b) S2e5 adds handler mutants for the first-use projected-expiry 409 Expired and for draft/cancelled admitted as requested (409 Conflict); (c) S2e3 factors the card builder into one private helper and rebinds `cardReason` to it; (d) the unused decoder between S2e1 and S2e3 is accepted; (e) the controller writes runner edits 2–4 as diffs with positive and negative controls, and re-runs the G-override claim, before S2e3 routes; (f) B6's `approve_model.go` edit is scratch-only and restored byte-identical; (g) E10(c) and E10(d) carry.

**Controller checks:** both artifacts present, `jq -e .` on the JSON, 0 `MILESTONE_ID`/`auto-parse failed` placeholders, the plan names the design doc; the slot changed only the three planned paths; the JSON edit for E1 changed only its last line; closing-keyword scan 0 on both commit messages and the PR body (control 1); secret scan clean (`verdict=clean`, `hits=0`, `control=ok`) on the branch patch, the messages and the PR body.

**Gate 3b:** PR #1136 head `f248d9df`: 4/4 green at attempt 1 (run 50639312978); merged with `--match-head-commit` as `0b84e4d2`. Dev CI on the merge `0b84e4d2`: 4/4 green at attempt 1 (run 50641752835, `push`). Docs-only change.

**Ruled out:**
- That the unused `decodeOnboardingConfirm` between S2e1 and S2e3 would red CI: World CI has no `unused` or lint gate, and `go vet` is clean on the trial tree.
- That the planner's PATCHED-RIG trial overstated the S2e1 kills: the judge re-killed all 11 on the real server, and the controller re-killed T6 and T8 there.
- That E1's findings needed a round-2 planner. None is blocking, none changes the design, and each has a concrete fix applied at routing time.

**Retro:**
- **A codex planner finished a full plan with a trial inside the 30-minute cap** (1,273 s, against the 2,004 s an opus planner took at 569). The directive's "write both files by minute 15, then trial" ordering meant a cap would still have left a complete plan.
- **The planner sandbox needs the scratch directory as an `--add-dir`.** The gate-3 planner recipe lists only the Go caches; a directive that puts trials in `~/.ailang/state/<iter>/plan-scratch` must grant it, or the trial cannot write. Instance 1; noted for the fleet if it recurs.

**Carried:**
- #1002 still holds only the one processed allowlisted directive (`IC_kwDOThhN288AAAABzJjpCg`), 0 new; the `mission-world` inbox had no unread message; origin/dev was our merge `0b84e4d2` when the record slot was cut.
- From 578: the row 297 instance (PR #1133 attempt 1) and the row 254/258 instance (attempt 2) are recorded there. Mark's ranking of the flake rows is still owed (dashboard "Attended").

**Next:** row 269 **S2e1** (the confirm body decoder and E10's card witnesses, 115 planned, test-heavy; re-estimate at the measured 1.37× test ratio before routing). Executor per `resolve-role-spawn.sh executor`; a codex executor verifies on a recorder-patched copy (E7(d)) and the controller re-runs every socket gate and a sample of kills on the real server. The runner needs a `named-s2e1` leg with a base negative control (fails at the base for `confirmBody`, `cardFields`, `cardReason` only). Then S2e2–S2e4, then S2e′; E1(e)'s runner diffs are due before S2e3. Then row 273 S2h → 308 (#996 first) → 300 per the directive order. Keep-markers: `world-iter579` (S2e plan trials, `s2e1.patch`), `world-iter578` (runner, `named-s2d6b`) and `world-iter569`.

## 580 — 2026-12-20 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2e · S2e1 LANDED (PR #1138): the private confirm-body decoder `decodeOnboardingConfirm` (key set closed by `approval.DecodeOperatorObject`, then `surfacepage.ParseApproveBody`, then an object assertion of at most 16 KiB kept byte-for-byte) and three `TestOnboardingRequest` children (`confirmBody`, `cardFields`, `cardReason`) closing S2d amendment E10's T5–T8; 126 lines, **S2e at 126 of 950**; executor `codex:gpt-6.2-sol` (PATCHED-RIG, 15/15 mutants); judge Agent `sonnet` r1 PASS 91, 0 blocking, 24 mutants on the real `httptest` server; the controller re-killed T6 and B3 → amendment E2 [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a's last sub-sprint, S2e, has its first checkpoint: the body grammar the confirm POST will use, and the card's server-built fields pinned (the gap the S2d6b judge found). Production stays inert: nothing calls the decoder until S2e3.

**Pick.** Row 269 S2e1. It was 579's **Next**, P1 in Mark's holiday reorder, and first in the 2026-12-15 directive order (row 269 → row 273 S2h → 308 → 300).

- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 0 OPEN (`mission_decisions.sh --open` printed nothing).
- **Gate 0:**
  - Stamped first. `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 holds 1 allowlisted directive, already processed (id `IC_kwDOThhN288AAAABzJjpCg`); 0 are new.
  - Step 6a: rc 0, 0 crash notices and 0 transcript notices since the watermark (single-watermark DEGRADED read, as at 543–579; the one transcript notice on #845 is outside the window).
  - Inbox: `mission-world` had no unread message.
  - Skill: SKILL.md and 12 of 13 resource files in the resolved symlink equal the driver's `origin/dev`. `gate-3-route.md` differs because the main ailang checkout is 93 behind. The pin worktree (`$MISSION_DRIVER_ROOT`, `84301fbb` = the driver's origin/dev) equals `origin/dev` on all 14 files, and the origin copy of `gate-3-route.md` is the one that was followed.
  - Not a rotation week (#1002, week of 2026-12-14; a Sunday fire).
- **Gate 1:** origin/dev was `58a4ad40` (#1137, 579's record). **Its CI was red at attempt 1** on `go host build + test gate` only: `scripts/marketingcheck` `TestMarketingCaptureFakeChromeSixShots/inventory-pass-b` hit its 120 s deadline (`capture_test.go:366`, `rc=-1`; job 156275952998, run 50645788797). That is row 247's load-class deadline flake (folded into row 258). The merge tree `bd2f1661` is byte-identical to its parent `faee41a0`, which was 4/4 green, and the diff was `design_docs/` only. `rerun --failed` → **attempt 2 4/4 green**. Local `dev` is 78 behind with unrelated attended edits (section9 / MCP workbench), so state was read from origin and all work ran in slots. Open PRs from the account: #1134 (`world/mission/world-ui-polish`, not this loop's; left alone), #1028 and #1027 (attended website branches).
- **Orphan traces:** none. No `iter580` branch or state directory existed; the only `s2e1` branch is row 273's from iteration 515. Every slot held 578/579's merged or detached state.
- **Quorum-at-pick:** not due. The design r2 has a quorum artifact (569), and this fire executed a planned checkpoint.

**Routing evidence:**
- **Bases.** Gate 1 base `58a4ad4036dab22fd3b8d0a330638f30f63835cc`@2026-12-20T16:14:48Z, re-measured at Gate 3 (`snap`, 16:16:04Z) and the same. Slots: exec `exec-1` on `sprint/world-iter580-row269-s2e1`; base `base-1` detached at `58a4ad40`; judge `judge-1` at the sprint commit `588e1444`. Gate 3b targets: the code commit `588e1444` (CI'd early), then PR head `016bfd029f85667bf45e0db20ab7139f16a95dc6`, then the merge `090b8c8b`. Gate 4 base: `090b8c8bfa4956adac726907e5f38ff9ac0989ff`@2026-12-20T17:36:27Z (`mission-base.sh record gate4`; our merge).
- **Resolver (driver pin):**
  - `resolve-role-spawn.sh executor` → `recipe codex:gpt-6.2-sol declared:provider-pin`. `MISSION_OVER_RATION` and `MISSION_ROUTING_NOTE` were empty.
  - `resolve-role-spawn.sh evaluator` → `agent-tool sonnet declared:alias-pin`. Sonnet is a different vendor from the OpenAI executor.
  - No designer or planner was due: the design r2 was quorum-reviewed and the S2e plan landed at 579.
- **Executor:** `codex:gpt-6.2-sol` through the codex lane recipe (`mission_scoped_run.sh codex-role -- codex exec … --sandbox workspace-write --add-dir` GOCACHE and GOMODCACHE, stdin `/dev/null`).
  - Probe rc 0 (`ok`). Directive `world-iter580/exec-scratch/directive-run1.md`, delivery asserted ≥ 200 B, cap 1,800 s.
  - Its sandbox denies loopback binds, so it verified on a copy carrying the planner's `rig.patch` and labelled those results PATCHED-RIG.
  - Result: **rc 0, 531 s**, final message ending `STATUS: DONE`. 15 mutants (B1–B7, T5–T8, four of its own), all compiled and killed on its patched rig.
  - Its `.snap/` evidence was moved to `world-iter580/exec-scratch/snap-copy/` before any fence ran; its two snapshot sha256s equal the committed files.
- **Evaluator:** Anthropic `sonnet` through the Agent tool (`subagent_type general-purpose`, `model sonnet`, foreground, prompt opening `MISSION-ROLE: evaluator`), as the resolver and the operator's standing request both specify. Slot `judge-1` at `588e1444`, outside any sandbox. Directive `world-iter580/judge-scratch/directive-r1.md` (10,035 B), with no candidate finding from the controller. 20 tool calls, 351 s. It ran after the commit fence finished, not beside it.
- **Judge independence:** cross-vendor. The executor was OpenAI; the judge was Anthropic Sonnet; the controller is Anthropic Opus (a different model from the judge).
- **Token use:**
  - controller `claude-opus-5-5`: not reported;
  - executor `codex:gpt-6.2-sol`: 114,675 (codex `tokens used`, printed `114.675`);
  - evaluator `sonnet` (Agent tool): 87,154 (subagent usage).
- **Metered:** $0 of the $5 budget (codex and Agent-tool Sonnet are subscription lanes).
- **Operator's standing request.** It asks for the Agent tool for each role exactly as the routing table specifies. The resolver answered `agent-tool sonnet` for the evaluator, so the judge ran through the Agent tool. It answered `recipe codex:gpt-6.2-sol` for the executor, and the routing table runs a `provider:model` lane through its own recipe, not the Agent tool, so the executor ran through the codex recipe. No designer or planner was due. Every role spawned; nothing fell back.

**What landed (PR #1138; commits `588e1444` code + tests and `016bfd02` plan result + E2; merge `090b8c8b`):**
- **`host/daemon/surface_onboarding_actions.go` (+16).** `decodeOnboardingConfirm(raw []byte) (surfacepage.ApproveBody, error)`: `approval.DecodeOperatorObject(raw, &fields, "v", "digest", "webauthn")`, then `surfacepage.ParseApproveBody(raw)`, then a refusal when the assertion is empty, does not start with `{`, or is longer than `approval.MaxPasskeyResponseBytes` (16 << 10). Every refusal returns the zero body. No route, dispatch or store change.
- **`host/daemon/surface_onboarding_actions_test.go` (+110):**
  - `confirmBody`: 24 cases. Accepted: exact inner bytes with whitespace, exactly 16384 bytes, `{}`. Refused with the zero body (`reflect.DeepEqual`): 16385 bytes, invalid UTF-8, NUL, trailing JSON, duplicate top-level and nested keys, an alias, an unknown key, a missing assertion, wrong type and version, short and uppercase digests, null/array/string/number assertions, `sshsig` alone and as `null` beside `webauthn`, `dismiss` true and false.
  - `cardFields`: for both draft kinds on fresh rigs, `#onboarding-title` = kind and target, `#onboarding-state` = the projection, the status anchor's `href` = the drafted `statusHref`, one `<style>` equal to `surfacepage.OperatorStyle` and no external stylesheet; evidence and row count unchanged across the GET.
  - `cardReason`: the real `onboardingCard` template, fed an in-memory row with an invalid kind, renders `unavailable · invalid stored action identity`; all ten valid states, including projected expiry, have no reason.
- **S2e plan:** "S2e1 result, judge r1 and amendment E2"; `.controller_amendments[]` E2.

**Runner** (`world-iter580/run-scratch/outside-s2.sh`, copied from `world-iter578/run-scratch/` with `probe/`, `bounded.py` and `sketch_count.py` (its sha256 `3c0a30f7…` matched the plan's citation), then `chmod +x`; edit script `edit580.py`):
- `BASE_SHA` → `58a4ad40`; `S` → iteration 580; `families()` covers `named-s2e*`.
- `named-s2e1` = `named-s2d6b` + `TestOnboardingRequest/{confirmBody,cardFields,cardReason}`. S2e1 adds no store call, so `no-onboarding-caller` and `build-pair` are unchanged. Runner edits 2–4 are due before S2e3 (E1(e)).
- **Base negative control** at `58a4ad40`: `named-s2e1` rc 3 naming exactly `confirmBody`, `cardFields` and `cardReason`; `named-s2d6b`, `no-onboarding-caller` and `build-pair` green.
- **Executor-fence baseline** at the base, outside any sandbox: all 14 lines green except `onboarding_gate TestOnboardingRequest` (`false`).

**Controller checks (outside any sandbox, at `588e1444`):**
- **Scope:** `git status` showed exactly the two files. Numstat production +16, test +110 (126). Both sha256s equal the executor's `.snap/` copies. `host/surfacepage/approve_model.go` (B6's file) is untouched.
- **Executor fence:** all 14 lines rc 0. `onboarding_gate TestOnboardingRequest` was `true`.
- **Commit fence** (`named-s2e1` + `daemon-hunk` + `v4-daemon` + Gc + U): **42 of 42** leg `.rc` files 0 on the first pass, including `all` (521 s), whole `daemon` and `cmdworldd`, `race`, `build-pair`, `no-onboarding-caller` and `named-s2e1-daemon` (REQUEST-FAMILIES 29).
- **Scans:** the secret scan was clean (`verdict=clean`, `hits=0`, `control=ok`) on the branch patch, the plan patch, both commit messages and the PR body. The closing-keyword scan found 0 in each.

**Judge r1 (Agent `sonnet`): PASS 91, 0 blocking** (fidelity 23, gates 20, mutation 22, scope 15, safety 11).
- Gates on the real server: `TestOnboardingRequest` 30 passes (root + 29 children); six named daemon tests pass; `-race -count=10` ok; static checks clean.
- 24 mutants, all compiled: B1–B7, T5–T8 killed on their children; its own O1, O2, O4, O6, O7, O10, O11, O12 and O13b killed. O3 (decoders swapped), O5 (`ParseApproveBody`'s error returns its body), O8 (`len == 0` guard dropped) and O9 (whitespace-tolerant object check) survived and were shown equivalent with a 20-input probe matching the base output. Its O13 never wrote (the store refused) and was replaced by O13b (a GET inserting a row: killed at `:876`).
- Non-blocking: (1) the plan's kill coordinates were estimates; (2) the plan's "close the key set before `ParseApproveBody`" order is unobservable (O3); (3) whitespace around the outer body is accepted, and S2e3 may want to bound it. It also noted the 16 KiB limit is the shared `approval.MaxPasskeyResponseBytes`, pinned by the test's literals (O6/O7 killed), and that `cardFields` checks wiring rather than the projection.
- **Controller reproduction** (fresh extract of `588e1444`, real server, `world-iter580/ctl-scratch/repro.sh`): **T6** (status anchor `href` → `/x`, line 270) reds `cardFields` at `:869`; **B3** (`>` → `>=` on the limit, line 326) reds `confirmBody` at `:842`; restored by sha256 (330 lines), both children green again. The judge's raw log `.judge/mut1.out` carries a build line for all 24 mutants and the kill lines its summary cites.
- **Amendment E2** (in the plan and `.controller_amendments[]`): (a) S2e3 or S2e4 states and pins the confirm route's answer for whitespace around the outer body; (b) decoder order is unobservable, no witness owed; (c) the shared 16 KiB constant is accepted, pinned by the literals; (d) `cardFields` checks wiring and E1(c) still binds at S2e3; (e) measured kill lines `confirmBody` `:839`/`:842`, `cardFields` `:865`/`:869`/`:873`/`:876`, `cardReason` `:892`/`:903`.

**Gate 3b:** The code commit `588e1444` was pushed first (PR #1138 opened at it): 4/4 green at attempt 1 (run 50650399543). PR head `016bfd02` (the plan result, `design_docs/` only): attempt 1 was red on `go host build + test gate` only — `host/broker` `TestSeedRestartIgnoresASurvivingOldCopy/survivor` at `exec_seed_test.go:656` ("the old staging dir survived the restart"; job 156302501705), row 259's seed-restart flake, in a package with no `host/daemon` dependency on an increment that changes no Go. `rerun --failed` → attempt 2 4/4 green (run 50654268261). Merged with `--match-head-commit 016bfd02` as `090b8c8b`. PR #1134 (`world/mission/world-ui-polish`, not this loop's) had merged into dev at 17:15Z as `abc23f36`, so the merge sits on it; it changed `host/surfacepage/app/ui-feedback.js` and `ui_feedback_test.go` only, no file shared with this sprint. **Dev CI on the merge `090b8c8b`: 4/4 green at attempt 1 (run 50657651000, `push`).**

**Ruled out:**
- That 579's record merge broke dev: its tree is byte-identical to the 4/4-green parent, the red was row 247/258's 120 s capture deadline in `scripts/marketingcheck`, and attempt 2 was green.
- That the executor's PATCHED-RIG kills overstated the tests: the judge re-killed all eleven planned mutants on the real server and the controller re-killed T6 and B3 there.
- That B6's scratch edit leaked: the commit touches only the two planned files.

**Retro:**
- **The plan's fence and runner carried over cleanly.** The 578 runner needed one edit script (six replacements), and its sha256 matched the plan's citation before editing, so the base negative control ran first time.
- **A judge's own mutant can be inert.** The judge's O13 (a GET that writes) never wrote because the store refused it, and the judge caught that itself and replaced it with O13b. The controller's directive already demands an applied diff and a kill line per mutant; the extra lesson is that a "survived" write mutant needs proof the write happened. Instance 1; noted only.

**Carried:**
- #1002 still holds only the one processed allowlisted directive (`IC_kwDOThhN288AAAABzJjpCg`), 0 new; the `mission-world` inbox had no unread message at Gate 0. Re-checked right before this record: #1002 still 0 new directives; `mission-world` inbox no unread message; origin/dev was our merge `090b8c8b` when the record slot was cut.
- From 580's Gate 1: the dev red on `58a4ad40` (row 247/258 `TestMarketingCaptureFakeChromeSixShots/inventory-pass-b`, attempt 1) is recorded here; it is another instance for row 258's flake tail. Mark's ranking of the flake rows is still owed (dashboard "Attended").

**Next:** row 269 **S2e2** (the frozen review and passkey fixture, 155 planned, test-only; re-estimate at 1.37× before routing). Executor per `resolve-role-spawn.sh executor`; a codex executor verifies on a recorder-patched copy and the controller re-runs every socket gate and a sample of kills on the real server. The runner needs a `named-s2e2` leg (missing exactly `confirmFixture` and `confirmReview` at the base). Then S2e3 (E1(c) shared card builder; E1(e) runner edits 2–4 as diffs with controls and the G-override re-run first; E2(a) outer whitespace), S2e4, then S2e′. Then row 273 S2h → 308 (#996 first) → 300 per the directive order. Keep-markers: `world-iter580` (runner with `named-s2e1`), `world-iter579` (S2e plan trials, `rig.patch`, `mutate.py`) and `world-iter569`.

## 581 — 2026-12-20 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2e · S2e2 LANDED (PR #1140): test-only — the reusable frozen-action fixture `newFrozenOnboarding` (each kind drafted over HTTP, frozen by `FreezeOnboardingDraft` in the test writer, signed by a virtual passkey from the frozen row at count 2), a read-only evidence helper, `newOnboardingHTTPDirs`, and `TestOnboardingRequest` children `confirmFixture` and `confirmReview`; 225 lines, **S2e at 351 of 950**; executor `codex:gpt-6.2-sol` (PATCHED-RIG, 11/11 mutants); judge Agent `sonnet` r1 PASS 93, 0 blocking, on the real `httptest` server; the controller reproduced survivor O5 and its one-line kill → amendment E3 [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. S2e's second checkpoint gives the confirm route (S2e3) and every later checkpoint a frozen, signed onboarding action for both kinds, a judged positive proof that does not consume the key, and one evidence helper to compare before and after each request. Production is untouched.

**Pick.** Row 269 S2e2. It was 580's **Next**, P1 in Mark's holiday reorder, and first in the 2026-12-15 directive order (row 269 → row 273 S2h → 308 → 300).

- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 0 OPEN (`mission_decisions.sh --open` printed nothing).
- **Gate 0:**
  - Stamped first. `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 holds 1 allowlisted directive, already processed (id `IC_kwDOThhN288AAAABzJjpCg`); 0 are new.
  - Step 6a: rc 0, 0 crash notices and 0 transcript notices since the watermark (single-watermark DEGRADED read, as at 543–580; the one transcript notice on #845 is outside the window).
  - Inbox: `mission-world` had no unread message.
  - Skill: SKILL.md and 12 of 13 resource files in the resolved symlink equal the driver's `origin/dev`. `gate-3-route.md` differs because the main ailang checkout is 93 behind. The pin worktree (`$MISSION_DRIVER_ROOT`) copy of `gate-3-route.md` equals `origin/dev`, and that copy was followed.
  - Not a rotation week (#1002, week of 2026-12-14; a Sunday fire).
- **Gate 1:** origin/dev was `388d71d3` (#1139, 580's record): 4/4 check-runs green. Local `dev` is 84 behind with unrelated attended edits (section9 / MCP workbench), so state was read from origin and all work ran in slots. Open PRs from the account: #1028 and #1027 (attended website branches).
- **Orphan traces:** none. No `iter581` branch or state directory existed; every slot was clean at 580's merged or detached state; the only `s2e2` PRs are row 273's (#968/#969, iteration 516).
- **Quorum-at-pick:** not due. The design r2 has a quorum artifact (569), and this fire executed a planned checkpoint.

**Routing evidence:**
- **Bases.** Gate 1 base `388d71d3d9d7d8f921afeee03731f76d5506c515`@2026-12-20T18:38:01Z, re-measured at Gate 3 (`snap`, 18:39:01Z) and the same. Slots: exec `exec-1` on `sprint/world-iter581-row269-s2e2`; base `base-1` detached at `388d71d3`; judge `judge-1` at the sprint commit `6aed04c5`. Gate 3b targets: the code commit `6aed04c5` (CI'd early), then PR head `8781405da92aaf2d3b44d17adcc811afe42606c0`, then the merge `6251eee5`. Gate 4 base: `6251eee5c43a6241a046c8bb846fd8b16ae7a7b2`@2026-12-20T19:56:59Z (`mission-base.sh record gate4`; our merge).
- **Resolver (driver pin):**
  - `resolve-role-spawn.sh executor` → `recipe codex:gpt-6.2-sol declared:provider-pin`. `MISSION_OVER_RATION` and `MISSION_ROUTING_NOTE` were empty.
  - `resolve-role-spawn.sh evaluator` → `agent-tool sonnet declared:alias-pin`. Sonnet is a different vendor from the OpenAI executor.
  - No designer or planner was due: the design r2 was quorum-reviewed and the S2e plan landed at 579.
- **Executor:** `codex:gpt-6.2-sol` through the codex lane recipe (`mission_scoped_run.sh codex-role -- codex exec … --sandbox workspace-write --add-dir` GOCACHE and GOMODCACHE, stdin `/dev/null`).
  - Probe rc 0 (`ok`). Directive `world-iter581/exec-scratch/directive-run1.md` (17,115 B), delivery asserted ≥ 200 B, cap 1,800 s.
  - Its sandbox denies loopback binds, so it verified on a copy carrying the planner's `rig.patch` (checked to apply at `388d71d3` before routing) and labelled those results PATCHED-RIG.
  - Result: **rc 0, 667 s**, final message ending `STATUS: DONE`. 11 mutants (F1–F5 and six of its own), all compiled and killed on its patched rig; production files restored byte-identical in its copy.
  - Its `.snap/` evidence was moved to `world-iter581/exec-scratch/snap-copy/` before any fence ran; its snapshot sha256 (`2a9d9f96…`) equals the committed file.
- **Evaluator:** Anthropic `sonnet` through the Agent tool (`subagent_type general-purpose`, `model sonnet`, foreground, prompt opening `MISSION-ROLE: evaluator`), as the resolver and the operator's standing request both specify. Slot `judge-1` at `6aed04c5`, outside any sandbox. Directive `world-iter581/judge-scratch/directive-r1.md`, with no candidate finding from the controller. 30 tool calls, 444 s. It ran beside the controller's commit fence (the directive said so and asked for generous timeouts); no load-class red appeared in either.
- **Judge independence:** cross-vendor. The executor was OpenAI; the judge was Anthropic Sonnet; the controller is Anthropic Opus (a different model from the judge).
- **Token use:**
  - controller `claude-opus-5-5`: not reported;
  - executor `codex:gpt-6.2-sol`: 143,139 (codex `tokens used`, printed `143.139`);
  - evaluator `sonnet` (Agent tool): 100,929 (subagent usage).
- **Metered:** $0 of the $5 budget (codex and Agent-tool Sonnet are subscription lanes).
- **Operator's standing request.** It asks for the Agent tool for each role exactly as the routing table specifies. The resolver answered `agent-tool sonnet` for the evaluator, so the judge ran through the Agent tool. It answered `recipe codex:gpt-6.2-sol` for the executor, and the routing table runs a `provider:model` lane through its own recipe, not the Agent tool, so the executor ran through the codex recipe. No designer or planner was due. Every role spawned; nothing fell back.

**What landed (PR #1140; commits `6aed04c5` tests and `8781405d` plan result + E3; merge `6251eee5`):**
- **`host/daemon/surface_onboarding_actions_test.go` (+223/−2; no production file):**
  - `newOnboardingHTTPDirs` returns each kind's destination directory path beside its ID; `newOnboardingHTTP` wraps it with its old signature (the two deleted lines), so every existing caller is unchanged.
  - `newFrozenOnboarding(t, kind)`: drafts the kind from its real draft body over HTTP; checks the `draft` status GET (state, kind, target, links, evidence unchanged) and the row's store, basename, input and `DestDev`/`DestIno` against the rig's directory; freezes with `FreezeOnboardingDraft` in the test writer (the row's generation and input digest, a `CanonicalOnboardingAction` envelope with a fake service identity and health facts, an LF-terminated file containing `</pre><i>y</i>`, a review containing `<script>`, challenge `sha256(id)`, clock `apT0`); checks the requested row's digest equals SHA-256 of the envelope; signs with `apPasskey` at count 2 over `OnboardingActionMessageHash` of the row's own digest, challenge and expiry; keeps the raw WebAuthn member after wrapping and checks `decodeOnboardingConfirm` accepts the proof body byte-for-byte; asserts the fixture is inert (one action, one approver and key, no effects, unused key, empty directories).
  - `(frozenOnboarding).evidence`: operator evidence, eight table counts, the row at the pinned clock, `sign_count` and `last_used_at`, and a sorted sha256 walk of each destination directory, all read-only.
  - `confirmFixture`: for both kinds, `authority.JudgeOnboardingAction` on `store.OpenCredentialsReadOnly` with a bounded context accepts the assertion (signer `webauthn:fixture-passkey`, `apPasskey`'s credential id, count 2) while the stored count stays 1, `last_used_at` NULL and the evidence unchanged.
  - `confirmReview`: for both kinds, the requested status JSON equals an independent `onboardingStatus` literal byte-for-byte; the card carries the title, state, escaped checkout, escaped review, escaped file with its final LF and both links; no digest or challenge (hex or base64url), credential id or assertion field name; evidence unchanged across both GETs.
- **S2e plan:** "S2e2 result, judge r1 and amendment E3"; `.controller_amendments[]` E3.

**Runner** (`world-iter581/run-scratch/outside-s2.sh`, copied from `world-iter580/run-scratch/` with `probe/`, `bounded.py` and `sketch_count.py`, then `chmod +x`; edit script `edit581.py`, five replacements):
- `BASE_SHA` → `388d71d3`; `S` → iteration 581; the named case list and the `dch` line carry `named-s2e2` = `named-s2e1` + `TestOnboardingRequest/{confirmFixture,confirmReview}`. S2e2 adds no store call, so `no-onboarding-caller` and `build-pair` are unchanged. Runner edits 2–4 are still due before S2e3 (E1(e)).
- **Base negative control** at `388d71d3`: `named-s2e2` daemon leg rc 3 naming exactly `confirmFixture` and `confirmReview` ("did not PASS" ×2, REQUEST-FAMILIES 31); `named-s2e1`, `no-onboarding-caller` and `build-pair` green.
- **Executor-fence baseline** at the base, outside any sandbox: all 14 lines green except `onboarding_gate TestOnboardingRequest` (`false`).

**Controller checks (outside any sandbox, at `6aed04c5`):**
- **Scope:** `git status` showed exactly the one test file. Numstat +223/−2 (225: the per-run ceiling exactly, under the 250 cap). `host/daemon/surface_onboarding_actions.go` untouched. The diff was read line by line before the commit.
- **Executor fence:** all 14 lines rc 0. `onboarding_gate TestOnboardingRequest` was `true`; `-race -count=10` ok in 74.9 s.
- **Commit fence** (`named-s2e2` + `daemon-hunk` + `v4-daemon` + Gc + U): **43 of 43** leg `.rc` files 0 on the first pass, including `named-s2e2-daemon` (REQUEST-FAMILIES 31, 32 passes), whole `daemon` (410 s) and `cmdworldd` (399 s), `race`, `build-pair`, `no-onboarding-caller` and `all` (504 s).
- **Scans:** the secret scan was clean (`verdict=clean`, `hits=0`, `control=ok`) on the branch patch, the plan patch, both commit messages and the PR body. The closing-keyword scan found 0 in each.

**Judge r1 (Agent `sonnet`): PASS 93, 0 blocking** (fidelity 23, gates 20, mutation 22, scope 15, safety 13).
- Gates on the real server: `TestOnboardingRequest` 32 passes (root + 31 children); census and route tests, `TestOperatorCardAssets`, `TestOnboardingJudge` green; `-race -count=10` ok.
- Mutants, all compiled, each with its applied diff in `.judge/mut1.out` and a logged write proof where the mutant writes: F1 `:929`, F2 `:933`, F3 `:965`, F4 `:965`, F5 `:949`; GET-side writes to `sign_count`, `last_used_at`, the row's generation or a destination file caught at `:942`, `:952` or `:976`; a frozen artifact without LF or a wrong digest at `:920`; card regressions (target, checkout, unescaped review, extra digest) at `:965`; challenge or digest leaked into the card's CSS at `:972`; `ExpiresAt` + 1 at `:949`. It logged and did not credit four inert or broken attempts (a column on the wrong table, a write without proof, an error-branch edit, a compile error).
- **Survivors:** O5 (the store freezes a challenge with its first byte flipped; `confirmFixture` still passes, because the fixture checks only the challenge's length and the signer reads the row) and O15 (a deliberate compound showing the directory walk is the only detector of a destination write).
- Non-blocking: the raw review and file entries in the card's secret list can never match the escaped page, so they add nothing.
- **Controller reproduction** (fresh extract of `6aed04c5`, real server, `world-iter581/ctl-scratch/repro.sh`): O5 on `host/store/onboarding_freeze.go` leaves `confirmFixture` green; replacing the length check with `!bytes.Equal(row.Challenge.V, challenge[:])` reds it at `:920`, and that check alone on the unmutated store is green. **F1** reds `confirmFixture` at `:929`; **F3** (`card.Review = a.Review[:0]`) reds `confirmReview` at `:965`. All three files restored by sha256; both children green again.
- **Amendment E3** (in the plan and `.controller_amendments[]`): (a) S2e3 replaces the fixture's challenge length check with the byte comparison (O5's measured kill); (b) the directory walk stays in every evidence comparison (O15); (c) the raw review and file in the card secret list are inert, not a witness; (d) measured kill lines `confirmFixture` `:920`/`:929`/`:933`, `confirmReview` `:942`/`:949`/`:952`/`:965`/`:972`/`:976`. The fix was bound forward rather than landed here because this checkpoint already sat at the 225 per-run ceiling and S2e3 edits the same file.

**Gate 3b:** The code commit `6aed04c5` was pushed first (PR #1140 opened at it): 4/4 green at attempt 1 (run 50667891838). PR head `8781405d` (the plan result and E3, `design_docs/` only): attempt 1 was red on `go host build + test gate` only — `host/broker` `TestSeedRestartIgnoresASurvivingOldCopy/survivor` at `exec_seed_test.go:656` (job 156348850778), row 259's seed-restart flake, in a package with no `host/daemon` dependency on an increment that changes no Go; the log's DATA RACE lines are the gate's known-positive control. Locally the test passed 10/10 on both base and head. `rerun --failed` → attempt 2 4/4 green (run 50669114236). Merged with `--match-head-commit 8781405d` as `6251eee5` (first parent `388d71d3`, no intervening dev commit). **Dev CI on the merge `6251eee5`: 4/4 green at attempt 1 (run 50672584706, `push`).**

**Ruled out:**
- That the PR head red came from this sprint: the head's increment over the 4/4-green code commit is `design_docs/` only, the red is row 259's `host/broker` seed-restart flake in a package with no `host/daemon` dependency, and `TestSeedRestartIgnoresASurvivingOldCopy` passed 10 of 10 locally on both the base `388d71d3` and the head `8781405d`.
- That the executor's PATCHED-RIG kills overstated the tests: the judge re-killed F1–F5 on the real server and the controller re-killed F1 and F3 there.
- That a judge write-mutant "survived": every write mutant it credited carries a logged write proof, and the ones without proof were not credited.

**Retro:**
- **The 580 retro's lesson held.** 580 noted that a "survived" write mutant needs proof the write happened. This judge directive asked for exactly that, and the judge logged write proofs and refused to credit the inert attempts. Instance 2 of a directive line paying for itself; no skill change proposed.
- **A fixture that reads back what it wrote checks consistency, not identity.** O5 survived because the signer reads the challenge from the row the fixture just froze, so a corrupted store value stays self-consistent. The plan said the signer must read from the row, and that is right, but the fixture also has to compare the row to the value it handed the store. Instance 1; noted only.

**Carried:**
- #1002 still holds only the one processed allowlisted directive (`IC_kwDOThhN288AAAABzJjpCg`), 0 new; the `mission-world` inbox had no unread message at Gate 0. Re-checked right before this record: #1002 still 0 new directives; `mission-world` inbox no unread message; origin/dev was our merge `6251eee5` when the record slot was cut.
- From 580: the row 247/258 capture-deadline red and the row 259 seed-restart red stay in the flake-ranking ask (dashboard "Attended"). Row 259's flake hit again this fire, on PR head `8781405d` attempt 1 (job 156348850778, `exec_seed_test.go:656`).

**Next:** row 269 **S2e3** (the confirm POST and inert round trip, 197 planned, the declared a/b split; re-estimate at the measured ratios before routing). Before routing it: write runner edits 2–4 as diffs, each with a positive and a negative control, and re-run the plan's G-override rc 1/0 claim (E1(e)). S2e3 also carries E1(c) (the shared card builder), E2(a) (the confirm route's answer for outer whitespace) and E3(a) (the fixture's challenge comparison). The runner needs a `named-s2e3` leg (missing exactly `confirmOff`, `confirmOK`, `confirmFlow` at the base). Then S2e4, then S2e′; then row 273 S2h → 308 (#996 first) → 300 per the directive order. Keep-markers: `world-iter581` (runner with `named-s2e2`, the fixture repro, and copies of 579's `rig.patch` and `mutate.py` under `ref/`) and `world-iter580`.

## 584 — 2026-12-21 — row 269 S2e3a LANDED in PR #1146, recovered after iterations 582 and 583 stopped before recording [ADMIN]

**Progress**: All seven 1.0 clauses are met, goal unmoved. Row 269 S2e3a is verified at 576 of 950 changed lines. Production onboarding remains disabled.

**Pick.** Recover the missing S2e3a result on the first item in the holiday order. The index and charter stopped at 581. Two successive interrupted runs left a finished handler, an independent review and a merge, with no record on dev. No new implementation was needed.

**Clause map** (D-WORLD-80 and D-WORLD-81, release `v1.0.0-rc.1`).
- 1 deterministic replay — MET
- 2 local daemon — MET
- 3 explicit authority — MET
- 4 resident floor — MET
- 5 provenance — MET
- 6 protocol boundary — MET
- 7 controlled self-modification — MET

**Preflight and recovery**
- Armed, billing clean, GitHub bot verified. No unread World mail, open nightly regression or new allowlisted directive on #1002 or #845. The old mission watermark replayed `IC_kwDOThhN288AAAABzJjpCg`. The current issue marked it processed, and the ledger contains the decisions and order. No repeat action. The 134-row ledger is valid with zero open decisions.
- The self-notice reader returned 1 with its control firing. The predecessor watermark was absent. No in-window transcript notice. [582 stopped at Gate 3, rc 1](https://github.com/sunholo-data/ailang-world/issues/1002#issuecomment-7895944625). Its executor built `7e0e6b98` and Sonnet reviewed the change on real sockets, PASS 95. [583 stopped at Gate 3b, rc 143](https://github.com/sunholo-data/ailang-world/issues/1002#issuecomment-7897518212). It checked the evidence, corrected the mutation allocation at `5dc81d1f` and merged #1146 before the last CI job completed.
- The open PRs #1027 and #1028 concern the website. The 583 evidence branch matched the PR head, with no tracked edit to recover. The shared checkout was 98 commits behind with unrelated edits. Its status was unchanged after the role runs. The resolved skill matched the current driver origin in SKILL.md and 12 of 13 resources. Read the routing delta and used the matching driver copy of gate-3-route.md at `6b4639ef1`.
- The design reader found both blocked rounds with GLM and Kimi unreachable and Codex quota-limited. The design documents the r2 narrow refinement already accepted in #978. The S2e plan landed in #1136. Row 293 remains parked. AILANG v1.2.0 contains package checkpoints, but the upstream escalation pilot reports 3.1× elapsed time and 98% of frontier output tokens. The benefit condition is unmet.
- Other merges since #1141 were mapped to the assistant tranche (#1142, #1143, #1147) and the existing surface (#1144, #1145). No loop exit assessment. The assistant tranche and the separate sandbox-flake row both use 297, so the update names the assistant document.

**Routing evidence**
- Gate 1 `ff1c4666ebc087d1fb7a206f85d6da164ad8a2ed@2026-12-21T01:15:57Z`, Gate 3 snap at 01:18:36Z and Gate 3b at 01:29:29Z agreed. Gate 4 `base=ff1c4666ebc087d1fb7a206f85d6da164ad8a2ed@2026-12-21T01:29:49Z`. The record slot started there. All role slots reported ready.
- Controller `codex:gpt-6.3-astra` (tok: not reported). Four Agent tool relays launched the resolver’s provider recipes for recovery. The relays did not substitute their models for the pins. Both Anthropic probes for designer and evaluator hit quota, rc 1. All four resolved probes and runs returned 0.
- Designer `recipe codex:gpt-6.2-sol declared:provider-pin` (72,683 tok + 10,486 probe), base-1. Checked the existing design and no activation. No design revision. Planner `recipe codex:gpt-6.3-astra declared:planner-lane-default-pin` (47,469 tok + 10,339 probe), check-1. Reconciled the existing MD and JSON. Executor `recipe codex:gpt-6.2-sol declared:provider-pin` (82,448 tok + 4,095 probe), exec-1. Verified the four blobs, call inventory, build and non-listener checks. No tracked changes.
- Independent evaluator `recipe pi:openrouter/minimax/minimax-m3 declared:provider-pin` (8,850,979 tok + 993 probe including cache), judge-1. Project-local session gate staged from the driver, protocol acknowledged, fenced launcher verdict ok. Estimate $1.27 against $5, metered=$0.62635422. Historical usage stays separate. The 582 executor reported 143,509 tokens. The 583 evaluation including probe reported $0.46703118.
- The independent r3 verdict on the merged commit was **PASS 92/100, zero blocking**, for S2e3a only. The evaluator checked gofmt, vet, context roots, the source diff and supplied runtime evidence. It could not bind a listener or verify GitHub. Its independent P4 attempt included P1 and its claimed restore left P1 in its isolated slot. The relay preserved the exit diff, reversed only P1 and verified the result against HEAD. The controller confirmed the tracked tree clean and SHA-256 `08f4051a7bf7e6d267da0370b0567e7a145f2117175de20a01d72eb93a5b62a0`. No runtime kills credited to r3 or the similarly socket-limited r2 (PASS 81).

**Results and verification**
- Against first parent `08efa002`, the merge changes the two daemon files and two S2e plan files. All four match PR head `5dc81d1f`. Both Go files match implementation `7e0e6b98`. Production +137/−9 and tests +72/−7 give 225 changed lines, net +193. S2e1 and S2e2 used 126 and 225. The original S2e3 allocation was 174 raw, 197 planned and 232 stressed. The E4 summary mislabels 197 as raw. The declared split stands.
- POST confirm checks input before the disabled response and returns the committed projection for the enabled fixture. No production assignment to `onboardingDirs`. The controller’s real-server run saw 33 children plus the root. All eight assigned mutants compiled and failed in their intended child. P1 and P7 hit `confirmOff` at 997, P2/P3/P3d at 1015, P4/P9/P10 hit `confirmOK` at 1032. A clean rerun passed. O1a survived those two children. With the approval lock held the original returned 503 promptly and the mutant waited until release. E4 assigns G24 to S2e4.
- The designer and judge found no ordered row digests across a successful write. A test overlay observed the same eight table counts before and after. Only the action, approver and key tables were populated, one row each, and key use changed. Carry the stronger evidence required by decision 6 into S2e3b. The judge also flagged size pressure. Re-estimate before routing. E4 exempts finite budget magnitude and leaves proof refusals to S2e5 and the mutex race to S2e6.
- Pinned AILANG v1.0.0 passed `check sketches/onboarding.ail` from design_docs and `scripts/verify_ail.sh` (44 modules, 16 required identities, 186 onboarding tests). Go build, whole host/verifygate and the broker subprocess guard passed with isolated state. The earlier whole-suite runs had intermittent failures including DecidePageScript and ExecLong. The saved 583 reduced-parallelism rerun reports rc 0. This recovery used focused local checks and the merge’s complete remote suite.
- Runner controls on the merge passed `named-s2e3a`, `build-pair` and `no-onboarding-caller`. The deliberate `named-s2e3b` control produced daemon rc 3 naming only `confirmFlow`, despite wrapper rc 0.

**Gate 3b.** PR run [50693979520](https://github.com/sunholo-data/ailang-world/actions/runs/50693979520) failed the race job on attempts 1 and 2 (row 266 named decision and row 299 shutdown respectively). Attempt 3 passed all four on the same head. [Dev run 50698963617](https://github.com/sunholo-data/ailang-world/actions/runs/50698963617) passed all four on merge `ff1c4666` at attempt 1. The 10, 32, 13 and 10 steps all succeeded.

**Ruled out.** The stale queue did not imply a missing handler. The judge’s 19-path comparison started at the feature commit. There were 17 unrelated paths between PR head and merge. The repository-root MOD010 on the onboarding sketch disappeared at its declared module root. Neither the wrapper exit nor the count of Go passes alone witnesses the missing child.

**Retro.** The two interrupted runs are one recovery pattern. Rechecking the merge avoided rebuilding a completed checkpoint. The same mutation anchor can be misapplied or restored incorrectly. Preserve an independent copy and verify each starting hash before crediting a kill. The existing restoration rule covers this. No shared skill or routing change. No new sprint retro file. None of the last three product landings moved an unmet clause, and there is no unmet clause to trigger a regroom.

**Next**: Row 269 S2e3b, test only. Run both kinds through `confirmFlow`, check ordered unaffected-row digests, kill P5/P6/P8 and add the child to `RACE_DAEMON_CHILDREN`. Retain the 582 and 583 scratch markers. Then S2e4 and S2e′, followed by 273 S2h, 308 (#996 first) and 300.

## 585 — 2026-12-21 — Row 269 S2e3b LANDED in PR #1151, confirmation coverage for both onboarding kinds [PRODUCT]

**Progress**: All seven 1.0 clauses are met, goal unmoved. S2e advanced from 576 to 713 of 950 changed lines. Both confirmation flows now have HTTP and durable-state checks. Production remains disabled.

**Pick.** P1 in the attended holiday order, after the S2e3a recovery in 584. The next missing test was `confirmFlow`. No new directive, recovery or critical-path item displaced it.

**Clause map** under D-WORLD-80 and D-WORLD-81 at `v1.0.0-rc.1`.

- 1 deterministic replay — MET
- 2 local daemon — MET
- 3 explicit authority — MET
- 4 resident floor — MET
- 5 provenance — MET
- 6 protocol boundary — MET
- 7 controlled self-modification — MET

**Preflight and recovery**

- Armed, billing clean, GitHub bot verified. No unread World mail, open nightly regression or new allowlisted directive on #1149 or #1002. The older directive on #1002 was already processed. The decision ledger had 134 valid rows and 0 open. No human action requested.
- The self-notice reader returned 1 with the current issue watermark absent. The positive control returned four. Both crash notices (582 and 583) were credited in 584. No in-window transcript notice. No outstanding recovery.
- Base CI [50709808702](https://github.com/sunholo-data/ailang-world/actions/runs/50709808702) passed all four jobs. No attended merge since the last record. Website PRs #1027 and #1028 remained separate. Daily UI PR #1150 opened during this fire. The main worktree was 100 commits behind at preflight. Its unrelated status and tracked diff digest stayed unchanged through all roles.
- Read the requested shared skill. Its main file and 12/13 resources matched driver origin. Read the routing delta and used the refreshed route from the pinned driver at `6b4639ef`. No shared skill or driver edit.
- The design reader recovered two blocked rounds with GLM and Kimi unreachable and Codex quota-limited. Continued the accepted r2 narrow refinement (#978) and existing eight-milestone plan (#1136, E4). No new design or quorum. Row 293 remains parked. AILANG v1.2.0 has package checkpoints, but the upstream experiment still reports 201 s versus 64 s and 98% of frontier output tokens.

**Weekly issue sweep.** The list and count agreed at eight. Counts below are matching lines before the update. Positive and fresh negative controls fired.

| Issue | Charter | Log | Status archive | Dashboard | Disposition |
|---|---:|---:|---:|---:|---|
| #1149 | 0 | 0 | 0 | 0 | Active bookkeeping thread |
| #1032 | 0 | 0 | 0 | 0 | Commented, row 188a |
| #1031 | 0 | 0 | 0 | 0 | Commented, row 188a |
| #996 | 2 | 5 | 1 | 1 | Already tracked |
| #926 | 1 | 0 | 1 | 0 | Already tracked |
| #906 | 1 | 0 | 1 | 0 | Already tracked |
| #905 | 1 | 0 | 1 | 0 | Already tracked |
| #792 | 1 | 0 | 1 | 0 | Already tracked |

Node probes on `e8cad18e` confirmed Current as default and the surviving shared baseline for a repository with only an ended episode. All history included that episode. Review produced an A2UI slot where Overview omitted it for the same episode. Both issue comment counts rose from zero to one. Browser layout and brief coverage remain open. No elevation above the attended order. Kept the pair under Surface as 188a to avoid the 323–336 range proposed by #1027. The integer-only queue census omits lettered subrows, so check 188a directly.

**Routing evidence**

- Gate 1 `e8cad18e89b038f06fa912f2d41b5a7dc3809563@2026-12-21T03:15:53Z`. The judge acquisition and Gate 3b at 04:58:15Z agreed. The change at 05:17:31Z was this fire's merge. Gate 4 `base=2fe3a3b89ad284fee392a9d90206f8b3bfff393a@2026-12-21T06:15:37Z`. A drift read under isolated test state could not see the base ledger. Repeated in mission state, it was steady before commit.
- Controller `codex:gpt-6.3-astra` (tok: not reported). Four Agent tool relays ran the resolved providers. Anthropic designer and evaluator quota probes failed. All four effective role probes and runs returned 0.
- Designer `recipe codex:gpt-6.2-sol declared:provider-pin` (110,337 tok + 10,799 probe) in check-1 confirmed r2 and E4. Rotation advanced to Sol. Planner `recipe codex:gpt-6.3-astra declared:planner-lane-default-pin` (66,395 tok + 8,613 probe) in plan-1 checked dependencies and estimated 100 raw, 141 stressed for this half.
- Executor `recipe codex:gpt-6.2-sol declared:provider-pin` (138,816 tok + 10,495 probe) in exec-1. Snapshot matched the sole changed test file. The controller removed the snapshot from the tree before the whole-package measurement.
- Evaluator `recipe pi:openrouter/minimax/minimax-m3 declared:provider-pin` (7,794,984 tok + 1,006 probe including cache) in judge-1 on `75574e74`. Session acknowledged, typed verdict ok, independent **PASS 89/100, zero blocking**. Sandbox denied an early command before acknowledgement and later denied external scratch creation and Git writes. The judge read the historical recorder patch and used disposable overlays in the slot. No tracked changes or leaked processes observed. Metered probe $0.00023394 plus run $0.54280020, **metered=$0.54303414** of $5.

**Results and verification**

- [Test commit](https://github.com/sunholo-data/ailang-world/commit/75574e740e635415479e72749a0a888224c6222f) adds 137 lines. [E5](https://github.com/sunholo-data/ailang-world/commit/427e3e6f35948ee12ba8ebd6a6a2cf843a1f841a) records evidence and advisories. S2e cumulative 126 + 225 + 225 + 137 = 713. The merge tree equals the PR head. No production, service, key or release operation.
- Both action kinds now check JSON, headers, card, counter 1 → 2, both timestamps, proof bytes and signer at generation 2. A read-only probe counted 17 tables. The observer checks all 14 unaffected tables by count and ordered digest, the unaffected columns of the two key rows, the complete action row, World and directory evidence.
- The base had 33 request children and lacked only `confirmFlow` (rc 3). The separate absent-name control returned 3. Both sandboxed lanes used disposable recorder rigs after bind denial, so their socket results were uninformative. The controller and evaluator relay independently reproduced the HTTP failures on real sockets. P5 and P6 also failed `confirmOK`. P8 and the runner, clock and proof changes failed only `confirmFlow` among request children. All six built and passed after restoration. The controller reproduced all seven additional judge outcomes, including the widened predicate survivor.
- Outside the sandbox the executor fence passed, as did the whole daemon package. The race run gave 35 names × 10 passes and no skips. Three more loaded repetitions passed under a 1777 ancestor. Pinned AILANG v1.0.0 passed the sketch check, 186 onboarding tests, 16 required identities, 42 named tests and 1,195 se-tools tests. Floor passed all 209 with its pinned inputs after five initial rig skips. Trial passed 54.
- All 43 baseline result files were green. On the candidate, 42/43 initially passed. In `all`, `TestExecLongReleaseAfterChildExitCommitsAndCollects` exceeded the five-second wait at `exec_long_gate_test.go:106` (5.06 s, load 7.49). Five isolated runs passed on each revision. Identical broker test dependencies excluded the daemon. The complete rerun at `-p 3 -count=1 -timeout 1450s` passed 52 tested packages in 705 s, making 43/43 with rerun. Second observation after 576. D-WORLD-109(2) requires a third before filing.

**Gate 3b.** [PR run 50731752124](https://github.com/sunholo-data/ailang-world/actions/runs/50731752124) passed on attempt 1. [Merge run 50734088223](https://github.com/sunholo-data/ailang-world/actions/runs/50734088223) at `2fe3a3b8` passed on attempt 3. Only the race job required retries.

- Attempt 1 timed out on row 243 `TestOperatorFilesReconcile/no_mcp` and row 256's existing `TestServeStartsWhenTheProbeSpendsTheStartupClock` (Node version check). The two tests passed individually under race on base and candidate (1.03/0.99 s and 1.97/1.98 s). No startup change or row 256 sprint rerun.
- Attempt 2 hit the row 243 `TestOperatorMintRecovery/revocation` deadline. It passed under race in 0.28 s on each revision. Race warnings traced to the detector's deliberate control. No race finding in the new test.
- The final PR and merge reads showed all four jobs and all 65 steps successful. Host and race logs each showed 52 passing packages, real-binary five with `confirmFlow` explicitly passing. No open GitHub incident at the reads.

**Ruled out.** A1 cannot be checked by HTTP replay alone. The retry returns before the private update. A direct second confirmation on a confirmed row returned a typed conflict on the original. The widened predicate reached SQLite error 1811, with no row changed. A2 is existing file size. Moving these lines alone would still leave 1,238. A3's allegedly stale green was the intentional exclusion control. Repeating it on the committed bytes gave the same six results. See E5 for the limits of these observations.

**Retro.** Record the selector and digest alongside exclusion results. Keep non-blocking observations in this entry under D-WORLD-109. No new routing or shared skill change.

**Next**: Row 269 S2e4 with all four guard children including G24. Recheck helper reuse before routing. E5 estimates 210 against 225 per run and 237 remaining. Copy 585's runner, re-pin and extend the cumulative controls. Then S2e′, 273 S2h, 308 (#996 first), 300. Attended operation stays parked.
