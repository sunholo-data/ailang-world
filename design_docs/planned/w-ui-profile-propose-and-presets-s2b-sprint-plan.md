# Row 269 Phase 2a · S2b · Store, migration and transition law

[Design r2](w-ui-profile-propose-and-presets.md) §§2.2–2.2.2, 3.3, 4–6 · [S2 plan and E1–E17](w-ui-profile-propose-and-presets-s2-sprint-plan.md) · [machine plan](sprint_w-ui-profile-propose-and-presets-s2b.json)

Iteration **538** · planner **codex:gpt-6.3-astra** · unattended · detached base `648ea7447283da5303c371346a6901369f7fd10c` (= local origin/dev).
Previous sprint **S2a′1**, iteration 537, PR #1016, merge `4de0cf41`, 221/250 (V1–V2).

**Exit condition.** A credentials writer can queue and freeze inert work for either kind, and a reader can recover the same review or its expiry. Only the migration and V4's shared accounting become reachable through existing code. Zero production callers of the onboarding API. No confirmation, claim, file effect, HTTP, CLI, allowance, activation, daemon or runner change. SQLite transactions and byte handling need the host's credentials authority. Decoded decisions belong in the checked sketch under S1–S6 of the coding standards. No kernel or package projection change.

## Allocation

Each checkpoint is one independently green run. Numbers are **additions plus deletions including tests**. Budget every incremental edit even when a later checkpoint rewrites it. Measure the cumulative base diff separately. Both ceilings bind. File names without directories below are under `host/store/`. A single + number means zero deletions.

| Checkpoint | Deliverable | Lines | Hard cap | Running |
|---|---|---:|---:|---:|
| S2b1 | E17 and isolated sibling DDL | 162 | 250 | 162 |
| S2b2 | Checked transition matrix and SQL enforcement | 191 | 250 | 353 |
| S2b3 | Credentials 14, downgrade fixtures and rollback note | 145 | 250 | 498 |
| S2b4 | Admission and expiry decisions, ratchet | 135 | 250 | 633 |
| S2b5 | Cross-table accounting and V4 compatibility | 140 | 250 | 773 |
| S2b6 | Store access, reads, sweep and drift | 160 | 250 | 933 |
| S2b7 | Admit and reconnect, both writers exercised | 200 | 250 | 1133 |
| S2b8 | Freeze CAS and immutable review | 215 | 250 | 1348 |

**1,348 / 1,400**. V3 gives 241 + 497 + 840 = 1,578 for the V4 analogues before the onboarding differences. Replacing the general SQL extractor with a single database transition guard and executed matrix saves most of the lifecycle cost. The file allocations replace S2's 1,230 extrapolation. No scope cut. The remaining 52 lines cover estimate error only. At 225 before the last witness, stop at a green boundary for a controller split. Never drop a witness to fit.

## Plan decisions

1. **B9, two identifiers** (V5–V8, V29, V38). The action grammars overlap exactly. Make allocated action IDs disjoint across the two tables for the life of the database, including tombstones. A copied status ID should identify one object even across route families. The V4 prune path retains the action link, so tombstones can enforce this check even after payload removal. Keep random `oa-` + 32 lower hex, generated upstream, and reject a collision inside either insert transaction. Never link to the other family. No new namespace or V4 proof change. Operation IDs are separate 32-lower-hex browser retry keys, unique within onboarding across both kinds. V4's existing retry ledger stays separate. Identical operation ID and identical input return the original status even at capacity, after expiry or with a newly generated candidate action ID. A new operation reusing an existing action ID conflicts. Compare a stored SHA-256 over the kind, requested basename and exact bounded input bytes (each prefixed by its big-endian uint32 byte length). Include every operator choice, including the checkout and all options. Exclude generated ID, challenge, time and server observations. A retry returns the original frozen host identity even if the server now observes a different destination, never retargeting the row. Retain both input and digest. S2d supplies strict decoded inputs in a stable encoding. The store computes the digest itself.
2. **Pending and active are different** (V5–V7, r2 §2.2). Count unexpired operator requested/confirmed plus onboarding draft/requested/confirmed. Reserve a slot at insertion, release on claim or terminal transition, and exclude due rows even if the corresponding writer has been offline. Claimed/running/uncertain still hold their target, consume no pending slot and never expire by a reader's clock. Index the active rows on (store, destination device, destination inode, basename) with `WHERE terminal_at IS NULL`. Store both uint64s as canonical unsigned decimal TEXT to preserve high bits. A draft needs a server-resolved target key before insertion. Refuse missing identity. Never use a browser path as identity. S2d/S3 must obtain it from trusted configuration and compare it again on freeze. No episode lock. Two distinct operations for one active target conflict even with equal input.
3. **Atomicity** (V4–V7). Use the file-backed writer lock, one connection and one transaction per write. Do reads, expiry, cap, ID checks and insertion through that transaction. Never nest a DB query on the single connection. Preserve V4 operation/review replay before capacity, episode exclusion, error types and v10–13 writes. V4 may read the sibling count and ID on v14 only. It never advances an onboarding row. Sweep onboarding only on onboarding writes. Count by clock even when no sweep has committed. No long-held transaction over attended input.
4. **Time and bytes** (V6, V8). The store assigns positive whole Unix seconds at insert and exactly +600 with overflow refusal. Freeze, retries and polling never extend it. At equality project expired with terminal time equal to expiry, persist on the next successful sweep, and deny freeze even before a sweep. Confirmed work also expires before claim. Preserve operation tombstones. Separate 1..65536 raw bytes including final LF from the canonical 1..131072 envelope and future passkey assertion. Require BLOB storage and compare the tagged SHA-256 of exactly those bytes. Never trim, reserialize the file or re-render on read. Freeze once, protect against SQL updates after freeze, and return independent buffers. Retain the envelope, confirmation and effect evidence needed by §3.3. No pruning API here.
5. **Bindings** (V9–V12). Add a separate transition binding to the same sketch. The existing binding points to approval's refusal mirror with 41 rows and a separately pinned contract window. The transition mirror is executable SQLite. Use a second test file and binding with `how` describing SQL replay, as distinct from the original Go binding. Keep O12's original named test mandatory. A further binding groups the two queue predicates in S2b4. The v14 DDL includes the final trigger before any store opens at 14. Production cannot request an arbitrary transition. Only specific CAS statements may change state. SQL guards the whole relation, while later sprints must separately prove authority at each new edge.
6. **Proof boundary** (V6, V8, V26, V30). Keep the file in artifact and reserve assertion for the later WebAuthn evidence. The review digest is SHA-256 of the canonical envelope. S2c must check the stored file tag again, bind the assertion bytes and credential before the same-transaction counter CAS, and retain confirmation time. S2b's freeze accepts no proof argument. Validate the envelope first. Then apply the two final facts of `approval.OnboardingActionRefusal` to the decoded envelope, with earlier checks marked clear only for this inert decision. Identity mismatches precede conflict. This comparison confers no signing authority. Test the order with F3. V4 still uses its existing artifact column for assertion bytes.

## Checkpoints

Each table gives the required assertion and a **single-line mutant**. Multiple edits in a cell are independent runs. G means the common executor gates and the per-checkpoint controller legs below plus all named tests and families due so far. The JSON commit_fence is the exact leg list per checkpoint. Mutants run one at a time in disposable copies. Require a green control, the specified row's diagnostic on red, then byte restoration and a green rerun. A compile error, another failing assertion, skip, missing identity or timeout earns no kill.

### S2b1 · E17 and isolated schema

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

| First rows | Mutation and expected killer |
|---|---|
| G1 above, `TestOnboardingProof/recheck` | Insert `in.Now = in.Expiry` immediately before the recheck's `return onboardingProof(j, d, in, false)`. Require “recheck approver enrolled after now”. |
| G2 above, `TestOnboardingProof/confirm` | Replace `credentialID: bytes.Clone(p.CredentialID)` with `credentialID: p.CredentialID` in the proof constructor. Require “proof aliases the input credential ID” for both kinds. |

Files · `host/approval/onboarding_signed_test.go` +11, `onboarding_schema.go` +8, `onboarding_schema.sql` +64, `onboarding_schema_test.go` +79 (all four measured). Embed versioned DDL without installing it. A single action row starts as the draft. Keep operation, input, target, creation, expiry, generation, frozen bytes, digest, challenge, approval, owner and terminal fields. A separate `onboarding_effects` table holds effect identity, action FK, phase, reservation and observation evidence including staging and installed inode, path, digest and times. Keep uncertainty active. Test the actual embedded DDL in an isolated SQLite fixture with FK enforcement. G + `TestOnboardingSchema` and the following rows.

| Row | Assertion | One-line edit |
|---|---|---|
| D1 | Both kinds insert as drafts, activation fails the kind CHECK | add `'profile-activate'` to the kind IN list |
| D2 | 600 seconds succeeds, 601 fails | `expires_at = created_at + 600` → `expires_at BETWEEN created_at + 600 AND created_at + 601` |
| D3 | A draft carrying a proof fails | replace `state NOT IN ('draft','requested')` with `state <> 'requested'` in the no-proof guard |
| D4 | Second ID and operation for the same active target fail UNIQUE, another destination and reuse after terminal succeed | `CREATE UNIQUE INDEX onboarding_active_target` → `CREATE INDEX onboarding_active_target` |
| D5 | 65536-byte BLOB succeeds, 65537 fails CHECK | `length(artifact) BETWEEN 1 AND 65536` → `length(artifact) BETWEEN 1 AND 65537` |
| D6 | Short TEXT fails even at a valid byte length | `typeof(artifact) = 'blob'` → `1 = 1` |
| D7 | Replacing a frozen file fails and reread equals original | `WHEN OLD.artifact IS NOT NULL` → `WHEN 0` |
| D8 | Orphan effect fails FK and a real reservation succeeds | delete `REFERENCES onboarding_actions(id)` from the action FK |
| D9 | Same operation with another target fails UNIQUE | `operation_id TEXT NOT NULL UNIQUE` → `operation_id TEXT NOT NULL` |
| D10 | Changing the original request fails with immutable onboarding draft | remove `input,` between basename and input_digest in the immutable draft trigger |
| D11 | 131073-byte envelope fails CHECK | `length(envelope) BETWEEN 1 AND 131072` → `length(envelope) BETWEEN 1 AND 131073` |
| D12 | After confirmation, claim, running and reservation, uncertainty keeps the target locked | replace index predicate with `WHERE terminal_at IS NULL AND state <> 'uncertain';` |
| D13a–d | Each change of store, device, inode or basename alone permits another active target | in the index drop exactly one of `store`, `dest_dev`, `dest_ino`, `basename` per run |
| D14 | An observed effect needs observed_at, updating both succeeds | replace `CHECK ((phase = 'observed') = (observed_at IS NOT NULL))` with `CHECK (1)` |

The isolated fixture exercises metadata constraints via SQL. It supplies abbreviated values where validation belongs to the later host API. Neither the fixture nor the migration invokes an effect.

### S2b2 · O12 transition law

Files · `design_docs/sketches/onboarding.ail` +84, `onboarding_schema.sql` +12, `onboarding_transition_drift_test.go` +86, `design_docs/semantic-laws.json` +2/−1, `scripts/verify_ail.sh` +3/−3. G + `TestOnboardingTransitionLaw`, `TestProfilePreviewLaws`, pinned sketch and full verify_ail, verifygate. Append `onboardingTransitionAllowed` on two string states, total on malformed inputs. Write the Z3 postcondition first, result iff the exact relation below. Both string inputs have an unrestricted domain. Omit requires for this total predicate so unknown states and all refusals remain provable. Implement separately by source-state branches. The two kinds share the same graph. In the binding specify `source` as `design_docs/sketches/onboarding.ail`, `laws` as `["onboardingTransitionAllowed"]`, `test` as `host/store/onboarding_transition_drift_test.go`, `func` as `TestOnboardingTransitionLaw`, and describe the actual trigger in `how`. Omit `go` for SQL. Bind both S2b4 names explicitly to `host/store/onboarding_queue.go` and `TestOnboardingQueueLaws` in `host/store/onboarding_queue_drift_test.go`.

| From | All legal successors |
|---|---|
| draft | requested, failed, expired, cancelled |
| requested | confirmed, expired, cancelled |
| confirmed | claimed, expired, cancelled |
| claimed | running, failed, expired, cancelled |
| running | succeeded, failed, uncertain |
| uncertain | succeeded, failed |
| succeeded, failed, expired, cancelled | none |

Only an attended resolution or definitive evidence may settle uncertain. A claimed expiry needs an explicit pre-reservation CAS. A running failure requires proven non-delivery. Never redispatch uncertain work. Encode all 100 ordered pairs once in inline tests (19 true, 81 false, two rows per line, cancelled last on each axis). Load with sketchtest, reject duplicates and require exact Cartesian coverage against the ten SQL CHECK states and both kinds. Compare exact state and kind sets independently. Pin SHA-256 of the raw signature through contract before `tests [`, including any requires, to catch weakening (E1/E7). Execute every pair for each kind against the real embedded BEFORE UPDATE OF state trigger. Use valid source rows and destination-shaped assignments with ancillary columns consistent, rolled back per pair. Require one affected row and actual target on true, the specific transition abort on false, including self-loops. A different CHECK failure is not evidence. Use fresh rows with frozen fields stable except the draft freeze. Omit frozen column names from UPDATE on any already frozen source so the immutable-review trigger cannot obscure a rejection. A rejected edge must raise the explicit transition error before row checks. Drive the SQL trigger even for future S2c/S3 transitions, keeping the advertised host surface limited to the actually implemented sites. Assert 200 executions. Test actual production CAS sites again in S2b6–8.

| Row | Assertion | One-line edit |
|---|---|---|
| L1 | Missing pair and exact Leg 2j name refused | delete `, (("cancelled", "cancelled"), false)` from the last line |
| L2 | Duplicate rejected at constant count | replace `(("cancelled", "cancelled"), false)` with `(("cancelled", "expired"), false)` |
| L3 | Golden rejects a weakened or unreachable contract even if verification succeeds | insert `requires { false }` before ensures, separately replace ensures opening with `ensures { true \|\|` |
| L4 | Body violates proof and named requested→confirmed row | change the body comparison `to == "confirmed"` to `to == "claimed"` |
| L5 | SQL matrix rejects an extra edge and a missing edge | replace `('confirmed','expired','cancelled')` in the requested arm with `('confirmed','claimed','expired','cancelled')`, separately with `('expired','cancelled')` |
| L6 | CHECK domain mismatch is fatal | add `'waiting'` to the SQL state list |
| L7 | Missing proof identity fails Leg 1 | rename only the exported function to `onboardingTransitionGone` |
| L8 | False-row value flip caught by SQL replay | `(("draft", "running"), false)` → `(("draft", "running"), true)` |

### S2b3 · Migration 14

Files · `credentials.go` +14/−3, `credentials_test.go` +2/−2, `onboarding_migration_test.go` +92, `docs/QUICKSTART.md` +8 and the 24 lines below. G + `TestOnboardingMigration14`, `TestCredentialsSchemaMatchesCanonicalDDL`, `TestOperatorSchema10`, `TestNarrowChildrenUpgradeFromV12`, `TestOperatorEpisodeOwnerReadSchema`, ripple tests below, whole store, authority, daemon and cmdworldd outside. V28 confirms the v12 fixture follows the version constant.

At the base line numbers in verification row V4 change :61 to 14, keep :65 at 9 and :69 derived. Insert the exact sorted 17-table case ahead of :96 in :94–121 with both new names after narrow_children. Preserve the 15-table v13 case. Keep :396–412's exact validation and upgrade mode and :417–418's newer-version refusal. Append `if version < onboardingVersion` after :466–468 in :433–468. Use the same embedded SQL last at :490. Preserve transactional DDL and stamps :474/:494. Leave credentials_schema.sql alone. Change the independent literal 13 and diagnostic at credentials_test.go:121–122. Near the service upgrade instructions document a consistent pre-upgrade backup with writers stopped, v14 on fresh create or explicit startup upgrade, older binary refusal, stop writers and restore that backup before rollback, and the loss of later writes. Never suggest lowering user_version.

On the rollback row, collide with `CREATE INDEX onboarding_pending ON session_credentials(episode_id)` in a disposable v13 fixture. Use V7's full-schema helper. Separately compare each pre-existing table using a deterministic ordered dump with NULL and binary values distinguished. Take observation hashes and line counts only after setup. M3's credential is a normal result of the v13 positive-control path on a disposable DB, never a seed in a watched store. The controller checks QUICKSTART against M5's actual older-reader diagnostic.

**All downgrade sites** (V13–V14, V39). Prefix each existing inline DROP sequence with `DROP TABLE IF EXISTS onboarding_effects; DROP TABLE IF EXISTS onboarding_actions; ` in child-first order. Paths in the first nine rows are in `cmd/ailang-worldd/`. Preserve every existing refusal assertion. Controller runs each named test in its package.

| File and base lines | +/− | Witness |
|---|---|---|
| approve_await_refusals_test.go:148,149 | 2/2 | TestApproveAwaitNeedsSchema7AndItsRequest |
| approve_passkey_refusals_test.go:59 | 1/1 | TestApprovePasskeyRefusalsBeforeAnyEffect |
| approve_passkey_test.go:99 | 1/1 | TestApproveByPasskey |
| approve_sig_test.go:219 | 1/1 | TestApproveBySignatureRefusalsBeforeAnyEffect |
| approver_label_test.go:85 | 1/1 | TestApproverListAndRevokeShowPasskeys |
| approver_passkey_test.go:157 | 1/1 | TestPasskeyEnrollFlagRules |
| approver_rig_test.go:67 | 1/1 | TestApproverEnrollRefusals, TestApproverRevoke, TestApproverList |
| episode_finish_surface_test.go:253 | 1/1 | TestPutFinishVerbRequestRefusals |
| operator_service_test.go:290 | 1/1 | TestOperatorServiceStartup |
| host/authority/judge_test.go:61 | 1/1 | TestJudgeAssertionIsTheCLIJudge |
| host/daemon/surface_approve_rig_test.go:180 | 1/1 | TestRequestsJSON, TestApprovePOSTRefusalArms |

| Row | Assertion | One-line edit |
|---|---|---|
| M1 | Fresh file version 14, reopen read-only, exact table set and DDL including indexes and triggers | remove `+ onboardingSchemaSQL` at fresh exec |
| M2 | Build genuine 13 from prior concatenation, normal open stays 13, upgrade once to 14, full sqlite_schema equals fresh, repeat returns false | change `version < onboardingVersion` to `version < onboardingVersion-1` |
| M3 | Before and after, compare ordered old DDL and ordered row dumps per old table by SHA-256 and line count, including a nonempty normal credential fixture | append `DELETE FROM session_credentials;` to migration SQL |
| M4 | Induce late index-name collision, require error, original schema and stamp 13 after rollback | replace the failed Exec branch's return with `_ = tx.Commit(); return err` so M4 must detect partial DDL even though an error was reported |
| M5 | Future 15 open refuses with CredentialsSchemaError and specific newer diagnostic, unchanged file SHA/lines | `case version > credentialsSchemaVersion:` → `case version > credentialsSchemaVersion+1:` |
| M6 | A v14 missing the child table refuses even on upgrade | remove `"onboarding_effects",` in v14 table list |
| M7 | Downgrade fixtures still open at intended versions | at each listed line separately omit `DROP TABLE IF EXISTS onboarding_actions;` and require the named path to reject the unexpected table set. If a generic error masks it, run a disposable probe immediately after the DROP sequence requiring the exact expected application table list |

Re-run the same version-14 fixture with a disposable base reader (base source and a test using OpenCredentialsReadOnly). Assert the specific 14 vs 13 refusal, compare SHA/lines before and after. Control with a v13 file opened by the same reader. Mutate its :417 as M5. This is a controller probe, outside the shipped diff.

### S2b4 · Bind admission and lazy expiry

Files · `design_docs/sketches/onboarding.ail` +36, `scripts/verify_ail.sh` +2/−2, `design_docs/semantic-laws.json` +2/−2, `onboarding_queue.go` +33, `onboarding_queue_drift_test.go` +58. G + `TestOnboardingQueueLaws`, `TestProfilePreviewLaws`, pinned sketch, verify_ail, lawratchet. Add the scope glob and binding together. Keep the Go mirrors internal. The queue law classifies after shape and identity checks. Z3 requires a nonnegative pending count and ensures exact equivalence for each outcome. Return link iff seen and same, conflict iff seen and changed or unseen and occupied, capacity iff unseen, free and pending ≥16, admit otherwise. Use a separate input tuple per row below. Exercise adjacent decisions in conflict, especially changed input with a full queue and identical input with its own occupied target. The expiry law takes a state, expiry and now, and ensures exactly the three pending states expire when due. Pin both raw contracts as in L3. Parse with sketchtest.Pick/Replay, require exact distinct inputs. Admission never invokes the proof judge. Freeze checks only the envelope and the two final facts in decision 6.

| Row | Assertion | One-line edit |
|---|---|---|
| Q1 | `onboardingQueueDecision` has 8 cases in (seen, same, occupied, pending) order. Link (1,1,0,0) (1,1,1,16). Conflict (1,0,0,0) (1,0,1,16) (0,0,1,15) (0,0,1,16). Admit (0,0,0,15). Capacity (0,0,0,16) | swap the Go switch line `case seen && same:` for `case seen && same && !occupied:`, separately change `case seen \|\| occupied:` to `case occupied:`, then to `case seen:`, and change `pending >= 16` to `pending > 16` in separate runs |
| Q2 | `onboardingExpired` has 12 rows, equality for every state and one second before and after draft expiry | change `expires <= now` to `expires < now`, separately change the membership term `state == "confirmed"` to `state == "confirmed" \|\| state == "claimed"` |
| Q3 | Exact sketch rows and strong proofs for both | place the last row alone on its own line. Delete `((false, false, false, 16), "capacity")` or `(("draft", 1600, 1601), true)` together with its separator in separate runs, then apply L3 to each contract separately |
| Q4 | Scope actually rejects an unbound export | append `func UnboundOnboardingProbe() bool { return true }` to onboarding_queue.go and require TestLawRatchetHoldsAtHEAD to name it |

### S2b5 · V4 side of the shared budget

Files · `operator_actions.go` +18/−6, `onboarding_queue.go` +34, `onboarding_capacity_test.go` +82. G + `TestOnboardingCapacity/operator`, `TestOperatorAdmissionBoundaries`, `TestOperatorReconnect`, `TestOperatorDuplicateTap`, `TestOperatorActionLifecycleLaw`, `TestOperatorPrune` and `TestOperatorTerminalExclusion`. Pass version and now from RequestOperatorAction into the private insertion path. Replace :199–207's single-table pending calculation and cutoff with a transaction helper returning both counts and collision facts, feeding Q1. Keep V4's episode and ID guards. On v10–13 skip all sibling SQL. Propagate query errors. Use direct valid fixture rows until the second writer lands. Give the candidate a fresh episode, operation, review and ID unless that fact is under test. Stagger insertion times so only the intended row is due at each clock boundary. In C2, admit 15 V4 rows created at 1100, one sibling at 1000. At 1599 a V4 candidate is full, at 1600 the very same insert succeeds. For C4 drop the sibling table only on an isolated already-open v14 fixture. A missing table must never be treated as an older schema. In each V4 positive fixture adjust CreatedAt and ExpiresAt on the candidate too so it passes the independent deadline guard (V5).

| Row | Assertion | One-line edit |
|---|---|---|
| C1 | 14 live V4 + one draft permit V4 #16, a distinct #17 refuses ErrOperatorCapacity. Repeat with requested and confirmed sibling. At capacity replay an existing V4 request and check same ID | replace `pending += siblingPending` with `pending += 0 * siblingPending`, separately change the V4 cutoff to `pending >= 15` in the shared mirror |
| C2 | At exact sibling expiry another V4 insert succeeds, without changing sibling state | change `expires_at > ?` to `expires_at >= ?` in sibling count |
| C3 | V4 candidate matching even a terminal onboarding ID conflicts, independent ID succeeds | add `AND terminal_at IS NULL` to the sibling ID lookup |
| C4 | Genuine v10 and v13 normal writers still admit, v14 missing sibling query fails closed | replace `version >= onboardingVersion` with `version >= 10`, separately replace the sibling query error return with `return pending, occupied, nil` |

### S2b6 · Deadline-bound reads and expiry

