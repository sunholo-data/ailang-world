# Row 269 Phase 2a · S2d and S2d′ · Draft and read routes

[Design r2](w-ui-profile-propose-and-presets.md) §§2.2, 2.3, 2.5, 5, 6 · [S2](w-ui-profile-propose-and-presets-s2-sprint-plan.md) · [S2c through E19](w-ui-profile-propose-and-presets-s2c-sprint-plan.md) · [Machine plan](sprint_w-ui-profile-propose-and-presets-s2d.json)

Iteration **569** · planner **Anthropic claude-opus-5-5** · unattended · detached base `fdf35317cf2fbfc4f60d197bd4f3f94eefe4f830` (= local origin/dev, the S2c9b record merge).
Previous sprint **S2c″ · S2c9b**, iteration 568, PR #1105, 131 lines, S2c″ closed at 738/1,000, judge r1 PASS 94 → amendment E19.

**Exit condition.** At S2d4 a guarded `POST /surface/onboarding-actions` turns a strict, closed `{kind, operationId, input}` body for `profile-propose` or `preset-create` into **one inert draft row** through the existing `RequestOnboardingDraft` seam. It returns the status projection, links an identical retry, refuses changed input as a conflict, and refuses with `503 OnboardingDisabled` before any store open while the kind has no trusted destination. That is the production default, because `New` never sets the field. At S2d′ (S2d6) the same V4 header and body guards are proven on the route. The card and `status.json` GETs, by opaque id, are read-only and escaped, and O02's "normal Repos and Read verbs still work" holds.

This sprint does **not** add:
- confirm route (S2e);
- passkey;
- freeze caller;
- claim or cancel caller;
- runner dispatch;
- file write, allowance change, CLI or QUICKSTART;
- schema change (credentials stay at **v14**);
- new `/v1/` route.

## Allocation

One independently green run per row. Count additions plus deletions, tests and repeated edits included. Plan at most 225 per row; the hard cap is 250. **The honest estimate exceeds 1,000, so this plan splits.**
- **S2d** is S2d1–S2d4, **698 of 1,000**.
- **S2d′** is S2d5–S2d6, **289 of 1,000**.
- Rebase **only** the sprint counter at the green S2d4 exit. The continuous JSON cumulative never resets.

| Run | Deliverable | Raw production/test | Planned production/test | Lines | Running | Within sprint | Stress |
|---|---|---:|---:|---:|---:|---:|---:|
| S2d1 | Profile draft decoder + E19(b) rider (**trialled**) | 76/100 | 80/120 | 200 | 200 | 200 | 214 |
| S2d2 | Preset draft input, status projection, refusal map | 82/89 | 86/107 | 193 | 393 | 393 | 235 |
| S2d3 | Family wrapper, POST write, production-off switch | 90/78 | 95/94 | 189 | 582 | 582 | 248 |
| S2d4 | Family, path and body over HTTP; O04 request transport | 0/97 | 0/116 | 116 | 698 | 698 | 183 |
| S2d′ · S2d5 | V4 header and body guards on the onboarding POST | 0/96 | 0/115 | 115 | 813 | 115 | 182 |
| S2d′ · S2d6 | Card and status GETs; O02 verbs still work | 62/91 | 65/109 | 174 | 987 | 289 | 240 |

**How the columns are computed.**
- **Raw** is measured where it can be:
  - S2d1 is the trial itself: production 76; tests 89 + 11 rider.
  - S2d2's preset increment is from the full-decoder trial: +33 production, +37 test.
  - The production for S2d2/3/6 is from the compiled HTTP sketch (`plan-scratch/T2`, below).
  - Untrialled tests are counted child by child against the V4 analogue's measured children.
- **Planned** is production × 1.05 and test × 1.2, using the S2c ratios measured below.
- **Stress** is planned production × 1.04 and planned untrialled test × 1.58. Trial-measured test is × 1.09 instead, S2c1's trialled plan → actual (147 → 160).

**Why it splits.**
- Together, all six rows plan to **987**: only 13 lines of headroom.
- At S2c's measured overrun they come to **1,302**.
- S2d alone, at stress, is 880 ≤ 1,000.
- S2d′ at stress is 422.

**Split points declared before routing.** Re-estimate each row before routing, as in E5(c)/E18(b). Above 225, the row splits at its declared point:
- S2d2a is preset; S2d2b is projection and refusal map.
- S2d3a is wrapper, dispatch, decode and `off`; S2d3b is the store write and `draft`.
- S2d6a is the read handler with `status`, `missing` and `methods`; S2d6b is the card template with `card` and `verbs`.

Stop at a green boundary at 225 if any witness remains. Never trim tests.

### Measured cost

**Instrument:** for each S2c merge `m`, `git diff --numstat m^1 m -- . ':!design_docs/'`. Files ending `_test.go` count as test; every other file counts as production. The diff is first-parent, merges only, on `origin/dev`, at `fdf35317`.

| Merge | Run | Production plan → actual | Test plan → actual |
|---|---|---:|---:|
| `081af917` | S2c1 | 47 → 42 | 147 → 160 |
| `88998bd3` | S2c2 | 61 → 69 | 144 → 181 |
| `c1687bfc` | S2c3 | 28 → 13 | 102 → 178 |
| `2a73fb27` + `78e97b67` | S2c4 + 4b | 69 → 82 | 153 → 302 |
| `8feecf97` | S2c5 | 32 → 32 | 111 → 173 |
| `0d20e496` + `8b558085` | S2c6a/b | 58 → 53 | 153 → 359 |
| `66e43dff` + `e2aa0437` | S2c7a/b | 30 → 30 | 123 → 224 |
| `95942bd1` + `6a4430d0` + `fa53aa8f` | S2c8a/b1/b2 | 62 → 81 | 159 → 383 |
| `ae0a1499` + `59af492d` | S2c9a/b | 0 → 0 | 194 → 274 |
| **all** | | **387 → 402 (1.04×; raw 365 → 1.10×)** | **1,286 → 2,034 (1.58×; raw 812 → 2.50×)** |

The controller's per-checkpoint re-estimates before routing, measured against actuals:

| Checkpoint | Actual ÷ re-estimate |
|---|---:|
| 6b | 1.37 |
| 7b | 1.07 |
| 8a | 1.39 |
| 8b1 | 0.81 |
| 8b2 | 1.08 |
| 9a | 1.14 |
| 9b | 1.31 |
| **mean** | **1.17×** |

That mean is the source of the 1.2 test factor.

**Analogue cross-check** for HTTP test size: `e27c93ef`'s `host/daemon/surface_operator_test.go` is 437 lines.
- About 200 of those are the `newOperatorHTTP` rig and helpers, which S2d reuses: `surface_operator_test.go:59`, `:117` `do`, `:151` `evidence`, `:196` `refuse`, `:257` `operatorBodySpy`.
- About 237 are guard, path, JSON, hold and status children.

S2d's planned HTTP tests (S2d3–S2d6) total 434. That is above the analogue's children because the rig is reused and the O04 and O02 arms are added.

## Plan decisions

The design is not changed. These make it concrete.

1. **Request body.** `{"kind", "operationId", "input"}` is exact and closed. It is decoded by `approval.DecodeOperatorObject` (`host/approval/operator_action.go:239`), which applies UTF-8 :240, NUL :243, unknown key :254, duplicate key :280 `if seen[k] { // D5` and trailing data :303 `// D6`.
   - `operationId` is `store.ValidOperatorOperationID` (`host/store/operator_actions.go:41`).
   - `input` is a second strict object with each kind's closed keys:
     - `profile-propose` takes `checkout` and `project` (§2.3);
     - `preset-create` takes `checkout`, `name`, `base`, `remote`, `agent`, `model`, `mode`, `se_tools` and `profile` (§2.5).
   - A JSON type error is refused as a type error. No case aliases.
2. **Stable input bytes.** The stored input is `json.Marshal` of the typed struct, in declared field order, not the client's bytes. A reordered, spaced body therefore digests identically through `RequestOnboardingDraft`'s retry link (`host/store/onboarding_actions.go:112`). Omitted optional members encode as empty.
3. **Draft-time checks are lexical only.**
   - Both kinds: `checkout` is absolute and `path.Clean`-stable. No NUL after encoding.
   - Profile: `project` matches `verbs.EpisodeIDPattern` (`host/verbs/operator.go:48`). The target is `<project>.proposed.json`.
   - Preset: `name` ≠ `se-tools`, `len ≤ verbs.MaxPresetName` (`host/verbs/operator.go:52`, `const MaxPresetName = 51`) and the grammar. `base` and `remote` are non-empty. `agent` ∈ {codex, agy, claude}. `mode` ∈ {headless, interactive}. A `profile` requires `se_tools` and the grammar. The target is `<name>.json`.
   - The FD walk, Git facts, review build and the approval law's intent check (`onboarding_action.go:292–300`) stay with S3/S5 at freeze. The draft checks are an early filter; the law remains the authority.
   - The full trial used a literal `51`. S2d2 must use `verbs.MaxPresetName`.
4. **No server-side `remote` default.** Design §2.5's "default `origin`" is a form default (S5). The route refuses an empty remote so the digested input is never rewritten.
5. **Production-off switch.**
   - **What gates it:** an unexported field `onboardingDirs onboardingDestinations` (`map[string]approval.OnboardingFileID`) on `Daemon`, declared after `approveNow` (`daemon.go:530`). It is each kind's trusted destination-directory identity, which the draft row's `DestinationID` needs anyway (`onboarding_actions.go:104–109`).
   - **Default:** `New` never sets it, so it is nil and every kind is disabled. S3/S5 fill it from the runner's `onboarding.json`.
   - **Refusal:** after the V4 guards and the decode, and **before** `humanMu`, the store path, any credentials open or the clock, a kind with no entry returns `503 OnboardingDisabled` "onboarding actions are not enabled on this service".
   - **Proof the default refuses:** `TestOnboardingRequest/off` drives the rig built by the real `New` (`surface_approve_rig_test.go:41`). Both kinds get 503, the credentials evidence is unchanged and no row exists.
   - **Why this mechanism:** it is the narrowest one, with no flag, env, config or CLI. Precedent: `episodeLauncher` (`daemon.go:460`) is a nil-by-default unexported hook that tests set (`surface_episode_launch.go:332–334`).
   - **GETs stay live and read-only.** With no producer in production, every id reads 404. On a v13 store they return 503 Unavailable.
6. **Route registration: a sibling family wrapper, not direct mux registration.**
   - `d.onboardingRoutes` mirrors `d.operatorRoutes` (`surface_operator.go:139–140`). It is chained at `daemon.go:1350`: `d.surfaceFontPaths(d.onboardingRoutes(d.operatorRoutes(mux)))`. That is a one-line +1/−1 change, and the file is never gofmt'd.
   - Measured on the base code with the `newOperatorHTTP` rig, direct registration (`POST /surface/allowances`, `daemon.go:1322`) behaves as follows:
     - `POST /surface/./allowances` gets a **307** redirect to `/surface/allowances` from ServeMux cleaning;
     - `GET` gets **405 text/plain** `Allow: POST`, even with Host `localhost:7644.evil`, so `approvalRoute`'s Host 421 is never reached;
     - a trailing slash gets **404 text**.
   - The wrapper behaves as follows:
     - an unclean path gets 400 JSON "use the exact … path", with no `Location`;
     - `GET` on the collection gets 405 JSON;
     - a foreign Host gets **421 JSON**;
     - a trailing slash gets 400 JSON.
   - So the wrapper applies `approvalRoute`'s Host guard (`surface_approve.go:76–83`) to **every** method and sub-path, and refuses in JSON. This is the V4 guard set the design says the family shares (§2.2).
   - `TestFrozenV1RouteTableMatchesMux` (`route_table_test.go:52`, `/v1/` only, 16) and `TestApprovalRoutesRegistered` (`surface_approve_test.go:24`, `/surface/(requests|approve)` only) are unaffected either way.
7. **POST handler.** It follows `handleOperatorRequest` (`surface_operator.go:220–241`):
   1. `readOperatorPOST(w, r, origins, 64<<10)`;
   2. decode, refusing with 400 BadRequest and a fixed reason;
   3. the off switch;
   4. `d.humanMu.Lock()`;
   5. `d.readCtx(r)`, with no new context root;
   6. `store.CanonicalPath(d.credentialsPath)`;
   7. `d.openConfirmationWriter()` (`surface_confirm.go:72`). Reusing it adds no writer site;
   8. a random `oa-` + 32-hex id;
   9. `RequestOnboardingDraft(…, d.approveNow())`;
   10. `writeApprovalJSON` with the projection.
8. **Refusal map (`onboardingError`).**

   | Condition | Status | Class |
   |---|---:|---|
   | older store | 503 | Unavailable |
   | writer active | 503 | Busy, with `Retry-After: 1` |
   | `ErrOperatorMissing` | 404 | NotFound |
   | `ErrOperatorCapacity` | 409 | QueueFull |
   | `ErrOperatorConflict` | 409 | Conflict |
   | `ErrOperatorInput` | 400 | BadRequest |
   | any other error | 503 | Disconnected |

   Every refusal goes through `writeApprovalRefusal` (`surface_approve.go:39`). The only new class is `OnboardingDisabled`. The 413 and 400 body-read reasons are the shared `readOperatorPOST` wording ("the operator action body …"); no new reason is added.
9. **Projection.** `{v:1, id, kind, target, state, href, statusHref, reason, now, createdAt, expiresAt, terminalAt}`. An unknown stored state, an invalid id or an invalid kind projects `unavailable`, without links, as V4's `operatorStatusFor` does.
10. **Card.** `html/template` with `template.CSS(surfacepage.OperatorStyle)`, under `setSurfaceHeaders`.
    - Checkout, review and file are rendered only as text in `<code>`/`<pre>`.
    - The envelope is decoded with `approval.DecodeOnboardingAction`, and its id must equal the row id, otherwise 409 Conflict.
    - The read uses `store.OpenCredentialsReadOnly`.
    - **No card script in S2d.** O02's "set innerHTML from the review or the reason" mutant has no target until S3/S5 add the card script, so it moves with that script.
11. **O04 transport.** Each sprint owns transport for the route it ships.
    - **S2d4** carries the request side:
      - identical double POST gives the same id and one row;
      - lost reply, then retry, gives the same id and status;
      - changed input on the same `operationId` gives 409 Conflict;
      - a concurrent double POST under `-race` gives one row.
    - **S2e** carries the confirm side: double confirm, a lost confirm reply, and one counter use over HTTP.
    - Claim transport is runner-side (S3).
    - **N4** (simultaneous runner readiness) stays an S3 question. Neither route publishes readiness.
12. **No QUICKSTART.** The routes are off in production with no user entry point, so the design requires no operator text in S2d. Row 273 S2h has **not** landed: `git log origin/dev --grep S2h` shows only planning and mission docs at `fdf35317`. The rebase rule (S2 collision table) carries forward to S2e/S3.

