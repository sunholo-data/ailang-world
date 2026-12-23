# Row 269 Phase 2a · S3 · Browser profile proposals

Iteration 603 at `d6c5b1c537e8dde82bb7e883549a8c4ac98c4889`. Implement [r2](w-ui-profile-propose-and-presets.md) §§2.1–2.3, 2.6, 3–4 and O02–O07/O12.
One unattended iteration and PR per row, green after each milestone in order. Expand each later contract against its own base. Only E4 may connect production.
No preset creation, prefill, activation, daemon restart or live reload. S5 owns the other half of NB1. Keep V4 and allowance bytes and endpoints stable.

| Part | Changed lines including tests | Tests and gates included | Result |
|---|---:|---:|---|
| S3a | 975 | 614 | A reopened fixture proves one reservation, a write-once staging inode and a durable receipt. |
| S3b | 991 | 507 | A fixture installer pins trusted paths and tools and refuses unsafe replacements. |
| S3c | 982 | 547 | One fixture runner turn produces an exact, inert review. |
| S3d | 990 | 577 | The isolated loop publishes once and recovers by observation. |
| S3e | 996 | 544 | The attended install enables the browser flow and Repos shows provenance. |

Count additions plus deletions, including tests and docs. Budget test work at 1.7× the first estimate within the observed S2 range of 1.4–1.8×.
Total 4,934 changed lines. Only A1's 1,071 unchanged lines moved across files are separate (1,071 deletions and 1,071 additions). The [JSON](sprint_w-ui-profile-propose-and-presets-s3.json) assigns files and tests per milestone. Recount after gofmt, keep milestones ≤300 and parts ≤1,000. Rebalance adjacent work before coding if estimates grow. Do not cut negative controls.
Go owns FD operations, SQLite, host identity, crypto and HTTP because they need local authority. Keep decoded decisions in the checked sketch with parsed Go mirrors. No kernel changes.

### S2e handoff

| Obligation from decision 8 and E12(c–d) | Milestone and named gate |
|---|---|
| a · N4 combined readiness | A2 TestOnboardingClaim/combined, extended by C1 TestOnboardingClaim/catalogue |
| b · rejudge every new effect and count actual publications | D1 TestOnboardingProposal/recheck and D4 TestOnboardingProposal/once |
| c · NB1 receipt and terminal marker | E1 TestOnboardingReceiptJoin and E2 TestOnboardingInertRow. Defer `?start-preset=` to S5. |
| d · A2 file split | A1 TestOnboardingRequest before/after, including confirmBody and allowanceOut |
| e · race budget | A1 TestOnboardingRequest/confirmLost and confirmDouble, count 2 |
| f · S7 and DOM safety | E1–E2 TestOnboardingReadQuickstart, E3 TestOnboardingCardScript and E4 TestOnboardingQuickstart |
| g · opt-in only | E4 TestOnboardingEnabled plus TestOnboardingRequest/off and confirmOff |

## S3a result

Landed iteration 603 in PR #1202 (merge `b332c78b`): 960 of 1,000 lines plus A1's move. Milestones A1 to A6 as planned (44, 48, 120, 282, 205, 171), then a 90-line test file, `host/store/onboarding_evidence_test.go`, for the gaps the code judge found (PASS 94). For the replans:

- **D1** keeps the revocation recheck. The storage methods do not repeat it.
- **C2** must expire `claimed` actions durably. Until then a clock that steps back can make an expired claim reservable again.
- The phase check in the effect evidence is equivalent under the schema's CHECK, so no test can kill its removal.

## Controller amendments

Iteration 603, after the plan judge's PASS 84 (no blocking finding). These win over older text below.

1. **S3a, two more witnesses.** A4.8: delete the `proof.ApprovedBy()` versus stored signer comparison. `TestOnboardingReserve/proof` needs an arm where a proof that binds the same action, challenge and expiry carries another signer's name. A5.5: delete both owner predicates and their arguments from the uncertain UPDATE. `TestOnboardingStage/uncertain` needs an arm with a foreign owner and an otherwise exact CAS. Also run each owner predicate alone.
2. **S3c · C2 clears the owner.** Leaving `claimed` for `failed`, `expired` or `cancelled` sets `owner` and `owner_generation` to NULL and sets `terminal_at`, in the same UPDATE. The CHECKs in host/store/onboarding_schema.sql refuse the write otherwise.
3. **S3c · C1 catalogue.** Publish `_onboarding` when the policy is valid even if there are no preset entries. The oversize fallback to `{}` carries no `_onboarding`, so it stays closed.
4. **S3c · C3 stores no failure reason.** With no migration a refused draft shows only `failed`, and the reason is in the runner log. Accepted. The card must say where to look.
5. **S3d owns the stuck action.** Anything that fails after reservation stays `uncertain` and holds its target name. The S3d replan must name the attended way out that design §2.2 calls reconciliation, and what it may assert. A command that releases or resolves an `uncertain` action is a new attended power, so its shape goes to Mark before it is built.
6. **S3e is split.** E4 is too large for 275 lines. S3e keeps E1–E3 and E4a, the attended policy install, replace and uninstall. A new part S3f takes E4b: loop hook, live validation, browser enablement, the draft and poll page, and the quickstart. Nothing is enabled in production before S3f. The replans set the counts.
7. **New verb.** The attended policy command (open question 1) is a default taken by the loop. Tell Mark in the digest. The first live run belongs to Mark.
8. **Fence.** Add `go build ./...` to the S3a fence command. The controller runs it.

## Planner corrections

- **Storage.** v14 already has action bindings, immutable review, confirmation time and owner fields, plus reserved/observed phase, path, staging and installed inode and raw digest (host/store/credentials.go:63, host/store/onboarding_schema.sql:2–43,58–81). Use the envelope for §3.3 service, project, effective root, checkout and tools (host/approval/onboarding_action.go:80–102). No migration. Only effect identity is unique, and observed phase alone proves no inode (host/store/onboarding_schema.sql:70–81). Enforce one effect per action transactionally and reject ambiguous evidence.
- **Readiness.** The singleton has one readiness string and a catalogue (host/store/operator_schema.sql:34–44). The runner polls episode start and finish under its kernel lock and advertises start or both (cmd/ailang-worldd/operator_runner.go:80–108,111–176,197–212). The onboarding query demands the exact kind even though Available accepts both (host/store/onboarding_runner.go:11–30, host/store/operator_runner.go:24–28). Add an explicit capability to the shared catalogue in C1. Never alternate heartbeat values or grant via a wildcard.
- **Cancellation.** The trigger permits claimed → cancelled but the public cancel CAS ends at confirmed, and expiry sweeps skip claimed (host/store/onboarding_schema.sql:45–54, host/store/onboarding_cancel.go:8–27, host/store/onboarding_actions.go:65–91). The CLI cancels episode work (cmd/ailang-worldd/operator_runner.go:299–304). Add a distinct pre-reservation CAS in C2 and route cancellation in D4 without relaxing S2. Never dispatch an orphan claim. Resolve cancel against both families by ID and fail closed on ambiguity.
- **Identity.** Use store.CanonicalPath on credentials, the actual request key (host/store/credentials.go:208, host/daemon/surface_onboarding_actions.go:249–266). serviceEnv.health reads /v1/health and checkRunnerPair compares the two stores and build (cmd/ailang-worldd/service.go:243–255, cmd/ailang-worldd/operator_service.go:199–233). Loaded and excluded projects are available in daemon.HealthResponse (host/daemon/daemon.go:730–750,1393). Factor a single fresh checked snapshot per boundary. Refuse missing, truncated, redirected or mismatched health.
- **Installed directories.** readServiceRecord checks the record but does not assemble approval.OnboardingService or expose dedicated profile/preset fields (cmd/ailang-worldd/service.go:73–90,320–335, host/approval/onboarding_action.go:63–70). Build a new typed adapter over the validated record. Verify actual plist and raw record bytes, fixed domain/label, installed binary, address and hashes. Decode the installed ProgramArguments, honor the effective profiles default and login-home preset default exactly as serve does (cmd/ailang-worldd/service.go:223–228,817–856, cmd/ailang-worldd/main.go:671,764–765,786–800). Refuse ambiguity or absence. The runner's default pair alone misses overrides (cmd/ailang-worldd/operator_runner.go:94).
- **File boundaries.** S1 uses path-based probes with final-component no-follow and V4 writes the named file directly (cmd/ailang-worldd/profile_preview.go:163–187,218–239, cmd/ailang-worldd/operator_files.go:205–229). Extract S1's in-memory builder. Use new FD-relative acquisition and no-replace publication.
- **Read model.** HTTP calls surfaceProfiles(ctx), while the verb calls readSurfaceProfiles with a nil inner context (host/daemon/surface_onboarding.go:85–87,272,368). Loaded status uses project membership before CheckLoaded compares hashes (host/daemon/surface_onboarding.go:85–98,123–166,265–272,305–317,362–368). Join on the bounded HTTP path. Keep the verb read-only. Allowance and assistant paths also use the nil-context helper (host/daemon/surface_allowances.go:225,408, host/daemon/surface_app_assistant.go:891). Keep their inputs and costs unchanged. Distinguish files on disk from the actually loaded digest.
- **Production switch.** New leaves onboardingDirs nil and both POSTs check it (host/daemon/daemon.go:538–539, host/daemon/surface_onboarding_actions.go:240–244,284–308). Keep fixture injection private. Bind both production POSTs and the runner to the same live policy. Preserve S2's disabled response on missing configuration.

## S3a execution

All paths below are under host/store except where qualified. No new application JSON keys, HTTP behaviour, config file, CLI or production caller in this part.
Treat receipt fields as SQL columns. Require schema `world/onboarding-action/v1` and a compact canonical envelope ≤131,072 bytes with no trailing newline or HTML substitutions (host/approval/onboarding_action.go:49–57,125–133). Read the existing canonical envelope only. Its profile keys (host/approval/onboarding_action.go:80–95) are `schema,id,kind,store,service,policy,checkout,checkout_chain,destination,destination_id,target,artifact,profile,review`. Service uses `domain,label,record,plist,build,address`, identities use `dev,ino`, profile uses `project,root,toolchains` (host/approval/onboarding_action.go:63–102,125–133). Never add a wire receipt to that signed object.

Use the per-milestone implementation/test splits A1 0/44, A2 0/66, A3 57/83, A4 120/155, A5 85/115 and A6 99/151. Gate edits count with tests.

### A1 · 44 lines plus move · obligations d and e

Run the before command first. In host/daemon/surface_onboarding_actions_test.go move lines 818–1888 verbatim, including the intervening card children and all crossing helpers, into sibling surface_onboarding_confirm_test.go.
Wrap them in `func runOnboardingConfirmChildren(t *testing.T, pp, pc string, hdr func(string,string) func(*http.Request))`. Replace the block with one invocation passing t, pp, pc, hdr. Keep shared fixtures and the header closure in place (host/daemon/surface_onboarding_actions_test.go:113–115,532–540,817–818,1888–1891). Adjust imports only.
Compare the block byte for byte with the base and verify both import lists compile after pruning. TestOnboardingRequest must have the identical sorted passing path multiset, including dynamic crossings. No new t.Run layer. Run the two selected race children twice. E12(d) reports 466 s against 600 s for ten full repetitions (design_docs/planned/w-ui-profile-propose-and-presets-s2e-sprint-plan.md:969). Never repeat that run.

### A2 · 66 lines · obligation a

Add TestOnboardingClaim/combined in onboarding_claim_test.go. For each kind create fresh newConfirmCase, confirm, beat at 1011, edit the durable heartbeat via k.exec and call k.claim with k.cas(), the original owner and now 1011 (onboarding_claim_test.go:99–136,477–490, onboarding_confirm_test.go:291–310).
Cross exact readiness and paused `none` with ages −1, 0, 9, 10 and compatibility normal, protocol 2, wrong build, both wrong. Repeat after deleting the heartbeat, retaining the stale caller. Assert all 128 cases run. Only four present, exact, compatible, age 0 or 9 cases may claim. All others require ErrOperatorRunner and unchanged durable rows. Stale and future are mutually exclusive on one clock.
End each case in a helper with fixture cleanup before starting the next case, or explicitly close the disposable writer, to bound open descriptors. Keep single-fault arms. Use literal thresholds, injected seconds, no concurrent mutation of a shared fixture.

### A3 · 140 lines · O12

Append this checked text to design_docs/sketches/onboarding.ail. Implement identical lower-case Go functions in onboarding_install.go with the same argument order, int64 times and int count.

```ailang
export func onboardingInstallRefusal(shape: bool, proof: bool, current: bool, free: bool,
  now: int, expiry: int) -> string ! {}
requires { now >= 0 && expiry > 0 }
ensures { ((result == "shape") == (not shape))
  && ((result == "proof") == (shape && not proof))
  && ((result == "expired") == (shape && proof && now >= expiry))
  && ((result == "identity") == (shape && proof && now < expiry && not current))
  && ((result == "conflict") == (shape && proof && now < expiry && current && not free))
  && ((result == "") == (shape && proof && now < expiry && current && free)) }
tests [((false,false,false,false,10,10), "shape"), ((true,false,false,false,10,10), "proof"),
  ((true,true,false,false,10,10), "expired"), ((true,true,true,true,11,10), "expired"),
  ((true,true,false,false,9,10), "identity"), ((true,true,true,false,9,10), "conflict"),
  ((true,true,true,true,9,10), "")]
{
  if not shape then "shape" else if not proof then "proof"
  else if now >= expiry then "expired" else if not current then "identity"
  else if not free then "conflict" else ""
}

export func onboardingReceiptMatches(count: int, bound: bool, inode: bool, exact: bool) -> bool ! {}
requires { count >= 0 }
ensures { result == (count == 1 && bound && inode && exact) }
tests [((1,true,true,true), true), ((0,true,true,true), false), ((2,true,true,true), false),
  ((1,false,true,true), false), ((1,true,false,true), false), ((1,true,true,false), false)]
{ count == 1 && bound && inode && exact }
```

