# Row 291 · Package-scoped grants S2d sprint plan

Iteration 498 · design r2 · detached base `2f9d1b69c5c286248f9f853bc3c599fb8a6bf831` · runner `$HOME/.ailang/state/world-iter498/plan-scratch/outside-s2d.sh`.

Mark resolved D-WORLD-145 to A on 2026-12-08. Issue explicit `package:<dir>` Write and Delete grants on one linked worktree, with separately granted reads and mutations in the pinned, re-rooted policy child. The charter's refill tranche authorizes D1 in the loop. **D2 requires an attended session with Mark or an explicit allowlisted go-ahead.** The installed service upgrade, local descriptor publication and PLE credential issuance each require operator attendance and their own confirmation. [Ruling and refill tranche](../world-mission.md#human-decision-ledger-authoritative-current-state) · [Design r2](w-package-scoped-grants.md) · [S2c outline and C5/C7–C11](w-package-scoped-grants-s2c-sprint-plan.md#s2d-outline--census-help-and-coherent-enablement).

## Checkpoints

| Checkpoint and owner | Increment | Cumulative |
|---|---:|---:|
| **D1 · Activation fixtures, census, help and docs** (loop-executable) | +228 / −2 / **230** | **230** |
| **D1b · Additional fixture and replay preparation** (loop-executable) | +220 / −27 / **247** | **477** |
| **D2 · Coherent enablement (attended)** (attended only) | +170 / −80 / **250** | **727** |

**D1 incremental paths**

| Path | + / − / increment | Edit |
|---|---:|---|
| `host/daemon/package_scope_surfaces_test.go` | 82 / 0 / 82 | Reusable canonical rig, docs body parser and fixture diagnostics |
| `cmd/ailang-worldd/session_new.go` | 8 / 0 / 8 | Conditional session new help |
| `cmd/ailang-worldd/session_new_package_test.go` | 22 / 0 / 22 | Shared packageReuseFixture argument and terminal helpers |
| `cmd/ailang-worldd/session_new_test.go` | 28 / 0 / 28 | Help witness and staged preset census |
| `cmd/ailang-worldd/mcp_stdio_test.go` | 25 / 0 / 25 | Both generated transport messages and gates |
| `cmd/ailang-worldd/hosts_awareness.go` | 1 / 1 / 2 | Conditional installed transport guidance |
| `cmd/ailang-worldd/mcp_stdio.go` | 1 / 1 / 2 | Conditional staged transport guidance |
| `docs/QUICKSTART.md` | 46 / 0 / 46 | Attended runnable worker command and three MCP bodies |
| `docs/presets.md` | 15 / 0 / 15 | Explicit package worker and exclusions |

**D1b incremental paths**

| Path | + / − / increment | Edit |
|---|---:|---|
| `host/daemon/package_scope_surfaces_test.go` | 126 / 0 / 126 | Worker scenario helpers for public routes, twins, read/denial, archive/replay and phase markers |
| `cmd/ailang-worldd/cliwalk_e2e_test.go` | 25 / 2 / 27 | Independent CLI worker rig and exact rendering comparison |
| `host/coordinator/package_scope_replay_test.go` | 18 / 24 / 42 | C11 fixture hygiene, real multi-effect replay and interpreter input |
| `host/transitionreg/transitionreg_test.go` | 17 / 0 / 17 | Stored-selector valid/malformed fixture helper alongside cut |
| `host/broker/package_scope_bind_test.go` | 21 / 0 / 21 | Reusable scoped-request and ledger/handler fixture alongside cut |
| `cmd/ailang-worldd/episode_test.go` | 13 / 1 / 14 | Independent worker expected-name tables and staged controls |

**D2 incremental paths**

| Path | + / − / increment | Edit |
|---|---:|---|
| `cmd/ailang-worldd/session_new.go` | 14 / 3 / 17 | Attended explicit CLI branch, before preset merge |
| `cmd/ailang-worldd/session_new_package.go` | 1 / 1 / 2 | CLI entry comment |
| `cmd/ailang-worldd/session_new_package_test.go` | 10 / 5 / 15 | Public CLI cut handoff |
| `cmd/ailang-worldd/session_new_test.go` | 3 / 1 / 4 | Switch census to the prepared selector-to-literal lead check |
| `host/authority/resolver.go` | 6 / 3 / 9 | Resolve reserved grant sets with an authenticated row |
| `host/authority/package_worker_hydration_test.go` | 7 / 3 / 10 | Resolver cut handoff |
| `host/authority/package_mint_callers_test.go` | 1 / 1 / 2 | Expect the sole existing staged CLI reference from runSessionNew |
| `host/broker/confined.go` | 3 / 2 / 5 | Bound live selector branch |
| `host/broker/package_scope_bind_test.go` | 9 / 6 / 15 | Bound broker cut handoff with pre-staged helpers |
| `host/transitionreg/transitionreg.go` | 9 / 12 / 21 | Public descriptor and archive shared validation |
| `host/transitionreg/transitionreg_test.go` | 9 / 5 / 14 | Descriptor cut handoff with pre-staged helpers |
| `host/daemon/daemon.go` | 11 / 6 / 17 | Worker route and existing gofmt alignment |
| `host/coordinator/effectful.go` | 27 / 3 / 30 | Pre-effect archive verification and selector-lazy public replay acquisition |
| `host/coordinator/package_scope_replay_test.go` | 3 / 3 / 6 | Public Replay and unsupported archive reader control |
| `packages/se-tools/transitions.json` | 6 / 6 / 12 | Three paired access and declaration scopes |
| `packages/se-tools/se_tools/write.ail` | 4 / 4 / 8 | Scope emission, test and comments |
| `packages/se-tools/se_tools/edit.ail` | 4 / 4 / 8 | Scope emission, test and comments |
| `packages/se-tools/se_tools/delete.ail` | 5 / 5 / 10 | Scope emission, both test expectations and comments |
| `cmd/ailang-worldd/episode.go` | 3 / 3 / 6 | Exact table alignment |
| `cmd/ailang-worldd/episode_test.go` | 4 / 1 / 5 | Real production table calls the staged worker comparison |
| `cmd/ailang-worldd/cliwalk_e2e_test.go` | 5 / 0 / 5 | Wire named worker CLI arm after existing lead assertions |
| `cmd/world-publish/setools_manifest_test.go` | 5 / 0 / 5 | Selector triples and disposable malformed case |
| `host/coordinator/setools_package_test.go` | 3 / 0 / 3 | Independent plan-law scope expectation by ID |
| `host/coordinator/setools_descriptor_test.go` | 2 / 2 / 4 | Delete compaction expectations |
| `host/daemon/package_scope_surfaces_test.go` | 4 / 0 / 4 | Public test wrappers and exact arm names |
| `host/daemon/setools_e2e_test.go` | 4 / 0 / 4 | Verbatim worker arm |
| `.github/workflows/ci.yml` | 8 / 1 / 9 | Require seven new exact real-tool test markers |

**Checkpoint commands**

Controller legs run outside with fresh isolated AILANG directories. D1/D1b fast gates are for an executor before snapshot. D2 fast gates are for the attended executor.

~~~sh
S="$HOME/.ailang/state/world-iter498/plan-scratch"
: "${BASE:?clean base}" "${CURRENT:?checkpoint tree}" "${GOCACHE:?inherited cache}"
export GOCACHE
# D1 executor
S2D_PHASE=D1 "$S/outside-s2d.sh" "$BASE" "$CURRENT" current cut b9 census census-scan help prep compile vet vet-linux fmt-D1 comments law-inventory
# D1 controller
S2D_PHASE=D1 "$S/outside-s2d.sh" "$BASE" "$CURRENT" current rats sockets default-tmp cli-package pkg-daemon floor trial
# D1b executor
S2D_PHASE=D1b "$S/outside-s2d.sh" "$BASE" "$CURRENT" current cut b9 bind authority ledger census census-scan prep compile vet vet-linux fmt-D1b comments law-inventory
# D1b controller
S2D_PHASE=D1b "$S/outside-s2d.sh" "$BASE" "$CURRENT" current rats sockets default-tmp probe-control cli-package pkg-daemon pkg-coordinator pkg-broker pkg-transitionreg floor trial
# D2 attended
S2D_PHASE=D2 "$S/outside-s2d.sh" "$BASE" "$CURRENT" current prompt ail-write ail-edit ail-delete cut b9 bind authority physical ledger census census-scan rats help prep comments law-inventory compile vet vet-linux fmt-D2 hot-reload-schedules
# D2 controller
S2D_PHASE=D2 "$S/outside-s2d.sh" "$BASE" "$CURRENT" current sockets probe-control default-tmp child-probe floor trial verify-ail build repo-vet cli-package pkg-publish pkg-authority pkg-broker pkg-coordinator pkg-daemon pkg-transitionreg whole ci-unset ci-race-unset ci-real
~~~


The S2c outline's 248 was a pre-M7 sketch. The scratch comparator applies replacements to the current source, runs `gofmt` on each changed Go file, and counts `git diff --no-index --numstat` per file. It gives **159 changed lines (+103/−56) across 17 files** for the mechanical switch and literal/census edits. Of those, 4 lines of help prose move to D1. The pre-split D2 would be about **501** lines after charging 247 lines of reusable fixtures and 95 lines of switch-bound witnesses and CI. The split moves 247 fixture lines to D1b and 4 lines of host guidance to D1, leaving **250** for D2. The scratch comparator is a measurement of existing-source hunks. Its Go overlay also compiled all seven touched packages with `go test -overlay ... -v -run '^$'` (rc 0, no tests selected by design). The new fixture and witness budgets remain estimates. Remeasure the actual increment at each handoff.

~~~sh
S="$HOME/.ailang/state/world-iter498/plan-scratch"
: >"$S/d2-mechanical.diff"
python3 "$S/measure-s2d.py" "$PWD" "$S" >"$S/d2-mechanical.numstat"
cat "$S/d2-mechanical.numstat"
~~~

**Execution contract.** D1 and D1b each run once for up to 30 minutes as `codex:gpt-6.2-sol` with `--sandbox workspace-write`. D2 has the same 30-minute checkpoint budget in its attended session, with controller verification scheduled separately. The executor does no Git writes. Start from the preceding approved checkpoint, measure the **incremental** path list, include all additions and deletions including new files, then copy every cumulative created or modified file with its relative path and mode to `.snap/<checkpoint>/`. Record any deletions separately. The controller copies the snapshot to scratch, deletes `.snap/` before census and whole-package gates, checks that the increment is within 250 and the sum of each checkpoint's own numstat is within 750, then creates one commit per checkpoint. Do not count unrelated dev commits between checkpoints. Measure the actual committed increment with `git diff --numstat "$PREVIOUS" "$CHECKPOINT"` where PREVIOUS is that checkpoint's actual parent, or a before/after manifest and `git diff --no-index --numstat` for untracked snapshots. Print increment **and** running total. Stop at the last closed green snapshot if a cap is in danger. Move fixture or documentation work across preparation checkpoints only. Every public opening and its cut handoff stays in D2.

All before-D2 snapshots preserve the four public cut arms, staged regression gates and external descriptor bytes. Use only tests over existing private seams or ordinary live paths as preparation controls. Test data uses canonically resolved `filepath.EvalSymlinks(t.TempDir())` for every fixture that walks real ancestors. New sibling names use distinct lower-case names (e.g. `san` and `game`); the existing folded-path test keeps its injected entries and existing collision fixture cleanup on case-sensitive APFS/Linux. The controller runs each new filesystem-walking test with inherited, default macOS TMPDIR and on Linux CI. When reproducing fold behavior on macOS, use a case-sensitive APFS scratch location and compare the same named arm again with default TMPDIR.

Tests use throwaway state under `t.TempDir()` including both world and credentials databases, daemon state, repo, registry, artifact/archive and policy cache. No milestone restarts an installed service, updates an installed preset, republishes a package or writes under `~/.ailang/` beyond mission scratch or under `~/.ailang-world/`. For each installed file referenced by a check, observe SHA-256 and line count before and after, or record `absent`. Use no external fixture writes. For a test daemon, stop only one the test started. Keep row 293/presets for swarms, row 196 delegated minting, S3 diagnostics, S4 checkpoint/lease, AILANG pin updates and `tools/launchd/*` excluded. Package workers stay excluded from explicit presets, published Apps, allowances, pending requests and generic mint. No new `world/` lines. No earlier flag, env var, serve setting, registry toggle or alternate entry opens the cut.

### D1 · Activation fixtures, census helpers, conditional help and docs

