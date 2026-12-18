# Row 269 Phase 2a · S2c and S2c′ · Confirmation, replay and runner claim

[Design r2](w-ui-profile-propose-and-presets.md) §§2.2–2.2.2, 3.3, 4–7 · [S2](w-ui-profile-propose-and-presets-s2-sprint-plan.md) · [S2b through E16](w-ui-profile-propose-and-presets-s2b-sprint-plan.md) · [Machine plan](sprint_w-ui-profile-propose-and-presets-s2c.json)

Iteration **553** · planner **codex:gpt-6.3-astra** · unattended · detached base `e55832dc1c7946dd3b511199de5bf6a116943e6a` (= local origin/dev).
Previous sprint **S2b″ · S2b8b**, iteration 552, PR #1072, merge `9b4e0327`, 249/250 (V1, V14).

**Exit condition.** At S2c6 both kinds can be confirmed once under credentials schema **15**. A lost reply recovers status. A failed CAS leaves the key and action unchanged. At S2c11 one live owner can claim that work. Cancellation or expiry can win first. The authority judges verify only onboarding messages. No HTTP, daemon call, runner dispatch, reservation, file write, allowance change or activation. S2d/e own the guarded routes. This sprint adds no CLI. S3/S5 own live runner integration and effects. Phase 2b owns activation.

## Allocation

One independently green run per row. Count additions plus deletions including tests and repeated edits. Plan at most 225, hard cap 250 each. Rebase **only** the sprint counter at the green S2c6 exit. Both the sum of increments and the clean base diff must fit within each sprint. Check both again before each routing. G and the continuous JSON cumulative never reset.

| Run | Deliverable | Raw production/test | Planned production/test | Lines | Running | Within sprint |
|---|---|---:|---:|---:|---:|---:|
| S2c1 | Isolated v15 columns and keyed evidence reader | 30/88 | 30/134 | 164 | 164 | 164 |
| S2c2 | Install 15, preservation, downgrade and rollback | 24/116 | 26/174 | 200 | 364 | 364 |
| S2c3 | Transactional key lookup and UV fixture | 44/98 | 47/147 | 194 | 558 | 558 |
| S2c4 | Proof, file, assertion binding and counter consumption | 58/96 | 61/144 | 205 | 763 | 763 |
| S2c5 | Private confirmation UPDATE and site replay | 26/68 | 28/102 | 130 | 893 | 893 |
| S2c6 | Public atomic confirmation, rollback and status replay | 65/102 | 69/153 | 222 | 1115 | 1115 |
| S2c′ · S2c7 | Transactional heartbeat | 30/74 | 32/111 | 143 | 1258 | 143 |
| S2c′ · S2c8 | Owner and revision claim, confirmed expiry | 55/102 | 58/153 | 211 | 1469 | 354 |
| S2c′ · S2c9 | Cancellation before claim | 28/82 | 30/123 | 153 | 1622 | 507 |
| S2c′ · S2c10 | Read-only authority judges and domain separation | 59/106 | 62/159 | 221 | 1843 | 728 |
| S2c′ · S2c11 | O04 contention, double taps and lost replies | 0/84 raced | 0/194 | 194 | 2037 | 922 |

**1,115/1,150** then **922/1,000**. The next intact run would take S2c to 1,258. Keep 35 and 78 for variance. No transferable headroom. Re-split whole rows with their guards before exceeding either cap. Stop at a green boundary at 225 if any witness remains. Never trim tests.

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

Race-bearing tests pooled (7b, 7c, 8a3) cost 543/317 = 1.71×. Budget the high observation 221/97 = 2.28× rounded to **2.3×** per E11(c). Use E12's **1.05×** for production (88/84) and round the pooled test rate up to **1.5×**. Round each product up separately. For example S2c4 costs ceil(58 × 1.05) + ceil(96 × 1.5) = 61 + 144. S2c11 costs ceil(84 × 2.3) = 194. S2c1 starts at 32 + 132. Transfer two lines to tests after the 28 + 134 trial. The planned 164 stays fixed.

Raw shares are estimates. V16 gives 209 + 116 production and 449 + 285 tests across the two analogues. Replace the SSH and wrapper paths with one store-local crypto check and two thin read-only adapters. Reuse the freeze, key and race fixtures. Allow 44 + 58 + 26 + 65 for lookup, proof, SQL and transaction, 30 + 55 + 28 for readiness, claim and cancel, 59 for authority. Add 30 + 24 for migration. Budget 98 + 96 + 68 + 102 tests for the four confirmation seams, 74 + 102 + 82 for the runner, 106 for judges, 84 for races and 88 + 116 for schema and upgrades. The 364 migration lines cover the work that cost 250 at S2b3 plus the populated preservation work and scanner (V4, V15). The outline's 1,030 is superseded.

## Plan decisions

1. **Migration 15 is required** (V17–V20). Version 14 has assertion, approved_by, confirmed_at, owner and owner_generation. It lacks claimed_at and independent per-action credential and counter evidence. The evolving live counter cannot recover a receipt. Append three nullable columns. Old rows stay byte-identical in their original projection. Never backfill authority. Keep `onboardingVersion = 14`, the 23-column scanner and draft/read/freeze floor. Require 15 for all three new writes. Read additional evidence separately on the same tx. No change to the shared cap or V4.
2. **One transaction** (V21–V27). Take a fresh deadline and locked writer after the gesture. Never hold one store budget across an attended typed confirmation. No typed approval here. Begin once, defer rollback, read by ID, check store, revision and retry, fetch the enrolled credential by the response's raw ID on tx, verify against the exact row, then recheck the stored raw file including LF and the frozen identity. Bind the exact assertion and credential before `useApprover` and `usePasskey`. Then CAS state, reread on tx and commit. No nested c.db read. Never take a caller-supplied approver, verified flag or recheck proof. Use one owned assertion copy for proof and persistence. A private result carries the verification tx pointer and the assertion SHA-256. Reject substitution of either. The existing `Binds` alone cannot establish that comparison.
3. **Counter and time** (V21–V25). Preserve S2a's pure 0/0 control and V4. At onboarding consumption require positive signed count even on 0/0 per r2 §2.2. Keep the durable range check as a second boundary. Use explicit positive Unix seconds, 1000 creation, 1001 freeze, 1010 confirmation, 1011 claim, 1600 expiry. No sleeps. Keep confirmed_at for §3.3 through every later transition. Compare typed sentinels by `errors.Is`, structured refusal, schema and SQLite causes by `errors.As`. Never infer success from a populated return. E14 applies even to commit errors from request or freeze. No production call to either here. First caller must branch on err before touching any row field.
4. **Retry** (V17, V21, V26). Keep generation 2 at confirmation as in V4. Claim increments to 3. Match action ID, envelope digest and exact assertion on replay before counter use. The original generation remains a valid retry token after claim. Return current status including projected expiry. Never reauthorize, claim or touch last_used_at on replay. A different assertion on the same confirmed ID conflicts. Even after a later valid use on another action an old identical receipt remains readable. Changed draft bytes for one operation still conflict. A due confirmed row projects expired at equality and the existing next successful admission sweep persists terminal_at = expires_at. No new expiry writer.
5. **Runner** (V18, V28). Read the singleton in the claim transaction. Compare the complete expected OperatorOwner and call the existing `Available` with the signed service build, kind and now. Share protocol, owner and ten-second heartbeat. Treat `none` as paused. Test future skew separately. The existing wildcard `both` means V4 start/finish today. Require explicit matching onboarding readiness in this fixture by selecting `WHERE readiness = ?` with the frozen kind. No V4 wildcard grants onboarding. S3 must coordinate actual capability publication without disabling V4. No episode exclusion. The active target stays held through claim. Cancellation here covers unclaimed work. S3 must also arbitrate claimed cancellation against reservation before dispatch.
6. **Judges** (V22–V25, V29). Read-only confirmation preview and runner recheck in `host/authority/judge_onboarding.go` use the current enrollment and the sibling domain. A preview is never a commit prerequisite on reconnect. `JudgeAssertion` takes a mint row, hashes a different message and returns the wrong proof type. A direct substitution cannot compile. Use the executable crossing below. HTTP crossings remain S2e.
7. **Law and effect boundary** (V18, V28, V30–V32). Reuse the checked transition, admission, identity, queue, expiry and runner laws. Keep SQL, crypto, enrollment lookup, field equality and byte codecs at the host boundary. No kernel changes. No independent Go refusal ordering. The positive count is a host precondition for inserting a v15 receipt. The pure verification law stays unchanged. Any new pure policy requires its own contracted sketch, named inline rows, parsed replay and inventory in the same run. Re-estimate before adding one. Keep onboarding DML literal. E16(a) requires the exact writer and edges in the same run. Use separate files for each UPDATE because the gate compares edges by file and verb before matching SQL.

