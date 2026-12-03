# Row 273 S2 sprint plan — world-history

**PLAN_STATUS: FINAL · Outcome A · iteration 480**

Design [world history r2](w-agent-world-history.md) and its quorum log. r0 was blocked by both present reviewers. r1 had Gemini PASS and Fable REJECT. r2 adopted Fable's verbatim bounded-resolution refinement under the ratified carve-out. Parent `8023871f4924cc72c076e3c3a7e0e52daef98e72`. Planner and executor use `codex:gpt-6.2-sol`. Scratch is `$HOME/.ailang/state/world-iter480/plan-scratch` (`$S`).

## 1. Outcome and staged changes

One opt-in `world-history` descriptor costs zero to discover and declares one `Workspace.Read/history` effect at cost one. The capsule admits exactly one literal path, canonical row, integer-token PR or local episode alias. The Go boundary independently validates the closed effect object and exact op, and routes only the history scope to the bound caller's handler. Phase 3 messages remains parked on D-WORLD-142.

| Milestone | Increment | Cumulative numstat |
|---|---|---|
| M1 | Contracted history capsule, descriptor and gate · +434/−6 | 5 files · +434/−6 (440) |
| M2 | Bounded read, resolver, routing and adversarial tests · +1,713/−26 | 19 files · +2,147/−32 (2,179) |
| M3 | Harness mirrors, exact tool censuses, sentinel and QUICKSTART · +288/−26 | 36 files · +2,435/−58 (2,493) |

- **M1** appends the capsule and descriptor. The pinned Z3 gate requires all fourteen history law identities plus 75 named law vectors and 53 named main vectors. The 75 include four digit-boundary vectors for the sketch's untested `digitOrEnd` helper. The se-tools named total becomes 911. The kernel floor stays 16 proofs and 42 named tests. Coordinator fixtures independently check the full descriptor and exact emitted plan, and retain the prior shared-core assertions.
- **M2** passes the two-second caller sub-context into a read-only credentials open, version/schema queries and keyed start lookup. The history opener strips existing SQLite busy-timeout pragmas, installs `busy_timeout(0)` and makes one attempt in rollback-journal mode. The same authority context bounds a single-flight strict symlink resolution. An expired context discards a late result before capture of the one snapshot. The handler uses a three-second overall child deadline and a one-second projection child deadline. Alias and literal-path evidence come from the caller's accepted partition. The response has fixed JSON keys, exact coverage and freshness, a twenty-result cap, wrapped sanitized text and nullable fixed notes. The history lexical JSON is preserved into the capsule on both protocol routes.
- **M3** mirrors the grant in both agy gates and Claude's tool table, updates the shared Go and Python guidance, witnesses discovery and charging through real MCP, updates publication and default census fixtures, and adds the no-SKIP CI sentinel and preset-backed QUICKSTART.

The twelve profiled defaults are `ailang-check`, `ailang-cli`, `ailang-delete`, `ailang-edit`, `ailang-read`, `ailang-run`, `ailang-write`, `builtins-search`, `examples-search`, `workspace-exec`, `workspace-list` and `workspace-search`. The seventeen published tools add `skill-list`, `skill-read`, `episode-status`, `workspace-diff` and `world-history`. The ten se-tools effect/scope pairs, nine unprofiled preset grants and budgets, no-exec behavior, and eight-tool floor retain independent checks.

Zero `world/` lines, new production subprocess launch sites, production context roots, and production test-hook fields. Test Git operations use the existing test fixture runner with commit identity `Fixture <fixture@invalid>` and fixture repos under `t.TempDir()`. Handler logic uses the existing bound registry, start reader and publisher. The test contexts use a virtual clock for late reads and in-flight symlinks, fixed session times, temporary credentials and isolated AILANG HOME/state/cache. Whole-package outside verification uses the exact archived base and cumulative stage. Outcome B is a bottom cut only with a measured reason. The plan carries all three milestones.

## 2. Acceptance and threat witnesses

All direct refusal rows pin the `AilangToolRefusalError` effect, op and fixed Why, the `episode-context-refusal` envelope, zero result and unchanged start, finish, sessions, spend and journal. Early refusals also pin zero snapshot loads. Router tests pin each handler's invocation counter including the unknown scope. Capsule refusals pin the exact zero-effect plan. MCP pre-admission refusal has no dispatch or durable changes. An admitted failed read charges exactly one unit and records the typed failure while preserving the start and worktree. The next-call budget check observes the durable one-unit cap. Pinned contract and inline tests are separate from synthetic gate controls.

| Design §4 exposure | Design §5 witness and mapped mutation IDs |
|---|---|
| Cross-repo leak and symlink retarget | `TestWorldHistoryBoundRepo` with two colliding fixture partitions, every selector, followed config and start spellings, bound start key and operator retarget. B34, B40, B41, B44–B46 and B75. |
| Other-episode leak | `TestWorldHistoryEpisodePrivacy` compares byte-identical open, own-open, foreign, cross-target and unknown local misses. A landed alias and a separately refused qualified id are controls. B19, B45–B47, B70–B71. |
| Prompt injection via titles and goals | `TestWorldHistoryText` discriminates text sanitation, wrappers and both scalar caps, and excludes raw state, open task/branch and brane/decision text. B60–B64. |
| Path traversal and pathspec magic | `TestWorldHistoryRefusals/args-path` separately drives boundary syntax, UTF-8, surrogate and scalar arms. `TestWorldHistoryPathCoverage` pins literal metacharacters, spelling, a retained deletion, and absence of glob/prefix inference. A06, B25 and B50–B52. |
| Cost or DoS | `TestCredentialsReadOnlyContext`, `TestWorldHistoryRefusals` deadline and concurrent-mint arms, `TestWorldHistoryOrderCap` and `TestWorldHistoryMCP`. B31–B39, B42–B43, B53–B59, C14–C17. |
| Stale or changing snapshot | `TestWorldHistorySingleSnapshot` swaps immutable pointers and distinguishes one consistent accepted head, source, alias, coverage and note. `TestWorldHistoryStartBeforeReconcile` uses a fresh durable start and a real cache decode on recovery. B35, B65–B69 and B74. |
| Absent index or partition | `TestWorldHistoryRefusals` distinguishes offline and absent follow, live read failure, missing caller start, strict symlink error, unconfigured repo and missing partition. B26–B30 and B40–B41. |
| Incomplete landed-file lists | `TestWorldHistoryPathCoverage` uses complete null, partial positive, partial null, missing entry and missing map. B48–B52, B68 and B72–B73. |