- Add conditional release guidance in `sessionNewHelp`, both generated gate messages and the docs. State the attended supported-release requirement, existing linked episode, one canonical package path, independent Read, repeatable explicit Write/Delete budgets and TTL, a distinct 0600 token file in an existing private directory, module-root equality and use of MCP from outside the checkout. The transition registry must carry the matching release before use. An unresolved CLI review label means that the daemon will enforce the actual root on each admitted mutation. Preserve all unrelated help and lead/preset behavior. Condition the operational text on the release and descriptor revision; D1 still reports public refusal.
- Use a separate Quickstart heading **after §9** (e.g. after the §10 section, or at end with its own heading). §9's verbatim harness must still extract exactly its two lead payloads. Stage a parser for exactly three quoted worker MCP curl bodies (Write, Edit, Delete in that order), and assert the documented worktree frame and arguments independently. Use the exact path `packages/san/src/example.ail` and keep the path value independent in the fixture checks. Use the same clean public decline/assent argument list after D2. Give the worker invocation as a real shell command. Test those arguments with the existing isolated staged mint and fake TTY; counter-check the same public request using the unchanged cut arm. Use a disposable file under `packages/san/src/`, whose first ancestor is absent. In D2 submit the extracted bytes through the real MCP endpoint and check source, intent and record.
- Reuse the existing daemon `newSeRigWith`/`wsFixture` and CLI `packageReuseFixture` paths to stage a linked worktree, credentials, snapshots and helpers. Run `TestPackageScopeActivationFixtures` against ordinary MCP and staged preparation, exercising helpers with real data. Real-ancestor helpers canonicalize their temp root. The help witness `TestPackageWorkerHelp` drives `runSessionNew --help` with a terminal trap and observes the fixture store/tree before and after. The generated guidance test `TestPackageWorkerHostAwareness` exercises both existing AgY gate copies and verifies their stable transport names and message. Existing gates retain all old admissions and refusals.
- Extend the preset census with a staged literal grant and independent selector triple via `broker.Allows`. Preserve the exhaustive equality and all excluded effects. Read descriptors and CLI names from their real sources, and keep an independently enumerated expectation. The controller's stale CLI list mutant removes only the text-rendered Delete row. `TestCLIAgainstSeToolsDaemon` must catch the omission on the existing lead fixture in D1 and on its worker arm after D2.

### D1b · Additional fixtures needed to keep D2 within 250

- Build the daemon's public scenario as private test helpers beside D1's fixtures. Exercise only ordinary controls and existing staged scope, registry and replay seams in D1b. D2 attaches the public test entry points. Use `newSeRigWith`, `seRig.call/post/toolsList`, captured A2A invocation metadata and the real isolated store. Reuse D1's scope/credential builder. For the daemon fixture use `authority.MintStagedPackageWorker` against the disposable credential store, matching identities and linked worktree. The CLI cut owns separate proof of mint through the actual public TTY. Stage CLI worker setup outside its existing lead invocations, so the log-tail entry and provenance expectations keep the same indexes.
- Stage comparative cut helpers alongside existing broker and registry tests and independent truth tables alongside the episode census. Leave the existing four cut arms and public replay-disabled assertion intact. Helpers may be exercised through the staged bind/validation core; their observations must include exact request, return class and previous state.
- Repair the M7b multi-effect test and drop the two false replay observers. Keep M7b's typed failure, no new receipts/spend and replay-budget assertions and exercise the real live-dependency observations in D2. Use `AILANG_BIN` for capsule-only coordinator replay (`newRig(t, true)` already reads it), as normal and race CI have that pin. The real-binary CI job omits the coordinator package and was skipping these tests in every CI job. The daemon suite continues to use `WORLD_TOOL_AILANG_BIN` for its real policy child.
- **C11-1 and C11-3.** Retain today's selector-free receipt from real `Dispatch`. It has production provenance, a real store/plan/effect/output and no new fields. No historical receipt or compatible pre-selector binary has been verified in this mission's supplied artifacts. Generating one would require an independently built historical daemon and a compatible archived interpreter/store/export rehearsal. Do not relabel today's receipt as historical. Keep `c.replay(..., transitionreg.NewReader(r.st))` in the existing legacy arm so an archive is present and irrelevant. In that helper mutate exactly `if selector {` to `if selector || archive != nil {` at the first verification gate. The original C11 sole-killer result applies to its measured S2c selection. D2 only constructs the public archive reader after the selector check, so the public selector-free controls still enter with a nil archive. Rerun the replay suite to check exclusivity. Record `TestEffectReplay` as a peer control and retain the original scoped legacy test as a required killer.
- **C11-4.** In `TestPackageScopedConcurrentBudgetReplay/multi-effect-plan` keep the existing mixed-scope record's missing `registryRef` assertion and run the actual replay function with an archive reader. Expect `ReplayDivergenceError` at the plan/archived-reference validation boundary, no result and identical head, journal, spend and object/fixture state. This proves the untrusted malformed historical input is rejected. Pair it with a legal selector-free two-effect receipt from real Dispatch (two reads of the existing declared triple with different effect IDs, or the existing multi-effect harness), then call Replay and require exact output bytes and unchanged receipts/spend after replay. Set the archived source from the actual two-effect plan, rather than reusing the one-effect source built above the existing early return. The selector-free positive control remains in the same multi-effect test. Keep C10's `len(declared) == 1` omission witness.

### C9 law-census disposition

Keep the operation-aware absence walk in the host and keep the six existing package-scope law identities. The whole `os.IsNotExist(err) && (final || op == "write")` branch produces the filesystem evidence for the existing contracted `packageSourceAllowed(..., regularTarget)`. Only Write can propose missing intermediates, and it still checks exact/folded spelling at the last existing parent, the Lstat-to-list race, the full remaining suffix, protected paths and nested roots. Those host facts and filesystem sequencing stay with the walk. The pure final admission is already authored in `package_scope.ail`, mirrored by `PackageSourceAllowed` and parsed by `TestPackageScopeLawDrift`. No new standalone pure admission predicate is needed in `package_scope_laws.go`. Retain the drift rows plus `TestPackageScopeVetoes/edit-delete-missing-parent` and `TestPackageScopedFileOps/first-write-with-missing-suffix`. Revisit this decision if implementation extracts an independent reusable pure permission rule. Any such change needs its contracted AILANG source, parsed-source drift and named census updates in the same checkpoint. [Design §3.3a and §5](w-package-scoped-grants.md#33a-path-frame-and-per-request-preflight-r2--reviewers-fixes-applied-verbatim).

### Census and modified existing tests

| Stage | Existing test and preserved evidence |
|---|---|
| D1 | `TestAttendedPackageMintReuse` shares fixture/argument construction for the documented example. Keep the existing approved, declined, census, privacy, worktree identity and malformed-input rows. `TestSessionNewPresetEqualsDeclaredEffects` gains an independent test control for selector eligibility while retaining the legacy enumeration and all 10 literal worktree grants. `TestAgyGatesAdmitSkillTools` and `TestAgyHostInitLauncherGateAndStage` retain existing gate assertions. Add `TestPackageWorkerHostAwareness` using their setup and both emitted outputs. |
| D1b | `TestPackageScopedConcurrentBudgetReplay` and `TestPackageScopedReplayLegacyPlan` share the replay fixture changes above. Any edits to `newCLISeRig` and `newSeRigWith` retain their lead setup and every existing test assertion. Append private staging helpers to `episode_test.go`, `package_scope_bind_test.go` and `transitionreg_test.go` outside the four cut arms. |
| D2 | The cut and caller-census handoff below. `TestEpisodeStartDefaultGrantsAndAllowedTools` retains exact lead lists/literal scopes. `TestAllowedToolsFollowTheAccessEffect` gains worker Read + Write/Delete, write-only and delete-only exact lists and no-process visibility. `TestEpisodeToolEffectsMatchTheManifest` keeps the exact ID/effect/scope/cost comparison and independently pins the three selectors (with a negative Edit-only literal restore). |
| D2 | `TestSessionNewPresetEqualsDeclaredEffects` maps exactly the three selector declarations to eligible literal worktree preset capabilities using `broker.Allows`. Keep the negative rows for a selector-bearing or concrete-package preset (and ordinary equality). `TestSeToolsManifestPublishes` pins the new triples and a disposable malformed selector revision with unchanged head/revision. `TestSeToolsPlansAdmittedByPlanLaw` keeps all 20 exact names, access, cost, effect, payload, finish and invalid-argument assertions. `TestSeToolsDescriptorCompaction` changes only the independent Delete triples, keeping size, identity and full descriptor checks. `TestSeToolsDescriptorSourceEquality` remains an explicit control. |
| D2 | `TestCLIAgainstSeToolsDaemon/worker` uses the real daemon and exact sorted names, preserving default and full CLI controls and existing entry indexes. `TestSeToolsQuickstartPayloadsVerbatim/worker` uses the documented payloads with the worker, preserving both §9 lead bodies and effect assertions. `TestSeToolsDescriptorLiveExactEight`, `TestSeToolsMCPEndToEnd` and `TestSeToolsA2AEndToEnd` keep their existing lead tests. The worker suite reuses their rig without replacing those cases. |
| D2 | `checkSelectorReplay` switches selector fixtures from separate public-disabled/actual-private runs to the public replay path, retaining a direct missing-archive refusal and each previously named integrity refusal. Keep exact typed failure and no live writes; legacy replay remains byte-identical. |

Before each checkpoint, search every touched Go package for closed sets and scanner pins over its changed symbols. Start with the existing pin as a positive control before choosing the regexp. Run the existing tests even when the expected count stays constant.

~~~sh
git grep -n -E 'len\((worldToolAccess|sePresetGrants|seToolNames|cliSeToolNames|descriptorFloorIDs|descriptorAddedIDs|failureClasses)|Test(ProductionContextRoots|SessionRootBudgets|EverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential|PackageMintCallerCensus|RegistryDispatchBindingBoundary)|must never|sole caller|closed set' -- cmd/ailang-worldd cmd/world-publish host/authority host/broker host/coordinator host/daemon host/transitionreg host/store
git grep -n -E 'packageSourceAllowed|package_scope|EXACT_(TOTAL|SE)|WORLD_TOOL_NAMES|WORLD_TOOL_EFFECTS|trial_allowed_tools|seDefaultToolNames|seReadToolNames|seGrantEffects' -- .github/workflows/ci.yml design_docs/semantic-laws.json scripts cmd host
~~~

Count pins include `host/store TestProductionContextRoots`, `cmd/ailang-worldd TestSessionRootBudgets`, `host/broker TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential`, `host/authority TestPackageMintCallerCensus` (public caller count 0 → 1 at D2, sole owner `runSessionNew`), `host/broker TestRegistryDispatchBindingBoundary` (no raw sessions in another package), and `TestFailureLineBoundsAndSanitises` (12 closed classes). Keep `verify_ail.sh` at its measured **16 world proof identities, 42 named world tests and 1,147 se-tools tests**, including all six named package-scope laws and 42 package-scope drift rows. Keep `semantic-laws.json`, `semantic_share.sh --check` and `TestLawRatchetHoldsAtHEAD` green. A new deterministic count or source adjustment must appear in that checkpoint's numstat and receive a positive/negative control. The effect-runner, context, lifecycle or subprocess census must account for any implementation drift. No new detached context or process-launch site is budgeted.

The registry has 20 names and the default lead sees 13. CLI, daemon and coordinator each preserve exact independent manifests, expected tool names and scope pairs, including Verify since #885; `TestSeToolsDescriptorLiveExactEight` retains its identifier. Full and default are separate existing controls. The base worker with worktree Read + package Write/Delete sees `ailang-read`, `workspace-list`, `workspace-search` and `ailang-write/edit/delete`. Extra read/discovery scopes may add only their existing tools. Floor and trial use narrower lead fixtures and their own effect mirrors and counts. Keep those, exec-long, history, episode-status, module-layout and malformed status controls. CLI launch preapproval already calls `broker.Allows`; it is a scope/effect enumeration test, not permission to issue a worker via a preset or launch path.

### Attended changes since the outline

For every incremental path, ran `git log --oneline 9d4d469e..HEAD -- "$path"`. Each original planned file and each added checkpoint path returned no entry (including `package_scope_replay_test.go`, whose M7b change is already in 9d4d469e). For neighbouring lines/files, that range returned #899 in `host/schedule/store.go` and #902 in `host/daemon/surface_schedules.go`. #901 touches follow presets and follow surfaces. #903 touches app JS/CSS/markup and its tests. Those changes share package/route verification but no planned hunk. The broader sequence before 9d4d469e contains the attended commits below; remeasure against HEAD rather than cherry-picking the original line numbers.

| Commit | Collision and resulting anchor |
|---|---|
| #897 `61d7f963` | `host/daemon/workspace.go:810–905` and broker exec/AILANG handlers gained `DenyRead`. The scoped mutation branch stays in `daemon.go:1021` and `workspace_package.go:46–98`. Its lazy ordinary read/list/search still goes through `w.ailangFamily` and the current hidden-path policy. Prove a normal sibling read and a hidden sibling refusal through that handler. Preserve the existing `TestDenyReadWorkspaceToolsEnforcement`. |
| #893 `3e8d2287` · #894 `536b4110` | Standing Schedules design and store/ledger add no direct file collision. Keep whole-daemon/CLI and the scheduled control leg. |
| #895 `236a1fa6` | `episode.go` adds `export-patch` and its routing. Anchor the three edits only at `worldToolAccess` (currently :151–153) and keep `budgetContext` and the export-patch dispatch/help. |
| #896 `ea1aeed4` | `daemon.go` adds schedule fields/routes around :440–443 and :1239–1240. Binder is now :1021–1025 and gofmt alignment changes count in the same file. Leave the scheduler config/lifecycle and routes intact. |
| #899 `1e58c636` · #902 `a40bbd96` | Store mtime reload and scheduler Review Brief publishing are in neighbour files. Run `hot-reload-schedules` with the new store test, daemon scheduler/Surface and CLI controls. |
| #901 `5d9e03fe` · #903 `ff93c352` | Follow cap and project filter/quiet-tray UI are outside planned files. Whole-package/CI keeps their tests and existing Surface routes. |
| #885 `845060f5` | Additional prerequisite found while inspecting base. Ranged Read and Verify moved Quickstart, manifest and census anchors and raised the exact totals. Keep the existing lead arrays and only replace the three mutation entries. |

### CI-job matrix

| Job | Steps reading checkpoint inputs and expected tests |
|---|---|
| `ailang-verify` | Contract-quality ratchet :28–33, pinned world-package role :77, kernel/PUB011 negative controls :110–111, full `verify_ail.sh` :113–114. D2 reads the three modified plan modules and every named row. D1/D1b preserve kernel and package-law totals. The separate tool-independent world proof identities, package module/census sets and all three `main_test_1` identities remain exact. |
| `go-verify` | :304–310 `verify_go.sh` builds/tests every Go package. :143–154 SSHSIG also compiles CLI, :264–286 real-srt compiles broker/daemon and drives its existing matrix, :291–301 workbench compiles daemon, :317–338 fork-locked verifygate exercises gate/census fixtures, :340–349 subprocess inventory sees broker and launch sites, :353–355 compiler reproducer, :357–370 smoke/bench steps build or inspect daemon, CLI and tool inputs, :398–408 semantic inventory and law ratchet scan production, :452–460 floor/trial read tool/descriptor/context fixtures. :414–416 scans the checked surface for personal mail. D1 help/staged census and D1b replay/multi tests run, both cut states verified as applicable. D2 normal tests include CLI/authority/descriptor/broker cut handoffs, admission/preset/manifest comparisons, coordinator `TestSeToolsPlansAdmittedByPlanLaw/ailang-write` and legacy/multiple-effect replay. Tool-child tests explicitly skip in the unset profile. |
| `go-race-verify` | :547–554 whole Go tree with `VERIFY_GO_LEGS=race` and the same interpreter but unset `WORLD_TOOL_AILANG_BIN`. D1/D1b/D2 ownership follows normal Go. Coordinator replay tests run after the D1b pin correction. No new check relies on the order of parallel Go test output. |
| `go-real-binary` | :576–588 builds and runs `host/broker host/daemon host/projection cmd/ailang-worldd host/pins` with the tool variable set, :590–649 asserts exact PASS without SKIP. D1 and D1b fixture/CLI controls compile and run here, including existing staged scoped adapter and docs lead tests. D2 requires `TestPackageScopedBrokerSurfaces/{mcp,a2a,worker-process-fence,replay}` plus its parent, `TestCLIAgainstSeToolsDaemon/worker` and `TestSeToolsQuickstartPayloadsVerbatim/worker`. Keep all existing markers and append these seven. `host/coordinator` is absent from this job, so C7's real-capsule plan-law mutant is required in normal Go and controller gates using `AILANG_BIN`. The probe overlay is a separate attended controller leg over the same real daemon test. |

Only real-binary CI exports `WORLD_TOOL_AILANG_BIN`. The normal CI floor has a pinned `$TOOL` distinct from that Go test environment. Keep the Go normal/race runner profiles identical on that point. Check CI parity via the pinned job definitions and `host/verifygate` consumers. The local base never builds against a different, unpinned AILANG.

## D2 attended execution packet

Run this section in an attended D2 checkout after both preparation commits and their outside results. The service steps below happen **after merge** in a clean clone on the machine hosting the installed World service. Scratch test activity uses no installed service credentials.

### Directive to the D2 executor

1. Confirm the parent contains D1 and D1b, verify both closed snapshots and read the measured numstat. Set `S2D_PHASE=D2` only for **gate selection**. The production paths have no phase setting.
2. In `runSessionNew` before `sessionNewGrants`, reuse `parseGrant` to detect a valid reserved scope and route the original complete list to `runStagedPackageSessionNew` with the shared `mintOptions`. Keep generic `parseGrants` and every other issuance fence. Invoke the adapter with an unresolved module root when trusted inputs are unavailable at this CLI. Preserve existing duplicate, mixed grant, preset, non-linked, TTL, private output, approval and recheck behavior and keep generic profile/preset precedence on ordinary requests.
3. In `resolver.ResolveContext` hydrate only through a `packageWorkerReader` on the already fetched and decoded authenticated row. Preserve typed absence, malformed, expiry, full-set validation, context/store errors and reservation matching. Use the same ingress now/routing as the existing live resolver.
4. In `transitionreg` share exact trusted selector validation across public descriptor/Revision Validate, Encode/Decode and stored snapshot loading, preserving archive-only exact raw canonical check and legacy canonical normalization. Require exactly trusted ID, effect and the access/declaration cost/scope pair. Continue refusing a literal concrete package or reserved alias in any descriptor field. Use the session-free `broker.ValidateManifest`, including the same gate in archived shape checks.
5. In `BoundInvoker.Request` open the validated selector only through `requestFileSelector` with exact triple, detached selection and existing locked Decide/debit. Ordinary bound/direct paths stay literal. Raw selector and raw concrete package requests still refuse. Route a worker's complete decoded grant set through `d.packageRegistry` before constructing the ordinary worktree registry. A nil/invalid scoped registry fails closed. Keep lead legacy routing, approve-handler wiring on the ordinary branch, per-scope cache and the #897 lazy read behavior.
6. In `dispatchEffectful` use the captured `call.Request.Registry.Head` passed at `coordinator.go:388`. Before any selector effect, verify that revision's immutable object and exact plan/descriptor facts through the existing archive verifier. Public `Replay` resolves a reader only after the archived plan selects the selector path. Build that reader over the real coordinator store for the existing replay path (e.g. derive a `transitionreg.StoreReader` from the already-wired store's object interface), so legacy remains supported and selectors fail if evidence is missing. Require archive evidence by the recorded **plan**, using the archive ref carried by live Dispatch. Replay from the original request/result/effect bytes and archived interpreter/source; retain the staged budget and failure checks and keep replay independent of live state.
7. Update the three manifest entries and exact source scope writes and inline expectations together (both Delete positive rows). Align `episode.go` under its current table. Reuse the existing MCP/A2A projections and `allowedTools`. The host-awareness and stdio transport surface prose was prepared in D1. Attach all staged tests by their named public entry points. Modify only the exact D2 budget list and the four handoff arms below. Make D2 the single coherent commit.