Files · `onboarding_actions.go` +84, `onboarding_actions_test.go` +76. G + `TestOnboardingQueue/read`, `TestOnboardingQueue/expiry`, `TestNoNewDeadlineFreeStoreReads`. Define row and scanner, version/deadline guard, `(*Credentials).ReadOnboardingAction(ctx,id,now)` and transaction-only sweep. Project expiry on a read without writing. Use an UPDATE with state and time predicates, setting terminal_at to expires_at. Keep uncertain work untouched. Execute the real sweep against all ten states on both sides and at equality, comparing to Q2 and L's parsed rows, checking cardinalities and tombstones. Record this site for F6. Do not copy the V4 sweep to a second Go file, which would add an operator state site (V26).

| Row | Assertion | One-line edit |
|---|---|---|
| R1 | No deadline yields ErrNoDeadline, v13 yields OlderCredentialsStoreError Need 14, unknown ID yields ErrOperatorMissing | remove `requireDeadline(ctx)` guard by changing its error test to `err != nil && false`, separately change `c.version < onboardingVersion` to `c.version < 13`, replace missing mapping with `return row, sql.ErrNoRows` |
| R2 | Read-only second handle shows draft at 599, expired at 600, raw row stays draft and original deadline survives | change read projection to `onboardingExpired(row.State, row.ExpiresAt, now-1)` |
| R3 | Sweep exactly the three due sources, zero on repeat, keep later rows and retained IDs | change sweep `expires_at <= ?` to `expires_at < ?`, separately delete `'confirmed'` from the state list |
| R4 | Sweeping at +601 still stamps +600 | change `terminal_at = expires_at` to `terminal_at = expires_at + 1` |

### S2b7 · Admission and reconnect

Files · `onboarding_actions.go` +89, `onboarding_actions_test.go` +91, `onboarding_capacity_test.go` +20. G + `TestOnboardingQueue/admit`, `TestOnboardingQueue/retry`, `TestOnboardingCapacity/onboarding`. Define `(*Credentials).RequestOnboardingDraft(ctx,request,now)`. Its request carries candidate ID, operation ID, kind, store path, destination file ID, basename and bounded bytes. All three methods return an onboarding row and error. The row carries the raw input, original digest, immutable target, revision, timestamps and any review columns. Keep nullable SQL values distinguishable on load. Require deadline, v14, locked canonical store, valid candidate and operation IDs, closed kind, target shape and identity, 1..131072 input bytes and valid clock. Use V4's operation grammar. Reject NUL or separators in basename. In one transaction sweep, find retry, compare digest, check both ID spaces, active key and pending count, use Q1, insert generation 1 or return original and commit. Use ErrOperatorInput, ErrOperatorConflict, ErrOperatorCapacity and ErrOperatorExpired consistently. Require both write paths to fail closed without a deadline or on v13, with the R1 guard mutants. Use the same typed guards on freeze. Race tests use a shared writable handle with distinct contexts and a start barrier, no sleeps.

| Row | Assertion | One-line edit |
|---|---|---|
| A1 | Each kind stores one draft, no frozen bytes, proof or effect. Reject bad operation, malformed action ID, activation, zero inode and traversal separately | replace each respective guard with `false` in its invalidity disjunction, e.g. `!ValidOperatorOperationID(r.OperationID)` → `false`, `!actionID.MatchString(r.ID)` → `false`, `r.Kind != approval.OnboardingProfilePropose && r.Kind != approval.OnboardingPresetCreate` → `false`, `r.DestinationID.Ino == 0` → `false`, `!basename.MatchString(r.Target)` → `false`. Require typed input refusal before SQL |
| A2 | Foreign store, clock zero or overflowing +600, empty and 131073 input fail, 131072 succeeds | change `r.Store != c.lock.dbPath` to `false`, `now <= 0` to `now < 0`, `now > math.MaxInt64-600` to `false`, `len(r.Input) == 0` to `false`, `len(r.Input) > 131072` to `len(r.Input) >= 131072` and independently `len(r.Input) > 131073` |
| A3 | Lost response with regenerated candidate returns same ID and original creation, including at capacity and after expiry. Same operation with one changed byte, kind or basename conflicts | replace retry lookup `WHERE operation_id = ?` with `WHERE id = ?`, separately replace digest comparison `bytes.Equal(row.InputDigest, sum[:])` with `true`, separately replace `[]byte(r.Kind)` and `[]byte(r.Target)` in digest framing with `nil` one at a time |
| A4 | Different operations racing same target yield one success, one typed conflict. After expiry free target but retain original link. Same action ID on another operation or a V4 ID (even terminal) conflicts | replace `idBusy \|\| targetBusy` with `idBusy \|\| (false && targetBusy)` so a raw SQL error leaks, separately use `(false && idBusy) \|\| targetBusy` and narrow the V4 ID lookup to `id = ? AND terminal_at IS NULL` |
| A5 | 15 V4 including confirmed plus one onboarding block a distinct onboarding #17. At 14+1 race both writers for #16, exactly one ErrOperatorCapacity, total 16. Repeat with 15 onboarding plus one V4 and refuse another V4. At equality a due V4 frees one slot for onboarding. Claimed work releases a slot | change `pending := operatorPending` to `pending := 0 * operatorPending`, separately change V4 `expires_at > ?` to `expires_at >= ?` for onboarding admission, and change sibling count `IN ('draft','requested','confirmed')` to `IN ('draft','requested','confirmed','claimed')` |
| A6 | Two simultaneous identical taps return the same durable ID, raw count one | delete the link arm by changing `case "link":` to `case "never":` in caller with fail-closed default |

### S2b8 · Freeze CAS and site coverage

Files · `onboarding_freeze.go` +87, `onboarding_freeze_test.go` +103, `onboarding_transition_drift_test.go` +25. G + `TestOnboardingFreeze`, final controller set. `(*Credentials).FreezeOnboardingDraft` accepts expected ID, generation and input digest, canonical envelope bytes, raw file, challenge [32]byte and injected now. Reuse approval.DecodeOnboardingAction. Recompute file tag and canonical signature digest. Bind stored ID, kind, canonical store, destination identity and basename. Runner checks actual service, policy and filesystem in S3. CAS draft→requested, increment generation, guard original creation and strict expiry and verify one row. Never accept proof here. Use the existing refusal law for shape before identity before conflict. Return typed errors for stale/expired work. Keep runner input interpretation in later kind handlers.

| Row | Assertion | One-line edit |
|---|---|---|
| F1 | Each kind, exact file bytes including LF, envelope, digest, challenge, unchanged expiry, generation 2 and no proof after reopen. Mutate input and read slices then reread | change artifact SQL argument to `file[:len(file)-1]`, separately set `generation = generation` |
| F2 | 65536 succeeds, empty and 65537 fail before SQL (pin distinct size and LF causes). Wrong raw SHA or absent LF with recomputed tag refused | `len(file) > 65536` → `len(file) >= 65536` and independently `len(file) > 65537`, `len(file) == 0` → `false` with safe LF test, `a.Artifact != tag` → `false`, `!bytes.HasSuffix(file, []byte{10})` → `false` |
| F3 | Noncanonical envelope wraps ErrOnboardingDecode. For each of ID, kind, store, device, inode and target independently, a valid envelope against mismatched draft refuses. Identity precedes stale revision | replace decoder argument `raw` with `bytes.TrimSpace(raw)` for a trailing-space row. Replace one comparison with `false` per run in the identity disjunction for `a.ID != row.ID`, `a.Kind != row.Kind`, `a.Store != row.Store`, `a.DestinationID.Dev != row.DestinationID.Dev`, `a.DestinationID.Ino != row.DestinationID.Ino`, `a.Target != row.Target`. Keep the lookup ID independent of a.ID. Vary draft kind only for that mismatch. For the double fault replace `IdentityCurrent: current` with `IdentityCurrent: current \|\| stale` |
| F4 | Stale generation or input digest and a second freeze conflict, equality expires even without sweep, before creation refuses, +599 succeeds | replace each WHERE fragment separately, `generation = ?` → `generation >= ?` with stale 0, `input_digest = ?` → `input_digest IS NOT NULL AND ? IS NOT NULL`, `state = 'draft'` → `state IN ('draft','cancelled')` against a cancelled draft with its exact current generation (a trigger abort instead of zero rows kills this), `expires_at > ?` → `expires_at >= ?`, `created_at <= ?` → `created_at <= ? + 1` with now = created_at − 1. Exercise actual SQL inside test transaction even when a Go precheck masks an edit |
| F5 | Two writers racing one revision yield one requested row and one conflict. Install a fixture BEFORE UPDATE trigger using RAISE(IGNORE) for an otherwise valid freeze. Demand typed conflict on zero affected and original bytes on reread | replace `return operatorChangedOne(res, err)` with `_, _ = res, err; return nil` in the CAS helper |
| F6 | Walk all production store Go files with go/parser including package-level constants (V26's function-only walk would miss this mutant). Enumerate SQL string literals, normalize whitespace, require exact state writer set (one draft INSERT, sweep and freeze UPDATEs) and link each actual transition to a true parsed pair. Fail on unfamiliar DML including REPLACE | append `const strayWrite = "UPDATE onboarding_actions SET state='running'"` to onboarding_freeze.go. For SQL-only drift change freeze SET to `state='failed'` |

## Oracle handoff

S2b owns O12 for the transition, queue and expiry laws, O04's contention, cap, retry and expiry, the inert store part of O02, and E17 under O03. Keep both approval and store V4 parity. S2c owns TestOnboardingClaim, heartbeat readiness, cancellation, owner/generation, the judge and atomic confirmation with usePasskey, replay and counter rollback. S2d owns TestOnboardingRequest, all strict JSON, method, guard and escaped-output arms behind production-off. S2e owns confirmation HTTP and allowance/mint/start/finish crossings. S3/S5 own pre-effect rejudgement, reservation, provenance, recovery and file effects (O05–07, O11, O13). Extend the SQL site inventory with each later writer. No inference of authority from a stored flag.

## Censuses and CI fan-out

| Census | Base → S2b |
|---|---|
| Credentials / application tables (V4) | 13 / 15 → 14 / 17 at S2b3 |
| Context roots (V15) | 67 names, Background 70, TODO 0, WithoutCancel 7, including 3 store Background pins, unchanged. Production files scanned 491 → 495 for four new production Go files. Never add roots or change pins |
| Lawratchet / semantic inventory (V9–V10) | Policy files 67 → 69 → 70 → 71 at S2b4/6/8 (V22). Scope globs 13 → 14 with `host/store/onboarding_*.go`. Bindings 29 → 30 → 31, sources 22, bound laws 200 → 201 → 203, exemptions 101 unchanged. Unbound and Go-only stay 0. SQL methods are pointer-receiver I/O, no exemptions |
| REQUIRED_VERIFIED and Leg 2j (V11, V35) | Append onboardingTransitionAllowed at S2b2 and onboardingQueueDecision, onboardingExpired at S2b4. 3 → 4 → 6 proofs. Preserve 5 + 20 + 41 names. Add 100 then 8 + 12, totals 66 → 166 → 186. Set exact counts at :832. Demand each identity once with status pass |
| Module and kernel gates (V11) | 18 sketches, 44 modules, 46 files, 16 kernel identities, 42 kernel tests, 1195 se-tools tests all fixed. No module_manifest_gate_test.go edit |
| Process sites (V16) | 17 in 15 files, unchanged. Require real broker guard outside |
| CI (V17) | ailang-verify :18/:43/:69–115 uses latest on early legs and pinned package leg. Watch latest separately. go-verify :117/:312 builds and tests, :402/:406/:410 semantic scripts and ratchet, go-race-verify :467/:557 exercises concurrency. Keep go-real-binary :560. No CI edits |

## Run contract and fences

Lane resolved at run time, one run per checkpoint ≤30 min. No git writes. Copy **every** changed and created file cumulatively to `.snap/<checkpoint>/<repo path>` after green. Controller compares incremental snapshots and cumulative base with `git diff --no-index --numstat` between clean extracts with overlays (rc 1 means differences). Include new files, tests, docs, adds and deletes. Stop on cap breach or missing witness and report actual counts. No code copied unjudged from scratch. Controller runs whole-tree and inventory legs on clean tracked trees, excluding .snap and .plan-trial. The semantic-share report needs a populated tracked list (T6). No shared log, home, state database or live service writes. For unchanged claims observe SHA-256 and line count on both sides (absent is legitimate). Never seed a watched path. Only disposable test fixtures under the worktree.

Every Go invocation including controller and mutation commands starts under this environment from its tree root. Leave GOCACHE inherited. Load `"$PIN" prompt` before any sketch work.
```sh
export PATH=/opt/homebrew/bin:$PATH
unset GOFLAGS
export PIN="$HOME/.pinned-ailang/v1.0.0/ailang"
export AILANG_BIN="$PIN" WORLD_PKG_AILANG_BIN="$PIN" WORLD_TOOL_AILANG_BIN="$PIN"
mkdir -p "$PWD/.snap"
export TMPDIR="$(mktemp -d "$PWD/.snap/.s2b.XXXXXXXX")"
export AILANG_STATE_DIR="$(mktemp -d "$TMPDIR/state.XXXXXXXX")"
export AILANG_CACHE_DIR="$(mktemp -d "$TMPDIR/cache.XXXXXXXX")"
onboarding_gate() {
  result="$(go test -count=1 -timeout 280s -json -run "^$1$" "$2")" || { printf '%s\n' "$result" >&2; return 1; }
  printf '%s\n' "$result" | jq -se --arg n "$1" 'any(.[]; .Action == "pass" and .Test == $n)'
}
```

Use fail-fast execution (`set -eo pipefail`), check every exit and inspect output. Store the generated Go build tree in the temporary directory above. V34 and T8 distinguish that disposable scratch space from checkpoint overlays. Run whole-package checks on a clean tree without any snapshot copies or the preserved trial. The temporary directory alone may exist under .snap during a check. Require `TestProductionGoSurface` (six allow-listed reproducers) alongside the root census. Never change an allow-list for scratch files.

**G each run.** Run `gofmt -l` on touched Go sources and require clean output. Require these legs and every cumulative checkpoint test.

```sh
go vet ./host/approval ./host/store
GOOS=linux go vet ./host/approval ./host/store
go test -count=1 -timeout 600s -run '^$' ./host/approval ./host/store ./host/lawratchet ./host/verifygate
go test -count=1 -timeout 280s ./host/lawratchet
bash scripts/semantic_share.sh --check
onboarding_gate TestOnboardingProof ./host/approval
onboarding_gate TestOnboardingDerivationLaws ./host/store
onboarding_gate TestProductionContextRoots ./host/store
onboarding_gate TestProductionGoSurface ./host/store
onboarding_gate TestOnboardingSchema ./host/store
onboarding_gate TestNoNewDeadlineFreeStoreReads ./host/store
onboarding_gate TestCredentialsSchemaMatchesCanonicalDDL ./host/store
onboarding_gate TestOperatorSchema10 ./host/store
```

For a root-census negative control from S2b6, insert `_ = context.Background()` in ReadOnboardingAction and separately `_ = context.WithoutCancel(ctx)`. Require TestProductionContextRoots to report the new reference in that file. Use the top-level name with onboarding_gate, then check slash-qualified families in the same JSON. Require individual JSON pass records for envelope, intent, decode, confirm, crosskind, binding, recheck, silent and every due store family. Reject any skipped or missing expected name. On sketch edits run ai-check, verify and test from design_docs on sketches/onboarding.ail with the pin. Require check passed, exact proved identities, zero errors, counterexamples, inconclusive or skipped and exact named tests. Mutate the proof and test manifests independently as L7/L1. Never accept a bare exit code.

**Controller outside the sandbox.** Re-pin the S2 runner's BASE_SHA, S and PIN for each fire, hash and record it, use bounded isolated legs and record uptime. New leg names are specifications. Run `named-s2a8` with all eight families and `named-s2bN` cumulatively as above. Demonstrate missing TestOnboardingSchema on base with TestOnboardingProof positive. Also run `v4-parity` (18 TestOperator* in approval plus TestApprovalLawSketchRows and TestApprovalValidationSketchRows), `v4-parity-store` (V16's ten plus TestOperatorOperationIDLaw, with TestOperatorPrune and TestOperatorTerminalExclusion from S2b5), `context-roots approval store lawratchet semantic-share fmt vet vet-linux compile pure-approval no-mint-judge no-exec-site no-onboarding-caller` each time. Compile means test compilation across ./... . Preserve E4 import checks including context and math/rand/v2. No onboarding calls into mint or operator proof judges. Require a real control hit and an injected violation per static instrument (V31, V33). In scan-only copies add `"os"` to approval imports, `authority.JudgeAssertion()` to the store freeze path and `exec.Command("probe")` to a production store body, one per run. Require the precise offending path from the instrument before any build. Never execute these edits. At S2b2/4 add verify_ail, verifygate and TestProfilePreviewLaws. At S2b3 add ripple, authority, daemon, cmdworldd and older-reader. The ripple leg calls onboarding_gate once per S2b3 witness in its named package. At S2b7/8 add `go test -race -count=1 -run '^TestOnboarding' ./host/store` and check every due name. Before landing run the union plus broker-guard, boundary, `./scripts/verify_ail.sh`, `go build ./...`, `go test -count=1 ./host/verifygate`, `go test -timeout 1450s ./...` (all). Run broker-guard as `onboarding_gate TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential ./host/broker`. Compare any red alone on clean base and candidate, including row 289's TestMissionConfigDefaultFlowIntegration (E17). Record failures, never waive them. A blocked socket or lock is UNINFORMATIVE UNDER SANDBOX. Consult the parent run contract at lines 576–592 for the historical flake list. Never edit unrelated files to clear a gate.

**No production caller.** Scan actual clean candidate files including new ones, excluding tests. Require the RequestOperatorAction call in host/daemon/surface_operator.go as control (V18). For RequestOnboardingDraft, ReadOnboardingAction and FreezeOnboardingDraft require exactly their declarations once due, zero other occurrences in production Go, including method values. Require no new route literal, no raw sibling SQL outside store, and the changed production file allowlist above. Inject `var _ = (*store.Credentials).RequestOnboardingDraft` in surface_operator.go after S2b7 and demand rejection. Earlier use the same sentinel text in a scan-only copy. The scan is an instrument check. The independent evidence is a clean-tree production diff review and a successful `go build ./host/daemon ./cmd/ailang-worldd` with only the onboarding method declarations renamed to private probe names in a disposable copy, plus a compile failure naming the injected use. Run the build pair once an API exists (use ReadOnboardingAction for S2b6). Retain the accounting helper and migration. S2d owns routes.

## Collision surface

V19–20 and V23 show recent store churn in journal reads, S2a's drift test, #912 and row 291's schema work. Check all 12 fixture sites, operator_actions.go, credentials.go, QUICKSTART, the sketch, verify script, inventory and approval test against open PRs and active slots before routing. Treat another migration as blocking until rebased and renumbered throughout (including tests and rollback note). Row 303 touches the adjacent allowance proof domain, 305/307 profile and approval hygiene, 273 the shared docs, later S2c–e the queue/API. These are watch items. V24 found three older worktrees touching QUICKSTART and no other hit on the 31 paths in 41 peer worktrees. V25 could not verify live PRs or remote freshness. Refresh both checks at routing.

## Premises found false

* V2/V11/V21/V29 supersede design V22, the old run contract and S2's stale charter diagnosis. Use final v1.0.0. E15 already recorded the change.
* V9–10 show 200 bound laws when wildcard rows expand. S2's 118 is unsuitable as this base's gate. V27 reproduces 118 only as 117 distinct explicit names plus the literal star. E1's 63 and the original 53 Leg 2j names are superseded by E7's 66.
* V12 locates onboarding.ail under design_docs/sketches. S2a already added a store drift test, so S2b is the first production store work in this series. The 12 sites and pin line are accurate (V13).
* V4's comments about only v1/current and the old SQL comment about foreign keys disagree with enforceSchema and connection setup. Retain intermediate versions and drop children first.
* E17's two code blocks occupy 11 lines (T1). The S2 JSON (V29) predates the tail split. Use the amended plan for carry-over.

## Verification log

Commands run at this base, outputs excerpted. For path variables use `d=design_docs/planned; f=$d/w-ui-profile-propose-and-presets; s=$f-s2-sprint-plan.md; j=$d/sprint_w-ui-profile-propose-and-presets-s2.json; q=$d/sprint_w-ui-profile-propose-and-presets-s2b.json`. Go and pin commands used the run environment above, initially with `TMPDIR="$(mktemp -d "$PWD/.s2b.XXXXXXXX")"` through V33 and T7. V34 and T8–9 explain and test the final location. V numbers distinguish observations from future obligations.

