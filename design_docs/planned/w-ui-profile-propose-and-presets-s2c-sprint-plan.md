# Row 269 Phase 2a · S2c and S2c′ · Confirmation, replay and runner claim

[Design r2](w-ui-profile-propose-and-presets.md) §§2.2–2.2.2, 3.3, 4–7 · [S2](w-ui-profile-propose-and-presets-s2-sprint-plan.md) · [S2b through E16](w-ui-profile-propose-and-presets-s2b-sprint-plan.md) · [Machine plan](sprint_w-ui-profile-propose-and-presets-s2c.json)

Iteration **553** · planner **codex:gpt-6.3-astra** · unattended · detached base `e55832dc1c7946dd3b511199de5bf6a116943e6a` (= local origin/dev).
Previous sprint **S2b″ · S2b8b**, iteration 552, PR #1072, merge `9b4e0327`, 249/250 (V1, V14).

**Exit condition.** At S2c4 both kinds can be confirmed once under credentials schema **14**. A lost reply recovers status. A failed CAS leaves the key and action unchanged. At S2c6 one live owner can claim that work before expiry. S2c′ adds cancellation before claim, recheck and O04 contention tests through S2c9. The authority judges verify only onboarding messages. No HTTP, daemon call, runner dispatch, reservation, file write, allowance change or activation. S2d/e own the guarded routes. This sprint adds no CLI. S3/S5 own live runner integration and effects. Phase 2b owns activation.

## Round 2 (planner, iteration 553)

* **N1, N5.** Follow r2's single credentials migration. Remove the two schema runs and the claim probes that depended on their extra fields. Keep the existing 14/13 migration gates. The 364-line reduction moves the split from confirmation to claim. The first run now covers enrollment.
* **N2, N6.** Make the retry mutant compile by comparing the input digest with itself. Pin the signature and pending-count edits to their exact HEAD sites.
* **N3.** Distinguish zero changes from SQLite trigger and constraint errors in the writer probes.
* **N4.** Hand concurrent readiness publication to S3 as an explicit open question.

## Allocation

One independently green run per row. Count additions plus deletions including tests and repeated edits. Plan at most 225, hard cap 250 each. Rebase **only** the sprint counter at the green S2c6 exit. Both the sum of increments and the clean base diff must fit within each sprint. Check both again before each routing. G and the continuous JSON cumulative never reset.

| Run | Deliverable | Raw production/test | Planned production/test | Lines | Running | Within sprint |
|---|---|---:|---:|---:|---:|---:|
| S2c1 | Transactional key lookup and UV fixture | 44/98 | 47/147 | 194 | 194 | 194 |
| S2c2 | Proof, file, assertion binding and counter consumption | 58/96 | 61/144 | 205 | 399 | 399 |
| S2c3 | Private confirmation UPDATE and site replay | 26/68 | 28/102 | 130 | 529 | 529 |
| S2c4 | Public atomic confirmation, rollback and status replay | 65/102 | 69/153 | 222 | 751 | 751 |
| S2c5 | Transactional heartbeat | 30/74 | 32/111 | 143 | 894 | 894 |
| S2c6 | Owner and revision claim, confirmed expiry | 55/102 | 58/153 | 211 | 1105 | 1105 |
| S2c′ · S2c7 | Cancellation before claim | 28/82 | 30/123 | 153 | 1258 | 153 |
| S2c′ · S2c8 | Read-only authority judges and domain separation | 59/106 | 62/159 | 221 | 1479 | 374 |
| S2c′ · S2c9 | O04 contention, double taps and lost replies | 0/84 raced | 0/194 | 194 | 1673 | 568 |

**1,105/1,150** then **568/1,000** (1,673 overall). Cancellation would take S2c to 1,258. Keep 45 and 432 for variance. No transferable headroom. Re-split whole rows with their guards before exceeding either cap. Stop at a green boundary at 225 if any witness remains. Never trim tests.

### Measured cost

V2–V14 use first-parent numstat excluding **all** of `design_docs/` as requested. Only `*_test.go` counts as test. Match that filter on the budgets too. E6 includes the sketch and inventory. Subtract 87 planned and 72 actual from S2b2, 39 planned and 39 actual from S2b4. Use the routed amendments E2 (+16), E4 (+15), E8 (+4) and E13 (+8, already in JSON) once (V15).

| Merge | Run | Production plan → actual | Factor | Test plan → actual | Factor |
|---|---|---:|---:|---:|---:|
| 011f0973 | S2b1 | 72 → 76 | 1.06 | 90 → 149 | 1.66 |
| 80fadb44 | S2b2 | 18 → 19 | 1.06 | 86 → 145 | 1.69 |
| b9bb9282 | S2b3 | 25 → 20 | 0.80 | 136 → 230 | 1.69 |
| a26e689d | S2b4 | 38 → 24 | 0.63 | 73 → 158 | 2.16 |
| cf14a3d9 | S2b5 | 58 → 53 | 0.91 | 148 → 160 | 1.08 |
| d13bd825 | S2b6 | 84 → 88 | 1.05 | 141 → 162 | 1.15 |
| faf331b6 | S2b7a | 104 → 93 | 0.89 | 116 → 157 | 1.35 |
| 8a7581ae | S2b7b | 0 → 0 | — | 127 → 238 | 1.87 |
| bd0a10f2 | S2b7c | 0 → 0 | — | 97 → 221 | 2.28 |
| b7ec3cc1 | S2b8a1 | 55 → 57 | 1.04 | 155 → 162 | 1.05 |
| e44255eb | S2b8a2 | 63 → 59 | 0.94 | 158 → 191 | 1.21 |
| 4c85f72b | S2b8a3 | 0 → 0 | — | 93 → 84 | 0.90 |
| 9b4e0327 | S2b8b | 0 → 0 | — | 199 → 249 | 1.25 |
| **Sum** | | **517 → 489** | **0.946** | **1619 → 2306** | **1.424** |

Race-bearing tests pooled (7b, 7c, 8a3) cost 543/317 = 1.71×. Budget the high observation 221/97 = 2.28× rounded to **2.3×** per E11(c). Use E12's **1.05×** for production (88/84) and round the pooled test rate up to **1.5×**. Round each product up separately. For example S2c2 costs ceil(58 × 1.05) + ceil(96 × 1.5) = 61 + 144. S2c9 costs ceil(84 × 2.3) = 194. S2c1 costs ceil(44 × 1.05) + ceil(98 × 1.5) = 47 + 147.

Raw shares are estimates. V16 gives 209 + 116 production and 449 + 285 tests across the two analogues. Replace the SSH and wrapper paths with one store-local crypto check and two thin read-only adapters. Reuse the freeze, key and race fixtures. Allow 44 + 58 + 26 + 65 for lookup, proof, SQL and transaction, 30 + 55 + 28 for readiness, claim and cancel, 59 for authority. Budget 98 + 96 + 68 + 102 tests for the four confirmation seams, 74 + 102 + 82 for the runner, 106 for judges and 84 for races. Removing the two schema runs subtracts 164 + 200 from 2,037. Retain the other estimates for re-derivation and precise SQLite diagnostics. The outline's 1,030 is superseded.

## Plan decisions

1. **One credentials migration, already in S2b** (V17–V24, V43). Keep `credentialsSchemaVersion` and `onboardingVersion` at 14 and the 23-column projection unchanged. Store the exact `assertion`, `approved_by` and `confirmed_at` on confirmation, then `owner` and `owner_generation` on claim. Use `signed.PasskeyUse()` for the verified ID and signed counter on the confirmation tx as in operator_cas.go:91–100. For any later replay, recheck or receipt that needs those values, derive them from the exact stored assertion via `ParseAssertionResponse` (RawID) and `ParseAuthData(resp.AuthenticatorData, false)` (SignCount). Parsing confers no authority. Recheck verifies those bytes against current enrollment and uses the resulting proof. The live counter is only a comparison for verification. §3.3 uses confirmation time.
2. **One transaction** (V21–V27). Take a fresh deadline and locked writer after the gesture. Never hold one store budget across an attended typed confirmation. No typed approval here. Begin once, defer rollback, read by ID, check store, revision and retry, fetch the enrolled credential by the response's raw ID on tx, verify against the exact row, then recheck the stored raw file including LF and the frozen identity. Bind the exact assertion and credential before `useApprover` and `usePasskey`. Then CAS state, reread on tx and commit. No nested c.db read. Never take a caller-supplied approver, verified flag or recheck proof. Use one owned assertion copy for proof and persistence. A private result carries the verification tx pointer and the assertion SHA-256. Reject substitution of either. The existing `Binds` alone cannot establish that comparison.
3. **Counter and time** (V21–V25). Preserve S2a's pure 0/0 control and V4. At onboarding consumption require positive signed count even on 0/0 per r2 §2.2. Keep the existing webauthn_credentials range check (V23). Use explicit positive Unix seconds, 1000 creation, 1001 freeze, 1010 confirmation, 1011 claim, 1600 expiry. No sleeps. Keep confirmed_at for §3.3 through every later transition. Compare typed sentinels by `errors.Is`, structured refusal, schema and SQLite causes by `errors.As`. Never infer success from a populated return. E14 applies even to commit errors from request or freeze. No production call to either here. First caller must branch on err before touching any row field.
4. **Retry** (V17, V21, V26). Keep generation 2 at confirmation as in V4. Claim increments to 3. Match action ID, envelope digest and exact assertion on replay before counter use. The original generation remains a valid retry token after claim. Return current status including projected expiry. Never reauthorize, claim or touch last_used_at on replay. A different assertion on the same confirmed ID conflicts. Even after a later valid use on another action an old identical receipt remains readable. Changed draft bytes for one operation still conflict. A due confirmed row projects expired at equality and the existing next successful admission sweep persists terminal_at = expires_at. No new expiry writer.
5. **Runner** (V18, V28). Read the singleton in the claim transaction. Compare the complete expected OperatorOwner and call the existing `Available` with the signed service build, kind and now. Share protocol, owner and ten-second heartbeat. Treat `none` as paused. Test future skew separately. The existing wildcard `both` means V4 start/finish today. Require explicit matching onboarding readiness in this fixture by selecting `WHERE readiness = ?` with the frozen kind. No V4 wildcard grants onboarding. S3 must coordinate actual capability publication without disabling V4. No episode exclusion. The active target stays held through claim. Cancellation here covers unclaimed work. S3 must also arbitrate claimed cancellation against reservation before dispatch.
6. **Judges** (V22–V25, V29). Read-only confirmation preview and runner recheck in `host/authority/judge_onboarding.go` use the current enrollment and the sibling domain. A preview is never a commit prerequisite on reconnect. `JudgeAssertion` takes a mint row, hashes a different message and returns the wrong proof type. A direct substitution cannot compile. Use the executable crossing below. HTTP crossings remain S2e.
7. **Law and effect boundary** (V18, V28, V30–V32). Reuse the checked transition, admission, identity, queue, expiry and runner laws. Keep SQL, crypto, enrollment lookup, field equality and byte codecs at the host boundary. No kernel changes. No independent Go refusal ordering. The positive count is a host precondition for consuming the passkey. The pure verification law stays unchanged. Any new pure policy requires its own contracted sketch, named inline rows, parsed replay and inventory in the same run. Re-estimate before adding one. Keep onboarding DML literal. E16(a) requires the exact writer and edges in the same run. Use separate files for each UPDATE because the gate compares edges by file and verb before matching SQL.

## Checkpoints

Each table maps guard to required assertion and one-line mutant. **N** (default) means a literal required in new code. **H** means a HEAD literal. Each arrow or listed alternative is a separate edit at the indicated site. Names after the test root are exact child paths. Use distinct fixtures per child. Always assert error identity and unchanged raw state on refusal. For writes compare action, evidence, approver, counter and zero effects. For a SQL error propagation branch replace its `return err` with `return nil` (or the same tuple with nil error). Drive the specified SQL fault directly. Never credit another guard, panic, compile error, timeout or unrelated failure. For every direct zero-change probe require errors.Is(err, ErrOperatorConflict) on green. For the indicated wrong-error kills, first assert the exact extended code via `var se *sqlite.Error`, `errors.As(err, &se)` and `se.Code()`, and `!errors.Is(err, ErrOperatorConflict)` on the mutant diagnostic path, then fail for loss of the typed conflict. Reject a generic SQL failure. Confirm unchanged state in both cases (V44).

### S2c1 · First-checkpoint executor contract · Look up the actual enrollment

Base `e55832dc`. Add only two files in package store, **194 planned** (+47 production, +147 test, zero deletions). No caller outside tests, no export, no DML in production, no other test edits. Leave schema, approval, authority and the writer inventory unchanged. Use these signatures and keep each mutant span on one line.

| File | New declarations |
|---|---|
| `host/store/onboarding_proof.go` | `func onboardingApprover(ctx context.Context, tx *sql.Tx, raw []byte) (approval.Approver, error)` |
| `host/store/onboarding_proof_test.go` | `func onboardingProofRig(t *testing.T, kind string) (*Credentials, OnboardingActionRow, *approvaltest.Passkey, []byte)` and `func TestOnboardingEnrollment(t *testing.T)` |

**Read contract (V23, V25, V38, V45).** Cap bytes before parsing. Call `approval.ParseAssertionResponse(raw)` (host/approval/passkey_json.go:15,77–98). On the supplied tx use `tx.QueryRowContext(ctx, query, resp.RawID)`. Follow host/store/passkeys.go:150–155,166–167,177–178 for `scanPasskey(row.Scan, &name, &format, &pub, &enrolled, &used, &revoked)` with strings, []byte, int64 and two sql.NullInt64 values respectively. Use this literal query expression.

```go
const query = `SELECT a.name, a.format, a.public_key, a.enrolled_at, a.last_used_at, a.revoked_at, ` + passkeyColumns +
    ` FROM approvers a JOIN webauthn_credentials w ON w.name = a.name WHERE w.credential_id = ?`
```

Translate only sql.ErrNoRows to ErrApproverUnknown. Propagate parse, scan and `approval.ParseStoredCOSEKey(pub)` errors with a zero approver. Map all facts as in host/authority/judge_verb.go:52–58 using the actual enrollment. Return revocation for the law to judge in S2c2. Never reach outside tx for a second read.

**Reusable rig (V26–27, V45–46).** Each child opens its own file via credentials_test.go:127 with testCtx (mint_requests_test.go:175). Use `onboardingDraftFixture(t, c, kind, 1)` (onboarding_freeze_test.go:28). Call `c.RequestOnboardingDraft(ctx, f.request, 1000)` and `c.FreezeOnboardingDraft(ctx, f.request.ID, 1, f.inputDigest, f.envelope, f.file, f.challenge, 1001)` (onboarding_actions.go:112, onboarding_freeze.go:62). E14 applies at both calls. Fail on error before reading any field, including on commit failure. Require requested generation 2, expiry 1600 and the exact challenge and envelope digest. Enrol two distinct real keys through `c.EnrolPasskey(ctx, a, p)` (passkeys.go:95). Use `approvaltest.NewPasskey(approval.AlgEdDSA, 61)` for mark-mac and seed 62 for a decoy, canonical public keys, 16-byte AAGUIDs, enrolled 900, count 1. Sign `approval.OnboardingActionMessageHash(sha256.Sum256(f.envelope), [32]byte(row.Challenge.V), row.ExpiresAt)` with `key.Assert("http://localhost:7644", "localhost", h, 2)` (host/approval/onboarding_action.go:367 and approvaltest/passkey.go:30,96). Return writer, frozen row, selected authenticator and UV assertion.

**Guard-to-witness map.** Eight exact children. Use the profile rig unless named otherwise. Check errors with errors.Is and zero output on refusal, full independent approval.Approver equality including canonical key on success. Compare ordered raw actions, approvers, webauthn_credentials and zero effects before tx and after rollback (migration14Dump, onboarding_migration_test.go:200). Check each lookup makes no writes even on tx via SQLite total_changes() before and after the call on that same connection. For query, close the tx first. Each N edit is independent. The no-rows mutant keeps the errors import live.

| Child | Guard and witness | Literal one-line mutant |
|---|---|---|
| profile-propose, preset-create | Joined key and tx visibility. Require mark-mac with NULL times mapped to zero, then set last use 950 and revocation 960 for that key only inside tx. Require both exact values on second lookup, same other facts | N `ON w.name = a.name` → `ON w.name <> a.name`. N `RevokedAt: revoked.Int64` → `RevokedAt: 0`. N `LastUsedAt: used.Int64` → `LastUsedAt: 0` |
| max | 16384 bytes with trailing spaces still resolve the selected key | N `len(raw) > approval.MaxPasskeyResponseBytes` → `len(raw) >= approval.MaxPasskeyResponseBytes` |
| over | 16385 bytes padded valid JSON and oversized garbage both yield ErrOperatorInput before parsing | N `len(raw) > approval.MaxPasskeyResponseBytes` → `len(raw) > approval.MaxPasskeyResponseBytes+1` |
| parse | nil, typed y and SSH each give approval.ErrPasskeyResponse | N parse branch `return approval.Approver{}, err` → `return approval.Approver{}, ErrOperatorInput` |
| unknown | Unenrolled raw ID with the two live keys still present gives ErrApproverUnknown | N `WHERE w.credential_id = ?` → `WHERE w.credential_id <> ?`. N `errors.Is(err, sql.ErrNoRows)` → `errors.Is(err, sql.ErrNoRows) && false` |
| query | Rolled-back tx propagates sql.ErrTxDone even with valid input | N scan error branch `return approval.Approver{}, err` → `return approval.Approver{}, nil` |
| key | Replace only the named approver's public key with x'00' on tx. Require approval.ErrCOSEKey | N stored key error branch `return approval.Approver{}, err` → `return approval.Approver{}, nil` |

**Inherited guards (V30–31).** For TestProductionContextRoots insert N `_ = context.Background()` and N `_ = context.WithoutCancel(ctx)` separately at onboardingApprover entry. Require the exact new file and function in the failure. For TestOnboardingTransitionLaw delete H `executions++` at onboarding_transition_drift_test.go:110. Require the full parent to fail at :144 with zero of 200. Run /sites and /abort as specified in G.

**Executor fence.** Set `i=S2c1`, source G below, assign `fence=$(jq -er '.milestones[0].executor_fence' "$j")` and run `eval "$fence"` in the same bash. Require all 30 named roots and their due children including the eight above. Run each exact filter green before its edit, e.g. `go test -count=1 -timeout 25s -run '^TestOnboardingEnrollment$/^unknown$' ./host/store`, then red for the specified assertion and green after restoration. Keep all 200 transition pairs, both abort orientations and `checkOnboardingWriters` at **three** (draft, sweep, freeze, V30). Keep Migration14 M1–M6, Queue, Capacity, Freeze, Proof including E17, preview, both V4 parity sets and all census controls green. Preserve the anchored-filter rule below.

**Commit fence.** Controller runs `"$S/outside-s2.sh" "$TREE" named-s2c1 named-s2a8 v4-parity v4-parity-store context-roots approval store lawratchet semantic-share fmt vet vet-linux compile pure-approval no-mint-judge no-exec-site no-onboarding-caller race build-pair` on the clean overlay with the runner edits below. Save the two green files under `.snap/S2c1/host/store/`. No git writes. Stop before S2c2.

### S2c2 · Verify and consume on tx

`onboarding_proof.go` +61 and `onboarding_proof_test.go` +144. Private `verifyOnboarding` takes ctx, tx, requested row, assertion and now. Strict-decode, obtain S2c1 enrollment, call the V22 confirmation law and return a private bundle of signed proof, enrollment, assertion hash and verifying `*sql.Tx`. Private `consumeOnboarding` takes that bundle, row, raw assertion and now on tx. Recheck file via `decodeOnboardingFreeze` then `matchOnboardingFreeze` with stale false. Compare assertion hash, extract `id, count, ok := signed.PasskeyUse()`, check ok and positive count before signed.Binds, then check credential equality. Mark use with the enrolled name, format and `ap.Passkey.Key.Canonical()`. Advance the counter with `useKey := PasskeyUse{CredentialID: id, SignCount: int64(count)}` passed to usePasskey. Return only `signed.ApprovedBy()` and error for S2c3. Keep the two stages separately callable for substitution probes. Require both stages together on a single tx in production.

TestOnboardingConsumption. Probe directly on tx, observe changes before rollback and unchanged values after. Use the same mutations on the public path at S2c4 where reachable. Change only the selected bundle field. Keep the tx and hash valid for the unsigned probe and check !ok before the count.

