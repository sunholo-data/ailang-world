# Row 291 — Package-scoped grants S2 sprint plan

Iteration 489 · sprint S2a · design r2 · option A implemented as D.

**Apply parent** `0f202d056716afc1f34893acc3278927b41fbca6` (clean detached HEAD at `origin/dev`, V1). PR #843's four S1 commits are the implementation baseline (V1). Apply [design r2](w-package-scoped-grants.md) §§3.1–3.5, 3.7, 5 and 6 under the [coding standards](../coding-standards.md). D-WORLD-145 defaults to A for planning and preserves attended activation under the existing World process (V11).

## Milestones

| Checkpoint | Increment estimate | Cumulative changed lines | Exact incremental files |
|---|---:|---:|---|
| M1 · Shared grant decoding and containment drift | +121/−41 = 162 | 162 | `host/approval/grant_scope.go`, `host/approval/grant_scope_test.go`, `host/broker/package_scope_codec.go`, `host/broker/package_scope_laws.go`, `host/broker/package_scope_law_drift_test.go`, `design_docs/semantic-laws.json` |
| M2 · Worker-set validation and status regression | +224/−14 = 238 | 400 | `host/broker/package_scope_codec.go`, `host/broker/package_scope_laws.go`, `host/broker/package_scope_law_drift_test.go`, `host/authority/mint.go`, `host/authority/package_worker_test.go`, `host/daemon/episode_context_test.go`, `packages/se-tools/se_tools/package_scope.ail`, `design_docs/semantic-laws.json`, `scripts/verify_ail.sh` |
| M3 · Per-request package path preflight | +238/−0 = 238 | 638 | `host/broker/package_scope_preflight.go`, `host/broker/package_scope_preflight_test.go` |
| M4 · Scoped pinned child and protection parity | +231/−12 = 243 | 881 | `host/broker/package_scope_tool.go`, `host/broker/package_scope_tool_test.go`, `host/broker/exec_protected_test.go`, `host/broker/testdata/package_scope_policy_write.json` |
| M5 · Scope-keyed A2A reconciliation | +220/−13 = 233 | 1,114 | `host/coordinator/coordinator.go`, `host/coordinator/package_scope_a2a_test.go`, `host/projection/projection.go`, `host/projection/projection_test.go` |

Each checkpoint is one 30-minute executor run on the cumulative tree. Size by additions plus deletions including tests, generated fixture lines, and inventory edits. Cap each at 250 and S2a at 1,200 total. S1's four commits recorded deltas of 339, 194, 336 and 2 lines (V1). At 1,114 estimated lines S2a takes five runs. The credentials transaction, attended mint, scoped dispatch and replay, and rollout still need their own implementation and mutation coverage.

**Split after M5.** S2a finishes green with package grants **unusable end-to-end**. Its scoped filesystem tests construct the adapter directly, and A2A tests inject trusted fixture bindings. Keep the S1 refusal fences through M5 (V2). S2b carries the switch to a usable build with runtime and enumeration changes in place. Filesystem facts and effects belong at the host boundary. The pinned child owns source mutations. Pure selection, path and worker-set decisions belong in se-tools with contracts and source-parsed drift coverage. Reuse the S1 codecs and the pinned child. No additional registry dependency is needed.

### M1 · Shared grant decoding and containment drift

- Move the lexical reserved-scope codec into pure `host/approval`, keeping the broker's existing functions as delegates for CLI and Capability callers. Keep one implementation of `ValidateGrantScope`. Route both `approval.Grant` and `approval.FactGrant` JSON decodes through it using their wire aliases and strict nested decoding. Preserve wire field casing, numeric fields, unknown-key refusal and exact legacy scope bytes. Preserve the standard-library-only approval import rule (V3). Document the lexical-codec exemption for the moved helpers in the law ratchet (V3). Keep the allowance and pending-request issuance gates.
- Add a nonempty-root guard to `PackageSourceContains` (V4). Pin it next to the parsed drift tests with `TestPackageScopeContainsRejectsEmptyRoot`, input root `""`, path `"/x"` and expected false. Include a canonical descendant control. This Go row probes an input outside the AILANG precondition. Preserve the proof domain and its AILANG rows.
- Checkpoint G1, G2, G6, G8, G12–G14 and M1 mutations (G2 added iteration 489: M1 changes the approval and broker decode paths that `host/authority` consumes).

### M2 · Worker-set validation and status regression

- Implement one worker-set validator and use it in the regular typed mint before the still-active S1 staging refusal. Wire hydration in S2b with the reservation check. Validate scope syntax for the entire set, classify by the presence of any package grant including expired entries, then check every member. A worker owns one exact package scope. Reject a second package root, duplicate scoped grants per effect and scope, and any worktree mutation, Check/CLI, Run/RunEnv/RunNet or Exec/ExecLong grant, even expired or zero-budget. Allow matching package Write/Delete and existing Workspace.Read scopes worktree, episode and history, plus existing Ailang.Discover scopes worktree and skills (§3.1, §3.5, V9). Preserve legacy scope and expiry semantics for a set without package grants. Keep the allowance and operator-start fences.
- Author pure `packageWorkerGrantAllowed` in `se_tools/package_scope` over decoded effect, scope, same-package and duplicate-scoped facts. Assert the exact allowlist with `ensures`. The host supplies facts from the complete set and rejects malformed scope bytes before applying the law. Parse the 14 proposed inline rows below with the drift harness. Add the identity to the law inventory and `REQUIRED_VERIFIED`, and the 14 named rows to the se-tools per-function census (V10). Require 1,086 named rows across 20 se-tools modules, 38 parsed package-scope rows, 5 verified package-scope identities, and 39 swept modules. Keep the 16 core proofs and 42 kernel rows. Load the pinned teaching prompt before editing. The planning load returned active prompt v0.16.20 from the v0.64.1 binary (V15).
- Carry iteration 488's `episode status` finding with `TestEpisodeStatusListsPackageGrants`. Insert the valid stored worker row directly in the disposable credentials store, as well as an ordinary row and one package-scope debit. Request `episode-status`, then assert both rows, exact package scope, package spent/left and the legacy row's independent balance. Check for absence of credential and host paths in the output. The direct base probe emitted both scopes (V16, **UNINFORMATIVE UNDER SANDBOX**). Ship the new regression test and use the controller rerun to verify the listing. If a valid row still causes a listing-wide refusal, capture its exact fixture before changing the status handler.
- Checkpoint G1, G2, G3, G6–G8, G12–G14 and M2 mutations (G1 added iteration 489: M2 edits `package_scope_law_drift_test.go`, whose test only G1 selects).

### M3 · Per-request package path preflight

- Implement a check-only preflight in the broker that consumes the trusted worktree, canonical package scope, stored parent and root identities, active module-root choice, reservation census and protected set. Compare module root to worktree. Check absolute root self-resolution, actual directory, exact entry spelling and parent/root dev/ino on each request. Require a byte-exact `<dir>/` prefix and a nonempty canonical remainder. Reject dot components, aliases and escapes before using anything as a child path. Strip precisely one prefix.
- Walk existing components with `Lstat` without following links. Use the existing protected fold for matching reserved subroots, manifested package boundaries and the nested `ailang.toml` basename. Check physical manifest occupancy beneath the root on every mutation. Allow the worker's own root manifest and valid proposed write suffixes. Refuse nested manifest creation, traversal across a manifested or reserved subroot, protected paths, unsupported targets and filesystem errors that prevent verification. Match directory and basename protected patterns on the rebased set, then apply the pure source law to the decoded facts. §3.3a requires refusal of symlinks in every component, including the final entry. See the controller findings for the §5 wording.
- `TestPackageScopeVetoes` exercises valid children, missing write suffixes, parent replacement, changed dev/ino with the same spelling, root aliases, missing unreserved roots, an in-root link into a nested package, case-folded nested names, a manifest planted after a successful call, reserved subroots, nested manifest creation, prospective protection and an incompatible module root. Exercise actual case variants on a case-insensitive fixture with an explicit volume probe, and run independent folded matching controls on all volumes. Reuse the same preflight input across lead mutations to expose cached facts.
- Checkpoint G4, G6, G12 and M3 mutations.

### M4 · Scoped pinned child and protection parity