## Checkpoints

Each table maps guard to required assertion and one-line mutant. S2c2 M2–M6 are labels inside the full parent unless given explicit child names below. **N** (default) means a literal required in new code. **H** means a HEAD literal. Each arrow or listed alternative is a separate edit at the indicated site. Names after the test root are exact child paths. Use distinct fixtures per child. Always assert error identity and unchanged raw state on refusal. For writes compare action, evidence, approver, counter and zero effects. For a SQL error propagation branch replace its `return err` with `return nil` (or the same tuple with nil error). Drive the specified SQL fault directly. Never credit another guard, panic, compile error, timeout or unrelated failure.


### S2c1 · First-checkpoint executor contract

**Only** new `host/store/onboarding_evidence.go` +30 and `host/store/onboarding_evidence_test.go` +134. Package store. No version bump, embed change, installed DDL, production caller, write method or new action DML. Keep `onboarding_schema.go:5–8` and `onboarding_schema.sql:2–80` intact. The executable reference is the SQL below, with one CHECK per named constraint. Keep every mutant span on one line. The first constant is a private version marker. Its value is independently pinned by the test.

```go
const onboardingEvidenceVersion = 15
const onboardingEvidenceSQL = `ALTER TABLE onboarding_actions ADD COLUMN credential_id BLOB
 CONSTRAINT ob_cid CHECK (credential_id IS NULL OR (typeof(credential_id) = 'blob' AND length(credential_id) BETWEEN 1 AND 1023));
ALTER TABLE onboarding_actions ADD COLUMN sign_count INTEGER
 CONSTRAINT ob_count CHECK (sign_count IS NULL OR (typeof(sign_count) = 'integer' AND sign_count BETWEEN 1 AND 4294967295))
 CONSTRAINT ob_pair CHECK ((credential_id IS NULL) = (sign_count IS NULL))
 CONSTRAINT ob_proof CHECK (sign_count IS NULL OR assertion IS NOT NULL);
ALTER TABLE onboarding_actions ADD COLUMN claimed_at INTEGER
 CONSTRAINT ob_clock CHECK (claimed_at IS NULL OR (typeof(claimed_at) = 'integer' AND confirmed_at IS NOT NULL AND claimed_at >= confirmed_at AND claimed_at < expires_at));
`

type onboardingEvidence struct {
    CredentialID sql.Null[[]byte]
    SignCount, ClaimedAt sql.NullInt64
}

func readOnboardingEvidence(ctx context.Context, tx *sql.Tx, id string) (e onboardingEvidence, err error) {
    err = tx.QueryRowContext(ctx, `SELECT credential_id, sign_count, claimed_at FROM onboarding_actions WHERE id = ?`, id).
        Scan(&e.CredentialID, &e.SignCount, &e.ClaimedAt)
    return e, err
}
```

Add `func TestOnboardingEvidence(t *testing.T)` with the children below, one per name. Use `rawDB` (schema_version_test.go:169), one connection, `testCtx` (mint_requests_test.go:175) and a private file under `t.TempDir()`. Install `onboardingSchemaSQL` only. Insert a draft and confirmed row with distinct keys/targets via onboarding_transition_drift_test.go:96–102,150–166. Use `onboardingTransitionFixture("confirmed", false)` for confirmation at 1001. Snapshot both old projections with `migration14Dump` (:200) ordered by ID on `onboardingColumns` (:18–20). Execute the three ALTERs together. Compare SHA-256 and line count before and after. Require the exact three appended names, types and NULL defaults via table_info. Set the fixture stamp to 14 before ALTER and retain that stamp. Leave the permanent S2c1 test independent of the current production version. Verify the unchanged version pin through TestCredentialsSchemaMatchesCanonicalDDL at S2c1. No credential grant is inferred from these abbreviated rows.

Use a separate rolled-back tx for each probe. Start with a confirmed row and valid pair unless stated. Change only the named fact. Demand exactly one affected on success. On refusal require SQLite CHECK code 275 and the named constraint, then reread unchanged evidence in the same tx. The last three probes read the actual helper. Check all Valid bits and values. The control claim writes owner and owner_generation with the state. Check the two NULL cases independently of the positive. `nil` past evidence is deliberate. S2c8 blocks legacy confirmed rows from claim.

| Child | Required assertion | N one-line edit |
|---|---|---|
| version | Constant 15, fixture stamp still 14, credentialsSchemaVersion still 14 at S2c1 only, pre-existing columns and rows preserved | `onboardingEvidenceVersion = 15` → `onboardingEvidenceVersion = 16`. Separately insert `DELETE FROM onboarding_actions;` before the closing SQL backtick in a disposable copy |
| legacy | Both old rows load three NULLs after ALTER | `claimed_at FROM` → `created_at FROM` in the reader to expose a false Valid bit |
| cid-text | TEXT 'x' fails ob_cid | `typeof(credential_id) = 'blob'` → `1 = 1` |
| cid-empty | zeroblob(0) fails ob_cid | `BETWEEN 1 AND 1023` → `BETWEEN 0 AND 1023` |
| cid-long | 1024 bytes fail ob_cid | `AND 1023` → `AND 1024` |
| count-real | 1.5 fails ob_count | `typeof(sign_count) = 'integer'` → `1 = 1` |
| count-zero | 0 fails ob_count | `BETWEEN 1 AND 4294967295` → `BETWEEN 0 AND 4294967295` |
| count-high | 4294967296 fails ob_count | `AND 4294967295` → `AND 4294967296` |
| cid-only, count-only | x'01'/NULL and NULL/1 each fail ob_pair | `(credential_id IS NULL) = (sign_count IS NULL)` → `1 = 1` |
| draft-proof | Pair on a draft fails ob_proof | `sign_count IS NULL OR assertion IS NOT NULL` → `1 = 1` |
| clock-real | 1001.5 fails ob_clock | `typeof(claimed_at) = 'integer'` → `1 = 1` |
| clock-null | Draft with 1002 fails ob_clock. NULL comparison alone passes a SQLite CHECK | `confirmed_at IS NOT NULL AND` → `1 = 1 AND` |
| clock-early | 1000 fails ob_clock | `claimed_at >= confirmed_at` → `claimed_at >= created_at` |
| clock-due | 1600 fails ob_clock | `claimed_at < expires_at` → `claimed_at <= expires_at` |
| first | x'ff', 1, claim at 1001 round-trip exactly | `claimed_at >= confirmed_at` → `claimed_at > confirmed_at`. Separately `BETWEEN 1 AND 1023` → `BETWEEN 2 AND 1023` and `BETWEEN 1 AND 4294967295` → `BETWEEN 2 AND 4294967295` |
| last | 1023 distinctive bytes, 4294967295, claim 1599 | `AND 1023` → `AND 1022`, `AND 4294967295` → `AND 4294967294`, `&e.SignCount, &e.ClaimedAt` → `&e.ClaimedAt, &e.SignCount`, `SELECT credential_id,` → `SELECT assertion,` independently |
| missing | Absent ID yields sql.ErrNoRows with both controls present | `WHERE id = ?` → `WHERE id <> ?`. Separately `return e, err` → `return e, nil` |