| Child | Assertion | One-line edit |
|---|---|---|
| decode, enrollment | Trailing envelope space → ErrOnboardingDecode. Unknown signer → ErrApproverUnknown | N in the respective error return replace `err` with `ErrOperatorInput` |
| digest, time | Flip stored digest → RefuseDigestMismatch. 999 → RefuseClockBehind, 1600 → RefuseExpired | `BytesDigest: sha256.Sum256(row.Envelope.V)` → `BytesDigest: [32]byte(row.Digest.V)`. `Now: now` → `Now: row.CreatedAt` |
| proof | Forged signature plus bad file fails on assertion first. Require approval.ErrBadSignature | N law error return `err` → `ErrOperatorInput`. H passkey_assert.go:105 W14 `; err != nil {` → `; err != nil && false {` |
| challenge, rp, origin | Sign another challenge, RP or origin independently. Require class assertion with ErrChallenge, ErrRPIDHash or ErrOriginMismatch | H passkey_assert.go:79 W6 `cd.Challenge != b64Challenge(h[:])` → `false`, :92 W10 `ad.RPIDHash != sha256.Sum256([]byte(p.RPID))` → `false`, :82 W7 `cd.Origin != p.Origin` → `false` |
| uv, backup | Clear 0x04 or set 0x08 before signing. Require ErrUserVerification or ErrBackupEligibility | H passkey_assert.go:98 W12 `!ad.UV` → `false`, :101 W13 `ad.BE != p.BackupEligible` → `false` |
| revoked, future, equal | At verification alone require class approver with ErrApproverRevoked or ErrApproverClockBehind, then class counter with approval.ErrSignCountRegression on 2/2 | H signed.go:85 `a.RevokedAt != 0` → `false`, :88 `admit.Now < a.EnrolledAt` → `false`, onboarding_signed.go:109 `ad.SignCount <= p.SignCount` → `ad.SignCount < p.SignCount` |
| file, identity | Correct proof plus altered file → errFreezeTag. Altered target column → class identity | H onboarding_freeze.go:33 `a.Artifact != tag` → `a.Artifact != tag && false`. N decode error replace `err` with `ErrOperatorInput`. N match call error test `err != nil` → `err != nil && false` |
| binds | Substitute a different challenge after verification, require BindingError.Field challenge | N `signed.Binds(a, [32]byte(row.Challenge.V), row.ExpiresAt)` call's `err != nil` → `err != nil && false` |
| transaction | Verify on tx A, roll it back, then consume otherwise identical input on tx B. Require approval.ErrNotVerified, untouched enrollment and counter on B | `proof.tx != tx` → `false` |
| assertion, credential | Add one JSON space after verification or substitute enrollment credential only. Require approval.ErrNotVerified before any last-use write | `sha256.Sum256(raw) != proof.hash` → `false`, `!bytes.Equal(id, ap.Passkey.CredentialID)` → `!bytes.Equal(id, ap.Passkey.CredentialID) && false` |
| unsigned, zero | Zero proof fails approval.ErrNotVerified. Signed 0/0 fails store.ErrSignCountRegression before SQL | Check PasskeyUse before Binds. `if !ok {` → `if !ok && false {` with a distinct count-zero cause next. `if count == 0 {` → `if false {` |
| use | Revoke after verification within the test tx → store.ErrApproverRevoked, no advance | `if err := useApprover(ctx, tx, use, now); err != nil {` → `if err := useApprover(ctx, tx, use, now); err != nil && false {` |
| counter, advance | Set enrolled counter to 2 between stages → store.ErrSignCountRegression. Valid control sees 2 and last_used_at 1010 on tx. Rollback restores 1 and NULL | `if err := usePasskey(ctx, tx, ap.Name, useKey); err != nil {` → `if err := usePasskey(ctx, tx, ap.Name, useKey); err != nil && false {`. Separately replace that line with `if err := func(PasskeyUse) error { return nil }(useKey); err != nil {` |

### S2c3 · Private confirmation writer

`onboarding_confirm.go` +28, `onboarding_confirm_test.go` +96, `onboarding_transition_drift_test.go` +6. Add `confirmOnboardingCAS` on tx using operatorChangedOne. Only the private writer and its tests. In all three writer runs register the displayed normalized SQL **verbatim** in expected at :176, with actual source line, file and listed edges. Require /sites red independently on each key edit and on SET destination changed to `'failed'`. Every UPDATE has a top-level `id = ?`. Register (onboarding_confirm.go, confirmed, [requested]), (onboarding_claim.go, claimed, [confirmed]) and (onboarding_cancel.go, cancelled, [confirmed, draft, requested]) at their own checkpoints. At S2c4 keep the writer line fixed or account for any import-driven line shift in the same run's /sites expectation and budget. Use literal string SQL with no trailing semicolon.

```sql
UPDATE onboarding_actions SET state = 'confirmed', assertion = ?, approved_by = ?, confirmed_at = ?
WHERE id = ? AND state = 'requested' AND generation = ? AND digest = ? AND created_at <= ? AND expires_at > ?
```

Edge requested → confirmed. TestOnboardingConfirmationCAS drives the real writer directly on rolled-back transactions. Every miss requires ErrOperatorConflict and preserved bytes. Use matching values in every other clause. A trigger error on a relaxed predicate is distinct from typed zero changes.

| Child | Assertion | One-line edit |
|---|---|---|
| exact | 1000 and 1599 succeed. Compare assertion bytes, signer, reparsed credential and signed count, time, generation 2 and untouched frozen fields on tx | Bind `raw, by, now, cas.ID` → `raw[:len(raw)-1], by, now, cas.ID`. Separately `by, now,` → `by, now-1,` |
| key, state | Absent ID, then cancelled frozen row at its current revision. Relaxed state hits transition ABORT 1811 with `!errors.Is(err, ErrOperatorConflict)` | `id = ?` → `id <> ?`, `state = 'requested'` → `state IN ('requested','cancelled')` |
| revision, digest | Lower revision or flipped digest | `generation = ?` → `generation >= ?`, `digest = ?` → `digest <> ?` |
| early, due | 999 and 1600 miss | `created_at <= ?` → `created_at <= ? + 1`, `expires_at > ?` → `expires_at >= ?` |
| ignore, abort | Fixture BEFORE UPDATE raises IGNORE → conflict, ABORT → SQLite 1811 with fixture marker and !errors.Is(err, ErrOperatorConflict) | `return operatorChangedOne(res, err)` → `_ = res; return err`, separately → `_, _ = res, err; return nil` |

### S2c4 · Atomic confirmation and replay

`onboarding_confirm.go` +69, `onboarding_confirm_test.go` +153. Add `func (c *Credentials) ConfirmOnboarding(ctx context.Context, cas OperatorCAS, assertion []byte, now int64) (OnboardingActionRow, error)`. Use a shared private `beginOnboardingWrite` for `c.onboardingAccess(ctx)` (deadline and floor 14, V26), lock and BeginTx. Shared `onboardingWriteRow` reads by id, propagates scan errors and checks lock path. Verify expected digest before replay. On fresh work check explicit swept state and expiry before requested, then generation and fixed digest/challenge lengths before array conversion. A cancelled row never projects expired. Prefer `bytes.Equal` with cas.Digest[:] for digest length. DDL permits NULL on a draft. Snapshot the bounded assertion once for fresh verification and persistence. Use S2c2 then S2c3, reread via tx. On new work return `row, tx.Commit()`. Any error means no usable result. Replay returns the existing projection under deferred rollback. No consumer may read a row on any error.

TestOnboardingConfirmation children below. Build fault triggers in disposable fixtures only. To change frozen columns first remove the specific immutability trigger in a private copy. Keep the transition trigger live. Check both raw values and typed diagnostics. For each new write method replay access, missing and foreign cases on its own public path. For each use a cancelled context with deadline before BeginTx and require context.Canceled. At the begin helper change `return c.db.BeginTx(ctx, nil)` to `return c.db.BeginTx(context.WithoutCancel(ctx), nil)` in an isolated mutant only (V41). Use the same handle with a live context as the positive control. Test already-closed or cancelled tx reads directly. Wrap scan errors without losing their cause. For each keyed read change `WHERE id = ?` to `WHERE id <> ?` on a successful single-row fixture. Require the precise missing-row error in place of success. Mutate the lookup and reread separately if they have separate literals.

| Child | Assertion | One-line edit |
|---|---|---|
| deadline, old, reader, begin | ErrNoDeadline, actual 13 Need 14 (V46), ErrOperatorInput, context.Canceled | N deadline error return `return nil, err` → `return nil, ErrOperatorInput`, H onboarding_actions.go:36 `c.version < onboardingVersion` → `c.version < onboardingVersion-1`, lockless `return nil, ErrOperatorInput` → `return nil, ErrOperatorConflict`, method begin error replace `err` with `ErrOperatorInput` |
| missing, foreign, digest | Missing typed, foreign locked path input, different digest conflicts even on replay | H onboarding_actions.go:48 `err = ErrOperatorMissing` → `err = sql.ErrNoRows`. N `row.Store != c.lock.dbPath` → `false`, `!bytes.Equal(row.Digest.V, cas.Digest[:])` → `false` |
| state, generation, due | Cancelled, stale revision, equality. Use bad assertion too, require conflict, conflict, expired before parse | `row.State != "requested"` → `false`, `row.Generation != cas.Generation` → `false`, `onboardingExpired(row.State, row.ExpiresAt, now)` → `onboardingExpired(row.State, row.ExpiresAt, now-1)` on the fresh path |
| challenge | Fixture with 33 bytes and original prefix using test-only ignored CHECKs. Restore CHECKs. Require ErrOperatorInput | `len(row.Challenge.V) != 32` → `len(row.Challenge.V) < 32` |
| invalid, swapped | Bad signature keeps assertion class. Change file through a fixture without immutable-review trigger → errFreezeTag | At verify and consume error returns independently replace `err` with `ErrOperatorInput` |
| profile-propose, preset-create | Valid 1010. After reopen exact confirmed row, time, signer, reparsed ID and count 2, live counter 2, NULL owner and last_used_at 1010. Mutate input and returned buffers independently | Repeat S2c2 skip-advance. `return row, tx.Commit()` → `return row, nil`. Change state write argument `raw` → `row.Artifact.V` |
| split | Correct proof, still one live verification tx at consumption. Require durable confirmation and count 2 | Insert `if err := tx.Commit(); err == nil { tx, err = c.db.BeginTx(ctx, nil); if err != nil { return OnboardingActionRow{}, err }; defer tx.Rollback() }` immediately **after verification, before consumption**. Require ErrNotVerified in place of success |
| rollback | BEFORE UPDATE OF approved_by raises ABORT **only when** the live key has reached 2 on tx. Require 1811 and marker, !errors.Is(err, ErrOperatorConflict), then raw requested, NULL approval and last use, counter 1 after reopen | Immediately before state CAS insert `if err := tx.Commit(); err == nil { tx, err = c.db.BeginTx(ctx, nil); if err != nil { return OnboardingActionRow{}, err }; defer tx.Rollback() }` on one line. The injected second tx still reaches the trigger. Require the persisted counter assertion to fire |
| ignore, reread | IGNORE → typed conflict and complete rollback. AFTER UPDATE fixture deletes the action → reread ErrOperatorMissing, rollback restores it | State CAS error return replace `err` with `nil`. Reread error return replace `err` with `nil` separately |
| repeat, changed, expired | Reopen and replay at 1020 gives identical row, no re-use. A trailing space conflicts. Advance the same key on a second action of the other kind before another retry. Require the original bytes, reparsed ID and count 2 and unchanged higher live count. At 1600 return projected expiry without a write | `if row.Assertion.Valid {` → `if false {`, `!bytes.Equal(row.Assertion.V, assertion)` → `false`, on replay `onboardingExpired(row.State, row.ExpiresAt, now)` → `onboardingExpired(row.State, row.ExpiresAt, now-1)` |

For `state` keep generation and digest current. Add a swept unconfirmed row to `due`. Check `row.State == "expired"` → `false` with that fixture and now 1599. Test fresh clock 999 via admission (RefuseClockBehind). Confirm error propagation on each shared scan and method lookup by substituting `ErrOperatorInput` for the returned `err` on `missing`. Use the same typed call-site edits at S2c6–7. No second transaction for proof, lookup or counter.

### S2c5 · Shared heartbeat on tx

`onboarding_runner.go` +32, `onboarding_claim_test.go` +111. Begin TestOnboardingClaim/runner. Private `onboardingRunner` takes ctx, tx, expected owner, strict decoded action and now. Read owner, generation, protocol, build, readiness and seen_at from operator_runner_state by exact readiness, the only row by singleton PK. Map sql.ErrNoRows to ErrOperatorRunner. Propagate other errors. Require complete owner equality and h.Available(a.Service.Build, a.Kind, now). Fixtures use PutOperatorHeartbeat and transaction-local edits for impossible refreshes. Each negative has a positive neighbor, e.g. fresh at age 9 and stale at 10. Run TestOperatorDerivationLaws and TestOperatorRunnerUnavailable too.

| Child under runner | Assertion | One-line edit |
|---|---|---|
| absent, fault | No row → ErrOperatorRunner, closed tx → sql.ErrTxDone | N `errors.Is(err, sql.ErrNoRows)` → `errors.Is(err, sql.ErrNoRows) && false`, query fault `return err` → `return ErrOperatorRunner` |
| paused, kind, wildcard | none, opposite kind, both refuse. Require no row selected even when h.Available accepts both | N `WHERE readiness = ?` → `WHERE readiness <> ?` on wildcard. For none and other kind use `WHERE readiness = ?` → `WHERE readiness <> ?` with a direct selection assertion as below |
| owner, generation | Different nonce alone or expected generation alone refuses | `h.Owner != runner` → `h.Owner.Generation != runner.Generation`, then → `h.Owner.Nonce != runner.Nonce` |
| stale, skew | Age 10, future by 1 refuse | H operator_runner.go:27 `h.SeenAt > now-10` → `h.SeenAt >= now-10`, `h.SeenAt <= now` → `h.SeenAt <= now+1` |
| protocol, build | Protocol 2, different executable refuse | H operator_runner.go:25 `h.Protocol == OperatorRunnerProtocol` → `true`, `h.Build == build` → `true` |
| empty, zero | Matching but empty nonce or generation 0 refuse | H operator_runner.go:26 `h.Owner.Nonce != ""` → `true`, `h.Owner.Generation > 0` → `h.Owner.Generation >= 0` |
| fresh, now | Each kind accepts its own readiness at ages 9 and 0 | H operator_runner.go:27 `now-10` → `now-9`, `h.SeenAt <= now` → `h.SeenAt < now` |

For `paused` and `kind` a changed selection alone is masked by Available. Keep the SELECT in a literal constant. Drive it directly in the same child, expect sql.ErrNoRows. Also pass the complete heartbeat to Available and require false. H operator_runner.go:28 `h.Readiness == kind` → `true`. The separate public-path call-site edit at S2c6 must lose the refusal. No sleep or second heartbeat handle in production.

### S2c6 · Claim and expiry

`onboarding_claim.go` +58, `onboarding_claim_test.go` +147, `onboarding_transition_drift_test.go` +6.
Add `func (c *Credentials) ClaimOnboarding(ctx context.Context, cas OperatorCAS, runner OperatorOwner, now int64) error`. Use the S2c4 shared begin/lookup. Refuse due or swept before readiness. Only confirmed can proceed. Strict decode the envelope and compare its hash to cas.Digest. Use the heartbeat in this tx and persist the supplied matching owner. State CHECK already excludes an owner on confirmed. Require operatorChangedOne, then commit. Never reclaim.

```sql
UPDATE onboarding_actions SET state = 'claimed', owner = ?, owner_generation = ?, generation = generation + 1
WHERE id = ? AND state = 'confirmed' AND generation = ? AND digest = ? AND confirmed_at <= ? AND expires_at > ?
```

Edge confirmed → claimed. TestOnboardingClaim/claim. Reuse S2c3 direct writer approach for every WHERE predicate, plus public method probes. Propagate SQL errors. An expired refusal never commits a claim. Publish a fresh heartbeat for each probe at its own clock, including 1009 on the early case. Do not mask the time predicate with stale readiness. Use TestOnboardingClaim/runner as public-path cases too. A SELECT fault on the closed helper stays a direct probe.

| Child under claim | Assertion | One-line edit |
|---|---|---|
| deadline, old, reader, begin, missing, foreign | S2c4 access matrix | Same S2c4 edits on shared helpers and claim returns, one at a time |
| swept, expiry | Project expired at 1600, persisted confirmed until successful retry sweeps. Swept stays expired even with earlier injected clock | `row.State == "expired"` → `false`, `onboardingExpired(row.State, row.ExpiresAt, now)` → `false`, H onboarding_actions.go:90 `expires_at <= ?` → `expires_at < ?` |
| cancelled, requested | Even with current revision and missing heartbeat, conflict before readiness | `row.State != "confirmed"` → `false` on cancelled previously confirmed and requested separately. Use ready owner for the direct SQL test |
| decode, hash | Malformed envelope → ErrOnboardingDecode. Changed canonical bytes with original digest → conflict | Decode error return `err` → `ErrOperatorConflict`, `sha256.Sum256(row.Envelope.V) != cas.Digest` → `sha256.Sum256(row.Envelope.V) != cas.Digest && false` |
| key, revision, digest, state | Direct zero changes under wrong ID, lower revision, flipped digest or exact cancelled revision. Use cancelled after confirmation at current generation for state. Relaxation hits transition ABORT 1811 with `!errors.Is(err, ErrOperatorConflict)`. Public conflicts except absent ID | `id = ?` → `id <> ?`, `generation = ?` → `generation >= ?`, `digest = ?` → `digest <> ?`, `state = 'confirmed'` → `state IN ('confirmed','cancelled')` |
| early, due | Direct miss before 1010 and at 1600 with valid heartbeat. Public conflict and expiry respectively | `confirmed_at <= ?` → `confirmed_at <= ? + 1`, `expires_at > ?` → `expires_at >= ?` |
| offline, ignore | Absent runner refuses, BEFORE UPDATE IGNORE gives conflict even with good runner | `if err := onboardingRunner(ctx, tx, runner, a, now); err != nil {` → `if err := onboardingRunner(ctx, tx, runner, a, now); err != nil && false {`. Changed-one error `return err` → `return nil` |
| profile-propose, preset-create | Each claimed once at 1599, exact owner/generation and unchanged confirmed_at on reopen, generation 3, proof unchanged. A retry even with current revision conflicts | `runner.Nonce, runner.Generation, cas.ID,` → `runner.Nonce, runner.Generation+1, cas.ID,`, `generation = generation + 1` → `generation = generation`, `return tx.Commit()` → `return nil` |

The public digest mismatch trips the hash check before SQL. The direct digest edit must still fail on its own. Vary only the SQL argument in that drive. Exercise the method's changed-one guard by IGNORE. A race on the one-connection pool cannot replace this test.

### S2c7 · Cancel before claim

`onboarding_cancel.go` +30, `onboarding_claim_test.go` +117, `onboarding_transition_drift_test.go` +6.
Add `func (c *Credentials) CancelOnboarding(ctx context.Context, id string, generation, now int64) error`. Use shared begin and keyed lookup (store identity), one changed row and commit. The controller of a future attended UI supplies the observed generation. No route here. No owner release after claim. Use one literal statement.

```sql
UPDATE onboarding_actions SET state = 'cancelled', terminal_at = ?, generation = generation + 1
WHERE id = ? AND state IN ('draft','requested','confirmed') AND generation = ? AND created_at <= ? AND expires_at > ?
```

Edges confirmed, draft, requested → cancelled (sorted). TestOnboardingClaim/cancel.

| Child under cancel | Assertion | One-line edit |
|---|---|---|
| deadline, old, reader, begin, missing, foreign | Shared access and keyed lookup as S2c4 | S2c4 edits on shared helpers and cancel returns |
| draft, requested, confirmed | Cancel each live state at 1599, retain evidence, operation, terminal second and revision +1. Claim refuses | Delete `'draft',`, `'requested',` or `,'confirmed'` independently in IN. `terminal_at = ?` → `terminal_at = ? - 1` |
| key, stale | Direct absent key and lower generation affect zero | `id = ?` → `id <> ?`, `generation = ?` → `generation >= ?` |
| early, due | 999 and 1600 typed conflict, no change | `created_at <= ?` → `created_at <= ? + 1`, `expires_at > ?` → `expires_at >= ?` |
| claimed, ignore | Claimed at current generation stays owned. Relaxation permits the transition but hits owner CHECK 275 with `!errors.Is(err, ErrOperatorConflict)`. BEFORE UPDATE IGNORE yields conflict | `'requested','confirmed'` → `'requested','confirmed','claimed'`. Changed-one error `return err` → `return nil` |
| retained | Reopen after confirmed cancellation. Identical proof retry returns cancelled without touching use | `return tx.Commit()` → `return nil` |

### S2c8 · Read-only authority judges

`host/authority/judge_onboarding.go` +62, `host/authority/judge_onboarding_test.go` +159. Provide `JudgeOnboardingAction(ctx context.Context, ro *store.Credentials, row store.OnboardingActionRow, raw []byte, now int64)` and `RecheckOnboardingAction(ctx context.Context, ro *store.Credentials, a approval.OnboardingAction, challenge [32]byte, expiry, now int64, raw []byte, by string)`, both returning `(*approval.SignedOnboardingAction, error)`. Neither takes an approver. No proof transport interface to the writer. Parse only passkeys. Use passkeyApprover and JudgeError steps. Judge the requested row, validating lengths before conversions. The recheck takes the runner's independently frozen inputs. Match exact signer. Neither writes. S3 must compare the evidence, status, claim, file, service and filesystem again before each effect.

TestOnboardingJudge. Reuse jgRig, jgPasskey, ojOpen, jgExec and boundedTestContext. Build canonical profile and preset actions with a multiline review. Verify unchanged counter and last use on both success and refusal. Require nil proof on every error.

