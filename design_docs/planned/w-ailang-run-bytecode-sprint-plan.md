# Sprint 596 · Opt-in bytecode for ailang-run
Row 308(b) · #926 · planned · [approved r2](w-ailang-run-bytecode.md) · [commands and allocations](sprint_w-ailang-run-bytecode.json) · base `5ab8f75a1a75daa2d1aa1088122febd657b2f7d8`. Design references use its line numbers.

## Controller amendments (after the plan judge, PASS 91)
These win over the text below.
- **CA1.** `MUT-VM-NO-BUDGETS` goes red because the pinned binary answers `--no-budgets is not allowed with --policy`. Record that as the observed failure; it is not evidence of budget enforcement.
- **CA2.** M1 and M2 ship in one pull request, so no published descriptor precedes the real-binary tests. Nothing is published to a live store by this sprint.
- **CA3.** On v1.0.0 `++` does not join strings. Write the flood and late probes with interpolation: `"${s}${repeat("x", 8192)}"`.
- **CA4.** In `checkRunBytecode` add one row for a source `@limit` budget: a function declaring `! {IO @limit=1}` that prints twice is refused with the same exit code and refusal on both engines. Take the exact refusal text from a run of the pinned binary.
- **CA5.** The manual §9 exercise in M1 is the controller's, and command 9 automates it in M2. The executor skips it.
- **CA6.** An increment over 250 changed lines splits at a test boundary, AC8 first (M2b). Never trim or weaken an assertion to fit.

## Judge rulings
- **JR1 (controller, from the unmutated control run).** V24 and V28 are wrong in one point: on the pinned binary the stderr notice does **not** reliably survive an output-limit kill. How often depends on load. Quiet host (load 13): lost in 1 of 120 `--bytecode` runs of the flood program one at a time, 49 of 120 at six in parallel, and 13 of 60 evaluator runs of a program that prints one stderr line first. Busy host (load 25 to 45): 27 of 60 one at a time, 38 of 60 on the evaluator. The code judge measured 2 of 240 and 28 of 240 on its own. The supervisor counts stdout and stderr against one limit, and once stdout crosses it, stderr that was not read yet is dropped (`cmd/ailang/run_policy_supervise.go` `copyCapped` at v1.0.0). It affects both engines and never changes exit code 3 or the `policy-result` line. World reads the child's stderr to the end: 60 of 60 overflow errors carried the notice. So:
  1. The flood row asserts admission, rc 3, reason, stage, one policy-result line and the digest, and nothing about the notice.
  2. The real-binary late-overflow row asserts nil output, `ErrHandlerOverflow` and the limit text only. This is a precaution, not a measured loss: there World stops the run, and the notice was present in 60 of 60 runs here and 480 of 480 of the code judge's.
  3. World's side is pinned without a race by a new `TestAilangRunKeepsStderrVerbatim` on the fake tool, two modes: `limited` (notice, `policy:` and `policy-result:` lines on stderr, rc 3) must come back byte-identical in `stderr`; `noisy` (notice on stderr, then more stdout than a lowered `bounds.maxOutputBytes`) must return `ErrHandlerOverflow` with the notice in the error. `MUT-FALLBACK-LOSS` and `MUT-OVERFLOW-NOTICE` are killed there.
  4. QUICKSTART §9 gains one sentence after the guidance: a run stopped at its output limit may lose its last stderr lines, this notice included.