### D2 cut witness handoff

| Verified on base | D2 replacement with retained fences |
|---|---|
| `TestPackageGrantCutCLIFence/actual-session-new` · `cmd/ailang-worldd/session_new_package_test.go:127–179` | `TestPackageGrantCutCLIFence/attended-worker-and-preset-fence`. Same valid request reaches the real `runSessionNew` review with the staged fixture TTY. Decline gives the exact abort class and leaves token/leaf/census/credential unchanged. Assent creates one matching durable reservation and 0600 token without token bytes on stdout or stderr. Same request with preset refuses before the TTY. Preserve ordinary reuse. |
| `TestPackageWorkerHydration/live-resolver-closed` · `host/authority/package_worker_hydration_test.go:91–108` | `TestPackageWorkerHydration/live-resolver-scoped`. Hydrate the same stored worker, exact grants and identities, one authenticated row read. Use the live entry on malformed/mixed credentials and missing/mismatched reservation, `DenialUnknown` and unchanged authority state. Preserve ordinary control and exact reservation read error. |
| `TestPackageGrantCutDescriptorFence/stored-selector` · `host/transitionreg/transitionreg_test.go:137–159` | `TestPackageGrantCutDescriptorFence/stored-selector-shape`. Exact stored selector decodes and binds beside the existing legacy bytes. Malformed ID/triple/alias/concrete variants refuse, returning no entries and no registry change. `TestPackageScopeDescriptorStaysInert/selector` becomes `/selector-shape`, preserving its concrete and trusted-ID arms. Assert from both public Validate/Decode and public snapshot reader where applicable. |
| `TestPackageGrantCutBrokerFence/lead-delete-selector` · `host/broker/package_scope_bind_test.go:14–54` | `TestPackageGrantCutBrokerFence/lead-delete-bound-only`. Selected lead Delete executes once through its existing worktree handler, original payload, one debit/intent. Retain positive legacy binding in a fresh fixture. Direct selector and concrete requests still refuse before child, intent and debit. `TestPackageScopeBindExactTriple/live_invocation` becomes `/bound-worker-and-direct-fence` with exact stored concrete provenance and existing direct-request refusal checks. |

Use the cut leg's exact subtest markers. Keep `TestPackageScopeIssuanceDisabled` and every remaining generic/wrong-triple/direct arm. Restore each individual old branch in a separate mutant to prove a partial activation cannot pass. All refusals assert the named class and the relevant before/after bytes, identity, census, cached policy/child state, ledger and journal. A typed admitted filesystem refusal changes only the prescribed single committed attempt, its effect debit and output evidence. It leaves the worktree and child count unchanged. A pre-admission refusal has no such attempted state.

### Public surface, archive and replay witnesses

- `TestPackageScopedBrokerSurfaces/mcp` makes an ordinary lead and two workers sharing the same episode. It checks sorted exact names and positive calls for Write/Edit/Delete, sibling Read, a hidden Read through #897 using the existing fixture profile, a fresh reserved leaf Write with absent `src/`, a final-link Delete veto with original link/sentinel, and an admitted sibling Write refusal with class/reason and one effect attempt. Use the broker's existing failure line/result refs to inspect exact `RequestRef`, unchanged public payload, selected scope, transformed remainder and budget. Read the actual stored rows. Child probe requires exact scope-relative target and no spawned summary or mutation on the sibling refusal.
- `/a2a` compares independent discovery and sends with the same task ID for the lead and both workers. Require distinct IDs/receipts, parallel submissions writing to disjoint scopes through the episode's existing serialization, separate debits, same-task reconciliation with unchanged journal/debit/tree, and a new credential for the same scope inheriting spend. Assert worker visibility for Write-only, Delete-only, expired mutation grants with live Read, and absence of mutation grants. Never rely on two case-aliased sibling names to represent workers.
- `/worker-process-fence` checks positive adjacent permitted calls and refused Check/Verify, CLI, Run, Exec, ExecLong start and zero-cost collect even with a valid-looking run ID. Require protocol refusal class, empty invocation/effect deltas and no spawn. Keep denial fixture source and cache unchanged. If testing MCP and A2A, each must exercise both its published names and actual route.
- `/replay` exercises three C10 forwardings independently. Send a selector call through the production projection/binder/store. Reuse the fixture's `serveWith` and a real capsule wrapper to advance the disposable registry to a valid alternate revision at plan entry after the projection captured H1. Preserve production resolver and binder and run the real interpreter. Compare the committed `recordV2.registryRef` to H1, the actual request/result hash and immutable descriptor evidence, proving it never substitutes H2. Zeroing `call.Request.Registry.Head` at `coordinator.go:388` must reject before any effect. Zeroing either the successful commit forwarding at `effectful.go:378` or the `planEffectInvocation(..., registryRef)` forwarding at :400 must be caught by the committed reference check. The original :334 no-effect branch cannot write a selector reference because `planRequirements` is derived from effects. In D2 it passes the zero ref explicitly and the no-effect public bad-args control asserts omission and zero debit. There is no independent nonzero-ref witness for that branch.
- **C11-2.** On the same daemon, before retirement, one cold live scoped MCP write triggers all seven overlay observers. Mark that interval with `println("S2D_LIVE_BEGIN")` and `println("S2D_LIVE_END")`. The observers are the actual credential resolver read, reservation census read, current transition head read, package preflight, scoped policy path, policy child execution boundary and worktree lookup. Assert live success, bytes, refs and child outcome in addition to the observers. Revoke the real scratch workers, rename/remove their worktree and advance the actual registry head. Mark the interval around both committed selector replays with `S2D_REPLAY_BEGIN`/`S2D_REPLAY_END`. Call the **daemon's** coordinator public `Replay` with `broker.OpenReplayBinder` against its real store, as in the existing exec-long replay fixture. No HTTP replay endpoint exists. Require byte-for-byte success and historical refusal output, typed one-unit historical accounting, no replay-time head reads (immutable archive reads are expected), credentials, preflight, policy, child or tree accesses, and no new head/receipt/spend or fixture changes. `probe-s2d.py` requires every live positive and rejects each replay observation. The scratch overlay adds only observers and uses no runtime activation control. The old unused Binder and disconnected credential-store trap are removed in D1b. A fixture-local negative control forces a genuine live call within the marked interval on a fresh fixture before retirement and must fail the monitor even if the replay bytes still agree.