## Checkpoints

**Notation.**
- **N** marks a literal in new code.
- **H** marks a literal already in the base tree.
- Each listed edit is a separate one-line mutant at the indicated site. It must fail the named exact child at the stated line and nowhere only in setup. Restore it byte-for-byte (sha256 and line count) and re-run green.
- Never count a compile error, panic, timeout or unrelated failure as a kill.

All children live under the one design gate root **`TestOnboardingRequest`** (`./host/daemon`, §5) except the rider's children, which are under `TestOnboardingClaim/reconnect/*` (`./host/store`).

### S2d1 · First-checkpoint executor contract · Profile draft decoder and E19(b) rider

**Base:** `fdf35317`.
- Two new files and one test edit. **Trial-measured: 176** (+76 production, +89 test, +9/−2 rider).
- **Planned: 200** (80/120).
- No caller outside tests, no route, no daemon.go edit, no store change.

| File | Content |
|---|---|
| `host/daemon/surface_onboarding_actions.go` | `errOnboardingKind`, `errOnboardingInput`, `onboardingDraftBody`, `onboardingProfileInput`, `onboardingDraft{Kind, OperationID, Target; Input}`, `badOnboardingInput(field)`, `func decodeOnboardingDraft(raw []byte) (onboardingDraft, error)` with a profile-only `switch` whose `default` returns `errOnboardingKind` |
| `host/daemon/surface_onboarding_actions_test.go` | `obBody`, `obRefused`, `TestOnboardingRequest` with `profile-propose`, `json`, `kind`, `input` (the `kind` list includes `preset-create` until S2d2) |
| `host/store/onboarding_claim_test.go` | Rider F1–F4, test-only |

**Rider (E19(b)).** Base sites and quoted text at `fdf35317`:
- **F1** — `:896`, `t.Fatalf("%s competing operation on a claimed target: …`. Before it, insert `if se := (*sqlite.Error)(nil); errors.As(err, &se) { t.Fatalf("… SQLite %d, not the typed conflict …", kind, se.Code(), err) }`.
- **F2** — `:936–937`, the target-retained refusal `… want ErrOperatorConflict (target retained)`. Add `before = k.dump(t)` before the request, and `|| !reflect.DeepEqual(before, k.dump(t))` to its condition.
- **F3** — after `:378`, `want("reconfirm after claim", [5]int{1, 1, 1, 1, 0})`. Add `if _, used, _ := k.stored(t, 1012); used.Int64 != 1010 { t.Fatalf(…) }`.
- **F4** — `:989`, `!got.TerminalAt.Valid`. Change it to `got.TerminalAt != sql.NullInt64{Int64: 1011, Valid: true}`.

**Mutants and kill lines.** Measured on the trial `plan-scratch/T3` (scratch commit `da822fd`), one run each, restored by sha. **20/20 killed.**

| Id | Site | Edit | Killed on |
|---|---|---|---|
| M1 | N `:47` | `approval.DecodeOperatorObject(raw, &body, "kind", "operationId", "input")` → `json.Unmarshal(raw, &body)` | `TestOnboardingRequest/json` `_test.go:61` |
| M2 | N `:50` | `!store.ValidOperatorOperationID(body.OperationID)` → `… && false` | `/input` `:76` |
| M3 | N `:58` | profile `DecodeOperatorObject(body.Input, &p, "checkout", "project")` → `json.Unmarshal(body.Input, &p)` | `/json` `:61` |
| M4 | N `:61` | `!verbs.EpisodeIDPattern.MatchString(p.Project)` → `… && false` | `/input` `:86` |
| M5 | N `:56` | `case approval.OnboardingProfilePropose:` → `…, "profile-activate":` | `/kind` `:72` |
| M6 | N `:64` | `p.Project+".proposed.json"` → `p.Project+".json"` | `/profile-propose` `:37` |
| M20 | N `:68` | `!path.IsAbs(checkout) \|\|` → `false \|\|` | `/input` `:86` |
| M21 | N `:68` | `\|\| path.Clean(checkout) != checkout` → `\|\| false` | `/input` `:86` |
| M22 | N `:72` | NUL check `… && false` | `/input` `:86` |
| M23 | N `:71` | `input, err := json.Marshal(in)` → `…; input = body.Input` | `/profile-propose` `:41` (reordered body differs) |
| H1 | `operator_action.go:240` | `if !utf8.Valid(b) {` → `if false {` | `/json` `:61` |
| H2 | `:243` | `if bytes.IndexByte(b, 0) >= 0 {` → `if false {` | `/json` `:61` |
| H3 | `:254` | `if !slices.Contains(keys, name) {` → `… && false {` | `/json` `:61` |
| H4 | `:280` | `if seen[k] { // D5` → `if false { // D5` | `/json` `:61` |
| H5 | `:303` | `err != io.EOF { // D6` → `false && err != io.EOF {` | `/json` `:61` |
| C1 | N | `_ = context.Background()` at `decodeOnboardingDraft` entry | `TestProductionContextRoots` `context_roots_test.go:207` "`host/daemon/surface_onboarding_actions.go\|decodeOnboardingDraft: Background must directly feed WithTimeout/WithDeadline`", census Background 70 → 71 (`:250`) |
| R1 | `onboarding_actions.go:162` | `idBusy \|\| targetBusy` → `idBusy \|\| (false && targetBusy)` | `TestOnboardingClaim/reconnect/target` **`:900`** (the new `errors.As` line, `SQLite 2067`). At the base: killed at `:896` with no extended-code read |
| R2 | `onboarding_actions.go:165` | `case "conflict":` also runs `UPDATE webauthn_credentials SET sign_count = sign_count + 1` | `/reconnect/cap` **`:944`**. At the base: **survives** this test |
| R3 | `onboarding_confirm.go:61` | before the replay's `return row, nil`, `UPDATE … last_used_at = now` | `/reconnect/sequential` and `/race` **`:380`**. At the base: **survives** |
| R4 | `onboarding_cancel.go:9` | `terminal_at = ?,` → `terminal_at = ? - 1,` (`-count=40`) | `/reconnect/duel` **`:997`**, probabilistic as E19 F5 notes; `cancel-first` remains its ordered owner. At the base: **survives** |

The trial's `:NN` lines are in `surface_onboarding_actions_test.go` and in the trial's `onboarding_claim_test.go`. The executor reproduces them or reports its own, with the same child.

**Executor fence.**
1. Set `i=S2d1`, source G, and run `eval "$(jq -er '.milestones[0].executor_fence' "$j")"`.
2. It requires:
   - gofmt clean on the three files;
   - `go vet` and `GOOS=linux go vet ./host/daemon ./host/store`;
   - the compile fence `go test -count=1 -run '^$' ./host/daemon ./host/store`;
   - `onboarding_gate TestOnboardingRequest ./host/daemon`, with 4 children;
   - `onboarding_gate TestOnboardingClaim ./host/store`, with every reconnect child;
   - `TestProductionContextRoots`, `TestProductionGoSurface`, `TestDaemonCredentialWriterSites`, `TestFrozenV1RouteTableMatchesMux` and `TestApprovalRoutesRegistered`;
   - `go test -race -count=3 -run '^TestOnboardingClaim$/^reconnect$' ./host/store`;
   - `go test -race -count=10 -run '^TestOnboardingRequest$' ./host/daemon`.

All of these were green on T3.

**Base negative control.** At `fdf35317`:
- `go test -json -run '^TestOnboardingRequest$' ./host/daemon` gives rc 0 "no tests to run", and the jq pass check is **false**. Measured.
- `named-s2d1-daemon` gives rc 3 with exactly the 5 new names missing.
- Store, authority, preview and sketch stay green.

**Commit fence:** `named-s2d1` + Gc + `v4-daemon`.

### S2d2 · Preset input, status projection, refusal map

**Planned 193** (86/107). Pre-declared split: **S2d2a** is preset (~92); **S2d2b** is projection and refusal map (~101).
- **Production, `surface_onboarding_actions.go` +82 raw:**
  - `onboardingPresetInput` (11);
  - the `preset-create` case (22), using `verbs.MaxPresetName`;
  - `onboardingStatus` and `onboardingStatusFor` (29);
  - `onboardingError` (20).

  The last two are measured from the compiled sketch.
- **Tests +89 raw:**
  - `preset-create` (37, from the full trial);
  - the `kind` list edit, which removes `approval.OnboardingPresetCreate` (+1/−1);
  - a `projection` child (~25): every stored state; an unknown state projects `unavailable` with no href; an invalid id or kind projects `unavailable`;
  - an `errors` child (~25): each class through `httptest.NewRecorder` with wrapped sentinels, `Retry-After` on Busy, a v13-style older-store error and an unclassified error.
- **New children:** `preset-create`, `projection`, `errors`. `json` and `input` gain the preset arms from the trial.

| Id | Edit (N unless marked) | Child (trial line in the full-decoder file `plan-scratch/T`) |
|---|---|---|
| M7 | preset strict decode → `json.Unmarshal(body.Input, &p)` | `json` (`:91`) |
| M8 | `p.Name == "se-tools" \|\|` → `false \|\|` | `input` (`:123`) |
| M9a / M9b | `len(p.Name) > verbs.MaxPresetName` → `…+1` / `…-1` | `input` (`:123`) / `preset-create` accepted 51-byte control (`:65`) |
| M10 | name grammar → `false` | `input` (`:123`) |
| M11, M12 | `case p.Base == "":` / `case p.Remote == "":` → `case false:` | `input` (`:123`) |
| M13a / M13b | agent set → `case false:` / `&& p.Agent != "claude":` → `&& true:` | `input` (`:123`) / `preset-create` (`:65`) |
| M14a / M14b | mode set → `case false:` / `&& p.Mode != "interactive":` → `&& true:` | `input` (`:123`) / `preset-create` (`:65`) |
| M15, M16 | `(!p.SeTools \|\|` → `(false \|\|`; `\|\| !verbs.EpisodeIDPattern.MatchString(p.Profile))` → `\|\| false)` | `input` (`:123`) |
| M17 | `case p.Profile != "" &&` → `case true &&` | `preset-create` (`:65`) |
| M18 | `p.Name+".json"` → `p.Name+".proposed.json"` | `preset-create` (`:60`) |
| S1 | drop `uncertain` from the known-state list | `projection` |
| S2 | `!verbs.ValidOperatorActionID(row.ID) \|\|` → `false \|\|` | `projection` |
| S3 | `row.Kind != approval.OnboardingProfilePropose && …` → `false` | `projection` |
| S4 | `out.Href = onboardingPath + "/" + row.ID` → `onboardingPath + row.ID` | `projection` |
| E1 | QueueFull `http.StatusConflict` → `http.StatusServiceUnavailable` | `errors` |
| E2 | delete `w.Header().Set("Retry-After", "1")` | `errors` |
| E3 | `case isOlderStore(err):` → `case false:` | `errors` (expects Unavailable, gets Disconnected) |
| E4 | `ErrOperatorInput` → 503 | `errors` |

In the full-decoder trial, all 15 preset edits were killed. **The full-decoder trial and the T2 HTTP sketch were run on the trial trees, but the S2 and E mutants were not.** The executor records their exact lines.

**Commit fence:** `named-s2d2` + Gc + `v4-daemon`.

### S2d3 · Family wrapper, POST write, production-off switch

**Planned 189** (95/94). Pre-declared split: **S2d3a** is wrapper, dispatch, decode and `off` (~112); **S2d3b** is the store write and `draft` (~77).
- **Production +90 raw.**
  - `daemon.go`: +4/−1. The field comment and field go after `:530`. The chain at `:1350` reads `d.surfaceFontPaths(d.onboardingRoutes(d.operatorRoutes(mux)))`.
  - The new file adds:
    - `const onboardingPath = "/surface/onboarding-actions"`;
    - `type onboardingDestinations map[string]approval.OnboardingFileID`, defined here because daemon.go does not import approval;
    - `onboardingRoutes` (13);
    - `handleOnboardingRoutes`, the POST branch only (~22);
    - `handleOnboardingRequest` (47).
- **Tests +78 raw:**
  - `newOnboardingHTTP(t, dirs)` over `newOperatorHTTP`, which sets `d.onboardingDirs` from `os.Stat` of rig temp dirs (~20);
  - a `draft` child, for both kinds. It expects:
    - 200 JSON;
    - an id matching `oa-[0-9a-f]{32}`;
    - state `draft`;
    - `createdAt` equal to rig now;
    - `expiresAt` equal to now + 600;
    - target `app.proposed.json` or `app-dev.json`;
    - `href` and `statusHref`.

    It then reads the row read-only (`OpenCredentialsReadOnly`, `ReadOnboardingAction`) and checks that the stored store path is canonical, the `DestinationID` equals the rig's stat, and the input bytes equal the canonical encoding.
  - an `off` child, on the rig built by `New`:
    - both kinds get 503 `OnboardingDisabled`;
    - with only `profile-propose` enabled, `preset-create` still gets 503;
    - a decode failure while off is still 400;
    - credentials evidence (file sha256 and size, or absence) is unchanged and no onboarding row exists.

| Id | Edit | Child |
|---|---|---|
| P1 | N `if !enabled {` → `if false {` | `off` |
| P2 | N in `New`, insert `d.onboardingDirs = onboardingDestinations{approval.OnboardingProfilePropose: {}}` | `off`, **and** the runner's `no-onboarding-caller` assignment check |
| P3 | H `daemon.go:1350` chain without `d.onboardingRoutes(` | `draft` (mux 404 text) |
| P4 | N `Store: served` → `Store: served + "/"` | `draft` (400 BadRequest via `onboarding_actions.go:121` `r.Store != c.lock.dbPath`) |
| P5 | N `DestinationID: dir` → `DestinationID: approval.OnboardingFileID{}` | `draft` |
| P6 | N `d.approveNow())` in the request → `d.approveNow()+1)` | `draft` |
| P7 | N decode-failure `http.StatusBadRequest` → `http.StatusServiceUnavailable` | `off` (the decode-failure arm) |

`humanMu` is not mutated: it is V4 parity, and S2d4's concurrent child runs under `-race`.

**Census controls, measured on the T2 sketch** (`plan-scratch/M` copy):
- Calling `store.OpenCredentials(d.credentialsPath)` directly in `handleOnboardingRequest` reds `TestDaemonCredentialWriterSites` at `surface_approve_post_guard_test.go:169` (`handleOnboardingRequest:OpenCredentials`).
- Injecting `mux.HandleFunc("GET /v1/zz-probe", …)` reds `TestFrozenV1RouteTableMatchesMux` at `route_table_test.go:53`.
- Both are green unmutated.

**Commit fence:** `named-s2d3` + Gc + `v4-daemon` + U.

### S2d4 · Family, path and body over HTTP; O04 request transport (test-only)

**Planned 116** (0/116). The children:

- **`family`.** Each of these gets a JSON refusal:
  - `GET /surface/onboarding-actions` → 405;
  - `POST /surface/onboarding-actions/<valid id>` → 405;
  - a bad id → 400;
  - `/<id>/confirm` and `/<id>/x` → 404 NotFound, because the confirm URL stays 404 until S2e.

  In addition:
  - `/surface/onboarding-actionsx` falls through to the mux, as a text 404;
  - V4 `GET /surface/operator-actions` still gets V4's JSON 405;
  - a foreign Host on every method and sub-path → 421 JSON.
- **`path`.** Each of these gets 400 JSON with no `Location`: `/surface/./onboarding-actions`, a trailing slash, `?x=1`, and `%2F` escaping.
- **`body`.** Over HTTP, malformed JSON, `profile-activate` and an unknown member each get 400 BadRequest with no row and evidence unchanged.
- **`retry`** (O04, request side):
  - the same body twice gives the same id and status, with one row;
  - a lost reply (the response discarded, then a retry) gives the same id;
  - changed input with the same `operationId` gives 409 Conflict, with the row unchanged;
  - two concurrent POSTs give one row and both get the same id. This is run with `-race -count=3`.
- **`queue`.** 16 pending onboarding drafts (distinct operations and targets) fill the shared cap (`onboarding_queue.go:15` `case pending >= 16:`). Request #17 gets 409 QueueFull with no row. The V4-mixed cap stays proven in the store's `TestOnboardingCapacity`.

| Id | Edit | Child |
|---|---|---|
| F1 | N `family := func(p string) bool { return p == onboardingPath \|\| …` → `return p == onboardingPath }` | `family` (sub-path falls to the mux) |
| F2 | N `\|\| path.Clean(r.URL.Path) != r.URL.Path` → `\|\| false` | `path` (307 or a text 404 instead of 400) |
| F3 | N `\|\| r.URL.RawQuery != ""` → `\|\| false` | `path` |
| F4 | N `case !verbs.ValidOperatorActionID(id):` → `case false:` | `family` |
| F5 | N `case hasSuffix && suffix != "status.json":` → `case false:` | `family` (`/confirm` reaches GET) |
| F6 | N `OperationID: draft.OperationID` → `OperationID: hex.EncodeToString(id[:])` | `retry` |
| F7 | N Conflict `http.StatusConflict` → `http.StatusOK` | `retry` |
| F8 | H `surface_approve.go:81` `if !allowedApprovalHost(r.Host, o) {` → `if false {` | `family` (421 arm) |

**Commit fence:** `named-s2d4` + Gc + `v4-daemon` + U. This is the S2d exit, the full landing union.

### S2d′ · S2d5 · V4 header and body guards on the onboarding POST (test-only)

**Planned 115** (0/115). Every refusal asserts the status, the JSON class and zero rows, with evidence unchanged.

| Child | Requests and expected refusal |
|---|---|
| `host` | foreign Host → 421, with `operatorBodySpy.reads == 0` (the body is never read) |
| `origin` | absent, two values, foreign, or `null` → 403 CrossOrigin |
| `fetch` | `cross-site`, or two values → 403 |
| `media` | `text/plain`, two values, or absent → 415 |
| `session` | `Authorization` or `Cookie` → 403 Forbidden |
| `size` | exactly 64 KiB of space-padded valid JSON is accepted; 64 KiB + 1 → 413 TooLarge |
| `order` | with the switch off, a bad Origin is 403, not 503, because the guards precede the switch |

| Id | Edit | Child |
|---|---|---|
| G1 | H `surface_operator.go:190` `len(r.Header.Values("Authorization")) != 0 \|\|` → `false \|\|` | `session` |
| G2 | H `:192` `len(origin) != 1 \|\|` → `false \|\|` | `origin` |
| G3 | H `:194` `len(fetch) > 1 \|\|` → `false \|\|` | `fetch` |
| G4 | H `:196` `len(media) != 1 \|\|` → `false \|\|` | `media` |
| G5 | N `readOperatorPOST(w, r, origins, 64<<10)` → `64<<10+1` | `size` |
| G6 | N move the `enabled` check above `readOperatorPOST` (a two-line swap; the one permitted non-one-line edit) | `order` |

The H edits must also red the existing V4 `TestOperatorAdmissionHTTP` (control). **Credit only the onboarding child line.**

**Commit fence:** `named-s2d5` + Gc + `v4-daemon`.

### S2d′ · S2d6 · Card and status GETs; O02 verbs still work

**Planned 174** (65/109). Pre-declared split: **S2d6a** is the read handler with `status`, `missing` and `methods` (~95); **S2d6b** is the template with `card` and `verbs` (~79).
- **Production +62 raw, measured from the sketch:**
  - the GET branch in `handleOnboardingRoutes`;
  - `handleOnboardingRead` (40), using `OpenCredentialsReadOnly`, `ReadOnboardingAction(ctx, id, now)`, `approval.DecodeOnboardingAction` and the id equality check;
  - `onboardingCard` (12);
  - the `html/template` and `surfacepage` imports.
- **Tests +91 raw:**
  - **`status`.** `status.json` for an S2d3-drafted row. At now + 600 it projects `expired`, with the credentials sha256 unchanged.
  - **`card`.** A `FreezeOnboardingDraft` fixture whose review is `<script>x</script>&`, whose checkout is `/rig/<b>x</b>` and whose file contains `</pre>`. All three are escaped. The CSP and `X-Content-Type-Options` headers from `setSurfaceHeaders` are present. No raw data tag appears. An envelope whose id differs from the row gives 409 Conflict.
  - **`missing`.** An unknown valid id gives 404 NotFound. A v13 store gives 503 Unavailable.
  - **`methods`.** POST, PUT and DELETE on `/<id>` and `/<id>/status.json` give 405 JSON.
  - **`verbs`** (O02). `/surface/repos`, `/surface/profiles.json`, `/surface/presets.json` and `/surface/verb.json` still give 200, and every onboarding GET writes nothing (credentials sha256 unchanged).

| Id | Edit | Child |
|---|---|---|
| D1 | N import `html/template` → `text/template` | `card` |
| D2 | N `a.ID != row.ID` → `false` | `card` |
| D3 | N delete `setSurfaceHeaders(w)` | `card` |
| D4 | N `ReadOnboardingAction(ctx, id, now)` → `(ctx, id, 0)` | `status` (no expired projection) |
| D5 | N `if statusJSON {` → `if !statusJSON {` | `status` |
| D6 | N `case r.Method == http.MethodGet:` → `case r.Method != http.MethodPost:` | `methods` |

**Commit fence:** `named-s2d6` + Gc + `v4-daemon` + U. This is the S2d′ exit.

## Oracle handoff

| Oracle | S2d owns | Later |
|---|---|---|
| O02 `TestOnboardingRequest` | The strict draft, one inert row, the production-off default, escaped card, read-only GETs, and Repos/Read verbs still 200 | The innerHTML mutant moves with the card script (S3/S5). The confirm URL stays 404 until S2e. |
| O04 | Request transport: double POST, lost reply, changed input, concurrent POST, shared cap over HTTP | S2e: confirm transport. S3/S5: claim, one effect, cancel before reservation. N4 in S3. |
| O12 | Unchanged laws; no new writer site; no new context root | S3/S5 |

## Censuses and CI fan-out

| Census | Expected at S2d | Positive control | Negative control |
|---|---|---|---|
| Context roots | Unchanged; `readCtx` (`handlers.go:295`) adds no root | `TestProductionContextRoots` green on T3 and T2 (Background=70) | C1, **measured**: `:207` names the new file and function; 70 → 71 |
| Writer sites | Unchanged, six sites (`surface_approve_post_guard_test.go:168`); `openConfirmationWriter` is reused | green on T2 | direct `store.OpenCredentials`, **measured** red at `:169` |
| Route table | `/v1/` stays 16 (`route_table_test.go:52`); the wrapper adds no mux pattern | green on T2 | an injected `/v1/zz-probe`, **measured** red at `:53` |
| Approval routes | `/surface/(requests\|approve)` unchanged | green on T2 | (S2c precedent) a `/surface/requests` route without `approvalRoute` |
| Lawratchet / semantic laws | `host/daemon` is outside `ratchet.scope` (`design_docs/semantic-laws.json:66`; 0 daemon globs). No new policy file, exemption or binding. | `host/store/onboarding_*.go` in scope, leg green | an exported pure function added to an in-scope file without a binding reds `lawratchet` (controller) |
| Broker | No process site | `broker-guard` leg | `no-exec-site` already lists `host/daemon/surface_onboarding_actions*.go` (runner `:954`); an injected `exec.Command` must red |
| no-mint-judge | `surface_onboarding_actions.go` listed (`:965`) | leg green on T3 | an injected `JudgeAssertion` must red |
| no-onboarding-caller | See the runner edits | rc 0 on T3, **measured** | rc 1 on T2, **measured**: "onboarding API uses outside declarations=2" |
| build-pair | See the runner edits | rc 0 on T3, **measured** | rc 3 on T2, **measured**: "production references left after rename=2 (want 0)" |

## Run contract and fences

One executor run per checkpoint, at most 30 minutes. Resolve the lane at routing. No git writes. Save cumulative green files at `.snap/<checkpoint>/<repo path>`. The controller measures each overlay against its predecessor and its sprint base with `git diff --no-index --numstat` on clean extracts.

**Executor G.** As S2c's G, with these changes:
- `j=design_docs/planned/sprint_w-ui-profile-propose-and-presets-s2d.json`;
- `.s2d.` in the TMPDIR template;
- the `names` filter maps a non-`Test` family to `TestOnboardingRequest/<name>`.

`onboarding_gate` is byte-identical to S2c's. Leave `GOCACHE` inherited. Never gofmt `host/daemon/daemon.go`: it is not gofmt-clean at the base. Neither are `episode_report_outputs.go`, `surface_allowances.go`, `surface_conversation.go`, `surface_resources.go` and `surface_schedules_test.go`. `gofmt -l` only the touched new files and `host/store/onboarding_claim_test.go`.

Leg sets for the commit fences:
- **Gc** = `named-s2a8 v4-parity v4-parity-store context-roots approval store lawratchet semantic-share fmt vet vet-linux compile pure-approval no-mint-judge no-exec-site no-onboarding-caller race build-pair`, as in S2c.
- **U** = `verifygate ripple authority daemon cmdworldd older-reader verify_ail broker-guard boundary build all`.
- The whole-`host/daemon` package runs only in U's `daemon`.

A red in a package with 0 lines in the diff is re-run alone on both the candidate and the base before attribution. At load ~20 it may be load, as in the iteration-568 `daemon` and `surfacepage` reds.

**Controller runner edits** (specifications; runner `world-iter568/run-scratch/outside-s2.sh`, sha256 `6ba234f0…58cf4b`, 974 lines):
1. **Re-pin.** `BASE_SHA` (`:41`) → `fdf35317…`, `S` (`:43`) → iteration 569, then re-hash.
2. **TOUCHED (`:55–59`).** It already lists `host/daemon/surface_onboarding_actions.go` and `_test.go` (`:58–59`). Add `host/store/onboarding_claim_test.go` for the rider's `fmt`; it is absent today. **Never** add `host/daemon/daemon.go`. Instead, add a `daemon-hunk` check: from S2d3, `git diff $BASE_SHA -- host/daemon/daemon.go` must be exactly +4/−1. Its negative control is an extra blank line.
3. **`named-s2d1`…`named-s2d6`.** Each is `named-s2c9`'s body unchanged (`:375`) plus `gate "$L-daemon" 900 ./host/daemon TestOnboardingRequest`, with the machine plan's cumulative children grepped `--- PASS` as `named-s2c9` does.

   The base negative control (rc 3) must name exactly the checkpoint's new children. The predecessor must stay positive.
4. **`v4-daemon`** (new). `gate v4-daemon 900 ./host/daemon` with the 23 tests from V19 below. They passed on T3 and T2.
5. **`no-onboarding-caller`** (`:787–939`). Today the API regex at `:793` allows declarations only, and the leg has **no** route-string check.
   - **From S2d3:** exactly one `wr.RequestOnboardingDraft(`, in `host/daemon/surface_onboarding_actions.go`.
   - **From S2d6:** exactly one `ro.ReadOnboardingAction(`, in the same file.
   - `FreezeOnboardingDraft`, `ConfirmOnboarding`, `ClaimOnboarding` and `CancelOnboarding` stay at zero outside `host/store`.
   - **New route check:** the literal `/surface/onboarding-actions` appears in production Go only as the one `const onboardingPath` line in that file.
   - **New switch check:** no production assignment to `onboardingDirs` (`onboardingDirs\s*=` or `onboardingDirs:`) anywhere. A test-file assignment is the positive control.
   - Each of these controls must fail when injected into a disposable copy:
     - a duplicated allowed call;
     - the allowed call moved into a copy of `surface_operator.go`;
     - the route literal in `surface_operator.go`;
     - an `onboardingDirs` assignment in `daemon.go`.
   - Base reading: all counts are 0.
6. **`build-pair`** (`:671`). From S2d3, the perl rename also covers `host/daemon/surface_onboarding_actions.go` for the due APIs, so the renamed tree still builds and `left` stays 0. Measured on T2: unedited, it gives rc 3 with `left=2`. The injected-use controls in `surface_operator.go` remain and must still fail.
7. **`fmt`, `no-exec-site`, `no-mint-judge`.** Unchanged; `:948`, `:954` and `:965` already cover the new file.

## Collision surface

| Surface | Collides with | Rule |
|---|---|---|
| `host/daemon/daemon.go` `:530` field and `:1350` chain | Row 303 (allowances), row 307 (preview edge hygiene) | One-line chain; never gofmt |
| `host/daemon/surface_operator.go` | Shared guard helpers; V4 | Read-only |
| `host/store/onboarding_claim_test.go` | S2c | Rider only |
| QUICKSTART | Row 273 S2h, not landed | No text in S2d |

Recheck open PRs and active slots for these files, and for a new credentials migration, at routing.

## Premises found false

1. **Design §7 and the S2 collision table cite `daemon.go:1313–1314` for the allowance routes and `:1334` for `operatorRoutes(mux)`.** At `fdf35317` they are `:1321–1322` (`mux.HandleFunc("GET /surface/allowances.json", …)`, `mux.HandleFunc("POST /surface/allowances", …)`) and `:1350`. Stale cites, not a design change.
2. **The S2c plan's runner-edit bullet says "Reject `/surface/onboarding-actions` anywhere in production Go".** The runner's `no-onboarding-caller` (`:787–939`) has no route-string check. Its only literal checks are the API regex (`:793`) and raw sibling SQL. S2d adds the check (runner edit 5) in its narrower allow-one-const form.
3. **"`build-pair` needs no change" (implicit in S2c Gc).** It reds as soon as the first production caller lands: measured rc 3, `left=2`, on the T2 sketch. Runner edit 6.
4. **"Never gofmt the file" was said of daemon.go only.** Five more `host/daemon` files are not gofmt-clean at the base (see G).
5. **The S2 outline's "S2d ~860; cap ~1,000"** was extrapolated from the analogue. Measured with S2c's ratios, it is 987 planned and 1,302 stressed. Hence S2d/S2d′.
6. **The S2d outline says "The runner's `fmt`/`no-exec-site`/`no-mint-judge` already list it".** True for the new file. False for the rider's `host/store/onboarding_claim_test.go`, which is not in TOUCHED (`:55–59`).

