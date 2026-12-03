# Row 272 — World-served skills S1 sprint plan

Iteration 478, planner codex:gpt-6.2-sol, queue row 272 `w-skill-grants`, sprint S1, design r2.

**Apply parent** `7dd62054f7a2ba420660c41c831058d577146f00` (detached). **Paired control** `90c7b40ab11a94c0d0107c3224b23b8331d1cbf0` (origin/dev). The two parents differ only in the design file. Read [design r2](w-skill-grants.md) §§3, 5, 7–10, 12–13 for the mechanism, threats, acceptance and quorum. Row 228 (`f8fb3ac1`) supplies the Go-native tool pattern. Row 287 supplies the real-binary CI job.

## Milestones

| Checkpoint | Increment | Incremental files |
|---|---:|---|
| M1 · Contracted se-tools laws and descriptors | +579/−2 | `packages/se-tools/se_tools/skill_list.ail`, `packages/se-tools/se_tools/skill_read.ail`, `packages/se-tools/transitions.json`, `scripts/verify_ail.sh` |
| M2 · Go corpus mediation and opt-in wiring | +1046/−14 | `cmd/ailang-worldd/doctor.go`, `cmd/ailang-worldd/main.go`, `cmd/ailang-worldd/service.go`, `cmd/ailang-worldd/skills_flags_test.go`, `host/broker/handlers_ailang.go`, `host/broker/skills_law_drift_test.go`, `host/broker/skills_read.go`, `host/broker/skills_read_test.go`, `host/daemon/daemon.go`, `host/daemon/skills_test.go`, `host/daemon/workspace.go` |
| M3 · Harness mirrors, exact censuses and runbook | +270/−72 | `.github/workflows/ci.yml`, `cmd/ailang-worldd/cliwalk_e2e_test.go`, `cmd/ailang-worldd/episode.go`, `cmd/ailang-worldd/episode_test.go`, `cmd/ailang-worldd/hosts_awareness.go`, `cmd/ailang-worldd/mcp_stdio.go`, `cmd/ailang-worldd/mcp_stdio_test.go`, `cmd/ailang-worldd/session_new.go`, `cmd/ailang-worldd/session_new_test.go`, `cmd/world-publish/setools_manifest_test.go`, `docs/QUICKSTART.md`, `host/coordinator/setools_descriptor_test.go`, `host/coordinator/setools_exec_test.go`, `host/coordinator/setools_package_test.go`, `host/daemon/setools_descriptor_test.go`, `host/daemon/setools_e2e_test.go`, `host/daemon/setools_run_e2e_test.go`, `host/daemon/skills_test.go`, `host/verifygate/module_manifest_gate_test.go`, `scripts/floor/test_arms.py`, `scripts/trial/testdata/launch_vectors.json`, `scripts/trial/trial.py` |

Use these as cumulative executor checkpoints in r2's order. M1 adds descriptors before the Go handler and harness mirrors exist. M2 adds the serving path before the exact manifest consumers are reconciled. The intermediate checkpoints have targeted commit fences. M3 is the merge boundary and requires all paired legs. Land the full S1 stack together. The compiled increment is 1,983 changed lines. The self-contained package cores, additional census consumers and named fixtures account for the difference from r2's sketch.

- **M1** adds two self-contained package transitions. Their one-effect plans use `Ailang.Discover/skills` at cost 1, with descriptor admission cost 0. Both modules carry the common path and argument contracts, the eligibility contracts over decoded facts, and named inline tests. Each RE2-backed predicate has fixture tests because the verifier treats the regex helpers as opaque. Exact Leg 1 membership goes 31 → 33, and Leg 2b goes 594 → 712 over fourteen modules. The kernel proof and inline totals stay at 16 and 42.
- **M2** wires the opt-in flag, per-workspace validation, doctor and service argv. The resolver checks both the selected and canonical paths and compares filesystem identities up the corpus ancestry. A fixture on the rig's case-insensitive volume showed that `Workspace` and `WORKSPACE` resolve to the same inode while the lexical check treats them as different. Go `Fstatat(..., AT_SYMLINK_NOFOLLOW)` is the directory-relative `Lstat`. The open root and child directory descriptors anchor traversal. Open `SKILL.md` with `O_NOFOLLOW|O_CLOEXEC|O_NONBLOCK`, then verify regular mode and a single hard link on the fd. Nonblocking open prevents a replaced FIFO from stalling the read before `fstat`. Read at most 256 KiB plus one sentinel byte. Inspect at most 257 entries, sort before evaluation, and refuse the entire catalogue over 256 entries. The Go source drift test reads both modules' inline rows and the exact regex literals. Scope and op are checked together before Go dispatch. No subprocess is introduced.
- **M3** binds exact published, admitted and default-grant sets, preserves the eight-tool floor, and updates both agy copies, the Go/Python tool-map mirrors, trial launch vectors, verifygate controls and QUICKSTART. The real-binary CI proof gains two sentinels, for 36 total. The QUICKSTART payloads run verbatim against a fixture store and skills root. Existing tool visibility remains governed by the session's scope.