| ID | Command | Observed |
|---|---|---|
| V1 | `git rev-parse HEAD origin/dev; git log -1 --oneline 4de0cf41` | Both 648ea7447283da5303c371346a6901369f7fd10c. 4de0cf41 Merge pull request #1016 … world-iter537-row269-s2a-tail. |
| V2 | `sed -n '1223,1230p;1253,1274p' design_docs/planned/w-ui-profile-propose-and-presets-s2-sprint-plan.md; grep -nE '^## (2\|4\|5\|6)\|^### 2.2' design_docs/planned/w-ui-profile-propose-and-presets.md` | E17 iteration 537, 221 (199/22), G1/G2 and two blocks copied above. Design headings include §2.2 sibling, §2.2.2 migration and §§4–6. |
| V3 | `for c in 7281c090 1e088583 a8fa50de 357c1940; do git show --stat $c \| tail -1; done` | 19 files +207/−34, 4 +497, 8 +826/−14, 28 +2299/−30 (#912). |
| V4 | `nl -ba host/store/credentials.go \| sed -n '49,69p;94,121p;229,255p;347,377p;396,420p;426,499p'; sed -n '75p' host/store/credentials_schema.sql` | 49–50 narrowChildrenSQL, 61 version 13, 65 floor 9, 69 export. 94–121 switch, 96–97 v13 15 entries. 235 existing file, 242–250 upgrade. 349 comment v1/current. 360/368 FK on vs SQL :75. 366 one connection. 396 inclusive known, 404 exact tables, 406 upgrade mode. 417–418 newer refusal. 433,436,439,442,445,448,451,454,457,460,463,466 test <2 through <13, 468 end. 474 stamp, 490 concatenation through narrowChildrenSQL, 494 stamp. |
| V5 | `nl -ba host/store/operator_actions.go \| sed -n '39,50p;133,219p'; git grep -n 'INSERT INTO operator_actions' -- 'host/store/*.go' ':!*test.go'` | Operation grammar validator, deadline and v10 floor. Request checks c.lock.dbPath, begins transaction, expires then looks up operation and review before insert. 199–207 active episode/ID, requested + confirmed, pending >= 16. Single insert hit :209. Expiry <= now. |
| V6 | `sed -n '1,32p;47,56p' host/store/operator_schema.sql; nl -ba host/store/operator_cas.go \| sed -n '60,109p;138,161p'` | start/finish, owner and terminal CHECKs, partial operator_active_episode and operation ledger. CAS replays matching artifact, binds proof, usePasskey :100 before confirmed UPDATE, claim checks runner generation and owner. |
| V7 | `sed -n '15,36p' host/store/operator_actions_test.go; sed -n '12,88p' host/store/operator_schema_test.go; sed -n '250,258p' host/store/store.go` | operatorRequest uses oa-%032x and %032x, times 1000/1600. operatorSchema reads sqlite_schema. TestOperatorSchema10 probes v9, collision rollback, repeat, parity and preserved credential. requireDeadline rejects nil and missing deadline. |
| V8 | `grep -nE 'operatorActionIDPattern\|MaxOnboardingActionBytes\|OnboardingActionLifetime\|uint64\|cleanAbs\(a.Store\|DestinationID.Ino\|a.Validate\(' host/approval/{operator_action,onboarding_action}.go; sed -n '80p;119p' host/approval/onboarding_signed.go` | operator_action.go:46 ^oa-[0-9a-f]{32}$ and :133. onboarding_action.go:51 128 << 10, :57 10 minutes, :74–75 uint64, :213 same matcher, :231 clean store, :249 nonzero inode, :340 Validate. signed :80 onboardingProof with false and :119 bytes.Clone. |
| V9 | `jq '[(.bindings\|length),(.sources\|length),(.ratchet.exempt\|length),(.ratchet.scope\|length),.bindings[-1]]' design_docs/semantic-laws.json; bash scripts/semantic_share.sh --check && bash scripts/semantic_share.sh \| head -9` | 29, 22, 101, 13. Last binding onboardingActionRefusal → TestOnboardingDerivationLaws in onboarding_derive_drift_test.go, go host/approval/onboarding_law.go. Script bound_laws 200, go_only_groups 0, unbound_laws 0. |
| V10 | `sed -n '86,112p' scripts/semantic_share.sh; sed -n '81,101p;143,163p' host/lawratchet/lawratchet.go; grep -n 'func TestLawRatchetHoldsAtHEAD' host/lawratchet/*test.go` | Star expands laws with rows, bound keyed by source/name, how permits non-Go replay. Scope glob excludes tests, pointer receiver skipped. TestLawRatchetHoldsAtHEAD present. |
| V11 | `grep -nE 'onboarding\|^EXACT_' scripts/verify_ail.sh; sed -n '182,232p' scripts/verify_ail.sh \| awk '/\.ail$/{n++}/sketches.*ail$/{s++}END{print n,s}'; sed -n '96p;221p;231p;335p' host/verifygate/module_manifest_gate_test.go` | 352 three identities, 832 rows 5/20/41, exact 16/42/1195. 44 18. Verifygate 96 files 46/44, 221 marker 16/16 across 44, 231 count 46, 335 count 44. |
| V12 | `git ls-files \| grep onboarding; sed -n '26,40p;69,79p' host/store/onboarding_derive_drift_test.go; grep -n 'sketchtest.Pick' cmd/ailang-worldd/profile_preview_test.go; grep -nE '^func (Load\|Pick\|Replay)' host/sketchtest/sketchtest.go` | Only onboarding.ail hit design_docs/sketches/onboarding.ail. Store hit onboarding_derive_drift_test.go only. Approval and daemon hits positive. Store picks onboardingActionRefusal with floor 41 and golden b224ba3a…, preview picks its two laws. Load/Pick/Replay at 39/89/107. |
| V13 | `git grep -nE 'version != 13\|DROP TABLE IF EXISTS narrow_children' -- '*_test.go' \| cut -d: -f1-2; sed -n '121,122p' host/store/credentials_test.go` | 12 narrow_children sites in the 11 files at the exact lines in S2b3. credentials_test.go:121 version != 13 and :122 want 13. |
| V14 | `git grep -nE '^func Test\|^func [a-z]\|DROP TABLE IF EXISTS narrow_children' -- $(git grep -l 'DROP TABLE IF EXISTS narrow_children' -- '*_test.go') \| awk '/:func /{s=$0} /DROP TABLE IF EXISTS narrow_children/{print s}'; git grep -nE 'approverStoreV4\(t\)\|DROP TABLE verb_requests' -- host/authority/judge_test.go host/daemon/surface_approve_{post,read}_test.go cmd/ailang-worldd/approver*test.go \| cut -c1-80` | Enclosing functions in S2b3 order, including twice TestApproveAwaitNeedsSchema7AndItsRequest and helpers approverStoreV4, jgExec, setVersion. Helper callers include approver_enroll_test.go:244, judge_test.go:180 and surface_approve_read_test.go:66. |
| V15 | `go test -count=1 -timeout 280s -v -run '^Test(OnboardingProof\|OnboardingDerivationLaws\|ProductionContextRoots\|CredentialsSchemaMatchesCanonicalDDL\|OperatorSchema10\|OperatorActionLifecycleLaw)$' ./host/approval ./host/store; go test -count=1 ./host/lawratchet; grep -n 'host/store/.*Background' host/store/context_roots_test.go` | Proof and all eight families PASS, 41 sketch rows PASS, both schema tests and operator lifecycle PASS. Context roots PASS 70/0/7, 67 names, 491 files. Store pins at 131–133. lawratchet ok. |
| V16 | `go test -count=1 -timeout 280s -v -run '^Test(Operator.*\|ApprovalLawSketchRows\|ApprovalValidationSketchRows)$' ./host/approval \| grep -c '^--- PASS:'; go test -count=1 -timeout 280s -v -run '^TestOperator(AdmissionBoundaries\|DuplicateTap\|Reconnect\|Schema10Constraints\|ClaimBeforeExpiry\|ClaimRace\|CancelConfirmed\|Schema10\|ActionLifecycleLaw\|DerivationLaws)$' ./host/store \| grep -E '^--- \|^ok\|^FAIL'; go test -count=1 -timeout 280s -v -run '^Test(OperatorOperationIDLaw\|OnboardingSchema\|NoNewDeadlineFreeStoreReads)$' ./host/store \| grep -E '^--- PASS:\|^ok'; go test -count=1 -timeout 280s -v -run '^TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential$' ./host/broker \| grep -E 're-derived N\|^(--- \|ok\|FAIL)\|denied\|permitted'` | 20 approval passes and ten named store passes, OperationIDLaw and NoNewDeadlineFreeStoreReads PASS. OnboardingSchema absent with these positives. Broker 17 sites/15 files then tcp6 [::1]:0 bind operation not permitted — **UNINFORMATIVE UNDER SANDBOX**. |
| V17 | `grep -nE 'ailang-verify\|releases/latest\|verify_ail\|verify_go\|semantic_share\|lawratchet\|^  go-' .github/workflows/ci.yml; sed -n '69,79p' .github/workflows/ci.yml` | 18/43 latest, 69–79 separate v1.0.0, 115 verify_ail. 117 go-verify, 312 verify_go, 402/406 semantic scripts, 410 ratchet, 467/557 race, 560 real binary. |
| V18 | `git grep -nE '(RequestOnboardingDraft\|FreezeOnboardingDraft\|ReadOnboardingAction\|RequestOperatorAction)' -- 'host/daemon/*.go' 'cmd/*.go' ':!*test.go'` | Only surface_operator.go:297 wr.RequestOperatorAction. Zero proposed selectors in this search. |
| V19 | `git log --oneline -20 -- host/store; git log -4 --oneline -- scripts/verify_ail.sh design_docs/semantic-laws.json docs/QUICKSTART.md` | a7cdaa7d and 65278580 journal reads, b0f8a888 through 04072662 S2a, 357c1940 narrow, aa353b74 reservations, caa5d698 operator. Shared files include 412a7a01, c400667b, 08b31665 and b39bada7. |
| V20 | `grep -nE '^(269\|273\|303\|305\|307\|309)\.' design_docs/world-mission.md \| cut -c1-190; sed -n '25,33p' docs/QUICKSTART.md` | 6463 row 269 split, 6467 row 273 Phase 3, 6505/6507/6509 hygiene, 6512 row 309 resolved. QUICKSTART :25–33 install/upgrade. |
| V21 | `"$PIN" version; "$PIN" prompt \| wc -l; grep -n v1.0.0 CLAUDE.md; sed -n '28,29p;35p' pins/ailang-releases.json; go version; go env GOCACHE; (cd design_docs && "$PIN" ai-check sketches/onboarding.ail \| jq '[.check.passed,.verify.verified,.verify.errors,.verify.results[].function]'; "$PIN" test --format json sketches/onboarding.ail \| jq '[.failed_tests,([.tests[]\|select(.status=="pass")]\|length)]')` | AILANG v1.0.0 commit 32083c8, prompt 3022 lines read before planning the sketch. CLAUDE :25 and pins :28–35 final. Go 1.26.6 darwin/arm64 inherited .cache/ailang-mission-go. ai-check true, verified 3, errors 0, previewSizeOk, goPreviewRefusal, onboardingActionRefusal. test failed 0, pass 66. |
| V22 | `go test -count=1 -v -run '^TestLawRatchetHoldsAtHEAD$' ./host/lawratchet` plus G vet, Linux vet and compile commands above | 67 policy files, 101 exemptions, 0 problems, PASS. Both vet rc 0, compile rc 0 with all four packages ok |
| V23 | `git log --oneline -6 -- host/store/credentials.go host/store/operator_actions.go` and `git log --oneline -5 -- docs/QUICKSTART.md` | 357c1940, aa353b74, c523eff5 row 273, e34d5dbe V4, a8fa50de, e27c93ef. Docs 08b31665, 36cedb0e, a98f1800, 6c182904, 13d77813 |
| V24 | Local scan below, `git worktree list --porcelain` | 42 total. Control finds semantic-laws.json and onboarding_signed_test.go. 31 unique files, 41 peers inspected. Only docs/QUICKSTART.md in .eval-world-iter362-row256-r1, .exec-world-iter362-row256 and .probe-world-iter362-quorum |
| V25 | GitHub search_issues for `repo:sunholo-data/ailang-world is:pr is:open` and control `repo:sunholo-data/ailang-world is:pr 1016` | Both return “This app connection requires reauthentication.” Local #1016 control V1. Open PRs unknown |
| V26 | `sed -n '119,137p' host/approval/onboarding_action.go`, `sed -n '29,67p;215,266p' host/store/operatoraction_drift_test.go`, `cat host/store/operatorid_drift_test.go` | Canonical encoder disables HTML and trims terminal LF, no Validate call. Operator lifecycle reads CHECKs and function body literals, operationIdOk replay floor 7 |
| V27 | `jq '[(.bindings\|length),([.bindings[]\|select(.laws=="*")]\|length),([.bindings[]\|select(.laws!="*")\|.laws[]]\|unique\|length),([.bindings[]\|.laws\|if type=="array" then .[] else . end]\|unique\|length)]' design_docs/semantic-laws.json` | 29 bindings, 6 wildcard bindings, 117 explicit distinct names, 118 counting star as one name. Use V9 for expanded coverage |
| V28 | `git grep -nE 'func Test\|PRAGMA user_version\|credentialsSchemaVersion' -- host/store/narrow_test.go`, `sed -n '139,177p' host/store/verb_requests_test.go`, `go test -count=1 -timeout 280s -v -run '^Test(CredentialsNewerThanTenIsRefused\|CredentialsSchema9VerbRequests\|NarrowChildrenUpgradeFromV12\|OperatorSchema10\|CredentialsMethodsRequireADeadline\|OperatorEpisodeOwnerReadSchema)$' ./host/store \| grep -E '^--- \|^ok\|FAIL'` | narrow :189/:193/:227 v12 fixture, derived target. verb :155–177 dynamic version+1 and exact newer refusal across writable, read-only and upgrade. Six named PASS |
| V29 | `sed -n '364,366p;371p;416p;428p;524p' "$f.md"; sed -n '520,522p;551,556p;902p;1097p' "$s"; jq '[.iteration,.milestones[-1].id,.controller_amendments[-1].id]' "$j"` and `git grep -nE 'operatorOperationID =\|func operatorChangedOne\|func TestOperatorOperationIDLaw' -- host/store/operator*.go` | r2 S2 gates O02–04 and O12, rc.5. Parent plan 53 names, 118, rc.5 then E7 66 and E15 v1.0.0. JSON 528, S2a8, E6. operator_actions.go:38 exact 32 lower hex, operator_cas.go:168 changed-one helper, operatorid_drift_test.go:13 |
| V30 | `grep -nE 'func OnboardingActionRefusal\|IdentityCurrent\|ConflictFree\|OnboardingProfilePropose\|OnboardingPresetCreate' host/approval/onboarding_law.go; git grep -nE 'TestProductionContextRoots\|DeepEqual\(got, contextRootPins\)' host/store/context_roots_test.go` | :21–22 two kinds, :27 function, :36 identity then conflict. Roots :154 test and :251 exact DeepEqual |
| V31 | `git grep -nE 'usePasskey\(\|JudgeAssertion\(\|exec.CommandContext\(\|"os"' -- host/store/operator_cas.go host/daemon/surface_allowances.go host/broker/exec_long.go host/store/credentials_migrate.go; git grep -nE 'exec\.Command(Context)?\(\|"os/exec"' -- 'host/broker/*.go' ':!*test.go' \| head -10` | operator CAS :100 usePasskey, surface_allowances.go:453 JudgeAssertion, credentials_migrate.go:31 os, exec_long.go:589 exec.Command |
| V32 | `files=($(jq -r '.milestones[].changed_files[]' "$q" \| sort -u \| grep '\.go$' \| while read f; do [ ! -f "$f" ] \|\| echo "$f"; done)); echo "tracked Go ${#files[@]}"; gofmt -l "${files[@]}"; echo rc=$?; printf 'package x\nvar  n=1\n' \| gofmt -l` | 15 existing Go files, clean rc 0. Deliberately unformatted control prints <standard input> |
| V33 | Production scan below, including injected method value in memory | Base 491 files, one V4 positive, zero sibling calls/routes, one injected hit. S2b1 archive 492, 1, 0, 1 |
| V34 | `sed -n '258,311p' host/store/context_roots_test.go`, then `go test -count=1 -timeout 280s -v -run '^TestProduction(GoSurface\|ContextRoots)$' ./host/store` in the planning tree with the preserved trial, and in a new pristine extract using `mkdir -p .plan-trial/.snap/base && git archive HEAD \| tar -x -C .plan-trial/.snap/base` and the final run environment | Surface walks all non-test Go files apart from .git, vendor and .snap directories. Planning tree with archive and first TMPDIR gives roots PASS, surface FAIL, 499 outside including .plan-trial/cmd/ailang-worldd/allowance.go. Pristine base both PASS, 491 production and 6 allowed. See T8 |
| V35 | `git grep -nE 'func TestOperator.*\(' -- 'host/approval/*_test.go' \| wc -l; git grep -nE 'func Test(ApprovalLawSketchRows\|ApprovalValidationSketchRows)\(' -- 'host/approval/*_test.go'`, `sed -n '552,592p' "$s"`, `sed -n '817,846p' scripts/verify_ail.sh` | 18 + two named at :152/:395. Parent executor env, controller legs and flake list. Leg 2j forms law_test_1 through law_test_n and checks pass set, unexpected names, length and failed_tests |
| V36 | `sed -n '89,118p;205,267p;332,349p' host/approval/onboarding_action.go; git grep -nE 'func OpenCredentialsReadOnly\|ErrOnboardingDecode' -- host/store/credentials.go host/approval/onboarding_action.go`, `sed -n '30,110p' host/sketchtest/sketchtest.go` | Artifact, DestinationID, Target and kind suffix rules. Strict comparison before Validate, ErrOnboardingDecode :60, signature digest helper. OpenCredentialsReadOnly :290. Parse looks for exported functions and newline tests lists, splits pairs and tuple arguments |
| V37 | `sed -n '86,111p;165,189p' "$f.md"; sed -n '736,751p' "$s"; sed -n '1,30p' host/store/credentials_schema.sql; sed -n '93,101p;413,433p;461,482p' host/store/credentials.go` | r2 operation retry, destination key, caps and rollback. Parent estimate 1230 and B9. session_credentials has episode_id. Upgrade transaction begins :427, statement loop :469, stamp :474 and commit :477 |
| V38 | `sed -n '220,251p' host/store/operator_actions.go; sed -n '187,237p' host/store/operator_actions_test.go`, then `go test -count=1 -timeout 280s -v -run '^TestOperator(Prune\|TerminalExclusion)$' ./host/store` in the T8 pristine base and trial | Prune clears presentation and proof after 30 days, retains action and operation IDs, test replays the old link and accepts a fresh operation. Both named PASS in both trees |
| V39 | `jq -r '.milestones[2].modified_existing_tests[]' "$q" \| while read name; do git grep -n "^func $name(" -- 'host/store/*_test.go' 'cmd/ailang-worldd/*_test.go' 'host/authority/*_test.go' 'host/daemon/*_test.go'; done` | 15 unique declarations. Credentials :82, eleven cmd tests at :141/24/88/163/42/100/165/33/352/230/282, authority :172, daemon :27/78. See S2b3 for names |

V24 reproduction in zsh, with `q=design_docs/planned/sprint_w-ui-profile-propose-and-presets-s2b.json`. An early query omitting the final array expansion missed its positive control and was discarded.

```sh
files=($(jq -r '.milestones[].changed_files[]' "$q" | sort -u))
echo "files=${#files[@]}"
git diff --name-only 412a7a01^ 412a7a01 -- "${files[@]}"
git worktree list --porcelain | sed -n 's/^worktree //p' | while IFS= read -r wt; do
  [ "$wt" = "$PWD" ] && continue
  echo inspected
  hits=$(git -C "$wt" diff --name-only 648ea744...HEAD -- "${files[@]}" && git -C "$wt" diff --name-only HEAD -- "${files[@]}" && git -C "$wt" ls-files --others --exclude-standard -- "${files[@]}") || { echo "unchecked $wt"; continue; }
  [ -z "$hits" ] || printf '%s %s\n' "$wt" "$hits"
done | awk '/^inspected$/{n++;next} {print} END{print "inspected",n}'
```

V33 baseline and S2b1 scan. For later checkpoints subtract the expected declarations and apply the full production gate above.

```sh
python3 - <<'PY'
from pathlib import Path
import re
for root in [Path('.'),Path('.plan-trial')]:
    paths=[p for d in ['host','cmd'] for p in (root/d).rglob('*.go') if not p.name.endswith('_test.go')]
    text='\n'.join(p.read_text() for p in paths)
    pos=text.count('.RequestOperatorAction(')
    rx=r'\b(?:RequestOnboardingDraft|ReadOnboardingAction|FreezeOnboardingDraft)\b|/surface/onboarding-actions'
    print(root,len(paths),pos,len(re.findall(rx,text)),len(re.findall(rx,text+'\nvar _ = (*store.Credentials).RequestOnboardingDraft')))
    assert pos and not re.search(rx,text) and re.search(rx,text+'\nvar _ = (*store.Credentials).RequestOnboardingDraft')
PY
```

## S2b1 scratch measurement

After both complete drafts, I ran `mkdir -p .plan-trial && git archive HEAD | tar -x -C .plan-trial`. I implemented only S2b1 there. All evidence paths below are relative to that extract. Treat the trial as a reference, never a source of approval. The first estimate was 176. Adding D10–D14 within the test budget gave **162 measured**, with no re-cut. I used the new estimate and increased the later allowances for the two queue contracts and CAS tests by 40 in total. S2b2–8 remain estimates. Budget risk is highest in the matrix fixture and freeze race coverage. If a green split still exceeds the sprint cap, defer the whole freeze API and its CAS-specific rows to a separately budgeted S2b′ before S2c. Keep the actual writer census for insertion and expiry in S2b.

| T1 · file | + | − |
|---|---:|---:|
| host/approval/onboarding_signed_test.go | 11 | 0 |
| host/store/onboarding_schema.go | 8 | 0 |
| host/store/onboarding_schema.sql | 64 | 0 |
| host/store/onboarding_schema_test.go | 79 | 0 |
| **Total** | **162** | **0** |

| ID | Command in .plan-trial under the run environment | Observed |
|---|---|---|
| T1 | `git ls-files --full-name -- :/host/store/onboarding_schema.go :/host/store/onboarding_schema.sql :/host/store/onboarding_schema_test.go :/host/approval/onboarding_signed_test.go` then `git show HEAD:host/approval/onboarding_signed_test.go > .evidence/pristine/host/approval/onboarding_signed_test.go` and `git diff --no-index --numstat "$orig" "$f"` per file | Only approval test tracked at base. orig is that pristine file there, /dev/null for each of the other three. Counts above. Same diffs without --numstat saved in .evidence/S2b1.patch |
| T2 | `python3 .evidence/mutants.py \| tee .evidence/mutants.log` with pipefail. Driver runs `go test -count=1 -timeout 280s -v -run '^TestOnboardingProof/recheck$' ./host/approval`, analogous confirm, and `go test -count=1 -timeout 280s -v -run '^TestOnboardingSchema$' ./host/store` | G1 and G2 each survived the original full proof test on this base, rc 0. With E17 both die. Each control green, red rc 1 on its own message, restored SHA and lines equal, rerun PASS. Table below |
| T3 | `awk '/\.control 0/{c++} /\.red 1/{r++} /\.restore 0/{s++} END{print c,r,s}' .evidence/mutants.log` and `shasum -a 256 .evidence/{mutants.py,mutants.log,S2b1.patch}` | 19 19 19. Driver b551e68f…, log 8f9cf86c…, patch 0b78cf76… (full driver and patch hashes in JSON) |
| T4 | `go test -count=1 -timeout 280s -json -run '^Test(OnboardingSchema\|OnboardingProof\|OnboardingDerivationLaws\|ProductionContextRoots\|NoNewDeadlineFreeStoreReads)$' ./host/approval ./host/store` saved via tee to .evidence/named.jsonl. Also `go test -count=1 -timeout 280s -v -run '^Test(OnboardingSchema\|OnboardingProof\|OnboardingDerivationLaws\|ProductionContextRoots)$' ./host/approval ./host/store` | Five named PASS plus all eight proof families. Context 70/0/7, 67 names, 492 files. Drift 41. SQLite file worked |
| T5 | G vet, Linux vet, test-compile, lawratchet and `gofmt -l` on each changed Go file. V16 approval and store filters with -json, adding OperationIDLaw to the ten and counting only top-level pass events | Both vets ok. Four packages compiled. Lawratchet ok. Three fmt rc 0, no names. 20 and 11 top-level passes |
| T6 | `bash scripts/semantic_share.sh --check; echo $?` at base and trial. `bash scripts/semantic_share.sh` in trial. `git ls-files \| wc -l; git -C .. ls-files \| wc -l` there and `sed -n '39,45p;180,210p' scripts/semantic_share.sh` | --check rc 0 both. **Finding** · full report in nested archive raises ZeroDivisionError. Tracked census 0 vs parent 8023. Report computes line shares after --check exits. Base full report works (V9). Do not count the archive as tracked coverage |
| T7 | `shasum -a 256 design_docs/sketches/onboarding.ail ../design_docs/sketches/onboarding.ail`, then from design_docs `"$PIN" ai-check sketches/onboarding.ail`, `"$PIN" verify sketches/onboarding.ail`, `"$PIN" test --format json sketches/onboarding.ail` | Both 2d7ec04e… . Check true, verified all three V21 names, errors/inconclusive/skipped/counterexample 0. Z3 4.16.0, 3/3, tests 66 pass, 0 fail. No changed sketch in S2b1 |
| T8 | V34 two named tests inside .plan-trial under both TMPDIR choices. `git diff --no-index --numstat .snap/base/host host; git diff --no-index --stat .snap/base/cmd cmd; echo "cmd rc $?"` | Initial roots PASS, surface FAIL on .s2b.YQMnHT3V/go-build1519767548/b001/_testmain.go. With .snap runtime both PASS, 492 production and 6 allowed. Independent numstat 11/8/64/79 additions only, cmd rc 0 |
| T9 | `go test -count=1 -timeout 280s -json -run '^Test(ProductionGoSurface\|ProductionContextRoots\|NoNewDeadlineFreeStoreReads\|CredentialsSchemaMatchesCanonicalDDL\|OperatorSchema10\|OnboardingProof\|OnboardingDerivationLaws\|OnboardingSchema)$' ./host/approval ./host/store \| tee .evidence/final-named.jsonl \| jq -r 'select(.Action=="pass" and .Test!=null)\|.Test'` | Final run environment. All eight top-level names and eight proof families printed, rc 0 |

**T2 diagnostic excerpts.** For each row the driver requires the named test failure and the literal marker shown. G1 and G2 also require the failing family. Logs are `.evidence/<id>.{control,red,restore}.log`.

| ID | Firing line and observation |
|---|---|
| G1 | signed test :382 recheck approver enrolled after now, returned proof |
| G2 | signed test :252 both profile-propose and preset-create proof aliases the input credential ID |
| D1, D2, D3 | schema test :38 activation, :39 expiry, :40 proof each got nil instead of CHECK |
| D4, D9 | :42 active, :45 operation got nil instead of UNIQUE |
| D5, D6, D7 | :59 oversize and :60 text got nil instead of CHECK, :63 rewrite got nil instead of frozen onboarding review |
| D8 | :73 orphan got nil instead of FOREIGN KEY |
| D10, D11, D12 | :47 retry bytes, :58 envelope, :76 held each got nil instead of trigger, CHECK, UNIQUE respectively |
| D13a, b, c, d | :53 store, :53 device, :37 inode, :53 basename each unexpectedly failed UNIQUE |
| D14 | :77 phase got nil instead of CHECK |

No complete verify_ail, whole-repository build/test, production route, installed service or migration trial is claimed. Those controller gates remain mandatory.

## Judge r1 and amendment E1 (controller, iteration 538)

Judge Agent `sonnet` (cross-vendor; own slot at `cbdb2ce2`): **r1 PASS 87, 0 blocking** (fidelity 22, gates 19,
mutation 22, size 11, safety 13). It re-derived every codebase claim it sampled (schema 13, the 12 downgrade sites in
11 files, bindings 29 / sources 22 / exemptions 101 / scope 13, bound laws 200, Leg 2j 66, roots 70/0/7 over 491
files) and re-ran 13 of S2b1's 19 trial mutants in a copy (G1, G2, D1–D4, D7, D8, D10–D14 incl. D12, D13c): each was
green at control, red on its own row, green on restore. The controller measured S2b1 at 162 (162/0) and ran
`TestOnboardingSchema` and `TestOnboardingProof` outside the sandbox: both pass.

**E1 (binds the named checkpoints; no line budget change except (a)).**
- (a) **S2b8 F6.** The +25 for F6 in `onboarding_transition_drift_test.go` is under-budgeted: a `go/parser` walk
  with package-level constants, SQL-literal normalisation and an exact writer set is nearer 60–90. Budget F6 at ≈70 and
  S2b8 at ≈260. That is over the 250 cap, so **plan S2b8 as two runs from the start**: S2b8a the freeze CAS with F1–F5
  (≈190), S2b8b F6 (≈70). Sprint total ≈1,393 of 1,400.
- (b) **S2b3 M4.** The failed-Exec branch at `credentials.go:470–471` returns
  `fmt.Errorf("store: upgrade credentials %q: %w", display, err)`. The mutant keeps that wrapping:
  `_ = tx.Commit(); return fmt.Errorf("store: upgrade credentials %q: %w", display, err)`.
- (c) **S2b2 L2.** The pair test checks duplicates BEFORE Cartesian coverage, so L2's diagnostic names the duplicate
  pair rather than the missing one. Pin that order.
- (d) **No-production-caller sentinel.** The `var _ = (*store.Credentials).RequestOnboardingDraft` injection into
  `host/daemon/surface_operator.go` runs only in a disposable copy, never in the tracked tree.
- (e) **S2b8 scope.** The freeze CAS is a deliberate extension of the S2 outline's S2b list (it names no freeze); it is
  taken from the design's "runner freezes the review once" and carries no S2c–S2e scope (no confirmation CAS,
  passkey counter, claim, judge, route or file effect).
