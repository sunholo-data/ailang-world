# Row 269 Phase 2a · S2e and S2e′ · Confirm route and HTTP crossings

[Design r2](w-ui-profile-propose-and-presets.md) §§2.2–2.2.2, 2.5, 4–7 · [S2](w-ui-profile-propose-and-presets-s2-sprint-plan.md) · [S2d through E10](w-ui-profile-propose-and-presets-s2d-sprint-plan.md) · [Machine plan](sprint_w-ui-profile-propose-and-presets-s2e.json)

Iteration **579** · planner **OpenAI Codex** · unattended · detached `7eaadcf25aef069de44982ad912a26def3193cdf` (= origin/dev, iteration 578 record).
Previous **S2d′ · S2d6b**, PR #1133, 170 lines, closed at 386/1,000, judge r1 PASS 95 → E10.

**Exit condition.** Both kinds confirm only on the enabled test fixture. Off by default and guarded end to end. At S2e4 a guarded confirm returns the committed projection without dispatch. At S2e8 the complete S2e′ gate proves exact replay, rejection of a changed artifact, O04 double and lost replies, and O03 separation of onboarding from V4 start, V4 finish, mint and allowance grant in both directions. No runner, claim, browser script or production enablement.

## Allocation

Count own additions plus deletions including tests and repeated edits. **Split at green S2e4.** S2e plans 606/950 (788 stressed), S2e′ 666/950 (913 stressed). Continuous total 1272, stressed 1701. Re-estimate before routing. Take the declared split above 225, including the expected 3a/b, 5a/b and 7a/b routes. Use the same stress calculation on each half (3a 195, 3b 37, 5a 135, 5b 103, 7a 136, 7b 106). Rounding is per parent in the allocation table. Each half gets its own fence. Stop at a green boundary by 225 if more work remains, absolute limit 250. Never omit a witness. Reset only the sprint counter. Re-split before exceeding 950 actual.

| Run | Deliverable | Raw prod/test | Planned prod/test | Lines | Running | Within sprint | Stress |
|---|---|---:|---:|---:|---:|---:|---:|
| S2e1 | Passkey body and E10 card witnesses | 14/71 | 20/95 | 115 | 115 | 115 | 152 |
| S2e2 | Frozen review and passkey fixture | 0/131 | 0/155 | 155 | 270 | 270 | 213 |
| S2e3 | Confirm POST and inert round trip | 111/63 | 125/72 | 197 | 467 | 467 | 232 |
| S2e4 | O02 confirmation guard order | 0/117 | 0/139 | 139 | 606 | 606 | 191 |
| S2e5 | Proof refusals, binding and fresh clock | 0/146 | 0/173 | 173 | 779 | 173 | 237 |
| S2e6 | O04 confirm transport and exact replay | 0/131 | 0/155 | 155 | 934 | 328 | 213 |
| S2e7 | O03 V4 start and finish crossings | 0/149 | 0/176 | 176 | 1110 | 504 | 241 |
| S2e8 | O03 mint and live allowance crossings | 0/137 | 0/162 | 162 | 1272 | 666 | 222 |

Raw uses measured S2e1 lines and work item estimates for later checkpoints. Production covers the decoder (14), then dispatch, preflight and commit (9+64+38). Test estimates in order cover decoder/card 28+43, fixture/evidence 86+45, family/off/smoke/flow 5+25+10+23, path/headers/size/order 32+46+24+15, rejection/binding/clock/busy 45+37+40+24, replay/loss/double including tally 54+29+48, V4 shared/start/finish 55+29+65 and mint/grant 43+94. Planned columns include explicit integration reserve. Stress uses `ceil(p × 347/326 + t × 905/661)` per planned row, then sums rounded rows. Compare `git show --shortstat --format=%h 1aa6badc` (1,191 + 72 = 1,263 across 22 files). The sibling drops SSH, episode and ceremony work and adds the crossing matrix.

**Size controls.** Run `rg -n '^(func |[[:space:]]*f[.]sub[(])' host/daemon/surface_operator_confirm{,_test}.go` and subtract each start from the next. The current V4 handler spans 108 lines up to operatorConfirmExpired. Its Transport child occupies 60, Proof through RevocationCounter 93, and ConcurrentReplay 56. This plan adds separate origin, body and off ordering, both onboarding kinds, a changed-file proof, event counts and lost-response checks. Verify `git diff --numstat fdf35317 HEAD -- host/daemon/daemon.go` gives 4 added and 1 deleted. `git diff --numstat 096b2d21^1 096b2d21 -- . ':!design_docs/'` is empty while `git diff --shortstat 096b2d21^1 096b2d21` reports three files.

### Measured cost

```sh
git log --reverse --first-parent --merges --format=%h --grep='row269-s2d[1-6]' fdf35317..origin/dev
# For each returned m
git diff --numstat "$m^1" "$m" -- . ':!design_docs/'
```

Sum columns one and two by path, `*_test.go` as tests. Group a/b against the original S2d allocation once. The plan merge 096b2d21 contributes 0/0. Record merges are outside the implementation series. Verify selection with `git log --first-parent --merges --oneline fdf35317..origin/dev`.

| Run | First parents' merge IDs and actual prod/test | Production plan → actual | Test plan → actual |
|---|---|---:|---:|
| S2d1 | `133215f3` 76/106 | 80 → 76 | 120 → 106 |
| S2d2 | `1a8e09b4` 38/57 + `95affad7` 56/88 | 86 → 94 | 107 → 145 |
| S2d3 | `52e96b9d` 55/84 + `d2fa7885` 33/80 | 95 → 88 | 94 → 164 |
| S2d4 | `559adf25` 18/175 | 0 → 18 | 116 → 175 |
| S2d5 | `849ce1ad` 0/113 | 0 → 0 | 115 → 113 |
| S2d6 | `561bf27a` 22/81 + `a4df58c5` 49/121 | 65 → 71 | 109 → 202 |
| **Combined** | **987 → 1,252** | **326 → 347 (1.0644×)** | **661 → 905 (1.3691×)** |

## Plan decisions

1. Only `POST /surface/onboarding-actions/<id>/confirm` is added, inside the existing wrapper. The approval wrapper obtains origins (including a possible read-only credentials open) and rejects foreign Host with 421 before body access. Then reject dirty/escaped paths and nonempty queries with 400, invalid `oa-` plus 32 lowercase hex IDs with 400, unknown or extra suffix with 404. Match the exact confirm suffix before the current unknown-suffix arm. Only POST enters. GET, HEAD, PUT, PATCH, DELETE and OPTIONS there receive 405 MethodNotAllowed. Pin HEAD by status and approval headers only, including absence of Allow. Never use a HEAD body.

2. Reuse `readOperatorPOST` with `surfacepage.MaxApproveBodyBytes` (20 << 10 = 20,480). Refuse any Authorization or Cookie (403 Forbidden), then absent, empty, null, foreign or multiple Origin (403 CrossOrigin), multiple Sec-Fetch-Site or value outside empty/same-origin (403 CrossOrigin), missing, multiple or non-JSON Content-Type (415 UnsupportedMediaType). Allow omitted fetch and parsed JSON media parameters. Refuse oversize 413 TooLarge and other read errors 400 BadRequest. Strict `{v:1,digest:<64 lowercase hex>,webauthn:<object>}` only, no sshsig even null, no dismiss, no inner reserialization. This outer digest follows V4. The signed envelope retains its tagged file hash. Shape failures are 400 BadRequest. Pin literal limits independently of production constants.

3. After guards and decoding, `len(d.onboardingDirs)==0` gives 503 OnboardingDisabled with the draft reason before humanMu, action lookup or writer. New leaves it nil. With a nonempty map, `d.humanMu.Lock()` and deferred unlock span a bounded `context.WithTimeout(r.Context(), d.commitBudget)`, read, judge and writer. Defer cancel and both closes. Open read-only, sample `now := d.approveNow()`, call `ro.ReadOnboardingAction(ctx,id,now)`. Bind the stored kind to an enabled directory (missing → 503 OnboardingDisabled, decimal Dev/Ino mismatch → 409 Conflict). No client-selected kind or destination. Reuse onboardingError for missing (404), older (503 Unavailable), busy (503 Busy with Retry-After 1), generic store failures (503 Disconnected).

4. For first use require requested (409 Conflict on draft/cancel), reject projected expiry, now before creation and lifetime failure as 409 Expired. For both first use and retry check digest and challenge lengths before array conversion, canonical envelope decode, binding of ID, kind, target, canonical served store and directory identity, file tag against SHA-256 of exact stored LF bytes, SHA-256 of envelope against stored and submitted digest. Mismatch → 409 Conflict. For a first proof call `authority.JudgeOnboardingAction(ctx,ro,row,body.WebAuthn,now)`. Map JudgeStepStore via onboardingError, proof failures to generic 422 NotApproved without raw error data. No invocation of the mint, V4 or runner judge. A stored assertion bypasses fresh admission because the row is consumed. Pass retries through the store's exact comparison, including the late replay projection.

5. Open `d.openConfirmationWriter()`, sample `now = d.approveNow()` immediately before `wr.ConfirmOnboarding(ctx,store.OperatorCAS{ID:id, Generation:row.Generation, Digest:digest},body.WebAuthn,now)`. The read proof is a preflight. The store independently verifies and consumes, then CASes and commits. Never call private helpers, advance a counter or implement a second CAS in HTTP. Map store.ErrOperatorExpired to 409 Expired via operatorConfirmExpired, conflict/input drift to 409 Conflict, isApproverRace, isCounterRefusal and typed proof refusals to 422, genuine store errors via onboardingError. Write `writeApprovalJSON(w,200,onboardingStatusFor(row,now))` from the returned row only after nil error, same contract on replay. No separate result field, proof echo, approval prompt, script or file effect.

6. Evidence is observational. Before and after each refusal, read and exact retry, compare f.evidence() (SHA-256 of credentials and World plus operator counts), mode=ro counts of onboarding_actions, onboarding_effects, approvers, webauthn_credentials, standing_allowances and the relevant V4/mint rows, full action via obReadRow at pinned apT0, sign_count and nullable last_used_at via a bounded SELECT. Compare raw persisted state separately from projected expiry. Use read-only ordered row digests plus counts for unaffected tables across a successful write, where the database hash must change. For a live fixture require one onboarding action, no owner, no effects and no new approvals outside the intended domain. On unknown IDs or empty rigs check counts and absence instead. For S2e1 use the existing f.evidence() and countOnboardingRows pair around GET, before the richer helper lands. In S2e2 factor the test rig to return the directory paths as well as IDs without breaking existing callers. Retain the test directories' paths, compare sorted entries and file SHA-256 before/after, including absence of staging and output. No sentinel writes. Use only disposable fixtures, distinguish deliberate setup from the observation interval.

7. Cross each direction on independent live rows with a single enrolled, unrevoked UV key, common origin/RP, valid time and unused count 2. Change only the inner assertion, retaining the recipient's correct ID, digest, body shape and pending challenge. Require 422 NotApproved at the judge (mint too), never a shape, lookup or stale-counter refusal. Where the receiver includes the reason, require the challenge error. For generic refusals prove the failure step with the W6 mutation. Verify the source assertion on its native path and the recipient positive on a separate fresh setup or with the next valid count. X1–X8 each disable only the W6 comparison (`if hErr != nil {`), separately, so a valid signature survives all other steps. Demand a real acceptance in the mutated crossing before any positive can consume the key. If row 303 lands, remeasure the live prepare wire, signer, judge and refusal class. Use that grant's own positive, adapt the challenge-check mutant if the judge changes, and never require a mint prefix or a particular successful grant counter delta. No change to #854.

8. No operator entry point is enabled. Design §2.2.2 rollback text already ships. Coding standard S7 operator examples, passkey ceremony and innerHTML witnesses accompany activation of each kind in S3/S5. Rebase any S3 QUICKSTART text over row 273 S2h if it lands first. Keep readiness combination N4, runner rejudgement at effect time and the single actual effect in S3, extended to presets in S5. No schema, CLI, flag, listener, policy, Repos, V4 or allowance change. Credentials stay v14.

## Checkpoints

Each row adds the named children to `TestOnboardingRequest`. The mutant locations below are **assertion targets** in new test code, estimated until measured. They are not base citations. Use the specified comparison as the anchor if layout changes. Report the actual child and file line for every run. Only trial kills in the verification log are measurements. W6 means removing the challenge comparison in assertionSteps as in decision 7.

### S2e1 · Passkey body and E10 card witnesses

Files `host/daemon/surface_onboarding_actions_test.go` and `host/daemon/surface_onboarding_actions.go`. Raw 14/71, planned 20/95 production/test, stress 152. Commit fence **S2e1** = `named-s2e1` + Gc + U.

Children `TestOnboardingRequest/confirmBody`, `TestOnboardingRequest/cardFields`, `TestOnboardingRequest/cardReason`.

Append a private `decodeOnboardingConfirm(raw []byte) (surfacepage.ApproveBody, error)`. Close the key set with `approval.DecodeOperatorObject` before `surfacepage.ParseApproveBody`. Require an object of at most 16 KiB in `WebAuthn`. Return the zero body on any error. No dispatch change. Exercise exact inner bytes including whitespace, the inner boundary and its successor, invalid UTF-8, NUL, trailing JSON, duplicate keys (also nested), alias, unknown, missing, wrong type/version, short/uppercase digest, null, array, SSH and dismissal. An empty object is shape-valid only. The judge owns its rejection.

`cardFields` uses both draft kinds on fresh rigs. Read their cards through Handler, compare `#onboarding-title` to the exact kind and target, `#onboarding-state` to the projected state, the status anchor’s `href` to the returned `statusHref` and the single embedded `<style>` to `surfacepage.OperatorStyle` exactly as `TestOperatorCardAssets` does. Require no external stylesheet. Compare evidence and count across GET. `cardReason` feeds the real template an `onboardingStatusFor` projection of an in-memory row with an invalid kind and valid draft state. Require `unavailable · invalid stored action identity` inside the state element. No valid persisted state has a reason, including projected expiry. This test reaches the template directly without corrupting SQLite.

| Mutant | Applied edit in isolated copy | Required kill |
|---|---|---|
| B1 | Ignore DecodeOperatorObject error with && false (invalid UTF-8 inside the assertion). | `TestOnboardingRequest/confirmBody host/daemon/surface_onboarding_actions_test.go:821` |
| B2 | Disable the object discriminator with && false (null). | `TestOnboardingRequest/confirmBody host/daemon/surface_onboarding_actions_test.go:821` |
| B3 | Change the inner cap from > to >= (exact limit). | `TestOnboardingRequest/confirmBody host/daemon/surface_onboarding_actions_test.go:804` |
| B4 | Disable the inner limit with && false (one over). | `TestOnboardingRequest/confirmBody host/daemon/surface_onboarding_actions_test.go:821` |
| B5 | Add sshsig to the allowed keys (extra sshsig:null alongside webauthn). | `TestOnboardingRequest/confirmBody host/daemon/surface_onboarding_actions_test.go:821` |
| B6 | In lowerHex64 return ok && len(b)==32 (uppercase digest). | `TestOnboardingRequest/confirmBody host/daemon/surface_onboarding_actions_test.go:821` |
| B7 | Replace successful body.WebAuthn by the literal {} before return (byte preservation). | `TestOnboardingRequest/confirmBody host/daemon/surface_onboarding_actions_test.go:804` |
| T5 | Remove {{if .Status.Reason}} · {{.Status.Reason}}{{end}}. | `TestOnboardingRequest/cardReason host/daemon/surface_onboarding_actions_test.go:865` |
| T6 | Rewrite the status anchor href to /x. | `TestOnboardingRequest/cardFields host/daemon/surface_onboarding_actions_test.go:836` |
| T7 | Remove `<style>{{.Style}}</style>`. | `TestOnboardingRequest/cardFields host/daemon/surface_onboarding_actions_test.go:843` |
| T8 | Remove {{.Status.Target}} from the h1. | `TestOnboardingRequest/cardFields host/daemon/surface_onboarding_actions_test.go:833` |

### S2e2 · Frozen review and passkey fixture

Files `host/daemon/surface_onboarding_actions_test.go`. Raw 0/131, planned 0/155 production/test, stress 213. Commit fence **S2e2** = `named-s2e2` + Gc + U.

Children `TestOnboardingRequest/confirmFixture`, `TestOnboardingRequest/confirmReview`.

Build a reusable test helper over newOnboardingHTTP, apPasskey and enrolPasskey at opOrigin. Make each kind from its real draft body, check `draft` status via GET, match checkout, target and actual trusted directory ID. Use a disposable service identity and fake health facts. No live service or tool discovery. Freeze in test code only, using the request generation and input digest, canonical envelope, LF file, unique challenge and controlled clock. Adapt the card fixture and the authority preset intent to the actual input. Check the stored requested row’s digest against SHA-256 of the fixture envelope. GET status then card. Compare ID, state, links, exact escaped review, escaped file including LF and target to independent expectations. Neither GET supplies proof bytes. The virtual signer reads the digest, nonce and expiry from the frozen fixture row. Read evidence around GETs. Return path, row, digest, raw assertion and proof body for later children. Use the actual raw WebAuthn member after wrapping, since marshaling RawMessage can compact it.

Prove the assertion on the requested row with `authority.JudgeOnboardingAction` using a bounded read-only handle. Check signer, credential ID and count 2 while the stored count remains 1 and last use NULL. Keep this positive separate from later crossing tests. Add a reusable read-only evidence helper per decision 6. No production caller yet.

| Mutant | Applied edit in isolated copy | Required kill |
|---|---|---|
| F1 | Use OperatorActionMessageHash instead of OnboardingActionMessageHash for the assertion being checked (own judge must accept). | `TestOnboardingRequest/confirmFixture host/daemon/surface_onboarding_actions_test.go:945` |
| F2 | Change the signed count 2 to 3 (PasskeyUse comparison). | `TestOnboardingRequest/confirmFixture host/daemon/surface_onboarding_actions_test.go:949` |
| F3 | In handleOnboardingRead set card.Review to the empty string (requested GET). | `TestOnboardingRequest/confirmReview host/daemon/surface_onboarding_actions_test.go:967` |
| F4 | Trim the final LF from the card artifact via strings.TrimSuffix (exact file text). | `TestOnboardingRequest/confirmReview host/daemon/surface_onboarding_actions_test.go:967` |
| F5 | In onboardingStatusFor map requested to draft after the switch (status comparison). | `TestOnboardingRequest/confirmReview host/daemon/surface_onboarding_actions_test.go:959` |

### S2e3 · Confirm POST and inert round trip

Files `host/daemon/surface_onboarding_actions_test.go` and `host/daemon/surface_onboarding_actions.go`. Raw 111/63, planned 125/72 production/test, stress 232. Commit fence **S2e3** = `named-s2e3` + Gc + U.

Children `TestOnboardingRequest/confirmOff`, `TestOnboardingRequest/confirmOK`, `TestOnboardingRequest/confirmFlow`.

Implement decisions 1–5 in `handleOnboardingRoutes` and private `handleOnboardingConfirm`. Replace only the old `family` expectations that conflict with confirm. Keep /x, bad ID precedence (add bad ID plus /x), near-family and foreign Host checks. Use 405 MethodNotAllowed “use POST to confirm an onboarding action” for confirm and keep the generic 405 text for other routes. In family retain /x → 404 and add GET confirm → 405 and POST confirm with the old draft body → 400. Include the two-sided runner changes here.

`confirmOff` uses newOperatorHTTP without an assignment. Assert nil and 503 OnboardingDisabled for a well-shaped body at a valid unknown ID, even with the writer held. On a second fixture freeze a real preset, then set the map nil in the test and require the same 503, repeat with only profile enabled, then enable the right kind with a different directory identity and require 409 Conflict. Change dev and inode independently. `confirmOK` checks a valid profile POST through commit (200, confirmed, sign_count 2) as the first positive. `confirmFlow` runs both kinds through draft → status → fixture freeze → requested status → card → POST confirm → status. Require 200 JSON, no-store, exact projection at the second clock, confirmed only, correct assertion bytes, approved_by, confirmed_at, generation and key update. Check no effects per decision 6.

**Declared split** · a — full route with all runner edits, confirmOff and confirmOK (125/45, P1–P4 including P3d, P7, P9 and P10). b — confirmFlow on both kinds (0/27, P5, P6 and P8).