The full §5 mutation table maps to the individually anchored rows below. `$S/named-mutants.json` makes each source edit explicit. A candidate must match one diverging region of the diff, compile, pass its pristine control and fail at the named witness and assertion. A zero/multiple match, build failure, missing selection or unrelated red is `INSTRUMENT-FAILURE`. The runner reports a real firing control and ends with `ALL_DONE`.

| Stage | Mutant | Exact witness | Firing assertion | Local verdict |
|---|---|---|---|---|
| M1 | `A01-plan-path` | `main_test_1` | `inline status fail` | KILLED |
| M1 | `A02-plan-row` | `main_test_2` | `inline status fail` | KILLED |
| M1 | `A03-plan-pr` | `main_test_3` | `inline status fail` | KILLED |
| M1 | `A04-plan-episode` | `main_test_4` | `inline status fail` | KILLED |
| M1 | `A05-capsule-refusal` | `main_test_6` | `inline status fail` | KILLED |
| M1 | `A06-capsule-surrogate` | `main_test_47` | `inline status fail` | KILLED |
| M1 | `A07-required-law` | `REQUIRED_VERIFIED/opAllowed` | `opAllowed) MISSING` | KILLED |
| M1 | `A08-required-vector` | `SE_TESTS/main_test_53` | `main_test_53=MISSING` | KILLED |
| M1 | `A09-module-membership` | `LEG1_MODULES/world_history` | `differs from the LEG1_MODULES allowlist` | KILLED |
| M1 | `A10-descriptor-schema` | `host/coordinator TestSeToolsDescriptorCompaction` | `history descriptor input` | KILLED |
| M2 | `B01-router-s1` | `host/daemon TestWorkspaceReadRouterDispatchesByScope` | `scope history routed` | KILLED |
| M2 | `B02-router-unknown` | `host/daemon TestWorkspaceReadRouterDispatchesByScope` | `unknown scope` | KILLED |
| M2 | `B03-direct-effect` | `host/daemon TestWorldHistoryRefusals/scope-effect` | `history refusal:` | KILLED |
| M2 | `B04-direct-scope` | `host/daemon TestWorldHistoryRefusals/scope-scope` | `history refusal:` | KILLED |
| M2 | `B05-payload-object` | `host/daemon TestWorldHistoryRefusals/payload-object` | `history refusal:` | KILLED |
| M2 | `B06-payload-duplicate` | `host/daemon TestWorldHistoryRefusals/payload-duplicate` | `history refusal:` | KILLED |
| M2 | `B07-payload-trailing` | `host/daemon TestWorldHistoryRefusals/payload-trailing` | `history refusal:` | KILLED |
| M2 | `B08-op-missing` | `host/daemon TestWorldHistoryRefusals/payload-op-missing` | `history refusal:` | KILLED |
| M2 | `B09-op-type` | `host/daemon TestWorldHistoryRefusals/payload-op-type` | `history refusal:` | KILLED |
| M2 | `B10-op-s1` | `host/daemon TestWorldHistoryRefusals/op/s1` | `history refusal:` | KILLED |
| M2 | `B11-op-empty` | `host/daemon TestWorldHistoryRefusals/op/empty` | `history refusal:` | KILLED |
| M2 | `B12-op-echo` | `host/daemon TestWorldHistoryRefusals/op/hostile` | `history refusal:` | KILLED |
| M2 | `B13-args-none` | `host/daemon TestWorldHistoryRefusals/args-none` | `history refusal:` | KILLED |
| M2 | `B14-args-many` | `host/daemon TestWorldHistoryRefusals/args-multiple` | `history refusal:` | KILLED |
| M2 | `B15-args-key` | `host/daemon TestWorldHistoryRefusals/args-key/repo` | `history refusal:` | KILLED |
| M2 | `B16-args-null` | `host/daemon TestWorldHistoryRefusals/args-null` | `history refusal:` | KILLED |
| M2 | `B17-args-type` | `host/daemon TestWorldHistoryRefusals/args-type` | `history refusal:` | KILLED |
| M2 | `B18-args-row` | `host/daemon TestWorldHistoryRefusals/args-row/zero-padding` | `history refusal:` | KILLED |
| M2 | `B19-args-episode` | `host/daemon TestWorldHistoryRefusals/args-episode/qualified` | `history refusal:` | KILLED |
| M2 | `B20-pr-decimal` | `host/daemon TestWorldHistoryRefusals/args-pr-integer/decimal` | `history refusal:` | KILLED |
| M2 | `B21-pr-exponent` | `host/daemon TestWorldHistoryRefusals/args-pr-integer/exponent` | `history refusal:` | KILLED |
| M2 | `B22-pr-string` | `host/daemon TestWorldHistoryRefusals/args-pr-integer/string` | `history refusal:` | KILLED |
| M2 | `B23-pr-min` | `host/daemon TestWorldHistoryRefusals/args-pr-zero` | `history refusal:` | KILLED |
| M2 | `B24-pr-max` | `host/daemon TestWorldHistoryRefusals/args-pr-over-max` | `history refusal:` | KILLED |
| M2 | `B25-path-empty` | `host/daemon TestWorldHistoryRefusals/args-path/empty` | `history refusal:` | KILLED |
| M2 | `B25-path-absolute` | `host/daemon TestWorldHistoryRefusals/args-path/absolute` | `history refusal:` | KILLED |
| M2 | `B25-path-dash` | `host/daemon TestWorldHistoryRefusals/args-path/dash` | `history refusal:` | KILLED |
| M2 | `B25-path-drive` | `host/daemon TestWorldHistoryRefusals/args-path/drive` | `history refusal:` | KILLED |
| M2 | `B25-path-backslash` | `host/daemon TestWorldHistoryRefusals/args-path/backslash` | `history refusal:` | KILLED |
| M2 | `B25-path-trailing` | `host/daemon TestWorldHistoryRefusals/args-path/trailing` | `history refusal:` | KILLED |
| M2 | `B25-path-repeated` | `host/daemon TestWorldHistoryRefusals/args-path/repeated` | `history refusal:` | KILLED |
| M2 | `B25-path-dot` | `host/daemon TestWorldHistoryRefusals/args-path/dot` | `history refusal:` | KILLED |
| M2 | `B25-path-dotdot` | `host/daemon TestWorldHistoryRefusals/args-path/dotdot` | `history refusal:` | KILLED |
| M2 | `B25-path-control` | `host/daemon TestWorldHistoryRefusals/args-path/control` | `history refusal:` | KILLED |
| M2 | `B25-path-format` | `host/daemon TestWorldHistoryRefusals/args-path/format` | `history refusal:` | KILLED |
| M2 | `B25-path-scalars` | `host/daemon TestWorldHistoryRefusals/args-path/scalars` | `history refusal:` | KILLED |
| M2 | `B25-path-utf8` | `host/daemon TestWorldHistoryRefusals/args-path/invalid-utf8` | `history refusal:` | KILLED |
| M2 | `B25-path-surrogate` | `host/daemon TestWorldHistoryRefusals/args-path/lone-surrogate` | `history refusal:` | KILLED |
| M2 | `B25-path-magic` | `host/daemon TestWorldHistoryRefusals/args-path/magic` | `history refusal:` | KILLED |
| M2 | `B26-offline-fallback` | `host/daemon TestWorldHistoryRefusals/offline` | `history refusal:` | KILLED |
| M2 | `B27-index-empty-success` | `host/daemon TestWorldHistoryRefusals/no-index` | `history refusal:` | KILLED |
| M2 | `B28-guess-repo` | `host/daemon TestWorldHistoryRefusals/no-start` | `history refusal:` | KILLED |
| M2 | `B29-fold-store-error` | `host/daemon TestWorldHistoryRefusals/start-read-error` | `history refusal:` | KILLED |
| M2 | `B30-clean-fallback` | `host/daemon TestWorldHistoryRefusals/repo-symlink-error` | `history refusal:` | KILLED |
| M2 | `B31-inline-resolver` | `host/daemon TestWorldHistoryRefusals/repo-resolve-deadline` | `resolver flight bound` | KILLED |
| M2 | `B32-single-flight` | `host/daemon TestWorldHistoryRefusals/repo-resolve-deadline` | `resolver flight bound` | KILLED |
| M2 | `B33-retry-start` | `host/daemon TestWorldHistoryRefusals/concurrent-mint` | `one live-context attempt` | KILLED |
| M2 | `B34-unresolved-path` | `host/daemon TestWorldHistoryBoundRepo/via-link` | `history success` | KILLED |
| M2 | `B35-gate-on-overlay` | `host/daemon TestWorldHistoryStartBeforeReconcile` | `history success` | KILLED |
| M2 | `B36-use-parent-budget` | `host/daemon TestWorldHistoryRefusals/start-read-deadline` | `start deadline` | KILLED |
| M2 | `B37-use-late-read` | `host/daemon TestWorldHistoryRefusals/start-read-deadline` | `history refusal:` | KILLED |
| M2 | `B38-legacy-schema` | `host/store TestCredentialsReadOnlyContext/schema-cancellation` | `schema query ignored its child context` | KILLED |
| M2 | `B39-busy-timeout` | `host/store TestCredentialsReadOnlyContext/live` | `history busy timeout` | KILLED |
| M2 | `B40-unfollowed-substitute` | `host/daemon TestWorldHistoryRefusals/repo-not-followed` | `history refusal:` | KILLED |
| M2 | `B41-partition-substitute` | `host/daemon TestWorldHistoryRefusals/partition-unavailable` | `history refusal:` | KILLED |
| M2 | `B42-canceled-success` | `host/daemon TestWorldHistoryRefusals/deadline/expired` | `history refusal:` | KILLED |
| M2 | `B43-canceled-scan` | `host/daemon TestWorldHistoryRefusals/deadline/projection` | `in-scan cancellation returned data` | KILLED |
| M2 | `B44-cross-partition` | `host/daemon TestWorldHistoryBoundRepo/caller-b` | `bound partition` | KILLED |
| M2 | `B45-alias-start-key` | `host/daemon TestWorldHistoryBoundRepo/bound-start-key` | `history success` | KILLED |
| M2 | `B46-target-repo` | `host/daemon TestWorldHistoryEpisodePrivacy` | `episode miss differs` | KILLED |
| M2 | `B47-open-episode` | `host/daemon TestWorldHistoryEpisodePrivacy` | `episode miss differs` | KILLED |
| M2 | `B48-partial-complete` | `host/daemon TestWorldHistoryPathCoverage` | `partial hit and exact coverage` | KILLED |
| M2 | `B49-missing-complete` | `host/daemon TestWorldHistoryPathCoverage` | `partial hit and exact coverage` | KILLED |
| M2 | `B50-drop-partial-positive` | `host/daemon TestWorldHistoryPathCoverage` | `partial hit and exact coverage` | KILLED |
| M2 | `B51-glob` | `host/daemon TestWorldHistoryPathCoverage` | `incomplete literal miss` | KILLED |
| M2 | `B52-prefix` | `host/daemon TestWorldHistoryPathCoverage` | `incomplete literal miss` | KILLED |
| M2 | `B53-order-reverse` | `host/daemon TestWorldHistoryOrderCap` | `ordered merge ids or cap wrong` | KILLED |
| M2 | `B54-order-tie` | `host/daemon TestWorldHistoryOrderCap` | `ordered merge ids or cap wrong` | KILLED |
| M2 | `B55-order-index-first` | `host/daemon TestWorldHistoryOrderCap` | `ordered merge ids or cap wrong` | KILLED |
| M2 | `B56-order-step-clock` | `host/daemon TestWorldHistoryOrderCap` | `ordered merge ids or cap wrong` | KILLED |
| M2 | `B57-result-cap` | `host/daemon TestWorldHistoryOrderCap` | `ordered merge ids or cap wrong` | KILLED |
| M2 | `B58-total-omitted` | `host/daemon TestWorldHistoryOrderCap` | `ordered merge ids or cap wrong` | KILLED |
| M2 | `B59-truncation-flag` | `host/daemon TestWorldHistoryOrderCap` | `ordered merge ids or cap wrong` | KILLED |
| M2 | `B60-sanitize` | `host/daemon TestWorldHistoryText` | `history text sanitization` | KILLED |
| M2 | `B61-text-wrapper` | `host/daemon TestWorldHistoryText` | `history text wrapper` | KILLED |
| M2 | `B62-branch-cap` | `host/daemon TestWorldHistoryText` | `history text sanitization` | KILLED |
| M2 | `B63-title-cap` | `host/daemon TestWorldHistoryText` | `expanded title exceeded cap` | KILLED |
| M2 | `B64-raw-state` | `host/daemon TestWorldHistoryText` | `history success` | KILLED |
| M2 | `B65-second-snapshot` | `host/daemon TestWorldHistorySingleSnapshot` | `single publication` | KILLED |
| M2 | `B66-force-fresh` | `host/daemon TestWorldHistorySingleSnapshot` | `single publication` | KILLED |
| M2 | `B67-stale-complete` | `host/daemon TestWorldHistorySingleSnapshot` | `single publication` | KILLED |
| M2 | `B68-note-omitted` | `host/daemon TestWorldHistoryPathCoverage` | `explicit null note and complete window` | KILLED |
| M2 | `B69-note-empty` | `host/daemon TestWorldHistorySingleSnapshot` | `stale note precedence` | KILLED |
| M2 | `B70-note-priority` | `host/daemon TestWorldHistoryEpisodePrivacy` | `episode miss differs` | KILLED |
| M2 | `B71-note-alias` | `host/daemon TestWorldHistoryEpisodePrivacy` | `episode miss differs` | KILLED |
| M2 | `B72-note-path-miss` | `host/daemon TestWorldHistoryPathCoverage` | `incomplete literal miss` | KILLED |
| M2 | `B73-note-path-hit` | `host/daemon TestWorldHistoryPathCoverage` | `partial hit and exact coverage` | KILLED |
| M2 | `B74-note-stale` | `host/daemon TestWorldHistorySingleSnapshot` | `stale note precedence` | KILLED |
| M2 | `B75-retarget-cache` | `host/daemon TestWorldHistoryBoundRepo/symlink-retarget` | `retarget did not re-resolve` | KILLED |
| M2 | `B76-source-vector-delete` | `host/daemon TestWorldHistoryLawDrift` | `source vectors` | KILLED |
| M2 | `B77-source-vector-value` | `host/daemon TestWorldHistoryLawDrift` | `Go twin disagrees` | KILLED |
| M2 | `B78-kind-step-only` | `host/daemon TestWorldHistoryPathCoverage` | `partial hit and exact coverage` | KILLED |
| M3 | `C01-agy-headless` | `cmd/ailang-worldd TestAgyGatesAdmitWorldHistory` | `episode gate` | KILLED |
| M3 | `C01-agy-interactive` | `cmd/ailang-worldd TestAgyGatesAdmitWorldHistory` | `episode gate` | KILLED |
| M3 | `C02-claude-scope` | `cmd/ailang-worldd TestEpisodeToolEffectsMatchTheManifest` | `tool table` | KILLED |
| M3 | `C03-default-exposure` | `cmd/ailang-worldd TestEpisodeStartDefaultGrantsAndAllowedTools` | `default allowed tools` | KILLED |
| M3 | `C04-opts-census` | `cmd/ailang-worldd TestSessionNewPresetEqualsDeclaredEffects` | `opt-in history descriptor` | KILLED |
| M3 | `C05-publisher-census` | `cmd/world-publish TestSeToolsManifestPublishes` | `published 17 descriptors` | KILLED |
| M3 | `C05-daemon-census` | `host/daemon TestSeToolsDescriptorLiveExactEight` | `live exact census` | PENDING-OUTSIDE |
| M3 | `C05-cli-census` | `cmd/ailang-worldd TestCLIAgainstSeToolsDaemon` | `PublishSet IDs` | PENDING-OUTSIDE |
| M3 | `C06-marker` | `host/verifygate TestModuleManifestRejectsStrayModule` | `pristine` | KILLED |
| M3 | `C07-empty-allowlist` | `host/verifygate TestModuleManifestEmptyAllowlistFailsLoudly` | `copied-script mutation anchor count=0` | KILLED |
| M3 | `C08-vector` | `cmd/ailang-worldd TestLaunchSharedVectors` | `context` | KILLED |
| M3 | `C09-trial-mirror` | `test_world_context_text_matches_hosts_init` | `AssertionError` | KILLED |
| M3 | `C10-floor-extension` | `test_the_served_tools_left_out_are_the_reviewed_extensions` | `AssertionError` | KILLED |
| M3 | `C11-ci-sentinel` | `ci-proof world-history PASS and no SKIP` | `real-binary sentinel census drift` | KILLED |
| M3 | `C12-quickstart-payload` | `host/daemon TestWorldHistoryMCP` | `history QUICKSTART payload` | PENDING-OUTSIDE |
| M3 | `C13-quickstart-publish` | `cmd/ailang-worldd TestQuickstartAttendedStepsBoxMatchesSection9` | `publish 17 transitions` | KILLED |
| M3 | `C14-access-worktree` | `host/daemon TestWorldHistoryMCP` | `history scope census` | PENDING-OUTSIDE |
| M3 | `C14-access-episode` | `host/daemon TestWorldHistoryMCP` | `history scope census` | PENDING-OUTSIDE |
| M3 | `C14-effect-worktree` | `host/daemon TestWorldHistoryMCP` | `history QUICKSTART payload` | PENDING-OUTSIDE |
| M3 | `C14-effect-episode` | `host/daemon TestWorldHistoryMCP` | `history QUICKSTART payload` | PENDING-OUTSIDE |
| M3 | `C14-effect-cost` | `host/daemon TestWorldHistoryMCP` | `history QUICKSTART payload` | PENDING-OUTSIDE |
| M3 | `C15-lossy-mcp` | `host/daemon TestWorldHistoryMCP` | `wire selector refusal` | PENDING-OUTSIDE |
| M3 | `C16-ledger-cost` | `host/daemon TestWorldHistoryMCP` | `history QUICKSTART payload` | PENDING-OUTSIDE |
| M3 | `C17-drop-bound-handler` | `host/daemon TestWorldHistoryMCP` | `history QUICKSTART payload` | PENDING-OUTSIDE |
| M3 | `C18-lossy-a2a` | `host/daemon TestWorldHistoryMCP/a2a-numeric-token` | `A2A wire selector refusal` | PENDING-OUTSIDE |
| M2 | `B79-law-inventory` | `semantic_share.sh history binding` | `names law historyUnknown` | KILLED |