The parser accepts flat bare-key and single-line text pairs, with blank/comment lines and LF or CRLF delimiters. It refuses duplicate keys, mismatched names, empty descriptions, malformed headers, invalid UTF-8, and indented or top-level `world_grants` claims. It emits the original bytes as UTF-8, reports their byte count and SHA-256, and counts Unicode code points for `max_chars`. With a skills grant and an unset corpus, the handler returns the named `NoSkillsCorpusRefusal`. The operator controls the corpus and adds the skills grant in a preset or via `--grant`. Adding it to an approved preset changes the exact preset bytes and its grant list, invoking D5/D7. Doctor uses the daemon's resolver. Harness-native catalogue injection remains unmeasured under design §4.4. S1 scope ends at code, tests and manifest. Phase 2, Phase 3, attended publication and daemon restart are separate.

## Exact census and scope witnesses

The fourteen names are `ailang-check ailang-cli ailang-delete ailang-edit ailang-read ailang-run ailang-write builtins-search examples-search skill-list skill-read workspace-exec workspace-list workspace-search`. The default set is exactly the original twelve. A Discover/worktree-only fixture sees exactly `builtins-search examples-search` and direct calls to each skill tool fail without an entry. The mixed read-only case retains both discovery tools alongside the three Workspace.Read tools. The existing A2A Workspace.Read-only vector still asserts its three exact names in `host/daemon/setools_e2e_test.go`, `TestSeToolsA2AEndToEnd`.

| Compiled stage site | Invariant |
|---|---|
| `packages/se-tools/transitions.json:942`, `packages/se-tools/transitions.json:1022` | Appended descriptors with the skills access/effect triples. |
| `host/coordinator/setools_descriptor_test.go:25`, `host/coordinator/setools_descriptor_test.go:203` | Immutable floor + exact extension names and descriptor triples. |
| `host/coordinator/setools_exec_test.go:42` | Exact manifest leaf set from the named package cases. |
| `host/coordinator/setools_package_test.go:196`, `host/coordinator/setools_package_test.go:258` | Fourteen exact named real-interpreter cases, including scopes. |
| `cmd/world-publish/setools_manifest_test.go:60`, `cmd/world-publish/setools_manifest_test.go:67` | Fourteen exact names in the fixture publication. |
| `host/daemon/setools_descriptor_test.go:40` | Fourteen exact live descriptors under explicit skills + worktree grants. |
| `host/daemon/setools_e2e_test.go:51`, `host/daemon/setools_e2e_test.go:56`, `host/daemon/setools_e2e_test.go:242`, `host/daemon/setools_e2e_test.go:416`, `host/daemon/setools_e2e_test.go:649`, `host/daemon/setools_e2e_test.go:677` | Full fixture publication, exact twelve default names for MCP and §9, exact read-only discovery scope. |
| `host/daemon/setools_run_e2e_test.go:176` | Benchmark daemon retains the exact default twelve. |
| `host/daemon/templates_test.go:125` | Published template census inherits the fourteen-name fixture inventory. |
| `cmd/ailang-worldd/cliwalk_e2e_test.go:36`, `cmd/ailang-worldd/cliwalk_e2e_test.go:41`, `cmd/ailang-worldd/cliwalk_e2e_test.go:203`, `cmd/ailang-worldd/cliwalk_e2e_test.go:231` | Publish pins fourteen. Default CLI output pins twelve. |
| `cmd/ailang-worldd/session_new_test.go:290` | Two opt-in rows with exactly the original ten default grant pairs. |
| `cmd/ailang-worldd/episode.go:158` | Harness table mirrors all descriptor access triples and tests both discovery scopes. |
| `scripts/floor/test_arms.py:66` | Exactly six extensions to the frozen eight, with exact skills effect triples. |
| `scripts/verify_ail.sh:204`, `scripts/verify_ail.sh:834`, `scripts/verify_ail.sh:898` | Exact Leg 1 sweep, Leg 2b module membership, names and total. |
| `host/verifygate/module_manifest_gate_test.go:96`, `host/verifygate/module_manifest_gate_test.go:221`, `host/verifygate/module_manifest_gate_test.go:231`, `host/verifygate/module_manifest_gate_test.go:336`, `host/verifygate/module_manifest_gate_test.go:618` | Exact 33 checked modules, 35 fixture files and copied allowlist mutation anchor. |
| `.github/workflows/ci.yml:599` | 36 mandatory real-binary PASS sentinels. Both new daemon rows require actual execution. |
| `docs/QUICKSTART.md:230`, `docs/QUICKSTART.md:672`, `docs/QUICKSTART.md:783` | Two attended count phrases and the exact default walkthrough census. |