- Build the staged scoped adapter around the existing handler and pinned `policy-tool` invocation (V7). Require exact fields for the write/edit/delete operation selected by effect, including case-sensitive keys and refusing aliases, duplicates or unknown keys. Apply M3 preflight to the original path before obtaining or constructing the re-rooted handler, including its summary process. On success rewrite only `path`, set the child cwd and policy `fs_sandbox` to the canonical package root, and use `RenderEpisodePolicy` and `RebaseProtectedForSandbox` for episode and rebased protected rules. Keep the original request bytes for hashing when S2b wires dispatch. A preflight refusal yields `PackageScopeDenied` and invokes zero children. Keep daemon wiring and descriptor admission staged.
- Exercise all three mutations end-to-end against the pinned child in a disposable tree. Assert the exact target and the absence of `packages/san/packages/`. Include child refusals for hard links, over-transfer and non-unique edit. Observe digest and line count of siblings and protected files before and after denied calls within the test fixture. Count spawns across denial before build, denial on cache hit, and a positive call.
- Build `TestProtectedMatcherParity` on the real-child fixture harness (V7), preserving the existing test name as a control. Compare both matchers with fixed expectations for NFC and SimpleFold, directory form at depth 0 and 1, basename globs, and `.git` protection. For each grammar row use empty-deny or disjoint-pattern controls. Include the episode's built-in deny set in both matcher inputs for `.git`. Reject invalid grammar in the same gate. Protect the scoped policy's rebasing with ancestor, disjoint and in-scope controls.
- Generate the raw pinned write reply using the fixture command below. Check in its stdout byte for byte, including the ending newline. Keep parity and all failure arms as actual child calls.
- Checkpoint G4, G6, G12 and M4 mutations.

### M5 · Scope-keyed A2A reconciliation

- Derive the A2A task-key discriminator in the host from the validated grant set attached to the authenticated call, including an expired package grant while the credential is live. Use the same key for the in-flight map, receipt lookup/write and refusal logging. Encode the canonical scope unambiguously in the existing episode prefix, with a delimiter excluded by the episode and task grammars (V8). Preserve the lead's legacy receipt ID and the MCP host-generated flow (V8, V19). Retain the real episode ID for locking, spend and provenance. Reuse the Call's ID formatting helper in projection refusal logging. Pin the logged scoped ID in `TestPackageA2ARefusalUsesScopedID` with an in-process projection fixture.
- `TestPackageA2ATaskScope` exercises synthetic trusted bindings for a lead and two workers sharing an episode and task ID, a same-root replacement credential and an expired scoped grant. Use a legacy read allowed to all three for this checkpoint. Assert separate reconciled records for distinct roots, matching legacy key, retry idempotency, and a single effect intent for a same-scope retry. Use a deterministic held call to verify concurrent same-scope exclusion and independent admission through the in-flight check for the other scope. Preserve the episode lock for effect execution. Extend the test to concrete writes and spend in S2b.
- Checkpoint G6, G11, G12 and M5 mutations. Repeat G1–G14 on the cumulative tree. G5, G9 and G10 also establish the S2b compatibility baselines.

## S2b outline · issuance, dispatch, replay and rollout

Start from green S2a. Plan further runs after closing the controller findings below. Build and verify in disposable stores and worktrees. Keep package issuance and hydration disabled until mint, broker routing, provenance/replay, and all three descriptors are ready together. If an earlier checkpoint enables selector descriptors for leads, prove they take the existing worktree path and retain both package credential fences until the scoped path is ready.

| Scope and sequencing | Named acceptance witnesses and mutations to carry into S2b |
|---|---|
| **Reservation, attended mint and hydration.** §3.4 W8 through explicit `session new --grant` on an existing reused Git episode. Check existing safe physical parent, exact spelling, root/module compatibility when resolvable, overlap under lock and all grants before showing the reviewed episode, physical parent, leaf state, budgets and TTL. Under the same lock revalidate before changing state. On approval only, create exactly the missing leaf exclusively under the verified parent handle. Persist the episode-lifetime reservation (canonical scope and parent/root identities) atomically with the credential. For a failed commit remove only the empty leaf created by this attempt if its identity still matches. Report and leave replaced/nonempty leaves. Exercise interrupted create-before-commit recovery per §3.4, existing leaf, same-scope reissue and expiry retaining reservations. Validate all grants and reservation on hydration. Withhold token until commit and preserve existing private `--out` flow. Exclude presets, published App grants, unattended allowances, pending launch requests, generic mint, and new/non-Git episodes. Validate raw explicit worker specs before preset merging can collapse duplicates (V6). | `TestPackageScopeReservationAtomic` kills moving the reservation insert outside the credentials transaction (`host/store/credentials.go`, move it out of the mint transaction). `TestAttendedPackageMintReuse` kills moving the leaf create above approval, skipping the overlap check under the episode lock, accepting an incompatible module root, allowing preset/pending/allowance issuance, and skipping cleanup or dropping the identity check on cleanup (`cmd/ailang-worldd/session_new.go`, `host/authority/mint.go`). Assert decline/no-op, disjoint issuance, same-root reuse, commit-failure/no credential, and preservation plus reported error for populated or replaced leaves. `TestPackageWorkerHydration` kills omitting full-set or reservation validation in `host/authority/resolver.go`, including expired-worker grants and a stored, mixed legacy mutation grant. |
| **Scoped invocation and concrete ledger.** Admit only the built-in descriptor selector shape at manifest validation and bind. Keep the exact original effect/scope/cost comparison, then instantiate privately from credential facts. Keep direct requests for reserved forms closed. Send concrete package scopes only to the scoped adapter and separate cached policy files/build keys per episode and scope. Recheck every mutation before any child or summary spawn. Preserve ordinary reads and lead writes. Apply exact Decide, the existing episode spend seed (V19) and intent/debit under the concrete scope. Record selector, original request hash, concrete triple and resolved package-relative target or refusal. An admitted filesystem refusal records a typed result and costs one. Reject payload scope overrides and blocked process tools before spawn. | `TestPackageScopeDescriptorShape` kills admitting selector triples on another transition or allowing a concrete package scope in a descriptor (`host/transitionreg/transitionreg.go`). `TestPackageScopeBindExactTriple` replaces its S1 staging arm with generic/direct refusal plus bound scoped execution. Kill bypassing the original triple check or routing concrete package grants to the legacy handler (`host/broker/confined.go`, `host/broker/broker.go`, `host/daemon/workspace.go`). Extend `TestPackageScopedFileOps` through dispatch, exercising actual in-package targets, sibling reads and zero-child denials. |
| **Replay and scope accounting.** Re-run archived source and plan. For selector plans validate the original declaration, trusted transition identity and legal concrete scope, check the exact original-payload request reference with the concrete tuple and validate historical provenance. Require the referenced object and hash to agree, including for historical refusals. Keep the legacy worktree-receipt path. Reconstruct the recorded result even after replacing the tree, removing a path or changing credentials. Carry the A2A scope key through commit/reconcile and scope-preserving renewal. | `TestPackageScopedConcurrentBudgetReplay` independently kills charging against worktree, keying renewal spend by credential, accepting a tampered request ref and calling physical preflight during replay (`host/coordinator/effectful.go`, `host/broker/broker.go`). Assert per-root independent debit and replay of both historical refusal and legacy receipt. Extend `TestPackageA2ATaskScope` to cost-one scoped writes. A retry in its own scope adds zero intents. |
| **Enumeration and rollout.** Switch the Write/Edit/Delete entries in `packages/se-tools/transitions.json` and their `se_tools/{write,edit,delete}.ail` sources and named plan-byte expectations together to `worktree-file` for requirements only. Update `worldToolAccess` in `cmd/ailang-worldd/episode.go`, host awareness in `cmd/ailang-worldd/hosts_awareness.go` and the stdio allowlist census in `cmd/ailang-worldd/mcp_stdio.go`. Align MCP list/call and A2A projection paths (`host/projection/{mcp,projection}.go`) with selector-aware admission and the same trusted binding. For lead presets compare the built-in selector against its eligible worktree grant, keeping issued presets as worktree grants. Update the six V30 tests below and both name censuses with explicit lead and worker views. Keep independent pinned module, proof and named-row gates in `scripts/verify_ail.sh` (V10). Recount only for actual additions. | `TestPackageScopedBrokerSurfaces` kills keeping literal worktree launch access, showing file tools only on the list surface, and bypassing preflight on call (`cmd/ailang-worldd/episode.go`, `host/projection/mcp.go`, `host/projection/projection.go`). Assert all three eligible file tool names and zero process children, including zero-cost collect. Check a one-unit sibling refusal. For the six V30 cases and both e2e censuses, restore one stale `worktree` selector in the manifest or one old plan-scope byte while retaining all others, and remove `ailang-delete` from the worker listing by changing the actual access table. Require the exact mismatched triple, plan row or list name to surface. For the AILANG plan bytes, reverse the emitted selector in each file independently and require its module-qualified `main_test_1` to fail (write, edit and delete have separate gates, V18). |
| **Help and documentation.** `docs/presets.md`, `cmd/ailang-worldd/session_new.go` and session CLI help, and `docs/QUICKSTART.md`. Describe explicit package Write/Delete budgets, worktree reads, distinct private `--out`, worktree-relative payload construction (write/edit/delete), opt-in human mint on reuse, module-root compatibility and MCP-only launch outside the checkout when native writes cannot be excluded. Include proof of use from the disposable rig and the attended activation workflow as documentation. | Extend `TestSeToolsQuickstartPayloadsVerbatim` (V19) with the worker example on the test rig and assert the resulting file path and budget. Kill the example by making its path child-relative in `docs/QUICKSTART.md`. Run help and a verbatim mint rehearsal against only scratch credentials with a test terminal. |