The ALTERs add no transition edge. Use test SQL only for these probes. Keep all 200 pairs, `checkOnboardingWriters` with exactly three writers, both abort orientations, Migration14 M1–M6, Queue, Capacity, Freeze, Proof and both V4 parity sets green. Run G and the S2c1 machine fences below. Require every child under the full parent. Require an unedited green run for each focused filter before mutating. Run individual edits with e.g. `-run '^TestOnboardingEvidence$/^clock-due$'`. Keep declaration, expiry and scope controls live. Do not copy the trial unjudged.

### S2c2 · Credentials migration 15

Under host/store change credentials.go +11/−4, credentials_test.go +2/−2, onboarding_migration_test.go +130/−12, onboarding_capacity_test.go +23/−5. Add +8/−3 in docs/QUICKSTART.md. Keep the 14 table list for both versions. Append the ALTERs **after** v14 on upgrade and fresh creation. Keep all M1–M6 arms. Move fresh and upgraded expectations to 15 and the future pin to 16. Keep the incomplete 14 case. Make C4/v14 create an actual prior database. Add C4/v15 for the current one. Both missing-table probes fail closed. No new table means all twelve prior DROP prefixes still remove every new column. Retain and execute each witness (V19–V20, V34).

Extend TestOnboardingMigration14 with `from14`, `collision15`, `incomplete15`. From the populated M3 v13 fixture before upgrade, VACUUM INTO a second file, install just the old sibling DDL and stamp 14. Add one old action and its effect (V17, V20). Prove normal open stays 14. Compare all 17 nonempty old projections including the original 23 action columns, sorted SHA and lines on both the internal upgrade and the FK-on public upgrade of a copy. Require the same full schema as fresh, three NULLs and idempotent second upgrade. Keep M3's original 13 path intact. Build setup outside filtered children or run the entire parent for shared cases. Do not weaken existing counts.

| Child | Assertion | Independent edits |
|---|---|---|
| M1 | Fresh stamp 15 and exact sqlite_schema, 17 names after read-only reopen | N `+ onboardingEvidenceSQL` → `+ ""` at fresh Exec. N `credentialsSchemaVersion = 15` → `credentialsSchemaVersion = 14` |
| M2, from14 | 13 and 14 arrive at identical fresh 15, repeat false. Normal 14 stays 14 | N `version < onboardingEvidenceVersion` → `version < onboardingEvidenceVersion-1`. N `case version == onboardingVersion, version == onboardingEvidenceVersion:` → `case version == onboardingEvidenceVersion:`. H :430 `mode == credOpenUpgrade` → `mode != credOpenRead` |
| from14 | Each old projection preserved on both paths | N `append(statements, onboardingEvidenceSQL)` → `append(statements, onboardingEvidenceSQL, "DELETE FROM onboarding_effects")`. Repeat for every old table independently on raw upgrade. Separately insert `_, _ = db.Exec("DELETE FROM onboarding_effects")` after the public upgrade only |
| collision15 | Pre-add only claimed_at on 14. Third ALTER reports duplicate column. No earlier ALTER or stamp survives | H credentials.go:498 prefix the failed Exec return with `_ = tx.Commit();` |
| incomplete15, M6 | Missing child rejects 15 and 14 with CredentialsSchemaError | H :99 remove `"onboarding_effects",` |
| M5 | Exact 16 vs 15 refusal. Unchanged file SHA and lines | H `case version > credentialsSchemaVersion:` → `case version > credentialsSchemaVersion+1:` |
| C4/v14, C4/v15 | Missing sibling query leaks no admission | H onboarding_queue.go:41 `version >= onboardingVersion` → `version > onboardingVersion` and separately `version > onboardingEvidenceVersion` |

Preserve QUICKSTART's old warning and add 15 vs 14, stop all writers, consistent pre-upgrade backup, explicit startup upgrade, stop and restore on rollback, later writes lost. Exercise each S2b3 M7 edit independently by deleting `DROP TABLE IF EXISTS onboarding_actions;` at V34's sites. Demand the intended table-set error. Run the older-reader pair below, including its reader mutant.


### S2c3 · Look up the actual enrollment

`onboarding_proof.go` +47, `onboarding_proof_test.go` +147. Add `func onboardingApprover(ctx context.Context, tx *sql.Tx, raw []byte) (approval.Approver, error)`. Cap raw before parsing. Use `approval.ParseAssertionResponse`, `scanPasskey` with a.name, format, public_key, enrolled_at and nullable last_used_at and revoked_at before `passkeyColumns`. Join on name and bind resp.RawID. ParseStoredCOSEKey from that row. Return the actual enrollment, including revocation, for the law. No decision based on caller facts. Unlike V4 entering with an external proof, the exact RP, origin, backup eligibility, format and key are read in this tx and used immediately in the law.

Build a reusable file rig around `onboardingDraftFixture`, Request, Freeze, EnrolPasskey and approvaltest.NewPasskey(approval.AlgEdDSA, 61). Sign OnboardingActionMessageHash over the independent raw digest, stored challenge and expiry. Set UV, RP localhost, origin http://localhost:7644, enrolled 900, count 1 → 2. Require both kinds. Never reuse a test handle across children. TestOnboardingEnrollment children follow. Keep each non-selected enrollment real and distinct.

| Child | Assertion | One-line edit |
|---|---|---|
| profile-propose, preset-create | Two different enrolled keys. Compare every field and canonical key, including nonzero last use and revocation on a second lookup. Return the one selected by raw ID | `ON w.name = a.name` → `ON w.name <> a.name`. Independently `RevokedAt: revoked.Int64` → `RevokedAt: 0` and `LastUsedAt: used.Int64` → `LastUsedAt: 0` |
| max, over | Pad valid JSON with spaces to 16384 accepted, 16385 ErrOperatorInput | `len(raw) > approval.MaxPasskeyResponseBytes` → `len(raw) >= approval.MaxPasskeyResponseBytes` and separately `len(raw) > approval.MaxPasskeyResponseBytes+1` |
| parse | nil, typed y and SSH yield approval.ErrPasskeyResponse | Parse error `return approval.Approver{}, err` → `return approval.Approver{}, ErrOperatorInput` |
| unknown | Another raw ID with a real enrollment present gives ErrApproverUnknown | `WHERE w.credential_id = ?` → `WHERE w.credential_id <> ?`. Separately `errors.Is(err, sql.ErrNoRows)` → `false` |
| query | Rolled-back tx propagates sql.ErrTxDone | Scan error `return approval.Approver{}, err` → `return approval.Approver{}, nil` |
| key | Stored x'00' gives approval.ErrCOSEKey | ParseStoredCOSEKey error `return approval.Approver{}, err` → `return approval.Approver{}, nil` |

### S2c4 · Verify and consume on tx

`onboarding_proof.go` +61 and `onboarding_proof_test.go` +144. Private `verifyOnboarding` takes ctx, tx, requested row, assertion and now. Strict-decode, obtain S2c3 enrollment, call the V22 confirmation law and return a private bundle of signed proof, enrollment, assertion hash and verifying `*sql.Tx`. Private `consumeOnboarding` takes that bundle, row, raw assertion and now on tx. Recheck file via `decodeOnboardingFreeze` then `matchOnboardingFreeze` with stale false and signed.Binds. Compare hash and credential, require positive count, mark use with the enrolled name, format and `ap.Passkey.Key.Canonical()` and advance the counter. Return proof-derived signer, credential and count for S2c5. Keep the two stages separately callable for substitution probes. Require both stages together on a single tx in production.

TestOnboardingConsumption. Probe directly on tx, observe changes before rollback and unchanged values after. Use the same mutations on the public path at S2c6 where reachable. Change only the selected bundle field. Keep the tx and hash valid for the unsigned probe and check !ok before the count.