Audit commands on the compiled stage use `grep -nE` over the changed test files for `seToolNames|cliSeToolNames|descriptorAddedIDs|len\(manifest\)|12 tool|712|seDefaultToolNames`, and `grep -RIn 'packages/se-tools/transitions.json' cmd host scripts` for direct consumers. The local base also rechecked `scopeMatches` and the open scope vocabulary at `host/broker/decide.go:111` and `cmd/ailang-worldd/preset.go:111`. The new Go fixtures build their SKILL.md, hard links and symlinks under `t.TempDir()`. `scripts/trial/testdata/launch_vectors.json` is a modified tracked fixture. The seven new module/source/test files in `new-files.txt` and both plan files are unignored. **No `git add -f` is needed.**

## Named mutation rows

Run `/bin/bash "$S/named-mutants.sh" all fast` and `/bin/bash "$S/named-mutants.sh" all outside` against the plan stages. Each compiled row has a stage, exact selector, edit and assertion marker. The runner requires an unmutated positive control, restores the mutated copy before its next row, and writes `KILLED`, `SURVIVED` or `INSTRUMENT` to `mutants.ledger`. A kill requires the named assertion to fail after compilation. `hunk-mutants.json` indexes the compiled production hunks to the row IDs. M2's symlink precheck and no-follow open are deliberately tested separately. M14's link-count mutant uses a hard link, and its open mutant uses a symlink after the precheck. M15's ordering witness also passes a deliberately unsorted name vector to the same catalogue loop, independently of filesystem enumeration order.

