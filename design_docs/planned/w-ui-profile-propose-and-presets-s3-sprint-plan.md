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

## S3d attended reconciliation boundary (Amendment 5)

S3d retains `uncertain` whenever an action fails after `ReserveOnboarding` without positive durable inode + exact-byte proof (`ObserveOnboarding`), keeping the `onboarding_effects` reservation and `onboarding_active_target` lock intact and building no unapproved release power. The proposed attended command shape for Mark's approval before building is `ailang-worldd service runner reconcile-onboarding ACTION-ID` (stopped runner + lifecycle lock + typed `y` confirmation): under held destination FD it may either (a) record `ObserveOnboarding` (`uncertain → succeeded`) if `<project>.proposed.json` matches the recorded `staging_ino`, device, mode `0600`, and exact frozen bytes after `fsync`, or (b) transition `uncertain → failed` releasing the target lock only after positively proving that `<project>.proposed.json` does not exist at `staging_ino` and unlinking any proven private `.onboarding-stage.<id>.*.tmp` residue; it may never force `succeeded` without inode + byte proof.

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

## Subsequent contracts

The JSON lists the companion test files and mutations. Prefix cmd files with cmd/ailang-worldd. At each replan check intervening PRs and worktree conflicts against design §7, remeasure counts and run the inherited tests in addition to the witnesses below.

### S3b · §§2.1, 2.3 and 4 · O06/O12

- B1 (281) adds onboarding_path.go. Return held directory FDs and root-to-checkout IDs from a bounded component walk. Prove onboardingPathRefusal with parsed mirrors, semantic binding and manifest changes. TestOnboardingPaths/walk kills string-prefix, normalization, alias and link bypasses. Reject NUL, empty, relative, repeated/trailing separators, dot segments, prefix siblings, non-directories, inward and outward links. Compare actual directory-entry bytes on both platforms. Enforce 1–64 identities.
- B2 (250) adds onboarding_facts.go. Read regular no-follow nonblocking root go.mod and VERSION up to 65,536 bytes via held FDs. Reject linked worktrees, competing markers, unsupported versions and unknown errors. Separate S1's in-memory checks and generator in profile_preview.go:187–215. Use S1's fixed go-test, go-vet, gofmt-l, empty GOCACHE, offline env and go version probe (cmd/ailang-worldd/profile_preview.go:201–207, cmd/ailang-worldd/profile_init.go:652–666). Pin canonical read directories by identity and catalogue digest, executables by identity and bounded raw hash. TestOnboardingPaths/facts kills each cap, link and pin omission. No repo evaluation, child or cache writes.
- B3 (280) adds onboarding_policy.go and factors service.go. Resolve canonical roots at attended installation. Validate strict versioned raw bytes, named roots, Go catalogue, both pre-existing operator-owned destination IDs and installed service identity. Check every parent and prevent overlap with checkout roots, state worktrees and every agent-writable area. TestOnboardingPaths/policy swaps each inode and admits each unsafe case in isolation as a mutant.
- B4 (180) adds onboarding_install.go with a fixture-only caller. Install or replace onboarding.json atomically at 0600 under an operator-owned 0700 runner directory. TestOnboardingFixtureInstall verifies exact bytes, identity capture and preservation on failure. Remeasure platform FD APIs, service path resolution, tool sizes, writable-root inventory and sketch counts. No production opt-in yet.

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
