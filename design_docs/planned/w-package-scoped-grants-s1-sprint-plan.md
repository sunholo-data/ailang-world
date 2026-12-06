# Row 291 — Package-scoped grants S1 sprint plan

Iteration 487 · planner `codex:gpt-6.2-sol` · design r2 · scope vocabulary and laws.

**Apply parent** `a5bbfd69350904edeafba355bfde20721466b1d1` (clean detached HEAD). Implement [design r2](w-package-scoped-grants.md) §6 S1, using §3.1 for grant syntax, §3.2 for binding, §3.3a for the path-frame rows and §5 for the four law identities. The [repo instructions](../../CLAUDE.md) and [coding standards](../coding-standards.md) govern verification and mutations.

## Milestones

| Checkpoint | Increment estimate | Cumulative changed lines | Exact incremental files |
|---|---:|---:|---|
| M1 · Grant grammar and issuance refusals | +230/−3 | 233 | `cmd/ailang-worldd/session.go`, `cmd/ailang-worldd/package_scope_test.go`, `host/broker/package_scope_codec.go`, `host/authority/mint.go`, `host/authority/allowance.go`, `host/authority/resolver.go`, `host/authority/package_scope_test.go` |
| M2 · AILANG contracts, Go mirrors and verification censuses | +250/−4 | 487 | `packages/se-tools/se_tools/package_scope.ail`, `host/broker/package_scope_laws.go`, `host/broker/package_scope_law_drift_test.go`, `design_docs/semantic-laws.json`, `scripts/verify_ail.sh`, `host/verifygate/module_manifest_gate_test.go` |
| M3 · Bind-time selector and exact triples | +270/−12 | 769 | `host/broker/decide.go`, `host/broker/confined.go`, `host/broker/broker.go`, `host/broker/package_scope_bind_test.go`, `host/transitionreg/bind.go`, `host/transitionreg/transitionreg.go`, `host/transitionreg/transitionreg_test.go` |

Use one executor run per checkpoint on the cumulative tree. Run the milestone's gates and named mutations before moving to the next checkpoint. Repeat the acceptance list on the cumulative M3 tree. The implementation estimate is 769 changed lines with an 850-line planning cap.

### M1 · Grant grammar and issuance refusals

- Share one decoder validation rule between `parseGrant` and JSON decoding of `broker.Capability`. Preserve the existing wire fields and decode behavior for other scopes, including `history`, `skills`, `episode` and literal `worktree`. Keep the first `=` and **last** `:` split so `Workspace.Write=package:packages/san:20` round-trips with exact scope bytes and budget.
- For the reserved package namespace, require the exact byte prefix `package:`, the exact effect `Workspace.Write` or `Workspace.Delete`, and one or more slash-separated components matching `[a-z0-9][a-z0-9_-]*`. Check the 64-byte component and 256-byte directory limits inclusive. Refuse aliases, empty or dot components, leading/trailing slash, backslash, colon/volume forms, uppercase, whitespace and non-ASCII in the directory. An alternate spelling of the reserved prefix must refuse instead of falling through as an unrelated literal. Preserve accepted scope bytes through decode and re-encode. Reserve `worktree-file` for requirements only.
- `parseGrant` can construct a valid package candidate. The existing `parseGrants` entry used by session mint, session new and preset resolution refuses that candidate before an operator prompt or write. The typed authority entry points also refuse it before durable or token side effects, covering `mintRecorded`, `MintFromAllowance` and `MintOperatorStart`. Leave `unmarshalGrants` able to decode the candidate and refuse a resolved credential containing a reserved scope in `ResolveContext`. These refusals apply even if such a grant has expired. Use a single reserved-scope classification with the CLI and authority boundaries applying it. No credential schema or mint workflow change is needed.
- Checkpoint gates G1, G3 and G5. Match the M1 mutations below against the actual parsing and issuance entry points.