| Mutant | Exact witness | Required failing assertion | Result |
|---|---|---|---|
| `M1-grant-read` | `TestSkillReadRefusesAGrantClaimingSkill` | want the skill refusal | KILLED |
| `M1-grant-list` | `TestSkillListServesOnlyEligibleSkills` | list eligibility: | KILLED |
| `M2-directory-stat` | `TestSkillReadRefusesSymlinkedSkillDir` | directory lstat followed | KILLED |
| `M2-markdown-stat` | `TestSkillReadRefusesSymlinkedSkillMd` | markdown lstat followed | KILLED |
| `M2-directory-open-follow` | `TestSkillReadRefusesSymlinkedSkillDir` | directory open followed | KILLED |
| `M3-all-names` | `TestSkillReadRefusesTraversalNames` | want the skill refusal | KILLED |
| `M4-no-byte-refusal` | `TestSkillReadRefusesOversizedSkill` | want the skill refusal | KILLED |
| `M5-truncate-catalogue` | `TestSkillListRefusesOversizedCatalogue` | want the skill refusal | KILLED |
| `M6-unset-list-success` | `TestSkillToolsRefuseWithoutConfiguredRoot` | want the skill refusal | KILLED |
| `M6-unset-read-success` | `TestSkillToolsRefuseWithoutConfiguredRoot` | want the skill refusal | KILLED |
| `M7-drop-digest` | `TestSkillReadStampsServedDigest` | served digest/bytes: | KILLED |
| `M8-manifest-mirror` | `TestEpisodeToolEffectsMatchTheManifest` | tool table | KILLED |
| `M8-manifest-floor` | `WorldArmToolSet.test_the_served_tools_left_out_are_the_reviewed_extensions` | AssertionError: | KILLED |
| `M9-headless` | `TestAgyGatesAdmitSkillTools` | skill gate | KILLED |
| `M9-interactive` | `TestAgyGatesAdmitSkillTools` | skill gate | KILLED |
| `M10-read-bypasses-metadata` | `TestSkillReadRefusesAGrantClaimingSkill` | want the skill refusal | KILLED |
| `M11-inside-workspace` | `TestResolveSkillsDirRefusesInsideWorkspace` | configured workspace corpus | KILLED |
| `M11-case-alias` | `TestResolveSkillsDirRefusesCaseAliasInWorkspace` | case alias of workspace corpus admitted | KILLED |
| `M11-lexical-alias` | `TestResolveSkillsDirRefusesSymlinkOut` | points-out: | KILLED |
| `M12-go-law-name` | `TestSkillLawDrift/skill_list` | skill law names: | KILLED |
| `M12-leg1-required-name` | `verify-ail` | catalogCountOk) MISSING | KILLED |
| `M13-broker-scope-equality` | `TestSkillToolsAbsentUnderWorktreeDiscoverOnly` | worktree-only tools/list | PENDING-OUTSIDE (compiled) |
| `M13-manifest-scope` | `TestSkillToolsAbsentUnderWorktreeDiscoverOnly` | worktree-only tools/list | PENDING-OUTSIDE (compiled) |
| `M13-mirror-scope` | `TestAllowedToolsKeepSkillScopeDistinct` | default discovery allowedTools | KILLED |
| `M13-preset-scope` | `TestSessionNewPresetEqualsDeclaredEffects` | opt-in skills descriptors | KILLED |
| `M14-nlink` | `TestSkillReadRefusesHardlinkedSkillMd` | want the skill refusal | KILLED |
| `M14-markdown-open-follow` | `TestSkillReadRefusesHardlinkedSkillMd` | SKILL.md open followed | KILLED |
| `M15-unsorted` | `TestSkillListOrdersAndCapsTotalEntries` | unsorted catalogue input:\|\|list order or truncated exclusions:\|\|excluded[ | KILLED |
| `M15-eligible-entry-count` | `TestSkillListOrdersAndCapsTotalEntries` | want the skill refusal | KILLED |
| `M15-truncated-exclusions` | `TestSkillListOrdersAndCapsTotalEntries` | list order or truncated exclusions: | KILLED |
| `N1-wrong-cap-unit` | `TestSkillReadFrontmatterAndCharacterCaps` | 1000 characters at the cap | KILLED |
| `N1-no-rune-refusal` | `TestSkillReadFrontmatterAndCharacterCaps` | want the skill refusal | KILLED |
| `N1-bad-utf8-accepted` | `TestSkillReadFrontmatterAndCharacterCaps` | want the skill refusal | KILLED |
| `N1-description-bound` | `TestSkillReadFrontmatterAndCharacterCaps` | want the skill refusal | KILLED |
| `N1-wrong-default-chars` | `TestSkillReadFrontmatterAndCharacterCaps` | want the skill refusal | KILLED |
| `N1-header-identity` | `TestSkillReadFrontmatterAndCharacterCaps` | want the skill refusal | KILLED |
| `N2-read-unknown-key` | `TestSkillHandlerScopesAndArgumentKeys` | argument boundary: | KILLED |
| `N2-list-unknown-key` | `TestSkillHandlerScopesAndArgumentKeys` | argument boundary: | KILLED |
| `N2-skip-scope-binding` | `TestSkillHandlerScopesAndArgumentKeys` | scope boundary | KILLED |
| `N2-drop-skill-dispatch-scope` | `TestSkillReadStampsServedDigest` | skill handler: | KILLED |
| `N2-drop-skill-op` | `TestSkillReadStampsServedDigest` | skill handler: | KILLED |
| `N2-constructor-trust` | `TestSkillHandlerRejectsInvalidCorpusConfig` | broker constructor admitted an invalid corpus | KILLED |
| `N3-serve-flag` | `TestSkillServeFlag` | serve config skills-dir | KILLED |
| `N3-serve-help` | `TestSkillServeFlag` | serve help: | KILLED |
| `N3-doctor-flag` | `TestSkillDoctorChecksConfiguredCorpus` | doctor skills flag was not checked | KILLED |
| `N3-doctor-report` | `TestSkillDoctorChecksConfiguredCorpus` | skills doctor: | KILLED |
| `N3-doctor-call` | `TestSkillDoctorChecksConfiguredCorpus` | doctor skills flag was not checked | KILLED |
| `N3-doctor-help` | `TestSkillDoctorChecksConfiguredCorpus` | doctor help lacks skills-dir | KILLED |
| `N3-service-arg` | `TestSkillServiceCarriesCorpus` | skills service install: | KILLED |
| `N3-startup-with-no-workspace` | `TestResolveSkillsDirRefusesInsideWorkspace` | configured skill corpus requires a workspace\|\|wrong startup refusal: | KILLED |
| `N3-daemon-dir-plumbing` | `TestSkillToolsEndToEnd` | skill-list call: | PENDING-OUTSIDE (compiled) |
| `N3-episode-dir-plumbing` | `TestSkillToolsEndToEnd` | skill-list call: | PENDING-OUTSIDE (compiled) |
| `N3-handler-dir-plumbing` | `TestSkillToolsEndToEnd` | skill-list call: | PENDING-OUTSIDE (compiled) |
| `N4-list-plan-cost` | `verify-ail` | skill_list.ail required named tests missing/failing: main_test_1 | KILLED |
| `N4-read-plan-cost` | `verify-ail` | skill_read.ail required named tests missing/failing: main_test_1 | KILLED |
| `N4-sweep-inventory` | `verify-ail` | LEG1_MODULES | KILLED |
| `N4-skip-inline-module` | `verify-ail` | expected exactly 712 named tests | KILLED |
| `N4-drift-inline-identities` | `verify-ail` | catalogCountOk_test_5=MISSING | KILLED |
| `N4-drift-inline-total` | `verify-ail` | expected exactly 711 named tests | KILLED |
| `N4-contract-expectation` | `verify-ail` | unknownSkillLaw) MISSING | KILLED |
| `N5-cli-publish-exact` | `TestCLIAgainstSeToolsDaemon` | PublishSet IDs: | PENDING-OUTSIDE (compiled) |
| `N5-descriptor-publish-exact` | `TestSeToolsDescriptorLiveExactEight` | published se-tools names | PENDING-OUTSIDE (compiled) |
| `N5-package-plan-exact` | `TestSeToolsPlansAdmittedByPlanLaw/skill-list` | manifest has no "skill-list" | KILLED |
| `N5-package-compaction-exact` | `TestSeToolsDescriptorCompaction` | manifest/floor census: | KILLED |
| `N5-package-exec-exact` | `TestSeToolsExecDescriptor` | manifest lacks "skill-list" | KILLED |
| `N5-world-publish-exact` | `TestSeToolsManifestPublishes` | unexpected descriptor "skill-other" | KILLED |
| `N5-mcp-default-se-tools` | `TestSeToolsMCPEndToEnd` | tools/list = | PENDING-OUTSIDE (compiled) |
| `N5-run-default-se-tools` | `TestSeToolsRunBenchmarkTasksEndToEnd` | tools/list = | PENDING-OUTSIDE (compiled) |
| `N5-mcp-read-only-plus-discovery` | `TestSeToolsMCPVisibilityFollowsGrants` | read-only with worktree discovery | PENDING-OUTSIDE (compiled) |
| `N5-cli-default-se-tools` | `TestCLIAgainstSeToolsDaemon` | AC1.3 tools list: | PENDING-OUTSIDE (compiled) |
| `N5-template-census` | `TestDaemonStartReportsMissingTemplates` | published se-tools names | PENDING-OUTSIDE (compiled) |
| `N5-mcp-quickstart-default` | `TestSeToolsQuickstartPayloadsVerbatim` | §9 tools/list = | PENDING-OUTSIDE (compiled) |
| `N6-tool-map-go` | `TestLaunchSharedVectors` | got | KILLED |
| `N6-tool-map-python` | `Argv.test_world_context_text_matches_hosts_init` | AssertionError: | KILLED |
| `N6-quickstart-payload` | `TestSkillToolsEndToEnd` | skill-read call: | PENDING-OUTSIDE (compiled) |
| `N6-quickstart-publish-number` | `TestQuickstartAttendedStepsBoxMatchesSection9` | does not give the phrase | KILLED |
| `N6-verifygate-pristine-control` | `TestModuleManifestRejectsStrayModule` | pristine | PENDING-OUTSIDE (compiled) |
| `N6-ci-sentinel-proof` | `ci-proof` | missing real-binary sentinel survived | KILLED |

