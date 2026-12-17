# Ailang World Mission — iteration log

Append-only. One entry per outer-loop iteration. Newest at the bottom.

---

> **Older entries are ARCHIVED.** This file holds the newest 20. The full record of every
> iteration is in `world-mission-log-archive.md`, and a one-line index of ALL of them —
> the thing to grep before picking work, so the loop never repeats itself — is in
> `world-mission-index.md`.

## 524 — 2026-12-12 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S1b LANDED (PR #984): the shared seam (`proposalBytes`, `assembleProposal`, `goResolved`) and the generator core (`previewGoProposal`, `TestProfilePreview` O01 core through a direct call) in 215 of 250 lines; judge Agent `opus` PASS 93, 0 blocking [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a S1 is 2 of 4 checkpoints done (451 of the sprint's 1,000-line cap). Preview's bytes now come from the same builder `profile init` uses, and a test proves they equal real init's file byte for byte. The command arrives in S1c, and its checks in S1d.

**Pick:** row 269 Phase 2a S1b, which was 523's **Next** (row 273 S2h still waits on D-WORLD-148).
- **Clause map:** 1.0 clauses 1–7 MET; none UNMET, so no critical-path row competes.
- **Ledger:** 134 rows valid, 2 OPEN (D-WORLD-146, D-WORLD-148), unchanged.
- **Gate 0:** stamped first. `gh` = `sunholo-voight-kampff`, billing CLEAN, kill switch (`mission-world.disabled`) absent. Directives: #845 had 0 allowlisted comments of 43 (issue-scoped watermark absent, whole issue read). Step 6a: 0 crash notices; **1 transcript-scan notice** on #845 (in window, fire `world-1797098934-59409`, i.e. iteration 523; key names only in the private controlplane notice). `mission-world` inbox: 0 unread. No rotation due (#845 created Monday 2026-12-07, 43 comments).
- **Gate 1:** local dev `2c0291d7` was 5 commits behind origin/dev `cbb825cc` (523's two merges), so mission state was read from origin. No open PRs. Dev CI on `cbb825cc`: 4 checks, all success. The running skill is the resolved symlink target in the ailang checkout, read directly.
- **Already-landed check:** `git log origin/dev --grep=S1b` showed only row 273's 507 S1b and this plan's own commits. **Orphan traces:** none. Every mission slot held 523's landed work, with no tracked changes.
- **Reality check (controller, at `cbb825cc`):** `previewGoProposal|assembleProposal|proposalBytes|goResolved|pinnedGo` had 0 hits in `cmd/ailang-worldd/`; the control `goPreviewRefusal` had 13. The base's non-docs code is byte-identical to S1a's commit `b0808e8b` (`git diff b0808e8b cbb825cc -- . ':!design_docs'` = 0 lines), on which 523's whole-package legs were green.

**Routing evidence:** base=`cbb825cc705ceb48cd692739a03c73099a5dc868`@2026-12-12T22:09:57Z (Gate 1; the Gate 3 snap was identical, so no drift); Gate 3b target `fa2ba187fae5ea1a9ecf9de23f2e3b92e97356bd`@2026-12-12T22:48:56Z (this iteration's own merge); Gate 4 base=`fa2ba187fae5ea1a9ecf9de23f2e3b92e97356bd`@2026-12-12T22:49:04Z.
- **Resolver (driver env):** executor `recipe claude:claude-sonnet-5-5 declared:provider-pin` (codex over ration, per `MISSION_ROUTING_NOTE`). Evaluator `reroute pi:openrouter/minimax/minimax-m3 generator-equals-judge`, **but `openrouter` is in `MISSION_OVER_RATION` this fire** (`codex openrouter google`; it was `codex google` at 523). The next `MISSION_EVALUATOR_FALLBACK` entry, `claude:claude-sonnet-5-5`, is the executor's own model, so the judge went to the next one: **Agent `opus`**. There was no designer (design r2 quorum-reviewed at 521) and no planner (plan landed at 522).
- **Executor:** `claude-sub -p --model claude-sonnet-5-5` through `mission_scoped_run.sh claude-role` (probe `ok`), slot `exec-1` on `sprint/world-iter524-row269-s1b` at `cbb825cc`, bounded at 1,800 s. Result: rc 0, 231 s, 20 turns. Tokens: 32 in + 70,869 cache-create + 955,956 cache-read + 17,427 out (2,191 thinking). Subscription, so $0 metered. `STATUS: DONE`, no git writes, and `.snap/S1b/` was byte-identical to the tree (`cmp` ×4).
- **Evaluator:** Agent `opus` (`general-purpose`, foreground), own slot `judge-1` at `3f2d1ca1`: 577 s, 35 tool uses, 110,323 tokens. It restored its tree (`git diff --quiet` rc 0, porcelain empty). The harness blocked it from writing `.judge/REPORT.md`, so the controller saved its report to `~/.ailang/state/world-iter524/judge-REPORT.md`. Its mutant driver and per-mutant logs are in `/tmp/claude/`, and the controller read `mut-batch1.txt`/`mut-batch2.txt` (41 lines) against its summary before trusting it.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `claude:claude-sonnet-5-5` 1,044,284 · evaluator Agent `opus` 110,323.
- **Metered:** $0. Budget $5.
- **Operator's standing request met:** every role ran on the lane the routing table resolved. The executor used its `recipe` lane, so the Agent tool was not a valid path for it; the judge used the Agent tool (opus) after the resolver's reroute target was found over ration. The independent evaluator ran: generator `claude-sonnet-5-5`, judge `claude-opus-5-5`, a different model (same vendor, because the only other-vendor entry was over ration). No role failed to spawn.

**What landed (PR #984; commits `3f2d1ca1` S1b, `7d71b916` plan E12; merge `fa2ba187`):**
- `cmd/ailang-worldd/profile_init.go` (+42/−21): `proposalBytes` (marshal + `ParseExecProfile`), `assembleProposal` (the toolchain loop, with the resolver passed as a closure) and `goResolved` (the Go `initResolved` literal plus a `source` string for the note). Init's call sites use them. Init's parse-failure wording is re-ordered to the trial's form.
- `cmd/ailang-worldd/profile_init_test.go` (+2/−1): `TestProfileInitGoRepo` pins `"go: go env in the root gave GOROOT "` (M38 witness).
- `cmd/ailang-worldd/profile_preview.go` (+49/−4): `pinnedGo`, `previewRefusal`, `previewCheck`/`newPreviewCheck`/`refuse`, and `previewGoProposal`, which assembles and parses through init's builder. A failure is refused `unrepresentable` through `goPreviewRefusal`. The header says what S1b ships and that the command and its checks arrive in S1c–S1d.
- `cmd/ailang-worldd/profile_preview_test.go` (+95/−1): `previewFix`/`newPreviewFix`/`invocations` and `TestProfilePreview`. It asserts:
  - the expected bytes come from real init, and the counter reads 1, then 0;
  - preview equals init's file and ends in `}\n`;
  - the shared builder's bytes are equal too;
  - init's file is still equal when `go env` prints unclean paths;
  - a go-root containing `:` gives `unrepresentable`.

  The executor also removed a dangling trailing comment that S1a had left, which named the S1c quickstart test.
- Plan: section "S1b execution findings and amendment E12".
- Numstat: 63 + 3 + 53 + 96 = **215** own changed lines (cap 250, estimate 232). Sprint running total 451 of 1,000.

**Gates (executor, then controller outside any sandbox).**
- **Executor fast gate:** both `onboarding_gate` runs printed `true`. `^TestProfileInit` showed 10 top-level PASS, 18 PASS in all, 0 FAIL. fmt, vet, linux vet and the compile fence were clean. No-exec-site found 0 hits (control 2). Broker guard 41 PASS; context roots PASS.
- **Base legs** on a pristine `base` slot at `cbb825cc` (rule 3e), all rc 0: profileinit 18, broker-guard 41, context-roots, no-exec-site, boundary, fmt, vet, vet-linux, compile.
- **Controller legs** (runner `~/.ailang/state/world-iter524/run-scratch/outside-s1.sh`, re-pinned to base `cbb825cc`, with `profile_init_test.go` added to its fmt list) on `3f2d1ca1` at load 4–6, all rc 0:
  - named-s1b (2 PASS) and profileinit (18 PASS)
  - broker-guard (41 PASS) and context-roots
  - no-exec-site, boundary, fmt, vet, vet-linux, compile
  - whole `cmd/ailang-worldd`: `ok … 438.055s`, 0 FAIL

**Mutants.**
- **Executor** (on a scratch copy; control 20/0): M34 (4 killers), M35, M36, M37, M38, M19 and M17 were all killed, and each sole killer was as the plan said. The null mutant M28 survived. Its diff-anchored extras D2–D5 and D7–D10 were killed. D1 survived (the preview note's source string, which is discarded) and so did D6 (init's parse-failure suffix, which nothing pins).
- **Judge**, in its own slot: 41 instruments (control 20/0). All seven plan mutants died with the executor's counts, M01 died on the counter, and the null mutant survived. The guards are load-bearing: the byte compare is M19's only killer, and the `}\n` check is the only killer of a trimmed LF.
- **Judge survivors:**
  - **J16:** `refuse` hard-codes `unrepresentable` and survives, because S1b has one refusal path.
  - **J26:** `previewGoProposal` ignores its `project` argument and survives, because every success path uses `go-fixture`.
  - **J07–J09:** changing `GOPROXY`, or dropping `GOFLAGS`/`GOTELEMETRY`, survives.
  - Equivalent in S1b: J13, J15, J20 (D6), J21 (D1).

**Judge (Agent `opus`): PASS 93, 0 blocking.** Fidelity 23/25, gates 15/15, mutation 26/30, size/census 15/15, honesty 14/15. It built base and head `profile init` binaries and ran them on five fixtures. Bytes, stdout and exit codes were identical, except for the parse-failure stderr wording. Claims audit: the executor placed the quickstart test in S1d (the plan says S1c) and did not mention J16 or J26. Every other number matched.

**Controller check of the judge.** The findings were reproduced on scratch copies before acting on any of them (`~/.ailang/state/world-iter524/ctl-scratch/repro.sh`; head control 20/0; restores proved with `cmp`):
- **J26 reproduced** (`assembleProposal(project,` → `assembleProposal("go-fixture",`): 20/0, survives → **E12(a)** binds S1c to a second-project success comparison against real init.
- **J16 reproduced** (`goPreviewRefusal(c.f)` → `previewUnrepresentable` in `refuse`): 20/0, survives → **E12(b)** binds S1c to observe it killed by the argument rows (E11's class-string assertions).
- **J07 reproduced at head AND base** (`"GOPROXY": "off"` → `"direct"`): 20/0 at head, 19/0 at base. It predates S1 → **row 305** `w-profile-init-go-env-pins` (hygiene).
- **M37's killer nuance** (init's non-zero exit, not the final compare) was not re-measured. It does not change the verdict, since M37 is killed either way.

**Gate 3b:** PR #984 CI on head `7d71b916`: run 49034605943 (`pull_request`, existence confirmed for the full head SHA before polling): **4/4 at attempt 1** (`ailang-code verify gate`, `go host build + test gate`, `go race gate`, `go real AILANG binary gate`). `MERGEABLE`/`CLEAN` on the polled head with dev unmoved at `cbb825cc`; merged with `--match-head-commit` → `fa2ba187`; merge tree byte-identical to the head (0-line diff); no issue closed. Closing-keyword scan of the commit messages and PR body: 0 hits (known-bad control fired). Secret scan of the PR body, both commit messages and the 5 committed files: clean, hits 0, control ok. **Dev CI on `fa2ba187`:** run 49036479719 (`push`) confirmed to exist before polling; **4/4 at attempt 1** → **LANDED**.

**Ruled out:**
- **Routing the judge to `pi:openrouter/minimax/minimax-m3` as the resolver printed.** Its bucket is in `MISSION_OVER_RATION`, and gate-3-route says to skip an over-ration lane. The next fallback, `claude:claude-sonnet-5-5`, is the generator.
- **Adding J26/J16 witnesses to S1b.** S1b's cap had room (35 lines), but the plan assigns argument shape and the CLI success path to S1c, where both kills fall out naturally. Adding them here would rewrite S1c's lines.
- **Pinning init's re-ordered parse-failure wording (D6) in S1b.** No test reaches that branch with a parser-refused proposal. A witness would need a new init fixture outside S1b's allocation, and the judge rated the change non-blocking.
- **Running S1c in the same fire.** One backlog item per iteration.

**Frictions:**
1. **The resolver's evaluator reroute names a lane the driver has already marked over ration.** `resolve-role-spawn.sh evaluator` printed `reroute pi:openrouter/minimax/minimax-m3 generator-equals-judge` while `MISSION_OVER_RATION` held `openrouter`. The `recipe … over-ration-reroute:<bucket>` path exists for table lanes, but this reroute did not consult the ration. The controller applied gate-3-route's skip-over-ration rule by hand. The code is `head=${FALLBACK%%,*}` with no `_rs_over` or family check. **Escalated, not fixed:** fleet ticket `resolver:evaluator-reroute-ignores-over-ration` (`--blocking none`), recorded as queue row 306 `[HARNESS]`.
2. **The Agent-tool judge could not write its report file** ("the harness blocks subagents from creating report files"). Its logs under `/tmp/claude/` were written, so the block seems to apply to the report path or to the Write tool, not to Bash. The controller saved the report from the judge's final message. Instance 1.
3. **The executor finished in 231 s,** well inside its 30-minute cap, and the controller checked for the fast-run false-green shape before trusting it: a non-empty diff, a report with real counts, and snapshots byte-identical. No false green.

**Process fix:** none. E12 binds the S1c plan.

**Bar-moving check (Gate 5 2c):** the last three landings (522 S1 plan, 523 S1a, 524 S1b) moved no UNMET clause, because none is UNMET. Not drift. **Harness share:** **0/20** (20 rows, all tagged, window 505–524; the attended-only rule holds).

**Next:** row 269 Phase 2a **S1c executor run** (CLI dispatch and help, `runProfilePreview`, argument facts, inventory non-mutation, 13 argument rows + P1, the QUICKSTART block and its verbatim test; E4 X5/X16, E11, E12; ≈237 of 250). Then S1d (E1–E4, E11). Row 273 S2h waits on **D-WORLD-148**. Then the Phase 2b activation design (measure A first), sized from a trial. Row 151 waits on D-WORLD-146. Hygiene rows 305, 304, 303, 265/266, 297–299, 301, 302 under rule (d); row 300 needs a measurement first.

## 525 — 2026-12-13 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S1c LANDED (PR #986): the `profile preview` command and its argument shape (dispatch/help, `runProfilePreview`, argument checks, CLI success + second-project row + 14 argument rows + P1) in 210 of 250 lines after an E13 re-split; judge `pi:openrouter/minimax/minimax-m3` PASS 86, 0 blocking [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a S1 now has 3 of 5 checkpoints done; E13 added S1e. The sprint stands at 661 of 1,000 lines. `ailang-worldd profile preview` now exists. It refuses a missing or malformed argument with a one-line class-prefixed reason, and on success it prints the bytes `profile init` would write. S1d adds the toolchain, marker, version and output-cap checks. S1e adds the QUICKSTART line and the test that runs it verbatim.

**Pick:** row 269 Phase 2a S1c, which was 524's **Next**. Row 273 S2h still waits on D-WORLD-148.
- **Clause map:** 1.0 clauses 1–7 MET. None is UNMET, so no critical-path row competes.
- **Ledger:** 134 rows valid, 2 OPEN (D-WORLD-146, D-WORLD-148), unchanged.
- **Gate 0:** stamped first.
  - `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #845 had 0 allowlisted comments of 44. Both watermarks are absent, so the whole issue was read.
  - Step 6a: 0 crash notices and 1 transcript-scan notice on #845 (fire `world-1797098934-59409`, i.e. iteration 523; already reported at 524).
  - `mission-world` inbox: 0 unread. No rotation due (#845 opened Monday 2026-12-07).
- **Gate 1:** local dev `2c0291d7` was 9 commits behind origin/dev `591f3f4a` (523's and 524's merges), so mission state was read from origin.
  - No open PRs.
  - Dev CI on `591f3f4a`: 4 checks, all success.
  - Skill drift: no copy of the 14 files differed from origin. Both the resolved symlink target and the pin copy were checked.
- **Already-landed check:** `git log origin/dev --grep=S1c` showed only plan commits.
- **Orphan traces:** none. `exec-1` held 524's landed S1b branch.
- **Reality check (controller, at `591f3f4a`):** `runProfilePreview` had 0 hits in `cmd/ailang-worldd/`; the control `previewGoProposal` had 5. The base's non-docs code is byte-identical to 524's merge `fa2ba187` (0-line diff).

**Routing evidence:** base=`591f3f4a8ff9502abf5c2f38ff4df432cdc12a1c`@2026-12-13T02:10:04Z (Gate 1). The Gate 3 snap was identical, so there was no drift. Gate 3b target `ebec8f6e5afe747e36928dee6660bc66d1d717ca` (this iteration's own merge). Gate 4 base=`ebec8f6e5afe747e36928dee6660bc66d1d717ca`.
- **Resolver (driver env):**
  - Executor: `recipe claude:claude-sonnet-5-5 declared:provider-pin` (codex over ration, per `MISSION_ROUTING_NOTE`).
  - Evaluator: `reroute pi:openrouter/minimax/minimax-m3 generator-equals-judge`. `MISSION_OVER_RATION` was `codex google` this fire, so `openrouter` was in ration and the reroute target was used as printed.
  - No designer (design r2 was quorum-reviewed at 521) and no planner (the plan landed at 522; E13 is a controller re-split, which the plan's over-cap rule assigns to the controller).
- **Executor:** `claude-sub -p --model claude-sonnet-5-5` through `mission_scoped_run.sh claude-role` (probe `ok`), in slot `exec-1` on `sprint/world-iter525-row269-s1c` at `591f3f4a`, bounded at 1,800 s per run.
  - **Run 1:** rc 0, 84 s, 13 turns, 619,499 tokens. It returned `STATUS: CAP-EXCEEDED` at 266 lines with no gates run, which is correct under the over-cap rule; the controller re-measured the numstat. It also reported that the help and QUICKSTART text claim S1d's reads.
  - **Run 2 (E13 directive):** rc 0, 829 s, 14 turns, 720,159 tokens. `STATUS: DONE`, no git writes, and `.snap/S1c/` was byte-identical to the tree (`cmp` ×3).
  - Both runs were on the subscription, so $0 metered.
- **Evaluator:** `scripts/mission_pi_run.sh --model openrouter/minimax/minimax-m3`, run in its own slot `judge-1` at `6ea598b1` with `--max-seconds 3600 --tool-stall-seconds 900`.
  - Probe rc 0. The bare `pi` probe was used: `mission_scoped_run.sh pi-role -- pi …` refused with rc 64, "unsupported role lane".
  - Verdict `ok`, fenced, 1,494 s, 190 tool executions, 191 turns. Tokens: 209,319 in + 13,519,360 cache-read + 37,563 out. **$0.92 metered** (NDJSON `usage.cost`).
  - The PI handshake preamble was delivered verbatim. The judge's tree was restored (`git diff --quiet` rc 0; only `.judge/` untracked).
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `claude:claude-sonnet-5-5` 1,339,658 (2 runs) · evaluator `pi:openrouter/minimax/minimax-m3` 13,766,242.
- **Metered:** $0.92 of the $5 budget.
- **Operator's standing request met:** both spawned roles ran on the lanes the routing table resolved, each through its own lane's recipe. The resolver answered `recipe` / `reroute <provider:model>`, so the Agent tool was not a valid path for either. The independent evaluator ran: generator `claude-sonnet-5-5` (Anthropic), judge `minimax-m3` (MiniMax), a different model and vendor. No role failed to spawn.

**What landed (PR #986; commits `81af995f` S1c, `6ea598b1` plan E13, `555856c0` plan E14; merge `ebec8f6e`):**
- `cmd/ailang-worldd/profile_init.go` (+9/−1): the usage line `<init|preview|list|activate>`, the preview synopsis, a four-line help paragraph that states only what S1c does, and `case "preview"`.
- `cmd/ailang-worldd/profile_preview.go` (+68/−5):
  - `runProfilePreview`: a flag set with output to `io.Discard`; `--help` prints `profileHelp` and exits 0; a flag-parse failure gives `argsValid=false`; then the missing-argument loop, then the positional check; a refusal prints one line and exits `exitUsage`; success writes the bytes.
  - The argument checks in `previewGoProposal`: project grammar, clean absolute `--repo`/`--go-root`/`--go-mod-cache`, `go/version` full release, and an `Lstat`-directory `--repo`.
  - The header comment is updated and true.
- `cmd/ailang-worldd/profile_preview_test.go` (+125/−2):
  - `inventory`, `runPreviewCLI` and the needed helpers.
  - The CLI success path: exit 0, empty stderr, init's bytes, counter 0, and the repo, module cache (including GOROOT) and HOME inventories unchanged.
  - The second-project row (E12a), the `--help` and synopsis assertions (E4 X5/X16), and 14 argument rows + P1, each asserting exit `exitUsage`, empty stdout, the class-prefixed stderr, counter 0 and unchanged inventories.
  - S1b's assertion lines are unchanged (E12c).
- Plan: sections "S1c re-split: amendment E13" and "S1c execution findings and amendment E14".
- Numstat: 10 + 73 + 127 = **210** own changed lines (cap 250, estimate ≈237 before E13). The sprint running total is 661 of 1,000, and the new estimate is ≈945.

**Gates (executor, then controller outside any sandbox).**
- **Executor fast gate:**
  - `onboarding_gate` printed `true` for both `TestProfilePreview` and `TestProfilePreviewLaws`.
  - `^TestProfileInit`: 10 top-level PASS, 18 in all, 0 FAIL. `TestProfilePreview`: 16 PASS (the test, 14 rows and P1).
  - fmt, vet, linux vet and the compile fence were clean. No-exec-site found 0 (control 2).
  - Broker guard: 41 PASS. Context roots: PASS. QUICKSTART is unchanged (rc 0).
- **Base legs** on a pristine `base` slot at `591f3f4a` (rule 3e), all rc 0: named-s1b (2), profileinit (18), broker-guard (41), context-roots, no-exec-site, boundary, fmt, vet, vet-linux, compile.
- **Controller legs** ran on `6ea598b1`. The runner is `~/.ailang/state/world-iter525/run-scratch/outside-s1.sh`, re-pinned to base `591f3f4a`. The load was about 26–32, because the judge was running at the same time.
  - All rc 0: named-s1b (17 PASS), profileinit (18), broker-guard (41), context-roots, no-exec-site, boundary, fmt, vet, vet-linux, compile.
  - **Whole `cmd/ailang-worldd`, attempt 1:** rc 1, `panic: test timed out after 10m0s`. The running test was `TestEpisodeResumeDeclineAndRefusals/decline`, 1 s in, which S1c does not touch.
  - **Attempt 2:** the identical command at load ≈5 gave `ok … 491.475s` (rc 0). The same package took 438 s at load 4–6 at 524.

**Mutants.**
- **Executor** (run 2, on a scratch copy; control 35/0): killed M01–M12 (each M03–M12 by its own row; M02 by `no --go-version` and P1), M18, J26, J16 (16 fails), X5, X16, and the E11 spellings for `missing-argument`, `invalid-argument` and `unrepresentable`. The null mutant M28 survived.
  - Six classes have no S1c row yet: `toolchain-unpinned`, `toolchain-changed` and four `marker-*` classes. Their rows belong to S1d.
  - Diff-anchored: D1, D2, D4–D6, D8, D9 and D11–D13 were killed. D3, D7 and D10 survived.
- **Judge**, in its own slot: 48 mutants (control 35/0). It reproduced every plan mutant with the executor's counts, plus D3, D7 and D10.
  - It added 12 of its own. Equivalents in S1c: OWN-SWAP (positional check after the generator; both are `invalid-argument`) and D5 (reordered version checks).
  - It also hand-ran a built binary: one success, with bytes matching init on the same repo apart from the pinned facts, and two refusals.

**Judge (`pi:openrouter/minimax/minimax-m3`): PASS 86, 0 blocking.**
- Scores: fidelity 22/25, gates 12/15 (the broker guard is `UNINFORMATIVE UNDER SANDBOX`, a bind denial), mutation 25/30, size/census 14/15, honesty 13/15.
- Claims audit: every executor count matched. Its honesty deductions were that the executor did not name a sub-row for M01, and did not probe witness redundancy.

**Controller check of the judge.** Its findings were reproduced on a scratch copy of `6ea598b1` before acting (`~/.ailang/state/world-iter525/ctl-scratch/repro.sh`; control 35/0; restores proved with `cmp`):
- **D3 reproduced** (`info, err := os.Lstat(repo); err != nil || !info.IsDir()` → `info, _ := …; !info.IsDir()`): 35/0, survives. The committed code is safe. A built binary refused `--repo /nonexistent/x` with `invalid-argument`, exit 1, and no panic. → **E14(a)** binds S1d to add a nonexistent `--repo` row.
- **D7 reproduced** (usage line without `preview`): 35/0, survives. → **E14(b)** binds S1d to assert the usage line.
- **D10** (`fs.SetOutput(io.Discard)` removed) is accepted. The flag package would write to the process's real stderr, and the CLI's own writers cannot observe that.

**Gate 3b:**
- PR #986 CI on head `555856c0`: run 49059722646 (`pull_request`; existence confirmed for the full head SHA before polling): **4/4 at attempt 1**.
- `MERGEABLE`/`CLEAN` on the polled head with dev unmoved at `591f3f4a`; merged with `--match-head-commit` → `ebec8f6e`; merge tree byte-identical to the head (0-line diff); no issue closed.
- Closing-keyword scan of the three commit messages and the PR body: 0 hits (the known-bad control fired). Secret scan of the PR body, the three commit messages and the four committed files: clean, hits 0, control ok.
- **Dev CI on `ebec8f6e`:** run 49061372733 (`push`, existence confirmed before polling): **3/4 at attempt 1**. `go host build + test gate` failed on `host/daemon` `TestDaemonBindsExecLongAndShutsItDown/shutdown` (`daemon teardown = {PGID:75147 Status:abandoned}, <nil>, active=0`, `workspace_exec_long_test.go:68`), which is row 299's known flake: the diff has 0 lines under `host/`, the race gate passed in the same run, and the PR head was 4/4. `rerun --failed` → **4/4 at attempt 2** → **LANDED**. The instance is recorded on row 299 (the first in the go host job).

**Ruled out:**
- **Landing S1c at 266 lines with a recorded overrun.** The plan's checkpoint cap is hard, and it hands the re-split to the controller.
- **Moving the quickstart parts into S1d.** S1d would then reach about 275 lines, over its own cap. A small S1e after S1d also lands the quickstart's read sentence when it becomes true.
- **Adding the D3/D7 witnesses to S1c after it was judged.** That would change judged code. Both are about 3 lines in S1d's allocation.
- **The judge's OWN-INV2, OWN-COUNTER, OWN-CLI and OWN-NOCHECK as witness gaps.** Each deletes a test assertion, and that passes on correct code by construction. The real point is narrower: in S1c the counter and inventory checks have no production mutant only they kill, because every refusal happens before any read. S1d's reads give them that work.
- **Attributing the first whole-package red to S1c.** It was Go's package timeout at load ≈30, with an untouched test running for 1 s, and the identical command passed at load ≈5.
- **Running S1d in the same fire.** One backlog item per iteration.

**Frictions:**
1. **The plan's S1c estimate (≈237) missed by 29 lines (266).** The trial's quickstart parts were about 52 lines against the plan's 11 + ≈38, and the helpers about 40 lines. The over-cap rule worked as designed: the executor stopped after 84 s, and the re-split cost one extra 14-minute run. Instance 1.
2. **The runner's `cmdworldd` bound (1,500 s through `bounded.py`) could never be reached.** `go test`'s own 600 s default fires first, so the real bound was 600 s, and it reddened at load ≈30. **Process fix:** the iteration-525 runner copy, which later iterations copy forward, now passes `-timeout 1450s` (cmdworldd) and `-timeout 740s` (verifygate).
3. **`mission_scoped_run.sh pi-role -- pi …` refused the bare pi probe** (rc 64, "unsupported role lane"). The driver's own `_mc_probe_pi` form, bare `pi --no-tools --no-extensions`, worked. The skill's pi probe line names no wrapper, so this is a recipe gap rather than a defect. Instance 1, recorded only.

**Process fix:** the runner `-timeout` (friction 2). E13 and E14 bind the rest of the sprint.

**Bar-moving check (Gate 5 2c):** the last three landings (523 S1a, 524 S1b, 525 S1c) moved no UNMET clause, because none is UNMET. Not drift. **Harness share:** **0/20** (20 rows, all tagged, window 506–525; the attended-only rule holds).

**Next:** row 269 Phase 2a **S1d executor run**. It covers the toolchain, marker, version and output-cap checks, `previewRead`, and 23 refusal rows plus P2–P6, under E1–E4 (X6/X7), E11 (every remaining class gets a killing row), E13(c) (the help read/cap sentences) and E14 (the nonexistent-`--repo` row and the usage-line assertion); about 226 of 250 lines. Then **S1e**: the QUICKSTART block and `TestProfilePreviewQuickstartLineRunsVerbatim`, from `world-iter525/exec-scratch/deferred-S1e/`, plus the refusal-class sentence; about 58 lines.
- Row 273 S2h waits on **D-WORLD-148**.
- Then the Phase 2b activation design (measure A first), sized from a trial.
- Row 151 waits on D-WORLD-146.
- Hygiene rows 305, 304, 303, 265/266, 297–299, 301 and 302 run under rule (d). Row 300 needs a measurement first.

## 526 — 2026-12-13 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S1d LANDED (PR #988): the pinned toolchain, marker, version and output-cap checks (`previewRead`, 23 plan rows + P2–P6, E1–E4 X6/X7, E14) in 221 of 250 lines; judge Agent `opus` PASS 88, 0 blocking [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a S1 now has 4 of 5 checkpoints done, and the sprint stands at 882 of 1,000 lines. `ailang-worldd profile preview` now refuses an unpinned or changed Go toolchain and a missing, linked, non-regular, oversize or unsupported root marker, and it caps its output. Every refusal class comes from the law. S1e adds the QUICKSTART block and its verbatim test (E13), plus E15's fixes for two false acceptances the judge found.

**Pick:** row 269 Phase 2a S1d, which was 525's **Next**. Row 273 S2h still waits on D-WORLD-148.
- **Clause map:** 1.0 clauses 1–7 MET. None is UNMET, so no critical-path row competes.
- **Ledger:** 2 OPEN (D-WORLD-146, D-WORLD-148), unchanged.
- **Gate 0:** stamped first.
  - `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #845 had 0 allowlisted comments of 46. Both watermarks are absent, so the whole issue was read.
  - Step 6a: 0 crash notices and 1 transcript-scan notice on #845 (fire `world-1797098934-59409`, iteration 523; already reported at 524 and 525).
  - `mission-world` inbox: 1 unread, the fleet's `harness-resolved` reply for `resolver:evaluator-reroute-ignores-over-ration` (fleet iteration 196, #2726, `dd8affece`). Row 306 is marked RESOLVED and the message acknowledged. This fire's resolver printed `reroute opus generator-equals-judge`, which is the fix working on a live env (`MISSION_OVER_RATION` = `codex openrouter google`).
  - No rotation due (#845 opened Monday 2026-12-07; today is Sunday).
- **Gate 1:** local dev `2c0291d7` was 17 commits behind origin/dev `5a5c0886` and was fast-forwarded (untracked files only in the main checkout).
  - No open PRs.
  - Dev CI on `5a5c0886`: 4 checks, all success.
  - **Skill drift:** the resolved symlink target (the ailang main checkout, 72 commits behind its origin) differed from origin on `resources/gate-3-route.md` only: the running copy lacks fleet #2726's reroute sentence ("the target is the first entry of `$MISSION_EVALUATOR_FALLBACK` that is in ration and not the executor's model family"). The pin copy matched origin on all 14 files. This iteration followed the origin/pin version.
- **Already-landed check:** `git log origin/dev --grep=S1d` showed only plan commits; `previewRead` had 0 hits in `cmd/ailang-worldd/` (control `runProfilePreview` 2).
- **Orphan traces:** none. `exec-1` held 525's landed S1c branch; `judge-1` had only its own untracked `.judge/`.

**Routing evidence:** base=`5a5c0886c850dc6f548cd8e4210beb34ed849732`@2026-12-13T06:10:06Z (Gate 1). The Gate 3 snap was identical, so there was no drift. Gate 3b target `54f1e00ac8ade92cbb3eadecd1ab69b2800cb2e5` (this iteration's own merge). Gate 4 base=`54f1e00ac8ade92cbb3eadecd1ab69b2800cb2e5`.
- **Resolver (driver env):**
  - Executor: `recipe claude:claude-sonnet-5-5 declared:provider-pin` (codex over ration, per `MISSION_ROUTING_NOTE`).
  - Evaluator: `reroute opus generator-equals-judge` (the fleet #2726 resolver; `openrouter` is over ration this fire, so the minimax lane was skipped by the resolver itself, not by hand).
  - No designer (design r2 was quorum-reviewed at 521) and no planner (the plan landed at 522; E15 is a controller amendment).
- **Executor:** `claude-sub -p --model claude-sonnet-5-5` through `mission_scoped_run.sh claude-role` (probe `ok`, rc 0), in slot `exec-1` on `sprint/world-iter526-row269-s1d` at `5a5c0886`, bounded at 1,800 s.
  - rc 0, 1,731 s, 28 turns. Tokens: 48 in + 100,242 cache-write + 1,941,288 cache-read + 32,748 out = 2,074,326. `STATUS: DONE`, no git writes, `.snap/S1d/` byte-identical to the tree (`cmp` ×3). Subscription, so $0 metered (the JSON's `total_cost_usd` 0.92 is list-price equivalent).
- **Evaluator:** Agent `opus` (`general-purpose`), foreground, in its own slot `judge-1` at `b1a89130`. 745 s, 35 tool uses, 139,736 tokens. It could not write `.judge/REPORT.md` (the harness blocks subagent report-file writes), so the controller saved its final message to `~/.ailang/state/world-iter526/ctl-scratch/judge/REPORT.md`. Its worktree was left clean (`git diff --quiet` rc 0, porcelain empty).
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `claude:claude-sonnet-5-5` 2,074,326 · evaluator Agent `opus` 139,736.
- **Metered:** $0 of the $5 budget.
- **Operator's standing request met:** both spawned roles ran on the lanes the resolver named. The executor ran through its provider-pin recipe (the Agent tool is not a valid path for a `recipe` answer); the evaluator through the Agent tool as the `reroute opus` answer directs. The independent evaluator ran: generator `claude-sonnet-5-5`, judge `claude-opus-5-5`, a different model (same vendor; the resolver's fallback list offered no in-ration other-vendor lane this fire). No role failed to spawn.

**What landed (PR #988; commits `b1a89130` S1d, `4fb16727` plan E15; merge `54f1e00ac8ade92cbb3eadecd1ab69b2800cb2e5`):**
- `cmd/ailang-worldd/profile_preview.go` (+64/−2):
  - After the argument checks, `previewGoProposal` checks `bin/go` and `bin/gofmt` (regular executables under `Lstat`), the module cache (a directory under `Lstat`), `GOROOT/VERSION` through `previewRead` with a fresh check, the root `go.mod` through `previewRead`, the four other markers, the VERSION first line / `toolchain` / `go` line comparisons, and the output cap. Each refusal clears its own fact, and `goPreviewRefusal` chooses the class.
  - `previewRead`: `O_RDONLY|O_NOFOLLOW|O_NONBLOCK`, `fstat` regular, `io.LimitReader(cap+1)`; not-exist clears `markerPresent`, other open errors and a non-regular file clear `markerRegular`, and an over-cap read sets `markerBytes`.
  - The header comment is updated and true.
- `cmd/ailang-worldd/profile_init.go` (+4/−3): the help paragraph now names what preview reads and refuses (E13(c)). The judge found two phrases broader than the code; E15(c) corrects them in S1e.
- `cmd/ailang-worldd/profile_preview_test.go` (+148/−0): the plan's 23 S1d rows (the parser row now also in the table), P2–P6, E1's two toolchain rows, E3's exact-cap boundaries (a success loop plus "output cap is inclusive"), E4 X6/X7, E14(a) "nonexistent --repo" and E14(b) the usage-line assertion. No earlier assertion line changed (E12(c)). `TestProfilePreview` went from 16 to 47 PASS.
- Plan: section "S1d execution findings and amendment E15".
- Numstat: 7 + 66 + 148 = **221** own changed lines (cap 250, estimate ≈226). The sprint running total is 882 of 1,000, and the new estimate is ≈960.

**Gates (executor, then controller outside any sandbox).**
- **Executor fast gate:** both `onboarding_gate`s printed `true`; `^TestProfileInit` 10 top-level / 18 PASS, 0 FAIL; `TestProfilePreview` 47 PASS; fmt, vet ×2, compile fence clean; no-exec-site 0 (control 2); broker guard 41 PASS; context roots PASS; QUICKSTART unchanged (rc 0).
- **Base legs** on a pristine `base-1` slot at `5a5c0886` (rule 3e), all rc 0, load ≈2.5: named-s1d (17), profileinit (18), broker-guard (41), context-roots, no-exec-site, boundary, fmt, vet, vet-linux, compile.
- **Controller legs** on `b1a89130` (runner `~/.ailang/state/world-iter526/run-scratch/outside-s1.sh`, re-pinned to base `5a5c0886`), load 3.7–5.6 with the judge running, all rc 0: named-s1d (48 PASS), profileinit (18), broker-guard (41), no-exec-site, context-roots, fmt, vet, vet-linux, compile, `verify_ail.sh` (16 identities, 42 named tests, 1,195 se-tools tests), semantic-share (14 arms), whole `host/verifygate` (`ok 185.490s`) and whole `cmd/ailang-worldd` (`ok 400.003s`, under the 525 runner's `-timeout 1450s`).

**Mutants.**
- **Executor** (on a scratch copy; control 66/0): M13, M14b, M15 (E7 form), M16, M17, M20–M27, M28b, X1–X4, X6, X7, X12, D3 and D7 killed; M28 and reader-only M15 survived as intended. All nine class strings killed. A counter-only mutant (an `exec.Command` on the path) and an inventory-only mutant (`os.Chmod` in `previewRead`) were each killed by those assertions alone, which answers 525's point that S1c's counter and inventory checks had no work. Diff-anchored: 10 more killed; dropping `O_NONBLOCK` killed only by a hang; 3 non-equivalent survivors reported (`len(f) == 2` → `>= 2`; toolchain `!=` → `>`; module-cache `Lstat` → `Stat`) and 1 equivalent.
- **Judge**, in its own slot (four `git archive` copies; control 66/0 each): reproduced every plan/amendment mutant with the executor's splits and the executor's three survivors, and ran 26 of its own: 13 killed, 6 equivalent, 1 accepted (help prose), and 7 non-equivalent survivors (J24b, J4, J1, J3, J10, J11, J12). It hand-ran a built binary: one success (929 bytes, `cmp`-identical to `profile init` on the same repo, counter 0 against init's 1) and ten refusals across the S1d classes, the FIFO `go.mod` returning in 0 s.

**Judge (Agent `opus`): PASS 88, 0 blocking.**
- Scores: fidelity 21/25, gates 15/15, mutation 23/30, size/census 15/15, honesty 14/15.
- Claims audit: every executor count matched. It corrected two executor phrasings: D3's nil dereference aborts the test binary rather than being recovered, and the survivor list missed J24b, J4 and J1.

**Controller check of the judge.** Reproduced on a binary built from `b1a89130` with a fake GOROOT at `go1.26.6` (`~/.ailang/state/world-iter526/ctl-scratch/`): control `go 1.26` rc 0; negative control `go 1.27` refuses `toolchain-changed`; **`go 1.27 // newer` rc 0 (false acceptance, reproduced)**; **`go banana` rc 0 (reproduced)**; `uv.lock` + `go 1.27` refuses `marker-unsupported` (correct today; J24b says nothing pins it). → **E15** binds S1e: (a) comment-tolerant `go`/`toolchain` parsing + row, (b) an invalid version refuses `toolchain-changed` + row, (c) a true help paragraph, (d) J24b, J4 and J1 witness rows, (e) no `(<nil>)` in the oversize message. The safe-direction refusals (an older `toolchain` line, a symlinked module cache), the nested class names in messages, the permission-denied class and J3/J10/J11/J12 go to one hygiene row, 307.

**Gate 3b:** 
- PR #988 CI on head `4fb16727`: run 49079268067 (`pull_request`; existence confirmed for the full head SHA before polling): **4/4 at attempt 1**.
- `MERGEABLE`/`CLEAN` on the polled head with dev unmoved at `5a5c0886`; merged with `--match-head-commit` → `54f1e00a`; merge tree byte-identical to the head (0-line diff); no issue closed.
- Closing-keyword scan of the two commit messages and the PR body: 0 hits (the known-bad control fired). Secret scan of the PR body, the commit messages and the four committed files: clean, hits 0, control ok.
- **Dev CI on `54f1e00a`:** run 49080905344 (`push`, existence confirmed before polling): **4/4 at attempt 1** → **LANDED**.
- **Record PR #989** (docs only) went 3/4 at attempt 1: `go host build + test gate` failed on `host/daemon` `TestCommitInvocationReceiptIdentity/A_landed_uncertain_then_B_on_top` (`commit_budget_test.go:323` HeadConflict), row 265's known flake, here in the non-race job. Recorded on row 265 as instance (9); the failed job was re-run.

**Ruled out:**
- **Fixing the two false acceptances inside S1d after it was judged.** That would land code no judge saw. S1e is the next checkpoint and has room (≈78 of 250).
- **Calling the help overstatement BLOCKING.** "a repo whose root holds only go.mod" and "without following links" are broader than the code (four named markers; the last path component), not contrary to it; the judge rated it non-blocking, and E15(c) makes it exact in the next checkpoint.
- **Making the older-`toolchain`-line refusal a defect to fix in S1e.** It refuses in the safe direction, and plan decision 3's premise is the thing to revisit; that is a design note for row 307, not a witness gap.
- **Running S1e in the same fire.** One backlog item per iteration.

**Frictions:**
1. **The Agent-tool judge could not write its report file** (the harness blocks subagent report-file writes), so the deliverable arrived only as the final message. The controller saved it. Instance 1 for an Agent-tool judge in this mission; recorded only.
2. **The running skill copy (the ailang main checkout) was 72 commits behind its origin**, and `gate-3-route.md` differed. Gate 1's directory-wide check caught it, and the pin copy matched origin. Already a known shape (the Repo Profile's diverged-checkout rule); recorded, not re-filed.
3. **The executor used 1,731 of its 1,800 s**, mostly on the mutation list (≈45 mutants plus a 9-minute hang mutant). S1e is smaller, but the directive should keep hang-prone mutants under an explicit `-timeout`.

**Process fix:** none beyond E15.

**Bar-moving check (Gate 5 2c):** the last three landings (524 S1b, 525 S1c, 526 S1d) moved no UNMET clause, because none is UNMET. Not drift. **Harness share:** **0/20** (window 507–526; the attended-only rule holds).

**Next:** row 269 Phase 2a **S1e executor run**: the QUICKSTART block and `TestProfilePreviewQuickstartLineRunsVerbatim` from `world-iter525/exec-scratch/deferred-S1e/`, the refusal-class sentence (E13(b)), and E15 (a)–(e); about 78 of 250 lines, sprint ≈960 of 1,000. That closes S1.
- Row 273 S2h waits on **D-WORLD-148**.
- Then the Phase 2b activation design (measure A first), sized from a trial.
- Row 151 waits on D-WORLD-146.
- Hygiene rows 307, 305, 304, 303, 265/266, 297–299, 301 and 302 run under rule (d). Row 300 needs a measurement first.

## 527 — 2026-12-13 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S1e LANDED (PR #990): the QUICKSTART preview block run verbatim, E15's go.mod line fixes and a true help paragraph in 114 of 118 lines; S1 complete at 996 of 1,000; judge Agent `opus` PASS 91, 0 blocking [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a **S1 is complete**: all 5 checkpoints landed, and the sprint ends at 996 of 1,000 lines. `ailang-worldd profile preview` now has a QUICKSTART block whose one command line a test runs verbatim through `/bin/sh`. It now refuses a `go`/`toolchain` line with a trailing comment or an invalid version. Its help paragraph and QUICKSTART text say exactly what it reads and refuses.

**Pick:** row 269 Phase 2a S1e, which was 526's **Next**. Row 273 S2h still waits on D-WORLD-148.
- **Clause map:** 1.0 clauses 1–7 MET. None is UNMET, so no critical-path row competes.
- **Ledger:** 2 OPEN (D-WORLD-146, D-WORLD-148), unchanged; `mission_decisions.sh --check` valid, 134 rows.
- **Gate 0:** stamped first.
  - `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #845 had 0 allowlisted comments of 47. Both watermarks are absent, so the whole issue was read.
  - Step 6a: 0 crash notices; 1 transcript-scan notice on #845 (fire `world-1797098934-59409`, iteration 523; already reported at 524–526).
  - `mission-world` inbox: 0 unread (positive control: the read list shows 152, newest the fleet's #2726 reply).
  - No rotation due (#845 opened Monday 2026-12-07; today is Sunday).
- **Gate 1:** local dev = origin/dev = `46b9cf71` (no fast-forward needed; untracked files only in the main checkout).
  - No open PRs.
  - Dev CI on `46b9cf71`: 4 checks, all success.
  - **Skill drift:** the resolved symlink target (the ailang main checkout, 80 commits behind its origin) differed from origin on `resources/gate-2-pick.md`, `gate-3-route.md` and `gate-4-record.md` (the GPT-6.3 Astra model names and fleet #2726's reroute sentence). The pin copy matched origin on all four files checked. This iteration followed the origin/pin version.
- **Already-landed check:** `git log origin/dev --grep=S1e` showed only plan and record commits; `TestProfilePreviewQuickstartLineRunsVerbatim` had 0 hits in `cmd/ailang-worldd/`.
- **Orphan traces:** none. All eight slots were clean (`status --porcelain` 0 each); `exec-1` held 526's landed S1d branch.

**Routing evidence:** base=`46b9cf71bfe4e2bdd5bf89e81b55be5a9bb38a97`@2026-12-13T10:10:03Z (Gate 1). The Gate 3 snap was identical, so there was no drift. Gate 3b target `5f9500a5c842392a2d9ea057309b9762ce3ca3c4` (this iteration's own merge).
- **Resolver (driver env):**
  - Executor: `recipe claude:claude-sonnet-5-5 declared:provider-pin` (codex over ration, per `MISSION_ROUTING_NOTE`).
  - Evaluator: `reroute opus generator-equals-judge` (`openrouter` over ration this fire, so the resolver skipped the minimax lane itself).
  - No designer (design r2 was quorum-reviewed at 521) and no planner (the plan landed at 522; E16 is a controller amendment).
- **Executor:** `claude-sub -p --model claude-sonnet-5-5` through `mission_scoped_run.sh claude-role` (probe `ok`, rc 0), in slot `exec-1` on `sprint/world-iter527-row269-s1e` at `46b9cf71`, bounded at 1,800 s.
  - rc 0, 283 s, 14 turns. Tokens: 26 in + 55,586 cache-write + 687,293 cache-read + 13,824 out = 756,729. `STATUS: DONE`, no git writes, `.snap/S1e/` byte-identical to the tree (`cmp` ×4). Subscription, so $0 metered (the JSON's `total_cost_usd` 0.43 is list-price equivalent).
  - The run was fast enough to distrust, so the controller re-measured everything it claimed (below) before banking it. Every count held.
- **Evaluator:** Agent `opus` (`general-purpose`), foreground, in its own slot `judge-1` at `36cedb0e`. 816 s, 29 tool uses, 97,824 tokens. It could not write its report file (the harness blocks subagent report-file writes, the second instance after 526), so the controller saved its final message to `~/.ailang/state/world-iter527/ctl-scratch/judge/REPORT.md`. Its worktree was left clean (porcelain empty, HEAD `36cedb0e`).
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `claude:claude-sonnet-5-5` 756,729 · evaluator Agent `opus` 97,824.
- **Metered:** $0 of the $5 budget.
- **Operator's standing request met:** both spawned roles ran on the lanes the resolver named. The executor ran through its provider-pin recipe (the Agent tool is not a valid path for a `recipe` answer). The evaluator ran through the Agent tool, as the `reroute opus` answer directs. The independent evaluator ran: generator `claude-sonnet-5-5`, judge `claude-opus-5-5`. These are different models from the same vendor; the resolver's fallback list offered no in-ration lane from another vendor this fire. No role failed to spawn.

**What landed (PR #990; commits `36cedb0e` S1e, `9c17f543` plan E16; merge `5f9500a5c842392a2d9ea057309b9762ce3ca3c4`):**
- `cmd/ailang-worldd/profile_preview.go` (+12/−3):
  - Each `go.mod` line is cut at `//` before `strings.Fields` (E15a).
  - A `toolchain` line refuses `toolchain-changed` on `!version.IsValid(f[1]) || f[1] != pin`, and a `go` line on `!version.IsValid("go"+f[1]) || newer` (E15b).
  - The oversize message appends `(err)` only when the read failed (E15e).
- `cmd/ailang-worldd/profile_init.go` (+5/−5): the help paragraph names the four refused root markers and says only the last component of `go.mod` and `GOROOT/VERSION` is not followed (E15c). It is still 5 lines, and `TestProfileInitHelp` is untouched.
- `docs/QUICKSTART.md` (+18/−0): the preview block after the `profile init --help` sentence, its one command line, and the refusal-class sentence (E13b). It is worded to match the code (E16b).
- `cmd/ailang-worldd/profile_preview_test.go` (+71/−0):
  - `TestProfilePreviewQuickstartLineRunsVerbatim` (from 525's deferred copy, which compiled unchanged apart from an `os/exec` import).
  - Five refusal rows: a commented `go` line, `go banana`, J24b, J4 (E16a, an absolute non-directory `--repo`) and J1.
  - An "oversize message names no error" subtest.
  - `TestProfilePreview` went from 47 to 53 PASS.
- Plan: section "S1e execution findings and amendment E16".
- **E16** (controller, in the directive): (a) E15(d)'s J4 row said "a relative `--repo`", which cannot kill J4 because the earlier clean-absolute loop refuses it first. The row uses an absolute regular file instead. (b) E15(c)'s wording correction applies to the deferred QUICKSTART block too.
- Numstat: 10 + 15 + 71 + 18 = **114** own changed lines. The S1e cap was 118 (1,000 − 882). **Sprint S1 total: 996 of 1,000.**

**Gates (executor, then controller outside any sandbox).**
- **Executor fast gate:** all 12 gates rc 0. The three `onboarding_gate`s printed `true`. `^TestProfileInit` had 10 top-level / 18 PASS. `TestProfilePreview` had 53. fmt, vet ×2 and the compile fence were clean. No-exec-site 0 (control 2). Broker guard 41 (the test's new `/bin/sh` is not flagged). Context roots PASS. `Quickstart|QUICKSTART|OperatorFiles|Demo` ok in 133 s.
- **Base legs** on a pristine `base-1` slot at `46b9cf71` (rule 3e), all rc 0, load 3.7–6.5: named-s1d (48), profileinit (18), broker-guard (41), context-roots, no-exec-site, fmt, vet, vet-linux, compile.
- **Controller legs** on `36cedb0e` (runner `~/.ailang/state/world-iter527/run-scratch/outside-s1.sh`, re-pinned to base `46b9cf71`), load 4.8–8.2 with the judge running, all rc 0: named-s1e (55 PASS, including the verbatim test), profileinit (18), broker-guard (41), no-exec-site, context-roots, fmt, vet, vet-linux, compile, whole `host/verifygate` (`ok 201.297s`) and whole `cmd/ailang-worldd` (`ok 478.579s`).

**Mutants.**
- **Executor** (scratch copy; control 73/0): S1 (old comment-skipping parse), S2 (`IsValid` off the `go` line), J24b, J4, J1, Q1 (QUICKSTART `--go-version go1.26`), Q2 (a second preview line) and E15e were each killed by their own row. M01 and M18 were each killed by both `TestProfilePreview` and the verbatim test (E13(d) discharged). S2t (`IsValid` off the `toolchain` line) is equivalent, because `--go-version` is validated, so an invalid name always differs from it. The J4 relative form was not run.
- **Judge**, in its own copies (control 73/0): reproduced every executor mutant with the same splits. It measured the J4 relative form on a built binary: the output is identical under the mutant, so that form cannot kill J4 (E16(a) confirmed). It also ran 17 diff-anchored mutants of its own (H1–H17). 11 were killed. H7/H9 survive on wording only, and H12–H15 survive because the help prose and the QUICKSTART class list are not asserted. **H1** (cut on `"// "`) and **H2** (`len(f) < 2`) survive and are not equivalent.

**Judge (Agent `opus`): PASS 91, 0 blocking.**
- Scores: fidelity 23/25, gates 15/15, mutation 25/30, size/census 15/15, honesty 13/15.
- **Rule 3k, the real artifact:** it ran QUICKSTART's line verbatim against a real `go mod init` repo, with pins from `go env` in that repo's root (go1.26.6). Exit 0, 1,095 bytes, `cmp`-identical to `profile init --out` for the same repo.
- **`go.mod` line shapes on a built binary**, compared with init and the real `go` tool: `go 1.27 // newer`, `go 1.27//newer` and CRLF are now refused correctly. Several malformed shapes are accepted with bytes identical to init's, because `go env` still works there. A few are over-refused in the safe direction. One is still a false acceptance (N1).
- **Claims audit:** every executor count matched. One claim was refuted: the executor said `strings.TrimSpace` was the only uncovered production piece, but H1, H2 and H9 also survive.

**Controller check of the judge.** On a binary built from `36cedb0e` with a fake GOROOT at `go1.26.6` (`~/.ailang/state/world-iter527/ctl-scratch/repro.sh`):
- Control `go 1.26` gave rc 0. The negative control `toolchain go1.27.0` refuses `toolchain-changed`.
- **`go 1.26` plus `toolchain go1.27.0 extra` gave rc 0. This reproduces N1, a false acceptance on a malformed `go.mod` where init fails.**
- `go 1.27 //newer` refuses `toolchain-changed`. So H1 is only a missing witness, not a product defect.
- **Disposition:** N1, H1, N3 (class list and help prose unasserted), N4 (QUICKSTART does not say to take the pins in the repo's root), N5 (E15(b) over-refuses `go banana`, which init accepts) and N6 (the help omits the marker refusals) go to hygiene row 307. S1 has 4 lines left, and every one of these is non-blocking.

**Gate 3b:**
- **PR #990** CI on head `9c17f543` was run 49098955239 (`pull_request`; existence confirmed for the full head SHA before polling).
  - **Attempt 1 was 2/4.** Both reds are known flakes in code this diff does not touch:
    - `go real AILANG binary gate` (job 151032418165): `host/broker` `TestSeedRestartIgnoresASurvivingOldCopy/survivor`, `exec_seed_test.go:656` "the old staging dir survived the restart: <nil>". This is row 259; the diff has 0 `host/` lines.
    - `go race gate` (job 151032417993): `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision (0.48s)`, with the same message shape as row 266. Its two DATA RACE blocks were the gate's own `racecontrol` control, and the test passed in the controller's local whole-package run on `36cedb0e`.
  - `rerun --failed` gave **4/4 at attempt 2**.
- **Merge:** `MERGEABLE`/`CLEAN` on the polled head, with dev unmoved at `46b9cf71`. Merged with `--match-head-commit` → `5f9500a5`. The merge tree is byte-identical to the head (0-line diff). No issue was closed.
- **Scans:** the closing-keyword scan of the two commit messages and the PR body found 0 hits (the known-bad control fired). The secret scan of the five committed files, the commit messages and the PR body was clean: hits 0, control ok.
- **Dev CI on `5f9500a5`:** run 49101992785 (`push`; existence confirmed before polling): **4/4 at attempt 1** → **LANDED**.

**Ruled out:**
- **Fixing N1 or N4 inside S1e after it was judged.** That would land code and doc text no judge saw, and S1 has 4 lines left. Both are hygiene-row work.
- **Calling N1 BLOCKING.** It needs a malformed `go.mod` (a three-field `toolchain` line) on which init itself fails. The judge rated it non-blocking, and E15's two named false acceptances are fixed.
- **Running E15(d)'s J4 row as worded.** Its relative `--repo` is refused by the earlier absolute-path loop, so it cannot witness J4. The judge measured this on a built binary.
- **Trusting the 283-second executor run on its own report.** Every gate count and mutant result was re-measured by the controller's legs and by the judge, and all of them held.

**Frictions:**
1. **The Agent-tool judge could not write its report file again** (instance 2, after 526). The controller saved the final message. A judge directive that says "your final message IS the report" avoids the loss; this one said so.
2. **The running skill copy (the ailang main checkout) was 80 commits behind its origin**, and three resource files differed (72 behind and one file at 526). The pin copy matched origin. This is the known diverged-checkout shape; recorded, not re-filed.
3. **Two known flakes reddened PR attempt 1 together** (rows 259 and 266). That cost one re-run, about 17 minutes. Recorded on both rows.

**Process fix:** none beyond E16.

**Bar-moving check (Gate 5 2c):** the last three landings (525 S1c, 526 S1d, 527 S1e) moved no UNMET clause, because none is UNMET. Not drift. **Harness share:** **0/20** (window 508–527; the attended-only rule holds).

**Next:** row 269 Phase 2a **S2 sprint plan** (sprint-planner; the S1 plan's "S2 outline" sizes it at 2,000–2,600 lines and expects a cut into S2a codec+proof, S2b store+claim and S2c routes, re-measuring `credentialsSchemaVersion` on its own base). Row 273 S2h still waits on D-WORLD-148.

## 528 — 2026-12-13 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2 sprint plan LANDED (PR #992): S2a (codec, proof and law) planned and trialled in 8 checkpoints (≈1,426 after amendments, cap 1,500); S2b–S2e outlined, all of S2 ≈5,300 against the S1 plan's 2,000–2,600; judge Agent `sonnet` PASS 78, B1 blocking (a weakenable `ensures`) reproduced and amended (E1–E6) [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a now has an executable S2a plan: the signed onboarding-action envelope, its own proof judge, and the `onboardingActionRefusal` law in `onboarding.ail`. This is the step that lets the browser propose a profile under a passkey without reusing the mint or allowance judges. The store, migration and routes (S2b–S2e) are sized but not yet planned.

**Pick:** row 269 Phase 2a S2 plan, which was 527's **Next**. Row 273 S2h still waits on D-WORLD-148.
- **Clause map:** 1.0 clauses 1–7 MET. None is UNMET, so no critical-path row competes.
- **Ledger:** 2 OPEN (D-WORLD-146, D-WORLD-148), unchanged; `mission_decisions.sh --check` valid, 134 rows.
- **Gate 0:** stamped first.
  - `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #845 had 0 allowlisted comments of 49. Both watermarks are absent, so the whole issue was read.
  - Step 6a: 0 crash notices; 1 transcript-scan notice on #845 (fire `world-1797098934-59409`, iteration 523; already reported at 524–527).
  - `mission-world` inbox: 0 unread.
  - No rotation due (#845 opened Monday 2026-12-07; today is Sunday).
- **Gate 1:** local dev was 5 behind origin (527's merges); fast-forwarded to `c23225ea` (untracked files only in the main checkout).
  - No open PRs.
  - Dev CI on `c23225ea`: 4 checks, all success.
  - **Skill drift:** the resolved symlink target (the ailang main checkout, 87 commits behind its origin) differed from origin on `resources/gate-2-pick.md`, `gate-3-route.md`, `gate-4-record.md` and `gate-5-retro.md` (model names and fleet D-FLEET-54's re-screen sentence). The pin copy matched origin on every file. This iteration followed the origin/pin version.
- **Already-landed check:** no `*-s2-sprint-plan.md` for this design on origin/dev; `git log origin/dev --grep=S2` showed only row 273 and record commits.
- **Orphan traces:** none. Every mission slot held 527's landed work.

**Routing evidence:** base=`c23225ea23abe41b773727b18054292c92cb3cf5`@2026-12-13T14:10:21Z (Gate 1). The Gate 3 snap was identical, so there was no drift. Gate 3b target: this iteration's own merge (below).
- **Resolver (driver env):** `derive-planner-lane.sh` → `opus fail-closed:env-pin` (planner `agent-tool opus`; codex over ration, per `MISSION_ROUTING_NOTE`). Evaluator `agent-tool sonnet`. The generator was the Opus planner, so a Sonnet judge is independent of it. No designer (the design is r2, quorum-reviewed at 521) and no executor this fire.
- **Planner:** Agent `opus` (`general-purpose`), foreground, slot `plan-1` on `plan/world-iter528-row269-s2` at `c23225ea`. 3,125 s, 175 tool uses, 184,191 tokens. `PLAN_STATUS: FINAL`, commit `1a203e28`, only the two plan files changed, JSON well-formed (`jq -e`).
- **Evaluator:** Agent `sonnet` (`general-purpose`), foreground, its own slot `judge-1` at `1a203e28`. 635 s, 42 tool uses, 154,576 tokens. It returned its whole report in its final message (the harness blocks subagent report files). It left its worktree clean at `1a203e28`.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · planner Agent `opus` 184,191 · evaluator Agent `sonnet` 154,576.
- **Metered:** $0 of the $5 budget.
- **Operator's standing request met:** the planner ran on the lane the resolver named (`agent-tool opus`) through the Agent tool. The evaluator ran through the Agent tool on its resolved lane (`sonnet`), in its own slot. Generator `claude-opus-5-5`, judge `claude-sonnet-5-5`: different models from the same vendor. No role failed to spawn.

**What landed (PR #992; commits `1a203e28` plan, `99b05c65` judge r1 amendments; docs only):**
- `design_docs/planned/w-ui-profile-propose-and-presets-s2-sprint-plan.md` and `sprint_w-ui-profile-propose-and-presets-s2.json`.
- **The cut.** The design's own rule decides it: "cut after codec+proof if S2 exceeds one V4 sprint budget".
  - S2a covers codec, proof and law: S2a1 211 · S2a2 150 · S2a3 166 · S2a4 218 · S2a5 162 · S2a6 206 · S2a7 180 · S2a8 90. The per-checkpoint cap is 250 and the sprint cap is 1,500.
  - S2b covers the store and the migration to version 14 (~1,230), S2c confirmation, claim and judge (~1,030), S2d the draft and read routes (~860), and S2e the confirm route (~820). These figures are extrapolated from the S2a trial, and each sub-sprint gets its own planner run.
- **Planner trial** (scratch, `~/.ailang/state/world-iter528/plan-scratch/`):
  - 1,350 lines (+1,346/−4), patch sha256 `0bebf7d4…8541`.
  - Pinned rc.5 on the sketch: `check` clean, `verify` 3/3, `test` 56/56, `ai-check` rc 0. The Leg 2j sentinel goes red when the last row is deleted (52/53), and the control is green.
  - Mutants: 78 run, 75 killed. The survivors are N0 and N1 (null controls) and D5 (equivalent; D5+D6 together are killed).
  - Runner legs on the trial: all green, including `verify_ail` (53 onboarding names), the whole `host/verifygate` package (255 s) and V4 parity (20 and 34 PASS).
  - Whole `go test ./...`: rc 1, from two packages S2a does not touch (`host/surfacepage TestDecidePageScript`, `scripts/marketingcheck …/shell-hup`). Both pass when re-run alone on the trial and on base, so they are load flakes.
  - Runner `outside-s2.sh`, sha256 `738a7ded…d8e5`.
- **Premises the planner found false:**
  - the S1 plan's 2,000–2,600 estimate for S2 (codec+proof alone measured 1,350, and all of S2 extrapolates to about 5,300);
  - the design's route site `daemon.go:1313–1314` (the allowance block; the V4 family registers through `operatorRoutes` at `:1334`);
  - `host/lawratchet` counts a function as covered when its name appears in a drift-test comment (demonstrated; the plan uses written exemptions instead; recorded for row 307);
  - CLAUDE.md's v0.64.1 pin (the gate binary is rc.5).

**Judge r1 (Agent `sonnet`): PASS 78.** The breakdown was fidelity 17/20, premises 14/15, mutation and witnesses 11/20, sizing 13/15, census/CI 14/15 and runner/contracts 9/15.
- It re-measured 17 premise rows and all matched, including `credentialsSchemaVersion` 13 (`credentials.go:61`), the cap of 16 (`operator_actions.go:206`), the `usePasskey` callers (none in `allowances.go`), the route table, the verifygate pins and the ten V4 analogue commit sizes.
- It applied the trial and confirmed every gate green: verifygate 198 s, `verify_ail.sh` 53 names, the Leg 2j sentinel. 12 of the 17 plan mutants it re-ran were killed as claimed, and N0 and D5 survived as planned.
- **B1 (blocking):** the law's `ensures` can be weakened unnoticed. With `|| true` appended to any of five conjuncts (T1–T5), `verify` still reports VERIFIED, 56/56 tests pass, and the ensures-names probe passes.
- **Non-blocking findings:**
  - N0: ten adjacent precedence orders are unwitnessed. The plan said 8 multi-fault rows; there are 7.
  - N1: three witness gaps — destination `/`, an untagged toolchain that sorts above its predecessor, and a decode at exactly 131,072 bytes.
  - N2: two prose errors (the control-character claim, "both rand packages").
  - N3: the runner's named legs assert only the top-level `TestOnboardingProof`.
  - N4: duplicated Git/agent regexes with no drift test.
  - N5: the stale CLAUDE.md pin.
- **Controller reproduction of B1** (own scratch copy, `~/.ailang/state/world-iter528/ctl-scratch/T`, run from `design_docs/` with pinned rc.5): the control read `3 exported functions: 3 verified`. With the schema conjunct rewritten to `(schemaOk || result == "schema" || true)`, the reading was unchanged, and `TestOnboardingDerivationLaws` was `ok`. The file was restored (`cmp`).
- **Amendments E1–E6** (commit `99b05c65`, using the judge's proposed text):
  - **E1:** S2a1 splits into S2a1a (211) and S2a1b (~30), landing as two commits in one PR and one merge. S2a1b adds an ensures golden (sha256, no standalone `true` token, exactly 6 conjuncts) and the ten adjacent-pair precedence rows. `minRows` and Leg 2j rows go to 38, and the exact names to 63.
  - **E2:** S2a4 is cut up front into S2a4a and S2a4b, with the three N1 rows. The judge confirmed in its `T3` tree that each row kills its mutant.
  - **E3:** the runner's named legs also assert the family subtests due at each checkpoint.
  - **E4:** a control-character refusal (preferred) or narrowed prose; `pure-approval` also greps `math/rand/v2` and `context.`.
  - **E5:** the estimate goes to ≈1,426 and the cap stays 1,500.
  - **E6:** N4 goes to row 307 and N5 to the fleet.
- **No r2 round.** The amendments transcribe the judge's own proposed rows and probe, and it measured the N1 rows killing their mutants. The controller's only original content is the S2a1b ≤60-line stop rule and the E5 arithmetic.

**Gate 3b:** PR #992 CI on head `99b05c65`: attempts 1 and 2 were 3/4, red only in the race job on row 266's `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision` (instances 20 and 21; same message shape; the two DATA RACE blocks were the gate's own `racecontrol`). The PR changes no code (`git diff --stat c23225ea 99b05c65 -- . ':!design_docs'` empty), and `c23225ea` was 4/4 on dev. Controller negative control: `go test -race -count=8` of that test at `1a203e28` passed 8 of 8. Attempt 3 (run 49126815268) was **4/4**, using a run-level poller with a fresh verdict path per attempt. Then: `MERGEABLE CLEAN` on that head with base `c23225ea` (dev unmoved); merged with `--match-head-commit` → `23cf82e2acea5279fa8af729f20e7d09c0458a37`; merge tree byte-identical to the head (empty diff). Closing-keyword scan of the body and commits: 0 hits. Secret scan of the PR body: `verdict=clean hits=0 control=ok`.

**Dev CI on `23cf82e2`:** run 49133034008 confirmed to exist for the merge SHA before polling; **4/4 at attempt 1** → **LANDED**.

**Ruled out:**
- **Asking the planner to trial all of S2.** At ≈5,300 lines that is four planner fires of trial work. The design's cut rule already says to stop at codec+proof, and S2b–S2e get their own plans from measured S2a velocity.
- **A second judge round on the amendments.** They are the judge's own rows. For B1, the controller's reproduction plus a golden-hash probe kills any `ensures` edit by construction.
- **Fixing the `host/lawratchet` comment-satisfiable coverage here.** It is a gate-hygiene defect outside S2's scope, so it goes to row 307.

**Frictions:**
1. **The S2 size estimate was off by about 2×** (2,000–2,600 → ≈5,300). This is the fourth plan in a row whose slices measured well above their estimate, and the cause is the same: witness rows. Measuring the first sub-sprint's trial before outlining the rest is what caught it this time.
2. **The planner's own `pure-approval` control was false at first** (neither control file imports `"os"`). It caught this with a sentinel. Rule 3a aimed at a new leg.
3. **A Z3-verified `ensures` can be weakened with `|| true` and still verify** — by construction, since a weaker contract is still a true contract. A names-present probe does not pin the contract. Any future law in this repo needs a golden, not just a names check. One instance; no rule change.

**Process fix:** none. E1–E6 bind the S2a plan.

**Bar-moving check (Gate 5 2c):** the last three landings (526 S1d, 527 S1e, 528 S2 plan) moved no UNMET clause, because none is UNMET. Not drift. **Harness share:** 0/20 (window 509–528; the attended-only rule holds).

**Next:** row 269 Phase 2a **S2a1a + S2a1b executor run**: the law floor plus E1's ensures golden and ten precedence rows, as two commits in one PR (≈241 lines). Re-pin `outside-s2.sh` with E3's family assertions first.
- Row 273 S2h waits on **D-WORLD-148**.
- Then S2a2–S2a8, then plan S2b.
- Row 151 waits on D-WORLD-146.
- Hygiene rows 307 (+ lawratchet comment coverage, N4), 305, 304, 303, 265/266, 297–299, 301 and 302 run under rule (d). Row 300 needs a measurement first.

## 529 — 2026-12-13 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2a1a + S2a1b LANDED (PR #994): the `onboardingActionRefusal` law floor (211 lines, trial-verbatim) and its contract pins (58 lines: a sha256 golden over the whole contract window, eleven adjacent-pair rows, a duplicate-row check); judge Agent `opus` r1 PASS 86 with 2 blocking (reproduced, fixed), r2 PASS 94, 0 blocking [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a S2a now has its law floor on `dev`: the refusal order for the signed onboarding action (shape, then passkey proof, then identity, then conflict) as a Z3-verified AILANG law with a pure Go mirror bound to it by row replay. S2a is at 269 of its 1,500-line cap; S2a2 (envelope types and canonical bytes) is next.

**Pick:** row 269 Phase 2a S2a1a + S2a1b, which was 528's **Next**. Row 273 S2h still waits on D-WORLD-148.
- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 2 OPEN (D-WORLD-146, D-WORLD-148), unchanged; `mission_decisions.sh --check` valid.
- **Gate 0:** stamped first.
  - `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #845 had 0 allowlisted comments of 51; #752 (prev) 0 of 46. Both watermarks absent, so both issues were read whole.
  - Step 6a: 0 crash notices; 1 transcript-scan notice on #845 (fire `world-1797098934-59409`, iteration 523; already reported at 524–528).
  - `mission-world` inbox: 0 unread. Two controlplane notices on the shared list (World and stapledon: the mission Go cache `~/.cache/ailang-mission-go` is 40 GB) — informational, no action from this loop.
  - No rotation due (#845 opened Monday 2026-12-07; today is Sunday).
- **Gate 1:** local dev = origin/dev = `7123c5c1` (untracked files only in the main checkout). No open PRs.
  - Dev CI on `7123c5c1`: 4 checks, all success.
  - **Skill drift:** the resolved symlink target (the ailang main checkout, 87 commits behind its origin) differed from origin on `resources/gate-2-pick.md`, `gate-3-route.md`, `gate-4-record.md` and `gate-5-retro.md` — the same four files as 528. The pin copy matched origin on every file; this iteration followed the pin/origin version.
- **Already-landed check:** `onboardingActionRefusal` absent from the tree; `git log origin/dev --grep=S2a1` showed only 528's plan commit.
- **Orphan traces:** none. Every mission slot was clean and held landed work.

**Routing evidence:** base=`16c09a95112a435ef860df0ae09f0329ded89642`@2026-12-13T19:12:36Z (Gate 4). Gate 1 base `7123c5c1073bb7f8c979ae53d475e5bdf02c0cea`@2026-12-13T18:10:13Z; the Gate 3 snap was identical (no drift). Gate 3b targets: PR head `769b3ff0`, then this iteration's own merge (below).
- **Resolver (driver env):** executor `recipe claude:claude-sonnet-5-5 declared:provider-pin` (codex over ration, per `MISSION_ROUTING_NOTE`); evaluator `reroute opus generator-equals-judge` (the fallback chain's `pi:openrouter/minimax` is over ration, sonnet is the executor's model) → Agent `opus`. No designer or planner this fire.
- **Executor:** `claude-sub -p --model claude-sonnet-5-5` through `mission_scoped_run.sh claude-role` (probe `ok`, rc 0), slot `exec-1` on `sprint/world-iter529-row269-s2a1` at `7123c5c1`, bounded at 1,800 s per run.
  - Run 1 (S2a1a + S2a1b): rc 0, 329 s, 27 turns; 54 in + 68,859 cache-create + 1,517,061 cache-read + 22,093 out. `STATUS: DONE`, no git writes, `.snap/S2a1a/` and `.snap/S2a1b/`.
  - Run 2 (judge r1 fixes): rc 0, 288 s, 23 turns; 46 in + 47,410 cache-create + 1,040,563 cache-read + 14,830 out. `STATUS: DONE`, `.snap/S2a1b-r2/` byte-identical to the tree (`cmp` ×3).
  - Subscription, so $0 metered (CLI list-price equivalents $0.65 and about $0.45).
- **Evaluator:** Agent `opus` (`general-purpose`), foreground, two rounds, each in its own judge slot.
  - r1: slot `judge-1` at `672b3183`; 722 s, 47 tool uses, 124,836 tokens; PASS 86, 2 blocking.
  - r2: slot `judge-2` at `769b3ff0`; 679 s, 41 tool uses, 116,153 tokens; PASS 94, 0 blocking.
  - Both returned the whole report in the final message (the harness blocks subagent report files); saved to `~/.ailang/state/world-iter529/ctl-scratch/judge/REPORT-r1.md` and `REPORT-r2.md`. Both left their worktrees clean.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `claude:claude-sonnet-5-5` 1,608,067 (r1) + 1,102,849 (r2) · evaluator Agent `opus` 124,836 (r1) + 116,153 (r2).
- **Metered:** $0 of the $5 budget.
- **Operator's standing request met:** the executor ran on the lane the resolver named — `recipe claude:claude-sonnet-5-5`, for which the routing table says the Agent tool is NOT the valid path, so it ran through the claude-sub recipe. The evaluator ran through the Agent tool on the resolver's reroute (`opus`), twice, each in its own slot. Generator `claude-sonnet-5-5`, judge `claude-opus-5-5`. No role failed to spawn.

**What landed (PR #994; commits `04072662` S2a1a, `769b3ff0` S2a1b):**
- **S2a1a (211 lines, the planner trial's S2a1 unchanged):** `onboarding.ail` gains `onboardingShapeClass`, `onboardingProofClass` and the exported `onboardingActionRefusal` (19 facts, Z3 `ensures` of 6 conjuncts, 28 rows; file sha256 `e51426f5…` = trial); `host/approval/onboarding_law.go` (pure mirror, `{ok, class}` table, `3072335e…`); `TestOnboardingDerivationLaws` (`2463a24a…`); `verify_ail.sh` REQUIRED_VERIFIED + Leg 2j (25 → 53 names); one `semantic-laws.json` binding (28 → 29).
- **S2a1b (58 lines over S2a1a):** `contractGolden` `b224ba3a…` = sha256 of the comment-stripped, whitespace-collapsed text from `func onboardingShapeClass(` through the law's `ensures` (helpers, signature, any `requires`, `ensures`); on the `ensures`-only text, no standalone `true` token and exactly 6 top-level conjuncts; the names probe kept; eleven adjacent-pair rows (E1's ten + approver/assertion); a duplicate-row check; `minRows`/Leg 2j 39 (64 names).
- The controller rebuilt both commits from the executor's snapshots; the final tree was `shasum -c`-identical to the executor's (5/5), S2a1a alone was green (named 28 rows, `verify_ail` all 53, ratchet, semantic-share, fmt).
- Runner re-pinned with E3 at `~/.ailang/state/world-iter529/run-scratch/outside-s2.sh` (sha256 `d704941f…`; base `7123c5c1`): `named-s2a2..8` now also require every family subtest due (`named-s2a4` split into `-s2a4a`/`-s2a4b`), and `pure-approval` greps `"math/rand/v2"` and `context.` (E4(b)). E3 readings: trial `named-s2a8` rc 0 with all 8 families; base rc 3. E4(b) sentinels: `context.` rc 1, `math/rand/v2` rc 1, clean control rc 0.

**Judge r1 (Agent `opus`, `672b3183`): PASS 86** — fidelity 24, gates 15, mutation 20, size 15, honesty 12.
- **B1 (blocking):** the E1 golden hashed only the `ensures`. **Controller reproduction** (`ctl-scratch/repro`, pinned rc.5): `requires { false }` added before `ensures` → `3 exported functions: 3 verified`, test 0 failed, `TestOnboardingDerivationLaws` `ok`. The judge also showed `requires { schemaOk }` and a widened shape class pass the real `verify_ail.sh`.
- **B2 (blocking):** approver/assertion had no row. **Controller reproduction:** that swap in the Go table → `ok`; positive control, the lifetime/approver swap → FAIL at sketch line 137.
- N1 (pre-existing kind-dependent Go mutants), N2 (duplicate rows not caught), N3 (Plan decision 6 order vs the law, for S2a6).
- Also: every plan and E1(d) mutant killed; L6b's second killer (REQUIRED_VERIFIED refusing a skipped identity) measured for the first time.

**Round 2.** The executor applied the judge's B1/B2 text plus N2 (S2a1b 43 → 58). **Judge r2 (Agent `opus`, `769b3ff0`): PASS 94, 0 blocking** — fidelity 24, gates 15, mutation 26, size 15, honesty 14.
- B1, B2, N2 CLOSED by measurement at both commits; N1 still open; N3 carried to S2a6.
- New attacks failed: `requires` after `tests [` or after `ensures` (parse error), a second helper definition (MOD007), `--` lines that hide code (the pinned parser treats every variant as comment), helper rename and CRLF (fail closed). All 342 pairwise precedence swaps killed (171 Go, 171 sketch).
- **NB-1 (non-blocking, from S2a1a):** the kind check has one invalid-kind witness. Controller reproduction: `kindOK := f.Kind != "profile-activate"` → `ok`. **NB-2 (latent):** whitespace inside string literals is invisible to the golden (no such literal today).
- **Amendments E7–E8** (record PR, appended to the S2 plan): E7 binds S2a2 — two invalid-kind rows (`""`, a valid-prefix kind; 39 → 41) and a no-whitespace-in-window-literals assertion. E8 files N1 (row 307 / S2a7), N3 (S2a6 directive) and the finding that pinned `verify` sees no adjacent-pair body swap.

**Controller legs outside the sandbox** on `769b3ff0` (load 5–8): named-s2a1, verify_ail, semantic-share, lawratchet, fmt, vet, vet-linux, compile, pure-approval, no-exec-site, no-mint-judge, context-roots, broker-guard (41), v4-parity (20 + 34), whole `host/verifygate` (≈190 s), whole `host/store`, whole `host/approval` — all rc 0. The same set on `672b3183` was all rc 0. Base legs on `7123c5c1`: all rc 0 except `named-s2a1` rc 3 (the test does not exist at base — the expected reading).

**Gate 3b:** keyword scan 0 hits on the title, body and commits (control 1); secret scans clean on the body, title, diff and commits. PR #994 CI run 49149759434 on head `769b3ff0`: 4/4 green at attempt 1 (no row 266 flake this time). `mergeable` MERGEABLE / CLEAN; merged with `--match-head-commit 769b3ff0…` → merge `16c09a95112a435ef860df0ae09f0329ded89642`.

**Dev CI on the merge:** run 49151687478 (push, `16c09a95`): 4/4 green at attempt 1.

**Ruled out:**
- **Landing NB-1's one-row fix in this PR.** The judge measured it, but it would land code no judge had seen at that head; S2a2 takes it as E7 with its own review.
- **A third judge round.** Round 2 had 0 blocking findings and closed both round-1 blockers by measurement at both commits.
- **Running `go test ./...` before push.** S2a1 is not the sprint's last checkpoint; the changed packages and every census leg ran whole, and PR CI runs the full suite.

**Frictions:**
1. **E1's golden pinned the wrong window.** The iteration 528 judge proposed hashing the `ensures`; this iteration's judge showed a `requires` or a helper body changes the contract's meaning from outside it. A contract is its whole signature-to-ensures span plus the helpers it calls. One instance; captured as plan text (E7/E8), no rule change.
2. **The amendment's own pair list had a hole** (approver/assertion). Hand-enumerated "every adjacent pair" lists are claims; the judge's 171-swap simulation is the instrument that settles them, and S2's later laws should be checked the same way.
3. **zsh again:** an unquoted `$FILES` did not word-split in the commit-reconstruction step (no damage — `cp` failed on a joined path before touching the tree). Ran the rest under `/bin/bash`.

**Process fix:** none. E7–E8 bind S2a2 and later checkpoints.

**Bar-moving check (Gate 5 2c):** the last three landings (527 S1e, 528 S2 plan, 529 S2a1) moved no UNMET clause, because none is UNMET. Not drift. **Harness share:** 0/20 (window 510–529; the attended-only rule holds).

**Next:** row 269 Phase 2a **S2a2 executor run** (envelope types and canonical bytes, ≈150 + E7's ≈4 lines; runner leg `named-s2a2` with the envelope family).
- Then S2a3–S2a8 (S2a4 already cut into S2a4a/S2a4b), then plan S2b.
- Row 273 S2h waits on **D-WORLD-148**. Row 151 waits on D-WORLD-146.
- Hygiene rows 307 (+ E8 N1), 305, 304, 303, 265/266, 297–299, 301 and 302 run under rule (d). Row 300 needs a measurement first.

## 530 — 2026-12-13 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2a2 LANDED (PR #997): the `world/onboarding-action/v1` envelope types and `CanonicalOnboardingAction`, with full-byte goldens for both kinds, plus amendment E7 (two invalid-kind rows; a literal-whitespace check on the contract window); 173 lines; judge Agent `opus` r1 PASS 92, 0 blocking [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a S2a now has its envelope on `dev`: the five types a passkey-confirmed onboarding action is built from, and the canonical encoding that will be digested, stored and signed. S2a is at 442 of its 1,500-line cap. S2a3 (Validate machinery and common checks, plus E9(a) and E9(c)) is next.

**Pick:** row 269 Phase 2a S2a2 + E7, which was 529's **Next**. Row 273 S2h still waits on D-WORLD-148.
- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 2 OPEN (D-WORLD-146, D-WORLD-148), unchanged; `mission_decisions.sh --check` valid (134 rows).
- **Gate 0:** stamped first.
  - `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #845 had 0 allowlisted comments of 53. Both watermarks are absent, so the step-6a read covered #845 and #752 whole.
  - Step 6a: 0 crash notices; 1 transcript-scan notice on #845 (fire `world-1797098934-59409`, iteration 523; already reported at 524–529).
  - `mission-world` inbox: 0 unread. One controlplane notice on the shared list: the mission Go cache `~/.cache/ailang-mission-go` is now 46 GB (40 GB at 529). This is informational; the loop takes no action.
  - No rotation due (#845 opened Monday 2026-12-07; today is Sunday).
- **Gate 1:** local dev fast-forwarded `7123c5c1` → `792eb3dc` (529's record merge; untracked files only in the main checkout). No open PRs.
  - Dev CI on `792eb3dc`: 4 checks, all success.
  - **Skill drift:** the resolved symlink target is the ailang main checkout, 92 commits behind its origin. It differed from origin on `SKILL.md` and on `resources/gate-2-pick.md`, `gate-3-route.md`, `gate-4-record.md` and `gate-5-retro.md`. That is 529's four resource files plus `SKILL.md`, whose origin copy now says the copy equal to `origin/dev` wins. The delta is model names, the evaluator-reroute target rule, and a pi probe note. This iteration followed the origin version.
- **Already-landed check:** `host/approval/onboarding_action*.go` absent; `git log origin/dev --grep` for S2a2 / `CanonicalOnboardingAction` returned nothing.
- **Orphan traces:** none. All eight mission slots were clean and held landed work.

**Routing evidence:** base=`a8198d38c05ea33f2ab48b6cf6c894d18901d33d`@2026-12-13T22:44:57Z (Gate 4). Gate 1 base `792eb3dca63ab0309579e38036e3a21ed0fe24b0`@2026-12-13T22:10:24Z; the Gate 3 snap was identical (no drift). Gate 3b targets: PR head `c670561d`, then this iteration's own merge (below).
- **Resolver (driver env):** executor `recipe claude:claude-sonnet-5-5 declared:provider-pin` (codex over ration, per `MISSION_ROUTING_NOTE`). Evaluator `reroute opus generator-equals-judge`: the fallback chain's `pi:openrouter/minimax` is over ration and sonnet is the executor's model, so it went to Agent `opus`. No designer or planner ran this fire.
- **Executor:** `claude-sub -p --model claude-sonnet-5-5` through `mission_scoped_run.sh claude-role`. Probe rc 0 (`ok`). It ran in slot `exec-1` on `sprint/world-iter530-row269-s2a2` at `792eb3dc`, bounded at 1,800 s.
  - Run 1: rc 0, 193 s, 25 turns; 48 in + 69,771 cache-create + 1,402,937 cache-read + 18,458 out. `STATUS: DONE`, no git writes, `.snap/S2a2/`.
  - Subscription, so $0 metered (CLI list-price equivalent $0.60).
- **Evaluator:** Agent `opus` (`general-purpose`), foreground, one round, slot `judge-1` at `c670561d`. 611 s, 37 tool uses, 124,248 tokens; PASS 92, 0 blocking. It returned the whole report in its final message (the harness blocked the report file), saved to `~/.ailang/state/world-iter530/judge-scratch/REPORT-r1.md`. Worktree left clean.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `claude:claude-sonnet-5-5` 1,491,214 · evaluator Agent `opus` 124,248.
- **Metered:** $0 of the $5 budget.
- **Operator's standing request met:** the executor ran on the lane the resolver named, `recipe claude:claude-sonnet-5-5`. The routing table says the Agent tool is NOT the valid path for that lane, so it ran through the claude-sub recipe. The evaluator ran through the Agent tool on the resolver's reroute (`opus`), in its own slot. Generator `claude-sonnet-5-5`, judge `claude-opus-5-5`. No role failed to spawn.

**What landed (PR #997; commit `c670561d`, 170 added, 3 removed, 6 files):**
- **S2a2 (plan §S2a2):** `host/approval/onboarding_action.go` (new, 89 lines, pure; imports `bytes` and `encoding/json` only). It adds:
  - the constants `OnboardingActionSchema` and `MaxOnboardingActionBytes`;
  - the `OnboardingService`, `OnboardingFileID`, `OnboardingAction`, `OnboardingProfileIntent` and `OnboardingPresetIntent` types, with JSON tags in design order;
  - `CanonicalOnboardingAction`, which turns HTML escaping off and trims the trailing LF.
- `host/approval/onboarding_action_test.go` (new, 67 lines): `TestOnboardingProof/envelope` with full-byte goldens for **both** kinds and the HTML-escape row. One `semantic-laws.json` exemption. Regex vars are deferred to S2a4, as the plan allows.
- **Controller addition beyond the plan:** the preset-create golden. The plan's single profile golden left every preset-intent tag and the `profile`/`preset` omitempty pair without a killer (rule 3n: anchor mutants to the diff).
- **E7(a):** two rows in `onboardingActionRefusal`, `""` (the judge's measured row) and `"preset"`, both expecting `"kind"`. `minRows` and Leg 2j go 39 → 41 (66 names). `contractGolden` `b224ba3a…` is unchanged.
- **E7(b):** `TestOnboardingDerivationLaws` fails on any whitespace-bearing string literal in the contract window. It counts 31 literals; the judge counted 31 by hand (10 shape helper, 7 proof helper, 14 `ensures`).
- The controller checked `.snap/S2a2/` against the tree with `cmp` (6 of 6 files) and committed from the tree. The committed files are `shasum -c`-identical to the executor's reported digests (6 of 6).
- Runner re-pinned at `~/.ailang/state/world-iter530/run-scratch/outside-s2.sh` (sha256 `63514904…`): only `BASE_SHA` (`792eb3dc`) and `S` changed from 529's `d704941f…`.

**Executor mutants, all killed:**
- E1–E4 and P1–P3;
- NA5, NA6 and a prefix form, in the Go mirror and in the sketch body;
- the E7(b) sentinel, which fails with its own message (`literal-whitespace check failed: … "str ings"`).

**Judge r1 (Agent `opus`, `c670561d`): PASS 92, 0 blocking.** Fidelity 24, gates 15, mutation 24, size 15, honesty 14.
- **What it re-ran:** every gate, including the whole of `host/approval`, `host/store` and `host/lawratchet`, and `verify_ail.sh` (`all 66 onboarding sketch named tests pass`). Pinned `test` 69/69, `verify` 3/3.
- **Mutants:** every plan, directive and E7 mutant killed. 40 of 40 tag renames killed. 34 of 35 adjacent field swaps killed; the survivor is Profile↔Preset, which is equivalent because only one intent is ever set. W1g/W2g/W3g show the whitespace check fires even with the golden updated.
- **Non-blocking findings:**
  - **NB-1:** `omitempty` on any of the five legitimately-zero preset fields survives, because the fixture sets all five. **Controller reproduction** (`ctl-scratch/repro`): `se_tools,omitempty` → `TestOnboardingProof` ok; positive control `model,omitempty` → FAIL `canonical bytes (preset-create):`.
  - **NB-2:** four Go-only kind variants survive the rows (suffix-extended, `EqualFold`, a `profile` prefix, `TrimSpace`). The sketch's Z3 contract still pins the kind set exactly.
  - **NB-3:** the literal regex mis-pairs on `\"`, and the whitespace set misses VT, FF, NBSP and U+0085. Exploiting either needs a same-diff golden edit.
  - **NB-4:** the executor's sketch "prefix" mutant was mislabelled (it enumerates the tested values). The judge's true `startsWith` mutant is killed too.
  - All four go to the S2 plan as **amendment E9**: NB-1 and NB-3 bind S2a3, NB-2 binds S2a4b or row 307.

**Controller legs outside the sandbox** on `c670561d` (load 3.4–9.4), all rc 0:
- named-s2a2 + envelope family + `-laws`, verify_ail, semantic-share, lawratchet;
- fmt, vet, vet-linux, compile;
- pure-approval, no-exec-site, no-mint-judge, context-roots, broker-guard (41);
- v4-parity (20 + 34);
- the whole of `host/approval`, `host/store` and `host/verifygate` (191 s).

Base legs on `792eb3dc`: all rc 0, except `named-s2a2` rc 3, the expected reading because the test does not exist at base.

**Gate 3b:**
- Keyword scan: 0 hits on the title, body and commit (positive control 1). Secret scan clean on the title, body, commit and diff (`verdict=clean hits=0 control=ok`).
- PR #997 CI run 49172746014 on head `c670561d`: 4/4 green at attempt 1. `mergeable` MERGEABLE / CLEAN. Merged with `--match-head-commit c670561d…` → merge `a8198d38c05ea33f2ab48b6cf6c894d18901d33d`.

**Dev CI on the merge:** run 49174334737 (push, `a8198d38`). Attempt 1 was 3/4: `go host build + test gate` failed in its apt step, before any Go ran (`packages.microsoft.com … noble InRelease 403 Forbidden`, "no longer signed", exit 100), while the same job had passed on the PR head 30 minutes earlier. Re-running only that job gave attempt 2: 4/4 green → LANDED.

**Ruled out:**
- **A second judge round for NB-1 to NB-3.** None is blocking, NB-1's fix belongs with S2a3's preset rows, and landing it here would add code no judge had seen at this head (529's rule for NB-1 of S2a1).
- **Running `go test ./...` before push.** S2a2 is not the sprint's last checkpoint. The changed packages ran whole, every census leg ran, and PR CI runs the full suite.

**Frictions:**
1. **The plan's single profile golden would have shipped 14 unwitnessed JSON tags.** The directive's preset golden closed it before the run, and the judge's tag sweep confirmed it (40/40). Even so, legitimately-zero fields need their own fixture (NB-1). One instance; captured as E9(a), no rule change.
2. **`timeout` is not on this rig's PATH** (macOS). The lane probe ran under the plan's `bounded.py` instead. No damage.
3. **A runner-side apt red on the dev merge** (Microsoft package repo 403 / unsigned, in the host job's tool-install step). It was attributed from the job log before any re-run, and one `rerun --failed` cleared it. It is a provider-side instance with no row; if it recurs, the install step needs a fallback (a CI change, so a row, not a fix inside a sprint).

**Process fix:** none. E9 binds S2a3 and S2a4b.

**Bar-moving check (Gate 5 2c):** the last three landings (528 S2 plan, 529 S2a1, 530 S2a2) moved no UNMET clause, because none is UNMET. That is not drift. **Harness share:** 0/20 (window 511–530; the attended-only rule holds).

**Next:** row 269 Phase 2a **S2a3 executor run**: Validate machinery and common checks, ≈166 lines, plus E4(a)'s control-character refusal, E9(a)'s zero-field preset golden and E9(c)'s literal-check hardening. Runner leg `named-s2a3`.
- Then S2a4a/S2a4b (with E9(b)'s kind rows), S2a5–S2a8, then plan S2b.
- Row 273 S2h waits on **D-WORLD-148**. Row 151 waits on D-WORLD-146.
- Hygiene rows 307, 305, 304, 303, 265/266, 297–299, 301 and 302 run under rule (d). Row 300 needs a measurement first.

## 531 — 2026-12-14 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2a3 LANDED (PR #999): `OnboardingAction.Validate` and its common checks (the bound law picks every class), plus E4(a) control-character refusal with LF allowed in review only, E9(a)'s zero-field preset golden and E9(c)'s escape-aware literal check; 194 lines; judge `pi:openrouter/minimax/minimax-m3` r1 PASS 98, 0 blocking [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a S2a can now refuse a malformed onboarding action with the law's class: schema, strings (now including control characters), id, kind, intent presence, review and the 128 KiB cap. S2a is at 636 of its 1,500-line cap. S2a4a (binding, paths and artifact, plus E10(a)) is next.

**Pick:** row 269 Phase 2a S2a3 + E4(a) + E9(a) + E9(c), which was 530's **Next**. Row 273 S2h still waits on D-WORLD-148.
- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 2 OPEN (D-WORLD-146, D-WORLD-148), unchanged; `mission_decisions.sh --check` valid (134 rows).
- **Gate 0:** stamped first.
  - `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #845 had 0 allowlisted comments of 55. Both watermarks are absent, so the step-6a read covered #845 and #752 whole.
  - Step 6a: 0 crash notices; 1 transcript-scan notice on #845 (fire `world-1797098934-59409`, iteration 523; already reported at 524–530).
  - `mission-world` inbox: 0 unread. One controlplane notice on the shared list: the mission Go cache is now 48 GB (46 GB at 530). Informational; the loop takes no action.
  - No rotation due: it is Monday 03:xx local, before the 07:00 boundary, and #845 has 55 comments.
- **Gate 1:** local dev = origin/dev = `2ec7a69e` (530's record merge; untracked files only in the main checkout). No open PRs.
  - Dev CI on `2ec7a69e`: green at 530's record (4/4).
  - **Skill drift:** the resolved symlink target is the ailang main checkout, now 94 commits behind its origin. It differs from origin on `SKILL.md` and on `resources/gate-2-pick.md`, `gate-3-route.md`, `gate-4-record.md` and `gate-5-retro.md` (the same five files as at 530). The pin worktree matches origin, so this iteration read every gate from the pin, following `SKILL.md`'s origin text: the copy equal to `origin/dev` wins.
- **Already-landed check:** `OnboardingAction.Validate` absent at base; `git log origin/dev -i --grep S2a3` returned nothing.
- **Orphan traces:** none. All eight mission slots were clean and held landed work.

**Routing evidence:** base=`d0c251859ab77172f4eebe57c5d2415743283d12`@2026-12-14T03:02:27Z (Gate 4). Gate 1 base `2ec7a69e016e4b5c0286ea2a8415337fc61485f7`@2026-12-14T02:10:03Z; the Gate 3 snap was identical (no drift). Gate 3b targets: PR head `b0f8a888`, then this iteration's own merge (below).
- **Resolver (driver env):** executor `recipe claude:claude-sonnet-5-5 declared:provider-pin` (codex over ration, per `MISSION_ROUTING_NOTE`). Evaluator `reroute pi:openrouter/minimax/minimax-m3 generator-equals-judge`. `MISSION_OVER_RATION` was `codex` only this fire, so `openrouter` was in ration and the reroute target was used as printed (at 529 and 530 it was over ration and the resolver went to Agent `opus`). No designer or planner ran this fire (design r2 quorum-reviewed at 521; plan landed at 528).
- **Executor:** `claude-sub -p --model claude-sonnet-5-5` through `mission_scoped_run.sh claude-role`. Probe rc 0 (`ok`). It ran in slot `exec-1` on `sprint/world-iter531-row269-s2a3` at `2ec7a69e`, bounded at 1,800 s.
  - Run 1: rc 0, 269 s, 18 turns; 34 in + 73,410 cache-create + 1,059,731 cache-read + 19,591 out. `STATUS: DONE`, no git writes, `.snap/S2a3/`.
  - Subscription, so $0 metered.
- **Evaluator:** `scripts/mission_pi_run.sh --model openrouter/minimax/minimax-m3`, in slot `judge-1` at `b0f8a888`, `--max-seconds 3600 --tool-stall-seconds 900`. Probe (bare `pi --no-tools --no-extensions`) rc 0, `stop`, `mc_pi_provider_errors` `final_error=false`.
  - The PI handshake preamble was delivered verbatim; the judge reports `session_protocol_ack` `acked=true`.
  - Verdict `ok`, fenced, 558 s, 165 tool executions, 116 turns. Tokens: 146,744 in + 8,729,728 cache-read + 61,332 out. **$0.64 metered** (NDJSON `usage.cost`).
  - Tree restored: `git status --porcelain` shows only `.judge/`.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `claude:claude-sonnet-5-5` 1,152,766 · evaluator `pi:openrouter/minimax/minimax-m3` 8,937,804.
- **Metered:** $0.64 of the $5 budget.
- **Operator's standing request met:** both spawned roles ran on the lanes the resolver named, each through its own lane's recipe. The resolver answered `recipe` for the executor and `reroute <provider:model>` for the evaluator, and the routing table says the Agent tool is not a valid path for a `provider:model` lane, so neither used the Agent tool. The independent evaluator ran: generator `claude-sonnet-5-5` (Anthropic), judge `minimax-m3` (MiniMax), a different model and vendor. No designer or planner was due, and no role failed to spawn.

**What landed (PR #999; commit `b0f8a888`, 192 added, 2 removed, 4 files):**
- **S2a3 (plan §S2a3):** `host/approval/onboarding_action.go` (+96, pure; adds `fmt`, `reflect`, `unicode/utf8`):
  - `OnboardingRefusalError{Class, Err}` with `Unwrap`;
  - `onboardingJudgement` with `fail`, `facts(kind)` and `verdict(kind)`. The verdict asks the bound `OnboardingActionRefusal` mirror for the class, so Go never decides precedence;
  - `OnboardingAction.Validate` and `shape`, with independent schema, strings, id, intent-presence, review and canonical-size checks. The kind is judged by the mirror;
  - the string walk over the action and, explicitly, `*Profile` and `*Preset`.
- One `semantic-laws.json` exemption (`OnboardingAction.Validate`; exemptions 94 → 95).
- `host/approval/onboarding_action_test.go` (+92): `obClass`/`obRows` (`errors.As`, class asserted on every row) and 25 rows. They include the 131,072-byte boundary (accepted, with the exact length asserted), one byte over (`size`), and the precedence row "schema before kind and review".
- **E4(a), a controller decision recorded in the directive:** C0 controls and DEL are refused in every leaf as `strings`, and only `review` may hold LF. The evidence: the V4 sibling builds its review text with `\n` (`host/store/operator_finish_review.go:53`), and design §2.2 carries "the exact rendered review text". Rows: ESC, CR and TAB in review; DEL in a service field; 0x01 in the preset intent; LF in the profile intent and in a service field (the exemption's scope); and the accepted control "LF in review is accepted". The judge reviewed the decision and found no conflict.
- **E9(a):** the zero-field preset golden (`se_tools:false`, empty `profile`/`profile_sha`/`health_build`, `health_started_at:0`), which also passes `Validate`.
- **E9(c):** `host/store/onboarding_derive_drift_test.go` (+3/−2): the literal regex is escape-aware (`"(?:[^"\\]|\\.)*"`) and the space test is `unicode.IsSpace`. Still 31 literals; `contractGolden` unchanged.
- The controller checked `.snap/S2a3/` against the tree with `cmp` (4 of 4 files) and committed from the tree.
- Runner re-pinned at `~/.ailang/state/world-iter531/run-scratch/outside-s2.sh` (sha256 `23d2628f…`): only `BASE_SHA` (`2ec7a69e`) and `S` changed from 530's `63514904…`.

**Executor mutants:** E5, E6, E7, E8, E24 and E25; `profile-activate` accepted; intent presence off; the four E4(a) mutants (control check off, LF widened to every leaf, LF exemption removed, CR allowed in review); and the five E9(a) `omitempty` mutants (each killed only by the zero-field golden). All were killed. N0 survived, as the null control must. P18 (early return) and P19 (reversed order) survive alone, and the executor argued both are equivalent at S2a3. P18+P19 with schema moved last is killed by the precedence row.

**Judge r1 (`pi:openrouter/minimax/minimax-m3`, `b0f8a888`): PASS 98, 0 blocking.** Fidelity 25, gates 15, mutation 28, size/census 15, honesty 15.
- **What it re-ran:** 10 gates, including the whole of `host/approval` and `host/store`, and `verify_ail.sh` (`all 66 onboarding sketch named tests pass`).
- **Mutants:** 24 it derived from the diff. All plan, directive and amendment mutants were killed, plus a UTF-8-check-off mutant, a silent schema failure, and an inverted `facts` helper. The survivors are N0 (null), P18, P19, and its own schema-first P18+P19 variant (M15b), all equivalent at S2a3.
- **Non-blocking (informational, no fix):** N0 the M15b/M15c interpretation note; N1 P18/P19 become killable at S2a4; N2 it checked the E9(c) sentinels with a standalone program rather than through the test.
- **Controller follow-up on N2:** `ctl-scratch/sentinel.sh` ran a vertical tab, an NBSP and an escaped quote plus space through the real `TestOnboardingDerivationLaws` in a copy of `b0f8a888`. Each fails with `literal-whitespace check failed` naming the right literal; the control is rc 0. Against the base test the first two give no such message and the third gives 30 on mis-paired fragments. Restored by `cmp`.
- **E10 (S2 plan):** P18 becomes killable at S2a4a and must be killed there (a co-occurring binding/paths/artifact and intent row).

**Controller legs outside the sandbox** on `b0f8a888` (load 5.8–22.5), all rc 0:
- named-s2a3 + envelope family + `-laws`, v4-parity (20 + 34), lawratchet, semantic-share, verify_ail;
- pure-approval, no-mint-judge, no-exec-site, context-roots, broker-guard (41);
- fmt, vet, vet-linux, compile;
- the whole of `host/approval`, `host/store` and `host/verifygate` (445 s).

Base legs on `2ec7a69e` were all rc 0, `named-s2a3` included. That leg runs `TestOnboardingProof`, which already exists at base, so it does not discriminate at this checkpoint. The checkpoint's own witnesses are the rows and the mutants above.

**Gate 3b:**
- Keyword scan: 0 hits on the title, body and commit (positive control 1). Secret scan clean on the title, body, commit and diff (`verdict=clean hits=0 control=ok`).
- PR #999 CI run 49198977488 on head `b0f8a888`: attempt 1 was 3/4. The `go race gate` failed only on `cmd/ailang-worldd` `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision` (`episode_finish_surface_rig_test.go:410: 1 decisions …`). That is row 266's signature, **instance 22**, in a package this diff does not touch (0 `cmd/` files). Its two `DATA RACE` warnings are the gate's own known-positive control. Re-running only that job gave attempt 2: 4/4 green. `mergeable` MERGEABLE / CLEAN at the head.
- Merged with `--match-head-commit b0f8a888…` → merge `d0c251859ab77172f4eebe57c5d2415743283d12` (tree `21c6ca3e`, identical to the PR head's).

**Dev CI on the merge:** run 49202499382 (push, `d0c25185`). Attempt 1 was 3/4: the race job failed on `host/broker` `TestSeedRestartIgnoresASurvivingOldCopy/survivor`, `host/daemon` `TestServeStartsWhenTheProbeSpendsTheStartupClock` and `scripts/marketingcheck` `TestMarketingSupervisorFakeDaemonCleanup/shell-wait` (Friction 2). The merge tree `21c6ca3e` is byte-identical to the PR head's, which passed the same job at PR attempt 2. Re-running only that job gave attempt 2: 4/4 green → LANDED.

**Ruled out:**
- **A second judge round for N0–N2.** None is a defect. N2's gap (sentinels not run through the test) was closed by the controller's own run, recorded above.
- **Running `go test ./...` before push.** S2a3 is not the sprint's last checkpoint. The changed packages ran whole, every census leg ran, and PR CI runs the full suite.
- **Treating the race red as this diff's.** The diff is pure `host/approval` code and one `host/store` test; the red is row 266's exact signature in `cmd/ailang-worldd`.

**Frictions:**
1. **The judge verified E9(c) outside the test.** It reported the narrowing honestly, and the controller closed it in one script. One instance; no rule change. Future directives should say "inject the sentinel into a scratch copy of the sketch's contract window and run the test" (530's E7(b) wording did that, this one did not).
2. **The race job went red twice on one tree, with different tests each time.** PR attempt 1 failed on row 266 (instance 22). Dev attempt 1 on the merge, whose tree is byte-identical to the PR head that had just passed, failed on three other tests that also have prior records: `host/broker` `TestSeedRestartIgnoresASurvivingOldCopy/survivor` ("the old staging dir survived the restart"), `host/daemon` `TestServeStartsWhenTheProbeSpendsTheStartupClock` (`/usr/local/bin/node --version` … "timed out after 5s") and `scripts/marketingcheck` `TestMarketingSupervisorFakeDaemonCleanup/shell-wait`. All are timing-bound tests in packages this diff does not touch. Rows 266 and 297 own this class under rule (d). If the race job keeps needing a re-run on most landings, that is a reason to raise those rows' order, which is a ruling for Mark.

**Process fix:** none. E10 binds S2a4a.

**Bar-moving check (Gate 5 2c):** the last three landings (529 S2a1, 530 S2a2, 531 S2a3) moved no UNMET clause, because none is UNMET. That is not drift. **Harness share:** 0/20 (window 512–531; the attended-only rule holds).

**Next:** row 269 Phase 2a **S2a4a executor run**: binding, paths and artifact checks with their envelope rows (≈95 lines), plus the "destination `/` refuses `paths`" row (E2) and E10(a)'s P18 precedence row. Runner leg `named-s2a4a`.
- Then S2a4b (with E9(b)'s kind rows), S2a5–S2a8, then plan S2b.
- Row 273 S2h waits on **D-WORLD-148**. Row 151 waits on D-WORLD-146.
- Hygiene rows 307, 305, 304, 303, 265/266, 297–299, 301 and 302 run under rule (d). Row 300 needs a measurement first.

## 532 — 2026-12-14 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2a4a LANDED (PR #1001): binding, paths and artifact checks with their envelope rows, plus E2's destination-root row and E10(a)'s law-over-Go precedence rows that kill the early-return mutant; 111 lines; judge `pi:openrouter/minimax/minimax-m3` r1 PASS 97, 0 blocking; weekly issue sweep queued four orphan issues as row 308 [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a S2a now also refuses an onboarding action whose store, service identity, policy, checkout, chain, destination, target or artifact is malformed, each with the law's class. S2a is at 747 of its 1,500-line cap. S2a4b (intent rules, plus E9(b) and E11) is next.

**Pick:** row 269 Phase 2a S2a4a + E2's `/` row + E10(a), which was 531's **Next**. Row 273 S2h still waits on D-WORLD-148.
- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 2 OPEN (D-WORLD-146, D-WORLD-148), unchanged; `mission_decisions.sh --check` valid (134 rows).
- **Gate 0:** stamped first.
  - `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #845 had 0 allowlisted comments of 58, #752 0 of 46. Both watermarks are absent, so the step-6a read covered #845 and #752 whole.
  - Step 6a: rc 0, 0 crash notices; 1 transcript-scan notice on #845 (fire `world-1797098934-59409`, iteration 523; already reported at 524–531).
  - `mission-world` inbox: 0 unread. One controlplane notice on the shared list: the mission Go cache is now 49 GB (48 GB at 531). Informational.
  - **Rotation due:** Monday 07:10 local, after the 07:00 boundary, and #845 was created 2026-12-07. Rotated at Gate 5: #845 closed with a pointer, new thread **#1002**, weekly report posted as its first comment; `mission-world-gh-issue` = 1002, `-prev` = 845.
  - **Weekly external-issue sweep (step 5): 4 orphans of 6 enumerated** (`gh issue list --state open` = 6, and the list length matched). Counts per issue across the charter, log, status archive, dashboard and log archive: `#996` 0/0/0/0/0, `#926` 0/0/0/0/0, `#906` 0/0/0/0/0, `#905` 0/0/0/0/0, `#845` 0/52/14/1/31 (the bookkeeping thread), `#792` 1/0/1/0/2. Known-tracked control `#999` = 2 in the charter; the negative control fired at 0. Triage-lite verdicts went into one queue row, **308**, and a verdict comment on each issue: #996 REAL by code read (a profile left out at load is never retried; only out-of-time probes re-probe, `host/daemon/workspace.go`); #926, #906 and #905 are feature proposals that need a design.
- **Gate 1:** local dev = origin/dev = `a462d3cc` (531's record merge; untracked files only in the main checkout). No open PRs.
  - **Dev CI on `a462d3cc` was RED** (run 49208762608, `go host build + test gate`), so it outranked the queue. Attempt 1 failed before any Go step: the runner's `apt-get update` got `403 Forbidden` from `packages.microsoft.com` (the same signature as 530's merge). Attempt 2 failed on `scripts/marketingcheck` `TestMarketingSupervisorFakeDaemonCleanup/shell-wait` (`shell trap cleanup exceeded bound: 29.917519231s`), row 254's load flake, folded into hygiene row 258. The commit is docs-only (7 `design_docs/` files). Attempt 3 was 4/4 green. Neither red is this repo's code; both reruns were the whole disposition.
  - **Skill drift:** the resolved symlink target (the ailang main checkout, 94 behind its origin) differs from origin on `SKILL.md`, `gate-2-pick.md`, `gate-3-route.md`, `gate-4-record.md` and `gate-5-retro.md`, the same five files as at 530 and 531. The pin worktree matches origin, so every gate was read from the pin.
- **Already-landed check:** `cleanAbs`, `launchdDomain` and `loopback` absent from `host/approval/onboarding_action.go` at base; `git log origin/dev -i --grep S2a4` returned only the plan commit `99b05c65`.
- **Orphan traces:** none. All slots held landed work.

**Routing evidence:** base=`6fc6fd134da52cdf353f9c358c22f09da4dcb6bc`@2026-12-14T06:51:23Z (Gate 4). Gate 1 base `a462d3ccb472368697b20e97929f017b0f55b197`@2026-12-14T06:10:35Z; the Gate 3 snap was identical (no drift). Gate 3b targets: PR head `d09908e0`, then this iteration's own merge (below).
- **Resolver (driver env):** executor `recipe claude:claude-sonnet-5-5 declared:provider-pin` (codex over ration, per `MISSION_ROUTING_NOTE`). Evaluator `reroute pi:openrouter/minimax/minimax-m3 generator-equals-judge`. `MISSION_OVER_RATION` was `codex` only, so `openrouter` was in ration and the reroute target was used as printed. No designer or planner was due (design r2 quorum-reviewed at 521; plan landed at 528).
- **Executor:** `claude-sub -p --model claude-sonnet-5-5` through `mission_scoped_run.sh claude-role`. Probe rc 0 (`ok`). Slot `exec-1` on `sprint/world-iter532-row269-s2a4a` at `a462d3cc`, bounded at 1,800 s.
  - Run 1: rc 0, 141 s, 13 turns; 24 in + 49,833 cache-create + 586,508 cache-read + 12,532 out. `STATUS: DONE`, no git writes, `.snap/S2a4a/`.
  - Subscription, so $0 metered.
- **Evaluator:** `scripts/mission_pi_run.sh --model openrouter/minimax/minimax-m3`, slot `judge-1` at `d09908e0`, `--max-seconds 3600 --tool-stall-seconds 900`. Probe (bare `pi --no-tools --no-extensions`) rc 0, `stop`, `mc_pi_provider_errors` `final_error=false`.
  - The PI handshake preamble was delivered verbatim; the judge reports `session_protocol_ack` `acked=true`.
  - Verdict `ok`, fenced, 602 s, 154 tool executions, 155 turns. Tokens: 298,267 in + 11,652,480 cache-read + 58,328 out. **$0.86 metered** (NDJSON `usage.cost`).
  - Tree restored: `git status --porcelain` shows only `.judge/`.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `claude:claude-sonnet-5-5` 648,897 · evaluator `pi:openrouter/minimax/minimax-m3` 12,009,075.
- **Metered:** $0.86 of the $5 budget.
- **Operator's standing request met:** both spawned roles ran on the lanes the resolver named, each through its own lane's recipe. The resolver answered `recipe` for the executor and `reroute <provider:model>` for the evaluator, and the routing table says the Agent tool is not a valid path for a `provider:model` lane, so neither used the Agent tool. The independent evaluator ran: generator `claude-sonnet-5-5` (Anthropic), judge `minimax-m3` (MiniMax), a different model and vendor. No designer or planner was due, and no role failed to spawn.

**What landed (PR #1001; commit `d09908e0`, 110 added, 1 removed, 2 files):**
- **S2a4a (plan §S2a4, the half E2 cut):** `host/approval/onboarding_action.go` (+64/−1, pure; adds `path`, `regexp`, `strconv`, `strings`):
  - the regexes `sha256Tag`, `launchdDomain`, `launchdLabel`, `loopbackAddress` and `onboardingTarget`; `cleanAbs`; `loopback` (127.0.0.1 or `[::1]`, port 1–65535 via `strconv`);
  - binding: a clean absolute store; launchd domain and label; `sha256:` record, plist and build; a loopback address; a tagged policy;
  - paths: a clean absolute checkout and destination, neither `/`; a 1–64 identity chain, each with a nonzero inode; a nonzero destination inode; the target grammar with no `..`, `.proposed.json` for a proposal and a plain `.json` (never `.proposed.json`) for a preset;
  - artifact: tagged.
  - No new exported function, so `semantic-laws.json` is unchanged and the lawratchet stays green.
- **E10(a), a controller decision recorded in the directive:** the new checks run AFTER the intent check in `shape`, while the law puts binding, paths and artifact BEFORE intent. The Go order now differs from the law order on purpose, so the rows "precedence: binding / paths / artifact before intent" kill P18 (`if len(j) > 0 { return }` after each check): `profile-propose precedence: binding before intent: class "intent", want "binding"`.
- **E2:** the row "destination `/`" kills X1 (dropping `|| a.Destination == "/"`).
- `host/approval/onboarding_action_test.go` (+46): class-asserting rows for every binding, path and artifact check, five precedence rows (the three above, "binding before artifact", "intent before size"), and accepted controls (`[::1]`, port 65535, a 64-entry chain with distinct inodes, a `user/<uid>` domain). The executor added three rows beyond the list (doubled-separator store, relative destination, a preset target without `.json`).
- The controller checked `.snap/S2a4a/` against the tree with `cmp` (2 of 2) and committed from the tree.
- Runner re-pinned at `~/.ailang/state/world-iter532/run-scratch/outside-s2.sh` (sha256 `abe38623…`): only `BASE_SHA` (`a462d3cc`) and `S` changed from 531's `23d2628f…`.

**Executor mutants:** E10–E22, E37, plist/build/label unchecked, X1, the empty chain, the separator target, P18 and the two accepted-control breakers (`[::1]` dropped; port `< 65535`): all killed. N0 (`|| false` on the artifact check, and on the store case) survived, as the null control must. P19 (reverse the Go blocks) survives and is equivalent: every check records into its own class and the law picks.

**Judge r1 (`pi:openrouter/minimax/minimax-m3`, `d09908e0`): PASS 97, 0 blocking.** Fidelity 25, gates 15, mutation 27, size/census 15, honesty 15.
- **What it re-ran:** every directive gate, including the whole of `host/approval` and `verify_ail.sh` (`all 66 onboarding sketch named tests pass`). It reported `verify_ail.sh` rc 1 from the contract-quality parser (`Extra data: line 1 column 5`) and the same at base. The controller's `verify_ail` leg was rc 0 at both the head and the base with an isolated `AILANG_STATE_DIR`, so that reading is the judge sandbox's environment, not the tree.
- **Mutants:** its own walk of every changed line plus the plan's set. It re-derived every executor verdict, including P18 killed and P19 equivalent.
- **Non-blocking survivors (4), reproduced by the controller** (`ctl-scratch/repro.sh`, control rc 0, each mutant rc 0, restored by `cmp`): an upper-case label, a `system/<uid>` domain, a target over 255 bytes, and a one-entry chain are each unwitnessed. The shipped code refuses or accepts each correctly; no row pins it.
  - The judge called the target bound "equivalent because the 128 KiB cap dominates". That is wrong: a 300-byte target is far under the cap. Its proposed label row ("upper-case label is accepted") would have pinned the mutant. **Amendment E11** binds four rows with the shipped behaviour to S2a4b.

**Controller legs outside the sandbox** on `d09908e0` (load 2.7–6.6), all rc 0:
- named-s2a4a + envelope family + `-laws`, v4-parity (20 + 34), lawratchet, semantic-share, verify_ail;
- pure-approval, no-mint-judge, no-exec-site, context-roots, broker-guard (41);
- fmt, vet, vet-linux, compile;
- the whole of `host/approval`, `host/store` and `host/verifygate` (186 s).

Base legs on `a462d3cc` were all rc 0, `named-s2a4a` included (that leg runs `TestOnboardingProof`, which exists at base, so it does not discriminate; the rows and mutants above do).

**Gate 3b:**
- Keyword scan: 0 hits on the title, body and commit (positive control 1). Secret scan clean on the title, body, commit and diff (`verdict=clean hits=0 control=ok`).
- PR #1001 CI run 49227493801 on head `d09908e0`: **4/4 green at attempt 1**. `mergeable` MERGEABLE / CLEAN.
- Merged with `--match-head-commit d09908e0…` → merge `6fc6fd134da52cdf353f9c358c22f09da4dcb6bc` (tree `4c1942fb`, identical to the PR head's).

**Dev CI on the merge:** run 49230341868 (push, `6fc6fd13`): **4/4 green at attempt 1** → LANDED.

**Ruled out:**
- **A second judge round for the four survivors.** None is a wrong refusal or acceptance, and the rows that pin them are small and named (E11 at S2a4b).
- **Treating the judge's `verify_ail` rc 1 as a red.** The controller's isolated-state leg was rc 0 at head and base.
- **Treating `a462d3cc`'s dev reds as this mission's code.** A runner `apt` 403 and row 254's known load flake on a docs-only commit; attempt 3 was green.

**Frictions:**
1. **The judge proposed a fix that pinned its own mutant** ("upper-case label is accepted", class `""`), and called a reachable bound equivalent. Reproducing before acting caught both. One instance; no rule change: the existing "reproduce a judge's finding before acting on it" rule did its job.
2. **Dev CI needed three attempts on a docs-only record merge**, for two different infrastructure/load reasons. With 531 (race job twice) that is the third consecutive landing whose dev CI needed a rerun. Rows 258/266/297 own the class under rule (d); raising their order is a ruling for Mark, reported in the digest's Key find rather than filed as a new decision.

**Process fix:** none. E11 binds S2a4b.

**Bar-moving check (Gate 5 2c):** the last three landings (530 S2a2, 531 S2a3, 532 S2a4a) moved no UNMET clause, because none is UNMET. That is not drift. **Harness share:** 0/20 (window 513–532; the attended-only rule holds).

**Next:** row 269 Phase 2a **S2a4b executor run**: the intent rules (`gitRef`, `gitOID`, `gitRemote`, `agentModel`, the per-kind `check` methods) with the intent family and survivor rows (≈123 lines), plus E2's two rows, E9(b)'s four kind rows and E11's four rows. Runner leg `named-s2a4b` (adds the `intent` family).
- Then S2a5–S2a8, then plan S2b.
- Row 273 S2h waits on **D-WORLD-148**. Row 151 waits on D-WORLD-146.
- Row 308 (the sweep batch) and the hygiene rows 307, 305, 304, 303, 265/266, 297–299, 301 and 302 run under rule (d). Row 300 needs a measurement first.

## 533 — 2026-12-14 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2a4b LANDED (PR #1004): the intent rules and the `TestOnboardingProof/intent` family, plus E2's untagged-toolchain row, E9(b)'s four kind rows, E11's witness rows and the controller's E12 correction of E11(c); 137 lines; judge `pi:openrouter/minimax/minimax-m3` r1 PASS 96, 0 blocking [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a S2a now refuses an onboarding action whose profile or preset intent is malformed: a project or preset name that does not name its target, a root that climbs out of the checkout, unordered or untagged toolchains, malformed Git facts, an unknown agent or mode, or a profile pin without its health facts. S2a is at 884 of its 1,500-line cap. S2a5 (strict decode, digest and message) is next.

**Pick:** row 269 Phase 2a S2a4b + E2's X13 row + E9(b) + E11, which was 532's **Next**. Row 273 S2h still waits on D-WORLD-148.
- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 2 OPEN (D-WORLD-146, D-WORLD-148), unchanged; `mission_decisions.sh --check` valid (134 rows).
- **Gate 0:** stamped first.
  - `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 had 0 allowlisted comments of 3 (its watermark file is absent, so the read covered the whole issue).
  - Step 6a: rc 0, 0 crash notices on #1002 and #845. The same single transcript-scan notice on #845 (fire `world-1797098934-59409`, iteration 523; already reported at 524–532).
  - `mission-world` inbox: 0 unread. Two controlplane notices on the shared list: the mission Go cache is now 50 GB (49 GB at 532), and this fire's planner/executor codex lanes are degraded (probe rc 75; executor handed to `claude:claude-sonnet-5-5`, the same lane as 529–532). Both informational.
  - Not a rotation week (rotated at 532); no sweep due.
- **Gate 1:** local dev fast-forwarded to origin/dev = `0b67ac02` (532's record merge; untracked files only in the main checkout). No open PRs from this account.
  - Dev CI on `0b67ac02`: 4/4 green at attempt 1 (run 49238460567; check-runs total 4, all success).
  - **Skill drift:** the resolved symlink target (the ailang main checkout, 94 behind its origin) differs from the pin on `SKILL.md`, `gate-2-pick.md`, `gate-3-route.md`, `gate-4-record.md` and `gate-5-retro.md`, the same five files as at 530–532. The pin copy's own rule (c) says the copy equal to `origin/dev` wins, so every gate was read from the pin.
  - **The rig rebooted between 532 and 533**: `uptime` read 1 h 06 at Gate 3 (10 days at 532). Load was 16–30 during the base legs. Nothing was lost: all mission slots were clean and every 532 branch had landed.
- **Already-landed check:** `gitRef`, `gitOID`, `gitRemote` and `agentModel` absent from `host/approval/onboarding_action.go` at base; `git log origin/dev -i --grep S2a4b` returned only 532's record commit (which names S2a4b as next).
- **Orphan traces:** none. Every mission slot was clean and held landed work.

**Routing evidence:** base=`0b67ac02c65606a2eeb7d9745412b0ffb20acd30`@2026-12-14T10:57:56Z (Gate 1). The Gate 3 snap was identical (no drift). Gate 3b targets: PR head `460ae25d`, then this iteration's own merge `9dd6c55d`.
- **Resolver (driver env):** executor `recipe claude:claude-sonnet-5-5 declared:provider-pin` (codex over ration, per `MISSION_ROUTING_NOTE`). Evaluator `reroute pi:openrouter/minimax/minimax-m3 generator-equals-judge`. `MISSION_OVER_RATION` was `codex` only, so the reroute target was in ration and used as printed. No designer or planner was due (design r2 quorum-reviewed at 521; plan landed at 528).
- **Executor:** `claude-sub -p --model claude-sonnet-5-5` through `mission_scoped_run.sh claude-role`. Probe rc 0 (`ok`). Slot `exec-1` on `sprint/world-iter533-row269-s2a4b` at `0b67ac02`, bounded at 1,800 s.
  - Run 1: rc 0, 253 s, 21 turns; 32 in + 71,095 cache-create + 1,008,512 cache-read + 19,059 out. `STATUS: DONE`, no git writes, `.snap/S2a4b/`.
  - Subscription, so $0 metered.
- **Evaluator:** `scripts/mission_pi_run.sh --model openrouter/minimax/minimax-m3`, slot `judge-1` at `460ae25d`, `--max-seconds 3600 --tool-stall-seconds 900`. Probe (bare `pi --no-tools --no-extensions`) rc 0, `stop`.
  - The PI handshake preamble was delivered verbatim (diffed against the skill text); the judge reports `session_protocol_ack` `acked=true`.
  - Verdict `ok`, fenced, 611 s, 143 tool executions, 0 provider errors. Tokens: 533,901 in + 9,177,216 cache-read + 66,612 out. **$0.79 metered** (NDJSON `usage.cost`).
  - Tree restored: `git status --porcelain` shows only `.judge/`.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `claude:claude-sonnet-5-5` 1,098,698 · evaluator `pi:openrouter/minimax/minimax-m3` 9,777,729.
- **Metered:** $0.79 of the $5 budget.
- **Operator's standing request met:** the request asked for the roles to be spawned exactly as the skill's routing table specifies. The resolver answered `recipe <provider:model>` for the executor and `reroute <provider:model>` for the evaluator, and the routing table says the Agent tool is not a valid path for a `provider:model` lane. So each role ran through its own lane's recipe, not the Agent tool. The independent evaluator ran: generator `claude-sonnet-5-5` (Anthropic), judge `minimax-m3` (MiniMax), a different model and vendor. No designer or planner was due, and no role failed to spawn.

**What landed (PR #1004; commit `460ae25d`, 136 added, 1 removed, 2 files):**
- **S2a4b (plan §S2a4, the half E2 cut):** `host/approval/onboarding_action.go` (+51/−1, pure):
  - the regexes `gitRef`, `gitOID` (40 or 64 hex), `gitRemote` and `agentModel`;
  - `OnboardingProfileIntent.check`: the project matches the exec grammar and names the `.proposed.json` target; the root is relative, clean, and neither `..` nor `../…`; 1–8 toolchains, each `sha256:`-tagged and strictly above its predecessor;
  - `OnboardingPresetIntent.check`: the checkout equals the action's; the name is not `se-tools`, is at most 51 bytes, matches the grammar and names the `.json` target; base, base OID, remote and remote URL; agent in {codex, agy, claude}, a model, mode in {headless, interactive}; a profile pin needs se-tools, its sha, `health_started_at` and `health_build`, and with no profile no pin field may be set;
  - `shape` calls the check of the intent the action carries through a `switch` (profile first), recording into `intent`; the law still picks the class.
  - No new exported function, so `semantic-laws.json` is unchanged and the lawratchet stays green.
- `host/approval/onboarding_action_test.go` (+85): `t.Run("intent", obIntent)` with the plan's 11 profile and 20 preset rows and its three accepted controls (8 toolchains under a sub-directory root; claude interactive with a 64-hex base OID and no profile; a 51-byte name); the amendment rows in `obEnvelope`.
- **Executor decision, judge-confirmed:** the dispatch is a `switch`, not two `if`s. With two `if`s, "both intents" alone no longer kills E23 (the preset check also fails on the profile target and masks the dropped exclusivity rule). The judge reproduced this (its F4); E23 is still killed by "no intent" in either form.
- **E12, a controller decision recorded in the directive:** E11(c) asked for a 255-byte target to be accepted. That is impossible once the intent rules land: `episodePattern` caps a project at 64 bytes (`host/approval/request.go:93`). The rows are "a 256-byte target" → `paths` and "a 255-byte target passes paths" → `intent`. The plan's own earlier lesson (iteration 527: read amendment rows against the code before handing them on) caught it before the run.
- **E9(b), a controller decision:** the four kind rows are `Validate` rows, not sketch rows, so `minRows` and Leg 2j stay at 66 names.
- E2's decode-boundary row (X17) moves to S2a5, as E2 provides.
- The controller checked `.snap/S2a4b/` against the tree with `cmp` (2 of 2) and committed from the tree.
- Runner re-pinned at `~/.ailang/state/world-iter533/run-scratch/outside-s2.sh` (sha256 `722cd424…`): only `BASE_SHA` (`0b67ac02`) and `S` changed from 532's `abe38623…`.

**Executor mutants:** the plan's E23–E36 (E27a and E35 included), the toolchain lower bound, descending order, mode, the remote-URL tag, the dispatch removed, X13, the four E9(b) `kindOK` variants, E11(a)(b)(d), the three E12 bound mutants, the four accepted-control breakers and P18: all killed. N0 (`|| false` on the toolchain-count clause) survived, as the null control must.

**Controller reproduction** (`ctl-scratch/repro.sh` on a copy of `460ae25d`; control rc 0, every file restored by `cmp`): `{0,254}` → `*` / `{0,255}` killed by "a 256-byte target" (`class "intent", want "paths"`); → `{0,253}` killed by "a 255-byte target passes paths"; X13 killed by its row (`class "", want "intent"`); E36 killed by "short base OID"; the four E9(b) variants each killed by their named row; N0 rc 0.

**Judge r1 (`pi:openrouter/minimax/minimax-m3`, `460ae25d`): PASS 96, 0 blocking.** Fidelity 25, gates 14, mutation 28, size/census 15, honesty 14.
- **What it re-ran:** every directive gate, including `TestOnboardingProof` with both families and the whole of `host/approval`. It reported `verify_ail.sh` rc 1 in its sandbox, and rc 1 at base too (`Observatory:` lines before the JSON). The controller's `verify_ail` leg was rc 0 at both the head and the base with an isolated `AILANG_STATE_DIR`, so that reading is the sandbox's environment (the same as at 531 and 532).
- **Mutants:** its own walk of every changed production line plus the plan's set. It re-derived every executor verdict and confirmed the E12 correction and the E9(b) placement.
- **Non-blocking survivors, checked by the controller** (same harness):
  - F1: `gitRef` without `-` in its class survives. No row uses a dashed base, and the shipped code ACCEPTS `feature/x-y`.
  - F2: `gitRemote` `{1,64}` → `+` survives. No row sets a remote over 64 bytes.
  - F5 is **refuted**: `agentModel` without `-` is killed by the accepted control's `claude-opus-5-5` model (`:284`). The judge named "model with a space" as the killing row; it is not.
  - The judge's proposed rows "base with a dash" → `intent` and "model with a dash" → `intent` would each assert the mutant's behaviour. **Amendment E13** binds the shipped behaviour to S2a5: an accepted dashed base, and a 65-byte remote → `intent` with an accepted 64-byte control.

**Controller legs outside the sandbox** on `460ae25d` (load 10–18), all rc 0:
- named-s2a4b with families `[envelope intent]` (rc 3 at base, where the intent family is absent: the leg discriminates), `-laws`, v4-parity (20 + 34), lawratchet, semantic-share, verify_ail;
- pure-approval, no-mint-judge, no-exec-site, context-roots, broker-guard (41);
- fmt, vet, vet-linux, compile;
- the whole of `host/approval`, `host/store` and `host/verifygate` (196 s).

Base legs on `0b67ac02` were all rc 0 except the expected `FAMILIES named-s2a4b` rc 3.

**Gate 3b:**
- Keyword scan: 0 hits on the title, body and commit (positive control 1). Secret scan clean on the title, body, commit and diff (`verdict=clean hits=0 control=ok`).
- PR #1004 CI run 49274676501 on head `460ae25d`: **4/4 green at attempt 1**. `mergeable` MERGEABLE / CLEAN.
- Merged with `--match-head-commit 460ae25d…` → merge `9dd6c55d9476fa01881a79166e53da45c635e06f`.

**Dev CI on the merge:** run 49277244912 (push, `9dd6c55d`): **4/4 green at attempt 1** → LANDED.

**Ruled out:**
- **A second judge round for F1 and F2.** Neither is a wrong refusal or acceptance, and the rows that pin them are small and named (E13 at S2a5).
- **Treating the judge's `verify_ail` rc 1 as a red.** The controller's isolated-state leg was rc 0 at head and base.
- **E11(c) as written** ("a 255-byte target → `""`"). It is unsatisfiable once the intent rules land; E12 replaces it.

**Frictions:**
1. **The controller's own mutant harness produced four vacuous kills.** The scratch E9(b) mutants need `import "strings"` in `onboarding_law.go`, and the guard `'"strings"' not in s` skipped the import, because the file already contains `"strings"` as a class name. All four "killed" with rc 1 from `undefined: strings`. Caught because no failing row printed (rule (e): a paired reading that disagrees with a single reading means suspect the instrument). Re-run with the import: four genuine kills. One instance; no rule change, since the existing read-the-failing-line discipline caught it.
2. **The judge again proposed rows that would pin their own mutant** (2 of 3 here; 1 at 532), and it named a wrong killing row for F5. Reproducing before acting caught both. This is the second instance in two iterations. The existing "reproduce a judge's finding before acting on it" rule covers it, and the directive already carried the "state the class under the SHIPPED code" sentence that 532's friction prompted. The judge did not follow it; note it for a third instance.

**Process fix:** none. E13 binds S2a5.

**Bar-moving check (Gate 5 2c):** the last three landings (531 S2a3, 532 S2a4a, 533 S2a4b) moved no UNMET clause, because none is UNMET. That is not drift. **Harness share:** 0/20 (window 514–533; the attended-only rule holds).

**Next:** row 269 Phase 2a **S2a5 executor run**: strict decode, digest and message (≈162 lines), plus E2's X17 row ("decode at exactly 131,072 canonical bytes is accepted") and E13's three rows. Runner leg `named-s2a5` (adds the `decode` family).
- Then S2a6–S2a8, then plan S2b.
- Row 273 S2h waits on **D-WORLD-148**. Row 151 waits on D-WORLD-146.
- Row 308 (the sweep batch) and the hygiene rows 307, 305, 304, 303, 265/266, 297–299, 301 and 302 run under rule (d). Row 300 needs a measurement first.

## 534 — 2026-12-14 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2a5 LANDED (PR #1006): strict onboarding decode, the signature digest and the 99-byte proof message with the `TestOnboardingProof/decode` family, a controller-added literal hex golden, E2's X17 decode-boundary row and E13's three intent rows; 175 lines; judge Agent `opus` r1 PASS 92, 0 blocking [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a S2a can now decode an onboarding action strictly from its canonical bytes and compute the exact message a passkey will sign. Non-canonical, oversized, non-UTF-8, NUL-bearing, duplicate-key, trailing, unknown-key and mistyped inputs are all refused before validation. S2a is at 1,059 of its 1,500-line cap. S2a6 (the confirmation law without the counter) is next.

**Pick:** row 269 Phase 2a S2a5 + E2's X17 row + E13, which was 533's **Next**. Row 273 S2h still waits on D-WORLD-148.
- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 2 OPEN (D-WORLD-146, D-WORLD-148), unchanged; `mission_decisions.sh --check` valid (134 rows).
- **Gate 0:** stamped first.
  - `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 had 0 allowlisted comments of 6, and #845 had 0 of 59 (no watermark file for either, so both were read whole).
  - Step 6a: rc 0, 0 crash notices on #1002 and #845. The same single transcript-scan notice on #845 (fire `world-1797098934-59409`, iteration 523; already reported at 524–533).
  - Shared controlplane list: the mission Go cache notice (52 GB at the notice, 54 GB measured at Gate 5; 50 GB at 533), informational. No `mission-world` directive or cross-mission request.
  - Not a rotation week (rotated at 532); no sweep due.
- **Gate 1:** local dev = origin/dev = `c1db1fa3` (533's record merge; untracked files only in the main checkout). No open PRs from this account.
  - Dev CI on `c1db1fa3`: check-runs total 4, all success.
  - **Skill drift:** the resolved symlink target (the ailang main checkout, 94 behind its origin) differs from the pin on `SKILL.md`, `gate-2-pick.md`, `gate-3-route.md`, `gate-4-record.md` and `gate-5-retro.md`; the other 8 resource files match. Same five as at 530–533. The pin's rule (c) says the copy equal to `origin/dev` wins, so every gate was read from the pin.
- **Already-landed check:** `DecodeOnboardingAction` and `OnboardingActionMessage` absent from `host/approval/onboarding_action.go` at base (0 matches); `git log origin/dev -i --grep S2a5` returned only 533's record commit.
- **Orphan traces:** none. Every mission slot was clean except `judge-1`'s `.judge/` directory from 533 (reset when this fire acquired it).

**Routing evidence:** base=`c1db1fa3f81afef931b74a99506dfb8b0dfabede`@2026-12-14T14:57:45Z (Gate 1). Gate 3b targets: PR head `b39bada7`, then this iteration's own merge ``c824de56bc09ea7c52dc03cbb05eac35bdcae119``.
- **Resolver (driver env):** executor `recipe claude:claude-sonnet-5-5 declared:provider-pin` (codex over ration, per `MISSION_ROUTING_NOTE`). Evaluator `reroute opus generator-equals-judge`: `MISSION_OVER_RATION` was `codex openrouter`, so the first fallback (`pi:openrouter/minimax/minimax-m3`) was skipped, `claude:claude-sonnet-5-5` is the executor's own model, and `opus` was the target. No designer or planner was due (design r2 quorum-reviewed at 521; plan landed at 528).
- **Executor:** `claude-sub -p --model claude-sonnet-5-5` through `mission_scoped_run.sh claude-role`. Probe rc 0 (`ok`). Slot `exec-1` on `sprint/world-iter534-row269-s2a5` at `c1db1fa3`, bounded at 1,800 s.
  - Run 1: rc 0, 267 s, 20 turns; 38 in + 67,673 cache-create + 1,157,037 cache-read + 16,333 out. `STATUS: DONE`, no git writes, `.snap/S2a5/`.
  - Subscription, so $0 metered.
- **Evaluator:** Agent tool, `subagent_type general-purpose`, `model opus`, foreground (`run_in_background: false`), prompt starting `MISSION-ROLE: evaluator`, directive file `judge-scratch/directive-r1.md` (8,264 B). Slot `judge-1` detached at `b39bada7`. 448 s, 23 tool uses, 124,687 subagent tokens. It could not write its report file (the harness blocks sub-agent report writes, as at 524–529); the controller saved the report to `judge-scratch/REPORT-r1.md`. Tree restored: `git status --porcelain` empty.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `claude:claude-sonnet-5-5` 1,241,081 · evaluator Agent `opus` (`claude-opus-5-5`) 124,687.
- **Metered:** $0 of the $5 budget.
- **Operator's standing request met:** the request asked for the roles to be spawned exactly as the skill's routing table specifies. The resolver answered `recipe <provider:model>` for the executor, and the routing table says the Agent tool is not a valid path for that answer, so the executor ran through the claude lane recipe. The evaluator answer was `reroute opus`, an alias, so the judge was spawned with the Agent tool (`model: opus`). The independent evaluator ran: generator `claude-sonnet-5-5`, judge `claude-opus-5-5`, a different model in a fresh context (same vendor; the cross-vendor lane, openrouter, was over ration — `judge-independence: same-vendor-different-model-fresh-context`). No designer or planner was due, and no role failed to spawn.

**What landed (PR #1006; commit `b39bada7`, 172 added, 3 removed, 3 files):**
- **S2a5 (plan §S2a5):** `host/approval/onboarding_action.go` (+74/−3, pure; new imports `crypto/sha256`, `encoding/binary`, `errors`):
  - `ErrOnboardingDecode`, `OnboardingActionPrefix`, `OnboardingActionMessageLen` (99);
  - `DecodeOnboardingAction`: cap, UTF-8, NUL, `strictObject`, `DisallowUnknownFields`, canonical equality, then `Validate`; every refusal before `Validate` wraps `ErrOnboardingDecode` (`%w: %w`);
  - `OnboardingSignatureDigest`, `OnboardingActionMessage`, `OnboardingActionMessageHash`.
  - Byte-identical to the trial's `db022f5` except that `OnboardingActionLifetime` and the `time` import are left to S2a6, which uses them.
- `design_docs/semantic-laws.json` (+4): codec class A for `DecodeOnboardingAction`; crypto class A for the message, hash and digest. Removing any one reds the lawratchet (executor and judge).
- `host/approval/onboarding_action_test.go` (+94): `t.Run("decode", obDecode)`; E13's three rows in `obIntent`.
- **Controller addition, judge-confirmed:** a literal hex golden for the message (digest `0x11`×32, challenge `0x22`×32, expiry 1600). The trial's check rebuilt its expected bytes with the same `append`s as production. With the rebuild and distinctness checks disabled, the golden alone kills D8, D9, a dropped NUL and a little-endian expiry (judge).
- Runner re-pinned at `~/.ailang/state/world-iter534/run-scratch/outside-s2.sh` (sha256 `5c3ede06…`): only `BASE_SHA` (`c1db1fa3`) and `S` changed from 533's.

**Executor mutants:** D1–D4, D6, D7, D8 (golden + distinctness), D9 (golden), D10, D11, the unwrapped refusal, little-endian expiry, the length constant, X17, E13(a), E13(b) ×3, and D5+D6: all killed. D5 alone survived (equivalent, as the plan says). N0 and N0b survived, as null controls must.

**Judge r1 (Agent `opus`, `b39bada7`): PASS 92, 0 blocking.** Fidelity 23, gates 15, mutation 25, size/census 15, honesty 14.
- **What it re-ran:** every directive gate, including `verify_ail.sh` (rc 0, Leg 2j all 66) and `TestOnboardingProof` with all three families. 78 mutant runs, every one compiled.
- **Equivalent, with reasons:** D5, D6b (canonicalisation error ignored), `Decode`'s error ignored, `Validate` refusal returning a zero action.
- **Non-blocking survivors, reproduced by the controller** (`ctl-scratch/repro.sh` on a copy of `b39bada7`; control rc 0; X17 killed at `:382` as the positive control; N0 rc 0; file restored by `cmp`): X17b (`> Max+1`), D7b (a `Validate` refusal wrapped in `ErrOnboardingDecode`), D10b (`expiry <= 0`), M9 (`uint64(uint32(expiry))`).
- **The judge's proposed rows, checked both ways** (`ctl-scratch/rows.py` + `repro2.sh`): with all four added the control stays rc 0, and each mutant fails on its own row (`:391`, `:341`, `:372`, `:354`). **Amendment E14** binds them to S2a6. Unlike 532 and 533, no proposed row pinned its mutant: this directive asked the judge to confirm each row PASSES at the shipped code and FAILS under the mutant, and it did.
- **To row 307:** the byte-guard order (R1 NUL before UTF-8, R2 cap after NUL) is unwitnessed; only the reported cause changes. W4 and D3b change only a cause or message.

**Controller legs outside the sandbox** on `b39bada7` (load 7–9), all rc 0:
- named-s2a5 with families `[envelope intent decode]` (rc 3 at base, where the decode family is absent: the leg discriminates), `-laws`, v4-parity (20 + 34), lawratchet, semantic-share, verify_ail;
- pure-approval, no-mint-judge, no-exec-site, context-roots, broker-guard (41);
- fmt, vet, vet-linux, compile;
- the whole of `host/approval`, `host/store` and `host/verifygate` (202 s).

Base legs on `c1db1fa3` were all rc 0 except the expected `FAMILIES named-s2a5` rc 3.

**Gate 3b:**
- Keyword scan: 0 hits on the title, body and commit (positive control 1). Secret scan clean on the title, body, commit and diff (`verdict=clean hits=0 control=ok`).
- PR #1006 CI run 49319000482 on head `b39bada7`: **4/4 green at attempt 1**. `mergeable` MERGEABLE / CLEAN.
- Merged with `--match-head-commit b39bada7…` → merge `c824de56bc09ea7c52dc03cbb05eac35bdcae119`.

**Dev CI on the merge:** run 49322572678 (push, `c824de56`): **4/4 green at attempt 1** → LANDED.

**Ruled out:**
- **A second judge round for N1–N4.** None is a wrong refusal or acceptance, and each fix is a small named row already checked both ways (E14 at S2a6).
- **Folding E14 into this PR.** S2a5 is green and judged as built; the rows land with the next checkpoint, as E11 and E13 did.

**Frictions:**
1. **No new friction.** The two process lessons from 532–533 held: the directive told the judge to confirm a proposed row passes at the shipped code and fails under the mutant (it did, 4 of 4), and it told the executor that a compile error is not a kill (it reported "non-compiling runs excluded").
2. The Agent-tool judge again could not write its report file; the controller saved it. This is known (524–529) and the directive already asks for the report in the final message.

**Process fix:** none. E14 binds S2a6.

**Bar-moving check (Gate 5 2c):** the last three landings (532 S2a4a, 533 S2a4b, 534 S2a5) moved no UNMET clause, because none is UNMET. That is not drift. **Harness share:** 0/20 (window 515–534; the attended-only rule holds).

**Next:** row 269 Phase 2a **S2a6 executor run**: the confirmation law without the counter (≈206 lines; `onboarding_signed.go`, `ConfirmOnboardingAction`, W1–W14, the 600 s lifetime boundary, one exemption), plus E14's four decode-family rows. Runner leg `named-s2a6` (adds the `confirm` family). E8 N3 applies: Confirm sets facts and lets `OnboardingActionRefusal` pick the class.
- Then S2a7–S2a8, then plan S2b.
- Row 273 S2h waits on **D-WORLD-148**. Row 151 waits on D-WORLD-146.
- Row 308 (the sweep batch) and the hygiene rows 307, 305, 304, 303, 265/266, 297–299, 301 and 302 run under rule (d). Row 300 needs a measurement first.

## 535 — 2026-12-14 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2a6 LANDED (PR #1010): the onboarding confirmation law without the counter (`onboarding_signed.go`, `ConfirmOnboardingAction`, the `TestOnboardingProof/confirm` family, the 600 s boundary) plus E14's four decode rows; 236 lines; built without the pruned trial; judge Agent `opus` r1 PASS 93, 0 blocking [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a S2a can now judge a passkey confirmation of an onboarding action: format, admission, the row's digest, a lifetime of at most 600 s, the approver at now, and the WebAuthn assertion over the 99-byte onboarding message. Every check records a fact and the bound law picks the class. S2a is at 1,295 of its 1,500-line cap. S2a7 (counter, accessors, cross-kind and binding) is next.

**Pick:** row 269 Phase 2a S2a6 + E14's four decode rows, which was 534's **Next**. Row 273 S2h still waits on D-WORLD-148.
- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 2 OPEN (D-WORLD-146, D-WORLD-148), unchanged; `mission_decisions.sh --check` valid (134 rows).
- **Gate 0:** stamped first.
  - `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 had 0 allowlisted comments of 8; no watermark file, so it was read whole.
  - Step 6a: rc 0, 0 crash notices on #1002 and #845. The same single transcript-scan notice on #845 (fire `world-1797098934-59409`, iteration 523; already reported at 524–534).
  - Shared controlplane list: the mission Go cache notice (53 GB), informational. The `mission-world` inbox had no unread message.
  - Not a rotation week (rotated at 532); no sweep due.
- **Gate 1:** local dev was 6 behind origin/dev; fast-forwarded (clean tree, untracked files only) to `104720cf`, the merge of PR #1008 (an out-of-loop commit moving every AILANG role from v1.0.0-rc.5 to v1.0.0). No open PRs from this account.
  - **Dev CI on `104720cf`: RED.** The race job failed on `host/broker` `TestSeedRestartIgnoresASurvivingOldCopy/survivor` (`exec_seed_test.go:656` "the old staging dir survived the restart"); the job's two DATA RACE blocks are the gate's own known-positive control. This is row 259's flake (recorded at 2 earlier merges); #1008 touches no seed code. Re-ran the failed job: run 49365756463 attempt 2 **4/4 green**.
  - **Skill drift:** the resolved symlink target (the ailang main checkout, 94 behind its origin) differs from origin on `SKILL.md`, `gate-2-pick.md`, `gate-3-route.md`, `gate-4-record.md` and `gate-5-retro.md`; the pin copy equals origin on all of them. Gates 0–1 are identical in both; gates 2–5 were read from the pin.
- **Already-landed check:** `onboarding_signed.go` absent at base; `git log origin/dev -i --grep S2a6` returned only record commits.
- **Orphan traces:** none. Every mission slot was clean.

**Routing evidence:** base=`104720cff8105a6f38d3f407a260531f9eddc86f`@2026-12-14T18:58:36Z (Gate 1; re-measured identical before the slot acquire). Gate 3b targets: PR head `c400667b`, then this iteration's own merge `0d851781931f7ef0ef5158e06057bac1632c1c24`.
- **Resolver (driver env):** executor `recipe claude:claude-sonnet-5-5 declared:provider-pin` (codex over ration, per `MISSION_ROUTING_NOTE`). Evaluator `reroute opus generator-equals-judge` (`MISSION_OVER_RATION` = `codex openrouter`). No designer or planner was due (design r2 quorum-reviewed at 521; plan landed at 528).
- **Executor:** `claude-sub -p --model claude-sonnet-5-5` through `mission_scoped_run.sh claude-role`. Probe rc 0 (`ok`). Slot `exec-1` on `sprint/world-iter535-row269-s2a6` at `104720cf`, bounded at 1,800 s.
  - Run 1: rc 0, 297 s, 24 turns; 42 in + 103,459 cache-create + 1,689,461 cache-read + 27,105 out. `STATUS: DONE`, no git writes, `.snap/S2a6/` (all five files `cmp`-identical to the worktree).
  - Subscription, so $0 metered.
- **Evaluator:** Agent tool, `subagent_type general-purpose`, `model opus`, foreground (`run_in_background: false`), prompt starting `MISSION-ROLE: evaluator`, directive file `judge-scratch/directive-r1.md`. Slot `judge-1` detached at `c400667b`. 405 s, 30 tool uses, 132,034 subagent tokens. It wrote a short report file (907 B); the full report is its final message, saved by the controller to `judge-scratch/REPORT-r1-full.md`. Tree restored: `git status --porcelain` empty.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `claude:claude-sonnet-5-5` 1,820,067 · evaluator Agent `opus` (`claude-opus-5-5`) 132,034.
- **Metered:** $0 of the $5 budget.
- **Operator's standing request met:** the resolver answered `recipe <provider:model>` for the executor, and the routing table says the Agent tool is not a valid path for that answer, so the executor ran through the claude lane recipe. The evaluator answer was `reroute opus`, an alias, so the judge was spawned with the Agent tool (`model: opus`). The independent evaluator ran: generator `claude-sonnet-5-5`, judge `claude-opus-5-5`, a different model in a fresh context (same vendor; the cross-vendor lane, openrouter, was over ration — `judge-independence: same-vendor-different-model-fresh-context`). No designer or planner was due, and no role failed to spawn.

**Two inputs changed under the plan:**
- **Pin v1.0.0.** The plan's run contract names `v1.0.0-rc.5`; PR #1008 retired it. The executor, judge and runner used `~/.pinned-ailang/v1.0.0/ailang` (`AILANG v1.0.0`, commit `32083c8`). Base legs at `104720cf` on v1.0.0: all rc 0 except the expected `FAMILIES named-s2a6` rc 3.
- **The plan's scratch is gone.** `world-iter528/plan-scratch` (the trial tree, `trial-s2a.patch`, `tools/mutants.py`, `tools/attribute.py`) no longer exists; `world-iter529` is gone too, `530`–`535` remain. Cause: the driver's `_mc_prune_iter_state` (keep the newest 2 `world-iter*` dirs plus anything modified in 24 h). The plan calls the trial reference-only, so S2a6 was built from the plan spec and the shipped V4 operator law. The runner survives as each fire's re-pinned copy. This is a harness defect, so it was **escalated, not fixed**: `ailang mission ticket file --signature prune:iter-state-deletes-live-plan-scratch --blocking none` (id `inbox_1797274924661_f81f2b88`), queue row 309.

**What landed (PR #1010; commit `c400667b`, 234 added, 2 removed, 5 files):**
- **S2a6 (plan §S2a6):** `host/approval/onboarding_signed.go` (+87, new, pure): `SignedOnboardingAction` (without `confirmed`/`artifactHash`, plan P17), `OnboardingConfirmInput`, `ConfirmOnboardingAction`, `onboardingDigest`, `onboardingProof`.
  - `ConfirmOnboardingAction` records shape, admission (`Admit`, P1), digest (stored ≠ canonical), lifetime (`ExpiresAt − CreatedAt > 600`) and the proof, then calls `j.verdict(kind)`. The only early return is the nil-passkey branch, after P3w has recorded `approver`.
  - `onboardingProof` records format (≠ webauthn, wrapping `ErrVerbFormat`), `checkApprover` at now, and `assertionSteps` (W1–W14) over `OnboardingActionMessageHash(d, challenge, expiry)`. No W15.
- `host/approval/onboarding_action.go` (+4): `OnboardingActionLifetime = 10 * time.Minute` and the `time` import.
- `design_docs/semantic-laws.json` (+1): `ConfirmOnboardingAction` (verification pipeline, class A). Removing it reds the ratchet ("1 problems"; executor and judge).
- `host/approval/onboarding_signed_test.go` (+131, new): `obPasskey` (EdDSA seed 84), `obAssert`/`obIn`/`obRefused`, `obConfirm` — accepted controls for both kinds, 22 refusal rows per kind, the 600 s boundary.
- `host/approval/onboarding_action_test.go` (+11/−2): `t.Run("confirm", obConfirm)`; E14 (a)–(d).

**Executor deviations (judge: all accepted).** "Stored bytes differ" is refused as admission (P1 `RefuseDigestMismatch`, as in the V4 law and Plan decision 6), not digest as the plan's witness list said; "no enrolled passkey" as approver (P3w), as the plan's approver list says; `ErrOperatorLifetime` reused as the cause; `t.Errorf` in the accepted control.

**Executor mutants:** P1, P2, P3, P4, P5, P6, P9, P9b, P21, assertion steps skipped, challenge and expiry dropped from the hash, X17b, D7b, D10b, M9, little-endian: all killed. N1 survived, as a null control must.

**Judge r1 (Agent `opus`, `c400667b`): PASS 93, 0 blocking.** Fidelity 24, gates 15, mutation 25, size/census 15, honesty 14.
- **What it re-ran:** every directive gate, including `verify_ail.sh` (rc 0, Leg 2j all 66) and `TestOnboardingProof` with all four families; a `len(j) > 1` probe showing no confirm row breaks more than one fact; 40+ mutants of its own.
- **Equivalent, with reasons:** the digest compared to `BytesDigest`, `checkApprover` with `in.Format`, a fact set in the nil-passkey branch, the hash over `StoredDigest`, early returns after format/approver.
- **Non-equivalent survivors, reproduced by the controller** (`ctl-scratch/repro.sh` on `git archive c400667b`; control rc 0; each mutant rc 0 against the shipped rows; N1 rc 0): L-neq (`!=` 600), H-exp-created600 (the hash over `CreatedAt+600`), A-nowCreated (approver at creation), V-verdict-kind (`j.verdict(OnboardingProfilePropose)`, under which a `profile-activate` action is **accepted**).
- **The judge's proposed rows, checked both ways:** with them added, the control stays rc 0 and each mutant fails on its row (`:134` "a 300 s lifetime" ×2, `:139` "enrolled at now", `:149` "a profile-activate action"); N1 still survives; the test file restored by `cmp`. **Amendment E15** binds them, plus the judge's schema row for SH-off (P18), to S2a7.
- **To row 307:** NB-5 (the nil-passkey branch records no fact; with `checkApprover` off, "no enrolled passkey" panics at `bytes.Clone`), NB-6 (digest rows pass `want nil`; `ErrOperatorLifetime` text; Plan decision 3 vs E14(b)).

**Controller legs outside the sandbox** on `c400667b` (load 3–5), all rc 0: named-s2a6 with families `[envelope intent decode confirm]` (FAMILIES rc 3 at base: the leg discriminates), `-laws`, lawratchet, semantic-share, pure-approval, no-mint-judge, no-exec-site, v4-parity (20 + 34), fmt, vet, vet-linux, compile, verify_ail, context-roots, broker-guard (41), whole `host/approval`.

**Gate 3b:**
- Keyword scan: 0 hits on the title, body and commit (positive control 1). Secret scan clean on the title, body, commit and diff (`verdict=clean hits=0 control=ok`).
- PR #1010 CI run 49370807368 on head `c400667b`: **4/4 green at attempt 1**. Merged with `--match-head-commit c400667b…` → merge `0d851781931f7ef0ef5158e06057bac1632c1c24`.
- **An attended commit landed between the PR's CI and the merge:** PR #1009 (`d193cc6f`, `host/store/invocation_intents*.go`, merged 19:26Z) — disjoint files from S2a6. The merge commit combines both trees, which the dev-CI-on-merge run covers.

**Dev CI on the merge:** run 49374229285 (push, `0d851781`). Attempt 1 was 3/4: the race job failed `cmd/ailang-worldd` `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision` (`episode_finish_surface_rig_test.go:410`), row 266's flake, named in the plan's known-unrelated list; neither #1010 nor #1009 touches that package. Re-ran the failed job: **attempt 2 4/4 green** → LANDED.

**Ruled out:**
- **A second judge round for E15.** None of the survivors is a wrong refusal or acceptance at the shipped code, and each fix is a small named row already checked both ways.
- **Folding E15 into this PR.** S2a6 is green and judged as built; the rows land with S2a7, as E11, E13 and E14 did.
- **Recreating the trial from memory or keeping scratch out of the prune by renaming it.** The first is not evidence; the second is a local workaround for a harness defect, which Gate 2 forbids. Ticket filed instead.

**Frictions:**
1. **The plan's reference trial was deleted mid-sprint** by the driver's iter-state prune (instance 1). Not blocking for S2a6–S2a8 (reference-only), but every multi-iteration plan that keeps scratch under `<mission>-iter<N>` has the same exposure. Ticketed.
2. **Two race-job flakes, two re-runs:** dev arrived red on the out-of-loop pin merge #1008 (row 259, broker seed survivor; a re-run cleared it), and this fire's own merge hit row 266 (`TestFinishConfirmOnSurfaceDispatchesTheNamedDecision`). Both are in packages no diff this fire touched.
3. The Agent-tool judge again wrote only a short report file; its final message carried the full report. Known (524–534); the directive already asks for the report in the final message.

**Process fix:** none. E15 binds S2a7; the S2a7 directive uses the v1.0.0 pin and drops the trial reference.

**Bar-moving check (Gate 5 2c):** the last three landings (533 S2a4b, 534 S2a5, 535 S2a6) moved no UNMET clause, because none is UNMET. That is not drift. **Harness share:** 0/20 (window 516–535; the attended-only rule holds; this fire's harness defect was escalated as a ticket, not worked).

**Next:** row 269 Phase 2a **S2a7 executor run**: W15 (counter), `Binds`/`ApprovedBy`/`PasskeyUse`, the W-step assertion rows, the precedence rows, the crosskind and binding families (≈180 lines), plus E15's four confirm rows. Runner leg `named-s2a7`.
- Then S2a8, then plan S2b.
- Row 273 S2h waits on **D-WORLD-148**. Row 151 waits on D-WORLD-146.
- Row 308 (the sweep batch), row 309 (ticket, fleet-owned) and the hygiene rows 307, 305, 304, 303, 265/266, 297–299, 301 and 302 run under rule (d). Row 300 needs a measurement first.

## 536 — 2026-12-15 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2a7a LANDED (PR #1014): the onboarding counter (W15) and the proof accessors plus E15's four confirm rows; 171 lines; S2a re-split at its 1,500-line cap (the whole S2a7 measured 229) → sub-sprint S2a′; judge Agent `opus` r1 PASS 92, 0 blocking [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a can now refuse a passkey confirmation whose counter did not advance (replay, behind, reset), and a verified onboarding proof exposes what the later confirmation CAS binds: `Binds` (digest, challenge, expiry), `ApprovedBy` and a copy of the passkey use. S2a closes at 1,466 of 1,500 lines; the cross-kind and binding families and the runner recheck move to sub-sprint S2a′ (cap 250, one checkpoint).

**Pick:** row 269 Phase 2a S2a7 + E15's four confirm rows, which was 535's **Next**. Row 273 S2h still waits on D-WORLD-148.
- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 2 OPEN (D-WORLD-146, D-WORLD-148), unchanged; `mission_decisions.sh --check` valid (134 rows).
- **Gate 0:** stamped first.
  - `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 had 0 allowlisted comments of 10; no watermark file, so it was read whole.
  - Step 6a: rc 0, 0 crash notices on #1002 and #845 (control 107:4). The same single transcript-scan notice on #845 (fire `world-1797098934-59409`, iteration 523; already reported at 524–535).
  - Shared controlplane list: the mission Go cache notice (54 GB), informational. The `mission-world` inbox had no unread message.
  - Not a rotation week for the sweep (rotated at 532); no sweep due.
- **Gate 1:** local dev was 3 behind origin/dev (`4de4d75f`, the merge of out-of-loop PR #1013: `cmd/ailang-worldd/episode_launch_test.go`, `scripts/floor/*`, AC1.2 evidence). No open PRs from this account.
  - **Dev CI on `4de4d75f`: RED.** The race job failed `host/broker` `TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential/host/broker/exec_long.go/driver0` ("driveExecLongHostNode Start: sandbox-start: cannot identify gated sandbox process"); the job's two DATA RACE blocks are the gate's own known-positive control. This is row 297's flake, its **fifth observed instance**; #1013 touches no broker code, and the parent merge `aa07565f` was green. Re-ran the failed job: run 49399605032 attempt 2 **4/4 green**.
  - **Skill drift:** the resolved symlink target (the ailang main checkout, 95 behind its origin) differs from origin on `SKILL.md`, `gate-2-pick.md`, `gate-3-route.md`, `gate-4-record.md` and `gate-5-retro.md`; the pin copy (`9ed54dca`) equals origin on all thirteen resource files. Gates 0–1 are identical in both; every gate was read from the pin, per origin's own rule (c).
- **Already-landed check:** `git log origin/dev -i --grep S2a7` returned only record commits; `Binds` on `SignedOnboardingAction` absent at base.
- **Orphan traces:** none. Every mission slot was clean.

**Routing evidence:** base=`4de4d75fb02873fd0c030b546f57b94004c635e8`@2026-12-14T22:58:21Z (Gate 1; re-measured identical before the slot acquire). Gate 3b targets: PR head `85937b5c`, then this iteration's own merge `25a7d18af0c1dea72c00bc3e4c84a8f012571d3e`.
- **Resolver (driver env):** executor `recipe claude:claude-sonnet-5-5 declared:provider-pin` (codex over ration, per `MISSION_ROUTING_NOTE`). Evaluator `reroute opus generator-equals-judge` (`MISSION_OVER_RATION` = `codex openrouter`). No designer or planner was due (design r2 quorum-reviewed at 521; plan landed at 528; the re-split is a controller amendment).
- **Executor:** `claude-sub -p --model claude-sonnet-5-5` through `mission_scoped_run.sh claude-role`. Probe rc 0 (`ok`). Slot `exec-1` on `sprint/world-iter536-row269-s2a7` at `4de4d75f`, bounded at 1,800 s.
  - Run 1: rc 0, 304 s, 24 turns; 46 in + 90,940 cache-create + 1,693,022 cache-read + 28,247 out. `STATUS: STOPPED cap`, no git writes, `.snap/S2a7a/` (both files `cmp`-identical to the worktree) and `.snap/S2a7-over-cap/` (preserved at `world-iter536/ctl-scratch/snap/`).
  - Subscription, so $0 metered.
- **Evaluator:** Agent tool, `subagent_type general-purpose`, `model opus`, foreground (`run_in_background: false`), prompt starting `MISSION-ROLE: evaluator`, directive file `judge-scratch/directive-r1.md`. Slot `judge-1` detached at `85937b5c`. 369 s, 34 tool uses, 124,970 subagent tokens. It wrote `REPORT-r1.md`; the full report is its final message, saved by the controller to `judge-scratch/REPORT-r1-full.md`. Tree restored: `git status --porcelain` empty.
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `claude:claude-sonnet-5-5` 1,812,255 · evaluator Agent `opus` (`claude-opus-5-5`) 124,970.
- **Metered:** $0 of the $5 budget.
- **Operator's standing request met:** the resolver answered `recipe <provider:model>` for the executor, and the routing table says the Agent tool is not a valid path for that answer, so the executor ran through the claude lane recipe. The evaluator answer was `reroute opus`, an alias, so the judge was spawned with the Agent tool (`model: opus`). The independent evaluator ran: generator `claude-sonnet-5-5`, judge `claude-opus-5-5`, a different model in a fresh context (same vendor; the cross-vendor lane, openrouter, was over ration — `judge-independence: same-vendor-different-model-fresh-context`). No designer or planner was due, and no role failed to spawn.

**The cap, and why the checkpoint stopped.** S2a stood at 1,295 of its 1,500-line sprint cap after S2a6, so S2a7 (planned ≈180, + E15 ≈20) had a 205-line budget. The directive made the executor build Phase A (W15, accessors, counter/accessor/W-step/precedence rows, E15) first, snapshot it green, and stop if Phase B (crosskind + binding) would pass 205. Phase B measured 58, for 229 in all (1,524 > 1,500), so it stopped with Phase A in the worktree. The run contract's fence ("a cumulative total over 1,500 stops the sprint for a re-split") then made the re-split the controller's: **amendment E16** closes S2a at S2a7a and moves the rest (crosskind, binding, the judge's two rows, and the old S2a8) to sub-sprint **S2a′**, cap 250, one checkpoint ≈156.

**What landed (PR #1014; commit `85937b5c`, 165 added, 6 removed, 2 files):**
- `host/approval/onboarding_signed.go` (+40/−2): W15 in `onboardingProof` — after a successful `assertionSteps`, `(ad.SignCount != 0 || p.SignCount != 0) && ad.SignCount <= p.SignCount` records `counter` wrapping `ErrSignCountRegression`; `Binds`, `ApprovedBy`, `PasskeyUse` on `*SignedOnboardingAction` (V4's shape); header comment updated.
- `host/approval/onboarding_signed_test.go` (+125/−4): counter refusals (2/2, 5/2, 5/0) and accepts (1→2, 0→0, 0→1, 7→300); the six W-step rows; the four precedence rows (`review` over `consumed`, `format` over a forged assertion, `consumed` over another digest, `revoked` over a forged assertion); E15 (a)–(d) through a new `obRewrite`; `obAccessors`.
- No `semantic-laws.json` change: the ratchet skips pointer-receiver methods, and an exemption for one is itself red (judge, in a copy).

**Executor mutants** (on its Phase A + B test file; every verdict reproduced by the judge on the committed file): P7, P8, the 0/0 exemption removed, P14, P15, P16, P20, P18, L-neq, H-exp-created600, A-nowCreated, V-verdict-kind killed; two nulls survived.

**Judge r1 (Agent `opus`, `85937b5c`): PASS 92, 0 blocking.** Fidelity 23, gates 15, mutation 25, size/census 15, honesty 14.
- **What it re-ran:** every directive gate, including `verify_ail.sh` (rc 0, Leg 2j all 66), the whole `host/approval` package, and a debug-hook fact census in a copy (74 confirm refusal rows break exactly one fact; the 4 precedence rows exactly two).
- **48 mutants:** 37 killed; nulls N1/N1b survived; 5 equivalent survivors (C-drop-ad0, C-indep, A-const, U-ok, U-fmt, each with its reason); 4 non-equivalent in two families.
- **Non-equivalent survivors, reproduced by the controller** (`ctl-scratch/repro/repro.sh` on `git archive 85937b5c`; control rc 0; each mutant rc 0 against the shipped rows): F1 `Binds` accepting an invalid action (`case err != nil: return nil`); F2 the approver name never varied (`name: "mark-mac"`).
- **The judge's proposed rows, checked both ways:** with them added the control stays rc 0 and each mutant fails on its row (`:240` "Binds an invalid action", `:245` "ApprovedBy another approver"); the copy restored by `cmp`. **E16** binds them to S2a′1.
- **To row 307:** N1 (the `assert` helper drops an error and hashes `StoredDigest`; `t.Fatalf` in `obAccessors`). N2 (the executor quoted Phase-A+B line numbers) is report hygiene only.

**Controller legs outside the sandbox** on `85937b5c` (load 17–35), all rc 0: named-s2a6 with families `[envelope intent decode confirm]` rc 0, named-s2a7 legs rc 0 with FAMILIES rc 3 (crosskind/binding deferred; also rc 3 at base), `-laws`, v4-parity (20 + 34), fmt, vet, vet-linux, compile, verify_ail, lawratchet, semantic-share, pure-approval, no-mint-judge, no-exec-site, broker-guard (41), context-roots, whole `host/approval`. Base legs at `4de4d75f`: all rc 0, FAMILIES named-s2a7 rc 3.

**Gate 3b:**
- Keyword scan: 0 hits on the title, body and commit (positive control 1). Secret scan clean on the title, body, commit and diff (`verdict=clean hits=0 control=ok`).
- PR #1014 CI run 49417426619 on head `85937b5c`: **4/4 green at attempt 1**. `MERGEABLE CLEAN`, dev unmoved since `4de4d75f`, merged with `--match-head-commit 85937b5c…` → merge `25a7d18af0c1dea72c00bc3e4c84a8f012571d3e`.

**Dev CI on the merge:** run 49420248039 (push, `25a7d18a`): **4/4 green at attempt 1** → LANDED.

**Ruled out:**
- **Landing the over-cap Phase B in this PR.** The fence makes a cumulative overrun a stop-and-re-split, and Phase B was neither through the full leg set nor judged; it is reference-only for S2a′1.
- **Trimming rows to fit 205.** Forbidden by the plan; the cap is a planning error bound, not a reason to drop witnesses.
- **A second judge round for F1/F2.** Neither is a wrong refusal or acceptance at the shipped code (`Binds` has no production caller until S2c), and each fix is a named row already checked both ways.
- **Exemptions for the three new methods.** The ratchet skips pointer receivers; an exemption would be stale and red.

**Frictions:**
1. **The S2a sprint cap was spent by the amendments.** E11–E15 added ≈180 lines of reproduced judge rows across S2a4b–S2a6 against a 117-line margin, so the last two checkpoints could not fit. The directive's Phase-A snapshot made the stop cheap; the re-split is recorded as E16.
2. **Row 297's broker sandbox-start flake, twice:** dev arrived red on out-of-loop merge #1013 (fifth instance, race job), cleared by a re-run; and this fire's own docs-only record PR #1015 hit it in the host test job (sixth instance, run 49423673825 job 152130327596), recorded in a follow-up record commit. Six instances, now in two different jobs: the row is due a measurement (its own rule 3m) once a critical-path slot frees.
3. The Agent-tool judge again wrote only a short report file; its final message carried the full report (known, 524–535).

**Process fix:** none. E16 records the re-split; the S2a′1 directive uses the v1.0.0 pin and names the Phase-B snapshot as reference-only.

**Bar-moving check (Gate 5 2c):** the last three landings (534 S2a5, 535 S2a6, 536 S2a7a) moved no UNMET clause, because none is UNMET. That is not drift. **Harness share:** 0/20 (window 517–536; the attended-only rule holds).

**Next:** row 269 Phase 2a **S2a′1 executor run** (E16): the crosskind and binding families, E16's two accessor rows, and the old S2a8 (`CheckOnboardingAction`, R2, recheck and silent families, one exemption); ≈156 of a 250 cap; runner leg `named-s2a8` plus the final S2a set with `all` once before push.
- Then plan S2b.
- Row 273 S2h waits on **D-WORLD-148**. Row 151 waits on D-WORLD-146.
- Row 308 (the sweep batch), row 309 (ticket, fleet-owned) and the hygiene rows 307, 305, 304, 303, 265/266, 297–299, 301 and 302 run under rule (d). Row 300 needs a measurement first.

## 537 — 2026-12-15 — row 269 `w-ui-profile-propose-and-presets` Phase 2a S2a′1 LANDED (PR #1016): the runner recheck (`CheckOnboardingAction`, R2) and the crosskind, binding, recheck and silent families, plus E16's two accessor rows; 221 lines; Phase 2a's pure law complete; judge Agent `sonnet` r1 PASS 92, 0 blocking [PRODUCT]

**Progress**: 1.0 clauses 1–7 are MET, so the goal is unmoved. Row 269 Phase 2a's pure law is now complete. Before acting, a runner can recheck a confirmed onboarding action: it refuses an expired action, an approver revoked since confirmation, a passkey counter the confirmation never recorded, a non-passkey format, and a different or invalid frozen action. The onboarding judge refuses assertions made for operator, mint and verb messages, and the operator and mint judges refuse onboarding assertions. Every one of the 20 signed fields is bound.

**Pick:** row 269 S2a′1 (amendment E16), which was 536's **Next**. Row 273 S2h still waits on D-WORLD-148.
- **Clause map:** 1.0 clauses 1–7 MET (charter STATUS; release `v1.0.0-rc.1`). None is UNMET, so no critical-path row competes.
- **Ledger:** 2 OPEN (D-WORLD-146, D-WORLD-148), unchanged; `mission_decisions.sh --check` valid.
- **Gate 0:** stamped first.
  - `gh` = `sunholo-voight-kampff`. Billing CLEAN. Kill switch (`mission-world.disabled`) absent.
  - Directives: #1002 had 0 allowlisted comments of 12. There is no watermark file, so the issue was read whole.
  - Step 6a: rc 0, 0 crash notices on #1002 and #845 (control 107:4). The single transcript-scan notice on #845 (fire `world-1797098934-59409`, iteration 523) was already reported at 524–536.
  - `mission-world` inbox: one unread `harness-resolved` reply from `mission-fleet` for `ticket:prune:iter-state-deletes-live-plan-scratch` (row 309), fixed by ailang #2758 (`742e731f`). The pinned driver `464241b69` contains it. Row 309 is unparked and closed (see the record), and the reply is acknowledged.
  - Shared controlplane list: the mission Go cache notice (55 GB), informational.
  - Not a rotation week for the sweep (rotated at 532).
- **Gate 1:** local dev = origin/dev = `86eb94f6` (the 536 record merge). No open PRs from this account. Dev CI on `86eb94f6`: 4/4 green (run 49431958638).
  - **Skill drift:** the resolved symlink target (the ailang main checkout, 100 behind its origin) differs from origin on `SKILL.md`, `gate-2-pick.md`, `gate-3-route.md`, `gate-4-record.md` and `gate-5-retro.md`. The pin copy (`464241b69`) equals origin. Gates 0–1 were identical in both copies; gates 2–5 were read from the pin, per origin's rule (c).
- **Already-landed check:** `git log origin/dev -i --grep` for S2a′, S2a8 and `CheckOnboardingAction` returned nothing, and `CheckOnboardingAction` was absent at base.
- **Orphan traces:** none. Every mission slot was clean. The dirty worktrees `.wt-world-iter3xx`/`443` are long-known residue.

**Routing evidence:** base=`86eb94f685136a8e02ee9b0c880c44eb2e8076ec`@2026-12-15T02:57:31Z (Gate 1; re-measured identical at the slot acquire). Gate 3b targets: PR head `412a7a01`, then this iteration's own merge `4de0cf41665bc7b863c2f9c030069a68942f9bcb`.
- **Resolver (driver env):** executor `recipe codex:gpt-6.2-sol declared:provider-pin`; evaluator `agent-tool sonnet declared:alias-pin`. `MISSION_OVER_RATION` was empty. No designer or planner was due: the plan landed at 528, and E16 binds this checkpoint.
- **Executor:** `codex exec --model gpt-6.2-sol --sandbox workspace-write` through `mission_scoped_run.sh codex-role`, with `--add-dir` for GOCACHE, GOMODCACHE and the exec scratch. Probe rc 0 (`ok`). Slot `exec-1` on `sprint/world-iter537-row269-s2a-tail` at `86eb94f6`, bounded at 1,800 s.
  - Run 1: rc 0, 531 s, 125,015 tokens. `STATUS: DONE`. No git writes. `.snap/S2a-tail-1/` and `.snap/S2a-tail/` were preserved at `world-iter537/ctl-scratch/snap/`. The final snapshot is `cmp`-identical to the worktree, and the commit was checked by sha256.
- **Evaluator:** Agent tool, `subagent_type general-purpose`, `model sonnet`, foreground. The prompt started with `MISSION-ROLE: evaluator`; the directive file was `judge-scratch/directive-r1.md`. Slot `judge-1` detached at `412a7a01`. 311 s, 19 tool uses, 70,361 subagent tokens. The tree was restored (`git status --porcelain` empty).
- **Token use:** controller `claude-opus-5-5` (tok: not reported) · executor `codex:gpt-6.2-sol` 125,015 · evaluator Agent `sonnet` (`claude-sonnet-5-5`) 70,361.
- **Metered:** $0 of the $5 budget.
- **Operator's standing request met:**
  - The resolver answered `recipe codex:gpt-6.2-sol` for the executor. That is a provider pin, so the executor ran through the codex lane recipe; the routing table does not allow the Agent tool for it.
  - The evaluator answer was `agent-tool sonnet`, so the judge was spawned with the Agent tool (`model: sonnet`).
  - The judge is independent and cross-vendor: the generator was OpenAI `gpt-6.2-sol` and the judge Anthropic `claude-sonnet-5-5`, in a fresh context (`judge-independence: cross-vendor`).
  - No designer or planner was due, and no role failed to spawn.

**What landed (PR #1016; commit `412a7a01`, 199 added, 22 removed, 4 files):**
- `host/approval/onboarding_signed.go` (+53/−22):
  - `OnboardingCheckInput` and `CheckOnboardingAction` record shape, then R1 (`Now >= Expiry` → `admission`), then the digest fact.
  - The shared `onboardingProof(j, d, OnboardingCheckInput, confirm)` runs W15 on confirm and R2 (`ad.SignCount > p.SignCount` → `counter`, `ErrOperatorCounter`) on recheck, and it builds the proof.
  - `ConfirmOnboardingAction` maps its input into the same struct.
- `host/approval/onboarding_signed_test.go` (+141): `obCrosskind`, `obBinding` (20 rows), `obRecheck` (the 6 plan rows, an approver enrolled after creation, and the long-expiry accept), `obSilent`, and E16's F1/F2 rows verbatim.
- `host/approval/onboarding_action_test.go` (+4): four `t.Run` lines.
- `design_docs/semantic-laws.json` (+1): the `CheckOnboardingAction` exemption.

**Executor mutants** (re-run by the judge on the committed file): F1, F2, P11, P12, P19, recheck-lifetime, approver-created and approver-snapshot, crosskind-v4, binding-drop-review and the side effect (purity grep) were all killed; the null N1 survived.

**Judge r1 (Agent `sonnet`, `412a7a01`): PASS 92, 0 blocking.** Scores: fidelity 23, gates 15, mutation 26, size/census 14, honesty 14.
- **What it re-ran:** every directive gate. That includes `verify_ail.sh` (Leg 2j, all 66) and all eight `TestOnboardingProof` families.
- **Its ruling on the V4 differences and the executor's declared plan details:** all justified.
- **Mutants:** about 45, derived by walking every changed production line. All were killed except the equivalent or unreachable ones (N1; W15's exemption on `p` alone; the Check digest fact, which cannot fail; `Now` → `Expiry-1`) and two non-equivalent survivors:
  - **G1:** the recheck judging the approver at `Expiry` instead of `Now`.
  - **G2:** the proof's `credentialID` without `bytes.Clone`.
- **Controller reproduction** (`ctl-scratch/repro/run.sh` on `git archive 412a7a01`): the control is rc 0. Each mutant is rc 0 against the shipped rows. The judge's two rows are rc 0 at the shipped code and rc 1 under each mutant (`zz_repro_test.go:15` "recheck approver enrolled after now", `:24` "proof aliases the input credential ID"). The copy was restored and verified by `cmp`.
- **E17** binds both rows to S2b's first checkpoint.

**Controller legs outside the sandbox** on `412a7a01` (load 6–18):
- rc 0: named-s2a8 (pass 9; FAMILIES `[envelope intent decode confirm crosskind binding recheck silent]` rc 0), `-laws`, v4-parity (20 + 34), fmt, vet, vet-linux, compile, verify_ail, lawratchet, semantic-share, pure-approval, no-mint-judge, no-exec-site, broker-guard (41), context-roots, approval, store and verifygate.
- `all`: rc 1, with 51 packages ok and one red. The red is `host/verifygate` `TestMissionConfigDefaultFlowIntegration` (`valid_ledger`/`invalid_ledger`: "default-flow fixture timed out … context deadline exceeded"). This is row 289's flake, named in the run contract. Re-run alone it gives 3/3 PASS at head and at base (`ctl-scratch/vg-*.log`).
- **Base legs** at `86eb94f6`: all rc 0, with FAMILIES named-s2a8 rc 3 (the non-vacuity control).

**Gate 3b:**
- Keyword scan: 0 hits on the title, body and commit (positive control 1). Secret scan clean on the title, body, commit and diff (`verdict=clean hits=0 control=ok`).
- PR #1016 CI on head `412a7a01`: run 49455699954, **4/4 green at attempt 1**; `MERGEABLE CLEAN`, dev unmoved since `86eb94f6`. Merged with `--match-head-commit 412a7a01…` → merge `4de0cf41665bc7b863c2f9c030069a68942f9bcb`.

**Dev CI on the merge:** run 49458388309 (push, `4de0cf41`): **4/4 green at attempt 1** → LANDED.

**Ruled out:**
- **Adding E17's two rows in this PR.** They would take S2a′1 to about 233 lines, past E16's 225 split point. Neither survivor is a wrong refusal or acceptance at the shipped code: `CheckOnboardingAction` and the proof have no production caller until S2c.
- **A second judge round.** There was no blocking finding, and the two rows are already checked both ways.
- **Attributing the `all` red to the diff.** `host/verifygate` is untouched, its own leg was rc 0 in the same run, and the test passes alone at head and at base.

**Frictions:**
1. **The executor's mutant runs are again in-sandbox claims**, a known issue. The judge re-derived every verdict on the committed file. The two survivors were found by the judge's own line walk, not by the plan's mutant list.
2. **Row 289's flake appeared again under load** inside the `all` leg. Recorded and not fixed here (run contract).

**Process fix:** none. E17 records the two rows. Row 309's keep-marker is now used for `world-iter536` and `world-iter537`. Delete both markers when row 269 S2 lands.

**Bar-moving check (Gate 5 2c):** the last three landings (535 S2a6, 536 S2a7a, 537 S2a′1) moved no UNMET clause, because none is UNMET. That is not drift. **Harness share:** 0/20 (window 518–537; the attended-only rule holds).

**Next:** **plan row 269 S2b** (store, credentials migration 14, the sibling tables, admission/dedupe/cap/expiry and the transition law; about 1,230 lines, cap about 1,400; plus E17's two rows in its first checkpoint).
- Row 273 S2h waits on **D-WORLD-148**. Row 151 waits on D-WORLD-146.
- Row 308 (the sweep batch) and the hygiene rows 307, 305, 304, 303, 265/266, 297–299, 301 and 302 run under rule (d). Row 300 needs a measurement first.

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