### M2 · AILANG contracts, Go mirrors and verification censuses

- Add a pure `se_tools/package_scope` module, with the four exported §5 functions and their `requires` where needed, `ensures` and named inline test rows. The prefix law uses the measured separator and non-empty-remainder formulation below. `packageSourceAllowed` is `contains && !protected && !nested && regularTarget`. The booleans are decoded operation facts. `packageEffectSelectable` admits only Write/Delete paired with literal `worktree` or a parser-validated canonical package scope. `packageStateAllowed` requires both binding and identity match, then checks the checkpoint subtree or the exact lease-name fact for that target kind. A source kind fails the state law.
- Keep lexical checks in the pure law. It asserts no filesystem identity, symlink, nested-package, or protection fact on its own. §5 supplies the abstract `regularTarget` fact, including a proposed valid new file. S2 owns all operation-specific facts and §3.3a preflight. Include a pure Go remainder operation guarded by containment and test that it strips exactly one prefix. No file operation calls it in S1.
- Mirror the four laws in `host/broker/package_scope_laws.go`. Use `sketchtest.Load` on the actual package file with module `se_tools/package_scope`, then `Pick` the four identities and `Replay` each parsed row through a typed mirror adapter. Follow `isLoopbackHost` in [worlddapi.ail](../sketches/worlddapi.ail) and [sketch_laws_test.go](../../host/broker/sketch_laws_test.go). Bind the new dedicated test file and the four named identities in `design_docs/semantic-laws.json`. Add the mirror file to `ratchet.scope` so deleting its binding is caught by the existing CI law ratchet. The dedicated test file prevents a different binding from satisfying the ratchet's name lookup. Require all four laws and both outcomes per law, with 24 parsed rows as an instrument-health floor.
- Update the design's AILANG enumeration sites in `scripts/verify_ail.sh`: `LEG1_MODULES` 38 → 39, `REQUIRED_VERIFIED` with the four names under the new module, and Leg 2b `SE_TEST_MODULES`, `SE_TESTS` and `EXACT_SE_TESTS`. Add the planned `6 + 5 + 6 + 7` named rows for 1,072 tests across 20 se-tools modules. Keep the kernel totals at 16 proofs and 42 named tests. In `host/verifygate/module_manifest_gate_test.go`, update the independent isolated-copy check to 41 files / 39 AILANG files, the pristine digest file count to 41, the checked banner and stray-module ai-check count to 39, and the empty-allowlist fixture's literal list. The World core package's hashes and golden are outside this module census.
- Checkpoint gates G1, G4, G5, G6, G8 and G9. Run the named proof and row-loss mutations in a scratch copy. G6 is green at base when run with an isolated `AILANG_STATE_DIR` (controller note below); without it, shared-state pollution reds it.

### M3 · Bind-time selector and exact triples

- Let `broker.Allows` evaluate the selector only for a cost-zero Write/Delete requirement against the captured grants. Use the same parsed package spelling and existing expiry/budget semantics. Ordinary requirements keep exact scope equality and their existing denial ordering. A `package:` grant provides no authority for a literal `worktree` requirement.
- Pass the transition ID from the trusted registry snapshot through the in-memory `broker.Manifest` envelope. Keep the descriptor and plan wire formats. The selector shape validator admits only `ailang-write` or `ailang-edit` with Write and `ailang-delete` with Delete, each with a matching cost-zero selector access requirement and exactly one cost-one selector declaration. Other IDs, effects, costs and extra declarations refuse. The exact declaration check runs on the original (effect, scope, cost) triple before any resolution.
- The private bound resolver instantiates the original selector request from the bound credential facts and preserves effect and cost. It selects only eligible concrete scopes, preserves the exact canonical bytes and uses the existing exact `Decide` against the instantiated request. An expired candidate can't supply or switch worker authority. For ambiguous matching scopes (including a mixed package and worktree grant), refuse in the selector fixture. Full-set worker validation and durable spend belong to S2. A request cannot choose the transition ID or replace the selector with a supplied concrete scope. Its payload is outside the selector's inputs.
- Keep selector resolution independently testable without dispatch. The live descriptor validator refuses the reserved selector and concrete package scopes at admission while S1 is staged. No checked-in descriptor uses either. The live broker invocation boundary also refuses both reserved forms before intent, debit or handler dispatch, including direct `Session.Invoke`; ordinary requests use the established path. Once S2 activates the selector, it will replace the staging refusals with the built-in shape check at descriptor validation and the scoped dispatch path. Keep replay behavior unchanged in S1.
- Checkpoint gates G1–G5 and G7, plus the M3 mutations. Use a synthetic built-in descriptor envelope for positive selection and spy handlers with a temporary store to establish that reserved-form live requests invoke nothing.