**Replace the individual S1 fences** (V2) during S2b.

1. Rewrite the blanket `parseGrants` reserved-scope refusal in `cmd/ailang-worldd/session.go` for the attended explicit reuse path only. Ordinary mint and preset entry points continue to refuse. Rewrite `host/authority/mint.go` (`mintRecorded`, `hasReservedGrantScope` and its guard) to admit only the dedicated attended mint with a validated reservation. Rewrite `ResolveContext` in `host/authority/resolver.go` to validate and hydrate the package binding. Keep explicit refusals for `MintFromAllowance` in `host/authority/allowance.go` and `MintOperatorStart` in `host/authority/mint.go`. Rewrite `TestPackageScopeIssuanceDisabled` as the positive attended/reissue and forbidden issuance/hydration tests above, preserving its no-side-effect checks.
2. Rewrite the blanket descriptor-scope rejection in `host/transitionreg/transitionreg.go` and `TestPackageScopeDescriptorStaysInert` to the built-in selector shape gate. Refuse selector uses outside that shape and concrete package scopes in all published descriptors.
3. Replace the uninstantiated `BoundInvoker.Request` staging handoff in `host/broker/confined.go` and the `Session.invoke` reserved-scope refusal in `host/broker/broker.go` with the private, trusted scoped branch while retaining the direct `Session.Invoke` refusal. Rewrite the staging arm of `TestPackageScopeBindExactTriple` to witness both sides. Bind the worker routing independently of caller-supplied scope, op or flag.

**V30 census commands and owners** (V9, V10). Use G9/G10 selections as the pristine controls for `TestEpisodeStartDefaultGrantsAndAllowedTools`, `TestEpisodeToolEffectsMatchTheManifest`, `TestSessionNewPresetEqualsDeclaredEffects`, `TestSeToolsManifestPublishes`, `TestSeToolsPlansAdmittedByPlanLaw` and `TestSeToolsDescriptorLiveExactEight`. Update `host/daemon/setools_e2e_test.go` default/full/worker MCP and A2A lists and `cmd/ailang-worldd/cliwalk_e2e_test.go` default/full/worker CLI lists. Assert the three existing IDs, changed triples and per-credential visibility directly. A publish into the disposable test registry is the control for this gate. Package publication and live adoption remain attended.

| V30 test | S2b mutation and assertion |
|---|---|
| `TestEpisodeStartDefaultGrantsAndAllowedTools` | Change the default Write grant to `worktree-file` in `cmd/ailang-worldd/session_new.go`. Assert literal worktree grants and the lead's expected names. |
| `TestEpisodeToolEffectsMatchTheManifest` | Revert only the edit access scope to `worktree` in `cmd/ailang-worldd/episode.go`. Assert exact ID/effect/scope/cost equality. |
| `TestSessionNewPresetEqualsDeclaredEffects` | Change the issued preset Write scope to `package:packages/san` in `cmd/ailang-worldd/session_new.go`. Assert that the preset's literal worktree grant supplies the selector comparison. |
| `TestSeToolsManifestPublishes` | Give only the delete descriptor a literal worktree declaration in `packages/se-tools/transitions.json`. Assert publication refuses the unpaired selector. |
| `TestSeToolsPlansAdmittedByPlanLaw` | Emit literal worktree from `packages/se-tools/se_tools/write.ail` with the selector descriptor present. Assert the exact plan effect triple fails. |
| `TestSeToolsDescriptorLiveExactEight` | Remove worker selector admission for Delete in `host/broker/decide.go`. Assert live worker census misses the exact delete name. Lead controls still compare wire descriptions and schemas. |
| `TestSeToolsMCPEndToEnd`, `TestSeToolsA2AEndToEnd` and `TestCLIAgainstSeToolsDaemon` | Restore literal Delete access in `packages/se-tools/transitions.json` while keeping the selector declaration, or suppress the Delete name from their actual projection path in `host/projection/{mcp,projection}.go`. Assert matching worker name sets and actual denied/accepted calls. Exercise stale names independently from invalid descriptor shape. |


## Named AILANG law rows

Place the worker law after the four S1 laws. Its contract states exactly the disjunction of scoped mutation, Read and Discover cases with the duplicate-scoped veto. Host facts are calculated before checking expiry. Keep `! {}` and prove the postcondition on the pin. The Go mirror `PackageWorkerGrantAllowed` is ratcheted and `TestPackageScopeLawDrift` must consume all five identities from the actual source. The named assertions below use the proposed row order.

| Named inline test | Inputs (effect, scope, same package, duplicate scoped) | Expected | Mutation in `packages/se-tools/se_tools/package_scope.ail` |
|---|---|---|---|
| `packageWorkerGrantAllowed_test_1` | `Workspace.Write, worktree, false, false` | false | Accept worktree Write outright. |
| `packageWorkerGrantAllowed_test_2` | `Workspace.Write, package:packages/san, true, false` | true | Remove the Write arm. |
| `packageWorkerGrantAllowed_test_3` | `Workspace.Delete, package:packages/san, true, false` | true | Remove the Delete arm. |
| `packageWorkerGrantAllowed_test_4` | `Workspace.Delete, package:packages/game, false, false` | false | Ignore same-package for Delete. |
| `packageWorkerGrantAllowed_test_5` | `Workspace.Write, package:packages/san, true, true` | false | Ignore the duplicate-scoped fact. |
| `packageWorkerGrantAllowed_test_6` | `Workspace.Read, worktree, false, false` | true | Remove worktree Read. |
| `packageWorkerGrantAllowed_test_7` | `Workspace.Read, episode, false, false` | true | Remove episode Read. |
| `packageWorkerGrantAllowed_test_8` | `Workspace.Read, history, false, false` | true | Remove history Read. |
| `packageWorkerGrantAllowed_test_9` | `Ailang.Discover, skills, false, false` | true | Remove skills Discover. |
| `packageWorkerGrantAllowed_test_10` | `Ailang.Discover, worktree, false, false` | true | Remove worktree Discover. |
| `packageWorkerGrantAllowed_test_11` | `Workspace.Read, arbitrary, false, false` | false | Allow Read for every scope. |
| `packageWorkerGrantAllowed_test_12` | `Ailang.Check, worktree, false, false` | false | Admit Check at worktree. |
| `packageWorkerGrantAllowed_test_13` | `Workspace.Write, package:packages/game, false, false` | false | Ignore same-package for Write (added iteration 489, judge). |
| `packageWorkerGrantAllowed_test_14` | `Workspace.Delete, worktree, false, false` | false | Accept worktree Delete outright (added iteration 489, judge). |

For each inline mutation use G14 on the isolated mutant. Require the named row to fail or report its contract violation. If the proof short-circuits the inline leg, repeat with the same predicate mutation in its postcondition to isolate the row assertion, then restore both. Run G13 with the body altered and the original contract to see strict proof failure for a changed outcome. G7 checks required identities and explicit named test membership in addition to the counts. G8 and G6 provide independent census and staging controls.

## Named Go tests and gate mutations

Apply each mutant independently against its checkpoint diff in a scratch copy. Capture the exact failed assertion or missing gate identity and restore before proceeding. Require a live named positive arm after restoring. A nonzero rc without the expected witness, zero selected tests, an unexecuted child gate or a sandbox-denied loopback is no mutation evidence.