| Child | Assertion | One-line edit |
|---|---|---|
| profile-propose, preset-create | Correct UV proof binds, signer webauthn:mark-mac, counter 2. Require nil error | N insert `if _, err := JudgeAssertion(ctx, ro, store.MintRequestRow{}, raw, now); err != nil { return nil, err }` before confirmation. Valid sibling now fails at request. Also require no-mint-judge red |
| mint, allowance, start, finish | Same enrollment signs the other prefixes over equal digest, challenge and expiry. Each fails ErrChallenge | H passkey_assert.go:79 W6 `cd.Challenge != b64Challenge(h[:])` → `false`. Use the shared mint-shaped fixture twice with distinct payload digests for grant and mint |
| shape, length, consumed | Strict decode rejects trailing space. Short/long digest and challenge refuse before conversion. Cancelled gives RefuseConsumed | N `approval.DecodeOnboardingAction(row.Envelope.V)` → `approval.DecodeOnboardingAction(append(row.Envelope.V, ' '))` on positive. For shape replace decode error cause with `approval.ErrNotVerified`. `len(row.Digest.V) != 32` → `len(row.Digest.V) < 32` and likewise for Challenge with 33 bytes. `Consumed: row.State != "requested"` → `Consumed: false` |
| parse, unknown, closed, key | SSH, typed and empty fail parse. Unknown, closed ro, invalid COSE give exact steps | N `Step: JudgeStepParse` → `Step: JudgeStepLaw`. In lookup error return `return nil, err` → `return nil, ErrNotEnrolled`. H judge_verb.go:47,54 replace `JudgeStepStore` and `JudgeStepStoredKey` with `JudgeStepLaw` inside passkeyApprover independently |
| counter, revoked, expiry | Equal counter, revoked and exact expiry fail at law with precise causes | N law return `Step: JudgeStepLaw` → `Step: JudgeStepParse`, H judge_verb.go:56 `RevokedAt: a.RevokedAt` → `RevokedAt: 0`, N `Now: now` → `Now: row.CreatedAt` on confirmation |
| recheck, signer | Current counter 2 or later accepts 2 only for stored signer. Require PasskeyUse on reverified stored bytes to return original ID and count 2 even when live count is higher. Different or absent signer fails ErrOperatorApprover | N `s.ApprovedBy() != by` → `false`, recheck `return s, nil` → `return nil, nil` |
| moved, forged, late, lost | Newly revoked, altered frozen action, equality and counter still 1 give revocation, challenge, expiry and ErrOperatorCounter. Repeat unknown key on recheck | N replace recheck law error with `return nil, ErrOperatorApprover`, `Now: now` → `Now: expiry - 1`, H onboarding_signed.go:111 `ad.SignCount > p.SignCount` → `false`, N recheck lookup error `return nil, err` → `return nil, ErrOperatorApprover` |

### S2c9 · O04 reconnect and races

`onboarding_claim_test.go` +194 only. TestOnboardingClaim/reconnect. For each kind run sequential and simultaneous taps with `raceTwo`, one writer and independent testCtx deadlines. Install fixture AFTER UPDATE counters for sign_count, confirmed and claimed, **before** the calls. Check trigger counts independently of final values and read on reopen. Trigger rows only in the disposable DB. No ledger in production. Run both modes on request, confirmation and claim. Collect errors and returned rows in separate slots, then assert after raceTwo joins. Run both kinds inside each child.

| Child under reconnect | Assertion | One-line edit |
|---|---|---|
| sequential, race | Model the dropped POST result at the store. Run two requests for the same operation with different candidate IDs. Retry after reopen and recover the original ID. Freeze once, double confirm. Reopen after losing confirmation reply, retry. Race identical claims, retry after lost reply. Two confirms return same row, only one claim succeeds. Verify 1 action, 1 confirm, 1 key use, 1 claim, 0 effects. Reconfirm after claim returns claimed | H onboarding_actions.go:163 `case "link":` → `case "never":`. N S2c4 insert `_, _ = tx.ExecContext(ctx, "UPDATE webauthn_credentials SET sign_count = sign_count"); _ = tx.Commit()` before returning an identical replay. Require a second trigger event for mark-mac even if the decoy also fires. N S2c6 insert `if row.State == "claimed" { return nil }` before state check |
| changed | One altered input byte with same operation conflicts. Same confirmed ID, changed assertion conflicts | H onboarding_actions.go:148 `bytes.Equal(row.InputDigest, sum[:])` → `bytes.Equal(row.InputDigest, row.InputDigest)`. N S2c4 `!bytes.Equal(row.Assertion.V, assertion)` → `false` |
| target | Competing operation conflicts while claimed, distinct destination allowed. Require UNIQUE backstop via direct insert as well. Bypassing targetBusy reaches UNIQUE 2067 with `!errors.Is(err, ErrOperatorConflict)`. The direct duplicate must also give 2067 | H onboarding_actions.go:162 `idBusy \|\| targetBusy` → `idBusy \|\| (false && targetBusy)`. H onboarding_schema.sql:42 `CREATE UNIQUE INDEX onboarding_active_target` → `CREATE INDEX onboarding_active_target` |
| cap | 15 V4 plus 1 confirmed refuse #17, retry links. Actual claim frees the slot but retains target | H onboarding_queue.go:15 `pending >= 16` → `pending > 16`. H onboarding_queue.go:45 in the count subquery insert `,'claimed'` immediately after `'confirmed'` before `) AND expires_at > ?`, changing `IN ('draft','requested','confirmed')` → `IN ('draft','requested','confirmed','claimed')` |
| cancel-first, claim-first, duel | Ordered and raced cancellation vs claim at same generation, exactly one success. Loser conflict, one matching durable status and no effect | N S2c7 change changed-one error `return err` → `return nil` on claim-first. N S2c6 `row.State != "confirmed"` refusal `return ErrOperatorConflict` → `return nil` on cancel-first. On duel at 1011 insert `if now == 1011 { return ErrOperatorConflict }` before the claim commit and the cancel commit as separate ordered controls |

A forced winner in an uncoordinated race is a vacuous mutant. For duel itself pass a marked test context only to both competitors on an already confirmed fixture. Insert `if ctx.Value("duel") != nil { return nil, ErrOperatorConflict }` in beginOnboardingWrite. Require the ordered production kills as well. O04's single delivered effect needs S3/S5. Here the exact count is zero.

## Oracle handoff

| Oracle | Owners |
|---|---|
| O03 | S2a proof and E17 stay live. S2c1–4 own current enrollment, assertion/file binding, single counter advance, rollback and status replay. S2c8 owns the judge boundary. S2e owns actual HTTP crossings with allowance, mint, start and finish. S3/S5 own pre-effect rejudgement at dispatch. |
| O04 | Retain S2b admission, sweeps and cap. S2c4 kills split transactions. S2c5–7 and S2c9 own readiness, cancel, expiry, lost replies and one claim. S2d/e must repeat over transport. S3/S5 witness one effect and pre-reservation cancellation. |
| O12 | Every checkpoint runs the real parsed refusal, queue and transition rows and operator runner replay. S2c3/6/7 own extra writer sites. Keep S2b3 migration parity live. Keep O02 inert review. S2d owns request guards and S3/S5 own O05–07, O11 and O13. |

**S3 open question · simultaneous runner readiness (N4, V28, V47).** How will the single runner publish onboarding readiness while preserving V4 start and finish? `host/store/operator_schema.sql:34–41` fixes one row with a single readiness string and no CHECK on that field. V4's `both` and the S2c5 exact frozen kind cannot be advertised together. S3 must resolve and test coexistence before dispatch without disabling V4 or treating its wildcard as onboarding authority.

## Censuses and CI fan-out

* V17–V20, V30–V32. Credentials 14, 17 tables unchanged. Three action writers → four at S2c3 → five at S2c6 → six at S2c7. Preserve every CHECK, both immutable triggers, the 1811 abort and exact matrix. Old schema remains usable on existing paths. Keep the 12 child-first drops.
* 500 production Go files → 506 (+5 store, +1 authority). Keep 67 named roots, Background 70, TODO 0, WithoutCancel 7, six allowed reproducers. No new roots. Any new store Background or WithoutCancel requires a same-run census review and pin update before routing. Repeat S2c1's two context mutations in scan copies.
* Policy files 71 → 76. Exemptions 101, bindings 31, bound laws 203, unbound and Go-only 0. No new exemption. Keep the six onboarding proofs and all 186 inline identities (5 + 20 + 41 + 100 + 8 + 12). On any law edit first load the pin's prompt. Require ai-check, verify and test from design_docs, zero failed, skipped, inconclusive or missing names. Delete a required proof and inline row separately to witness the manifests. For machine evidence require every named test and proof result and reject zero matches. Keep the kernel floor. No new process site.
* Keep all four CI jobs, including the independent race and real-binary jobs. No workflow edit. Recheck base and candidate separately on any unrelated red. Record the exact test and load. A blocked socket, lock or permission is **UNINFORMATIVE UNDER SANDBOX**. The controller reruns load-bearing premises outside.

## Run contract and fences

One executor run per checkpoint, at most 30 minutes. Resolve lane at routing. No git writes. Save all cumulative green files at `.snap/<checkpoint>/<repo path>`. The controller measures each overlay against its predecessor and its own sprint base using `git diff --no-index --numstat` on clean extracts, including additions, deletions and new files. Exclude snapshots and the trial from whole-tree checks. Use clean tracked trees for semantic-share reporting. Only disposable fixtures under the worktree. Never seed a watched path, home directory, shared log or database. Observe SHA-256 and line count on both sides, recording absence explicitly.

**Executor G.** From tree root in bash use the following environment. Leave GOCACHE inherited. The JSON executor_fence is the exact expanded command list for each run. Set `i` to the milestone ID.

```sh
set -eo pipefail
export PATH=/opt/homebrew/bin:$PATH
unset GOFLAGS
export PIN="$HOME/.pinned-ailang/v1.0.0/ailang"
export AILANG_BIN="$PIN" WORLD_PKG_AILANG_BIN="$PIN" WORLD_TOOL_AILANG_BIN="$PIN"
mkdir -p .snap
export TMPDIR="$(mktemp -d "$PWD/.snap/.s2c.XXXXXXXX")"
export AILANG_STATE_DIR="$TMPDIR/state" AILANG_CACHE_DIR="$TMPDIR/cache"
mkdir -p "$AILANG_STATE_DIR" "$AILANG_CACHE_DIR"
j=design_docs/planned/sprint_w-ui-profile-propose-and-presets-s2c.json
names=$(jq -ce --arg i "$i" '.milestones[] | select(.id==$i) | .required_families |
  map(if startswith("Test") then . else "TestOnboardingProof/"+. end) | select(length>67)' "$j")
onboarding_gate() {
  go test -count=1 -timeout 280s -json -run "^$1$" "$2" > "$TMPDIR/$1.jsonl" || return 1
  jq -se --arg n "$1" --argjson f "$names" '
    . as $e | all(([$n]+[$f[]|select(startswith($n+"/"))])[];
      . as $k | [$e[]|select(.Test==$k and (.Action=="pass" or .Action=="skip" or .Action=="fail"))|.Action]==["pass"])' "$TMPDIR/$1.jsonl"
}
```

Require clean gofmt on touched Go, both vets, test compilation, lawratchet, semantic_share --check, all S2b8b named roots and families including E17, preview, migration, production surface, deadline census and all due new parents and children. Inspect all 200 pair names too. Require the exact JSON terminal record for each name. Preserve the gate even for a missing root. Every mutation runs alone against green in a disposable copy. For a compile-time-invalid substitution use the specified executable alternative. Do not accept it as a kill. Require the specified child and diagnostic, restore byte-for-byte (hash and lines), rerun green. Never count a skip, crash, compiler failure, timeout or unrelated failure as a kill. Never weaken a parent assertion to accommodate anchored filters. For TestOnboardingTransitionLaw only the full parent or the three exact filters at :140 are valid for focused work. Delete `executions++` at :110 and require :144 on the full run. No zero-execution escape.

**Commit fences.** Run `"$S/outside-s2.sh" "$TREE" named-s2cN` with the additional legs in Gc and the table. Use the actual numeric suffix. Run the exact commit_fence from the JSON for each milestone. The machine commit_fence gives each full list.

Gc = `named-s2a8 v4-parity v4-parity-store context-roots approval store lawratchet semantic-share fmt vet vet-linux compile pure-approval no-mint-judge no-exec-site no-onboarding-caller race build-pair`.
M = `verifygate ripple authority daemon cmdworldd older-reader`. U = M plus `verify_ail broker-guard boundary build all`. Both exits require the full union. Retain the same full fence at public confirmation (S2c4). Before routing S2c1 the controller repeats V1–V37 and rechecks the HEAD cites in V38–V47 and runs Gc and U on the clean base with named-s2b8b and the current 14/13 probe. Keep the independent named broker guard, full `verify_ail`, `go build ./...`, `go test -count=1 ./host/verifygate` and `go test -count=1 -timeout 1450s ./...` outside. Remove repeated legs within a call.

| Checkpoint | executor_fence in addition to prior G | commit_fence after named leg |
|---|---|---|
| S2c1 | G + TestOnboardingEnrollment | Gc |
| S2c2 | TestOnboardingConsumption | Gc |
| S2c3 | TestOnboardingConfirmationCAS, /sites 4 | Gc |
| S2c4 | TestOnboardingConfirmation | Gc + U |
| S2c5 | TestOnboardingClaim/runner, TestOperatorRunnerUnavailable | Gc |
| S2c6 | /claim and /sites 5 | Gc + U |
| S2c7 | /cancel and /sites 6 | Gc |
| S2c8 | TestOnboardingJudge and mint control, include authority in vet and compile | Gc + authority |
| S2c9 | /reconnect | Gc + U |

**Controller runner edits** (V33–V36). These are specifications. Re-pin BASE_SHA, S and PIN, hash the runner, bound each leg with bounded.py and record load and all sub-leg statuses. Keep positive and injected negative controls in disposable copies. Every new or changed route guard in the runner needs a positive predecessor or candidate and a failing copy.

* Add each `named-s2cN` from `named-s2b8b`. Save L before gate rebinds leg. Extend families() to named-s2c*. Preserve all eight Proof children, complete store set, preview and SKETCH_WANT=s2b4. Add cumulative JSON family checks from the machine plan under each root (including C1–4), with authority in its own package from S2c8. Require missing new names on predecessor with positive prior roots. Extend race to the same due onboarding names via `go test -race -count=1 -timeout 1150s -json -run '^TestOnboarding' ./host/store` and authority from S2c8. Reject race warnings. Retain the 20 + 6 and 13 V4 checks.
* Add all new Go files to TOUCHED and include judge_onboarding.go in no-exec-site. Leave daemon.go untouched. Keep pure-approval and no-mint-judge unchanged. Require live controls at V35. Inject `exec.Command("probe")`, approval `"os"` and `JudgeAssertion` separately into covered files. Require the instrument to reject each without running the edit. The judge route mutant also needs its behavioral kill.
* **no-onboarding-caller.** The current three exported methods remain declaration-only. Neither the new store proof call nor the judge matches that old API regex. The private freeze rule **does** block reuse. From S2c2 allow exactly one call each to decodeOnboardingFreeze and matchOnboardingFreeze in onboarding_proof.go. Still forbid other outside references to those names, freezeOnboardingCAS and the errFreeze sentinels. Require all three private declarations. Check every non-test production file including new files, pruning .git, vendor, .snap and .plan-trial. Ignore standalone line comments in the API scan. Require exactly one declaration per due exported name and zero other references, including method values, to ReadOnboardingAction, RequestOnboardingDraft, FreezeOnboardingDraft, then ConfirmOnboarding, ClaimOnboarding, CancelOnboarding, JudgeOnboardingAction and RecheckOnboardingAction. Use identifier boundaries. Only onboarding_proof.go may call approval.ConfirmOnboardingAction from S2c2. From S2c8 also allow the one confirmation and one check in judge_onboarding.go. No other callers. Reject `/surface/onboarding-actions` anywhere in production Go. Reject sibling SQL outside store, daemon, HTTP, CLI, live runner or effect wiring. Require V4 positive and one independent injected selector hit per API. Inject the route string and a raw sibling SELECT in the daemon separately. Require one hit each. For private exceptions, duplicate a valid call and move it outside the allowed file independently. Both copies must fail.
* **build-pair.** Overlay all candidate store and authority changes on the clean archive. Rename only due declarations to private probe names, including both judges from S2c8. Build daemon and worldd cleanly. Inject each original method value in surface_operator.go separately and each judge in a disposable daemon file importing authority. Require build failure naming that symbol. Restore each before the next. Review the clean production diff independently.
* **older-reader.** Keep the existing 14/13 pair throughout (V34, V47). Require the v13 reader to refuse the candidate's 14 specifically and open its own 13 control. Record file hash and line count before and after each read. Mutate `ffb2a018:host/store/credentials.go:438` `case version > credentialsSchemaVersion:` → `case version > credentialsSchemaVersion+1:`. Require loss of the specific refusal and restored green. Keep all ripple witnesses, the QUICKSTART warning and the 12/12 census live. Exercise S2b3 M7 independently by deleting `DROP TABLE IF EXISTS onboarding_actions;` at each V34 site and require the intended table-set error.

## Collision surface

V37 is a local history check. No live PR claim. All 15 recent changes in the three trees are S2b-family work. Only onboarding_transition_drift_test.go is an existing implementation test scheduled for edits. Check every new filename for concurrent creation. Recheck schema number, all downgrade sites, passkeys/useApprover, authority judge helpers, V4 heartbeat and cancellation, shared capacity, proof and freeze helpers, SQL inventory and QUICKSTART against active slots and open PRs at routing. If another migration lands, recheck compatibility at routing. Row 303 shares the allowance/mint boundary. Do not rely on its fix. Rows 305/307 are adjacent profile work. Retain the S2b shared-docs watch for row 273 (S2b plan Collision surface). S2d/e and S3/S5 depend on these private seams. No edits to their surfaces here.

## Premises found false

* V17 (N1, corrected by V21, V24, V43). My inference that schema 14 could not recover the receipt was false. The exact stored assertion preserves the credential ID and signed counter even after later uses. The receipt needs confirmed_at and no claim timestamp. Removed migration 15.
* V21. allowances.go never calls usePasskey. The other callers are key decisions, mint and verb consumption.
* V22–V23. Pure confirmation and usePasskey both permit 0/0. Require positive count at the new durable boundary.
* V24. Binds does not bind assertion bytes or distinguish runner recheck. Verify fresh on tx and compare exact bytes.
* V28. No pause column exists. Use unavailable readiness and prove skew separately.
* V33–V35. The caller leg misses new exports and blocks private validator reuse. The exec leg omits authority. The runner's route comment is stale.
* V15. JSON file budgets alone miss E2, E4 and E8 test increments. The outline estimate cannot cover the measured work.

## Verification log

At detached HEAD before plan edits. Outputs excerpted. Let `b=design_docs/planned/w-ui-profile-propose-and-presets-s2b-sprint-plan.md`, `j` here denote its sibling machine JSON, `r=/Users/voightkampff/.ailang/state/world-iter552/run-scratch/outside-s2.sh` and `s=host/store`. For V2–V14 run `git diff --numstat "$m^1" "$m" -- . ':!design_docs/'` and sum additions plus deletions by `/_test.go$/` vs all remaining files. Each row gives production/test/total. No controller gate claimed.