## Named AILANG law rows

The compiler emits `<function>_test_<ordinal>`. Keep the order below and replay those same values from source on the Go side. A mutation named in this table changes one function body at a time, keeping its `ensures` and test expectations intact. The equivalent Go mutation must fail the corresponding parsed row when the same decision is implemented there.

| Law and row | Input and expected result | Mutant killed by that row |
|---|---|---|
| `packageSourceContains_test_1` | `packages/san`, `packages/san/x` → true | `CONTAINS-REQUIRE-TWO-LEVELS` requires a slash inside the remainder. |
| `packageSourceContains_test_2` | `packages/san`, `packages/san-extra/x` → false | `CONTAINS-DROP-SLASH` matches the root bytes alone. |
| `packageSourceContains_test_3` | `packages/san`, `packages/san` → false | `CONTAINS-ALLOW-ROOT` accepts equality. |
| `packageSourceContains_test_4` | `packages/san`, `x` → false | `CONTAINS-ALLOW-BARE` treats an already package-relative argument as worktree-relative. |
| `packageSourceContains_test_5` | `packages/san`, `packages/san/packages/san/x` → true | `CONTAINS-BAN-REPEATED-ROOT` rejects a real descendant solely because its remainder begins with the same directory segments. |
| `packageSourceContains_test_6` | `packages/san`, `packages/san/` → false | `CONTAINS-DROP-NONEMPTY` accepts a raw empty remainder. |
| `packageSourceAllowed_test_1..5` | In order, `(true,false,false,true)` → true, then flip exactly one of contains, protected, nested, regularTarget in that order → false for each. | `SOURCE-DENY-ALL`, `SOURCE-DROP-CONTAINS`, `SOURCE-DROP-PROTECTED`, `SOURCE-DROP-NESTED`, `SOURCE-DROP-REGULAR`, respectively. |
| `packageEffectSelectable_test_1..6` | In order, Write/worktree/false → true, Delete/package:packages/san/true → true, Write/package:packages/san/true → true, Read/worktree/false → false, Delete/package:Packages/san/false → false, Delete/worktree-file/false → false. | `SELECT-DROP-WORKTREE`, `SELECT-DROP-DELETE`, `SELECT-WRITE-WORKTREE-ONLY`, `SELECT-ANY-EFFECT`, `SELECT-TRUST-PREFIX`, `SELECT-ALLOW-SELECTOR-GRANT`, respectively. |
| `packageStateAllowed_test_1..7` | Matching bound checkpoint and exact bound lease → true (1–2). Missing binding, different identity, checkpoint outside tree even with lease-name fact, inexact lease even with checkpoint-tree fact, source kind with both target facts → false (3–7). | `STATE-DROP-CHECKPOINT`, `STATE-DROP-LEASE`, `STATE-DROP-BOUND`, `STATE-DROP-IDENTITY`, `STATE-LEASE-FACT-ON-CHECKPOINT`, `STATE-CHECKPOINT-FACT-ON-LEASE`, `STATE-ANY-KIND`, respectively. |