| Stage · mutation | Named test / arm | File and change | Assertion that fires |
|---|---|---|---|
| M1 · GRANT-FACT-DECODE | `TestApprovalGrantScopeDecode` / approval.FactGrant malformed-package | `host/approval/grant_scope.go` — Return success after decoding FactGrant without calling ValidateGrantScope. | matching malformed FactGrant fixture rejected at decode. |
| M1 · GRANT-REQUEST-DECODE | `TestApprovalGrantScopeDecode` / approval.Grant wrong-effect | `host/approval/grant_scope.go` — Return success after decoding Grant without calling ValidateGrantScope. | Workspace.Read with a canonical package scope rejected at decode. |
| M1 · GRANT-STRICT-KEYS | `TestApprovalGrantScopeDecode` / unknown-key | `host/approval/grant_scope.go` — Use json.Unmarshal in the Grant wire-alias decode instead of the strict decoder. | unknown nested field rejected. |
| M1 · GRANT-LEGACY-BYTES | `TestApprovalGrantScopeDecode` / ordinary-scope | `host/approval/grant_scope.go` — Trim or lowercase the decoded scope before assignment. | legacy case and whitespace bytes round-trip exactly. |
| M1 · EMPTY-ROOT | `TestPackageScopeContainsRejectsEmptyRoot` / empty root | `host/broker/package_scope_laws.go` — Remove the nonempty-root guard returning the old prefix-only result. | empty-root /x returns false. |
| M2 · WORKER-EXPIRED-CLASS | `TestPackageWorkerGrantSet` / expired-worker | `host/broker/package_scope_codec.go` — Ignore expired package grants in the classification scan. | expired package plus live worktree Write is refused. |
| M2 · WORKER-SECOND-ROOT | `TestPackageWorkerGrantSet` / two-roots | `host/broker/package_scope_codec.go` — Treat any canonical package scope as same-package during fact extraction. | Write@san and Delete@game are refused together. |
| M2 · WORKER-DUPLICATE | `TestPackageWorkerGrantSet` / duplicate | `host/broker/package_scope_codec.go` — Pass false for duplicate-scoped during fact extraction. | repeated Write grant for one root is refused. |
| M2 · WORKER-PROCESS | `TestPackageWorkerGrantSet` / process-grants | `host/broker/package_scope_laws.go` — OR ExecLong/worktree into the worker allowlist result. | zero-budget ExecLong grant is refused with a valid package grant. |
| M2 · WORKER-MINT-LINK | `TestPackageWorkerGrantSet` / mint-validation-order | `host/authority/mint.go` — Skip full-set validation before the existing staging guard. | invalid worker set gets its validation error before the staging refusal. |
| M2 · STATUS-MALFORMED | `TestEpisodeStatusListsPackageGrants` / malformed-reserved-row | `host/daemon/episode_context.go` — Restore the base behaviour: return the Capability decode error for the whole listing. | the valid sessions are listed and the malformed row is reported per row (see Controller amendments A3). |
| M2 · STATUS-LIST | `TestEpisodeStatusListsPackageGrants` / stored valid worker and lead | `host/daemon/episode_context.go` — After the Capability decode add the reserved-scope refusal from the resolver to the status path. | status returns both rows including the package scope with concrete spend. |
| M3 · VETO-MODULE-ROOT | `TestPackageScopeVetoes` / module-override | `host/broker/package_scope_preflight.go` — Drop the module-root/worktree equality check. | incompatible module root is refused. |
| M3 · VETO-ROOT-IDENTITY | `TestPackageScopeVetoes` / root-replaced | `host/broker/package_scope_preflight.go` — Compare root path alone and drop root identity equality. | same-spelling replacement root is refused on the next call. |
| M3 · VETO-PARENT-IDENTITY | `TestPackageScopeVetoes` / parent-replaced | `host/broker/package_scope_preflight.go` — Drop identity comparison of the recorded parent. | replaced parent holding the original leaf is refused. |
| M3 · VETO-NONCANONICAL | `TestPackageScopeVetoes` / alias-root | `host/broker/package_scope_preflight.go` — Accept EvalSymlinks output even when it differs from the grant path. | alias root is refused. |
| M3 · VETO-FOLLOW | `TestPackageScopeVetoes` / in-root-link | `host/broker/package_scope_preflight.go` — Use Stat in the component walk and omit the mode symlink veto. | in-root alias into sub is refused as a link before any following. |
| M3 · VETO-CACHE | `TestPackageScopeVetoes` / late-manifest | `host/broker/package_scope_preflight.go` — Skip nested manifest checks on a second request to a known preflight target. | manifest planted after a successful call blocks the next call. |
| M3 · VETO-RESERVATION | `TestPackageScopeVetoes` / reserved-subroot | `host/broker/package_scope_preflight.go` — Drop the reserved-subroot predicate while retaining the manifest check. | reserved unmanifested child is refused. |
| M3 · VETO-FOLD | `TestPackageScopeVetoes` / case-variant | `host/broker/package_scope_preflight.go` — Replace folded manifest/subroot name comparisons with byte equality. | case-variant nested entry is refused. |
| M3 · VETO-CREATE | `TestPackageScopeVetoes` / nested-manifest-create | `host/broker/package_scope_preflight.go` — Omit the depth>0 ailang.toml basename veto. | missing sub/ailang.toml target is refused while the root manifest is admitted. |
| M3 · VETO-PROTECTED | `TestPackageScopeVetoes` / prospective-protection | `host/broker/package_scope_preflight.go` — Supply protected=false to the pure source law. | protected missing write target is refused. |
| M4 · CHILD-FRAME | `TestPackageScopedFileOps` / frame | `host/broker/package_scope_tool.go` — Keep the original path in the JSON forwarded to the scoped child. | child wrote san/ok.ail and doubled san/packages is absent. |
| M4 · CHILD-ROOT | `TestPackageScopedFileOps` / root | `host/broker/package_scope_tool.go` — Render and invoke at the original worktree using the stripped request. | worktree/ok.ail is absent and san/ok.ail exists. |
| M4 · CHILD-EARLY-SPAWN | `TestPackageScopedFileOps` / outside-and-empty | `host/broker/package_scope_tool.go` — Obtain or build the policy-tool handler before preflight. | zero children including summary and PackageScopeDenied for outside, prefix lookalike, bare root and root slash. |
| M4 · CHILD-CACHED-PREFLIGHT | `TestPackageScopedFileOps` / cached-then-changed | `host/broker/package_scope_tool.go` — Skip preflight on an already-built child handler. | root swap, new link or nested manifest after success refuses with no additional spawn. |
| M4 · CHILD-KEYS | `TestPackageScopedFileOps` / wire-keys | `host/broker/package_scope_tool.go` — Ignore an unknown or case-aliased key and pass it through. | PATH alias, duplicate path and scope/flags injection refuse before spawn. |
| M4 · CHILD-OP | `TestPackageScopedFileOps` / wrong-operation | `host/broker/package_scope_tool.go` — Allow delete payloads under Workspace.Write. | scoped Delete under Write refuses before spawn. |
| M4 · CHILD-REBASE | `TestPackageScopedFileOps` / rebase | `host/broker/package_scope_tool.go` — Use raw worktree patterns when rendering the package policy. | pinned child denies rebased directory and ancestor forms but permits disjoint target. |
| M4 · CHILD-REPLY | `TestPackageScopedFileOps` / child-reply | `host/broker/package_scope_tool.go` — Drop the child reply and always report ok:true. | hard-link, over-transfer and non-unique edit refusals propagate and targets stay unchanged. |
| M4 · MATCHER-PARITY | `TestProtectedMatcherParity` / matched-and-control | `host/broker/exec_protected.go` — Remove NFC normalization in foldProtectedKey while retaining case fold. | composed/decomposed expected match differs from the real pinned child. |
| M5 · A2A-RECEIPT-KEY | `TestPackageA2ATaskScope` / three-distinct-receipts | `host/coordinator/coordinator.go` — Use legacy InvocationID for the receipt id after deriving a scoped id. | three same-task fixtures commit distinct records. |
| M5 · A2A-INFLIGHT-KEY | `TestPackageA2ATaskScope` / in-flight | `host/coordinator/coordinator.go` — Use episode+task alone in the in-flight map. | second root clears in-flight gate while same-root retry gets InFlightError. |
| M5 · A2A-LEGACY-KEY | `TestPackageA2ATaskScope` / lead-key | `host/coordinator/coordinator.go` — Add a synthetic empty-scope segment to legacy IDs. | lead's exact legacy receipt ID is preserved. |
| M5 · A2A-RENEWAL-KEY | `TestPackageA2ATaskScope` / replacement | `host/coordinator/coordinator.go` — Append grant expiry or budget to the scope discriminator. | changed expiry or budget for same-root credential reconciles without an extra effect intent. |
| M5 · A2A-REFUSAL-KEY | `TestPackageA2ARefusalUsesScopedID` / refusal log | `host/projection/projection.go` — Replace the scoped Call ID with the ordinary episode/task ID in the refusal log. | Logged refusal ID equals the attempted scoped receipt ID. |
| M2 · GATE-OMIT-WORKER-PROOF | `verify_ail.sh` / packageWorkerGrantAllowed | `packages/se-tools/se_tools/package_scope.ail` — Delete only the new ensures block and keep the module compiling. | required identity (packages/se-tools/se_tools/package_scope.ail, packageWorkerGrantAllowed) MISSING from verify.results[]. |
| M2 · GATE-OMIT-WORKER-ROW | `verify_ail.sh` / packageWorkerGrantAllowed_test_14 | `packages/se-tools/se_tools/package_scope.ail` — Delete the last worker row without lowering the named census. | packageWorkerGrantAllowed_test_14=MISSING. |
| M2 · GATE-OMIT-WORKER-BINDING | `TestLawRatchetHoldsAtHEAD` / worker-mirror | `design_docs/semantic-laws.json` — Delete ONLY the `packageWorkerGrantAllowed` identity from the package-scope binding's `laws` list, keeping the four S1 identities and the exported Go mirror (iteration 489: deleting the whole entry also unbinds the S1 laws and is not a specific kill). | worker mirror reported with no drift test and no exemption. |