### Exact gates and comparison commands

~~~sh
S="$HOME/.ailang/state/world-iter498/plan-scratch"
# BASE is an immutable clean checkout of 2f9d1b69c5c286248f9f853bc3c599fb8a6bf831.
# CURRENT is the reviewed checkpoint checkout. Export the inherited cache explicitly.
: "${BASE:?clean base checkout}" "${CURRENT:?checkpoint checkout}" "${GOCACHE:?inherited Go cache}"
export GOCACHE
# Controller after securely saving .snap/<checkpoint>, before any full Go or scanner leg.
test "$CURRENT" != "$BASE" && test -d "$CURRENT/.snap" && rm -rf -- "$CURRENT/.snap"
# On the clean base first, for pending legs select keys from the baseline table.
"$S/outside-s2d.sh" "$BASE" "$CURRENT" base rats sockets default-tmp floor trial pkg-publish pkg-daemon pkg-broker cli-package whole ci-unset ci-race-unset ci-real flake-port flake-net6
# Attended D2 current-tree gates.
S2D_PHASE=D2 "$S/outside-s2d.sh" "$BASE" "$CURRENT" current \
  prompt ail-write ail-edit ail-delete cut b9 bind authority physical ledger census census-scan rats \
  help prep comments law-inventory compile vet vet-linux fmt-D2 hot-reload-schedules
S2D_PHASE=D2 "$S/outside-s2d.sh" "$BASE" "$CURRENT" current \
  sockets probe-control default-tmp child-probe floor trial verify-ail build repo-vet \
  cli-package pkg-publish pkg-authority pkg-broker pkg-coordinator pkg-daemon pkg-transitionreg whole
S2D_PHASE=D2 "$S/outside-s2d.sh" "$BASE" "$CURRENT" current ci-unset ci-race-unset ci-real
~~~

The base command above gives the known sandbox-denied legs. Include any later PENDING-OUTSIDE key from the measured table. The executor fast lines and controller legs for D1/D1b appear in the checkpoint table. Run all owned mutants before accepting a current snapshot. Keep each `.command`, `.log`, `.result` and `.seconds` artifact. Run `fmt-D1/D1b/D2` on the exact incremental list and also bound `gofmt -l` over actual changed Go files (including new files). The base formatting finding for daemon.go is counted in D2. For every stated `-run` there must be a named PASS on its designated input and zero SKIP for the owned arm. Zero selected tests fails the instrument even if Go returned zero. Physical default-TMPDIR sweep must include newly added real-ancestor tests and run from the normal macOS environment inherited by the runner. Long/controller legs include all touched packages even if the named tests already passed.

For any red matching a named flake, compare the exact selectors on the same base/current under the same environment. The flake keys are `flake-receipt flake-bind flake-confirm flake-flow flake-delegate flake-notice flake-decide flake-port flake-net6 flake-finish-race`. Use `"$S/outside-s2d.sh" "$BASE" "$CURRENT" both "$key"`. A scoped regression reproduces alone on current and passes alone on base. An unrelated red stays visible with its output and classification. Keep `flake-net6` as the exact `raw-twice-proxy` leaf and `flake-finish-race` as a race run. Never signal unrelated or pre-existing processes.

### Mutants and failure mapping

Run each command from the approved checkpoint tree. The runner applies one scoped substitution in a disposable copy, requires named pristine PASS, the exact named rejection or mismatch, SHA-256 restoration and named restored PASS. Check each scope and expression against the actual incremental diff (against the audited S2c hunk for carried C10 and C11, and against D1/D1b for reused helpers). Scope ambiguity, unrelated red, timeout, compilation failure or skip requires an instrument correction or a reported finding. Refusal arms check unchanged state as specified in the scenarios. Sole-killer entries are predictions unless the historical C11 result is cited. Check peers using the matching package, projection and cut legs in the mutated copy before restoring and record any other killer by name with its actual result. Mutants run only against disposable state.

The observed dependency mutation adds a genuine worktree lookup inside D2's replay window. The Go replay test must still pass and the overlay check must reject it. For each of the seven observers, also remove its positive marker in a copy of the clean probe log and require `probe-s2d.py check` to refuse. Keep the clean log, mutated log and every counter evidence artifact. `PLAN-WRITE` runs the pinned AILANG module and the normal Go plan-law subtest against the same altered file. The latter must reject the restored literal Write as an undeclared triple (L3). Verify published source from its canonical bytes.