**Design questions:** none. Everything above is a plan concretion or a stale cite.

## Verification log

All measurements were made at `fdf35317` in a read-only worktree, with trials in `~/.ailang/state/world-iter569/plan-scratch/`. Load averages during the runs were 3.8–6.4.

- **V1.** `git rev-parse HEAD` → `fdf35317cf2fbfc4f60d197bd4f3f94eefe4f830`.
- **V2.** S2c ratios use the numstat instrument above, 15 merges.
- **V3.** `grep -n` cites:
  - `daemon.go:498` `humanMu sync.Mutex`; `:530` `approveNow func() int64`; `:1321–1322`; `:1350`;
  - `surface_operator.go:21`, `:139–140`, `:187–199`, `:220–221`, `:241`;
  - `surface_approve.go:32`, `:39`, `:50` `isOlderStore`, `:76–83`;
  - `surface_confirm.go:72`;
  - `handlers.go:131`, `:295`.
- **V4.** `operator_action.go:239–303`, quoted in the S2d1 table. `:50` `const operatorResolvedMax, operatorPresetMax = 64, 51`.
- **V5.** `verbs/operator.go:48`, `:52`, `:55`, `:190`.
- **V6.** Store:
  - `onboarding_actions.go:54`, `:104–109`, `:112`, `:121`, `:162`, `:165`;
  - `onboarding_confirm.go:61`;
  - `onboarding_cancel.go:9`;
  - `operator_actions.go:41`.
- **V7.** Rider base lines: `onboarding_claim_test.go:314`, `:378`, `:896`, `:937`, `:989`.
- **V8.** Censuses: `route_table_test.go:52`; `surface_approve_test.go:24`; `surface_approve_post_guard_test.go:132`, `:168`; `context_roots_test.go:154`, `:207`, `:250`.
- **V9.** S2d1 trial T3 (`git archive` of HEAD → scratch repo `3aa15e6`, trial commit `da822fd`). `git diff --numstat` → `76 0`, `89 0`, `9 2`.
- **V10.** Every T3 fence above passed.
- **V11.** On T3:
  - `fmt`, `no-exec-site`, `no-mint-judge` and `no-onboarding-caller` each give rc 0;
  - `named-s2c9` gives rc 0, with store 490, authority 38 and preview 1;
  - `build-pair` gives rc 0.

  Logs are in `tools/outside/20261219T161845-30677` and `…162431-48508`.
- **V12.** Mutants run through `tools/mut.py` (`mut-s2d1p.jsonl`, `mut-s2d1p-b/`): 20/20 killed. The first M4 form (`→ false`) was a compile error (unused import) and was not credited; it was re-run as `&& false` and killed.
- **V13.** On the pristine base B, `mut-rider-base/`: R1 is killed at `:896`; R2, R3 and R4 survive `TestOnboardingClaim`.
- **V14.** C1 (`cr-mut.log`) red at `:207`/`:252`; control (`cr-control.log`) ok.
- **V15.** Full-decoder trial T: 109/126/11. 15 preset mutants killed (`mut-s2d1.jsonl`).
- **V16.** HTTP sketch T2 (`ee247d6`): `daemon.go` +4/−1, new file 311. It builds, passes vet, and passed a smoke test (deleted afterwards):
  - off gives 503;
  - on gives 200 with target `app.proposed.json`;
  - a retry gives the same id;
  - the card escapes `/rig/&lt;b&gt;x&lt;/b&gt;`;
  - each route-shape refusal was as listed.
- **V17.** Routing probe on the base code: direct registration gives 307, 405 text (Host unchecked) and 404 text. The wrapper gives 400 JSON, 405 JSON, 421 JSON and 400 JSON.
- **V18.** On T2: `no-onboarding-caller` gives rc 1 ("onboarding API uses outside declarations=2"); `build-pair` gives rc 3 (`left=2`).
- **V19.** The V4/approval daemon parity set passed on both T3 and T2, 23 tests:
  - `TestOperatorCardAssets`, `…FinishLinkedCard`, `…FinishCardRejectsForeignPRLink`;
  - `…ConfirmHTTP`, `…ConfirmProjection`, `…ConfirmationAdmissionNeighbours`;
  - `…FinishAdmission`, `…HerdrSurface`, `…ReviewRefusesForgedCatalogue`;
  - `…ReplayConflicts`, `…AdmissionHTTP`, `…LinksProjection`;
  - `TestApprovalGuards`, `TestApprovePOST*` ×4;
  - `TestDaemonCredentialWriterSites`, `TestFrozenV1RouteTableMatchesMux`;
  - `TestSurfaceAllowances*` ×2;
  - `TestSurfaceOnboardingProfilesAndPresets`, `TestApprovalRoutesRegistered`.
- **V20.** Census negatives on a copy of T2 (`neg-census.log`): `route_table_test.go:53` and `surface_approve_post_guard_test.go:169` both red.
- **V21.** `grep -rn 'onboarding-actions' --include=*.go host cmd` finds nothing at the base. The positive control, `surface/operator-actions`, is found in 13 Go files under `host` and `cmd` (`grep -rln … --include='*.go'`).
- **V22.** Row 273 S2h is not on `origin/dev` (`git log --grep S2h`: planning and mission docs only).
- **V23.** `jq -r '.ratchet.scope[]' design_docs/semantic-laws.json | grep -c daemon` → 0.

## Judge r1 and amendment E1 (controller, iteration 569)

The judge was Agent `sonnet` (`claude-sonnet-5-5`) in its own slot `judge-1` at the plan commit `bcdb8ba5`; the planner was Agent `opus`. It scored the plan **PASS 82, 0 blocking** (fidelity 21, premises 16, executability 20, budget 11, safety 14). It re-ran all 20 trialled S2d1 mutants in a scratch copy of T3 and each was killed on the planned child and line (R4 at `-count=40`); with the base `onboarding_claim_test.go`, R2 and R3 survive, so the rider adds coverage. It re-measured 36 premises: 33 matched. Report: `~/.ailang/state/world-iter569/judge-scratch/REPORT-r1.md`.

**Controller reproduction.**
- **Finding 1 (cost):** the test column of **Measured cost** sums to **2,234**, not 2,034 (`160+181+178+302+173+359+224+383+274`, shell arithmetic); 2,234 ÷ 1,286 = **1.74×** planned and 2,234 ÷ 812 = **2.75×** raw. The production column (402, 1.04×) and the planned totals (1,286 and 387) re-add exactly.
- **Finding 9 (runner):** `host/store/onboarding_claim_test.go` is already in the runner's `TOUCHED` list (`world-iter568/run-scratch/outside-s2.sh:62`; added at iteration 559, per the header comment at `:13`).

