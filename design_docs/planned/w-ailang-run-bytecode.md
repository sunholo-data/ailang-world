# w-ailang-run-bytecode — opt-in VM for `ailang-run`

**Status:** PLANNED r0, 2026-12-22, unattended designer.
**Item:** charter 308(b), issue #926. Build lever 1 only.
**Estimated:** one sprint, milestone M1, about 185 changed lines including tests; hard cap 200.
**Measurement base:** World `25922f7b724e0b92999965d0437198a4638124dd`; AILANG v1.0.0, commit `32083c8` (V1). Controller measurements are dated 2026-12-22 at load about 5.5.

## 1. Measured problem

`ailang-run` has no `bytecode` argument. Its closed key law lists five keys, and `runPayload` has no engine field (`packages/se-tools/se_tools/run.ail:87-100,374-375`; V2). `runArgv` starts `run --policy` and places the path and program argv behind two `--` separators. `executeRun` uses that argv unchanged. The result has no engine field (`host/broker/handlers_ailang_run.go:617-631`, `host/broker/handlers_ailang.go:718-782`; V2, V3).

- **M1, speed.** The controller's 300,000-step float loop took 721 ms on the evaluator, 88 ms with `--bytecode`, and 90 ms with `--strict-bytecode`, medians of five. Stdout was identical. The designer's repeat took 320.8/68.7/69.2 ms with the same stdout and one `policy:` line per run (V7, V8).
- **M2, confinement.** All 11 controller probes had equal exit codes. FS budget and `.git` write were rc 1 with `E_BUDGET_OPERATOR`/`E_FS_PROTECTED`; parent and symlink escapes were rc 1; capability and type errors were rc 2; timeout and output flood were rc 3; stdin/file round trip was rc 0; division by zero and deep recursion were rc 1. The `.git` target stayed unwritten. Only runtime error wording differed. Every admitted run had one `policy:` line (V9).
- **M3, fallback.** Strict mode refuses `std/fs` reads and writes with BC001. Non-strict mode bridges them to the evaluator and names each function on stderr. The designer reproduced both outcomes (V11).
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
7. Do not change `executeRun`, `composeRunOutcome`, `runResult`, or output schema. The payload records the request. Stderr names every fallback. A result field would duplicate that evidence and cannot prove which functions actually ran.
8. Add no effect, grant, capability, policy key, operator setting, or widening child flag. The engine is not a permission.
9. Rewrite the tool description rather than appending. It and the property description must recommend the VM for loop-heavy pure work, not short programs. They must mention fallback notices, different runtime-error wording, and deep-recursion behavior. Add a full `{"path":"benchmark/solution.ail","bytecode":true}` example and the same guidance to `docs/QUICKSTART.md`.
10. Do not build a warm worker, pool, or `--batch` capsule path. Reopen lever 2 only if warm transitions regress to at least 150 ms per call, or a measured workload proves the remaining 30 ms material. A proposal must also preserve one fresh process and private mutable state per call and demonstrate the win.

## 3. Files touched and estimate

| Path | Production/docs lines | Test lines |
|---|---:|---:|
| `packages/se-tools/se_tools/run.ail` | 18 | 10 inline |
| `packages/se-tools/transitions.json` | 8 | 0 |
| `host/broker/handlers_ailang_run.go` | 16 | 0 |
| `docs/QUICKSTART.md` | 8 | 0 |
| `host/coordinator/setools_run_test.go` | 0 | 26 |
| `host/broker/handlers_ailang_run_test.go` | 0 | 62 |
| `host/daemon/setools_run_e2e_test.go` | 0 | 14 |
| `host/coordinator/setools_descriptor_test.go` | 0 | 20 |
| `scripts/verify_ail.sh` | 0 | 3 |

`handlers_ailang.go`, capsule code, policy rendering, and operator configuration stay unchanged.

## 4. Pins, goldens, censuses, and counts