## 3. Census and existing tests

`$S/census.sh` used the code and the independently maintained test fixtures. It retained every raw hit in `census-default.txt`, `census-published.txt` and `census-indirect.txt`. The raw name sets returned 735 default, 814 published and 114 indirect lines. The positive `workspace-list` manifest ID occurred once and the fabricated ID returned grep rc 1, **MISSING**.

```bash
n='ailang-read|ailang-write|ailang-edit|ailang-delete|ailang-check|ailang-run|builtins-search|examples-search|ailang-cli|workspace-exec|workspace-search|workspace-list'
git grep -nE "$n" -- cmd host packages/se-tools scripts .github/workflows docs/QUICKSTART.md
git grep -nE "$n|skill-list|skill-read|episode-status|workspace-diff" -- cmd host packages/se-tools scripts .github/workflows docs/QUICKSTART.md
git grep -c '"id": "workspace-list"' -- packages/se-tools/transitions.json
git grep -n '"id": "iter480-fabricated-census-control"' -- packages/se-tools/transitions.json
```

| Final-stage location | Census witness |
|---|---|
| `packages/se-tools/transitions.json:1204,1280,1286` | append one descriptor; access 0, declared effect 1 |
| `scripts/verify_ail.sh:208,339,840,875,907` | module, 14 required laws, inline names and exact total |
| `cmd/ailang-worldd/episode.go:162` | Claude manifest mirror |
| `cmd/ailang-worldd/mcp_stdio.go:416` | staged agy gate |
| `cmd/ailang-worldd/hosts_awareness.go:16,247` | installed agy gate and Codex/agy guidance |
| `cmd/ailang-worldd/mcp_stdio_test.go:377` | both agy copies admit the new name and deny the control without writes |
| `cmd/ailang-worldd/episode_test.go:404,406,408,411,416,418,428` | exact defaults, additive opt-ins, full seventeen and mirror |
| `cmd/ailang-worldd/cliwalk_e2e_test.go:36,41,204,205,232,233` | full publisher fixture and independent twelve-tool CLI |
| `cmd/ailang-worldd/session_new_test.go:279,291,297,298,329` | history off default and exact ten grants |
| `cmd/ailang-worldd/preset_test.go:456` | independent exact nine unprofiled grants and budgets |
| `cmd/world-publish/setools_manifest_test.go:25,66,87` | full exact publish and scope/cost triples |
| `host/coordinator/setools_descriptor_test.go:22,25,123,249,263,284` | full reviewed names and independently pinned history schema |
| `host/coordinator/setools_package_test.go:165,263,295,341,538` | capsule plan and refusal; dialect-specific shared-core exemption |
| `host/coordinator/setools_exec_test.go:42` | transitive exact manifest cardinality |
| `host/daemon/setools_e2e_test.go:51,56,241,649` | publisher 17 and independent default 12 |
| `host/daemon/setools_descriptor_test.go:21,50` | fully granted live descriptors |
| `host/daemon/setools_run_e2e_test.go:176,177` | independent default 12 |
| `host/daemon/templates_test.go:125` | all published names feed template inventory |
| `host/daemon/world_history_mcp_test.go:25,70,83` | real binary and broker-filtered scopes |
| `host/verifygate/module_manifest_gate_test.go:96,221,231,336,622` | new emitted module, exact files and copied allowlist |
| `scripts/floor/test_arms.py:41,73,92,93,94` | eight floor tools and exact full extension names and triple |
| `scripts/trial/trial.py:187` | Python tool-map mirror |
| `scripts/trial/test_trial.py:254,284,321,322` | unchanged mirror/401 checks |
| `scripts/trial/testdata/launch_vectors.json:31,61,73,82,88,112,113` | seven shared Go/Python text and TOML vectors |
| `.github/workflows/ci.yml:604` | real-binary PASS and no SKIP sentinel |
| `docs/QUICKSTART.md:230,783,980,1006` | attended count and runnable opt-in |
| `cmd/ailang-worldd/quickstart_attended_test.go:30,62` | attended phrases follow live manifest size |