Append this binding in design_docs/semantic-laws.json after line 38, adding the separating comma.

```json
{"source":"design_docs/sketches/onboarding.ail","laws":["onboardingInstallRefusal","onboardingReceiptMatches"],"test":"host/store/onboarding_install_drift_test.go","func":"TestOnboardingInstallLaws","go":"host/store/onboarding_install.go"}
```

In onboarding_install_drift_test.go, TestOnboardingInstallLaws must Load, Pick both quoted names and Replay real rows using host/sketchtest, reject duplicates and require seven six-argument rows and six four-argument rows, 13 replays. Hash from `export func NAME(` up to but excluding the newline before `tests [` as in onboarding_queue_drift_test.go:24–39. Pin SHA-256 respectively to `ce3977a68dd3467f62c5bbfeb35bfe1ae19b2580eec7dc9060303c989a69f976` and `0ae52f08456e4329b92c6fcadd1bbb563724be3930c12984e1fb3c81bffecdb0`.
Add both names in scripts/verify_ail.sh:354 and their counts 7 and 6 at :837. Require 8 → 10 verified onboarding functions and 199 → 212 named examples. The world-only floor stays 16 and world tests stay 42 (scripts/verify_ail.sh:496–514,929). Leave the 46-module allowlist and 16/16 pristine marker unchanged (host/verifygate/module_manifest_gate_test.go:221,585–640).

### A4 · 275 lines · reservation

Add onboarding_reserve.go and onboarding_reserve_test.go. Every new Credentials method takes ctx first. Register each in TestCredentialsMethodsRequireADeadline in credentials_test.go:283–346 on introduction. Start reads with onboardingAccess and writes with beginOnboardingWrite, deferred rollback and onboardingWriteRow (onboarding_actions.go:32–40, onboarding_confirm.go:17–38). Reject a missing deadline with ErrNoDeadline, an older DB with OlderCredentialsStoreError and a read-only writer with ErrOperatorInput. Use ExecContext and operatorChangedOne for every mutation (operator_cas.go:168–179), and QueryRowContext for single-row reads. Return commit errors. Never hold a transaction across filesystem or network work.
For each action UPDATE below add a literal normalized entry, filename, line, destination and sorted sources to TestOnboardingTransitionLaw/sites in onboarding_transition_drift_test.go:169–263. Keep one such UPDATE per file because the comparison checks edges before SQL equality. Begin SET with a literal state and use only AND comparisons with `id = ?`. Add separate normalized filename/SQL/exactly-once expectations for the three onboarding_effects statements to the same AST walk before its action filter, rejecting all unlisted effect DML. Add each as it lands.

```go
func (c *Credentials) ReserveOnboarding(ctx context.Context, cas OperatorCAS, o OperatorOwner, proof *approval.SignedOnboardingAction, now int64) error
func onboardingBinding(row OnboardingActionRow) (approval.OnboardingAction, [32]byte, error)
func onboardingEffectID(digest [32]byte) [32]byte
```

1. Check row integrity with decodeOnboardingFreeze and matchOnboardingFreeze(a,row,false). Reject mismatches as shape. Return decoded profile and SHA-256 of exact file bytes including LF. Require profile-propose only, valid 32-byte challenge and digest before conversion, recomputed envelope hash equal stored digest, confirmation and nonempty stored assertion and signer, positive expiry. Reject negative now and now before confirmation. Use the name fileHash for the returned file digest. Effect ID is SHA-256 of ASCII `world/onboarding-effect/v1`, one zero byte and the 32 raw envelope digest bytes. This binds action, kind, destination, target and file hash. Path is filepath.Join(a.Destination,a.Target).
2. Check proof.Binds on the stored challenge and expiry and proof.ApprovedBy against the stored signer (host/approval/onboarding_signed.go:123–148). Require a nonzero PasskeyUse count. Use onboardingRunner on this transaction for owner, build, kind and clock. Count effects by action_id. Use onboardingInstallRefusal(shape,proofOK,current,effectCount == 0,now,expiry) with proofOK from those proof checks and current from heartbeat. Structural errors may short-circuit before accessing invalid data. Treat a caller CAS digest mismatch as conflict. Preserve real DB errors. Use the mirror before the SQL state transition so expiry equality returns ErrOperatorExpired. Let the UPDATE alone compare the recorded owner generation. A proof token alone never authorizes file I/O.
3. CAS claimed → running with `id = ? AND state = 'claimed' AND generation = ? AND digest = ? AND owner = ? AND owner_generation = ? AND confirmed_at <= ? AND expires_at > ?`, increment generation, retain owner. Then INSERT identity, action_id, phase 'reserved', reserved_at now, path and raw file digest with both inodes and observed_at NULL. Commit together. Only the caller that receives a successful commit may proceed. A lost reply confers no permission.

Use these exact sentinel messages throughout A4–A6 (operator_actions.go:15–19, operator_cas.go:13, store.go:248, host/approval/signed.go:46). Preserve the older-store formatter with Need 14 and Feature `onboarding actions` (onboarding_actions.go:32–39, mint_requests.go:67–78). Never expose driver errors in the browser.

| Condition | Error and message |
|---|---|
| shape, wrong store, invalid kind or clock below domain | ErrOperatorInput · store: invalid operator request |
| proof | approval.ErrNotVerified · approval: not a verified signature approval |
| expired (including equality) | ErrOperatorExpired · store: operator action expired |
| identity (heartbeat) | ErrOperatorRunner · store: operator runner is absent, stale or replaced |
| conflict, CAS miss, inconsistent evidence | ErrOperatorConflict · store: operator action conflicts with existing work |
| unbounded context | ErrNoDeadline · store: context has no deadline |
| missing action | ErrOperatorMissing · store: operator action missing |

In TestOnboardingReserve use newConfirmCase, k.confirm at 1010, k.beat and k.claim at 1011, then reload generation 3. Build real stored proof via onboardingApprover in a rolled-back read transaction and approval.CheckOnboardingAction with stored inputs (onboarding_proof.go:15–43, host/approval/onboarding_signed.go:70–81). Never import authority into store. Reuse k.durable and k.reopen for all three milestones. Check no mutation on refusal, including proof, counter and heartbeat. On contention use simultaneous starts on a single Credentials handle and check final totals after both return. Do not compare snapshots across a competing success.
- once races two calls on the fixture writer with independent deadlines. Require exactly one commit and one conflict, generation 4, one reserved row, independently computed identity, path, digest, time and NULLs, and passkey counter 2 after reopen. Also try replay with updated CAS.
- owner tries a new heartbeat generation with the same nonce and the new live owner against the old claim, old owner, wrong nonce, generation, digest and status separately. proof tries nil, zero and another valid proof. foreign seeds a second identity for this action before reservation. abort uses a BEFORE INSERT RAISE(ABORT) trigger. Verify rollback to claimed.
- guards covers 1009, 1599, 1600 with matching heartbeats, preset, damaged bytes, missing ID, v13, read-only and no deadline. Require exact typed refusals and bounded success at 1599. Use a fresh fixture at each time. Bind a valid proof at 1011 before advancing the clock. For 1009 test the lower bound before readiness.

### A5 · 200 lines · durable staging

In onboarding_stage.go and onboarding_stage_test.go add the methods below. Use the same transaction, census and evidence rules. Bind o to the original action owner, distinct from any successor observing its outcome.

```go
func (c *Credentials) StageOnboarding(ctx context.Context, cas OperatorCAS, o OperatorOwner, ino uint64, now int64) error
func (c *Credentials) UncertainOnboarding(ctx context.Context, cas OperatorCAS, o OperatorOwner) error
```

Stage requires a reloaded running profile, matching CAS digest and generation, full recorded owner, onboardingBinding, fresh onboardingRunner, confirmation ≤ reservation ≤ now < expiry and one matching reserved effect. Deny zero inode. Store base-10 uint64 by action_id and derived identity with phase reserved AND staging_ino IS NULL. Verify path, digest and absent observation/installed inode. Let the SQL guard alone enforce first pin. No action increment here. Rejudgement wraps this metadata call in D1.
Uncertain CASes running → uncertain by ID, state, generation, digest and both recorded owner fields. Let SQL arbitrate the caller's generation. Increment generation. Keep owner, target lock and reservation intact even after heartbeat loss or expiry. This is bookkeeping under the kernel lock. It grants no dispatch right.
TestOnboardingStage/once tries zero before the first pin, round-trips MaxUint64 and rejects a second pin, mismatched path and foreign CAS. stale tries an aged heartbeat before expiry, changed owner and expiry equality separately. uncertain tries a stale revision, then succeeds after expiry, reopens and proves no re-stage, re-reserve or target reuse. Check phase, NULLs and generation explicitly.

### A6 · 250 lines · observation

In onboarding_observe.go and onboarding_observe_test.go add

```go
func (c *Credentials) ObserveOnboarding(ctx context.Context, cas OperatorCAS, o OperatorOwner, installed approval.OnboardingFileID, data []byte, now int64) error
```

Only accept evidence already observed by the runner under its exclusive lock. Name the row count count and the three booleans bound, inode and exact. Compare against recorded owner even during recovery. No fresh permission or renewal. Read the bound action and effect in the same transaction, count all identities for this action, select the expected one. Require onboardingReceiptMatches with
- bound meaning derived identity, action, reserved phase, path and digest match, observed_at and installed_ino NULL, confirmation ≤ reservation ≤ now,
- inode meaning same destination device and positive installed inode exactly equal to canonical staging_ino,
- exact meaning the bounded bytes equal row.Artifact.V including LF with the same file hash.

On evidence mismatch return conflict and preserve all evidence. On success set phase observed, installed_ino and observed_at under identity, action_id and reserved phase. Then CAS `state IN ('running','uncertain')` → succeeded by ID, generation, digest and owner pair. Clear both owner fields, set terminal_at now and increment generation. Commit once. Expiry blocks dispatch, never factual observation.
TestOnboardingObservation/success uses inode 42 and covers running and uncertain after expiry, reopened exact §3.3 fields and one observed effect, released target, retry conflict and no counter advance. inode changes device, inode or omits staging. bytes flips a byte or drops LF. multiple adds a second identity. abort forces the final UPDATE to abort the statement. Prove the effect stays reserved. Include wrong CAS and owner, wrong phase, early time and missing effect.

### Mutations for S3a

Apply one edit at a time. Use the one owner below, restore and rerun green. Missing test output counts only for the explicit inventory control. A build error, timeout or unrelated failure never kills a mutant.

| ID | Exact edit | Required witness and failure |
|---|---|---|
| A1.1 | delete runOnboardingConfirmChildren(t, pp, pc, hdr) from the parent | TestOnboardingRequest/confirmBody · required pass missing from comparison |
| A2.1 | insert if err == nil && h.Protocol == 2 && h.SeenAt == now-10 { return nil } before the owner guard in onboardingRunner | TestOnboardingClaim/combined · stale protocol 2 claims |
| A2.2 | change return ErrOperatorRunner to return nil only in the sql.ErrNoRows arm of onboardingRunner | TestOnboardingClaim/combined · missing heartbeat claims |
| A3.1 | change now >= expiry to now > expiry in the Go mirror | TestOnboardingInstallLaws · equality loses expired |
| A3.2 | remove && inode from the Go receipt mirror | TestOnboardingInstallLaws · wrong inode passes |
| A3.3 | replace each new ensures block separately with ensures { true } | TestOnboardingInstallLaws · contract digest mismatch |
| A3.4 | rename either new sketch function with a Z suffix, one at a time | TestOnboardingInstallLaws · missing law |
| A3.5 | drop the final inline row and preceding comma from either law separately | TestOnboardingInstallLaws · row count |
| A3.6 | remove each new verified result or named test from the gate input separately | scripts/verify_ail.sh · missing identity in Leg 1 or 2j |
| A4.1 | delete AND owner_generation = ? and its bound value from the running UPDATE | TestOnboardingReserve/owner · superseding heartbeat claims old work |
| A4.2 | insert proofOK = true directly before onboardingInstallRefusal | TestOnboardingReserve/proof · nil proof accepted |
| A4.3 | insert fileHash = cas.Digest immediately before the INSERT | TestOnboardingReserve/once · wrong raw digest |
| A4.4 | change effectCount == 0 to effectCount >= 0 | TestOnboardingReserve/foreign · second identity for one action |
| A4.5 | change generation = generation + 1 to generation = generation + 2 in the running UPDATE | TestOnboardingTransitionLaw/sites · unlisted writer |
| A4.6 | replace return err with return tx.Commit() on the failed effect INSERT | TestOnboardingReserve/abort · running without reservation |
| A4.7 | replace now with now-1 only in the call to onboardingInstallRefusal | TestOnboardingReserve/guards · expiry equality becomes CAS conflict |
| A5.1 | remove AND staging_ino IS NULL from the stage UPDATE | TestOnboardingStage/once · staging inode overwritten |
| A5.2 | delete the staging call to onboardingRunner and its error branch | TestOnboardingStage/stale · stale heartbeat writes |
| A5.3 | remove AND generation = ? and its argument from the uncertain UPDATE | TestOnboardingStage/uncertain · stale CAS succeeds |
| A5.4 | replace ino == 0 with false in StageOnboarding | TestOnboardingStage/once · zero pin accepted |
| A6.1 | insert inode = true before onboardingReceiptMatches | TestOnboardingObservation/inode · identical bytes at another inode succeed |
| A6.2 | insert exact = true before onboardingReceiptMatches | TestOnboardingObservation/bytes · different LF bytes succeed |
| A6.3 | replace count with min(count,1) at the mirror call | TestOnboardingObservation/multiple · ambiguous reservation succeeds |
| A6.4 | replace return err with return tx.Commit() on the failed succeeded UPDATE | TestOnboardingObservation/abort · observed phase leaks |
| A6.5 | replace the observation UPDATE's installed_ino argument with "1" | TestOnboardingObservation/success · wrong installed inode after reopen |