| Mutant | Applied edit in isolated copy | Required kill |
|---|---|---|
| P1 | Disable the early len(d.onboardingDirs)==0 branch (unknown ID becomes 404). | `TestOnboardingRequest/confirmOff host/daemon/surface_onboarding_actions_test.go:1003` |
| P2 | Change the per-kind check to if !enabled && false (disabled must win over directory mismatch). | `TestOnboardingRequest/confirmOff host/daemon/surface_onboarding_actions_test.go:1014` |
| P3 | Ignore the Ino mismatch only (same Dev, changed Ino). | `TestOnboardingRequest/confirmOff host/daemon/surface_onboarding_actions_test.go:1018` |
| P3d | Ignore the Dev mismatch only (same Ino, changed Dev). | `TestOnboardingRequest/confirmOff host/daemon/surface_onboarding_actions_test.go:1018` |
| P4 | Increment cas.Generation before ConfirmOnboarding (409). | `TestOnboardingRequest/confirmOK host/daemon/surface_onboarding_actions_test.go:1030` |
| P5 | Replace the returned state with requested before projection. | `TestOnboardingRequest/confirmFlow host/daemon/surface_onboarding_actions_test.go:1050` |
| P6 | In consumeOnboarding replace the usePasskey call and its error arm with `_ = useKey`. | `TestOnboardingRequest/confirmFlow host/daemon/surface_onboarding_actions_test.go:1056` |
| P7 | Force the confirm switch case false (404). | `TestOnboardingRequest/confirmOff host/daemon/surface_onboarding_actions_test.go:1003` |
| P9 | Pass context.TODO() instead of ctx at ReadOnboardingAction (unbounded). | `TestOnboardingRequest/confirmOK host/daemon/surface_onboarding_actions_test.go:1030` |
| P10 | Pass context.TODO() instead of ctx at ConfirmOnboarding (unbounded). | `TestOnboardingRequest/confirmOK host/daemon/surface_onboarding_actions_test.go:1030` |
| P8 | Replace confirmed_at's now argument with now-1 in confirmOnboardingCAS. | `TestOnboardingRequest/confirmFlow host/daemon/surface_onboarding_actions_test.go:1056` |

### S2e4 · O02 confirmation guard order

Files `host/daemon/surface_onboarding_actions_test.go`. Raw 0/117, planned 0/139 production/test, stress 191. Commit fence **S2e4** = `named-s2e4` + Gc + U.

Children `TestOnboardingRequest/confirmPath`, `TestOnboardingRequest/confirmHeaders`, `TestOnboardingRequest/confirmSize`, `TestOnboardingRequest/confirmOrder`.

Drive `Handler()` with fresh bodies. Pin the path, method, header matrix and byte boundaries in decisions 1–2. Include foreign Host with body spy and malformed path, each method on an existing row, and an enabled valid proof at exactly 20 KiB including spaces. On a fresh requested row check 20 KiB + 1 and a failing reader. Send a second foreign Host request with a clean path and a valid proof so that the zero-read check cannot be satisfied by path rejection. Check no Location or Access-Control-* on refusals. While off, cross-origin plus malformed JSON must give 403, malformed proof 400, correctly framed proof 503. Reuse the S2d empty and repeated header cases. Run each failure against the same pre/post observations as the successful control permits.

| Mutant | Applied edit in isolated copy | Required kill |
|---|---|---|
| G1 | Remove Host gate with && false (421 and zero spy reads). | `TestOnboardingRequest/confirmPath host/daemon/surface_onboarding_actions_test.go:1080` |
| G2 | Disable ValidOperatorActionID rejection with && false (bad ID plus bad suffix). | `TestOnboardingRequest/confirmPath host/daemon/surface_onboarding_actions_test.go:1087` |
| G3 | Admit GET as well as POST inside confirm (405). | `TestOnboardingRequest/confirmPath host/daemon/surface_onboarding_actions_test.go:1092` |
| G4 | Admit HEAD as well as POST (405 and headers). | `TestOnboardingRequest/confirmPath host/daemon/surface_onboarding_actions_test.go:1092` |
| G5 | Disable EscapedPath comparison only (encoded delimiter). | `TestOnboardingRequest/confirmPath host/daemon/surface_onboarding_actions_test.go:1097` |
| G6 | Disable path.Clean comparison only (trailing slash). | `TestOnboardingRequest/confirmPath host/daemon/surface_onboarding_actions_test.go:1097` |
| G7 | Disable RawQuery comparison only. | `TestOnboardingRequest/confirmPath host/daemon/surface_onboarding_actions_test.go:1097` |
| G8 | Allow empty Origin in allowedApprovalOrigin (present empty). | `TestOnboardingRequest/confirmHeaders host/daemon/surface_onboarding_actions_test.go:1120` |
| G9 | Guard len(origin)!=1 with && false (two values, good first). | `TestOnboardingRequest/confirmHeaders host/daemon/surface_onboarding_actions_test.go:1120` |
| G10 | Guard len(fetch)>1 with && false. | `TestOnboardingRequest/confirmHeaders host/daemon/surface_onboarding_actions_test.go:1120` |
| G11 | Guard len(media)!=1 with && false. | `TestOnboardingRequest/confirmHeaders host/daemon/surface_onboarding_actions_test.go:1120` |
| G12 | Disable the Authorization term alone. | `TestOnboardingRequest/confirmHeaders host/daemon/surface_onboarding_actions_test.go:1120` |
| G13 | Disable the Cookie term alone. | `TestOnboardingRequest/confirmHeaders host/daemon/surface_onboarding_actions_test.go:1120` |
| G14 | Accept cross-site in sameOriginFetch. | `TestOnboardingRequest/confirmHeaders host/daemon/surface_onboarding_actions_test.go:1120` |
| G15 | Accept text/plain in jsonMediaType. | `TestOnboardingRequest/confirmHeaders host/daemon/surface_onboarding_actions_test.go:1120` |
| G16 | Pass 64<<10 instead of MaxApproveBodyBytes (one over). | `TestOnboardingRequest/confirmSize host/daemon/surface_onboarding_actions_test.go:1145` |
| G17 | Pass MaxApproveBodyBytes-1 (exact control). | `TestOnboardingRequest/confirmSize host/daemon/surface_onboarding_actions_test.go:1149` |
| G18 | Move the disabled check before readOperatorPOST. | `TestOnboardingRequest/confirmOrder host/daemon/surface_onboarding_actions_test.go:1162` |
| G19 | Move the disabled check between readOperatorPOST and decoding. | `TestOnboardingRequest/confirmOrder host/daemon/surface_onboarding_actions_test.go:1166` |
| G20 | Change the non-size read failure status to 413. | `TestOnboardingRequest/confirmSize host/daemon/surface_onboarding_actions_test.go:1140` |
| G21a | Admit PUT inside confirm. | `TestOnboardingRequest/confirmPath host/daemon/surface_onboarding_actions_test.go:1092` |
| G21b | Admit DELETE inside confirm. | `TestOnboardingRequest/confirmPath host/daemon/surface_onboarding_actions_test.go:1092` |
| G21c | Admit PATCH inside confirm. | `TestOnboardingRequest/confirmPath host/daemon/surface_onboarding_actions_test.go:1092` |
| G21d | Admit OPTIONS inside confirm. | `TestOnboardingRequest/confirmPath host/daemon/surface_onboarding_actions_test.go:1092` |
| G22 | Accept an Origin with an evil suffix via prefix matching. | `TestOnboardingRequest/confirmHeaders host/daemon/surface_onboarding_actions_test.go:1120` |
| G23 | Skip decode error handling with && false (SSH and malformed bodies). | `TestOnboardingRequest/confirmOrder host/daemon/surface_onboarding_actions_test.go:1166` |

### S2e5 · Proof refusals, binding and fresh clock

Files `host/daemon/surface_onboarding_actions_test.go`. Raw 0/146, planned 0/173 production/test, stress 237. Commit fence **S2e5** = `named-s2e5` + Gc + U.

Children `TestOnboardingRequest/confirmReject`, `TestOnboardingRequest/confirmBinding`, `TestOnboardingRequest/confirmClock`, `TestOnboardingRequest/confirmBusy`.

Use good digests and well-formed requests up to the property under test. Pin 422 for {}, forged signature, missing UV, wrong RP, client origin, unregistered key, revoked enrollment and counters 0 and 1. Include one invalid proof with a held writer to distinguish a read judge from a deferred store refusal. Check the same valid proof succeeds on a clean control. Assert status/class and the exact durable snapshot for each refusal. Pin missing, draft, cancelled, wrong digest, changed reviewed file, expiry equality, clock behind and Busy with Retry-After 1. For a changed-file refusal sign a second otherwise identical canonical review with a different LF file hash and submit its assertion under the original outer digest. Keep original stored bytes.

Use the V4 TryLock clock probe and two distinct samples. Have the hook store a flag atomically if the lock is free, release that probe acquisition, then assert in the child after the HTTP return. Set the second to exact expiry to force transactional refusal. Check release on success and refusal. Use test-only cancellation through the store. Use the V4 MissingAndWriter fixture’s unreadable enrollment to reach JudgeStepStore and its Rollback trigger raising ABORT on approved_by to interrupt the CAS after passkey use. Set up each isolated fixture before baseline, require 503 Disconnected and identical action, credential hash, row counts, last use and counter after refusal. Use a valid proof and held writer for Busy.

**Declared split** · a — confirmReject and confirmBinding (0/98). b — confirmClock and confirmBusy (0/75).

| Mutant | Applied edit in isolated copy | Required kill |
|---|---|---|
| J1 | In assertionSteps disable the W12 UV condition. | `TestOnboardingRequest/confirmReject host/daemon/surface_onboarding_actions_test.go:1201` |
| J2 | Disable W10 RP comparison with && false. | `TestOnboardingRequest/confirmReject host/daemon/surface_onboarding_actions_test.go:1201` |
| J3 | Disable W7 Origin comparison with && false. | `TestOnboardingRequest/confirmReject host/daemon/surface_onboarding_actions_test.go:1201` |
| J4 | Disable W14 signature error return with err!=nil && false. | `TestOnboardingRequest/confirmReject host/daemon/surface_onboarding_actions_test.go:1201` |
| J5 | Convert the handler's NotApproved status to 200 (separate child cases for unknown, revoked, zero and stale counter). | `TestOnboardingRequest/confirmReject host/daemon/surface_onboarding_actions_test.go:1201` |
| J6 | Suppress judge error handling for a forged proof (writer Busy replaces 422). | `TestOnboardingRequest/confirmBusy host/daemon/surface_onboarding_actions_test.go:1296` |
| J7 | Map writer-open failure to Disconnected instead of Busy. | `TestOnboardingRequest/confirmBusy host/daemon/surface_onboarding_actions_test.go:1302` |
| J8 | Ignore body.Digest comparison while still deriving CAS digest from the stored bytes. | `TestOnboardingRequest/confirmBinding host/daemon/surface_onboarding_actions_test.go:1233` |
| J9 | Disable W6 challenge comparison for the changed-file assertion. | `TestOnboardingRequest/confirmBinding host/daemon/surface_onboarding_actions_test.go:1240` |
| J10 | Return 422 instead of 409 on the non-requested state. | `TestOnboardingRequest/confirmBinding host/daemon/surface_onboarding_actions_test.go:1245` |
| J11 | Remove the confirm lock and deferred unlock together (TryLock). | `TestOnboardingRequest/confirmClock host/daemon/surface_onboarding_actions_test.go:1262` |
| J12 | Reuse the read clock instead of sampling before ConfirmOnboarding. | `TestOnboardingRequest/confirmClock host/daemon/surface_onboarding_actions_test.go:1272` |
| J13 | Disable now < row.CreatedAt check (clock behind). | `TestOnboardingRequest/confirmClock host/daemon/surface_onboarding_actions_test.go:1278` |
| J14 | Map ErrOperatorExpired from the CAS to generic Conflict instead of Expired. | `TestOnboardingRequest/confirmClock host/daemon/surface_onboarding_actions_test.go:1283` |
| J15 | Send read misses to the generic disconnected arm. | `TestOnboardingRequest/confirmBinding host/daemon/surface_onboarding_actions_test.go:1248` |
| J16 | Disable JudgeStepStore mapping with && false (unreadable enrollment becomes 422). | `TestOnboardingRequest/confirmBusy host/daemon/surface_onboarding_actions_test.go:1306` |
| J17 | In ConfirmOnboarding commit tx before returning the interrupted CAS error (counter snapshot changes). | `TestOnboardingRequest/confirmBusy host/daemon/surface_onboarding_actions_test.go:1310` |
| J18 | In the unknown-key branch of passkeyApprover change the step to JudgeStepStore (must be 422). | `TestOnboardingRequest/confirmReject host/daemon/surface_onboarding_actions_test.go:1205` |
| J19 | In the handler map the error wrapping approval.ErrSignCountRegression to Disconnected (stale proof must be 422). | `TestOnboardingRequest/confirmReject host/daemon/surface_onboarding_actions_test.go:1209` |

### S2e6 · O04 confirm transport and exact replay

Files `host/daemon/surface_onboarding_actions_test.go`. Raw 0/131, planned 0/155 production/test, stress 213. Commit fence **S2e6** = `named-s2e6` + Gc + U.

Children `TestOnboardingRequest/confirmReplay`, `TestOnboardingRequest/confirmLost`, `TestOnboardingRequest/confirmDouble`.

Both kinds, fresh stores per scenario. Sequential exact retry with a later clock, then a different valid assertion (count 3) against the same digest, and a different outer digest with identical assertion. The exact retry gets the existing status, including projected expiry on late retry. Changes get 409 Conflict. Compare against the snapshot after success. Drop the first reply after the server completes (consume/discard without decoding, observe the commit from a fresh reader), then retry the identical bytes. Race a pair with a start barrier and bounded client, collect both responses and errors before asserting in the parent. Both replies must identify the same confirmed revision. No Fatal in a goroutine.

Count actual committed updates using the S2c9 disposable AFTER UPDATE tally pattern (one package_reservations entry per observed event with a fixture-only namespace), scoped to this key and action before baseline. Observe key updates, transitions to confirmed, claims, actions, effects as (0,0,0,1,0) → (1,1,0,1,0) after each pair. The observer records only real events using the existing fixture ledger. No prefilled rows or new schema objects in production. Read count 1 → 2 and last_used_at once at the first commit. A repeat must preserve both, the file hash and every stored field. Run the race ten times. To distinguish an exact retry from an equal decoded value, also change only internal JSON whitespace in the assertion object by direct byte insertion after wrapping. Require Conflict without a second use.

| Mutant | Applied edit in isolated copy | Required kill |
|---|---|---|
| R1 | Run JudgeOnboardingAction even on stored assertions (consumed). | `TestOnboardingRequest/confirmReplay host/daemon/surface_onboarding_actions_test.go:1331` |
| R2 | Disable the store byte comparison with && false (different proof). | `TestOnboardingRequest/confirmReplay host/daemon/surface_onboarding_actions_test.go:1338` |
| R2b | At the replay comparison compact the incoming assertion with json.Compact into a bytes.Buffer (add encoding/json) and compare compacted bytes to the originally compact stored assertion. | `TestOnboardingRequest/confirmReplay host/daemon/surface_onboarding_actions_test.go:1338` |
| R3 | Skip outer digest equality only on stored assertions. | `TestOnboardingRequest/confirmReplay host/daemon/surface_onboarding_actions_test.go:1343` |
| R4 | Suppress the store replay expiry projection. | `TestOnboardingRequest/confirmReplay host/daemon/surface_onboarding_actions_test.go:1350` |
| R5 | In the store replay branch update last_used_at to now and explicitly commit before returning. | `TestOnboardingRequest/confirmLost host/daemon/surface_onboarding_actions_test.go:1380` |
| R6 | Commit a self-assignment of sign_count in that replay branch (same value, tally sees two). | `TestOnboardingRequest/confirmLost host/daemon/surface_onboarding_actions_test.go:1384` |
| R7 | Skip usePasskey as in P6 (expected tally). | `TestOnboardingRequest/confirmDouble host/daemon/surface_onboarding_actions_test.go:1430` |
| R8 | Remove humanMu pair, run with -race -count=10 (Busy). If overlap is missed require the deterministic J11 probe on this child too. | `TestOnboardingRequest/confirmDouble host/daemon/surface_onboarding_actions_test.go:1425` |

### S2e7 · O03 V4 start and finish crossings

Files `host/daemon/surface_onboarding_actions_test.go`. Raw 0/149, planned 0/176 production/test, stress 241. Commit fence **S2e7** = `named-s2e7` + Gc + U.

Children `TestOnboardingRequest/startIn`, `TestOnboardingRequest/startOut`, `TestOnboardingRequest/finishIn`, `TestOnboardingRequest/finishOut`.

Each child gets a fresh requested onboarding action and a requested V4 action with the same enrolled passkey. Start uses `f.request(opRequest(1))`. For finish publish a valid OperatorFinishReview in the heartbeat catalogue, readiness both, get the actual verb review and use its argv and catalogueGeneration with a fresh operationId and no task. Check the requested kind and ConfirmOnSurface or supported start options. Use `OperatorActionMessageHash` over that row and its own nonce and expiry.

For startIn and finishIn carry the V4 assertion in the correct onboarding body to onboarding confirm. For startOut and finishOut post the onboarding assertion under the V4 row's digest to `POST /surface/operator-actions/<id>/confirm`. Require 422 NotApproved, then own-domain success as in decision 7. Both use the same V4 endpoint. Keep V3 verb/PR confirmation separate.

**Declared split** · a — shared V4 crossing helper and both start children (0/99). b — finish catalogue and both finish children (0/77).

| Mutant | Applied edit in isolated copy | Required kill |
|---|---|---|
| X1 | W6 off for the V4 start assertion into onboarding. | `TestOnboardingRequest/startIn host/daemon/surface_onboarding_actions_test.go:1510` |
| X2 | W6 off for the onboarding assertion into start. | `TestOnboardingRequest/startOut host/daemon/surface_onboarding_actions_test.go:1519` |
| X3 | W6 off for the V4 finish assertion into onboarding. | `TestOnboardingRequest/finishIn host/daemon/surface_onboarding_actions_test.go:1530` |
| X4 | W6 off for the onboarding assertion into finish. | `TestOnboardingRequest/finishOut host/daemon/surface_onboarding_actions_test.go:1541` |

### S2e8 · O03 mint and live allowance crossings

Files `host/daemon/surface_onboarding_actions_test.go`. Raw 0/137, planned 0/162 production/test, stress 222. Commit fence **S2e8** = `named-s2e8` + Gc + U.

Children `TestOnboardingRequest/mintIn`, `TestOnboardingRequest/mintOut`, `TestOnboardingRequest/allowanceIn`, `TestOnboardingRequest/allowanceOut`.

Use putRequest with a live mint and assertionFor, then the correct onboarding digest with that assertion. Also send a valid onboarding assertion to the live mint via `POST /surface/approve/<id>` with the mint digest. Use the actual mint refusal class (see decision 7). For allowance use the lifecycle test's disposable preset and service, real POST prepare with enrolled key, validated reply, and the current allowance signer. Send that assertion to onboarding. In reverse send grant with the live prepared challenge and onboarding WebAuthn bytes. Require proof refusal plus unchanged durable evidence and zero new grants. Take consumes the challenge even on refusal. Re-prepare for a good grant. Keep allowance lifecycle, mint, V4 and authority production files untouched. Run the full landing union.

| Mutant | Applied edit in isolated copy | Required kill |
|---|---|---|
| X5 | W6 off for the live mint into onboarding. | `TestOnboardingRequest/mintIn host/daemon/surface_onboarding_actions_test.go:1590` |
| X6 | W6 off for onboarding into live mint. | `TestOnboardingRequest/mintOut host/daemon/surface_onboarding_actions_test.go:1601` |
| X7 | W6 off for a prepared allowance into onboarding. | `TestOnboardingRequest/allowanceIn host/daemon/surface_onboarding_actions_test.go:1650` |
| X8 | W6 off for onboarding into grant (must reach grant acceptance at this base). | `TestOnboardingRequest/allowanceOut host/daemon/surface_onboarding_actions_test.go:1665` |

## Oracle handoff

S2e1 closes E10. S2e2 supplies both proof controls, S2e3 the default and route walk, S2e4 the O02 guard matrix. S2e5 and S2e7–8 carry O03 refusals. S2e6 joins the O04 request tests and TestOnboardingClaim/reconnect. Keep all S2a proof and O12 law gates. Simultaneous runner readiness (N4) remains an S3 question.

## Censuses and CI fan-out

- **Deadline-free reads** · Keep TestNoNewDeadlineFreeStoreReads and store deadline tests. No pin changes. Inject a scan-only .GetWorld(context.Background(), ref) probe inside a comment in the new handler (the residue scanner counts source matches). Expect the zero-pin error. Exercise the read and CAS deadline requirements in confirmOK.
- **Context** · No pin edit. TestProductionContextRoots and TestProductionGoSurface. Inject _ = context.Background() then separately _ = context.WithoutCancel(r.Context()) in the new handler. Expect the direct-root error and/or exact map mismatch. The allowed timeout derives from the request.
- **Writers** · No pin edit. Six writer sites remain. Substitute store.OpenCredentials(d.credentialsPath) in the handler. TestDaemonCredentialWriterSites must name it.
- **Routes** · No mux or daemon.go edit. Frozen sixteen pairs, TestApprovalRoutesRegistered and TestConfirmRoutesRegistered. Add a literal GET /v1/zz-probe HandleFunc with an empty handler. Separately replace the wrapped handler of GET /surface/requests.json and POST /surface/confirm/{id} with `func(http.ResponseWriter,*http.Request){}` so both edits compile. Expect the corresponding inventory to fail. The new family itself is covered by confirmPath.
- **Broker** · No driver or subprocess. Add an os/exec import and _ = exec.Command("probe") in a scratch copy. Both no-exec-site and TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential must reject the added file. Do not start the command.
- **Laws** · No change to scope, bindings, exemptions or manifests. Check jq '.ratchet.scope' design_docs/semantic-laws.json for host/store/onboarding_*.go and no daemon glob together. Inject an exported pure unbound function in an in-scope onboarding store file. TestLawRatchetHoldsAtHEAD must name it. Keep semantic-share, drift and verifygate.
- **Judge** · No mint, allowance, V4 or effect caller. Inject _ = authority.JudgeAssertion in the handler to red no-mint-judge. Use a real mint call as the positive control. See the runner edits for the only new authorized calls.

