# Ailang World Mission — iteration log

Append-only. One entry per outer-loop iteration. Newest at the bottom.

---

> **Older entries are ARCHIVED.** This file holds the newest 20. The full record of every
> iteration is in `world-mission-log-archive.md`, and a one-line index of ALL of them —
> the thing to grep before picking work, so the loop never repeats itself — is in
> `world-mission-index.md`.

## 538 — 2026-12-15 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2b sprint plan LANDED (PR #1019): the store, credentials migration 14 and transition law in eight checkpoints (S2b8 split a/b by E1), ≈1,393 of 1,400; S2b1 trialled at 162 lines; planner codex `gpt-6.3-astra`; judge Agent `sonnet` r1 PASS 87, 0 blocking [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269's S2b (the first sub-sprint that touches `host/store`) is now planned and judged: a credentials writer will be able to queue and freeze inert onboarding work for either kind, under a checked transition law, migration 14 and the shared pending cap of 16, with no production caller until S2d.

**Pick:** row 269 S2b PLAN, which was 537's **Next**. Row 273 S2h still waits on D-WORLD-148.
- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 2 OPEN (D-WORLD-146, D-WORLD-148), unchanged; `mission_decisions.sh --check` valid (134 rows).
- **Gate 0:** stamped first.
  - `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 had 0 allowlisted comments of 15. No watermark file, so the issue was read whole.
  - Step 6a: rc 0, 0 crash notices on #1002 and #845 (control 107:4). The single transcript-scan notice on #845 (fire `world-1797098934-59409`, iteration 523) was already reported at 524–537.
  - `mission-world` inbox: 0 unread. Shared controlplane: the mission Go cache notice (56 GB), informational.
  - Not a rotation week for the sweep or the thread (#1002 created 2026-12-14T07:02Z, after Monday's boundary).
- **Gate 1:** local dev `86eb94f6` was behind origin/dev `648ea744` (the 537 record merge); origin read as truth. No open PRs from this account.
  - **Skill drift:** the resolved symlink target (the ailang main checkout, 101 behind its origin) differs from origin on `SKILL.md`, `gate-2-pick.md`, `gate-3-route.md`, `gate-4-record.md` and `gate-5-retro.md`. The pin copy equals origin. Gates 0–1 were identical in both; gates 2–5 were read from the pin, per origin's rule (c).
  - **Dev CI RED on `648ea744`** (run 49463580724 attempt 1, `go race gate`): `host/swarm` `TestSwarmFailClosedRevocationOnWorkerErrorAndCancel/context_cancel_sends_session/cancel_and_still_revokes_child_token` — "expected session/cancel notification to be sent on ctx cancel" (`swarm_test.go:773`). The commit is docs-only and its parent `4de0cf41` was 4/4. Instance 1 of a new flake (0 mentions in the charter, log and status archive), so per D-WORLD-109 it is logged, not filed and not picked. Mechanism by code read: `Runner` waits only until `client.Cancel` has written the notification into the pipe, while the mock server sets `canceled` after decoding it, so the test's immediate `srvRef.canceled.Load()` races the mock's read loop. Reproduced locally at `86eb94f6` (host/swarm identical to origin): `go test -race -count=300` 0 failures; `-race -cpu=1,2 -count=1500` on the subtest **7 failures of 3,000** (`ctl-scratch/swarm_race_cpu1.log`). `gh run rerun --failed` → attempt 2 **4/4 green**. A fix would be a bounded wait on the flag in the test (test-only); not taken.
- **Already-landed check:** no S2b plan file at base; `git log origin/dev --grep S2b` names only the outline.
- **Orphan traces:** none. Every mission slot was clean. The dirty worktrees `.wt-world-iter3xx`/`427` are long-known residue.

**Routing evidence:** base=`2857bfd62ddc1d45eb86dde4bfc7ec8259518f14`@2026-12-15T07:53:44Z (Gate 4); Gate 1 base `648ea7447283da5303c371346a6901369f7fd10c`@2026-12-15T06:57:38Z (re-measured identical at the slot acquire). Gate 3b targets: PR head `e089e82e`, then this iteration's own merge ``2857bfd62ddc1d45eb86dde4bfc7ec8259518f14``.
- **Resolver (driver env):** planner `derive-planner-lane.sh` → `codex:gpt-6.3-astra declared:planner-lane-default-pin`, and `resolve-role-spawn.sh planner` → `recipe codex:gpt-6.3-astra declared:planner-lane-default-pin`; evaluator `agent-tool sonnet declared:alias-pin`. `MISSION_OVER_RATION` was empty. No designer (the design is r2, landed) and no executor (this iteration plans).
- **Planner:** `codex exec --model gpt-6.3-astra --sandbox workspace-write` through `mission_scoped_run.sh codex-role`, `--add-dir` GOCACHE and GOMODCACHE, directive `/tmp/codex_planner_directive_iter538.txt` (≥200 B asserted), stdin closed. Probe rc 0 (`ok`). Slot `plan-1` detached at `648ea744` (local HEAD was stale, so the Gate-1 origin base was used), bounded at 1,800 s.
  - Run 1: rc 0, 1,636 s, 371,218 tokens. `STATUS: DONE`. Two new files, no tracked edits, no git writes. The trial (`.plan-trial/`, 4 changed files plus `.evidence/`) is preserved at `world-iter538/plan-scratch/trial/` with `trial-s2b1.patch`; `world-iter538` carries a `.mission-keep` marker (and `world-iter536`'s was removed: S2a′ is complete).
- **Controller verification of the trial:** `git diff --no-index --numstat` of the four files against base → 11 + 8 + 64 + 79 = **162** (0 deleted), matching the plan. `TestOnboardingSchema` (host/store) and `TestOnboardingProof` (host/approval) PASS outside the sandbox (load 8.8).
- **Evaluator:** Agent tool, `subagent_type general-purpose`, `model sonnet`, foreground. The prompt started with `MISSION-ROLE: evaluator`; directive `judge-scratch/directive-r1.md` (it carried no controller finding or measured number to confirm). Slot `judge-1` detached at `cbdb2ce2`. 425 s, 35 tool uses, 135,523 subagent tokens. It returned the full report in its final message.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · planner `codex:gpt-6.3-astra` 371,218 · evaluator Agent `sonnet` (`claude-sonnet-5-5`) 135,523.
- **Metered:** $0 of the $5 budget.
- **Operator's standing request met:**
  - The planner resolved to `recipe codex:gpt-6.3-astra`, a provider pin, so it ran through the codex lane recipe; the routing table does not allow the Agent tool for it.
  - The evaluator resolved to `agent-tool sonnet`, so the judge was spawned with the Agent tool (`model: sonnet`).
  - The judge is independent and cross-vendor: the generator was OpenAI `gpt-6.3-astra` and the judge Anthropic `claude-sonnet-5-5`, in a fresh context (`judge-independence: cross-vendor`).
  - No designer or executor was due, and no role failed to spawn.

**What landed (PR #1019; commits `cbdb2ce2` plan, `e089e82e` judge + E1; docs only):**
- `design_docs/planned/w-ui-profile-propose-and-presets-s2b-sprint-plan.md` (new, 426 lines with E1) and `sprint_w-ui-profile-propose-and-presets-s2b.json` (new; `jq -e` valid).
- The S2 plan's S2b outline now links the new plan (+3/−1).
- **Checkpoints:** S2b1 E17 + isolated sibling DDL 162 · S2b2 transition law + SQL trigger matrix 191 · S2b3 migration 14 + the 12-site ripple 145 · S2b4 queue/expiry laws + ratchet 135 · S2b5 V4 side of the shared cap 140 · S2b6 reads, sweep, drift 160 · S2b7 admission and reconnect 200 · S2b8a freeze CAS ≈190 · S2b8b SQL site inventory ≈70.
- **Plan decisions:** action ids disjoint across both tables for the database's life (tombstones included), `oa-` kept; pending (draft/requested/confirmed) differs from active; one write transaction under the writer lock; store-assigned whole seconds with exactly +600; a separate SQL transition binding; the freeze accepts no proof.

**Judge r1 (Agent `sonnet`, `cbdb2ce2`): PASS 87, 0 blocking.** Scores: fidelity 22, gates 19, mutation 22, size 11, safety 13.
- **Re-derived first-party:** schema 13 at `credentials.go:61`, the 15-table v13 list, `:417–418`, `:466–468`, `:474/:490/:494`; `credentials_test.go:121–122`; 12 downgrade sites in 11 files; bindings 29 / sources 22 / exemptions 101 / scope 13; bound laws 200 (117 distinct explicit + the star); Leg 2j 5 + 20 + 41 = 66; roots 70/0/7, 67 names, 491 files; lawratchet 67 policy files, 0 problems; the sketch's ai-check 3 verified, 66 tests.
- **Mutants:** 13 of S2b1's 19 re-run in a copy (G1, G2, D1–D4, D7, D8, D10–D14 with D12 and D13c): each green → red on its own row → green; the copies were restored byte-identical.
- **Non-blocking:** (1) S2b8's F6 under-budgeted at +25 (≈60–90); (2) S2b2 and S2b7 tight; (3) M4's mutant should keep the `fmt.Errorf` wrapping; (4) L2 needs duplicates checked before coverage; (5) the no-caller sentinel must run in a disposable copy; (6) the freeze CAS extends the S2 outline; (7) the runner leg names do not exist yet; (8) the semantic-share full report needs a populated tree.
- **Controller reproduction:** (3) confirmed at `credentials.go:470–471`. (1), (4)–(7) are plan text, accepted as written.
- **Amendment E1** (in the plan and the JSON): S2b8 split into S2b8a/S2b8b from the start (≈1,393 total), M4 wrapping, L2 order, sentinel in a copy, freeze recorded as a deliberate extension, legs as specifications the controller adds before S2b1.

**Gate 3b:**
- Keyword scan: 0 hits on the titles, body and commits (positive control 1). Secret scan clean on the diff, commits, title and body (`verdict=clean hits=0 control=ok`).
- PR #1019 CI on head `e089e82e`: run 49489792162, **4/4 green at attempt 1**; `MERGEABLE CLEAN`, dev unmoved since `648ea744`. Merged with `--match-head-commit e089e82e…` → merge ``2857bfd6``.
- Dev CI on the merge: run 49492096068, **4/4 green at attempt 1**.

**Ruled out:**
- The judge's "`7281c090` is 207, not the 241 the S2 plan cites": `git show --numstat` gives 207 added + 34 deleted = 241 changed lines. The S2 plan was right in its own unit.
- The swarm red as a regression from `648ea744`: that merge is docs-only, its parent was 4/4, and attempt 2 is 4/4.

**Next:** S2b1 executor run (E17's two rows + the isolated sibling DDL, 162 of 250). First add the E1(f) legs (`named-s2bN`, `v4-parity-store`, `no-onboarding-caller`, `older-reader`, `ripple`) to the runner copied forward to `world-iter538/run-scratch/outside-s2.sh`, and re-pin its `BASE_SHA`. The planner's trial is reference-only.

**Directive routed (found at Gate 5, record addendum):** Mark commented on #1002 at 2026-12-15T07:43:18Z (id=`IC_kwDOThhN288AAAABzJjpCg`), after Gate 0's read (0 directives of 15 comments) and while the planner ran; Gate 5's comment-count check (16 before the digest, 15 at Gate 0) surfaced it. Quoted one line each: "D-WORLD-148 = A (connector config names the messages store — unblock Row 273 S2h)." · "D-WORLD-146 = A (split the S4 write path out on Row 151)." · "Proceed with Row 269 S2b → Row 273 S2h → Row 308 (#996 first) → Row 300." Routed in addendum PR: both ledger rows OPEN → RESOLVED with the comment id (`mission_decisions.sh --check` valid, 0 OPEN); row 151 unparked (split authorised, queued after 300); row 273 S2h unblocked and queued after row 269 S2b; the order recorded on row 269. It changes nothing this iteration landed: the S2b plan was already the directive's first item. Watermark moved by `--mark` after the addendum merged.

## 540 — 2026-12-16 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2b1 LANDED (PR #1025): E17's two rows and the isolated v14 onboarding sibling DDL, 225 of 225/250. Recovered from orphaned iteration 539 (fire killed by a machine reboot before judge r2); rebased unchanged; judge Agent `sonnet` r2 PASS 87, 0 blocking; amendment E2 binds 16 DDL witnesses to S2b3 [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269's S2b has its first checkpoint. The credentials-14 `onboarding_actions` and `onboarding_effects` DDL now exists, embedded but unreachable: there is no migration, open path or caller until S2b3. `TestOnboardingSchema` runs it in an isolated fixture, and its rows kill 65 of 85 diff-derived SQL mutants.

**Pick:** row 269 S2b1, which was 538's **Next** and is first in Mark's 2026-12-15 order. Iteration 539 had already built it and died; this iteration's deliverable was to verify that work and land it (Gate 2, died-mid-flight rule).
- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 0 OPEN; `mission_decisions.sh --check` valid (134 rows).
- **Gate 0:** stamped first.
  - `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 has 1 allowlisted directive of 20 comments, already processed (id `IC_kwDOThhN288AAAABzJjpCg`, routed at 538). 0 new.
  - Step 6a: rc 0, 0 crash notices since the watermark on #1002 and #845 (control 107:4). The single transcript-scan notice on #845 (iteration 523) is out of window.
  - Inbox: one unread message from `ple-harness` (2026-12-15), asking for docparse `.dxf`/`.ifc` convert targets. It was already implemented by PR #1022 (`149a7cab`), and the live `docparse` checkout is v0.71.0. Acked.
  - A second message from `cli` (category `feedback`) arrived mid-run, at 07:52Z; triage below.
  - Controlplane: the mission Go cache notice (64 GB), informational.
  - Skill: the resolved symlink and the pin both equal origin on all 13 files.
  - Not a rotation week.