| Child | Assertion | One-line edit |
|---|---|---|
| decode, enrollment | Trailing envelope space → ErrOnboardingDecode. Unknown signer → ErrApproverUnknown | N in the respective error return replace `err` with `ErrOperatorInput` |
| digest, time | Flip stored digest → RefuseDigestMismatch. 999 → RefuseClockBehind, 1600 → RefuseExpired | `BytesDigest: sha256.Sum256(row.Envelope.V)` → `BytesDigest: [32]byte(row.Digest.V)`. `Now: now` → `Now: row.CreatedAt` |
| proof | Forged signature plus bad file fails on assertion first. Require approval.ErrBadSignature | N law error return `err` → `ErrOperatorInput`. H passkey_assert.go W14 `; err != nil {` → `; err != nil && false {` |
| challenge, rp, origin | Sign another challenge, RP or origin independently. Require class assertion with ErrChallenge, ErrRPIDHash or ErrOriginMismatch | H passkey_assert.go W6 `cd.Challenge != b64Challenge(h[:])` → `false`, W10 `ad.RPIDHash != sha256.Sum256([]byte(p.RPID))` → `false`, W7 `cd.Origin != p.Origin` → `false` |
| uv, backup | Clear 0x04 or set 0x08 before signing. Require ErrUserVerification or ErrBackupEligibility | H passkey_assert.go W12 `!ad.UV` → `false`, W13 `ad.BE != p.BackupEligible` → `false` |
| revoked, future, equal | At verification alone require class approver with ErrApproverRevoked or ErrApproverClockBehind, then class counter with approval.ErrSignCountRegression on 2/2 | H signed.go:85 `a.RevokedAt != 0` → `false`, :88 `admit.Now < a.EnrolledAt` → `false`, onboarding_signed.go:109 `ad.SignCount <= p.SignCount` → `ad.SignCount < p.SignCount` |
| file, identity | Correct proof plus altered file → errFreezeTag. Altered target column → class identity | H onboarding_freeze.go:33 `a.Artifact != tag` → `a.Artifact != tag && false`. N decode error replace `err` with `ErrOperatorInput`. N match call error test `err != nil` → `err != nil && false` |
| binds | Substitute a different challenge after verification, require BindingError.Field challenge | N `signed.Binds(a, [32]byte(row.Challenge.V), row.ExpiresAt)` call's `err != nil` → `err != nil && false` |
| transaction | Verify on tx A, roll it back, then consume otherwise identical input on tx B. Require approval.ErrNotVerified, untouched enrollment and counter on B | `proof.tx != tx` → `false` |
| assertion, credential | Add one JSON space after verification or substitute enrollment credential only. Require approval.ErrNotVerified before any last-use write | `sha256.Sum256(raw) != proof.hash` → `false`, `!bytes.Equal(id, ap.Passkey.CredentialID)` → `false` |
| unsigned, zero | Zero proof fails approval.ErrNotVerified. Signed 0/0 fails store.ErrSignCountRegression before SQL | Check PasskeyUse before Binds. `if !ok {` → `if !ok && false {` with a distinct count-zero cause next. `if count == 0 {` → `if false {` |
| use | Revoke after verification within the test tx → store.ErrApproverRevoked, no advance | `if err := useApprover(ctx, tx, use, now); err != nil {` → `if err := useApprover(ctx, tx, use, now); err != nil && false {` |
| counter, advance | Set enrolled counter to 2 between stages → store.ErrSignCountRegression. Valid control sees 2 and last_used_at 1010 on tx. Rollback restores 1 and NULL | `if err := usePasskey(ctx, tx, ap.Name, useKey); err != nil {` → `if err := usePasskey(ctx, tx, ap.Name, useKey); err != nil && false {`. Separately replace that line with `if err := error(nil); err != nil {` keeping useKey live in the returned evidence |

### S2c5 · Private confirmation writer

`onboarding_confirm.go` +28, `onboarding_confirm_test.go` +96, `onboarding_transition_drift_test.go` +6. Add `confirmOnboardingCAS` on tx using operatorChangedOne. Only the private writer and its tests. In all three writer runs register the displayed normalized SQL **verbatim** in expected at :176, with actual source line, file and listed edges. Require /sites red independently on each key edit and on SET destination changed to `'failed'`. Every UPDATE has a top-level `id = ?`. Register (onboarding_confirm.go, confirmed, [requested]), (onboarding_claim.go, claimed, [confirmed]) and (onboarding_cancel.go, cancelled, [confirmed, draft, requested]) at their own checkpoints. Use literal string SQL with no trailing semicolon.

```sql
UPDATE onboarding_actions SET state = 'confirmed', assertion = ?, approved_by = ?, confirmed_at = ?, credential_id = ?, sign_count = ?
WHERE id = ? AND state = 'requested' AND generation = ? AND digest = ? AND created_at <= ? AND expires_at > ?
```

Edge requested → confirmed. TestOnboardingConfirmationCAS drives the real writer directly on rolled-back transactions. Every miss requires ErrOperatorConflict and preserved bytes. Use matching values in every other clause. A trigger error on a relaxed predicate is distinct from typed zero changes.

| Child | Assertion | One-line edit |
|---|---|---|
| exact | 1000 and 1599 succeed. Compare assertion bytes, signer, credential, count, time, generation 2 and untouched frozen fields on tx | Bind `raw, by, now, id, count` → `raw[:len(raw)-1], by, now, id, count`. Separately `by, now,` → `by, now-1,` |
| key, state | Absent ID, then cancelled frozen row at its current revision | `id = ?` → `id <> ?`, `state = 'requested'` → `state IN ('requested','cancelled')` |
| revision, digest | Lower revision or flipped digest | `generation = ?` → `generation >= ?`, `digest = ?` → `digest <> ?` |
| early, due | 999 and 1600 miss | `created_at <= ?` → `created_at <= ? + 1`, `expires_at > ?` → `expires_at >= ?` |
| ignore, abort | Fixture BEFORE UPDATE raises IGNORE → conflict, ABORT → SQLite 1811 | `return operatorChangedOne(res, err)` → `_ = res; return err`, separately → `_, _ = res, err; return nil` |

### S2c6 · Atomic confirmation and replay

`onboarding_confirm.go` +69, `onboarding_confirm_test.go` +153. Add `func (c *Credentials) ConfirmOnboarding(ctx context.Context, cas OperatorCAS, assertion []byte, now int64) (OnboardingActionRow, error)`. Use a shared private `beginOnboardingWrite` for deadline, floor 15, lock and BeginTx. Shared `onboardingWriteRow` reads by id, propagates scan errors and checks lock path. Verify expected digest before replay. On fresh work check explicit swept state and expiry before requested, then generation and fixed digest/challenge lengths before array conversion. A cancelled row never projects expired. Prefer `bytes.Equal` with cas.Digest[:] for digest length. DDL permits NULL on a draft. Snapshot the assertion once. Use S2c4 then S2c5, reread via tx. On new work return `row, tx.Commit()`. Any error means no usable result. Replay returns the existing projection under deferred rollback. No consumer may read a row on any error.

TestOnboardingConfirmation children below. Build fault triggers in disposable fixtures only. To change frozen columns first remove the specific immutability trigger in a private copy. Keep the transition trigger live. Check both raw values and typed diagnostics. For each new write method replay access, missing and foreign cases on its own public path. For each use a cancelled context with deadline before BeginTx and require context.Canceled. At the begin helper change `return c.db.BeginTx(ctx, nil)` to `return c.db.BeginTx(context.WithoutCancel(ctx), nil)` in an isolated mutant only (V41). Use the same handle with a live context as the positive control. Test already-closed or cancelled tx reads directly. Wrap scan errors without losing their cause. For each keyed read change `WHERE id = ?` to `WHERE id <> ?` on a successful single-row fixture. Require the precise missing-row error in place of success. Mutate the lookup and reread separately if they have separate literals.