| Stage · ID | Exact mutation and test | Sole killer | Command |
|---|---|---|---|
| D1 · HELP-OUT | `cmd/ailang-worldd/session_new.go` within `const sessionNewHelp`: `private --out` → `--out`. **TestPackageWorkerHelp** · `private --out`. | yes | `python3 "$S/mutate-s2d.py" "$CURRENT" HELP-OUT` |
| D1 · GUIDANCE-INSTALLED | `cmd/ailang-worldd/hosts_awareness.go` within `use World MCP tools`: `worktree-relative` → `package-relative`. **TestPackageWorkerHostAwareness** · `installed guidance`. | yes | `python3 "$S/mutate-s2d.py" "$CURRENT" GUIDANCE-INSTALLED` |
| D1 · GUIDANCE-STDIO | `cmd/ailang-worldd/mcp_stdio.go` within `use World MCP tools`: `worktree-relative` → `package-relative`. **TestPackageWorkerHostAwareness** · `stdio guidance`. | yes | `python3 "$S/mutate-s2d.py" "$CURRENT" GUIDANCE-STDIO` |
| D1 · PRESET-ELIGIBILITY | `cmd/ailang-worldd/session_new_test.go` within `func TestSessionNewPresetEqualsDeclaredEffects`: `Scope: "worktree-file", Cost: 0` → `Scope: "worktree-file", Cost: 1`. **TestSessionNewPresetEqualsDeclaredEffects** · `lead selector eligibility`. | yes | `python3 "$S/mutate-s2d.py" "$CURRENT" PRESET-ELIGIBILITY` |
| D1 · ENUM-CLI | `cmd/ailang-worldd/mcpclient.go` within `func runTools`: `for _, t := range res.Tools {` → `for _, t := range res.Tools { if t.Name == "ailang-delete" { continue }`. **TestCLIAgainstSeToolsDaemon** · `default-grant CLI census`. | yes | `python3 "$S/mutate-s2d.py" "$CURRENT" ENUM-CLI` |
| D1 · DOC-FRAME | `docs/QUICKSTART.md`: `"name":"ailang-edit","arguments":{"path":"packages/san/src/example.ail"` → `"name":"ailang-edit","arguments":{"path":"src/example.ail"`. **TestPackageScopeActivationFixtures** · `worker payload frame`. Also **TestSeToolsQuickstartPayloadsVerbatim/worker**. | no, D2's Quickstart arm also kills | `python3 "$S/mutate-s2d.py" "$CURRENT" DOC-FRAME` |
| D1b · REPLAY-LEGACY | `host/coordinator/effectful.go` within `declared := planRequirements(recordedPlan)`: `if selector {` → `if selector \|\| archive != nil {`. **TestPackageScopedReplayLegacyPlan** · `committed legacy output`. | yes | `python3 "$S/mutate-s2d.py" "$CURRENT" REPLAY-LEGACY` |
| D1b · REPLAY-MULTI-RECORD | `host/coordinator/plan.go`: `len(declared) == 1` → `len(declared) >= 1`. **TestPackageScopedConcurrentBudgetReplay/multi-effect-plan** · `committed multi-effect record must omit registryRef`. | yes | `python3 "$S/mutate-s2d.py" "$CURRENT" REPLAY-MULTI-RECORD` |
| D1b · REPLAY-MULTI-RUN | `host/coordinator/effectful.go`: `if len(rec.Effects) != len(pl.Effects) {` → `if len(rec.Effects) != len(pl.Effects) \|\| len(rec.Effects) == 2 {`. **TestPackageScopedConcurrentBudgetReplay/multi-effect-plan** · `two-effect replay`. | yes | `python3 "$S/mutate-s2d.py" "$CURRENT" REPLAY-MULTI-RUN` |
| D1b · SHAPE-TRIPLE | `host/broker/confined.go`: `m.Declared[0] != (Requirement{Effect: effect, Scope: worktreeFileScope, Cost: 1})` → `false`. **TestPackageScopeDescriptorShape/declared-triple** · `declared-triple`. | no, bound shape and stored descriptor also cover | `python3 "$S/mutate-s2d.py" "$CURRENT" SHAPE-TRIPLE` |
| D1b · WORKER-SPEND | `host/coordinator/effectful.go`: `Scope: seeded[i].Scope` → `Scope: "worktree"`. **TestPackageA2ATaskScope/concrete-spend-seed** · `scope`. | no, D2 A2A concurrent budget also covers | `python3 "$S/mutate-s2d.py" "$CURRENT" WORKER-SPEND` |
| D2 · ENABLE-CLI | `cmd/ailang-worldd/session_new.go`: `err == nil && broker.IsReservedGrantScope(grant.Scope)` → `err == nil && broker.IsReservedGrantScope(grant.Scope) && false`. **TestPackageGrantCutCLIFence/attended-worker-and-preset-fence** · `attended worker`. | no, worker CLI-list mint may also cover | `python3 "$S/mutate-s2d.py" "$CURRENT" ENABLE-CLI` |
| D2 · ENABLE-TTY | `cmd/ailang-worldd/session_new_package.go`: `err != nil \|\| !isYes(answer)` → `err != nil \|\| (!isYes(answer) && false)`. **TestPackageGrantCutCLIFence/attended-worker-and-preset-fence** · `declined worker`. | no, TestAttendedPackageMintReuse also covers | `python3 "$S/mutate-s2d.py" "$CURRENT" ENABLE-TTY` |
| D2 · ENABLE-PRESET | `cmd/ailang-worldd/session_new_package.go`: `if preset != "" {` → `if preset != "" && false {`. **TestPackageGrantCutCLIFence/attended-worker-and-preset-fence** · `package worker grants require explicit`. | no, TestAttendedPackageMintReuse/preset-forbidden also covers | `python3 "$S/mutate-s2d.py" "$CURRENT" ENABLE-PRESET` |
| D2 · ENABLE-RESOLVE | `host/authority/resolver.go` within `func (r *resolver) ResolveContext`: `return hydratePackageWorker(ctx, st, row, grants)` → `if st != nil { return unknownSession(), nil }; return hydratePackageWorker(ctx, st, row, grants)`. **TestPackageWorkerHydration/live-resolver-scoped** · `worker binding`. | no, public worker HTTP and CLI also fail | `python3 "$S/mutate-s2d.py" "$CURRENT" ENABLE-RESOLVE` |
| D2 · ENABLE-RESERVATION | `host/authority/resolver.go`: `reservation.Scope == grants[index].Scope` → `(reservation.Scope == grants[index].Scope \|\| true)`. **TestPackageWorkerHydration/live-resolver-scoped** · `DenialUnknown`. | yes, live mismatch arm | `python3 "$S/mutate-s2d.py" "$CURRENT" ENABLE-RESERVATION` |
| D2 · ENABLE-DESCRIPTOR | `host/transitionreg/transitionreg.go`: `broker.IsReservedGrantScope(e.Scope) && (!staged \|\| e.Scope != "worktree-file")` → `broker.IsReservedGrantScope(e.Scope) && (!staged \|\| e.Scope != "worktree-file" \|\| true)`. **TestPackageGrantCutDescriptorFence/stored-selector-shape** · `exact selector`. | no, publisher, snapshot and protocol tests also fail | `python3 "$S/mutate-s2d.py" "$CURRENT" ENABLE-DESCRIPTOR` |
| D2 · ENABLE-DECODE | `host/transitionreg/codec.go` within `func DecodeRevision`: `if err := r.Validate(); err != nil { return Revision{}, err } reencoded, err := EncodeRevision(r) if err != nil { return Revision{}, err } if !bytes.Equal(canonical, reencoded) { return Revision{}, errors.New("revision is not canonical for its typed schema") } return r, nil` → `return r, nil`. **TestPackageGrantCutDescriptorFence/stored-selector-shape** · `stored selector refusal`. | no, malformed-revision tests can also kill | `python3 "$S/mutate-s2d.py" "$CURRENT" ENABLE-DECODE` |
| D2 · ENABLE-DISPATCH | `host/broker/confined.go`: `return b.requestFileSelector(ctx, req, payload)` → `return b.s.invoke(ctx, req, payload)`. **TestPackageGrantCutBrokerFence/lead-delete-bound-only** · `bound selector`. | no, worker and daemon tests also fail | `python3 "$S/mutate-s2d.py" "$CURRENT" ENABLE-DISPATCH` |
| D2 · ENABLE-DIRECT | `host/broker/broker.go`: `s.mode != Replay && IsReservedGrantScope(req.Scope)` → `s.mode != Replay && IsReservedGrantScope(req.Scope) && false`. **TestPackageScopeBindExactTriple/bound-worker-and-direct-fence** · `raw reserved`. | no, lead cut tests raw refusal too | `python3 "$S/mutate-s2d.py" "$CURRENT" ENABLE-DIRECT` |
| D2 · ENABLE-DAEMON | `host/daemon/daemon.go` within `func (d *Daemon) binder`: `if broker.IsReservedGrantScope(grant.Scope) {` → `if broker.IsReservedGrantScope(grant.Scope) && false {`. **TestPackageScopedBrokerSurfaces/mcp** · `scoped`. | no, A2A and replay setup also fail | `python3 "$S/mutate-s2d.py" "$CURRENT" ENABLE-DAEMON` |
| D2 · ENABLE-REPLAY | `host/coordinator/effectful.go`: `archive = c.archiveReader()` → `archive = nil`. **TestPackageScopedBrokerSurfaces/replay** · `selector replay`. | no, public replay coordinator rows also fail | `python3 "$S/mutate-s2d.py" "$CURRENT" ENABLE-REPLAY` |
| D2 · REF-CAPTURE | `host/coordinator/coordinator.go`: `d, grants, call.Request.Registry.Head)` → `d, grants, hashref.HashRef{})`. **TestPackageScopedBrokerSurfaces/replay** · `captured archive`. | no, public selector live calls can also fail | `python3 "$S/mutate-s2d.py" "$CURRENT" REF-CAPTURE` |
| D2 · REF-LIVE-HEAD | `host/coordinator/effectful.go` within `func (c *Coordinator) dispatchEffectful`: `reader := c.archiveReader()` → `reader := c.archiveReader() if objects, ok := c.cfg.Store.(transitionreg.ObjectStore); ok { registryRef, _, _ = objects.GetRegistryHead(ctx, store.TransitionRegistryV1); record.RegistryRef = registryRef.String() }`. **TestPackageScopedBrokerSurfaces/replay** · `captured archive`. | yes | `python3 "$S/mutate-s2d.py" "$CURRENT" REF-LIVE-HEAD` |
| D2 · REF-EFFECTFUL | `host/coordinator/effectful.go`: `pl.Canonical, registryRef, records, now, packet)` → `pl.Canonical, hashref.HashRef{}, records, now, packet)`. **TestPackageScopedBrokerSurfaces/replay** · `registryRef`. | yes | `python3 "$S/mutate-s2d.py" "$CURRENT" REF-EFFECTFUL` |
| D2 · REF-RECORD | `host/coordinator/effectful.go`: `records, now, registryRef)` → `records, now, hashref.HashRef{}) _ = registryRef`. **TestPackageScopedBrokerSurfaces/replay** · `registryRef`. | yes | `python3 "$S/mutate-s2d.py" "$CURRENT" REF-RECORD` |
| D2 · ENUM-ACCESS | `cmd/ailang-worldd/episode.go`: `"ailang-edit", broker.Requirement{Effect: broker.EffectWorkspaceWrite, Scope: "worktree-file"` → `"ailang-edit", broker.Requirement{Effect: broker.EffectWorkspaceWrite, Scope: "worktree"`. **TestEpisodeToolEffectsMatchTheManifest** · `ailang-edit`. | no, worker launch enumeration also covers | `python3 "$S/mutate-s2d.py" "$CURRENT" ENUM-ACCESS` |
| D2 · ENUM-PRESET-SELECTOR | `cmd/ailang-worldd/session_new.go` within `var sePresetGrants`: `Effect: broker.EffectWorkspaceWrite, Scope: "worktree"` → `Effect: broker.EffectWorkspaceWrite, Scope: "worktree-file"`. **TestSessionNewPresetEqualsDeclaredEffects** · `preset`. | no, ordinary session grants and episode tests also cover | `python3 "$S/mutate-s2d.py" "$CURRENT" ENUM-PRESET-SELECTOR` |
| D2 · ENUM-PRESET-CONCRETE | `cmd/ailang-worldd/session_new.go` within `var sePresetGrants`: `Effect: broker.EffectWorkspaceWrite, Scope: "worktree"` → `Effect: broker.EffectWorkspaceWrite, Scope: "package:packages/san"`. **TestSessionNewPresetEqualsDeclaredEffects** · `preset`. | no, ordinary session grants and episode tests also cover | `python3 "$S/mutate-s2d.py" "$CURRENT" ENUM-PRESET-CONCRETE` |
| D2 · ENUM-PUBLISH | `packages/se-tools/transitions.json` within `"id": "ailang-delete"`: `"effect": "Workspace.Delete", "scope": "worktree-file"` → `"effect": "Workspace.Delete", "scope": "worktree"`. **TestSeToolsManifestPublishes** · `publish`. | no, descriptor and plan-law census also cover | `python3 "$S/mutate-s2d.py" "$CURRENT" ENUM-PUBLISH` |
| D2 · ENUM-MCP | `host/projection/mcp.go` within `func (a mcpAdapter) Tools`: `return tools, nil` → `for i, tool := range tools { if tool.Name == "ailang-delete" { tools = append(tools[:i], tools[i+1:]...); break } } return tools, nil`. **TestPackageScopedBrokerSurfaces/mcp** · `worker MCP tools`. | no, existing MCP and CLI exact lists also fail | `python3 "$S/mutate-s2d.py" "$CURRENT" ENUM-MCP` |
| D2 · ENUM-A2A | `host/projection/projection.go` within `func (h *Handler) AgentCard`: `for _, d := range allowed {` → `for _, d := range allowed { if d.ID == "ailang-delete" { continue }`. **TestPackageScopedBrokerSurfaces/a2a** · `worker A2A skills`. | no, existing full discovery may also fail | `python3 "$S/mutate-s2d.py" "$CURRENT" ENUM-A2A` |
| D2 · ENUM-COLLECT | `host/broker/decide.go`: `func Allows(snap CapabilitySnapshot, req Requirement) Decision {` → `func Allows(snap CapabilitySnapshot, req Requirement) Decision { if req.Effect == EffectWorkspaceExecLong && req.Scope == "worktree" && req.Cost == 0 { for _, grant := range snap.grants { if IsReservedGrantScope(grant.Scope) && grant.Effect == EffectWorkspaceWrite { return Decision{Allowed: true} } } }`. **TestPackageScopedBrokerSurfaces/worker-process-fence** · `process tools`. | no, exact worker list also covers | `python3 "$S/mutate-s2d.py" "$CURRENT" ENUM-COLLECT` |
| D2 · HIDDEN-READ | `host/daemon/workspace.go`: `DenyRead: denyRead` → `DenyRead: nil`. **TestPackageScopedBrokerSurfaces/mcp** · `hidden sibling`. | no, existing deny_read integration may also cover | `python3 "$S/mutate-s2d.py" "$CURRENT" HIDDEN-READ` |
| D2 · WRITE-SUFFIX | `host/broker/package_scope_preflight.go`: `os.IsNotExist(err) && (final \|\| op == "write")` → `os.IsNotExist(err) && final`. **TestPackageScopedBrokerSurfaces/mcp** · `first scoped write`. | no, existing pinned broker fixture kills | `python3 "$S/mutate-s2d.py" "$CURRENT" WRITE-SUFFIX` |
| D2 · FINAL-LINK | `host/broker/package_scope_preflight.go`: `case info.Mode()&os.ModeSymlink != 0:` → `case info.Mode()&os.ModeSymlink != 0 && !final:`. **TestPackageScopedBrokerSurfaces/mcp** · `symlink`. | no, staged fixture and reasons also cover | `python3 "$S/mutate-s2d.py" "$CURRENT" FINAL-LINK` |
| D2 · SIBLING-FRAME | `host/broker/package_scope_tool.go`: `json.Marshal(remainder)` → `json.Marshal(in.requestPath)`. **TestPackageScopedBrokerSurfaces/mcp** · `first scoped write`. | no, Quickstart and broker fixture also cover | `python3 "$S/mutate-s2d.py" "$CURRENT" SIBLING-FRAME` |
| D2 · REPLAY-PROBE | `host/daemon/package_scope_surfaces_test.go`: `println("S2D_REPLAY_BEGIN")` → `println("S2D_REPLAY_BEGIN") r.d.workspace.episodeRoot("ep1")`. **TestPackageScopedBrokerSurfaces/replay** · `REPLAY LIVE DEPENDENCY: TREE`. | yes | `python3 "$S/mutate-s2d.py" "$CURRENT" REPLAY-PROBE` |
| D2 · PLAN-WRITE | `packages/se-tools/se_tools/write.ail`: `kv("scope", js("worktree-file"))` → `kv("scope", js("worktree"))`. **se_tools/write.ail/main_test_1** · `main_test_1`. Also **TestSeToolsPlansAdmittedByPlanLaw/ailang-write**. | no, plan-law test and corresponding live operation also fail | `python3 "$S/mutate-s2d.py" "$CURRENT" PLAN-WRITE` |
| D2 · PLAN-EDIT | `packages/se-tools/se_tools/edit.ail`: `kv("scope", js("worktree-file"))` → `kv("scope", js("worktree"))`. **se_tools/edit.ail/main_test_1** · `main_test_1`. | no, plan-law test and corresponding live operation also fail | `python3 "$S/mutate-s2d.py" "$CURRENT" PLAN-EDIT` |
| D2 · PLAN-DELETE | `packages/se-tools/se_tools/delete.ail`: `kv("scope", js("worktree-file"))` → `kv("scope", js("worktree"))`. **se_tools/delete.ail/main_test_1** · `main_test_1`. | no, plan-law test and corresponding live operation also fail | `python3 "$S/mutate-s2d.py" "$CURRENT" PLAN-DELETE` |


The attended worker follow-ups run after the public switch. D1 already covers both mutations with its staged or lead controls.

~~~sh
python3 "$S/mutate-s2d.py" "$CURRENT" ENUM-CLI --worker
python3 "$S/mutate-s2d.py" "$CURRENT" DOC-FRAME --worker
~~~

For C10 zero-effect, send the same malformed-argument call from the public worker fixture and compare its stored record without a `registryRef` field or effect debit. The omitted former forwarding at `effectful.go:334` was equivalent on reachable data. `REF-CAPTURE`, `REF-LIVE-HEAD`, `REF-EFFECTFUL`, `REF-RECORD`, `ENABLE-REPLAY` and `REPLAY-PROBE` are separate runs with their own clean/restored logs.

### Post-merge candidate, attended upgrade and descriptor publication

Use a separate clean clone on the service machine. Provide the locally reviewed full merged commit and confirmed canonical remote. Use the pin installed on that machine, as verified in `pins/ailang-releases.json`. The controller has already accepted every sandbox-denied baseline and current leg. There is no deployment step in D1, D1b or D2.