- `host/coordinator/setools_descriptor_test.go:409`: replace run.ail's SHA-256 with `shasum -a 256` over the final file. Historical verification hashes stay untouched (V5).
- The same test's immutable baseline and SHA stay unchanged. Add the reviewed `bytecode` property in `applyPostBaselineRows`, so non-description equivalence expects exactly this addition. Baseline 13,947/7,430 stays fixed.
- Keep candidate limits at 11,200 canonical bytes and 3,800 description bytes. Current use is 11,126/3,791, so the required guidance does not fit as a naive append. Derive the new measurements by running `TestSeToolsDescriptorCompaction`; do not raise either limit (V4).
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
| AC5 A real pinned-binary run under policy proves VM use without timing: 50,000 non-tail calls produce `vm: stack overflow`, while evaluator controls produce `RT_REC_003` and depth 10000. | `MUT-IGNORE-BYTECODE` drops the child flag. | `TestAilangRunBytecodeOnToolBinary` with `WORLD_TOOL_AILANG_BIN` set. |
| AC6 An FS bridge program succeeds and names `std/fs.readFile`/`writeFile` on stderr. Strict mode is never used. | `MUT-STRICT-BYTECODE` substitutes the strict flag. | The same real-binary test's stdout, rc 0, and fallback-notice assertions. |
| AC7 On the VM, `.git` writing returns rc 1/E_FS_PROTECTED with bytes unchanged; an FS-budget-0 read returns rc 1/E_BUDGET_OPERATOR without data. Both outcomes still parse one policy line. | `MUT-VM-DROP-POLICY` removes `--policy`; `MUT-VM-NO-BUDGETS` adds `--no-budgets`. | `TestAilangRunBytecodeOnToolBinary`, using `newRealFixture` without network listeners. |
| AC8 A daemon call commits once; its request object contains `bytecode:true`; its result does not contain `bytecode`. | `MUT-DROP-PROVENANCE` drops the payload key; `MUT-RESULT-ENGINE` adds the redundant field. | Extend `TestSeToolsRunBenchmarkTasksEndToEnd` and its stored-request inspection. |
| AC9 Descriptor and Quickstart guidance survive review and existing byte budgets. Publication still loads all 21 transitions. | `MUT-DELETE-GUIDANCE` removes loop/short/error/recursion text; `MUT-PROSE-PADDING` grows the descriptor beyond its budget. | Assertions in `TestSeToolsDescriptorCompaction`, `TestSeToolsDescriptorSourceEquality`, and `TestSeToolsManifestPublishes`. |

## 8. Rollout

Merge changes source only. It does not change the live registry or daemon.

A human must publish the changed manifest to each store at a controlling terminal. The daemon must be stopped for single-writer publication. The same attended operation then upgrades the daemon with `ailang-worldd service upgrade --binary <verified-candidate>` before serving again. Follow QUICKSTART and the attended Herdr workflow. Verify service status and the installed digest afterward.