For A3.6 run the JSON companion's exact `commands.sentinels` bash block after the law leg. Keep both manifest edits on their original lines. The block extracts scripts/verify_ail.sh:348–496,835–851, checks the good JSON, drops one required name at a time and requires that specific diagnostic.

### Commands for S3a

Use bash at the repository root. Keep the same iso directory across the before and after runs. First run the setup and before leg at base, then after/compare/race at A1, readiness at A2, law at A3 (read prompt and builtins before editing), store at A2–A6, fence at part end. Use the selected race command for obligation e. For individual kills run `go test -count=1 -timeout 120s -v -run '^PARENT$/^CHILD$' ./host/store` substituting the table name, omitting the slash and child for top-level tests. A1 uses the comparison, A3.6 the gate.
Require named passes with no skips, two of each selected race child and silent gofmt. Socket refusal is UNINFORMATIVE. Run the affected command on a socket-capable fixture worker before landing. Keep package commands outside Go tests.

```sh
set -eo pipefail
export AILANG_BIN="$HOME/.pinned-ailang/v1.0.0/ailang" GOCACHE="$HOME/.cache/ailang-mission-go" GOPATH="$HOME/go"
mkdir -p .scratch-plan
iso=$(mktemp -d "$PWD/.scratch-plan/check.XXXXXXXX")
export WORLD_PKG_AILANG_BIN="$AILANG_BIN" AILANG_STATE_DIR="$iso/state" AILANG_CACHE_DIR="$iso/cache"
# before
go test -count=1 -timeout 300s -json -run '^TestOnboardingRequest$' ./host/daemon > "$iso/before"
# after
go test -count=1 -timeout 300s -json -run '^TestOnboardingRequest$' ./host/daemon > "$iso/after"
# compare
for side in before after; do jq -se 'all(.[]; .Action!="skip" and .Action!="fail")' "$iso/$side"; jq -r 'select(.Action=="pass" and .Test!=null)|.Test' "$iso/$side" | LC_ALL=C sort > "$iso/$side.names"; done
grep -Fx TestOnboardingRequest/confirmBody "$iso/before.names"
grep -Fx TestOnboardingRequest/allowanceOut "$iso/before.names"
diff -u "$iso/before.names" "$iso/after.names"
# race
go test -race -count=2 -timeout 180s -json -run '^TestOnboardingRequest$/^(confirmLost|confirmDouble)$' ./host/daemon > "$iso/race"
jq -se '[.[]|select(.Test and .Action=="pass")|.Test]|sort==(["TestOnboardingRequest","TestOnboardingRequest/confirmLost","TestOnboardingRequest/confirmDouble"] as $pass | $pass+$pass | sort)' "$iso/race"
# readiness
go test -count=1 -v -run '^TestOnboardingClaim$/^(runner|combined|reconnect)$' ./host/store
# law
"$AILANG_BIN" prompt
"$AILANG_BIN" builtins list
(cd design_docs && "$AILANG_BIN" ai-check -timeout 5s sketches/onboarding.ail > "$iso/proof" && "$AILANG_BIN" test --format json sketches/onboarding.ail > "$iso/tests")
bash scripts/semantic_share.sh --check
go test -count=1 -v -run '^TestLawRatchet' ./host/lawratchet
./scripts/verify_ail.sh
# store
go test -count=1 -timeout 180s -v -run '^Test(Onboarding.*|CredentialsMethodsRequireADeadline|Production(ContextRoots|GoSurface)|NoNewDeadlineFreeStoreReads|Store(SurfaceTakesContext|DeadlineGuardDynamic))$' ./host/store
# fence
go vet ./host/store ./host/daemon
go test -race -count=2 -timeout 180s -v -run '^TestOnboarding(Reserve|Stage|Observation)$' ./host/store
go test -count=1 -v -run '^TestOnboarding(Proof|Judge)$' ./host/approval ./host/authority
go test -count=1 -v -run '^Test(PristineControlRefusesANonIdenticalRoot|ModuleManifest.*|FloorRaiseInventoryNamesEveryCoupledFile|SubprocessSinkGate|NoParallelWriteForkPackagesOutsideVerifygate)$' ./host/verifygate
go test -count=1 -v -run '^TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential$' ./host/broker
# format
test -z "$(gofmt -l host/daemon/surface_onboarding_{actions,confirm}_test.go host/store/onboarding_*.go host/store/credentials_test.go)"
```

## S3b execution

Iteration 604 at `1c0f77b9`. Split after B2. S3b1 delivers read-only evidence in 903 lines including 408 for tests and gates. S3b2 delivers fixture policy in 907 including 422 for tests. Reserve 97 and 93 lines respectively. Use separate PRs. In JSON, S3b groups both deliveries so the existing S3c dependency still requires both. Apply the 1,000-line limit to each delivery. The B estimates here supersede the summary above. Count both sides of edits after gofmt. In file pairs below `name N/M` means name.go and name_test.go under cmd/ailang-worldd, in changed lines. Land each smaller milestone green in order.
Only tests may initiate onboarding. Add no main or init hook, flag, handler, environment switch, catalogue entry, daemon call, child, DB writer or new dependency. Use a disposable HOME. Keep the existing CLI and parser callers on their original behaviour. Leave production disconnected through S3e. Go owns FD operations, parsing, hashing and local configuration because they require host access. Put the decision over their results in the sketch. No kernel changes.

### S3b controller amendments

Iteration 604, after the plan judge's PASS 84 (no blocking finding). These win over the text below.

1. **B1, three more witnesses.** (a) Compare the whole obID at all three observations: a chmod between the first Fstatat and Fstat must be refused in /race. (b) The spelling scan after the open counts: a case-only rename during Open must be refused, on a synthetic list where the volume cannot show it. (c) A root-owned (UID 0) checkout root and a root-owned checkout leaf are each refused, through the Stat and Entry seams.
2. **B1, what the walk does not promise.** A rename of an ancestor after the walk passed it still returns held handles. The later reopen and compare catches it. Say so in the comment on checkout.
3. **B1L, defaults.** One constructor fills Open, Stat, Entry, Read and Hit with the real calls. A struct literal with a nil seam must not be reachable.
4. **B2G, two builder rows.** A tool directory holding a colon or an equals sign, and a Go selection different from the captured one, each refuse with `unrepresentable`.
5. **B2, trust of the tool files.** For VERSION, bin/go and bin/gofmt each: a group-writable mode, an other-writable mode and a foreign UID are refused at capture.
6. **B2, spelling.** The folded-rival decision for .git, go.mod and the competing markers is one small function over a list of names, tested on synthetic lists on every platform. A case-only rename during a read is refused by the scan after the read.
7. **B3, B4, for S3b2.** Say plainly that an unconfined process with the operator's UID can write a self-consistent policy, and that design §4 trusts the runner directory. Device numbers may change after a macOS restart: that gives `stale`, and the operator installs again. A crash between link and unlink leaves two links and a policy that is refused: write down the manual cleanup. The rule "on any unknown, disable" binds live use, which stays with Mark. It does not bind the fixture.
8. **S3b1 lands as two PRs.** B1 came to 714 changed lines, most of them tests, against an estimate of 263, so the whole part would pass the 1,000-line cap. First PR: B1L and B1. Second PR, stacked on it: B2G and B2.

### S3b1 · B1L · 165 lines · O12 and directory names

- Append these 19 lines including the separator to design_docs/sketches/onboarding.ail. Allocate onboarding_path 59/80, design_docs/semantic-laws.json 3 and scripts/verify_ail.sh 4.

```ailang
export func onboardingPathRefusal(shape: bool, inside: bool, depth: int,
  walked: bool, current: bool) -> string ! {}
requires { depth >= 0 }
ensures { ((result == "shape") == (not shape))
  && ((result == "outside") == (shape && not inside))
  && ((result == "depth") == (shape && inside && (depth < 1 || depth > 64)))
  && ((result == "unsafe") == (shape && inside && depth >= 1 && depth <= 64 && not walked))
  && ((result == "identity") == (shape && inside && depth >= 1 && depth <= 64 && walked && not current))
  && ((result == "") == (shape && inside && depth >= 1 && depth <= 64 && walked && current)) }
tests [((false,false,0,false,false), "shape"), ((true,false,0,false,false), "outside"),
  ((true,true,0,false,false), "depth"), ((true,true,65,false,false), "depth"),
  ((true,true,1,false,false), "unsafe"), ((true,true,64,true,false), "identity"),
  ((true,true,1,true,true), ""), ((true,true,64,true,true), "")]
{
  if not shape then "shape" else if not inside then "outside"
  else if depth < 1 || depth > 64 then "depth" else if not walked then "unsafe"
  else if not current then "identity" else ""
}
```

- Use `func onboardingPathRefusal(shape, inside bool, depth int, walked, current bool) string` in that order. Return the literal first refusal at the Go boundary as an error without decoration, nil for empty. Use this same error convention throughout B. Shape means both raw paths satisfy B1 syntax. Inside means the allowed root components exactly lead the candidate. Depth counts candidate identities including root and leaf, one for equality and zero outside. Zero inside models a missing walked chain. An empty nonnil prior is a pin mismatch. Walked means every directory open, spelling, kind, trust and stability check succeeded. Current means every required stored pin equals the new observation. Short circuit dangerous I/O after earlier failure using false for unmeasured later facts. Call the mirror for the verdict. If the root pin already differs, pass walked=true for the completed root walk and current=false. No untrusted descent may follow.
- Append `{"source":"design_docs/sketches/onboarding.ail","laws":["onboardingPathRefusal"],"test":"cmd/ailang-worldd/onboarding_path_test.go","func":"TestOnboardingPathLaws","go":"cmd/ailang-worldd/onboarding_path.go"}` after design_docs/semantic-laws.json:39 with the separating comma. Follow host/store/onboarding_install_drift_test.go:14–61 and host/sketchtest/sketchtest.go:39,89,107,165,183. In TestOnboardingPathLaws Load sketches/onboarding from ../../design_docs/sketches/onboarding.ail, Pick that quoted key, require eight distinct five-argument inputs, Replay eight parsed results and pin SHA-256 from `export func onboardingPathRefusal(` to before LF preceding `tests [` to `74624764e9dfa55e40bc901eb3642f4e2789d52e1490b4ff962e7ba14ff9e3a0`.
- Add `"onboardingPathRefusal"` inside scripts/verify_ail.sh:354 and `"onboardingPathRefusal": 8` inside :837 on the same lines. Require 10 → 11 proofs and 212 → 220 named passes. Preserve world totals 16 and 42 (:498–514,929), 46 modules (:182–229), 48 files, 46 checks and 16/16 marker (host/verifygate/module_manifest_gate_test.go:96,221,335,585–640). No manifest test edit.
- Define `type obFS struct{ Base *os.File; At string; UID uint64; Open operatorOpenat; Hit func(string,int) error }`. Pass values explicitly. Base is the borrowed handle for the trusted absolute directory At. For field-level substitutions add `Stat func(int,*unix.Stat_t) error` and `Entry func(int,string,*unix.Stat_t,int) error` to obFS at B1, normally unix.Fstat and unix.Fstatat. Only fixtures may anchor below /. Use filepath.EvalSymlinks(t.TempDir()) once before populating it so macOS /var → /private/var is outside the walk. Set mode 0700, then hold it until cleanup. Never resolve supplied links. Future live walks must start at / and verify it too. Open is unix.Openat, Hit is a no-op except synchronous test substitutions and errors. Reuse operator_files.go:21–29,86 for operatorFileStat and the open signature.
- `func (f obFS) names(parent int) ([]string,error)` opens "." relative to parent with `obDirFlags = unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC`, wraps with os.NewFile, calls Readdirnames(8193), closes the fresh stream, accepts EOF only for an empty list and returns `unsafe` for any other error or over 8192 entries. Compare raw Go strings without normalization. Use `func exactEntry(names []string, name string) bool` for exact membership. Independently test it with synthetic names on every platform. Never dup a shared cursor. Start one TestOnboardingPaths parent here. In B2G, B2, B3S, B3D and B3 add one line each to onboarding_path_test.go for the parent to call that milestone's test helper, in addition to the file allocations below. TestOnboardingPaths/names requires a fresh dot open for every scan, repeats scans, checks 8192/8193, empty and read error, and distinguishes Repo from repo.

### B1 · 263 lines · O06

- Extend onboarding_path 143/120. Define `type obID struct{ Dev, Ino, UID, Mode uint64 }`, `type obDir struct{ Path string; Chain []obID }` and `type obHeld struct{ File *os.File; Dir obDir }`. Mode includes type and all permissions. Use lower-case JSON keys in declaration order throughout unless specified. Pin every directory from anchor through leaf. Use nonzero inode, uint64 device, operator or root ownership and zero mode mask 0022 throughout. Require operator ownership on checkout roots, checkout leaves, runner state and both destinations. Do not compare directory size, link count or timestamps across uses.
- `func (f obFS) dir(path string) (obHeld,error)` acquires an absolute directory. `func (f obFS) checkout(root obDir, path string, prior []approval.OnboardingFileID) (obHeld,obHeld,[]approval.OnboardingFileID,error)` is the future draft/recheck entry. Validate raw UTF-8 absolute paths below / up to 4096 bytes, no C0, DEL, empty segments, trailing slash, . or .., ≤128 components, ≤255 bytes each. Compare split components before slicing. Never clean to accept. Validate against At, then root, then apply inclusive depth 1–64 before descent. Use dir for root and walk the suffix from that held FD. Require exact full root pins before descending. Check syntax before containment, containment before depth and depth before any open. Never follow symlinks, including inward links. Nil prior means first capture only. Otherwise require exact ordered Dev/Ino pairs including both ends, matching host/approval/onboarding_action.go:72–76,87–90,242–260. Return root, leaf, IDs, nil with the canonical display unchanged. An empty saved root chain always fails. At must be a component prefix, including the special case / with no components. For dir alone use At as root, allow At itself by reopening dot and apply only the 128-component limit.
- Implement `func (f obFS) step(parent int, name string) (*os.File,obID,error)`, borrowing parent and returning an owned child. Require exactEntry before and after each open. Take Fstatat with AT_SYMLINK_NOFOLLOW, require directory, open with obDirFlags, Fstat the child, then repeat name scan and Fstatat on the same parent. Demand exact entry and identical obID at all three points. Check anchor by Fstat. Treat errors, links, unstable observations and unsafe modes as unsafe, stable mismatches against saved evidence as identity. Close old owned intermediates only after checking the next one. Return independent root and leaf handles even for equality (reopen ".", Fstat and compare against held root). Caller closes both. Never close borrowed descriptors. On failure close everything acquired and return zero outputs. Keep os.File owners live through raw FD operations (runtime.KeepAlive or deferred Close).
- TestOnboardingPaths/walk tables cover each syntax rule and boundary via `func obParts(path string)([]string,bool)` without filesystem limits, then real short paths for prefix sibling, case, both link directions, special files, owner and mode, depths 1/64/65 and exact IDs/display. In /pins flip each saved field at each index, truncate, append, reorder and physically replace each component keeping old inodes alive. In /race check exact Openat parent/name and intercept bad flags before invoking the OS. Inject a substitute just during Open, swap after Fstat, rename the parent and plant a decoy, check flags and verify FD lifetimes immediately with Fstat including error exits.