The repeated-root row describes a valid worktree-relative descendant. The Go path-frame arm additionally expects `packages/san/x` → `x` and `packages/san/packages/san/x` → `packages/san/x`, stripping one prefix in both cases. Treating the first input as already child-relative would create the doubled worktree path measured in V31. S1 tests the pure rewrite only. S2 asserts that the child receives the rewritten argument and that the wrong filesystem target is absent.

## Named Go and gate mutations

Run each negative arm and restore before the next. Record the single failing assertion and the pristine rerun. A compile error, missing test or unrelated gate failure earns no mutation kill. Existing regression tests below remain controls for their established behavior.

| Checkpoint and test | Assertion | Isolated mutant and expected failure |
|---|---|---|
| M1 · `TestPackageScopeGrammar` | CLI and JSON agree for Write and Delete. The CLI literal has two colons, JSON preserves the literal scope, and budget survives serialization. Existing `history` and `skills` decode and round-trip. | `GRAMMAR-FIRST-COLON` splits at the first colon and fails the canonical CLI case. `GRAMMAR-REWRITE-SCOPE` loses exact scope bytes. `GRAMMAR-RESERVED-ONLY` rejects a legacy scope and fails its round-trip. |
| M1 · `TestPackageScopeGrammar` | Both decoders refuse cleaned aliases, uppercase or non-ASCII, invalid first byte, absolute/volume and backslash forms, empty components, dot segments, wrong effect and the selector as an issued scope. Accept 64 bytes per component and 256 bytes total, refuse 65 and 257 independently. | `GRAMMAR-CLEAN`, `GRAMMAR-FOLD`, `GRAMMAR-UNICODE`, `GRAMMAR-LEADING-PUNCT`, `GRAMMAR-NORMALIZE-SEPARATOR`, `GRAMMAR-SKIP-EMPTY`, `GRAMMAR-ANY-EFFECT`, `GRAMMAR-ISSUE-SELECTOR`, `GRAMMAR-COMPONENT-LIMIT` and `GRAMMAR-TOTAL-LIMIT` fail their respective per-decoder refusal or boundary assertions. `GRAMMAR-JSON-BYPASS` fails the JSON lookalike row independently of CLI parsing. |
| M1 · `TestPackageScopeGrammar` and `TestPackageScopeIssuanceDisabled` | Candidate syntax succeeds, the CLI list path refuses, and each typed mint path refuses before side effects. An injected persisted candidate resolves to denial, even after expiry of that grant within a still-live session. Ordinary mint/decode succeeds. | `ISSUE-CLI-BYPASS`, `ISSUE-RECORDED-BYPASS`, `ISSUE-ALLOWANCE-BYPASS`, `ISSUE-OPERATOR-BYPASS`, `ISSUE-RESOLVER-BYPASS` remove the indicated refusal and fail its named refusal assertion. Use properly initialized fixtures so a missing fixture cannot substitute for the refusal. |
| M2 · `TestPackageScopeLawDrift` | Parsed results match all four Go functions and the pure frame rewrite strips once. It refuses the lookalike, both empty remainders and bare input. | `CONTAINS-DROP-SLASH` fails parsed row 2. `SOURCE-DROP-PROTECTED` fails source row 3. `SELECT-TRUST-PREFIX` fails selector row 5. `STATE-DROP-IDENTITY` fails state row 4. `FRAME-PASS-THROUGH` fails `packages/san/x` → `x`. `FRAME-STRIP-REPEATEDLY` fails the repeated-root rewrite. `DRIFT-DROP-LAW` removes one mirror/Pick entry or renames the corresponding source law, failing the exact law-set/required-law assertion. |
| M2 · `TestLawRatchetHoldsAtHEAD` | The new scanned Go functions have a parsed source binding. | `RATCHET-REMOVE-BINDING` deletes the new inventory binding alone and fails the missing-drift diagnostic for the scanned mirror file. `RATCHET-LOSE-SCOPE` removes the file from ratchet scope when running the binding-deletion control, making that control fail to observe its required diagnostic. |
| M2 · Pinned verify gate | The law module is swept with all four verified identities and all 24 independent named test identities. | `GATE-OMIT-MODULE` drops the allowlist entry and produces the module diff. `GATE-DROP-CONTRACT` removes one `ensures` and produces the missing identity diagnostic. `GATE-DROP-ROW` removes the final containment row and produces `packageSourceContains_test_6=MISSING`. Assert these particular diagnostics before Leg 3. |
| M2 · `TestModuleManifestRejectsStrayModule`, `TestModuleManifestEmptyAllowlistFailsLoudly` | An isolated stray file is refused by name before any ai-check. Removing the whole list emits its dedicated empty-list guard. The independent census covers the module added in M2. | `GATE-STRAY-MODULE` adds a file to the isolated tree. `GATE-EMPTY-LIST` empties its manifest. `GATE-STALE-PRISTINE-COUNT` leaves 38 in the independent banner and fails the pristine diagnostic. |
| M3 · `TestPackageScopeBindExactTriple` | A synthetic built-in selector uses a live matching Write or Delete grant, with worktree and canonical package positive controls. It refuses a bad shape, wrong ID, wrong or expired grant, malformed package bytes and ambiguous scope. Literal worktree access stays exact. | `BIND-UNLISTED-ID`, `BIND-UNPAIRED-SELECTOR`, `BIND-EXTRA-DECLARATION`, `BIND-IGNORE-EXPIRY`, `BIND-ALLOW-MALFORMED`, `BIND-PICK-AMBIGUOUS` fail the respective refusal. `BIND-WIDEN-LITERAL` fails the literal worktree admission denial. |
| M3 · `TestPackageScopeBindExactTriple` | The original selector triple has to match. A concrete scope from the caller, a changed effect and a changed cost each refuse independently. Positive resolutions preserve exact effect and cost. The real invocation entry stops reserved requests before handler, intent or debit. | `BIND-CALLER-SCOPE` prefers a caller-supplied scope. `BIND-IGNORE-EFFECT` or `BIND-IGNORE-COST` drops that comparison. Each fails its own undeclared-triple assertion. `BIND-FORWARD-RESERVED` bypasses the staging refusal and fails the explicit boundary error and zero-handler/intent/spend assertion. |
| M3 · `TestPackageScopeDescriptorStaysInert` | Live descriptor validation refuses the reserved selector even for a built-in ID with otherwise correct access and declaration. Concrete package scopes also refuse. Registry binding copies the looked-up ID into the trusted envelope for an ordinary descriptor. | `BIND-PUBLISH-SELECTOR` or `BIND-PUBLISH-CONCRETE` removes the corresponding live check. `BIND-DROP-TRUSTED-ID` omits the ID and fails the envelope assertion. |
| M1/M3 · Existing CLI controls | `TestEpisodeStartDefaultGrantsAndAllowedTools`, `TestEpisodeToolEffectsMatchTheManifest`, `TestSessionNewPresetEqualsDeclaredEffects` witness the exact legacy grants, tool access and preset scopes. | `LEGACY-CHANGE-DEFAULT`, `LEGACY-CHANGE-ACCESS`, `LEGACY-CHANGE-PRESET` would respectively change a worktree grant's scope, the live write access triple or the preset Write scope. The corresponding exact comparison fires. |
| M1–M3 · Existing broker, registry and authority controls | Loopback replay pins the precedent. Existing broker tests pin denial ranks, exact declarations, grant recheck and malformed manifest refusal. Existing registry tests pin proposal equality and descriptor validation. Existing mint tests pin rejection of bad inputs and stored grant round-trip. | `LEGACY-LOOPBACK-PREFIX` admits `127.example.com`. `LEGACY-IGNORE-SCOPE` changes the broker scope denial; `LEGACY-SKIP-EXACT-BOUND`, `LEGACY-SKIP-GRANT`, `LEGACY-ALLOW-NEGATIVE-MANIFEST` fail the corresponding broker test. `LEGACY-SKIP-REQUIRED-CAPS`, `LEGACY-ALLOW-NEGATIVE-DESCRIPTOR` defeat proposal/descriptor guards and fail those rows. `LEGACY-MINT-EMPTY` and `LEGACY-MINT-CHANGE-ROUNDTRIP` fail the corresponding mint control. |

