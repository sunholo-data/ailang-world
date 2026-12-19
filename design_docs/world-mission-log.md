# Ailang World Mission — iteration log

Append-only. One entry per outer-loop iteration. Newest at the bottom.

---

> **Older entries are ARCHIVED.** This file holds the newest 20. The full record of every
> iteration is in `world-mission-log-archive.md`, and a one-line index of ALL of them —
> the thing to grep before picking work, so the loop never repeats itself — is in
> `world-mission-index.md`.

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

## 561 — 2026-12-18 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2c′ · S2c6b LANDED (PR #1090): the fourteen remaining `TestOnboardingClaim/claim` children and the two E10 children, +219 test-only, S2c6 COMPLETE, S2c′ 617 of 1,000; executor `claude-sonnet-5-5` (codex over ration); judge Agent opus r1 PASS 92, 0 blocking, its N1 confirmed from the executor's own log; amendment E11 [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a S2c′ advances: checkpoint S2c6 (claim and expiry) is complete. Every claim WHERE predicate now has a direct zero-change witness and a public-path probe, expiry and sweep are witnessed on the claim path, the access matrix runs on the claim method, and the two witness gaps the 560 judge found (owner generation ≠ 1, heartbeat age 9) are closed. Next is S2c7 (cancel before claim).

**Pick.** Row 269 S2c′ · S2c6b executor. It was 560's **Next**, P1 in Mark's holiday reorder (#1040), and first in the 2026-12-15 directive order.

- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 0 OPEN (`mission_decisions.sh --check`: valid, 134 rows).
- **Gate 0:**
  - Stamped first. `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 holds 1 allowlisted directive, already processed (id `IC_kwDOThhN288AAAABzJjpCg`). 0 are new.
  - Step 6a: rc 0, 0 crash notices since the watermark (single-watermark DEGRADED read, as at 543–560); 0 transcript notices in window.
  - Inbox: `mission-world` 0 unread.
  - Skill: the resolved symlink equals origin on SKILL.md and all 13 resource files (per-file `cmp`); no CWD-relative copy exists.
  - Not a rotation week (#1002, week of 2026-12-14).
- **Gate 1:** local dev `78b02165` was six merges behind origin/dev `7170165e`, so state was read from origin. Dev CI on `7170165e`: 4 check runs, none non-green (attempt 2; attempt 1's row 297 flake is recorded on row 297 this iteration). Open PRs from the account: #1028 and #1027 (attended website branches), neither touching `host/` or the plan.
- **Orphan traces:** none. The `plan-1` slot's dirty S2c plan files are the 553 planner's output, already on origin; no branch, PR or commit named S2c6b existed.
- **Re-measure before routing:** every non-`design_docs/` path at `7170165e` equals S2c6a's fenced commit `4c3f3b3e` (`git diff --quiet`, rc 0; control `53c2c937` rc 1). The functions and lines the directive cites were read at `7170165e`.
- **E10(c) re-estimate:** a direct-writer helper ~20, 14 children at ~6–12, E10 ~17 ≈ 160, under 225, so S2c6b routed whole with a pre-declared split order (E10; direct-writer group; `swept expiry`; access matrix). Delivered 219.

**Routing evidence:**
- **Bases.**
  - Gate 1 base `7170165e05d92f1ab4088e82e1b0342ffdb10254`@2026-12-18T20:29:18Z; Gate 3 `snap` equal. Exec slot `exec-1` on branch `sprint/world-iter561-row269-s2c6b`, base slot `base-1` at it; judge slot `judge-1` at the fenced commit `603b6027`.
  - Gate 3b targets: PR head `5f48b11b722de2ffab1af97c1c68c91fc385554d`, then merge `8b55808536d15f0cf9031c101c1aae9b860c4c94`.
  - Gate 4 base=8b55808536d15f0cf9031c101c1aae9b860c4c94@2026-12-18T21:27:03Z.
- **Resolver (driver env):**
  - executor: `resolve-role-spawn.sh executor` → `recipe claude:claude-sonnet-5-5 declared:provider-pin` (`MISSION_ROUTING_NOTE`: codex probe rc 75 for planner and executor, quota observation stale);
  - evaluator: `reroute opus generator-equals-judge`. `MISSION_OVER_RATION` = `codex openrouter`, so no pi/openrouter lane was offered; the reroute target `opus` is an Agent-tool lane and was used as printed.
  - No designer or planner was due (the S2c6 rows are in the 553 plan; the re-estimate is a controller step).
- **Executor:** `claude-sub -p --model claude-sonnet-5-5` through `mission_scoped_run.sh claude-role`, `--permission-mode bypassPermissions`, stdin closed, directive asserted ≥200 B (`exec-scratch/directive-run1.md`, 20,647 B), cap 1,800 s. Probe rc 0 (`ok`). Run: rc 0, not capped, 425 s, 21 turns, `STATUS: DONE`, no git writes; snapshot `cmp`-identical to the tree; exactly the one planned file changed.
- **Evaluator:** Agent tool, `general-purpose`, model `opus`, foreground, in slot `judge-1` at `603b6027`, brief `judge-scratch/directive-r1.md` (the plan's S2c6 table and S2c4 access matrix, E9–E10, E8(b)'s `GOTMPDIR` rule; no controller candidate findings). 626 s, 34 tool uses, 128,182 tokens, report `judge-1/.judge/REPORT-r1.md`.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `claude:claude-sonnet-5-5` 1,693,345 (42 in + 93,350 cache-create + 1,570,856 cache-read + 29,097 out, from the JSON `modelUsage`; list-price $0.82, subscription so $0 metered) · evaluator Agent `opus` 128,182 (subscription).
- **Metered:** $0 of the $5 budget.
- **Operator's standing request met.** It asks for the Agent tool for each role exactly as the routing table specifies. The resolver answered `recipe claude:claude-sonnet-5-5` for the executor, which the routing table runs through its lane recipe (the Agent tool is not a valid path for a `provider:model` lane), and `reroute opus` for the evaluator, an Agent-tool lane: the judge was spawned with the Agent tool on `opus`. Generator (sonnet) ≠ judge (opus). No role failed to spawn; no fallback was used.

**What landed (PR #1090; commits `603b6027` S2c6b, `5f48b11b` plan note; merge `8b55808536d15f0cf9031c101c1aae9b860c4c94`):**
- **`host/store/onboarding_claim_test.go` (+219/−0):** helpers `direct` (`claimOnboardingCAS` on a rolled-back writer tx; a miss changes no row by the tx's `total_changes()`, leaves the row identical and is the typed conflict, never a SQLite code; a hit changes one row), `state` (raw state and `terminal_at`) and `expire` (`sweepOnboardingActions` at 1600, count 1, commit, `expired` at 1600). Children: `key`/`revision`/`digest` (one table-driven loop, names unchanged), `state`, `early`, `due` (direct miss + hit neighbour + public probe); `expiry` (refused at 1600, raw row still `confirmed` until the sweep) and `swept` (refused at 1599 after the sweep; unswept twin claims); `deadline`, `old`, `reader`, `begin`, `missing`, `foreign` (the S2c4 access matrix on `ClaimOnboarding`); E10(a) `generation` (a second `beat` republishes at owner generation 2; expected 3 and 1 refuse with `ErrOperatorRunner`; the exact owner claims; owner generation 2 persisted at generation 3); E10(b) `aged` (age 9 claims; an age-10 twin refuses). `onboarding_claim.go` unchanged.
- **Plan:** "S2c6b result, judge r1 and amendment E11" and JSON `.controller_amendments[]` E11.
- **Size:** 219 against 225 (re-estimate ~160; plan 211 for all of S2c6, delivered 412 across S2c6a+b). S2c′ stands at **617 of 1,000**.
- **Executor evidence (claims, then checked):** every plan-named S2c6b edit killed on its named child (`state`'s relaxed UPDATE observed as SQLite 1811 at `:399`); the `begin` `WithoutCancel` edit survives the child and is killed by `TestProductionContextRoots` (E5(d)); the three E10 mutants survive the base test file and die at `:513`, `:516`, `:522`; two own mutants killed; fence lines all `true` including `onboarding_gate TestOnboardingClaim` (all 23 names); `-count=10`, `-race -count=2`, whole `./host/store` and `-race -run ^TestOnboarding` green.

**Controller checks:** the executor's snapshot `cmp`-identical to the tree and sha256 `c4485f8e…` equal to the committed file; the diff read in full (test-only, one file); closing-keyword scan 0 (control 1) on both commit messages and the PR body; secret scan clean (`verdict=clean`, `hits=0`, `control=ok`) on the branch patch, both messages and the PR body.
- **Judge N1 confirmed from the executor's own log:** `exec-scratch/mut_c.out` credits `missing sql.ErrNoRows` as KILLED with the diagnostic `onboarding_claim_test.go:485: sql: no rows in result set`, and `:485` is `k := newConfirmCase(t, pp)`; the fixture's admission relies on `ErrOperatorMissing` (`onboarding_actions.go:145`). Same line class at `onboarding_confirm_test.go:353`. → E11(a).

**Runner:**
- `world-iter561/run-scratch/outside-s2.sh` is 560's runner re-pinned to `7170165e`, with `probe/` copied; new leg `named-s2c6b` (the `named-s2c6` set, all 23 claim names, + `claim/generation` and `claim/aged`).
- **Base negative control** (`base-1` at `7170165e`): `named-s2c6b-store` rc 3 with exactly the 16 new names missing (448 passes); `named-s2c6a`, `no-onboarding-caller` and `build-pair` green. Sketch 186/186.
- **Commit fence** at `603b6027` (`legs1`): Gc plus `verify_ail` (53 s), `broker-guard` (41), `boundary`, `build`, `ripple` and `authority`, every leg rc 0; `named-s2c6b-store` 464 passes with all 25 claim names, `race` 429.
- **U legs** at `603b6027` (`legs2`, the S2c6 exit): `verifygate` rc 0 (289 s, load ~14), `older-reader` rc 0 (5/1 by design), `daemon` rc 0 (451 s), `cmdworldd` rc 0 (462 s); `all` (`go test ./...`, 779 s) rc 1 on row 289's load-bound flake alone: `host/verifygate` `TestMissionConfigDefaultFlowIntegration/{valid,invalid}_ledger` `mission_config_gate_test.go:286` "default-flow fixture timed out" (0 `host/verifygate` lines in the diff; load ≈5–15 during the leg). Alone at load ≈7 it was rc 0 on the candidate (9.7 s) and on base `7170165e` (9.3 s); the whole-`verifygate` leg on the same commit was rc 0 and PR CI ran the same package green. Recorded on row 289.

**Judge r1 (Agent `opus`): PASS 92, 0 blocking, 5 non-blocking** (fidelity 24, gates 20, mutation 23, size 12, safety 13).
- It ran `TestProductionGoSurface` before creating `.judge/` and kept `GOTMPDIR` outside the tree (E8(b)); every gate green (271 PASS in the six-test `-v` run; `TestOnboardingClaim` 42 entries).
- It re-ran every plan-named S2c6b edit from the plan text on its named child, the three E10 mutants both ways, the keyed-lookup edit (killed `:439`), and 12 production mutants of its own (all killed) plus 4 test weakenings.
- **N1:** the H edit `onboarding_actions.go:48` is credited as a `missing` kill at a setup line (`:485`); no child can observe it. Confirmed by the controller (above). → **E11(a)**.
- **N2:** `direct` names the SQLite code but does not pin 1811 (observed 1811 under the `state` mutant). The preamble's requirement is met.
- **N3:** 219 is about 60 over the re-estimate; ~10 lines shareable; no witness droppable. **N4:** the direct-miss double check is redundant against the WHERE mutants but required by E2(a). **N5:** the reopened owner-generation check is the only E10(a) bind witness.

**Gate 3b:** PR #1090 CI 4/4 green at attempt 1 (run 50386296821, head `5f48b11b`). MERGEABLE/CLEAN; closing-keyword scan 0 (control 1) on the commit messages and the PR body; secret scan clean on the branch patch, messages and body (`verdict=clean`, `control=ok`). Merged after the U legs (row 289's flake attributed) with `--match-head-commit 5f48b11b…` → merge `8b55808536d15f0cf9031c101c1aae9b860c4c94`, whose tree equals the PR head tree (`059770db`). Dev CI on the merge (run 50391838985) 4/4 green at attempt 1. No flake fired in CI this fire.

**Ruled out:**
- That S2c6b needed a split. The re-estimate (~160) and the delivery (219) both sat under 225.
- That the H edit at `onboarding_actions.go:48` is a claim-child kill (executor claim). Its only failure is fixture setup; the lookup-return edit at `onboarding_claim.go:28` (killed on `missing`'s own assertion at `:490`) is the missing-row witness.
- That the `begin` `WithoutCancel` edit needs a behavioural witness on the claim path. As at S2c4 (E5(d)), the cancellation surfaces at the next ctx-bound statement; the context-roots census names it.

**Retro:**
- **A mutant harness that credits any red as a kill will credit setup.** The executor's `mut.py` checked "the named child failed", and a fixture constructor inside the child is part of the child. The preamble already says setup earns no kill; the instrument did not enforce it. E11(a) asks every harness to reject a diagnostic at a fixture constructor. Same family as rule 3i (the kill column is a claim).
- **Closing a judge's witness gap with a dedicated child worked cleanly.** E10's three mutants were each proved in both directions (survive on the old file, die on the new), which is the shape that makes a gap closure checkable.
- **S2c′ will not hold S2c7–S2c9 at plan rates.** 617 used against S2c7 + S2c8 + S2c9 = 568 planned, and every checkpoint since S2c4 has run 1.5–2× plan. E11(b) makes S2c8 conditional on its own re-estimate, as E5(b) did for S2c5.

**Next:** row 269 **S2c′ · S2c7** executor ("Cancel before claim"; re-estimate at E5(c) first, against 383 of S2c′; reuse `direct`/`state`/`expire`; the cancel writer is the sixth; E11(a): record setup-only kills as such). Runner: `world-iter561/run-scratch/outside-s2.sh` (re-pin `BASE_SHA` to the record merge; copy `run-scratch/probe/`; add a `named-s2c7` leg; keep `OLDER_SHA` at `ffb2a018`); judge directives keep `GOTMPDIR` outside the worktree (E8(b)).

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