### B2G · 183 lines · pure proposal generation

- Allocate profile_preview.go 28, profile_init.go 19, host/broker/exec_profile.go 25 and onboarding_builder 38/72. Split previewGoProposal after profile_preview.go:186 into `func previewGoBytes(c *previewCheck, project string, g pinnedGo, rootVersion, gomod []byte, build func(string,pinnedGo)([]byte,error)) ([]byte,error)`. Move the changed closure into it. Keep :187–200,209–215 verbatim. Put :201–208 in `func terminalGoBytes(project string,g pinnedGo)([]byte,error)`, returning data,err. Share the initDetected literal via `func previewGoRoot() []initDetected`. Keep :148–186 except for moving the changed closure at :151 and preserve terminal diagnostics.
- Wrap assembleProposal (profile_init.go:438–498) around `func assembleWith(project,root string, found []initDetected, notes []string, resolve func(initDetected)(initResolved,error), check func(initDetected,initResolved) error, system func() []string)(initProposal,[]string,error)`. Supply argv0InToolchain and the original ordered Stat loop from the wrapper. Add `resolve func(string,[]string)(string,string,error)` last to parseExecProfile, parseExecCommand and parseExecProbe and use it at both resolution sites. Pass resolveArgv0 from both original entry points (host/broker/exec_profile.go:147–161,209,319,335,343–361,411,470). Add `func ValidateExecProfileBytes(data []byte, resolve func(string,[]string)(string,string,error)) error` there. Return `profileErr("path","missing resolver")` for nil. Otherwise parse at ExecLongMaxTimeoutMS, discard the profile and propagate the error unchanged. Never return a loadable profile based on supplied facts.
- `func obBuilder(g pinnedGo, sums map[string]string) func(string,pinnedGo)([]byte,error)` in onboarding_builder.go uses assembleWith, previewGoRoot, goResolved, marshalProposal and that validator. Require identical g, broker.ExecProjectOk (`^[a-z0-9][a-z0-9-]{0,63}$`, host/broker/exec_profile.go:50–55), only go and gofmt backed by captured hashes (map from bare name to serviceHash tag), exact PATH [goroot/bin,/usr/bin,/bin], no colon or equals in tool directories. Pass a check callback validating each initShapes argv[0] against the two keys and a system callback returning the two literal suffixes. Resolve bare names only to first directory and untagged lowercase hex without disk access. Refuse missing or malformed tags and all callback mismatches with `unrepresentable`. Require root ".", go-test, go-vet, gofmt-l, sorted unique read roots (modcache plus goroot unless covered), empty GOCACHE, GOFLAGS=-mod=readonly, GOPROXY=off, GOTELEMETRY=off, GOTOOLCHAIN=version, GOMODCACHE=modcache and probe [go,version] (profile_init.go:149–156,360–380,490–498,652–662). Map build or parse failures and output over 65536 to `unrepresentable`.
- TestOnboardingPaths/builder compares exact LF bytes with init and preview on nested and disjoint tool roots. Pin the full decoded template independently, including flags and timeouts. Feed a fake build result of 65536, then 65537 bytes to previewGoBytes for the inclusive output limit. Rename tools away after capture, require identical output, zero fake invocations after the init control and unchanged inventory. /parser supplies missing or wrong resolutions, a bad probe and malformed profile bytes. Count three commands and one probe separately. Pass an error-returning resolver for each position independently and require refusal. /dryRun asserts exitUsage, empty stdout and exact flag diagnostic.

### B2 · 292 lines · repository facts

- Allocate onboarding_facts 164/127. Define `type obFile struct{ ID obID; SHA string }`, `type obTools struct{ Version string; Goroot, Modcache, Bin obDir; Release, Go, Gofmt obFile }` and `type obFacts struct{ Bytes []byte; Marker obFile; Toolchain string }`. SHA means serviceHash of exact bytes (`sha256:` plus 64 lowercase hex, service.go:137).
- Use `func (f obFS) read(d *os.File, name string, limit int64) ([]byte,obFile,error)` for a single literal basename. Borrow d and always close the new file. Require a plain basename without slash or NUL, never . or .., exact entry and a no-follow Fstatat showing regular single-link file before Openat(O_RDONLY|O_CLOEXEC|O_NOFOLLOW|O_NONBLOCK), then Fstat. Compare full operatorFileStat before, on FD before and after read, and via Fstatat again, including size, mtime and ctime. Recheck spelling. LimitReader(limit+1), reject excess or short count, never trust size alone.
- For limit >1 MiB stream to SHA-256 and return nil bytes. For B3S expose the limit at a per-instance `Read func(io.Reader,int64)([]byte,string,error)` field of obFS initialized to obRead. Use `func obRead(r io.Reader, limit int64)([]byte,string,error)` to apply the limit and return the raw hash tag. Count with int64 and test n <= limit independently of stat. Fail as `missing` only on no-follow ENOENT and no folded entry, `oversize` on overflow, `unsafe` otherwise.
- `func (f obFS) tools(g pinnedGo) (obTools,[]byte,error)` captures GOROOT, modcache and GOROOT/bin with dir, then VERSION ≤65536 and bin/go and bin/gofmt each 1..33554432 bytes with execute access (owner x for operator, other x for root). Require trusted owner and mask as B1 on all three files. Return raw VERSION separately. Require a release matching `^go1\.[0-9]+\.[0-9]+$` and version.IsValid, first trimmed VERSION line equal. Map all errors to `toolchain-unpinned`. Close these directories on every exit. Pin directory chains and selected file hashes only. Let B3 capture from an independently approved g.
- `func (f obFS) facts(repo obHeld, project string, want obTools) (obFacts,error)` borrows the checkout. Reject bad project as `invalid-argument`. Recollect tools from want paths and version. Keep `toolchain-unpinned` for acquisition failure. Require deep equality or `toolchain-changed` for differing valid observations. Require a real exactly spelled .git directory via the B1 step and close it. Reject gitfile, link, absence or lookup error as `worktree`. Refuse a second folded .git spelling. Read only go.mod ≤65536 from repo.File. Translate missing, unsafe and oversize respectively to `marker-missing`, `marker-linked` and `marker-oversize`. Require exactly one folded match for go.mod with the exact spelling or return `marker-linked`. Reject pyproject.toml, uv.lock, package.json or ailang.toml of any type or case, or any failure to prove absence (full names scan plus no-follow ENOENT for each), as `marker-unsupported`.
- Call previewGoBytes with newPreviewCheck(), captured bytes and obBuilder. Preserve S1 comparisons of two-field go/toolchain directives (profile_preview.go:187–200). Return only previewClass[code] on refusal, `toolchain-changed` or `unrepresentable`. Return exact proposal, marker pin and one toolchain identity. Marshal want with json.Marshal, reject encoding failure as `unrepresentable` and use serviceHash on the result. C3 must freeze marker hash in review, D1 must compare again. Never read Git config or run tools.
- TestOnboardingPaths/facts varies marker names, type (including FIFO), hardlinks, inward and outward symlinks, .git, I/O errors, version directives and output. In /readback assert zero file opens for links and a flag spy on regular files. /bounds checks go.mod, VERSION and each binary at cap and cap+1, using sparse binaries. Pass cap+1 through obRead with no stat. Test zero-byte executables too. /tools damages every field of want individually including each ancestor, then independently replaces equal-byte files, rewrites in place, changes execute bits and replaces each directory. /readback swaps just the opened FD, changes bytes during read, replaces the final name and renames the checkout around a valid decoy. Assert exact refusal, no data leakage, and positive independent hashes. Count calls and capture flags before open. On the first invalid observation require no further read. Inject a changed second Stat with unchanged Entry, then the converse.

### S3b2 · B3S · 273 lines · installed facts

- Allocate service.go 35, onboarding_service 132/105. Extract `func decodeServiceRecord(p servicePaths,b []byte)(serviceRecord,error)` from service.go:326–335 and `func serviceArguments(data []byte)([]string,error)` from :817–850. Preserve existing file read, errors, loopback scan and order in both wrappers. TestHomeServiceInstallAndPlist, TestHomeServiceEditedNonLoopbackRefused and TestOperatorServicePair pin the boundaries (service_test.go:186,462, operator_service_test.go:250).
- Define `type obHost struct{ FS obFS; Env serviceEnv; Runner runnerConfig; Config []byte; Extra func()([]string,error) }` and `type obService struct{ Service approval.OnboardingService; World, Credentials, Profiles, Presets, Workspace string; Runner, Plist string; Files []obID }`. Test fixtures alone supply trusted login, previously checked runner config and exact bytes from a disposable installation (operator_service.go:119–197,235–263). No call to installedRunner, checkRunnerPair or health in the new code. Later live pairing must separately recheck health, schema and credentials (operator_service.go:199–233).
- `func (h obHost) installed() (obService,error)` returns `service` for any failure. Call the injected h.Env.runnerLogin, reject nil or error and match its positive UID to h.FS.UID and h.Runner.UID. Match its home to h.Runner.Home and require homeServicePaths(home), `gui/<decimal UID>`, worldServiceLabel (service.go:63–89,122–125). Walk parent directories with dir and use read on actual service record, plist, binary, runner record and plist in order. Require login ownership, exact modes 0600/0644/0755/0600/0600 and limits 1 MiB/1 MiB/256 MiB/16384/1 MiB respectively (installation modes at service.go:602–606, operator_service.go:432–435). Close each parent promptly. Compare runner bytes against Config, require strict typed equality with Runner (reject unknown fields, duplicates and extra values) and require runnerPlist reproduction. Decode using the checked raw bytes, rejecting any runner field substitution. Save both runner hashes as Runner and Plist, and all five file IDs in read order to detect equal-byte reinstalls.
- Require decoded service record to round-trip through json.MarshalIndent(r,"","  ") (service.go:563, service_upgrade.go:165–169). Reject uninstalled, wrong Log, missing hashes, changed PlistText or mismatch with PlistSHA256, BinarySHA256 or Runner.Executables[p.Binary]. Match numeric loopback address and distinct canonical world and credentials paths to Runner. Require store.CanonicalPath equality (host/store/credentials.go:206–214), no DSNs. Use actual domain, label, record hash, plist hash, binary hash and address in approval.OnboardingService (host/approval/onboarding_action.go:62–70).
- Extract argv, require byte equality with renderServicePlist using working directory filepath.Dir(r.Store). Require `[p.Binary,serve,--db,r.Store,--credentials-db,r.Credentials,--bind,r.Address,--ailang-bin,interpreter,--workspace-root,r.Workspace,--tool-ailang-bin,tool]` (service.go:543). Require absolute clean interpreter and tool paths. Bind the recovered values by the plist digest. Accept only remaining flag/value pairs in serviceInstallPathFlags order, once each, absolute paths, then repeated nonempty --surface-origin pairs (service.go:38,544–558). Refuse unknown, omitted, duplicate singleton, relative, --exec-profile, missing sandbox or outer-container (host/broker/exec_startup.go:174–186).
- Use explicit --exec-profiles-dir else login HOME/.ailang-world-exec/profiles and login HOME/.ailang-world/presets (main.go:764–765,786–800, session_new.go:171–176, preset.go:119–121). Verify existence via B3, never use ambient HOME. Keep these paths separate from operator_runner.go:94 defaults.
- TestOnboardingPaths/service uses newServiceFixtureAt with a home below At, appends --exec-sandbox and optional --exec-profiles-dir to fixture args, sets domain from the test UID, then uses operatorServiceFrom and mustInstall with fake login and supervisor (service_test.go:101–145, operator_service_test.go:37–68,89–105). Check overrides and defaults against captured serve Config, with HOME set to fixture for that control alone. Spy on all five limits, failing on any different value. Mutate each installed file, Runner field and argv slot separately. Recompute outer hashes and re-render plist for inner faults. Include duplicate arrays, XML escapes, wrong working directory, mismatched stores, missing sandbox and edited bind.

### B3D · 166 lines · policy codec