## Paired acceptance

Set `S="$HOME/.ailang/state/world-iter478/plan-scratch"`. `/bin/bash "$S/fast.sh" M3` covers the local rows below. The controller runs `/bin/bash "$S/outside.sh" M3` plus the outside named mutants on the compiled stage **before** the executor. Both runners use fresh private HOME, AILANG state/cache and temp dirs per arm. `GOPATH` and `GOMODCACHE` point to the real `~/go`, and the Go build cache is iteration-local. A sandbox denial is **UNINFORMATIVE UNDER SANDBOX**. Use the actual packaged releases. The real-binary and daemon-skill legs set all three binary variables to `$HOME/.pinned-ailang/v0.64.1/ailang`. Other AILANG legs set `AILANG_BIN` and `WORLD_PKG_AILANG_BIN` to the same pin.

| Leg | Command, both arms | Disposition |
|---|---|---|
| a | `./scripts/verify_ail.sh` | Local. Assert final verifier marker, membership and contract identities. |
| b | `go build ./... && go test -run '^$' ./...` and `go vet ./host/broker ./host/daemon ./cmd/ailang-worldd ./host/coordinator ./cmd/world-publish ./host/verifygate` | Local. Compile fence includes test files. |
| c | `go test -count=1 -timeout 5m -run 'TestSkill\|TestAilangToolOpAllowlistIsFixedPerEffect' -json ./host/broker/` | Local. Includes r2 §8 broker rows and the existing handler matrix. |
| c | `go test -count=1 -timeout 5m -run '^TestResolveSkillsDir' -json ./host/daemon/` | Local. The resolver names are outside the design's `TestSkill` selector. |
| c | `go test -count=1 -timeout 5m -run 'TestSkill' -json ./host/daemon/` | **PENDING-OUTSIDE**, requires both named real fixture tests to execute on stage. |
| c | `go test -count=1 -timeout 5m -run 'TestSkill\|TestAllowedToolsKeepSkillScopeDistinct\|TestLaunchSharedVectors\|TestQuickstartAttendedStepsBoxMatchesSection9\|TestSessionNewPresetEqualsDeclaredEffects\|TestAgyGatesAdmitSkillTools\|TestEpisodeToolEffectsMatchTheManifest' -json ./cmd/ailang-worldd/` | Local. Covers the exact design selector within the same invocation. Go launches no HTTP listener for `TestLaunchSharedVectors`. |
| c | `go test -count=1 -timeout 5m -run '^(TestSeToolsDescriptorCompaction\|TestSeToolsExecDescriptor\|TestSeToolsSharedCoreIsByteIdentical\|TestSeToolsPlansAdmittedByPlanLaw\|TestSeToolsManifestPublishes)$' -json ./host/coordinator ./cmd/world-publish` | Local. Temp-store publication through the test authority fixture. |
| d | `go test -count=1 -timeout 20m -json ./host/verifygate/` and `go test -count=1 -timeout 10m -run '^TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential$' -json ./host/broker/` | **PENDING-OUTSIDE**. Whole guard family. |
| e | `python3 -B scripts/floor/test_arms.py` | Local. Frozen eight and extension scope tuples. |
| e | `python3 -B scripts/trial/test_trial.py -k test_world_context_text_matches_hosts_init` | Local. Go/Python text parity. |
| e | `python3 -B scripts/trial/test_trial.py -k test_launch_shared_vectors` | **PENDING-OUTSIDE**. Python fixture HTTP. |
| f | `go test -timeout 40m -count=1 -p 1 -json ./host/broker ./host/daemon ./host/projection ./cmd/ailang-worldd ./host/pins` | **PENDING-OUTSIDE**. Same five packages as row 287, with JSON event evidence. Approx. 17 min per arm on the rig. Zero new reds. |
| g | `go test -timeout 40m -json ./...` | **PENDING-OUTSIDE**. Includes all touched package test families. |

