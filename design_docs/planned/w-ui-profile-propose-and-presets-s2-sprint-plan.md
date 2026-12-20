# Row 269 Phase 2a · Sibling proof and queue · S2 (S2a planned; S2b–S2e outlined)

- **Design** [`w-ui-profile-propose-and-presets.md`](w-ui-profile-propose-and-presets.md) r2 (judged PASS 87 at
  iteration 521). This plan does not re-design. Where it has to make the design concrete, it says so in **Plan
  decisions** below.
- **Iteration** 528 (unattended). Planner `agent-tool opus` (claude-opus-5-5).
- **Base** `c23225ea23abe41b773727b18054292c92cb3cf5` (= origin/dev, re-checked after the last fetch). Branch
  `plan/world-iter528-row269-s2`.
- **Previous sprint** S1 complete at 996 of 1,000 lines (iteration 527, PR #990).
- **Scope** of design §6 S2: the credentials migration, the strict signed sibling envelope with two kinds, the
  passkey proof, the claim, the shared cap, and inert fixtures over guarded routes. Kinds stay disabled in
  production until S3/S5. Oracles O02–O04 and O12, with V4 start/finish proof, replay and schema parity
  unchanged.
- **The cut.** The design says: "If this exceeds one V4 sprint budget, cut after codec+proof." It does. A
  witness-complete scratch trial of the codec and proof alone measured **1,350** own changed lines (+1,346 / −4).
  The S1 plan's whole-S2 estimate was 2,000–2,600; the measured codec+proof extrapolates to about 5,300 (see
  **Premises found false**). S2 therefore splits into five sub-sprints. Each has its own sprint cap and a hard cap of
  **250 own changed lines per checkpoint**:

| Sub-sprint | Scope | Estimate | Sprint cap | Status |
|---|---|---|---|---|
| **S2a** codec + proof + law | `onboardingActionRefusal` law floor, `world/onboarding-action/v1` envelope, strict decode, `world-onboarding-action/v1` message, the pure confirmation and recheck judges (`host/approval` only) | **1,383** (measured trial, re-cut into 8 checkpoints) | **1,500** | **planned here, trialled** |
| S2b | credentials v14 migration, sibling tables, admission/dedupe/shared cap 16/10-min expiry, `onboardingTransitionAllowed` + SQL/CAS drift | ~1,230 (extrapolated) | ~1,400 | planned separately |
| S2c | confirmation CAS with counter advance, replay, claim, `judge_onboarding` | ~1,030 (extrapolated) | ~1,150 | planned separately |
| S2d | guarded `POST /surface/onboarding-actions` + card/status GETs, inert in production | ~860 (extrapolated) | ~1,000 | planned separately |
| S2e | confirm POST route + HTTP cross-kind arms | ~820 (extrapolated) | ~950 | planned separately |

The extrapolations are labelled as such. The method is under **S2b–S2e outline**.

## Plan decisions (design made concrete; each is measured in the trial)

1. **Placement.** All of S2a is pure Go in `host/approval` plus the law floor. It adds no store, route, daemon,
   authority or `cmd/` code. That means no migration and no context-roots or broker census movement. The
   `pure-approval` controller leg forbids `os`, `io`, `net`, `database/sql`, `os/exec`, `log`, `syscall`,
   `time.Now`, `time.Sleep` and both `rand` packages in `host/approval/onboarding_*.go`. Its control is the `"os"`
   import in `host/store/credentials_migrate.go`.
2. **One law, set-facts-then-classify.** `onboardingActionRefusal` is appended to the existing
   `design_docs/sketches/onboarding.ail` (module `sketches/onboarding`), so **no verifygate module pin moves**.
   - Signature: 19 facts (`schemaOk, stringsOk, idOk, kind: string, bindingOk, pathsOk, artifactOk, intentOk,
     reviewOk, tooLarge, passkeyOk, admitted, digestBound, lifetimeOk, approverOk, assertionOk, counterOk,
     identityCurrent, conflictFree`), returning one of 19 classes or `""`.
   - `ensures` states five things: `result == ""` exactly when every fact holds; `schemaOk || result == "schema"`;
     a shape failure implies a shape class (unexported `onboardingShapeClass`); shape ok with a proof failure
     implies a proof class (`onboardingProofClass`); then identity before conflict. This is the design §4 order:
     shape, then proof, then policy/identity, then conflict.
   - 28 inline rows: 21 single-class and success rows, and 7 multi-fault precedence rows (rows 22–28; the
     planner first wrote 8, judge N2). Amendment E1 adds 10 adjacent-pair rows in S2a1b.
   - Go never decides precedence. `onboardingJudgement` (a `map[string]error`) records **every** failing check
     independently, and `verdict(kind)` calls the mirror `OnboardingActionRefusal(facts)` to pick the class. The
     S1 pattern (production sets facts, the mirror picks) is kept, with the stronger property that every shape
     check is evaluated.
   - `identityCurrent` and `conflictFree` are always true in S2a. They are the store and runner facts
     S2b/S2c set. They are in the law now so the precedence is proven once.
3. **The envelope** (design §2.2, field order as declared there):
   - `schema`, `id` (`oa-` + 32 lowercase hex, the V4 `operatorActionIDPattern`), `kind`, `store`, `service`
     {domain, label, record, plist, build, address}, `policy`, `checkout`, `checkout_chain` [{dev, ino}],
     `destination`, `destination_id`, `target`, `artifact`, `profile`|`preset` (exactly one, pointer +
     `omitempty`), `review`.
   - Canonical bytes are compact JSON in declared order, no trailing LF, `SetEscapeHTML(false)`, capped at
     `MaxOnboardingActionBytes = 128 << 10`. An action of exactly 131,072 bytes is accepted, one byte more is `size`.
   - Profile intent: `{project, root, toolchains}`. Preset intent: `{checkout, name, base, base_oid, remote,
     remote_url, agent, model, mode, se_tools, profile, profile_sha, health_started_at, health_build}`.
   - The parent's `profile-activate` kind is refused as `kind` by `Validate` and as a decode refusal by
     `DecodeOnboardingAction`.
   - Intent rules:
     - Profile: target `<project>.proposed.json`, a clean relative root that is neither `..` nor `../…`, and 1–8
       strictly ascending `sha256:` toolchains.
     - Preset: checkout equality, a name that is not `se-tools` and at most 51 bytes (V4 `operatorPresetMax`),
       target `<name>.json` and never `.proposed.json`, the Git facts (`gitRef`, 40/64-hex `gitOID`, remote and
       URL), agent in {codex, agy, claude}, a model, and mode in {headless, interactive}.
     - Preset profile pin: a pin needs `se_tools`, `profile_sha`, `health_started_at` and `health_build`. With no
       profile, no pin field may be set.
4. **Strict decode.** The order is: 128 KiB cap, UTF-8, NUL, the V4 `strictObject` (duplicate keys, suffix JSON,
   non-object), `DisallowUnknownFields`, **canonical equality** (`bytes.Equal(Canonical(decoded), input)`), then
   `Validate`. Refusals wrap as `ErrOnboardingDecode: <cause>`. A submitted path string or a re-serialised document
   is never proof: only canonical bytes decode.
5. **Proof message.** It is exactly the design's byte string: `world-onboarding-action/v1` ‖ NUL ‖ digest[32] ‖
   challenge[32] ‖ expiryBE[8], **99 bytes**, with digest = SHA-256(canonical envelope). Negative expiry refuses
   (`ErrNegativeExpiry`). The challenge hash differs from the operator, mint and verb challenges for the same
   digest, challenge and expiry (asserted).