~~~bash
set -euo pipefail
export PATH="/opt/homebrew/bin:$PATH"
S="$HOME/.ailang/state/world-iter498/plan-scratch"
: "${D2_MERGE:?full reviewed merged revision}" "${GOCACHE:?inherited Go cache}"
export GOCACHE
unset GOFLAGS
ROLLOUT=$(mktemp -d "$S/rollout.XXXXXX")
python3 "$S/bounded.py" 900 git clone https://github.com/sunholo-data/ailang-world.git "$ROLLOUT/repo"
REPO="$ROLLOUT/repo"
git -C "$REPO" checkout --detach "$D2_MERGE"
test "$(git -C "$REPO" rev-parse HEAD)" = "$D2_MERGE"
test -z "$(git -C "$REPO" status --porcelain --untracked-files=all)"
cd "$REPO"
export AILANG_BIN="$HOME/.pinned-ailang/v1.0.0-rc.5/ailang"
export WORLD_PKG_AILANG_BIN="$AILANG_BIN" WORLD_TOOL_AILANG_BIN="$AILANG_BIN"
export AILANG_STATE_DIR="$ROLLOUT/state" AILANG_CACHE_DIR="$ROLLOUT/cache"
mkdir "$AILANG_STATE_DIR" "$AILANG_CACHE_DIR"
python3 "$S/bounded.py" 190 go build -buildvcs=true -o "$ROLLOUT/ailang-worldd" ./cmd/ailang-worldd
python3 "$S/bounded.py" 190 go build -buildvcs=true -o "$ROLLOUT/world-publish" ./cmd/world-publish
test -z "$(git status --porcelain --untracked-files=all)"
CANDIDATE="$ROLLOUT/ailang-worldd"
D2_SHA="sha256:$(shasum -a 256 "$CANDIDATE" | awk '{print $1}')"
python3 "$S/bounded.py" 30 "$CANDIDATE" version --json | tee "$ROLLOUT/candidate-version.json"
jq -e --arg rev "$D2_MERGE" --arg sha "$D2_SHA" \
  '.build.vcs_revision == $rev and .build.vcs_modified != true and .build.executable_sha256 == $sha and .credentials_schema == 12' \
  "$ROLLOUT/candidate-version.json"
INSTALLED="$HOME/.ailang-world/bin/ailang-worldd"
python3 "$S/bounded.py" 30 "$INSTALLED" service status --json | tee "$ROLLOUT/before-status.json"
WORLD_DB=$(jq -er '.service.store' "$ROLLOUT/before-status.json")
WORLD_ADDR=$(jq -er '.service.address' "$ROLLOUT/before-status.json")
case "$WORLD_ADDR" in http://*|https://*) ;; *) WORLD_ADDR="http://$WORLD_ADDR" ;; esac
REGISTRY="$WORLD_ADDR/v1/registry/world/transition-registry/v1"
PREVIOUS_HTTP=$(curl -sS --max-time 10 -o "$ROLLOUT/registry-before.json" -w '%{http_code}' "$REGISTRY")
case "$PREVIOUS_HTTP" in
  200) jq -er .head "$ROLLOUT/registry-before.json" ;;
  404) printf '%s\n' 'transition registry head absent' ;;
  *) printf 'registry baseline HTTP %s\n' "$PREVIOUS_HTTP" >&2; exit 1 ;;
esac
jq -e '[.[] | select(.id == "ailang-write" or .id == "ailang-edit" or .id == "ailang-delete")] |
       select(length == 3 and all(.[]; .access.scope == "worktree-file" and
       (.declaredEffects | length) == 1 and .declaredEffects[0].scope == "worktree-file"))' \
  packages/se-tools/transitions.json >"$ROLLOUT/descriptors.json"
~~~

Inspect the reviewed commit, both binary identities, current store/revision, active episodes and the v12 recovery floor with Mark. Run the requested operation in the visible operator tab on the World host. Read the workspace ID returned by Herdr, use it verbatim, and show Mark the tab number and review. For fallback the exact terminal command is `"$INSTALLED" service upgrade --binary "$CANDIDATE"` from `$REPO`. Enter `y` only after Mark reviews. Let active-session refusals stand until the operator resolves them. Use the existing service recovery protocol for a rollback. A v11 binary cannot reopen a migrated v12 credential store. After any selector turns commit, recovery must preserve a selector-aware reader and a compatible active descriptor revision. Keep both verified builds and recorded revision refs available.

~~~bash
python3 "$S/bounded.py" 30 herdr workspace list
: "${WORKSPACE_ID:?ailang-world workspace ID from Herdr}"
TAB=$(python3 "$S/bounded.py" 30 herdr tab create --workspace "$WORKSPACE_ID" --cwd "$REPO" --label "Deploy World S2d" --focus)
printf '%s\n' "$TAB"
PANE=$(printf '%s\n' "$TAB" | jq -er '.root_pane.pane_id')
python3 "$S/bounded.py" 30 herdr pane run "$PANE" "$INSTALLED" service upgrade --binary "$CANDIDATE"
python3 "$S/bounded.py" 30 herdr pane read "$PANE" --source recent-unwrapped --lines 12
# Operator answers y in the visible pane. Repeat pane read until completed, cancelled or rolled back.
python3 "$S/bounded.py" 30 "$INSTALLED" service status --json | tee "$ROLLOUT/upgraded-status.json"
jq -e --arg sha "$D2_SHA" '.state == "serving" and .health.build.executable_sha256 == $sha and .service.binary_sha256 == $sha' \
  "$ROLLOUT/upgraded-status.json"
~~~

Only after the verified daemon has served the candidate, publish the three matching descriptors in **one local registry revision**. The installed writer must be stopped before publication. These commands are separate operator approvals. Use the same visible tab for each command, read the pane, wait for the operator and verify completion before advancing. If Herdr is unavailable, the operator runs the fallback commands below directly from `$REPO`. The stop may prompt `y`, the publisher asks for its exact typed phrase (normally `publish 3 transitions to <actual store>`), and start may prompt if it detects an edited plist. Send any passkey link the service actually presents.

~~~bash
python3 "$S/bounded.py" 30 herdr pane run "$PANE" "$INSTALLED" service stop
python3 "$S/bounded.py" 30 herdr pane read "$PANE" --source recent-unwrapped --lines 12
# After the attended stop succeeds:
python3 "$S/bounded.py" 30 herdr pane run "$PANE" "$ROLLOUT/world-publish" transitions \
  --store "$WORLD_DB" --manifest "$ROLLOUT/descriptors.json" --ailang-bin "$AILANG_BIN"
python3 "$S/bounded.py" 30 herdr pane read "$PANE" --source recent-unwrapped --lines 12
# After the operator supplies the exact phrase, record its printed revision and head.
# On failure examine the publisher result and writer state before a retry. Start the compatible
# service with the prior registry if the publish was cancelled or failed before committing.
python3 "$S/bounded.py" 30 herdr pane run "$PANE" "$INSTALLED" service start
python3 "$S/bounded.py" 30 herdr pane read "$PANE" --source recent-unwrapped --lines 12
python3 "$S/bounded.py" 30 "$INSTALLED" service status --json | tee "$ROLLOUT/final-status.json"
jq -e --arg sha "$D2_SHA" '.state == "serving" and .health.build.executable_sha256 == $sha and .service.binary_sha256 == $sha' \
  "$ROLLOUT/final-status.json"
HEAD_REF=$(curl -fsS --max-time 10 "$REGISTRY" | jq -er .head)
: "${PUBLISHED_HEAD:?sha256 ref printed by the attended publisher}"
test "$HEAD_REF" = "$PUBLISHED_HEAD"
curl -fsS --max-time 10 "$WORLD_ADDR/v1/objects/$HEAD_REF?payload=true" |
  jq -er .payload | base64 -D >"$ROLLOUT/live-revision.json"
test "sha256:$(shasum -a 256 "$ROLLOUT/live-revision.json" | awk '{print $1}')" = "$HEAD_REF"
jq -e '[.entries[] | select(.id == "ailang-write" or .id == "ailang-edit" or .id == "ailang-delete")] |
       select(length == 3 and all(.[]; .access.scope == "worktree-file" and
       .declaredEffects[0].scope == "worktree-file")) | .[] | [.id, .transitionFn] | @tsv' -r \
  "$ROLLOUT/live-revision.json" >"$ROLLOUT/live-source-refs.tsv"
while IFS=$'\t' read -r tool ref; do
  module="${tool#ailang-}"
  test -n "$ref"
  python3 "$S/verify-published-s2d.py" "$REPO/packages/se-tools/se_tools/$module.ail" "$ref"
done <"$ROLLOUT/live-source-refs.tsv"
test "$(wc -l <"$ROLLOUT/live-source-refs.tsv" | tr -d '[:space:]')" = 3
python3 "$S/bounded.py" 30 open "$WORLD_ADDR/surface/repos"
~~~

Direct terminal fallback, with the same operator review at each step:

~~~bash
cd "$REPO"
"$INSTALLED" service stop
"$ROLLOUT/world-publish" transitions --store "$WORLD_DB" \
  --manifest "$ROLLOUT/descriptors.json" --ailang-bin "$AILANG_BIN"
"$INSTALLED" service start
~~~

The pre-publish observation records either the previous head or an explicit 404. If a valid alternate deployment is already present, stop at the reviewed comparison before overwriting an unexpected revision. For non-macOS attended verification replace `base64 -D` and `open` with the platform equivalents. CI does not touch any installed path.

### PLE operator path · per-lane write prefixes on one checkout

After installed digest and registry ref match, choose the existing linked episode and the lane's own disjoint canonical package path. Carry explicit budgets/TTL and separate Read. Create the private output directory at attended operator discretion or reuse an existing 0700 directory. Repeat the command with a distinct output file for every credential. Mark reviews and enters `y` in the TTY for each operation. Omit the Delete argument for lanes that only need Write.

~~~bash
: "${PLE_EPISODE:?existing linked episode}" "${PLE_SCOPE:?canonical directory, e.g. packages/san}" "${PLE_TOKEN_FILE:?distinct path in existing private directory}"
"$INSTALLED" session new "$PLE_EPISODE" --db "$WORLD_DB" \
  --credentials-db "$(jq -er '.service.credentials' "$ROLLOUT/final-status.json")" \
  --workspace-root "$(jq -er '.service.workspace' "$ROLLOUT/final-status.json")" \
  --grant Workspace.Read=worktree:50 --grant "Workspace.Write=package:$PLE_SCOPE:20" \
  --grant "Workspace.Delete=package:$PLE_SCOPE:5" --ttl 3600 --out "$PLE_TOKEN_FILE"
python3 "$S/bounded.py" 30 "$INSTALLED" --addr "$WORLD_ADDR" tools list --session "$PLE_TOKEN_FILE"
~~~

The PLE external harness runs from outside the checkout, holds each credential separately, and uses the returned World MCP tools with **worktree-relative** paths such as `packages/san/src/example.ail`. The daemon's effective module root must be the worktree. Keep independent native writes outside the worker harness when enforcing this authority. Read may span siblings when granted and permitted by the exec profile. A lead using an ordinary worktree grant retains its own authority. [Quickstart](../../docs/QUICKSTART.md) · [Presets](../../docs/presets.md).

## Measured base gates

Each line gives the command via its key. The runner writes the exact expanded command beside the log. `ail-<module>-<verb>` rows run under `ail-<module>`. Use the same command with `both` to compare with a snapshot. All counts are markers emitted in that run, including subtests. Non-test gates use zero counts, and sandbox-red counts are diagnostic only.

~~~sh
"$S/outside-s2d.sh" "$BASE" "$CURRENT" base <gate-key>
~~~