- **New package, old daemon:** true plans and commits, then the old handler refuses `unknown payload key "bytecode"` before a subprocess. Absent and false omit the key and still work.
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
| V1 | `git rev-parse HEAD; $AILANG_BIN --version \| head -4` | Base `25922f7b…`; AILANG v1.0.0, commit `32083c8`. |
| V2 | `grep -n -E 'func argKeyAllowed\|func runPayload\|func runArgv\|args :=\|append\(args, "--"' packages/se-tools/se_tools/run.ail host/broker/handlers_ailang_run.go` | Five-key law at 87–100; payload at 374; argv at 621–630. |
| V3 | `grep -n -E 'executeRun\|runArgv\(variant.path\|type runResult\|composeRunOutcome\|policyLinePrefix' host/broker/handlers_ailang.go` | Execution at 718–762; result at 766–782; outcome parser at 785–856. |
| V4 | Required pin exports; `go test ./host/coordinator -run '^TestSeToolsDescriptorCompaction$' -count=1 -v` | PASS; 11,126/3,791 against 11,200/3,800. |
| V5 | `shasum -a 256 packages/se-tools/se_tools/run.ail host/coordinator/testdata/se-tools-descriptor-baseline.json` | `add740e9…` and immutable `240840ca…`. |
| V6 | `grep -n -E '"run":.*argKeyAllowed\|EXACT_SE_TESTS=\|EXACT_TOTAL_VERIFIED=\|len\(manifest\) != 21' scripts/verify_ail.sh host/coordinator/setools_package_test.go` | 8/30/1195, world total 16, descriptor census 21. |
| V7 | controller, `ailang run --policy P [--bytecode\|--strict-bytecode] -- loop.ail`, 300,000 steps, median 5 | 721/88/90 ms; same stdout; policy accepted with VM. |
| V8 | designer, Python tempfile harness running `$AILANG_BIN run --policy $ROOT/policy.toml [flag] -- loop.ail` five times per engine | 320.8/68.7/69.2 ms; rc 0; stdout `150000.0`; one policy line. |
| V9 | controller, `$AILANG_BIN run --policy P [--bytecode] -- <11 probes>` | M2 exit-code matrix matched; one policy line per admitted run; only runtime wording differed. |
| V10 | designer, tempfile probes `rec.ail`, `gitwrite.ail`, `budget.ail` with evaluator/`--bytecode` under policy | rc 1 both; `RT_REC_003`/`vm: stack overflow`; E_FS_PROTECTED with no `.git/x`; E_BUDGET_OPERATOR. |
| V11 | controller and designer, `$AILANG_BIN run --policy P [--strict-bytecode] -- bridge.ail` | Plain VM rc 0 and named readFile/writeFile fallbacks; strict rc 1 with two BC001 errors. |
| V12 | controller, capsule argv/env on run.ail/check.ail, warm and cold, median 20; `--version`; cache copy | Warm 35/33 evaluator, 37/35 VM; cold 115/90; 15 ms startup; 7–9 ms copy. |
| V13 | `$AILANG_BIN run --policy P --bytecode --verify-contracts -- bridge.ail`; `git grep -n -e verify-contracts -e args-json -- host/broker/handlers_ailang_run.go host/broker/handlers_ailang.go`; GitHub issue 2616 API | CTR004 rc 2; no verify-contracts argv and two args-json controls; issue open. |
| V14 | `grep -n -E 'RunContext\|exec.CommandContext\|private copy' host/capsule/capsule.go host/capsule/cachetemplate.go` | Fresh command at 236 and private cache copy at 241–242. |
| V15 | Required pin exports and GOCACHE; separate `go test` for `TestSeToolsRunPlansStdinArgvCaps`, `TestAilangRunArgvAndStdinPlumbing`, `TestSeToolsManifestPublishes` | PASS in 3.15 s, 0.22 s, and 12.18 s respectively. |
| V16 | `git grep -n -e 'The four core gate tasks' -e 'The result adds' -e 'publish 21 transitions' -e 'demo seed' -- '*_test.go'`; `node website/scripts/gen-tool-reference.mjs --check`; `python3 -c 'import json,re; s=open("website/scripts/gen-tool-reference.mjs").read(); b=s.split("const NOTES = {",1)[1].split("\\nconst CLI_FLAGS",1)[0]; print(len(re.findall(r"^  \"([a-z0-9-]+)\": {",b,re.M)),len(json.load(open("packages/se-tools/transitions.json"))))'` | No run-string hits and known-present demo controls. Generator failed on `ailang-verify`; census printed 10 and 21. |
| V17 | `for n in 1150 1028 1027; do curl -fsSL "https://api.github.com/repos/sunholo-data/ailang-world/pulls/$n/files?per_page=100" \| python3 -c 'import json,sys; x=json.load(sys.stdin); print("files="+",".join(f["filename"] for f in x))'; done` | Exact file lists show no target-file overlap; open list was 1150, 1028, 1027. |
| V18 | `python3 -c 'import json; p=json.load(open("design_docs/semantic-laws.json")); print("scope",p["ratchet"]["scope"]); print("matching_bindings",[b for b in p["bindings"] if "run.ail" in json.dumps(b) or "handlers_ailang" in json.dumps(b)])'` | Handler run files are outside ratchet scope; matching bindings were `[]`. |
| V19 | Real-binary `go test ./host/broker -run '^TestAilangRunEnvConfinementMatrix$'` with both pin roles | Not evidence of green: the confined harness denied tcp6 listener creation before the matrix. Direct binary probes V10 were used instead. |