**S2e3 census controls.** Run each edit above independently after the handler lands. Test names are roots for these inventories. The premises ledger quotes the pinned diagnostics. No census exception is budgeted.

| Probe | Required red |
|---|---|
| Background, WithoutCancel (separate) | TestProductionContextRoots · `host/store/context_roots_test.go:207` and/or `host/store/context_roots_test.go:252` |
| Deadline-free residue | TestNoNewDeadlineFreeStoreReads · `host/store/context_read_test.go:443` |
| Direct credentials open | TestDaemonCredentialWriterSites · `host/daemon/surface_approve_post_guard_test.go:169` |
| Extra /v1/ registration | TestFrozenV1RouteTableMatchesMux · `host/daemon/route_table_test.go:53` |
| Unwrapped requests or confirmation registration | TestApprovalRoutesRegistered · `host/daemon/surface_approve_test.go:33` or TestConfirmRoutesRegistered · `host/daemon/surface_confirm_read_test.go:86` respectively |
| New subprocess file | TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential · `host/broker/registry_publish_test.go:1245` plus no-exec-site |
| Unbound in-scope function | TestLawRatchetHoldsAtHEAD · `host/lawratchet/lawratchet_test.go:50` |

## Run contract and fences

One 30-minute executor per checkpoint. Inherit S2d G and S2c onboarding_gate with `j=design_docs/planned/sprint_w-ui-profile-propose-and-presets-s2e.json`, TMPDIR under scratch, unchanged Go caches, AILANG_BIN and WORLD_PKG_AILANG_BIN both pinned to `/Users/voightkampff/.pinned-ailang/v1.0.0/ailang`. No .ail edits or git writes. Save green cumulative files under `.snap/<id>/<repo path>` and copy evidence outside the tree before whole legs. Measure each overlay against its predecessor via `git diff --no-index --numstat` (rc 1 for differences). Controller alone commits.

**Executor fence** · run the JSON milestone executor_fence under G with errexit, pipefail and exact required_families verification. Bare names expand under TestOnboardingRequest, Test-prefixed names stay literal. Use go test -json -count=1 plus jq -se requiring a pass event for each and refusing skips. Keep the reconnect race and request race. Preserve TestNoNewDeadlineFreeStoreReads in the inherited store gate. Split legs inherit prior names plus just the half's new children. In socket-restricted lanes patch only a disposable copy to NewRecorder, label PATCHED-RIG and keep the edit out of the overlay. Any real bind refusal is UNINFORMATIVE UNDER SANDBOX. Controller and judge rerun unmodified on real sockets, including sampled kills.

**G override** · use this name selector instead of S2c's length floor. Load the S2c onboarding_gate function with the selected names. Require the exact cumulative child set in the negative-control table as an independent check. With `i=S2e1`, the gate predicate using these names returned false (rc 1) on the patched base and true (rc 0) on both candidate runs. This local jq check is separate from the controller's rc 3 convention.

```sh
names=$(jq -ce --arg i "$i" '.milestones[] | select(.id==$i) | .required_families |
  map(if startswith("Test") then . else "TestOnboardingRequest/"+. end) |
  select(length>0 and length==(unique|length))' "$j")
```

**Mutation evidence** · green control, one edit anchored on the declaration, print the actual unified diff and check coordinates, then a separate compile result before the exact child. Require the expected failed assertion, never a build error, panic, timeout or setup failure. Log survivors with the same diff standard. Probe equivalence on a reaching input. Restore by SHA-256 and line count, rerun green. Record and reproduce each CI red per attempt with test and queue row (including `TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential/…/exec_long.go/driver0` row 297, `TestMarketingSupervisorFakeDaemonCleanup/{shell-exit,shell-hup}` row 254 folded into 258 and `TestMissionConfigDefaultFlowIntegration` row 289 when applicable). Re-run the same failures on base and candidate in isolation before attributing them. No CI run claimed here.

**Controller commit fence for every row** · `"$S/outside-s2.sh" "$TREE" named-s2eN` plus both lists below, S here meaning the controller's run scratch. Require all due .rc files present and zero. These controller commands are outside the planner's targeted-test remit.

- Gc plus daemon checks · `named-s2a8 v4-parity v4-parity-store context-roots approval store lawratchet semantic-share fmt vet vet-linux compile pure-approval no-mint-judge no-exec-site no-onboarding-caller race build-pair v4-daemon daemon-hunk`
- U · `verifygate ripple authority daemon cmdworldd older-reader verify_ail broker-guard boundary build all`

### Runner edits and negative controls

Reference `/Users/voightkampff/.ailang/state/world-iter578/run-scratch/outside-s2.sh`, read only, `wc -l` 1,085 and `shasum -a 256` `3c0a30f78178d69649f85c171b45a09242680523b6581fd36fc0e2ae4081b369`.

1. Work on a controller copy only. Re-pin BASE_SHA at each routed predecessor. Add named-s2e* to families() and extend the named-s2d6b case including all inherited proof, store, reconnect, preview, sketch and authority checks. Initialize dch to the full 26-child S2d6b list and append cumulative new children. Check exact root and child PASS, reject missing, skipped or failed tests. For a split use named-s2eNa and named-s2eNb, with only due children. Re-run v4-daemon-negctl separately (rc 3 only for its absent name).

2. From S2e3, keep ALLOWRX file and receivers restricted. Require ro.ReadOnboardingAction exactly twice (read and confirm), wr.RequestOnboardingDraft once. Change nread 1→2, duplicate 2→3 and moved-read probe to copy only one call (one residual). Adjust the CRX/cuse and JRX/juse filters separately for one wr.ConfirmOnboarding and one authority.JudgeOnboardingAction in the confirm declaration only. Require zero other uses including Recheck, Claim, Cancel and Freeze. Count occurrences, reject duplicates in-place and moved uses in surface_operator.go separately, retain raw SQL, boundary, const-only and statement-shaped switch controls.

3. build-pair from S2e3: overlay the actual daemon production file too after archive, keep exported ZzProbe for store, require renamed read=2, request=1, confirm=1. Replace zzProbe by ZzProbe in authority renames AND declaration checks. Rename JudgeOnboardingAction in the daemon file too, assert one renamed invocation, no recheck. Keep zero left/leftj, both builds and all original-name injected failures by name. Candidate-configured count legs separately red on predecessor counts 1/0/0 (read/confirm/judge). Verify each missing-call control independently so an early read-count exit cannot mask either of the other probes. If split, change all three counts at 3a.

4. Keep fmt TOUCHED and no-exec-site unchanged. Keep no-mint-judge scan, move its positive grep to authority.JudgeAssertion in surface_approve.go now so 303 cannot vacate it. daemon-hunk keeps DH_BASE=fdf35317 and 4/1 with 5/1 negative. Keep v4-daemon unchanged. Add daemon race coverage to race using the executor race command and require each due child in all ten passes (use -json and count terminal events). Preserve store and authority race checks.

Split the new children after the first two for 3a, 5a and 7a. Mark the a/b IDs and required families in a controller-local JSON copy before running G. For b include all a names in the baseline. Preserve the full Gc and U fence on each half.

On the immediate pre-overlay base require predecessor green. Run the new named leg there unchanged. Exactly the following daemon names must be missing (rc 3), with every inherited gate green. On the candidate all names must pass. Test structural controls separately from the named leg.

| Leg | Missing under TestOnboardingRequest |
|---|---|
| named-s2e1 | confirmBody, cardFields, cardReason |
| named-s2e2 | confirmFixture, confirmReview |
| named-s2e3 | confirmOff, confirmOK, confirmFlow |
| named-s2e4 | confirmPath, confirmHeaders, confirmSize, confirmOrder |
| named-s2e5 | confirmReject, confirmBinding, confirmClock, confirmBusy |
| named-s2e6 | confirmReplay, confirmLost, confirmDouble |
| named-s2e7 | startIn, startOut, finishIn, finishOut |
| named-s2e8 | mintIn, mintOut, allowanceIn, allowanceOut |

## Collision surface

Only the two onboarding daemon files are in the implementation allocation. Recheck concurrent slots and open PRs against those files, daemon.go, guard helpers, confirmation seams, #854/row 303, V4 fixtures, credentials migrations and QUICKSTART before routing. Rebase and remeasure any moved line or runner anchor. Do not format daemon.go or edit the allowance backend. `git log origin/dev --oneline --grep S2h` and `git log origin/dev --grep S2h --name-only --format=%h` show only mission and plan files at this base. Carry the row 273 rebase rule to S3.

## Design questions

None. No new persistent shape, route outside §2.2, operator command or flag.

## Premises found false

- The umbrella's 820-line projection misses the combined guard, transport and crossing tests. The S2d E1(a) 1.74× test factor described S2c. S2d measures 905/661.
- The cited allowance lines 444–453 now prepare a challenge. The live grant judge is later in that file. Start and finish share one V4 confirmation handler.
- Disabled does not mean zero credentials opens. Origin construction can read active passkeys even before Host rejection. The off switch blocks action access and writes.
- Normal draft, failed and expired statuses carry no reason. Only unavailable has one. The valid-ID /confirm path is currently explicitly tested as unknown.
- The inherited S2c names filter requires over 67 names. S2e1 has only 35 required families including reconnect, so the G replacement below is necessary.
- The authority rename probe is private even though store probes use an exported prefix. The runner's race leg currently covers store and authority only. The no-mint-judge control itself depends on the old allowance implementation.
- ConfirmOnboarding takes raw bytes and derives its own proof. Rejudging an exact consumed retry as a fresh action would reject it.

## Verification log

### Base premises

Read at `7eaadcf2` via `git show 7eaadcf2:<path>` with `nl -ba`. Quotes are literal line excerpts. Runner references below use the external file identified above and `nl -ba` instead. For the historical comparison run `git show 1aa6badc -- host/daemon/surface_operator_confirm.go host/daemon/surface_operator_confirm_test.go host/daemon/surface_operator_read.go`. Use the current shared handler for finish.