## Pinned verifier experiment

Loaded the language reference with `/Users/voightkampff/.pinned-ailang/v0.64.1/ailang prompt` before authoring the probe. The pin's `docs std/string` lists `startsWith`, `length`, `substring`, `endsWith`, `concat` and `stripPrefix`. Its builtin list also exposes `_str_startsWith`. All probe files were under `.scratch-plan/` and were removed.

| Scratch command and variant | Observed result |
|---|---|
| `ailang ai-check --strict prefix_contract.ail`, literal concat in postcondition | rc 1, check passed, `outcome=unproved`, one skipped. `Function "packageSourceContains" calls std/string.concat, but another loaded module (std/list) also defines "concat" and the verifier resolves callees by bare name`. It also reports the unencodable `list[a]` signature. |
| Same command, string interpolation in postcondition | rc 1, check passed, `outcome=unproved`, one skipped. `cannot encode ensures clause: unsupported construct in SMT encoding: unsupported application: $builtin.show([root])`. |
| Same command, bounded separator-and-length postcondition | **rc 0**, `outcome=verified`, one verified `packageSourceContains`, zero skipped/inconclusive/errors. |
| `ailang test --format json prefix_contract.ail`, bounded variant | rc 0, all six named inline rows passed, plus four contract properties. |
| Both commands against the slash-drop mutant `prefix_mutant.ail` | Both rc 1. `ai-check` reported a counterexample and the inline runner reported `packageSourceContains_test_2` failed with expected false, got true. |