The gate prints `PAIRED <leg> base_red=[...] stage_red=[...] new_red=[...]` after both arms. A base-only or shared red continues and leaves the paired exit zero. A new named red or instrument error yields nonzero after all legs are attempted. A skipped sentinel, timeout, unclassified exit, missing package terminal or failed Git inventory is an instrument error. The narrow Git shim answers only the pins scan's exact `git -C <archive> ls-files -z` query, from the pinned tracked inventory plus staged additions. It delegates other Git invocations. Known comparisons include the archive-only pins inventory error, the race-load finish-confirm flake, row 289's mission-config timing and row 477's exec protected-check timing. If a timing red appears only on stage, retain the first result and repeat base/stage on an idle rig for attribution.

## Executor and snapshots

| Checked artifact | SHA-256 |
|---|---|
| `M1.patch` | `5d19ca2f288d68c6ee9a69b1428dd524a5859e64bb2eb527b6ec1496a3921e37` |
| `M2.patch` | `0ff3b0fd3b8d8cef6ba44fa7e049424929f5122468486bef7486081fdd196e83` |
| `M3.patch` | `fcd6cf2df3dfbec7dfa6c8993b040e3bf97bc0d80c90ff4087ec81ab9f1588a7` |
| `TOOLS.sha256` | `85da5834ef13228a13ee679087c3c388d04ccf554ed6f14834c1739eb890902d` |