- Allocate onboarding_policy 78/87. Use `type obRoot struct{ Name string; Dir obDir }` and `type obPolicy struct{ Version string; Installed obService; Roots []obRoot; Tools obTools; Profiles, Presets, State, Workspace, Runner obDir; Extra []obDir }`. Define `obVersion = "world/onboarding-policy/v1"`, `obLimit = 65536`. This is the entire ordered wire schema. Every field is required.
- JSON keys in order are `version,installed,roots,tools,profiles,presets,state,workspace,runner,extra`. Installed uses `service,world,credentials,profiles,presets,workspace,runner,plist,files` with `domain,label,record,plist,build,address` in service. Root uses `name,dir`. Tools uses `version,goroot,modcache,bin,release,go,gofmt`. File uses `id,sha`, directory `path,chain`, ID `dev,ino,uid,mode`. Use JSON strings, unsigned decimal integers, objects and arrays exactly as typed. No maps, nulls or optional fields.
- `func decodePolicy(raw []byte)(obPolicy,error)` returns `policy` on failure. Require 1..65536 bytes, valid UTF-8 and no NUL. Decode once into fresh typed value with DisallowUnknownFields, second decode must give EOF. Require byte equality with json.Marshal(value), compact without LF. Use individual exported fields with explicit lower-case json tags, including UID, ID and SHA. This byte check rejects duplicate or differently cased keys, reordered or omitted fields, whitespace, alternate escapes and invalid surrogate replacements. Reject decoded controls including escaped NUL in every string. Require version, five installed file IDs, nonnil arrays, 1..16 roots strictly ascending by unique broker.ExecProjectOk name, 0..16 extra directories strictly ascending by path and 1..129 pins per chain. B3 must verify every other value against fresh observations before use.
- TestOnboardingPaths/codec starts with an independent canonical fixture. Inject each syntax fault above including nested duplicates and nulls, invalid numbers, wrong version, counts 0/1/16/17 and chain lengths 0/1/129/130. Exercise byte boundary separately from semantic validation with syntactically valid padding inside a string.

### B3 · 187 lines · placement and revalidation

- Extend onboarding_policy 104/82. `type obSpec struct{ Roots []obRoot; Go pinnedGo }` carries only approved names, absolute paths and Go selection. Ignore incoming chains. `func (h obHost) capture(s obSpec)(obPolicy,error)` checks 1..16 roots first (`policy` on failure), then calls installed, h.FS.tools and h.FS.dir on roots, destinations, state, workspace, runner and every extra. Close each after recording it. Resolve only by exact walk, rejecting aliases. Sort roots by name and extras by path before encoding. Reject duplicate paths and names. Require canonical round-trip through decodePolicy. Preserve codec, service and tool errors. Map path, inventory and placement errors to `placement`.
- Derive state from the canonical world DB parent and workspace from installed --workspace-root (service.go:543,559, host/daemon/workspace.go:644–656,749–756). Exclude both entire trees, covering worktrees, `state/exec-cache/<episode>/<project>`, `state/cache/<episode>/tmp`, service-default sessions and probes (host/daemon/workspace.go:644–669,749–756,947,1087–1108, host/broker/exec_startup.go:220–221,804–809, exec_settings.go:39–41,116–136, handlers_ailang.go:640–645, preset.go:315). Exclude all checkout roots and independently observed additional writable roots. Keep runner record parent, tools, destinations and checkout roots disjoint from state, workspace and extras.
- Check both containment directions using component equality, per-component EqualFold even on Linux, and either leaf Dev/Ino appearing anywhere in the other chain. Also keep each checkout root disjoint from all other roots, both destinations, tools and runner. Keep destinations disjoint from each other and tools. Keep runner disjoint from tools and profiles. Permit GOROOT inside modcache and the default preset directory under runner. Shared ancestors alone are safe. For tool read roots also reject ancestors of HOME and coverage of broker.ExecProbeDecoys (host/broker/exec_startup.go:855–880). Require runner mode exactly 0700. Use `func obOverlap(a,b obDir) bool` to detect any of these overlaps.
- Call Extra once per capture before opening extra paths. Require a successful nonnil list even when empty and enforce its count first. Include any writable sessions_dir override outside state (preset.go:55,305–321, operator_catalogue.go:75–82). Require verified absence of other grants or include their full writable parent trees. Refuse an absent callback, unknown identity, unbounded set or missing directory.
- `func (h obHost) load(prior string)(obPolicy,string,error)` reopens runnerPaths().Record parent, requires operator 0700, reads onboarding.json via read at obLimit, requires operator UID and 0600, checks exact name with no folded rival, closes parent and decodes. Compare the parent chain just used with policy.Runner and require private mode before accepting. Map missing policy to `disabled`, other directory/file/decode errors to `policy` and a mismatched chain to `stale`. Rebuild from decoded names, paths and Go selection plus independent installed facts. Compare all canonical bytes, including every ID, against capture and, when nonempty, prior against serviceHash(raw). The policy file's own inode is a stability check during a read or replace. A byte-identical new policy file with valid ownership, parents and pins preserves the action tag. Return `stale` on recomputation failure or mismatch, else policy and that raw tag. Never cache. C1 must withhold readiness on error. C3 uses empty prior only on first draft and calls checkout with the unique containing root then facts with the returned leaf and policy.Tools. D1 must pass the signed tag, reopen and recompare before each effect.
- TestOnboardingPaths/policy tables enumerate disjoint siblings, each overlap both ways (use synthetic pairs for cases masked by runner containment), case-only and identity aliases, each writable ancestor, wrong UID using synthetic Stat and Entry, missing roots and files, unsafe destinations and inward/outward links. Accept known empty extras. Refuse unknown inventory. /stored walks the saved object recursively in test code, changes one scalar at a time, saves canonical JSON and reloads with empty prior for derived pins. Valid input choices (name, root path or Go selection) require the original tag for substitution tests. An edited valid name alone is a new selection, indistinguishable from an operator edit without prior. Independently swap each live pin and change only prior. Include a still-valid operator selection under an old action tag. Require no usable output on any failure.

### B4 · 281 lines · fixture installer

- Allocate onboarding_install 136/145. Define `func (h obHost) install(s obSpec, shown []byte, old string) error`. A fixture calls capture and marshals shown independently. Empty old means first install. Replacement requires the exact previous raw tag from the fixture, including for a stale selection. Never accept a caller destination. Acquire dir on filepath.Dir(h.Env.runnerPaths().Record) (operator_service.go:48–55,412–414). Hold an exclusive nonblocking unix.Flock there until close as in operator_service.go:267–277. Require operator UID and 0700. Recompute capture and compare runner pins and shown bytes. Propagate capture errors at entry. Treat all later capture failures as changes. Refuse `changed` on mismatch, `install` on lock, directory or staging failure.
- At entry and just before publication verify case-exact `onboarding.json` and no folded sibling. For creation require proven absence. For replace require bounded regular single-link operator 0600 file, old tag and same identity across both checks. Refuse `conflict` otherwise. Create `.onboarding-` + rand.Text() relative to held FD with `O_RDWR|O_CREAT|O_EXCL|O_NOFOLLOW|O_CLOEXEC`, 0600. Record the new inode by Fstat immediately. Hold the FD, Fchmod 0600, write exactly shown, Sync, re-read via read, match staged FD identity, owner, mode and bytes. Repeat fresh capture and held parent comparison. Immediately before publication repeat the stage and target checks against held identities and exact bytes. Record mutations through h.Env.note.
- Use `unix.Linkat(parent,stage,parent,"onboarding.json",0)` for creation, then remove the verified private link. Return `conflict` for EEXIST on Linkat. Use `unix.Renameat(parent,stage,parent,"onboarding.json")` only for replacement under the exclusive lock. Use the same parent FD for both names. Before cleanup compare no-follow stage Dev/Ino and regular type with Fstat of the held stage, allowing two links after creation.
- On a proven no-effect syscall failure return `install` unless specified otherwise. On pre-publication failure preserve old bytes, remove only a proven owned stage with Unlinkat and sync directory. Never unlink a substitute. Sync the directory after publication and cleanup. Verify via load with new tag and reopen to compare target Dev/Ino with held stage. Close that file immediately. Close stage then parent on every exit. Report `uncertain` on ambiguous publication, unproved cleanup or any subsequent failure. Never retry or roll back after a possible effect. For a lost link or rename reply stop at observation and leave any private residue for inspection.
- Use `func (f obFS) effect(op string,fd int,run func()error) error` around each mutation. Invoke Hit before and after, naming lock, create, chmod, write, file-sync, link, rename, unlink, dir-sync and close with `before-` and `after-` prefixes. For create, retain the returned handle even on a lost reply. For link and rename, track whether run was entered and succeeded separately from Hit. Never skip resource closure. Record actual completed operations before injecting lost replies.
- TestOnboardingFixtureInstall/once verifies independent pins, exact bytes and mode after reopen, fresh replacement inode, sync order, single winner, no changes elsewhere. Inject a late competitor after last absence check and require conflict with intact competitor. /damage mutates shown, target, stage or parent one field per barrier. Include mode, UID, inode, bytes, aliases and symlinks. Change only a live pin between capture calls. Count actual publish attempts even when reload would also fail. Swap the parent path only during the final target check and restore before reload. Verify the held inode was consulted, including on cleanup. /faults injects errors at each syscall boundary via Hit, including a lost successful response. Assert old or absent before commit, complete new file after commit, exact cleanup and no outside write.
- TestOnboardingFixtureInstall/off exercises ordinary service and runner fixtures with valid policy present and requires no policy mutation, no `_onboarding` in the heartbeat and no new verb. Also parse non-test Go files outside `onboarding_*.go` with go/parser and reject references to obHost, obFS, obBuilder or the policy basename. Require a positive AST detection on a synthetic runnerTick reference. Restrict this check to cmd/ailang-worldd and revisit it when intentionally wiring in later parts.

### Mutations for S3b

Apply each variant alone with a green control, then restore and rerun. Require the exact failing assertion, never a build failure, skip or timeout. P means TestOnboardingPaths and I means TestOnboardingFixtureInstall. L means TestOnboardingPathLaws. G means the named manifest checker in the sentinels command. Run `go test -count=1 -timeout 120s -v -run '^PARENT$/^CHILD$' ./cmd/ailang-worldd` with the expanded name, omitting the slash and child for L. Use fresh fixtures, one altered input per table row and synchronous Hit barriers on either side of the named operations. Check every refusal string and zero output.

| ID | Exact edit | Required witness and failure |
|---|---|---|
| B1L.1 | Replace ensures with ensures { true } | L · contract SHA differs |
| B1L.2 | Rename sketch law with suffix Z | L · Pick misses law |
| B1L.3 | Drop final row and preceding comma | L · seven rows |
| B1L.4 | Swap outside and depth branches in Go | L · zero outside gives depth |
| B1L.5 | Change depth > 64 to >= 64 or depth < 1 to < 0 | L · 64 or zero misclassified |
| B1L.6 | Delete required proof result then each named test result separately | G · missing identity by name |
| B1L.7 | Read 8192 instead of 8193 entries | P/names · overflow accepted |
| B1L.8 | Replace Openat of dot with unix.Dup(parent) | P/names · no fresh dot open recorded |
| B1.1 | Change 4096 to 4095 or 4097, 128 to 127 or 129, 255 to 254 or 256 | P/walk · raw syntax boundary flips before I/O |
| B1.2 | Compare with strings.HasPrefix(path,root.Path) | P/walk · prefix sibling loses outside |
| B1.3 | Clean candidate before validation | P/walk · dirty real leaf passes |
| B1L.9 | Use EqualFold in exactEntry | P/names · synthetic alias matches |
| B1.4 | Clear O_DIRECTORY, O_CLOEXEC or O_NOFOLLOW at child open | P/race · recorded flags differ |
| B1.5 | Allow S_IFLNK through pre-open type check | P/race · attempted open on link |
| B1.6 | Use pre stat in place of child Fstat | P/race · brief FD substitution missed |
| B1.7 | Use child stat in place of final Fstatat | P/race · late replacement accepted |
| B1.8 | Open joined absolute path instead of Openat | P/race · renamed parent misdirects walk |
| B1.9 | Close next FD instead of previous | P/race · returned leaf EBADF |
| B1.10 | Omit last owned intermediate Close on failed descent | P/race · last owned FD still open |
| B1.11 | Allow 0020 or 0002 in mask | P/walk · unsafe parent passes |
| B1.12 | Delete root chain equality | P/pins · changed ancestor passes |
| B1.13 | Compare only leaf of prior | P/pins · changed middle passes |
| B1.14 | Ignore Dev or Ino at one index | P/pins · single damaged pair passes |
| B1.15 | Drop prior length check and compare common prefix | P/pins · truncated evidence passes |
| B2G.1 | Call terminalGoBytes from obBuilder | P/builder · detached tools fail |
| B2G.2 | Before marshal, drop -short, -count=1, long timeout, /bin, any env key or read root, set GOCACHE.Seed to /x or probe[1] to env | P/builder · literal template differs |
| B2G.3 | Resolve probe or commands with resolveArgv0 instead of resolve | P/parser · missing callback on absent disk tools |
| B2G.4 | Return nil instead of the parse error in ValidateExecProfileBytes, keeping err used | P/parser · invalid bytes pass |
| B2G.5 | Strip final LF in previewGoBytes | P/builder · init byte mismatch |
| B2G.6 | Add fs.Bool("dry-run",false,"") in runProfileInit | P/dryRun · wrong stderr |
| B2G.7 | Change len(data) > previewReadCap to >= | P/builder · 65536 rejected |
| B2.1 | Change n <= limit to n < limit for each read | P/bounds · exact limit refused |
| B2.2 | Raise go.mod, VERSION, go or gofmt cap by one | P/bounds · one extra byte passes |
| B2.3 | Replace limit+1 by limit in reader | P/bounds · injected excess hidden |
| B2.4 | Clear O_NONBLOCK or O_NOFOLLOW for files | P/readback · flag spy fails before syscall |
| B2.5 | Skip entry type guard for go.mod or VERSION | P/readback · Open called on a link |
| B2.6 | Drop single-link requirement on go.mod | P/facts · hardlinked marker accepted |
| B2.7 | Use Fstatat instead of initial Fstat | P/readback · substituted open not caught before read |
| B2.8 | Reuse initial stat for final Fstat | P/readback · post-read FD change missed |
| B2.9 | Drop final Fstatat | P/readback · renamed marker passes |
| B2.10 | Read marker via joined display path | P/readback · decoy hash |
| B2.11 | Accept regular .git | P/facts · gitfile passes |
| B2.12 | Delete one competing marker name | P/facts · mixed repo passes |
| B2.13 | Treat EIO as ENOENT on competitor | P/facts · unknown accepted |
| B2.14 | Skip version.Compare higher-go refusal | P/facts · newer module passes |
| B2.15 | Open go or gofmt in bin without O_NOFOLLOW | P/readback · tool flag spy fails |
| B2.16 | Remove executable bit check on go then gofmt | P/tools · non-executable tool passes |
| B2.17 | Overwrite one fresh ID scalar or SHA with its wanted value before equality | P/tools · single corrupt pin passes |
| B2.18 | Hash only version for Toolchain | P/tools · independent catalogue tag differs |
| B3S.1 | Raise each of the five installed read limits by one | P/service · wrong limit observed by reader spy |
| B3S.2 | Read PlistText instead of installed plist | P/service · drift passes |
| B3S.3 | Trust record digest instead of hashing binary | P/service · altered binary passes |
| B3S.4 | Skip runnerPlist byte comparison | P/service · edited runner plist passes |
| B3S.5 | Skip domain check or equality of one fixed argv value to its record field | P/service · individually rebound mismatch passes |
| B3S.6 | Omit re-render equality | P/service · extra ProgramArguments array passes |
| B3S.7 | Use default regardless of explicit profiles flag | P/service · wrong destination |
| B3S.8 | Accept last duplicate path flag | P/service · ambiguous value passes |
| B3D.1 | Delete canonical byte equality | P/codec · duplicate nested key passes |
| B3D.2 | Delete decoded control check | P/codec · escaped NUL passes |
| B3D.3 | Change obLimit to 65535 or 65537 | P/codec · boundary flips |
| B3D.4 | Drop version, root count, extra maximum or chain length check | P/codec · invalid shape admitted |
| B3D.5 | Replace strict name ordering by nondecreasing | P/codec · duplicate accepted |
| B3.1 | Skip profiles vs each root, workspace, state, extra or tool. Skip presets vs profiles | P/policy · unsafe pair admitted |
| B3.2 | Drop reverse containment | P/policy · destination contains workspace |
| B3.3 | Drop folded or physical overlap check | P/policy · case or simulated mount alias accepted |
| B3.4 | Treat nil Extra result as complete | P/policy · unknown area admitted |
| B3.5 | Allow UID 0 on either destination leaf | P/policy · foreign leaf accepted |
| B3.6 | Copy one validly shaped stored ID, hash or installed field over fresh before equality | P/stored · corruption survives reload |
| B3.7 | Compare service hashes but copy old Files over fresh Files | P/stored · same-byte reinstall survives |
| B3.8 | Skip prior comparison | P/stored · old action survives replacement |
| B3.9 | Skip file mode or UID check | P/policy · unsafe policy read |
| B4.1 | Set creation mode and Fchmod to 0644 | I/once · clean install refused or wrong mode |
| B4.2 | Replace Linkat with Renameat for create | I/once · late rival overwritten |
| B4.3 | Check target by path instead of held FD | I/damage · parent decoy consulted |
| B4.4 | Delete second target inode or old tag comparison | I/damage · identical replacement or changed bytes overwritten |
| B4.5 | Reuse first capture instead of last | I/damage · late pin change accepted |
| B4.6 | Delete final stage byte or inode equality | I/damage · corrupt or foreign stage reaches publish |
| B4.7 | Unlink stage without checking its identity | I/damage · substitute removed |
| B4.8 | Remove the entire file-sync or dir-sync effect call | I/faults · missing ordered operation |
| B4.9 | Return nil after post-publication sync failure | I/faults · lost uncertainty |
| B4.10 | Close parent instead of stage | I/faults · leaked stage FD |
| B4.11 | Insert _ = (obHost{}).load in runnerTick | I/off · unexpected production reference |