**Amendment E1** (binding on S2d1–S2d6; the judge's proposed text where it gave one):
- **(a) Cost.** Tests run **1.74×** planned, not 1.58×. At stress, S2d ≈ **920** and S2d′ ≈ **457** (≈1,377 in all), so the S2d/S2d′ split stands under each 1,000 cap with a thinner margin. **S2d3 (≈262) and S2d6 (≈257) exceed the 250 hard cap at stress**: the controller re-estimates each with 1.74× before routing, and their pre-declared a/b split points are the expected route, not a contingency.
- **(b) S2d4 F2.** The planned `path` child asserts status and class only, so removing the clean-path check survives (judge-reproduced on the T2 sketch: `/surface/./onboarding-actions`, a trailing slash and `/../` still return 400 JSON). The child also asserts the reason text, or adds a `GET …/<valid id>/./status.json` case that the mutant turns into 404.
- **(c) S2d4 F5.** The `family` child must use an **existing** row id (or POST), since an unknown id returns 404 with or without the mutant.
- **(d) S2d5 G6.** "A two-line swap" is void: `enabled` depends on the decoded kind, so it cannot move above `readOperatorPOST` that way. The executor writes the concrete reorder and reports its kill line on `order`.
- **(e) S2d6 D1.** `html/template` → `text/template` does not compile (`template.CSS(...)`), so it is a compile error, not a kill. Replace it with a mutant that compiles and removes escaping on one rendered field (e.g. the reviewed path or reason passed as `template.HTML`), killed on `card`.
- **(f) S2d1 R2, R3.** The plan text ("also runs UPDATE …") rolls back with the transaction and survives as worded. The binding mutants are the planner's executed ones in `world-iter569/plan-scratch/tools/s2d1p-mutants.json` (with `tx.Commit()` and the approvers UPDATE).
- **(g) `humanMu`.** Add one mutant: remove `d.humanMu.Lock()`/`Unlock()` in the POST handler; S2d4's concurrent `retry` child under `-race` must kill it, and the executor reports the line. This supersedes "`humanMu` is not mutated" above.
- **(h) Runner.** The `v4-daemon` leg gets a negative control when the controller wires it (a deliberately absent test name makes the leg rc ≠ 0). "Premises found false" (6) and runner edit 2 are void: no `TOUCHED` change is needed for the claim test.
- **(i) Cites.** `context_roots_test.go:NNN` means `host/store/context_roots_test.go`.
- **(j) Design concretions.** `onboardingDirs` (nil in production), the `503 OnboardingDisabled` refusal and the `d.onboardingRoutes` wrapper are plan decisions under design §6 ("kinds stay disabled in production until S3/S5") and the S2 plan's "S2d decides and records which". They add no route, flag, schema or CLI surface beyond the design's, and S3/S5 fill or remove them; they are not design changes. O02's innerHTML mutant stays with S3/S5, as disclosed; D1–D3 (with E1(e)) cover escaping here.

## S2d1 result, judge r1 and amendment E2 (controller, iteration 570)

**Base.** `b0592789` (this plan's merge `096b2d21` plus the iteration-569 record). Between `fdf35317` and it, only attended #1107 touched Go (`host/daemon/surface_app_agentq.go`, `surface_app_runs.go` and its test): no file in S2d1's scope, and no context root, exec site or route.

**Delivered in one run** (OpenAI `codex gpt-6.2-sol` through the codex lane recipe, 561 s, `workspace-write` sandbox), commit `8bad74e6`: **182** own changed lines (`surface_onboarding_actions.go` +76, `surface_onboarding_actions_test.go` +95, `onboarding_claim_test.go` +9 −2) against 200 planned. S2d stands at **182 of 1,000**.
- The production file and the rider are byte-identical to the planner's trial (`plan-scratch/T3` `da822fd`); the executor said so. The test file adds six lines to `profile-propose` (a second project, `2nd-app` at `/rig/other`) and widens `json`, `kind` and `input` with a nested case alias, a short kind alias and a digit-leading invalid project.
- Executor evidence (then checked): the fence under G with **10** names, every line `true`; every JSON mutant killed on its own child line except the JSON's M4 form, which does not compile (it removes the only `verbs` use) and earns nothing. The plan-table M4 (`… && false`) is killed on `input` :92. C1 is killed at `host/store/context_roots_test.go:207` with Background 70 → 71. R1 :900 (the new `errors.As` line, SQLite 2067), R2 `cap` :944, R3 `sequential` and `race` :380, R4 `duel` :997 (1 of 40). On the base claim test R2, R3 (both modes) and R4 survive (R4 0 of 40). Four own mutants killed.

**Runner** (`world-iter570/run-scratch/outside-s2.sh`, sha256 `998b468c…41c41`, 1,010 lines): re-pinned to `b0592789`; `named-s2d1` = `named-s2c9` plus `gate named-s2d1-daemon 900 ./host/daemon TestOnboardingRequest` with the four children; `v4-daemon` = the V19 23-test set; `v4-daemon-negctl` = the same plus one absent name (E1(h)).
- **Base negative control** (`base-1` at `b0592789`): `named-s2d1-daemon` rc 3 with exactly the five new names missing; store 490, authority 38, preview, sketch (186/186) and approval green; `v4-daemon` rc 0 (68 PASS lines); `v4-daemon-negctl` rc 3 naming only the absent name.
- **Executor fence, controller re-run outside the sandbox** at `8bad74e6`: every line rc 0 (gofmt, vet, linux vet, compile, seven `onboarding_gate`s `true`, both race legs). At the base only gofmt (absent files) and `TestOnboardingRequest` (`false`) were red.
- **Commit fence** (`named-s2d1` + Gc + `v4-daemon`) at `8bad74e6`: all 21 legs rc 0 (`named-s2d1-daemon` 5 PASS, `race` 478, `no-onboarding-caller`, `build-pair`, `no-exec-site`, `no-mint-judge` green).

**Judge r1** (Agent `sonnet`, slot `judge-1` at `8bad74e6`, ended clean; mutation in `world-iter570/judge-scratch/`): **PASS 93, 0 blocking**, 3 non-blocking (fidelity 24/25, non-vacuity 29/30, test quality 19/20, scope 15/15, safety 6/10). It re-ran the fence (rc 0), all 19 JSON mutants and the plan-table M4 and C1 (all killed on their own child lines as above), the rider mutants at HEAD and on the base claim test (R2, R3, R4 survive the base; R1 is killed at :896 on the base too, F1 sharpens its diagnostic), and 12 diff-anchored mutants of its own (11 killed; the empty-checkout `IsAbs` bypass survives as equivalent, since `path.Clean("")` is `"."`).
- **F1.** `EpisodeIDPattern`'s 64-character bound (`{0,63}`, `host/verbs/operator.go:48`) has no 64/65-character case. The bound is in `verbs`, not this diff. → **E2(b)**.
- **F2.** On the NUL path `decodeOnboardingDraft` returns a populated draft with the error (`surface_onboarding_actions.go:75`); no test asserts a zero draft on error. Safe while every caller checks `err`, which S2d3's handler does by plan decision 7 step 2. Controller-confirmed by reading `:75`. → **E2(a)**.
- **F3.** The empty-checkout survivor is equivalent. No change.

**Amendment E2** (binding on S2d2):
- **(a)** `decodeOnboardingDraft` returns the zero `onboardingDraft` with every error, and `obRefused` asserts the zero draft, so a refused body can never hand a caller a target or input.
- **(b)** `input` gains a 64-character project (admitted) and a 65-character project (refused).
- Both fit S2d2's budget (re-estimate before routing as E1(a) requires).

## S2d2a result, judge r1 and amendment E3 (controller, iteration 571)

**Split taken.** Re-estimated per E1(a) before routing, S2d2 with E2 came to ≈ 250 (production ≈ 90, tests ≈ 155 at 1.74×), over 225. So it ran as the pre-declared **S2d2a** (preset input plus E2), re-estimated at ≈ 119. **S2d2b** (status projection and refusal map) is the next run.

**Base.** `f5487feb`: the S2d1 merge, the iteration-570 record, and #1113, which touched only `host/surfacepage/app/app.css` and `app.js`. Both S2d2a files are byte-identical at `a5dbca96` and `f5487feb`.

**Delivered in one run.** OpenAI `codex gpt-6.2-sol` ran through the codex lane recipe: probe rc 0, then 439 s in a `workspace-write` sandbox. Commit `f1b60c44` changes **95** own lines: `surface_onboarding_actions.go` +37 −1 and `surface_onboarding_actions_test.go` +52 −5. S2d stands at **277 of 1,000**.
- **Production** matches the planner's full-decoder trial with two exceptions:
  - `verbs.MaxPresetName` replaces the literal `51`;
  - E2(a): the NUL path now returns `onboardingDraft{}` with its error, and only the success path returns a populated draft.
- **Tests:**
  - new child `preset-create`;
  - preset arms in `json` (an unknown input key, plus an `se_tools` type error that now also asserts the zero draft) and in `input` (ten field refusals);
  - `kind` drops `preset-create`;
  - `obRefused` asserts `reflect.DeepEqual(d, onboardingDraft{})` (E2(a));
  - `input` gains the 64-character project (admitted, `:116–118`) and the 65-character project (refused, `:120`) (E2(b)).

  Every S2d1 witness is kept.
- **Executor evidence** (then checked):
  - The fence under the 11-name G: every line `true`.
  - M7–M18: all 15 killed on their planned children.
  - Z1 (a populated draft on the NUL error) is killed at `input :132`, and it survives the base `obRefused`.
  - Z2: `{0,64}` is killed at `:120` and `{0,62}` at `:118`.
  - C1 is killed at `host/store/context_roots_test.go:207`, with Background 70 → 71.
  - One own mutant: dropping `model` before encoding is killed at `preset-create :74`.

**Runner** `world-iter571/run-scratch/outside-s2.sh` (1,012 lines; `BASE_SHA` re-pinned to `f5487feb`). The leg `named-s2d2a` is `named-s2d1` plus `TestOnboardingRequest/preset-create`.
- **Base negative control** on `base-1` at `f5487feb`: `named-s2d2a-daemon` gave rc 3, naming exactly `preset-create`. The predecessor `named-s2d1` stayed green, with store 490, authority 38, preview, sketch 186/186 and daemon 5.
- **Controller re-run** of the executor fence at `f1b60c44`, outside the sandbox: every line rc 0.
- **Commit fence** (`named-s2d2a` + Gc + `v4-daemon`): all 27 leg `.rc` files are 0, including `named-s2d2a-daemon` (6 PASS), `race` (478) and `v4-daemon` (68).

**Judge r1.** Agent `sonnet` ran in slot `judge-1` at `f1b60c44`; it ended clean, with its mutation in `world-iter571/judge-scratch/`. It scored **PASS 95, 0 blocking**: fidelity 29, verification 30, test quality 18, scope 10, safety 8.
- It re-ran the fence (rc 0) and the plan's M7–M18.
- It ran the E2(a) populated-draft mutants. On the preset path the kill is at `:139` and on the final return at `:132`; the preset mutant survives the base `obRefused`.
- It ran both E2(b) halves (`:118`, `:120`).
- It ran nine diff-anchored mutants of its own, and all were killed. They cover:
  - a dropped `model` or `profile` key;
  - the `agy` literal;
  - the `se_tools` tag;
  - `omitempty` on `Model`;
  - swapping `Model` and `Mode`;
  - the profile gate;
  - the `se-tools` literal;
  - a server-side `remote` default.

**Controller reproduction.**
- **Judge M7 is a miscount.** The judge's own log (`judge-scratch/mut1.out`) shows its M7 failed to compile: `undefined: approval.Unmarshal`. Its report nevertheless lists M7 as killed at `:101`. The controller re-ran M7 in a copy of `f1b60c44`, replacing `approval.DecodeOperatorObject(body.Input, &p, …nine keys…)` with `json.Unmarshal(body.Input, &p)`. The results:
  - the control passes;
  - the mutant compiles and fails only `json`, at `:101` (`"protocol":"acp"` accepted);
  - the other four children pass;
  - the file is restored by sha256 and passes again.

  So M7 *is* killed, as the executor reported, but the judge's line for it is not evidence. Every other judge kill line was read in its log.
- **F1:** the preset `profile` has no 65-character witness. It shares `EpisodeIDPattern` with `project`, whose boundary E2(b) witnesses. Confirmed: no preset `profile` case of 64 or more characters.
- **F2:** NUL is witnessed only through the profile checkout (`:130`). Confirmed. The NUL check is shared, after encoding. But `model`, `base` and `remote` are preset strings with no lexical filter beyond non-empty, so a NUL there is caught only by that shared check.

**Amendment E3** (binding on S2d2b):
- **(a)** S2d2b is the status projection and refusal map (S1–S4, E1–E4). Re-estimate it at 1.74× tests before routing. The planned ≈ 101 becomes ≈ 138.
- **(b)** `input` gains a preset NUL case in `model` (`"model":"a\u0000b"`, refused `NUL`, zero draft) and a 65-character preset `profile` (refused `profile`).
- **(c)** Judge directives require, for each mutant, the compile status as a separate line. A mutant whose build failed is reported `COMPILE-ERROR`, never as a kill. The controller reads the judge's raw mutation log for every kill it relies on.

## S2d2b result, judge r1 and amendment E4 (controller, iteration 572)

**Re-estimate.** Per E3(a), S2d2b (projection, refusal map and E3(b)) was re-estimated at ≈ 138 before routing, under 225, so it ran whole.

**Base.** `12f55eca`: the S2d2a merge `1a8e09b4` plus the iteration-571 record. Both S2d2b files are byte-identical at `1a8e09b4` and `12f55eca`.

**Delivered in one run.** OpenAI `codex gpt-6.2-sol` ran through the codex lane recipe: probe rc 0, then 575 s in a `workspace-write` sandbox, not capped. Commit `5b8b709f` changes **144** own lines: `surface_onboarding_actions.go` +56 and `surface_onboarding_actions_test.go` +88, nothing deleted. S2d stands at **421 of 1,000**.
- **Production:**
  - `const onboardingPath = "/surface/onboarding-actions"`, moved forward from S2d3 because the projection needs it. It is the one production occurrence of the literal.
  - `onboardingStatus` (twelve fields in decision 9's order) and `onboardingStatusFor`, in V4's `operatorStatusFor` shape: an exact switch over the schema's ten states (the sketch's space-delimited `strings.Contains` membership is gone, so a multi-state string such as `draft requested` is refused), then the id and kind check, then the links.
  - `onboardingError` (decision 8), in V4's `operatorError` order. The BadRequest reason is V4's "invalid reviewed action" (the directive asked for V4's wording; the sketch said "invalid onboarding draft").
- **Tests:**
  - new child `projection`: all ten states for both kinds with exact links; the exact JSON of a full projection (with `terminalAt`), of a draft (without it) and of an unavailable one; seven unavailable cases (unknown state, a multi-state string, empty id, `oa-XYZ`, `profile-activate`, `start`);
  - new child `errors`: the seven classes through `httptest.NewRecorder` with wrapped errors, each checking status, class, a non-empty reason, `no-store`, `nosniff`, and `Retry-After` exactly `1` on Busy and absent elsewhere;
  - E3(b) in `input`: a 64-character preset profile admitted (`:122–124`), a 65-character preset profile refused (`:125`), and a preset NUL in `model` refused (`:126`).
- **Executor evidence** (then checked): the fence under the 13-name G, every line `true`; S1–S4, E1–E4, S5–S7, E5–E7, E3b-1, E3b-2 and three own mutants, 19/19 built and killed on their named children.

**Runner** `world-iter572/run-scratch/outside-s2.sh` (1,013 lines; `BASE_SHA` re-pinned to `12f55eca`). The leg `named-s2d2b` is `named-s2d2a` plus `TestOnboardingRequest/projection` and `/errors`. `families()` now also covers `named-s2d*`: since iteration 570 the S2d legs had checked only the `envelope` proof family, not all eight.
- **Base negative control** on `base-1` at `12f55eca`: `named-s2d2b-daemon` gave rc 3, naming exactly `projection` and `errors`. The predecessor `named-s2d2a` stayed green, and all eight proof families passed on both legs.
- **Controller re-run** of the executor fence at `5b8b709f`, outside the sandbox: all 13 lines rc 0.
- **Commit fence** (`named-s2d2b` + Gc + `v4-daemon`): all 27 leg `.rc` files are 0, including `named-s2d2b-daemon` (8 PASS), `race` (478) and `v4-daemon` (68).

**Judge r1.** Agent `sonnet` ran in slot `judge-1` at `5b8b709f`; its mutation is in `world-iter572/judge-scratch/`. It scored **PASS 96, 0 blocking**: fidelity 29, verification 30, test quality 18, scope 10, safety 9.
- It re-ran the fence (rc 0) and ran 50 mutants: the plan's S1–S4 and E1–E4, four E3(b) mutants, and 35 of its own from the diff (omitempty on each field, field swaps, reason texts, each status, `Retry-After`, the writer, kind variants, link handling and the const).
- Per E3(c), each mutant carries a build line. 49 built and were killed on their named child. One (O17, `&&` → `||` in the kind check) was `COMPILE-ERROR` because `go test`'s vet pass rejects it as a "suspect or"; it was not counted, and its compiling replacements O17b and O17c were killed at `:163`.
- **Controller check:** the raw log `judge-scratch/mut1.out` agrees with the summary: 49 `build: OK` lines, each with a kill on its named child (28 `projection`, 17 `errors`, 4 `input`), and one `build: COMPILE-ERROR`.
- Findings, both non-blocking: (1) `onboardingError` never uses its receiver, so the test calls it on a nil `*Daemon` (the plan's shape); (2) the `errors` child checks only that each reason is non-empty, so a reworded reason survives. Confirmed by reading the test: `body.Reason == ""` is the only reason check.

**Amendment E4** (binding on S2d3):
- **(a)** S2d3 does not add `onboardingPath`; it reuses the const. The runner's route check (runner edit 5) counts exactly one production line, the const.
- **(b)** The BadRequest reason becomes "invalid onboarding draft" (the sketch's wording: a draft has not been reviewed), and the `errors` child pins each class's exact reason text.
- **(c)** Re-estimate S2d3 at 1.74× tests before routing. E1(a)'s stress figure (≈ 262) already exceeds the 250 cap, so the pre-declared S2d3a/S2d3b split is the expected route.

## S2d3a result, judge r1 and amendment E5 (controller, iteration 573)

**Re-estimate.** Per E4(c), S2d3 was re-estimated at 1.74× tests before routing. The whole of it is over the 250 cap, so the pre-declared split routed. S2d3a (wrapper, dispatch, decode, `off`, E4(a)–(b)) was ≈ 160 and ran whole.

**Base.** `96656126`: the S2d2b merge `95affad7`, the iteration-572 record and #1118, which touched `host/surfacepage/app/app.css` only. All three S2d3a files are byte-identical at `cc160f08` and `96656126`, and `host/daemon/daemon.go` is byte-identical at `fdf35317` and `96656126`, so the executor fence's numstat line against `fdf35317` is exact.

**Delivered in one run.** Anthropic `claude-sonnet-5-5` ran through the claude CLI lane recipe; codex was over its daily ration, so the resolver gave `recipe claude:claude-sonnet-5-5`. The probe was rc 0; the run took 200 s, under its 2,700 s cap. Commit `452128b5` changes **139** own lines (+125 −14). S2d stands at **560 of 1,000**.
- **`daemon.go` +4/−1:**
  - the field `onboardingDirs onboardingDestinations`, after `approveNow`, with a one-line comment; `New` never sets it;
  - the chain `d.surfaceFontPaths(d.onboardingRoutes(d.operatorRoutes(mux)))`.
- **`surface_onboarding_actions.go` +49 −1:**
  - `onboardingDestinations`;
  - `onboardingRoutes`, a line-for-line sibling of `operatorRoutes`;
  - `handleOnboardingRoutes`, POST branch only: an unclean path gets 400 "use the exact onboarding action path", an exact-path POST is dispatched, and anything else gets 405 "use POST to request an onboarding draft";
  - `handleOnboardingRequest`: `readOperatorPOST`, then the decode (400 "send kind, operationId and the kind's closed input"), then the off switch (503 `OnboardingDisabled` "onboarding actions are not enabled on this service"), then E5(a)'s interim arm;
  - E4(b): the `ErrOperatorInput` reason is "invalid onboarding draft".
- **Tests +72 −12:**
  - E4(b): the `errors` child pins every class's exact reason;
  - new child `off`, on `newOperatorHTTP` (the rig `New` builds, served by `Handler()` through `httptest.NewServer`). It checks that `onboardingDirs` is nil, that both kinds get 503 `OnboardingDisabled` with the exact reason, that with only `profile-propose` enabled `preset-create` is still 503 and `profile-propose` reaches the 501 arm, and that two decode failures while off are 400. The credentials file's sha256 and size, the `onboarding_actions` row count (0, read through a `mode=ro` connection) and `f.evidence()` are unchanged.

**Runner** `world-iter573/run-scratch/outside-s2.sh` (1,040 lines; `BASE_SHA` re-pinned to `96656126`):
- `named-s2d3a` is `named-s2d2b` plus `TestOnboardingRequest/off`;
- new leg `daemon-hunk` (runner edit 2): `daemon.go` is exactly +4/−1 against the base. Its negative control, the candidate plus one blank line, reads `5	1`;
- `no-onboarding-caller` gains runner edit 5's two new checks, each with an injected scan-only control:
  - the route literal appears in production Go only as the const line;
  - nothing in production assigns `onboardingDirs` (`onboardingDirs\s*=[^=]` or `onboardingDirs:`), while test files hold ≥ 1 assignment (the positive control).
- Runner edit 6 (`build-pair`) and the `RequestOnboardingDraft` allowance in edit 5 are due with S2d3b, the first checkpoint that calls the API.
- **Base negative control** on `base-1` at `96656126`:
  - `named-s2d3a-daemon` gave rc 3, naming exactly `TestOnboardingRequest/off`;
  - `daemon-hunk` gave rc 1 (`[]`);
  - `no-onboarding-caller` gave rc 3, on the test-assignment positive control alone: 0 test assignments, and the literal and production-assignment checks passed;
  - the predecessor `named-s2d2b` stayed green.
- **Controller fence** at `452128b5`, outside any sandbox: all 15 lines of S2d3's `executor_fence` rc 0, with the 14 S2d3a families (S2d3's required families without `draft`). On the base only `onboarding_gate TestOnboardingRequest` and the numstat line were red.
- **Commit fence** (`named-s2d3a` + `daemon-hunk` + `v4-daemon` + Gc + U): all **43** leg `.rc` files are 0. They include `named-s2d3a-daemon` (9 PASS), `v4-daemon` (68), `race` (478), whole `daemon` and `cmdworldd`, `verifygate`, and `all` (52 packages ok, 0 FAIL). `older-reader`'s one `--- FAIL` line is its designed negative arm ("all arms as expected").

**Executor mutants** (its claims; checked below): P1, P2, P3, P7, R1, R2 and O1–O4 were built and killed on their named child. X1–X4 (family prefix, unclean-path arm, 405 status, `path.Clean` family check) survived, all owned by S2d4.

**Judge r1.** `pi:openrouter/minimax/minimax-m3` ran in slot `judge-1` at `452128b5`, chosen by the resolver as `reroute … generator-equals-judge`. The lane verdict was `ok` after 379 s with 148 tool executions. It scored **PASS 97, 0 blocking**: fidelity 25, gates 19, mutation 23, scope 15, safety 15.
- pi's sandbox denies `bind()`, so the judge ran `off` and `TestOperatorAdmissionHTTP` in its `.judge/m1` copy through a patched local transport: 8/8 and 9/9 PASS, and race ×10 PASS.
- It ran 21 mutants (raw log `.judge/m1/mut1.out`: 21 `build: OK`, 16 killed, 5 survived, 0 compile errors, matching its summary):
  - P1, P3, P7, the seven E4(b) reason pins and its own O1–O5 and O8 were killed;
  - O6 (chain order) survived and is equivalent;
  - O7 (`path.Clean` family check), O10 (405 status) and O11 (unclean-path status) survived and are owned by S2d4;
  - O9 (body cap) survived and is owned by S2d5.
- **Controller reproduction on the real `httptest` server**, in a fresh extract of `452128b5`, with each file restored by sha256 and a green final control: P2 was killed at `:237` ("New set onboardingDirs = map[profile-propose:{0 0}]"); P3 at `:273` ("404 404 page not found"); O5 (the off arm returns without writing) at `:273` ("200 , want 503").

**Amendment E5** (binding on S2d3b and later):
- **(a) Interim arm.** In S2d3a an enabled kind gets `501 NotWired` "onboarding drafts are not written yet". This was a controller decision for the split; it is unreachable in production because `New` leaves the map nil. S2d3b deletes the arm and moves the `off` child's enabled-`profile-propose` assertion (`:278`) into `draft`. P1 then dies there on the store write.
- **(b) S2d3b scope.** Decision 7 steps 4–10, `newOnboardingHTTP`, the `draft` child, and P4–P6. Runner edit 5's first half applies: exactly one `wr.RequestOnboardingDraft(`, in this file. So does runner edit 6: `build-pair` renames the due API in this file too. Re-estimate at 1.74× before routing.
- **(c) Runner positive control.** The test-assignment positive control also matches the `off` child's diagnostic string at `:237` ("New set onboardingDirs = %v"). S2d3b tightens it to statement-shaped assignments, so a string can never satisfy it.
- **(d) Survivors are carried by name.** S2d4's directive names the family prefix, the `path.Clean` family check, the unclean-path arm and the 405 status as its mutants. S2d5's directive names the body cap. O6 (chain order) is equivalent, because the two wrappers own disjoint families.
- **(e) Judge note corrected.** The judge's NB4 said P2 could not be measured as a one-line mutant, because `daemon.go` does not import `approval`. The string-keyed literal `onboardingDestinations{"profile-propose": {}}` needs no import: the executor ran it, and the controller reproduced the kill at `:237`.

## S2d3b result, judge r1 and amendment E6 (controller, iteration 574)

**Re-estimate.** Per E5(b), S2d3b was re-estimated at 1.74× tests before routing: ≈ 145 (production ≈ 33, tests ≈ 112), under 225, so it ran whole. With it, S2d3 is complete.

**Base.** `a18801ea`: the S2d3a merge `52e96b9d` plus the iteration-573 record. Both S2d3b files are byte-identical at `52e96b9d` and `a18801ea`.

**Delivered in one run.** Anthropic `claude-sonnet-5-5` ran through the claude CLI lane recipe; codex was over its daily ration, so the resolver gave `recipe claude:claude-sonnet-5-5`. The probe was rc 0; the run took 440 s and 17 turns, under its 2,700 s cap. Commit `fd9bc829` changes **113** own lines (+108 −5). `daemon.go` is untouched. S2d stands at **673 of 1,000**.
- **`surface_onboarding_actions.go` +30 −3:** decision 7 steps 4–10 in V4's `handleOperatorRequest` shape, after the unchanged off switch (now `dir, enabled := …`): `humanMu`, `readCtx`, `store.CanonicalPath`, the reused `openConfirmationWriter`, a random `oa-` + 32-hex id from `crypto/rand`, exactly one `wr.RequestOnboardingDraft(` with the kind's trusted `DestinationID`, and `writeApprovalJSON(200, onboardingStatusFor(row, d.approveNow()))`. E5(a): the interim `501 NotWired` arm is deleted.
- **Tests +78 −2:**
  - `newOnboardingHTTP(t, kinds...)` over `newOperatorHTTP`: each kind gets its own `t.TempDir()`, its `syscall.Stat_t` device and inode become the kind's `OnboardingFileID`, and the map is assigned to `f.d.onboardingDirs` (a statement-shaped test assignment);
  - `countOnboardingRows`, a `mode=ro` row count;
  - new child `draft`: both kinds through `Handler()`; 200, `application/json`, `no-store`; the exact projection (`oa-[0-9a-f]{32}`, `draft`, target, `now`/`createdAt` = rig now, `expiresAt` = now + 600, both links, no reason); the stored row read through `OpenCredentialsReadOnly` + `ReadOnboardingAction` (canonical store path, the kind's dev and ino, basename, state, operationId, and the canonical input bytes as literal JSON); two rows; V4's `actions` and `operations` counts unchanged;
  - E5(a): the `off` child's 501 assertion is deleted; every other `off` assertion is kept.
- **Executor deviations** (each checked):
  - the preset POST carries its own operationId (`fedcba98…`), because a second POST on the shared `obOp` is the store's retry or conflict path, not a second draft;
  - P1 and P5 as the plan writes them do not compile once `enabled` and `dir` are used; they ran as `if !enabled && false {` and `{Dev: 0 * dir.Dev, Ino: 0 * dir.Ino}` (→ E6(b));
  - `measure` stays inside `off`.
- **Executor mutants** (its claims; checked below): P1 (compiling form; killed in `off` at `:351`, 400 from the store), P4, P5 (compiling form), P6 and O1–O6 killed in `draft`; O7 (a direct `store.OpenCredentials`) survives `TestOnboardingRequest` and is killed by `TestDaemonCredentialWriterSites` at `surface_approve_post_guard_test.go:169`; O9 (a constant lookup kind) killed at `:302`; O8 (`CanonicalPath` dropped) survives (→ E6(c)).

**Runner** `world-iter574/run-scratch/outside-s2.sh` (1,067 lines; `BASE_SHA` re-pinned to `a18801ea`):
- `named-s2d3b` is `named-s2d3a` plus `TestOnboardingRequest/draft`;
- runner edit 5, first half: `no-onboarding-caller` requires exactly one `wr.RequestOnboardingDraft(` in `surface_onboarding_actions.go`, filters only that line from the API-use count, and carries two scan-only controls (a duplicated call counts 2; the call moved into a copy of `surface_operator.go` counts as a use);
- E5(c): the test-assignment positive control counts statement-shaped assignments only; a diagnostic-string control (`t.Fatalf("New set onboardingDirs = %v", …)`) reads 0 statement-shaped and 1 loose;
- runner edit 6: `build-pair` renames the due API in `surface_onboarding_actions.go` too and asserts the rename hit exactly one call;
- two instrument fixes, both found by this iteration's own runs (→ E6(d)): `daemon-hunk` is anchored to the plan base `fdf35317` (against the re-pinned `BASE_SHA` it read `[]` on any S2d3b tree); `build-pair`'s probe prefix is the exported `ZzProbe` (the first candidate run went red with "cannot refer to unexported method zzProbeRequestOnboardingDraft").
- **Base negative control** on `base-1` at `a18801ea`: `named-s2d3b-daemon` rc 3 naming exactly `TestOnboardingRequest/draft`; `no-onboarding-caller` rc 3 at the allowed-call count (0); `build-pair` rc 3 at the renamed-call count (0); the predecessor `named-s2d3a` green; `daemon-hunk` green (`4	1`, negative control `5	1`).
- **Controller fence** at `fd9bc829`, outside any sandbox: all 14 measured lines of S2d3's `executor_fence` rc 0 (the `gofmt` assignment and its test run as one line) with all 15 families, including `-race -count=10` on `TestOnboardingRequest`.
- **Commit fence** (`named-s2d3b` + `daemon-hunk` + `v4-daemon` + Gc + U): 41 of 43 leg `.rc` files are 0 on the first pass. `build-pair` was the unexported-prefix instrument defect; fixed, it is rc 0 on the candidate and rc 3 on the base. `all` (50 packages ok) failed two tests in packages with 0 lines in the diff: `host/surfacepage` `TestDecidePageScript` (`'loading' !== 'ready'`, the node-harness load flake of 546 and 563) and `host/verifygate` `TestMissionConfigDefaultFlowIntegration` (row 289's 10 s fixture deadline). Alone, `TestDecidePageScript` is green on the candidate and the base. An interleaved A/B of `TestMissionConfigDefaultFlowIntegration` at load ≈ 10 was red 3/3 on the base and 2/3 on the candidate; the whole-`verifygate` leg on the candidate was rc 0. Load-bound and present at base.

**Judge r1.** `pi:openrouter/minimax/minimax-m3` ran in slot `judge-1` at `fd9bc829`, chosen by the resolver as `reroute … generator-equals-judge`. The lane verdict was `ok` after 483 s with 93 tool executions, 0 provider errors, 0 reaped. It scored **PASS 100, 0 blocking**: fidelity 25, gates 20, mutation 25, scope 15, safety 15.
- pi's sandbox denies `bind()`, so `draft`, `off`, `TestOperatorAdmissionHTTP` and the race run were measured through a recorder-patched `do()` inside `.judge/m1`; the judge labelled every such result. The tracked worktree was left clean.
- It ran 12 mutants (raw log `.judge/m1`'s `mut1.out`: 12 `build: OK`, 12 killed, and one `COMPILE-ERROR` not counted and rewritten): P1, P4, P5, P6 (P1 and P5 in the executor's compiling forms) and its own O1–O8 (zero id, `ob-` prefix, 201, projection clock 0, target, input bytes, operationId, store path).
- It checked the executor's four deviations and found each sound.
- **Controller reproduction on the real `httptest` server**, in a fresh extract of `fd9bc829`, with each file restored by sha256 and green final controls: P4 killed at `:279` (400), O1 at `:279` (the second kind's 409 on the reused zero id), O6 at `:302` (stored input), P1 in `off` at `:351` (400 "invalid onboarding draft").
- **X8** (the executor's O8: `served := d.credentialsPath`) survives under both the default macOS `TMPDIR` (a `/var` → `/private/var` symlink) and a canonical one. It is equivalent by construction: `New` stores `d.credentialsPath` already canonical (`resolveCredentialsPath`, `host/daemon/credentials.go:23`), so the handler's `CanonicalPath` is a re-check, and a path whose parent changes after start is refused by the store's own `r.Store != c.lock.dbPath`.

**Amendment E6** (binding on S2d4 and later):
- **(a) S2d4 next.** Re-estimate it at 1.74× tests before routing. Its directive names E5(d)'s survivors (family prefix, `path.Clean` family check, unclean-path arm, 405 status) as its mutants, and its O04 request-transport children use one operationId per intended row, as `draft` now does: a second POST on the same operationId is the retry (same input) or conflict (changed input) arm.
- **(b) Mutant tables are written in compiling form.** Once a checkpoint uses a variable, a plan mutant that leaves it unused is a compile error, not a kill. P1's form is `if !enabled && false {` and P5's is `DestinationID: approval.OnboardingFileID{Dev: 0 * dir.Dev, Ino: 0 * dir.Ino}`; later plan tables carry their compiling forms.
- **(c) X8 is equivalent** (above); no witness is owed.
- **(d) Runner instruments.** Re-pin `daemon-hunk`'s anchor only if a later checkpoint changes `daemon.go` again; `build-pair`'s probe prefix stays exported, and S2d6's `ReadOnboardingAction` allowance renames the same way.
- **(e) A sandboxed judge's socket results stay patched-rig results.** Keep re-running a sample of its kills on the real server before relying on them.

## S2d4 result, judge r1 and amendment E7 (controller, iteration 575)

**Premise found false (7).** The S2d4 heading says "test-only", and the machine plan lists only the test file. That is false. The `family` child (a bad id → 400; `/<id>/confirm` and `/<id>/x` → 404) and mutants F4 (`case !verbs.ValidOperatorActionID(id):`) and F5 (`case hasSuffix && suffix != "status.json":`) name a sub-path dispatch that S2d3a did not ship. At `e84b6196` `handleOnboardingRoutes` sends every request other than the collection POST to 405. The planner's compiled sketch (`world-iter569/plan-scratch/T2`, lines 136–160) carries that dispatch, so the plan's S2d3 "POST branch only (~22)" meant the sketch. S2d3a landed the 8-line POST-only form.

**Re-estimate.** Per E6(a), at 1.74× tests: tests ≈ 202 and E7 production ≈ 15, ≈ 217 in total. That is under 225, so it ran whole. A split was pre-declared (S2d4a = E7 + `family` + `path` + `body`) and was not needed.

**Base.** `e84b6196`: the S2d3b merge `d2fa7885`, the iteration-574 record, and #1122, which touched `design_docs/` only. Both S2d4 files are byte-identical at `d2fa7885` and `e84b6196`.

**Delivered in one run.** OpenAI `codex gpt-6.2-sol` ran through the codex lane recipe. The resolver answered `recipe codex:gpt-6.2-sol`, and codex was back in ration. The probe was rc 0. The run was rc 0 in 531 s, under its 1,800 s cap, and its final message ended `STATUS: DONE`. Commit `b0d960d3` changes **193** own lines (+190 −3). `daemon.go` is untouched. S2d stands at **866 of 1,000**, and S2d is complete.
- **`surface_onboarding_actions.go` +15 −3 (E7):** the sketch's sub-path dispatch, without its `case r.Method == http.MethodGet:` arm (S2d6). An id that is not `oa-` plus 32 lowercase hex digits gets 400 `BadRequest` "an onboarding action id is oa- and 32 lowercase hex digits". A suffix other than `status.json` gets 404 `NotFound` "no onboarding action route". Everything else keeps the base's 405 and its reason.
- **Tests +175, five new children through `Handler()`:**
  - **`family`:**
    - 405 on GET of the collection, on POST/GET `/<id>` and on GET `/<id>/status.json`;
    - 400 on a bad id;
    - 404 on `/confirm` and `/x`;
    - `/surface/onboarding-actionsx` falls through to the mux as a text 404;
    - V4's operator 405 is unchanged;
    - a foreign Host gets 421 JSON on GET, POST, PUT and DELETE, on every sub-path;
    - no row is written.
  - **`path`:** `/./`, a trailing slash, `?x=1` and a `%2F`-escaped id path each get 400 "use the exact onboarding action path", with no `Location` and no row.
  - **`body`:** malformed JSON, `profile-activate` and an unknown member each get 400, with no row and V4 evidence unchanged.
  - **`retry`:**
    - the same body twice gives one id and one row;
    - a lost reply gives the same id;
    - changed input on the same operationId gives 409 `Conflict`, with the row unchanged;
    - two concurrent POSTs give one id and one row.
  - **`queue`:** 16 drafts with distinct operationIds and targets fill the shared cap; the 17th gets 409 `QueueFull`, and the count stays 16.
- **Executor sandbox.** codex's `workspace-write` sandbox denies loopback binds. The controller probed `socket.bind(("127.0.0.1",0))` under `codex sandbox` and got `PermissionError`, with and without `network_access=true`. So the executor verified on a recorder-patched copy of `newOperatorHTTP`/`do` and labelled every HTTP result PATCHED-RIG. Its 16 mutants were all killed on that rig: F1–F8 (F4 and F5 in compiling form), X2–X4, O1–O4 and E1g (`humanMu` removed).

**Runner** `world-iter575/run-scratch/outside-s2.sh` (1,068 lines; `BASE_SHA` re-pinned to `e84b6196`). `named-s2d4` = `named-s2d3b` + `TestOnboardingRequest/{family,path,body,retry,queue}`. `daemon-hunk` keeps its `fdf35317` anchor (E6(d)). No new store API, so `no-onboarding-caller` and `build-pair` are unchanged.
- **Base negative control** on `base-1` at `e84b6196`: `named-s2d4` gave rc 3, naming exactly the five new children; the predecessor `named-s2d3b` was green.
- **Executor fence baseline** at the base, outside any sandbox: every line was green except `onboarding_gate TestOnboardingRequest` (`false`). The `retry` race line was rc 0 but vacuous (`[no tests to run]`).
- **Controller fence** at `b0d960d3`, outside any sandbox: all 14 lines of S2d4's `executor_fence` were rc 0. `onboarding_gate TestOnboardingRequest` was `true`, and the `retry` race line ran `retry` (3.0 s).
- **Commit fence** (`named-s2d4` + `daemon-hunk` + `v4-daemon` + Gc + U): all **43** leg `.rc` files were 0 on the first pass, including `named-s2d4-daemon` (`REQUEST-FAMILIES(14)`), whole `daemon` (403 s) and `cmdworldd`, `race`, `build-pair`, `no-onboarding-caller` and `all` (52 packages ok, 0 FAIL). `older-reader`'s one `--- FAIL` is its designed negative arm.

**Judge r1.** Anthropic `sonnet` through the Agent tool (resolver `agent-tool sonnet declared:alias-pin`) ran in slot `judge-1` at `b0d960d3`, on the real `httptest` server. It is cross-vendor with the OpenAI executor. Score: **PASS 95, 0 blocking** (fidelity 24, gates 20, mutation 22, scope 15, safety 14).
- **Mutants.** Its raw log `.judge/mut1.out` has 31 entries: 28 `build: OK` and 3 `COMPILE-ERROR`, none of them counted. The three are F4 and F5 as the plan writes them, which leave `id`/`suffix` unused, and a first `M-order` attempt.
  - Killed: F1, F2, F3, F6, F7, F8, compiling F4c/F5c, the E5(d) 405 and unclean-path statuses, and its own mutants: bad-id/suffix statuses and reasons, the `status.json` literal, a weakened id check, the escaped-path term, the `Location` helper, `humanMu` (503 Busy at `:481`, 10 of 10 under `-race -count=10`), the store's queue cap, the `QueueFull` class, the body reason and status, the decode result ignored, and the enabled lookup ignored.
  - Survived: X2 in `family` (killed by `path` at `:416`, 307), and **M-order**.
- **M-order.** Swapping the id check and the suffix check survives, because no child sends a bad id with a bad suffix. A real gap, non-blocking (→ E7(b)).
- **Note (non-blocking).** The inherited `f.do` calls `t.Fatal` from the `retry` goroutines. A nil reply is caught after `Wait`.

**Controller reproduction on the real `httptest` server.** A fresh extract of `b0d960d3`; each file restored by sha256; final control 15 PASS.
- F2 killed at `:416` (the reason pin: "an onboarding action id is …", want "use the exact onboarding action path").
- F5c at `:386` (405 on `/confirm`).
- F8 at `:399` (405 for a foreign Host).
- F6 at `:440` (409).
- E1g at `:481` (503 Busy).
- O2 at `:502` (200 QueueFull).
- X2 at `:416` (307).
- M-order **survives** (`family` PASS), as the judge reported.

**Amendment E7** (binding on S2d5 and later):
- **(a) Premise 7 is corrected.** S2d4 is not test-only: it carries the sub-path dispatch above, +15 −3. Later checkpoints treat the dispatch as landed. S2d6 adds only the `case r.Method == http.MethodGet:` arm (and, if it wants, the sketch's 405 reason "use GET for a card or status, or POST to request a draft", with the `family` child's 405 reason pins updated in the same commit).
- **(b) M-order's witness is owed by S2d6**, which edits the same switch. One case, `GET /surface/onboarding-actions/oa-XYZ/confirm` → 400 `BadRequest` (not 404), kills it. S2d6's directive names M-order as its mutant.
- **(c) Mutant tables keep compiling forms.** F4 is `case !verbs.ValidOperatorActionID(id) && false:` and F5 is `case hasSuffix && suffix != "status.json" && false:`, applying E6(b) to the dispatch.
- **(d) A codex executor cannot bind loopback.** For any checkpoint whose children go through `newOperatorHTTP`, the directive tells it to verify on a recorder-patched copy and label each result. The controller re-runs every socket gate, and a sample of kills, on the real server before landing. This is how S2d4 ran.
- **(e) Runner.** `outside-s2.sh`'s `whole` legs `rm -rf "$TREE/.snap"`. Copy an executor's `.snap/` evidence out of the slot **before** a commit fence runs on that tree. In this iteration the on-disk report and mutant logs went that way. The full report survived in codex's final message (`codex_last_run1.txt`), and the snapshot copies' sha256 match the commit.

## S2d5 result, judge r1 and amendment E8 (controller, iteration 576)

**Re-estimate.** Per E6(a), at 1.74× tests: 115 → ≈ 200, under 225, so it ran whole. A split was pre-declared (S2d5a = `host`, `origin`, `fetch`, `media`, `session`; S2d5b = `size`, `order`) and was not needed.

**Base.** `08c9a22b`: the S2d4 merge `559adf25`, the iteration-575 record and its addendum, all `design_docs/` only after the merge.

**Delivered in one run.** OpenAI `codex gpt-6.2-sol` ran through the codex lane recipe (resolver `recipe codex:gpt-6.2-sol declared:provider-pin`; codex in ration). The probe was rc 0. The run was rc 0 in 500 s, under its 1,800 s cap, and its final message ended `STATUS: DONE`. Commit `afccd718` changes **113** own lines (+113 −0), all in `host/daemon/surface_onboarding_actions_test.go`: **0 production lines**, so S2d5 is test-only as planned. S2d′ stands at **113 of 1,000**.
- **Seven children through `Handler()`**, and a helper `obGuardRefusal` that pins status, class and exact reason, zero onboarding rows and unchanged durable evidence for every refusal:
  - **`host`:** a foreign Host gets 421 `MisdirectedRequest` through `f.do`, and through `f.handler.ServeHTTP` with an `operatorBodySpy` body, whose `reads` stays 0.
  - **`origin`:** absent, `http://localhost:7644.evil`, `null`, and two values with the valid one first each get 403 `CrossOrigin` "use an exact approval origin".
  - **`fetch`:** `cross-site`, and two values with `same-origin` first, each get 403 `CrossOrigin` "Sec-Fetch-Site must be same-origin when sent".
  - **`media`:** `text/plain`, absent, and two values with `application/json` first each get 415 `UnsupportedMediaType` "use application/json".
  - **`session`:** `Authorization` alone and `Cookie` alone each get 403 `Forbidden` "use the operator card without a session or cookie".
  - **`size`:** exactly 65,536 bytes of space-padded valid JSON is accepted as one draft; 65,537 bytes on a fresh store gets 413 `TooLarge` "the operator action body exceeds its byte limit".
  - **`order`:** on the off rig (`newOperatorHTTP`, `onboardingDirs` nil) a foreign Origin gets 403 `CrossOrigin`, not 503, and a valid POST gets 503 `OnboardingDisabled`.
- **Executor sandbox (E7(d)).** It verified on a recorder-patched copy of `newOperatorHTTP`/`do` and labelled every HTTP result PATCHED-RIG. All six plan mutants (G1–G6) and seven of its own (O1–O7: the Cookie half, the three predicates, the `64<<10-1` cap, the 413 status, the Host check) were killed there; G1–G4, O1–O4, O6 and O7 also redden V4's `TestOperatorAdmissionHTTP`.

**Runner** `world-iter576/run-scratch/outside-s2.sh` (1,069 lines; `BASE_SHA` re-pinned to `08c9a22b`). `named-s2d5` = `named-s2d4` + `TestOnboardingRequest/{host,origin,fetch,media,session,size,order}`. `daemon.go` and the store are untouched, so `daemon-hunk`, `no-onboarding-caller` and `build-pair` are unchanged.
- **Base negative control** on `base-1` at `08c9a22b`: `named-s2d5` gave rc 3, naming exactly the seven new children (`REQUEST-FAMILIES(21)`); the predecessor `named-s2d4` was green.
- **Executor fence baseline** at the base, outside any sandbox: every line was green except `onboarding_gate TestOnboardingRequest` (`false`).
- **Controller fence** at `afccd718`, outside any sandbox: all 14 lines of S2d5's `executor_fence` were rc 0; `onboarding_gate TestOnboardingRequest` was `true`.
- **Commit fence** (`named-s2d5` + `daemon-hunk` + `v4-daemon` + Gc + U): 41 of 42 legs rc 0, including `named-s2d5-daemon` (22 PASS), whole `daemon` (405 s) and `cmdworldd` (388 s), `race`, `verifygate` and `broker-guard`. `older-reader`'s one `--- FAIL` is its designed negative arm. `all` was rc 1 on one test, `host/broker` `TestExecLongReleaseAfterChildExitCommitsAndCollects` ("sandbox node did not exit before gate release", `exec_long_gate_test.go:106`, a 5 s bound, load average ≈ 7). `host/broker` has 0 lines in this diff. Re-run alone with `-count=5`: 5/5 PASS on `afccd718` and 5/5 PASS on `08c9a22b`. PR CI on `afccd718` was 4/4 green, including the host gate that runs `host/broker`. A load-class red, not this change.

**Judge r1.** Anthropic `sonnet` through the Agent tool (resolver `agent-tool sonnet declared:alias-pin`), in slot `judge-1` at `afccd718`, on the real `httptest` server; cross-vendor with the OpenAI executor. Score: **PASS 97, 0 blocking** (fidelity 24, gates 20, mutation 24, scope 15, safety 14).
- **Mutants.** Its raw log `.judge/mut1.out` has 24 entries, all `build: OK`, 0 `COMPILE-ERROR`: 23 RED on the named child and 1 GREEN, matching its summary. Killed: G1–G6 (G2–G4 as `(len(x) … && false) ||`, G6 as an early `len(d.onboardingDirs) == 0` 503 before `readOperatorPOST`) and its own M7–M20 and M22–M24, including the helper's row check (M22), its evidence check (M23) and the body spy (M24). Survived: **M21**, `allowedApprovalOrigin` accepting `""`.
- **The judge called M21 equivalent** ("the preceding `len(origin) != 1` clause already refuses an absent Origin"). That conflates an absent Origin with a present, empty one.

**Controller reproduction on the real `httptest` server.** A fresh extract of `afccd718`; each file restored by sha256; the whole `TestOnboardingRequest` green before and after.
- G2 killed at `:548` (two Origins: 200); G5 at `:600` (64 KiB + 1: 200); G6 at `:606` (bad Origin with the switch off: 503); G1 at `:579` (Authorization alone: 200).
- **M21 is not equivalent.** A probe test sending `r.Header["Origin"] = []string{""}` (one present, empty value) gets 403 `CrossOrigin` unmutated and **200 with a draft row** under M21 (`return origin == "" || slices.Contains(o, origin)`), while the `origin` child stays green. Production is correct; the gap is a missing witness in both the onboarding and the V4 tests (V4's `""` case deletes the header).

**Amendment E8** (binding on S2d6 and later):
- **(a) M21's witness is owed by S2d6**, which edits the same test file. One case in `origin`, a present-but-empty Origin (`r.Header["Origin"] = []string{""}`) → 403 `CrossOrigin` "use an exact approval origin", with zero rows. S2d6's directive names M21 as a mutant, in the compiling form above.
- **(b) Compiling forms.** G2–G4 are `(len(x) … && false) ||` (a bare `false ||` leaves the local unused); G6 is an early `if len(d.onboardingDirs) == 0 { … 503 …; return }` before `readOperatorPOST` (E1(d)).
- **(c) A judge's "equivalent" is a claim.** The controller probes each equivalent survivor with a request that reaches the mutated branch before accepting the label.

## S2d6a result, judge r1 and amendment E9 (controller, iteration 577)

**Re-estimate and split.** Per E1(a), S2d6 at 1.74× tests is ≈ 255 (65 + 109 × 1.74), above 225. The pre-declared split was taken: **S2d6a** is the status read (`status`, `missing`, `methods`) plus E7(b)'s and E8(a)'s witnesses. **S2d6b** is the card (template, `card`, `verbs`, D1–D3, D5). S2d6a's re-estimate was ≈ 140, and it landed at 103.

**Base.** `1ea57dc7`: the S2d5 merge `849ce1ad`, the iteration-576 record and its addendum. All of those after the merge are `design_docs/` only.

**Delivered in one run.** OpenAI `codex gpt-6.2-sol` ran through the codex lane recipe (resolver `recipe codex:gpt-6.2-sol declared:provider-pin`; the probe was rc 0). The run was rc 0 in 501 s and ended `STATUS: DONE`. Commit `7a59f598` changes **103** own lines.
- **`surface_onboarding_actions.go` +22.**
  - The sub-path switch gains `case r.Method == http.MethodGet && hasSuffix:`. Only `GET /<id>/status.json` reaches it, because the suffix case before it already refuses any other suffix with 404.
  - `handleOnboardingRead` follows `readCtx`, then `OpenCredentialsReadOnly`, then `d.approveNow()` once, then the one `ro.ReadOnboardingAction(ctx, id, now)`, then `writeApprovalJSON(200, onboardingStatusFor(row, now))`. Errors go through the existing `onboardingError`.
  - `GET /<id>` (the card) and every other method keep the base 405 and its reason.
- **`surface_onboarding_actions_test.go` +78 −3.**
  - **`status`:** a drafted row's `status.json` equals `onboardingStatusFor` at the rig clock. At `ExpiresAt + 600` it projects `expired` with `terminalAt = expiresAt`. The credentials sha256, the row count and the stored row are unchanged by both GETs. The store journals in rollback mode, so a committed write changes the hashed file.
  - **`missing`:** an unknown valid id gives 404 `NotFound`. A v13 store gives 503 `Unavailable`. The fixture drops both v14 tables, `onboarding_effects` and `onboarding_actions`, and sets `user_version = 13`.
  - **`methods`:** on an existing row, POST, PUT and DELETE on `/<id>` and `/<id>/status.json`, and GET `/<id>`, each give 405. The row is unchanged.
  - **`family`:** the base pin "GET `/<id>/status.json` → 405" became 404 on the unknown id (the read exists now). It also carries E7(b)'s M-order witness (`GET …/oa-XYZ/confirm` → 400).
  - **`origin`:** carries E8(a)'s M21 witness (a present, empty `Origin` → 403 `CrossOrigin`, zero rows).
- **Executor sandbox (E7(d)).** It verified on a recorder-patched rig and labelled every result PATCHED-RIG. All ten of its mutants compiled and were killed: D4, D6, D6b (`hasSuffix || true`), M-order, M21, and its own O1–O5.

**Runner** `world-iter577/run-scratch/outside-s2.sh` (1,084 lines; `BASE_SHA` re-pinned to `1ea57dc7`).
- `named-s2d6a` = `named-s2d5` + `TestOnboardingRequest/{status,missing,methods}`.
- Runner edit 5, second half: `no-onboarding-caller` requires exactly one `ro.ReadOnboardingAction(` in `surface_onboarding_actions.go`, and the allow filter admits it there only. It carries a duplicated-read control (count 2) and a moved-read control (1 use in a copy of `surface_operator.go`).
- `build-pair` asserts the rename hit exactly one `ro.` call.
- **Base negative control** on `base-1` at `1ea57dc7`:
  - `named-s2d6a` rc 3, naming exactly `status`, `missing` and `methods`;
  - `no-onboarding-caller` rc 3 (allowed read calls 0);
  - `build-pair` rc 3 (renamed read calls 0);
  - the predecessor `named-s2d5` green.

**Controller fences at `7a59f598`, outside any sandbox:**
- the executor fence was 14/14 rc 0, with `onboarding_gate TestOnboardingRequest` `true`;
- the commit fence (`named-s2d6a` + `daemon-hunk` + `v4-daemon` + Gc + U) was **42/42** leg `.rc` files 0 on the first pass, including `all`, whole `daemon` and `cmdworldd`, `race`, `build-pair` and `no-onboarding-caller`. `older-reader`'s one `--- FAIL` is its designed negative arm.
- PR #1131 CI on `7a59f598` was 4/4 green at attempt 1.

**Judge r1.** Anthropic `sonnet` through the Agent tool (resolver `agent-tool sonnet declared:alias-pin`), in slot `judge-1` at `7a59f598`, on the real `httptest` server. It is cross-vendor with the OpenAI executor. Score: **PASS 94, 0 blocking** (fidelity 24, gates 20, mutation 21, scope 15, safety 14).
- Its raw log `.judge/mut1.out` has 23 entries: 20 `build: OK` and 3 `COMPILE-ERROR`. None of the compile errors was credited; two were rewritten and re-measured.
- **Killed:** D4 (:649), D6 (:676), M-order on `family` (:380), M21 (:548), X2 read-error mapping (:661), X3 status code, X4 projection clock (:638), X6 an extra write (:649), X7/X7b with no suffix condition (:679/:378), X8 suffix check (:388), X9 404→410 (:661), X14 stale clock (:638).
- **Survived:** X1 (the open-error mapping), X5 (a writer open instead of read-only), X11/X12 (`defer cancel`/`defer ro.Close` dropped: resource leaks, with the same 200 body), and X13 (HEAD routed to the read: base 405, mutant 200).

**Controller reproduction on the real `httptest` server.** A fresh extract of `7a59f598`; each file restored by sha256; final controls green.
- D4 killed at `:649`, D6 at `:676`, M-order at `:380`, M21 at `:548`.
- **X5 is a real gap.** A probe test holds a second credentials writer open (`d.openConfirmationWriter()`) and GETs `status.json`. Unmutated it gets 200. Under X5 it gets **503 `Busy`** "credentials writer busy; retry". No committed test sees it.
- **The judge's X10 measured the wrong function.** Its pattern `(handleOnboardingRead\(.*?)ctx, cancel := d.readCtx(r)` anchored on the GET arm's call site, so it rewrote `handleOnboardingRequest`'s `readCtx` (line 233). Its "kill" at `:614` is the draft POST failing. Re-run on the read itself (line 262, anchored on `func (d *Daemon) handleOnboardingRead(`): killed by `status` at `:635`, because `onboardingAccess` requires a deadline. The read's deadline is witnessed.

**Amendment E9** (binding on S2d6b and later):
- **(a) S2d6b owes X5's witness.** The card and status GETs succeed (200) while another credentials writer is held open, i.e. the read takes no writer lock. The shape is the controller's probe `world-iter577/ctl-scratch/repro/zz_probe_x5_test.go`. Name X5 (`store.OpenCredentialsReadOnly(d.credentialsPath)` → `d.openConfirmationWriter()`) as a mutant.
- **(b) S2d6b owes X1's witness.** A credentials path that does not exist gives the class and reason `onboardingError` writes for an open failure (measure it first; the judge read 503 `Disconnected`), and the path still does not exist afterwards (a writer open would create it).
- **(c) HEAD.** The plan names no HEAD answer. S2d6b pins HEAD on `/<id>` and `/<id>/status.json` at the base's 405, unless its design reading says otherwise, and names X13 as a mutant.
- **(d) X11 and X12 are not witnessed over HTTP.** They are leaks with an identical response. They are accepted unwitnessed, not labelled equivalent.
- **(e) A judge's mutant pattern is an instrument.** Anchor a regex on the function's declaration (`func (d *Daemon) <name>(`), not on its name, which also matches call sites. Check the printed diff's line number against the function you meant before crediting any kill.

## S2d6b result, judge r1 and amendment E10 (controller, iteration 578)

**Re-estimate.** Per E1(a), S2d6b at 1.74× tests, with E9's three witnesses, was ≈ 155, under 225, so it ran whole. A split point was declared (card and the E9 witnesses first; `verbs` after) and was not needed. It landed at 170.

**Base.** `8142ab4b`: the S2d6a merge `561bf27a` and the iteration-577 record, which is `design_docs/` only.

**Delivered in one run.** OpenAI `codex gpt-6.2-sol` ran through the codex lane recipe (resolver `recipe codex:gpt-6.2-sol declared:provider-pin`; the probe was rc 0). The run was rc 0 in 666 s and ended `STATUS: DONE`. Commit `dda7e5ed` changes **170** own lines. S2d′ closes at **386 of 1,000**.
- **`surface_onboarding_actions.go` +43 −6.**
  - The sub-path switch's GET arm becomes `case r.Method == http.MethodGet:` and passes `hasSuffix` as `statusJSON`. The suffix case before it still refuses any suffix other than `status.json` with 404.
  - The 405 reason is now "use GET for a card or status, or POST to request a draft". HEAD keeps the 405.
  - `onboardingCard` is the sketch's `html/template`, with no script.
  - `handleOnboardingRead` keeps the one read-only open and the one `ro.ReadOnboardingAction`. After the projection, `statusJSON` writes the JSON. Otherwise it builds the card: the checkout comes from the stored input; a present envelope is decoded with `approval.DecodeOnboardingAction`, and a decode error or `a.ID != row.ID` answers 409 `Conflict`; then `setSurfaceHeaders` and `Execute`.
- **`surface_onboarding_actions_test.go` +117 −4.**
  - **`card`:** a draft whose checkout is `/rig/<b>x</b>` renders 200 HTML with `surfaceCSP` and `nosniff`. The checkout is escaped, the raw form is absent, and there is no `<script`. The test then freezes the row through `FreezeOnboardingDraft` with the review `<script>x</script>&` and a file holding `</pre>`. The frozen card escapes all three. A stored envelope rewritten to another id gives 409, and so does a canonical envelope with an empty review. The fixture drops the `onboarding_immutable_review` trigger in the temporary store first.
  - **`verbs`:** `/surface/repos`, `/surface/profiles.json`, `/surface/presets.json` and `/surface/verb.json?q=profile+list` each give 200. A bare `verb.json` is 400 `q is required` at the base, so a Read verb is named. A card GET and a status GET leave the credentials sha256 and the row count unchanged. Both answer 200 while another credentials writer is held (**E9(a)**).
  - **`missing`:** an absent credentials path gives 503 `Disconnected` "onboarding actions could not be read or written; retry" on both the status and the card, and the path still does not exist after each (**E9(b)**).
  - **`methods`:** HEAD on `/<id>` and `/<id>/status.json` gives 405 with the approval headers and no `Allow` (**E9(c)**). The old "GET card → 405" pin is gone. The class and reason check runs only when a body is present. The real `httptest` client suppresses HEAD bodies, so on the real server the pin is the status and headers.
  - **`family`:** `GET /<id>` on the unknown all-zero id is now 404 `NotFound`; the reason constant is the new text.
- **Executor sandbox (E7(d)).** It verified on a recorder-patched rig and labelled every result PATCHED-RIG. All twelve of its mutants compiled and were killed: D1 (a three-line `text/template` form), D2, D3, D5, D6, X5, X1, X13, and its own O1–O4 (review, artifact, checkout, decode error).

**Runner** `world-iter578/run-scratch/outside-s2.sh` (1,085 lines; `BASE_SHA` re-pinned to `8142ab4b`).
- `named-s2d6b` = `named-s2d6a` + `TestOnboardingRequest/{card,verbs}`. The card shares the one read, so `no-onboarding-caller` and `build-pair` are unchanged.
- **Base negative control** on `base-1` at `8142ab4b`: `named-s2d6b` rc 3, naming exactly `card` and `verbs`. `named-s2d6a`, `no-onboarding-caller` and `build-pair` were green.
- **Executor fence baseline** at the base, outside any sandbox: all 13 lines green except `onboarding_gate TestOnboardingRequest` (`false`).

**Controller fences at `dda7e5ed`, outside any sandbox:**
- The executor fence was 13/13 rc 0, with `onboarding_gate TestOnboardingRequest` `true`. (The iteration-577 result says "14/14". Its fence file holds 13 `rc=` lines, so that was a miscount.)
- The commit fence (`named-s2d6b` + `daemon-hunk` + `v4-daemon` + Gc + U) was **43/43** leg `.rc` files 0 on the first pass. That includes `all` (517 s), whole `daemon` and `cmdworldd`, `race`, `build-pair` and `no-onboarding-caller`. `older-reader`'s one `--- FAIL` is its designed negative arm.
- **PR CI on `dda7e5ed`.** The host gate was red twice, on two different known flakes, each in a package with no dependency on `host/daemon` (`go list -test -deps` → 0):
  - attempt 1: `host/broker` `TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential/…/exec_long.go/driver0`, "sandbox-start: cannot identify gated sandbox process" (row 297's flake). Re-run alone with `-count=3`, interleaved base/candidate/base/candidate: 6/6 PASS on each.
  - attempt 2: `scripts/marketingcheck` `TestMarketingSupervisorFakeDaemonCleanup/{shell-exit,shell-hup}`, "shell trap cleanup exceeded bound: 29.9s" (row 254's flake, folded into row 258).
  - The other three gates were green on every attempt.

**Judge r1.** Anthropic `sonnet` through the Agent tool (resolver `agent-tool sonnet declared:alias-pin`), in slot `judge-1` at `dda7e5ed`, on the real `httptest` server. It is cross-vendor with the OpenAI executor. Score: **PASS 95, 0 blocking** (fidelity 24, gates 20, mutation 22, scope 15, safety 14).
- Its raw log `.judge/mut1.out` has 36 entries: 35 `build: OK` and 1 `COMPILE-ERROR`. M3 was not credited; it was rewritten as M3b and M3c, and both were killed. A first X2 entry printed no diff and read "SURVIVED". The re-run applied the edit and was killed. The summary credits only the re-run.
- **Killed:** D1 (as `template.HTML`, separately on checkout, review and artifact), D2, D3, D5, D6, X5 (`verbs` :793 and `missing`), X1, X13 (and a status-only HEAD variant, :692), a card GET that writes (the rollback journal makes the hashed file see it), headers set after `Execute`, the read clock, the read-error mapping, the checkout decode, both envelope-guard conditions, the review, the artifact, the 405 reason, the GET arm, and four template fields.
- **Survived:** T5 (the state's reason text removed), T6 (the status link removed), T7 (the `<style>` element removed) and T8 (the target removed from the title). All four are server-built fields, not user input. The judge filed them as real gaps, not equivalents.

**Controller reproduction on the real `httptest` server.** A fresh extract of `dda7e5ed`. Each mutant was anchored inside its declaration and the file was restored by sha256; the whole `TestOnboardingRequest` was green before and after.
- D2 killed at `:760`, X5 at `:793`, X13 at `:692`, D3 at `:725`.
- **T8 survives** (`{{.Status.Target}}` removed from `#onboarding-title`). **T6 survives** in a sharper form: the status link's href rewritten to `/x`, not removed. No test reads the card's title, link, reason or style.

**Amendment E10** (binding on S2e and later):
- **(a) The card's server-built fields are owed witnesses.** S2e (the confirm route) is the next planned checkpoint on these two files, and V4's analogue added its confirm ceremony to its card. S2e pins:
  - `#onboarding-title` = the kind and the target;
  - the status link's `href` = the row's `statusHref`;
  - `#onboarding-state` carrying the projection's reason when one is set (a state with a reason must be reachable in the fixture; say which);
  - the `<style>` element carrying `surfacepage.OperatorStyle`, as V4's `TestOperatorCardAssets` does.

  It names T5–T8 as mutants.
- **(b) HEAD is pinned by status and headers.** The body branch in `methods` runs only on the recorder. That is accepted: X13 is killed by the status. A later HEAD witness must not rely on a HEAD body.
- **(c) A mutant log entry without a printed diff is not a measurement.** Credit or report a survivor only when the entry shows the applied edit (the judge's first X2).
- **(d) Re-measured CI reds go in the result, not around it.** Each attempt's failing test is named with its queue row.