- **Gate 1:**
  - local dev = origin/dev = `55aa026c`.
  - Dev CI on `55aa026c`: 4/4 green.
  - Its parent `149a7cab` (#1022, docparse) was red on `go host build + test gate`: `host/broker` `TestSeedRestartIgnoresASurvivingOldCopy/survivor` (`exec_seed_test.go:656`). This is the known flake of row 259 on a tree that does not touch `host/broker`. Instance recorded on row 259.
  - Open PRs from the account: #1024 (`feat/workspace-checkpoints-and-summary`). It is not a mission branch, so it was left alone.
- **Orphan found (Gate 2 trace (b)):** slot `exec-1` sat on `sprint/world-iter539-row269-s2b1` at `4b3563af`, which was never pushed and has no PR. It held two executor commits: `31c841b7` (round 1) and `4b3563af` (round 2, +53 witness rows). `~/.ailang/state/world-iter539/` held the rest:
  - the executor reports, rc files and mutant logs;
  - judge r1's directive and controller summary (Agent `sonnet` PASS 79, 0 blocking, findings F1–F3);
  - judge r2's directive (12:57 local), with no verdict;
  - a half-written runner `head2-legs.out` with no `.done` marker.
  - **Cause:** a machine reboot. Uptime at 08:47 on 12-16 was 19:50, which puts the boot at ≈12:57 local on 12-15. The slot-verdicts log has no entry after iteration 538 (`2026-12-15T08:48:30Z COMPLETED`), and no crash notice was posted (rc 0 at 6a), because the driver died with the machine. **Iteration 539 is credited here.** It ran the executor (codex `gpt-6.2-sol`, 2 runs) and judge r1.
- **Already-landed check:** `git log origin/dev --grep S2b1` names only the 538 record; no S2b1 code on origin.

**Routing evidence:** base=`d70f9e2ac36127518a0ca382f62f6dad71c8dc31`@2026-12-16T10:02:36Z (Gate 4; re-recorded twice after attended charter commits landed mid-record; first record base `011f0973…`@2026-12-16T08:29:19Z). Gate 1 base `55aa026c67036615f03d3cb171c3b5709e35333b`@2026-12-16T07:46:57Z (re-measured identical at the slot acquire). Gate 3b targets: PR head `52ad1f177e49ea1507fc0f437ea1856f47d917f8`, then merge `011f09730a4738e06fb84a268415a08aa265dfa9`.
- **Resolver (driver env):**
  - executor `recipe codex:gpt-6.2-sol declared:provider-pin`;
  - evaluator `agent-tool sonnet declared:alias-pin`;
  - `MISSION_OVER_RATION` empty.
- **Executor (iteration 539, not re-run):** codex `gpt-6.2-sol` through `mission_scoped_run.sh codex-role`.
  - Run 1: rc 0, 772 s, 144,576 tokens.
  - Run 2: rc 0, 1,534 s, 151,994 tokens, `STATUS: STOPPED cap` at the 225 split point.
- **Rebase (this iteration):** `31c841b7`/`4b3563af` cherry-picked onto `55aa026c` as `6fc9fa0d`/`e025caf3`. `git patch-id --stable` is identical for each pair.
  - `origin/dev` had moved by #1022 (docparse) and #1023 (credentials writer-lock wait: `credentials.go`, `writer_lock.go`). Neither touches the four files.
- **Evaluator:** Agent tool, `subagent_type general-purpose`, `model sonnet`, foreground. The prompt started with `MISSION-ROLE: evaluator`.
  - Directive `world-iter540/judge-scratch/directive-r2.md`: 539's r2 directive, re-pinned. The "what changed" list was re-derived (`git diff --numstat 6fc9fa0d e025caf3` = one file, +53/−0). The section explaining the rebase says the r1 verdict is the 539 controller's record, because r1's report text died with the session.
  - Own slot `judge-1` at `e025caf3`. 747 s, 16 tool uses, 67,040 subagent tokens. It returned the full report in its final message.
- **Token use:**
  - controller `claude-opus-5-5`: tok not reported;
  - executor `codex:gpt-6.2-sol`: 296,570 over two runs (iteration 539);
  - evaluator Agent `sonnet` (`claude-sonnet-5-5`): r2 67,040, r1 not recorded (539).
- **Metered:** $0 of the $5 budget.
- **Operator's standing request met:**
  - The executor resolved to a provider pin (`recipe codex:gpt-6.2-sol`), so it ran through the codex recipe, not the Agent tool (539).
  - The evaluator resolved to `agent-tool sonnet` and was spawned with the Agent tool, `model: sonnet`. It is independent and cross-vendor: the generator was OpenAI `gpt-6.2-sol` and the judge Anthropic `claude-sonnet-5-5`, in a fresh context and its own worktree.
  - No designer or planner was due (design r2 and the S2b plan are landed). No role failed to spawn.

**What landed (PR #1025; commits `6fc9fa0d`, `e025caf3` code, `52ad1f17` plan E2):**
- `host/store/onboarding_schema.sql` +68 and `onboarding_schema.go` +8: the v14 sibling DDL, embedded only.
- `host/store/onboarding_schema_test.go` +138: `TestOnboardingSchema`, with D1–D14 plus the round-2 witness rows, on a `t.TempDir()` fixture with foreign keys on.
- `host/approval/onboarding_signed_test.go` +11: E17's two rows.
- Total 225/0. The plan and JSON gain the S2b1 result and amendment E2.

**Judge r2 (Agent `sonnet`, `e025caf3`): PASS 87, 0 blocking.** Scores: fidelity 24, gates 20, mutation 18, size 11, safety 14.
- F1 partly closed. The sweep gives 65 kill / 19 survive / 1 NOOP of 85, matching the executor's report.
  - 3 survivors are equivalent: `dev-typeof` and `ino-typeof` (the judge re-probed INTEGER/REAL/BLOB inserts itself) and `pend-idx`.
  - 16 are real gaps: length/type bounds, `generation`, the extra state value, a NULL `operation_id`, and the effects constraints.
- F2 partly closed: 11 of 11 spot-checks fail first on their own row. The residual is that the helper's `want` weakened to `"constraint"` survives.
- F3 closed.
- D2, D4, D7, D10, D12 and D14 re-run: each killed on its own row.
- Two `insert`-helper mutants (missing source row, dropped override) are killed.
- `#1023` changes nothing S2b1 depends on.
- **Controller reproduction** (disposable copy of `e025caf3`): `gen` and `eff-phase` survive (rc 0), `dev-leadzero` is killed at `onboarding_schema_test.go:95`, and the restored control passes.
- **Amendment E2** (plan + JSON):
  - S2b3 witnesses the 16 clauses with column-specific markers, re-runs the sweep, and tightens the bare markers on D2, D3, D5, D6, D11 and D14.
  - S2b3 goes from 145 to ≈161.
  - The sprint projection is ≈1,472 of 1,400 (S2b1 came in at 225 against its 162 trial). So S2b8a/S2b8b re-split into a sub-sprint at the cap, which the fire reaching S2b8 decides on measured numbers.

**Controller gates (outside the sandbox, `world-iter540/run-scratch/outside-s2.sh` re-pinned to `55aa026c`; tree `check-1` at `e025caf3`; pinned v1.0.0):**
- Green:
  - named legs: `named-s2b1` (9 PASS, all eight families, both E17 literals), `named-s2b1-store` (7), `named-s2a8` (9 + laws), `v4-parity` (20), `v4-parity-store6` (34), `v4-parity-store` (33), `context-roots`;
  - whole packages: approval, store, lawratchet, boundary;
  - semantic-share, fmt, vet, vet-linux, compile;
  - fences: pure-approval, no-mint-judge, no-exec-site, no-onboarding-caller;
  - `verify_ail` and `broker-guard` (41).
- `verifygate` rc 1 at load 54: `TestMissionConfigDefaultFlowIntegration/valid_ledger`, "default-flow fixture timed out". This is row 289's flake. A lone re-run at load 17 was rc 0 (325 s).
- Baseline on `base-1` at `55aa026c`: `named-s2b1-store` rc 3, because `TestOnboardingSchema` is absent at base (the expected base reading). Everything else run there was green.

**Gate 3b:**
- Keyword scan: 0 hits on the title, body and commits (positive control fired). Secret scan clean on the diff, commits, title and body (`verdict=clean hits=0 control=ok`).
- PR #1025 CI on head `52ad1f17`: run 49750445498, **4/4 green at attempt 1**; `MERGEABLE CLEAN`. Dev had moved to `082c462c` (#1024, `host/daemon` + `host/projection` MCP tools, no overlap with the four files). Merged with `--merge --match-head-commit 52ad1f17…` → merge `011f0973`.
- Dev CI on the merge: run 49753718329, **4/4 green at attempt 1**. The first record PR (#1026) went red at attempt 1 on `go real AILANG binary gate` setup: the Z3 download returned HTTP 504 before any test ran (`curl: (22)`). It was 4/4 green at attempt 2, then conflicted with the attended rows, so it was rebuilt.
- **Row 266 flake, two instances, neither touching `cmd/ailang-worldd`:** `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision`, `episode_finish_surface_rig_test.go:410` "1 decisions (1 named sha256:a1289412…); the record names sha256:a1289412…".
  - Dev `9b7824e1`, an attended docs-only commit: run 49762931248 attempt 1, `go race gate`. Its parent `5079ebf0` was 4/4 green. `rerun --failed` → attempt 2 4/4 green.
  - Record PR head `59b1be84`: run 49763492310 attempt 1, in both the `go race gate` and `go real AILANG binary gate` jobs. `rerun --failed` → attempt 2 4/4 green.

**Inbox triage — `cli` feedback (2026-12-16T07:52Z):** at 07:44:08Z two schedules (`symbiosis-mission`, `aipla-ux`) fired in the same second.
- The loser failed with `episode start: cannot open the credentials store … another process already holds the writer lock`. This is `cmd/ailang-worldd/session_new.go:539` → `openCredentialsForSession`. Its breaker went to 1.
- **Verdict:**
  - The failing open is the one #1023 (`55aa026c`, merged 12-15 11:45Z) changed to a bounded, jittered 4 s wait (`OpenCredentialsWithWait`, `session.go:194–198`).
  - The running service binary `~/.ailang-world/bin/ailang-worldd` is dated 12-15 08:58 local, which predates #1023. The fix is in code and not deployed. The attended service upgrade is yours.
  - The reporter's other two points are still open, so they are filed as **row 322**: catch-up after a restart fires every overdue schedule at once, and lock contention counts against the circuit breaker.
  - The reporter's workaround (moving `symbiosis-mission` to cron `23 1,13 * * *`) stands. Acked.
  - The row is numbered 322 because attended sessions filed rows 310–321 on 2026-12-16 while this record was in CI: the mission-loop parity tranche (`5079ebf0`, `9b7824e1`) and row 321 (`cbb0ffc3`, `dfaeb2fb`). None of those rows covers the writer-lock collision. The record PR conflicted twice and was rebuilt each time on the new head.

**Ruled out:**
- The orphan's work being stale against the new base: the patch-ids are identical and #1023/#1022 touch none of its files. Every named leg and whole package is green at `e025caf3`.
- The `verifygate` red as caused by S2b1: the package is untouched, the test is row 289's load flake, and the re-run at load 17 is green.
- Re-running the executor: its two rounds were complete and committed. Only r2's verdict was missing.

**Next:** S2b2, the O12 transition law with an executed SQL trigger matrix (≈191). Copy `world-iter540/run-scratch/outside-s2.sh` forward and re-pin `BASE_SHA` to this iteration's merge. `world-iter539` and `world-iter540` carry `.mission-keep`; `world-iter538`'s marker can go once S2b2 starts, because the trial is reference-only. S2b3 must carry E2's 16 witnesses.

## 541 — 2026-12-16 — dev red since #1040 FIXED (PR #1041) and row 269 `w-ui-profile-propose-and-presets` Phase 2a S2b2 LANDED (PR #1042): the O12 transition law, its SQL state-transition trigger and a 200-pair drift test, 236 of 250; judge Agent `sonnet` r1 PASS 88, 0 blocking; amendment E3 [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Two things landed:
- **The dev red is fixed.** Dev CI had been red since the attended queue reorder (#1040), and every PR based on dev inherited it. The fix is PR #1041.
- **S2b2 landed.** `onboardingTransitionAllowed` is proved by Z3, and the embedded v14 DDL now enforces the same 19-edge relation in a `BEFORE UPDATE OF state` trigger. `TestOnboardingTransitionLaw` replays all 100 pairs for both kinds against that trigger. The DDL is still uninstalled and has no caller until S2b3.

**Pick.** Two items, in this order:
1. **The dev red (Gate 1, owning mission).** It outranks the queue. The fix touched only the charter's list markers, so it counts as bookkeeping and allowed a second item.
2. **Row 269 S2b2.** It was 540's **Next**, P1 in Mark's holiday reorder (#1040), and first in the 2026-12-15 order.

- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 0 OPEN. `mission_decisions.sh --check` is valid (134 rows).
- **Gate 0:** stamped first.
  - `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 has 1 allowlisted directive of 22 comments. It was already processed (id `IC_kwDOThhN288AAAABzJjpCg`), so 0 are new. Re-read before this record: still 0 new.
  - Step 6a: rc 0. There are 0 crash notices since the watermark on #1002/#845 (control 107:4). The single transcript-scan notice on #845 (iteration 523) is out of window.
  - Inbox `mission-world`: 0 unread, at the start and before this record. Controlplane: the mission Go cache is 60 GB (informational).
  - Skill: the resolved symlink equals origin on all 14 files, and the driver pin is at drift 0.
  - Not a rotation week.
- **Gate 1:**
  - local dev = origin/dev = `bbb5bbe3` (#1038).
  - Dev CI on `bbb5bbe3` was **RED**: `go host build + test gate` (run 49784499208). Its parent `9feb3e42` (#1040) was red on the same job; `92186afc` and older were green.
  - Open PRs from the account: #1039, #1028 and #1027 are attended feature/website branches, not mission branches, so they were left alone.
- **Orphan traces:** none. The slots held 540's landed branches, and no `world-iter541` state existed before this fire.

**The dev red (PR #1041, merge `07ce4879`):**
- **Cause.** Attended PR #1040 added a `1.`–`5.` priority list under `## Queue`. `scripts/queue_census.sh` reads every line that starts with a number and a dot there as a queue row, so the step `Queue census (live charter, controlled)` printed `duplicate row number: 1..5` (lines 1913–1928 against the real rows 1–5) and exited 2.
- **Wider effect.** `host/surface/surface.go:213` parses the same pattern (`^([0-9]+)\. \*\*`). It read 310 rows on HEAD against 305 on the parent and on the fix; the judge found this and the controller re-measured it.
- **Measured.** The census gave rc 0 on the parent `92186afc` (`121 closed / 323 rows`) and rc 2 on `bbb5bbe3`.
- **Fix.** The markers become `- **P1.**` … `- **P5.**`, plus an HTML comment saying why. The ruling's text and order are unchanged. The census on the fix is rc 0 with the parent's exact counts, controls 1/79 ok.
- **Hidden steps.** The red stopped the job early, so semantic-share, the law ratchet, the gate-0 suite, the email gate, the floor harness and the trial suite never ran on #1038's code. All of them were run locally on the fix and were green.
- **Judge.** Agent `sonnet`, foreground: **PASS 94, 0 blocking**. All four claims were verified, and it found the `surface.go` consumer.
- **CI.** PR CI 4/4 green at attempt 1 (run 49789564919). Dev CI on the merge `07ce4879` 4/4 green at attempt 1 (run 49792458596). **Dev is green again.**

**Routing evidence:**
- **Bases.** Gate 1 base `bbb5bbe3be074b0666b2da2ffcbec8f5bcf55fb2`@2026-12-16T11:45:24Z, re-measured identical at the slot acquires. The S2b2 branch was rebased onto `07ce48794ad383a5a097d970f27125bba30056dd`, the fix merge, before its PR.
- **Gate 3b targets:**
  - fix: PR head `1d146c823154cbce4de79ee614b7b5223b500f74`, then merge `07ce4879`;
  - S2b2: PR head `55b812269270b1097a9f15614679c8757d3fb938`, then merge `80fadb44`.
- **Resolver (driver env):** executor `recipe codex:gpt-6.2-sol declared:provider-pin`, evaluator `agent-tool sonnet declared:alias-pin`. `MISSION_OVER_RATION` is empty. No designer or planner was due, because design r2 and the S2b plan have landed.
- **Executor:** codex `gpt-6.2-sol` through `mission_scoped_run.sh codex-role`. The probe was rc 0, and the one run was rc 0 in 833 s with `STATUS: DONE`. Directive: `world-iter541/exec-scratch/directive-run1.md`.
- **Evaluators:** both ran through the Agent tool (`subagent_type general-purpose`, `model sonnet`, foreground). Each prompt started with `MISSION-ROLE: evaluator`.
  - Fix judge: 27 s, 5 tool uses, 35,589 tokens.
  - S2b2 judge: own slot `judge-1` at `7736a0ae`, directive `world-iter541/judge-scratch/directive-r1.md`. 245 s, 13 tool uses, 61,732 tokens.
- **Token use:** controller `claude-opus-5-5`: tok not reported. Executor `codex:gpt-6.2-sol`: 178,783 (one run). Evaluators Agent `sonnet`: 35,589 + 61,732.
- **Metered:** $0 of the $5 budget.
- **Operator's standing request met.**
  - The executor resolved to a provider pin, so it ran through the codex recipe, not the Agent tool, exactly as the routing table says.
  - Both evaluators resolved to `agent-tool sonnet` and were spawned with the Agent tool. They were independent of the generators:
    - S2b2: OpenAI `gpt-6.2-sol` generated, and Anthropic `claude-sonnet-5-5` judged in a fresh context and its own worktree.
    - The fix: the controller (Opus) generated, and Sonnet judged in a fresh context.
  - No role failed to spawn.

**What landed (PR #1042; commits `7736a0ae` code, `55b81226` plan E3):**
- `design_docs/sketches/onboarding.ail` +69: `onboardingTransitionAllowed(from, to)`.
  - Its `ensures` holds exactly when the pair is one of the 19 edges, with no `requires`. The body has separate source-state branches.
  - 100 inline pairs: 19 true, 81 false, two per line, `cancelled` last.
- `host/store/onboarding_schema.sql` +13: trigger `onboarding_state_transition` (`CASE OLD.state … ELSE 0 END) IS NOT TRUE` → `RAISE(ABORT, 'onboarding: illegal state transition')`).
- `host/store/onboarding_transition_drift_test.go` +145: `TestOnboardingTransitionLaw`, which runs these checks in order:
  - duplicates first (E1(c)), then exact Cartesian coverage against the SQL CHECK states and both kinds;
  - the raw signature-through-contract SHA-256 pin;
  - 200 executions against the embedded trigger on a `t.TempDir()` database.
- `design_docs/semantic-laws.json` +2/−1: one binding, now 30 bindings and 201 bound laws.
- `scripts/verify_ail.sh` +3/−3: the new proof is required, and Leg 2j expects 166 tests.
- **Total 232/4 = 236.** The plan estimated 191, the stop point is 225 and the cap 250. The executor passed 225 with every witness in place; the test file carries the overshoot.

**Executor gates (in the sandbox; claims).** All rc 0:
- `ai-check`: 4 verified. `verify`: 4 proved. `test`: 166/166.
- `verify_ail.sh`: Leg 2j 166.
- The ten named gates, with all eight `TestOnboardingProof` families.
- The `host/approval`, `host/store` and `host/verifygate` packages.
- 13/13 mutants killed: L1, L2, L3a, L3b, L4, L5a, L5b, L6, L7, L8, and SQL mutants X1–X3.

**Controller legs (outside the sandbox, at `7736a0ae`).** Runner `world-iter541/run-scratch/outside-s2.sh` (re-pinned and given a new `named-s2b2` leg; sha256 `b80136e7…`). **All 25 legs rc 0:**
- `named-s2b2`: approval 9 PASS with the 8 families; store 208 PASS including `TestOnboardingTransitionLaw`; `TestProfilePreviewLaws`; sketch 166 named tests, 100 of them transition tests.
- `named-s2a8`, `v4-parity`, `v4-parity-store`, `context-roots`.
- fmt, vet, vet-linux, pure-approval, no-mint-judge, no-exec-site, no-onboarding-caller.
- semantic-share, lawratchet, verify_ail (45 s).
- approval, store, compile, broker-guard (41 PASS), boundary.
- verifygate: 341 s at load 22.

The base `07ce4879` is the negative control. `named-s2b2-store` was rc 3 with `TestOnboardingTransitionLaw` absent while the other 7 named tests passed, and the sketch had 66 tests with 0 transition tests (rc 3). Runner nit: the `gate` helper reassigns `$leg`, so the sketch line is labelled `named-s2b2-store-preview`. It is cosmetic; fix it when the runner is next copied forward.

**Judge r1 (Agent `sonnet`, `7736a0ae`): PASS 88, 0 blocking.** Scores: fidelity 23, gates 20, mutation 21, size 11, safety 13.
- **Gates it re-ran:** the transition law (logged 200 executions), verify (4 of 4 proved), test (166 of 166), semantic-share (201 bound laws), the whole `./host/store` package (ok), and the full `verify_ail.sh` (rc 0).
- **Plan mutants:** it re-ran L2 (the diagnostic names the duplicate pair), L3a, L3b, L4, L5a, L5b, L6, L7 and L8. All were killed.
- **Mutants it derived from the diff:** 9. Seven were killed: ELSE 1, the RAISE text, a dropped draft→cancelled, an added uncertain→expired, a reduced kind domain, a skipped true pair, and the count. Two survived:
  - `RAISE(ABORT` → `RAISE(FAIL`. **The controller reproduced it** in a copy of `7736a0ae`: control rc 0, mutant rc 0. It is equivalent for single-row updates.
  - `IS NOT TRUE` → `= 0`. It differs only on a NULL `NEW.state`, which the NOT NULL column rejects first.
- **Vacuity checks:** a different CHECK failure is NOT accepted as the transition abort, because the matcher is exact (shown by ELSE 1). A failing source INSERT fails the test.
- **Deductions:** size (the 225 stop point was crossed without a controller ruling), the S2b4 binding deferral (judged correct, −1), and the X-fail and X-notnull survivors.

**Amendment E3 (in the plan):**
- (a) ABORT versus FAIL. S2b8b's site inventory must show every production writer of `state` is a single-row update by primary key. Otherwise the first multi-row writer adds a two-row witness.
- (b) The S2b4 queue-law binding moves to S2b4.
- (c) Budget. The cumulative is 461 against the plan's 353, and the projection is ≈1,517 of 1,400. The re-split point stays at S2b8a (≈1,257 after S2b7), and the fire that reaches it decides.

**CI (S2b2):**
- PR #1042, attempt 1 (run 49794057178): **RED** on `go host build + test gate`. `host/broker` `TestSeedRestartIgnoresASurvivingOldCopy/survivor`, `exec_seed_test.go:656`, "the old staging dir survived the restart: <nil>".
  - This is row 259's known flake. The diff touches 0 `host/broker` lines, and it is the same line and message as iteration 540's instance on the #1022 merge.
- `rerun --failed`, attempt 2: 4/4 green (run 49794057178).
- Dev CI on the merge `80fadb44`: 4/4 green at attempt 1 (run 49801436618) → **LANDED**.

**Flakes recorded:**
- Row 259: this iteration's PR #1042 attempt-1 instance.
- Row 297: the instance iteration 540 noted but did not record. Record merge `1f18a256` (#1026, docs only), run 49774058434 attempt 1, `go race gate` job 153339913099: `TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential/host/broker/exec_long.go/driver0`, `registry_publish_test.go:1258` "driveExecLongHostNode Start: sandbox-start: cannot identify gated sandbox process". The controller re-read the job log this iteration. Attempt 2 was green.

**Ruled out:**
- That the census red came from #1038's Go code. The census reads only the charter, and the parent `9feb3e42` (#1040, docs only) was already red on the same step.
- That the fix needed a `queue_census.sh` change. Changing the markers also fixes the `surface.go` consumer, which a script-side exclusion would not.

**Retro:**
- **Friction: an attended charter edit broke a CI gate that the attended session did not run.** #1040 was docs-only and merged with dev going red. The census and `surface.go` both treat `^N. ` under `## Queue` as a row, and nothing told the attended author.
  - Fixed here, and the HTML comment warns the next editor.
  - Proposal for Mark, not a decision ask: attended charter PRs could run `bash scripts/queue_census.sh --doc design_docs/world-mission.md --control-closed 1 --control-open 79` before merging. It takes seconds.
- **Friction: the 225 stop point.** The plan's rule ("at 225 before the last witness, stop at a green boundary") and the directive's "STOP at the last green point" did not say what to do when the witness set is complete at a measurement past 225 but under the cap. The executor reasonably delivered at 236; the judge deducted for it. Next directive: state that the stop point applies only while witnesses remain, and that a complete checkpoint under the cap is delivered and reported.

**Next:** S2b3, migration 14. It is the credentials-14 install, the 12-site downgrade ripple and a rollback note, plus E2's 16 DDL witnesses (≈161).
- Copy `world-iter541/run-scratch/outside-s2.sh` + `bounded.py` + `sketch_count.py` forward and re-pin `BASE_SHA`/`S`.
- Add the `older-reader` and `ripple` legs (E1(f)).
- Re-run `world-iter539/exec-scratch/schema-mutants.sh` for E2's 16.
- Keep-markers: `world-iter539` (schema-mutants) and `world-iter541` (runner). `world-iter540`'s was removed.

## 542 — 2026-12-16 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2b3 LANDED (PR #1045): credentials migration 14 installs the onboarding tables, the 12-site downgrade ripple and E2's 16 DDL witnesses, 250 of 250; judge Agent `sonnet` r1 PASS 90, 0 blocking; amendment E4 [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a S2b is now at 3 of 8 checkpoints. Credentials schema 14 is live in code: a fresh store and an explicit startup upgrade both install `onboarding_actions` and `onboarding_effects`. An older binary refuses a v14 file without touching it. Nothing in production calls the onboarding API yet; that starts at S2d.

**Pick.** Row 269 S2b3. It was 541's **Next**, P1 in Mark's holiday reorder (#1040), and first in the 2026-12-15 directive order.

- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 0 OPEN. `mission_decisions.sh --check` is valid.
- **Gate 0:**
  - Stamped first. `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 has 1 allowlisted directive of 25 comments, already processed (id `IC_kwDOThhN288AAAABzJjpCg`). 0 are new. Re-read before this record: still 1 of 25 comments, unchanged.
  - Step 6a: rc 0. There are 0 crash notices since the watermark on #1002/#845 (control 107:4). The single transcript-scan notice on #845 (iteration 523) is out of window.
  - Inbox `mission-world`: 0 unread at the start; still 0 unread before this record. Controlplane: the mission Go cache is 61 GB (informational).
  - Skill: the resolved symlink and the pin both equal origin on all 14 files. Driver pin `c4aec4b10`, drift 2.
  - Not a rotation week. This week's external-issue sweep already ran at iteration 532.
- **Gate 1:**
  - origin/dev = `ffb2a018` (541's record merge). Local dev was at `bbb5bbe3`: 7 behind, 0 ahead. State was read from origin, and the shared tree was not touched.
  - Dev CI on `ffb2a018` is green: 4/4 check-runs, CI attempt 2. That attempt-1 red is 541's recorded row 266 instance.
  - Open PRs from the account: #1044, #1039, #1028 and #1027. All are attended branches, not mission branches; none touches an S2b3 file.
- **Orphan traces:** none. Every slot was clean and held 541's landed branches, and no `world-iter542` state existed before this fire.

**Routing evidence:**
- **Bases.**
  - Gate 1 base `ffb2a018de5f8378c04df4f6f7728a148900a519`@2026-12-16T15:45:51Z, re-measured identical at the exec slot acquire.
  - Gate 4 base=`b9bb92825091fa809a85e1796c0bf032c9041842`@2026-12-16T18:05:58Z (the S2b3 merge; record slot `record-1` acquired there).
  - Gate 3b targets: PR head `2895d7daeab1565d6bd994814cabbc6897da9486`, then merge `b9bb92825091fa809a85e1796c0bf032c9041842`.
- **Resolver (driver env):** executor `recipe codex:gpt-6.2-sol declared:provider-pin`, evaluator `agent-tool sonnet declared:alias-pin`. `MISSION_OVER_RATION` is empty. No designer or planner was due, because design r2 and the S2b plan have landed.
- **Executor:** codex `gpt-6.2-sol` through `mission_scoped_run.sh codex-role`, `--sandbox workspace-write`. The probe was rc 0, and the one run was rc 0 in 1,635 s with `STATUS: DONE`. Directive: `world-iter542/exec-scratch/directive-run1.md`.
- **Evaluator:** the Agent tool (`subagent_type general-purpose`, `model sonnet`, foreground). The prompt started with `MISSION-ROLE: evaluator`. It ran in its own slot `judge-1` at `d87eb97d`, with directive `world-iter542/judge-scratch/directive-r1.md`: 578 s, 24 tool uses, 87,882 tokens.
- **Token use:** controller `claude-opus-5-5`: tok not reported. Executor `codex:gpt-6.2-sol`: 238,794. Evaluator Agent `sonnet`: 87,882.
- **Metered:** $0 of the $5 budget.
- **Operator's standing request met.**
  - The executor resolved to a provider pin, so it ran through the codex recipe, as the routing table says.
  - The evaluator resolved to `agent-tool sonnet` and was spawned with the Agent tool. It was independent: OpenAI `gpt-6.2-sol` generated, and Anthropic `claude-sonnet-5-5` judged in a fresh context and its own worktree.
  - No role failed to spawn.

**What landed (PR #1045; commits `d87eb97d` code, `2895d7da` plan E4):**
- `host/store/credentials.go` +9/−3:
  - `credentialsSchemaVersion` 13 → 14.
  - The exact sorted 17-table `case version == onboardingVersion` sits above the preserved 15-table v13 case.
  - `if version < onboardingVersion` appends `onboardingSchemaSQL` after the v13 step in the upgrade transaction.
  - The fresh-create concatenation ends with `onboardingSchemaSQL`.
- `host/store/onboarding_migration_test.go` +165: `TestOnboardingMigration14`.
  - M6: a v14 missing `onboarding_effects` is refused on upgrade, unchanged.
  - M1: a fresh file equals the embedded DDL, and a read-only reopen shows 17 tables at version 14.
  - M2: a genuine v13 built from the prior concatenation opens at 13, upgrades once, equals fresh, and the repeat upgrade returns false.
  - M3: the old DDL and every v13 table's dump are hashed before and after the upgrade, with one minted credential.
  - M4: `CREATE INDEX onboarding_pending ON session_credentials(episode_id)` makes the upgrade fail, and the stamp stays 13 with the schema unchanged.
  - M5: a v15 file is refused with the exact newer diagnostic, and the file is unchanged.
- `host/store/onboarding_schema_test.go` +31/−6:
  - E2(a): 16 column-specific witnesses, 12 action rows and 4 effect rows.
  - E2(b): per-row markers on D2, D3, D5, D6, D11 and D14.
- `host/store/credentials_test.go` +2/−2: the independent literal becomes 14.
- The 12 downgrade sites, +12/−12 in 11 files: each DROP sequence now starts `DROP TABLE IF EXISTS onboarding_effects; DROP TABLE IF EXISTS onboarding_actions;`.
- `docs/QUICKSTART.md` +8: take a consistent backup with writers stopped; the exact refusal a v13 binary prints; roll back by restoring the backup; later writes are lost.
- **Total 227/23 = 250.** The plan estimated 161 with E2. Every witness was in place at the cap, so no split was needed. The 541 directive fix (the stop point applies only while witnesses remain) held.

**Executor gates (in the sandbox; claims):**
- The machine plan's full `executor_fence` was rc 0, with the eight `TestOnboardingProof` families.
- All 15 ripple witnesses ran in their own packages.
- `verify_ail.sh` Leg 2j: 166 tests.
- Whole `store`, `approval` and `authority` passed. Whole `daemon` and `cmdworldd` were UNINFORMATIVE UNDER SANDBOX (bind denied).
- Mutants: M1–M6 plus two diff-anchored ones, 8/8; M7 at 12/12 sites.
- DDL sweep, 85 mutants: 82 killed, 3 survived, 0 NOOP. E2's 16 were all killed. The `eff-fk-state` edit was replaced so that it changes bytes.

**Controller legs (outside the sandbox, at `d87eb97d`).**
- **Runner.** `world-iter542/run-scratch/outside-s2.sh` (sha256 `d244261a…`), re-pinned to `ffb2a018` and given three new legs, `named-s2b3`, `ripple` and `older-reader` (E1(f)).
- **Every commit-fence leg rc 0:**
  - `named-s2b3`: 8 families; store 212 PASS including `TestOnboardingMigration14`; preview; sketch 166/100.
  - `older-reader`: details below.
  - `ripple`: 11 cmd, 1 authority and 2 daemon witnesses, 1 store, plus a census of 12/12 sites prefixed.
  - `named-s2a8`, `v4-parity`, `v4-parity-store`, `context-roots`.
  - Static: fmt, vet, vet-linux, pure-approval, no-mint-judge, no-exec-site, no-onboarding-caller.
  - semantic-share, lawratchet.
  - Whole packages: approval, store, authority, daemon (542 s), cmdworldd (439 s), compile.
  - broker-guard (41 PASS), boundary, verify_ail (44 s), verifygate (277 s).
- **`older-reader`.**
  - A v14 file made by the candidate was opened by a reader built from base `ffb2a018`. It refused with `user_version 14 is newer than this binary's 13; use a compatible binary`, byte for byte the text QUICKSTART quotes.
  - The file's sha256 and line count were unchanged.
  - A v13 control made by the base opened read-only.
  - The M5-style mutant of the base reader was killed.
- **Base negative controls (base slot at `ffb2a018`):**
  - `older-reader` rc 3 (the base writes v13).
  - `named-s2b3-store` rc 3 (`TestOnboardingMigration14` absent).
  - Ripple census rc 1 (0 of 12 sites prefixed). The ripple witnesses themselves pass at base, as expected.
- **Full `./...` (`all`):** one red.
  - The red was `host/broker` `TestExecProbeReverseLegChattyForeignHolderIsRetried/linux-bound-clean-close`, at load ≈10: "a listener … accepted the host's dial and answered nothing to World's hello within 500 ms".
  - The diff touches 0 `host/broker` lines.
  - Run alone 5× on the candidate and 5× on the base, it passed 5/5 each time.
  - This is row 296's class, in a sibling test, and is recorded there.

**Judge r1 (Agent `sonnet`): PASS 90, 0 blocking** (fidelity 23, gates 20, mutation 22, size 11, safety 14).
- It re-derived the QUICKSTART diagnostic from the base source.
- It re-ran M1–M6, each killed on its own labelled row (M4 in E1(b)'s wrapped form), and M7 at 6 sites, all killed.
- It re-ran the DDL sweep on its own copy: 82/3/0, with E2's 16 each killed by its own row.
- It reported six non-blocking findings:
  - **N1.** M3's fixture fills only `session_credentials`. The controller reproduced it in a copy of `d87eb97d` against **whole** `./host/store`: appending `DELETE FROM narrow_children;`, `DELETE FROM package_reservations;` or `DELETE FROM operator_actions;` to the upgrade survives all three (control green, restore verified). That is stronger than the judge filed. → **E4(a): S2b4 seeds every v13 table (≈+15).**
  - **N2.** The `observe` dumps are sorted rather than ordered, and the file newline count adds nothing.
  - **N3.** Statement order is unobserved. It is equivalent today → E4(b).
  - **N4.** `pend-idx` → E4(c): S2b6 pins it with `EXPLAIN QUERY PLAN`.
  - **N5.** The QUICKSTART note is accurate.
  - **N6.** The M5 kill is specific.
- The judge's sweep-script diff found only the `eff-fk-state` fix and a harness rewrite: legitimate.

**Amendment E4** (in the plan):
- (a) S2b4 seeds every v13 table before M3's upgrade.
- (b) A later onboarding migration that references an older table adds an ordering row.
- (c) S2b6 pins `onboarding_pending`.
- (d) Budget: cumulative 711 against the plan's 498. The projection is ≈1,621 of 1,400, and S2b8a/b remain the sub-sprint S2b′. Checkpoints have each landed 40–90 over estimate, so S2b7 may also cross; each fire re-measures before routing.

**Gate 3b:**
- **PR #1045, attempt 1:** `go race gate` red. `host/daemon` `TestDaemonBindsExecLongAndShutsItDown/shutdown`, `workspace_exec_long_test.go:68` "daemon teardown = {PGID:59215 Status:abandoned}, <nil>, active=0" (run 49851764645, job 153612660632; the job log was read).
  - This is row 299's flake.
  - The diff's only `host/daemon` change is one fixture line in `surface_approve_rig_test.go`.
  - `rerun --failed` → attempt 2 red again, this time on row 297's flake: `host/broker` `TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential/host/broker/exec_long.go/driver0`, `registry_publish_test.go:1258` "driveExecLongHostNode Start: sandbox-start: cannot identify gated sandbox process" (job 153627437587; the only `--- FAIL` in the log; the `WARNING: DATA RACE` lines are the intentional racecontrol fixture). The diff touches 0 `host/broker` lines. A second `rerun --failed` → **attempt 3 4/4 green** (race job 153644384112). Mergeable CLEAN; the close-keyword scan found 0 hits (control `fixes #9` matched); merged with `--match-head-commit`.
- **Merge `b9bb9282`:** dev CI attempt 1 red on row 266's flake: `cmd/ailang-worldd` `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision`, `episode_finish_surface_rig_test.go:410` "1 decisions (1 named sha256:c94e1ef8…); the record names sha256:c94e1ef8…" (run 49865399180, race job 153661076155) — the same line and shape as the docs-only `ffb2a018` instance; the diff's only `cmd/ailang-worldd` change is one ripple DROP line in a different test (`TestPutFinishVerbRequestRefusals`) on its own store. `rerun --failed` → **attempt 2 4/4 green** (race job 153673215799).

**Flakes recorded:**
- Row 299: this PR's attempt-1 instance.
- Row 297: this PR's attempt-2 instance.
- Row 266: the S2b3 merge's attempt-1 instance (below).
- Row 296: the controller's local `./...` instance in `TestExecProbeReverseLegChattyForeignHolderIsRetried`.
- Row 266: 541's unrecorded record-merge instance. Merge `ffb2a018` (#1043, docs only), run 49808603175 attempt 1, `go race gate` job 153459316834: `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision`, `episode_finish_surface_rig_test.go:410` "1 decisions (1 named sha256:36a61d03…)". Attempt 2 4/4 green.

**Ruled out:**
- That the `all`-leg broker red came from this diff. It touches 0 `host/broker` lines, and the test passed 10/10 alone across the candidate and the base.
- That the PR race red came from the ripple's daemon fixture line. The failing test is exec-long teardown, which reads no credentials fixture; the line, message and shape match row 299.
- The first N1 reproduction (control rc 1). It was an instrument failure: the partial archive had no `cmd/`, so the census test's repo walk failed. It was re-run on a full archive and the control was green.

**Retro:**
- **The executor's line budget ran exactly to the cap, again.** S2b1 used 225/225, S2b2 236/250 and S2b3 250/250, against estimates of 162, 191 and 161. The test files carry the overshoot every time (+138, +145, +165 against +86–92). This is the third instance in a row.
  - Process fix, recorded in E4(d): every later fire re-measures the cumulative before routing, rather than trusting the plan's per-checkpoint numbers.
  - If S2b4 also lands ≥60 over its estimate, the controller should re-plan S2b5–S2b7 against measured test cost before S2b5's run.
- **A judge finding was bigger than filed** (gate-2 rule (b), reproduce before dismissing). N1 was filed as covered by the whole package for one table. For three others the whole package is blind too.
- **The runner's leg labels chain across sub-legs** (`ripple-cmd-authority-daemon-store-census`). This is the known cosmetic `gate` helper behaviour, and every rc is correct.

**Next:** S2b4: bind admission and lazy expiry. That is `onboardingQueueDecision` + `onboardingExpired` (Q1–Q4) and the queue-law binding (E3(b)), **plus E4(a)'s per-table M3 seeding (≈150)**.
- Copy `world-iter542/run-scratch/{outside-s2.sh,bounded.py,sketch_count.py,probe/}` forward.
- Re-pin `BASE_SHA`/`S`.
- Add a `named-s2b4` leg (verify_ail, verifygate and `TestProfilePreviewLaws` are due at S2b4).
- Keep-marker: `world-iter542` (runner).

## 543 — 2026-12-16 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2b4 LANDED (PR #1049): the onboarding queue and expiry laws, their Go mirrors and E4(a)'s per-table M3 seeding, 221 of 250; judge Agent `sonnet` r1 PASS 93, 0 blocking; amendment E5 re-plans S2b5–S2b8 [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a S2b is now at 4 of 8 checkpoints. The two admission laws are proved and bound: `onboardingQueueDecision` (link, conflict, capacity, admit) and `onboardingExpired` (only the three pending states expire, at equality). The migration test now notices a lost row in any v13 table. Nothing in production calls the onboarding API yet; that starts at S2d.

**Pick.** Row 269 S2b4. It was 542's **Next**, P1 in Mark's holiday reorder (#1040), and first in the 2026-12-15 directive order.

- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 0 OPEN. `mission_decisions.sh --check` is valid (134 rows).
- **Gate 0:**
  - Stamped first. `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 has 1 allowlisted directive of 27 comments, already processed (id `IC_kwDOThhN288AAAABzJjpCg`). 0 are new.
  - Step 6a: rc 0. There are 0 crash notices since the watermark on #1002/#845 (control 107:4). The single transcript-scan notice on #845 (iteration 523) is out of window.
  - Inbox `mission-world`: 0 unread. Controlplane: the mission Go cache is 67 GB (informational; 61 GB at 542).
  - Skill: the resolved symlink equals origin on all 14 files (the V1 checkout behind it is 3 commits behind origin, none touching the skill). Driver pin `MISSION_DRIVER_ROOT` = the `world` pin worktree.
  - Not a rotation week. This week's external-issue sweep already ran at iteration 532.
- **Gate 1:**
  - origin/dev = local dev = `8e9ee0d4` (#1039, the attended Docparse Workbench merge, after 542's record). No file it touches is an S2b4 file (0 hits for `host/store`, `onboarding`, `semantic-laws`, `verify_ail`, `sketches`, `lawratchet`).
  - Dev CI on `8e9ee0d4` is green: 4/4 check-runs.
  - Open PRs from the account: #1028 and #1027, both attended website branches. Neither touches an S2b4 file.
- **Orphan traces:** none. Every slot was clean and held 542's landed branches, and no `world-iter543` state existed before this fire.

**Routing evidence:**
- **Bases.**
  - Gate 1 base `8e9ee0d41f2243ba0171e609dda49282267a935f`@2026-12-16T19:45:37Z, re-measured identical at the exec slot acquire.
  - Gate 4 base=`a26e689d88958f5d4f689b50d7ccc58253f67eaa`@2026-12-16T20:58:46Z (the S2b4 merge; record slot `record-1` acquired there).
  - Gate 3b targets: PR head `0e087f5d430efe4e3bfe3b34f8337fa495ad9afa`, then merge `a26e689d88958f5d4f689b50d7ccc58253f67eaa`.
- **Resolver (driver env):** executor `recipe codex:gpt-6.2-sol declared:provider-pin`, evaluator `agent-tool sonnet declared:alias-pin`. `MISSION_OVER_RATION` is empty; `MISSION_ROUTING_NOTE` is empty. No designer or planner was due: design r2 and the S2b plan have landed.
- **Executor:** codex `gpt-6.2-sol` through `mission_scoped_run.sh codex-role`, `--sandbox workspace-write`.
  - The first probe, run from `/tmp`, returned rc 1 with "Not inside a trusted directory". That is an instrument failure, not a lane failure. The same probe from the exec worktree returned rc 0 (`ok`).
  - The one run was rc 0 in 621 s with `STATUS: DONE`. Directive: `world-iter543/exec-scratch/directive-run1.md`.
- **Evaluator:** the Agent tool (`subagent_type general-purpose`, `model sonnet`, foreground). The prompt started with `MISSION-ROLE: evaluator`. It ran in its own slot `judge-1` at `273f12b8`, with directive `world-iter543/judge-scratch/directive-r1.md`: 315 s, 21 tool uses, 74,221 tokens.
- **Token use:** controller `claude-opus-5-5`: tok not reported. Executor `codex:gpt-6.2-sol`: 163,783. Evaluator Agent `sonnet`: 74,221.
- **Metered:** $0 of the $5 budget.
- **Operator's standing request met.**
  - The executor resolved to a provider pin, so it ran through the codex recipe, as the routing table says.
  - The evaluator resolved to `agent-tool sonnet` and was spawned with the Agent tool. It was independent: OpenAI `gpt-6.2-sol` generated, and Anthropic `claude-sonnet-5-5` judged in a fresh context and its own worktree.
  - No role failed to spawn.

**What landed (PR #1049; commits `273f12b8` code, `0e087f5d` plan E5):**
- `design_docs/sketches/onboarding.ail` +34:
  - `onboardingQueueDecision(seen, same, occupied, pending)`: `requires pending >= 0`, and the contract states each outcome as an iff: link iff seen && same; conflict iff (seen && !same) || (!seen && occupied); capacity iff !seen && !occupied && pending >= 16; admit iff !seen && !occupied && pending < 16. 8 rows, the plan's Q1 tuples.
  - `onboardingExpired(state, expires, now)`: result iff state ∈ {draft, requested, confirmed} && expires <= now. 12 rows: equality for all ten states, plus draft one second before and after.
- `host/store/onboarding_queue.go` +20: the unexported Go mirrors (a switch, and one boolean expression). No imports.
- `host/store/onboarding_queue_drift_test.go` +61: `TestOnboardingQueueLaws`. It requires exactly 8 and 12 rows with distinct inputs, replays every row against the mirrors, and pins each law's signature-through-contract SHA-256.
- `design_docs/semantic-laws.json` +3/−2: the binding (31 bindings, 203 bound laws) and the ratchet scope glob `host/store/onboarding_*.go` (14 globs, 69 policy files).
- `scripts/verify_ail.sh` +2/−2: `REQUIRED_VERIFIED` gains both laws (6 onboarding proofs), and Leg 2j's row counts gain 8 + 12 (186).
- `host/store/onboarding_migration_test.go` +79/−18, amendment E4(a):
  - M3 seeds one row in every v13 table through the real writers (allowance grant, allowance mint, narrow and revoke, operator request, passkey enrolment) plus raw INSERTs for five tables. It requires each per-table dump to hold exactly one row.
  - M3 runs the production `upgradeCredentials` step on the raw fixture handle, so a lost parent row is seen by the dump rather than hidden behind an FK refusal.
  - M2 runs the public `UpgradeCredentials` on a `VACUUM INTO` copy and compares the same dumps. FK is enforced there: every non-memory credentials DSN carries `_pragma=foreign_keys(1)` (`credentials.go:384`). The controller read this to settle the one claim the judge could not reproduce.
- **Total 199/22 = 221.** The plan estimated ≈150 (135 + E4(a)'s 15); E4(a) alone took 97.

**Executor gates (in the sandbox; claims):** the machine plan's `executor_fence` rc 0, with the eight `TestOnboardingProof` families. `ai-check` passed with 6 verified and 0 errors, counterexamples, inconclusive or skipped. `ailang test` ran 186 named rows, all passing. `verify_ail.sh` Leg 2j reported 186. Whole `store`, `approval` and `lawratchet` passed. The census read 497 production files, `Background=70`, `WithoutCancel=7`, and no pin edit. Mutants: 32 of 32 killed.

**Controller legs (outside the sandbox, at `273f12b8`).**
- **Runner.** `world-iter543/run-scratch/outside-s2.sh` (sha256 `e3b64d7f…`), re-pinned to `8e9ee0d4`, with a new `named-s2b4` leg. That leg runs approval families, a store gate with `TestOnboardingQueueLaws` and the S2b3 names, `TestProfilePreviewLaws`, and a sketch count of 186 = 166 + 8 + 12.
- **Every commit-fence leg rc 0:**
  - `named-s2b4`: 8 families; store 213 PASS; preview; sketch 8/12/186.
  - `named-s2a8`, `v4-parity`, `v4-parity-store`, `context-roots`.
  - Static: fmt, vet, vet-linux, pure-approval, no-mint-judge, no-exec-site, no-onboarding-caller.
  - semantic-share, lawratchet.
  - Whole packages: approval, store, compile.
  - verify_ail (46 s), broker-guard (41 PASS), boundary.
  - verifygate: rc 1 at load ≈15 on row 289's flake (details below); re-run alone at lower load, rc 0 in 338 s.
- **Base negative controls (base slot at `8e9ee0d4`):** `named-s2b4-store` rc 3 (`TestOnboardingQueueLaws` absent), sketch count rc 3 (166, 0 queue, 0 expiry). Every other baseline leg was rc 0, so the executor's gate list was green at base before routing.
- **E4(a) reproduced by the controller.** In a copy of `273f12b8`, appending `DELETE FROM narrow_children;` to the upgrade's onboarding statement fails at `onboarding_migration_test.go:149` "M3 changed dump for SELECT * FROM narrow_children … 0 lines, want … 1". This is the mutant that survived at `d87eb97d`. The control was green, the restore was byte-identical, and the re-run was green.
- **Full `./...` (`all`):** 1,105 s at load 15–37, five reds in three packages. The diff touches 0 lines in any of them.
  - `host/broker` `TestExecProbeForeignListenerOnTheReversePortDoesNotRefuse/chatty`: "reverse leg: a listener on 127.0.0.1:50017 accepted the host's dial and answered nothing to World's hello within 500 ms". This is row 296's class.
  - `host/broker` `TestExecProtectedCheckTimeout/reserve-after-before`: "protected Git ls-files: broker: handler subprocess timed out after 3s".
  - `host/surfacepage` `TestApprovePageScript` and `TestDecidePageScript`: "node harness approve: exit status 1".
  - `host/verifygate` `TestMissionConfigDefaultFlowIntegration/{valid,invalid}_ledger`: "default-flow fixture timed out" (row 289).
  - Run alone on candidate and base at load ≈5, each passed (rc 0 on both). Run alone 3× on each tree at load 25–37, the verifygate test failed 3/3 on BOTH. It is load-bound and present at base.

**Judge r1 (Agent `sonnet`): PASS 93, 0 blocking** (fidelity 24, gates 20, mutation 24, size 11, safety 14).
- It re-derived the four-outcome table from the plan's prose and found it matched the contract, the sketch body and the Go switch.
- It re-ran Q1 (four edits), Q2 (both), Q3 (one per law), the four L3 edits and Q4. Each was killed on its named assertion.
- It re-ran 8 of the 15 E4(a) deletions, including `narrow_children`, `package_reservations` and `operator_actions`. Each was killed on its own table's M3 dump line.
- Its own mutants: a DELETE only on the public upgrade path was killed by `compare(upgraded)`, and survived with that line removed, so the M2 comparison is load-bearing. The sketch-body edits survive the Go replay by construction, but are killed by `verify` and `ailang test`.
- Its findings, all non-blocking:
  - The M2/M3 restructuring is a strengthening.
  - The size is over plan, and a re-plan is warranted before S2b5.
  - One claim was not reproduced: M2's FK enforcement. The controller settled it by reading `credentials.go:384`.

**Amendment E5** (in the plan):
- (a) **Re-plan before S2b5.** Every checkpoint has landed over its estimate: S2b1 +63, S2b2 +45, S2b3 +89, S2b4 +71. 542's retro trigger (≥60 over at S2b4) fired. The cumulative is 932 against the plan's 633, and S2b5–S2b7 at their estimates would reach ≈1,432 before S2b8. So the next fire routes the planner: re-estimate S2b5–S2b8 from the measured test cost, split at the 1,400 cap, and carry the rest into the sub-sprint S2b′. No scope cut and no dropped witness.
- (b) Later migration tests follow S2b4's raw-handle plus public-upgrade shape.
- (c) Sketch-body mutants are verify_ail's to kill, so a checkpoint that adds a law keeps both legs in its fence.

**Gate 3b:**
- **PR #1049, attempt 1:** 4/4 green on head `0e087f5d` (run 49898778940). Between the PR and the merge, dev advanced from `8e9ee0d4` to `96e8dcce` (#1047, #1048: attended surface work in `host/daemon` and `host/surfacepage`, 0 file overlap with this PR), a benign advance; mergeable CLEAN; the close-keyword scan found 0 hits (control `fixes #1` matched); merged with `--match-head-commit`.
- **Merge `a26e689d`:** dev CI 4/4 green at attempt 1 (run 49903282720).

**Flakes recorded:**
- Row 289: the controller's verifygate leg and `./...` instances (load 15–37), plus 3/3 alone on candidate AND base at load 25–37, and pass alone on both at load ≈5.
- Row 296: the controller's `./...` instance in `TestExecProbeForeignListenerOnTheReversePortDoesNotRefuse/chatty`.
- No row: `TestExecProtectedCheckTimeout/reserve-after-before` and the `host/surfacepage` page-script pair. Both are local, under load, and passed alone on both trees. They are recorded here only.
- Remote CI: none this iteration (PR and merge both green at attempt 1).

**Ruled out:**
- That any `./...` red came from this diff. It touches 0 lines in `host/broker`, `host/surfacepage` or `host/verifygate`, and each red passed alone on both candidate and base.
- That the first codex probe's rc 1 was a lane failure. It ran from `/tmp`, which codex refuses as an untrusted directory; the same probe from the worktree was rc 0.
- That M3's raw-handle upgrade weakens the migration test. It calls the production `upgradeCredentials`, the 15 deletions are each killed through it, and M2 still runs the public FK-enforced upgrade with the same dump comparison.

**Retro:**
- **The over-estimate pattern is now four for four, and the trigger fired.** Each checkpoint landed 45–89 lines over, always in the test files, while production code held its estimate (S2b4's `onboarding_queue.go` is 20 lines against 33).
  - Process fix, in E5(a): the next fire re-plans S2b5–S2b8 before any executor runs.
  - Planner directive note for that fire: estimate tests from measured multipliers. Tests have run 1.6–2.0× their estimates; production code has held.
- **Load-bound reds cost a re-run, not a diagnosis.** The controller's fence ran while the judge ran its own gates in its slot, so the verifygate leg met load ≈15 and the `all` leg 15–37. Both trees failed row 289's test 3/3 at load 25–37, and both passed it alone at ≈5. Starting the long whole-package legs (verifygate, `all`) after the judge returns would have saved the re-run. That is a runner-order note for the next fire, not a code change.
- **An instrument failure that looked like a lane failure.** The codex probe recipe has no `-C`, so run from `/tmp` it hits codex's trusted-directory check. One instance so far; recorded, not routed.

**Next:** re-plan S2b5–S2b8, per E5(a). Route the planner (`codex:gpt-6.3-astra` per `$MISSION_PLANNER_MODEL`) to re-estimate them from measured test cost and split at the 1,400 cap into S2b and S2b′. Then run S2b5 (the V4 side of the shared budget) from the re-plan.
- Copy `world-iter543/run-scratch/{outside-s2.sh,bounded.py,sketch_count.py,probe/}` forward.
- Keep-marker: `world-iter543` (runner).

## 544 — 2026-12-17 — row 269 `w-ui-profile-propose-and-presets` Phase 2a: amendment E6 re-plans S2b at the 1,400 cap (S2b′ split, no scope cut) and S2b5 LANDED (PR #1051): V4 admission shares the onboarding pending cap and ID space, 213 of 250; judge Agent `sonnet` r1 PASS 84, 0 blocking; amendment E7 [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a S2b is at 5 of 6 checkpoints after the re-plan; the remainder moves to the sub-sprint S2b′. V4 operator requests now count live onboarding rows against the shared cap of 16 and refuse an action ID that an onboarding row holds. Nothing in production calls the onboarding API yet; that starts at S2d.

**Pick.** Row 269 S2b: the E5(a) re-plan, then S2b5. It was 543's **Next**, P1 in Mark's holiday reorder (#1040), and first in the 2026-12-15 directive order.

- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 0 OPEN. `mission_decisions.sh --check` is valid.
- **Gate 0:**
  - Stamped first. `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 holds 1 allowlisted directive, already processed (id `IC_kwDOThhN288AAAABzJjpCg`). 0 are new.
  - Step 6a: rc 0, 0 crash notices in window. The single transcript-scan notice on #845 (iteration 523) is out of window. The #845 watermark file is absent, so that read is a single read (DEGRADED, as at 543).
  - Inbox `mission-world`: 0 unread.
  - Skill: the resolved symlink equals origin on SKILL.md and all 13 resource files; the pin copy too.
  - Not a rotation week.
- **Gate 1:**
  - origin/dev = local dev = `229fa444` (543's record merge, #1050).
  - Dev CI on `229fa444` is green: 4/4 check-runs.
  - Open PRs from the account: #1028 and #1027, attended website branches. Neither touches an S2b file.
- **Orphan traces:** none. No `world-iter544` state existed before this fire.

**Routing evidence:**
- **Bases.**
  - Gate 1 base `229fa444809c4a3e7638f57efccf66d7dc6ee3b5`@2026-12-16T23:45:39Z, unchanged at the plan and exec slot acquires and at the merge.
  - Gate 3b targets: PR head `1da63147e7a2b91fe79eb325182ca7c048dd1d7a`, then merge `cf14a3d93e0d14ba5f381bd2e3811fcaf7d25c80`.
- **Resolver (driver env):** planner `recipe codex:gpt-6.3-astra declared:planner-lane-default-pin`, executor `recipe codex:gpt-6.2-sol declared:provider-pin`, evaluator `agent-tool sonnet declared:alias-pin`. `MISSION_OVER_RATION` is empty. No designer was due: design r2 has landed.
- **Planner:** codex `gpt-6.3-astra` through `mission_scoped_run.sh codex-role`, `--sandbox workspace-write`, from the plan slot. Probe rc 0 (`ok`). One run, rc 0 in 515 s, `STATUS: DONE`, 145,156 tokens. Directive: `world-iter544/ctl-scratch/planner-directive.md`.
- **Executor:** codex `gpt-6.2-sol`, same recipe, from the exec slot. Probe rc 0. One run, rc 0 in 409 s, `STATUS: DONE`, 94,525 tokens. Directive: `world-iter544/exec-scratch/directive-run1.md`.
- **Evaluator:** the Agent tool (`subagent_type general-purpose`, `model sonnet`, foreground). The prompt started with `MISSION-ROLE: evaluator`. It ran in its own slot `judge-1` at `f18bd0f5`, with directive `world-iter544/judge-scratch/directive-r1.md`: 257 s, 12 tool uses, 71,259 tokens.
- **Token use:** controller `claude-opus-5-5`: tok not reported. Planner `codex:gpt-6.3-astra`: 145,156. Executor `codex:gpt-6.2-sol`: 94,525. Evaluator Agent `sonnet`: 71,259.
- **Metered:** $0 of the $5 budget.
- **Operator's standing request met.** Planner and executor resolved to codex pins and ran through the codex recipe, as the routing table says. The evaluator resolved to `agent-tool sonnet` and was spawned with the Agent tool; OpenAI generated and Anthropic `claude-sonnet-5-5` judged, in a fresh context and its own worktree. No role failed to spawn.

**What landed (PR #1051; commits `5273f035` plan E6, `f18bd0f5` code, `1da63147` plan E7):**
- **Amendment E6 (planner).** Measured S2b1–S2b4 at 932 lines: production 250 (0.90× of its estimates), tests 682 (1.77×). Re-estimated S2b5–S2b8 with tests at 1.8× and split at the 1,400 cap:
  - S2b keeps S2b5 (206) and S2b6 (225), cumulative 1,363.
  - The sub-sprint S2b′ takes S2b7a (216), S2b7b (192), S2b8a (224) and S2b8b (142): 774 of 1,000.
  - No witness or scope dropped. The machine plan carries the `sub_sprints` block and the E6 record under `controller_amendments`.
- **S2b5 code (executor), 213 of 250 (+205/−8):**
  - `host/store/onboarding_queue.go` +34: the private transaction helper `onboardingQueueFacts(ctx, tx, version, now, id, episode)`. It reads the V4 pending count (`requested`/`confirmed`, `expires_at > now`), V4 ID anywhere, and an active V4 episode. Only on v14 does it run one sibling query: the live `draft`/`requested`/`confirmed` onboarding count and the onboarding ID anywhere. A missing sibling table on v14 is an error, never an older schema.
  - `host/store/operator_actions.go` +11/−8: `insertOperatorAction` feeds those facts to `onboardingQueueDecision(false, false, occupied, pending)`; only `admit` inserts, and the unreachable `default:` arm refuses as a conflict.
  - `host/store/onboarding_capacity_test.go` +160: `TestOnboardingCapacity/operator` C1 (draft, requested, confirmed sibling fills the 16th slot, with operation and review replays), C2 (an expired sibling frees the slot), C3 (an onboarding-held ID conflicts), C4 (v10, v13 and v14: older schemas run no sibling SQL).
  - E6 planned 206 (58 production, 148 test). Production landed at 53 and tests at 160: the test multiplier held within 8%.

**Executor gates (in the sandbox; claims):** the S2b5 fence rc 0; 8 of 8 prescribed mutants killed plus its own `'confirmed'` deletion; its V4 time-filter mutant survived as equivalent (V4 expiry runs first in the same transaction). Snapshots matched; gofmt clean.

**Controller legs (outside the sandbox, at `f18bd0f5`).**
- **Runner.** `world-iter544/run-scratch/outside-s2.sh`, re-pinned to `229fa444`. It gains the two S2b5 files in TOUCHED, `TestOperatorPrune` and `TestOperatorTerminalExclusion` in `v4-parity-store`, and a new `named-s2b5` leg (the S2b4 set plus `TestOnboardingCapacity` and the V4 admission tests, a capacity-family check, and the sketch count 186).
- **Every commit-fence leg rc 0:**
  - `named-s2b5`: store 241 PASS; capacity family rc 0; sketch 186.
  - `named-s2a8`, `v4-parity`, `v4-parity-store`, `context-roots`.
  - Static: fmt, vet, vet-linux, pure-approval, no-mint-judge, no-exec-site, no-onboarding-caller.
  - semantic-share, lawratchet.
  - Whole packages: approval, store, compile.
  - verify_ail (52 s), broker-guard (41 PASS), boundary, verifygate (300 s). Per 543's retro, the long legs started after the judge returned; verifygate was green at the first attempt this time.
- **Base negative controls (base slot at `229fa444`):** `named-s2b5-store` rc 3 with only `TestOnboardingCapacity` absent (229 passes). Every other baseline leg was rc 0.
- **Full `./...` (`all`):** 51 packages passed; one red package, `host/verifygate` `TestMissionConfigDefaultFlowIntegration/{valid,invalid}_ledger` "default-flow fixture timed out" (row 289) at load 8–12. The diff touches 0 verifygate lines. Alone at load ≈4.5: rc 0 on the candidate (13 s) and on base `229fa444` (9 s).

**Judge r1 (Agent `sonnet`): PASS 84, 0 blocking** (fidelity 22, gates 20, mutation 19, size 13, safety 10).
- It re-derived E6's measured table from the four merges (76/149, 91/145, 20/230, 63/158), the split arithmetic (1,363 ≤ 1,400; S2b′ 774) and the F6 premise (`draft → failed` is a legal edge), and found every row and bound amendment assigned.
- It ran 25 mutants of its own. Every C-row mutant was killed on its row. Survivors: `opfilter` and `epiempty` (equivalent), `defarm` (the unreachable fail-closed `default:` arm), `t_c1ids` (covered by the later count), and two real gaps, `opid` (V4 ID `EXISTS … WHERE 0`) and `opstate` (V4 count `IN ('requested')` only). Both gaps pre-date S2b5: the old single-query predicate was equally untested.
- One finding ruled out by the controller: that the JSON carries no E6 record. It is at `.controller_amendments[]`; the judge looked under `.amendments`.

**Controller reproduction:** in disposable copies of `f18bd0f5`, `opid` and `opstate` survive (control 0, mutant 0, restore byte-identical). The executor's two C1 replay mutants, which the judge did not re-run, are killed at `onboarding_capacity_test.go:50` and `:55`.

**Amendment E7** (in the plan; binds S2b′ · S2b7b):
- (a) V4-side witnesses for the shared helper: C5 (a fresh V4 request reusing an existing V4 action ID refuses with `ErrOperatorConflict`, counts unchanged) kills `opid`; C6 (15 live V4 rows including a `confirmed` one; #17 refused with `ErrOperatorCapacity`) kills `opstate`. About +22 test lines: S2b7b ≈214, S2b′ ≈796 of 1,000.
- (b) The `default:` arm stays fail-closed and unpinned while the V4 caller passes `seen = false`.
- (c) S2b cumulative is 1,145 against E6's 1,138. S2b6 at 225 reaches ≈1,370 of 1,400, so the split stands; the S2b6 fire re-measures first.

**Gate 3b:**
- PR #1051 head `1da63147`: 4/4 green at attempt 1 (run 49939371521). Before merge: MERGEABLE CLEAN, origin/dev unmoved; merged with `--match-head-commit`.
- Merge `cf14a3d93e0d14ba5f381bd2e3811fcaf7d25c80` on dev: 4/4 green at attempt 1 (run 49942850688: host build + test, real AILANG binary, ailang-code verify, race). The `mission-base.sh record gate3b` stamp read `229fa444` because it ran before the main checkout fetched the merge; the poll was pinned to the merge SHA, and origin/dev = `cf14a3d9` afterwards.

**Flakes recorded:**
- Row 289: the controller's `./...` instance at load 8–12 (both subtests), green alone on candidate and base at ≈4.5.

**Ruled out:**
- That the `./...` red came from this diff: 0 verifygate lines touched, and it passed alone on both trees.
- That E6 lacks a machine record (the judge's note): it is under `controller_amendments`.
- That the first multi-file secret scan's `instrument-failure scanned=0` was a scan verdict. zsh did not word-split `$files`, so the scanner got one nonexistent path. Each file scanned alone was clean.

**Retro:**
- **The over-estimate pattern is resolved by measurement.** E6 estimated tests at 1.8×; S2b5's test landed within 8% of plan and the checkpoint at 213 of 250. Keep the measured multipliers for S2b6 and S2b′.
- **Running the long legs after the judge worked.** 543's runner-order note held: verifygate went green at the first attempt. The one row-289 red came from the `./...` leg at load 8–12 and cost only an alone re-run.
- **Two instrument traps in the controller's own scripts.** (1) zsh does not word-split an unquoted `$files`, so a multi-file secret scan got one path and reported `instrument-failure scanned=0`. The fix: scan per file, or run under `/bin/bash`. This is the controller-shell-is-zsh class again. (2) The runner's `gate()` rebinds a global `leg`, so a leg body that reads `$leg` after calling `gate()` wrote to the wrong rc and log names. It is fixed in the runner by saving `L=$leg`. Both were loud: an instrument failure, and a missing rc file.
- **The judge skipped the executor's C1 replay mutants.** The controller re-ran both, and both were killed. The next judge directive should name the executor's mutants it must re-run, not leave that implied.

**Next:** row 269 S2b6, which closes S2b. It covers the row and scanner, `ReadOnboardingAction`, the transaction-only sweep with one guarded UPDATE per ID, and E4(c)'s `EXPLAIN QUERY PLAN` pin on `onboarding_pending`. It is about 225 lines, reaching about 1,370 of 1,400.
- Re-measure before routing, as E6 requires.
- Run the `race` leg and the full landing union at the S2b exit.
- Then S2b′: S2b7a → S2b7b (with E7) → S2b8a → S2b8b.
- Copy `world-iter544/run-scratch/{outside-s2.sh,bounded.py,sketch_count.py,probe/}` forward and add a `named-s2b6` leg.
- Keep-marker: `world-iter544` (runner).

## 545 — 2026-12-17 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2b6 LANDED (PR #1053): deadline-bound onboarding reads and the keyed, transaction-only expiry sweep, 250 of 250, closing S2b at 1,395 of 1,400; judge Agent `sonnet` r1 PASS 89, 0 blocking; amendment E8 [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a sub-sprint S2b is complete (6 of 6 checkpoints, 1,395 of 1,400 lines); the sub-sprint S2b′ (S2b7a → S2b7b → S2b8a → S2b8b, ≈800 of 1,000) comes next. The store can now read an onboarding action under a deadline, project its expiry without writing, and expire due pending rows one guarded UPDATE at a time. Nothing in production calls the onboarding API yet; that starts at S2d.

**Pick.** Row 269 S2b6. It was 544's **Next**, P1 in Mark's holiday reorder (#1040), and first in the 2026-12-15 directive order.

- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 0 OPEN.
- **Gate 0:**
  - Stamped first. `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 holds 1 allowlisted directive, already processed (id `IC_kwDOThhN288AAAABzJjpCg`). 0 are new.
  - Step 6a: rc 0, 0 crash notices in window, 0 transcript notices since the watermark. The #845 watermark file is still absent, so the read is single-watermark (DEGRADED, as at 543 and 544).
  - Inbox: no unread message addressed to `mission-world` needing action (the newest unread controlplane items are this mission's own 543/544 reports and fleet 201).
  - Skill: the resolved symlink equals origin on SKILL.md and all 13 resource files.
  - Not a rotation week.
- **Gate 1:**
  - origin/dev = local dev = `3e44fc5c` (544's record merge, #1052).
  - Dev CI on `3e44fc5c` is green: 4/4 check-runs.
  - Open PRs from the account: #1028 and #1027, attended website branches. Neither touches `host/store`.
- **Orphan traces:** none. No `world-iter545` state existed before this fire; the `exec-1` slot held 544's merged branch.
- **Re-measure before routing (E6/E7(c)):** the five S2b merges measure 225 + 236 + 250 + 221 + 213 = **1,145** (first-parent diffs excluding `design_docs/planned/` and the mission files), matching E7(c). S2b6 at 225 would reach ≈1,370 of 1,400, so it was routed as planned.

**Routing evidence:**
- **Bases.**
  - Gate 1 base `3e44fc5c795b8cd19d654d68289065868aa82fae`@2026-12-17T03:45:14Z, unchanged at the exec and base slot acquires.
  - Gate 3b targets: PR head `b9196ecc911a05d347feb882140ab91792eefbe6`, then merge `d13bd825834bf2f759dd12df0fa32066f8b0231d`.
- **Resolver (driver env):** executor `recipe codex:gpt-6.2-sol declared:provider-pin`, evaluator `agent-tool sonnet declared:alias-pin`. `MISSION_OVER_RATION` is empty. No designer or planner was due: design r2 and the E6 plan have landed.
- **Executor:** codex `gpt-6.2-sol` through `mission_scoped_run.sh codex-role`, `--sandbox workspace-write`, from the exec slot. Probe rc 0 (`ok`). One run, rc 0 in 515 s, `STATUS: DONE`, 109,416 tokens. Directive: `world-iter545/exec-scratch/directive-run1.md`.
- **Evaluator:** the Agent tool (`subagent_type general-purpose`, `model sonnet`, foreground). The prompt started with `MISSION-ROLE: evaluator`. It ran in its own slot `judge-1` at `a3540a54`, with directive `world-iter545/judge-scratch/directive-r1.md`: 227 s, 8 tool uses, 66,620 tokens.
- **Token use:** controller `claude-opus-5-5`: tok not reported. Executor `codex:gpt-6.2-sol`: 109,416. Evaluator Agent `sonnet`: 66,620.
- **Metered:** $0 of the $5 budget.
- **Operator's standing request met.** The executor resolved to a codex pin and ran through the codex recipe, as the routing table says. The evaluator resolved to `agent-tool sonnet` and was spawned with the Agent tool; OpenAI generated and Anthropic `claude-sonnet-5-5` judged, in a fresh context and its own worktree. No role failed to spawn; no designer or planner was due.

**What landed (PR #1053; commits `a3540a54` code, `b9196ecc` plan E8):**
- **S2b6 code (executor), 250 of 250 (+250/−0, two new files):**
  - `host/store/onboarding_actions.go` +88: `OnboardingActionRow` (every column; `sql.Null*` for nullable ones; `dest_dev`/`dest_ino` kept as canonical decimal TEXT), `scanOnboardingAction`, the access guard `onboardingAccess` (`requireDeadline`, then `c.version < onboardingVersion` → `OlderCredentialsStoreError` Need 14), `ReadOnboardingAction` (missing row → `ErrOperatorMissing`; `onboardingExpired` projects `expired` with `TerminalAt = ExpiresAt` on the returned row only), and `sweepOnboardingActions(ctx, tx, now)`: the shared constant `onboardingDueIDs` selects due draft/requested/confirmed IDs, the cursor is closed (`errors.Join(rows.Err(), rows.Close())`) before any write, then one `UPDATE … WHERE id = ? AND state IN ('draft','requested','confirmed') AND expires_at <= ?` per ID, `operatorChangedOne` requiring exactly one row, stamping `terminal_at = expires_at`.
  - `host/store/onboarding_actions_test.go` +162: `TestOnboardingQueue/read` (R1, R2) and `TestOnboardingQueue/expiry` with children `1599`/`1600`/`1601` (R3 all ten states against Q2 and the parsed transition law L, repeat sweep 0, row retention by exact `DeepEqual`; R4; E4(c) `EXPLAIN QUERY PLAN` naming `onboarding_pending`).
  - E6 planned 225 (84 production, 141 test). Production landed at 88 and tests at 162 (+15%). Every witness is in place, so the 225 stop rule (which binds only while witnesses remain) did not apply. **S2b closes at 1,395 of 1,400.**

**Executor gates (in the sandbox; claims):** the S2b6 fence rc 0; whole store, approval and lawratchet rc 0; race rc 0; 14 of 14 prescribed mutants killed (R1 ×3, R2, R3 ×4 including both UPDATE-side edits, R4, pend-idx, both root-census probes, and its own `own-project-null` and `own-scan-dest`), plus the caller-scan and rename/build probes.

**Controller legs (outside the sandbox, at `a3540a54`; `./...` at `b9196ecc`).**
- **Runner.** `world-iter545/run-scratch/outside-s2.sh`, re-pinned to `3e44fc5c`. It gains `named-s2b6` (the S2b5 set plus `TestOnboardingQueue` and the `/read` `/expiry` families), `race` (`-race -run '^TestOnboarding' ./host/store` with named-test checks and a DATA RACE grep), `build`, and `build-pair` (E1(d): declarations renamed to private probe names still build `./host/daemon ./cmd/ailang-worldd`; an injected `var _ = (*store.Credentials).ReadOnboardingAction` fails naming it).
- **Every commit-fence leg rc 0:**
  - `named-s2b6`: store 247 PASS; families rc 0; sketch 186.
  - `named-s2a8`, `v4-parity`, `v4-parity-store`, `context-roots`, `race` (224 PASS, no data race), `build`, `build-pair`.
  - Static: fmt, vet, vet-linux, compile, pure-approval, no-mint-judge, no-exec-site, no-onboarding-caller (1 declaration, 0 uses).
  - semantic-share, lawratchet.
  - Whole packages: approval, store, authority, daemon (419 s), cmdworldd (419 s), verifygate (265 s).
  - ripple (5 legs), older-reader, broker-guard (41 PASS), boundary, verify_ail (42 s).
  - Full `./...` (`all`) at `b9196ecc`: rc 0 in 689 s — no local red this time, row 289 included.
- **Base negative controls (base slot at `3e44fc5c`):** `named-s2b6-store` rc 3 with only `TestOnboardingQueue` (and its two families) absent; every other baseline leg rc 0.

**Judge r1 (Agent `sonnet`): PASS 89, 0 blocking** (fidelity 22, gates 20, mutation 21, size 12, safety 14).
- It re-ran all ten executor-claimed kills itself (544's retro asked for this), each failing on its named line; pend-idx also reddens `TestOnboardingMigration14` M4.
- Ten mutants of its own: killed `o_count`, `o_claimed`, `o_bulk`, `o_stamp`, `o_projstate`; equivalent `o_errguard` (a missing row scans state `""`, which never expires) and `o_nochg` (the UPDATE guard repeats the SELECT inside one transaction); `o_rowserr` unreachable without a faulting connection; `o_nowrite` uninformative; one gap, `o_swapcols` (scanner `Input`/`InputDigest` swapped).
- Size: 250 measured; it judged the overshoot justified by the stop rule's wording and called S2b′'s ≈800 of 1,000 credible but thin.

**Controller reproduction:** in a disposable copy of `a3540a54`, `o_swapcols` survives `-run '^TestOnboarding' ./host/store` (control rc 0, mutant rc 0, restore byte-identical).

**Amendment E8** (in the plan; binds S2b′ · S2b7a):
- (a) A1 reads each stored draft back through `ReadOnboardingAction` and pins `Input` (exact request bytes) and `InputDigest` (the 32-byte store digest); kills `o_swapcols`. About +4 test lines: S2b7a ≈220, S2b′ ≈800 of 1,000.
- (b) S2b6 ran 11% over E6, so the S2b7a fire re-measures before routing and moves whole witnesses at a green boundary rather than trimming one.
- (c) No witness is owed for the equivalents or the unreachable `rows.Err()` branch.
- (d) The controller's three runner fixes below.

**Gate 3b:**
- PR #1053 head `b9196ecc`: attempt 1 3/4 (run 49975319654; `go host build + test gate` job 154043203010 red on `host/broker` `TestSeedRestartIgnoresASurvivingOldCopy/survivor`, `exec_seed_test.go:656` "the old staging dir survived the restart: <nil>" — row 259's flake; 0 `host/broker` lines in the diff; local `./...` passed `host/broker`). `rerun --failed` → attempt 2 4/4 green (host job 154050718842). Before merge: MERGEABLE CLEAN, origin/dev unmoved at `3e44fc5c`; merged with `--match-head-commit`..
- Merge `d13bd825834bf2f759dd12df0fa32066f8b0231d` on dev (parents `3e44fc5c`, `b9196ecc`).
- Dev CI on the merge: 4/4 green at attempt 1 (run 49979791498: host build + test, real AILANG binary, ailang-code verify, race). The `mission-base.sh record gate3b` stamp read `d13bd825`.

**Flakes recorded:**
- Row 259: PR #1053 attempt 1, host leg (above).

**Ruled out:**
- That the PR's `host/broker` red came from this diff: 0 `host/broker` lines; the same test, line and message as row 259's earlier instances; local `./...` green on the same head.
- That the executor's R3 UPDATE-side kills are vacuous because the SELECT pre-filters: both are killed through the one-changed-row check (`ErrOperatorConflict`), which is the intended witness; the judge reproduced both.
- That `older-reader` rc 3 was a regression: the runner used the sprint base as the "older" reader, and `3e44fc5c` is itself v14 since S2b3. With a genuine v13 reader (`ffb2a018`, S2b3's base) the leg is rc 0 — refusal with the exact message, file sha and line count unchanged, M5-style mutant killed.
- That `no-onboarding-caller` rc 1 and `build` rc 4 were product findings: both were instrument faults (a doc comment counted as a use; a silent successful build read as no output). Fixed in the runner with a control each; base and candidate rc 0 afterwards.

**Retro:**
- **Re-measuring a judge's agreement still pays.** The judge re-ran every executor kill as asked (544's fix worked) and found the one gap neither the executor nor the controller targeted; the controller reproduced it before binding E8.
- **Three runner instruments were wrong in this fire, all loudly:** a doc comment counted as a caller, a silent success read as missing output, and an "older reader" that the sprint had already upgraded. The plan had pre-registered the third ("use a v13 reader even after the sprint base changes"), but the runner still pinned `BASE_SHA`. Fixed in the runner (`OLDER_SHA`); carry `world-iter545/run-scratch/outside-s2.sh` forward.
- **zsh again:** `git show $O:host/…` lost its path to zsh's `:h` modifier. Harmless here (a read-only check, re-run under bash), but it is the controller-shell-is-zsh class; run any `$VAR:path` form under `bash -c`.
- **The cap is now the binding constraint.** S2b closed 5 lines under its 1,400 cap; S2b6 alone used the full 250. S2b′ has ≈200 lines of slack across four checkpoints.

**Next:** row 269 S2b′ · S2b7a — `RequestOnboardingDraft` with A1–A3 (plus E8's read-back witness), the first production INSERT site. Re-measure first; ≈220 of 250, S2b′ 0 → ≈220 of 1,000.
- Then S2b7b (A4–A6 with E7's C5/C6) → S2b8a (F1–F5) → S2b8b (F6, E3(a)).
- Copy `world-iter545/run-scratch/{outside-s2.sh,bounded.py,sketch_count.py,probe/}` forward, re-pin `BASE_SHA` (keep `OLDER_SHA` at the v13 `ffb2a018`), add `named-s2b7a`, and extend `build-pair` to `RequestOnboardingDraft`.
- Keep-marker: `world-iter545` (runner).

## 546 — 2026-12-17 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2b′ · S2b7a LANDED (PR #1056): `RequestOnboardingDraft`, the first production INSERT site, with A1–A3 and E8's read-back, 250 of 250; judge Agent `sonnet` r1 PASS 91, 0 blocking; amendment E9 [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a sub-sprint S2b′ has its first checkpoint (250 of 1,000). A credentials writer can now queue an inert onboarding draft for either kind, and a lost-response retry gets the original row back, even at capacity or after expiry. Nothing in production calls the onboarding API yet; that starts at S2d.

**Pick.** Row 269 S2b′ · S2b7a. It was 545's **Next**, P1 in Mark's holiday reorder (#1040), and first in the 2026-12-15 directive order.

- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 0 OPEN (`mission_decisions.sh --check`: 134 rows valid; `grep -c '| OPEN |'` 0 beside 134 RESOLVED).
- **Gate 0:**
  - Stamped first. `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 holds 1 allowlisted directive, already processed (id `IC_kwDOThhN288AAAABzJjpCg`). 0 are new.
  - Step 6a: rc 0, 0 crash notices in window, 0 transcript notices since the watermark. The #845 watermark file is still absent, so the read is single-watermark (DEGRADED, as at 543–545).
  - Inbox: no unread message addressed to `mission-world` needing action (the newest unread controlplane items are this mission's own 545 report and fleet 202).
  - Skill: the resolved symlink equals origin on SKILL.md and all 13 resource files.
  - Not a rotation week.
- **Gate 1:**
  - Local dev was 5 behind origin (545's merges); fast-forwarded. origin/dev = local dev = `f07c7c78` (545's record merge, #1054).
  - Dev CI on `f07c7c78` is green: 4/4 check-runs.
  - Open PRs from the account: #1028 and #1027, attended website branches. Neither touches `host/store`.
- **Orphan traces:** none. No `world-iter546` state existed before this fire; the `exec-1` slot held 545's merged branch.
- **Re-measure before routing (E6/E8(b)):** S2b5 and S2b6 merges measure 213 (53/160) and 250 (88/162). S2b6 ran 1.11× its E6 figure. S2b7a planned ≈220 (104 + 116) would project to ≈245, inside the 250 cap with the 225 stop rule as the guard, so it was routed as planned.

**Routing evidence:**
- **Bases.**
  - Gate 1 base `f07c7c78f14a59dc6df38abbb12c57b19940c2cc`@2026-12-17T07:45:26Z, unchanged at the exec, base and judge slot acquires.
  - Gate 3b targets: PR head `9f0688bd019e91bed135de35c2685d83e1c1dd4a`, then merge `faf331b6790b921e40f7edd6110f21e2f4a95a38`.
- **Resolver (driver env):** executor `recipe codex:gpt-6.2-sol declared:provider-pin`, evaluator `agent-tool sonnet declared:alias-pin`. `MISSION_OVER_RATION` is empty. No designer or planner was due: design r2, the S2b plan and E6 have landed.
- **Executor:** codex `gpt-6.2-sol` through `mission_scoped_run.sh codex-role`, `--sandbox workspace-write`, from the exec slot. Probe rc 0 (`ok`). One run, rc 0 in 606 s, `STATUS: DONE`, 126,179 tokens. Directive: `world-iter546/exec-scratch/directive-run1.md`.
- **Evaluator:** the Agent tool (`subagent_type general-purpose`, `model sonnet`, foreground). The prompt started with `MISSION-ROLE: evaluator`. It ran in its own slot `judge-1` at `34fc295e`, with directive `world-iter546/judge-scratch/directive-r1.md`: 937 s, 12 tool uses, 73,808 tokens.
- **Token use:** controller `claude-opus-5-5`: tok not reported. Executor `codex:gpt-6.2-sol`: 126,179. Evaluator Agent `sonnet`: 73,808.
- **Metered:** $0 of the $5 budget.
- **Operator's standing request met.** The executor resolved to a codex pin and ran through the codex recipe, as the routing table says. The evaluator resolved to `agent-tool sonnet` and was spawned with the Agent tool; OpenAI generated and Anthropic `claude-sonnet-5-5` judged, in a fresh context and its own worktree. No role failed to spawn; no designer or planner was due.

**What landed (PR #1056; commits `34fc295e` code, `9f0688bd` plan E9):**
- **S2b7a code (executor), 250 of 250 (+250/−0, two modified files):**
  - `host/store/onboarding_actions.go` +93: store-local grammars `onboardingActionID` (`^oa-[0-9a-f]{32}$`) and `onboardingBasename` (`^[a-z0-9][a-z0-9.-]{0,254}$`, kind-independent per E6); `OnboardingRequest{ID, OperationID, Kind, Store, DestinationID, Target, Input}`; `RequestOnboardingDraft(ctx, r, now)`: `onboardingAccess` first; one ten-term invalidity disjunction → `ErrOperatorInput` before `BeginTx`; the digest framed as len32BE(kind)‖kind‖len32BE(basename)‖basename‖len32BE(input)‖input; then one transaction: `sweepOnboardingActions` (its first production caller), the retry lookup `WHERE operation_id = ?` (`seen`, `same`), and only on a miss `onboardingQueueFacts(…, r.ID, "")` plus one active-target EXISTS; `onboardingQueueDecision(seen, same, idBusy || targetBusy, pending)`: `link` returns the stored row, `conflict`/`capacity` their typed errors, `admit` inserts `draft`, generation 1, `expires_at = now + 600`, decimal dev/ino, every review/proof/owner/terminal column NULL, `default:` fails closed.
  - `host/store/onboarding_actions_test.go` +157: `TestOnboardingQueue/admit` (no-deadline and v13 write refusals; A1 per kind read back through `ReadOnboardingAction` with `Input` byte-exact and `InputDigest` equal to the test's own framing; seven typed A1 refusals; five A2 refusals and the 131072-byte success) and `/retry` (lost response, at the shared cap of 16 with a fresh operation refused for capacity, at expiry, and a changed byte, kind or basename each conflicting). `/read` and `/expiry` byte-for-byte unchanged.
  - E6 + E8(a) planned ≈220 (104 production, ≈116 test). Production landed at 93 (0.89×) and tests at 157 (1.35×). Every witness is in place, so the 225 stop rule (which binds only while witnesses remain) did not apply.

**Executor gates (in the sandbox; claims):** the S2b7a fence rc 0; whole store, approval and lawratchet rc 0; race rc 0; 22 of 22 mutants killed (R1w ×2, A1 ×5, `o_swapcols`, A2 ×6, A3 ×4, both root-census probes, and its own `own-generation` and `own-link`), plus the caller scan, its injected probe and the rename/build pair.

**Controller legs (outside the sandbox, at `34fc295e`; `./...` at `9f0688bd`).**
- **Runner.** `world-iter546/run-scratch/outside-s2.sh`, re-pinned to `f07c7c78` (`OLDER_SHA` kept at the v13 `ffb2a018`). It gains `named-s2b7a` (the named-s2b6 set plus the `/admit` and `/retry` families). `build-pair` now renames and injects both `ReadOnboardingAction` and `RequestOnboardingDraft`, and `no-onboarding-caller` requires each declared at most once.
- **Every commit-fence leg rc 0:**
  - `named-s2b7a`: store 272 PASS; families rc 0; sketch 186.
  - `named-s2a8`, `v4-parity`, `v4-parity-store`, `context-roots`, `race` (249 PASS, no data race), `build`, `build-pair`.
  - Static: fmt, vet, vet-linux, compile, pure-approval, no-mint-judge, no-exec-site, no-onboarding-caller (1 declaration each, 0 uses).
  - semantic-share, lawratchet.
  - Whole packages: approval, store, authority, daemon (429 s), cmdworldd (562 s), verifygate (276 s, load 11).
  - ripple (5 legs), older-reader, broker-guard (41 PASS), boundary, verify_ail (49 s).
- **Full `./...` (`all`) at `9f0688bd`: rc 1 in 908 s at load 26, two reds outside `host/store`:**
  - `host/surfacepage` `TestDecidePageScript` ("node harness decide", `'loading' !== 'ready'`): green alone on candidate and on base. It is a known load flake (iterations 528 and 543 recorded it).
  - `host/verifygate` `TestMissionConfigDefaultFlowIntegration` (`mission_config_gate_test.go:286` "default-flow fixture timed out"): red alone on BOTH candidate and base at load 34, with the identical line. Row 289's load flake. The whole `verifygate` leg passed on the candidate at load 11.
- **Base negative controls (base slot at `f07c7c78`):** `named-s2b7a` families rc 3 with only `TestOnboardingQueue/admit` and `/retry` absent (store 247 PASS); `build-pair` rc 3 with `RequestOnboardingDraft declaring files=0`; `no-onboarding-caller` rc 0 (0 declarations).

**Judge r1 (Agent `sonnet`): PASS 91, 0 blocking** (fidelity 23, gates 20, mutation 22, size 11, safety 15).
- It re-ran every plan-named R1w/A1/A2/A3 edit and E8(a)'s scanner swap, each killed on its named child. Several A1/A2 kills come from a raw CHECK or NOT NULL error leaking where `ErrOperatorInput` is required. That still witnesses the typed refusal, since the guards sit ahead of `BeginTx` and the raw count is checked.
- Its own mutants: eight killed (`o_devino`, `o_exp601`, `o_gen2`, `o_sweepnow`, `o_nocommit`, `o_hashlen`, `o_fmtdev`, `o_linkblank`). `o_capfirst` is equivalent, `o_default` unreachable (E7(b)), and `o_idbusy`/`o_terminal` are deferred to A4. It reported gaps `o_ovfeq` and the per-column active-key mutants `o_tgtstore`, `o_tgtdev`, `o_tgtino`, `o_tgtbase`.
- Size: 250 measured. It projected S2b7b ≈246 and S2b8a ≈258 at the observed overrun, and suggested moving F5 to S2b8b.

**Controller reproduction** (disposable copy of `34fc295e`, `-run '^TestOnboardingQueue$' ./host/store`, control rc 0 before and after, restore byte-identical):
- `o_ovfeq`, `o_tgtdev`, `o_tgtbase`, `o_terminal` and `o_idbusy` survive with rc 0.
- `o_tgtino` (as `AND (1 OR dest_ino = ?) AND`) is KILLED on `/retry/capacity` (`onboarding_actions_test.go:300`). A3's fresh capacity request differs from the live draft only in its inode.

**Amendment E9** (in the plan; binds S2b′ · S2b7b):
- (a) A2 admits at `now = math.MaxInt64-600`; kills `o_ovfeq`.
- (b) A4 adds two admitting rows, a distinct operation whose target differs only in `dest_dev`, then only in `basename`; kills `o_tgtdev` and `o_tgtbase`. `o_tgtstore` is equivalent while the input guard pins `store` to the lock path. A4's existing edits own `o_idbusy` and `o_terminal`.
- (c) S2b7b projects ≈250–255 against the 250 cap (E6 192 + E7 22 + E9 ≈10, at the measured 1.11–1.14×). Its fire re-measures and splits whole rows: S2b7b = A4 + E9(b) + A6; new S2b7c = A5 + E7's C5/C6 + E9(a). S2b8a likewise moves F5 to S2b8b if still above 225. S2b′ ≈920 of 1,000.
- (d) No witness is owed for `o_capfirst`, `o_default` or `o_tgtstore`.

**Gate 3b:**
- PR #1056 head `9f0688bd`: 4/4 green at attempt 1 (run 50012418110).
- Merge `faf331b6790b921e40f7edd6110f21e2f4a95a38` on dev.
- Dev CI on the merge: run 50016215860. Attempts 1 and 2 were red on one job, `go host build + test gate` (jobs 154177887066 and 154187875513), each on row 259's `TestSeedRestartIgnoresASurvivingOldCopy/survivor` at `exec_seed_test.go:656`. The merge tree `de0c03d0` is byte-identical to the PR head's, and the diff has 0 `host/broker` lines. A second `rerun --failed` gave attempt 3 4/4 green (host job 154196739522). Only that observed green makes this LANDED. The attended successor `9605cb0e` was also 4/4 green at attempt 1 (run 50016755251).

**Flakes recorded:**
- Row 259 (`TestSeedRestartIgnoresASurvivingOldCopy/survivor`), three times on dev: merge `faf331b6` attempts 1 and 2 (host leg), then attended merge `7d641ee8` attempt 1 (race leg). Neither diff touches `host/broker`. This is the first time a re-run of this flake did not go green. The row now has six recorded reds since iteration 540; recorded for Mark's ranking, no reorder.
- `host/surfacepage` `TestDecidePageScript`: local `./...` at load 26 (green alone on both trees).
- Row 289 (`TestMissionConfigDefaultFlowIntegration`): local `./...` at load 26 and alone at load 34 on both candidate and base.

**Ruled out:**
- That either local `./...` red came from this diff: both are outside `host/store`. `TestDecidePageScript` passes alone on candidate and base. Row 289's test fails identically on base.
- The judge's `o_tgtino` gap: killed in the controller's form on `/retry/capacity`, so no E9 row is owed for the inode column.
- That `o_idbusy` was killed: the controller's first run read rc 1 with 0 FAIL lines. That was the controller's instrument, not a kill: an escaped `\&\&` broke compilation. Re-run with the literal text, it survives, as the judge said.

**Retro:**
- **One failed re-run is not a red verdict.** Row 259 failed attempts 1 and 2 on the same merge. Two checks kept it a flake rather than a revert: the tree was byte-identical to a 4/4-green PR head, and the diff touched no `host/broker` line. Attempt 3 went 4/4. The poll followed `actions/runs/<id>` pinned to the attempt number, not `check-runs`, which a re-run empties.
- **A judge's survivor list is a claim in both directions.** It under-stated nothing this time but over-stated one survivor (`o_tgtino`), which a single re-run caught. Writing the amendment before reproducing every cited mutant would have bound a needless row to S2b7b.
- **Watch your own mutation instrument.** rc 1 with zero FAIL lines is a compile error, never a kill; the controller nearly banked one. Rule 3d's negative control applies to the mutation harness too.
- **The 250 cap is now binding every checkpoint.** S2b6 and S2b7a both landed at 250 with every witness present, and tests run 1.15–1.35× the plan. E9(c) pre-commits the S2b7b/S2b8a splits rather than discovering them mid-run.

**Next:** row 269 S2b′ · S2b7b, re-measured and split per E9(c): S2b7b = A4 (+ E9(b)) + A6, ≈130 of 250.
- Then S2b7c (A5 + E7's C5/C6 + E9(a)) → S2b8a (F1–F5; F5 to S2b8b if over 225) → S2b8b (F6, E3(a)).
- Copy `world-iter546/run-scratch/{outside-s2.sh,bounded.py,sketch_count.py,probe/}` forward, re-pin `BASE_SHA` (keep `OLDER_SHA` at the v13 `ffb2a018`), add `named-s2b7b`.
- Keep-marker: `world-iter546` (runner).

## 547 — 2026-12-17 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2b′ · S2b7b LANDED (PR #1059): target contention and identical taps (A4, E9(b), A6) with the store-local draft fixture, test-only, 238 of 250; judge Agent `sonnet` r1 PASS 92, 0 blocking; amendment E10 [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a sub-sprint S2b′ moved from 250 to 488 of 1,000. The draft writer's contention behaviour is now pinned:
- Two operations on one target get one draft and a typed conflict.
- An expired draft frees its target, and its original operation still links.
- Action IDs are disjoint across both tables, even against a terminal V4 row.
- Two identical taps give one durable row.

Nothing in production calls the onboarding API yet; that starts at S2d.

**Pick.** Row 269 S2b′ · S2b7b. It was 546's **Next**, P1 in Mark's holiday reorder (#1040), and first in the 2026-12-15 directive order.

- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 0 OPEN (`mission_decisions.sh --check`: 134 rows valid; `grep -c '| OPEN |'` 0).
- **Gate 0:**
  - Stamped first. `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 holds 1 allowlisted directive, already processed (id `IC_kwDOThhN288AAAABzJjpCg`). 0 are new, re-read before this record.
  - Step 6a: rc 0, 0 crash notices in window, 0 transcript notices since the watermark. The #845 watermark file is still absent, so the read is single-watermark (DEGRADED, as at 543–546).
  - Inbox: `ailang messages list --unread --inbox mission-world` printed "No messages found" at Gate 0 and again before this record.
  - Skill: the resolved symlink equals origin on SKILL.md and all 13 resource files (per-file `cmp`).
  - Not a rotation week.
- **Gate 1:**
  - origin/dev = local dev = `5e81e9b1` (546's record merge, #1058).
  - Dev CI on `5e81e9b1` is green: 4/4 check-runs.
  - Open PRs from the account: #1028 and #1027, attended website branches. Neither touches `host/store`.
- **Orphan traces:** none. No `world-iter547` state existed before this fire. The `exec-1` slot held 546's merged branch.
- **Re-measure before routing (E9(c)):** S2b7a measured 250 (93/157, 1.14× plan, tests 1.35×). The pre-committed split was applied unchanged:
  - S2b7b = A4 + E9(b) + A6 with the fixture, ≈127 planned and ≈172 at 1.35×, inside the 225 stop rule.
  - A5 + E7's C5/C6 + E9(a) (97 planned) move whole to S2b7c.

**Routing evidence:**
- **Bases.**
  - Gate 1 base `5e81e9b13a30a34668ac1aa63ffecb4a965d3b8d`@2026-12-17T11:45:22Z, unchanged at the exec, base and judge slot acquires.
  - Gate 3b targets: PR head `65058aaece40a476954c084d730188f42cad9777`, then merge `8a7581aebd254b1d7de2c334983e880e8375b241`.
- **Resolver (driver env):** executor `recipe codex:gpt-6.2-sol declared:provider-pin`, evaluator `agent-tool sonnet declared:alias-pin`. `MISSION_OVER_RATION` is empty. No designer or planner was due: design r2, the S2b plan, E6 and E9(c)'s pre-committed split already exist. The controller re-measured and recorded the split in E10.
- **Executor:** codex `gpt-6.2-sol` through `mission_scoped_run.sh codex-role`, `--sandbox workspace-write`, from the exec slot. Probe rc 0 (`ok`). One run, rc 0 in 530 s, `STATUS: DONE`, 107,546 tokens. Directive: `world-iter547/exec-scratch/directive-run1.md`.
- **Evaluator:** the Agent tool (`subagent_type general-purpose`, `model sonnet`, foreground). The prompt started with `MISSION-ROLE: evaluator`. It ran in its own slot `judge-1` at `afba0e12`, with directive `world-iter547/judge-scratch/directive-r1.md`: 302 s, 12 tool uses, 65,495 tokens.
- **Token use:** controller `claude-opus-5-5`: tok not reported. Executor `codex:gpt-6.2-sol`: 107,546. Evaluator Agent `sonnet`: 65,495.
- **Metered:** $0 of the $5 budget.
- **Operator's standing request met.** The executor resolved to a codex pin and ran through the codex recipe, as the routing table says. The evaluator resolved to `agent-tool sonnet` and was spawned with the Agent tool. OpenAI generated and Anthropic `claude-sonnet-5-5` judged, in a fresh context and its own worktree. No role failed to spawn. No designer or planner was due.

**What landed (PR #1059; commits `afba0e12` code, `65058aae` plan E10):**
- **S2b7b code (executor), 238 of 250 (+238/−0, test-only):**
  - `host/store/onboarding_actions_test.go` +169:
    - A shared `runPair` harness: sequential, or raced from a ready/start barrier on the shared writable handle with distinct contexts and no sleeps.
    - `TestOnboardingQueue/contention` covers A4 and E9(b):
      - `/sequential` and `/race`: two operations on one target give one winner and a typed `ErrOperatorConflict`, raw count 1.
      - `/expiry`: at 1600 a new operation on the same target is admitted, and the original operation, retried with a fresh candidate ID, still links to its row (created 1000, state `expired`).
      - `/ids`: an onboarding ID, a `cancelled` V4 ID with `terminal_at` set, and a live V4 ID each conflict, with raw counts unchanged.
      - `/device` and `/basename`: a target differing in exactly one key column is admitted.
    - `TestOnboardingQueue/taps` covers A6. For each kind, sequential and raced, two identical taps return one durable ID. The stored row matches the decoded envelope (ID, kind, store, dev, ino, basename), carries the framed digest, and has all five review columns NULL. There is no freeze call.
    - The existing `/read`, `/expiry`, `/admit` and `/retry` children are untouched.
  - `host/store/onboarding_freeze_test.go` +69 (new): `onboardingDraftFixture(t, c, kind, n)`.
    - It returns the request, the LF-terminated file bytes, a canonical envelope that round-trips through `approval.DecodeOnboardingAction` (`reflect.DeepEqual`), a challenge and the test-framed input digest.
    - The preset kind needed `SeTools: true` to validate; the executor found this and fixed it in-run.
  - Plan ≈127 (48 + ≈7 + 72). The fixture came in at plan (69). The actions test ran 3.1× because A4 and A6 each run a sequential and a raced form, and each case is its own child. Every witness is in place, so the 225 stop rule (which binds only while witnesses remain) did not apply.
- **Plan E10 (controller):** S2b7b result and E10 in the sprint plan. In the machine plan, milestone S2b7b is narrowed to what landed and a new milestone S2b7c carries `onboarding_capacity_test.go` 94 + `onboarding_actions_test.go` 3.

**Executor gates (in the sandbox; claims):**
- The S2b7b `executor_fence` passed in full (every `onboarding_gate` `true`), as did the whole store, approval and lawratchet packages, `-race`, and `-count=20` of both new children.
- 9 of 9 mutants were killed: A4 ×3 (`o_idbusy`, the ID half, `o_terminal`), E9(b) ×2 (`o_tgtdev`, `o_tgtbase`), A6 `case "never":`, a fixture-target self-check, and its own `own-expiry-target` and `own-expired-retry`.

**Controller legs (outside the sandbox, at `afba0e12`; `./...` at `65058aae`, which differs only in the plan docs).**
- **Runner.** `world-iter547/run-scratch/outside-s2.sh`, re-pinned to `5e81e9b1` (`OLDER_SHA` kept at the v13 `ffb2a018`). It gains `named-s2b7b` (the named-s2b7a set plus `/contention` and `/taps`), and `TOUCHED` gains `onboarding_freeze_test.go`. The executor's `.snap/` was moved out of the tree before the legs, so they ran on a clean tracked tree.
- **Every commit-fence leg rc 0:**
  - `named-s2b7b`: store 284 PASS, every queue and capacity family present, sketch 186.
  - `named-s2a8`, `v4-parity`, `v4-parity-store`, `context-roots`, `race` (261 PASS), `build`, `build-pair`.
  - Static: fmt, vet, vet-linux, compile, pure-approval, no-mint-judge, no-exec-site, no-onboarding-caller.
  - semantic-share, lawratchet.
  - Whole packages: approval, store, authority, daemon (407 s), cmdworldd (363 s), verifygate (196 s).
  - ripple (5 legs), older-reader (`pass=5 fail=1 rc=0`, the expected v13 refusal, same shape as 546), broker-guard (41 PASS), boundary, verify_ail (31 s).
- **Full `./...` (`all`) at `65058aae`: rc 0 in 490 s,** 52 packages `ok`, 0 `FAIL` (load 2.5–7). The `TestDecidePageScript` and row 289 load flakes that reddened 546's run did not appear at this lower load.
- **Base negative control (base slot at `5e81e9b1`):** `named-s2b7b` families rc 3 with only `TestOnboardingQueue/contention` and `/taps` absent (store 272 PASS).

**Judge r1 (Agent `sonnet`): PASS 92, 0 blocking** (fidelity 24, gates 20, mutation 24, size 12, safety 12).
- It re-ran every plan-named A4, A6 and E9(b) edit from the plan text, each killed on its named child (`:381`, `:421`, `:439`, `:455`).
- Its own mutants: eight killed (dest_ino irrelevant, sweep clock, target predicate without `terminal_at IS NULL`, both ID subqueries `AND 0`, digest without `r.Target`, retry with a changed `ExpiresAt`, conflict→capacity, the race branch's winner swap inverted). One survivor, `if !seen {` → `if true {`, is equivalent: Q1 decides `link`/`conflict` on `seen` before the facts matter.
- `-count=30` and `-race -count=30` of both new children were green.
- Its two NON-BLOCKING notes are the size overrun (238 against ≈127) and the budget outlook: at the observed overrun S2b′'s remainder projects about 1,050 against the 1,000 cap. E10 adopts the latter.

**Controller reproduction** (disposable copy of `afba0e12`, `-run '^TestOnboardingQueue$' ./host/store`): `o_terminal` (`… WHERE id = ? AND terminal_at IS NULL`) has control rc 0 and mutant rc 1, with 3 FAIL lines at `onboarding_actions_test.go:421` ("terminal V4 ID … want ErrOperatorConflict, got <nil>") and `:423` (raw rows 2). The restore is byte-identical and the rerun rc 0. The equivalence of the judge's one survivor was checked by reading `onboardingQueueDecision`: `seen && same` → link, then `seen` → conflict, both before `occupied`/`pending`.

**Amendment E10** (in the plan; binds S2b7c, S2b8a and S2b8b):
- (a) The 1,000 sub-sprint cap now binds the tail. The remainder is 463 at plan (S2b7c 97 + S2b8a 224 + S2b8b 142). At even the lowest recent overrun, 1.11×, that is ≈514, giving ≈1,002.
  - (i) S2b7c reuses `runPair` and the C fixture.
  - (ii) S2b8a's fire applies E9(c)'s F5 move.
  - (iii) The S2b8b fire re-measures S2b′ and, if S2b8b would pass 1,000, opens sub-sprint S2b″ for it at the green S2b8a boundary, as E6 split S2b into S2b′. No witness is dropped and no cap is raised.
- (b) No witness is owed for the retry-before-facts order (equivalent).
- (c) In the machine plan, S2b7b is narrowed and S2b7c added.

**Gate 3b:**
- PR #1059 head `65058aae`: 4/4 green at attempt 1 (run 50048688968). Merged at `MERGEABLE CLEAN` with `--match-head-commit`.
- Merge `8a7581aebd254b1d7de2c334983e880e8375b241` on dev.
- Dev CI on the merge: run 50053064603, 4/4 green at attempt 1 (jobs 154304215502 host, 154304215445 verify, 154304215164 race, 154304214741 real binary). Only that observed green makes this LANDED.

**Flakes recorded:** none this fire. Row 259 did not recur on the PR or the merge; its count stays at six dev reds since iteration 540.

**Ruled out:**
- That the 238-line size breached the stop rule. It binds only while witnesses remain, and every A4, E9(b) and A6 witness is present (judge and controller both measured 169/69).
- That the judge's `if !seen` → `if true` survivor is a gap: it is equivalent by Q1's order.
- That the plan-doc commit invalidated the legs run at `afba0e12`. `65058aae` changes only `design_docs/planned/`, and the full `./...` ran at `65058aae` itself.

**Retro:**
- **The split held because it was pre-committed.** E9(c) made the split decision one fire early, so this fire's re-measure took one arithmetic check and no planner. When a checkpoint projects at the cap, record the split at the PREVIOUS result rather than discovering it mid-run.
- **Duplicated sequential + raced forms are where the test overrun lives.** The fixture landed at plan, while the race-bearing test file ran 3.1×. The sequential form earns its lines, because it is what makes the typed-conflict and link mutants deterministic. Budget the next race rows at ≈2× for that pair, not the pooled 1.8× factor.
- **A sub-sprint cap needs the same early warning as a checkpoint cap.** E10 moves the S2b″ decision onto the S2b8b fire as a predicate rather than leaving it to be found at 990 of 1,000.

**Next:** row 269 S2b′ · S2b7c = A5 + E7's C5/C6 + E9(a) (≈97 planned; reuse `runPair` and the C fixture), re-measuring first.
- Then S2b8a (F1–F5; F5 to S2b8b if over 225) → S2b8b (F6, E3(a); open S2b″ per E10(a)(iii) if it would pass 1,000).
- Copy `world-iter547/run-scratch/{outside-s2.sh,bounded.py,sketch_count.py,probe/}` forward, re-pin `BASE_SHA` (keep `OLDER_SHA` at the v13 `ffb2a018`), and add `named-s2b7c` (the named-s2b7b set plus `TestOnboardingCapacity/onboarding`, `/operator/C5`, `/operator/C6`).
- Keep-marker: `world-iter547` (runner).

## 548 — 2026-12-17 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2b′ · S2b7c LANDED (PR #1063): the shared pending budget from the onboarding writer (A5), V4-side C5/C6 and the overflow boundary (E9(a)), test-only, 221 of 250; judge Agent `sonnet` r1 PASS 90, 0 blocking; amendment E11 [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a sub-sprint S2b′ moved from 488 to 709 of 1,000. The shared 16-slot pending budget is now pinned from both writers:
- 15 V4 plus one onboarding draft refuse onboarding #17.
- At 14 + 1 the two writers race for slot 16: exactly one wins, the other gets a typed capacity refusal, and 16 are pending.
- A V4 row due at exactly its expiry frees its slot for onboarding, and the onboarding writer leaves it unswept.
- Claimed rows in either table release their slot.
- A V4 candidate reusing a live or terminal V4 action ID gets a typed conflict.
- The largest admissible clock (`MaxInt64-600`) is admitted.

Nothing in production calls the onboarding API yet; that starts at S2d.

**Pick.** Row 269 S2b′ · S2b7c. It was 547's **Next**, P1 in Mark's holiday reorder (#1040), and first in the 2026-12-15 directive order.

- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 0 OPEN (`mission_decisions.sh --check`: 134 rows valid; `grep -c '| OPEN |'` 0).
- **Gate 0:**
  - Stamped first. `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 holds 1 allowlisted directive, already processed (id `IC_kwDOThhN288AAAABzJjpCg`). 0 are new.
  - Step 6a: rc 0, 0 crash notices in window, 0 transcript notices since the watermark. The #845 watermark file is still absent, so the read is single-watermark (DEGRADED, as at 543–547).
  - Inbox: `ailang messages list --unread --inbox mission-world` printed "No messages found".
  - Skill: the resolved symlink equals origin on SKILL.md and all 13 resource files (per-file `cmp`).
  - Not a rotation week.
- **Gate 1:**
  - origin/dev = local dev = `ffc5554a` (the world-ui-polish episode #1061, after 547's record merge #1060). Its diff from S2b7b's merge `8a7581ae` is docs and one CSS file, so S2b7b's fence baseline still holds.
  - Dev CI on `ffc5554a` was in progress at Gate 1 and green before routing (run 50070540153).
  - Open PRs from the account: #1062 (`fix/scheduler-awaiting-ci-direct-merge`, not a mission branch; not touched), #1028 and #1027 (attended website branches). None touches `host/store`.
- **Orphan traces:** none. No `world-iter548` state existed before this fire. The `exec-1` slot held 547's merged branch. The `plan-1` slot holds a stale uncommitted E6 planner diff from iteration 544 (landed since); the next `plan` acquire salvages and resets it.
- **Re-measure before routing (E10):** S2b7c was routed whole (A5 72 + C5/C6 22 + E9(a) 3 = 97 planned; ≈181 at S2b7b's race factor, inside the 225 stop rule). The executor fence is identical to S2b7b's apart from the `gofmt` file list, and it was green at 547.

**Routing evidence:**
- **Bases.**
  - Gate 1 base `ffc5554a64081af8d8d7c143a7e4e4191e915422`@2026-12-17T14:20:04Z, unchanged at the exec, base and judge slot acquires.
  - Gate 3b targets: PR head `80029870fa6b1753ee990fae5c121d33db0249bf`, then merge `bd0a10f2627b708a0310fd9a7d6e3a39232122b0`.
  - Gate 4 base=bd0a10f2627b708a0310fd9a7d6e3a39232122b0@2026-12-17T15:24:00Z.
- **Resolver (driver env):** executor `recipe codex:gpt-6.2-sol declared:provider-pin`, evaluator `agent-tool sonnet declared:alias-pin`. `MISSION_OVER_RATION` is empty. No designer or planner was due: design r2, the S2b plan, E6 and E10's routing of S2b7c already exist.
- **Executor:** codex `gpt-6.2-sol` through `mission_scoped_run.sh codex-role`, `--sandbox workspace-write`, from the exec slot. Probe rc 0 (`ok`). One run, rc 0 in 561 s, `STATUS: DONE`, 107,079 tokens. Directive: `world-iter548/exec-scratch/directive-run1.md`.
- **Evaluator:** the Agent tool (`subagent_type general-purpose`, `model sonnet`, foreground). The prompt started with `MISSION-ROLE: evaluator`. It ran in its own slot `judge-1` at `d62f7e2d`, with directive `world-iter548/judge-scratch/directive-r1.md`: 238 s, 15 tool uses, 70,927 tokens.
- **Token use:** controller `claude-opus-5-5`: tok not reported. Executor `codex:gpt-6.2-sol`: 107,079. Evaluator Agent `sonnet`: 70,927.
- **Metered:** $0 of the $5 budget.
- **Operator's standing request met.** The executor resolved to a codex pin and ran through the codex recipe, as the routing table says. The evaluator resolved to `agent-tool sonnet` and was spawned with the Agent tool. OpenAI generated and Anthropic `claude-sonnet-5-5` judged, in a fresh context and its own worktree. No role failed to spawn. No designer or planner was due.

**What landed (PR #1063; commits `d62f7e2d` code, `80029870` plan E11; merge `bd0a10f2`):**
- **S2b7c code (executor), 221 of 250 (+201/−20, test-only):**
  - `host/store/onboarding_capacity_test.go` +188:
    - `TestOnboardingCapacity/onboarding` (A5), eight children:
      - `/onboarding-full`: 15 V4 (one `confirmed`) + 1 onboarding draft refuse onboarding #17 at 1599, raw counts 15/1 unchanged.
      - `/v4-first`, `/onboarding-first`, `/race`: 14 V4 + 1 draft, then a V4 and an onboarding writer for slot 16 at 1599, in both fixed orders and raced from `raceTwo`'s barrier. Each run must give exactly one admission and one `ErrOperatorCapacity` (the ordered children pin which writer loses), with 16 pending by SQL.
      - `/v4-full`: 15 onboarding drafts + 1 V4 refuse a further V4.
      - `/v4-expiry`: with a V4 row created at 1000, at 1599 an onboarding request is refused; at 1600 (that row's `expires_at`) it is admitted, and the V4 row reads back `requested` with `terminal_at` NULL (unswept).
      - `/onboarding-claimed` and `/v4-claimed`: a claimed row in either table releases its slot.
    - `/operator/C5` (E7(a)): a fresh V4 candidate reusing a live (`requested`) or terminal (`cancelled`, `terminal_at` set) V4 action ID gets `ErrOperatorConflict`, with actions/steps 1/1 unchanged.
    - `/operator/C6` (E7(a)): 15 live V4 including a `confirmed` one admit #16 and refuse #17.
    - A package-level `raceTwo(mode, first, second)` barrier (sequential order or a ready/start/done barrier, no sleeps).
  - `host/store/onboarding_actions_test.go` +13/−20: `/admit/A2/max-clock` (E9(a)) admits at `math.MaxInt64-600` with `ExpiresAt = math.MaxInt64`; `runPair` keeps its signature and now calls `raceTwo` (same sequential order, same barrier).
  - Plan ≈97. The capacity test ran 2.0× because of the three writer orders and the SQL pending count; the `runPair` lift saved its own barrier (−20). Every witness is in place.
- **Plan E11 (controller):** S2b7c result and E11 in the sprint plan; in the machine plan, milestone S2b7c gains `landed` and `.controller_amendments[]` gains E11.

**Executor gates (in the sandbox; claims):**
- The S2b7c `executor_fence` passed in full (every `onboarding_gate` `true`), as did the whole store, approval and lawratchet packages, `-race`, and `-count=20` of `/onboarding`.
- 8 of 8 production mutants were killed: A5 ×3 (`pending := 0 * operatorPending` at `:251`, V4 `expires_at >= ?` at `:322`, sibling count with `'claimed'` at `:337`), `opid` at `:211`, `opstate` at `:229`, `o_ovfeq` at `onboarding_actions_test.go:251`, and its own `pending >= 17` and V4 count with `'claimed'`. Its two harness edits (race made sequential) survive, as the directive anticipated: the ordered children carry the determinism.

**Controller legs (outside the sandbox, at `d62f7e2d`; the landing union ran on a tree whose files equal `80029870`, which adds only the plan docs).**
- **Runner.** `world-iter548/run-scratch/outside-s2.sh`, re-pinned to `ffc5554a` (`OLDER_SHA` kept at the v13 `ffb2a018`). It gains `named-s2b7c` (the named-s2b7b set plus `TestOnboardingCapacity/onboarding`, `/operator/C5`, `/operator/C6`), and the family grep is now indentation-agnostic so depth-2 children (`/operator/C5`) are matched; the control `/operator/C1` (depth 2) matched 1 on base.
- **Every commit-fence leg rc 0 (28):**
  - `named-s2b7c`: store 298 PASS, every queue and capacity family present, sketch 186.
  - `named-s2a8`, `v4-parity`, `v4-parity-store`, `context-roots`, `race` (275 PASS), `build`, `build-pair`.
  - Static: fmt, vet, vet-linux, compile, pure-approval, no-mint-judge, no-exec-site, no-onboarding-caller.
  - semantic-share, lawratchet; whole approval, store.
- **Landing union, all rc 0:** broker-guard (41 PASS), boundary, verify_ail (44 s), verifygate (309 s), authority, daemon (463 s), cmdworldd (510 s), ripple (5 legs), older-reader (`pass=5 fail=1 rc=0`, the expected v13 refusal, same shape as 546/547).
- **Full `./...` (`all`): rc 0 in 844 s,** 52 packages `ok`, 0 `FAIL` (load 7–16), including `host/capsule` (95.7 s) and `scripts/marketingcheck` (137.9 s).
- **Base negative control (base slot at `ffc5554a`):** `named-s2b7c` families rc 3 with only `TestOnboardingCapacity/onboarding`, `/operator/C5` and `/operator/C6` absent (store 284 PASS).

**Judge r1 (Agent `sonnet`): PASS 90, 0 blocking** (fidelity 24, gates 20, mutation 24, size 11, safety 11).
- It re-ran all six plan-named edits from the plan text, each killed on its named child (`:251`, `:322`, `:337`, `:211`, `:229`; actions `:251`).
- Its own mutants, ten, all killed: thresholds `> 16` and `>= 15`; each of `draft`, `requested`, `confirmed` dropped from the sibling count; sibling ID subquery `AND 0`; an onboarding sweep that also expires V4 rows (`:329`); the V4 count without its clock filter; V4 `claimed` counted; the sibling clock filter `>=` (see below).
- `-count=30` of the raced children and `-race -count=30` of `/onboarding` were green.
- NON-BLOCKING notes: the sibling count's `expires_at >= ?` reached from the V4 writer is killed only by the pre-existing C2 row (`:108`), which is a live witness on exactly that predicate; and the size projection, which E11 adopts.

**Controller reproduction** (disposable copy of `d62f7e2d`, `-run '^(TestOnboardingCapacity|TestOnboardingQueue)$' ./host/store`): the A5 V4-count edit `AND expires_at > ?` → `AND expires_at >= ?` has control rc 0 and mutant rc 1, failing only `/onboarding/v4-expiry` at `onboarding_capacity_test.go:322` ("want admitted … sixteen operator actions already pending"). The restore is byte-identical and the rerun rc 0.

**Amendment E11** (in the plan; binds S2b8a and S2b8b):
- (a) S2b″ opens at the S2b8a fire rather than the S2b8b fire. At plan the remainder is S2b8a 224 + S2b8b 142 = 366, so S2b′ would reach 1,075 even at 1.00×. S2b′ closes at the first green S2b8a run (≤ 959), with the full landing union at that exit; every later checkpoint belongs to S2b″ (counter rebased, own 1,000 cap, G cumulative).
- (b) S2b8a re-plans before routing. Its test share (132) at ≥1.35× takes it past 250. The fire moves whole F-rows to a following run at a green boundary, F5 first, and lands the production freeze with enough of F1–F4 that every guard it adds is witnessed in the same run. E1(a)'s "together" becomes consecutive green runs with no other work between them.
- (c) No witness owed for the C2-only kill. Budget raced rows at ≈2.3×.

**Gate 3b:**
- PR #1063 head `80029870`. Attempt 1 (run 50080292459) was 3/4: `go host build + test gate` failed in two packages the diff never touches — `host/capsule` `TestBlockedChildOverflowKill` (`cleanup_test.go:190`, "child recorded short-write: 65536/262144") and `scripts/marketingcheck` `TestMarketingSupervisorFakeDaemonCleanup/shell-hup` (`supervisor_test.go:781`, "hangup trap must exit 129 … signal: killed"; cleanup 29.9 s against its bound). Both packages are `ok` in the local full `./...` on the same tree. `rerun --failed`: attempt 2 4/4 green. Merged at `MERGEABLE CLEAN` with `--match-head-commit`.
- Merge `bd0a10f2627b708a0310fd9a7d6e3a39232122b0` on dev.
- Dev CI on the merge, run 50087708463. Attempt 1 was 3/4: `go host build + test gate` failed only in `scripts/marketingcheck` `TestMarketingCaptureFakeChromeSixShots/serve-argv` (`capture_test.go:458`, "capture must succeed: rc=-1" after 5 of 6 shots at the 120 s deadline) — row 247's signature (folded into row 258). The merge tree is byte-identical to the PR head (`git diff 80029870 bd0a10f2` empty; parents `ffc5554a`, `80029870`), whose attempt-2 host job was green, and the package is `ok` in the local full `./...`. `rerun --failed`: attempt 2 4/4 green (jobs 154441937226 host, 154441942966 verify, 154442042179 race, 154441941130 real binary). Only that observed green makes this LANDED.

**Flakes recorded** (D-WORLD-109: logged here, a row only at the third instance):
- `scripts/marketingcheck` `TestMarketingSupervisorFakeDaemonCleanup/shell-hup` on PR attempt 1 — the row 254 signature (folded into row 258).
- `host/capsule` `TestBlockedChildOverflowKill` on PR attempt 1: a short write at exactly one pipe capacity (65,536 of 262,144). First record of this test going red since row 25 landed it (iter-200).
- `scripts/marketingcheck` `TestMarketingCaptureFakeChromeSixShots/serve-argv` on the dev merge's attempt 1 — row 247's signature (folded into row 258).
- Iteration 547's record PR attempt 1 (logged here as 547 promised): the row 140 srt probe `arm6 loopback with --noproxy refused` failed with `Error: Failed to create bridge sockets after 5 attempts` (job 154317470819); the diff was docs-only and attempt 2 was green. First record of this signature.

**Ruled out:**
- That this diff caused either PR attempt-1 red or the dev attempt-1 red. Neither package is touched; both are `ok` in the local full `./...` at the same tree; attempt 2 on the identical head is 4/4 green.
- That the 221-line size breached the stop rule. It binds only while witnesses remain, and every A5, C5, C6 and E9(a) witness is present (judge and controller both measured 188 and 13/20).
- That the executor's surviving race-arm edits are gaps. They change scheduling only; the ordered children pin each writer's refusal and the raced child asserts the one-winner invariant either way.
- That lifting `runPair`'s barrier changed `/contention` or `/taps`. Sequential order and barrier are identical, and both families pass in every leg.

**Retro:**
- **Raced rows cost ≈2× on tests, twice now.** S2b7b ran 1.87× and S2b7c 2.28× (capacity test 2.0×), against 1.15–1.35× for non-raced checkpoints. The ordered + raced triple is what makes each writer's refusal deterministic, so it earns its lines. E11(c) budgets raced rows at ≈2.3×.
- **A cap-projection trigger should fire at the earliest fire whose plan arithmetic already proves it.** E10 put the S2b″ decision on the S2b8b fire; the remainder was already above 1,000 at plan. The judge caught this; E11 moves it to the S2b8a fire.
- **A runner grep keyed on indentation is blind to nested children.** The `^    --- PASS:` family grep could not see a depth-2 child; the new leg uses `^ +--- PASS:` with a depth-2 positive control on base.

**Next:** row 269 S2b′ · S2b8a, re-planned before routing per E11(b) (freeze production + F1–F4 rows that witness every guard it adds; F5 first to the following run); S2b′ closes at that green run and S2b″ opens for the rest (E11(a)).
- Then the remainder of S2b8a's F-rows and S2b8b (F6, E3(a)) under S2b″.
- Copy `world-iter548/run-scratch/{outside-s2.sh,bounded.py,sketch_count.py,probe/}` forward, re-pin `BASE_SHA` (keep `OLDER_SHA` at the v13 `ffb2a018`), and add `named-s2b8a` (the named-s2b7c set plus `TestOnboardingFreeze` and its due F-children).
- Keep-marker: `world-iter548` (runner).

## 549 — 2026-12-17 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2b′ · S2b8a1 LANDED (PR #1065): planner re-plan E12 splits the freeze into a1/a2/a3, a1 lands private freeze validation (F2, F3) and closes S2b′ at 928; judge Agent `sonnet` r1 PASS 92, 0 blocking; amendment E13 [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a sub-sprint S2b′ moved from 709 to 928 of 1,000 and closes here; sub-sprint S2b″ opens at zero for the rest of the freeze (planned 513 of 1,000). The store can now strictly decode a frozen review and check its file before any SQL:
- An empty or over-65,536-byte file, a file without a final LF and an artifact-tag mismatch are three distinct typed input refusals.
- A decoded envelope whose ID, kind, store, device, inode or target differs from the stored draft is a typed `identity` refusal; a stale revision with matching identity is a typed `conflict`; identity wins when both hold, decided by the bound refusal law.

Nothing calls these helpers yet; the exported `FreezeOnboardingDraft` CAS is S2b8a2.

**Pick.** Row 269 S2b′ · S2b8a. It was 548's **Next**, P1 in Mark's holiday reorder (#1040), and first in the 2026-12-15 directive order. E11(b) required a re-plan before routing.

- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 0 OPEN (`mission_decisions.sh --check`: 134 rows valid; `grep -c '| OPEN |'` 0).
- **Gate 0:**
  - Stamped first. `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 holds 1 allowlisted directive, already processed (id `IC_kwDOThhN288AAAABzJjpCg`). 0 are new.
  - Step 6a: rc 0, 0 crash notices in window, 0 transcript notices since the watermark. The #845 watermark file is still absent, so the read is single-watermark (DEGRADED, as at 543–548).
  - Inbox: `ailang messages list -unread -inbox mission-world` printed "No messages found".
  - Skill: the resolved symlink equals origin on SKILL.md and all 13 resource files (per-file `cmp`); the driver checkout is 22 commits behind its origin but no skill file differs.
  - Not a rotation week.
- **Gate 1:**
  - origin/dev = `6d5a652b` (548's record merge #1064); local dev `ffc5554a` is behind, so state was read from origin.
  - Dev CI on `6d5a652b` was in progress at Gate 1 (its parent `bd0a10f2` green).
  - Open PRs from the account: #1062 (`fix/scheduler-awaiting-ci-direct-merge`, not a mission branch; not touched), #1028 and #1027 (attended website branches). None touches `host/store`.
- **Orphan traces:** none. No `world-iter549` state existed before this fire.

**Routing evidence:**
- **Bases.**
  - Gate 1 base `6d5a652bb5efbf8df3b55748a217faf3327483f7`@2026-12-17T16:45:43Z, unchanged at the plan, exec, base and judge slot acquires.
  - Gate 3b targets: PR head ``9ab8c702f25314bc9eb6b89e4479b1028e37ec7f``, then merge ``b7ec3cc19c4bc48be3e3cfee18c22f4ddc28eac1``.
  - Gate 4 base=b7ec3cc19c4bc48be3e3cfee18c22f4ddc28eac1@2026-12-17T18:56:11Z.
- **Resolver (driver env):** planner `recipe codex:gpt-6.3-astra declared:planner-lane-default-pin` (`derive-planner-lane.sh` gave the same line), executor `recipe codex:gpt-6.2-sol declared:provider-pin`, evaluator `agent-tool sonnet declared:alias-pin`. `MISSION_OVER_RATION` is empty. No designer was due (design r2 exists).
- **Planner:** codex `gpt-6.3-astra` through `mission_scoped_run.sh codex-role`, `--sandbox workspace-write`, from the `plan-1` slot detached at `6d5a652b`. Probe rc 0 (`ok`). One run, rc 0 in 530 s, `STATUS: DONE`, 167,936 tokens. Directive: `world-iter549/ctl-scratch/planner-directive.md`. Controller re-checked its load-bearing premises outside the sandbox (`OnboardingFacts` field order, `OnboardingRefusalError`, the row's decimal `DestDev`/`DestIno`/`Basename`, no `unused`/staticcheck linter in CI).
- **Executor:** codex `gpt-6.2-sol` through `mission_scoped_run.sh codex-role`, `--sandbox workspace-write`, from the exec slot on `sprint/world-iter549-row269-s2b8a1`. Probe rc 0 (`ok`). One run, rc 0 in 863 s, `STATUS: DONE`, 137,273 tokens. Directive: `world-iter549/exec-scratch/directive-run1.md`.
- **Evaluator:** the Agent tool (`subagent_type general-purpose`, `model sonnet`, foreground). The prompt started with `MISSION-ROLE: evaluator`. It ran in its own slot `judge-1` at `2614de54`, with directive `world-iter549/judge-scratch/directive-r1.md`: 209 s, 9 tool uses, 61,091 tokens.
- **Token use:** controller `claude-opus-5-5`: tok not reported. Planner `codex:gpt-6.3-astra`: 167,936. Executor `codex:gpt-6.2-sol`: 137,273. Evaluator Agent `sonnet`: 61,091.
- **Metered:** $0 of the $5 budget.
- **Operator's standing request met.** The planner and executor resolved to codex pins and ran through the codex recipe, as the routing table says. The evaluator resolved to `agent-tool sonnet` and was spawned with the Agent tool. OpenAI planned and generated; Anthropic `claude-sonnet-5-5` judged, in a fresh context and its own worktree. No role failed to spawn. No designer was due.

**What landed (PR #1065; commits `831c5899` plan E12, `2614de54` code, `866512c6` plan E13; merge `b7ec3cc1`):**
- **Re-plan E12 (planner).** Measured S2b′ at 709 (93 production, 616 test) from the merges. At 1.05× production, 1.4× ordinary test and 2.3× raced test, the full freeze with F1–F4 still projects 243 before extras, so moving F5 alone could not satisfy E11(b). E12 splits along the validation seam: **S2b8a1** (F2, F3: private decode and match, 210) closes S2b′; **S2b8a2** (exported `FreezeOnboardingDraft` CAS with F1, F4 and R1 write refusals, 221), **S2b8a3** (F5, 85) and **S2b8b** (F6, E3(a), 199) form S2b″ (505 of 1,000). It adds a guard-to-witness map for a1 (21 one-line edits), the a1 executor contract and fences, and 26 verification rows (V60–V85). Three premises found false (F3's identity fields are the row's decimal strings and basename; queue reopen helpers are local closures; the old JSON family lists omitted landed work).
- **S2b8a1 code (executor), 219 of 250 (+219/−0):**
  - `host/store/onboarding_freeze.go` +57 (new): sentinels `errFreezeSize`, `errFreezeLF`, `errFreezeTag` (each wraps `ErrOperatorInput`); `decodeOnboardingFreeze(raw, file)` — strict `approval.DecodeOnboardingAction` first (`ErrOperatorInput` wrapping the decode or validation error), then size 1..65536, final LF (the error reports the trailing byte count), then `Artifact` equal to the file's SHA-256 tag; `matchOnboardingFreeze(a, row, stale)` — six identity comparisons against the row, then `approval.OnboardingActionRefusal` with `IdentityCurrent` and `ConflictFree: !stale`; `""` → nil, `conflict` → `OnboardingRefusalError{Err: ErrOperatorConflict}`, any other class → `{Err: ErrOperatorInput}`.
  - `host/store/onboarding_freeze_test.go` +162: `TestOnboardingFreeze` with `F2` (`max`, `over`, `empty`, `lf`, `tag`) and `F3` (`profile-propose`, `preset-create`, `trailing`, `shape`, `id`, `kind`, `store`, `device`, `inode`, `target`, `stale`, `identity-stale`), each on a draft admitted through `RequestOnboardingDraft` at 1000 and read back at 1001. The S2b7b fixture is unchanged.
  - Plan 210 (55/155); actual 1.04×. Every witness is in place.
- **Plan E13 (controller):** S2b8a1 result and E13 in the sprint plan; the machine plan records S2b8a1 as landed, S2b8a3 gains `F3/order`, and `.controller_amendments[]` gains E13.

**Executor gates (in the sandbox; claims):**
- The S2b8a1 `executor_fence` passed in full (every `onboarding_gate` `true`, and the per-name JSON check found each of the 42 required families passing exactly once), as did whole store, approval and lawratchet, `-race`, and the production-caller grep.
- 24 of 24 mutants killed: all 21 distinct E12 map edits (the success-arm edit run once per success leaf) and two of its own (the size fact, the LF sentinel's cause).

**Controller legs (outside the sandbox, at `2614de54`; the landing union ran on a tree whose files equal the PR head apart from the E13 plan docs).**
- **Runner.** `world-iter549/run-scratch/outside-s2.sh`, re-pinned to `6d5a652b` (`OLDER_SHA` kept at the v13 `ffb2a018`). It gains `named-s2b8a1` (the named-s2b7c set plus `TestOnboardingFreeze` and its 19 families, plus `/admit/A2/max-clock`); `no-onboarding-caller` now also requires zero `FreezeOnboardingDraft` occurrences, the a1 helpers referenced only in `onboarding_freeze.go` (control: both declared there) and a scan-only `FreezeOnboardingDraft` injection hit; `race` names `TestOnboardingFreeze`.
- **Commit-fence legs, all rc 0 (21):** `named-s2b8a1` (store 318 PASS, every queue, capacity and freeze family present, sketch 186), `named-s2a8`, `v4-parity`, `v4-parity-store`, `context-roots`, whole approval and store, lawratchet, semantic-share, fmt, vet, vet-linux, compile, pure-approval, no-mint-judge, no-exec-site, no-onboarding-caller (506 production files), `race` (295 PASS), `build`, `build-pair` (both existing APIs renamed builds; injected uses refused by name).
- **Landing union (S2b′ exit):** rc 0 for broker-guard (41 PASS), boundary, verify_ail (74 s), verifygate (705 s), authority (40 s), ripple (5 legs), and older-reader (`pass=5 fail=1 rc=0`, the expected v13 refusal).
  - `daemon` (27 FAIL, rc 1, 1,459 s) and `cmdworldd` (26 FAIL, rc 1, 1,471 s) went **red under host load 65–118** from an unrelated Godot job at ~1,400% CPU. Every failure is a 30–40 s timeout: `publish transition registry: … is not loadable under its pinned interpreter` with a truncated type-check, or `build subprocess binary: signal: killed`.
  - **Attribution:** the same `daemon` leg, run alone on the base slot at `6d5a652b` under the same load, hit its bounded 1,470 s cap (rc 124). The PR touches no file under `host/daemon`, `cmd/` or `host/transitionreg`.
  - The controller stopped the full `./...` leg (`all`) after 466 s (rc 143) rather than reproduce the load reds. PR CI's `go host build + test gate` (the full `go test ./...`) is the full-suite verdict, and it was green at attempt 1.
  - A `plan-e13` sentence first claimed "the full landing union at this exit"; the controller corrected it to the measured union in `9ab8c702` before CI finished.
- **Base negative control (base slot at `6d5a652b`):** `named-s2b8a1` families rc 3 with exactly the 20 `TestOnboardingFreeze` names absent (store 298 PASS).

**Judge r1 (Agent `sonnet`): PASS 92, 0 blocking** (fidelity 23, gates 20, mutation 22, size 14, safety 13).
- It re-ran all 21 distinct plan-named edits from E12's map, each killed on its named child (`onboarding_freeze_test.go:136`, `:144`, `:148`, `:203`, `:206`, `:211`, `:217`, `:225`).
- Its own mutants: seven killed (decode wrap replaced, LF refusal wrapping the size sentinel, bare default refusal, `ReviewOK: false`, `Admitted: false`, `TooLarge: true`, device compared against the inode), two equivalent (a hard-coded valid kind; a tautological conjunct), one survivor (N1).
- NON-BLOCKING: **N1**, moving the strict decode after the file checks survives, because no leaf pairs a bad envelope with a bad file; **N2**, 9 lines over the 210 plan.

**Controller reproduction** (disposable copy of `2614de54`, `-run '^TestOnboardingFreeze$' ./host/store`):
- F2/empty's edit (`len(file) == 0` → `false`): control rc 0, mutant rc 1 failing only `F2/empty` at `onboarding_freeze_test.go:148` ("want only … 1 to 65536 bytes as file cause, got … must end in LF").
- N1: the decode block moved below the LF check (the only compilable reorder; the first form, decode after the tag check, did not compile and is no verdict) gives rc 0 with 20 PASS — a real missing witness. Restore byte-identical, rerun rc 0.

**Amendment E13** (in the plan; binds S2b8a3): (a) S2b8a3 adds `TestOnboardingFreeze/F3/order` — a trailing-space envelope with an empty file must return `ErrOnboardingDecode`, not `errFreezeSize` — killing N1's reorder (≈+8 test lines; S2b8a3 ≈93, S2b″ ≈513); it sits in a3 so a2 keeps its 221 under the stop rule. (b) No witness owed for the two equivalent mutants or the LF byte count. (c) Machine plan updated.

**Gate 3b:**
- PR #1065 opened at head `866512c6`. The controller then pushed `9ab8c702` (the plan-text correction above), stopped the old poller and cancelled the superseded run 50126583701.
- PR CI on `9ab8c702`: run 50126684861, **4/4 green at attempt 1**, polled pinned to the full sha (`ALL GREEN for 9ab8c702…`). The first background poller was reaped at the harness's default 600 s background timeout; it was restarted with an explicit timeout (its own 3,600 s bound unchanged).
- Merged with `--match-head-commit 9ab8c702…` at `MERGEABLE`/`CLEAN` → merge `b7ec3cc19c4bc48be3e3cfee18c22f4ddc28eac1`. Dev had moved to `17bca185` (#1062, `host/daemon` scheduler delivery only; disjoint files).
- Dev CI on the merge: run 50129905861 (`push`, existence confirmed before polling).
  - Attempt 1: 3/4; `go race gate` red on row 299's flake (below). The `DATA RACE` lines in that job are the gate's own `racecontrol` positive control.
  - `rerun --failed` → **attempt 2 4/4 green. LANDED.**

**Flakes recorded** (D-WORLD-109: logged here, a row only at the third instance):
- Row 299: `host/daemon` `TestDaemonBindsExecLongAndShutsItDown/shutdown`, `workspace_exec_long_test.go:68` "daemon teardown = {PGID:59663 Status:abandoned}, <nil>, active=0". It hit the dev merge's race gate (run 50129905861 attempt 1, job 154574101925) and went green on `rerun --failed`. The row has been filed since iteration 509; this instance is appended to it.
- Local only, not a flake class: the `daemon`/`cmdworldd` timeouts under external host load (above), attributed by the base run and not counted.

**Ruled out:**
- That moving F5 alone would fit S2b8a under 225: the planner's arithmetic gives 243 before extras for the freeze with F1–F4, so the split had to follow the validation seam.
- That the private helpers breach the no-production-caller rule: they are package-private, referenced only in their own file and in tests, and `FreezeOnboardingDraft` does not exist yet (runner leg + executor grep, both with controls).
- That the executor's LF diagnostic line is a mutant-only artefact: it changes no class or sentinel and gives a real diagnostic; the judge found no production line that exists only to serve a mutant.
- That N1 is a defect in the shipped order: the shipped code decodes first, as E12 says; N1 is a missing witness for that order, owed to S2b8a3 by E13.

**Retro:**
- **A split must follow a seam where every guard is witnessed, not just a row boundary.** E11(b)'s "move F5 first" could not fit; the planner found the validation/CAS seam, which lets each run own its guards. Planner runs of ≈9 minutes (E6, E12) have both paid for themselves.
- **Order claims need a double-fault witness.** Every single-fault leaf passes under any check order; only a leaf that is wrong in two ways at once pins which check runs first. Worth stating in future plans that name an order.
- **External host load can fake a red.** A Godot job at ~1,400% CPU (load 65–118) made `daemon`/`cmdworldd` time out on the candidate *and* on the base. Read `uptime` beside every heavy leg (the runner already prints it) and attribute by base re-run before trusting a red; the row-269 NEXT now says to run those two alone when load passes ~40.
- **Two instrument quirks, instance 1 each:**
  - A `run_in_background` Bash with no `timeout` is reaped at 600 s even when the script inside has its own longer bound, so a 60-minute CI poller needs an explicit `timeout`.
  - `mission-worktree.sh wait world record` printed `failed:unknown_worktree` while the record slot was correctly created; the controller verified it by its contents (HEAD = Gate-4 base, branch, clean tree, 548's stamp present).

**Next:** row 269 S2b″ · S2b8a2 — the exported `FreezeOnboardingDraft` CAS with F1, F4 and the R1 write refusals (221 planned; re-measure first), then S2b8a3 (F5 + E13's `F3/order`), then S2b8b (F6, E3(a)).
- Copy `world-iter549/run-scratch/{outside-s2.sh,bounded.py,sketch_count.py,probe/}` forward, re-pin `BASE_SHA` (keep `OLDER_SHA` at the v13 `ffb2a018`), and add `named-s2b8a2` (the named-s2b8a1 set plus `TestOnboardingFreeze/F1`, `/F4`, `/R1` and their leaves); from a2, `no-onboarding-caller` requires the freeze declaration exactly once and `build-pair` adds it.
- Keep-marker: `world-iter549` (runner).

**Addendum (controller, same fire, after record PR #1066):**
- **Flakes carried from 548**, from 548's record PR #1064, run 50096289993 attempt 1 on the docs-only head `40d036ba`; both went green at attempt 2. 548's notes asked 549 to log them and the #1066 entry missed them.
  - Row 259's class: `host/broker` `TestSeedRestartIgnoresASurvivingOldCopy/survivor`, `exec_seed_test.go:656` "the old staging dir survived the restart: <nil>" (`go host build + test gate`, job 154455780260).
  - Row 288's class: `cmd/world-publish` `TestAppsVerbSlowConfirmation`, `apps_test.go:209` (`go race gate`, job 154455780281).
- **Correction to this entry's Retro:** the `mission-worktree.sh wait` "quirk" was a controller misuse. `wait` takes the slot PATH (`wait <path> [max_s]`) and was called as `wait world record`; `failed:unknown_worktree` was the helper correctly rejecting an unknown path. It is not an instrument defect, and there is nothing to file.
- **Gate 4 re-check:** before close, the controller re-ran the `#1002` directive read and the `mission-world` inbox. Still 1 directive, already processed; no unread messages.

## 550 — 2026-12-17 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2b″ · S2b8a2 LANDED (PR #1068): the exported `FreezeOnboardingDraft` keyed CAS with F1, F4 and the R1 write refusals, 250 of 250; judge Agent `sonnet` r1 PASS 91, 0 blocking; amendment E14 [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a sub-sprint S2b″ moved from 0 to 250 of 1,000. The store can now freeze an admitted onboarding draft into a requested action holding its exact review bytes, through one keyed compare-and-swap:
- Before the transaction: deadline and version access, a writer lock, and S2b8a1's strict decode of envelope and file.
- In the transaction: a foreign store and an already-swept `expired` row are refused first. Identity is then decided before conflict by the bound law (a non-draft row, a generation mismatch or an input-digest mismatch is the stale fact). A time before creation is a typed input refusal; expiry or later is `ErrOperatorExpired`.
- The UPDATE is keyed on id, draft state, generation, input digest and the time window, and requires exactly one changed row; the row is reread on the transaction before commit.

Nothing calls the method yet. F5 (race and ignore trigger, plus E13's `F3/order`) is S2b8a3; site coverage is S2b8b.

**Pick.** Row 269 S2b″ · S2b8a2. It was 549's **Next**, P1 in Mark's holiday reorder (#1040), and first in the 2026-12-15 directive order.

- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 0 OPEN (`mission_decisions.sh --check` below).
- **Gate 0:**
  - Stamped first. `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 holds 1 allowlisted directive, already processed (id `IC_kwDOThhN288AAAABzJjpCg`). 0 are new.
  - Step 6a: rc 0, 0 crash notices in window, 0 transcript notices since the watermark. The #845 watermark file is still absent, so the read is single-watermark (DEGRADED, as at 543–549).
  - Inbox: `ailang messages list --unread --inbox mission-world` printed "No messages found".
  - Skill: the resolved symlink equals origin on SKILL.md and all 13 resource files (per-file `cmp`); the driver checkout is 28 commits behind its origin but no skill file differs.
  - Not a rotation week.
- **Gate 1:**
  - origin/dev = `f51d6b59` (549's addendum merge #1067); local dev `17bca185` is 9 behind, so state was read from origin.
  - Dev CI on `f51d6b59`: 4/4 green (run 50150496845; `check-runs` total 4, none not-green).
  - Open PRs from the account: #1028 and #1027 (attended website branches). Neither touches `host/store`.
- **Orphan traces:** none. No `world-iter550` state existed before this fire. The `plan-1` slot held two modified plan files from 549's planner run at `6d5a652b`; both were committed in 549 as `831c5899`.
- **Re-measure before routing (E12):** S2b8a1 landed at 219 against 210 (1.04×). At that rate S2b8a2's 221 projects ≈230: inside the 250 cap, with the 225 stop rule as the guard. So it was routed as planned, as at 546. The a2 executor fence is byte-identical to a1's (`diff` of the two `executor_fence` strings).

**Routing evidence:**
- **Bases.**
  - Gate 1 base `f51d6b59afd75cad89e3cbda70a0420b471fbe51`@2026-12-17T21:07:30Z, unchanged at the exec and base slot acquires (`snap` = `last gate1`).
  - Gate 3b targets: PR head `511a166c32c270e5d3a7995c3e9f2aebaebab15c`, then merge `e44255eb8adf03dc6fbaca33e4752a29d07eff72`.
  - Gate 4 base=e44255eb8adf03dc6fbaca33e4752a29d07eff72@2026-12-17T22:06:02Z.
- **Resolver (driver env):** executor `recipe codex:gpt-6.2-sol declared:provider-pin`, evaluator `agent-tool sonnet declared:alias-pin`. `MISSION_OVER_RATION` is empty. No designer or planner was due: design r2, the S2b plan and E12's a2 contract (its "Remaining owners" paragraph, machine milestone `S2b8a2` with fences and 38 freeze families) already exist.
- **Executor:** codex `gpt-6.2-sol` through `mission_scoped_run.sh codex-role`, `--sandbox workspace-write`, from the exec slot on `sprint/world-iter550-row269-s2b8a2`. Probe rc 0 (`ok`). One run, rc 0 in 1,135 s, `STATUS: DONE`, 184,589 tokens. Directive: `world-iter550/exec-scratch/directive-run1.md`. The wrapper cap was 2,700 s rather than 1,800 s, because the run carried a 22-mutant drill and a ≈230-line milestone (gate-3-route's pi rule (a) gives 3,600 s for that shape); it used 1,135 s.
- **Directive gate baseline (false-green (4)):** the a1/a2 executor fence ran on the base slot at `f51d6b59` before the directive was sent: 68 of 69 gates rc 0. The one red was the caller gate's `rg: command not found` (rc 127): `rg` is not installed on this host. The directive told the executor to use `grep`.
- **Evaluator:** the Agent tool (`subagent_type general-purpose`, `model sonnet`, foreground). The prompt started with `MISSION-ROLE: evaluator`. It ran in its own slot `judge-1` at `d5358005`, with directive `world-iter550/judge-scratch/directive-r1.md`: 771 s, 18 tool uses, 86,487 tokens.
- **Token use:** controller `claude-opus-5-5`: tok not reported. Executor `codex:gpt-6.2-sol`: 184,589. Evaluator Agent `sonnet`: 86,487.
- **Metered:** $0 of the $5 budget.
- **Operator's standing request met.** The executor resolved to a codex pin and ran through the codex recipe, as the routing table says. The evaluator resolved to `agent-tool sonnet` and was spawned with the Agent tool. OpenAI generated; Anthropic `claude-sonnet-5-5` judged, in a fresh context and its own worktree. No role failed to spawn. No designer or planner was due (the routing table routes "plan exists" straight to the executor).

**What landed (PR #1068; commits `d5358005` code, `511a166c` plan E14; merge `e44255eb`):**
- **S2b8a2 code (executor), 250 of 250 (+250/−0):**
  - `host/store/onboarding_freeze.go` +59: exported `FreezeOnboardingDraft(ctx, id, generation, inputDigest, raw, file, challenge, now) (OnboardingActionRow, error)` and private `freezeOnboardingCAS(ctx, tx, …)`. The method checks `onboardingAccess`, refuses a nil lock (`ErrOperatorInput`) and decodes before `BeginTx`, then computes `sha256(raw)`. Inside the deferred-rollback tx it scans by `id`, then refuses a foreign store (`ErrOperatorInput`) and a swept `expired` row (`ErrOperatorExpired`), calls `matchOnboardingFreeze` with the stale fact, and checks `now < created_at` (`ErrOperatorInput`) and `now >= expires_at` (`ErrOperatorExpired`). The UPDATE sets `requested`, envelope, digest, challenge, artifact and `generation + 1`, keyed `WHERE id = ? AND state = 'draft' AND generation = ? AND input_digest = ? AND expires_at > ? AND created_at <= ?`, and ends in `operatorChangedOne`. Then it rereads on the tx and runs `return row, tx.Commit()`.
  - `host/store/onboarding_freeze_test.go` +191 adds to `TestOnboardingFreeze`:
    - `F1` (`profile-propose`, `preset-create`): exact returned and reopened rows at 1599, independent SHA-256, buffer independence, projected expiry with review retained at 1600.
    - `F4` (`generation`, `digest`, `second`, `cancelled`, `expiry`, `swept`, `early`, `last`, `key`): typed refusals carrying match's `conflict` class, unchanged rows on refusal, and a direct `freezeOnboardingCAS` drive inside rolled-back transactions.
    - `R1` (`no-deadline`, `v13` through a real v13 writer, `missing`, `read-only` lockless reader, `foreign` store).
    - Method replays inside the a1 F2/F3 leaves.
  - Plan 221 (63/158); actual 1.13× (production 0.94×, test 1.21×). Every E12 witness is in place, so the 225 stop rule (which applies only while witnesses remain) did not bind. The executor compressed a 286-line first draft through shared setup and table-driven clocks without dropping a leaf.
- **Plan E14 (controller):** the S2b8a2 result and E14 in the sprint plan; the machine plan records S2b8a2 as landed, and `.controller_amendments[]` gains E14.

**Executor gates (in the sandbox; claims):**
- The S2b8a2 `executor_fence` passed in full: every `onboarding_gate` `true`, and the per-name JSON check found the root and all 38 `TestOnboardingFreeze/…` families passing exactly once. Whole store, approval and lawratchet, `-race`, and the caller grep (one declaration; private helpers only in their own file) also passed.
- 22 of 22 mutants killed: all 20 E12 R1/F1/F4 edits, plus two of its own (reread dropped; commit dropped).

**Controller legs (outside the sandbox, at `d5358005`):**
- **Runner.** `world-iter550/run-scratch/outside-s2.sh`, re-pinned to `f51d6b59` (`OLDER_SHA` kept at the v13 `ffb2a018`). Changes:
  - New leg `named-s2b8a2`: the named-s2b8a1 set plus `TestOnboardingFreeze/F1`, `/F4`, `/R1` and their 16 leaves.
  - `no-onboarding-caller`: `FreezeOnboardingDraft` must be declared exactly once, in `onboarding_freeze.go`, and otherwise unused (comment lines excluded). `freezeOnboardingCAS` joins the private-helper check, which now expects 3 declarations.
  - `build-pair` adds `FreezeOnboardingDraft`.
- **All 23 legs rc 0:**
  - `named-s2b8a2`: store 337 PASS, every queue, capacity and freeze family present, sketch 186. Also `named-s2a8`, `v4-parity`, `v4-parity-store`, `context-roots`, whole approval and store, lawratchet, semantic-share, fmt, vet, vet-linux and compile.
  - `pure-approval`, `no-mint-judge`, `no-exec-site`, and `no-onboarding-caller`: 506 production files, freeze declared 1, helpers 3, injected scan-only hit 1.
  - `build-pair`: all three injected API uses refused by name. `race`: 314 PASS.
  - `broker-guard` (41 PASS), `verifygate` (219 s), `build`, and `all` (the full `go test ./...`: 52 packages ok, 605 s, load 6–15).
- **Base negative control (base slot at `f51d6b59`):** `named-s2b8a2` families rc 3, with exactly the 19 F1/F4/R1 names absent (store 318 PASS).

**Judge r1 (Agent `sonnet`): PASS 91, 0 blocking** (fidelity 24, gates 20, mutation 23, size 11, safety 13).
- It re-ran all 20 plan-named edits from E12's R1/F1/F4 bullets. Each had a literal match and was killed on its own child's assertion (`onboarding_freeze_test.go:297`, `:363`, `:369`, `:385`, `:413`, `:418`).
- Its own mutants (10): eight killed by assertion — `sha256(raw)` → `sha256(file)`, challenge ← digest, `generation + 2`, both refusal-sentinel swaps, `return row, nil`, `state = state`, swept `&& false`. It read two as killed only by the 5-minute test timeout: reread through `c.db`, and deleting `defer tx.Rollback()`. No survivors.
- NON-BLOCKING:
  - Size is at the 250 cap, 29 over plan, with no headroom.
  - `return row, tx.Commit()` returns a populated row alongside a commit error, untested.
  - The two "timeout" kills (corrected below).
  - One of its candidate mutants did not compile (no verdict).

**Controller reproduction** (disposable copy of `d5358005`):
- F4/key `WHERE id = ?` → `WHERE id <> ?` in the UPDATE: control rc 0, mutant rc 1 failing only `F4/key` at `onboarding_freeze_test.go:363` ("direct CAS: want … conflicts …, got <nil>"). Restore byte-identical (sha256 `6657f891…`), rerun rc 0.
- The judge's "timeout kill" for the `c.db` reread is an **assertion** kill. On the single child `F1/profile-propose` it fails in 62 s at `:297` with `err=context deadline exceeded`: the store has one connection, and `testCtx` has a one-minute deadline. The judge's 5-minute figure was the whole test, with every leaf waiting its minute. Restore byte-identical.

**Amendment E14** (in the plan):
- (a) The first production caller of `FreezeOnboardingDraft` (S2c or later) must treat a non-nil error as "no row". The method returns the reread row beside a commit error, as `RequestOnboardingDraft` does (`onboarding_actions.go:182`). No witness is owed now: a commit failure cannot be injected in this fixture without a new seam.
- (b) Re-measure: S2b″ is at 250 of 1,000. S2b8a3 (≈93) and S2b8b (199) stay as planned, projecting ≈542, so there is no re-split.
- (c) Machine plan updated.

**Gate 3b:**
- PR #1068 opened at head `511a166c`. PR CI was run 50165442294, **4/4 green at attempt 1**, polled pinned to the full sha (`ALL GREEN for 511a166c…`).
- Merged with `--match-head-commit 511a166c…` at `MERGEABLE`/`CLEAN` → merge `e44255eb8adf03dc6fbaca33e4752a29d07eff72`.
- Dev CI on the merge: run 50168863214 (`push`; its existence was confirmed before polling). **4/4 green at attempt 1** (`ALL GREEN for e44255eb…`). **LANDED.**

**Flakes recorded** (D-WORLD-109: logged here, a row only at the third instance): none this fire. PR CI and dev CI were each 4/4 green at attempt 1, and every local leg was rc 0.

**Ruled out:**
- That S2b8a2 needed a re-split or a planner run before routing. a1's 1.04× put a2 at ≈230, inside the cap, and E12's a2 paragraph, the machine milestone and its fence already specified the run.
- That the `c.db`-reread mutant is a hang-only kill (the judge's reading). It fails on `F1`'s assertion after the context deadline; see the controller reproduction.
- That returning the row with a commit error is a defect in this run. It mirrors the existing `RequestOnboardingDraft` shape, and there is no caller. E14(a) binds the first caller instead.
- That `no-onboarding-caller`'s old a1 rule (zero `FreezeOnboardingDraft` occurrences) still applies. From a2 the rule is one declaration and zero uses, as E12 said.

**Retro:**
- **Baseline the directive's gate list on the base slot before sending it.** It cost about 2 minutes and caught one instrument defect (`rg` absent) before the executor could misread it as a verdict. This is false-green (4) working as written.
- **"Killed by timeout" is a claim about the run, not the mutant.** Running the single child, with its own context deadline, turned the judge's weak kill into an assertion kill in 62 s. Reproduce on the narrowest child before carrying a judge's "weak" label forward.
- **The 250 cap was hit exactly.** The test-side factor came in at 1.21× against the 1.4× planned, and production at 0.94×. S2b8a3 is test-only with the 2.3× raced factor already applied, so its ≈93 keeps headroom.

**Next:** row 269 S2b″ · S2b8a3 — F5 (`raceTwo` race, a fixture-only `RAISE(IGNORE)` trigger, the changed-one edit on `freezeOnboardingCAS`) plus E13's `F3/order` leaf. Test-only, ≈93 planned; re-measure first. Then S2b8b (F6, E3(a)), which closes S2b″ with the full landing union.
- Copy `world-iter550/run-scratch/{outside-s2.sh,bounded.py,sketch_count.py,probe/}` forward and re-pin `BASE_SHA` (keep `OLDER_SHA` at the v13 `ffb2a018`).
- Add `named-s2b8a3`: the named-s2b8a2 set plus `TestOnboardingFreeze/F5`, its leaves and `/F3/order`.
- Keep-marker: `world-iter550` (runner).

## 551 — 2026-12-18 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2b″ · S2b8a3 LANDED (PR #1070): F5 freeze race and ignored update plus E13's `F3/order`, test-only, 84 of 250; judge Agent `sonnet` r1 PASS 94, 0 blocking; amendment E15 [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a sub-sprint S2b″ moved from 250 to 334 of 1,000. The freeze method shipped at 550 now has witnesses for its last two guard paths:
- **Two writers racing one revision:** one wins and one gets a typed conflict. The table holds exactly one requested row, and it carries the winner's challenge.
- **An update the database silently ignores:** this surfaces as a typed conflict, and the original bytes are left in place.
- **Decode-first ordering:** a bad envelope beside an empty file is refused as a decode error, never as a size error.

No production file changed. S2b8b (F6 site coverage, E3(a)) is the last S2b″ run.

**Pick.** Row 269 S2b″ · S2b8a3. It was 550's **Next**, P1 in Mark's holiday reorder (#1040), and first in the 2026-12-15 directive order.

- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 0 OPEN (`mission_decisions.sh --check`: valid, 134 rows).
- **Gate 0:**
  - Stamped first. `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 holds 1 allowlisted directive, already processed (id `IC_kwDOThhN288AAAABzJjpCg`). 0 are new.
  - Step 6a: rc 0, 0 crash notices in window, 0 transcript notices since the watermark. The #845 watermark file is still absent, so the read is single-watermark (DEGRADED, as at 543–550).
  - Inbox: `ailang messages list --unread --inbox mission-world` printed "No messages found".
  - Skill: the resolved symlink equals origin on SKILL.md and all 13 resource files (per-file `cmp`). The driver checkout is 28 commits behind its origin, but no skill file differs.
  - Not a rotation week.
- **Gate 1:**
  - origin/dev = `7cb30f4e` (550's record merge #1069). Local dev `17bca185` is 15 behind, so state was read from origin.
  - Dev CI on `7cb30f4e`: 4/4 green (run 50175842074; `check-runs` total 4, none not-green).
  - Open PRs from the account: #1028 and #1027 (attended website branches). Neither touches `host/store`.
- **Orphan traces:** none. No `world-iter551` state existed before this fire, and no open PR or branch names S2b8a3.
- **Re-measure before routing:** S2b8a2's test side came in at 1.21×. Even at that factor, a3's 93 projects ≈113, well inside the 250 cap, with the 225 stop rule as the guard. The a3 executor fence differs from a2's only in its `gofmt` file list (`diff` of the two `executor_fence` strings).

**Routing evidence:**
- **Bases.**
  - Gate 1 base `7cb30f4e1f3ca7aaadb4fcd369893f7d649559a1`@2026-12-17T23:07:21Z, unchanged at the exec slot acquire (`snap` = `last gate1`).
  - Gate 3b targets: PR head `ff25d63e45feda401428d7c5462463a64049ffb2`, then merge ``4c85f72b3842f1c947eb1b024f572d2df65e235e``.
  - Gate 4 base=4c85f72b3842f1c947eb1b024f572d2df65e235e@2026-12-17T23:52:51Z.
- **Resolver (driver env):** executor `recipe codex:gpt-6.2-sol declared:provider-pin`, evaluator `agent-tool sonnet declared:alias-pin`. `MISSION_OVER_RATION` is empty. No designer or planner was due: design r2, the S2b plan, E12's `S2b8a3` paragraph, E13(a) and the machine milestone `S2b8a3` (fence, 42 freeze families, both mutants) already exist.
- **Executor:** codex `gpt-6.2-sol` through `mission_scoped_run.sh codex-role`, `--sandbox workspace-write`, from the exec slot on `sprint/world-iter551-row269-s2b8a3`. Probe rc 0 (`ok`). One run: rc 0 in 424 s, `STATUS: DONE`, 99,577 tokens. Directive: `world-iter551/exec-scratch/directive-run1.md`. Wrapper cap 2,400 s.
- **Directive gate baseline (false-green (4)):** the a3 executor fence ran on the base slot at `7cb30f4e` before the directive was sent. 68 of 69 gates were rc 0. The one red was the 42-family identity check, which is expected at base because the 4 new names are absent. Every instrument ran, including the `grep`-based caller gate that replaced `rg` at 550.
- **Evaluator:** the Agent tool (`subagent_type general-purpose`, `model sonnet`, foreground). The prompt started with `MISSION-ROLE: evaluator`. It ran in its own slot `judge-1` at `a68aaf9b`, with directive `world-iter551/judge-scratch/directive-r1.md`: 408 s, 11 tool uses, 68,621 tokens.
- **Token use:** controller `claude-opus-5-5`: tok not reported. Executor `codex:gpt-6.2-sol`: 99,577. Evaluator Agent `sonnet`: 68,621.
- **Metered:** $0 of the $5 budget.
- **Operator's standing request met.** The executor resolved to a codex pin and ran through the codex recipe, as the routing table says. The evaluator resolved to `agent-tool sonnet` and was spawned with the Agent tool. OpenAI generated; Anthropic `claude-sonnet-5-5` judged, in a fresh context and its own worktree. No role failed to spawn. No designer or planner was due (the routing table routes "plan exists" straight to the executor).

**What landed (PR #1070; commits `a68aaf9b` test, `ff25d63e` plan E15; merge ``4c85f72b``):**
- **S2b8a3 test (executor), 84 of 250 (+82/−2), `host/store/onboarding_freeze_test.go` only:**
  - `F5/race`: one `openTestCredentials` handle and one draft admitted at 1000. Two `FreezeOnboardingDraft` calls run at generation 1 with distinct challenges (`second.challenge[0] ^= 1`) and separate `testCtx` deadlines, through `raceTwo("race", …)`. The goroutines only assign results. The test then requires:
    - exactly one nil error;
    - the loser carries `ErrOperatorConflict` with the typed `conflict` class;
    - `count(*)` = 1 in the table;
    - the raw row is `requested`, generation 2, with the winner's challenge and not the loser's;
    - the raw reread, `ReadOnboardingAction` and the winner's returned row are all equal.
  - `F5/ignore`: a fixture-only trigger, `test_f5_ignore_onboarding_update`, is set `BEFORE UPDATE … SELECT RAISE(IGNORE)` in the leaf's own store. The freeze returns `ErrOperatorConflict`, and the raw row is `DeepEqual` to the pre-call read. The trigger is then dropped and the same freeze succeeds (`requested`, generation 2), which is the control that the trigger is the only cause.
  - `F3/order` (E13(a)): `order` joins the F3 table. It shares `trailing`'s `append(f.envelope, ' ')`, sets `f.file = nil`, and requires `ErrOnboardingDecode` without `errFreezeSize` from both `decodeOnboardingFreeze` and the method. It returns before any other F3 branch.
  - Plan 93; actual 0.90×.
- **Plan E15 (controller):** the S2b8a3 result and E15 are in the sprint plan. The machine plan records S2b8a3 as landed, and `.controller_amendments[]` gains E15.

**Executor gates (in the sandbox; claims):**
- The S2b8a3 `executor_fence` passed in full: every `onboarding_gate` `true`, and the per-name JSON check found the root and all 42 `TestOnboardingFreeze/…` families passing exactly once.
- `F5` stability passed at `-count=20` and at `-race -count=5`. Whole store, approval, lawratchet, `-race` on `^TestOnboarding`, and the caller gate also passed.
- Mutants, 4 of 4 killed:
  - F5: `return operatorChangedOne(res, err)` → `_, _ = res, err; return nil`, killed by `F5/ignore` at `:443`.
  - E13-decode-first: the decode block moved below the LF check, killed by `F3/order` at `:229`.
  - Two of its own on `F5/race`, both killed at `:404`: the stale-match branch returns `row, nil`, and the CAS keyed `generation = ? + 1`.

**Controller legs (outside the sandbox, at `a68aaf9b`):**
- **Runner.** `world-iter551/run-scratch/outside-s2.sh`, re-pinned to `7cb30f4e` (`OLDER_SHA` kept at the v13 `ffb2a018`), with a new leg `named-s2b8a3`: the named-s2b8a2 set plus `TestOnboardingFreeze/F5`, `/F5/race`, `/F5/ignore` and `/F3/order`.
- **All 27 leg lines rc 0** (0 not-zero):
  - `named-s2b8a3`: store 341 PASS, every queue, capacity and freeze family present, sketch 186.
  - Also `named-s2a8`, `v4-parity`, `v4-parity-store`, `context-roots`, whole approval and store, lawratchet, semantic-share, fmt, vet, vet-linux and compile.
  - `pure-approval`, `no-mint-judge`, `no-exec-site`, `no-onboarding-caller` (freeze declared once and unused), and `build-pair`.
  - `race` (318 PASS), `broker-guard` (41 PASS), `verifygate` (410 s), `build`, and `all` (the full `go test ./...`: 52 packages ok, 557 s, load 6–15).
- **Base negative control (base slot at `7cb30f4e`):** `named-s2b8a3` families rc 3, with exactly the 4 new names absent (store 337 PASS).
- The plan commit `ff25d63e` landed on the exec tree while the late legs ran. It is docs-only (plan md and json), and every leg reports its tree's code SHA as `a68aaf9b`.

**Judge r1 (Agent `sonnet`): PASS 94, 0 blocking** (fidelity 23, gates 20, mutation 24, size 14, safety 13).
- It re-ran both plan-named kills from the plan text (`:443`, `:229`), plus 10 of its own, all killed on their own child's assertion:
  - `stale := false` (`:411`);
  - stale returns `row, nil` (`:404`);
  - a zero challenge, and `generation = generation` (`:423`);
  - the pre-update row returned without a reread (`:428`);
  - stale off plus a relaxed WHERE;
  - `operatorChangedOne` → `ErrOperatorInput`, and `_ = res; return err` (`:443`);
  - the test trigger replaced by `SELECT 1` (`:443`);
  - the size check moved ahead of decode (`:229`).
- Gates: all 42 families pass, `F5` at `-count=30` and `-race -count=10`, and `-race` on `^TestOnboarding`.
- NON-BLOCKING:
  - `F5/race` pins the loser's `conflict` class, which is stricter than F5's text (see E15(a)).
  - The executor's stability counts (20/5) were below the directive's evaluator sizes; the judge re-ran at 30/10, green.
  - It did not re-run the executor's `generation = ? + 1` mutant; it ran an equivalent relaxed WHERE instead.

**Controller reproduction** (disposable copy of `a68aaf9b`, `-run '^TestOnboardingFreeze$/^F5$/^race$'`): control rc 0. The edit `stale := …` → `stale := false && (…)` gave rc 1 at `onboarding_freeze_test.go:411` ("F5/race loser: want … (refusal class "conflict"), got store: operator action conflicts with existing work"). With the stale check off, the loser reaches the keyed CAS, gets the unclassed zero-change conflict, and the class assertion catches it. Restore byte-identical (sha256 `6657f891…`), rerun rc 0.

**Amendment E15** (in the plan):
- (a) `OpenCredentials` sets `db.SetMaxOpenConns(1)` (`credentials.go:390`), so the two freeze transactions serialize. The race loser always fails at the Go stale check with a typed `conflict` and never reaches the CAS. `F5/ignore` and F4's direct drive witness the CAS zero-change path, so every freeze guard still has a witness. A future pool change would surface at `F5/race :411`. Treat that as the pool change, not a flake.
- (b) Re-measure: S2b″ is at 334 of 1,000. S2b8b stays at 199, projecting ≈533. No re-split.
- (c) Machine plan updated.

**Gate 3b:**
- PR #1070 opened at head `ff25d63e`. PR CI was run 50184548159, **4/4 green at attempt 1**, polled pinned to the full sha (`ALL GREEN for ff25d63e…`).
- Merged with `--match-head-commit ff25d63e…` at `MERGEABLE`/`CLEAN` → merge `4c85f72b3842f1c947eb1b024f572d2df65e235e`.
- Dev CI on the merge: run 50187072075 (`push`; its existence was confirmed before polling). **4/4 green at attempt 1** (`ALL GREEN for 4c85f72b…`). **LANDED.**

**Flakes recorded** (D-WORLD-109: logged here, a row only at the third instance): none this fire. PR CI and dev CI were each 4/4 green at attempt 1, and every local leg was rc 0.

**Ruled out:**
- That S2b8a3 needed a planner run or a re-split. E12's `S2b8a3` paragraph, E13(a) and the machine milestone fully specified it, and a2's 1.21× test factor projected ≈113, inside the cap.
- That `F5/race` exercises the keyed CAS. With one writable connection the loser always fails at the Go stale check, measured by the judge's `stale := false` kill and reproduced here at `:411`. The CAS zero-change path is `F5/ignore`'s job (E15(a)).
- That `F5/ignore`'s conflict could come from something other than the trigger. The same leaf drops the trigger and the same freeze then succeeds, and the judge's `SELECT 1` trigger mutant fails at `:443`.
- That the `F3/order` table entry changed another F3 leaf. It only adds `order` to two branches and returns early (judge fidelity check).

**Retro:**
- **A test-only checkpoint ran at 424 s against 1,135 s for a2.** The executor needed no production edits and only 4 mutants. The 2,400 s cap left ample headroom.
- **Ask which path a race test exercises, not just whether it races.** The single-connection pool makes `raceTwo("race", …)` deterministic on the Go precheck. That is fine because `F5/ignore` covers the CAS, but it is only visible from `credentials.go:390`. The directive's request to "state which path the loser takes" surfaced it, and E15(a) records it for S2b8b and any pool change.
- **The base-slot fence baseline caught nothing this time,** and that is the expected result after 550's `rg` → `grep` fix. It still ran first.

**Next:** row 269 S2b″ · S2b8b: F6 and E3(a) site coverage, which closes S2b″ with the full landing union. Planned at 199; re-measure first.
- Extend `TestOnboardingTransitionLaw/sites` and `/abort` as E6 says (V80–V81).
- Walk all production store Go files, and require exactly one draft INSERT, keyed sweep and keyed freeze.
- Copy `world-iter551/run-scratch/{outside-s2.sh,bounded.py,sketch_count.py,probe/}` forward and re-pin `BASE_SHA` (keep `OLDER_SHA` at the v13 `ffb2a018`).
- Add `named-s2b8b`: the named-s2b8a3 set plus the new transition-law families.
- Keep-marker: `world-iter551` (runner).

## 552 — 2026-12-18 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2b″ · S2b8b LANDED (PR #1072): F6 exact SQL writer census and E3(a) ABORT-vs-FAIL witness, 249 of 250, closes S2b″ at 583; judge Agent `sonnet` r1 FAIL 78 → r2 PASS 90; amendment E16 [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a sub-sprint S2b″ **closes at 583 of 1,000**, which completes S2b. `TestOnboardingTransitionLaw` now pins every writer of the onboarding table:
- **`sites`:** a parsed census of every production store Go file allows exactly three writers: the draft INSERT, the keyed expiry sweep and the keyed freeze. Each has its exact SQL, its exact state edges (true in the sketch law), and a top-level `id = ?` key on the table's sole primary key.
- **`abort`:** a two-row UPDATE with one legal and one illegal transition must leave both rows untouched inside the transaction. This is the only witness that tells the trigger's `RAISE(ABORT` from `RAISE(FAIL`.

No production file changed. Next is S2c, which needs a planner run.

**Pick.** Row 269 S2b″ · S2b8b. It was 551's **Next**, P1 in Mark's holiday reorder (#1040), and first in the 2026-12-15 directive order.

- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 0 OPEN (`mission_decisions.sh --check`: valid, 134 rows).
- **Gate 0:**
  - Stamped first. `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 holds 1 allowlisted directive, already processed (id `IC_kwDOThhN288AAAABzJjpCg`). 0 are new.
  - Step 6a: rc 0, 0 crash notices and 0 transcript notices since the watermark. The read is single-watermark (DEGRADED), because the #845 file is absent, as at 543–551.
  - Inbox: `-inbox mission-world` unread printed "No messages found".
  - Skill: the resolved symlink equals origin on SKILL.md and all 13 resource files (per-file `cmp`). The driver checkout is 28 commits behind its own origin, but no skill file differs.
  - Not a rotation week.
- **Gate 1:**
  - Local dev was 19 behind and was fast-forwarded (untracked files only). origin/dev = `472fddeb` (551's record merge #1071).
  - Dev CI on `472fddeb`: `check-runs` total 4, all success.
  - Open PRs from the account: #1028 and #1027 (attended website branches). Neither touches `host/store`.
- **Orphan traces:** none. No `world-iter552` state existed before this fire, and no branch or PR names S2b8b.
- **Re-measure before routing:** S2b″ stood at 334, and S2b8b's 199 (cap 250) projected ≈533. No re-split. The machine milestone's `required_families` lacked E13's `TestOnboardingFreeze/F3/order` (41, not 42). The directive and the runner both demanded it, and E16(c) adds it to the plan.

**Routing evidence:**
- **Bases.**
  - Gate 1 base `472fddebe3b29f89a75c22af2225a3e88b57d29f`@2026-12-18T01:07:28Z, unchanged at the exec slot acquire (`snap` = `last gate1`).
  - Gate 3b targets: PR head `a29ff4d0f338b2dbab8aeefb1182cca46199f59f`, then merge `9b4e0327289c8a1f60d939a975d94481d8650558`.
  - Gate 4 base=9b4e0327289c8a1f60d939a975d94481d8650558@2026-12-18T02:23:33Z.
- **Resolver (driver env):** executor `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`. `MISSION_OVER_RATION` is empty. No designer or planner was due: design r2, the S2b plan, E6's and E12's S2b8b paragraphs and the machine milestone `S2b8b` already exist.
- **Directive gate baseline (false-green (4)):** the S2b8b executor fence ran on the base slot at `472fddeb` before the directive was sent. 69 of 70 gates were rc 0. The one red was the `TestOnboardingTransitionLaw` 2-child identity check, which is expected at base.
- **Executor:** codex `gpt-6.2-sol` through `mission_scoped_run.sh codex-role`, `--sandbox workspace-write`, from the exec slot on `sprint/world-iter552-row269-s2b8b`. Probe rc 0 (`ok`).
  - Run 1: rc 0, 606 s, `STATUS: DONE`, 120,258 tokens (`directive-run1.md`).
  - Run 2 (judge-r1 fix): rc 0, 408 s, `STATUS: DONE`, 80,570 tokens (`directive-run2.md`).
  - Wrapper cap 2,400 s.
- **Evaluator:** the Agent tool (`subagent_type general-purpose`, `model sonnet`, foreground). Each prompt started with `MISSION-ROLE: evaluator`.
  - r1: slot `judge-1` at `6d711734`, 305 s, 13 tool uses, 67,998 tokens.
  - r2: fresh slot `judge-2` at `2f9d44c2`, 142 s, 11 tool uses, 49,663 tokens.
- **Token use:** controller `claude-opus-5-5`: tok not reported. Executor `codex:gpt-6.2-sol`: 200,828 (120,258 + 80,570). Evaluator Agent `sonnet`: 117,661 (67,998 + 49,663).
- **Metered:** $0 of the $5 budget.
- **Operator's standing request met.** The executor resolved to a codex pin and ran through the codex recipe, as the routing table says. The evaluator resolved to `agent-tool sonnet` and was spawned with the Agent tool, in both rounds. OpenAI generated; Anthropic `claude-sonnet-5-5` judged, in a fresh context and its own worktree each round. No role failed to spawn. No designer or planner was due (the routing table routes "plan exists" straight to the executor).

**What landed (PR #1072; commits `6d711734` test r1, `2f9d44c2` test r2, `a29ff4d0` plan E16; merge `9b4e0327289c8a1f60d939a975d94481d8650558`):**
- **S2b8b test (executor), 249 of 250 (+249/−0), `host/store/onboarding_transition_drift_test.go` only:**
  - **`sites`:**
    - The census unquotes every string literal in non-test `host/store/*.go`, covering package and local `const`/`var` and bodies. It joins `+` concatenations and parenthesised parts and resolves simple constant references. An unresolved identifier becomes `<dynamic>`.
    - It classifies `onboarding_actions` DML: INSERT [OR], UPDATE [OR], REPLACE, DELETE and UPSERT.
    - It requires exactly the three expected normalised texts: `onboarding_actions.go:170` INSERT → `draft`; `:88` sweep `{draft, requested, confirmed}` → `expired`; `onboarding_freeze.go:111` freeze `{draft}` → `requested`. Each edge must be `true` in the parsed sketch law.
    - Each UPDATE must have `id = ?` as a top-level AND conjunct, with every conjunct a simple comparison or `state IN` list.
    - `pragma_table_info` must report `id` as the sole primary key.
  - **`abort`:**
    - Per orientation (`legal=a`, `legal=b`), two fresh drafts and one CASE UPDATE naming `state` for both rows: one legal `draft → expired` with `terminal_at`, the other the forbidden `draft → draft` self-loop.
    - Requires the exact 1811 error, then `reflect.DeepEqual` full-row snapshots of both rows inside the transaction before rollback.
  - The pair loop, its fixture and the `executions != 200` guard are unchanged. The early return is limited to the three exact anchored witness filters (round 2).
  - Plan 199; actual 1.25×.
- **Plan E16 (controller):** the S2b8b result and E16 are in the sprint plan. The machine milestone `S2b8b` records what landed and gains `TestOnboardingFreeze/F3/order`, and `.controller_amendments[]` gains E16.

**Executor gates (in the sandbox; claims):**
- The full S2b8b `executor_fence` passed: the TransitionLaw 2-child and Freeze 42-family JSON identities, and the `-v` TransitionLaw run with 203 PASS lines and "200 transition pairs executed".
- Stability passed at `-count=20` and `-race -count=3` on the anchored witnesses.
- The whole store, approval and lawratchet packages, `-race ^TestOnboarding` and the caller gate all passed.
- Mutants:
  - Round 1, 8 of 8 killed: F6-stray const (`:236`), SET `'failed'` (`:247`), `id <> ?` (`:233`), `RAISE(FAIL,` (`:388`, `legal=a`; the base suite alone stays green), sweep `OR 1=1` (`:233`), REPLACE const (`:236`), DELETE split across `+` (`:236`), INSERT `'requested'` (`:247`).
  - Round 2: G1 kinds loop emptied (`:144`), G2 `executions++` deleted (`:143`), G3 the pair closure returning early (`:145`), all on the full parent run. The four plan-named kills were re-run.

**Judge r1 (Agent `sonnet`): FAIL 78, 1 blocking** (fidelity 17, gates 20, mutation 19, size 9, safety 13).
- BLOCKING: round 1's `if executions == 0 && ranWitness { return }` let a full parent run that executed zero sketch pairs pass. `sites` and `abort` always set `ranWitness`. Its m12 (`executions++` deleted) and m13 (kinds loop emptied) were rc 0 at `6d711734`, and m13 failed at base.
- It confirmed the plan-named F6 and `RAISE(FAIL,` kills and 15 of its own. It found two NON-BLOCKING survivors: runtime-computed SQL (a `var` table name, or `fmt.Sprintf` with `%s` for the table), which it judged out of scope for a static census.
- **Controller reproduction** (disposable archives, `-run '^TestOnboardingTransitionLaw$'`): m13 rc 0 at `6d711734`; at `472fddeb`, FAIL `executed 0 transition pairs, want 200`.

**Judge r2 (Agent `sonnet`, fresh slot): PASS 90, 0 blocking** (fidelity 23, gates 20, mutation 23, size 10, safety 14).
- r1's finding is CLOSED. m12, m13 and its own early-return mutant fail on both the full and the unanchored parent runs, and the three anchored witness runs are green.
- The F6 and `RAISE(FAIL,` kills were re-run.
- Its reread-after-rollback mutant survives by construction: rollback erases a FAIL prefix, which is why the test rereads inside the transaction.
- NON-BLOCKING: the anchored-filter allowlist is exact-match, so an unanchored `/sites` run must also execute 200 pairs.
- **Controller reproduction** (archive of `2f9d44c2`): control rc 0, m13 rc 1 at `:144` ("executed 0 transition pairs, want 200"), restore byte-identical, rerun rc 0.

**Controller legs (outside the sandbox):**
- **Runner.** `world-iter552/run-scratch/outside-s2.sh`, re-pinned to `472fddeb` (`OLDER_SHA` kept at the v13 `ffb2a018`), with a new leg `named-s2b8b`: the named-s2b8a3 set plus `TestOnboardingTransitionLaw/sites` and `/abort`.
- **At `2f9d44c2`, all 38 leg lines rc 0** (the full S2b8b `commit_fence`):
  - `named-s2b8b`: store 343 PASS, every queue, capacity, freeze and transition family present, sketch 186.
  - `race` 320, `broker-guard` 41, `verifygate` (222 s), `daemon`, `cmdworldd`, `older-reader` (its own M5 sensitivity mutant killed, as designed), and `all`: the full `go test ./...`, 52 packages ok, 521 s, load 4–7.
- A first union at `6d711734` was stopped after 33 of its legs (all rc 0, through `authority`) once r1 failed. The test file then changed, and the whole union was re-run at `2f9d44c2`.
- **Base negative control (base slot at `472fddeb`):** `named-s2b8b` families rc 3, with exactly `/sites` and `/abort` absent (store 341 PASS).

**Amendment E16** (in the plan):
- (a) `checkOnboardingWriters` is now the `onboarding_actions` site gate. Every later writer extends its expected set in the same run, and onboarding DML stays literal; runtime-built SQL is invisible to the census.
- (b) Mutation and stability legs use the full parent or one of the three exact anchored filters.
- (c) Machine plan updated, with `F3/order` added. S2b″ closes at 583 of 1,000. S2c needs a planner run.

**Gate 3b:** PR #1072 CI 4/4 green at attempt 1 (run 50206453189, head `a29ff4d0`). Dev CI on the merge `9b4e0327` (run 50208965913) was red at attempt 1 in `go race gate` only (the `host/swarm` flake below). The change is test-only in `host/store`, and `host/store` passed in that same job (238.5 s). `gh run rerun --failed` → attempt 2 **4/4 green** (race-gate job 154858457287). LANDED.

**Flakes recorded** (D-WORLD-109: logged here, a row only at the third instance): `host/swarm` `TestSwarmFailClosedRevocationOnWorkerErrorAndCancel/context_cancel_sends_session/cancel_and_still_revokes_child_token`, "expected session/cancel notification to be sent on ctx cancel" (`swarm_test.go:773`), dev race gate attempt 1 on `9b4e0327`. **Instance 2** (instance 1: `648ea744`, run 49463580724, logged with a local 7-of-3,000 reproduction under `-race -cpu=1,2` and the mock-read-loop race mechanism). It is not filed; it becomes a row at instance 3. The two `WARNING: DATA RACE` lines in that job are the race gate's own known-positive control (`racecontrol/main.go`), not a finding.

**Ruled out:**
- That S2b8b needed a planner run or a re-split. E6's and E12's S2b8b paragraphs and the machine milestone specified it, and 199 projected inside the cap.
- That round 1's test only added witnesses. Its early return weakened the existing 200-pair guard. The judge caught this; the controller had seen the change in the executor report and left it to the judge rather than pre-empting it.
- That the existing 200-pair loop already distinguished `RAISE(ABORT` from `RAISE(FAIL`. The executor and both judges measured that the base suite is green under the FAIL mutant; only the new `abort` child kills it, in the `legal=a` orientation.
- That rereading the rows after rollback would witness E3(a). A rollback erases a FAIL prefix, so the reread must happen inside the transaction (judge r2's survivor).

**Retro:**
- **Instruct the executor not to touch an existing guard's semantics.** The directive said "keep the existing 200 sketch-pair subtests and the `executions != 200` check exactly as they are". The executor kept the text but added a bypass in front of it, to make anchored witness runs green. Next time, say that anchored-run compatibility must not relax any full-run assertion, and name the mutant that would prove it (an emptied loop on the full parent).
- **A test at the hard cap leaves no room for a fix.** Round 1 landed at exactly 250. The round-2 fix had to be net-negative (+4/−5), which it was. A plan of 199 with a 1.25× outcome is in line with S2b2's 1.6× on the same file.
- **Stopping a superseded union saved a full re-run's overlap.** Its partial greens are recorded as interim only.

**Next:** row 269 Phase 2a **S2c** (confirmation CAS with counter advance, replay, claim and `judge_onboarding`; the S2 plan lists it at ~1,030 lines and "planned separately"). It needs a **planner** run (`codex:gpt-6.3-astra` per `derive-planner-lane.sh`) against design r2 and the S2/S2b plans, carrying E16(a)'s site-gate obligation and E14's first-production-caller rule. Holiday reorder P1 names S2b2–S2e before row 273 S2h. Keep-marker: `world-iter552` (runner).

## 553 — 2026-12-18 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2c sprint plan LANDED (PR #1074): confirmation, replay, runner claim and `judge_onboarding` in 9 checkpoints, S2c 1,105 of 1,150 + S2c′ 568 of 1,000; planner codex `gpt-6.3-astra` two rounds (migration 15 removed); judge Agent `sonnet` r1 PASS 84 → r2 PASS 92, 0 blocking; amendment E1 [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a now has its S2c plan. That plan covers the confirmation CAS with the passkey counter in one transaction, replay without a second counter advance or claim, the runner claim by owner and generation, cancellation before claim, the read-only authority judges and O04's races. Its first checkpoint, S2c1, is executor-ready.

**Pick.** Row 269 S2c planner run. It was 552's **Next**, P1 in Mark's holiday reorder (#1040), and first in the 2026-12-15 directive order (row 269 S2b → row 273 S2h → 308 → 300). S2b closed at 552.

- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 0 OPEN (`mission_decisions.sh --check`: valid, 134 rows).
- **Gate 0:**
  - Stamped first. `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 holds 1 allowlisted directive, already processed (id `IC_kwDOThhN288AAAABzJjpCg`). 0 are new.
  - Step 6a: rc 0, 0 crash notices and 0 transcript notices since the watermark. The read is single-watermark (DEGRADED), because the #845 file is absent, as at 543–552.
  - Inbox: `-inbox mission-world` unread printed "No messages found".
  - Skill: the resolved symlink equals origin on SKILL.md and all 13 resource files (per-file `cmp`). The driver checkout is 28 commits behind its own origin, but no skill file differs.
  - Not a rotation week (#1002 created 2026-12-14T07:02Z, 39 comments).
- **Gate 1:**
  - Local dev == origin/dev = `e55832dc` (552's record merge #1073).
  - Dev CI on `e55832dc`: run 50216096127, 4 check-runs, success.
  - Open PRs from the account: #1028 and #1027 (attended website branches). Neither touches `design_docs/planned` or `host/`.
- **Orphan traces:** none. No `world-iter553` state existed before this fire, and no branch or PR names S2c.
- **Re-measure before routing:** `git log origin/dev --grep S2c` shows only row 273's unrelated S2c1/S2c2. No S2c plan file existed for row 269.

**Routing evidence:**
- **Bases.**
  - Gate 1 base `e55832dc1c7946dd3b511199de5bf6a116943e6a`@2026-12-18T03:21:29Z. Plan slot `plan-1` detached at it.
  - Gate 3b targets: PR head `1321059cfab28ae8c73d30844430de88f016fd46`, then merge `7247ee99c176b7606c84f9485dde410621f13c26`.
  - Gate 4 base=7247ee99c176b7606c84f9485dde410621f13c26@2026-12-18T04:37:18Z.
- **Resolver (driver env):**
  - planner: `derive-planner-lane.sh` → `codex:gpt-6.3-astra declared:planner-lane-default-pin`, and `resolve-role-spawn.sh planner` → `recipe codex:gpt-6.3-astra declared:planner-lane-default-pin`;
  - evaluator: `agent-tool sonnet declared:alias-pin`.
  - `MISSION_OVER_RATION` is empty. No designer was due (design r2 is landed). No executor was due, because this iteration plans.
- **Planner:** codex `gpt-6.3-astra` through `mission_scoped_run.sh codex-role`, `--sandbox workspace-write`, `--add-dir` GOCACHE and GOMODCACHE, stdin closed, directive asserted ≥200 B, cap 1,800 s. Probe rc 0 (`ok`).
  - Round 1: rc 0, 1,652 s, `STATUS: DONE`, 404,651 tokens (`ctl-scratch/planner-directive.md`).
  - Round 2: rc 0, 621 s, `STATUS: DONE`, 156,803 tokens (`ctl-scratch/planner-directive-r2.md`), in the same slot over its round-1 output.
- **Evaluator:** the Agent tool (`subagent_type general-purpose`, `model sonnet`, foreground). Each prompt started with `MISSION-ROLE: evaluator`, and each directive was in a file.
  - r1: slot `judge-1` at `38a1cfb8`, 238 s, 26 tool uses, 110,300 tokens.
  - r2: fresh slot `judge-2` at `7fe4aa98`, 282 s, 32 tool uses, 122,101 tokens.
- **Token use:** controller `claude-opus-5-5`: tok not reported. Planner `codex:gpt-6.3-astra`: 561,454 (404,651 + 156,803). Evaluator Agent `sonnet`: 232,401 (110,300 + 122,101).
- **Metered:** $0 of the $5 budget.
- **Operator's standing request met.** The planner resolved to a codex pin and ran through the codex recipe, as the routing table says; the Agent tool is not a valid path for it. The evaluator resolved to `agent-tool sonnet` and was spawned with the Agent tool, in both rounds. OpenAI generated; Anthropic `claude-sonnet-5-5` judged, in a fresh context and its own worktree each round. No role failed to spawn.

**What landed (PR #1074; commits `38a1cfb8` plan r1, `7fe4aa98` plan r2, `1321059c` judges + E1; merge `7247ee99c176b7606c84f9485dde410621f13c26`):**
- **`w-ui-profile-propose-and-presets-s2c-sprint-plan.md` + `sprint_w-ui-profile-propose-and-presets-s2c.json` (new), and one sentence in the S2 plan's outline.**
- **Measured cost.** First-parent numstat of 13 S2b merges (`011f0973` … `9b4e0327`, excluding `design_docs/`): production 517 → 489 (0.946×), tests 1,619 → 2,306 (1.424×), race-bearing 2.28× at the high observation. Budgeted at 1.05× / 1.5× / 2.3×. The S2 outline's 1,030 is superseded.
- **Allocation (round 2):**

  | Run | Scope | Lines (prod/test) |
  |---|---|---|
  | S2c1 | transactional enrollment lookup + UV fixture | 194 (47/147) |
  | S2c2 | proof, file, assertion binding, counter consumption | 205 (61/144) |
  | S2c3 | private confirmation UPDATE + site replay (writers 3 → 4) | 130 (28/102) |
  | S2c4 | public atomic confirmation, rollback, status replay | 222 (69/153) |
  | S2c5 | transactional heartbeat | 143 (32/111) |
  | S2c6 | owner/revision claim, confirmed expiry (writers → 5) | 211 (58/153) |
  | S2c′ · S2c7 | cancellation before claim (writers → 6) | 153 (30/123) |
  | S2c′ · S2c8 | read-only authority judges, domain separation | 221 (62/159) |
  | S2c′ · S2c9 | O04 contention, double taps, lost replies (raced) | 194 (0/194) |

  The totals are S2c 1,105 of 1,150 and S2c′ 568 of 1,000 (a new sub-sprint), 1,673 in all. Credentials stay at v14. `no-onboarding-caller` forbids daemon, HTTP, CLI and runner callers, and allows only the specified internal proof and judge calls.
- **Trials (planner, in-sandbox, reference-only):** round 1's S2c1 (evidence columns) measured 162 lines, 18 children and 25 mutants killed. It is superseded. Round 2's S2c1 measured 187 lines (44/143), 8 children, 13/13 focused mutants killed, and 200 transition pairs with three writers.

**Judge r1 (Agent `sonnet`): PASS 84, 0 blocking, 6 non-blocking** (fidelity 22, premises 14, executability 23, budget 14, safety 11).
- It reproduced the round-1 trial and killed 20 of 20 S2c1 mutants. It recomputed five measured-cost rows and the allocation.
- **N1:** round 1's plan decision 1 added a **credentials migration 15** with `credential_id`, `sign_count` and `claimed_at` (≈364 lines over two runs). The judge's verdict was "needs-design-amendment". Design r2 has none of those columns, and the stored assertion already carries the credential and counter.
- N2: the S2c11 mutant does not compile. N3: S2c9 relied on a wrong-error kill. N4: readiness is a single string (an S3 question). N5: the legacy arms are moot. N6: pin approximate cites.
- **Controller reproduction of N1:**
  - `operator_actions` carries no such columns, and `operator_cas.go:91-100` derives both from `signed.PasskeyUse()` at confirm time.
  - Design §3.3's receipt lists "confirmation time" and no claim time or credential.
  - `git tag --contains b9bb9282` is empty (v14 unreleased).
- **Disposition:** follow the design's single migration (§2.2.2). This is design fidelity, not a design change, so it did not need Mark. The planner re-planned in round 2.

**Judge r2 (Agent `sonnet`, fresh slot): PASS 92, 0 blocking, 5 non-blocking** (fidelity 23, premises 18, executability 24, budget 13, safety 14).
- `SCHEMA_V14_SUFFICIENT: yes` for every confirmation, replay, claim, cancel and receipt arm. There are no dangling `ob_*`, `schema 15` or `claimed_at` references.
- r1's N2–N6 are closed.
- Mutants: 10/10 S2c1 table mutants plus 3 of its own killed. Ten later H mutants were applied and killed, including the N2 fix and the `passkey_assert.go:105` W14 edit.
- It recomputed six measured-cost rows, every `ceil` product and the cumulative column. The JSON keys and `file_budgets` match.
- Non-blocking: S2c5's H rows are killed by HEAD tests, not by the new function; S2c4 is test-dense; the S2 outline still shows 1,030; S2c1's three `Approver{}` return sites need line cites; `semantic_share.sh` needs a git tree.
- **Controller reproduction** (copy of the round-2 trial): control `go test -run '^TestOnboardingEnrollment$' ./host/store` rc 0. Mutant `errors.Is(err, sql.ErrNoRows) && false` (`onboarding_proof.go:29`) rc 1 in `/unknown` at `:121`.

**Amendment E1** (in the plan and `.controller_amendments[]`):
- (a) S2c5's `operator_runner.go:25-28` H rows are HEAD controls. The new `onboardingRunner`'s witnesses are its owner, wildcard and call-site edits.
- (b) A pre-authorised S2c4 split between the confirm-replay/status children and the rollback/split children.
- (c) S2c′ is a new 1,000-cap sub-sprint.
- (d) S2c1's three return sites are pinned by line.
- (e) Fences run from a git tree.
- (f) Before S2c1 routes, the controller adds the `named-s2c1` runner leg with a positive control and a base negative control.

**Gate 3b:** PR #1074 CI 4/4 green at attempt 1 (run 50223465024, head `1321059c`); `mergeable` MERGEABLE/CLEAN on that head, merged with `--match-head-commit`. Dev CI on the merge `7247ee99` (run 50226006401) 4/4 green at attempt 1. Docs-only change; no flake this fire. LANDED.

**Ruled out:**
- That S2c needs a credentials migration. Round 1's evidence columns are denormalised copies of what the stored assertion and v14's `confirmed_at` already hold. V4 runs the same confirm/claim pattern without them.
- That the S2 outline's 1,030 was a usable estimate. Measured S2b test cost is 1.42× its plans, and the honest projection is 1,673 after the migration was removed (2,037 with it).
- That landing round 1 with a bound amendment would do. Its decision 1 and two whole checkpoints depended on the columns, so the next fire would have had to re-plan anyway. A same-fire round 2 cost 621 s.

**Retro:**
- **Tell the planner the design's schema budget.** The directive asked it to flag a missing column "plainly", and it did so by planning a migration. Next time, say that a new column or migration is a design change: report it, do not plan it. Round 2's directive did exactly that.
- **A plan judge found more than a build judge could.** Round 1's migration was well-built: 20 of 20 mutants were killed and every row was literal. Only the question "does the design have this?" exposed it. Keep fidelity first in the plan-judge rubric.
- **A round-2 plan in the same slot works.** Reusing `plan-1` with the round-1 files in place gave the planner its own diff to revise. The dirty-slot guard had to be dropped from the run script for that round only.

**Next:** row 269 **S2c1** executor (`TestOnboardingEnrollment`: transactional enrollment lookup and UV fixture, 194 planned, trialled 187; codex `gpt-6.2-sol`). Before it routes, add the `named-s2c1` leg to `world-iter552/run-scratch/outside-s2.sh` (E1(f): the `named-s2b8b` set plus `TestOnboardingEnrollment` and its eight children), re-pin `BASE_SHA`, and keep `OLDER_SHA` at the v13 `ffb2a018`. Run S2c1's executor fence on a base slot before the directive goes out. Keep-markers: `world-iter552` (runner) and `world-iter553` (plan trials, judge reports).

## 554 — 2026-12-18 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2c · S2c1 LANDED (PR #1076): transactional enrollment lookup + reusable UV proof rig, 202 of 250 (S2c 202 of 1,150); executor codex `gpt-6.2-sol`; judge Agent `sonnet` r1 PASS 92, 0 blocking; `named-s2c1` runner leg (E1(f)); amendment E2 [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a S2c has its first checkpoint. `onboardingApprover` reads the enrolled passkey named by an assertion on the caller's transaction, and `onboardingProofRig` gives S2c2–S2c9 a frozen draft, two real keys and a UV assertion.

**Pick.** Row 269 S2c1 executor. It was 553's **Next**, P1 in Mark's holiday reorder (#1040), and first in the 2026-12-15 directive order.

- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 0 OPEN (`mission_decisions.sh --check`: valid, 134 rows; `--open` empty).
- **Gate 0:**
  - Stamped first. `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 holds 1 allowlisted directive, already processed (id `IC_kwDOThhN288AAAABzJjpCg`). 0 are new.
  - Step 6a: rc 0, 0 crash notices and 0 transcript notices since the watermark (single-watermark DEGRADED read, as at 543–553).
  - Inbox: `--inbox mission-world` unread printed "No messages found".
  - Skill: the resolved symlink equals origin on SKILL.md and all 13 resource files (per-file `cmp`). The driver checkout is 28 commits behind its own origin, but no skill file differs.
  - Not a rotation week (#1002, week of 2026-12-14).
- **Gate 1:** local dev == origin/dev = `84990836` (553's record merge #1075). Dev CI on it was pending at Gate 1 (4 check-runs, none red). Open PRs from the account: #1028 and #1027 (attended website branches), neither touching `host/` or the plan.
- **Orphan traces:** none. No `world-iter554` state existed before this fire, and no branch or PR named S2c1 for row 269 (`git log origin/dev --grep S2c1` shows only row 273's unrelated S2c1).
- **Re-measure before routing:**
  - Every non-`design_docs/` path at `84990836` equals both the plan base `e55832dc` and 552's fenced tip `2f9d44c2` (`git diff --quiet … -- . ':!design_docs'` rc 0, both pairs). So 552's full-union run (`legs2`, every leg rc 0, including `all`) is the base reading for U.
  - The plan's HEAD cites (passkey_json.go:15/17/77, cose.go:22/91, passkeys.go:150/152/166–178, approvers.go:47, operator_actions.go:15, onboarding_freeze_test.go:28, mint_requests_test.go:175, onboarding_migration_test.go:200, approvaltest/passkey.go:30, onboarding_action.go:367, judge_verb.go:52–58) all hold at `84990836`.

**Routing evidence:**
- **Bases.**
  - Gate 1 base `849908367ee9d356f330a6a926df2578bc8df9e4`@2026-12-18T05:21:34Z. Exec slot `exec-1` on branch `sprint/world-iter554-row269-s2c1` and base slot `base-1` both at it.
  - Gate 3b targets: PR head `edaccaa7cc4e0815fab4539d0780ed2c73d4ba58`, then merge `081af9178855807ff679c2268eac1321fd2b0938`.
  - Gate 4 base=081af9178855807ff679c2268eac1321fd2b0938@2026-12-18T05:57:54Z.
- **Resolver (driver env):**
  - executor: `resolve-role-spawn.sh executor` → `recipe codex:gpt-6.2-sol declared:provider-pin`;
  - evaluator: `agent-tool sonnet declared:alias-pin`.
  - `MISSION_OVER_RATION` is empty. No designer or planner was due (the S2c plan landed at 553).
- **Executor:** codex `gpt-6.2-sol` through `mission_scoped_run.sh codex-role`, `--sandbox workspace-write`, `--add-dir` GOCACHE, GOMODCACHE and the exec-scratch, stdin closed, directive asserted ≥200 B (`exec-scratch/directive-run1.md`, 14,742 B), cap 1,800 s. Probe rc 0 (`ok`). Run: rc 0, 590 s, `STATUS: DONE`.
- **Evaluator:** the Agent tool (`subagent_type general-purpose`, `model sonnet`, foreground), prompt starting `MISSION-ROLE: evaluator`, directive in `judge-scratch/directive-r1.md`. Slot `judge-1` detached at `3a739164`. 152 s, 11 tool uses.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `codex:gpt-6.2-sol` (129,189 tok) · evaluator Agent `sonnet` (71,415 tok).
- **Metered:** $0 of the $5 budget.
- **Operator's standing request met.** The executor resolved to a codex pin and ran through the codex recipe, as the routing table says. The Agent tool is not a valid path for that role. The evaluator resolved to `agent-tool sonnet` and was spawned with the Agent tool. OpenAI generated and Anthropic `claude-sonnet-5-5` judged, in a fresh context and its own worktree. No role failed to spawn.

**What landed (PR #1076; commits `3a739164` code, `edaccaa7` plan note; merge `081af9178855807ff679c2268eac1321fd2b0938`):**
- **`host/store/onboarding_proof.go` (+42):** unexported `onboardingApprover(ctx, tx, raw)`.
  - It caps the size before parsing and runs one joined SELECT by raw credential ID on the tx.
  - Only `sql.ErrNoRows` becomes `ErrApproverUnknown`. Parse (`:19`), scan (`:33`) and stored-key (`:37`) errors return a zero approver.
  - It maps facts exactly as `judge_verb.go` does, and returns revocation for S2c2's law to judge. There is no export, no caller and no DML.
- **`host/store/onboarding_proof_test.go` (+160):**
  - `onboardingProofRig`: request at 1000, freeze at 1001 (E14), generation 2, expiry 1600, two EdDSA keys (seeds 61/62) and a UV assertion.
  - `TestOnboardingEnrollment` with eight children: profile-propose, preset-create, max, over, parse, unknown, query and key.
- **Plan:** "S2c1 result, judge r1 and amendment E2" and JSON `.controller_amendments[]` E2.
- **Size:** 202 of 250. The plan was 194 (production 5 under, tests 13 over), and S2c now stands at 202 of 1,150.
- **Executor evidence (claims, then checked):** it reported 18 of 18 mutants killed on their named children: the 13 table edits, both context-root probes, `executions++` (`:144`, 0 of 200) and two of its own (`EnrolledAt`, `SignCount`). All 30 executor-fence roots passed, and count=20 plus race count=3 were stable.

**Runner (amendment E1(f)):**
- `world-iter554/run-scratch/outside-s2.sh` (sha256 `6a63f56c…`) is 552's runner re-pinned to `84990836`, with `S` set to the iter554 scratch.
- It adds a `named-s2c1` leg: the `named-s2b8b` set plus `TestOnboardingEnrollment` and its eight children.
- `families()` now covers `named-s2c*`, TOUCHED adds both new files, and `race` names `TestOnboardingEnrollment`.
- **Base negative control** (`base-1` at `84990836`): `named-s2c1-store` rc 3, with exactly the nine S2c1 names missing. `named-s2b8b` passed on the same tree, with 343 store passes.
- **Commit fence** at `3a739164` (`legs1`): Gc plus `verify_ail`, `broker-guard` and `build`. All 30 legs were rc 0. `named-s2c1-store` had 352 passes, race 329 and broker-guard 41. Build-pair and no-onboarding-caller were green, and the sketch count was 186 of 186.

**Judge r1 (Agent `sonnet`): PASS 92, 0 blocking, 3 non-blocking** (fidelity 23, gates 20, mutation 23, size 13, safety 13).
- It re-ran all 12 plan-named kills, taking the edit text from the plan, each on its named child.
- Of its own 20 mutants, 15 were killed: field swaps, a decoy-returning join, `revoked_at IS NULL`, injected UPDATE/INSERT (killed by `total_changes` 6→8 and 6→7), and every error collapsed to `ErrApproverUnknown`. Three did not compile. Two survived: `ORDER BY` (equivalent, since `credential_id` is unique) and the self-dump.
- **N1:** the before/after `dump` is compared after the deferred rollback, so it cannot see a write. `total_changes()` is the only no-write witness.
- **N2:** the 8-line overrun is within the cap.
- **N3:** `BackupEligible` and `AAGUID` are witnessed only at default values. That matches the `judge_verb.go` mirror, and later checkpoints own the law.
- **Controller reproduction** (fresh copy of `3a739164`, `ctl-scratch/repro_n1.sh`): control rc 0. Self-dump mutant rc 0 with 0 FAIL, so N1 is confirmed. The judge's `AND a.revoked_at IS NULL` mutant gave rc 1 at `onboarding_proof_test.go:129`. Restored copy rc 0.
- **Disposition — amendment E2:**
  - (a) From S2c2 on, a dump compared after rollback is a rollback-integrity check, not a no-write witness. Every no-write claim cites `total_changes()` on the same connection or an in-tx reread.
  - (b) S2c2 routes against S2c's remaining 948.
  - No code change: the plan required the dump, and the real witness (`total_changes`) is present and kills DML.

**Gate 3b:** PR #1076 CI 4/4 green at attempt 1 (run 50233838438, head `edaccaa7`); `mergeable` MERGEABLE/CLEAN on that head, merged with `--match-head-commit` → `081af917`. Dev CI on the merge (run 50236172908): **attempt 1** 3/4 — race job failed `cmd/ailang-worldd` `TestApproveBySignatureRefusalsBeforeAnyEffect/v4-store` (`approve_sig_test.go:234` "store: put mint request: begin: context deadline exceeded", first recorded instance) and row 266's `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision` (`episode_finish_surface_rig_test.go:393` "retry POST: 500"); **attempt 2** 3/4 — race job failed `host/daemon` `TestDaemonBindsExecLongAndShutsItDown/shutdown` (`workspace_exec_long_test.go:68` "Status:abandoned", row 145's recorded flake) while `cmd/ailang-worldd` passed; **attempt 3 4/4 green**. The two `WARNING: DATA RACE` lines in each attempt are the gate's own known-positive control. The merge tree equals the PR head tree (`def0688a`), and `host/store` passed in every attempt. LANDED.

**Ruled out:**
- That U had to be re-run on the base. The base's code is byte-identical to 552's fenced tip, where every U leg (including `all`) was rc 0 on 2026-12-18. The commit fence used Gc plus three cheap U legs, and CI runs `go test ./...` on both the PR and the merge.
- That the executor's 18/18 kills could be taken as the judge's. The judge drew every plan-named edit from the plan text, and the controller reproduced one judge kill and one judge survivor in a fresh copy.
- That S2c1 caused the dev race reds. The merge tree equals the PR head's tree (`def0688a`), and that head's race gate passed. `host/store` passed in all three attempts (219 s, 154 s, then green). Each attempt failed a different test in a package the diff does not touch.
- That E1(f)'s negative control needed a second slot run per child. The base run names all nine missing names in a single leg, and the positive `named-s2b8b` on the same tree shows the instrument is live.

**Retro:**
- **A raw dump after rollback is a placebo witness.** The plan asked for it as a "no writes" check, but a deferred rollback erases exactly what it would catch. The judge found this in 152 s. E2(a) makes the planner and executor say which instrument witnesses "no writes".
- **The E1(f) leg was a mechanical clone.** Copying `named-s2b8b` and adding nine names kept the controller step to one scripted edit, with an assertion on the name count (9). The first draft's assertion said 10 and failed loudly before anything ran — the guard worked.
- **The dev race job needed three attempts for one merge, with a different flake each time.** The three were row 266's `TestFinishConfirm…` (a new line, `:393`), a first-recorded `TestApproveBySignatureRefusalsBeforeAnyEffect/v4-store` deadline, and row 145's daemon `shutdown`. All are in `cmd/ailang-worldd` or `host/daemon`. That cost about 35 minutes of re-runs on a 202-line store change. Rows 259 and 266 are ranked below the release rows, and this is the evidence for Mark's ranking ask on them.
- **Byte-identity reuse saved a full U base run.** `git diff --quiet <tip> <base> -- . ':!design_docs'` is a cheap, exact test for whether a previous fence still describes the base.

**Next:** row 269 **S2c2** executor (`TestOnboardingConsumption`: verify and consume on tx, `onboarding_proof.go` +61 and `onboarding_proof_test.go` +144, 205 planned; codex `gpt-6.2-sol`). Before it routes, add the `named-s2c2` leg to `world-iter554/run-scratch/outside-s2.sh` (clone `named-s2c1`, add `TestOnboardingConsumption` and its children from the JSON `required_families`). Extend `no-onboarding-caller` to allow exactly one call each to `decodeOnboardingFreeze` and `matchOnboardingFreeze` in `onboarding_proof.go`, per the plan's runner-edit bullet. Run a base negative control, and apply E2(a) in the directive. Keep-markers: `world-iter552` (old runner), `world-iter553` (plan trials, judge reports) and `world-iter554` (current runner, S2c1 evidence).

## 555 — 2026-12-18 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2c · S2c2 LANDED (PR #1078): verify and consume on tx, 250 of 250 (S2c 452 of 1,150); executor codex `gpt-6.2-sol`; judge Agent `sonnet` r1 PASS 90, 0 blocking, its one survivor refuted; `named-s2c2` runner leg; amendment E3 moves S2c6 to S2c′ [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a S2c has its second checkpoint. `verifyOnboarding` runs the bound confirmation law against the enrollment read on the caller's transaction. `consumeOnboarding` rechecks the frozen file and the exact assertion, then marks the approver used and advances the counter once on that same transaction.

**Pick.** Row 269 S2c2 executor. It was 554's **Next**, P1 in Mark's holiday reorder (#1040), and first in the 2026-12-15 directive order.

- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 0 OPEN (`mission_decisions.sh --check`: valid, 134 rows).
- **Gate 0:**
  - Stamped first. `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 holds 1 allowlisted directive, already processed (id `IC_kwDOThhN288AAAABzJjpCg`). 0 are new.
  - Step 6a: rc 0, 0 crash notices and 0 transcript notices since the watermark (single-watermark DEGRADED read, as at 543–554).
  - Inbox: `--inbox mission-world` unread printed "No messages found".
  - Skill: the resolved symlink equals origin on SKILL.md and all 13 resource files (per-file `cmp`).
  - Not a rotation week (#1002, week of 2026-12-14).
- **Gate 1:** local dev `84990836` was 5 behind origin/dev `45860e76` (554's record merge #1077), so state was read from origin. Open PRs from the account: #1028 and #1027 (attended website branches), neither touching `host/` or the plan.
  - Dev CI on `45860e76` was pending at Gate 1. It finished with the race job red: `host/daemon` `TestDaemonBindsExecLongAndShutsItDown/shutdown` (`workspace_exec_long_test.go:68`, "Status:abandoned"). That is row 145's recorded flake, the same one 554's dev attempt 2 hit. `45860e76` changes only `design_docs/`, and its code equals `3a739164`, so it cannot be the cause. Re-running the failed job made attempt 2 4/4 green (run 50248158388).
- **Orphan traces:** none. No `world-iter555` state existed before this fire, and no branch or PR named S2c2 for row 269 (`git log origin/dev --grep S2c2` shows only row 273's unrelated S2c2).
- **Re-measure before routing:**
  - Every non-`design_docs/` path at `45860e76` equals S2c1's fenced commit `3a739164` (`git diff --quiet … -- . ':!design_docs'` rc 0; full-tree control rc 1). So 554's commit fence there (30 legs rc 0) is the base reading for Gc.
  - The plan's S2c2 HEAD cites (passkey_assert.go:79/82/92/98/101/105, signed.go:85/88, onboarding_signed.go:109, onboarding_freeze.go:20/33/39, approvers.go:245, passkeys.go:216/225, operator_cas.go:85–103) all hold at `45860e76`.

**Routing evidence:**
- **Bases.**
  - Gate 1 base `45860e765786d9487219500f35b7c233f9b6b217`@2026-12-18T07:29:39Z. Gate 3 snap equal (`45860e76`@2026-12-18T07:31:56Z). Exec slot `exec-1` on branch `sprint/world-iter555-row269-s2c2` and base slot `base-1` both at it.
  - Gate 3b targets: PR head `2501980d09593de8cd50c15088d0c39f56a48b1f`, then merge `88998bd36e2a2a53c66bd6baf02f11b966244df0`.
  - Gate 4 base=88998bd36e2a2a53c66bd6baf02f11b966244df0@2026-12-18T08:20:18Z.
- **Resolver (driver env):**
  - executor: `resolve-role-spawn.sh executor` → `recipe codex:gpt-6.2-sol declared:provider-pin`;
  - evaluator: `agent-tool sonnet declared:alias-pin`.
  - `MISSION_OVER_RATION` is empty. No designer or planner was due (the S2c plan landed at 553).
- **Executor:** codex `gpt-6.2-sol` through `mission_scoped_run.sh codex-role`, `--sandbox workspace-write`, `--add-dir` GOCACHE, GOMODCACHE and the exec-scratch, stdin closed, directive asserted ≥200 B (`exec-scratch/directive-run1.md`, 18,260 B), cap 1,800 s. Probe rc 0 (`ok`). Run: rc 0, 788 s, `STATUS: DONE`.
- **Evaluator:** the Agent tool (`subagent_type general-purpose`, `model sonnet`, foreground), prompt starting `MISSION-ROLE: evaluator`, directive in `judge-scratch/directive-r1.md`. Slot `judge-1` detached at `3d84fa06`. 395 s, 15 tool uses.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `codex:gpt-6.2-sol` (141,103 tok) · evaluator Agent `sonnet` (67,816 tok).
- **Metered:** $0 of the $5 budget.
- **Operator's standing request met.** The executor resolved to a codex pin and ran through the codex recipe, as the routing table says. The Agent tool is not a valid path for that role. The evaluator resolved to `agent-tool sonnet` and was spawned with the Agent tool. OpenAI generated and Anthropic `claude-sonnet-5-5` judged, in a fresh context and its own worktree. No role failed to spawn.

**What landed (PR #1078; commits `3d84fa06` code, `2501980d` plan note; merge `88998bd36e2a2a53c66bd6baf02f11b966244df0`):**
- **`host/store/onboarding_proof.go` (+69):**
  - A private bundle `onboardingVerification`: signed proof, enrollment, the assertion's SHA-256 and the verifying `*sql.Tx`.
  - `verifyOnboarding(ctx, tx, row, raw, now)`: strict-decodes the stored envelope, reads the enrollment with `onboardingApprover` on the tx, and runs `approval.ConfirmOnboardingAction` with `BytesDigest` from the stored bytes, the row's digest, challenge and `now`.
  - `consumeOnboarding(ctx, tx, proof, row, raw, now)`: refuses a bundle from another tx, rechecks the file (`decodeOnboardingFreeze`, then `matchOnboardingFreeze(…, false)`, one call each), compares the assertion hash, requires `PasskeyUse` ok and a positive count before `Binds`, checks credential equality, then `useApprover` and `usePasskey`. It returns only `ApprovedBy()`.
  - No export, no production caller, no DML of its own.
- **`host/store/onboarding_proof_test.go` (+181):** `TestOnboardingConsumption` with the plan's 24 children (decode through advance). Every no-write claim is witnessed by `total_changes()` on the same connection (E2(a)). The `advance` control reads count 2 and `last_used_at` 1010 on tx, and the rollback restores 1 and NULL.
- **Plan:** "S2c2 result, judge r1 and amendment E3" and JSON `.controller_amendments[]` E3.
- **Size:** **250 of 250** (plan 205: production 8 over, tests 37 over). S2c now stands at 452 of 1,150.
- **Executor evidence (claims, then checked):** it reported 33 of 33 mutants killed on their named children: the 26 table edits, four context-root probes (Background and WithoutCancel at each stage's entry), `executions++` (`:144`, 0 of 200) and two of its own (a DML write injected into each stage). All 31 executor-fence roots passed, and count=20 plus race count=3 were stable.

**Runner:**
- `world-iter555/run-scratch/outside-s2.sh` (sha256 `633fc472…`) is 554's runner re-pinned to `45860e76`, with `S` set to the iter555 scratch.
- It adds a `named-s2c2` leg: the `named-s2c1` set plus `TestOnboardingConsumption` and its 24 children. `race` names `TestOnboardingConsumption`.
- `no-onboarding-caller` now allows at most one call each to `decodeOnboardingFreeze` and `matchOnboardingFreeze`, and at most one `approval.ConfirmOnboardingAction` call, all in `onboarding_proof.go`. Two injected scan-only copies (a duplicated call, and the calls moved into `surface_operator.go`) each register.
- **Base negative control** (`base-1` at `45860e76`): `named-s2c2-store` rc 3, with exactly the 25 S2c2 names missing. `named-s2c1` (352 store passes) and `no-onboarding-caller` (counts 0) passed on the same tree.
- **Commit fence** at `3d84fa06` (`legs1`): Gc plus `verify_ail`, `broker-guard` and `build`. All 26 leg lines were rc 0. `named-s2c2-store` had 377 passes, race 354 and broker-guard 41. `no-onboarding-caller` read 1, 1 and 1. The sketch count was 186 of 186.

**Judge r1 (Agent `sonnet`): PASS 90, 0 blocking, 4 non-blocking** (fidelity 22, gates 20, mutation 22, size 12, safety 14).
- It re-ran 25 plan-named kills, taking the edit text from the plan, each on its own child.
- Of its own 11 production mutants, 10 were killed. These included the counter advanced with the enrolled count, the signed count + 1, `useApprover(now+1)`, returning `ap.Name`, swapping `useApprover` and `usePasskey`, extra DML at four points, and a wrong hash.
- **N1 (refuted):** it reported that `matchOnboardingFreeze(a, row, false)` → `true` survives.
- **N2:** the order of the `!ok`/count checks against `Binds` is unobservable, because `Binds` on an unsigned proof also returns `ErrNotVerified`. Both checks have their own kills.
- **N3:** a substituted bundle with a nil `ap.Passkey` would panic. Production cannot reach it.
- **N4:** in `counter`, one approver write precedes the counter refusal. That matches the plan's order, and the child witnesses it (delta 1 plus an in-tx reread).
- **Controller reproduction** (fresh copy of `3d84fa06`, `ctl-scratch/repro_n1`): control rc 0. The `stale` `true` mutant gave rc 1 with 9 FAIL lines: 8 children were refused "(conflict)", including `advance` (`onboarding_proof_test.go:321`) and `binds` (`:318`). N1 does not reproduce. The judge's harness most likely did not apply the edit, because it reports needing a unique match and refused other duplicated texts.
- **Disposition — amendment E3:**
  - (a) S2c has 698 left against 706 planned for S2c3–S2c6, after +8 and +45 overruns. The plan's rule is to re-split whole rows before exceeding a cap, so S2c6 (claim and confirmed expiry, 211) moves whole to the head of S2c′.
  - S2c now exits at S2c5 with Gc + U: 947 of 1,150. S2c′ is 779 of 1,000.
  - (b) S2c3 routes against 698. N2–N4 need no change; S2c4's public path must take the bundle only from `verifyOnboarding` on the same tx, as Plan decision 2 already requires.

**Gate 3b:** PR #1078 CI was 4/4 green at attempt 1 (run 50252426606, head `2501980d`). MERGEABLE/CLEAN; closing-keyword scan 0 (control 1). Merged with `--match-head-commit` → `88998bd36e2a2a53c66bd6baf02f11b966244df0`; the merge tree equals the PR head tree. Dev CI on the merge (run 50255802411) was 3/4 at attempt 1: the race job failed `host/surfacefollow` `TestBackoff` (`scheduler_test.go:128`, "timed out waiting for test synchronization"), while `host/store` passed. That is the recorded flake from iterations 386, 392 and 473, in a package this sprint does not touch. Re-running the failed job made attempt 2 4/4 green. Ruled out: `TestBackoff` as sprint-caused, because the diff touches only `host/store/onboarding_proof*.go` and planning docs, and the two new functions (`verifyOnboarding`, `consumeOnboarding`) have no non-test callers. `host/surfacefollow` does depend on `host/store` transitively (checked with `go list -deps`), but no production path can reach the new code. (An earlier draft of this line said it did not import the store; the dependency check corrected it.)

**Ruled out:**
- That the judge's N1 survivor was real. The controller's fresh copy killed it on 8 children. A judge's survivor is a claim until reproduced, in both directions.
- That the dev race red on `45860e76` came from S2c1 or this iteration. The merge changes only `design_docs/`, its code equals `3a739164` (whose PR and dev runs both passed `host/daemon` at least once), and the failing test is row 145's recorded `shutdown` flake.
- That U had to be re-run on the base. The base's code is byte-identical to S2c1's fenced commit, and CI runs `go test ./...` on both the PR and the merge.
- That S2c2 had to be split at 225. All 24 children were in place, and the run landed at the 250 cap with no witness trimmed, so the stop point did not apply (it binds only while witnesses remain).

**Retro:**
- **A judge's survivor can be an instrument failure.** The judge's mutation helper needs a unique text match, and the `stale` mutant reported "survived" without being applied. Reproducing it took one copy and one test run. Reproduce survivors before writing them into a plan, exactly as for kills.
- **The test-line factor is still above 1.** S2c1 tests ran 160 against 147 and S2c2 181 against 144, and both production sides ended within ±8. The S2c sub-sprint lost its 45-line variance in two runs, which is what E3 corrects. The S2c3+ budgets keep the 1.5× test factor, but the exit is now re-split before the cap is at risk.
- **The runner's private-helper allowance is now count-based.** Allowing "at most one" call per name in one file, with a duplicated-call control, kept the rule exact without a second file list.
- **Dev race on a docs-only record merge.** Row 145's `shutdown` flake hit 554's record merge, a commit with no code change. With 554's three-attempt dev run (rows 266 and 145 plus a new `v4-store` deadline), that is two consecutive merges whose dev race job needed a re-run for flakes in `host/daemon` or `cmd/ailang-worldd`. This is the evidence for Mark's ranking ask on rows 145, 259 and 266.

**Next:** row 269 **S2c3** executor (private confirmation writer: `TestOnboardingConfirmationCAS` and `/sites` 4, 130 planned; codex `gpt-6.2-sol`), against S2c's 698 per E3(b). Before it routes, add the `named-s2c3` leg to `world-iter555/run-scratch/outside-s2.sh` (clone `named-s2c2`, add `TestOnboardingConfirmationCAS` and its children from the JSON `required_families`), and expect `checkOnboardingWriters` to go from three to four. Run a base negative control, and apply E2(a) in the directive. Keep-markers: `world-iter554` (S2c1 evidence) and `world-iter555` (current runner, S2c2 evidence).

## 556 — 2026-12-18 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2c · S2c3 LANDED (PR #1080): private confirmation writer, 191 of 250 (S2c 643 of 1,150); executor `claude-sonnet-5-5` (codex over ration); judge `pi:openrouter/minimax/minimax-m3` r1 PASS 98, 0 blocking; `named-s2c3` runner leg; amendment E4 [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a S2c has its third checkpoint: `confirmOnboardingCAS`, the private writer that moves a requested onboarding action to confirmed on the caller's transaction. It is the fourth registered onboarding writer.

**Pick.** Row 269 S2c3 executor. It was 555's **Next**, P1 in Mark's holiday reorder (#1040), and first in the 2026-12-15 directive order.

- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 0 OPEN (`mission_decisions.sh --check`: valid, 134 rows).
- **Gate 0:**
  - Stamped first. `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 holds 1 allowlisted directive, already processed (id `IC_kwDOThhN288AAAABzJjpCg`). 0 are new.
  - Step 6a: rc 0, 0 crash notices and 0 transcript notices since the watermark (single-watermark DEGRADED read, as at 543–555).
  - Inbox: the shared controlplane list carried this fire's lane-degraded notice (codex planner/executor probe rc 75), informational.
  - Skill: the resolved symlink equals origin on SKILL.md and all 13 resource files (per-file `cmp`).
  - Not a rotation week (#1002, week of 2026-12-14).
- **Gate 1:** local dev `84990836` was 10 behind origin/dev `1b2b5c78` (555's record merge #1079); fast-forwarded (clean tree, untracked files only). Open PRs from the account: #1028 and #1027 (attended website branches), neither touching `host/` or the plan.
  - Dev CI on `1b2b5c78`: 4/4 green at attempt 1 (check-runs total 4, all success).
- **Orphan traces:** none. No `world-iter556` state existed before this fire; no branch or PR named S2c3 for row 269 (`git log origin/dev --grep S2c3` empty).
- **Re-measure before routing:** every non-`design_docs/` path at `1b2b5c78` equals S2c2's fenced commit `3d84fa06` (`git diff --quiet … -- . ':!design_docs'` rc 0; full-tree control rc 1). The S2c3 HEAD cites hold at `1b2b5c78`: `operatorChangedOne` operator_cas.go:168, `freezeOnboardingCAS` onboarding_freeze.go:110–116, `checkOnboardingWriters` onboarding_transition_drift_test.go:169 with `expected` at :176 (three writers), `executions++` :110.

**Routing evidence:**
- **Bases.**
  - Gate 1 base `1b2b5c78a49180c09550f90c8fb282d9d979f675`@2026-12-18T09:35:22Z. Gate 3 snap equal (`1b2b5c78`@2026-12-18T09:37:04Z). Exec slot `exec-1` on branch `sprint/world-iter556-row269-s2c3` and base slot `base-1` both at it.
  - Gate 3b targets: PR head `eec039e2f76f3de40408af0f22b6ff3e585b0e07`, then merge `c1687bfc0ef6ba79a3cd1490eeb168b030e6c6b2`.
  - Gate 4 base=c1687bfc0ef6ba79a3cd1490eeb168b030e6c6b2@2026-12-18T10:39:53Z.
- **Resolver (driver env):**
  - executor: `resolve-role-spawn.sh executor` → `recipe claude:claude-sonnet-5-5 declared:provider-pin` (codex over ration; `MISSION_ROUTING_NOTE`: codex probe rc 75 for planner and executor);
  - evaluator: `reroute pi:openrouter/minimax/minimax-m3 generator-equals-judge` (the alias pin `sonnet` is the executor's model). `MISSION_OVER_RATION` = `codex`, so the reroute target was in ration and used as printed.
  - No designer or planner was due (the S2c plan landed at 553).
- **Executor:** `claude-sub -p --model claude-sonnet-5-5` through `mission_scoped_run.sh claude-role`, `--permission-mode bypassPermissions`, stdin closed, directive asserted ≥200 B (`exec-scratch/directive-run1.md`, 20,007 B), cap 1,800 s. Probe rc 0 (`ok`). Run: rc 0, 470 s, `STATUS: DONE`, no git writes, `.snap/S2c3/` (all three files `cmp`-identical to the tree). Subscription, so $0 metered.
- **Evaluator:** `scripts/mission_pi_run.sh --model openrouter/minimax/minimax-m3`, slot `judge-1` at `e5c7b770`, `--max-seconds 3600 --tool-stall-seconds 900`. Probe (bare `pi --no-tools --no-extensions`) rc 0, `stop`, `ok`.
  - The PI handshake preamble was delivered verbatim (diffed against the skill text, 8 lines); the NDJSON shows `session_protocol_ack` returning acknowledged.
  - Verdict `ok`, 432 s, 97 tool executions, 0 provider errors, 1 changed file (`.judge/`). Tokens: 296,877 in + 5,558,784 cache-read + 52,399 out. **$0.49 metered** (NDJSON `usage.cost`).
  - Tree restored: `.judge/` removed, `git status --porcelain` empty.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `claude:claude-sonnet-5-5` 1,564,774 (48 in + 74,819 cache-create + 1,468,023 cache-read + 21,884 out, from the JSON `modelUsage`; list-price $0.67, subscription so $0 metered) · evaluator `pi:openrouter/minimax/minimax-m3` 5,908,060.
- **Metered:** $0.49 of the $5 budget.
- **Operator's standing request met.** The resolver answered `recipe <provider:model>` for the executor and `reroute <provider:model>` for the evaluator, and the routing table says the Agent tool is not a valid path for a `provider:model` lane. So each role ran through its own lane recipe, not the Agent tool (the same shape as iteration 533). The independent evaluator ran: generator `claude-sonnet-5-5` (Anthropic), judge `minimax-m3` (MiniMax), a different model and vendor in its own worktree. No role failed to spawn.

**What landed (PR #1080; commits `e5c7b770` code, `eec039e2` plan note; merge `c1687bfc0ef6ba79a3cd1490eeb168b030e6c6b2`):**
- **`host/store/onboarding_confirm.go` (+13, new):** `confirmOnboardingCAS(ctx, tx, cas OnboardingActionRow, raw []byte, by string, now int64)` executes the plan's literal UPDATE (`SET state = 'confirmed', assertion = ?, approved_by = ?, confirmed_at = ?` `WHERE id = ? AND state = 'requested' AND generation = ? AND digest = ? AND created_at <= ? AND expires_at > ?`) and returns `operatorChangedOne(res, err)`. Generation stays 2. No export, no production caller.
- **`host/store/onboarding_transition_drift_test.go` (+2):** the writer is the fourth `expected` entry (`onboarding_confirm.go`, `confirmed`, line 9, sources `[requested]`).
- **`host/store/onboarding_confirm_test.go` (+176, new):** `TestOnboardingConfirmationCAS` with the plan's 9 children (exact at 1000 and 1599, key, state, revision, digest, early, due, ignore, abort). A `confirmFixture.miss` helper reads `total_changes()` on the tx and the full row immediately before and after the writer call, before rollback (E2(a)). `state` moves the frozen row to `cancelled` on the tx and tells the relaxed-state 1811 abort apart from the typed conflict; `ignore`/`abort` install BEFORE UPDATE triggers inside the rolled-back tx.
- **Plan:** "S2c3 result, judge r1 and amendment E4" and JSON `.controller_amendments[]` E4.
- **Size:** **191 of 250** (plan 130: production 15 under, tests 80 over, drift test 4 under). S2c now stands at 643 of 1,150.
- **Executor evidence (claims, then checked):** 16 of 17 mutants killed: the plan's 11 edits, `/sites` red on each key edit and on `SET state = 'failed'`, both context-root probes, the `executions++` deletion (now `:143`; the plan says `:144`) and two `expected` edits of its own (source, destination). Its survivor: the registered line number (9 → 10).

**Runner:**
- `world-iter556/run-scratch/outside-s2.sh` (sha256 `24ad7410…`) is 555's runner re-pinned to `1b2b5c78`, with `S` set to the iter556 scratch.
- It adds a `named-s2c3` leg: the `named-s2c2` set plus `TestOnboardingConfirmationCAS` and its 9 children. `race` names `TestOnboardingConfirmationCAS`. TOUCHED gains the two new files.
- **Base negative control** (`base-1` at `1b2b5c78`): `named-s2c3-store` rc 3, with exactly the 10 S2c3 names missing. `named-s2c2` (377 store passes) and `no-onboarding-caller` passed on the same tree.
- **Commit fence** at `e5c7b770` (`legs1`): Gc plus `verify_ail`, `broker-guard` and `build`. All 26 leg lines were rc 0. `named-s2c3-store` had 387 passes, race 364 and broker-guard 41. The sketch count was 186 of 186.

**Judge r1 (`pi:openrouter/minimax/minimax-m3`): PASS 98, 0 blocking, 4 non-blocking** (fidelity 25, gates 20, mutation 23, size 15, safety 15).
- It re-ran all 11 plan-named kills from the plan text, each on its named child, and all 5 of its own production mutants were killed (generation + 1 bound, the time binds replaced by the row's own times, `generation = generation + 1` in the SET, the state conjunct dropped, the envelope bound for the digest).
- **N1:** `want.line` is used only in an error message. Changing all four writers' registered lines leaves `/sites` green. Pre-existing for all writers.
- **N2:** the two E2(a) witnesses are each sufficient against the plan's mutants (removing one alone survives). The pair stays.
- **N3, N4:** the test file is 80 over plan (fixture and witness helpers); the drift entry is 2 lines, not 6.
- **Controller reproduction** (fresh copy of `e5c7b770`, `ctl-scratch/repro.sh`): controls rc 0; the relaxed-state mutant rc 1 at `onboarding_confirm_test.go:139` ("SQLite code 1811 … is not the typed conflict"); the line 9 → 10 edit rc 0 on `/sites`. Both files restored byte-identically and the control re-run green.
- **Disposition — amendment E4:** (a) a registered writer line is documentation, never a kill, until the checker compares it; S2c6/S2c7 still register the actual line. (b) S2c4 routes against 507 (S2c4 + S2c5 planned 365, leaving 142).

**Gate 3b:** PR #1080 CI attempt 1 was 3/4: the race job failed `host/broker` `TestSeedRestartIgnoresASurvivingOldCopy/survivor` (`exec_seed_test.go:656`, "the old staging dir survived the restart"), row 259's recorded flake; `host/store` passed in the same job (252 s), and the job's two DATA RACE blocks are the gate's own known-positive control. `host/broker` depends on `host/store` transitively (`go list -deps`), but the only production addition is an unexported writer with no caller. `gh run rerun --failed` → attempt 2 4/4 green (run 50271276281, head `eec039e2`). MERGEABLE/CLEAN; closing-keyword scan 0 (control 1). Merged with `--match-head-commit` → `c1687bfc0ef6ba79a3cd1490eeb168b030e6c6b2`; the merge tree equals the PR head tree. Dev CI on the merge (run 50277982107) 4/4 green at attempt 1.

**Ruled out:**
- That the line-number survivor is this commit's defect. The checker has used `want.line` only in its error message since the first writer; the judge changed all four lines and `/sites` stayed green.
- That S2c3 needed a split. All 9 children landed at 191, below the 225 stop point.
- That a cross-vendor judge needed the Agent tool. The resolver's answer was a provider pin, so the pi recipe is the routing table's path (as at 533).

**Retro:**
- **A registered field nobody compares is a claim.** The `expected` line number looked like a witness and is not. One `expected` edit per field (source, destination, line) is the cheap way to find which fields the checker reads; the line edit was the only survivor.
- **The test-line factor stays above 1.** S2c1 ran 160 against 147, S2c2 181 against 144 and S2c3 176 against 96, while production came in at or under plan each time. The fixture-and-witness helper costs a fixed ~35–40 lines per new test file; S2c4 opens no new test file, so its 153 is less exposed.
- **Read the claude lane's tokens from `modelUsage`, not `usage`.** The run's final turn answered a late task notification, so the top-level `usage` showed 108 output tokens for a 470 s run; `modelUsage` holds the whole session (1,564,774).

**Next:** row 269 **S2c4** executor (public atomic confirmation, rollback and status replay: `TestOnboardingConfirmation`, 222 planned, Gc + U; codex `gpt-6.2-sol` if back in ration), against S2c's 507 per E4(b), with E1(b)'s split point. Before it routes, add the `named-s2c4` leg to `world-iter556/run-scratch/outside-s2.sh` (clone `named-s2c3`, add `TestOnboardingConfirmation` and its children from the JSON `required_families`), extend `no-onboarding-caller` and `build-pair` for the new exported `ConfirmOnboarding`, and run a base negative control. Keep-markers: `world-iter555` (S2c2 evidence) and `world-iter556` (current runner, S2c3 evidence).

## 557 — 2026-12-18 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2c · S2c4 LANDED as S2c4a + S2c4a′ (PR #1082): public atomic `ConfirmOnboarding`, 358 delivered against a 250 cap and split at whole table rows (S2c 1,001 of 1,150); executor `claude-sonnet-5-5` (codex over ration); judge `pi:openrouter/minimax/minimax-m3` r1 PASS 91, 0 blocking; `named-s2c4`/`named-s2c4a` runner legs; amendment E5 [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a S2c now has its public entry point: `(*Credentials).ConfirmOnboarding` verifies, consumes and confirms a requested onboarding action in one transaction, and replays an already-confirmed one. S2c is at 1,001 of 1,150; group B of its tests (`split`, `rollback`, `ignore`, `reread`) moves to S2c4b.

**Pick.** Row 269 S2c4 executor. It was 556's **Next**, P1 in Mark's holiday reorder (#1040), and first in the 2026-12-15 directive order.

- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 0 OPEN (`mission_decisions.sh --check`: valid, 134 rows).
- **Gate 0:**
  - Stamped first. `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 holds 1 allowlisted directive, already processed (id `IC_kwDOThhN288AAAABzJjpCg`). 0 are new.
  - Step 6a: rc 0, 0 crash notices and 0 transcript notices since the watermark (single-watermark DEGRADED read, as at 543–556).
  - Inbox: `mission-world` 0 unread.
  - Skill: the resolved symlink equals origin on SKILL.md and all 13 resource files (per-file `cmp`).
  - Not a rotation week (#1002, week of 2026-12-14).
- **Gate 1:** local dev = origin/dev = `3f51763f` (556's record merge #1081). Open PRs from the account: #1028 and #1027 (attended website branches), neither touching `host/` or the plan.
  - Dev CI on `3f51763f`: attempt 1 was 3/4. `go real AILANG binary gate` failed (run 50283882588) on `TestWorktreeSnapshotRefusesAConfiguredFilter`'s control step (`worktree_delta_test.go:432`), row 200's recorded flake, on a docs-only record merge whose parent `c1687bfc` was green. `gh run rerun --failed` → attempt 2 4/4 green.
- **Orphan traces:** none. No `world-iter557` state existed before this fire; no branch, PR or commit named S2c4 for row 269.
- **Re-measure before routing:** every non-`design_docs/` path at `3f51763f` equals S2c3's fenced commit `e5c7b770`. The S2c4 HEAD cites hold at `3f51763f` (`onboarding_actions.go:36` and `:48`).

**Routing evidence:**
- **Bases.**
  - Gate 1 base `3f51763f25f3ecd14722a23edebcb6daf7bc15ed`@2026-12-18T11:34:56Z. Gate 3 snap equal (`3f51763f`). Exec slot `exec-1` on branch `sprint/world-iter557-row269-s2c4` and base slot `base-1` both at it.
  - Gate 3b targets: PR head `9813192f5b67256fd09e7aa72f556f65cc0b6d06`, then merge `2a73fb27a91e19ca697752fc83d2f579fb87ee4b`.
  - Gate 4 base=2a73fb27a91e19ca697752fc83d2f579fb87ee4b@2026-12-18T12:31:25Z.
- **Resolver (driver env):**
  - executor: `resolve-role-spawn.sh executor` → `recipe claude:claude-sonnet-5-5 declared:provider-pin` (codex over ration; `MISSION_ROUTING_NOTE`: codex probe rc 75 for planner and executor);
  - evaluator: `reroute pi:openrouter/minimax/minimax-m3 generator-equals-judge`. `MISSION_OVER_RATION` = `codex`, so the reroute target was in ration and used as printed.
  - No designer or planner was due (the S2c plan landed at 553).
- **Executor:** `claude-sub -p --model claude-sonnet-5-5` through `mission_scoped_run.sh claude-role`, `--permission-mode bypassPermissions`, stdin closed, directive asserted ≥200 B (`exec-scratch/directive-run1.md`, 22,095 B), cap 1,800 s. Probe rc 0 (`ok`). Run: rc 0, 621 s, `STATUS: STOPPED split-at-358` (E1(b)'s green boundary, group A only), no git writes, snapshot `cmp`-identical to the tree. Subscription, so $0 metered.
- **Evaluator:** `scripts/mission_pi_run.sh --model openrouter/minimax/minimax-m3`, slot `judge-1` at `4bf38247`, `--max-seconds 3600 --tool-stall-seconds 900`.
  - The PI handshake preamble was delivered verbatim (diffed against the skill text, 8 lines).
  - Verdict `ok`, 429 s, 133 tool executions, 0 provider errors, 1 changed file (`.judge/`). Tokens: 305,603 in + 3,690,752 cache-read + 47,686 out over 88 assistant turns. **$0.37 metered** (NDJSON `usage.cost`, assistant `message_end` events only).
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `claude:claude-sonnet-5-5` 3,143,994 (68 in + 129,313 cache-create + 2,966,083 cache-read + 48,530 out, from the JSON `modelUsage`; list-price $1.30, subscription so $0 metered) · evaluator `pi:openrouter/minimax/minimax-m3` 4,044,041.
- **Metered:** $0.37 of the $5 budget.
- **Operator's standing request met.** The resolver answered `recipe <provider:model>` for the executor and `reroute <provider:model>` for the evaluator, and the routing table says the Agent tool is not a valid path for a `provider:model` lane. So each role ran through its own lane recipe, not the Agent tool (as at 533 and 556). The independent evaluator ran: generator `claude-sonnet-5-5` (Anthropic), judge `minimax-m3` (MiniMax), a different model and vendor in its own worktree. No role failed to spawn.

**What landed (PR #1082; commits `229ef8e4` S2c4a, `4bf38247` S2c4a′, `9813192f` plan note; merge `2a73fb27a91e19ca697752fc83d2f579fb87ee4b`):**
- **`host/store/onboarding_confirm.go` (+82):** exported `(*Credentials).ConfirmOnboarding(ctx, cas OperatorCAS, assertion []byte, now int64) (OnboardingActionRow, error)` with private `beginOnboardingWrite` (access check, writable lock, `BeginTx(ctx, nil)`) and `onboardingWriteRow` (keyed read on the tx, store path must match the lock). In one tx: digest mismatch → conflict; a stored assertion replays (same bytes → the row, other bytes → conflict); expired state or clock → `ErrOperatorExpired`; any other state or a generation mismatch → conflict; a challenge that is not 32 bytes → `ErrOperatorInput`; then `verifyOnboarding` → `consumeOnboarding` → `confirmOnboardingCAS` → reread → commit. No production caller.
- **`host/store/onboarding_confirm_test.go` (+276):** a `confirmCase` harness and 18 group-A children of `TestOnboardingConfirmation` (profile-propose, preset-create, missing, foreign, digest, deadline, old, reader, begin, state, generation, due, challenge, invalid, swapped, repeat, changed, expired). Every refusal compares durable state before and after (E2(a)).
- **Plan:** "S2c4 result, judge r1 and amendment E5" and JSON `.controller_amendments[]` E5.
- **Size:** 358 against a 250 hard cap (plan 222: production 82 against 69, tests 276 against 153 for all 22 children). The controller split the unchanged bytes at whole table rows (`ctl-scratch/split_s2c4.py`): S2c4a 214 (all production, the harness and 5 children; `TestOnboardingConfirmation` 6 PASS and `./host/store` green alone) and S2c4a′ 144 (13 children and 2 helpers, insertions only). The final tree equals the executor's snapshot. S2c stands at 1,001 of 1,150.
- **Executor evidence (claims, then checked):** 25 of 26 mutants killed. Its survivor V41 (`BeginTx(context.WithoutCancel(ctx), nil)`) passes the `begin` child; the controller reproduced that (rc 0) and showed `TestProductionContextRoots` kills it (rc 1, naming `host/store/onboarding_confirm.go|beginOnboardingWrite|WithoutCancel:1`), then restored and re-ran the control green.

**Runner:**
- `world-iter557/run-scratch/outside-s2.sh` (sha256 `2a47b9e8…`) is 556's runner re-pinned to `3f51763f`, with `S` set to the iter557 scratch.
- New legs `named-s2c4` (the `named-s2c3` set plus `TestOnboardingConfirmation` and all 22 children) and `named-s2c4a` (group A, 18). `race` names `TestOnboardingConfirmation`.
- `no-onboarding-caller` bounds `ConfirmOnboarding` by identifier (`(^|[^A-Za-z0-9_])ConfirmOnboarding([^A-Za-z0-9_]|$)`): at most one declaration, in `onboarding_confirm.go`, and no other reference. `approval.ConfirmOnboardingAction` in `onboarding_proof.go` is the boundary control (present, 0 bounded hits), and an injected scan-only use reads 1. `build-pair` renames and injects `ConfirmOnboarding` too.
- **Base negative controls** (`base-1` at `3f51763f`): `named-s2c4-store` rc 3 with exactly the 23 S2c4 names missing (387 passes); `named-s2c4a-store` rc 3 with exactly 19. `named-s2c3` (387 store passes) and `no-onboarding-caller` passed on the same tree.
- **Commit fence** at `4bf38247` (`legs1`, `legs2`): Gc plus `verify_ail`, `broker-guard`, `boundary`, `build`, `ripple`, `authority` and `older-reader`, every leg rc 0 (`named-s2c4a-store` 406 passes, race 383, `broker-guard` 41, sketch 186). The long U legs ran after the PR opened and before the merge (`legs2`): `verifygate` 203 s, `daemon` 430 s, `cmdworldd` 447 s and `all` 540 s, all rc 0.
- `older-reader` first ran rc 2, an instrument error: the 556 runner copy did not carry `run-scratch/probe/` (`zz_make_v14_test.go`, `zz_older_reader_test.go`). Copied from `world-iter555` (554 and 555 identical) and re-run: rc 0, 5/1 as at 555.

**Judge r1 (`pi:openrouter/minimax/minimax-m3`): PASS 91, 0 blocking, 4 non-blocking** (fidelity 22, gates 20, mutation 22, size 13, safety 14).
- It re-ran 21 plan-named kills from the plan text, each on its named child, and 4 of its 5 own mutants were killed. It confirmed S2c4a green alone and S2c4a′ insertions only.
- **F1:** `bytes.Clone(assertion)` runs before `onboardingApprover`'s size bound, so an oversize assertion is copied once before `ErrOperatorInput`. Result identical; the S2e request-body bound owns it.
- **F2 (controller-reproduced, equivalent):** passing the caller's `assertion` instead of the owned `raw` to `confirmOnboardingCAS` survives the whole parent (rc 0, 0 FAIL). Within one synchronous call both slices hold identical bytes and SQLite copies bound bytes at execution; only a concurrent caller write (a data race) distinguishes them.
- **F3:** the overrun went to the per-child durable-state comparison and the harness, not to avoidable code.
- **F4:** V41, as above.
- **Disposition — amendment E5:** (a) S2c4 lands as S2c4a + S2c4a′; **S2c4b** carries `split`, `rollback`, `ignore`, `reread` whole against S2c's remaining 149, reusing the harness, no production change expected. (b) **S2c5 moves whole to the head of S2c′**: S2c exits at S2c4b with Gc + U; S2c′ becomes S2c5–S2c9, 922 of 1,000. (c) Re-estimate tests at ~15 lines per public-path child and re-split any checkpoint over 225 before it routes. (d) The plan's "`begin` kills V41" premise is false; the context-roots census is the witness.

**Gate 3b:** PR #1082 CI 4/4 green at attempt 1 (run 50291871565, head `9813192f`). The fence ran at `4bf38247`; the head adds only the two plan files (`git diff` outside `design_docs/` empty). MERGEABLE/CLEAN; closing-keyword scan 0 (control 1) on the commit messages, title and body; secret scan clean on the changed files, messages and body. Merged with `--match-head-commit` → `2a73fb27a91e19ca697752fc83d2f579fb87ee4b`; the merge tree equals the PR head tree. Dev CI on the merge 4/4 green at attempt 1 (run 50295766696). The first PR poller was reaped at the 600 s default background limit with no verdict; it was re-run with a 60-minute limit on a new log path.

**Ruled out:**
- That the 358 overrun was avoidable code. Production came in at 82 against 69; the excess is the plan's per-child test estimate (7 lines) against a measured ~15 with the E2(a) before/after comparison.
- That F2 is a witness gap. The mutant is observationally equivalent under sequential use; a test would need a concurrent caller mutation, i.e. a data race.
- That V41 needs a behavioural kill. The context-roots census names the exact site; a cancelled ctx surfaces at the next ctx-bound read either way.
- That a cross-vendor judge needed the Agent tool. The resolver's answer was a provider pin, so the pi recipe is the routing table's path (as at 533 and 556).

**Retro:**
- **The per-child test estimate was half the measured cost.** S2c1–S2c3 already ran over on tests (160/147, 181/144, 176/96); S2c4 was the first checkpoint whose overrun crossed the hard cap (276 against 153). E5(c) makes ~15 lines per public-path child the planning rate for the rest of S2c and S2c′.
- **Splitting the executor's own bytes at table rows kept one executor run.** Both commits are green alone and the final tree is byte-identical to the snapshot, so the judge reviewed exactly what the executor wrote.
- **A runner copy is a directory, not a file.** 556 copied `outside-s2.sh` into its scratch and never ran `older-reader`, so the missing `probe/` surfaced only now as rc 2. Copy `run-scratch/probe/` with the script.
- **A plan's named kill is a claim too.** The plan said `begin` kills V41; it does not, and the census does. Same lesson as E4's registered line.

**Next:** row 269 **S2c4b** executor (`TestOnboardingConfirmation` group B: `split`, `rollback`, `ignore`, `reread` with their table mutants, against S2c's remaining 149, reusing the `confirmCase` harness, no production change expected; S2c exits here with Gc + U; codex `gpt-6.2-sol` if back in ration). Runner: `world-iter557/run-scratch/outside-s2.sh` already has `named-s2c4` (all 22 children); re-pin `BASE_SHA` to the record merge and carry `run-scratch/probe/`. Then S2c′ opens at S2c5. Keep-markers: `world-iter556` (S2c3 evidence) and `world-iter557` (current runner, S2c4 evidence).

## 558 — 2026-12-18 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2c · S2c4b LANDED (PR #1084): the four group-B confirmation children, +26 of 149, test-only; S2c COMPLETE at 1,027 of 1,150; executor `claude-sonnet-5-5` (codex over ration); judge `pi:openrouter/minimax/minimax-m3` r1 PASS 97, 0 blocking, its N1 refuted by a controller control; amendment E6 [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a S2c is complete: `TestOnboardingConfirmation` now has all 22 children, and the four added here witness the failure paths of the one-transaction confirmation (a CAS that changes no row, a reread that finds the row gone, a proof split across transactions, and an abort after consumption). S2c′ opens at S2c5.

**Pick.** Row 269 S2c4b executor. It was 557's **Next**, P1 in Mark's holiday reorder (#1040), and first in the 2026-12-15 directive order.

- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 0 OPEN (`mission_decisions.sh --check`: valid, 134 rows).
- **Gate 0:**
  - Stamped first. `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 holds 1 allowlisted directive, already processed (id `IC_kwDOThhN288AAAABzJjpCg`). 0 are new.
  - Step 6a: rc 0, 0 crash notices and 0 transcript notices since the watermark (single-watermark DEGRADED read, as at 543–557).
  - Inbox: `mission-world` 0 unread.
  - Skill: the resolved symlink equals origin on SKILL.md and all 13 resource files (per-file `cmp`).
  - Not a rotation week (#1002, week of 2026-12-14).
- **Gate 1:** local dev = origin/dev = `78b02165` (557's record merge #1083). Dev CI on `78b02165`: 4/4 green. Open PRs from the account: #1028 and #1027 (attended website branches), neither touching `host/` or the plan.
- **Orphan traces:** none. No `world-iter558` state existed before this fire; no branch, PR or commit named S2c4b. The `plan-1` slot still holds iteration 553's uncommitted plan files (landed since; not this item).
- **Re-measure before routing:** every non-`design_docs/` path at `78b02165` equals S2c4's fenced commit `4bf38247` (`git diff --quiet`, rc 0; control `3f51763f..78b02165` rc 1). The S2c4b mutant sites hold at `78b02165` (`onboarding_confirm.go:79–94`).

**Routing evidence:**
- **Bases.**
  - Gate 1 base `78b021650c316ed4211e377e8195b055214ba7f7`@2026-12-18T13:34:47Z. Exec slot `exec-1` on branch `sprint/world-iter558-row269-s2c4b`, base slot `base-1` and judge slot `judge-1` all acquired at it.
  - Gate 3b targets: PR head `5a007a7d2afb0ed4bae80b22dcae920b4fd59ddd`, then merge `78e97b6779bb1cb759f878a54858f9cf7275006d`.
  - Gate 4 base=78e97b6779bb1cb759f878a54858f9cf7275006d@2026-12-18T14:40:02Z.
- **Resolver (driver env):**
  - executor: `resolve-role-spawn.sh executor` → `recipe claude:claude-sonnet-5-5 declared:provider-pin` (codex over ration; `MISSION_ROUTING_NOTE`: codex probe rc 75 for planner and executor);
  - evaluator: `reroute pi:openrouter/minimax/minimax-m3 generator-equals-judge`. `MISSION_OVER_RATION` = `codex`, so the reroute target was in ration and used as printed.
  - No designer or planner was due (the S2c plan landed at 553; S2c4b is E5(a)'s re-split row).
- **Executor:** `claude-sub -p --model claude-sonnet-5-5` through `mission_scoped_run.sh claude-role`, `--permission-mode bypassPermissions`, stdin closed, directive asserted ≥200 B (`exec-scratch/directive-run1.md`, 16,842 B), cap 1,800 s. Probe rc 0 (`ok`). Run: rc 0, 178 s, 12 turns, `STATUS: DONE`, no git writes, snapshot sha256 equal to the tree (`f7c35f0f…`). Subscription, so $0 metered.
- **Evaluator:** `scripts/mission_pi_run.sh --model openrouter/minimax/minimax-m3`, slot `judge-1` at `5731ec63`, `--max-seconds 3000 --tool-stall-seconds 900`.
  - The PI handshake preamble was delivered verbatim (diffed against the skill text, 8 lines).
  - Verdict `ok`, 369 s, 92 tool executions, 0 commits, 1 changed path (`.judge/`). Tokens: 296,927 in + 4,924,160 cache-read + 47,667 out over 93 assistant turns. **$0.44 metered** (NDJSON `usage.cost`, assistant `message_end` events only).
  - The wrapper's post-run fingerprint then took ~24 minutes of wall time: it hashes each untracked file with its own `git hash-object`, and the judge's 12 disposable repo copies under `.judge/` held ~97k files. Filed as harness ticket `slow:pi-run-untracked-fingerprint:per-file-hash` (`--blocking none`, inbox `mission-fleet`). No workaround applied.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `claude:claude-sonnet-5-5` 598,841 (22 in + 48,505 cache-create + 540,758 cache-read + 9,556 out, from the JSON `modelUsage`; list-price $0.34, subscription so $0 metered) · evaluator `pi:openrouter/minimax/minimax-m3` 5,268,754.
- **Metered:** $0.44 of the $5 budget.
- **Operator's standing request met.** The standing request was to use the Agent tool for each role exactly as the routing table specifies. The resolver answered `recipe <provider:model>` for the executor and `reroute <provider:model>` for the evaluator, and the routing table says the Agent tool is not a valid path for a `provider:model` lane. So each role ran through its own lane recipe, not the Agent tool (as at 533, 556 and 557). The independent evaluator ran: generator `claude-sonnet-5-5` (Anthropic), judge `minimax-m3` (MiniMax), a different model and vendor in its own worktree. No role failed to spawn.

**What landed (PR #1084; commits `5731ec63` S2c4b, `5a007a7d` plan note; merge `78e97b6779bb1cb759f878a54858f9cf7275006d`):**
- **`host/store/onboarding_confirm_test.go` (+26/−0):** four children appended to `TestOnboardingConfirmation`, reusing the S2c4 `confirmCase` harness.
  - `ignore`: a `BEFORE UPDATE OF state` trigger raises `IGNORE`, so the state CAS changes no row → `ErrOperatorConflict`, no usable row, durable dump unchanged (`refuse`).
  - `reread`: an `AFTER UPDATE` trigger deletes the action → `ErrOperatorMissing`; the rollback restores the row (`refuse`).
  - `split`: `newConfirmCase(t, profile).confirm(t)`, the full durable success witness (row, signer, counter 2, last use 1010).
  - `rollback`: a `BEFORE UPDATE OF approved_by` trigger with `WHEN (SELECT sign_count …) >= 2` raises `ABORT` → `*sqlite.Error` 1811 with the marker and `!errors.Is(err, ErrOperatorConflict)`; then, after reopen, `requested`, no assertion/approval/confirmation, NULL last use, counter 1.
- **`host/store/onboarding_confirm.go`:** unchanged (sha256 `766e1811…` at base and head).
- **Plan:** "S2c4b result, judge r1 and amendment E6" and JSON `.controller_amendments[]` E6.
- **Size:** 26 against 149 (E5(c) estimated ~60; the four children reuse the harness whole, ≈6.5 lines each). S2c closes at **1,027 of 1,150**.
- **Executor evidence (claims, then checked):** 4 of 4 plan-named kills and 4 fixture controls. Its mutant harness piped each run through `head`, so its rcs were not captured; the controller re-ran everything below.

**Controller reproduction** (`ctl-scratch/repro.sh`, a `git archive` copy of `5731ec63`, rc captured per run, restores sha256-verified):
- Controls: all four children green.
- `split`: the plan's one-line commit-and-begin insertion after verification → `split` rc 1, `:462` `approval: not a verified signature approval`.
- `rollback`: the same insertion before the state CAS → `rollback` rc 1, `:467` `refusal changed durable state` (the dump carries the stored counter at 2).
- `ignore`: state-CAS error `err` → `nil` → `ignore` rc 1, `:455` `err = <nil>`.
- `reread`: reread error `err` → `nil` → `reread` rc 1, `:460` `err = <nil>`.
- Fixture controls: `ignore` and `reread` without their triggers fail their child (`:455`, `:460`).
- **The rollback `WHEN` is load-bearing:** with consumption skipped (`_, by := proof, "webauthn:mark-mac"`) the `rollback` child fails (`:467`, no error: the trigger never fires at counter 1), while the same mutant with the `WHEN` removed passes. (A first attempt at that mutant left `proof` unused: rc 1 with 0 FAIL lines, a compile error, not counted.)

**Runner:**
- `world-iter558/run-scratch/outside-s2.sh` is 557's runner re-pinned to `78b02165`, with `S` set to the iter558 scratch, and `run-scratch/probe/` copied with it. No leg changes: `named-s2c4` already names all 22 children.
- **Base negative control** (`base-1` at `78b02165`): `named-s2c4-store` rc 3 with exactly the four group-B names missing (406 passes); `named-s2c4a` and `no-onboarding-caller` green.
- **Commit fence** at `5731ec63` (`legs1`): Gc plus `verify_ail`, `broker-guard`, `boundary`, `build`, `ripple`, `authority` and `older-reader` (5/1 by design), every leg rc 0. `named-s2c4-store` 410 passes with all 22 children, `race` 387, `broker-guard` 41, sketch 186.
- The long U legs ran on `5731ec63` while the PR was open and before the merge (`legs2`): `verifygate` 346 s, `daemon` 498 s and `cmdworldd` 459 s, rc 0. `all` (882 s, load 6–15) was rc 1 on two tests in untouched packages: `host/daemon` `TestSeToolsRunBenchmarkTasksEndToEnd` (a publish-registry load step, the flake row 261 tracks) and `host/verifygate` `TestMissionConfigDefaultFlowIntegration/invalid_ledger` (`default-flow fixture timed out … instrument failure: context deadline exceeded`, recorded in earlier entries). The same tree had just passed the whole-package `daemon` and `verifygate` legs; re-run alone (`rerun.sh`) both are rc 0 (1 and 3 PASS), and PR CI's full-suite job is green. Attributed to load, not to this test-only change.

**Judge r1 (`pi:openrouter/minimax/minimax-m3`): PASS 97, 0 blocking, 2 non-blocking** (fidelity 23, gates 20, mutation 24, size 15, safety 15).
- It re-ran the four plan-named kills from the plan text, each on its named child, and five of its own: drop the reread, commit before the reread, a different CAS zero-change error, consume after the CAS, and `refuse` without its dump combined with the rollback mutant (the post-reopen check then fires at `:471`). All killed. A test-side weakening of `refuse` to accept any error survives, as expected.
- It reproduced the executor's report in full (line counts, kill lines, fixture controls, snapshot hash).
- **N1:** "the `rollback` `WHEN` clause is not load-bearing" (−2 fidelity, −1 mutation). **Refuted by the controller control above**: the `WHEN` is what makes `rollback` witness that consumption ran before the CAS on the same transaction. No change.
- **N2:** `split` is the same one-line success witness as `profile-propose`. The plan's `split` row asks exactly that; the row exists for its mutant. No change.
- **Disposition — amendment E6:** (a) S2c is complete at 1,027 of 1,150; the sprint counter rebases here. (b) S2c′ opens at **S2c5** (S2c5–S2c9 = 922 of 1,000); re-estimate each at E5(c) before routing.

**Gate 3b:** PR #1084 CI 4/4 green at attempt 1 (run 50313134215, head `5a007a7d`). The fence ran at `5731ec63`; the head adds only the two plan files (`git diff` outside `design_docs/` empty). MERGEABLE/CLEAN; closing-keyword scan 0 (control 1) on the commit messages, title and body; secret scan clean on the changed files, messages and body (6 files, `verdict=clean`, `control=ok`). Merged with `--match-head-commit` → `78e97b6779bb1cb759f878a54858f9cf7275006d`; the merge tree equals the PR head tree. Dev CI on the merge 4/4 green at attempt 1 (run 50317673509).

**Ruled out:**
- That the 26-line delivery skipped a witness. Every table row's assertion is present, every plan mutant kills on its own child, and the judge found nothing the plan asks for missing.
- That the rollback `WHEN` is decorative (the judge's and the executor's reading). A skip-consume mutant separates the two forms.
- That the executor's mutant log could stand as evidence. It piped through `head`; the controller re-measured with rc captured.
- That a cross-vendor judge needed the Agent tool. The resolver's answer was a provider pin, so the pi recipe is the routing table's path.

**Retro:**
- **A fixture's guard clause needs a mutant that only the guard can catch.** Both the executor and the judge removed the `WHEN` and saw the child still pass, and concluded it was not load-bearing. The right control is a production mutant that changes the state the guard reads (here, skipping consumption); without it, a clause that encodes an ordering property reads as decoration.
- **E5(c)'s rate is an upper bound.** 15 lines per child was measured on children that each built their own durable comparison; children that reuse a finished harness cost about 6.5. Re-estimating S2c5–S2c9 should count new helpers separately from children.
- **A judge's disposable copies have a cost outside the judge.** Twelve full-tree copies under `.judge/` turned the wrapper's per-file fingerprint into ~24 minutes of wall time. The fix belongs to the harness (ticket filed); a directive could also ask the judge to delete its copies before it ends, but that would only hide the defect.

**Next:** row 269 **S2c′ · S2c5** executor (transactional heartbeat, plan 143 = 32 production + 111 test; re-estimate at E5(c) — counting new helpers apart from reused-harness children — and re-split over 225 before routing; codex `gpt-6.2-sol` if back in ration). Runner: `world-iter558/run-scratch/outside-s2.sh` (add a `named-s2c5` leg; re-pin `BASE_SHA` to the record merge; copy `run-scratch/probe/` with the script). Keep-markers: `world-iter557` (S2c4 evidence) and `world-iter558` (current runner, S2c4b evidence).

## 559 — 2026-12-18 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2c′ · S2c5 LANDED (PR #1086): the transactional heartbeat check `onboardingRunner` + `TestOnboardingClaim/runner` (15 children), 205 of 225 (plan 143, E7 ~210); executor `claude-sonnet-5-5` (codex over ration); judge Agent opus r1 PASS 95, 0 blocking, its F1 witness gap controller-reproduced and bound to S2c6; amendments E7–E8 [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a S2c′ opens: the onboarding claim can now check, on the caller's own transaction, that the live runner heartbeat belongs to the expected owner and generation and is ready for the action's kind. Nothing calls it yet (S2c6+ wire it into the claim).

**Pick.** Row 269 S2c′ · S2c5 executor. It was 558's **Next**, P1 in Mark's holiday reorder (#1040), and first in the 2026-12-15 directive order.

- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 0 OPEN (`mission_decisions.sh --check`: valid, 134 rows).
- **Gate 0:**
  - Stamped first. `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 holds 1 allowlisted directive, already processed (id `IC_kwDOThhN288AAAABzJjpCg`). 0 are new.
  - Step 6a: rc 0, 0 crash notices since the watermark (single-watermark DEGRADED read, as at 543–558).
  - Inbox: `mission-world` 0 unread.
  - Skill: the resolved symlink equals origin on SKILL.md and all 13 resource files (per-file `cmp`).
  - Not a rotation week (#1002, week of 2026-12-14).
- **Gate 1:** local dev `78b02165` was one merge behind origin/dev `6b6fd756` (558's record merge #1085), so state was read from origin. Dev CI on `6b6fd756`: 4/4 green. Open PRs from the account: #1028 and #1027 (attended website branches), neither touching `host/` or the plan.
  - Non-loop merges since 2026-12-17: #1061 and #1062 are in the log; **#1057** (`docs/ratify-row-294-proxy`) has no log mention and was not mapped this fire (docs-only, attended; noted, not a pick).
- **Orphan traces:** none. No `world-iter559` state existed before this fire; no branch, PR or commit named S2c5.
- **Re-measure before routing:** every non-`design_docs/` path at `6b6fd756` equals S2c4b's fenced commit `5731ec63` (`git diff --quiet`, rc 0; control `78b02165..6b6fd756` rc 1). `OperatorHeartbeat.Available` and its H rows sit at `operator_runner.go:24–29` as the plan cites; no S2c5 file existed.
- **E7 (re-estimate before routing, per E5(c) and 558's retro):** 32 production + 2 helpers (~25) + 15 children at ≈10 each ≈ 210, under the 225 re-split line, so S2c5 routed whole, with a stated split point (`runnerRun` + group A first) if it ran over.

**Routing evidence:**
- **Bases.**
  - Gate 1 base `6b6fd7562a8fee8413b25ae19036a55e47e433f9`@2026-12-18T15:51:44Z. Exec slot `exec-1` on branch `sprint/world-iter559-row269-s2c5`, base slot `base-1` and judge slot `judge-1` acquired at it (judge slot re-pointed at the fenced commit `af22040b`).
  - Gate 3b targets: PR head `21a43a781f20f1857b3cf6750fda0ce462a4a74e`, then merge `8feecf971cf19b8c426dc8798286790d4b7c4784`.
  - Gate 4 base=8feecf971cf19b8c426dc8798286790d4b7c4784@2026-12-18T16:41:07Z.
- **Resolver (driver env):**
  - executor: `resolve-role-spawn.sh executor` → `recipe claude:claude-sonnet-5-5 declared:provider-pin` (`MISSION_ROUTING_NOTE`: codex probe rc 75 for planner and executor, quota observation stale);
  - evaluator: `reroute opus generator-equals-judge`. `MISSION_OVER_RATION` = `codex openrouter`, so the 557–558 minimax pi lane was not offered; the reroute target `opus` is an Agent-tool lane and was used as printed.
  - No designer or planner was due (the S2c′ rows are in the 553 plan; E7 is a controller re-estimate).
- **Executor:** `claude-sub -p --model claude-sonnet-5-5` through `mission_scoped_run.sh claude-role`, `--permission-mode bypassPermissions`, stdin closed, directive asserted ≥200 B (`exec-scratch/directive-run1.md`, 17,266 B), cap 1,800 s. Probe rc 0 (`ok`). Run: rc 0, not capped, 485 s, 16 turns, `STATUS: DONE`, no git writes; snapshot files `cmp`-identical to the tree; only the two new files untracked.
- **Evaluator:** Agent tool, `general-purpose`, model `opus`, in slot `judge-1` at `af22040b`, brief `judge-scratch/directive-r1.md` (the plan's S2c5 table and E1(a), not the executor's report). 462 s, 29 tool uses, 128,652 tokens, report `judge-1/.judge/REPORT-r1.md`.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `claude:claude-sonnet-5-5` 1,186,561 (30 in + 86,213 cache-create + 1,077,199 cache-read + 23,119 out, from the JSON `modelUsage`; list-price $0.68, subscription so $0 metered) · evaluator Agent `opus` 128,652 (subscription).
- **Metered:** $0 of the $5 budget.
- **Operator's standing request met.** It asks for the Agent tool for each role exactly as the routing table specifies. The resolver answered `recipe claude:claude-sonnet-5-5` for the executor, which the routing table runs through its lane recipe (the Agent tool is not a valid path for a `provider:model` lane), and `reroute opus` for the evaluator, which is an Agent-tool lane: the judge was spawned with the Agent tool on `opus`. Generator (sonnet) ≠ judge (opus). No role failed to spawn; no fallback was used.

**What landed (PR #1086; commits `af22040b` S2c5, `21a43a78` plan note; merge `8feecf971cf19b8c426dc8798286790d4b7c4784`):**
- **`host/store/onboarding_runner.go` (+32, new):** `onboardingRunner(ctx, tx, runner, action, now)` reads the singleton heartbeat on the caller's transaction through the package constant `onboardingRunnerSelect` (`… WHERE singleton = 1 AND readiness = ?`, bound to the action's kind). No row → `ErrOperatorRunner`; any other error propagates; a different owner or generation, or `!h.Available(build, kind, now)`, → `ErrOperatorRunner`. No `c.db`, no new context root, no caller outside tests.
- **`host/store/onboarding_claim_test.go` (+173, new):** `TestOnboardingClaim/runner`, 15 children (absent, fault, paused, kind, wildcard, owner, generation, stale, skew, protocol, build, empty, zero, fresh, now). The `runnerRun` helper publishes a heartbeat, applies a tx-local edit and asserts `total_changes()` unchanged around every call (E2(a)); `bySelection` drives the SELECT constant directly for `paused`, `kind` and `wildcard`.
- **Plan:** "S2c5 result, judge r1 and amendments E7–E8" and JSON `.controller_amendments[]` E7, E8.
- **Size:** 205 against 225 (plan 143; E7 ~210). S2c′ stands at **205 of 1,000**.
- **Executor evidence (claims, then checked):** all 8 plan new-function edits and all 9 E1(a) H rows killed (each H row also fails `TestOperatorRunnerUnavailable`), plus 2 own mutants and an `executions++` fence control; 35 `onboarding_gate` lines `true`; `-count=10` and `-race -count=2` green.

**Controller checks:** the executor's snapshot `cmp`-identical to the tree; hashes `onboarding_runner.go` `bd8c6c8a…`, `onboarding_claim_test.go` `1747e6fa…`; closing-keyword scan 0 (control 1) on both commit messages and the PR title/body; secret scan clean (`verdict=clean`, `hits=0`, `control=ok`) on the changed files, messages and body.
- **Judge F1 reproduced** (`ctl-scratch/j5.sh`, disposable copy, restore identical): control rc 0; mutant J5 (`h.Owner != runner` → nonce differs `||` stored generation below expected) rc 0 on `runner/generation` and on the whole parent; with the judge's one-row fix (`runnerRun(t, pp, pp, 0, "UPDATE operator_runner_state SET generation = 2", nil, false)`) rc 1 at `:135`.

**Runner:**
- `world-iter559/run-scratch/outside-s2.sh` is 558's runner re-pinned to `6b6fd756`, with `probe/` copied, two new legs (`named-s2c5`: the S2c4 set + `TestOnboardingClaim`, `TestOperatorRunnerUnavailable`, `TestOperatorDerivationLaws` and the 16 family names; `named-s2c5a`), the two new files in `TOUCHED`, and `race` naming `TestOnboardingClaim`.
- **Base negative control** (`base-1` at `6b6fd756`): `named-s2c5-store` rc 3 with exactly the 17 `TestOnboardingClaim` names missing (422 passes); `named-s2c4` (410) and `no-onboarding-caller` green. Sketch 186/186.
- **Commit fence** at `af22040b` (`legs1`): Gc plus `verify_ail` (36 s), `broker-guard` (41), `boundary` and `build`, every leg rc 0; `named-s2c5-store` 439 passes, `race` 404.
- `legs2` at `af22040b`: `verifygate` rc 0, 238 s (load ~11). The `daemon`, `cmdworldd` and `all` legs did not run this fire: S2c5 touches only `host/store`, which the fence covers whole, and CI runs the full `go test ./...`.

**Judge r1 (Agent `opus`): PASS 95, 0 blocking, 5 non-blocking** (fidelity 23, gates 20, mutation 23, size 14, safety 15).
- It re-derived every mutant from the plan text: all 8 new-function edits and all 9 H rows killed on their named children, and 12 of its own.
- **F1 (witness gap):** `generation` tests only an expected generation above the stored one; J5 survives. Controller-reproduced (above). → **E8(a)**: S2c6 adds the fix row.
- **F2:** `fixture row for %q` mislabels the positive direct selection under the `<>` mutant (still a kill). → **E8(a)**: rename to `selection of %q` in S2c6.
- **F3:** J4 (`a.Kind` → `h.Readiness`), J8 (drop `singleton = 1`) are equivalent; J7 (`WithoutCancel`) is killed by the context-roots census, as at E5(d).
- **F4:** with `TMPDIR` under `.judge/`, `TestProductionGoSurface` fails on Go's `_testmain.go`; a `GOTMPDIR` outside the tree fixes it. → **E8(b)**: judge directives set `GOTMPDIR` outside the worktree.
- **F5:** ~4 lines of overlap between `stale`/`fresh` and `skew`/`now`. No change.
- **E8(c):** S2c6 routes against 795 of S2c′ after its own E5(c) re-estimate.

**Gate 3b:** PR #1086 CI 4/4 green at attempt 1 (run 50336254395, head `21a43a78`). The fence ran at `af22040b`; the head adds only the two plan files. MERGEABLE/CLEAN; closing-keyword scan 0 (control 1) on the commit messages, title and body; secret scan clean on the changed files, messages and body (`verdict=clean`, `control=ok`). Merged with `--match-head-commit 21a43a78…` → merge `8feecf971cf19b8c426dc8798286790d4b7c4784`, whose tree equals the PR head tree (`0bf6358f`). Dev CI on the merge: 4/4 green at attempt 1 (run 50340693196).

**Ruled out:**
- That S2c5 needed a pre-routing split. E7's re-estimate (~210) held: 205 delivered.
- That F1 blocks. The plan's row ("expected generation alone refuses") and its mutant are both met; J5 is an extra direction, fixed in S2c6 for one line rather than a re-route.
- That `TestOperatorRunnerUnavailable` / `TestOperatorDerivationLaws` were absent (a `git grep` with `\b` and `\|` returned nothing). A plain `func TestOperator` grep found both (`operator_runner_test.go:10`, `operatorderive_drift_test.go:43`): an instrument failure, not a false premise.

**Retro:**
- **A BSD grep pattern with `\b` and `\|` can return a false "absent".** Twice now the controller's shell tools have differed from GNU (BSD sed in the executor's control here, `\b` in a pattern). A premise check that finds nothing needs a plain-string control before it is believed.
- **A judge's scratch inside the worktree is scanned by the worktree's own gates.** `TestProductionGoSurface` walks the tree, so `TMPDIR` under `.judge/` reads as a production file. The brief now puts `GOTMPDIR` outside (E8(b)).
- **One-direction witnesses.** The `generation` child proved "different generation refuses" with one inequality only; a mutant that accepts the other direction survives. Equality rows should witness both sides when the field is ordered.

**Next:** row 269 **S2c′ · S2c6** executor (re-estimate at E5(c) first, against 795 of S2c′; carry E8(a): F1's `generation` row and F2's message rename). Runner: `world-iter559/run-scratch/outside-s2.sh` (re-pin `BASE_SHA` to the record merge; copy `run-scratch/probe/`; add a `named-s2c6` leg; keep `OLDER_SHA` at `ffb2a018`); judge directives set `GOTMPDIR` outside the worktree (E8(b)).

## 560 — 2026-12-18 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2c′ · S2c6a LANDED (PR #1088): public `ClaimOnboarding` on one transaction + the claim writer in the census + eight group-A `TestOnboardingClaim/claim` children, 193 of 225 after a pre-routing split (E9); executor `claude-sonnet-5-5` (codex over ration); judge Agent opus r1 PASS 94, 0 blocking, its F1 witness gap controller-reproduced and bound to S2c6b; amendments E9–E10 [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a S2c′ advances: a confirmed onboarding action can now be claimed, once, by the runner whose heartbeat is current, on one transaction (`confirmed → claimed`, owner persisted). Nothing calls it yet; S2c6b adds the remaining 14 claim witnesses, then S2c7 cancellation.

**Pick.** Row 269 S2c′ · S2c6 executor. It was 559's **Next**, P1 in Mark's holiday reorder (#1040), and first in the 2026-12-15 directive order.

- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 0 OPEN (`mission_decisions.sh --check`: valid, 134 rows; `--open` empty).
- **Gate 0:**
  - Stamped first. `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 holds 1 allowlisted directive, already processed (id `IC_kwDOThhN288AAAABzJjpCg`). 0 are new.
  - Step 6a: rc 0, 0 crash notices since the watermark (single-watermark DEGRADED read, as at 543–559); 0 transcript notices in window.
  - Inbox: `mission-world` 0 unread.
  - Skill: the resolved symlink equals origin on SKILL.md and all 13 resource files (per-file `cmp`); no CWD-relative copy exists.
  - Not a rotation week (#1002, week of 2026-12-14).
- **Gate 1:** local dev `78b02165` was three merges behind origin/dev `53c2c937` (#1085, #1086, #1087), so state was read from origin. Dev CI on `53c2c937`: 4 check runs, none non-green. Open PRs from the account: #1028 and #1027 (attended website branches), neither touching `host/` or the plan.
- **Orphan traces:** none. No `world-iter560` state existed before this fire; no branch, PR or commit named S2c6.
- **Re-measure before routing:** every non-`design_docs/` path at `53c2c937` equals S2c5's fenced commit `af22040b` (`git diff --quiet`, rc 0; control `6b6fd756` rc 1). `confirmOnboardingCAS`, `beginOnboardingWrite`, `onboardingWriteRow` and `onboardingRunner` sit where the directive cites them; no `onboarding_claim.go` existed.
- **E9 (re-estimate before routing, per E5(c)/E8(c)):** production 58 + registration 6 + E8(a) 3 + a claim helper ~35 + 23 children at ~10 ≈ 330, over the 225 re-split line. S2c6 was split before routing at whole table rows: S2c6a = production, registration, E8(a), helpers and the eight group-A children (`profile-propose preset-create cancelled requested decode hash offline ignore`, the method's own guards and its success/commit witnesses, est. ~205); S2c6b = the other 14 (`key revision digest state early due swept expiry deadline old reader begin missing foreign`).

**Routing evidence:**
- **Bases.**
  - Gate 1 base `53c2c9372289c6f0d3139fcc9639093833959db0`@2026-12-18T17:51:38Z; Gate 3 `snap` equal. Exec slot `exec-1` on branch `sprint/world-iter560-row269-s2c6a`, base slot `base-1` at it; judge slot `judge-1` at the fenced commit `4c3f3b3e`.
  - Gate 3b targets: PR head `18f4682dbc35366ae3010bc729ed0494a1a9abff`, then merge `0d20e496c530d50633988fa0587cd9f2bac03e7f`.
  - Gate 4 base=0d20e496c530d50633988fa0587cd9f2bac03e7f@2026-12-18T18:50:03Z.
- **Resolver (driver env):**
  - executor: `resolve-role-spawn.sh executor` → `recipe claude:claude-sonnet-5-5 declared:provider-pin` (`MISSION_ROUTING_NOTE`: codex probe rc 75 for planner and executor, quota observation stale);
  - evaluator: `reroute opus generator-equals-judge`. `MISSION_OVER_RATION` = `codex openrouter`, so no pi/openrouter lane was offered; the reroute target `opus` is an Agent-tool lane and was used as printed.
  - No designer or planner was due (the S2c′ rows are in the 553 plan; E9 is a controller re-estimate and split).
- **Executor:** `claude-sub -p --model claude-sonnet-5-5` through `mission_scoped_run.sh claude-role`, `--permission-mode bypassPermissions`, stdin closed, directive asserted ≥200 B (`exec-scratch/directive-run1.md`, 21,366 B), cap 1,800 s. Probe rc 0 (`ok`). Run: rc 0, not capped, 318 s, 33 turns, `STATUS: DONE`, no git writes; snapshot files `cmp`-identical to the tree; exactly the three planned files changed.
- **Evaluator:** Agent tool, `general-purpose`, model `opus`, foreground, in slot `judge-1` at `4c3f3b3e`, brief `judge-scratch/directive-r1.md` (the plan's S2c6 table, E9's split and E8(b)'s `GOTMPDIR` rule; no controller candidate findings). 476 s, 33 tool uses, 143,393 tokens, report `judge-1/.judge/REPORT-r1.md`.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `claude:claude-sonnet-5-5` 2,420,296 (60 in + 94,636 cache-create + 2,298,707 cache-read + 26,893 out, from the JSON `modelUsage`; list-price $0.88, subscription so $0 metered) · evaluator Agent `opus` 143,393 (subscription).
- **Metered:** $0 of the $5 budget.
- **Operator's standing request met.** It asks for the Agent tool for each role exactly as the routing table specifies. The resolver answered `recipe claude:claude-sonnet-5-5` for the executor, which the routing table runs through its lane recipe (the Agent tool is not a valid path for a `provider:model` lane), and `reroute opus` for the evaluator, an Agent-tool lane: the judge was spawned with the Agent tool on `opus`. Generator (sonnet) ≠ judge (opus). No role failed to spawn; no fallback was used.

**What landed (PR #1088; commits `4c3f3b3e` S2c6a, `18f4682d` plan note; merge `0d20e496c530d50633988fa0587cd9f2bac03e7f`):**
- **`host/store/onboarding_claim.go` (+53, new):** `(*Credentials).ClaimOnboarding(ctx, cas, runner, now)` — shared begin and lookup; `expired` / `onboardingExpired` → `ErrOperatorExpired` before readiness; `state != "confirmed"` → `ErrOperatorConflict`; strict `DecodeOnboardingAction` (error unchanged) and `sha256(envelope) != cas.Digest` → conflict; `onboardingRunner` on the tx; the private `claimOnboardingCAS` (the plan's literal UPDATE, `confirmed → claimed`, owner and owner generation bound, `generation + 1`, `operatorChangedOne`); commit. No `c.db`, no new context root, no production caller.
- **`host/store/onboarding_transition_drift_test.go` (+2):** the claim writer registered in `checkOnboardingWriters` (destination `claimed`, sources `confirmed`): five writers.
- **`host/store/onboarding_claim_test.go` (+137/−1):** `TestOnboardingClaim/claim` with the eight group-A children; every refusal compares `confirmCase.dump` plus `operator_runner_state` before and after (E2(a)); `decode`/`hash` drop `onboarding_immutable_review` in the fixture's own store to change the envelope. E8(a): `runner/generation` also refuses a stored generation above the expected one; `bySelection` reads `selection of %q`.
- **Plan:** "S2c6a result, judge r1 and amendments E9–E10" and JSON `.controller_amendments[]` E9, E10.
- **Size:** 193 against 225 (E9 ~205; plan 211 for all of S2c6). S2c′ stands at **398 of 1,000**.
- **Executor evidence (claims, then checked):** every plan-named S2c6a mutant killed on its named child, the E8(a) J5 mutant surviving on the base test file and killed by the new row, both `sites` mutants and the `executions++` fence control red, the `begin` `WithoutCancel` edit named by `TestProductionContextRoots`; fence lines all `true` except `onboarding_gate TestOnboardingClaim`, which is `false` by construction under the split (the reduced 157-name gate is `true`); `-count=10` and `-race -count=2` green.

**Controller checks:** the executor's snapshot `cmp`-identical to the tree; hashes `onboarding_claim.go` `647f7f0a…`, `onboarding_claim_test.go` `3e08deab…`, `onboarding_transition_drift_test.go` `8ed0d1ec…`; closing-keyword scan 0 (control 1) on both commit messages and the PR body; secret scan clean (`verdict=clean`, `hits=0`, `control=ok`) on the five changed files, both messages, the PR title and body.
- **Judge F1 reproduced** (`ctl-scratch/f1.sh`, disposable copy of `4c3f3b3e`, restore sha-identical): control `^TestOnboardingClaim$/^claim$` rc 0; mutant `onboardingRunner(ctx, tx, OperatorOwner{Nonce: runner.Nonce, Generation: 1}, a, now)` rc 0 with 0 FAIL.

**Runner:**
- `world-iter560/run-scratch/outside-s2.sh` is 559's runner re-pinned to `53c2c937` (sha256 `b2619691…`), with `probe/` copied; new legs `named-s2c6a` (the `named-s2c5` set + `TestOnboardingClaim/claim` and its eight group-A children) and `named-s2c6` (all 23 claim names, for S2c6b); `onboarding_claim.go` in `TOUCHED`; `no-onboarding-caller` bounds `ClaimOnboarding` (at most one declaration, in `onboarding_claim.go`, no other reference, injected scan-only control); `build-pair` renames and injects `ClaimOnboarding`.
- **Base negative control** (`base-1` at `53c2c937`): `named-s2c6a-store` rc 3 with exactly the nine S2c6a names missing and `named-s2c6-store` rc 3 with exactly 23 (439 passes each); `named-s2c5` and `no-onboarding-caller` green (the injected `ClaimOnboarding` control hits 1); `build-pair` rc 3 on `ClaimOnboarding declaring files=0`. Sketch 186/186.
- **Commit fence** at `4c3f3b3e` (`legs1`): Gc plus `verify_ail` (33 s), `broker-guard` (41), `boundary`, `build`, `ripple` and `authority`, every leg rc 0; `named-s2c6a-store` 448 passes, `race` 413; `build-pair` refuses all five injected uses by name.
- `legs2` at `4c3f3b3e`: `verifygate` rc 0 (207 s, load ~9) and `older-reader` rc 0 (5/1 by design). The `daemon`, `cmdworldd` and `all` legs did not run this fire: S2c6a touches only `host/store`, which the fence covers whole, and CI runs the full `go test ./...`.

**Judge r1 (Agent `opus`): PASS 94, 0 blocking, 6 non-blocking** (fidelity 24, gates 20, mutation 22, size 14, safety 14).
- It ran `TestProductionGoSurface` before creating `.judge/` and kept `GOTMPDIR` outside the tree (E8(b)); every gate green.
- It re-ran every plan-named S2c6a kill from the plan text on its named child, the E8(a) mutant both ways (survives on the base test, killed at `:184`), all seven machine-plan `sites` edits and the `begin` census kill, and 19 mutants of its own (9 killed).
- **F1 (witness gap):** every claim fixture publishes owner `{runner, 1}`, so pinning the expected generation to 1 at the call site survives. Controller-reproduced (above). → **E10(a)**.
- **F2:** a `now+1` readiness clock survives (each probe publishes at age 0, as the plan prescribes); `now-1` is killed. → **E10(b)**.
- **F3:** the expiry-check and time-bind survivors are S2c6b's rows (`swept`, `expiry`/`due`, `due`, `early`).
- **F4:** the registered line is documentation (E4(a)). **F5:** ~8 shared lines in `decode`/`hash`. **F6:** the executor's report is terse; every claim checked reproduced.
- **E10(c):** S2c6b routes against 602 of S2c′ after its own E5(c) re-estimate.

**Gate 3b:** PR #1088 CI attempt 1 read 3/4: `go race gate` red on row 265's known flake alone (`TestCommitInvocationReceiptIdentity/A_landed_uncertain_then_B_on_top`, `commit_budget_test.go:323` HeadConflict, `FAIL host/daemon 670.9 s`; the two `DATA RACE` warnings in that log are the race detector's known-positive control); S2c6a touches only `host/store`. `rerun --failed` → attempt 2 4/4 green (run 50358359155, head `18f4682d`). MERGEABLE/CLEAN; closing-keyword scan 0 (control 1) on the commit messages and the PR body; secret scan clean on the changed files, messages, title and body (`verdict=clean`, `control=ok`). Merged with `--match-head-commit 18f4682d…` → merge `0d20e496c530d50633988fa0587cd9f2bac03e7f`, whose tree equals the PR head tree (`fc42abe2`). Dev CI on the merge (run 50364699850) attempt 1 read 3/4: `go race gate` red on row 266's known flake alone (`TestFinishConfirmOnSurfaceDispatchesTheNamedDecision`, `episode_finish_surface_rig_test.go:410` "1 decisions (1 named sha256:3a626484…)", `FAIL cmd/ailang-worldd 499.0 s`; S2c6a does not touch `cmd/ailang-worldd`, and the same tree was race-green on the PR at attempt 2). `rerun --failed` → attempt 2 4/4 green. Both flakes are recorded on their rows (265 instance 10, 266 iteration-560 instance).

**Ruled out:**
- That S2c6 could route whole. E9's estimate (~330) was over the 225 line; the delivered S2c6a (193 for 8 of 23 children plus all production) bears it out.
- That the `cancelled`/`requested` plan mutant needs a direct-SQL witness inside S2c6a. With a ready heartbeat the SQL `state = 'confirmed'` predicate also returns the conflict, so the no-heartbeat probe is the kill (`:244`, `:248`, judge-reproduced); the direct WHERE probes are S2c6b's `state`/`key`/… rows.
- That the `hash` refusal could be coming from SQL `digest = ?`. The fixture keeps the original digest column, so with the hash check removed the claim succeeds (`:289`, judge-reproduced).

**Retro:**
- **The per-child rate held as an upper bound again.** S2c6a's test cost was ~12 lines per child including the claim helper, under E5(c)'s ~15; splitting before routing kept the run inside the cap with no controller-side commit split (contrast S2c4 at 358).
- **A uniform fixture value hides a whole class of call-site mutants.** Every claim fixture used owner generation 1, so any edit that pins the expected generation to 1 is invisible. Same family as 559's one-direction witness: when a value flows from fixture to assertion unchanged, vary it away from the default at least once.
- **Over-ration lanes narrowed the judge pool to one model.** Three iterations running (557 minimax, 558 minimax, 559–560 opus) the judge moved with the ration state; generator ≠ judge held each time.

**Next:** row 269 **S2c′ · S2c6b** executor (re-estimate at E5(c) first, against 602 of S2c′; the 14 remaining claim children with their table mutants, plus E10(a) a non-1 owner generation claim and E10(b) an age-9 success). Runner: `world-iter560/run-scratch/outside-s2.sh` (re-pin `BASE_SHA` to the record merge; copy `run-scratch/probe/`; its `named-s2c6` leg is the S2c6b leg; keep `OLDER_SHA` at `ffb2a018`); judge directives keep `GOTMPDIR` outside the worktree (E8(b)). S2c6b is the S2c6 exit: run the U legs (`daemon`, `cmdworldd`, `all`) too.