### S3b corrections and open questions

- B2 keeps `profile init --dry-run` byte-identical as an error (profile_init.go:255–270). The flag belongs to activate (profile_init.go:255–270,1041, profile_init_test.go:578–584). Assert stderr equals `"flag provided but not defined: -dry-run\n"+profileHelp` in /dryRun and pin its SHA-256 to `62174b568e269261b0efbe52bc0b22d2ecb7aeff2585820325608fb6ba9f58f0`. TestProfilePreview already compares real init output and fake invocations (profile_preview_test.go:163–207). Extracting only the preview tail would leave path Stats and unbounded executable reads (profile_init.go:449,490–494,606–622, host/broker/exec_profile.go:361,470,572–620). Use B2G's narrow parser seam. Treat /usr/bin and /bin as literal S1 PATH suffixes only, never tool candidates.
- Recommend the stated caps, strict canonical encoding, exact operator spelling at install, a real root .git directory and one Go selection. This excludes non-Git trees and gitfiles including submodules. Keep preview's directive parsing scope. The service installer emits path pairs, while serve also handles explicit profile lists (service.go:38,543–558, main.go:662–672,792–801). Reject layouts the installer cannot reproduce. The runner defaults alone cannot prove effective paths (operator_runner.go:94).
- **Human before widening authority.** Can trusted confinement enumerate all extra writable roots, ACL grants and mount aliases? The record has no complete inventory (service.go:73–90). Exact FS.Write scopes can target a canonical file (host/broker/handlers_fs.go:28–46,54–74). Where enabled, include their parents in Extra, as well as writable connector or host grants. The exec allow-list names worktree and cache and denies /tmp/claude, Darwin /private/tmp/claude, HOME/.npm/_logs and HOME/.claude/debug (host/broker/exec_settings.go:90–118,135–136). Headless Codex requests read-only (episode_launch_text.go:172–177). Neither observation proves whole-machine isolation. Model complete fixture inventory only. On any unknown, including arbitrary same-UID writes or unverified ACLs, disable. Do not add a browser field, operator waiver or new attended power. Keep first live use with Mark.
- Replacement assumes a trusted private parent and cooperating lifecycle writers. Renameat cannot condition replacement on an inode. With untrusted concurrent writers refuse replacement. Require a later **human decision** for force repair or releasing uncertainty. Leave that path out of S3b.

### Commands and inventories

Run from the root in bash. Use the S3a setup through export WORLD_PKG_AILANG_BIN, keep TMPDIR outside the tree, and delete trial Go sources before the surface scan. Set HOME to a disposable directory after expanding the pin and GOPATH. Keep the pin exported for isolated tests (host/verifygate/module_manifest_gate_test.go:140–155,187–207). Run prompt and builtins before B1L. Run the law leg and sentinels at B1L, cmd after each milestone, host and fence at both cuts. Require every selected name to pass without skips on capable workers. Use no t.Parallel, sleeps or package runs inside new tests. Require each B test as it lands. Rerun any socket or ps refusal on a capable worker and label it UNINFORMATIVE locally.
```sh
mkdir -p "$iso/home" "$iso/state" "$iso/cache"
export HOME="$iso/home" PATH="$(dirname "$AILANG_BIN"):$PATH"
"$AILANG_BIN" prompt
"$AILANG_BIN" builtins list
(cd design_docs && "$AILANG_BIN" ai-check -timeout 5s sketches/onboarding.ail >"$iso/proof" && "$AILANG_BIN" verify sketches/onboarding.ail && "$AILANG_BIN" test --format json sketches/onboarding.ail >"$iso/tests")
jq -r '.parts[]|select(.id=="S3b")|.sentinels' design_docs/planned/sprint_w-ui-profile-propose-and-presets-s3.json >"$iso/sentinels"
source "$iso/sentinels"
bash scripts/semantic_share.sh --check
./scripts/verify_ail.sh
go test -count=1 -timeout 180s -v -run '^Test(Onboarding(PathLaws|Paths|FixtureInstall)|ProfilePreview(Laws)?|ProfileInit(GoRepo|AilangAndLifecycle|WritesNothingWhenACommandIsNotInItsToolchain|ShapesMatchTheMeasuredProfiles)|ServeExecFlagsReachTheDaemonConfig|HomeService(InstallAndPlist|EditedNonLoopbackRefused|UninstallAndWriteSet|SeamOnly)|OperatorService(Pair|WriteScope|Config)|OperatorProductionDeadlines|CLICredentialWriterSites)$' ./cmd/ailang-worldd
go test -count=1 -timeout 180s -v -run '^Test(Production(ContextRoots|GoSurface)|NoNewDeadlineFreeStoreReads|Store(SurfaceTakesContext|DeadlineGuardDynamic)|CredentialsMethodsRequireADeadline|OnboardingInstallLaws|DaemonCredentialWriterSites|DaemonConstructorCallerInventory|DaemonReadDeadline|LawRatchetHoldsAtHEAD|FloorRaiseInventoryNamesEveryCoupledFile|SubprocessSinkGate|NoParallelWriteForkPackagesOutsideVerifygate|EverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential|ParseExecProfile(DesignExample|Refusals|Probe)|ExecProfileLongTimeout)$' ./host/{store,daemon,broker,verifygate,lawratchet}
go test -count=1 -timeout 180s -v -run '^Test(DecideApprovalCallerCensus|RegistryDispatchBindingBoundary|PackageMintCallerCensus|VerbTableMatchesTheCLISwitch|VerifygateTestWritesAreForkLocked|OperatorActionLifecycleLaw|CheckExecReadRoots|OnboardingTransitionLaw)$' ./host/{authority,broker,verifygate,store} ./cmd/ailang-worldd
go test -count=1 -v -run '^TestOnboardingRequest$/^(json|kind|input|off|confirmOff)$' ./host/daemon
go test -count=1 -v -run '^Test(PristineControlRefusesANonIdenticalRoot|ModuleManifest.*)$' ./host/verifygate
go test -race -count=2 -timeout 180s -v -run '^TestOnboarding(Paths|FixtureInstall)$' ./cmd/ailang-worldd
go vet ./cmd/ailang-worldd ./host/broker
test -z "$(gofmt -l cmd/ailang-worldd/{onboarding_*,profile_preview,profile_init,service}.go host/broker/exec_profile.go)"
```
- Keep browser guards unchanged. TestOnboardingRequest/json and /input must refuse extraneous keys including root and malformed paths (host/daemon/surface_onboarding_actions_test.go:138–155,171–203). /off and /confirmOff must still see nil destinations (host/daemon/surface_onboarding_actions_test.go:138–155,171–203,328–331, surface_onboarding_confirm_test.go:204–212). No approval, registry or mint calls or operator SQL changes (host/broker/decide_once_test.go:166–194, invoke_boundary_test.go:247–266, host/authority/package_mint_callers_test.go:15–37, host/store/operatoraction_drift_test.go:215–253).
- Controller runs `go build ./...`. No census edits. Keep context-root map unchanged, files under host/cmd and no Store or Credentials methods, SQL or new contexts (host/store/context_roots_test.go:238–311, context_read_test.go:377–454, deadline_guard_test.go:43,121, credentials_test.go:285, onboarding_transition_drift_test.go:177–208,291–298). Keep CLI and daemon writer maps, deadlines and constructor list unchanged (cli_credential_writers_test.go:18–56, operator_deadline_test.go:11–42, host/daemon/surface_approve_post_guard_test.go:132–169, read_deadline_test.go:284, startup_callers_test.go:136–143).
- Keep service write sets, verb table and supervisor seam unchanged. Avoid even the supervisor executable token in new production comments (operator_service_test.go:430–466, service_test.go:262–304,389–405, verbs_parity_test.go:66). No new subprocess drivers or sink exceptions (host/broker/registry_publish_test.go:1092–1175, host/verifygate/subprocess_sink_gate_test.go:322–372, forklocked_write_test.go:520,650–717). No ratchet scope or exemption changes (design_docs/semantic-laws.json:72, host/lawratchet/lawratchet.go:190–214, scripts/semantic_share.sh:87–111). Preserve floor inventory (host/verifygate/floor_raise_inventory_test.go:38–81).

### Verification log · planning base

- `go version` gave go1.26.6 darwin/arm64. `wc -c "$(go env GOROOT)"/{VERSION,bin/go,bin/gofmt}` gave 35, 14516816, 2970400. Use x/sys v0.48.0 (go.mod:17) without tags. In its unix directory, Openat, Fstatat, Linkat, Unlinkat and Renameat are at zsyscall_darwin_arm64.go:1826,2613,1668,2427,2005 and syscall_linux.go:123, zsyscall_linux_amd64.go:78, zsyscall_linux.go:75,190, zsyscall_linux_amd64.go:255. ReadDirent exists on both (readdirent_getdirentries.go:12, readdirent_getdents.go:10, dirent.go:64). Use Go Readdirnames for raw names (GOROOT/src/os/dir.go:69, dir_darwin.go:27–91, internal/poll/fd_opendir_darwin.go:15–33, dir_unix.go:47–107).
- `go run .scratch-plan/walk.go` walked Root/Repo after parent rename. Openat accepted repo on this volume while the held scan returned only Repo. No-follow directory open rejected a link, second Linkat returned EEXIST, Unlinkat, Renameat and directory Fsync succeeded. `GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o .scratch-plan/linux .scratch-plan/walk.go` passed. Linux runtime, including case-sensitive ENOENT and sync failures, remains for CI. Simulate alias resolution on both hosts.
- Pinned prompt, builtins list and the three law commands above on scratch copies gave 10/212 before and 11/220 after (proofs/named examples), zero failures. Extracted :348–496 and :835–851 of scripts/verify_ail.sh with the two edits. Good inputs passed and deleting each of nine results separately failed by name. `awk` counted 46 entries.
- Ran cmd and host above without future tests. All 16 cmd parents, eight additional checks and TestOnboardingRequest/json, kind and input passed. Leave /off and /confirmOff for socket-capable CI. The selected host guards reported 67 roots, 523 files, 0 deadline-free reads, 80 ratchet files, 101 exemptions and 60 Start sites. The first surface scan detected temporary _testmain.go under the tree. Moving TMPDIR back restored green. Broker enumerated 17 sites in 15 files then tcp6 bind failed, UNINFORMATIVE. Rerun on CI.
- `grep -nE 'staticcheck|golangci|deadcode|go vet|go test' .github/workflows/ci.yml scripts/verify_go.sh` found go test controls at :152 and :505 and no separate unused checker. Scratch overlay `go test -overlay=.scratch-plan/overlay.json -v -count=1 -run '^TestPlanDryRun$' ./cmd/ailang-worldd` confirmed exit 1 and empty stdout. `go vet -overlay=.scratch-plan/overlay.json ./cmd/ailang-worldd` accepted an unused private function. Add no dummy caller.
- Scratch `go test -overlay=.scratch-plan/more.json` with the cmd selector and broker parser selectors above passed 16 and four parents after extraction. `-run '^TestPlan(Law|DryRun)$'` replayed all eight rows through host/sketchtest and a separate TestPlanDryRun run measured the same stderr hash above in both overlays. Python difflib counted 28/19/25/35 changes in preview/init/broker/service after gofmt. The six pristine and manifest tests above passed on the base with the 16/16 marker across 46 modules. Race, full CI and future B tests remain for execution.