Run in the assigned detached worktree with both plan files present. Extract the Bash fence from this file, then apply mechanically.

```bash
#!/bin/bash
set -euo pipefail
S="$HOME/.ailang/state/world-iter478/plan-scratch"
P="$PWD/design_docs/planned/w-skill-grants-s1-sprint-plan.md"
/bin/bash "$S/extract.sh" "$P" 'bash apply' "$S/executor-apply.sh"
/bin/bash "$S/executor-apply.sh"
```

The fence verifies the tool manifest and exact detached parent, rejects unrelated changes and applies the incremental patches with `/usr/bin/patch --batch --forward -p1 -E`. Offsets, fuzz and rejects fail. Pre-commit checks verify the stage inventory, require a nonempty extracted Bash fence and print a positive PASS count. The executor writes cumulative snapshots to `$HOME/.ailang/state/world-iter478/.snap/M1`, `M2`, `M3`, with `STATUS` lines `<status> <path>`, `DELETED` and `MANIFEST.sha256`. Restore each against the original apply parent and require `diff -r` with the reference stage. The controller owns commits and stages the incremental file lists in the JSON at each restored boundary. Use `/bin/bash "$S/pre-commit.sh" M1 "$WT"` (then M2, M3) on the restored working tree before its commit. Use the all-green M3 integration evidence before merging.

## Rehearsal

The macOS Bash rehearsal applied all three patches with rc 0. The independent stage and restored snapshot matched with `diff -r` rc 0 for M1, M2 and M3. Cumulative STATUS counts were 4, 15 and 36. The three extracted commit fences each had three lines and printed PASS counts 1, 3 and 5. The paired fast gate passed all nine legs. The mutation ledger records 63/63 local kills and 15/15 outside variants compiled. No outside verdict is inferred from compilation.

The archive pins controls passed on both arms and Linux/amd64 compiled the broker, daemon and CLI test bins. The paired self-check exercised base-only, shared, new and instrument-error arms. The initial local probe used the shared Go build cache. All acceptance and final rehearsal commands use the iteration-local cache. Receipts in `$S` include `apply-final.log`, `paired-fast-final.log`, `mutants.disposition.ledger` and `gate-selfcheck.log`.

## Appendix T — Bash fences

```bash apply
#!/bin/bash
set -euo pipefail
S="$HOME/.ailang/state/world-iter478/plan-scratch"
test "$(shasum -a 256 "$S/TOOLS.sha256" | cut -d' ' -f1)" = '85da5834ef13228a13ee679087c3c388d04ccf554ed6f14834c1739eb890902d'
exec /bin/bash "$S/apply.sh"
```

```bash commit-M1
#!/bin/bash
set -euo pipefail
exec python3 -B "$2/commit-check.py" M1 "$1"
```

```bash commit-M2
#!/bin/bash
set -euo pipefail
exec python3 -B "$2/commit-check.py" M2 "$1"
```

```bash commit-M3
#!/bin/bash
set -euo pipefail
exec python3 -B "$2/commit-check.py" M3 "$1"
```