| Child | Assertion | One-line edit |
|---|---|---|
| deadline, old, reader, begin | ErrNoDeadline, actual 14 Need 15, ErrOperatorInput, context.Canceled | N deadline error return `return nil, err` → `return nil, ErrOperatorInput`, `c.version < onboardingEvidenceVersion` → `c.version < onboardingVersion`, lockless `return nil, ErrOperatorInput` → `return nil, ErrOperatorConflict`, method begin error replace `err` with `ErrOperatorInput` |
| missing, foreign, digest | Missing typed, foreign locked path input, different digest conflicts even on replay | H onboarding_actions.go:48 `err = ErrOperatorMissing` → `err = sql.ErrNoRows`. N `row.Store != c.lock.dbPath` → `false`, `!bytes.Equal(row.Digest.V, cas.Digest[:])` → `false` |
| state, generation, due | Cancelled, stale revision, equality. Use bad assertion too, require conflict, conflict, expired before parse | `row.State != "requested"` → `false`, `row.Generation != cas.Generation` → `false`, `onboardingExpired(row.State, row.ExpiresAt, now)` → `onboardingExpired(row.State, row.ExpiresAt, now-1)` on the fresh path |
| challenge | Fixture with 33 bytes and original prefix using test-only ignored CHECKs. Restore CHECKs. Require ErrOperatorInput | `len(row.Challenge.V) != 32` → `len(row.Challenge.V) < 32` |
| invalid, swapped | Bad signature keeps assertion class. Change file through a fixture without immutable-review trigger → errFreezeTag | At verify and consume error returns independently replace `err` with `ErrOperatorInput` |
| profile-propose, preset-create | Valid 1010. After reopen exact confirmed row, time, key, counter 2, NULL owner and last_used_at 1010. Mutate input and returned buffers independently | Repeat S2c4 skip-advance. `return row, tx.Commit()` → `return row, nil`. Change state write argument `raw` → `row.Artifact.V` |
| split | Correct proof, still one live verification tx at consumption. Require durable confirmation and count 2 | Insert `if err := tx.Commit(); err == nil { tx, err = c.db.BeginTx(ctx, nil); if err != nil { return OnboardingActionRow{}, err }; defer tx.Rollback() }` immediately **after verification, before consumption**. Require ErrNotVerified in place of success |
| rollback | BEFORE UPDATE OF approved_by raises ABORT **only when** the live key has reached 2 on tx. Require 1811 and marker, then raw requested, NULL approval and last use, counter 1 after reopen | Immediately before state CAS insert `if err := tx.Commit(); err == nil { tx, err = c.db.BeginTx(ctx, nil); if err != nil { return OnboardingActionRow{}, err }; defer tx.Rollback() }` on one line. The injected second tx still reaches the trigger. Require the persisted counter assertion to fire |
| ignore, reread | IGNORE → typed conflict and complete rollback. AFTER UPDATE fixture deletes the action → reread ErrOperatorMissing, rollback restores it | State CAS error return replace `err` with `nil`. Reread error return replace `err` with `nil` separately |
| repeat, changed, expired | Reopen and replay at 1020 gives identical row, no re-use. A trailing space conflicts. Advance the same key on a second action before another retry. Require the original evidence and unchanged higher count. At 1600 return projected expiry without a write | `if row.Assertion.Valid {` → `if false {`, `!bytes.Equal(row.Assertion.V, assertion)` → `false`, on replay `onboardingExpired(row.State, row.ExpiresAt, now)` → `onboardingExpired(row.State, row.ExpiresAt, now-1)` |

For `state` keep generation and digest current. Add a swept unconfirmed row to `due`. Check `row.State == "expired"` → `false` with that fixture and now 1599. Test fresh clock 999 via admission (RefuseClockBehind). Confirm error propagation on each shared scan and method lookup by substituting `ErrOperatorInput` for the returned `err` on `missing`. Use the same typed call-site edits at S2c8–9. No second transaction for proof, lookup or counter.


### S2c7 · Shared heartbeat on tx

`onboarding_runner.go` +32, `onboarding_claim_test.go` +111. Begin TestOnboardingClaim/runner. Private `onboardingRunner` takes ctx, tx, expected owner, strict decoded action and now. Read owner, generation, protocol, build, readiness and seen_at from operator_runner_state by exact readiness, the only row by singleton PK. Map sql.ErrNoRows to ErrOperatorRunner. Propagate other errors. Require complete owner equality and h.Available(a.Service.Build, a.Kind, now). Fixtures use PutOperatorHeartbeat and transaction-local edits for impossible refreshes. Each negative has a positive neighbor, e.g. fresh at age 9 and stale at 10. Run TestOperatorDerivationLaws and TestOperatorRunnerUnavailable too.

| Child under runner | Assertion | One-line edit |
|---|---|---|
| absent, fault | No row → ErrOperatorRunner, closed tx → sql.ErrTxDone | N `errors.Is(err, sql.ErrNoRows)` → `false`, query fault `return err` → `return ErrOperatorRunner` |
| paused, kind, wildcard | none, opposite kind, both refuse. Require no row selected even when h.Available accepts both | N `WHERE readiness = ?` → `WHERE readiness <> ?` on wildcard. For none and other kind use `WHERE readiness = ?` → `WHERE readiness <> ?` with a direct selection assertion as below |
| owner, generation | Different nonce alone or expected generation alone refuses | `h.Owner != runner` → `h.Owner.Generation != runner.Generation`, then → `h.Owner.Nonce != runner.Nonce` |
| stale, skew | Age 10, future by 1 refuse | H operator_runner.go:27 `h.SeenAt > now-10` → `h.SeenAt >= now-10`, `h.SeenAt <= now` → `h.SeenAt <= now+1` |
| protocol, build | Protocol 2, different executable refuse | H :25 `h.Protocol == OperatorRunnerProtocol` → `true`, `h.Build == build` → `true` |
| empty, zero | Matching but empty nonce or generation 0 refuse | H :26 `h.Owner.Nonce != ""` → `true`, `h.Owner.Generation > 0` → `h.Owner.Generation >= 0` |
| fresh, now | Each kind accepts its own readiness at ages 9 and 0 | H :27 `now-10` → `now-9`, `h.SeenAt <= now` → `h.SeenAt < now` |

For `paused` and `kind` a changed selection alone is masked by Available. Keep the SELECT in a literal constant. Drive it directly in the same child, expect sql.ErrNoRows. Also pass the complete heartbeat to Available and require false. H :28 `h.Readiness == kind` → `true`. The separate public-path call-site edit at S2c8 must lose the refusal. No sleep or second heartbeat handle in production.

### S2c8 · Claim and expiry

`onboarding_claim.go` +58, `onboarding_claim_test.go` +147, `onboarding_transition_drift_test.go` +6.
Add `func (c *Credentials) ClaimOnboarding(ctx context.Context, cas OperatorCAS, runner OperatorOwner, now int64) error`. Use the S2c6 shared begin/lookup. Refuse due or swept before readiness. Only confirmed can proceed. Check evidence via the S2c1 reader. No NULL pair and no earlier claim. Strict decode the envelope and compare its hash to cas.Digest. Use the heartbeat in this tx and persist the supplied matching owner. State CHECK already excludes an owner on confirmed. Require operatorChangedOne, then commit. Never reclaim.

```sql
UPDATE onboarding_actions SET state = 'claimed', owner = ?, owner_generation = ?, claimed_at = ?, generation = generation + 1
WHERE id = ? AND state = 'confirmed' AND generation = ? AND digest = ? AND confirmed_at <= ? AND expires_at > ?
```

Edge confirmed → claimed. TestOnboardingClaim/claim. Reuse S2c5 direct writer approach for every WHERE predicate, plus public method probes. Propagate SQL errors. An expired refusal never commits a claim. Publish a fresh heartbeat for each probe at its own clock, including 1009 on the early case. Do not mask the time predicate with stale readiness. Use TestOnboardingClaim/runner as public-path cases too. A SELECT fault on the closed helper stays a direct probe.