| Stage | Existing file and test or fixture | Reason |
|---|---|---|
| M1 | `host/coordinator/setools_package_test.go` · `TestSeToolsPlansAdmittedByPlanLaw` | Append one case with exact scope, payload, zero effects and HistoryArgumentsRefusal for a reserved key; old refusal prefixes still run. |
| M1 | `host/coordinator/setools_package_test.go` · `TestSeToolsSharedCoreIsByteIdentical` | Explicitly exclude the history-only strict path law, closed envelope and history plan dialect from the existing byte-sharing rule. Keep the original module as reference and check every previous module as before. |
| M1 | `host/coordinator/setools_descriptor_test.go` · `TestSeToolsDescriptorCompaction` | Add the seventeenth name and exact history argument schema, triples, untrusted description and world output requirement; preserve the immutable baseline and original arms. |
| M2 | `host/daemon/episode_context_test.go` · `TestWorkspaceReadRouterDispatchesByScope` | Add the history probe and require one call to it. Keep worktree, episode and rejected unknown-scope checks and pin all dispatch counts. |
| M3 | `cmd/ailang-worldd/episode_test.go` · `TestEpisodeStartDefaultGrantsAndAllowedTools` | Preserve twelve default, default plus skills and episode-only checks; assert sixteen before history, seventeen with it and the exact history-only tool/grant. |
| M3 | `cmd/ailang-worldd/mcp_stdio_test.go` · `TestAgyGatesAdmitEpisodeContextTools` | Move the identical dual-script fixture and file-state checks into a shared test helper used by the new history test. |
| M3 | `cmd/ailang-worldd/session_new_test.go` · `TestSessionNewPresetEqualsDeclaredEffects` | Independently pin history-only declarations. Baseline ten effect/scope pairs, skills and episode scopes keep their exact assertions. |
| M3 | `cmd/ailang-worldd/cliwalk_e2e_test.go` · `TestCLIAgainstSeToolsDaemon, TestCLINoGenesisIsNoWorldHead via publishSeToolsCLI` | Require all seventeen published IDs. Retain the twelve-name default listing and no-genesis refusal. |
| M3 | `cmd/world-publish/setools_manifest_test.go` · `TestSeToolsManifestPublishes` | Require exact seventeen, adding only the one effect and its access/declaration scope. Keep every original effect and check. |
| M3 | `host/daemon/setools_descriptor_test.go` · `TestSeToolsDescriptorLiveExactEight` | Add history to the fully granted fixture; compare all seventeen names and live descriptor fields. |
| M3 | `host/daemon/setools_e2e_test.go` · `publishSeTools fixture and all its real-binary callers` | Assert seventeen published IDs with independent twelve default IDs. Stage-wide callers remain enumerated by the fast census and in the paired whole package. |
| M3 | `host/verifygate/module_manifest_gate_test.go` · `TestModuleManifestRejectsStrayModule, TestPristineControlRefusesANonIdenticalRoot, TestModuleManifestEmptyAllowlistFailsLoudly and isolated fixture consumers` | Advance isolated tree size to 38 files and 36 modules and exact allowlist/marker to 36. Retain the 16 kernel identities and all mutation controls. |
| M3 | `scripts/floor/test_arms.py` · `test_the_served_tools_left_out_are_the_reviewed_extensions` | Add just world-history to reviewed extensions and pin access and declared effect costs/scopes. Keep exact eight in floor. |
| M3 | `scripts/trial/testdata/launch_vectors.json` · `TestLaunchSharedVectors, test_launch_shared_vectors` | Add one guidance line in every shared expected string and encoded TOML value; keep 401 absence of an identity line and all existing text. |