| Gate | rc / PASS / SKIP | Base classification and evidence |
|---|---:|---|
| `cut` | 0 / 50 / 0 | **MEASURED** · 39 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.rXXEgC/base/cut.log) |
| `b9` | 0 / 52 / 0 | **MEASURED** · 14 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.rXXEgC/base/b9.log) |
| `census` | 0 / 28 / 0 | **MEASURED** · 61 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.Hd9KPE/base/census.log) |
| `census-scan` | 0 / 1 / 0 | **MEASURED** · 1 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.rXXEgC/base/census-scan.log) |
| `help` | 0 / 0 / 0 | **MEASURED** · 3 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.rXXEgC/base/help.log) |
| `prep` | 0 / 10 / 0 | **MEASURED** · 9 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.rXXEgC/base/prep.log) |
| `compile` | 0 / 0 / 0 | **MEASURED** · 6 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.rXXEgC/base/compile.log) |
| `vet` | 0 / 0 / 0 | **MEASURED** · 1 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.rXXEgC/base/vet.log) |
| `vet-linux` | 0 / 0 / 0 | **MEASURED** · 10 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.rXXEgC/base/vet-linux.log) |
| `fmt-D1` | 0 / 0 / 0 | **MEASURED** · 1 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.841v0S/base/fmt-D1.log) |
| `comments` | 0 / 0 / 0 | **MEASURED** · 1 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.rXXEgC/base/comments.log) |
| `law-inventory` | 0 / 0 / 0 | **MEASURED** · 0 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.rXXEgC/base/law-inventory.log) |
| `bind` | 0 / 53 / 0 | **MEASURED** · 2 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.rXXEgC/base/bind.log) |
| `authority` | 0 / 40 / 0 | **MEASURED** · 3 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.rXXEgC/base/authority.log) |
| `ledger` | 0 / 44 / 0 | **MEASURED** · 18 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.rXXEgC/base/ledger.log) |
| `fmt-D1b` | 0 / 0 / 0 | **MEASURED** · 0 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.841v0S/base/fmt-D1b.log) |
| `prompt` | 0 / 0 / 0 | **MEASURED** · 0 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.rXXEgC/base/prompt.log) |
| `physical` | 0 / 112 / 0 | **MEASURED** · 7 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.rXXEgC/base/physical.log) |
| `rats` | 1 / 41 / 0 | **PENDING-OUTSIDE** · 98 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.Hd9KPE/base/rats.log) · UNINFORMATIVE UNDER SANDBOX. `"$S/outside-s2d.sh" "$BASE" "$CURRENT" base rats` |
| `fmt-D2` | 1 / 0 / 0 | **RED AT BASE** · 1 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.841v0S/base/fmt-D2.log) · `host/daemon/daemon.go` |
| `hot-reload-schedules` | 0 / 14 / 0 | **MEASURED** · 2 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.rXXEgC/base/hot-reload-schedules.log) |
| `sockets` | 1 / 3 / 0 | **PENDING-OUTSIDE** · 40 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.qkkSID/base/sockets.log) · UNINFORMATIVE UNDER SANDBOX. `"$S/outside-s2d.sh" "$BASE" "$CURRENT" base sockets` |
| `default-tmp` | 1 / 128 / 0 | **PENDING-OUTSIDE** · 16 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.qkkSID/base/default-tmp.log) · UNINFORMATIVE UNDER SANDBOX. `"$S/outside-s2d.sh" "$BASE" "$CURRENT" base default-tmp` |
| `cli-package` | 1 / 28 / 3 | **PENDING-OUTSIDE** · 5 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.qkkSID/base/cli-package.log) · UNINFORMATIVE UNDER SANDBOX. `"$S/outside-s2d.sh" "$BASE" "$CURRENT" base cli-package` |
| `pkg-daemon` | 1 / 19 / 0 | **PENDING-OUTSIDE** · 10 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.qkkSID/base/pkg-daemon.log) · UNINFORMATIVE UNDER SANDBOX. `"$S/outside-s2d.sh" "$BASE" "$CURRENT" base pkg-daemon` |
| `floor` | 1 / 172 / 5 | **PENDING-OUTSIDE** · 15 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.qkkSID/base/floor.log) · UNINFORMATIVE UNDER SANDBOX. `"$S/outside-s2d.sh" "$BASE" "$CURRENT" base floor` |
| `trial` | 1 / 51 / 0 | **PENDING-OUTSIDE** · 28 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.qkkSID/base/trial.log) · UNINFORMATIVE UNDER SANDBOX. `"$S/outside-s2d.sh" "$BASE" "$CURRENT" base trial` |
| `probe-control` | 0 / 2 / 0 | **MEASURED** · 4 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.Hd9KPE/base/probe-control.log) |
| `pkg-coordinator` | 0 / 369 / 0 | **MEASURED** · 84 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.qkkSID/base/pkg-coordinator.log) |
| `pkg-broker` | 1 / 848 / 10 | **PENDING-OUTSIDE** · 250 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.qkkSID/base/pkg-broker.log) · UNINFORMATIVE UNDER SANDBOX. `"$S/outside-s2d.sh" "$BASE" "$CURRENT" base pkg-broker` |
| `pkg-transitionreg` | 0 / 128 / 0 | **MEASURED** · 8 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.qkkSID/base/pkg-transitionreg.log) |
| `child-probe` | 0 / 1 / 0 | **MEASURED** · 0 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.rXXEgC/base/child-probe.log) |
| `verify-ail` | 0 / 0 / 0 | **MEASURED** · 71 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.qkkSID/base/verify-ail.log) |
| `build` | 0 / 0 / 0 | **MEASURED** · 5 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.qkkSID/base/build.log) |
| `repo-vet` | 0 / 0 / 0 | **MEASURED** · 6 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.qkkSID/base/repo-vet.log) |
| `pkg-publish` | 1 / 95 / 1 | **PENDING-OUTSIDE** · 48 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.qkkSID/base/pkg-publish.log) · UNINFORMATIVE UNDER SANDBOX. `"$S/outside-s2d.sh" "$BASE" "$CURRENT" base pkg-publish` |
| `pkg-authority` | 0 / 247 / 0 | **MEASURED** · 4 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.qkkSID/base/pkg-authority.log) |
| `whole` | 1 / 3613 / 22 | **PENDING-OUTSIDE** · 605 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.qkkSID/base/whole.log) · UNINFORMATIVE UNDER SANDBOX. `"$S/outside-s2d.sh" "$BASE" "$CURRENT" base whole` |
| `ci-unset` | 1 / 4656 / 40 | **PENDING-OUTSIDE** · 490 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.tOelN9/base/ci-unset.log) · UNINFORMATIVE UNDER SANDBOX. `"$S/outside-s2d.sh" "$BASE" "$CURRENT" base ci-unset` |
| `ci-race-unset` | — / — / — | PENDING-OUTSIDE. PENDING — controller to measure: `"$S/outside-s2d.sh" "$BASE" "$CURRENT" base ci-race-unset` |
| `ci-real` | — / — / — | PENDING-OUTSIDE. PENDING — controller to measure: `"$S/outside-s2d.sh" "$BASE" "$CURRENT" base ci-real` |
| `flake-receipt` | 0 / 5 / 0 | **MEASURED** · 29 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.tOelN9/base/flake-receipt.log) |
| `flake-bind` | 0 / 3 / 0 | **MEASURED** · 4 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.tOelN9/base/flake-bind.log) |
| `flake-confirm` | 0 / 1 / 0 | **MEASURED** · 7 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.tOelN9/base/flake-confirm.log) |
| `flake-flow` | 0 / 3 / 0 | **MEASURED** · 20 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.tOelN9/base/flake-flow.log) |
| `flake-delegate` | 0 / 1 / 0 | **MEASURED** · 68 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.tOelN9/base/flake-delegate.log) |
| `flake-notice` | 0 / 1 / 0 | **MEASURED** · 175 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.tOelN9/base/flake-notice.log) |
| `flake-decide` | 0 / 1 / 0 | **MEASURED** · 3 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.tOelN9/base/flake-decide.log) |
| `flake-port` | 1 / 0 / 0 | **PENDING-OUTSIDE** · 4 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.tOelN9/base/flake-port.log) · UNINFORMATIVE UNDER SANDBOX. `"$S/outside-s2d.sh" "$BASE" "$CURRENT" base flake-port` |
| `flake-net6` | 1 / 0 / 0 | **PENDING-OUTSIDE** · 3 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.tOelN9/base/flake-net6.log) · UNINFORMATIVE UNDER SANDBOX. `"$S/outside-s2d.sh" "$BASE" "$CURRENT" base flake-net6` |
| `flake-finish-race` | 0 / 1 / 0 | **MEASURED** · 23 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.tOelN9/base/flake-finish-race.log) |
| `ail-write-check` | 0 / 0 / 0 | **MEASURED** · 0 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.rXXEgC/base/ail-write-check.log) |
| `ail-write-verify` | 0 / 0 / 0 | **MEASURED** · 0 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.rXXEgC/base/ail-write-verify.log) |
| `ail-write-test` | 0 / 36 / 0 | **MEASURED** · 1 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.rXXEgC/base/ail-write-test.log) |
| `ail-edit-check` | 0 / 0 / 0 | **MEASURED** · 0 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.rXXEgC/base/ail-edit-check.log) |
| `ail-edit-verify` | 0 / 0 / 0 | **MEASURED** · 0 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.rXXEgC/base/ail-edit-verify.log) |
| `ail-edit-test` | 0 / 37 / 0 | **MEASURED** · 0 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.rXXEgC/base/ail-edit-test.log) |
| `ail-delete-check` | 0 / 0 / 0 | **MEASURED** · 1 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.rXXEgC/base/ail-delete-check.log) |
| `ail-delete-verify` | 0 / 0 / 0 | **MEASURED** · 0 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.rXXEgC/base/ail-delete-verify.log) |
| `ail-delete-test` | 0 / 41 / 0 | **MEASURED** · 0 s · [log](/Users/voightkampff/.ailang/state/world-iter498/plan-scratch/gates.rXXEgC/base/ail-delete-test.log) |

Runner SHA-256 `ad351c0bd9fdecd67467722358a4959f466f271a98d54c3d9774365aba514b7d`. Copied `outside.sh` SHA-256 `b2279ca60cb445066be6dbc2781dadf603911dcffd7197b6499009474604531f` and `bounded.py` SHA-256 `63656c4d030d3cf61d80e2eef4e9c46f78ccfe2f61cbaf823354c79b19654d70` verified. The runner pins this HEAD, exports the inherited writable GOCACHE, sets all three rc.5 role variables, clears GOFLAGS, uses Bash 3.2 and fails on empty tests or paths. It unsets only the tool role for CI normal/race parity and preserves default TMPDIR. Long legs run under the copied process-group bounded tool. C1/C8 preserve 600 s for CLI, 420 s for broker, 900 s whole. New package controller legs provisionally use the same 900 s whole envelope. The sandbox daemon timing is only a lower bound. Capture the unobstructed whole-daemon time and adjust the package limit from that reading before D1. Retain the prior notice 180 s bound and elapsed numbers for focused arms.

The outside controller reruns the exact base command of every PENDING-OUTSIDE line before executing a checkpoint, then compares pending current lines before accepting it. Baseline logs are based on unchanged implementation files at the pinned HEAD. The two untracked S2d plan artifacts were permitted by the base clean check. A current-only new subtest absent from base has its predecessor or staged positive in the matching base gate. It needs an exact named PASS after implementation.


### Corrected premises and findings

- `D-WORLD-145` was marked open in S2c and the iteration-497 historical status. `world-mission.md:1125` and :1903–1904 now govern D1 and the attended D2 gate.
- The S2c outline's 19-name census is stale. `packages/se-tools/transitions.json`, `cliwalk_e2e_test.go:36–45` and `setools_package_test.go:269–270` pin 20 and the CLI default prints 13 (`cliwalk_e2e_test.go:218`). `verify_ail.sh:923–936` and the measured log pin 1,147 se-tools rows, versus 1,093 in S2c.
- `CLAUDE.md:23–27` and coding standards §S5 contain historical v0.64.1 prose. Current CI and release pins use rc.5. The base pin can compile, vet and test in the inherited writable GOCACHE. Listener and PTY denials are a separate question, reported below.
- `coordinator/effectful.go:334` cannot exercise nonzero selector provenance on a zero-effect plan. `plan.go:130` derives requirements from emitted effects. Cover zero reference omission and the two reachable effectful forwardings as documented. A no-effect refusal is outside the selector archive evidence case.
- `transitionreg/transitionreg.go:135,173,322,414` has two distinct validations and an archive raw-byte check. Reusing the staged validator only in one public decode path would leave PublishSet or the live stored snapshot fenced. Keep both public APIs and canonical legacy normalization.
- No production Go caller of `Coordinator.Replay` currently exists in `cmd/` or `host/`. Use the daemon's actual coordinator entry on real committed HTTP invocations rather than introducing a replay route. In the archived fixture scope, `package_scope_replay_test.go:89–105` currently never replays the multi-effect record and :107–124's Binder/credentials probes don't observe live replay. :19–23 checks a tool env var CI never sets for the coordinator. The replacement above preserves existing integrity evidence.
- D2 formatting includes `daemon.go:435–445` and the route alignment around :1234–1248. The base format result and bounded runner logs below are the authority on what was measured. Unknown or absent measurements remain explicit. No simulation of a live upgrade or installed descriptor publication was performed.

## Controller amendments (iteration 498, after judge round 1 — sonnet PASS 74/100, 0 blocking for D1)

The planner returned `PLAN_STATUS: PARTIAL`: its sandbox denied listeners, PTYs and real-binary children, so fifteen base legs were diagnostics only. The controller then ran those legs outside the sandbox on this plan's base `2f9d1b69` with the planner's runner `outside-s2d.sh` (sha256 `ad351c0b…, amended by E6 to 200aac47…`) and `bounded.py` (`63656c4d…`). The judge, Agent `sonnet`, scored the plan 74/100 with no blocker for D1, and attached three amendments to D1b and D2. The controller reproduced each finding before adopting it. These amendments bind the executor and override the text above where they differ.

