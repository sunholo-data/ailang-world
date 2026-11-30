# w-ailang-semantic-share: keep World's laws in AILANG, and the v1.0.0 pin — r0

**Status:** r0, **attended 2026-11-28**. Not quorum-reviewed. The loop's pick-time designer
re-measures §1 and §4 at its base and runs the quorum as usual. Nothing here waives a gate.
**Queue row:** 275. **Rulings:** D-WORLD-126 = A (gate-primary and the teaching prompt to
v0.64.1), D-WORLD-127 = A (measure now, ratchet after S5), D-WORLD-128 = A (S1 next, ahead of the
next row 243 V4 sprint: S9d, since S9c landed in iteration 450 first; S2–S5 after row 243 V4), all RESOLVED attended 2026-11-28 — see §7.

## §0 What Mark asked (2026-11-28)

> *"we are looking at making sure ailang world is using ailang where it makes sense and not
> slipping to go"*

Then, on the measurement and recommendations: *"can you take care of this?"*

## §1 Problem (measured at `ffd70358`)

By the charter's own rule this is drift. Coding standard S3 says: *"A FALLING `.ail` share … is
drift against S3."* The share fell by more than half, and nothing noticed, because the S3 ledger
has one row (2026-08-04) and S3 is scored by the evaluator rather than checked by a machine.

| Measure (ledger repro: `wc -l`, non-test vs test `.go` under `host/ cmd/`) | 2026-08-04 | 2026-11-28 |
|---|---|---|
| `.ail` core (`world/`) | 434 | 696 |
| `.ail` checked docs (`design_docs/**`, all sketches) | 809 | 1,749 |
| `.ail` packages (unique; excludes the 725-line `world-core` copy of `world/`) | — | 4,096 |
| Go host, non-test (`host/ cmd/`) | 6,773 | 89,283 |
| Go tests (`host/ cmd/`) | 10,506 | 170,967 |
| `.ail` share, like for like (core + docs vs Go host) | 15.5% | **2.7%** |
| `.ail` share, all unique `.ail` (6,645) vs all non-test Go (91,359) | — | **6.8%** |

Activity since 2026-09-01: **2** commits touch `world/*.ail`, **19** touch package or sketch
`.ail`, **594** touch `host/` or `cmd/` Go.

**Landed after this measurement:** row 274 M1 (`8acbb393`) added `design_docs/sketches/appmanifest.ail`, 247 lines and 23 contracted laws, with `host/appmanifest/drift_test.go` reading the sketch. That is the pattern §2 asks for. The loop's designer re-measures §1 at its base.

The `.ail` that exists is in good shape. Every contract gives the same result on v0.41.0,
v0.54.15 and v0.64.1: 156 verified (70 in `world/` and the sketches, 16 in `world-core`, 70 in
`se-tools`) and 41 uncontracted. So the problem is not rotting AILANG. New decision logic has
been going into Go.

### §1.1 Line share is the wrong thing to steer by

S2 puts effects in Go on purpose. The daemon, the store, the sandbox, HTTP, crypto and the CLI
plumbing are Go and should stay Go. The audit (§4) puts the realistic law-shaped Go at
**3–5k lines** of 91k. Giving every one of those an `.ail` source would lift the line share to
roughly 9–10%, no higher. A line-share target would push the wrong things into AILANG.

**The measure this doc proposes instead: law coverage.** Keep an inventory of World's laws (pure
decisions over typed facts: refusal orders, state transitions, admission, validation,
canonical keys). For each one, record whether an `.ail` source with contracts exists and whether
a drift test that **parses** that source binds the Go copy. Line share stays in the ledger as a
secondary column.

## §2 What belongs where — the rule

| Class | What it is | Where it lives |
|---|---|---|
| **A — effects** | HTTP handlers, SQL and store I/O, process and sandbox spawning, filesystem, CDP/Chrome, crypto codecs (SSHSIG, CBOR/COSE, passkey), strict JSON/regex/UTF-8 decoding, CLI flags | Go. Never ported. |
| **B — laws** | A pure decision over already-decoded facts: refusal order and codes, state-machine transitions, admission and eligibility, validation rules, canonical key render/parse round trips, outcome classification | **`.ail` is the source of truth**, with `requires`/`ensures` (S1). Go executes a transcription under a drift test that parses the `.ail`. |
| **C — projections** | Rendering, layout, view models, sentences | An AILANG package where it is a reusable domain; Go otherwise. Lowest priority. |