## Acceptance and measured clean-tree baseline

Run gates individually from the apply parent or applicable checkpoint. The shell exports keep test artifacts in the disposable scratch directory and use the mission Go cache. G7 creates a fresh state directory on every run. Compare checked names against each checkpoint's additions and require its named mutation markers. The new name in a combined selector is required when the owning milestone ships. The other names are positive controls on the pristine tree. Execute the daemon legs on the controller's unsandboxed, isolated test rig. The rc readings for daemon tests below are instrumentation only.

~~~sh
mkdir -p .plan-scratch/tmp .plan-scratch/state-tests
export AILANG_BIN="$HOME/.pinned-ailang/v0.64.1/ailang"
export WORLD_PKG_AILANG_BIN="$AILANG_BIN"
export WORLD_TOOL_AILANG_BIN="$AILANG_BIN"
export GOCACHE="$HOME/.cache/ailang-mission-go"
export TMPDIR="$PWD/.plan-scratch/tmp"
export AILANG_STATE_DIR="$PWD/.plan-scratch/state-tests"
export AILANG_CACHE_DIR="$PWD/.plan-scratch/ailang-cache"
export GIT_OPTIONAL_LOCKS=0

# G1
go test -count=1 -v -run '^(TestApprovalGrantScopeDecode|TestApprovalImportsOnlyTheStandardLibrary|TestPackageScopeGrammar|TestPackageScopeLawDrift|TestPackageScopeContainsRejectsEmptyRoot)$' ./host/approval ./host/broker ./cmd/ailang-worldd

# G2
go test -count=1 -v -run '^(TestPackageWorkerGrantSet|TestPackageScopeIssuanceDisabled|TestMint_GrantsRoundTrip)$' ./host/authority

# G3
go test -count=1 -v -run '^(TestEpisodeStatusListsPackageGrants|TestEpisodeStatusReportsOnlyItsOwnEpisode|TestEpisodeStatusBudgetMatchesSeedGrants)$' ./host/daemon

# G4
go test -count=1 -v -run '^(TestPackageScopeVetoes|TestPackageScopedFileOps|TestProtectedMatcherParity|TestProtectedMatchFixturePinned|TestProtectedGrammar|TestProtectedRebase)$' ./host/broker

# G5
go test -count=1 -v -run '^(TestPackageScopeReservationAtomic|TestCredentialsSchemaMatchesCanonicalDDL|TestCredentialsMintAndRevokeBesideALiveWorldWriter)$' ./host/store

# G6
go test -count=1 -v -run '^(TestPackageScopeBindExactTriple|TestPackageScopeDescriptorStaysInert|TestAllowsUsesDecideAllFourDenials|TestBoundInvokerRefusesUndeclaredRequest|TestProposalDescriptorAgreementRefusals)$' ./host/broker ./host/transitionreg

# G7
AILANG_STATE_DIR="$(mktemp -d "$PWD/.plan-scratch/state-verify.XXXXXX")" ./scripts/verify_ail.sh

# G8
go test -count=1 -v -run '^(TestLawRatchetHoldsAtHEAD|TestModuleManifestRejectsStrayModule|TestModuleManifestEmptyAllowlistFailsLoudly)$' ./host/lawratchet ./host/verifygate

# G9
go test -count=1 -v -run '^(TestEpisodeStartDefaultGrantsAndAllowedTools|TestEpisodeToolEffectsMatchTheManifest|TestSessionNewPresetEqualsDeclaredEffects|TestSeToolsManifestPublishes|TestSeToolsPlansAdmittedByPlanLaw)$' ./cmd/ailang-worldd ./cmd/world-publish ./host/coordinator

# G10
go test -count=1 -v -run '^(TestSeToolsDescriptorLiveExactEight|TestSeToolsMCPEndToEnd|TestSeToolsA2AEndToEnd|TestCLIAgainstSeToolsDaemon)$' ./host/daemon ./cmd/ailang-worldd

# G11
go test -count=1 -v -run '^(TestPackageA2ATaskScope|TestPackageA2ARefusalUsesScopedID|TestEffectReplay|TestReplayCommittedInvocation|TestA2A_DenialMatrix)$' ./host/coordinator ./host/projection

# G12
go vet ./host/approval ./host/authority ./host/broker ./host/store ./host/daemon ./host/transitionreg ./cmd/ailang-worldd

# G13
(cd packages/se-tools && "$AILANG_BIN" ai-check --strict se_tools/package_scope.ail)

# G14
(cd packages/se-tools && "$AILANG_BIN" test --format json se_tools/package_scope.ail)
~~~

| Gate | Pristine result and exit condition |
|---|---|
| G1 | rc 0. Three controls ran (`TestApprovalImportsOnlyTheStandardLibrary`, `TestPackageScopeLawDrift`, `TestPackageScopeGrammar`). Both new names were absent. Require both at M1. |
| G2 | rc 0. Two controls ran, including all five S1 issuance/hydration staging arms. `TestPackageWorkerGrantSet` was absent. Require it at M2. |
| G3 | **UNINFORMATIVE UNDER SANDBOX** (daemon package). Diagnostic rc 0 with two existing status tests executed; the new name was absent. Require three named tests in the controller replay from M2. |
| G4 | rc 0 with the tool pin. Three existing tests ran, including 22 real-child matcher subtests. The initial rc 0 without `WORLD_TOOL_AILANG_BIN` skipped the real-child test. Require `TestPackageScopeVetoes` at M3 and both `TestPackageScopedFileOps` and `TestProtectedMatcherParity` at M4 with real-child rows. |
| G5 | rc 0. Two credentials-store controls ran. The future reservation test was absent. Require it in S2b. |
| G6 | rc 0. Five controls ran, including both staging test names. Preserve these through M5. Replace the staging selectors with their named S2b successors when that code ships. |
| G7 | rc 0 under isolated state. 39 modules, 16 core proofs, 42 kernel rows, 1,072 named se-tools rows across 20 modules. Package gate 9/9 and PUB011 `uncontracted_exports=3`. At M2 require 1,086 rows (amendment A5) and the new required proof by name. |
| G8 | rc 0. Three controls ran. Both module-manifest negative arms shared a counted 39-module pristine control. Run the new binding removal mutation at M2. |
| G9 | rc 0. Five V30 controls ran, including 19 plan-law subtests. Retain the lead and add worker checks in S2b. |
| G10 | **UNINFORMATIVE UNDER SANDBOX**. First run skipped all four without the tool pin. With both pins set the command returned diagnostic rc 1 at `listen tcp6 [::1]:0: bind: operation not permitted` in the daemon descriptor rig and CLI rig. Two of four names reached execution. The descriptor panic precluded the two later daemon tests. Controller re-runs all four outside the sandbox with both pins. |
| G11 | rc 0. Three existing controls ran. Both new A2A names were absent at base. Require both at M5. |
| G12 | rc 0, no diagnostics. |
| G13 | rc 0. Exact verified identities `packageSourceContains`, `packageSourceAllowed`, `packageEffectSelectable`, `packageStateAllowed`, 4 obligations, zero skipped/errors. Require `packageWorkerGrantAllowed` as identity 5 at M2. |
| G14 | rc 0. `tests` length 24, 31 total/31 passed with properties included. Require all 36 named tests by name at M2. Check `tests[]` separately from property results and the leading `→ Running tests` banner. |

### Pinned child fixture generation

Run this recipe from the repo root, after creating `.plan-scratch`. The output is pinned child stdout, with no JSON re-encoding. For M4 copy the measured `write.json` to `host/broker/testdata/package_scope_policy_write.json`. Assert G4's scoped write arm agrees with it after extracting the raw child reply, before adding any World metadata. No other child-output fixture is needed.

~~~sh
set -eu
pin="$HOME/.pinned-ailang/v0.64.1/ailang"
fx="$(mktemp -d "$PWD/.plan-scratch/child.XXXXXX")"
mkdir -p "$fx/home" "$fx/wt/packages/san"
printf 'security_mode = "restricted"\nallowed_caps = ["FS", "IO"]\nfs_sandbox = "%s"\ntimeout_ms = 8000\nfs_deny_write = []\nentry = "main"\n\n[budgets]\nFS = 0\n' "$fx/wt/packages/san" > "$fx/policy.toml"
(cd "$fx/wt/packages/san" && printf '%s\n' '{"op":"write","path":"ok.ail","content":"X\n"}' | env -i HOME="$fx/home" PATH=/usr/bin:/bin LANG=C LC_ALL=C "$pin" policy-tool --policy "$fx/policy.toml" > "$fx/write.json")
jq -e '.ok == true' "$fx/write.json"
cat "$fx/write.json"
~~~