- **E1 · Every D1b helper must run before the switch (judge A1, reproduced).** The public resolver still returns `unknownSession()` for a package worker: the staged `resolvePackageWorker` (`host/authority/resolver.go:143`) is reachable only from tests. The runner's `prep` leg for any non-base checkpoint (`outside-s2d.sh:140–141`) requires only D1's tests. So D1b's 126 lines of worker-scenario helpers in `host/daemon/package_scope_surfaces_test.go`, and its helper arms in `bind_test`, `transitionreg_test` and `episode_test`, would compile and never run until the attended D2. **Rule:** before D1b executes, every D1b helper is called by a named test that runs before the switch, through the existing staged seams (`resolvePackageWorker`, `ReplayFileSelector`, the staged registry), and asserts a positive observation. The controller adds those test names to the runner's D1b `prep` list and records the new runner hash first. A helper that cannot run before the switch is removed from D1b, and its lines are charged to D2 (or to E2's D1c). The attended D2 session must not inherit fixtures that have never run.
- **E2 · Stop rule at the cap and a pre-authorized D1c (judge A2).** D1b is planned at 247 of 250 lines and D2 at exactly 250, over 27 files, for a cumulative 727 of the 750 cap. The judge confirmed 155 of D2's 159 mechanical lines against `d2-mechanical.numstat`. The other ~95 witness lines are estimates, and `TestPackageMintCallerCensus` needs a new allowed-caller branch, not the planned 1/1 lines. **Rule:**
  - (a) Before accepting each snapshot, the controller prints the checkpoint's own numstat and the running sum of the checkpoints' own numstats (C10/C11 form; never `base..HEAD`).
  - (b) If D1b would pass 250, stop at the last green helper. The remainder runs as a test-only **D1c** (≤250, the same rules, all switches closed), and the sprint cap is re-baselined to the measured D1 + D1b + D1c + 250. That re-baseline is written as an amendment before D1c runs.
  - (c) D2 stays one commit. If the attended D2 would pass 250, the attended operator records the overrun in the D2 commit message and moves no switch out. The cap is a planning instrument, and splitting the switch is forbidden.
- **E3 · The attended packet gets a publish dry run (judge A3, partly reproduced).** `world-publish` takes exactly one of `--dry-run` or `--live` (`cmd/world-publish/fences.go:156–161`), and `PublishSet` merges incrementally (`host/transitionreg/publish_test.go:73` `TestPublishSetGenesisThenGrowth`). The packet never says the three-entry manifest merges into the existing head. **Rule:**
  - Before the real publication, run the packet's three-entry `world-publish` with `--dry-run` against a scratch copy of the store and record its output.
  - Assert that each manifest entry carries the transition-function source path the publisher reads when run from `$REPO`.
  - The packet states that publication merges into the current head.
  - **Correction to the judge:** its claim that no `version --json` emitter exists is false. `cmd/ailang-worldd/version.go:14–38` implements `ailang-worldd version [--json]`, and that JSON carries `build.vcs_revision`, `build.vcs_modified` and `build.executable_sha256` (`host/daemon/build.go:30–35`) and `credentials_schema` (`cmd/ailang-worldd/service_upgrade.go:28`). The packet's candidate-version check stands as written.
- **E4 · Outside base readings replace the sandbox diagnostics.** The "Measured base gates" table's PENDING-OUTSIDE rows are superseded by these controller readings on `2f9d1b69` (rc / PASS / SKIP, macOS default `TMPDIR`, isolated AILANG state per leg). The executor compares current snapshots against these, not against the sandbox numbers:
  | Leg | Outside reading on `2f9d1b69` (rc / PASS / SKIP) |
  |---|---|
  | `rats` | 0 / 71 / 0 |
  | `sockets` | 0 / 16 / 0 |
  | `default-tmp` | 0 / 161 / 0 |
  | `cli-package` | 0 / 2,381 / 48 |
  | `pkg-daemon` | 0 / 1,431 / 10 |
  | `floor` | 0 / 196 / 5 |
  | `trial` | 0 / 54 / 0 |
  | `pkg-broker` | 0 / 1,511 / 22 |
  | `pkg-publish` | 0 / 96 / 1 |
  | `flake-port` | 0 / 4 / 0 |
  | `flake-net6` | 0 / 2 / 0 |
  | `ci-real` | 0 / 5,494 / 80 (`real-ci-pass-s2d.py` check included) |
  | `ci-unset` | 0 / 9,342 / 172 |
  | `whole` | **1** / 6,553 / 62 — INSTRUMENT, see E6 |
  | `ci-race-unset` | not run to completion: the controller stopped it at its background-task ceiling. The base race reading is dev CI's `go race gate` job on `66a2c939` (= this base plus the charter-only PR #907), which succeeded. The next fire re-runs it with the E6 runner before D1. |

  Logs: `$S/gates.*/base/<leg>.log` (the newest `gates.*` directory from the 15:41 local run).

- **E5 · Non-blocking judge findings.**
  - (1) D1's PRESET-ELIGIBILITY and D2's REPLAY-PROBE mutate a test expectation or probe marker, not production code. They stay as instrument checks and are not counted as production mutants.
  - (2) D1's "conditional" help and guidance text is static prose naming the required release and an attended upgrade. It adds no runtime registry read, so there is no new context root. D1 introduces the "worktree-relative" phrase the GUIDANCE mutants anchor on.
  - (3) `scripts/verify_go.sh:12` still describes v0.64.1, although the check enforces rc.5. This is cosmetic and outside this row.
  - (4) The judge ran REPLAY-LEGACY (`if selector || archive != nil`) and REPLAY-MULTI-RECORD (`len(declared) == 1` → `>= 1`). Each reddened only its named arm, so C11-1's sole-killer form and C11-4's anchor are confirmed.
- **Execution split under D-WORLD-145 = A:** the loop may execute D1, and then D1b once E1 is applied. **D2 is executed only in an attended session**, from the "D2 attended execution packet" plus E2(c) and E3.
- **E6 · The runner's `whole` leg was its own red (controller finding).** `whole` ran `go test -count=1 -v` over twelve packages, with Go's default 10-minute per-binary timeout and default parallelism, inside a 900 s bound. On base `2f9d1b69` it returned rc 1:
  - `cmd/ailang-worldd` at 602 s and `host/daemon` at 600 s both ended in `panic: test timed out after 10m0s`.
  - `host/verifygate` failed only on the known flake `TestMissionConfigDefaultFlowIntegration`.
  - The same packages pass when run alone on the same tree: `cli-package` rc 0 with 2,381 PASS, `pkg-daemon` rc 0 with 1,431 PASS. `ci-unset` (`./...`) also passed, rc 0 with 9,342 PASS, immediately afterwards.

  The leg's timeout is shorter than the work, as in C1. It is not a code red. The runner's `whole` line is now `go test -timeout 35m -count=1 -p 2 -v $go_pkgs` with a 2,400 s bound. The planner's original runner is kept as `outside-s2d.sh.r1` (sha256 `ad351c0b…`), and the amended `outside-s2d.sh` is sha256 `200aac47…`. An executor or controller fire first checks that hash and stops if it differs. `whole`'s base reading under the amended line is measured by the next fire before D1.
- **E7 · Base re-pinned to `357c1940` for D1 (controller, iteration 499).** Nine commits (six non-merge) landed after this plan's base `2f9d1b69`, among them the attended PLE merges #911 (`f6e64cbb`, touching `cmd/ailang-worldd/session_new.go` outside `sessionNewHelp`) and #912 (`357c1940`). The runner hard-pins its base, so the controller copied the scratch directory to `$HOME/.ailang/state/world-iter499/run-scratch` and changed only line 4 to `base=357c19402dc5938ff506d1a4d46de1cd7fcf617a` (sha256 `2830daa32c156f67…`; the E6 runner `200aac47…` is otherwise unchanged). D1's base readings on `357c1940`: cut 50, b9 52, census 28, census-scan 1, prep 10, rats 71, sockets 16, default-tmp 161, `cli-package` 2,385/48 (the first run timed out at 600 s while the executor ran concurrently; the re-run alone passed), `pkg-daemon` 1,438/10, floor 196/5, trial 54; compile, vet, vet-linux, fmt-D1, comments and law-inventory rc 0. D1 landed at **250** lines (plan 230), so D1b (247) + D2 (250) leave the sprint at 747 of 750, and E2's stop rule binds D1b. The next checkpoint re-pins again if dev has moved, using the same one-line change, and records the new hash here.
- **E8 · D1b landed at 249 under the E2 stop rule; a test-only D1c carries the rest, and the sprint cap is re-baselined (controller, iteration 500).** E1 was applied before D1b ran. The runner was copied to `$HOME/.ailang/state/world-iter500/run-scratch` with the base re-pinned to `581c161b8367e02f713aa4455efbccdb345a108b` (E7's one-line change) and the non-base `prep` leg split: D1 keeps its six names, and D1b/D2 add `TestPackageScopeWorkerScenarioHelpers`, `TestCLIPackageWorkerRigStaged`, `TestPackageWorkerExpectedNameTables`, `TestPackageScopeStoredSelectorFixtures`, `TestPackageScopeBindFixtures` and `TestPackageScopedConcurrentBudgetReplay`, over `./host/broker` as well (sha256 `8ba755fc67d0b5e8…`). Outside the sandbox that `prep` leg was rc 0 with all twelve names PASS and none skipped. D1b's own numstat is +214/−35 = **249**, so D1 + D1b = **499**. The executor stopped at the last green helper. These planned D1b items did not fit and move to **D1c**:
  - the daemon's MCP and A2A worker scenario helpers on `newSeRigWith` (public routes, twins, archive/replay phase markers);
  - the sibling evidence through the live handler since #897: a normal sibling read and a hidden sibling refusal;
  - the reusable worker CLI tool-list rendering in `cliwalk_e2e_test.go`.

  **D1c rules:** test-only, ≤ 250, all switches closed, the same E1 discipline (name each pre-switch test and add it to the runner's `prep` list with a new runner hash before D1c runs), and the same snapshot and controller-leg contract as D1b. The sprint cap is re-baselined to **D1 250 + D1b 249 + D1c (measured) + D2 250**. D2 stays one attended commit (E2(c)).
- **E9 · C11-4's two-effect positive control is impossible under plan law L1, so REPLAY-MULTI-RUN leaves the D2 mutant table (executor finding, judge and controller reproduced, iteration 500).** `host/coordinator/effectplan.go` sets `maxPlanEffectsV1 = 1` and raises L1 for more than one effect, so real `Dispatch` cannot commit the legal selector-free two-effect receipt C11-4 asks for. D1b keeps the mixed archived record, which is committed through `commitEffectInvocation`, and runs the real replay on it. That replay returns the typed divergence at the archived-reference boundary, with no output and with head, receipts, spend and record unchanged. The positive peer is a legal one-effect selector-free receipt from real `Dispatch`, replayed byte-for-byte. Replay stops at the plan stage before the effect-count comparison, so the D1b mutant **REPLAY-MULTI-RUN** (`len(rec.Effects) != len(pl.Effects) || len(rec.Effects) == 2`) cannot be reached and survives (judge M8; controller re-run rc 0 with the mutant and rc 0 on the control). It is removed from the D2 mutant expectations. It is not a coverage gap while L1 holds. If L1 is ever relaxed, restore it with a real two-effect receipt. REPLAY-LEGACY and REPLAY-MULTI-RECORD still kill their named arms (judge M6/M7; controller re-ran M6: rc 1).
- **E10 · D1c landed at 250; the sprint cap is re-baselined to 999, and D2 inherits two obligations (controller, iteration 501).** E1 was applied before D1c ran. The runner was copied to `$HOME/.ailang/state/world-iter501/run-scratch` with the base re-pinned to `e9347c44a5ea7e7a3d3e4fd876072657db463299` (E7's one-line change), `fmt-D1c` added (with a D1c row in `milestones.json`), and three names added to the non-base `prep` leg (sha256 `23dcb4a9c3aca7d2…`): `TestPackageScopeWorkerRouteHelpers` and `TestPackageScopeSiblingReadEvidence` (`./host/daemon`) and `TestCLIPackageWorkerToolListRendering` (`./cmd/ailang-worldd`). A `git grep` found none of the three on origin/dev before the run. Outside the sandbox that `prep` leg was rc 0 with all fifteen required names PASS and none skipped. D1c's own numstat is +244/−6 = **250** over three `_test.go` files, so D1 + D1b + D1c = **749**, and the sprint cap is **D1 250 + D1b 249 + D1c 250 + D2 250 = 999**. No D1c item moved to D2. What D2 inherits:
  - **The phase markers are printed, not asserted.** `scopeLiveMCP` prints `S2D_LIVE_BEGIN`/`S2D_LIVE_END` and `replayScopeInvocations` prints `S2D_REPLAY_BEGIN`/`S2D_REPLAY_END` around the real coordinator replay. No D1c test reads them (judge M5: deleting all four survives). D2's probe overlay and REPLAY-PROBE mutant are what bind them; keep these exact strings.
  - **The CLI rendering helper is generic; the worker arm is D2's.** `cliRenderedToolNames` parses `tools list` for any session, and `TestCLIPackageWorkerToolListRendering` pins it only on the lead's 13 default names (judge M4/M4b: dropping a tool or the `required:` label in production `mcpclient.go` both redden it). It renders no worker session and compares nothing to the 21-name registry. D2's `TestCLIAgainstSeToolsDaemon/worker` needs its own worker rig and an independently enumerated worker list.