| ID | Command | Observation |
|---|---|---|
| V1 | `git rev-parse HEAD origin/dev; git log -1 --oneline 9b4e0327` | Both e55832dc1c7946dd3b511199de5bf6a116943e6a, #1072 world-iter552-row269-s2b8b. |
| V2 | `m=011f0973` first-parent command above | 76/149/225 |
| V3 | `m=80fadb44` first-parent command above | 19/145/164 |
| V4 | `m=b9bb9282` first-parent command above | 20/230/250 |
| V5 | `m=a26e689d` first-parent command above | 24/158/182 |
| V6 | `m=cf14a3d9` first-parent command above | 53/160/213 |
| V7 | `m=d13bd825` first-parent command above | 88/162/250 |
| V8 | `m=faf331b6` first-parent command above | 93/157/250 |
| V9 | `m=8a7581ae` first-parent command above | 0/238/238 |
| V10 | `m=bd0a10f2` first-parent command above | 0/221/221 |
| V11 | `m=b7ec3cc1` first-parent command above | 57/162/219 |
| V12 | `m=e44255eb` first-parent command above | 59/191/250 |
| V13 | `m=4c85f72b` first-parent command above | 0/84/84 |
| V14 | `m=9b4e0327` first-parent command above | 0/249/249 |
| V15 | `jq '.milestones[] \| [.id,.estimated_increment,.file_budgets]' "$j"` and `sed -n '578,611p;765,770p;931,980p;1270,1442p' "$b"` | E6 and E12 tables, E8 116 vs 112, E13 93, E14 error contract, E15 serialization, E16 site and count guard. Unfiltered diffs 80fadb44 and a26e689d include 69+3 and 34+5 in sketch/inventory. |
| V16 | `git show --stat 786f6743; git show --stat e582b846` then `git show` each under host | 646+12 and 401+0. Production 27+16+166 and 116. Tests include artifact substitution, rollback trigger, replay after reopen, owner race and judge store lookups. |
| V17 | `nl -ba "$s/onboarding_schema.sql"` | :3 PK, :16–19 times/generation/state, :21–24 review quartet, :25–30 assertion BLOB, approved_by, confirmed_at, owner, owner_generation, terminal_at only. :31–40 linked checks. :42–44 target and pending indexes. :58–68 immutable review/draft. :70–80 effects FK. |
| V18 | `grep -nE 'confirmed\|onboardingTransitionAllowed\|onboardingExpired' design_docs/sketches/onboarding.ail` and V17 | SQL :49 requested → confirmed/expired/cancelled, :50 confirmed → claimed/expired/cancelled. Law :166–170,226–227 identical, true rows :180,185,187–188. :254–264 confirmed expires at equality, claimed does not. |
| V19 | `nl -ba "$s/credentials.go" \| sed -n '53,71p;95,108p;390p;405,524p'` and `nl -ba "$s/onboarding_schema.go"` | :63 14, :67 9, :98–101 versions 14/13 have 17/15 tables. :390 one connection. :420–444 inclusive known, upgrade mode only, future refusal. :493–501 v14 last, Exec rollback and stamp. :517–521 fresh. Schema Go :5 14, :7–8 embed. |
| V20 | `nl -ba "$s/onboarding_migration_test.go"; sed -n '137,192p' "$s/onboarding_capacity_test.go"; sed -n '121,128p' "$s/credentials_test.go"` | M6 :36, M1 :55/64, populated M3 :77–161, public copy :162–173, collision :174, future 15 vs 14 :192–195, dump :200. C4/v14 :175 uses fresh. Credentials pin :121–122. |
| V21 | `git grep -n 'usePasskey(' -- '*.go' ':!*_test.go'; nl -ba "$s/operator_cas.go"; cat "$s/allowances.go"` | passkeys.go:225 `func usePasskey(ctx context.Context, tx *sql.Tx, name string, p PasskeyUse) error`. V4 :46–62 BeginTx, rollback, exact artifact replay. :81–110 Binds, ConfirmationFor, useApprover, enrollment comparison, :100 usePasskey, :104 UPDATE, changed-one and commit. :143–156 owner/generation and claim. :168 changed-one. Other calls key_decisions:124, mint_requests:371, verb_requests:287. GrantAllowance :70 inserts only. |
| V22 | `nl -ba host/approval/onboarding_signed.go; cat host/approval/admit.go` | :51 `func ConfirmOnboardingAction(in OnboardingConfirmInput) (*SignedOnboardingAction, error)`. :28–35 Action = strict decoded envelope, Admit = Now, CreatedAt, ExpiresAt, Consumed (false only after requested check), StoredDigest from row, BytesDigest SHA-256 of exact envelope. Challenge [32]byte, Artifact = raw assertion, FormatWebAuthn, Approver from current key. :70 `func CheckOnboardingAction(in OnboardingCheckInput) (*SignedOnboardingAction, error)`. :39–46 Action, Challenge, Expiry, Now, Artifact assertion, Format, current Approver. Admit :44 consumed, clock, expiry, digest. |
| V23 | `nl -ba "$s/passkeys.go"; sed -n '245,278p' "$s/approvers.go"; grep -n 'counter 0' host/approval/onboarding_signed_test.go` | passkeys :27–36 ID 1..1023, 32-bit count. :150–178 scanPasskey and join. :191 lookup through c.db. :226 forward or 0/0. Approvers :245–246 active exact key/format/enrollment, last use. V22 :109 W15 exempts 0/0, :111 R2. Test :197 accepts 0/0. |
| V24 | `cat host/approval/{onboarding_action,passkey_assert}.go` and V22 | Signed :16–23 no assertion hash or confirmation marker, :123 Binds digest/challenge/expiry, :142 ApprovedBy format:name, :151 PasskeyUse clones ID and returns count. Action :316 strict decode, :344 digest, :355 onward sibling message/hash. assertionSteps :60 W1–W14 including W2 raw ID, W6 challenge, RP, UV, BE, signature. |
| V25 | `sed -n '14,100p' host/approval/passkey_json.go; sed -n '65,110p' host/approval/approvaltest/passkey.go; sed -n '91,98p' host/approval/cose.go` | 16 KiB, json.Unmarshal, ParseAssertionResponse :77. Assert signs flags 0x05. Edit supports BadSignature. Invalid stored CBOR wraps ErrCOSEKey. |
| V26 | `nl -ba "$s/onboarding_actions.go"; nl -ba "$s/onboarding_queue.go"; nl -ba "$s/onboarding_freeze.go"` | Columns :18–20 and scan :42–50. Access :32–39, read projection :59, sweep :88–91, retry :143/148, target :156, decision :162, draft :170 and commit :180. Queue :15 cap 16, :23–24 expiry, :41–50 sibling count. Freeze :20–59 validators, :62 method, :107 populated row with commit, :111 keyed CAS. |
| V27 | `nl -ba "$s/onboarding_freeze_test.go"; nl -ba "$s/onboarding_capacity_test.go"; grep -nE 'func (rawDB\|testCtx\|operatorExec\|openTestCredentials)' "$s"/*_test.go` | Freeze :20–75 fixture both kinds and raw SHA, :365 direct tx, :388–455 race/ignore. Capacity :14–34 barrier, :259 ordered/raced. rawDB schema_version_test:169, testCtx mint_requests_test:175, operatorExec operator_actions_test:46, openTestCredentials credentials_test:127. |
| V28 | `cat "$s/operator_schema.sql" "$s/operator_runner.go"; sed -n '264,286p' design_docs/sketches/operatoraction.ail; sed -n '43,56p' "$s/operatorderive_drift_test.go"; grep -n Readiness cmd/ailang-worldd/operator_runner.go "$s/operator_runner_test.go"` | :34 singleton has readiness, no pause bit. Available :24–28 exact protocol 1/build, positive generation, nonce, (now−10, now], both or kind. runnerAvailable :267 parsed by TestOperatorDerivationLaws. Runner :97/101 both/start, test :65 none. |
| V29 | `nl -ba host/authority/judge.go; cat host/authority/judge_test.go; sed -n '44,59p' host/authority/judge_verb.go` | :65 JudgeAssertion takes MintRequestRow, :85 ApproveByAssertion. jgRig :30 mark-mac count 1, :172 TestJudgeAssertionIsTheCLIJudge. passkeyApprover :44–58 parse stored COSE and return current facts. |
| V30 | `nl -ba "$s/onboarding_transition_drift_test.go"` | :74–146 parsed 200 incl. strict filter exception, :150–166 fixture, :169 checkOnboardingWriters. :176–188 exact three (draft INSERT, keyed sweep, keyed freeze). :194 PK, :201 restricted comparisons, :238–254 true pairs and file/verb match, :323 counts, :331–394 both ABORT orientations. |
| V31 | `go test -count=1 -timeout 120s -v -run '^Test(ProductionContextRoots\|ProductionGoSurface\|OnboardingTransitionLaw\|LawRatchetHoldsAtHEAD\|OnboardingMigration14\|OnboardingProof)$' ./host/store ./host/approval ./host/lawratchet` under G with scratch under .plan-trial/.snap | Six PASS as measurements. 200 pairs, 500 files, 6 reproducers, 67 roots, Background/TODO/WithoutCancel 70/0/7, policy 71 exempt 101 problems 0. `grep -n host/store/ host/store/context_roots_test.go` :131–133 lookup_index and reference_index ×2. |
| V32 | `bash scripts/semantic_share.sh \| head -10; jq '.ratchet.scope' design_docs/semantic-laws.json; grep -n onboarding scripts/verify_ail.sh; grep -nE 'verify_go\|verify_ail\|semantic_share\|lawratchet\|go-real' .github/workflows/ci.yml` | 203/0/0, store onboarding glob. :352 six proofs, :832 186 rows. CI :115,312,402/406/410,557,560. Go 1.26.6 darwin/arm64, PIN version 1.0.0 32083c8. |
| V33 | `nl -ba "$r"` and `shasum -a 256 "$r"` | fdd09bdd893a909f2a892f23b91e83654839a56f3b3ac287d6643942816327ae. :150 named-s2b8b, :294 race checks parents, :301 build-pair three methods, :389 parity-store. :393–432 caller scan as described, Read/Request ≤1, Freeze exactly 1, private helper isolation :413–417, SQL outside store forbidden. No route check there. |
| V34 | `git grep -n 'DROP TABLE IF EXISTS onboarding_actions' -- cmd host; sed -n '58,64p' docs/QUICKSTART.md; sed -n '351,388p' "$r"` | 12 sites. cmd/ailang-worldd test stems approve_await_refusals:148–149, approve_passkey_refusals:59, approve_passkey:99, approve_sig:219, approver_label:85, approver_passkey:157, approver_rig:67, episode_finish_surface:253, operator_service:290. authority/judge_test:61, daemon/surface_approve_rig_test:180. Quickstart 14/13, ripple and older-reader use v13 ffb2a018. |
| V35 | `sed -n '437,471p' "$r"; git grep -nE 'authority.JudgeAssertion\|exec.Command\(\|"os"' -- host/daemon/surface_allowances.go host/broker/exec_long.go host/store/credentials_migrate.go` | no-mint-judge covers approval/store onboarding_*.go, authority/judge_onboarding.go and daemon/surface_onboarding_actions.go excluding tests. Forbids JudgeAssertion, ApproveByAssertion, bare MessageHash/SignedMessage calls, allowanceChallenges, OperatorActionMessage, ConfirmOperatorAction. Exec omits judge. Controls :526/:589/:31. |
| V36 | `git grep -nE 'ConfirmOnboardingAction\|CheckOnboardingAction\|ReadOnboardingAction\|RequestOnboardingDraft\|FreezeOnboardingDraft\|\.RequestOperatorAction\(' -- '*.go' ':!*_test.go'` | Only declaration/comment hits for sibling at signed :51/70, actions :54/112, freeze :62. Zero production callers. Positive surface_operator.go:297 wr.RequestOperatorAction. |
| V37 | `git log --oneline -15 origin/dev -- host/store host/approval host/authority; grep -nE '^(269\|303\|305\|307)\.' design_docs/world-mission.md` | 2f9d44c2 through 6fc9fa0d all S2b, row 269 and watch items at 6595,6637,6639,6641. |
| V38 | `sed -n '29,74p' host/approval/approver.go; sed -n '91,107p' host/approval/cose.go; sed -n '16,45p' host/authority/judge_test.go; sed -n '91,115p' host/store/passkeys.go` | Approver last-use/revocation seconds, COSEKey.Canonical bytes, localhost:7644 jgPasskey, EnrolPasskey takes ApproverRow and PasskeyRow. |
| V39 | `sed -n '14,37p' host/store/onboarding_capacity_test.go; sed -n '74,103p' host/store/onboarding_transition_drift_test.go; grep -nE 'func TestOperatorRunnerUnavailable' host/store/operator_runner_test.go` | raceTwo joins both, :82 kind/from->to, :10 runner control. Use distinct result slots. Never call Fatal inside raceTwo workers. |
| V40 | `sed -n '106,114p;150,165p;389,392p' "$r"` | 20 approval, 6 store, 13 store roots. Parent gate saves L. The 8b shell list omits C1–4 individually. Preserve their machine checks. |
| V41 | `sed -n '250,258p' host/store/store.go; git grep -nE '/surface/onboarding-actions\|/surface/operator-actions\|\.ConfirmOnboarding\(\|\.ClaimOnboarding\(\|\.CancelOnboarding\(\|JudgeOnboardingAction\|RecheckOnboardingAction' -- '*.go' ':!*_test.go'` | requireDeadline checks presence only. Only hit surface_operator.go:21, V4 operatorPath. |
| V42 | `git grep -nE 'func checkApprover\|a\.RevokedAt != 0\|admit.Now < a\.EnrolledAt' -- 'host/approval/*.go' ':!*_test.go'; sed -n '55,109p' host/approval/passkey_assert.go` | signed.go:75,85,88 P4 and P5. W6, W7, W10, W12, W13, W14 authenticate challenge, origin, RP, UV, BE and signature. |
| V43 | `nl -ba design_docs/planned/w-ui-profile-propose-and-presets.md` and numbered operator_cas.go:80–110, host/approval/{passkey_assert,onboarding_signed,authdata}.go | r2 :78–81,108–116,166–176 single migration, atomic advancement, status retry and rejudgement. :315–319 confirmation time. V4 :91–106 derives use and persists signer and artifact. W2 :66 checks RawID, :88 parses authData, authdata.go:50 reads signed uint32. Onboarding :104–105,118–119,151–155 captures and returns ID and count. W6/7/10/12/13/14 at passkey_assert.go:79/82/92/98/101/105. |
| V44 | `nl -ba "$s/onboarding_schema.sql"; sed -n '168,180p' "$s/operator_cas.go"`. See go.mod and modernc.org/sqlite@v1.54.0 in GOMODCACHE, error.go:21, lib/sqlite.go:3214,3232,3234 | operatorChangedOne propagates SQL errors before checking affected rows. :45–56 disallow cancelled as source (1811), :51 allows claimed → cancelled but :39 forbids retained owner (275). :42–43 active target UNIQUE (2067). Driver exposes Code(). |
| V45 | `nl -ba "$s/passkeys.go"; nl -ba "$s/approvers.go"; nl -ba host/approval/passkey_json.go; nl -ba host/authority/judge_verb.go` | Passkeys :66–89 enrollment checks, :95 EnrolPasskey, :150–155 scanner, :166–180 join and nullable times, :225–246 counter write. Approvers :25–42 public key and times, :47 ErrApproverUnknown. Response :15,36–46,77–98 cap constant, padded JSON and RawID. Judge :47/54/56 store, stored key and revocation. |
| V46 | `nl -ba "$s/onboarding_freeze_test.go"; nl -ba "$s/onboarding_actions.go"; nl -ba "$s/onboarding_freeze.go"; nl -ba host/approval/approvaltest/passkey.go; nl -ba host/approval/onboarding_action.go` and V20, V27 | Fixture :20–75 accepts kind and int. :483–495 real 13 Need 14. Request :112, freeze :62 and :107, action fields :23–30, digest comparison :148 sole bytes use, :162–163 target/link. Passkey :30,50,53,96 seeded key, ID, Key and Assert, message hash :367. migration14Dump :200 takes t, label, db, query and returns []string. |
| V47 | `nl -ba "$s/operator_schema.sql"; nl -ba "$s/operator_runner.go"; nl -ba "$s/onboarding_queue.go"; git show ffb2a018:host/store/credentials.go \| grep -n 'version > credentialsSchemaVersion'` | Singleton :34–35, readiness TEXT NOT NULL :41 without CHECK. Available :25–28. Queue :15 cap, :45 counts draft, requested and confirmed where expiry is later. Older reader guard :438. |

## S2c1 scratch measurement

Round 2 only. The earlier schema trial is superseded. These measurements use a fresh archive under `.plan-trial/`. No trial patch for landing. The controller deletes the archive and runs the outside fences separately.

| ID | Command | Observation |
|---|---|---|
| T1 | `mkdir .plan-trial && git archive HEAD \| tar -x -C .plan-trial`. Add just the two S2c1 Go files in that archive, run `gofmt -w host/store/onboarding_proof*.go` and `git diff --no-index --numstat /dev/null "$f"` per file | 44 production + 143 tests = **187** additions, zero deletions. Seven below plan. |
| T2 | `go test -count=1 -timeout 120s -v -run '^TestOnboardingEnrollment$' ./host/store` and `go test -count=1 -timeout 25s -json -run "^TestOnboardingEnrollment$/^$child$" ./host/store` for each exact filter | Full parent and eight children PASS. 8/8 focused controls passed. |
| T3 | Apply each N edit in the enrollment table separately, repeat the T2 focused command with a 42 s outer bound and restore bytes after each edit | **13/13** failed in the named lookup assertion. Ten distinct edits. Both kinds caught join, revocation and last-use changes. Max, over, parse, query and key each caught one, unknown caught both. No compile errors, skips or timeouts. |
| T4 | `shasum -a 256 host/store/onboarding_proof*.go` before and after mutations | Production 3d83d1dca628b00dbc6f7b5d5ff5e1aa9536e145300db463db471f7c56ae3f82. Test 6ea53af35586e668c5d69302dda6218755ac9b00ca1d02ba633c89dc65b29f76. Both unchanged. |
| T5 | G with `i=S2c1` and j pointed to the parent worktree JSON, then the machine executor_fence in the same bash under 300 s outer bound | Both vets, four-package compile, lawratchet, semantic_share --check and all 30 named roots passed. Archive validation only, no tracked-share measurement. Full transition pass included 200 distinct expected pairs, sites with three writers and abort. |
| T6 | `go test -race -count=1 -timeout 120s -json -run '^Test(OnboardingEnrollment\|OnboardingTransitionLaw)$' ./host/store`, then V31's two census roots and lawratchet | 212 named race passes, no skips. 501 files, six reproducers, 67 roots at 70/0/7, 72 policy files, 101 exemptions and zero problems. |
| T7 | `go test -count=1 -timeout 120s -json -run "^($names)$" ./host/$pkg` separately for V40's three lists | 20/20 approval, 6/6 and 13/13 store roots passed. |
| T8 | Each inherited S2c1 guard edit separately, `go test -count=1 -timeout 30s -run "^$root$" ./host/store` before, during and after | Both context probes named onboarding_proof.go and onboardingApprover. Removing the increment produced 0 of 200 at :144. All restored green. |
| T9 | N2 and N6 edits separately in the archive with `go test -count=1 -timeout 25s -v` and anchored existing children | onboarding_actions.go:148 lost the changed-input-byte conflict at TestOnboardingQueue/retry. onboarding_queue.go:45 blocked TestOnboardingCapacity/onboarding/onboarding-claimed. passkey_assert.go:105 accepted forged at TestOnboardingProof/confirm. Each compiled, failed as intended and passed after restore. These are additional HEAD controls. Future checkpoint witnesses still required. |
| T10 | Python sqlite3 in memory with archived onboarding_schema.sql, single matching row, execute each printed UPDATE then relax only its state predicate | All three originals affected zero. Cancelled → confirmed and cancelled → claimed returned 1811. Claimed → cancelled retaining owner returned 275. The Go typed-error checks remain due at S2c3, S2c6 and S2c7. |
| T11 | `jq -e . design_docs/planned/sprint_w-ui-profile-propose-and-presets-s2c.json >/dev/null`, compare key sets with round 1, check file budgets and counters, run `bash -n -c` on each fence, compare S2 with HEAD excluding the added sentence | jq returned 0. Same 42 top-level keys and 13 milestone keys. All 18 fences parse, 219 cumulative family checks. 1,105 + 568 = 1,673. Only the S2c sentence differs in the outline. |

## Judges r1–r2 and amendment E1 (controller, iteration 553)

**Round 1** (Agent `sonnet`, slot `judge-1` at `38a1cfb8`): **PASS 84, 0 blocking**, 6 non-blocking. It reproduced the S2c1 trial (18 children green) and killed 20 of 20 S2c1 mutants. Its N1 found that round 1's credentials migration 15 added three columns (`credential_id`, `sign_count`, `claimed_at`) that design r2 does not have. The controller reproduced it:
- V4 keeps no per-row credential or counter columns. `operator_cas.go:91-100` derives both from `signed.PasskeyUse()` at confirm time and stores `approved_by` and the artifact.
- Design §3.3's receipt needs the confirmation time, and v14 already stores `confirmed_at`. It needs no claim time.
- `git tag --contains b9bb9282` is empty, so v14 is unreleased. Removing the migration therefore follows the design's single migration (§2.2.2). It is not a design change.

The planner re-planned in round 2 (`7fe4aa98`): migration 15 and its two runs are removed (−364), and N2–N6 are folded in. S2c1 is now the enrollment lookup, trialled at 187.

**Round 2** (Agent `sonnet`, fresh slot `judge-2` at `7fe4aa98`): **PASS 92, 0 blocking**, 5 non-blocking.
- It judged v14 sufficient for every confirmation, replay, claim and receipt arm, and found no dangling references.
- It closed r1's N2–N6.
- It killed 10 of 10 S2c1 table mutants plus 3 of its own, and 10 later H mutants.
- It recomputed six measured-cost rows and the whole allocation.

**Controller reproduction:** in a copy of the round-2 trial, the control was rc 0. The mutant `errors.Is(err, sql.ErrNoRows) && false` (`onboarding_proof.go:29`) was rc 1 in `TestOnboardingEnrollment/unknown` at `:121`.

**Amendment E1** binds round 2's non-blocking findings:
- **(a) S2c5.** The four H rows "stale, skew", "protocol, build", "empty, zero" and "fresh, now" mutate `operator_runner.go:25-28`. HEAD's `TestOperatorRunnerUnavailable` and `TestOperatorDerivationLaws` already kill them. They are HEAD controls, not witnesses for the new `onboardingRunner`.
  - S2c5's witnesses for the new function are its owner, wildcard and call-site edits. The executor must report those separately.
  - Each H row must also show the new onboarding child failing, not only the HEAD tests.