The full stem inventory is `$S/stem-list.txt`. The fast gate checks it against `go test -list '^Test'` and executes matching file-family and CamelCase test names on each applicable stage. `TestIter480_FabricatedStemNegativeControl` must read **MISSING**. `$S/test-census.txt` is the independent Go census selector. `$S/stage-audit.json` records the stage paths and derived test names.

## 4. Verification matrix

The Go runner uses `/opt/homebrew/bin` on PATH, the v0.64.1 release for all three binary variables, an iteration-local Go cache, a disposable fixture HOME and fresh AILANG state/cache. It keeps temporary socket paths short per leg, clears GOFLAGS by building a clean environment, and invokes `bounded.py` on each foreground command. The Git shim only supplies the frozen archive file list and forwards read-only history queries to the detached planner checkout. The driver needs Bash 3.2 and no ripgrep.

| .github/workflows/ci.yml line and consuming step | Gate |
|---|---|
| .github/workflows/ci.yml:28 Contract exemption ratchet | fast contract-history, with read-only historical Git and the exact parent |
| .github/workflows/ci.yml:113 Kernel contract and PUB011 mutation controls | fast kernel-contract-controls |
| .github/workflows/ci.yml:116 Verify all .ail modules | fast verify-ail |
| .github/workflows/ci.yml:146 Row 201 SSHSIG cross-check | outside sshsig-crosscheck executes exact CI action |
| .github/workflows/ci.yml:266 Row 140 Workspace.Exec real-srt verbose Linux | outside ci-linux.py extracts the exact step with pinned CI SRT inputs |
| .github/workflows/ci.yml:290 Row 149 workbench live script tests | outside ci-workbench-live |
| .github/workflows/ci.yml:303 go build + test gate | outside verify-go-plain and individually paired whole Go packages |
| .github/workflows/ci.yml:316 Fork-locked write tests | outside ci-linux.py exact Linux action |
| .github/workflows/ci.yml:356 worldd benchmark smoke | outside bench-smoke |
| .github/workflows/ci.yml:397 Semantic-share instrument suite | fast semantic-instrument |
| .github/workflows/ci.yml:401 Law inventory matches the tree | fast semantic-law-inventory |
| .github/workflows/ci.yml:405 Law ratchet | fast host/lawratchet; outside whole plain gate |
| .github/workflows/ci.yml:413 Refuse a personal email in loop-written surface | fast personal-email |
| .github/workflows/ci.yml:417 Personal-email gate self-test | outside email-self-test |
| .github/workflows/ci.yml:451 Floor harness suite | fast full unittest discover and paired outside |
| .github/workflows/ci.yml:457 Trial runner suite | fast full unittest discover and paired outside |
| .github/workflows/ci.yml:545 go -race gate | outside verify-go-race, paired history and finish-confirm focused race |
| .github/workflows/ci.yml:574 Run the five real-binary packages | outside paired whole real-binary packages, with pinned tool and exact sentinels per package |
| .github/workflows/ci.yml:588 Assert real-binary tests executed | fast positive/missing/SKIP transcripts through actual workflow block; outside terminal PASS for TestWorldHistoryMCP and prior sentinels |