| Child under claim | Assertion | One-line edit |
|---|---|---|
| deadline, old, reader, begin, missing, foreign | S2c6 access matrix | Same S2c6 edits on shared helpers and claim returns, one at a time |
| swept, expiry | Project expired at 1600, persisted confirmed until successful retry sweeps. Swept stays expired even with earlier injected clock | `row.State == "expired"` → `false`, `onboardingExpired(row.State, row.ExpiresAt, now)` → `false`, H onboarding_actions.go:90 `expires_at <= ?` → `expires_at < ?` |
| cancelled, requested | Even with current revision and missing heartbeat, conflict before readiness. Give the earlier legacy refusal ErrOperatorInput so it is distinct | `row.State != "confirmed"` → `false` on cancelled previously confirmed and requested separately. Use ready owner for the direct SQL test |
| legacy, prior, evidence-error | Old confirmed row lacking counter and already stamped row give ErrOperatorInput. Fault only the evidence lookup and require its SQL cause | `!e.SignCount.Valid` → `false`, `e.ClaimedAt.Valid` → `false`, reader error `return err` → `return ErrOperatorConflict` in private tx helper. Rename sign_count in a disposable DB before lookup. The old 23-column projection still works |
| decode, hash | Malformed envelope → ErrOnboardingDecode. Changed canonical bytes with original digest → conflict | Decode error return `err` → `ErrOperatorConflict`, `sha256.Sum256(row.Envelope.V) != cas.Digest` → `false` |
| key, revision, digest, state | Direct zero changes under wrong ID, lower revision, flipped digest or exact cancelled revision. Public conflicts except absent ID | `id = ?` → `id <> ?`, `generation = ?` → `generation >= ?`, `digest = ?` → `digest <> ?`, `state = 'confirmed'` → `state IN ('confirmed','cancelled')` |
| early, due | Direct miss before 1010 and at 1600 with valid heartbeat. Public conflict and expiry respectively | `confirmed_at <= ?` → `confirmed_at <= ? + 1`, `expires_at > ?` → `expires_at >= ?` |
| offline, ignore | Absent runner refuses, BEFORE UPDATE IGNORE gives conflict even with good runner | `if err := onboardingRunner(ctx, tx, runner, a, now); err != nil {` → `if err := onboardingRunner(ctx, tx, runner, a, now); err != nil && false {`. Changed-one error `return err` → `return nil` |
| profile-propose, preset-create | Each claimed once at 1599, exact owner/generation and claimed_at on reopen, generation 3, proof unchanged. A retry even with current revision conflicts | `runner.Nonce, runner.Generation, now,` → `runner.Nonce, runner.Generation+1, now,`, `generation = generation + 1` → `generation = generation`, `return tx.Commit()` → `return nil` |

The public digest mismatch trips the hash check before SQL. The direct digest edit must still fail on its own. Vary only the SQL argument in that drive. Exercise the method's changed-one guard by IGNORE. A race on the one-connection pool cannot replace this test.

### S2c9 · Cancel before claim

`onboarding_cancel.go` +30, `onboarding_claim_test.go` +117, `onboarding_transition_drift_test.go` +6.
Add `func (c *Credentials) CancelOnboarding(ctx context.Context, id string, generation, now int64) error`. Use shared begin and keyed lookup (store identity), one changed row and commit. The controller of a future attended UI supplies the observed generation. No route here. No owner release after claim. Use one literal statement.

```sql
UPDATE onboarding_actions SET state = 'cancelled', terminal_at = ?, generation = generation + 1
WHERE id = ? AND state IN ('draft','requested','confirmed') AND generation = ? AND created_at <= ? AND expires_at > ?
```

Edges confirmed, draft, requested → cancelled (sorted). TestOnboardingClaim/cancel.

| Child under cancel | Assertion | One-line edit |
|---|---|---|
| deadline, old, reader, begin, missing, foreign | Shared access and keyed lookup as S2c6 | S2c6 edits on shared helpers and cancel returns |
| draft, requested, confirmed | Cancel each live state at 1599, retain evidence, operation, terminal second and revision +1. Claim refuses | Delete `'draft',`, `'requested',` or `,'confirmed'` independently in IN. `terminal_at = ?` → `terminal_at = ? - 1` |
| key, stale | Direct absent key and lower generation affect zero | `id = ?` → `id <> ?`, `generation = ?` → `generation >= ?` |
| early, due | 999 and 1600 typed conflict, no change | `created_at <= ?` → `created_at <= ? + 1`, `expires_at > ?` → `expires_at >= ?` |
| claimed, ignore | Claimed at current generation stays owned. BEFORE UPDATE IGNORE yields conflict | `'requested','confirmed'` → `'requested','confirmed','claimed'`. Changed-one error `return err` → `return nil` |
| retained | Reopen after confirmed cancellation. Identical proof retry returns cancelled without touching use | `return tx.Commit()` → `return nil` |

### S2c10 · Read-only authority judges

`host/authority/judge_onboarding.go` +62, `host/authority/judge_onboarding_test.go` +159. Provide `JudgeOnboardingAction(ctx context.Context, ro *store.Credentials, row store.OnboardingActionRow, raw []byte, now int64)` and `RecheckOnboardingAction(ctx context.Context, ro *store.Credentials, a approval.OnboardingAction, challenge [32]byte, expiry, now int64, raw []byte, by string)`, both returning `(*approval.SignedOnboardingAction, error)`. Neither takes an approver. No proof transport interface to the writer. Parse only passkeys. Use passkeyApprover and JudgeError steps. Judge the requested row, validating lengths before conversions. The recheck takes the runner's independently frozen inputs. Match exact signer. Neither writes. S3 must compare the evidence, status, claim, file, service and filesystem again before each effect.

TestOnboardingJudge. Reuse jgRig, jgPasskey, ojOpen, jgExec and boundedTestContext. Build canonical profile and preset actions with a multiline review. Verify unchanged counter and last use on both success and refusal. Require nil proof on every error.

| Child | Assertion | One-line edit |
|---|---|---|
| profile-propose, preset-create | Correct UV proof binds, signer webauthn:mark-mac, counter 2. Require nil error | N insert `if _, err := JudgeAssertion(ctx, ro, store.MintRequestRow{}, raw, now); err != nil { return nil, err }` before confirmation. Valid sibling now fails at request. Also require no-mint-judge red |
| mint, allowance, start, finish | Same enrollment signs the other prefixes over equal digest, challenge and expiry. Each fails ErrChallenge | H passkey_assert.go W6 `cd.Challenge != b64Challenge(h[:])` → `false`. Use the shared mint-shaped fixture twice with distinct payload digests for grant and mint |
| shape, length, consumed | Strict decode rejects trailing space. Short/long digest and challenge refuse before conversion. Cancelled gives RefuseConsumed | N `approval.DecodeOnboardingAction(row.Envelope.V)` → `approval.DecodeOnboardingAction(append(row.Envelope.V, ' '))` on positive. For shape replace decode error cause with `approval.ErrNotVerified`. `len(row.Digest.V) != 32` → `len(row.Digest.V) < 32` and likewise for Challenge with 33 bytes. `Consumed: row.State != "requested"` → `Consumed: false` |
| parse, unknown, closed, key | SSH, typed and empty fail parse. Unknown, closed ro, invalid COSE give exact steps | N `Step: JudgeStepParse` → `Step: JudgeStepLaw`. In lookup error return `return nil, err` → `return nil, ErrNotEnrolled`. H judge_verb.go replace `JudgeStepStore` and `JudgeStepStoredKey` with `JudgeStepLaw` inside passkeyApprover independently |
| counter, revoked, expiry | Equal counter, revoked and exact expiry fail at law with precise causes | N law return `Step: JudgeStepLaw` → `Step: JudgeStepParse`, H judge_verb.go `RevokedAt: a.RevokedAt` → `RevokedAt: 0`, N `Now: now` → `Now: row.CreatedAt` on confirmation |
| recheck, signer | Current counter 2 or later accepts 2 only for stored signer. Different or absent signer fails ErrOperatorApprover | N `s.ApprovedBy() != by` → `false`, recheck `return s, nil` → `return nil, nil` |
| moved, forged, late, lost | Newly revoked, altered frozen action, equality and counter still 1 give revocation, challenge, expiry and ErrOperatorCounter. Repeat unknown key on recheck | N replace recheck law error with `return nil, ErrOperatorApprover`, `Now: now` → `Now: expiry - 1`, H onboarding_signed.go:111 `ad.SignCount > p.SignCount` → `false`, N recheck lookup error `return nil, err` → `return nil, ErrOperatorApprover` |