6. **Two pure judges in a new file `onboarding_signed.go`.** These are the V4 operator law's shape, over the
   onboarding message, passkeys only:
   - `ConfirmOnboardingAction`: shape, `Admit` → `admission`, stored digest ≠ canonical digest → `digest`,
     `ExpiresAt − CreatedAt > 600` → `lifetime`, format ≠ webauthn → `format` (wrapping `ErrVerbFormat`;
     SSH and typed refuse), `checkApprover` → `approver` (revoked, unenrolled), no passkey → `assertion`, then
     `assertionSteps` W1–W14 over `OnboardingActionMessageHash` → `assertion`, W15 regression → `counter`.
   - `CheckOnboardingAction` (the runner's recheck): shape, `Now >= Expiry` → `admission`, the key judged at now,
     and R2 (an assertion counter above the enrolled one means the confirmation never recorded it) → `counter`.
   - `SignedOnboardingAction` accessors: `Binds(action, challenge, expiry)`, `ApprovedBy()` =
     `"webauthn:" + name`, and `PasskeyUse()`, which returns a **clone** of the credential ID.
   - The `confirmed` and `artifactHash` fields were dropped in the trial (mutant P17: unread). S2c adds what its CAS
     reads.
   - Neither judge calls `JudgeAssertion`, `ApproveByAssertion`, `MessageHash`, `SignedMessage`,
     `OperatorActionMessage` or `ConfirmOperatorAction`. The `no-mint-judge` controller leg enforces this from
     S2a2, with control `authority.JudgeAssertion` in `surface_allowances.go`.
7. **Lawratchet honesty.** The ratchet counts an exported function as covered if its name appears **anywhere** in
   a bound drift-test file, comments included. The planner demonstrated this: with the `Validate` and `Confirm`
   exemptions removed, a drift-test comment naming `OnboardingAction.Validate` and `ConfirmOnboardingAction`
   turned both green. Rewording the comment turned them red again.
   - So the drift test's comments name **no** production function.
   - The 8 exported non-law functions carry written `ratchet.exempt` rows, each landing **with its function**
     (the ratchet fails a stale exemption):
     - codec class A: `CanonicalOnboardingAction`, `DecodeOnboardingAction`
     - crypto class A: `OnboardingActionMessage`, `OnboardingActionMessageHash`, `OnboardingSignatureDigest`
     - wrapper: `OnboardingAction.Validate`
     - verification pipeline class A: `ConfirmOnboardingAction`, `CheckOnboardingAction`
   - The weakness itself is pre-existing in `host/lawratchet`. It is recorded for row 307 hygiene and **not** fixed
     here.

## Allocation and checkpoint order

**Trial numstat.** The trial is the full S2a over `git archive c23225ea` in `$S/trial` (base commit `bde335e`,
head `5bc119a`). The patch is `$S/trial-s2a.patch`, 1,437 lines, sha256
`0bebf7d452f12bd51e342b8854ead2760b60ccfa23349b2a6a2606641ade8541`. Here `$S` =
`~/.ailang/state/world-iter528/plan-scratch`.

| File | + | − | changed |
|---|---|---|---|
| `design_docs/sketches/onboarding.ail` | 91 | 0 | 91 |
| `scripts/verify_ail.sh` | 3 | 3 | 6 |
| `design_docs/semantic-laws.json` | 10 | 1 | 11 |
| `host/approval/onboarding_law.go` (new) | 42 | 0 | 42 |
| `host/store/onboarding_derive_drift_test.go` (new) | 69 | 0 | 69 |
| `host/approval/onboarding_action.go` (new) | 359 | 0 | 359 |
| `host/approval/onboarding_action_test.go` (new) | 316 | 0 | 316 |
| `host/approval/onboarding_signed.go` (new) | 147 | 0 | 147 |
| `host/approval/onboarding_signed_test.go` (new) | 309 | 0 | 309 |
| **total** | **1,346** | **4** | **1,350** |

The sum of the trial's per-commit increments is 1,388. It is higher than the net 1,350 because lines were rewritten
between commits. Per-commit increments, `git diff --shortstat c^ c`:

| Trial commit | What | Increment |
|---|---|---|
| `b9ccf03` | S2a1 law floor | 211 |
| `3183d03` | envelope + canonical + Validate (common) | 384 |
| `f11f4c8` | intent rules | 120 |
| `db022f5` | decode, digest, message | 162 |
| `c68530f` | drift comment reword (lawratchet honesty) | 4 |
| `927eb01` | confirm law | 348 |
| `7e7625a` | crosskind, binding, recheck, silent | 134 |
| `5bc119a` | mutant-survivor rows (E16, E27a, E31, E32, P15) and P17 field drop | 25 |

**Checkpoints.** Each is one executor run of at most 30 minutes. Each leaves the tree green with its own witnesses
in the same commit. The estimates come from a line-by-line attribution of the trial's files
(`$S/tools/attribute.py`, run on the pre-survivor-fix files), plus the survivor-fix rows, plus split overhead.

| Checkpoint | Scope | Estimate | Cap | Running total |
|---|---|---|---|---|
| **S2a1** law floor | sketch law + 28 rows, verify_ail REQUIRED_VERIFIED + Leg 2j rows, semantic binding, Go mirror, `TestOnboardingDerivationLaws` | **211** (measured) | 250 | 211 |
| **S2a2** envelope types + canonical | constants, types, `CanonicalOnboardingAction`, golden bytes, HTML-escape row, 1 exemption | 150 | 250 | 361 |
| **S2a3** Validate machinery + common checks | `onboardingJudgement`, `facts`/`verdict`, `Validate`, string leaves, schema/strings/id/kind/presence/review/size + the 128 KiB boundary, 1 exemption | 166 | 250 | 527 |
| **S2a4** binding, paths, artifact + intent rules | service/store/policy, checkout/chain/destination/target, artifact, per-kind intent rules; 31 intent rows + accepted controls + survivor rows | 218 | 250 | 745 |
| **S2a5** decode, digest, message | `DecodeOnboardingAction`, `OnboardingSignatureDigest`, `OnboardingActionMessage(Hash)`; decode family; 4 exemptions | 162 | 250 | 907 |
| **S2a6** confirmation law (no counter) | `onboarding_signed.go` types, `ConfirmOnboardingAction`, `onboardingProof` W1–W14, confirm rows for format/admission/digest/lifetime/approver/assertion, the 600 s boundary, 1 exemption | 206 | 250 | 1,113 |
| **S2a7** counter, accessors, cross-kind, binding | W15, `Binds`/`ApprovedBy`/`PasskeyUse`, W-step assertion rows, precedence rows, the crosskind and binding families | 180 | 250 | 1,293 |
| **S2a8** runner recheck | `CheckOnboardingAction`, R2, recheck family, silent family, 1 exemption | 90 | 250 | 1,383 |

**S2a sprint cap 1,500** = 1,383 + 117 margin (8.5%). The margin covers estimate error only.
- If a checkpoint measures over its 250 cap, the executor **stops and reports** with its numstat. It never trims an
  assertion, row or mutant witness to fit. The controller re-splits.
- The splitting rule: no checkpoint that carries production code plus witnesses may be planned within 10% of the
  cap (≥ 225). Two checkpoints were re-cut under it:
  - **S2a1** first measured 238. The mirror was compressed to a `{ok, class}` table, giving 211 (measured).
  - **S2a6** attributed 227 before the re-cut. Its 6 W-step assertion rows and the precedence rows move to S2a7,
    and about 6 lines of control overhead are added, giving ~206.
- **S2a4 (218) is the nearest.** If its measured diff reaches 225 before its last row, the executor stops at a green
  sub-point and the controller splits it:
  - **S2a4a**: binding/paths/artifact plus their envelope rows, ~95.
  - **S2a4b**: intent rules plus the intent family and survivor rows, ~123.

  This needs no amendment beyond recording it.

### Per-file allocations (adds/deletes, estimated from the trial)

| File | S2a1 | S2a2 | S2a3 | S2a4 | S2a5 | S2a6 | S2a7 | S2a8 |
|---|---|---|---|---|---|---|---|---|
| `design_docs/sketches/onboarding.ail` | +91 | | | | | | | |
| `scripts/verify_ail.sh` | +3/−3 | | | | | | | |
| `design_docs/semantic-laws.json` | +2/−1 (binding) | +1 | +1 | | +4 | +1 | | +1 |
| `host/approval/onboarding_law.go` | +42 | | | | | | | |
| `host/store/onboarding_derive_drift_test.go` | +69 | | | | | | | |
| `host/approval/onboarding_action.go` | | ~+100 (header, consts, regex skeleton, types, Canonical) | ~+95 (judgement, Validate, leaves, common checks) | ~+105 (binding/paths/artifact, intent rules) | ~+60 (decode, digest, message) | | | |
| `host/approval/onboarding_action_test.go` | | ~+49 (helpers, golden, escape) | ~+70 (common rows, size boundary) | ~+113 (binding/path/artifact rows, intent family, controls, survivors) | ~+97 (decode family, digest, message golden, distinct challenges) | | | |
| `host/approval/onboarding_signed.go` | | | | | | ~+80 (types, Confirm, proof without W15) | ~+38 (W15, accessors) | ~+29 (Check, R2) |
| `host/approval/onboarding_signed_test.go` | | | | | | ~+124 (passkey fixture, confirm controls, 6 classes, 600 s) | ~+142 (counter, accessors, W rows, precedence, crosskind, binding) | ~+60 (recheck, silent) |
| **checkpoint total** | **211** | **150** | **166** | **218** | **162** | **206** | **180** | **90** |

## S2a1 · Law floor

- **Files.**
  - `design_docs/sketches/onboarding.ail` (append)
  - `scripts/verify_ail.sh`
  - `design_docs/semantic-laws.json`
  - `host/approval/onboarding_law.go` (new: mirror only)
  - `host/store/onboarding_derive_drift_test.go` (new)
- **Sketch.** Use the trial text verbatim: `$S/trial/design_docs/sketches/onboarding.ail`, sha256
  `e51426f500ab9abed46c391c16c543b4c1aa75f135ddd583c14811382d098bdd`, lines 60–128. The content is Plan decision 2.
  - Registry search with the pin (`pkg search` "onboarding", "webauthn", "passkey", "refusal", "canonical json"):
    "No packages found" for all five. The control "core" lists `sunholo/agui@0.2.2`.
  - Decision: depend on nothing. This is a product-specific refusal order, and `world/core` has no onboarding
    concept.
- **`verify_ail.sh`** (+3/−3):
  - `REQUIRED_VERIFIED["design_docs/sketches/onboarding.ail"]` gains `"onboardingActionRefusal"` (:352).
  - Leg 2j `rows` gains `"onboardingActionRefusal": 28` (:832). The exact names go from 25 to 53.
  - The Leg 2j header comment says "S1, S2a" (:821).
  - `LEG1_MODULES` and the five verifygate pins **do not move**, because the module count stays at 44.
- **`semantic-laws.json`.** One more `bindings` row (multiple rows per source are allowed):
  `{"source": "design_docs/sketches/onboarding.ail", "laws": ["onboardingActionRefusal"], "test": "host/store/onboarding_derive_drift_test.go", "func": "TestOnboardingDerivationLaws", "go": "host/approval/onboarding_law.go"}`.
  - The `"go"` key makes the ratchet require the Go file's exported pure functions to equal-fold a law name.
    `OnboardingActionRefusal` matches.
  - No `sources` row changes; the onboarding source is already `mirrored`.
- **Go mirror** `onboarding_law.go` (42 lines): the `OnboardingFacts` struct, the kind constants
  `OnboardingProfilePropose` and `OnboardingPresetCreate`, and `OnboardingActionRefusal(f) string`, a
  `{ok, class}` table walked in law order. Trial sha256 `3072335e…c157`.
- **New test** `TestOnboardingDerivationLaws` (`host/store`, O12; trial sha256 `2463a24a…07ef`):
  - It calls `sketchtest.Load` + `Pick("onboardingActionRefusal")` + `Replay` with `minRows 28`, and requires the
    rows to cover all 19 classes plus `""`.
  - Ensures-names probe: comment lines are stripped, then the `ensures` must name all 19 facts, `result == ""`,
    `result == "schema"`, both class helpers, `"identity"` and `"conflict"`.
  - Its comments name no production function (Plan decision 7).
- **Mutants**, observed in the trial (driver `$S/tools/mutants.py`):

| Id | Mutation | Killed by |
|---|---|---|
| L1 | swap identity/conflict in the Go mirror only | `TestOnboardingDerivationLaws`: "sketch line 126 onboardingActionRefusal[…preset-create…]" |
| L2 | rename a class in Go only (`bindings`) | `TestOnboardingDerivationLaws`, sketch line 107 |
| L3 | invert `TooLarge` in Go | `TestOnboardingDerivationLaws`, line 101 (and `TestOnboardingProof` from S2a3) |
| L4 | `kindOK := f.Kind != ""` in Go | `TestOnboardingDerivationLaws`, line 106 (`profile-activate` row) |
| L5 | un-export the law | `TestOnboardingDerivationLaws`: "sketch carries no rows for law onboardingActionRefusal" (and REQUIRED_VERIFIED) |
| L6 | `ensures { true }` with the old clause left as `ensuresX` | pinned `verify`/`test` rc 1 (parse) → verify_ail Leg 1 |
| L6b | whole `ensures` → `{ true }` | `TestOnboardingDerivationLaws` ensures-names probe ("does not name \"schemaOk\" …"). `verify` reports **SKIPPED**, not a violation, so the probe is the killer. REQUIRED_VERIFIED should also refuse a skipped identity; that second kill is UNMEASURED for L6b. |
| L7 | delete the last sketch row | `TestOnboardingDerivationLaws` (minRows 28) **and** verify_ail Leg 2j (sentinel run below) |
| L8 | drop `size` from `onboardingShapeClass` | pinned `verify`: "✗ VIOLATION onboardingActionRefusal" |
| L9 | swap identity/conflict in the sketch body | pinned `verify` VIOLATION, and `test` rc 1 |
| Leg-2j sentinel | sketch with the last row deleted, real `verify_ail.sh` | rc 1: "✗ onboarding sketch test leg: 52/53 named tests, missing/failing ['onboardingActionRefusal_test_28']" (`$S/sentinel-2j.log`). Green control on the unmodified copy: rc 0 (`$S/sentinel-2j-control.log`). |

- **Executor fast gate (S2a1).**
  - From `design_docs/`: `$PIN ai-check -timeout 5s sketches/onboarding.ail`, `$PIN verify …` (3 verified),
    `$PIN test --format json …` (56 passed).
  - `./scripts/semantic_share.sh --check`.
  - `go test -count=1 -timeout 280s ./host/lawratchet`.
  - `onboarding_gate TestOnboardingDerivationLaws ./host/store`.
  - The common fence (Run contract).
- **Controller legs.** `outside-s2.sh <tree> named-s2a1 verify_ail verifygate semantic-share lawratchet store fmt vet vet-linux compile`.

## S2a2 · Envelope types and canonical bytes

- **Files.** `host/approval/onboarding_action.go` (new), `host/approval/onboarding_action_test.go` (new),
  `design_docs/semantic-laws.json` (+1: the `CanonicalOnboardingAction` exemption).
- **Code.**
  - Constants `OnboardingActionSchema`, `MaxOnboardingActionBytes`, and the `OnboardingService`,
    `OnboardingFileID`, `OnboardingAction`, `OnboardingProfileIntent` and `OnboardingPresetIntent` types with the
    JSON tags in design order.
  - `CanonicalOnboardingAction` (encoder with `SetEscapeHTML(false)`, trailing LF trimmed).
  - Regex declarations may land here or in S2a4. Unused package-level vars compile.
- **Witnesses** (`TestOnboardingProof/envelope`, first rows):
  - The golden canonical bytes of the fixture profile action (`obAction`).
  - Both kinds are built as fixtures (`Validate` controls join in S2a3).
  - An HTML-escape row: `<`, `>` and `&` stay literal.
- **Mutants.**
  - E1 (swap `store`/`service` field order): "canonical bytes:" golden.
  - E2 (`checkout_chain` tag → `chain`): golden.
  - E3 (`SetEscapeHTML(true)`): "canonical bytes escape HTML".
  - E4 (`store` → `json:"-"`): golden.
- **Controller legs.** `named-s2a2 approval lawratchet semantic-share pure-approval no-mint-judge v4-parity fmt vet vet-linux compile`.

## S2a3 · Validate machinery and common checks

- **Files.** `onboarding_action.go`, `onboarding_action_test.go`, `semantic-laws.json` (+1: `OnboardingAction.Validate`).
- **Code.**
  - `OnboardingRefusalError{Class, Err}` + `Unwrap`.
  - `onboardingJudgement` with `fail`, `facts(kind)` and `verdict(kind)`.
  - `Validate`, and `shape(j)` with every check independent.
  - The string-leaf walk, including **explicit dereference** of the intent pointers. The existing `stringLeaves`
    does not descend through pointers; the trial found this.
  - Checks for schema, strings (NUL / invalid UTF-8 in any leaf; the trial does not check other control characters, judge N2 —
    amendment E4), id, kind, intent presence,
    review non-empty, and canonical size.
- **Witnesses** (`TestOnboardingProof/envelope`):
  - Each row asserts the **class** via `errors.As(*OnboardingRefusalError)`, not just an error. The rows cover
    schema v0, the V4 schema, NUL in review, invalid UTF-8 in a service field, NUL in each intent, a short and an
    upper-case id, `profile-activate` and the V4 start kind, no intent, an empty review, over 128 KiB, the
    128 KiB boundary, and the precedence row "schema before kind and review".
  - The boundary pads the review so the canonical action is exactly 131,072 bytes, which is accepted. One byte more
    is refused as `size`.
- **Mutants.**
  - E5 (schema check off): "profile-propose schema v0: class \"\", want \"schema\"".
  - E6/E7 (skip the profile/preset leaves): "NUL in the profile/preset intent".
  - E8 (id check off): "short id".
  - E24 (review check off): "empty review".
  - E25 (`>` → `>=` on the cap): "an action of exactly 131072 bytes".
  - **N0** (`|| false`, a null mutant) **survives**. It is the driver's no-false-kill control.
- **Controller legs.** As S2a2, with `named-s2a3`.

## S2a4 · Binding, paths, artifact and intent rules

- **Files.** `onboarding_action.go`, `onboarding_action_test.go`.
- **Code.**
  - The regexes: `sha256Tag`, `launchdDomain`, `launchdLabel`, loopback `127.0.0.1|[::1]:port` with the port
    ≤ 65535 via `strconv`, `onboardingTarget`, `gitRef`, `gitOID`, `gitRemote`, `agentModel`.
  - `cleanAbs`.
  - Binding checks: a clean absolute store; service domain, label, record, plist, build and address; a tagged policy.
  - Path checks: a clean absolute checkout other than `/`; a chain of 1–64 entries with nonzero inodes; a nonzero
    destination inode; the target grammar with no `..`, `.proposed.json` for a proposal and a plain `.json` (never
    `.proposed.json`) for a preset.
  - Artifact check: tagged.
  - Intent rules per Plan decision 3.
- **Witnesses.**
  - `TestOnboardingProof/envelope` binding/paths/artifact rows (relative/unclean store, system domain, bad label,
    untagged record, short plist, upper-case build, non-loopback address, port 65536, untagged policy,
    relative/root checkout, no chain, 65 chain identities, chain/destination without inode, unclean destination,
    target with a separator, dot-dot target, an active profile name, untagged artifact, both intents), and the
    precedence rows "binding before artifact" and "intent before size".
  - `TestOnboardingProof/intent`: 11 profile rows (including "the parent itself" `..`) and 20 preset rows.
  - Accepted controls: 8 toolchains, a 51-byte name, and claude interactive with a SHA-256 base OID.
- **Mutants**, each with its row:

| Mutant | Row |
|---|---|
| E10 (`path.IsAbs` for `cleanAbs`) | "unclean store" |
| E11 (skip the domain) | "system domain" |
| E12 (port ≤ 99999) | "port 65536" |
| E13 (any IPv4) | "non-loopback address" |
| E14 (policy unchecked) | "untagged policy" |
| E37 (record unchecked) | "untagged record" |
| E15 (allow `/`) | "root checkout" |
| E16 (no 64 cap) | "65 chain identities" (survivor fix: distinct inodes) |
| E17 / E18 (zero inode) | "chain identity without inode" / "destination without inode" |
| E19 (allow `..`) | "dot-dot target" |
| E20 / E21 (suffix rules) | "an active profile name" / "a proposal name for a preset" |
| E22 (artifact unchecked) | "untagged artifact" |
| E23 (both intents) | "both intents" |
| E26 (project ≠ target) | "project is not the target's" |
| E27 / E27a (parent root) | "parent root" / "the parent itself" (survivor fix) |
| E28 (`>=` → `>`) | "a repeated toolchain" |
| E29 (9 toolchains) | "nine toolchains" |
| E30 (checkout) | "another checkout" |
| E31 (`se-tools`) | "the se-tools name" (survivor fix: target kept consistent) |
| E32 (no 51 cap) | "a 52-byte name" (survivor fix) |
| E33 (agent) | "unknown agent" |
| E34 (pin without `se_tools`) | "profile without se-tools" |
| E35 (pin without profile) | "no profile, started_at" |
| E36 (OID) | "short base OID" |

- **Controller legs.** As S2a2, with `named-s2a4`.

## S2a5 · Strict decode, digest and message

- **Files.** `onboarding_action.go`, `onboarding_action_test.go`, `semantic-laws.json` (+4: Decode, Message,
  MessageHash, SignatureDigest).
- **Code.**
  - `ErrOnboardingDecode`.
  - `DecodeOnboardingAction` (Plan decision 4).
  - `OnboardingSignatureDigest` (Validate, then SHA-256 of the canonical bytes).
  - `OnboardingActionMessage`: negative expiry refused, 99 bytes.
  - `OnboardingActionMessageHash`.
- **Witnesses** (`TestOnboardingProof/decode`):
  - Round trips of both kinds.
  - 13 decode refusals: canonical but over the cap, invalid UTF-8, a NUL byte, an array, a repeated key, a
    repeated nested key, trailing data, an unknown key, a type error, whitespace, reordered keys, a null preset,
    and an escaped slash.
  - A `profile-activate` decode row.
  - "an invalid action has a digest" refused.
  - The message golden (hex), the hash distinct from the operator, mint and verb hashes, and negative expiry.
- **Mutants.**
  - D1 (cap off): "decode canonical but over the cap".
  - D2 (UTF-8): "decode invalid UTF-8".
  - D3 (NUL): "decode a NUL byte".
  - D4 (`strictObject` off): "decode an array".
  - D6 (canonical equality off): "decode whitespace".
  - D7 (`Validate` off): "decode a profile-activate action".
  - D8 (operator prefix): the message golden + distinctness.
  - D9 (challenge/digest order): message golden.
  - D10 (negative expiry): "negative expiry".
  - D11 (digest without `Validate`): "an invalid action has a digest".
  - **D5 (drop `DisallowUnknownFields`) is an equivalent mutant.** An unknown key decodes, then re-canonicalises
    without it, and canonical equality refuses it. **Kill control:** the composite D5+D6 is killed by
    "decode an unknown key: <nil>, want … not strict canonical JSON" (`onboarding_action_test.go:280`). So the
    unknown-key row is live, and D5 alone is semantically masked.
- **Controller legs.** As S2a2, with `named-s2a5`.

## S2a6 · Confirmation law without the counter

- **Files.** `host/approval/onboarding_signed.go` (new), `host/approval/onboarding_signed_test.go` (new),
  `semantic-laws.json` (+1: `ConfirmOnboardingAction`), and one constant in `onboarding_action.go`
  (`OnboardingActionLifetime = 10 * time.Minute`).
- **Code.**
  - `SignedOnboardingAction`, `OnboardingConfirmInput`, `ConfirmOnboardingAction`, `onboardingDigest`.
  - `onboardingProof` through W1–W14. The W15 case lands in S2a7. Until then `CounterOK` is always true; the law
    already proves where `counter` sits.
- **Witnesses** (`TestOnboardingProof/confirm`):
  - The virtual passkey fixture `obPasskey` (EdDSA seed 84) and the helpers `obC`/`obIn`/`obAssert`/`obRefused`.
  - Accepted controls for both kinds.
  - Rows for format (ssh, typed), admission (consumed, clock behind the row, expiry equals now, expired), digest
    (stored bytes differ, the row's digest is another action's), lifetime (a 601 s lifetime), approver (revoked,
    enrolled after now, an ssh approver, no enrolled passkey, bad approver name), and assertion (no proof,
    malformed assertion, an SSHSIG, forged, unknown credential, another challenge, another expiry).
  - The 600 s boundary: 600 is accepted, 601 refused.
- **Mutants.**
  - P1 (accept SSH/typed): "ssh format".
  - P2 (admission off): "consumed".
  - P3 (digest off): "the row's digest is another action's".
  - P4 (`>` → `>=` 600): the accepted controls (a 600 s lifetime) and "a 600 s lifetime" fail.
  - P5 (lifetime 2⁴⁰): "a 601 s lifetime".
  - P21 (lifetime constant 11 min): "a 601 s lifetime".
  - P6 (`checkApprover` off): "revoked".
  - P9 (operator message hash): both kinds' accepted controls fail.
  - P9b (mint `MessageHash`): both accepted controls fail.
  - P18 (skip shape in Confirm): moves to S2a7 with its precedence row ("precedence: shape before admission").
  - **N1** (`expiry + 0*now`) is a **null mutant** and survives; it is the second no-false-kill control.
- **Controller legs.** `named-s2a6 approval lawratchet semantic-share pure-approval no-mint-judge no-exec-site v4-parity fmt vet vet-linux compile`.

## S2a7 · Counter, accessors, cross-kind and binding

- **Files.** `onboarding_signed.go`, `onboarding_signed_test.go`.
- **Code.** The W15 case (a confirmation must advance the counter), `Binds`, `ApprovedBy`, and `PasskeyUse` (a clone).
- **Witnesses.**
  - `TestOnboardingProof/confirm`, its remaining rows:
    - Counter: "counter replay", "counter behind", "counter reset to zero", and the counter accepts (stored/asserted
      pairs, including zero/zero).
    - The accessors on the accepted controls: `Binds` refuses another digest, challenge or expiry; `ApprovedBy` ==
      `"webauthn:mark-mac"`; mutating the returned credential ID does not change a second `PasskeyUse()`.
    - The 6 W-step assertion rows: no UV, no UP, another RP id, another origin, cross-origin, a registration.
    - The 4 precedence rows: shape before admission, format before assertion, admission before digest, approver
      before assertion.
  - `TestOnboardingProof/crosskind`:
    - A V4 operator assertion, an A3 mint or #854 allowance-grant (`world-approval/v1`) assertion and a V3 verb
      assertion over the same digest are each refused by `ConfirmOnboardingAction` as `assertion`
      (`ErrChallenge`).
    - An onboarding assertion is refused by `ConfirmOperatorAction` and by `ApproveByAssertion` (the mint judge;
      the allowance grant judges the same mint-shaped message).
  - `TestOnboardingProof/binding`: 20 single-field edits after signing, each refused as `assertion` (wrapping
    `ErrChallenge`). The fields: id, kind, store, the six service fields, policy, checkout, checkout chain,
    destination, destination id, target, profile root, profile toolchains, review, preset intent.
- **Mutants.**
  - P7 (W15 off): "counter replay".
  - P8 (`<=` → `<`): "counter replay".
  - P14 (`Binds` ignores the challenge): "Binds another challenge".
  - P15 (`PasskeyUse` returns the backing slice): "PasskeyUse hands out the proof's own credential ID" (survivor
    fix).
  - P16 (`ApprovedBy` without prefix): accessor row.
  - P20 (expiry + 1 stored): accessor/`Binds` row.
  - P18 (shape skipped): "precedence: shape before admission".
- **Controller legs.** As S2a6, with `named-s2a7`.

## S2a8 · Runner recheck

- **Files.** `onboarding_signed.go`, `onboarding_signed_test.go`, `semantic-laws.json` (+1: `CheckOnboardingAction`).
- **Code.** `OnboardingCheckInput`, `CheckOnboardingAction`, and the R2 case.
- **Witnesses.**
  - `TestOnboardingProof/recheck`: 6 rows (now at expiry, revoked since, a counter the confirmation never recorded,
    ssh format, another frozen action, an invalid frozen action) and a long-expiry accept. The recheck
    bounds expiry, not lifetime, matching V4 `TestOperatorRunnerRecheckBoundsExpiryNotLifetime`.
  - `TestOnboardingProof/silent`: the pure entry points write nothing (the existing `silent` helper, as
    `TestOperatorPureEntryPointsWriteNothing`).
- **Mutants.**
  - P11 (`>=` → `>`): "recheck now at expiry".
  - P12 (R2 off): "recheck a counter the confirmation never recorded".
  - P19 (shape skipped in Check): "recheck an invalid frozen action".
- **Controller legs.** The final S2a set:
  `named-s2a8 approval store verifygate lawratchet semantic-share verify_ail broker-guard context-roots pure-approval no-mint-judge no-exec-site v4-parity fmt vet vet-linux compile all`.
  The `all` leg is `go test ./...`, once, before push.

## Mutant run summary (planner, trial head `5bc119a`)

- **Driver** `$S/tools/mutants.py`, sha256 `d0e8cf5de3ebc2071153b6df836dd8510f2318a4d27a3377c959e9c8f0e25cc9`.
  - It runs on a fresh `git archive` copy at `$S/mut`, one mutant at a time, restoring the file each time.
  - Suites: `proof` = `go test -run '^TestOnboardingProof$' ./host/approval`; `laws` =
    `-run '^TestOnboardingDerivationLaws$' ./host/store`; `ail` = pinned `verify` + `test` from `design_docs/`.
  - Output: `$S/mutants2.out`, log `$S/mutants2.log`.
- **Control:** proof rc 0 (9 PASS, 0 FAIL); laws rc 0 ("28 sketch rows replayed"); ail rc 0 ("✓ VERIFIED
  onboardingActionRefusal"; test passed 56).
- **Result:** 78 mutants. **75 killed**, and 3 survived as planned:
  - N0 and N1 are null controls.
  - D5 is equivalent, with the composite kill control above.
- Run separately: **L6b** (killed by the probe) and **D5+D6** (killed by the unknown-key row).
- **Survivors in the first run, and their fixes** (re-run green):
  - E16: the 65-entry chain was all-zero inodes, so the inode check caught it first. Rows now use distinct inodes.
  - E27a: no row had the root exactly `..`. Added "the parent itself".
  - E31/E32: the name rows changed the name but not the target, so the target equality caught them first. Rows now
    keep the target consistent, and a 51-byte accepted control was added.
  - P15: there was no aliasing check. Added the `PasskeyUse` copy row.
  - P17: an unread field. The fields were removed.
  - P10 and P20 were accidental nulls in the first driver. P10 was removed; P20 was re-anchored to `expiry + 1`.
  - E12 was a build error. It was re-anchored to `n <= 99999`.

## Witnesses not reachable in S2a (who owns them)

O03 lists arms that need the store or HTTP. S2a proves the pure part, and each remaining arm is assigned:

- "Skip the counter advance in the confirmation CAS", "a duplicate confirmation returns the existing result",
  "split proof and counter into two transactions": **S2c** (`usePasskey` in the same transaction as the CAS, as
  `operator_cas.go:100` does).
- "Route onboarding confirmation through `authority.JudgeAssertion`": **S2c** `judge_onboarding`. The S2a runner's
  `no-mint-judge` leg already scans `host/authority/judge_onboarding.go` once it exists.
- "Let an onboarding assertion pass `POST /surface/allowances` `grant`": the pure judge arm is in S2a7 crosskind
  (`ApproveByAssertion`). The HTTP arm is **S2e**. Open row 303 records that the allowance grant judges a
  mint-shaped assertion without advancing the counter (`surface_allowances.go:444–453`). S2e must not depend on
  303 being fixed.
- "Skip the worker's rejudgement": the pure recheck is S2a8. The call site is S3, where the runner effect lands.
- UV, RP, origin and enrollment checks are the shared `assertionSteps` W1–W14 (`passkey_assert.go:60`). S2a7's
  W-step rows prove that onboarding routes through them. Mutating `assertionSteps` itself is killed by V4's
  existing `TestOperatorConfirmAuthenticity` as well.

## Existing assertions and migration ledger

- No existing test changes in S2a. `v4-parity` (20 approval + 6 store V4 tests: golden, message, strict JSON,
  `PasskeyUse` copy, recheck bounds, confirm proof/authenticity/counter/binding/expiry, derivation laws, lifecycle,
  claim) runs unchanged in every checkpoint. Base: 20 PASS + 34 PASS (store, with subtests). Trial: the same.
- No credentials migration in S2a. The v14 migration is S2b (outline below).

## Censuses that move or must stay green

| Census | Base value (positive control) | After S2a |
|---|---|---|
| `verify_ail.sh` `LEG1_MODULES` sketch / total | 18 / 44 | unchanged (append to `onboarding.ail`) |
| verifygate pins `module_manifest_gate_test.go:96` (46/44), `:221` (44 modules), `:231` (46), `:335` (44) | as listed | **unchanged**. The trial changes no verifygate file, and the whole verifygate leg is green on the trial (255 s). |
| `REQUIRED_VERIFIED` onboarding entry (:352) | {previewSizeOk, goPreviewRefusal} | + onboardingActionRefusal |
| Leg 2j exact names (:832) | 25 | 53 (base log "all 25"; trial log "all 53 onboarding sketch named tests pass") |
| world/ `EXACT_TOTAL_VERIFIED` / final line | "16 required identities verified, 42 named tests pass, 1195 se-tools" | unchanged (sketches never count; trial final line identical) |
| `semantic-laws.json` bindings / sources / unique bound laws / exemptions | 28 / 22 / 117 / 93 | 29 / 22 / 118 / 101 |
| lawratchet scope | `host/approval/*.go`, `host/store/operator_*.go`, … (no `host/store/onboarding_*`) | unchanged in S2a. S2b should add `host/store/onboarding_*.go` (outline). |
| `credentialsSchemaVersion` (`credentials.go:61`) | 13 | unchanged (S2b → 14) |
| `TestProductionContextRoots` (host/store) | 1 PASS | unchanged: S2a adds no store production code |
| broker subprocess census | 41 PASS | unchanged |
| `route_table_test.go` `/v1/` routes | 16 | unchanged (S2d adds `/surface/` routes only, which it does not count) |

## CI fan-out (`.github/workflows/ci.yml`)

| Job | Step that reads S2a | What it exercises |
|---|---|---|
| `ailang-verify` (:18) | `./scripts/verify_ail.sh` | REQUIRED_VERIFIED + Leg 2j (53 names). Legs 1–2 run the `releases/latest` ailang (:43, :69–76), not the pin. The planner checked the sketch with the PATH dev build `v1.0.0-134-g06a47fd44` too: `check` "No errors", 3 VERIFIED. The `releases/latest` binary itself is **UNMEASURED**; the controller should watch this job. |
| `go-verify` (:116) | `verify_go.sh` (`go build` + `go test ./...`) | `host/approval` (O03), `host/store` (O12), `host/verifygate`, `host/lawratchet` |
| `go-verify` | SSHSIG cross-check (:143–157, `go test ./host/approval/...` named) | unaffected; S2a adds no SSH path |
| `go-verify` | `test_semantic_share.sh` (:400), `semantic_share.sh --check && semantic_share.sh` (:404), `go test ./host/lawratchet/` (:408) | the new binding row and 8 exemptions |
| `go-race-verify` (:465) | `-race` over the same | pure code, no goroutines added |
| `go-real-binary` (:557) | named list | not touched |

No `.github/workflows` change: no census forces one.

## Run contract and fences

**Executor (lane-agnostic).**
- Resolved at run time. One run per checkpoint, each at most 30 minutes.
- **No git writes.** After each checkpoint it copies every file it created or modified, cumulatively, to
  `.snap/<checkpoint>/<repo path>`. The controller builds one commit per checkpoint.
- The trial at `$S/trial` (and `$S/trial-s2a.patch`) is a reference implementation. The executor may read it, but
  re-observes every gate and every mutant of its checkpoint itself, in a throwaway copy, against a green control.
- Load the AILANG reference before touching `.ail` (`$PIN prompt`). `$PIN` =
  `$HOME/.pinned-ailang/v1.0.0-rc.5/ailang`. The CLAUDE.md v0.64.1 sentence is stale (see False premises).

**Every Go command runs with:**

```sh
export PATH=/opt/homebrew/bin:$PATH PIN=$HOME/.pinned-ailang/v1.0.0-rc.5/ailang
export AILANG_BIN=$PIN WORLD_PKG_AILANG_BIN=$PIN WORLD_TOOL_AILANG_BIN=$PIN
export AILANG_STATE_DIR=$(mktemp -d) AILANG_CACHE_DIR=$(mktemp -d); unset GOFLAGS
onboarding_gate() {
  result="$(go test -count=1 -timeout 280s -json -run "^$1$" "$2")" || { printf '%s\n' "$result" >&2; return 1; }
  printf '%s\n' "$result" | jq -se --arg name "$1" 'any(.[]; .Action == "pass" and .Test == $name)'
}
```

**Common executor fence (every checkpoint).**
- `gofmt -l` on the touched `.go` files must print nothing. **Never gofmt `host/daemon/daemon.go`**: it is not
  gofmt-clean at base (24 diff lines), and S2a does not touch it.
- `go vet ./host/approval ./host/store`, and the same under `GOOS=linux`.
- `go test -count=1 -timeout 600s -run '^$' ./host/approval ./host/store ./host/lawratchet ./host/verifygate` is the
  test-compile fence. **`go build ./...` is not one.**
- `go test -count=1 -timeout 280s ./host/lawratchet` and `./scripts/semantic_share.sh --check`.
- `onboarding_gate TestOnboardingProof ./host/approval` (from S2a2) and
  `onboarding_gate TestOnboardingDerivationLaws ./host/store` (every checkpoint).
- The checkpoint's family subtests must appear as `--- PASS: TestOnboardingProof/<family>` in `-v` output:
  envelope (S2a2+), intent (S2a4+), decode (S2a5+), confirm (S2a6+), crosskind and binding (S2a7+), recheck and
  silent (S2a8). An absent family counts as a failure.

**Controller.**
- Remove `.snap/` before any whole-package leg. Census tests walk untracked copies.
- Run `$S/outside-s2.sh <tree> <legs…>` with the checkpoint's legs (above).
- Record `uptime` with every timing (the runner prints it).
- **Commit fence per checkpoint.** Record the actual incremental and cumulative numstat. A checkpoint over 250, or a
  cumulative total over 1,500, stops the sprint for a re-split.
- Known unrelated flakes, recorded by exact name and never fixed here:
  - `cmd/ailang-worldd` `TestFinishConfirmOnSurfaceDispatchesTheNamedDecision`,
    `TestOperatorFilesReconcile/publish_mint_drift`
  - `host/verifygate` `TestMissionConfigDefaultFlowIntegration` (row 289)
  - `host/broker`: the sandbox-start flake (row 297) and `TestExecProtectedCheckTimeout/reserve-after-before`
  - `host/daemon` `TestCommitInvocationReceiptIdentity`, `TestDaemonBindsExecLongAndShutsItDown` (row 266 flake
    instances recorded at iteration 527)
  - `cmd/world-publish` `TestAppsVerbSlowConfirmation`
  - `host/surfacepage` `TestDecidePageScript` and `scripts/marketingcheck` `TestMarketingSupervisorFakeDaemonCleanup/shell-hup`: new instances under load in the planner's `all` run, green alone on base and trial. Re-run an untouched-package red alone before attributing it.

**Runner** `$S/outside-s2.sh`:
- sha256 `738a7ded7e9884d11a6a1464ab9bb162c19cc425e4e8f129acbda4668797d8e5`.
- bash 3.2, `set -u`, no `rg`. `BASE_SHA` and `S` are on their own lines, and later fires **re-pin** both. It refuses
  an empty tree or empty leg list, a missing pin and a missing `bounded.py`.
- Each leg gets an isolated `AILANG_STATE_DIR`/`AILANG_CACHE_DIR`, runs under `bounded.py`, and writes
  `<leg>.log` under `$S/outside/<timestamp>-<pid>/`. It prints
  `LEG <name> rc=<n> pass=<n> fail=<n> secs=<n> for <sha> (load …)`.
- Named legs fail unless the named top-level test reports `--- PASS`.
- Legs:
  - named: `named-s2a1` … `named-s2a8` (s2a2–s2a8 run `TestOnboardingProof` plus a `-laws` sub-leg), `v4-parity`
    (+ `-store`)
  - whole packages: `approval` 600 s, `store` 1470, `authority` 900, `daemon` 1470, `cmdworldd` 1470, `verifygate`
    760, `lawratchet` 300, `boundary` 600, `all` 3000 (`go test -timeout 1450s ./...`)
  - single tests: `broker-guard`, `context-roots`
  - scripts: `verify_ail` (1200), `semantic-share`
  - static:
    - `fmt` (the S2 touched list, never `daemon.go`), `vet` and `vet-linux` (approval, store, authority, daemon,
      verifygate), `compile` (`go test -run '^$' ./...`)
    - `no-exec-site` (S2 production files; control `host/broker/exec_long.go`)
    - `pure-approval` (control `credentials_migrate.go`)
    - `no-mint-judge` (control `surface_allowances.go`)
- **Sentinels**, run on a modified copy `$S/sent`:
  - `time.Now` appended to `onboarding_signed.go` makes `pure-approval` rc 1.
  - A `// JudgeAssertion` line in `onboarding_law.go` makes `no-mint-judge` rc 1 ("references=1").
  - The Leg-2j sentinel (above) makes `verify_ail.sh` rc 1.

## Verification log (planner, first-party at `c23225ea`)

| Id | Command | Observed |
|---|---|---|
| B1 | `git rev-parse HEAD`; `git fetch origin dev && git rev-parse origin/dev` | `c23225ea23abe41b773727b18054292c92cb3cf5` both |
| B2 | `ls host/approval/onboarding* host/store/onboarding* host/authority/judge_onboarding*` (bash) | "No such file" ×3. `host/daemon/surface_onboarding.go` exists: row 269 Phase 1 read-only endpoints (#664/#665), not S2's file |
| B3 | `grep -n 'const credentialsSchemaVersion' host/store/credentials.go` | `61:const credentialsSchemaVersion = 13` (design V25 holds; S2b migrates to 14) |
| B4 | `grep -n 'version != 13' host/store/credentials_test.go` | `121: … version != 13 {` (the S2b version pin) |
| B5 | `grep -r 'DROP TABLE IF EXISTS narrow_children' --include='*_test.go' . \| wc -l`; same `-l` | 12 sites in 11 files (the S2b version-bump ripple; precedent `357c1940` v13) |
| B6 | `grep -n 'case pending >= 16' host/store/operator_actions.go` | `206:` inside `insertOperatorAction`. It counts `operator_actions` only, so a shared cap must edit it (S2b). |
| B7 | `grep -n 'func usePasskey' host/store/passkeys.go`; callers | `225:`; callers `key_decisions.go:124`, `mint_requests.go:371`, `operator_cas.go:100`, `verb_requests.go:287`; 0 in `allowances.go` (row 303) |
| B8 | `sed -n 1310,1316p host/daemon/daemon.go`; `grep -n 'operatorRoutes(mux)'` | allowance routes at `:1313–1314` (design §7 correct); the V4 family is a middleware wrapper `d.operatorRoutes(mux)` at `:1334`, `surface_operator.go:139` |
| B9 | `grep -n operatorActionIDPattern\|operatorPresetMax host/approval/operator_action.go` | `:46 ^oa-[0-9a-f]{32}$`; `:50 operatorPresetMax = 51`. S2a reuses both; the id namespace is shared with V4 (S2b note) |
| B10 | `grep -n onboarding.ail scripts/verify_ail.sh` | REQUIRED_VERIFIED `:352`; Leg 2j `:821–846`, rows `:832` `{"previewSizeOk": 5, "goPreviewRefusal": 20}` |
| B11 | `grep -n 'files != 46\|across 44\|got != 44' host/verifygate/module_manifest_gate_test.go` | `:96`, `:221`, `:231`, `:335`. S2a moves none of them. |
| B12 | python over `semantic-laws.json` (base / trial) | bindings 28/29, sources 22/22, unique bound laws 117/118, exemptions 93/101; ratchet scope has no `host/store/onboarding_*` |
| B13 | `gofmt -l host/daemon/daemon.go`; `gofmt -d … \| grep -c '^[-+][^-+]'` | listed; 24 lines (pre-existing drift, so S2 must not reformat it) |
| B14 | V4 analogue numstat (`git show --numstat`) | `d6ae2544` 530, `0b2a9b21` 243, `51a6e0e9` 531, `7281c090` 241, `1e088583` 497, `786f6743` 658, `e582b846` 401, `a8fa50de` 840, `e27c93ef` 1,226, `1aa6badc` 1,263 |
| B15 | `gh pr list --state open` | `[]` (no open PRs); `git log c23225ea..origin/dev` empty |
| B16 | `$PIN --version`; `grep '"gate-primary"' pins/ailang-releases.json` | `AILANG v1.0.0-rc.5`; gate-primary is rc.5 (CLAUDE.md's v0.64.1 line is stale) |
| B17 | `$PIN pkg search` ×5 (bounded) | "No packages found" ×5; control "core" → `sunholo/agui@0.2.2` |

### Base legs (pristine `git archive c23225ea` at `$S/base-tree`, commit `91698d6c`; run `$S/outside/20261213T151937-87705`; load 2.6 → 16)

| Leg | rc | Reading |
|---|---|---|
| compile | 0 | 53 s |
| vet / vet-linux | 0 / 0 | 3 s / 5 s |
| semantic-share | 0 | 3 s |
| lawratchet | 0 | 2 s |
| verify_ail | 0 | 53 s; "all 25 onboarding sketch named tests pass"; final line as in Censuses |
| broker-guard | 0 | 41 PASS, 9 s |
| context-roots | 0 | 1 PASS |
| v4-parity / v4-parity-store | 0 / 0 | 20 PASS / 34 PASS |
| approval (whole) | 0 | 1 s |
| store (whole) | 0 | 27 s |
| verifygate (whole) | 0 | 472 s |
| named-s2a1 / named-s2a2 / named-s2a2-laws | 3 | **expected**: the tests do not exist at base (instrument check: a missing named test cannot read green) |
| pure-approval, no-exec-site, no-mint-judge | 0 | vacuous at base (no onboarding files) |
| fmt | 0 | re-run after the touched list dropped `daemon.go` (`…/20261213T154401-59903`): `gofmt -l` over `credentials.go`, `credentials_test.go` → empty. The first base run's fmt rc 1 was `daemon.go`'s pre-existing drift. |

### Trial legs (`$S/trial` head `5bc119a`; run `$S/outside/20261213T154401-59902`; load 7–14)

| Leg | rc | Reading |
|---|---|---|
| fmt | 0 | 8 touched files, `gofmt -l` empty |
| pure-approval | 1 → **0** | The first run was red on the **control** (the old control files import no `"os"`). The control was fixed to `credentials_migrate.go` and re-run: 0 effectful, control 1 (`…/20261213T155101-86356`). Base re-run rc 0. |
| no-exec-site / no-mint-judge | 0 / 0 | 0 sites; controls ≥ 1 |
| named-s2a1 | 0 | 1 PASS, 4 s ("28 sketch rows replayed") |
| named-s2a8 / -laws | 0 / 0 | 9 PASS (top + 8 families) / 1 PASS |
| v4-parity / -store | 0 / 0 | 20 / 34 PASS (unchanged from base) |
| lawratchet | 0 | 2 s |
| semantic-share | 0 | 3 s |
| vet / vet-linux | 0 / 0 | 4 s / 5 s |
| compile | 0 | 34 s |
| verify_ail | 0 | 61 s; "all 53 onboarding sketch named tests pass"; final line unchanged |
| broker-guard / context-roots | 0 / 0 | 41 / 1 PASS |
| approval / store (whole) | 0 / 0 | 0.8 s / 17.4 s |
| verifygate (whole) | 0 | 255 s |
| all (`go test ./...`) | 1 | 524 s, load 3.4–10.7: 50 `ok`, 2 FAIL in packages S2a does not touch. `host/surfacepage` `TestDecidePageScript` (node harness: 'loading' ≠ 'decided') and `scripts/marketingcheck` `TestMarketingSupervisorFakeDaemonCleanup/shell-hup` (cleanup bound 29.8 s). Each **passes alone**: surfacepage 2/2 on the trial and 2/2 on the base tree, marketingcheck 1/1 on the trial. These are load flakes, not S2a (`$S/outside/20261213T155438-90485`). |

### Scratch AILANG evidence (pinned `AILANG v1.0.0-rc.5`, from the trial's `design_docs/`, isolated state)

- `check sketches/onboarding.ail`: "✓ No errors found!"
- `verify`: "✓ VERIFIED goPreviewRefusal", "✓ VERIFIED onboardingActionRefusal", "✓ VERIFIED previewSizeOk",
  "3 exported functions: 3 verified".
- `test`: "56 tests: 56 passed, 0 failed, 0 skipped". These are 53 named rows plus contract properties.
- `ai-check -timeout 5s`: rc 0, `check.passed true`, `verify.outcome verified`, `obligations 3`, `verified 3`,
  `counterexample 0`, `errors 0`.
- PATH ailang (dev `v1.0.0-134-g06a47fd44`, a CI-latest stand-in): `check` "No errors"; `verify` 3 VERIFIED.
- Kernel `world/` lines: 0.

## Collision surface

| File | S2 sub-sprint | Other open work | Risk |
|---|---|---|---|
| `design_docs/sketches/onboarding.ail` | S2a1 (append), S2b (append `onboardingTransitionAllowed`) | none open (S1 done) | none |
| `scripts/verify_ail.sh` :352, :821–846 | S2a1, S2b | Any row adding a sketch leg. 17 commits touched it since `90c7b40a` (S1 B7). | Low: one-line edits; rebase by hand |
| `design_docs/semantic-laws.json` | S2a1–S2a8 (+ S2b+) | every law-adding row | Low: append-only rows; keep exemptions sorted after `decision_signed` |
| `host/approval/onboarding_*.go` | S2a | none | none (new files) |
| `host/store/credentials.go` `:61`, `:94–119`, `:418`, `:433–468`, `:490` | S2b | any row adding a credentials migration (rows 303/305 do not, today) | Medium: **rebase-and-renumber** rule (design §2.2.2) |
| `host/store/operator_actions.go:206` | S2b (shared cap) | V4 operator rows | Medium |
| `host/daemon/daemon.go` routes `:1313–1334` | S2d | row 303 (allowances), row 307 (preview edge hygiene) | Medium; never gofmt the file |
| `host/daemon/surface_allowances.go:444–453` | S2e (read-only cross-kind arm) | **row 303** | S2e must not assume 303's fix |
| `apps/world-assistant/*`, README, QUICKSTART | none in S2a | **row 273 S2h**, pending after D-WORLD-148 | none for S2a. S2d/S2e QUICKSTART text must rebase over 273 S2h if it lands first |
| `cmd/ailang-worldd/profile_init*.go`, `profile_preview*.go` | none in S2 | **row 305** (`profile init` Go env pins), **row 307** | none for S2 |

## Premises found false (planner)

1. **S1 plan, "S2 outline": "Estimate 2,000–2,600 changed lines, which is 8–11 checkpoints."** The codec+proof alone
   measured 1,350 (1,383 split). The V4 ratio, trial ÷ analogue = 1,350 ÷ 1,304 = 1.04 (~1.06 with split overhead),
   puts all of S2 at about **5,300**. This is the design's own cut condition, so S2 splits into S2a–S2e, each with
   its own cap.
2. **Design §7, "`host/daemon/daemon.go:1313–1314` (allowance routes) — route table where `/surface/onboarding-actions`
   registers"**: only half true. `:1313–1314` are the allowance routes as stated. But the V4 family the onboarding
   family "shares guards" with registers through a middleware wrapper, `d.operatorRoutes(mux)` at `:1334`. Either
   site works with Go 1.22 method patterns. S2d decides and records which. **Not** a design change.
3. **`host/lawratchet` "a bound drift test names the function" is satisfied by a comment.** This was demonstrated
   in the trial (Plan decision 7). S2a writes exemptions instead of relying on it. The weakness goes to row 307
   hygiene as a finding; it is not fixed here.
4. **CLAUDE.md "Pinned binary … v0.64.1"** is stale. `pins/ailang-releases.json` gate-primary is v1.0.0-rc.5 (B16).
   This was already known (S1 B16); it is not S2's job.
5. **The planner's own first `pure-approval` control** (`approvaltest/passkey.go` + `credentials.go` importing `"os"`)
   was false: both import 0. It read green at base only because the leg exits early with no files. It is fixed
   and sentinel-checked.
6. **The design's "Expiry is whole Unix seconds, strictly after now"** holds through `Admit` (`admit.go:44`), and
   "at most 600 s after issuance" through the lifetime check. Both are true and witnessed. Listed here because the
   S1 outline phrased the lifetime as V4's, and V4's `TestOperatorConfirmExpiry` bounds a different quantity
   (recheck expiry). S2a keeps both: lifetime at confirm, expiry at recheck.

## S2b–S2e outline (sized by extrapolation; each planned separately)

**Method.** Each V4 analogue commit is scaled by 1.06 (trial ÷ analogue ratio plus split overhead), then rounded up
for onboarding-only extras. These are **extrapolations, not trials**. Each sub-sprint's planner re-measures on its
own base and scratch-trials its first checkpoint.

- **S2b · store, migration and transition law** (~1,230; cap ~1,400). **Planned iteration 538:**
  [`w-ui-profile-propose-and-presets-s2b-sprint-plan.md`](w-ui-profile-propose-and-presets-s2b-sprint-plan.md) (S2b1–S2b8,
  1,348 of 1,400; S2b1 trialled at 162). The outline below is superseded by it. Analogues: `7281c090` (schema 10, 241),
  `1e088583` (admission/dedupe/cap/expiry, 497), `a8fa50de` (lifecycle law, 840 → partly reused).
  - Credentials migration **14**. Re-measure `credentialsSchemaVersion` on S2b's base, and **rebase and renumber**
    if another migration lands first (design §2.2.2).
    - The upgrade chain is at `credentials.go:433–468`, the fresh-store concatenation at `:490`, the "newer than
      this binary" refusal at `:418`, and the `credentialsTables(version)` switch at `:94–119`.
    - Ripple: the `credentials_test.go:121` version pin, and 12 `DROP TABLE IF EXISTS narrow_children` sites in 11
      test files (B5), which need the new tables dropped too. Precedent: `357c1940`.
  - Sibling tables for drafts, actions and effect receipts, with the 64 KiB artifact as immutable bytes.
  - Admission, dedupe (the same id with the same input links; with changed input it conflicts), at most one active
    action per target index, 10-minute inert expiry, and the **shared** pending cap of 16. That edits
    `operator_actions.go:206`, so both tables count. Decide whether ids are disjoint across the two tables, since
    they share the `oa-` namespace (B9).
  - `onboardingTransitionAllowed` appended to `onboarding.ail`, with an exhaustive SQL/CAS drift test
    (`TestOnboardingDerivationLaws` grows, or a second binding row).
  - Add `host/store/onboarding_*.go` to the lawratchet scope.
  - Watch `TestProductionContextRoots`: a new `context.Background()`/`WithoutCancel()` in `host/store` reds its
    exact census.
- **S2c · confirmation CAS, claim, judge** (~1,030; cap ~1,150). **Planned iteration 553:**
  [`w-ui-profile-propose-and-presets-s2c-sprint-plan.md`](w-ui-profile-propose-and-presets-s2c-sprint-plan.md) (S2c1–S2c6,
  1,105 of 1,150, then S2c′ · S2c7–S2c9, 568 of 1,000). Analogues: `786f6743` (confirm/claim CAS, 658) and
  `e582b846` (authority judges, 401).
  - The requested → confirmed CAS and `usePasskey` in **one transaction**, as `operator_cas.go:100` does.
  - A replay returns the existing status with no second counter advance and no second claim.
  - The runner claim by owner and generation.
  - `host/authority/judge_onboarding.go` (never `JudgeAssertion`; the `no-mint-judge` leg covers it).
  - O04 `TestOnboardingClaim`.
  - Never hold one store budget across an attended typed confirmation.
- **S2d · draft and read routes** (~860; cap ~1,000). **Planned iteration 569:**
  [`w-ui-profile-propose-and-presets-s2d-sprint-plan.md`](w-ui-profile-propose-and-presets-s2d-sprint-plan.md) (S2d1–S2d4,
  698 of 1,000, then S2d′ · S2d5–S2d6, 289 of 1,000; S2d1 trialled at 176). Analogue: `e27c93ef` (surface requests,
  1,226, of which about half is V4-only episode argv).
  - A guarded `POST /surface/onboarding-actions` with V4 Host/Origin/fetch/media/size/strict-JSON guards, and the
    card and status GETs by opaque id.
  - A **production-off switch** until S3/S5 (design §6).
  - O02 `TestOnboardingRequest`.
  - New file `host/daemon/surface_onboarding_actions.go`. The runner's `fmt`/`no-exec-site`/`no-mint-judge` already
    list it.
- **S2e · confirm route** (~820; cap ~950). Analogue: `1aa6badc` (confirm route, 1,263, V4 extras removed).
  **Planned iteration 579:** [S2e sprint plan](w-ui-profile-propose-and-presets-s2e-sprint-plan.md) (S2e1–S2e4, 606 of 950, then S2e′ · S2e5–S2e8, 666 of 950; S2e1 trialled at 85 on a PATCHED-RIG).
  - The confirm POST.
  - The HTTP cross-kind arms: an onboarding assertion refused by `POST /surface/allowances` `grant` and by the start
    and finish proofs. A V4, mint or allowance assertion refused by the onboarding confirm route.
  - Inert-fixture end-to-end through the routes.

S2 total ≈ 1,383 + 1,230 + 1,030 + 860 + 820 ≈ **5,320**.

## Judge r1 findings and amendments E1–E6 (controller, iteration 528)

The judge was Agent `sonnet` in its own slot at `1a203e28`. It scored the plan **PASS 78** with one blocking
finding (B1). Its premises table re-measured 17 rows, and all 17 matched. Its logs are under
`~/.ailang/state/world-iter528/judge-scratch/`. The amendments below use the judge's proposed text. The controller
reproduced B1 first-party before writing them.

**B1 reproduction (controller).** Scratch copy of the trial at `~/.ailang/state/world-iter528/ctl-scratch/T`, run
from `design_docs/` with pinned `v1.0.0-rc.5`. The control reads `3 exported functions: 3 verified`. With the
schema conjunct rewritten to `(schemaOk || result == "schema" || true)`, the reading is unchanged:
`3 exported functions: 3 verified`, and `go test -run '^TestOnboardingDerivationLaws$' ./host/store` is `ok`. The
file was restored and is byte-identical (`cmp`). The judge's T2–T5 (`|| true` on the conflict, identity,
shape-class and proof-class conjuncts) survive the same way (`judge-scratch/mine-T.out`). Z3 proves a weaker
contract just as happily, and the ensures-names probe only checks that names are present.

**E1 (binds S2a1; B1 + N0). S2a1 splits into S2a1a and S2a1b. They land as two commits in one PR and one merge.**
S2a1 was 211 lines. Adding B1's probe and N0's ten rows takes it to about 235, over the plan's own 225 trigger.
- **S2a1a** is the trial's S2a1 unchanged: 211 lines. It never lands on `dev` without S2a1b.
- **S2a1b** (about 30 lines):
  - **(a) Ensures golden.** `TestOnboardingDerivationLaws` strips comment lines and collapses whitespace in the
    `ensures { … }` text of `onboardingActionRefusal`. It compares the sha256 of the result with a pinned constant,
    so any edit to the contract needs a deliberate constant update in the same diff. It also fails on any
    standalone `true` token in the ensures code lines (the unmutated text has 0), and asserts exactly 6 top-level
    conjuncts.
  - **(b) Ten adjacent-pair precedence rows** in the sketch, one per pair the judge found unwitnessed:
    strings/id, id/kind, kind/binding, binding/paths, artifact/intent, intent/review, review/size,
    digest/lifetime, lifetime/approver, assertion/counter. Each row breaks exactly the two named facts and
    expects the earlier class.
  - **(c) Counts move.** `minRows` goes from 28 to **38**, and Leg 2j `rows` from 28 to **38** (exact names
    25 + 38 = **63**). The L7 row and the Leg 2j sentinel use the new numbers.
  - **(d) Mutants.** T1–T5 are killed by (a). The ten adjacent swaps in both the Go mirror (GS) and the sketch
    body (KS) are killed by (b). L6b now has two independent killers. Record the kill control: proof 9 PASS,
    laws 1 PASS, `verify` 3/3, `test` 66/66 once the rows land.
- If S2a1b measures over 60 lines, stop and report. It must not absorb S2a2 work.

**E2 (binds S2a4; N1). S2a4 is cut into S2a4a and S2a4b before it starts, not "if it reaches 225".** The three rows
below add about 6–8 lines to 218, which takes it to 224–226.
- **S2a4a** covers binding, paths and artifact plus their envelope rows (~95), plus the row "destination `/`
  refuses `paths`", which kills X1.
- **S2a4b** covers the intent rules plus the intent family and survivor rows (~123). It adds two rows:
  - "untagged toolchain that sorts above its predecessor (for example `zz-go1.26.6`)" refuses on the tag check,
    which kills X13;
  - "decode at exactly 131,072 canonical bytes is accepted" kills X17. If the decode machinery is not yet
    present at S2a4b, this row moves to S2a5 instead.
- The judge confirmed in its `T3` tree that all three rows kill their mutants.

**E3 (binds the runner for every S2a fire; N3). Named legs assert the family subtests due at each checkpoint, not
only the top-level `TestOnboardingProof`.** The next fire's re-pinned `outside-s2.sh` makes `gate` for
`named-s2aN` also require `^    --- PASS: TestOnboardingProof/<family>` for every family due by N:
- envelope from S2a2;
- intent from S2a4b;
- decode from S2a5;
- confirm from S2a6;
- crosskind and binding from S2a7;
- recheck and silent at S2a8.

Run it once on the trial (rc 0) and once on the base tree (rc 3) before the first use. Record both readings.

**E4 (binds S2a3 and the `pure-approval` leg; N2).**
- **(a)** The S2a3 strings check gains a control-character refusal (any rune below 0x20, and 0x7F) with its own row, or the prose says "NUL and invalid UTF-8" only. The executor picks one and records
  it. Adding the check is preferred, because review text is shown to an operator.
- **(b)** `pure-approval`'s effectful-import grep adds `"math/rand/v2"` and `context.`. Re-run its sentinel.

**E5 (sizing).** S2a's estimate moves from 1,383 to about 1,426 (+~35 S2a1b, +~8 S2a4). The sprint cap stays
**1,500**. The margin is now 74 lines (4.9%). A further overrun is a stop-and-report, and the controller re-cuts.

**E6 (non-blocking, filed rather than planned).**
- **N4:** `host/approval`'s `gitRef`, `gitOID`, `gitRemote` and `agentModel` regexes duplicate the preset
  decoder's and have no drift test. This joins row 307's hygiene list. `PRESET_ID` matches V4.
- **N5:** CLAUDE.md's stale `v0.64.1` pin sentence is a fleet/attended fix. It is not edited in a product sprint.

## Executor notes

- Build S2a strictly in checkpoint order. Each checkpoint must compile **and** pass with only its own and earlier
  code: regex vars and types may land early, functions may not be called before they exist.
- `onboardingJudgement` must keep every check independent. A short-circuiting validator would pass most rows but
  would make the precedence rows depend on Go order rather than the law. Mutants P18/P19 and the precedence rows
  guard this.
- The string-leaf walk must dereference the intent pointers explicitly. The existing `stringLeaves` helper does not
  descend through pointers (rows "NUL in the profile/preset intent", mutants E6/E7).
- Row hygiene that the survivors taught: a refusal row must break **exactly one** fact.
  - An all-zero 65-entry chain hits the inode check first.
  - A changed preset name without the matching target hits target equality first.
  - Build every row from a valid fixture, and change only what the row names.
- Use `errors.As(err, *approval.OnboardingRefusalError)` and assert `.Class` on every refusal row. Asserting only
  `err != nil` would let a misclassified refusal pass.
- Do not reuse `JudgeAssertion`, `ApproveByAssertion`, `MessageHash`, `SignedMessage`, `OperatorActionMessage(Hash)`
  or `ConfirmOperatorAction` in any onboarding production file. The tests call them only to prove cross-kind
  refusal.
- Exemptions land in the same checkpoint as their function. The ratchet fails a stale exemption and an unexempted
  function alike.
- Runner `$S/outside-s2.sh`, sha256 `738a7ded7e9884d11a6a1464ab9bb162c19cc425e4e8f129acbda4668797d8e5`. Later fires re-pin `BASE_SHA` and `S` and record the new hash.
- Scratch artefacts:
  - `$S/trial`, `$S/trial-s2a.patch`
  - `$S/tools/mutants.py`, `$S/mutants2.out`, `$S/mutants2.log`
  - `$S/tools/attribute.py`
  - `$S/sentinel-2j.log`, `$S/sentinel-2j-control.log`
  - `$S/trial-proof-v.log`
  - `$S/base-legs.out`, `$S/trial-legs.out`
  - `$S/bounded.py`, sha256 `63656c4d030d3cf61d80e2eef4e9c46f78ccfe2f61cbaf823354c79b19654d70`

## S2a1 execution findings and amendments E7–E8 (controller, iteration 529)

S2a1a + S2a1b were built by the executor `claude:claude-sonnet-5-5` and judged twice by Agent `opus`, each in
its own slot. Round 1 (at `672b3183`) scored PASS 86 with two blocking findings, both reproduced by the
controller:
- **B1.** The E1 golden hashed only the `ensures`. A `requires { false }` line, `requires { schemaOk }` or a
  widened class helper (`|| c == "format"`) still verified 3/3, passed every row and passed
  `TestOnboardingDerivationLaws`. A weaker contract is still a true contract, so the window has to cover
  everything that gives the `ensures` its meaning.
- **B2.** E1's ten pairs missed approver/assertion; that swap survived in the Go table and the sketch body.

Round 2 (executor fix in the judge's text, `769b3ff0`): the golden covers both class helpers, the signature,
any `requires` and the `ensures` (`contractGolden` `b224ba3a…`); an eleventh row (approver/assertion);
`minRows`/Leg 2j **39** (64 names); a duplicate-row check (round-1 nit N2). S2a1b = 58 lines (cap 60). The
round-2 judge scored **PASS 94**, 0 blocking; all 342 pairwise precedence swaps (171 Go, 171 sketch) are killed.
Landed S2a1 total: 269 lines (211 + 58) of the 1,500 cap.

**E7 (binds S2a2; round-2 NB-1 and NB-2).**
- **(a)** The kind check has one invalid-kind witness (`profile-activate`; the only `""` row has schema false).
  `kindOK := f.Kind != "profile-activate"` and `… || f.Kind == ""` survive every instrument (judge NA5/NA6;
  controller reproduced NA5). S2a2 appends the judge's measured row
  `((true, true, true, "", true, true, true, true, true, false, true, true, true, true, true, true, true, true, true), "kind")`
  and a second invalid-kind row with a valid-kind prefix (e.g. `"preset"`), each expecting `"kind"`; `minRows`
  and Leg 2j go 39 → **41** (66 names); `contractGolden` is unchanged (rows sit after the window). The two new
  rows must kill NA5, NA6 and the leading-prefix variant.
- **(b)** `strings.Fields` collapses whitespace inside string literals, and the comment stripper drops `--`
  lines inside a multi-line string. No literal in the window contains whitespace today (31 measured). S2a2 adds
  one assertion: the test fails if any string literal inside the contract window contains whitespace.

**E8 (non-blocking, filed rather than planned).**
- Round-1 N1 (pre-existing in S2a1a, still open at round 2): Go-only mutants that depend on the action kind
  (`{f.ConflictFree || f.Kind == OnboardingPresetCreate, "conflict"}`, same for approver and review) survive.
  Fix when S2a7 lands, or under row 307: replay each valid-kind row with the other valid kind, expecting the
  same class.
- Round-1 N3 (forward note for S2a6): Plan decision 6 lists the Confirm judge's steps as admission → digest →
  lifetime → format, while the law puts format first. Confirm must set facts and let
  `OnboardingActionRefusal` pick the class (Plan decision 2); the S2a6 directive repeats this.
- Pinned `verify` cannot see any adjacent-pair swap in the sketch body (executor KS1–KS10, judge sweep): the
  rows, through pinned `test` and Leg 2j, are the only killers. Every later sketch law in S2 needs the same
  adjacent-pair row discipline, not just a Z3 contract.

## S2a2 execution findings and amendment E9 (controller, iteration 530)

S2a2 + E7 was built by the executor `claude:claude-sonnet-5-5` in one run (193 s) and judged once by Agent `opus` in
its own slot at `c670561d`: **PASS 92, 0 blocking**. The controller's directive added one witness the plan did not
name: a golden for the preset-create fixture's canonical bytes, because the plan's single profile golden left every
preset-intent tag unwitnessed (judge: 40 of 40 tag renames killed with it). Landed S2a2: 173 lines (cap 250). S2a total
after S2a2: 442 of 1,500.

**E9 (non-blocking findings, each bound to a later checkpoint).**
- **(a) NB-1 → S2a3.** Five preset fields can legitimately be zero in a valid preset (`se_tools`, `profile`,
  `profile_sha`, `health_started_at`, `health_build`), and the preset fixture sets all five, so `omitempty` added to any
  of them survives (judge: 37 of 38 non-pointer tags; only `model`, empty in the fixture, is witnessed). The controller
  reproduced it: `se_tools,omitempty` → `TestOnboardingProof` ok; positive control `model,omitempty` → FAIL
  `canonical bytes (preset-create):`. S2a3 adds a third golden: a valid preset with `SeTools:false`, empty
  `Profile`/`ProfileSHA`/`HealthBuild` and `HealthStartedAt:0` (≈6 lines), and states that the omitempty mutant on each
  of the five is killed.
- **(b) NB-2 → S2a4b (intent family) or row 307.** The Go mirror's kind check is held only by rows. Four Go-only
  variants survive the E7 rows: valid kind as a prefix of the input (`profile-propose-x`), `EqualFold`
  (`Preset-Create`), a non-empty prefix of `profile-propose` (`profile`), and `TrimSpace` (a space-padded kind).
  The sketch's Z3 contract pins the kind set exactly, so this is a Go-mirror witness gap only. Add one row per
  variant (kind expects `"kind"`), with `minRows`/Leg 2j moving by the rows added.
- **(c) NB-3 → S2a3.** The E7(b) literal-whitespace check mis-pairs on escaped quotes (`"[^"]*"`) and misses vertical
  tab, form feed, NBSP and U+0085 (`ContainsAny(" \t\r\n")`), all of which `strings.Fields` collapses. Exploiting
  it needs a same-diff golden update, which review would see. Fix: an escape-aware literal regex
  (`"(?:[^"\\]|\\.)*"`) and a `unicode.IsSpace` rune check (≈2 lines).
- **(d) NB-4 (honesty, minor; no action).** The executor's report labelled `&& kind != "preset" && kind != ""` as a
  "prefix" mutant in the sketch body; it enumerates the two tested values and is killed by construction. The judge's
  own true `startsWith` mutant is also killed, so the conclusion stands. Directives should ask for the mutant's exact
  text alongside its label.

## S2a3 execution findings and amendment E10 (controller, iteration 531)

S2a3 + E4(a) + E9(a) + E9(c) was built by the executor `claude:claude-sonnet-5-5` in one run (269 s) and judged once by
`pi:openrouter/minimax/minimax-m3` in its own slot at `b0f8a888`: **PASS 98, 0 blocking**. Landed S2a3: 194 lines (cap 250).
S2a total after S2a3: 636 of 1,500.

**E4(a) as built (controller decision, judge-reviewed).** Every string leaf refuses C0 controls (below 0x20) and DEL as
`strings`; only `review` may hold LF. Evidence for the exemption: the V4 sibling builds its review text with a line feed
(`host/store/operator_finish_review.go:53`), and design §2.2 carries "the exact rendered review text", so a blanket refusal
would refuse the multi-line review S2c's runner freezes. CR, TAB and ESC stay refused in review. Rows pin both sides of
the scope ("LF in the profile intent", "LF in a service field" refused; "LF in review is accepted"). C1 controls, U+2028 and
bidi overrides are out of scope (judge note); add them only if a later surface renders review text as markup.

**E9(c) sentinels, re-run by the controller through the real drift test** (`ctl-scratch/sentinel.sh`): a vertical tab, an
NBSP and an escaped quote followed by a space in a contract-window literal each fail `TestOnboardingDerivationLaws` with
`literal-whitespace check failed` naming the right literal. Against the base test the first two produce no such message and
the third produces 30 messages on mis-paired fragments. The judge had checked these with a standalone program only.

**E10 (binds S2a4a).**
- **(a) P18 becomes killable at S2a4a, and S2a4a must kill it.** P18 (return from `shape` after the first failing check) and
  P19 (reverse the Go check order) both survive at S2a3. That is equivalent there: the Go order (schema, strings, id, intent,
  review, size) is a subsequence of the law order, and with no early return the order is unobservable. Once S2a4a adds the
  binding, paths and artifact checks, the law puts them before intent. The S2a4a directive must name P18 and require a
  precedence row in which a binding, paths or artifact failure and an intent failure co-occur and the earlier law class wins
  even when the Go check for it runs later.
- **(b)** The combined P18+P19 mutant that moves schema last is killed by "precedence: schema before kind and review"
  (executor and judge M15c). The judge's schema-first variant (M15b) survives for the same reason as P18 alone. No action.

## S2a4a execution findings and amendment E11 (controller, iteration 532)

S2a4a + E2's destination-root row + E10(a) was built by the executor `claude:claude-sonnet-5-5` in one run (141 s) and judged
once by `pi:openrouter/minimax/minimax-m3` in its own slot at `d09908e0`: **PASS 97, 0 blocking**. Landed S2a4a: 111 lines
(cap 250). S2a total after S2a4a: 747 of 1,500.

**E10(a) as built.** The binding, paths and artifact checks run after the intent check in `shape`, while the law puts them
before intent; the comment says so. The rows "precedence: binding / paths / artifact before intent" each kill P18 (a return
after the first failing check): `profile-propose precedence: binding before intent: class "intent", want "binding"`
(executor, judge, and the controller's own scratch copy). P19 (reverse the Go blocks) stays equivalent, because every check
records into its own class and the law picks the class; the rows assert the class, never the message.

**Judge survivors, reproduced by the controller** (`ctl-scratch/repro.sh`; each mutant against `TestOnboardingProof` in a copy
of `d09908e0`, control rc 0, every mutant rc 0, file restored by `cmp`). Each is a witness gap, not a wrong refusal: the shipped
code is right and no row pins it.
- `launchdLabel` widened to `[A-Za-z0-9-]` survives: no row sets an upper-case label.
- `launchdDomain` widened to `(gui|user|system)` survives: the "system domain" row uses a bare `system`, which fails either way.
- `onboardingTarget`'s `{0,254}` widened to `*` survives. The judge called this equivalent because the 128 KiB cap "dominates";
  that is wrong, since a 300-byte target is far below the cap and is then accepted.
- The chain lower bound `< 1` moved to `< 2` survives: no row accepts a one-entry chain.

The judge's proposed fix for the label ("upper-case label is accepted", class `""`) would have pinned the mutant's behaviour.
The rows below use the shipped behaviour instead.

**E11 (binds S2a4b; ≈8 lines, envelope family).**
- **(a)** "upper-case label" (`Dev.Ailang.World`) → `binding`; kills the label case widening.
- **(b)** "system domain with a uid" (`system/0`) → `binding`; kills the domain widening. Keep the bare `system` row.
- **(c)** "a 256-byte target" (a valid grammar target of 256 bytes ending `.proposed.json`) → `paths`, and the accepted control
  "a 255-byte target" → `""`; kills `{0,254}` → `*` and an off-by-one on the bound. Both rows set the profile intent's
  `project` to the target without `.proposed.json`, so S2a4b's project-names-target rule stays satisfied and each row breaks
  one fact.
- **(d)** the accepted control "1 chain identity is accepted" → `""`; kills `< 1` → `< 2`.
- The S2a4b directive names these four mutants and requires each killed by its row.

## S2a4b execution findings and amendment E13 (controller, iteration 533)

S2a4b + E2's X13 row + E9(b) + E11 + E12 was built by the executor `claude:claude-sonnet-5-5` in one run (253 s) and judged
once by `pi:openrouter/minimax/minimax-m3` in its own slot at `460ae25d`: **PASS 96, 0 blocking**. Landed S2a4b: 137 lines
(cap 250). S2a total after S2a4b: 884 of 1,500. E2's decode row (X17) moves to S2a5, as E2 provides: the decode machinery
lands there.

**E12 (controller, pre-run): a correction of E11(c).** E11(c) asked for "a 255-byte target → `""`". It cannot be accepted
once the intent rules land, because `episodePattern` caps a profile project at 64 bytes (`host/approval/request.go:93`) and a
preset name at 51. The rows as built are "a 256-byte target" → `paths` and "a 255-byte target passes paths" → `intent`. They
kill `{0,254}` → `*`, → `{0,255}` and → `{0,253}`; the controller reproduced all three.

**As built.**
- `shape` dispatches to the carried intent through a `switch` (profile first). The executor measured two `if`s as weaker:
  with them, "both intents" alone no longer kills E23. The judge confirmed this (its F4). E23 is still killed by "no intent"
  in either form.
- E9(b)'s four kind rows are `Validate` rows in `obEnvelope`, not sketch rows, so `minRows` and Leg 2j stay at 66. The
  controller re-ran all four `kindOK` variants through the real test, each killed by its named row.
  - A first controller attempt reported four kills that were compile errors: the scratch `strings` import was skipped
    because the file already contains the text `"strings"` as a class name.
  - Read the failing line, not the rc.

**Judge survivors, reproduced by the controller** (`ctl-scratch/copy`, each mutant through `TestOnboardingProof`, control
rc 0, file restored by `cmp`):
- `gitRef` without `-` in its class survives. No row uses a dashed base. The shipped code ACCEPTS `feature/x-y`.
- `gitRemote` `{1,64}` → `+` survives. No row sets a remote over 64 bytes.
- The judge's third, `agentModel` without `-`, is **killed**. The accepted control's model is `claude-opus-5-5`, and its
  line `:284` fails under the mutant. The judge named the wrong killing row.

The judge proposed "base with a dash" → `intent` and "model with a dash" → `intent`. Each would assert the mutant's
behaviour. The rows below use the shipped behaviour instead.

**E13 (binds S2a5; ≈4 lines, intent family).**
- **(a)** Accepted control "a dashed base" (`Base = "feature/x-y"`) → `""`. It kills the `gitRef` dash removal.
- **(b)** "a 65-byte remote" → `intent`, with the accepted control "a 64-byte remote" → `""`. Together they kill
  `{1,64}` → `+` and an off-by-one on the bound.
- The S2a5 directive names both mutants and requires each to be killed by its row.

## S2a5 execution findings and amendment E14 (controller, iteration 534)

S2a5 + E2's X17 row + E13 was built by the executor `claude:claude-sonnet-5-5` in one run (267 s) and judged once by Agent
`opus` (fresh context, resolver `reroute opus generator-equals-judge`; openrouter was over ration this fire) in its own slot
at `b39bada7`: **PASS 92, 0 blocking**. Landed S2a5: 175 lines (cap 250). S2a total after S2a5: 1,059 of 1,500.

**As built.** Production code is the trial's `db022f5` without `OnboardingActionLifetime` and its `time` import (S2a6 owns the
lifetime). One controller addition beyond the plan: a LITERAL hex golden for the 99-byte message (digest `0x11`×32, challenge
`0x22`×32), because the trial's message check rebuilt its expected bytes with the same `append` construction as production.
With the rebuild and distinctness checks disabled, the golden alone kills D8 (operator prefix), D9 (digest/challenge order),
a dropped NUL and a little-endian expiry (judge). D5 alone is equivalent as the plan says; D5+D6 is killed by "an unknown key".

**Judge survivors, reproduced by the controller** (`ctl-scratch/repro.sh` on a copy of `b39bada7`: control rc 0; X17 killed at
`:382` as the positive control; N0 survives; the file restored by `cmp`). None is a wrong refusal or acceptance at the shipped
code; each is a boundary nothing pins:
- X17b, the decode cap at `> Max+1`: a 131,073-byte action then reaches `Validate` and is refused as a bare `size`, not as
  `ErrOnboardingDecode`.
- D7b, a `Validate` refusal wrapped in `ErrOnboardingDecode`: no row asserts that shape refusals are NOT decode refusals.
- D10b, `expiry <= 0`: nothing accepts a zero expiry.
- M9, `uint64(uint32(expiry))`: the golden's expiry 1600 pins only the low two bytes.

The controller then added the judge's four proposed rows to the same copy: the control stays rc 0, and each mutant fails on its
own row (`:391` 131,073 bytes refused `(size)`; `:341` profile-activate wrapped; `:372` zero expiry; `:354` golden tail
`…0000000005060708`). Unlike the last two rounds, none of the judge's rows pins its mutant.

**E14 (binds S2a6; ≈10 lines, decode family).**
- **(a)** After the X17 row, add one byte to the review and assert the 131,073-byte canonical action fails
  `DecodeOnboardingAction` with `errors.Is(err, ErrOnboardingDecode)`. Kills X17b.
- **(b)** The `profile-activate` decode row also asserts `!errors.Is(err, ErrOnboardingDecode)` (a shape refusal is not a
  decode refusal). Kills D7b.
- **(c)** "zero expiry is accepted": `OnboardingActionMessage(d, c, 0)` returns 99 bytes and a nil error. Kills D10b.
- **(d)** The message golden's expiry becomes `0x0102030405060708` and its hex tail `0102030405060708`. Kills M9; M6
  (little-endian) stays killed.
- The S2a6 directive names these four mutants and requires each to be killed by its row.

**To row 307 (hygiene), not planned:** the byte-guard order of Plan decision 4 is unwitnessed. Moving the NUL check before
UTF-8 (R1) or the cap after NUL (R2) survives, because only the reported cause changes. The judge's rows: "invalid UTF-8 before
a NUL" (`"\xff\x00"` in review → `ErrOperatorUTF8`), and "over the cap and invalid UTF-8" (131,073 × `0xff` →
`ErrOnboardingDecode` and not `ErrOperatorUTF8`). W4 and D3b change only a cause or a message.

## S2a6 execution findings and amendment E15 (controller, iteration 535)

S2a6 + E14 was built by the executor `claude:claude-sonnet-5-5` in one run (297 s) and judged once by Agent `opus` (fresh
context, resolver `reroute opus generator-equals-judge`; codex and openrouter were over ration this fire) in its own slot at
`c400667b`: **PASS 93, 0 blocking**. Landed S2a6: 236 lines (cap 250). S2a total after S2a6: 1,295 of 1,500.

**Two inputs changed under the plan this fire.**
- **The pinned AILANG is v1.0.0** (`104720cf`, PR #1008). The run contract's `v1.0.0-rc.5` lines are stale; the S2a6
  executor, judge and runner used `$HOME/.pinned-ailang/v1.0.0/ailang`. Base legs at `104720cf` were all rc 0 on v1.0.0
  (FAMILIES `named-s2a6` rc 3, as it must be before the confirm family exists). Later directives use v1.0.0.
- **`$S` no longer exists.** The driver's per-iteration state pruning (`_mc_prune_iter_state`: keep the newest 2
  `world-iter*` dirs plus anything modified within 24 h) deleted `world-iter528/plan-scratch`, so the trial tree,
  `trial-s2a.patch`, `tools/mutants.py` and `tools/attribute.py` are gone. The plan named the trial reference-only, and
  S2a6 was built from this plan's spec and the shipped V4 operator law (`operator_signed.go`). The runner survives as each
  fire's re-pinned copy (`world-iter535/run-scratch/outside-s2.sh`, sha256 `ab52ae76…`, only `BASE_SHA`, `S` and `PIN`
  changed from 534's). Fleet ticket `prune:iter-state-deletes-live-plan-scratch` (charter row 309).

**As built.** `ConfirmOnboardingAction` mirrors `ConfirmOperatorAction` over the onboarding message, passkeys only, but every
check (format, admission, digest, lifetime, approver, assertion W1–W14) records a fact and `OnboardingActionRefusal` picks the
class (Plan decision 2, E8 N3). The only early return is the nil-passkey branch, which skips the assertion steps after P3w has
already recorded `approver`. W15 and the accessors are S2a7's.

**Executor deviations, each ruled on by the judge (all accepted).**
- "Stored bytes differ" is refused as **admission**, not digest: `Admit` refuses `StoredDigest != BytesDigest` as
  `RefuseDigestMismatch`, which is P1 in the V4 law and in Plan decision 6. This plan's S2a6 witness list mislabelled the
  row. The digest class is witnessed twice ("the row's digest is another action's", "the row stores other bytes").
- "No passkey" is refused as **approver** (P3w), as this plan's own approver list says ("no enrolled passkey"). All seven
  assertion rows are present.
- The lifetime cause reuses `ErrOperatorLifetime` (nit, row 307). The accepted control uses `t.Errorf`.

**Judge survivors, reproduced by the controller** (`ctl-scratch/repro.sh` on `git archive c400667b`: control rc 0; each mutant
rc 0 against the shipped rows; N1 survives in both phases; the test file restored by `cmp`):
- L-neq, `ExpiresAt-CreatedAt != 600`: nothing accepts a lifetime below 600 s.
- H-exp-created600, the message hash bound to `CreatedAt+600` instead of the row's expiry: same gap.
- A-nowCreated, `checkApprover` judged at `CreatedAt` instead of now.
- V-verdict-kind, `j.verdict(OnboardingProfilePropose)`: a `profile-activate` action whose digest and assertion are its own
  is then **accepted**. Nothing in the confirm family carries an invalid kind.

With the judge's proposed rows added to the same copy, the control stays rc 0 and each mutant fails on its own row
(`:134` "a 300 s lifetime" for L-neq and H-exp-created600; `:139` "enrolled at now"; `:149` "a profile-activate action",
accepted).

**E15 (binds S2a7; ≈20 lines, confirm family).**
- **(a)** "a 300 s lifetime" is accepted: `resign(t, &in, obCreated+300)`, then Confirm returns a proof and a nil error.
  Kills L-neq and H-exp-created600.
- **(b)** "enrolled at now" is accepted: `in.Approver.EnrolledAt = obNow`. Kills A-nowCreated.
- **(c)** "a profile-activate action" is refused as `kind`: `bad := obAction(kind); bad.Kind = "profile-activate"`, its
  canonical digest `bd` as `StoredDigest` and `BytesDigest`, and an assertion over
  `OnboardingActionMessageHash(bd, obC, obExp)`. Kills V-verdict-kind.
- **(d)** The same construction with `bad.Schema = "world/onboarding-action/v0"`, refused as `schema`. The judge verified it
  kills SH-off (P18, which this plan already moves to S2a7); it is the single-fault complement of the planned
  "precedence: shape before admission" row.
- The S2a7 directive names these mutants and requires each to be killed by its row.

**To row 307 (hygiene), not planned:** the nil-passkey branch records no fact, so its safety rests on the shared P3w (with
`checkApprover` off, "no enrolled passkey" panics at `bytes.Clone` instead of refusing; fix:
`j.fail("assertion", "%w", ErrApproverNotPasskey)` in that branch, equivalent under the law); the two digest rows pass
`want nil` (assert `&BindingError{Field: "digest"}` via `errors.As`); `ErrOperatorLifetime` ties the onboarding cause text to
the V4 lifetime; Plan decision 3's "as a decode refusal" for profile-activate contradicts E14(b).

## S2a7a execution findings, the S2a re-split and amendment E16 (controller, iteration 536)

S2a7 + E15 was built by the executor `claude:claude-sonnet-5-5` in one run (304 s), building Phase A (S2a7a) first and
snapshotting it at a green point, as the directive required. The whole of S2a7 measured **229** own changed lines, under
the 250 checkpoint cap but over the sprint cap: S2a stood at 1,295, and 1,295 + 229 = 1,524 > 1,500. Under the run
contract's commit fence ("a cumulative total over 1,500 stops the sprint for a re-split") the executor stopped
(`STATUS: STOPPED cap`) with Phase A in the worktree and Phase A + B in a separate snapshot. Nothing was trimmed.

**Landed S2a7a: 171 lines** (`onboarding_signed.go` +40/−2, `onboarding_signed_test.go` +125/−4). S2a total after S2a7a:
**1,466 of 1,500**.
- W15 is the `counter` fact, recorded in `onboardingProof` only after the assertion steps pass; 0/0 is exempt as in V4.
- `Binds` (digest, challenge, expiry; `ErrNotVerified` unless verified), `ApprovedBy` (`webauthn:<name>`), `PasskeyUse`
  (a clone of the credential ID; ok only when verified and webauthn).
- The confirm family gains the counter rows (replay 2/2, behind 5/2, reset 5/0; accepts 1→2, 0→0, 0→1, 7→300), the
  accessor rows (`obAccessors`), the 6 W-step rows, the 4 precedence rows and E15 (a)–(d), the latter through a new
  `obRewrite` helper (the edited action's own canonical digest as stored and bytes digest, and an assertion over its own
  message hash — E15's construction, factored).
- No `semantic-laws.json` change: the ratchet skips pointer-receiver methods (`lawratchet.go:150-152`), and an exemption
  for `SignedOnboardingAction.Binds` is itself red ("names no exported pure function in scope"; judge, in a copy). V4's
  `SignedOperatorAction` methods carry none either.

**Judge r1 (Agent `opus`, own slot at `85937b5c`): PASS 92, 0 blocking.** It measured the one-fact property itself (a
debug hook in a copy): all 74 confirm refusal rows break exactly one fact and the 4 precedence rows exactly two. 48 mutants:
37 killed, both nulls survived, 5 equivalent survivors (C-drop-ad0, C-indep, A-const, U-ok, U-fmt; reasons in its
report), and 4 non-equivalent survivors in two families. All of the plan's S2a7 mutants (P7, P8, P14, P15, P16, P18, P20)
and E15's four (L-neq, H-exp-created600, A-nowCreated, V-verdict-kind) are killed by their own rows on the committed file.

**Non-equivalent survivors, reproduced by the controller** (`ctl-scratch/repro/repro.sh` on `git archive 85937b5c`:
control rc 0; each mutant rc 0 against the shipped rows; with the judge's rows added the control stays rc 0 and each
mutant fails on its own row, `:240` and `:245`; the copy restored byte-identical):
- **F1** — `Binds` accepting an invalid action (`case err != nil: return nil`; also `return err` dropped or
  `onboardingDigest` in place of `OnboardingSignatureDigest`, which refuse with the wrong type). V4 witnesses this
  (`operator_signed_test.go:99`); S2a7a dropped it.
- **F2** — `name: "mark-mac"` in place of `name: in.Approver.Name`: the approver name is never varied.

**THE RE-SPLIT (controller routing call, under this plan's "the controller re-cuts").** S2a closes at S2a7a with 1,466
of its 1,500 lines. What remains of the old S2a7 and S2a8 cannot fit the 34-line margin, so it becomes its own
sub-sprint:

**E16 (binds the next checkpoint).**
- **(a) Sub-sprint S2a′ ("S2a tail"), cap 250, one checkpoint `S2a′1`** = the old S2a7's remainder plus the old S2a8:
  - the `TestOnboardingProof/crosskind` and `TestOnboardingProof/binding` families exactly as §S2a7 specifies (measured
    58 lines in this fire's Phase B, including the two `t.Run` lines and a `strings` import);
  - F1 and F2's rows (≈8 lines), placed in `obAccessors` after the `ApprovedBy` check:
    ```go
    	if err := s.Binds(approval.OnboardingAction{}, obC, obExp); obClass(t, err) != "schema" {
    		t.Errorf("%s Binds an invalid action: %v", kind, err)
    	}
    	in := obIn(t, kind)
    	in.Approver.Name = "mark-air"
    	if s, err := approval.ConfirmOnboardingAction(in); err != nil || s.ApprovedBy() != "webauthn:mark-air" {
    		t.Errorf("%s ApprovedBy another approver: %v", kind, err)
    	}
    ```
  - §S2a8 unchanged (`CheckOnboardingAction`, R2, the recheck and silent families, one exemption; ≈90).
  - Estimate ≈156, under the 225 splitting threshold. If the measured diff reaches 225 before the last row, the executor
    stops at a green point after the crosskind/binding/F1/F2 part and the controller splits S2a′1 there.
- **(b)** The S2 total therefore reads S2a 1,466 + S2a′ (≤250). The S2b–S2e caps are unchanged; the re-split moves no
  scope between sub-sprints and changes no design decision.
- **(c)** This fire's Phase B files are reference-only, never to be adopted unjudged:
  `~/.ailang/state/world-iter536/ctl-scratch/snap/S2a7-over-cap/host/approval/` (`onboarding_signed_test.go` sha256
  `5922e313…`, `onboarding_action_test.go` `5870d09b…`). The executor re-observes every gate and mutant itself. (The
  same state-prune exposure as row 309 applies; if the files are gone, build from §S2a7.)
- **(d)** Runner legs for S2a′1: `named-s2a8` (families envelope intent decode confirm crosskind binding recheck silent)
  plus the final S2a set listed under §S2a8, including `all` once before push.

**To row 307 (hygiene), not planned:** judge N1 — the test's `assert` helper drops the `OnboardingActionMessageHash` error
and hashes `StoredDigest` rather than the action's own digest (equal at the fixture); `obAccessors` uses `t.Fatalf` on the
`PasskeyUse` mismatch, hiding the second kind's result.

**Report honesty (judge N2):** the executor's quoted line numbers came from the Phase A + B file (one higher than the
committed file); every verdict it reported reproduced on the committed file.

## S2a′1 execution findings and amendment E17 (controller, iteration 537)

S2a′1 (E16) was built by the executor codex `gpt-6.2-sol` in one run (531 s, `STATUS: DONE`), in E16's order: Part 1
(crosskind, binding, F1, F2; 82 lines, snapshot `.snap/S2a-tail-1/`), then Part 2 (`OnboardingCheckInput`,
`CheckOnboardingAction`, R2, the recheck and silent families, the exemption). **221** own changed lines (199/22), under
S2a′'s 250 cap and 4 under the 225 split point; no re-split. With S2a′1 landed, **Phase 2a's pure law is complete**:
S2a 1,466 + S2a′ 221 = 1,687 lines across S2a1–S2a7a and S2a′1.

**Landed (commit `412a7a01`):**
- `onboarding_signed.go` (+53/−22): `CheckOnboardingAction` records shape, R1 (`Now >= Expiry` → `admission`, cause
  `NotAdmittedError{RefuseExpired}`), a digest fact, then the shared `onboardingProof`, which now takes an
  `OnboardingCheckInput` and a `confirm` flag (W15 on confirm, R2 `ad.SignCount > p.SignCount` → `counter` wrapping
  `ErrOperatorCounter` on recheck) and builds the `SignedOnboardingAction` itself. `ConfirmOnboardingAction` maps its
  input into the same struct (`Expiry` = `Admit.ExpiresAt`, `Now` = `Admit.Now`). Differences from V4
  `CheckOperatorAction`, each ruled justified by the judge: facts rather than early returns (Plan decision 2); a shape
  fact (P19); no stored-digest compare (the recheck input carries none); WebAuthn only.
- `onboarding_signed_test.go` (+141): `obCrosskind`, `obBinding` (20 rows over 19 field groups — the preset intent is two
  rows, mode and base; the kind and target edits move the intent/name fields that shape requires), `obRecheck` (the six
  plan rows, an approver enrolled after creation, the long-expiry accept), `obSilent`, and E16's F1/F2 rows verbatim.
- `onboarding_action_test.go` (+4): the four `t.Run` lines. `semantic-laws.json` (+1): the `CheckOnboardingAction`
  exemption (no drift-test comment names it; honest under Plan decision 7).

**Judge r1 (Agent `sonnet`, cross-vendor, own slot at `412a7a01`): PASS 92, 0 blocking.** Every plan mutant (P11, P12, P19,
F1, F2) and every confirm-path refactor mutant is killed. Equivalent or unreachable survivors: the null N1; W15's
exemption on `p` alone (`ad <= p` with `p == 0` forces `ad == 0`); the Check digest fact (canonical encoding of this
struct cannot fail; the same dead path exists in Confirm); `Now` → `Expiry-1` in Check (the rows' own `Now`).
Two **non-equivalent** survivors, reproduced by the controller (`ctl-scratch/repro/run.sh` on `git archive 412a7a01`:
control rc 0; each mutant rc 0 against the shipped rows; with the proposed rows added, rc 0 at the shipped code and rc 1
under each mutant, failing on its own row; the copy restored byte-identical):
- **G1** — the recheck's approver clock is unpinned: `in.Now = in.Expiry` before `onboardingProof` in
  `CheckOnboardingAction` survives, because no recheck row enrols the approver between `Now` and `Expiry`.
- **G2** — the proof's credential-ID clone is unwitnessed: `credentialID: p.CredentialID` (no `bytes.Clone`) survives;
  P15 pins only `PasskeyUse`'s own clone.

**E17 (binds S2b's first checkpoint; ≈10 lines in `host/approval/onboarding_signed_test.go`).** Add to `obRecheck` and
`obAccessors` respectively:
```go
	in = obCheckIn(obIn(t, kind))
	in.Now, in.Approver.EnrolledAt = obExp-1, obExp
	if s, err := approval.CheckOnboardingAction(in); s != nil || obClass(t, err) != "approver" || !errors.Is(err, approval.ErrApproverClockBehind) {
		t.Errorf("recheck approver enrolled after now: %v %v", s, err)
	}
```
```go
	cf := obIn(t, kind)
	s2, _ := approval.ConfirmOnboardingAction(cf)
	cf.Approver.Passkey.CredentialID[0] ^= 0xff
	if cid, _, _ := s2.PasskeyUse(); !bytes.Equal(cid, obPasskey.CredentialID()) {
		t.Errorf("%s proof aliases the input credential ID", kind)
	}
```
They were not added here because they would take S2a′1 to ≈233, past E16's 225 split point, and neither survivor is a
wrong refusal or acceptance at the shipped code (no production caller until S2c). The S2b planner re-measures both
mutants on its own base.

**Controller legs outside the sandbox at `412a7a01`:** named-s2a8 with FAMILIES [envelope intent decode confirm crosskind
binding recheck silent] rc 0 (rc 3 at base `86eb94f6`), and the rest of the final S2a set rc 0. `all` (`go test ./...`):
51 packages ok, one red — `host/verifygate` `TestMissionConfigDefaultFlowIntegration` (a 10 s fixture deadline under
load; row 289, named in the run contract), 3/3 PASS alone at head and at base.