## Subsequent contracts

The JSON lists the companion test files and mutations. Prefix cmd files with cmd/ailang-worldd. At each replan check intervening PRs and worktree conflicts against design §7, remeasure counts and run the inherited tests in addition to the witnesses below.

### S3b · §§2.1, 2.3 and 4 · O06/O12

See [S3b execution](#s3b-execution) for S3b1 and S3b2.

### S3c · §§2.1–2.3 · O02/O04/O06/O07/O12

- C1 (220) extends operator_catalogue.go and host/store/onboarding_runner.go. Publish an explicit object under reserved key `_onboarding` containing kind and policy hash only when validated. On a miss of the exact-kind query, read the singleton in the same transaction. Require matching owner, explicit profile kind, matching policy digest and h.Available(build,"start",now) for the start/both path. Keep the exact-kind branch and refuse paused, absent or malformed data. Prove the new predicate with TestOnboardingReadinessLaws and replay A2 combinations with capability absent, wrong and valid. TestOnboardingClaim/catalogue and TestOnboardingCatalogue must kill implicit wildcard and V4 review loss. Preserve size limits, generation stability and the typed catalogue reader (host/store/operator_review.go:47–56, cmd/ailang-worldd/operator_catalogue.go:37–55).
- C2 (278) adds host/store/onboarding_work.go with separate failed, expiry and cancellation writers. Select one profile ID per bounded turn with a fair cursor. Distinguish observation, confirmed work and unexpired drafts. CAS failed from draft/claimed only on proven pre-effect refusal, expire abandoned claimed work at deadline and cancel claimed work before reserve. Keep operation tombstones. TestOnboardingWork races cancel vs reserve, isolates kinds and proves no starvation. Register the three new writer sites in the A4 census.
- C3 (284) builds and rechecks facts in onboarding_draft.go. Strictly decode stored checkout/project, bind input digest and target, use broker.ExecProjectOk and the fixed S1 Go template. Parse in memory and pin effective root `.`, sorted tagged tool identities, raw policy digest, service, store, full checkout chain, destination and artifact tag. Show exact LF bytes separately. Include the marker hash in signed review text so no envelope change is needed. Sign the change summary with checkout, SHA, target, every command, probe and read root. Pin renderer examples. TestOnboardingDraft rejects wrong project, marker drift, name collisions including folded names and loaded or excluded health entries.
- C4 (200) adds onboarding_turn.go. Generate a fresh random challenge and freeze once using FreezeOnboardingDraft with original generation/input digest and current clock (host/store/onboarding_freeze.go:62–115). TestOnboardingDraftTurn compares bytes to S1, races expiry and verifies empty output/stage inventories. Remeasure grammar, health size, template limits, scan latency and heartbeat headroom. Keep the loop disconnected.

### S3d · §§2.1–2.3 and 3.3 · O03–O07 · obligation b

- D1 (264) adds onboarding_publish.go. Claim via ClaimOnboarding, reload and call authority.RecheckOnboardingAction with current key, stored assertion, signer, challenge and time (host/authority/judge_onboarding.go:59–78). Verify Binds, nonzero recorded counter, lifetime, state, generation, owner and every frozen byte and host fact. Repeat from fresh handles before reserve and each new effect. Verify before creating the stage, changing its mode, writing, syncing, pinning and linking. Guard subsequent sync and cleanup too. On loss stop mutations and retain uncertain evidence. Rewalk and check health and both names again at the link boundary. TestOnboardingProposal/recheck injects revocation, expiry, owner replacement and identity drift between gates, killing one omitted call per run.
- D2 (266) adds onboarding_file.go. Under the held destination FD create an exclusive private non-loader staging name, write only the frozen bytes, set and verify 0600, fsync, fstat and persist staging inode before linking. Keep a private stage witness until publication is durable. Revalidate exact source inode and bytes, Linkat within that directory without replacement, sync directory, remove only the proven private stage and sync again. Check final contents, mode, inode and competing names before success. TestOnboardingProposal/files instruments real mutations, failures and races. Never report sync, cleanup or partial-write failure as delivered.
- D3 (264) adds onboarding_recovery.go and host/store/onboarding_effect_read.go. After loss before reservation, release abandoned claims without file effects. After reservation never repeat staging or link. Under the runner lock inspect only. Require destination, recorded stage inode, installed device/inode and exact bytes plus durability before ObserveOnboarding. Otherwise retain uncertain for attended reconciliation. TestOnboardingRecovery cuts execution at claim, reserve, stage, link, sync and receipt, then reopens twice. Kill hash-only adoption, retry and inferred failure separately.
- D4 (196) wires one bounded turn behind a default-off internal hook in operator_runner.go and operator_service.go. Use the same lease and stop handling without an episode lock, second listener or second runner. TestOnboardingProposal/once exercises the actual loop with lost replies, double taps, cancellation and reconnection. Inject a fault barrier after each real syscall, including a lost successful link response. Count real links, successful writes, claims, counter uses and receipts, each exactly one on success. Exercise V4 alongside. Remeasure context budgets, readiness ageing, fsync semantics and cancellation routing. No public activation of the hook.

### S3e · §§2.2, 2.3, 2.6 and 3 · O02–O04/O06/O07 · obligations c, f and g

- E1 (246) adds host/store/onboarding_receipt.go and extends host/daemon/surface_onboarding.go. Use OpenCredentialsReadOnly under the request deadline. Left-join succeeded profile receipts to proposed rows by canonical store, destination dev/ino and basename. Validate observed phase, action binding, installed inode and raw SHA against the same regular no-follow file. Retain the active field set tested in host/daemon/surface_onboarding_test.go:214–225. TestOnboardingReceiptJoin kills inner join, wrong key, stale receipt and false terminal attribution. Keep active, excluded and malformed rows.
- E2 (197) extends host/surfacepage/repos/index.html and repos.js. Keep the form hidden until E4. Render project, full SHA, canonical checkout, action ID and confirmation time or literal **terminal proposal (no UI receipt)**. Use textContent throughout. Show **inert** and escaped §3.2 dry-run, digest comparison, activation and service stop then start in a plain pre. No controls, clipboard, links or bar handoff. TestOnboardingInertRow mutates each. Update the two-pill assertion at host/surfacepage/repos_test.go:279. Show “active, not loaded by this daemon” until health digest equality.
- E3 (278) adds a separate ceremony in host/daemon/surface_onboarding_actions.go and a path-isolated branch in repos.js, reusing the existing asset route (host/daemon/daemon.go:1352–1353). Only a configured requested profile gets passkey data and a button. Recompute the file hash, ID, digest and target binding before offering the gesture. Use the same signed heading and pre-prompt text. Return early from the card script before the Repos refresh loop fetches allowance data (host/surfacepage/repos/repos.js:758–785). Model grouped keys on host/daemon/surface_operator_confirm.go:20–42 and UV on host/surfacepage/operator/card.js:22–30. Use onboarding message bytes, explicit “Save profile proposal <project> — passkey” before UV, never allowance code. TestOnboardingCard and TestOnboardingCardScript verify the signed digest, exact target, kind, escaped bytes, refusal and no prompt on reload. Preserve script-free S2 fixtures and secret exclusions (host/daemon/surface_onboarding_actions_test.go:724–770,963–981).
- E4 (275) connects attended runner policy install/replace, help and cancellation, loop hook and live serve validation via main.go and host/daemon/daemon.go. Pass an optional read-only policy resolver via daemon.Config from installed serve. Compare the effective daemon directories and store with policy on each use. Never carry hints from a draft into the resolver. Resolve a fresh local map per request without mutating shared state. Only profile-propose gets a destination. With no valid policy preserve HTTP 503 OnboardingDisabled and `onboarding actions are not enabled on this service` after input guards (host/daemon/surface_onboarding_actions.go:234–244,284–288). TestOnboardingEnabled kills default enablement, stale policy after removal, preset admission and browser edits.
  Offer New exec profile. POST `{"kind":"profile-propose","operationId":"0123456789abcdef0123456789abcdef","input":{"checkout":"/rig/src/app","project":"app"}}` to `/surface/onboarding-actions`. Generate the real operation ID from 16 random bytes in lowercase hex. Follow only the same-origin `/<id>` card under that collection. Poll `/<id>/status.json` by GET. On Save proposal POST only `v` (1), `digest` (64 lowercase envelope hex characters) and `webauthn` (assertion object) to `/<id>/confirm`. Consume the returned status directly, without V4's result field (host/daemon/surface_onboarding_actions.go:37–46,142–157,371–377,445–458, host/store/operator_actions.go:38–41). Preserve the same action on retry.
- Ship docs/QUICKSTART.md and TestOnboardingReadQuickstart for the E1 HTTP example. Extend it for E2's Repos rendering. TestOnboardingQuickstart must extract and run the fixture setup, policy construction, attended command, draft and passkey flow verbatim with a virtual enrolled key. Assert exact file, loader exclusion, inert refresh and unloaded mint refusal. Remeasure card/CSP constraints, V4 and allowance changes, docs collisions and race timings. No new bar grammar.

## Open questions and recommended answers

- Which runner state directory and replacement interface? Use the private directory of runnerPaths().Record and a lifecycle-locked attended `service runner onboarding --config FILE` with preview, explicit confirmation and stopped runner. Bind the preview to the raw policy and refuse any change between confirmation and install. Use the existing macOS guard and confirmation pattern (cmd/ailang-worldd/operator_service.go:279–306,339–382). Inject platform, login, health and supervisor fixtures on both CI systems. Bind the runner installation too. Revalidate at each use and refuse stale service pins on upgrade or reinstall. Invalidate opt-in on uninstall. The record and log have different parents (cmd/ailang-worldd/operator_service.go:48–55,412–429).
- Which writable locations and directory hashes? Require a complete list from installed confinement and worktree settings, reject unknowns. Hash the catalogue of directory identities and bounded selected file contents. Avoid recursive hashing of mutable module caches. Define exact limits in B. Refuse aliases even on case-sensitive disks.
- What if provenance is missing? Terminal proposal bytes contain a relative root (cmd/ailang-worldd/profile_init.go:177–190,438–450). Show checkout unavailable for terminal rows. On DB error or conflicting evidence say receipt unavailable. Reserve the terminal marker for a successful empty match. For nondefault directories append shell-quoted --profiles-dir to the inert text (cmd/ailang-worldd/profile_init.go:1036–1054). Never interpolate an invalid project into an instruction.
- What survives ambiguous publication? Keep uncertain blocked, including after an I/O failure. Permit only independent positive observation after fresh durability checks. Do not invent a force-success command. Distinguish proof-gated new writes from observation and tightly scoped cleanup. Record any unprovable residue for attended handling.

## Clause and mutation coverage

Run each bypass separately with its positive control. S2 means retain that witness unchanged. R = TestOnboardingRequest in host/daemon/surface_onboarding_actions_test.go:113–1889, P = TestOnboardingProof in host/approval/onboarding_action_test.go:78–86, C = TestOnboardingClaim in host/store/onboarding_claim_test.go:394–477. Line numbers refer to the planning base before A1.

| Design and edits to kill | Owner and witness |
|---|---|
| §2.1 O06 empty, missing, invalid or editable policy, mode, owner, root pins, writable ancestor, unsafe destination or browser edit | B3 TestOnboardingPaths/policy, B4 TestOnboardingFixtureInstall, E4 TestOnboardingEnabled |
| §2.1 O06 prefix instead of components, cleaning dirty or relative input, case folding, each inward/outward source, destination and marker link, non-directory or linked worktree | B1 TestOnboardingPaths/walk, B2 TestOnboardingPaths/facts, B3 TestOnboardingPaths/policy |
| §2.1 O06/O07 ignore changed root, intermediate, repo, effective root or destination, marker choice, approved tool, version, digest, read roots, limits, fixed argv/env/PATH/probe/cache or run a child | B2 TestOnboardingPaths/facts, C3 TestOnboardingDraft, D1 TestOnboardingProposal/recheck. Retain TestProfilePreview (cmd/ailang-worldd/profile_preview_test.go:163–213). |
| §2.2 O02 GET inserts, wrong method, query/path, Host, session, Origin, fetch, media, header ordering or body cap removed | S2 R/family,path,methods,host,session,origin,fetch,media,size,order,confirmPath,confirmHeaders,confirmSize,confirmOrder (:390–460,541–634,699–723,1133–1271) |
| §2.2 O02 unknown kind including profile-activate, options, types, unknown or duplicate keys, trailing JSON, NUL, malformed UTF-8, strict confirm | S2 R/json,kind,input,body,confirmBody (:146–211,450–460,818–864) |
| §2.2 O02 GET/reload writes, changed Repos or Read, wrong destination or missing switch | S2 R/draft,off,status,card,verbs,confirmOff (:290–389,635–680,724–817,987–1024). E4 TestOnboardingEnabled repeats with real policy. |
| §2.2 O02 unescaped path, artifact, review or reason, innerHTML assignment | S2 R/card,cardReason,confirmReview (:724–789,899–924,947–986) for HTML. E2 TestOnboardingInertRow and E3 TestOnboardingCardScript for DOM setters. |
| §2.2 O02/O03 schema/order, envelope cap, raw digest, artifact cap and LF, each omitted signed field including ID, kind, store, service, policy, checkout, tools, review, challenge and expiry | S2 P/envelope,intent,decode,confirm,binding (host/approval/onboarding_action_test.go:88–130,216–235,305–333, host/approval/onboarding_signed_test.go:149–155,298–338), TestOnboardingFreeze/F2 (host/store/onboarding_freeze_test.go:123–171), R/confirmBinding (:1307–1339). C4 TestOnboardingDraftTurn binds the actual file. |
| §2.2 O03 change prefix, signed challenge or whole-second expiry, reserialize bytes, accept a row flag or mix prompt domains | S2 P/confirm,crosskind,binding (host/approval/onboarding_signed_test.go:108–165,269–338). E3 TestOnboardingCardScript independently expects unpadded base64url SHA-256 over `world-onboarding-action/v1`, NUL, raw digest, 32 challenge bytes and big-endian uint64 expiry. D1 TestOnboardingProposal/recheck refuses flag-only dispatch. |
| §2.2 O03 bypass format, UV, RP, origin, enrollment, revocation, forged signature, counter, lifetime or equality at expiry | S2 P/confirm,recheck (host/approval/onboarding_signed_test.go:138–175,348–380), TestOnboardingJudge (host/authority/judge_onboarding_test.go:154–301), R/confirmReject,confirmClock (:1272–1306,1359–1390) |
| §§2.2–2.2.1 O03 accept SSH, cross V4 start/finish, mint or allowance grant in either direction, substitute JudgeAssertion | S2 P/crosskind (host/approval/onboarding_signed_test.go:269–296), R/confirmBody,confirmOK,startIn,startOut,finishIn,finishOut,mintIn,mintOut,allowanceIn,allowanceOut (:818–864,1025–1048,1631–1888). E3 TestOnboardingCardScript separates prompts. |
| §2.2 O03/O04 omit counter advance, split CAS, duplicate proof, lost reply or repeated claim | S2 TestOnboardingConsumption (host/store/onboarding_proof_test.go:162–188), TestOnboardingConfirmation/rollback (host/store/onboarding_confirm_test.go:463–477), R/confirmReplay,confirmLost,confirmDouble (:1517–1630), C/reconnect (:873–1005). D4 TestOnboardingProposal/once covers actual effect. |
| §2.2 O02/O04 remove private queue isolation, mint another ID on retry, refresh expiration on polling or let drafts reach a loader | S2 R/retry,queue,status (:461–539,635–680), TestOnboardingFreeze/F5 (host/store/onboarding_freeze_test.go:387–448). C4 TestOnboardingDraftTurn and D4 TestOnboardingProposal/once check the loop with one lease and no new listener. |
| §2.2 O04 remove shared cap of 16, operation digest, active-target index, 600-second expiry or cancellation CAS | S2 TestOnboardingCapacity (host/store/onboarding_capacity_test.go:36–65,233–339), TestOnboardingQueue/expiry,retry,contention,taps (host/store/onboarding_actions_test.go:83–133,284–437), TestOnboardingSchema (host/store/onboarding_schema_test.go:41–60), C/claim,cancel,reconnect (:477–500,590–615,716–777,893–1005). C2 TestOnboardingWork covers claimed. |
| §2.2 O04 relax each readiness check, individually and combined | S2 C/runner (:394–475). A2 C/combined and C1 C/catalogue extend to combinations and the mixed runner. |
| §2.2.2 preserve migration, old binary refusal and rollback guidance | S2 TestOnboardingMigration14 (host/store/onboarding_migration_test.go:18–56,167–196). Keep v14 and docs/QUICKSTART.md:58–63. |
| §§2.2–2.3 O03/O05 skip worker rejudgement, current owner CAS or dispatch after expiry, revocation or service drift | A4 TestOnboardingReserve/owner,proof, A5 TestOnboardingStage/stale, D1 TestOnboardingProposal/recheck |
| §§2.2–2.3 O05 reserve late, redispatch after timeout, infer failure from missing receipt, dispatch uncertain or adopt equal hash without inode | A5 TestOnboardingStage/uncertain, A6 TestOnboardingObservation/inode, D3 TestOnboardingRecovery, D4 TestOnboardingProposal/once |
| §2.3 O07 skip project/artifact/toolchain, proposed or active name of any type or spelling, loaded or excluded health. Rerender after review. | C3 TestOnboardingDraft, C4 TestOnboardingDraftTurn, D1 TestOnboardingProposal/recheck, D2 TestOnboardingProposal/files |
| §2.3 O07 move each mutation before proof, replace atomic link, skip each fsync or 0600, write active suffix, treat I/O failure as success or let loader activate | D1 TestOnboardingProposal/recheck, D2 TestOnboardingProposal/files, D3 TestOnboardingRecovery, E4 TestOnboardingQuickstart |
| §§2.6, 3 O07 lose unmatched rows, stale success, omit inert badge, terminal marker or full metadata, render button/link/prefill, show loaded before digest match | E1 TestOnboardingReceiptJoin, E2 TestOnboardingInertRow, E4 TestOnboardingQuickstart |
| §4 O12 omit named law, proof, test or row, change Go or SQL alone, replace predicate with true | A3 TestOnboardingInstallLaws, A4–C2 TestOnboardingTransitionLaw/sites, B1 TestOnboardingPathLaws, C1 TestOnboardingReadinessLaws. Repeat A3 sentinel edits at each raise. |

## Coupled checks

- Keep TestHomeServiceSeamOnly, TestHomeServiceUninstallAndWriteSet and TestOperatorServiceWriteScope green. Use serviceEnv, keep supervisor invocation in its seam, and add an E4 fixture arm for the one policy file and uninstall. Retain the decline/accept case in TestOperatorServiceCancelConfirmation (cmd/ailang-worldd/service_test.go:262–304,389–405, operator_service_test.go:364–403,430–466).
- C1 reruns TestOperatorRunnerUnavailable and TestOperatorCatalogueAdmission without widening readiness (host/store/operator_runner_test.go:10–54). E3 reruns TestOperatorCardAssets, TestOperatorConfirmHTTP and TestSurfaceAllowancesLifecycleWithPasskey (host/daemon/surface_operator_browser_test.go:12, surface_operator_confirm_test.go:55, surface_allowances_test.go:14). Keep the S7 section separate from TestQuickstartAttendedStepsBoxMatchesSection9 (cmd/ailang-worldd/quickstart_attended_test.go:30–77).

- Preserve TestProductionContextRoots and TestProductionGoSurface by threading existing bounded contexts through host/cmd (host/store/context_roots_test.go:154–211,238–311). No new Background, TODO or WithoutCancel roots. Keep TestNoNewDeadlineFreeStoreReads and both Store guards unchanged (host/store/context_read_test.go:362–377, host/store/deadline_guard_test.go:22–58,121–142). Extend the Credentials deadline map for every method. Keep TestOperatorProductionDeadlines' unconfigured one-second and 22-second sequence and add a configured arm (cmd/ailang-worldd/operator_deadline_test.go:11–51).
- Update TestOnboardingTransitionLaw/sites as specified in A4. No operator_actions SQL changes for TestOperatorActionLifecycleLaw (host/store/operatoraction_drift_test.go:215–253). Reuse runnerWrite and openConfirmationWriter. TestCLICredentialWriterSites and TestDaemonCredentialWriterSites pin writers but only floor read-only counts (cmd/ailang-worldd/cli_credential_writers_test.go:18–54, host/daemon/surface_approve_post_guard_test.go:132–169).
- Reuse the registered wrapper and routes (host/daemon/daemon.go:1329–1330,1352–1362). No edits to TestFrozenV1RouteTableMatchesMux, TestDaemonReadDeadline, TestApprovalRoutesRegistered or TestSurfaceVerbIsReadOnly (host/daemon/route_table_test.go:15–54, read_deadline_test.go:41–53,284, surface_approve_test.go:18–40, surface_verb_test.go:133–180). Keep TestDaemonConstructorCallerInventory and TestVerbTableMatchesTheCLISwitch unchanged by adding no constructor or top-level CLI verb (host/daemon/startup_callers_test.go:136–170, cmd/ailang-worldd/verbs_parity_test.go:19–66). Keep quickstart examples outside TestExecStartupRefusalTable (host/daemon/exec_startup_test.go:432–435).
- TestLawRatchetHoldsAtHEAD scans policy globs including store/onboarding_*.go (design_docs/semantic-laws.json:71, host/lawratchet/lawratchet_test.go:43–56). Bind new laws, avoid pure exports without parsed witnesses. Keep TestFloorRaiseInventoryNamesEveryCoupledFile and module manifest counts fixed (host/verifygate/floor_raise_inventory_test.go:38–81, module_manifest_gate_test.go:221,585–640).
- Add no production subprocess site. Retain TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential and TestSubprocessSinkGate without new drivers (host/broker/registry_publish_test.go:1091–1118,1149, host/verifygate/subprocess_sink_gate_test.go:223,322–372). Avoid t.Parallel in write/fork packages per TestNoParallelWriteForkPackagesOutsideVerifygate (host/verifygate/forklocked_write_test.go:650–717).
- Use injected clocks, barriers and channels, no short sleeps or nested go test. Resolve symlinked temp parents with filepath.EvalSymlinks before fixture construction, then inject deliberate links below that private anchor. Exercise real names plus simulated case aliases on macOS and Linux. Controller owns full CI.

## Verification log

- `git rev-parse HEAD` returned the base above. `wc -l host/daemon/surface_onboarding_actions_test.go` returned 2,143. `grep -n 't.Run(' host/daemon/surface_onboarding_actions_test.go` located confirmBody at 818 and allowanceOut at 1875.
- `grep -nE 'onboardingDirs|onboardingRoutes' host/daemon/daemon.go` found declaration/comment and wrapper at 538–539,1362. `grep -n onboardingDirs host/daemon/surface_onboarding_actions_test.go` found the fixture assignment at 96.
- `grep -rnE 'func .*([Ss]erviceIdentity|[Ss]toreIdentity|[Oo]nboardingService|[Rr]unnerPair|[Ss]erviceRecord|CanonicalPath\()' cmd/ailang-worldd host --include='*.go'` found checkRunnerPair, readServiceRecord and CanonicalPath at the lines cited above, but no production constructor returning OnboardingService. `grep -rnE 'ReadOnboardingAction\(|RecheckOnboardingAction\(|ClaimOnboarding\(' host cmd --include='*.go'` located live reads at host/daemon/surface_onboarding_actions.go:300,403 and only definitions outside tests for claim and recheck (host/store/onboarding_claim.go:20, host/authority/judge_onboarding.go:59).
- Pinned `ailang version` returned v1.0.0, commit 32083c8. Loaded prompt and listed 410 builtins. In a scratch copy with A3 appended, `ailang ai-check -timeout 5s sketches/onboarding.ail` verified all ten names. `ailang test --format json sketches/onboarding.ail` gave 212 named examples and zero failures. Counted 46 LEG1_MODULES entries with awk and checked the pristine marker.
- `go test -count=1 -v -run '^Test(Onboarding(TransitionLaw|Claim|QueueLaws|DerivationLaws|Schema|Migration14)|CredentialsMethodsRequireADeadline|Production(ContextRoots|GoSurface)|NoNewDeadlineFreeStoreReads|Store(SurfaceTakesContext|DeadlineGuardDynamic))$' ./host/store` passed. Observed 67 named roots and 519 production files.
- `go test -count=1 -json -run '^TestOnboardingRequest$' ./host/daemon` was UNINFORMATIVE at draft because httptest could not bind tcp6. The same command with `-run '^TestOnboardingRequest$/^(json|kind|input|projection|errors|confirmBody|cardReason)$'` passed all seven children.
- `go test -count=1 -v -run '^Test(Onboarding(Proof|Judge|Consumption|Confirmation|Freeze|Queue|Capacity)|SurfaceOnboardingProfilesAndPresets|SurfaceProfilesFindings|ReposPageProfileFindings|ReposPageDOMBuilderAndRenderNode|ProfilePreviewLaws)$' ./host/store ./host/approval ./host/authority ./host/daemon ./host/surfacepage ./cmd/ailang-worldd` passed all 12.
- `go test -count=1 -v -run '^Test(LawRatchetHoldsAtHEAD|FrozenV1RouteTableMatchesMux|DaemonCredentialWriterSites|CLICredentialWriterSites)$' ./host/lawratchet ./host/daemon ./cmd/ailang-worldd` passed in the selected run. The ratchet reported 76 files, 101 exemptions and zero problems. `bash scripts/semantic_share.sh --check` exited zero.
- `go test -count=1 -v -run '^Test(FloorRaiseInventoryNamesEveryCoupledFile|SubprocessSinkGate|NoParallelWriteForkPackagesOutsideVerifygate)$' ./host/verifygate` passed. The sink scan found 60 Start sites and zero violations.
- Scratch `go test -overlay=.scratch-plan/overlay.json -count=1 -v` with `-run '^TestOnboardingRequest$/^(confirmBody|cardReason)$' ./host/daemon` passed after A1. Python compared 1,071 unchanged moved lines and counted 44 other changes after gofmt. With `-run '^TestOnboardingClaim$/^combined$' ./host/store`, 128 cases passed, then A2.1 and A2.2 each returned nil instead of ErrOperatorRunner and failed the child.
- Ran the JSON sentinels block against a scratch copy of the proposed gate lines. Both positive checks passed. Each of the two removed proofs and 13 removed example identities failed by name. A4–A6, race, full CI and live services were outside this planning run.