The pristine run returned rc 0 and printed `true` followed by the three-line object with `"ok": true` (V17).

## Risks and boundaries

- Keep S3 read-only Check/CLI diagnostics, S4 checkpoint/lease, row 293 swarm preset, row 196 delegated minting, AILANG pin bumps and `tools/launchd/*` outside S2.
- Live activation is attended under D-WORLD-145 (V11). No milestone restarts a daemon, writes under `~/.ailang/`, changes an installed preset or republishes a package. Exercise in-process/unit tests or a fresh disposable test rig with all writable state under the worktree. If comparing any shared path before and after, use read-only `shasum -a 256` plus `wc -l` and record `absent` where applicable. Never seed or modify a sentinel outside the test worktree.
- Two workers may read each other's latest worktree data when granted Read. A trusted lead and external writers retain their separate authority. The preflight/child interval is subject to the design §8 concurrent trusted-writer caveat. A client with independent native filesystem writes is outside broker confinement. Make no claims based on TOCTOU measurements that were inferred in design R9.
- Controller re-runs daemon and socket legs. `host/daemon` `TestCommitInvocationReceiptIdentity` is the known row 265 flake (V11), outside the focused selectors. Normal merge validation uses the repo build and CI gates (V19).


## Controller amendments (iteration 489, after judge round 1 — sonnet PASS 79, 0 blocking)

The controller reproduced each finding below first-party before applying it. These amendments bind the executor and override the text above where they differ.

- **A1 · Sizing (judge finding 1).** M3 and M4 are each run as TWO executor runs on the cumulative tree, so no run exceeds ~250 changed lines: **M3a** pure path frame, `Lstat` walk and root/parent identity checks with their `TestPackageScopeVetoes` arms (VETO-MODULE-ROOT, VETO-ROOT-IDENTITY, VETO-PARENT-IDENTITY, VETO-NONCANONICAL, VETO-FOLLOW); **M3b** the nested-manifest, reserved-subroot, fold, create, cache and protected arms. **M4a** the scoped adapter and `TestPackageScopedFileOps` with the fixture; **M4b** `TestProtectedMatcherParity`. The JSON keeps five commit checkpoints; each a/b pair is committed as its own commit.
- **A2 · Gate placement (judge findings 2, 3).** Applied inline above (G2 at M1, G1 at M2). At the cumulative M5 tree the controller also runs `go build ./... && go vet ./... && go test ./...` outside the sandbox (CLAUDE.md verify gate); row 265's `host/daemon` `TestCommitInvocationReceiptIdentity` is the only known flake.
- **A3 · `episode status` (judge Q3(c); controller-measured).** A VALID stored worker row does not break the listing (controller re-ran the V16 probe outside the sandbox at `0f202d05`: rc 0, `sessions=2 … worker_scope=package:packages/san`). A MALFORMED stored reserved-scope row does: a stored `{"Effect":"Workspace.Read","Scope":"package:packages/san"}` beside a valid legacy session makes `episodeContextHandler.status` fail the whole call (`broker: Workspace.Read refuses op "episode_status": EpisodeContextUnavailable`, measured at `0f202d05`). So `TestEpisodeStatusListsPackageGrants` carries a SECOND arm, `malformed-reserved-row`: that malformed row plus a valid legacy session and a valid worker session; it must FAIL at base and pass after M2. **Controller choice (the design is silent; flag it if it is wrong):** the status listing lists every decodable session normally and reports the undecodable row as its own entry with its grants withheld and a typed per-row reason, never failing the whole listing and never echoing credential or host paths. Mutation STATUS-MALFORMED (table above) restores the base behaviour.
- **A4 · `TestProtectedMatcherParity` is NEW (judge finding 4).** It has no definition at `0f202d05` (`grep -rn "func TestProtectedMatcherParity" host/` → 0; control `TestProtectedMatchFixturePinned` at `host/broker/exec_protected_test.go:433`). "Preserve the existing test name as a control" refers to `TestProtectedMatchFixturePinned`.
- **A5 · Worker-law rows (judge finding 5).** Rows 13 and 14 added above; counts updated to 14 rows, 38 parsed package-scope rows and 1,086 se-tools named rows.
- **A6 · Binding mutation (judge finding 6).** GATE-OMIT-WORKER-BINDING now removes only the worker identity.
- **A7 · Scratch hygiene (judge finding 7).** `.plan-scratch/` is not git-ignored. Every run deletes it before finishing and before snapshotting (`rm -rf .plan-scratch`); nobody runs `git add -A` in this tree.
- **A8 · Scoped invocation ID (judge finding 8).** `coordinator.InvocationID(surface, episodeID, taskID)` (`host/coordinator/coordinator.go:136`) takes no grants, so M5 ADDS a helper (e.g. `ScopedInvocationID(surface, episodeID, taskID, scope string)`) that returns `InvocationID(...)` unchanged for an empty scope, and both the coordinator and the projection refusal log call it.

## Design findings for the controller

1. **Reservation transaction location.** V29 places the episode-keyed reservation in the world store, while §3.4 requires atomic credential and reservation persistence in the credentials transaction (V6, V11). Existing credential mint spans one credentials transaction. Confirm the authoritative store and atomicity mechanism before S2b. Include episode-lifetime retention and the §3.4 controller-added crash recovery in the confirmation.
2. **Final symlink wording.** §5 lists unlinking a final link as a valid target fact. §3.3a explicitly refuses every symlink component of the remainder (V11). M3 follows §3.3a's scoped preflight. Confirm the intended scoped-delete wording before rollout.
3. **Episode status reproduction.** The iteration 488 claim and the canonical stored-row probe differ (V5, V16). Controller should re-run the canonical probe and the judge's failing fixture outside the sandbox. The plan requires the valid package row to appear alongside other sessions and to report concrete spend.
4. **Replay adaptation.** Base replay constructs a Declared-only manifest without a request-ref check in the broker's tuple validation (V8). Make the archived selector descriptor identity/access and hashed request explicit in S2b. Preserve the legacy replay interpretation on plan bytes without the selector.

## Verification Log

Commands run at the apply parent. The gate commands above are also the commands for the measured baseline table. Each row below gives the command label and relevant literal hits or diagnostic readings.