- **JR2 (from the code judge: FAIL 76 on `3b946a32`, its one blocking finding being JR1's defect).** Three of its mutants survived, and one phrase lost its force:
  1. J3: a run with `bytecode:true` that needs a capability the operator did not enable is refused with the same reason and no dispatch as without it.
  2. J4: a run with `bytecode:true` on a path hidden by `deny_read` is refused the same way, with no dispatch.
  3. J8: `TestAilangRunWorktreeDeltaOnTheFakeTool` also runs with `bytecode:true`; the written file appears in `worktree_delta`.
  4. The description says `Declared effects must fit policy` again (5 more bytes, 11,169 of 11,200); the pinned text and phrase follow.
  5. QUICKSTART reads "Guidance for `bytecode`:".

## Planner corrections
- Use two independently capped increments despite design:5,49. M1 ships the complete opt-in and must pass with the existing real-binary tests and CI census. AC8 belongs to M2 because D:44–47,118–129,171–187 and host/daemon/setools_e2e_test.go:65–72,142–158 require both pins and HTTP.
- Command Q corrects V23’s 11149/3635 (design:169) to **11164/3635**. Only 36 canonical bytes remain. Measure again with command 1. E:311–331 counts top-level prose only. E:386–395 deletes descriptions before equivalence, so explicitly test prose first.
- `git grep -nF "ailang-run admits only"` returned exactly A:416,446, website/scripts/gen-tool-reference.mjs:138 and website/docs/agents/tools.md:317. Defer the website copies and website/docs/reference/transitions-manifest.md:158 per design:93. Preserve historical records. The §9 prompt is dynamically checked (cmd/ailang-worldd/quickstart_attended_test.go:62–76).
- AC4 hyphen paths are broker-only controls. A:65–81,399 rejects them before a plan. AC10 B:603–608 bypasses exec. Cover it explicitly. Env isolation and refused-server checks live in Caps (B:545–591), while EnvMatrix tests filesystem confinement (B:620–661). Retain every assertion per controller V26–27 (design:158–159).
- AC6 V28 (design:160) puts the notice inside the overflow error at 65536. Use the late output under the normal policy for this check, separate from the policy kill. No production changes in H. T:504–528 checks version and hashes actual bytes, so compare command H to the measured digest before real tests.
- Source only. No live operations. Later attended stopped-store publication and verified daemon upgrade or paired rollback (design:118–126). Old daemon refuses true with `unknown payload key "bytecode"` (R:579–585). Old planner rejects the key even when false (A:87–100,410–419).

## Files and line budgets
Use the letters below for file references. Count +added/−deleted, including tests and formatting, against each milestone’s starting tree. Hard cap 250 per milestone. Total 427 planned. H and T are reference files only, except temporary mutations.
|Key|Path|M1 +/−|M2 +/−|
|---|---|---:|---:|
|A|`packages/se-tools/se_tools/run.ail`|+39/−13|—|
|P|`packages/se-tools/transitions.json`|+6/−2|—|
|R|`host/broker/handlers_ailang_run.go`|+15/−3|—|
|H|`host/broker/handlers_ailang.go`|—|—|
|Q|`docs/QUICKSTART.md`|+10/−1|—|
|C|`host/coordinator/setools_run_test.go`|+19/−0|—|
|B|`host/broker/handlers_ailang_run_test.go`|+59/−1|+173/−10|
|D|`host/daemon/setools_run_e2e_test.go`|—|+27/−1|
|E|`host/coordinator/setools_descriptor_test.go`|+39/−1|—|
|Y|`.github/workflows/ci.yml`|—|+2/−0|
|G|`scripts/verify_ail.sh`|+3/−3|—|
|T|`host/broker/handlers_ailang_test.go`|—|—|

## M1 · Opt-in plan, argv and compatibility · +190/−24 = 214
- Before editing A, read the pinned prompt and builtins list in full (omit wc pipes for study) and check std/json (S). Keep pure planning in the package, decoding and argv in Go. No kernel, policy, permissions, result schema, operator option, worker or capsule change (A:34–45, H:718–782, host/capsule/capsule.go:220–243, design_docs/semantic-laws.json:68).
- **AC1–2.** In A:6–15,34,87–101 document the flag and optional key, import `asBool`, extend `argKeyAllowed(k: string) -> bool ! {}` ensures first, then body with exactly lowercase `bytecode`. Append inline cases 9/10 for bytecode true and Bytecode false. Preserve shared blocks (host/coordinator/setools_package_test.go:539–621).
- Keep dispatch, top keys/phase, args object and first unknown key ahead of path and args_json types, path safety and JSON decoding, then stdin type/bytes, argv, caps (A:279–354,378–434). Change A:416 and main_test_2 at 446 to `unknown argument "${k}"; ailang-run admits only: path, args_json, stdin, argv, caps, bytecode` with k substituted (limit in row 2).
- Add private `parseBytecode(args: Json) -> Result[bool, string]` before runPayload. Match get on bytecode, absent → Ok(false), present → strict asBool, Some(b) → Ok(b), None → Err with `argument "bytecode" must be a boolean`. Match this after successful parseCaps in planRun, Err → refusal, Ok → existing effectPlan with the bool passed last to runPayload.
- Use `runPayload(path: string, argsJSON: Option[string], stdin: Option[string], argv: Option[[string]], caps: Option[[string]], bytecode: bool) -> Json` (A:356–388). Append one kv using jb(true) after sorted caps only on true, else append an empty list. Preserve path,args_json,stdin,argv,caps order and omissions. Keep runEffect (Env → Ailang.RunEnv, Net → Ailang.RunNet, otherwise Ailang.Run), e1/worktree/cost 1, finish false, result null (A:139–150,189–215).
- Append main_test_31–34 after A:502 for args.ail with true, false, 1, null. Use exact A:443–446 envelopes with true payload `{"path":"args.ail","bytecode":true}`, false identical to main_test_1, invalid effects [] and result ok false with exact refused text. In C:37–118 extend `TestSeToolsRunPlansStdinArgvCaps` with these same four independent runPlanBytes/runRefusalBytes rows, plus `"true"`, [], {}, Bytecode unknown (`unknown argument "Bytecode"; ailang-run admits only: path, args_json, stdin, argv, caps, bytecode`), simultaneous empty caps + null (`argument "caps" names no capability` wins), and true on C:70–73 Env/Net examples. Assert exact bytes, parsePlan, count and cost.
- **AC3–4.** In R:509–597 add `bytecode bool` to runRequest and append `"bytecode"` to runPayloadKeys. In `parseRunPayload(effect string, payload []byte) (runRequest, error)` after decodePayloadObject add switch case before default. Use `var b *bool`, refuse if `json.Unmarshal(value, &b) != nil || b == nil`, else assign *b. Preserve unordered field iteration, alias/unknown handling, required path, default caps and effect match, then deny_read, operator, variant verification, dispatch (H:718–744).
- In B:230–274 extend `TestAilangRunRefusalsBeforeAnyExec` for path s.ail and 1, `"true"`, [], {}, null with Why `bytecode must be a boolean`, and `Bytecode:true` with `key "Bytecode" aliases "bytecode"`. Require *AilangToolRefusalError, exact Why for new rows, prefix `broker: Ailang.Run refused: ` and zero dispatches even on refusal mismatch (check counter before fatal) (H:391–405, T:138–168,190–200).
- Update R:617–631 comment and `runArgv(policyPath string, req runRequest) []string`. Append one `--bytecode` iff req.bytecode immediately after policy path. Never pass `--strict-bytecode`, `--verify-contracts` or widening flags. In B:314–344 retain old rows, use slices.Equal on new full vectors. For true expect `["run","--policy",P,"--bytecode","--args-json","1","--","m.ail","--","--bytecode"]` and without JSON/argv `["run","--policy",P,"--bytecode","--","m.ail"]`. Also test absent with literal path and argv `--bytecode` expecting `["run","--policy",P,"--","--bytecode","--","--bytecode"]`. P = h.policyPath. Preserve exact piped stdin and policy checks in `TestAilangRunArgvAndStdinPlumbing`.
- **AC2.** Add B `TestAilangRunBytecodeDefaultCompatibility(t *testing.T)` using a fresh newFakeRunHandler(t,testRunOp) per absent, false, true with m.ail. Execute Ailang.Run/worktree/1, no error, one dispatch. Compare bytes directly to a frozen copy of host/broker/worktree_delta_test.go:293–295 (literal want, no re-marshalling) for all three. Check slices.Equal argv `["run","--policy",P,"--","m.ail"]` for absent/false, inserting just `--bytecode` before `--` for true.
- **AC9.** Replace only the run description in P:425–428 and add optional inputSchema.properties.bytecode after caps (P:429–474). Leave path alone required and additionalProperties false. Use these exact values in order.
````text
Run episode-worktree AILANG under policy (8 s timeout). Exact caps default IO/FS; never Env+Net. Extra caps need operator enablement; Env/Net need Ailang.RunEnv/Ailang.RunNet grants (else Ailang.Run). Net: only operator-listed loopback host:port; other targets/redirects refuse. args_json=entry JSON; stdin=text (absent=empty); argv follows inner `--` (schema limits). Declared effects must fit policy; unrequested FS budget=0 fails at use. Denied programs never run: inspect decision.missing_from_policy; narrow effects/request authorized caps. Inner refusal may exit 0: inspect stdout/stderr. Inner effects use policy, not broker calls. path: non-empty relative, no `..`/leading `-`; policy confines symlinks/protected paths. Unknown keys refuse. Returns admission/exit/limit/stdout/stderr/policy/World plan/effect refs; one effect call/commit.
{"type":"boolean","description":"Default false; VM for loop-heavy pure work, not short programs. std fs/env/net fallbacks print stderr notices; error wording/deep recursion differ."}
````
In E:30–54 add case ailang-run with patch(e,"inputSchema","bytecode",raw) using that independent literal. In `TestSeToolsDescriptorCompaction` before E:386–393 deletes description, require exact run description (double-quoted Go string), plus a separate strings.Contains loop with one nonfatal error per missing phrase below. Use t.Errorf for full-text drift so the phrase loop always runs. Keep DeepEqual including nested guidance, baseline SHA and 13947/7430, candidate limits 11200/3800 (E:311–396).
- ``under policy (8 s timeout)``
- ``Exact caps default IO/FS; never Env+Net``
- ``Extra caps need operator enablement; Env/Net need Ailang.RunEnv/Ailang.RunNet grants (else Ailang.Run)``
- ``only operator-listed loopback host:port; other targets/redirects refuse``
- ``argv follows inner `--` (schema limits)``
- ``Declared effects must fit policy; unrequested FS budget=0 fails at use``
- ``Denied programs never run: inspect decision.missing_from_policy``
- ``Inner refusal may exit 0: inspect stdout/stderr``
- ``Inner effects use policy, not broker calls``
- ``policy confines symlinks/protected paths``
- ``Unknown keys refuse``
- ``one effect call/commit``

- In Q:928,970–985 document optional boolean, default false, `--bytecode` under unchanged policy, request recorded, no engine in result. Include the exact complete property description as a single uninterrupted string and inline `{"path":"benchmark/solution.ail","bytecode":true}`. Explain how to create benchmark/ and put the §9 hello program there with module benchmark/solution, pass the object as tools/call arguments and expect `hello from ailang-run`. Preserve both existing curl bodies (host/daemon/setools_e2e_test.go:624–660). In E’s compaction test read docs/QUICKSTART.md via seToolsRepoRoot and require guidance and example verbatim in §9. In M1 feed the verbatim example to C as an extra true plan row. Exercise the documented call verbatim in a disposable §9 test rig outside the sandbox (expect rc 0 and hello stdout). Automate that same call in D in M2.
- Run J expecting `84 10 34`. In G:991–992,1034 change only run argKeyAllowed 8→10, main 30→34 and EXACT_SE_TESTS 1195→1201. Keep required identities and world counts (G:445–446,507,899). Keep host/verifygate/module_manifest_gate_test.go:55–98,221,444–485 at 47 files, 45 modules and 16/16, including both read.ail mutant arms. Command H after the final A edit gives the new raw SHA-256 for E:409 only. Keep host/coordinator/testdata/se-tools-descriptor-baseline.json, its SHA (E:17–18,335–348) and historical hashes unchanged. Require `TestSeToolsDescriptorSourceEquality` all ten and `TestSeToolsManifestPublishes` 21 names/triples, revision 1 then UNCHANGED (cmd/world-publish/setools_manifest_test.go:25–109).

### M1 mutants
|Mutant|Single edit|Single killer and required failure|
|---|---|---|
|MUT-PLAN-KEY|A Remove the true kv from runPayload, leaving cap serialization intact.|`TestSeToolsRunPlansStdinArgvCaps` · true plan lacks bytecode|
|MUT-PLAN-LOOSE-BOOL|A In parseBytecode change asBool None from Err to Ok(false).|`TestSeToolsRunPlansStdinArgvCaps` · 1 plans instead of refusing|
|MUT-PLAN-ORDER|A At planRun entry return the boolean refusal immediately if parseBytecode errs.|`TestSeToolsRunPlansStdinArgvCaps` · empty caps must win|
|MUT-FALSE-PAYLOAD|A Replace the empty bytecode list on false with one kv for bytecode using jb(false).|`TestSeToolsRunPlansStdinArgvCaps` · legacy bytes differ|
|MUT-RESULT-FIELD|H Add Engine string with JSON tag "engine" (no omitempty) to runResult.|`TestAilangRunBytecodeDefaultCompatibility` · literal result differs|
|MUT-FALSE-VM|R Replace req.bytecode = *b with req.bytecode = true.|`TestAilangRunBytecodeDefaultCompatibility` · explicit false gets a flag|
|MUT-NULL-IS-FALSE|R Unmarshal directly into req.bytecode, refusing only unmarshal errors and removing pointer checks.|`TestAilangRunRefusalsBeforeAnyExec` · null must refuse without dispatch|
|MUT-ALIAS|R Remove bytecode only from runPayloadKeys.|`TestAilangRunRefusalsBeforeAnyExec` · Bytecode gets unknown instead of alias|
|MUT-LATE-BYTECODE|R Move the conditional flag append after append(args,"--",req.path).|`TestAilangRunArgvAndStdinPlumbing` · true vector differs|
|MUT-ARGV-ENGINE|R Use req.bytecode \|\| slices.Contains(req.argv,"--bytecode") as flag condition.|`TestAilangRunArgvAndStdinPlumbing` · literal argv selects VM|
|MUT-PATH-ENGINE|R Use req.bytecode \|\| req.path=="--bytecode" as flag condition.|`TestAilangRunArgvAndStdinPlumbing` · literal path selects VM|
|MUT-DELETE-GUIDANCE|P Delete "not short programs" only in the bytecode description.|`TestSeToolsDescriptorCompaction` · nested property equivalence fails|
|MUT-DROP-SAFETY|P Delete "Unknown keys refuse." from run description.|`TestSeToolsDescriptorCompaction` · named missing substring error|
|MUT-PROSE-PADDING|P Append 200 ASCII x characters to run description.|`TestSeToolsDescriptorCompaction` · candidate byte budget fails|
|MUT-QUICKSTART|Q Replace true with false only in the new inline example.|`TestSeToolsDescriptorCompaction` · verbatim example missing|
|MUT-SOURCE-PIN|A Append a blank line after the final brace without rehashing.|`TestSeToolsDescriptorSourceEquality` · run.ail raw SHA differs|
|MUT-QUICKSTART-TEXT|Q Delete "deep recursion differ" from Q only.|`TestSeToolsDescriptorCompaction` · guidance missing from §9|
|MUT-ARG-KEY|A Delete bytecode disjunct from argKeyAllowed body alone.|`TestSeToolsRunPlansStdinArgvCaps` · true plan refused as unknown|

## M2 · Pinned engine, confinement and recorded request · +202/−11 = 213
- **AC10.** In B:446–499 add `bytecode bool` to runFixture. Add `func (f *runFixture) runBody(t *testing.T, payload map[string]any) []byte` to clone the map (maps.Clone), add bytecode:true only for VM and marshal or fatal. In `func (f *runFixture) exec(t *testing.T, payload map[string]any) runResult` replace B:481 with `body := f.runBody(t, payload)` before caps/effect selection. Also replace B:604’s raw symlink bytes with runBody for linkentry.ail and []string{"IO"}, preserving the direct error path.
- Add `func runEngines(t *testing.T, check func(*testing.T, bool))` over evaluator/false then bytecode/true using sequential t.Run. Each parent `TestAilangRunCapsOnTheToolBinary`, `TestAilangRunEnvConfinementMatrix`, `TestAilangRunBytecodeOnToolBinary` (each takes `t *testing.T` and returns nothing) calls toolBinary(t) before runEngines, preserving top-level local SKIP (T:491–515). Move the two old bodies at their original indentation to `checkRunCaps(t *testing.T, bytecode bool)` and `checkRunEnv(t *testing.T, bytecode bool)`. Set f.bytecode immediately after each newRunFixture, inside both topology arms (B:510–515,620–625).
- In exec after decode assert admitted → one stderr line starting policyLinePrefix, otherwise zero (split lines, exclude policy-result). Add explicit ExitCode checks at old call sites missing them (B:533,571,589,594,611). In the original matrix static Net missing → 2, readit budget, escaped args.ail and protected wr.ail except ok-env.txt → 1, all remaining admitted including handled ERR → 0 (B:359–364,521–658, H:785–864). Require `⚠ bytecode:` on the Env probe and protected FS matrix iff the wrapper’s bytecode argument is true (design:160–162). For the symlink, decode the runBody bytes and check true for VM and key absent for evaluator. Pass those same bytes to Execute. Require *AilangRunEnvelopeError, rc 1, zero policy lines, `is outside fs_sandbox`, no outside ran.
- Preserve all original checks on both engines. Include exact task stdout, policy mode/caps, one POST, missing [Net], ERR with `DisallowedHost("127.0.0.1")` (both ports), localhost, ::1, 127.0.0.2 with same quoting, redirect `E_NET_DOMAIN_BLOCKED`, zero requests before positive GET, Env `<none>\n`, literal argv, `E_BUDGET_OPERATOR` without data, both topologies, `E_FS_PROTECTED`, protected bytes, allowed write and `escapes sandbox` without sibling data (B:521–659, design:158–162).
- **AC5–7.** Add B `checkRunBytecode(t *testing.T, bytecode bool)` for the third wrapper. Use local `r := newRealFixture(t,"init")` per engine, wrap as `&runFixture{realFixture:r,rh:r.h,bytecode:bytecode}` and use exec for structured results. Check digest via command H and TestToolBinaryIsTheMeasuredRelease, use realBinRef (T:491–528,568–620). No listeners. Keep probes as Go test strings rec.ail, bridge.ail, flood.ail and late.ail under r.root via mustWrite. Match module names and ai_check each with r.op before running (B:514–519).
- AC5 rec uses pure non-tail `depth(n: int) -> int` returning 0 at zero else 1 + depth(n−1), main prints depth(50000). Require admitted, rc 1, stderr contains `RT_REC_003` for evaluator or `vm: stack overflow` for VM and excludes the other. No elapsed-time test (design:109,149,177).
- AC7 both engines, default caps wr.ail with args_json encoding ".git/config" → admitted rc 1 `E_FS_PROTECTED`, no wrote and r.assertProtectedUnchanged(t). readit.ail with []string{"IO"} → admitted rc 1 `E_BUDGET_OPERATOR`, no hello from ep1 in either stream. Require one policy line each (R:255–269, T:531–537,592–609,663–671).
- AC6 VM only after both-engine controls. Use IO/FS with println from std/io and readFile/writeFile from std/fs. Bridge copies data.txt into copy.txt via readFile/writeFile and prints the read value. Require admitted rc 0, exact file `hello from ep1\n`, stdout `hello from ep1\n\n`, stderr names `std/fs.readFile` and `std/fs.writeFile`. For every structured VM bridge case require notice prefix `⚠ bytecode:` at byte 0 with function name before the policy line (design:150,160,170).
- Flood reads data.txt then prints it with 8192 x characters (std/string.repeat, command R). Write a sibling of r.policyPath with `max_output_bytes = 2048` inserted on its own line before `[budgets]`, via strings.Replace once on the base policy, verify insertion and open via r.handler(t,path) (R:177–213, T:612–621). Use a copy of the runFixture with that rh. Require admitted rc 3, decode Limit reason `output_limit`, stage `execute`, retained read notice and one policy-result line. Compare the result Policy.Digest to the selected handler’s policyDigest.
- Late prints 300000 x characters plus newline before reading and printing data.txt. Original r.h and policy → admitted rc 0, exact stdout and leading read notice. Repeat late last with only r.h.bounds.maxOutputBytes = 65536. Use r.h.Execute directly with Ailang.Run/worktree/1 and runBody. Require nil output, errors.Is(err,ErrHandlerOverflow) and both `handler subprocess output overflow: limit 65536 bytes` and `⚠ bytecode:` with `std/fs.readFile` inside err.Error() (H:740–754, host/broker/handlers.go:22–27,56–65,113–126,224–237, design:160).
- **AC8.** In D `TestSeToolsRunBenchmarkTasksEndToEnd` append a fifth local benchTask to the slice returned by benchTasks before the loop (D:87–109,171–223). Use id bytecode, benchmark/solution.ail with the §9 hello program renamed via strings.Replace(seHelloProgram,"module hello","module benchmark/solution",1), read the exact inline example from Q §9 (use os.ReadFile("../../docs/QUICKSTART.md"), isolate §9 and extract the exact argument object between backticks, json.Unmarshal into map[string]any, assert exact path and boolean true), broker.EffectAilangRun, stdout `hello from ailang-run\n`, caps FS,IO. Leave shared replay inputs untouched (D:326–368).
- After the preparatory writes snapshot r.entryCount(), then require a successful call, admission, rc 0, stdout, policy caps, one effect and one entry increment. After r.effectRequest require stored req["bytecode"] == true (typed bool) only for the new task, absent otherwise, and no "bytecode" key even null via comma-ok in StructuredContent for all. Keep single POST (D:132–165,186–222, host/daemon/setools_e2e_test.go:370–399).
- **CI.** Insert exactly two continued lines after Y:601 for TestAilangRunEnvConfinementMatrix and TestAilangRunBytecodeOnToolBinary. Keep Caps and daemon benchmark. Require native job PASS without SKIP for all four parents, both named engine children for each broker wrapper in verbose runs, and both Env topologies. Run command Z for missing and SKIP controls. Keep tool export and existing loop (Y:582–602,616,654–663).

### M2 mutants
|Mutant|Single edit|Single killer and required failure|
|---|---|---|
|MUT-IGNORE-BYTECODE|R Delete the conditional --bytecode append in runArgv.|`TestAilangRunBytecodeOnToolBinary` · VM recursion reports evaluator marker|
|MUT-STRICT-BYTECODE|R When req.path is bridge.ail substitute --strict-bytecode for --bytecode in runArgv.|`TestAilangRunBytecodeOnToolBinary` · bridge cannot succeed|
|MUT-FALLBACK-LOSS|H After composeRunOutcome success in executeRun, trim result.Stderr from the start to the first policyLinePrefix only if exitCode == 3 and the prefix exists.|`TestAilangRunBytecodeOnToolBinary` · flood loses leading notice|
|MUT-LATE-NOTICE|H After composition if len(stdout)>300000 prepend "\n" to result.Stderr.|`TestAilangRunBytecodeOnToolBinary` · late notice offset is nonzero|
|MUT-OVERFLOW-NOTICE|H At H:750 return nil,err without the stderr wrapper.|`TestAilangRunBytecodeOnToolBinary` · overflow lacks read notice|
|MUT-VM-DROP-POLICY|R For req.bytecode and path wr.ail replace args with []string{"run"} before flag insertion.|`TestAilangRunBytecodeOnToolBinary` · protected run loses admitted policy envelope|
|MUT-VM-NO-BUDGETS|R For req.bytecode and path readit.ail append --no-budgets immediately after --bytecode.|`TestAilangRunBytecodeOnToolBinary` · budget refusal or admitted policy envelope lost|
|MUT-DROP-PROVENANCE|A Pass false instead of decoded bool to runPayload.|`TestSeToolsRunBenchmarkTasksEndToEnd` · stored request lacks true|
|MUT-RESULT-ENGINE|H Add Bytecode bool with JSON tag "bytecode" to runResult, no omitempty, set result.Bytecode = req.bytecode before H:762.|`TestSeToolsRunBenchmarkTasksEndToEnd` · structured result gains forbidden key|
|MUT-VM-ENV-LEAK|H At H:743 for req.bytecode append "WORLD_SESSION="+os.Getenv("WORLD_SESSION") to h.childEnv() using a local env slice. Use only B:512 synthetic parent value.|`TestAilangRunCapsOnTheToolBinary` · Env probe loses `<none>`|
|MUT-VM-MATRIX|B Force f.bytecode=false only inside checkRunEnv.|`TestAilangRunEnvConfinementMatrix` · VM protected write lacks fallback notice|
|MUT-VM-LINK|B Assign B:604 literal bytes to body in place of runBody, retaining the body check.|`TestAilangRunCapsOnTheToolBinary` · VM symlink body missing true|
|MUT-SKIP-ENV|Y Delete only the added Env census line.|`Assert real-binary tests executed` · missing Env log incorrectly accepted|
|MUT-SKIP-VM|Y Delete only the added Bytecode census line.|`Assert real-binary tests executed` · missing VM log incorrectly accepted|
|MUT-LIMIT-STAGE|H At H:846 replace result.Limit with raw JSON {"reason":"output_limit","stage":"compile"}.|`TestAilangRunBytecodeOnToolBinary` · flood stage must equal execute|

## Result (iteration 596)

M1, M2, M2b, JR1 and JR2 landed in PR #1175, merge `ff29064b`, at 208, 225, 26, 45 and 55 changed lines. M2b exists because M2 with AC8 came to 251 lines (CA6).

- **Code judge:** FAIL 76 on `3b946a32`, with one blocking finding: the flood row asserted a notice that the binary can drop (JR1). After JR1 and JR2, PASS 93 with none blocking on `a0214151`. It found no way to widen access through `bytecode`.
- **Mutants:** the executor ran 20; the controller ran the 13 that need sockets or git, through build overlays. All 33 end red, and so do the judge's three survivors since JR2. `MUT-FALLBACK-LOSS` and `MUT-OVERFLOW-NOTICE` count only as run against JR1's fake-tool test.
- **Known limits.** An output-limit kill can lose the program's last stderr lines on either engine (sunholo-data/ailang#2890). A duplicate `bytecode` key resolves to the first value in the package and would to the last in Go; Go only ever receives the package's own payload.
- On the VM, a function with its own `@limit` or `@min` also runs on the evaluator and prints a notice. Notices count against the output limit, so a run close to it can pass on the evaluator and be stopped on the VM.

## Commands and coverage
Command IDs refer to the JSON `commands` object, separate from file keys. Run from the worktree root with bash or zsh. The function runs one ID per isolated directory. For example `world596leg C` runs the coordinator census.
```bash
world596leg() (
  export AILANG_BIN="$HOME/.pinned-ailang/v1.0.0/ailang" GOCACHE="$HOME/.cache/ailang-mission-go"
  export WORLD_PKG_AILANG_BIN="$AILANG_BIN" WORLD_TOOL_AILANG_BIN="$AILANG_BIN"
  iso=$(mktemp -d "$TMPDIR/plan596.XXXXXXXX") || exit 1
  export AILANG_STATE_DIR="$iso/state" AILANG_CACHE_DIR="$iso/cache"
  command_text=$(python3 -c 'import json,sys; print(json.load(open("design_docs/planned/sprint_w-ailang-run-bytecode.json"))["commands"][sys.argv[1]])' "$1") || return 1
  bash -c "$command_text"
)
```
- Run independent commands side by side with fresh isolation per leg. Poll any background job in a bounded loop. Require `go vet ./...` and empty gofmt output. Require named PASS without SKIP and no empty selectors. Run each controller command individually on a suitable runner, W14 only with configured Chrome.
- For each mutant alone record the named failing assertion, restore by reversing only that edit, rerun green. Compilation failure, timeout, empty selection, skip or unrelated failure never counts. Mutation-only edits must disappear. No Git writes or live operations by the planner. Use only disposable test stores.
- Count additions plus deletions including tests and formatting versus the start of each milestone, hard cap 250 each. Keep all assertions. The controller handles commits.
- Both milestones run S R H J O A V N C B U D W F P G L M T I Y. Require A to print 45 modules and 16/42/1201, J 84/10/34, E measurements from command C, and no changes to 21 publish entries (host/coordinator/setools_package_test.go:261–287). M1 also runs 5. M2 adds Z (58 names, synthetic controls) and controller 6. Q is a baseline-only estimate.
- Both need controller 7–9, X, K/K1/K2, D1–D12, W1–W14. Use original tests at M1. M2 repeats them plus the new VM parent. Commands 0–9 are exact single-test reruns in this order, zero-based.
`TestSeToolsRunPlansStdinArgvCaps`, `TestSeToolsDescriptorCompaction`, `TestSeToolsDescriptorSourceEquality`, `TestAilangRunArgvAndStdinPlumbing`, `TestAilangRunRefusalsBeforeAnyExec`, `TestAilangRunBytecodeDefaultCompatibility`, `TestAilangRunBytecodeOnToolBinary`, `TestAilangRunCapsOnTheToolBinary`, `TestAilangRunEnvConfinementMatrix`, `TestSeToolsRunBenchmarkTasksEndToEnd`.

### Focused selectors and all 55 baseline matches
Command N is the discovery control. Each entry below gives its execution ID, with each test name listed once per package. Require N to add only command 5 in M1 and command 6 in M2.
- cmd/ailang-worldd/cliwalk_e2e_test.go — W2 `TestCLIAgainstSeToolsDaemon` (245)
- cmd/ailang-worldd/preset_test.go — K1 `TestPresetInitSeToolsModeAndModel` (456)
- cmd/world-publish/setools_manifest_test.go — P `TestSeToolsManifestPublishes` (25)
- host/broker/handlers_ailang_run_test.go — B `TestAilangRunRefusalsBeforeAnyExec` (230), `TestAilangRunVariantUnverifiedIsRefused` (300), `TestAilangRunArgvAndStdinPlumbing` (314) · 7 `TestAilangRunCapsOnTheToolBinary` (510) · 8 `TestAilangRunEnvConfinementMatrix` (620) · X `TestAilangRunTamperedVariantIsRefused` (666)
- host/broker/handlers_ailang_test.go — B `TestAilangRunArgvPutsDashDashBeforeThePath` (346), `TestAilangRunWithoutADecisionIsRecordedFailed` (371) · K `TestAilangRunOutcomeShapesOnTheToolBinary` (833)
- host/broker/package_scope_dispatch_test.go — B `TestPackageScopeDescriptorShape` (12)
- host/broker/worktree_delta_test.go — B `TestAilangRunWorktreeDeltaOnTheFakeTool` (283), `TestAilangRunWorktreeDeltaErrorIsRecorded` (343)
- host/broker/worktree_delta_tool_test.go — K `TestAilangRunLeavesNoCacheInTheWorktreeDelta` (43), `TestAilangRunWorktreeDeltaRecordsAWrittenFile` (67)
- host/coordinator/capsule_template_test.go — C `TestCapsuleWarmEqualsColdForSeTools` (74)
- host/coordinator/package_scope_archive_test.go — C `TestPackageScopedReplayArchivedDescriptor` (34)
- host/coordinator/setools_descriptor_test.go — C `TestSeToolsDescriptorCompaction` (334), `TestSeToolsDescriptorSourceEquality` (399)
- host/coordinator/setools_exec_test.go — C `TestSeToolsExecDescriptor` (40), `TestSeToolsExecPlans` (92)
- host/coordinator/setools_package_test.go — C `TestSeToolsReadRangePlansAdmittedByPlanLaw` (216), `TestSeToolsPlansAdmittedByPlanLaw` (261), `TestSeToolsPathPredicateRefusesBeforeAnyEffect` (367), `TestSeToolsCLIRefusesFmtWriteBeforeAnyEffect` (401), `TestSeToolsFinishPhases` (434), `TestSeToolsSharedCoreIsByteIdentical` (539)
- host/coordinator/setools_run_test.go — C `TestSeToolsRunPlansStdinArgvCaps` (37)
- host/daemon/setools_descriptor_test.go — D1 `TestSeToolsDescriptorLiveExactEight` (16)
- host/daemon/setools_e2e_test.go — F `TestSeToolsModuleRootResolvesBareImports` (1000), `TestSeToolsPackageCacheResolvesRegistryImports` (1037) · D2 `TestSeToolsMCPEndToEnd` (410) · D3 `TestSeToolsExamplesSearchWithoutCorpusRefuses` (575) · D4 `TestSeToolsWorkspaceExecWithoutProfileRefuses` (598) · D5 `TestSeToolsQuickstartPayloadsVerbatim` (624) · D6 `TestSeToolsMCPVisibilityFollowsGrants` (667) · D7 `TestSeToolsA2AEndToEnd` (707) · D8 `TestSeToolsA2APostEffectFailureIsMapped` (801) · D9 `TestSeToolsMCPPostEffectFailureIsLogged` (859) · D `TestSeToolsE2EBinaryVersions` (87) · D10 `TestSeToolsSurfaceTaggedInLog` (924)
- host/daemon/setools_run_e2e_test.go — 9 `TestSeToolsRunBenchmarkTasksEndToEnd` (171) · D11 `TestSeToolsRunEnvGrantAndBudget` (238) · D12 `TestSeToolsRunReplayIsByteEqual` (326)
- host/transitionreg/epoch_test.go — T `TestPublishSetEpochCheckIsPerDescriptorInterpreter` (113)
- host/transitionreg/package_scope_shape_test.go — T `TestPackageScopeDescriptorShape` (11)
- host/transitionreg/transitionreg_test.go — T `TestPackageScopeDescriptorStaysInert` (106), `TestPackageGrantCutDescriptorFence` (137), `TestProposalDescriptorAgreementRefusals` (247), `TestDescriptorIdentityAndContentUpdate` (934), `TestDescriptorValidationRefusals` (964)
- host/verifygate/module_manifest_gate_test.go — G `TestSeToolsGateArmsAreLoadBearing` (444)
- host/worktree/worktree_test.go — K2 `TestRemoveRegisteredLendsDescriptor` (188)

### Additional command-side publication paths
W1–W3 in order cover TestCLIPackageWorkerToolListRendering, TestCLIAgainstSeToolsDaemon and TestCLINoGenesisIsNoWorldHead (cmd/ailang-worldd/cliwalk_e2e_test.go:70–155,231–246,352–353). W4 covers TestQuickstartSection9FlagsMatchTheCLI (quickstart_se_test.go:58–154).
W5–W12 cover TestDemoSeedReadTestCheck, TestDemoSeedRejectsToolReportRefusals, TestDemoSeedProofStage, TestDemoSeedApprovalPacket, TestDemoSeedWhyNamedLinks, TestDemoSeedManifestReferences, TestDemoSeedEndToEnd, TestDemoSeedRosterKindMismatchRefuses via cmd/ailang-worldd/demo_test.go:556–627,679,751,887,1317,1697–1740,2196,2343,2412.
W13–W14 cover TestMarketingStillRoutes and TestMarketingChromeSixShots via cmd/ailang-worldd/marketing_still_test.go:128–133 and marketing_chrome_test.go:51–55,122,164–215. Preserve the existing Chrome opt-in.

## Untouched baseline
- At 5ab8f75a1a75daa2d1aa1088122febd657b2f7d8 before writing either file, git status --short was empty. S printed 3022, 412, asBool(Json) -> Option[bool]. R printed repeat(string, int) -> string. H returned tool 9d9788f1b1f88be993ccac998fdc180f71268e340758cf56b42ea9a5d352ccba, run add740e9… and baseline 240840ca….
- J printed 78 8 30. A printed “16/16 required world/ identities verified across 45 module(s)” and “verify gate PASSED: 16 required identities verified, 42 named tests pass, 1195 se-tools named tests pass”. N listed 55 tests. V (`go vet ./...`) and O were silent with exit 0. C passed 13 including 11126/3791 and 10 hashes. Q (in-memory projection only) printed 8 11164 3635.
- Go ok seconds by command B 12.917s, C 45.004s, P 17.401s, D 0.741s, F 4.979s, G 68.389s, W 0.943s, I 0.186s, T 1.748s, L 1.074s, U 5.970s, Y 0.235s, M 30.471s, 0 4.057s, 1 0.564s, 2 0.736s, 3 5.936s, 4 10.497s.
- Z expected red on base. An omitted Env PASS was accepted (“REAL BINARY PASS count=56”). With the two names projected in memory the same positive, missing and PASS-plus-SKIP probes reported “58 census controls passed”. Synthetic log controls do not establish engine execution.
- Socket commands 7–9, X, D1–D12, W1–W14 are UNINFORMATIVE UNDER SANDBOX and were excluded (B:392–395,452–456,667, D:44–47,118–129, host/daemon/setools_e2e_test.go:142–158, cmd/ailang-worldd/{cliwalk_e2e_test.go:93,demo_test.go:599,marketing_chrome_test.go:199,quickstart_se_test.go:154}). W14 needs configured WORLD_CHROME (marketing_chrome_test.go:51–55).
- Controller only for Git-writing fixtures K/K1/K2 and future 6 (T:553–588, cmd/ailang-worldd/preset_test.go:456–477, host/worktree/worktree_test.go:188–208). Commands 5 and 6 have no baseline test. Implementation, mutations, live rollout and CI remain unverified.