### S2c11 · O04 reconnect and races

`onboarding_claim_test.go` +194 only. TestOnboardingClaim/reconnect. For each kind run sequential and simultaneous taps with `raceTwo`, one writer and independent testCtx deadlines. Install fixture AFTER UPDATE counters for sign_count, confirmed and claimed, **before** the calls. Check trigger counts independently of final values and read on reopen. Trigger rows only in the disposable DB. No ledger in production. Run both modes on request, confirmation and claim. Collect errors and returned rows in separate slots, then assert after raceTwo joins. Run both kinds inside each child.

| Child under reconnect | Assertion | One-line edit |
|---|---|---|
| sequential, race | Model the dropped POST result at the store. Run two requests for the same operation with different candidate IDs. Retry after reopen and recover the original ID. Freeze once, double confirm. Reopen after losing confirmation reply, retry. Race identical claims, retry after lost reply. Two confirms return same row, only one claim succeeds. Verify 1 action, 1 confirm, 1 key use, 1 claim, 0 effects. Reconfirm after claim returns claimed | H onboarding_actions.go:163 `case "link":` → `case "never":`. N S2c6 insert `_, _ = tx.ExecContext(ctx, "UPDATE webauthn_credentials SET sign_count = sign_count"); _ = tx.Commit()` before returning an identical replay. Require the second trigger event. N S2c8 insert `if row.State == "claimed" { return nil }` before state check |
| changed | One altered input byte with same operation conflicts. Same confirmed ID, changed assertion conflicts | H :148 `bytes.Equal(row.InputDigest, sum[:])` → `len(sum) > 0`. N S2c6 `!bytes.Equal(row.Assertion.V, assertion)` → `false` |
| target | Competing operation conflicts while claimed, distinct destination allowed. Require UNIQUE backstop via direct insert as well | H :162 `idBusy \|\| targetBusy` → `idBusy \|\| (false && targetBusy)`. H onboarding_schema.sql:42 `CREATE UNIQUE INDEX onboarding_active_target` → `CREATE INDEX onboarding_active_target` |
| cap | 15 V4 plus 1 confirmed refuse #17, retry links. Actual claim frees the slot but retains target | H onboarding_queue.go:15 `pending >= 16` → `pending > 16`. H :45 `'requested','confirmed'` → `'requested','confirmed','claimed'` |
| cancel-first, claim-first, duel | Ordered and raced cancellation vs claim at same generation, exactly one success. Loser conflict, one matching durable status and no effect | N S2c9 change changed-one error `return err` → `return nil` on claim-first. N S2c8 `row.State != "confirmed"` refusal `return ErrOperatorConflict` → `return nil` on cancel-first. On duel at 1011 insert `if now == 1011 { return ErrOperatorConflict }` before the claim commit and the cancel commit as separate ordered controls |

A forced winner in an uncoordinated race is a vacuous mutant. For duel itself pass a marked test context only to both competitors on an already confirmed fixture. Insert `if ctx.Value("duel") != nil { return nil, ErrOperatorConflict }` in beginOnboardingWrite. Require the ordered production kills as well. O04's single delivered effect needs S3/S5. Here the exact count is zero.


## Oracle handoff

| Oracle | Owners |
|---|---|
| O03 | S2a proof and E17 stay live. S2c3–6 own current enrollment, assertion/file binding, single counter advance, rollback and status replay. S2c10 owns the judge boundary. S2e owns actual HTTP crossings with allowance, mint, start and finish. S3/S5 own pre-effect rejudgement at dispatch. |
| O04 | Retain S2b admission, sweeps and cap. S2c6 kills split transactions. S2c7–9 and S2c11 own readiness, cancel, expiry, lost replies and one claim. S2d/e must repeat over transport. S3/S5 witness one effect and pre-reservation cancellation. |
| O12 | Every checkpoint runs the real parsed refusal, queue and transition rows and operator runner replay. S2c5/8/9 own extra writer sites. S2c2 owns migration parity. Keep O02 inert review. S2d owns request guards and S3/S5 own O05–07, O11 and O13. |

## Censuses and CI fan-out

* V17–V20, V30–V32. Credentials 14 → 15, 17 tables unchanged. Three action writers → four at S2c5 → five at S2c8 → six at S2c9. Preserve every CHECK, both immutable triggers, the 1811 abort and exact matrix. Old schema remains usable on existing paths. Keep the 12 child-first drops.
* 500 production Go files → 507 (+6 store, +1 authority). Keep 67 named roots, Background 70, TODO 0, WithoutCancel 7, six allowed reproducers. No new roots. Any new store Background or WithoutCancel requires a same-run census review and pin update before routing. Inject `_ = context.Background()` and `_ = context.WithoutCancel(ctx)` separately into the S2c1 reader in scan copies. Require TestProductionContextRoots to name that file.
* Policy files 71 → 77. Exemptions 101, bindings 31, bound laws 203, unbound and Go-only 0. No new exemption. Keep the six onboarding proofs and all 186 inline identities (5 + 20 + 41 + 100 + 8 + 12). On any law edit first load the pin's prompt. Require ai-check, verify and test from design_docs, zero failed, skipped, inconclusive or missing names. Delete a required proof and inline row separately to witness the manifests. For machine evidence require every named test and proof result and reject zero matches. Keep the kernel floor. No new process site.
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
M = `verifygate ripple authority daemon cmdworldd older-reader`. U = M plus `verify_ail broker-guard boundary build all`. Both exits require the full union. Before routing S2c1 the controller repeats V1–V37 and runs Gc and U on the clean base with named-s2b8b and the current 14/13 probe. Keep the independent named broker guard, full `verify_ail`, `go build ./...`, `go test -count=1 ./host/verifygate` and `go test -count=1 -timeout 1450s ./...` outside. Remove repeated legs within a call.

| Checkpoint | executor_fence in addition to prior G | commit_fence after named leg |
|---|---|---|
| S2c1 | G + TestOnboardingEvidence | Gc |
| S2c2 | Migration14 and Capacity extensions | Gc + M |
| S2c3 | TestOnboardingEnrollment | Gc |
| S2c4 | TestOnboardingConsumption | Gc |
| S2c5 | TestOnboardingConfirmationCAS, /sites 4 | Gc |
| S2c6 | TestOnboardingConfirmation | Gc + U |
| S2c7 | TestOnboardingClaim/runner, TestOperatorRunnerUnavailable | Gc |
| S2c8 | /claim and /sites 5 | Gc |
| S2c9 | /cancel and /sites 6 | Gc |
| S2c10 | TestOnboardingJudge and mint control, include authority in vet and compile | Gc + authority |
| S2c11 | /reconnect | Gc + U |

**Controller runner edits** (V33–V36). These are specifications. Re-pin BASE_SHA, S and PIN, hash the runner, bound each leg with bounded.py and record load and all sub-leg statuses. Keep positive and injected negative controls in disposable copies. Every new or changed route guard in the runner needs a positive predecessor or candidate and a failing copy.