For the proof use a nonempty root bounded to 256 characters with no trailing slash; canonical roots are ASCII, so this is also the byte bound. The tested postcondition equates the result with `startsWith(path, root) && length(path) > length(root) + 1 && substring(path, length(root), length(root) + 1) == "/"`. This is the slash-delimited strict descendant contract on canonical §5 inputs and also refuses the raw trailing-slash-only remainder. The bound removed the unbounded variant's overflow caveat. Keep the byte-exact Go prefix with the explicit non-empty remainder check. The named inline tests are the required fallback for the literal concatenated/interpolated formulation that the pin skips, and stay gated alongside the proven equivalent. If the equivalent proof fails in the integrated module, report its named diagnostic and use the named-row fallback for that law with an upstream verifier-gap reference before treating it as tests-only. Leave the other three proof identities required. Never count a skipped obligation as verified.

## Acceptance and measured clean-tree baseline

Every listed command was run against the base checkout before either plan file was written. Run the commands individually so a red leg leaves the other results observable.

~~~sh
pin=/Users/voightkampff/.pinned-ailang/v0.64.1/ailang
cache=/Users/voightkampff/.cache/ailang-mission-go

# G1 · New scope tests and CLI controls
GOCACHE="$cache" go test -count=1 -v \
  -run '^(TestPackageScopeGrammar|TestPackageScopeLawDrift|TestPackageScopeBindExactTriple|TestLoopbackLawSketchRows|TestEpisodeStartDefaultGrantsAndAllowedTools|TestEpisodeToolEffectsMatchTheManifest|TestSessionNewPresetEqualsDeclaredEffects)$' \
  ./host/broker ./cmd/ailang-worldd ./host/transitionreg