Fast runs both full Python discovery commands even on M1 because it touches `scripts/verify_ail.sh`. The earlier-stage manifest is ahead of the M3 presentation fixtures, so only named interim failures with their exact diagnostics are tracked as awaiting M3, and those allowances are disabled in M3. The outside gate pairs the full Python suites and the whole final stage against the pristine base. Pair results print `PAIRED <leg> base_red=[...] stage_red=[...] new_red=[...]`. Each touched Go package uses `go test -count=1 -timeout <1.5× reading> ./<pkg>/`. The runner pins measured bounds and their sources in `$S/outside-times.json`. The five real-binary packages are covered by those whole-package legs with sentinels, including `TestWorldHistoryMCP` on the final stage. The Linux-only steps consume the CI-pinned SRT and Node inputs via `$S/ci-linux.py`.

The exact context and subprocess gates include `go test ./host/store/ -run '^TestProductionContextRoots$'`, `TestNoNewDeadlineFreeStoreReads`, CMD `TestSessionRootBudgets`, `go test -count=1 -run '^TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential$' ./host/broker/` and the verifygate subprocess census. Known timing baselines are `TestMissionConfigDefaultFlowIntegration`, `TestExecProtectedCheckTimeout/reserve-after-before` in the broker package, and the finish-confirm race in CMD. The paired package sweeps and the focused finish-confirm race cover them. Test-compile, native and Linux vet, and gofmt are independent fences. The M3 build is also exercised.