- **(b) S2c4 split point.** S2c4 (≈10 fault-injection children in 153 test lines) and S2c2 (12 children in 144) are dense. If S2c4 reaches 225 with witnesses left, stop at the green boundary between the confirm-replay/status children and the rollback/split children. Move the rollback/split children whole to `S2c4b` inside S2c's remaining 45 lines, or to the head of S2c′.
- **(c) S2 outline.** The S2 plan's "~1,030" stays as the historical extrapolation, and the planned figure now sits beside it. S2c′ is a new sub-sprint with its own 1,000 cap, as S2b′ was. Its exit rebases only the sprint counter.
- **(d) S2c1 row cites.** The three `return approval.Approver{}, err` sites in `onboarding_proof.go` are distinguished by line: parse `:19`, scan `:33` and stored key `:37` (trial line numbers; the executor re-pins them to its own file).
- **(e) Fences need a git tree.** `scripts/semantic_share.sh --check` refuses to run outside a git tree ("run inside the repository"). The executor runs every fence from the exec slot, never from a bare archive.
- **(f) Before S2c1 routes,** the controller adds the `named-s2c1` leg to the S2 runner. It is the `named-s2b8b` set plus `TestOnboardingEnrollment` and its eight children. It needs a positive control at the exec tip and a negative control on a base slot at the merge base (expect rc 3, with exactly the S2c1 families absent).

## S2c1 result, judge r1 and amendment E2 (controller, iteration 554)

**Landed `3a739164`** (codex `gpt-6.2-sol`, 590 s): `host/store/onboarding_proof.go` +42 and `onboarding_proof_test.go` +160 = **202 of 250** (plan 194: production 5 under, tests 13 over). S2c stands at **202 of 1,150**. The executor reported 18 of 18 mutants killed, the 13 table edits, both context probes, the `executions++` deletion and two of its own.

**Runner (E1(f)).** `named-s2c1` was added to the S2 runner (`world-iter554/run-scratch/outside-s2.sh`, re-pinned to `84990836`, which is byte-identical to `e55832dc` outside `design_docs/`).
- Base negative control at `84990836`: `named-s2c1-store` rc 3, with exactly the nine S2c1 names absent. `named-s2b8b` passed on the same tree.
- Commit fence at `3a739164`: Gc plus `verify_ail`, `broker-guard` and `build`, all 30 legs rc 0. `named-s2c1-store` had 352 passes and `race` 329.

**Judge r1** (Agent `sonnet`, slot `judge-1`): **PASS 92, 0 blocking**, 3 non-blocking. It reproduced all 12 plan-named kills on their named children. Of its own 20 mutants, 15 were killed, 2 survived and 3 did not compile.
- **N1.** The before/after `dump` comparison runs after the deferred rollback, so it cannot see a write. Replacing it with `DeepEqual(before, before)` survives. `total_changes()` on the same connection is the only no-write witness, and it killed both injected DML mutants.
  - Controller reproduction (copy of `3a739164`): the control passed (rc 0), the self-dump mutant passed (rc 0, 0 FAIL), and the judge's `AND a.revoked_at IS NULL` mutant failed (rc 1) at `onboarding_proof_test.go:129`. The restored copy passed.
- **N2.** The size overrun of 8 lines against the plan is within the cap.
- **N3.** `BackupEligible` and `AAGUID` are only witnessed at default values. `judge_verb.go` maps no other field, and later checkpoints own the law.

**Amendment E2:**
- **(a)** From S2c2 on, a raw-state `dump` compared after rollback is a rollback-integrity check. It is not a no-write witness, and a table row may not cite it as one. Every "no writes" claim names `total_changes()` on the same connection, or an in-tx reread before rollback.
- **(b)** S2c2 is routed against S2c's remaining **948** (1,150 − 202). The plan's per-run 225/250 rule is unchanged.

## S2c2 result, judge r1 and amendment E3 (controller, iteration 555)

**Landed `3d84fa06`** (codex `gpt-6.2-sol`, 788 s): `host/store/onboarding_proof.go` +69 and `onboarding_proof_test.go` +181 = **250 of 250** (plan 205: production 8 over, tests 37 over). S2c stands at **452 of 1,150**. All 24 `TestOnboardingConsumption` children were delivered. The executor reported 33 of 33 mutants killed: the 26 table edits, four context-root probes, the `executions++` deletion and two of its own.

**Runner.** `named-s2c2` was added to the S2 runner (`world-iter555/run-scratch/outside-s2.sh`, re-pinned to `45860e76`, which is byte-identical to `3a739164` outside `design_docs/`). `no-onboarding-caller` now allows at most one call each to `decodeOnboardingFreeze` and `matchOnboardingFreeze`, and at most one `approval.ConfirmOnboardingAction` call, all in `onboarding_proof.go`. Injected scan-only copies (a duplicated call, and the calls moved to `surface_operator.go`) each register.
- Base negative control at `45860e76`: `named-s2c2-store` rc 3, with exactly the 25 S2c2 names absent. `named-s2c1` and `no-onboarding-caller` passed on the same tree.
- Commit fence at `3d84fa06`: Gc plus `verify_ail`, `broker-guard` and `build`, every leg rc 0. `named-s2c2-store` had 377 passes and `race` 354. `no-onboarding-caller` read 1, 1 and 1.

**Judge r1** (Agent `sonnet`, slot `judge-1`): **PASS 90, 0 blocking**, 4 non-blocking. It re-ran 25 plan-named kills, each on its own child. Of its own 11 production mutants, 10 were killed.
- **N1 (refuted).** The judge reported that `matchOnboardingFreeze(a, row, false)` → `true` survives. The controller reproduced it in a fresh copy of `3d84fa06`. The control passed (rc 0). The mutant failed (rc 1), with 8 children refused "(conflict)", including `advance`. The witness exists. No change.
- **N2.** The relative order of the `!ok`/count checks and `Binds` cannot be observed by return value, because `Binds` on an unsigned proof also returns `ErrNotVerified`. Both checks are witnessed by their own kills (`unsigned`, `zero`).
- **N3.** A bundle whose `ap.Passkey` is nil would panic in `consumeOnboarding`. It cannot reach production: Plan decision 2 requires both stages on one tx, and `onboardingApprover` always sets `Passkey`. S2c4's public path must take the bundle only from `verifyOnboarding` on the same tx.
- **N4.** In `counter`, `useApprover` writes once before `usePasskey` refuses. That follows the plan's order. The child witnesses the single write with `total_changes()` (delta 1) and an in-tx reread before rollback.

**Amendment E3:**
- **(a) Re-split before the cap.** S2c has 698 lines left (1,150 − 452). S2c3 to S2c6 are planned at 130 + 222 + 143 + 211 = 706. Both S2c runs so far came in over plan (+8, +45). Following the plan's rule to re-split whole rows before exceeding a cap, **S2c6 (owner and revision claim, confirmed expiry) moves whole to the head of S2c′**.
  - S2c now exits at **S2c5**: 452 + 130 + 222 + 143 = 947 of 1,150, leaving 203 for variance. S2c5's commit fence becomes **Gc + U**, because the sub-sprint exit requires the full union. The sprint counter rebases at the green S2c5 exit.
  - S2c′ becomes S2c6, S2c7, S2c8 and S2c9: 211 + 153 + 221 + 194 = **779 of 1,000**, leaving 221. Its order and its exit (S2c9, Gc + U) are unchanged.
  - S2c4's split point from E1(b) still applies inside S2c.
- **(b)** S2c3 routes against S2c's remaining 698. The per-run 225/250 rule is unchanged, and E2(a) still binds every no-write claim.

## S2c3 result, judge r1 and amendment E4 (controller, iteration 556)

**Landed `e5c7b770`** (Anthropic `claude-sonnet-5-5` through the claude lane recipe, 470 s; codex was over ration): `host/store/onboarding_confirm.go` +13, `onboarding_confirm_test.go` +176 and `onboarding_transition_drift_test.go` +2 = **191 of 250** (plan 130: production 15 under, tests 80 over, drift test 4 under). S2c stands at **643 of 1,150**. All nine `TestOnboardingConfirmationCAS` children were delivered, and `checkOnboardingWriters` now lists four writers. Every miss is witnessed by `total_changes()` on the tx around the writer call plus an in-tx reread before rollback (E2(a)). The executor reported 16 of 17 mutants killed: the plan's 11 edits, `/sites` red on each key edit and on `SET state = 'failed'`, both context-root probes, the `executions++` deletion (now `:143`) and two `expected` edits of its own (source, destination). Its survivor was the registered line number.

**Runner.** `named-s2c3` was added to the S2 runner (`world-iter556/run-scratch/outside-s2.sh`, re-pinned to `1b2b5c78`, which is byte-identical to `3d84fa06` outside `design_docs/`). TOUCHED gains the two new files and `race` names `TestOnboardingConfirmationCAS`.
- Base negative control at `1b2b5c78`: `named-s2c3-store` rc 3, with exactly the 10 S2c3 names absent. `named-s2c2` (377 store passes) and `no-onboarding-caller` passed on the same tree.
- Commit fence at `e5c7b770`: Gc plus `verify_ail`, `broker-guard` and `build`, all 26 legs rc 0. `named-s2c3-store` had 387 passes, race 364 and broker-guard 41.

**Judge r1** (`pi:openrouter/minimax/minimax-m3`, slot `judge-1`; the resolver rerouted the judge because the executor was `claude-sonnet-5-5`): **PASS 98, 0 blocking**, 4 non-blocking. It re-ran all 11 plan-named kills on their named children, and its 5 production mutants (generation + 1 bound, the two time binds replaced by the row's own times, `generation = generation + 1` in the SET, the state conjunct dropped, the envelope bound for the digest) were all killed.
- **N1 (reproduced, pre-existing).** `checkOnboardingWriters` uses `want.line` only in an error message. Changing the registered line of all four writers (170, 88, 111 and 9) leaves `/sites` green. The controller reproduced the single-writer case (`9` → `10`, rc 0) in a fresh copy of `e5c7b770`.
- **N2.** The two E2(a) witnesses are redundant against the plan's mutants: removing either one alone still kills every plan edit. The pair stays, as E2(a) requires.
- **N3, N4.** The test file is 80 over its line plan (fixture and witness helpers); the drift-test entry is 2 lines, not 6.

**Amendment E4:**
- **(a)** A writer's registered line in `expected` is documentation, not a witness, until the checker compares it. No checkpoint may count an edit to it as a kill. S2c6 and S2c7 still register the actual line. Making the checker compare `pos.Line` would change the test for all writers, and needs its own row.
- **(b)** S2c4 routes against S2c's remaining **507** (1,150 − 643). S2c4 and S2c5 are planned at 222 + 143 = 365, leaving 142. The per-run 225/250 rule, E1(b)'s split point for S2c4 and E2(a) are unchanged.

## S2c4 result, judge r1 and amendment E5 (controller, iteration 557)

**Delivered in one run** (Anthropic `claude-sonnet-5-5` through the claude lane recipe, 621 s; codex was over ration): `ConfirmOnboarding` with the private helpers `beginOnboardingWrite` and `onboardingWriteRow` in `host/store/onboarding_confirm.go` (+82, plan 69), and the 18 group-A children of `TestOnboardingConfirmation` in `onboarding_confirm_test.go` (+276, plan 153 for all 22). That is **358**, over the 250 hard cap. The executor stopped at E1(b)'s green boundary and wrote no group-B child (`split`, `rollback`, `ignore`, `reread`). It reported 25 of 26 kills; its survivor is V41 (below).

**Split at whole table rows** (E5(a)). The delivered bytes were not changed; the final tree equals the executor's snapshot.
- **S2c4a** `229ef8e4`: all production, the `confirmCase` harness and the children `profile-propose`, `preset-create`, `missing`, `foreign`, `digest`. **214** (82 + 132), under 225 because witnesses remain. `TestOnboardingConfirmation` 6 PASS and `./host/store` green on its own.
- **S2c4a′** `4bf38247`: `deadline`, `old`, `reader`, `begin`, `state`, `generation`, `due`, `challenge`, `invalid`, `swapped`, `repeat`, `changed`, `expired` and the helpers `reopen`, `advance`. **144**, insertions only.
- S2c now stands at **1,001 of 1,150** (149 left).

**Runner** (`world-iter557/run-scratch/outside-s2.sh`, re-pinned to `3f51763f`, byte-identical to `e5c7b770` outside `design_docs/`).
- New legs `named-s2c4` (all 22 children) and `named-s2c4a` (group A, 18). `race` names `TestOnboardingConfirmation`.
- `no-onboarding-caller` bounds `ConfirmOnboarding` by identifier. `approval.ConfirmOnboardingAction` in `onboarding_proof.go` is its boundary control and must read 0. It allows at most one declaration, in `onboarding_confirm.go`, and no other reference, with an injected scan-only use as a live control. `build-pair` renames and injects `ConfirmOnboarding` too.
- Base negative controls at `3f51763f`: `named-s2c4-store` rc 3 with exactly the 23 S2c4 names missing, and `named-s2c4a-store` rc 3 with exactly 19. `named-s2c3` (387 store passes) and `no-onboarding-caller` passed on the same tree.
- Commit fence at `4bf38247`: Gc plus `verify_ail`, `broker-guard`, `boundary`, `build`, `ripple` and `authority`, every leg rc 0. `named-s2c4a-store` had 406 passes, `race` 383 and `broker-guard` 41. The long U legs (`older-reader`, `verifygate`, `daemon`, `cmdworldd`, `all`) are recorded in the iteration 557 log.

**Judge r1** (`pi:openrouter/minimax/minimax-m3`, slot `judge-1` at `4bf38247`): **PASS 91, 0 blocking**, 4 non-blocking. It re-ran 21 plan-named kills, each on its named child, and 4 of its 5 own mutants were killed. It also confirmed that S2c4a is green alone and that S2c4a′ is insertions only.
- **F1.** `bytes.Clone(assertion)` runs before `onboardingApprover`'s `MaxPasskeyResponseBytes` bound, so an oversize assertion is copied once and then refused with `ErrOperatorInput`. The result is identical either way. The S2e request-body bound owns the allocation; no change here.
- **F2 (reproduced, equivalent).** Passing the caller's `assertion` instead of the owned `raw` to `confirmOnboardingCAS` survives the whole parent (controller copy of `4bf38247`: rc 0, 0 FAIL). Within one synchronous call the two slices hold identical bytes, and SQLite copies bound bytes at execution. Only a concurrent write by the caller, which is a data race, could tell them apart. This is not a witness gap.
- **F3.** The overrun was spent on the per-child durable-state comparison (E2(a)) and the shared harness, not on avoidable code.
- **F4 / V41 (reproduced).** The `begin` child does not kill `return c.db.BeginTx(context.WithoutCancel(ctx), nil)`: the cancellation surfaces at the next ctx-bound read on the tx, so the public error and state are identical (controller copy: rc 0). `TestProductionContextRoots` kills it statically, naming `host/store/onboarding_confirm.go|beginOnboardingWrite|WithoutCancel:1` (controller copy: rc 1, restored green).

**Amendment E5:**
- **(a)** S2c4 lands as S2c4a + S2c4a′. **S2c4b** carries `split`, `rollback`, `ignore` and `reread` whole, with their table mutants, against S2c's remaining 149. It reuses the `confirmCase` harness and expects no production change.
- **(b)** **S2c5 moves whole to the head of S2c′**, because 1,001 + S2c4b + 143 exceeds 1,150. S2c now exits at **S2c4b** with Gc + U, and the sprint counter rebases there. S2c′ becomes S2c5, S2c6, S2c7, S2c8 and S2c9: 143 + 211 + 153 + 221 + 194 = **922 of 1,000**.
- **(c)** Re-estimate before routing. S2c4's tests cost about 15 lines per public-path child including the harness, against the plan's 7. Re-estimate each remaining checkpoint at that rate and re-split any whose estimate exceeds 225 before it routes.
- **(d)** Premise found false: the plan says `begin` kills V41. It does not; the context-roots census is the witness for a `WithoutCancel` begin, at S2c4 and at S2c6–S2c7. A behavioural kill is not required.

## S2c4b result, judge r1 and amendment E6 (controller, iteration 558)

**Delivered in one run** (Anthropic `claude-sonnet-5-5` through the claude lane recipe, 178 s; codex was over ration): the four group-B children of `TestOnboardingConfirmation` in `host/store/onboarding_confirm_test.go`, **+26/−0**, test only. `onboarding_confirm.go` is unchanged. S2c stands at **1,027 of 1,150** and **exits here** (E5(b)).
- `ignore`: a `BEFORE UPDATE OF state` trigger raises `IGNORE`, so the state CAS changes no row → `ErrOperatorConflict`, no usable row, durable state unchanged (`refuse`).
- `reread`: an `AFTER UPDATE` trigger deletes the action → the reread returns `ErrOperatorMissing`, and the rollback restores the row (`refuse`).
- `split`: the correct proof confirms on one transaction; the `confirm` witness (durable row, signer, counter 2, last use 1010).
- `rollback`: a `BEFORE UPDATE OF approved_by` trigger aborts only when the key's `sign_count` has reached 2 on the transaction (`WHEN … >= 2`, the in-tx witness). SQLite 1811 with the marker, not `ErrOperatorConflict`; after reopen the row is `requested` with no approval, no last use and counter 1.

**Kills** (executor, then reproduced by the controller in a copy of `5731ec63`, each on its named child, restores sha-verified): the `split` commit-and-begin insertion after verification → `:462` `approval: not a verified signature approval`; the same insertion before the state CAS → `rollback` `:467` (the `refuse` durable dump, which includes the stored counter at 2); state-CAS error `err` → `nil` → `ignore` `:455`; reread error `err` → `nil` → `reread` `:460`. Fixture controls: each trigger absent → its child fails; `rollback` with the `WHEN` never true fails.

**Runner** (`world-iter558/run-scratch/outside-s2.sh`, re-pinned to `78b02165`, byte-identical to `4bf38247` outside `design_docs/`; `probe/` copied with it). Base negative control at `78b02165`: `named-s2c4-store` rc 3 with exactly the four group-B names missing; `named-s2c4a` green. Commit fence at `5731ec63`: Gc plus `verify_ail`, `broker-guard`, `boundary`, `build`, `ripple`, `authority` and `older-reader` (5/1 by design), every leg rc 0; `named-s2c4-store` 410 passes with all 22 children, `race` 387. The U legs (`verifygate`, `daemon`, `cmdworldd`, `all`) are recorded in the iteration 558 log.

**Judge r1** (`pi:openrouter/minimax/minimax-m3`, slot `judge-1` at `5731ec63`): **PASS 97, 0 blocking**, 2 non-blocking. It re-ran the four plan-named kills and five of its own (drop the reread, commit before the reread, a different CAS zero-change error, consume after the CAS, and `refuse` without its dump combined with the rollback mutant — the post-reopen check then fires at `:471`); all killed.
- **N1 (refuted by the controller).** "The `rollback` `WHEN` clause is not load-bearing." With the WHEN removed the child still passes on the real code, but the WHEN is what makes `rollback` witness that consumption ran before the CAS on the same tx: with consumption skipped (`_, by := proof, "webauthn:mark-mac"`), the child as written fails (`:467`, no error), while the same mutant with the WHEN removed passes. No change.
- **N2.** `split` is the same one-line success witness as `profile-propose`. The plan's `split` row asks exactly that ("Correct proof … Require durable confirmation and count 2"); the row exists for its mutant. No change.

**Amendment E6:**
- **(a)** S2c is complete at **1,027 of 1,150** with S2c1–S2c4b. The sprint counter rebases here; G and the JSON cumulative do not.
- **(b)** S2c′ opens at **S2c5** (E5(b)): S2c5, S2c6, S2c7, S2c8, S2c9 = 143 + 211 + 153 + 221 + 194 = **922 of 1,000**. Re-estimate each at E5(c)'s ~15 lines per public-path child before it routes; S2c4b came in far under that rate (≈6.5 per child) because it reused the harness whole, so the rate is an upper bound for children that add no helper.

## S2c5 result, judge r1 and amendments E7–E8 (controller, iteration 559)

**Amendment E7 (re-estimate before routing, per E5(c)/E6(b)).** S2c5 was re-estimated at about **210** against the plan's 143: production ~34; a new fixture helper ~35 (no harness exists for the runner); ~8 lines per heartbeat-field child and ~14 per selection child. That is under 225, so S2c5 routed whole, with a pre-declared split point: production, the helper and group A (`absent fault paused kind wildcard owner generation`, the new function's witnesses per E1(a)) first, then group B (the H-row children). No split was needed.

**Delivered in one run** (Anthropic `claude-sonnet-5-5` through the claude lane recipe, 485 s; codex and OpenRouter were over ration): `host/store/onboarding_runner.go` **+32** (plan 32) and `host/store/onboarding_claim_test.go` **+173** (plan 111) = **205 of 225/250**. S2c′ stands at **205 of 1,000**.
- `onboardingRunner` is a free function. Its SELECT is the constant `onboardingRunnerSelect` (`WHERE singleton = 1 AND readiness = ?`, bound to `a.Kind`). It maps `sql.ErrNoRows` → `ErrOperatorRunner`, propagates other errors, and requires `h.Owner == runner` and `h.Available(a.Service.Build, a.Kind, now)`. No production caller.
- `TestOnboardingClaim/runner`: all 15 children, each with a positive neighbour. The shared `runnerRun` helper decodes a real frozen envelope with `approval.DecodeOnboardingAction`, publishes with `PutOperatorHeartbeat`, applies tx-local edits, and witnesses no writes with `total_changes()` on the tx's own connection around every call except `fault` (a closed tx). `paused` and `kind` drive the SELECT constant directly (`bySelection`) and require `Available(...) == false`; `wildcard` requires `Available == true`.
- The executor reported every plan edit killed on its named child, all nine H rows also failing `TestOperatorRunnerUnavailable`, and three mutants of its own killed.

