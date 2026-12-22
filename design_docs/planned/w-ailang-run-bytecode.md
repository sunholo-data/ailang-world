# w-ailang-run-bytecode — opt-in VM for `ailang-run`

**Status:** LANDED iteration 596 (PR #1175); r2, 2026-12-22 (r0 and r1 by the designer; r2 is the controller applying the reviewers' fixes).
**Item:** charter 308(b), issue #926. Build lever 1 only.
**Estimated:** one sprint, about 237 changed lines including tests; hard cap 250.
**Measurement base:** World `25922f7b724e0b92999965d0437198a4638124dd`; AILANG v1.0.0, commit `32083c8` (V1). Controller measurements are dated 2026-12-22 at load about 5.5.

## 1. Measured problem

`ailang-run` has no `bytecode` argument. Its closed key law lists five keys, and `runPayload` has no engine field (`packages/se-tools/se_tools/run.ail:87-100,374-375`; V2). `runArgv` starts `run --policy` and places the path and program argv behind two `--` separators. `executeRun` uses that argv unchanged. The result has no engine field (`host/broker/handlers_ailang_run.go:617-631`, `host/broker/handlers_ailang.go:718-782`; V2, V3).

- **M1, speed.** The controller's 300,000-step float loop took 721 ms on the evaluator, 88 ms with `--bytecode`, and 90 ms with `--strict-bytecode`, medians of five. Stdout was identical. The designer's repeat took 320.8/68.7/69.2 ms with the same stdout and one `policy:` line per run (V7, V8).
- **M2, confinement.** All 11 controller probes had equal exit codes. FS budget and `.git` write were rc 1 with `E_BUDGET_OPERATOR`/`E_FS_PROTECTED`; parent and symlink escapes were rc 1; capability and type errors were rc 2; timeout and output flood were rc 3; stdin/file round trip was rc 0; division by zero and deep recursion were rc 1. The `.git` target stayed unwritten. Only runtime error wording differed. Every admitted run had one `policy:` line (V9). C2 adds matching Env/Net confinement on the tool-role binary.
- **M3, fallback.** Strict mode refuses `std/fs` reads and writes with BC001. Non-strict mode bridges them to the evaluator and names each function on stderr. The designer reproduced both outcomes (V11) The notice can be lost when the binary stops a run at its output limit (JR1, V30).
- **M4, capsule transitions.** Controller medians of 20 for run/check were 35/33 ms on the evaluator and 37/35 ms on the VM. Cold runs were 115/90 ms. Binary `--version` was 15 ms and cache copying 7–9 ms. Row 153's cache template has removed the issue's claimed 150–400 ms cost (V12).
- **M5, contracts.** Upstream #2616 is open. `--bytecode --verify-contracts` refuses with CTR004. `ailang-run` never supplies `--verify-contracts`; the same search found the known-present `--args-json` control (V13).

The useful change is therefore an explicit speed request for compute-heavy runs. A warm capsule worker has no measured latency case and would share state across untrusted calls.

## 2. Design

1. Add optional `bytecode` to the descriptor and plan law. It is a JSON boolean with default false. It is not required.
2. Extend `argKeyAllowed`'s contract, body, and tests. Add `bytecode` to the unknown-argument help text.
3. Parse with strict `std/json.asBool`. Absent and false produce false. Any other JSON type, including null, produces `argument "bytecode" must be a boolean` in a zero-effect plan.
4. Append `"bytecode":true` to the committed effect payload only for true. Omit it for absent and false. Keep effect selection, scope, cost, and every existing field unchanged.
5. Add `bytecode bool` to Go `runRequest` and the key to `runPayloadKeys`. In `parseRunPayload`, reject every non-boolean before dispatch. Decode through `*bool` and reject nil so JSON null cannot become false.
6. In `runArgv`, append exactly `--bytecode` after `--policy P` and before `--args-json` and the first `--` when true. Never pass `--strict-bytecode`. No argv item or path can select the engine.
7. Do not change `executeRun`, `composeRunOutcome`, `runResult`, or output schema. The payload records the request. For the std library bridges measured (fs, env, net) the binary prints one stderr notice naming each function, before the program starts (V27, V28). A result field would duplicate that evidence and cannot prove which functions actually ran.
8. Add no effect, grant, capability, policy key, operator setting, or widening child flag. The engine is not a permission.
9. Use the final descriptor text in §4 without moving either byte limit. The property and QUICKSTART carry the VM guidance: loop-heavy pure work, not short programs; stderr fallback notices; different runtime-error wording and deep-recursion behavior. QUICKSTART alone carries the full `{"path":"benchmark/solution.ail","bytecode":true}` example; the measured property/example combination does not fit.
10. Do not build a warm worker, pool, or `--batch` capsule path. Reopen lever 2 only if warm transitions regress to at least 150 ms per call, or a measured workload proves the remaining 30 ms material. A proposal must also preserve one fresh process and private mutable state per call and demonstrate the win.
11. Preserve the local real-binary skip and the existing Caps census entry, but add `TestAilangRunEnvConfinementMatrix` and `TestAilangRunBytecodeOnToolBinary` to CI's pass-without-skip census. The gate supplies the tool-role pin and fails on a missing PASS or any SKIP.

## 3. Files touched and estimate

| Path | Production/docs lines | Test lines |
|---|---:|---:|
| `packages/se-tools/se_tools/run.ail` | 18 | 10 inline |
| `packages/se-tools/transitions.json` | 8 | 0 |
| `host/broker/handlers_ailang_run.go` | 16 | 0 |
| `docs/QUICKSTART.md` | 8 | 0 |
| `host/coordinator/setools_run_test.go` | 0 | 26 |
| `host/broker/handlers_ailang_run_test.go` | 0 | 112 |
| `host/daemon/setools_run_e2e_test.go` | 0 | 14 |
| `host/coordinator/setools_descriptor_test.go` | 0 | 20 |
| `.github/workflows/ci.yml` | 0 | 2 |
| `scripts/verify_ail.sh` | 0 | 3 |

For each existing confinement test, keep its body at the current indentation in a helper taking `engine`; a six-line table/`t.Run` wrapper calls it for evaluator and bytecode. Each real-binary wrapper calls `toolBinary(t)` before creating subtests, so an unset pin is a top-level SKIP that CI rejects. `runFixture` gains an engine flag and its `exec` helper inserts only `bytecode:true` in the VM arm. This avoids about 200 indentation-only changed lines. If the final diff exceeds 250 lines, split at that test boundary: M1 ends with fake-handler/descriptor tests; M2 owns real-binary engine and pressure tests.

`handlers_ailang.go`, capsule code, policy rendering, and operator configuration stay unchanged.

## 4. Pins, goldens, censuses, and counts

- `host/coordinator/setools_descriptor_test.go:409`: replace run.ail's SHA-256 with `shasum -a 256` over the final file. Historical verification hashes stay untouched (V5).
- The same test's immutable baseline and SHA stay unchanged. Add the reviewed `bytecode` property in `applyPostBaselineRows`, so non-description equivalence expects exactly this addition. Baseline 13,947/7,430 stays fixed.
- Keep candidate limits at 11,200 canonical bytes and 3,800 description bytes. Current use is 11,126/3,791, so the required guidance does not fit as a naive append. Derive the new measurements by running `TestSeToolsDescriptorCompaction`; do not raise either limit (V4).

**Final replacement text (V23).** The `ailang-run` description is exactly:
```text
Run episode-worktree AILANG under policy (8 s timeout). Exact caps default IO/FS; never Env+Net. Extra caps need operator enablement; Env/Net need Ailang.RunEnv/Ailang.RunNet grants (else Ailang.Run). Net: only operator-listed loopback host:port; other targets/redirects refuse. args_json=entry JSON; stdin=text (absent=empty); argv follows inner `--` (schema limits). Declared effects must fit policy; unrequested FS budget=0 fails at use. Denied programs never run: inspect decision.missing_from_policy; narrow effects/request authorized caps. Inner refusal may exit 0: inspect stdout/stderr. Inner effects use policy, not broker calls. path: non-empty relative, no `..`/leading `-`; policy confines symlinks/protected paths. Unknown keys refuse. Returns admission/exit/limit/stdout/stderr/policy/World plan/effect refs; one effect call/commit.
```
The optional `bytecode` property is exactly:
```json
{"type":"boolean","description":"Default false; VM for loop-heavy pure work, not short programs. std fs/env/net fallbacks print stderr notices; error wording/deep recursion differ."}
```
QUICKSTART repeats that guidance and adds `{"path":"benchmark/solution.ail","bytecode":true}`; its 65 encoded bytes do not fit the property's remaining headroom. Shortenings are only: remove articles/repeated “program”; compress the caps/grants, Net, args/stdin/argv, denial, path, and return/cost clauses to the wording above. Every safety condition, effect/grant name, limit, and refusal remains, by this map (V29):

| Current wording | Replacement phrase, pinned as a required substring |
|---|---|
| under policy (8 s timeout) | `under policy (8 s timeout)` |
| caps is exact, default IO/FS; never Env with Net | `Exact caps default IO/FS; never Env+Net` |
| Extra caps require operator enablement; Env/Net also require Ailang.RunEnv/Ailang.RunNet grants, otherwise Ailang.Run | `Extra caps need operator enablement; Env/Net need Ailang.RunEnv/Ailang.RunNet grants (else Ailang.Run)` |
| Net reaches only operator-allowed loopback host:port pairs; other targets/redirects refuse | `only operator-listed loopback host:port; other targets/redirects refuse` |
| args_json, stdin (absent=empty), argv after inner `--` (schema limits) | ``argv follows inner `--` (schema limits)`` |
| Declared effects must fit policy; unrequested FS has budget 0 and fails at use | `Declared effects must fit policy; unrequested FS budget=0 fails at use` |
| Denied programs never execute: inspect decision.missing_from_policy, narrow effects or request authorized caps | `Denied programs never run: inspect decision.missing_from_policy` |
| An inner refusal may exit 0: inspect stdout/stderr | `Inner refusal may exit 0: inspect stdout/stderr` |
| Inner effects use policy, not individual broker calls | `Inner effects use policy, not broker calls` |
| non-empty relative path without `..` segments or leading `-`; policy confines symlinks/protected paths | `policy confines symlinks/protected paths` |
| Unknown keys refuse | `Unknown keys refuse` |
| Returns admission, exit/limit, stdout/stderr, policy and refs; costs one call, commits one entry | `one effect call/commit` |
- In `scripts/verify_ail.sh`, the proposed two `argKeyAllowed` rows move 8→10. Four new `main` rows move 30→34. Thus `EXACT_SE_TESTS` moves 1,195→1,201. Derive again from named-test JSON if implementation rows differ (V6).
- `REQUIRED_VERIFIED` keeps the existing `argKeyAllowed` identity. `EXACT_TOTAL_VERIFIED=16`, world totals, the module census, and the verifygate marker stay unchanged. This is not an S8 world-core floor raise (V6).
- The 21-descriptor censuses in `setools_package_test.go` and `cmd/world-publish/setools_manifest_test.go` stay unchanged. The Quickstart prompt remains `publish 21 transitions`. Publication derives new content and registry-head hashes; neither is a checked-in golden (V6, V15).
- `design_docs/semantic-laws.json`, lawratchet, package publish counts, daemon tool-name censuses, and run outcome goldens need no edits. No new exported Go law or result shape is added (V3, V18).
- No test pins the current Quickstart run paragraph verbatim. A `git grep` over all Go test files found none of four current run strings and found the known-present `demo seed` control (V16).

## 5. Conflict Surface

Open PR #1150 changes two Surface files. #1027 changes mission records and its website-roadmap design. #1028 changes website claims and self-heal evidence. None touches this milestone's files (V17). The later mission-record edit for 308(b) will overlap #1027's `world-mission*` files; land that record separately.

The website has verbatim run text in `website/scripts/gen-tool-reference.mjs`, `website/docs/agents/tools.md`, and `website/docs/reference/transitions-manifest.md`. Full regeneration is already broken: NOTES covers 10 of 21 descriptors and `--check` exits on missing `ailang-verify`. Repairing those 11 unrelated entries would exceed this milestone. Leave a follow-up for run-specific website synchronization; do not claim it here (V16).

## 6. Why is this not a package? Where is its `.ail` law?

The behavior is in the existing `se-tools` package. The descriptor and contracted plan are package content. Go only decodes the committed payload and constructs the effect boundary's argv. No kernel or new package is needed.

The `.ail` law is `packages/se-tools/se_tools/run.ail`: contracted `argKeyAllowed`, strict boolean decoding, and `runPayload`'s canonical omission rule. Its inline exact-plan tests and real-capsule coordinator tests are the executable specification. Go remains the defence-in-depth decoder, not a second authorization law. Independent handler mutants below bind the two sides.

## 7. Acceptance criteria and killing mutants

| Criterion | Named mutant | Test that kills it |
|---|---|---|
| AC1 True plans one existing effect with payload `bytecode:true`; number and null refuse in the plan. | `MUT-PLAN-KEY` omits the key; `MUT-PLAN-LOOSE-BOOL` accepts non-booleans. | New exact rows in run.ail `main` and `TestSeToolsRunPlansStdinArgvCaps`. |
| AC2 Absent and false each equal today's plan, argv, and handler result bytes. Freeze the base fake-handler result as an independent golden; do not merely compare two new outputs. | `MUT-FALSE-PAYLOAD` emits false; `MUT-RESULT-FIELD` adds an engine field; `MUT-FALSE-VM` selects the VM for false. | Existing legacy plan/argv rows plus new `TestAilangRunBytecodeDefaultCompatibility`. |
| AC3 The Go twin refuses number, string, array, and null before any exec; `Bytecode` is an alias refusal. | `MUT-NULL-IS-FALSE` unmarshals directly into bool. | `TestAilangRunRefusalsBeforeAnyExec`, including its zero-dispatch assertion. |
| AC4 True argv is `run --policy P --bytecode [--args-json J] -- path [-- argv…]`. A path or argv item spelled `--bytecode` stays behind its separator. | `MUT-LATE-BYTECODE` appends after the first `--`; `MUT-ARGV-ENGINE` reads program argv as a flag. | Exact arrays in `TestAilangRunArgvAndStdinPlumbing`. |
| AC5 A real pinned-tool-binary run under policy proves VM use without timing: 50,000 non-tail calls produce `vm: stack overflow`, while evaluator controls produce `RT_REC_003`. | `MUT-IGNORE-BYTECODE` drops the child flag. | `TestAilangRunBytecodeOnToolBinary` with `WORLD_TOOL_AILANG_BIN` set. |
| AC6 An FS bridge program succeeds and names `std/fs.readFile`/`writeFile` on stderr. Under output pressure, a read-then-flood run returns rc 3 with `limit.reason=output_limit`, `stage=execute`, with no claim about the notice (JR1). With `h.bounds.maxOutputBytes` lowered to 65,536 the call returns `handler subprocess output overflow: limit 65536 bytes`. On the fake tool, stderr comes back byte-identical at rc 3 and inside the overflow error. A program that prints about 300 kB and only then calls `readFile` still carries the notice at the head of stderr. Strict mode is never used. | `MUT-STRICT-BYTECODE` substitutes the strict flag; `MUT-FALLBACK-LOSS` drops or moves the notice behind the flood. | The same real-binary test's success, policy-result, notice-order, and overflow-error assertions, using listener-free `newRealFixture`. |
| AC7 On each engine, `.git` writing returns rc 1/E_FS_PROTECTED with bytes unchanged; an FS-budget-0 read returns rc 1/E_BUDGET_OPERATOR without data. Both outcomes parse exactly one policy line on the digest-matched tool-role binary. | `MUT-VM-DROP-POLICY` removes `--policy`; `MUT-VM-NO-BUDGETS` adds `--no-budgets`. | `TestAilangRunBytecodeOnToolBinary`, using `newRealFixture` without network listeners. |
| AC8 A daemon call commits once; its request object contains `bytecode:true`; its result does not contain `bytecode`. | `MUT-DROP-PROVENANCE` drops the payload key; `MUT-RESULT-ENGINE` adds the redundant field. | Extend `TestSeToolsRunBenchmarkTasksEndToEnd` and its stored-request inspection. |
| AC9 The exact descriptor/Quickstart guidance survives review within both limits, and `TestSeToolsDescriptorCompaction` asserts each safety phrase of §4 as a required substring; publication still loads all 21 transitions. | `MUT-DELETE-GUIDANCE` removes loop/short/fallback/error/recursion text; `MUT-DROP-SAFETY` drops one safety phrase; `MUT-PROSE-PADDING` grows the descriptor beyond its budget. | Assertions in `TestSeToolsDescriptorCompaction`, `TestSeToolsDescriptorSourceEquality`, and `TestSeToolsManifestPublishes`. |
| AC10 Every row of `TestAilangRunEnvConfinementMatrix` and `TestAilangRunCapsOnTheToolBinary` runs table-driven over engine `{evaluator,bytecode}` with identical rc, refusal/error code, side-effect and policy-line-count assertions (one line for admitted runs); the fixture exec helper adds `bytecode:true` only for the VM. Every row asserts the identical exact refusal code on both engines; no assertion is loosened (V26, V27). | `MUT-VM-ENV-LEAK` passes the parent env only when bytecode is true; the Env probe must still print `<none>` and Net's refused servers must see zero requests. | Both existing tests' per-engine rows, plus CI's pass-without-skip census. |

With `WORLD_TOOL_AILANG_BIN` unset, `toolBinary` currently calls `t.Skipf` (`handlers_ailang_test.go:491-501`). Every engine wrapper preflights it before `t.Run`, making that a parent-test SKIP rather than a child-only skip. CI job `go-real-binary` exports it from `WORLD_PINNED_TOOL_BIN` at `.github/workflows/ci.yml:586`; step `Assert real-binary tests executed` fails on a missing PASS or any SKIP. Add `TestAilangRunEnvConfinementMatrix` and `TestAilangRunBytecodeOnToolBinary` beside the already-listed Caps test, so a skip fails the gate rather than hiding AC5–AC7/AC10 mutants.

## 8. Rollout

Merge changes source only. It does not change the live registry or daemon.

A human must publish the changed manifest to each store at a controlling terminal. The daemon must be stopped for single-writer publication. The same attended operation then upgrades the daemon with `ailang-worldd service upgrade --binary <verified-candidate>` before serving again. Follow QUICKSTART and the attended Herdr workflow. Verify service status and the installed digest afterward.

- **New package, old daemon:** true plans and commits, then the old handler's measured closed switch refuses `unknown payload key "bytecode"` before a subprocess (C3, V20). Absent and false omit the key and still work.
- **Old package, new daemon:** the old schema and plan reject `bytecode` as unknown, so no effect runs. Existing calls work. A daemon upgrade alone does not expose the feature.
- Roll back the registry descriptor and daemon as a pair if true calls are live. Replay needs no migration because the result shape is unchanged.

## 9. Alternatives considered

- **Always on:** rejected. It changes legacy behavior, gives no short-program win, and was slightly slower for warm capsule transitions.
- **Strict bytecode:** rejected. BC001 would break common FS programs instead of satisfying a speed request.
- **Operator default:** rejected. It silently changes calls and adds a permission-like configuration surface for a non-permission.
- **Result engine field:** rejected. The committed payload records the request; stderr records actual fallbacks.
- **Warm worker now:** rejected by M4 and the fresh-process/private-cache floor (`host/capsule/capsule.go:197-242`; V14).

## 10. Verification Log

| Row | Command and source | Observed evidence |
|---|---|---|
| V1 | `git rev-parse HEAD; $AILANG_BIN --version \| head -4; $WORLD_TOOL_AILANG_BIN --version \| head -4` | Base `25922f7b…`; both AILANG v1.0.0, commit `32083c8`; C1 proves identical tool-role bytes. |
| V2 | `grep -n -E 'func argKeyAllowed\|func runPayload\|func runArgv\|args :=\|append\(args, "--"' packages/se-tools/se_tools/run.ail host/broker/handlers_ailang_run.go` | Five-key law at 87–100; payload at 374; argv at 621–630. |
| V3 | `grep -n -E 'executeRun\|runArgv\(variant.path\|type runResult\|composeRunOutcome\|policyLinePrefix' host/broker/handlers_ailang.go` | Execution at 718–762; result at 766–782; outcome parser at 785–856. |
| V4 | Required pin exports; `go test ./host/coordinator -run '^TestSeToolsDescriptorCompaction$' -count=1 -v` | PASS; 11,126/3,791 against 11,200/3,800. |
| V5 | `shasum -a 256 packages/se-tools/se_tools/run.ail host/coordinator/testdata/se-tools-descriptor-baseline.json` | `add740e9…` and immutable `240840ca…`. |
| V6 | `grep -n -E '"run":.*argKeyAllowed\|EXACT_SE_TESTS=\|EXACT_TOTAL_VERIFIED=\|len\(manifest\) != 21' scripts/verify_ail.sh host/coordinator/setools_package_test.go` | 8/30/1195, world total 16, descriptor census 21. |
| V7 | controller, `ailang run --policy P [--bytecode\|--strict-bytecode] -- loop.ail`, 300,000 steps, median 5 | 721/88/90 ms; same stdout; policy accepted with VM. |
| V8 | designer, Python tempfile harness running `$AILANG_BIN run --policy $ROOT/policy.toml [flag] -- loop.ail` five times per engine | 320.8/68.7/69.2 ms; rc 0; stdout `150000.0`; one policy line. |
| V9 | controller, `$AILANG_BIN run --policy P [--bytecode] -- <11 probes>` | M2 exit-code matrix matched; one policy line per admitted run; only runtime wording differed. |
| V10 | designer, tempfile probes `rec.ail`, `gitwrite.ail`, `budget.ail` with evaluator/`--bytecode` under policy | rc 1 both; `RT_REC_003`/`vm: stack overflow`; E_FS_PROTECTED with no `.git/x`; E_BUDGET_OPERATOR. |
| V11 | controller and designer, `$WORLD_TOOL_AILANG_BIN run --policy P --bytecode -- bridge.ail`; repeat with `--strict-bytecode` | Plain VM rc 0 and named readFile/writeFile fallbacks; strict rc 1 with two BC001 errors. |
| V12 | controller, capsule argv/env on run.ail/check.ail, warm and cold, median 20; `--version`; cache copy | Warm 35/33 evaluator, 37/35 VM; cold 115/90; 15 ms startup; 7–9 ms copy. |
| V13 | `$AILANG_BIN run --policy P --bytecode --verify-contracts -- bridge.ail`; `git grep -n -e verify-contracts -e args-json -- host/broker/handlers_ailang_run.go host/broker/handlers_ailang.go`; GitHub issue 2616 API | CTR004 rc 2; no verify-contracts argv and two args-json controls; issue open. |
| V14 | `grep -n -E 'RunContext\|exec.CommandContext\|private copy' host/capsule/capsule.go host/capsule/cachetemplate.go` | Fresh command at 236 and private cache copy at 241–242. |
| V15 | Required pin exports and GOCACHE; separate `go test` for `TestSeToolsRunPlansStdinArgvCaps`, `TestAilangRunArgvAndStdinPlumbing`, `TestSeToolsManifestPublishes` | PASS in 3.15 s, 0.22 s, and 12.18 s respectively. |
| V16 | `git grep -n -e 'The four core gate tasks' -e 'The result adds' -e 'publish 21 transitions' -e 'demo seed' -- '*_test.go'`; `node website/scripts/gen-tool-reference.mjs --check`; `python3 -c 'import json,re; s=open("website/scripts/gen-tool-reference.mjs").read(); b=s.split("const NOTES = {",1)[1].split("\\nconst CLI_FLAGS",1)[0]; print(len(re.findall(r"^  \"([a-z0-9-]+)\": {",b,re.M)),len(json.load(open("packages/se-tools/transitions.json"))))'` | No run-string hits and known-present demo controls. Generator failed on `ailang-verify`; census printed 10 and 21. |
| V17 | `for n in 1150 1028 1027; do curl -fsSL "https://api.github.com/repos/sunholo-data/ailang-world/pulls/$n/files?per_page=100" \| python3 -c 'import json,sys; x=json.load(sys.stdin); print("files="+",".join(f["filename"] for f in x))'; done` | Exact file lists show no target-file overlap; open list was 1150, 1028, 1027. |
| V18 | `python3 -c 'import json; p=json.load(open("design_docs/semantic-laws.json")); print("scope",p["ratchet"]["scope"]); print("matching_bindings",[b for b in p["bindings"] if "run.ail" in json.dumps(b) or "handlers_ailang" in json.dumps(b)])'` | Handler run files are outside ratchet scope; matching bindings were `[]`. |
| V26 | controller, base `25922f7b`, tool pin set, outside the sandbox: `go test ./host/broker -run '^(TestAilangRunEnvConfinementMatrix\|TestAilangRunCapsOnTheToolBinary)$' -count=1 -v` (compiled with `go test -c`, one process per test) | Both PASS (3 and 1 `--- PASS` lines), 0 SKIP. The Env matrix (`e6064b66`) is older than the census job (`0b1c1f1c`), which lists the Caps test and not this one; no reason is recorded. It runs un-skipped where the pin is set. |
| V27 | controller, same command with a throwaway patch adding `--bytecode` in `runArgv`, then reverted (`git status` empty) | Both PASS, 0 SKIP, with every existing assertion unmodified: `E_FS_PROTECTED`, `escapes sandbox`, `DisallowedHost("…")`, `E_NET_DOMAIN_BLOCKED` on the redirect, `is outside fs_sandbox` for the symlinked entry, `<none>` for the env probe, zero requests at the second mock. |
| V28 | controller, throwaway Go test in the same fixture with `--bytecode`: read-then-flood, and 300 kB of output then `readFile`; `maxOutputBytes` default, 65,536 and 200 | Default: rc 3 `output_limit` and rc 0; the notice starts at byte 0 of stderr in both. 65,536: `executeRun` returns `handler subprocess output overflow: limit 65536 bytes (stderr "⚠ bytecode: 1 evaluator-only function(s) …")`. 200: same error with the notice cut at 200 bytes. So notice and overflow both reach the caller and `executeRun` needs no change. |
| V30 | controller, `ailang run --policy P --bytecode -- flood.ail` with `max_output_bytes=2048`, 60 runs each at 1, 4 and 12 in parallel; the same with `eprintln` then a flood on the evaluator, 60 runs | **Corrects V24 and V28.** On a busy host (load 25 to 45) the notice was missing in 27, 31 and 34 of 60, the evaluator line in 38 of 60. On a quiet one (load 13): 1 of 120 one at a time, 49 of 120 at six in parallel, evaluator 13 of 60. Always rc 3 with `output_limit`. The late-overflow error kept the notice in 60 of 60. |
| V29 | controller, `git show 25922f7b:packages/se-tools/transitions.json`, description of `ailang-run`; `episodePolicyTimeoutMS = 8000` in `host/broker/handlers_ailang.go:55` | Read clause by clause against §4's map; "8 s timeout" is in the current text and matches the constant. |
| C2 | controller, tool-role binary, World's policy shapes, evaluator versus `--bytecode`; Python harness and two loopback listeners outside the sandbox | Env/FS/IO env read, file read, `.git/y` write: rc 1, same stdout, E_FS_PROTECTED and no write in both; `../out`: rc 1/`escapes sandbox` both. Net allow `127.0.0.1:7655`: allowed port rc 0/same stdout/one request; 7656 and `https://example.com` E_NET_DOMAIN_BLOCKED with zero server requests in both. FS budget 0: rc 1/E_BUDGET_OPERATOR both. One policy line per run; std/env/std/net bridge notices named. This replaces V19; controller listener tests run outside the sandbox. |
| C1 | controller, `shasum -a 256 ~/.pinned-ailang/v1.0.0/ailang ~/.pinned-ailang-tools/v1.0.0/ailang` | Both `9d9788f1b1f88be993ccac998fdc180f71268e340758cf56b42ea9a5d352ccba`; tool role is the same file content. |
| C3 | controller, `handlers_ailang_run.go:585`; existing row `handlers_ailang_run_test.go:252` | Closed `parseRunPayload` switch returns `unknown payload key %q`; key `env` proves the refusal with zero exec, before any subprocess. |
| C4 | controller, `handlers.go:104-126` | `boundedSink` retains the first `limit` bytes and drops the rest; a fallback notice that reaches World before program output survives World's own truncation. The binary can drop it earlier (V30). |
| V20 | designer, `grep -n -E 'runPayloadKeys\|parseRunPayload\|unknown payload key' host/broker/handlers_ailang_run.go host/broker/handlers_ailang.go`; `go test ./host/broker -run '^TestAilangRunRefusalsBeforeAnyExec$'` | Keys/request/parser at 517/509/522; closed default at 585. Test PASS in 3.15 s, including unknown-key zero dispatch; `bytecode` reaches that same default at the base commit. |
| V21 | designer, `$AILANG_BIN docs std/json`; pinned run printing `asBool(jn(()))` and `asBool(jnum(1.0))` | `asBool(Json) -> Option[bool]` exists; probe rc 0 printed `none\nnone`, refusing null and 1. |
| V22 | designer, symbol/test `grep -n` census | `runRequest` 509, `runPayloadKeys` 517, `parseRunPayload` 522, `applyPostBaselineRows` 30, `newRealFixture` 568 (no listeners), `newRunFixture` 452 (two mocks), `exec` 479. `TestAilangRunRefusalsBeforeAnyExec` 230; `TestAilangRunArgvAndStdinPlumbing` 314; `TestAilangRunCapsOnTheToolBinary` 510; `TestAilangRunEnvConfinementMatrix` 620; `TestSeToolsRunBenchmarkTasksEndToEnd` 171; `TestSeToolsRunPlansStdinArgvCaps` 37; `TestSeToolsDescriptorCompaction` 334; `TestSeToolsDescriptorSourceEquality` 399 (PASS, 10 source hashes); `TestSeToolsManifestPublishes` 25. |
| V23 | designer, temporarily substitute §4's final text/property in `transitions.json`; run only `TestSeToolsDescriptorCompaction`; restore with edit tool and `shasum -a 256` | Own counting: **11,149 canonical/3,635 description bytes**, within 11,200/3,800. The example's 65 encoded bytes would make 11,214, so it stays in QUICKSTART. Expected pre-implementation red was only missing `applyPostBaselineRows` property equivalence. Restored SHA `09c22abf109c247369376e97974ad417bda221e054a16717affa6b4c28542eae`; baseline test PASS at 11,126/3,791. |
| V24 | designer, pinned tool-role `--bytecode`: read `data.txt`, then print 8,192 bytes with `max_output_bytes=2048`; separate and merged capture | rc 3, stdout 0; `std/fs.readFile` fallback notice remained at the start of stderr before policy/program output. `policy-result` was `reason:"output_limit"`, `stage:"execute"` (worker killed); C4 traces broker retention/overflow. |
| V25 | designer, `handlers_ailang_test.go:491-514`; `.github/workflows/ci.yml:560,586,593-654` | Unset pin skips locally; `go-real-binary` supplies it and its census rejects missing PASS/SKIP. `TestToolBinaryIsTheMeasuredRelease` fails a wrong named release. |

## 11. Quorum log

r0 was blocked by all three reviewers. **oc-glm-5-4:** C3/V20 prove strict mixed-version refusal; §4/V23 supply final measured text; AC5 drops depth 10000. **claude-fable-5-2:** C1/C2 use the tool-role binary and cover Env/Net; AC7/AC10 require per-engine matrices and kill `MUT-VM-ENV-LEAK`; V25/CI prevent skip-hiding; V21/V22 close named premises; V23 freezes fitting text. **codex:gpt-6.3-astra:** V11 names both flags; C4/V24 trace notices through output limits; AC6 adds real-binary success, pressure, and overflow arms.

r1 → blocked 3 of 3, no objection to the direction, each with a concrete fix. r2 (controller, narrow-refinement carve-out) applies them: GLM 5.4, the clause map, required substrings and the scoped notice claim (§2.7, §4, AC9, V29); Fable 5.2, AC10 is no longer loosened and the late-fallback arm is added (AC6, AC10, V26, V27, V28); Astra, the overflow path measured at the caller boundary (AC6, V28). GLM's recursion depth: V10 and AC5 both use 50,000 non-tail calls.