- (f) **Leg names are specifications.** `named-s2bN`, `v4-parity-store`, `no-onboarding-caller`, `older-reader` and
  `ripple` do not exist yet. The controller adds them to the S2 runner (`outside-s2.sh`) before S2b1's run.

Ruled out: the judge read `7281c090` as 207 against the S2 plan's 241; `git show --numstat` gives 207 added + 34
deleted = 241 changed lines, so the S2 plan's figure is right in its own unit.

## S2b1 result, judge r2 and amendment E2 (controller, iteration 540)

**S2b1 landed at 225 of 225/250** (+225/−0 over four files: `onboarding_schema.sql` +68, `onboarding_schema.go` +8,
`onboarding_schema_test.go` +138, `host/approval/onboarding_signed_test.go` +11). The executor was codex
`gpt-6.2-sol` in two rounds on iteration 539, whose fire was killed by a machine reboot before judge r2. Iteration 540
rebased both commits unchanged onto `55aa026c` (`git patch-id --stable` identical) and ran r2.

- **Judge r1** (iteration 539, Agent `sonnet`): PASS 79, 0 blocking. F1: most DDL clauses were unwitnessed, with 72
  of 85 diff-derived SQL mutants surviving. F2: substring error matching. F3: the report cited a probe not in the tree.
  Round 2 added 53 witness lines.
- **Judge r2** (iteration 540, Agent `sonnet`, own slot at `e025caf3`): **PASS 87, 0 blocking** (fidelity 24, gates
  20, mutation 18, size 11, safety 14). F1 is partly closed: 65 of 85 mutants are killed, 19 survive and 1 is a no-op.
  Of the survivors, `dev-typeof`, `ino-typeof` and `pend-idx` are equivalent (the judge re-probed SQLite affinity and
  BLOB handling itself). F2 is partly closed: in 11 of 11 spot-checks the row named for the clause failed first. F3
  is closed. The six plan D-mutants it re-ran (D2, D4, D7, D10, D12, D14) are each killed on their own row.
- **Controller reproduction** (disposable copy of `e025caf3`): `gen` and `eff-phase` survive (rc 0), `dev-leadzero`
  is killed at `onboarding_schema_test.go:95`, and the restored control is green.

**E2 (binds S2b3).**
- (a) **Witness the 16 surviving non-equivalent DDL clauses at S2b3**, before migration 14 makes the DDL reachable,
  in one table-driven block of about 16 lines in `onboarding_schema_test.go`:
  - action: `input-typeof`, `input-max`, `input-min`, `idigest`, `gen`, `state-add`, `opid-notnull`, `env-typeof`,
    `env-max2`, `digest-len`, `chal-len`, `art-min`;
  - effects: `eff-id-len`, `eff-phase`, `eff-dig`, `eff-pk`.

  Each row carries a column-specific marker, not a bare `CHECK constraint failed`. The mutant names are those of
  `world-iter539/exec-scratch/schema-mutants.sh`. S2b3's acceptance re-runs that sweep and requires those 16 killed.
  The no-op `eff-fk-state` gets a substitution that changes the bytes.
- (b) **Tighten the bare markers** on D2, D3, D5, D6, D11 and D14 when S2b3 touches the file. The judge's
  `want` → `"constraint"` weakening of the helper survives (F2 residual), so only per-row markers make a row specific.
- (c) **Budget.** S2b3 goes from 145 to ≈161. The sprint projection becomes 1,393 − 162 + 225 + 16 = **≈1,472 of
  1,400**. By the over-cap rule the sprint re-splits when the cumulative would pass 1,400. On these estimates that is
  at S2b8a (cumulative ≈1,212 after S2b7), so S2b8a/S2b8b become a sub-sprint S2b′, as S2a′ was. The fire that
  reaches S2b8 decides that against the measured cumulative, not this forecast.

Ruled out: the 19-survivor count and the D-row table in the executor's round-2 report. The judge reproduced both.

## S2b2 result, judge r1 and amendment E3 (controller, iteration 541)

**S2b2 landed at 236 of 250** (+232/−4 over five files: `onboarding.ail` +69, `onboarding_schema.sql` +13,
`onboarding_transition_drift_test.go` +145, `semantic-laws.json` +2/−1, `verify_ail.sh` +3/−3). Executor codex
`gpt-6.2-sol`, one run, `STATUS: DONE`, 13/13 of its mutants killed (L1–L8 with L3 and L5 in two parts, plus three SQL
mutants). The run passed the 225 stop point with every witness present and stayed under the cap, so no split was needed.
The test file carries the overshoot (+145 against +86).

- **Judge r1** (Agent `sonnet`, own slot at `7736a0ae`): **PASS 88, 0 blocking** (fidelity 23, gates 20, mutation 21,
  size 11, safety 13). It re-ran L2 (the diagnostic names the duplicate pair, as E1(c) requires), L3a, L3b, L4, L5a,
  L5b, L6, L7 and L8. All were killed. Of nine mutants it derived from the diff, seven were killed and two survived:
  - `RAISE(ABORT` → `RAISE(FAIL` survives. The controller reproduced it in a copy: control rc 0, mutant rc 0.
  - `IS NOT TRUE` → `= 0` survives. It differs only on a NULL `NEW.state`, and the NOT NULL column already rejects that.
- **Controller legs** (outside the sandbox, at `7736a0ae`): the commit fence is green. The base `07ce4879` is the
  negative control: `named-s2b2-store` rc 3 with `TestOnboardingTransitionLaw` absent, and the sketch has 66 named
  tests, 0 of them transition tests.

**E3 (binds the named checkpoints; no line budget change).**
- (a) **ABORT versus FAIL.** The two differ only when one UPDATE touches several rows. S2b8b's SQL site inventory must
  show that every production writer of `onboarding_actions.state` updates a single row by primary key. Otherwise the
  first checkpoint that adds a multi-row writer adds one row that tells the two apart: a two-row UPDATE where one row
  is legal and one is not, which must leave both rows unchanged.
- (b) **The S2b4 binding.** Plan decision 5 and S2b2 say to "bind both S2b4 names". That binding moves to S2b4, because
  `onboarding_queue.go` and its laws do not exist yet and a binding to absent files fails `semantic_share.sh --check`.
  S2b4 adds it.
- (c) **Budget.** The cumulative is 225 + 236 = 461 against the plan's 353. Applying the measured S2b2 to E2's
  forecast gives ≈1,472 + 45 ≈ **1,517 of 1,400**. The re-split point does not move: if S2b3–S2b7 hold their
  estimates (161 + 135 + 140 + 160 + 200), the cumulative after S2b7 is 461 + 796 = ≈1,257, and S2b8a (≈190) would
  pass 1,400. So S2b8a/b still become the sub-sprint S2b′. As E2 says, the fire that reaches that point decides on
  the measured cumulative.

## S2b3 result, judge r1 and amendment E4 (controller, iteration 542)

**S2b3 landed at 250 of 250** (+227/−23 over 16 files: `credentials.go` +9/−3, `credentials_test.go` +2/−2,
`onboarding_migration_test.go` +165, `onboarding_schema_test.go` +31/−6, `docs/QUICKSTART.md` +8, and the 12
downgrade sites +12/−12 in 11 files). Executor codex `gpt-6.2-sol`, one run of 1,635 s, `STATUS: DONE`. Every witness
was in place at the cap, so no split was needed. The new test carries the overshoot (+165 against +92).

- **Judge r1** (Agent `sonnet`, own slot at `d87eb97d`): **PASS 90, 0 blocking** (fidelity 23, gates 20, mutation 22,
  size 11, safety 14). It re-ran M1–M6 (each killed on its own labelled row, M4 in E1(b)'s wrapped form) and M7 at six
  of the 12 sites (all killed). It re-ran the 85-mutant DDL sweep on its own copy: 82 killed, 3 survivors, 0 NOOP.
  E2's 16 are all killed, each on the row named for it. The survivors are `dev-typeof` and `ino-typeof` (equivalent:
  TEXT affinity, NOT NULL, positive GLOB) and `pend-idx` (a non-unique performance index; see E4(c)).
- **Controller legs** (outside the sandbox, at `d87eb97d`): the commit fence is green. The new `older-reader` leg builds
  a v14 file with the candidate and opens it with a reader built from the base `ffb2a018`. The reader refuses with
  exactly the text QUICKSTART quotes (`user_version 14 is newer than this binary's 13; use a compatible binary`), the
  file's SHA-256 and line count are unchanged, a base-made v13 control opens, and the M5-style mutant of the base
  reader is killed. On the base, `named-s2b3-store` is rc 3 (`TestOnboardingMigration14` absent), `older-reader` is
  rc 3 (the base writes v13) and the ripple census is rc 1 (0 of 12 sites prefixed).

**E4 (binds the named checkpoints).**
- (a) **M3 sees only `session_credentials`.** The fixture holds one minted credential, and the other 14 old tables are
  dumped empty. The controller reproduced the judge's finding against the whole `./host/store` package in a copy of
  `d87eb97d`. Appending `DELETE FROM narrow_children;`, `DELETE FROM package_reservations;` or
  `DELETE FROM operator_actions;` to the upgrade's onboarding statement survives all three (control green, restore
  verified). **S2b4 seeds one row in every v13 table before M3's upgrade** (≈+15 lines in
  `onboarding_migration_test.go`) and requires each per-table dump to be non-empty before comparing it. Use the
  existing V4/allowance/narrow helpers where they exist, raw INSERTs otherwise.
- (b) **Statement order is not observed.** Moving the onboarding step before the v13 step, or `onboardingSchemaSQL`
  first in the fresh-create concatenation, survives, because M1 and M2 compare `sqlite_schema ORDER BY type, name`. It
  is equivalent today, since the onboarding DDL references no older table. A later onboarding migration that does
  reference one must add an ordering row. No line budget now.