- `host/daemon/surface_onboarding_actions.go:25` “const onboardingPath = "/surface/onboarding-actions"”
- `host/daemon/surface_onboarding_actions.go:143` “out.State, out.Reason = "unavailable", "unknown stored action state"”
- `host/daemon/surface_onboarding_actions.go:147` “out.State, out.Reason = "unavailable", "invalid stored action identity"”
- `host/daemon/surface_onboarding_actions.go:181` “onboarding := d.approvalRoute(d.handleOnboardingRoutes)”
- `host/daemon/surface_onboarding_actions.go:192` “if r.URL.Path != r.URL.EscapedPath() || path.Clean(r.URL.Path) != r.URL.Path || r.URL.RawQuery != "" {”
- `host/daemon/surface_onboarding_actions.go:204` “case !verbs.ValidOperatorActionID(id):”
- `host/daemon/surface_onboarding_actions.go:207` “case hasSuffix && suffix != "status.json":”
- `host/daemon/surface_onboarding_actions.go:210` “case r.Method == http.MethodGet:”
- `host/daemon/surface_onboarding_actions.go:215` “writeApprovalRefusal(w, http.StatusMethodNotAllowed, "MethodNotAllowed", "use GET for a card or status, or POST to request a draft")”
- `host/daemon/surface_onboarding_actions.go:228` “dir, enabled := d.onboardingDirs[draft.Kind]”
- `host/daemon/surface_onboarding_actions.go:230` “writeApprovalRefusal(w, http.StatusServiceUnavailable, "OnboardingDisabled", "onboarding actions are not enabled on this service")”
- `host/daemon/surface_onboarding_actions.go:242` “wr, err := d.openConfirmationWriter()”
- `host/daemon/surface_onboarding_actions.go:253` “row, err := wr.RequestOnboardingDraft(ctx, store.OnboardingRequest{ID: "oa-" + hex.EncodeToString(id[:]), OperationID: draft.OperationID,”
- `host/daemon/surface_onboarding_actions.go:264` “<title>Onboarding action</title><style>{{.Style}}</style></head><body>”
- `host/daemon/surface_onboarding_actions.go:265` “<h1 id="onboarding-title">{{.Status.Kind}} {{.Status.Target}}</h1>”
- `host/daemon/surface_onboarding_actions.go:266` “<p id="onboarding-state" data-state="{{.Status.State}}">{{.Status.State}}{{if .Status.Reason}} · {{.Status.Reason}}{{end}}</p>”
- `host/daemon/surface_onboarding_actions.go:270` “{{if .Status.StatusHref}}<p><a href="{{.Status.StatusHref}}">Action status (JSON)</a></p>{{end}}”
- `host/daemon/surface_onboarding_actions.go:285` “row, err := ro.ReadOnboardingAction(ctx, id, now)”
- `host/daemon/surface_onboarding_actions.go:299` “}{Status: status, Artifact: string(row.Artifact.V), Style: template.CSS(surfacepage.OperatorStyle)}”
- `host/daemon/surface_onboarding_actions.go:313` “_ = onboardingCard.Execute(w, card)”
- `host/daemon/surface_onboarding_actions_test.go:67` “func newOnboardingHTTP(t *testing.T, kinds ...string) (*operatorHTTP, onboardingDestinations) {”
- `host/daemon/surface_onboarding_actions_test.go:78` “f.d.onboardingDirs = dirs”
- `host/daemon/surface_onboarding_actions_test.go:95` “func TestOnboardingRequest(t *testing.T) {”
- `host/daemon/surface_onboarding_actions_test.go:320` “if f.d.onboardingDirs != nil {”
- `host/daemon/surface_onboarding_actions_test.go:382` “obHTTPRefusal(t, "bad id and suffix", f.do("GET", onboardingPath+"/oa-XYZ/confirm", nil, nil), 400, "BadRequest", "an onboarding action id is oa- and 32 lowercase hex digits")”
- `host/daemon/surface_onboarding_actions_test.go:388` “for _, suffix := range []string{"/confirm", "/x"} {”
- `host/daemon/surface_onboarding_actions_test.go:692` “t.Fatalf("HEAD %s: %d %v (%v), want 405 refusal headers without Allow", path, res.Code, res.Header(), err)”
- `host/daemon/surface_onboarding_actions_test.go:743` “_, err = w.FreezeOnboardingDraft(boundedTestContext(t), row.ID, row.Generation, [32]byte(row.InputDigest), envelope, file, sha256.Sum256([]byte("challenge")), apT0)”
- `host/daemon/surface_onboarding_actions_test.go:783` “if after := f.evidence().db; after != before || countOnboardingRows(t, f.d.credentialsPath) != rows {”
- `host/daemon/surface_onboarding_actions_test.go:837` “row, err := ro.ReadOnboardingAction(boundedTestContext(t), id, apT0)”
- `host/daemon/daemon.go:532` “// onboardingDirs is each onboarding kind's trusted destination dir (§2.1); New never sets it, so every kind is refused.”
- `host/daemon/daemon.go:1353` “d.onboardingRoutes(d.operatorRoutes(mux))”
- `host/daemon/surface_approve.go:64` “if ro, err := store.OpenCredentialsReadOnly(d.credentialsPath); err == nil {”
- `host/daemon/surface_approve.go:79` “o := d.approvalOrigins(ctx, r)”
- `host/daemon/surface_approve.go:81` “if !allowedApprovalHost(r.Host, o) {”
- `host/daemon/surface_approve.go:305` “signed, err = authority.JudgeAssertion(ctx, ro, row, artifact, now)”
- `host/daemon/surface_approve.go:313` “writeApprovalRefusal(w, http.StatusUnprocessableEntity, "NotApproved", what+" does not approve request "+id+": "+err.Error())”
- `host/daemon/surface_approve_guard.go:53` “func allowedApprovalOrigin(origin string, o []string) bool { return slices.Contains(o, origin) }”
- `host/daemon/surface_approve_guard.go:57` “func sameOriginFetch(site string) bool { return site == "" || site == "same-origin" }”
- `host/daemon/surface_approve_guard.go:63` “return err == nil && mt == "application/json"”
- `host/daemon/surface_operator.go:173` “case suffix == "confirm":”
- `host/daemon/surface_operator.go:175` “d.handleOperatorConfirm(w, r, id, origins)”
- `host/daemon/surface_operator.go:190` “case len(r.Header.Values("Authorization")) != 0 || len(r.Header.Values("Cookie")) != 0:”
- `host/daemon/surface_operator.go:192` “case len(origin) != 1 || !allowedApprovalOrigin(r.Header.Get("Origin"), origins):”
- `host/daemon/surface_operator.go:194` “case len(fetch) > 1 || !sameOriginFetch(r.Header.Get("Sec-Fetch-Site")):”
- `host/daemon/surface_operator.go:196` “case len(media) != 1 || !jsonMediaType(r.Header.Get("Content-Type")):”
- `host/daemon/surface_operator.go:199` “raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, cap))”
- `host/daemon/surface_operator.go:203` “writeApprovalRefusal(w, http.StatusRequestEntityTooLarge, "TooLarge", "the operator action body exceeds its byte limit")”
- `host/daemon/surface_operator_confirm.go:50` “func (d *Daemon) handleOperatorConfirm(w http.ResponseWriter, r *http.Request, id string, origins []string) {”
- `host/daemon/surface_operator_confirm.go:51` “raw, ok := readOperatorPOST(w, r, origins, surfacepage.MaxApproveBodyBytes)”
- `host/daemon/surface_operator_confirm.go:60` “body, err := surfacepage.ParseApproveBody(raw)”
- `host/daemon/surface_operator_confirm.go:74` “d.humanMu.Lock()”
- `host/daemon/surface_operator_confirm.go:76` “ctx, cancel := context.WithTimeout(r.Context(), d.commitBudget)”
- `host/daemon/surface_operator_confirm.go:99` “})) || a.Kind == "finish" && a.Options.ConfirmOnSurface”
- `host/daemon/surface_operator_confirm.go:121` “proof, err := authority.JudgeOperatorAction(ctx, ro, authority.OperatorJudgeInput{”
- `host/daemon/surface_operator_confirm.go:138` “wr, err := d.openConfirmationWriter()”
- `host/daemon/surface_operator_confirm.go:144` “now = d.approveNow()”
- `host/daemon/surface_operator_confirm.go:145` “row, err = wr.ConfirmOperatorAction(ctx, store.OperatorCAS{ID: id, Digest: digest, Generation: row.Generation}, artifact, proof, now)”
- `host/daemon/surface_operator_confirm.go:158` “func operatorConfirmExpired(w http.ResponseWriter) {”
- `host/daemon/surface_operator_read.go:225` “card.Ceremony, err = operatorCeremony(ctx, ro, row, status.Href+"/confirm")”
- `host/daemon/surface_confirm.go:72` “func (d *Daemon) openConfirmationWriter() (*store.Credentials, error) {”
- `host/daemon/surface_confirm.go:73` “return store.OpenCredentials(d.credentialsPath)”
- `host/daemon/surface_decide_key.go:23` “func isApproverRace(err error) bool {”
- `host/daemon/surface_decide_key.go:30` “func isCounterRefusal(err error) bool {”
- `host/daemon/surface_operator_test.go:62` “f.server = httptest.NewServer(f.handler)”
- `host/daemon/surface_operator_test.go:117` “func (f *operatorHTTP) do(method, path string, body []byte, edit func(*http.Request)) *httptest.ResponseRecorder {”
- `host/daemon/surface_operator_test.go:160` “out.db, out.world = fileHash(f.d.credentialsPath), fileHash(f.d.cfg.DBPath)”
- `host/daemon/surface_operator_confirm_test.go:122` “if lockCheck.Load() && f.d.humanMu.TryLock() {”
- `host/daemon/surface_operator_confirm_test.go:145` “passkey := approveBody(d, key.Assert(opOrigin, "localhost", challenge, 2))”
- `host/daemon/surface_operator_confirm_test.go:169` “f.sub("Transport", func(t *testing.T) {”
- `host/daemon/surface_operator_confirm_test.go:229` “f.sub("Proof", func(t *testing.T) {”
- `host/daemon/surface_operator_confirm_test.go:322` “f.sub("UnsupportedKinds", func(t *testing.T) {”
- `host/daemon/surface_operator_confirm_test.go:438` “f.confirmSQL("UPDATE approvers SET enrolled_at='unreadable' WHERE name='fixture-passkey'")”
- `host/daemon/surface_operator_confirm_test.go:445` “f.confirmSQL(`CREATE TRIGGER interrupt_confirm BEFORE UPDATE OF approved_by ON operator_actions”
- `host/daemon/surface_operator_confirm_test.go:494` “f.sub("ConcurrentReplay", func(t *testing.T) {”
- `host/daemon/surface_operator_confirm_test.go:550` “f.sub("SSHSIG", func(t *testing.T) {”
- `host/daemon/surface_operator_browser_test.go:23` “!bytes.Contains(html, []byte("<style>"+string(surfacepage.OperatorStyle)+"</style>")) {”
- `host/daemon/surface_operator_finish_test.go:46` “catalogue[store.OperatorFinishCatalogueKey] = opJSON(map[string]store.OperatorFinishReview{"ep": manifest})”
- `host/daemon/surface_operator_finish_test.go:62` “f.h.Readiness = "both"”
- `host/daemon/surface_operator_finish_test.go:126` “f.enrolPasskey("finish-key", key, opOrigin)”
- `host/daemon/surface_operator_finish_test.go:174` “key.Assert(opOrigin, "localhost", sha256.Sum256(opMessage(t, [32]byte(row.Digest), [32]byte(row.Challenge), row.ExpiresAt)), 2))”
- `host/daemon/surface_approve_rig_test.go:71` “func (a approvalRig) putRequest(id, ep string, created int64) store.MintRequestRow {”
- `host/daemon/surface_approve_rig_test.go:107` “store.PasskeyRow{Name: name, RPID: rp, Origin: origin, CredentialID: pk.CredentialID(), AAGUID: make([]byte, 16), Alg: k.Alg, SignCount: 1})”
- `host/daemon/surface_approve_post_test.go:40` “h, err := approval.MessageHash([32]byte(d), [32]byte(c), row.ExpiresAt)”
- `host/daemon/surface_approve_post_test.go:48` “func approveBody(digest string, assertion []byte) []byte {”
- `host/daemon/surface_allowances.go:93` “delete(s.items, challengeHex)”
- `host/daemon/surface_allowances.go:446` “digest, err := approval.AllowanceDigest(al)”
- `host/daemon/surface_allowances.go:503` “prep, ok := d.allowanceChallenges.take(now, body.Challenge)”
- `host/daemon/surface_allowances.go:517` “syntheticRow := store.MintRequestRow{”
- `host/daemon/surface_allowances.go:526` “signed, err := authority.JudgeAssertion(ctx, ro, syntheticRow, []byte(body.WebAuthn), now)”
- `host/daemon/surface_allowances.go:533` “writeApprovalRefusal(w, http.StatusUnprocessableEntity, "NotApproved", "passkey assertion does not approve allowance: "+err.Error())”
- `host/daemon/surface_allowances.go:549` “err = wr.GrantAllowance(ctx, store.StandingAllowanceRow{”
- `host/daemon/surface_allowances_test.go:60` “prepRec := postAllowances([]byte(`{"v":1,"action":"prepare","preset":"demo-preset","max_per_day":5,"valid_days":7}`))”
- `host/daemon/surface_allowances_test.go:86` “assertion := assertionFor(t, apPasskey, syntheticRow, 2)”
- `host/daemon/surface_approve_post_guard_test.go:168` “if want := map[string]string{"ensureCredentialsStore": "UpgradeCredentials", "handleSurfaceApprove": "OpenCredentials", "keyArm": "OpenCredentials", "openAllowanceWriter": "OpenCredentials", "openConfirmationWriter": "OpenCredentials", "withCredentialsWriter": "OpenCredentials"}; !reflect.DeepEqual(sites, want) || readOnly < 5 {”
- `host/daemon/surface_approve_post_guard_test.go:169` “t.Fatalf("writer sites %v (read-only opens %d), want exactly %v and at least 5 read-only opens", sites, readOnly, want)”
- `host/daemon/route_table_test.go:53` “t.Fatalf("frozen routes: mux=%v sketch=%v; want identical sixteen pairs", mux, sketch)”
- `host/daemon/surface_approve_test.go:33` “t.Errorf("%s is not behind approvalRoute", m[1])”
- `host/daemon/surface_approve_test.go:39` “t.Fatalf("approval routes %v, want %v", got, want)”
- `host/daemon/surface_confirm_read_test.go:86` “t.Errorf("%s is not behind approvalRoute", m[1])”
- `host/daemon/surface_confirm_read_test.go:92` “t.Fatalf("confirmation routes %v, want %v", got, want)”
- `host/store/credentials.go:63` “const credentialsSchemaVersion = 14”
- `host/store/context_roots_test.go:207` “t.Errorf("%s|%s: Background must directly feed WithTimeout/WithDeadline", rel, owner)”
- `host/store/context_roots_test.go:216` “case "Background", "TODO", "WithoutCancel":”
- `host/store/context_roots_test.go:252` “t.Fatalf("production context roots changed: got %v; want %v", got, contextRootPins)”
- `host/store/onboarding_actions.go:33` “if err := requireDeadline(ctx); err != nil {”
- `host/store/onboarding_actions.go:54` “func (c *Credentials) ReadOnboardingAction(ctx context.Context, id string, now int64) (OnboardingActionRow, error) {”
- `host/store/onboarding_actions.go:60` “row.State, row.TerminalAt = "expired", sql.NullInt64{Int64: row.ExpiresAt, Valid: true}”
- `host/store/context_read_test.go:369` “`\.(GetObject|GetWorld|GetLogEntry|GetRegistryHead|SelectedHead|ReadObject|GetVerifyResult)\(\s*context\.(?:Background|TODO)\(\)`)”
- `host/store/context_read_test.go:377` “func TestNoNewDeadlineFreeStoreReads(t *testing.T) {”
- `host/store/context_read_test.go:443` “t.Errorf("%s has %d deadline-free store read(s) and is pinned at 0: a new "+”
- `host/store/onboarding_queue.go:24` “return (state == "draft" || state == "requested" || state == "confirmed") && expires <= now”
- `host/store/onboarding_freeze.go:33` “if a.Artifact != tag {”
- `host/store/onboarding_freeze.go:62` “func (c *Credentials) FreezeOnboardingDraft(ctx context.Context, id string, generation int64, inputDigest [32]byte, raw, file []byte, challenge [32]byte, now int64) (OnboardingActionRow, error) {”
- `host/store/onboarding_freeze.go:112` “SET state = 'requested', envelope = ?, digest = ?, challenge = ?, artifact = ?, generation = generation + 1”
- `host/store/onboarding_confirm.go:9` “func confirmOnboardingCAS(ctx context.Context, tx *sql.Tx, cas OnboardingActionRow, raw []byte, by string, now int64) error {”
- `host/store/onboarding_confirm.go:41` “func (c *Credentials) ConfirmOnboarding(ctx context.Context, cas OperatorCAS, assertion []byte, now int64) (OnboardingActionRow, error) {”
- `host/store/onboarding_confirm.go:51` “if !bytes.Equal(row.Digest.V, cas.Digest[:]) {”
- `host/store/onboarding_confirm.go:55` “if !bytes.Equal(row.Assertion.V, assertion) {”
- `host/store/onboarding_confirm.go:61` “return row, nil”
- `host/store/onboarding_confirm.go:72` “if row.Generation != cas.Generation {”
- `host/store/onboarding_confirm.go:79` “proof, err := verifyOnboarding(ctx, tx, row, raw, now)”
- `host/store/onboarding_confirm.go:83` “by, err := consumeOnboarding(ctx, tx, proof, row, raw, now)”
- `host/store/onboarding_confirm.go:87` “if err := confirmOnboardingCAS(ctx, tx, row, raw, by, now); err != nil {”
- `host/store/onboarding_confirm.go:94` “return row, tx.Commit()”
- `host/store/onboarding_proof.go:16` “if len(raw) > approval.MaxPasskeyResponseBytes {”
- `host/store/onboarding_proof.go:78` “a, err := decodeOnboardingFreeze(row.Envelope.V, row.Artifact.V)”
- `host/store/onboarding_proof.go:82` “if err := matchOnboardingFreeze(a, row, false); err != nil {”
- `host/store/onboarding_proof.go:107` “if err := usePasskey(ctx, tx, ap.Name, useKey); err != nil {”
- `host/store/onboarding_claim.go:20` “func (c *Credentials) ClaimOnboarding(ctx context.Context, cas OperatorCAS, runner OperatorOwner, now int64) error {”
- `host/store/onboarding_claim_test.go:291` “func (k confirmCase) tally(t *testing.T) {”
- `host/store/onboarding_claim_test.go:302` “func (k confirmCase) events(t *testing.T) (n [5]int) {”
- `host/store/onboarding_confirm_test.go:314` “func TestOnboardingConfirmation(t *testing.T) {”
- `host/authority/judge_verb.go:45` “a, p, ok, err := ro.PasskeyByCredentialID(ctx, resp.RawID)”
- `host/authority/judge_verb.go:47` “return approval.Approver{}, &JudgeError{Step: JudgeStepStore, Err: err}”
- `host/authority/judge_verb.go:50` “return approval.Approver{}, &JudgeError{Step: JudgeStepUnknownKey, RawID: resp.RawID, Err: ErrNotEnrolled}”
- `host/authority/judge_onboarding.go:21` “func JudgeOnboardingAction(ctx context.Context, ro *store.Credentials, row store.OnboardingActionRow, raw []byte, now int64) (*approval.SignedOnboardingAction, error) {”
- `host/authority/judge_onboarding.go:37` “s, err := approval.ConfirmOnboardingAction(approval.OnboardingConfirmInput{Action: action,”
- `host/authority/judge_onboarding.go:42` “Consumed:     row.State != "requested",”
- `host/authority/judge_onboarding.go:59` “func RecheckOnboardingAction(ctx context.Context, ro *store.Credentials, a approval.OnboardingAction, challenge [32]byte,”
- `host/authority/judge_onboarding_test.go:53` “a.Preset = &approval.OnboardingPresetIntent{Checkout: a.Checkout, Name: "demo", Base: "main", BaseOID: strings.Repeat("f", 40),”
- `host/authority/judge_onboarding_test.go:95` “func obAssert(t *testing.T, row store.OnboardingActionRow, pk *approvaltest.Passkey, hash func(d, c [32]byte, e int64) ([32]byte, error), count uint32) []byte {”
- `host/approval/onboarding_action.go:337` “if c, err := CanonicalOnboardingAction(a); err != nil || !bytes.Equal(c, b) {”
- `host/approval/onboarding_action.go:340` “return a, a.Validate()”
- `host/approval/onboarding_signed.go:103` “h, hErr := OnboardingActionMessageHash(d, in.Challenge, in.Expiry)”
- `host/approval/onboarding_signed.go:104` “ad, err := assertionSteps(in.Artifact, in.Approver, h, hErr)”
- `host/approval/onboarding_signed.go:109` “case confirm && (ad.SignCount != 0 || p.SignCount != 0) && ad.SignCount <= p.SignCount: // W15”
- `host/approval/operator_signed.go:121` “ad, err := assertionSteps(artifact, ap, h, hErr) // W1-W14”
- `host/approval/operator_action.go:239` “func DecodeOperatorObject(b []byte, dst any, keys ...string) error {”
- `host/approval/operator_action.go:280` “if seen[k] { // D5”
- `host/approval/passkey_assert.go:79` “if hErr != nil || cd.Challenge != b64Challenge(h[:]) { // W6”
- `host/approval/passkey_assert.go:82` “if cd.Origin != p.Origin { // W7”
- `host/approval/passkey_assert.go:92` “if ad.RPIDHash != sha256.Sum256([]byte(p.RPID)) { // W10”
- `host/approval/passkey_assert.go:98` “if !ad.UV { // W12”
- `host/approval/passkey_assert.go:105` “if err := p.Key.verify(append(bytes.Clone(resp.AuthenticatorData), cdh[:]...), resp.Signature); err != nil { // W14”
- `host/approval/passkey_json.go:15` “const MaxPasskeyResponseBytes = 16 << 10”
- `host/surfacepage/approve_model.go:27` “const MaxApproveBodyBytes = 20 << 10”
- `host/surfacepage/approve_model.go:217` “func ParseApproveBody(b []byte) (ApproveBody, error) {”
- `host/surfacepage/approve_model.go:242` “case !lowerHex64(body.Digest):”
- `host/surfacepage/approve_model.go:251` “return ok && hex.EncodeToString(b[:]) == s”
- `host/broker/registry_publish_test.go:1124` “if sel.Sel.Name != "Command" && sel.Sel.Name != "CommandContext" {”
- `host/broker/registry_publish_test.go:1245` “t.Fatalf("AC10(a): %d files carry subprocess sites %v but %d have drivers; "+”
- `host/lawratchet/lawratchet_test.go:50` “t.Error(p)”
- `design_docs/semantic-laws.json:66` “"host/store/onboarding_*.go"”
- `docs/QUICKSTART.md:58` “Before upgrading to a binary with credentials schema 14, stop all credentials writers”
- `docs/QUICKSTART.md:63` “pre-upgrade backup before starting it. Writes made after the backup will be lost.”
- `host/store/onboarding_schema.sql:5` “kind TEXT NOT NULL CHECK (kind IN ('profile-propose','preset-create')),”
- `host/store/onboarding_schema.sql:17` “expires_at INTEGER NOT NULL CHECK (typeof(expires_at) = 'integer' AND expires_at = created_at + 600),”
- `host/store/onboarding_schema.sql:19` “state TEXT NOT NULL CHECK (state IN ('draft','requested','confirmed','claimed','running',”
- `host/store/onboarding_schema.sql:35` “CHECK (state <> 'draft' OR envelope IS NULL),”
- `design_docs/planned/w-ui-profile-propose-and-presets-s2c-sprint-plan.md:301` “map(if startswith("Test") then . else "TestOnboardingProof/"+. end) | select(length>67)' "$j")”
- `design_docs/planned/w-ui-profile-propose-and-presets-s2d-sprint-plan.md:29` “| S2d1 | Profile draft decoder + E19(b) rider (**trialled**) | 76/100 | 80/120 | 200 | 200 | 200 | 214 |”
- `design_docs/planned/w-ui-profile-propose-and-presets-s2d-sprint-plan.md:30` “| S2d2 | Preset draft input, status projection, refusal map | 82/89 | 86/107 | 193 | 393 | 393 | 235 |”
- `design_docs/planned/w-ui-profile-propose-and-presets-s2d-sprint-plan.md:31` “| S2d3 | Family wrapper, POST write, production-off switch | 90/78 | 95/94 | 189 | 582 | 582 | 248 |”
- `design_docs/planned/w-ui-profile-propose-and-presets-s2d-sprint-plan.md:32` “| S2d4 | Family, path and body over HTTP; O04 request transport | 0/97 | 0/116 | 116 | 698 | 698 | 183 |”
- `design_docs/planned/w-ui-profile-propose-and-presets-s2d-sprint-plan.md:33` “| S2d′ · S2d5 | V4 header and body guards on the onboarding POST | 0/96 | 0/115 | 115 | 813 | 115 | 182 |”
- `design_docs/planned/w-ui-profile-propose-and-presets-s2d-sprint-plan.md:34` “| S2d′ · S2d6 | Card and status GETs; O02 verbs still work | 62/91 | 65/109 | 174 | 987 | 289 | 240 |”
- `/Users/voightkampff/.ailang/state/world-iter578/run-scratch/outside-s2.sh:67` “host/authority/judge_onboarding.go host/authority/judge_onboarding_test.go host/daemon/surface_onboarding_actions.go”
- `/Users/voightkampff/.ailang/state/world-iter578/run-scratch/outside-s2.sh:68` “host/daemon/surface_onboarding_actions_test.go host/store/onboarding_schema.go host/store/onboarding_schema_test.go host/store/onboarding_transition_drift_”
- `/Users/voightkampff/.ailang/state/world-iter578/run-scratch/outside-s2.sh:100` “named-s2a8|named-s2b*|named-s2c*|named-s2d*) fams="$fams intent decode confirm crosskind binding recheck silent" ;;”
- `/Users/voightkampff/.ailang/state/world-iter578/run-scratch/outside-s2.sh:412` “named-s2d1|named-s2d2a|named-s2d2b|named-s2d3a|named-s2d3b|named-s2d4|named-s2d5|named-s2d6a|named-s2d6b)”
- `/Users/voightkampff/.ailang/state/world-iter578/run-scratch/outside-s2.sh:440` “gate "$L-daemon" 900 ./host/daemon TestOnboardingRequest”
- `/Users/voightkampff/.ailang/state/world-iter578/run-scratch/outside-s2.sh:447` “DH_BASE=fdf35317cf2fbfc4f60d197bd4f3f94eefe4f830  # iter 574: the S2d plan base, as the executor fence; BASE_SHA moved past S2d3a”
- `/Users/voightkampff/.ailang/state/world-iter578/run-scratch/outside-s2.sh:455` “v4-daemon) gate "$leg" 900 ./host/daemon TestOperatorCardAssets TestOperatorFinishLinkedCard TestOperatorFinishCardRejectsForeignPRLink TestOperatorConfirm”
- `/Users/voightkampff/.ailang/state/world-iter578/run-scratch/outside-s2.sh:711` “race) ( cd "$TREE" && python3 "$S/bounded.py" 1200 go test -race -count=1 -timeout 1150s -v -run '^TestOnboarding' ./host/store ) > "$RUN/$leg.log" 2>&1”
- `/Users/voightkampff/.ailang/state/world-iter578/run-scratch/outside-s2.sh:725` “build-pair) ( # E1(d): each onboarding API declared exactly once; declarations renamed to private probe names must still build daemon+worldd; an injected u”
- `/Users/voightkampff/.ailang/state/world-iter578/run-scratch/outside-s2.sh:729` “for api in ReadOnboardingAction RequestOnboardingDraft FreezeOnboardingDraft ConfirmOnboarding ClaimOnboarding CancelOnboarding; do”
- `/Users/voightkampff/.ailang/state/world-iter578/run-scratch/outside-s2.sh:740` “echo "renamed allowed ro. read calls in surface_onboarding_actions.go=$nrenr (want exactly 1 from S2d6a)"; [ "$nrenr" -eq 1 ] || exit 3  # iter 577”
- `/Users/voightkampff/.ailang/state/world-iter578/run-scratch/outside-s2.sh:761` “grep -rl "$japi" "$P/host/authority" --include='*.go' | grep -v _test.go | while read -r f; do perl -pi -e "s/\\b$japi\\b/zzProbe$japi/g" "$f"; done”
- `/Users/voightkampff/.ailang/state/world-iter578/run-scratch/outside-s2.sh:769` “grep -q "^func zzProbe$japi(" "$P"/host/authority/judge_onboarding.go 2>/dev/null || continue”
- `/Users/voightkampff/.ailang/state/world-iter578/run-scratch/outside-s2.sh:853` “ALLOWRX='^\./host/daemon/surface_onboarding_actions\.go:[0-9]+:.*(wr\.RequestOnboardingDraft|ro\.ReadOnboardingAction)\('  # iter 577: + the one ro.ReadOnb”
- `/Users/voightkampff/.ailang/state/world-iter578/run-scratch/outside-s2.sh:874` “echo "allowed ro.ReadOnboardingAction( calls in host/daemon/surface_onboarding_actions.go=$nread (want exactly 1 from S2d6a)"”
- `/Users/voightkampff/.ailang/state/world-iter578/run-scratch/outside-s2.sh:939` “juse=$(printf '%s\n' "$files" | xargs grep -nE "$JRX" 2>/dev/null | grep -vE "^\./host/authority/judge_onboarding\.go:[0-9]+:func $japi\(" | grep -vE '^[^:”
- `/Users/voightkampff/.ailang/state/world-iter578/run-scratch/outside-s2.sh:974` “cuse=$(printf '%s\n' "$files" | xargs grep -nE "$CRX" 2>/dev/null | grep -vE '^\./host/store/onboarding_confirm\.go:[0-9]+:func \(c \*Credentials\) Confirm”
- `/Users/voightkampff/.ailang/state/world-iter578/run-scratch/outside-s2.sh:1065` “no-exec-site) ( cd "$TREE" && files=$(ls host/approval/onboarding_*.go host/store/onboarding_*.go host/authority/judge_onboarding.go host/daemon/surface_on”
- `/Users/voightkampff/.ailang/state/world-iter578/run-scratch/outside-s2.sh:1078` “n=$(cat $files | grep -cE 'JudgeAssertion|ApproveByAssertion|(^|[^A-Za-z])MessageHash\(|(^|[^A-Za-z])SignedMessage\(|allowanceChallenges|OperatorActionMess”
- `/Users/voightkampff/.ailang/state/world-iter578/run-scratch/outside-s2.sh:1079` “c=$(grep -c 'authority.JudgeAssertion' host/daemon/surface_allowances.go)”

### S2e1 reference trial

**PATCHED-RIG** · S2e1 measured **85** own changed lines (+14 production, +71 test, no deletions). All 11 planned mutations compiled and died on their intended children. The S2e1 table gives the measured lines. Reference only, executor writes independently.

Scratch `/Users/voightkampff/.ailang/state/world-iter579/plan-scratch`. Extract `git archive HEAD | tar -x -C "$S/T"` under pipefail. Only the scratch operator rig replaces NewServer and the client with an opOrigin URL, local port 7644 and a recorder calling Handler. See `rig.patch`. Exclude that file from `git diff --no-index --numstat "$WT/$f" "$S/T/$f"` for the two listed milestone files. `shasum -a 256 "$S/s2e1.patch"` gives `7a332edf2cdb92e2eddb59dd294f78d3a0384381f30150ec2b02d3c296fbc1f0`. No git writes.

- `go test -count=1 -timeout 120s -json -run '^TestOnboardingRequest$' ./host/daemon` on the patched base, candidate and restored tree. `verify.py` compares terminal events to the milestone names. PATCHED-RIG base 27 pass events for tests, missing exactly confirmBody, cardFields and cardReason. Candidate and restored 30 each, no skips. See `base.jsonl`, `green.jsonl`, `restored.jsonl` and `names.log`. This is a local name comparison. The external runner was read only.
- `go test -race -json -count=10 -timeout=120s -run '^TestOnboardingRequest$/^(confirmBody|cardReason|cardFields)$' ./host/daemon` · PATCHED-RIG ten passes per new child (`race.jsonl`).
- `go test -json -count=1 -timeout=120s -run '^TestProduction(ContextRoots|GoSurface)$' ./host/store` and the same flags for `'^Test(DaemonCredentialWriterSites|FrozenV1RouteTableMatchesMux|ApprovalRoutesRegistered|ConfirmRoutesRegistered)$' ./host/daemon` · PATCHED-RIG scratch controls 2 and 4 named passes. `roots.jsonl` records Background 70, TODO 0, WithoutCancel 7. See also `sites.jsonl`.
- `cd "$S/T" && python3 "$S/mutate.py"` runs `go test -c -o "$S/m.test" ./host/daemon` for each isolated edit, then the anchored child from host/daemon with a 90-second limit. `mutants.log` prints each applied diff, compiler result, exact child failure and restored hash and line count. `kills.json` maps IDs to lines. No original socket, full CI, runner or later-checkpoint measurement claimed.

- Additional PATCHED-RIG checks ran `go test -json -race -count=10 -timeout=120s -run '^TestOnboardingRequest$' ./host/daemon` and `go test -json -race -count=3 -timeout=120s -run '^TestOnboardingClaim$/^reconnect$' ./host/store`. Counting JSON pass events by nonempty Test gives 30 names with ten passes each and 10 names with three passes each, no fail or skip (`request-race.jsonl`, `reconnect-race.jsonl`).


## OPEN

No design decision blocks S2e1. Controller resolves lane, checks collisions, prepares the runner copy and verifies the unpatched socket gates and base controls before landing. Re-estimate before each route. N4 belongs to S3.


## Judge r1 and amendment E1 (controller, iteration 579)

The judge was Agent `sonnet` in its own slot (`judge-1`) at the plan commit `84720221`, outside any sandbox. It scored the plan **PASS 92**, 0 blocking (fidelity 23, premises 19, executability 22, budget 14, safety 14). Its report and logs are under `~/.ailang/state/world-iter579/judge-scratch/` (`REPORT-r1.md`, `mutants.log`).

- **Premises:** 197 quoted `path:line` citations re-measured at `7eaadcf2`, all matched. It also re-measured the `1aa6badc` stats (1,191 + 72, 22 files), the `daemon.go` numstat (4/1), the empty `096b2d21` numstat outside `design_docs/`, and the nine S2d merge ids.
- **Budget:** it re-ran the S2d-family cost command: 347 production and 905 test lines (1.0644×, 1.3691×). The eight stress values sum to 1,701; the halves are 606 (788 stressed) and 666 (913 stressed), both under 950; the largest per-checkpoint stress is 241.
- **Mutants on the real `httptest` server:** the planner's `s2e1.patch` applies cleanly to the base and `TestOnboardingRequest` passes with 30 tests. All 11 S2e1 mutants were killed on their named children at the plan's lines (B1, B2, B4, B5, B6 at 821; B3, B7 at 804; T5 at 865; T6 at 836; T7 at 843; T8 at 833), each with its applied diff printed. S2e2–S2e8 were judged by reading.

**Controller reproduction** (a fresh extract of `7eaadcf2` plus `s2e1.patch`, real server, `world-iter579/ctl-scratch/repro.sh`): the three new children are green; **T6** (the status anchor's `href` rewritten to `/x`, line 270) and **T8** (`{{.Status.Target}}` removed from `#onboarding-title`, line 265) each red `TestOnboardingRequest/cardFields` with the diff printed; the production file was restored by sha256 and the children were green again. The judge's note 4 was measured rather than accepted: World CI has no `unused`/lint gate (`grep -E 'go vet|golangci|staticcheck|unused'` over `.github/` and `scripts/verify_go.sh` = 0, control `go build` = 3), and `go vet ./host/daemon` is rc 0 on the trial tree.

**Amendment E1** (binding on S2e and S2e′):
- **(a) Arm-specific crossing mutants.** X1–X8 are one shared W6 edit, so each proves only its own child's arm. S2e7 and S2e8 add, per receiving route, one mutant that removes that route's own separation (its message-hash or judge selection), killed on the named crossing child; they count inside the existing budget or take the declared a/b split.
- **(b) The 409 arms get handler mutants.** S2e5 adds two: drop the first-use projected-expiry check (an expired requested row must give 409 Expired, not 422 or 200), and admit draft or cancelled as requested (must give 409 Conflict). J10 (422 for 409) stays.
- **(c) `cardReason` renders through the shipped path.** At S2e3, factor the card-building step the handler uses into one private helper (counted in S2e3's production lines) and rebind `cardReason` to it, so T5 tests the card the handler serves rather than a copy of its struct.
- **(d) `decodeOnboardingConfirm` unused between S2e1 and S2e3 is accepted** (measured above: no lint gate, vet clean).
- **(e) Runner edits are diffs, not prose.** Before S2e3 routes, the controller writes runner edits 2–4 into the S2e runner copy as diffs, each with a positive and a negative control, and re-runs the plan's G-override rc 1/0 claim there (the judge did not).
- **(f) B6's edit to `host/surfacepage/approve_model.go` is a scratch-only mutant.** S2e1's file list is unchanged; the executor restores that file byte-identical and says so.
- **(g) E10(c) and E10(d) carry:** credit a mutant only with its applied diff printed; name each re-measured CI red with its queue row.
## S2e1 result, judge r1 and amendment E2 (controller, iteration 580)

**Re-estimate.** At the measured S2d-family ratios (production 1.06×, tests 1.37×) the trial's 14/71 gave ≈ 112, under 225, so S2e1 ran whole. It landed at **126**. S2e stands at **126 of 950**.

**Base.** `58a4ad40`: the S2e plan merge `0b84e4d2` and the iteration-579 record, which is `design_docs/` only.

**Delivered in one run.** OpenAI `codex gpt-6.2-sol` ran through the codex lane recipe (resolver `recipe codex:gpt-6.2-sol declared:provider-pin`; probe rc 0). The run was rc 0 in 531 s and ended `STATUS: DONE`. It verified HTTP results on a copy carrying the planner's `rig.patch` (PATCHED-RIG). Commit `588e1444` changes 126 own lines, all additions.
- **`surface_onboarding_actions.go` +16.** `decodeOnboardingConfirm` closes the key set with `approval.DecodeOperatorObject(raw, &fields, "v", "digest", "webauthn")`, then calls `surfacepage.ParseApproveBody`. It then refuses an assertion that is empty, does not start with `{`, or is longer than `approval.MaxPasskeyResponseBytes` (16 << 10). Every refusal returns the zero body. Nothing calls it in production yet (E1(d)).
- **`surface_onboarding_actions_test.go` +110.**
  - **`confirmBody`:** 24 cases. Accepted: exact inner bytes with whitespace, an inner of exactly 16384 bytes, and `{}`. Refused, each with the zero body checked by `reflect.DeepEqual`: 16385 bytes, invalid UTF-8, NUL, trailing JSON, duplicate top-level and nested keys, an alias, an unknown key, a missing assertion, wrong type and version, short and uppercase digests, null/array/string/number assertions, `sshsig` alone and as `null` beside `webauthn`, and `dismiss` true and false. The limits are literals.
  - **`cardFields`:** for both draft kinds on fresh rigs, `#onboarding-title` equals kind and target, `#onboarding-state` equals the projection, the status anchor's `href` equals the drafted `statusHref`, and there is exactly one `<style>` equal to `surfacepage.OperatorStyle` with no external stylesheet. Evidence and row count are unchanged across the GET.
  - **`cardReason`:** the real `onboardingCard` template, fed an in-memory row with an invalid kind, renders `unavailable · invalid stored action identity`. All ten valid states, including projected expiry, have no reason.
- **Executor mutants (PATCHED-RIG):** B1–B7, T5–T8 and four of its own, 15/15 killed, none a compile error. B6 ran on a copy only; `host/surfacepage/approve_model.go` is untouched in the commit.

**Runner.** `world-iter580/run-scratch/outside-s2.sh`: plan runner edit 1. `BASE_SHA` → `58a4ad40`, `named-s2e1` = `named-s2d6b` + `confirmBody cardFields cardReason`, and `families()` covers `named-s2e*`. Runner edits 2–4 are due before S2e3 (E1(e)). **Base negative control** at `58a4ad40`: `named-s2e1` rc 3 naming exactly the three new children; `named-s2d6b`, `no-onboarding-caller` and `build-pair` green.

**Controller fences (outside any sandbox, at `588e1444`).** Executor fence 14/14 rc 0, including `onboarding_gate TestOnboardingRequest` true and the `-race -count=10` line. Commit fence 42/42 leg `.rc` files 0, including `named-s2e1-daemon` (REQUEST-FAMILIES 29), whole `daemon`, `race`, `build-pair` and `all` (521 s). PR #1138 CI on `588e1444`: 4/4 green at attempt 1.

**Judge r1 (Agent `sonnet`, slot `judge-1` at `588e1444`, real `httptest` server): PASS 91, 0 blocking** (fidelity 23, gates 20, mutation 22, scope 15, safety 11). Every gate re-run; `TestOnboardingRequest` 30 passes; race ×10 ok. 24 mutants, all compiled: B1–B7 and T5–T8 killed on their children; own mutants O1, O2, O4, O6, O7, O10, O11, O12 and O13b killed; O3 (decoders swapped), O5 (`ParseApproveBody` error returns its body), O8 (`len == 0` guard dropped) and O9 (whitespace-tolerant object check) survived. Each survivor was shown equivalent with a 20-input probe whose output matched the base. Its O13 was inert (the store refused the write) and was replaced by O13b (a GET that inserts a row: killed). **Controller reproduction** on a fresh extract, real server: **T6** reds `cardFields` at `:869` and **B3** reds `confirmBody` at `:842`. The file was restored by sha256 and both children were green again.

**Amendment E2** (binding on S2e2–S2e8):
- **(a) Outer whitespace.** `decodeOnboardingConfirm` accepts whitespace around the outer object, because `ParseApproveBody`'s decoder does. S2e3 or S2e4 states the confirm route's answer and pins it with one HTTP case.
- **(b) Decoder order is not observable.** Plan decision 2 closes the key set before `ParseApproveBody`. The judge's O3 shows the swapped order refuses the same inputs (both return the zero body on error). The order stays for readability, and no witness is owed.
- **(c) The 16 KiB limit is shared.** Production uses `approval.MaxPasskeyResponseBytes`, which the CLI readers and `host/store/onboarding_proof.go` also use. The test's literal 16384/16385 pin it (O6 and O7 killed), so a change there reds `confirmBody`. Accepted.
- **(d) `cardFields` checks wiring, not the projection.** Its state expectation calls `onboardingStatusFor`, the function the handler calls. The `projection` and `status` children pin the projection itself. E1(c) still binds at S2e3.
- **(e) Kill coordinates.** The plan's lines were estimates. The measured lines are `confirmBody` `:839` (refusals) and `:842` (acceptances); `cardFields` `:865` (title and state), `:869` (href), `:873` (style) and `:876` (evidence); `cardReason` `:892` (reason) and `:903` (valid states).
## S2e2 result, judge r1 and amendment E3 (controller, iteration 581)

**Re-estimate.** S2e2 is test-only: the plan's raw 131 at the measured S2d-family test ratio (1.37×) gave ≈ 180, under 225, so it ran whole. It landed at **225** (+223/−2), the per-run ceiling exactly and under the 250 hard cap. S2e stands at **351 of 950**.

**Base.** `388d71d3`: S2e1's merge `090b8c8b` and the iteration-580 record, which is `design_docs/` only.

**Delivered in one run.** OpenAI `codex gpt-6.2-sol` ran through the codex lane recipe (resolver `recipe codex:gpt-6.2-sol declared:provider-pin`; probe rc 0). The run was rc 0 in 667 s and ended `STATUS: DONE`. It verified HTTP results on a copy carrying the planner's `rig.patch` (PATCHED-RIG). Commit `6aed04c5` changes only `host/daemon/surface_onboarding_actions_test.go`; no production line.
- **`newOnboardingHTTPDirs`** returns the destination directory paths beside the IDs; `newOnboardingHTTP` wraps it with its old signature, so every existing caller is unchanged (the two deleted lines).
- **`newFrozenOnboarding(t, kind)`** drafts the kind from its real draft body over HTTP, checks the `draft` status GET (state, kind, target, links) and the row's store, basename, input and destination `DestDev`/`DestIno` against the rig's directory, then freezes a disposable review in the test writer with `FreezeOnboardingDraft` (row generation and input digest, `CanonicalOnboardingAction` envelope with a fake service identity and health facts, an LF-terminated file containing `</pre><i>y</i>`, a review containing `<script>`, challenge `sha256(id)`, clock `apT0`). It checks the requested row's digest against SHA-256 of the envelope, signs with `apPasskey` at count 2 over `OnboardingActionMessageHash` of the row's digest, challenge and expiry, keeps the raw WebAuthn member after wrapping, and checks `decodeOnboardingConfirm` accepts the proof body byte-for-byte. It returns the rig, paths, row, action, digest, file, assertion and body.
- **`(frozenOnboarding).evidence`** reads operator evidence, eight table counts (`onboarding_actions`, `onboarding_effects`, `approvers`, `webauthn_credentials`, `standing_allowances`, `allowance_draws`, `mint_requests`, `verb_requests`), the row at the pinned clock, `sign_count` and `last_used_at`, and a sorted walk of each destination directory with file sha256. All reads are `mode=ro`.
- **`confirmFixture`:** for both kinds, `authority.JudgeOnboardingAction` on `store.OpenCredentialsReadOnly` accepts the assertion: signer `webauthn:fixture-passkey`, `apPasskey`'s credential id, count 2. The stored count stays 1, `last_used_at` NULL, evidence unchanged.
- **`confirmReview`:** for both kinds, the requested status JSON equals an independent `onboardingStatus` literal byte-for-byte; the card carries the title, state, escaped checkout, escaped review, escaped file with its final LF and both links; it carries no digest or challenge (hex or base64url), no credential id and no assertion field names; evidence is unchanged across both GETs.
- **Executor mutants (PATCHED-RIG):** F1–F5 and six of its own, 11/11 killed, none a compile error; production files restored byte-identical in the copy.

**Runner.** `world-iter581/run-scratch/outside-s2.sh` (copied from `world-iter580/run-scratch/`, edit script `edit581.py`): `BASE_SHA` → `388d71d3`, `named-s2e2` = `named-s2e1` + `confirmFixture confirmReview`. S2e2 adds no store call, so `no-onboarding-caller` and `build-pair` are unchanged. **Base negative control** at `388d71d3`: `named-s2e2` rc 3 naming exactly `confirmFixture` and `confirmReview` (REQUEST-FAMILIES 31); `named-s2e1`, `no-onboarding-caller` and `build-pair` green. **Executor-fence baseline** at the base: 14 lines, all green except `onboarding_gate TestOnboardingRequest` (`false`).

**Controller fences (outside any sandbox, at `6aed04c5`).** Executor fence 14/14 rc 0, including `onboarding_gate TestOnboardingRequest` true and the `-race -count=10` line. Commit fence (`named-s2e2` + Gc + U): **43 of 43** leg `.rc` files 0 on the first pass, including `named-s2e2-daemon` (REQUEST-FAMILIES 31, 32 passes), whole `daemon` (410 s) and `cmdworldd` (399 s), `race`, `build-pair`, `no-onboarding-caller` and `all` (504 s).

**Judge r1 (Agent `sonnet`, slot `judge-1` at `6aed04c5`, real `httptest` server): PASS 93, 0 blocking** (fidelity 23, gates 20, mutation 22, scope 15, safety 13). Every gate re-run; `TestOnboardingRequest` 32 passes (root + 31 children); race ×10 ok; `TestOnboardingJudge` green. F1–F5 killed (`confirmFixture` `:929`, `:933`; `confirmReview` `:965`, `:965`, `:949`). Its own mutants, each with a logged write proof where the mutant writes: GET-side writes to `sign_count`, `last_used_at`, the row's generation or a destination file are caught at `:942` (inside the fixture's draft-status check; `t.Helper` reports it at `confirmReview`'s fixture call), `:952` (requested status) or `:976` (card); a frozen artifact without LF or a wrong digest at `:920`; card regressions (target, checkout, unescaped review, extra digest) at `:965`; challenge or digest leaked into the card's CSS at `:972`; `ExpiresAt` + 1 at `:949`; wrong status href or target at `:942`/`:920`. **Survivors:** O5 (the store freezes a challenge with its first byte flipped; `confirmFixture` still passes because the fixture checks only the challenge's length and the signer reads the row) and O15 (a deliberate compound showing the directory walk is the only detector of a destination write). Non-blocking notes: the raw review and file in the card secret scan can never match an escaped page, so they add nothing.

**Controller reproduction** (fresh extract of `6aed04c5`, real server, `world-iter581/ctl-scratch/repro.sh`): O5 applied to `host/store/onboarding_freeze.go` leaves `confirmFixture` green; adding `!bytes.Equal(row.Challenge.V, challenge[:])` in place of the length check reds it at `:920`, and the same check alone on the unmutated store is green. **F1** reds `confirmFixture` at `:929`; **F3** (`card.Review = a.Review[:0]`) reds `confirmReview` at `:965`. All three files restored by sha256 and both children green again.

**Amendment E3** (binding on S2e3–S2e8):
- **(a) The fixture compares the stored challenge.** S2e3, which edits this test file, replaces the length check in `newFrozenOnboarding`'s frozen-row comparison with `!bytes.Equal(row.Challenge.V, challenge[:])` (O5's kill, measured above). Counted in S2e3's test lines.
- **(b) The directory walk is load-bearing.** It is the only detector of a destination-directory write (O15). Later checkpoints keep it in every evidence comparison around a refusal or retry.
- **(c) Raw review and file in the card secret list are inert** (they are escaped on the page). They may stay; they are not counted as a witness.
- **(d) Kill coordinates.** The plan's lines were estimates. Measured on the real server: `confirmFixture` `:920` (its `newFrozenOnboarding` call; the helper's own checks report there through `t.Helper`), `:929` (judge accepts), `:933` (signer, id, count); `confirmReview` `:942` (its fixture call), `:949` (status JSON), `:952` (evidence after the status GET), `:965` (card fragments), `:972` (proof material), `:976` (evidence after the card GET).

## S2e3a result, judge r1 and amendment E4 (controller, iteration 582)

**Re-estimate and declared split.** S2e3 was planned at 197 raw lines. At the measured S2e ratios that came to about 232, over the 225 per-run ceiling. So the controller ran the milestone's `pre_declared_split` half a, **S2e3a**: the confirm route with `confirmOff` and `confirmOK`. `confirmFlow` and mutants P5, P6 and P8 move to **S2e3b**. S2e3a landed at **225** (production +137/−9, test +72/−7). That is the per-run ceiling exactly, under the 250 hard cap, and S2e now stands at **576 of 950**.

**Base.** `6db17ff0`: S2e2's record plus two attended non-mission merges. `debe57a3` (#1142, Row 297 W3-4 assistant workbench) adds two lines to `host/daemon/daemon.go`: the `assistantRunner` field and the `POST /surface/apps/assistant/run` route. `6db17ff0` (#1145) is the ui-polish episode.

**Delivered in one run.** OpenAI `codex gpt-6.2-sol` ran through the codex lane recipe (resolver `recipe codex:gpt-6.2-sol declared:provider-pin`, probe rc 0). The run ended rc 0 after 788 s and 143,509 tokens with `STATUS: DONE`, verified on a copy carrying `rig.patch` (PATCHED-RIG). The controller committed `7e0e6b98`, which changes exactly the two planned files.
- **Route.** The exact `confirm` suffix arm sits after the bad-ID arm and before the unknown-suffix arm. POST enters `handleOnboardingConfirm`; any other method gets 405 "use POST to confirm an onboarding action". The generic 405 text is kept elsewhere.
- **Handler (decisions 1–5, V4 pattern).** The handler runs these steps in order:
  1. Reads the body with `readOperatorPOST` at `MaxApproveBodyBytes` and decodes it with `decodeOnboardingConfirm`. Outer whitespace is accepted (E2(a)).
  2. Answers 503 OnboardingDisabled when `len(d.onboardingDirs)==0`, before `humanMu`, any lookup and any writer.
  3. Takes `humanMu` and `context.WithTimeout(r.Context(), d.commitBudget)`, then `ReadOnboardingAction`.
  4. Binds the stored kind to an enabled directory: a missing directory is 503, a `Dev`/`Ino` mismatch is 409.
  5. Runs the first-use state, expiry, envelope, digest, artifact and store binding checks, then `JudgeOnboardingAction` on first use (`JudgeStepStore` via `onboardingError`, any other failure a 422).
  6. Opens the writer with `openConfirmationWriter`, re-samples `now`, and calls `ConfirmOnboarding` with the CAS from the read row.
  7. Maps errors per decision 5. On success it answers 200 with `onboardingStatusFor` of the RETURNED row.

  Nothing assigns `onboardingDirs` in production.
- **E1(c):** `onboardingCardFor` is the one card builder, used by both the GET and `cardReason`. **E3(a)** is applied: the fixture compares the stored challenge with `bytes.Equal`.
- **Tests.**
  - `family`: adds bad ID + `/confirm` and bad ID + `/x` (400), GET confirm 405 with its text, and POST confirm with the old draft body (400). The `/x` 404 is kept.
  - `confirmOff`: the nil map answers 503 on a valid unknown ID while a `store.OpenCredentials` writer is held. A frozen preset with the map nil, or with only profile enabled, answers 503. `Ino`+1 and `Dev`+1 each answer 409. Evidence, including the directory walk, is unchanged.
  - `confirmOK`: a whitespace-wrapped proof body gets 200 with an exact literal projection and the confirmed state. `sign_count` goes 1 → 2, the clock reads exactly `apT0+2`, the store hash changes and other evidence is unchanged.
- **Executor mutants (PATCHED-RIG):** P1, P2, P3, P3d, P4, P7, P9 and P10, four of its own (O1–O4) and four census controls (C1–C4). All 16 were killed, with no compile errors.

**Runner.** `world-iter582/run-scratch/outside-s2.sh` was copied from `world-iter581` and edited by `edit582.py` (diff `runner-582.diff`).
- **Base and names.** `BASE_SHA` → `6db17ff0`. `named-s2e3a` = `named-s2e2` + `confirmOff confirmOK`, and `named-s2e3b` adds `confirmFlow`.
- **race.** Now also runs the daemon leg (`-race -count=10`, root plus each child in `RACE_DAEMON_CHILDREN`, 10 passes each, no DATA RACE).
- **build-pair.** Overlays the daemon file. It wants two reads, one confirm and one judge call, all exported `ZzProbe` renames, and zero `RecheckOnboardingAction` references in the daemon.
- **no-onboarding-caller.** Allows exactly one `wr.ConfirmOnboarding` and one `authority.JudgeOnboardingAction`, both inside `handleOnboardingConfirm`, plus two reads. Its in-place duplicate controls must red.
- **Other legs.** The `no-mint-judge` control moved to `surface_approve.go`. `daemon-hunk` was re-anchored over `debe57a3`'s two lines: the reference is the 2/0 delta and the candidate 4/1.

**Base negative controls** at `6db17ff0`:
- `named-s2e3a` rc 3 names exactly `confirmOff` and `confirmOK` (REQUEST-FAMILIES 33).
- `no-onboarding-caller` rc 3 (read 1/2, confirm 0/1, judge 0/1) and `build-pair` rc 3.
- `race` rc 3 (confirmOff/confirmOK have 0 passes).
- `no-mint-judge` and `daemon-hunk` are green.

**Synthetic positive control.** A full synthetic handler greens `no-onboarding-caller` and `build-pair`. Single-call variants each red only their own count. That control caught two instrument bugs in the edited runner before any candidate ran, and both were fixed:
- The duplicated-read probe appended both read lines; it now uses `grep -m1`.
- An in-place duplicate on the closing-brace line fell outside the range count; it is now counted explicitly.

**Controller fences (outside any sandbox, at `7e0e6b98`).** Executor fence: 14 of 14 lines rc 0. Commit fence (`named-s2e3a` + Gc + U): 41 of 42 leg `.rc` files 0 on the first pass, including `named-s2e3a-daemon` (REQUEST-FAMILIES 33), whole `daemon` (423 s) and `cmdworldd` (417 s), `race` (478 passes), `build-pair`, `no-onboarding-caller` and `daemon-hunk`. The `all` leg (543 s) failed on three tests in packages the diff does not touch, each a load-timing signature: `TestCLIRealSubprocessEpisode` (cmd/ailang-worldd, daemon announcement timed out; the standalone `cmdworldd` leg was green), `TestExecProbeNet6ForeignDialIsRetriedNotRefused/raw-twice-proxy` (host/broker, foreign accepts in every window, inconclusive after 3) and `TestAilangRunCapsOnTheToolBinary` (host/broker, the 8 s worker timeout). Re-run alone on the candidate tree, all three pass (1.1 s, 6.4 s, 2.5 s; logs `world-iter582/ctl-scratch/rerun/`). CI's full host build+test job on `7e0e6b98` was also green..

**Judge r1 (Agent `sonnet`, slot `judge-1` at `7e0e6b98`, real `httptest` server): PASS 95, 0 blocking** (fidelity 23, gates 20, mutation 24, scope 15, safety 13).
- **Gates and kills.** The judge counted 34 passes for `TestOnboardingRequest` (root + 33 children). The eight mutations assigned to S2e3a (P1, P2, P3, P3d, P4, P7, P9 and P10) failed at the expected assertions. P5, P6 and P8 belong to S2e3b.
  - `confirmOff` `:997`/`:1015`, with P3/P3d's mutants proven to confirm the row.
  - `confirmOK` `:1032`; P9/P10 via the store's `requireDeadline`.
  - The E2(a) whitespace pin is real: refusing outer whitespace reds `confirmOK` at `:1032`.
  - Moving the guard after the writer gives 503 Busy, so the held writer is real (`:997`).
  - Other own kills: projection from the pre-read row, `now` not re-sampled or −1 (`:1034`), the card helper bypassed or dropping the review (`card` `:742`/`:765`, `confirmReview` `:968`), and E3(a) reverted under a store freezing a flipped challenge (`confirmFixture` `:923`).
  - Route ordering and 405 text: `family` `:396`/`:398`.
  - Census controls: `/v1/zz-probe` → `route_table_test.go:53`, unwrapped requests.json → `surface_approve_test.go:33`, unwrapped confirm → `surface_confirm_read_test.go:86`, `os/exec` → `registry_publish_test.go:1245`, exported unbound store function → `lawratchet_test.go:50`, `Background`/`WithoutCancel` → `TestProductionContextRoots`, direct `OpenCredentials` → `TestDaemonCredentialWriterSites :169`.
- **Survivors**, each with a probe:
  - **O1a**: the disabled check moved after `humanMu.Lock`. An off confirm answers 503 normally but blocks while `humanMu` is held.
  - **S4**: `humanMu` removed. Owned by R8/`confirmDouble` (S2e6).
  - **S6**: `commitBudget` → `time.Hour`. The magnitude can't be observed without a hook; deadline presence is pinned by P9, P10 and S7.
  - **S1, S2, S2b, S3 and S5**: digest, 422 mapping, judge error, first-use expiry and artifact tag. Owned by S2e5 (J8, J10, J6/J16, J14).

**Controller reproduction** (fresh extract of `7e0e6b98`, real server, `world-iter582/ctl-scratch/o1a`). O1a applied leaves `family`, `off`, `confirmOff` and `confirmOK` all green (rc 0). G18 and G19 in S2e4 move the check EARLIER, before `readOperatorPOST`. No planned mutant moves it LATER, past `humanMu`, so O1a has no owner.

**Amendment E4** (binding on S2e3b–S2e8):
- **(a) Pin "off before `humanMu`".** S2e4's `confirmOrder` adds mutant **G24**: move the `len(d.onboardingDirs)==0` check after `d.humanMu.Lock()`. The kill is an off confirm sent while the test holds `d.humanMu`, which must answer 503 OnboardingDisabled without blocking. Bound the request (for example a 2 s client timeout) and release the lock afterwards. This is the probe the judge ran.
- **(b) The commit budget's magnitude is not a witness target.** Deadline presence is pinned (P9, P10, S7). Swapping in a different finite budget survives by design unless a later checkpoint adds a budget hook; no checkpoint is required to.
- **(c) S2e3b** owns `confirmFlow` with P5, P6 and P8 and builds on S2e3a's handler unchanged. Runner `named-s2e3b` = `named-s2e3a` + `confirmFlow`, and `RACE_DAEMON_CHILDREN` adds `confirmFlow`.
- **(d) Kill coordinates** (real server, `7e0e6b98`): `family` `:396` (bad ID before confirm) and `:398` (GET confirm 405 text); `confirmOff` `:997` (nil map, writer held) and `:1015` (preset rows); `confirmOK` `:1032` (status and body) and `:1034` (projection); `confirmFixture` `:923` (challenge bytes).

## S2e3b result, judge r1 and amendment E5 (controller, iteration 585)

**What changed.** Commit `75574e74` adds 137 test lines over `e8cad18e` in `host/daemon/surface_onboarding_actions_test.go`. For both profile proposals and preset creation, `confirmFlow` follows a fresh draft through freeze, requested status and card, confirmation and final status. It checks JSON and headers, the exact assertion and signer, both persisted times at the second clock sample, counter 1 → 2 and generation 2. World and directory evidence stays unchanged. Production remains disabled.

**Decision 6.** A read-only probe counted 17 credentials tables. The test compares the full action row, checks the two changed key-use columns and hashes the remaining columns of those key rows. It also checks ordered full-row digests and explicit counts on all 14 unaffected tables. Only `operator_runner_state` is populated among those 14 in this fixture.

**Evidence.** The base lacked only `confirmFlow` in the new name set. The previous 33 children passed. The executor (Codex GPT-6.2 Sol) and judge used disposable recorder overlays after loopback denial. Both the controller and the evaluator relay reran the HTTP probes on real sockets. The controller ran the split fence, the whole daemon package and the wider runner. The race log contains 350 passes across the request root and 34 children, ten per name, zero skips. Three more runs passed with CPU contention, one Go scheduler thread and a private temp directory under a 1777 parent.

| Compiled change | Failure in `confirmFlow` | Other failing request children |
|---|---|---|
| P5 return requested | line 1090, projection | `confirmOK` |
| P6 omit passkey use | line 1096, counter | `confirmOK` |
| P8 store confirmation time one second early | line 1104, action row | None |
| Record early approver use | line 1096, approver timestamp | None |
| Append a space to stored assertion bytes | line 1104, action row | None |
| Change runner time without changing count | line 1114, row digest | None |

Each isolated child failed and passed again on restoration. With `-skip '^TestOnboardingRequest$/^confirmFlow$'`, P5 and P6 still failed on `confirmOK` and the other four passed all 33 remaining children. This reproduces the earlier skip log on the committed tree and resolves A3 below.

**Whole suite.** First pass 42/43 runner result files green. In the full Go run, `host/broker`'s `TestExecLongReleaseAfterChildExitCommitsAndCollects` exceeded the five-second wait at `exec_long_gate_test.go:106`. This is the second observed instance after iteration 576. It passed five times alone on each revision. The broker test dependency lists were identical and excluded the daemon. Repeating the full suite with `-p 3 -count=1 -timeout 1450s` passed all 52 tested packages in 705 seconds. All 43 results are green with that rerun. The 209 floor and 54 trial tests passed with the pinned inputs.

**Independent review.** MiniMax M3 r1 **PASS 89/100, zero blocking** on `75574e74`. The judge tried seven further changes. Real HTTP reproduced six failures and one survivor. The wrong-table change returned 503. It does not establish a zero-row update.

**Amendment E5** (applies after S2e3b)

- **A1.** Widening the private confirmation update to accept draft or confirmed rows also survived the existing store confirmation tests. HTTP retries return before this update. Do not rely on S2e6 replay coverage to catch it. Keep the direct check below as evidence for a future store test. A disposable test in `TestOnboardingConfirmationCAS`'s package confirmed a row, then called `f.conflict` with that confirmed row at the next second. The real guard returned the typed conflict. The widened guard reached the transition trigger and returned SQLite 1811 instead. No production change is needed for this observation.
- **A2.** The existing test file grew from 1,238 to 1,375 lines. Consider splitting confirmation tests at a planned boundary. Moving just these 137 lines would leave the original file above 800 lines and consume more than one checkpoint's limit if charged as deletion plus insertion.
- **A3.** Label future exclusion runs with the selector, SHA and test-file digest so that an intentional green with one child omitted can be distinguished from a stale run.
- **Next.** S2e is at **713/950** (126 + 225 + 225 + 137). Before S2e4, recheck all four guard children including E4 G24. Using the planner's revised 100-line S2e3b allocation, the test ratio is 551/395. At 150 raw lines this estimates 210 for S2e4, or 923 total. The original S2e3b allocation was 27 lines for the entire flow. With that denominator, 551/322 projects 257, above both limits. Re-estimate against actual helper reuse and split before exceeding 225 per run or 950 cumulative. Keep every witness.
- **Runner.** Copy `~/.ailang/state/world-iter585/run-scratch/head-s2.sh` (1,143 lines, SHA-256 `2b85bb2edb2da094a76b3e30bdb43bea11a5c158c00fe5ccb8f02ec58a031efe`) and its dependencies. Re-pin the base and scratch path, then extend `named-s2e3b` and the 34 race children by the due guard names. The sibling `ref/rig.patch` matches the planner's disposable patch.

## S2e4 result, judge r1 and amendment E6 (controller, iteration 586)

**What changed.** Commit `3d55a85e` adds 149 test lines (149/0) over `896f2e3c` in `host/daemon/surface_onboarding_actions_test.go`, with no production change. Four `TestOnboardingRequest` children follow `confirmFlow`. Two local helpers (`confirmRefusal`, which adds a Location check and a full evidence comparison to `obHTTPRefusal`, and `confirmPathOf`) and two imports (`testing/iotest`, `time`) support them.
- `confirmPath`: foreign Host gives 421 on two malformed paths and on a clean confirm path. A second clean-path request through `operatorBodySpy` proves zero body reads. Trailing slash, an encoded `%2F` before `confirm` and `?x=1` give 400. A bad ID gives 400 before any suffix check, and a valid ID with suffix `x` gives 404. GET, PUT, PATCH, DELETE and OPTIONS give 405 with the confirm text. HEAD is pinned by status and approval headers only. No method sends `Allow`.
- `confirmHeaders`: 13 refusals on a frozen requested row. They cover Authorization, Cookie, six Origin forms (absent, present-empty, `null`, foreign, evil suffix, a second value after the good one), Sec-Fetch-Site cross-site or repeated, and Content-Type text/plain, missing or repeated. The row stays `requested`.
- `confirmSize`: the valid proof padded to the literal 20480 bytes confirms. On a fresh row, 20481 bytes gives 413 and an `iotest.ErrReader` body gives 400 "could not be read".
- `confirmOrder`: with the switch off, cross-origin plus malformed JSON gives 403, a malformed proof 400, an `sshsig` member or a raw SSH signature 400, and a framed proof 503. E4(a) G24: while the test holds `humanMu`, an off confirm must answer 503 within 2 s, and the lock is always released.

Every refusal compares the full `onboardingEvidence` before and after. CORS headers are refused through `requireRefusal` → `approvalHeaders`.

**Size.** S2e closes at **862/950** (126 + 225 + 225 + 137 + 149), so the split at green S2e4 holds. S2e′ starts its own counter at S2e5. The test file is now 1,524 lines (A2 below).

**Executor.** Claude Sonnet 5.5, spawned through the Agent tool. The Codex executor lane was over its daily ration (probe rc 75). It ran outside any sandbox on real sockets and reported all 27 planned mutants killed (G1–G20, G21a–d, G22–G24), each by an assertion in its owning child, with SHA-256 restores. The first G24 attempt was a compile error in the executor's own script and was re-run. Its fence `S2e4` passed, including `-race -count=10` of the request family.

**Controller evidence (real sockets).**
- Base negative control `named-s2e4` at `896f2e3c`: daemon rc 3, missing exactly `confirmPath`, `confirmHeaders`, `confirmSize` and `confirmOrder`. Every inherited leg was green. The first attempt had no sketch helper, because the controller had not copied `sketch_count.py`. The re-run was complete (sketch 186).
- Commit fence on `3d55a85e`: 43/43 `.rc` files were 0 on the first pass. They included the 38-family named leg, the store, authority and preview legs, `race`, `build-pair`, `no-onboarding-caller`, `daemon-hunk`, whole `daemon` (400 s), `cmdworldd` (385 s), `verifygate` (193 s) and `all` (492 s). `older-reader` reads pass 5, fail 1, rc 0 by design. The race JSON has root plus 38 children with 10 passes each, no skip, no fail and no DATA RACE.
- Re-derived kills (`ctlmut.py`, a single edit each, compiled, owning child only, SHA-256 restore, then green again):

| Mutant | Child | Line | Observed |
|---|---|---|---|
| G1 Host gate off | confirmPath | 1139 | 400 instead of 421 |
| G2 ID check off | confirmPath | 1159 | 404 instead of 400 |
| G9 `len(origin)!=1` off | confirmHeaders | 1203 | 200 for two Origins |
| G16 cap 64 KiB | confirmSize | 1222 | 200 at 20481 bytes |
| G17 cap −1 | confirmSize | 1217 | 413 at exactly 20480 bytes |
| G20 read failure 413 | confirmSize | 1230 | 413 instead of 400 |
| G24 off check after `humanMu` | confirmOrder | 1266 | blocked on `humanMu` |
| own: 405 text changed | confirmPath | 1175 | reason mismatch |
| own: accept `same-site` | confirmHeaders | — | **survives**; killed by `TestApprovalGuards` at `surface_approve_guard_test.go:61` |
| judge's own: off check removed | confirmOrder | 1252 | 404 (the judge predicted 500, but the kill holds) |

**Independent review.** MiniMax M3 (pi lane, `mission_pi_run.sh` verdict ok, 224 s, $0.393) r1: **PASS 90/100, zero blocking**. Loopback bind was denied in its sandbox, so every runtime run was UNMEASURED there. Its seven mutants and its own were compile-checked only, and the controller re-ran the load-bearing ones above. Non-blocking: N1, HEAD has no dedicated child; N2, `confirmOrder` reuses one off rig; N3, the 2 s bound; N4, the child count, measured here as 38 + root.

**Amendment E6** (applies after S2e4)
- **(a) Kill coordinates** at `3d55a85e`, real server: `confirmPath` :1139 (Host), :1155 (dirty path), :1159 (bad ID), :1171 (HEAD), :1175 (methods and text); `confirmHeaders` :1203; `confirmSize` :1217 (exact 20 KiB), :1222 (20 KiB + 1), :1230 (failing reader); `confirmOrder` :1252 (off order), :1266 (G24).
- **(b)** G16 is killed by the 20481-byte refusal, not by the exact-size positive. The judge's remark that G17 is "stronger" applies to the positive only.
- **(c)** Sec-Fetch-Site values other than cross-site (`same-site`, `none`, case variants) belong to the shared `sameOriginFetch` table in `TestApprovalGuards`. No S2e′ child needs to repeat them.
- **(d) Next: S2e′ · S2e5** (proof refusals, binding and fresh clock, planned 173, declared 5a/5b split: 5a = `confirmReject` + `confirmBinding`, 5b = `confirmClock` + `confirmBusy`). Re-estimate against 225 per run. The sibling counter starts at 0/950.
- **(e) Runner.** Copy `~/.ailang/state/world-iter586/run-scratch/outside-s2.sh` (1,144 lines, SHA-256 `2830daed47a0af736e55c15f782407794fdceadff513961be826e3ac2f7e22ed`) **with** `bounded.py`, `sketch_count.py` and `probe/`. Re-pin `BASE_SHA` and `S`. Add `named-s2e5a`/`named-s2e5b`/`named-s2e5` to the case list and to `dch`, and append the due children to `RACE_DAEMON_CHILDREN`. The executor fence helper is `world-iter586/exec/{g.sh,fence.sh}`, which takes the milestone ID as an argument, with a controller-local JSON copy for split IDs.
- **(f) A2 carried.** The file is at 1,524 lines. If S2e′ adds roughly 660 more, consider moving the confirm children to `surface_onboarding_confirm_test.go` as a planned zero-behaviour checkpoint, and charge the move separately rather than inside a witness run.

## S2e5a result, judge r1 and amendment E7 (controller, iteration 587)

**What changed.** Commit `c7dd926c` adds 69 test lines (69/0) over `f3244984` in `host/daemon/surface_onboarding_actions_test.go`, with no production change. Two `TestOnboardingRequest` children follow `confirmOrder`, each case a named sub-test. One import (`host/approval/approvaltest`) supports them.
- `confirmReject`: on one frozen requested row, `{}`, a forged signature, a missing UV flag, a wrong RP ID, a wrong client origin, an unknown key, counter 0 and stale counter 1 each give 422 NotApproved "the enrolled key did not confirm this exact action". A revoked enrollment on a separate fixture gives the same. Every refusal compares the full `onboardingEvidence` before and after, and the row stays requested and unused. The same valid proof then confirms on the same row (count 1 → 2), so no refusal consumed the key or counter.
- `confirmBinding`: a missing `oa-` ID gives 404 NotFound; a wrong outer digest 409 Conflict; a second canonical review with a different LF file hash, signed and submitted under the ORIGINAL outer digest with the stored bytes unchanged, 422 NotApproved (W6); a draft and a cancelled row 409 Conflict, each keeping its state.

**Size.** S2e′ stands at **69/950** (plan 98 for the 5a half). The test file is now 1,593 lines (A2 below).

**Routing.** Executor Claude Sonnet 5.5 through the Agent tool (Codex over its daily ration, probe rc 75), outside any sandbox. Judge MiniMax M3 on the pi lane through a Sonnet relay (`mission_pi_run.sh`, verdict ok, 848 s, 137 tool runs).

**Executor mutants (real sockets).** All killed by an assertion in the owning child, SHA-256 restored: J1 (missing UV), J2 (wrong RP), J3 (wrong origin), J4 (forged signature), J5 at the judge-site arm (all nine refusals, including each of unknown, revoked, counter 0 and stale), J18 (unknown key → 503), J19 (an inserted `ErrSignCountRegression` arm at the judge site; the handler has no such arm to remap) in `confirmReject` at :1284; J8 (wrong digest), J9 (changed reviewed file), J10 (draft and cancelled → 422) and J15 (missing → 503) in `confirmBinding` at :1312. **E1(b) assignment (controller):** "admit draft or cancelled as requested" is J10b here, killed by the cancelled case only (a draft has no envelope and still reaches 409 at the binding check); the projected-expiry mutant moves to S2e5b with `confirmClock`.

**Controller evidence (real sockets, a fresh `check` tree at `f3244984` plus the candidate patch).**
- Base negative control `named-s2e5a` at `f3244984`: daemon rc 3, missing exactly `confirmReject` and `confirmBinding`; every inherited leg green.
- Re-derived: J8 :1312 (200), J9 :1312 (200), J10b :1312 (422), J18 :1284 (503). Own C1, the read-side judge skipped entirely: killed at :1284 (`{}` reaches the store and answers 503). Judge's own JO1, the writer's digest CAS inverted: killed at :1302, the valid control (409; the failure text reads "draft POST" because it comes from the shared `obHTTPStatus` helper). Judge's predicted survivor JS2, the handler's first-use state arm replaced by `case false`: **killed** at :1312 (cancelled answers 422, not 409).
- Survivors, each with an owner outside this checkpoint:

| Mutant | HTTP result | Owner |
|---|---|---|
| C2: `passkeyApprover` drops `RevokedAt` | revoked still 422 (the store refuses independently) | `TestOnboardingJudge/revoked` `judge_onboarding_test.go:256` and `/moved` :285 |
| JS1: W15 off (`&& false`) | counter 0 and 1 still 422 (the store's counter check) | `TestApproveByAssertionOrder/*/W15-counter-not-advanced` `passkey_law_test.go:178`, `TestSignCountLaw` :206, `TestChromeAssertionAfterAssertion2IsRefused` `passkey_assert_test.go:74` |

- Commit fence on `c7dd926c`: 42/43 `.rc` files 0 on the first pass, including `named-s2e5a` (REQUEST-FAMILIES 40), `race` (478 passes), `daemon` (414 s), `cmdworldd` (363 s), `verifygate` (190 s), `build-pair`, `no-onboarding-caller` and `daemon-hunk`. `all` was red only on `cmd/ailang-worldd` `TestCLIRealSubprocessEpisode` (`cli_test.go:210`, the 5 s announcement bound), at load 5.8–6.9 while the judge ran. A re-run of `all` alone hit the same test at load 5.3–6.3 with a foreign `llama-server` running. It passes 3/3 alone on both the candidate and the base. `all` on the base at load 12 was red on a different test, `host/surfacepage` `TestDecidePageScript` (`approve_decide_script_test.go:51`). The candidate changes only a `host/daemon` `_test.go` file, which is not compiled into `cmd/ailang-worldd`'s test binary. This flake has at least five recorded instances, so row 323b is filed under D-WORLD-109(2).

**Independent review.** MiniMax M3 r1: **PASS 84/100, zero blocking** (coverage 28, mutation 14, fidelity 13, quality 14, scope 15). Loopback bind was denied in its sandbox, so all 13 of its mutants were compile-checked only; the controller re-ran the load-bearing ones above. Non-blocking: N1, revoked and counter refusals are caught by both the judge and the store, so HTTP cannot say which layer refused (C2, JS1 above); N2, the handler and the writer duplicate the requested-state check by design. A relay launch error killed a first judge attempt at 600 s ($1.65, no verdict); the completed run cost $0.81.

**Amendment E7** (applies after S2e5a)
- **(a) Kill coordinates** at `c7dd926c`, real server: `confirmReject` :1284 (each refusal), :1287 (row state), :1302 (valid control); `confirmBinding` :1312 (each refusal and state).
- **(b) Layer discrimination is S2e5b's job.** The plan's "one invalid proof with a held writer" (J6, `confirmBusy`) is what separates a read-judge refusal from a deferred store refusal; S2e5b keeps it. C2 and JS1 stay owned by the package tests above and need no S2e′ child.
- **(c) S2e5b scope:** `confirmClock` and `confirmBusy` (planned 75): J6, J7, J11–J14, J16, J17, E1(b)'s projected-expiry mutant, expiry equality, clock behind and Busy with Retry-After 1. Runner leg `named-s2e5b` = `named-s2e5`; the local fence JSON's `S2e5` entry already lists all four children.
- **(d) Runner.** Copy `~/.ailang/state/world-iter587/run-scratch/outside-s2.sh` (1,145 lines, SHA-256 `3bade5cfeb8dfee52bd5d4f5ff6b17450720c06af48d7a3a6dc6c375a907cfff`) **with** `bounded.py`, `sketch_count.py`, `probe/`, `ref/`, `loaded.py` and `fail.py`. Re-pin `BASE_SHA` and `S`; `named-s2e5a`/`named-s2e5b`/`named-s2e5` are already in the case list and `dch`. Append `confirmClock confirmBusy` to `RACE_DAEMON_CHILDREN`. The executor fence helper is `world-iter587/exec/{g.sh,fence.sh,s2e-local.json}` (fence ID `S2e5`).
- **(e) Load.** The `all` leg is load-sensitive on base and candidate alike. Run it with no judge or other heavy role in flight, and settle any red by an alone run on both trees before attributing it.
- **(f) A2 carried.** At 1,593 lines, the confirm children could move to `surface_onboarding_confirm_test.go` as a planned zero-behaviour checkpoint, charged separately.

## S2e5b result, judge r1 and amendment E8 (controller, iteration 588)

**What changed.** Commit `3e4ae08a` adds 113 test lines (113/0) over `09a9c50d` in `host/daemon/surface_onboarding_actions_test.go`, with no production change. Two `TestOnboardingRequest` children follow `confirmBinding`, sharing two small helpers: `clocked` replaces `d.approveNow` with successive samples (the last repeats) and records in an `atomic.Bool` any sample taken while `humanMu` was free; `released` asserts `humanMu` is free after a response.
- `confirmClock`: a confirm whose two samples are both under the lock gives 200 confirmed (count 2) and releases the lock. Four refusals each on a fresh frozen row give **409 Expired** "the action is outside its signed lifetime; review again" with the full `onboardingEvidence` unchanged, the row requested and unused, no sample outside the lock and the lock released: expiry between the read sample and the CAS sample (`apT0+1`, then `ExpiresAt`), equality at first use, clock behind (`CreatedAt-1`) and projected expired (`ExpiresAt+1`). A clean control on a fresh row confirms.
- `confirmBusy`: a held writer (`store.OpenCredentials`) with a valid proof gives **503 Busy** "credentials writer busy; retry" with `Retry-After: 1`, evidence unchanged; after release the lock is free and the same proof confirms (count 2). A held writer with a forged signature gives **422 NotApproved** with no `Retry-After` (the read judge refuses before the writer opens: E7(b)'s layer discrimination). An unreadable enrolment (`enrolled_at='unreadable'`) gives **503 Disconnected**. A `BEFORE UPDATE OF approved_by ON onboarding_actions` trigger raising `ABORT` gives **503 Disconnected** with the credentials hash, row counts, `last_used_at`, `sign_count` and action row unchanged; after the trigger is dropped the same proof confirms.

**Size.** S2e′ stands at **182/950** (S2e5 planned 173: 5a 69 of 98, 5b 113 of 75). The test file is now 1,706 lines.

**Routing.** Executor Claude Sonnet 5.5 through the Agent tool (Codex over its daily ration, probe rc 75), outside any sandbox. Judge Claude Opus 5.5 through the Agent tool in its own slot (`judge-1`): the resolver answered `reroute opus generator-equals-judge` because the MiniMax lane's OpenRouter bucket was over its daily ration.

**Executor mutants (real sockets).** Each killed by an assertion in the owning child, SHA-256 restored: J11 (lock pair removed) :1363; J12 (CAS reuses the read sample) :1372 (200); J13 (`now < row.CreatedAt` disabled) :1372 (the judge's admission answers 422, not 409 Expired); J14 :1372; J20 = E1(b)'s projected-expiry mutant (the `row.State == "expired"` arm removed) :1372 (409 Conflict, on equality and projected expired); J6 (judge non-store error falls through) :1430 (503 Busy); J7 (writer-open failure → Disconnected) :1412; J16 (`JudgeStepStore` mapping off) :1439 (422); J17 (`ConfirmOnboarding` commits before returning the interrupted CAS error) :1445 (evidence changed). The executor's J14 removed `ErrOperatorExpired` from the Expired arm only (503 Disconnected); the plan-literal form is re-derived below.

**Controller evidence (real sockets, the `check-1` slot at `3e4ae08a`).**
- Base negative control `named-s2e5b` at `09a9c50d`: daemon rc 3, missing exactly `confirmClock` and `confirmBusy`; store, preview, sketch, authority and the named leg green.
- Re-derived: J14 as the table words it (`ErrOperatorExpired` moved into the Conflict arm) :1372 (409 Conflict ≠ Expired); J12 :1372 (200); J17 :1445. Own C1 (`Retry-After` header dropped) :1414; own C2 (lock released around the CAS sample) :1363.
- Survivor, unreachable: J20b, removing `now >= row.ExpiresAt ||` from the first-use time check. `ReadOnboardingAction` (`host/store/onboarding_actions.go:59`) projects any requested row with `onboardingExpired` to state `expired` before the handler's switch, whose earlier arm answers 409 Expired, so the term cannot fire at HTTP. The judge reproduced it and agrees.
- Commit fence on `3e4ae08a`: all 41 `.rc` files 0 on the first pass, including `named-s2e5b` (REQUEST-FAMILIES 42), `race` (253 s), `daemon` (415 s), `cmdworldd` (367 s), `verifygate` (234 s), `build-pair`, `no-onboarding-caller` and `daemon-hunk`. `all` ran alone afterwards with no judge in flight: rc 1 on one test only, `host/broker` `TestExecLongReleaseAfterChildExitCommitsAndCollects` (`exec_long_gate_test.go:106`, "sandbox node did not exit before gate release", 5.06 s against its 5 s bound, load 5.7–7.0). It passed 3/3 alone on both the candidate and the base, and `host/broker`'s test binary compiles nothing from `host/daemon`'s test files. Every other package passed, `host/daemon` included (498 s). This is the third observation after iterations 576 and 585, so the record files row 323c under D-WORLD-109(2).

**Independent review.** Claude Opus 5.5 r1: **PASS 92/100, zero blocking** (coverage 28, mutation 24, fidelity 14, quality 12, scope 14). It applied all nine plan mutants (J14 as worded) and killed each in the named child, plus own O1 (lock released before the second sample), O7 (lock taken after the first sample), O3 (`Retry-After` dropped) and O4 (deferred unlock removed). Its O2 (the store's first-use expiry check disabled; its admission check still answers 409 Expired) and O5 (the handler's lifetime clause disabled; the schema CHECK `expires_at = created_at + 600` makes it unreachable) survive as equivalents. Race `-count=3` on the two children: 21/21, no race. Non-blocking: N1, the held writer is released inline rather than by `t.Cleanup`; N2, the release check is absent after the forged-proof, unreadable and interrupted refusals; N3, the Expired refusals do not assert `Retry-After` absent; N4, small duplication; N5, J17's message comes from the shared helper; N6, the file size (E7(f)).

**Amendment E8** (applies after S2e5b; S2e5 closes)
- **(a) Kill coordinates** at `3e4ae08a`, real server: `confirmClock` :1363 (locked success), :1372 (each Expired refusal); `confirmBusy` :1412 (Busy class), :1414 (`Retry-After`), :1430 (forged proof under a held writer), :1439 (unreadable enrolment), :1445 (interrupted CAS).
- **(b) Equivalents are owned elsewhere.** J20b and the judge's O2 and O5 need no S2e′ child: the read projection, the store's admission check and the schema CHECK each refuse first with the same answer.
- **(c) N1 and N2 ride S2e6.** `confirmLost` and `confirmDouble` already hold writers and take the lock; use `t.Cleanup` for any held handle there and assert `released` after every refusal they add. Do not edit the S2e5 children for this alone.
- **(d) Runner for S2e6.** Copy `~/.ailang/state/world-iter588/run-scratch/outside-s2.sh` (1,146 lines, SHA-256 `7f4fef10c95fb88749da1f3b3a615f5cf3859ec869dfe0de1a5a0e17b676efb0`) **with** `bounded.py`, `sketch_count.py`, `probe/`, `ref/`, `loaded.py`, `fail.py` and `ci.sh`. Re-pin `BASE_SHA` and `S`. `named-s2e6` is **not** in the case list or `dch` yet: add it there as `named-s2e5` plus `confirmReplay confirmLost confirmDouble`, and append those three to `RACE_DAEMON_CHILDREN`. The fence JSON `world-iter588/exec/s2e-local.json` already has an `S2e6` entry (51 families).
- **(e) Load** (E7(e)) stands.
- **(f) A2 carried** at 1,706 lines; S2e6 plans 155 more.

## S2e6 result, judge r1 and amendment E9 (controller, iteration 589)

**What changed.** Commit `c5fed44b` adds 175 test lines (175/0) over `e01199e2` in `host/daemon/surface_onboarding_actions_test.go`, with no production change. Three `TestOnboardingRequest` children follow `confirmBusy`, both kinds each, sharing four small helpers: `tallied` freezes a fresh action and installs the S2c9 disposable `AFTER UPDATE` triggers in that fixture's store (a `sign_count` update for the fixture's own key `fixture-passkey`, transitions to confirmed and to claimed, each appending one `s2e6` row to `package_reservations`) and reads the five counts (key uses, confirmations, claims, actions, effects) through a fresh read-only handle; `signed` signs the row's message hash with the fixture passkey at a chosen count; `settled` confirms once at `apT0+1` and snapshots the evidence; `replayed` asserts an exact retry's 200 projection with the evidence and tally unchanged and the lock released.
- `confirmReplay`: after one confirm (count 1 → 2, tally (0,0,0,1,0) → (1,1,0,1,0)), an exact retry at a later clock gives 200 with `onboardingStatusFor(row, later)` and nothing written. A different valid assertion at count 3 (shown to be a valid first proof on a separate fresh store), a different outer digest and a whitespace-only change inside the `webauthn` object (shown to decode to the stored compact bytes while differing as bytes) each give **409 Conflict** with the evidence and tally unchanged and the lock released. A late exact retry at `ExpiresAt+1` on a separate fresh store gives 200 with state `expired` and `TerminalAt = ExpiresAt`, the expected projection built by hand from the stored row, and nothing written.
- `confirmLost`: the first confirm's reply is discarded undecoded; the commit is then observed from a fresh read-only reader (confirmed, count 2, tally (1,1,0,1,0), no effects). An identical retry at a later clock gives 200 with the same projection and nothing written.
- `confirmDouble`: ten rounds per kind, each on a fresh store. Two identical confirms start together behind a barrier on separate connections, each with a 30 s client bound; both replies and errors are collected and asserted in the parent goroutine. Both are 200 with the same confirmed status bytes; count 2, tally (1,1,0,1,0), lock released.

**Size.** S2e′ stands at **357/950** (S2e6 planned 155, actual 175). The test file is now 1,881 lines.

**Routing.** Executor Claude Sonnet 5.5 through the Agent tool (Codex over its daily ration, probe rc 75), outside any sandbox. Judge Claude Opus 5.5 through the Agent tool in its own slot (`judge-1`): the resolver answered `reroute opus generator-equals-judge` (OpenRouter over its daily ration, so the MiniMax entry was skipped).

**Executor mutants (real sockets).** Each killed by an assertion in the owning child, SHA-256 restored: R1 :1522 (the exact retry answers 422; the count-3 case alone passes the read judge, so R1 dies at the retry, not there); R2 :1535 (200); R2b :1543 (200); R3 :1536 (200); R4 :1552 (state confirmed, want expired); R5 :1566 (evidence changed; applied as an unfiltered `UPDATE approvers SET last_used_at = ?`, the fixture having one approver); R6 :1566 (events `[2 1 0 1 0]`); R7 :1621 (count 1, events `[0 1 0 1 0]`); R8 :1617 (503 Busy on the second writer under `-race -count=10`, so the `clocked` TryLock probe was not needed).

**Controller evidence (real sockets, the `check-1` slot at `c5fed44b`).**
- Base negative control `named-s2e6` at `e01199e2`: daemon rc 3, missing exactly `confirmReplay`, `confirmLost` and `confirmDouble` (REQUEST-FAMILIES 45); store, preview, sketch, authority and the named leg green.
- Re-derived as the table words them: R6 :1566 and R2b :1543. Own C1, the handler's first-use lifetime switch applied to replays too (`if !row.Assertion.Valid` → `if true` on that block): killed at :1522 (409 Conflict on the exact retry).
- Survivor, value-preserving: the judge's O3, the store replay branch committing `UPDATE onboarding_actions SET confirmed_at = confirmed_at WHERE id = ?`, passes both `confirmReplay` and `confirmLost` (reproduced). The tally watches `sign_count` and `state` only, and the evidence compares values, so a commit that changes no value is invisible at HTTP. It writes nothing observable; it is recorded rather than owned (E9(b)).
- Commit fence on `c5fed44b`: all 42 `.rc` files 0 on the first pass, including `named-s2e6` (REQUEST-FAMILIES 45), `race` (478 passes, 352 s), `daemon` (432 s), `cmdworldd` (404 s), `verifygate` (196 s), `build-pair`, `no-onboarding-caller` and `daemon-hunk`. `all` ran alone afterwards with no judge in flight (E7(e)): rc 0, 52 packages ok, `host/daemon` 513 s, at load 6–7.

**Independent review.** Claude Opus 5.5 r1: **PASS 94/100, zero blocking** (coverage 28, mutation 24, fidelity 14, quality 13, scope 15). It applied all nine plan mutants as worded and killed each in the named child (R8 10/10 under `-race`, 5/5 without), plus own O1 (the handler answers any stored assertion from the read-only row) and O2 (the store compares assertion lengths only), both killed in `confirmReplay`; O3 survives as above. Race `-count=3` on the three children: 9/9. Non-blocking: N1, `confirmDouble` checks count and tally but not `last_used_at` or the full evidence after the pair; N2, `confirmLost` asserts `released` after the retry only, not after the dropped first reply; N3, O3; N4, the plan's estimated kill lines; N5, R1's failure text comes from the shared helper ("draft POST") and R5's names no field; `signed` and `tallied` repeat some fixture setup.

**Amendment E9** (applies after S2e6)
- **(a) Kill coordinates** at `c5fed44b`, real server: `confirmReplay` :1522 (exact retry), :1535–:1536 (count-3 assertion, digest), :1543 (whitespace), :1552 (late retry); `confirmLost` :1566 (retry evidence and tally); `confirmDouble` :1617 (both replies), :1621 (count and tally after the pair).
- **(b) O3 is recorded, not owned.** A replay that commits a value-preserving write changes nothing a client or the store's readers can see. If a later checkpoint uses the credentials hash or the tally as proof that a replay *took no write lock*, add an `AFTER UPDATE` trigger on the whole `onboarding_actions` row there; S2e′ needs no child for it.
- **(c) N1 and N2 ride S2e7.** Where S2e7's crossings confirm the onboarding row, compare the full evidence (including `last_used_at`) and assert `released` after every response, including any reply the test discards. Do not edit the S2e6 children for this alone.
- **(d) Runner for S2e7.** Copy `~/.ailang/state/world-iter589/run-scratch/outside-s2.sh` (1,147 lines, SHA-256 `877e5286e951ed52e0a399c596450c8b0d0411e545a0a2afce18b6933520f7c5`) **with** `bounded.py`, `sketch_count.py`, `probe/`, `ref/`, `loaded.py`, `fail.py`, `ci.sh` and `ci-base.json`. Re-pin `BASE_SHA` and `S`, and the `s=` line in `ci.sh`. S2e7 takes its declared split (stress 241 > 225): add `named-s2e7a` (`named-s2e6` + `startIn startOut`), `named-s2e7b` and `named-s2e7` (+ `finishIn finishOut`) to the case list and `dch`, and append the due children to `RACE_DAEMON_CHILDREN`. The fence JSON `world-iter589/exec/s2e-local.json` has an `S2e7` entry but no `S2e7a`/`S2e7b`; add them (as `S2e4a`/`S2e4b` were) before running G.
- **(e) Load** (E7(e)) stands.
- **(f) A2 carried** at 1,881 lines; S2e7 plans 176 more and S2e8 162, which would take the file past 2,200. Moving the confirm children to `surface_onboarding_confirm_test.go` remains available as a planned zero-behaviour checkpoint.

## S2e7a result, judge r1 and amendment E10 (controller, iteration 590)

**What changed.** Commit `1ecf42c8` adds 58 test lines (58/0) over `6efcfe71` in `host/daemon/surface_onboarding_actions_test.go`, with no production change. This is the declared split's half a. A shared helper `crossed(t, kind, v4, into)` puts one requested V4 row (`v4` makes it, so S2e7b passes a finish creator) beside a fresh `tallied` onboarding row on one fixture with the one enrolled Ed25519 passkey unused at count 2. Two children, both kinds each, follow `confirmDouble`:
- `startIn`: the V4 start row's assertion (signed over `OperatorActionMessageHash` of that row's digest, challenge and expiry, count 2) rides an otherwise-correct onboarding body (the onboarding row's own digest) to the onboarding confirm route.
- `startOut`: the onboarding row's assertion (count 2) rides the V4 row's digest to `POST /surface/operator-actions/<id>/confirm`.
- Each crossing comes first and answers **422 NotApproved** with the generic reason, no `Location`, the onboarding evidence (`sign_count`, `last_used_at`, file hash, the full row, file listing) deep-equal, the full V4 row unchanged, the tally at its baseline and `released` true. The source assertion then succeeds on its own route at count 2, and the recipient's own proof at count 3 (200 confirmed, `released` after each). The final state is count 3, `last_used_at` set, both rows confirmed, tally (2,1,0,1,0).

**Size.** S2e7a planned 99, actual 58. S2e′ stands at **415/950**. The test file is now 1,939 lines.

**Routing.** Executor Claude Sonnet 5.5 through the Agent tool (Codex over its daily ration, probe rc 75), outside any sandbox. Judge Claude Opus 5.5 through the Agent tool in its own slot (`judge-1`): the resolver answered `reroute opus generator-equals-judge` (OpenRouter over its daily ration, so the MiniMax entry was skipped; Sonnet is the executor).

**Executor mutants (real sockets).** X1 and X2, both the single edit `if hErr != nil || cd.Challenge != b64Challenge(h[:]) { // W6` → `if hErr != nil { // W6` at `host/approval/passkey_assert.go:79`: X1 killed in `startIn` and X2 in `startOut`, both at :1681 with the crossing answering 200 confirmed. Route-specific (E1(a)): Y1 (`approval/onboarding_signed.go:103` hashes with `OperatorActionMessageHash`) and Y2 (`approval/operator_signed.go:120` hashes with `OnboardingActionMessageHash`), both killed in both children at :1663 by the own-route positives. The crossing stays refused under either swap, because the two rows' digests and challenges differ.

**Controller evidence (real sockets).**
- Base negative control `named-s2e7a` at `6efcfe71` on `base-1`: daemon rc 3 (REQUEST-FAMILIES 47), missing exactly `startIn` and `startOut`; the store, preview, sketch, authority and named legs were green.
- Re-derived on `check-1` at `1ecf42c8`: X1 in `startIn` :1681 and X2 in `startOut` :1681, each "crossing: 200 … confirmed"; restored by SHA-256.
- The judge's survivor O2 (the onboarding handler's judge-refusal arm disabled with `case err != nil && false:`): reproduced passing `startIn`, because the store re-verifies and refuses with the same 422; killed by the older `confirmReject` at :1285 (503 instead of 422 on the empty-webauthn case). It is owned there.
- Commit fence on `1ecf42c8`: all 42 `.rc` files 0 on the first pass, including `named-s2e7a` (REQUEST-FAMILIES 47), `race` (478 passes, 382 s; `startIn` and `startOut` 10/10 each in `race-daemon.jsonl`), `daemon` (404 s), `cmdworldd` (379 s), `verifygate` (188 s), `build-pair`, `no-onboarding-caller` and `daemon-hunk`. `all` ran alone afterwards with no judge in flight (E7(e)). The first run was red on one test outside this diff: `cmd/ailang-worldd` `TestCLIRealSubprocessEpisode`, `cli_test.go:210` "daemon announcement timed out" (load 5.1–6.4), row 323b's class. It passed 3/3 alone on the candidate and on base `6efcfe71` (about 1 s each). The re-run of `all` was rc 0, 52 packages ok, `host/daemon` 522 s, at load 9–11.

**Independent review.** Claude Opus 5.5 r1: **PASS 92/100, zero blocking** (coverage 27, mutation 24, fidelity 14, quality 12, scope 15). It applied X1 and X2 as worded and killed each in its owning child with a real acceptance. Its own mutants: O1 (the V4 judge refusal answers 409) killed in `startOut`; O3 (the V4 handler keeps the lock after a judge refusal) killed in `startOut` ("humanMu still held"); O4 (the V4 refusal path revokes the key) killed in `startOut` (evidence changed); O2 survives the new children as above. Race `-count=3` on both children: 6/6. Non-blocking: N1, the helper does not check the V4 row's kind or its start options; N2, "the source assertion is the one that crossed" rests on Ed25519 being deterministic (no byte comparison); N3, O2; N4, the plan's estimated kill lines; N5, the six-way body assignment is dense, the failure message reads the evidence twice, and `notApproved` repeats the constant at :1273; N6, after the two successes the helper checks count, `last_used_at`, states and the tally rather than a full snapshot (they are meant to write).

**Amendment E10** (applies after S2e7a)
- **(a) Kill coordinates** at `1ecf42c8`, real server: every crossing refusal reports at :1681 and every own-route success at :1663, because both sit in the `crossed` helper. The plan's :1510/:1519 (and S2e7b's :1530/:1541) were estimates; S2e7b's X3/X4 will report at the helper's lines too.
- **(b) O2 is owned by `confirmReject`**, not by the crossings: the handler's judge arm and the store's own verification give the same 422, so a crossing cannot tell them apart. No new child is owed.
- **(c) S2e7b reuses `crossed`** with a finish creator (publish a valid OperatorFinishReview, readiness both, the actual verb review's argv and `catalogueGeneration`, a fresh `operationId`, no task). It adds N1 inside the helper for both halves: assert the V4 row's requested kind and its `ConfirmOnSurface` (or supported start/finish options) before the crossing. N2 and N5 may ride it within budget (compare the crossed and native assertion bytes; reuse the :1273 constant). Do not edit the start children for N5 alone.
- **(d) Runner for S2e7b.** Copy `~/.ailang/state/world-iter590/run-scratch/outside-s2.sh` (1,148 lines, SHA-256 `550bc39d4a9f4fbc64e80fc3bf559934f4b55a9b67c1de0e9e0255d96c74edc1`) **with** `bounded.py`, `sketch_count.py`, `probe/`, `ref/`, `loaded.py`, `fail.py`, `ci.sh` and `ci-base.json`. Re-pin `BASE_SHA` and `S`, and the `s=` line in `ci.sh`. `named-s2e7b` and `named-s2e7` are already in the case list and `dch`; append `finishIn finishOut` to `RACE_DAEMON_CHILDREN`. The fence JSON `world-iter590/exec/s2e-local.json` already has `S2e7a` and `S2e7b`.
- **(e) Load** (E7(e)) stands.
- **(f) A2 carried** at 1,939 lines; S2e7b plans 77 more and S2e8 162.

## S2e7b result, judge r1 and amendment E11 (controller, iteration 591)

**What changed.** Commit `81417835` changes 52 test lines (46/6) over `02f0b579` in `host/daemon/surface_onboarding_actions_test.go`, with no production change. This is the declared split's half b, and it closes S2e7. A `finish` creator publishes a valid `OperatorFinishReview` for episode `ep` under `store.OperatorFinishCatalogueKey`, sets readiness `both`, reads the actual verb review of the QUICKSTART finish command through `GET /surface/verb.json`, and requests a V4 row with that review's argv and `catalogueGeneration`, a fresh `operationId` and no task (the shape of `TestOperatorFinishAdmission`). The shared `crossed` helper is reused (E10(c)) and now takes the expected kind:
- **N1 (E10(c)), both halves:** before the crossing it decodes the stored action and requires the row's kind and the action's kind to equal the expected one, `ConfirmOnSurface` exactly when the kind is `finish`, and for `start` `Headless` set with `Ready` unset.
- **N2:** the crossed assertion's bytes must equal the assertion the source route then accepts.
- `finishIn` carries the V4 finish row's assertion in an otherwise-correct onboarding body to the onboarding route; `finishOut` carries the onboarding assertion under the finish row's digest to `POST /surface/operator-actions/<id>/confirm`. Both kinds each. Each crossing answers **422 NotApproved** with nothing changed, then the source succeeds at count 2 and the recipient at count 3, exactly as in S2e7a. A confirmed finish answers 200 with `kind: "finish"`, `state: "confirmed"` on this fixture, so the success expectation did not change. The start children only changed their call; every start assertion stands, and they gain N1 and N2.

**Size.** S2e7b planned 77, actual 52. S2e7 closes at 110 against 176 planned. S2e′ stands at **467/950**. The test file is now 1,979 lines.

**Routing.** Executor Claude Sonnet 5.5 through the Agent tool (the resolver answered `recipe claude:claude-sonnet-5-5 declared:provider-pin`; Codex over its daily ration, probe rc 75), outside any sandbox. Judge Claude Opus 5.5 through the Agent tool in its own slot (`judge-1` at `81417835`): the resolver answered `reroute opus generator-equals-judge`.

**Executor mutants (real sockets).** X3 and X4, both the single edit `if hErr != nil || cd.Challenge != b64Challenge(h[:]) { // W6` → `if hErr != nil { // W6` at `host/approval/passkey_assert.go:79`: X3 killed in `finishIn` and X4 in `finishOut`, both at :1721 with the crossing answering 200 confirmed. N1 (the finish creator replaced by a start request) killed both finish children at the N1 check; N1b (`startIn` given the finish creator) and N1c (the `ConfirmOnSurface` comparison flipped) killed too. Route-specific Y1 (`approval/onboarding_signed.go:103` hashes with `OperatorActionMessageHash`) and Y2 (`approval/operator_signed.go:120` hashes with `OnboardingActionMessageHash`) killed in both finish children at :1677 by the own-route positives, as in S2e7a.

**Controller evidence (real sockets).**
- Base negative control `named-s2e7b` at `02f0b579` on `base-1`: daemon rc 3 (REQUEST-FAMILIES 49), and the only names reported missing are `finishIn` and `finishOut`. The store (490), preview, sketch, authority (38) and named legs were green.
- Re-derived on `check-1` at `81417835`: X3 in `finishIn` and X4 in `finishOut`, each failing at :1721 with "crossing: 200 … confirmed" (X4's reply shows `"kind":"finish"`); restored by SHA-256, tree clean.
- Commit fence on `81417835`: all 42 `.rc` files 0 on the first pass, including `named-s2e7b` (REQUEST-FAMILIES 49), `race` (478 passes, 390 s; `startIn`, `startOut`, `finishIn` and `finishOut` 10/10 each in `race-daemon.jsonl`), `daemon` (405 s), `cmdworldd` (370 s), `verifygate` (187 s), `build-pair`, `no-onboarding-caller` and `daemon-hunk`.
- `all` ran alone afterwards with no judge in flight (E7(e)): rc 0 on the first run, 52 packages ok, `host/daemon` 493 s, at load 4–5.

**Independent review.** Claude Opus 5.5 r1: **PASS 93/100, zero blocking** (coverage 28, mutation 24, fidelity 14, quality 12, scope 15). It applied X3 and X4 as worded and killed each in its owning child with a real acceptance, and reproduced Y1/Y2 at :1677. Its own mutants, all with W6 intact: M1 (the V4 confirm's finish admission flipped to `!a.Options.ConfirmOnSurface`) killed in `finishOut` at the crossing (409) and in `finishIn` at the source's own-route step; M2 (the V4 handler's judge-refusal arm skipped for finish) killed in `finishOut` at the crossing (503), passing `finishIn` as expected; M3 (the finish action minted with `ConfirmOnSurface: false` in the store) killed in both finish children by the N1 check. Full `TestOnboardingRequest` 68 PASS lines, race `-count=3` on the four crossing children 12/12. Non-blocking: N1′, about 15 lines of QUICKSTART read and catalogue publish repeat `TestOperatorFinishAdmission` (sharing them would edit a second file); N2′, two `strings.Cut` results are ignored (the last Cut still catches a missing marker); N3′, the N1 condition is one dense boolean relying on `&&` binding tighter than `||`, and it does not check `Ready` for finish (the plan does not require it); N4′, the key's unused count-2 precondition is implied by the count-2 success and the final count 3, not asserted before the crossing (true of half a too); N5′, O2 still belongs to `confirmReject` (E10(b)); N6′, N5 was not taken.

**Amendment E11** (applies after S2e7b)
- **(a) Kill coordinates** at `81417835`, real server: because `crossed` is a `t.Helper`, every crossing refusal and every N1 failure reports at the call site :1721, and the own-route successes at :1677. E10(a)'s :1681/:1663 are superseded. S2e8's X5–X8 do not use `crossed` (mint goes through `POST /surface/approve/<id>`, allowance through grant), so report their actual lines.
- **(b) N4′ is taken in S2e8:** each S2e8 crossing asserts the enrolled key's `sign_count` and `last_used_at` (still unused) immediately before the crossing, so the "unused" precondition is a check rather than an inference. N1′–N3′ and N5 stay optional; do not edit the S2e7 children for them alone.
- **(c) M1–M3 stand as S2e7b's own kills.** No new child is owed for them.
- **(d) Runner for S2e8.** Copy `~/.ailang/state/world-iter591/run-scratch/outside-s2.sh` (1,149 lines) **with** `bounded.py`, `sketch_count.py`, `probe/`, `ref/`, `loaded.py`, `fail.py`, `ci.sh` and `ci-base.json`. Re-pin `BASE_SHA` and `S`, and the `s=` line in `ci.sh`. **`named-s2e8` is not yet in the case list or `dch`:** add it (= `named-s2e7` + `mintIn mintOut allowanceIn allowanceOut`) and append those four to `RACE_DAEMON_CHILDREN`. The fence JSON `world-iter591/exec/s2e-local.json` has an `S2e8` entry (59 required families). S2e8 plans 162 at stress 222 (≤225), so it routes as one run unless re-estimation says otherwise.
- **(e) Load** (E7(e)) stands: run `all` alone with no judge in flight.
- **(f) A2 carried** at 1,979 lines; S2e8 plans 162.

## S2e8 result, judge r1 and amendment E12 (controller, iteration 592)

**What changed.** Commit `0982fc80` adds 164 test lines (164/0) over `cde99f87` in `host/daemon/surface_onboarding_actions_test.go`, with no production change. This is the last S2e′ checkpoint, so S2e, S2e′ and all of S2 are complete. Four children, both kinds each:
- `mintIn` puts a live mint request's assertion in an otherwise-correct onboarding body; `mintOut` posts the onboarding assertion with the mint digest to `POST /surface/approve/<id>`.
- `allowanceIn` puts the assertion for a really prepared allowance (the real prepare POST over a disposable preset, reply validated) in the onboarding body; `allowanceOut` posts `grant` with the live prepared challenge and the onboarding WebAuthn bytes.
- Each crossing answers **422 NotApproved**. The onboarding route's fixed reason is pinned; the mint and grant reasons must name `approval.ErrChallenge`. The evidence, event tally, `surface_approvals` and `standing_allowances` are unchanged and the mint stays pending.
- **E11(b):** immediately before each crossing, `sign_count` is checked to be 1 and `last_used_at` null.
- Then the assertion that crossed succeeds on its native route and the recipient's own proof succeeds at count 3. `allowanceOut` re-prepares for its good grant. No counter delta is required after a mint or grant (decision 7).

**Size.** Planned 162, actual 164. S2e′ closes at **631/950**. The test file is now 2,143 lines.

**Routing.** Executor Claude Sonnet 5.6 through the Agent tool (the resolver answered `recipe claude:claude-sonnet-5-6 declared:provider-pin`; Codex over its daily ration, probe rc 75), outside any sandbox. Judge Claude Opus 5.6 through the Agent tool in its own slot (`judge-1` at `0982fc80`): the resolver answered `reroute opus generator-equals-judge`.

**Executor mutants (real sockets).** X5–X8 are the single W6 edit at `host/approval/passkey_assert.go:79` (`if hErr != nil || cd.Challenge != b64Challenge(h[:]) { // W6` → `if hErr != nil { // W6`), each killed at its child's crossing with a 200 acceptance: X5 `mintIn` :1838, X6 `mintOut` :1852, X7 `allowanceIn` :1867, X8 `allowanceOut` :1879. Route-specific (E1(a)): Y1/Y1b (`onboarding_signed.go:103` hashes with the operator or mint function) and Y2 (`passkey_assert.go:40` hashes with the onboarding function) killed in all four children by the native positives, not by the crossing, as in S2e7; Y3 (the mint route calls the SSH judge) killed in `mintIn` :1842 and `mintOut` :1854; Y4 (the same for grant) killed in `allowanceIn` :1870 and `allowanceOut` :1881. U1–U3 (test edits: expected count flipped, key used, `last_used_at` set) killed at the unused-key check.

**Controller evidence (real sockets).**
- Base negative control `named-s2e8` at `cde99f87` on `base-1`: daemon rc 3 (REQUEST-FAMILIES 53), and the only names reported missing are `mintIn`, `mintOut`, `allowanceIn` and `allowanceOut`. The store (490), preview, sketch, authority (38) and named legs were green.
- X5–X8 re-derived on `check-1` at `0982fc80`: each failed in its owning child at the line above with a 200 body (X8's carries an `sa-` allowance id); restored by SHA-256, tree clean.
- Commit fence on `0982fc80`: all 42 `.rc` files 0 on the first pass, including `named-s2e8` (REQUEST-FAMILIES 53), `race` (478 passes, 548 s; the four new children 10/10 each in `race-daemon.jsonl`), `daemon` (420 s), `cmdworldd` (366 s), `verifygate` (214 s), `build-pair`, `no-onboarding-caller` and `daemon-hunk`.
- `all` ran alone afterwards with no judge in flight (E7(e)): rc 1 with 50 packages ok and two reds: `cmd/ailang-worldd` `TestCLIRealSubprocessEpisode` (`cli_test.go:210`, "daemon announcement timed out", row 323b) and `host/broker` `TestExecLongShutdownAbandonsAndCleansUp` (`exec_long_test.go:596`, "process group 16544 is still non-empty after 2s", a first recorded instance), at load 4–6. Neither package compiles the changed `host/daemon` test file, and each test passed 5/5 alone on `0982fc80` and on base `cde99f87`. The re-run's result is in log entry 592.

**Independent review.** Claude Opus 5.6 r1: **PASS 94/100, zero blocking** (coverage 28, mutation 24, fidelity 14, quality 13, scope 15). It killed X5–X8 as worded, and again with the loop order swapped so `preset-create` runs first. Own mutants, all with W6 intact: J1 (a mint refusal also dismisses the request) killed in `mintOut` :1852; J2 (grant ignores a challenge refusal) killed in `allowanceOut` :1879; J3 (`ApproveByAssertion` hashes with `VerbMessageHash`) killed in all four by the native positives; J5 (the mint refusal drops its cause) killed in `mintOut` :1854; J6 and J7 (test edits that use the key or approve the mint before the crossing) killed; **J4 survived** (below). `TestOnboardingRequest` 72 PASS lines, race `-count=3` on the four children 12/12. It found O03's separation from V4 start, V4 finish, mint and allowance grant met in both directions for both kinds. Non-blocking: N1 is J4; N2, `released` cannot catch a held lock on the mint and grant routes, which do not take `humanMu`; N3, the crossings do not isolate the domain prefix, because the two live rows also differ in digest, challenge and expiry (decision 7's independent rows); N4, the onboarding-side crossings cannot tell the handler's judge refusal from the store's re-verification (E10(b) leaves that to `confirmReject`); N5, some repeated fixture text and dense conditions.

**Amendment E12** (closes S2e′)
- **(a) J4 goes to row 323d, not into this checkpoint.** Deleting `delete(s.items, challengeHex)` from `allowanceChallengeStore.take` (`host/daemon/surface_allowances.go`) leaves the whole `./host/daemon` package green; the controller reproduced it at `0982fc80` (rc 0, 283 s). The lifecycle test's replay still gets 409, but from the existing-allowance check. The gap predates S2e8, whose contract asks only for a re-prepare, which it does.
- **(b) Kill coordinates** are the ones above, at `0982fc80`. The plan's :1590, :1601, :1650 and :1665 are superseded.
- **(c) S2 is complete. The next pick is row 273 S2h,** per P1 and the 2026-12-15 order. Phase 2a's S3 needs its own sprint plan when it is ordered. That plan inherits: N4 (readiness combination), runner rejudgement at effect time and the single effect (decision 8), judge NB1's prefill and receipt gates, and **A2**: the onboarding test file is at 2,143 lines, so plan the zero-behaviour move of the confirm children to `surface_onboarding_confirm_test.go` before adding to it.
- **(d) Race headroom.** `go test -race -count=10` over `TestOnboardingRequest` took 466 s in the executor fence, whose own limit is 600 s. A later plan that adds children should raise that limit or split the run.