| ID | Surface | Observed output |
|---|---|---|
| V1 | Apply parent and S1 deltas | `git rev-parse` printed `0f202d056716afc1f34893acc3278927b41fbca6` twice. Status `## HEAD (no branch)` with zero other lines before creating scratch. `git show --stat` reported `7 files changed, 338 insertions(+), 1 deletion(-)`; `6 files changed, 184 insertions(+), 10 deletions(-)`; `8 files changed, 317 insertions(+), 19 deletions(-)`; `1 file changed, 2 insertions(+)`. |
| V2 | S1 refusals to replace | `cmd/ailang-worldd/session.go:506` `IsReservedGrantScope(c.Scope)`; `host/authority/mint.go:142–143,223–224`, `allowance.go:50–51`, `resolver.go:155`; `host/authority/package_scope_test.go:18` `TestPackageScopeIssuanceDisabled`; `host/transitionreg/transitionreg.go:329–330`, `transitionreg_test.go:106` `TestPackageScopeDescriptorStaysInert`; `host/broker/confined.go:129,145` stages then defines `resolveFileSelector`; `broker.go:187` live guard and `package_scope_bind_test.go:165` zero intent/debit/handler assertion. |
| V3 | Approval decode gap and import direction | `host/approval/admit.go:62,101–102`, `request.go:57,178–182` define the two wire shapes and strict decode. The second grep printed only `request.go:178:func Decode` and `admit.go:92:func MintMatches`, zero `ValidateGrantScope` hits. `host/broker/package_scope_codec.go:30,56` is the corresponding codec control. Approval import guard `imports_test.go:24,27`; dependency filter printed `github.com/sunholo-data/ailang-world/host/approval` only. |
| V4 | Empty root outside proved domain | `host/broker/package_scope_laws.go:7–9` computes `prefix := root + "/"` then checks length/prefix. Go root `""` and path `"/x"` satisfy that expression. `packages/se-tools/se_tools/package_scope.ail:8` requires `length(root) > 0`. Drift loads and replays the source at `host/broker/package_scope_law_drift_test.go:12,14`. |
| V5 | Status decode and aggregation | `host/daemon/episode_context.go:141,179,190,195` hit status, credential list, Capability decode and concrete spend. `cmd/ailang-worldd/episode.go:160` hit `episode-status`; no CLI `case "status"` hit in that file. Direct probe in V16. |
| V6 | Attended CLI and credential transaction | `cmd/ailang-worldd/session_new.go:291,427,446,517,559,561` hits reuse, `terminalEpisodeLock`, credential open, resumed and started mint. `:730,737–738` parses then replaces an existing grant pair. `host/store/credentials.go:518,531,555,579,583` hits mint, `BeginTx`, `Commit` and the session insert. |
| V7 | Child invocation and protected harness | `host/daemon/workspace_layout.go:85,290` `sandboxRoot` and `checkLockCoverage`; `host/daemon/workspace.go:805,820,824,873,884,887` cache, rebasing, coverage and policy path `episodeID+".toml"`; `host/broker/handlers_ailang.go:428,626,656` Execute, env and child argv; `host/broker/exec_protected.go:50,218,241,261` parse, fold, match and rebase; `exec_protected_test.go:369,407,433` pinned reply helper and fixture test. |
| V8 | Selector, A2A namespace, debit and replay seams | `host/transitionreg/bind.go:74` sets `TransitionID: d.ID`; `host/broker/confined.go:126` checks declaration. `host/coordinator/coordinator.go:136,140,299–300,320` names episode/task key, task grammar, flight and receipt use. `host/daemon/workspace.go:64` episode regex. `host/projection/projection.go:368,396` client task ID and refusal log; `host/projection/mcp.go:152` host task ID. `host/coordinator/effectful.go:113,459,481,484` spend seed, plan byte check, replay grant and Declared-only manifest. The bounded replay grep hit tuple comparison and result ref but zero `RequestRef` checks. |
| V9 | Manifest/plan and V30 census inventory | `packages/se-tools/transitions.json:81,136,196` IDs and `:124,130,184,190,234,240` literal worktree. Plan builders `write.ail:121`, `edit.ail:123`, `delete.ail:125` emit `worktree`. Launch scopes `cmd/ailang-worldd/episode.go:146–149,152–153,156–162`. Six test hits are `episode_test.go:377,435`, `session_new_test.go:263`, `cmd/world-publish/setools_manifest_test.go:25`, `host/coordinator/setools_package_test.go:258`, `host/daemon/setools_descriptor_test.go:16`. E2E list hits in `host/daemon/setools_e2e_test.go:51,56` and `cmd/ailang-worldd/cliwalk_e2e_test.go:36,41`. |
| V10 | Proof anchors and enumeration | `scripts/verify_ail.sh:177,204,341–342,847,874,918` yielded `LEG1_MODULES`, package module, required proof entry, `SE_TEST_MODULES`, per-function row identity counts, and `EXACT_SE_TESTS=1072`. Host-awareness/tool allowlist hits at `cmd/ailang-worldd/hosts_awareness.go:11,250`, `mcp_stdio.go:416`, `episode.go:149,626`. |
| V11 | Ledger, reservation and link wording | `design_docs/world-mission.md:1114` `D-WORLD-145 \| OPEN` with default A and attended live activation; `:1122` iteration 488 record; `:6435` row 265 known flake. `w-package-scoped-grants.md:116` names the world store; `:257` preserves reservation for episode lifetime; `:306` forbids any symlink component; `:355–356` requires one credentials transaction; `:435` names unlink of a final link. |
| V12 | Tool pin and loopback scope | `host/broker/handlers_ailang_test.go:32,489` reads `WORLD_TOOL_AILANG_BIN`; `host/daemon/setools_e2e_test.go:156,798` and `cmd/ailang-worldd/cliwalk_e2e_test.go:89,137` hit `httptest.NewServer`. |
| V13 | Worker law base presence control | Bounded search returned `package_scope.ail:7:export func packageSourceContains`, `confined.go:52,58` selector validator and `transitionreg.go:329` staging. Zero `packageWorkerGrantAllowed` matches. |
| V14 | Measured test counts and tracked diff | `3,2,2,3,2,5,3,5,3` top-level PASS markers for G1,G2,G3,G4,G5,G6,G8,G9,G11 respectively; G3 **UNINFORMATIVE UNDER SANDBOX**. `wc -l` counted 22 pinned matcher subtests. G7/G8/G9/G10/G11/G12 rc `0/0/0/1/0/0`. G10 **UNINFORMATIVE UNDER SANDBOX**. `git diff --stat HEAD` printed zero lines alongside these positive controls. |
| V15 | Pinned language reference | `ailang prompt` rc 0, first heading `AILANG v0.16.20 - AI Teaching Prompt (with IFC Labels + Output Discipline)`, Contracts & Verification and Testing sections present. `ailang prompt --version-active` rc 0, `v0.16.20`. G7 header identified binary `AILANG v0.64.1`. |
| V16 | Stored canonical package-row probe | Exact command and scratch probe below. Diagnostic rc 0. `planner_status_probe_test.go:18: sessions=2 legacy_scope=worktree worker_scope=package:packages/san`. Existing `TestEpisodeStatusBudgetMatchesSeedGrants` ran in same invocation. **UNINFORMATIVE UNDER SANDBOX**. The output is useful for identifying the fixture that must be reconciled with the iteration 488 report. |
| V17 | Raw child reply | Ran the **Pinned child fixture generation** command above. rc 0, stdout `true` then `{` / `  "ok": true` / `}` on separate lines. |
| V18 | Existing plan-byte rows | Command below. Three first positive plan rows at write.ail:207, edit.ail:213 and delete.ail:209 carry the literal worktree scope. |
| V19 | Supporting integration anchors | Commands and hits below for task mint, concrete spend, ratchet scope, Quickstart and merge gate. |

~~~sh
# V1
git rev-parse HEAD origin/dev
git status --porcelain=v1 -b --untracked-files=all
git show --stat 218f55e1 dc011019 604dc522 80164937

# V2
rg -n 'hasReservedGrantScope|errReservedGrantScope|IsReservedGrantScope\(c.Scope\)|func TestPackageScopeIssuanceDisabled|S1 staging' host/authority/{mint,allowance,resolver,package_scope_test}.go cmd/ailang-worldd/session.go host/transitionreg/transitionreg.go
rg -n 'func TestPackageScopeDescriptorStaysInert|staging refusal|S1 sends|func .*resolveFileSelector|IsReservedGrantScope\(req.Scope\)' host/{transitionreg/transitionreg_test,broker/package_scope_bind_test,broker/confined,broker/broker}.go

# V3
rg -n 'type (FactGrant|Grant) struct|func Decode|dec.Decode|DisallowUnknownFields|func TestApprovalImportsOnlyTheStandardLibrary|return strings.Contains\(first|func ValidateGrantScope|func .*Capability.*UnmarshalJSON' host/approval/{admit,request,imports_test}.go host/broker/package_scope_codec.go
rg -n 'ValidateGrantScope|^func Decode|^func MintMatches' host/approval/{admit,request}.go
GOCACHE="$HOME/.cache/ailang-mission-go" TMPDIR="$PWD/.plan-scratch/tmp" go list -deps ./host/approval | awk '/^github.com\/sunholo-data\/ailang-world\/host\/(approval|broker)$/ {print}'

# V4
rg -n 'func PackageSourceContains|prefix := root|return len\(path\)|func TestPackageScopeLawDrift|sketchtest\.(Load|Replay)|requires \{ length\(root\)' host/broker/package_scope{_laws,_law_drift_test}.go packages/se-tools/se_tools/package_scope.ail

# V5
rg -n 'func .*status\(|ListEpisodeSessions|Unmarshal\(\[\]byte\(row.GrantsJSON\)|spend\[store.EffectKey|func TestEpisodeStatus' host/daemon/episode_context{,_test}.go
rg -n 'episode-status|case "status"' cmd/ailang-worldd/episode.go

# V6
rg -n 'func .*Mint|BeginTx\(|\.Commit\(|session_credentials \(' host/store/credentials.go | head -40
rg -n 'reuse|Proceed|MintStarted|MintResumed|authority.Mint\(|openCredentials|episodeLock|resolveGrants|validat.*[Rr]euse' cmd/ailang-worldd/session_new.go | tail -46
rg -n 'extra, err := parseGrants|if grants\[i\]\.Effect == e\.Effect|grants\[i\] = e|terminalEpisodeLock|Proceed\?' cmd/ailang-worldd/session_new.go
rg -n 'const CredentialsBindingWriteVersion|func \(c \*Credentials\) mintSession|INSERT INTO session_credentials|tx.Commit' host/store/credentials.go | head -15

# V7
rg -n 'func .*\b(Execute|invokePolicyTool|childEnv|buildAilangHandler|episodeHandler|sandboxRoot)\b|policyToolRequestKeys|policy-tool", "--policy|RebaseProtectedForSandbox|policyPath :=|cached.root == sandbox|checkLockCoverage\(episodeID' host/broker/{handlers_ailang,exec_protected}.go host/daemon/{workspace,workspace_layout}.go
rg -n 'func (policyWriteOnce|protectedWriteRefused|TestProtectedMatchFixturePinned|ParseProtectedPatterns|matchProtected|foldProtectedKey)' host/broker/exec_protected{,_test}.go