- (c) **`pend-idx`.** M1 and M2 compare against the same embedded file, so they cannot see the index removed. The first
  checkpoint that reads by `(state, expires_at)` (S2b6's reads and sweep) pins the plan with `EXPLAIN QUERY PLAN`
  naming `onboarding_pending`.
- (d) **Budget.** The cumulative is 461 + 250 = 711 against the plan's 498. With S2b4 at 135 + 15, the forecast is
  ≈1,517 + 89 + 15 ≈ **1,621 of 1,400**. If S2b4–S2b7 hold their estimates (150 + 140 + 160 + 200), the cumulative
  after S2b7 is ≈1,361. S2b8a (≈190) would pass 1,400, so S2b8a/b still become the sub-sprint S2b′. Every checkpoint
  so far has landed 40–90 lines over its estimate, so S2b7 may also cross. The fire that reaches each point re-measures
  before routing.

## S2b4 result, judge r1 and amendment E5 (controller, iteration 543)

**S2b4 landed at 221 of 250** (+199/−22 over six files: `onboarding.ail` +34, `onboarding_queue.go` +20,
`onboarding_queue_drift_test.go` +61, `onboarding_migration_test.go` +79/−18, `semantic-laws.json` +3/−2,
`verify_ail.sh` +2/−2). Executor codex `gpt-6.2-sol`, one run of 621 s, `STATUS: DONE`, 32 of 32 mutants killed (Q1–Q4,
L3 on both contracts, two sketch-body proof mutants, two extra, and E4(a)'s 15 table deletions). Censuses: 6 proofs,
186 Leg 2j tests, 31 bindings, 203 bound laws, 14 scope globs, 69 policy files, 497 production files, no pin edit.
E4(a) took 97 of the lines against its ≈15 estimate: M3 seeds one row in every v13 table through the real writers
(allowance, mint, narrow and revoke, operator request, passkey) plus raw INSERTs for five tables, and requires each dump
to hold exactly one row.

- **Deviation, adopted.** M3 runs the production `upgradeCredentials` step on the raw fixture handle, so a lost parent
  row is seen by the dump rather than hidden behind an FK refusal. M2 runs the public `UpgradeCredentials` on a
  `VACUUM INTO` copy (FK enforced: every non-memory credentials DSN carries `_pragma=foreign_keys(1)`) and compares the
  same dumps. The judge showed `compare(upgraded)` is load-bearing: a DELETE only on the public path survives without it.
- **Judge r1** (Agent `sonnet`, own slot at `273f12b8`): **PASS 93, 0 blocking** (fidelity 24, gates 20, mutation 24,
  size 11, safety 14). It re-derived the four-outcome table from this plan's prose, re-ran Q1–Q4, all four L3 edits and
  8 of the 15 E4(a) deletions (each killed on its own table's M3 dump line), and found the sketch-body mutants
  (`pending > 16`, `expires < now`) survive the Go replay by construction but are killed by `verify` and `ailang test`,
  so verify_ail's legs cover them.
- **Controller legs** (outside the sandbox, at `273f12b8`): the commit fence is green, including `named-s2b4`
  (store 213 PASS, sketch 186 = 8 + 12 new) and broker-guard and boundary. Base `8e9ee0d4` negative controls:
  `named-s2b4-store` rc 3 (`TestOnboardingQueueLaws` absent) and the sketch count rc 3 (166, 0 queue, 0 expiry). The
  controller reproduced the `narrow_children` deletion — which survived at `d87eb97d` — killed at
  `onboarding_migration_test.go:149` (control green, restore byte-identical). Full `./...` had five reds in
  `host/broker`, `host/surfacepage` and `host/verifygate` at load 15–37; the diff touches none of them and each passed
  alone on both candidate and base at load ≈5.

**E5 (binds the next fire).**
- (a) **Re-plan before S2b5.** Every checkpoint has landed over its estimate: S2b1 225 vs 162 (+63), S2b2 236 vs 191
  (+45), S2b3 250 vs 161 (+89), S2b4 221 vs 150 (+71). Iteration 542's retro set the trigger at ≥60 over for S2b4, and
  it fired. The cumulative is 711 + 221 = **932** against the plan's 633. Adding the unchanged S2b5–S2b7 estimates
  (140 + 160 + 200) gives ≈1,432 after S2b7, already over the 1,400 sprint cap before S2b8. So the next fire routes the
  **planner**, not the executor: re-estimate S2b5–S2b8 from the measured test cost (tests have run 1.6–2.0× their
  estimates; production code has held), split at the 1,400 cap, and carry S2b8a/b and anything past the cap into the
  sub-sprint S2b′. No scope cut and no dropped witness.
- (b) **Migration tests follow the S2b4 shape.** A later migration test drives the internal step on a raw handle for
  row-preservation and the public upgrade with FK on for the stamp and schema, comparing the same dumps.
- (c) **Sketch-body mutants are verify_ail's to kill.** The Go drift tests replay rows, never the sketch bodies; the
  body is held by Z3 (`verify`) and the inline tests (`ailang test`). A checkpoint that adds a law must keep both legs
  in its fence.

## Re-plan E6 (planner, iteration 544)

At `229fa444809c4a3e7638f57efccf66d7dc6ee3b5` (V40). This replaces the forward allocation, exit and S2b5 instructions. Keep the other decisions, gates and every row above, including the independent edits within each row. This is a plan amendment only.

### Measured cost

Count additions plus deletions against each merge's first parent (V41–V45). Exclude `design_docs/planned/`. Test means `*_test.go`. Charge all remaining files to production, including the whole sketch, gate, inventory and QUICKSTART. Use the same rule on each file budget.

| Merge | Run | Production planned → actual | Factor | Test planned → actual | Factor | Total planned → actual | Actual running |
|---|---|---:|---:|---:|---:|---:|---:|
| 011f0973 | S2b1 | 72 → 76 | 1.06× | 90 → 149 | 1.66× | 162 → 225 | 225 |
| 80fadb44 | S2b2 | 105 → 91 | 0.87× | 86 → 145 | 1.69× | 191 → 236 | 461 |
| b9bb9282 | S2b3 | 25 → 20 | 0.80× | 136 → 230 | 1.69× | 161 → 250 | 711 |
| a26e689d | S2b4 | 77 → 63 | 0.82× | 73 → 158 | 2.16× | 150 → 221 | 932 |
| **Sum** | | **279 → 250** | **0.90×** | **385 → 682** | **1.77×** | **664 → 932** | **932** |

633 is the original baseline. Add E2's 16 schema-test lines and E4(a)'s 15 migration-test lines once. The amended overrun is 268. The fourth test factor includes 97 lines for E4(a) (V58). The queue drift file alone took 61/58. Keep that outlier in the pooled rate.

Use **1.0× production** to retain the original allowance despite 250/279. Use **1.8× tests**, rounding 682/385 up to the next tenth, then round each work package up to whole lines. Keep reuse explicit. Reuse the fixtures in V49–V51 for C and R. Charge the following extras and transfers.

* C takes 58 + ceil(82 × 1.8). R takes 84 + ceil(76 × 1.8) + 4 for the index assertion alongside the sweep.
* A takes 89 + 15 for guards, digest framing and transaction errors, plus ceil(111 × 1.8) + 32 for two-writer races. Split those 232 test lines 112/120.
* F1–F5 take 87 + 5 for the CAS checks and ceil(103 × 1.8) + 18 for both kinds and raw CAS probes. Build 72 of those 204 test lines with A6. This leaves 132 for the freeze run. F6 takes ceil(70 × 1.8) + 16 for the single-row check and trigger probe.

### Revised allocation

All file budgets below are in `host/store/`. A bare number is additions only. Running counts include repeated edits. The last column resets at the sub-sprint boundary. JSON milestone cumulatives use the continuous running column.

| Run | Rows | Production | Tests | Increment | Running | Within sprint |
|---|---|---|---|---:|---:|---:|
| Through S2b4 | landed | 250 | 682 | 932 | 932 | 932 |
| S2b5 | C1–C4 | operator_actions.go +13/−11, onboarding_queue.go 34 | onboarding_capacity_test.go 148 | 206 | 1138 | 1138 |
| S2b6 | R1–R4, index | onboarding_actions.go 84 | onboarding_actions_test.go 141 | 225 | 1363 | 1363 |
| S2b′ · S2b7a | A1–A3 | onboarding_actions.go 104 | onboarding_actions_test.go 112 | 216 | 1579 | 216 |
| S2b′ · S2b7b | A4–A6 | — | onboarding_actions_test.go 48, onboarding_capacity_test.go 72, onboarding_freeze_test.go 72 | 192 | 1771 | 408 |
| S2b′ · S2b8a | F1–F5 | onboarding_freeze.go 92 | onboarding_freeze_test.go 132 | 224 | 1995 | 632 |
| S2b′ · S2b8b | F6 | — | onboarding_transition_drift_test.go 142 | 142 | 2137 | 774 |

**S2b exits at 1,363/1,400.** The next run would reach 1,579. Keep 37 for variance. Require migration 14, the bound laws, V4 accounting and replay, deadline-bound reads and a tested transaction sweep. Verify the sweep site at exit. Use SQL fixtures for sibling rows. No onboarding admission or freeze API is due here. Keep O03 E17 (G1/G2), O04's V4 capacity and expiry coverage, and O12's proofs, mirrors, matrix and sweep replay in S2b.

**S2b′ exits at 774/1,000 before S2c.** As for S2a′1, allow 250 per independent checkpoint, here four. Both the incremental sum and base diff bind within each sprint. Rebase the sprint counter at S2b6's landed tip. Re-measure before routing each run. Keep the 225 stop rule and 250 hard limit. Move whole witnesses at a green boundary if necessary. The combined 2,137 is a forecast across two budgets.

S2b′ completes the original exit for both kinds. Move O02's inert insertion and frozen review, O04's two writers, target contention, retry, expiry on writes and freeze CAS, and O12's remaining production replay and exact writer inventory there. Rerun E17 and all earlier gates. Require the same durable review or expiry on reopen. Both exits require zero production onboarding callers. Preserve the original exclusions and the S2c–S5 handoff.

### Bound amendments and run boundaries

| Amendment | Owner | Obligation |
|---|---|---|
| E1(a) | S2b8a | Land freeze and all F1–F5 together. Close that run before F6, which has its own S2b8b run. |
| E1(d) | S2b5 | Enforce disposable copies for every sentinel from here on. Inject the method value only in a scan copy until its API exists. Use the rename/build pair with ReadOnboardingAction from S2b6 and RequestOnboardingDraft from S2b7a. Never inject into the tracked tree. |
| E3(a) | S2b8b | Prove every UPDATE names one primary key. Use the single-key sweep design below from its introduction. Also run the ABORT probe below. |
| E4(b) | no checkpoint — note only | The only FK in the sibling DDL is internal (V59). Add an order witness when a later migration depends on an older table. |
| E4(c) | S2b6 | In the expiry test run `EXPLAIN QUERY PLAN` on the real due-ID SELECT with its clock bound. Require a detail naming `onboarding_pending`. Delete the index DDL at :44 in a fresh copy. Require the index diagnostic. |
| E5(b) | no checkpoint — note only | No further migration here. For the next one use raw internal upgrade for preservation and public FK-on upgrade on a populated copy for stamp and schema. Compare the same nonempty dumps on both (V51). |
| E5(c) | no checkpoint — note only | No new sketch law here. Any run adding one must retain pinned ai-check, Z3 verify and ailang test with named results, plus verify_ail and verifygate. Go replay alone cannot discharge a body edit. |

* **S2b6** adds the row, scanner, access guard, read and transaction-only sweep. Reuse the C fixture with distinct keys. Select due IDs using the pending states and `expires_at <= ?`. Check iteration errors and close the cursor before updating. For each ID use one guarded UPDATE with `WHERE id = ?`, state and time guards, and require one change. Apply R3 edits to the selection, separately to the UPDATE. Keep all ten states, both sides and equality, parsed Q2/L comparisons, tombstones, repeat count, R1–R4 and both context probes. Check the sweep SQL and its edges now. Never add a bulk state writer without the E3(a) witness in that same run.
* **S2b7a** ships the complete RequestOnboardingDraft transaction with A1–A3, including R1 write controls. Require `TestOnboardingQueue/admit` and `/retry`. Use a kind-independent plain basename check at draft time so the changed-kind retry isolates the digest. Preserve strict kind-specific envelope validation at freeze. Check the actual INSERT site here. **S2b7b** extends admit and retry with A4 and A6 and adds `TestOnboardingCapacity/onboarding` for A5. Keep all races and edits. For A5 leave the due V4 row unswept and the claimed sibling unexpired. Test release with enough other live rows to make counting the claim decisive.
* Exercise the new store-local fixture in A6 for both kinds. Supply paired draft inputs, file bytes, canonical envelope, challenge and expected digest. Check the winning ID and target against the decoded envelope, one durable row and no review stored. Use the same builder, reopen and byte comparison helpers in F1–F5. Keep every freeze assertion and mutant in **S2b8a**, including R1 write refusals and direct SQL probes for masked predicates. No freeze call in S2b7b.
* **S2b8b** extends TestOnboardingTransitionLaw. Walk package constants and bodies. Require precisely draft INSERT, guarded expiry by ID and draft→requested by ID. Compare exact sources and destinations as well as parsed legality. Keep both F6 edits. Also weaken the freeze key from `id = ?` to `id <> ?` and require the site diagnostic. For E3(a) use one test-only UPDATE on two fresh drafts, one to expired with terminal_at set, the other through the forbidden draft self-loop. Repeat on a fresh fixture with the CASE arms swapped so either scan order exposes a legal prefix. Check the specific transition error and reread both unchanged **inside** the transaction. Mutate :56 `RAISE(ABORT,` to `RAISE(FAIL,` and require a changed legal row in one orientation before rollback.
* G stays cumulative across the split. Controller leg names follow the exact checkpoint suffix. Run race at the S2b6 exit and on every later run. Run the full applicable landing union at **both** exits. Refresh the collision checks and runner pin as above. Use a v13 reader for the older-reader control even after the sprint base changes.

### S2b5 executor contract

**206 lines** · production 58 (`operator_actions.go` +13/−11, `onboarding_queue.go` +34), test 148 (new `onboarding_capacity_test.go`). Only these files. No schema, sketch, proof, external caller or V4 test changes.

1. Keep `func (c *Credentials) RequestOperatorAction(ctx context.Context, request OperatorRequest, now int64) (OperatorActionRow, error)` at operator_actions.go:134 (V46). Keep operatorAccess, input, expiry and lock checks, digests, BeginTx, deferred rollback, V4 expiry, both replay paths, operation ledger and commit order. At :183 append `c.version, now` to the call. At :196 append `version int, now int64` after `digest, review [32]byte` in `insertOperatorAction`. Neither is passed today. Use the same context and tx. Never query c.db inside it.
2. Replace :197–208's locals, query and switch as needed. The count at :199–200 follows expiry at :165 and includes requested and confirmed. The conflict at :204 precedes `case pending >= 16:` at :206. Keep the INSERT at :209–212. Preserve active-episode exclusion and unconditional V4 ID exclusion. Feed the **existing** Q1 mirror `onboardingQueueDecision(false, false, occupied, pending)` only on a replay miss. Return ErrOperatorConflict or ErrOperatorCapacity for those outcomes. Only admit may insert. Fail closed on any other result.
3. Add a private transaction helper in onboarding_queue.go. Accept ctx, tx, version, now, candidate ID and an optional V4 episode. Return pending, occupied and error. Use an empty episode to disable only the episode check for onboarding later. Query V4 count with `state IN ('requested','confirmed') AND expires_at > ?`, separate EXISTS for `id = ?` across all states and an active episode test. Bind now. Use `pending := operatorPending`. Preserve the exact ID predicate for A4. On V4 query error return the error.
4. Gate all sibling SQL by the cached c.version (V48, V52). On v10–13 return the V4 facts without sibling SQL. Only under `if version >= onboardingVersion {` use one more QueryRowContext. Select a count over `state IN ('draft','requested','confirmed') AND expires_at > ?` and an independent `EXISTS(SELECT 1 FROM onboarding_actions WHERE id = ?)`. Bind now and candidate ID. Keep the ID subquery outside the pending filter. Scan into siblingPending and siblingBusy. In its error branch write `return pending, occupied, err`. On success use `pending += siblingPending` and OR siblingBusy into occupied. Never sweep onboarding on V4. No table probing, missing-table fallback, second connection or new threshold. Keep each SQL mutant target on one line. S2b7a binds the returned occupancy as `idBusy` and passes `idBusy || targetBusy`, pending and the retry facts to Q1.

**Fixtures** (V47–V52). Use file-backed openTestCredentials, testCtx, operatorRequest, putOperator, getOperator, operatorCounts and operatorExec. Reuse onboardingTransitionFixture(state, false) and the INSERT at onboarding_transition_drift_test.go:90–94. Bind unique IDs, operations and targets. Use the locked store path and the times below. Pass state fields before review fields. Keep proof, terminal and owner columns consistent. Assert setup succeeds. Use different episode, operation, review and action ID for each new request except the single fact under test. Generate a fresh ep-N through operatorRequest so argv matches. Separate sibling IDs from that sequence. Use explicit whole seconds, no sleeps. For C4 use 1000/1600 at 1000. Check exact typed refusals with errors.Is and raw counts after refusals. Use an isolated file per case.

**Add** `TestOnboardingCapacity` with `TestOnboardingCapacity/operator` and children C1, C2, C3 and C4. Require individual JSON pass records, including the parent. Run each edit independently on the named child with green control, row-specific red, byte restore and green rerun. HEAD means the existing line survives into the candidate. New means the executor must include the literal in steps 3–4. A failure only in Q1 or V4 parity earns no C kill.

| Row | Required result and diagnostic | Independent one-line edits |
|---|---|---|
| C1 | Repeat for draft, requested and confirmed. At 1599 with 14 live V4 and one live sibling (all 1000/1600), admit #16. Refuse distinct #17 with ErrOperatorCapacity. Replay #16 by operation and by same review with fresh operation and ID. Both return the original ID. Expect 15 actions and 16 steps after the alias. Name the state and boundary. | New `pending += siblingPending` → `pending += 0 * siblingPending` admits #17. HEAD onboarding_queue.go:10 `case pending >= 16:` → `case pending >= 15:` refuses #16. |
| C2 | One sibling draft 1000/1600, 15 V4 1100/1700. Use a single fresh 1599/2199 candidate. At 1599 require ErrOperatorCapacity and 15/15. At 1600 admit the unchanged candidate, require 16/16 and raw sibling still draft with NULL terminal_at and expiry 1600. | New sibling count only `expires_at > ?` → `expires_at >= ?` refuses the equality insert. |
| C3 | Below capacity use a terminal expired sibling at 1600. Give a fresh live V4 candidate its ID alone. Require ErrOperatorConflict and 0/0. Change only the action ID and require success and 1/1. | New `EXISTS(SELECT 1 FROM onboarding_actions WHERE id = ?)` → `EXISTS(SELECT 1 FROM onboarding_actions WHERE id = ? AND terminal_at IS NULL)` loses the terminal conflict. |
| C4 | Genuine v10 and v13 normal writers each admit and stay at their version. On a separate already-open v14 writer require a sibling SQL error naming `no such table: onboarding_actions` and unchanged V4 counts. Label old-version success and v14 error separately. | New `if version >= onboardingVersion {` → `if version >= 10 {` breaks old admission. Separately change only the sibling scan error's `return pending, occupied, err` → `return pending, occupied, nil` to lose the v14 error. |

For C1 also mutate the two HEAD replay hits separately. At :175 replace `return row, tx.Commit()` with `return OperatorActionRow{}, ErrOperatorCapacity`. Require the operation replay to fail. At :180 replace `WHERE episode_id = ?` with `WHERE 0 AND episode_id = ?`. Require the alias replay to fail. For C3 use 1600/2200 on the candidate.

For C4 build raw files with credentialsSchemaSQL + operatorSchemaSQL for 10. Append allowanceSchemaSQL + packageReservationsSQL + narrowChildrenSQL for 13. Use setPositiveFixtureVersion, close raw, OpenCredentials normally and verify Version before and after. On an empty isolated open v14 fixture verify Version and a successful sibling query first. Drop onboarding_effects then onboarding_actions on that handle only. Do not reopen. Call the writer with a valid fresh request below capacity. A refusal at open, stale candidate, collision or generic non-nil error cannot witness C4. All four assertions are feasible with these fixtures.

**Keep green** under G and the S2b5 JSON fences (V47, V53–V55).

* Store · `TestOperatorAdmissionBoundaries`, `TestOperatorReconnect`, `TestOperatorDuplicateTap`, `TestOperatorActionLifecycleLaw`, `TestOperatorPrune`, `TestOperatorTerminalExclusion`. Complete store parity with `TestOperatorSchema10Constraints`, `TestOperatorClaimBeforeExpiry`, `TestOperatorClaimRace`, `TestOperatorCancelConfirmed`, `TestOperatorSchema10`, `TestOperatorDerivationLaws`, `TestOperatorOperationIDLaw`.
* Store · `TestOnboardingDerivationLaws`, `TestOnboardingSchema`, `TestOnboardingTransitionLaw`, `TestOnboardingMigration14`, `TestOnboardingQueueLaws`, `TestCredentialsSchemaMatchesCanonicalDDL`, `TestNarrowChildrenUpgradeFromV12`, `TestOperatorEpisodeOwnerReadSchema`, `TestProductionContextRoots`, `TestProductionGoSurface`, `TestNoNewDeadlineFreeStoreReads`.
* Approval · `TestOnboardingProof` and its eight families above, all 18 approval TestOperator names and both approval sketch-row tests in v4-parity. Cmd · `TestProfilePreviewLaws`. Preserve the S2b3 ripple list. Run the named controller legs cumulatively. No missing or skipped names.

### Premises found false

* E4(c)'s first state/expiry lookup falls in S2b5 once the strict sibling count is added. Keep the index witness on the actual S2b6 sweep (V45–V48).
* F6's draft→failed mutant is a **legal** matrix edge (V48). A true-pair test alone would accept it. Pin draft→requested at freeze as well.

The :199–207 citation still holds. With operatorRequest's default expiry, C2 would hit ErrOperatorExpired before counting. The original instruction to retime it is essential (V46, V49). Use Q1's cutoff in place of the old V4 cutoff. C1–C4 helper edits are prospective except for Q1. The accounting corrections above are separate from these code premises.

### Verification log · E6

Observed at V40 before editing. Commands run at the root except V46–V56, which run in `host/store/`. Use `p=design_docs/planned/w-ui-profile-propose-and-presets-s2b-sprint-plan.md` and `j=design_docs/planned/sprint_w-ui-profile-propose-and-presets-s2b.json`. Outputs are excerpted. V41–V44 print production, test and total. These are source and history measurements. No Go gates or mutant runs are claimed.

| ID | Command | Observed |
|---|---|---|
| V40 | `git rev-parse HEAD origin/dev` | Both 229fa444809c4a3e7638f57efccf66d7dc6ee3b5. |
| V41 | `git diff --numstat 011f0973^1 011f0973 -- . ':!design_docs/planned/**' \| awk '{if ($3 ~ /_test.go$/) t+=$1+$2; else p+=$1+$2}END{print p,t,p+t}'` | 76 149 225 |
| V42 | `git diff --numstat 80fadb44^1 80fadb44 -- . ':!design_docs/planned/**' \| awk '{if ($3 ~ /_test.go$/) t+=$1+$2; else p+=$1+$2}END{print p,t,p+t}'` | 91 145 236 |
| V43 | `git diff --numstat b9bb9282^1 b9bb9282 -- . ':!design_docs/planned/**' \| awk '{if ($3 ~ /_test.go$/) t+=$1+$2; else p+=$1+$2}END{print p,t,p+t}'` | 20 230 250 |
| V44 | `git diff --numstat a26e689d^1 a26e689d -- . ':!design_docs/planned/**' \| awk '{if ($3 ~ /_test.go$/) t+=$1+$2; else p+=$1+$2}END{print p,t,p+t}'` | 63 158 221 |
| V45 | `jq -r '.milestones[:4][] \| [.id,.estimated_increment,([.file_budgets\|to_entries[]\|select(.key\|endswith("_test.go"))\|.value\|.added+.deleted]\|add),([.file_budgets[]\|.added+.deleted]\|add)]\|@tsv' "$j"; sed -n '446,459p;515,530p' "$p"` | Run, estimate, test files, all files · S2b1 162 90 162, S2b2 191 86 191, S2b3 161 120 145, S2b4 135 58 135. E2 adds ≈16 to schema tests, E4(a) ≈15 to migration tests. E4(c) calls S2b6 first. |
| V46 | `nl -ba operator_actions.go \| sed -n '14,19p;38,50p;134,219p'` | 15–19 Input/Conflict/Capacity/Missing/Expired. 41 ValidOperatorOperationID. 44 deadline, 47 version < 10. :134 signature above. :139–147 store and clock, now >= request.ExpiresAt refuses. :148–156 digests. :160/164/165 BeginTx, rollback, expire. :168–182 operation then review. :183 insertOperatorAction(ctx, tx, request, action, digest, review). :188–193 step and commit. :196 func insertOperatorAction(ctx context.Context, tx *sql.Tx, r OperatorRequest, action []byte, digest, review [32]byte) (OperatorActionRow, error). :199–200 active episode OR ID, count requested/confirmed without time filter. :204 active != 0, :206 pending >= 16. :209 INSERT. :216–217 V4 expiry <= now. |
| V47 | `git grep -nE '^func TestOperator(AdmissionBoundaries\|Reconnect\|DuplicateTap\|ActionLifecycleLaw\|Prune\|TerminalExclusion)\(' -- '*_test.go'` | operator_actions_test.go:62 TestOperatorAdmissionBoundaries, :143 TestOperatorDuplicateTap, :168 TestOperatorReconnect, :187 TestOperatorPrune, :238 TestOperatorTerminalExclusion. operatoraction_drift_test.go:29 TestOperatorActionLifecycleLaw. |
| V48 | `cat onboarding_schema.go; nl -ba onboarding_queue.go; nl -ba onboarding_schema.sql \| sed -n '2,5p;14,20p;31,72p'; git grep -nE 'onboardingQueueDecision\|onboardingVersion\|insertOperatorAction\|onboardingSchemaSQL' -- '*.go' ':!*_test.go'` | Package store. onboarding_schema.go:5 onboardingVersion = 14, :7–8 embed. Queue :4 (seen, same, occupied bool, pending int) string, :6–13 link/conflict/capacity/admit, :10 case pending >= 16, :18–19 onboardingExpired. Only Q1 definition/comment in production. Insert call/definition only :183/196. DDL :2–4 actions PK and unique retry, :17 +600, :31–40 linked fields, :42–44 active target and onboarding_pending(state, expires_at), :48 draft allows requested, failed, expired, cancelled. :56 transition ABORT. :70–72 effects FK to actions. |
| V49 | `nl -ba operator_actions_test.go \| sed -n '15,64p;112,159p'; sed -n '127,135p' credentials_test.go; sed -n '175,180p' mint_requests_test.go; sed -n '32p;133,158p;309,321p' ../approval/operator_action.go` | openTestCredentials temp file + cleanup, testCtx one-minute deadline. :15 operatorRequest builds oa-%032x, %032x, lock path, episode argv, 1000/1600. :28 putOperator and :37 getOperator inject now. :46 operatorExec, :53 operatorCounts actions/steps. :112 ep-%d, :124 raw confirmation, :143–159 duplicate taps. Approval lifetime ten minutes, validates ID/episode/argv, :313 clears ID for review hash. |
| V50 | `nl -ba onboarding_transition_drift_test.go \| sed -n '16,20p;89,110p;128,145p'; sed -n '41,44p' onboarding_schema_test.go` | Transition test picks onboardingTransitionAllowed. :89–94 INSERT source then review, 1000/1600. :105 illegal state transition (1811). :128 onboardingTransitionFixture(state string, keepProof bool) (review, fields []any), four review and seven state fields, confirmed time 1001 and terminal 1600. Schema draft INSERT uses x'01' and zeroblob(32). |
| V51 | `sed -n '169,177p;297,305p' schema_version_test.go; nl -ba onboarding_migration_test.go \| sed -n '18,20p;68,76p;119,173p'` | rawDB opens sqlite. setPositiveFixtureVersion writes PRAGMA user_version. :19 prior concatenates through narrowChildrenSQL, :68–76 v13 raw then OpenCredentials stays 13. :119–173 each old table one row, VACUUM INTO, upgradeCredentials on raw, compare(raw), UpgradeCredentials on copy, stamp/schema/repeat, compare(upgraded). |
| V52 | `nl -ba credentials.go \| sed -n '36,52p;59,63p;95,108p;187,188p;242,244p;278,314p;383,390p;412,445p;481,495p;517p'` | Base SQL through 9, then operator 10, allowance 11, reservations 12, narrow 13, onboarding 14. :98–107 v14 both sibling tables, v10–13 operator tables only of these two families. Version returns c.version. Normal open uses write mode, file lock :297/307. :314 OpenCredentialsReadOnly. FK pragma, one connection. :413 user_version, :428–434 exact tables and cached version, upgrade mode only, :444 mismatch refusal. :493–494 upgrade and :517 fresh install onboardingSchemaSQL. |
| V53 | `git ls-files 'onboarding*'; git grep -nE 'RequestOnboardingDraft\|ReadOnboardingAction\|FreezeOnboardingDraft\|func TestOnboarding(Queue\|Freeze\|Capacity\|TransitionLaw)\|ValidOperatorOperationID\|func operatorChangedOne\|func TestNoNewDeadlineFreeStoreReads' -- '*.go'; sed -n '248,258p' store.go; sed -n '67,72p' mint_requests.go` | Eight tracked files · derive drift, migration, queue and drift, schema Go/SQL/test, transition drift. Capacity test, actions and freeze pairs new. No three API hits or exact Queue/Capacity/Freeze tests. Controls QueueLaws :14, TransitionLaw :16, operator_actions.go:41 validator, operator_cas.go:168 changed-one, context_read_test.go:377 deadline census. ErrNoDeadline, requireDeadline and OlderCredentialsStoreError with Version and Need. |
| V54 | `git grep -nE '^func Test(Operator(AdmissionBoundaries\|DuplicateTap\|Reconnect\|Schema10Constraints\|ClaimBeforeExpiry\|ClaimRace\|CancelConfirmed\|Schema10\|ActionLifecycleLaw\|DerivationLaws\|OperationIDLaw\|Prune\|TerminalExclusion\|EpisodeOwnerReadSchema)\|NarrowChildrenUpgradeFromV12\|ProductionContextRoots\|ProductionGoSurface\|CredentialsSchemaMatchesCanonicalDDL\|Onboarding[A-Za-z0-9]*)\(' -- '*_test.go'` | V47 plus operator_actions_test:277, operator_cas_test:22/80, operator_runner_test:177, operator_schema_test:34/91, operatorderive_drift_test:43, operatorid_drift_test:13. Narrow :189, roots/surface :154/259, credentials :82. Onboarding derivation :26, migration :18, queue laws :14, schema :11, transition :16. |
| V55 | `git grep -nE '^func TestOperator' -- '../approval/*_test.go' \| wc -l; grep -nE '^func TestApproval(LawSketchRows\|ValidationSketchRows)' ../approval/approvallaw_drift_test.go; sed -n '78,87p' ../approval/onboarding_action_test.go; grep -nE 'proof aliases\|recheck approver enrolled' ../approval/onboarding_signed_test.go; grep -n TestProfilePreviewLaws ../../cmd/ailang-worldd/profile_preview_test.go` | 18. Sketch rows :152/395. TestOnboardingProof registers envelope, intent, decode, confirm, crosskind, binding, recheck, silent. E17 markers :260/382. Preview :24. |
| V56 | `sed -n '60,95p;213,225p;249,255p;316,352p' ../approval/onboarding_action.go; sed -n '1p;20,39p' ../approval/onboarding_action_test.go; sed -n '21,37p' ../approval/onboarding_law.go; sed -n '168,180p' operator_cas.go; sed -n '217,252p' operatoraction_drift_test.go` | OnboardingFileID Dev/Ino uint64, action ID/kind/store/destination/target/artifact. Kind-specific intent and suffix. DecodeOnboardingAction wraps ErrOnboardingDecode for noncanonical bytes then validates. OnboardingSignatureDigest SHA-256. obAction private to approval_test. OnboardingProfilePropose and OnboardingPresetCreate. OnboardingActionRefusal identity before conflict. operatorChangedOne returns ErrOperatorConflict unless one affected on SQL success. V4 parser visits function bodies. |
| V57 | `git grep -nE 'RequestOnboardingDraft\|ReadOnboardingAction\|FreezeOnboardingDraft\|RequestOperatorAction\(' -- 'host/*.go' 'cmd/*.go' ':!*_test.go'; git grep -nE 'onboardingTransitionAllowed\|onboardingExpired\|onboardingQueueDecision' -- scripts/verify_ail.sh design_docs/semantic-laws.json` | Only daemon/surface_operator.go:297 V4 call and store/operator_actions.go:134 declaration. Inventory :34–35 transition SQL and two queue mirrors. Script :352 six proof identities, :832 counts 5/20/41/100/8/12. |
| V58 | `git diff --numstat a26e689d^1 a26e689d -- . ':!design_docs/planned/**'` | Migration test +79/−18, queue drift test +61/−0, queue Go +20/−0, sketch +34/−0, inventory +3/−2, verify script +2/−2. |
| V59 | `grep -nE 'REFERENCES\|CREATE TABLE\|CREATE INDEX' host/store/onboarding_schema.sql` | :2 actions, :44 pending index, :70 effects, :72 sole REFERENCES onboarding_actions(id). |

## S2b5 result, judge r1 and amendment E7 (controller, iteration 544)

**S2b5 landed at 213 of 250** (+205/−8 over three files: `operator_actions.go` +11/−8, `onboarding_queue.go` +34,
`onboarding_capacity_test.go` +160). E6 planned 206 (58 production, 148 test); production came in at 53 and the test
at 160, so the test multiplier held within 8%. Executor codex `gpt-6.2-sol`, one run of 409 s, `STATUS: DONE`. The
private helper `onboardingQueueFacts` reads V4 pending (now `expires_at > now`), V4 ID anywhere and an active episode,
and on v14 only one sibling query (live draft/requested/confirmed count, sibling ID anywhere); `insertOperatorAction`
feeds `onboardingQueueDecision(false, false, occupied, pending)` and only `admit` inserts. The executor killed all
eight prescribed mutants (C1 ×2 plus both C1 replay mutants, C2, C3, C4 ×2) and its own `'confirmed'` deletion; its
V4 time-filter mutant survived as equivalent (V4 expiry runs first in the same transaction).

- **Judge r1** (Agent `sonnet`, own slot at `f18bd0f5`): **PASS 84, 0 blocking** (fidelity 22, gates 20, mutation 19,
  size 13, safety 10). It re-derived E6's measured table from the four merges (76/149, 91/145, 20/230, 63/158), the
  split arithmetic (1,363 ≤ 1,400; S2b′ 774) and the F6 premise (`draft → failed` is a legal edge), and found every
  row and bound amendment assigned. It ran 25 mutants of its own: every C-row mutant was killed on its row; survivors
  were `opfilter` and `epiempty` (equivalent), `defarm` (the unreachable fail-closed `default:` arm) and `t_c1ids`
  (covered by the later count), plus two gaps — `opid` (V4 ID `EXISTS … WHERE 0`) and `opstate` (V4 count without
  `'confirmed'`). Both gaps pre-date S2b5 (the old single-query predicate was equally untested).
- **Controller reproduction** (disposable copies of `f18bd0f5`, `TestOnboardingCapacity|TestOperator.*|TestOnboardingQueueLaws`):
  `opid` and `opstate` survive (control 0, mutant 0, restore byte-identical, 0 FAIL). The executor's two C1 replay
  mutants, which the judge did not re-run, are killed: `return OperatorActionRow{}, ErrOperatorCapacity` at the
  operation replay fails at `onboarding_capacity_test.go:50` and `WHERE 0 AND episode_id = ?` at the review replay at
  `:55` (both restored byte-identical, green).

**E7 (binds S2b′ · S2b7b; no budget change outside it).**
- (a) **V4-path witnesses for the shared helper.** S2b7b adds two rows to `TestOnboardingCapacity/operator`:
  **C5** — below capacity, a fresh V4 request (new episode, operation and review) whose action ID equals an existing
  V4 row's ID (one live, one terminal) returns `ErrOperatorConflict`, not a constraint error, with raw counts
  unchanged; **C6** — 15 live V4 rows of which at least one is `confirmed` and no sibling refuse a distinct V4 #17 with
  `ErrOperatorCapacity` after #16 is admitted. Kills: `opid` (`EXISTS(SELECT 1 FROM operator_actions WHERE 0 AND id = ?)`)
  on C5 and `opstate` (V4 count `state IN ('requested')`) on C6, each on its own row. A4 and A5 already exercise the
  same helper from the onboarding side; C5/C6 pin it from the V4 side. Budget ≈+22 test lines: S2b7b 192 → ≈214,
  S2b′ ≈796 of 1,000.
- (b) **The `default:` arm stays fail-closed and unpinned.** It is unreachable while the V4 caller passes
  `seen = false`; S2b7a, which first passes real retry facts, adds a row only if a reachable `link` arm appears there.
- (c) **Running count.** S2b cumulative is 932 + 213 = **1,145** against E6's 1,138. S2b6 at 225 would reach 1,370 of
  1,400, inside the cap, so the split stands. The fire that routes S2b6 re-measures before routing, as E6 requires.

Ruled out: the judge's note that the JSON carries no E6 record. It is at `.controller_amendments[]` (id `E6`,
iteration 544); the judge looked under `.amendments`, which does not exist.

## S2b6 result, judge r1 and amendment E8 (controller, iteration 545)

**S2b6 landed at 250 of 250** (+250/−0 over two new files: `onboarding_actions.go` +88, `onboarding_actions_test.go`
+162). E6 planned 225 (84 production, 141 test); production came in at 88 and the test at 162 (+15%). Every witness is
present, so the 225 stop rule did not apply (it binds only while witnesses remain). **S2b closes at 1,395 of 1,400**
(merges 225 + 236 + 250 + 221 + 213 + 250). Executor codex `gpt-6.2-sol`, one run of 515 s, `STATUS: DONE`.
`ReadOnboardingAction` requires a deadline and v14, maps a missing row to `ErrOperatorMissing` and projects expiry on
the returned row only; `sweepOnboardingActions` is transaction-only: one due-ID SELECT (`onboardingDueIDs`), cursor
closed before writing, then one `UPDATE … WHERE id = ? AND state IN ('draft','requested','confirmed') AND expires_at <= ?`
per ID with exactly one changed row required, stamping `terminal_at = expires_at`. No production caller.

- **Judge r1** (Agent `sonnet`, own slot at `a3540a54`): **PASS 89, 0 blocking** (fidelity 22, gates 20, mutation 21,
  size 12, safety 14). It re-ran all ten executor-claimed kills (R1 ×3, R2, R3 ×4, R4, pend-idx), each on its named
  line, plus ten of its own: five killed (`o_count`, `o_claimed`, `o_bulk`, `o_stamp`, `o_projstate`); `o_errguard`
  and `o_nochg` equivalent; `o_rowserr` unreachable without a faulting connection; `o_nowrite` uninformative; and one
  gap, `o_swapcols` (scanner `&a.Input, &a.InputDigest` swapped).
- **Controller reproduction** (disposable copy of `a3540a54`, `-run '^TestOnboarding' ./host/store`): `o_swapcols`
  survives — control rc 0, mutant rc 0, restore byte-identical. R2 pins `DestDev`/`DestIno` (the executor's
  `own-scan-dest` swap is killed) but no test reads `Input` or `InputDigest` through the scanner.

**E8 (binds S2b′ · S2b7a; no budget change outside it).**
- (a) **Scanner witness for the raw input columns.** S2b7a's A1 reads each stored draft back through
  `ReadOnboardingAction` and requires `Input` to equal the exact request bytes and `InputDigest` to equal the
  store-computed 32-byte digest (the two differ in length, so a swap is visible). Kills `o_swapcols` on A1. ≈+4 test
  lines: S2b7a 216 → ≈220, S2b′ ≈800 of 1,000.
- (b) **Re-measure before S2b7a.** S2b6 ran 11% over E6 (production 1.05×, tests 1.15× of E6's 1.8×-scaled figure).
  S2b′ keeps ≈200 lines of slack; the fire that routes S2b7a re-measures first, as E6 requires, and moves whole
  witnesses at a green boundary rather than trimming one.
- (c) **No witness owed for the equivalents.** `o_errguard` (a missing row scans state `""`, which never expires) and
  `o_nochg` (the UPDATE guard repeats the SELECT inside one transaction, so zero changed rows cannot occur; the R3
  UPDATE-side mutants are killed through that check) are equivalent; `o_rowserr` needs a faulting connection.
- (d) **Controller instrument corrections** (runner only, no product change): `no-onboarding-caller` now ignores Go
  line comments (it counted `// ReadOnboardingAction reads …` as a use; control: a real `var _ = …` line still counts,
  and the injected scan-only copy still hits), and `build` prints a line on success (a silent `go build ./...` read as
  `INSTRUMENT ERROR: produced no output`). The runner gained `named-s2b6`, `race`, `build` and `build-pair`.

## S2b7a result, judge r1 and amendment E9 (controller, iteration 546)

**S2b7a landed at 250 of 250** (+250/−0 over two modified files: `onboarding_actions.go` +93,
`onboarding_actions_test.go` +157). E6 + E8(a) planned ≈220 (104 production, ≈116 test); production came in at 93
(0.89×) and the test at 157 (1.35×). Every A1–A3 and E8(a) witness is present, so the 225 stop rule did not apply.
**S2b′ stands at 250 of 1,000.** Executor codex `gpt-6.2-sol`, one run of 606 s, `STATUS: DONE`, 22/22 prescribed and
own mutants killed. `RequestOnboardingDraft` requires a deadline and v14, refuses every invalid shape with
`ErrOperatorInput` before `BeginTx`, frames the digest as len32BE-prefixed kind, basename and input, then in one
transaction sweeps, looks up the retry by `operation_id`, reads `onboardingQueueFacts` and the active-target EXISTS only
on a retry miss, applies Q1 (`link` returns the stored row, `default:` fails closed) and inserts `draft`, generation 1,
`expires_at = now + 600`. First production INSERT site; still no production caller.

- **Judge r1** (Agent `sonnet`, own slot at `34fc295e`): **PASS 91, 0 blocking** (fidelity 23, gates 20, mutation 22,
  size 11, safety 15). It re-ran every plan-named R1w/A1/A2/A3 edit and E8(a)'s scanner swap, each killed on its named
  child. Several A1/A2 kills come from a raw CHECK/NOT NULL error leaking where `ErrOperatorInput` is required; that
  still witnesses the typed refusal, and the guards sit ahead of `BeginTx`. Own mutants: eight killed (`o_devino`,
  `o_exp601`, `o_gen2`, `o_sweepnow`, `o_nocommit`, `o_hashlen`, `o_fmtdev`, `o_linkblank`); `o_capfirst` equivalent
  (Q1 tests `seen && same` first); `o_default` unreachable (E7(b)); `o_idbusy` and `o_terminal` deferred to A4;
  gaps `o_ovfeq` (`now > math.MaxInt64-600` → `>=`) and the per-column active-key mutants `o_tgtstore`, `o_tgtdev`,
  `o_tgtino`, `o_tgtbase`.
- **Controller reproduction** (disposable copy of `34fc295e`, `-run '^TestOnboardingQueue$' ./host/store`, control
  rc 0 before and after, restore byte-identical): `o_ovfeq`, `o_tgtdev`, `o_tgtbase`, `o_terminal` and
  `o_idbusy` (`idBusy || (false && targetBusy)`) all survive with rc 0. **`o_tgtino` does not reproduce:** in the form
  `AND (1 OR dest_ino = ?) AND` it is KILLED on `/retry/capacity` (`onboarding_actions_test.go:300`, "want
  ErrOperatorCapacity, got … conflicts"), because A3's fresh capacity request differs from the live draft only in its
  inode. The judge's survivor was a different edit form; the inode column is already pinned.

**E9 (binds S2b′ · S2b7b; no budget change outside it).**
- (a) **Overflow boundary.** A2 gains one admitting row at `now = math.MaxInt64-600` (the largest clock whose +600
  fits). Kills `o_ovfeq` on `/admit`. ≈+3 test lines.
- (b) **Active-target key, column by column.** A4 adds two admitting rows: with one live draft, a distinct operation
  whose target differs from it in ONLY `dest_dev`, then ONLY `basename`, is admitted. Kills `o_tgtdev` and `o_tgtbase`
  (`dest_ino` is already pinned by A3's capacity row, above). `o_tgtstore` is equivalent while the input guard pins `store` to the lock path (every row in
  one file carries the same store), so no witness is owed. A4's existing edits (`idBusy || (false && targetBusy)`,
  `(false && idBusy) || targetBusy`, "after expiry free target") already own `o_idbusy` and `o_terminal`. ≈+7 test
  lines.
- (c) **S2b7b must re-plan before routing.** E6 192 + E7 22 + E9 ≈10 = ≈224 planned. S2b6 ran 1.11× and S2b7a 1.14×
  of plan, so S2b7b projects to ≈250–255 against the 250 cap. The S2b7b fire re-measures first and splits at a green
  boundary by moving WHOLE rows: S2b7b keeps A4 (+ E9(b)) and A6 in `onboarding_actions_test.go`/the freeze fixture;
  A5 with E7's C5/C6 and E9(a) moves to a new **S2b7c** (`onboarding_capacity_test.go`, `onboarding_actions_test.go`).
  No witness is dropped. S2b8a likewise projects ≈250–258, so its fire re-measures and, if still above 225, moves F5
  whole to S2b8b. S2b′ projection: 250 + ≈130 + ≈130 + ≈250 + ≈160 ≈ **920 of 1,000**.
- (d) **No witness owed** for `o_capfirst` (equivalent), `o_default` (E7(b), unreachable while Q1 is total) or
  `o_tgtstore` (above).

## S2b7b result, judge r1 and amendment E10 (controller, iteration 547)

**Re-measure and split before routing (E9(c)).** S2b7a measured 250 (93 production, 157 test), 1.14× its ≈220 plan.
E9(c)'s pre-committed split was applied unchanged: S2b7b = A4 + E9(b) + A6 with the store-local fixture (planned
48 + ≈7 + 72 = ≈127, all test), S2b7c = A5 + E7's C5/C6 + E9(a) (planned 72 + 22 + 3 = 97). At S2b7a's 1.35× test
factor S2b7b projected ≈172, inside the 225 stop rule, so it was routed whole.

**S2b7b landed at 238 of 250** (+238/−0, test-only: `onboarding_actions_test.go` +169, new
`onboarding_freeze_test.go` +69). The fixture came in at plan (69 against 72); the actions test ran 169 against ≈55
(3.1×), because A4 and A6 each run a sequential AND a raced form (the sequential form makes the typed-conflict and
link arms deterministic) and each case is its own isolated child. Every A4, E9(b) and A6 witness is present, so the
225 stop rule did not apply. **S2b′ stands at 488 of 1,000.** Executor codex `gpt-6.2-sol`, one run of 530 s,
`STATUS: DONE`. New children: `TestOnboardingQueue/contention` (`/sequential`, `/race`, `/expiry`, `/ids`, `/device`,
`/basename`) and `/taps` (`/profile-propose|preset-create` × `/sequential|/race`); new helper
`onboardingDraftFixture(t, c, kind, n)` returning the request, LF-terminated file bytes, the canonical envelope
(round-tripped through `approval.DecodeOnboardingAction`), a challenge and the test-framed input digest. No
production change; still no production caller.

- **Judge r1** (Agent `sonnet`, own slot at `afba0e12`): **PASS 92, 0 blocking** (fidelity 24, gates 20, mutation 24,
  size 12, safety 12). It re-ran every plan-named A4, A6 and E9(b) edit from the plan text, each killed on its named
  child (`:381` loser not typed, `:421` onboarding/terminal-V4 ID, `:439` single-column targets, `:455` identical
  taps), plus nine of its own: eight killed (`dest_ino` irrelevant via A3 `/retry/capacity`, sweep clock, target
  predicate without `terminal_at IS NULL` via `/contention/expiry`, both ID subqueries `AND 0`, digest without
  `r.Target`, retry with a changed `ExpiresAt`, conflict→capacity, the race branch's winner swap inverted). One
  survivor, `if !seen {` → `if true {`, is equivalent: Q1 returns `link` on `seen && same` and `conflict` on `seen`
  before it reads the facts, so computing them on a retry changes only cost. `-count=30` and `-race -count=30` of the
  two new children were green.
- **Controller reproduction** (disposable copy of `afba0e12`, `-run '^TestOnboardingQueue$' ./host/store`): `o_terminal`
  (`EXISTS(SELECT 1 FROM operator_actions WHERE id = ? AND terminal_at IS NULL)`) is killed — control rc 0, mutant rc 1
  with 3 FAIL lines at `onboarding_actions_test.go:421` ("terminal V4 ID … want ErrOperatorConflict, got <nil>") and
  `:423` (raw rows 2), restore byte-identical, rerun rc 0. E9's prior survivors `o_idbusy` and `o_terminal` are now
  pinned by A4, `o_tgtdev` and `o_tgtbase` by E9(b).

**E10 (binds S2b7c, S2b8a and S2b8b; no budget change inside S2b7c).**
- (a) **The 1,000 sub-sprint cap now binds S2b′'s tail.** S2b′ is at 488. At plan the remainder is S2b7c 97 + S2b8a
  224 + S2b8b 142 = 463 → 951. Measured checkpoint factors are 1.03× (S2b5), 1.11× (S2b6), 1.14× (S2b7a) and 1.87×
  (S2b7b), so at even the lowest recent overrun (1.11×) the remainder projects ≈514 → ≈1,002. The judge projected
  ≈1,050 at the observed rates. No witness is dropped and no cap is raised: (i) S2b7c reuses `runPair` and the C
  fixture rather than writing a new harness; (ii) S2b8a's fire applies E9(c)'s F5 move to S2b8b if it still projects
  above 225; (iii) **the fire that routes S2b8b re-measures S2b′ first, and if S2b8b would carry the sub-sprint past
  1,000 it opens sub-sprint S2b″ for S2b8b at the green S2b8a boundary**, exactly as E6 split S2b into S2b′ —
  rebasing the counter, keeping G cumulative and running the full landing union at that exit.
- (b) **No witness owed** for the retry-before-facts order (`if !seen` → `if true`, equivalent; above).
- (c) **Machine plan.** `sprint_w-ui-profile-propose-and-presets-s2b.json` milestone `S2b7b` is narrowed to what
  landed (two files, A4/A6/E9(b) mutants, families `/contention` and `/taps`) and a new milestone `S2b7c` carries
  `onboarding_capacity_test.go` 94 (A5 72 + C5/C6 22) and `onboarding_actions_test.go` 3 (E9(a)), mutants A5,
  E7-C5-opid, E7-C6-opstate, E9-ovfeq, families `TestOnboardingCapacity/onboarding`, `/operator/C5`, `/operator/C6`,
  and commit fence `named-s2b7c`.

## S2b7c result, judge r1 and amendment E11 (controller, iteration 548)

**Re-measure before routing (E10).** S2b7c was routed whole as E10 left it (A5 72 + E7's C5/C6 22 + E9(a) 3 = 97
planned); at the race-bearing factor S2b7b measured (1.87×) it projected ≈181, inside the 225 stop rule.

**S2b7c landed at 221 of 250** (+201/−20, test-only: `onboarding_capacity_test.go` +188, `onboarding_actions_test.go`
+13/−20), 2.28× its ≈97 plan. Every A5, C5, C6 and E9(a) witness is present, so the 225 stop rule did not apply.
**S2b′ stands at 709 of 1,000.** Executor codex `gpt-6.2-sol`, one run of 561 s, `STATUS: DONE`. New children:
`TestOnboardingCapacity/operator/C5` (`/requested`, `/cancelled`), `/operator/C6`, and `/onboarding`
(`/onboarding-full`, `/v4-first`, `/onboarding-first`, `/race`, `/v4-full`, `/v4-expiry`, `/onboarding-claimed`,
`/v4-claimed`); `TestOnboardingQueue/admit/A2/max-clock`. `runPair`'s barrier is lifted into a package-level
`raceTwo(mode, first, second)` that both tests share (−20 lines in the actions test; the sequential order and the
race barrier are unchanged). The raced A5 child asserts exactly one admission and one `ErrOperatorCapacity` plus 16
pending by SQL; the two ordered children pin each writer's refusal deterministically. `v4-expiry` refuses at 1599,
admits at 1600 and reads the due V4 row back unswept. No production change; still no production caller.

- **Judge r1** (Agent `sonnet`, own slot at `d62f7e2d`): **PASS 90, 0 blocking** (fidelity 24, gates 20, mutation 24,
  size 11, safety 11). It re-ran all six plan-named edits from the plan text (A5 ×3, `opid`, `opstate`, `o_ovfeq`),
  each killed on its named child (`onboarding_capacity_test.go:251`, `:322`, `:337`, `:211`, `:229`;
  `onboarding_actions_test.go:251`), and ten of its own, all killed: thresholds `> 16` and `>= 15`, each sibling
  state dropped from the count, the sibling ID subquery `AND 0`, an onboarding sweep that also expires V4 rows
  (`:329`, "want unswept due V4"), the V4 count without its clock filter, V4 `claimed` counted. `-count=30` of the
  raced children and `-race -count=30` of `/onboarding` were green. NON-BLOCKING: the sibling count's
  `expires_at > ?` → `>=`, reached from the V4 writer, is killed only by the pre-existing `C2` row (`:108`), not by
  an A5 row — C2 is a live witness on exactly that predicate, so no witness is owed; and the size note below.
- **Controller reproduction** (disposable copy of `d62f7e2d`, `-run '^(TestOnboardingCapacity|TestOnboardingQueue)$'
  ./host/store`): the A5 V4-count edit `AND expires_at > ?` → `AND expires_at >= ?` has control rc 0 and mutant rc 1,
  failing only `TestOnboardingCapacity/onboarding/v4-expiry` at `onboarding_capacity_test.go:322` ("want admitted …
  sixteen operator actions already pending"); the restore is byte-identical and the rerun rc 0.

**E11 (binds S2b8a and S2b8b; supersedes E10(a)(iii)'s trigger point, nothing else).**
- (a) **S2b″ opens at the S2b8a fire, not the S2b8b fire.** At plan the remainder is S2b8a 224 + S2b8b 142 = 366,
  so S2b′ would reach 1,075 even at 1.00×; E10(a)(iii)'s condition is already certain (the judge's recommendation).
  S2b′ therefore closes at the first green S2b8a run (709 + at most 250 ≤ 959), with the full landing union at that
  exit. Every later checkpoint — any S2b8a rows moved out of that first run, then S2b8b — belongs to sub-sprint
  **S2b″** (counter rebased at that green boundary, own 1,000 cap, G cumulative, landing union at its exit), exactly
  as E6 split S2b into S2b′.
- (b) **S2b8a re-plans before routing.** Its plan is production `onboarding_freeze.go` 92 + test 132. Measured test
  factors are 1.15× (S2b6), 1.35× (S2b7a), 1.87× (S2b7b) and 2.28× (S2b7c); the last two carry raced rows, and F5 is
  a race. At ≥1.35× on the test alone S2b8a projects ≥270 against the 250 cap. The S2b8a fire re-measures and moves
  WHOLE F-rows to a following run at a green boundary, as E9(c) did for S2b7: the production freeze lands with
  enough of F1–F4 that every guard it adds has a witness in the same run, and F5 moves first (E9(c)). No witness is
  dropped and no cap is raised; E1(a)'s "together" becomes consecutive green runs with no other work between them.
- (c) **No witness owed** for the judge's C2-only kill above. Budget raced rows at ≈2.3× from here on.
- (d) **Machine plan.** Milestone `S2b7c` records what landed; `.controller_amendments[]` gains E11.

## Re-plan E12 (planner, iteration 549)

Base `6d5a652bb5efbf8df3b55748a217faf3327483f7` (V60). Route **S2b8a1** first. This replaces E6's
forward allocation and E1(a)'s single freeze run under E11(a–c). Keep every F-row and independent edit.
Run a1, a2 and a3 consecutively, each green before the next, then S2b8b. No intervening work.

### Measured cost

Use E6's first-parent additions plus deletions. Exclude `design_docs/planned/`. Only `*_test.go` counts
as test. Use the amended estimates from E8–E11 (V61–V66). A dash means no production denominator.

| Merge | Run | Production plan → actual | Factor | Test plan → actual | Factor | Actual | S2b′ |
|---|---|---:|---:|---:|---:|---:|---:|
| d13bd825 | S2b6 reference | 84 → 88 | 1.05× | 141 → 162 | 1.15× | 250 | — |
| faf331b6 | S2b7a | 104 → 93 | 0.89× | 116 → 157 | 1.35× | 250 | 250 |
| 8a7581ae | S2b7b | 0 → 0 | — | 127 → 238 | 1.87× | 238 | 488 |
| bd0a10f2 | S2b7c | 0 → 0 | — | 97 → 221 | 2.28× | 221 | **709** |

The 709 includes 93 production and 616 test lines. The host/store base diff is 669 (V66). Repeated edits
count in the larger sum. Carry 1,395 measured through S2b6, then 709, so new JSON cumulatives start
from 2,104. Leave historical milestone estimates intact.

Use **1.05× production** (88/84 covers the higher recent rate), **1.4× ordinary test** (157/116 rounded
up to a tenth) and **2.3× raced test** (221/97 rounded up, E11(c)). Apply to E6's remaining allowances
once. Round each product up. Reuse S2b7b’s 69-line fixture (V76). See V84 for the original budgets.

* Allocate the 92 to 42 for two validation helpers and 50 for transaction, UPDATE and reread. Allocate
  the 132 to 48 for F2/F3, 56 for F1/F4 including access and direct SQL, and 28 for F5 with `raceTwo`.
  These are planning shares. Even moving F5 first leaves ceil(92 × 1.05) + ceil(104 × 1.4) = **243**
  before extras. The full estimate before extras is 243 + ceil(28 × 2.3) = 308.
* a1 takes ceil(42 × 1.05) + 10 = 55 for imports and distinct error causes, and
  ceil(48 × 1.4) + 87 = 155 for isolated children, retagging,
  round trips, law classes and reusable setup. Allow 45 test lines for setup, 45 for F2 and 65 for F3.
* a2 takes ceil(50 × 1.05) + 10 = 63 for transaction plumbing and ceil(56 × 1.4) + 79 = 158 for public-path replay, old-store setup,
  independent buffers and raw SQL probes. Allow 45 test lines for F1, 38 for access and replay and 75 for F4.
* a3 takes ceil(28 × 2.3) + 20 = 85 for trigger setup and durable rereads. S2b8b takes ceil(142 × 1.4) = 199 including E3(a).

### Split and exits

All files under `host/store/`. Include imports and repeated edits. A dash costs zero.

| Sprint | Run | Rows | Production +/− | Test +/− | Increment | S2b′ | S2b″ | Continuous |
|---|---|---|---|---|---:|---:|---:|---:|
| S2b′ | S2b8a1 | F2, F3 private validation | onboarding_freeze.go +55/−0 | onboarding_freeze_test.go +155/−0 | 210 | 919 | — | 2314 |
| S2b″ | S2b8a2 | F1, F4, R1 writes, exported CAS | onboarding_freeze.go +63/−0 | onboarding_freeze_test.go +158/−0 | 221 | 919 | 221 | 2535 |
| S2b″ | S2b8a3 | F5 | — | onboarding_freeze_test.go +85/−0 | 85 | 919 | 306 | 2620 |
| S2b″ | S2b8b | F6, E3(a) | — | onboarding_transition_drift_test.go +199/−0 | 199 | 919 | 505 | 2819 |

Close S2b′ at green a1 (709 + 210 = 919, at most 959/1,000). Require O02 inert drafts and validation,
O04 mixed capacity, contention, reconnect and expiry, O12 admission and refusal replay. Start S2b″ at zero
on that green tip. Close it at green S2b8b (505/1,000 planned). Complete O02 durable review, O04 freeze
contention and expiry and O12 production replay and site coverage before S2c. Keep O03 E17 and G cumulative.
Run the full landing union at **both** exits. Require zero production onboarding callers throughout.

Re-measure before each routing. Check summed increments and the clean sprint base diff separately.
Stop at a green boundary at 225 if any witness remains. Hard cap 250 per run. Re-split whole rows
with their guards if needed. No witness trimming. Preserve the original exclusions and oracle handoff.

### S2b8a1 executor contract

Only the two a1 files above, **210 = 55 production + 155 test**. Add exactly these private functions
in new `onboarding_freeze.go`, package `store` (V67–V75). No SQL, access, clock, revision computation,
exported method, production call site, sketch or proof change. This stage decodes bytes and adapts
facts to the bound law. It grants no authority.

```go
func decodeOnboardingFreeze(raw, file []byte) (approval.OnboardingAction, error)
func matchOnboardingFreeze(a approval.OnboardingAction, row OnboardingActionRow, stale bool) error
```

1. Start with `a, err := approval.DecodeOnboardingAction(raw)` (host/approval/onboarding_action.go:316–340).
   On `if err != nil {` return the zero action and `fmt.Errorf("%w: %w", ErrOperatorInput, err)`. Preserve
   `approval.ErrOnboardingDecode` and validation errors separately. Never trim raw. Check
   `len(file) == 0 || len(file) > 65536`, then `!bytes.HasSuffix(file, []byte{10})`, then
   `a.Artifact != tag` with `tag := fmt.Sprintf("sha256:%x", sha256.Sum256(file))`. Use three private
   sentinels `errFreezeSize`, `errFreezeLF` and `errFreezeTag`, each wrapping `ErrOperatorInput`.
   Include `tag` in the tag error using `fmt.Errorf("%w: %s", errFreezeTag, tag)` so its mutant compiles.
   Return `a, nil` only after all checks. Discard the action on any error.
2. In match, set `current` to the negation of the OR of the six mismatches below. Use unsigned
   decimal for both identities (onboarding_actions.go:23–30,150). Pass `approval.OnboardingFacts`
   to `approval.OnboardingActionRefusal` (host/approval/onboarding_law.go:9–41). Use `Kind: a.Kind`, `TooLarge: false`,
   all preceding positive booleans true after successful decode, `IdentityCurrent: current` and
   `ConflictFree: !stale`. The proof facts are placeholders only for this inert comparison. Switch
   on the returned `class`. Use `case "":` for nil, `case "conflict":` for
   `&approval.OnboardingRefusalError{Class: class, Err: ErrOperatorConflict}` and `default:` for
   `&approval.OnboardingRefusalError{Class: class, Err: ErrOperatorInput}`. Only the law picks precedence.
   Keep each edit literal intact after gofmt. Group keyed fields on a line to avoid alignment padding.

**New test** `func TestOnboardingFreeze(t *testing.T)` in the existing fixture file. Register `F2`
and `F3` with every leaf below (V76–V78). Each name is relative to `TestOnboardingFreeze/`. Use a fresh
`openTestCredentials(t)` file per leaf, `testCtx(t)`, `onboardingDraftFixture(t, c, kind, 1)`, admission
via `RequestOnboardingDraft` at 1000 and a checked `ReadOnboardingAction` by request ID at 1001.
Require generation 1 and expiry 1600. Keep the expected ID separate from the decoded ID.
No sleeps or wall-clock decisions.

Use profile-propose unless specified. For each F2 length or LF change, independently recompute
`Artifact` over the exact test file, encode with `approval.CanonicalOnboardingAction` and require a
successful strict round trip before the helper call. Use LF last for both nonempty size boundaries.
For tag alone change one non-LF byte and keep the original valid envelope. For F3 start with a valid
pair. Change only the named fact. Change ID or clean absolute store on the envelope and re-encode.
Change kind alone to preset-create, device alone, inode alone or target alone on the **draft request**
before admission. Keep the profile envelope unchanged in those four cases. Check the resulting draft
and envelope differ only in the intended identity component. Use the admitted row's actual input digest
later. Keep both high bits set. Pass stale true only for `stale` and `identity-stale`.

Require `errors.Is` for every sentinel and `errors.As` for `*approval.OnboardingRefusalError` with
the exact class where specified. For each F2 refusal require ErrOperatorInput and exactly its
size, LF or tag cause. On success
compare the full decoded value with the independently decoded fixture and require match nil for
current work. Keep setup separate from the assertion. A setup failure earns no kill.

### a1 guard-to-witness map

All edits in this table hit **new a1 literals**, none at HEAD. Edit only the specified expression
or line in the named helper. Each arrow is a separate disposable run. Require the named child and
its own row diagnostic. Together these cover both return paths of decode and every match arm.
There is no SQL predicate in a1.

| Child | Guard and required result | Independent one-line edits |
|---|---|---|
| F2/max | 65,536 bytes including LF pass and preserve the action | `len(file) > 65536` → `len(file) >= 65536` |
| F2/over | 65,537 bytes yield size | `len(file) > 65536` → `len(file) > 65537` |
| F2/empty | Empty yields size even though LF is absent. The safe suffix check would give LF | `len(file) == 0` → `false` |
| F2/lf | Nonempty without LF, correct tag, yields LF | `!bytes.HasSuffix(file, []byte{10})` → `false` |
| F2/tag | Wrong raw SHA with LF intact yields tag | `a.Artifact != tag` → `false` |
| F3/trailing | Append one space to raw. Require input and ErrOnboardingDecode | `approval.DecodeOnboardingAction(raw)` → `approval.DecodeOnboardingAction(bytes.TrimSpace(raw))`. Separately `if err != nil {` → `if err != nil && false {` in decode |
| F3/shape | Canonically encode an empty Review. Require input and class `review`, no ErrOnboardingDecode | In the decode error return replace `fmt.Errorf("%w: %w", ErrOperatorInput, err)` with `ErrOperatorInput` |
| F3/id | Different valid action ID gives input, class identity | `a.ID != row.ID` → `false` |
| F3/kind | Other admitted kind gives input, class identity | `a.Kind != row.Kind` → `false` |
| F3/store | Different clean store gives input, class identity | `a.Store != row.Store` → `false` |
| F3/device | Different device gives input, class identity | `strconv.FormatUint(a.DestinationID.Dev, 10) != row.DestDev` → `false` |
| F3/inode | Different nonzero inode gives input, class identity | `strconv.FormatUint(a.DestinationID.Ino, 10) != row.DestIno` → `false` |
| F3/target | Different plain basename gives input, class identity | `a.Target != row.Basename` → `false` |
| F3/identity-stale | ID mismatch plus stale gives identity and input, never conflict | `IdentityCurrent: current` → `IdentityCurrent: current \|\| stale`. Separately in default `Err: ErrOperatorInput` → `Err: ErrOperatorConflict` |
| F3/stale | Matching identity plus stale gives class conflict and ErrOperatorConflict | `ConflictFree: !stale` → `ConflictFree: true`. Separately `case "conflict":` → `case "gone":` |
| F3/profile-propose, F3/preset-create | Each valid pair passes both helpers with its own kind | `case "":` → `case "gone":`. Separately `Kind: a.Kind` → `Kind: ""` and decode's `return a, nil` → `return approval.OnboardingAction{}, nil` |

Use green control, one edit, named red, restore byte-for-byte with SHA-256 and line count, green rerun.
Use a disposable copy for **every** edit. No compile-only kill, skip, timeout, panic or unrelated red.
Run the exact child with separate anchored slash components, e.g.
`go test -count=1 -timeout 280s -json -run '^TestOnboardingFreeze$/^F2$/^empty$' ./host/store`.
Check its pass or fail event and diagnostic. Record each edit independently.

### S2b8a1 fences

**Executor.** Apply Run contract and fences verbatim, including the pin, isolated environment,
`set -eo pipefail`, clean tree, empty gofmt output, G and all earlier families. No git writes.
Save cumulative green files under `.snap/S2b8a1/<repo path>`. Use the JSON executor fence below.
Capture each gate's JSON before the next call overwrites `result`.

```sh
gofmt -l host/store/onboarding_freeze.go host/store/onboarding_freeze_test.go
go vet ./host/approval ./host/store
GOOS=linux go vet ./host/approval ./host/store
go test -count=1 -timeout 600s -run '^$' ./host/approval ./host/store ./host/lawratchet ./host/verifygate
go test -count=1 -timeout 280s ./host/lawratchet
bash scripts/semantic_share.sh --check
onboarding_gate TestOnboardingProof ./host/approval
onboarding_gate TestOnboardingDerivationLaws ./host/store
onboarding_gate TestProductionContextRoots ./host/store
onboarding_gate TestOnboardingSchema ./host/store
onboarding_gate TestOnboardingTransitionLaw ./host/store
onboarding_gate TestProfilePreviewLaws ./cmd/ailang-worldd
onboarding_gate TestOnboardingMigration14 ./host/store
onboarding_gate TestOnboardingQueueLaws ./host/store
onboarding_gate TestOnboardingCapacity ./host/store
onboarding_gate TestOnboardingQueue ./host/store
onboarding_gate TestOnboardingFreeze ./host/store
onboarding_gate TestCredentialsSchemaMatchesCanonicalDDL ./host/store
onboarding_gate TestOperatorSchema10 ./host/store
onboarding_gate TestNoNewDeadlineFreeStoreReads ./host/store
onboarding_gate TestProductionGoSurface ./host/store
onboarding_gate TestOperatorPrune ./host/store
onboarding_gate TestOperatorTerminalExclusion ./host/store
onboarding_gate TestOperatorAdmissionBoundaries ./host/store
onboarding_gate TestOperatorReconnect ./host/store
onboarding_gate TestOperatorDuplicateTap ./host/store
onboarding_gate TestOperatorActionLifecycleLaw ./host/store
onboarding_gate TestOperatorSchema10Constraints ./host/store
onboarding_gate TestOperatorClaimBeforeExpiry ./host/store
onboarding_gate TestOperatorClaimRace ./host/store
onboarding_gate TestOperatorCancelConfirmed ./host/store
onboarding_gate TestOperatorDerivationLaws ./host/store
onboarding_gate TestOperatorOperationIDLaw ./host/store
onboarding_gate TestNarrowChildrenUpgradeFromV12 ./host/store
onboarding_gate TestOperatorEpisodeOwnerReadSchema ./host/store
```

For each root and each due child require exactly one JSON pass and no skip or fail. For example,
immediately after the freeze gate use this check with the machine plan at `$j`.

```sh
names=$(jq -ce '[.milestones[] | select(.id=="S2b8a1") | .required_families[] |
  select(startswith("TestOnboardingFreeze/"))] | select(length==19)' "$j")
printf '%s\n' "$result" | jq -se --argjson names "$names" '
  . as $events | all((["TestOnboardingFreeze"] + $names)[];
    . as $n | [$events[] | select(.Test==$n and
      (.Action=="pass" or .Action=="skip" or .Action=="fail")) | .Action] == ["pass"])'
```

**Controller outside the sandbox.** Refresh collisions, pin and hash the runner. Define
`named-s2b8a1` as all of `named-s2b7c` plus TestOnboardingFreeze, F2, F3 and all 17 leaves above.
Retain all eight approval families, queue read/expiry/admit/retry/contention/taps including max-clock,
and capacity operator C1–C6 and onboarding including the raced children. On clean base require the
missing freeze names with Queue and Capacity positive. Require the candidate identities again under
`go test -race -count=1 -json -run '^TestOnboarding' ./host/store` for the store onboarding set.
The a1 commit fence includes the full S2b′ exit union. Use the v13 reader for older-reader.

```sh
"$S/outside-s2.sh" "$TREE" named-s2b8a1 named-s2a8 v4-parity v4-parity-store context-roots approval store lawratchet semantic-share fmt vet vet-linux compile pure-approval no-mint-judge no-exec-site no-onboarding-caller build-pair verify_ail verifygate ripple authority daemon cmdworldd older-reader race broker-guard boundary build all
```

Keep the scan-only controls from G, E1(d) and E8(d). Review the production diff and scan the clean
candidate including new files. Ignore line comments. Require the V4 call at surface_operator.go:297,
one declaration each for ReadOnboardingAction and RequestOnboardingDraft and **zero** FreezeOnboardingDraft
occurrences at a1 (V79). Reject every other use, including method values, any route and sibling SQL
outside store. In separate scan copies inject `var _ = (*store.Credentials).RequestOnboardingDraft`
and the same line with `FreezeOnboardingDraft` into host/daemon/surface_operator.go. Demand the exact
hit even for the absent method. Never build scan copies. Run `build-pair` now for both existing
methods. In a separate disposable tree rename only the declarations to private probe names, require
`go build ./host/daemon ./cmd/ailang-worldd` green, then inject each old method value independently
and require a build failure naming it. From a2 require the freeze declaration exactly once and add
it to the pair. Keep the static positive controls and injected violations for pure-approval,
no-mint-judge and no-exec-site. Label sandbox socket, lock or permission failures
**UNINFORMATIVE UNDER SANDBOX**.

### Remaining owners

**S2b8a2** owns the E1(a) production CAS under E11(b). Keep a1 green. Add
`func (c *Credentials) FreezeOnboardingDraft(ctx context.Context, id string, generation int64, inputDigest [32]byte, raw, file []byte, challenge [32]byte, now int64) (OnboardingActionRow, error)`.
Require `c.onboardingAccess(ctx)`, a locked writer and the a1 decoder before BeginTx. Compute
`sha256.Sum256(raw)` only after strict decode. F1 must compare to `approval.OnboardingSignatureDigest(a)`
and independently hashed canonical bytes (V67–V69). In one transaction with deferred rollback
scan by expected `id` and check `row.Store` against the lock. First refuse an already swept
expired row with ErrOperatorExpired. Then pass the row and actual stale fact (non-draft,
generation mismatch or input digest mismatch) to match. Preserve identity before conflict.
Only after match succeeds check draft time. Reject before creation with ErrOperatorInput
and at expiry or later with ErrOperatorExpired. This keeps both expiry checks observable.
Never extend the deadline. Perform a guarded UPDATE via private `freezeOnboardingCAS`, reread by
ID on tx and commit only on success. Never call c.db inside tx or invoke an exported onboarding
method from production. Replay the a1 cases through the method as well, using stale generation 0
for the double fault. Include a closed-DB control after setup for invalid file sizes. Require
the same input cause before SQL. Preserve the typed distinction between identity and conflict.

* **R1** children `no-deadline`, `v13`, `missing` require ErrNoDeadline, OlderCredentialsStoreError
  (Version 13, Need 14) and ErrOperatorMissing. Use V77's real old writer pattern. HEAD
  onboarding_actions.go:33 `err != nil` → `err != nil && false`, :36 `c.version < onboardingVersion`
  → `c.version < 13` and :48 `err = ErrOperatorMissing` → `err = sql.ErrNoRows` independently.
  In `read-only` require ErrOperatorInput on a lockless reader. In `foreign` insert a draft with
  a different clean store and matching envelope on an isolated fixture. Require ErrOperatorInput.
  New edits in the nil-lock return and path check respectively, `ErrOperatorInput` → `ErrOperatorConflict`
  and `row.Store != c.lock.dbPath` → `false`.
* **F1** children `profile-propose` and `preset-create` check the returned and reopened requested
  row at 1599. Compare exact file including LF, envelope, independent SHA-256 of raw, challenge,
  original draft fields, 1000/1600, generation 2 and NULL proof, owner and terminal fields.
  Mutate caller buffers and returned slices independently. Check unaffected copies and reread after
  mutating read slices. At 1600 require projected expiry and retained review. New a2 UPDATE argument
  `file` → `file[:len(file)-1]` and `generation = generation + 1` → `generation = generation`.
* **F4** children `generation`, `digest`, `second` and `cancelled` require typed conflict, including
  a second attempt at the current revision. `expiry` at 1600 refuses even unswept, `early` at 999
  refuses, `last` at 1599 succeeds. In `swept` commit a sweep at 1600 and require ErrOperatorExpired.
  Pin the Go prechecks separately. Require match's conflict class on each stale refusal, so a
  zero-row SQL conflict cannot substitute. In new stale computation change `row.State != "draft"`,
  `row.Generation != generation` and `!bytes.Equal(row.InputDigest, inputDigest[:])` to `false`
  separately. Kill on second, generation and digest respectively. For swept, expiry and early
  change `row.State == "expired"` → `false`, `now >= row.ExpiresAt` → `now > row.ExpiresAt` and
  `now < row.CreatedAt` → `false` separately. Check unchanged raw rows on refusal. Also drive the actual
  CAS helper inside rolled-back test transactions bypassing Go prechecks. Require ErrOperatorConflict
  on zero changes and success on a matching control. This witnesses the changed-one guard **now**.
  Independent new a2 WHERE edits, in child order where applicable, are `generation = ?` →
  `generation >= ?` with 0, `input_digest = ?` → `input_digest IS NOT NULL AND ? IS NOT NULL`
  with a flipped byte, `state = 'draft'` → `state IN ('draft','cancelled')` with an unfrozen
  cancelled row at its current revision (specific transition abort instead of conflict),
  `expires_at > ?` → `expires_at >= ?` and `created_at <= ?` → `created_at <= ? + 1`.
  In `key` bind an absent ID against one otherwise matching draft. Change `id = ?` → `id <> ?`
  in the UPDATE. Also change `return operatorChangedOne(res, err)` → `_, _ = res, err; return nil`
  there and require the raw zero-change assertion to fire. Test every added guard before closing a2.

**S2b8a3** owns E1(a)'s final witness F5. Test only. `F5/race` uses `raceTwo("race", first, second)`,
one writable handle, distinct challenges, separate deadline contexts and the same revision. Demand one success, one typed
ErrOperatorConflict and one durable requested row matching the winner. `F5/ignore` installs a
fixture-only BEFORE UPDATE trigger with `RAISE(IGNORE)` on an otherwise valid freeze. Demand typed
conflict and unchanged original bytes on reread. Repeat the a2 changed-one edit on this child in
`freezeOnboardingCAS` only. Leave operator_cas.go:168 alone.

**S2b8b** owns F6 and E3(a) alone. Extend `TestOnboardingTransitionLaw/sites` and `/abort` as in
E6 (V80–V81). Walk all production store Go files including package constants. Normalize SQL literals.
Reject unfamiliar DML including REPLACE. Require exactly one draft INSERT, keyed sweep and keyed
freeze. Check both UPDATEs select one primary key. Compare exact edges and **true** parsed values.
Append `const strayWrite = "UPDATE onboarding_actions SET state='running'"` to onboarding_freeze.go.
Separately change a2's freeze SET `state = 'requested'` → `state = 'failed'`, then independently its
WHERE `id = ?` → `id <> ?`. Require the site diagnostic each time. Keep both orientations of E6's
two-draft UPDATE, the specific illegal transition error and both rows unchanged inside tx before
rollback. HEAD onboarding_schema.sql:56 `RAISE(ABORT,` → `RAISE(FAIL,` must expose a changed legal
prefix in one orientation. No run adds a sketch law. E5(c) stays conditional on any future law
addition with all three pinned legs, verify_ail and verifygate. Each later named leg extends its
predecessor with the machine plan families. Run the full union again at S2b8b.

### Premises found false

* F3's `row.DestinationID.Dev`, `row.DestinationID.Ino` and `row.Target` do not compile on a stored
  row. Use the decimal strings and Basename above (V74–V75). Keep IdentityCurrent (V71).
* Queue has inline reopen examples and a local raw-read closure. Reuse the underlying
  package functions (V77–V78).
* The old a/b family lists and S2b′ membership omit landed work. Carry the S2b7c set forward
  and include S2b7c in S2b′ (V82). The operatorChangedOne citation still holds (V72).

### Verification log · E12

Commands at V60, output excerpted. Run V67–V78 in `host/store/`, others at root. Set
`M=design_docs/planned/w-ui-profile-propose-and-presets-s2b-sprint-plan.md` and
`J=design_docs/planned/sprint_w-ui-profile-propose-and-presets-s2b.json`. Counts are added/deleted
unless labelled otherwise. No Go gates or mutant kills claimed.

| ID | Command | Observed |
|---|---|---|
| V60 | `git rev-parse HEAD origin/dev; git log --merges --oneline -n 8` | Both 6d5a652bb5efbf8df3b55748a217faf3327483f7. In order 6d5a652b record, bd0a10f2 #1063 S2b7c, 5862f629 record, 8a7581ae #1059 S2b7b, 5e81e9b1 record, faf331b6 #1056 S2b7a, f07c7c78 record, d13bd825 #1053 S2b6. |
| V61 | `git show HEAD:"$M" \| sed -n '747,749p;783,785p;828,830p;877,880p'` | E8 84/141, E9 104/≈116, E10 all test 48 + ≈7 + 72 = ≈127 and 72 + 22 + 3 = 97, E11 repeats 97. |
| V62 | `git diff --numstat faf331b6^1 faf331b6; git rev-parse 34fc295e:host/store faf331b6:host/store` | Outside planned, onboarding_actions.go 93/0 and onboarding_actions_test.go 157/0. Both store trees ad5cbd40… |
| V63 | `git diff --numstat 8a7581ae^1 8a7581ae; git rev-parse afba0e12:host/store 8a7581ae:host/store` | Outside planned, onboarding_actions_test.go 169/0 and onboarding_freeze_test.go 69/0. Both store trees 1351a305… |
| V64 | `git diff --numstat bd0a10f2^1 bd0a10f2; git rev-parse d62f7e2d:host/store bd0a10f2:host/store` | Outside planned, onboarding_actions_test.go 13/20 and onboarding_capacity_test.go 188/0. Both store trees 30dd49a1… |
| V65 | `for m in 011f0973 80fadb44 b9bb9282 a26e689d cf14a3d9 d13bd825 faf331b6 8a7581ae bd0a10f2; do git diff --numstat "$m^1" "$m" -- . ':!design_docs/planned/**' \| awk -v m="$m" '{if ($3 ~ /_test.go$/) t+=$1+$2; else p+=$1+$2}END{print m,p+0,t,p+t}'; done` | Production/test/total in order 76/149/225, 91/145/236, 20/230/250, 63/158/221, 53/160/213, 88/162/250, 93/157/250, 0/238/238, 0/221/221. |
| V66 | `git diff --numstat d13bd825 HEAD -- host/store` | Actions 93/0, actions test 319/0, capacity test 188/0, freeze test 69/0. |
| V67 | `nl -ba ../approval/onboarding_action.go \| sed -n '51p;59,60p;316,341p'` | 51 MaxOnboardingActionBytes = 128 << 10. 60 var ErrOnboardingDecode = errors.New("approval: onboarding action is not strict canonical JSON"). 316 func DecodeOnboardingAction(b []byte) (OnboardingAction, error). 318 wraps the sentinel before Validate. 337–340 exact bytes then a.Validate(). |
| V68 | `nl -ba ../approval/onboarding_action.go \| sed -n '123,133p;262,269p'` | 125 func CanonicalOnboardingAction(a OnboardingAction) ([]byte, error). No validation, HTML escaping off, final LF trimmed. 262–269 shape checks tag syntax, empty Review and canonical size. |
| V69 | `nl -ba ../approval/onboarding_action.go \| sed -n '343,353p'` | 344 func OnboardingSignatureDigest(a OnboardingAction) ([32]byte, error). Validate, encode, return sha256.Sum256(c), nil. |
| V70 | `nl -ba ../approval/onboarding_action.go \| sed -n '72,96p;135,145p;167,182p;231,232p;249,255p;277p;298p'` | 73–75 OnboardingFileID Dev/Ino uint64. 82–95 ID, Kind, Store, DestinationID, Target, Artifact, Review. 136–145 *OnboardingRefusalError has Class string, Err error and Unwrap. 167–182 verdict calls the law. 231 clean absolute store, 249 nonzero inode, 251–255 kind suffix, 277/298 intent binds target. |
| V71 | `nl -ba ../approval/onboarding_law.go; nl -ba onboarding_derive_drift_test.go \| sed -n '26,38p'` | 9–17 OnboardingFacts, Kind string, rest bool. 27 func OnboardingActionRefusal(f OnboardingFacts) string. 28–41 first failed fact in order SchemaOK/schema, StringsOK/strings, IDOK/id, Kind/kind (profile-propose or preset-create), BindingOK/binding, PathsOK/paths, ArtifactOK/artifact, IntentOK/intent, ReviewOK/review, !TooLarge/size, PasskeyOK/format, Admitted/admission, DigestBound/digest, LifetimeOK/lifetime, ApproverOK/approver, AssertionOK/assertion, CounterOK/counter, IdentityCurrent/identity, ConflictFree/conflict. Empty string on success. Derivation replay 26–38 picks onboardingActionRefusal, floor 41. |
| V72 | `nl -ba operator_cas.go \| sed -n '168,180p'; grep -n operatorChangedOne onboarding_actions.go; nl -ba operator_actions.go \| sed -n '14,20p'` | 168 func operatorChangedOne(result sql.Result, err error) error. Propagates execution and RowsAffected errors, n != 1 gives ErrOperatorConflict. Sweep :91 calls it with result, err. Operator sentinels :15–19 Input, Conflict, Capacity, Missing, Expired. |
| V73 | `nl -ba onboarding_schema.go; nl -ba onboarding_schema.sql \| sed -n '2,44p'` | Go :5 version 14, :7 embed. SQL :3–13 id PK, operation_id unique, two kinds, store, dest_dev/dest_ino unsigned decimal TEXT, basename. :14–20 input BLOB 1..131072, input_digest length 32, created_at positive integer, expires_at +600, generation >0, ten states. :21–24 envelope BLOB 1..131072, digest and challenge length 32, artifact BLOB 1..65536. :25–40 assertion/approved_by/confirmed_at, owner/owner_generation, terminal_at. Review quartet all NULL or all present, absent for draft and required for requested, proof trio linked and absent for both. Owner and terminal linked to state. :42–44 active target unique while terminal_at NULL, pending index. |
| V74 | `nl -ba onboarding_actions.go \| sed -n '18,63p'; nl -ba onboarding_queue.go \| sed -n '22,25p'` | 18–30 onboardingColumns and OnboardingActionRow. DestDev, DestIno, Basename strings. Input/InputDigest []byte. CreatedAt/ExpiresAt/Generation int64. Envelope/Digest/Challenge/Artifact/Assertion sql.Null[[]byte], ApprovedBy/Owner NullString, ConfirmedAt/OwnerGeneration/TerminalAt NullInt64. 32–39 onboardingAccess deadline then version, Need onboardingVersion. 42–50 scanOnboardingAction reads all 23 in order, maps ErrNoRows to ErrOperatorMissing. 54–62 ReadOnboardingAction(ctx context.Context, id string, now int64) (OnboardingActionRow, error) reads by id, projects expired and TerminalAt = ExpiresAt without writing. Queue :23–24 draft/requested/confirmed due at expires <= now. |
| V75 | `nl -ba onboarding_actions.go \| sed -n '98,127p;135,143p;150p;169,180p'` | 104–109 OnboardingRequest has DestinationID and Target. :112 RequestOnboardingDraft(ctx context.Context, r OnboardingRequest, now int64) (OnboardingActionRow, error). :116–126 ID, closed kind, inode, plain basename, lock/path, time and input guards. :135–143 BeginTx, rollback, sweep, retry. :150 strconv.FormatUint base 10. :170–173 draft generation 1, now+600. :180 Commit. |
| V76 | `wc -l onboarding_freeze_test.go; nl -ba onboarding_freeze_test.go` | 69 lines. :14–22 onboardingDraftFixture(t *testing.T, c *Credentials, kind string, n int) onboardingFixture. :24–55 request, locked store, Dev 2^63, Ino 2^63+1, LF file, challenge [32]byte, raw tag and both intents. :57–63 canonical envelope and strict round trip. :64–67 framed inputDigest [32]byte. |
| V77 | `nl -ba onboarding_actions_test.go \| sed -n '22,24p;59,65p;95,102p;182,210p;222,235p;334,345p;437,475p'; nl -ba onboarding_capacity_test.go \| sed -n '14,36p;137,159p'` | Queue :22. Read-only reopen :59–64, :222–235, :459–467. readRaw local :96, R1 writes :182–210, runPair local :334–344, taps :437–475. Capacity :14–34 package raceTwo(mode string, first, second func()) sequential or two ready then close(start) and join. :36 TestOnboardingCapacity. :137–159 v13 schema through narrowChildrenSQL, stamp, close raw and open writer. |
| V78 | `git grep -nE '^func (openTestCredentials\|testCtx\|operatorExec\|OpenCredentialsReadOnly\|rawDB\|setPositiveFixtureVersion)\(' -- '*.go'; nl -ba credentials.go \| sed -n '295,314p;390p'; sed -n '127,135p' credentials_test.go; sed -n '175,180p' mint_requests_test.go; sed -n '46,51p' operator_actions_test.go` | credentials_test.go:127 openTestCredentials(t testing.TB) temp file and cleanup. mint_requests_test.go:175 testCtx(t *testing.T) minute deadline. operator_actions_test.go:46 operatorExec(t *testing.T, c *Credentials, query string, args ...any) calls c.db.Exec. credentials.go:295–307 writer lock, :314 OpenCredentialsReadOnly(path string) (*Credentials, error) no lock, :390 one connection. schema_version_test.go:169 rawDB and :297 setPositiveFixtureVersion. |
| V79 | `git grep -nE 'func TestOnboardingQueue\(\|TestOnboardingFreeze\|FreezeOnboardingDraft\|errFreeze(Size\|LF\|Tag)\|decodeOnboardingFreeze\|matchOnboardingFreeze\|freezeOnboardingCAS\|strayWrite' -- '*.go'; git grep -nE 'FreezeOnboardingDraft\|ReadOnboardingAction\|RequestOnboardingDraft\|\.RequestOperatorAction\(' -- '*.go' ':!*_test.go'; git ls-files 'host/store/onboarding*'` | First only onboarding_actions_test.go:22 TestOnboardingQueue. Second only surface_operator.go:297 wr.RequestOperatorAction and onboarding_actions.go:53–54,111–112 comments and declarations for ReadOnboardingAction and RequestOnboardingDraft. 12 store files including onboarding_freeze_test.go and onboarding_transition_drift_test.go, no onboarding_freeze.go. |
| V80 | `nl -ba host/store/onboarding_schema.sql \| sed -n '45,68p'; git grep -nEi '(insert into\|update\|replace into\|delete from) onboarding_actions' -- 'host/store/*.go' ':!*_test.go'; nl -ba host/store/onboarding_actions.go \| sed -n '87,92p;170,173p'` | DDL :45–56 BEFORE UPDATE OF state, draft permits requested, failed, expired, cancelled. :56 SELECT RAISE(ABORT, 'onboarding: illegal state transition'). :58–63 immutable review when OLD.artifact IS NOT NULL. :64–68 immutable id through expires_at. DML hits only actions :88–90 keyed expiry UPDATE for three due states and :170–173 draft INSERT RETURNING. Freeze UPDATE due a2. |
| V81 | `nl -ba host/store/onboarding_transition_drift_test.go \| sed -n '16,32p;67,75p;89,125p;128,145p'; sed -n '33,34p' design_docs/semantic-laws.json` | TestOnboardingTransitionLaw :16, sketchtest.Pick :19. seen stores line numbers :31. row.Want.(bool) :71. :89–124 fixture INSERT, UPDATE, exact illegal transition error (1811), changed-one check and 200 executions. onboardingTransitionFixture :128. Inventory :33–34 binds refusal and transition to sketches/onboarding.ail. |
| V82 | `git show HEAD:"$J" \| jq -c '.sub_sprints["S2b′"].milestones, (.milestones[-3:][] \| [.id,.estimated_increment,.estimated_cumulative,.required_families[14:]])'` | S2b′ [S2b7a,S2b7b,S2b8a,S2b8b]. S2b7c 97/1771 includes contention, taps, C5 and C6. S2b8a 224/1995 and S2b8b 142/2137 omit those four. |
| V83 | `git grep -nE 'modes :=\|max-clock\|\[\]string\{"v4-first"\|t.Run\("(C5\|C6\|admit\|retry\|contention\|taps\|onboarding)"' -- host/store/onboarding_{actions,capacity}_test.go; sed -n '78,86p' host/approval/onboarding_action_test.go` | Actions :182 admit, :246 A2/max-clock, :284 retry, :344 sequential/race, :345 contention, :437 taps. Capacity :193 C5, :221 C6, :233 onboarding, :259 v4-first/onboarding-first/race. Proof registers envelope, intent, decode, confirm, crosskind, binding, recheck, silent. |
| V84 | `git show HEAD:"$J" \| jq -c '.runner.legs, (.milestones[-2:][] \| [.id,.file_budgets])'` | Runner list goes from named-s2b7b to named-s2b8a and named-s2b8b. S2b8a freeze +92/0, test +132/0. S2b8b transition test +142/0. |
| V85 | `jq -e . "$J" >/dev/null` then `jq -c '.milestones[-4:][] \| [.id, ([.file_budgets[] \| .added+.deleted] \| add), .estimated_cumulative, (.required_families \| length)]' "$J"` | Valid, rc 0. File sum / cumulative / families for S2b8a1 210/2314/42, a2 221/2535/61, a3 85/2620/64, b 199/2819/66. |

## S2b8a1 result, judge r1 and amendment E13 (controller, iteration 549)

**S2b8a1 landed at 219 of 250** (+219/−0: new `onboarding_freeze.go` +57, `onboarding_freeze_test.go` +162), 1.04× its
210 plan (production 57 against 55, test 162 against 155). Every E12 a1 witness is present, so the 225 stop rule did
not apply. **S2b′ closes at 928 of 1,000** (709 + 219). The outside landing union was green apart from `daemon` and `cmdworldd`, which timed out under
host load of 65–118 from an unrelated job (the same `daemon` leg also timed out on the base `6d5a652b`); the
`all` leg was stopped, and PR CI is the full-suite gate. S2b″ opens at zero on this tip once CI is green. Executor codex `gpt-6.2-sol`, one run of 863 s, `STATUS: DONE`. New: private
`decodeOnboardingFreeze(raw, file)` (strict decode, then size, LF and tag, each a distinct sentinel wrapping
`ErrOperatorInput`) and `matchOnboardingFreeze(a, row, stale)` (six identity comparisons on the stored row's decimal
device/inode and basename, handed to `approval.OnboardingActionRefusal` as `IdentityCurrent`/`ConflictFree`); test
`TestOnboardingFreeze` with `F2` (`max`, `over`, `empty`, `lf`, `tag`) and `F3` (`profile-propose`, `preset-create`,
`trailing`, `shape`, `id`, `kind`, `store`, `device`, `inode`, `target`, `stale`, `identity-stale`). No SQL, access
check, clock, exported method or production caller; `FreezeOnboardingDraft` still absent.

One executor deviation, adjudicated: the LF refusal reports the trailing byte count. The executor added it after its
first LF mutant failed to compile (`"bytes" imported and not used`); it keeps the plan's LF literal mutable and gives
a real diagnostic. It changes no refusal class or sentinel, so no witness is owed for it.

- **Judge r1** (Agent `sonnet`, own slot at `2614de54`): **PASS 92, 0 blocking** (fidelity 23, gates 20, mutation 22,
  size 14, safety 13). It re-ran all 21 distinct plan-named edits from E12's map, each killed on its named child's own
  assertion (`onboarding_freeze_test.go:136`, `:144`, `:148`, `:203`, `:206`, `:211`, `:217`, `:225`), plus ten of
  its own: seven killed (decode wrap replaced, LF refusal wrapping the size sentinel, bare default refusal,
  `ReviewOK: false`, `Admitted: false`, `TooLarge: true`, device compared against the inode), two equivalent (a
  hard-coded valid kind; a tautological extra conjunct), one survivor (N1 below).
- **N1, reproduced by the controller** (disposable copy of `2614de54`): moving the strict decode after the size and LF
  checks (the only compilable reorder, since the tag check reads the decoded artifact) leaves `TestOnboardingFreeze`
  green, rc 0 with 20 PASS; restore byte-identical, rerun rc 0. No leaf pairs a bad envelope with a bad file, so
  E12's "start with decode" has no witness. Both refusals wrap `ErrOperatorInput`, so only the cause on a double fault
  changes.

**E13 (binds S2b8a3; no change to any other run).**
- (a) **Decode-first witness.** S2b8a3 adds one leaf `TestOnboardingFreeze/F3/order`: a trailing-space envelope (as
  `F3/trailing`) with an empty file must return `ErrOnboardingDecode` and must not match `errFreezeSize`. Kill: in
  `decodeOnboardingFreeze`, move the decode block below the LF check (N1's form). ≈+8 test lines, so S2b8a3 plans
  ≈93 and S2b″ ≈513 of 1,000. It sits in a3 rather than a2 so a2 keeps its 221 against the 225 stop rule; a2 does
  not edit the decoder.
- (b) **No witness owed** for the judge's two equivalent mutants (above) or for the LF diagnostic's byte count.
- (c) **Machine plan.** Milestone `S2b8a1` records what landed; milestone `S2b8a3` gains the `F3/order` family and
  mutant and ≈8 test lines; `.controller_amendments[]` gains E13.

## S2b8a2 result, judge r1 and amendment E14 (controller, iteration 550)

**S2b8a2 landed at 250 of 250** (+250/−0: `onboarding_freeze.go` +59, `onboarding_freeze_test.go` +191), 1.13× its
221 plan (production 59 against 63, 0.94×; test 191 against 158, 1.21×). Every E12 a2 witness is present, so the 225
stop rule (which applies only while witnesses remain) did not bind; the executor reports a 286-line first draft that it
compressed through shared setup and table-driven clocks without dropping a leaf. **S2b″ stands at 250 of 1,000.**
Executor codex `gpt-6.2-sol`, one run of 1,135 s, `STATUS: DONE`. New: exported
`FreezeOnboardingDraft(ctx, id, generation, inputDigest, raw, file, challenge, now)` — access, nil lock
(`ErrOperatorInput`) and the a1 decoder before `BeginTx`; `sha256(raw)` after decode; keyed scan on the tx; foreign
store (`ErrOperatorInput`) and swept `expired` (`ErrOperatorExpired`) first; the stale fact (non-draft, generation or
input-digest mismatch) handed to `matchOnboardingFreeze`, so identity precedes conflict; then `now < created_at`
(`ErrOperatorInput`) and `now >= expires_at` (`ErrOperatorExpired`); private `freezeOnboardingCAS` UPDATE (SET
`requested`, envelope, digest, challenge, artifact, `generation + 1`; WHERE id, `draft`, generation, input digest,
`expires_at > ?`, `created_at <= ?`) through `operatorChangedOne`; reread on the tx; commit. Tests: `F1`
(`profile-propose`, `preset-create`), `F4` (`generation`, `digest`, `second`, `cancelled`, `expiry`, `swept`, `early`,
`last`, `key`, including the direct CAS drive in rolled-back transactions) and `R1` (`no-deadline`, `v13`, `missing`,
`read-only`, `foreign`), plus method replays inside the a1 F2/F3 leaves. No production caller (declaration once,
private helpers referenced only in their own file).

- **Judge r1** (Agent `sonnet`, own slot at `d5358005`): **PASS 91, 0 blocking** (fidelity 24, gates 20, mutation 23,
  size 11, safety 13). It re-ran all 20 plan-named R1/F1/F4 edits, each with a literal match and each failing on its
  own child's assertion (`onboarding_freeze_test.go:297`, `:363`, `:369`, `:385`, `:413`, `:418`), plus ten of its
  own: `sha256(raw)` → `sha256(file)`, challenge ← digest, `generation + 2`, both refusal-sentinel swaps,
  `return row, tx.Commit()` → `return row, nil`, `state = state`, swept `&& false` (all assertion kills), and two it
  read as timeout kills (below). No survivors.
- **Controller reproduction** (disposable copy of `d5358005`, `-run '^TestOnboardingFreeze$/^F4$/^key$'`): control
  rc 0; UPDATE `WHERE id = ?` → `WHERE id <> ?` rc 1 at `onboarding_freeze_test.go:363` ("F4/key direct CAS: want …
  conflicts …, got <nil>"); restore byte-identical (sha256 `6657f891…`), rerun rc 0.
- **Correction to the judge's "weak kill" reading.** Rereading through `c.db` instead of the tx is an **assertion**
  kill, not a hang: on the single child `F1/profile-propose` it fails in 62 s at `:297` with `err=context deadline
  exceeded`, because the store has one connection and `testCtx` carries a one-minute deadline. The judge's five-minute
  figure was the whole `TestOnboardingFreeze` with every leaf waiting its minute. The deleted `defer tx.Rollback()`
  mutant was not re-run; it has the same single-connection shape.

**E14 (binds the first production caller and S2b8a3).**
- (a) **Row on commit error.** `FreezeOnboardingDraft` ends `return row, tx.Commit()`, like `RequestOnboardingDraft`
  (`onboarding_actions.go:182`), so a failed commit returns a populated row with a non-nil error. Nothing calls either
  method yet. The first production caller (S2c or later) must treat any non-nil error as "no row" and must not read the
  returned row on error. No witness is owed now: a commit failure is not injectable in this fixture without a new seam.
- (b) **Re-measure.** S2b″ is 250 of 1,000. S2b8a3 stays as planned (≈93, test-only, F5 plus E13's `F3/order`) and
  S2b8b stays at 199, projecting ≈542 of 1,000. No re-split. S2b8a3 keeps the 225 stop rule and the 2.3× raced-test
  factor (E11(c)).
- (c) **Machine plan.** Milestone `S2b8a2` records what landed; `.controller_amendments[]` gains E14.

## S2b8a3 result, judge r1 and amendment E15 (controller, iteration 551)

**S2b8a3 landed at 84 of 250** (+82/−2, `onboarding_freeze_test.go` only), 0.90× its 93 plan. Test-only: no
production file changed. **S2b″ stands at 334 of 1,000.** Executor codex `gpt-6.2-sol`, one run of 424 s,
`STATUS: DONE`. New leaves in `TestOnboardingFreeze`:
- `F5/race`: one writable handle, two `FreezeOnboardingDraft` calls at generation 1 with distinct challenges and
  separate `testCtx` deadlines, through `raceTwo("race", …)`; exactly one success and one `ErrOperatorConflict` carrying
  the typed `conflict` class; exactly one row in the table, `requested`, generation 2, holding the winner's challenge
  and not the loser's; raw reread, `ReadOnboardingAction` and the winner's returned row all equal.
- `F5/ignore`: a fixture-only `BEFORE UPDATE … SELECT RAISE(IGNORE)` trigger in the leaf's own store; the freeze returns
  `ErrOperatorConflict` from `operatorChangedOne` and the raw row is unchanged; then the trigger is dropped and the same
  freeze succeeds (`requested`, generation 2), so the trigger is the only cause.
- `F3/order` (E13(a)): a trailing-space envelope with a nil file returns `ErrOnboardingDecode` and not `errFreezeSize`,
  through both `decodeOnboardingFreeze` and the method. It shares `F3/trailing`'s envelope edit and returns early, so
  no other F3 leaf's assertions change.

- **Executor mutants** (each in a disposable copy, control 0 / mutant 1 / restored 0): F5 `return
  operatorChangedOne(res, err)` → `_, _ = res, err; return nil` killed by `F5/ignore` at `:443`; E13 decode block moved
  below the LF check killed by `F3/order` at `:229`; two of its own on `F5/race` (stale match returns `row, nil`;
  CAS `generation = ? + 1`), both killed at `:404`.
- **Judge r1** (Agent `sonnet`, own slot at `a68aaf9b`): **PASS 94, 0 blocking** (fidelity 23, gates 20, mutation 24,
  size 14, safety 13). It re-ran both plan-named kills from the plan text (`:443`, `:229`) and ten of its own, all
  killed on their own child's assertion: `stale := false` (`:411`), stale returns `row, nil` (`:404`), zero challenge
  and `generation = generation` (`:423`), pre-update row returned without reread (`:428`), stale off plus a relaxed
  WHERE, `operatorChangedOne` → `ErrOperatorInput` and `_ = res; return err` (`:443`), the test trigger replaced by
  `SELECT 1` (`:443`), size check ahead of decode (`:229`). Stability: `-count=30` and `-race -count=10` on `F5` green.
- **Controller reproduction** (disposable copy of `a68aaf9b`, `-run '^TestOnboardingFreeze$/^F5$/^race$'`): control
  rc 0; `stale := …` → `stale := false && (…)` rc 1 at `onboarding_freeze_test.go:411` ("F5/race loser: want … (refusal
  class "conflict"), got store: operator action conflicts with existing work"); restore byte-identical (sha256
  `6657f891…`), rerun rc 0.

**E15 (binds S2b8b and any later change to the store's connection pool).**
- (a) **Which path the race exercises.** `OpenCredentials` sets `db.SetMaxOpenConns(1)` (`credentials.go:390`), so
  the two freeze transactions serialize and the loser always reads a `requested` row and fails at the Go stale check
  through `matchOnboardingFreeze` (typed `conflict`). It never reaches the keyed CAS. `F5/race` pins that class, which is
  stricter than F5's text asked. The CAS zero-change path is witnessed by `F5/ignore` (and by F4's direct CAS drive), so
  every freeze guard still has a witness. If the writable pool ever grows past one connection, the loser may take the
  CAS path and `F5/race` will fail at `:411` on the missing class: treat that as the pool change surfacing, not as a
  flake, and re-decide the assertion then. No witness is owed now.
- (b) **Re-measure.** S2b″ is 334 of 1,000. S2b8b stays at 199 planned (F6, E3(a)), projecting ≈533 of 1,000. No
  re-split. S2b8b is the last S2b″ run and closes it with the full landing union.
- (c) **Machine plan.** Milestone `S2b8a3` records what landed; `.controller_amendments[]` gains E15.

## S2b8b result, judges r1–r2 and amendment E16 (controller, iteration 552)

**S2b8b landed at 249 of 250** (+249/−0, `onboarding_transition_drift_test.go` only), 1.25× its 199 plan. Test-only:
no production file changed. **S2b″ closes at 583 of 1,000.** Executor codex `gpt-6.2-sol`, two runs (606 s, then a
408 s round-2 fix), both `STATUS: DONE`. `TestOnboardingTransitionLaw` gains two children:
- `sites` (F6 and E3(a)'s single-key half): `go/parser` walks every non-test Go file in `host/store`, including package
  and function-local constants and bodies, joins literal concatenations and resolves simple constant references
  (an unresolved identifier becomes `<dynamic>`). Every `onboarding_actions` DML is classified, and anything other than
  exactly the draft INSERT (`onboarding_actions.go:170`), the keyed expiry sweep (`:88`) and the keyed freeze
  (`onboarding_freeze.go:111`) fails, REPLACE, DELETE and UPSERT included. Each writer's exact edge set is compared and
  checked against a **true** parsed `onboardingTransitionAllowed` row. Each UPDATE must carry `id = ?` as a top-level
  AND conjunct, and `pragma_table_info` must report `id` as the sole primary key.
- `abort` (E3(a)): one CASE UPDATE over two fresh drafts, one legal `draft → expired` with `terminal_at` and one
  forbidden `draft → draft` self-loop, in both orientations. It requires the exact 1811 transition error and both full
  rows unchanged inside the transaction before rollback. Under `RAISE(FAIL,` the `legal=a` orientation leaves row a
  `expired` and fails at `:388`. The pre-existing 200-pair loop alone stays green under that mutant.

- **Executor mutants:** round 1 killed 8 of 8: F6-stray, F6-set, F6-key, E3(a)-FAIL, sweep `OR 1=1`, REPLACE const, a
  DELETE split across `+`, and the INSERT's `'draft'` changed to `'requested'`. Round 2 killed G1–G3 (pair loop emptied,
  `executions++` deleted, pair closure returning early) on the full parent run, and re-ran the four plan-named kills.
- **Judge r1** (Agent `sonnet`, own slot at `6d711734`): **FAIL 78, 1 blocking.** The round-1 test added
  `if executions == 0 && ranWitness { return }`. `sites` and `abort` always run, so a full parent run that executed zero
  sketch pairs passed, which weakened the base's `executed %d transition pairs, want 200` guard. The controller reproduced
  it in disposable copies: emptying the kinds loop gives rc 0 at `6d711734` and the base diagnostic at `472fddeb`.
- **Round 2** (`2f9d44c2`, +4/−5): `ranWitness` is removed. The count relaxes only when `-test.run` is exactly one of
  the three anchored witness filters (`/^sites$`, `/^abort$`, `/^(sites|abort)$`). Those select no sketch pair, so a
  full run again requires 200.
- **Judge r2** (Agent `sonnet`, fresh slot at `2f9d44c2`): **PASS 90, 0 blocking** (fidelity 23, gates 20, mutation 23,
  size 10, safety 14). r1's finding is CLOSED, measured by m12, m13 and its own early-return mutant on both full and
  unanchored runs. The F6 and `RAISE(FAIL,` kills were re-run. Its new reread-after-rollback mutant survives by
  construction, since a FAIL prefix is rolled back before such a reread. That is why the committed test rereads inside
  the transaction.
  - NON-BLOCKING: runtime-computed SQL (a `var` table name, or `fmt.Sprintf` with `%s` for the table) is outside the
    static census.
  - NON-BLOCKING: the three-filter allowlist is exact-match, so an unanchored `/sites` run must also execute 200 pairs.
- **Controller:**
  - It reproduced r2's m13 kill (control 0, mutant 1 at `:144`, restored 0).
  - All 38 out-of-sandbox legs were rc 0 at `2f9d44c2`, including `named-s2b8b` (store 343 PASS), race (320),
    verifygate, broker-guard (41), older-reader and the full `./...` (52 packages ok, 521 s).
  - Base negative control: `named-s2b8b` families rc 3 at `472fddeb`, with exactly `/sites` and `/abort` absent.

**E16 (closes S2b″; binds the next writer of `onboarding_actions`).**
- (a) **Site inventory is now a gate.** Every later checkpoint that adds or changes a writer of `onboarding_actions`
  must extend `checkOnboardingWriters`' expected set in the same run, with its exact text, edges and single-key proof,
  as the Oracle handoff requires. A writer built at runtime (`fmt.Sprintf` with a table placeholder, or a `var` table
  name) is not visible to the census. Production code must keep onboarding DML as literals or literal concatenations.
- (b) **Anchored-filter coupling.** Mutation and stability legs must use one of the three exact anchored filters (or the
  full parent). Any other subtest filter on `TestOnboardingTransitionLaw` requires all 200 pairs.
- (c) **Machine plan.** Milestone `S2b8b` records what landed. Its `required_families` gains
  `TestOnboardingFreeze/F3/order`, which E13 added after the milestone was written; the controller runner already
  checked it. `.controller_amendments[]` gains E16. S2b″ closes 583 of 1,000. Row 269 Phase 2a continues with **S2c**,
  which the S2 plan lists as "planned separately" and so needs a planner run.