**Runner** (`world-iter559/run-scratch/outside-s2.sh`, re-pinned to `6b6fd756`, byte-identical to `5731ec63` outside `design_docs/`). New legs `named-s2c5` (the `named-s2c4` set + `TestOnboardingClaim` and its 16 descendants + `TestOperatorRunnerUnavailable` + `TestOperatorDerivationLaws`) and `named-s2c5a` (group A only); TOUCHED gains the two new files; `race` names `TestOnboardingClaim`.
- Base negative control at `6b6fd756`: `named-s2c5-store` rc 3 with exactly the 17 `TestOnboardingClaim` names missing (422 passes); `named-s2c4` and `no-onboarding-caller` green on the same tree.
- Commit fence at `af22040b`: Gc plus `verify_ail`, `broker-guard`, `boundary` and `build`, every leg rc 0 (`named-s2c5-store` 439 passes, `race` 404, `broker-guard` 41); whole `verifygate` rc 0 (238 s).

**Judge r1** (Agent `opus` — resolver `reroute opus generator-equals-judge`, because the executor was `claude-sonnet-5-5` and OpenRouter was over ration; slot `judge-1` at `af22040b`): **PASS 95, 0 blocking**, 5 non-blocking. It re-ran all 8 plan-named new-function edits and all 9 H rows from the plan text, each on its named child (every H row also fails `TestOperatorRunnerUnavailable`), and 12 mutants of its own.
- **F1 (reproduced).** `generation` only tests an expected generation above the stored one. The owner check `h.Owner != runner` → `(h.Owner.Nonce != runner.Nonce || h.Owner.Generation < runner.Generation)` survives the child and the whole parent (controller copy of `af22040b`: rc 0, 0 FAIL). Adding `runnerRun(t, pp, pp, 0, "UPDATE operator_runner_state SET generation = 2", nil, false)` kills it at `:135` (controller copy: rc 1). The plan's row and mutant are met; the gap is the other direction.
- **F2.** The positive direct-selection failure in `bySelection` reads `fixture row for %q`; under the `<>` mutant that line is the kill, so the message misleads.
- **F3 (equivalent).** `a.Kind` → `h.Readiness` in `Available` (the SELECT already binds readiness to the kind) and dropping `singleton = 1` (PK plus `CHECK (singleton = 1)`) survive and are equivalent. A `WithoutCancel` query is killed only by `TestProductionContextRoots`, as E5(d) allows.
- **F4 (judge setup).** A `TMPDIR` under `.judge/` inside the worktree makes `TestProductionGoSurface` fail on Go's own `_testmain.go`; with `GOTMPDIR` outside the tree the same run is rc 0.
- **F5.** `stale`/`fresh` and `skew`/`now` share their negatives (about 4 avoidable lines); nothing the plan asks for is missing.

**Amendment E8:**
- **(a)** S2c6 adds F1's row to `TestOnboardingClaim/runner/generation` (a stored generation above the expected one refuses) and renames F2's message to `selection of %q`; both count against S2c6's budget. S2c6's own claim children witness owner generation in both directions.
- **(b)** Judge directives set `GOTMPDIR` outside the worktree and run `TestProductionGoSurface` before creating `.judge/` copies (F4).
- **(c)** S2c6 routes against S2c′'s remaining **795** (1,000 − 205). Re-estimate it at E5(c) before routing and re-split over 225 (planned 211, two new writer sites, the `/sites` 5 census and `claim` children).

## S2c6a result, judge r1 and amendments E9–E10 (controller, iteration 560)