# V8
rg -n 'func .*Request|checkDeclared\(req\)|TransitionID:|func Allows|func .*invoke\(|Replay|spendKey|HashBytes\(payload\)|reqRef' host/broker/{confined,broker,decide}.go host/transitionreg/bind.go | head -70
rg -n 'EffectSpend\(|GROUP BY|TaskID:|func .*InvocationID|func .*invocationID|reconcileCommitted' host/store/journal.go host/coordinator/{effectful,coordinator}.go host/projection/{projection,mcp}.go | tail -34
rg -n 'validTaskID|func InvocationID|id := InvocationID|LoadOrStore\(id|GetReceipt\(ctx, id\)' host/coordinator/coordinator.go
rg -n 'episodeIDPattern\s*=|InvocationID\(coordinator.SurfaceA2A|TaskID: params.ID|TaskID: task' host/daemon/workspace.go host/projection/{projection,mcp}.go
rg -n 'manifest := broker.Manifest|re-run plan differs|broker.ReplayGrant|s.invokeReplay\(|rec.Effect != req.Effect|requestHash\(' host/coordinator/effectful.go host/broker/broker.go
sed -n '424,481p' host/broker/broker.go | rg -n 'invokeReplay|RequestRef|rec.Effect|rec.Scope|rec.ResultRef|s.next\+\+'
sed -n '472,496p' host/coordinator/effectful.go | rg -n 'er.Scope|manifest|\.Bind|requestEffect'

# V9
rg -n 'func (TestEpisodeStartDefaultGrantsAndAllowedTools|TestEpisodeToolEffectsMatchTheManifest|TestSessionNewPresetEqualsDeclaredEffects|TestSeToolsManifestPublishes|TestSeToolsPlansAdmittedByPlanLaw|TestSeToolsDescriptorLiveExactEight|TestCLIAgainstSeToolsDaemon)|var worldToolAccess|var .*ToolNames|\{"ailang-(write|edit|delete)"' cmd/ailang-worldd/{episode,episode_test,session_new_test,cliwalk_e2e_test}.go cmd/world-publish/setools_manifest_test.go host/coordinator/setools_package_test.go host/daemon/{setools_descriptor_test,setools_e2e_test}.go
rg -n 'worktree"|worktree-file' packages/se-tools/se_tools/{write,edit,delete}.ail | cut -c1-160 | head -20
rg -n 'WorkspaceRead|EffectAilangDiscover|\{"ailang-(write|edit|delete)"' cmd/ailang-worldd/episode.go | head -18
rg -n '"id": "ailang-(write|edit|delete)"|"scope": "worktree"' packages/se-tools/transitions.json | head -11

# V10
rg -n '^LEG1_MODULES=|package_scope\.ail|^REQUIRED_VERIFIED|^SE_TEST_MODULES|packageSourceContains=|^EXACT_SE_TESTS=' scripts/verify_ail.sh
rg -n 'ailang-delete|func allowedTools' cmd/ailang-worldd/{hosts_awareness,mcp_stdio,episode}.go | cut -c1-234

# V11
rg -n 'TestCommitInvocationReceiptIdentity|D-WORLD-145 \| OPEN' design_docs/world-mission.md | cut -c1-260
rg -n '3\.3a Path frame|refuses any symlink|including an unlink of a final link|Persist the reservation and grant|both validated at this site|attended activation under the' design_docs/planned/w-package-scoped-grants.md | cut -c1-240
rg -n 'V29 \||Persist the reservation and grant|together in the credentials transaction|refuses any symlink|including an unlink of a final link' design_docs/planned/w-package-scoped-grants.md | cut -c1-245
rg -n '^\| D-WORLD-145 \| OPEN' design_docs/world-mission.md | sed -E 's/^(.*D-WORLD-145 \| OPEN \|).*Default if unanswered: A.*(activation on the live daemon stays attended).*/\1 Default if unanswered: A; \2/'
rg -n 'reservation record in the world store|together in the credentials transaction|any symlink component|unlink of a final link|retain.*reservation|Retain the reserved root' design_docs/planned/w-package-scoped-grants.md
rg -n '^265\.' design_docs/world-mission.md | cut -c1-245

# V12
rg -n 'func toolBinary|toolBinEnv =|WORLD_TOOL_AILANG_BIN|httptest.NewServer' host/broker/handlers_ailang_test.go host/daemon/setools_e2e_test.go cmd/ailang-worldd/cliwalk_e2e_test.go | head -24

# V13
rg -n 'packageWorkerGrantAllowed|packageSourceContains|validateFileSelector|S1 staging' packages/se-tools/se_tools/package_scope.ail host/broker/confined.go host/transitionreg/transitionreg.go

# V14
rg -c '^--- PASS:' .plan-scratch/G{1,2,3,4,5,6,8,9,11}.log
rg -n '^\s*--- PASS: TestProtectedMatchFixturePinned/' .plan-scratch/G4.log | wc -l
rg -n '.' .plan-scratch/G{7,8,9,10,11,12}.rc
git diff --stat HEAD

# V15
"$AILANG_BIN" prompt
"$AILANG_BIN" prompt --version-active
~~~


### V16 reproduction

Run from the apply parent with only disposable scratch. The Go overlay adds the test without modifying the checkout. The controller applies the same test to an unsandboxed fixture.

~~~sh
mkdir -p .plan-scratch/tmp
cat > .plan-scratch/status_probe_test.go <<'GO'
package daemon

import (
 "testing"
 "github.com/sunholo-data/ailang-world/host/store"
)

func TestPlannerStoredPackageEpisodeStatus(t *testing.T) {
 d := newReportSeed(t).d
 h := episodeContextHandler{d: d, episode: "ep-a"}
 contextSession(t, d, h.episode, 100, 200, nil, contextGrant("Workspace.Read","worktree",5,200))
 if err := testCreds(t,d).MintSession(boundedTestContext(t),store.SessionRow{
  CredentialID: "planner-package", EpisodeID: h.episode, CreatedAt: 110, ExpiresAt: 200,
  GrantsJSON: `[{"Effect":"Workspace.Write","Scope":"package:packages/san","ExpiresAt":200,"Budget":4}]`,
 }); err != nil { t.Fatal(err) }
 got, raw := contextStatus(t,h)
 if len(got.Sessions) != 2 || len(got.Sessions[1].Grants) != 1 || got.Sessions[1].Grants[0].Scope != "package:packages/san" { t.Fatalf("unexpected status: %s", raw) }
 t.Logf("sessions=%d legacy_scope=%s worker_scope=%s", len(got.Sessions),got.Sessions[0].Grants[0].Scope,got.Sessions[1].Grants[0].Scope)
}
GO
printf '{"Replace":{"%s/host/daemon/planner_status_probe_test.go":"%s/.plan-scratch/status_probe_test.go"}}\n' "$PWD" "$PWD" > .plan-scratch/status-overlay.json
AILANG_BIN="$HOME/.pinned-ailang/v0.64.1/ailang" GOCACHE="$HOME/.cache/ailang-mission-go" TMPDIR="$PWD/.plan-scratch/tmp" go test -count=1 -v -overlay .plan-scratch/status-overlay.json -run '^(TestPlannerStoredPackageEpisodeStatus|TestEpisodeStatusBudgetMatchesSeedGrants)$' ./host/daemon
~~~

### V18 · Existing plan-byte rows

~~~sh
awk '/^export func main\(/{print FILENAME ":" FNR ":" $0; getline; getline; getline; print FILENAME ":" FNR ":" $0}' packages/se-tools/se_tools/{write,edit,delete}.ail
~~~

Observed string pairs in `write.ail:204,207`, `edit.ail:210,213`, and `delete.ail:206,209`. Each first `main` pair expects `"scope":"worktree","cost":1` for its file operation. In S2b the matching `main_test_1` row in each module must enforce the new selector scope.

### V19 · Supporting integration anchors

~~~sh
rg -n 'mintTask\(|mintTask:|TaskID: task' host/projection/{mcp,projection}.go
rg -n 'spent := spend\[store.EffectKey|"scope": \["host/approval/|func Candidates|TestSeToolsQuickstartPayloadsVerbatim|go build ./\.\.\.|go test ./\.\.\.' host/coordinator/effectful.go design_docs/semantic-laws.json host/lawratchet/lawratchet.go host/daemon/setools_e2e_test.go CLAUDE.md
~~~

Observed `host/projection/mcp.go:148,152` calls the host task mint and passes the task ID. `host/projection/projection.go:214` installs `mintMCPTask`. `host/coordinator/effectful.go:119` keys spend by effect and scope. `design_docs/semantic-laws.json:57` includes `host/approval/*.go` in the ratchet scope and `host/lawratchet/lawratchet.go:123` names its candidate scan. `host/daemon/setools_e2e_test.go:624,626` hits the Quickstart payload test. `CLAUDE.md:21–22` names the pinned verification, build and test merge gates.