## 5. Verification log

- `COMPILE_GATE M1 vet-linux PASS`. See `$S/compile-M1.log`.
- `FAST_FINAL M1 {'pending': 7, 'pass': 30, 'interim': 26}`. See `$S/fast-M1-final.log`.
- `COMMIT M1 PASS count=2 extracted_lines=3`. See `$S/pre-commit-M1.log`.
- M1 named-mutant dispositions `{'KILLED': 10}`. See `$S/mutants.ledger`.
- `COMPILE_GATE M2 vet-linux PASS`. See `$S/compile-M2.log`.
- `FAST_FINAL M2 {'pending': 11, 'pass': 219, 'interim': 26, 'skip': 1}`. See `$S/fast-M2-final.log`.
- `COMMIT M2 PASS count=2 extracted_lines=3`. See `$S/pre-commit-M2.log`.
- M2 named-mutant dispositions `{'KILLED': 93}`. See `$S/mutants.ledger`.
- `COMPILE_GATE M3 build PASS`. See `$S/compile-M3.log`.
- `FAST_FINAL M3 {'pending': 28, 'pass': 322, 'skip': 3, 'baseline': 1}`. See `$S/fast-M3-final.log`.
- `COMMIT M3 PASS count=2 extracted_lines=3`. See `$S/pre-commit-M3.log`.
- M3 named-mutant dispositions `{'KILLED': 13, 'PENDING-OUTSIDE': 12}`. See `$S/mutants.ledger`.
- The compiled cumulative stage changes 2,493 lines (+2,435/−58) in 36 files. This is 493 above the 2,000-line upper estimate. The main cost is the adversarial daemon and real-binary fixtures, the 128 pinned capsule/law vectors and the raw-argument bridge.
- Changed-line split by file type. 1,269 Go tests and fixtures, 765 production Go, 388 capsule and descriptor, 71 gates, inventory, vectors and docs.
- `GIT_NUMSTAT M1 files=5 added=434 deleted=6 total=440` from the independent Git no-index numstat.
- `GIT_NUMSTAT M2 files=19 added=2147 deleted=32 total=2179` from the independent Git no-index numstat.
- `GIT_NUMSTAT M3 files=36 added=2435 deleted=58 total=2493` from the independent Git no-index numstat.
- Pinned v0.64.1 check and Z3 strict verify passed with 14 proved law identities. The pinned inline run found 128 named passes and zero failed tests or vacuous skips. See `$S/m1-check-final.log`.
- The M3 bulk run recorded the shared pre-announcement EOF. A fresh exact listener rerun and independent ephemeral bind control classify it as PENDING-OUTSIDE. See `$S/m3-listen-negative-control.log`.
- The Python trial 401 control matched its exact shared vector with one mocked HTTP 401 and omitted the episode identity and token. See `$S/trial-401-offline.log`.
- Corrected the archive Git shim to forward ordinary fixture calls to the same Git as the normal PATH. The exact base worktree-diff control passed after the repair. The final M2/M3 fast logs use the corrected runner.
- The real-binary, in-process MCP/A2A fixture passed with the verbatim QUICKSTART body, strict selector tokens, missing start and one-unit debit/overspend controls. See `$S/m3-mcp-local.log`. The outside no-SKIP gate still applies.
- `DONE history-race rc=0 /Users/voightkampff/.ailang/state/world-iter480/plan-scratch/race-history.zphocf7b/history-race.log`
- `PASS`
- `PAIRED whole-host-coordinator base_red=[] stage_red=[] new_red=[]`
- `PAIRED whole-host-store base_red=[] stage_red=[] new_red=[]`
- Apply rehearsal from a fresh archive printed `ROUND_TRIP_OK M1 stage diff-r=0 restored diff-r=0`, `ROUND_TRIP_OK M2 stage diff-r=0 restored diff-r=0`, `ROUND_TRIP_OK M3 stage diff-r=0 restored diff-r=0`, `FINAL_APPLY_RC 0`. See `$S/apply-rehearsal-final.log`.
- PENDING-OUTSIDE — controller to measure: `bash "$S/outside.sh" M3 "$S/st-M3"`. The loopback control returned rc 75. Named Go/Python sandbox denials and required outside mutants are listed in `$S/pending-outside.txt`.