# G2 · Broker and registry controls
GOCACHE="$cache" go test -count=1 -v \
  -run '^(TestAllowsUsesDecideAllFourDenials|TestBoundInvokerRefusesUndeclaredRequest|TestBoundInvokerRequestStillRunsTheLandedPipeline|TestBindRefusesMalformedManifest)$' \
  ./host/broker
GOCACHE="$cache" go test -count=1 -v \
  -run '^(TestGuardedSessionRefusesUndeclaredEffect|TestGuardedSessionStillRequiresBrokerGrant|TestProposalDescriptorAgreementRefusals|TestDescriptorValidationRefusals)$' \
  ./host/transitionreg

# G3 · Typed issuance and mint controls
GOCACHE="$cache" go test -count=1 -v \
  -run '^(TestPackageScopeIssuanceDisabled|TestMint_RejectsBadInputs|TestMint_GrantsRoundTrip)$' ./host/authority

# G4 · CI law ratchet
GOCACHE="$cache" go test -count=1 ./host/lawratchet

# G5 · Vet
GOCACHE="$cache" go vet ./host/broker ./cmd/ailang-worldd ./host/transitionreg ./host/verifygate
GOCACHE="$cache" go vet ./host/authority ./host/lawratchet

# G6 · Pinned full AILANG gate (isolated state dir; controller-corrected, iteration 487)
iso=$(mktemp -d) && AILANG_STATE_DIR="$iso" GOCACHE="$cache" AILANG_BIN="$pin" WORLD_PKG_AILANG_BIN="$pin" ./scripts/verify_ail.sh

# G7 · New registry staging-refusal test
GOCACHE="$cache" go test -count=1 -v -run '^TestPackageScopeDescriptorStaysInert$' ./host/transitionreg

# G8 · Independent module census controls
GOCACHE="$cache" AILANG_BIN="$pin" WORLD_PKG_AILANG_BIN="$pin" go test -count=1 -v \
  -run '^TestModuleManifestRejectsStrayModule$' ./host/verifygate
GOCACHE="$cache" AILANG_BIN="$pin" WORLD_PKG_AILANG_BIN="$pin" go test -count=1 -v \
  -run '^TestModuleManifestEmptyAllowlistFailsLoudly$' ./host/verifygate

# G9 · Direct new AILANG proofs and named rows
(cd packages/se-tools && "$pin" ai-check --strict se_tools/package_scope.ail)
(cd packages/se-tools && "$pin" test --format json se_tools/package_scope.ail)
~~~

| Gate | Base result and executor criterion |
|---|---|
| G1 | rc 0. Four existing tests ran and passed. The three new names were absent and transitionreg reported no tests to run. Require the new and control test names to appear and pass at their checkpoints. |
| G2 | rc 0 and rc 0. All eight existing tests ran and passed. |
| G3 | rc 0. Both existing controls passed. Require the new name and all entry-point subtests after M1. |
| G4 | rc 0. Re-run with the isolated inventory deletion and require the specific uncovered-mirror diagnostic before restoring. |
| G5 | rc 0 and rc 0, no diagnostics. |
| G6 | **Controller-corrected: rc 0 at base with an isolated `AILANG_STATE_DIR`** (see the controller note at the end); the planner's in-sandbox readings follow and are NOT the baseline: **rc 1 and rc 1.** Both reached 38 modules, all 16 kernel proofs, 42 kernel tests and 1,048 se-tools rows across 19 modules. The default-cache run stopped at World package step 7 with Go cache `operation not permitted`. With the workspace's writable Go cache, all nine World package steps passed, then the existing PUB011 quality parser failed with `contract quality gate: Extra data: line 1 column 5 (char 4)`. (Superseded: the baseline is rc 0 under isolation; any G6 red after a milestone is a real finding.) Keep the existing quality parser, World package and gate criteria outside S1. |
| G7 | rc 0, **not present at base**. Require the named test to run at M3. |
| G8 | rc 0 and rc 0, 38-module pristine marker in both. These tests use the Leg 1 marker. A preliminary stray-module invocation with no pin supplied refused with rc 1 and `AILANG_BIN is unset`. |
| G9 | rc 1 and rc 1 because the target file is absent at base (`IO_ERROR` and `lstat ... no such file or directory`). At M2 require the four verified names and the 24 passing named inline rows, using `verify.results[]` and `tests[]`. Contract properties are separate from the inline census. |