* Add each `named-s2cN` from `named-s2b8b`. Save L before gate rebinds leg. Extend families() to named-s2c*. Preserve all eight Proof children, complete store set, preview and SKETCH_WANT=s2b4. Add cumulative JSON family checks from the machine plan under each root (including C1–4), with authority in its own package from S2c10. Require missing new names on predecessor with positive prior roots. Extend race to the same due onboarding names via `go test -race -count=1 -timeout 1150s -json -run '^TestOnboarding' ./host/store` and authority from S2c10. Reject race warnings. Retain the 20 + 6 and 13 V4 checks.
* Add all new Go files to TOUCHED and include judge_onboarding.go in no-exec-site. Leave daemon.go untouched. Keep pure-approval and no-mint-judge unchanged. Require live controls at V35. Inject `exec.Command("probe")`, approval `"os"` and `JudgeAssertion` separately into covered files. Require the instrument to reject each without running the edit. The judge route mutant also needs its behavioral kill.
* **no-onboarding-caller.** The current three exported methods remain declaration-only. Neither the new store proof call nor the judge matches that old API regex. The private freeze rule **does** block reuse. From S2c4 allow exactly one call each to decodeOnboardingFreeze and matchOnboardingFreeze in onboarding_proof.go. Still forbid other outside references to those names, freezeOnboardingCAS and the errFreeze sentinels. Require all three private declarations. Check every non-test production file including new files, pruning .git, vendor, .snap and .plan-trial. Ignore standalone line comments in the API scan. Require exactly one declaration per due exported name and zero other references, including method values, to ReadOnboardingAction, RequestOnboardingDraft, FreezeOnboardingDraft, then ConfirmOnboarding, ClaimOnboarding, CancelOnboarding, JudgeOnboardingAction and RecheckOnboardingAction. Use identifier boundaries. Only onboarding_proof.go may call approval.ConfirmOnboardingAction from S2c4. From S2c10 also allow the one confirmation and one check in judge_onboarding.go. No other callers. Reject `/surface/onboarding-actions` anywhere in production Go. Reject sibling SQL outside store, daemon, HTTP, CLI, live runner or effect wiring. Require V4 positive and one independent injected selector hit per API. Inject the route string and a raw sibling SELECT in the daemon separately. Require one hit each. For private exceptions, duplicate a valid call and move it outside the allowed file independently. Both copies must fail.
* **build-pair.** Overlay all candidate store and authority changes on the clean archive. Rename only due declarations to private probe names, including both judges from S2c10. Build daemon and worldd cleanly. Inject each original method value in surface_operator.go separately and each judge in a disposable daemon file importing authority. Require build failure naming that symbol. Restore each before the next. Review the clean production diff independently.
* **older-reader.** Preserve 14/13 at S2c1. From S2c2 retain a frozen 14/13 pair and add 15/14 using this plan base as the 14 reader. Update probes, filenames, expected user_version and exact newer refusal. Same reader opens its own 14 control. Record file hash and line count before and after each read. Mutate reader `case version > credentialsSchemaVersion:` to `case version > credentialsSchemaVersion+1:`. Require loss of the specific refusal and restored green. Leave all ripple witnesses and 12/12 census live.

## Collision surface

V37 is a local history check. No live PR claim. All 15 recent changes in the three trees are S2b-family work. Direct overlaps are credentials.go, credentials_test.go, onboarding_migration_test.go, onboarding_capacity_test.go, onboarding_transition_drift_test.go and the migration note. Check every new filename for concurrent creation. Recheck schema number, all downgrade sites, passkeys/useApprover, authority judge helpers, V4 heartbeat and cancellation, shared capacity, proof and freeze helpers, SQL inventory and QUICKSTART against active slots and open PRs at routing. Rebase and renumber before installation if another migration lands. Row 303 shares the allowance/mint boundary. Do not rely on its fix. Rows 305/307 are adjacent profile work. Retain the S2b shared-docs watch for row 273 (S2b plan Collision surface). S2d/e and S3/S5 depend on these private seams. No edits to their surfaces here.

## Premises found false

* V17. Schema 14 lacks claimed_at and independent credential and counter evidence. Install 15.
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
| V17 | `nl -ba "$s/onboarding_schema.sql"` | :3 PK, :16–19 times/generation/state, :21–24 review quartet, :25–30 assertion BLOB, approved_by, confirmed_at, owner, owner_generation, terminal_at only. :31–40 linked checks. :42–44 target and pending indexes. :58–68 immutable review/draft. :70–80 effects FK. No claimed_at, credential_id or per-row counter. |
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

## S2c1 scratch measurement

Reference only. No trial patch for landing. All trial source changes are under `.plan-trial/`. The controller deletes that tree. These observations do not replace the outside run.

| ID | Command | Observation |
|---|---|---|
| T1 | `mkdir -p .plan-trial && git archive HEAD \| tar -x -C .plan-trial`. Add only the two S2c1 files there. In the archive run `gofmt -w host/store/onboarding_evidence*.go` and `git diff --no-index --numstat /dev/null "$f"` per new file | 28 + 134 = **162** additions, zero deletions. The two-line transfer in Allocation leaves two lines in reserve. |
| T2 | `go test -count=1 -timeout 120s -v -run '^TestOnboardingEvidence$' ./host/store` | Parent and all 18 children PASS. Fixture stamp 14. Two original rows have the same digest and count. |
| T3 | Each edit from S2c1 alone, then `go test -count=1 -timeout 25s -run "^TestOnboardingEvidence$/^$child$" ./host/store` under a 42 s outer bound. Restore before the next edit | 25/25 focused kills for 24 distinct edits. The pair edit ran once per direction. Version 2, legacy 1, cid 3, count 3, pair 2, draft 1, clocks 4, first 3, last 4, missing 2. At clock-due the mutant accepted 1600. At missing both mutations returned nil error. At last the two scanner swaps returned wrong data. No compile errors or timeouts. |
| T4 | `shasum -a 256 host/store/onboarding_evidence*.go; wc -l host/store/onboarding_evidence*.go` before and after mutations | Production 13d2edefae4f54b1629fe698a0ab4e1760ec7387402e0b82ffec9feddcb36575 / 28. Test e0ecb160c9a4cded2242633df712674e0bb2b7db2a37df2a04b9c37d860797b9 / 134. Both unchanged. |
| T5 | `i=S2c1`, G as printed with `j=../design_docs/planned/sprint_w-ui-profile-propose-and-presets-s2c.json`, then machine executor_fence under `bash -ec` with 240 s bound | Completed, 30 JSON root logs. Evidence 19 named passes, Transition 202 children including sites and abort. Both vets, four-package compile, lawratchet and semantic_share --check returned 0. No tracked-share report claimed from an archive. An earlier shell attempt did not load onboarding_gate. Its temporary output was moved into trial scratch. Reran with the printed setup in one shell. |
| T6 | Repeat V31 adding NoNewDeadlineFreeStoreReads, CredentialsSchemaMatchesCanonicalDDL, OnboardingQueue, OnboardingCapacity and OnboardingFreeze. Run `go test -race -count=1 -timeout 120s -json -run '^Test(OnboardingEvidence\|OnboardingTransitionLaw)$' ./host/store` | Eleven named roots PASS. 501 files, 6 reproducers, 70/0/7 roots, 72 policy files, 101 exemptions, zero problems. Full transition logged 200. Race measurement 222 named passes including children. |
| T7 | `go test -count=1 -timeout 120s -json -run "^($names)$" ./host/$pkg` separately for V40's three lists | 20/20, 6/6 and 13/13 top-level passes. No missing root. |
| T8 | `go test -count=1 -timeout 25s -json -run "^TestOnboardingEvidence$/^$child$" ./host/store` on the restored trial, each of the 18 filters alone | 18/18 had exactly one pass for the requested child. No skip. No change to the full-parent assertion. |
| T9 | `jq -e . design_docs/planned/sprint_w-ui-profile-propose-and-presets-s2c.json >/dev/null`, compare keys and cumulative families with S2b, recompute file budgets and both counters, `bash -n -c` on each fence, compare parent with `git show HEAD:design_docs/planned/w-ui-profile-propose-and-presets-s2-sprint-plan.md` after removing the new sentence | jq returned 0. Same 42 top-level keys, 11 exact milestone shapes. 244 cumulative families. 1,115 + 922 = 2,037. All 22 fences parse. Parent differs by that sentence alone. |