Measured premise corrections:

- Base `host/projection/mcp.go:96–98` and `host/projection/projection.go:319–324,363–364` decode into `map[string]any` ahead of the capsule. It converts `273.0` and `273e0` into the same representation as `273` and erases duplicate members. Preserving raw object bytes requires the small projection/coordinator bridge beyond design §6's initial Go file list. The history-only path leaves other tools' existing decoder in use. The real-binary test drives decimal and exponent tokens, duplicate keys and lone surrogates through MCP, and the decimal control through A2A.
- The pinned JSON decoders substitute U+FFFD for lone surrogates. The capsule checks raw escape pairs and tests valid supplementary and literal replacement characters. The host rejects invalid UTF-8 and lone escapes while accepting valid pairs; other selector spelling checks use decoded exact strings.
- `host/surface/validate.go:269` accepts a step timestamp earlier than its associated merge timestamp. Coverage and order take the shared merge timestamp from the same partition and compare Unix seconds. The match scan remains step-only.
- A broad consumer grep found the older website manifest generator at `website/scripts/gen-tool-reference.mjs:259`. Its read-only `--check` fails on both arms before the history row with `no NOTES entry for workspace-search`. This baseline generator failure is outside the S2 QUICKSTART and exact test censuses. Evidence is in `$S/website-reference-{accept-base,st-M3}.log`.
- The §10 1,500–2,000 estimate named in the directive is in the parent design at `w-agent-world-context-and-messages.md:422` for S1. The r2 history document's sprint split is §6. The budget comparison uses the directive's range.
- The protected-check timing fixture is `host/broker/exec_protected_record_test.go`. `host/store/context_roots_test.go:147` and `cmd/ailang-worldd/session_budget_test.go:9` provide the distinct exact context censuses.

A sandbox denial is **UNINFORMATIVE UNDER SANDBOX**. The pre-executor run is required even if a preliminary real-binary witness passes locally.

```bash
S="$HOME/.ailang/state/world-iter480/plan-scratch"
bash "$S/outside.sh" M3 "$S/st-M3"
```

## 6. Executor contract

Use the clean detached parent or a detached descendant whose diff consists of the two plan files. The fence verifies the sealed tools manifest and every tool hash, applies the three increments with `/usr/bin/patch --batch --forward -p1 -E`, and fails on offset, fuzz or reject diagnostics. It runs the short gate for each stage and creates `STATUS`, `DELETED` and `MANIFEST.sha256` under `$HOME/.ailang/state/world-iter480/.snap/M<k>/`, excluding the two plan files. Required markers are `APPLY_OK M<k>`, `ACCEPT_OK M<k> fast`, `SNAPSHOT_OK M<k>` and `FINAL_APPLY_RC 0`. The exact incremental file lists accompany the JSON.

```bash apply
set -euo pipefail
S="$HOME/.ailang/state/world-iter480/plan-scratch"
if [ "$(/usr/bin/shasum -a 256 "$S/TOOLS.sha256" | cut -d' ' -f1)" != '3b4848711771f8285d708ebb816cd6044f786851a284c7a7b0190299484a5218' ]; then
  printf 'TOOLS manifest digest mismatch\nFINAL_APPLY_RC 2\n'
  exit 2
fi
exec /bin/bash "$S/apply.sh"
```

Run `bash "$S/pre-commit.sh" M<k> <tree>` on each cumulative tree. Its extracted fence checks byte identity to the compiled stage and prints a positive `COMMIT M<k> PASS count=`.

```bash commit-M1
set -euo pipefail
S="$HOME/.ailang/state/world-iter480/plan-scratch"
exec python3 -B "$S/commit-check.py" M1 "${1:-$PWD}"
```

```bash commit-M2
set -euo pipefail
S="$HOME/.ailang/state/world-iter480/plan-scratch"
exec python3 -B "$S/commit-check.py" M2 "${1:-$PWD}"
```

```bash commit-M3
set -euo pipefail
S="$HOME/.ailang/state/world-iter480/plan-scratch"
exec python3 -B "$S/commit-check.py" M3 "${1:-$PWD}"
```

Attended deployment after landing follows r2 §6. The controller handles source commits. The planner did not stage or commit the plan files.