**Amendment E9 (re-estimate and split before routing, per E5(c)/E8(c)).** S2c6 was re-estimated at about **330** against the plan's 211: production ~58, registration ~6, E8(a) ~3, a claim helper ~35 and 23 children at ~10 each. That is over the 225 re-split line, so S2c6 was split at whole table rows before routing:
- **S2c6a** (this run): all production, the writer registration, E8(a), the claim helpers and the children `profile-propose`, `preset-create`, `cancelled`, `requested`, `decode`, `hash`, `offline`, `ignore` (the method's own Go guards and its success and commit witnesses).
- **S2c6b** (next): `key`, `revision`, `digest`, `state`, `early`, `due` (direct-writer WHERE probes), `swept`, `expiry`, `deadline`, `old`, `reader`, `begin`, `missing`, `foreign`, with their table mutants, plus E10(a)–(b). S2c6b is the S2c6 exit (Gc + U).

**Delivered in one run** (Anthropic `claude-sonnet-5-5` through the claude lane recipe, 318 s; codex and OpenRouter were over ration), commit `4c3f3b3e`: `host/store/onboarding_claim.go` **+53** (plan 58), `onboarding_claim_test.go` **+137/−1**, `onboarding_transition_drift_test.go` **+2** (plan 6) = **193 of 225/250**. S2c′ stands at **398 of 1,000**.
- `ClaimOnboarding(ctx, cas, runner, now)` follows the S2c6 paragraph in order on one transaction: the shared `beginOnboardingWrite` and `onboardingWriteRow`; `expired` and `onboardingExpired` → `ErrOperatorExpired` before readiness; `state != "confirmed"` → `ErrOperatorConflict`; strict `DecodeOnboardingAction` (its error unchanged) and `sha256(envelope) != cas.Digest` → conflict; `onboardingRunner` on the tx; the private `claimOnboardingCAS` (the plan's SQL block, binding `runner.Nonce, runner.Generation, cas.ID, cas.Generation, cas.Digest[:], now, now`, ending in `operatorChangedOne`); commit. No production caller.
- `checkOnboardingWriters` registers the claim writer (`onboarding_claim.go`, destination `claimed`, sources `confirmed`, line 12): five writers.
- `TestOnboardingClaim/claim`: the eight group-A children. Every refusal compares `confirmCase.dump` plus `operator_runner_state` before and after. `decode` and `hash` drop `onboarding_immutable_review` in the fixture's own store to change the envelope; the claim UPDATE touches none of the columns that trigger guards.
- E8(a): `runner/generation` refuses a stored generation above the expected one, and `bySelection`'s message reads `selection of %q`.

**Runner** (`world-iter560/run-scratch/outside-s2.sh`, re-pinned to `53c2c937`, byte-identical to `af22040b` outside `design_docs/`). New legs `named-s2c6a` (the `named-s2c5` set + `TestOnboardingClaim/claim` and its eight group-A children) and `named-s2c6` (all 23 claim names, the S2c6b leg); TOUCHED gains `onboarding_claim.go`; `no-onboarding-caller` allows at most one `ClaimOnboarding` declaration, in `onboarding_claim.go`, and no other reference, with an injected scan-only use as a live control; `build-pair` renames and injects `ClaimOnboarding`.
- Base negative control at `53c2c937`: `named-s2c6a-store` rc 3 with exactly the nine S2c6a names missing and `named-s2c6-store` rc 3 with exactly 23 (439 passes each); `named-s2c5` and `no-onboarding-caller` green; `build-pair` rc 3 on `ClaimOnboarding declaring files=0`.
- Commit fence at `4c3f3b3e`: Gc plus `verify_ail`, `broker-guard`, `boundary`, `build`, `ripple` and `authority`, every leg rc 0 (`named-s2c6a-store` 448 passes, `race` 413, `broker-guard` 41); `build-pair` refuses all five injected uses by name.

**Judge r1** (Agent `opus` — resolver `reroute opus generator-equals-judge`; slot `judge-1` at `4c3f3b3e`; `GOTMPDIR` outside the worktree per E8(b)): **PASS 94, 0 blocking**, 6 non-blocking. It re-ran every plan-named S2c6a kill from the plan text on its named child, the E8(a) mutant in both directions (survives on the base test file, killed at `:184`), all seven machine-plan `sites` edits and the `begin` census kill, and 19 mutants of its own (9 killed).
- **F1 (reproduced).** Every claim child publishes owner `{runner, 1}`, so a call site that pins the expected generation to 1 (`onboardingRunner(ctx, tx, OperatorOwner{Nonce: runner.Nonce, Generation: 1}, a, now)`) survives the whole `claim` group (controller copy of `4c3f3b3e`: control rc 0, mutant rc 0 with 0 FAIL, restore sha-identical). The persisted generation is witnessed in both directions only at the value 1. → **E10(a)**.
- **F2.** The runner clock `now` → `now+1` at the call site survives, because each probe publishes its heartbeat at its own clock (age 0, as the plan prescribes); `now-1` is killed. → **E10(b)**.
- **F3.** The four survivors that edit the expiry checks and the time binds are owned by S2c6b (`swept`, `expiry`/`due`, `due`, `early`); `/sites` cannot see bind edits.
- **F4.** The registered line is documentation (E4(a)); no kill is credited to it.
- **F5.** `decode` and `hash` share about 8 lines of setup. No change.
- **F6.** The executor's report is terse but every claim the judge checked reproduced.

**Amendment E10:**
- **(a)** S2c6b adds one public claim against a heartbeat whose owner generation is not 1: the claim with expected generation +1 and with −1 each refuses with `ErrOperatorRunner` and unchanged durable state, and the exact owner claims and persists that generation (F1).
- **(b)** S2c6b adds one success at heartbeat age 9 (for example published at 1590, claimed at 1599), so a forward skew of the readiness clock is witnessed (F2).
- **(c)** S2c6b routes against S2c′'s remaining **602** (1,000 − 398). Re-estimate it at E5(c) before routing (14 children plus E10, reusing the S2c6a helpers); re-split over 225.

## S2c6b result, judge r1 and amendment E11 (controller, iteration 561)

**Re-estimate before routing (E10(c)).** S2c6b was re-estimated at about **160** (a direct-writer helper ~20, the 14 children at ~6–12 each, E10 ~17), under 225, so it routed whole with a pre-declared split order (E10; the direct-writer group; `swept expiry`; the access matrix). No split was needed.

**Delivered in one run** (Anthropic `claude-sonnet-5-5` through the claude lane recipe, 425 s; codex and OpenRouter were over ration), commit `603b6027`: `host/store/onboarding_claim_test.go` **+219/−0**, test only; `onboarding_claim.go` is unchanged. S2c6 is complete (S2c6a 193 + S2c6b 219 = 412 against the plan's 211), and S2c′ stands at **617 of 1,000**.
- Helpers: `direct` drives `claimOnboardingCAS` on a rolled-back writer tx (a hit changes one row; a miss changes none, leaves the row identical on the tx and is the typed conflict, never a SQLite code); `state` reads the raw state and `terminal_at`; `expire` runs `sweepOnboardingActions` at 1600 on a writer tx, requires count 1, commits and requires `expired` at 1600.
- `key`, `revision`, `digest` (one table-driven loop, child names unchanged), `state`, `early`, `due`: each a direct miss, a direct hit neighbour and the public probe (`ErrOperatorMissing` for the absent ID; conflict, or `ErrOperatorExpired` at 1600 for `due`).
- `expiry`: the claim at 1600 is refused and the raw row stays `confirmed` with no `terminal_at` until the sweep persists it. `swept`: after the sweep, a claim at 1599 is refused; an unswept twin claims at 1599.
- `deadline`, `old`, `reader`, `begin`, `missing`, `foreign`: the S2c4 access matrix on the claim's public path, each with a positive neighbour.
- E10(a) `generation`: a second `beat` republishes the owner at generation 2; expected 3 and 1 refuse with `ErrOperatorRunner`; the exact owner claims and the reopened row holds owner generation 2 at generation 3. E10(b) `aged`: age 9 claims; an age-10 twin refuses.

**Runner** (`world-iter561/run-scratch/outside-s2.sh`, re-pinned to `7170165e`, byte-identical to `4c3f3b3e` outside `design_docs/`). New leg `named-s2c6b` = `named-s2c6` (all 23 claim names) + `claim/generation` and `claim/aged`.
- Base negative control at `7170165e`: `named-s2c6b-store` rc 3 with exactly the 16 new names missing (448 passes); `named-s2c6a`, `no-onboarding-caller` and `build-pair` green on the same tree.
- Commit fence at `603b6027`: Gc plus `verify_ail`, `broker-guard`, `boundary`, `build`, `ripple` and `authority`, every leg rc 0 (`named-s2c6b-store` 464 passes with all 25 claim names, `race` 429, `broker-guard` 41). The U legs are recorded in the iteration 561 log.

**Judge r1** (Agent `opus` — resolver `reroute opus generator-equals-judge`; slot `judge-1` at `603b6027`; `GOTMPDIR` outside the worktree per E8(b)): **PASS 92, 0 blocking**, 5 non-blocking. It re-ran every plan-named S2c6b edit from the plan text on its named child, the three E10 mutants in both directions (each survives the base test file, and is killed at `:513`, `:516`, `:522`), and 12 production mutants of its own (all killed).
- **N1 (reproduced from the executor's own log).** The S2c4 H edit `onboarding_actions.go:48` `err = ErrOperatorMissing` → `err = sql.ErrNoRows` is credited as a `missing` kill at `:485`, but `:485` is `newConfirmCase` (setup): the fixture's admission relies on that sentinel. → **E11(a)**.
- **N2.** `direct` names the SQLite code on a typed-conflict failure but does not pin 1811; the `state` mutant's observed code is 1811 (`:399`). The preamble requires the code to be named and the typed conflict to be absent, which it is.
- **N3.** 219 is under 225 but about 60 over the re-estimate; the helpers carry most of it. About 10 lines could be shared; no witness could be dropped.
- **N4.** The zero-change and row-identity checks on a direct miss are redundant against the WHERE mutants, as at S2c3; E2(a) requires them.
- **N5.** The reopened owner-generation check in `generation` is the only witness of the E10(a) bind edit; weakening it lets the bind mutant survive.

**Amendment E11:**
- **(a)** Premise found false: the S2c4 access-matrix H edit at `onboarding_actions.go:48` is not observable by any claim or confirmation child, because every fixture is admitted through `RequestOnboardingDraft`, which relies on `ErrOperatorMissing` (`onboarding_actions.go:145`); the edit fails setup (`onboarding_claim_test.go:485`, `onboarding_confirm_test.go:353`), which earns no kill under the Checkpoints preamble. Missing-row propagation is witnessed on the child's own assertion by the method's lookup-return edit (`:490`). S2c7 and later checkpoints record that edit as setup-killed, not as a kill, and every mutant harness rejects a diagnostic whose line is a fixture constructor.
- **(b)** S2c7 routes against S2c′'s remaining **383**. Re-estimate it at E5(c) before routing; the `direct`, `state` and `expire` helpers are reusable. S2c8 routes in S2c′ only if its own re-estimate fits what remains after S2c7; otherwise S2c′ exits at S2c7 with Gc + U and S2c8–S2c9 open the next sub-sprint (the E5(b) precedent).

## S2c7a result, judge r1 and amendments E12–E13 (controller, iteration 562)

**Amendment E12 (re-estimate and split before routing, per E5(c)/E11(b)).** S2c7 was re-estimated at about **235** against the plan's 153: production ~30, registration ~2, a public `cancel` helper and a draft fixture ~45, and 16 children at ~10 each. That is over the 225 re-split line, so S2c7 was split at whole table rows before routing, as E9 split S2c6:
- **S2c7a** (this run): all production, the writer registration and the group-A children `draft`, `requested`, `confirmed`, `claimed`, `ignore`, `retained` (the method's success, guard and commit witnesses).
- **S2c7b** (next): `deadline`, `old`, `reader`, `begin`, `missing`, `foreign` (the access matrix on the cancel path) and `key`, `stale`, `early`, `due` (direct-writer WHERE probes), with their table mutants.

**Delivered in one run** (Anthropic `claude-sonnet-5-5` through the claude lane recipe, 333 s; codex and OpenRouter were over ration), commit `dd799c15`: `host/store/onboarding_cancel.go` **+30** (plan 30), `onboarding_claim_test.go` **+94**, `onboarding_transition_drift_test.go` **+2** (plan 6) = **126 of 225/250**. S2c′ stands at **743 of 1,000**.
- `CancelOnboarding(ctx, id, generation, now)` follows the S2c7 paragraph: the shared `beginOnboardingWrite` and keyed `onboardingWriteRow` (store identity), the private `cancelOnboardingCAS` holding the plan's SQL block verbatim (binds `now, id, generation, now, now`, ending in `operatorChangedOne`), commit. No Go state or time check; no production caller.
- `checkOnboardingWriters` registers the cancel writer (`onboarding_cancel.go`, destination `cancelled`, sources `confirmed, draft, requested`, line 9): six writers.
- `TestOnboardingClaim/cancel`: the six group-A children. A public `cancel` helper compares `durable` before and after every refusal and names any SQLite code; `draft`, `requested` and `confirmed` compare the whole reopened row with only state, `terminal_at` (1599) and generation (+1) patched, then refuse a claim; `claimed` stays owned at generation 3 (the relaxed IN list hits the owner CHECK, SQLite **275**, as the plan predicts); `ignore`; `retained` (an identical-proof `ConfirmOnboarding` retry after reopen returns `cancelled` with last use 1010 and count 2).

**Runner** (`world-iter562/run-scratch/outside-s2.sh`, re-pinned to `407be9a0`, byte-identical to `603b6027` outside `design_docs/`). New legs `named-s2c7a` (the `named-s2c6b` set + `TestOnboardingClaim/cancel` and its six group-A children) and `named-s2c7` (all 17 cancel names, the S2c7b leg); TOUCHED gains `onboarding_cancel.go`; `no-onboarding-caller` allows at most one `CancelOnboarding` declaration, in `onboarding_cancel.go`, and no other reference, with an injected scan-only use as a live control; `build-pair` renames and injects `CancelOnboarding` (six APIs).
- Base negative control at `407be9a0`: `named-s2c7a-store` rc 3 with exactly the seven S2c7a names missing and `named-s2c7-store` rc 3 with exactly 17 (464 passes each); `named-s2c6b` and `no-onboarding-caller` green; `build-pair` rc 3 on `CancelOnboarding declaring files=0`.
- Commit fence at `dd799c15`: Gc plus `verify_ail`, `broker-guard`, `boundary`, `build`, `ripple` and `authority`, every leg rc 0 (`named-s2c7a-store` 471 passes, `race` 436, `broker-guard` 41); `build-pair` refuses all six injected uses by name.

**Judge r1** (Agent `opus` — resolver `reroute opus generator-equals-judge`; slot `judge-1` at `dd799c15`; `GOTMPDIR` outside the worktree per E8(b)): **PASS 94, 0 blocking**, 5 non-blocking. It re-ran every plan-named S2c7a edit from the plan text on its named child (the 275 code observed), the machine plan's `sites` edits (state, and key drift in file, destination, sources and SQL), and 7 production mutants of its own (all killed); its survivors are owned by S2c7b (`stale`, `early`, `due`, `missing`, `foreign`, the access matrix) or are the E4(a) registered line.
- **N1 (reproduced by the controller).** The keyed-lookup edit `onboarding_confirm.go:29` `WHERE id = ?` → `WHERE id <> ?` is killed only by `requested` (`:575`, its own assertion). `draft` survives (its store holds two rows, so the lookup returns the sibling and the keyed UPDATE still cancels the draft; controller copy of `dd799c15`: rc 0), and the `confirmed`, `claimed` and `ignore` failures are at `k.confirm` (setup, E11(a)). The executor's report credited those setup lines. → **E13(a)**.
- **N2.** Two mutant labels in the executor's report are wrong ("key drift" was a SQL-text drift; one own-mutant label). The judge ran the real key drift; all killed.
- **N3.** The post-cancel claim is refused by `ClaimOnboarding`'s state check and, independently, by the claim SQL's `state = 'confirmed'`; only `draft` kills a disabled state check. The plan row names no claim-side mutant, and S2c6 `claim/cancelled` owns that guard. No change.
- **N4.** The registered line 9 → 10 survives `/sites` (E4(a), documentation). **N5.** The `cancel` helper names any SQLite code but does not pin 275, as S2c6's `direct` (accepted there).

**Amendment E13:**
- **(a)** S2c7b's `missing` and `foreign` are the keyed lookup's own witnesses on the cancel path; its report credits a kill only on the child's own assertion line, never on `k.confirm` or another fixture call (E11(a)).
- **(b)** S2c7b routes against S2c′'s remaining **257** (1,000 − 743). Re-estimate it at E5(c) before routing (ten children reusing the `cancel` helper and the S2c6b `direct` idiom; a direct cancel probe helper).
- **(c)** S2c8 (planned 221) cannot fit in what remains after S2c7b at any measured rate, so **S2c′ exits at S2c7b with Gc + U**, and S2c8–S2c9 open the next sub-sprint (the E5(b) and E11(b) precedent). The sprint counter rebases there; G and the JSON cumulative do not.

## S2c7b result, judge r1 and amendment E14 (controller, iteration 563)

**Re-estimate before routing (E13(b)).** S2c7b was re-estimated at about **120** (a direct-cancel helper ~25, the access matrix 6 × ~10, the four direct-writer children 4 × ~8) against S2c′'s remaining **257**, so it routed whole with a pre-declared split order (the helper and `key stale early due`; `deadline old reader begin`; `missing foreign`). No split was needed.

**Delivered in one run** (Anthropic `claude-sonnet-5-5` through the claude lane recipe, 485 s; codex was over ration), commit `0484d655`: `host/store/onboarding_claim_test.go` **+128/−0**, test only; `onboarding_cancel.go` is unchanged since S2c7a. S2c7 is complete (S2c7a 126 + S2c7b 128 = 254 against the plan's 153), and S2c′ closes at **871 of 1,000**.
- `directCancel` drives `cancelOnboardingCAS` on a rolled-back writer tx, as `direct` does for the claim writer: a hit changes one row; a miss changes none, leaves the row identical on the tx and is the typed conflict, never a SQLite code.
- `deadline`, `old`, `reader`, `begin`: the S2c4 access matrix on `CancelOnboarding`'s public path (confirmed fixture, generation 2), each refusal through the `cancel` helper's durable compare (`old` inline), each followed by a successful cancel of the same fixture.
- `missing`, `foreign`: single-action **requested** fixtures, so the keyed lookup's `id <> ?` mutant fails on the child's own line (E13(a)); a confirmed fixture killed it in `k.confirm` setup on the executor's first draft.
- `key`, `stale`, `early`, `due`: a direct miss (absent ID; generation 1; 999; 1600), a direct hit neighbour (real ID; generation 2; 1000; 1599) and the public probe (`ErrOperatorMissing` for the absent ID, otherwise the typed conflict with durable state unchanged), then a public success.

**Runner** (`world-iter563/run-scratch/outside-s2.sh`, re-pinned to `01a6d7f4`, byte-identical to `dd799c15` outside `design_docs/`; no leg changed — `named-s2c7` carried all 17 cancel names since 562).
- Base negative control at `01a6d7f4`: `named-s2c7-store` rc 3 with exactly the ten S2c7b names missing (471 passes); `named-s2c7a`, `no-onboarding-caller` and `build-pair` green.
- Exit fence at `0484d655` (E13(c): Gc + U): see the iteration 563 log for every leg; `named-s2c7-store` 481 passes with all 17 cancel names, `race` 446, `broker-guard` 41.

**Judge r1** (`pi:openrouter/minimax/minimax-m3` — resolver `reroute pi:openrouter/minimax/minimax-m3 generator-equals-judge`; slot `judge-1` at `0484d655`; PI handshake acked; `GOTMPDIR` outside the worktree per E8(b)): **PASS 100, 0 blocking**, 6 non-blocking. It re-ran every plan-named S2c7b edit from the plan text on its named child (each killed on the child's own line; the `onboarding_actions.go:48` H edit setup-killed at `:706`, the `newConfirmCase` line, per E11(a)) and seven mutants of its own (two compile failures, not kills).
- **F1.** The controller's directive said a requested fixture sits at generation 1; it is at 2 (`FreezeOnboardingDraft` advances it). The executor used `k.row.Generation`. → **E14(b)**.
- **F2.** The H edit is setup-killed, as the executor labelled it.
- **F3, F4.** Weakening the `cancel` helper's durable compare or `directCancel`'s row identity survives every current mutant; E2(a) requires both. No change.
- **F5.** The executor's `key` kill line was `:722`; the real line is `:720` (`k.directCancel(t, "absent", …)`, controller-checked).
- **F6.** `TestProductionGoSurface` fails once `.judge/` copies exist under the worktree; the E8(b) run before them was green.
- Its OWN-MUT-5 (skip the writer) survives the access-matrix children, whose positive neighbours check only the error; S2c7a `draft`, `requested` and `confirmed` kill it on the reopened row. No change.
- **Controller reproduction:** the keyed-lookup edit `onboarding_confirm.go:29` `WHERE id = ?` → `WHERE id <> ?` on a copy of `0484d655` (control rc 0): `missing` rc 1 at `:707` and `foreign` rc 1 at `:713`, each the child's own `k.cancel` refusal; restore sha-identical.

**Amendment E14:**
- **(a)** S2c′ **exits at S2c7b** (E13(c)) at **871 of 1,000**. S2c8 and S2c9 open sub-sprint **S2c″**; its counter starts at 0 against the same 1,000 (planned 221 + 194 = 415). G and the JSON cumulative do not reset.
- **(b)** Premise found false (controller directive, not plan): a `newConfirmCase` fixture is `requested` at **generation 2**, not 1 — the freeze advances it. Later directives take the generation from the fixture.
- **(c)** S2c8 routes next as S2c″'s first checkpoint. Re-estimate it at E5(c) before routing (`host/authority/judge_onboarding.go` is a new package surface: vet, compile and `authority` join the fence per the S2c8 table row); re-split over 225.

## S2c8a result, judge r1 and amendment E15 (controller, iteration 564)

**Re-estimate before routing (E14(c)).** S2c8 was re-estimated at about **340** against the plan's 221: both judges ~62, an onboarding rig in package `authority` ~50 (the store fixture is not importable there), and 22 children at ~10 each. That is over the 225 re-split line, so S2c8 was split before routing:
- **S2c8a**: `JudgeOnboardingAction`, the rig, and the first three S2c8 table rows (`profile-propose preset-create`, `mint allowance start finish`, `shape length consumed`), estimated ~175, with a pre-declared stop order (production + rig + `profile-propose preset-create`; `shape length consumed`; `mint allowance start finish`).
- **S2c8b**: `RecheckOnboardingAction` and the last four rows (`parse unknown closed key`, `counter revoked expiry`, `recheck signer`, `moved forged late lost`).

**Delivered in one run** (Anthropic `claude-sonnet-5-5` through the claude lane recipe, 379 s; codex was over ration), commit `18c30f12`: `host/authority/judge_onboarding.go` **+52** and `host/authority/judge_onboarding_test.go` **+192**, two new files, 244 own changed lines. S2c″ stands at **244 of 1,000**.
- `JudgeOnboardingAction(ctx, ro, row, raw, now)` refuses a digest or challenge that is not 32 bytes before any conversion and a non-strict envelope (both `JudgeStepRequest`), parses only a passkey assertion (`JudgeStepParse`), takes the approver from `passkeyApprover` on `ro`, and judges `approval.ConfirmOnboardingAction` with admission from the row (`Consumed: row.State != "requested"`, the stored digest, the SHA-256 of the stored bytes) at `JudgeStepLaw`. It takes no approver, writes nothing and returns no proof with an error.
- `obOpen` builds a canonical profile-propose or preset-create action with a multi-line review, requests and freezes it on a `jgRig` store (generation from the draft row, E14(b)), optionally cancels it, and reads it on a read-only handle. `obJudge` reads the passkey's counter and last use back unchanged around every call, success and refusal.
- Children: `profile-propose`, `preset-create` (proof binds, `webauthn:mark-mac`, counter 2); `mint` (`MessageHash`), `allowance` (SHA-256 of `AllowanceMessage`), `start` (`OperatorActionMessageHash`), `finish` (`VerbMessageHash`), each signed by the same enrollment over the same digest, challenge and expiry and refused with `ErrChallenge` at the law; `shape` (one trailing space, `ErrOnboardingDecode`); `length` (31 and 33 bytes for each field); `consumed` (a cancelled row, `RefuseConsumed`).
- **Size deviation, adjudicated.** 244 is over the plan's 225 planning line and under its 250 hard cap. The directive's stop rule would have moved `mint allowance start finish` (~23 lines) to S2c8b; the executor delivered them and flagged it. Accepted at 244: the plan's own allocation rule is "plan at most 225, hard cap 250", every child is green and witnessed, nothing was trimmed, and re-landing the ~23 lines as a separate run would cost more than it saves (the S2b8b precedent landed at 249/250). The deviation is from the directive's stricter stop rule, and it is recorded here. The judge reached the same adjudication independently (F5).

**Runner** (`world-iter564/run-scratch/outside-s2.sh`, re-pinned to `e0508b85`; byte-identical to `e2aa0437` outside `design_docs/`):
- `named-s2c8a` = `named-s2c7` + `./host/authority` `TestOnboardingJudge` with the nine E15 group-A children + `TestJudgeAssertionIsTheCLIJudge`; `named-s2c8` carries all 22 for S2c8b.
- `race` also runs `^TestOnboardingJudge$` in `./host/authority` once the test file exists; `no-exec-site` covers `judge_onboarding.go`.
- `no-onboarding-caller`: each authority judge declared at most once, in `judge_onboarding.go`, and otherwise unreferenced; `approval.ConfirmOnboardingAction` at most once in `onboarding_proof.go` and at most once in `judge_onboarding.go`; `approval.CheckOnboardingAction` at most once, there only. Duplicate and moved live controls are built in.
- `build-pair` renames the declared judges to private probe names, builds `authority`, `daemon` and `worldd`, and requires an original-name use in a disposable daemon file importing `authority` to fail naming the judge.
- **Base negative control** (`base-1` at `e0508b85`): `named-s2c8a-authority` rc 3 with exactly `TestOnboardingJudge` and its nine children missing, while the store (481 passes), approval, preview and sketch (186/186) parts are green; `no-onboarding-caller`, `build-pair` and `no-exec-site` green with no judge declared.
- **Live controls** on scratch copies of `18c30f12` (the plan's V35 instruction): the unmodified copy is green on `no-exec-site`, `no-mint-judge` and `no-onboarding-caller`; `exec.Command("probe")` in the judge file reds `no-exec-site` (exec sites=1); `JudgeAssertion` in it reds `no-mint-judge` (references=1); a second `ConfirmOnboardingAction` call in it, a `JudgeOnboardingAction` use in the daemon and a `CheckOnboardingAction` call in the daemon each red `no-onboarding-caller` on their own line.
- **Commit fence** at `18c30f12` (the S2c8 row: Gc + `authority`): all 25 legs rc 0. `named-s2c8a-store` 481 passes with every earlier family, `named-s2c8a-authority` 25 (all nine judge children), `race` 456 (446 + `TestOnboardingJudge`), `build-pair` refuses the injected judge use by name.

**Judge r1** (Agent `opus` — resolver `reroute opus generator-equals-judge`; slot `judge-1` at `18c30f12`; `TestProductionGoSurface` run before any `.judge/` copy and `GOTMPDIR` outside the worktree per E8(b)): **PASS 84, 0 blocking**, 7 non-blocking (fidelity 20, gates 20, mutation 21, size 9, safety 14). Every gate green; it re-ran all 12 plan-named child kills from the plan text (each on the child's own line, none setup-killed, none a compile error or panic) and 15 mutants of its own (4 killed, 1 owned by S2c8b, 2 equivalent, 2 gaps, 1 compile error, 1 panic, 5 test-side weakenings).
- **F1. Premise found false (controller directive, not plan).** The controller read the plan's `allowance` sibling as `world-allowance/v1`. No passkey signs that domain: `AllowanceMessage` is used only by `VerifyAllowanceSSHSIG` (`host/approval/allowance.go:251`), and the passkey grant judges through `authority.JudgeAssertion` with a synthetic `MintRequestRow` (`host/daemon/surface_allowances.go:517-526`), i.e. the `world-approval/v1` mint message, as design row P12/(c) and V30 (`w-ui-profile-propose-and-presets.md:39,141,146`) and the plan's "shared mint-shaped fixture twice with distinct payload digests for grant and mint" say. Controller-reproduced (grep of every `AllowanceMessage(` caller; the grant call site read). Not blocking: `mint` already refuses `world-approval/v1` over the row's own digest, and W6 is the guard either way. → **E15(d)**.
- **F2. Gap.** The mutant `StoredDigest: [32]byte(row.Digest.V)` → `StoredDigest: sha256.Sum256(row.Envelope.V)` (`judge_onboarding.go:42`) survives every S2c8a child, and no S2c8b row names a row-digest edit. Controller-reproduced on a copy of `18c30f12`: control rc 0, mutant rc 0. → **E15(e)**.
- **F3.** `consumed` witnesses only a cancelled row; `Consumed: row.State == "cancelled"` survives. Within the plan's letter ("Cancelled gives RefuseConsumed"). → **E15(f)**.
- **F4.** The 31-byte arms of `length` can only fail by a panic at the `[32]byte` conversion, which the preamble never credits; the plan's `< 32` mutants die on the 33-byte arms. Inherent to "refuse before conversion"; no change.
- **F5.** Size, adjudicated above. Also: the machine plan's `file_budgets` for all of S2c8 give the test file 159 lines, already exceeded by S2c8a's 192. → **E15(g)**.
- **F6.** `obJudge`'s counter and last-use read-back and `obRefused`'s verdict check never decide a result: nothing can write through a read-only handle, and `Admit` tests `Consumed` first. They satisfy the plan's sentence literally; no change.
- **F7.** It agrees with both executor deviations (`filepath.EvalSymlinks` in the rig — a request's `Store` is the store's resolved path and macOS temp dirs sit under `/var → /private/var`; the shared `||` length line, whose two spans each mutate independently).

**Amendment E15:**
- **(a)** S2c8 lands as **S2c8a** (above) + **S2c8b**: `RecheckOnboardingAction` (`host/authority/judge_onboarding.go`) and the 13 children `parse unknown closed key counter revoked expiry recheck signer moved forged late lost`, with their table mutants, reusing `obOpen`, `obSign`, `obJudge` and `obRefused`. The runner's `named-s2c8` leg carries all 22 names.
- **(b)** S2c8b routes against S2c″'s remaining **756** (1,000 − 244). Re-estimate it at E5(c) before routing (one ~27-line production function and 13 children at ~10) and re-split over 225.
- **(c)** The executor's own mutant `Now: now` → `Now: row.CreatedAt` survives S2c8a, because the valid row is also admitted at creation time. It is the plan's `expiry` row mutant, so S2c8b's `expiry` child must kill it.
- **(d)** Premise found false (controller directive): S2c8b changes `allowance` to sign `approval.MessageHash` (`world-approval/v1`) over a distinct grant payload digest with the row's challenge and expiry — the plan's mint-shaped grant fixture — and keeps the W6 kill (F1).
- **(e)** S2c8b adds a row-digest witness: the row's digest column replaced by 32 other bytes refuses at `JudgeStepLaw` with `approval.RefuseDigestMismatch`, killing `StoredDigest: sha256.Sum256(row.Envelope.V)` on its own line (F2).
- **(f)** S2c8b adds a confirmed-row arm to `consumed` (plan item 4: never re-authorize on replay), killing `Consumed: row.State == "cancelled"` (F3).
- **(g)** The machine plan's S2c8 `file_budgets` (62 + 159) and `estimated_increment` (221) are superseded by E15's re-estimate; S2c8b carries its own E5(c) estimate, and these JSON fields are not a gate.

## S2c8b1 result, judge r1 and amendment E16 (controller, iteration 565)

**Re-estimate before routing (E15(b)).** S2c8b was re-estimated at about **237** against S2c″'s remaining 756: `RecheckOnboardingAction` ~27 and a recheck helper ~15, 13 children at ~12 (the S2c8a rate with its rig reused), E15(d)–(f) ~27 and rig variants (setup hooks, a signing count, a judging time) ~12. That is over the 225 re-split line, so S2c8b was split at whole table rows before routing:
- **S2c8b1**: the seven children judged through the existing `JudgeOnboardingAction` (`parse unknown closed key`, `counter revoked expiry`) plus E15(c)–(f), test-only, estimated ~125, with a pre-declared stop order (`parse unknown closed key`; `counter revoked expiry` with E15(c); E15(d)–(f)).
- **S2c8b2**: `RecheckOnboardingAction` and the last two rows (`recheck signer`, `moved forged late lost`).

**Delivered in one run** (Anthropic `claude-sonnet-5-5` through the claude lane recipe, 303 s; codex was over ration), commit `7317ce09`: `host/authority/judge_onboarding_test.go` **+89 −12**, 101 own changed lines, one file, `JudgeOnboardingAction` unchanged. S2c″ stands at **345 of 1,000**.
- Rig: `obOpen` takes `pre` hooks run on the writer with the frozen row before the read-only handle opens (`obSQL` for SQL setup, a `ConfirmOnboarding` call for E15(f)); `obAssert` signs with a chosen passkey and count; `obJudgeAt` judges at a chosen time with the expected stored count. `obSign` and `obJudge` delegate to them, so every S2c8a child keeps its assertions.
- Children: `parse` (an SSHSIG by `jgSigner`, `y\n` and an empty artifact, each `JudgeStepParse` with `approval.ErrPasskeyResponse`); `unknown` (a stranger passkey, `JudgeStepUnknownKey`, `ErrNotEnrolled` and its raw ID); `closed` (the read-only handle closed, `JudgeStepStore`; no counter read-back, since it needs the closed handle); `key` (`public_key = X'00'`, `JudgeStepStoredKey` naming `mark-mac`); `counter` (count 1 against the stored 1, `ErrSignCountRegression`); `revoked` (`revoked_at = 950`, `ErrApproverRevoked`); `expiry` (judged at the row's own `ExpiresAt`, `RefuseExpired`).
- E15(c): `expiry` kills `Now: now` → `Now: row.CreatedAt`. E15(d): `allowance` signs `approval.MessageHash` over `sha256("grant")` with the row's challenge and expiry; `AllowanceMessage` no longer appears in the file. E15(e): `shape` adds a row-digest arm (32 bytes of 7) refused with `RefuseDigestMismatch`. E15(f): `consumed` adds a confirmed row (`ConfirmOnboarding` at 1010 with a count-2 assertion, CAS from the frozen row the API returned) judged with a count-3 assertion and refused with `RefuseConsumed`.
- Executor evidence (then checked): fence under G with **204** names (210 minus the six S2c8b2 names), every line `true`; 17 `--- PASS` (16 children + parent); each child alone green; `-count=10` and `-race -count=2` green; whole `./host/authority` green; `TestProductionGoSurface` and `TestProductionContextRoots` green. Every plan and amendment mutant killed on its named child's own line, including the lookup-error edit on each of `unknown`, `closed` and `key` and the law-step edit on each of `counter`, `revoked` and `expiry`.

**Runner** (`world-iter565/run-scratch/outside-s2.sh`, re-pinned to `15b0ceca`): `named-s2c8b1` = `named-s2c8a` + the seven E16 children (16 judge names); `named-s2c8` (all 22) stays the S2c8b2 leg.
- **Base negative control** (`base-1` at `15b0ceca`): `named-s2c8b1-authority` rc 3 with exactly the seven new children missing; store 481 passes, approval, preview and sketch (186/186) green.
- **Commit fence** at `7317ce09`: all 26 rc files 0. `named-s2c8b1-authority` 32 passes with all 16 judge children, `race` 463 (456 + 7), `no-mint-judge`, `no-exec-site`, `no-onboarding-caller` and `build-pair` green.

**Judge r1** (Agent `opus` — resolver `reroute opus generator-equals-judge`; slot `judge-1` at `7317ce09`; store censuses run before any copy, all scratch outside the worktree): **PASS 97, 0 blocking**, 5 non-blocking (fidelity 23, gates 20, mutation 24, size 10, safety 20). Every gate green; it re-derived all 13 plan and amendment mutants from the text (each killed on the child's own line, none setup-killed) and ran 22 edits of its own (11 production kills including the `>=`/`>` expiry and `<=`/`<` counter boundaries, 9 fixture edits showing no fixture is vacuous, 1 equivalent for its child, 2 gaps).
- **F1. Gap.** `closed` and `key` check the step and not the cause. Controller-reproduced on an archive of `7317ce09`: `judge_verb.go:54` `Err: err` → `Err: ErrNotEnrolled` leaves `key` green (control rc 0, mutant rc 0). The plan row asks only for "exact steps". → **E16(c)**.
- **F2.** `closed` skips the counter read-back; nothing can write through a closed read-only handle. No change.
- **F3.** The E15(e) witness is an arm of `shape`, not a new child; E15(e) names no child. No change.
- **F4.** `pre` hooks receive the frozen row even when `cancel` is set, whose generation is then stale. No child combines them. → **E16(d)**.
- **F5.** `obOpen` is a `t.Helper()`, so a setup failure reports at the child's `obOpen` line; mutation harnesses must count it as setup. Every credited kill is on an assertion line.

**Amendment E16:**
- **(a)** S2c8b lands as **S2c8b1** (above) + **S2c8b2**: `RecheckOnboardingAction` in `host/authority/judge_onboarding.go` and the six children `recheck signer moved forged late lost`, with their table mutants, reusing `obOpen` (with `pre`), `obAssert`, `obJudgeAt` and `obRefused`. The runner's `named-s2c8` leg carries all 22 names.
- **(b)** S2c8b2 routes against S2c″'s remaining **655** (1,000 − 345). Re-estimate it at E5(c) before routing (~27 production, a recheck helper, six children) and re-split over 225.
- **(c)** S2c8b2 adds `errors.Is(err, approval.ErrCOSEKey)` to `key`, killing `judge_verb.go:54` `Err: err` → `Err: ErrNotEnrolled` on that child's own line (F1). `closed` keeps the step check only: the closed-handle error has no exported sentinel.
- **(d)** A child that needs both `cancel` and a `pre` hook must take the generation from the cancel's result, not from the frozen row (F4); none does today.

## S2c8b2 result, judge r1 and amendment E17 (controller, iteration 566)

**Re-estimate before routing (E16(b)).** S2c8b2 was re-estimated at about **110** against S2c″'s remaining 655: `RecheckOnboardingAction` ~25 with its doc comment, a confirmed-rig helper and a recheck read-back helper ~20, six children ~60, E16(c) ~2. That is under the 225 re-split line, so S2c8b2 routed whole, with a pre-declared stop order (production + `recheck signer` + E16(c); `moved forged late lost`).

**Result** (`ec5f4e5a`, executor `claude-sonnet-5-5`; `judge_onboarding.go` +28 −1, `judge_onboarding_test.go` +89 −1 = **119** own lines):
- `RecheckOnboardingAction(ctx, ro, a, challenge, expiry, now, raw, by)`: `approval.ParseAssertionResponse` (passkeys only) → `JudgeStepParse`; `passkeyApprover` on ro, its error unchanged; `approval.CheckOnboardingAction` over the runner's frozen action, the recorded challenge and expiry, at now → `JudgeStepLaw`; `s.ApprovedBy() != by` → `JudgeStepLaw` with `ErrOperatorApprover` (reused from `judge_operator.go`). No writes; nil proof on every error; `JudgeOnboardingAction` unchanged.
- Rig: `obConfirmed` (the row confirmed on the writer at 1010 by `jgPasskey` at count 2, the confirming bytes captured, then each `pre`), `obRecheck` (the counter and last use read back unchanged at a stated count), `obProved` (signer, `PasskeyUse` ID and count, `Binds`).
- Children: `recheck` (accepted at count 2; with `webauthn_credentials.sign_count` raised to 7 still accepted and `PasskeyUse` still 2), `signer` (`webauthn:mark-ssh`, `ssh:mark-mac`, `""` → `ErrOperatorApprover`), `moved` (revoked at 1015, recheck at 1020 → `ErrApproverRevoked`), `forged` (`Review` altered → `ErrChallenge`), `late` (`now == expiry` → `RefuseExpired`), `lost` (never confirmed → `ErrOperatorCounter`; a stranger → `JudgeStepUnknownKey`, `ErrNotEnrolled`, its raw ID). E16(c): `key` requires `approval.ErrCOSEKey`.
- Executor evidence (then checked): fence under G with the full **210** names (22 under `TestOnboardingJudge/`), every line `true`; 23 `--- PASS`; each child alone, `-count=10` and `-race -count=2` green; every plan and amendment mutant killed on its child's own line; two own mutants killed.

**Runner** (`world-iter566/run-scratch/outside-s2.sh`, re-pinned to `66cd29df`): `named-s2c8` (all 22 judge names), unchanged.
- **Base negative control** (`base-1` at `66cd29df`): `named-s2c8-authority.rc` = 3 with exactly the six S2c8b2 children missing; store 481, approval, preview and sketch (186/186) green.
- **Commit fence** at `ec5f4e5a` (the S2c8 row: Gc + `authority`): all 26 `.rc` files 0. `named-s2c8-authority` 38 passes with all 22 judge children, `race` 469 (463 + 6), `no-onboarding-caller` (the new declaration's doc comment is a standalone line comment, ignored by the API scan) and `build-pair` green.

**Judge r1** (Agent `opus` — resolver `reroute opus generator-equals-judge`; slot `judge-1` at `ec5f4e5a`; censuses before any copy, all scratch outside the worktree): **PASS 97, 0 blocking**, 4 non-blocking (fidelity 24, gates 20, mutation 23, size 10, safety 20). Every gate green; all plan and amendment mutants re-derived from the plan text and killed on the child's own line (the law-error edit on each of `moved forged late lost`); 16 own mutants killed (including the R1 `>=`/`>` and R2 `>`/`>=` boundaries and a recheck proof reporting the live count), 1 equivalent (`Now: 1014` on `moved`: revocation does not depend on now), 1 setup-killed, 2 gaps; test-side weakenings show no arm is vacuous.
- **F1. Gap.** Nothing witnesses the recheck's parse refusal: `return nil, &JudgeError{Step: JudgeStepParse, Err: err}` → `return nil, nil` survives the whole `TestOnboardingJudge` (as does the step edit to `JudgeStepLaw`). Controller-reproduced on an archive of `ec5f4e5a`: control rc 0, mutant rc 0, zero `--- FAIL`. The plan's table names no recheck parse child. → **E17(b)**.
- **F2.** The recheck children pass the bytes handed to `ConfirmOnboarding`, not the stored `Assertion` column (the judge probed them byte-equal, 512 bytes, state `confirmed`). The plan says "reverified stored bytes". → **E17(c)**.
- **F3.** One own mutant was setup-killed only; its recheck-only variant is killed on `recheck`'s own line. No change.
- **F4.** The live-count arm, R1 equality in `late` and the `""` signer are each the sole witness of a guard. Do not trim them.

**Amendment E17:**
- **(a)** S2c8 is **complete**: S2c8a (244) + S2c8b1 (101) + S2c8b2 (119) = 464. **S2c″ stands at 464 of 1,000**, with S2c9 (O04 reconnect and races, planned 194) as its exit with Gc + U.
- **(b)** S2c9's run also adds a recheck parse arm in `host/authority/judge_onboarding_test.go`: an SSHSIG, a typed and an empty artifact on `RecheckOnboardingAction` (inside `parse` or `lost`, no new child name), each `JudgeStepParse` with `approval.ErrPasskeyResponse` and a nil proof, killing `return nil, nil` and the step edit on the recheck's parse return (F1).
- **(c)** The same arm switches `obConfirmed`'s recorded bytes to the row's stored `Assertion.V` column read on the read-only handle (F2), keeping every recheck child's assertions.
- **(d)** S2c9 routes against S2c″'s remaining **536**. Re-estimate it at E5(c) before routing, counting its race rows at ≈2× (each runs a sequential and a raced form) plus E17(b)–(c) (~8), and re-split over 225.

## S2c9a result, judge r1 and amendment E18 (controller, iteration 567)

**Re-estimate before routing (E17(d)).** S2c9 was re-estimated at about **240** against S2c″'s remaining 536: trigger and two-mode helpers ~40, `sequential`+`race` ~55, `changed` ~18, `target` ~25, `cap` ~25, `cancel-first claim-first duel` ~40, E17(b)–(c) ~8, race rows counted at ≈2×. That is over the 225 re-split line, so S2c9 was split at whole table rows before routing:
- **S2c9a**: the rows `sequential, race` and `changed` plus E17(b)–(c), test-only, estimated ~125, with a pre-declared stop order (helpers + `sequential` + `race`; `changed`; E17(b)–(c)).
- **S2c9b**: the rows `target`, `cap` and `cancel-first, claim-first, duel`. S2c9b is S2c″'s exit with Gc + U.

**Delivered in one run** (Anthropic `claude-sonnet-5-5` through the claude lane recipe, 334 s; codex was over ration), commit `d542b37b`: `host/store/onboarding_claim_test.go` **+131 −0** and `host/authority/judge_onboarding_test.go` **+10 −2**, **143** own changed lines, no production file. S2c″ stands at **607 of 1,000**.
- Rig: `reconnectSlot` and `both` (two calls through `raceTwo`, one slot each, read after the join); `confirmCase.tally` installs three `AFTER UPDATE` triggers in the fixture's disposable store (mark-mac `sign_count`, transitions to `confirmed`, transitions to `claimed`), each appending a row to `package_reservations` tagged `s2c9`; `confirmCase.events` reads those counts with the action and effect row counts; `reconnect(t, mode)` is the shared `sequential`/`race` body.
- `sequential`, `race` (both kinds each): two request retries for the same operation with different candidate IDs return the original ID, and so does a third after a reopen; a double confirmation returns one row twice with counts [key 1, confirm 1, claim 0, actions 1, effects 0]; after a reopen the lost confirmation reply replays the same row; two identical claims have exactly one winner and one `ErrOperatorConflict`, a retried claim after a reopen conflicts and the row stays claimed by the owner; counts [1 1 1 1 0] after reopen; a reconfirm after the claim returns the claimed row with no new event.
- `changed` (both kinds): one altered request input byte conflicts with no durable change; a changed assertion on the confirmed ID conflicts with no durable change and counts [1 1 0 1 0].
- E17(b): the `parse` child also rechecks the SSHSIG, typed and empty artifacts (`JudgeStepParse`, `ErrPasskeyResponse`, nil proof). E17(c): `obConfirmed` records the row's stored `Assertion.V` read on the read-only handle.
- Deviation (adjudicated sound by the judge, measured): a new trigger-log table is impossible, because a reopen's schema check requires the exact credentials table set; the log rows go to the existing `package_reservations` table in the disposable store only.
- Executor evidence (then checked): fence under G with **214** names (219 minus the five S2c9b names), every line `true`; each child alone, `-count=10` and `-race -count=3` green; every plan and amendment mutant killed in its child in each mode.

**Runner** (`world-iter567/run-scratch/outside-s2.sh`, re-pinned to `8346ca5a`): `named-s2c9a` = `named-s2c8` + `TestOnboardingClaim/reconnect` with `sequential race changed`; `named-s2c9` (all eight reconnect children) is the S2c9b leg.
- **Base negative control** (`base-1` at `8346ca5a`): `named-s2c9a-store.rc` = 3 with exactly the four new names missing; store 481, authority 38 (all 22 judge children), approval, preview and sketch (186/186) green.
- **Commit fence** at `d542b37b` (Gc + `authority`): all 26 `.rc` files 0. `named-s2c9a-store` 485 passes with all four reconnect names, `race` 473 (469 + 4), `no-onboarding-caller` and `build-pair` green.

**Judge r1** (Agent `opus` — resolver `reroute opus generator-equals-judge`; slot `judge-1` at `d542b37b`; censuses before any copy, all scratch outside the worktree): **PASS 95, 0 blocking**, 6 non-blocking (fidelity 22, gates 20, mutation 23, size 10, safety 20). Every gate green; all five plan mutants killed in each mode (the `link` edit, the replay's extra counter update — a second mark-mac event, the claimed-state shortcut, the input-digest and assertion edits on `changed`); both E17(b) edits killed on `parse` and surviving on base; an E17(c) stored-bytes edit killed on five recheck children and surviving on base. Of its own mutants, 10 killed and 5 survived on `reconnect`, each killed elsewhere or equivalent; test-side weakenings show each trigger and the key count are load-bearing. Measured with `-count=200`: the raced calls overlap (request 394/400, confirm 400/400, claim 399/400) and either competitor wins the claim, but the single writer connection serialises the transactions.
- **F1.** `reconnect` and `want` call `t.Helper()`, so every failure in the shared body, setup included, reports at the child's line (:861/:862), and a harness classifying by line cannot tell setup-killed from killed. → **E18(c)**.
- **F2.** The confirm and claim competitors use the shared `k.ctx`, not their own context (:340–341, :356–357); the plan says "independent testCtx deadlines". Controller-read in the diff. → **E18(d)**.
- **F3.** The race serialises at the single writer connection (`SetMaxOpenConns(1)`), so every claim refusal comes from the `:36` state check, never the CAS; `claim/state` owns the CAS guard. No change.
- **F4.** The request leg retries a row that is already admitted and frozen, so an admission racing a retry and a link on a `draft` row are not exercised here; S2b `TestOnboardingQueue/retry` and `/taps` own them. No change.
- **F5.** `reconnect` reads neither `last_used_at` after the replays nor the generation after the claim. The judge's O9 (claim without `generation = generation + 1`) survives `reconnect` and is killed by `claim/generation` — controller-reproduced on an archive of `d542b37b` (reconnect rc 0, zero `--- FAIL`; `claim/generation` rc 1, 3 `--- FAIL`). → **E18(e)**.
- **F6.** Both declared deviations are sound by measurement.

**Amendment E18:**
- **(a)** S2c9 lands as **S2c9a** (above, 143) + **S2c9b**: the rows `target`, `cap` and `cancel-first, claim-first, duel` with their table mutants, reusing `both`, `tally`, `events` and the `confirmCase` rig. The runner's `named-s2c9` leg carries all eight reconnect names; S2c9b is S2c″'s exit with Gc + U.
- **(b)** S2c9b routes against S2c″'s remaining **393** (1,000 − 607). Re-estimate it at E5(c) before routing, counting its race rows at ≈2×, and re-split over 225.
- **(c)** S2c9b drops `t.Helper()` from `reconnect` (and does not add it to any new shared child body), so a failure reports at its own assertion line and E11(a)/E13(a) can be applied by line (F1).
- **(d)** S2c9b passes each competitor's own context to `ConfirmOnboarding` and `ClaimOnboarding` inside `both` (F2); `duel` needs per-competitor contexts anyway.
- **(e)** S2c9b strengthens the retried-claim read in `reconnect` to require generation 3 and `last_used_at` 1010 (F5), killing the claim-generation and replay-last-use edits on `sequential` and `race`.

## S2c9b result, judge r1 and amendment E19 (controller, iteration 568)

**Re-estimate before routing (E18(b)).** S2c9b was re-estimated at about **100** (`target` ~25, `cap` ~25, `cancel-first claim-first duel` ~40, E18(c)–(e) ~10, race rows at ≈2×) against S2c″'s remaining 393 — under the 225 re-split line, so it routed whole.

**Delivered in one run** (Anthropic `claude-sonnet-5-5` through the claude lane recipe, 442 s; codex was over ration), commit `673e082c`: `host/store/onboarding_claim_test.go` **+124 −7**, **131** own changed lines, no production file. S2c″ stands at **738 of 1,000**; S2c9 as a whole is 274 (143 + 131) against the planned 194. **S2c and S2c′ are complete.**
- E18(c): `reconnect` no longer calls `t.Helper()`; the S2c9a regression mutants now fail at lines inside its body (:332, :347, :365, :372). Its `want` closure keeps `t.Helper()`, so it reports at its call line in the body. New fixture helper `readyClaim` (a confirmed fixture with the tally, the CAS from the confirmed row and a heartbeat at 1011) keeps `t.Helper()` as setup.
- E18(d): the confirm and claim competitors in `reconnect` use their own context; `duel` does too.
- E18(e): the retried-claim read requires generation 3 and last use 1010.
- `target` (both kinds): with the action claimed, a competing operation on the same destination is `ErrOperatorConflict` with an unchanged dump; an inode+1 destination and an `other.json` basename are each admitted as drafts; a direct `INSERT` of a second non-terminal row on the active target fails with SQLite 2067, not the typed conflict, with an unchanged dump.
- `cap` (both kinds): 15 V4 actions (`putOperator`, IDs offset by 100) plus 1 confirmed onboarding action refuse request #17 with `ErrOperatorCapacity` and an unchanged dump, `operatorCounts` 15/15; a retry links to the original row; after the claim, a new operation on the claimed destination conflicts (target retained) and #17 is admitted (slot freed).
- `cancel-first`, `claim-first` (both kinds, at 1011): the second call is `ErrOperatorConflict` through the `k.claim`/`k.cancel` assertion helpers; durable status `cancelled` at 1011, or `claimed` by the owner and not terminal; counts [1 1 0 1 0] and [1 1 1 1 0].
- `duel` (both kinds): cancel and claim raced at one generation with a `"duel"`-marked context on both competitors only; exactly one winner, a conflicting loser, the winner's durable status, claims = winner, 0 effects.
- Executor evidence (then checked): fence under G with **219** names (9 reconnect), every line `true`; each child alone, `-count=10` and `-race -count=3` green; every plan mutant killed on its own child line (the bypassed target probe at :896 with the `(2067)` diagnostic, the non-unique index at :911, both cap edits at :929/:940, the claim state refusal at :948, the cancel CAS return at :961, the `duel` begin marker at :990); the two `now == 1011` ordered controls killed on `claim-first` :960 and `cancel-first` :947 and surviving `duel` (the plan's vacuous forced winner); E18(e) claim-generation and a `last_used_at = now+1` replay edit killed at :372 in each mode, with a `= now` variant surviving (see F3); the S2c9a regression mutants still killed in each mode; three own mutants killed. Duel split over 400 runs: cancel 97, claim 303.

**Runner** (`world-iter568/run-scratch/outside-s2.sh`, re-pinned to `e5f2a0bd`; `named-s2c9` unchanged):
- **Base negative control** (`base-1` at `e5f2a0bd`): `named-s2c9-store.rc` = 3 with exactly the five S2c9b names missing; store 485, authority 38, approval, preview and sketch (186/186) green.
- **Commit fence** at `673e082c` (Gc + U): 38 of 40 `.rc` files 0 on the first pass (`named-s2c9-store` 490 with all nine reconnect names, `named-s2c9-authority` 38, `race`, `no-onboarding-caller`, `no-exec-site`, `build-pair`, `verifygate`, `ripple`, `cmdworldd`, `older-reader`, `verify_ail`, `broker-guard`, `boundary`, `build` green). Two reds, both in packages with 0 lines in the diff and both load: `daemon` (load ~22 with the judge running; three `host/daemon` tests timed out — `broker: handler subprocess timed out after 10s`, `context deadline exceeded`) and `all` (`host/surfacepage` `TestApprovePageScript`/`TestDecidePageScript`, `'loading' !== 'ready'`, the archive's known full-parallel-run flake). Same-tree witnesses: `host/daemon` was `ok` (719.6 s) inside the same `all` run; re-run alone, `host/daemon` rc 0 on `673e082c`, and `host/surfacepage` rc 0 twice on `673e082c` and twice on the base `e5f2a0bd`.

**Judge r1** (Agent `opus` — resolver `reroute opus generator-equals-judge`; slot `judge-1` at `673e082c`, ended clean; all scratch outside the worktree): **PASS 94, 0 blocking**, 6 non-blocking (fidelity 21, gates 20, mutation 23, size 10, safety 20). Every gate re-run green (9 reconnect families exactly `pass` in `-json`, `-count=10` 100/100, `-race -count=3` 30/30 with no race report, whole `./host/store` ok). It derived the plan mutants itself: all killed on their own child lines; the two ordered controls killed where the plan says and surviving `duel` as the vacuous forced winner. Of 14 own diff-anchored production mutants, 10 were killed on their child's line, 1 only in setup (not credited), and 4 survived their child but are killed elsewhere (`cancel/claimed` :752, `cancel/stale` :848, `claim/state` :584, the queue drift test :52). Six test-side weakenings were each still caught elsewhere in the suite. It measured `duel` overlapping 400/400 calls (cancel 23 : claim 377 plain; 53 : 47 under `-race`); the single writer connection serialises the two transactions, so `duel` witnesses "one winner in either order" and the ordered children carry the one-sided kills.
- **F1.** `target`'s request-path refusal checks `errors.Is(conflict)` and the dump but does not first read the SQLite extended code on the mutant path as the Checkpoints preamble asks (the kill is real; its diagnostic shows `(2067)`). → **E19(b)**.
- **F2.** `cap`'s target-retained refusal (:936–937) has no unchanged-state check; `TestOnboardingCapacity/onboarding/onboarding-claimed` catches the defect. → **E19(b)**.
- **F3.** E18(e) does not catch a replay writing `last_used_at = now`: every replay before the read runs at 1010. Controller-reproduced on an archive of `673e082c` (the edit before the identical-replay `return row, nil` in `onboarding_confirm.go`): `reconnect/sequential` rc 0 and `reconnect/race` rc 0 with zero `--- FAIL`; `TestOnboardingConfirmation` rc 1 at `onboarding_confirm_test.go:431` and `:449`; restored byte-identical and green. → **E19(b)**.
- **F4.** When cancel wins, `duel` checks `TerminalAt.Valid` but not 1011; `cancel-first` :950 kills the wrong-`terminal_at` edit. → **E19(b)**.
- **F5.** The duel split leans toward the claim and the transactions serialise, so `duel`'s kills of one-sided defects are probabilistic; the ordered children own them. No change.
- **F6.** The `"duel"` string context key is the only string-keyed `context.WithValue` in the repo; `go vet` is clean, CI runs no staticcheck/golangci, and the plan's literal mutant needs it. No change.

**Amendment E19:**
- **(a)** S2c9b lands at **131**; S2c″ closes at **738 of 1,000** and **S2c/S2c′ are complete** (S2c4 public confirmation, S2c6 claim, S2c7 cancellation, S2c8 judges, S2c9 O04 contention). Row 269's next step is the **S2d planner** (draft/read routes, outlined at ~860 in the S2 plan), which inherits this plan's open question on simultaneous runner readiness (N4) for S3 and the O04 transport repeat for S2d/e.
- **(b)** The S2d plan carries a test-hardening rider for the S2c9b judge's F1–F4, counted in its first checkpoint's budget (~15 lines, test-only): `target`'s request-path refusal reads the SQLite extended code via `errors.As` before failing for loss of the typed conflict (F1); `cap`'s target-retained refusal compares `k.dump` before and after (F2); `reconnect` reads last use again after the 1012 reconfirm and requires 1010, killing the `last_used_at = now` replay edit in `reconnect` itself (F3); `duel`'s cancel-won branch requires `terminal_at` 1011 (F4). None blocks: each defect is already killed elsewhere in the suite (judge-measured; F3 controller-reproduced).