How a law runs: **the transcription pattern**, as execargs, effectplan and decisionpacket already
do. AILANG holds the law and its proofs, and Go executes a copy that a drift test keeps
byte-for-byte in step. This doc does not propose running the interpreter on the host's hot path.
New *domains* (S3's "everything else") still land as packages that run in AILANG.

**The design-doc question.** S3 asks every addition to `world/` or `host/` "why is this not a
package?". This doc adds a second question for any new class-B function in Go: **"where is
its `.ail` law?"**. The answer is either a sketch path plus its drift test, or a reason it cannot
be written in the pinned verifier's fragment, with the upstream issue number.

## §3 Why it slipped

1. **Nothing measured it.** The ledger has one row. The watch-item in S3 (a kernel-surface
   manifest gate) was never built. The record step of each iteration doesn't measure the split.
2. **The pinned binary teaches an old fragment.** Agents brief themselves from the pinned
   binary's `ailang prompt`. The v0.41.0 prompt is headed *"AILANG v0.16.6"* and says, at line
   2189, *"What gets skipped: Recursive functions, higher-order functions, effectful functions,
   float parameters"*. The v0.54.15 prompt (tool pin) says the same at line 2243. The v0.64.1
   prompt (lines 2619–2627) verifies recursion and list HOFs when `requires` bounds the depth,
   along with float, `%`, nested record patterns and the `std/list`/`std/option` helpers.
3. **The gate makes a new law in the old fragment impossible to land.** `verify_ail.sh` asserts a
   hardcoded manifest of verified identities. A recursive law is SKIPPED on v0.41.0 (§5.2), so it
   cannot join the manifest. The honest move is then to write the law in Go.
4. **Adding one verified law costs six files.** `verify_ail.sh`'s "floor-raise coupling
   inventory" lists them: the module, the regenerated `world-core` copy, two constants, the ready-
   packet golden, `SELF_MOD_PUBLISH.md` and the manifest gate's control marker. Each is there for
   a reason, but together they make Go the cheaper path for a 30-line rule.
5. **Since September, the work has been mostly host surface.** Row 243 (the operator surface)
   is mostly class A by nature, which is fine. The laws that came with it, such as the
   operator-action lifecycle and the allowance rules, went into Go next to their I/O, because
   nothing asked "where is its `.ail` law?".

## §4 Audit: where Go has absorbed laws (at `ffd70358`)

Method: a Go AST pass classifying every non-test function by signature and body (A if it touches
ctx, http, sql, store, io, os, exec, net, time or IO-shaped methods; C if pure and render-named; B
otherwise), then the top candidates read by hand. Estimates are ±30%. The "decl" column (types,
consts, embedded assets) was not split.

| Package | Non-test lines | A | B | C | decl |
|---|---|---|---|---|---|
| `cmd/ailang-worldd` | 22,603 | ~15.5k | ~1.2k | ~0.6k | ~4.6k |
| `host/daemon` | 14,482 | ~8.9k | ~1.3k | ~0.8k | ~3.5k |
| `host/broker` | 13,238 | ~5.9k | ~3.0k (~0.6k already mirrored, ~0.5k profile parsers) | ~0.7k | ~3.6k |
| `host/store` | 9,516 | ~6.2k | ~0.7k, plus a state machine in SQL | ~0.3k | ~2.3k |
| `host/approval` | 3,561 | ~1.6k (of which ~1.3k crypto codecs: stay Go) | ~0.7k | ~0.3k | ~1.2k |
| `host/surfacepage` | 3,462 | <0.1k | ~0.8k (mostly layout, really C) | ~0.9k | ~1.7k |
| `host/coordinator` | 2,191 | ~0.9k | ~0.5k (~60% already mirrored) | ~0.1k | ~0.7k |
| `host/surfacefollow` | 2,136 | ~1.0k | ~0.5k | ~0.1k | ~0.5k |
| `cmd/world-publish` | 2,012 | ~1.0k | ~0.3k | <0.1k | ~0.6k |
| `host/surface` | 1,878 | <0.1k | ~1.05k (validators, git-output parsers) | ~0.2k | ~0.6k |

### §4.1 Laws that live only in Go (ranked)

1. **The operator-action lifecycle.** The states requested → confirmed → claimed → running or
   uncertain → succeeded, failed, expired or cancelled exist only as about 40 `state = '…'` and
   `SET state = '…'` literals across `host/store/operator_*.go`, with lazy expiry at
   `operator_actions.go:68`. No single artifact holds the transition table. This is the strongest
   candidate: a transition law with contracts, with Go keeping the SQL and a drift test checking
   that every SQL transition is one the law allows.
2. **Decision law D1–D10**: `host/broker/decision_law.go:63` `SubjectRefusal`, `:93`
   `DecisionRefusal`, `ReservedApprovalScope`, `DecisionWindowMax` (~90 lines). Step-coded refusal
   order. `decisionpacket.ail` covers the packet, not this decision.
3. **Allowance draw D1–D8**: `host/approval/allowance.go:369` `AdmitAllowanceDraw`, `:107`
   `Validate` (~130 lines). The D-WORLD-96 bounds: 30-day validity, 12 h TTL, 10 draws a day,
   mission-loop exclusion.
4. **Admission**: `host/approval/admit.go:44` `Admit` and `:92` `MintMatches` (~60 lines). The
   verdict order and the mint-row binding.
5. **Operator action validation O1–O13**: `host/approval/operator_action.go:118` (~68 lines).
6. **Request validation**: `host/approval/request.go:95` `MintRequest.Validate` and
   `host/approval/verb.go:69` `VerbRequest.Validate` (~117 lines).
7. **Approval scope grammar**: `host/broker/approve.go:468` `ParsePublishApprovalScope` with its
   formatter, and `:704` `ParseFinishApprovalScope`. The law is the round trip and the term order.
8. **Finish confirmation F1–F5**: `host/broker/finish_confirm.go:23` (~20 lines).
9. **Publish outcome**: `host/broker/registry_publish.go:659` `classifyPublisherResult` (~30 lines).
10. **Preset check policy**: `cmd/ailang-worldd/preset.go:204` `validateGraderChecks` and `:257`
    `pinPresetChecks` (~90 lines), and the lexical half of `episode_finish.go:583`.
11. **Launch and session policy**: `episode_launch.go:44` `launchMode`, `session_new.go:705`
    `sessionNewGrants`, `episode_finish.go:741` `finishOutcome` (~95 lines).
12. **Journal intent validation**: `host/store/journal.go:318`, `:349`, `:371` (~75 lines),
    partly covered by `storejournal.ail`.

### §4.2 Defects: Go that says it follows a law and doesn't, or isn't held to it

- **D1: a divergent copy of a proven law.** `design_docs/sketches/worlddapi.ail:23` proves
  `isLoopbackHost(h) == (h == "127.0.0.1" || h == "::1" || h == "localhost")`. The copy
  `host/broker/registry_publish.go:404` has the same name but also returns true for any host
  starting `127.`, so the loopback-only test constructor in `validatePublishOrigin` (`:387`)
  accepts plain `http` to `127.example.com`. The production constructor only over-refuses, so the
  exposure is in test-constructor paths. `host/daemon/daemon.go:211` matches the law. No test
  binds either copy to the sketch.
- **D2: drift tests that restate rows by hand.** `effectbroker.ail` ↔
  `host/broker/decide_test.go` `TestSketchRows`; `worlddapi` `isLoopbackHost`/`clampLimit` ↔
  `host/daemon` tests; `storejournal` `mayReportNotStarted`/`retryAllowed` ↔ `recover_test.go`.
  These test files copy the sketch's rows instead of parsing the sketch, so editing the sketch
  turns nothing red. The execargs, effectplan and decisionpacket drift tests parse the sketch
  and are the model.
- **D3: a law applied with no row test.** `storejournal.ail` (`receiptState`,
  `outcomeMatchesIntent`, `effectDispatchLawful`, `writableRefText`, …) is applied in
  `host/store/journal.go`, and `GetReceipt` (`:857`) says it "mirrors receiptState". The only test
  that names the sketch is the manifest gate, which checks that it compiles.
- **D4: a transcription with no drift test.** `host/coordinator/plan.go:99` says
  `planInvocation` "transcribes world/transitions.ail's laws"; no drift test binds it.
- **D5: one verdict rendered three ways.** `cmd/ailang-worldd/approve.go:122`
  `approveAdmission`, `host/surfacepage/approve_model.go:245` `AdmissionRefusal` and
  `host/daemon/surface_confirm.go:43` `confirmAdmission` each re-render `approval.Admit`'s
  verdicts, with slightly different bad-digest handling.
- **D6: overlapping kernels.** The sketches `transitions`, `worldkernel` and `logepoch` overlap
  `world/` (and its `world-core` copy); they read as predecessors and could go stale. Retire them
  or mark them as history.

## §5 The pin

### §5.1 State (as of 2026-11-28; S2 moved every role but tool to v0.64.1, see §11.5)

| Role (`pins/ailang-releases.json`) | Release |
|---|---|
| interpreter, proof, frozen-compiler, gate-primary | v0.41.0 |
| tool | v0.54.15 |
| observed | v0.60.4, v0.41.0, v0.33.0, v0.30.0 |
| retired | v0.52.1 |
| `go.mod` (`serveapi/protocol` and friends, `internal/apiserver`) | v0.47.2 |

- Upstream, `v1.0.0-rc.1` is tagged (`58f045ba6`, 2026-11-28) but has no GitHub release and no
  binaries. "Build and Release" runs on `dev` failed repeatedly on 2026-11-28.
- The newest published release is **v0.64.1** (2026-11-26, commit `f43d12e`). Its
  `darwin.arm64` tarball's digest matches the release's `.sha256` file.
- World pins only released binaries with recorded digests, so the rc cannot be the pin.
- `.mcp.json`'s `ailang-docs` server serves *current* docs, so an agent can read about a feature
  the gate binary does not have. A third skew.

### §5.2 Probe: recursive list laws, on the published binaries

All three binaries were downloaded from the GitHub releases. The v0.41.0 and v0.54.15 digests
match the pins; v0.64.1 matches its `.sha256`.

| Probe (`[]`/`x :: rest` recursion) | v0.41.0 | v0.54.15 | v0.64.1 |
|---|---|---|---|
| `allPositive: [int] -> bool`, trivial ensures | SKIPPED (list patterns outside the fragment) | SKIPPED | **VERIFIED (bounded, depth 2)** |
| count over `[int]`, `result >= 0`, no `requires` | SKIPPED | SKIPPED | INCONCLUSIVE (`bounded_unrolling_inconclusive`) |
| same, `requires { length(xs) <= 2 }`, default depth 2 | SKIPPED | SKIPPED | INCONCLUSIVE |
| same, `requires { length(xs) <= 2 }`, `--verify-recursive-depth 3` | — | — | **VERIFIED** |
| `countAllowed: [string] -> int` (`x == "ok"`), `result >= 0`, no `requires` | SKIPPED | SKIPPED | **ERROR (`solver_unknown`)** |
| `countAllowed`, `requires { length(xs) <= 2 }`, depth 3 | — | — | **VERIFIED** |

Reading:
- v0.64.1 makes recursive list laws writable, as its prompt says, *if the depth covers the
  `requires` bound*. A `requires { length(xs) <= N }` needs depth > N.
- The string-element case returns `solver_unknown`, an ERROR that fails the file, where the int
  analogue returns INCONCLUSIVE. That inconsistency goes upstream (§8).
- Every one of these is a bounded proof, not an induction. A law over lists of any length still
  needs either a bound World can justify, or an inductive proof upstream doesn't have yet.

### §5.3 What moving the pin gives and costs

- **Gives:** new laws can use recursion, list HOFs, floats and `std/list`/`std/option` with real
  proofs. The teaching prompt stops telling agents these are skipped.
- **Costs nothing in existing proofs:** all 156 verify identically on v0.41.0 and v0.64.1 (§1).
- **Costs re-verification for the other roles.** gate-primary carries the replay goldens
  (re-verified byte-exact when it moved to v0.41.0). frozen-compiler carries `world-core`'s
  `contentHash`/`interfaceHash`. Interpreter is what `serve` runs. The tool role already moved on
  its own (row 139 D7), so moving one role at a time is precedented.

## §6 Plan

Sprints, each ≤ 1,400 changed lines, in order.

- **S1: measure and bind what exists (no new law). BUILT attended 2026-11-28; see §11.**
  - `scripts/semantic_share.sh`: the ledger repro, emitting JSON (line split plus law coverage
    against a checked-in law inventory, `design_docs/semantic-laws.json`, seeded from §4.1). The
    iteration record cites it.
  - Fix D1: the broker's `isLoopbackHost` follows the proven law, with a drift test parsing
    `worlddapi.ail`. If accepting `127.0.0.0/8` is wanted, change the law and prove it first.
  - Convert D2's hand-copied tests to parse the sketch. Add drift tests for D3 and D4.
  - Mark or retire D6's predecessor sketches.
- **S1b: what S1 left (§11.3). BUILT attended 2026-11-29, except D4; see §11.4.** Collapse D5 to one renderer of `approval.Admit` verdicts; a named
  `conflictBody` renderer bound to `worlddapi.ail`; tests rows for `world/transitions.ail` (a
  kernel floor raise) so `plan.go` can be bound (D4).
  - The "where is its `.ail` law?" question is already in S3 (landed with this filing, D-WORLD-127).
- **S2: the pin (per D-WORLD-126, amended A → C on 2026-11-29). BUILT attended 2026-11-29; see
  §11.5.** Move gate-primary and the teaching prompt to the ruled release: re-verify the replay
  goldens, swap `AILANG_BIN` in CI and the verify scripts, add the release row with digests. As
  amended, interpreter, proof and frozen-compiler move with it; the tool role moves on its own
  branch (`feat/tool-pin-v0.64.1`). D4 rides on S2 as a separate commit (§11.5).
- **S3: the operator-action lifecycle law** (§4.1 #1). **BUILT attended 2026-11-29; see §11.6.**
  `design_docs/sketches/operatoraction.ail`
  with the states, the allowed transitions, expiry and the refusal per illegal transition, with
  contracts. A drift test extracts every `SET state` transition from `host/store/operator_*.go` and
  checks it against the law.
- **S4: the approval laws** (§4.1 #2–#8): one `approvallaw.ail` (or a few) for the decision law,
  allowance draw, admission, operator-action validation, request validation, scope grammar and
  finish confirmation. Drift tests parse it.
  - **S4a BUILT attended 2026-11-30 (§11.7):** the decision law, finish confirmation, the publish
    outcome, admission and the mint-row binding, and the allowance draw.
  - **S4b BUILT attended 2026-11-30 (§11.8):** operator-action validation (O1–O13), mint and verb
    request validation (V1–V10), and the publish scope grammar.
- **S5: preset, launch and journal policy** (§4.1 #9–#12). Decide per item whether it is a sketch
  law or belongs in a package (presets are package-shaped). **BUILT attended 2026-11-30; see
  §11.9.** All six groups became sketch laws in `policylaw.ail`; none needed an exemption.
- **After S1–S5, the ratchet (per D-WORLD-127). BUILT attended 2026-11-30; see §11.10.** A CI check that fails when a function in the law
  inventory loses its source or drift test, or when a new exported pure function appears in the
  policy packages (`host/approval`, `host/broker` decision files, `host/coordinator`) without an
  inventory entry or a written exemption.

S1 needs nothing. S2 needs D-WORLD-126. S3–S5 are easier after S2, but can proceed on v0.41.0
where a law fits its fragment (no list-pattern recursion).

## §7 Rulings (all RESOLVED attended 2026-11-28; ledger rows in the charter)

- **D-WORLD-126: which release does World pin next?**
  - **A:** move gate-primary and the teaching prompt to v0.64.1 now; the other roles move at
    v1.0.0.
  - **B:** wait for v1.0.0 and move every role together.
  - **C:** move every role to v0.64.1 now.
  - **Recommendation:** A. v1.0.0's date is unknown and its release build is failing.
  - **RESOLVED A** (Mark, attended 2026-11-28).
  - **AMENDED A → C** (Mark, attended 2026-11-29): *"we are moving to 0.64.1 as that is right
    before the 1.0.0 release candidate"*; asked whether every role moves now, he chose "All
    roles → 0.64.1". S2 moved interpreter, proof, frozen-compiler and gate-primary; tool moves
    on a parallel branch.
- **D-WORLD-127: how is S3 enforced?**
  - **A:** the measurement script plus the inventory, cited in every iteration record, and the
    "where is its `.ail` law?" question scored by the evaluator; the CI ratchet after S5.
  - **B:** the CI ratchet from S1.
  - **C:** measurement only.
  - **Recommendation:** A. A ratchet over an unseeded inventory would mostly produce exemptions.
  - **RESOLVED A** (Mark, attended 2026-11-28).
- **D-WORLD-128: where does row 275 sit?**
  - **A:** S1 next, ahead of row 243 V4 S9c (it is small and fixes a live divergence); S2 onward
    after row 243 V4.
  - **B:** the whole row after row 243 V4.
  - **C:** after rows 272–274.
  - **Recommendation:** A.
  - **RESOLVED A** (Mark, attended 2026-11-28). S2–S5's order against rows 272–274 is the next
    attended groom's call.

## §8 Upstream

Filed as **sunholo-data/ailang#2494**, with a mission-control note, per the frozen-core rule (no local workaround): the
`solver_unknown` ERROR for a string-element recursive count, where the int analogue is
INCONCLUSIVE (§5.2), with the reproducer, and a feature ask for inductive proofs of structural
list recursion (the bounded proofs cover only lists up to the depth). The `v1.0.0` release-build
failure is upstream's own and is not re-filed here.

## §9 Not in scope

- Rewriting effects, I/O, crypto codecs or decoders in AILANG.
- Running the interpreter on the host's hot path.
- A line-share target.
- Any change to `tools/launchd/*`, the shared skills, or a vendored AILANG.

## §10 Verification log (2026-11-28, at `ffd70358`)

| # | Claim | How measured |
|---|---|---|
| V1 | Line split (§1) | `git ls-files` + `wc -l` per path set; packages excluding `packages/world-core/world/*` |
| V2 | Commit activity since 2026-09-01 | `git log --since=2026-09-01 --format=%h -- <paths> \| wc -l` |
| V3 | 156 contracts identical across pins | `ailang verify --json` per module (`world/`, `design_docs/sketches/`, `packages/se-tools/se_tools/`) and `--package packages/world-core`, on each binary, isolated `AILANG_STATE_DIR` |
| V4 | Prompt text per pin | `ailang prompt` on each binary; line numbers as quoted |
| V5 | Probe (§5.2) | `ailang verify --json [--verify-recursive-depth N]` on scratch modules, published binaries |
| V6 | Binary digests | `shasum -a 256` of the release tarballs vs `pins/ailang-releases.json` and v0.64.1's `.sha256` |
| V7 | rc.1 has no release | `gh release view v1.0.0-rc.1` → not found; `git log -1 v1.0.0-rc.1` in the AILANG checkout |
| V8 | Audit (§4) | Go AST classifier plus hand reading; ±30% |
| V9 | D1 divergence | `git grep -n -A8 'func isLoopbackHost'` |
| V10 | Operator state literals | `git grep -oE "SET state *= *'[a-z_]+'" -- 'host/store/operator_*.go'` |

## §11 S1 result (attended 2026-11-28, D-WORLD-128 as amended)

Iteration 451 took row 243 V4 S9d on a base from before PR #719, and the daily-OS regroom
(D-WORLD-130 = A) then set the loop track without row 275. Mark: *"yes please look after this"*,
so S1 ran on the attended track. S1b and S2–S5 follow the D-WORLD-130 loop track.

### §11.1 What landed

- **The inventory and its check.** `design_docs/semantic-laws.json` lists every binding (an
  `.ail` source, the laws a Go drift test replays from it, and that test), the laws Go applies that
  no test reads (`unbound`), the law-shaped Go with no source yet (`go_only`, with its sprint),
  and the role of every sketch and kernel file. `scripts/semantic_share.sh --check` fails when the
  inventory and the tree disagree, including a mirrored sketch growing a law the inventory does not
  name. Without `--check` it prints the line split and the counts. Both run in CI, with
  `scripts/test_semantic_share.sh` (a pristine control plus eight single-edit arms). This is the
  measurement D-WORLD-127 asked for, not yet the ratchet.
- **One parser for sketch rows.** `host/sketchtest` (from row 274 M1) now reads records and
  constructor literals as arguments, and `Pick` lets each package replay only the laws it applies.
- **D1 fixed.** The broker's `isLoopbackHost` is now exactly the `worlddapi.ail` law, which the
  loopback-only test constructor uses. Production's refusal is a separate, deliberately wider
  `refusedAsLoopback`: localhost and every loopback IP literal by `net.ParseIP` (all of
  127.0.0.0/8, `::1` in any spelling, IPv4-mapped forms). Before, one prefix check served both:
  the test constructor accepted `http://127.example.com`, and production refused DNS names that
  merely start `127.`. `worlddapi.ail` gained the rows `localhost`, `127.0.0.2` and
  `127.example.com`, because its rows could not tell the two rules apart (a prefix-rule mutant
  passed them). `TestPublishOriginLoopbackSplit` pins both rules.
- **D2 fixed.** `effectbroker`'s `TestSketchRows` (31 rows, 8 laws), the daemon's `worlddapi`
  tables (now also `withinCommitBytes` through `maxCommitBytes`, 13 rows) and the broker's
  `storejournal` checks now read their sketches. A one-row sketch edit turns each red with the
  sketch line (measured on `effectbroker`).
- **D3 fixed.** All nine `storejournal` laws are bound. The broker replays
  `mayReportNotStarted`, `retryAllowed` and the new `effectDispatchLawful`, which now guards
  `handler.Execute`. The store names the other six where it already enforced them:
  `writableRefText` in `validateRefText` (same error as before), `receiptState`/`isIndeterminate`
  in both receipt readers, `journalSeqNext` in `nextJournalSeqTx` (it now also refuses a wrapped
  sequence), `outcomeMatchesIntent` in both outcome appends, and `unboundCommitField` (the
  eight-field `intentBindsCommit`) in `bindCommitIntentTx` with the same field names in its
  errors. Behaviour is otherwise unchanged.
- **D6 recorded.** The four predecessor sketches carry `role: history` in the inventory; the files
  are untouched.

### §11.2 Numbers after S1 (`scripts/semantic_share.sh`)

96 bound laws, 2 unbound, 16 Go-only groups (S3: 1, S4: 9, S5: 6). The line split moved only by
this sprint's own tests: like-for-like share 3.0%, all unique `.ail` 6.9%. No coverage percentage
is printed: a bound law is one predicate and a Go-only group is several rules, so a ratio would
overstate coverage. The direction that matters is the two non-bound counts falling to zero.

### §11.3 Left for S1b

- D5 (three renderings of `approval.Admit`'s verdicts) changes text on three operator surfaces
  and gets its own review.
- `conflictBody` is rendered inline in the conflict handler.
- `world/transitions.ail` has no tests rows, so `plan.go` (D4) has nothing to replay; adding rows
  is a kernel floor raise (six files, per `scripts/verify_ail.sh`).

## §11.4 S1b result (attended 2026-11-29)

Mark (2026-11-29): *"lets go"*, so S1b ran attended, ahead of its D-WORLD-130 position.

- **D5 fixed: one renderer.** `host/approval/admit_words.go` holds the only rendering of
  `approval.Admit`'s verdicts: `AdmissionRefusal(in, words)`, with `DigestColumn` (a digest column
  that is not 64 hex reads as the zero array, which no bytes hash to) and the request kind's words
  (`MintFix`/`MintUsed`, `VerbFix`). The approve CLI (`approveAdmission`, `expiredRefusal`), the
  surface's approve model (`AdmissionRefusal`) and the daemon's key confirmation
  (`confirmAdmission`, C8) call it. `TestAdmissionRefusalWords` pins every verdict in both
  vocabularies byte for byte. What changed for an operator:
  - Mint requests (CLI and surface): the text is unchanged, except that a malformed digest
    column is now refused in `Admit`'s order. Before, the CLI refused it as a digest mismatch
    before the consumed, clock and expiry checks, while the surface used `Admit`'s order. A
    verdict outside `Admit`'s range now reads "unexpected admission verdict" on the surface too,
    where it was passed off as a digest mismatch.
  - Verb requests (key confirmation, 409/422 reasons): they now use the mint wording's time and
    fix. Clock behind: "…'s creation time; refusing" → "…'s creation time (<t>); refusing".
    Expired: "request <id> expired; run episode finish again for a new one" → "request <id>
    expired at <t>; fix: run episode finish again for a new request". Digest: "…; refusing" →
    "…; refusing; fix: run episode finish again for a new request". The consumed and superseded
    texts are unchanged.
- **`conflictBody` bound.** `host/daemon/handlers.go` has a named `conflictBody(observed,
  selected)`, and the daemon's `TestWorlddAPISketchLaws` replays the sketch's rows through it
  (15 rows). The sketch's one row used the digests `aa`/`bb`, which no `hashref.HashRef` can hold,
  so it now has two rows with full-width digests (two distinct expected values, as `Replay`
  requires).
- **D4 not bound, and why.** Rows for the law `plan.go` transcribes cannot land in the kernel
  today, for two reasons that the measurement found:
  1. `world/transitions.ail` and `world/contracts.ail` are projected byte for byte into
     `world/core`, and **0.1.2 is published** (D-WORLD-117, attended 2026-11-16). Any rows change
     `contentHash` and `tarballSHA256`, so they need a `world/core` 0.1.3 candidate (version,
     CHANGELOG section, publisher fence and phrase, golden, `docs/SELF_MOD_PUBLISH.md`), not a
     six-file floor raise. Re-pinning 0.1.2's golden to new bytes would make the repository
     contradict the registry.
  2. The pinned v0.41.0 cannot evaluate a record as a test's expected value: rows on
     `applyRevision` fail with `failed to evaluate expected: expected literal expression, got
     *ast.Record`, and pass on v0.64.1. Measured as a probe that was then reverted.
     `isValidNextWorld` (`world/contracts.ail`, Contract 4, a `bool`) could carry four rows on
     v0.41.0 (they passed), which would make the drift test check that `planCommit`'s next world
     satisfies Contract 4, but (1) still applies.
  So D4 moves to S2. With the pin at v0.64.1, the rows can sit on `applyRevision` itself, and
  the 0.1.3 candidate can carry them together with whatever S2 changes in the kernel. The
  inventory entry stays in `unbound`, with its sprint now S2.
- **Numbers.** `scripts/semantic_share.sh`: 97 bound laws (was 96), 1 unbound (was 2), 16 Go-only
  groups. Mutation checks: a changed sketch row, swapped heads in Go, a changed sketch body
  (`ailang test`: 2 failed) and an expiry refusal without its fix each turn their check red.

## §11.5 S2 result (attended 2026-11-29; D-WORLD-126 amended A → C)

Mark (2026-11-29): *"keep going with the ailang code"*, so S2 ran attended, ahead of its
D-WORLD-130 position. Midway he widened the ruling: *"we are moving to 0.64.1 as that is right
before the 1.0.0 release candidate"*, then "All roles → 0.64.1" (D-WORLD-126 = C). Upstream at
the time: v1.0.0 unreleased, v0.64.1 (`f43d12e`) the latest release, ailang#2494 open. The tool
role moves on a parallel branch (`feat/tool-pin-v0.64.1`), so this sprint leaves it, its CI step
and the floor grader alone.

- **The pins.** `pins/ailang-releases.json` (and its embedded copy) gains v0.64.1 holding
  interpreter, proof, frozen-compiler, gate-primary and observed. v0.41.0 becomes retired (and
  stays observed, since older checkouts resolve it). Digests, measured from the published release
  and checked against its `.sha256` files:

  | Platform | Tarball sha256 | Binary sha256 |
  |---|---|---|
  | darwin/arm64 | `18ab6a938582689d8cd432793e12188c201d61c3b08c3969f1728aefcfd95f53` | `67c2d9b602f8bc73358a69b1d02b56c32800fd4bf7610d2a960f59001949488b` |
  | linux/amd64 | `f6fc21b471238bc2e7ea62535830e006d3455156485512d3dc6bea96c716cbca` | `d3fc8b1f8c14ca5c5724eca8241854b5b0a36be157b25a7bbfbffa735126b07d` |

  Every pinned literal moved with it: CI's world-package and `AILANG_BIN` installs,
  `verify_go.sh`, `verify_world_package.sh` (version and per-platform binary digests), the
  ready-packet golden's `compilerVersion`, `test_kernel_contracts.py`, `tools/attended/se_smoke.sh`'s
  `PIN`, QUICKSTART's interpreter lines, and the fixture generator `regen.sh`. On the rig the
  binary is at `~/.pinned-ailang/v0.64.1/ailang`.
- **The frozen compiler reproduces `world/core@0.1.2`.** Re-projected on v0.64.1, the package
  gives the published values byte for byte: `contentHash` `sha256:359a82fd…4a72c`, `interfaceHash`
  `sha256:d16cc882…b4083`, `interfaceHashV2` `sha256:ifacev2:b25fe031…8d8`, `tarballSHA256`
  `sha256:be02038e…5004`, `tarballBytes` 11030. Only the golden's `compilerVersion` moved.
- **The interpreter passes the Go suites.** Swapping `AILANG_BIN` alone first reddened 79 tests
  in 9 packages. Most were pin asserts that now read v0.64.1. Five real language changes showed
  up, each fixed in the tests that measure them, never by weakening a check:
  1. **MOD010 now prints on every run**, cached or not, so it no longer witnesses a compile. The
     capsule warmth tests (`host/capsule`, `host/coordinator`) now poison the template's
     entry-module core: a run that reads the template says `CACHE_INVALID`, recompiles and still
     succeeds, on both releases. A missing core fails the witness, so a hollow template is still
     caught, and the cross-source arm poisons the *other* tool's template.
  2. **Contracts that call a sibling user function now verify.** The `skippedshape` ai-check
     fixture used that shape; it now uses bitwise XOR, which v0.64.1 still skips.
  3. **String interpolation in `ensures` is now SKIPPED, not an encoding ERROR.** The `encerror`
     and `mixed` fixtures now use the one measured v0.64.1 error: an unbounded recursive count
     over `[string]` (`solver_unknown`, ailang#2494). All seven fixtures were regenerated with
     `regen.sh` on v0.64.1.
  4. **A non-exhaustive match is a compile error** (`TC_MATCH_002`). `pkgproj`'s interface-v2
     test adds a constructor, so it now adds the matching arms in `gradeOf` too.
  5. **`pure` on a function with an effect row is refused** (found by the tool branch). No
     tracked `.ail` declares `pure`, and every tracked `.ail` gives the same `ailang check`
     result on both releases.
- **Not moved, and why.**
  - `go.mod`'s `github.com/sunholo-data/ailang v0.47.2` (`serveapi/protocol`). Measured:
    `go get …@v0.64.1` builds clean, but raises the module's `go` directive from 1.26.6 to
    1.26.11 and bumps `x/sys` and `x/text`, which moves the toolchain pin gates. That is its own
    step.
  - The tool role, its CI step, the floor grader and the tool text in the docs: the parallel
    branch's.
  - Historical comments and the pkgproj dry-run parser fixtures (`dryrun_v0.41.0.txt`), which
    describe old shapes on purpose.
- **The live service is unchanged.** It still runs `--ailang-bin ~/.pinned-ailang/ailang`
  (v0.41.0). The cutover, one for both branches, needs `--ailang-bin
  ~/.pinned-ailang/v0.64.1/ailang`. `serve` replays existing log entries by each entry's recorded
  interpreter digest, and v0.41.0 stays in the manifest as retired, so history still resolves.

Verification log (2026-11-29, isolated `AILANG_STATE_DIR`):

| # | Claim | How measured | Result |
|---|---|---|---|
| S2-V1 | Digests | `shasum -a 256` of both tarballs and extracted binaries vs the release's `.sha256` | match |
| S2-V2 | Contracts identical | §10 V3 rerun: `ailang verify --json` per module (`world/` 4, `design_docs/sketches/` 12, `packages/se-tools/se_tools/` 12) and `--package packages/world-core`, on each binary | 190 verified, 0 inconclusive/skipped/errors/counterexamples on both; identical per file (29 reports) |
| S2-V3 | `verify_ail.sh` | `AILANG_BIN` = `WORLD_PKG_AILANG_BIN` = v0.64.1 | PASS: 16 required identities, 40 named tests, 594 se-tools named tests, package gate 9/9 |
| S2-V4 | Frozen compiler | `verify_world_package.sh`'s step-7 helper (`pkgproj.CrossCheck`, `CreateTarball`, `QueryInterface`) on each binary | identical contentHash, interfaceHash, interfaceHashV2, tarballSHA256, tarballBytes |
| S2-V5 | Replay goldens | `go test -count=1 -v ./host/replay/` on v0.64.1; control with `AILANG_BIN` unset | 15/15 PASS; control 13 SKIP, as on 2026-09-22 |
| S2-V6 | Go suites | `go test ./...` with `AILANG_BIN` = `WORLD_PKG_AILANG_BIN` = v0.64.1, tool v0.54.15 | only reds that fail identically on pristine `origin/dev` with v0.41.0 (see the PR) |
| S2-V7 | Prompt per pin | `ailang prompt` | v0.41.0: 2,580 lines, "AILANG v0.16.6", line 2189 skips recursion and HOFs; v0.64.1: 3,052 lines, "AILANG v0.16.20", line 2625 unrolls a self-recursive helper to depth 3 |
| S2-V8 | `go.mod` | `go get github.com/sunholo-data/ailang@v0.64.1 && go build ./...`, reverted | builds; `go` 1.26.6 → 1.26.11 |


### §11.5.1 D4 bound (separate commit; a local world/core 0.1.3 candidate)

- `world/transitions.ail` `applyRevision` gains two record-valued `tests` rows (revision 0 and
  41); `packages/world-core` is re-projected with `scripts/build_world_package.sh`. They need
  v0.64.1: v0.41.0 parses and type-checks them, but `ailang test` refuses a record expectation.
- `host/sketchtest.Replay` now accepts a record as a law's expected value (compared structurally,
  distinct records counted by canonical text; lists are still refused).
- `host/coordinator/plan_law_drift_test.go` replays both rows through `planCommit`. The mirror
  requires the next world's log head to be the entry `planCommit` appends (the law takes it as an
  argument). Mutation checks, each red, then restored: state root from the old world, log head
  from the old world, a changed kernel row.
- The inventory moves `applyRevision` from `unbound` to `bindings`: **98 bound laws, 0 unbound,
  16 Go-only groups.** `verify_ail.sh`'s named-test floor is 42 (was 40), with both rows required.
- **world/core 0.1.3, local only.** The rows change `contentHash` (`sha256:47164148…a38d8`) and
  the tarball (`sha256:2fa07084…b11d`, 11,401 bytes); both interface hashes are unchanged. The
  version moved together in `ailang.toml` (release kind `fix`: the registry accepts
  `security|fix|feature|breaking`, and nothing exported changed), the `## 0.1.3` CHANGELOG
  section, `verify_world_package.sh` steps 4/7/9, the ready-packet golden, `cmd/world-publish`'s
  version fence and confirmation phrase, `docs/SELF_MOD_PUBLISH.md` (digests, store name,
  phrase, `WORLD_COMPILER`), and the two `host/pkgproj` dry-run fixtures, re-captured with their
  own released binaries (v0.41.0, and v0.54.11 checked against its `.sha256`). **Nothing was
  published. Publishing 0.1.3 needs Mark**; until then the registry serves 0.1.2, whose bytes
  the repository no longer reproduces by design (it reproduces them exactly from 0.1.2's tree,
  §11.5).

## §11.6 S3 result (attended 2026-11-29; Mark: "continue")

### §11.6.1 The law

`design_docs/sketches/operatoraction.ail` (`module sketches/operatoraction`) states the
operator-action lifecycle in the store's own vocabulary: the `operator_actions.state` TEXT values.
On v0.64.1 all ten contracted laws are VERIFIED (`isKind`, `isState`, `isInitial`, `isTerminal`,
`isOwned`, `isApproved`, `isExpirable`, `expiresLazily`, `allowed`, `refusal`), and its 109 named
`tests` rows pass.

- **States:** requested, confirmed, claimed, running, awaiting-pr-confirmation, succeeded, failed,
  uncertain, expired, cancelled. Initial: requested. Terminal: succeeded, failed, expired,
  cancelled. Owned: claimed, running, awaiting-pr-confirmation, uncertain. Approved: confirmed
  plus the owned states.
- **Transitions (`allowed`, 13 for a start, 9 for a finish):**
  - either kind: requested → confirmed | expired | cancelled; confirmed → claimed | expired |
    cancelled;
  - start: claimed → running | confirmed (a fresh release of an untouched claim) | failed;
    running → succeeded | failed | uncertain; uncertain → failed;
  - finish: claimed | running → awaiting-pr-confirmation; awaiting-pr-confirmation → expired.
- **Expiry:** only requested and confirmed expire by the clock (`isExpirable`), once
  `expires_at <= now` (`expiresLazily`); owned work ends only by an explicit transition.
- **Contracts on `allowed`:** never from a terminal state, never into the initial state, never a
  self-transition, awaiting-pr-confirmation only for a finish, a requested action moves only to
  confirmed or a terminal state (approval is never skipped), and owned work leaves ownership only
  to a terminal state or back to confirmed.
- **`refusal`** names the first reason an illegal transition fails (unknown-kind, unknown-state,
  no-change, terminal, requested-is-initial, finish-only, approval-required, illegal); its
  `ensures` ties `""` to `allowed` exactly.
- **`countAllowed`** counts the allowed pairs per kind by evaluating the law over every state, so
  the TRUE rows of `allowed` must enumerate the whole law (13 and 9).

### §11.6.2 The binding

`host/store/operatoraction_drift_test.go` `TestOperatorActionLifecycleLaw`:

- parses every non-test Go file in `host/store` (`go/parser`) and extracts each
  `UPDATE operator_actions` that sets `state`: the target (a literal, the values of a `CASE`, or a
  bound parameter), the top-level `state` guard (`=`/`IN`, with `EXISTS` subqueries stripped) and
  the top-level `kind` guard. 13 sites. Six sites keep part of their meaning in Go (a parameter's
  values, a guard in a helper such as `readOperatorStartRecovery`, or a `SELECT` in the same
  transaction); `operatorSiteNotes` states it, and each note's claim is checked against the named
  functions' source text, so a note cannot outlive its code;
- requires every (kind, from, to) a site can perform to be a TRUE row of `allowed`, every TRUE
  row to have a site, the TRUE rows per kind to equal `countAllowed`, and every non-empty
  `refusal` row to be a transition no site performs;
- requires the law's state, kind, owner, approval and terminal sets to equal the CHECKs in
  `operator_schema.sql`, the INSERT to start in `isInitial`'s state, and the expiry sweep to guard
  on `isExpirable` with `expires_at <= ?`;
- replays `expiresLazily` through `operatorExpiresLazily`, the named function `OperatorAction` now
  projects lazy expiry with (it was an inline condition).

`scripts/verify_ail.sh` gates the sketch by name: Leg 1 (its ten VERIFIED identities) and a new
Leg 2f (its 109 named tests, exact). `host/verifygate` gains the two load-bearing arms (a dropped
`isKind` contract; a flipped `allowed` row).

**Mutation checks**, each red, then restored:
1. `ConfirmOperatorAction` also confirming from claimed (a finish claimed → confirmed the law
   forbids);
2. an `allowed` row flipped to false (`countAllowed` mismatch, and three sites perform a
   transition the law no longer allows);
3. `DisposeOperatorWorktree`'s `CASE` ending in succeeded instead of failed;
4. `RecordOperatorLaunch` no longer assigning `"failed"` (its note's evidence);
5. `operatorExpiresLazily` using `<` instead of `<=`.

### §11.6.3 What the extraction found

No code site performs a transition the law forbids: the law was written from the code and the
schema, and both agree with it. Three observations, none a defect today:

- A finish has no path to succeeded or failed yet: it ends only by its card expiring. Row 243 V4
  is building the rest of finish; when it lands a new transition, this test reds until the law
  allows it, which is the point.
- `LinkOperatorFinishCard` admits a finish from claimed or running, but no site moves a finish to
  running (`ReserveOperatorWorktree` is start-only). The law allows finish running →
  awaiting-pr-confirmation to match the guard; the branch is unreachable.
- `DisposeOperatorStartGap` and `LinkOperatorFinishCard` update by id (and CAS) without a `state`
  guard in the `UPDATE` itself; the guard is the read in the same transaction.

### §11.6.4 Numbers after S3

`scripts/semantic_share.sh`: **109 bound laws (was 98), 0 unbound, 15 Go-only groups (was 16;
the operator-action lifecycle is bound).** S4 has nine groups, S5 six.

## §11.7 S4a result (attended 2026-11-30; Mark: "merge", continuing the row)

S4 is split in two PRs by the ~1,400-line rule: S4a binds the five decision-order groups, S4b the
four validation and grammar groups.

### §11.7.1 The laws

`design_docs/sketches/approvallaw.ail` (`module sketches/approvallaw`). Each law is the
first-failing-fact order of a Go decision over abstract facts that Go reduces its I/O to. On
v0.64.1 all eight contracted laws are VERIFIED and their 79 named `tests` rows pass.

| Law | Go | What it pins |
|---|---|---|
| `decisionWindowMax` | `DecisionWindowMax` | D10's window, min(now + 600, deadline) |
| `subjectStep` | `SubjectRefusal` | D1–D7 order and HTTP status (`"D5:403"`) |
| `decisionStep` | `DecisionRefusal` | D1–D10 order and status |
| `finishConfirmRefusal` | `FinishConfirmRefusal` | F1–F5 |
| `publishOutcome` | `classifyPublisherResult` | indeterminate / failed-before-dispatch / failed / succeeded |
| `admitVerdict` | `approval.Admit` | consumed, clock-behind, expired, digest-mismatch, admit |
| `mintMismatch` | `approval.MintMatches` | the first differing column of the minted row |
| `allowanceDrawRefusal` | `approval.AdmitAllowanceDraw` | D-WORLD-96 D1–D8, codes per refusal |

Each `ensures` states when the law accepts (exactly the conjunction of its facts) and pins the
first step (`!refOk` ⇒ `"D1:400"`, `consumed` ⇒ `"consumed"`, a mission-loop caller is never
admitted, a timeout or `upload failed:` is always indeterminate). The int-overflow caveats
ai-check reports are the solver's int64 note, not a counterexample.

### §11.7.2 The binding

- `host/broker/approvallaw_drift_test.go` `TestApprovalLawBrokerSketchRows` replays the five
  broker laws: each row becomes a real `DecisionFacts` (a reserved row carries a publish-shaped
  scope), a real finish scope and prompt (`FormatFinishApprovalScope`, `FinishPromptText`), or a
  real publisher output and error (`HandlerTimeoutError`). Two companion tests pin what the
  abstract facts stand for: every one of the five pre-dispatch markers alone is
  failed-before-dispatch, and `ReservedApprovalScope` reserves both owners' canonical and
  near-miss shapes.
- `host/approval/approvallaw_drift_test.go` `TestApprovalLawSketchRows` replays admission, the
  mint binding (a real `MintRequest` and `MintFacts` with JSON grants) and the draw (a real
  allowance encoded exactly as `CanonicalAllowance` does, without validating first, so an
  allowance that fails its own bounds still has bytes to decode).
- `scripts/verify_ail.sh` gates the sketch by name: Leg 1 (its eight VERIFIED identities) and a new
  Leg 2g (its 79 named tests, exact). `host/verifygate` gains the two load-bearing arms (a dropped
  `decisionWindowMax` contract; an `admitVerdict` row flipped to admit) and counts 32 files / 30
  modules.

**Mutation checks**, each red, then restored: a `subjectStep` row (D6 → D7); Go D6 deferred past
D7; F2's `<=` as `<`; the `upload failed:` arm dropped; D10's `<=` as `<`; an allowance row
(revoked → approver-revoked); the daily cap's `>=` as `>`; admission's expiry `>=` as `>`; the
mint's created-at upper bound dropped. A law *body* changed with its rows unchanged passes the Go
tests and is caught by Leg 2g, which runs the bodies.

### §11.7.3 What the binding found

No Go disagrees with its law. Two things worth knowing:

- `AdmitAllowanceDraw`'s D2 arm `!a.ExcludeMissionLoop` is unreachable: `DecodeAllowance` runs
  `Validate`, which already refuses that allowance with the same error, before the digest is
  compared. The law states the real order (an allowance that does not exclude the mission loop
  is refused first, then the digest, then a mission-loop caller). The arm is harmless defence in
  depth.
- `StandingAllowance.Validate`'s structural bounds (preset name grammar, paths, ttl 1..43200,
  max_per_day 1..10, valid_days 1..30) are decode-time facts here, not separate rows; they join
  the request-validation laws in S4b.

### §11.7.4 Numbers after S4a

`scripts/semantic_share.sh`: **117 bound laws (was 109), 0 unbound, 10 Go-only groups (was 15).**
S4b has four groups, S5 six.

## §11.8 S4b result (attended 2026-11-30, stacked on S4a)

### §11.8.1 The laws

Four more laws in `design_docs/sketches/approvallaw.ail`, each the first refusal of a Go
validator over facts set one at a time on an otherwise valid value. All twelve contracted laws of
the sketch VERIFY on v0.64.1 and its 142 named rows pass.

| Law | Go | Codes |
|---|---|---|
| `operatorActionRefusal` | `OperatorAction.Validate` | O1–O13 |
| `mintRequestRefusal` | `MintRequest.Validate` | schema, string, episode, path, git-reuse, no-grants, grant-empty, negative, half-profile, agent, mcp-config |
| `verbRequestRefusal` | `VerbRequest.Validate` | V1–V10 |
| `publishScopeRefusal` | `ParsePublishApprovalScope` | no-mark, two-marks, term-count, assignment, term-order, empty-value, expiry, empty-head |

### §11.8.2 The binding

- `host/approval/approvallaw_drift_test.go` `TestApprovalValidationSketchRows` builds a valid
  `OperatorAction`, `MintRequest` or `VerbRequest`, breaks exactly the facts a row clears, and reads
  the validator's refusal back by its sentinel error (or, where one sentinel covers several steps,
  the step's own sentence prefix).
- `host/broker/approvallaw_drift_test.go` `TestPublishScopeSketchRows` builds the raw scope a row
  describes from a canonical one. Term-level defects go into one term, because the parser stops at
  the first defective term and checks a term's assignment, then its key, then its value; an
  accepted scope must also round-trip through `FormatPublishApprovalScope`.
- `scripts/verify_ail.sh` Leg 1 now requires the twelve identities and Leg 2g the 142 rows.

**Mutation checks**, each red, then restored: O12 dropped; O10's task cap `>` as `>=`; the mint's
ttl bound loosened; `agy` dropped from the mint's agents; V9's body cap `>` as `>=`; the scope's
empty-head check dropped; a scope row (empty-value → expiry); a mint row (no-grants →
grant-empty).

### §11.8.3 What the binding found

No validator disagrees with its law. Three things worth knowing:

- `VerbRequest.Validate`'s V2 refuses invalid UTF-8 only; a NUL byte passes it. The mint request,
  the operator action and the standing allowance all refuse NUL. The law states V2 as it is.
  Whether a verb request should refuse NUL too is a question for its owner (row 243), not
  something this binding changes.
- `ErrAgent`'s text says "agent is not claude or codex", but `agy` is accepted too; the sentence is
  stale, and the law follows the code.
- `ParseFinishApprovalScope` is not a separate law here: it is one regular expression plus a
  canonical re-format, and `finishConfirmRefusal`'s F1 and the reserved-scope test already pin
  what it accepts.

### §11.8.4 Numbers after S4

`scripts/semantic_share.sh`: **121 bound laws (was 117 after S4a, 109 after S3), 0 unbound, 6
Go-only groups, all S5.**

## §11.9 S5 result (attended 2026-11-30; Mark: "merge", continuing the row)

### §11.9.1 The decision per group

All six Go-only groups became laws in one new sketch, `design_docs/sketches/policylaw.ail`.
None is recorded as an exemption.

| Group (inventory id) | Go | Decision and why |
|---|---|---|
| `preset-checks` | `preset.go` `validateGraderChecks`, `pinPresetChecks` | **Law.** The grader refusal order and the four defaults (name, cwd, timeout, sandbox class) are decisions over decoded facts; pinning is a predicate over the prefix, grammar, root and timeout facts. Presets are package-shaped as *data*; their validation is not. Moving preset data into a package is later work and needs no change to this law. |
| `finish-checks` | `episode_finish.go` `validateFinishChecks` | **Law, the lexical half.** The order name → argv → field bytes → cwd/timeout → pinned exec. `EvalSymlinks` stays Go, as the inventory said. |
| `launch-mode` | `episode_launch.go` `launchMode` | **Law.** Flag precedence, the 3600 s default and the overflow bound (a deadline above 9,223,371,976 s refuses). The guard for a positive float deadline below timer resolution has no integer case and stays Go. |
| `session-grants` | `session_new.go` `sessionNewGrants` | **Law, with the se-tools preset's grant set.** The merge (an explicit grant replaces every grant with its effect and scope, else it is appended) and both refusals. The sketch now holds the ten-grant se-tools set, and the drift test holds Go to it. `parseGrant`'s spec grammar stays Go. |
| `finish-outcome` | `episode_finish.go` `finishOutcome` | **Law.** PASS/FAIL and the error category, the entry range `from = max(1, first)`, `to = max(from − 1, last)`, and the grading rule's sentence. Shell quoting and the 1024-byte truncation stay Go. |
| `journal-intent-validation` | `journal.go` `validateIntent`, `validateEffectIntent`, `effectInvocationShape` | **Law.** Both intents' refusal order, and the effect-id shape (a non-empty episode, which may hold colons, and a canonical non-negative ordinal), written with `std/string`. |

### §11.9.2 The laws and the binding

- 18 laws, 103 named rows. 14 carry contracts and all 14 **VERIFY** on v0.64.1. `graderName`,
  `sessionGrantsText`, `outcomeRule` and `effectInvocationShape` are string and list builders
  without contracts; Leg 2h runs their rows.
- `cmd/ailang-worldd/policylaw_drift_test.go` `TestPolicyLawSketchRows` replays 73 rows through
  `validateGraderChecks`, `pinPresetChecks` (preset_test.go's go-test profile), `validateFinishChecks`
  (a temporary worktree), `launchMode`, `sessionNewGrants` (via `grantList`) and `finishOutcome`.
- `host/store/policylaw_drift_test.go` `TestJournalIntentPolicyLaws` replays 30 rows through
  `validateIntent`, `validateEffectIntent` and `effectInvocationShape`.
- No Go function needed extracting; every mirror calls the real function.
- `scripts/verify_ail.sh` Leg 1 requires the 14 identities and a new Leg 2h the 103 rows exactly.
  `host/verifygate` counts 33 files and 31 modules and gained two arms for the sketch.
- `scripts/test_semantic_share.sh` arms A5 and A8 now add the go_only entry they break, because
  the inventory's go_only list is empty.

**Mutation checks**, each red, then restored: the grader timeout default 900 → 901; the pin's
timeout bound `>` as `>=`; the finish timeout bound 86400 → 86401; the launch default 3600 → 3601;
the grant merge keyed on effect alone; `to = max(from, last)`; the effect ordinal `>= 0` as `> 0`;
the intent's WorldRef and EntryHash checks swapped; and three sketch rows (a grader refusal, the
launch default, an effect-intent refusal).

### §11.9.3 What the binding found

No Go disagrees with its law. Worth knowing:

- **ObservedHead can never be refused.** `validateIntent` skips a zero ObservedHead, and a
  non-zero `hashref.HashRef` only comes from a constructor that already validated it, so
  `validateRef` never refuses one. The law has no ObservedHead step, and
  `TestObservedHeadIsOptionalAndNeverInvalid` pins why. The same holds for every required ref: a
  ref is refused only when unset.
- **`launchModeOf` assumes the preset parser's domain.** Its contract `requires` a preset mode of
  "", interactive or headless; `preset.go` refuses any other mode when it reads the preset.
- **Grader validation has a third copy.** `validateGraderChecks` mirrors `scripts/trial/trial.py`'s
  `episode_spec` (Python), held together by shared JSON vectors. The sketch is now the law both
  should follow; binding the Python to it is outside this row.

### §11.9.4 Numbers after S5

`scripts/semantic_share.sh`: **139 bound laws (was 121 after S4), 0 unbound, 0 Go-only groups.**
Every law in the inventory now has an `.ail` source that a Go drift test reads. What remains of
the plan is the ratchet (§6), so a new policy function cannot land in Go without one.

## §11.10 The ratchet (attended 2026-11-30; Mark: "merge", continuing the row)

### §11.10.1 What it enforces

Two halves, both in CI:

- **A bound law cannot lose its source or its test** (`scripts/semantic_share.sh --check`, since
  S1). Every binding's `.ail` source must export each law it names, and its drift test file must
  exist, define the named test, name the source and name each law as a mirror key. New arms A9
  (a law removed from `approvallaw.ail`) and A10 (a drift test file removed) prove it. The check
  now also requires the inventory's `ratchet` block: a non-empty `scope`, and every exemption with
  an existing Go file, a function and a `why` (arms A11, A12).
- **No new policy function lands in Go without a law or a reason** (`host/lawratchet`, CI step
  "Law ratchet"). It parses every non-test `.go` file matched by `ratchet.scope` and finds each
  exported pure function: an exported function, or an exported method with a value receiver on
  an exported type, that returns a value; takes no context, sql, io, os, net, http, exec, sync
  or testing type, nor a Store, Broker, Server, DB, Tx, Conn or Client; and whose body
  references none of os, io, ioutil, net, http, exec, sql, log, syscall, rand, runtime or
  signal, nor time.Now, Sleep, After or Since. Each candidate must be named by a bound drift
  test (its name, plus its receiver type for a method) or listed in `ratchet.exempt` with a
  reason. An exemption that names nothing in scope is stale and fails too, so the list cannot
  rot. Arms R1 (a new pure function in host/approval), R2 (an exemption removed), R3 (a stale
  and an unreasoned exemption), R4 (the purity filter both ways) and R5 (drift-test coverage
  counts) prove each rule.

The scope is host/approval, host/coordinator, the broker's decision files (`decide.go`,
`decision_law.go`, `execargs.go`, `finish_confirm.go`, `publish_op.go`, `registry_publish.go`,
`recover.go`), and host/store's `journal.go` and `operator_*.go`: 55 files.

**Limits.** It sees exported functions only. A new unexported law-shaped helper inside a policy
file is not caught (the exported entry point that calls it usually is). "Pure" is syntactic: a
function that reaches an effect through a parameter's method or a package-level variable passes
as pure, which errs toward listing too much, not too little. Policy code outside the scope (for
example `cmd/ailang-worldd`'s preset and launch files, bound in S5) relies on its existing drift
tests.

### §11.10.2 The exemption list at HEAD

110 candidates: 19 are covered by bound drift tests, 91 are exempted with a reason:

| Reason | Count |
|---|---|
| codec: byte-exact encoding or decoding (class A) | 24 |
| crypto: signed-message bytes, digests, signature verification (class A) | 18 |
| rendering: words, names, scope strings, paths and URLs | 16 |
| verification pipeline: crypto in a fixed order around a bound refusal law | 11 |
| wrappers, an alias, a constructor and error predicates over bound laws | 6 |
| law-shaped, not yet in `.ail`: follow-up candidates | 16 |

The 16 follow-ups are the honest remainder: approval's revocation law (`CheckRevoke`, R1-R2), the
enrolment checks (`NewApprover`, E1-E7), the ceremony-origin grammar (`ParseCeremonyOrigin`,
O1-O3), the publish reconcile and pending-publish predicates, the operator retry-key grammar and
start-session check, row 243 V4 S11c's PR URL grammar (`OperatorFinishPRNumber`, which the
ratchet caught on its first rebase), and eight operator review, heartbeat, launch and mint derivations. Four of
those are row 243 V4's finish path, which is still moving. Binding any of them removes its
exemption; the ratchet then holds it.

### §11.10.3 Numbers at the ratchet

`scripts/semantic_share.sh`: 139 bound laws, 0 unbound, 0 Go-only groups. Lines: `.ail` core
(world/) 700, `.ail` checked docs 3,276, unique package `.ail` 4,125; Go host non-test 93,885, Go
host tests 179,914, all non-test Go 95,961. Like-for-like share 4.1% (2.7% at `ffd70358`), all
unique `.ail` 7.8% (6.8%).

## §11.11 Follow-up A: the trust laws (attended 2026-11-30; Mark: "yes please follow up with the 16")

Six of the ratchet's 16 law-shaped exemptions, the security-relevant ones, are now laws in
`design_docs/sketches/approvallaw.ail` and their exemptions are gone (91 → 85):

| Go | Law(s) | Drift test |
|---|---|---|
| `approval.CheckRevoke` | `revokeRefusal` (R1 revoked, R2 clock behind enrolment), contracted | `host/approval/trustlaw_drift_test.go` |
| `approval.NewApprover` | `enrolRefusal` (E1-E7 order), contracted; `approverNameOk` (E1's grammar) | same |
| `approval.ParseCeremonyOrigin` | `ceremonyOrigin` (O1, O2, O1-http, O3-port, O3-default, else `rp:<host>`); `originHostOk` | same |
| `broker.AttendedPublishResult.Reconcilable` | `publishReconcilable`, contracted | `host/broker/trustlaw_drift_test.go` |
| `broker.PendingPublishes` | `pendingPublishes` (positions of the `Registry.Publish` effects, in order) | same |
| `store.ValidOperatorOperationID` | `operationIdOk` (32 lowercase hex) | `host/store/operatorid_drift_test.go` |

- The grammars (`approverNameOk`, `originHostOk`, `ceremonyOrigin`, `operationIdOk`) are written
  over `chars`/`charCode` with structural recursion, not by copying the Go regexes; their rows are
  the gate (Leg 2g), as for S5's string builders. `ceremonyOrigin` cuts host from port at the
  first `:`, as Go's `strings.Cut` does, and its rows include `:84:43`, `:08443`, `:+8443`, `:`.
- Go keeps the key parse and key bytes: `enrolRefusal` takes `keyParses`, `pemPrefix` and
  `interiorNewline` as facts. E4 and E6 share `ErrApproverKeyFile`, so the drift test names the
  step from the file's size.
- `TestTrustLaws` also holds `NewApprover`'s E1 to `ApproverNamePattern` on every name row.
- Leg 1 gates `revokeRefusal`, `enrolRefusal` and `publishReconcilable` (VERIFIED on v0.64.1);
  Leg 2g now runs 220 named rows (142 + 78).
- Eleven mutants, each red then restored: `now <= EnrolledAt`; `>= MaxKeyFileBytes`; the O2
  suffix without its dot; `Reconcilable` as `!= failed`; `PendingPublishes` also taking
  `registry.publish`; the retry key at `{31,32}`; and one flipped row per law group.
- No Go disagrees with its law; no behaviour changed. The ratchet's own arm R2 now removes
  `AllowanceDigest`'s exemption (CheckRevoke is no longer exempt).

Numbers (`scripts/semantic_share.sh`): 147 bound laws, 0 unbound, 0 Go-only groups; like-for-like
share 4.3%, all unique `.ail` 8.0%.

## §11.12 Follow-up B: the operator derivations (attended 2026-11-30)

Nine of the ten operator exemptions are now laws in `design_docs/sketches/operatoraction.ail`,
bound by `host/store/operatorderive_drift_test.go` (`TestOperatorDerivationLaws`, 58 rows):

| Go | Law |
|---|---|
| `OperatorHeartbeat.Available` | `runnerAvailable` (protocol 1, build, live ownership, seen within 10 s and not ahead, readiness), contracted |
| `OperatorLaunchSnapshot.ProcessStatus` | `launchProcessStatus` (spawn refused, reserved, a gone or reborn process, else the receipt), contracted |
| `OperatorHeartbeat.StartReview` | `startReviewFound` (bound, decodes, present under its own preset, a codex start), contracted |
| `OperatorHeartbeat.FinishReview` | `finishReviewFound` (bound, decodes, `@finish` decodes, the episode under the preset), contracted |
| `OperatorFinishJournal.RemoteStatus` | `finishRemoteLine` (the finish line after a verified push) |
| `OperatorFinishPRNumber` | `finishPRNumber` (the PR URL grammar, written over `chars`/`split`, not the regex) |
| `OperatorMintInput.Resolution` | `mintResolution` (fact names, order and format; the drift test checks `mint_start` is a sha256 that StartedAt never moves and the rest of the start does) |
| `OperatorStartReview.Action` | `startActionShape` (branch `world/<episode>`, worktree, token path, catalogue, fact-name order) |
| `OperatorFinishReview.Action` | `finishActionShape` (surface confirmation, ready, catalogue, the two facts, the review's first line) |

- `ValidateOperatorStartSession` keeps its exemption with a reworded reason: it decodes the
  action's mint facts and the stored start JSON, recomputes the session through the unexported
  `operatorMintSession` and compares rows. Every refusal is a decode failure or that one
  equality, so there is no separable ordered law; the facts it re-derives are `mintResolution`.
- The S3 binding's `"*"` became an explicit list of its eleven laws, since the sketch now holds
  laws bound by a second drift test.
- Leg 1 gates the four contracted laws (VERIFIED on v0.64.1); the operatoraction leg runs 167
  named rows (109 + 58). The sketch strings use `|` as a line separator because
  `host/sketchtest` reads no escapes.
- Sixteen mutants (ten Go, five rows, one compile-safe re-run), each red then restored.
- No Go disagrees with its law; no behaviour changed.

After A and B: 15 of the 16 follow-ups bound, exemptions 91 → 76. Numbers
(`scripts/semantic_share.sh`): 156 bound laws, 0 unbound, 0 Go-only groups; like-for-like share
4.5%, all unique `.ail` 8.2%.