Socket bind failures containing `bind: operation not permitted` are **UNINFORMATIVE UNDER SANDBOX**. No socket-bind failure occurred in these runs. Preserve that classification if supplemental tests encounter it. Repo-wide build/test remains the normal merge CI check. These focused sprint commands require the exact names and diagnostics above.

## Risks and boundaries

- Parser acceptance opens no issuance or dispatch. The candidate codecs are exercised in isolation, the real credential entry points and resolver reject reserved scopes, the real descriptor validator refuses activation, and the bound selector is tested without publishing a descriptor or dispatching a request. Ordinary access scopes retain their exact meaning.
- Distinguish the lexical law from the S2 physical guarantees. The double-prefix string can name a real descendant, yet handing an unstripped worktree argument to the re-rooted child targets the wrong file. S2 must check the actual child argument, enforce module-root compatibility and check root identity, symlinks, protected matching and nested boundaries per request. Concurrent trusted host writers remain outside the physical guarantee in design §8.
- S2 owns actual issuance, attended reuse/reservation and cleanup, full worker-grant-set validation at mint and hydration, re-rooted child dispatch, physical vetoes and request payload checks, concrete debit and intent/provenance, A2A keying, replay and release activation. Defer the three live descriptors and their plan sources, `worldToolAccess`, host awareness and protocol projections, the six design V30 tool-list/publish/plan/preset census changes and the daemon/CLI e2e name censuses. Update the CLI help, presets docs and Quickstart with the usable workflow in S2.
- S3 owns read-only Check/CLI diagnostics. S4 owns external checkpoint/lease target binding and fixture integration. S1 establishes the pure state-eligibility law only. No driver, frozen kernel, release pin or schema change is in scope.

## Controller note (iteration 487, outside the sandbox)

The planner's in-sandbox run of the full pinned gate returned rc 1 on a PUB011 JSON `Extra data`
parse. Re-run by the controller outside the sandbox on the same tree (`a5bbfd69`) with an isolated
state directory — `AILANG_STATE_DIR=/tmp/iso-state-iter487 AILANG_BIN=<pinned v0.64.1>
WORLD_PKG_AILANG_BIN=<pinned v0.64.1> ./scripts/verify_ail.sh` — it returned **rc 0**: world package
gate 9/9 steps, PUB011 ratchet passed (`uncontracted_exports=3`), 16 required identities verified,
42 named tests, 1048 se-tools named tests. The rc 1 is the known shared-state pollution (a >2 GB
`~/.ailang/state/observatory.db` writes warnings into captured JSON), not a red base. The executor
and the controller's outside legs must run this gate with an isolated `AILANG_STATE_DIR`.

The plan was written against design `a5bbfd69`; `f29a2682` then applied the judge's non-blocking
text fixes (no change to S1's scope). The plan's repeated-root law row (`packages/san/packages/san/x`
→ true) already matches `f29a2682` §3.3a/§5.

**S2-reversible staging (judge note, iteration 487).** `TestPackageScopeIssuanceDisabled` and
`TestPackageScopeDescriptorStaysInert`, and the `host/authority` and `transitionreg` validator edits
behind them, are S1 staging refusals that keep package grants unissuable and the selector unused. S2
replaces them; they are not design rules. M1's `broker.Capability` decoder runs for every grant
decode, so the legacy round-trip controls (`history`, `skills`, `worktree`) must pass before M1 is
accepted, and the mixed package/worktree refusal stays inside the selector fixture, never in
`Allows` for live listing.
